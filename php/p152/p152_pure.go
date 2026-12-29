//go:build !arm64 && !amd64

package p152
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p151"
"unsafe"
)
func Fn404(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,K,L,b,N,O,P,Q,R,S,f,g,T,s,U,t int32
var h,i,V,u,W,v,X,Y,c,w,Z,aa,x,ab,ac,y int32
var ad,ae,z,af,ag,A,ah,k,ai,aj,o,ak,al,p,am,an int32
var B,ao,ap,aq,ar,as,at,au,l,av,aw,d,ax,e,ay,C int32
var az,D,aA,E,aB,F,aC,G,aD,aE,H,aF,j,aG,aH,aI int32
var aJ,aK,q,aL,aM,aN,aO,aP,aQ,aR,aS,I,aT,aU,n,aV int32
var aW,aX,aY,r int32
_=aH
J=m.G0
K=m.G4
if J-K<65536{goto i
}
L=m.G0
b=L-128
m.G0=b
N= *(*int32)(unsafe.Add(a,_consts[0]))
if N!=172{goto f
}
O=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if O&1==0{goto f
}
P= *(*int32)(unsafe.Add(a,_consts[3]))
if P==0{goto j
}
if l1!=0{goto k
}
t=1
l: *_i32(a,uint32(b)+72)=t
if l0!=0{goto m
}
v=1
n: *_i32(a,uint32(b)+88)=v
X=Fn13254(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+104)=775
*_i32(a,uint32(b)+96)=X
c=b+96
w= *_i32(a,uint32(l2)+180)
if w==0{goto o
}
Fn11555(m,c,8401602,9,w)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
p:x= *_i32(a,uint32(l2)+220)
if x==0{goto q
}
Fn11555(m,c,8940724,10,x)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
r:y= *_i32(a,uint32(l2)+224)
if y==0{goto s
}
Fn11555(m,c,9270313,9,y)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
t:z= *_i32(a,uint32(l2)+228)
if z==0{goto u
}
Fn11555(m,c,8778349,12,z)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
v:A= *(*int32)(unsafe.Add(a,_consts[3]))
ah=int32(*_u8(a,uint32(A)+6))
if ah&4==0{p=A
goto g
}
k=Fn11446(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[3]))
base.MemoryCopy(m,k,aj,int32(156))
o= *_i32(a,uint32(k)+8)
ak=int32(*_u8(a,uint32(o)+4))
if ak&64!=0{p=k
goto g
}
al= *_i32(a,uint32(o))
*_i32(a,uint32(o))=al+1
p=k
g:am= *(*int32)(unsafe.Add(a,_consts[4]))
an= *(*int32)(unsafe.Add(a,_consts[5]))
B=0
Fn12023(m,p,am,an,b+112,3,b- -64,B,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=int32(*_u8(a,uint32(b)+120))
switch ap{case 0:goto w
case 1:goto b
default:case 6:goto x
case 9:goto y
}
aL=Fn13648(m,b+112)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto b
}
x:aN= *_i32(a,uint32(b)+112)
aO=Fn15299(m,l2,aN+20)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
n=aO
c:Fn13803(m,b- -64)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn13803(m,b+80)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn13803(m,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn13803(m,b+112)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
r=n
h:m.G0=b+128
return r
i:base.Wasm_trap_unreachable()
for{}
b:if l1==0{goto z
}
*_i32(a,uint32(b))=l1
Fn423(m,l2,9829035,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
n=0
goto c
f:aQ= *(*int32)(unsafe.Add(a,_consts[1]))
aR=m.T0[aQ].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
r=aR
goto h
j:Q= *(*int32)(unsafe.Add(a,_consts[1]))
R=m.T0[Q].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
S=m.ExcPending
if S==0{r=R
goto h
}
a:return 0
k:f=Fn37997(m,l1)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
s=g+20
if f!=0{goto A
}
B:U=0
*_u8(a,uint32(f+s))=uint8(U)
*_i32(a,uint32(b)+64)=g
t=262
goto l
A:base.MemoryCopy(m,s,l1,f)
goto B
m:h=Fn37997(m,l0)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
u=i+20
if h!=0{goto C
}
D:W=0
*_u8(a,uint32(h+u))=uint8(W)
*_i32(a,uint32(b)+80)=i
v=262
goto n
C:base.MemoryCopy(m,u,l0,h)
goto D
o:Fn11551(m,c,8401602,9)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto p
q:Fn11551(m,c,8940724,10)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto r
s:Fn11551(m,c,9270313,9)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto t
u:Fn11551(m,c,8778349,12)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto v
y:at= *(*int32)(unsafe.Add(a,_consts[6]))
au= *(*int32)(unsafe.Add(a,_consts[7]))
l=Fn13506(m,b+112,0,at,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if l==0{goto E
}
H= *_i32(a,uint32(l)+104)
aF= *_i32(a,uint32(H))
*_i32(a,uint32(H))=aF+1
j=Fn15547(m,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if j==0{goto F
}
*_i32(a,uint32(j)+8)=176
*_i32(a,uint32(j)+4)=175
*_i32(a,uint32(j))=l
aJ=Fn15296(m,j,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
q=aJ
G:if q!=0{n=q
goto c
}
goto b
w:aq= *(*int32)(unsafe.Add(a,_consts[3]))
ar= *_i32(a,uint32(aq)+8)
*_i32(a,uint32(b)+16)=ar+20
Fn423(m,l2,9059288,b+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
E:Fn11609(m,27964156,b+48)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=Fn11604(m,b+48,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e=Fn12010(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
C=20
*_i32(a,uint32(b)+36)=d+C
*_i32(a,uint32(b)+32)=e+C
Fn13878(m,8783280,b+32)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
D= *_i32(a,uint32(e)+4)
if D&64!=0{goto d
}
aA= *_i32(a,uint32(e))
E=aA-1
*_i32(a,uint32(e))=E
if E!=0{goto d
}
if D&128!=0{goto H
}
Fn11415(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d:F= *_i32(a,uint32(d)+4)
if F&64!=0{goto e
}
aC= *_i32(a,uint32(d))
G=aC-1
*_i32(a,uint32(d))=G
if G!=0{goto e
}
if F&128!=0{goto I
}
Fn11415(m,d)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e:Fn13803(m,b+48)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
H:Fn38023(m,e)
a=m.M
goto d
I:Fn38023(m,d)
a=m.M
goto e
F:aH=Fn426(m,l)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
q=0
goto G
z:I=0
Fn423(m,l2,9754514,I)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
n=I
goto c
}
func Fn1463(m*base.Module,l0 int32,l1 int32){a:=m.M
var a2,a3,d,b,aa,a4,a5,a6,C,ab,ac,a7,a8,a9,c,D int32
var o,ba,bb,bc,ad,ae,af,bd,be,bf,E,ag,ah,ai,aj,bg int32
var bh,bi,g,bj,bk,p,ak,al,bl,F,am,bm,bn,bo,bp,G int32
var an,H,I,ao,bq,ap,q,br,bs,bt,bu,bv,bw,bx,r,by int32
var J,aq,ar,bz,s,as,at,au,h,av,bA,t,aw,ax,bB,K int32
var ay,u,e,L,bC,bD,bE,bF,N,az,O,P,aA,bG,aB,v int32
var bH,Q,aC,R,S,aD,bI,aE,w,aF,T,U,aG,bJ,aH,x int32
var aI,bK,bL,y,bM,aJ,i,bN,bO,aK,aL,z,aM,bP,aN,j int32
var bQ,bR,aO,bS,bT,k,bU,bV,aP,l,bW,A,V,W,aQ,bX int32
var aR,n,aS,bY,aT,bZ,b0,b1,b2,aU,b3,b4,b5,b6,aV,aW int32
var X,b7,Y,aX,b8,Z,b9,ca,cb,cc,cd,ce,cf,aY,aZ,cg int32
var ch,ci,B,cj,ck,cl,f,cm,cn,co,a0,cp,cq,a1,cr int32
_,_,_=bS,ce,ck
a2=m.G0
a3=m.G4
if a2-a3<65536{goto w
}
d=m.G0
b=d+ -64
m.G0=b
aa=0
*_i32(a,uint32(b)+48)=aa
*_i32(a,uint32(b)+36)=aa
a4= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=d+ -24
*_i32(a,uint32(b)+20)=d+ -28
*_i32(a,uint32(b)+24)=d+ -20
*_i32(a,uint32(b)+28)=d+ -16
a5=Fn11538(m,a4,8603555,d+-48)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5== -1{goto d
}
C= *_i32(a,uint32(l0)+16)
ab=C-16
ac= *_i32(a,uint32(ab))
if ac==0{goto x
}
c= *_i32(a,uint32(ac))
D=C-12
o= *_i32(a,uint32(D))
if o==0{goto m
}
ba=int32(*_u8(a,uint32(o)+24))
if ba!=2{goto m
}
bb= *_i32(a,uint32(b)+44)
bc= *_i32(a,uint32(b)+36)
ad= *_i32(a,uint32(b)+40)
ae=0
*_i32(a,uint32(b)+60)=ae
*_i32(a,uint32(b)+56)=ae
af=Fn1778(m,ad,bc,d+-4,d+-8)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if af==0{goto y
}
Fn1428(m,af,1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
b:bs= *_i32(a,uint32(b)+60)
bt= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[bt].(func(*base.Module,int32))(m,bs)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(b)+56)
bw= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[bw].(func(*base.Module,int32))(m,bv)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
d:m.G0=b- -64
return
w:base.Wasm_trap_unreachable()
for{}
a:return
x:a7= *_i32(a,uint32(C)+16)
a8= *_i32(a,uint32(a7)+4)
*_i32(a,uint32(b))=a8
Fn13876(m,0,9202913,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto d
m:r= *_i32(a,uint32(b)+40)
if r!=0{goto z
}
J=0
A:aq= *_i32(a,uint32(b)+36)
ar= *_i32(a,uint32(aq)+16)
if ar==0{goto B
}
s= *_i32(a,uint32(b)+44)
as=0
*_i32(a,uint32(b)+60)=as
*_i32(a,uint32(b)+56)=as
if o!=0{goto C
}
D:au=10401464
E:h=int32(*_u8(a,uint32(au)+9))
av=Fn1779(m,aq+20,d+-4,d+-8,J,ar)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(b)+52)=av
if av!=0{f=h
goto c
}
t= *_i32(a,uint32(D))
if t!=0{goto F
}
G:u= *_i32(a,uint32(b)+60)
if J!=0{goto H
}
if u==0{goto I
}
aV=1
aW=0
X=Fn15204(m,u,-1,aW)
a=m.M
if X==aW{Y=aV
goto n
}
if u==X{Y=aV
goto n
}
b7=int32(*_u8(a,uint32(X)))
Y=base.B2i32(b7&255!=0)
n:aX=Y
J:if aX!=0{goto K
}
b8= *_i32(a,uint32(b)+60)
Z=Fn15436(m,c,b8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if Z==0{goto o
}
ca= *_i32(a,uint32(Z)+4)
if ca==16{goto o
}
cb= *_i32(a,uint32(Z)+12)
Fn1767(m,cb)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
o:cd= *_i32(a,uint32(b)+60)
ce=Fn15442(m,c,cd,s)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
f=h
c:cm= *_i32(a,uint32(b)+60)
cn= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[cn].(func(*base.Module,int32))(m,cm)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
a0= *_i32(a,uint32(b)+56)
if a0!=0{goto L
}
p:a1= *_i32(a,uint32(b)+52)
if a1==0{goto d
}
Fn1428(m,a1,f)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto d
y:be= *_i32(a,uint32(ab)+4)
bf= *_i32(a,uint32(be)+12)
E= *_i32(a,uint32(b)+56)
if E==0{goto M
}
ag=Fn37997(m,E)
a=m.M
ah=0
if ah<ag{goto N
}
ai=ah
O:aj=ai
P:bg=Fn1573(m,bf+8,E,aj,ad)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(b)+60)
g=Fn1785(m,c,bg,bi,bb)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if g==0{goto Q
}
p= *_i32(a,uint32(D))
if p!=0{goto R
}
S:bm= *_i32(a,uint32(g)+40)
if bm==2{goto b
}
bn= *_i32(a,uint32(g)+32)
bo= *_i32(a,uint32(bn)+4)
if bo!=13{goto b
}
bp= *_i32(a,uint32(g)+36)
if bp!=0{goto b
}
G= *_i32(a,uint32(g)+8)
an=9021539
if G==an{goto T
}
if G==0{goto U
}
H=G
I=an
V:ao=int32(*_u8(a,uint32(H)))
bq=int32(*_u8(a,uint32(I)))
if ao!=bq{goto W
}
ap=1
if ao!=0{H=H+ap
I=I+ap
goto V
}
q=1
h:if q==0{goto b
}
*_i32(a,uint32(g)+40)=2
goto b
M:aj=0
goto P
N:ai=ag
goto O
Q:Fn1428(m,11,1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
R:ak= *_i32(a,uint32(p)+8)
al=2
bl=int32(*_u8(a,uint32(p)+24))
if bl==al{goto X
}
F=3
Y:if uint32(F)<uint32(ak){goto Z
}
am=F
aa: *_i32(a,uint32(p)+8)=am
goto S
X:F=al
goto Y
Z:am=ak
goto aa
T:q=1
goto h
U:q=0
goto h
W:q=0
goto h
z:by= *_i32(a,uint32(r)+16)
J=by
goto A
B:Fn11516(m,2)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto d
C:at= *_i32(a,uint32(o)+4)
if at!=0{au=at
goto E
}
goto D
F:aw= *_i32(a,uint32(t)+8)
ax=2
bB=int32(*_u8(a,uint32(t)+24))
if bB==ax{goto ab
}
K=3
ac:if uint32(K)<uint32(aw){goto ad
}
ay=K
ae: *_i32(a,uint32(t)+8)=ay
goto G
ab:K=ax
goto ac
ad:ay=aw
goto ae
f:cj= *_i32(a,uint32(b)+60)
ck=Fn15420(m,c,B,cj,s)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
f=h
goto c
q:cg= *_i32(a,uint32(c)+32)
Fn15435(m,cg,c)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if aY==0{f=h
goto c
}
ci= *_i32(a,uint32(b)+52)
if ci!=0{f=h
goto c
}
B=aZ
goto f
H:if r!=0{goto af
}
e=0
ag:L=Fn15437(m,c,u,e)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if L==0{goto r
}
bD= *_i32(a,uint32(L)+4)
if bD==16{goto r
}
bE= *_i32(a,uint32(L)+12)
Fn1767(m,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
r:N= *_i32(a,uint32(b)+56)
az=8565601
if N==az{goto ah
}
if N==0{goto ai
}
O=N
P=az
aj:aA=int32(*_u8(a,uint32(O)))
bG=int32(*_u8(a,uint32(P)))
if aA!=bG{goto ak
}
aB=1
if aA!=0{O=O+aB
P=P+aB
goto aj
}
v=1
i:if v==0{goto al
}
am:aF=9437078
if e==aF{goto an
}
if e==0{goto ao
}
T=e
U=aF
ap:aG=int32(*_u8(a,uint32(T)))
bJ=int32(*_u8(a,uint32(U)))
if aG!=bJ{goto aq
}
aH=1
if aG!=0{T=T+aH
U=U+aH
goto ap
}
x=1
j:if x==0{goto k
}
aI=0
bK= *_i32(a,uint32(b)+60)
bL= *_i32(a,uint32(b)+56)
if bL!=0{goto ar
}
y=aI
as:if c==0{goto e
}
if y!=0{goto at
}
au:aJ= *_i32(a,uint32(c)+48)
if aJ==0{goto e
}
i=aJ
av:bN= *_i32(a,uint32(i)+12)
if bN!=0{goto s
}
bO= *_i32(a,uint32(i)+8)
if bO==0{goto s
}
j=i
t:if j!=0{goto aw
}
bQ= *_i32(a,uint32(b)+60)
bR= *_i32(a,uint32(b)+56)
if bR!=0{goto ax
}
aO=0
ay:bS=Fn15353(m,c,s,aO)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
aY=0
aZ=aI
goto q
af:e=r+20
goto ag
aw:aU= *_i32(a,uint32(j)+8)
if aU!=0{goto az
}
aA:b5=Fn15578(m,s)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(j)+8)=b5
f=h
goto c
k:k=Fn15434(m,c,e)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if k!=0{goto aB
}
aC:b0= *_i32(a,uint32(b)+56)
b1=Fn1781(m,c,e,d+-12,b0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aY=1
aZ=b1
goto q
ah:v=1
goto i
ai:v=0
goto i
ak:v=0
goto i
al:bH= *_i32(a,uint32(b)+56)
if bH!=0{goto k
}
Q= *_i32(a,uint32(b)+60)
aC=8565601
if Q==aC{goto aD
}
if Q==0{goto aE
}
R=Q
S=aC
aF:aD=int32(*_u8(a,uint32(R)))
bI=int32(*_u8(a,uint32(S)))
if aD!=bI{goto aG
}
aE=1
if aD!=0{R=R+aE
S=S+aE
goto aF
}
w=1
l:if w==0{goto k
}
goto am
aD:w=1
goto l
aE:w=0
goto l
aG:w=0
goto l
an:x=1
goto j
ao:x=0
goto j
aq:x=0
goto j
ar:y=bK
goto as
e:j=0
goto t
aH:aL= *_i32(a,uint32(c)+48)
if aL==0{goto e
}
z=aL
aI:aM= *_i32(a,uint32(z)+12)
if aM==0{goto u
}
bP=Fn15581(m,y,aM)
a=m.M
if bP==0{goto u
}
j=z
goto t
at:bM=int32(*_u8(a,uint32(y)))
if bM!=0{goto aH
}
goto au
s:aK= *_i32(a,uint32(i))
if aK!=0{i=aK
goto av
}
goto e
u:aN= *_i32(a,uint32(z))
if aN!=0{z=aN
goto aI
}
goto e
ax:aO=bQ
goto ay
aB:bV= *_i32(a,uint32(k)+12)
if bV!=0{B=k
goto f
}
aP= *_i32(a,uint32(k))
if aP!=0{goto aJ
}
aK:bY= *_i32(a,uint32(k)+8)
aT=Fn1780(m,c,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if aT!=0{B=aT
goto f
}
goto aC
aJ:l=aP
aL:bW= *_i32(a,uint32(l)+12)
if bW==0{goto v
}
A= *_i32(a,uint32(l)+8)
if A==0{goto v
}
if A==e{goto aM
}
if A==0{goto aN
}
if e==0{goto aO
}
V=A
W=e
aP:aQ=int32(*_u8(a,uint32(V)))
bX=int32(*_u8(a,uint32(W)))
if aQ!=bX{goto aQ
}
aR=1
if aQ!=0{V=V+aR
W=W+aR
goto aP
}
n=1
g:if n!=0{B=l
goto f
}
v:aS= *_i32(a,uint32(l))
if aS!=0{l=aS
goto aL
}
goto aK
aM:n=1
goto g
aN:n=0
goto g
aO:n=0
goto g
aQ:n=0
goto g
az:b3= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[b3].(func(*base.Module,int32))(m,aU)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto aA
I:aX= -1
goto J
K: *_i32(a,uint32(b)+52)=5
f=1
goto c
L:cp= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[cp].(func(*base.Module,int32))(m,a0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto p
goto p
}
func Fn1546(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aa,aU,bV,j,bW,aV,G,bX,aW,v,w,ab,H,x,ac,aX int32
var bY,bZ,aY,b0,y,aZ,ad,a0,ae,af,a1,b1,a2,I,a3,k int32
var b2,ag,J,z,ah,a4,b3,b4,a5,b5,A,a6,ai,a7,aj,ak int32
var a8,b6,a9,K,ba,bb,e,b7,al,L,B,am,bc,b8,b9,bd int32
var ca,C,be,an,bf,ao,ap,bg,cb,bh,N,cc,bi,aq,bj,bk int32
var bl,bm,cd,f,bn,O,l,ce,ar,P,bo,as,cf,at,cg,ch int32
var bp,ci,bq,br,bs,bt,n,bu,au,cj,c,i,ck,cl,cm,D int32
var cn,co,o,cp,bv,bw,bx,by,cq,cr,cs,p,b,ct,d,Q int32
var cu,q,av,cv,aw,ax,bz,cw,bA,bB,bC,ay,az,cx,aA,bD int32
var aB,aC,bE,cy,R,bF,g,S,E,cz,h,aD,cA,cB,aE,aF int32
var bG,cC,bH,bI,bJ,aG,aH,cD,aI,bK,T,U,cE,V,r,aJ int32
var cF,s,aK,cG,aL,aM,bL,cH,bM,bN,bO,aN,aO,cI,aP,bP int32
var aQ,aR,bQ,cJ,aS,bR,cK,cL,aT,cM,t,cN,cO,cP,F,cQ int32
var cR,u,cS,bS,cT,cU,cV,bT,W,cW,bU int32
var X,Y,Z int64
_=cg
aa=0
if l0==aa{j=aa
goto k
}
aU= *_i32(a,uint32(l0))
if aU==0{j=aa
goto k
}
bV= *_i32(a,uint32(aU))
j=bV
k:if j==0{goto B
}
if j==0{goto l
}
aV= *_i32(a,uint32(j)+12)
if aV==0{goto l
}
G=aV
C:bX= *_i32(a,uint32(G)+4)
if bX==1{goto D
}
aW= *_i32(a,uint32(G)+24)
if aW!=0{G=aW
goto C
}
l:v=0
E:w= *(*int32)(unsafe.Add(a,_consts[9]))
if v==0{goto F
}
ab= *(*int32)(unsafe.Add(a,_consts[10]))
H=0
x= *_i32(a,uint32(v)+36)
if x==H{y=H
goto c
}
ac= *_i32(a,uint32(x)+16)
if ab==ac{goto G
}
if ac&1!=0{goto H
}
aX=ac
I:if aX!=0{y=H
goto c
}
bY= *_i32(a,uint32(x)+8)
bZ=Fn15581(m,bY,ab)
a=m.M
if bZ==0{y=H
goto c
}
aY=1
b0= *_i32(a,uint32(x)+16)
if b0!=0{y=aY
goto c
}
*_i32(a,uint32(x)+16)=ab
y=aY
c:aZ=y
J:if aZ==0{goto m
}
ad= *_i32(a,uint32(v)+8)
a0=8835570
if ad==a0{goto K
}
if ad==0{goto L
}
ae=ad
af=a0
M:a1=int32(*_u8(a,uint32(ae)))
b1=int32(*_u8(a,uint32(af)))
if a1!=b1{goto N
}
a2=1
if a1!=0{ae=ae+a2
af=af+a2
goto M
}
I=1
g:if I==0{goto m
}
a3= *_i32(a,uint32(v)+12)
if a3==0{b=w
goto d
}
k=a3
O:b2= *_i32(a,uint32(k)+4)
if b2!=1{goto n
}
ag= *(*int32)(unsafe.Add(a,_consts[10]))
J=0
z= *_i32(a,uint32(k)+36)
if z==J{A=J
goto e
}
ah= *_i32(a,uint32(z)+16)
if ag==ah{goto P
}
if ah&1!=0{goto Q
}
a4=ah
R:if a4!=0{A=J
goto e
}
b3= *_i32(a,uint32(z)+8)
b4=Fn15581(m,b3,ag)
a=m.M
if b4==0{A=J
goto e
}
a5=1
b5= *_i32(a,uint32(z)+16)
if b5!=0{A=a5
goto e
}
*_i32(a,uint32(z)+16)=ag
A=a5
e:a6=A
S:if a6==0{goto n
}
ai= *_i32(a,uint32(k)+8)
a7=8941779
if ai==a7{goto T
}
if ai==0{goto U
}
aj=ai
ak=a7
V:a8=int32(*_u8(a,uint32(aj)))
b6=int32(*_u8(a,uint32(ak)))
if a8!=b6{goto W
}
a9=1
if a8!=0{aj=aj+a9
ak=ak+a9
goto V
}
K=1
h:if K!=0{bl=k
goto o
}
n:ba= *_i32(a,uint32(k)+24)
if ba!=0{k=ba
goto O
}
b=w
d:ct= *(*int32)(unsafe.Add(a,_consts[9]))
if b!=ct{goto X
}
Y:bT=b
Z:W=bT
p: *_i32(a,uint32(l1))=W
cW= *_i32(a,uint32(W)+4)
if cW&64!=0{goto aa
}
bU=262
ab: *_i32(a,uint32(l1)+8)=bU
return 0
B:Fn1428(m,11,1)
a=m.M
bW=m.ExcPending
if bW==0{return-1
}
a:return 0
D:v=G
goto E
F: *_i32(a,uint32(l1)+8)=6
*_i32(a,uint32(l1))=w
return 0
o:bm=0
cd=m.G0
f=cd-16
m.G0=f
*_i64(a,uint32(f)+8)=0
bn= *_i32(a,uint32(bl)+12)
if bn==bm{goto q
}
O=bn
l=bm
ac:ce= *_i32(a,uint32(O)+4)
if 1<uint32(ce-3){n=l
goto r
}
ar= *_i32(a,uint32(O)+40)
if ar==0{n=l
goto r
}
P=Fn37997(m,ar)
a=m.M
if l!=0{goto ad
}
at=P
ae:cg=Fn13743(m,f+8,at,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
bp= *_i32(a,uint32(f)+8)
ci= *_i32(a,uint32(bp)+16)
bq=bp
br=at
bs=ci
af:if P!=0{goto ag
}
ah:bt= *_i32(a,uint32(f)+8)
*_i32(a,uint32(bt)+16)=br
n=bt
r:bu= *_i32(a,uint32(O)+24)
if bu!=0{O=bu
l=n
goto ac
}
if n==0{goto q
}
au=0
cj= *_i32(a,uint32(n)+16)
*_u8(a,uint32(n+cj)+20)=uint8(au)
c= *_i32(a,uint32(f)+8)
if c==au{p=au
goto b
}
i= *_i32(a,uint32(c)+16)
ck= *_i32(a,uint32(f)+12)
if uint32(ck)<=uint32(i){goto ai
}
cl=int32(*_u8(a,uint32(c)+4))
if cl&64!=0{goto s
}
cm= *_i32(a,uint32(c))
if cm!=1{goto s
}
D=Fn11467(m,c,1,i,24)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*_i64(a,uint32(D)+8)=0
*_i32(a,uint32(D)+16)=i
co= *_i32(a,uint32(D)+4)
*_i32(a,uint32(D)+4)=co& -513
p=D
b:m.G0=f+16
b=p
goto d
m:bb= *_i32(a,uint32(j)+12)
if bb==0{b=w
goto d
}
e=bb
t:b7= *_i32(a,uint32(e)+4)
if b7!=1{goto u
}
al= *(*int32)(unsafe.Add(a,_consts[11]))
L=0
B= *_i32(a,uint32(e)+36)
if B==L{C=L
goto f
}
am= *_i32(a,uint32(B)+16)
if al==am{goto aj
}
if am&1!=0{goto ak
}
bc=am
al:if bc!=0{C=L
goto f
}
b8= *_i32(a,uint32(B)+8)
b9=Fn15581(m,b8,al)
a=m.M
if b9==0{C=L
goto f
}
bd=1
ca= *_i32(a,uint32(B)+16)
if ca!=0{C=bd
goto f
}
*_i32(a,uint32(B)+16)=al
C=bd
f:be=C
am:if be!=0{goto an
}
ao:cc= *_i32(a,uint32(e)+4)
if cc!=1{goto u
}
bi= *_i32(a,uint32(e)+12)
if bi!=0{e=bi
goto t
}
u:aq=e
ap:bj= *_i32(a,uint32(aq)+24)
if bj!=0{e=bj
goto t
}
bk= *_i32(a,uint32(aq)+20)
if bk!=0{aq=bk
goto ap
}
b=w
goto d
G:aZ=1
goto J
H:aX=0
goto I
K:I=1
goto g
L:I=0
goto g
N:I=0
goto g
P:a6=1
goto S
Q:a4=0
goto R
T:K=1
goto h
U:K=0
goto h
W:K=0
goto h
aj:be=1
goto am
ak:bc=0
goto al
an:an= *_i32(a,uint32(e)+8)
bf=8941779
if an==bf{goto aq
}
if an==0{goto ar
}
ao=an
ap=bf
as:bg=int32(*_u8(a,uint32(ao)))
cb=int32(*_u8(a,uint32(ap)))
if bg!=cb{goto at
}
bh=1
if bg!=0{ao=ao+bh
ap=ap+bh
goto as
}
N=1
i:if N!=0{bl=e
goto o
}
goto ao
aq:N=1
goto i
ar:N=0
goto i
at:N=0
goto i
q:cs= *(*int32)(unsafe.Add(a,_consts[9]))
p=cs
goto b
ad:bo= *_i32(a,uint32(l)+16)
as=bo+P
cf= *_i32(a,uint32(f)+12)
if uint32(as)<uint32(cf){bq=l
br=as
bs=bo
goto af
}
at=as
goto ae
ag:base.MemoryCopy(m,bq+bs+20,ar,P)
goto ah
ai:p=c
goto b
s:o=Fn11462(m,(i+28)&-8)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(o)+16)=i
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
bv= *_i32(a,uint32(c)+16)
if uint32(i)<uint32(bv){goto au
}
bw=bv
av:bx=bw+1
if bx!=0{goto aw
}
ax:cq=int32(*_u8(a,uint32(c)+4))
if cq&64!=0{p=o
goto b
}
cr= *_i32(a,uint32(c))
*_i32(a,uint32(c))=cr-1
p=o
goto b
au:bw=i
goto av
aw:by=20
base.MemoryCopy(m,o+by,c+by,bx)
goto ax
X:d=b+20
Q= *(*int32)(unsafe.Add(a,_consts[12]))
cu=m.G0
q=cu-32
X=0
*_i64(a,uint32(q)+24)=X
*_i64(a,uint32(q)+16)=X
*_i64(a,uint32(q)+8)=X
*_i64(a,uint32(q))=X
av=int32(*_u8(a,uint32(Q)))
if av==0{goto ay
}
cv=int32(*_u8(a,uint32(Q)+1))
if cv!=0{goto az
}
aC=0
aA:bE=aC+1
cy=int32(*_u8(a,uint32(d+aC)))
if cy==av{aC=bE
goto aA
}
R=bE-1
v:bF= *_i32(a,uint32(b)+16)
if uint32(bF)<=uint32(R){aT=d
goto w
}
g=R+d
S=d
E=Q
aB:cz=m.G0
h=cz-32
m.G0=h
aD=int32(*_u8(a,uint32(E)))
if aD!=0{goto aC
}
aD:cB=Fn37989(m,g,base.I32_extend8_s(aD))
a=m.M
T=cB
j:m.G0=h+32
U=T-g
if g!=S{goto aE
}
V=E
aF:r=g+U
aJ=U+S
cF=m.G0
s=cF-32
Z=0
*_i64(a,uint32(s)+24)=Z
*_i64(a,uint32(s)+16)=Z
*_i64(a,uint32(s)+8)=Z
*_i64(a,uint32(s))=Z
aK=int32(*_u8(a,uint32(V)))
if aK==0{goto aG
}
cG=int32(*_u8(a,uint32(V)+1))
if cG!=0{goto aH
}
aR=0
aI:bQ=aR+1
cJ=int32(*_u8(a,uint32(r+aR)))
if cJ==aK{aR=bQ
goto aI
}
aS=bQ-1
x:bR=aS+r
if uint32(d+bF)<=uint32(bR){aT=aJ
goto w
}
cK=32
*_u8(a,uint32(aJ))=uint8(cK)
cL= *(*int32)(unsafe.Add(a,_consts[12]))
g=bR
S=aJ+1
E=cL
goto aB
w:cM=0
*_u8(a,uint32(aT))=uint8(cM)
t=aT-d
cN= *_i32(a,uint32(b)+16)
if t!=cN{goto aJ
}
*_i64(a,uint32(b)+8)=0
cV= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=cV& -513
goto Y
ay:R=0
goto v
az:aw=Q+1
ax=av
aK:bz=q+int32(uint32(ax)>>3)&28
cw= *_i32(a,uint32(bz))
bA=1
*_i32(a,uint32(bz))=int32(int64(cw)|int64(bA<<(uint(ax)%32)))
bB=int32(*_u8(a,uint32(aw)))
if bB!=0{aw=aw+bA
ax=bB
goto aK
}
bC=int32(*_u8(a,uint32(d)))
if bC==0{aB=d
goto y
}
ay=d
az=bC
aL:cx= *_i32(a,uint32(q+int32(uint32(az)>>3)&28))
if int32(uint32(cx)>>(uint(az)%32))&1==0{aB=ay
goto y
}
aA=ay+1
bD=int32(*_u8(a,uint32(aA)))
if bD!=0{ay=aA
az=bD
goto aL
}
aB=aA
y:R=aB-d
goto v
aM:Y=0
*_i64(a,uint32(h)+24)=Y
*_i64(a,uint32(h)+16)=Y
*_i64(a,uint32(h)+8)=Y
*_i64(a,uint32(h))=Y
aE=E+1
aF=aD
aN:bG=h+int32(uint32(aF)>>3)&28
cC= *_i32(a,uint32(bG))
bH=1
*_i32(a,uint32(bG))=int32(int64(cC)|int64(bH<<(uint(aF)%32)))
bI=int32(*_u8(a,uint32(aE)))
if bI!=0{aE=aE+bH
aF=bI
goto aN
}
bJ=int32(*_u8(a,uint32(g)))
if bJ==0{T=g
goto j
}
aG=g
aH=bJ
aO:cD= *_i32(a,uint32(h+int32(uint32(aH)>>3)&28))
if int32(uint32(cD)>>(uint(aH)%32))&1!=0{T=aG
goto j
}
aI=aG+1
bK=int32(*_u8(a,uint32(aI)))
if bK!=0{aG=aI
aH=bK
goto aO
}
T=aI
goto j
aC:cA=int32(*_u8(a,uint32(E)+1))
if cA!=0{goto aM
}
goto aD
aE:if U!=0{goto aP
}
aQ:cE= *(*int32)(unsafe.Add(a,_consts[12]))
V=cE
goto aF
aP:base.MemoryCopy(m,S,g,U)
goto aQ
aG:aS=0
goto x
aH:aL=V+1
aM=aK
aR:bL=s+int32(uint32(aM)>>3)&28
cH= *_i32(a,uint32(bL))
bM=1
*_i32(a,uint32(bL))=int32(int64(cH)|int64(bM<<(uint(aM)%32)))
bN=int32(*_u8(a,uint32(aL)))
if bN!=0{aL=aL+bM
aM=bN
goto aR
}
bO=int32(*_u8(a,uint32(r)))
if bO==0{aQ=r
goto z
}
aN=r
aO=bO
aS:cI= *_i32(a,uint32(s+int32(uint32(aO)>>3)&28))
if int32(uint32(cI)>>(uint(aO)%32))&1==0{aQ=aN
goto z
}
aP=aN+1
bP=int32(*_u8(a,uint32(aP)))
if bP!=0{aN=aP
aO=bP
goto aS
}
aQ=aP
z:aS=aQ-r
goto x
aJ:cO=int32(*_u8(a,uint32(b)+4))
if cO&64!=0{goto A
}
cP= *_i32(a,uint32(b))
if cP!=1{goto A
}
F=Fn11467(m,b,1,t,24)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
*_i64(a,uint32(F)+8)=0
*_i32(a,uint32(F)+16)=t
cR= *_i32(a,uint32(F)+4)
*_i32(a,uint32(F)+4)=cR& -513
W=F
goto p
A:u=Fn11462(m,(t+28)&-8)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(u)+16)=t
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
bS=t+1
if bS!=0{goto aT
}
aU:cT=int32(*_u8(a,uint32(b)+4))
if cT&64!=0{bT=u
goto Z
}
cU= *_i32(a,uint32(b))
*_i32(a,uint32(b))=cU-1
W=u
goto p
aT:base.MemoryCopy(m,u+20,d,bS)
goto aU
aa:bU=6
goto ab
}
func Fn3726(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,Z,b,aa,ab,ac,c,ad,y,ae,z,L,h,p,N,O int32
var A,q,af,r,s,ag,ah,ai,B,P,C,Q,aj,ak,R,S int32
var T,e,D,E,al,am,F,i,U,an,j,ao,t,d,ap,f int32
var k,V,aq,ar,as,W,u,X,l,v,w,at,G,au,av,aw int32
var H,Y,n,I,o,ax,J,ay,az,aA,x,aB,aC int32
var K int64
g=0
Z=m.G0
b=Z-320
m.G0=b
*_i32(a,uint32(b)+308)=g
*_i32(a,uint32(b)+304)=g
*_i64(a,uint32(b)+296)=0
base.MemoryFill(m,b+32,g,int32(256))
aa= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+296
*_i32(a,uint32(b)+12)=b+304
*_i32(a,uint32(b)+8)=b+312
*_i32(a,uint32(b)+4)=b+308
*_i32(a,uint32(b))=b+316
ab=Fn11538(m,aa,8785017,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto b
}
c= *_i32(a,uint32(b)+308)
if c==0{goto j
}
K= *_i64(a,uint32(b)+296)
if base.I32_wrap_i64(K)&1==0{goto k
}
y=1
*_u8(a,uint32(b)+74)=uint8(y)
*_u8(a,uint32(b)+124)=uint8(y)
ae=257
*_u16(a,uint32(b)+72)=uint16(ae)
*_u8(a,uint32(b)+32)=uint8(y)
if K&2==0{h=0
goto e
}
l:z=1
*_u8(a,uint32(b)+124)=uint8(z)
L=257
*_u16(a,uint32(b)+75)=uint16(L)
*_u16(a,uint32(b)+66)=uint16(L)
*_i32(a,uint32(b)+91)=16843009
*_u8(a,uint32(b)+45)=uint8(z)
h=z
e:p= *_i32(a,uint32(b)+304)
if p==0{goto f
}
N=p&3
O= *_i32(a,uint32(b)+312)
if 4<=uint32(p){goto m
}
P=g
n:C=P+O
Q=N
o:aj=int32(*_u8(a,uint32(C)))
ak=0
*_u8(a,uint32(aj+(b+32)))=uint8(ak)
R=1
S=Q-R
if S!=0{C=C+R
Q=S
goto o
}
f:T=0
e= *_i32(a,uint32(b)+316)
D=T
E=T
p:al=int32(*_u8(a,uint32(E+e)))
am=int32(*_u8(a,uint32(al+(b+32))))
if am!=0{goto q
}
F=1
r:if uint32(F^-25)<uint32(D){goto c
}
i=D+F
U=E+1
if c!=U{D=i
E=U
goto p
}
if h==0{t=i
goto d
}
an=int32(*_u8(a,uint32(e)))
if an==32{goto s
}
j=i
t:if c==1{t=j
goto d
}
ao=int32(*_u8(a,uint32(e+c-1)))
if ao!=32{t=j
goto d
}
if 4294967269<uint32(j){goto c
}
t=j+2
d:d=Fn11462(m,(t+28)&-8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
k=int32(*_u8(a,uint32(e)))
if h&base.B2i32(k==32)==0{goto u
}
v:ar=int32(*_u8(a,uint32(k&15)+uint32(_consts[13])))
*_u8(a,uint32(d+22))=uint8(ar)
as=int32(*_u8(a,uint32(int32(uint32(k)>>4))+uint32(_consts[13])))
*_u8(a,uint32(d+21))=uint8(as)
W=92
u=3
w: *_u8(a,uint32(f))=uint8(W)
X=1
if c==X{x=u
goto g
}
if 3<=uint32(c){goto x
}
n=u
I=X
y:o=int32(*_u8(a,uint32(I+e)))
ax=int32(*_u8(a,uint32(o+(b+32))))
if ax!=0{goto h
}
if h==0{goto i
}
if I+1!=c{goto i
}
if o==32{goto h
}
i: *_u8(a,uint32(n+f))=uint8(o)
x=n+1
g: *_i32(a,uint32(d)+16)=x
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
aB=0
*_u8(a,uint32(x+f))=uint8(aB)
b:m.G0=b+320
return
a:return
j: *_i32(a,uint32(l1)+8)=6
ad= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l1))=ad
goto b
k:if K&2!=0{goto l
}
base.MemoryFill(m,b+32,int32(1),int32(256))
h=0
goto e
m:A=g
z:q=A+O
af=int32(*_u8(a,uint32(q)))
r=b+32
s=0
*_u8(a,uint32(af+r))=uint8(s)
ag=int32(*_u8(a,uint32(q+1)))
*_u8(a,uint32(ag+r))=uint8(s)
ah=int32(*_u8(a,uint32(q+2)))
*_u8(a,uint32(ah+r))=uint8(s)
ai=int32(*_u8(a,uint32(q+3)))
*_u8(a,uint32(ai+r))=uint8(s)
B=A+4
if p&-4!=B{A=B
goto z
}
if N==0{goto f
}
P=B
goto n
c:Fn11511(m,1,8841766,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
q:F=3
goto r
s:if 4294967269<uint32(i){goto c
}
j=i+2
goto t
u:V=1
aq=int32(*_u8(a,uint32(b+32+k)))
if aq&V==0{W=k
u=V
goto w
}
goto v
x:l=u
v=0
A:w=int32(*_u8(a,uint32(v+(e+1))))
at=int32(*_u8(a,uint32(w+(b+32))))
if at==1{goto B
}
*_u8(a,uint32(l+f))=uint8(w)
H=l+1
C:Y=v+1
if c-2!=Y{l=H
v=Y
goto A
}
n=H
I=v+2
goto y
B:G=l+f
au=92
*_u8(a,uint32(G))=uint8(au)
av=int32(*_u8(a,uint32(w&15)+uint32(_consts[13])))
*_u8(a,uint32(G+2))=uint8(av)
aw=int32(*_u8(a,uint32(int32(uint32(w)>>4))+uint32(_consts[13])))
*_u8(a,uint32(G+1))=uint8(aw)
H=l+3
goto C
h:J=n+f
ay=92
*_u8(a,uint32(J))=uint8(ay)
az=int32(*_u8(a,uint32(o&15)+uint32(_consts[13])))
*_u8(a,uint32(J+2))=uint8(az)
aA=int32(*_u8(a,uint32(int32(uint32(o)>>4))+uint32(_consts[13])))
*_u8(a,uint32(J+1))=uint8(aA)
x=n+3
goto g
}
func Fn4340(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,al,a3,a4,a5,a6,c,a7,am,d,an,l,z,a8,ao,A int32
var e,O,P,n,ap,o,aq,B,a9,ar,ba,as,bb,p,at,C int32
var D,E,au,av,aw,ax,Q,R,S,ay,az,aA,b,F,q,G int32
var T,H,U,r,s,V,W,X,I,aB,aC,t,Y,bc,u,aD int32
var Z,aE,aF,aG,aa,aH,bd,ab,be,ac,ad,aI,aJ,aK,ae,aL int32
var bf,af,v,aM,J,bg,aN,bh,bi,bj,w,aO,ag,aP,K,aQ int32
var aR,aS,ah,aT,ai,aU,aV,aW,aX,L,aY,bk,bl,g,h,bm int32
var bn,N,j,k,aZ,x,bo,y,bp,bq,br,bs,bt,bu,bv,bw int32
var a0,aj,ak,a1,bx,a2,f,by,bz,bA,bB int32
_=bm
i=0
al=l1-l0
if al<13{j=i
goto c
}
a3= *_i32(a,uint32(l0))
if a3|32!=120{j=i
goto c
}
a4= *_i32(a,uint32(l0)+4)
if a4|32!=110{j=i
goto c
}
a5= *_i32(a,uint32(l0)+8)
if a5!=45{j=i
goto c
}
a6= *_i32(a,uint32(l0)+12)
if a6!=45{j=i
goto c
}
c=l0+16
a7=m.G0
am=16384
d=a7-am
m.G0=d
an=d+am
l=(l1-c)>>2
if l==0{goto k
}
z=l<<2
r:a8= *_i32(a,uint32(c-4+z))
if a8!=45{goto s
}
A=z+c-4
if uint32(A)<=uint32(c){ax=A
goto l
}
e=d
O=c
P=d
n=an
t:ap= *_i32(a,uint32(O))
if 127<uint32(ap){goto u
}
if uint32(P)<uint32(n){goto v
}
o=n-e
aq=o<<1
if e==d{goto w
}
ar=Fn4328(m,e,aq)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if ar!=0{p=ar
goto g
}
as=Fn4330(m,e)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if as!=0{C=e
D=as
E=n
goto h
}
f:N=2
m:m.G0=d+16384
if N!=0{j=N
goto c
}
return 0
c:k=al>>2
aZ= *_i32(a,uint32(l2)+8)
x=0
bo=m.G0
y=bo-16
m.G0=y
*_i32(a,uint32(y)+12)=l0
if aZ&4!=0{goto x
}
if uint32(k)<4{goto d
}
bt= *_i32(a,uint32(l0))
if bt|32!=120{goto d
}
bu= *_i32(a,uint32(l0)+4)
if bu|32!=110{goto d
}
bv= *_i32(a,uint32(l0)+8)
if bv!=45{goto d
}
bw= *_i32(a,uint32(l0)+12)
if bw!=45{goto d
}
f=x
b:m.G0=y+16
if f==0{goto y
}
by= *_i32(a,uint32(l2)+4)
bz= *_i32(a,uint32(l2))
bA=m.T0[bz].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,k,by,j)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
return bA
e:if g==d{N=h
goto m
}
bm=Fn4330(m,g)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
N=h
goto m
n:g=b
h=12
goto e
o:if S==c{goto z
}
az=S+4
A:aA=(az-c)>>2
if uint32(aA)<uint32(l){goto B
}
L=Q
aY=R
C:bk=Fn4344(m,L,(aY-L)>>2,l2)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
g=L
h=bk
goto e
l:Q=d
R=d
S=ax
ay=an
goto o
k:ax=c
goto l
s:ao=z-4
if ao!=0{z=ao
goto r
}
goto k
D:Q=C
R=av
S=A
ay=E
goto o
u:g=e
h=12
goto e
h: *_i32(a,uint32(D))=ap
au=4
av=D+au
aw=O+au
if uint32(aw)<uint32(A){e=C
O=aw
P=av
n=E
goto t
}
goto D
v:C=e
D=P
E=n
goto h
g:at=p+o
if at==0{goto f
}
C=p
D=at
E=p+o>>1<<2
goto h
w:B=Fn4327(m,aq)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if B==0{goto f
}
if o==0{p=B
goto g
}
base.MemoryCopy(m,B,e,o)
p=B
goto g
a:return 0
z:az=c
goto A
B:b=Q
F=R
q=ay
G=72
T=aA
H=i
U=128
E:r=36
s=1
V=H
W=c+T<<2
X=T
F:I= *_i32(a,uint32(W))
if uint32(I-48)<=9{goto G
}
aB=I-65
if uint32(aB)<26{t=aB
goto p
}
aC=I-97
if 25<uint32(aC){goto n
}
t=aC
p:Y=13
bc=base.I32_div_u_s(V^-1,s)
if uint32(bc)<uint32(t){goto H
}
u=s*t+V
if uint32(G+26)<=uint32(r){goto I
}
aD=r+(0-G)
J:if uint32(r)<=uint32(G){goto K
}
Z=aD
L:if uint32(Z)<=uint32(t){goto M
}
aG=(F-b)>>2
aa=aG+1
aH=0
if H!=0{goto N
}
bd=base.I32_div_u_s(u,int32(700))
ab=bd
O:be=base.I32_div_u_s(ab,aa)
ac=ab+be
if 456<=uint32(ac){goto P
}
ae=ac
aL=aH
Q:bf=base.I32_div_u_s(ae*36&65532,(ae+38)&65535)
af=base.I32_div_u_s(u,aa)
if uint32(U^-1)<uint32(af){goto R
}
if uint32(F)<uint32(q){goto S
}
v=q-b
aM=v<<1
if b==d{goto T
}
aN=Fn4328(m,b,aM)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if aN!=0{w=aN
goto i
}
bi=Fn4330(m,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
aO=b
ag=bi
aP=q
U:if ag==0{goto f
}
K=aO
aQ=ag
aR=aP
V:aS=af+U
ah=u-af*aa
aT=2
ai=K+ah<<(uint(aT)%32)
aU=(aG-ah)<<(uint(aT)%32)
if aU!=0{goto W
}
X: *_i32(a,uint32(ai))=aS
aV=aQ+4
aW=1
aX=X+aW
if uint32(aX)<uint32(l){b=K
F=aV
q=aR
G=aL+bf
T=aX
H=ah+aW
U=aS
goto E
}
L=K
aY=aV
goto C
G:t=I-22
goto p
H:g=b
h=Y
goto e
I:aD=26
goto J
K:Z=1
goto L
M:aE=36-Z
if int64(uint64(base.I64_extend_i32_u(aE)*base.I64_extend_i32_u(s))>>32)!=0{goto Y
}
aF=X+1
if uint32(aF)<uint32(l){r=r+36
s=s*aE
V=u
W=W+4
X=aF
goto F
}
goto n
Y:g=b
h=Y
goto e
N:ab=int32(uint32(u-H)>>1)
goto O
P:ad=ac
aI=aH
Z:aJ=aI+36
aK=base.I32_div_u_s(ad,int32(35))
if 15959<uint32(ad){ad=aK
aI=aJ
goto Z
}
ae=aK
aL=aJ
goto Q
R:g=b
h=Y
goto e
S:K=b
aQ=F
aR=q
goto V
i:aO=w
ag=w+v
aP=w+v>>1<<2
goto U
T:J=Fn4327(m,aM)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if J==0{goto f
}
if v==0{w=J
goto i
}
base.MemoryCopy(m,J,b,v)
w=J
goto i
W:base.MemoryCopy(m,ai+4,ai,aU)
goto X
j:f=1
goto b
d:a0=k<<2
if a0==0{goto j
}
aj=l0
aa: *_i32(a,uint32(y)+12)=aj+4
ak=0
a1= *_i32(a,uint32(aj))
if a1==46{f=ak
goto b
}
bx=Fn4351(m,a1)
a=m.M
switch bx-1{case 0:goto ab
default:f=ak
goto b
case 4:goto q
}
x:if 5<=uint32(k){goto ac
}
if k==0{goto j
}
ad:br= *_i32(a,uint32(l0))
if br==45{f=x
goto b
}
bs= *_i32(a,uint32(l0+k<<2-4))
if bs!=45{goto d
}
f=x
goto b
ac:bp= *_i32(a,uint32(l0)+12)
if bp==45{f=x
goto b
}
bq= *_i32(a,uint32(l0)+16)
if bq!=45{goto ad
}
f=x
goto b
q:a2= *_i32(a,uint32(y)+12)
if uint32(a2)<uint32(l0+a0){aj=a2
goto aa
}
goto j
ab:if aZ&32!=0{f=ak
goto b
}
goto q
y:return 11
}
func Fn4493(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,bg,bh,bi,b,an,ao,ap,aq,ar,I,as,J,K,at,au int32
var av,aw,ax,L,ay,az,i,bj,p,bk,bl,aA,B,aB,N,bm int32
var q,bn,aC,bo,O,bp,bq,r,c,s,j,aD,aE,aF,br,k int32
var aG,P,t,e,Q,R,bs,S,bt,T,bu,aH,aI,bv,C,U int32
var aJ,aK,V,bw,f,bx,aL,W,u,g,X,Y,by,Z,bz,aa int32
var bA,aM,aN,bB,D,ab,aO,aP,ac,bC,aQ,ad,v,h,ae,af int32
var bD,ag,bE,ah,bF,aR,aS,bG,E,ai,aT,aU,aj,bH,aV,aW int32
var aX,aY,F,ak,bI,w,bJ,aZ,bK,al,bL,bM,x,y,bN,a0 int32
var bO,a1,bP,bQ,bR,bS,a2,bT,bU,a3,bV,d,l,z,a4,a5 int32
var bW,bX,bY,bZ,G,b0,b1,b2,b3,a6,b4,b5,b6,b7,b8,n int32
var b9,ca,cb,cc,cd,ce,cf,cg,a7,a8,ch,ci,cj,ck,cl,cm int32
var cn,a9,co,ba,cp,bb,bc,cq,bd,cr,cs,ct,cu,cv,cw,cx int32
var cy,cz,cA,cB,cC,cD,cE,be,bf,H,cF,cG,A int32
var am int64
_,_=b1,ca
o=0
bg=m.G0
bh=m.G4
if bg-bh<65536{goto q
}
bi=m.G0
b=bi-32
m.G0=b
an=0
*_i32(a,uint32(b)+24)=an
if l2==an{A=o
goto b
}
ao=int32(*_u8(a,uint32(l2)))
if ao==0{A=o
goto b
}
ap= *_i32(a,uint32(l0))
aq=1
ar=int32(*_u8(a,uint32(ap)))
I=aq
as=ao
J=l2
r:if ar!=0{goto s
}
L=I
t:ay=int32(*_u8(a,uint32(J)+1))
if ay!=0{I=L
as=ay
J=J+1
goto r
}
az=L<<1
i=Fn11475(m,az,4)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if i==0{A=o
goto b
}
p=Fn11475(m,az,4)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if p==0{goto u
}
aA= *_i32(a,uint32(l0))
B=b+24
if l2!=0{N=l2
goto k
}
aB= *_i32(a,uint32(B))
if aB!=0{N=aB
goto k
}
r=0
g:if r==0{goto v
}
c=r
s=p
j=i
aD=0
w:aE=61
aF=Fn37989(m,c,aE)
a=m.M
br=int32(*_u8(a,uint32(aF)))
if br==aE{goto x
}
k=0
y: *_i32(a,uint32(b)+28)=k
if k!=0{goto z
}
aQ=Fn37997(m,c)
a=m.M
if aQ!=0{goto A
}
aj=c
B:bH=0
*_u8(a,uint32(aj))=uint8(bH)
*_i32(a,uint32(j+4))=9844351
*_i32(a,uint32(j))=c
*_i32(a,uint32(s))=aj-c
aV=0
C: *_i32(a,uint32(s+4))=aV
aW=8
aX=aD+2
aY= *_i32(a,uint32(l0))
F=b+24
ak= *_i32(a,uint32(F))
if ak!=0{goto D
}
x=0
h:if x!=0{c=x
s=s+aW
j=j+aW
aD=aX
goto w
}
y=aX
E:bN=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
if bN&1!=0{goto F
}
a0=28086528
G:am= *_i64(a,uint32(a0))
if base.B2i32(0<=am)&base.B2i32(uint32(y)<=uint32(base.I32_wrap_i64(am)<<1))==0{goto H
}
a1= *_i32(a,uint32(l0)+12)
switch a1{case 0:d=23254548
goto i
case 1:goto I
default:}
bR= *_i32(a,uint32(l0)+8)
bS=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
a2=Fn4434(m,i,p,y,bR,a1,bS,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if a2!=0{d=a2
goto i
}
bU=int32(*_u8(a,uint32(l0)+20))
if bU==1{goto J
}
K:d=23254548
i:if y==0{H=d
goto j
}
l=i
z=p
a4=0
L:if d==23254548{goto l
}
a5= *_i32(a,uint32(l0)+4)
if a5==23254548{goto l
}
*_i32(a,uint32(b)+16)=0
bW= *_i32(a,uint32(l))
bX= *_i32(a,uint32(z))
bY= *(*int32)(unsafe.Add(a,_consts[16]))
bZ= *(*int32)(unsafe.Add(a,_consts[17]))
G=Fn4756(m,bW,bX,d,a5,bY,bZ,b+16)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=27983540
b2= *(*int32)(unsafe.Add(a,_consts[18]))
b3= *_i32(a,uint32(b)+16)
*(*int32)(unsafe.Add(a,_consts[18]))=b2+b3
*_i32(a,uint32(b)+16)=0
a6=4
b4= *_i32(a,uint32(l+a6))
b5= *_i32(a,uint32(z+a6))
b6= *_i32(a,uint32(l0)+4)
b7= *(*int32)(unsafe.Add(a,_consts[16]))
b8= *(*int32)(unsafe.Add(a,_consts[17]))
n=Fn4756(m,b4,b5,d,b6,b7,b8,b+16)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=27983540
cb= *(*int32)(unsafe.Add(a,_consts[18]))
cc= *_i32(a,uint32(b)+16)
*(*int32)(unsafe.Add(a,_consts[18]))=cb+cc
cd= *_i32(a,uint32(n)+16)
ce=Fn11472(m,n+20,cd)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(b)+28)=ce
cg= *_i32(a,uint32(l0)+16)
a7=20
a8=G+a7
ch= *_i32(a,uint32(n)+16)
ci= *(*int32)(unsafe.Add(a,_consts[19]))
cj=m.T0[ci].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,cg,a8,b+28,ch,b+a7)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj!=0{goto M
}
N:a9= *_i32(a,uint32(G)+4)
if a9&64!=0{goto m
}
if a9&128!=0{goto O
}
Fn11415(m,G)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
m:ba= *_i32(a,uint32(n)+4)
if ba&64!=0{goto c
}
if ba&128!=0{goto P
}
Fn11415(m,n)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
c:cC= *_i32(a,uint32(b)+28)
Fn11415(m,cC)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *(*int32)(unsafe.Add(a,_consts[20]))
if cE==0{goto Q
}
H=0
j:Fn11415(m,i)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Fn11415(m,p)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
A=H
b:m.G0=b+32
return A
q:base.Wasm_trap_unreachable()
for{}
s:K=ap+aq
at=I
au=ar
R:av=255
aw=at+base.B2i32(as&av==au&av)
ax=int32(*_u8(a,uint32(K)))
if ax!=0{K=K+1
at=aw
au=ax
goto R
}
L=aw
goto t
a:return 0
u:Fn11415(m,i)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
A=o
goto b
k:bm=Fn38005(m,N,aA)
a=m.M
q=bm+N
bn=int32(*_u8(a,uint32(q)))
if bn==0{goto S
}
bo=Fn37992(m,q,aA)
a=m.M
O=bo+q
bp=int32(*_u8(a,uint32(O)))
if bp!=0{goto T
}
*_i32(a,uint32(B))=0
r=q
goto g
S:aC=0
*_i32(a,uint32(B))=aC
r=aC
goto g
T:bq=0
*_u8(a,uint32(O))=uint8(bq)
*_i32(a,uint32(B))=O+1
r=q
goto g
v:y=0
goto E
x:k=aF
goto y
z:aG=k-c
if aG!=0{goto U
}
V=c
V:bw=0
*_u8(a,uint32(V))=uint8(bw)
*_i32(a,uint32(j))=c
*_i32(a,uint32(s))=V-c
f=k+1
*_i32(a,uint32(b)+28)=f
bx=0
*_u8(a,uint32(k))=uint8(bx)
*_i32(a,uint32(j+4))=f
aL=Fn37997(m,f)
a=m.M
if aL!=0{goto W
}
ac=f
X:bC=0
*_u8(a,uint32(ac))=uint8(bC)
aV=ac-f
goto C
U:P=aG
t=c
e=c
Y:Q=P-1
R=int32(*_u8(a,uint32(e)))
if R==43{goto Z
}
if uint32(Q)<2{goto d
}
if R!=37{goto d
}
S=int32(*_u8(a,uint32(e)+1))
bt=Fn37837(m,S)
a=m.M
if bt==0{goto d
}
T=int32(*_u8(a,uint32(e)+2))
bu=Fn37837(m,T)
a=m.M
if bu==0{goto d
}
aH=6
aI=9
bv=int32(uint32(T)>>(uint(aH)%32))*aI+(T&15|(int32(uint32(S)>>(uint(aH)%32))*aI+S)<<4)
*_u8(a,uint32(t))=uint8(bv)
C=P-3
U=e+2
n:aJ=1
aK=t+aJ
if C!=0{P=C
t=aK
e=U+aJ
goto Y
}
V=aK
goto V
Z:bs=32
*_u8(a,uint32(t))=uint8(bs)
C=Q
U=e
goto n
d: *_u8(a,uint32(t))=uint8(R)
C=Q
U=e
goto n
W:W=aL
u=f
g=f
aa:X=W-1
Y=int32(*_u8(a,uint32(g)))
if Y==43{goto ab
}
if uint32(X)<2{goto e
}
if Y!=37{goto e
}
Z=int32(*_u8(a,uint32(g)+1))
bz=Fn37837(m,Z)
a=m.M
if bz==0{goto e
}
aa=int32(*_u8(a,uint32(g)+2))
bA=Fn37837(m,aa)
a=m.M
if bA==0{goto e
}
aM=6
aN=9
bB=int32(uint32(aa)>>(uint(aM)%32))*aN+(aa&15|(int32(uint32(Z)>>(uint(aM)%32))*aN+Z)<<4)
*_u8(a,uint32(u))=uint8(bB)
D=W-3
ab=g+2
o:aO=1
aP=u+aO
if D!=0{W=D
u=aP
g=ab+aO
goto aa
}
ac=aP
goto X
ab:by=32
*_u8(a,uint32(u))=uint8(by)
D=X
ab=g
goto o
e: *_u8(a,uint32(u))=uint8(Y)
D=X
ab=g
goto o
A:ad=aQ
v=c
h=c
ac:ae=ad-1
af=int32(*_u8(a,uint32(h)))
if af==43{goto ad
}
if uint32(ae)<2{goto f
}
if af!=37{goto f
}
ag=int32(*_u8(a,uint32(h)+1))
bE=Fn37837(m,ag)
a=m.M
if bE==0{goto f
}
ah=int32(*_u8(a,uint32(h)+2))
bF=Fn37837(m,ah)
a=m.M
if bF==0{goto f
}
aR=6
aS=9
bG=int32(uint32(ah)>>(uint(aR)%32))*aS+(ah&15|(int32(uint32(ag)>>(uint(aR)%32))*aS+ag)<<4)
*_u8(a,uint32(v))=uint8(bG)
E=ad-3
ai=h+2
p:aT=1
aU=v+aT
if E!=0{ad=E
v=aU
h=ai+aT
goto ac
}
aj=aU
goto B
ad:bD=32
*_u8(a,uint32(v))=uint8(bD)
E=ae
ai=h
goto p
f: *_u8(a,uint32(v))=uint8(af)
E=ae
ai=h
goto p
D:bI=Fn38005(m,ak,aY)
a=m.M
w=bI+ak
bJ=int32(*_u8(a,uint32(w)))
if bJ==0{goto ae
}
bK=Fn37992(m,w,aY)
a=m.M
al=bK+w
bL=int32(*_u8(a,uint32(al)))
if bL!=0{goto af
}
*_i32(a,uint32(F))=0
x=w
goto h
ae:aZ=0
*_i32(a,uint32(F))=aZ
x=aZ
goto h
af:bM=0
*_u8(a,uint32(al))=uint8(bM)
*_i32(a,uint32(F))=al+1
x=w
goto h
F:a0=28087568
goto G
H: *_i64(a,uint32(b))=am
Fn10898(m,0,2,9465624,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
H=o
goto j
I:bP= *_i32(a,uint32(l0)+8)
bQ= *_i32(a,uint32(bP))
d=bQ
goto i
J:a3=0
Fn10898(m,a3,2,8856422,a3)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto K
l:bb= *_i32(a,uint32(l))
bc=4
cq= *_i32(a,uint32(l+bc))
bd=z+bc
cr= *_i32(a,uint32(bd))
cs=Fn11472(m,cq,cr)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_i32(a,uint32(b)+28)=cs
cu= *_i32(a,uint32(l0)+16)
cv= *_i32(a,uint32(bd))
cw= *(*int32)(unsafe.Add(a,_consts[19]))
cx=m.T0[cw].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,cu,bb,b+28,cv,b+20)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx==0{goto c
}
cz= *_i32(a,uint32(b)+28)
cA= *_i32(a,uint32(b)+20)
Fn11036(m,bb,cz,cA,l1)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto c
M:cl= *_i32(a,uint32(b)+28)
cm= *_i32(a,uint32(b)+20)
Fn11036(m,a8,cl,cm,l1)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto N
O:Fn38023(m,G)
a=m.M
goto m
P:Fn38023(m,n)
a=m.M
goto c
Q:be=8
bf=a4+2
if uint32(y)<=uint32(bf){H=d
goto j
}
l=l+be
z=z+be
a4=bf
goto L
}
func Fn6245(m*base.Module,l0 int32,l1 int32){a:=m.M
var ac,c,ad,ae,af,u,ag,ah,v,ai,aj,b,ak,al,am,an int32
var ao,ap,i,w,aq,x,ar,as,at,j,y,z,k,au,A,av int32
var aw,ax,d,ay,az,B,aA,l,aB,C,aC,aD,aE,aF,aG,aH int32
var f,e,n,D,E,F,aI,G,H,I,J,K,o,L,N,O int32
var P,aJ,Q,p,R,aK,aL,aM,aN,S,aO,aP,aQ,aR,aS,T int32
var aT,q,aU,aV,aW,U,r,aX,V,aY,W,aZ,a0,a1,s,g int32
var X,a2,a3,a4,a5,a6,a7,a8,a9,Y,ba,Z,bb,bc,aa,bd int32
var be,bf,bg,h,bh,t,bi,ab,bj,bk int32
var bl,bm,bn int64
_=al
ac=m.G0
c=ac-4128
m.G0=c
ad= *_i32(a,uint32(l0)+28)
ae=int32(*_u8(a,uint32(l0)+24))
af= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(c)+4)=af
*_i32(a,uint32(c))=c+24
if ae==8{goto k
}
u=0
l:ag=Fn11539(m,ad,u,9242667,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag== -1{goto f
}
v= *_i32(a,uint32(c)+24)
ai=int32(*_u8(a,uint32(v)+8))
if ai==8{goto m
}
n:ak= *(*int32)(unsafe.Add(a,_consts[22]))
al=Fn11970(m,ak,8421528,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+4128
return
o: *_i32(a,uint32(c)+16)=2
i=int32(*_u16(a,uint32(b)+148))
if i&1==0{g=i
goto c
}
if i&2!=0{goto p
}
aD=Fn6489(m,b,9835908,14)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD<0{goto q
}
aF=Fn6487(m,b,c+32,4095,c+28)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF<0{goto d
}
aH=int32(*_u8(a,uint32(c)+32))
if aH!=42{goto d
}
f=c+32|1
g:e=f+1
n=int32(*_i8(a,uint32(f)))
D=n&255
if D==32{f=e
goto g
}
if 4294967290<uint32(n-14){f=e
goto g
}
E=1
switch D-43{case 0:F=E
goto h
default:case 2:goto r
}
G=e-1
H=n
I=E
s:J=0
K=H-48
if uint32(K)<=9{goto t
}
p=J
u:if I!=0{goto v
}
R=p
w:if R<0{goto d
}
aK= *_i32(a,uint32(b)+152)
if aK==0{goto x
}
aO=Fn13254(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(c)+16)=775
*_i32(a,uint32(c)+8)=aO
aQ=Fn6244(m,l0,l1,b,c+8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn6591(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
T=0
*_u8(a,uint32(b)+93)=uint8(T)
aT=int32(*_u16(a,uint32(b)+148))
q=aT& -2
*_u16(a,uint32(b)+148)=uint16(q)
if aQ<T{r=q
goto i
}
g=q
c:if g&2!=0{goto y
}
z:h= *_i32(a,uint32(c)+8)
bh=int32(*_u8(a,uint32(c)+16))
if bh!=10{goto A
}
t= *_i32(a,uint32(h)+8)
bi= *_i32(a,uint32(h)+12)
ab= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l1)+8)=ab
*_i32(a,uint32(l1)+4)=bi
*_i32(a,uint32(l1))=t
if ab&65280!=0{goto B
}
C:Fn13803(m,c+8)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
k:u=l0+16
goto l
a:return
D:an=Fn6590(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if 0<=an{goto o
}
Fn6055(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto f
m:aj= *_i32(a,uint32(v))
b= *_i32(a,uint32(aj-8))
if b!=0{goto D
}
goto n
p:w= *_i32(a,uint32(b)+164)
if w!=0{goto E
}
F:Fn13748(m,b+164,14)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+164)
at= *_i32(a,uint32(b)+168)
j=at
y=as
G:z=j+y
bl= *(*int64)(unsafe.Add(a,_consts[23]))
*_i64(a,uint32(z)+6)=bl
bm= *(*int64)(unsafe.Add(a,_consts[24]))
*_i64(a,uint32(z))=bm
*_i32(a,uint32(b)+168)=j+14
k=Fn6595(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
A=0
*_i32(a,uint32(k)+8)=A
*_i32(a,uint32(k))=A
av=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(k)+4)=uint8(av)
aw=int32(*_u16(a,uint32(b)+148))
ax=aw&65534
*_u16(a,uint32(b)+148)=uint16(ax)
d= *_i32(a,uint32(l0)+16)
ay=int32(*_u8(a,uint32(l0)+24))
if ay!=10{goto H
}
l= *_i32(a,uint32(d)+8)
aB= *_i32(a,uint32(d)+12)
C= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l1)+8)=C
*_i32(a,uint32(l1)+4)=aB
*_i32(a,uint32(l1))=l
if C&65280==0{goto b
}
aC= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aC+1
goto b
E:aq= *_i32(a,uint32(b)+172)
x= *_i32(a,uint32(b)+168)
if 14<uint32(aq-x){j=x
y=w
goto G
}
goto F
H:az= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=B
*_i32(a,uint32(l1)+4)=az
*_i32(a,uint32(l1))=d
if B&65280==0{goto b
}
aA= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aA+1
goto b
q: *_i32(a,uint32(l1)+8)=2
goto b
i:aX=int32(*_u8(a,uint32(c)+17))
if aX==0{s=r
goto j
}
V= *_i32(a,uint32(c)+8)
aY= *_i32(a,uint32(V))
W=aY-1
*_i32(a,uint32(V))=W
if W!=0{s=r
goto j
}
aZ= *_i32(a,uint32(c)+8)
Fn13802(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=int32(*_u16(a,uint32(b)+148))
s=a1
j: *_i32(a,uint32(c)+16)=2
g=s
goto c
d:Fn6591(m,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=0
*_u8(a,uint32(b)+93)=uint8(aV)
aW=int32(*_u16(a,uint32(b)+148))
U=aW& -2
*_u16(a,uint32(b)+148)=uint16(U)
r=U
goto i
h:aI=int32(*_i8(a,uint32(e)))
G=e
H=aI
I=F
goto s
r:F=0
goto h
t:o=G+1
L=K
N=J
I:O=10
P=N*O-L
aJ=int32(*_i8(a,uint32(o)))
Q=aJ-48
if uint32(Q)<uint32(O){o=o+1
L=Q
N=P
goto I
}
p=P
goto u
v:R=0-p
goto w
x: *_i32(a,uint32(c)+16)=7
*_i32(a,uint32(c)+8)=23707240
Fn6591(m,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=0
*_u8(a,uint32(b)+93)=uint8(aM)
aN=int32(*_u16(a,uint32(b)+148))
S=aN& -2
*_u16(a,uint32(b)+148)=uint16(S)
g=S
goto c
y:X= *_i32(a,uint32(b)+168)
if X==0{goto J
}
a2= *_i32(a,uint32(b)+164)
a3=Fn6489(m,b,a2,X)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3<0{goto e
}
a5=Fn13254(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(c)+16)=775
*_i32(a,uint32(c)+8)=a5
a7=Fn6244(m,l0,l1,b,c+8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{goto K
}
a9=int32(*_u8(a,uint32(c)+17))
if a9==0{goto e
}
Y= *_i32(a,uint32(c)+8)
ba= *_i32(a,uint32(Y))
Z=ba-1
*_i32(a,uint32(Y))=Z
if Z!=0{goto e
}
bb= *_i32(a,uint32(c)+8)
Fn13802(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
e: *_i32(a,uint32(c)+16)=2
K:aa= *_i32(a,uint32(b)+164)
if aa!=0{goto L
}
M: *_i64(a,uint32(b)+168)=0
N:Fn6591(m,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf=int32(*_u16(a,uint32(b)+148))
bg=bf&65533
*_u16(a,uint32(b)+148)=uint16(bg)
goto z
J: *_i32(a,uint32(c)+16)=7
*_i32(a,uint32(c)+8)=23707240
goto N
L:Fn11415(m,aa)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+164)=0
goto M
A:bn= *_i64(a,uint32(c)+12)
*_i64(a,uint32(l1)+4)=bn
*_i32(a,uint32(l1))=h
goto b
B:bj= *_i32(a,uint32(t))
*_i32(a,uint32(t))=bj+1
goto C
}
func Fn6403(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,aV,b,P,aW,o,aX,aY,Q,R,aZ,p,q,a0,S,a1 int32
var a2,r,a3,a4,T,U,a5,V,d,W,X,Y,a6,g,Z,a7 int32
var h,aa,a8,f,ab,ac,a9,ba,e,ad,bb,bc,c,ae,af,ag int32
var s,t,ah,bd,ai,be,aj,u,ak,v,bf,bg,al,bh,bi,am int32
var an,ao,w,x,ap,bj,aq,bk,ar,y,as,z,bl,bm,at,bn int32
var bo,bp,A,au,av,aw,B,C,ax,bq,ay,br,az,D,aA,E int32
var aB,bs,F,aC,aD,aE,G,H,aF,bt,aG,bu,aH,I,aI,J int32
var bv,aJ,bw,bx,by,aK,aL,aM,aN,aO,aP,bz,bA,bB,bC,bD int32
var bE,bF,bG,bH,bI,bJ,bK,bL,aQ,aR,i,j,k,l,bM,aS int32
var aT,bN,aU,bO,bP,K,bQ,bR,L,N,O,bS int64
n=0
aT=0
aV=m.G0
b=aV-48
m.G0=b
*_i32(a,uint32(b)+40)=n
*_i64(a,uint32(b)+32)=aT
*_i64(a,uint32(b))=aT
P= *_i32(a,uint32(l0)+28)
if uint32(P-5)<=4294967293{goto n
}
o=l0+48
aX=int32(*_u8(a,uint32(l0)+56))
if aX==6{goto o
}
Q=1
R=Fn11520(m,o,Q)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if R==0{aQ=o
aR=Q
goto d
}
p=R
p:q=l0- -64
a0=int32(*_u8(a,uint32(l0)+72))
if a0==4{goto q
}
S=2
a1=Fn11526(m,q,b,S)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{goto e
}
i=q
j=0
k=S
l=9
c:Fn11503(m,l,k,0,j,i)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aS= -1
r:m.G0=b+48
return aS
n:Fn11502(m,3,4)
a=m.M
aW=m.ExcPending
if aW==0{i=n
j=0
k=n
l=1
goto c
}
a:return 0
d:i=aQ
j=4
k=aR
l=9
goto c
o:aY= *_i32(a,uint32(o))
p=aY
goto p
e:r=l0+80
a3=int32(*_u8(a,uint32(l0)+88))
if a3==6{goto s
}
T=3
U=Fn11520(m,r,T)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if U==0{aQ=r
aR=T
goto d
}
V=U
t:d=b+8
if P==3{g=0
goto f
}
W=l0+96
X=7
Y=int32(*_u8(a,uint32(l0)+104))
if Y!=X{goto u
}
a6= *_i32(a,uint32(W))
g=a6
f:Z=0
a7=m.G0
h=a7-32
m.G0=h
aU= -1
*_i64(a,uint32(d)+8)=aU
*_i64(a,uint32(d))=0
*_i64(a,uint32(d)+16)=aU
if g==Z{goto g
}
aa= *_i32(a,uint32(g)+20)
if aa==0{goto g
}
a8= *_i32(a,uint32(g)+16)
f=a8
ab=Z
ac=aa
v:a9=int32(*_u8(a,uint32(g)+8))
if a9&4!=0{goto w
}
ba= *_i32(a,uint32(f)+24)
e=ba
ad=f+32
x:bb=int32(*_u8(a,uint32(f)+8))
switch bb{case 0:goto b
default:c=f
case 10:goto y
}
z:if e!=0{goto A
}
bp=int32(*_u8(a,uint32(c)+8))
if bp!=6{goto b
}
A= *_i32(a,uint32(c))
au= *_i32(a,uint32(A)+16)
if au==7{goto B
}
F=A
aC=au
C:if aC==6{goto D
}
aJ=F
E: *_i32(a,uint32(h))=aJ+20
Fn10898(m,0,2,9565907,h)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
b:aK=ac-1
if aK!=0{f=ad
ab=e
ac=aK
goto v
}
g:aL=32
m.G0=h+aL
aM=int32(*_u8(a,uint32(b)+8))
aN=int32(*_u8(a,uint32(b)+9))
N= *_i64(a,uint32(b)+24)
if 0<=N{goto F
}
aO=0
G:O= *_i64(a,uint32(b)+16)
if 0<=O{goto H
}
aP=3
I:Fn6483(m,b+aL,aM+(aN+(aO+aP)),9295365,7)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(p)+16)
Fn6525(m,b+32,p+20,bA,l1,l4)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bS= *_i64(a,uint32(b))
Fn6521(m,b+32,bS)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn6524(m,b+32,V)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if aM==1{goto J
}
K:if aN!=0{goto L
}
M:if 0<=O{goto N
}
O:if 0<=N{goto P
}
h:bK= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l2))=bK
bL= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l3))=bL
aS=0
goto r
q:bN= *_i64(a,uint32(q))
*_i64(a,uint32(b))=bN
goto e
s:a4= *_i32(a,uint32(r))
V=a4
goto t
u:if Y==1{g=0
goto f
}
i=W
j=X
k=4
l=9
goto c
w:e=ab
ad=f+16
goto x
y:bc= *_i32(a,uint32(f))
c=bc+8
goto z
A:ae= *_i32(a,uint32(e)+16)
if ae==8{goto Q
}
am=ae
R:if am!=4{goto i
}
an=e+20
ao=9236066
if an==ao{goto S
}
w=an
x=ao
ap=4
T:bj=int32(*_u8(a,uint32(w)))
aq=int32(*_u8(a,uint32(bj)+uint32(_consts[25])))
bk=int32(*_u8(a,uint32(x)))
ar=int32(*_u8(a,uint32(bk)+uint32(_consts[25])))
if aq==ar{goto U
}
z=aq-ar
j:if z!=0{goto i
}
bl=int32(*_u8(a,uint32(c)+8))
if bl==4{goto V
}
bR=Fn13641(m,c,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
L=bR
W:if 256<=uint64(L){goto X
}
*_i64(a,uint32(d)+8)= -1
*_i64(a,uint32(d)+16)=L
goto b
i: *_i32(a,uint32(h)+16)=e+20
Fn10898(m,0,2,9565907,h+16)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
Q:af=e+20
ag=9299194
if af==ag{goto Y
}
s=af
t=ag
ah=8
Z:bd=int32(*_u8(a,uint32(s)))
ai=int32(*_u8(a,uint32(bd)+uint32(_consts[25])))
be=int32(*_u8(a,uint32(t)))
aj=int32(*_u8(a,uint32(be)+uint32(_consts[25])))
if ai==aj{goto aa
}
v=ai-aj
k:if v==0{goto ab
}
bi= *_i32(a,uint32(e)+16)
am=bi
goto R
Y:v=0
goto k
ac:v=0
goto k
aa:u=1
ak=ah-u
if ak!=0{s=s+u
t=t+u
ah=ak
goto Z
}
goto ac
ab:bf=int32(*_u8(a,uint32(c)+8))
if bf==4{goto ad
}
bP=Fn13641(m,c,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
K=bP
ae:if K<0{goto af
}
*_i64(a,uint32(d)+16)= -1
*_i64(a,uint32(d)+8)=K
goto b
ad:bO= *_i64(a,uint32(c))
K=bO
goto ae
af:al=0
Fn10898(m,al,2,9436138,al)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
S:z=0
goto j
ag:z=0
goto j
U:y=1
as=ap-y
if as!=0{w=w+y
x=x+y
ap=as
goto T
}
goto ag
V:bQ= *_i64(a,uint32(c))
L=bQ
goto W
X:at=0
Fn10898(m,at,2,9386593,at)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
ah:by=1
*_u8(a,uint32(d)+1)=uint8(by)
goto b
ai:bx=1
*_u8(a,uint32(d))=uint8(bx)
goto b
B:av=A+20
aw=9308953
if av==aw{goto aj
}
B=av
C=aw
ax=7
ak:bq=int32(*_u8(a,uint32(B)))
ay=int32(*_u8(a,uint32(bq)+uint32(_consts[25])))
br=int32(*_u8(a,uint32(C)))
az=int32(*_u8(a,uint32(br)+uint32(_consts[25])))
if ay==az{goto al
}
E=ay-az
l:if E==0{goto ai
}
aB= *_i32(a,uint32(c))
bs= *_i32(a,uint32(aB)+16)
F=aB
aC=bs
goto C
aj:E=0
goto l
am:E=0
goto l
al:D=1
aA=ax-D
if aA!=0{B=B+D
C=C+D
ax=aA
goto ak
}
goto am
D:aD=F+20
aE=9256122
if aD==aE{goto an
}
G=aD
H=aE
aF=6
ao:bt=int32(*_u8(a,uint32(G)))
aG=int32(*_u8(a,uint32(bt)+uint32(_consts[25])))
bu=int32(*_u8(a,uint32(H)))
aH=int32(*_u8(a,uint32(bu)+uint32(_consts[25])))
if aG==aH{goto ap
}
J=aG-aH
m:if J==0{goto ah
}
bv= *_i32(a,uint32(c))
aJ=bv
goto E
an:J=0
goto m
aq:J=0
goto m
ap:I=1
aI=aF-I
if aI!=0{G=G+I
H=H+I
aF=aI
goto ao
}
goto aq
F:aO=2
goto G
H:aP=5
goto I
J:Fn6484(m,b+32,9308953,7)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto K
L:Fn6484(m,b+32,9256122,6)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto M
N:Fn6484(m,b+32,9299194,8)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn6521(m,b+32,O)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto O
P:Fn6484(m,b+32,9236066,4)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn6521(m,b+32,N)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto h
goto h
}
func Fn6514(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var a7,b,a8,a9,ba,ac,j,d,ad,k,ae,bb,bc,af,ag,bd int32
var be,l,i,ah,x,bf,y,ai,z,bg,aj,A,e,c,bh,B int32
var n,bi,ak,h,al,f,bj,am,an,o,ao,C,D,bk,bl,ap int32
var p,aq,bm,E,ar,as,at,au,F,bn,av,bo,aw,q,ax,G int32
var H,bp,bq,ay,r,az,br,I,aA,aB,aC,aD,J,bs,aE,bt int32
var aF,aG,K,aH,L,N,bu,aI,s,aJ,aK,O,bv,bw,P,aL int32
var aM,Q,bx,aN,by,g,bz,bA,aO,bB,bC,bD,aP,bE,bF,bG int32
var bH,aQ,bI,bJ,aR,aS,bK,R,bL,bM,aT,bN,S,bO,T,bP int32
var bQ,aU,U,bR,V,bS,bT,aV,bU,W,bV,X,bW,bX,aW,Y int32
var bY,Z,bZ,aX,b0,b1,b2,aY,b3 int32
var b4 float64
var aa,t,aZ,a0,u,a1,a2,ab,v,a3,a4,w,a5,a6 int64
a7=m.G0
b=a7-112
m.G0=b
*_i32(a,uint32(b)+40)=0
*_i64(a,uint32(b)+32)=0
*_i32(a,uint32(b)+28)=l5
a8=Fn37997(m,l4)
a=m.M
a9=Fn37997(m,l3)
a=m.M
Fn6483(m,b+32,a8,l3,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
ac=b+78
j=b+79
d=l4
c:ad=int32(*_u8(a,uint32(d)))
switch ad-70{case 0,32:goto g
case 1,2,3,4,5,7,8,9,10,11,12,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,31,33,34,36,39,40,41,42,43,44,46,47:goto d
case 6,38:goto h
case 13:goto i
case 30,35:goto j
case 37:goto k
case 45:goto l
case 48:goto m
default:}
if ad!=0{goto d
}
aX= *_i32(a,uint32(b)+32)
if aX!=0{goto n
}
aY=0
o: *_i32(a,uint32(l2))=aY
b3= *_i32(a,uint32(b)+36)
m.G0=b+112
return b3
a:return 0
d:d=d+1
goto c
h:bT= *_i32(a,uint32(b)+28)
aV=(bT+7)& -8
*_i32(a,uint32(b)+28)=aV+8
ab= *_i64(a,uint32(aV))
if ab<0{goto p
}
bX=0
*_u8(a,uint32(b)+79)=uint8(bX)
aW=j
w=ab
q:Y=aW-1
a5=10
a6=base.I64_div_u_s(w,a5)
bY=base.I32_wrap_i64(w-a6*a5)|48
*_u8(a,uint32(Y))=uint8(bY)
if 9<uint64(w){aW=Y
w=a6
goto q
}
Z=Y
r:Fn6484(m,b+32,Z,j-Z)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto d
j:aT= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=aT+4
aa=int64(*_i32(a,uint32(aT)))
if aa<0{goto s
}
bQ=0
*_u8(a,uint32(b)+79)=uint8(bQ)
aU=j
u=aa
t:U=aU-1
a1=10
a2=base.I64_div_u_s(u,a1)
bR=base.I32_wrap_i64(u-a2*a1)|48
*_u8(a,uint32(U))=uint8(bR)
if 9<uint64(u){aU=U
u=a2
goto t
}
V=U
u:Fn6484(m,b+32,V,j-V)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
d=d+1
goto c
g:bH= *_i32(a,uint32(b)+28)
aQ=(bH+7)& -8
*_i32(a,uint32(b)+28)=aQ+8
b4= *_f64(a,uint32(aQ))
*_f64(a,uint32(b))=b4
bI=Fn11088(m,b+48,64,8863009,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
aR=44
aS=Fn37989(m,b+48,aR)
a=m.M
bK=int32(*_u8(a,uint32(aS)))
if bK==aR{goto v
}
R=0
w:if R!=0{goto x
}
y:Fn6484(m,b+32,b+48,bI)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
d=d+1
goto c
m:aO= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=aO+4
bB= *_i32(a,uint32(aO))
bC=Fn6515(m,l0,bB,b+24,b+20)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aP= *_i32(a,uint32(b)+24)
bE= *_i32(a,uint32(b)+20)
Fn6484(m,b+32,aP,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bC==0{goto d
}
Fn11415(m,aP)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
d=d+1
goto c
k:l= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=l+4
i= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b)+20)=i
ah= *_i32(a,uint32(l))
*_i32(a,uint32(b)+28)=l+8
x= *_i32(a,uint32(l0)+136)
if x==0{goto z
}
bf= *_i32(a,uint32(x)+16)
y=bf+i
ai=1
z=Fn11470(m,y+ai,ai)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
aj= *_i32(a,uint32(l0)+136)
A= *_i32(a,uint32(aj)+16)
if A!=0{goto A
}
B:if i!=0{goto C
}
D: *_i32(a,uint32(b)+20)=y
e=z
c=y
E:Fn6484(m,b+32,e,c)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if l1!=0{goto F
}
G:if x==0{goto d
}
Fn11415(m,e)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
d=d+1
goto c
i:af= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=af+4
ag= *_i32(a,uint32(af))
bd= *_i32(a,uint32(ag)+16)
Fn6484(m,b+32,ag+20,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
d=d+1
goto c
l:k= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=k+4
ae= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b)+20)=ae
bb= *_i32(a,uint32(k))
*_i32(a,uint32(b)+28)=k+8
Fn6484(m,b+32,bb,ae)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
d=d+1
goto c
z:e=ah
c=i
goto E
A:base.MemoryCopy(m,z,aj+20,A)
goto B
C:base.MemoryCopy(m,z+A,ah,i)
goto D
F:B=0
if c<=B{h=B
goto f
}
n=B
H:bi=int32(*_u8(a,uint32(e+n)))
if bi==123{h=n
goto f
}
ak=n+1
if c!=ak{n=ak
goto H
}
I:if c<=0{goto J
}
an=0
if c!=1{goto K
}
au=e
F=an
L:bn=int32(*_u8(a,uint32(au)))
av=8
bo=int32(*_u16(a,uint32((bn^int32(uint32(F&65280)>>(uint(av)%32)))<<1)+uint32(_consts[26])))
g=bo^F<<(uint(av)%32)
b:bz=g&16383
*_u16(a,uint32(l1))=uint16(bz)
goto G
M:if f<=0{goto N
}
aF=e+h
aG=0
if f!=1{goto O
}
aM=aF
Q=aG
P:bx=int32(*_u8(a,uint32(aM)+1))
aN=8
by=int32(*_u16(a,uint32((bx^int32(uint32(Q&65280)>>(uint(aN)%32)))<<1)+uint32(_consts[26])))
g=by^Q<<(uint(aN)%32)
goto b
e:if c<=0{goto Q
}
aw=0
if c!=1{goto R
}
aD=e
J=aw
S:bs=int32(*_u8(a,uint32(aD)))
aE=8
bt=int32(*_u16(a,uint32((bs^int32(uint32(J&65280)>>(uint(aE)%32)))<<1)+uint32(_consts[26])))
g=bt^J<<(uint(aE)%32)
goto b
T:if h^-1+c==f{goto e
}
if f!=0{goto M
}
goto e
f:if c==h{goto I
}
al=h+1
if c<=al{goto e
}
f=0
U:bj=int32(*_u8(a,uint32(f+(e+al))))
if bj==125{goto T
}
am=f+1
if h^-1+c!=am{f=am
goto U
}
goto e
J:g=0
goto b
K:o=e
ao=c&2147483646
C=an
V:D=1
bk=int32(*_u8(a,uint32(o+D)))
bl=int32(*_u8(a,uint32(o)))
ap=65280
p=8
aq=int32(*_u16(a,uint32((bl^int32(uint32(C&ap)>>(uint(p)%32)))<<(uint(D)%32))+uint32(_consts[26])))
bm=int32(*_u16(a,uint32((bk^int32(uint32((aq^C<<(uint(p)%32))&ap)>>(uint(p)%32)))<<(uint(D)%32))+uint32(_consts[26])))
E=bm^aq<<(uint(p)%32)
ar=2
as=o+ar
at=ao-ar
if at!=0{o=as
ao=at
C=E
goto V
}
if c&1==0{g=E
goto b
}
au=as
F=E
goto L
Q:g=0
goto b
R:q=e
ax=c&2147483646
G=aw
W:H=1
bp=int32(*_u8(a,uint32(q+H)))
bq=int32(*_u8(a,uint32(q)))
ay=65280
r=8
az=int32(*_u16(a,uint32((bq^int32(uint32(G&ay)>>(uint(r)%32)))<<(uint(H)%32))+uint32(_consts[26])))
br=int32(*_u16(a,uint32((bp^int32(uint32((az^G<<(uint(r)%32))&ay)>>(uint(r)%32)))<<(uint(H)%32))+uint32(_consts[26])))
I=br^az<<(uint(r)%32)
aA=2
aB=q+aA
aC=ax-aA
if aC!=0{q=aB
ax=aC
G=I
goto W
}
if c&1==0{g=I
goto b
}
aD=aB
J=I
goto S
N:g=0
goto b
O:K=aF
aH=f&2147483646
L=aG
X:N=1
bu=int32(*_u8(a,uint32(K+N)))
aI=65280
s=8
aJ=int32(*_u16(a,uint32((bu^int32(uint32(L&aI)>>(uint(s)%32)))<<(uint(N)%32))+uint32(_consts[26])))
aK=2
O=K+aK
bv=int32(*_u8(a,uint32(O)))
bw=int32(*_u16(a,uint32((int32(uint32((aJ^L<<(uint(s)%32))&aI)>>(uint(s)%32))^bv)<<(uint(N)%32))+uint32(_consts[26])))
P=bw^aJ<<(uint(s)%32)
aL=aH-aK
if aL!=0{K=O
aH=aL
L=P
goto X
}
if f&1==0{g=P
goto b
}
aM=O
Q=P
goto P
v:R=aS
goto w
x:bL=46
*_u8(a,uint32(R))=uint8(bL)
goto y
s:bN=0
*_u8(a,uint32(b)+79)=uint8(bN)
S=ac
t=0-aa
Y:aZ=10
a0=base.I64_div_u_s(t,aZ)
bO=base.I32_wrap_i64(t-a0*aZ)|48
*_u8(a,uint32(S))=uint8(bO)
T=S-1
if 9<uint64(t){S=T
t=a0
goto Y
}
bP=45
*_u8(a,uint32(T))=uint8(bP)
V=T
goto u
p:bU=0
*_u8(a,uint32(b)+79)=uint8(bU)
W=ac
v=0-ab
Z:a3=10
a4=base.I64_div_u_s(v,a3)
bV=base.I32_wrap_i64(v-a4*a3)|48
*_u8(a,uint32(W))=uint8(bV)
X=W-1
if 9<uint64(v){W=X
v=a4
goto Z
}
bW=45
*_u8(a,uint32(X))=uint8(bW)
Z=X
goto r
n:b0= *_i32(a,uint32(b)+36)
b1=0
*_u8(a,uint32(aX+b0))=uint8(b1)
b2= *_i32(a,uint32(b)+32)
aY=b2
goto o
}
func Fn7128(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,ag,b,h,c,x,ah,ai,y,aj,z,ak,al,am,an,ao int32
var ap,q,A,aq,B,C,D,E,F,ar,as,G,H,at,au,av int32
var I,J,K,i,r,d,aw,ax,ay,az,aA,L,aB,N,aC,aD int32
var aE,aF,aG,aH,aI,aJ,aK,f,e,aL,O,aM,s,t,P,Q int32
var R,j,S,k,T,aN,aO,aP,aQ,aR,aS,U,aT,aU,l,aV int32
var aW,n,aX,V,W,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
var a9,u,ba,o,bb,bc,X,Y,bd,Z,be,bf,bg,bh,g,aa int32
var bi,bj,v,w,ab,bk,bl,bm,ac,ad,ae,af,bn int32
var bo,bp int64
_,_,_,_=ao,aI,aP,a7
p=0
ag=m.G0
b=ag-80
m.G0=b
*_i32(a,uint32(b)+72)=p
h= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(h-16))
if c==p{goto j
}
z= *_i32(a,uint32(c)+4)
if z&64!=0{goto k
}
q= *_i32(a,uint32(l0)+28)
if l2!=0{goto l
}
*_i32(a,uint32(b)+36)=b+72
*_i32(a,uint32(b)+32)=b+76
at=Fn11538(m,q,8835489,b+32)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at== -1{goto b
}
av= *_i32(a,uint32(c)+4)
I=0
J=av
K=I
i=I
m:r= *_i32(a,uint32(b)+76)
if J&16!=0{goto n
}
if r==0{goto o
}
aK= *_i32(a,uint32(r))
f= *_i32(a,uint32(aK)+16)
e= *_i32(a,uint32(c)+12)
if f==e{goto h
}
aL=int32(*_u8(a,uint32(e)+16))
if aL&1!=0{goto p
}
R=f
q:j= *_i32(a,uint32(R)+8)
S=base.B2i32(j==e)
if j==e{k=S
goto e
}
if j!=0{R=j
goto q
}
k=S
e:T=k
r:if T!=0{goto h
}
if l2==0{goto s
}
t:aO= *(*int32)(unsafe.Add(a,_consts[27]))
aP=Fn11970(m,aO,8749929,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b:m.G0=b+80
return
j:x= *(*int32)(unsafe.Add(a,_consts[28]))
if x!=0{goto u
}
v:y=0
Fn13876(m,y,8521472,y)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
u:ah= *_i32(a,uint32(x)+16)
ai= *(*int32)(unsafe.Add(a,_consts[27]))
if ah==ai{goto b
}
goto v
a:return
k:ak= *_i32(a,uint32(c)+8)
al= *_i32(a,uint32(c)+12)
am= *_i32(a,uint32(al)+4)
*_i32(a,uint32(b)+48)=am
*_i32(a,uint32(b)+52)=ak
an= *(*int32)(unsafe.Add(a,_consts[27]))
ao=Fn11991(m,an,0,9557403,b+48)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
i:Fn11503(m,ac,ad,0,ae,af)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
l:if q==0{goto w
}
C=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D!=8{goto x
}
E=C
y: *_i32(a,uint32(b)+76)=E
F=q-1
ar=int32(*_u8(a,uint32(l0)+27))
if ar&8!=0{goto z
}
G=0
A: *_i32(a,uint32(b)+72)=G
if F!=0{goto B
}
H=0
C:J=z
K=F
i=H
goto m
w:A=1
Fn11502(m,A,-1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
B=0
ac=A
ad=B
ae=B
af=p
goto i
x:if D==1{E=0
goto y
}
ac=9
ad=1
ae=19
af=C
goto i
z:as= *_i32(a,uint32(l0)+44)
G=as
goto A
B:H=l0- -64
goto C
c:a9=int32(*_u8(a,uint32(c)+6))
if a9&4==0{goto D
}
u=Fn11446(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
base.MemoryCopy(m,u,c,int32(156))
o= *_i32(a,uint32(c)+8)
bb=int32(*_u8(a,uint32(o)+4))
if bb&64==0{goto E
}
F: *_i32(a,uint32(u)+8)=o
X=u
G:Y= *_i32(a,uint32(b)+76)
if Y!=0{goto H
}
Z=0
I:be= *_i32(a,uint32(h-12))
bf= *_i32(a,uint32(b)+72)
Fn12023(m,X,Z,be,b+56,K,i,bf,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=int32(*_u8(a,uint32(b)+64))
if bh!=10{goto d
}
g= *_i32(a,uint32(b)+56)
aa= *_i32(a,uint32(g))
if aa==1{goto J
}
*_i32(a,uint32(g))=aa-1
v= *_i32(a,uint32(b)+56)
w= *_i32(a,uint32(v)+8)
ab= *_i32(a,uint32(v)+16)
*_i32(a,uint32(b)+64)=ab
bk= *_i32(a,uint32(v)+12)
*_i32(a,uint32(b)+60)=bk
*_i32(a,uint32(b)+56)=w
if ab&65280==0{goto d
}
bl= *_i32(a,uint32(w))
*_i32(a,uint32(w))=bl+1
d:bm= *_i32(a,uint32(b)+64)
*_i32(a,uint32(l1)+8)=bm
bp= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l1))=bp
goto b
n:if r==0{goto c
}
d=Fn12010(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(c)+12)
ay= *_i32(a,uint32(ax)+4)
az= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+24)=az
*_i32(a,uint32(b)+20)=ay
*_i32(a,uint32(b)+16)=d
Fn13870(m,8192,8659325,b+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
L= *_i32(a,uint32(d)+4)
if L&64!=0{goto f
}
aB= *_i32(a,uint32(d))
N=aB-1
*_i32(a,uint32(d))=N
if N!=0{goto f
}
if L&128!=0{goto K
}
Fn11415(m,d)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f:aD= *(*int32)(unsafe.Add(a,_consts[28]))
if aD!=0{goto b
}
*_i32(a,uint32(b)+76)=0
goto c
K:Fn38023(m,d)
a=m.M
goto f
o:aE= *_i32(a,uint32(c)+8)
aF= *_i32(a,uint32(c)+12)
aG= *_i32(a,uint32(aF)+4)
*_i32(a,uint32(b))=aG
*_i32(a,uint32(b)+4)=aE
aH= *(*int32)(unsafe.Add(a,_consts[27]))
aI=Fn11991(m,aH,0,8521529,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
h:aR= *(*int32)(unsafe.Add(a,_consts[29]))
if f!=aR{goto c
}
aS=int32(*_u8(a,uint32(h-24)))
if aS==0{goto c
}
U= *_i32(a,uint32(h-32))
aT= *_i32(a,uint32(b)+76)
aU= *_i32(a,uint32(aT))
if U==aU{goto c
}
l=U+48
aV= *_i32(a,uint32(b)+76)
aW= *_i32(a,uint32(aV))
n=aW+48
aX= *_i32(a,uint32(l)+4)
V=8388608
W=aX&V
aY= *_i32(a,uint32(n)+4)
if W!=aY&V{goto g
}
if W!=0{goto L
}
a3= *_i32(a,uint32(l)+68)
a4= *_i32(a,uint32(n)+68)
if a3==a4{goto c
}
g:if l2==0{goto M
}
N:a6= *(*int32)(unsafe.Add(a,_consts[27]))
a7=Fn11970(m,a6,8910342,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
p:O= *_i32(a,uint32(f)+312)
if O==0{goto O
}
aM= *_i32(a,uint32(f)+328)
s=aM
t=O-1
P:P= *_i32(a,uint32(s))
Q=base.B2i32(P==e)
if P==e{k=Q
goto e
}
if t!=0{s=s+4
t=t-1
goto P
}
k=Q
goto e
O:T=0
goto r
s:Fn11415(m,i)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto t
L:aZ= *_i32(a,uint32(l)+12)
a0= *_i32(a,uint32(n)+12)
if aZ!=a0{goto g
}
a1= *_i32(a,uint32(l)+8)
a2= *_i32(a,uint32(n)+8)
if a1==a2{goto c
}
goto g
M:Fn11415(m,i)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto N
D:X=c
goto G
E:bc= *_i32(a,uint32(o))
*_i32(a,uint32(o))=bc+1
goto F
H:bd= *_i32(a,uint32(Y))
Z=bd
goto I
J:bo= *_i64(a,uint32(g)+8)
bi= *_i32(a,uint32(g)+16)
*_i32(a,uint32(b)+64)=bi
*_i64(a,uint32(b)+56)=bo
Fn11458(m,g)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto d
goto d
}
func Fn7253(m*base.Module,l0 int32,l1 int32){a:=m.M
var ab,ac,ad,b,s,k,z,ae,af,A,ag,B,ah,ai,aj,ak int32
var al,am,an,ao,ap,f,aq,ar,C,as,D,at,au,g,av,aw int32
var E,ax,F,ay,az,n,aA,c,aB,d,aC,aD,aE,aF,aG,e int32
var aH,aI,G,aJ,H,aK,aL,I,aM,aN,aO,J,aP,h,aQ,aR int32
var t,aS,aT,K,aU,o,aV,l,aW,L,aX,aY,aZ,u,a0,a1 int32
var N,a2,v,a3,w,p,O,i,a4,P,a5,x,y,Q,R,S int32
var q,T,r,U,j,a6,a7,V,a8,W,a9,ba,bb,bc,bd,be int32
var bf,bg,bh,bi,X,Y,Z,aa,bj int32
var bk,bl,bm int64
_,_,_=aF,bb,bh
ab=m.G0
ac=m.G4
if ab-ac<65536{goto p
}
ad=m.G0
b=ad-80
m.G0=b
s= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(s-16))
if k==0{goto q
}
B= *_i32(a,uint32(k))
if B==0{goto h
}
ah=int32(*_u8(a,uint32(B)+4))
if ah&16==0{goto h
}
ai= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+64)=b+76
aj=Fn11534(m,ai,8391991,b- -64)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj== -1{goto r
}
g=Fn12010(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+48)=g
Fn13870(m,8192,9041625,b+48)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
E= *_i32(a,uint32(g)+4)
if E&64!=0{goto d
}
ax= *_i32(a,uint32(g))
F=ax-1
*_i32(a,uint32(g))=F
if F!=0{goto d
}
if E&128!=0{goto s
}
Fn11415(m,g)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d:az= *(*int32)(unsafe.Add(a,_consts[28]))
if az!=0{goto b
}
i:n= *_i32(a,uint32(s-12))
aA= *_i32(a,uint32(k)+4)
c= *_i32(a,uint32(b)+76)
aB=m.G0
d=aB-32
m.G0=d
aC=int32(*_u8(a,uint32(n)+17))
if aC&16!=0{goto j
}
aD=Fn11543(m,n)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto j
}
c:m.G0=d+32
b:m.G0=b+80
return
p:base.Wasm_trap_unreachable()
for{}
q:z= *(*int32)(unsafe.Add(a,_consts[28]))
if z!=0{goto t
}
u:A=0
Fn13876(m,A,8521472,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
t:ae= *_i32(a,uint32(z)+16)
af= *(*int32)(unsafe.Add(a,_consts[27]))
if ae==af{goto b
}
goto u
a:return
h:a1= *_i32(a,uint32(l0)+28)
if a1!=2{goto v
}
a3=int32(*_u8(a,uint32(l0)+56))
if a3!=8{goto w
}
w= *_i32(a,uint32(l0)+48)
p= *_i32(a,uint32(w)+16)
O=s-12
i= *_i32(a,uint32(O))
if p==i{goto k
}
a4=int32(*_u8(a,uint32(i)+16))
if a4&1!=0{goto x
}
S=p
y:q= *_i32(a,uint32(S)+8)
T=base.B2i32(q==i)
if q==i{r=T
goto e
}
if q!=0{S=q
goto y
}
r=T
e:U=r
z:if U!=0{goto k
}
j=Fn12010(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(b))=j
Fn13870(m,8192,9043021,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
V= *_i32(a,uint32(j)+4)
if V&64!=0{goto f
}
a8= *_i32(a,uint32(j))
W=a8-1
*_i32(a,uint32(j))=W
if W!=0{goto f
}
if V&128!=0{goto A
}
Fn11415(m,j)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
f:ba= *(*int32)(unsafe.Add(a,_consts[28]))
if ba!=0{goto b
}
k:bb=28089396
bc= *(*int32)(unsafe.Add(a,_consts[30]))
bd= *_i32(a,uint32(O))
*(*int32)(unsafe.Add(a,_consts[30]))=bd
be= *_i32(a,uint32(k)+4)
bf= *_i32(a,uint32(w)+20)
bg= *_i32(a,uint32(bf)+24)
bh=m.T0[bg].(func(*base.Module,int32,int32,int32,int32)int32)(m,w,be,l0- -64,k+8)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[30]))=bc
goto b
r:al= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=b+76
*_i32(a,uint32(b)+32)=b+72
am=Fn11538(m,al,8391203,b+32)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am== -1{goto b
}
ao= *_i32(a,uint32(b)+72)
ap=int32(*_u8(a,uint32(ao)+8))
switch ap-1{case 0,7:goto i
default:}
f=Fn12010(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+16)=f
Fn13870(m,8192,9041676,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
C= *_i32(a,uint32(f)+4)
if C&64!=0{goto g
}
as= *_i32(a,uint32(f))
D=as-1
*_i32(a,uint32(f))=D
if D!=0{goto g
}
if C&128!=0{goto B
}
Fn11415(m,f)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
g:au= *(*int32)(unsafe.Add(a,_consts[28]))
if au==0{goto i
}
goto b
B:Fn38023(m,f)
a=m.M
goto g
s:Fn38023(m,g)
a=m.M
goto d
j:aF=28089396
aG= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=n
e=Fn13582(m,n,aA,1,d+12)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[30]))=aG
if e==0{goto c
}
aI=int32(*_u8(a,uint32(c)+9))
if aI!=0{goto C
}
D:H= *_i32(a,uint32(d)+12)
aK= *_i32(a,uint32(H)+28)
if aK&33554431==0{goto E
}
aL= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=aL
bk= *_i64(a,uint32(c))
*_i64(a,uint32(d)+16)=bk
I=d+16
aM=Fn12057(m,H,I,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{h=I
goto l
}
aO=int32(*_u8(a,uint32(c)+9))
if aO==0{goto c
}
J= *_i32(a,uint32(c))
aP= *_i32(a,uint32(J))
*_i32(a,uint32(J))=aP-1
goto c
C:G= *_i32(a,uint32(c))
aJ= *_i32(a,uint32(G))
*_i32(a,uint32(G))=aJ+1
goto D
l:aQ=int32(*_u8(a,uint32(e)+9))
if aQ==0{u=e
goto m
}
aR=int32(*_u8(a,uint32(e)+8))
if aR==10{goto F
}
o=e
G:aV= *_i32(a,uint32(h))
bl= *_i64(a,uint32(h)+4)
*_i64(a,uint32(o)+4)=bl
l= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aV
aW= *_i32(a,uint32(l))
L=aW-1
*_i32(a,uint32(l))=L
if L==0{goto H
}
aY= *_i32(a,uint32(l)+4)
if aY&-1008!=0{goto c
}
Fn13207(m,l)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto c
E:h=c
goto l
n:goto c
m:bm= *_i64(a,uint32(h))
a0= *_i32(a,uint32(h)+8)
*_i32(a,uint32(u)+8)=a0
*_i64(a,uint32(u))=bm
goto n
F:t= *_i32(a,uint32(e))
aS= *_i32(a,uint32(t)+24)
if aS!=0{goto I
}
K=t+8
aU=int32(*_u8(a,uint32(t)+17))
if aU==0{u=K
goto m
}
o=K
goto G
I:Fn12093(m,e,h,2,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto c
H:Fn13802(m,l)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto n
o:Fn11503(m,X,Y,0,aa,Z)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto b
v:N=2
Fn11502(m,N,N)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
v=0
X=1
Y=v
Z=v
aa=v
goto o
w:X=9
Y=1
Z=l0+48
aa=18
goto o
x:P= *_i32(a,uint32(p)+312)
if P==0{goto J
}
a5= *_i32(a,uint32(p)+328)
x=a5
y=P-1
K:Q= *_i32(a,uint32(x))
R=base.B2i32(Q==i)
if Q==i{r=R
goto e
}
if y!=0{x=x+4
y=y-1
goto K
}
r=R
goto e
J:U=0
goto z
A:Fn38023(m,j)
a=m.M
goto f
}
func Fn10110(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bI,b,bJ,c,d,bK,bL,az,bM,aA,n,bN,T,aB,bO,bP int32
var aC,bQ,aD,o,bR,U,aE,V,bS,bT,aF,p,bU,W,aG,aH int32
var bV,X,A,bW,B,L,bX,aI,bY,Y,aJ,bZ,Z,aK,e,aL int32
var b0,b1,b2,q,aM,b3,b4,b5,C,N,aa,aN,b6,b7,f,ab int32
var D,O,ac,aO,b8,b9,E,aP,ad,aQ,ca,aR,aS,cb,cc,cd int32
var aT,ce,P,aU,cf,aV,cg,aW,g,h,ch,ci,aX,cj,aY,r int32
var ck,ae,aZ,cl,cm,a0,cn,a1,s,co,af,a2,ag,cp,cq,a3 int32
var t,cr,ah,a4,a5,cs,ai,F,ct,G,Q,cu,a6,cv,aj,a7 int32
var cw,ak,a8,cx,a9,cy,cz,cA,cB,ba,cC,bb,cD,cE,i,j int32
var cF,cG,bc,cH,bd,u,cI,al,be,cJ,cK,bf,cL,bg,v,cM int32
var am,bh,an,cN,cO,bi,w,cP,ao,bj,bk,cQ,ap,H,cR,I int32
var R,cS,bl,cT,aq,bm,cU,ar,bn,k,l,cV,cW,bo,cX,bp int32
var x,cY,as,bq,cZ,c0,br,c1,bs,y,c2,at,bt,au,c3,c4 int32
var bu,z,c5,av,bv,bw,c6,aw,J,c7,K,S,c8,bx,c9,ax int32
var by,da,ay,bz int32
var bA,bB,bC,bD,bE,bF,bG,bH int64
bI=m.G0
b=bI-80
m.G0=b
bJ= *_i32(a,uint32(l2)+52)
if bJ==0{goto o
}
e= *_i32(a,uint32(l1)+8)
aL= *_i32(a,uint32(l2)+12)
if aL!=0{goto p
}
q=0
q:aM= *_i32(a,uint32(l2)+8)
if aM==0{goto e
}
b3= *_i32(a,uint32(aM)+8)
b4=Fn37981(m,b3,0,10)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4==0{goto e
}
aR=28089216
r: *(*int32)(unsafe.Add(a,_consts[35]))=aR
aS= *_i32(a,uint32(l2)+60)
if aS!=0{goto s
}
aT=0
t:ce= *_i32(a,uint32(e)+28)
*_i32(a,uint32(ce))=aT
P= *_i32(a,uint32(e)+4)
aU= *_i32(a,uint32(l2)+48)
if aU!=0{goto u
}
aW=P
v:if aW<0{goto w
}
cx= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(l2)+52)
Fn9966(m,b- -64,a9)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=int32(*_u8(a,uint32(b)+72))
if cz==0{goto x
}
*_i32(a,uint32(b)+60)=b- -64
Fn9984(m,b+60,a9,cx,e,1)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB=int32(*_u8(a,uint32(b)+73))
if cB==0{goto f
}
ba= *_i32(a,uint32(b)+64)
cC= *_i32(a,uint32(ba))
bb=cC-1
*_i32(a,uint32(ba))=bb
if bb!=0{goto f
}
cD= *_i32(a,uint32(b)+64)
Fn13802(m,cD)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
f: *_i32(a,uint32(e)+4)=P
b:m.G0=b+80
return
o:c=Fn38022(m,24)
a=m.M
bA=0
*_i64(a,uint32(c)+4)=bA
*_i32(a,uint32(c))=8649546
*_i64(a,uint32(c)+12)=bA
*_i32(a,uint32(c)+20)=0
d=Fn38022(m,24)
a=m.M
bB=0
*_i64(a,uint32(d)+4)=bB
*_i32(a,uint32(d))=8965495
*_i64(a,uint32(d)+12)=bB
*_i32(a,uint32(d)+20)=0
bK= *_i32(a,uint32(l0))
bL= *(*int32)(unsafe.Add(a,_consts[31]))
az= *_i32(a,uint32(bL<<2)+uint32(_consts[32]))
bM=Fn37997(m,az)
a=m.M
aA=0
n=Fn38022(m,20)
a=m.M
*_i32(a,uint32(n)+4)=6
*_i32(a,uint32(n))=8530283
bN=Fn9952(m,az,bM)
a=m.M
*_i32(a,uint32(n)+16)=aA
*_i32(a,uint32(n)+12)=aA
*_i32(a,uint32(n)+8)=bN
T=bK+8
y:aB= *_i32(a,uint32(T))
if aB!=0{T=aB+12
goto y
}
*_i32(a,uint32(T))=n
bO= *_i32(a,uint32(l0))
bP= *(*int32)(unsafe.Add(a,_consts[33]))
aC= *_i32(a,uint32(bP<<2)+uint32(_consts[34]))
bQ=Fn37997(m,aC)
a=m.M
aD=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+4)=6
*_i32(a,uint32(o))=8711517
bR=Fn9952(m,aC,bQ)
a=m.M
*_i32(a,uint32(o)+16)=aD
*_i32(a,uint32(o)+12)=aD
*_i32(a,uint32(o)+8)=bR
U=bO+8
z:aE= *_i32(a,uint32(U))
if aE!=0{U=aE+12
goto z
}
*_i32(a,uint32(U))=o
*_i32(a,uint32(b))=3
V=Fn9949(m,8447544,b)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn37997(m,V)
a=m.M
aF=0
p=Fn38022(m,20)
a=m.M
*_i32(a,uint32(p)+4)=4
*_i32(a,uint32(p))=8984818
bU=Fn9952(m,V,bT)
a=m.M
*_i32(a,uint32(p)+16)=aF
*_i32(a,uint32(p)+12)=aF
*_i32(a,uint32(p)+8)=bU
Fn38023(m,V)
a=m.M
W=c+8
A:aG= *_i32(a,uint32(W))
if aG!=0{W=aG+12
goto A
}
*_i32(a,uint32(W))=p
aH=8561648
bV=Fn37997(m,aH)
a=m.M
X=bV+1
A=Fn38022(m,X)
a=m.M
if A==0{goto g
}
if X==0{goto g
}
base.MemoryCopy(m,A,aH,X)
g:bW=Fn37997(m,A)
a=m.M
B=Fn38022(m,16)
a=m.M
*_i64(a,uint32(B)+4)=1
L= *_i32(a,uint32(d)+4)
if L!=0{goto B
}
C: *_i32(a,uint32(B)+12)=bW
*_i32(a,uint32(B))=A
*_i32(a,uint32(d)+4)=B
bY=Fn38006(m,A,9357596)
a=m.M
if bY!=0{goto D
}
E:Y=c+12
F:aJ= *_i32(a,uint32(Y))
if aJ!=0{Y=aJ+16
goto F
}
*_i32(a,uint32(Y))=d
bZ= *_i32(a,uint32(l0))
Z=bZ+12
G:aK= *_i32(a,uint32(Z))
if aK!=0{Z=aK+16
goto G
}
*_i32(a,uint32(Z))=c
goto b
a:return
B:bX= *_i32(a,uint32(L)+4)
if bX==0{goto h
}
aI= *_i32(a,uint32(L))
if aI==0{goto h
}
Fn38023(m,aI)
a=m.M
h:Fn38023(m,L)
a=m.M
goto C
D: *_i32(a,uint32(B)+8)=1
goto E
p:b0= *_i32(a,uint32(aL)+8)
b1=Fn37981(m,b0,0,10)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
q=b1
goto q
x: *_i32(a,uint32(e)+4)=P
k=Fn38022(m,24)
a=m.M
bG=0
*_i64(a,uint32(k)+4)=bG
*_i32(a,uint32(k))=8649546
*_i64(a,uint32(k)+12)=bG
*_i32(a,uint32(k)+20)=0
l=Fn38022(m,24)
a=m.M
bH=0
*_i64(a,uint32(l)+4)=bH
*_i32(a,uint32(l))=8965495
*_i64(a,uint32(l)+12)=bH
*_i32(a,uint32(l)+20)=0
cV= *_i32(a,uint32(l0))
cW= *(*int32)(unsafe.Add(a,_consts[31]))
bo= *_i32(a,uint32(cW<<2)+uint32(_consts[32]))
cX=Fn37997(m,bo)
a=m.M
bp=0
x=Fn38022(m,20)
a=m.M
*_i32(a,uint32(x)+4)=6
*_i32(a,uint32(x))=8530283
cY=Fn9952(m,bo,cX)
a=m.M
*_i32(a,uint32(x)+16)=bp
*_i32(a,uint32(x)+12)=bp
*_i32(a,uint32(x)+8)=cY
as=cV+8
H:bq= *_i32(a,uint32(as))
if bq!=0{as=bq+12
goto H
}
*_i32(a,uint32(as))=x
cZ= *_i32(a,uint32(l0))
c0= *(*int32)(unsafe.Add(a,_consts[33]))
br= *_i32(a,uint32(c0<<2)+uint32(_consts[34]))
c1=Fn37997(m,br)
a=m.M
bs=0
y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(y)+4)=6
*_i32(a,uint32(y))=8711517
c2=Fn9952(m,br,c1)
a=m.M
*_i32(a,uint32(y)+16)=bs
*_i32(a,uint32(y)+12)=bs
*_i32(a,uint32(y)+8)=c2
at=cZ+8
I:bt= *_i32(a,uint32(at))
if bt!=0{at=bt+12
goto I
}
*_i32(a,uint32(at))=y
*_i32(a,uint32(b)+48)=300
au=Fn9949(m,8447544,b+48)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4=Fn37997(m,au)
a=m.M
bu=0
z=Fn38022(m,20)
a=m.M
*_i32(a,uint32(z)+4)=4
*_i32(a,uint32(z))=8984818
c5=Fn9952(m,au,c4)
a=m.M
*_i32(a,uint32(z)+16)=bu
*_i32(a,uint32(z)+12)=bu
*_i32(a,uint32(z)+8)=c5
Fn38023(m,au)
a=m.M
av=k+8
J:bv= *_i32(a,uint32(av))
if bv!=0{av=bv+12
goto J
}
*_i32(a,uint32(av))=z
bw=8392802
c6=Fn37997(m,bw)
a=m.M
aw=c6+1
J=Fn38022(m,aw)
a=m.M
if J==0{goto i
}
if aw==0{goto i
}
base.MemoryCopy(m,J,bw,aw)
i:c7=Fn37997(m,J)
a=m.M
K=Fn38022(m,16)
a=m.M
*_i64(a,uint32(K)+4)=1
S= *_i32(a,uint32(l)+4)
if S!=0{goto K
}
L: *_i32(a,uint32(K)+12)=c7
*_i32(a,uint32(K))=J
*_i32(a,uint32(l)+4)=K
c9=Fn38006(m,J,9357596)
a=m.M
if c9!=0{goto M
}
N:ax=k+12
O:by= *_i32(a,uint32(ax))
if by!=0{ax=by+16
goto O
}
*_i32(a,uint32(ax))=l
da= *_i32(a,uint32(l0))
ay=da+12
P:bz= *_i32(a,uint32(ay))
if bz!=0{ay=bz+16
goto P
}
*_i32(a,uint32(ay))=k
goto b
Q:i=Fn38022(m,24)
a=m.M
bE=0
*_i64(a,uint32(i)+4)=bE
*_i32(a,uint32(i))=8649546
*_i64(a,uint32(i)+12)=bE
*_i32(a,uint32(i)+20)=0
j=Fn38022(m,24)
a=m.M
bF=0
*_i64(a,uint32(j)+4)=bF
*_i32(a,uint32(j))=8965495
*_i64(a,uint32(j)+12)=bF
*_i32(a,uint32(j)+20)=0
cF= *_i32(a,uint32(l0))
cG= *(*int32)(unsafe.Add(a,_consts[31]))
bc= *_i32(a,uint32(cG<<2)+uint32(_consts[32]))
cH=Fn37997(m,bc)
a=m.M
bd=0
u=Fn38022(m,20)
a=m.M
*_i32(a,uint32(u)+4)=6
*_i32(a,uint32(u))=8530283
cI=Fn9952(m,bc,cH)
a=m.M
*_i32(a,uint32(u)+16)=bd
*_i32(a,uint32(u)+12)=bd
*_i32(a,uint32(u)+8)=cI
al=cF+8
R:be= *_i32(a,uint32(al))
if be!=0{al=be+12
goto R
}
*_i32(a,uint32(al))=u
cJ= *_i32(a,uint32(l0))
cK= *(*int32)(unsafe.Add(a,_consts[33]))
bf= *_i32(a,uint32(cK<<2)+uint32(_consts[34]))
cL=Fn37997(m,bf)
a=m.M
bg=0
v=Fn38022(m,20)
a=m.M
*_i32(a,uint32(v)+4)=6
*_i32(a,uint32(v))=8711517
cM=Fn9952(m,bf,cL)
a=m.M
*_i32(a,uint32(v)+16)=bg
*_i32(a,uint32(v)+12)=bg
*_i32(a,uint32(v)+8)=cM
am=cJ+8
S:bh= *_i32(a,uint32(am))
if bh!=0{am=bh+12
goto S
}
*_i32(a,uint32(am))=v
*_i32(a,uint32(b)+16)=301
an=Fn9949(m,8447544,b+16)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO=Fn37997(m,an)
a=m.M
bi=0
w=Fn38022(m,20)
a=m.M
*_i32(a,uint32(w)+4)=4
*_i32(a,uint32(w))=8984818
cP=Fn9952(m,an,cO)
a=m.M
*_i32(a,uint32(w)+16)=bi
*_i32(a,uint32(w)+12)=bi
*_i32(a,uint32(w)+8)=cP
Fn38023(m,an)
a=m.M
ao=i+8
T:bj= *_i32(a,uint32(ao))
if bj!=0{ao=bj+12
goto T
}
*_i32(a,uint32(ao))=w
bk=9018704
cQ=Fn37997(m,bk)
a=m.M
ap=cQ+1
H=Fn38022(m,ap)
a=m.M
if H==0{goto j
}
if ap==0{goto j
}
base.MemoryCopy(m,H,bk,ap)
j:cR=Fn37997(m,H)
a=m.M
I=Fn38022(m,16)
a=m.M
*_i64(a,uint32(I)+4)=1
R= *_i32(a,uint32(j)+4)
if R!=0{goto U
}
V: *_i32(a,uint32(I)+12)=cR
*_i32(a,uint32(I))=H
*_i32(a,uint32(j)+4)=I
cT=Fn38006(m,H,9357596)
a=m.M
if cT!=0{goto W
}
X:aq=i+12
Y:bm= *_i32(a,uint32(aq))
if bm!=0{aq=bm+16
goto Y
}
*_i32(a,uint32(aq))=j
cU= *_i32(a,uint32(l0))
ar=cU+12
Z:bn= *_i32(a,uint32(ar))
if bn!=0{ar=bn+16
goto Z
}
*_i32(a,uint32(ar))=i
goto b
e:C=0
if q<C{f=C
goto c
}
N= *(*int32)(unsafe.Add(a,_consts[36]))
if N==0{f=C
goto c
}
aa= *_i32(a,uint32(N)+4)
if uint32(aa)<=uint32(q){f=C
goto c
}
aN=aa+(q^ -1)
if uint32(aa)<=uint32(aN){f=C
goto c
}
b6= *_i32(a,uint32(N)+12)
b7= *_i32(a,uint32(N)+8)
f=b6+b7*aN
c:if f==0{goto Q
}
ab=q-1
D=0
if ab<D{E=D
goto d
}
O= *(*int32)(unsafe.Add(a,_consts[36]))
if O==0{E=D
goto d
}
ac= *_i32(a,uint32(O)+4)
if uint32(ac)<=uint32(ab){E=D
goto d
}
aO=ac+(ab^ -1)
if uint32(ac)<=uint32(aO){E=D
goto d
}
b8= *_i32(a,uint32(O)+12)
b9= *_i32(a,uint32(O)+8)
E=b8+b9*aO
d:if q<=0{goto aa
}
aP=E+48
ab:ad= *_i32(a,uint32(aP))
*(*int32)(unsafe.Add(a,_consts[37]))=ad
if ad!=0{goto ac
}
aQ=0
ad: *(*int32)(unsafe.Add(a,_consts[38]))=aQ
*(*int32)(unsafe.Add(a,_consts[39]))=f
ca= *_i32(a,uint32(f)+44)
aR=ca
goto r
aa:aP=28089392
goto ab
ac:aQ=ad+16
goto ad
s:cb= *_i32(a,uint32(aS)+8)
cc=Fn37981(m,cb,0,10)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aT=cc
goto t
u:cf= *_i32(a,uint32(aU)+8)
aV=Fn37981(m,cf,0,10)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(e)+4)=aV
aW=aV
goto v
w: *_i32(a,uint32(e)+4)=P
g=Fn38022(m,24)
a=m.M
bC=0
*_i64(a,uint32(g)+4)=bC
*_i32(a,uint32(g))=8649546
*_i64(a,uint32(g)+12)=bC
*_i32(a,uint32(g)+20)=0
h=Fn38022(m,24)
a=m.M
bD=0
*_i64(a,uint32(h)+4)=bD
*_i32(a,uint32(h))=8965495
*_i64(a,uint32(h)+12)=bD
*_i32(a,uint32(h)+20)=0
ch= *_i32(a,uint32(l0))
ci= *(*int32)(unsafe.Add(a,_consts[31]))
aX= *_i32(a,uint32(ci<<2)+uint32(_consts[32]))
cj=Fn37997(m,aX)
a=m.M
aY=0
r=Fn38022(m,20)
a=m.M
*_i32(a,uint32(r)+4)=6
*_i32(a,uint32(r))=8530283
ck=Fn9952(m,aX,cj)
a=m.M
*_i32(a,uint32(r)+16)=aY
*_i32(a,uint32(r)+12)=aY
*_i32(a,uint32(r)+8)=ck
ae=ch+8
ae:aZ= *_i32(a,uint32(ae))
if aZ!=0{ae=aZ+12
goto ae
}
*_i32(a,uint32(ae))=r
cl= *_i32(a,uint32(l0))
cm= *(*int32)(unsafe.Add(a,_consts[33]))
a0= *_i32(a,uint32(cm<<2)+uint32(_consts[34]))
cn=Fn37997(m,a0)
a=m.M
a1=0
s=Fn38022(m,20)
a=m.M
*_i32(a,uint32(s)+4)=6
*_i32(a,uint32(s))=8711517
co=Fn9952(m,a0,cn)
a=m.M
*_i32(a,uint32(s)+16)=a1
*_i32(a,uint32(s)+12)=a1
*_i32(a,uint32(s)+8)=co
af=cl+8
af:a2= *_i32(a,uint32(af))
if a2!=0{af=a2+12
goto af
}
*_i32(a,uint32(af))=s
*_i32(a,uint32(b)+32)=3
ag=Fn9949(m,8447544,b+32)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq=Fn37997(m,ag)
a=m.M
a3=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+4)=4
*_i32(a,uint32(t))=8984818
cr=Fn9952(m,ag,cq)
a=m.M
*_i32(a,uint32(t)+16)=a3
*_i32(a,uint32(t)+12)=a3
*_i32(a,uint32(t)+8)=cr
Fn38023(m,ag)
a=m.M
ah=g+8
ag:a4= *_i32(a,uint32(ah))
if a4!=0{ah=a4+12
goto ag
}
*_i32(a,uint32(ah))=t
a5=8561648
cs=Fn37997(m,a5)
a=m.M
ai=cs+1
F=Fn38022(m,ai)
a=m.M
if F==0{goto k
}
if ai==0{goto k
}
base.MemoryCopy(m,F,a5,ai)
k:ct=Fn37997(m,F)
a=m.M
G=Fn38022(m,16)
a=m.M
*_i64(a,uint32(G)+4)=1
Q= *_i32(a,uint32(h)+4)
if Q!=0{goto ah
}
ai: *_i32(a,uint32(G)+12)=ct
*_i32(a,uint32(G))=F
*_i32(a,uint32(h)+4)=G
cv=Fn38006(m,F,9357596)
a=m.M
if cv!=0{goto aj
}
ak:aj=g+12
al:a7= *_i32(a,uint32(aj))
if a7!=0{aj=a7+16
goto al
}
*_i32(a,uint32(aj))=h
cw= *_i32(a,uint32(l0))
ak=cw+12
am:a8= *_i32(a,uint32(ak))
if a8!=0{ak=a8+16
goto am
}
*_i32(a,uint32(ak))=g
goto b
ah:cu= *_i32(a,uint32(Q)+4)
if cu==0{goto l
}
a6= *_i32(a,uint32(Q))
if a6==0{goto l
}
Fn38023(m,a6)
a=m.M
l:Fn38023(m,Q)
a=m.M
goto ai
aj: *_i32(a,uint32(G)+8)=1
goto ak
U:cS= *_i32(a,uint32(R)+4)
if cS==0{goto m
}
bl= *_i32(a,uint32(R))
if bl==0{goto m
}
Fn38023(m,bl)
a=m.M
m:Fn38023(m,R)
a=m.M
goto V
W: *_i32(a,uint32(I)+8)=1
goto X
K:c8= *_i32(a,uint32(S)+4)
if c8==0{goto n
}
bx= *_i32(a,uint32(S))
if bx==0{goto n
}
Fn38023(m,bx)
a=m.M
n:Fn38023(m,S)
a=m.M
goto L
M: *_i32(a,uint32(K)+8)=1
goto N
}
func Fn11186(m*base.Module,l0 int32){a:=m.M
var W,r,f,X,aG,Y,s,aH,aI,H,aJ,d,Z,aa,ab,aK int32
var aL,ac,aM,aN,aO,k,aP,ad,t,g,aQ,ae,aR,I,J,af int32
var ag,ah,u,ai,v,aj,aS,ak,al,am,an,aT,c,ao,ap,aU int32
var aV,aq,aW,aX,aY,l,aZ,ar,w,h,a0,as,a1,K,L,at int32
var au,av,x,aw,y,ax,a2,ay,N,a3,a4,z,e,i,j,O int32
var P,az,a5,aA,a6,aB,a7,a8,A,a9,Q,ba,bb,R,bc,aC int32
var bd,be,B,bf,S,n,o,b,C,D,E,T,aD,bg,bh,aE int32
var aF,U,V,F,p,q,G,bi,bj,bk,bl,bm,bn,bo int32
_,_,_,_,_=aG,a5,bc,bj,bl
W= *(*int32)(unsafe.Add(a,_consts[40]))
if W!=0{goto p
}
r= *(*int32)(unsafe.Add(a,_consts[41]))
if r==0{goto c
}
*_i64(a,uint32(r)+4)=0
f= *_i32(a,uint32(r))
X=0
*_i32(a,uint32(r))=X
aG=28009968
Y= *(*int32)(unsafe.Add(a,_consts[42]))
s=Y-1
*(*int32)(unsafe.Add(a,_consts[42]))=s
aH= *(*int32)(unsafe.Add(a,_consts[43]))
if uint32(s)<=uint32(aH){H=X
goto h
}
if uint32(s)<=8{H=s*12+28009976
goto h
}
aI= *(*int32)(unsafe.Add(a,_consts[44]))
H=aI+Y*12-120
h: *(*int32)(unsafe.Add(a,_consts[41]))=H
if f==0{goto c
}
aJ= *(*int32)(unsafe.Add(a,_consts[45]))
if l0!=0{goto q
}
d=aJ
r:if d==0{goto s
}
aa=8783558
ab=8969280
aK= *_i32(a,uint32(d)+8)
aL=Fn37997(m,aa)
a=m.M
ac=Fn13251(m,aK,aa,aL)
a=m.M
if ac==0{goto t
}
aM= *_i32(a,uint32(ac))
aN=Fn37997(m,ab)
a=m.M
aO=Fn13251(m,aM,ab,aN)
a=m.M
k=aO
u:if k==0{goto v
}
aP=int32(*_u8(a,uint32(k)+8))
if aP!=8{goto i
}
ad= *_i32(a,uint32(k))
t= *_i32(a,uint32(ad)+16)
g= *(*int32)(unsafe.Add(a,_consts[46]))
if t!=g{goto w
}
ak=ad
x:al= *_i32(a,uint32(ak-8))
if al==3{goto y
}
am=base.B2i32(al==2)
z:c=am
j:ao=8783558
ap=8912406
aU= *_i32(a,uint32(d)+8)
aV=Fn37997(m,ao)
a=m.M
aq=Fn13251(m,aU,ao,aV)
a=m.M
if aq==0{goto A
}
aW= *_i32(a,uint32(aq))
aX=Fn37997(m,ap)
a=m.M
aY=Fn13251(m,aW,ap,aX)
a=m.M
l=aY
B:if l!=0{goto C
}
z=int32(base.Ui32(int32(262657))>>(uint(c<<3)%32))
d:e=c
i=base.B2i32(c==0)
j=z
b:O=f
D:P=int32(*_u8(a,uint32(O)+20))
if P==0{goto E
}
F:if d!=0{goto G
}
R=0
*(*int32)(unsafe.Add(a,_consts[41]))=R
bc=28009972
aC= *(*int32)(unsafe.Add(a,_consts[43]))
bd= *(*int32)(unsafe.Add(a,_consts[42]))
*(*int32)(unsafe.Add(a,_consts[43]))=bd
Fn11187(m,R,f,e,P)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[43]))=aC
B= *(*int32)(unsafe.Add(a,_consts[42]))
if uint32(B)<=uint32(aC){S=R
goto k
}
if uint32(B)<=8{goto H
}
bf= *(*int32)(unsafe.Add(a,_consts[44]))
S=bf+B*12-108
k: *(*int32)(unsafe.Add(a,_consts[41]))=S
I:if i!=0{goto J
}
n=0
o=n
b=f
C=n
D=n
E=n
T=n
K:aD= *_i32(a,uint32(b)+24)
switch j&255-2{case 0:goto L
case 1:goto M
case 2:goto e
default:}
l:aE=0
*_i32(a,uint32(b)+24)=aE
if C==aE{goto N
}
*_i32(a,uint32(C)+24)=b
U=o
V=b
F=D
p=E
q=T
m:if aD!=0{o=U
b=aD
C=V
D=F
E=p
T=q
goto K
}
if p!=0{goto O
}
P:if q==0{goto c
}
Fn11183(m,q)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
c:return
p: *(*int32)(unsafe.Add(a,_consts[40]))=W-1
return
J:Fn11183(m,f)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
return
q:d=l0
goto r
s:Z=1
e=0
i=Z
j=Z
goto b
t:k=0
goto u
v:c=0
goto j
i:an=0
Fn13878(m,8985345,an)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c=an
goto j
w:aQ=int32(*_u8(a,uint32(g)+16))
if aQ&1!=0{goto Q
}
ah=t
R:u= *_i32(a,uint32(ah)+8)
ai=base.B2i32(u==g)
if u==g{v=ai
goto f
}
if u!=0{ah=u
goto R
}
v=ai
f:aj=v
S:if aj==0{goto i
}
aS= *_i32(a,uint32(k))
ak=aS
goto x
Q:ae= *_i32(a,uint32(t)+312)
if ae==0{goto T
}
aR= *_i32(a,uint32(t)+328)
I=aR
J=ae-1
U:af= *_i32(a,uint32(I))
ag=base.B2i32(af==g)
if af==g{v=ag
goto f
}
if J!=0{I=I+4
J=J-1
goto U
}
v=ag
goto f
T:aj=0
goto S
y:am=2
goto z
a:return
n:Fn13878(m,8912667,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
z=int32(base.Ui32(int32(262657))>>(uint(c<<3)%32))
goto d
V:z=int32(base.Ui32(int32(262657))>>(uint(c<<3)%32))
goto d
W:z=int32(base.Ui32(int32(262657))>>(uint(c<<3)%32))
goto d
A:l=0
goto B
C:aZ=int32(*_u8(a,uint32(l)+8))
if aZ!=8{goto n
}
ar= *_i32(a,uint32(l))
w= *_i32(a,uint32(ar)+16)
h= *(*int32)(unsafe.Add(a,_consts[47]))
if w!=h{goto X
}
ay=ar
Y:N=1
a3= *_i32(a,uint32(ay-8))
switch a3-N{case 0:goto W
case 1:e=c
i=N
j=N
goto b
case 2:goto Z
case 3:goto aa
case 4:goto ab
default:goto V
}
X:a0=int32(*_u8(a,uint32(h)+16))
if a0&1!=0{goto ac
}
av=w
ad:x= *_i32(a,uint32(av)+8)
aw=base.B2i32(x==h)
if x==h{y=aw
goto g
}
if x!=0{av=x
goto ad
}
y=aw
g:ax=y
ae:if ax==0{goto n
}
a2= *_i32(a,uint32(l))
ay=a2
goto Y
ac:as= *_i32(a,uint32(w)+312)
if as==0{goto af
}
a1= *_i32(a,uint32(w)+328)
K=a1
L=as-1
ag:at= *_i32(a,uint32(K))
au=base.B2i32(at==h)
if at==h{y=au
goto g
}
if L!=0{K=K+4
L=L-1
goto ag
}
y=au
goto g
af:ax=0
goto ae
ab:e=c
i=0
j=4
goto b
Z:e=c
i=0
j=2
goto b
aa:e=c
i=0
j=3
goto b
E:az= *_i32(a,uint32(O)+24)
if az!=0{O=az
goto D
}
goto F
G: *(*int32)(unsafe.Add(a,_consts[41]))=0
a5=28009972
aA= *(*int32)(unsafe.Add(a,_consts[43]))
a6= *(*int32)(unsafe.Add(a,_consts[42]))
*(*int32)(unsafe.Add(a,_consts[43]))=a6
aB= *_i32(a,uint32(d)+24)
a7= *_i32(a,uint32(aB))
*_i32(a,uint32(aB))=a7+1
Fn11187(m,d,f,e,P)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[43]))=aA
A= *(*int32)(unsafe.Add(a,_consts[42]))
if uint32(A)<=uint32(aA){Q=0
goto o
}
if uint32(A)<=8{goto ah
}
a9= *(*int32)(unsafe.Add(a,_consts[44]))
Q=a9+A*12-108
o: *(*int32)(unsafe.Add(a,_consts[41]))=Q
ba= *_i32(a,uint32(d)+24)
Fn13499(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto I
ah:Q=A*12+28009976
goto o
H:S=B*12+28009976
goto k
e: *_i32(a,uint32(b)+24)=0
if o!=0{goto ai
}
aF=b
aj:U=b
V=C
F=D+1
p=aF
q=T
goto m
L:bh=int32(*_u8(a,uint32(b)+20))
if bh==0{goto e
}
goto l
M:bg=int32(*_u8(a,uint32(b)+20))
if bg!=1{goto l
}
goto e
N:U=o
V=b
F=D
p=E
q=b
goto m
ai: *_i32(a,uint32(o)+24)=b
aF=E
goto aj
O:G=Fn11435(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(G)+4)=F
*_i32(a,uint32(G))=p
bj=28009980
bk= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[48]))=G
*_i32(a,uint32(G)+8)=bk
bl=28009984
bm= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[49]))=bm+1
goto P
}
func Fn11348(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var J,d,K,c,b,L,N,O,P,x,Q,R,S,g,T,U int32
var V,h,W,X,Y,i,Z,aa,ab,j,ac,ad,ae,k,af,ag int32
var ah,l,ai,aj,ak,n,al,am,an,o,ao,ap,aq,p,ar,as int32
var at,e,au,av,aw,f,ax,ay,az,q,aA,aB,aC,y,aD,aE int32
var z,A,aF,aG,aH,aI,aJ,aK,r,aL,aM,s,aN,aO,aP,t int32
var aQ,aR,aS,B,aT,aU,aV,aW,aX,aY,aZ,a0,u,C,a1,a2 int32
var a3,a4,D,a5,a6,a7,E,a8,a9,F,ba,bb,G,bc,bd,v int32
var be,bf,bg,H,w,bh,bi,bj,I,bk,bl int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=L,O,Q,T,W,Z,ac,af,ai,al,ao,ar,au,ax,aA,aD
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aF,aH,aJ,aO,aR,aT,aY,a3,a6,a8,ba,bc,be,bh,bk
J=m.G0
d=J-176
m.G0=d
K= *_i32(a,uint32(l0)+8)
c=K+l1*56
b= *(*int32)(unsafe.Add(a,_consts[50]))
if 0<l1{goto d
}
e: *_i32(a,uint32(d)+160)=l1
O=Fn37939(m,b,9360466,d+160)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
x= *_i32(a,uint32(c)+4)
if x&1!=0{goto f
}
g=x
g:if g&4096!=0{goto h
}
h=g
i:if h&2!=0{goto j
}
i=h
k:if i&4!=0{goto l
}
j=i
m:if j&8!=0{goto n
}
k=j
o:if k&4112!=0{goto p
}
l=k
q:if l&32!=0{goto r
}
n=l
s:if n&64!=0{goto t
}
o=n
u:if o&128!=0{goto v
}
p=o
w:if p&256!=0{goto x
}
e=p
y:if l2&1!=0{f=e
goto b
}
if e<0{f=e
goto b
}
au=Fn37951(m,8955464,12,1,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(c)+4)
f=aw
b:if f&2048!=0{goto z
}
q=f
A:if q&65536!=0{goto B
}
y=q
C:if y&131072!=0{goto D
}
E:z= *_i32(a,uint32(c)+12)
if z!=0{goto F
}
aH=Fn37951(m,8395790,6,1,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
G:aJ=Fn37942(m,10,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
r= *_i32(a,uint32(c)+20)
if r!=0{goto H
}
I:aV= *_i32(a,uint32(c)+16)
if aV!=0{goto J
}
K:E= *_i32(a,uint32(c)+28)
if 0<=E{goto L
}
M:F= *_i32(a,uint32(c)+36)
if 0<=F{goto N
}
O:G= *_i32(a,uint32(c)+32)
if 0<=G{goto P
}
Q:v= *_i32(a,uint32(c)+40)
if 0<=v{goto R
}
S:m.G0=d+176
return
d:L=Fn37942(m,10,b)
a=m.M
N=m.ExcPending
if N==0{goto e
}
a:return
f:Q=Fn37951(m,8471741,6,1,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(c)+4)
g=S
goto g
h:T=Fn37951(m,8438625,5,1,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(c)+4)
h=V
goto i
j:W=Fn37951(m,8434905,7,1,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(c)+4)
i=Y
goto k
l:Z=Fn37951(m,8514943,7,1,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(c)+4)
j=ab
goto m
n:ac=Fn37951(m,8498200,5,1,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(c)+4)
k=ae
goto o
p:af=Fn37951(m,8399660,6,1,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(c)+4)
l=ah
goto q
r:ai=Fn37951(m,8399853,4,1,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(c)+4)
n=ak
goto s
t:al=Fn37951(m,8833244,6,1,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(c)+4)
o=an
goto u
v:ao=Fn37951(m,8409058,8,1,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(c)+4)
p=aq
goto w
x:ar=Fn37951(m,9006965,12,1,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(c)+4)
e=at
goto y
z:ax=Fn37951(m,8967719,17,1,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(c)+4)
q=az
goto A
B:aA=Fn37951(m,8677535,12,1,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(c)+4)
y=aC
goto C
D:aD=Fn37951(m,8950509,12,1,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto E
F:A= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+144)=A
*_i32(a,uint32(d)+148)=z+A-1
aF=Fn37939(m,b,9161056,d+144)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto G
H:aL= *_i32(a,uint32(l0)+12)
aM= *_i32(a,uint32(c)+24)
s=aL+aM<<2
aN= *_i32(a,uint32(s))
*_i32(a,uint32(d)+128)=aN
aO=Fn37939(m,b,9091975,d+128)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if r!=1{goto T
}
U:aT=Fn37951(m,9825777,2,1,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto I
T:t=s+4
V:aQ= *_i32(a,uint32(t))
*_i32(a,uint32(d)+112)=aQ
aR=Fn37939(m,b,9091993,d+112)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
B=t+4
if uint32(B)<uint32(s+r<<2){t=B
goto V
}
goto U
J:aW= *_i32(a,uint32(c))
aX= *_i32(a,uint32(aW))
*_i32(a,uint32(d)+96)=aX
aY=Fn37939(m,b,9091937,d+96)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(c)+16)
if 2<=uint32(a0){goto W
}
X:a6=Fn37951(m,9825777,2,1,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto K
W:u=4
C=1
Y:a1= *_i32(a,uint32(c))
a2= *_i32(a,uint32(a1+u))
*_i32(a,uint32(d)+80)=a2
a3=Fn37939(m,b,9091993,d+80)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
D=C+1
a5= *_i32(a,uint32(c)+16)
if uint32(D)<uint32(a5){u=u+4
C=D
goto Y
}
goto X
L: *_i32(a,uint32(d)+64)=E
a8=Fn37939(m,b,9769661,d- -64)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto M
N: *_i32(a,uint32(d)+48)=F
ba=Fn37939(m,b,9769771,d+48)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto O
P: *_i32(a,uint32(d)+32)=G
bc=Fn37939(m,b,9769737,d+32)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto Q
R: *_i32(a,uint32(d)+16)=v
be=Fn37939(m,b,9091953,d+16)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(bg+v*56)+44)
if 0<=H{goto Z
}
c:bk=Fn37951(m,9825777,2,1,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto S
Z:w=H
aa: *_i32(a,uint32(d))=w
bh=Fn37939(m,b,9091993,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(bj+w*56)+44)
if 0<=I{w=I
goto aa
}
goto c
goto c
}
func Fn12285(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ad,e,ae,o,C,D,af,j,l,E,F,G,H,b,p,I int32
var ag,ah,ai,aj,q,ak,J,al,K,am,an,f,ao,ap,aq,ar int32
var as,r,at,L,au,N,av,aw,ax,O,ay,P,az,aA,aB,aC int32
var s,aD,Q,aE,R,aF,aG,aH,aI,g,aJ,aK,aL,aM,aN,S int32
var aO,aP,c,h,aQ,T,aR,aS,aT,aU,t,aV,d,aW,aX,u int32
var aY,aZ,v,a0,a1,a2,a3,a4,U,a5,w,a6,k,a7,n,a8 int32
var x,a9,ba,y,V,bb,i,bc,W,bd,be,bf,bg,z,bh,X int32
var bi,Y,bj,bk,bl,bm,bn,A,bo,Z,bp,aa,bq,br,bs,B int32
var bt,ab,bu,ac,bv,bw,bx int32
var by int64
ad=m.G0
e=ad-16
m.G0=e
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+12)=0
ae= *_i32(a,uint32(l1)+4)
o=l0+ae
C=int32(*_u8(a,uint32(o)+8))
if C==12{goto n
}
j=o
l=C
o:E=l&255
if E==7{goto p
}
if E==10{goto q
}
b=j
p=l
r:I=p&255
if I!=8{goto s
}
f= *_i32(a,uint32(b))
ao= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ao+1
ap= *_i32(a,uint32(l1)+8)
aq= *_i32(a,uint32(l1)+32)
Fn12278(m,f,l0+ap,l0+aq,l1,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l1)+32)
r=l0+as
at=int32(*_u8(a,uint32(r)+9))
if at==0{goto f
}
L= *_i32(a,uint32(r))
au= *_i32(a,uint32(L))
N=au-1
*_i32(a,uint32(L))=N
if N!=0{goto f
}
av= *_i32(a,uint32(r))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f:ax= *_i32(a,uint32(f))
O=ax-1
*_i32(a,uint32(f))=O
if O!=0{goto b
}
Fn13596(m,f)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b:bn= *_i32(a,uint32(l1)+8)
A=l0+bn
bo=int32(*_u8(a,uint32(A)+9))
if bo==0{goto g
}
Z= *_i32(a,uint32(A))
bp= *_i32(a,uint32(Z))
aa=bp-1
*_i32(a,uint32(Z))=aa
if aa!=0{goto g
}
bq= *_i32(a,uint32(A))
Fn13802(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
g:bs= *_i32(a,uint32(l1)+4)
B=l0+bs
bt=int32(*_u8(a,uint32(B)+9))
if bt==0{goto h
}
ab= *_i32(a,uint32(B))
bu= *_i32(a,uint32(ab))
ac=bu-1
*_i32(a,uint32(ab))=ac
if ac!=0{goto h
}
bv= *_i32(a,uint32(B))
Fn13802(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
h:bx= *_i32(a,uint32(l0))
m.G0=e+16
return bx+56
n:D= *_i32(a,uint32(o))
af=int32(*_u8(a,uint32(D)+8))
j=D
l=af
goto o
d:bg= *_i32(a,uint32(l1)+32)
z=l0+bg
bh=int32(*_u8(a,uint32(z)+9))
if bh==0{goto i
}
X= *_i32(a,uint32(z))
bi= *_i32(a,uint32(X))
Y=bi-1
*_i32(a,uint32(X))=Y
if Y!=0{goto i
}
bj= *_i32(a,uint32(z))
Fn13802(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
i:bl=int32(*_u8(a,uint32(l1)+27))
if bl==0{goto b
}
bm= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bm)+8)=1
goto b
c:h= *_i32(a,uint32(c))
aQ= *_i32(a,uint32(h))
if uint32(aQ)<2{goto t
}
T=Fn13279(m,h)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=T
aS=int32(*_u8(a,uint32(h)+4))
if aS&64!=0{t=T
goto j
}
aT= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aT-1
aU= *_i32(a,uint32(c))
t=aU
j:aV= *_i32(a,uint32(l1)+8)
d=Fn12284(m,t,l0+aV,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if d==0{goto d
}
aX= *_i32(a,uint32(l1)+32)
u=l0+aX
aY=int32(*_u8(a,uint32(d)+9))
if aY==0{k=d
goto k
}
aZ=int32(*_u8(a,uint32(d)+8))
if aZ==10{goto u
}
w=d
v:a6= *_i32(a,uint32(w))
*_i32(a,uint32(e)+12)=a6
k=w
k:by= *_i64(a,uint32(u))
a7= *_i32(a,uint32(u)+8)
*_i32(a,uint32(k)+8)=a7
*_i64(a,uint32(k))=by
n=k
w:a8=int32(*_u8(a,uint32(l1)+27))
if a8==0{goto l
}
x= *_i32(a,uint32(n))
a9= *_i32(a,uint32(n)+4)
ba= *_i32(a,uint32(l1)+12)
y=l0+ba
V= *_i32(a,uint32(n)+8)
*_i32(a,uint32(y)+8)=V
*_i32(a,uint32(y)+4)=a9
*_i32(a,uint32(y))=x
if V&65280==0{goto l
}
bb= *_i32(a,uint32(x))
*_i32(a,uint32(x))=bb+1
l:i= *_i32(a,uint32(e)+12)
if i==0{goto b
}
bc= *_i32(a,uint32(i))
W=bc-1
*_i32(a,uint32(i))=W
if W==0{goto x
}
be= *_i32(a,uint32(i)+4)
if be&-1008!=0{goto b
}
Fn13207(m,i)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
p:c=j
goto c
q:F= *_i32(a,uint32(j))
G=F+8
H=int32(*_u8(a,uint32(F)+16))
if H==7{c=G
goto c
}
b=G
p=H
goto r
y:if uint32(p&255)<=2{goto z
}
Fn12279(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto d
s:if I!=6{goto y
}
ag= *_i32(a,uint32(l1)+8)
ah= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+ag,l0+ah,l1,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l1)+32)
q=l0+aj
ak=int32(*_u8(a,uint32(q)+9))
if ak==0{goto b
}
J= *_i32(a,uint32(q))
al= *_i32(a,uint32(J))
K=al-1
*_i32(a,uint32(J))=K
if K!=0{goto b
}
am= *_i32(a,uint32(q))
Fn13802(m,am)
a=m.M
an=m.ExcPending
if an==0{goto b
}
a:return 0
z:if l&255!=10{goto e
}
P= *_i32(a,uint32(j))
az= *_i32(a,uint32(P)+24)
if az==0{goto e
}
aA=Fn12087(m,P)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto e
}
aC= *_i32(a,uint32(l1)+32)
s=l0+aC
aD=int32(*_u8(a,uint32(s)+9))
if aD==0{goto m
}
Q= *_i32(a,uint32(s))
aE= *_i32(a,uint32(Q))
R=aE-1
*_i32(a,uint32(Q))=R
if R!=0{goto m
}
aF= *_i32(a,uint32(s))
Fn13802(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
m:aH=int32(*_u8(a,uint32(l1)+27))
if aH&6==0{goto b
}
aI= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aI)+8)=0
goto b
e:g=Fn13254(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(b))=g
aK=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if aK!=2{c=b
goto c
}
aL= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aL+1
Fn13870(m,8192,9041323,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(g))
S=aN-1
*_i32(a,uint32(g))=S
if S!=0{c=b
goto c
}
Fn13315(m,g)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto d
t:t=h
goto j
u:v= *_i32(a,uint32(d))
a0= *_i32(a,uint32(v)+24)
if a0!=0{goto A
}
U=v+8
a5=int32(*_u8(a,uint32(v)+17))
if a5==0{k=U
goto k
}
w=U
goto v
A:a1= *_i32(a,uint32(l0)+12)
a2= *_i32(a,uint32(a1)+4)
a3=Fn12092(m,d,u,2,int32(uint32(a2)>>31),e+12)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
n=a3
goto w
x:Fn13802(m,i)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
goto b
}
func Fn12306(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var av,aw,ax,f,b,ay,v,Q,R,az,o,S,T,U,aA,V int32
var c,W,aB,aC,p,aD,q,aE,aF,i,aG,w,aH,aI,d,x int32
var aJ,aK,aL,aM,j,X,aN,Y,aO,y,z,aP,Z,A,aa,r int32
var s,ab,aQ,aR,ac,B,ad,C,t,ae,aS,aT,aU,af,aV,aW int32
var aX,aY,aZ,D,a0,a1,E,ag,a2,F,a3,ah,a4,a5,a6,G int32
var ai,H,a7,a8,a9,g,ba,bb,I,bc,bd,be,bf,bg,aj,bh int32
var J,bi,h,K,bj,ak,bk,n,bl,L,bm,bn,N,al,bo,k int32
var bp,bq,br,bs,bt,bu,bv,bw,e,bx,am,an,ao,by,O,ap int32
var bz,u,bA,aq,bB,l,bC,ar,bD,bE,bF,bG,P,bH,as,bI int32
var at,bJ,bK,bL int32
var au,bM,bN int64
_,_=aL,aX
av=m.G0
aw=m.G4
if av-aw<65536{goto p
}
ax=m.G0
f=ax-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
b= *_i32(a,uint32(l1)+32)
ay= *_i32(a,uint32(l1)+4)
v=l0+ay
Q=int32(*_u8(a,uint32(v)+8))
if Q==12{goto q
}
o=v
S=Q
r:T=S&255
if T!=8{goto s
}
V=o
t:c= *_i32(a,uint32(V))
W= *_i32(a,uint32(c)+16)
aB= *_i32(a,uint32(l0)+40)
aC= *_i32(a,uint32(l1)+16)
p=aB+aC
aD= *_i32(a,uint32(p))
if W!=aD{k=c
goto c
}
q= *_i32(a,uint32(p)+4)
if 16<=q{goto u
}
if q<0{goto v
}
if q&4==0{k=c
goto c
}
F= *_i32(a,uint32(p)+8)
a3= *_i32(a,uint32(F)+28)
if a3&33554431!=0{goto w
}
ah=0
x:a4= *_i32(a,uint32(F))
G=ah
ai=a4
y:H=c+ai
a7=int32(*_u8(a,uint32(H)+8))
if a7==0{k=c
goto c
}
if G==0{g=H
goto g
}
a8=Fn12308(m,G,H,b,f+12,0,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
e=a8
e:bx=int32(*_u8(a,uint32(l1)+27))
if bx==0{goto b
}
if e==0{goto b
}
am= *_i32(a,uint32(e)+8)
if am&65280==0{u=e
goto h
}
if am&255==10{goto z
}
O=e
A:ap= *_i32(a,uint32(O))
bz= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=bz+1
u=O
h:bN= *_i64(a,uint32(u))
bA= *_i32(a,uint32(l1)+12)
aq=l0+bA
bB= *_i32(a,uint32(u)+8)
*_i32(a,uint32(aq)+8)=bB
*_i64(a,uint32(aq))=bN
b:l= *_i32(a,uint32(f)+12)
if l==0{goto d
}
bC= *_i32(a,uint32(l))
ar=bC-1
*_i32(a,uint32(l))=ar
if ar==0{goto B
}
bE= *_i32(a,uint32(l)+4)
if bE&-1008!=0{goto d
}
Fn13207(m,l)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
d:bG= *_i32(a,uint32(l1)+4)
P=l0+bG
bH=int32(*_u8(a,uint32(P)+9))
if bH==0{goto i
}
as= *_i32(a,uint32(P))
bI= *_i32(a,uint32(as))
at=bI-1
*_i32(a,uint32(as))=at
if at!=0{goto i
}
bJ= *_i32(a,uint32(P))
Fn13802(m,bJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
i:bL= *_i32(a,uint32(l0))
m.G0=f+16
return bL+56
p:base.Wasm_trap_unreachable()
for{}
c:bp= *_i32(a,uint32(l1)+8)
bq= *_i32(a,uint32(bp))
br= *_i32(a,uint32(l0)+40)
bs= *_i32(a,uint32(l1)+16)
bt= *_i32(a,uint32(k)+20)
bu= *_i32(a,uint32(bt)+24)
bv=m.T0[bu].(func(*base.Module,int32,int32,int32,int32)int32)(m,k,bq,b,br+bs)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
e=bv
goto e
g:ba=int32(*_u8(a,uint32(g)+9))
if ba==0{h=g
goto j
}
bb=int32(*_u8(a,uint32(g)+8))
if bb==10{goto C
}
J=g
D:bi= *_i32(a,uint32(J))
*_i32(a,uint32(f)+12)=bi
h=J
j:K= *_i32(a,uint32(b))
bj= *_i32(a,uint32(b)+4)
ak= *_i32(a,uint32(b)+8)
*_i32(a,uint32(h)+8)=ak
*_i32(a,uint32(h)+4)=bj
*_i32(a,uint32(h))=K
if ak&65280==0{n=h
goto k
}
bk= *_i32(a,uint32(K))
*_i32(a,uint32(K))=bk+1
n=h
k:bl=int32(*_u8(a,uint32(l1)+27))
if bl==0{goto b
}
L= *_i32(a,uint32(n))
bm= *_i32(a,uint32(n)+4)
bn= *_i32(a,uint32(l1)+12)
N=l0+bn
al= *_i32(a,uint32(n)+8)
*_i32(a,uint32(N)+8)=al
*_i32(a,uint32(N)+4)=bm
*_i32(a,uint32(N))=L
if al&65280==0{goto b
}
bo= *_i32(a,uint32(L))
*_i32(a,uint32(L))=bo+1
goto b
l:a5= *_i32(a,uint32(l1)+8)
Fn12307(m,o,a5,l1,l0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
e=28089048
goto e
q:R= *_i32(a,uint32(v))
az=int32(*_u8(a,uint32(R)+8))
o=R
S=az
goto r
s:if T!=10{goto l
}
U= *_i32(a,uint32(o))
aA=int32(*_u8(a,uint32(U)+16))
if aA!=8{goto l
}
V=U+8
goto t
u:aE= *_i32(a,uint32(p)+8)
G=aE
ai=q
goto y
v:aF= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(aF))
aG= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(aG){goto E
}
d=c
x=W
F:aJ= *_i32(a,uint32(x)+244)
if aJ!=0{goto m
}
aK=int32(*_u8(a,uint32(x)+17))
if aK&128==0{goto m
}
aL=Fn13538(m,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
m:j= *_i32(a,uint32(d)+24)
if j!=0{goto G
}
H:ae= *_i32(a,uint32(d)+16)
aS= *_i32(a,uint32(ae)+244)
if aS!=0{k=d
goto c
}
aT=int32(*_u8(a,uint32(ae)+17))
if aT&128==0{k=d
goto c
}
aU=int32(*_u8(a,uint32(b)+9))
if aU!=0{goto I
}
J:aW= *_i32(a,uint32(d)+24)
aX=Fn13285(m,aW,i,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(l1)+27))
if aZ==0{goto b
}
D= *_i32(a,uint32(b))
a0= *_i32(a,uint32(b)+4)
a1= *_i32(a,uint32(l1)+12)
E=l0+a1
ag= *_i32(a,uint32(b)+8)
*_i32(a,uint32(E)+8)=ag
*_i32(a,uint32(E)+4)=a0
*_i32(a,uint32(E))=D
if ag&65280==0{goto b
}
a2= *_i32(a,uint32(D))
*_i32(a,uint32(D))=a2+1
goto b
E:w=Fn13494(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if w==0{e=28089048
goto e
}
aI= *_i32(a,uint32(w)+16)
d=w
x=aI
goto F
a:return 0
G:X= *_i32(a,uint32(j))
if 2<=uint32(X){goto K
}
y=j
L:z= *_i32(a,uint32(y)+16)
aP= *_i32(a,uint32(y)+12)
au= *_i64(a,uint32(i)+8)
Z= *_i32(a,uint32(z+(aP|base.I32_wrap_i64(au))<<2))
if Z== -1{goto M
}
A=Z+z
aa= *_i32(a,uint32(A)+24)
if aa==i{C=A
goto n
}
r=A
s=aa
N:bM= *_i64(a,uint32(r)+16)
if bM!=au{goto f
}
if s==0{goto f
}
ab= *_i32(a,uint32(s)+16)
aQ= *_i32(a,uint32(i)+16)
if ab!=aQ{goto f
}
aR=Fn37983(m,s+20,i+20,ab)
a=m.M
if aR==0{C=r
goto n
}
f:ac= *_i32(a,uint32(r)+12)
if ac== -1{goto O
}
B=ac+z
ad= *_i32(a,uint32(B)+24)
if ad!=i{r=B
s=ad
goto N
}
C=B
n:t=C
o:if t!=0{g=t
goto g
}
goto H
K:aN=int32(*_u8(a,uint32(j)+4))
if aN&64==0{goto P
}
Q:Y=Fn13279(m,j)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(d)+24)=Y
y=Y
goto L
P: *_i32(a,uint32(j))=X-1
goto Q
M:t=0
goto o
O:t=0
goto o
I:af= *_i32(a,uint32(b))
aV= *_i32(a,uint32(af))
*_i32(a,uint32(af))=aV+1
goto J
w:ah=F
goto x
C:I= *_i32(a,uint32(g))
bc= *_i32(a,uint32(I)+24)
if bc!=0{goto R
}
aj=I+8
bh=int32(*_u8(a,uint32(I)+17))
if bh==0{h=aj
goto j
}
J=aj
goto D
R:bd= *_i32(a,uint32(l0)+12)
be= *_i32(a,uint32(bd)+4)
bf=Fn12092(m,g,b,1,int32(uint32(be)>>31),f+12)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
n=bf
goto k
z:an= *_i32(a,uint32(e))
ao=an+8
by=int32(*_u8(a,uint32(an)+17))
if by==0{u=ao
goto h
}
O=ao
goto A
B:Fn13802(m,l)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto d
goto d
}
func Fn12379(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ai,aj,ak,b,al,am,G,H,an,I,f,ao,g,ap,c,t int32
var j,aq,J,K,ar,u,as,at,au,av,aw,v,ax,w,ay,L int32
var az,aA,aB,aC,k,N,aD,O,aE,x,o,y,aF,P,z,Q int32
var p,q,R,aG,aH,S,A,T,B,r,U,aI,aJ,C,aK,aL int32
var aM,l,aN,aO,s,aP,aQ,aR,aS,aT,V,aU,aV,d,W,X int32
var Y,aW,aX,e,aY,aZ,a0,a1,a2,a3,a4,a5,n,a6,a7,Z int32
var a8,D,aa,a9,ba,h,bb,E,bc,bd,F,ab,be,i,bf,ac int32
var bg,ad,bh,ae,bi,af,ag,bj int32
var ah,bk,bl,bm int64
ai=m.G0
aj=m.G4
if ai-aj<65536{goto p
}
ak=m.G0
b=ak-32
m.G0=b
al= *_i32(a,uint32(l4)+40)
am= *_i32(a,uint32(l3)+16)
*_i32(a,uint32(b)+12)=0
G=int32(*_u8(a,uint32(l0)+8))
if G!=8{goto q
}
I=l0
r:f= *_i32(a,uint32(I))
ao= *_i32(a,uint32(f)+16)
g=al+am&-2
ap= *_i32(a,uint32(g))
if ao==ap{goto s
}
*_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
e:U= *_i32(a,uint32(l1))
aI= *_i32(a,uint32(f)+20)
aJ= *_i32(a,uint32(aI)+36)
C=m.T0[aJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,U,1,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if C==0{goto t
}
aT=int32(*_u8(a,uint32(C)+8))
if aT!=15{V=C
goto h
}
*_i32(a,uint32(b)+24)=15
c:aU= *_i32(a,uint32(g)+8)
d=aU
b:W=int32(*_u8(a,uint32(b)+24))
if W!=12{goto u
}
e= *_i32(a,uint32(b)+16)
aY=int32(*_u8(a,uint32(l3)+16))
if aY&1==0{goto i
}
aZ=int32(*_u8(a,uint32(l2)+8))
if aZ==10{goto i
}
a0=Fn12370(m,e,l2,b+12,l4)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
h=a0
d:bb=int32(*_u8(a,uint32(l3)+27))
if bb==0{goto j
}
E= *_i32(a,uint32(h))
bc= *_i32(a,uint32(h)+4)
bd= *_i32(a,uint32(l3)+12)
F=l4+bd
ab= *_i32(a,uint32(h)+8)
*_i32(a,uint32(F)+8)=ab
*_i32(a,uint32(F)+4)=bc
*_i32(a,uint32(F))=E
if ab&65280==0{goto j
}
be= *_i32(a,uint32(E))
*_i32(a,uint32(E))=be+1
j:i= *_i32(a,uint32(b)+12)
if i==0{goto f
}
bf= *_i32(a,uint32(i))
ac=bf-1
*_i32(a,uint32(i))=ac
if ac==0{goto v
}
ad= *_i32(a,uint32(i)+4)
if ad==26{goto w
}
af=i
ag=ad
x:if ag&-1008!=0{goto f
}
Fn13207(m,af)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
f:m.G0=b+32
return
p:base.Wasm_trap_unreachable()
for{}
k:Fn12307(m,l0,l1,l3,l4)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+24)=15
d=0
goto b
q:if G!=10{goto k
}
H= *_i32(a,uint32(l0))
an=int32(*_u8(a,uint32(H)+16))
if an!=8{goto k
}
I=H+8
goto r
s:c= *_i32(a,uint32(g)+8)
t= *_i32(a,uint32(g)+4)
if 16<=t{goto y
}
if 0<t{goto e
}
k= *_i32(a,uint32(f)+24)
if k==0{goto e
}
N= *_i32(a,uint32(k))
if 2<=uint32(N){goto z
}
x=k
A:o= *_i32(a,uint32(l1))
y= *_i32(a,uint32(x)+16)
aF= *_i32(a,uint32(x)+12)
ah= *_i64(a,uint32(o)+8)
P= *_i32(a,uint32(y+(aF|base.I32_wrap_i64(ah))<<2))
if P== -1{goto B
}
z=P+y
Q= *_i32(a,uint32(z)+24)
if Q==o{B=z
goto l
}
p=z
q=Q
C:bk= *_i64(a,uint32(p)+16)
if bk!=ah{goto g
}
if q==0{goto g
}
R= *_i32(a,uint32(q)+16)
aG= *_i32(a,uint32(o)+16)
if R!=aG{goto g
}
aH=Fn37983(m,q+20,o+20,R)
a=m.M
if aH==0{B=p
goto l
}
g:S= *_i32(a,uint32(p)+12)
if S== -1{goto D
}
A=S+y
T= *_i32(a,uint32(A)+24)
if T!=o{p=A
q=T
goto C
}
B=A
l:r=B
m:if r==0{goto e
}
*_i32(a,uint32(b)+24)=12
*_i32(a,uint32(b)+16)=r
d=c
goto b
y:j=t+f
aq=int32(*_u8(a,uint32(j)+8))
if aq==0{goto e
}
*_i32(a,uint32(b)+24)=12
*_i32(a,uint32(b)+16)=j
if c==0{goto E
}
J= *_i32(a,uint32(c)+4)
if J&7296==0{d=c
goto b
}
if J&128==0{goto F
}
G:ax=int32(*_u8(a,uint32(j)+8))
if ax==8{goto H
}
aA=int32(*_u8(a,uint32(c)+4))
if aA&128!=0{goto I
}
Fn12056(m,c,8411317)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
J: *_i32(a,uint32(b)+24)=15
d=c
goto b
E:d=0
goto b
F:K= *(*int32)(unsafe.Add(a,_consts[30]))
if K==0{goto K
}
u=K
L:as= *_i32(a,uint32(c)+20)
if u==as{goto M
}
at=int32(*_u8(a,uint32(c)+5))
if at&8==0{goto N
}
au= *_i32(a,uint32(c)+32)
av= *_i32(a,uint32(au)+20)
aw=Fn13547(m,av,u)
a=m.M
v=aw
n:if v!=0{d=c
goto b
}
goto G
K:ar=Fn12017(m)
a=m.M
u=ar
goto L
M:v=1
goto n
N:v=0
goto n
H:w= *_i32(a,uint32(j))
ay= *_i32(a,uint32(j)+4)
L= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+24)=L
*_i32(a,uint32(b)+20)=ay
*_i32(a,uint32(b)+16)=w
if L&65280==0{d=c
goto b
}
az= *_i32(a,uint32(w))
*_i32(a,uint32(w))=az+1
d=c
goto b
I:Fn12054(m,c)
a=m.M
aB=m.ExcPending
if aB==0{goto J
}
a:return
z:aD=int32(*_u8(a,uint32(k)+4))
if aD&64==0{goto O
}
P:O=Fn13279(m,k)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(f)+24)=O
x=O
goto A
O: *_i32(a,uint32(k))=N-1
goto P
B:r=0
goto m
D:r=0
goto m
h: *_i32(a,uint32(b)+24)=12
*_i32(a,uint32(b)+16)=V
goto c
t:aL= *_i32(a,uint32(f)+20)
aM= *_i32(a,uint32(aL)+20)
l=m.T0[aM].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,U,1,g,b+16)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if l==b+16{goto Q
}
aS= *(*int32)(unsafe.Add(a,_consts[28]))
if aS==0{V=l
goto h
}
*_i32(a,uint32(b)+24)=15
goto c
Q:aO=int32(*_u8(a,uint32(l)+8))
if aO!=10{goto c
}
s= *_i32(a,uint32(l))
aP= *_i32(a,uint32(s))
if aP!=1{goto c
}
bl= *_i64(a,uint32(s)+8)
aQ= *_i32(a,uint32(s)+16)
*_i32(a,uint32(l)+8)=aQ
*_i64(a,uint32(l))=bl
Fn11458(m,s)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto c
u:X=28089048
if W==15{h=X
goto d
}
Y=0
Fn13876(m,Y,8522529,Y)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn13803(m,b+16)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
h=X
goto d
i:if d==0{goto o
}
a2= *_i32(a,uint32(d)+28)
if a2&33554431==0{goto o
}
a3=Fn12401(m,d,e,l2,b+12,l4)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
h=a3
goto d
o:a5=int32(*_u8(a,uint32(l2)+8))
if a5!=10{goto R
}
if l2==e{h=e
goto d
}
Z= *_i32(a,uint32(l2))
a8= *_i32(a,uint32(Z))
D=Z
aa=a8+1
S: *_i32(a,uint32(D))=aa
a9=int32(*_u8(a,uint32(e)+9))
if a9!=0{goto T
}
U: *_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=D
h=e
goto d
R:n=Fn11437(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i64(a,uint32(n))=111669149697
*_i32(a,uint32(n)+24)=0
a7= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=778
bm= *_i64(a,uint32(l2))
*_i32(a,uint32(l2))=n
*_i32(a,uint32(n)+16)=a7
*_i64(a,uint32(n)+8)=bm
D=n
aa=2
goto S
T:ba= *_i32(a,uint32(e))
*_i32(a,uint32(b)+12)=ba
goto U
v:Fn13802(m,i)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto f
w:bh=int32(*_u8(a,uint32(i)+17))
if bh&2==0{goto f
}
ae= *_i32(a,uint32(i)+8)
bi= *_i32(a,uint32(ae)+4)
af=ae
ag=bi
goto x
}
func Fn12454(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ad,j,ae,k,af,ag,e,b,o,ah,u,ai,aj,v,ak,al int32
var w,am,p,an,x,ao,y,z,ap,A,aq,B,g,ar,as,C int32
var at,D,E,au,F,G,h,av,H,q,aw,I,ax,J,ay,az int32
var K,aA,aB,l,aC,aD,aE,aF,c,L,aG,aH,aI,n,aJ,aK int32
var d,N,aL,O,aM,P,aN,aO,Q,R,aP,S,aQ,T,aR,aS int32
var U,V,i,aT,W,r,aU,X,aV,aW,aX,Y,aY,aZ,Z,a0 int32
var a1,a2,aa,s,a3,a4,t,a5,ab,a6,ac,a7,a8,a9,f int32
ad= *_i32(a,uint32(l1)+8)
j=l0+ad
ae= *_i32(a,uint32(l1)+4)
k=l0+ae
af=int32(*_u8(a,uint32(k)+8))
if af!=6{goto d
}
ag=int32(*_u8(a,uint32(j)+8))
if ag!=6{goto d
}
e= *_i32(a,uint32(j))
b= *_i32(a,uint32(k))
o= *_i32(a,uint32(b)+16)
if o==0{goto k
}
p= *_i32(a,uint32(e)+16)
if p==0{goto l
}
z= *_i32(a,uint32(b)+4)
ap= *_i32(a,uint32(e)+4)
A=z&ap&512
if z&64!=0{goto e
}
aq= *_i32(a,uint32(b))
if aq!=1{goto e
}
B=o+p
g=Fn11467(m,b,1,B,24)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(g)+16)=B
as= *_i32(a,uint32(g)+4)
C=as& -513
*_i32(a,uint32(g)+4)=C
*_i64(a,uint32(g)+8)=0
at= *_i32(a,uint32(e)+16)
D=at+1
if D!=0{goto m
}
n: *_i32(a,uint32(g)+4)=C|A
au= *_i32(a,uint32(l1)+12)
F=l0+au
*_i32(a,uint32(F)+8)=262
*_i32(a,uint32(F))=g
f=l1
b:return f+28
d: *_i32(a,uint32(l0))=l1
aB=int32(*_u8(a,uint32(k)+8))
if aB==6{goto o
}
aE=Fn13655(m,k)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c=aE
f:L=int32(*_u8(a,uint32(j)+8))
if L!=6{goto p
}
n= *_i32(a,uint32(j))
aJ=int32(*_u8(a,uint32(n)+4))
if aJ&64!=0{d=n
goto g
}
aK= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aK+1
d=n
g:N= *_i32(a,uint32(c)+16)
if N==0{goto q
}
R= *_i32(a,uint32(d)+16)
if R==0{goto r
}
V=N+R
i=Fn11462(m,(V+28)&-8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(i)+16)=V
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i))=1
W=i+20
r= *_i32(a,uint32(c)+16)
if r!=0{goto s
}
t:aU= *_i32(a,uint32(d)+16)
X=aU+1
if X!=0{goto u
}
v:aV= *_i32(a,uint32(d)+4)
aW= *_i32(a,uint32(c)+4)
aX= *_i32(a,uint32(l1)+12)
Y=l0+aX
*_i32(a,uint32(Y))=i
*_i32(a,uint32(Y)+8)=262
*_i32(a,uint32(i)+4)=aV&aW&512|22
aY=int32(*_u8(a,uint32(c)+4))
if aY&64!=0{goto h
}
aZ= *_i32(a,uint32(c))
Z=aZ-1
*_i32(a,uint32(c))=Z
if Z!=0{goto h
}
Fn11415(m,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
h:a1=int32(*_u8(a,uint32(d)+4))
if a1&64!=0{goto c
}
a2= *_i32(a,uint32(d))
aa=a2-1
*_i32(a,uint32(d))=aa
if aa!=0{goto c
}
s=d
i:Fn11415(m,s)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c:a4= *_i32(a,uint32(l1)+4)
t=l0+a4
a5=int32(*_u8(a,uint32(t)+9))
if a5==0{goto j
}
ab= *_i32(a,uint32(t))
a6= *_i32(a,uint32(ab))
ac=a6-1
*_i32(a,uint32(ab))=ac
if ac!=0{goto j
}
a7= *_i32(a,uint32(t))
Fn13802(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
j:a9= *_i32(a,uint32(l0))
f=a9
goto b
k:ah= *_i32(a,uint32(l1)+12)
u=l0+ah
*_i32(a,uint32(u))=e
ai=int32(*_u8(a,uint32(e)+4))
if ai&64!=0{goto w
}
aj= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aj+1
v=262
x: *_i32(a,uint32(u)+8)=v
ak=int32(*_u8(a,uint32(b)+4))
if ak&64!=0{f=l1
goto b
}
al= *_i32(a,uint32(b))
w=al-1
*_i32(a,uint32(b))=w
if w!=0{f=l1
goto b
}
Fn11415(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
f=l1
goto b
w:v=6
goto x
a:return 0
l:an= *_i32(a,uint32(l1)+12)
x=l0+an
*_i32(a,uint32(x))=b
ao= *_i32(a,uint32(b)+4)
if ao&64!=0{goto y
}
y=262
z: *_i32(a,uint32(x)+8)=y
f=l1
goto b
y:y=6
goto z
e:G=o+p
h=Fn11462(m,(G+28)&-8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(h)+16)=G
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h))=1
H=h+20
q= *_i32(a,uint32(b)+16)
if q!=0{goto A
}
B:aw= *_i32(a,uint32(e)+16)
I=aw+1
if I!=0{goto C
}
D: *_i32(a,uint32(h)+4)=A|22
ax= *_i32(a,uint32(l1)+12)
J=l0+ax
*_i32(a,uint32(J))=h
*_i32(a,uint32(J)+8)=262
ay=int32(*_u8(a,uint32(b)+4))
if ay&64!=0{f=l1
goto b
}
az= *_i32(a,uint32(b))
K=az-1
*_i32(a,uint32(b))=K
if K!=0{f=l1
goto b
}
Fn11415(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
f=l1
goto b
m:E=20
base.MemoryCopy(m,g+o+E,e+E,D)
goto n
A:base.MemoryCopy(m,H,b+20,q)
goto B
C:base.MemoryCopy(m,H+q,e+20,I)
goto D
o:l= *_i32(a,uint32(k))
aC=int32(*_u8(a,uint32(l)+4))
if aC&64!=0{c=l
goto f
}
aD= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aD+1
c=l
goto f
p:if L==0{goto E
}
F:aH=Fn13655(m,j)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d=aH
goto g
E:Fn12086(m,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto F
q:aL= *_i32(a,uint32(l1)+12)
O=l0+aL
*_i32(a,uint32(O))=d
aM= *_i32(a,uint32(d)+4)
if aM&64!=0{goto G
}
P=262
H: *_i32(a,uint32(O)+8)=P
aN=int32(*_u8(a,uint32(c)+4))
if aN&64!=0{goto c
}
aO= *_i32(a,uint32(c))
Q=aO-1
*_i32(a,uint32(c))=Q
if Q==0{s=c
goto i
}
goto c
G:P=6
goto H
r:aP= *_i32(a,uint32(l1)+12)
S=l0+aP
*_i32(a,uint32(S))=c
aQ= *_i32(a,uint32(c)+4)
if aQ&64!=0{goto I
}
T=262
J: *_i32(a,uint32(S)+8)=T
aR=int32(*_u8(a,uint32(d)+4))
if aR&64!=0{goto c
}
aS= *_i32(a,uint32(d))
U=aS-1
*_i32(a,uint32(d))=U
if U==0{s=d
goto i
}
goto c
I:T=6
goto J
s:base.MemoryCopy(m,W,c+20,r)
goto t
u:base.MemoryCopy(m,W+r,d+20,X)
goto v
}
func Fn12585(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aD,aE,aF,aG,v,aH,aI,aJ,aK,f,aL,aM,aN,j,aO,i int32
var Q,aP,k,aQ,aR,w,aS,x,aT,aU,b,R,S,aV,y,aW int32
var aX,T,l,U,V,z,W,X,Y,Z,aa,c,ab,g,ac,ad int32
var ae,aY,p,aZ,e,af,a0,a1,q,r,A,a2,ag,B,C,D int32
var ah,ai,aj,E,ak,F,a3,G,H,a4,al,I,am,s,t,an int32
var a5,a6,ao,J,ap,K,n,a7,a8,aq,ar,a9,ba,bb,bc,bd int32
var be,d,bf,bg,bh,o,as,bi,bj,h,at,au,av,bk,L,aw int32
var bl,u,bm,ax,bn,N,O,bo,ay,bp,bq,P,br,az,bs,aA int32
var bt,bu,bv,aB,bw int32
var bx,by,aC,bz,bA,bB int64
aD=m.G0
aE=m.G4
if aD-aE<65536{goto n
}
aF=m.G0
m.G0=aF-32
*_i32(a,uint32(l0))=l1
aG= *_i32(a,uint32(l1)+4)
v=l0+aG
aH=int32(*_u8(a,uint32(v)+8))
if aH!=8{goto o
}
f= *_i32(a,uint32(v))
aL= *_i32(a,uint32(f)+16)
aM= *_i32(a,uint32(l0)+40)
aN= *_i32(a,uint32(l1)+16)
j=aM+aN&-2
aO= *_i32(a,uint32(j))
if aL!=aO{goto a
}
i= *_i32(a,uint32(j)+4)
if 16<=i{aq=i
goto g
}
if 0<i{goto p
}
p= *_i32(a,uint32(f)+24)
if p==0{goto a
}
aZ= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(aZ))
if i!= -1{goto q
}
G=p
r:H= *_i32(a,uint32(G)+16)
a4= *_i32(a,uint32(G)+12)
aC= *_i64(a,uint32(e)+8)
al= *_i32(a,uint32(H+(a4|base.I32_wrap_i64(aC))<<2))
if al== -1{goto s
}
I=al+H
am= *_i32(a,uint32(I)+24)
if am==e{K=I
goto h
}
s=I
t=am
t:bz= *_i64(a,uint32(s)+16)
if bz!=aC{goto f
}
if t==0{goto f
}
an= *_i32(a,uint32(t)+16)
a5= *_i32(a,uint32(e)+16)
if an!=a5{goto f
}
a6=Fn37983(m,t+20,e+20,an)
a=m.M
if a6==0{K=s
goto h
}
f:ao= *_i32(a,uint32(s)+12)
if ao== -1{goto u
}
J=ao+H
ap= *_i32(a,uint32(J)+24)
if ap!=e{s=J
t=ap
goto t
}
K=J
h:n=K
i:if n==0{goto a
}
a7= *_i32(a,uint32(f)+24)
a8= *_i32(a,uint32(a7)+16)
*_i32(a,uint32(j)+4)=a8-n-2
h=n
c:at= *_i32(a,uint32(h)+8)
if at&65280==0{u=h
goto j
}
if at&255==10{goto v
}
L=h
w:aw= *_i32(a,uint32(L))
bl= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=bl+1
u=L
j:bB= *_i64(a,uint32(u))
bm= *_i32(a,uint32(l1)+12)
ax=l0+bm
bn= *_i32(a,uint32(u)+8)
*_i32(a,uint32(ax)+8)=bn
*_i64(a,uint32(ax))=bB
b:bq= *_i32(a,uint32(l1)+4)
P=l0+bq
br=int32(*_u8(a,uint32(P)+9))
if br==0{goto k
}
az= *_i32(a,uint32(P))
bs= *_i32(a,uint32(az))
aA=bs-1
*_i32(a,uint32(az))=aA
if aA!=0{goto k
}
bt= *_i32(a,uint32(P))
Fn13802(m,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto d
}
k:bv= *_i32(a,uint32(l0))
aB=bv+28
x:bw=m.G0
m.G0=bw+32
return aB
n:base.Wasm_trap_unreachable()
for{}
o:aI= *_i32(a,uint32(l1)+8)
Fn11496(m,v,aI)
a=m.M
aJ=m.ExcPending
if aJ==0{aK= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aK)+8)=1
goto b
}
d:return 0
y: *_i32(a,uint32(o))=as-1
N= *_i32(a,uint32(d))
O= *_i32(a,uint32(N)+8)
bo= *_i32(a,uint32(N)+12)
ay= *_i32(a,uint32(N)+16)
*_i32(a,uint32(d)+8)=ay
*_i32(a,uint32(d)+4)=bo
*_i32(a,uint32(d))=O
if ay&65280==0{goto b
}
bp= *_i32(a,uint32(O))
*_i32(a,uint32(O))=bp+1
goto b
a:ba= *_i32(a,uint32(l1)+8)
bb= *_i32(a,uint32(ba))
bc= *_i32(a,uint32(l1)+12)
bd= *_i32(a,uint32(f)+20)
be= *_i32(a,uint32(bd)+20)
d=m.T0[be].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,bb,0,j,l0+bc)
a=m.M
bf=m.ExcPending
if bf!=0{goto d
}
bg= *_i32(a,uint32(l1)+12)
if d!=l0+bg{h=d
goto c
}
bh=int32(*_u8(a,uint32(d)+8))
if bh!=10{goto b
}
o= *_i32(a,uint32(d))
as= *_i32(a,uint32(o))
if as!=1{goto y
}
bA= *_i64(a,uint32(o)+8)
bi= *_i32(a,uint32(o)+16)
*_i32(a,uint32(d)+8)=bi
*_i64(a,uint32(d))=bA
Fn11458(m,o)
a=m.M
bj=m.ExcPending
if bj!=0{goto d
}
goto b
g:ar=aq+f
a9= *_i32(a,uint32(ar)+8)
if a9!=0{h=ar
goto c
}
goto a
p:Q= *_i32(a,uint32(j)+8)
if i&2!=0{aY= *_i32(a,uint32(Q))
aq=aY
goto g
}
if i&8==0{goto a
}
aP= *_i32(a,uint32(Q)+36)
k= *_i32(a,uint32(aP))
aQ= *_i32(a,uint32(k)+44)
aR= *_i32(a,uint32(k)+60)
w=(aQ+aR)<<4+48
aS= *(*int32)(unsafe.Add(a,_consts[51]))
x= *(*int32)(unsafe.Add(a,_consts[52]))
if uint32(aS-x)<uint32(w){goto z
}
*(*int32)(unsafe.Add(a,_consts[52]))=w+x
b=x
R=2097928
A: *_i32(a,uint32(b)+32)=l0
S=0
*_i32(a,uint32(b)+28)=S
*_i32(a,uint32(b)+24)=R
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+4)=S
aV= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+8)=l0+aV
y= *_i32(a,uint32(k)+36)
if y&1!=0{goto B
}
T=y
C: *(*int32)(unsafe.Add(a,_consts[53]))=b
*_i32(a,uint32(b)+40)=T
l= *_i32(a,uint32(k)+60)
if l==0{goto l
}
U=b+48
V=l&7
if V==0{goto D
}
z=U
W=V
E: *_i32(a,uint32(z+8))=0
X=z+16
Y=W-1
if Y!=0{z=X
W=Y
goto E
}
Z=X
aa=l& -8
F:if uint32(l)<8{goto l
}
c=Z
ab=aa
G:g=0
*_i32(a,uint32(c+120))=g
*_i32(a,uint32(c+104))=g
*_i32(a,uint32(c+88))=g
*_i32(a,uint32(c+72))=g
*_i32(a,uint32(c+56))=g
*_i32(a,uint32(c+40))=g
*_i32(a,uint32(c+24))=g
ac=8
*_i32(a,uint32(c+ac))=g
ad=ab-ac
if ad!=0{c=c+128
ab=ad
goto G
}
l:ae= *_i32(a,uint32(k)+68)
*_i32(a,uint32(b))=ae
aB=ae|1
goto x
z:aT=Fn12045(m,w)
a=m.M
aU=m.ExcPending
if aU!=0{goto d
}
b=aT
R=2360072
goto A
B:aW= *(*int32)(unsafe.Add(a,_consts[54]))
aX= *_i32(a,uint32(aW+y))
T=aX
goto C
D:Z=U
aa=l
goto F
q:af= -2-i
a0= *_i32(a,uint32(p)+20)
if uint32(a0<<5)<=uint32(af){goto e
}
a1= *_i32(a,uint32(p)+16)
q=a1+af
r= *_i32(a,uint32(q)+24)
if r==e{h=q
goto c
}
if r==0{goto e
}
bx= *_i64(a,uint32(q)+16)
by= *_i64(a,uint32(e)+8)
if bx!=by{goto e
}
A= *_i32(a,uint32(r)+16)
a2= *_i32(a,uint32(e)+16)
if A!=a2{goto e
}
ag=20
B=0
if A==B{F=B
goto m
}
C=r+ag
D=e+ag
ah=A
H:ai=int32(*_u8(a,uint32(C)))
aj=int32(*_u8(a,uint32(D)))
if ai==aj{goto I
}
F=ai-aj
m:if F==0{h=q
goto c
}
e: *_i32(a,uint32(j)+4)= -1
a3= *_i32(a,uint32(f)+24)
G=a3
goto r
I:E=1
ak=ah-E
if ak!=0{C=C+E
D=D+E
ah=ak
goto H
}
F=B
goto m
s:n=0
goto i
u:n=0
goto i
v:au= *_i32(a,uint32(h))
av=au+8
bk=int32(*_u8(a,uint32(au)+17))
if bk==0{u=av
goto j
}
L=av
goto w
}
func Fn12588(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aG,aH,aI,f,aJ,aK,aL,j,aM,h,R,aN,k,aO,aP,w int32
var aQ,x,aR,aS,c,S,T,aT,y,aU,aV,U,l,V,W,z int32
var X,Y,Z,aa,ab,d,ac,g,ad,ae,af,aW,p,aX,e,ag int32
var aY,aZ,q,r,A,a0,ah,B,C,D,ai,aj,ak,E,al,F int32
var a1,G,H,a2,am,I,an,s,t,ao,a3,a4,ap,J,aq,K int32
var n,a5,a6,ar,as,a7,i,at,au,av,a8,L,aw,a9,u,ba int32
var ax,bb,bc,bd,be,bf,bg,b,bh,bi,ay,az,aA,bj,N,aB int32
var bk,v,bl,aC,bm,bn,o,aD,bo,bp,O,P,bq,aE,br,bs int32
var Q,bt int32
var bu,bv,aF,bw,bx,by,bz int64
aG=m.G0
aH=m.G4
if aG-aH<65536{goto o
}
aI=m.G0
m.G0=aI-32
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l0)+16)
aJ= *_i32(a,uint32(f)+16)
aK= *_i32(a,uint32(l0)+40)
aL= *_i32(a,uint32(l1)+16)
j=aK+aL&-2
aM= *_i32(a,uint32(j))
if aJ!=aM{goto a
}
h= *_i32(a,uint32(j)+4)
if 16<=h{ar=h
goto f
}
if 0<h{goto p
}
p= *_i32(a,uint32(f)+24)
if p==0{goto a
}
aX= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(aX))
if h!= -1{goto q
}
G=p
r:H= *_i32(a,uint32(G)+16)
a2= *_i32(a,uint32(G)+12)
aF= *_i64(a,uint32(e)+8)
am= *_i32(a,uint32(H+(a2|base.I32_wrap_i64(aF))<<2))
if am== -1{goto s
}
I=am+H
an= *_i32(a,uint32(I)+24)
if an==e{K=I
goto g
}
s=I
t=an
t:bw= *_i64(a,uint32(s)+16)
if bw!=aF{goto d
}
if t==0{goto d
}
ao= *_i32(a,uint32(t)+16)
a3= *_i32(a,uint32(e)+16)
if ao!=a3{goto d
}
a4=Fn37983(m,t+20,e+20,ao)
a=m.M
if a4==0{K=s
goto g
}
d:ap= *_i32(a,uint32(s)+12)
if ap== -1{goto u
}
J=ap+H
aq= *_i32(a,uint32(J)+24)
if aq!=e{s=J
t=aq
goto t
}
K=J
g:n=K
h:if n==0{goto a
}
a5= *_i32(a,uint32(f)+24)
a6= *_i32(a,uint32(a5)+16)
*_i32(a,uint32(j)+4)=a6-n-2
i=n
e:at= *_i32(a,uint32(i)+8)
if at&65280==0{u=i
goto i
}
if at&255==10{goto v
}
L=i
w:aw= *_i32(a,uint32(L))
a9= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=a9+1
u=L
i:bx= *_i64(a,uint32(u))
ba= *_i32(a,uint32(l1)+12)
ax=l0+ba
bb= *_i32(a,uint32(u)+8)
*_i32(a,uint32(ax)+8)=bb
*_i64(a,uint32(ax))=bx
Q=l1+28
j:bt=m.G0
m.G0=bt+32
return Q
o:base.Wasm_trap_unreachable()
for{}
a:bc= *_i32(a,uint32(l1)+8)
bd= *_i32(a,uint32(bc))
be= *_i32(a,uint32(l1)+12)
bf= *_i32(a,uint32(f)+20)
bg= *_i32(a,uint32(bf)+20)
b=m.T0[bg].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,bd,0,j,l0+be)
a=m.M
bh=m.ExcPending
if bh!=0{goto k
}
bi= *_i32(a,uint32(l1)+12)
if b!=l0+bi{goto x
}
bn=int32(*_u8(a,uint32(b)+8))
if bn!=10{goto b
}
o= *_i32(a,uint32(b))
aD= *_i32(a,uint32(o))
if aD==1{goto y
}
*_i32(a,uint32(o))=aD-1
O= *_i32(a,uint32(b))
P= *_i32(a,uint32(O)+8)
bq= *_i32(a,uint32(O)+12)
aE= *_i32(a,uint32(O)+16)
*_i32(a,uint32(b)+8)=aE
*_i32(a,uint32(b)+4)=bq
*_i32(a,uint32(b))=P
if aE&65280==0{goto b
}
br= *_i32(a,uint32(P))
*_i32(a,uint32(P))=br+1
b:bs= *_i32(a,uint32(l0))
Q=bs+28
goto j
f:as=ar+f
a7= *_i32(a,uint32(as)+8)
if a7==0{goto a
}
i=as
goto e
p:R= *_i32(a,uint32(j)+8)
if h&2!=0{aW= *_i32(a,uint32(R))
ar=aW
goto f
}
if h&8==0{goto a
}
aN= *_i32(a,uint32(R)+36)
k= *_i32(a,uint32(aN))
aO= *_i32(a,uint32(k)+44)
aP= *_i32(a,uint32(k)+60)
w=(aO+aP)<<4+48
aQ= *(*int32)(unsafe.Add(a,_consts[51]))
x= *(*int32)(unsafe.Add(a,_consts[52]))
if uint32(aQ-x)<uint32(w){goto z
}
*(*int32)(unsafe.Add(a,_consts[52]))=w+x
c=x
S=776
A: *_i32(a,uint32(c)+32)=l0
T=0
*_i32(a,uint32(c)+28)=T
*_i32(a,uint32(c)+24)=S
*_i32(a,uint32(c)+16)=f
*_i32(a,uint32(c)+12)=k
*_i32(a,uint32(c)+4)=T
aT= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=l0+aT
y= *_i32(a,uint32(k)+36)
if y&1!=0{goto B
}
U=y
C: *(*int32)(unsafe.Add(a,_consts[53]))=c
*_i32(a,uint32(c)+40)=U
l= *_i32(a,uint32(k)+60)
if l==0{goto l
}
V=c+48
W=l&7
if W==0{goto D
}
z=V
X=W
E: *_i32(a,uint32(z+8))=0
Y=z+16
Z=X-1
if Z!=0{z=Y
X=Z
goto E
}
aa=Y
ab=l& -8
F:if uint32(l)<8{goto l
}
d=aa
ac=ab
G:g=0
*_i32(a,uint32(d+120))=g
*_i32(a,uint32(d+104))=g
*_i32(a,uint32(d+88))=g
*_i32(a,uint32(d+72))=g
*_i32(a,uint32(d+56))=g
*_i32(a,uint32(d+40))=g
*_i32(a,uint32(d+24))=g
ad=8
*_i32(a,uint32(d+ad))=g
ae=ac-ad
if ae!=0{d=d+128
ac=ae
goto G
}
l:af= *_i32(a,uint32(k)+68)
*_i32(a,uint32(c))=af
Q=af|1
goto j
z:aR=Fn12045(m,w)
a=m.M
aS=m.ExcPending
if aS==0{c=aR
S=262920
goto A
}
k:return 0
B:aU= *(*int32)(unsafe.Add(a,_consts[54]))
aV= *_i32(a,uint32(aU+y))
U=aV
goto C
D:aa=V
ab=l
goto F
q:ag= -2-h
aY= *_i32(a,uint32(p)+20)
if uint32(aY<<5)<=uint32(ag){goto c
}
aZ= *_i32(a,uint32(p)+16)
q=aZ+ag
r= *_i32(a,uint32(q)+24)
if r==e{i=q
goto e
}
if r==0{goto c
}
bu= *_i64(a,uint32(q)+16)
bv= *_i64(a,uint32(e)+8)
if bu!=bv{goto c
}
A= *_i32(a,uint32(r)+16)
a0= *_i32(a,uint32(e)+16)
if A!=a0{goto c
}
ah=20
B=0
if A==B{F=B
goto m
}
C=r+ah
D=e+ah
ai=A
H:aj=int32(*_u8(a,uint32(C)))
ak=int32(*_u8(a,uint32(D)))
if aj==ak{goto I
}
F=aj-ak
m:if F==0{i=q
goto e
}
c: *_i32(a,uint32(j)+4)= -1
a1= *_i32(a,uint32(f)+24)
G=a1
goto r
I:E=1
al=ai-E
if al!=0{C=C+E
D=D+E
ai=al
goto H
}
F=B
goto m
s:n=0
goto h
u:n=0
goto h
v:au= *_i32(a,uint32(i))
av=au+8
a8=int32(*_u8(a,uint32(au)+17))
if a8==0{u=av
goto i
}
L=av
goto w
x:ay= *_i32(a,uint32(b)+8)
if ay&65280==0{v=b
goto n
}
if ay&255==10{goto J
}
N=b
K:aB= *_i32(a,uint32(N))
bk= *_i32(a,uint32(aB))
*_i32(a,uint32(aB))=bk+1
v=N
n:by= *_i64(a,uint32(v))
bl= *_i32(a,uint32(l1)+12)
aC=l0+bl
bm= *_i32(a,uint32(v)+8)
*_i32(a,uint32(aC)+8)=bm
*_i64(a,uint32(aC))=by
goto b
J:az= *_i32(a,uint32(b))
aA=az+8
bj=int32(*_u8(a,uint32(az)+17))
if bj==0{v=aA
goto n
}
N=aA
goto K
y:bz= *_i64(a,uint32(o)+8)
bo= *_i32(a,uint32(o)+16)
*_i32(a,uint32(b)+8)=bo
*_i64(a,uint32(b))=bz
Fn11458(m,o)
a=m.M
bp=m.ExcPending
if bp!=0{goto k
}
goto b
goto b
}
func Fn12826(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var X,Y,Z,l,t,u,v,aa,ab,b,o,w,ac,e,x,y int32
var p,ad,ae,af,ag,ah,ai,aj,ak,al,z,am,f,an,ao,A int32
var i,B,ap,C,aq,h,ar,D,as,at,au,av,q,aw,ax,ay int32
var E,az,g,aA,aB,F,j,G,aC,H,aD,r,k,I,aE,aF int32
var aG,J,aH,aI,aJ,aK,n,aL,aM,K,aN,aO,aP,aQ,aR,aS int32
var aT,L,N,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,O,P int32
var a5,Q,R,a6,S,T,a7,a8,a9,U,c,ba,bb,bc,bd,be int32
var bf,bg,V,W,bh,s,bi,bj,d int32
var bk,bl,bm,bn int64
_,_,_,_=ag,aS,a3,bf
X=m.G0
Y=m.G4
if X-Y<65536{goto h
}
Z=m.G0
l=Z-16
m.G0=l
*_i32(a,uint32(l0))=l1
t= *_i32(a,uint32(l1)+4)
u=l0+t
v=int32(*_u8(a,uint32(u)+8))
if v==0{goto i
}
b=u
o=v
j:if o&255==10{goto k
}
e=b
x=o
l:y=x&255
if y!=7{goto m
}
if b!=e{goto n
}
f=Fn11437(m)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
*_i64(a,uint32(f))=111669149697
*_i32(a,uint32(f)+24)=0
ao= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
bk= *_i64(a,uint32(b))
*_i32(a,uint32(b))=f
*_i32(a,uint32(f)+16)=ao
*_i64(a,uint32(f)+8)=bk
A=f
i=f+8
B=2
o: *_i32(a,uint32(A))=B
bl= *_i64(a,uint32(b))
ap= *_i32(a,uint32(l1)+12)
C=l0+ap
aq= *_i32(a,uint32(b)+8)
*_i32(a,uint32(C)+8)=aq
*_i64(a,uint32(C))=bl
h= *_i32(a,uint32(i))
ar= *_i32(a,uint32(h))
if uint32(ar)<2{goto p
}
D=Fn13279(m,h)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=D
at=int32(*_u8(a,uint32(h)+4))
if at&64!=0{q=D
goto e
}
au= *_i32(a,uint32(h))
*_i32(a,uint32(h))=au-1
av= *_i32(a,uint32(i))
q=av
e:aw=Fn13275(m,q,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
ay= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ay)+12)=aw
d=l1+28
c:m.G0=l+16
return d
h:base.Wasm_trap_unreachable()
for{}
i:Fn12090(m,t,l0)
a=m.M
aa=m.ExcPending
if aa==0{ab=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
b=28089048
o=ab
goto j
}
b:return 0
d:bi=Fn12112(m,l0,s)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
d=bi
goto c
q:Q=int32(*_u8(a,uint32(e)+8))
if Q==10{goto r
}
S=e
T=Q
s:switch T&255-2{case 0:goto t
case 1:goto u
case 2:goto v
case 3:goto w
case 4:goto x
case 5:goto y
case 6:goto z
case 7:goto A
case 8,9,13,15:goto B
case 10:goto C
case 11:goto D
case 12:goto E
case 14:goto F
case 16:goto G
case 17:goto H
default:U=8793884
}
I:c=U
a: *_i32(a,uint32(l))=c
Fn13870(m,2,8753679,l)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
bb= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bb)+8)=0
bc= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bc)+12)= -1
bd= *(*int32)(unsafe.Add(a,_consts[28]))
if bd!=0{goto J
}
bf=27830836
bg= *(*int32)(unsafe.Add(a,_consts[56]))
V=bg-1
*(*int32)(unsafe.Add(a,_consts[56]))=V
W= *_i32(a,uint32(l1)+8)
if V==0{goto K
}
L:bh=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if bh!=1{d=W
goto c
}
s=W
goto d
M:aZ=Fn12562(m,e,1,l1,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
a1= *(*int32)(unsafe.Add(a,_consts[28]))
if a1!=0{goto N
}
if aZ!=0{goto O
}
d=l1+28
goto c
f:if b!=e{goto P
}
g=Fn11437(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
*_i64(a,uint32(g))=111669149697
*_i32(a,uint32(g)+24)=0
aB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
bm= *_i64(a,uint32(b))
*_i32(a,uint32(b))=g
*_i32(a,uint32(g)+16)=aB
*_i64(a,uint32(g)+8)=bm
F=g
j=g+8
G=2
Q: *_i32(a,uint32(F))=G
bn= *_i64(a,uint32(b))
aC= *_i32(a,uint32(l1)+12)
H=l0+aC
aD= *_i32(a,uint32(b)+8)
*_i32(a,uint32(H)+8)=aD
*_i64(a,uint32(H))=bn
r= *_i32(a,uint32(j))
k= *_i32(a,uint32(r)+24)
if k==0{n=r
goto g
}
I= *_i32(a,uint32(k))
if uint32(I)<2{n=r
goto g
}
aE=int32(*_u8(a,uint32(k)+4))
if aE&64!=0{goto R
}
*_i32(a,uint32(k))=I-1
aF= *_i32(a,uint32(j))
aG= *_i32(a,uint32(aF)+24)
J=aG
S:aH=Fn13279(m,J)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
aJ= *_i32(a,uint32(j))
*_i32(a,uint32(aJ)+24)=aH
aK= *_i32(a,uint32(j))
n=aK
g:aL= *_i32(a,uint32(n)+20)
aM= *_i32(a,uint32(aL)+56)
K=m.T0[aM].(func(*base.Module,int32)int32)(m,n)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
aO= *_i32(a,uint32(K)+24)
if aO==0{goto T
}
aV=Fn13275(m,K,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
aX= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aX)+12)=aV
aY= *_i32(a,uint32(l0))
d=aY+28
goto c
k:w= *_i32(a,uint32(b))
ac=int32(*_u8(a,uint32(w)+16))
e=w+8
x=ac
goto l
m:if y!=8{goto q
}
p= *_i32(a,uint32(e))
ad= *_i32(a,uint32(p)+16)
ae= *_i32(a,uint32(ad)+296)
if ae!=0{goto M
}
af= *_i32(a,uint32(p)+12)
if uint32(af)<1073741824{goto f
}
ag=Fn13494(m,p)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
ai= *(*int32)(unsafe.Add(a,_consts[28]))
if ai==0{goto f
}
aj=int32(*_u8(a,uint32(l1)+27))
if aj&6!=0{goto U
}
V:al= *_i32(a,uint32(l0))
d=al
goto c
U:ak= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ak)+8)=0
goto V
n:z= *_i32(a,uint32(b))
am= *_i32(a,uint32(z))
A=z
i=e
B=am+1
goto o
p:q=h
goto e
P:E= *_i32(a,uint32(b))
az= *_i32(a,uint32(E))
F=E
j=e
G=az+1
goto Q
R:J=k
goto S
T:aP= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aP)+12)= -1
aQ= *(*int32)(unsafe.Add(a,_consts[28]))
if aQ!=0{goto W
}
aS=27830836
aT= *(*int32)(unsafe.Add(a,_consts[56]))
L=aT-1
*(*int32)(unsafe.Add(a,_consts[56]))=L
N= *_i32(a,uint32(l1)+8)
if L==0{goto X
}
Y:aU=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if aU==1{s=N
goto d
}
d=N
goto c
W:aR= *_i32(a,uint32(l0))
d=aR
goto c
X: *(*int32)(unsafe.Add(a,_consts[56]))=65536
m.Gophper.Yield(m)
a=m.M
goto Y
N:a2= *_i32(a,uint32(l0))
d=a2
goto c
O:a3=27830836
a4= *(*int32)(unsafe.Add(a,_consts[56]))
O=a4-1
*(*int32)(unsafe.Add(a,_consts[56]))=O
P= *_i32(a,uint32(l1)+8)
if O==0{goto Z
}
aa:a5=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if a5==1{s=P
goto d
}
d=P
goto c
Z: *(*int32)(unsafe.Add(a,_consts[56]))=65536
m.Gophper.Yield(m)
a=m.M
goto aa
G:U=8787396
goto I
u:c=8879606
goto a
t:c=8905609
goto a
B:base.Wasm_trap_unreachable()
for{}
H:c=8524527
goto a
F:c=9023364
goto a
E:c=9017202
goto a
y:c=8423666
goto a
D:c=8952703
goto a
C:c=8952984
goto a
A:c=8987399
goto a
x:c=8850815
goto a
w:c=8524692
goto a
v:c=8482294
goto a
z:a7= *_i32(a,uint32(S))
a8= *_i32(a,uint32(a7)+16)
a9= *_i32(a,uint32(a8)+4)
c=a9+20
goto a
r:R= *_i32(a,uint32(e))
a6=int32(*_u8(a,uint32(R)+16))
S=R+8
T=a6
goto s
J:be= *_i32(a,uint32(l0))
d=be
goto c
K: *(*int32)(unsafe.Add(a,_consts[56]))=65536
m.Gophper.Yield(m)
a=m.M
goto L
}
func Fn13538(m*base.Module,l0 int32)int32{a:=m.M
var i,w,d,x,j,y,z,A,k,l,g,n,B,f,o,C int32
var p,D,E,q,b,r,c,s,F,e,G,H,I,J,K,L int32
var t,N,O,P,Q,R,h,u,S int32
var T,U,v int64
i=0
w= *_i32(a,uint32(l0)+24)
if w!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(d)+24)
j=Fn13257(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(l0)+24)=j
z= *_i32(a,uint32(d)+24)
if z==0{goto a
}
Fn13265(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
k= *_i32(a,uint32(d)+24)
if k<=0{goto a
}
l=k
g=i
n=i
c:B= *_i32(a,uint32(d)+224)
f= *_i32(a,uint32(B+g))
if f!=0{goto d
}
h=l
e:u=n+1
if u<h{l=h
g=g+4
n=u
goto c
}
a:S= *_i32(a,uint32(l0)+24)
return S
b:return 0
d:o= *_i32(a,uint32(f))
C=int32(*_u8(a,uint32(l0+o)+8))
if C==0{goto f
}
q=o
g:b= *_i32(a,uint32(l0)+24)
r= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=r+1
c= *_i32(a,uint32(f)+8)
s=r<<5
F= *_i32(a,uint32(b)+16)
e=s+F
*_i32(a,uint32(e)+8)=12
*_i32(a,uint32(e))=l0+q
G=int32(*_u8(a,uint32(c)+4))
if G&64!=0{goto h
}
H= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=H& -17
I=int32(*_u8(a,uint32(c)+4))
if I&64==0{goto i
}
j:T= *_i64(a,uint32(c)+8)
if T==0{K= *_i32(a,uint32(c)+16)
U=Fn13773(m,c+20,K)
a=m.M
*_i64(a,uint32(c)+8)=U
}
h: *_i32(a,uint32(e)+24)=c
v= *_i64(a,uint32(c)+8)
*_i64(a,uint32(e)+16)=v
L= *_i32(a,uint32(b)+12)
t=(L|base.I32_wrap_i64(v))<<2
N= *_i32(a,uint32(b)+16)
O= *_i32(a,uint32(t+N))
*_i32(a,uint32(e)+12)=O
P= *_i32(a,uint32(b)+16)
*_i32(a,uint32(P+t))=s
Q= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=Q+1
R= *_i32(a,uint32(d)+24)
h=R
goto e
f:p= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(p)+8)
*_i32(a,uint32(p)+8)=D|32
E= *_i32(a,uint32(f))
q=E
goto g
i:J= *_i32(a,uint32(c))
*_i32(a,uint32(c))=J+1
goto j
}
func Fn13661(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var at,au,av,f,aw,ax,E,ay,F,r,b,az,aA,c,G,H int32
var aB,d,y,I,J,K,aC,L,aD,aE,N,aF,aG,aH,aI,O int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,P,aU,aV,aW,Q int32
var aX,R,z,A,e,j int32
var k,S,l,g,T,U,s,V,W,X,Y,Z,B,t,aa,aY int64
var aZ,n,ab,o,h,ac,ad,u,ae,af,ag,ah,ai,C,v,aj int64
var a0,a1,a2,a3,a4,a5,p,ak,q,i,al,am,w,an,ao,ap int64
var aq,ar,x,D,as int64
var a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh float64
_,_,_=ay,aC,aX
at=m.G0
au=m.G4
if at-au<65536{goto i
}
av=m.G0
f=av-16
m.G0=f
aw=int32(*_u8(a,uint32(l2)+8))
ax=int32(*_u8(a,uint32(l1)+8))
E=aw|ax<<4&240
if E!=68{goto j
}
k= *_i64(a,uint32(l1))
S=63
l= *_i64(a,uint32(l2))
g=32
T=int64(uint64(l)>>(uint(g)%64))
U=int64(uint64(k)>>(uint(g)%64))
s=4294967295
V=l&s
W=k&s
X=V*W
Y=int64(uint64(X)>>(uint(g)%64))+V*U
Z=W*T+Y&s
*_i64(a,uint32(f)+8)=k*(l>>(uint(S)%64))+k>>(uint(S)%64)*l+T*U+int64(uint64(Y)>>(uint(g)%64))+int64(uint64(Z)>>(uint(g)%64))
*_i64(a,uint32(f))=X&s|Z<<(uint(g)%64)
B= *_i64(a,uint32(f)+8)
t= *_i64(a,uint32(f))
ay=base.B2i32(B!=t>>63)
if B!=t>>63{goto k
}
F=4
l: *_i32(a,uint32(l0)+8)=F
if B!=t>>63{goto m
}
aa=t
n: *_i64(a,uint32(l0))=aa
j=0
c:m.G0=f+16
return j
i:base.Wasm_trap_unreachable()
for{}
o:r=m.G0
b=r+ -64
m.G0=b
az=int32(*_u8(a,uint32(l1)+8))
if az==10{goto p
}
c=l1
q:G=int32(*_u8(a,uint32(l2)+8))
if G==10{goto r
}
d=l2
y=G
s:I=int32(*_u8(a,uint32(c)+8))
J=(I<<4|y)&255
if J!=68{goto t
}
K=r+ -48
n= *_i64(a,uint32(c))
ab=63
o= *_i64(a,uint32(d))
h=32
ac=int64(uint64(o)>>(uint(h)%64))
ad=int64(uint64(n)>>(uint(h)%64))
u=4294967295
ae=o&u
af=n&u
ag=ae*af
ah=int64(uint64(ag)>>(uint(h)%64))+ae*ad
ai=af*ac+ah&u
*_i64(a,uint32(K)+8)=n*(o>>(uint(ab)%64))+n>>(uint(ab)%64)*o+ac*ad+int64(uint64(ah)>>(uint(h)%64))+int64(uint64(ai)>>(uint(h)%64))
*_i64(a,uint32(K))=ag&u|ai<<(uint(h)%64)
C= *_i64(a,uint32(b)+24)
v= *_i64(a,uint32(b)+16)
aC=base.B2i32(C!=v>>63)
if C!=v>>63{goto u
}
L=4
v: *_i32(a,uint32(l0)+8)=L
if C!=v>>63{goto w
}
aj=v
x: *_i64(a,uint32(l0))=aj
e=0
a:m.G0=b- -64
j=e
goto c
y:a9= *_f64(a,uint32(l1))
aZ= *_i64(a,uint32(l2))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_mul(a9,base.F64_convert_i64_s(aZ))
j=0
goto c
z:a8= *_f64(a,uint32(l2))
aY= *_i64(a,uint32(l1))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_mul(a8,base.F64_convert_i64_s(aY))
j=0
goto c
A:a6= *_f64(a,uint32(l2))
a7= *_f64(a,uint32(l1))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_mul(a7,a6)
j=0
goto c
j:switch E-69{case 0:goto z
default:goto o
case 15:goto y
case 16:goto A
}
k:F=5
goto l
m:aa=base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i64_s(k),base.F64_convert_i64_s(l)))
goto n
p:aA= *_i32(a,uint32(l1))
c=aA+8
goto q
r:H= *_i32(a,uint32(l2))
aB=int32(*_u8(a,uint32(H)+16))
d=H+8
y=aB
goto s
B:if I!=8{goto g
}
aD= *_i32(a,uint32(c))
aE= *_i32(a,uint32(aD)+20)
N= *_i32(a,uint32(aE)+92)
if N==0{goto g
}
aF=m.T0[N].(func(*base.Module,int32,int32,int32,int32)int32)(m,3,l0,c,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if aF!=0{goto d
}
e=0
goto a
C:bd= *_f64(a,uint32(c))
a1= *_i64(a,uint32(d))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_mul(bd,base.F64_convert_i64_s(a1))
e=0
goto a
D:bc= *_f64(a,uint32(d))
a0= *_i64(a,uint32(c))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_mul(bc,base.F64_convert_i64_s(a0))
e=0
goto a
E:ba= *_f64(a,uint32(d))
bb= *_f64(a,uint32(c))
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_mul(bb,ba)
e=0
goto a
t:switch J-69{case 0:goto D
default:goto B
case 15:goto C
case 16:goto E
}
u:L=5
goto v
w:aj=base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i64_s(n),base.F64_convert_i64_s(o)))
goto x
d:aL=int32(*_u8(a,uint32(c)+8))
if aL&254==4{goto F
}
aN=Fn13658(m,c,r+-16)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if aN== -1{goto G
}
H:aP=int32(*_u8(a,uint32(d)+8))
if aP&254==4{goto I
}
aR=Fn13658(m,d,r+-32)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
if aR!= -1{goto h
}
G:Fn13659(m,9511338,c,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
P= -1
if l0!=c{z=0
A=P
goto e
}
e=P
goto a
g:if y&255!=8{goto d
}
aH= *_i32(a,uint32(d))
aI= *_i32(a,uint32(aH)+20)
O= *_i32(a,uint32(aI)+92)
if O==0{goto d
}
aJ=m.T0[O].(func(*base.Module,int32,int32,int32,int32)int32)(m,3,l0,c,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if aJ!=0{goto d
}
e=0
goto a
b:return 0
e: *_i32(a,uint32(l0)+8)=z
e=A
goto a
h:if l0==c{goto J
}
K:aV=int32(*_u8(a,uint32(b)+40))
aW=int32(*_u8(a,uint32(b)+56))
Q=aV|aW<<4&240
if Q!=68{goto L
}
p= *_i64(a,uint32(b)+48)
ak=63
q= *_i64(a,uint32(b)+32)
i=32
al=int64(uint64(q)>>(uint(i)%64))
am=int64(uint64(p)>>(uint(i)%64))
w=4294967295
an=q&w
ao=p&w
ap=an*ao
aq=int64(uint64(ap)>>(uint(i)%64))+an*am
ar=ao*al+aq&w
*_i64(a,uint32(b)+8)=p*(q>>(uint(ak)%64))+p>>(uint(ak)%64)*q+al*am+int64(uint64(aq)>>(uint(i)%64))+int64(uint64(ar)>>(uint(i)%64))
*_i64(a,uint32(b))=ap&w|ar<<(uint(i)%64)
x= *_i64(a,uint32(b))
D= *_i64(a,uint32(b)+8)
aX=base.B2i32(D!=x>>63)
if D!=x>>63{goto M
}
as=x
N: *_i64(a,uint32(l0))=as
if D!=x>>63{goto O
}
R=4
P:z=R
A=0
goto e
F:a2= *_i64(a,uint32(c))
aM= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+56)=aM
*_i64(a,uint32(b)+48)=a2
goto H
I:a3= *_i64(a,uint32(d))
aQ= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+40)=aQ
*_i64(a,uint32(b)+32)=a3
goto h
J:Fn13803(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
goto K
f:z=5
A=0
goto e
L:switch Q-70{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13:goto Q
case 14:goto R
case 15:goto S
default:}
bg= *_f64(a,uint32(b)+32)
a4= *_i64(a,uint32(b)+48)
*_f64(a,uint32(l0))=base.F64_mul(bg,base.F64_convert_i64_s(a4))
goto f
Q:base.Wasm_trap_unreachable()
for{}
R:bh= *_f64(a,uint32(b)+48)
a5= *_i64(a,uint32(b)+32)
*_f64(a,uint32(l0))=base.F64_mul(bh,base.F64_convert_i64_s(a5))
goto f
S:be= *_f64(a,uint32(b)+48)
bf= *_f64(a,uint32(b)+32)
*_f64(a,uint32(l0))=base.F64_mul(be,bf)
goto f
M:as=base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i64_s(p),base.F64_convert_i64_s(q)))
goto N
O:R=5
goto P
}
func Fn14154(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aJ,b,aK,aL,n,d,B,C,aM,aN,o,p,D,E,F,G int32
var H,e,I,aO,q,J,K,aP,L,aQ,c,aR,aS,N,aT,aU int32
var aV,r,aW,O,s,t,P,Q,R,S,g,aX,aY,T,u,U int32
var aZ,a0,v,w,a1,V,W,X,Y,Z,aa,ab,a2,a3,ac,ad int32
var ae,a4,af,ag,ah,ai,aj,ak,a5,a6,al,am,a7,a8,an,ao int32
var f,a9,x,ap,h,y,aq,ar,ba,as,bb,bc,bd,be,at,i int32
var z,au,av,bf,aw,bg,bh,bi,bj,ax,j,k,A,ay,az,bk int32
var aA,aB,bl,bm,bn,aC,l,bo,bp,bq,br,bs int32
var aD,aE,bt,aF,aG,aH,bu,aI,bv,bw,bx,by,bz,bA,bB,bC int64
var bD,bE,bF int64
aJ=m.G0
b=aJ-96
m.G0=b
aK= *_i32(a,uint32(l3))
if aK!=0{goto o
}
Fn14189(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn14151(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:m.G0=b+96
return
e:at= *_i32(a,uint32(b))
if at==0{goto p
}
if uint64(base.I64_extend_i32_s(at)-76695842)<=18446744073632855772{goto b
}
aw=Fn31619(m,b,f,b- -64)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if aw==0{goto f
}
if aw!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:Fn14149(m,9722699)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:aL= *_i32(a,uint32(l3)+8)
n= *_i32(a,uint32(l2)+8)
d= *_i32(a,uint32(l2))
B= *_i32(a,uint32(l3))
if B<d{goto r
}
if d<B{goto s
}
if 0<d{goto t
}
u:e=0
d:if e== -1{goto v
}
L=base.B2i32(aL!=n)
aQ= *_i32(a,uint32(l3))
if aQ==1{goto w
}
ac= *_i32(a,uint32(l3))
if ac==0{goto x
}
ad=ac-1
ae=ad*28
a4= *_i32(a,uint32(l3)+12)
af= *_i32(a,uint32(a4+ad<<2))
if af!=0{goto y
}
ag=ae
z:ah=ag
A:ai=base.I32_rem_s(ah,int32(28))
aj= *_i32(a,uint32(l2))
if 76695841<=aj{goto b
}
ak=Fn31610(m,b+80,aj+2)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if ak!=0{goto B
}
al= *_i32(a,uint32(l3))
if 76695843<=al{goto b
}
am=Fn31610(m,b- -64,al)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if am!=0{goto C
}
an=28
ao=an-ai
if uint32(ao)<uint32(an){goto D
}
f=0-ai
E:Fn14153(m,b+48,b+32)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
bu= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+24)=bu
aI= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+16)=aI
x=0
*_i32(a,uint32(b)+24)=x
bv= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(b)+8)=bv
bw= *_i64(a,uint32(l3))
*_i64(a,uint32(b))=bw
*_i32(a,uint32(b)+8)=x
ap=base.I32_wrap_i64(aI)
if ap==x{goto F
}
if uint64(base.I64_extend_i32_s(ap)-76695842)<=18446744073632855772{goto b
}
as=Fn31619(m,b+16,f,b+80)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if as==0{goto e
}
if as!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:e=1
goto d
s:e= -1
goto d
t:C=d<<2-4
aM= *_i32(a,uint32(l2)+12)
aN= *_i32(a,uint32(l3)+12)
o=C+aM
p=aN+C
D=d
G:E= *_i32(a,uint32(o))
F= *_i32(a,uint32(p))
if uint32(F)<uint32(E){goto H
}
if uint32(E)<uint32(F){goto I
}
G=4
H=D-1
if H!=0{o=o-G
p=p-G
D=H
goto G
}
goto u
H:e=1
goto d
I:e= -1
goto d
v:if l1==0{goto g
}
I=Fn31601(m,l2,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if I==0{goto g
}
if I== -2{goto q
}
goto b
g:if l0==0{goto c
}
q=0
*_i32(a,uint32(l0))=q
*_i32(a,uint32(l0)+8)=q
J= *_i32(a,uint32(l0)+4)
if J<=q{goto h
}
K=J<<2
if K==0{goto h
}
aP= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,aP,int32(0),K)
h:goto c
a:return
w:c= *_i32(a,uint32(l2))
aR= *_i32(a,uint32(l3)+12)
aD=int64(*_u32(a,uint32(aR)))
if l0!=0{goto J
}
r=0
K:if 0<c{goto L
}
g=0
M:if l0!=0{goto N
}
O:if l1==0{goto c
}
*_i64(a,uint32(b)+84)=3
X=g&268435455
*_i32(a,uint32(b)+64)=X
Y=0
*_i32(a,uint32(b)+72)=Y
Z=int32(uint32(g)>>28)
*_i32(a,uint32(b)+68)=Z
if Z!=0{goto P
}
aa=base.B2i32(X!=Y)
Q: *_i32(a,uint32(b)+80)=aa
*_i32(a,uint32(b)+92)=b- -64
ab=Fn31601(m,b+80,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if ab!=0{goto R
}
if g==0{goto c
}
*_i32(a,uint32(l1)+8)=n
goto c
J:if 76695843<=c{goto b
}
aS= *_i32(a,uint32(l0)+4)
if c<=aS{goto i
}
N=Fn31607(m,l0,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if N==0{goto i
}
if N!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:aV= *_i32(a,uint32(l0)+12)
r=aV
goto K
L:aW= *_i32(a,uint32(l2)+12)
O=c<<2-4
s=O+r
t=aW+O
P=c+1
aE=0
S:bt=int64(*_u32(a,uint32(t)))
aF=bt|aE<<28
aG=base.I64_div_u_s(aF,aD)
if r!=0{goto T
}
U:aH=aF-aG&4294967295*aD
Q=4
R=1
S=P-R
if uint32(R)<uint32(S){s=s-Q
t=t-Q
P=S
aE=aH
goto S
}
g=base.I32_wrap_i64(aH)
goto M
T: *_u32(a,uint32(s))=uint32(aG)
goto U
N:aX= *_i32(a,uint32(l0))
if c<aX{goto V
}
W: *_i32(a,uint32(l0)+8)=L
*_i32(a,uint32(l0))=c
if 0<c{goto X
}
if c!=0{goto j
}
Y: *_i32(a,uint32(l0)+8)=0
j:goto O
V:aY= *_i32(a,uint32(l0)+12)
T=c
u=aY+c<<2
Z: *_i32(a,uint32(u))=0
U=T+1
aZ= *_i32(a,uint32(l0))
if U<aZ{T=U
u=u+4
goto Z
}
goto W
X:a0= *_i32(a,uint32(l0)+12)
v=a0+c<<2-4
w=c+1
aa:a1= *_i32(a,uint32(v))
if a1!=0{goto j
}
*_i32(a,uint32(l0))=w-2
V=1
W=w-V
if V<W{v=v-4
w=W
goto aa
}
goto Y
P:aa=2
goto Q
R:if ab!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:ah=0
goto A
y:ag=ae-base.I32_clz(af)+32
goto z
B:if ak!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
C:if am!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
D:f=ao
goto E
F:h=b+80
y=0
*_i32(a,uint32(h))=y
*_i32(a,uint32(h)+8)=y
aq= *_i32(a,uint32(h)+4)
if aq<=y{goto k
}
ar=aq<<2
if ar==0{goto k
}
ba= *_i32(a,uint32(h)+12)
base.MemoryFill(m,ba,int32(0),ar)
k:goto e
f:Fn14207(m,b+48,b+32,b+80,b- -64)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if l0!=0{goto ab
}
ac:if l1!=0{goto ad
}
ae:Fn31597(m,b+80)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn31597(m,b- -64)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn31597(m,b+48)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn31597(m,b+32)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto c
p:i=b- -64
z=0
*_i32(a,uint32(i))=z
*_i32(a,uint32(i)+8)=z
au= *_i32(a,uint32(i)+4)
if au<=z{goto l
}
av=au<<2
if av==0{goto l
}
bf= *_i32(a,uint32(i)+12)
base.MemoryFill(m,bf,int32(0),av)
l:goto f
ab:bj= *_i32(a,uint32(b)+48)
if bj!=0{goto af
}
ax=0
ag: *_i32(a,uint32(b)+56)=ax
j=b+48
bx= *_i64(a,uint32(l0)+8)
by= *_i64(a,uint32(j)+8)
*_i64(a,uint32(l0)+8)=by
bz= *_i64(a,uint32(l0))
bA= *_i64(a,uint32(j))
*_i64(a,uint32(l0))=bA
*_i64(a,uint32(j))=bz
*_i64(a,uint32(j)+8)=bx
goto ac
af:ax=L
goto ag
ad:bB=int64(*_i32(a,uint32(b)+32))
if uint64(bB*28)<=uint64(base.I64_extend_i32_u(f)){goto ah
}
aA=b+32
aB=Fn31603(m,aA,f,aA,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if aB==0{goto m
}
if aB!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:bn= *_i32(a,uint32(b)+32)
if bn!=0{goto ai
}
aC=0
aj: *_i32(a,uint32(b)+40)=aC
l=b+32
bC= *_i64(a,uint32(l1)+8)
bD= *_i64(a,uint32(l)+8)
*_i64(a,uint32(l1)+8)=bD
bE= *_i64(a,uint32(l1))
bF= *_i64(a,uint32(l))
*_i64(a,uint32(l1))=bF
*_i64(a,uint32(l))=bE
*_i64(a,uint32(l)+8)=bC
goto ae
ah:k=b+32
A=0
*_i32(a,uint32(k))=A
*_i32(a,uint32(k)+8)=A
ay= *_i32(a,uint32(k)+4)
if ay<=A{goto n
}
az=ay<<2
if az==0{goto n
}
bk= *_i32(a,uint32(k)+12)
base.MemoryFill(m,bk,int32(0),az)
n:goto m
ai:aC=n
goto aj
}
func Fn14249(m*base.Module)int32{a:=m.M
var F,ax,ay,az,G,l,d,g,n,H,aA,aB,aC,o,I,aD int32
var aE,aF,h,p,J,q,K,aG,aH,aI,e,L,r,aJ,aK,aL int32
var aM,N,f,aN,O,aO,aP,aQ,P,Q,aR,aS,aT,aU,aV,aW int32
var s,R,S,b,aX,aY,aZ,a0,T,a1,a2,a3,a4,a5,a6,a7 int32
var U,a8,a9,ba,V,bb,W,X,bc,bd,be,bf,bg,t,bh,bi int32
var Y,bj,Z,aa,ab,ac,ad,i,bk,ae,u,v,j,af,ag,k int32
var bl,bm,bn,bo,c,w,ah,x,ai,bp,aj,y,z,A,ak,B int32
var C,al,bq,am,an,ao,ap,aq,br,ar,as,D,E,at,bs,au int32
var av,aw,bt,bu,bv,bw,bx,by int32
_,_,_,_,_=aS,aU,a2,bu,bx
F=0
Fn14239(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=0
*(*uint8)(unsafe.Add(a,_consts[58]))=uint8(ay)
az= *(*int32)(unsafe.Add(a,_consts[59]))
switch az-6{case 0:goto l
case 1:goto m
default:}
f:N=0
*(*uint8)(unsafe.Add(a,_consts[60]))=uint8(N)
*(*int32)(unsafe.Add(a,_consts[59]))=N
f= *(*int32)(unsafe.Add(a,_consts[61]))
aN=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if aN!=1{goto g
}
if f!=0{goto g
}
O=0
aO=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
Fn14259(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=1{c=O
goto b
}
Fn14242(m,9843598)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[64]))
Q= *(*int32)(unsafe.Add(a,_consts[65]))
if Q!=0{goto n
}
o:aU=Fn37926(m,P)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c=O
b:w= *(*int32)(unsafe.Add(a,_consts[66]))
ah= *(*int32)(unsafe.Add(a,_consts[67]))
if ah<=0{y=w
z=c
goto h
}
x=w+4
ai=ah
p:bp= *_i32(a,uint32(x))
Fn38023(m,bp)
a=m.M
aj=ai-1
if aj!=0{x=x+8
ai=aj
goto p
}
y=w
z=c
h:Fn38023(m,y)
a=m.M
A=0
*(*int32)(unsafe.Add(a,_consts[67]))=A
*(*int32)(unsafe.Add(a,_consts[66]))=A
ak= *(*int32)(unsafe.Add(a,_consts[68]))
B= *(*int32)(unsafe.Add(a,_consts[69]))
if A<B{goto q
}
r:Fn38023(m,ak)
a=m.M
*(*int64)(unsafe.Add(a,_consts[68]))=0
ao= *(*int32)(unsafe.Add(a,_consts[70]))
if 0<ao{goto s
}
t:return z
a:return 0
l:Fn14258(m,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto f
m:G=0
*(*int32)(unsafe.Add(a,_consts[59]))=G
l= *(*int32)(unsafe.Add(a,_consts[71]))
d= *(*int32)(unsafe.Add(a,_consts[72]))
if d==G{e=l
goto d
}
if d!=1{goto u
}
J=F
q=l
v:K=J+q
aG=int32(*_u8(a,uint32(K)))
if aG!=13{e=q
goto d
}
aH=10
*_u8(a,uint32(K))=uint8(aH)
aI= *(*int32)(unsafe.Add(a,_consts[71]))
e=aI
d:L=Fn37982(m,e,0,d)
a=m.M
if L!=0{goto w
}
r=d
x:if uint32(r-1)<536870910{goto y
}
z: *(*int32)(unsafe.Add(a,_consts[72]))=0
goto f
u:g=F
n=l
A:H=g+n
aA=int32(*_u8(a,uint32(H)))
if aA==13{goto B
}
o=n
C:I=g+o+1
aD=int32(*_u8(a,uint32(I)))
if aD==13{goto D
}
h=o
E:p=g+2
if d&-2!=p{g=p
n=h
goto A
}
if d&1==0{e=h
goto d
}
J=p
q=h
goto v
B:aB=10
*_u8(a,uint32(H))=uint8(aB)
aC= *(*int32)(unsafe.Add(a,_consts[71]))
o=aC
goto C
D:aE=10
*_u8(a,uint32(I))=uint8(aE)
aF= *(*int32)(unsafe.Add(a,_consts[71]))
h=aF
goto E
w:r=L-e
goto x
y:Fn14256(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[71]))
Fn14257(m,aK,r)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto z
F:bw= *(*int32)(unsafe.Add(a,_consts[50]))
bx=Fn37951(m,9722571,24,1,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
G:bt= *(*int32)(unsafe.Add(a,_consts[50]))
bu=Fn37951(m,9722571,24,1,bt)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:aW= *(*int32)(unsafe.Add(a,_consts[73]))
s=1
R=f+s
if uint32(R)<=uint32(s){goto H
}
S=R
I:b=Fn38022(m,S)
a=m.M
if b==0{goto G
}
if f!=0{goto J
}
K:aX=0
*_u8(a,uint32(f+b))=uint8(aX)
aY=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if aY!=0{goto i
}
aZ=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if aZ&1==0{goto i
}
a0=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if a0!=1{goto c
}
T= *(*int32)(unsafe.Add(a,_consts[77]))
a1= *(*int32)(unsafe.Add(a,_consts[78]))
if T<a1{U=T
goto L
}
i:a2=28158648
a3= *(*int32)(unsafe.Add(a,_consts[79]))
a4= *(*int32)(unsafe.Add(a,_consts[61]))
*(*int32)(unsafe.Add(a,_consts[79]))=a4
Fn14240(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[79]))=a3
a6=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if a6!=1{goto c
}
a7= *(*int32)(unsafe.Add(a,_consts[77]))
U=a7
L:a8= *(*int32)(unsafe.Add(a,_consts[80]))
Fn14245(m,U,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[61]))
V=0
bb= *(*int32)(unsafe.Add(a,_consts[81]))
W=base.B2i32(ba==V)&base.B2i32(bb!=V)
X=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if X!=1{goto e
}
bc= *(*int32)(unsafe.Add(a,_consts[80]))
if bc!=0{goto e
}
bd= *(*int32)(unsafe.Add(a,_consts[77]))
if bd<=0{goto e
}
if W==0{goto M
}
t=9266081
j:Fn14242(m,t)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
N:Fn14259(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[82]))
bj= *(*int32)(unsafe.Add(a,_consts[83]))
if bj<=Y{c=b
goto b
}
Z= *(*int32)(unsafe.Add(a,_consts[66]))
aa= *(*int32)(unsafe.Add(a,_consts[67]))
if aa<=0{y=Z
z=b
goto h
}
ab= *(*int32)(unsafe.Add(a,_consts[84]))
ac= *_i32(a,uint32(ab+Y<<2))
ad=aa
i=Z
O:bk= *_i32(a,uint32(i))
if ac!=bk{goto P
}
u= *_i32(a,uint32(i+4))
if u==0{c=b
goto b
}
v=1
j=Fn37997(m,u)
a=m.M
af=j+v
if uint32(af)<=uint32(v){goto Q
}
ag=af
R:k=Fn38022(m,ag)
a=m.M
if k==0{goto F
}
if j!=0{goto S
}
T:bl=0
*_u8(a,uint32(j+k))=uint8(bl)
bm= *_i32(a,uint32(ac))
Fn38023(m,bm)
a=m.M
bn= *(*int32)(unsafe.Add(a,_consts[82]))
bo= *_i32(a,uint32(ab+bn<<2))
*_i32(a,uint32(bo))=k
c=b
goto b
n:aR= *(*int32)(unsafe.Add(a,_consts[85]))
aS=Fn37951(m,aR,1,Q,P)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[65]))=0
goto o
H:S=s
goto I
J:base.MemoryCopy(m,b,aW,f)
goto K
c:t=9843598
goto j
M:be= *(*int32)(unsafe.Add(a,_consts[86]))
bf= *(*int32)(unsafe.Add(a,_consts[87]))
bg= *_i32(a,uint32(be+bf*20-12))
if 0<bg{goto N
}
goto c
e:if W&X==0{goto c
}
t=9266081
goto j
P:ae=ad-1
if ae!=0{ad=ae
i=i+8
goto O
}
c=b
goto b
Q:ag=v
goto R
S:base.MemoryCopy(m,k,u,j)
goto T
q:C=B<<4+ak-16
al=B+1
U:bq= *_i32(a,uint32(C))
Fn38023(m,bq)
a=m.M
am=1
an=al-am
if uint32(am)<uint32(an){C=C-16
al=an
goto U
}
goto r
s:ap=ao
V:aq=ap-1
*(*int32)(unsafe.Add(a,_consts[70]))=aq
br= *(*int32)(unsafe.Add(a,_consts[88]))
ar=br+aq*12
as= *_i32(a,uint32(ar)+4)
D= *_i32(a,uint32(ar)+8)
if 0<D{goto W
}
k:Fn38023(m,as)
a=m.M
aw= *(*int32)(unsafe.Add(a,_consts[70]))
if 0<aw{ap=aw
goto V
}
goto t
W:E=as+D<<4-16
at=D+1
X:bs= *_i32(a,uint32(E))
Fn38023(m,bs)
a=m.M
au=1
av=at-au
if uint32(au)<uint32(av){E=E-16
at=av
goto X
}
goto k
goto k
}
func Fn14540(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aR,aS,aT,aU,aa,aV,ab,ac,aW,ad,ae,af,aX,d,c,b int32
var e,f,aY,aZ,a0,a1,C,k,ag,t,a2,D,o,a3,a4,a5 int32
var E,a6,a7,F,p,ah,ai,aj,G,a8,H,ak,a9,al,am,an int32
var ba,bb,l,bc,bd,I,ao,be,J,bf,bg,bh,ap,K,L,bi int32
var bj,bk,bl,aq,ar,as,r,u,at,bm,bn,au,v,av,N,bo int32
var aw,ax,O,bp,P,bq,Q,ay,br,R,bs,bt,bu,S,az,bv int32
var T,aA,bw,aB,bx,aC,aD,q,w,x,aE,by,U,bz,aF,aG int32
var y,z,aH,aI,bA,bB,bC,V,aJ,bD,W,n,bE,aK,bF,bG int32
var X,Y,A,s,B,Z,aL,bH,aM,bI,bJ,bK,bL,g,h,i int32
var j,aN,bM,aO,aP,aQ,bN,bO int32
_=bz
aR=m.G0
aS=m.G4
if aR-aS<65536{goto A
}
aT=m.G0
m.G0=aT-32
if l1==0{goto B
}
aa= *_i32(a,uint32(l1)+28)
aV= *_i32(a,uint32(aa))
ab=aa
ac=base.B2i32(aV==77)
C:aW=int32(*_u8(a,uint32(ab)+16))
if aW&1!=0{goto c
}
ad= *_i32(a,uint32(l0)+68)
ae=0
*_i32(a,uint32(ad)+100)=ae
af=Fn14735(m,l0,ae)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if af!=0{goto D
}
aO=l0
aP=l1
E:aQ=0
Fn14607(m,aO,aP,aQ,602,aQ)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
c:bO=m.G0
m.G0=bO+32
return
A:base.Wasm_trap_unreachable()
for{}
B:aU= *_i32(a,28)
ab=aU
ac=0
goto C
a:return
D:d=l0
c=l1
b=af
e=ad
f=ac
F:aY= *_i32(a,uint32(b)+28)
aZ= *_i32(a,uint32(c)+28)
if aY!=aZ{goto h
}
a0= *_i32(a,uint32(b)+44)
if a0!=6{goto h
}
Fn14716(m,d,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(c)+56)=1
goto c
G:aO=g
aP=h
goto E
h:C= *_i32(a,uint32(b)+44)
if 13<uint32(C){goto f
}
if int32(1)<<(uint(C)%32)&7948==0{goto H
}
*_i32(a,uint32(b))=c
D= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=D
if D==0{goto i
}
*_i32(a,uint32(D)+8)=b
j: *_i32(a,uint32(c)+16)=b
I:p=1
d:if p!=0{g=d
h=c
i=e
j=f
goto b
}
ah= *_i32(a,uint32(b)+44)
if ah!=4{goto J
}
aj= *_i32(a,uint32(b)+40)
G= *_i32(a,uint32(b)+36)
if uint32(G)<uint32(aj){goto K
}
L:Fn14716(m,d,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
g=d
h=c
i=e
j=f
b:aN=Fn14735(m,g,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if aN!=0{d=g
c=h
b=aN
e=i
f=j
goto F
}
goto G
k: *_i32(a,uint32(b))=k
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(k)+12)=b
goto I
M: *_i32(a,uint32(k)+16)=b
goto k
i: *_i32(a,uint32(c)+12)=b
goto j
f:o=0
a3= *_i32(a,uint32(b)+28)
if a3==o{p=o
goto d
}
a4=Fn14580(m,b)
a=m.M
if a4==0{p=o
goto d
}
a5=Fn14583(m,b)
a=m.M
if a5==0{p=o
goto d
}
E= *_i32(a,uint32(b)+28)
if E!=0{goto N
}
O:a7=int32(*_u8(a,uint32(E)+9))
if a7&224==0{p=o
goto d
}
*_i32(a,uint32(b))=c
F= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=F
if F==0{goto i
}
*_i32(a,uint32(F)+8)=b
goto j
H:if C!=13{goto f
}
k=c
P:if k==0{goto f
}
ag= *_i32(a,uint32(k))
if ag!=0{k=ag
goto P
}
t= *_i32(a,uint32(k)+12)
if t==0{goto M
}
a2= *_i32(a,uint32(t)+44)
if a2==13{goto f
}
*_i32(a,uint32(t)+4)=b
goto k
N:a6= *_i32(a,uint32(E))
if a6!=0{p=o
goto d
}
goto O
g:Fn14607(m,d,c,b,565,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn14716(m,d,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
g=d
h=c
i=e
j=f
goto b
l:if ah==6{goto Q
}
if l!=0{goto R
}
ar=0
if f==ar{O=ar
goto m
}
S:as= *_i32(a,uint32(c)+12)
if as!=0{goto T
}
N=0
U:if l==0{O=N
goto m
}
bo= *_i32(a,uint32(l))
aw=N
ax=bo
V:if ax==61{goto W
}
O=aw
m:bp= *_i32(a,uint32(d)+uint32(_consts[89]))
if bp==0{goto n
}
if O!=0{goto n
}
W: *_i32(a,uint32(b))=c
P= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=P
if P==0{Y=b
goto o
}
*_i32(a,uint32(P)+8)=b
A=b
p: *_i32(a,uint32(c)+16)=A
s=A
X:B= *_i32(a,uint32(s)+28)
if B==0{g=d
h=c
i=e
j=f
goto b
}
Z= *_i32(a,uint32(d)+68)
aL= *_i32(a,uint32(B)+16)
if aL&1!=0{goto Y
}
if aL&16!=0{goto q
}
*_i32(a,uint32(Z)+16)=0
q:aM= *_i32(a,uint32(B)+20)
if aM==0{g=d
h=c
i=e
j=f
goto b
}
bI= *_i32(a,uint32(s)+44)
if bI==7{g=d
h=c
i=e
j=f
goto b
}
*_i32(a,uint32(Z)+72)=s
m.T0[aM].(func(*base.Module,int32,int32,int32))(m,d,s,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
g=d
h=c
i=e
j=f
goto b
J:ai= *_i32(a,uint32(b)+28)
if ai!=0{l=ai
goto l
}
goto g
r:bb= *_i32(a,uint32(b)+28)
l=bb
goto l
K:a8= *_i32(a,uint32(e)+84)
H=a8+G
ak=aj-G
Z:a9=int32(*_u8(a,uint32(H)))
al=a9-9
if 23<uint32(al){goto r
}
if int32(1)<<(uint(al)%32)&8388627==0{goto r
}
am=1
an=ak-am
if an!=0{H=H+am
ak=an
goto Z
}
goto L
Q:if l==0{goto aa
}
bc= *_i32(a,uint32(l))
if bc==37{bd= *_i32(a,uint32(d)+uint32(_consts[90]))
*_i32(a,uint32(d)+uint32(_consts[90]))=bd|1
goto g
}
aa:I=0
if b==I{J=I
goto s
}
ao= *_i32(a,uint32(b)+28)
if ao==0{J=I
goto s
}
be= *_i32(a,uint32(ao)+16)
J=base.B2i32(be&16!=0)
s:if J!=0{goto ab
}
ap=c
ac:K= *_i32(a,uint32(ap))
if K==0{goto g
}
L= *_i32(a,uint32(K)+28)
if L!=0{goto ad
}
ae:bj= *_i32(a,uint32(b)+28)
if bj!=L{ap=K
goto ac
}
Fn14607(m,d,c,b,601,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(d)+68)
*_i32(a,uint32(bl)+12)=1
goto c
ab:Fn14607(m,d,c,b,565,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn14476(m,d,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn14716(m,d,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
g=d
h=c
i=e
j=f
goto b
ad:bi= *_i32(a,uint32(L))
if bi==16{goto g
}
goto ae
o: *_i32(a,uint32(c)+12)=Y
A=Y
goto p
n:bq= *_i32(a,uint32(d)+68)
*_i32(a,uint32(bq)+12)=1
Q=0
if b==Q{R=Q
goto t
}
ay= *_i32(a,uint32(b)+28)
if ay==0{R=Q
goto t
}
br= *_i32(a,uint32(ay)+16)
R=base.B2i32(br&8!=0)
t:if R==0{goto u
}
bs= *_i32(a,uint32(e)+20)
if bs==0{goto u
}
Fn14607(m,d,c,b,601,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto c
R:aq= *_i32(a,uint32(l))
if base.B2i32(aq!=61)&f!=0{goto S
}
aw=0
ax=aq
goto V
T:r=as
u=0
af:at= *_i32(a,uint32(r)+28)
if at==0{v=u
goto v
}
bm= *_i32(a,uint32(at))
if bm!=61{v=u
goto v
}
bn= *_i32(a,uint32(r)+44)
if bn==5{goto ag
}
au=u
ah:v=au
v:av= *_i32(a,uint32(r)+8)
if av!=0{r=av
u=v
goto af
}
N=base.B2i32(v!=0)
goto U
ag:au=r
goto ah
u:bu= *_i32(a,uint32(e)+24)
if bu==0{goto w
}
S=0
if b==S{T=S
goto x
}
az= *_i32(a,uint32(b)+28)
if az==0{T=S
goto x
}
bv= *_i32(a,uint32(az)+16)
T=base.B2i32(bv&896!=0)
x:if T!=0{goto c
}
aA= *_i32(a,uint32(b)+28)
if aA==0{goto w
}
bw= *_i32(a,uint32(aA))
if bw==107{goto c
}
w:if c==0{goto e
}
aB= *_i32(a,uint32(c)+28)
if aB==0{goto e
}
bx= *_i32(a,uint32(aB))
if bx!=77{goto e
}
aC= *_i32(a,uint32(c)+12)
if aC==0{goto e
}
aD=0
q=aC
w=aD
x=aD
ai:aE= *_i32(a,uint32(q)+28)
if aE==0{y=w
z=x
goto y
}
by= *_i32(a,uint32(aE))
if by!=61{y=w
z=x
goto y
}
U= *_i32(a,uint32(q)+44)
bz=base.B2i32(U==5)
if U==5{goto aj
}
aF=w
ak:if U==5{goto al
}
aG=x
am:y=aF
z=aG
y:aH= *_i32(a,uint32(q)+8)
if aH!=0{q=aH
w=y
x=z
goto ai
}
if y==0{goto e
}
aI=Fn14731(m,d,61)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn14607(m,d,c,aI,609,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn14716(m,d,aI)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
s=z
goto X
e:V=0
if b==V{W=V
goto z
}
aJ= *_i32(a,uint32(b)+28)
if aJ==0{W=V
goto z
}
bD= *_i32(a,uint32(aJ)+16)
W=base.B2i32(bD&8!=0)
z:n=Fn14731(m,d,61)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if W!=0{goto an
}
aK=8926584
ao:Fn14676(m,d,n,aK)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn14607(m,d,c,n,609,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(n))=c
X= *_i32(a,uint32(c)+16)
*_i32(a,uint32(n)+4)=X
if X==0{Y=n
goto o
}
*_i32(a,uint32(X)+8)=n
A=n
goto p
aj:aF=q
goto ak
al:aG=q
goto am
an:aK=8927833
goto ao
Y: *_i32(a,uint32(Z)+8)=0
bH= *_i32(a,uint32(B)+20)
if bH!=0{goto q
}
g=d
h=c
i=e
j=f
goto b
}
func Fn15537(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aR,aS,aT,b,V,W,v,aU,l,aV,X,Y,Z,aa,ab,ac int32
var ad,ae,j,af,n,w,k,d,x,q,ag,y,ah,ai,aW,z int32
var aX,e,o,r,s,aY,aZ,a0,aj,a1,A,a2,ak,a3,a4,al int32
var a5,am,a6,B,g,a7,a8,an,ao,a9,c,C,ap,D,E,aq int32
var ar,f,F,as,ba,at,au,G,av,aw,H,ax,ay,I,az,aA int32
var J,aB,aC,K,aD,aE,L,aF,N,aG,h,i,bb,aH,aI,aJ int32
var p,aK,t,aL,O,aM,bc,aN,bd,P,be,bf,bg,u,Q,aO int32
var aP,R,aQ,S,T,bh,U int32
_=a9
aR=m.G0
aS=m.G4
if aR-aS<65536{goto o
}
aT=m.G0
b=aT-16
m.G0=b
if l1&1!=0{goto p
}
V=24056320
q:if l1&4!=0{v=V
goto h
}
if l1&8!=0{v=24056448
goto h
}
if l1&1!=0{goto r
}
W=24056704
s:v=W
h:aU= *(*int32)(unsafe.Add(a,_consts[91]))
l=m.T0[aU].(func(*base.Module,int32)int32)(m,51)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
if l==0{U=0
goto d
}
X=int32(*_u8(a,uint32(l0)))
if X==0{goto t
}
Y=b+14
Z=b+13
aa=b+12
ab=b+11
ac=b+10
ad=b+9
ae=b+8
j=l0
af=X
n=l
w=l
k=50
u:d=0
x=af
q= -1
v:if 0<=base.I32_extend8_s(x){goto w
}
if l1&2!=0{goto x
}
ah=q
y:ai=1
aW=int32(*_u8(a,uint32(j+d+ai)))
d=d+ai
x=aW
q=ah
goto v
o:base.Wasm_trap_unreachable()
for{}
p:V=24056192
goto q
r:W=24056576
goto s
d:m.G0=b+16
return U
c:return 0
e:bh=0
*_u8(a,uint32(T))=uint8(bh)
U=S
goto d
t:S=l
T=l
goto e
z:S=u
T=R
goto e
i:O=d+p
aM=w-n
if uint32(k-aM)<uint32(O){goto A
}
u=n
Q=w
aO=k
B:if d!=0{goto C
}
D:aP=d+Q
if p!=0{goto E
}
F:R=aP+p
if aL!=0{S=u
T=R
goto e
}
aQ=int32(*_u8(a,uint32(t)))
if aQ!=0{j=t
af=aQ
n=u
w=R
k=aO
goto u
}
goto z
j:p=aH
aK=aJ
t=aI
aL=0
goto i
G: *_i32(a,uint32(b))=4
e=j+d
if e==0{goto k
}
if b==0{goto k
}
o=int32(*_i8(a,uint32(e)))
r=o&255
s= *_i32(a,uint32(b))
if 0<=o{goto H
}
if s<2{goto a
}
aY=int32(*_i8(a,uint32(e)+1))
if-65<aY{goto a
}
if uint32(o)<=4294967263{goto I
}
if s==2{goto a
}
a0=int32(*_i8(a,uint32(e)+2))
if-65<a0{goto a
}
if uint32(o)<=4294967279{goto J
}
if uint32(s)<4{goto a
}
a3=int32(*_i8(a,uint32(e)+3))
if-65<a3{goto a
}
*_i32(a,uint32(b))=4
a4=int32(*_u8(a,uint32(e)+1))
al=r<<18&1835008|a4&63<<12
if uint32(al-1114112)<4293918720{goto a
}
a5=int32(*_u8(a,uint32(e)+3))
am=63
a6=int32(*_u8(a,uint32(e)+2))
g=a5&am|a6&am<<6|al
f:a7=120
*_u8(a,uint32(b)+6)=uint8(a7)
a8=8998
*_u16(a,uint32(b)+4)=uint16(a8)
an=65533
if g&2147483646==65534{goto K
}
ao=g
L:a9=base.B2i32(g<0)
if g<0{goto M
}
c=ao
N:C=c&65280
if C!=0{goto O
}
ap=0
P:D=c&16711680
if D!=0{goto Q
}
E=ap
R:if C!=0{goto S
}
aq=c
T:if D!=0{goto U
}
ar=aq
V:if ar&15790320!=0{goto W
}
f=E
X:F=int32(uint32(c)>>(uint(f)%32))&15
if uint32(F)<10{goto Y
}
as=F+55
Z: *_u8(a,uint32(b)+7)=uint8(as)
ba= *_i32(a,uint32(b))
if g<0{goto aa
}
at=ba
ab:if f==0{h=b+7
i=ae
goto b
}
au=f-4
G=int32(uint32(c)>>(uint(au)%32))&15
if uint32(G)<10{goto ac
}
av=G+55
ad: *_u8(a,uint32(b)+8)=uint8(av)
if au==0{h=ae
i=ad
goto b
}
aw=f-8
H=int32(uint32(c)>>(uint(aw)%32))&15
if uint32(H)<10{goto ae
}
ax=H+55
af: *_u8(a,uint32(b)+9)=uint8(ax)
if aw==0{h=ad
i=ac
goto b
}
ay=f-12
I=int32(uint32(c)>>(uint(ay)%32))&15
if uint32(I)<10{goto ag
}
az=I+55
ah: *_u8(a,uint32(b)+10)=uint8(az)
if ay==0{h=ac
i=ab
goto b
}
aA=f-16
J=int32(uint32(c)>>(uint(aA)%32))&15
if uint32(J)<10{goto ai
}
aB=J+55
aj: *_u8(a,uint32(b)+11)=uint8(aB)
if aA==0{h=ab
i=aa
goto b
}
aC=f-20
K=int32(uint32(c)>>(uint(aC)%32))&15
if uint32(K)<10{goto ak
}
aD=K+55
al: *_u8(a,uint32(b)+12)=uint8(aD)
if aC==0{h=aa
i=Z
goto b
}
aE=f-24
L=int32(uint32(c)>>(uint(aE)%32))&15
if uint32(L)<10{goto am
}
aF=L+55
an: *_u8(a,uint32(b)+13)=uint8(aF)
if aE==0{h=Z
i=Y
goto b
}
N=int32(uint32(c)>>(uint(f-28)%32))&15
if uint32(N)<10{goto ao
}
aG=N+55
ap: *_u8(a,uint32(b)+14)=uint8(aG)
h=Y
i=b+15
b:bb=59
*_u8(a,uint32(i))=uint8(bb)
aH=h-b-2
aI=d+(j+at)
aJ=b+4
goto j
l:aX=int32(*_i8(a,uint32(z)+uint32(_consts[92])))
aH=aX
aI=j+d+1
aJ=z+24056833
goto j
x:if q<0{goto G
}
z=q
goto l
w:ag=x&255
y=int32(*_i8(a,uint32(v+ag)))
if y<0{ah=y
goto y
}
if ag!=0{z=y
goto l
}
p=0
aK=9844351
t=j+d
aL=1
goto i
g:g=B
goto f
m:B= -1
goto g
a: *_i32(a,uint32(b))=0
goto m
k:if b==0{goto m
}
goto a
H:if s<=0{goto a
}
*_i32(a,uint32(b))=1
g=r
goto f
I:if uint32(o)<4294967234{goto a
}
*_i32(a,uint32(b))=2
aZ=int32(*_u8(a,uint32(e)+1))
g=r<<6&1984|aZ&63
goto f
J: *_i32(a,uint32(b))=3
aj=r<<12&61440
a1=int32(*_u8(a,uint32(e)+1))
A=aj|a1&63<<6
if uint32(A)<2048{goto a
}
a2=int32(*_u8(a,uint32(e)+2))
ak=A|a2&63
if uint32(A)<55296{B=ak
goto g
}
if uint32(aj)<57344{goto a
}
B=ak
goto g
K:ao=an
goto L
M:c=an
goto N
O:ap=8
goto P
Q:E=16
goto R
S:aq=C
goto T
U:ar=D
goto V
W:f=E|4
goto X
Y:as=F|48
goto Z
aa:at=1
goto ab
ac:av=G|48
goto ad
ae:ax=H|48
goto af
ag:az=I|48
goto ah
ai:aB=J|48
goto aj
ak:aD=K|48
goto al
am:aF=L|48
goto an
ao:aG=N|48
goto ap
A:if k<0{goto n
}
if uint32(k^2147483647)<uint32(O){goto n
}
bc=int32(*_u8(a,uint32(t)))
aN=(O+k)<<(uint(base.B2i32(bc!=0))%32)
bd= *(*int32)(unsafe.Add(a,_consts[93]))
P=m.T0[bd].(func(*base.Module,int32,int32)int32)(m,n,int32(int64(aN)+int64(int32(1))))
a=m.M
be=m.ExcPending
if be!=0{goto c
}
if P!=0{goto aq
}
n:bf= *(*int32)(unsafe.Add(a,_consts[8]))
m.T0[bf].(func(*base.Module,int32))(m,n)
a=m.M
bg=m.ExcPending
if bg!=0{goto c
}
U=0
goto d
aq:u=P
Q=P+aM
aO=aN
goto B
C:base.MemoryCopy(m,Q,j,d)
goto D
E:base.MemoryCopy(m,aP,aK,p)
goto F
}
func Fn17025(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var N,z,j,av,aw,A,f,c,O,ax,P,ay,az,Q,aA,aB int32
var R,aC,aD,aE,S,aF,aG,aH,B,aI,k,l,aJ,T,aK,n int32
var U,aL,aM,V,C,W,o,X,p,Y,Z,aa,ab,g,q,D int32
var r,E,aN,ac,ad,ae,s,af,F,ag,ah,t,u,G,v,w int32
var H,aO,aP,aQ,aR,I,d,aS,aT,aU,aV,aW,ai,aX,aY,aj int32
var e,aZ,a0,J,a1,ak,x,a2,al,a3,a4,a5,a6,a7,a8,h int32
var i,K,y,a9,ba,am,an,bb,bc,ao,L,bd,be,ap,aq,ar int32
var as,bf,at,au,b int32
_=a3
N=0
if l3==N{goto n
}
aK=m.G0
n=aK-80
m.G0=n
if 0<l2{goto o
}
p:C=9716820
W=0
if W<l2{goto q
}
o=W
r:X=3
p=int32(uint32(l3)>>16)&15
switch p-1{case 0:goto s
case 1:goto t
case 2:goto u
case 3:g=o
q=1
D=9843598
r=X
E=C
goto c
default:b= -1
}
b:m.G0=n+80
return b
n:z=0
j=Fn19864(m,l1,z,z)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if j!=0{goto v
}
T=z
w:return T
a:return 0
v:aw=int32(*_u8(a,uint32(j)))
if aw==0{goto x
}
A=j+1
y:f=0
z:c=f+A
O=int32(*_u8(a,uint32(c)))
if O==47{goto A
}
Q=O
B:if Q&255!=0{goto C
}
g:aA=Fn17210(m,l0,A,f)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if f-aA!=0{goto h
}
R=533
aC=int32(*_u8(a,uint32(c)))
if aC==0{goto D
}
aD=Fn17210(m,l0,9716809,2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=2{goto h
}
S=1
aF=int32(*_u8(a,uint32(c)))
if aF!=0{A=c+S
goto y
}
k=S
l=R
d:Fn18829(m,j,9131762,l)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
T=k
goto w
x:k=1
l=511
goto d
E:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9131762,536,8479351)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
B=0
Fn17930(m,11,524295,B,B)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
k=B
l=537
goto d
h:goto E
C:f=f+1
goto z
A:ax=int32(*_i8(a,uint32(c+1)))
if base.B2i32(uint32(ax-65)<26)==0{goto i
}
P=int32(*_i8(a,uint32(c+2)))
if P==61{goto g
}
if base.B2i32(uint32(P-65)<26)==0{goto i
}
ay=int32(*_u8(a,uint32(c+3)))
if ay==61{goto g
}
i:az=int32(*_u8(a,uint32(c)))
Q=az
goto B
D:k=1
l=R
goto d
o:U=l2
F:aL=Fn17026(m,l0,9718121,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{b= -1
goto b
}
V=U-1
if V!=0{U=V
goto F
}
goto p
q:o=l2
goto r
c:if l1==0{goto G
}
aN= *_i32(a,uint32(l1))
ac=Fn19452(m,aN)
a=m.M
ad=0
if ad<ac{goto H
}
ae=ad
I:s=ae
J:if s<=0{goto K
}
af=l3&8388608
if af!=0{goto L
}
F=1
M:if af!=0{goto N
}
ag=9359020
O:ah=6291456
t=l3&ah
u=o
G= -1
v=N
P:if l3&1048576!=0{goto Q
}
w=v
R:H=0
if l1==H{goto S
}
aO= *_i32(a,uint32(l1))
aP=Fn19452(m,aO)
a=m.M
if w<0{I=H
goto j
}
if aP<=w{I=H
goto j
}
aQ= *_i32(a,uint32(l1))
aR=Fn19453(m,aQ,w)
a=m.M
I=aR
j:d=I
T:if G== -1{e=u
goto e
}
aS= *_i32(a,uint32(d)+8)
if G==aS{goto U
}
aV=Fn17026(m,l0,D,q)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto V
}
if g==0{goto k
}
ai=g
W:aX=Fn17026(m,l0,9718121,1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto X
}
b= -1
goto b
l:g=Y
q=ab
D=Z
r=p
E=aa
goto c
u:Y=0
Z=9612205
aa=C
ab=2
goto l
t:g=0
q=p
D=9716809
r=X
E=C
goto c
s:Y=0
Z=9510910
aa=9510954
ab=p
goto l
G:s=0
goto J
H:ae=ac
goto I
K:b=o
goto b
L:F=3
goto M
N:ag=9611202
goto O
Y:b=at
goto b
Q:w=s+(v^ -1)
goto R
S:d=0
goto T
e:aZ= *_i32(a,uint32(d)+8)
if d==0{goto Z
}
a0= *_i32(a,uint32(d))
J=a0
aa:if d==0{goto ab
}
a1= *_i32(a,uint32(d)+4)
ak=a1
ac:x=Fn19065(m,J)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if base.B2i32(t==ah)==0{goto ad
}
ap=e
ae:if x!=0{goto af
}
aq=l3|128
ag:if l3&16777216!=0{goto ah
}
ar=l3
ai:as=Fn17027(m,l0,ar,ak)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if as<0{goto aj
}
at=as+ap
au=v+1
if au!=s{u=at
G=aZ
v=au
goto P
}
goto Y
U:aT=Fn17026(m,l0,E,r)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{e=u+r
goto e
}
b= -1
goto b
V:b= -1
goto b
k:e=u+(g+q)
goto e
X:aj=ai-1
if aj!=0{ai=aj
goto W
}
goto k
Z:J=0
goto aa
ab:ak=0
goto ac
ad:if x!=0{goto ak
}
al=1
al:if al!=0{goto am
}
if base.B2i32(t==2097152)==0{goto an
}
a7=Fn19058(m,x)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
h=25
i=a7
f:K= -1
y=Fn37997(m,i)
a=m.M
a9=Fn17026(m,l0,i,y)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{b=K
goto b
}
if l3&33554432==0{L=e
goto m
}
if h<=y{L=e
goto m
}
am=h-y
an=am
ao:bb=Fn17026(m,l0,9718121,1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{b=K
goto b
}
ao=an-1
if ao!=0{an=ao
goto ao
}
L=am+e
m:bd=Fn17026(m,l0,ag,F)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{b=K
goto b
}
ap=y+F+L
goto ae
ak:al=base.B2i32(t==4194304)
goto al
am:a3=Fn19064(m,n,80,J,1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
h=0
i=n
goto f
an:if t!=0{goto ap
}
a5=Fn19057(m,x)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
h=10
i=a5
goto f
ap:h=0
i=9844351
goto f
af:aq=l3
goto ag
ah:ar=aq
goto ai
aj:b= -1
goto b
}
func Fn17873(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var R,aw,e,ax,ay,B,az,aA,aB,aC,C,aD,aE,f,aF,aG int32
var aH,D,aI,aJ,aK,E,aL,aM,S,aN,F,p,T,G,aO,g int32
var H,q,aP,aQ,aR,r,U,aS,aT,s,aU,aV,V,W,aW,I int32
var aX,t,b,h,J,aY,K,aZ,a0,X,L,Y,Z,i,N,u int32
var a1,a2,a3,j,a4,aa,ab,k,v,a5,a6,a7,d,ac,a8,a9 int32
var ad,ba,bb,bc,ae,bd,l,be,O,w,bf,bg,bh,x,bi,bj int32
var bk,af,bl,bm,n,bn,bo,bp,y,o,ag,bq,ah,br,bs,bt int32
var bu,bv,c,bw,bx,by,bz,bA,bB,bC,ai,bD,bE,bF,bG,aj int32
var bH,bI,bJ,bK,ak,bL,bM,bN,bO,al,bP,bQ,bR,bS,am,bT int32
var bU,bV,bW,an,bX,bY,bZ,ao,ap,aq,b0,ar,as,P,Q,at int32
var b1,au,z,A int32
var av int64
R=0
aw=m.G0
e=aw-80
m.G0=e
if l0==R{goto m
}
aA= *_i32(a,uint32(l0)+56)
if aA!=0{goto n
}
aE= *_i32(a,uint32(l0)+12)
if aE!=0{goto o
}
au=e
p:z=1
A=au
c:m.G0=A+80
return z
m:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9133673,611,9150231)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
B=0
Fn17930(m,60,786690,B,B)
a=m.M
az=m.ExcPending
if az==0{z=B
A=e
goto c
}
a:return 0
n:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9133673,616,9150231)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
C=0
Fn17930(m,60,786689,C,C)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
z=C
A=e
goto c
o:f=Fn19435(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if f!=0{goto q
}
r:if f==0{goto s
}
Fn17887(m,l1,11252,f)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if f==0{goto t
}
aK= *_i32(a,uint32(f))
E=aK
u:if l2==0{goto v
}
w:S= *_i32(a,uint32(l0)+12)
if S==0{goto x
}
aN= *_i32(a,uint32(S))
F=aN
y:p= *_i32(a,uint32(l0)+12)
T=11253
G= *_i32(a,uint32(p)+16)
if G==T{goto j
}
aO= *_i32(a,uint32(p))
if aO<2{goto j
}
*_i32(a,uint32(p)+8)=0
j: *_i32(a,uint32(p)+16)=T
if 0<F{goto z
}
A:aS= *_i32(a,uint32(l0)+12)
Fn19455(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
s= *_i32(a,uint32(l0)+12)
aU= *_i32(a,uint32(s)+16)
if aU==G{goto k
}
aV= *_i32(a,uint32(s))
if aV<2{goto k
}
*_i32(a,uint32(s)+8)=0
k: *_i32(a,uint32(s)+16)=G
B:V=0
*_i32(a,uint32(e)+16)=V
*_i64(a,uint32(e)+4)=0
*_i32(a,uint32(e))=l0
W= *_i32(a,uint32(l0)+12)
if W==V{goto C
}
aW= *_i32(a,uint32(W))
I=aW
D: *_i32(a,uint32(e)+20)=I
aX=l0
t=I
b=e
h=f
J=e+52
aY=E
K=R
aZ=e+8
a0=base.B2i32(E<=0)
E: *_i32(a,uint32(b)+24)=t
*_i32(a,uint32(b)+28)=t
X=0
*_i32(a,uint32(b)+12)=X
L=t
Y=X
F:Z= *_i32(a,uint32(b)+16)
if Z<L{goto G
}
ar=L
as=Y
H:P=as+1
*_i32(a,uint32(b)+12)=P
if uint32(P)<2{L=ar
Y=P
goto F
}
Q= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+20)=Q
at= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+16)=at
if Q!=at{goto I
}
J:if h!=0{goto K
}
L:Fn19451(m,h,11254)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
au=b
goto p
q: *_i32(a,uint32(f)+24)=11251
goto r
s:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9133673,636,9150231)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
D=0
Fn17930(m,60,524303,D,D)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
z=D
A=e
goto c
t:E= -1
goto u
v:aL=Fn19213(m,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto B
}
goto w
x:F= -1
goto y
z:g=0
M:H= *_i32(a,uint32(l0)+12)
q=0
if H==q{r=q
goto d
}
if g<0{r=q
goto d
}
aP= *_i32(a,uint32(H))
if aP<=g{r=q
goto d
}
aQ= *_i32(a,uint32(H)+4)
aR= *_i32(a,uint32(aQ+g<<2))
r=aR
d: *_i32(a,uint32(r)+20)=g
U=g+1
if F!=U{g=U
goto M
}
goto A
C:I= -1
goto D
G:i=Z
N:N= *_i32(a,uint32(aX)+12)
u=0
if N==u{j=u
goto e
}
if i<0{j=u
goto e
}
a1= *_i32(a,uint32(N))
if a1<=i{j=u
goto e
}
a2= *_i32(a,uint32(N)+4)
a3= *_i32(a,uint32(a2+i<<2))
j=a3
e:if j!=0{goto O
}
aa=0
P:ab=0
*_i32(a,uint32(b)+8)=ab
*_i32(a,uint32(b)+4)=aa
if a0==ab{goto Q
}
R:ap=i+1
aq= *_i32(a,uint32(b)+20)
if ap<aq{i=ap
goto N
}
b0= *_i32(a,uint32(b)+12)
ar=aq
as=b0
goto H
O:a4= *_i32(a,uint32(j)+8)
aa=a4
goto P
Q:k=0
S:v=0
if h==v{d=v
goto f
}
if k<0{d=v
goto f
}
a5= *_i32(a,uint32(h))
if a5<=k{d=v
goto f
}
a6= *_i32(a,uint32(h)+4)
a7= *_i32(a,uint32(a6+k<<2))
d=a7
f:ac=Fn17883(m,d)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if ac==0{goto T
}
a9= *_i32(a,uint32(ac)+108)
ad=a9
U:ba= *_i32(a,uint32(b)+4)
bb=Fn17886(m,d,ba,aZ)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{goto b
}
ae= *_i32(a,uint32(b)+16)
bd= *_i32(a,uint32(b)+28)
if ae<bd{goto V
}
W:bm= *_i32(a,uint32(d)+24)
n=m.T0[bm].(func(*base.Module,int32)int32)(m,ad)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if n==0{goto b
}
bo= *_i32(a,uint32(d)+40)
if bo==0{goto g
}
bp= *_i32(a,uint32(b))
y= *_i32(a,uint32(bp)+4)
if y==0{goto g
}
o=b+32
ag=0
if y==ag{ah=ag
goto X
}
bq=Fn37997(m,y)
a=m.M
ah=bq
X: *_i32(a,uint32(o)+16)= -1
*_i32(a,uint32(o)+12)=ah
*_i32(a,uint32(o)+8)=y
*_i32(a,uint32(o)+4)=4
*_i32(a,uint32(o))=8908572
*_i32(a,uint32(J)+16)=0
av=0
*_i64(a,uint32(J)+8)=av
*_i64(a,uint32(J))=av
br= *_i32(a,uint32(d)+40)
bs=m.T0[br].(func(*base.Module,int32,int32)int32)(m,n,b+32)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{goto g
}
bu= *_i32(a,uint32(d)+28)
m.T0[bu].(func(*base.Module,int32))(m,n)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
b:ao=k+1
if ao!=aY{k=ao
goto S
}
goto R
T:ad=0
goto U
V:l=ae
Y:be= *_i32(a,uint32(b))
O= *_i32(a,uint32(be)+12)
w=0
if O==w{x=w
goto h
}
if l<0{x=w
goto h
}
bf= *_i32(a,uint32(O))
if bf<=l{x=w
goto h
}
bg= *_i32(a,uint32(O)+4)
bh= *_i32(a,uint32(bg+l<<2))
x=bh
h:bi= *_i32(a,uint32(d)+12)
bj= *_i32(a,uint32(x))
bk= *_i32(a,uint32(bj)+12)
if bi==bk{goto b
}
af=l+1
bl= *_i32(a,uint32(b)+28)
if af<bl{l=af
goto Y
}
goto W
g:c=Fn17869(m,d,n)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if c==0{goto Z
}
bz= *_i32(a,uint32(b)+12)
switch bz{case 0:goto aa
case 1:goto ab
default:}
l:bQ= *_i32(a,uint32(b))
bR=Fn17872(m,bQ,c)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{goto ac
}
bY= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=bY+1
goto b
Z:bx= *_i32(a,uint32(d)+28)
m.T0[bx].(func(*base.Module,int32))(m,n)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
i: *_i32(a,uint32(c))=0
Fn18829(m,c,9133673,324)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto b
ab:bI= *_i32(a,uint32(c)+8)
bJ=Fn17886(m,d,bI,c+16)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto l
}
ak= *_i32(a,uint32(c))
if ak!=0{goto ad
}
al=0
ae: *_i32(a,uint32(c)+4)=0
Fn17881(m,al)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto i
aa:bA= *_i32(a,uint32(c)+8)
bB=Fn17886(m,d,bA,c+16)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=0{goto l
}
ai= *_i32(a,uint32(c))
if ai!=0{goto af
}
aj=0
ag: *_i32(a,uint32(c)+4)=0
Fn17881(m,aj)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto i
af:bD= *_i32(a,uint32(c)+4)
bE= *_i32(a,uint32(ai)+28)
m.T0[bE].(func(*base.Module,int32))(m,bD)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(c))
aj=bG
goto ag
ad:bL= *_i32(a,uint32(c)+4)
bM= *_i32(a,uint32(ak)+28)
m.T0[bM].(func(*base.Module,int32))(m,bL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(c))
al=bO
goto ae
ac:am= *_i32(a,uint32(c))
if am!=0{goto ah
}
an=0
ai: *_i32(a,uint32(c)+4)=0
Fn17881(m,an)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto i
ah:bT= *_i32(a,uint32(c)+4)
bU= *_i32(a,uint32(am)+28)
m.T0[bU].(func(*base.Module,int32))(m,bT)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(c))
an=bW
goto ai
I:if uint32(K)<10{t=Q
K=K+1
goto E
}
goto J
K: *_i32(a,uint32(h)+24)=11251
goto L
}
func Fn18301(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB int32
var aC,aD,aE,aF,aG,aH,aI,aJ,c,d,e,f,aK,aL,aM,aN int32
var aO,aP,aQ,aR,aS,aT,g,h,i,j,k,l,n,o,p,q int32
var r,s,t,u,v,w,x,y,z,A,B,b,C,D,E,F int32
var G,H,I,J,K,L,N,O,P,Q,R,S,T,U,V int32
W= *_i32(a,uint32(l1))
X= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0))=W+X
Y= *_i32(a,uint32(l1)+4)
Z= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+4)=Y+Z
aa= *_i32(a,uint32(l1)+8)
ab= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+8)=aa+ab
ac= *_i32(a,uint32(l1)+12)
ad= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+12)=ac+ad
ae= *_i32(a,uint32(l1)+16)
af= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l0)+16)=ae+af
ag= *_i32(a,uint32(l1)+20)
ah= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+20)=ag+ah
ai= *_i32(a,uint32(l1)+24)
aj= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+24)=ai+aj
ak= *_i32(a,uint32(l1)+28)
al= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(l0)+28)=ak+al
am= *_i32(a,uint32(l1)+32)
an= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l0)+32)=am+an
ao= *_i32(a,uint32(l1)+36)
ap= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l0)+36)=ao+ap
aq= *_i32(a,uint32(l1)+40)
ar= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+40)=aq-ar
as= *_i32(a,uint32(l1)+44)
at= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+44)=as-at
au= *_i32(a,uint32(l1)+48)
av= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+48)=au-av
aw= *_i32(a,uint32(l1)+52)
ax= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+52)=aw-ax
ay= *_i32(a,uint32(l1)+56)
az= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+56)=ay-az
aA= *_i32(a,uint32(l1)+60)
aB= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+60)=aA-aB
aC= *_i32(a,uint32(l1)+64)
aD= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+64)=aC-aD
aE= *_i32(a,uint32(l1)+68)
aF= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+68)=aE-aF
aG= *_i32(a,uint32(l1)+72)
aH= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+72)=aG-aH
aI= *_i32(a,uint32(l1)+76)
aJ= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+76)=aI-aJ
c=80
Fn18302(m,l0+c,l0,l2)
a=m.M
d=40
e=l0+d
Fn18302(m,e,e,l2+d)
a=m.M
f=120
Fn18302(m,l0+f,l2+c,l1+f)
a=m.M
aK= *_i32(a,uint32(l1)+116)
aL= *_i32(a,uint32(l1)+112)
aM= *_i32(a,uint32(l1)+108)
aN= *_i32(a,uint32(l1)+104)
aO= *_i32(a,uint32(l1)+100)
aP= *_i32(a,uint32(l1)+96)
aQ= *_i32(a,uint32(l1)+92)
aR= *_i32(a,uint32(l1)+88)
aS= *_i32(a,uint32(l1)+84)
aT= *_i32(a,uint32(l1)+80)
g= *_i32(a,uint32(l0)+80)
h= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0))=g-h
i= *_i32(a,uint32(l0)+84)
j= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+4)=i-j
k= *_i32(a,uint32(l0)+88)
l= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+8)=k-l
n= *_i32(a,uint32(l0)+92)
o= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+12)=n-o
p= *_i32(a,uint32(l0)+96)
q= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+16)=p-q
r= *_i32(a,uint32(l0)+100)
s= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+20)=r-s
t= *_i32(a,uint32(l0)+104)
u= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+24)=t-u
v= *_i32(a,uint32(l0)+108)
w= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+28)=v-w
x= *_i32(a,uint32(l0)+112)
y= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+32)=x-y
z= *_i32(a,uint32(l0)+76)
A= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+72)=x+y
*_i32(a,uint32(l0)+68)=v+w
*_i32(a,uint32(l0)+64)=t+u
*_i32(a,uint32(l0)+60)=r+s
*_i32(a,uint32(l0)+56)=p+q
*_i32(a,uint32(l0)+52)=n+o
*_i32(a,uint32(l0)+48)=k+l
*_i32(a,uint32(l0)+44)=i+j
*_i32(a,uint32(l0)+40)=g+h
*_i32(a,uint32(l0)+76)=z+A
*_i32(a,uint32(l0)+36)=A-z
B= *_i32(a,uint32(l0)+120)
b=1
C=aT<<(uint(b)%32)
*_i32(a,uint32(l0)+80)=B+C
D= *_i32(a,uint32(l0)+124)
E=aS<<(uint(b)%32)
*_i32(a,uint32(l0)+84)=D+E
F= *_i32(a,uint32(l0)+128)
G=aR<<(uint(b)%32)
*_i32(a,uint32(l0)+88)=F+G
H= *_i32(a,uint32(l0)+132)
I=aQ<<(uint(b)%32)
*_i32(a,uint32(l0)+92)=H+I
J= *_i32(a,uint32(l0)+136)
K=aP<<(uint(b)%32)
*_i32(a,uint32(l0)+96)=J+K
L= *_i32(a,uint32(l0)+140)
N=aO<<(uint(b)%32)
*_i32(a,uint32(l0)+100)=L+N
O= *_i32(a,uint32(l0)+144)
P=aN<<(uint(b)%32)
*_i32(a,uint32(l0)+104)=O+P
Q= *_i32(a,uint32(l0)+148)
R=aM<<(uint(b)%32)
*_i32(a,uint32(l0)+108)=Q+R
S= *_i32(a,uint32(l0)+152)
T=aL<<(uint(b)%32)
*_i32(a,uint32(l0)+112)=S+T
*_i32(a,uint32(l0)+120)=C-B
*_i32(a,uint32(l0)+124)=E-D
*_i32(a,uint32(l0)+128)=G-F
*_i32(a,uint32(l0)+132)=I-H
*_i32(a,uint32(l0)+136)=K-J
*_i32(a,uint32(l0)+140)=N-L
*_i32(a,uint32(l0)+144)=P-O
*_i32(a,uint32(l0)+148)=R-Q
*_i32(a,uint32(l0)+152)=T-S
U=aK<<(uint(b)%32)
V= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(l0)+156)=U-V
*_i32(a,uint32(l0)+116)=U+V
return
}
func Fn18700(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,P,b,Q,R,S,t,T,U,V,W,X,Y,u,Z,aa int32
var l,ab,ac,ad,v,ae,af,h,ag,ah,ai,w,aj,ak,x,y int32
var k,z,al,am,A,an,ao,ap,aq,ar,as,B,at,au,av,c int32
var aw,ax,ay,C,az,D,aA,aB,E,F,g,aC,G,aD,H,aE int32
var I,J,aF,aG,K,aH,aI,i,aJ,aK,aL,aM,aN,aO,n,aP int32
var L,o,aQ,p,aR,aS,aT,N,q,aU,aV,aW,aX,O,r,aY int32
var aZ,a0,a1,f,a2,a3,s,a4,j,a5,a6,a7,d int32
e=0
P=m.G0
b=P-1040
m.G0=b
Q= *_i32(a,uint32(l0)+72)
if Q!=0{goto g
}
U=int32(*_u16(a,uint32(l0)+12))
V=Fn18702(m,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto h
}
aa=int32(*_u16(a,uint32(l0)+16))
l=Fn18704(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if l==0{goto i
}
af=int32(*_u16(a,uint32(l0)+14))
h=Fn18703(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if h==0{goto j
}
ak= *_i32(a,uint32(h)+4)
x=512
base.MemoryFill(m,b+528,int32(0),x)
y= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(b)+528)=uint8(y)
k= *_i32(a,uint32(h)+8)
z=k<<1
if uint32(x)<=uint32(z){goto k
}
switch y-1{case 0,2:goto l
default:}
m:au= *_i32(a,uint32(l0))
av= *_i32(a,uint32(l0)+4)
c=Fn18708(m,9286569,ak,au,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if c==0{goto n
}
D= *_i32(a,uint32(l0)+80)
aA= *_i32(a,uint32(l0)+84)
if aA!=0{goto o
}
E=0
p:F=int32(*_u16(a,uint32(l0)+12))
g=8
aC=F<<(uint(g)%32)|int32(uint32(F)>>(uint(g)%32))
*_u16(a,uint32(b)+10)=uint16(aC)
G=int32(*_u16(a,uint32(l0)+14))
aD=G<<(uint(g)%32)|int32(uint32(G)>>(uint(g)%32))
*_u16(a,uint32(b)+12)=uint16(aD)
H=int32(*_u16(a,uint32(l0)+16))
aE=H<<(uint(g)%32)|int32(uint32(H)>>(uint(g)%32))
*_u16(a,uint32(b)+14)=uint16(aE)
I=b+528|1
J=0
aF=Fn18706(m,c,I,k,J,J,24243756,b+10,6,24243761,D,E)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=1{f=727
goto c
}
K=0
aH=Fn18706(m,c,I+k,k,K,K,24243756,b+10,6,24243773,l1,l2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=1{f=736
goto c
}
i= *_i32(a,uint32(h)+8)
if 512<uint32(i){f=742
goto c
}
aJ= *_i32(a,uint32(l0)+48)
aK= *_i32(a,uint32(l0)+52)
aL= *_i32(a,uint32(l0)+84)
aM= *_i32(a,uint32(l0)+88)
aN=Fn18706(m,c,b+16,i,aJ,aK,24243756,b+10,6,24243783,aL,aM)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=1{f=752
goto c
}
n=z|1
aP=int32(*_u16(a,uint32(l0)+16))
if aP==65535{goto e
}
L= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l0)+68)=L
o=Fn18826(m,L,9131902,758)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l0)+64)=o
p=0
if o==p{j=p
goto d
}
aR= *_i32(a,uint32(l0)+68)
aS=Fn18707(m,c,o,aR,b+16,i,24243756,b+10,6,24243790,b+528,n)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=1{f=767
goto c
}
N= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l0)+60)=N
q=Fn18826(m,N,9131902,771)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l0)+56)=q
if q==0{j=p
goto d
}
aV= *_i32(a,uint32(l0)+60)
aW=Fn18707(m,c,q,aV,b+16,i,24243756,b+10,6,24243801,b+528,n)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==1{goto e
}
f=780
c:Fn17928(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn17929(m,9131902,f,8949362)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
s=0
Fn17930(m,15,786691,s,s)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
j=s
d:Fn18832(m,b+528,512)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn18832(m,b+16,512)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn18402(m,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
d=j
b:m.G0=b+1040
return d
g:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9131902,672,8949362)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
t=0
Fn17930(m,15,786689,t,t)
a=m.M
T=m.ExcPending
if T==0{d=e
goto b
}
a:return 0
h:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9131902,676,8949362)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
u=0
Fn17930(m,15,786691,u,u)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=e
goto b
i:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9131902,681,8949362)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
v=0
Fn17930(m,15,786691,v,v)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d=e
goto b
j:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9131902,686,8949362)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
w=0
Fn17930(m,15,786691,w,w)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=e
goto b
k:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9131902,696,8949362)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
A=0
Fn17930(m,15,786691,A,A)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=e
goto b
l:ao= *_i32(a,uint32(l0)+84)
if ao==0{goto f
}
ap= *_i32(a,uint32(l0)+88)
if ap==0{goto f
}
aq= *_i32(a,uint32(l0)+80)
if aq!=0{goto m
}
f:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9131902,703,8949362)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
B=0
Fn17930(m,15,524550,B,B)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=e
goto b
n:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9131902,709,8949362)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
C=0
Fn17930(m,15,786691,C,C)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
d=e
goto b
o:aB=Fn37997(m,D)
a=m.M
E=aB
goto p
e:O= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+76)=O
r=Fn18826(m,O,9131902,785)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(l0)+72)=r
if r==0{goto q
}
aZ= *_i32(a,uint32(l0)+76)
a0=Fn18707(m,c,r,aZ,b+16,i,24243756,b+10,6,24243805,b+528,n)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==1{j=1
goto d
}
f=794
goto c
q:j=0
goto d
}
func Fn19896(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,aL,l,W,X,aM,aN,Y,aO,aP,aQ,Z,aR,n,aa,aS int32
var aT,aU,aV,C,aW,ab,ac,ad,aX,aY,ae,aZ,D,af,a0,c int32
var a1,a2,a3,ag,a4,q,h,a5,a6,a7,ah,a8,a9,ba,bb,bc int32
var ai,bd,E,be,bf,bg,bh,bi,bj,bk,r,bl,aj,bm,bn,bo int32
var ak,bp,bq,br,i,bs,bt,g,b,bu,al,bv,bw,am,bx,by int32
var s,bz,bA,an,bB,t,bC,bD,bE,F,o,p,u,bF,bG,bH int32
var v,w,ao,ap,G,bI,aq,bJ,bK,bL,ar,H,as,I,J,K int32
var bM,at,bN,bO,au,bP,bQ,x,av,L,N,O,bR,aw,bS,bT int32
var ax,bU,bV,P,Q,ay,az,aA,R,bW,aB,bX,bY,bZ,aC,aD int32
var y,z,b0,b1,b2,j,b3,aE,S,b4,b5,b6,T,aF,b7,b8 int32
var b9,ca,cb,cc,cd,U,aG,ce,cf,cg,aH,ch,aI,ci,aJ,V int32
var A,cj,ck,cl,B,cm,cn,co,cp,aK,cq,d,e,f,cr,cs int32
_,_=bh,bj
k=0
aL=m.G0
l=aL-16
m.G0=l
*_i32(a,uint32(l)+12)=k
W=l0+4
X=Fn19897(m,l1,W)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if X==0{goto q
}
n=X
r:aa=Fn19828(m,n)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aa==0{goto s
}
aT= *_i32(a,uint32(l0)+32)
aU= *_i32(a,uint32(n)+216)
aV= *_i32(a,uint32(n)+220)
C=Fn17552(m,24337220,l0+24,aT,l0,0,aa,aU,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if 0<C{D=C
goto t
}
ab=92
ac=C
ad=117
u:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9118491,ab,8410595)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
ae=0
Fn17930(m,39,ad,ae,ae)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
D=ac
t:if D<=0{goto v
}
af= -1
a0= *_i32(a,uint32(l0)+36)
c=Fn19434(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if c==0{goto w
}
a2=Fn19825(m,c,l1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{d=af
e=k
f=c
goto b
}
ag=l+12
a4=m.G0
q=a4-16
m.G0=q
h=Fn19919(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if h==0{goto x
}
a9=Fn19921(m,h,l2,n,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{goto y
}
E= *_i32(a,uint32(h)+20)
if E==0{goto z
}
be=Fn19840(m,n,369,-1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if 0<=be{goto A
}
B:bh=Fn19916(m,h,8)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=Fn19917(m,h,0,7)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
r=Fn19905(m,h)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if r<=0{goto C
}
if ag==0{i=r
goto c
}
bq=Fn19915(m,h)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(ag))=bq
i=r
c:Fn19920(m,h)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
m.G0=q+16
if i<=0{goto D
}
g= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l)+12)
if b==0{goto E
}
bu= *_i32(a,uint32(b))
al=bu
F:if al<=0{goto G
}
if g==0{goto H
}
by= *_i32(a,uint32(g))
s=by
I:if s<=0{goto J
}
t=0
if g==t{F=t
goto g
}
bC= *_i32(a,uint32(g))
if bC<=t{F=t
goto g
}
bD= *_i32(a,uint32(g)+4)
bE= *_i32(a,uint32(bD+0))
F=bE
g:o= *_i32(a,uint32(F))
if s==1{y=o
goto h
}
p=1
K:u=0
if g==u{v=u
goto d
}
if p<0{v=u
goto d
}
bF= *_i32(a,uint32(g))
if bF<=p{v=u
goto d
}
bG= *_i32(a,uint32(g)+4)
bH= *_i32(a,uint32(bG+p<<2))
v=bH
d:w= *_i32(a,uint32(v))
ao= *_i32(a,uint32(o))
ap= *_i32(a,uint32(w))
G= *_i32(a,uint32(ao)+12)
bI= *_i32(a,uint32(ap)+12)
aq=G-bI
if aq!=0{goto L
}
if G==0{goto M
}
bJ= *_i32(a,uint32(ao)+16)
bK= *_i32(a,uint32(ap)+16)
bL=Fn37983(m,bJ,bK,G)
a=m.M
ar=bL
N:H=ar
O:if H!=0{Q=H
goto i
}
as=8
I=o+as
J=w+as
K= *_i32(a,uint32(I))
bM= *_i32(a,uint32(J))
at=K-bM
if at!=0{x=at
goto j
}
if K!=0{goto P
}
Q:bP= *_i32(a,uint32(I)+4)
bQ= *_i32(a,uint32(J)+4)
x=bP-bQ
j:if x!=0{Q=x
goto i
}
av=24
L=o+av
N=w+av
O= *_i32(a,uint32(L))
bR= *_i32(a,uint32(N))
aw=O-bR
if aw!=0{P=aw
goto k
}
if O!=0{goto R
}
S:bU= *_i32(a,uint32(L)+4)
bV= *_i32(a,uint32(N)+4)
P=bU-bV
k:Q=P
i:if Q==0{goto T
}
az= *_i32(a,uint32(o))
aA= *_i32(a,uint32(w))
R= *_i32(a,uint32(aA)+12)
bW= *_i32(a,uint32(az)+12)
aB=R-bW
if aB!=0{goto U
}
if R==0{goto V
}
bX= *_i32(a,uint32(aA)+16)
bY= *_i32(a,uint32(az)+16)
bZ=Fn37983(m,bX,bY,R)
a=m.M
aC=bZ
W:aD=aC
X:if aD==0{goto e
}
y=0
h:z=0
if b==z{j=z
goto l
}
b0= *_i32(a,uint32(b))
if b0<=z{j=z
goto l
}
b1= *_i32(a,uint32(b)+4)
b2= *_i32(a,uint32(b1+0))
j=b2
l:if b==0{goto Y
}
b3= *_i32(a,uint32(b))
aE=b3
Z:if aE<2{goto m
}
S=0
if b==S{T=S
goto n
}
b4= *_i32(a,uint32(b))
if b4<=1{T=S
goto n
}
b5= *_i32(a,uint32(b)+4)
b6= *_i32(a,uint32(b5+4))
T=b6
n:aF=Fn19898(m,T,y,g)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if aF<0{goto aa
}
if aF==0{goto m
}
b8=Fn19724(m,j)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if b8&4==0{goto o
}
ca=Fn19715(m,j)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca==0{U=0
goto p
}
cc=int32(*_u8(a,uint32(j)+132))
if cc&4==0{U= -1
goto p
}
cd= *_i32(a,uint32(j)+140)
U=cd
p:if U&32==0{goto o
}
d=1
e=b
f=c
b:Fn19522(m,e)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn19439(m,f)
a=m.M
cs=m.ExcPending
if cs==0{m.G0=l+16
return d
}
a:return 0
q:aN= *_i32(a,uint32(l0)+36)
Y=Fn19897(m,aN,W)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if Y!=0{n=Y
goto r
}
Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9118491,107,8410849)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Z=0
Fn17930(m,39,118,Z,Z)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=k
e=k
f=0
goto b
s:ab=84
ac= -1
ad=130
goto u
v:d=D
e=k
f=0
goto b
w:d=af
e=k
f=0
goto b
x:Fn17928(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn17929(m,9118491,39,8662770)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ah=0
Fn17930(m,39,524299,ah,ah)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
i= -1
goto c
y:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9118491,43,8662770)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ai=0
Fn17930(m,39,524299,ai,ai)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
i= -1
goto c
z:i= -1
goto c
A:bg= *_i32(a,uint32(E)+20)
*_i32(a,uint32(E)+20)=bg& -5
goto B
C:aj= *_i32(a,uint32(h)+100)
Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9118491,64,8662770)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if uint32(aj)<=103{goto ab
}
ak=8646597
ac: *_i32(a,uint32(q))=ak
Fn17930(m,39,101,8623306,q)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
i=r
goto c
ab:bo= *_i32(a,uint32(aj<<2)+uint32(_consts[94]))
ak=bo
goto ac
D:bt= *_i32(a,uint32(l)+12)
d=i
e=bt
f=c
goto b
E:al= -1
goto F
G:Fn17928(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn17929(m,9118491,229,8655256)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
am=0
Fn17930(m,39,105,am,am)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
d= -1
e=b
f=c
goto b
H:s= -1
goto I
J:Fn17928(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17929(m,9118491,273,8600195)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
an=0
Fn17930(m,39,111,an,an)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
d= -1
e=b
f=c
goto b
e:aI=0
if b==aI{goto ad
}
ci= *_i32(a,uint32(b))
aJ=ci
ae:V=aJ-1
A=0
if b==A{B=A
goto f
}
if V<0{B=A
goto f
}
cj= *_i32(a,uint32(b))
if cj<=V{B=A
goto f
}
ck= *_i32(a,uint32(b)+4)
cl= *_i32(a,uint32(ck+V<<2))
B=cl
f:cm=Fn19880(m,B,180,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm==1{goto af
}
Fn17928(m)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
Fn17929(m,9118491,149,8410849)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
aK=0
Fn17930(m,39,112,aK,aK)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
d=aI
e=b
f=c
goto b
L:ar=aq
goto N
M:H=0
goto O
P:bN= *_i32(a,uint32(I)+8)
bO= *_i32(a,uint32(J)+8)
au=Fn37983(m,bN,bO,K)
a=m.M
if au!=0{x=au
goto j
}
goto Q
R:bS= *_i32(a,uint32(L)+8)
bT= *_i32(a,uint32(N)+8)
ax=Fn37983(m,bS,bT,O)
a=m.M
if ax!=0{P=ax
goto k
}
goto S
T:ay=p+1
if ay!=s{p=ay
goto K
}
y=o
goto h
U:aC=aB
goto W
V:aD=0
goto X
o:Fn17928(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn17929(m,9118491,368,9040254)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aH=0
Fn17930(m,39,103,aH,aH)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto e
m:aG=Fn19898(m,j,y,g)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if aG==0{goto e
}
d=aG
e=b
f=c
goto b
Y:aE= -1
goto Z
aa:d= -1
e=b
f=c
goto b
ad:aJ= -1
goto ae
af:d=1
e=b
f=c
goto b
}
func Fn20894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var e,u,J,K,v,i,aB,L,aC,N,aD,aE,aF,aG,aH,b int32
var w,aI,d,aJ,k,aK,aL,aM,f,O,P,h,c,Q,R,S int32
var l,aN,g,aO,T,U,aP,V,aQ,W,aR,aS,X,aT,aU,Y int32
var Z,aa,ab,ac,x,n,ad,y,ae,aV,aW,af,o,z,ag,A int32
var p,aX,aY,aZ,a0,B,C,ah,ai,D,aj,a1,ak,al,q,E int32
var F,G,a2,a3,a4,r,a5,am,an,ao,a6,a7,ap,a8,a9,ba int32
var bb,bc,bd,aq,ar,be,as,bf,bg,bh,bi,s,bj,bk,bl,bm int32
var at,au,bn,bo,t,av,aw,H,I,bp,ax,bq,br,bs,ay,az int32
var bt,bu,bv,aA,j int32
e=0
u= *_i32(a,uint32(l0))
J= *_i32(a,uint32(u)+144)
K= *_i32(a,uint32(J)+24)
v= *_i32(a,uint32(J)+12)
i= *_i32(a,uint32(u)+148)
aB= *_i32(a,uint32(i)+24)
L= *_i32(a,uint32(i)+32)
aC= *_i32(a,uint32(u)+152)
N= *_i32(a,uint32(aC)+24)
aD= *_i32(a,uint32(i)+8)
m.T0[aD].(func(*base.Module,int32,int32))(m,l5,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(i)+12)
m.T0[aF].(func(*base.Module,int32,int32))(m,l5,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=m.G0
b=aH-2288
m.G0=b
w= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(w)+144)
d= *_i32(a,uint32(aI)+12)
*_i32(a,uint32(b)+32)=0
aJ= *_i32(a,uint32(w)+152)
k= *_i32(a,uint32(w)+148)
aK= *_i32(a,uint32(k)+20)
aL=Fn18862(m,b+36,b- -64,2144)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto e
}
au=e
f:m.G0=b+2288
if au==0{j=e
goto b
}
bn= *_i32(a,uint32(i)+8)
m.T0[bn].(func(*base.Module,int32,int32))(m,l5,2)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if K!=0{goto g
}
h:j=1
b:return j
a:return 0
e:f=d<<1
O=0
if d==O{q=O
goto c
}
P=d&3
if 4<=uint32(d){goto i
}
ab=l3
ac=b+2208
j:x=ab
n=ac
ad=P
k:y=1
ae=int32(*_u8(a,uint32(x)))
aV=ae&15
*_u8(a,uint32(n+y))=uint8(aV)
aW=int32(uint32(ae)>>4)
*_u8(a,uint32(n))=uint8(aW)
af=ad-y
if af!=0{x=x+y
n=n+2
ad=af
goto k
}
l:o=0
if f==o{q=o
goto c
}
z=0
if 4<=uint32(f){goto m
}
ah=o
ai=z
n:D=z
aj=ah
o:a1=int32(*_u8(a,uint32(D+(b+2208+ai))))
ak=aj+a1
al=D+1
if al!=2{D=al
aj=ak
goto o
}
q=ak
c:E=b+2208+f
F=15
G=f*F-q
a2=G&F
*_u8(a,uint32(E)+2)=uint8(a2)
a3=int32(uint32(G&240)>>4)
*_u8(a,uint32(E)+1)=uint8(a3)
a4=int32(uint32(G)>>8)&F
*_u8(a,uint32(E))=uint8(a4)
r=e
p:m.T0[aK].(func(*base.Module,int32,int32))(m,l5,r)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
am= *_i32(a,uint32(l2)+8)
if uint32(am)<uint32(d){goto q
}
*_i32(a,uint32(l2)+8)=am-d
an= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=an+d
ao=int32(*_u8(a,uint32(b+2208+r)))
a6=Fn20892(m,l0,an,ao,(15-ao)&255,l4,l5,b+36)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=0{goto r
}
s=0
d:bj=Fn18868(m,b+36)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn18832(m,b- -64,2144)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn18832(m,b+2208,67)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bj!=0{goto s
}
at=0
t:au=at
goto f
i:h=l3
c=b+2208
Q=d& -4
u:R=1
S=int32(*_u8(a,uint32(h)))
l=15
aN=S&l
*_u8(a,uint32(c+R))=uint8(aN)
g=4
aO=int32(uint32(S)>>(uint(g)%32))
*_u8(a,uint32(c))=uint8(aO)
T=3
U=int32(*_u8(a,uint32(h+R)))
aP=U&l
*_u8(a,uint32(c+T))=uint8(aP)
V=2
aQ=int32(uint32(U)>>(uint(g)%32))
*_u8(a,uint32(c+V))=uint8(aQ)
W=int32(*_u8(a,uint32(h+V)))
aR=W&l
*_u8(a,uint32(c+5))=uint8(aR)
aS=int32(uint32(W)>>(uint(g)%32))
*_u8(a,uint32(c+g))=uint8(aS)
X=int32(*_u8(a,uint32(h+T)))
aT=X&l
*_u8(a,uint32(c+7))=uint8(aT)
aU=int32(uint32(X)>>(uint(g)%32))
*_u8(a,uint32(c+6))=uint8(aU)
Y=h+g
Z=c+8
aa=Q-g
if aa!=0{h=Y
c=Z
Q=aa
goto u
}
if P==0{goto l
}
ab=Y
ac=Z
goto j
m:ag=o
A=z
v:p=b+2208+A
aX=int32(*_u8(a,uint32(p)))
aY=int32(*_u8(a,uint32(p+1)))
aZ=int32(*_u8(a,uint32(p+2)))
a0=int32(*_u8(a,uint32(p+3)))
B=ag+aX+aY+aZ+a0
C=A+4
if f&-4!=C{ag=B
A=C
goto v
}
if f&2==0{q=B
goto c
}
ah=B
ai=C
goto n
w:a8= *_i32(a,uint32(k)+40)
m.T0[a8].(func(*base.Module,int32,int32))(m,b,l5)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(k)+8)
m.T0[ba].(func(*base.Module,int32,int32))(m,b,1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(k)+16)
m.T0[bc].(func(*base.Module,int32,int32))(m,b,l5)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
aq=0
ar=b+32
if ar==aq{goto x
}
be= *_i32(a,uint32(b+36)+12)
*_i32(a,uint32(ar))=be
as=1
y:if as==0{s=aq
goto d
}
bf= *_i32(a,uint32(b)+32)
bg= *_i32(a,uint32(aJ)+28)
bh=m.T0[bg].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l4,b,b- -64,bf,l6,32)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
s=bh
goto d
q:s=0
goto d
r:ap=r+1
if f+3==ap{goto w
}
r=ap
goto p
x:as=0
goto y
s:at=s
goto t
g:t=l1
av=0
z:aw= *_i32(a,uint32(l2)+8)
if uint32(aw)<uint32(v){j=e
goto b
}
*_i32(a,uint32(l2)+8)=aw-v
H= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=H+v
I=av+1
m.T0[aB].(func(*base.Module,int32,int32))(m,l5,I)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if t&1==0{goto A
}
ay=1
az=int32(uint32(t-ay)>>(uint(ay)%32))
m.T0[L].(func(*base.Module,int32,int32))(m,l5,az)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l4,l5,H,l6,l6,32)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{j=e
goto b
}
aA=az
B:if I!=K{t=aA
av=I
goto z
}
goto h
A:ax=int32(uint32(t)>>1)
m.T0[L].(func(*base.Module,int32,int32))(m,l5,ax)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l4,l5,l6,H,l6,32)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{aA=ax
goto B
}
j=e
goto b
}
func Fn21317(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,bh,ay,bi,d,e,bj,az,bk,bl,bm,bn,bo,bp,aA,bq int32
var br,aB,bs,bt,aC,aD,bu,bv,s,bw,l,aE,w,N,bx,aF int32
var by,aG,c,aH,aI,bz,aJ,bA,bB,bC,bD,bE,x,b,bF,bG int32
var aK,aL,bH,O,aM,n,bI,aN,aO,aP,aQ,bJ,bK,f,aR,P int32
var t,y,Q,bL,bM,bN,bO,u,bP,aS,aT,R,aU,bQ,o,aV int32
var bR,S,aW,p,bS,aX,T,U,V,aY,h,z,A,aZ,a0,W int32
var X,a1,bT,Y,a2,Z,a3,bU,aa,ab,ac,a4,i,B,C,a5 int32
var a6,ad,ae,a7,bV,bW,q,D,af,bX,E,bY,g,F,G,ag int32
var bZ,b0,b1,b2,b3,r,b4,b5,b6,ah,a8,ai,b7,H,a9,aj int32
var ak,al,ba,j,I,J,bb,bc,am,an,bd,b8,K,ao,b9,ca int32
var cb,cc,cd,be,bf,ce,cf,cg,ch,ci,k,cj,bg,ck,v int32
var cl,cm,cn,co,cp,cq,cr,cs,ap,aq,ar,as,at,au,ct,cu int64
var cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,av,aw,ax,cF,cG,cH int64
var cI int64
L=0
bh= *_i32(a,uint32(l2))
ay= *_i32(a,uint32(l2)+40)
bi=m.G0
d=bi-96
m.G0=d
e= *_i32(a,uint32(l0))
bj= *_i32(a,uint32(e)+32)
az=bj-1454
if 2<uint32(az){v=L
goto c
}
bk= *_i32(a,uint32(l0)+40)
if bk==0{goto o
}
aA= *_i32(a,uint32(l0)+48)
bq= *_i32(a,uint32(az<<2)+uint32(_consts[95]))
if ay!=0{goto p
}
br= *_i32(a,uint32(l0)+52)
aB=0
bs=Fn22821(m,bh,8543167,aB)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aC=int32(uint32(br)>>3)&base.B2i32(aA!=aB)
aD=bs
q:bu= *_i32(a,uint32(e))
bv= *_i32(a,uint32(bq)+4)
s=Fn21467(m,bu,bv,8452211,aD)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if s==0{v=L
goto c
}
l= *_i32(a,uint32(s))
aE=0
if(base.B2i32(l==aE)|aC)&1==aE{goto r
}
if l==0{goto d
}
by= *_i32(a,uint32(l)+24)
aG=64
if by|aG!=aG{goto d
}
c=l
aH=l+24
s:aI= *_i32(a,uint32(c)+36)
if aI!=0{goto t
}
u:aJ= *_i32(a,uint32(c)+44)
if aJ==0{goto f
}
bA= *_i32(a,uint32(e)+12)
if aJ==bA{goto f
}
d:Fn17928(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn17929(m,9123640,479,8411701)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(e))
*_i32(a,uint32(d)+16)=bD
Fn17930(m,57,246,8543421,d+16)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
k=0
b:Fn18829(m,s,9123640,557)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
bg=k
v:Fn18829(m,bg,9123640,559)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
v=0
c:m.G0=d+96
return v
o:Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9123640,452,8411701)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l0))
bo= *_i32(a,uint32(bn))
*_i32(a,uint32(d))=bo
Fn17930(m,57,221,8954371,d)
a=m.M
bp=m.ExcPending
if bp==0{v=L
goto c
}
a:return 0
p:aC=base.B2i32(aA!=0)
aD=ay
goto q
f:x= *_i32(a,uint32(c)+4)
if l1==0{goto w
}
b=Fn18826(m,x,9123640,491)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if b==0{goto x
}
bG= *_i32(a,uint32(c)+8)
switch bG{case 0:goto y
default:case 2:goto z
case 4:n=b
goto e
}
Fn17928(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn17929(m,9123640,504,8411701)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(e))
*_i32(a,uint32(d)+32)=ch
Fn17930(m,57,786691,8415159,d+32)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
k=b
goto b
r:w=l
N=s+8
A:bx= *_i32(a,uint32(w)+24)
if bx==0{c=w
aH=w+24
goto s
}
aF= *_i32(a,uint32(N))
if aF!=0{w=aF
N=N+8
goto A
}
goto d
t:bz= *_i32(a,uint32(e)+4)
if aI!=bz{goto d
}
goto u
g:Fn18829(m,s,9123640,557)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if x==0{bg=bf
goto v
}
v=x
goto c
w:bf=0
goto g
x:k=0
goto b
e:bI= *_i32(a,uint32(aH))
if bI!=0{goto B
}
u=n
C:bP= *_i32(a,uint32(c)+36)
if bP!=0{goto D
}
r=u
E:b4= *_i32(a,uint32(c)+44)
if b4!=0{goto F
}
be=r
G:if be!=b+x{k=b
goto b
}
*_i32(a,uint32(l1))=b
bf=b
goto g
y:O= *_i32(a,uint32(c)+12)
aM=8
*_i32(a,uint32(b))=int32(uint32((O^base.I32_rotr(O,int32(16)))&-16711936)>>(uint(aM)%32))^base.I32_rotr(O,aM)
n=b+4
goto e
z:aK=int32(*_u16(a,uint32(c)+12))
aL=8
bH=aK<<(uint(aL)%32)|int32(uint32(aK)>>(uint(aL)%32))
*_u16(a,uint32(b))=uint16(bH)
n=b+2
goto e
B:aN=n+2
aO= *_i32(a,uint32(c)+20)
if aN!=b+aO{goto H
}
aP=int32(*_u16(a,uint32(c)+16))
aQ=8
bJ=aP<<(uint(aQ)%32)|int32(uint32(aP)>>(uint(aQ)%32))
*_u16(a,uint32(n))=uint16(bJ)
bK= *_i32(a,uint32(c)+20)
f=aN
aR=bK
I:if b+aR==f{goto J
}
K:Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9123640,519,8411701)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(e))
*_i32(a,uint32(d)+80)=bN
Fn17930(m,57,786691,8415159,d+80)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
k=b
goto b
H:f=n
aR=aO
goto I
L:u=f- -64
goto C
J:P=0
if l0==P{Q=P
goto h
}
t= *_i32(a,uint32(l0)+48)
if t==0{Q=P
goto h
}
cl= *_i64(a,uint32(t)+24)
*_i64(a,uint32(f)+24)=cl
cm= *_i64(a,uint32(t)+16)
*_i64(a,uint32(f)+16)=cm
cn= *_i64(a,uint32(t)+8)
*_i64(a,uint32(f)+8)=cn
co= *_i64(a,uint32(t))
*_i64(a,uint32(f))=co
y= *_i32(a,uint32(l0)+44)
cp= *_i64(a,uint32(y)+8)
*_i64(a,uint32(f)+40)=cp
cq= *_i64(a,uint32(y)+16)
*_i64(a,uint32(f)+48)=cq
cr= *_i64(a,uint32(y)+24)
*_i64(a,uint32(f)+56)=cr
cs= *_i64(a,uint32(y))
*_i64(a,uint32(f)+32)=cs
Q=1
h:if Q!=0{goto L
}
goto K
D:aS=u+4
aT= *_i32(a,uint32(c)+32)
if aS!=b+aT{goto M
}
R= *_i32(a,uint32(c)+28)
aU=8
*_i32(a,uint32(u))=int32(uint32((R^base.I32_rotr(R,int32(16)))&-16711936)>>(uint(aU)%32))^base.I32_rotr(R,aU)
bQ= *_i32(a,uint32(c)+32)
o=aS
aV=bQ
N:if b+aV==o{goto O
}
P:Fn17928(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn17929(m,9123640,531,8411701)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(e))
*_i32(a,uint32(d)+64)=b1
Fn17930(m,57,786691,8415159,d- -64)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
k=b
goto b
M:o=u
aV=aT
goto N
Q:b3= *_i32(a,uint32(e)+4)
r=o+b3
goto E
O:bR= *_i32(a,uint32(e)+4)
S=0
aW= *_i32(a,uint32(l0)+40)
if aW==S{ag=S
goto i
}
p= *_i32(a,uint32(l0))
bS= *_i32(a,uint32(p)+4)
if bR!=bS{ag=S
goto i
}
aX= *_i32(a,uint32(p)+40)
if 0<aX{goto R
}
bV= *_i32(a,uint32(p)+24)
bW= *_i32(a,uint32(l0)+24)
q=bW
D=o+bV
af=p
j:bX= *_i32(a,uint32(af)+24)
E=D+bX
ct= *_i64(a,uint32(q)+24)
*_i64(a,uint32(E)+24)=ct
cu= *_i64(a,uint32(q)+16)
*_i64(a,uint32(E)+16)=cu
cv= *_i64(a,uint32(q)+8)
*_i64(a,uint32(E)+8)=cv
cw= *_i64(a,uint32(q))
*_i64(a,uint32(E))=cw
bY= *_i32(a,uint32(p)+12)
g=D+bY
F= *_i32(a,uint32(l0)+28)
cx= *_i64(a,uint32(F)+24)
*_i64(a,uint32(g)+24)=cx
cy= *_i64(a,uint32(F)+16)
*_i64(a,uint32(g)+16)=cy
cz= *_i64(a,uint32(F)+8)
*_i64(a,uint32(g)+8)=cz
cA= *_i64(a,uint32(F))
*_i64(a,uint32(g))=cA
G= *_i32(a,uint32(l0)+44)
cB= *_i64(a,uint32(G)+8)
*_i64(a,uint32(g)+40)=cB
cC= *_i64(a,uint32(G)+16)
*_i64(a,uint32(g)+48)=cC
cD= *_i64(a,uint32(G)+24)
*_i64(a,uint32(g)+56)=cD
cE= *_i64(a,uint32(G))
*_i64(a,uint32(g)+32)=cE
ag=1
i:if ag!=0{goto Q
}
goto P
R:T=aW
U=aX
V=o
S:aY=0
h=aY
ap=0
z=V
A=aY
T:aZ=h+12
aq=int64(*_u16(a,uint32(T+A)))
if h<=51{goto U
}
*_i64(a,uint32(z))=aq<<(uint(base.I64_extend_i32_u(h))%64)|ap
a0=z+8
if aZ==64{goto V
}
ar=int64(uint64(aq)>>(uint(base.I64_extend_i32_u(64-h))%64))
W=a0
X=h-52
k:if uint32(A)<510{h=X
ap=ar
z=W
A=A+2
goto T
}
a1=1
if a1<U{T=T+512
U=U-a1
V=V+384
goto S
}
bT= *_i32(a,uint32(p)+24)
Y=o+bT
a2= *_i32(a,uint32(l0)+24)
Z= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(Z)+40)
if a3<=0{q=a2
D=Y
af=Z
goto j
}
bU= *_i32(a,uint32(l0)+32)
aa=bU
ab=a3
ac=Y
W:a4=0
i=a4
as=0
B=ac
C=a4
X:a5=i+12
at=int64(*_u16(a,uint32(aa+C)))
if i<=51{goto Y
}
*_i64(a,uint32(B))=at<<(uint(base.I64_extend_i32_u(i))%64)|as
a6=B+8
if a5==64{goto Z
}
au=int64(uint64(at)>>(uint(base.I64_extend_i32_u(64-i))%64))
ad=a6
ae=i-52
l:if uint32(C)<510{i=ae
as=au
B=ad
C=C+2
goto X
}
a7=1
if a7<ab{aa=aa+512
ab=ab-a7
ac=ac+384
goto W
}
q=a2
D=Y
af=Z
goto j
U:ar=aq<<(uint(base.I64_extend_i32_u(h))%64)|ap
W=z
X=aZ
goto k
V:ar=0
W=a0
X=0
goto k
Y:au=at<<(uint(base.I64_extend_i32_u(i))%64)|as
ad=B
ae=a5
goto l
Z:au=0
ad=a6
ae=0
goto l
F:b5= *_i32(a,uint32(c)+40)
if b+b5==r{goto aa
}
ab:Fn17928(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn17929(m,9123640,543,8411701)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb= *_i32(a,uint32(e))
*_i32(a,uint32(d)+48)=cb
Fn17930(m,57,786691,8415159,d+48)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
k=b
goto b
ac:cd= *_i32(a,uint32(e)+12)
be=r+cd
goto G
aa:b6= *_i32(a,uint32(e)+12)
ah=0
a8= *_i32(a,uint32(l0)+32)
if a8==ah{ao=ah
goto m
}
ai= *_i32(a,uint32(l0))
b7= *_i32(a,uint32(ai)+12)
if b6!=b7{ao=ah
goto m
}
H= *_i32(a,uint32(l0)+24)
a9= *_i32(a,uint32(ai)+40)
if 0<a9{goto ad
}
ae:b8= *_i32(a,uint32(ai)+24)
K=r+b8
cF= *_i64(a,uint32(H)+24)
*_i64(a,uint32(K)+24)=cF
cG= *_i64(a,uint32(H)+16)
*_i64(a,uint32(K)+16)=cG
cH= *_i64(a,uint32(H)+8)
*_i64(a,uint32(K)+8)=cH
cI= *_i64(a,uint32(H))
*_i64(a,uint32(K))=cI
ao=1
m:if ao!=0{goto ac
}
goto ab
ad:aj=a8
ak=a9
al=r
af:ba=0
j=ba
av=0
I=al
J=ba
ag:bb=j+12
aw=int64(*_u16(a,uint32(aj+J)))
if j<=51{goto ah
}
*_i64(a,uint32(I))=aw<<(uint(base.I64_extend_i32_u(j))%64)|av
bc=I+8
if bb==64{goto ai
}
ax=int64(uint64(aw)>>(uint(base.I64_extend_i32_u(64-j))%64))
am=bc
an=j-52
n:if uint32(J)<510{j=an
av=ax
I=am
J=J+2
goto ag
}
bd=1
if bd<ak{aj=aj+512
ak=ak-bd
al=al+384
goto af
}
goto ae
ah:ax=aw<<(uint(base.I64_extend_i32_u(j))%64)|av
am=I
an=bb
goto n
ai:ax=0
am=bc
an=0
goto n
}
func Fn23473(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,F,g,b,k,l,w,n,G,h,o,x,H,I,J,K int32
var i,y,L,p,q,N,O,P,Q,R,S,T,U,V,W,z int32
var X,Y,Z,r,aa,ab,ac,ad,ae,s,af,ag,ah,t,ai,aj int32
var ak,al,u,d,c,am,an,ao,ap,aq,ar,as,at,au,av,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,A,v,aF,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,e int32
var B,C,D,E,j,aW,aX,aY int64
_,_,_,_,_=ag,az,aB,aQ,aS
f=0
F=m.G0
g=F-16
m.G0=g
if l2==f{e=l1
goto c
}
b= *_i32(a,uint32(l0))
if l1==0{goto h
}
k= *_i32(a,uint32(l2))
if k==0{goto h
}
l= *_i32(a,uint32(l1))
if l<=0{p=l
goto d
}
w=l
n=f
l:G= *_i32(a,uint32(l1+12+n*24))
h=0
m:o=int32(*_u8(a,uint32(h+k)))
x=int32(*_u8(a,uint32(h+G)))
if o==x{goto n
}
J=int32(*_u8(a,uint32(o)+uint32(_consts[96])))
K=int32(*_u8(a,uint32(x)+uint32(_consts[96])))
if J!=K{i=w
goto i
}
o:h=h+1
goto m
c:m.G0=g+16
return e
b:am=int32(*_u8(a,uint32(b)+87))
if am!=0{goto p
}
A= *_i32(a,uint32(c))
*_i32(a,uint32(c))=A+1
v=c+A*24
aW= *_i64(a,uint32(l2)+16)
*_i64(a,uint32(v+28))=aW
aX= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(v+20))=aX
aY= *_i64(a,uint32(l2))
*_i64(a,uint32(v+12))=aY
aF= *_i32(a,uint32(b)+356)
if uint32(aF)<=uint32(l2){goto j
}
aG= *_i32(a,uint32(b)+348)
if uint32(aG)<=uint32(l2){goto q
}
aI= *_i32(a,uint32(b)+352)
if uint32(l2)<uint32(aI){goto j
}
aJ= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l2))=aJ
*_i32(a,uint32(b)+336)=l2
e:e=c
goto c
r:if b!=0{goto s
}
V= *(*int32)(unsafe.Add(a,_consts[97]))
if V!=0{goto t
}
aj= *(*int32)(unsafe.Add(a,_consts[98]))
ak=m.T0[aj].(func(*base.Module,int32)int32)(m,36)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
u=ak
u:if u!=0{d=u
goto k
}
c=0
goto b
d:q=p*24+36
N= *_i32(a,uint32(b)+356)
if uint32(N)<=uint32(l1){goto f
}
O= *_i32(a,uint32(b)+348)
if uint32(O)<=uint32(l1){goto v
}
P= *_i32(a,uint32(b)+352)
if uint32(l1)<uint32(P){goto f
}
Q=int32(*_u16(a,uint32(b)+310))
if uint32(q)<=uint32(Q){c=l1
goto b
}
f:R=Fn22873(m,b,l1,base.I64_extend_i32_u(q))
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=R
goto b
h:if l1==0{goto r
}
L= *_i32(a,uint32(l1))
p=L
goto d
w:p=i
goto d
x:y=n+1
if y<i{w=i
n=y
goto l
}
goto w
i:goto x
n:if o!=0{goto o
}
*_i32(a,uint32(g))=k
Fn22913(m,l0,8627196,g)
a=m.M
H=m.ExcPending
if H==0{I= *_i32(a,uint32(l1))
i=I
goto i
}
a:return 0
v:if 129<=uint32(q){goto f
}
c=l1
goto b
k: *_i32(a,uint32(d)+32)=0
j=0
*_i64(a,uint32(d)+24)=j
*_i64(a,uint32(d)+16)=j
*_i64(a,uint32(d)+8)=j
*_i64(a,uint32(d))=j
c=d
goto b
s:T=Fn22872(m,b,36)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
u=T
goto u
t:W= *(*int32)(unsafe.Add(a,_consts[99]))
z=m.T0[W].(func(*base.Module,int32)int32)(m,36)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[100]))
if uint32(Y)<=35{goto y
}
z:B= *(*int64)(unsafe.Add(a,_consts[101]))
if B<=0{goto g
}
C=base.I64_extend_i32_s(z)
D=int64(*(*uint32)(unsafe.Add(a,_consts[102])))
if B-C<=D{goto A
}
*(*int32)(unsafe.Add(a,_consts[103]))=0
g:Z= *(*int32)(unsafe.Add(a,_consts[98]))
r=m.T0[Z].(func(*base.Module,int32)int32)(m,z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if r==0{c=f
goto b
}
ab= *(*int32)(unsafe.Add(a,_consts[104]))
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,r)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *(*int32)(unsafe.Add(a,_consts[102]))
s=ac+ae
*(*int32)(unsafe.Add(a,_consts[102]))=s
af= *(*int32)(unsafe.Add(a,_consts[105]))
if uint32(af)<uint32(s){goto B
}
C:ag=28166884
ah= *(*int32)(unsafe.Add(a,_consts[106]))
t=ah+1
*(*int32)(unsafe.Add(a,_consts[106]))=t
ai= *(*int32)(unsafe.Add(a,_consts[107]))
if uint32(ai)<uint32(t){goto D
}
E:d=r
goto k
y: *(*int32)(unsafe.Add(a,_consts[100]))=36
goto z
A: *(*int32)(unsafe.Add(a,_consts[103]))=1
E= *(*int64)(unsafe.Add(a,_consts[108]))
if E==0{goto g
}
if D<E-C{goto g
}
c=f
goto b
B: *(*int32)(unsafe.Add(a,_consts[105]))=s
goto C
D: *(*int32)(unsafe.Add(a,_consts[107]))=t
goto E
p:Fn23324(m,b,l2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+356)
if uint32(ao)<=uint32(l2){goto F
}
ap= *_i32(a,uint32(b)+348)
if uint32(ap)<=uint32(l2){goto G
}
ar= *_i32(a,uint32(b)+352)
if!(uint32(l2)<uint32(ar)){as= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l2))=as
*_i32(a,uint32(b)+336)=l2
e=l1
goto c
}
F:at= *_i32(a,uint32(b)+528)
if at!=0{goto H
}
av= *(*int32)(unsafe.Add(a,_consts[97]))
if av!=0{goto I
}
J:aD= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[aD].(func(*base.Module,int32))(m,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
e=l1
goto c
G:aq= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l2))=aq
*_i32(a,uint32(b)+344)=l2
e=l1
goto c
H:Fn22852(m,b,l2)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e=l1
goto c
I:aw= *(*int32)(unsafe.Add(a,_consts[104]))
ax=m.T0[aw].(func(*base.Module,int32)int32)(m,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=28166848
aA= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aA-ax
aB=28166884
aC= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=aC-1
goto J
j:aK= *_i32(a,uint32(b)+528)
if aK!=0{goto K
}
aM= *(*int32)(unsafe.Add(a,_consts[97]))
if aM!=0{goto L
}
M:aU= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[aU].(func(*base.Module,int32))(m,l2)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto e
q:aH= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l2))=aH
*_i32(a,uint32(b)+344)=l2
goto e
K:Fn22852(m,b,l2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto e
L:aN= *(*int32)(unsafe.Add(a,_consts[104]))
aO=m.T0[aN].(func(*base.Module,int32)int32)(m,l2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=28166848
aR= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aR-aO
aS=28166884
aT= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=aT-1
goto M
}
func Fn23503(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,ah,ai,aj,e,f,ak,b,r,N,s,al,g,t,O,u int32
var v,w,P,am,an,Q,n,x,R,ao,ap,h,o,aq,S,d int32
var y,ar,z,A,c,T,B,as,i,C,U,D,E,F,V,at int32
var au,W,p,G,X,av,aw,q,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,Y,aR,Z,H int32
var I,aS,aT,aU,aa,aV,ab,aW,aX,ac,aY,J,aZ,K,ad,ae int32
var a0,a1,a2,af,ag,a3,L,j,k int32
var a4 int64
_,_=aK,aM
l=0
ah=m.G0
ai=m.G4
if ah-ai<65536{goto p
}
aj=m.G0
e=aj-16
m.G0=e
f= *_i32(a,uint32(l0)+24)
ak= *_i32(a,uint32(f))
b= *_i32(a,uint32(ak))
r= *_i32(a,uint32(f)+40)
if r==0{goto q
}
N= *_i32(a,uint32(b)+20)
s=N-1
if N<=0{goto r
}
al= *_i32(a,uint32(b)+16)
g=s
t=al+s<<4
s:O= *_i32(a,uint32(t))
if O==0{goto i
}
u=O
v=r
t:w=int32(*_u8(a,uint32(u)))
P=int32(*_u8(a,uint32(v)))
if w==P{goto u
}
am=int32(*_u8(a,uint32(w)+uint32(_consts[96])))
an=int32(*_u8(a,uint32(P)+uint32(_consts[96])))
if am!=an{goto i
}
v:Q=1
u=u+Q
v=v+Q
goto t
p:base.Wasm_trap_unreachable()
for{}
a:o= *_i32(a,uint32(l1)+24)
if o==0{j=e
k=l
goto c
}
aq= *_i32(a,uint32(o))
if 0<aq{goto w
}
x:J= *_i32(a,uint32(l1)+56)
if J==0{j=e
k=l
goto c
}
aZ= *_i32(a,uint32(J))
if aZ<=0{j=e
k=l
goto c
}
K=20
ad=J
ae=0
y:a0= *_i32(a,uint32(K+ad))
a1=Fn23505(m,l0,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if a1!=0{L=e
goto e
}
af=ae+1
ag= *_i32(a,uint32(l1)+56)
a3= *_i32(a,uint32(ag))
if af<a3{K=K+24
ad=ag
ae=af
goto y
}
j=e
k=l
c:m.G0=j+16
return k
q:h= -1
goto a
r:h=s
goto a
z:h= -1
goto a
i:if g!=0{goto j
}
n=0
A:x=int32(*_u8(a,uint32(n)+uint32(_consts[110])))
R=int32(*_u8(a,uint32(n+r)))
if x==R{goto B
}
ao=int32(*_u8(a,uint32(x)+uint32(_consts[96])))
ap=int32(*_u8(a,uint32(R)+uint32(_consts[96])))
if ao!=ap{goto j
}
C:n=n+1
goto A
u:if w!=0{goto v
}
h=g
goto a
j:if 0<g{g=g-1
t=t-16
goto s
}
goto z
B:if x!=0{goto C
}
h=0
goto a
e:j=L
k=2
goto c
w:S=o+8
d=S
y=0
D:ar=int32(*_u8(a,uint32(f)+36))
if ar!=0{goto f
}
z=int32(*_u16(a,uint32(d)+13))
if z&4!=0{goto f
}
A=int32(*_u8(a,uint32(d)+15))
if A&1!=0{H=z
I=A
goto g
}
c= *_i32(a,uint32(d)+44)
if c==0{H=z
I=A
goto g
}
T= *_i32(a,uint32(b)+20)
B=T-1
if T<=0{goto E
}
as= *_i32(a,uint32(b)+16)
i=B
C=as+B<<4
F:U= *_i32(a,uint32(C))
if U==0{goto k
}
D=U
E=c
G:F=int32(*_u8(a,uint32(D)))
V=int32(*_u8(a,uint32(E)))
if F==V{goto H
}
at=int32(*_u8(a,uint32(F)+uint32(_consts[96])))
au=int32(*_u8(a,uint32(V)+uint32(_consts[96])))
if at!=au{goto k
}
I:W=1
D=D+W
E=E+W
goto G
f:aa=S+y*48
aV=int32(*_u8(a,uint32(aa)+14))
if aV&8!=0{goto l
}
ab= *_i32(a,uint32(aa)+40)
if ab==0{goto l
}
aW=Fn23462(m,f+4,ab)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
if aW!=0{L=e
goto e
}
l:ac=y+1
aY= *_i32(a,uint32(o))
if ac<aY{d=d+48
y=ac
goto D
}
goto x
g:aS= *_i32(a,uint32(f)+32)
aT=I|1
*_u8(a,uint32(d)+15)=uint8(aT)
aU=H|256
*_u16(a,uint32(d)+13)=uint16(aU)
*_i32(a,uint32(d)+44)=aS
goto f
d:if q!=h{goto J
}
if b==0{goto m
}
az= *_i32(a,uint32(b)+356)
if uint32(az)<=uint32(c){goto n
}
aA= *_i32(a,uint32(b)+348)
if uint32(aA)<=uint32(c){goto K
}
aC= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(aC){goto n
}
aD= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=aD
*_i32(a,uint32(b)+336)=c
h:aQ=int32(*_u16(a,uint32(d)+13))
Y=aQ|1024
*_u16(a,uint32(d)+13)=uint16(Y)
aR=int32(*_u8(a,uint32(d)+15))
Z=aR|2
*_u8(a,uint32(d)+15)=uint8(Z)
H=Y
I=Z
goto g
E:q=B
goto d
L:q= -1
goto d
k:if i!=0{goto o
}
p=0
M:G=int32(*_u8(a,uint32(p)+uint32(_consts[110])))
X=int32(*_u8(a,uint32(p+c)))
if G==X{goto N
}
av=int32(*_u8(a,uint32(G)+uint32(_consts[96])))
aw=int32(*_u8(a,uint32(X)+uint32(_consts[96])))
if av!=aw{goto o
}
O:p=p+1
goto M
H:if F!=0{goto I
}
q=i
goto d
o:if 0<i{i=i-1
C=C-16
goto F
}
goto L
N:if G!=0{goto O
}
q=0
goto d
J:ax= *_i32(a,uint32(f))
a4= *_i64(a,uint32(f)+44)
*_i32(a,uint32(e)+8)=c
*_i64(a,uint32(e))=a4
Fn22913(m,ax,8617388,e)
a=m.M
ay=m.ExcPending
if ay==0{L=e
goto e
}
b:return 0
m:aG= *(*int32)(unsafe.Add(a,_consts[97]))
if aG!=0{goto P
}
Q:aO= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[aO].(func(*base.Module,int32))(m,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
goto h
n:aE= *_i32(a,uint32(b)+528)
if aE==0{goto m
}
Fn22852(m,b,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
goto h
K:aB= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=aB
*_i32(a,uint32(b)+344)=c
goto h
P:aH= *(*int32)(unsafe.Add(a,_consts[104]))
aI=m.T0[aH].(func(*base.Module,int32)int32)(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
aK=28166848
aL= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aL-aI
aM=28166884
aN= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=aN-1
goto Q
}
func Fn23575(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,aX,aY,j,p,T,U,V,q,W,X,r,Y,aZ,a0,Z int32
var aa,ab,ac,ad,ae,af,k,a1,a2,s,t,u,ag,a3,a4,ah int32
var ai,v,a5,a6,aj,f,w,d,ak,x,al,am,a7,a8,an,y int32
var ao,ap,z,A,B,C,aq,a9,ba,ar,as,b,c,at,D,E int32
var l,F,au,av,G,aw,ax,ay,H,az,bb,bc,aA,aB,aC,aD int32
var aE,aF,aG,n,bd,be,I,J,K,aH,bf,bg,aI,aJ,L,aK int32
var g,o,aL,aM,N,aN,h,bh,bi,bj,aO,bk,O,P,Q,aP int32
var bl,bm,aQ,bn,aR,aS,aT,bo,e,aU,R,S,aV int32
var aW int64
i=0
aX= *_i32(a,uint32(l0))
aW= *_i64(a,uint32(aX)+32)
if aW&16384==0{goto c
}
aY=int32(*_u8(a,uint32(l1)+43))
if aY!=0{goto c
}
if l2==0{goto n
}
aj= *_i32(a,uint32(l1)+48)
if aj==0{goto o
}
f=aj
w=i
d=1
p:ak= *_i32(a,uint32(f)+20)
if ak<=0{b=w
c=d
goto a
}
x=f+36
al=ak
q:am= *_i32(a,uint32(x))
a7= *_i32(a,uint32(l2+am<<2))
if 0<=a7{goto i
}
if l3!=0{goto r
}
s:an=al-1
if an!=0{x=x+8
al=an
goto q
}
b=w
c=d
a:at= *_i32(a,uint32(f)+4)
if at!=0{f=at
w=b
d=c
goto p
}
D=b
E=c
t:l= *_i32(a,uint32(l1)+60)
F= *_i32(a,uint32(l1))
au=int32(*_u8(a,uint32(F)))
if au!=0{goto u
}
H=i
v:az= *_i32(a,uint32(l)+68)
if az!=0{goto w
}
aB=l+60
aC=l- -64
x:aD=28167332
aE= *_i32(a,uint32(aB))
if aE==0{L=aD
goto d
}
aF=aC
aG=aE
y:n= *_i32(a,uint32(aF))
bd= *_i32(a,uint32(n)+16)
if H!=bd{goto j
}
be= *_i32(a,uint32(n)+12)
I=be
J=F
z:K=int32(*_u8(a,uint32(I)))
aH=int32(*_u8(a,uint32(J)))
if K==aH{goto A
}
bf=int32(*_u8(a,uint32(K)+uint32(_consts[96])))
bg=int32(*_u8(a,uint32(aH)+uint32(_consts[96])))
if bf!=bg{goto j
}
B:aI=1
I=I+aI
J=J+aI
goto z
k:return aV
c:aV=0
goto k
e:if R!=0{aV=S
goto k
}
goto c
n:j= *_i32(a,uint32(l1)+60)
p= *_i32(a,uint32(l1))
T=int32(*_u8(a,uint32(p)))
if T==0{goto C
}
U=T
V=0
q=p+1
D:W=(V+U&223)* -1640531535
X=int32(*_u8(a,uint32(q)))
if X!=0{U=X
V=W
q=q+1
goto D
}
r=W
E:Y= *_i32(a,uint32(j)+68)
if Y!=0{goto F
}
aa=j+60
ab=j- -64
G:ac=28167332
ad= *_i32(a,uint32(aa))
if ad==0{v=ac
goto f
}
ae=ab
af=ad
H:k= *_i32(a,uint32(ae))
a1= *_i32(a,uint32(k)+16)
if r!=a1{goto l
}
a2= *_i32(a,uint32(k)+12)
s=a2
t=p
I:u=int32(*_u8(a,uint32(s)))
ag=int32(*_u8(a,uint32(t)))
if u==ag{goto J
}
a3=int32(*_u8(a,uint32(u)+uint32(_consts[96])))
a4=int32(*_u8(a,uint32(ag)+uint32(_consts[96])))
if a3!=a4{goto l
}
K:ah=1
s=s+ah
t=t+ah
goto I
C:r=0
goto E
F:aZ= *_i32(a,uint32(j)+56)
a0=base.I32_rem_u_s(r,aZ)
Z=Y+a0<<3
aa=Z
ab=Z+4
goto G
f:a5= *_i32(a,uint32(v)+8)
if a5!=0{goto L
}
a6= *_i32(a,uint32(l1)+48)
R=base.B2i32(a6!=0)
S=1
goto e
M:v=ac
goto f
l:ai=af-1
if ai!=0{ae=k
af=ai
goto H
}
goto M
J:if u!=0{goto K
}
v=k
goto f
L:return 1
o:D=i
E=1
goto t
N:y= *_i32(a,uint32(f)+8)
ao= *_i32(a,uint32(l1))
if ao==0{goto O
}
z=1
if y==0{b=z
c=d
goto a
}
A=y
B=ao
P:C=int32(*_u8(a,uint32(B)))
aq=int32(*_u8(a,uint32(A)))
if C==aq{goto Q
}
a9=int32(*_u8(a,uint32(C)+uint32(_consts[96])))
ba=int32(*_u8(a,uint32(aq)+uint32(_consts[96])))
if a9!=ba{b=z
c=d
goto a
}
R:ar=1
A=A+ar
B=B+ar
goto P
i:goto N
r:a8=int32(*_i16(a,uint32(l1)+32))
if am==a8{goto i
}
goto s
m:b=as
c=2
goto a
O:ap=1
if y==0{as=ap
goto m
}
b=ap
c=d
goto a
Q:if C!=0{goto R
}
as=z
goto m
u:av=au
G=F+1
aw=i
S:ax=(aw+av&223)* -1640531535
ay=int32(*_u8(a,uint32(G)))
if ay!=0{av=ay
G=G+1
aw=ax
goto S
}
H=ax
goto v
w:bb= *_i32(a,uint32(l)+56)
bc=base.I32_rem_u_s(H,bb)
aA=az+bc<<3
aB=aA
aC=aA+4
goto x
d:aK= *_i32(a,uint32(L)+8)
if aK==0{R=D
S=E
goto e
}
g=aK
o=D
T:aL= *_i32(a,uint32(g)+20)
if aL<=0{e=o
goto b
}
aM=int32(*_i16(a,uint32(l1)+34))
if aM<=0{e=o
goto b
}
N=0
U:aN= *_i32(a,uint32(g+N<<3)+40)
h=0
V:bh= *_i32(a,uint32(l2+h<<2))
if bh<0{goto W
}
X:bj= *_i32(a,uint32(l1)+4)
aO=bj+h*12
if aN!=0{goto Y
}
bn=int32(*_u8(a,uint32(aO)+10))
if bn&1!=0{goto g
}
h:aR=h+1
if aR!=aM{h=aR
goto V
}
aS=N+1
if aS!=aL{N=aS
goto U
}
e=o
b:aU= *_i32(a,uint32(g)+12)
if aU!=0{g=aU
o=e
goto T
}
R=e
S=E
goto e
Z:L=aD
goto d
j:aJ=aG-1
if aJ!=0{aF=n
aG=aJ
goto y
}
goto Z
A:if K!=0{goto B
}
L=n
goto d
aa:aT=1
if aW&34359738368!=0{e=aT
goto b
}
bo=int32(*_u8(a,uint32(g)+26))
if bo==0{e=aT
goto b
}
return 2
g:goto aa
W:if l3==0{goto h
}
bi=int32(*_i16(a,uint32(l1)+32))
if h!=bi{goto h
}
goto X
Y:bk= *_i32(a,uint32(aO))
O=bk
P=aN
ab:Q=int32(*_u8(a,uint32(O)))
aP=int32(*_u8(a,uint32(P)))
if Q==aP{goto ac
}
bl=int32(*_u8(a,uint32(Q)+uint32(_consts[96])))
bm=int32(*_u8(a,uint32(aP)+uint32(_consts[96])))
if bl!=bm{goto h
}
ad:aQ=1
O=O+aQ
P=P+aQ
goto ab
ac:if Q!=0{goto ad
}
goto g
goto g
}
func Fn23829(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,aC,aD,h,E,aE,aF,V,o,aG,aH,aI,aJ,b,x,aK int32
var aL,W,aM,aN,aO,aP,p,q,X,aQ,Y,Z,aR,aS,aT,aU int32
var i,aa,F,ab,ac,ad,aV,ae,G,af,ag,H,ah,f,r,j int32
var s,aW,aX,ai,t,aY,aZ,a0,a1,a2,a3,I,a4,a5,a6,y int32
var aj,J,ak,a7,al,K,am,u,z,a8,a9,ba,bb,an,bc,v int32
var g,ao,L,ap,bd,aq,N,ar,O,A,B,be int32
var as,bf,bg,c,at,bh,bi,C,bj,d,bk,au,P,Q,k,l int64
var av,R,e,n,aw,ax,D,ay,az,S,aA,aB int64
var T,U float64
_,_,_,_=aJ,a1,a8,ba
w=0
as=0
aC= *_i32(a,uint32(l2))
aD=int32(*_u16(a,uint32(aC)+16))
h= *_i32(a,uint32(l2)+4)
E=int32(*_u16(a,uint32(h)+16))
if E&36!=0{goto o
}
if E&8!=0{goto p
}
if E&18==0{c=as
goto a
}
aE= *_i32(a,uint32(h)+8)
if aE==0{c=as
goto a
}
aF=m.G0
V=16
o=aF-V
m.G0=o
*_i64(a,uint32(o)+8)=0
aG= *_i32(a,uint32(h)+8)
aH= *_i32(a,uint32(h)+12)
aI=int32(*_u8(a,uint32(h)+18))
aJ=Fn23037(m,aG,o+8,aH,aI)
a=m.M
bg= *_i64(a,uint32(o)+8)
m.G0=o+V
c=bg
a:b= *_i32(a,uint32(l2))
at=int64(1)<<(uint(base.I64_extend_i32_u(aD&63))%64)&281474976776193
if at!=0{goto q
}
if b==0{goto b
}
Y=int32(*_u16(a,uint32(b)+16))
Z=514
if Y&Z!=Z{goto j
}
aR=int32(*_u8(a,uint32(b)+18))
if aR!=1{goto j
}
aS= *_i32(a,uint32(b)+8)
i=aS
r:if i==0{goto b
}
if 0<=c{f=i
r=w
goto g
}
aa=int32(*_u8(a,uint32(i)))
if aa==0{f=i
r=w
goto g
}
F=i
ab=aa
ac=w
s:if uint32(ab&255)<192{goto t
}
ae=F
u:G=ae+1
af=int32(*_i8(a,uint32(G)))
if af< -64{ae=G
goto u
}
ag=G
H=af
v:ah=ac+1
if H&255!=0{F=ag
ab=H
ac=ah
goto s
}
f=i
r=ah
g:if l1==3{goto w
}
a4= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(a4)+20)
bj=int64(*_i32(a,uint32(a5)+120))
d=bj
d:if c==0{goto x
}
if c<0{goto y
}
k=c-1
l=d
h:if 0<=l{e=k
n=l
goto k
}
av=0
if l<av-k{goto z
}
R=av-l
A:e=k-R
n=R
k:if at==0{goto B
}
D=base.I64_extend_i32_s(r)
ay=D-e
if n<ay{goto C
}
az=ay
D:a8=base.B2i32(e<D)
if e<D{goto E
}
S=0
F:if 2147483648<=uint64(S){goto G
}
if e<D{goto H
}
an=0
I:Fn22991(m,l0,f+an,base.I32_wrap_i64(S),0,-1)
a=m.M
bc=m.ExcPending
if bc!=0{goto c
}
b:return
o:bf= *_i64(a,uint32(h))
c=bf
goto a
p:T= *_f64(a,uint32(h))
if base.F64_lt(T,float64(-9.223372036854775e+18))!=0{goto J
}
if base.F64_gt(T,float64(9.223372036854775e+18))!=0{goto K
}
c=base.I64_trunc_sat_f64_s(T)
goto a
J:c=int64(-9223372036854775807-1)
goto a
K:c=9223372036854775807
goto a
e:if v&255==0{B=g
goto i
}
if n==0{B=g
goto i
}
ao=v
aA=n
L=g
L:if uint32(ao&255)<192{goto M
}
aq=L
N:N=aq+1
ar=int32(*_i8(a,uint32(N)))
if ar< -64{aq=N
goto N
}
O=ar
A=N
O:if O&255==0{B=A
goto i
}
aB=aA-1
if aB!=0{ao=O
aA=aB
L=A
goto L
}
B=A
i:Fn23000(m,l0,g,base.I64_extend_i32_s(B-g),-1,1)
a=m.M
be=m.ExcPending
if be!=0{goto c
}
return
q:x=int32(*_u16(a,uint32(b)+16))
if x&2==0{goto l
}
aK=int32(*_u8(a,uint32(b)+18))
if aK!=1{goto l
}
aL= *_i32(a,uint32(b)+12)
p=b
q=aL
f:X=Fn22979(m,p)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
if X!=0{f=X
r=q
goto g
}
goto b
l:if x&16!=0{goto P
}
if x&1!=0{p=b
q=w
goto f
}
aN=Fn22983(m,b,1)
a=m.M
aO=m.ExcPending
if aO!=0{goto c
}
aP= *_i32(a,uint32(l2))
p=aP
q=aN
goto f
P:W= *_i32(a,uint32(b)+12)
if x&1024==0{p=b
q=W
goto f
}
aM= *_i32(a,uint32(b))
p=b
q=aM+W
goto f
c:return
j:if Y&1!=0{goto b
}
aT=Fn22866(m,b,1)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
i=aT
goto r
t:ad=F+1
aV=int32(*_u8(a,uint32(ad)))
ag=ad
H=aV
goto v
w:j= *_i32(a,uint32(l2)+8)
s=int32(*_u16(a,uint32(j)+16))
if s&36!=0{goto Q
}
if s&8!=0{goto R
}
if s&18==0{I=s
goto m
}
aW= *_i32(a,uint32(j)+8)
if aW==0{I=s
goto m
}
aX=m.G0
ai=16
t=aX-ai
m.G0=t
*_i64(a,uint32(t)+8)=0
aY= *_i32(a,uint32(j)+8)
aZ= *_i32(a,uint32(j)+12)
a0=int32(*_u8(a,uint32(j)+18))
a1=Fn23037(m,aY,t+8,aZ,a0)
a=m.M
bi= *_i64(a,uint32(t)+8)
m.G0=t+ai
C=bi
n:if C!=0{d=C
goto d
}
a2= *_i32(a,uint32(l2)+8)
a3=int32(*_u16(a,uint32(a2)+16))
I=a3
m:if int64(1)<<(uint(base.I64_extend_i32_u(I))%64)&-6148914691236517206!=0{goto b
}
d=0
goto d
Q:bh= *_i64(a,uint32(j))
C=bh
goto n
R:U= *_f64(a,uint32(j))
if base.F64_lt(U,float64(-9.223372036854775e+18))!=0{goto S
}
if base.F64_gt(U,float64(9.223372036854775e+18))!=0{goto T
}
C=base.I64_trunc_sat_f64_s(U)
goto n
S:d=int64(-9223372036854775807-1)
goto d
T:d=9223372036854775807
goto d
x:a6= *_i32(a,uint32(l2)+4)
bk=int64(*_u16(a,uint32(a6)+16))
if int64(1)<<(uint(bk)%64)&-6148914691236517206!=0{goto b
}
au=0
k=au
l=d-base.I64_extend_i32_u(base.B2i32(au<d))
goto h
y:P=c+base.I64_extend_i32_s(r)
if 0<=P{goto U
}
Q=0
if d<Q{goto V
}
k=Q
l=d+P
goto h
U:k=P
l=d
goto h
V:e=Q
n=0
goto k
z:R=k
goto A
B:y=int32(*_u8(a,uint32(f)))
if y==0{v=y
g=f
goto e
}
if e==0{v=y
g=f
goto e
}
aj=y
aw=e
J=f
W:if uint32(aj&255)<192{goto X
}
al=J
Y:K=al+1
am=int32(*_i8(a,uint32(K)))
if am< -64{al=K
goto Y
}
u=am
z=K
Z:if u&255==0{v=u
g=z
goto e
}
ax=aw-1
if ax!=0{aj=u
aw=ax
J=z
goto W
}
v=u
g=z
goto e
X:ak=J+1
a7=int32(*_u8(a,uint32(ak)))
u=a7
z=ak
goto Z
C:az=n
goto D
E:S=az
goto F
G: *_i32(a,uint32(l0)+20)=18
a9= *_i32(a,uint32(l0))
ba=Fn22917(m,a9,8861223,-1,1,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto c
}
return
H:an=base.I32_wrap_i64(e)
goto I
M:ap=L+1
bd=int32(*_u8(a,uint32(ap)))
O=bd
A=ap
goto O
}
func Fn23874(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var X,mk,o,ar,gk,gl,ml,mm,mn,mo,v,as,gm,gn,mp,mq int32
var mr,ms,a5,C,ci,mt,mu,gp,at,mv,mw,mx,my,cj,ck,h int32
var b,au,mz,gq,cl,mA,gr,mB,mC,cm,mD,mE,mF,gs,a6,gt int32
var mG,gu,mH,mI,mJ,mK,mL,gv,mM,gw,mN,gx,gy,mO,mP,mQ int32
var cn,co,mR,cp,gz,cq,mS,gA,gB,cr,mT,cs,a7,gC,mU,mV int32
var gD,mW,mX,ct,gE,mY,mZ,m0,gF,gG,gH,a8,cu,m1,m2,m3 int32
var cv,cw,m4,m5,gI,gJ,m6,m7,gK,cx,gL,m8,cy,cz,m9,na int32
var cA,nb,nc,a9,ba,av,gM,gN,gO,nd,gP,cB,aw,cC,cD,gQ int32
var cE,cF,gR,cG,gS,ax,gT,gU,gV,ne,cH,cI,ay,nf,cJ,ng int32
var nh,gW,gX,ni,nj,nk,nl,bb,bc,gY,gZ,cK,i,c,az,nm int32
var g0,cL,nn,g1,no,np,cM,nq,nr,ns,g2,bd,g3,nt,g4,nu int32
var nv,nw,nx,ny,g5,nz,g6,nA,g7,g8,nB,nC,nD,cN,cO,nE int32
var cP,g9,cQ,nF,ha,hb,cR,nG,cS,be,hc,nH,nI,hd,nJ,nK int32
var cT,he,nL,nM,nN,hf,hg,hh,bf,cU,nO,nP,nQ,cV,cW,nR int32
var nS,hi,hj,nT,nU,hk,cX,hl,nV,cY,cZ,nW,nX,c0,nY,nZ int32
var bg,bh,aA,hm,hn,ho,n0,hp,c1,aB,c2,c3,hq,c4,c5,hr int32
var c6,hs,aC,ht,hu,hv,n1,c7,c8,aD,n2,c9,n3,n4,da,hw int32
var db,bi,j,d,aE,n5,hx,dc,n6,hy,n7,n8,dd,n9,oa,ob int32
var hz,bj,hA,oc,hB,od,oe,of,og,oh,hC,oi,hD,oj,hE,hF int32
var ok,ol,om,de,df,on,dg,hG,dh,oo,hH,hI,di,op,dj,bk int32
var hJ,oq,or,hK,os,ot,dk,hL,ou,ov,ow,hM,hN,hO,bl,dl int32
var ox,oy,oz,dm,dn,oA,oB,hP,hQ,oC,oD,hR,do,hS,oE,dp int32
var dq,oF,oG,dr,oH,oI,bm,bn,aF,hT,hU,hV,oJ,hW,ds,aG int32
var dt,du,hX,dv,dw,hY,dx,hZ,aH,h0,h1,h2,oK,dy,dz,aI int32
var oL,dA,oM,oN,dB,h3,bo,dC,Y,h4,dD,dE,k,e,aJ,oO int32
var h5,dF,oP,h6,oQ,oR,dG,oS,oT,oU,h7,bp,h8,oV,h9,oW int32
var oX,oY,oZ,o0,ia,o1,ib,o2,ic,id,o3,o4,o5,dH,dI,o6 int32
var dJ,ie,dK,o7,ig,ih,dL,o8,dM,bq,ii,o9,pa,ij,pb,pc int32
var dN,ik,pd,pe,pf,il,im,in,br,dO,pg,ph,pi,dP,dQ,pj int32
var pk,io,ip,pl,pm,iq,dR,ir,pn,dS,dT,po,pp,dU,pq,pr int32
var bs,bt,aK,is,it,iu,ps,iv,dV,aL,dW,dX,iw,dY,dZ,ix int32
var d0,iy,aM,iz,iA,iB,pt,d1,d2,aN,pu,d3,pv,pw,d4,d5 int32
var bu,d6,l,f,aO,px,iC,d7,py,iD,pz,pA,d8,pB,pC,pD int32
var iE,bv,iF,pE,iG,pF,pG,pH,pI,pJ,iH,pK,iI,pL,iJ,iK int32
var pM,pN,pO,d9,ea,pP,eb,iL,ec,pQ,iM,iN,ed,pR,ee,bw int32
var iO,pS,pT,iP,pU,pV,ef,iQ,pW,pX,pY,iR,iS,iT,bx,eg int32
var pZ,p0,p1,eh,ei,p2,p3,iU,iV,p4,p5,iW,ej,iX,p6,ek int32
var el,p7,p8,em,p9,qa,by,bz,aP,iY,iZ,i0,qb,i1,en,aQ int32
var eo,ep,i2,eq,er,i3,es,i4,aR,i5,i6,i7,qc,et,eu,aS int32
var qd,ev,qe,qf,ew,i8,bA,ex,i9,ja,bB,qg,qh,qi,qj,jb int32
var qk,aT,bC,n,g,aU,ql,jc,ey,qm,jd,qn,qo,ez,qp,qq int32
var qr,je,bD,jf,qs,jg,qt,qu,qv,qw,qx,jh,qy,ji,qz,jj int32
var jk,qA,qB,qC,eA,eB,qD,eC,jl,eD,qE,jm,jn,eE,qF,eF int32
var bE,jo,qG,qH,jp,qI,qJ,eG,jq,qK,qL,qM,jr,js,jt,bF int32
var eH,qN,qO,qP,eI,eJ,qQ,qR,ju,jv,qS,qT,jw,eK,jx,qU int32
var eL,eM,qV,qW,eN,qX,qY,bG,bH,aV,jy,jz,jA,qZ,jB,eO int32
var aW,eP,eQ,jC,eR,eS,jD,eT,jE,aX,jF,jG,jH,q0,eU,eV int32
var aY,q1,eW,q2,q3,q4,q5,q6,jI,jJ,q7,q8,q9 int32
var jK,ra,rb,D,bI,aZ,jL,jM,eX,jN,bJ,jO,jP,eY,bK,jQ int64
var eZ,jR,e0,e1,jS,jT,jU,E,Z,e2,jV,jW,jX,e3,e4,bL int64
var e5,jY,jZ,w,rc,rd,re,rf,j0,j1,j2,bM,j3,e6,j4,j5 int64
var F,j6,j7,bN,e7,e8,j8,e9,aa,fa,G,j9,ka,ab,p,bO int64
var a0,kb,kc,fb,kd,bP,ke,kf,fc,bQ,kg,fd,kh,fe,ff,ki int64
var kj,kk,H,ac,fg,kl,km,kn,fh,fi,bR,fj,ko,kp,x,rg int64
var rh,ri,rj,kq,kr,ks,bS,kt,fk,ku,kv,I,kw,kx,bT,fl int64
var fm,ky,fn,ad,fo,J,kz,kA,ae,q,bU,a1,kB,kC,fp,kD int64
var bV,kE,kF,fq,bW,kG,fr,kH,fs,ft,kI,kJ,kK,K,af,fu int64
var kL,kM,kN,fv,fw,bX,fx,kO,kP,y,rk,rl,rm,rn,kQ,kR int64
var kS,bY,kT,fy,kU,kV,L,kW,kX,bZ,fz,fA,kY,fB,ag,fC int64
var N,kZ,k0,ah,r,b0,a2,k1,k2,fD,k3,b1,k4,k5,fE,b2 int64
var k6,fF,k7,fG,fH,k8,k9,la,O,ai,fI,lb,lc,ld,fJ,fK int64
var b3,fL,le,lf,z,ro,rp,rq,rr,lg,lh,li,b4,lj,fM,lk int64
var ll,P,lm,ln,b5,fN,fO,lo,fP,aj,fQ,Q,lp,lq,ak,s int64
var b6,a3,lr,ls,fR,lt,b7,lu,lv,fS,b8,lw,fT,lx,fU,fV int64
var ly,lz,lA,R,al,fW,lB,lC,lD,fX,fY,b9,fZ,lE,lF,A int64
var rs,rt,ru,rv,lG,lH,lI,ca,lJ,f0,lK,lL,S,lM,lN,cb int64
var f1,f2,lO,f3,am,f4,T,lP,lQ,an,t,cc,a4,lR,lS,f5 int64
var lT,cd,lU,lV,f6,ce,lW,f7,lX,f8,f9,lY,lZ,l3,U,ao int64
var ga,l4,l5,l6,gb,gc,cf,gd,l7,l8,B,rw,rx,ry,rz,l9 int64
var ma,mb,cg,mc,ge,md,me,V,mf,mg,ch,gf,gg,mh,gh,ap int64
var gi,W,mi,mj,aq,u int64
var gj float64
_=my
X=0
jK=0
mk=m.G0
o=mk-48
m.G0=o
ar= *_i32(a,uint32(l2))
if ar==X{v=X
goto N
}
gk=int32(*_u16(a,uint32(ar)+16))
gl=514
if gk&gl!=gl{goto ad
}
ml=int32(*_u8(a,uint32(ar)+18))
if ml!=1{goto ad
}
mm= *_i32(a,uint32(ar)+8)
v=mm
N:as= *_i32(a,uint32(l2)+4)
if as==0{a5=X
goto O
}
gm=int32(*_u16(a,uint32(as)+16))
gn=514
if gm&gn!=gn{goto ae
}
mp=int32(*_u8(a,uint32(as)+18))
if mp!=1{goto ae
}
mq= *_i32(a,uint32(as)+8)
a5=mq
O:C= *_i32(a,uint32(l2)+8)
ci=int32(*_u16(a,uint32(C)+16))
if ci&36!=0{goto bE
}
if ci&8!=0{goto bF
}
if ci&18==0{D=jK
goto n
}
mt= *_i32(a,uint32(C)+8)
if mt==0{D=jK
goto n
}
mu=m.G0
gp=16
at=mu-gp
m.G0=at
*_i64(a,uint32(at)+8)=0
mv= *_i32(a,uint32(C)+8)
mw= *_i32(a,uint32(C)+12)
mx=int32(*_u8(a,uint32(C)+18))
my=Fn23037(m,mv,at+8,mw,mx)
a=m.M
rb= *_i64(a,uint32(at)+8)
m.G0=at+gp
D=rb
n:if v==0{goto u
}
cj=base.I32_wrap_i64(D)
ck=X
bG: *_i32(a,uint32(o)+44)=0
h=ck+v
b=o+44
bI=0
aZ=1
au=int32(*_u8(a,uint32(h)))
mz=int32(*_u8(a,uint32(au)+uint32(_consts[111])))
switch mz{case 0:goto bH
case 1:goto bI
case 2,27:F=aZ
goto o
case 3:goto af
case 4,5:goto bJ
case 6:goto bK
case 7:goto bL
case 8:goto bM
case 9:goto bN
case 10:goto bO
case 11:goto bP
case 12:goto bQ
case 13:goto bR
case 14:goto bS
case 15:goto bT
case 16:goto bU
case 17:goto bV
case 18:goto bW
case 19:goto bX
case 20:goto bY
case 21:goto bZ
case 22:goto b0
case 23:goto b1
case 24:goto b2
case 25:goto b3
case 26:goto b4
default:case 29:goto b5
case 30:goto b6
}
*_i32(a,uint32(b))=186
g:ab=1
v:p=ab
a:gW=ck+base.I32_wrap_i64(p)
gX= *_i32(a,uint32(o)+44)
if gX==22{goto b7
}
if gX!=186{ck=gW
goto bG
}
*_i32(a,uint32(o)+40)=9116851
*_i32(a,uint32(o)+36)=123056
*_i32(a,uint32(o)+32)=8713303
Fn22847(m,11,9158234,o+32)
a=m.M
ni=m.ExcPending
if ni!=0{goto m
}
*_i32(a,uint32(l0)+20)=11
nj= *_i32(a,uint32(l0))
nk=int32(*_u8(a,uint32(nj)+16))
if nk&1==0{goto u
}
Fn22991(m,l0,9057342,-1,1,0)
a=m.M
nl=m.ExcPending
if nl!=0{goto m
}
u:m.G0=o+48
return
ad:if gk&1!=0{v=0
goto N
}
mn=Fn22866(m,ar,1)
a=m.M
mo=m.ExcPending
if mo==0{v=mn
goto N
}
m:return
ae:if gm&1!=0{a5=X
goto O
}
mr=Fn22866(m,as,1)
a=m.M
ms=m.ExcPending
if ms!=0{goto m
}
a5=mr
goto O
bE:ra= *_i64(a,uint32(C))
D=ra
goto n
bF:gj= *_f64(a,uint32(C))
if base.F64_lt(gj,float64(-9.223372036854775e+18))!=0{goto b8
}
if base.F64_gt(gj,float64(9.223372036854775e+18))!=0{goto b9
}
D=base.I64_trunc_sat_f64_s(gj)
goto n
b8:D=int64(-9223372036854775807-1)
goto n
b9:D=9223372036854775807
goto n
b7:bb=gW
bc=X
ag:gY=0
*_i32(a,uint32(o)+44)=gY
gZ=bb+v
cK=gY
ca:i=cK+gZ
c=o+44
bO=0
a0=1
az=int32(*_u8(a,uint32(i)))
nm=int32(*_u8(a,uint32(az)+uint32(_consts[111])))
switch nm{case 0:goto cb
case 1:goto cc
case 2,27:I=a0
goto p
case 3:goto ah
case 4,5:goto cd
case 6:goto ce
case 7:goto cf
case 8:goto cg
case 9:goto ch
case 10:goto ci
case 11:goto cj
case 12:goto ck
case 13:goto cl
case 14:goto cm
case 15:goto cn
case 16:goto co
case 17:goto cp
case 18:goto cq
case 19:goto cr
case 20:goto cs
case 21:goto ct
case 22:goto cu
case 23:goto cv
case 24:goto cw
case 25:goto cx
case 26:goto cy
default:case 29:goto cz
case 30:goto cA
}
*_i32(a,uint32(c))=186
h:ae=1
w:q=ae
b:da=cK+base.I32_wrap_i64(q)
hw= *_i32(a,uint32(o)+44)
if hw&-2==184{cK=da
goto ca
}
if hw!=22{dC=da
goto ai
}
db=da
bi=1
cB:j=db+gZ
d=o+44
bU=0
a1=1
aE=int32(*_u8(a,uint32(j)))
n5=int32(*_u8(a,uint32(aE)+uint32(_consts[111])))
switch n5{case 0:goto cC
case 1:goto cD
case 2,27:L=a1
goto q
case 3:goto aj
case 4,5:goto cE
case 6:goto cF
case 7:goto cG
case 8:goto cH
case 9:goto cI
case 10:goto cJ
case 11:goto cK
case 12:goto cL
case 13:goto cM
case 14:goto cN
case 15:goto cO
case 16:goto cP
case 17:goto cQ
case 18:goto cR
case 19:goto cS
case 20:goto cT
case 21:goto cU
case 22:goto cV
case 23:goto cW
case 24:goto cX
case 25:goto cY
case 26:goto cZ
default:case 29:goto c0
case 30:goto c1
}
*_i32(a,uint32(d))=186
i:ah=1
x:r=ah
c:dB=db+base.I32_wrap_i64(r)
h3= *_i32(a,uint32(o)+44)
switch h3-22{case 0:goto c2
case 1:goto c3
default:}
if h3!=186{bo=bi
goto P
}
dC=dB
ai:Y=dC+bb
c4:h4=0
*_i32(a,uint32(o)+44)=h4
dD=Y+v
dE=h4
c5:k=dE+dD
e=o+44
b0=0
a2=1
aJ=int32(*_u8(a,uint32(k)))
oO=int32(*_u8(a,uint32(aJ)+uint32(_consts[111])))
switch oO{case 0:goto c6
case 1:goto c7
case 2,27:P=a2
goto r
case 3:goto ak
case 4,5:goto c8
case 6:goto c9
case 7:goto da
case 8:goto db
case 9:goto dc
case 10:goto dd
case 11:goto de
case 12:goto df
case 13:goto dg
case 14:goto dh
case 15:goto di
case 16:goto dj
case 17:goto dk
case 18:goto dl
case 19:goto dm
case 20:goto dn
case 21:goto do
case 22:goto dp
case 23:goto dq
case 24:goto dr
case 25:goto ds
case 26:goto dt
default:case 29:goto du
case 30:goto dv
}
*_i32(a,uint32(e))=186
j:ak=1
y:s=ak
d:d4=dE+base.I32_wrap_i64(s)
d5= *_i32(a,uint32(o)+44)
if d5&-2==184{dE=d4
goto c5
}
if d5==22{goto dw
}
ja=d4
bB=d5
dx:switch bB-23{case 0,2:goto dy
case 1:goto al
default:}
if bB!=186{goto al
}
dz: *_i32(a,uint32(o)+24)=9116851
*_i32(a,uint32(o)+20)=123234
*_i32(a,uint32(o)+16)=8713303
Fn22847(m,11,9158234,o+16)
a=m.M
qg=m.ExcPending
if qg!=0{goto m
}
*_i32(a,uint32(l0)+20)=11
qh= *_i32(a,uint32(l0))
qi=int32(*_u8(a,uint32(qh)+16))
if qi&1==0{goto u
}
Fn22991(m,l0,9057342,-1,1,0)
a=m.M
qj=m.ExcPending
if qj!=0{goto m
}
goto u
z:nf=int32(*_u8(a,uint32(ay&255)+uint32(_consts[112])))
if nf&70==0{ab=G
goto v
}
*_i32(a,uint32(b))=186
cJ=base.I32_wrap_i64(G)+h+1
j9=G
dA:ka=j9+1
ng=int32(*_u8(a,uint32(cJ)))
nh=int32(*_u8(a,uint32(ng)+uint32(_consts[112])))
if nh&70!=0{cJ=cJ+1
j9=ka
goto dA
}
ab=ka
goto v
Q:a9=0
bN=bI
ba=gy
av=gx
dB:if uint32((ba-58)&255)<=245{goto dC
}
gO=av
dD:nd=int32(*_u8(a,uint32(a9+(h+1))))
a9=a9+1
bN=bN+1
ba=nd
av=gO
goto dB
o:cA=h+base.I32_wrap_i64(F)
j6=F-1
dE:j7=j6+1
nb=int32(*_u8(a,uint32(cA)))
nc=int32(*_u8(a,uint32(nb)+uint32(_consts[112])))
if nc&70!=0{cA=cA+1
j6=j7
goto dE
}
*_i32(a,uint32(b))=60
p=j7
goto a
am: *_i32(a,uint32(b))=110
goto g
b5: *_i32(a,uint32(b))=186
p=0
goto a
b6:m9=int32(*_u8(a,uint32(h)+1))
if m9!=187{F=aZ
goto o
}
na=int32(*_u8(a,uint32(h)+2))
if na!=191{F=aZ
goto o
}
*_i32(a,uint32(b))=184
p=3
goto a
bH:m7=int32(*_u8(a,uint32(h)+1))
if m7!=39{F=aZ
goto o
}
*_i32(a,uint32(b))=155
gK=h+1
j2=1
dF:bM=j2+1
cx=gK+1
gL=int32(*_u8(a,uint32(cx)))
m8=int32(*_u8(a,uint32(gL)+uint32(_consts[112])))
if m8&8!=0{gK=cx
j2=bM
goto dF
}
if gL==39{goto dG
}
dH: *_i32(a,uint32(b))=186
cy=cx
e6=bM
dI:cz=int32(*_u8(a,uint32(cy)))
if cz==0{goto an
}
if cz==39{goto an
}
cy=cy+1
e6=e6+1
goto dI
bI:mW=int32(*_u8(a,uint32(h)+1))
mX=int32(*_u8(a,uint32(mW)+uint32(_consts[111])))
if 2<uint32(mX){F=aZ
goto o
}
ct=h+2
jZ=1
dJ:w=jZ+1
gE=int32(*_u8(a,uint32(ct)))
mY=int32(*_u8(a,uint32(gE)+uint32(_consts[111])))
if uint32(mY)<3{ct=ct+1
jZ=w
goto dJ
}
mZ=int32(*_u8(a,uint32(gE)+uint32(_consts[112])))
if mZ&70!=0{goto dK
}
*_i32(a,uint32(b))=60
m0=int32(*_u8(a,uint32(h+base.I32_wrap_i64(w)-1)))
rc=int64(*_u8(a,uint32(m0)+uint32(_consts[96])))
gF=int32(*_u8(a,uint32(h)))
rd=int64(*_u8(a,uint32(gF)+uint32(_consts[96])))
re=base.I64_rem_s(w^(rc*3^rd<<2),int64(127))
gG=int32(*_u8(a,uint32(base.I32_wrap_i64(re))+uint32(_consts[113])))
if gG!=0{goto dL
}
ao:p=w
goto a
bJ: *_i32(a,uint32(b))=157
gA=int32(*_u8(a,uint32(h)+1))
if gA==0{goto dM
}
gB=gA
E=1
Z=bI
dN:cr=gB&255
mT=int32(*_u8(a,uint32(cr)+uint32(_consts[112])))
if mT&70!=0{goto dO
}
if cr!=40{goto ap
}
if Z<=0{goto ap
}
cs=h+base.I32_wrap_i64(E)+1
e2=E+1
dP:a7=int32(*_u8(a,uint32(cs)))
if a7==0{goto dQ
}
jV=e2+1
if a7!=41{goto dR
}
dS:if a7==41{ab=jV
goto v
}
dQ: *_i32(a,uint32(b))=186
p=e2
goto a
bK: *_i32(a,uint32(b))=157
cq=h+1
jT=bI
dT:jU=jT+1
mS=int32(*_u8(a,uint32(cq)))
if 246<=uint32((mS-58)&255){cq=cq+1
jT=jU
goto dT
}
ab=jU
goto v
dU:cp=h+1
e1=1
dV:gz=int32(*_u8(a,uint32(cp)))
if gz==0{goto dW
}
jS=e1+1
if gz!=93{cp=cp+1
e1=jS
goto dV
}
*_i32(a,uint32(b))=60
p=jS
goto a
af:gx=156
*_i32(a,uint32(b))=gx
gy=int32(*_u8(a,uint32(h)))
if gy!=48{goto Q
}
mO=int32(*_u8(a,uint32(h)+1))
if mO|32!=120{goto Q
}
mP=int32(*_u8(a,uint32(h)+2))
mQ=int32(*_u8(a,uint32(mP)+uint32(_consts[112])))
if mQ&8==0{goto Q
}
cn=h+3
e0=3
dX:co=int32(*_u8(a,uint32(cn)))
mR=int32(*_u8(a,uint32(co)+uint32(_consts[112])))
if mR&8==0{goto dY
}
dZ:cn=cn+1
e0=e0+1
goto dX
b4:mN=int32(*_u8(a,uint32(h)+1))
if 245<uint32((mN-58)&255){goto af
}
*_i32(a,uint32(b))=142
goto g
d0:if au==39{goto d1
}
*_i32(a,uint32(b))=60
p=bK
goto a
aq: *_i32(a,uint32(b))=186
p=jR
goto a
d2:eY=1
gv=gq
d3:if au==gv&255{goto d4
}
jQ=eY
d5:eZ=jQ+1
gw=int32(*_u8(a,uint32(h+base.I32_wrap_i64(eZ))))
if gw!=0{eY=eZ
gv=gw
goto d3
}
jR=eZ
goto aq
b3: *_i32(a,uint32(b))=115
goto g
b2: *_i32(a,uint32(b))=103
goto g
b1: *_i32(a,uint32(b))=25
goto g
bO:mL=int32(*_u8(a,uint32(h)+1))
if mL!=124{goto d6
}
*_i32(a,uint32(b))=112
p=2
goto a
bT:mK=int32(*_u8(a,uint32(h)+1))
if mK!=61{goto d7
}
*_i32(a,uint32(b))=53
p=2
goto a
bR:mJ=int32(*_u8(a,uint32(h)+1))
switch mJ-61{case 0:goto d8
case 1:goto d9
default:}
*_i32(a,uint32(b))=55
goto g
bQ:mI=int32(*_u8(a,uint32(h)+1))
switch mI-60{case 0:goto ea
case 1:goto eb
case 2:goto ec
default:}
*_i32(a,uint32(b))=57
goto g
bS: *_i32(a,uint32(b))=54
mH=int32(*_u8(a,uint32(h)+1))
if mH==61{goto ed
}
jP=1
ee:p=jP
goto a
b0: *_i32(a,uint32(b))=111
goto g
bU:mF=int32(*_u8(a,uint32(h)+1))
if mF!=42{goto am
}
gs=int32(*_u8(a,uint32(h)+2))
if gs==0{goto am
}
a6=h+3
bJ=3
gt=gs
ef:if gt&255==42{goto eg
}
eh:gu=int32(*_u8(a,uint32(a6)))
if gu==0{jO=bJ
goto ar
}
a6=a6+1
bJ=bJ+1
gt=gu
goto ef
bZ: *_i32(a,uint32(b))=109
goto g
bY: *_i32(a,uint32(b))=107
goto g
bX: *_i32(a,uint32(b))=1
goto g
bW: *_i32(a,uint32(b))=23
goto g
bV: *_i32(a,uint32(b))=22
goto g
bP:mC=int32(*_u8(a,uint32(h)+1))
switch mC-45{case 0:goto ei
default:case 17:goto ej
}
*_i32(a,uint32(b))=108
goto g
bL:cl=h+1
jL=bI
ek:jM=jL+1
mA=int32(*_u8(a,uint32(cl)))
gr=1
mB=int32(*_u8(a,uint32(mA)+uint32(_consts[112])))
if mB&gr!=0{cl=cl+gr
jL=jM
goto ek
}
*_i32(a,uint32(b))=184
p=jM
goto a
bM:gq=int32(*_u8(a,uint32(h)+1))
if gq!=0{goto d2
}
jR=1
goto aq
bN:if au!=93{goto dU
}
*_i32(a,uint32(b))=60
p=1
goto a
ej: *_i32(a,uint32(b))=113
mE=int32(*_u8(a,uint32(h)+2))
if mE==62{goto el
}
jN=2
em:p=jN
goto a
ei:cm=h+2
eX=2
en:mD=int32(*_u8(a,uint32(cm)))
switch mD{case 0,10:goto eo
default:}
cm=cm+1
eX=eX+1
goto en
eo: *_i32(a,uint32(b))=185
p=eX
goto a
el:jN=3
goto em
ar: *_i32(a,uint32(b))=185
p=jO
goto a
ep:jO=bJ+1
goto ar
eg:mG=int32(*_u8(a,uint32(a6)))
if mG==47{goto ep
}
goto eh
ed:jP=2
goto ee
ea: *_i32(a,uint32(b))=105
p=2
goto a
ec: *_i32(a,uint32(b))=53
p=2
goto a
eb: *_i32(a,uint32(b))=56
p=2
goto a
d9: *_i32(a,uint32(b))=106
p=2
goto a
d8: *_i32(a,uint32(b))=58
p=2
goto a
d7: *_i32(a,uint32(b))=186
goto g
d6: *_i32(a,uint32(b))=104
goto g
d4:bK=eY+1
mM=int32(*_u8(a,uint32(h+base.I32_wrap_i64(bK))))
if mM!=au{goto d0
}
jQ=bK
goto d5
d1: *_i32(a,uint32(b))=118
p=bK
goto a
dY:if co!=95{G=e0
ay=co
goto z
}
*_i32(a,uint32(b))=183
goto dZ
dW: *_i32(a,uint32(b))=186
p=e1
goto a
as: *_i32(a,uint32(b))=186
p=jY
goto a
dM:jY=1
goto as
eq:if e5!=0{ab=bL
goto v
}
jY=bL
goto as
R:goto eq
at:e4=jX+1
gD=int32(*_u8(a,uint32(h+base.I32_wrap_i64(e4))))
if gD!=0{gB=gD
E=e4
Z=e3
goto dN
}
bL=e4
e5=e3
goto R
dO:jX=E
e3=Z+1
goto at
ap:if cr!=58{bL=E
e5=Z
goto R
}
jW=E+1
mV=int32(*_u8(a,uint32(h+base.I32_wrap_i64(jW))))
if mV!=58{bL=E
e5=Z
goto R
}
jX=jW
e3=Z
goto at
dR:gC=1
mU=int32(*_u8(a,uint32(a7)+uint32(_consts[112])))
if mU&gC==0{cs=cs+gC
e2=jV
goto dP
}
goto dS
dK:F=w+1
goto o
au:m6=int32(*_u8(a,uint32(a8)+uint32(_consts[114])))
*_i32(a,uint32(b))=m6
goto ao
dL:gH=gG
er:a8=gH&255
rf=int64(*_u8(a,uint32(a8)+uint32(_consts[115])))
if w!=rf{goto H
}
cu=int32(*_u16(a,uint32(a8<<1)+uint32(_consts[116])))
m1=int32(*_u8(a,uint32(cu)+uint32(_consts[117])))
if gF&223!=m1{goto H
}
m2=int32(*_u8(a,uint32(cu)+uint32(_consts[118])))
m3=int32(*_u8(a,uint32(h)+1))
if m2!=m3&223{goto H
}
if w<3{goto au
}
j0=w-2
cv=h+2
cw=cu+24560834
es:m4=int32(*_u8(a,uint32(cw)))
m5=int32(*_u8(a,uint32(cv)))
if m4!=m5&223{goto H
}
gI=1
j1=j0-1
if j1!=0{j0=j1
cv=cv+gI
cw=cw+gI
goto es
}
goto au
H:gJ=int32(*_u8(a,uint32(a8)+uint32(_consts[119])))
if gJ!=0{gH=gJ
goto er
}
goto ao
av:p=j5+j4
goto a
dG:j3=1
if bM&j3==0{j4=bM
j5=j3
goto av
}
goto dH
et:j4=e6
j5=base.I64_extend_i32_u(base.B2i32(cz!=0))
goto av
an:goto et
aw:if(ax|32)&255!=101{G=aa
ay=ax
goto z
}
gU=h+gS
gV=int32(*_u8(a,uint32(gU+1)))
if uint32((gV-58)&255)<=245{goto eu
}
ev:if gT==156{goto ew
}
ex:cH=base.I32_wrap_i64(aa)+h+2
fa=aa+2
ey:cI=int32(*_u8(a,uint32(cH)))
if uint32((cI-58)&255)<=245{goto ez
}
eA:cH=cH+1
fa=fa+1
goto ey
ax:aw=gP
e8=bN
cD=154
cE=av
cB=aw
e7=e8
cC=cD
gQ=cE
ay:if cB==0{goto eB
}
cF=base.I32_wrap_i64(e7)
j8=e7
eC:gR=cF+1
e9=j8+1
cG=int32(*_u8(a,uint32(cF+(h+1))))
if 245<uint32((cG-58)&255){cF=gR
j8=e9
goto eC
}
if cG&255!=95{gS=gR
aa=e9
ax=cG
gT=gQ
goto aw
}
aw=0
e8=e9
cD=183
cB=aw
e7=e8
cC=cD
goto ay
eD:gP=1
goto ax
dC:gM=ba&255
if gM==95{gN=183
*_i32(a,uint32(b))=gN
gO=gN
goto dD
}
if gM!=46{gS=a9
aa=bN
ax=ba
gT=av
goto aw
}
if av!=156{goto eD
}
gP=0
goto ax
eB: *_i32(a,uint32(b))=cC
aw=1
cE=cC
cB=aw
gQ=cE
goto ay
eu:switch gV-43{case 0,2:default:G=aa
ay=ax
goto z
}
ne=int32(*_u8(a,uint32(gU+2)))
if uint32((ne-58)&255)<246{G=aa
ay=ax
goto z
}
goto ev
ew: *_i32(a,uint32(b))=154
goto ex
ez:if cI&255==95{*_i32(a,uint32(b))=183
goto eA
}
G=fa
ay=cI
goto z
eE:qk=m.G0
aT=qk-16
m.G0=aT
bC=0
eF: *_i32(a,uint32(aT)+12)=0
n=bC+dD
g=aT+12
cc=0
a4=1
aU=int32(*_u8(a,uint32(n)))
ql=int32(*_u8(a,uint32(aU)+uint32(_consts[111])))
switch ql{case 0:goto eG
case 1:goto eH
case 2,27:V=a4
goto s
case 3:goto az
case 4,5:goto eI
case 6:goto eJ
case 7:goto eK
case 8:goto eL
case 9:goto eM
case 10:goto eN
case 11:goto eO
case 12:goto eP
case 13:goto eQ
case 14:goto eR
case 15:goto eS
case 16:goto eT
case 17:goto eU
case 18:goto eV
case 19:goto eW
case 20:goto eX
case 21:goto eY
case 22:goto eZ
case 23:goto e0
case 24:goto e1
case 25:goto e2
case 26:goto e3
default:case 29:goto e4
case 30:goto e5
}
*_i32(a,uint32(g))=186
k:aq=1
A:u=aq
e:q4= *_i32(a,uint32(aT)+12)
if 4294967293<uint32(q4-186){bC=bC+base.I32_wrap_i64(u)
goto eF
}
m.G0=aT+16
q5= *_i32(a,uint32(l0))
q6= *_i32(a,uint32(q5)+20)
*_i32(a,uint32(o)+8)=a5
*_i32(a,uint32(o)+4)=v
jI=bC+Y
*_i32(a,uint32(o))=jI
*_i32(a,uint32(o)+12)=jI+v
if cj<0{goto e6
}
jJ=8606552
e7:q7=Fn23042(m,q6,jJ,o)
a=m.M
q8=m.ExcPending
if q8!=0{goto m
}
Fn22991(m,l0,q7,-1,1,15567)
a=m.M
q9=m.ExcPending
if q9!=0{goto m
}
goto u
B:n2=int32(*_u8(a,uint32(aD&255)+uint32(_consts[112])))
if n2&70==0{ae=J
goto w
}
*_i32(a,uint32(c))=186
c9=base.I32_wrap_i64(J)+i+1
kz=J
e8:kA=kz+1
n3=int32(*_u8(a,uint32(c9)))
n4=int32(*_u8(a,uint32(n3)+uint32(_consts[112])))
if n4&70!=0{c9=c9+1
kz=kA
goto e8
}
ae=kA
goto w
S:bg=0
bT=bO
bh=g8
aA=g7
e9:if uint32((bh-58)&255)<=245{goto fa
}
ho=aA
fb:n0=int32(*_u8(a,uint32(bg+(i+1))))
bg=bg+1
bT=bT+1
bh=n0
aA=ho
goto e9
p:c0=i+base.I32_wrap_i64(I)
kw=I-1
fc:kx=kw+1
nY=int32(*_u8(a,uint32(c0)))
nZ=int32(*_u8(a,uint32(nY)+uint32(_consts[112])))
if nZ&70!=0{c0=c0+1
kw=kx
goto fc
}
*_i32(a,uint32(c))=60
q=kx
goto b
aA: *_i32(a,uint32(c))=110
goto h
cz: *_i32(a,uint32(c))=186
q=0
goto b
cA:nW=int32(*_u8(a,uint32(i)+1))
if nW!=187{I=a0
goto p
}
nX=int32(*_u8(a,uint32(i)+2))
if nX!=191{I=a0
goto p
}
*_i32(a,uint32(c))=184
q=3
goto b
cb:nU=int32(*_u8(a,uint32(i)+1))
if nU!=39{I=a0
goto p
}
*_i32(a,uint32(c))=155
hk=i+1
ks=1
fd:bS=ks+1
cX=hk+1
hl=int32(*_u8(a,uint32(cX)))
nV=int32(*_u8(a,uint32(hl)+uint32(_consts[112])))
if nV&8!=0{hk=cX
ks=bS
goto fd
}
if hl==39{goto fe
}
ff: *_i32(a,uint32(c))=186
cY=cX
fk=bS
fg:cZ=int32(*_u8(a,uint32(cY)))
if cZ==0{goto aB
}
if cZ==39{goto aB
}
cY=cY+1
fk=fk+1
goto fg
cc:nJ=int32(*_u8(a,uint32(i)+1))
nK=int32(*_u8(a,uint32(nJ)+uint32(_consts[111])))
if 2<uint32(nK){I=a0
goto p
}
cT=i+2
kp=1
fh:x=kp+1
he=int32(*_u8(a,uint32(cT)))
nL=int32(*_u8(a,uint32(he)+uint32(_consts[111])))
if uint32(nL)<3{cT=cT+1
kp=x
goto fh
}
nM=int32(*_u8(a,uint32(he)+uint32(_consts[112])))
if nM&70!=0{goto fi
}
*_i32(a,uint32(c))=60
nN=int32(*_u8(a,uint32(i+base.I32_wrap_i64(x)-1)))
rg=int64(*_u8(a,uint32(nN)+uint32(_consts[96])))
hf=int32(*_u8(a,uint32(i)))
rh=int64(*_u8(a,uint32(hf)+uint32(_consts[96])))
ri=base.I64_rem_s(x^(rg*3^rh<<2),int64(127))
hg=int32(*_u8(a,uint32(base.I32_wrap_i64(ri))+uint32(_consts[113])))
if hg!=0{goto fj
}
aC:q=x
goto b
cd: *_i32(a,uint32(c))=157
ha=int32(*_u8(a,uint32(i)+1))
if ha==0{goto fk
}
hb=ha
H=1
ac=bO
fl:cR=hb&255
nG=int32(*_u8(a,uint32(cR)+uint32(_consts[112])))
if nG&70!=0{goto fm
}
if cR!=40{goto aD
}
if ac<=0{goto aD
}
cS=i+base.I32_wrap_i64(H)+1
fg=H+1
fn:be=int32(*_u8(a,uint32(cS)))
if be==0{goto fo
}
kl=fg+1
if be!=41{goto fp
}
fq:if be==41{ae=kl
goto w
}
fo: *_i32(a,uint32(c))=186
q=fg
goto b
ce: *_i32(a,uint32(c))=157
cQ=i+1
kj=bO
fr:kk=kj+1
nF=int32(*_u8(a,uint32(cQ)))
if 246<=uint32((nF-58)&255){cQ=cQ+1
kj=kk
goto fr
}
ae=kk
goto w
fs:cP=i+1
ff=1
ft:g9=int32(*_u8(a,uint32(cP)))
if g9==0{goto fu
}
ki=ff+1
if g9!=93{cP=cP+1
ff=ki
goto ft
}
*_i32(a,uint32(c))=60
q=ki
goto b
ah:g7=156
*_i32(a,uint32(c))=g7
g8=int32(*_u8(a,uint32(i)))
if g8!=48{goto S
}
nB=int32(*_u8(a,uint32(i)+1))
if nB|32!=120{goto S
}
nC=int32(*_u8(a,uint32(i)+2))
nD=int32(*_u8(a,uint32(nC)+uint32(_consts[112])))
if nD&8==0{goto S
}
cN=i+3
fe=3
fv:cO=int32(*_u8(a,uint32(cN)))
nE=int32(*_u8(a,uint32(cO)+uint32(_consts[112])))
if nE&8==0{goto fw
}
fx:cN=cN+1
fe=fe+1
goto fv
cy:nA=int32(*_u8(a,uint32(i)+1))
if 245<uint32((nA-58)&255){goto ah
}
*_i32(a,uint32(c))=142
goto h
fy:if az==39{goto fz
}
*_i32(a,uint32(c))=60
q=bQ
goto b
aE: *_i32(a,uint32(c))=186
q=kh
goto b
fA:fc=1
g5=g0
fB:if az==g5&255{goto fC
}
kg=fc
fD:fd=kg+1
g6=int32(*_u8(a,uint32(i+base.I32_wrap_i64(fd))))
if g6!=0{fc=fd
g5=g6
goto fB
}
kh=fd
goto aE
cx: *_i32(a,uint32(c))=115
goto h
cw: *_i32(a,uint32(c))=103
goto h
cv: *_i32(a,uint32(c))=25
goto h
ci:ny=int32(*_u8(a,uint32(i)+1))
if ny!=124{goto fE
}
*_i32(a,uint32(c))=112
q=2
goto b
cn:nx=int32(*_u8(a,uint32(i)+1))
if nx!=61{goto fF
}
*_i32(a,uint32(c))=53
q=2
goto b
cl:nw=int32(*_u8(a,uint32(i)+1))
switch nw-61{case 0:goto fG
case 1:goto fH
default:}
*_i32(a,uint32(c))=55
goto h
ck:nv=int32(*_u8(a,uint32(i)+1))
switch nv-60{case 0:goto fI
case 1:goto fJ
case 2:goto fK
default:}
*_i32(a,uint32(c))=57
goto h
cm: *_i32(a,uint32(c))=54
nu=int32(*_u8(a,uint32(i)+1))
if nu==61{goto fL
}
kf=1
fM:q=kf
goto b
cu: *_i32(a,uint32(c))=111
goto h
co:ns=int32(*_u8(a,uint32(i)+1))
if ns!=42{goto aA
}
g2=int32(*_u8(a,uint32(i)+2))
if g2==0{goto aA
}
bd=i+3
bP=3
g3=g2
fN:if g3&255==42{goto fO
}
fP:g4=int32(*_u8(a,uint32(bd)))
if g4==0{ke=bP
goto aF
}
bd=bd+1
bP=bP+1
g3=g4
goto fN
ct: *_i32(a,uint32(c))=109
goto h
cs: *_i32(a,uint32(c))=107
goto h
cr: *_i32(a,uint32(c))=1
goto h
cq: *_i32(a,uint32(c))=23
goto h
cp: *_i32(a,uint32(c))=22
goto h
cj:np=int32(*_u8(a,uint32(i)+1))
switch np-45{case 0:goto fQ
default:case 17:goto fR
}
*_i32(a,uint32(c))=108
goto h
cf:cL=i+1
kb=bO
fS:kc=kb+1
nn=int32(*_u8(a,uint32(cL)))
g1=1
no=int32(*_u8(a,uint32(nn)+uint32(_consts[112])))
if no&g1!=0{cL=cL+g1
kb=kc
goto fS
}
*_i32(a,uint32(c))=184
q=kc
goto b
cg:g0=int32(*_u8(a,uint32(i)+1))
if g0!=0{goto fA
}
kh=1
goto aE
ch:if az!=93{goto fs
}
*_i32(a,uint32(c))=60
q=1
goto b
fR: *_i32(a,uint32(c))=113
nr=int32(*_u8(a,uint32(i)+2))
if nr==62{goto fT
}
kd=2
fU:q=kd
goto b
fQ:cM=i+2
fb=2
fV:nq=int32(*_u8(a,uint32(cM)))
switch nq{case 0,10:goto fW
default:}
cM=cM+1
fb=fb+1
goto fV
fW: *_i32(a,uint32(c))=185
q=fb
goto b
fT:kd=3
goto fU
aF: *_i32(a,uint32(c))=185
q=ke
goto b
fX:ke=bP+1
goto aF
fO:nt=int32(*_u8(a,uint32(bd)))
if nt==47{goto fX
}
goto fP
fL:kf=2
goto fM
fI: *_i32(a,uint32(c))=105
q=2
goto b
fK: *_i32(a,uint32(c))=53
q=2
goto b
fJ: *_i32(a,uint32(c))=56
q=2
goto b
fH: *_i32(a,uint32(c))=106
q=2
goto b
fG: *_i32(a,uint32(c))=58
q=2
goto b
fF: *_i32(a,uint32(c))=186
goto h
fE: *_i32(a,uint32(c))=104
goto h
fC:bQ=fc+1
nz=int32(*_u8(a,uint32(i+base.I32_wrap_i64(bQ))))
if nz!=az{goto fy
}
kg=bQ
goto fD
fz: *_i32(a,uint32(c))=118
q=bQ
goto b
fw:if cO!=95{J=fe
aD=cO
goto B
}
*_i32(a,uint32(c))=183
goto fx
fu: *_i32(a,uint32(c))=186
q=ff
goto b
aG: *_i32(a,uint32(c))=186
q=ko
goto b
fk:ko=1
goto aG
fY:if fj!=0{ae=bR
goto w
}
ko=bR
goto aG
T:goto fY
aH:fi=kn+1
hd=int32(*_u8(a,uint32(i+base.I32_wrap_i64(fi))))
if hd!=0{hb=hd
H=fi
ac=fh
goto fl
}
bR=fi
fj=fh
goto T
fm:kn=H
fh=ac+1
goto aH
aD:if cR!=58{bR=H
fj=ac
goto T
}
km=H+1
nI=int32(*_u8(a,uint32(i+base.I32_wrap_i64(km))))
if nI!=58{bR=H
fj=ac
goto T
}
kn=km
fh=ac
goto aH
fp:hc=1
nH=int32(*_u8(a,uint32(be)+uint32(_consts[112])))
if nH&hc==0{cS=cS+hc
fg=kl
goto fn
}
goto fq
fi:I=x+1
goto p
aI:nT=int32(*_u8(a,uint32(bf)+uint32(_consts[114])))
*_i32(a,uint32(c))=nT
goto aC
fj:hh=hg
fZ:bf=hh&255
rj=int64(*_u8(a,uint32(bf)+uint32(_consts[115])))
if x!=rj{goto I
}
cU=int32(*_u16(a,uint32(bf<<1)+uint32(_consts[116])))
nO=int32(*_u8(a,uint32(cU)+uint32(_consts[117])))
if hf&223!=nO{goto I
}
nP=int32(*_u8(a,uint32(cU)+uint32(_consts[118])))
nQ=int32(*_u8(a,uint32(i)+1))
if nP!=nQ&223{goto I
}
if x<3{goto aI
}
kq=x-2
cV=i+2
cW=cU+24560834
f0:nR=int32(*_u8(a,uint32(cW)))
nS=int32(*_u8(a,uint32(cV)))
if nR!=nS&223{goto I
}
hi=1
kr=kq-1
if kr!=0{kq=kr
cV=cV+hi
cW=cW+hi
goto f0
}
goto aI
I:hj=int32(*_u8(a,uint32(bf)+uint32(_consts[119])))
if hj!=0{hh=hj
goto fZ
}
goto aC
aJ:q=kv+ku
goto b
fe:kt=1
if bS&kt==0{ku=bS
kv=kt
goto aJ
}
goto ff
f1:ku=fk
kv=base.I64_extend_i32_u(base.B2i32(cZ!=0))
goto aJ
aB:goto f1
aK:if(aC|32)&255!=101{J=ad
aD=aC
goto B
}
hu=i+hs
hv=int32(*_u8(a,uint32(hu+1)))
if uint32((hv-58)&255)<=245{goto f2
}
f3:if ht==156{goto f4
}
f5:c7=base.I32_wrap_i64(ad)+i+2
fo=ad+2
f6:c8=int32(*_u8(a,uint32(c7)))
if uint32((c8-58)&255)<=245{goto f7
}
f8:c7=c7+1
fo=fo+1
goto f6
aL:aB=hp
fm=bT
c3=154
c4=aA
c1=aB
fl=fm
c2=c3
hq=c4
aM:if c1==0{goto f9
}
c5=base.I32_wrap_i64(fl)
ky=fl
ga:hr=c5+1
fn=ky+1
c6=int32(*_u8(a,uint32(c5+(i+1))))
if 245<uint32((c6-58)&255){c5=hr
ky=fn
goto ga
}
if c6&255!=95{hs=hr
ad=fn
aC=c6
ht=hq
goto aK
}
aB=0
fm=fn
c3=183
c1=aB
fl=fm
c2=c3
goto aM
gb:hp=1
goto aL
fa:hm=bh&255
if hm==95{hn=183
*_i32(a,uint32(c))=hn
ho=hn
goto fb
}
if hm!=46{hs=bg
ad=bT
aC=bh
ht=aA
goto aK
}
if aA!=156{goto gb
}
hp=0
goto aL
f9: *_i32(a,uint32(c))=c2
aB=1
c4=c2
c1=aB
hq=c4
goto aM
f2:switch hv-43{case 0,2:default:J=ad
aD=aC
goto B
}
n1=int32(*_u8(a,uint32(hu+2)))
if uint32((n1-58)&255)<246{J=ad
aD=aC
goto B
}
goto f3
f4: *_i32(a,uint32(c))=154
goto f5
f7:if c8&255==95{*_i32(a,uint32(c))=183
goto f8
}
J=fo
aD=c8
goto B
gc:dC=dB
goto ai
C:oL=int32(*_u8(a,uint32(aI&255)+uint32(_consts[112])))
if oL&70==0{ah=N
goto x
}
*_i32(a,uint32(d))=186
dA=base.I32_wrap_i64(N)+j+1
kZ=N
gd:k0=kZ+1
oM=int32(*_u8(a,uint32(dA)))
oN=int32(*_u8(a,uint32(oM)+uint32(_consts[112])))
if oN&70!=0{dA=dA+1
kZ=k0
goto gd
}
ah=k0
goto x
U:bm=0
bZ=bU
bn=hF
aF=hE
ge:if uint32((bn-58)&255)<=245{goto gf
}
hV=aF
gg:oJ=int32(*_u8(a,uint32(bm+(j+1))))
bm=bm+1
bZ=bZ+1
bn=oJ
aF=hV
goto ge
q:dr=j+base.I32_wrap_i64(L)
kW=L-1
gh:kX=kW+1
oH=int32(*_u8(a,uint32(dr)))
oI=int32(*_u8(a,uint32(oH)+uint32(_consts[112])))
if oI&70!=0{dr=dr+1
kW=kX
goto gh
}
*_i32(a,uint32(d))=60
r=kX
goto c
aN: *_i32(a,uint32(d))=110
goto i
c0: *_i32(a,uint32(d))=186
r=0
goto c
c1:oF=int32(*_u8(a,uint32(j)+1))
if oF!=187{L=a1
goto q
}
oG=int32(*_u8(a,uint32(j)+2))
if oG!=191{L=a1
goto q
}
*_i32(a,uint32(d))=184
r=3
goto c
cC:oD=int32(*_u8(a,uint32(j)+1))
if oD!=39{L=a1
goto q
}
*_i32(a,uint32(d))=155
hR=j+1
kS=1
gi:bY=kS+1
do=hR+1
hS=int32(*_u8(a,uint32(do)))
oE=int32(*_u8(a,uint32(hS)+uint32(_consts[112])))
if oE&8!=0{hR=do
kS=bY
goto gi
}
if hS==39{goto gj
}
gk: *_i32(a,uint32(d))=186
dp=do
fy=bY
gl:dq=int32(*_u8(a,uint32(dp)))
if dq==0{goto aO
}
if dq==39{goto aO
}
dp=dp+1
fy=fy+1
goto gl
cD:os=int32(*_u8(a,uint32(j)+1))
ot=int32(*_u8(a,uint32(os)+uint32(_consts[111])))
if 2<uint32(ot){L=a1
goto q
}
dk=j+2
kP=1
gm:y=kP+1
hL=int32(*_u8(a,uint32(dk)))
ou=int32(*_u8(a,uint32(hL)+uint32(_consts[111])))
if uint32(ou)<3{dk=dk+1
kP=y
goto gm
}
ov=int32(*_u8(a,uint32(hL)+uint32(_consts[112])))
if ov&70!=0{goto gn
}
*_i32(a,uint32(d))=60
ow=int32(*_u8(a,uint32(j+base.I32_wrap_i64(y)-1)))
rk=int64(*_u8(a,uint32(ow)+uint32(_consts[96])))
hM=int32(*_u8(a,uint32(j)))
rl=int64(*_u8(a,uint32(hM)+uint32(_consts[96])))
rm=base.I64_rem_s(y^(rk*3^rl<<2),int64(127))
hN=int32(*_u8(a,uint32(base.I32_wrap_i64(rm))+uint32(_consts[113])))
if hN!=0{goto gp
}
aP:r=y
goto c
cE: *_i32(a,uint32(d))=157
hH=int32(*_u8(a,uint32(j)+1))
if hH==0{goto gq
}
hI=hH
K=1
af=bU
gr:di=hI&255
op=int32(*_u8(a,uint32(di)+uint32(_consts[112])))
if op&70!=0{goto gs
}
if di!=40{goto aQ
}
if af<=0{goto aQ
}
dj=j+base.I32_wrap_i64(K)+1
fu=K+1
gt:bk=int32(*_u8(a,uint32(dj)))
if bk==0{goto gu
}
kL=fu+1
if bk!=41{goto gv
}
gw:if bk==41{ah=kL
goto x
}
gu: *_i32(a,uint32(d))=186
r=fu
goto c
cF: *_i32(a,uint32(d))=157
dh=j+1
kJ=bU
gx:kK=kJ+1
oo=int32(*_u8(a,uint32(dh)))
if 246<=uint32((oo-58)&255){dh=dh+1
kJ=kK
goto gx
}
ah=kK
goto x
gy:dg=j+1
ft=1
gz:hG=int32(*_u8(a,uint32(dg)))
if hG==0{goto gA
}
kI=ft+1
if hG!=93{dg=dg+1
ft=kI
goto gz
}
*_i32(a,uint32(d))=60
r=kI
goto c
aj:hE=156
*_i32(a,uint32(d))=hE
hF=int32(*_u8(a,uint32(j)))
if hF!=48{goto U
}
ok=int32(*_u8(a,uint32(j)+1))
if ok|32!=120{goto U
}
ol=int32(*_u8(a,uint32(j)+2))
om=int32(*_u8(a,uint32(ol)+uint32(_consts[112])))
if om&8==0{goto U
}
de=j+3
fs=3
gB:df=int32(*_u8(a,uint32(de)))
on=int32(*_u8(a,uint32(df)+uint32(_consts[112])))
if on&8==0{goto gC
}
gD:de=de+1
fs=fs+1
goto gB
cZ:oj=int32(*_u8(a,uint32(j)+1))
if 245<uint32((oj-58)&255){goto aj
}
*_i32(a,uint32(d))=142
goto i
gE:if aE==39{goto gF
}
*_i32(a,uint32(d))=60
r=bW
goto c
aR: *_i32(a,uint32(d))=186
r=kH
goto c
gG:fq=1
hC=hx
gH:if aE==hC&255{goto gI
}
kG=fq
gJ:fr=kG+1
hD=int32(*_u8(a,uint32(j+base.I32_wrap_i64(fr))))
if hD!=0{fq=fr
hC=hD
goto gH
}
kH=fr
goto aR
cY: *_i32(a,uint32(d))=115
goto i
cX: *_i32(a,uint32(d))=103
goto i
cW: *_i32(a,uint32(d))=25
goto i
cJ:oh=int32(*_u8(a,uint32(j)+1))
if oh!=124{goto gK
}
*_i32(a,uint32(d))=112
r=2
goto c
cO:og=int32(*_u8(a,uint32(j)+1))
if og!=61{goto gL
}
*_i32(a,uint32(d))=53
r=2
goto c
cM:of=int32(*_u8(a,uint32(j)+1))
switch of-61{case 0:goto gM
case 1:goto gN
default:}
*_i32(a,uint32(d))=55
goto i
cL:oe=int32(*_u8(a,uint32(j)+1))
switch oe-60{case 0:goto gO
case 1:goto gP
case 2:goto gQ
default:}
*_i32(a,uint32(d))=57
goto i
cN: *_i32(a,uint32(d))=54
od=int32(*_u8(a,uint32(j)+1))
if od==61{goto gR
}
kF=1
gS:r=kF
goto c
cV: *_i32(a,uint32(d))=111
goto i
cP:ob=int32(*_u8(a,uint32(j)+1))
if ob!=42{goto aN
}
hz=int32(*_u8(a,uint32(j)+2))
if hz==0{goto aN
}
bj=j+3
bV=3
hA=hz
gT:if hA&255==42{goto gU
}
gV:hB=int32(*_u8(a,uint32(bj)))
if hB==0{kE=bV
goto aS
}
bj=bj+1
bV=bV+1
hA=hB
goto gT
cU: *_i32(a,uint32(d))=109
goto i
cT: *_i32(a,uint32(d))=107
goto i
cS: *_i32(a,uint32(d))=1
goto i
cR: *_i32(a,uint32(d))=23
goto i
cQ: *_i32(a,uint32(d))=22
goto i
cK:n8=int32(*_u8(a,uint32(j)+1))
switch n8-45{case 0:goto gW
default:case 17:goto gX
}
*_i32(a,uint32(d))=108
goto i
cG:dc=j+1
kB=bU
gY:kC=kB+1
n6=int32(*_u8(a,uint32(dc)))
hy=1
n7=int32(*_u8(a,uint32(n6)+uint32(_consts[112])))
if n7&hy!=0{dc=dc+hy
kB=kC
goto gY
}
*_i32(a,uint32(d))=184
r=kC
goto c
cH:hx=int32(*_u8(a,uint32(j)+1))
if hx!=0{goto gG
}
kH=1
goto aR
cI:if aE!=93{goto gy
}
*_i32(a,uint32(d))=60
r=1
goto c
gX: *_i32(a,uint32(d))=113
oa=int32(*_u8(a,uint32(j)+2))
if oa==62{goto gZ
}
kD=2
g0:r=kD
goto c
gW:dd=j+2
fp=2
g1:n9=int32(*_u8(a,uint32(dd)))
switch n9{case 0,10:goto g2
default:}
dd=dd+1
fp=fp+1
goto g1
g2: *_i32(a,uint32(d))=185
r=fp
goto c
gZ:kD=3
goto g0
aS: *_i32(a,uint32(d))=185
r=kE
goto c
g3:kE=bV+1
goto aS
gU:oc=int32(*_u8(a,uint32(bj)))
if oc==47{goto g3
}
goto gV
gR:kF=2
goto gS
gO: *_i32(a,uint32(d))=105
r=2
goto c
gQ: *_i32(a,uint32(d))=53
r=2
goto c
gP: *_i32(a,uint32(d))=56
r=2
goto c
gN: *_i32(a,uint32(d))=106
r=2
goto c
gM: *_i32(a,uint32(d))=58
r=2
goto c
gL: *_i32(a,uint32(d))=186
goto i
gK: *_i32(a,uint32(d))=104
goto i
gI:bW=fq+1
oi=int32(*_u8(a,uint32(j+base.I32_wrap_i64(bW))))
if oi!=aE{goto gE
}
kG=bW
goto gJ
gF: *_i32(a,uint32(d))=118
r=bW
goto c
gC:if df!=95{N=fs
aI=df
goto C
}
*_i32(a,uint32(d))=183
goto gD
gA: *_i32(a,uint32(d))=186
r=ft
goto c
aT: *_i32(a,uint32(d))=186
r=kO
goto c
gq:kO=1
goto aT
g4:if fx!=0{ah=bX
goto x
}
kO=bX
goto aT
V:goto g4
aU:fw=kN+1
hK=int32(*_u8(a,uint32(j+base.I32_wrap_i64(fw))))
if hK!=0{hI=hK
K=fw
af=fv
goto gr
}
bX=fw
fx=fv
goto V
gs:kN=K
fv=af+1
goto aU
aQ:if di!=58{bX=K
fx=af
goto V
}
kM=K+1
or=int32(*_u8(a,uint32(j+base.I32_wrap_i64(kM))))
if or!=58{bX=K
fx=af
goto V
}
kN=kM
fv=af
goto aU
gv:hJ=1
oq=int32(*_u8(a,uint32(bk)+uint32(_consts[112])))
if oq&hJ==0{dj=dj+hJ
fu=kL
goto gt
}
goto gw
gn:L=y+1
goto q
aV:oC=int32(*_u8(a,uint32(bl)+uint32(_consts[114])))
*_i32(a,uint32(d))=oC
goto aP
gp:hO=hN
g5:bl=hO&255
rn=int64(*_u8(a,uint32(bl)+uint32(_consts[115])))
if y!=rn{goto J
}
dl=int32(*_u16(a,uint32(bl<<1)+uint32(_consts[116])))
ox=int32(*_u8(a,uint32(dl)+uint32(_consts[117])))
if hM&223!=ox{goto J
}
oy=int32(*_u8(a,uint32(dl)+uint32(_consts[118])))
oz=int32(*_u8(a,uint32(j)+1))
if oy!=oz&223{goto J
}
if y<3{goto aV
}
kQ=y-2
dm=j+2
dn=dl+24560834
g6:oA=int32(*_u8(a,uint32(dn)))
oB=int32(*_u8(a,uint32(dm)))
if oA!=oB&223{goto J
}
hP=1
kR=kQ-1
if kR!=0{kQ=kR
dm=dm+hP
dn=dn+hP
goto g6
}
goto aV
J:hQ=int32(*_u8(a,uint32(bl)+uint32(_consts[119])))
if hQ!=0{hO=hQ
goto g5
}
goto aP
aW:r=kV+kU
goto c
gj:kT=1
if bY&kT==0{kU=bY
kV=kT
goto aW
}
goto gk
g7:kU=fy
kV=base.I64_extend_i32_u(base.B2i32(dq!=0))
goto aW
aO:goto g7
aX:if(aH|32)&255!=101{N=ag
aI=aH
goto C
}
h1=j+hZ
h2=int32(*_u8(a,uint32(h1+1)))
if uint32((h2-58)&255)<=245{goto g8
}
g9:if h0==156{goto ha
}
hb:dy=base.I32_wrap_i64(ag)+j+2
fC=ag+2
hc:dz=int32(*_u8(a,uint32(dy)))
if uint32((dz-58)&255)<=245{goto hd
}
he:dy=dy+1
fC=fC+1
goto hc
aY:aG=hW
fA=bZ
du=154
dv=aF
ds=aG
fz=fA
dt=du
hX=dv
aZ:if ds==0{goto hf
}
dw=base.I32_wrap_i64(fz)
kY=fz
hg:hY=dw+1
fB=kY+1
dx=int32(*_u8(a,uint32(dw+(j+1))))
if 245<uint32((dx-58)&255){dw=hY
kY=fB
goto hg
}
if dx&255!=95{hZ=hY
ag=fB
aH=dx
h0=hX
goto aX
}
aG=0
fA=fB
du=183
ds=aG
fz=fA
dt=du
goto aZ
hh:hW=1
goto aY
gf:hT=bn&255
if hT==95{hU=183
*_i32(a,uint32(d))=hU
hV=hU
goto gg
}
if hT!=46{hZ=bm
ag=bZ
aH=bn
h0=aF
goto aX
}
if aF!=156{goto hh
}
hW=0
goto aY
hf: *_i32(a,uint32(d))=dt
aG=1
dv=dt
ds=aG
hX=dv
goto aZ
g8:switch h2-43{case 0,2:default:N=ag
aI=aH
goto C
}
oK=int32(*_u8(a,uint32(h1+2)))
if uint32((oK-58)&255)<246{N=ag
aI=aH
goto C
}
goto g9
ha: *_i32(a,uint32(d))=154
goto hb
hd:if dz&255==95{*_i32(a,uint32(d))=183
goto he
}
N=fC
aI=dz
goto C
P:if 0<bo{db=dB
bi=bo
goto cB
}
goto gc
c3: *_i32(a,uint32(o)+44)=22
bo=bi-1
goto P
c2:bo=bi+1
goto P
dy:jb=bc+1
if bc<cj{bb=Y
bc=jb
goto ag
}
if base.B2i32(bB!=23)&base.B2i32(cj<0)!=0{bb=Y
bc=jb
goto ag
}
goto eE
D:pu=int32(*_u8(a,uint32(aN&255)+uint32(_consts[112])))
if pu&70==0{ak=Q
goto y
}
*_i32(a,uint32(e))=186
d3=base.I32_wrap_i64(Q)+k+1
lp=Q
hi:lq=lp+1
pv=int32(*_u8(a,uint32(d3)))
pw=int32(*_u8(a,uint32(pv)+uint32(_consts[112])))
if pw&70!=0{d3=d3+1
lp=lq
goto hi
}
ak=lq
goto y
W:bs=0
b5=b0
bt=id
aK=ic
hj:if uint32((bt-58)&255)<=245{goto hk
}
iu=aK
hl:ps=int32(*_u8(a,uint32(bs+(k+1))))
bs=bs+1
b5=b5+1
bt=ps
aK=iu
goto hj
r:dU=k+base.I32_wrap_i64(P)
lm=P-1
hm:ln=lm+1
pq=int32(*_u8(a,uint32(dU)))
pr=int32(*_u8(a,uint32(pq)+uint32(_consts[112])))
if pr&70!=0{dU=dU+1
lm=ln
goto hm
}
*_i32(a,uint32(e))=60
s=ln
goto d
a0: *_i32(a,uint32(e))=110
goto j
du: *_i32(a,uint32(e))=186
s=0
goto d
dv:po=int32(*_u8(a,uint32(k)+1))
if po!=187{P=a2
goto r
}
pp=int32(*_u8(a,uint32(k)+2))
if pp!=191{P=a2
goto r
}
*_i32(a,uint32(e))=184
s=3
goto d
c6:pm=int32(*_u8(a,uint32(k)+1))
if pm!=39{P=a2
goto r
}
*_i32(a,uint32(e))=155
iq=k+1
li=1
hn:b4=li+1
dR=iq+1
ir=int32(*_u8(a,uint32(dR)))
pn=int32(*_u8(a,uint32(ir)+uint32(_consts[112])))
if pn&8!=0{iq=dR
li=b4
goto hn
}
if ir==39{goto ho
}
hp: *_i32(a,uint32(e))=186
dS=dR
fM=b4
hq:dT=int32(*_u8(a,uint32(dS)))
if dT==0{goto a1
}
if dT==39{goto a1
}
dS=dS+1
fM=fM+1
goto hq
c7:pb=int32(*_u8(a,uint32(k)+1))
pc=int32(*_u8(a,uint32(pb)+uint32(_consts[111])))
if 2<uint32(pc){P=a2
goto r
}
dN=k+2
lf=1
hr:z=lf+1
ik=int32(*_u8(a,uint32(dN)))
pd=int32(*_u8(a,uint32(ik)+uint32(_consts[111])))
if uint32(pd)<3{dN=dN+1
lf=z
goto hr
}
pe=int32(*_u8(a,uint32(ik)+uint32(_consts[112])))
if pe&70!=0{goto hs
}
*_i32(a,uint32(e))=60
pf=int32(*_u8(a,uint32(k+base.I32_wrap_i64(z)-1)))
ro=int64(*_u8(a,uint32(pf)+uint32(_consts[96])))
il=int32(*_u8(a,uint32(k)))
rp=int64(*_u8(a,uint32(il)+uint32(_consts[96])))
rq=base.I64_rem_s(z^(ro*3^rp<<2),int64(127))
im=int32(*_u8(a,uint32(base.I32_wrap_i64(rq))+uint32(_consts[113])))
if im!=0{goto ht
}
a2:s=z
goto d
c8: *_i32(a,uint32(e))=157
ig=int32(*_u8(a,uint32(k)+1))
if ig==0{goto hu
}
ih=ig
O=1
ai=b0
hv:dL=ih&255
o8=int32(*_u8(a,uint32(dL)+uint32(_consts[112])))
if o8&70!=0{goto hw
}
if dL!=40{goto a3
}
if ai<=0{goto a3
}
dM=k+base.I32_wrap_i64(O)+1
fI=O+1
hx:bq=int32(*_u8(a,uint32(dM)))
if bq==0{goto hy
}
lb=fI+1
if bq!=41{goto hz
}
hA:if bq==41{ak=lb
goto y
}
hy: *_i32(a,uint32(e))=186
s=fI
goto d
c9: *_i32(a,uint32(e))=157
dK=k+1
k9=b0
hB:la=k9+1
o7=int32(*_u8(a,uint32(dK)))
if 246<=uint32((o7-58)&255){dK=dK+1
k9=la
goto hB
}
ak=la
goto y
hC:dJ=k+1
fH=1
hD:ie=int32(*_u8(a,uint32(dJ)))
if ie==0{goto hE
}
k8=fH+1
if ie!=93{dJ=dJ+1
fH=k8
goto hD
}
*_i32(a,uint32(e))=60
s=k8
goto d
ak:ic=156
*_i32(a,uint32(e))=ic
id=int32(*_u8(a,uint32(k)))
if id!=48{goto W
}
o3=int32(*_u8(a,uint32(k)+1))
if o3|32!=120{goto W
}
o4=int32(*_u8(a,uint32(k)+2))
o5=int32(*_u8(a,uint32(o4)+uint32(_consts[112])))
if o5&8==0{goto W
}
dH=k+3
fG=3
hF:dI=int32(*_u8(a,uint32(dH)))
o6=int32(*_u8(a,uint32(dI)+uint32(_consts[112])))
if o6&8==0{goto hG
}
hH:dH=dH+1
fG=fG+1
goto hF
dt:o2=int32(*_u8(a,uint32(k)+1))
if 245<uint32((o2-58)&255){goto ak
}
*_i32(a,uint32(e))=142
goto j
hI:if aJ==39{goto hJ
}
*_i32(a,uint32(e))=60
s=b2
goto d
a4: *_i32(a,uint32(e))=186
s=k7
goto d
hK:fE=1
ia=h5
hL:if aJ==ia&255{goto hM
}
k6=fE
hN:fF=k6+1
ib=int32(*_u8(a,uint32(k+base.I32_wrap_i64(fF))))
if ib!=0{fE=fF
ia=ib
goto hL
}
k7=fF
goto a4
ds: *_i32(a,uint32(e))=115
goto j
dr: *_i32(a,uint32(e))=103
goto j
dq: *_i32(a,uint32(e))=25
goto j
dd:o0=int32(*_u8(a,uint32(k)+1))
if o0!=124{goto hO
}
*_i32(a,uint32(e))=112
s=2
goto d
di:oZ=int32(*_u8(a,uint32(k)+1))
if oZ!=61{goto hP
}
*_i32(a,uint32(e))=53
s=2
goto d
dg:oY=int32(*_u8(a,uint32(k)+1))
switch oY-61{case 0:goto hQ
case 1:goto hR
default:}
*_i32(a,uint32(e))=55
goto j
df:oX=int32(*_u8(a,uint32(k)+1))
switch oX-60{case 0:goto hS
case 1:goto hT
case 2:goto hU
default:}
*_i32(a,uint32(e))=57
goto j
dh: *_i32(a,uint32(e))=54
oW=int32(*_u8(a,uint32(k)+1))
if oW==61{goto hV
}
k5=1
hW:s=k5
goto d
dp: *_i32(a,uint32(e))=111
goto j
dj:oU=int32(*_u8(a,uint32(k)+1))
if oU!=42{goto a0
}
h7=int32(*_u8(a,uint32(k)+2))
if h7==0{goto a0
}
bp=k+3
b1=3
h8=h7
hX:if h8&255==42{goto hY
}
hZ:h9=int32(*_u8(a,uint32(bp)))
if h9==0{k4=b1
goto a5
}
bp=bp+1
b1=b1+1
h8=h9
goto hX
do: *_i32(a,uint32(e))=109
goto j
dn: *_i32(a,uint32(e))=107
goto j
dm: *_i32(a,uint32(e))=1
goto j
dl: *_i32(a,uint32(e))=23
goto j
dk: *_i32(a,uint32(e))=22
goto j
de:oR=int32(*_u8(a,uint32(k)+1))
switch oR-45{case 0:goto h0
default:case 17:goto h1
}
*_i32(a,uint32(e))=108
goto j
da:dF=k+1
k1=b0
h2:k2=k1+1
oP=int32(*_u8(a,uint32(dF)))
h6=1
oQ=int32(*_u8(a,uint32(oP)+uint32(_consts[112])))
if oQ&h6!=0{dF=dF+h6
k1=k2
goto h2
}
*_i32(a,uint32(e))=184
s=k2
goto d
db:h5=int32(*_u8(a,uint32(k)+1))
if h5!=0{goto hK
}
k7=1
goto a4
dc:if aJ!=93{goto hC
}
*_i32(a,uint32(e))=60
s=1
goto d
h1: *_i32(a,uint32(e))=113
oT=int32(*_u8(a,uint32(k)+2))
if oT==62{goto h3
}
k3=2
h4:s=k3
goto d
h0:dG=k+2
fD=2
h5:oS=int32(*_u8(a,uint32(dG)))
switch oS{case 0,10:goto h6
default:}
dG=dG+1
fD=fD+1
goto h5
h6: *_i32(a,uint32(e))=185
s=fD
goto d
h3:k3=3
goto h4
a5: *_i32(a,uint32(e))=185
s=k4
goto d
h7:k4=b1+1
goto a5
hY:oV=int32(*_u8(a,uint32(bp)))
if oV==47{goto h7
}
goto hZ
hV:k5=2
goto hW
hS: *_i32(a,uint32(e))=105
s=2
goto d
hU: *_i32(a,uint32(e))=53
s=2
goto d
hT: *_i32(a,uint32(e))=56
s=2
goto d
hR: *_i32(a,uint32(e))=106
s=2
goto d
hQ: *_i32(a,uint32(e))=58
s=2
goto d
hP: *_i32(a,uint32(e))=186
goto j
hO: *_i32(a,uint32(e))=104
goto j
hM:b2=fE+1
o1=int32(*_u8(a,uint32(k+base.I32_wrap_i64(b2))))
if o1!=aJ{goto hI
}
k6=b2
goto hN
hJ: *_i32(a,uint32(e))=118
s=b2
goto d
hG:if dI!=95{Q=fG
aN=dI
goto D
}
*_i32(a,uint32(e))=183
goto hH
hE: *_i32(a,uint32(e))=186
s=fH
goto d
a6: *_i32(a,uint32(e))=186
s=le
goto d
hu:le=1
goto a6
h8:if fL!=0{ak=b3
goto y
}
le=b3
goto a6
X:goto h8
a7:fK=ld+1
ij=int32(*_u8(a,uint32(k+base.I32_wrap_i64(fK))))
if ij!=0{ih=ij
O=fK
ai=fJ
goto hv
}
b3=fK
fL=fJ
goto X
hw:ld=O
fJ=ai+1
goto a7
a3:if dL!=58{b3=O
fL=ai
goto X
}
lc=O+1
pa=int32(*_u8(a,uint32(k+base.I32_wrap_i64(lc))))
if pa!=58{b3=O
fL=ai
goto X
}
ld=lc
fJ=ai
goto a7
hz:ii=1
o9=int32(*_u8(a,uint32(bq)+uint32(_consts[112])))
if o9&ii==0{dM=dM+ii
fI=lb
goto hx
}
goto hA
hs:P=z+1
goto r
a8:pl=int32(*_u8(a,uint32(br)+uint32(_consts[114])))
*_i32(a,uint32(e))=pl
goto a2
ht:in=im
h9:br=in&255
rr=int64(*_u8(a,uint32(br)+uint32(_consts[115])))
if z!=rr{goto K
}
dO=int32(*_u16(a,uint32(br<<1)+uint32(_consts[116])))
pg=int32(*_u8(a,uint32(dO)+uint32(_consts[117])))
if il&223!=pg{goto K
}
ph=int32(*_u8(a,uint32(dO)+uint32(_consts[118])))
pi=int32(*_u8(a,uint32(k)+1))
if ph!=pi&223{goto K
}
if z<3{goto a8
}
lg=z-2
dP=k+2
dQ=dO+24560834
ia:pj=int32(*_u8(a,uint32(dQ)))
pk=int32(*_u8(a,uint32(dP)))
if pj!=pk&223{goto K
}
io=1
lh=lg-1
if lh!=0{lg=lh
dP=dP+io
dQ=dQ+io
goto ia
}
goto a8
K:ip=int32(*_u8(a,uint32(br)+uint32(_consts[119])))
if ip!=0{in=ip
goto h9
}
goto a2
a9:s=ll+lk
goto d
ho:lj=1
if b4&lj==0{lk=b4
ll=lj
goto a9
}
goto hp
ib:lk=fM
ll=base.I64_extend_i32_u(base.B2i32(dT!=0))
goto a9
a1:goto ib
ba:if(aM|32)&255!=101{Q=aj
aN=aM
goto D
}
iA=k+iy
iB=int32(*_u8(a,uint32(iA+1)))
if uint32((iB-58)&255)<=245{goto ic
}
id:if iz==156{goto ie
}
ig:d1=base.I32_wrap_i64(aj)+k+2
fQ=aj+2
ih:d2=int32(*_u8(a,uint32(d1)))
if uint32((d2-58)&255)<=245{goto ii
}
ij:d1=d1+1
fQ=fQ+1
goto ih
bb:aL=iv
fO=b5
dX=154
dY=aK
dV=aL
fN=fO
dW=dX
iw=dY
bc:if dV==0{goto ik
}
dZ=base.I32_wrap_i64(fN)
lo=fN
il:ix=dZ+1
fP=lo+1
d0=int32(*_u8(a,uint32(dZ+(k+1))))
if 245<uint32((d0-58)&255){dZ=ix
lo=fP
goto il
}
if d0&255!=95{iy=ix
aj=fP
aM=d0
iz=iw
goto ba
}
aL=0
fO=fP
dX=183
dV=aL
fN=fO
dW=dX
goto bc
im:iv=1
goto bb
hk:is=bt&255
if is==95{it=183
*_i32(a,uint32(e))=it
iu=it
goto hl
}
if is!=46{iy=bs
aj=b5
aM=bt
iz=aK
goto ba
}
if aK!=156{goto im
}
iv=0
goto bb
ik: *_i32(a,uint32(e))=dW
aL=1
dY=dW
dV=aL
iw=dY
goto bc
ic:switch iB-43{case 0,2:default:Q=aj
aN=aM
goto D
}
pt=int32(*_u8(a,uint32(iA+2)))
if uint32((pt-58)&255)<246{Q=aj
aN=aM
goto D
}
goto id
ie: *_i32(a,uint32(e))=154
goto ig
ii:if d2&255==95{*_i32(a,uint32(e))=183
goto ij
}
Q=fQ
aN=d2
goto D
al:Y=ja+Y
goto c4
dw:bu=1
d6=d4
in:l=d6+dD
f=o+44
b6=0
a3=1
aO=int32(*_u8(a,uint32(l)))
px=int32(*_u8(a,uint32(aO)+uint32(_consts[111])))
switch px{case 0:goto io
case 1:goto ip
case 2,27:S=a3
goto t
case 3:goto bd
case 4,5:goto iq
case 6:goto ir
case 7:goto is
case 8:goto it
case 9:goto iu
case 10:goto iv
case 11:goto iw
case 12:goto ix
case 13:goto iy
case 14:goto iz
case 15:goto iA
case 16:goto iB
case 17:goto iC
case 18:goto iD
case 19:goto iE
case 20:goto iF
case 21:goto iG
case 22:goto iH
case 23:goto iI
case 24:goto iJ
case 25:goto iK
case 26:goto iL
default:case 29:goto iM
case 30:goto iN
}
*_i32(a,uint32(f))=186
l:an=1
E:t=an
f:ew= *_i32(a,uint32(o)+44)
switch ew-22{case 0:goto iO
case 1:goto iP
default:}
if ew!=186{bA=bu
ex=ew
goto Y
}
goto dz
iQ:ja=i9
bB=ex
goto dx
F:qd=int32(*_u8(a,uint32(aS&255)+uint32(_consts[112])))
if qd&70==0{an=T
goto E
}
*_i32(a,uint32(f))=186
ev=base.I32_wrap_i64(T)+l+1
lP=T
iR:lQ=lP+1
qe=int32(*_u8(a,uint32(ev)))
qf=int32(*_u8(a,uint32(qe)+uint32(_consts[112])))
if qf&70!=0{ev=ev+1
lP=lQ
goto iR
}
an=lQ
goto E
Z:by=0
cb=b6
bz=iK
aP=iJ
iS:if uint32((bz-58)&255)<=245{goto iT
}
i0=aP
iU:qb=int32(*_u8(a,uint32(by+(l+1))))
by=by+1
cb=cb+1
bz=qb
aP=i0
goto iS
t:em=l+base.I32_wrap_i64(S)
lM=S-1
iV:lN=lM+1
p9=int32(*_u8(a,uint32(em)))
qa=int32(*_u8(a,uint32(p9)+uint32(_consts[112])))
if qa&70!=0{em=em+1
lM=lN
goto iV
}
*_i32(a,uint32(f))=60
t=lN
goto f
be: *_i32(a,uint32(f))=110
goto l
iM: *_i32(a,uint32(f))=186
t=0
goto f
iN:p7=int32(*_u8(a,uint32(l)+1))
if p7!=187{S=a3
goto t
}
p8=int32(*_u8(a,uint32(l)+2))
if p8!=191{S=a3
goto t
}
*_i32(a,uint32(f))=184
t=3
goto f
io:p5=int32(*_u8(a,uint32(l)+1))
if p5!=39{S=a3
goto t
}
*_i32(a,uint32(f))=155
iW=l+1
lI=1
iW:ca=lI+1
ej=iW+1
iX=int32(*_u8(a,uint32(ej)))
p6=int32(*_u8(a,uint32(iX)+uint32(_consts[112])))
if p6&8!=0{iW=ej
lI=ca
goto iW
}
if iX==39{goto iX
}
iY: *_i32(a,uint32(f))=186
ek=ej
f0=ca
iZ:el=int32(*_u8(a,uint32(ek)))
if el==0{goto bf
}
if el==39{goto bf
}
ek=ek+1
f0=f0+1
goto iZ
ip:pU=int32(*_u8(a,uint32(l)+1))
pV=int32(*_u8(a,uint32(pU)+uint32(_consts[111])))
if 2<uint32(pV){S=a3
goto t
}
ef=l+2
lF=1
i0:A=lF+1
iQ=int32(*_u8(a,uint32(ef)))
pW=int32(*_u8(a,uint32(iQ)+uint32(_consts[111])))
if uint32(pW)<3{ef=ef+1
lF=A
goto i0
}
pX=int32(*_u8(a,uint32(iQ)+uint32(_consts[112])))
if pX&70!=0{goto i1
}
*_i32(a,uint32(f))=60
pY=int32(*_u8(a,uint32(l+base.I32_wrap_i64(A)-1)))
rs=int64(*_u8(a,uint32(pY)+uint32(_consts[96])))
iR=int32(*_u8(a,uint32(l)))
rt=int64(*_u8(a,uint32(iR)+uint32(_consts[96])))
ru=base.I64_rem_s(A^(rs*3^rt<<2),int64(127))
iS=int32(*_u8(a,uint32(base.I32_wrap_i64(ru))+uint32(_consts[113])))
if iS!=0{goto i2
}
bg:t=A
goto f
iq: *_i32(a,uint32(f))=157
iM=int32(*_u8(a,uint32(l)+1))
if iM==0{goto i3
}
iN=iM
R=1
al=b6
i4:ed=iN&255
pR=int32(*_u8(a,uint32(ed)+uint32(_consts[112])))
if pR&70!=0{goto i5
}
if ed!=40{goto bh
}
if al<=0{goto bh
}
ee=l+base.I32_wrap_i64(R)+1
fW=R+1
i6:bw=int32(*_u8(a,uint32(ee)))
if bw==0{goto i7
}
lB=fW+1
if bw!=41{goto i8
}
i9:if bw==41{an=lB
goto E
}
i7: *_i32(a,uint32(f))=186
t=fW
goto f
ir: *_i32(a,uint32(f))=157
ec=l+1
lz=b6
ja:lA=lz+1
pQ=int32(*_u8(a,uint32(ec)))
if 246<=uint32((pQ-58)&255){ec=ec+1
lz=lA
goto ja
}
an=lA
goto E
jb:eb=l+1
fV=1
jc:iL=int32(*_u8(a,uint32(eb)))
if iL==0{goto jd
}
ly=fV+1
if iL!=93{eb=eb+1
fV=ly
goto jc
}
*_i32(a,uint32(f))=60
t=ly
goto f
bd:iJ=156
*_i32(a,uint32(f))=iJ
iK=int32(*_u8(a,uint32(l)))
if iK!=48{goto Z
}
pM=int32(*_u8(a,uint32(l)+1))
if pM|32!=120{goto Z
}
pN=int32(*_u8(a,uint32(l)+2))
pO=int32(*_u8(a,uint32(pN)+uint32(_consts[112])))
if pO&8==0{goto Z
}
d9=l+3
fU=3
je:ea=int32(*_u8(a,uint32(d9)))
pP=int32(*_u8(a,uint32(ea)+uint32(_consts[112])))
if pP&8==0{goto jf
}
jg:d9=d9+1
fU=fU+1
goto je
iL:pL=int32(*_u8(a,uint32(l)+1))
if 245<uint32((pL-58)&255){goto bd
}
*_i32(a,uint32(f))=142
goto l
jh:if aO==39{goto ji
}
*_i32(a,uint32(f))=60
t=b8
goto f
bi: *_i32(a,uint32(f))=186
t=lx
goto f
jj:fS=1
iH=iC
jk:if aO==iH&255{goto jl
}
lw=fS
jm:fT=lw+1
iI=int32(*_u8(a,uint32(l+base.I32_wrap_i64(fT))))
if iI!=0{fS=fT
iH=iI
goto jk
}
lx=fT
goto bi
iK: *_i32(a,uint32(f))=115
goto l
iJ: *_i32(a,uint32(f))=103
goto l
iI: *_i32(a,uint32(f))=25
goto l
iv:pJ=int32(*_u8(a,uint32(l)+1))
if pJ!=124{goto jn
}
*_i32(a,uint32(f))=112
t=2
goto f
iA:pI=int32(*_u8(a,uint32(l)+1))
if pI!=61{goto jo
}
*_i32(a,uint32(f))=53
t=2
goto f
iy:pH=int32(*_u8(a,uint32(l)+1))
switch pH-61{case 0:goto jp
case 1:goto jq
default:}
*_i32(a,uint32(f))=55
goto l
ix:pG=int32(*_u8(a,uint32(l)+1))
switch pG-60{case 0:goto jr
case 1:goto js
case 2:goto jt
default:}
*_i32(a,uint32(f))=57
goto l
iz: *_i32(a,uint32(f))=54
pF=int32(*_u8(a,uint32(l)+1))
if pF==61{goto ju
}
lv=1
jv:t=lv
goto f
iH: *_i32(a,uint32(f))=111
goto l
iB:pD=int32(*_u8(a,uint32(l)+1))
if pD!=42{goto be
}
iE=int32(*_u8(a,uint32(l)+2))
if iE==0{goto be
}
bv=l+3
b7=3
iF=iE
jw:if iF&255==42{goto jx
}
jy:iG=int32(*_u8(a,uint32(bv)))
if iG==0{lu=b7
goto bj
}
bv=bv+1
b7=b7+1
iF=iG
goto jw
iG: *_i32(a,uint32(f))=109
goto l
iF: *_i32(a,uint32(f))=107
goto l
iE: *_i32(a,uint32(f))=1
goto l
iD: *_i32(a,uint32(f))=23
goto l
iC: *_i32(a,uint32(f))=22
goto l
iw:pA=int32(*_u8(a,uint32(l)+1))
switch pA-45{case 0:goto jz
default:case 17:goto jA
}
*_i32(a,uint32(f))=108
goto l
is:d7=l+1
lr=b6
jB:ls=lr+1
py=int32(*_u8(a,uint32(d7)))
iD=1
pz=int32(*_u8(a,uint32(py)+uint32(_consts[112])))
if pz&iD!=0{d7=d7+iD
lr=ls
goto jB
}
*_i32(a,uint32(f))=184
t=ls
goto f
it:iC=int32(*_u8(a,uint32(l)+1))
if iC!=0{goto jj
}
lx=1
goto bi
iu:if aO!=93{goto jb
}
*_i32(a,uint32(f))=60
t=1
goto f
jA: *_i32(a,uint32(f))=113
pC=int32(*_u8(a,uint32(l)+2))
if pC==62{goto jC
}
lt=2
jD:t=lt
goto f
jz:d8=l+2
fR=2
jE:pB=int32(*_u8(a,uint32(d8)))
switch pB{case 0,10:goto jF
default:}
d8=d8+1
fR=fR+1
goto jE
jF: *_i32(a,uint32(f))=185
t=fR
goto f
jC:lt=3
goto jD
bj: *_i32(a,uint32(f))=185
t=lu
goto f
jG:lu=b7+1
goto bj
jx:pE=int32(*_u8(a,uint32(bv)))
if pE==47{goto jG
}
goto jy
ju:lv=2
goto jv
jr: *_i32(a,uint32(f))=105
t=2
goto f
jt: *_i32(a,uint32(f))=53
t=2
goto f
js: *_i32(a,uint32(f))=56
t=2
goto f
jq: *_i32(a,uint32(f))=106
t=2
goto f
jp: *_i32(a,uint32(f))=58
t=2
goto f
jo: *_i32(a,uint32(f))=186
goto l
jn: *_i32(a,uint32(f))=104
goto l
jl:b8=fS+1
pK=int32(*_u8(a,uint32(l+base.I32_wrap_i64(b8))))
if pK!=aO{goto jh
}
lw=b8
goto jm
ji: *_i32(a,uint32(f))=118
t=b8
goto f
jf:if ea!=95{T=fU
aS=ea
goto F
}
*_i32(a,uint32(f))=183
goto jg
jd: *_i32(a,uint32(f))=186
t=fV
goto f
bk: *_i32(a,uint32(f))=186
t=lE
goto f
i3:lE=1
goto bk
jH:if fZ!=0{an=b9
goto E
}
lE=b9
goto bk
aa:goto jH
bl:fY=lD+1
iP=int32(*_u8(a,uint32(l+base.I32_wrap_i64(fY))))
if iP!=0{iN=iP
R=fY
al=fX
goto i4
}
b9=fY
fZ=fX
goto aa
i5:lD=R
fX=al+1
goto bl
bh:if ed!=58{b9=R
fZ=al
goto aa
}
lC=R+1
pT=int32(*_u8(a,uint32(l+base.I32_wrap_i64(lC))))
if pT!=58{b9=R
fZ=al
goto aa
}
lD=lC
fX=al
goto bl
i8:iO=1
pS=int32(*_u8(a,uint32(bw)+uint32(_consts[112])))
if pS&iO==0{ee=ee+iO
fW=lB
goto i6
}
goto i9
i1:S=A+1
goto t
bm:p4=int32(*_u8(a,uint32(bx)+uint32(_consts[114])))
*_i32(a,uint32(f))=p4
goto bg
i2:iT=iS
jI:bx=iT&255
rv=int64(*_u8(a,uint32(bx)+uint32(_consts[115])))
if A!=rv{goto L
}
eg=int32(*_u16(a,uint32(bx<<1)+uint32(_consts[116])))
pZ=int32(*_u8(a,uint32(eg)+uint32(_consts[117])))
if iR&223!=pZ{goto L
}
p0=int32(*_u8(a,uint32(eg)+uint32(_consts[118])))
p1=int32(*_u8(a,uint32(l)+1))
if p0!=p1&223{goto L
}
if A<3{goto bm
}
lG=A-2
eh=l+2
ei=eg+24560834
jJ:p2=int32(*_u8(a,uint32(ei)))
p3=int32(*_u8(a,uint32(eh)))
if p2!=p3&223{goto L
}
iU=1
lH=lG-1
if lH!=0{lG=lH
eh=eh+iU
ei=ei+iU
goto jJ
}
goto bm
L:iV=int32(*_u8(a,uint32(bx)+uint32(_consts[119])))
if iV!=0{iT=iV
goto jI
}
goto bg
bn:t=lL+lK
goto f
iX:lJ=1
if ca&lJ==0{lK=ca
lL=lJ
goto bn
}
goto iY
jK:lK=f0
lL=base.I64_extend_i32_u(base.B2i32(el!=0))
goto bn
bf:goto jK
bo:if(aR|32)&255!=101{T=am
aS=aR
goto F
}
i6=l+i4
i7=int32(*_u8(a,uint32(i6+1)))
if uint32((i7-58)&255)<=245{goto jL
}
jM:if i5==156{goto jN
}
jO:et=base.I32_wrap_i64(am)+l+2
f4=am+2
jP:eu=int32(*_u8(a,uint32(et)))
if uint32((eu-58)&255)<=245{goto jQ
}
jR:et=et+1
f4=f4+1
goto jP
bp:aQ=i1
f2=cb
ep=154
eq=aP
en=aQ
f1=f2
eo=ep
i2=eq
bq:if en==0{goto jS
}
er=base.I32_wrap_i64(f1)
lO=f1
jT:i3=er+1
f3=lO+1
es=int32(*_u8(a,uint32(er+(l+1))))
if 245<uint32((es-58)&255){er=i3
lO=f3
goto jT
}
if es&255!=95{i4=i3
am=f3
aR=es
i5=i2
goto bo
}
aQ=0
f2=f3
ep=183
en=aQ
f1=f2
eo=ep
goto bq
jU:i1=1
goto bp
iT:iY=bz&255
if iY==95{iZ=183
*_i32(a,uint32(f))=iZ
i0=iZ
goto iU
}
if iY!=46{i4=by
am=cb
aR=bz
i5=aP
goto bo
}
if aP!=156{goto jU
}
i1=0
goto bp
jS: *_i32(a,uint32(f))=eo
aQ=1
eq=eo
en=aQ
i2=eq
goto bq
jL:switch i7-43{case 0,2:default:T=am
aS=aR
goto F
}
qc=int32(*_u8(a,uint32(i6+2)))
if uint32((qc-58)&255)<246{T=am
aS=aR
goto F
}
goto jM
jN: *_i32(a,uint32(f))=154
goto jO
jQ:if eu&255==95{*_i32(a,uint32(f))=183
goto jR
}
T=f4
aS=eu
goto F
Y:i9=d6+base.I32_wrap_i64(t)
if 0<bA{bu=bA
d6=i9
goto in
}
goto iQ
iP:i8=22
*_i32(a,uint32(o)+44)=i8
bA=bu-1
ex=i8
goto Y
iO:bA=bu+1
ex=22
goto Y
G:q1=int32(*_u8(a,uint32(aY&255)+uint32(_consts[112])))
if q1&70==0{aq=W
goto A
}
*_i32(a,uint32(g))=186
eW=base.I32_wrap_i64(W)+n+1
mi=W
jV:mj=mi+1
q2=int32(*_u8(a,uint32(eW)))
q3=int32(*_u8(a,uint32(q2)+uint32(_consts[112])))
if q3&70!=0{eW=eW+1
mi=mj
goto jV
}
aq=mj
goto A
ab:bG=0
ch=cc
bH=jk
aV=jj
jW:if uint32((bH-58)&255)<=245{goto jX
}
jA=aV
jY:qZ=int32(*_u8(a,uint32(bG+(n+1))))
bG=bG+1
ch=ch+1
bH=qZ
aV=jA
goto jW
s:eN=n+base.I32_wrap_i64(V)
mf=V-1
jZ:mg=mf+1
qX=int32(*_u8(a,uint32(eN)))
qY=int32(*_u8(a,uint32(qX)+uint32(_consts[112])))
if qY&70!=0{eN=eN+1
mf=mg
goto jZ
}
*_i32(a,uint32(g))=60
u=mg
goto e
br: *_i32(a,uint32(g))=110
goto k
e4: *_i32(a,uint32(g))=186
u=0
goto e
e5:qV=int32(*_u8(a,uint32(n)+1))
if qV!=187{V=a4
goto s
}
qW=int32(*_u8(a,uint32(n)+2))
if qW!=191{V=a4
goto s
}
*_i32(a,uint32(g))=184
u=3
goto e
eG:qT=int32(*_u8(a,uint32(n)+1))
if qT!=39{V=a4
goto s
}
*_i32(a,uint32(g))=155
jw=n+1
mb=1
j0:cg=mb+1
eK=jw+1
jx=int32(*_u8(a,uint32(eK)))
qU=int32(*_u8(a,uint32(jx)+uint32(_consts[112])))
if qU&8!=0{jw=eK
mb=cg
goto j0
}
if jx==39{goto j1
}
j2: *_i32(a,uint32(g))=186
eL=eK
ge=cg
j3:eM=int32(*_u8(a,uint32(eL)))
if eM==0{goto bs
}
if eM==39{goto bs
}
eL=eL+1
ge=ge+1
goto j3
eH:qI=int32(*_u8(a,uint32(n)+1))
qJ=int32(*_u8(a,uint32(qI)+uint32(_consts[111])))
if 2<uint32(qJ){V=a4
goto s
}
eG=n+2
l8=1
j4:B=l8+1
jq=int32(*_u8(a,uint32(eG)))
qK=int32(*_u8(a,uint32(jq)+uint32(_consts[111])))
if uint32(qK)<3{eG=eG+1
l8=B
goto j4
}
qL=int32(*_u8(a,uint32(jq)+uint32(_consts[112])))
if qL&70!=0{goto j5
}
*_i32(a,uint32(g))=60
qM=int32(*_u8(a,uint32(n+base.I32_wrap_i64(B)-1)))
rw=int64(*_u8(a,uint32(qM)+uint32(_consts[96])))
jr=int32(*_u8(a,uint32(n)))
rx=int64(*_u8(a,uint32(jr)+uint32(_consts[96])))
ry=base.I64_rem_s(B^(rw*3^rx<<2),int64(127))
js=int32(*_u8(a,uint32(base.I32_wrap_i64(ry))+uint32(_consts[113])))
if js!=0{goto j6
}
bt:u=B
goto e
eI: *_i32(a,uint32(g))=157
jm=int32(*_u8(a,uint32(n)+1))
if jm==0{goto j7
}
jn=jm
U=1
ao=cc
j8:eE=jn&255
qF=int32(*_u8(a,uint32(eE)+uint32(_consts[112])))
if qF&70!=0{goto j9
}
if eE!=40{goto bu
}
if ao<=0{goto bu
}
eF=n+base.I32_wrap_i64(U)+1
ga=U+1
ka:bE=int32(*_u8(a,uint32(eF)))
if bE==0{goto kb
}
l4=ga+1
if bE!=41{goto kc
}
kd:if bE==41{aq=l4
goto A
}
kb: *_i32(a,uint32(g))=186
u=ga
goto e
eJ: *_i32(a,uint32(g))=157
eD=n+1
lZ=cc
ke:l3=lZ+1
qE=int32(*_u8(a,uint32(eD)))
if 246<=uint32((qE-58)&255){eD=eD+1
lZ=l3
goto ke
}
aq=l3
goto A
kf:eC=n+1
f9=1
kg:jl=int32(*_u8(a,uint32(eC)))
if jl==0{goto kh
}
lY=f9+1
if jl!=93{eC=eC+1
f9=lY
goto kg
}
*_i32(a,uint32(g))=60
u=lY
goto e
az:jj=156
*_i32(a,uint32(g))=jj
jk=int32(*_u8(a,uint32(n)))
if jk!=48{goto ab
}
qA=int32(*_u8(a,uint32(n)+1))
if qA|32!=120{goto ab
}
qB=int32(*_u8(a,uint32(n)+2))
qC=int32(*_u8(a,uint32(qB)+uint32(_consts[112])))
if qC&8==0{goto ab
}
eA=n+3
f8=3
ki:eB=int32(*_u8(a,uint32(eA)))
qD=int32(*_u8(a,uint32(eB)+uint32(_consts[112])))
if qD&8==0{goto kj
}
kk:eA=eA+1
f8=f8+1
goto ki
e3:qz=int32(*_u8(a,uint32(n)+1))
if 245<uint32((qz-58)&255){goto az
}
*_i32(a,uint32(g))=142
goto k
kl:if aU==39{goto km
}
*_i32(a,uint32(g))=60
u=ce
goto e
bv: *_i32(a,uint32(g))=186
u=lX
goto e
kn:f6=1
jh=jc
ko:if aU==jh&255{goto kp
}
lW=f6
kq:f7=lW+1
ji=int32(*_u8(a,uint32(n+base.I32_wrap_i64(f7))))
if ji!=0{f6=f7
jh=ji
goto ko
}
lX=f7
goto bv
e2: *_i32(a,uint32(g))=115
goto k
e1: *_i32(a,uint32(g))=103
goto k
e0: *_i32(a,uint32(g))=25
goto k
eN:qx=int32(*_u8(a,uint32(n)+1))
if qx!=124{goto kr
}
*_i32(a,uint32(g))=112
u=2
goto e
eS:qw=int32(*_u8(a,uint32(n)+1))
if qw!=61{goto ks
}
*_i32(a,uint32(g))=53
u=2
goto e
eQ:qv=int32(*_u8(a,uint32(n)+1))
switch qv-61{case 0:goto kt
case 1:goto ku
default:}
*_i32(a,uint32(g))=55
goto k
eP:qu=int32(*_u8(a,uint32(n)+1))
switch qu-60{case 0:goto kv
case 1:goto kw
case 2:goto kx
default:}
*_i32(a,uint32(g))=57
goto k
eR: *_i32(a,uint32(g))=54
qt=int32(*_u8(a,uint32(n)+1))
if qt==61{goto ky
}
lV=1
kz:u=lV
goto e
eZ: *_i32(a,uint32(g))=111
goto k
eT:qr=int32(*_u8(a,uint32(n)+1))
if qr!=42{goto br
}
je=int32(*_u8(a,uint32(n)+2))
if je==0{goto br
}
bD=n+3
cd=3
jf=je
kA:if jf&255==42{goto kB
}
kC:jg=int32(*_u8(a,uint32(bD)))
if jg==0{lU=cd
goto bw
}
bD=bD+1
cd=cd+1
jf=jg
goto kA
eY: *_i32(a,uint32(g))=109
goto k
eX: *_i32(a,uint32(g))=107
goto k
eW: *_i32(a,uint32(g))=1
goto k
eV: *_i32(a,uint32(g))=23
goto k
eU: *_i32(a,uint32(g))=22
goto k
eO:qo=int32(*_u8(a,uint32(n)+1))
switch qo-45{case 0:goto kD
default:case 17:goto kE
}
*_i32(a,uint32(g))=108
goto k
eK:ey=n+1
lR=cc
kF:lS=lR+1
qm=int32(*_u8(a,uint32(ey)))
jd=1
qn=int32(*_u8(a,uint32(qm)+uint32(_consts[112])))
if qn&jd!=0{ey=ey+jd
lR=lS
goto kF
}
*_i32(a,uint32(g))=184
u=lS
goto e
eL:jc=int32(*_u8(a,uint32(n)+1))
if jc!=0{goto kn
}
lX=1
goto bv
eM:if aU!=93{goto kf
}
*_i32(a,uint32(g))=60
u=1
goto e
kE: *_i32(a,uint32(g))=113
qq=int32(*_u8(a,uint32(n)+2))
if qq==62{goto kG
}
lT=2
kH:u=lT
goto e
kD:ez=n+2
f5=2
kI:qp=int32(*_u8(a,uint32(ez)))
switch qp{case 0,10:goto kJ
default:}
ez=ez+1
f5=f5+1
goto kI
kJ: *_i32(a,uint32(g))=185
u=f5
goto e
kG:lT=3
goto kH
bw: *_i32(a,uint32(g))=185
u=lU
goto e
kK:lU=cd+1
goto bw
kB:qs=int32(*_u8(a,uint32(bD)))
if qs==47{goto kK
}
goto kC
ky:lV=2
goto kz
kv: *_i32(a,uint32(g))=105
u=2
goto e
kx: *_i32(a,uint32(g))=53
u=2
goto e
kw: *_i32(a,uint32(g))=56
u=2
goto e
ku: *_i32(a,uint32(g))=106
u=2
goto e
kt: *_i32(a,uint32(g))=58
u=2
goto e
ks: *_i32(a,uint32(g))=186
goto k
kr: *_i32(a,uint32(g))=104
goto k
kp:ce=f6+1
qy=int32(*_u8(a,uint32(n+base.I32_wrap_i64(ce))))
if qy!=aU{goto kl
}
lW=ce
goto kq
km: *_i32(a,uint32(g))=118
u=ce
goto e
kj:if eB!=95{W=f8
aY=eB
goto G
}
*_i32(a,uint32(g))=183
goto kk
kh: *_i32(a,uint32(g))=186
u=f9
goto e
bx: *_i32(a,uint32(g))=186
u=l7
goto e
j7:l7=1
goto bx
kL:if gd!=0{aq=cf
goto A
}
l7=cf
goto bx
ac:goto kL
by:gc=l6+1
jp=int32(*_u8(a,uint32(n+base.I32_wrap_i64(gc))))
if jp!=0{jn=jp
U=gc
ao=gb
goto j8
}
cf=gc
gd=gb
goto ac
j9:l6=U
gb=ao+1
goto by
bu:if eE!=58{cf=U
gd=ao
goto ac
}
l5=U+1
qH=int32(*_u8(a,uint32(n+base.I32_wrap_i64(l5))))
if qH!=58{cf=U
gd=ao
goto ac
}
l6=l5
gb=ao
goto by
kc:jo=1
qG=int32(*_u8(a,uint32(bE)+uint32(_consts[112])))
if qG&jo==0{eF=eF+jo
ga=l4
goto ka
}
goto kd
j5:V=B+1
goto s
bz:qS=int32(*_u8(a,uint32(bF)+uint32(_consts[114])))
*_i32(a,uint32(g))=qS
goto bt
j6:jt=js
kM:bF=jt&255
rz=int64(*_u8(a,uint32(bF)+uint32(_consts[115])))
if B!=rz{goto M
}
eH=int32(*_u16(a,uint32(bF<<1)+uint32(_consts[116])))
qN=int32(*_u8(a,uint32(eH)+uint32(_consts[117])))
if jr&223!=qN{goto M
}
qO=int32(*_u8(a,uint32(eH)+uint32(_consts[118])))
qP=int32(*_u8(a,uint32(n)+1))
if qO!=qP&223{goto M
}
if B<3{goto bz
}
l9=B-2
eI=n+2
eJ=eH+24560834
kN:qQ=int32(*_u8(a,uint32(eJ)))
qR=int32(*_u8(a,uint32(eI)))
if qQ!=qR&223{goto M
}
ju=1
ma=l9-1
if ma!=0{l9=ma
eI=eI+ju
eJ=eJ+ju
goto kN
}
goto bz
M:jv=int32(*_u8(a,uint32(bF)+uint32(_consts[119])))
if jv!=0{jt=jv
goto kM
}
goto bt
bA:u=me+md
goto e
j1:mc=1
if cg&mc==0{md=cg
me=mc
goto bA
}
goto j2
kO:md=ge
me=base.I64_extend_i32_u(base.B2i32(eM!=0))
goto bA
bs:goto kO
bB:if(aX|32)&255!=101{W=ap
aY=aX
goto G
}
jG=n+jE
jH=int32(*_u8(a,uint32(jG+1)))
if uint32((jH-58)&255)<=245{goto kP
}
kQ:if jF==156{goto kR
}
kS:eU=base.I32_wrap_i64(ap)+n+2
gi=ap+2
kT:eV=int32(*_u8(a,uint32(eU)))
if uint32((eV-58)&255)<=245{goto kU
}
kV:eU=eU+1
gi=gi+1
goto kT
bC:aW=jB
gg=ch
eQ=154
eR=aV
eO=aW
gf=gg
eP=eQ
jC=eR
bD:if eO==0{goto kW
}
eS=base.I32_wrap_i64(gf)
mh=gf
kX:jD=eS+1
gh=mh+1
eT=int32(*_u8(a,uint32(eS+(n+1))))
if 245<uint32((eT-58)&255){eS=jD
mh=gh
goto kX
}
if eT&255!=95{jE=jD
ap=gh
aX=eT
jF=jC
goto bB
}
aW=0
gg=gh
eQ=183
eO=aW
gf=gg
eP=eQ
goto bD
kY:jB=1
goto bC
jX:jy=bH&255
if jy==95{jz=183
*_i32(a,uint32(g))=jz
jA=jz
goto jY
}
if jy!=46{jE=bG
ap=ch
aX=bH
jF=aV
goto bB
}
if aV!=156{goto kY
}
jB=0
goto bC
kW: *_i32(a,uint32(g))=eP
aW=1
eR=eP
eO=aW
jC=eR
goto bD
kP:switch jH-43{case 0,2:default:W=ap
aY=aX
goto G
}
q0=int32(*_u8(a,uint32(jG+2)))
if uint32((q0-58)&255)<246{W=ap
aY=aX
goto G
}
goto kQ
kR: *_i32(a,uint32(g))=154
goto kS
kU:if eV&255==95{*_i32(a,uint32(g))=183
goto kV
}
W=gi
aY=eV
goto G
e6:jJ=8606815
goto e7
}
func Fn23973(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ab,ac,ad,d,f,r,ae,af,A,i,ag,ah,ai,aj,s,ak int32
var e,al,g,n,am,an,B,ao,ap,aq,j,C,D,ar,as,b int32
var at,au,av,E,F,o,c,p,q,G,H,t,I,J,h,u int32
var K,L,N,aw,ax,ay,az,aA,O,v,aB,P,Q,R,aC,aD int32
var aE,aF,S,aG,aH,T,w,U,k,V,aI,aJ,W,aK,l,aL int32
var x,X,aM,Y,aN,aO,aP,aQ,aR,Z,aS,aT,aU,aV,aW,aX int32
var aY,aZ,a0,a1,y,a2 int32
var a3,a4,z,a5,a6,a7,a8,a9,ba,bb,bc int64
var aa float64
var bd float32
_,_,_=aj,aW,aY
ab=m.G0
ac=m.G4
if ab-ac<65536{goto k
}
ad=m.G0
d=ad-80
m.G0=d
f= *_i32(a,uint32(l2))
r=int32(*_u16(a,uint32(f)+16))
if r&36!=0{goto l
}
if r&8!=0{goto m
}
if r&18==0{goto b
}
ae= *_i32(a,uint32(f)+8)
if ae==0{goto b
}
af=m.G0
A=16
i=af-A
m.G0=i
*_i64(a,uint32(i)+8)=0
ag= *_i32(a,uint32(f)+8)
ah= *_i32(a,uint32(f)+12)
ai=int32(*_u8(a,uint32(f)+18))
aj=Fn23037(m,ag,i+8,ah,ai)
a=m.M
a4= *_i64(a,uint32(i)+8)
m.G0=i+A
z=a4
f:s=base.I32_wrap_i64(z)
if uint32(s&255-6)<4294967291{goto b
}
ak= *_i32(a,uint32(l2)+4)
e=Fn22979(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if e==0{goto b
}
g= *_i32(a,uint32(l2)+4)
n=int32(*_u16(a,uint32(g)+16))
if n&2==0{goto g
}
am=int32(*_u8(a,uint32(g)+18))
if am!=1{goto g
}
an= *_i32(a,uint32(g)+12)
j=an
d:if j<4{goto b
}
C=8
D=(s<<3+C)&255
ar=int32(*_u8(a,uint32(e)+3))
as=int32(*_u8(a,uint32(e)+2))
if uint32(j)<uint32(D*(ar|as<<(uint(C)%32))|4){goto b
}
b=Fn22876(m,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=int32(*_u8(a,uint32(e)+3))
av=int32(*_u8(a,uint32(e)+2))
if au|av<<8!=0{goto n
}
if b!=0{goto h
}
T=7
k=T
V=T
o: *_i32(a,uint32(l0)+20)=V
aI= *_i32(a,uint32(l0))
aJ=int32(*_u8(a,uint32(aI)+16))
if aJ&1!=0{goto p
}
q:x=0
if b==x{y=x
goto i
}
if b==27912880{y=x
goto i
}
X= *_i32(a,uint32(b)+4)
if X==0{goto e
}
aM= *_i32(a,uint32(b)+16)
Y=0
*_u8(a,uint32(X+aM))=uint8(Y)
aN= *_i32(a,uint32(b)+12)
if aN==Y{goto e
}
aO=int32(*_u8(a,uint32(b)+21))
if aO&4!=0{goto e
}
aP=Fn22875(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Z=aP
r:aS= *(*int32)(unsafe.Add(a,_consts[97]))
if aS!=0{goto s
}
t:a0= *(*int32)(unsafe.Add(a,_consts[109]))
m.T0[a0].(func(*base.Module,int32))(m,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
y=Z
i:Fn22991(m,l0,y,-1,1,15565)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
b:m.G0=d+80
return
k:base.Wasm_trap_unreachable()
for{}
l:a3= *_i64(a,uint32(f))
z=a3
goto f
m:aa= *_f64(a,uint32(f))
if base.F64_gt(base.F64_abs(aa),float64(9.223372036854775e+18))!=0{goto b
}
z=base.I64_trunc_sat_f64_s(aa)
goto f
a:return
g:if n&16!=0{goto u
}
if n&1!=0{goto b
}
ap=Fn22983(m,g,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
j=ap
goto d
u:B= *_i32(a,uint32(g)+12)
if n&1024==0{j=B
goto d
}
ao= *_i32(a,uint32(g))
j=ao+B
goto d
h:w=int32(*_u8(a,uint32(b)+20))
if w!=0{goto v
}
U= -1
w:k=w
V=U
goto o
n:E=s<<1
F=E&255
o=0
x:c=e+o*D
a5=int64(*_u8(a,uint32(c+5)))
a6=int64(*_u8(a,uint32(c+4)))
a7=int64(*_u8(a,uint32(c+6)))
a8=int64(*_u8(a,uint32(c+7)))
a9=int64(*_u8(a,uint32(c+8)))
ba=int64(*_u8(a,uint32(c+9)))
bb=int64(*_u8(a,uint32(c+10)))
bc=int64(*_u8(a,uint32(c+11)))
p=d+44
q=c+12
G=0
y:H=4
t= *_i32(a,uint32(q))
I=16
J= -16711936
h=8
*_i32(a,uint32(p-H))=int32(uint32((t^base.I32_rotr(t,I))&J)>>(uint(h)%32))^base.I32_rotr(t,h)
u= *_i32(a,uint32(q+H))
*_i32(a,uint32(p))=int32(uint32((u^base.I32_rotr(u,I))&J)>>(uint(h)%32))^base.I32_rotr(u,h)
K=G+2
if uint32(K)<uint32(F){p=p+h
q=q+h
G=K
goto y
}
if o==0{goto j
}
L= *_i32(a,uint32(b)+16)
N=L+1
aw= *_i32(a,uint32(b)+8)
if uint32(aw)<=uint32(N){goto z
}
*_i32(a,uint32(b)+16)=N
ay= *_i32(a,uint32(b)+4)
az=32
*_u8(a,uint32(ay+L))=uint8(az)
j: *_i64(a,uint32(d)+16)=a5<<48|a6<<56|a7<<40|a8<<32|a9<<24|ba<<16|bb<<8+bc
Fn22868(m,b,9010586,d+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if E&255!=0{goto A
}
B:Q= *_i32(a,uint32(b)+16)
R=Q+1
aC= *_i32(a,uint32(b)+8)
if uint32(aC)<=uint32(R){goto C
}
*_i32(a,uint32(b)+16)=R
aE= *_i32(a,uint32(b)+4)
aF=125
*_u8(a,uint32(aE+Q))=uint8(aF)
D:S=o+1
aG=int32(*_u8(a,uint32(e)+3))
aH=int32(*_u8(a,uint32(e)+2))
if uint32(S)<uint32(aG|aH<<8){o=S
goto x
}
goto h
z:Fn22863(m,b,9718121,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto j
A:O=F
v=d+40
E:bd= *_f32(a,uint32(v))
*_f64(a,uint32(d))=base.F64_promote_f32(bd)
Fn22868(m,b,8863101,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
P=O-1
if P!=0{O=P
v=v+4
goto E
}
goto B
C:Fn22863(m,b,8390771,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto D
v:U=w
goto w
p:switch k-100{case 0:l=8953370
goto c
case 1:goto F
default:}
W=8646069
if 28<uint32(k){l=W
goto c
}
if int32(1)<<(uint(k)%32)&21037060!=0{l=W
goto c
}
aK= *_i32(a,uint32(k<<2)+uint32(_consts[120]))
l=aK
c:Fn22991(m,l0,l,-1,1,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto q
F:l=8953956
goto c
e:aR= *_i32(a,uint32(b)+4)
Z=aR
goto r
s:aT= *(*int32)(unsafe.Add(a,_consts[104]))
aU=m.T0[aT].(func(*base.Module,int32)int32)(m,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=28166848
aX= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aX-aU
aY=28166884
aZ= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=aZ-1
goto t
}
func Fn25131(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,b,c,I,n,o,p,q,j,r,J,s,K,L,t,N int32
var O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,e,ab,ac int32
var ad,ae,u,af,ag,ah,ai,v,aj,ak,al,am,w,an,ao,f int32
var ap,x,aq,ar,as,at,g,au,av,aw,ax,ay,az,aA,aB,aC int32
var aD,aE,y,aF,aG,aH,aI,z,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var A,B,aR,C,k,D,E,aS,l,aT,h,F,aU,aV,aW,aX int32
var aY,aZ,a0,a1,a2,i,d int32
var G,a3,a4,a5,a6,a7 int64
_,_=ab,aO
H=m.G0
b=H-384
m.G0=b
c= *_i32(a,uint32(l0)+280)
switch l1-4{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
default:}
*_i32(a,uint32(b))=l1
Fn24486(m,c,9104621,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
c:d=0
b:m.G0=b+384
return d
f:B=0
*_i32(a,uint32(l0)+320)=B
aR= *_i32(a,uint32(l0)+260)
C=B
k=aR+4
D=A
m:E=Fn25035(m,c,k,D-C,b+380,b+111)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if E!=0{d=E
goto b
}
l= *_i32(a,uint32(b)+380)
aT= *_i32(a,uint32(l0)+320)
h=l+aT
*_i32(a,uint32(l0)+320)=h
if l!=0{goto n
}
o:aU= *_i32(a,uint32(l0)+284)
aV= *_i32(a,uint32(l0)+260)
aW= *_i32(a,uint32(l0)+312)
aX=Fn14039(m,aU,aV,h+4,16384,l0+128,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX<0{goto p
}
a6= *_i64(a,uint32(c)+144)
i= *_i32(a,uint32(l0)+320)
*_i64(a,uint32(c)+144)=a6+base.I64_extend_i32_u(i)
if i!=0{goto q
}
r:goto c
j: *_i32(a,uint32(l0)+264)=3
y=0
aF= *_i32(a,uint32(l0)+260)
*_u8(a,uint32(aF))=uint8(y)
aG= *_i32(a,uint32(l0)+260)
aH=5
*_u8(a,uint32(aG)+1)=uint8(aH)
aI= *_i32(a,uint32(l0)+260)
z=int32(*_u16(a,uint32(l0)+332))
aJ=int32(uint32(z)>>8)
*_u8(a,uint32(aI)+2)=uint8(aJ)
aK= *_i32(a,uint32(l0)+260)
*_u8(a,uint32(aK)+3)=uint8(z)
aL= *_i32(a,uint32(l0)+284)
aM= *_i32(a,uint32(l0)+260)
aN= *_i32(a,uint32(l0)+312)
aO=Fn14039(m,aL,aM,4,16384,l0+128,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l0)+264)=3
d=y
goto b
l:ao= *_i32(a,uint32(l0)+288)
f=ao+1
*_i32(a,uint32(l0)+288)=f
if c==0{g=f
goto d
}
ap=int32(*_u8(a,uint32(c)+1075))
if ap&64==0{g=f
goto d
}
x= *_i32(a,uint32(c)+2064)
if x!=0{goto s
}
t:ar=int32(*_u16(a,uint32(l0)+332))
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+32)=(ar+1)&65535
Fn24489(m,c,9104340,b+32)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l0)+288)
g=at
d:au= *_i32(a,uint32(l0)+296)
if au<g{goto u
}
av= *_i32(a,uint32(l0)+284)
aw= *_i32(a,uint32(l0)+260)
ax= *_i32(a,uint32(l0)+320)
ay= *_i32(a,uint32(l0)+312)
az=Fn14039(m,av,aw,ax+4,16384,l0+128,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az<0{goto v
}
a5= *_i64(a,uint32(c)+144)
*_i64(a,uint32(c)+1136)=a5
goto c
g:u=0
*_i32(a,uint32(l0)+288)=u
af= *_i32(a,uint32(l0)+260)
*_u8(a,uint32(af))=uint8(u)
ag= *_i32(a,uint32(l0)+260)
ah=3
*_u8(a,uint32(ag)+1)=uint8(ah)
ai= *_i32(a,uint32(l0)+260)
v=int32(*_u16(a,uint32(l0)+332))
aj=int32(uint32(v)>>8)
*_u8(a,uint32(ai)+2)=uint8(aj)
ak= *_i32(a,uint32(l0)+260)
*_u8(a,uint32(ak)+3)=uint8(v)
al=int32(*_u16(a,uint32(l0)+332))
if uint32(al)<=1{goto w
}
w= *_i32(a,uint32(l0)+324)
an= *_i32(a,uint32(l0)+320)
if uint32(w)<=uint32(an){A=w
goto f
}
*_i32(a,uint32(l0)+264)=3
goto c
k:ae=1
*_u16(a,uint32(l0)+332)=uint16(ae)
goto g
i:I= *_i32(a,uint32(l0)+256)
n=int32(*_u16(a,uint32(I)+2))
o=8
p=n<<(uint(o)%32)|int32(uint32(n)>>(uint(o)%32))
q=p&65535
j=int32(*_u16(a,uint32(l0)+332))
if q==j{goto h
}
r=65535
if base.B2i32(j==0)&base.B2i32(p&r==r)!=0{goto h
}
if c==0{goto e
}
J=int32(*_u8(a,uint32(c)+1075))
if J&64==0{goto e
}
s= *_i32(a,uint32(c)+2064)
if s!=0{goto x
}
y: *_i32(a,uint32(b)+100)=j
*_i32(a,uint32(b)+96)=q
Fn24489(m,c,9100082,b+96)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e:t= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(l0)+288)=t+1
N= *_i32(a,uint32(l0)+296)
if N<=t{goto z
}
Q= *_i32(a,uint32(l0)+284)
R= *_i32(a,uint32(l0)+260)
S= *_i32(a,uint32(l0)+320)
T= *_i32(a,uint32(l0)+312)
U=Fn14039(m,Q,R,S+4,16384,l0+128,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if 0<=U{d=0
goto b
}
W= *(*int32)(unsafe.Add(a,_consts[121]))
X=Fn25408(m,W,b+112,256)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+64)=X
Fn24486(m,c,8635152,b- -64)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=55
goto b
h:aa=m.G0
e=aa-16
m.G0=e
*_i64(a,uint32(e)+8)=0
G=1000000000
ab=Fn37745(m,0,G,e+8)
a=m.M
a3= *_i64(a,uint32(e)+8)
a4=base.I64_div_u_s(a3,G)
m.G0=e+16
*_i64(a,uint32(l0)+304)=a4
ac=int32(*_u16(a,uint32(l0)+332))
ad=ac+1
*_u16(a,uint32(l0)+332)=uint16(ad)
goto g
x:K= *_i32(a,uint32(s)+4)
if K<=0{goto e
}
goto y
a:return 0
z:O=int32(*_u16(a,uint32(l0)+332))
*_i32(a,uint32(b)+80)=O
Fn24486(m,c,8812896,b+80)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=55
goto b
w:am= *_i32(a,uint32(l0)+324)
A=am
goto f
s:aq= *_i32(a,uint32(x)+4)
if aq<=0{g=f
goto d
}
goto t
u: *_i32(a,uint32(l0)+264)=3
*_i32(a,uint32(l0)+272)= -99
goto c
v:aB= *(*int32)(unsafe.Add(a,_consts[121]))
aC=Fn25408(m,aB,b+112,256)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+16)=aC
Fn24486(m,c,8635152,b+16)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
d=55
goto b
n:F= *_i32(a,uint32(l0)+324)
if uint32(h)<uint32(F){C=h
k=k+l
D=F
goto m
}
goto o
p:aZ= *(*int32)(unsafe.Add(a,_consts[121]))
a0=Fn25408(m,aZ,b+112,256)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+48)=a0
Fn24486(m,c,8635152,b+48)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
d=55
goto b
q:a7= *_i64(a,uint32(c)+1136)
*_i64(a,uint32(c)+1136)=a7+base.I64_extend_i32_u(i)
Fn24962(m,c+1152,i)
a=m.M
goto r
}
func Fn25964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,N,aQ,w,c,aR,aS,aT,aU,aV,aW,aX,O,aY,k,P int32
var aZ,Q,R,a0,a1,S,a2,a3,a4,g,l,a5,b,T,U,x int32
var n,y,o,p,a6,a7,a8,h,q,a9,V,ba,r,W,bb,X int32
var Y,bc,bd,be,Z,aa,bf,ab,ac,ad,s,bg,z,A,bh,ae int32
var bi,t,af,bj,ag,ah,bk,bl,ai,aj,ak,al,am,an,d,u int32
var ao,B,C,ap,D,aq,bm,bn,ar,i,as,E,bo,bp,at,e int32
var au,av,bq,F,aw,ax,br,ay,az,G,aA,aB,bs,aC,bt,j int32
var aD,aE,aF,H,aG,bu,aH,bv,bw,I,aI,bx,aJ,f,aK,by int32
var aL,bz,J,K,aM,bA,aN,bB,aO,aP,L int32
var bC,bD,bE int64
v=0
N= *_i32(a,uint32(l0)+8)
if N!=0{goto k
}
l:a2= *_i32(a,uint32(l1)+8)
if a2!=1684632167{goto h
}
a3= *_i32(a,uint32(l2)+16)
a4= *_i32(a,uint32(l2)+12)
g=a3*a4
if g==0{goto h
}
l=g<<2
if l==0{goto m
}
a5=Fn38022(m,l)
a=m.M
b=a5
n:if b==0{goto o
}
if l!=0{goto p
}
q:T= *_i32(a,uint32(l0)+8)
if T==0{goto a
}
U=l2+12
x= *_i32(a,uint32(l0))
n=T
y=v
o=v
r:p= *_i32(a,uint32(x+y<<2))
a6= *_i32(a,uint32(p)+152)
a7= *_i32(a,uint32(l1))
if a6!=a7{d=n
u=o
goto e
}
a8= *_i32(a,uint32(p))
h=0
s:q= *_i32(a,uint32(x+h<<2))
a9= *_i32(a,uint32(q)+144)
if a9!=a8{goto c
}
V= *_i32(a,uint32(q)+100)
if V==0{goto c
}
ba= *_i32(a,uint32(q)+92)
r=ba
W=V
t:bb= *_i32(a,uint32(r))
if bb!=1131967841{goto u
}
Y=r+8
bc=Fn37990(m,Y,9153356)
a=m.M
if bc!=0{goto v
}
w:be= *_i32(a,uint32(q)+152)
if be!=0{goto a
}
Z= *_i32(a,uint32(p)+156)
if uint32(g)<=uint32(Z){goto a
}
aa=b+Z<<2
bf= *_i32(a,uint32(aa))
if bf!= -1{goto a
}
*_i32(a,uint32(aa))=h
ab=1
ac=o+ab
ad=h+ab
s= *_i32(a,uint32(l0)+8)
if uint32(s)<=uint32(ad){d=s
u=ac
goto e
}
bg= *_i32(a,uint32(p))
z=ad
x:A= *_i32(a,uint32(x+z<<2))
bh= *_i32(a,uint32(A)+144)
if bh!=bg{goto f
}
ae= *_i32(a,uint32(A)+100)
if ae==0{goto f
}
bi= *_i32(a,uint32(A)+92)
t=bi
af=ae
y:bj= *_i32(a,uint32(t))
if bj!=1131967841{goto z
}
ah=t+8
bk=Fn37990(m,ah,9153356)
a=m.M
if bk==0{goto a
}
bl=Fn37990(m,ah,9421334)
a=m.M
if bl==0{goto a
}
f:ai=z+1
if uint32(ai)<uint32(s){z=ai
goto x
}
al=0
am=s
an=ac
A:if al==0{d=am
u=an
goto e
}
Fn38023(m,b)
a=m.M
h:L=0
*_i32(a,uint32(l5))=L
*_i32(a,uint32(l3))=L
return L
i: *_i32(a,uint32(l5))=1
*_i32(a,uint32(l3))=c
return 0
k:aQ= *_i32(a,uint32(l0))
w=v
B:c= *_i32(a,uint32(aQ+w<<2))
aR= *_i32(a,uint32(c)+12)
if aR==0{goto b
}
aS= *_i32(a,uint32(c)+168)
if aS!=0{goto b
}
aT= *_i32(a,uint32(c)+8)
if aT!=825259617{goto C
}
D:aV= *_i32(a,uint32(c)+140)
if aV!=0{goto b
}
aW= *_i32(a,uint32(c)+144)
aX= *_i32(a,uint32(l1))
if aW!=aX{goto b
}
O= *_i32(a,uint32(c)+100)
if O==0{goto b
}
aY= *_i32(a,uint32(c)+92)
k=aY
P=O
E:aZ= *_i32(a,uint32(k))
if aZ!=1131967841{goto F
}
R=k+8
a0=Fn37990(m,R,9153356)
a=m.M
if a0==0{goto i
}
a1=Fn37990(m,R,9421334)
a=m.M
if a1==0{goto i
}
b:S=w+1
if S!=N{w=S
goto B
}
goto l
C:aU= *_i32(a,uint32(c)+8)
if aU!=1684632167{goto b
}
goto D
F:Q=P-1
if Q!=0{k=k+72
P=Q
goto E
}
goto b
m:b=0
goto n
o:return 26
p:base.MemoryFill(m,b,int32(255),l)
goto q
G:if uint32(d)<=4294967293{goto H
}
aK=12
I:Fn38023(m,b)
a=m.M
return aK
a:Fn38023(m,b)
a=m.M
return 18
J:if g==u{goto G
}
goto a
e:ao=y+1
if uint32(ao)<uint32(d){n=d
y=ao
o=u
goto r
}
goto J
c:aj=1
ak=h+aj
if uint32(ak)<uint32(n){h=ak
goto s
}
al=aj
am=n
an=o
goto A
u:X=W-1
if X!=0{r=r+72
W=X
goto t
}
goto c
v:bd=Fn37990(m,Y,9421334)
a=m.M
if bd!=0{goto c
}
goto w
z:ag=af-1
if ag!=0{t=t+72
af=ag
goto y
}
goto f
K:by= *_i32(a,uint32(l3))
*_i32(a,uint32(by)+8)=1684632167
aL= *_i32(a,uint32(l3))
bC= *_i64(a,uint32(l1)+20)
*_i64(a,uint32(aL)+20)=bC
bz= *_i32(a,uint32(l0)+8)
J=b
K=0
L:aM= *_i32(a,uint32(J))
if uint32(bz)<=uint32(aM){goto M
}
bA= *_i32(a,uint32(l0))
aN= *_i32(a,uint32(bA+aM<<2))
*_i32(a,uint32(aN)+156)=K
bB= *_i32(a,uint32(aL))
*_i32(a,uint32(aN)+152)=bB
aO=K+1
if g!=aO{J=J+4
K=aO
goto L
}
Fn38023(m,b)
a=m.M
aP=0
*_i32(a,uint32(l5))=aP
bD= *_i64(a,uint32(U)+8)
*_i64(a,uint32(l4)+20)=bD
bE= *_i64(a,uint32(U))
*_i64(a,uint32(l4)+12)=bE
return aP
H:B=0
N:C=B|1
if d==0{goto O
}
ap= *_i32(a,uint32(l0))
D=ap
aq=d
P:bm= *_i32(a,uint32(D))
bn= *_i32(a,uint32(bm))
if bn==C{goto Q
}
ar=aq-1
if ar!=0{D=D+4
aq=ar
goto P
}
e=C
g:au=0
*_i32(a,uint32(l3))=au
if e==au{goto R
}
av= *_i32(a,uint32(l0)+8)
if av==0{goto j
}
bq= *_i32(a,uint32(l0))
F=bq
aw=av
S:ax= *_i32(a,uint32(F))
br= *_i32(a,uint32(ax))
if e!=br{goto T
}
*_i32(a,uint32(l3))=ax
U:aJ=0
V:f=aJ
d:if f==0{goto K
}
aK=f
goto I
O:e=C
goto g
Q:i=B+2
as=d
E=ap
W:bo= *_i32(a,uint32(E))
bp= *_i32(a,uint32(bo))
if i!=bp{goto X
}
if i!=0{B=i
goto N
}
e=i
goto g
X:at=as-1
if at!=0{as=at
E=E+4
goto W
}
e=i
goto g
R:f=29
goto d
j:az=Fn26029(m,l0)
a=m.M
if az==0{aJ=26
goto V
}
G=Fn25953(m,180)
a=m.M
*_i32(a,uint32(l3))=G
if G==0{goto Y
}
aA=0
base.MemoryFill(m,G,aA,int32(180))
aB= *_i32(a,uint32(l3))
*_i32(a,uint32(az))=aB
bs=Fn26028(m,aB+92,72,16)
a=m.M
aC= *_i32(a,uint32(l3))
if bs==aA{goto Z
}
bt=Fn26028(m,aC+108,16,1)
a=m.M
j= *_i32(a,uint32(l3))
if bt==0{goto aa
}
*_i32(a,uint32(j)+4)=l0
*_i32(a,uint32(j))=e
goto U
T:ay=aw-1
if ay!=0{F=F+4
aw=ay
goto S
}
goto j
Y:Fn26030(m,l0)
a=m.M
f=26
goto d
Z:Fn38023(m,aC)
a=m.M
*_i32(a,uint32(l3))=0
Fn26030(m,l0)
a=m.M
f=26
goto d
aa:aD=j+92
aE= *_i32(a,uint32(j)+100)
if aE!=0{goto ab
}
ac:Fn26031(m,aD)
a=m.M
bx= *_i32(a,uint32(l3))
Fn38023(m,bx)
a=m.M
*_i32(a,uint32(l3))=0
Fn26030(m,l0)
a=m.M
f=26
goto d
ab:aF=aE
H=24
aG=0
ad:bu= *_i32(a,uint32(aD))
aH=bu+H
bv= *_i32(a,uint32(aH-20))
if bv!=0{goto ae
}
I=aF
af:aI=aG+1
if uint32(aI)<uint32(I){aF=I
H=H+72
aG=aI
goto ad
}
goto ac
ae:Fn25955(m,aH)
a=m.M
bw= *_i32(a,uint32(j)+100)
I=bw
goto af
M:Fn38023(m,b)
a=m.M
return 29
}
func Fn25989(m*base.Module,l0 int32){a:=m.M
var c,f,k,O,g,aT,aU,aV,aW,aX,aY,P,d,e,Q,h int32
var i,l,n,R,aZ,S,T,a0,U,V,a1,W,X,a2,Y,Z int32
var aa,ab,ac,o,p,ad,a3,ae,af,ag,a4,a5,a6,a7,a8,ah int32
var ai,aj,q,r,s,t,ak,a9,ba,bb,al,am,bc,u,an,bd int32
var be,ao,j,b,ap,aq,bf,bg,bh,bi,bj,bk,bl,bm,v,w int32
var ar,x,y,as,bn,z,at,au,av,aw,ax,ay,bo,bp,bq,br int32
var bs,az,aA,A,B,aB,C,D,aC,bt,E,aD,aE,aF,bu,bv int32
var aG,aH,bw,F,aI,bx,by,aJ,aK,aL,bz,bA,bB,bC,bD,bE int32
var bF,bG,G,H,aM,I,J,aN,bH,K,aO,aP,aQ,aR,aS int32
var L,N float32
c=0
f= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+28)
if f==k{goto b
}
j= -1
b=int32(int64(j<<(uint(k)%32))^int64(j))
L=base.F32_convert_i32_u(b)
N=base.F32_convert_i32_u(int32(int64(j<<(uint(f)%32))^int64(j)))
if 9<=uint32(f){goto c
}
aK= *_i32(a,uint32(l0)+4)
if aK==0{goto a
}
aL= *_i32(a,uint32(l0))
if aL==0{goto a
}
bz= *_i32(a,uint32(l0)+32)
bA= *_i32(a,uint32(l0)+40)
bB= *_i32(a,uint32(l0)+12)
bC= *_i32(a,uint32(l0)+20)
bD= *_i32(a,uint32(l0)+36)
bE= *_i32(a,uint32(l0)+16)
bF= *_i32(a,uint32(l0)+44)
bG= *_i32(a,uint32(l0)+24)
G=bz+bA
H=bB+bC
aM=c
d:I=G
J=H
aN=aL
e:bH=int32(*_u8(a,uint32(J)))
K=base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(base.F32_div(base.F32_convert_i32_u(bH),N),L),float32(0.5)))
if b<K{goto f
}
aO=K
g:aP=0
if aP<=K{goto h
}
aQ=aP
i: *_u16(a,uint32(I))=uint16(aQ)
aR=aN-1
if aR!=0{I=I+bF
J=J+bG
aN=aR
goto e
}
aS=aM+1
if aS!=aK{G=G+bD
H=H+bE
aM=aS
goto d
}
a:return
b:if 9<=uint32(f){goto j
}
ag= *_i32(a,uint32(l0)+4)
if ag==0{goto a
}
a4= *_i32(a,uint32(l0)+12)
a5= *_i32(a,uint32(l0)+20)
a6= *_i32(a,uint32(l0)+32)
a7= *_i32(a,uint32(l0)+40)
a8= *_i32(a,uint32(l0))
ah=ag
ai=a8
aj=c
q=a6+a7
r=a4+a5
k:if ai!=0{goto l
}
u=ah
an=0
m:bd= *_i32(a,uint32(l0)+36)
be= *_i32(a,uint32(l0)+16)
ao=aj+1
if uint32(ao)<uint32(u){ah=u
ai=an
aj=ao
q=q+bd
r=r+be
goto k
}
goto a
j:O= *_i32(a,uint32(l0)+4)
if O==0{goto a
}
g= *_i32(a,uint32(l0))
if g==0{goto a
}
aT= *_i32(a,uint32(l0)+32)
aU= *_i32(a,uint32(l0)+40)
aV= *_i32(a,uint32(l0)+12)
aW= *_i32(a,uint32(l0)+20)
aX= *_i32(a,uint32(l0)+36)
aY= *_i32(a,uint32(l0)+16)
P=g&3
d= *_i32(a,uint32(l0)+44)
e= *_i32(a,uint32(l0)+24)
Q=c
h=aV+aW
i=aT+aU
n:if base.B2i32(uint32(g)<4)==0{goto o
}
ab=h
ac=i
p:o=ab
p=ac
ad=P
q:a3=int32(*_u16(a,uint32(o)))
*_u16(a,uint32(p))=uint16(a3)
ae=ad-1
if ae!=0{o=o+e
p=d+p
ad=ae
goto q
}
r:af=Q+1
if af!=O{Q=af
h=h+aY
i=i+aX
goto n
}
goto a
o:l=h
n=i
R=g& -4
s:aZ=int32(*_u16(a,uint32(l)))
*_u16(a,uint32(n))=uint16(aZ)
S=d+n
T=l+e
a0=int32(*_u16(a,uint32(T)))
*_u16(a,uint32(S))=uint16(a0)
U=d+S
V=T+e
a1=int32(*_u16(a,uint32(V)))
*_u16(a,uint32(U))=uint16(a1)
W=d+U
X=V+e
a2=int32(*_u16(a,uint32(X)))
*_u16(a,uint32(W))=uint16(a2)
Y=d+W
Z=X+e
aa=R-4
if aa!=0{l=Z
n=Y
R=aa
goto s
}
if P==0{goto r
}
ab=Z
ac=Y
goto p
l:s=r
t=q
ak=0
t:a9=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(t))=uint8(a9)
ba= *_i32(a,uint32(l0)+44)
bb= *_i32(a,uint32(l0)+24)
al=ak+1
am= *_i32(a,uint32(l0))
if uint32(al)<uint32(am){s=s+bb
t=t+ba
ak=al
goto t
}
bc= *_i32(a,uint32(l0)+4)
u=bc
an=am
goto m
c:if 9<=uint32(k){goto u
}
ay= *_i32(a,uint32(l0)+4)
if ay==0{goto a
}
bo= *_i32(a,uint32(l0)+12)
bp= *_i32(a,uint32(l0)+20)
bq= *_i32(a,uint32(l0)+32)
br= *_i32(a,uint32(l0)+40)
bs= *_i32(a,uint32(l0))
az=bs
aA=ay
A=bq+br
B=bo+bp
aB=c
v:if az!=0{goto w
}
F=aA
aI=0
x:bx= *_i32(a,uint32(l0)+36)
by= *_i32(a,uint32(l0)+16)
aJ=aB+1
if uint32(aJ)<uint32(F){az=aI
aA=F
A=A+bx
B=B+by
aB=aJ
goto v
}
goto a
u:ap= *_i32(a,uint32(l0)+4)
if ap==0{goto a
}
aq= *_i32(a,uint32(l0))
if aq==0{goto a
}
bf= *_i32(a,uint32(l0)+32)
bg= *_i32(a,uint32(l0)+40)
bh= *_i32(a,uint32(l0)+12)
bi= *_i32(a,uint32(l0)+20)
bj= *_i32(a,uint32(l0)+36)
bk= *_i32(a,uint32(l0)+16)
bl= *_i32(a,uint32(l0)+44)
bm= *_i32(a,uint32(l0)+24)
v=bf+bg
w=bh+bi
ar=c
y:x=v
y=w
as=aq
z:bn=int32(*_u16(a,uint32(y)))
z=base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(base.F32_div(base.F32_convert_i32_u(bn),N),L),float32(0.5)))
if b<z{goto A
}
at=z
B:au=0
if au<=z{goto C
}
av=au
D: *_u16(a,uint32(x))=uint16(av)
aw=as-1
if aw!=0{x=x+bl
y=y+bm
as=aw
goto z
}
ax=ar+1
if ax!=ap{v=v+bj
w=w+bk
ar=ax
goto y
}
goto a
A:at=b
goto B
C:av=at
goto D
w:C=A
D=B
aC=0
E:bt=int32(*_u16(a,uint32(D)))
E=base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(base.F32_div(base.F32_convert_i32_u(bt),N),L),float32(0.5)))
if b<E{goto F
}
aD=E
G:aE=0
if aE<=E{goto H
}
aF=aE
I: *_u8(a,uint32(C))=uint8(aF)
bu= *_i32(a,uint32(l0)+44)
bv= *_i32(a,uint32(l0)+24)
aG=aC+1
aH= *_i32(a,uint32(l0))
if uint32(aG)<uint32(aH){C=C+bu
D=D+bv
aC=aG
goto E
}
bw= *_i32(a,uint32(l0)+4)
F=bw
aI=aH
goto x
F:aD=b
goto G
H:aF=aD
goto I
f:aO=b
goto g
h:aQ=aO
goto i
}
func Fn26868(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,ij,c,aD,d,ik,T,j,k,l,n,o,p,q,r,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,h,il,im,aN,in,aO,io,aP int32
var ip,aQ,iq,ir,is,aR,g,s,it,iu,U,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,iv,iw,ix,a3,a4,a5,a6,f,t,iy int32
var iz,V,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk int32
var bl,iA,iB,iC,bm,bn,bo,bp,bq,br,e,u,iD,iE,W,bs int32
var bt,bu,bv,bw,bx,X,by,Y,bz,bA,bB,bC,bD,bE,iF,iG int32
var iH,bF,iI,bG,iJ,bH,iK,bI,iL,bJ,iM,bK,iN,iO,bL,bM int32
var bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,iP,Z,v,w,x,y int32
var z,A,B,iQ,iR,aa,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6 int32
var b7,b8,b9,ca,cb,iS,iT,iU,cc,cd,ce,cf,cg,ch,C,iV int32
var iW,ab,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv int32
var cw,iX,iY,iZ,cx,cy,cz,cA,cB,cC,D,i0,i1,ac,cD,cE int32
var cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,i2,i3,i4 int32
var cS,cT,cU,cV,cW,cX,E,i5,i6,ad,cY,cZ,c0,c1,c2,c3 int32
var c4,c5,c6,c7,c8,c9,da,db,dc,i7,i8,i9,dd,de,df,dg int32
var dh,di,F,G,H,ja,jb,ae,dj,dk,dl,dm,dn,do,dp,dq int32
var dr,af,ds,ag,dt,du,dv,dw,dx,dy,jc,jd,je,jf,jg,jh int32
var dz,ji,dA,jj,dB,jk,jl,dC,dD,dE,dF,dG,dH,dI,dJ,dK int32
var dL,dM,dN,I,jm,jn,ah,dO,dP,dQ,dR,dS,dT,dU,dV,dW int32
var ai,dX,aj,dY,dZ,d0,d1,d2,d3,jo,jp,jq,jr,js,jt,d4 int32
var ju,d5,jv,d6,jw,jx,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg int32
var eh,ei,J,jy,jz,ak,ej,ek,el,em,en,eo,ep,eq,er,al int32
var es,am,et,eu,ev,ew,ex,ey,jA,jB,jC,jD,jE,jF,ez,jG int32
var eA,jH,eB,jI,jJ,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM int32
var eN,K,jK,jL,an,eO,eP,eQ,eR,eS,eT,eU,eV,eW,ao,eX int32
var ap,eY,eZ,e0,e1,e2,e3,jM,jN,jO,jP,jQ,jR,e4,jS,e5 int32
var jT,e6,jU,jV,e7,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi int32
var fj,fk,fl,fm,fn,fo,L,jW,jX,aq,fp,fq,fr,fs,ft,fu int32
var fv,fw,fx,fy,fz,fA,fB,fC,fD,jY,jZ,j0,fE,fF,fG,fH int32
var fI,fJ,N,j1,j2,ar,fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT int32
var fU,fV,fW,fX,fY,j3,j4,j5,fZ,f0,f1,f2,f3,f4,f5,f6 int32
var O,j6,j7,as,f7,f8,f9,ga,gb,gc,gd,ge,gf,at,gg,au int32
var gh,gi,gj,gk,gl,gm,j8,j9,ka,kb,kc,kd,gn,ke,gp,kf int32
var gq,kg,kh,gr,gs,gt,gu,gv,gw,gx,gy,gz,gA,gB,gC,P int32
var ki,kj,av,gD,gE,gF,gG,gH,gI,gJ,gK,gL,aw,gM,ax,gN int32
var gO,gP,gQ,gR,gS,kk,kl,km,kn,ko,kp,gT,kq,gU,kr,gV int32
var ks,kt,gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5,g6,g7,i,ku int32
var kv,g8,kw,g9,kx,ha,ky,hb,kz,kA,kB,hc,Q,kC,kD,ay int32
var hd,he,hf,hg,hh,hi,hj,hk,hl,hm,hn,kE,kF,kG,ho,hp int32
var hq,hr,R,kH,kI,az,hs,ht,hu,hv,hw,hx,hy,hz,hA,hB int32
var hC,hD,hE,hF,hG,kJ,kK,kL,hH,hI,hJ,hK,hL,hM,S,kM int32
var kN,aA,hN,hO,hP,hQ,hR,hS,hT,hU,hV,aB,hW,aC,hX,hY int32
var hZ,h0,h1,h2,kO,kP,kQ,kR,kS,kT,h3,kU,h4,kV,h5,kW int32
var kX,h6,h7,h8,h9,ia,ib,ic,id,ie,ig,ih,ii int32
b= *_i32(a,uint32(l2)+4)
ij=int32(*_u8(a,uint32(l3)+76))
if ij!=0{goto b
}
iP=int32(*_u8(a,uint32(l2)))
Z=base.I32_rotl(iP,int32(31))
switch l4-1{case 0:goto c
case 1:goto d
default:}
switch Z-2{case 0:goto e
case 1:goto f
case 2:goto g
default:case 5:goto h
}
a:return
b:c= *_i32(a,uint32(l3)+72)
aD=1
d=l0<<(uint(aD)%32)
ik=int32(*_u8(a,uint32(l2)))
T=base.I32_rotl(ik,int32(31))
switch l4-aD{case 0:goto i
case 1:goto j
default:}
switch T-2{case 0:goto k
case 1:goto l
case 2:goto m
default:goto a
case 5:goto n
}
i:switch T-2{case 0:goto o
case 1:goto p
case 2:goto q
default:goto a
case 5:goto r
}
j:switch T-2{case 0:goto s
case 1:goto t
case 2:goto u
default:goto a
case 5:}
q=b+16
r=b+32
Fn26855(m,d,l1,b,q,r,c)
a=m.M
Fn26855(m,d+8,l1,b,q,r,c)
a=m.M
Fn26855(m,d+16,l1,b,q,r,c)
a=m.M
Fn26855(m,d+24,l1,b,q,r,c)
a=m.M
return
u:o=b+16
p=b+32
Fn26841(m,d,l1,b,o,p,c)
a=m.M
Fn26841(m,d+8,l1,b,o,p,c)
a=m.M
Fn26841(m,d+16,l1,b,o,p,c)
a=m.M
Fn26841(m,d+24,l1,b,o,p,c)
a=m.M
return
t:l=b+16
n=b+32
Fn26845(m,d,l1,b,l,n,c)
a=m.M
Fn26845(m,d+8,l1,b,l,n,c)
a=m.M
Fn26845(m,d+16,l1,b,l,n,c)
a=m.M
Fn26845(m,d+24,l1,b,l,n,c)
a=m.M
return
s:j=b+16
k=b+32
Fn26834(m,d,l1,b,j,k,c)
a=m.M
Fn26834(m,d+8,l1,b,j,k,c)
a=m.M
Fn26834(m,d+16,l1,b,j,k,c)
a=m.M
Fn26834(m,d+24,l1,b,j,k,c)
a=m.M
return
r:aK=b+16
aL=b+32
Fn26855(m,d,l1,b,aK,aL,c)
a=m.M
Fn26855(m,d+8,l1,b,aK,aL,c)
a=m.M
return
q:aI=b+16
aJ=b+32
Fn26841(m,d,l1,b,aI,aJ,c)
a=m.M
Fn26841(m,d+8,l1,b,aI,aJ,c)
a=m.M
return
p:aG=b+16
aH=b+32
Fn26845(m,d,l1,b,aG,aH,c)
a=m.M
Fn26845(m,d+8,l1,b,aG,aH,c)
a=m.M
return
o:aE=b+16
aF=b+32
Fn26834(m,d,l1,b,aE,aF,c)
a=m.M
Fn26834(m,d+8,l1,b,aE,aF,c)
a=m.M
return
n:e=l1<<1
u=0
v:if u!=8{goto w
}
return
m:f=l1<<1
t=0
x:if t!=8{goto y
}
return
l:aR=0
g=l1<<1
s=aR
z:if s!=8{goto A
}
return
k:aM=l1<<1
h=0
B:if h==8{return
}
il=int32(*_u8(a,uint32(b+16)))
im=int32(*_u8(a,uint32(b)))
aN=h+(d-l1<<2)
in=int32(*_u16(a,uint32(aN)))
aO=h+(d-aM)
io=int32(*_u16(a,uint32(aO)))
aP=d+h
ip=int32(*_u16(a,uint32(aP)))
aQ=h+(d+aM)
iq=int32(*_u16(a,uint32(aQ)))
ir=Fn26835(m,il,im,in,io,ip,iq,c)
a=m.M
is=int32(*_u8(a,uint32(b+32)))
Fn26836(m,ir,is,aN,aO,aP,aQ,c)
a=m.M
h=h+2
goto B
A:it=int32(*_u8(a,uint32(b+16)))
iu=int32(*_u8(a,uint32(b)))
U=s+(d+l1*-6)
aS=int32(*_u16(a,uint32(U)))
aT=U+g
aU=int32(*_u16(a,uint32(aT)))
aV=g+aT
aW=int32(*_u16(a,uint32(aV)))
aX=g+aV
aY=int32(*_u16(a,uint32(aX)))
aZ=g+aX
a0=int32(*_u16(a,uint32(aZ)))
a1=g+aZ
a2=int32(*_u16(a,uint32(a1)))
iv=Fn26846(m,it,iu,aS,aU,aW,aY,a0,a2,c)
a=m.M
iw=int32(*_u8(a,uint32(b+32)))
ix=Fn26847(m,aS,aU,aW,aY,a0,a2,c)
a=m.M
a3=a1+(aR-l1<<3)
a4=a3+g
a5=a4+g
a6=a5+g
Fn26848(m,iv,iw,ix,U,a3,a4,a5,a6,a6+g,c)
a=m.M
s=s+2
goto z
y:iy=int32(*_u8(a,uint32(b+16)))
iz=int32(*_u8(a,uint32(b)))
V=t+(d-l1<<3)
a7=int32(*_u16(a,uint32(V)))
a8=V+f
a9=int32(*_u16(a,uint32(a8)))
ba=f+a8
bb=int32(*_u16(a,uint32(ba)))
bc=f+ba
bd=int32(*_u16(a,uint32(bc)))
be=f+bc
bf=int32(*_u16(a,uint32(be)))
bg=f+be
bh=int32(*_u16(a,uint32(bg)))
bi=f+bg
bj=int32(*_u16(a,uint32(bi)))
bk=f+bi
bl=int32(*_u16(a,uint32(bk)))
iA=Fn26842(m,iy,iz,a7,a9,bb,bd,bf,bh,bj,bl,c)
a=m.M
iB=int32(*_u8(a,uint32(b+32)))
iC=Fn26843(m,a7,a9,bb,bd,bf,bh,bj,bl,c)
a=m.M
bm=bk+l1*-12
bn=f+bm
bo=f+bn
bp=f+bo
bq=f+bp
br=f+bq
Fn26844(m,iA,iB,iC,V,bm,bn,bo,bp,bq,br,f+br,c)
a=m.M
t=t+2
goto x
w:iD=int32(*_u8(a,uint32(b+16)))
iE=int32(*_u8(a,uint32(b)))
W=u+(d-l1<<3)
bs=int32(*_u16(a,uint32(W)))
bt=W+e
bu=int32(*_u16(a,uint32(bt)))
bv=bt+e
bw=int32(*_u16(a,uint32(bv)))
bx=bv+e
X=int32(*_u16(a,uint32(bx)))
by=e+bx
Y=int32(*_u16(a,uint32(by)))
bz=e+by
bA=int32(*_u16(a,uint32(bz)))
bB=e+bz
bC=int32(*_u16(a,uint32(bB)))
bD=e+bB
bE=int32(*_u16(a,uint32(bD)))
iF=Fn26842(m,iD,iE,bs,bu,bw,X,Y,bA,bC,bE,c)
a=m.M
iG=int32(*_u8(a,uint32(b+32)))
iH=Fn26843(m,bs,bu,bw,X,Y,bA,bC,bE,c)
a=m.M
bF=bD+l1*-20
iI=int32(*_u16(a,uint32(bF)))
bG=e+bF
iJ=int32(*_u16(a,uint32(bG)))
bH=e+bG
iK=int32(*_u16(a,uint32(bH)))
bI=bH+l1*18
iL=int32(*_u16(a,uint32(bI)))
bJ=e+bI
iM=int32(*_u16(a,uint32(bJ)))
bK=e+bJ
iN=int32(*_u16(a,uint32(bK)))
iO=Fn26843(m,iI,iJ,iK,X,Y,iL,iM,iN,c)
a=m.M
bL=bK+l1*-26
bM=bL+e
bN=bM+e
bO=bN+l1<<2
bP=bO+e
bQ=bP+e
bR=bQ+e
bS=bR+e
bT=bS+e
bU=bT+e
bV=bU+e
bW=bV+e
Fn26856(m,iF,iG,iH,iO,bL,bM,bN,W,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bW+e,c)
a=m.M
u=u+2
goto v
c:switch Z-2{case 0:goto C
case 1:goto D
case 2:goto E
default:goto a
case 5:goto F
}
d:switch Z-2{case 0:goto G
case 1:goto H
case 2:goto I
default:goto a
case 5:}
F=b+16
G=b+32
H=0
J:if H!=4{goto K
}
I=0
L:if I!=4{goto M
}
J=0
N:if J!=4{goto O
}
K=0
P:if K!=4{goto Q
}
return
I:z=b+16
A=b+32
B=0
R:if B!=4{goto S
}
C=0
T:if C!=4{goto U
}
D=0
V:if D!=4{goto W
}
E=0
X:if E!=4{goto Y
}
return
H:x=b+16
y=b+32
Fn26817(m,l0,l1,b,x,y)
a=m.M
Fn26817(m,l0+4,l1,b,x,y)
a=m.M
Fn26817(m,l0+8,l1,b,x,y)
a=m.M
Fn26817(m,l0+12,l1,b,x,y)
a=m.M
return
G:v=b+16
w=b+32
Fn26809(m,l0,l1,b,v,w)
a=m.M
Fn26809(m,l0+4,l1,b,v,w)
a=m.M
Fn26809(m,l0+8,l1,b,v,w)
a=m.M
Fn26809(m,l0+12,l1,b,v,w)
a=m.M
return
S:iQ=int32(*_u8(a,uint32(z)))
iR=int32(*_u8(a,uint32(b)))
aa=B+(l0-l1<<2)
bX=int32(*_u8(a,uint32(aa)))
bY=l1+aa
bZ=int32(*_u8(a,uint32(bY)))
b0=l1+bY
b1=int32(*_u8(a,uint32(b0)))
b2=l1+b0
b3=int32(*_u8(a,uint32(b2)))
b4=l1+b2
b5=int32(*_u8(a,uint32(b4)))
b6=l1+b4
b7=int32(*_u8(a,uint32(b6)))
b8=l1+b6
b9=int32(*_u8(a,uint32(b8)))
ca=l1+b8
cb=int32(*_u8(a,uint32(ca)))
iS=Fn26824(m,iQ,iR,bX,bZ,b1,b3,b5,b7,b9,cb)
a=m.M
iT=int32(*_u8(a,uint32(A)))
iU=Fn26825(m,bX,bZ,b1,b3,b5,b7,b9,cb)
a=m.M
cc=ca+l1*-6
cd=l1+cc
ce=l1+cd
cf=l1+ce
cg=l1+cf
ch=l1+cg
Fn26826(m,iS,iT,iU,aa,cc,cd,ce,cf,cg,ch,l1+ch)
a=m.M
B=B+1
goto R
U:iV=int32(*_u8(a,uint32(z)))
iW=int32(*_u8(a,uint32(b)))
ab=C+(l0+4-l1<<2)
ci=int32(*_u8(a,uint32(ab)))
cj=l1+ab
ck=int32(*_u8(a,uint32(cj)))
cl=l1+cj
cm=int32(*_u8(a,uint32(cl)))
cn=l1+cl
co=int32(*_u8(a,uint32(cn)))
cp=l1+cn
cq=int32(*_u8(a,uint32(cp)))
cr=l1+cp
cs=int32(*_u8(a,uint32(cr)))
ct=l1+cr
cu=int32(*_u8(a,uint32(ct)))
cv=l1+ct
cw=int32(*_u8(a,uint32(cv)))
iX=Fn26824(m,iV,iW,ci,ck,cm,co,cq,cs,cu,cw)
a=m.M
iY=int32(*_u8(a,uint32(A)))
iZ=Fn26825(m,ci,ck,cm,co,cq,cs,cu,cw)
a=m.M
cx=cv+l1*-6
cy=l1+cx
cz=l1+cy
cA=l1+cz
cB=l1+cA
cC=l1+cB
Fn26826(m,iX,iY,iZ,ab,cx,cy,cz,cA,cB,cC,l1+cC)
a=m.M
C=C+1
goto T
W:i0=int32(*_u8(a,uint32(z)))
i1=int32(*_u8(a,uint32(b)))
ac=D+(l0+8-l1<<2)
cD=int32(*_u8(a,uint32(ac)))
cE=l1+ac
cF=int32(*_u8(a,uint32(cE)))
cG=l1+cE
cH=int32(*_u8(a,uint32(cG)))
cI=l1+cG
cJ=int32(*_u8(a,uint32(cI)))
cK=l1+cI
cL=int32(*_u8(a,uint32(cK)))
cM=l1+cK
cN=int32(*_u8(a,uint32(cM)))
cO=l1+cM
cP=int32(*_u8(a,uint32(cO)))
cQ=l1+cO
cR=int32(*_u8(a,uint32(cQ)))
i2=Fn26824(m,i0,i1,cD,cF,cH,cJ,cL,cN,cP,cR)
a=m.M
i3=int32(*_u8(a,uint32(A)))
i4=Fn26825(m,cD,cF,cH,cJ,cL,cN,cP,cR)
a=m.M
cS=cQ+l1*-6
cT=l1+cS
cU=l1+cT
cV=l1+cU
cW=l1+cV
cX=l1+cW
Fn26826(m,i2,i3,i4,ac,cS,cT,cU,cV,cW,cX,l1+cX)
a=m.M
D=D+1
goto V
Y:i5=int32(*_u8(a,uint32(z)))
i6=int32(*_u8(a,uint32(b)))
ad=E+(l0+12-l1<<2)
cY=int32(*_u8(a,uint32(ad)))
cZ=l1+ad
c0=int32(*_u8(a,uint32(cZ)))
c1=l1+cZ
c2=int32(*_u8(a,uint32(c1)))
c3=l1+c1
c4=int32(*_u8(a,uint32(c3)))
c5=l1+c3
c6=int32(*_u8(a,uint32(c5)))
c7=l1+c5
c8=int32(*_u8(a,uint32(c7)))
c9=l1+c7
da=int32(*_u8(a,uint32(c9)))
db=l1+c9
dc=int32(*_u8(a,uint32(db)))
i7=Fn26824(m,i5,i6,cY,c0,c2,c4,c6,c8,da,dc)
a=m.M
i8=int32(*_u8(a,uint32(A)))
i9=Fn26825(m,cY,c0,c2,c4,c6,c8,da,dc)
a=m.M
dd=db+l1*-6
de=l1+dd
df=l1+de
dg=l1+df
dh=l1+dg
di=l1+dh
Fn26826(m,i7,i8,i9,ad,dd,de,df,dg,dh,di,l1+di)
a=m.M
E=E+1
goto X
K:ja=int32(*_u8(a,uint32(F)))
jb=int32(*_u8(a,uint32(b)))
ae=H+(l0+l1*-7)
dj=ae+l1
dk=dj+l1
dl=dk+l1
dm=int32(*_u8(a,uint32(dl)))
dn=l1+dl
do=int32(*_u8(a,uint32(dn)))
dp=l1+dn
dq=int32(*_u8(a,uint32(dp)))
dr=l1+dp
af=int32(*_u8(a,uint32(dr)))
ds=l1+dr
ag=int32(*_u8(a,uint32(ds)))
dt=l1+ds
du=int32(*_u8(a,uint32(dt)))
dv=l1+dt
dw=int32(*_u8(a,uint32(dv)))
dx=l1+dv
dy=int32(*_u8(a,uint32(dx)))
jc=Fn26824(m,ja,jb,dm,do,dq,af,ag,du,dw,dy)
a=m.M
jd=int32(*_u8(a,uint32(G)))
je=Fn26825(m,dm,do,dq,af,ag,du,dw,dy)
a=m.M
jf=int32(*_u8(a,uint32(ae)))
jg=int32(*_u8(a,uint32(dj)))
jh=int32(*_u8(a,uint32(dk)))
dz=l1+dx
ji=int32(*_u8(a,uint32(dz)))
dA=l1+dz
jj=int32(*_u8(a,uint32(dA)))
dB=l1+dA
jk=int32(*_u8(a,uint32(dB)))
jl=Fn26825(m,jf,jg,jh,af,ag,ji,jj,jk)
a=m.M
dC=dB+l1*-12
dD=l1+dC
dE=l1+dD
dF=l1+dE
dG=l1+dF
dH=l1+dG
dI=l1+dH
dJ=l1+dI
dK=l1+dJ
dL=l1+dK
dM=l1+dL
dN=l1+dM
Fn26832(m,jc,jd,je,jl,ae,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,l1+dN)
a=m.M
H=H+1
goto J
M:jm=int32(*_u8(a,uint32(F)))
jn=int32(*_u8(a,uint32(b)))
ah=I+(l0+4+l1*-7)
dO=ah+l1
dP=dO+l1
dQ=dP+l1
dR=int32(*_u8(a,uint32(dQ)))
dS=l1+dQ
dT=int32(*_u8(a,uint32(dS)))
dU=l1+dS
dV=int32(*_u8(a,uint32(dU)))
dW=l1+dU
ai=int32(*_u8(a,uint32(dW)))
dX=l1+dW
aj=int32(*_u8(a,uint32(dX)))
dY=l1+dX
dZ=int32(*_u8(a,uint32(dY)))
d0=l1+dY
d1=int32(*_u8(a,uint32(d0)))
d2=l1+d0
d3=int32(*_u8(a,uint32(d2)))
jo=Fn26824(m,jm,jn,dR,dT,dV,ai,aj,dZ,d1,d3)
a=m.M
jp=int32(*_u8(a,uint32(G)))
jq=Fn26825(m,dR,dT,dV,ai,aj,dZ,d1,d3)
a=m.M
jr=int32(*_u8(a,uint32(ah)))
js=int32(*_u8(a,uint32(dO)))
jt=int32(*_u8(a,uint32(dP)))
d4=l1+d2
ju=int32(*_u8(a,uint32(d4)))
d5=l1+d4
jv=int32(*_u8(a,uint32(d5)))
d6=l1+d5
jw=int32(*_u8(a,uint32(d6)))
jx=Fn26825(m,jr,js,jt,ai,aj,ju,jv,jw)
a=m.M
d7=d6+l1*-12
d8=l1+d7
d9=l1+d8
ea=l1+d9
eb=l1+ea
ec=l1+eb
ed=l1+ec
ee=l1+ed
ef=l1+ee
eg=l1+ef
eh=l1+eg
ei=l1+eh
Fn26832(m,jo,jp,jq,jx,ah,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,l1+ei)
a=m.M
I=I+1
goto L
O:jy=int32(*_u8(a,uint32(F)))
jz=int32(*_u8(a,uint32(b)))
ak=J+(l0+8+l1*-7)
ej=ak+l1
ek=ej+l1
el=ek+l1
em=int32(*_u8(a,uint32(el)))
en=l1+el
eo=int32(*_u8(a,uint32(en)))
ep=l1+en
eq=int32(*_u8(a,uint32(ep)))
er=l1+ep
al=int32(*_u8(a,uint32(er)))
es=l1+er
am=int32(*_u8(a,uint32(es)))
et=l1+es
eu=int32(*_u8(a,uint32(et)))
ev=l1+et
ew=int32(*_u8(a,uint32(ev)))
ex=l1+ev
ey=int32(*_u8(a,uint32(ex)))
jA=Fn26824(m,jy,jz,em,eo,eq,al,am,eu,ew,ey)
a=m.M
jB=int32(*_u8(a,uint32(G)))
jC=Fn26825(m,em,eo,eq,al,am,eu,ew,ey)
a=m.M
jD=int32(*_u8(a,uint32(ak)))
jE=int32(*_u8(a,uint32(ej)))
jF=int32(*_u8(a,uint32(ek)))
ez=l1+ex
jG=int32(*_u8(a,uint32(ez)))
eA=l1+ez
jH=int32(*_u8(a,uint32(eA)))
eB=l1+eA
jI=int32(*_u8(a,uint32(eB)))
jJ=Fn26825(m,jD,jE,jF,al,am,jG,jH,jI)
a=m.M
eC=eB+l1*-12
eD=l1+eC
eE=l1+eD
eF=l1+eE
eG=l1+eF
eH=l1+eG
eI=l1+eH
eJ=l1+eI
eK=l1+eJ
eL=l1+eK
eM=l1+eL
eN=l1+eM
Fn26832(m,jA,jB,jC,jJ,ak,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,l1+eN)
a=m.M
J=J+1
goto N
Q:jK=int32(*_u8(a,uint32(F)))
jL=int32(*_u8(a,uint32(b)))
an=K+(l0+12+l1*-7)
eO=an+l1
eP=eO+l1
eQ=eP+l1
eR=int32(*_u8(a,uint32(eQ)))
eS=l1+eQ
eT=int32(*_u8(a,uint32(eS)))
eU=l1+eS
eV=int32(*_u8(a,uint32(eU)))
eW=l1+eU
ao=int32(*_u8(a,uint32(eW)))
eX=l1+eW
ap=int32(*_u8(a,uint32(eX)))
eY=l1+eX
eZ=int32(*_u8(a,uint32(eY)))
e0=l1+eY
e1=int32(*_u8(a,uint32(e0)))
e2=l1+e0
e3=int32(*_u8(a,uint32(e2)))
jM=Fn26824(m,jK,jL,eR,eT,eV,ao,ap,eZ,e1,e3)
a=m.M
jN=int32(*_u8(a,uint32(G)))
jO=Fn26825(m,eR,eT,eV,ao,ap,eZ,e1,e3)
a=m.M
jP=int32(*_u8(a,uint32(an)))
jQ=int32(*_u8(a,uint32(eO)))
jR=int32(*_u8(a,uint32(eP)))
e4=l1+e2
jS=int32(*_u8(a,uint32(e4)))
e5=l1+e4
jT=int32(*_u8(a,uint32(e5)))
e6=l1+e5
jU=int32(*_u8(a,uint32(e6)))
jV=Fn26825(m,jP,jQ,jR,ao,ap,jS,jT,jU)
a=m.M
e7=e6+l1*-12
e8=l1+e7
e9=l1+e8
fa=l1+e9
fb=l1+fa
fc=l1+fb
fd=l1+fc
fe=l1+fd
ff=l1+fe
fg=l1+ff
fh=l1+fg
fi=l1+fh
Fn26832(m,jM,jN,jO,jV,an,e7,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi,l1+fi)
a=m.M
K=K+1
goto P
F:f5=b+16
f6=b+32
O=0
Z:if O!=4{goto aa
}
P=0
ab:if P!=4{goto ac
}
return
E:fn=b+16
fo=b+32
L=0
ad:if L!=4{goto ae
}
N=0
af:if N!=4{goto ag
}
return
D:fl=b+16
fm=b+32
Fn26817(m,l0,l1,b,fl,fm)
a=m.M
Fn26817(m,l0+4,l1,b,fl,fm)
a=m.M
return
C:fj=b+16
fk=b+32
Fn26809(m,l0,l1,b,fj,fk)
a=m.M
Fn26809(m,l0+4,l1,b,fj,fk)
a=m.M
return
ae:jW=int32(*_u8(a,uint32(fn)))
jX=int32(*_u8(a,uint32(b)))
aq=L+(l0-l1<<2)
fp=int32(*_u8(a,uint32(aq)))
fq=l1+aq
fr=int32(*_u8(a,uint32(fq)))
fs=l1+fq
ft=int32(*_u8(a,uint32(fs)))
fu=l1+fs
fv=int32(*_u8(a,uint32(fu)))
fw=l1+fu
fx=int32(*_u8(a,uint32(fw)))
fy=l1+fw
fz=int32(*_u8(a,uint32(fy)))
fA=l1+fy
fB=int32(*_u8(a,uint32(fA)))
fC=l1+fA
fD=int32(*_u8(a,uint32(fC)))
jY=Fn26824(m,jW,jX,fp,fr,ft,fv,fx,fz,fB,fD)
a=m.M
jZ=int32(*_u8(a,uint32(fo)))
j0=Fn26825(m,fp,fr,ft,fv,fx,fz,fB,fD)
a=m.M
fE=fC+l1*-6
fF=l1+fE
fG=l1+fF
fH=l1+fG
fI=l1+fH
fJ=l1+fI
Fn26826(m,jY,jZ,j0,aq,fE,fF,fG,fH,fI,fJ,l1+fJ)
a=m.M
L=L+1
goto ad
ag:j1=int32(*_u8(a,uint32(fn)))
j2=int32(*_u8(a,uint32(b)))
ar=N+(l0+4-l1<<2)
fK=int32(*_u8(a,uint32(ar)))
fL=l1+ar
fM=int32(*_u8(a,uint32(fL)))
fN=l1+fL
fO=int32(*_u8(a,uint32(fN)))
fP=l1+fN
fQ=int32(*_u8(a,uint32(fP)))
fR=l1+fP
fS=int32(*_u8(a,uint32(fR)))
fT=l1+fR
fU=int32(*_u8(a,uint32(fT)))
fV=l1+fT
fW=int32(*_u8(a,uint32(fV)))
fX=l1+fV
fY=int32(*_u8(a,uint32(fX)))
j3=Fn26824(m,j1,j2,fK,fM,fO,fQ,fS,fU,fW,fY)
a=m.M
j4=int32(*_u8(a,uint32(fo)))
j5=Fn26825(m,fK,fM,fO,fQ,fS,fU,fW,fY)
a=m.M
fZ=fX+l1*-6
f0=l1+fZ
f1=l1+f0
f2=l1+f1
f3=l1+f2
f4=l1+f3
Fn26826(m,j3,j4,j5,ar,fZ,f0,f1,f2,f3,f4,l1+f4)
a=m.M
N=N+1
goto af
aa:j6=int32(*_u8(a,uint32(f5)))
j7=int32(*_u8(a,uint32(b)))
as=O+(l0+l1*-7)
f7=as+l1
f8=f7+l1
f9=f8+l1
ga=int32(*_u8(a,uint32(f9)))
gb=l1+f9
gc=int32(*_u8(a,uint32(gb)))
gd=l1+gb
ge=int32(*_u8(a,uint32(gd)))
gf=l1+gd
at=int32(*_u8(a,uint32(gf)))
gg=l1+gf
au=int32(*_u8(a,uint32(gg)))
gh=l1+gg
gi=int32(*_u8(a,uint32(gh)))
gj=l1+gh
gk=int32(*_u8(a,uint32(gj)))
gl=l1+gj
gm=int32(*_u8(a,uint32(gl)))
j8=Fn26824(m,j6,j7,ga,gc,ge,at,au,gi,gk,gm)
a=m.M
j9=int32(*_u8(a,uint32(f6)))
ka=Fn26825(m,ga,gc,ge,at,au,gi,gk,gm)
a=m.M
kb=int32(*_u8(a,uint32(as)))
kc=int32(*_u8(a,uint32(f7)))
kd=int32(*_u8(a,uint32(f8)))
gn=l1+gl
ke=int32(*_u8(a,uint32(gn)))
gp=l1+gn
kf=int32(*_u8(a,uint32(gp)))
gq=l1+gp
kg=int32(*_u8(a,uint32(gq)))
kh=Fn26825(m,kb,kc,kd,at,au,ke,kf,kg)
a=m.M
gr=gq+l1*-12
gs=l1+gr
gt=l1+gs
gu=l1+gt
gv=l1+gu
gw=l1+gv
gx=l1+gw
gy=l1+gx
gz=l1+gy
gA=l1+gz
gB=l1+gA
gC=l1+gB
Fn26832(m,j8,j9,ka,kh,as,gr,gs,gt,gu,gv,gw,gx,gy,gz,gA,gB,gC,l1+gC)
a=m.M
O=O+1
goto Z
ac:ki=int32(*_u8(a,uint32(f5)))
kj=int32(*_u8(a,uint32(b)))
av=P+(l0+4+l1*-7)
gD=av+l1
gE=gD+l1
gF=gE+l1
gG=int32(*_u8(a,uint32(gF)))
gH=l1+gF
gI=int32(*_u8(a,uint32(gH)))
gJ=l1+gH
gK=int32(*_u8(a,uint32(gJ)))
gL=l1+gJ
aw=int32(*_u8(a,uint32(gL)))
gM=l1+gL
ax=int32(*_u8(a,uint32(gM)))
gN=l1+gM
gO=int32(*_u8(a,uint32(gN)))
gP=l1+gN
gQ=int32(*_u8(a,uint32(gP)))
gR=l1+gP
gS=int32(*_u8(a,uint32(gR)))
kk=Fn26824(m,ki,kj,gG,gI,gK,aw,ax,gO,gQ,gS)
a=m.M
kl=int32(*_u8(a,uint32(f6)))
km=Fn26825(m,gG,gI,gK,aw,ax,gO,gQ,gS)
a=m.M
kn=int32(*_u8(a,uint32(av)))
ko=int32(*_u8(a,uint32(gD)))
kp=int32(*_u8(a,uint32(gE)))
gT=l1+gR
kq=int32(*_u8(a,uint32(gT)))
gU=l1+gT
kr=int32(*_u8(a,uint32(gU)))
gV=l1+gU
ks=int32(*_u8(a,uint32(gV)))
kt=Fn26825(m,kn,ko,kp,aw,ax,kq,kr,ks)
a=m.M
gW=gV+l1*-12
gX=l1+gW
gY=l1+gX
gZ=l1+gY
g0=l1+gZ
g1=l1+g0
g2=l1+g1
g3=l1+g2
g4=l1+g3
g5=l1+g4
g6=l1+g5
g7=l1+g6
Fn26832(m,kk,kl,km,kt,av,gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5,g6,g7,l1+g7)
a=m.M
P=P+1
goto ab
h:S=0
ah:if S!=4{goto ai
}
goto a
g:R=0
aj:if R!=4{goto ak
}
return
f:hc=0
Q=hc
al:if Q!=4{goto am
}
return
e:i=0
an:if i==4{return
}
ku=int32(*_u8(a,uint32(b+16)))
kv=int32(*_u8(a,uint32(b)))
g8=i+(l0-l1<<1)
kw=int32(*_u8(a,uint32(g8)))
g9=i+(l0-l1)
kx=int32(*_u8(a,uint32(g9)))
ha=l0+i
ky=int32(*_u8(a,uint32(ha)))
hb=i+(l0+l1)
kz=int32(*_u8(a,uint32(hb)))
kA=Fn26810(m,ku,kv,kw,kx,ky,kz)
a=m.M
kB=int32(*_u8(a,uint32(b+32)))
Fn26811(m,kA,kB,g8,g9,ha,hb)
a=m.M
i=i+1
goto an
am:kC=int32(*_u8(a,uint32(b+16)))
kD=int32(*_u8(a,uint32(b)))
ay=Q+(l0+l1*-3)
hd=int32(*_u8(a,uint32(ay)))
he=ay+l1
hf=int32(*_u8(a,uint32(he)))
hg=l1+he
hh=int32(*_u8(a,uint32(hg)))
hi=l1+hg
hj=int32(*_u8(a,uint32(hi)))
hk=l1+hi
hl=int32(*_u8(a,uint32(hk)))
hm=l1+hk
hn=int32(*_u8(a,uint32(hm)))
kE=Fn26818(m,kC,kD,hd,hf,hh,hj,hl,hn)
a=m.M
kF=int32(*_u8(a,uint32(b+32)))
kG=Fn26819(m,hd,hf,hh,hj,hl,hn)
a=m.M
ho=hm+(hc-l1<<2)
hp=l1+ho
hq=l1+hp
hr=l1+hq
Fn26820(m,kE,kF,kG,ay,ho,hp,hq,hr,l1+hr)
a=m.M
Q=Q+1
goto al
ak:kH=int32(*_u8(a,uint32(b+16)))
kI=int32(*_u8(a,uint32(b)))
az=R+(l0-l1<<2)
hs=int32(*_u8(a,uint32(az)))
ht=l1+az
hu=int32(*_u8(a,uint32(ht)))
hv=l1+ht
hw=int32(*_u8(a,uint32(hv)))
hx=l1+hv
hy=int32(*_u8(a,uint32(hx)))
hz=l1+hx
hA=int32(*_u8(a,uint32(hz)))
hB=l1+hz
hC=int32(*_u8(a,uint32(hB)))
hD=l1+hB
hE=int32(*_u8(a,uint32(hD)))
hF=l1+hD
hG=int32(*_u8(a,uint32(hF)))
kJ=Fn26824(m,kH,kI,hs,hu,hw,hy,hA,hC,hE,hG)
a=m.M
kK=int32(*_u8(a,uint32(b+32)))
kL=Fn26825(m,hs,hu,hw,hy,hA,hC,hE,hG)
a=m.M
hH=hF+l1*-6
hI=l1+hH
hJ=l1+hI
hK=l1+hJ
hL=l1+hK
hM=l1+hL
Fn26826(m,kJ,kK,kL,az,hH,hI,hJ,hK,hL,hM,l1+hM)
a=m.M
R=R+1
goto aj
ai:kM=int32(*_u8(a,uint32(b+16)))
kN=int32(*_u8(a,uint32(b)))
aA=S+(l0+l1*-7)
hN=aA+l1
hO=hN+l1
hP=hO+l1
hQ=int32(*_u8(a,uint32(hP)))
hR=l1+hP
hS=int32(*_u8(a,uint32(hR)))
hT=l1+hR
hU=int32(*_u8(a,uint32(hT)))
hV=l1+hT
aB=int32(*_u8(a,uint32(hV)))
hW=l1+hV
aC=int32(*_u8(a,uint32(hW)))
hX=l1+hW
hY=int32(*_u8(a,uint32(hX)))
hZ=l1+hX
h0=int32(*_u8(a,uint32(hZ)))
h1=l1+hZ
h2=int32(*_u8(a,uint32(h1)))
kO=Fn26824(m,kM,kN,hQ,hS,hU,aB,aC,hY,h0,h2)
a=m.M
kP=int32(*_u8(a,uint32(b+32)))
kQ=Fn26825(m,hQ,hS,hU,aB,aC,hY,h0,h2)
a=m.M
kR=int32(*_u8(a,uint32(aA)))
kS=int32(*_u8(a,uint32(hN)))
kT=int32(*_u8(a,uint32(hO)))
h3=l1+h1
kU=int32(*_u8(a,uint32(h3)))
h4=l1+h3
kV=int32(*_u8(a,uint32(h4)))
h5=l1+h4
kW=int32(*_u8(a,uint32(h5)))
kX=Fn26825(m,kR,kS,kT,aB,aC,kU,kV,kW)
a=m.M
h6=h5+l1*-12
h7=l1+h6
h8=l1+h7
h9=l1+h8
ia=l1+h9
ib=l1+ia
ic=l1+ib
id=l1+ic
ie=l1+id
ig=l1+ie
ih=l1+ig
ii=l1+ih
Fn26832(m,kO,kP,kQ,kX,aA,h6,h7,h8,h9,ia,ib,ic,id,ie,ig,ih,ii,l1+ii)
a=m.M
S=S+1
goto ah
}
func Fn29227(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,ab,l,b,ac,ad,ae,af,ag,ah,ai,aj,f,g,ak,n int32
var o,al,p,q,r,s,t,u,v,w,x,h,y,i,z,A int32
var B,C,D,j,E,F,k,G,H,I,J,K,L,N,O,P int32
var Q,R,S,T,U,V,W,X,Y,am,an,ao,ap,aq,ar int32
var as,at,d,Z,c,au,av,aa,aw,ax,ay,az,aA,aB,aC,aD int64
var aE,aF,aG,aH,aI,aJ,aK,aL,aM int64
e=0
ab=m.G0
l=32
b=ab-l
m.G0=b
ac= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=ac
ad= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+4)=e-ad
ae= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+8)=e-ae
af= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+12)=af
ag= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+16)=e-ag
ah= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+20)=ah
ai= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+24)=ai
aj= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+28)=e-aj
as= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=as
at= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=at
d=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
f=l2<<8+25277216
g= *_i32(a,uint32(f-2432))
ak= *_i32(a,uint32(l1)+8)
Z=d+base.I64_extend_i32_s(g*ak)
n= *_i32(a,uint32(l1)+12)
o=e-g
c=base.I64_extend_i32_u(l2)
au=(Z+base.I64_extend_i32_s(n*o))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(au)
av=(Z+base.I64_extend_i32_s(g*n))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(av)
al= *_i32(a,uint32(l1)+24)
aa=d+base.I64_extend_i32_s(g*al)
p= *_i32(a,uint32(l1)+28)
aw=(aa+base.I64_extend_i32_s(p*o))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(aw)
ax=(aa+base.I64_extend_i32_s(g*p))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(ax)
q= *_i32(a,uint32(b)+8)
r= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=q+r
s= *_i32(a,uint32(b)+4)
t= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+12)=s-t
*_i32(a,uint32(l1)+8)=r-q
*_i32(a,uint32(l1)+4)=s+t
u= *_i32(a,uint32(b)+24)
v= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+16)=u+v
w= *_i32(a,uint32(b)+20)
x= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+28)=w-x
*_i32(a,uint32(l1)+24)=v-u
*_i32(a,uint32(l1)+20)=w+x
ay= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=ay
az= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=az
h= *_i32(a,uint32(f-2496))
y= *_i32(a,uint32(l1)+20)
i= *_i32(a,uint32(f-2368))
z= *_i32(a,uint32(l1)+16)
aA=(base.I64_extend_i32_s(e-h*y)+(d+base.I64_extend_i32_s(i*z)))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(aA)
aB=(base.I64_extend_i32_s(i*y)+(d+base.I64_extend_i32_s(h*z)))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(aB)
A= *_i32(a,uint32(l1)+28)
B= *_i32(a,uint32(l1)+24)
aC=(base.I64_extend_i32_s(i*A)+(d+base.I64_extend_i32_s(h*B)))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(aC)
aD=(base.I64_extend_i32_s(h*A)+(d+base.I64_extend_i32_s(e-i*B)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(aD)
C= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(b))
j=C+D
*_i32(a,uint32(l1))=j
E= *_i32(a,uint32(b)+20)
F= *_i32(a,uint32(b)+4)
k=E+F
*_i32(a,uint32(l1)+4)=k
G= *_i32(a,uint32(b)+24)
H= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=G+H
I= *_i32(a,uint32(b)+12)
J= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+28)=I-J
*_i32(a,uint32(l1)+24)=H-G
*_i32(a,uint32(l1)+20)=F-E
*_i32(a,uint32(l1)+16)=D-C
*_i32(a,uint32(l1)+12)=I+J
K= *_i32(a,uint32(f-2544))
L= *_i32(a,uint32(f-2320))
aE=(base.I64_extend_i32_s(e-K*k)+(d+base.I64_extend_i32_s(L*j)))>>(uint(c)%64)
*_u32(a,uint32(b)+4)=uint32(aE)
aF=(base.I64_extend_i32_s(L*k)+(d+base.I64_extend_i32_s(j*K)))>>(uint(c)%64)
*_u32(a,uint32(b))=uint32(aF)
N= *_i32(a,uint32(f-2480))
O= *_i32(a,uint32(l1)+12)
P= *_i32(a,uint32(f-2384))
Q= *_i32(a,uint32(l1)+8)
aG=(base.I64_extend_i32_s(e-N*O)+(d+base.I64_extend_i32_s(P*Q)))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(aG)
aH=(base.I64_extend_i32_s(P*O)+(d+base.I64_extend_i32_s(Q*N)))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(aH)
R= *_i32(a,uint32(f-2416))
S= *_i32(a,uint32(l1)+20)
T= *_i32(a,uint32(f-2448))
U= *_i32(a,uint32(l1)+16)
aI=(base.I64_extend_i32_s(e-R*S)+(d+base.I64_extend_i32_s(T*U)))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(aI)
aJ=(base.I64_extend_i32_s(T*S)+(d+base.I64_extend_i32_s(U*R)))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(aJ)
V= *_i32(a,uint32(f-2512))
W= *_i32(a,uint32(l1)+24)
X= *_i32(a,uint32(f-2352))
Y= *_i32(a,uint32(l1)+28)
aK=(d+base.I64_extend_i32_s(V*W)+base.I64_extend_i32_s(e-X*Y))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(aK)
aL=(base.I64_extend_i32_s(V*Y)+(d+base.I64_extend_i32_s(W*X)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(aL)
am= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1))=am
an= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+4)=an
ao= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+8)=ao
aM= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1)+12)=aM
ap= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+20)=ap
aq= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+24)=aq
ar= *_i32(a,uint32(b))
*_i32(a,uint32(l1)+28)=ar
m.G0=b+l
return
}
func Fn30630(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aK,n,aL,aM,b,o,c,j,A,aN,q,aO,B,r,aP,p int32
var aQ,C,D,E,aR,aS,F,s,G,aT,aU,t,H,I,J,aV int32
var aW,K,aX,aY,L,N,O,aZ,a0,k,u,P,a1,a2,Q,R int32
var S,T,i,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,d,e,v,a3,f,ai,aj,ak,al,am,l,an,w,ao,x int32
var ap,aq,ar,as,at,au,a4,y,z,av,aw,g,h,a5,a6,ax int32
var ay,az,aA,aB,aC,a7,a8,aD,aE,a9,ba,aF,aG,bb,bc,aH int32
var aI,bd,be,aJ int32
aK=m.G0
n=aK-320
m.G0=n
aL= *_i32(a,uint32(l0)+324)
aM= *_i32(a,uint32(l1)+80)
b=l2
o=0
for{c=o+n
j=o+aM
A=192
aN= *_i32(a,uint32(j+A))
q=96
aO=int32(*_i16(a,uint32(b+q)))
B=aN*aO
r= -64
aP= *_i32(a,uint32(j-r))
p=32
aQ=int32(*_i16(a,uint32(b+p)))
C=aP*aQ
D=(B+C)*6810
E=D+C*4209
aR=int32(*_i16(a,uint32(b)))
aS= *_i32(a,uint32(j))
F=13
s=aR*aS<<(uint(F)%32)|1024
G=128
aT= *_i32(a,uint32(j+G))
aU=int32(*_i16(a,uint32(b-r)))
t=aT*aU
H=s+t*9373
I=E+H
J=224
aV= *_i32(a,uint32(j+J))
aW=int32(*_i16(a,uint32(b+112)))
K=aV*aW
aX= *_i32(a,uint32(j+q))
aY=int32(*_i16(a,uint32(b+48)))
L=aX*aY
N=K+L
O=N*7791
aZ= *_i32(a,uint32(j+p))
a0=int32(*_i16(a,uint32(b+16)))
k=aZ*a0
u=L-K
P=160
a1= *_i32(a,uint32(j+P))
a2=int32(*_i16(a,uint32(b+80)))
Q=a1*a2
R=Q<<(uint(F)%32)
S=u*2531+R
T=O+k*11443+S
i=11
*_i32(a,uint32(c+288))=(I-T)>>(uint(i)%32)
*_i32(a,uint32(c))=(I+T)>>(uint(i)%32)
U=D+B*-17828
V=t*-3580+s
W=U+V
X=N*4815
Y=u*-6627+R
Z=k*10323-(X+Y)
*_i32(a,uint32(c+256))=(W-Z)>>(uint(i)%32)
*_i32(a,uint32(c+p))=(W+Z)>>(uint(i)%32)
aa=2
ab=(k-(Q+u))<<(uint(aa)%32)
ac=(t*-11586+s)>>(uint(i)%32)
*_i32(a,uint32(c-r))=ab+ac
*_i32(a,uint32(c+J))=ac-ab
ad=k*5260-X+Y
ae=V-U
*_i32(a,uint32(c+q))=(ad+ae)>>(uint(i)%32)
*_i32(a,uint32(c+A))=(ae-ad)>>(uint(i)%32)
af=k*1812-O+S
ag=H-E
*_i32(a,uint32(c+G))=(af+ag)>>(uint(i)%32)
*_i32(a,uint32(c+P))=(ag-af)>>(uint(i)%32)
ah=o+4
if ah!=p{b=b+aa
o=ah
continue
}
break
break
}
d=aL+128
e=n
v=0
for{a3= *_i32(a,uint32(l3+v))
f=a3+l4
ai= *_i32(a,uint32(e+28))
aj= *_i32(a,uint32(e+12))
ak=ai+aj
al=ak*7791
am=4
l= *_i32(a,uint32(e+am))
an= *_i32(a,uint32(e+20))
w=13
ao=an<<(uint(w)%32)
x=aj-ai
ap=ao+x*2531
aq=al+l*11443+ap
ar= *_i32(a,uint32(e+24))
as= *_i32(a,uint32(e+8))
at=(ar+as)*6810
au=at+as*4209
a4= *_i32(a,uint32(e))
y=a4<<(uint(w)%32)+131072
z= *_i32(a,uint32(e+16))
av=y+z*9373
aw=au+av
g=18
h=1023
a5=int32(*_u8(a,uint32(d+int32(uint32(aq+aw)>>(uint(g)%32))&h)))
*_u8(a,uint32(f))=uint8(a5)
a6=int32(*_u8(a,uint32(d+int32(uint32(aw-aq)>>(uint(g)%32))&h)))
*_u8(a,uint32(f)+9)=uint8(a6)
ax=ak*4815
ay=x*-6627+ao
az=l*10323-(ax+ay)
aA=at+ar*-17828
aB=z*-3580+y
aC=aA+aB
a7=int32(*_u8(a,uint32(d+int32(uint32(az+aC)>>(uint(g)%32))&h)))
*_u8(a,uint32(f)+1)=uint8(a7)
a8=int32(*_u8(a,uint32(d+int32(uint32(aC-az)>>(uint(g)%32))&h)))
*_u8(a,uint32(f)+8)=uint8(a8)
aD=(l-(x+an))<<(uint(w)%32)
aE=z*-11586+y
a9=int32(*_u8(a,uint32(d+int32(uint32(aD+aE)>>(uint(g)%32))&h)))
*_u8(a,uint32(f)+2)=uint8(a9)
ba=int32(*_u8(a,uint32(d+int32(uint32(aE-aD)>>(uint(g)%32))&h)))
*_u8(a,uint32(f)+7)=uint8(ba)
aF=l*5260-ax+ay
aG=aB-aA
bb=int32(*_u8(a,uint32(d+int32(uint32(aF+aG)>>(uint(g)%32))&h)))
*_u8(a,uint32(f)+3)=uint8(bb)
bc=int32(*_u8(a,uint32(d+int32(uint32(aG-aF)>>(uint(g)%32))&h)))
*_u8(a,uint32(f)+6)=uint8(bc)
aH=l*1812-al+ap
aI=av-au
bd=int32(*_u8(a,uint32(d+int32(uint32(aH+aI)>>(uint(g)%32))&h)))
*_u8(a,uint32(f)+4)=uint8(bd)
be=int32(*_u8(a,uint32(d+int32(uint32(aI-aH)>>(uint(g)%32))&h)))
*_u8(a,uint32(f)+5)=uint8(be)
aJ=v+am
if aJ!=40{e=e+32
v=aJ
continue
}
break
break
}
m.G0=n+320
return
}
func Fn30642(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aC,l,aD,aE,aF,aG,G,e,f,aH,b,n,g,k,H,aI int32
var p,aJ,q,aK,o,aL,r,I,J,aM,aN,K,L,aO,s,aP int32
var N,O,t,P,Q,aQ,aR,u,aS,aT,v,R,aU,aV,w,S int32
var aW,aX,x,T,U,h,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,c,y,aY,i,z,ah,A,ai,aZ,B,C,aj,ak,a0 int32
var al,am,an,D,d,E,F,ao,ap,aq,j,a1,a2,ar,as,at int32
var au,a3,a4,av,aw,ax,ay,a5,a6,az,aA,a7,a8,a9,aB int32
aC=m.G0
l=aC-288
m.G0=l
aD= *_i32(a,uint32(l0)+324)
aE= *_i32(a,uint32(l0)+420)
aF= *_i32(a,uint32(aE)+124)
if aF==8{aG= *_i32(a,uint32(l0)+212)
if aG==12{G=16
}else{G=1
}
e=G
}else{e=1
}
f=aD+4096
aH= *_i32(a,uint32(l1)+80)
b=l2
n=0
for{g=n+l
k=n+aH
H=128
aI= *_i32(a,uint32(k+H))
p= -64
aJ=int32(*_i16(a,uint32(b-p)))
q=aI*(e*aJ)
aK= *_i32(a,uint32(k-p))
o=32
aL=int32(*_i16(a,uint32(b+o)))
r=aK*(e*aL)
I=(q+r)*10887
J=q*2012
aM= *_i32(a,uint32(k))
aN=int32(*_i16(a,uint32(b)))
K=aM*(e<<13*aN)|2048
L=192
aO= *_i32(a,uint32(k+L))
s=96
aP=int32(*_i16(a,uint32(b+s)))
N=aO*(e*aP)
O=5793
t=K+N*O
P=I-J+t
Q=160
aQ= *_i32(a,uint32(k+Q))
aR=int32(*_i16(a,uint32(b+80)))
u=aQ*(e*aR)
aS= *_i32(a,uint32(k+o))
aT=int32(*_i16(a,uint32(b+16)))
v=aS*(e*aT)
R=(u+v)*7447
aU= *_i32(a,uint32(k+s))
aV=int32(*_i16(a,uint32(b+48)))
w=aU*(e* -10033*aV)
S=224
aW= *_i32(a,uint32(k+S))
aX=int32(*_i16(a,uint32(b+112)))
x=aW*(e*aX)
T=(x+v)*3962
U=R-w+T
h=12
*_i32(a,uint32(g+256))=(P-U)>>(uint(h)%32)
*_i32(a,uint32(g))=(P+U)>>(uint(h)%32)
V= -11586
W=N*V+K
X=r-q
Y=W+X*O
Z=(v-(x+u))*10033
*_i32(a,uint32(g+S))=(Y-Z)>>(uint(h)%32)
*_i32(a,uint32(g+o))=(Z+Y)>>(uint(h)%32)
aa=(u-x)*11409
ab=w-aa+R
ac=r*8875
ad=ac+(t-I)
*_i32(a,uint32(g-p))=(ab+ad)>>(uint(h)%32)
*_i32(a,uint32(g+L))=(ad-ab)>>(uint(h)%32)
ae=aa+w+T
af=t-ac+J
*_i32(a,uint32(g+s))=(ae+af)>>(uint(h)%32)
*_i32(a,uint32(g+Q))=(af-ae)>>(uint(h)%32)
*_i32(a,uint32(g+H))=(W+X*V)>>(uint(h)%32)
ag=n+4
if ag!=o{b=b+2
n=ag
continue
}
break
break
}
c=l
y=0
for{aY= *_i32(a,uint32(l3+y))
i=aY+l4<<1
z= *_i32(a,uint32(c+20))
ah=4
A= *_i32(a,uint32(c+ah))
ai=(z+A)*7447
aZ= *_i32(a,uint32(c+12))
B=aZ* -10033
C= *_i32(a,uint32(c+28))
aj=(C+A)*3962
ak=ai-B+aj
a0= *_i32(a,uint32(c))
al=a0<<13+65536
am= *_i32(a,uint32(c+24))
an=5793
D=al+am*an
d=16
E= *_i32(a,uint32(c+d))
F= *_i32(a,uint32(c+8))
ao=(E+F)*10887
ap=E*2012
aq=D+(ao-ap)
j=32766
a1=int32(*_u16(a,uint32(f+int32(uint32(ak+aq)>>(uint(d)%32))&j)))
*_u16(a,uint32(i))=uint16(a1)
a2=int32(*_u16(a,uint32(f+int32(uint32(aq-ak)>>(uint(d)%32))&j)))
*_u16(a,uint32(i)+16)=uint16(a2)
ar=(A-(z+C))*10033
as=am*-11586+al
at=F-E
au=as+at*an
a3=int32(*_u16(a,uint32(f+int32(uint32(ar+au)>>(uint(d)%32))&j)))
*_u16(a,uint32(i)+2)=uint16(a3)
a4=int32(*_u16(a,uint32(f+int32(uint32(au-ar)>>(uint(d)%32))&j)))
*_u16(a,uint32(i)+14)=uint16(a4)
av=(z-C)*11409
aw=B-av+ai
ax=F*8875
ay=ax+(D-ao)
a5=int32(*_u16(a,uint32(f+int32(uint32(aw+ay)>>(uint(d)%32))&j)))
*_u16(a,uint32(i)+4)=uint16(a5)
a6=int32(*_u16(a,uint32(f+int32(uint32(ay-aw)>>(uint(d)%32))&j)))
*_u16(a,uint32(i)+12)=uint16(a6)
az=av+B+aj
aA=D-ax+ap
a7=int32(*_u16(a,uint32(f+int32(uint32(az+aA)>>(uint(d)%32))&j)))
*_u16(a,uint32(i)+6)=uint16(a7)
a8=int32(*_u16(a,uint32(f+int32(uint32(aA-az)>>(uint(d)%32))&j)))
*_u16(a,uint32(i)+10)=uint16(a8)
a9=int32(*_u16(a,uint32(f+int32(uint32(as+at*2147472062)>>(uint(d)%32))&j)))
*_u16(a,uint32(i)+8)=uint16(a9)
aB=y+ah
if aB!=36{c=c+32
y=aB
continue
}
break
break
}
m.G0=l+288
return
}
func Fn31630(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,a8,b,S,T,U,a9,V,W,i,X,e,j,Y,ba,B int32
var k,C,c,bb,D,u,Z,bc,E,aa,bd,ab,be,ac,ad,bf int32
var bg,ae,bh,bi,bj,F,bk,n,af,bl,ag,ah,ai,bm,aj,ak int32
var al,am,bn,bo,bp,an,bq,G,g,ao,br,v,ap,bs,aq,ar int32
var as,at,bt,au,bu,av,aw,ax,H,I,ay,bv,az,bw,aA,aB int32
var bx,w,J,K,by,L,bz,aC,aD,bA,aE,aF,o,p,l,h int32
var q,x,aG,bB,bC,r,N,s,aH,y,aI,O,aJ,aK,bD,aL int32
var bE,P,aM,aN,aO,aP,bF,aQ,bG,aR,aS,aT,bH,aU,aV,bI int32
var aW,aX,aY,aZ,bJ,a0,bK,a1,a2,a3,bL,a4,bM,a5,z,d int32
var bN,f,bO,Q,bP,R,a6,bQ,a7,A int32
var bR,bS,bT,bU int64
t=0
a8=m.G0
b=a8-4128
m.G0=b
S= *_i32(a,uint32(l1))
if S==t{goto k
}
T=S-1
U=T*28
a9= *_i32(a,uint32(l1)+12)
V= *_i32(a,uint32(a9+T<<2))
if V!=0{goto l
}
W=U
m:i=W
n:if i<8{e=2
goto d
}
if uint32(i)<37{e=3
goto d
}
if uint32(i)<141{e=4
goto d
}
if uint32(i)<451{e=5
goto d
}
if uint32(i)<1304{e=6
goto d
}
if uint32(i)<3530{goto o
}
X=8
p:e=X
d:j=b+48
Y=Fn31608(m,j)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if Y!=0{A=Y
goto f
}
B=1
k=B<<(uint(e)%32)
C=e-B
c=B<<(uint(C)%32)
bb=base.B2i32(uint32(k)<=uint32(c))
if bb==0{goto q
}
r:ad=Fn31608(m,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if ad==0{goto s
}
Q=ad
t:Fn31597(m,j)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if uint32(k)<=uint32(c){A=Q
goto f
}
R=b+32+c<<4
a6=k-c
u:Fn31597(m,R)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
a7=a6-1
if a7!=0{R=R+16
a6=a7
goto u
}
A=Q
f:m.G0=b+4128
return A
k:i=0
goto n
l:W=U-base.I32_clz(V)+32
goto m
o:X=7
goto p
a:return 0
q:D=b+32+c<<4
u=t
v:Z=Fn31608(m,D)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if Z!=0{goto w
}
ac=u-1
if c-k!=ac{D=D+16
u=ac
goto v
}
goto r
w:if uint32(c)<uint32(c-u){goto x
}
y:Fn31597(m,j)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
A=Z
goto f
x:E=b+32+c<<4
aa=0-u
z:Fn31597(m,E)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ab=aa-1
if ab!=0{E=E+16
aa=ab
goto z
}
goto y
s:if l4==0{goto A
}
bk=m.G0
n=bk-16
m.G0=n
af=Fn31608(m,n)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if af==0{goto B
}
G=af
C:m.G0=n+16
if G!=0{f=G
goto c
}
g=20291
D:ao=Fn31616(m,l0,l2,j)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if ao!=0{f=ao
goto c
}
v=b+32+c<<4
ap=Fn31601(m,j,v)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if ap!=0{f=ap
goto c
}
aq=1
if C<=aq{goto E
}
ar=C
F:as=ar
G:at=Fn31622(m,v,v)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if at!=0{f=at
goto c
}
au=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,v,l2,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if au!=0{f=au
goto c
}
av=as-1
if av!=0{as=av
goto G
}
aw=int32(int64(c)+int64(int32(1)))
if uint32(aw)<uint32(k){goto H
}
I:aB=Fn31608(m,b+16)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if aB!=0{f=aB
goto c
}
w=b+16
J=0
K= *_i32(a,uint32(w)+12)
*_i32(a,uint32(K))=1
*_i32(a,uint32(w)+8)=J
by= *_i32(a,uint32(K))
L=base.B2i32(by!=J)
*_i32(a,uint32(w))=L
bz= *_i32(a,uint32(w)+4)
aC=bz-L
if aC<=J{goto g
}
aD=aC<<2
if aD==0{goto g
}
base.MemoryFill(m,K+L<<2,int32(0),aD)
g:bA= *_i32(a,uint32(l1))
aE=1
aF=0
o=aF
p=aE
l=aF
h=bA-aE
q=t
x=t
e:aG=p-1
if aG!=0{goto J
}
if h== -1{goto K
}
bB= *_i32(a,uint32(l1)+12)
bC= *_i32(a,uint32(bB+h<<2))
r=28
N=bC
s=h-1
L:aH=1
y=N<<(uint(aH)%32)
aI=0
O=int32(uint32(N)>>27)&aH
if l|O==aI{o=y
p=r
l=aI
h=s
goto e
}
if l!=1{goto h
}
if O!=0{goto h
}
aJ=b+16
aK=Fn31622(m,aJ,aJ)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if aK!=0{d=aK
goto b
}
aL=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,b+16,l2,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if aL==0{o=y
p=r
l=1
h=s
goto e
}
d=aL
b:Fn31597(m,b+16)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
f=d
c:Fn31597(m,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Q=f
goto t
A:bg= *_i32(a,uint32(l2))
ae=Fn31626(m,b,bg*56)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if ae!=0{goto M
}
bi=Fn31615(m,b,l2,b,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
F=bi
N:if F!=0{f=F
goto c
}
g=20290
goto D
M:F=ae
goto N
B:ag= *_i32(a,uint32(l2))
if ag==0{goto O
}
ah=ag-1
ai=ah*28
bm= *_i32(a,uint32(l2)+12)
aj= *_i32(a,uint32(bm+ah<<2))
if aj!=0{goto P
}
ak=ai
Q:al=ak
R:am=Fn31626(m,n,al)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if am==0{goto S
}
an=am
T:Fn31597(m,n)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
G=an
goto C
O:al=0
goto R
P:ak=ai-base.I32_clz(aj)+32
goto Q
S:bo=Fn31639(m,n,l2,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
an=bo
goto T
E:ar=aq
goto F
H:ax=aw
H=b+32+c<<4
U:I=H+16
ay=Fn31618(m,H,j,I)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if ay!=0{f=ay
goto c
}
az=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,I,l2,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if az!=0{f=az
goto c
}
aA=ax+1
if uint32(aA)<uint32(k){ax=aA
H=I
goto U
}
goto I
K:if q<=0{goto i
}
if l!=2{goto i
}
aW=q
aX=x
V:aY=b+16
aZ=Fn31622(m,aY,aY)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if aZ!=0{d=aZ
goto b
}
a0=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,b+16,l2,b)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if a0!=0{d=a0
goto b
}
a1=aX<<1
if a1&k!=0{goto W
}
j:a5=aW-1
if a5!=0{aW=a5
aX=a1
goto V
}
i:z=b+16
bR= *_i64(a,uint32(z)+8)
bS= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(z)+8)=bS
bT= *_i64(a,uint32(z))
bU= *_i64(a,uint32(l3))
*_i64(a,uint32(z))=bU
*_i64(a,uint32(l3))=bT
*_i64(a,uint32(l3)+8)=bR
d=0
goto b
J:r=aG
N=o
s=h
goto L
h:P=q+1
aM=int32(int64(O<<(uint(e-P)%32))|int64(x))
if P!=e{o=y
p=r
l=2
h=s
q=P
x=aM
goto e
}
aN=e
X:aO=b+16
aP=Fn31622(m,aO,aO)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if aP!=0{d=aP
goto b
}
aQ=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,b+16,l2,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if aQ!=0{d=aQ
goto b
}
aR=aN-1
if aR!=0{aN=aR
goto X
}
aS=b+16
aT=Fn31618(m,aS,b+32+aM<<4,aS)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if aT!=0{d=aT
goto b
}
aU=0
aV=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,b+16,l2,b)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if aV==0{o=y
p=r
l=1
h=s
q=aU
x=aU
goto e
}
d=aV
goto b
W:a2=b+16
a3=Fn31618(m,a2,j,a2)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if a3!=0{d=a3
goto b
}
a4=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,b+16,l2,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if a4!=0{d=a4
goto b
}
goto j
goto j
}
func Fn31636(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var be,b,x,S,bf,T,bg,bh,f,p,U,c,d,V,y,W int32
var X,Y,Z,z,aa,ab,ac,A,B,ad,ae,af,C,q,e,i int32
var ag,ah,ai,D,r,bi,g,j,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,s,E,av,aw,F,ax,k,G,H,ay,az,t int32
var aA,aB,aC,aD,aE,aF,aG,aH,h,aI,aJ,aK,aL,aM,aN,I int32
var J,K,bj,aO,aP,aQ,aR,aS,aT,aU,aV,bk,L,u,bl,N int32
var O,bm,aW,aX,l,aY,aZ,bn,bo,P,Q,a0,a1,a2,a3,a4 int32
var n,bp,bq,v,a5 int32
var br,bs,bt,bu,bv,bw,bx,by,bz,o,bA,bB,bC,bD,bE,bF int64
var bG,bH,bI,bJ,bK,bL,a6,a7,bM,R,a8,a9,bN,w,ba,bO int64
var bb,bP,bc,bQ,bd int64
be=m.G0
b=be-4096
m.G0=b
x= *_i32(a,uint32(l0))
if 512<x{goto h
}
S= *_i32(a,uint32(l1))
bf= *_i32(a,uint32(l0)+4)
if bf<=S{goto i
}
f=x
j:p= *_i32(a,uint32(l0)+12)
if f<=0{goto k
}
U=f&7
if 8<=uint32(f){goto l
}
ab=b
ac=p
m:A=ab
B=ac
ad=U
n:bz=int64(*_u32(a,uint32(B)))
*_i64(a,uint32(A))=bz
ae=A+8
af=ad-1
if af!=0{A=ae
B=B+4
ad=af
goto n
}
C=ae
q=f
c:e= *_i32(a,uint32(l1))
i=e<<1
if i<q{goto d
}
ag=(i-q)<<3+8
if ag==0{goto d
}
base.MemoryFill(m,C,int32(0),ag)
d:if e<=0{goto o
}
ah=e&3
ai= *_i32(a,uint32(l1)+12)
D=0
p:r=b+D<<3
bi= *_i32(a,uint32(r))
o=base.I64_extend_i32_u(l2*bi&268435455)
if base.B2i32(uint32(e)<4)==0{goto q
}
at=r
au=ai
r:s=at
E=au
av=ah
s:bI= *_i64(a,uint32(s))
bJ=int64(*_u32(a,uint32(E)))
*_i64(a,uint32(s))=bI+bJ*o
aw=av-1
if aw!=0{s=s+8
E=E+4
av=aw
goto s
}
t:F=D+1
ax=b+F<<3
bK= *_i64(a,uint32(ax))
bL= *_i64(a,uint32(r))
*_i64(a,uint32(ax))=bK+int64(uint64(bL)>>28)
if F!=e{D=F
goto p
}
k=e
u:if i<=k{goto e
}
G=3
a6= *_i64(a,uint32(b+k<<(uint(G)%32)))
H=k+1
ay=b+H<<(uint(G)%32)
az=(i-k)&G
if az!=0{goto v
}
aG=ay
aH=H
a8=a6
w:if 4294967292<uint32(k-i){goto e
}
h=aG
aI=i^ -1+aH
a9=a8
x:bN= *_i64(a,uint32(h))
w=28
ba=bN+int64(uint64(a9)>>(uint(w)%64))
*_i64(a,uint32(h))=ba
aJ=h+8
bO= *_i64(a,uint32(aJ))
bb=bO+int64(uint64(ba)>>(uint(w)%64))
*_i64(a,uint32(aJ))=bb
aK=h+16
bP= *_i64(a,uint32(aK))
bc=bP+int64(uint64(bb)>>(uint(w)%64))
*_i64(a,uint32(aK))=bc
aL=h+24
bQ= *_i64(a,uint32(aL))
bd=bQ+int64(uint64(bc)>>(uint(w)%64))
*_i64(a,uint32(aL))=bd
aM=aI+4
if aM!=0{h=h+32
aI=aM
a9=bd
goto x
}
e:aN=0
if aN<=e{goto y
}
aR=e
aS=p
aT=aN
z:aU=x-aT
if 0<aU{goto A
}
L=aR
B:u=L+1
*_i32(a,uint32(l0))=u
if 0<u{goto C
}
if u!=0{goto f
}
D: *_i32(a,uint32(l0)+8)=0
f:l= *_i32(a,uint32(l0))
aY= *_i32(a,uint32(l1))
if aY<l{goto E
}
if l<aY{goto F
}
if 0<l{goto G
}
H:n=0
a:if n== -1{goto I
}
bp=Fn31639(m,l0,l1,l0)
a=m.M
bq=m.ExcPending
if bq!=0{goto g
}
v=bp
b:m.G0=b+4096
return v
h:v= -3
goto b
i:T=Fn31607(m,l0,S+1)
a=m.M
bg=m.ExcPending
if bg!=0{goto g
}
if T!=0{v=T
goto b
}
bh= *_i32(a,uint32(l0))
f=bh
goto j
g:return 0
k:C=b
q=0
goto c
l:c=b
d=p
V=f&2147483640
J:br=int64(*_u32(a,uint32(d)))
*_i64(a,uint32(c))=br
y=8
bs=int64(*_u32(a,uint32(d+4)))
*_i64(a,uint32(c+y))=bs
W=16
bt=int64(*_u32(a,uint32(d+y)))
*_i64(a,uint32(c+W))=bt
X=24
bu=int64(*_u32(a,uint32(d+12)))
*_i64(a,uint32(c+X))=bu
Y=32
bv=int64(*_u32(a,uint32(d+W)))
*_i64(a,uint32(c+Y))=bv
bw=int64(*_u32(a,uint32(d+20)))
*_i64(a,uint32(c+40))=bw
bx=int64(*_u32(a,uint32(d+X)))
*_i64(a,uint32(c+48))=bx
by=int64(*_u32(a,uint32(d+28)))
*_i64(a,uint32(c+56))=by
Z=d+Y
z=c- -64
aa=V-y
if aa!=0{c=z
d=Z
V=aa
goto J
}
if U==0{C=z
q=f
goto c
}
ab=z
ac=Z
goto m
o:k=0
goto u
q:g=r
j=ai
aj=e&2147483644
K:bA= *_i64(a,uint32(g))
bB=int64(*_u32(a,uint32(j)))
*_i64(a,uint32(g))=bA+bB*o
ak=8
al=g+ak
bC= *_i64(a,uint32(al))
am=4
bD=int64(*_u32(a,uint32(j+am)))
*_i64(a,uint32(al))=bC+bD*o
an=16
ao=g+an
bE= *_i64(a,uint32(ao))
bF=int64(*_u32(a,uint32(j+ak)))
*_i64(a,uint32(ao))=bE+bF*o
ap=g+24
bG= *_i64(a,uint32(ap))
bH=int64(*_u32(a,uint32(j+12)))
*_i64(a,uint32(ap))=bG+bH*o
aq=g+32
ar=j+an
as=aj-am
if as!=0{g=aq
j=ar
aj=as
goto K
}
if ah==0{goto t
}
at=aq
au=ar
goto r
v:t=ay
aA=H
aB=az
a7=a6
L:bM= *_i64(a,uint32(t))
R=bM+int64(uint64(a7)>>28)
*_i64(a,uint32(t))=R
aC=1
aD=aA+aC
aE=t+8
aF=aB-aC
if aF!=0{t=aE
aA=aD
aB=aF
a7=R
goto L
}
aG=aE
aH=aD
a8=R
goto w
y:I=b+e<<3
J= -1
K=p
M:bj= *_i32(a,uint32(I))
*_i32(a,uint32(K))=bj&268435455
aO=K+4
aP=J+1
aQ= *_i32(a,uint32(l1))
if aP<aQ{I=I+8
J=aP
K=aO
goto M
}
aR=aQ
aS=aO
aT=J+2
goto z
A:aV=aU<<2
if aV!=0{goto N
}
O:bk= *_i32(a,uint32(l1))
L=bk
goto B
N:base.MemoryFill(m,aS,int32(0),aV)
goto O
C:a5=2
bl= *_i32(a,uint32(l0)+12)
N=bl+u<<(uint(a5)%32)-4
O=L+a5
P:bm= *_i32(a,uint32(N))
if bm!=0{goto f
}
*_i32(a,uint32(l0))=O-2
aW=1
aX=O-aW
if aW<aX{N=N-4
O=aX
goto P
}
goto D
E:n=1
goto a
F:n= -1
goto a
G:aZ=l<<2-4
bn= *_i32(a,uint32(l0)+12)
bo= *_i32(a,uint32(l1)+12)
P=aZ+bn
Q=bo+aZ
a0=l
Q:a1= *_i32(a,uint32(P))
a2= *_i32(a,uint32(Q))
if uint32(a2)<uint32(a1){goto R
}
if uint32(a1)<uint32(a2){goto S
}
a3=4
a4=a0-1
if a4!=0{P=P-a3
Q=Q-a3
a0=a4
goto Q
}
goto H
R:n=1
goto a
S:n= -1
goto a
I:v=0
goto b
}
func Fn32269(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var az,bA,b,bB,aA,o,aB,bC,z,bD,A,bE,bF,B,bG,bH int32
var aC,l,n,C,D,bI,e,bJ,aD,E,p,F,aE,aF,aG,G int32
var aH,H,I,bK,bL,bM,bN,bO,bP,aI,J,q,bQ,K,bR,f int32
var bS,aJ,L,r,aK,aL,N,aM,aN,aO,O,aP,P,Q,bT,bU int32
var bV,bW,bX,bY,bZ,aQ,b0,b1,b2,b3,b4,aR,aS,b5,aT,R int32
var S,aU,b6,g,b7,aV,T,s,aW,aX,U,aY,V,aZ,W,X int32
var b8,b9,ca,cb,cc,cd,ce,Y,Z,cf,h,cg,a0,aa,t,a1 int32
var a2,ab,a3,a4,a5,ac,a6,ad,ae,ch,ci,cj,ck,cl,cm,cn int32
var co,cp,c,cq,a7,a8,cr,i,a9,af,cs,ba,bb,ag,ah,bc int32
var bd,ct,cu,cv,cw,d,be,bf,bg,bh,bi,ai,u,bj,cx,v int32
var bk,cy,aj,bl,bm,bn,w,cz,cA,ak,al,am,cB,j,cC,bo int32
var an,x,ao,bp,bq,br,ap,bs,aq,ar,cD,cE,cF,cG,cH,cI int32
var bt,as,at,bu,cJ,k,cK,bv,au,y,bw,bx,av,by,aw,bz int32
var ax,ay,cL,cM,cN,cO,cP,cQ,cR,cS,cT int32
var cU,cV,cW,cX,cY,cZ int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bK,bM,bO,bT,bW,bY,b1,b8,cb,cd,ch,cj,cl,co,cD,cF
_,_,_,_,_=cH,cL,cO,cQ,cS
az=0
bA=m.G0
b=bA-144
m.G0=b
bB= *_i32(a,uint32(l4))
if az<bB{goto b
}
aA=int32(*_u16(a,uint32(l1)+8))
o=base.I32_extend16_s(aA)
aB=aA&17
if aB!=0{z=az
goto c
}
if o&2!=0{goto m
}
bC= *_i32(a,uint32(l1)+20)
z=bC
c:bD= *_i32(a,uint32(l1)+12)
if o<0{goto n
}
A=o>>5
o:if A!=0{goto p
}
q: *_i32(a,uint32(l4))=5
b:m.G0=b+144
return
m:z=l1+10
goto c
r: *_i64(a,uint32(b)+136)=0
if aB!=0{B=0
goto d
}
if o&2!=0{B=l1+10
goto d
}
bF= *_i32(a,uint32(l1)+20)
B=bF
d:Fn34833(m,b+72,B,A,b+136,2)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l0))
aC=bH+4
l= *_i32(a,uint32(b)+136)
n= *_i32(a,uint32(b)+140)
if l<=n{goto s
}
Y=b+72
Z=l-n
cf=m.G0
h=cf-16
m.G0=h
cg= *_i32(a,uint32(Y)+8)
a0=int32(*_u16(a,uint32(Y)+4))
aa=base.I32_extend16_s(a0)
if aa<0{goto t
}
t=aa>>5
u:if n<t{goto v
}
a1=t
w:a2=0
if a2<=n{goto x
}
ab=a2
y:if a0&17==0{goto z
}
A:ad= -2
ae=b+78
e: *_i32(a,uint32(h)+12)=ae+ab<<1
ch=Fn35510(m,b+8,0,h+12,ad)
a=m.M
ci= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+8)=ci
m.G0=h+16
cj=Fn32077(m,aC,0,b+8,48,l4)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=Fn35521(m,b+8)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0))
co=Fn32077(m,cn+4,0,l2,49,l4)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
c= *_i32(a,uint32(l0))
cq= *_i32(a,uint32(l2)+8)
a7=int32(*_i16(a,uint32(l2)+4))
if a7<0{goto B
}
a8=a7>>5
C:cr= *_i32(a,uint32(l4))
if cr<=0{goto D
}
E:cA= *_i32(a,uint32(l0))
ak=b+72
al=0
am= *_i32(a,uint32(b)+140)
cB=m.G0
j=cB-16
m.G0=j
cC= *_i32(a,uint32(ak)+8)
bo=int32(*_u16(a,uint32(ak)+4))
an=base.I32_extend16_s(bo)
if an<al{goto F
}
x=an>>5
G:if al<x{goto H
}
ao=x
I:if bo&17==0{goto J
}
K:aq= -2
ar=b+78
f: *_i32(a,uint32(j)+12)=ar+ao<<1
cD=Fn35510(m,b+8,0,j+12,aq)
a=m.M
cE= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+8)=cE
m.G0=j+16
cF=Fn32077(m,cA+4,0,b+8,48,l4)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=Fn35521(m,b+8)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
bt= *_i32(a,uint32(l0))
as=b+72
at= *_i32(a,uint32(b)+136)
bu=2147483647
cJ=m.G0
k=cJ-16
m.G0=k
cK= *_i32(a,uint32(as)+8)
bv=int32(*_u16(a,uint32(as)+4))
au=base.I32_extend16_s(bv)
if au<0{goto L
}
y=au>>5
M:if at<y{goto N
}
bw=y
O:bx=0
if bx<=at{goto P
}
av=bx
Q:if bv&17==0{goto R
}
S:ax= -2
ay=b+78
g: *_i32(a,uint32(k)+12)=ay+av<<1
cL=Fn35510(m,b+8,0,k+12,ax)
a=m.M
cM= *_i32(a,uint32(k)+12)
*_i32(a,uint32(k)+8)=cM
m.G0=k+16
cN= *_i32(a,uint32(bt)+132)
cO=Fn32077(m,bt+4,cN,b+8,48,l4)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ=Fn35521(m,b+8)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
T:cS=Fn35521(m,b+72)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto b
n:A=bD
goto o
p:bE=int32(*_u16(a,uint32(z)))
if bE==2{goto r
}
goto q
a:return
s:C=b+72
D=0
bI=m.G0
e=bI-16
m.G0=e
bJ= *_i32(a,uint32(C)+8)
aD=int32(*_u16(a,uint32(C)+4))
E=base.I32_extend16_s(aD)
if E<D{goto U
}
p=E>>5
V:if D<p{goto W
}
F=p
X:if aD&17==0{goto Y
}
Z:H= -2
I=b+78
h: *_i32(a,uint32(e)+12)=I+F<<1
bK=Fn35510(m,b+8,0,e+12,H)
a=m.M
bL= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=bL
m.G0=e+16
bM=Fn32077(m,aC,0,b+8,48,l4)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn35521(m,b+8)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
aI= *_i32(a,uint32(l0))
J=b+72
q= *_i32(a,uint32(b)+136)
bQ= *_i32(a,uint32(b)+140)
K=bQ-q
bR=m.G0
f=bR-16
m.G0=f
bS= *_i32(a,uint32(J)+8)
aJ=int32(*_u16(a,uint32(J)+4))
L=base.I32_extend16_s(aJ)
if L<0{goto aa
}
r=L>>5
ab:if q<r{goto ac
}
aK=r
ad:aL=0
if aL<=q{goto ae
}
N=aL
af:if aJ&17==0{goto ag
}
ah:P= -2
Q=b+78
i: *_i32(a,uint32(f)+12)=Q+N<<1
bT=Fn35510(m,b+8,0,f+12,P)
a=m.M
bU= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+8)=bU
m.G0=f+16
bV= *_i32(a,uint32(aI)+132)
bW=Fn32077(m,aI+4,bV,b+8,48,l4)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=Fn35521(m,b+8)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aQ= *_i32(a,uint32(l0))
b0= *_i32(a,uint32(aQ)+132)
b1=Fn32077(m,aQ+4,b0,l2,49,l4)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(l0))
b4= *_i32(a,uint32(l2)+8)
aR=int32(*_i16(a,uint32(l2)+4))
if aR<0{goto ai
}
aS=aR>>5
aj:Fn32096(m,b3,4099,l3,-1,aS,l4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aT= *_i32(a,uint32(l0))
R=b+72
S= *_i32(a,uint32(b)+140)
aU=2147483647
b6=m.G0
g=b6-16
m.G0=g
b7= *_i32(a,uint32(R)+8)
aV=int32(*_u16(a,uint32(R)+4))
T=base.I32_extend16_s(aV)
if T<0{goto ak
}
s=T>>5
al:if S<s{goto am
}
aW=s
an:aX=0
if aX<=S{goto ao
}
U=aX
ap:if aV&17==0{goto aq
}
ar:W= -2
X=b+78
j: *_i32(a,uint32(g)+12)=X+U<<1
b8=Fn35510(m,b+8,0,g+12,W)
a=m.M
b9= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+8)=b9
m.G0=g+16
ca= *_i32(a,uint32(aT)+132)
cb=Fn32077(m,aT+4,ca,b+8,48,l4)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd=Fn35521(m,b+8)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto T
U:p=bJ
goto V
W:F=D
goto X
Y:aE=p-F
if l<aE{goto as
}
aF=aE
at:aG=0
if aG<=l{goto au
}
G=aG
av:if E&2!=0{goto aw
}
aH= *_i32(a,uint32(C)+16)
if aH!=0{H=G
I=aH
goto h
}
goto Z
as:aF=l
goto at
au:G=aF
goto av
aw:H=G
I=b+78
goto h
aa:r=bS
goto ab
ac:aK=q
goto ad
ae:N=aK
goto af
ag:aM=r-N
if K<aM{goto ax
}
aN=aM
ay:aO=0
if aO<=K{goto az
}
O=aO
aA:if L&2!=0{goto aB
}
aP= *_i32(a,uint32(J)+16)
if aP!=0{P=O
Q=aP
goto i
}
goto ah
ax:aN=K
goto ay
az:O=aN
goto aA
aB:P=O
Q=b+78
goto i
ai:aS=b4
goto aj
ak:s=b7
goto al
am:aW=S
goto an
ao:U=aW
goto ap
aq:aY=s-U
if aU<aY{goto aC
}
V=aY
aD:if T&2!=0{goto aE
}
aZ= *_i32(a,uint32(R)+16)
if aZ!=0{W=V
X=aZ
goto j
}
goto ar
aC:V=aU
goto aD
aE:W=V
X=b+78
goto j
t:t=cg
goto u
v:a1=n
goto w
x:ab=a1
goto y
z:a3=t-ab
if Z<a3{goto aF
}
a4=a3
aG:a5=0
if a5<=Z{goto aH
}
ac=a5
aI:if aa&2!=0{goto aJ
}
a6= *_i32(a,uint32(Y)+16)
if a6!=0{ad=ac
ae=a6
goto e
}
goto A
aF:a4=Z
goto aG
aH:ac=a4
goto aI
aJ:ad=ac
ae=b+78
goto e
B:a8=cq
goto C
D:i= *_i32(a,uint32(c)+144)
a9= *_i32(a,uint32(c)+280)
if i==a9{goto aK
}
d=a9
aL:if d<=0{goto k
}
if d&1!=0{goto aM
}
ai=d
aN:if d==1{goto k
}
u=ai<<4-16
bj=ai+2
aO:cx= *_i32(a,uint32(c)+140)
v=cx+u
cW= *_i64(a,uint32(v)+8)
*_i64(a,uint32(v+24))=cW
bk=16
cX= *_i64(a,uint32(v))
*_i64(a,uint32(v+bk))=cX
cy= *_i32(a,uint32(c)+140)
aj=cy+u
bl=aj-bk
cY= *_i64(a,uint32(bl)+8)
*_i64(a,uint32(aj)+8)=cY
cZ= *_i64(a,uint32(bl))
*_i64(a,uint32(aj))=cZ
bm=2
bn=bj-bm
if bm<bn{u=u-32
bj=bn
goto aO
}
k:w= *_i32(a,uint32(c)+140)
*_i32(a,uint32(w)+12)=a8
*_i32(a,uint32(w)+8)= -1
*_i32(a,uint32(w)+4)=l3
*_i32(a,uint32(w))=4099
cz= *_i32(a,uint32(c)+280)
*_i32(a,uint32(c)+280)=cz+1
aP:goto E
l: *_i32(a,uint32(l4))=7
goto aP
aK:if i<=0{goto l
}
af=Fn34278(m,i<<5)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if af==0{goto l
}
ba= *_i32(a,uint32(c)+140)
bb= *_i32(a,uint32(c)+144)
if i<bb{goto aQ
}
ag=bb
aR:ah=i<<1
if ag<ah{goto aS
}
bc=ah
aT:bd=bc<<4
if bd!=0{goto aU
}
aV:ct=int32(*_u8(a,uint32(c)+148))
if ct!=0{goto aW
}
aX:cv=1
*_u8(a,uint32(c)+148)=uint8(cv)
*_i32(a,uint32(c)+144)=ah
*_i32(a,uint32(c)+140)=af
cw= *_i32(a,uint32(c)+280)
d=cw
goto aL
aQ:ag=i
goto aR
aS:bc=ag
goto aT
aU:base.MemoryCopy(m,af,ba,bd)
goto aV
aW:Fn34280(m,ba)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto aX
aM:be= *_i32(a,uint32(c)+140)
bf=4
bg=be+d<<(uint(bf)%32)
bh=d-1
bi=be+bh<<(uint(bf)%32)
cU= *_i64(a,uint32(bi)+8)
*_i64(a,uint32(bg)+8)=cU
cV= *_i64(a,uint32(bi))
*_i64(a,uint32(bg))=cV
ai=bh
goto aN
F:x=cC
goto G
H:ao=al
goto I
J:bp=x-ao
if am<bp{goto aY
}
bq=bp
aZ:br=0
if br<=am{goto a0
}
ap=br
a1:if an&2!=0{goto a2
}
bs= *_i32(a,uint32(ak)+16)
if bs!=0{aq=ap
ar=bs
goto f
}
goto K
aY:bq=am
goto aZ
a0:ap=bq
goto a1
a2:aq=ap
ar=b+78
goto f
L:y=cK
goto M
N:bw=at
goto O
P:av=bw
goto Q
R:by=y-av
if bu<by{goto a3
}
aw=by
a4:if au&2!=0{goto a5
}
bz= *_i32(a,uint32(as)+16)
if bz!=0{ax=aw
ay=bz
goto g
}
goto S
a3:aw=bu
goto a4
a5:ax=aw
ay=b+78
goto g
}
func Fn33243(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var P,Q,c,ay,R,az,aA,A,S,aB,h,B,G,T,U,d int32
var aC,o,p,aD,aE,V,aF,H,W,C,X,Y,q,r,j,aG int32
var Z,aa,I,aH,J,K,aI,L,ab,g,ac,ad,ae,i,b,af int32
var aJ,aK,e,aL,s,aM,ag,aN,aO,aP,aQ,aR,aS,t,aT,ah int32
var aU,aV,aW,ai,aX,aY,aZ,aj,a0,a1,u,a2,a3,k,a4,a5 int32
var a6,a7,a8,a9,ak,N,ba,bb,l,bc,al,n,bd,be,bf,bg int32
var am,bh,bi,bj,an,bk,bl,v,bm,ao,ap,bn,D,aq,ar,E int32
var as,w,x,F,O,at,y,z,bo,au int32
var f,av,aw,ax int64
P=0
Q= *_i32(a,uint32(l0)+616)
if Q==P{goto i
}
d=Q
j:aC=m.G0
o=aC-16
m.G0=o
p= *_i32(a,uint32(d)+376)
aD= *_i32(a,uint32(p)+36)
*_i32(a,uint32(d)+384)=aD
aE= *_i32(a,uint32(p)+56)
*_i32(a,uint32(d)+388)=aE
V=int32(*_u16(a,uint32(p)+240))
if V&17!=0{H=0
goto g
}
if V&2!=0{H=p+242
goto g
}
aF= *_i32(a,uint32(p)+252)
H=aF
g: *_i32(a,uint32(d)+392)=H
W=0
*_i32(a,uint32(d)+360)=W
*_i32(a,uint32(d)+16)=W
C= *_i32(a,uint32(d)+364)
if C!=0{goto k
}
l: *_i32(a,uint32(d)+736)=l2
*_i32(a,uint32(d)+732)=l1
*_i32(a,uint32(o)+12)=0
q=l4
m:r= *_i32(a,uint32(d)+736)
j= *_i32(a,uint32(d)+732)
aG= *_i32(a,uint32(j)+8)
Z=int32(*_i16(a,uint32(j)+4))
if Z<0{goto n
}
aa=Z>>5
o:if r<aa{goto p
}
au=q
q:m.G0=o+16
return au
i:c=Fn34278(m,744)
a=m.M
ay=m.ExcPending
if ay!=0{goto h
}
if c==0{goto r
}
az= *_i32(a,uint32(l0)+4)
aA= *_i32(a,uint32(c)+380)
f=0
*_i64(a,uint32(c)+380)=f
*_i64(a,uint32(c)+388)=f
*_i64(a,uint32(c)+396)=f
A=0
*_i32(a,uint32(c)+460)=A
*_i64(a,uint32(c)+452)=f
*_i64(a,uint32(c)+444)=f
*_i64(a,uint32(c)+436)=f
*_i64(a,uint32(c)+428)=f
*_i64(a,uint32(c)+420)=f
*_i64(a,uint32(c)+412)=f
*_u8(a,uint32(c)+372)=uint8(A)
*_i32(a,uint32(c)+368)= -1
*_i64(a,uint32(c)+360)=f
*_u8(a,uint32(c)+32)=uint8(A)
S=40
*_i32(a,uint32(c)+28)=S
*_i32(a,uint32(c)+16)=A
*_i32(a,uint32(c)+376)=l0
*_i32(a,uint32(c))=25879124
*_i32(a,uint32(c)+408)=301989888
*_i32(a,uint32(c)+24)=c+S
*_i32(a,uint32(c)+8)=c+380
*_i32(a,uint32(c)+4)=aA
*_i32(a,uint32(c)+404)=az
*_i64(a,uint32(c)+732)=f
aB= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c)+396)=aB
h=P
B=c+468
s:if uint32(h)<40{goto t
}
G=4480
u:if uint32(h)<19{goto v
}
T=G
w: *_i32(a,uint32(B-4))=(T+h)<<13|455
if h!=66{goto x
}
*_i32(a,uint32(l0)+616)=c
*_i32(a,uint32(c)+400)=c+464
d=c
goto j
h:return 0
r:R=0
*_i32(a,uint32(l0)+616)=R
return R
t:G=4430
goto u
v:T=4352
goto w
x:if uint32(h+1)<19{goto y
}
U=G
z: *_i32(a,uint32(B))=(U+h)<<13+8647
h=h+2
B=B+8
goto s
y:U=4352
goto z
k: *_i32(a,uint32(C)+132)=0
X=int32(*_u16(a,uint32(C)+8))
if X&1!=0{goto A
}
Y=X&30
B: *_u16(a,uint32(C)+8)=uint16(Y)
goto l
A:Y=2
goto B
n:aa=aG
goto o
p:I=0
*_i32(a,uint32(d)+360)=I
*_i32(a,uint32(d)+16)=I
aH= *_i32(a,uint32(j)+8)
J=int32(*_i16(a,uint32(j)+4))
if J<I{goto C
}
K=J>>5
D:if uint32(K)<=uint32(r){i=65535
goto a
}
aI= *_i32(a,uint32(j)+16)
if J&2!=0{goto E
}
L=aI
F:ab=L+r<<1
g=int32(*_u16(a,uint32(ab)))
if g&63488!=55296{i=g
goto a
}
if g&1024==0{goto G
}
if r<=0{i=g
goto a
}
ae=int32(*_u16(a,uint32(ab-2)))
if ae&64512!=55296{i=g
goto a
}
i=g+ae<<10-56613888
a:b=i
H:if uint32(b)<65536{goto I
}
af=2
J:aJ= *_i32(a,uint32(d)+736)
*_i32(a,uint32(d)+736)=af+aJ
aK= *_i32(a,uint32(d)+376)
e= *_i32(a,uint32(aK)+16)
aL= *_i32(a,uint32(e)+4)
if aL!=0{goto K
}
ah= *_i32(a,uint32(e)+8)
if ah!=0{goto L
}
if 1114112<=uint32(b){goto M
}
k= *_i32(a,uint32(e)+52)
a4= *_i32(a,uint32(k)+uint32(_consts[122]))
if a4<=b{goto N
}
a8= *_i32(a,uint32(k)+uint32(_consts[123]))
if b&2096128==55296{goto O
}
a9= *_i32(a,uint32(k+int32(uint32(b)>>9)&8388604))
ak=a9+int32(uint32(b)>>5)&63
P:N=2
ba= *_i32(a,uint32(k+ak<<(uint(N)%32)+2176))
bb= *_i32(a,uint32(a8+ba<<(uint(N)%32)+b&31<<(uint(N)%32)))
l=bb
b:if l==192{goto Q
}
ao=d+380
ap=l
R:Fn33038(m,d,ao,b,ap,1,o+12)
a=m.M
bn=m.ExcPending
if bn!=0{goto h
}
D= *_i32(a,uint32(d)+16)
if D<=0{z=q
goto f
}
aq= *_i32(a,uint32(d)+24)
ar=0
if D!=1{goto S
}
at=ar
y=q
T:ax= *_i64(a,uint32(aq+at<<3))
if ax==0{z=y
goto f
}
if y<=30{goto U
}
V:z=y+1
f:bo= *_i32(a,uint32(o)+12)
if bo<=0{q=z
goto m
}
au=z
goto q
C:K=aH
goto D
E:L=j+6
goto F
G:ac=r+1
if ac==K{i=g
goto a
}
ad=int32(*_u16(a,uint32(L+ac<<1)))
if ad&64512!=56320{i=g
goto a
}
b=g<<10+ad-56613888
goto H
I:af=1
goto J
K:s= *_i32(a,uint32(e))
if uint32(b)<=55295{goto W
}
if uint32(b)<=65535{goto X
}
if 1114112<=uint32(b){goto Y
}
aP= *_i32(a,uint32(e)+32)
if aP<=b{goto Z
}
aR=int32(*_u16(a,uint32(s+int32(uint32(b)>>10)&4194302)+uint32(_consts[124])))
aS=int32(*_u16(a,uint32(s+int32(uint32(b)>>4)&126+aR<<1)))
t=b&31+aS<<2
c:aT=int32(*_u16(a,uint32(s+t<<1)))
l=aT
goto b
W:aM=int32(*_u16(a,uint32(s+int32(uint32(b)>>4)&268435454)))
t=b&31+aM<<2
goto c
X:if uint32(b)<56320{goto aa
}
ag=0
ab:aN=int32(*_u16(a,uint32(s+ag+int32(uint32(b)>>4)&268435454)))
t=b&31+aN<<2
goto c
aa:ag=640
goto ab
Y:aO= *_i32(a,uint32(e)+12)
t=aO+128
goto c
Z:aQ= *_i32(a,uint32(e)+36)
t=aQ
goto c
L:if uint32(b)<=55295{goto ac
}
if uint32(b)<=65535{goto ad
}
if 1114111<uint32(b){u=128
goto d
}
aY= *_i32(a,uint32(e)+32)
if aY<=b{goto ae
}
aj= *_i32(a,uint32(e))
a0=int32(*_u16(a,uint32(aj+int32(uint32(b)>>10)&4194302)+uint32(_consts[124])))
a1=int32(*_u16(a,uint32(aj+int32(uint32(b)>>4)&126+a0<<1)))
u=b&31+a1<<2
d:a2= *_i32(a,uint32(ah+u<<2))
l=a2
goto b
ac:aU= *_i32(a,uint32(e))
aV=int32(*_u16(a,uint32(aU+int32(uint32(b)>>4)&268435454)))
u=b&31+aV<<2
goto d
ad:aW= *_i32(a,uint32(e))
if uint32(b)<56320{goto af
}
ai=0
ag:aX=int32(*_u16(a,uint32(aW+ai+int32(uint32(b)>>4)&268435454)))
u=b&31+aX<<2
goto d
af:ai=640
goto ag
ae:aZ= *_i32(a,uint32(e)+36)
u=aZ
goto d
M:a3= *_i32(a,uint32(e)+28)
l=a3
goto b
N:a5= *_i32(a,uint32(k)+uint32(_consts[123]))
a6= *_i32(a,uint32(k)+uint32(_consts[125]))
a7= *_i32(a,uint32(a5+a6<<2-16))
l=a7
goto b
O:ak=int32(uint32(b)>>5)+320
goto P
Q:bc= *_i32(a,uint32(d)+376)
al= *_i32(a,uint32(bc)+8)
n= *_i32(a,uint32(al))
bd= *_i32(a,uint32(n)+8)
if uint32(b)<=55295{goto ah
}
if uint32(b)<=65535{goto ai
}
if 1114111<uint32(b){v=128
goto e
}
bi= *_i32(a,uint32(n)+32)
if bi<=b{goto aj
}
an= *_i32(a,uint32(n))
bk=int32(*_u16(a,uint32(an+int32(uint32(b)>>10)&4194302)+uint32(_consts[124])))
bl=int32(*_u16(a,uint32(an+int32(uint32(b)>>4)&126+bk<<1)))
v=b&31+bl<<2
e:bm= *_i32(a,uint32(bd+v<<2))
ao=al
ap=bm
goto R
ah:be= *_i32(a,uint32(n))
bf=int32(*_u16(a,uint32(be+int32(uint32(b)>>4)&268435454)))
v=b&31+bf<<2
goto e
ai:bg= *_i32(a,uint32(n))
if uint32(b)<56320{goto ak
}
am=0
al:bh=int32(*_u16(a,uint32(bg+am+int32(uint32(b)>>4)&268435454)))
v=b&31+bh<<2
goto e
ak:am=640
goto al
aj:bj= *_i32(a,uint32(n)+36)
v=bj
goto e
S:E=aq
as=ar
w=q
am:av= *_i64(a,uint32(E))
if av!=0{goto an
}
x=w
ao:aw= *_i64(a,uint32(E+8))
if aw!=0{goto ap
}
F=x
aq:O=as+2
if D&2147483646!=O{E=E+16
as=O
w=F
goto am
}
if D&1==0{z=F
goto f
}
at=O
y=F
goto T
an:if w<=30{goto ar
}
as:x=w+1
goto ao
ar: *_i64(a,uint32(l3+w<<3))=av
goto as
ap:if x<=30{goto at
}
au:F=x+1
goto aq
at: *_i64(a,uint32(l3+x<<3))=aw
goto au
U: *_i64(a,uint32(l3+y<<3))=ax
goto V
}
func Fn33847(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,aC,b,v,aD,e,w,aE,aF,c,aG,aH,f,aI,aJ,aK int32
var W,aL,aM,aN,aO,x,y,z,X,k,A,aP,Y,aQ,Z,aR int32
var aa,ab,ac,l,B,C,aS,D,E,ad,ae,aT,g,aU,af,ag int32
var n,ah,o,aV,aW,aX,aY,aZ,F,a0,a1,a2,G,ai,a3,a4 int32
var a5,a6,a7,a8,aj,a9,ak,ba,bb,bc,H,I,J,p,K,bd int32
var al,be,am,bf,an,h,q,bg,L,N,ao,ap,bh,bi,O,bj int32
var bk,bl,r,aq,bm,bn,bo,bp,bq,P,ar,as,at,br,s,au int32
var bs,bt,bu,bv,Q,R,t,S,bw,av,bx,by,aw,bz,bA,ax int32
var bB,i,bC,T,U,ay,bD,j,d,bE,bF,bG,bH,bI,bJ,bK int32
var bL,bM,V int32
var az,aA,aB int64
_,_,_,_,_,_,_,_=aE,aG,aI,aS,a6,bg,bp,bC
u=0
aC=m.G0
b=aC-208
m.G0=b
v= -1
aD= *_i32(a,uint32(l4))
if u<aD{V=v
goto h
}
e=0
*_i32(a,uint32(b)+80)=e
w=40
*_i32(a,uint32(b)+32)=w
*_i32(a,uint32(b)+28)=b+37
*_i32(a,uint32(b)+136)=e
*_i32(a,uint32(b)+88)=w
*_i32(a,uint32(b)+84)=b+93
*_u16(a,uint32(b)+36)=uint16(e)
*_i32(a,uint32(b)+192)=e
*_i32(a,uint32(b)+144)=w
*_i32(a,uint32(b)+140)=b+149
*_u16(a,uint32(b)+92)=uint16(e)
*_u16(a,uint32(b)+148)=uint16(e)
az= *_i64(a,uint32(l3))
aA= *_i64(a,uint32(l2))
aB= *_i64(a,uint32(l1))
aE=Fn34270(m,b+28,base.I32_wrap_i64(aB),base.I32_wrap_i64(int64(uint64(aB)>>32)),l4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
c=b+84
aG=Fn34270(m,c,base.I32_wrap_i64(aA),base.I32_wrap_i64(int64(uint64(aA)>>32)),l4)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f=b+140
aI=Fn34270(m,f,base.I32_wrap_i64(az),base.I32_wrap_i64(int64(uint64(az)>>32)),l4)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i64(a,uint32(b)+196)= -1
aK= *_i32(a,uint32(l4))
if 0<aK{d=v
goto b
}
W= *_i32(a,uint32(l0))
if W<=0{j=1
goto c
}
aL= *_i32(a,uint32(l0)+4)
aM= *_i32(a,uint32(b)+140)
aN= *_i32(a,uint32(b)+84)
aO= *_i32(a,uint32(b)+28)
x=0
y=W
z=u
X=u
j:k=int32(uint32(x+y)>>1)
A= *_i32(a,uint32(aL+k<<2))
aP= *_i32(a,uint32(A)+4)
Y=Fn37990(m,aP,aO)
a=m.M
if Y==0{goto k
}
l=Y
B=z
C=X
l:aS=base.B2i32(l<0)
if l<0{goto m
}
D=x
n:if l<0{goto o
}
E=k
p:if D<E{x=D
y=E
z=B
X=C
goto j
}
ad=1
if C&ad==0{j=ad
goto c
}
if B&1==0{goto d
}
q:ao=0
*_u8(a,uint32(b)+205)=uint8(ao)
ap=2
bh= *_i32(a,uint32(b)+140)
bi=Fn37990(m,bh,9424170)
a=m.M
if bi==ao{j=ap
goto c
}
O=0
bj= *_i32(a,uint32(f)+52)
if O<bj{goto r
}
s:r=b+8
aq=9424170
*_i32(a,uint32(r))=aq
bm=Fn37997(m,aq)
a=m.M
*_i32(a,uint32(r)+4)=bm
bn= *_i32(a,uint32(r))
bo= *_i32(a,uint32(r)+4)
bp=Fn34270(m,f,bn,bo,l4)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
P=b+24
ar=b+207
as=b+206
at=b+205
br= *_i32(a,uint32(l4))
if 0<br{goto e
}
s=0
*_u8(a,uint32(ar))=uint8(s)
*_u8(a,uint32(as))=uint8(s)
*_u8(a,uint32(at))=uint8(s)
au= *_i32(a,uint32(l0))
if au<=s{goto e
}
bs= *_i32(a,uint32(P)+116)
bt= *_i32(a,uint32(P)+60)
bu= *_i32(a,uint32(P)+4)
bv= *_i32(a,uint32(l0)+4)
Q=au
R=0
t:t=int32(uint32(Q+R)>>1)
S= *_i32(a,uint32(bv+t<<2))
bw= *_i32(a,uint32(S)+4)
av=Fn37990(m,bw,bu)
a=m.M
if av!=0{i=av
goto f
}
bx=1
*_u8(a,uint32(ar))=uint8(bx)
by= *_i32(a,uint32(S)+60)
aw=Fn37990(m,by,bt)
a=m.M
if aw!=0{i=aw
goto f
}
bz=1
*_u8(a,uint32(as))=uint8(bz)
bA= *_i32(a,uint32(S)+116)
ax=Fn37990(m,bA,bs)
a=m.M
if ax!=0{i=ax
goto f
}
bB=1
*_u8(a,uint32(at))=uint8(bB)
ay=t
u:bD=int32(*_u8(a,uint32(b)+205))
if bD!=0{d=ay
goto b
}
j=ap
c: *_i32(a,uint32(l4))=j
d= -1
b:bE=int32(*_u8(a,uint32(b)+148))
if bE!=0{goto v
}
w:bH=int32(*_u8(a,uint32(b)+92))
if bH!=0{goto x
}
i:bK=int32(*_u8(a,uint32(b)+36))
if bK==0{V=d
goto h
}
bL= *_i32(a,uint32(b)+28)
Fn34280(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
V=d
h:m.G0=b+208
return V
a:return 0
k:aQ= *_i32(a,uint32(A)+60)
Z=Fn37990(m,aQ,aN)
a=m.M
if Z==0{goto y
}
ab=Z
ac=z
z:l=ab
B=ac
C=1
goto l
y:aR= *_i32(a,uint32(A)+116)
aa=Fn37990(m,aR,aM)
a=m.M
if aa!=0{ab=aa
ac=1
goto z
}
d=k
goto b
m:D=k+1
goto n
o:E=y
goto p
d:ae= *_i32(a,uint32(c)+52)
if ae<=0{goto A
}
aT= *_i32(a,uint32(c))
g=ae-1
B:aU=int32(*_u8(a,uint32(g+aT)))
if 45!=aU{goto C
}
ag=g
D:n=ag
E:if 0<n{goto F
}
aY= *_i32(a,uint32(b)+84)
aZ=Fn37990(m,aY,8497425)
a=m.M
if aZ==0{goto G
}
F=0
a0= *_i32(a,uint32(c)+52)
if F<a0{goto H
}
I:G=b+16
ai=8497425
*_i32(a,uint32(G))=ai
a3=Fn37997(m,ai)
a=m.M
*_i32(a,uint32(G)+4)=a3
a4= *_i32(a,uint32(G))
a5= *_i32(a,uint32(b)+20)
a6=Fn34270(m,c,a4,a5,l4)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
J:a8= *_i32(a,uint32(l4))
if 0<a8{d=v
goto b
}
aj= *_i32(a,uint32(l0))
if aj<=0{goto d
}
a9= *_i32(a,uint32(l0)+4)
ak=0
ba= *_i32(a,uint32(b)+140)
bb= *_i32(a,uint32(b)+84)
bc= *_i32(a,uint32(b)+28)
H=ak
I=aj
J=ak
K:p=int32(uint32(H+I)>>1)
K= *_i32(a,uint32(a9+p<<2))
bd= *_i32(a,uint32(K)+4)
al=Fn37990(m,bd,bc)
a=m.M
if al!=0{h=al
q=J
goto g
}
be= *_i32(a,uint32(K)+60)
am=Fn37990(m,be,bb)
a=m.M
if am!=0{h=am
q=J
goto g
}
bf= *_i32(a,uint32(K)+116)
an=Fn37990(m,bf,ba)
a=m.M
if an!=0{h=an
q=1
goto g
}
d=p
goto b
A:n= -1
goto E
C:af=1
if 2<=g+af{g=g-af
goto B
}
ag= -1
goto D
F:ah=0
if ah<n{goto L
}
o=ah
M:aV= *_i32(a,uint32(c)+52)
if o<aV{goto N
}
O:goto J
L:o=n
goto M
N: *_i32(a,uint32(c)+52)=o
aW= *_i32(a,uint32(c))
aX=0
*_u8(a,uint32(aW+o))=uint8(aX)
goto O
G:j=2
goto c
H: *_i32(a,uint32(c)+52)=F
a1= *_i32(a,uint32(c))
a2=0
*_u8(a,uint32(a1+F))=uint8(a2)
goto I
P:if q&1==0{goto d
}
goto q
g:bg=base.B2i32(h<0)
if h<0{goto Q
}
L=H
R:if h<0{goto S
}
N=p
T:if L<N{H=L
I=N
J=q
goto K
}
goto P
Q:L=p+1
goto R
S:N=I
goto T
r: *_i32(a,uint32(f)+52)=O
bk= *_i32(a,uint32(f))
bl=0
*_u8(a,uint32(bk+O))=uint8(bl)
goto s
e:ay= -1
goto u
f:bC=base.B2i32(i<0)
if i<0{goto U
}
T=R
V:if i<0{goto W
}
U=t
X:if T<U{Q=U
R=T
goto t
}
goto e
U:T=t+1
goto V
W:U=Q
goto X
v:bF= *_i32(a,uint32(b)+140)
Fn34280(m,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto w
x:bI= *_i32(a,uint32(b)+84)
Fn34280(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto i
goto i
}
func Fn33938(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ae,af,aX,aY,ag,n,ah,s,aZ,W,a0,D,X,ai,h,e int32
var aj,a1,Y,ak,a2,al,a3,a4,a5,t,am,an,j,k,b,a6 int32
var a7,ao,ap,aq,u,f,v,a8,a9,ba,bb,bc,bd,be,K,E int32
var bf,Z,bg,w,bh,bi,ar,x,bj,bk,y,bl,bm,bn,bo,bp int32
var bq,L,br,o,as,at,bs,bt,bu,bv,au,av,aw,ax,ay,bw int32
var F,p,az,N,O,bx,aA,aB,q,aC,aD,G,l,c,by,bz int32
var aE,aF,aG,P,g,z,bA,bB,bC,bD,bE,bF,bG,Q,H,bH int32
var aa,bI,A,bJ,bK,aH,B,bL,bM,C,bN,bO,bP,bQ,bR,bS int32
var R,bT,r,aI,aJ,bU,bV,bW,bX,aK,aL,aM,aN,aO,bY,I int32
var S,bZ,ab,b0,aP,b1,T,b2,U,b3,aQ,aR,J,aS,aT,aU int32
var b4,ac,b5,V,b6,d,i,b7,aV,aW,ad int32
ae=0
af=int32(*_i8(a,uint32(l0)+472))
if af<ae{goto w
}
ag= *_i32(a,uint32(l0)+376)
n= *_i32(a,uint32(l0)+380)
ah= *_i32(a,uint32(l0)+388)
s= *_i32(a,uint32(l0)+392)
if af!=0{goto x
}
y:if n!=ag{V=n-2
goto z
}
if s==ag{W=n
goto n
}
*_i32(a,uint32(l0)+384)=s
*_i32(a,uint32(l0)+396)=s
*_i32(a,uint32(l0)+380)=s
W=s
n:a0=255
*_u8(a,uint32(l0)+472)=uint8(a0)
*_i32(a,uint32(l0)+376)=ah
D=W
X=ah
A:ai= -1
if D==X{ad=ai
goto o
}
h=D-2
*_i32(a,uint32(l0)+380)=h
e=int32(*_u16(a,uint32(h)))
if uint32(e)<768{d=e
i=h
goto a
}
aj=int32(*_u8(a,uint32(int32(uint32(e)>>5))+uint32(_consts[126])))
if aj==0{d=e
i=h
goto a
}
a1= *_i32(a,uint32(aj<<2)+uint32(_consts[127]))
if int32(uint32(a1)>>(uint(e)%32))&1==0{d=e
i=h
goto a
}
if e&65281!=3841{goto B
}
C: *_i32(a,uint32(l0)+380)=D
al=0
a3= *_i32(a,uint32(l1))
if al<a3{ac=al
goto p
}
a4= *_i32(a,uint32(l0)+388)
a5= *_i32(a,uint32(l0)+380)
t=a5
am=a4
an=ae
D:j=t-2
k=int32(*_u16(a,uint32(j)))
b= *_i32(a,uint32(l0)+404)
a6=int32(*_u16(a,uint32(b)+4))
if uint32(k)<uint32(a6){goto E
}
if k&64512!=56320{goto F
}
if uint32(j)<=uint32(am){u=j
f=k
goto g
}
ap=t-4
aq=int32(*_u16(a,uint32(ap)))
if aq&64512!=55296{u=j
f=k
goto g
}
u=ap
f=k+aq<<10-56613888
g:if f&-1024!=55296{goto G
}
Z=1
bg=int32(*_u16(a,uint32(b)+22))
if uint32(Z)<uint32(bg){o=Z
goto e
}
w=Z
H:bh=int32(*_u16(a,uint32(b)+30))
if uint32(bh)<=uint32(w){F=0
goto b
}
bi=int32(*_u16(a,uint32(b)+26))
if uint32(bi)<=uint32(w){o=w
goto e
}
ar=w&6
if 3<=uint32(ar){goto I
}
p=int32(uint32(ar)>>1)
q:az=p&255
if az!=0{goto J
}
N=u
O=p
h:bx= *_i32(a,uint32(l0)+380)
if t==bx{J=N
aS=O
goto r
}
*_i32(a,uint32(l0)+376)=t
*_i32(a,uint32(l0)+392)=t
s:b4=0
*_u8(a,uint32(l0)+472)=uint8(b4)
ac=1
p:if ac==0{ad=ai
goto o
}
b5= *_i32(a,uint32(l0)+380)
V=b5-2
z: *_i32(a,uint32(l0)+380)=V
b6=int32(*_u16(a,uint32(V)))
d=b6
i=V
a:if d&64512!=56320{goto K
}
b7= *_i32(a,uint32(l0)+376)
if b7==i{goto L
}
aV=i-2
aW=int32(*_u16(a,uint32(aV)))
if aW&64512!=55296{goto M
}
*_i32(a,uint32(l0)+380)=aV
ad=d+aW<<10-56613888
o:return ad
w:aX= *_i32(a,uint32(l0)+376)
aY= *_i32(a,uint32(l0)+380)
D=aY
X=aX
goto A
x: *_i32(a,uint32(l0)+384)=n
*_i32(a,uint32(l0)+396)=n
if s==n{W=n
goto n
}
aZ=0
*_u8(a,uint32(l0)+472)=uint8(aZ)
goto y
B:if h==X{d=e
i=h
goto a
}
Y=int32(*_u16(a,uint32(D-4)))
if uint32(Y)<192{d=e
i=h
goto a
}
ak=int32(*_u8(a,uint32(int32(uint32(Y)>>5))+uint32(_consts[128])))
if ak==0{d=e
i=h
goto a
}
a2= *_i32(a,uint32(ak<<2)+uint32(_consts[129]))
if int32(uint32(a2)>>(uint(Y)%32))&1==0{d=e
i=h
goto a
}
goto C
N: *_i32(a,uint32(l0)+376)=J
*_i32(a,uint32(l0)+392)=J
goto s
r:aT=int32(uint32(aS)>>8)
if aT!=0{goto O
}
P:goto N
J:aA=an&255
if uint32(aA)<uint32(az){goto Q
}
aB=0
R:if aB!=0{goto t
}
switch p-33154{case 0,2:goto t
default:J=u
aS=p
goto r
}
E:N=j
O=0
goto h
F:a7= *_i32(a,uint32(b)+40)
ao=int32(*_u8(a,uint32(a7+int32(uint32(k)>>8))))
if ao==0{goto S
}
if int32(1)<<(uint(int32(uint32(k)>>5)&7)%32)&ao!=0{u=j
f=k
goto g
}
N=j
O=0
goto h
S:N=j
O=0
goto h
b:p=F
goto q
e:as=0
at=o&65535
bs=int32(*_u16(a,uint32(b)+10))
if uint32(at)<=uint32(bs){F=as
goto b
}
bt=int32(*_u16(a,uint32(b)+12))
if at==bt|1{F=as
goto b
}
bu= *_i32(a,uint32(b)+36)
bv=int32(*_u16(a,uint32(b)+22))
au=int32(*_u16(a,uint32(b)+26))
if uint32(o&65535)<uint32(au){goto T
}
av=bv+(o-au)
U:aw=bu+av&65534
ax=int32(*_u16(a,uint32(aw)))
ay=int32(uint32(ax)>>8)
if ax&128==0{F=ay
goto b
}
bw=int32(*_u8(a,uint32(aw-1)))
F=bw<<8|ay
goto b
G:v= *_i32(a,uint32(b)+32)
a8= *_i32(a,uint32(v)+4)
if uint32(f)<=65535{goto V
}
if uint32(f)<=1114111{goto W
}
be= *_i32(a,uint32(v)+12)
K=be-1
i:E=int32(*_u16(a,uint32(a8+K<<1)))
bf=int32(*_u16(a,uint32(b)+22))
if uint32(E)<uint32(bf){o=E
goto e
}
if uint32(E)<64512{w=E
goto H
}
p=int32(uint32(E)>>1)&255*257
goto q
V:a9= *_i32(a,uint32(v))
ba=int32(*_u16(a,uint32(a9+int32(uint32(f)>>5)&134217726)))
K=ba+f&63
goto i
W:bb= *_i32(a,uint32(v)+16)
if!(bb<=f){bd=Fn35190(m,v,f)
a=m.M
K=bd
goto i
}
bc= *_i32(a,uint32(v)+12)
K=bc-2
goto i
I:x= *_i32(a,uint32(b)+32)
bj= *_i32(a,uint32(x)+4)
bk=int32(*_u16(a,uint32(b)+24))
y=f+int32(uint32(w)>>3)-bk
if uint32(y)<=65535{goto X
}
if uint32(y)<=1114111{goto Y
}
bq= *_i32(a,uint32(x)+12)
L=bq-1
j:br=int32(*_u16(a,uint32(bj+L<<1)))
o=br
goto e
X:bl= *_i32(a,uint32(x))
bm=int32(*_u16(a,uint32(bl+int32(uint32(y)>>5)&134217726)))
L=bm+y&63
goto j
Y:bn= *_i32(a,uint32(x)+16)
if!(bn<=y){bp=Fn35190(m,x,y)
a=m.M
L=bp
goto j
}
bo= *_i32(a,uint32(x)+12)
L=bo-2
goto j
T:av=o
goto U
t:q=u
aC=p
Z:if uint32(aC&65535)<256{goto c
}
aD= *_i32(a,uint32(l0)+388)
if q==aD{goto c
}
G=q-2
l=int32(*_u16(a,uint32(G)))
c= *_i32(a,uint32(l0)+404)
by=int32(*_u16(a,uint32(c)+4))
if uint32(l)<uint32(by){goto c
}
if l&64512!=56320{goto aa
}
if uint32(G)<=uint32(aD){P=G
g=l
goto k
}
aF=q-4
aG=int32(*_u16(a,uint32(aF)))
if aG&64512!=55296{P=G
g=l
goto k
}
P=aF
g=l+aG<<10-56613888
k:if g&-1024!=55296{goto ab
}
aa=1
bI=int32(*_u16(a,uint32(c)+22))
if uint32(aa)<uint32(bI){r=aa
goto f
}
A=aa
ac:bJ=int32(*_u16(a,uint32(c)+30))
if uint32(bJ)<=uint32(A){I=0
goto d
}
bK=int32(*_u16(a,uint32(c)+26))
if uint32(bK)<=uint32(A){r=A
goto f
}
aH=A&6
if 3<=uint32(aH){goto ad
}
S=int32(uint32(aH)>>1)
u:if S!=0{q=P
aC=S
goto Z
}
c:bZ= *_i32(a,uint32(l0)+404)
ab= *_i32(a,uint32(l0)+380)
Fn34561(m,bZ,q,ab,l0+408,(ab-q)>>1,l1)
a=m.M
b0=m.ExcPending
if b0!=0{goto ae
}
aP=0
b1= *_i32(a,uint32(l1))
if aP<b1{ac=aP
goto p
}
*_i32(a,uint32(l0)+396)=ab
*_i32(a,uint32(l0)+392)=q
T=int32(*_i16(a,uint32(l0)+412))
if T&17!=0{U=0
goto v
}
if T&2!=0{U=l0+414
goto v
}
b2= *_i32(a,uint32(l0)+424)
U=b2
v: *_i32(a,uint32(l0)+376)=U
b3= *_i32(a,uint32(l0)+416)
if T<0{goto af
}
aQ=T>>5
ag:aR=U+aQ<<1
*_i32(a,uint32(l0)+384)=aR
*_i32(a,uint32(l0)+380)=aR
goto s
Q:aB=aA
goto R
aa:bz= *_i32(a,uint32(c)+40)
aE=int32(*_u8(a,uint32(bz+int32(uint32(l)>>8))))
if aE==0{goto c
}
if int32(1)<<(uint(int32(uint32(l)>>5)&7)%32)&aE!=0{P=G
g=l
goto k
}
goto c
d:S=I
goto u
f:aI=0
aJ=r&65535
bU=int32(*_u16(a,uint32(c)+10))
if uint32(aJ)<=uint32(bU){I=aI
goto d
}
bV=int32(*_u16(a,uint32(c)+12))
if aJ==bV|1{I=aI
goto d
}
bW= *_i32(a,uint32(c)+36)
bX=int32(*_u16(a,uint32(c)+22))
aK=int32(*_u16(a,uint32(c)+26))
if uint32(r&65535)<uint32(aK){goto ah
}
aL=bX+(r-aK)
ai:aM=bW+aL&65534
aN=int32(*_u16(a,uint32(aM)))
aO=int32(uint32(aN)>>8)
if aN&128==0{I=aO
goto d
}
bY=int32(*_u8(a,uint32(aM-1)))
I=bY<<8|aO
goto d
ab:z= *_i32(a,uint32(c)+32)
bA= *_i32(a,uint32(z)+4)
if uint32(g)<=65535{goto aj
}
if uint32(g)<=1114111{goto ak
}
bG= *_i32(a,uint32(z)+12)
Q=bG-1
l:H=int32(*_u16(a,uint32(bA+Q<<1)))
bH=int32(*_u16(a,uint32(c)+22))
if uint32(H)<uint32(bH){r=H
goto f
}
if uint32(H)<64512{A=H
goto ac
}
S=int32(uint32(H)>>1)&255*257
goto u
aj:bB= *_i32(a,uint32(z))
bC=int32(*_u16(a,uint32(bB+int32(uint32(g)>>5)&134217726)))
Q=bC+g&63
goto l
ak:bD= *_i32(a,uint32(z)+16)
if!(bD<=g){bF=Fn35190(m,z,g)
a=m.M
Q=bF
goto l
}
bE= *_i32(a,uint32(z)+12)
Q=bE-2
goto l
ad:B= *_i32(a,uint32(c)+32)
bL= *_i32(a,uint32(B)+4)
bM=int32(*_u16(a,uint32(c)+24))
C=g+int32(uint32(A)>>3)-bM
if uint32(C)<=65535{goto al
}
if uint32(C)<=1114111{goto am
}
bS= *_i32(a,uint32(B)+12)
R=bS-1
m:bT=int32(*_u16(a,uint32(bL+R<<1)))
r=bT
goto f
al:bN= *_i32(a,uint32(B))
bO=int32(*_u16(a,uint32(bN+int32(uint32(C)>>5)&134217726)))
R=bO+C&63
goto m
am:bP= *_i32(a,uint32(B)+16)
if!(bP<=C){bR=Fn35190(m,B,C)
a=m.M
R=bR
goto m
}
bQ= *_i32(a,uint32(B)+12)
R=bQ-2
goto m
ah:aL=r
goto ai
ae:return 0
af:aQ=b3
goto ag
O:aU= *_i32(a,uint32(l0)+388)
if aU!=J{t=J
am=aU
an=aT
goto D
}
goto P
K:return d
L:return d
M:return d
}
func Fn34531(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,u,aO,v,aP,aQ,f,w,g,T,aR,aS,U,aT,n,V int32
var W,h,aU,aV,x,aW,X,aX,Y,Z,F,aa,ab,aY,G,ac int32
var ad,aZ,ae,a0,af,a1,H,a2,y,c,z,A,a3,a4,o,a5 int32
var a6,a7,a8,a9,p,q,ag,ba,d,B,i,ah,bb,bc,ai,bd int32
var r,aj,ak,s,be,bf,C,bg,al,bh,am,an,I,ao,ap,bi int32
var J,aq,ar,bj,as,bk,at,bl,au,av,K,bm,L,j,N,O int32
var bn,aw,e,bo,bp,bq,br,bs,bt,bu,bv,t,D,bw,ax,P int32
var k,bx,ay,Q,az,by,aA,bz,bA,aB,aC,bB,bC,bD,bE,bF int32
var aD,R,bG,E,bH,aE,aF,bI,bJ,bK,bL,bM,l,bN,bO,aG int32
var aH,aI,aJ,S,aK,aL,aM,aN,bP,bQ int32
_,_,_,_,_,_=bC,bE,bI,bL,bN,bP
b= *_i32(a,uint32(l0)+4)
u=int32(*_i8(a,uint32(l0)+8))
aO=m.G0
v=aO-80
m.G0=v
aP= *_i32(a,uint32(l5)+8)
aQ= *_i32(a,uint32(l5)+16)
if aP==aQ{goto q
}
if l2==l1{p=l1
goto b
}
f=l1
g:w=f+2
g=int32(*_u16(a,uint32(f)))
if g&63488!=55296{goto r
}
U=0
if base.B2i32(g&1024==U)&base.B2i32(l2!=w)==U{goto s
}
n= *_i32(a,uint32(b)+32)
V=int32(*_u16(a,uint32(w)))
if V&64512!=56320{H=n
goto h
}
W=f+4
h=g<<10+V-56613888
aU= *_i32(a,uint32(n)+16)
if aU<=h{goto t
}
x= *_i32(a,uint32(n))
aW=int32(*_u8(a,uint32(n)+22))
if aW!=0{goto u
}
X=2040
v:aX=int32(*_u16(a,uint32(x+h>>14<<1+X)))
Y=int32(*_i16(a,uint32(x+int32(uint32(h)>>8)&62+aX<<1)))
Z=Y&65535
F=int32(uint32(h)>>4)
aa=F&31
if 0<=Y{goto w
}
G=1
ac=2
ad=x+Z&32767<<(uint(G)%32)+F&24<<(uint(G)%32)+int32(uint32(aa)>>(uint(ac)%32))&6
aZ=int32(*_u16(a,uint32(ad)))
ae=F&7<<(uint(G)%32)
a0=int32(*_u16(a,uint32(ad+ae)+2))
af=aZ<<(uint(ae+ac)%32)&196608|a0
x:a1= *_i32(a,uint32(b)+32)
y=af+h&15
c=W
z=h
A=a1
d:a3=int32(*_u16(a,uint32(b)+6))
if uint32(z)<uint32(a3){p=f
goto b
}
a4= *_i32(a,uint32(A)+4)
o=int32(*_u16(a,uint32(a4+y<<1)))
a5=int32(*_u16(a,uint32(b)+18))
if uint32(o)<uint32(a5){p=f
goto b
}
a6=int32(*_u16(a,uint32(b)+22))
if uint32(a6)<=uint32(o){goto y
}
z:if o&1!=0{goto A
}
if l2!=c{f=c
goto g
}
p=c
b:q=p
e:if q==l1{goto B
}
ag= *_i32(a,uint32(l5)+8)
ba= *_i32(a,uint32(l5)+16)
d=ba
i:if d==ag{t=d
goto c
}
B=d-2
i=int32(*_u16(a,uint32(B)))
if i&63488!=55296{goto C
}
if i&1024!=0{goto D
}
ai=0
E:if ai==0{goto F
}
r= *_i32(a,uint32(b)+32)
aj=d-4
ak=int32(*_u16(a,uint32(aj)))
if ak&64512!=55296{K=r
goto j
}
s=i+ak<<10-56613888
be= *_i32(a,uint32(r)+16)
if be<=s{goto G
}
C= *_i32(a,uint32(r))
bg=int32(*_u8(a,uint32(r)+22))
if bg!=0{goto H
}
al=2040
I:bh=int32(*_u16(a,uint32(C+s>>14<<1+al)))
am=int32(*_i16(a,uint32(C+int32(uint32(s)>>8)&62+bh<<1)))
an=am&65535
I=int32(uint32(s)>>4)
ao=I&31
if 0<=am{goto J
}
J=1
aq=2
ar=C+an&32767<<(uint(J)%32)+I&24<<(uint(J)%32)+int32(uint32(ao)>>(uint(aq)%32))&6
bj=int32(*_u16(a,uint32(ar)))
as=I&7<<(uint(J)%32)
bk=int32(*_u16(a,uint32(ar+as)+2))
at=bj<<(uint(as+aq)%32)&196608|bk
K:bl= *_i32(a,uint32(b)+32)
au=bl
av=at+s&15
L:L=au
j=aj
N=s
O=av
k:bn= *_i32(a,uint32(L)+4)
aw=1
e=int32(*_u16(a,uint32(bn+O<<(uint(aw)%32))))
if e&aw==0{goto f
}
if u==0{t=d
goto c
}
if e==1{t=d
goto c
}
bo=int32(*_u16(a,uint32(b)+22))
if uint32(e)<uint32(bo){goto l
}
bp=int32(*_u16(a,uint32(b)+26))
if uint32(bp)<=uint32(e){goto l
}
if 3<=uint32(e&6){goto f
}
t=d
c:D=t
m:bw= *_i32(a,uint32(l5)+16)
ax=bw-D
P=ax>>1
k=Fn35508(m,v+16,D,P)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
ay= *_i32(a,uint32(l5)+16)
Q= *_i32(a,uint32(l5)+8)
if ax<ay-Q{goto M
}
*_i32(a,uint32(l5)+16)=Q
aA= *_i32(a,uint32(l5)+4)
bz= *_i32(a,uint32(aA)+12)
bA=int32(*_u16(a,uint32(aA)+4))
if bA&2!=0{goto N
}
aB=bz
O: *_i32(a,uint32(l5)+20)=aB
aC=Q
P: *_i32(a,uint32(l5)+12)=aC
bB=0
*_u8(a,uint32(l5)+24)=uint8(bB)
bC=Fn35527(m,l4,k)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn35502(m,k,l1,0,(q-l1)>>1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(v)+12)=l1
aD=int32(*_u16(a,uint32(k)+4))
R=base.I32_extend16_s(aD)
if aD&17!=0{E=0
goto n
}
if R&2!=0{E=k+6
goto n
}
bG= *_i32(a,uint32(k)+16)
E=bG
n:bH= *_i32(a,uint32(k)+8)
if R<0{goto Q
}
aE=R>>5
R:aF=1
bI=Fn34569(m,b,E,E+aE<<(uint(aF)%32),u,aF,l5,l6)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(l6))
bL=Fn35521(m,k)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if 0<bK{goto o
}
l=q
p:if l3!=0{goto S
}
if l2!=0{goto T
}
aG=0
aH=int32(*_u16(a,uint32(l)))
if aH==aG{aL=l
goto U
}
aI=l
aJ=aH
V:if aJ==0{goto W
}
S=aI+2
aK=int32(*_u16(a,uint32(S)))
if aK!=aG{aI=S
aJ=aK
goto V
}
aL=S
U:aM=aL
X:aN=aM
Y:bP=Fn34550(m,l5,l,aN,l6)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
o:m.G0=v+80
return
q:l=l1
goto p
r:T= *_i32(a,uint32(b)+32)
aR= *_i32(a,uint32(T))
aS=int32(*_u16(a,uint32(aR+int32(uint32(g)>>5)&2046)))
y=aS+g&63
c=w
z=g
A=T
goto d
h:a2= *_i32(a,uint32(H)+12)
y=a2-1
c=w
z=g
A=H
goto d
s:aT= *_i32(a,uint32(b)+32)
H=aT
goto h
t:aV= *_i32(a,uint32(n)+12)
y=aV-2
c=W
z=h
A=n
goto d
u:X=128
goto v
w:ab=1
aY=int32(*_u16(a,uint32(x+aa<<(uint(ab)%32)+Z<<(uint(ab)%32))))
af=aY
goto x
y:a7=int32(*_u16(a,uint32(b)+26))
if uint32(o)<uint32(a7){p=f
goto b
}
goto z
A:if u==0{q=c
goto e
}
if o==1{q=c
goto e
}
a8= *_i32(a,uint32(b)+36)
a9=int32(*_u16(a,uint32(a8+o&65534)))
if uint32(a9)<512{q=c
goto e
}
if l2!=c{f=c
goto g
}
p=c
goto b
B:l=l1
goto p
C:ah= *_i32(a,uint32(b)+32)
bb= *_i32(a,uint32(ah))
bc=int32(*_u16(a,uint32(bb+int32(uint32(i)>>5)&2046)))
L=ah
j=B
N=i
O=bc+i&63
goto k
j:bm= *_i32(a,uint32(K)+12)
L=K
j=B
N=i
O=bm-1
goto k
D:ai=base.B2i32(B!=ag)
goto E
F:bd= *_i32(a,uint32(b)+32)
K=bd
goto j
G:bf= *_i32(a,uint32(r)+12)
au=r
av=bf-2
goto L
H:al=128
goto I
J:ap=1
bi=int32(*_u16(a,uint32(C+ao<<(uint(ap)%32)+an<<(uint(ap)%32))))
at=bi
goto K
f:bs=int32(*_u16(a,uint32(b)+6))
if uint32(N)<uint32(bs){D=j
goto m
}
bt=int32(*_u16(a,uint32(b)+18))
if uint32(e)<uint32(bt){D=j
goto m
}
bu=int32(*_u16(a,uint32(b)+22))
if uint32(e)<uint32(bu){d=j
goto i
}
bv=int32(*_u16(a,uint32(b)+26))
if uint32(bv)<=uint32(e){d=j
goto i
}
t=j
goto c
l:bq= *_i32(a,uint32(b)+36)
br=int32(*_u16(a,uint32(bq+e&65534)))
if uint32(br)<512{t=d
goto c
}
goto f
a:return
M:az=ay-P<<1
*_i32(a,uint32(l5)+16)=az
by= *_i32(a,uint32(l5)+20)
*_i32(a,uint32(l5)+20)=by+P
aC=az
goto P
N:aB=29
goto O
Q:aE=bH
goto R
S:bN=Fn34569(m,b,l,l2,u,1,l5,l6)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto o
T:aN=l2
goto Y
W:aM=0
goto X
}
func Fn34834(m*base.Module,l0 int32)int32{a:=m.M
var u,b,v,w,x,y,z,A,B,C,D,h,E,F,G,H int32
var I,J,K,i,L,N,O,P,Q,R,S,d,T,U,V,W int32
var j,X,Y,Z,aa,e,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var k,al,am,an,ao,ap,aq,ar,l,as,at,au,av,aw,ax,ay int32
var az,n,aA,o,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,f,p int32
var aL,aM,q,aN,aO,aP,aQ,aR,aS,aT,r,aU,aV,s,t,c int32
var g,aW,aX,aY,aZ,a0 int64
_,_,_,_,_,_,_,_,_=z,B,J,R,ac,aq,ax,aE,aL
u=m.G0
b=u-128
m.G0=b
*_i32(a,uint32(b)+48)=0
v= *(*int32)(unsafe.Add(a,_consts[130]))
if v==2{goto d
}
w=Fn35370(m,28250672)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto d
}
Fn34999(m,0,22606)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=28250520
g=0
*(*int64)(unsafe.Add(a,_consts[131]))=g
A=0
*(*uint8)(unsafe.Add(a,_consts[132]))=uint8(A)
*(*int64)(unsafe.Add(a,_consts[133]))=4294967321
*(*int64)(unsafe.Add(a,_consts[134]))=g
*(*int64)(unsafe.Add(a,_consts[135]))=g
*(*int64)(unsafe.Add(a,_consts[136]))=4785074604081152
*(*int32)(unsafe.Add(a,_consts[137]))=28250572
*(*int32)(unsafe.Add(a,_consts[138]))=26253776
*(*int32)(unsafe.Add(a,_consts[139]))=26253720
B=Fn35455(m,28250520)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=1
*(*uint8)(unsafe.Add(a,_consts[140]))=uint8(D)
h=Fn34278(m,152)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h!=0{goto f
}
*(*int32)(unsafe.Add(a,_consts[141]))=0
g:i=Fn34278(m,152)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if i!=0{goto h
}
*(*int32)(unsafe.Add(a,_consts[142]))=0
i:d=Fn35658(m,0,8476035,b+48)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+48)
if U<=0{goto j
}
k:if d!=0{goto l
}
m:aR= *_i32(a,uint32(b)+48)
*(*int32)(unsafe.Add(a,_consts[143]))=aR
Fn35371(m,28250672)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(b)+48)
if aT<=0{goto e
}
c=28250520
c:m.G0=b+128
return c
e:s= *_i32(a,uint32(l0<<2)+uint32(_consts[144]))
if s!=0{goto n
}
t=28250520
o:c=t
goto c
d:r=28250520
aU= *(*int32)(unsafe.Add(a,_consts[143]))
if 0<aU{c=r
goto c
}
aV= *_i32(a,uint32(b)+48)
if 0<aV{c=r
goto c
}
goto e
a:return 0
f: *_i32(a,uint32(b)+124)=54
*_i32(a,uint32(b)+120)=25988640
F=2
*_u16(a,uint32(b)+60)=uint16(F)
*_i32(a,uint32(b)+56)=26254004
aW= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+40)=aW
Fn35561(m,b+56,b+40)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn35481(m,h,b+56,b+48)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[141]))=H
J=Fn35521(m,b+56)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto g
h: *_i32(a,uint32(b)+124)=18
*_i32(a,uint32(b)+120)=25988750
N=2
*_u16(a,uint32(b)+60)=uint16(N)
*_i32(a,uint32(b)+56)=26254004
aX= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+32)=aX
Fn35561(m,b+56,b+32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn35481(m,i,b+56,b+48)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[142]))=P
R=Fn35521(m,b+56)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto i
j: *_i32(a,uint32(b)+52)=25988936
Fn35664(m,d,8902203,b+52,b+48)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+48)
if 0<W{goto b
}
j=Fn34278(m,152)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if j==0{goto p
}
*_i32(a,uint32(b)+124)=47
*_i32(a,uint32(b)+120)=25988788
Z=2
*_u16(a,uint32(b)+60)=uint16(Z)
*_i32(a,uint32(b)+56)=26254004
aY= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+24)=aY
Fn35561(m,b+56,b+24)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e=Fn35481(m,j,b+56,b+48)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn35521(m,b+56)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b)+48)
if ae<=0{goto q
}
aN=Fn35414(m,e)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn33742(m,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
b:goto k
p:Y= *_i32(a,uint32(b)+48)
if 0<Y{goto b
}
*_i32(a,uint32(b)+48)=7
goto b
q:af= *(*int32)(unsafe.Add(a,_consts[145]))
Fn35434(m,e,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[146]))=e
ah=Fn34836(m,3,4)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[147]))=ah
aj=Fn34836(m,5,6)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[148]))=aj
k=Fn34278(m,152)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if k!=0{goto r
}
*(*int32)(unsafe.Add(a,_consts[149]))=0
s:l=Fn34278(m,152)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if l!=0{goto t
}
*(*int32)(unsafe.Add(a,_consts[150]))=0
u:az= *_i32(a,uint32(b)+48)
if 0<az{goto b
}
n=Fn34278(m,152)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if n==0{goto v
}
o=Fn32518(m,b+56,25988908)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn35481(m,n,o,b+48)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[151]))=aC
aE=Fn35521(m,o)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
w:aG= *_i32(a,uint32(b)+48)
if 0<aG{goto b
}
aH=Fn34837(m,9)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[152]))=aH
aJ=Fn34837(m,10)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[153]))=aJ
f= -100
x:p= *_i32(a,uint32(f)+uint32(_consts[154]))
if p!=0{goto y
}
z:q=f+4
if q!=0{f=q
goto x
}
goto b
r: *_i32(a,uint32(b)+124)=3
*_i32(a,uint32(b)+120)=25988884
am=2
*_u16(a,uint32(b)+60)=uint16(am)
*_i32(a,uint32(b)+56)=26254004
aZ= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+16)=aZ
Fn35561(m,b+56,b+16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn35481(m,k,b+56,b+48)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[149]))=ao
aq=Fn35521(m,b+56)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto s
t: *_i32(a,uint32(b)+124)=7
*_i32(a,uint32(b)+120)=25988892
at=2
*_u16(a,uint32(b)+60)=uint16(at)
*_i32(a,uint32(b)+56)=26254004
a0= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+8)=a0
Fn35561(m,b+56,b+8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn35481(m,l,b+56,b+48)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[150]))=av
ax=Fn35521(m,b+56)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto u
v: *(*int32)(unsafe.Add(a,_consts[151]))=0
goto w
y:aL=Fn35455(m,p)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto z
l:Fn35641(m,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto m
n:t=s
goto o
}
func Fn35123(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,aq,ar,as,v,e,at,Q,j,R,S,T,U,H,b int32
var c,d,w,h,l,n,f,V,au,W,av,aw,ax,I,X,g int32
var x,k,B,C,ay,i,az,Y,aA,J,Z,y,aa,ab,ac,aB int32
var aC,K,aD,ad,aE,aF,ae,af,ag,L,N,ah,ai,z,D,o int32
var aG,aH,aj,aI,A,E,ak,aJ,al,aK,am,aL,O,P,an,ao int32
var ap,p,q,r,s,t,u int32
_=ay
F=0
G= *_i32(a,uint32(l0)+12)
aq= *_i32(a,uint32(l0)+24)
ar= *_i32(a,uint32(l0)+8)
as=m.G0
v=as-16
e= *_i32(a,uint32(l0)+4)
at= *_i32(a,uint32(e)+24)
Q= *_i32(a,uint32(e)+56)
j= *_i32(a,uint32(l0)+20)
R= *_i32(a,uint32(l0)+16)
if uint32(R)<uint32(j){goto i
}
S=F
j:if S!=0{goto k
}
T=F
U=0
l:H=U
b=R
c=aq
d=T
w=Q
h=ar
l=F
d:if H==0{goto m
}
if uint32(G)<=uint32(h){goto e
}
if w&1024!=0{goto f
}
X=int32(*_u16(a,uint32(h)))
if X&64512!=56320{goto f
}
g=w<<10+X-56613888
x=h+2
k=l+1
g:B=3
C=j-b
ay=base.B2i32(B<C)
if B<C{goto n
}
i=v+12
o:if 65535<g{goto p
}
J=2
Z=int32(uint32(g)>>12)| -32
y=v+14
q: *_u8(a,uint32(i))=uint8(Z)
aa=J+i
ab=63
ac=128
aB=g&ab|ac
*_u8(a,uint32(aa))=uint8(aB)
aC=int32(uint32(g)>>6)&ab|ac
*_u8(a,uint32(aa-1))=uint8(aC)
if b!=i{goto r
}
*_i32(a,uint32(c)+8)=d
*_i32(a,uint32(c)+4)=d
*_i32(a,uint32(c))=d
ai=J+1
if 65536<=g{goto s
}
t:p=b+ai
q=c+ai<<2
r=k
s=g
t=x
u=k
a:H=0
b=p
c=q
d=r
w=s
h=t
l=u
goto d
i:S=Q
goto j
k: *_i32(a,uint32(e)+56)=0
T= -1
U=1
goto l
p:if B<C{goto u
}
Y=v+12
v:aA=int32(uint32(g)>>12)&63|128
*_u8(a,uint32(Y)+1)=uint8(aA)
J=B
Z=int32(uint32(g)>>18)| -16
y=v+15
goto q
b:if uint32(G)<=uint32(h){goto c
}
if uint32(b)<uint32(j){goto c
}
az= *_i32(a,uint32(l1))
if 0<az{goto c
}
*_i32(a,uint32(l1))=15
c: *_i32(a,uint32(l0)+24)=c
*_i32(a,uint32(l0)+8)=h
*_i32(a,uint32(l0)+16)=b
return
e: *_i32(a,uint32(e)+56)=w
goto b
f: *_i32(a,uint32(l1))=12
goto e
m:if uint32(G)<=uint32(h){goto b
}
if uint32(j)<=uint32(b){goto b
}
n=h+2
f=int32(*_u16(a,uint32(h)))
if uint32(f)<=127{goto w
}
if uint32(f)<=2047{goto x
}
I=d+1
if at==26239276{g=f
x=n
k=I
goto g
}
if f&63488!=55296{g=f
x=n
k=I
goto g
}
H=1
w=f
h=n
l=I
goto d
w: *_i32(a,uint32(c))=d
*_u8(a,uint32(b))=uint8(f)
V=1
p=b+V
q=c+4
r=d+V
s=f
t=n
u=l
goto a
x: *_i32(a,uint32(c))=d
au=int32(uint32(f)>>6)|192
*_u8(a,uint32(b))=uint8(au)
W=b+1
if!(uint32(W)<uint32(j)){aw=f&63|128
*_u8(a,uint32(e)+76)=uint8(aw)
ax=1
*_u8(a,uint32(e)+63)=uint8(ax)
*_i32(a,uint32(l1))=15
p=W
q=c+4
r=d
s=f
t=n
u=l
goto a
}
*_i32(a,uint32(c)+4)=d
av=f&63|128
*_u8(a,uint32(b)+1)=uint8(av)
p=b+2
q=c+8
r=d+1
s=f
t=n
u=l
goto a
n:i=b
goto o
u:Y=b
goto v
h:p=ao
q=ap
r=k
s=g
t=x
u=k
goto a
y:z=L
D=N
o=ah
z:if uint32(z)<uint32(j){goto A
}
aH=int32(*_u8(a,uint32(o)))
aj=int32(*_i8(a,uint32(e)+63))
aI=aj+1
*_u8(a,uint32(e)+63)=uint8(aI)
*_u8(a,uint32(aj+K))=uint8(aH)
*_i32(a,uint32(l1))=15
A=z
E=D
B:if uint32(j)<=uint32(A){goto C
}
*_i32(a,uint32(E))=d
am=1
aL=int32(*_u8(a,uint32(o+am)))
*_u8(a,uint32(A))=uint8(aL)
O=A+am
P=E+4
D:an=o+2
if uint32(an)<=uint32(y){z=O
D=P
o=an
goto z
}
ao=O
ap=P
goto h
r:if uint32(y)<uint32(i){goto E
}
K=e+76
if(i+y)&1!=0{goto F
}
if uint32(j)<=uint32(b){goto G
}
*_i32(a,uint32(c))=d
aF=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(b))=uint8(aF)
ae=c+4
af=b+1
H:if 3<C{goto I
}
ag=v+12
J:L=af
N=ae
ah=ag+1
K:if i!=y{goto y
}
ao=L
ap=N
goto h
E:p=b
q=c
r=k
s=g
t=x
u=k
goto a
F:L=b
N=c
ah=i
goto K
G:aD=int32(*_u8(a,uint32(i)))
ad=int32(*_i8(a,uint32(e)+63))
aE=ad+1
*_u8(a,uint32(e)+63)=uint8(aE)
*_u8(a,uint32(ad+K))=uint8(aD)
*_i32(a,uint32(l1))=15
ae=c
af=b
goto H
I:ag=b
goto J
s: *_i32(a,uint32(c)+12)=d
goto t
A: *_i32(a,uint32(D))=d
aG=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(z))=uint8(aG)
A=z+1
E=D+4
goto B
C:ak=1
aJ=int32(*_u8(a,uint32(o+ak)))
al=int32(*_i8(a,uint32(e)+63))
aK=al+ak
*_u8(a,uint32(e)+63)=uint8(aK)
*_u8(a,uint32(al+K))=uint8(aJ)
*_i32(a,uint32(l1))=15
O=A
P=E
goto D
}
func Fn35518(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var C,at,au,av,c,D,t,f,u,b,aw,E,F,r,ax,v int32
var ay,az,i,aA,j,aB,aC,G,w,x,H,aD,I,aE,l,d int32
var k,y,z,s,J,K,g,L,N,O,n,P,aF,Q,R,S int32
var aG,aH,aI,T,U,o,aJ,V,aK,aL,W,aM,aN,X,Y,Z int32
var aO,aP,aQ,aR,aa,aS,aT,ab,aU,aV,h,aW,ac,p,ad,ae int32
var af,ag,aX,aY,aZ,a0,q,ah,ai,aj,ak,al,am,an,ao,A int32
var ap,aq,ar,as,a1,B,a2,e int32
_,_=aK,aU
C=0
at=m.G0
au=m.G4
if at-au<65536{goto n
}
av=m.G0
c=av-80
m.G0=c
D=int32(*_u16(a,uint32(l0)+4))
if D&17!=0{e=l0
goto a
}
t= *_i32(a,uint32(l0)+8)
f=base.I32_extend16_s(D)
u=f>>5
if f<0{goto o
}
b=u
p:if l5!=0{goto q
}
if f&8==0{goto r
}
if l1==0{goto s
}
if 0<=l1{goto t
}
if b<=l2{B=C
goto f
}
j=C
e:if j==b{goto u
}
if l3==0{goto v
}
w=l3+l4<<1
if 0<=l5{l=w
d=l5
k=f
y=t
z=u
goto g
}
x=0
w:H=x+2
aD=int32(*_u16(a,uint32(w+x)))
if aD!=0{x=H
goto w
}
I=int32(*_i16(a,uint32(l0)+4))
aE= *_i32(a,uint32(l0)+8)
l=w
d=(H-2)>>1
k=I
y=aE
z=I>>5
g:if k<0{goto x
}
s=z
y:if j<s{goto z
}
J=s
A:K=0
if K<=j{goto B
}
g=K
C:L=s-g
if l2<L{goto D
}
N=L
E:O=0
if O<=l2{goto F
}
n=O
G:P=b-n
if P^2147483647<d{goto H
}
T=l0+6
U= *_i32(a,uint32(l0)+16)
if k&2!=0{goto I
}
o=U
J:if k&25!=0{goto c
}
if k&4!=0{goto K
}
V=1
L:if V==0{goto c
}
if uint32(l+d<<1)<=uint32(o){goto c
}
if uint32(o+b<<1)<=uint32(l){goto c
}
aK=Fn35508(m,c+16,l,d)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
W=int32(*_u16(a,uint32(c)+20))
if W&1!=0{goto M
}
aR= *_i32(a,uint32(c)+32)
if W&2!=0{goto N
}
aa=aR
O:aS=Fn35518(m,l0,g,n,aa,0,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
ab=aS
P:aU=Fn35521(m,c+16)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
e=ab
a:m.G0=c+80
return e
n:base.Wasm_trap_unreachable()
for{}
o:b=t
goto p
f:a2=f&14|B<<5
*_u16(a,uint32(l0)+4)=uint16(a2)
*_i32(a,uint32(l0)+12)=B
e=l0
goto a
q:j=l1
goto e
r:j=l1
goto e
s:aw= *_i32(a,uint32(l0)+12)
if l2<b{goto Q
}
E=b
R:F=0
if F<=l2{goto S
}
r=F
T: *_i32(a,uint32(l0)+12)=aw-r
ax= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=ax+r<<1
v=b-r
if v<=1023{goto U
}
*_i32(a,uint32(l0)+8)=v
az=f|65504
*_u16(a,uint32(l0)+4)=uint16(az)
e=l0
goto a
Q:E=l2
goto R
S:r=E
goto T
U:ay=f&14|v<<5
*_u16(a,uint32(l0)+4)=uint16(ay)
e=l0
goto a
t:if l1<b{goto V
}
i=b
W:if l2<b-i{j=i
goto e
}
if i<=1023{B=i
goto f
}
*_i32(a,uint32(l0)+8)=i
aA=f|65504
*_u16(a,uint32(l0)+4)=uint16(aA)
*_i32(a,uint32(l0)+12)=i
e=l0
goto a
V:i=l1
goto W
u:aB=Fn35502(m,l0,l3,l4,l5)
a=m.M
aC=m.ExcPending
if aC==0{e=aB
goto a
}
b:return 0
v:G=0
l=G
d=G
k=f
y=t
z=u
goto g
x:s=y
goto y
z:J=j
goto A
B:g=J
goto C
D:N=l2
goto E
F:n=N
goto G
H:if k&4==0{goto h
}
aF= *_i32(a,uint32(l0)+16)
Q=aF-4
R= *_i32(a,uint32(Q))
S=1
*_i32(a,uint32(Q))=R-S
if R!=S{goto h
}
aG= *_i32(a,uint32(l0)+16)
Fn34280(m,aG-4)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
h:aI=1
*_u16(a,uint32(l0)+4)=uint16(aI)
*_i64(a,uint32(l0)+12)=0
e=l0
goto a
I:o=T
goto J
c:h=P+d
aW=int32(*_u8(a,uint32(l0)+4))
if aW&2==0{p=o
goto i
}
if h<30{p=o
goto i
}
if b<=0{goto j
}
ac=b<<1
if ac==0{goto j
}
base.MemoryCopy(m,c+16,o,ac)
j:p=c+16
i: *_i32(a,uint32(c)+12)=0
ad=2147483637
ae=h>>2+128
if ad-h<ae{goto X
}
af=ae+h
Y:ag=0
aX=Fn35509(m,l0,h,af,ag,c+12,ag)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if aX==0{e=l0
goto a
}
aZ= *_i32(a,uint32(l0)+16)
a0=int32(*_u8(a,uint32(l0)+4))
if a0&2!=0{goto Z
}
q=aZ
aa:if p!=q{goto ab
}
if d==n{goto d
}
ak=g+n
al=b-ak
if al<=0{goto d
}
am=ak
an=al
ac:ao=an<<1
if ao==0{goto d
}
A=1
base.MemoryCopy(m,q+g<<(uint(A)%32)+d<<(uint(A)%32),p+am<<(uint(A)%32),ao)
d:if d<=0{goto k
}
ap=d<<1
if ap==0{goto k
}
base.MemoryCopy(m,q+g<<1,l,ap)
k:aq=int32(*_u16(a,uint32(l0)+4))
if h<=1023{goto ad
}
*_i32(a,uint32(l0)+8)=h
ar=aq| -32
ae: *_u16(a,uint32(l0)+4)=uint16(ar)
as= *_i32(a,uint32(c)+12)
if as==0{e=l0
goto a
}
Fn34280(m,as)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
e=l0
goto a
K:aJ= *_i32(a,uint32(U-4))
V=base.B2i32(aJ==1)
goto L
M:aM=int32(*_u8(a,uint32(l0)+4))
if aM&4==0{goto l
}
aN= *_i32(a,uint32(l0)+16)
X=aN-4
Y= *_i32(a,uint32(X))
Z=1
*_i32(a,uint32(X))=Y-Z
if Y!=Z{goto l
}
aO= *_i32(a,uint32(l0)+16)
Fn34280(m,aO-4)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
l:aQ=1
*_u16(a,uint32(l0)+4)=uint16(aQ)
*_i64(a,uint32(l0)+12)=0
ab=l0
goto P
N:aa=c+22
goto O
X:af=ad
goto Y
Z:q=T
goto aa
ab:if g<=0{goto m
}
ah=g<<1
if ah==0{goto m
}
base.MemoryCopy(m,q,p,ah)
m:ai=g+n
aj=b-ai
if 0<aj{am=ai
an=aj
goto ac
}
goto d
ad:ar=aq&31|h<<5
goto ae
}
func Fn37575(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,f,aD,O,P,Q,R,aE,S,aF,e,aG,g,T,c,aH int32
var U,i,j,V,aI,w,aJ,W,X,Y,Z,b,h,k,aa,aK int32
var x,aL,ab,ac,y,l,ad,aM,z,aN,ae,af,ag,A,n,ah int32
var aO,B,aP,ai,aj,C,o,ak,aQ,D,aR,al,am,E,p,an int32
var aS,F,aT,ao,ap,G,q,aq,aU,H,aV,ar,as,I,r,at int32
var aW,J,aX,au,av,K,s,aw,aY,L,aZ,ax,ay,d,t,u int32
var az,a0,N,a1,aA,aB,aC int32
v=0
f= *_i32(a,uint32(l0)+uint32(_consts[155]))
*_i32(a,uint32(l0+l1<<2)+uint32(_consts[156]))=f
aD=int32(*_u16(a,uint32(l0)))
O=4
P=int32(uint32(aD)>>(uint(O)%32))
Q=127
R=int32(*_u8(a,uint32(P^Q)+uint32(_consts[157])))
aE=int32(*_u16(a,uint32(l0)+2))
S=int32(uint32(aE)>>(uint(O)%32))
aF=int32(*_u8(a,uint32(S^Q)+uint32(_consts[157])))
e=l0+l1*1088+1028
if f==v{d=v
}else{aG=int32(*_u8(a,uint32(S)+uint32(_consts[157])))
g=aG+R
T=8
if uint32(T)<=uint32(f){c=T
}else{c=f
}
aH=int32(*_u8(a,uint32(P)+uint32(_consts[157])))
U=4
i=v
for{j=i|8
V=0
for{aI=int32(*_u16(a,uint32(l0+l1<<(uint(U)%32)+U+j&-2)))
w=1
aJ=int32(*_u8(a,uint32(int32(uint32(aI^(0-j&w)&2032)>>4))+uint32(_consts[157])))
W=V+aJ
X=int32(uint32(j)>>(uint(w)%32))
if X!=w{j=X
V=W
continue
}
break
break
}
*_i32(a,uint32(e+i<<2))=W+aH
Y=i+1
if Y!=c{i=Y
continue
}
break
break
}
if uint32(f)<9{d=c
}else{Z=16
if uint32(Z)<=uint32(f){b=Z
}else{b=f
}
h=l0+l1<<4+260
k=c
aa=0
for{aK=int32(*_u16(a,uint32(h+k&-2)))
x=1
aL=int32(*_u8(a,uint32(int32(uint32(aK^(0-k&x)&2032)>>4))+uint32(_consts[157])))
ab=aa+aL
ac=int32(uint32(k)>>(uint(x)%32))
if ac!=x{k=ac
aa=ab
continue
}
break
break
}
*_i32(a,uint32(e+c<<2))=ab+g
y=c+1
if y==b{d=b
}else{l=y
ad=0
for{aM=int32(*_u16(a,uint32(h+l&-2)))
z=1
aN=int32(*_u8(a,uint32(int32(uint32(aM^(0-l&z)&2032)>>4))+uint32(_consts[157])))
ae=ad+aN
af=int32(uint32(l)>>(uint(z)%32))
if af!=z{l=af
ad=ae
continue
}
break
break
}
ag=2
*_i32(a,uint32(e+y<<(uint(ag)%32)))=ae+g
A=c+ag
if A==b{d=b
}else{n=A
ah=0
for{aO=int32(*_u16(a,uint32(h+n&-2)))
B=1
aP=int32(*_u8(a,uint32(int32(uint32(aO^(0-n&B)&2032)>>4))+uint32(_consts[157])))
ai=ah+aP
aj=int32(uint32(n)>>(uint(B)%32))
if aj!=B{n=aj
ah=ai
continue
}
break
break
}
*_i32(a,uint32(e+A<<2))=ai+g
C=c+3
if C==b{d=b
}else{o=C
ak=0
for{aQ=int32(*_u16(a,uint32(h+o&-2)))
D=1
aR=int32(*_u8(a,uint32(int32(uint32(aQ^(0-o&D)&2032)>>4))+uint32(_consts[157])))
al=ak+aR
am=int32(uint32(o)>>(uint(D)%32))
if am!=D{o=am
ak=al
continue
}
break
break
}
*_i32(a,uint32(e+C<<2))=al+g
E=c+4
if E==b{d=b
}else{p=E
an=0
for{aS=int32(*_u16(a,uint32(h+p&-2)))
F=1
aT=int32(*_u8(a,uint32(int32(uint32(aS^(0-p&F)&2032)>>4))+uint32(_consts[157])))
ao=an+aT
ap=int32(uint32(p)>>(uint(F)%32))
if ap!=F{p=ap
an=ao
continue
}
break
break
}
*_i32(a,uint32(e+E<<2))=ao+g
G=c+5
if G==b{d=b
}else{q=G
aq=0
for{aU=int32(*_u16(a,uint32(h+q&-2)))
H=1
aV=int32(*_u8(a,uint32(int32(uint32(aU^(0-q&H)&2032)>>4))+uint32(_consts[157])))
ar=aq+aV
as=int32(uint32(q)>>(uint(H)%32))
if as!=H{q=as
aq=ar
continue
}
break
break
}
*_i32(a,uint32(e+G<<2))=ar+g
I=c+6
if I==b{d=b
}else{r=I
at=0
for{aW=int32(*_u16(a,uint32(h+r&-2)))
J=1
aX=int32(*_u8(a,uint32(int32(uint32(aW^(0-r&J)&2032)>>4))+uint32(_consts[157])))
au=at+aX
av=int32(uint32(r)>>(uint(J)%32))
if av!=J{r=av
at=au
continue
}
break
break
}
*_i32(a,uint32(e+I<<2))=au+g
K=c+7
if K==b{d=b
}else{s=K
aw=0
for{aY=int32(*_u16(a,uint32(h+s&-2)))
L=1
aZ=int32(*_u8(a,uint32(int32(uint32(aY^(0-s&L)&2032)>>4))+uint32(_consts[157])))
ax=aw+aZ
ay=int32(uint32(s)>>(uint(L)%32))
if ay!=L{s=ay
aw=ax
continue
}
break
break
}
*_i32(a,uint32(e+K<<2))=ax+g
d=b
}
}
}
}
}
}
}
}
}
if uint32(d)<uint32(f){t=d
for{u=t+240
az=0
for{a0=int32(*_u16(a,uint32(l0+516+u&-2)))
N=1
a1=int32(*_u8(a,uint32(int32(uint32(a0^(0-u&N)&2032)>>4))+uint32(_consts[157])))
aA=az+a1
aB=int32(uint32(u)>>(uint(N)%32))
if aB!=N{u=aB
az=aA
continue
}
break
break
}
*_i32(a,uint32(e+t<<2))=aA+(R+aF)
aC=t+1
if aC!=f{t=aC
continue
}
break
break
}
}else{}
return
}
func Fn37722(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int64{a:=m.M
var f,G,n,H,I,ap,aq,J,o,ar,as,at,e,au,K,L int64
var N,av,O,P,p,Q,R,aw,c int64
var ax,d,S,ay,g,T,az,aA,U,q,V,aB,aC,j,r,aD int32
var aE,W,X,Y,aF,aG,Z,aH,h,aa,aI,aJ,ab,aK,aL,aM int32
var s,aN,aO,aP,aQ,t,aR,i,ac,aS,aT,ad,b,aU,aV,aW int32
var aX,ae,u,k,af,aY,v,aZ,w,a0,x,a1,y,a2,z,a3 int32
var A,a4,B,a5,a6,ag,a7,a8,a9,C,D,ba,bb,bc,l,E int32
var bd,ah,ai,be,aj,F,ak,al,bf,bg,am,an,bh,ao,bi,bj int32
var bk,bl int32
f=0
ax=m.G0
d=ax-80
m.G0=d
switch l4{case 0:goto h
case 1:goto i
case 2:c=f
goto a
case 3:goto j
case 4:goto k
case 5:goto l
default:case 14:goto m
}
aw=Fn37489(m,l0,l2,l3,l4)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
c=aw
a:m.G0=d+80
return c
l:if l1==0{c=f
goto a
}
am= *_i32(a,uint32(l1))
an=Fn37997(m,am)
a=m.M
if an!=0{goto n
}
o:bh= *_i32(a,uint32(l1))
Fn38023(m,bh)
a=m.M
ao=l1+28
bi= *_i32(a,uint32(ao)+8)
Fn38023(m,bi)
a=m.M
*_i32(a,uint32(ao)+8)=0
bj= *_i32(a,uint32(l1)+24)
Fn37720(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
Fn38023(m,l1)
a=m.M
c=f
goto a
k:al=l1+28
if 8<=uint64(l3){goto p
}
R= -1
q:c=R
goto a
m: *_i32(a,uint32(d+24))= -1
ai=16
*_i64(a,uint32(d+ai))=85899345925
*_i64(a,uint32(d)+8)=17179869187
*_i64(a,uint32(d))=8589934593
be=m.G0
aj=be-ai
*_i32(a,uint32(aj)+12)=d
F=d
p=int64(1)<<(uint(base.I64_extend_i32_u(int32(0)))%64)
r:ak=F+4
*_i32(a,uint32(aj)+12)=ak
Q=int64(*_i32(a,uint32(F)))
if 0<=Q{F=ak
p=p|int64(1)<<(uint(Q)%64)
goto r
}
c=p
goto a
j:bd=0
*_u16(a,uint32(l2)+54)=uint16(bd)
N= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=N|128
if N&8==0{c=f
goto a
}
av= *_i64(a,uint32(l2)+32)
ah=int32(*_u16(a,uint32(l1)+4))
if ah==258{goto s
}
O= -28
t:if ah==257{goto u
}
P=O
v: *_i64(a,uint32(l2)+32)=av+P
c=f
goto a
i:ap= *_i64(a,uint32(l1)+8)
aq= *_i64(a,uint32(l1)+16)
J=ap-aq
if uint64(l3)<uint64(J){goto w
}
o=J
x:if o==0{goto y
}
e=Fn37497(m,l0,l2,o)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if e<0{goto z
}
au= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l1)+16)=au+e
b= *_i32(a,uint32(l1)+24)
aU= *_i32(a,uint32(b)+4)
aV= *_i32(a,uint32(aU)+4)
aW=Fn18463(m,aV,l2,base.I32_wrap_i64(e))
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
if aW!=1{l=0
goto d
}
if e==0{l=1
goto d
}
ae=b+24
u=b+8
k=l2
K=e
A:af= *_i32(a,uint32(b)+40)
if af==16{goto B
}
C=af
C:D=1
*_i32(a,uint32(b)+40)=C+D
ba=int32(*_u8(a,uint32(k)))
bb=int32(*_u8(a,uint32(C+ae)))
bc=ba^bb
*_u8(a,uint32(k))=uint8(bc)
L=K-1
if L!=0{k=k+D
K=L
goto A
}
l=D
d:if l!=0{c=e
goto a
}
E=l1+28
if E!=0{goto D
}
E:c= -1
goto a
h:S=int32(*_u16(a,uint32(l1)+4))
if S==258{goto F
}
G=18
G:if S==257{goto H
}
n=G
I:H=Fn37497(m,l0,d+48,n)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if H<0{goto J
}
if H!=n{goto K
}
V= *_i32(a,uint32(l1))
aB=Fn37997(m,V)
a=m.M
aC=int32(*_u16(a,uint32(l1)+4))
j=l1+28
r=Fn37718(m,V,base.I64_extend_i32_u(aB),d+48,aC,d+38,j)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(l1)+24)=r
if r!=0{goto L
}
M:c= -1
goto a
F:G=14
goto G
H:n=10
goto I
b:return 0
J:g=l1+28
if l0==0{goto N
}
T=Fn37471(m,l0)
a=m.M
if g==0{goto e
}
az= *_i32(a,uint32(T))
*_i32(a,uint32(g))=az
aA= *_i32(a,uint32(T)+4)
U=aA
O: *_i32(a,uint32(g)+4)=U
e:c= -1
goto a
N:if g==0{goto e
}
*_i32(a,uint32(g))=18
U=0
goto O
K:q=l1+28
if q!=0{goto P
}
Q:c= -1
goto a
P: *_i32(a,uint32(q)+4)=0
*_i32(a,uint32(q))=17
goto Q
R:I=0
*_i64(a,uint32(l1)+16)=I
c=I
goto a
L:aE=int32(*_u16(a,uint32(d)+38))
W=int32(*_u16(a,uint32(l1)+4))
if W==258{goto S
}
X=16
T:if W==257{goto U
}
Y=X
V:aF=int32(*_u16(a,uint32(d+48+Y)))
if aE==aF{goto R
}
Fn37720(m,r)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
Z=0
*_i32(a,uint32(l1)+24)=Z
if j!=0{goto W
}
X:goto M
S:X=12
goto T
U:Y=8
goto V
W: *_i32(a,uint32(j)+4)=Z
*_i32(a,uint32(j))=27
goto X
w:o=l3
goto x
y:ar=Fn37497(m,l0,d+38,10)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if ar<=9{goto Y
}
aK= *_i32(a,uint32(l1)+24)
aL=Fn37719(m,aK,d+48)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
if aL==0{goto Z
}
aN= *_i32(a,uint32(l1)+24)
Fn37720(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
*_i32(a,uint32(l1)+24)=0
aP=int32(*_u16(a,uint32(d+46)))
aQ=int32(*_u16(a,uint32(d)+56))
as= *_i64(a,uint32(d)+38)
at= *_i64(a,uint32(d)+48)
if base.I64_extend_i32_u(aP^aQ)&65535|(as^at)!=0{goto aa
}
c=0
goto a
Y:h=l1+28
if l0==0{goto ab
}
aa=Fn37471(m,l0)
a=m.M
if h==0{goto f
}
aI= *_i32(a,uint32(aa))
*_i32(a,uint32(h))=aI
aJ= *_i32(a,uint32(aa)+4)
ab=aJ
ac: *_i32(a,uint32(h)+4)=ab
f:c= -1
goto a
ab:if h==0{goto f
}
*_i32(a,uint32(h))=18
ab=0
goto ac
Z:s=l1+28
if s!=0{goto ad
}
ae:c= -1
goto a
ad: *_i32(a,uint32(s)+4)=0
*_i32(a,uint32(s))=20
goto ae
aa:t=l1+28
if t!=0{goto af
}
ag:c= -1
goto a
af: *_i32(a,uint32(t)+4)=0
*_i32(a,uint32(t))=7
goto ag
z:i=l1+28
if l0==0{goto ah
}
ac=Fn37471(m,l0)
a=m.M
if i==0{goto g
}
aS= *_i32(a,uint32(ac))
*_i32(a,uint32(i))=aS
aT= *_i32(a,uint32(ac)+4)
ad=aT
ai: *_i32(a,uint32(i)+4)=ad
g:c= -1
goto a
ah:if i==0{goto g
}
*_i32(a,uint32(i))=18
ad=0
goto ai
B:aY=int32(*_u8(a,uint32(u)))
v=aY+1
*_u8(a,uint32(u))=uint8(v)
if v&255==v{goto c
}
aZ=int32(*_u8(a,uint32(b)+9))
w=aZ+1
*_u8(a,uint32(b)+9)=uint8(w)
if w&255==w{goto c
}
a0=int32(*_u8(a,uint32(b)+10))
x=a0+1
*_u8(a,uint32(b)+10)=uint8(x)
if x&255==x{goto c
}
a1=int32(*_u8(a,uint32(b)+11))
y=a1+1
*_u8(a,uint32(b)+11)=uint8(y)
if y&255==y{goto c
}
a2=int32(*_u8(a,uint32(b)+12))
z=a2+1
*_u8(a,uint32(b)+12)=uint8(z)
if z&255==z{goto c
}
a3=int32(*_u8(a,uint32(b)+13))
A=a3+1
*_u8(a,uint32(b)+13)=uint8(A)
if A&255==A{goto c
}
a4=int32(*_u8(a,uint32(b)+14))
B=a4+1
*_u8(a,uint32(b)+14)=uint8(B)
if B&255==B{goto c
}
a5=int32(*_u8(a,uint32(b)+15))
a6=a5+1
*_u8(a,uint32(b)+15)=uint8(a6)
c:ag=0
a7= *_i32(a,uint32(b))
a8=Fn37716(m,a7,u,ae)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
if a8==0{l=ag
goto d
}
C=ag
goto C
D: *_i32(a,uint32(E)+4)=0
*_i32(a,uint32(E))=20
goto E
s:O= -24
goto t
u:P= -20
goto v
p:bf= *_i32(a,uint32(al))
*_i32(a,uint32(l2))=bf
bg= *_i32(a,uint32(al)+4)
*_i32(a,uint32(l2)+4)=bg
R=8
goto q
n:base.MemoryFill(m,am,int32(0),an)
goto o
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
