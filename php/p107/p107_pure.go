//go:build !arm64 && !amd64

package p107
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p106"
"unsafe"
)
func Fn1550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bB,F,bC,i,q,bD,bE,bF,bG,aj,G,bH,aF,aG,W,aH int32
var aI,bI,bJ,ak,H,t,u,v,w,al,c,bK,aJ,aK,bL,P int32
var aL,X,bM,bN,aM,f,bO,bP,bQ,aN,aO,aP,aQ,am,bR,y int32
var an,ao,bS,r,bT,aR,aS,ap,bU,bV,bW,aT,bX,I,aU,bY int32
var bZ,Y,b0,s,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc int32
var Q,aV,aW,cd,aq,ce,cf,cg,ch,aX,ci,cj,ar,aY,aZ,ck int32
var R,as,cl,d,cm,a0,a1,a2,cn,z,co,cp,at,cq,a3,Z int32
var a4,S,cr,cs,ct,aa,cu,cv,a5,cw,cx,a6,cy,cz,cA,au int32
var cB,cC,cD,a7,a8,a9,ab,av,aw,cE,ax,J,cF,ba,bb,x int32
var ac,j,k,g,bc,bd,cG,T,be,ad,bf,cH,ae,cI,bg,bh int32
var cJ,ay,bi,K,az,bj,cK,cL,L,U,bk,cM,bl,cN,b,cO int32
var cP,cQ,cR,cS,cT,e,cU,bm,bn,bo,cV,cW,N,bp,bq,cX int32
var cY,br,cZ,bs,c0,h,c1,bt,af,c2,c3,c4,bu,c5,c6,ag int32
var ah,aA,c7,bv,c8,c9,aB,bw,da,db,aC,A,B,C,dc,dd int32
var de,df,dg,dh,bx,l,n,o,p,ai,by,bz,di,dj,aD,V int32
var dk,dl,bA int32
var aE,D,O,E,dm,dn,do,dp int64
_,_,_,_,_=bP,ci,co,cC,dk
bB=l5
F=0
bC=m.G0
i=bC-32
m.G0=i
if l6!=0{goto r
}
q=F
s:bD=Fn1570(m,q)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn3741(m,i+16,128,20)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF!=0{goto t
}
if l0!=0{goto u
}
v:W=i+16
aH= *_i32(a,uint32(W)+8)
if aH==0{goto w
}
aI=aH-1
*_i32(a,uint32(W)+8)=aI
bI= *_i32(a,uint32(W))
bJ= *_i32(a,uint32(W)+12)
ak=bI+bJ*aI
x:if ak==0{V=F
goto f
}
H=ak
t=F
u=F
v=F
w=F
y:al= *_i32(a,uint32(H)+8)
c= *_i32(a,uint32(H))
bK= *_i32(a,uint32(c)+44)
switch bK-1{case 0:goto z
default:l=t
n=u
o=v
p=w
case 2:goto A
case 7:goto B
case 9:goto C
}
b:ai=i+16
by= *_i32(a,uint32(ai)+8)
if by==0{goto D
}
bz=by-1
*_i32(a,uint32(ai)+8)=bz
di= *_i32(a,uint32(ai))
dj= *_i32(a,uint32(ai)+12)
aD=di+dj*bz
E:if aD!=0{H=aD
t=l
u=n
v=o
w=p
goto y
}
V=l
f:dk=Fn3743(m,i+16,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
bA=V
F:m.G0=i+32
return bA
r:q=l6+8
goto s
a:return 0
t:bA=4
goto F
c:V=4
goto f
u:aj=l0
G:G=Fn3745(m,i+16)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if G==0{goto c
}
*_u8(a,uint32(G)+16)=uint8(bB)
aF=0
*_i32(a,uint32(G)+12)=aF
*_i32(a,uint32(G)+8)=l2
*_i32(a,uint32(G)+4)=aF
*_i32(a,uint32(G))=aj
aG= *_i32(a,uint32(aj)+24)
if aG!=0{aj=aG
goto G
}
goto v
w:ak=0
goto x
i:if ab!=0{goto H
}
I:if t!=0{V=t
goto f
}
bb= *_i32(a,uint32(c)+64)
if bb==0{goto J
}
x=bb
ac=0
j=u
k=v
g=w
K:bc=i+12
bd= *_i32(a,uint32(x)+56)
if bd==0{goto L
}
T=bd
M:if T!=37{goto N
}
be=0
O:if 36<uint32(T){goto P
}
ad=T*40+21376448
Q:bf= *_i32(a,uint32(ad)+20)
if bc!=0{goto R
}
S:if 17<=uint32(bf){goto T
}
ae=ad
U:cI= *_i32(a,uint32(x)+8)
if cI!=0{goto V
}
K=ae
W:az= *_i32(a,uint32(x)+60)
if az==0{goto X
}
cK= *_i32(a,uint32(az)+4)
cL= *_i32(a,uint32(az))
L=cK
U=cL
Y:bk=3
cM= *_i32(a,uint32(i)+12)
if 2147483646<uint32(cM){l=bk
n=j
o=k
p=g
goto b
}
if 2147483646<uint32(L){l=bk
n=j
o=k
p=g
goto b
}
bl=4
cN= *(*int32)(unsafe.Add(a,_consts[0]))
b=m.T0[cN].(func(*base.Module,int32)int32)(m,52)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if b==0{l=bl
n=j
o=k
p=g
goto b
}
O=0
*_i64(a,uint32(b)+16)=O
*_i64(a,uint32(b))=O
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=O
*_i64(a,uint32(b)+32)=O
*_i64(a,uint32(b)+24)=O
*_i64(a,uint32(b)+8)=O
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+4)=2
cP= *_i32(a,uint32(l1)+80)
cQ= *_i32(a,uint32(i)+12)
cR=Fn15102(m,cP,K,cQ)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+8)=cR
if uint32(L)<=7{goto Z
}
bo=Fn15386(m,l1,U,L)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if bo!=0{N=bo
goto g
}
aa:Fn15363(m,b)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
l=bl
n=j
o=k
p=g
goto b
m:ab=aU
av=aJ
aw=f
goto i
B:cA= *_i32(a,uint32(c)+52)
au=Fn15389(m,l1,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if au==0{goto c
}
cC=Fn15399(m,al,au)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
a7=65535
a8= *_i32(a,uint32(c)+48)
if uint32(a7)<=uint32(a8){goto ab
}
a9=a8
ac: *_u16(a,uint32(au)+56)=uint16(a9)
l=t
n=u
o=v
p=w
goto b
ad: *_u16(a,uint32(z)+56)=uint16(at)
l=t
n=u
o=v
p=w
goto b
C:a3=10399392
Z= *_i32(a,uint32(c)+52)
if Z!=37{goto ae
}
a4=0
af:if 36<uint32(Z){goto ag
}
S=Z*40+21376448
ah:if S==0{aa=a3
goto j
}
cr= *_i32(a,uint32(c)+52)
if cr==0{aa=a3
goto j
}
cs= *_i32(a,uint32(S)+20)
if uint32(cs)<17{goto ai
}
ct= *_i32(a,uint32(S))
aa=ct
j:cu= *_i32(a,uint32(c)+56)
cv= *_i32(a,uint32(c)+60)
if cv!=0{goto aj
}
a5=0
ak:cw= *_i32(a,uint32(c)+64)
cx= *_i32(a,uint32(c)+68)
if cx!=0{goto al
}
a6=0
am:cy=Fn15361(m,l1,aa,a5,a6)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy!=0{l=t
n=u
o=v
p=w
goto b
}
goto c
A:R= *_i32(a,uint32(c)+56)
if 2147483646<uint32(R){goto an
}
as= *_i32(a,uint32(c)+52)
if l3==0{goto n
}
if 7<uint32(R){goto n
}
cl= *(*int32)(unsafe.Add(a,_consts[0]))
d=m.T0[cl].(func(*base.Module,int32)int32)(m,60)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if d==0{goto c
}
D=0
*_i64(a,uint32(d)+8)=D
*_i64(a,uint32(d)+40)=D
*_i64(a,uint32(d)+32)=D
*_i64(a,uint32(d))=D
a0=0
*_i32(a,uint32(d)+56)=a0
*_i64(a,uint32(d)+48)=D
*_i64(a,uint32(d)+24)=D
*_i64(a,uint32(d)+16)=D
*_i32(a,uint32(d)+8)=24056016
a1=d+44
*_i32(a,uint32(d)+40)=a1
*_i32(a,uint32(d)+32)=l1
*_i32(a,uint32(d)+4)=3
if as==a0{z=d
goto k
}
if R==0{z=d
goto k
}
base.MemoryCopy(m,a1,as,R)
z=d
k:co=Fn15399(m,al,z)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
at= *_i32(a,uint32(c)+48)
if uint32(at)<65535{goto ad
}
*_i32(a,uint32(z)+52)=at
cq=65535
*_u16(a,uint32(z)+56)=uint16(cq)
l=t
n=u
o=v
p=w
goto b
z:aJ=int32(*_u8(a,uint32(H)+16))
aK= *_i32(a,uint32(c)+56)
if aK!=0{goto ao
}
bL= *_i32(a,uint32(c)+4)
P=bL
ap:if P!=198{goto aq
}
aL=0
ar:if 197<uint32(P){goto as
}
X=P*40+21704512
at:bM= *_i32(a,uint32(X)+20)
if 17<=uint32(bM){goto au
}
aM=X
av:f=Fn15378(m,l1,0,aM,0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if f==0{goto c
}
bP=Fn15399(m,al,f)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aN=65535
aO= *_i32(a,uint32(c)+48)
if uint32(aN)<=uint32(aO){goto aw
}
aP=aO
ax: *_u16(a,uint32(f)+56)=uint16(aP)
aQ= *_i32(a,uint32(H)+12)
am= *_i32(a,uint32(c)+12)
if l4==0{I=aQ
goto h
}
bR= *_i32(a,uint32(H)+4)
if am==bR{I=aQ
goto h
}
switch am-2{case 0:I=bD
goto h
case 1:goto ay
case 2:y=26
an=26960916
ao=8835535
goto o
default:}
y=28
an=26960908
ao=8792167
o:bS= *_i32(a,uint32(an))
r=Fn11462(m,(y+28)&120)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(r)+16)=y
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
aR=r+20
if y!=0{goto az
}
aA:aS=0
*_u8(a,uint32(y+aR))=uint8(aS)
ap=Fn1571(m,q,aS,r)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=int32(*_u8(a,uint32(r)+4))
if bV&64!=0{goto p
}
bW= *_i32(a,uint32(r))
aT=bW-1
*_i32(a,uint32(r))=aT
if aT!=0{goto p
}
Fn11415(m,r)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
p:if ap==0{goto aB
}
*_i32(a,uint32(ap)+16)=bS
I=ap
h: *_i32(a,uint32(f)+36)=I
aU= *_i32(a,uint32(c)+36)
bY= *_i32(a,uint32(c)+4)
if bY!=181{goto m
}
bZ= *_i32(a,uint32(c)+12)
if bZ!=2{goto m
}
if l4!=0{goto aC
}
ar=f
aD:aY=1
aZ= *_i32(a,uint32(c)+92)
if aZ==0{ab=aU
av=aY
aw=ar
goto i
}
ck= *_i32(a,uint32(aZ)+36)
ab=ck
av=aY
aw=ar
goto i
ao:P=aK
goto ap
aq:aL=P
goto ar
as:X=aL
goto at
au:bN= *_i32(a,uint32(X))
aM=bN
goto av
aw:aP=aN
goto ax
ay:y=34
an=26960912
ao=9258428
goto o
az:base.MemoryCopy(m,aR,ao,y)
goto aA
aB:I=0
goto h
aC:Y=Fn15381(m,l1)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if Y==0{goto c
}
*_i32(a,uint32(Y)+20)=f
s=Fn11413(m,24)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aE=0
*_i64(a,uint32(s)+16)=aE
*_i64(a,uint32(s)+8)=aE
*_i64(a,uint32(s))=aE
b2= *_i32(a,uint32(f)+36)
b3= *_i32(a,uint32(b2)+12)
b4=Fn15578(m,b3)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*_i32(a,uint32(s)+12)=b4
b6= *_i32(a,uint32(f)+36)
b7= *_i32(a,uint32(b6)+8)
b8=Fn15578(m,b7)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i32(a,uint32(s)+16)=l6|1
*_i32(a,uint32(s)+4)=18
*_i32(a,uint32(s)+8)=b8
*_i32(a,uint32(f)+36)=s
ca= *_i32(a,uint32(f)+32)
Fn414(m,ca,s)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=m.G0
Q=cc-16
m.G0=Q
aV= *_i32(a,uint32(l6)+72)
if aV==0{goto aE
}
aX=aV
aF: *_i32(a,uint32(Q)+8)=13
*_i32(a,uint32(Q))=Y
ci=Fn13300(m,aX,base.I64_rotl(base.I64_extend_i32_u(f),int64(60)),Q)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
m.G0=Q+16
ar=Y
goto aD
aE:aW=Fn11440(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(l6)+72)=aW
aq=0
Fn13253(m,aW,aq,aq,aq)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf= *_i32(a,uint32(l6)+72)
Fn13265(m,cf)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(l6)+72)
aX=ch
goto aF
an:V=3
goto f
n:a2=Fn15386(m,l1,as,R)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if a2==0{goto c
}
z=a2
goto k
ae:a4=Z
goto af
ag:S=a4
goto ah
ai:aa=S
goto j
aj:a5=cu
goto ak
al:a6=cw
goto am
ab:a9=a7
goto ac
H:cE=av&1
ax=ab
aG:J=Fn3745(m,i+16)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if J==0{goto c
}
*_u8(a,uint32(J)+16)=uint8(cE)
*_i32(a,uint32(J)+12)=I
*_i32(a,uint32(J)+8)=aw
*_i32(a,uint32(J)+4)=am
*_i32(a,uint32(J))=ax
ba= *_i32(a,uint32(ax)+24)
if ba!=0{ax=ba
goto aG
}
goto I
J:l=0
n=u
o=v
p=w
goto b
aH:l=0
n=A
o=B
p=C
goto b
L:cG= *_i32(a,uint32(x)+4)
T=cG
goto M
N:be=T
goto O
P:ad=be
goto Q
R: *_i32(a,uint32(bc))=bf
goto S
T:cH= *_i32(a,uint32(ad))
ae=cH
goto U
V:bg=58
bh=Fn37989(m,ae,bg)
a=m.M
cJ=int32(*_u8(a,uint32(bh)))
if cJ==bg{goto aI
}
ay=0
aJ:if ay!=0{goto aK
}
bi=ae
aL:K=bi
goto W
aI:ay=bh
goto aJ
aK:bi=ay+1
goto aL
X:bj=0
L=bj
U=bj
goto Y
g: *_i32(a,uint32(b)+12)=N
*_i32(a,uint32(b)+16)=N
*_i32(a,uint32(N)+20)=b
bp= *_i32(a,uint32(x)+8)
bq= *_i32(a,uint32(x)+12)
if bq==7{goto aM
}
if bp==0{A=j
B=k
C=g
goto d
}
switch bq-5{case 0:goto aN
case 1:goto aO
default:A=j
B=k
C=g
}
d:if ac==0{goto aP
}
*_i32(a,uint32(b)+28)=ac
*_i32(a,uint32(ac)+24)=b
aQ:dc= *_i32(a,uint32(i)+12)
if dc!=2{goto e
}
dd=int32(*_u8(a,uint32(K)))
if dd!=105{goto e
}
de=int32(*_u8(a,uint32(K)+1))
if de!=100{goto e
}
df= *_i32(a,uint32(b)+36)
if df!=0{goto e
}
if aJ&1==0{goto aR
}
aS: *_i32(a,uint32(b)+40)=2
e:bx= *_i32(a,uint32(x)+68)
if bx!=0{x=bx
ac=b
j=A
k=B
g=C
goto K
}
goto aH
Z:cT= *(*int32)(unsafe.Add(a,_consts[0]))
e=m.T0[cT].(func(*base.Module,int32)int32)(m,60)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if e==0{goto aa
}
E=0
*_i64(a,uint32(e)+8)=E
*_i64(a,uint32(e)+40)=E
*_i64(a,uint32(e)+32)=E
*_i64(a,uint32(e))=E
bm=0
*_i32(a,uint32(e)+56)=bm
*_i64(a,uint32(e)+48)=E
*_i64(a,uint32(e)+24)=E
*_i64(a,uint32(e)+16)=E
*_i32(a,uint32(e)+8)=24056016
bn=e+44
*_i32(a,uint32(e)+40)=bn
*_i32(a,uint32(e)+32)=l1
*_i32(a,uint32(e)+4)=3
if U==bm{N=e
goto g
}
if L==0{N=e
goto g
}
base.MemoryCopy(m,bn,U,L)
N=e
goto g
aM:if bp==0{goto aT
}
aU:cY=Fn37990(m,K,8565601)
a=m.M
if cY!=0{goto aV
}
bs= *_i32(a,uint32(q)+4)
if bs!=0{ag=bs
goto l
}
c0= *(*int32)(unsafe.Add(a,_consts[1]))
h=Fn11440(m)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(h)+16)=29
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
bt=0
*_u8(a,uint32(h)+49)=uint8(bt)
dm= *(*int64)(unsafe.Add(a,_consts[2]))
*_i64(a,uint32(h)+20)=dm
dn= *(*int64)(unsafe.Add(a,_consts[3]))
*_i64(a,uint32(h)+28)=dn
do= *(*int64)(unsafe.Add(a,_consts[4]))
*_i64(a,uint32(h)+36)=do
dp= *(*int64)(unsafe.Add(a,_consts[5]))
*_i64(a,uint32(h)+41)=dp
af=Fn1571(m,q,bt,h)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(af)+16)=c0
*_i32(a,uint32(q)+4)=af
c3=int32(*_u8(a,uint32(h)+4))
if c3&64!=0{ag=af
goto l
}
c4= *_i32(a,uint32(h))
bu=c4-1
*_i32(a,uint32(h))=bu
if bu!=0{ag=af
goto l
}
Fn11415(m,h)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *_i32(a,uint32(q)+4)
ag=c6
l:ah=ag
aA=g
q: *_i32(a,uint32(b)+36)=ah
c7= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(ah)+16)=c7
A=j
B=k
C=aA
goto d
aT:cX=Fn37990(m,K,8565601)
a=m.M
if cX!=0{A=j
B=k
C=g
goto d
}
goto aU
aV:if g!=0{ah=g
aA=g
goto q
}
br=Fn1574(m,q,8565601,9437078)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
ah=br
aA=br
goto q
aO:if k==0{goto aW
}
aC=k
aX: *_i32(a,uint32(b)+36)=aC
A=j
B=aC
C=g
goto d
aN:if j==0{goto aY
}
aB=j
aZ: *_i32(a,uint32(b)+36)=aB
A=aB
B=k
C=g
goto d
aY:bv=Fn1574(m,q,8807665,8807642)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9= *(*int32)(unsafe.Add(a,_consts[6]))
*_i32(a,uint32(bv)+16)=c9
aB=bv
goto aZ
aW:bw=Fn1574(m,q,8792038,8994066)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
db= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(bw)+16)=db
aC=bw
goto aX
aP: *_i32(a,uint32(f)+44)=b
goto aQ
aR:dg=Fn15505(m,0,l1,U,b)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if dg!=0{goto e
}
goto aS
D:aD=0
goto E
}
func Fn2306(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cC,b,e,B,am,a9,ba,p,an,ao,ap,q,C,bb,cD,bc int32
var bd,K,aq,be,bf,bg,D,ar,bh,bi,cE,bj,r,bk,bl,bm int32
var bn,bo,as,bp,at,L,bq,n,d,f,br,cF,bs,cG,cH,cI int32
var cJ,cK,cL,cM,cN,cO,cP,cQ,cR,bt,cS,cT,cU,cV,cW,cX int32
var cY,cZ,c0,c1,c2,c3,c4,c5,bu,c6,c7,bv,c8,c9,da,db int32
var dc,dd,de,bw,df,dg,bx,dh,di,dj,dk,dl,dm,by,bz,bA int32
var bB,s,h,au,dn,do,dp,av,dq,dr,bC,ds,dt,du,E,bD int32
var N,dv,dw,dx,dy,dz,dA,o,aw,dB,dC,ax,ay,bE,dD,bF int32
var bG,bH,az,aA,dE,aB,bI,O,dF,dG,t,bJ,bK,P,bL,dH int32
var Q,aC,bM,bN,u,i,aD,dI,dJ,dK,aE,dL,dM,bO,dN,dO int32
var dP,F,bP,G,dQ,bQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0 int32
var d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,bR int32
var eg,eh,ei,ej,ek,el,em,bS,en,eo,ep,eq,er,es,et,bT int32
var eu,R,ev,ew,ex,aF,ey,v,bU,bV,S,bW,ez,aG,bX,bY int32
var w,j,aH,eA,eB,eC,aI,eD,eE,bZ,eF,eG,eH,H,b0,I int32
var eI,eJ,eK,eL,b1,eM,eN,b2,b3,x,k,aJ,eO,eP,eQ,aK int32
var eR,eS,b4,eT,eU,eV,J,b5,T,eW,eX,eY,eZ,e0,e1,e2 int32
var e3,e4,aL,e5,g,b6,b7,y,e6,e7,aM,b8,b9,ca,cb,cc int32
var e8,U,V,aN,aO,cd,aP,ce,cf,aQ,W,X,Y,aR,aS,aT int32
var Z,aa,cg,ch,aU,ci,cj,ck,aV,aW,e9,fa,fb,fc,aX,fd int32
var l,z,fe,ff,aY,cl,cm,cn,co,cp,fg,ab,ac,aZ,a0,cq int32
var a1,cr,cs,a2,ad,ae,af,a3,a4,a5,ag,ah,ct,cu,a6,cv int32
var cw,cx,a7,a8,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr,c int32
var fs,ai,ft,aj,fu,cy,fv,cz,ak,fw,fx,fy,fz,fA,A,al int64
var cA float32
var cB float64
_,_,_,_,_,_,_,_,_,_,_,_=cI,cK,cU,cW,c8,dh,dz,eh,eo,fa,fi,fl
cC=m.G0
b=cC-1632
m.G0=b
e= -1
B=l1+160
am=b+608
a9=512
ba=Fn38006(m,B,8390877)
a=m.M
if ba!=0{goto r
}
as=am
bp=a9
at=B
s:L=Fn37997(m,at)
a=m.M
if uint32(bp)<=uint32(L){n= -1
goto d
}
if L!=0{goto t
}
u:bq=0
*_u8(a,uint32(as+L))=uint8(bq)
n=bq
d:if n== -1{goto v
}
d=am
w:f=l0+80
br=int32(*_u8(a,uint32(l1)+6))
switch br-1{case 0:goto x
case 1,6,9:goto y
case 2,46:goto z
case 3,7,10,22:goto A
case 4,12,17,18:goto B
case 5,8,11,20:goto C
case 13,14,15,21:goto D
case 16,19:goto E
case 23,24,25,51:goto F
case 26,27,28:goto G
case 29,30,31:goto H
case 32,33,34:goto I
case 35,36,37:goto J
default:case 40,44,45:goto c
case 41,42,43:goto K
case 47:goto L
case 48,49:goto M
case 50:goto N
case 54,55,56:goto O
case 57,58,59:goto P
case 60:goto Q
}
*_i32(a,uint32(b))=br
Fn2272(m,l0,9551607,b)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
c=e
b:m.G0=b+1632
return c
r:p= -1
an=am
ao=a9
ap=B
q=ba
R:C=q-ap
if uint32(ao)<=uint32(C){n=p
goto d
}
if C!=0{goto S
}
T:bb=int32(*_u8(a,uint32(q)+2))
if bb==0{n=p
goto d
}
cD=int32(*_u8(a,uint32(q)+3))
if cD!=63{n=p
goto d
}
bc=ao-C
bd=an+C
K=5
aq=q
U:be=K+q
bf=int32(*_u8(a,uint32(be-1)))
if bf==0{n=p
goto d
}
if bf!=58{goto V
}
D=aq
ar=0
W:bh=int32(*_u8(a,uint32(D+5)))
if bh==0{n=p
goto d
}
if bh!=125{goto X
}
if bb!=120{n=p
goto d
}
cE= *_i32(a,uint32(l0)+56)
bj=cE&73
if bj!=0{goto Y
}
r=ar
Z:if uint32(bc)<=uint32(r){n=p
goto d
}
if r!=0{goto aa
}
ab:bl=bc-r
bm=r+bd
bn=D+6
bo=Fn38006(m,bn,8390877)
a=m.M
if bo!=0{an=bm
ao=bl
ap=bn
q=bo
goto R
}
as=bm
bp=bl
at=D+6
goto s
S:base.MemoryCopy(m,an,ap,C)
goto T
V:bg=1
K=K+bg
aq=aq+bg
goto U
X:bi=1
D=D+bi
ar=ar+bi
goto W
Y:r=K-5
goto Z
aa:if bj!=0{goto ac
}
bk=be
ad:base.MemoryCopy(m,bd,bk,r)
goto ab
ac:bk=q+4
goto ad
t:base.MemoryCopy(m,as,at,L)
goto u
v:d=B
goto w
c:c=0
goto b
ae: *_i32(a,uint32(b)+16)=base.I32_extend8_s(base.I32_wrap_i64(ai))
fq=Fn2271(m,l0,d,b+16)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if fq== -1{c= -1
goto b
}
goto c
Q:fl=Fn2295(m,b+1120,128,l1+32)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
*_i32(a,uint32(b)+592)=b+1120
fn=Fn2271(m,l0,d,b+592)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
if fn!= -1{goto c
}
c=e
goto b
P:aX=int32(*_u16(a,uint32(l0)+80))
fd=m.G0
l=fd-48
m.G0=l
*_i32(a,uint32(l)+44)=0
al=0
*_i64(a,uint32(l)+36)=al
*_i64(a,uint32(l)+28)=al
*_i64(a,uint32(l)+20)=al
*_i64(a,uint32(l)+12)=al
*_i32(a,uint32(l)+8)=int32(uint32(aX)>>11)
*_i32(a,uint32(l)+4)=int32(uint32(aX)>>5)&63
*_i32(a,uint32(l))=aX<<1&62
z=b+1120
fe=Fn37822(m,z,26,9198324,l)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe==0{goto af
}
ag:m.G0=l+48
*_i32(a,uint32(b)+576)=z
fj=Fn2271(m,l0,d,b+576)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
if fj!= -1{goto c
}
c=e
goto b
O:aL=int32(*_u16(a,uint32(l0)+80))
e5=m.G0
g=e5-48
m.G0=g
A=0
*_i64(a,uint32(g)+8)=A
*_i64(a,uint32(g)+16)=A
*_i64(a,uint32(g)+40)=A
*_i64(a,uint32(g)+32)=A
*_i64(a,uint32(g)+24)=A
*_i64(a,uint32(g))=A
*_i32(a,uint32(g)+12)=aL&31
*_i32(a,uint32(g)+20)=int32(uint32(aL)>>9)+80
b6=int32(uint32(aL)>>5)&15
if 4294967284<=uint32(b6-13){goto ah
}
b7=0
ai: *_i32(a,uint32(g)+16)=b7
y=b+1120
e6=Fn37822(m,y,26,9173500,g)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
if e6==0{goto aj
}
ak:m.G0=g+48
*_i32(a,uint32(b)+560)=y
fb=Fn2271(m,l0,d,b+560)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
if fb!= -1{goto c
}
c=e
goto b
N:Fn2283(m,b+1120,128,f)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
*_i32(a,uint32(b)+544)=b+1120
e3=Fn2271(m,l0,d,b+544)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
if e3!= -1{goto c
}
c=e
goto b
M:Fn2282(m,b+1120,128,f)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
*_i32(a,uint32(b)+528)=b+1120
e0=Fn2271(m,l0,d,b+528)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if e0!= -1{goto c
}
c=e
goto b
L:b2=b+1120
b3=b+1632
x=f
k=b2
al:aJ=int32(*_u8(a,uint32(x)))
if aJ==0{T=k
goto g
}
if 95<=uint32((aJ-32)&255){goto am
}
an: *_u8(a,uint32(k))=uint8(aJ)
J=k+1
ao:if uint32(b3-1)<=uint32(J){T=J
goto g
}
b5=x+1
if uint32(b5)<uint32(l0+208){x=b5
k=J
goto al
}
T=J
g:eW=0
*_u8(a,uint32(T))=uint8(eW)
*_i32(a,uint32(b)+512)=b2
eX=Fn2271(m,l0,d,b+512)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
if eX!= -1{goto c
}
c=e
goto b
z: *_i32(a,uint32(b)+496)=B
eM=Fn2271(m,l0,8635152,b+496)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
if eM!= -1{goto c
}
c=e
goto b
E:bT= *_i32(a,uint32(l0)+64)
if bT==0{goto c
}
eu= *_i32(a,uint32(l0)+76)
R=Fn11472(m,bT,eu)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if R==0{goto ap
}
aF=b+1120
ey=int32(*_u8(a,uint32(l1)+29))
if ey&32!=0{goto aq
}
aG=R
ar:bX= *_i32(a,uint32(l0)+76)
if bX==0{I=aF
goto e
}
bY=b+1632
w=aG
j=aF
as:aH=int32(*_u8(a,uint32(w)))
if aH==0{I=j
goto e
}
if 95<=uint32((aH-32)&255){goto at
}
au: *_u8(a,uint32(j))=uint8(aH)
H=j+1
av:if uint32(bY-1)<=uint32(H){I=H
goto e
}
b0=w+1
if uint32(b0)<uint32(aG+bX){w=b0
j=H
goto as
}
I=H
e:eI=0
*_u8(a,uint32(I))=uint8(eI)
*_i32(a,uint32(b)+480)=aF
eJ=Fn2271(m,l0,d,b+480)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
Fn11415(m,R)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
b1= -1
if eJ!=b1{goto c
}
c=b1
goto b
J:cB= *_f64(a,uint32(f))
bS=Fn2320(m,d)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
switch bS+1{case 0:c=bS
goto b
default:case 2:goto aw
}
*_f64(a,uint32(b)+432)=cB
es=Fn2271(m,l0,d,b+432)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if es!= -1{goto c
}
c= -1
goto b
I:cA= *_f32(a,uint32(f))
bR=Fn2320(m,d)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
switch bR+1{case 0:c=bR
goto b
default:case 2:goto ax
}
*_f64(a,uint32(b)+384)=base.F64_promote_f32(cA)
el=Fn2271(m,l0,d,b+384)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el!= -1{goto c
}
c= -1
goto b
K:fA= *_i64(a,uint32(l0)+80)
ec=Fn2296(m,b+1120,fA,2)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(b)+368)=ec
ee=Fn2271(m,l0,d,b+368)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if ee!= -1{goto c
}
c=e
goto b
H:fz= *_i64(a,uint32(l0)+80)
d8=Fn2296(m,b+1120,fz,1)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(b)+352)=d8
ea=Fn2271(m,l0,d,b+352)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if ea!= -1{goto c
}
c=e
goto b
G:fy= *_i64(a,uint32(l0)+80)
d4=Fn2296(m,b+1120,fy,0)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(b)+336)=d4
d6=Fn2271(m,l0,d,b+336)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if d6!= -1{goto c
}
c=e
goto b
D:fx=int64(*_u32(a,uint32(l0)+80))
d0=Fn2296(m,b+1120,fx,1)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
*_i32(a,uint32(b)+320)=d0
d2=Fn2271(m,l0,d,b+320)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if d2!= -1{goto c
}
c=e
goto b
C:fw=int64(*_u32(a,uint32(l0)+80))
dW=Fn2296(m,b+1120,fw,0)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*_i32(a,uint32(b)+304)=dW
dY=Fn2271(m,l0,d,b+304)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if dY!= -1{goto c
}
c=e
goto b
B:by=l1+32
bz=int32(*_u8(a,uint32(l1)+4))
if base.B2i32(bz!=61)&base.B2i32(bz!=33)==0{goto ay
}
dy=int32(*_u8(a,uint32(by)))
if dy==0{goto az
}
aA:dG=int32(*_u8(a,uint32(l1)+29))
if dG&32!=0{goto aB
}
Q=f
aC:aC=b+1120
bM=f-Q+128
if bM==0{G=aC
goto f
}
bN=b+1632
u=Q
i=aC
aD:aD=int32(*_u8(a,uint32(u)))
if aD==0{G=i
goto f
}
if 95<=uint32((aD-32)&255){goto aE
}
aF: *_u8(a,uint32(i))=uint8(aD)
F=i+1
aG:if uint32(bN-1)<=uint32(F){G=F
goto f
}
bP=u+1
if uint32(bP)<uint32(Q+bM){u=bP
i=F
goto aD
}
G=F
f:dQ=0
*_u8(a,uint32(G))=uint8(dQ)
*_i32(a,uint32(b)+272)=aC
bQ= -1
dR=Fn2271(m,l0,d,b+272)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if dR== -1{c=bQ
goto b
}
dT=int32(*_u8(a,uint32(l1)+6))
if dT!=13{goto c
}
dU=Fn2250(m,l0,l1)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if dU!= -1{goto c
}
c=bQ
goto b
F:fv= *_i64(a,uint32(l0)+80)
cz=Fn2248(m,l0,l1,fv)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
bw=Fn2320(m,d)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
switch bw+1{case 0:c=bw
goto b
default:case 2:goto aH
}
*_i64(a,uint32(b)+224)=cz
dl=Fn2271(m,l0,d,b+224)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if dl!= -1{goto c
}
c= -1
goto b
A:fu=int64(*_u32(a,uint32(l0)+80))
cy=Fn2248(m,l0,l1,fu)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
bu=Fn2320(m,d)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
switch bu+1{case 0:c=bu
goto b
default:case 2:goto aI
}
*_u32(a,uint32(b)+176)=uint32(cy)
dc=Fn2271(m,l0,d,b+176)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if dc!= -1{goto c
}
c= -1
goto b
y:ft=int64(*_u16(a,uint32(l0)+80))
aj=Fn2248(m,l0,l1,ft)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
bt=Fn2320(m,d)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
switch bt+1{case 0:c=bt
goto b
default:case 2:goto aJ
}
c0=int32(*_u8(a,uint32(l1)))
if c0&8!=0{goto aK
}
*_i32(a,uint32(b)+96)=base.I32_extend16_s(base.I32_wrap_i64(aj))
c3=Fn2271(m,l0,d,b+96)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3!= -1{goto c
}
c= -1
goto b
x:fs=int64(*_u8(a,uint32(l0)+80))
ai=Fn2248(m,l0,l1,fs)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
bs=Fn2320(m,d)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
switch bs+1{case 0:c=bs
goto b
default:case 2:goto aL
}
cO=int32(*_u8(a,uint32(l1)))
if cO&8==0{goto ae
}
*_i32(a,uint32(b)+32)=base.I32_wrap_i64(ai)&255
cP=Fn2271(m,l0,d,b+32)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP!= -1{goto c
}
c= -1
goto b
a:return 0
aL:cH=int32(*_u8(a,uint32(l1)))
if cH&8!=0{goto aM
}
*_i32(a,uint32(b)+64)=base.I32_extend8_s(base.I32_wrap_i64(ai))
cK=Fn11088(m,b+1120,128,9106399,b- -64)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aN: *_i32(a,uint32(b)+48)=b+1120
cM=Fn2271(m,l0,d,b+48)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if cM!= -1{goto c
}
c= -1
goto b
aM: *_i32(a,uint32(b)+80)=base.I32_wrap_i64(ai)&255
cI=Fn11088(m,b+1120,128,8447544,b+80)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto aN
aJ:cT=int32(*_u8(a,uint32(l1)))
if cT&8!=0{goto aO
}
*_i32(a,uint32(b)+144)=base.I32_extend16_s(base.I32_wrap_i64(aj))
cW=Fn11088(m,b+1120,128,9106399,b+144)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
aP: *_i32(a,uint32(b)+128)=b+1120
cY=Fn2271(m,l0,d,b+128)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if cY!= -1{goto c
}
c= -1
goto b
aO: *_i32(a,uint32(b)+160)=base.I32_wrap_i64(aj)&65535
cU=Fn11088(m,b+1120,128,8447544,b+160)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto aP
aK: *_i32(a,uint32(b)+112)=base.I32_wrap_i64(aj)&65535
c1=Fn2271(m,l0,d,b+112)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if c1!= -1{goto c
}
c= -1
goto b
aI:c7=int32(*_u16(a,uint32(l1)))
*_u32(a,uint32(b)+208)=uint32(cy)
if c7&8!=0{goto aQ
}
bv=9106399
aR:c8=Fn11088(m,b+1120,128,bv,b+208)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(b)+192)=b+1120
da=Fn2271(m,l0,d,b+192)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da!= -1{goto c
}
c= -1
goto b
aQ:bv=8447544
goto aR
aH:dg=int32(*_u16(a,uint32(l1)))
*_i64(a,uint32(b)+256)=cz
if dg&8!=0{goto aS
}
bx=9012999
aT:dh=Fn11088(m,b+1120,128,bx,b+256)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
*_i32(a,uint32(b)+240)=b+1120
dj=Fn2271(m,l0,d,b+240)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj!= -1{goto c
}
c= -1
goto b
aS:bx=8442292
goto aT
ay:bA=b+1120
bB=b+1632
s=by
h=bA
aU:au=int32(*_u8(a,uint32(s)))
if au==0{N=h
goto h
}
if 95<=uint32((au-32)&255){goto aV
}
aW: *_u8(a,uint32(h))=uint8(au)
E=h+1
aX:if uint32(bB-1)<=uint32(E){N=E
goto h
}
bD=s+1
if uint32(bD)<uint32(l1+160){s=bD
h=E
goto aU
}
N=E
h:dv=0
*_u8(a,uint32(N))=uint8(dv)
*_i32(a,uint32(b)+288)=bA
dw=Fn2271(m,l0,d,b+288)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if dw!= -1{goto c
}
c= -1
goto b
aY:if uint32(bB-4)<=uint32(h){N=h
goto h
}
do=92
*_u8(a,uint32(h))=uint8(do)
dp=int32(*_u8(a,uint32(s)))
av=48
dq=int32(uint32(dp)>>6)|av
*_u8(a,uint32(h)+1)=uint8(dq)
dr=int32(*_u8(a,uint32(s)))
bC=7
ds=int32(uint32(dr)>>3)&bC|av
*_u8(a,uint32(h)+2)=uint8(ds)
dt=int32(*_u8(a,uint32(s)))
du=dt&bC|av
*_u8(a,uint32(h)+3)=uint8(du)
E=h+4
goto aX
aV:dn= *_i32(a,uint32(l0)+40)
if dn&256==0{goto aY
}
goto aW
az:dz=9836296
dA=m.G0
o=dA-32
m.G0=o
aw=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if aw!=0{goto aZ
}
a0:dC=Fn37989(m,f,base.I32_extend8_s(aw))
a=m.M
O=dC
i:m.G0=o+32
dF=0
*_u8(a,uint32(O-f+f))=uint8(dF)
goto aA
a1:ak=0
*_i64(a,uint32(o)+24)=ak
*_i64(a,uint32(o)+16)=ak
*_i64(a,uint32(o)+8)=ak
*_i64(a,uint32(o))=ak
ax=9836297
ay=aw
a2:bE=o+int32(uint32(ay)>>3)&28
dD= *_i32(a,uint32(bE))
bF=1
*_i32(a,uint32(bE))=int32(int64(dD)|int64(bF<<(uint(ay)%32)))
bG=int32(*_u8(a,uint32(ax)))
if bG!=0{ax=ax+bF
ay=bG
goto a2
}
bH=int32(*_u8(a,uint32(f)))
if bH==0{O=f
goto i
}
az=f
aA=bH
a3:dE= *_i32(a,uint32(o+int32(uint32(aA)>>3)&28))
if int32(uint32(dE)>>(uint(aA)%32))&1!=0{O=az
goto i
}
aB=az+1
bI=int32(*_u8(a,uint32(aB)))
if bI!=0{az=aB
aA=bI
goto a3
}
O=aB
goto i
aZ:dB=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
if dB!=0{goto a1
}
goto a0
aB:t=f
a4:bJ=int32(*_u8(a,uint32(t)))
if uint32(bJ-9)<5{goto j
}
if bJ==32{goto j
}
bK=Fn37997(m,t)
a=m.M
if bK!=0{goto a5
}
a6:Q=t
goto aC
j:t=t+1
goto a4
a5:P=t+bK-1
a7:bL=int32(*_u8(a,uint32(P)))
if base.B2i32(5<=uint32(bL-9))&base.B2i32(bL!=32)!=0{dH=0
*_u8(a,uint32(P+1))=uint8(dH)
goto a6
}
P=P-1
goto a7
a8:if uint32(bN-4)<=uint32(i){G=i
goto f
}
dJ=92
*_u8(a,uint32(i))=uint8(dJ)
dK=int32(*_u8(a,uint32(u)))
aE=48
dL=int32(uint32(dK)>>6)|aE
*_u8(a,uint32(i)+1)=uint8(dL)
dM=int32(*_u8(a,uint32(u)))
bO=7
dN=int32(uint32(dM)>>3)&bO|aE
*_u8(a,uint32(i)+2)=uint8(dN)
dO=int32(*_u8(a,uint32(u)))
dP=dO&bO|aE
*_u8(a,uint32(i)+3)=uint8(dP)
F=i+4
goto aG
aE:dI= *_i32(a,uint32(l0)+40)
if dI&256==0{goto a8
}
goto aF
ax: *_f64(a,uint32(b)+416)=base.F64_promote_f32(cA)
eh=Fn11088(m,b+1120,128,8863102,b+416)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
*_i32(a,uint32(b)+400)=b+1120
ej=Fn2271(m,l0,d,b+400)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if ej!= -1{goto c
}
c= -1
goto b
aw: *_f64(a,uint32(b)+464)=cB
eo=Fn11088(m,b+1120,128,8863102,b+464)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
*_i32(a,uint32(b)+448)=b+1120
eq=Fn2271(m,l0,d,b+448)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq!= -1{goto c
}
c= -1
goto b
ap:ew= *_i32(a,uint32(l0)+76)
Fn2273(m,l0,ew)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
c=e
goto b
aq:v=R
a9:bU=int32(*_u8(a,uint32(v)))
if uint32(bU-9)<5{goto k
}
if bU==32{goto k
}
bV=Fn37997(m,v)
a=m.M
if bV!=0{goto ba
}
bb:aG=v
goto ar
k:v=v+1
goto a9
ba:S=v+bV-1
bc:bW=int32(*_u8(a,uint32(S)))
if base.B2i32(5<=uint32(bW-9))&base.B2i32(bW!=32)!=0{ez=0
*_u8(a,uint32(S+1))=uint8(ez)
goto bb
}
S=S-1
goto bc
bd:if uint32(bY-4)<=uint32(j){I=j
goto e
}
eB=92
*_u8(a,uint32(j))=uint8(eB)
eC=int32(*_u8(a,uint32(w)))
aI=48
eD=int32(uint32(eC)>>6)|aI
*_u8(a,uint32(j)+1)=uint8(eD)
eE=int32(*_u8(a,uint32(w)))
bZ=7
eF=int32(uint32(eE)>>3)&bZ|aI
*_u8(a,uint32(j)+2)=uint8(eF)
eG=int32(*_u8(a,uint32(w)))
eH=eG&bZ|aI
*_u8(a,uint32(j)+3)=uint8(eH)
H=j+4
goto av
at:eA= *_i32(a,uint32(l0)+40)
if eA&256==0{goto bd
}
goto au
be:if uint32(b3-4)<=uint32(k){T=k
goto g
}
eP=92
*_u8(a,uint32(k))=uint8(eP)
eQ=int32(*_u8(a,uint32(x)))
aK=48
eR=int32(uint32(eQ)>>6)|aK
*_u8(a,uint32(k)+1)=uint8(eR)
eS=int32(*_u8(a,uint32(x)))
b4=7
eT=int32(uint32(eS)>>3)&b4|aK
*_u8(a,uint32(k)+2)=uint8(eT)
eU=int32(*_u8(a,uint32(x)))
eV=eU&b4|aK
*_u8(a,uint32(k)+3)=uint8(eV)
J=k+4
goto ao
am:eO= *_i32(a,uint32(l0)+40)
if eO&256==0{goto be
}
goto an
ah:b7=b6-1
goto ai
aj:aM=9511003
b8=25
if(y^aM)&3!=0{goto bf
}
b9=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
*_u8(a,uint32(y))=uint8(b9)
if b9==0{goto bg
}
ca=b+1121
cb=24
cc=9511004
e8=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if e8==0{W=ca
X=cc
Y=cb
goto l
}
U=ca
V=cc
aN=cb
bh:aO= *_i32(a,uint32(V))
cd= -2139062144
if(16843008-aO|aO)&cd!=cd{aR=U
aS=V
aT=aN
goto m
}
*_i32(a,uint32(U))=aO
aP=4
ce=U+aP
cf=V+aP
aQ=aN-aP
if 3<uint32(aQ){U=ce
V=cf
aN=aQ
goto bh
}
W=ce
X=cf
Y=aQ
l:if Y==0{aV=W
aW=X
goto n
}
aR=W
aS=X
aT=Y
m:Z=aR
aa=aS
cg=aT
bi:ch=int32(*_u8(a,uint32(aa)))
*_u8(a,uint32(Z))=uint8(ch)
if ch==0{aV=Z
aW=aa
goto n
}
aU=1
ci=Z+aU
cj=aa+aU
ck=cg-aU
if ck!=0{Z=ci
aa=cj
cg=ck
goto bi
}
aV=ci
aW=cj
n:e9=0
*_u8(a,uint32(aV))=uint8(e9)
fa=Fn37997(m,aW)
a=m.M
goto ak
bf:W=y
X=aM
Y=b8
goto l
bg:aR=y
aS=aM
aT=b8
goto m
af:aY=9511051
cl=25
if(z^aY)&3!=0{goto bj
}
cm=int32(*(*uint8)(unsafe.Add(a,_consts[12])))
*_u8(a,uint32(z))=uint8(cm)
if cm==0{goto bk
}
cn=b+1121
co=24
cp=9511052
fg=int32(*(*uint8)(unsafe.Add(a,_consts[13])))
if fg==0{ad=cn
ae=cp
af=co
goto o
}
ab=cn
ac=cp
aZ=co
bl:a0= *_i32(a,uint32(ac))
cq= -2139062144
if(16843008-a0|a0)&cq!=cq{a3=ab
a4=ac
a5=aZ
goto p
}
*_i32(a,uint32(ab))=a0
a1=4
cr=ab+a1
cs=ac+a1
a2=aZ-a1
if 3<uint32(a2){ab=cr
ac=cs
aZ=a2
goto bl
}
ad=cr
ae=cs
af=a2
o:if af==0{a7=ad
a8=ae
goto q
}
a3=ad
a4=ae
a5=af
p:ag=a3
ah=a4
ct=a5
bm:cu=int32(*_u8(a,uint32(ah)))
*_u8(a,uint32(ag))=uint8(cu)
if cu==0{a7=ag
a8=ah
goto q
}
a6=1
cv=ag+a6
cw=ah+a6
cx=ct-a6
if cx!=0{ag=cv
ah=cw
ct=cx
goto bm
}
a7=cv
a8=cw
q:fh=0
*_u8(a,uint32(a7))=uint8(fh)
fi=Fn37997(m,a8)
a=m.M
goto ag
bj:ad=z
ae=aY
af=cl
goto o
bk:a3=z
a4=aY
a5=cl
goto p
}
func Fn4542(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,F,aE,aF,aG,aH,aI,aJ,P,ch,ci,aK,aL,aM,aN,Q int32
var cj,aO,aP,j,k,R,c,b,d,aQ,ck,t,o,cl,cm,cn int32
var co,cp,aR,aS,aT,aU,aV,aW,aX,S,cq,cr,aY,aZ,G,a0 int32
var cs,ct,u,a1,a2,T,cu,a3,a4,U,V,a5,a6,l,h,a7 int32
var cv,W,x,y,cw,a8,cx,z,X,Y,Z,a9,A,cy,cz,aa int32
var ab,ba,cA,cB,v,bb,ac,ad,bc,ae,bd,af,ag,cC,w,ah int32
var ai,be,aj,bf,ak,al,cD,B,n,e,i,cE,am,bg,bh,bi int32
var bj,bk,bl,an,cF,cG,bm,bn,H,bo,cH,cI,ao,bp,cJ,I int32
var J,bq,br,bs,bt,bu,bv,ap,cK,cL,bw,bx,cM,K,L,by int32
var bz,bA,bB,bC,bD,aq,cN,cO,bE,bF,ar,C,N,bG,cP,as int32
var bH,bI,bJ,bK,bL,bM,at,cQ,cR,bN,bO,au,bP,av,bQ,bR int32
var bS,bT,bU,bV,aw,cS,cT,bW,bX,O,ax,bY,cU,bZ,cV,ay int32
var b0,b1,b2,b3,b4,b5,az,cW,cX,b6,b7,aA,b8,aB,b9,ca int32
var cb,cc,cd,ce,aC,cY,cZ,cf,cg,D,aD,c0,c1,p,q,r int32
var s,f,g int32
E= *_i32(a,uint32(l2)+4)
F= *_i32(a,uint32(l2))
if uint32(E-F)<uint32(l1){goto r
}
aM=F
aN=E
s:Q= *_i32(a,uint32(l2)+8)
if Q&65280!=0{goto t
}
aO=0
aP=0
u:j=l0
k=l1
R=aP
c=aM
b=aO
d=aN
n:if R==0{goto v
}
if uint32(b-12363)<9{goto f
}
if b==230{goto f
}
if uint32(b-596)<150{goto f
}
if b==12791{goto f
}
if 29<uint32(b-12459){l=j
h=k
goto j
}
f:t=22927152
o=3
w:cl=int32(*_u16(a,uint32(t)))
if cl==b{goto x
}
if o==27{l=j
h=k
goto j
}
cm=int32(*_u16(a,uint32(t+4)))
if b==cm{goto y
}
cn=int32(*_u16(a,uint32(t+8)))
if b==cn{goto z
}
co=int32(*_u16(a,uint32(t+12)))
if b==co{u=o
goto g
}
t=t+16
o=o+4
goto w
a: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
return
r:aE= *_i32(a,uint32(l2)+24)
aF=1
aG=E-aE-20
aH=int32(uint32(aG)>>(uint(aF)%32))
if uint32(l1)<uint32(aH){goto A
}
aI=l1
B:aJ=aI+aG
P=Fn11479(m,aE,aF,aJ,21)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
if P==0{f=F
g=E
goto a
}
ci= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=P
aK=20
aL=P+aK
aM=aL+(F-ci)-aK
aN=aL+aJ
goto s
A:aI=aH
goto B
b:return
C:aO=cj
aP=1
goto u
t: *_i32(a,uint32(l2)+8)=Q&255
cj=int32(*_u16(a,uint32(int32(uint32(Q)>>6)&67108860)+uint32(_consts[14])))
goto C
c:j=p
k=q
R=0
c=r
d=s
goto n
D:bZ=d-c
cV= *_i32(a,uint32(l2)+8)
if cV!=3{goto E
}
aB=e+2
if uint32(aB)<=uint32(bZ){D=c
aD=d
goto o
}
b9= *_i32(a,uint32(l2)+24)
ca=1
cb=d-b9-20
cc=int32(uint32(cb)>>(uint(ca)%32))
if uint32(aB)<uint32(cc){goto F
}
cd=aB
G:ce=cd+cb
aC=Fn11479(m,b9,ca,ce,21)
a=m.M
cY=m.ExcPending
if cY!=0{goto b
}
if aC==0{f=c
g=d
goto a
}
cZ= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aC
cf=20
cg=aC+cf
D=cg+(c-cZ)-cf
aD=cg+ce
o: *_u8(a,uint32(D)+1)=uint8(i)
c0=int32(*_u8(a,uint32(int32(uint32(i)>>7)&510)+uint32(_consts[15])))
c1=c0+33
*_u8(a,uint32(D))=uint8(c1)
p=n
q=e
r=D+2
s=aD
goto c
k:bG=d-c
cP= *_i32(a,uint32(l2)+8)
if cP!=2{goto H
}
av=C+2
if uint32(av)<=uint32(bG){O=c
ax=d
goto p
}
bQ= *_i32(a,uint32(l2)+24)
bR=1
bS=d-bQ-20
bT=int32(uint32(bS)>>(uint(bR)%32))
if uint32(av)<uint32(bT){goto I
}
bU=av
J:bV=bU+bS
aw=Fn11479(m,bQ,bR,bV,21)
a=m.M
cS=m.ExcPending
if cS!=0{goto b
}
if aw==0{f=c
g=d
goto a
}
cT= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aw
bW=20
bX=aw+bW
O=bX+(c-cT)-bW
ax=bX+bV
p:bY=8
cU=N<<(uint(bY)%32)|int32(uint32(N&65280)>>(uint(bY)%32))
*_u16(a,uint32(O))=uint16(cU)
p=ar
q=C
r=O+2
s=ax
goto c
K:if uint32(i)<=255{goto L
}
if 32511<uint32(i){goto D
}
ar=n
C=e
N=i
goto k
M: *_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3337,l2)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto b
}
I= *_i32(a,uint32(l2)+4)
J= *_i32(a,uint32(l2))
if uint32(h)<=uint32(I-J){p=l
q=h
r=J
s=I
goto c
}
bq= *_i32(a,uint32(l2)+24)
br=1
bs=I-bq-20
bt=int32(uint32(bs)>>(uint(br)%32))
if uint32(h)<uint32(bt){goto N
}
bu=h
O:bv=bu+bs
ap=Fn11479(m,bq,br,bv,21)
a=m.M
cK=m.ExcPending
if cK!=0{goto b
}
if ap==0{f=J
g=I
goto a
}
cL= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ap
bw=20
bx=ap+bw
p=l
q=h
r=bx+(J-cL)-bw
s=bx+bv
goto c
h:if 127<uint32(i){goto K
}
cE= *_i32(a,uint32(l2)+8)
if cE!=0{goto P
}
ao=c
bp=d
Q: *_u8(a,uint32(ao))=uint8(i)
p=n
q=e
r=ao+1
s=bp
goto c
l:switch b-65093{case 0:ar=l
C=h
N=9022
goto k
case 1:goto R
default:}
if 191<uint32(b-63773){B=0
goto q
}
ah=6
ai=0
S:be=ah+ai
aj=int32(uint32(be)>>1)
bf=int32(*_u16(a,uint32(be&-2)+uint32(_consts[16])))
if b<bf{goto T
}
if uint32(b)<=uint32(bf){goto U
}
ak=ah
al=aj+1
V:if al<=ak{ah=ak
ai=al
goto S
}
B=0
q:if b==0{n=l
e=h
i=B
goto h
}
if B==0{goto M
}
n=l
e=h
i=B
goto h
d:if w!=0{n=l
e=h
i=w
goto h
}
goto l
i:if 42663<uint32(b-131083){w=v
goto d
}
if v!=0{w=v
goto d
}
bb=b-131072
ac=302
ad=0
W:bc=ac+ad
ae=int32(uint32(bc)>>1)
bd=int32(*_u16(a,uint32(bc&-2)+uint32(_consts[17])))
if bb<bd{goto X
}
if uint32(bb)<=uint32(bd){goto Y
}
af=ac
ag=ae+1
Z:if ag<=af{ac=af
ad=ag
goto W
}
goto l
m:if 12287<uint32(b-7680){w=z
goto d
}
if z!=0{w=z
goto d
}
X=408
Y=0
aa:Z=X+Y
a9=1
A=Z>>(uint(a9)%32)
cy=int32(*_u16(a,uint32(Z&2147483646<<(uint(a9)%32))+uint32(_consts[18])))
if uint32(b)<uint32(cy){goto ab
}
cz=int32(*_u16(a,uint32(Z<<1|2)+uint32(_consts[18])))
if uint32(b&65535)<=uint32(cz){goto ac
}
aa=X
ab=A+1
ad:if ab<=aa{X=aa
Y=ab
goto aa
}
v=0
goto i
e:cw= *_i32(a,uint32(x<<2)+uint32(_consts[19]))
a8=1
cx=int32(*_u16(a,uint32(cw+y<<(uint(a8)%32)+b<<(uint(a8)%32))))
z=cx
goto m
ae:W=0
if uint32(b)<12288{z=W
goto m
}
if uint32(b)<12544{x=1
y= -12288
goto e
}
if uint32(b)<19968{z=W
goto m
}
if uint32(b)<40960{x=2
y= -19968
goto e
}
if 65280<=uint32(b){goto af
}
if uint32(b-64107)<4294967204{goto l
}
x=4
y= -64015
goto e
ag:cv= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=cv|(u<<8+256)
f=c
g=d
goto a
j:a7=0
if 1119<uint32(b){goto ae
}
x=a7
y=a7
goto e
g:if k==0{goto ah
}
a1= *_i32(a,uint32(j))
a2=2
T=u+(base.B2i32(b==596)|base.B2i32(b==652)|base.B2i32(uint32(b-601)<uint32(a2)))&base.B2i32(a1==769)
cu=int32(*_u16(a,uint32(T<<(uint(a2)%32))+uint32(_consts[20])))
if a1==cu{goto ai
}
a3=T
aj:U=j
V=k
a5=a3<<1+22951104
ak:a6=int32(*_u16(a,uint32(a5)))
if a6!=0{n=U
e=V
i=a6
goto h
}
l=U
h=V
goto j
y:u=o-2
goto g
z:u=o-1
goto g
al:if l3==0{f=c
g=d
goto a
}
cp= *_i32(a,uint32(l2)+8)
if cp==0{f=c
g=d
goto a
}
if uint32(d-c)<=2{goto am
}
G=c
a0=d
an:cs=66
*_u8(a,uint32(G)+2)=uint8(cs)
ct=10267
*_u16(a,uint32(G))=uint16(ct)
f=G+3
g=a0
goto a
v:if k==0{goto al
}
aQ=1
ck= *_i32(a,uint32(j))
j=j+4
k=k-aQ
R=aQ
b=ck
goto n
x:u=o-3
goto g
am:aR= *_i32(a,uint32(l2)+24)
aS=1
aT=3
aU=d-aR-20
aV=int32(uint32(aU)>>(uint(aS)%32))
if uint32(aV)<=uint32(aT){goto ao
}
aW=aV
ap:aX=aW+aU
S=Fn11479(m,aR,aS,aX,21)
a=m.M
cq=m.ExcPending
if cq!=0{goto b
}
if S==0{f=c
g=d
goto a
}
cr= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=S
aY=20
aZ=S+aY
G=aZ+(c-cr)-aY
a0=aX+aZ
goto an
ao:aW=aT
goto ap
ai:a4=1
U=j+4
V=k-a4
a5=T<<(uint(a4)%32)+22927088
goto ak
ah:if l3==0{goto ag
}
a3=u
goto aj
af:if uint32(b)<=65509{x=3
y= -65280
goto e
}
v=W
goto i
ac:ba=0
if A<ba{v=ba
goto i
}
cA=int32(*_u16(a,uint32(A<<1)+uint32(_consts[21])))
cB=int32(*_u16(a,uint32(A<<2)+uint32(_consts[18])))
v=b+cA-cB
goto i
ab:aa=A-1
ab=Y
goto ad
Y:cC=int32(*_u16(a,uint32(ae<<1)+uint32(_consts[22])))
w=cC
goto d
X:af=ae-1
ag=ad
goto Z
R:ar=l
C=h
N=9021
goto k
U:cD=int32(*_u16(a,uint32(aj<<1)+uint32(_consts[23])))
B=cD
goto q
T:ak=aj-1
al=ai
goto V
P:am=e+4
if uint32(d-c)<uint32(am){goto aq
}
H=c
bo=d
ar:cH=66
*_u8(a,uint32(H)+2)=uint8(cH)
cI=10267
*_u16(a,uint32(H))=uint16(cI)
*_i32(a,uint32(l2)+8)=0
ao=H+3
bp=bo
goto Q
aq:bg= *_i32(a,uint32(l2)+24)
bh=1
bi=d-bg-20
bj=int32(uint32(bi)>>(uint(bh)%32))
if uint32(am)<uint32(bj){goto as
}
bk=am
at:bl=bk+bi
an=Fn11479(m,bg,bh,bl,21)
a=m.M
cF=m.ExcPending
if cF!=0{goto b
}
if an==0{f=c
g=d
goto a
}
cG= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=an
bm=20
bn=an+bm
H=bn+(c-cG)-bm
bo=bn+bl
goto ar
as:bk=bj
goto at
N:bu=bt
goto O
L: *_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3337,l2)
a=m.M
cM=m.ExcPending
if cM!=0{goto b
}
K= *_i32(a,uint32(l2)+4)
L= *_i32(a,uint32(l2))
if uint32(e)<=uint32(K-L){p=n
q=e
r=L
s=K
goto c
}
by= *_i32(a,uint32(l2)+24)
bz=1
bA=K-by-20
bB=int32(uint32(bA)>>(uint(bz)%32))
if uint32(e)<uint32(bB){goto au
}
bC=e
av:bD=bC+bA
aq=Fn11479(m,by,bz,bD,21)
a=m.M
cN=m.ExcPending
if cN!=0{goto b
}
if aq==0{f=L
g=K
goto a
}
cO= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aq
bE=20
bF=aq+bE
p=n
q=e
r=bF+(L-cO)-bE
s=bF+bD
goto c
au:bC=bB
goto av
H:as=C+6
if uint32(bG)<uint32(as){goto aw
}
au=c
bP=d
ax: *_i32(a,uint32(au))=1361585179
*_i32(a,uint32(l2)+8)=2
O=au+4
ax=bP
goto p
aw:bH= *_i32(a,uint32(l2)+24)
bI=1
bJ=d-bH-20
bK=int32(uint32(bJ)>>(uint(bI)%32))
if uint32(as)<uint32(bK){goto ay
}
bL=as
az:bM=bL+bJ
at=Fn11479(m,bH,bI,bM,21)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto b
}
if at==0{f=c
g=d
goto a
}
cR= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=at
bN=20
bO=at+bN
au=bO+(c-cR)-bN
bP=bO+bM
goto ax
ay:bL=bK
goto az
I:bU=bT
goto J
E:ay=e+6
if uint32(bZ)<uint32(ay){goto aA
}
aA=c
b8=d
aB: *_i32(a,uint32(aA))=1344807963
*_i32(a,uint32(l2)+8)=3
D=aA+4
aD=b8
goto o
aA:b0= *_i32(a,uint32(l2)+24)
b1=1
b2=d-b0-20
b3=int32(uint32(b2)>>(uint(b1)%32))
if uint32(ay)<uint32(b3){goto aC
}
b4=ay
aD:b5=b4+b2
az=Fn11479(m,b0,b1,b5,21)
a=m.M
cW=m.ExcPending
if cW!=0{goto b
}
if az==0{f=c
g=d
goto a
}
cX= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=az
b6=20
b7=az+b6
aA=b7+(c-cX)-b6
b8=b7+b5
goto aB
aC:b4=b3
goto aD
F:cd=cc
goto G
}
func Fn5147(m*base.Module,l0 int32,l1 int32){a:=m.M
var aA,b,aB,aC,aD,aE,i,aF,l,n,aG,o,p,q,C,D int32
var E,r,F,s,aH,aI,aJ,aK,aL,aM,G,aN,aO,aP,aQ,aR int32
var aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7 int32
var a8,a9,ba,bb,bc,bd,H,be,bf,bg,bh,I,bi,bj,J,bk int32
var bl,K,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz int32
var bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,L,bM,bN,bO int32
var bP,bQ,t,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,N int32
var O,b3,b4,b5,b6,P,Q,b7,j,R,b8,b9,ca,cb,S,T int32
var cc,U,cd,V,W,ce,cf,cg,ch,X,Y,ci,e,Z,cj,ck int32
var aa,cl,cm,ab,ac,cn,co,ad,u,cp,cq,ae,af,v,cr,cs int32
var ag,ct,cu,cv,cw,cx,cy,cz,cA,ah,cB,w,x,cC,ai,f int32
var cD,d,cE,cF,k,cG,g,h,cH,aj,cI,ak,cJ,cK,cL,al int32
var cM,y,cN,z,cO,am,cP,cQ,cR,cS,cT,cU,cV,cW,cX,an int32
var cY,A,ao,cZ,B,c,c0,c1,c2,c3,ap,aq,ar,as,at,c4 int32
var c5,c6,c7,c8,c9 int32
var da,db,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,au,do int64
var av,dp,dq,dr,aw,ds,dt,du,dv,dw,dx,dy,dz,ax int64
var ay,az float64
_=cW
aA=m.G0
b=aA-80
m.G0=b
aB=1
*_u8(a,uint32(b)+15)=uint8(aB)
aC= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
aD=Fn11538(m,aC,9136266,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[24]))
if i==0{goto c
}
aF=int32(*_u8(a,uint32(i)))
if aF==0{goto c
}
l=Fn37997(m,i)
a=m.M
n= *(*int32)(unsafe.Add(a,_consts[25]))
if n==0{goto d
}
aG=Fn37997(m,n)
a=m.M
if uint32(aG)<uint32(l){goto d
}
o=0
if l==o{s=o
goto e
}
p=n
q=i
C=l
h:D=int32(*_u8(a,uint32(p)))
E=int32(*_u8(a,uint32(q)))
if D==E{goto i
}
s=D-E
e:if s==0{goto c
}
d:Fn13870(m,2,8874591,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+80
return
a:return
c:aI=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
if aI==0{goto j
}
aJ=Fn13254(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l1))=aJ
*_i32(a,uint32(l1)+8)=775
aL=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
Fn11552(m,l1,9066005,15,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[28]))
if G!=0{goto k
}
l:aO=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if aO==1{goto m
}
aQ= *(*int32)(unsafe.Add(a,_consts[30]))
aR=int32(*_u8(a,uint32(aQ)+16))
Fn11552(m,l1,8793889,10,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *(*int32)(unsafe.Add(a,_consts[31]))
aU=int32(*_u8(a,uint32(aT)+105))
Fn11552(m,l1,8858645,15,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[31]))
aX=int32(*_u8(a,uint32(aW)+113))
Fn11552(m,l1,8544447,19,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn13254(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=aZ
da= *(*int64)(unsafe.Add(a,_consts[32]))
a1= *(*int32)(unsafe.Add(a,_consts[30]))
a2= *_i32(a,uint32(a1)+8)
a3= *(*int32)(unsafe.Add(a,_consts[30]))
db=int64(*_u32(a,uint32(a3)+12))
Fn11550(m,b+48,8401939,11,da-(base.I64_extend_i32_u(a2)+db))
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *(*int32)(unsafe.Add(a,_consts[30]))
a6= *_i32(a,uint32(a5)+8)
Fn11550(m,b+48,8401913,11,base.I64_extend_i32_u(a6))
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *(*int32)(unsafe.Add(a,_consts[30]))
dc=int64(*_u32(a,uint32(a8)+12))
Fn11550(m,b+48,8401925,13,dc)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[30]))
bb= *_i32(a,uint32(ba)+12)
dd= *(*int64)(unsafe.Add(a,_consts[32]))
Fn11553(m,b+48,8963631,25,base.F64_mul(base.F64_div(base.F64_convert_i32_u(bb),base.F64_convert_i64_s(dd)),float64(100)))
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn11557(m,l1,8963726,12,b+48)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[31]))
be= *_i32(a,uint32(H)+152)
if be==0{goto f
}
bf= *_i32(a,uint32(H)+160)
if bf==0{goto f
}
bg=Fn13254(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(b)+72)=775
*_i32(a,uint32(b)+64)=bg
I= *(*int32)(unsafe.Add(a,_consts[31]))
bi= *_i32(a,uint32(I)+160)
Fn11550(m,b- -64,8870058,11,base.I64_extend_i32_s(bi-I-168))
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[31]))
bk= *_i32(a,uint32(J)+156)
Fn11550(m,b- -64,8401939,11,base.I64_extend_i32_s(bk-J-168))
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[31]))
bm= *_i32(a,uint32(K)+160)
bn= *_i32(a,uint32(K)+156)
Fn11550(m,b- -64,8401913,11,base.I64_extend_i32_s(bm-bn))
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *(*int32)(unsafe.Add(a,_consts[31]))
de=int64(*_u32(a,uint32(bp)+148))
Fn11550(m,b- -64,8575859,17,de)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn11557(m,l1,8963756,22,b- -64)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
f:bs=Fn13254(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=bs
bu= *(*int32)(unsafe.Add(a,_consts[31]))
df=int64(*_u32(a,uint32(bu)+64))
Fn11550(m,b+32,8534478,18,df)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *(*int32)(unsafe.Add(a,_consts[31]))
dg=int64(*_u32(a,uint32(bw)+56))
Fn11550(m,b+32,8527899,15,dg)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *(*int32)(unsafe.Add(a,_consts[31]))
dh=int64(*_u32(a,uint32(by)+60))
Fn11550(m,b+32,8527883,15,dh)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *(*int32)(unsafe.Add(a,_consts[31]))
di= *_i64(a,uint32(bA))
Fn11550(m,b+32,8540906,4,di)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *(*int32)(unsafe.Add(a,_consts[31]))
dj= *_i64(a,uint32(bC)+80)
Fn11550(m,b+32,8929942,10,dj)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *(*int32)(unsafe.Add(a,_consts[31]))
dk= *_i64(a,uint32(bE)+88)
Fn11550(m,b+32,8929935,17,dk)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *(*int32)(unsafe.Add(a,_consts[31]))
dl= *_i64(a,uint32(bG)+24)
Fn11550(m,b+32,8534066,12,dl)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *(*int32)(unsafe.Add(a,_consts[31]))
dm= *_i64(a,uint32(bI)+32)
Fn11550(m,b+32,8534095,13,dm)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *(*int32)(unsafe.Add(a,_consts[31]))
dn= *_i64(a,uint32(bK)+40)
Fn11550(m,b+32,8534079,15,dn)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[31]))
au= *_i64(a,uint32(L)+8)
bM= *(*int32)(unsafe.Add(a,_consts[30]))
bN=int32(*_u8(a,uint32(bM)+16))
if bN!=0{goto n
}
do= *_i64(a,uint32(L)+16)
av=au-do
o:Fn11550(m,b+32,8586717,6,av)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *(*int32)(unsafe.Add(a,_consts[31]))
dp= *_i64(a,uint32(bP)+16)
Fn11550(m,b+32,8586672,16,dp)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[31]))
dq= *_i64(a,uint32(t)+8)
dr= *_i64(a,uint32(t))
aw=dq+dr
if aw!=0{goto p
}
Fn11553(m,b+32,8700284,20,float64(0))
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
az=float64(0)
q:Fn11553(m,b+32,8892948,16,az)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn11557(m,l1,8600759,18,b+32)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *(*int32)(unsafe.Add(a,_consts[31]))
bX= *_i32(a,uint32(bW)+116)
if bX!=0{goto r
}
s:cv=int32(*_u8(a,uint32(b)+15))
if cv!=1{goto b
}
cw=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if cw!=1{goto b
}
cx=Fn5240(m)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx!=0{goto b
}
cz=Fn13254(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=cz
ah= *(*int32)(unsafe.Add(a,_consts[31]))
cB= *_i32(a,uint32(ah)+60)
if cB!=0{goto t
}
u:B=m.G0
c=B+ -64
m.G0=c
c0=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if c0!=0{goto g
}
ax=1
*_i64(a,uint32(c)+48)=ax
*_i64(a,uint32(c)+40)=ax
*_i32(a,uint32(c)+32)=2
*_i32(a,uint32(c)+16)=B+ -32
c1= *(*int32)(unsafe.Add(a,_consts[34]))
c2=Fn14043(m,c1,8,B+-48)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if c2!= -1{goto g
}
ap= *(*int32)(unsafe.Add(a,_consts[35]))
aq= *(*int32)(unsafe.Add(a,_consts[36]))
if aq==0{goto v
}
as=aq
w:if uint32(ap)<=76{goto x
}
at=0
y:c4=int32(*_u16(a,uint32(at<<1)+uint32(_consts[37])))
c5= *_i32(a,uint32(as)+20)
c6=Fn37851(m,c4+26781896,c5)
a=m.M
*_i32(a,uint32(c))=c6
c7= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(c)+4)=c7
Fn5134(m,4,9536993,c)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
g:m.G0=c- -64
Fn11557(m,l1,8534519,7,b+16)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto b
i:r=1
F=C-r
if F!=0{p=p+r
q=q+r
C=F
goto h
}
s=o
goto e
j: *_i32(a,uint32(l1)+8)=2
goto b
k:Fn11555(m,l1,8958408,10,G)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto l
m:Fn11552(m,l1,8407579,15,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
n:av=au
goto o
p:ds= *_i64(a,uint32(t)+16)
ay=base.F64_convert_i64_s(aw)
Fn11553(m,b+32,8700284,20,base.F64_mul(base.F64_div(base.F64_convert_i64_u(ds),ay),float64(100)))
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *(*int32)(unsafe.Add(a,_consts[31]))
dt= *_i64(a,uint32(bS))
az=base.F64_mul(base.F64_div(base.F64_convert_i64_u(dt),ay),float64(100))
goto q
r:bY=Fn13254(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=bY
b0= *(*int32)(unsafe.Add(a,_consts[31]))
b1= *_i32(a,uint32(b0)+116)
du=int64(*_u32(a,uint32(b1)+344))
Fn11550(m,b+32,8714995,18,du)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[31]))
O= *_i32(a,uint32(N)+116)
b3= *_i32(a,uint32(O)+184)
if b3!=0{goto z
}
V=N
W=O
A:ce= *_i32(a,uint32(W)+240)
if ce!=0{goto B
}
ad=V
C:u= *_i32(a,uint32(ad)+120)
if u!=0{goto D
}
E:Fn11557(m,l1,8600778,18,b+32)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto s
z:b4=Fn13254(m)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=b4
b6= *(*int32)(unsafe.Add(a,_consts[31]))
P= *_i32(a,uint32(b6)+116)
Q= *_i32(a,uint32(P)+180)
if Q!=0{goto F
}
G:Fn11557(m,b+32,8562783,9,b+16)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[31]))
cd= *_i32(a,uint32(U)+116)
V=U
W=cd
goto A
F:b7= *_i32(a,uint32(P)+176)
j=b7
R=Q<<5
H:b8=int32(*_u8(a,uint32(j+8)))
if b8!=0{goto I
}
J:S=32
T=R-S
if T!=0{j=j+S
R=T
goto H
}
goto G
I:b9= *_i32(a,uint32(j))
ca= *_i32(a,uint32(b9)+8)
Fn11570(m,b+16,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto J
B:cf=Fn13254(m)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=cf
ch= *(*int32)(unsafe.Add(a,_consts[31]))
X= *_i32(a,uint32(ch)+116)
Y= *_i32(a,uint32(X)+236)
if Y!=0{goto K
}
L:Fn11557(m,b+32,8587243,7,b+16)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *(*int32)(unsafe.Add(a,_consts[31]))
ad=co
goto C
K:ci= *_i32(a,uint32(X)+232)
e=ci
Z=Y<<5
M:cj=int32(*_u8(a,uint32(e+8)))
switch cj{case 0:goto N
default:case 14:goto O
}
ck= *_i32(a,uint32(e))
aa=ck+4
P:cl= *_i32(a,uint32(aa))
Fn11570(m,b+16,cl)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
N:ab=32
ac=Z-ab
if ac!=0{e=e+ab
Z=ac
goto M
}
goto L
O:aa=e+24
goto P
D:cp=Fn13254(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=cp
ae= *_i32(a,uint32(u))
if ae!=0{goto Q
}
R:Fn11557(m,b+32,8534519,7,b+16)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto E
Q:af=ae
v=u+4
S:cr= *_i32(a,uint32(af))
Fn11570(m,b+16,cr)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ag= *_i32(a,uint32(v))
if ag!=0{af=ag
v=v+4
goto S
}
goto R
t:w=ah
x=0
T:cC= *_i32(a,uint32(w)+48)
ai= *_i32(a,uint32(cC+x<<2))
if ai!=0{goto U
}
A=w
V:ao=x+1
cZ= *_i32(a,uint32(A)+60)
if uint32(ao)<uint32(cZ){w=A
x=ao
goto T
}
goto u
U:f=ai
W:cD=int32(*_u8(a,uint32(f)+20))
if cD==0{goto X
}
Y:an= *_i32(a,uint32(f)+12)
if an!=0{f=an
goto W
}
cY= *(*int32)(unsafe.Add(a,_consts[31]))
A=cY
goto V
X:d= *_i32(a,uint32(f)+16)
cE=Fn13254(m)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(b)+72)=775
*_i32(a,uint32(b)+64)=cE
k= *_i32(a,uint32(d))
cG=int32(*_u8(a,uint32(k)+4))
if cG&64!=0{goto Z
}
g= *_i32(a,uint32(k)+16)
h=Fn11462(m,(g+28)&-8)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
aj=h+20
if g!=0{goto aa
}
ab:cI=0
*_u8(a,uint32(g+aj))=uint8(cI)
ak=h
ac:Fn11554(m,b- -64,8827130,9,ak)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
dv= *_i64(a,uint32(d)+336)
Fn11550(m,b- -64,8540906,4,dv)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
dw=int64(*_u32(a,uint32(d)+344))
Fn11550(m,b- -64,8714995,18,dw)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
al=d+328
cM=Fn37817(m,al,28255244)
a=m.M
y=Fn37809(m,cM)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
z=Fn37997(m,y)
a=m.M
if z!=0{goto ad
}
am=0
ae:Fn11556(m,b- -64,9045870,9,y,am)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
dx= *_i64(a,uint32(al))
Fn11550(m,b- -64,8691258,19,dx)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if cR==1{goto af
}
ag:dz= *_i64(a,uint32(d)+352)
Fn11550(m,b- -64,8896630,10,dz)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *_i32(a,uint32(b)+16)
cV= *_i32(a,uint32(f)+8)
cW=Fn13286(m,cU,cV,b- -64)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto Y
Z:ak=k
goto ac
aa:base.MemoryCopy(m,aj,k+20,g)
goto ab
ad:cO=int32(*_u8(a,uint32(y+z-1)))
am=z-base.B2i32(cO==10)
goto ae
af:dy= *_i64(a,uint32(d)+288)
Fn11550(m,b- -64,8691486,9,dy)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto ag
v:ar=28255024
*(*int32)(unsafe.Add(a,_consts[36]))=ar
as=ar
goto w
x:at=ap
goto y
}
func Fn5582(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ay,bW,b,az,aA,bX,v,bY,aB,aC,bZ,aD,b0,w,aE,b1 int32
var aF,x,R,S,b2,aG,b3,b4,aH,aI,aJ,T,U,V,W,b5 int32
var X,aK,Y,b6,p,b7,b8,aL,b9,aM,y,aN,aO,ca,cb,aP int32
var z,cc,cd,ce,aQ,cf,aR,aS,q,aT,A,cg,ch,ci,cj,aU int32
var ck,Z,aV,cl,aa,cm,ab,cn,co,aW,ac,cp,ad,ae,aX,B int32
var cq,cr,cs,aY,ct,aZ,a0,a1,a2,cu,cv,g,af,cw,a3,ag int32
var a4,C,D,a5,cx,cy,a6,ah,a7,ai,E,cz,cA,c,cB,cC int32
var a8,cD,cE,aj,j,cF,cG,cH,a9,cI,ba,bb,cJ,cK,cL,cM int32
var cN,cO,d,cP,cQ,cR,cS,bc,cT,bd,cU,cV,be,cW,cX,cY int32
var cZ,c0,c1,c2,c3,bf,c4,bg,bh,bi,c5,c6,c7,F,c8,bj int32
var bk,c9,da,db,dc,r,ak,bl,G,dd,de,df,al,dg,dh,di int32
var dj,H,dk,dl,dm,I,bm,J,dn,do,dp,dq,dr,h,am,ds int32
var bn,an,bo,K,L,bp,dt,du,bq,ao,br,ap,i,aq,dv,k int32
var dw,bs,dx,dy,dz,ar,dA,bt,dB,dC,dD,e,dE,dF,bu,dG int32
var dH,as,l,dI,dJ,dK,bv,dL,bw,dM,f,dN,dO,bx,dP,dQ int32
var at,n,dR,dS,dT,by,dU,bz,dV,au,dW,dX,dY,N,bA,s int32
var dZ,d0,bB,d1,d2,d3,O,bC,d4,d5,av,d6,o,d7,bD,d8 int32
var d9,ea,t,eb,ec,bE,ed,ee,u,ef,eg,bF,eh int32
var bG,ei,bH,bI,P,bJ,bK,Q,bL,bM,bN,ej,ek,aw,el,bO int64
var bP,bQ,bR,em,bS,en,bT,eo,ep,ax,eq,bU,bV,er int64
var es float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=b7,cd,ch,cr,cv,cN,cO,db,dl,dr,dX,d1,d3,ej,eo
ay=0
bG=0
bW=m.G0
b=bW-144
m.G0=b
*_i64(a,uint32(b)+104)=bG
*_i64(a,uint32(b)+96)=bG
az= *_i32(a,uint32(l0)+28)
if uint32(az-3)<=4294967293{goto F
}
v=l0+48
bY=int32(*_u8(a,uint32(l0)+56))
if bY!=6{goto G
}
aD= *_i32(a,uint32(v))
if aD!=0{w=aD
goto m
}
b0= *_i32(a,16)
aF=0
x=b0
H:R=5
if az==1{p=R
goto d
}
S=l0- -64
b2=int32(*_u8(a,uint32(l0)+72))
if b2==4{goto I
}
aG=2
b3=Fn11526(m,S,b+96,aG)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3!=0{goto J
}
aH=9
aI=S
aJ=aG
K:T=aH
U=aI
V=aJ
W=0
n:Fn11503(m,T,V,0,W,U)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
c:m.G0=b+144
return
o:aO=aM+aN
ca=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
*_u8(a,uint32(aO)+24)=uint8(ca)
cb= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(aO)+20)=cb
aP= *_i32(a,uint32(b)+104)
*_i32(a,uint32(aP)+16)=y
z=y+x
cc= *_i32(a,uint32(b)+108)
if uint32(cc)<=uint32(z){goto L
}
aR=y
aS=aP
M:q=aF+20
if x!=0{goto N
}
O:aT= *_i32(a,uint32(b)+104)
*_i32(a,uint32(aT)+16)=z
A=z+1
cg= *_i32(a,uint32(b)+108)
if uint32(cg)<=uint32(A){goto P
}
aU=aT
Q:ck=95
*_u8(a,uint32(A+aU+19))=uint8(ck)
Z= *_i32(a,uint32(b)+104)
*_i32(a,uint32(Z)+16)=A
bH= *_i64(a,uint32(b)+96)
bI=bH& -3
aV=b+143
if bH<0{goto R
}
co=0
*_u8(a,uint32(b)+143)=uint8(co)
aW=aV
Q=bI
S:ac=aW-1
bL=10
bM=base.I64_div_u_s(Q,bL)
cp=base.I32_wrap_i64(Q-bM*bL)|48
*_u8(a,uint32(ac))=uint8(cp)
if 9<uint64(Q){aW=ac
Q=bM
goto S
}
ad=ac
T:ae=aV-ad
aX= *_i32(a,uint32(Z)+16)
B=ae+aX
cq= *_i32(a,uint32(b)+108)
if uint32(cq)<=uint32(B){goto U
}
aZ=Z
a0=aX
V:if ae!=0{goto W
}
X:a1= *_i32(a,uint32(b)+104)
*_i32(a,uint32(a1)+16)=B
a2=0
*_u8(a,uint32(a1+B)+20)=uint8(a2)
if l2==a2{goto p
}
cu=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if cu&1==0{goto p
}
cv=28089568
g= *_i32(a,uint32(b)+104)
bN= *_i64(a,uint32(g)+8)
if bN==0{goto Y
}
aw=bN
Z:af= *(*int32)(unsafe.Add(a,_consts[42]))
cw= *(*int32)(unsafe.Add(a,_consts[43]))
a3= *_i32(a,uint32(af+(cw|base.I32_wrap_i64(aw))<<2))
if a3== -1{goto aa
}
ag=a3+af
a4= *_i32(a,uint32(ag)+24)
if a4==g{ai=ag
goto q
}
C=ag
D=a4
ab:el= *_i64(a,uint32(C)+16)
if el!=aw{goto f
}
if D==0{goto f
}
a5= *_i32(a,uint32(D)+16)
cx= *_i32(a,uint32(g)+16)
if a5!=cx{goto f
}
cy=Fn37983(m,D+20,g+20,a5)
a=m.M
if cy==0{ai=C
goto q
}
f:a6= *_i32(a,uint32(C)+12)
if a6== -1{goto ac
}
ah=a6+af
a7= *_i32(a,uint32(ah)+24)
if a7!=g{C=ah
D=a7
goto ab
}
ai=ah
q:E=ai
r:if E==0{goto ad
}
d= *_i32(a,uint32(E))
cP= *_i32(a,uint32(d)+16)
cQ= *(*int32)(unsafe.Add(a,_consts[44]))
if cP!=cQ{goto b
}
cR=int32(*_u8(a,uint32(b)+96))
if cR&2!=0{goto ae
}
af:cZ=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if cZ&1!=0{goto ag
}
ah:bf= *_i32(a,uint32(d)+20)
if bf==0{goto ai
}
c4= *_i32(a,uint32(bf)+256)
bg=c4
aj:if bg!=1{goto s
}
bh= *_i32(a,uint32(d)+20)
if bh==0{goto ak
}
Fn36614(m,bh)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7= *_i32(a,uint32(d)+20)
F=c7
al:if F!=0{goto am
}
an:bk=0
Fn10898(m,bk,2,8519118,bk)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da= *_i32(a,uint32(b)+104)
db=Fn13309(m,28089568,da)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
b:u= *_i32(a,uint32(b)+104)
if u==0{goto g
}
ef=int32(*_u8(a,uint32(u)+4))
if ef&64!=0{goto g
}
eg= *_i32(a,uint32(u))
bF=eg-1
*_i32(a,uint32(u))=bF
if bF!=0{goto g
}
Fn11415(m,u)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
g: *_i32(a,uint32(l1)+8)=2
goto c
d:b7=Fn13743(m,b+104,p,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aL= *_i32(a,uint32(b)+104)
b9= *_i32(a,uint32(aL)+16)
aM=aL
y=p
aN=b9
goto o
J:X= *_i32(a,uint32(b)+104)
if X==0{p=R
goto d
}
aK= *_i32(a,uint32(X)+16)
Y=aK+5
b6= *_i32(a,uint32(b)+108)
if uint32(Y)<uint32(b6){aM=X
y=Y
aN=aK
goto o
}
p=Y
goto d
F:aA=1
Fn11502(m,aA,2)
a=m.M
bX=m.ExcPending
if bX==0{aH=aA
aI=ay
aJ=ay
goto K
}
a:return
m:aE= *_i32(a,uint32(w)+16)
b1=Fn37997(m,w+20)
a=m.M
if aE==b1{aF=w
x=aE
goto H
}
T=9
U=v
V=1
W=16
goto n
G:aB=1
aC=Fn11520(m,v,aB)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if aC!=0{w=aC
goto m
}
T=9
U=v
V=aB
W=16
goto n
I:ei= *_i64(a,uint32(S))
*_i64(a,uint32(b)+96)=ei
p=R
goto d
L:cd=Fn13743(m,b+104,z,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aQ= *_i32(a,uint32(b)+104)
cf= *_i32(a,uint32(aQ)+16)
aR=cf
aS=aQ
goto M
N:base.MemoryCopy(m,aR+aS+20,q,x)
goto O
P:ch=Fn13743(m,b+104,A,0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(b)+104)
aU=cj
goto Q
R:cl=0
*_u8(a,uint32(b)+143)=uint8(cl)
aa=b+142
P=0-bI
ao:bJ=10
bK=base.I64_div_u_s(P,bJ)
cm=base.I32_wrap_i64(P-bK*bJ)|48
*_u8(a,uint32(aa))=uint8(cm)
ab=aa-1
if 9<uint64(P){aa=ab
P=bK
goto ao
}
cn=45
*_u8(a,uint32(ab))=uint8(cn)
ad=ab
goto T
U:cr=Fn13743(m,b+104,B,0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aY= *_i32(a,uint32(b)+104)
ct= *_i32(a,uint32(aY)+16)
aZ=aY
a0=ct
goto V
W:base.MemoryCopy(m,aZ+a0+20,ad,ae)
goto X
ap:Fn11415(m,j)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
goto b
h:t= *_i32(a,uint32(b)+104)
if t==0{goto c
}
eb=int32(*_u8(a,uint32(t)+4))
if eb&64!=0{goto c
}
ec= *_i32(a,uint32(t))
bE=ec-1
*_i32(a,uint32(t))=bE
if bE!=0{goto c
}
Fn11415(m,t)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
goto c
t:d4=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
if d4!=0{goto i
}
d5=int32(*_u8(a,uint32(l1)+8))
if d5!=8{goto i
}
if O==0{goto i
}
*_i32(a,uint32(O)+240)=bC
*_i32(a,uint32(O)+236)=4192
i:av= *_i32(a,uint32(l1))
d6= *_i32(a,uint32(av))
*_i32(a,uint32(av))=d6+1
o= *(*int32)(unsafe.Add(a,_consts[47]))
if o==0{goto e
}
d7= *_i32(a,uint32(o))
bD=d7-1
*_i32(a,uint32(o))=bD
if bD==0{goto aq
}
d9= *_i32(a,uint32(o)+4)
if d9&-1008!=0{goto e
}
Fn13207(m,o)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
e: *(*int32)(unsafe.Add(a,_consts[47]))=av
goto h
p:dq=int32(*_u8(a,uint32(b)+96))
if dq&2!=0{goto u
}
dr=27991944
h= *_i32(a,uint32(b)+104)
bT= *_i64(a,uint32(h)+8)
if bT==0{goto ar
}
ax=bT
as:am= *(*int32)(unsafe.Add(a,_consts[48]))
ds= *(*int32)(unsafe.Add(a,_consts[49]))
bn= *_i32(a,uint32(am+(ds|base.I32_wrap_i64(ax))<<2))
if bn== -1{goto at
}
an=bn+am
bo= *_i32(a,uint32(an)+24)
if bo==h{ap=an
goto v
}
K=an
L=bo
au:eq= *_i64(a,uint32(K)+16)
if eq!=ax{goto j
}
if L==0{goto j
}
bp= *_i32(a,uint32(L)+16)
dt= *_i32(a,uint32(h)+16)
if bp!=dt{goto j
}
du=Fn37983(m,L+20,h+20,bp)
a=m.M
if du==0{ap=K
goto v
}
j:bq= *_i32(a,uint32(K)+12)
if bq== -1{goto av
}
ao=bq+am
br= *_i32(a,uint32(ao)+24)
if br!=h{K=ao
L=br
goto au
}
ap=ao
v:i=ap
w:if i==0{goto u
}
aq= *_i32(a,uint32(i))
dv= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=dv+1
k= *(*int32)(unsafe.Add(a,_consts[47]))
if k==0{goto k
}
dw= *_i32(a,uint32(k))
bs=dw-1
*_i32(a,uint32(k))=bs
if bs==0{goto aw
}
dy= *_i32(a,uint32(k)+4)
if dy&-1008!=0{goto k
}
Fn13207(m,k)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
k: *(*int32)(unsafe.Add(a,_consts[47]))=aq
ar= *_i32(a,uint32(i))
dA= *_i32(a,uint32(i)+4)
bt= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l1)+8)=bt
*_i32(a,uint32(l1)+4)=dA
*_i32(a,uint32(l1))=ar
if bt&65280==0{goto h
}
dB= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=dB+1
goto h
l:dk= *(*int32)(unsafe.Add(a,_consts[50]))
dl=Fn11547(m,l1,dk)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
I= *_i32(a,uint32(l1))
bm=I-16
*_i32(a,uint32(bm))=H
J= *_i32(a,uint32(b)+104)
dn=int32(*_u8(a,uint32(J)+4))
if dn&64==0{goto ax
}
ay:dp=1
*_u8(a,uint32(I-4))=uint8(dp)
*_i32(a,uint32(I-8))=0
*_i32(a,uint32(I-12))=J
O=H
bC=bm
goto t
Y:ej=Fn13772(m,g)
a=m.M
ek= *_i64(a,uint32(g)+8)
aw=ek
goto Z
aa:E=0
goto r
ac:E=0
goto r
ad:bO= *(*int64)(unsafe.Add(a,_consts[51]))
if bO== -1{goto x
}
bP= *(*int64)(unsafe.Add(a,_consts[52]))
if bP<bO{goto x
}
*_i64(a,uint32(b)+32)=bP
Fn10898(m,0,2,9531743,b+32)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto b
x:bQ= *(*int64)(unsafe.Add(a,_consts[53]))
if bQ== -1{goto y
}
bR= *(*int64)(unsafe.Add(a,_consts[54]))
if bR<bQ{goto y
}
*_i64(a,uint32(b)+16)=bR
Fn10898(m,0,2,9531681,b+16)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto b
y:c=Fn36602(m,q)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if c!=0{goto az
}
aA:if c==0{goto aB
}
cD= *_i32(a,uint32(c)+892)
if cD==0{goto aC
}
cE= *_i32(a,uint32(c)+884)
aj=cE
z:j=Fn5583(m,aj)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if c!=0{goto aD
}
aE: *_i32(a,uint32(b))=j
Fn10898(m,0,2,9204844,b)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
a9= *_i32(a,uint32(j)+4)
if a9&64!=0{goto b
}
cI= *_i32(a,uint32(j))
ba=cI-1
*_i32(a,uint32(j))=ba
if ba!=0{goto b
}
if a9&128==0{goto ap
}
Fn38023(m,j)
a=m.M
goto b
aF:bb= *_i32(a,uint32(b)+104)
cJ= *_i32(a,uint32(bb)+16)
cK= *(*int32)(unsafe.Add(a,_consts[44]))
cL=Fn13514(m,bb+20,cJ,c,cK)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL==0{goto b
}
cN=27991736
em= *(*int64)(unsafe.Add(a,_consts[52]))
bS=1
*(*int64)(unsafe.Add(a,_consts[52]))=em+bS
cO=27991744
en= *(*int64)(unsafe.Add(a,_consts[54]))
*(*int64)(unsafe.Add(a,_consts[54]))=en+bS
H=c
goto l
az:if c==0{goto aG
}
cC= *_i32(a,uint32(c)+256)
a8=cC
aH:if a8!=1{goto aF
}
goto aA
aG:a8=1
goto aH
aB:aj=9775526
goto z
aC:aj=9722635
goto z
aD:Fn36601(m,c)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto aE
ae:cS= *_i32(a,uint32(d)+20)
bc=Fn36648(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if bc!=0{goto aI
}
aJ:cX= *_i32(a,uint32(d)+20)
Fn36614(m,cX)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto af
aI:bd=bc
aK:Fn36628(m,bd)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV= *_i32(a,uint32(d)+20)
be=Fn36648(m,cV)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if be!=0{bd=be
goto aK
}
goto aJ
ag:c0= *_i32(a,uint32(d)+20)
c1=Fn36649(m,c0,9425892)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Fn36628(m,c1)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto ah
s:r= *_i32(a,uint32(d)+20)
ak=0
if r==ak{al=ak
goto A
}
bl=r+740
aL:G= *_i32(a,uint32(bl))
if G==0{al=ak
goto A
}
dd= *_i32(a,uint32(G)+4)
de=Fn37990(m,dd,8740420)
a=m.M
if de!=0{bl=G
goto aL
}
df= *_i32(a,uint32(G)+8)
al=df
A:es=Fn13787(m,al,0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if base.F64_ge(es,float64(7.2))==0{H=r
goto l
}
dh=Fn36649(m,r,9359320)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
Fn36628(m,dh)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
H=r
goto l
ai:bg=1
goto aj
ak:bi=Fn36602(m,q)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(d)+20)=bi
F=bi
goto al
am:if F==0{goto aM
}
c8= *_i32(a,uint32(F)+256)
bj=c8
aN:if bj!=1{goto s
}
goto an
aM:bj=1
goto aN
ax:do= *_i32(a,uint32(J))
*_i32(a,uint32(J))=do+1
goto ay
u:bU= *(*int64)(unsafe.Add(a,_consts[51]))
if bU== -1{goto B
}
bV= *(*int64)(unsafe.Add(a,_consts[52]))
if bV<bU{goto B
}
*_i64(a,uint32(b)+80)=bV
Fn10898(m,0,2,9531743,b+80)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto b
ar:eo=Fn13772(m,h)
a=m.M
ep= *_i64(a,uint32(h)+8)
ax=ep
goto as
at:i=0
goto w
av:i=0
goto w
aw:Fn13596(m,k)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto k
B:dD=int32(*_u8(a,uint32(b)+96))
if dD&4!=0{goto aO
}
f=Fn36602(m,q)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if f!=0{goto aP
}
aQ:if f==0{goto aR
}
dP= *_i32(a,uint32(f)+892)
if dP==0{goto aS
}
dQ= *_i32(a,uint32(f)+884)
at=dQ
C:n=Fn5583(m,at)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if f!=0{goto aT
}
aU: *_i32(a,uint32(b)+48)=n
Fn10898(m,0,2,9204844,b+48)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
by= *_i32(a,uint32(n)+4)
if by&64!=0{goto b
}
dU= *_i32(a,uint32(n))
bz=dU-1
*_i32(a,uint32(n))=bz
if bz!=0{goto b
}
if by&128!=0{goto aV
}
Fn11415(m,n)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
goto b
D:dW= *(*int32)(unsafe.Add(a,_consts[50]))
dX=Fn11547(m,l1,dW)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
N= *_i32(a,uint32(l1))
bA=N-16
*_i32(a,uint32(bA))=au
s= *_i32(a,uint32(b)+104)
dZ=int32(*_u8(a,uint32(s)+4))
if dZ&64==0{goto aW
}
aX:bB=0
*_u8(a,uint32(N-4))=uint8(bB)
*_i32(a,uint32(N-8))=bB
*_i32(a,uint32(N-12))=s
d1=Fn13286(m,27991944,s,l1)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
d3=27991736
er= *(*int64)(unsafe.Add(a,_consts[52]))
*(*int64)(unsafe.Add(a,_consts[52]))=er+1
O=au
bC=bA
goto t
aO:e=Fn36603(m,q)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if e!=0{goto aY
}
aZ:if e==0{goto a0
}
dG= *_i32(a,uint32(e)+892)
if dG==0{goto a1
}
dH= *_i32(a,uint32(e)+884)
as=dH
E:l=Fn5583(m,as)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if e!=0{goto a2
}
a3: *_i32(a,uint32(b)+64)=l
Fn10898(m,0,2,9204844,b- -64)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
bv= *_i32(a,uint32(l)+4)
if bv&64!=0{goto b
}
dL= *_i32(a,uint32(l))
bw=dL-1
*_i32(a,uint32(l))=bw
if bw!=0{goto b
}
if bv&128!=0{goto a4
}
Fn11415(m,l)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto b
aY:if e==0{goto a5
}
dF= *_i32(a,uint32(e)+256)
bu=dF
a6:if bu!=1{au=e
goto D
}
goto aZ
a5:bu=1
goto a6
a0:as=9775526
goto E
a1:as=9722635
goto E
a2:Fn36601(m,e)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
goto a3
a4:Fn38023(m,l)
a=m.M
goto b
aP:if f==0{goto a7
}
dO= *_i32(a,uint32(f)+256)
bx=dO
a8:if bx!=1{au=f
goto D
}
goto aQ
a7:bx=1
goto a8
aR:at=9775526
goto C
aS:at=9722635
goto C
aT:Fn36601(m,f)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto aU
aV:Fn38023(m,n)
a=m.M
goto b
aW:d0= *_i32(a,uint32(s))
*_i32(a,uint32(s))=d0+1
goto aX
aq:Fn13596(m,o)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto e
goto e
}
func Fn7531(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c1,c2,c3,b,l,a0,a1,c4,c,a2,I,c5,c6,a3,c7,c8 int32
var af,c9,da,db,x,a4,dc,dd,s,de,a5,df,dg,J,ag,dh int32
var di,a6,dj,ah,dk,dl,a7,y,dm,dn,a8,do,a9,ba,t,dp int32
var dq,dr,ds,bb,dt,bc,bd,be,ai,aj,du,bf,bg,bh,K,bi int32
var bj,bk,bl,dv,u,dw,bm,bn,ak,bo,bp,dx,dy,bq,dz,al int32
var br,am,bs,bt,bu,bv,bw,n,an,dA,bx,ao,by,L,N,bz int32
var dB,dC,bA,ap,bB,aq,O,dD,z,A,dE,dF,bC,dG,e,dH int32
var bD,dI,dJ,bE,dK,bF,dL,bG,bH,P,dM,bI,ar,Q,dN,bJ int32
var dO,R,as,bK,bL,dP,dQ,bM,d,dR,dS,S,bN,dT,dU,T int32
var dV,bO,dW,dX,at,dY,dZ,d0,bP,d1,d2,d3,d4,d5,d6,B int32
var d7,d8,bQ,d9,ea,bR,C,eb,ec,bS,ed,bT,ee,ef,eg,eh int32
var ei,ej,D,ek,el,bU,em,au,bV,en,eo,av,ep,eq,er,es int32
var aw,bW,et,eu,ax,ev,ew,ex,ey,ez,bX,eA,bY,eB,eC,eD int32
var eE,eF,ay,bZ,eG,eH,eI,b0,o,b1,eJ,eK,U,b2,b3,b4 int32
var eL,b5,b6,b7,p,b8,eM,b9,ca,cb,az,aA,cc,eN,cd,eO int32
var ce,aB,cf,cg,ch,aC,aD,eP,E,ci,eQ,cj,V,aE,ck,eR int32
var eS,W,cl,eT,X,eU,aF,eV,aG,aH,aI,cm,cn,co,aJ,cp int32
var aK,eW,eX,cq,q,cr,cs,f,h,i,eY,ct,eZ,e0,cu,e1 int32
var cv,e2,cw,cx,Y,e3,cy,aL,Z,e4,cz,e5,g,cA,e6,e7 int32
var aM,cB,cC,F,e8,e9,cD,fa,cE,v,fb,fc,fd,fe,cF,ff int32
var cG,aN,aO,aP,fg,cH,aQ,cI,fh,fi,cJ,fj,cK,aR,aS,cL int32
var cM,cN,cO,cP,r,aT,fk,cQ,aU,cR,aa,ab,cS,fl,fm,cT int32
var aV,cU,aW,ac,fn,aX,G,fo,fp,cV,fq,cW,w,cX,j,fr int32
var fs,ft,fu,fv,fw,fx,fy,fz,H,fA,fB,cY,fC,k int32
var cZ,fD,fE,aY,fF,ad,fG,fH,ae,fI,fJ,c0,fK,fL,aZ,fM int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_=dm,dq,dx,dH,d5,eb,ei,eY,e8,fc,fh,fy,fD,fK
c1=m.G0
c2=m.G4
if c1-c2<65536{goto E
}
c3=m.G0
b=c3-16
m.G0=b
l=1
if l1==0{goto F
}
a0=int32(*_u8(a,uint32(l1)+8))
if a0==10{goto G
}
c=l1
a2=a0
H:if a2&255!=8{f=l0
h=c
i=l
goto c
}
I= *_i32(a,uint32(c))
c5= *_i32(a,uint32(I)+16)
c6= *(*int32)(unsafe.Add(a,_consts[55]))
if c5==c6{goto I
}
if l4==0{f=l0
h=c
i=l
goto c
}
eA= *(*int32)(unsafe.Add(a,_consts[56]))
if eA==0{f=l0
h=c
i=l
goto c
}
bY= *_i32(a,uint32(c))
eB= *_i32(a,uint32(bY)+20)
eC= *_i32(a,uint32(eB)+56)
eD=m.T0[eC].(func(*base.Module,int32)int32)(m,bY)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
eF=int32(*_u8(a,uint32(eD)+4))
if eF&32!=0{f=l0
h=c
i=l
goto c
}
ay= *(*int32)(unsafe.Add(a,_consts[56]))
bZ= *_i32(a,uint32(ay)+20)
if bZ==0{f=l0
h=c
i=l
goto c
}
eG= *_i32(a,uint32(ay)+16)
eH= *_i32(a,uint32(c))
eI= *_i32(a,uint32(eH)+16)
b0=bZ
o=eG
b1=0
J:eJ=int32(*_u8(a,uint32(ay)+8))
if eJ&4!=0{goto K
}
eK= *_i32(a,uint32(o)+24)
U=eK
b2=o+32
L:b3=int32(*_u8(a,uint32(o)+8))
switch b3{case 0:goto f
default:b5=o
b6=b3
case 10:goto M
}
N:if b6&255!=6{goto f
}
b7= *_i32(a,uint32(eI)+4)
p= *_i32(a,uint32(b7)+16)
b8= *_i32(a,uint32(b5))
eM= *_i32(a,uint32(b8)+16)
if p!=eM{goto f
}
b9=20
ca=b7+b9
cb=b8+b9
if ca==cb{goto O
}
if p==0{goto p
}
az=ca
aA=cb
cc=p
P:eN=int32(*_u8(a,uint32(az)))
cd=int32(*_u8(a,uint32(eN)+uint32(_consts[57])))
eO=int32(*_u8(a,uint32(aA)))
ce=int32(*_u8(a,uint32(eO)+uint32(_consts[57])))
if cd==ce{goto Q
}
aC=cd-ce
q:if aC!=0{goto f
}
if U==0{goto f
}
aD= *(*int32)(unsafe.Add(a,_consts[58]))
if aD==0{goto g
}
eP= *_i32(a,uint32(aD)+80)
E=U+20
ci=Fn7636(m,aD,eP,E)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if ci!=0{q=ci
goto i
}
cj= *(*int32)(unsafe.Add(a,_consts[58]))
if cj==0{goto g
}
V= *_i32(a,uint32(cj)+64)
if V==0{goto g
}
aE=Fn37997(m,E)
a=m.M
ck= *_i32(a,uint32(V)+20)
if ck==0{goto g
}
eR= *_i32(a,uint32(V)+8)
eS= *_i32(a,uint32(V)+16)
W=eS
cl=ck
R:eT=int32(*_u8(a,uint32(W+8)))
if eT==0{goto h
}
X= *_i32(a,uint32(W))
eU=int32(*_u8(a,uint32(E)))
if eU==123{goto S
}
eW= *_i32(a,uint32(X)+4)
eX=Fn37990(m,eW,E)
a=m.M
if eX==0{q=X
goto i
}
h:cq=cl-1
if cq!=0{W=W+(32-eR<<2&16)
cl=cq
goto R
}
g:q=0
i:if q!=0{goto T
}
cr=l0
U:f=cr
h=c
i=base.B2i32(q==0)|base.B2i32(l0==q)|base.B2i32(l2!=2)
c:if f!=0{g=f
goto r
}
eY=27997584
ae=999998
ct=0
eZ=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if eZ&4!=0{goto V
}
cv= *(*int32)(unsafe.Add(a,_consts[60]))
e2= *(*int32)(unsafe.Add(a,_consts[61]))
cw= *_i32(a,uint32(cv+(e2|base.I32_wrap_i64(ae))<<2))
if cw== -1{aL=ct
goto j
}
cx=cw
W:Y=cx+cv
fJ= *_i64(a,uint32(Y)+16)
if fJ!=ae{goto s
}
e3= *_i32(a,uint32(Y)+24)
if e3!=0{goto s
}
Z=Y
t:if Z!=0{goto X
}
cz=0
Fn13870(m,1,8857045,cz)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
g=cz
r:cA=0
e6= *(*int32)(unsafe.Add(a,_consts[62]))
if e6==cA{w=g
goto u
}
e7= *_i32(a,uint32(g)+4)
if e7==0{w=g
goto u
}
*_i64(a,uint32(b)+8)=0
aM= *_i32(a,uint32(g)+8)
if aM==0{goto Y
}
F=Fn37997(m,aM)
a=m.M
e8=Fn13743(m,b+8,F,0)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if F!=0{goto Z
}
aa:cE= *_i32(a,uint32(b)+8)
*_i32(a,uint32(cE)+16)=F
v=F+1
fb= *_i32(a,uint32(b)+12)
if uint32(fb)<=uint32(v){goto ab
}
cF=cE
ac:ff=58
*_u8(a,uint32(v+cF+19))=uint8(ff)
cG= *_i32(a,uint32(b)+8)
*_i32(a,uint32(cG)+16)=v
aN= *_i32(a,uint32(g)+4)
aO=Fn37997(m,aN)
a=m.M
aP=v+aO
fg= *_i32(a,uint32(b)+12)
if uint32(aP)<uint32(fg){cK=v
aR=aO
aS=aP
cL=cG
cM=aN
goto ad
}
cH=aO
aQ=aP
cI=aN
ae:fh=Fn13743(m,b+8,aQ,0)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
cJ= *_i32(a,uint32(b)+8)
fj= *_i32(a,uint32(cJ)+16)
cK=fj
aR=cH
aS=aQ
cL=cJ
cM=cI
ad:if aR!=0{goto af
}
ag:cN=0
cO= *_i32(a,uint32(b)+8)
*_u8(a,uint32(cO+aS)+20)=uint8(cN)
*_i32(a,uint32(cO)+16)=aS
cP= *(*int32)(unsafe.Add(a,_consts[62]))
r= *_i32(a,uint32(b)+8)
c0= *_i64(a,uint32(r)+8)
if c0==0{goto ah
}
aZ=c0
ai:aT= *_i32(a,uint32(cP)+16)
fk= *_i32(a,uint32(cP)+12)
cQ= *_i32(a,uint32(aT+(fk|base.I32_wrap_i64(aZ))<<2))
if cQ== -1{goto aj
}
aU=cQ+aT
cR= *_i32(a,uint32(aU)+24)
if cR==r{aW=aU
goto v
}
aa=aU
ab=cR
ak:fM= *_i64(a,uint32(aa)+16)
if fM!=aZ{goto k
}
if ab==0{goto k
}
cS= *_i32(a,uint32(ab)+16)
fl= *_i32(a,uint32(r)+16)
if cS!=fl{goto k
}
fm=Fn37983(m,ab+20,r+20,cS)
a=m.M
if fm==0{aW=aa
goto v
}
k:cT= *_i32(a,uint32(aa)+12)
if cT== -1{goto al
}
aV=cT+aT
cU= *_i32(a,uint32(aV)+24)
if cU!=r{aa=aV
ab=cU
goto ak
}
aW=aV
v:ac=aW
w:if ac!=0{goto am
}
aX=cN
an:G= *_i32(a,uint32(b)+8)
if G==0{goto l
}
fo=int32(*_u8(a,uint32(G)+4))
if fo&64!=0{goto l
}
fp= *_i32(a,uint32(G))
cV=fp-1
*_i32(a,uint32(G))=cV
if cV!=0{goto l
}
Fn11415(m,G)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
l:if aX!=0{goto ao
}
cW=g
ap:w=cW
u:cX= *_i32(a,uint32(w)+28)
if cX==0{k=cA
goto d
}
j=m.T0[cX].(func(*base.Module,int32,int32,int32,int32)int32)(m,w,h,l2,l3)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if i!=0{k=j
goto d
}
fs= *_i32(a,uint32(w)+4)
ft= *_i32(a,uint32(w)+8)
*_i64(a,uint32(b)+8)=0
Fn7537(m,j,ft,fs,b+8)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
fv= *_i32(a,uint32(b)+8)
fw=Fn7534(m,j,8991167)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
fy=Fn15420(m,j,fw,8922776,fv+20)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
H= *_i32(a,uint32(b)+8)
if H==0{k=j
goto d
}
fA=int32(*_u8(a,uint32(H)+4))
if fA&64!=0{k=j
goto d
}
fB= *_i32(a,uint32(H))
cY=fB-1
*_i32(a,uint32(H))=cY
if cY!=0{k=j
goto d
}
Fn11415(m,H)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
k=j
d:m.G0=b+16
return k
E:base.Wasm_trap_unreachable()
for{}
F:f=l0
h=0
i=l
goto c
G:a1= *_i32(a,uint32(l1))
c4=int32(*_u8(a,uint32(a1)+16))
c=a1+8
a2=c4
goto H
I:a3=I+32
c7=int32(*_u8(a,uint32(I)+40))
if c7==10{goto aq
}
af=a3
ar:c9=int32(*_u8(a,uint32(af)+8))
if c9!=4{goto as
}
x=I
at:a4=x- -64
dc=int32(*_u8(a,uint32(x)+72))
if dc==10{goto au
}
s=a4
av:de=int32(*_u8(a,uint32(s)+8))
if de==6{goto aw
}
ax:dH=27997584
ad=int64(*_i32(a,uint32(af)))
bD=0
dI=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if dI&4!=0{goto ay
}
bF= *(*int32)(unsafe.Add(a,_consts[60]))
dL= *(*int32)(unsafe.Add(a,_consts[61]))
bG= *_i32(a,uint32(bF+(dL|base.I32_wrap_i64(ad))<<2))
if bG== -1{ar=bD
goto m
}
bH=bG
az:P=bH+bF
fH= *_i64(a,uint32(P)+16)
if fH!=ad{goto x
}
dM= *_i32(a,uint32(P)+24)
if dM!=0{goto x
}
Q=P
y:if Q!=0{goto aA
}
bJ=0
Fn13870(m,1,8857045,bJ)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
R=bJ
z:if R!=0{goto aB
}
as=l0
aC:bK= *_i32(a,uint32(c))
bL=bK+48
dP=int32(*_u8(a,uint32(bK)+56))
if dP==10{goto aD
}
bM=bL
aE:d=Fn7531(m,as,bM,l2,l3,1)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
if l2!=1{goto aF
}
aG:S= *_i32(a,uint32(c))
bN=S- -64
dT=int32(*_u8(a,uint32(S)+72))
if dT==10{goto aH
}
T=bN
aI:dV=int32(*_u8(a,uint32(T)+8))
if dV!=6{goto b
}
bO=S+80
dW=int32(*_u8(a,uint32(S)+88))
if dW==10{goto aJ
}
at=bO
aK:dY=int32(*_u8(a,uint32(at)+8))
if dY==6{goto aL
}
ea= *_i32(a,uint32(T))
*_i64(a,uint32(b)+8)=0
bR=ea+20
C=Fn37997(m,bR)
a=m.M
eb=Fn13743(m,b+8,C,0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if C!=0{goto aM
}
aN:bT= *_i32(a,uint32(b)+8)
ee=0
*_u8(a,uint32(bT+C)+20)=uint8(ee)
*_i32(a,uint32(bT)+16)=C
ef= *_i32(a,uint32(b)+8)
eg=Fn7534(m,d,8991167)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei=Fn15420(m,d,eg,8922776,ef+20)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
D= *_i32(a,uint32(b)+8)
if D==0{goto b
}
ek=int32(*_u8(a,uint32(D)+4))
if ek&64!=0{goto b
}
el= *_i32(a,uint32(D))
bU=el-1
*_i32(a,uint32(D))=bU
if bU!=0{goto b
}
Fn11415(m,D)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
b:au= *_i32(a,uint32(c))
bV=au+96
en=int32(*_u8(a,uint32(au)+104))
if en==10{goto aO
}
av=bV
aP:ep=int32(*_u8(a,uint32(av)+8))
if ep==6{goto aQ
}
aw=au
aR:bW=aw+112
et=int32(*_u8(a,uint32(aw)+120))
if et==10{goto aS
}
ax=bW
aT:ev=int32(*_u8(a,uint32(ax)+8))
if ev!=6{k=d
goto d
}
ew= *_i32(a,uint32(ax))
ex=Fn7534(m,d,ew+20)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if d==0{goto A
}
ez= *_i32(a,uint32(d)+4)
bX=1
if uint32(bX)<uint32(ez-bX){goto A
}
*_i32(a,uint32(d)+36)=ex
A:k=d
goto d
aq:c8= *_i32(a,uint32(a3))
af=c8+8
goto ar
as:Fn13870(m,1,8393893,0)
a=m.M
da=m.ExcPending
if da==0{db= *_i32(a,uint32(c))
x=db
goto at
}
a:return 0
au:dd= *_i32(a,uint32(a4))
s=dd+8
goto av
aw:a5=x+80
df=int32(*_u8(a,uint32(x)+88))
if df==10{goto aU
}
J=a5
aV:ag= *(*int32)(unsafe.Add(a,_consts[58]))
dh=int32(*_u8(a,uint32(J)+8))
if dh==6{goto aW
}
bf= *_i32(a,uint32(s))
bg=bf+20
bh= *_i32(a,uint32(bf)+16)
K=0
bi=Fn13251(m,27997528,bg,bh)
a=m.M
if bi==K{goto aX
}
bl=bi
aY:dv= *_i32(a,uint32(bl))
u=dv
n:if u!=0{e=u
goto e
}
dw= *(*int32)(unsafe.Add(a,_consts[62]))
if dw==0{e=u
goto e
}
*_i64(a,uint32(b)+8)=0
bm= *_i32(a,uint32(s))
bn= *_i32(a,uint32(bm)+16)
ak=bn
bo=bn
bp=bm+20
aZ:dx=Fn13743(m,b+8,ak,0)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
bq= *_i32(a,uint32(b)+8)
dz= *_i32(a,uint32(bq)+16)
al=ak
br=dz
am=bo
bs=bp
bt=bq
a0:if am!=0{goto a1
}
a2:bu=0
bv= *_i32(a,uint32(b)+8)
*_u8(a,uint32(bv+al)+20)=uint8(bu)
*_i32(a,uint32(bv)+16)=al
bw= *(*int32)(unsafe.Add(a,_consts[62]))
n= *_i32(a,uint32(b)+8)
cZ= *_i64(a,uint32(n)+8)
if cZ==0{goto a3
}
aY=cZ
a4:an= *_i32(a,uint32(bw)+16)
dA= *_i32(a,uint32(bw)+12)
bx= *_i32(a,uint32(an+(dA|base.I32_wrap_i64(aY))<<2))
if bx== -1{goto a5
}
ao=bx+an
by= *_i32(a,uint32(ao)+24)
if by==n{aq=ao
goto B
}
L=ao
N=by
a6:fF= *_i64(a,uint32(L)+16)
if fF!=aY{goto o
}
if N==0{goto o
}
bz= *_i32(a,uint32(N)+16)
dB= *_i32(a,uint32(n)+16)
if bz!=dB{goto o
}
dC=Fn37983(m,N+20,n+20,bz)
a=m.M
if dC==0{aq=L
goto B
}
o:bA= *_i32(a,uint32(L)+12)
if bA== -1{goto a7
}
ap=bA+an
bB= *_i32(a,uint32(ap)+24)
if bB!=n{L=ap
N=bB
goto a6
}
aq=ap
B:O=aq
C:if O!=0{goto a8
}
z=bu
a9:A= *_i32(a,uint32(b)+8)
if A==0{e=z
goto e
}
dE=int32(*_u8(a,uint32(A)+4))
if dE&64!=0{e=z
goto e
}
dF= *_i32(a,uint32(A))
bC=dF-1
*_i32(a,uint32(A))=bC
if bC!=0{e=z
goto e
}
Fn11415(m,A)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
e=z
e:if e!=0{R=e
goto z
}
goto ax
aU:dg= *_i32(a,uint32(a5))
J=dg+8
goto aV
aW:di= *_i32(a,uint32(J))
a6=20
dj= *_i32(a,uint32(s))
ah=Fn7636(m,ag,di+a6,dj+a6)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if ah!=0{e=ah
goto e
}
dl= *(*int32)(unsafe.Add(a,_consts[62]))
if dl==0{e=ah
goto e
}
*_i64(a,uint32(b)+8)=0
a7= *_i32(a,uint32(J))
y= *_i32(a,uint32(a7)+16)
dm=Fn13743(m,b+8,y,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if y!=0{goto ba
}
bb:ba= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ba)+16)=y
t=y+1
dp= *_i32(a,uint32(b)+12)
if uint32(dp)<=uint32(t){goto bc
}
bb=ba
bd:dt=58
*_u8(a,uint32(t+bb+19))=uint8(dt)
bc= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bc)+16)=t
bd= *_i32(a,uint32(s))
be=bd+20
ai= *_i32(a,uint32(bd)+16)
aj=t+ai
du= *_i32(a,uint32(b)+12)
if uint32(du)<=uint32(aj){ak=aj
bo=ai
bp=be
goto aZ
}
al=aj
br=t
am=ai
bs=be
bt=bc
goto a0
ba:a8= *_i32(a,uint32(b)+8)
do= *_i32(a,uint32(a8)+16)
a9=20
base.MemoryCopy(m,a8+do+a9,a7+a9,y)
goto bb
bc:dq=Fn13743(m,b+8,t,0)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds= *_i32(a,uint32(b)+8)
bb=ds
goto bd
aX:if ag==0{u=K
goto n
}
bj= *_i32(a,uint32(ag)+64)
if bj==0{u=K
goto n
}
bk=Fn13251(m,bj,bg,bh)
a=m.M
if bk==0{u=K
goto n
}
bl=bk
goto aY
a1:base.MemoryCopy(m,br+bt+20,bs,am)
goto a2
a3:fD=Fn13772(m,n)
a=m.M
fE= *_i64(a,uint32(n)+8)
aY=fE
goto a4
a5:O=0
goto C
a7:O=0
goto C
a8:dD= *_i32(a,uint32(O))
z=dD
goto a9
m:Q=ar
goto y
ay:fG=int64(*(*uint32)(unsafe.Add(a,_consts[63])))
if uint64(ad)<uint64(fG){goto be
}
bf:Q=0
goto y
be:dJ= *(*int32)(unsafe.Add(a,_consts[60]))
bE=dJ+base.I32_wrap_i64(ad)<<4
dK=int32(*_u8(a,uint32(bE)+8))
if dK!=0{ar=bE
goto m
}
goto bf
bg:ar=bD
goto m
x:bI= *_i32(a,uint32(P)+12)
if bI!= -1{bH=bI
goto az
}
goto bg
aA:dN= *_i32(a,uint32(Q))
R=dN
goto z
aB:as=R
goto aC
aD:dQ= *_i32(a,uint32(bL))
bM=dQ+8
goto aE
aF:if l0==as{goto b
}
dS= *(*int32)(unsafe.Add(a,_consts[58]))
if dS==0{goto b
}
goto aG
aH:dU= *_i32(a,uint32(bN))
T=dU+8
goto aI
aJ:dX= *_i32(a,uint32(bO))
at=dX+8
goto aK
aL:dZ= *_i32(a,uint32(at))
d0= *_i32(a,uint32(T))
*_i64(a,uint32(b)+8)=0
bP=20
Fn7537(m,d,dZ+bP,d0+bP,b+8)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
d2= *_i32(a,uint32(b)+8)
d3=Fn7534(m,d,8991167)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5=Fn15420(m,d,d3,8922776,d2+20)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
B= *_i32(a,uint32(b)+8)
if B==0{goto b
}
d7=int32(*_u8(a,uint32(B)+4))
if d7&64!=0{goto b
}
d8= *_i32(a,uint32(B))
bQ=d8-1
*_i32(a,uint32(B))=bQ
if bQ!=0{goto b
}
Fn11415(m,B)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto b
aM:bS= *_i32(a,uint32(b)+8)
ed= *_i32(a,uint32(bS)+16)
base.MemoryCopy(m,bS+ed+20,bR,C)
goto aN
aO:eo= *_i32(a,uint32(bV))
av=eo+8
goto aP
aQ:eq= *_i32(a,uint32(av))
Fn15424(m,d,eq+20)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es= *_i32(a,uint32(c))
aw=es
goto aR
aS:eu= *_i32(a,uint32(bW))
ax=eu+8
goto aT
bh:f=l0
h=c
i=l
goto c
K:U=b1
b2=o+16
goto L
f:cs=b0-1
if cs!=0{b0=cs
o=b2
b1=U
goto J
}
goto bh
M:b4= *_i32(a,uint32(o))
eL=int32(*_u8(a,uint32(b4)+16))
b5=b4+8
b6=eL
goto N
O:aC=0
goto q
p:if uint32(p)<uint32(p){goto bi
}
cg=1
bj:if p!=p{goto bk
}
ch=0
bl:aC=ch
goto q
Q:aB=1
cf=cc-aB
if cf!=0{az=az+aB
aA=aA+aB
cc=cf
goto P
}
goto p
bi:cg= -1
goto bj
bk:ch=cg
goto bl
S:aF= *_i32(a,uint32(X)+12)
if aF==0{goto h
}
eV= *_i32(a,uint32(aF)+16)
if eV!=aE{goto h
}
aG=0
if aE==aG{aK=aG
goto D
}
aH=aF+20
aI=E
cm=aE
bm:cn=int32(*_u8(a,uint32(aH)))
co=int32(*_u8(a,uint32(aI)))
if cn==co{goto bn
}
aK=cn-co
D:if aK!=0{goto h
}
q=X
goto i
bn:aJ=1
cp=cm-aJ
if cp!=0{aH=aH+aJ
aI=aI+aJ
cm=cp
goto bm
}
aK=aG
goto D
T:cr=q
goto U
j:Z=aL
goto t
V:fI=int64(*(*uint32)(unsafe.Add(a,_consts[63])))
if uint64(ae)<uint64(fI){goto bo
}
bp:Z=0
goto t
bo:e0= *(*int32)(unsafe.Add(a,_consts[60]))
cu=e0+base.I32_wrap_i64(ae)<<4
e1=int32(*_u8(a,uint32(cu)+8))
if e1!=0{aL=cu
goto j
}
goto bp
bq:aL=ct
goto j
s:cy= *_i32(a,uint32(Y)+12)
if cy!= -1{cx=cy
goto W
}
goto bq
X:e4= *_i32(a,uint32(Z))
g=e4
goto r
Y:cB= *_i32(a,uint32(g)+4)
cC=Fn37997(m,cB)
a=m.M
cH=cC
aQ=cC
cI=cB
goto ae
Z:cD= *_i32(a,uint32(b)+8)
fa= *_i32(a,uint32(cD)+16)
base.MemoryCopy(m,cD+fa+20,aM,F)
goto aa
ab:fc=Fn13743(m,b+8,v,0)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe= *_i32(a,uint32(b)+8)
cF=fe
goto ac
af:base.MemoryCopy(m,cK+cL+20,cM,aR)
goto ag
ah:fK=Fn13772(m,r)
a=m.M
fL= *_i64(a,uint32(r)+8)
aZ=fL
goto ai
aj:ac=0
goto w
al:ac=0
goto w
am:fn= *_i32(a,uint32(ac))
aX=fn
goto an
ao:cW=aX
goto ap
}
func Fn7551(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var P,Q,B,ae,C,bA,af,D,bB,bC int64
var bD,bE,bF,b,f,bG,bH,ag,h,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,bW,s,bX,bY,ah,bZ,ai,b0,b1 int32
var b2,b3,b4,e,b5,R,E,S,b6,aj,b7,ak,al,b8,b9,ca int32
var am,cb,cc,cd,ce,cf,cg,an,ao,ch,ci,cj,t,ap,ck,aq int32
var cl,ar,as,cm,at,au,cn,co,cp,cq,cr,cs,ct,cu,av,aw int32
var cv,cw,cx,cy,ax,ay,cz,cA,cB,c,cC,cD,cE,o,az,cF int32
var T,cG,U,aA,cH,aB,aC,aD,cI,u,aE,cJ,cK,aF,aG,cL int32
var aH,l,aI,aJ,cM,F,cN,aK,cO,cP,G,aL,cQ,cR,aM,cS int32
var cT,n,aN,cU,aO,cV,aP,v,aQ,aR,cW,aS,aT,cX,cY,aU int32
var H,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,p,c9,da,aV,db int32
var dc,dd,de,aW,aX,aY,df,dg,dh,di,dj,V,aZ,dk,dl,I int32
var a0,dm,j,a1,a2,dn,do,w,dp,a3,W,X,dq,dr,ds,J int32
var a4,a5,Y,q,Z,x,a6,aa,a7,a8,K,L,a9,ba,dt,du int32
var dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,bb,dJ int32
var bc,g,dK,dL,dM,dN,dO,bd,dP,be,k,bf,dQ,bg,bh,dR int32
var dS,y,ab,r,bi,bj,dT,bk,bl,dU,bm,dV,dW,bn,dX,bo int32
var dY,bp,bq,N,dZ,br,ac,O,d0,bs,d1,bt,d2,d3,d4,bu int32
var d5,d6,bv,bw,d7,bx,d8,d9,ea,eb,ec,ed,ee,ef,z,eg int32
var eh,by,ei,ad,ej,ek,el,i,em,en,eo,ep,eq,er,es,et int32
var A,eu,ev,bz,ew,d int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bJ,bN,bV,b9,ci,cw,cA,c0,c4,df,di,dA,dF,dL,dU,d5
_,_=ee,es
P=0
bD=m.G0
bE=m.G4
if bD-bE<65536{goto B
}
bF=m.G0
b=bF-32
m.G0=b
if l1==0{goto p
}
f= *_i32(a,uint32(l0)+16)
bG=int32(*_u8(a,uint32(l1)+8))
switch bG-1{case 0:goto p
default:e=0
case 6:goto C
case 7:goto D
}
q:if f!=0{goto E
}
dJ= *_i32(a,uint32(l3)+32)
bc=0
g=Fn15378(m,dJ,bc,9205761,bc)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
dL=Fn15399(m,l3,g)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
dN=Fn7553(m,l1,g)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if dN!=0{d=g
goto b
}
if e==0{goto r
}
bd= *_i32(a,uint32(e)+20)
if bd==0{goto r
}
dP= *_i32(a,uint32(e)+16)
be=bd
k=dP
bf=0
F:dQ=int32(*_u8(a,uint32(e)+8))
if dQ&4!=0{goto G
}
bg=k+32
bh= *_i32(a,uint32(k)+24)
dR=int32(*_u8(a,uint32(k)+8))
if dR!=12{y=k
ab=bg
r=bh
goto s
}
dS= *_i32(a,uint32(k))
y=dS
ab=bg
r=bh
s:bi=int32(*_u8(a,uint32(y)+8))
switch bi{case 0:goto j
default:bk=y
bl=bi
case 10:goto H
}
I:dU=27997584
D=base.I64_extend_i32_u(bl)&255
bm=0
dV=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if dV&4!=0{goto J
}
bo= *(*int32)(unsafe.Add(a,_consts[60]))
dY= *(*int32)(unsafe.Add(a,_consts[61]))
bp= *_i32(a,uint32(bo+(dY|base.I32_wrap_i64(D))<<2))
if bp== -1{ac=bm
goto k
}
bq=bp
K:N=bq+bo
bC= *_i64(a,uint32(N)+16)
if bC!=D{goto t
}
dZ= *_i32(a,uint32(N)+24)
if dZ!=0{goto t
}
O=N
u:if O!=0{goto L
}
bs=0
Fn13870(m,1,8857045,bs)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
bt=bs
M:d2=Fn7531(m,bt,bk,l2,g,1)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if r==0{goto j
}
d4=int32(*_u8(a,uint32(l1)+8))
if d4!=8{goto N
}
d5=Fn11837(m,r,b+12,b+16,0)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
bv= *_i32(a,uint32(b)+16)
if bv==0{goto j
}
bw=bv
O:Fn15424(m,d2,bw)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
j:bx=be-1
if bx!=0{be=bx
k=ab
bf=r
goto F
}
r:if l2!=1{d=g
goto b
}
d8= *_i32(a,uint32(l0)+4)
d9= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=0
Fn7537(m,g,d9,d8,b+16)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
eb= *_i32(a,uint32(b)+16)
ec=Fn7534(m,g,8991167)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee=Fn15420(m,g,ec,8922776,eb+20)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
z= *_i32(a,uint32(b)+16)
if z==0{d=g
goto b
}
eg=int32(*_u8(a,uint32(z)+4))
if eg&64!=0{d=g
goto b
}
eh= *_i32(a,uint32(z))
by=eh-1
*_i32(a,uint32(z))=by
if by!=0{d=g
goto b
}
Fn11415(m,z)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
d=g
b:m.G0=b+32
return d
B:base.Wasm_trap_unreachable()
for{}
C:b4= *_i32(a,uint32(l1))
e=b4
goto q
D:ai= *_i32(a,uint32(l1))
b0= *_i32(a,uint32(ai)+20)
b1= *_i32(a,uint32(b0)+56)
b2=m.T0[b1].(func(*base.Module,int32)int32)(m,ai)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
e=b2
goto q
p:bH= *_i32(a,uint32(l3)+32)
ag=0
h=Fn15378(m,bH,ag,9205761,ag)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn15399(m,l3,h)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if l2!=1{d=h
goto b
}
bL=Fn7534(m,h,8991167)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=Fn15420(m,h,bL,8796988,8879606)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(l0)+4)
bQ= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=0
Fn7537(m,h,bQ,bP,b+16)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(b)+16)
bT=Fn7534(m,h,8991167)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn15420(m,h,bT,8922776,bS+20)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
s= *_i32(a,uint32(b)+16)
if s==0{d=h
goto b
}
bX=int32(*_u8(a,uint32(s)+4))
if bX&64!=0{d=h
goto b
}
bY= *_i32(a,uint32(s))
ah=bY-1
*_i32(a,uint32(s))=ah
if ah!=0{d=h
goto b
}
Fn11415(m,s)
a=m.M
bZ=m.ExcPending
if bZ==0{d=h
goto b
}
a:return 0
g:if l2!=1{d=i
goto b
}
em= *_i32(a,uint32(l0)+4)
en= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=0
Fn7537(m,i,en,em,b+16)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
ep= *_i32(a,uint32(b)+16)
eq=Fn7534(m,i,8991167)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es=Fn15420(m,i,eq,8922776,ep+20)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
A= *_i32(a,uint32(b)+16)
if A==0{d=i
goto b
}
eu=int32(*_u8(a,uint32(A)+4))
if eu&64!=0{d=i
goto b
}
ev= *_i32(a,uint32(A))
bz=ev-1
*_i32(a,uint32(A))=bz
if bz!=0{d=i
goto b
}
Fn11415(m,A)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
d=i
goto b
P:ad=Fn7531(m,t,l1,l2,l3,1)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=Fn7553(m,l1,ad)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
if ek!=0{d=ad
goto b
}
i=ad
goto g
E:b5= *_i32(a,uint32(f))
switch b5-4{case 0:goto Q
case 1:goto R
default:}
h:cy= *_i32(a,uint32(l3)+32)
ax=0
ay=Fn15378(m,cy,ax,9205761,ax)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=Fn15399(m,l3,ay)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
c=ay
c:cC=Fn7553(m,l1,c)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if cC!=0{d=c
goto b
}
if e==0{i=c
goto g
}
cE=int32(*_u8(a,uint32(l1)+8))
if cE!=7{goto d
}
o= *_i32(a,uint32(l1))
az= *_i32(a,uint32(o)+24)
if az==0{goto f
}
cF=int32(*_u8(a,uint32(o)+8))
if cF&4!=0{goto S
}
aD= *_i32(a,uint32(o)+20)
if aD==0{goto f
}
cI= *_i32(a,uint32(o)+16)
u=cI+24
aE=aD<<5
C=P
T:cJ=int32(*_u8(a,uint32(u-16)))
if cJ!=0{goto U
}
af=C
V:aF=32
aG=aE-aF
if aG!=0{u=u+aF
aE=aG
C=af
goto T
}
f:cL= *_i32(a,uint32(f)+20)
if cL!=0{goto d
}
aH= *_i32(a,uint32(f)+32)
if aH==0{goto d
}
l=aH
v:aI= *_i32(a,uint32(l))
if 3<=uint32(aI-1){goto W
}
F= *_i32(a,uint32(l)+12)
cN= *_i32(a,uint32(F)+24)
if cN!=1{goto i
}
aK= *_i32(a,uint32(F)+20)
if aK==0{goto i
}
cO= *_i32(a,uint32(F)+8)
cP= *_i32(a,uint32(F)+16)
G=cP
aL=aK
X:cQ=int32(*_u8(a,uint32(G+8)))
if cQ!=0{goto Y
}
aM=aL-1
if aM!=0{G=G+(32-cO<<2&16)
aL=aM
goto X
}
i:n=0
Z:if n==0{goto d
}
aN= *_i32(a,uint32(e)+20)
if aN==0{goto l
}
cU= *_i32(a,uint32(e)+8)
aO=2
cV= *_i32(a,uint32(e)+16)
aP=aN
v=cV
aa:aQ=int32(*_u8(a,uint32(v+8)))
switch aQ{case 0:goto e
default:aS=aQ
aT=v
case 10:goto ab
}
ac:if aS&255!=1{goto w
}
cX=int32(*_u8(a,uint32(n)+4))
if cX==0{goto w
}
cY= *_i32(a,uint32(l3)+32)
aU=0
H=Fn15378(m,cY,aU,9205761,aU)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0=Fn15399(m,c,H)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=Fn7534(m,H,8991167)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4=Fn15420(m,H,c2,8796988,8879606)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
p=H
ad:c9= *_i32(a,uint32(n)+8)
Fn15424(m,p,c9)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if l2!=aO{goto e
}
aV= *_i32(a,uint32(n)+12)
if aV==0{goto e
}
db= *_i32(a,uint32(n)+48)
if db!=1{goto e
}
dc=Fn7534(m,p,aV)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if p==0{goto e
}
de= *_i32(a,uint32(p)+4)
aW=1
if uint32(aW)<uint32(de-aW){goto e
}
*_i32(a,uint32(p)+36)=dc
e:aX=aP-1
if aX!=0{aP=aX
v=v+(32-cU<<(uint(aO)%32)&16)
goto aa
}
l:dh= *_i32(a,uint32(f)+20)
if dh==0{i=c
goto g
}
di=27997836
dj= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=0
V= *_i32(a,uint32(f)+20)
aZ= *_i32(a,uint32(V)+20)
if aZ!=0{goto ae
}
af: *(*int32)(unsafe.Add(a,_consts[64]))=dj
i=c
goto g
R:t= *_i32(a,uint32(f)+28)
if t==0{goto h
}
if l0==t{goto h
}
ap= *_i32(a,uint32(t)+16)
if ap==0{goto x
}
ck= *_i32(a,uint32(ap))
if uint32(ck)<3{goto x
}
if e==0{goto P
}
aq= *_i32(a,uint32(e)+4)
if aq&64!=0{goto ag
}
*_i32(a,uint32(e)+4)=aq|32
cl= *_i32(a,uint32(f)+28)
ar=cl
ah:as=Fn7531(m,ar,l1,l2,l3,1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
at= *_i32(a,uint32(e)+4)
if at&64!=0{c=as
goto c
}
*_i32(a,uint32(e)+4)=at& -97
c=as
goto c
Q:R= *_i32(a,uint32(f)+28)
if R==0{goto h
}
if l0==R{goto h
}
E=R
ai:S= *_i32(a,uint32(E)+16)
if S==0{goto y
}
b6= *_i32(a,uint32(S))
if uint32(b6)<3{goto y
}
aj= *_i32(a,uint32(S)+28)
if aj!=0{E=aj
goto ai
}
b7= *_i32(a,uint32(l3)+32)
ak=0
al=Fn15378(m,b7,ak,9205761,ak)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=Fn15399(m,l3,al)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
c=al
goto c
y:am=Fn7552(m,l1,9155648,b+16)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if am!=0{goto aj
}
if e==0{goto ak
}
cg= *_i32(a,uint32(l3)+32)
an=0
ao=Fn15378(m,cg,an,9205761,an)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci=Fn15399(m,l3,ao)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
c=ao
goto c
aj:cc=Fn7531(m,E,am,l2,l3,1)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
c=cc
goto c
ak:ce=Fn7531(m,E,l1,l2,l3,1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
c=ce
goto c
x:au=Fn7552(m,l1,9155648,b+16)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if au!=0{goto al
}
if e==0{goto am
}
cu= *_i32(a,uint32(l3)+32)
av=0
aw=Fn15378(m,cu,av,9205761,av)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw=Fn15399(m,l3,aw)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
c=aw
goto c
ag:ar=t
goto ah
al:co= *_i32(a,uint32(f)+28)
cp=Fn7531(m,co,au,l2,l3,1)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
c=cp
goto c
am:cr= *_i32(a,uint32(f)+28)
cs=Fn7531(m,cr,l1,l2,l3,1)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
c=cs
goto c
d:aY= *_i32(a,uint32(f)+32)
if aY==0{goto l
}
df=Fn7554(m,c,aY,l1,l2,1)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto l
S:T= *_i32(a,uint32(o)+20)
if T==az{goto f
}
if T==0{goto f
}
cG= *_i32(a,uint32(o)+16)
U=cG+8
aA=T<<4
Q=P
B=P
an:cH=int32(*_u8(a,uint32(U)))
if cH!=0{goto ao
}
ae=B
ap:aB=16
aC=aA-aB
if aC!=0{U=U+aB
aA=aC
Q=Q+1
B=ae
goto an
}
goto f
ao:if Q!=B{goto d
}
ae=B+1
goto ap
U:cK= *_i32(a,uint32(u))
if cK!=0{goto d
}
bA= *_i64(a,uint32(u-8))
if bA!=C{goto d
}
af=C+1
goto V
aq:cS= *_i32(a,uint32(l)+12)
cT= *_i32(a,uint32(cS+32))
l=cT
goto v
W:switch aI{case 0:default:goto i
case 5:goto aq
}
aJ= *_i32(a,uint32(l)+8)
if base.B2i32(aJ!= -1)&base.B2i32(aJ<2)!=0{goto i
}
cM= *_i32(a,uint32(l)+12)
n=cM
goto Z
Y:cR= *_i32(a,uint32(G))
l=cR
goto v
ab:aR= *_i32(a,uint32(v))
cW=int32(*_u8(a,uint32(aR)+16))
aS=cW
aT=aR+8
goto ac
w:c6= *_i32(a,uint32(n)+28)
c7=Fn7531(m,c6,aT,l2,c,1)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
p=c7
goto ad
ae:dk= *_i32(a,uint32(V)+8)
dl= *_i32(a,uint32(V)+16)
I=dl
a0=aZ
ar:dm=int32(*_u8(a,uint32(I+8)))
if dm==0{goto m
}
j= *_i32(a,uint32(I))
a1= *_i32(a,uint32(j))
if a1==0{goto m
}
a2=Fn7552(m,l1,a1,b+16)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if a2==0{goto m
}
do= *_i32(a,uint32(j)+32)
w=Fn7531(m,do,a2,2,c,1)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
a3= *_i32(a,uint32(w)+12)
if a3==0{goto n
}
W= *_i32(a,uint32(a3)+40)
if W==0{goto n
}
X= *_i32(a,uint32(j)+16)
if X==0{goto z
}
dq=Fn37990(m,X,W)
a=m.M
if dq==0{goto z
}
dr= *_i32(a,uint32(j))
*_i32(a,uint32(b)+8)=W
*_i32(a,uint32(b)+4)=X
*_i32(a,uint32(b))=dr
Fn13870(m,1,9532526,b)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
z:J= *_i32(a,uint32(j)+4)
if J==0{goto A
}
a4=8994066
a5=int32(*_u8(a,uint32(J)))
if a5==0{goto as
}
Y=J+1
q=a4
Z=36
x=a5
at:a6=int32(*_u8(a,uint32(q)))
if x!=a6{K=q
L=x
goto o
}
if a6==0{K=q
L=x
goto o
}
if Z==0{K=q
L=x
goto o
}
aa=1
a7=q+aa
a8=int32(*_u8(a,uint32(Y)))
if a8!=0{Y=Y+aa
q=a7
Z=Z-aa
x=a8
goto at
}
K=a7
L=0
o:a9=K
ba=L
au:dt=int32(*_u8(a,uint32(a9)))
if ba-dt!=0{goto av
}
aw:dv=Fn7534(m,c,J)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx= *_i32(a,uint32(j))
dy= *_i32(a,uint32(w)+12)
dz= *_i32(a,uint32(dy)+40)
dA=Fn15420(m,c,dv,dx,dz)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
n:Fn15401(m,w)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn15359(m,w)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
m:bb=a0-1
if bb!=0{I=I+(32-dk<<2&16)
a0=bb
goto ar
}
goto af
A:dC= *_i32(a,uint32(j))
dD= *_i32(a,uint32(w)+12)
dE= *_i32(a,uint32(dD)+40)
dF=Fn15442(m,c,dC,dE)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto n
as:a9=a4
ba=0
goto au
av:du= *_i32(a,uint32(j)+20)
if du!=1{goto A
}
goto aw
G:y=k
ab=k+16
r=bf
goto s
H:bj= *_i32(a,uint32(y))
dT=int32(*_u8(a,uint32(bj)+16))
bk=bj+8
bl=dT
goto I
k:O=ac
goto u
J:bB=int64(*(*uint32)(unsafe.Add(a,_consts[63])))
if uint64(D)<uint64(bB){goto ax
}
ay:O=0
goto u
ax:dW= *(*int32)(unsafe.Add(a,_consts[60]))
bn=dW+base.I32_wrap_i64(D)<<4
dX=int32(*_u8(a,uint32(bn)+8))
if dX!=0{ac=bn
goto k
}
goto ay
az:ac=bm
goto k
t:br= *_i32(a,uint32(N)+12)
if br!= -1{bq=br
goto K
}
goto az
L:d0= *_i32(a,uint32(O))
bt=d0
goto M
N:bu=r+20
*_i32(a,uint32(b)+16)=bu
bw=bu
goto O
}
func Fn8951(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,f,q,j,G,x,H,r,I,J,K,L,y,z int32
var N,k,O,P,Q,aq,l,R,S,T,A,U,V,B,C,W int32
var X,n,o,Y,Z,s,aa,ab,ac,g,ad,ae,t,D,af,e int32
var p,u,ag,ah,ai,v,aj,ak,al,am,w,an,ar,E,ao,ap int32
var as,h,i,F int32
*_i32(a,uint32(l4))=0
b= *_i32(a,uint32(l3))
if b==l2{goto y
}
c=l2-b
switch l0{case 0:goto z
default:case 9:goto A
case 10:goto B
case 11:goto C
case 12:goto D
case 13:goto E
}
as=int32(*_u8(a,uint32(l1+b)))
h=as
i=b+1
a: *_i32(a,uint32(l3))=i
return h
y: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=l2+1
return 0
c: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+2
return 0
d: *_i32(a,uint32(l3))=F
return 0
f: *_i32(a,uint32(l3))=V
return 0
g: *_i32(a,uint32(l3))=X
return 0
h: *_i32(a,uint32(l3))=Z
return 0
i: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+2
return 0
j:if s==255{goto i
}
*_i32(a,uint32(l4))= -1
goto h
k: *_i32(a,uint32(l4))= -1
F=ab
goto d
l:if o!=255{h=o
i=ab
goto a
}
goto k
m: *_i32(a,uint32(l3))=ae
return 0
n: *_i32(a,uint32(l3))=b+1
return p
E:e=l1+b
p=int32(*_u8(a,uint32(e)))
if uint32((p+95)&255)<=93{goto F
}
switch p-142{case 0:goto G
case 1:goto H
case 2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17:goto n
case 18:goto I
default:}
if p!=255{goto n
}
I: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+1
return 0
D:g=int32(*_u8(a,uint32(l1+b)))
if 31<=uint32((g+127)&255){goto J
}
K:ad=1
ae=b+ad
if uint32(c)<=uint32(ad){goto L
}
t=int32(*_u8(a,uint32(l1+ae)))
if t==127{goto o
}
if 188<uint32((t+-64)&255){goto o
}
*_i32(a,uint32(l3))=b+2
return g<<8|t
B:o=int32(*_u8(a,uint32(l1+b)))
if uint32((o+95)&255)<=93{goto M
}
ab=b+1
ac=o-142
if 18<uint32(ac){goto l
}
if int32(1)<<(uint(ac)%32)&262147==0{goto l
}
goto k
C:C=int32(*_u8(a,uint32(l1+b)))
if uint32((C+127)&255)<=125{goto N
}
*_i32(a,uint32(l3))=b+1
return C
A:A=int32(*_u8(a,uint32(l1+b)))
if uint32((A+127)&255)<=125{goto O
}
*_i32(a,uint32(l3))=b+1
return A
z:d=l1+b
f=int32(*_i8(a,uint32(d)))
q=f&255
if 0<=f{goto P
}
if uint32(f)<=4294967233{goto Q
}
if uint32(f)<=4294967263{goto R
}
if uint32(f)<=4294967279{goto S
}
if uint32(f)<=4294967284{goto T
}
*_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+1
return 0
P: *_i32(a,uint32(l3))=b+1
return q
Q: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+1
return 0
R:if uint32(c)<=1{goto U
}
j=int32(*_i8(a,uint32(d+1)))
if-64<=j{goto V
}
H=q<<6&1984
if uint32(H)<=127{goto W
}
*_i32(a,uint32(l3))=b+2
return H|j&63
U: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+1
return 0
V: *_i32(a,uint32(l4))= -1
if 0<=j{x=1
goto p
}
if uint32(j)<4294967234{x=2
goto p
}
if uint32(j)<4294967285{goto X
}
G=2
Y:x=G
p: *_i32(a,uint32(l3))=x+b
return 0
X:G=1
goto Y
W: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+2
return 0
S:if 3<=uint32(c){goto Z
}
if c!=2{goto b
}
K=int32(*_i8(a,uint32(d+1)))
if 0<=K{goto b
}
if 50<uint32((K+62)&255){goto c
}
b: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+1
return 0
aa:L=q<<12&61440
y=L|r&63<<6
if uint32(y)<=2047{goto ab
}
z=b+3
N=y|I&63
if uint32(y)<55296{h=N
i=z
goto a
}
if 57343<uint32(L){h=N
i=z
goto a
}
*_i32(a,uint32(l4))= -1
F=z
goto d
ac: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+3
return 0
Z:r=int32(*_i8(a,uint32(d+1)))
if r<= -65{goto ad
}
ae:if 0<=r{goto b
}
if uint32((r+62)&255)<51{goto b
}
J=int32(*_i8(a,uint32(d+2)))
if 0<=J{goto c
}
if 50<uint32((J+62)&255){goto ac
}
goto c
ad:I=int32(*_i8(a,uint32(d+2)))
if I< -64{goto aa
}
goto ae
ab: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+3
return 0
T:if 4<=uint32(c){goto af
}
if uint32(c)<2{goto q
}
aq=int32(*_u8(a,uint32(d+1)))
l=aq
e:if 0<=base.I32_extend8_s(l){goto q
}
if 50<uint32((l+62)&255){goto ag
}
q: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+1
return 0
ah: *_i32(a,uint32(l3))=b+4
T=63
return P&T|O&T<<6|Q
ag:if c==2{goto r
}
R=int32(*_i8(a,uint32(d+2)))
if 0<=R{goto r
}
if 50<uint32((R+62)&255){goto ai
}
r: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+2
return 0
af:k=int32(*_i8(a,uint32(d+1)))
if-65<k{l=k
goto e
}
O=int32(*_i8(a,uint32(d+2)))
if-65<O{l=k
goto e
}
P=int32(*_i8(a,uint32(d+3)))
if-64<=P{l=k
goto e
}
Q=q<<18&1835008|k&63<<12
if 4293918719<uint32(Q-1114112){goto ah
}
*_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+4
return 0
ai:if uint32(c)<4{goto s
}
S=int32(*_i8(a,uint32(d+3)))
if 0<=S{goto s
}
if 50<uint32((S+62)&255){goto aj
}
s: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+3
return 0
aj: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+4
return 0
O:U=1
V=b+U
if uint32(c)<=uint32(U){goto ak
}
B=int32(*_u8(a,uint32(l1+V)))
if 63<=uint32((B+-64)&255){goto al
}
am: *_i32(a,uint32(l3))=b+2
return A<<8|B
ak: *_i32(a,uint32(l4))= -1
goto f
an: *_i32(a,uint32(l4))= -1
goto f
al:if 93<uint32((B+95)&255){goto an
}
goto am
N:W=1
X=b+W
if uint32(c)<=uint32(W){goto ao
}
n=int32(*_u8(a,uint32(l1+X)))
if 63<=uint32((n+-64)&255){goto ap
}
aq: *_i32(a,uint32(l3))=b+2
return C<<8|n
ao: *_i32(a,uint32(l4))= -1
goto g
ar:if n==128{goto t
}
if n==255{goto t
}
*_i32(a,uint32(l4))= -1
goto g
ap:if 93<uint32((n+95)&255){goto ar
}
goto aq
t: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+2
return 0
M:Y=1
Z=b+Y
if uint32(c)<=uint32(Y){goto as
}
s=int32(*_u8(a,uint32(l1+Z)))
if uint32((s+95)&255)<=93{goto at
}
aa=s-142
if 18<uint32(aa){goto j
}
if int32(1)<<(uint(aa)%32)&262147==0{goto j
}
goto i
as: *_i32(a,uint32(l4))= -1
goto h
at: *_i32(a,uint32(l3))=b+2
return o<<8|s
au:D=b+1
af=base.I32_extend8_s(g)
if 0<=af{h=g
i=D
goto a
}
if uint32((af+95)&255)<63{h=g
i=D
goto a
}
*_i32(a,uint32(l4))= -1
F=D
goto d
J:if 28<uint32((g+32)&255){goto au
}
goto K
L: *_i32(a,uint32(l4))= -1
goto m
o:if!(uint32(t)<=252){*_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+2
return 0
}
*_i32(a,uint32(l4))= -1
goto m
F:if uint32(c)<=1{goto av
}
u=int32(*_u8(a,uint32(e+1)))
if 94<=uint32((u+95)&255){goto aw
}
*_i32(a,uint32(l3))=b+2
return p<<8|u
av: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+1
return 0
aw: *_i32(a,uint32(l4))= -1
ag=2
if u!=255{goto ax
}
ah=ag
ay:if u==160{goto az
}
ai=ah
aA: *_i32(a,uint32(l3))=ai+b
return 0
ax:ah=1
goto ay
az:ai=ag
goto aA
H:if 3<=uint32(c){goto aB
}
if c!=2{goto aC
}
ar=int32(*_u8(a,uint32(e+1)))
E=ar
u:ao=E&255
if ao==160{goto v
}
if ao==255{goto v
}
aC: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+1
return 0
G:if uint32(c)<=1{goto aD
}
v=int32(*_u8(a,uint32(e+1)))
if 63<=uint32((v+95)&255){goto aE
}
*_i32(a,uint32(l3))=b+2
return v|36352
aD: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+1
return 0
aE: *_i32(a,uint32(l4))= -1
aj=2
if v!=255{goto aF
}
ak=aj
aG:if v==160{goto aH
}
al=ak
aI: *_i32(a,uint32(l3))=al+b
return 0
aF:ak=1
goto aG
aH:al=aj
goto aI
v:if 3<=uint32(c){goto aJ
}
w: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+2
return 0
aB:am=1
w=int32(*_u8(a,uint32(e+am)))
if uint32((w+am)&255)<162{E=w
goto u
}
an=int32(*_u8(a,uint32(e+2)))
if uint32((an+1)&255)<162{E=w
goto u
}
*_i32(a,uint32(l3))=b+3
return w<<8|an|9371648
x: *_i32(a,uint32(l4))= -1
*_i32(a,uint32(l3))=b+3
return 0
aJ:ap=int32(*_u8(a,uint32(e+2)))
if ap==160{goto x
}
if ap==255{goto x
}
goto w
goto w
}
func Fn9977(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var H,ic,id,ie,b,be,ex,ig,ih,ey,ii,bf,bg,ij,ez,ik int32
var c,eA,I,bh,bi,il,im,eB,J,in,eC,eD,bj,bk,io,ip int32
var iq,ir,K,bl,bm,is,it,eE,L,iu,eF,eG,bn,bo,iv,iw int32
var ix,iy,N,bp,bq,iz,iA,eH,O,iB,eI,eJ,br,bs,iC,iD int32
var iE,iF,iG,iH,iI,iJ,iK,C,iL,n,bt,bu,iM,iN,eK,P int32
var iO,eL,eM,bv,bw,iP,iQ,iR,iS,eN,iT,i,iU,iV,bx,by int32
var eO,iW,iX,eP,Q,iY,eQ,eR,bz,bA,iZ,i0,eS,i1,i2,o int32
var bB,bC,i3,i4,eT,R,i5,eU,eV,bD,bE,i6,i7,i8,i9,ja int32
var bF,bG,eW,jb,jc,eX,S,jd,eY,eZ,bH,bI,je,jf,e0,jg int32
var jh,e1,ji,e2,jj,j,jk,jl,bJ,bK,e3,jm,jn,e4,T,jo int32
var e5,e6,bL,bM,jp,jq,e7,jr,js,p,bN,bO,jt,ju,e8,U int32
var jv,e9,fa,bP,bQ,jw,jx,jy,jz,V,bR,bS,jA,jB,fb,W int32
var jC,fc,fd,bT,bU,jD,jE,jF,jG,fe,jH,ff,jI,jJ,e,jK int32
var X,bV,bW,jL,jM,fg,Y,jN,fh,fi,bX,bY,jO,jP,jQ,jR int32
var jS,bZ,b0,fj,jT,jU,fk,Z,jV,fl,fm,b1,b2,jW,jX,fn int32
var jY,jZ,j0,q,j1,fo,j2,fp,fq,j3,f,D,fr,fs,j4,ft int32
var fu,j5,j6,aa,b3,b4,E,j7,b5,b6,ab,j8,j9,ka,k,kb int32
var kc,b7,b8,fv,kd,ke,fw,ac,kf,fx,fy,b9,ca,kg,kh,fz int32
var ki,kj,r,cb,cc,kk,kl,fA,ad,km,fB,fC,cd,ce,kn,ko int32
var kp,kq,ae,cf,cg,kr,ks,fD,af,kt,fE,fF,ch,ci,ku,kv int32
var kw,kx,fG,ky,fH,kz,kA,ag,cj,ck,kB,kC,fI,ah,kD,fJ int32
var fK,cl,cm,kE,kF,kG,kH,fL,kI,ai,aj,kJ,ak,cn,co,kK int32
var kL,fM,al,kM,fN,fO,cp,cq,kN,kO,kP,kQ,fP,kR,fQ,fR int32
var fS,fT,kS,fU,fV,kT,kU,am,cr,cs,kV,kW,fW,an,kX,fX int32
var fY,ct,cu,kY,kZ,k0,k1,fZ,cv,cw,f0,k2,k3,f1,ao,k4 int32
var f2,f3,cx,cy,k5,k6,f4,k7,k8,ap,cz,cA,k9,la,f5,aq int32
var lb,f6,f7,cB,cC,lc,ld,le,lf,lg,cD,F,lh,li,ar,cE int32
var cF,lj,lk,f8,as,ll,f9,ga,cG,cH,lm,ln,lo,lp,lq,lr int32
var ls,lt,gb,s,cI,cJ,lu,lv,gc,at,lw,gd,ge,cK,cL,lx int32
var ly,lz,lA,au,cM,cN,lB,lC,gf,av,lD,gg,gh,cO,cP,lE int32
var lF,lG,lH,lI,lJ,lK,gi,lL,cQ,lM,gj,lN,lO,gk,lP,l int32
var lQ,aw,cR,cS,lR,lS,gl,ax,lT,gm,gn,cT,cU,lU,lV,lW int32
var lX,t,cV,cW,lY,lZ,gp,ay,l5,gq,gr,cX,cY,l6,l7,l8 int32
var l9,az,cZ,c0,ma,mb,gs,aA,mc,gt,gu,c1,c2,md,me,mf int32
var mg,gv,mh,gw,mi,d,mj,mk,aB,c3,c4,ml,mm,gx,aC,mn int32
var gy,gz,c5,c6,mo,mp,mq,mr,ms,mt,mu,mv,gA,u,c7,c8 int32
var mw,mx,gB,aD,my,gC,gD,c9,da,mz,mA,mB,mC,aE,db,dc int32
var mD,mE,gE,aF,mF,gF,gG,dd,de,mG,mH,mI,mJ,mK,v,mL int32
var gH,mM,gI,gJ,mN,g,gK,aG,gL,mO,mP,gM,G,gN,mQ,gO int32
var mR,mS,mT,df,dg,aH,mU,mV,h,mW,mX,w,mY,gP,x,dh int32
var di,mZ,m0,gQ,aI,m1,gR,gS,dj,dk,m2,m3,m4,m5,m6,dl int32
var dm,gT,m7,m8,gU,aJ,m9,gV,gW,dn,do,na,nb,gX,nc,nd int32
var y,ne,dp,dq,nf,ng,gY,aK,nh,gZ,g0,dr,ds,ni,nj,nk int32
var nl,aL,dt,du,nm,nn,g1,aM,no,g2,g3,dv,dw,np,nq,nr int32
var ns,nt,nu,nv,nw,nx,dx,dy,g4,ny,nz,g5,aN,nA,g6,g7 int32
var dz,dA,nB,nC,g8,nD,nE,g9,z,dB,dC,nF,nG,ha,aO,nH int32
var hb,hc,dD,dE,nI,nJ,nK,nL,nM,dF,dG,hd,nN,nO,he,aP int32
var nP,hf,hg,dH,dI,nQ,nR,hh,nS,nT,A,nU,dJ,dK,nV,nW int32
var hi,aQ,nX,hj,hk,dL,dM,nY,nZ,n0,n1,aR,dN,dO,n2,n3 int32
var hl,aS,n4,hm,hn,dP,dQ,n5,n6,n7,n8,n9,ho,hp,oa,hq int32
var hr,ob,oc,od,aT,dR,dS,oe,of,hs,aU,og,ht,hu,dT,dU int32
var oh,oi,oj,ok,hv,ol,aV,aW,om,aX,dV,dW,on,oo,hw,aY int32
var op,hx,hy,dX,dY,oq,or,os,ot,hz,ou,hA,hB,hC,hD,aZ int32
var dZ,d0,ov,ow,hE,a0,ox,hF,hG,d1,d2,oy,oz,oA,oB,oC int32
var oD,oE,oF,hH,B,d3,d4,oG,oH,hI,a1,oI,hJ,hK,d5,d6 int32
var oJ,oK,oL,oM,a2,d7,d8,oN,oO,hL,a3,oP,hM,hN,d9,ea int32
var oQ,oR,oS,oT,a4,eb,ec,oU,oV,hO,a5,oW,hP,hQ,ed,ee int32
var oX,oY,oZ,o0,hR,o1,hS,o2,o3,hT,hU,o4,o5,a6,ef,eg int32
var o6,o7,hV,a7,o8,hW,hX,eh,ei,o9,pa,pb,pc,pd,pe,hY int32
var pf,pg,ej,ph,pi,hZ,pj,a8,ek,el,pk,pl,h0,a9,pm,h1 int32
var h2,em,en,pn,po,pp,pq,ba,eo,ep,pr,ps,h3,bb,pt,h4 int32
var h5,eq,er,pu,pv,pw,px,bc,es,et,py,pz,h6,bd,pA,h7 int32
var h8,eu,ev,pB,pC,pD,pE,pF,pG,h9,pH int32
var pI,pJ,ia,ew,pK,pL,ib,pM,pN int64
var pO float64
H=0
ic=m.G0
id=m.G4
if ic-id<65536{goto a3
}
ie=m.G0
b=ie-128
m.G0=b
if l0==0{goto a
}
be= *_i32(a,uint32(l0))
if be==0{goto a
}
ex=int32(*_u8(a,uint32(be)+8))
if l3!=0{goto a4
}
a5:if ex&255==12{goto a6
}
bf=l0
bg=ex
a7:if bg&255==10{goto a8
}
c=bf
eA=bg
a9:switch eA&255{case 0:goto ba
case 1:goto bb
case 2:goto bc
case 3:goto bd
case 4:goto be
case 5:goto bf
case 6:goto bg
case 7:goto bh
case 8:goto bi
case 9:goto bj
default:}
ba=3
eo= *_i32(a,uint32(l1)+4)
if eo==0{goto d
}
ep= *_i32(a,uint32(l1))
if ep==0{goto d
}
if uint32(eo-1)<uint32(ba+ep){goto d
}
pr= *_i32(a,uint32(l1)+8)
eq=pr
er=ep
aa:base.MemoryCopy(m,eq+er,int32(9322856),ba)
pu= *_i32(a,uint32(l1)+8)
pv= *_i32(a,uint32(l1))
pw=0
*_u8(a,uint32(pu+pv+ba))=uint8(pw)
px= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=px+ba
a:m.G0=b+128
return
a3:base.Wasm_trap_unreachable()
for{}
a4:Fn9971(m,l1,be,0)
a=m.M
ig=m.ExcPending
if ig==0{goto a5
}
b:return
a6:ih= *_i32(a,uint32(l0))
ey= *_i32(a,uint32(ih))
*_i32(a,uint32(b)+112)=ey
ii=int32(*_u8(a,uint32(ey)+8))
bf=b+112
bg=ii
goto a7
a8:ij= *_i32(a,uint32(bf))
ez= *_i32(a,uint32(ij))
*_i32(a,uint32(b)+112)=ez+8
ik=int32(*_u8(a,uint32(ez)+16))
c=b+112
eA=ik
goto a9
ab:pF=int32(*_u8(a,uint32(d)+4))
if pF&64!=0{goto a
}
pG= *_i32(a,uint32(d))
h9=pG-1
*_i32(a,uint32(d))=h9
if h9!=0{goto a
}
Fn13315(m,d)
a=m.M
pH=m.ExcPending
if pH!=0{goto b
}
goto a
bk:bc=3
es= *_i32(a,uint32(l1)+4)
if es==0{goto e
}
et= *_i32(a,uint32(l1))
if et==0{goto e
}
if uint32(es-1)<uint32(bc+et){goto e
}
py= *_i32(a,uint32(l1)+8)
eu=py
ev=et
ac:base.MemoryCopy(m,eu+ev,int32(9490605),bc)
pB= *_i32(a,uint32(l1)+8)
pC= *_i32(a,uint32(l1))
pD=0
*_u8(a,uint32(pB+pC+bc))=uint8(pD)
pE= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=pE+bc
goto ab
ba:a8=15
ek= *_i32(a,uint32(l1)+4)
if ek==0{goto f
}
el= *_i32(a,uint32(l1))
if el==0{goto f
}
if uint32(ek-1)<uint32(a8+el){goto f
}
pk= *_i32(a,uint32(l1)+8)
em=pk
en=el
ad:base.MemoryCopy(m,em+en,int32(9511066),a8)
pn= *_i32(a,uint32(l1)+8)
po= *_i32(a,uint32(l1))
pp=0
*_u8(a,uint32(pn+po+a8))=uint8(pp)
pq= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=pq+a8
goto a
bj:pd= *_i32(a,uint32(c))
pe= *_i32(a,uint32(pd))
pM=int64(*_i32(a,uint32(pe)+16))
hY=Fn13327(m,28094152,pM)
a=m.M
if hY==0{goto bl
}
pf= *_i32(a,uint32(hY))
pg= *_i32(a,uint32(pf)+8)
ej=pg
bm:ph= *_i32(a,uint32(c))
pi= *_i32(a,uint32(ph))
pN= *_i64(a,uint32(pi)+8)
if ej!=0{goto bn
}
hZ=8707961
bo: *_i32(a,uint32(b)+104)=hZ
*_i64(a,uint32(b)+96)=pN
Fn9948(m,l1,9521430,b+96)
a=m.M
pj=m.ExcPending
if pj!=0{goto b
}
goto a
bi:lg= *_i32(a,uint32(c))
cD= *_i32(a,uint32(lg))
F= *_i32(a,uint32(cD)+16)
lh=int32(*_u8(a,uint32(F)))
if lh==1{goto ae
}
li= *_i32(a,uint32(cD)+12)
if 0<=li{goto ae
}
ar=6
cE= *_i32(a,uint32(l1)+4)
if cE==0{goto g
}
cF= *_i32(a,uint32(l1))
if cF==0{goto g
}
if uint32(cE-1)<uint32(ar+cF){goto g
}
lj= *_i32(a,uint32(l1)+8)
cG=lj
cH=cF
af:base.MemoryCopy(m,cG+cH,int32(9604568),ar)
lm= *_i32(a,uint32(l1)+8)
ln= *_i32(a,uint32(l1))
lo=0
*_u8(a,uint32(lm+ln+ar))=uint8(lo)
lp= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=lp+ar
lq= *_i32(a,uint32(c))
lr= *_i32(a,uint32(lq))
ls= *_i32(a,uint32(lr)+16)
lt= *_i32(a,uint32(ls)+4)
gb=lt+20
s=Fn37997(m,gb)
a=m.M
cI= *_i32(a,uint32(l1)+4)
if cI==0{goto h
}
cJ= *_i32(a,uint32(l1))
if cJ==0{goto h
}
if uint32(cI-1)<uint32(s+cJ){goto h
}
lu= *_i32(a,uint32(l1)+8)
cK=lu
cL=cJ
ag:if s!=0{goto bp
}
bq:lx= *_i32(a,uint32(l1)+8)
ly= *_i32(a,uint32(l1))
lz=0
*_u8(a,uint32(lx+ly+s))=uint8(lz)
lA= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=lA+s
au=26
cM= *_i32(a,uint32(l1)+4)
if cM==0{goto i
}
cN= *_i32(a,uint32(l1))
if cN==0{goto i
}
if uint32(cM-1)<uint32(au+cN){goto i
}
lB= *_i32(a,uint32(l1)+8)
cO=lB
cP=cN
ah:base.MemoryCopy(m,cO+cP,int32(8390746),au)
lE= *_i32(a,uint32(l1)+8)
lF= *_i32(a,uint32(l1))
lG=0
*_u8(a,uint32(lE+lF+au))=uint8(lG)
lH= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=lH+au
goto a
bh:jJ= *_i32(a,uint32(c))
e= *_i32(a,uint32(jJ))
jK=int32(*_u8(a,uint32(e)+4))
if int32(uint32(jK&32)>>5)==0{goto br
}
ap=3
cz= *_i32(a,uint32(l1)+4)
if cz==0{goto j
}
cA= *_i32(a,uint32(l1))
if cA==0{goto j
}
if uint32(cz-1)<uint32(ap+cA){goto j
}
k9= *_i32(a,uint32(l1)+8)
cB=k9
cC=cA
ai:base.MemoryCopy(m,cB+cC,int32(9490605),ap)
lc= *_i32(a,uint32(l1)+8)
ld= *_i32(a,uint32(l1))
le=0
*_u8(a,uint32(lc+ld+ap))=uint8(le)
lf= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=lf+ap
goto a
bg:iK= *_i32(a,uint32(c))
C= *_i32(a,uint32(iK))
iL= *_i32(a,uint32(l4)+32)
if iL!=0{goto bs
}
eN= *_i32(a,uint32(l4)+4)
iT= *_i32(a,uint32(C)+16)
if uint32(iT)<=uint32(eN){goto bt
}
j=Fn9322(m,C+20,eN,23639993,7)
a=m.M
jk=m.ExcPending
if jk!=0{goto b
}
jl=39
bJ= *_i32(a,uint32(l1)+4)
if bJ==0{goto k
}
bK= *_i32(a,uint32(l1))
if bK==0{goto k
}
e3=1
if uint32(bJ-e3)<uint32(bK+e3){goto k
}
jm= *_i32(a,uint32(l1)+8)
bL=jm
bM=bK
aj: *_u8(a,uint32(bL+bM))=uint8(jl)
jp= *_i32(a,uint32(l1)+8)
jq= *_i32(a,uint32(l1))
e7=1
jr=0
*_u8(a,uint32(jp+jq+e7))=uint8(jr)
js= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=js+e7
p= *_i32(a,uint32(j)+16)
bN= *_i32(a,uint32(l1)+4)
if bN==0{goto l
}
bO= *_i32(a,uint32(l1))
if bO==0{goto l
}
if uint32(bN-1)<uint32(p+bO){goto l
}
jt= *_i32(a,uint32(l1)+8)
bP=jt
bQ=bO
ak:if p!=0{goto bu
}
bv:jw= *_i32(a,uint32(l1)+8)
jx= *_i32(a,uint32(l1))
jy=0
*_u8(a,uint32(jw+jx+p))=uint8(jy)
jz= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=jz+p
V=4
bR= *_i32(a,uint32(l1)+4)
if bR==0{goto m
}
bS= *_i32(a,uint32(l1))
if bS==0{goto m
}
if uint32(bR-1)<uint32(V+bS){goto m
}
jA= *_i32(a,uint32(l1)+8)
bT=jA
bU=bS
al:base.MemoryCopy(m,bT+bU,int32(9490591),V)
jD= *_i32(a,uint32(l1)+8)
jE= *_i32(a,uint32(l1))
jF=0
*_u8(a,uint32(jD+jE+V))=uint8(jF)
jG= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=jG+V
fe= *_i32(a,uint32(j)+4)
if fe&64!=0{goto a
}
jH= *_i32(a,uint32(j))
ff=jH-1
*_i32(a,uint32(j))=ff
if ff!=0{goto a
}
if fe&128!=0{goto bw
}
Fn11415(m,j)
a=m.M
jI=m.ExcPending
if jI!=0{goto b
}
goto a
bf:iI= *_i32(a,uint32(c))
pO= *_f64(a,uint32(iI))
pJ= *(*int64)(unsafe.Add(a,_consts[65]))
*_u32(a,uint32(b)+16)=uint32(pJ)
*_f64(a,uint32(b)+24)=pO
Fn9948(m,l1,9277368,b+16)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto b
}
goto a
be:iG= *_i32(a,uint32(c))
pI= *_i64(a,uint32(iG))
*_i64(a,uint32(b))=pI
Fn9948(m,l1,9012999,b)
a=m.M
iH=m.ExcPending
if iH!=0{goto b
}
goto a
bb:N=4
bp= *_i32(a,uint32(l1)+4)
if bp==0{goto n
}
bq= *_i32(a,uint32(l1))
if bq==0{goto n
}
if uint32(bp-1)<uint32(N+bq){goto n
}
iz= *_i32(a,uint32(l1)+8)
br=iz
bs=bq
am:base.MemoryCopy(m,br+bs,int32(9260975),N)
iC= *_i32(a,uint32(l1)+8)
iD= *_i32(a,uint32(l1))
iE=0
*_u8(a,uint32(iC+iD+N))=uint8(iE)
iF= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=iF+N
goto a
bc:K=5
bl= *_i32(a,uint32(l1)+4)
if bl==0{goto o
}
bm= *_i32(a,uint32(l1))
if bm==0{goto o
}
if uint32(bl-1)<uint32(K+bm){goto o
}
is= *_i32(a,uint32(l1)+8)
bn=is
bo=bm
an:base.MemoryCopy(m,bn+bo,int32(9294062),K)
iv= *_i32(a,uint32(l1)+8)
iw= *_i32(a,uint32(l1))
ix=0
*_u8(a,uint32(iv+iw+K))=uint8(ix)
iy= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=iy+K
goto a
bd:I=4
bh= *_i32(a,uint32(l1)+4)
if bh==0{goto p
}
bi= *_i32(a,uint32(l1))
if bi==0{goto p
}
if uint32(bh-1)<uint32(I+bi){goto p
}
il= *_i32(a,uint32(l1)+8)
bj=il
bk=bi
ao:base.MemoryCopy(m,bj+bk,int32(9289887),I)
io= *_i32(a,uint32(l1)+8)
ip= *_i32(a,uint32(l1))
iq=0
*_u8(a,uint32(io+ip+I))=uint8(iq)
ir= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ir+I
goto a
p:im= *_i32(a,uint32(l1)+8)
eB=1028
J=Fn38025(m,im,bh+eB)
a=m.M
*_i32(a,uint32(l1)+8)=J
in= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=in+eB
eC= *_i32(a,uint32(l1))
if eC!=0{bj=J
bk=eC
goto ao
}
eD=0
*_u8(a,uint32(J))=uint8(eD)
bj=J
bk=eD
goto ao
o:it= *_i32(a,uint32(l1)+8)
eE=1029
L=Fn38025(m,it,bl+eE)
a=m.M
*_i32(a,uint32(l1)+8)=L
iu= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=iu+eE
eF= *_i32(a,uint32(l1))
if eF!=0{bn=L
bo=eF
goto an
}
eG=0
*_u8(a,uint32(L))=uint8(eG)
bn=L
bo=eG
goto an
n:iA= *_i32(a,uint32(l1)+8)
eH=1028
O=Fn38025(m,iA,bp+eH)
a=m.M
*_i32(a,uint32(l1)+8)=O
iB= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=iB+eH
eI= *_i32(a,uint32(l1))
if eI!=0{br=O
bs=eI
goto am
}
eJ=0
*_u8(a,uint32(O))=uint8(eJ)
br=O
bs=eJ
goto am
bs:n= *_i32(a,uint32(C)+16)
bt= *_i32(a,uint32(l1)+4)
if bt==0{goto q
}
bu= *_i32(a,uint32(l1))
if bu==0{goto q
}
if uint32(bt-1)<uint32(n+bu){goto q
}
iM= *_i32(a,uint32(l1)+8)
bv=iM
bw=bu
ap:if n!=0{goto bx
}
by:iP= *_i32(a,uint32(l1)+8)
iQ= *_i32(a,uint32(l1))
iR=0
*_u8(a,uint32(iP+iQ+n))=uint8(iR)
iS= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=iS+n
goto a
q:iN= *_i32(a,uint32(l1)+8)
eK=n+1024
P=Fn38025(m,iN,bt+eK)
a=m.M
*_i32(a,uint32(l1)+8)=P
iO= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=iO+eK
eL= *_i32(a,uint32(l1))
if eL!=0{bv=P
bw=eL
goto ap
}
eM=0
*_u8(a,uint32(P))=uint8(eM)
bv=P
bw=eM
goto ap
bx:base.MemoryCopy(m,bv+bw,C+20,n)
goto by
bt:i=Fn9327(m,C,23639993,7)
a=m.M
iU=m.ExcPending
if iU!=0{goto b
}
iV=39
bx= *_i32(a,uint32(l1)+4)
if bx==0{goto r
}
by= *_i32(a,uint32(l1))
if by==0{goto r
}
eO=1
if uint32(bx-eO)<uint32(by+eO){goto r
}
iW= *_i32(a,uint32(l1)+8)
bz=iW
bA=by
aq: *_u8(a,uint32(bz+bA))=uint8(iV)
iZ= *_i32(a,uint32(l1)+8)
i0= *_i32(a,uint32(l1))
eS=1
i1=0
*_u8(a,uint32(iZ+i0+eS))=uint8(i1)
i2= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i2+eS
o= *_i32(a,uint32(i)+16)
bB= *_i32(a,uint32(l1)+4)
if bB==0{goto s
}
bC= *_i32(a,uint32(l1))
if bC==0{goto s
}
if uint32(bB-1)<uint32(o+bC){goto s
}
i3= *_i32(a,uint32(l1)+8)
bD=i3
bE=bC
ar:if o!=0{goto bz
}
bA:i6= *_i32(a,uint32(l1)+8)
i7= *_i32(a,uint32(l1))
i8=0
*_u8(a,uint32(i6+i7+o))=uint8(i8)
i9= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i9+o
ja=39
bF= *_i32(a,uint32(l1)+4)
if bF==0{goto t
}
bG= *_i32(a,uint32(l1))
if bG==0{goto t
}
eW=1
if uint32(bF-eW)<uint32(bG+eW){goto t
}
jb= *_i32(a,uint32(l1)+8)
bH=jb
bI=bG
as: *_u8(a,uint32(bH+bI))=uint8(ja)
je= *_i32(a,uint32(l1)+8)
jf= *_i32(a,uint32(l1))
e0=1
jg=0
*_u8(a,uint32(je+jf+e0))=uint8(jg)
jh= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=jh+e0
e1= *_i32(a,uint32(i)+4)
if e1&64!=0{goto a
}
ji= *_i32(a,uint32(i))
e2=ji-1
*_i32(a,uint32(i))=e2
if e2!=0{goto a
}
if e1&128!=0{goto bB
}
Fn11415(m,i)
a=m.M
jj=m.ExcPending
if jj!=0{goto b
}
goto a
r:iX= *_i32(a,uint32(l1)+8)
eP=1025
Q=Fn38025(m,iX,bx+eP)
a=m.M
*_i32(a,uint32(l1)+8)=Q
iY= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=iY+eP
eQ= *_i32(a,uint32(l1))
if eQ!=0{bz=Q
bA=eQ
goto aq
}
eR=0
*_u8(a,uint32(Q))=uint8(eR)
bz=Q
bA=eR
goto aq
s:i4= *_i32(a,uint32(l1)+8)
eT=o+1024
R=Fn38025(m,i4,bB+eT)
a=m.M
*_i32(a,uint32(l1)+8)=R
i5= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=i5+eT
eU= *_i32(a,uint32(l1))
if eU!=0{bD=R
bE=eU
goto ar
}
eV=0
*_u8(a,uint32(R))=uint8(eV)
bD=R
bE=eV
goto ar
bz:base.MemoryCopy(m,bD+bE,i+20,o)
goto bA
t:jc= *_i32(a,uint32(l1)+8)
eX=1025
S=Fn38025(m,jc,bF+eX)
a=m.M
*_i32(a,uint32(l1)+8)=S
jd= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=jd+eX
eY= *_i32(a,uint32(l1))
if eY!=0{bH=S
bI=eY
goto as
}
eZ=0
*_u8(a,uint32(S))=uint8(eZ)
bH=S
bI=eZ
goto as
bB:Fn38023(m,i)
a=m.M
goto a
k:jn= *_i32(a,uint32(l1)+8)
e4=1025
T=Fn38025(m,jn,bJ+e4)
a=m.M
*_i32(a,uint32(l1)+8)=T
jo= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=jo+e4
e5= *_i32(a,uint32(l1))
if e5!=0{bL=T
bM=e5
goto aj
}
e6=0
*_u8(a,uint32(T))=uint8(e6)
bL=T
bM=e6
goto aj
l:ju= *_i32(a,uint32(l1)+8)
e8=p+1024
U=Fn38025(m,ju,bN+e8)
a=m.M
*_i32(a,uint32(l1)+8)=U
jv= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=jv+e8
e9= *_i32(a,uint32(l1))
if e9!=0{bP=U
bQ=e9
goto ak
}
fa=0
*_u8(a,uint32(U))=uint8(fa)
bP=U
bQ=fa
goto ak
bu:base.MemoryCopy(m,bP+bQ,j+20,p)
goto bv
m:jB= *_i32(a,uint32(l1)+8)
fb=1028
W=Fn38025(m,jB,bR+fb)
a=m.M
*_i32(a,uint32(l1)+8)=W
jC= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=jC+fb
fc= *_i32(a,uint32(l1))
if fc!=0{bT=W
bU=fc
goto al
}
fd=0
*_u8(a,uint32(W))=uint8(fd)
bT=W
bU=fd
goto al
bw:Fn38023(m,j)
a=m.M
goto a
br:if l3!=0{goto bC
}
jS=91
bZ= *_i32(a,uint32(l1)+4)
if bZ==0{goto u
}
b0= *_i32(a,uint32(l1))
if b0==0{goto u
}
fj=1
if uint32(bZ-fj)<uint32(b0+fj){goto u
}
jT= *_i32(a,uint32(l1)+8)
b1=jT
b2=b0
at: *_u8(a,uint32(b1+b2))=uint8(jS)
jW= *_i32(a,uint32(l1)+8)
jX= *_i32(a,uint32(l1))
fn=1
jY=0
*_u8(a,uint32(jW+jX+fn))=uint8(jY)
jZ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=jZ+fn
bD:j0= *_i32(a,uint32(l4)+8)
if l2<=j0{goto bE
}
am=3
cr= *_i32(a,uint32(l1)+4)
if cr==0{goto v
}
cs= *_i32(a,uint32(l1))
if cs==0{goto v
}
if uint32(cr-1)<uint32(am+cs){goto v
}
kV= *_i32(a,uint32(l1)+8)
ct=kV
cu=cs
au:base.MemoryCopy(m,ct+cu,int32(9490605),am)
kY= *_i32(a,uint32(l1)+8)
kZ= *_i32(a,uint32(l1))
k0=0
*_u8(a,uint32(kY+kZ+am))=uint8(k0)
k1= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=k1+am
av:if l3!=0{goto bF
}
fZ=93
bG:cv= *_i32(a,uint32(l1)+4)
if cv==0{goto w
}
cw= *_i32(a,uint32(l1))
if cw==0{goto w
}
f0=1
if uint32(cv-f0)<uint32(cw+f0){goto w
}
k2= *_i32(a,uint32(l1)+8)
cx=k2
cy=cw
aw: *_u8(a,uint32(cx+cy))=uint8(fZ)
k5= *_i32(a,uint32(l1)+8)
k6= *_i32(a,uint32(l1))
f4=1
k7=0
*_u8(a,uint32(k5+k6+f4))=uint8(k7)
k8= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=k8+f4
goto a
bC:X=7
bV= *_i32(a,uint32(l1)+4)
if bV==0{goto x
}
bW= *_i32(a,uint32(l1))
if bW==0{goto x
}
if uint32(bV-1)<uint32(X+bW){goto x
}
jL= *_i32(a,uint32(l1)+8)
bX=jL
bY=bW
ax:base.MemoryCopy(m,bX+bY,int32(9560624),X)
jO= *_i32(a,uint32(l1)+8)
jP= *_i32(a,uint32(l1))
jQ=0
*_u8(a,uint32(jO+jP+X))=uint8(jQ)
jR= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=jR+X
goto bD
x:jM= *_i32(a,uint32(l1)+8)
fg=1031
Y=Fn38025(m,jM,bV+fg)
a=m.M
*_i32(a,uint32(l1)+8)=Y
jN= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=jN+fg
fh= *_i32(a,uint32(l1))
if fh!=0{bX=Y
bY=fh
goto ax
}
fi=0
*_u8(a,uint32(Y))=uint8(fi)
bX=Y
bY=fi
goto ax
u:jU= *_i32(a,uint32(l1)+8)
fk=1025
Z=Fn38025(m,jU,bZ+fk)
a=m.M
*_i32(a,uint32(l1)+8)=Z
jV= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=jV+fk
fl= *_i32(a,uint32(l1))
if fl!=0{b1=Z
b2=fl
goto at
}
fm=0
*_u8(a,uint32(Z))=uint8(fm)
b1=Z
b2=fm
goto at
bE:q=l2<<4
j1= *_i32(a,uint32(l4)+28)
fo=q+j1
*_i64(a,uint32(fo)+4)=0
j2= *_i32(a,uint32(l4))
*_i32(a,uint32(fo)+12)=j2
fp= *_i32(a,uint32(e)+4)
if fp&96==0{goto bH
}
bI:fq= *_i32(a,uint32(e)+20)
if fq!=0{goto bJ
}
bK:fT= *_i32(a,uint32(e)+4)
if fT&96==32{goto bL
}
bM:kS= *_i32(a,uint32(e)+24)
if kS==0{goto av
}
fU= *_i32(a,uint32(l1))
if 2<=uint32(fU){goto bN
}
bO:goto av
bH: *_i32(a,uint32(e)+4)=fp|32
goto bI
bJ:j3= *_i32(a,uint32(e)+16)
f=j3
D=H
fr=fq
fs=H
bP:j4=int32(*_u8(a,uint32(e)+8))
if j4&4!=0{goto bQ
}
ft=f+32
fu= *_i32(a,uint32(f)+24)
ia= *_i64(a,uint32(f)+16)
j5=int32(*_u8(a,uint32(f)+8))
if j5!=12{aa=f
b3=D
ew=ia
b4=ft
E=fu
goto ay
}
j6= *_i32(a,uint32(f))
aa=j6
b3=D
ew=ia
b4=ft
E=fu
ay:j7=int32(*_u8(a,uint32(aa)+8))
if j7!=0{goto bR
}
bS:fS=fr-1
if fS!=0{f=b4
D=b3
fr=fS
fs=E
goto bP
}
goto bK
bQ:aa=f
b3=D+1
ew=base.I64_extend_i32_u(D)
b4=f+16
E=fs
goto ay
bR: *_i32(a,uint32(b)+124)=aa
b5= *_i32(a,uint32(l4)+28)
b6=b5+q
ab= *_i32(a,uint32(b6)+4)
j8= *_i32(a,uint32(b6)+8)
if ab<j8{ai=ab
aj=b5
goto az
}
j9= *_i32(a,uint32(b6)+12)
if j9<=ab{ai=ab
aj=b5
goto az
}
if E==0{goto bT
}
k=Fn9327(m,E,23639993,7)
a=m.M
kb=m.ExcPending
if kb!=0{goto b
}
kc=39
b7= *_i32(a,uint32(l1)+4)
if b7==0{goto y
}
b8= *_i32(a,uint32(l1))
if b8==0{goto y
}
fv=1
if uint32(b7-fv)<uint32(b8+fv){goto y
}
kd= *_i32(a,uint32(l1)+8)
b9=kd
ca=b8
aA: *_u8(a,uint32(b9+ca))=uint8(kc)
kg= *_i32(a,uint32(l1)+8)
kh= *_i32(a,uint32(l1))
fz=1
ki=0
*_u8(a,uint32(kg+kh+fz))=uint8(ki)
kj= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=kj+fz
r= *_i32(a,uint32(k)+16)
cb= *_i32(a,uint32(l1)+4)
if cb==0{goto z
}
cc= *_i32(a,uint32(l1))
if cc==0{goto z
}
if uint32(cb-1)<uint32(r+cc){goto z
}
kk= *_i32(a,uint32(l1)+8)
cd=kk
ce=cc
aB:if r!=0{goto bU
}
bV:kn= *_i32(a,uint32(l1)+8)
ko= *_i32(a,uint32(l1))
kp=0
*_u8(a,uint32(kn+ko+r))=uint8(kp)
kq= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=kq+r
ae=5
cf= *_i32(a,uint32(l1)+4)
if cf==0{goto A
}
cg= *_i32(a,uint32(l1))
if cg==0{goto A
}
if uint32(cf-1)<uint32(ae+cg){goto A
}
kr= *_i32(a,uint32(l1)+8)
ch=kr
ci=cg
aC:base.MemoryCopy(m,ch+ci,int32(9611016),ae)
ku= *_i32(a,uint32(l1)+8)
kv= *_i32(a,uint32(l1))
kw=0
*_u8(a,uint32(ku+kv+ae))=uint8(kw)
kx= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=kx+ae
fG= *_i32(a,uint32(k)+4)
if fG&64!=0{goto c
}
ky= *_i32(a,uint32(k))
fH=ky-1
*_i32(a,uint32(k))=fH
if fH!=0{goto c
}
if fG&128!=0{goto bW
}
Fn11415(m,k)
a=m.M
kz=m.ExcPending
if kz!=0{goto b
}
c:Fn9977(m,b+124,l1,l2+2,l3,l4)
a=m.M
kA=m.ExcPending
if kA!=0{goto b
}
ag=2
cj= *_i32(a,uint32(l1)+4)
if cj==0{goto B
}
ck= *_i32(a,uint32(l1))
if ck==0{goto B
}
if uint32(cj-1)<uint32(ag+ck){goto B
}
kB= *_i32(a,uint32(l1)+8)
cl=kB
cm=ck
aD:base.MemoryCopy(m,cl+cm,int32(9716809),ag)
kE= *_i32(a,uint32(l1)+8)
kF= *_i32(a,uint32(l1))
kG=0
*_u8(a,uint32(kE+kF+ag))=uint8(kG)
kH= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=kH+ag
fL= *_i32(a,uint32(l4)+28)
kI= *_i32(a,uint32(fL+q)+4)
ai=kI
aj=fL
az:kJ= *_i32(a,uint32(q+aj)+12)
if kJ==ai{goto bX
}
fQ=ai
fR=aj
bY: *_i32(a,uint32(q+fR)+4)=fQ+1
goto bS
bT: *_i64(a,uint32(b)+32)=ew
Fn9948(m,l1,9610994,b+32)
a=m.M
ka=m.ExcPending
if ka!=0{goto b
}
goto c
y:ke= *_i32(a,uint32(l1)+8)
fw=1025
ac=Fn38025(m,ke,b7+fw)
a=m.M
*_i32(a,uint32(l1)+8)=ac
kf= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=kf+fw
fx= *_i32(a,uint32(l1))
if fx!=0{b9=ac
ca=fx
goto aA
}
fy=0
*_u8(a,uint32(ac))=uint8(fy)
b9=ac
ca=fy
goto aA
z:kl= *_i32(a,uint32(l1)+8)
fA=r+1024
ad=Fn38025(m,kl,cb+fA)
a=m.M
*_i32(a,uint32(l1)+8)=ad
km= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=km+fA
fB= *_i32(a,uint32(l1))
if fB!=0{cd=ad
ce=fB
goto aB
}
fC=0
*_u8(a,uint32(ad))=uint8(fC)
cd=ad
ce=fC
goto aB
bU:base.MemoryCopy(m,cd+ce,k+20,r)
goto bV
A:ks= *_i32(a,uint32(l1)+8)
fD=1029
af=Fn38025(m,ks,cf+fD)
a=m.M
*_i32(a,uint32(l1)+8)=af
kt= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=kt+fD
fE= *_i32(a,uint32(l1))
if fE!=0{ch=af
ci=fE
goto aC
}
fF=0
*_u8(a,uint32(af))=uint8(fF)
ch=af
ci=fF
goto aC
bW:Fn38023(m,k)
a=m.M
goto c
B:kC= *_i32(a,uint32(l1)+8)
fI=1026
ah=Fn38025(m,kC,cj+fI)
a=m.M
*_i32(a,uint32(l1)+8)=ah
kD= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=kD+fI
fJ= *_i32(a,uint32(l1))
if fJ!=0{cl=ah
cm=fJ
goto aD
}
fK=0
*_u8(a,uint32(ah))=uint8(fK)
cl=ah
cm=fK
goto aD
bX:ak=5
cn= *_i32(a,uint32(l1)+4)
if cn==0{goto C
}
co= *_i32(a,uint32(l1))
if co==0{goto C
}
if uint32(cn-1)<uint32(ak+co){goto C
}
kK= *_i32(a,uint32(l1)+8)
cp=kK
cq=co
aE:base.MemoryCopy(m,cp+cq,int32(9716798),ak)
kN= *_i32(a,uint32(l1)+8)
kO= *_i32(a,uint32(l1))
kP=0
*_u8(a,uint32(kN+kO+ak))=uint8(kP)
kQ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=kQ+ak
fP= *_i32(a,uint32(l4)+28)
kR= *_i32(a,uint32(fP+q)+4)
fQ=kR
fR=fP
goto bY
C:kL= *_i32(a,uint32(l1)+8)
fM=1029
al=Fn38025(m,kL,cn+fM)
a=m.M
*_i32(a,uint32(l1)+8)=al
kM= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=kM+fM
fN= *_i32(a,uint32(l1))
if fN!=0{cp=al
cq=fN
goto aE
}
fO=0
*_u8(a,uint32(al))=uint8(fO)
cp=al
cq=fO
goto aE
bL: *_i32(a,uint32(e)+4)=fT& -97
goto bM
bN:fV=fU-2
*_i32(a,uint32(l1))=fV
kT= *_i32(a,uint32(l1)+8)
kU=0
*_u8(a,uint32(kT+fV))=uint8(kU)
goto bO
v:kW= *_i32(a,uint32(l1)+8)
fW=1027
an=Fn38025(m,kW,cr+fW)
a=m.M
*_i32(a,uint32(l1)+8)=an
kX= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=kX+fW
fX= *_i32(a,uint32(l1))
if fX!=0{ct=an
cu=fX
goto au
}
fY=0
*_u8(a,uint32(an))=uint8(fY)
ct=an
cu=fY
goto au
bF:fZ=41
goto bG
w:k3= *_i32(a,uint32(l1)+8)
f1=1025
ao=Fn38025(m,k3,cv+f1)
a=m.M
*_i32(a,uint32(l1)+8)=ao
k4= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=k4+f1
f2= *_i32(a,uint32(l1))
if f2!=0{cx=ao
cy=f2
goto aw
}
f3=0
*_u8(a,uint32(ao))=uint8(f3)
cx=ao
cy=f3
goto aw
j:la= *_i32(a,uint32(l1)+8)
f5=1027
aq=Fn38025(m,la,cz+f5)
a=m.M
*_i32(a,uint32(l1)+8)=aq
lb= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=lb+f5
f6= *_i32(a,uint32(l1))
if f6!=0{cB=aq
cC=f6
goto ai
}
f7=0
*_u8(a,uint32(aq))=uint8(f7)
cB=aq
cC=f7
goto ai
ae:lI=int32(*_u8(a,uint32(F)+19))
if lI&16!=0{goto bZ
}
d=Fn9962(m,c,1)
a=m.M
mj=m.ExcPending
if mj!=0{goto b
}
if d!=0{goto b0
}
aZ=6
dZ= *_i32(a,uint32(l1)+4)
if dZ==0{goto D
}
d0= *_i32(a,uint32(l1))
if d0==0{goto D
}
if uint32(dZ-1)<uint32(aZ+d0){goto D
}
ov= *_i32(a,uint32(l1)+8)
d1=ov
d2=d0
aF:base.MemoryCopy(m,d1+d2,int32(9604568),aZ)
oy= *_i32(a,uint32(l1)+8)
oz= *_i32(a,uint32(l1))
oA=0
*_u8(a,uint32(oy+oz+aZ))=uint8(oA)
oB= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=oB+aZ
oC= *_i32(a,uint32(c))
oD= *_i32(a,uint32(oC))
oE= *_i32(a,uint32(oD)+16)
oF= *_i32(a,uint32(oE)+4)
hH=oF+20
B=Fn37997(m,hH)
a=m.M
d3= *_i32(a,uint32(l1)+4)
if d3==0{goto E
}
d4= *_i32(a,uint32(l1))
if d4==0{goto E
}
if uint32(d3-1)<uint32(B+d4){goto E
}
oG= *_i32(a,uint32(l1)+8)
d5=oG
d6=d4
aG:if B!=0{goto b1
}
b2:oJ= *_i32(a,uint32(l1)+8)
oK= *_i32(a,uint32(l1))
oL=0
*_u8(a,uint32(oJ+oK+B))=uint8(oL)
oM= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=oM+B
a2=3
d7= *_i32(a,uint32(l1)+4)
if d7==0{goto F
}
d8= *_i32(a,uint32(l1))
if d8==0{goto F
}
if uint32(d7-1)<uint32(a2+d8){goto F
}
oN= *_i32(a,uint32(l1)+8)
d9=oN
ea=d8
aH:base.MemoryCopy(m,d9+ea,int32(9603524),a2)
oQ= *_i32(a,uint32(l1)+8)
oR= *_i32(a,uint32(l1))
oS=0
*_u8(a,uint32(oQ+oR+a2))=uint8(oS)
oT= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=oT+a2
b3:a4=3
eb= *_i32(a,uint32(l1)+4)
if eb==0{goto G
}
ec= *_i32(a,uint32(l1))
if ec==0{goto G
}
if uint32(eb-1)<uint32(a4+ec){goto G
}
oU= *_i32(a,uint32(l1)+8)
ed=oU
ee=ec
aI:base.MemoryCopy(m,ed+ee,int32(9490605),a4)
oX= *_i32(a,uint32(l1)+8)
oY= *_i32(a,uint32(l1))
oZ=0
*_u8(a,uint32(oX+oY+a4))=uint8(oZ)
o0= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=o0+a4
b4:hR= *_i32(a,uint32(l1))
if uint32(hR)<3{goto H
}
o1= *_i32(a,uint32(l1)+8)
hS=o1+hR
o2=int32(*_u8(a,uint32(hS-2)))
switch o2-44{case 0,15:goto b5
default:}
H:a6=2
ef= *_i32(a,uint32(l1)+4)
if ef==0{goto I
}
eg= *_i32(a,uint32(l1))
if eg==0{goto I
}
if uint32(ef-1)<uint32(a6+eg){goto I
}
o6= *_i32(a,uint32(l1)+8)
eh=o6
ei=eg
aJ:base.MemoryCopy(m,eh+ei,int32(8390770),a6)
o9= *_i32(a,uint32(l1)+8)
pa= *_i32(a,uint32(l1))
pb=0
*_u8(a,uint32(o9+pa+a6))=uint8(pb)
pc= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=pc+a6
if d==0{goto a
}
goto ab
g:lk= *_i32(a,uint32(l1)+8)
f8=1030
as=Fn38025(m,lk,cE+f8)
a=m.M
*_i32(a,uint32(l1)+8)=as
ll= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=ll+f8
f9= *_i32(a,uint32(l1))
if f9!=0{cG=as
cH=f9
goto af
}
ga=0
*_u8(a,uint32(as))=uint8(ga)
cG=as
cH=ga
goto af
h:lv= *_i32(a,uint32(l1)+8)
gc=s+1024
at=Fn38025(m,lv,cI+gc)
a=m.M
*_i32(a,uint32(l1)+8)=at
lw= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=lw+gc
gd= *_i32(a,uint32(l1))
if gd!=0{cK=at
cL=gd
goto ag
}
ge=0
*_u8(a,uint32(at))=uint8(ge)
cK=at
cL=ge
goto ag
bp:base.MemoryCopy(m,cK+cL,gb,s)
goto bq
i:lC= *_i32(a,uint32(l1)+8)
gf=1050
av=Fn38025(m,lC,cM+gf)
a=m.M
*_i32(a,uint32(l1)+8)=av
lD= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=lD+gf
gg= *_i32(a,uint32(l1))
if gg!=0{cO=av
cP=gg
goto ah
}
gh=0
*_u8(a,uint32(av))=uint8(gh)
cO=av
cP=gh
goto ah
bZ:lJ= *_i32(a,uint32(F)+4)
lK= *_i32(a,uint32(cD)+32)
gi=20
*_i32(a,uint32(b)+84)=lK+gi
*_i32(a,uint32(b)+80)=lJ+gi
Fn9948(m,l1,8609515,b+80)
a=m.M
lL=m.ExcPending
if lL!=0{goto b
}
cQ= *_i32(a,uint32(F)+348)
if cQ==0{goto a
}
lM= *_i32(a,uint32(c))
gj= *_i32(a,uint32(lM))
if cQ==4{goto b6
}
gk=cQ
b7:if gk!=6{goto a
}
lP= *_i32(a,uint32(gj)+48)
l=Fn9327(m,lP,23639993,7)
a=m.M
lQ=m.ExcPending
if lQ!=0{goto b
}
aw=2
cR= *_i32(a,uint32(l1)+4)
if cR==0{goto J
}
cS= *_i32(a,uint32(l1))
if cS==0{goto J
}
if uint32(cR-1)<uint32(aw+cS){goto J
}
lR= *_i32(a,uint32(l1)+8)
cT=lR
cU=cS
aK:base.MemoryCopy(m,cT+cU,int32(9580888),aw)
lU= *_i32(a,uint32(l1)+8)
lV= *_i32(a,uint32(l1))
lW=0
*_u8(a,uint32(lU+lV+aw))=uint8(lW)
lX= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=lX+aw
t= *_i32(a,uint32(l)+16)
cV= *_i32(a,uint32(l1)+4)
if cV==0{goto K
}
cW= *_i32(a,uint32(l1))
if cW==0{goto K
}
if uint32(cV-1)<uint32(t+cW){goto K
}
lY= *_i32(a,uint32(l1)+8)
cX=lY
cY=cW
aL:if t!=0{goto b8
}
b9:l6= *_i32(a,uint32(l1)+8)
l7= *_i32(a,uint32(l1))
l8=0
*_u8(a,uint32(l6+l7+t))=uint8(l8)
l9= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=l9+t
az=2
cZ= *_i32(a,uint32(l1)+4)
if cZ==0{goto L
}
c0= *_i32(a,uint32(l1))
if c0==0{goto L
}
if uint32(cZ-1)<uint32(az+c0){goto L
}
ma= *_i32(a,uint32(l1)+8)
c1=ma
c2=c0
aM:base.MemoryCopy(m,c1+c2,int32(9558846),az)
md= *_i32(a,uint32(l1)+8)
me= *_i32(a,uint32(l1))
mf=0
*_u8(a,uint32(md+me+az))=uint8(mf)
mg= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=mg+az
gv= *_i32(a,uint32(l)+4)
if gv&64!=0{goto a
}
mh= *_i32(a,uint32(l))
gw=mh-1
*_i32(a,uint32(l))=gw
if gw!=0{goto a
}
if gv&128!=0{goto ca
}
Fn11415(m,l)
a=m.M
mi=m.ExcPending
if mi!=0{goto b
}
goto a
b6:pK= *_i64(a,uint32(gj)+48)
*_i64(a,uint32(b)+64)=pK
Fn9948(m,l1,9532132,b- -64)
a=m.M
lN=m.ExcPending
if lN!=0{goto b
}
lO= *_i32(a,uint32(F)+348)
gk=lO
goto b7
J:lS= *_i32(a,uint32(l1)+8)
gl=1026
ax=Fn38025(m,lS,cR+gl)
a=m.M
*_i32(a,uint32(l1)+8)=ax
lT= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=lT+gl
gm= *_i32(a,uint32(l1))
if gm!=0{cT=ax
cU=gm
goto aK
}
gn=0
*_u8(a,uint32(ax))=uint8(gn)
cT=ax
cU=gn
goto aK
K:lZ= *_i32(a,uint32(l1)+8)
gp=t+1024
ay=Fn38025(m,lZ,cV+gp)
a=m.M
*_i32(a,uint32(l1)+8)=ay
l5= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=l5+gp
gq= *_i32(a,uint32(l1))
if gq!=0{cX=ay
cY=gq
goto aL
}
gr=0
*_u8(a,uint32(ay))=uint8(gr)
cX=ay
cY=gr
goto aL
b8:base.MemoryCopy(m,cX+cY,l+20,t)
goto b9
L:mb= *_i32(a,uint32(l1)+8)
gs=1026
aA=Fn38025(m,mb,cZ+gs)
a=m.M
*_i32(a,uint32(l1)+8)=aA
mc= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=mc+gs
gt= *_i32(a,uint32(l1))
if gt!=0{c1=aA
c2=gt
goto aM
}
gu=0
*_u8(a,uint32(aA))=uint8(gu)
c1=aA
c2=gu
goto aM
ca:Fn38023(m,l)
a=m.M
goto a
b0:mk=int32(*_u8(a,uint32(d)+4))
if int32(uint32(mk&32)>>5)!=0{goto bk
}
aB=6
c3= *_i32(a,uint32(l1)+4)
if c3==0{goto M
}
c4= *_i32(a,uint32(l1))
if c4==0{goto M
}
if uint32(c3-1)<uint32(aB+c4){goto M
}
ml= *_i32(a,uint32(l1)+8)
c5=ml
c6=c4
aN:base.MemoryCopy(m,c5+c6,int32(9604568),aB)
mo= *_i32(a,uint32(l1)+8)
mp= *_i32(a,uint32(l1))
mq=0
*_u8(a,uint32(mo+mp+aB))=uint8(mq)
mr= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=mr+aB
ms= *_i32(a,uint32(c))
mt= *_i32(a,uint32(ms))
mu= *_i32(a,uint32(mt)+16)
mv= *_i32(a,uint32(mu)+4)
gA=mv+20
u=Fn37997(m,gA)
a=m.M
c7= *_i32(a,uint32(l1)+4)
if c7==0{goto N
}
c8= *_i32(a,uint32(l1))
if c8==0{goto N
}
if uint32(c7-1)<uint32(u+c8){goto N
}
mw= *_i32(a,uint32(l1)+8)
c9=mw
da=c8
aO:if u!=0{goto cb
}
cc:mz= *_i32(a,uint32(l1)+8)
mA= *_i32(a,uint32(l1))
mB=0
*_u8(a,uint32(mz+mA+u))=uint8(mB)
mC= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=mC+u
aE=3
db= *_i32(a,uint32(l1)+4)
if db==0{goto O
}
dc= *_i32(a,uint32(l1))
if dc==0{goto O
}
if uint32(db-1)<uint32(aE+dc){goto O
}
mD= *_i32(a,uint32(l1)+8)
dd=mD
de=dc
aP:base.MemoryCopy(m,dd+de,int32(9603524),aE)
mG= *_i32(a,uint32(l1)+8)
mH= *_i32(a,uint32(l1))
mI=0
*_u8(a,uint32(mG+mH+aE))=uint8(mI)
mJ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=mJ+aE
mK= *_i32(a,uint32(l4)+8)
if mK<l2{goto b3
}
v=l2<<4
mL= *_i32(a,uint32(l4)+28)
gH=v+mL
*_i64(a,uint32(gH)+4)=0
mM= *_i32(a,uint32(l4))
*_i32(a,uint32(gH)+12)=mM
gI= *_i32(a,uint32(d)+4)
if gI&96==0{goto cd
}
ce:gJ= *_i32(a,uint32(d)+20)
if gJ!=0{goto cf
}
cg:hD= *_i32(a,uint32(d)+4)
if hD&96==32{goto ch
}
ci:goto b4
M:mm= *_i32(a,uint32(l1)+8)
gx=1030
aC=Fn38025(m,mm,c3+gx)
a=m.M
*_i32(a,uint32(l1)+8)=aC
mn= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=mn+gx
gy= *_i32(a,uint32(l1))
if gy!=0{c5=aC
c6=gy
goto aN
}
gz=0
*_u8(a,uint32(aC))=uint8(gz)
c5=aC
c6=gz
goto aN
N:mx= *_i32(a,uint32(l1)+8)
gB=u+1024
aD=Fn38025(m,mx,c7+gB)
a=m.M
*_i32(a,uint32(l1)+8)=aD
my= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=my+gB
gC= *_i32(a,uint32(l1))
if gC!=0{c9=aD
da=gC
goto aO
}
gD=0
*_u8(a,uint32(aD))=uint8(gD)
c9=aD
da=gD
goto aO
cb:base.MemoryCopy(m,c9+da,gA,u)
goto cc
O:mE= *_i32(a,uint32(l1)+8)
gE=1027
aF=Fn38025(m,mE,db+gE)
a=m.M
*_i32(a,uint32(l1)+8)=aF
mF= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=mF+gE
gF= *_i32(a,uint32(l1))
if gF!=0{dd=aF
de=gF
goto aP
}
gG=0
*_u8(a,uint32(aF))=uint8(gG)
dd=aF
de=gG
goto aP
cd: *_i32(a,uint32(d)+4)=gI|32
goto ce
cf:mN= *_i32(a,uint32(d)+16)
g=mN
gK=gJ
aG=H
gL=H
cj:mO=int32(*_u8(a,uint32(d)+8))
if mO&4!=0{goto ck
}
mP= *_i32(a,uint32(g)+24)
pL= *_i64(a,uint32(g)+16)
ib=pL
gM=aG
G=mP
gN=g+32
cl:mQ=int32(*_u8(a,uint32(g)+8))
if mQ!=0{goto cm
}
cn:hC=gK-1
if hC!=0{g=gN
gK=hC
aG=gM
gL=G
goto cj
}
goto cg
ck:ib=base.I64_extend_i32_u(aG)
gM=aG+1
G=gL
gN=g+16
goto cl
cm:gO= *_i32(a,uint32(c))
mR= *_i32(a,uint32(gO))
mS= *_i32(a,uint32(mR)+16)
mT= *_i32(a,uint32(mS)+4)
*_i32(a,uint32(b)+124)=g
df= *_i32(a,uint32(l4)+28)
dg=df+v
aH= *_i32(a,uint32(dg)+4)
mU= *_i32(a,uint32(dg)+8)
if aH<mU{aV=df
aW=aH
goto aQ
}
mV= *_i32(a,uint32(dg)+12)
if mV<=aH{aV=df
aW=aH
goto aQ
}
if G!=0{goto co
}
*_i64(a,uint32(b)+48)=ib
Fn9948(m,l1,9611146,b+48)
a=m.M
oc=m.ExcPending
if oc!=0{goto b
}
cp:Fn9977(m,b+124,l1,l2+2,l3,l4)
a=m.M
od=m.ExcPending
if od!=0{goto b
}
aT=2
dR= *_i32(a,uint32(l1)+4)
if dR==0{goto P
}
dS= *_i32(a,uint32(l1))
if dS==0{goto P
}
if uint32(dR-1)<uint32(aT+dS){goto P
}
oe= *_i32(a,uint32(l1)+8)
dT=oe
dU=dS
aR:base.MemoryCopy(m,dT+dU,int32(9612205),aT)
oh= *_i32(a,uint32(l1)+8)
oi= *_i32(a,uint32(l1))
oj=0
*_u8(a,uint32(oh+oi+aT))=uint8(oj)
ok= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ok+aT
hv= *_i32(a,uint32(l4)+28)
ol= *_i32(a,uint32(hv+v)+4)
aV=hv
aW=ol
aQ:om= *_i32(a,uint32(aV+v)+12)
if om==aW{goto cq
}
hA=aV
hB=aW
cr: *_i32(a,uint32(hA+v)+4)=hB+1
goto cn
co:h=Fn9968(m,gO,g)
a=m.M
mW=m.ExcPending
if mW!=0{goto b
}
mX= *_i32(a,uint32(G)+16)
w=Fn9969(m,G+20,mX+1,b+116,b+120)
a=m.M
mY=m.ExcPending
if mY!=0{goto b
}
gP= *_i32(a,uint32(b)+116)
x=Fn37997(m,gP)
a=m.M
dh= *_i32(a,uint32(l1)+4)
if dh==0{goto Q
}
di= *_i32(a,uint32(l1))
if di==0{goto Q
}
if uint32(dh-1)<uint32(x+di){goto Q
}
mZ= *_i32(a,uint32(l1)+8)
dj=mZ
dk=di
aS:if x!=0{goto cs
}
ct:m2= *_i32(a,uint32(l1)+8)
m3= *_i32(a,uint32(l1))
m4=0
*_u8(a,uint32(m2+m3+x))=uint8(m4)
m5= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=m5+x
if h!=0{goto cu
}
cv:aL=2
dt= *_i32(a,uint32(l1)+4)
if dt==0{goto R
}
du= *_i32(a,uint32(l1))
if du==0{goto R
}
if uint32(dt-1)<uint32(aL+du){goto R
}
nm= *_i32(a,uint32(l1)+8)
dv=nm
dw=du
aT:base.MemoryCopy(m,dv+dw,int32(9582905),aL)
np= *_i32(a,uint32(l1)+8)
nq= *_i32(a,uint32(l1))
nr=0
*_u8(a,uint32(np+nq+aL))=uint8(nr)
ns= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ns+aL
nt= *_i32(a,uint32(b)+116)
nu=Fn37990(m,nt,8891405)
a=m.M
if nu!=0{goto aU
}
nv= *_i32(a,uint32(b)+120)
nw=Fn37990(m,mT+20,nv)
a=m.M
if nw==0{goto aU
}
nx=123
dx= *_i32(a,uint32(l1)+4)
if dx==0{goto S
}
dy= *_i32(a,uint32(l1))
if dy==0{goto S
}
g4=1
if uint32(dx-g4)<uint32(dy+g4){goto S
}
ny= *_i32(a,uint32(l1)+8)
dz=ny
dA=dy
aV: *_u8(a,uint32(dz+dA))=uint8(nx)
nB= *_i32(a,uint32(l1)+8)
nC= *_i32(a,uint32(l1))
g8=1
nD=0
*_u8(a,uint32(nB+nC+g8))=uint8(nD)
nE= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=nE+g8
g9= *_i32(a,uint32(b)+120)
z=Fn37997(m,g9)
a=m.M
dB= *_i32(a,uint32(l1)+4)
if dB==0{goto T
}
dC= *_i32(a,uint32(l1))
if dC==0{goto T
}
if uint32(dB-1)<uint32(z+dC){goto T
}
nF= *_i32(a,uint32(l1)+8)
dD=nF
dE=dC
aW:if z!=0{goto cw
}
cx:nI= *_i32(a,uint32(l1)+8)
nJ= *_i32(a,uint32(l1))
nK=0
*_u8(a,uint32(nI+nJ+z))=uint8(nK)
nL= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=nL+z
nM=125
dF= *_i32(a,uint32(l1)+4)
if dF==0{goto U
}
dG= *_i32(a,uint32(l1))
if dG==0{goto U
}
hd=1
if uint32(dF-hd)<uint32(dG+hd){goto U
}
nN= *_i32(a,uint32(l1)+8)
dH=nN
dI=dG
aX: *_u8(a,uint32(dH+dI))=uint8(nM)
nQ= *_i32(a,uint32(l1)+8)
nR= *_i32(a,uint32(l1))
hh=1
nS=0
*_u8(a,uint32(nQ+nR+hh))=uint8(nS)
nT= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=nT+hh
aU:A= *_i32(a,uint32(w))
nU= *_i32(a,uint32(w)+8)
dJ= *_i32(a,uint32(l1)+4)
if dJ==0{goto V
}
dK= *_i32(a,uint32(l1))
if dK==0{goto V
}
if uint32(dJ-1)<uint32(dK+A){goto V
}
nV= *_i32(a,uint32(l1)+8)
dL=dK
dM=nV
aY:if A!=0{goto cy
}
cz:nY= *_i32(a,uint32(l1)+8)
nZ= *_i32(a,uint32(l1))
n0=0
*_u8(a,uint32(nY+nZ+A))=uint8(n0)
n1= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=n1+A
aR=3
dN= *_i32(a,uint32(l1)+4)
if dN==0{goto W
}
dO= *_i32(a,uint32(l1))
if dO==0{goto W
}
if uint32(dN-1)<uint32(aR+dO){goto W
}
n2= *_i32(a,uint32(l1)+8)
dP=n2
dQ=dO
aZ:base.MemoryCopy(m,dP+dQ,int32(9611202),aR)
n5= *_i32(a,uint32(l1)+8)
n6= *_i32(a,uint32(l1))
n7=0
*_u8(a,uint32(n5+n6+aR))=uint8(n7)
n8= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=n8+aR
if h!=0{goto cA
}
cB:oa= *_i32(a,uint32(w)+12)
hq=oa-1
*_i32(a,uint32(w)+12)=hq
if hq==0{goto cC
}
cD:ob= *_i32(a,uint32(b)+120)
Fn38023(m,ob)
a=m.M
goto cp
Q:m0= *_i32(a,uint32(l1)+8)
gQ=x+1024
aI=Fn38025(m,m0,dh+gQ)
a=m.M
*_i32(a,uint32(l1)+8)=aI
m1= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=m1+gQ
gR= *_i32(a,uint32(l1))
if gR!=0{dj=aI
dk=gR
goto aS
}
gS=0
*_u8(a,uint32(aI))=uint8(gS)
dj=aI
dk=gS
goto aS
cs:base.MemoryCopy(m,dj+dk,gP,x)
goto ct
cu:m6=32
dl= *_i32(a,uint32(l1)+4)
if dl==0{goto X
}
dm= *_i32(a,uint32(l1))
if dm==0{goto X
}
gT=1
if uint32(dl-gT)<uint32(dm+gT){goto X
}
m7= *_i32(a,uint32(l1)+8)
dn=m7
do=dm
a0: *_u8(a,uint32(dn+do))=uint8(m6)
na= *_i32(a,uint32(l1)+8)
nb= *_i32(a,uint32(l1))
gX=1
nc=0
*_u8(a,uint32(na+nb+gX))=uint8(nc)
nd= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=nd+gX
y= *_i32(a,uint32(h))
ne= *_i32(a,uint32(h)+8)
dp= *_i32(a,uint32(l1)+4)
if dp==0{goto Y
}
dq= *_i32(a,uint32(l1))
if dq==0{goto Y
}
if uint32(dp-1)<uint32(dq+y){goto Y
}
nf= *_i32(a,uint32(l1)+8)
dr=dq
ds=nf
a1:if y!=0{goto cE
}
cF:ni= *_i32(a,uint32(l1)+8)
nj= *_i32(a,uint32(l1))
nk=0
*_u8(a,uint32(ni+nj+y))=uint8(nk)
nl= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=nl+y
goto cv
X:m8= *_i32(a,uint32(l1)+8)
gU=1025
aJ=Fn38025(m,m8,dl+gU)
a=m.M
*_i32(a,uint32(l1)+8)=aJ
m9= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=m9+gU
gV= *_i32(a,uint32(l1))
if gV!=0{dn=aJ
do=gV
goto a0
}
gW=0
*_u8(a,uint32(aJ))=uint8(gW)
dn=aJ
do=gW
goto a0
Y:ng= *_i32(a,uint32(l1)+8)
gY=y+1024
aK=Fn38025(m,ng,dp+gY)
a=m.M
*_i32(a,uint32(l1)+8)=aK
nh= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=nh+gY
gZ= *_i32(a,uint32(l1))
if gZ!=0{dr=gZ
ds=aK
goto a1
}
g0=0
*_u8(a,uint32(aK))=uint8(g0)
dr=g0
ds=aK
goto a1
cE:base.MemoryCopy(m,dr+ds,ne,y)
goto cF
R:nn= *_i32(a,uint32(l1)+8)
g1=1026
aM=Fn38025(m,nn,dt+g1)
a=m.M
*_i32(a,uint32(l1)+8)=aM
no= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=no+g1
g2= *_i32(a,uint32(l1))
if g2!=0{dv=aM
dw=g2
goto aT
}
g3=0
*_u8(a,uint32(aM))=uint8(g3)
dv=aM
dw=g3
goto aT
S:nz= *_i32(a,uint32(l1)+8)
g5=1025
aN=Fn38025(m,nz,dx+g5)
a=m.M
*_i32(a,uint32(l1)+8)=aN
nA= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=nA+g5
g6= *_i32(a,uint32(l1))
if g6!=0{dz=aN
dA=g6
goto aV
}
g7=0
*_u8(a,uint32(aN))=uint8(g7)
dz=aN
dA=g7
goto aV
T:nG= *_i32(a,uint32(l1)+8)
ha=z+1024
aO=Fn38025(m,nG,dB+ha)
a=m.M
*_i32(a,uint32(l1)+8)=aO
nH= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=nH+ha
hb= *_i32(a,uint32(l1))
if hb!=0{dD=aO
dE=hb
goto aW
}
hc=0
*_u8(a,uint32(aO))=uint8(hc)
dD=aO
dE=hc
goto aW
cw:base.MemoryCopy(m,dD+dE,g9,z)
goto cx
U:nO= *_i32(a,uint32(l1)+8)
he=1025
aP=Fn38025(m,nO,dF+he)
a=m.M
*_i32(a,uint32(l1)+8)=aP
nP= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=nP+he
hf= *_i32(a,uint32(l1))
if hf!=0{dH=aP
dI=hf
goto aX
}
hg=0
*_u8(a,uint32(aP))=uint8(hg)
dH=aP
dI=hg
goto aX
V:nW= *_i32(a,uint32(l1)+8)
hi=A+1024
aQ=Fn38025(m,nW,dJ+hi)
a=m.M
*_i32(a,uint32(l1)+8)=aQ
nX= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=nX+hi
hj= *_i32(a,uint32(l1))
if hj!=0{dL=hj
dM=aQ
goto aY
}
hk=0
*_u8(a,uint32(aQ))=uint8(hk)
dL=hk
dM=aQ
goto aY
cy:base.MemoryCopy(m,dL+dM,nU,A)
goto cz
W:n3= *_i32(a,uint32(l1)+8)
hl=1027
aS=Fn38025(m,n3,dN+hl)
a=m.M
*_i32(a,uint32(l1)+8)=aS
n4= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=n4+hl
hm= *_i32(a,uint32(l1))
if hm!=0{dP=aS
dQ=hm
goto aZ
}
hn=0
*_u8(a,uint32(aS))=uint8(hn)
dP=aS
dQ=hn
goto aZ
cA:n9= *_i32(a,uint32(h)+12)
ho=n9-1
*_i32(a,uint32(h)+12)=ho
if ho==0{goto cG
}
cH:goto cB
cG:hp= *_i32(a,uint32(h)+8)
if hp!=0{goto cI
}
cJ:Fn38023(m,h)
a=m.M
goto cH
cI:Fn38023(m,hp)
a=m.M
goto cJ
cC:hr= *_i32(a,uint32(w)+8)
if hr!=0{goto cK
}
cL:Fn38023(m,w)
a=m.M
goto cD
cK:Fn38023(m,hr)
a=m.M
goto cL
P:of= *_i32(a,uint32(l1)+8)
hs=1026
aU=Fn38025(m,of,dR+hs)
a=m.M
*_i32(a,uint32(l1)+8)=aU
og= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=og+hs
ht= *_i32(a,uint32(l1))
if ht!=0{dT=aU
dU=ht
goto aR
}
hu=0
*_u8(a,uint32(aU))=uint8(hu)
dT=aU
dU=hu
goto aR
cq:aX=5
dV= *_i32(a,uint32(l1)+4)
if dV==0{goto Z
}
dW= *_i32(a,uint32(l1))
if dW==0{goto Z
}
if uint32(dV-1)<uint32(aX+dW){goto Z
}
on= *_i32(a,uint32(l1)+8)
dX=on
dY=dW
a2:base.MemoryCopy(m,dX+dY,int32(9612123),aX)
oq= *_i32(a,uint32(l1)+8)
or= *_i32(a,uint32(l1))
os=0
*_u8(a,uint32(oq+or+aX))=uint8(os)
ot= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ot+aX
hz= *_i32(a,uint32(l4)+28)
ou= *_i32(a,uint32(hz+v)+4)
hA=hz
hB=ou
goto cr
Z:oo= *_i32(a,uint32(l1)+8)
hw=1029
aY=Fn38025(m,oo,dV+hw)
a=m.M
*_i32(a,uint32(l1)+8)=aY
op= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=op+hw
hx= *_i32(a,uint32(l1))
if hx!=0{dX=aY
dY=hx
goto a2
}
hy=0
*_u8(a,uint32(aY))=uint8(hy)
dX=aY
dY=hy
goto a2
ch: *_i32(a,uint32(d)+4)=hD& -97
goto ci
D:ow= *_i32(a,uint32(l1)+8)
hE=1030
a0=Fn38025(m,ow,dZ+hE)
a=m.M
*_i32(a,uint32(l1)+8)=a0
ox= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=ox+hE
hF= *_i32(a,uint32(l1))
if hF!=0{d1=a0
d2=hF
goto aF
}
hG=0
*_u8(a,uint32(a0))=uint8(hG)
d1=a0
d2=hG
goto aF
E:oH= *_i32(a,uint32(l1)+8)
hI=B+1024
a1=Fn38025(m,oH,d3+hI)
a=m.M
*_i32(a,uint32(l1)+8)=a1
oI= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=oI+hI
hJ= *_i32(a,uint32(l1))
if hJ!=0{d5=a1
d6=hJ
goto aG
}
hK=0
*_u8(a,uint32(a1))=uint8(hK)
d5=a1
d6=hK
goto aG
b1:base.MemoryCopy(m,d5+d6,hH,B)
goto b2
F:oO= *_i32(a,uint32(l1)+8)
hL=1027
a3=Fn38025(m,oO,d7+hL)
a=m.M
*_i32(a,uint32(l1)+8)=a3
oP= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=oP+hL
hM= *_i32(a,uint32(l1))
if hM!=0{d9=a3
ea=hM
goto aH
}
hN=0
*_u8(a,uint32(a3))=uint8(hN)
d9=a3
ea=hN
goto aH
G:oV= *_i32(a,uint32(l1)+8)
hO=1027
a5=Fn38025(m,oV,eb+hO)
a=m.M
*_i32(a,uint32(l1)+8)=a5
oW= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=oW+hO
hP= *_i32(a,uint32(l1))
if hP!=0{ed=a5
ee=hP
goto aI
}
hQ=0
*_u8(a,uint32(a5))=uint8(hQ)
ed=a5
ee=hQ
goto aI
b5:o3=int32(*_u8(a,uint32(hS-1)))
if o3!=32{goto H
}
hT= *_i32(a,uint32(l1))
if 2<=uint32(hT){goto cM
}
cN:goto H
cM:hU=hT-2
*_i32(a,uint32(l1))=hU
o4= *_i32(a,uint32(l1)+8)
o5=0
*_u8(a,uint32(o4+hU))=uint8(o5)
goto cN
I:o7= *_i32(a,uint32(l1)+8)
hV=1026
a7=Fn38025(m,o7,ef+hV)
a=m.M
*_i32(a,uint32(l1)+8)=a7
o8= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=o8+hV
hW= *_i32(a,uint32(l1))
if hW!=0{eh=a7
ei=hW
goto aJ
}
hX=0
*_u8(a,uint32(a7))=uint8(hX)
eh=a7
ei=hX
goto aJ
bl:ej=0
goto bm
bn:hZ=ej
goto bo
f:pl= *_i32(a,uint32(l1)+8)
h0=1039
a9=Fn38025(m,pl,ek+h0)
a=m.M
*_i32(a,uint32(l1)+8)=a9
pm= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=pm+h0
h1= *_i32(a,uint32(l1))
if h1!=0{em=a9
en=h1
goto ad
}
h2=0
*_u8(a,uint32(a9))=uint8(h2)
em=a9
en=h2
goto ad
d:ps= *_i32(a,uint32(l1)+8)
h3=1027
bb=Fn38025(m,ps,eo+h3)
a=m.M
*_i32(a,uint32(l1)+8)=bb
pt= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=pt+h3
h4= *_i32(a,uint32(l1))
if h4!=0{eq=bb
er=h4
goto aa
}
h5=0
*_u8(a,uint32(bb))=uint8(h5)
eq=bb
er=h5
goto aa
e:pz= *_i32(a,uint32(l1)+8)
h6=1027
bd=Fn38025(m,pz,es+h6)
a=m.M
*_i32(a,uint32(l1)+8)=bd
pA= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=pA+h6
h7= *_i32(a,uint32(l1))
if h7!=0{eu=bd
ev=h7
goto ac
}
h8=0
*_u8(a,uint32(bd))=uint8(h8)
eu=bd
ev=h8
goto ac
}
func Fn11382(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b4,e,aa,b5,b6,b7,b8,b9,ca,cb,cc,ab,cd,ce,cf int32
var cg,ch,ci,cj,ck,ac,cl,D,cm,ad,h,cn,p,ae,af,co int32
var ag,cp,ah,cq,cr,cs,ai,E,aj,ct,ak,cu,al,am,cv,cw int32
var an,cx,i,cy,cz,cA,ao,ap,cB,aq,cC,ar,as,at,cD,cE int32
var au,cF,cG,q,cH,av,aw,r,cI,cJ,ax,ay,cK,cL,az,cM int32
var aA,cN,aB,cO,cP,aC,cQ,cR,aD,cS,b,aE,aF,F,s,cT int32
var aG,G,cU,aH,cV,aI,cW,cX,cY,aJ,aK,aL,aM,t,j,cZ int32
var c0,c1,c2,c3,c4,c5,c6,aN,c7,c8,c9,da,db,dc,dd,de int32
var df,aO,dg,dh,di,dj,dk,dl,dm,dn,aP,aQ,do,H,aR,dp int32
var aS,dq,aT,aU,dr,ds,aV,aW,dt,du,dv,aX,aY,dw,dx,dy int32
var aZ,dz,dA,u,I,v,dB,J,n,a0,K,a1,a2,a3,L,dC int32
var a4,a5,a6,dD,k,N,a7,dE,a8,dF,a9,ba,O,dG,w,dH int32
var bb,bc,dI,bd,dJ,be,bf,bg,dK,dL,dM,dN,P,bh,dO,bi int32
var dP,bj,bk,dQ,dR,dS,x,Q,y,dT,R,o,bl,S,bm,bn int32
var bo,T,dU,bp,bq,br,dV,l,dW,bs,dX,bt,dY,dZ,U,bu int32
var d0,bv,d1,bw,bx,d2,d3,by,d4,d5,bz,d6,d7,V,bA,d8 int32
var bB,d9,bC,bD,ea,eb,z,ec,ed,bE,ee,A,ef,c int32
var eg,eh,ei,ej,ek,el,em,en,eo,ep,eq,bF,f,bG,bH,bI int64
var bJ,bK,bL,bM,bN,bO,g,bP,bQ,bR,bS,bT,bU,bV,bW,bX int64
var bY,er,bZ,W,b0,X,B,b1,es,et,eu,ev,ew,b2,Y,b3 int64
var Z,C,ex,ey,ez,eA,eB int64
d=0
b4=m.G0
e=b4-16
m.G0=e
aa=int32(*_u8(a,uint32(l1)+24))
switch aa-8{case 0,45,46,47,48:goto p
default:case 15,19,67,73,76,79,82,85,88,90,107,147:goto q
case 16,24,68,74,77,80,83,86,89,124,125,126,127:goto r
case 17,21,25,30,31,32,33,165,166,167,168,169,170,171,172:goto s
case 20:goto t
case 22,154:c=d
goto c
case 51:goto u
case 53:goto v
case 63,64:goto w
case 101,130:goto x
case 104:goto y
case 105:goto z
case 120:goto A
case 140:goto B
}
i:V= *_i32(a,uint32(l0)+116)
bA=V+1
*_i32(a,uint32(l0)+116)=bA
d8= *_i32(a,uint32(l0)+124)
bB=Fn11463(m,d8,bA<<4)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(l0)+124)=bB
ez= *_i64(a,uint32(l2))
bC=V<<4
bD=bB+bC
ea= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(bD)+8)=ea
*_i64(a,uint32(bD))=ez
eb= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(eb+bC)+12)=0
*_i32(a,uint32(l1)+8)=V
b:z=1
*_u8(a,uint32(l1)+26)=uint8(z)
ec= *_i32(a,uint32(l0)+124)
ed= *_i32(a,uint32(l1)+8)
bE=ec+ed<<4
ee=int32(*_u8(a,uint32(bE)+8))
if ee!=6{c=z
goto c
}
A= *_i32(a,uint32(bE))
eA= *_i64(a,uint32(A)+8)
if eA!=0{c=z
goto c
}
ef= *_i32(a,uint32(A)+16)
eB=Fn13773(m,A+20,ef)
a=m.M
*_i64(a,uint32(A)+8)=eB
c=z
c:m.G0=e+16
return c
p:by=int32(*_u8(a,uint32(l2)+8))
if 6<uint32(by){c=d
goto c
}
if by!=6{goto C
}
bz=aa
D:if bz&255!=8{goto i
}
d6=int32(*_u8(a,uint32(l1)+25))
if d6!=1{goto i
}
d7=53
*_u8(a,uint32(l1)+24)=uint8(d7)
goto i
w:dS=int32(*_u8(a,uint32(l2)+8))
if dS!=6{goto d
}
x= *_i32(a,uint32(l2))
Q=int32(*_i8(a,uint32(x)+20))
if 57<Q{goto d
}
y= *_i32(a,uint32(x)+16)
if Q<=47{goto E
}
F:R=x+20
o=0
bl=int32(*_u8(a,uint32(R)))
S=base.B2i32(bl==45)
bm=R+S
b2=int64(*_i8(a,uint32(bm)))
if base.B2i32(1<uint32(y))&base.B2i32(b2==48)!=0{l=o
goto e
}
if 19<y-S{l=o
goto e
}
Y=b2-48
*_i64(a,uint32(e))=Y
if bl==45{goto G
}
bn=1
H:if y!=bn{goto I
}
C=Y
J:dV=int32(*_u8(a,uint32(R)))
if dV==45{goto K
}
if C<0{l=o
goto e
}
L:l=1
e:if l==0{goto d
}
dW=int32(*_u8(a,uint32(l2)+9))
if dW==0{goto k
}
bs= *_i32(a,uint32(l2))
dX= *_i32(a,uint32(bs))
bt=dX-1
*_i32(a,uint32(bs))=bt
if bt!=0{goto k
}
dY= *_i32(a,uint32(l2))
Fn13802(m,dY)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
k: *_i32(a,uint32(l2)+8)=4
ex= *_i64(a,uint32(e))
*_i64(a,uint32(l2))=ex
d:U= *_i32(a,uint32(l0)+116)
bu=U+1
*_i32(a,uint32(l0)+116)=bu
d0= *_i32(a,uint32(l0)+124)
bv=Fn11463(m,d0,bu<<4)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
*_i32(a,uint32(l0)+124)=bv
ey= *_i64(a,uint32(l2))
bw=U<<4
bx=bv+bw
d2= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(bx)+8)=d2
*_i64(a,uint32(bx))=ey
d3= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(d3+bw)+12)=0
*_i32(a,uint32(l1)+8)=U
goto b
q:dA=int32(*_u8(a,uint32(l2)+8))
if dA!=6{goto f
}
u= *_i32(a,uint32(l2))
I=int32(*_i8(a,uint32(u)+20))
if 57<I{goto f
}
v= *_i32(a,uint32(u)+16)
if I<=47{goto M
}
N:J=u+20
n=0
a0=int32(*_u8(a,uint32(J)))
K=base.B2i32(a0==45)
a1=J+K
bZ=int64(*_i8(a,uint32(a1)))
if base.B2i32(1<uint32(v))&base.B2i32(bZ==48)!=0{k=n
goto g
}
if 19<v-K{k=n
goto g
}
W=bZ-48
*_i64(a,uint32(e))=W
if a0==45{goto O
}
a2=1
P:if v!=a2{goto Q
}
B=W
R:dD=int32(*_u8(a,uint32(J)))
if dD==45{goto S
}
if B<0{k=n
goto g
}
T:k=1
g:if k==0{goto f
}
N= *_i32(a,uint32(l0)+116)
a7=N+1
*_i32(a,uint32(l0)+116)=a7
b1= *_i64(a,uint32(e))
dE= *_i32(a,uint32(l0)+124)
a8=Fn11463(m,dE,a7<<4)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
*_i32(a,uint32(l0)+124)=a8
a9=4
ba=N<<(uint(a9)%32)
O=a8+ba
*_i32(a,uint32(O)+8)=a9
es=int64(uint64(b1)>>32)
*_u32(a,uint32(O)+4)=uint32(es)
*_u32(a,uint32(O))=uint32(b1)
dG= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(dG+ba)+12)=0
*_i32(a,uint32(l1)+8)=N
w= *_i32(a,uint32(l2))
et= *_i64(a,uint32(w)+8)
if et==0{goto U
}
V:bb= *_i32(a,uint32(l0)+116)
bc=bb+1
*_i32(a,uint32(l0)+116)=bc
dI= *_i32(a,uint32(l0)+124)
bd=Fn11463(m,dI,bc<<4)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
*_i32(a,uint32(l0)+124)=bd
ev= *_i64(a,uint32(l2))
be=4
bf=bb<<(uint(be)%32)
bg=bd+bf
dK= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(bg)+8)=dK
*_i64(a,uint32(bg))=ev
dL= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(dL+bf)+12)=0
dM= *_i32(a,uint32(l0)+124)
dN= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(dM+dN<<(uint(be)%32))+12)=1
goto b
B:aY=int32(*_u8(a,uint32(l2)+8))
if 6<uint32(aY){c=d
goto c
}
if aY!=6{goto W
}
X:dx=Fn11378(m,l0,l2)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
*_i32(a,uint32(l1)+8)=dx
aZ= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=aZ+12
dz= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=aZ|dz&1
goto b
t:aW=int32(*_u8(a,uint32(l2)+8))
if 6<uint32(aW){c=d
goto c
}
if aW!=6{goto Y
}
Z:du=Fn11378(m,l0,l2)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(l1)+8)=du
aX= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+44)=aX
*_i32(a,uint32(l0)+56)=aX+12
goto b
r:aQ=int32(*_u8(a,uint32(l2)+8))
if 6<uint32(aQ){c=d
goto c
}
if aQ!=6{goto aa
}
ab:H= *_i32(a,uint32(l0)+116)
aR=H+1
*_i32(a,uint32(l0)+116)=aR
dp= *_i32(a,uint32(l0)+124)
aS=Fn11463(m,dp,aR<<4)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
*_i32(a,uint32(l0)+124)=aS
er= *_i64(a,uint32(l2))
aT=H<<4
aU=aS+aT
dr= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(aU)+8)=dr
*_i64(a,uint32(aU))=er
ds= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(ds+aT)+12)=0
*_i32(a,uint32(l1)+8)=H
aV= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+16)=aV
*_i32(a,uint32(l0)+56)=aV+12
goto b
z:dg=int32(*_u8(a,uint32(l2)+8))
if dg!=6{c=d
goto c
}
dh=Fn11378(m,l0,l2)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
*_i32(a,uint32(l1)+8)=dh
dj= *_i32(a,uint32(l2))
dk=Fn13712(m,dj,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
Fn11381(m,l0,dk)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn=int32(*_u8(a,uint32(l1)+25))
if dn==1{goto b
}
aP= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=aP+8
*_i32(a,uint32(l1)+12)=aP
goto b
y:c9=int32(*_u8(a,uint32(l2)+8))
if c9!=6{c=d
goto c
}
da=Fn11378(m,l0,l2)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(l1)+8)=da
dc= *_i32(a,uint32(l2))
dd=Fn13712(m,dc,0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
Fn11381(m,l0,dd)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
aO= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=aO+8
*_i32(a,uint32(l1)+12)=aO
goto b
A:cS=int32(*_u8(a,uint32(l2)+8))
if cS==6{goto ac
}
c7=Fn11378(m,l0,l2)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(l1)+8)=c7
goto b
v:cG=int32(*_u8(a,uint32(l2)+8))
if cG!=6{c=d
goto c
}
q= *_i32(a,uint32(l2))
cH= *_i32(a,uint32(q))
if cH==1{goto ad
}
ay=Fn13712(m,q,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*_i32(a,uint32(e))=ay
cL= *_i32(a,uint32(ay)+4)
if cL&64!=0{goto ae
}
az=262
af: *_i32(a,uint32(e)+8)=az
cM=int32(*_u8(a,uint32(l2)+9))
if cM==0{goto l
}
aA= *_i32(a,uint32(l2))
cN= *_i32(a,uint32(aA))
aB=cN-1
*_i32(a,uint32(aA))=aB
if aB!=0{goto l
}
cO= *_i32(a,uint32(l2))
Fn13802(m,cO)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
l:aC=e
ag:cQ=Fn11378(m,l0,aC)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
*_i32(a,uint32(l1)+8)=cQ
aD= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=aD+4
*_i32(a,uint32(l1)+12)=aD
goto b
s:cl=int32(*_u8(a,uint32(l2)+8))
if cl!=6{c=d
goto c
}
D= *_i32(a,uint32(l2))
cm=int32(*_u8(a,uint32(D)+20))
if cm==92{goto ah
}
ai:E= *_i32(a,uint32(l0)+116)
aj=E+1
*_i32(a,uint32(l0)+116)=aj
ct= *_i32(a,uint32(l0)+124)
ak=Fn11463(m,ct,aj<<4)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(l0)+124)=ak
eg= *_i64(a,uint32(l2))
al=E<<4
am=ak+al
cv= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(am)+8)=cv
*_i64(a,uint32(am))=eg
cw= *_i32(a,uint32(l0)+124)
an=0
*_i32(a,uint32(cw+al)+12)=an
*_i32(a,uint32(l1)+8)=E
cx= *_i32(a,uint32(l2))
i=Fn13712(m,cx,an)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *_i32(a,uint32(i)+4)
eh= *_i64(a,uint32(i)+8)
if eh==0{goto aj
}
ak:ao= *_i32(a,uint32(l0)+116)
ap=ao+1
*_i32(a,uint32(l0)+116)=ap
cB= *_i32(a,uint32(l0)+124)
aq=Fn11463(m,cB,ap<<4)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i32(a,uint32(l0)+124)=aq
ar=ao<<4
as=aq+ar
if cz&64!=0{goto al
}
at=262
am: *_i32(a,uint32(as)+8)=at
*_i32(a,uint32(as))=i
cD= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(cD+ar)+12)=0
cE=int32(*_u8(a,uint32(l1)+25))
if cE==1{goto b
}
au= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=au+4
cF= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=au|cF&3
goto b
u:cd=int32(*_u8(a,uint32(l2)+8))
if cd!=6{c=d
goto c
}
Fn11380(m,l2)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn11378(m,l0,l2)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(l1)+8)=cf
ch= *_i32(a,uint32(l2))
ci=Fn13712(m,ch,0)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn11381(m,l0,ci)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
ac= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=ac+4
*_i32(a,uint32(l1)+12)=ac
goto b
x:b5=int32(*_u8(a,uint32(l2)+8))
if b5!=6{c=d
goto c
}
Fn11380(m,l2)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=Fn11378(m,l0,l2)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(l1)+8)=b7
b9= *_i32(a,uint32(l2))
ca=Fn13712(m,b9,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn11381(m,l0,ca)
a=m.M
cc=m.ExcPending
if cc==0{ab= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+16)=ab
*_i32(a,uint32(l0)+56)=ab+4
goto b
}
a:return 0
ah:ad= *_i32(a,uint32(D)+16)
h=Fn11462(m,(ad+27)&-8)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
p=ad-1
*_i32(a,uint32(h)+16)=p
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
ae=h+20
if p!=0{goto an
}
ao:af=0
*_u8(a,uint32(p+ae))=uint8(af)
co=int32(*_u8(a,uint32(l2)+9))
if co==af{goto m
}
ag= *_i32(a,uint32(l2))
cp= *_i32(a,uint32(ag))
ah=cp-1
*_i32(a,uint32(ag))=ah
if ah!=0{goto m
}
cq= *_i32(a,uint32(l2))
Fn13802(m,cq)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
m: *_i32(a,uint32(l2))=h
cs= *_i32(a,uint32(h)+4)
if cs&64!=0{goto ap
}
ai=262
aq: *_i32(a,uint32(l2)+8)=ai
goto ai
an:base.MemoryCopy(m,ae,D+21,p)
goto ao
ap:ai=6
goto aq
aj:cA= *_i32(a,uint32(i)+16)
ei=Fn13773(m,i+20,cA)
a=m.M
*_i64(a,uint32(i)+8)=ei
goto ak
al:at=6
goto am
ad:av=q+20
aw= *_i32(a,uint32(q)+16)
if aw!=0{goto ar
}
as:aC=l2
goto ag
ar:r=av
at:cI=int32(*_u8(a,uint32(r)))
cJ=int32(*_u8(a,uint32(cI)+uint32(_consts[57])))
*_u8(a,uint32(r))=uint8(cJ)
ax=r+1
if uint32(ax)<uint32(av+aw){r=ax
goto at
}
goto as
ae:az=6
goto af
ac:b= *_i32(a,uint32(l2))
aE=b+20
aF= *_i32(a,uint32(b)+16)
F=0
if aF==F{G=F
goto n
}
s=aF
au:cT=int32(*_u8(a,uint32(s+(aE-1))))
if 58!=cT{goto av
}
G=aE+s-1
n:if G!=0{c=d
goto c
}
cU= *_i32(a,uint32(b)+16)
switch cU-7{case 0:goto aw
default:t=0
case 4:goto ax
case 5:goto ay
case 6:goto az
case 9:goto aA
}
j:j=t
h:if j!=0{c=d
goto c
}
cZ=59
*_u8(a,uint32(l1)+24)=uint8(cZ)
Fn11380(m,l2)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1=Fn11378(m,l0,l2)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(l1)+8)=c1
c3= *_i32(a,uint32(l2))
c4=Fn13712(m,c3,0)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
Fn11381(m,l0,c4)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
aN= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=aN+4
*_i32(a,uint32(l1)+12)=aN
goto b
av:aG=s-1
if aG!=0{s=aG
goto au
}
G=F
goto n
o:j=0
goto h
aB:bF=7382928537225225588
f= *_i64(a,uint32(b)+20)
bG=56
bH=65280
bI=40
bJ=16711680
bK=24
bL=4278190080
bM=8
bN=f<<(uint(bG)%64)|f&bH<<(uint(bI)%64)|(f&bJ<<(uint(bK)%64)|f&bL<<(uint(bM)%64))|(int64(uint64(f)>>(uint(bM)%64))&bL|int64(uint64(f)>>(uint(bK)%64))&bJ|(int64(uint64(f)>>(uint(bI)%64))&bH|int64(uint64(f)>>(uint(bG)%64))))
if bN==bF{goto aC
}
bX=bN
bY=bF
aD:if uint64(bX)<uint64(bY){goto aE
}
aK=1
aF:aL=aK
aG:if aL!=0{goto aH
}
aM=4
aI:t=aM
goto j
ay:ep= *_i64(a,uint32(b)+20)
eq=int64(*_u32(a,uint32(b+28)))
if ep^8387223540435154278|(eq^1735549279)==0{goto aJ
}
aJ=0
aK:j=aJ
goto h
az:en= *_i64(a,uint32(b)+20)
eo= *_i64(a,uint32(b+25))
if en^7887331678378423654|(eo^8315740999501313390)!=0{goto aB
}
j=4
goto h
ax:el= *_i64(a,uint32(b)+20)
em= *_i64(a,uint32(b+23))
j=base.B2i32(el^7162263159186809444|(em^7310597164893758815)==0)
goto h
aA:ej= *_i64(a,uint32(b)+20)
ek= *_i64(a,uint32(b+28))
if ej^7594869303379518823|(ek^8318818622741177710)!=0{goto o
}
j=1
goto h
aw:aH=1
cV= *_i32(a,uint32(b)+20)
aI=b+23
cW= *_i32(a,uint32(aI))
if cV^1920235621|(cW^1952670066)==0{t=aH
goto j
}
cX= *_i32(a,uint32(b)+20)
cY= *_i32(a,uint32(aI))
if cX^1886220131|(cY^1952670064)==0{t=aH
goto j
}
goto o
aJ:aJ=4
goto aK
aC:bO=7450489111559956339
g= *_i64(a,uint32(b+25))
bP=56
bQ=65280
bR=40
bS=16711680
bT=24
bU=4278190080
bV=8
bW=g<<(uint(bP)%64)|g&bQ<<(uint(bR)%64)|(g&bS<<(uint(bT)%64)|g&bU<<(uint(bV)%64))|(int64(uint64(g)>>(uint(bV)%64))&bU|int64(uint64(g)>>(uint(bT)%64))&bS|(int64(uint64(g)>>(uint(bR)%64))&bQ|int64(uint64(g)>>(uint(bP)%64))))
if bW==bO{aL=0
goto aG
}
bX=bW
bY=bO
goto aD
aE:aK= -1
goto aF
aH:aM=0
goto aI
aa:Fn13646(m,l2)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto ab
Y:Fn13646(m,l2)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
goto Z
W:Fn13646(m,l2)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto X
f:P= *_i32(a,uint32(l0)+116)
bh=P+1
*_i32(a,uint32(l0)+116)=bh
dO= *_i32(a,uint32(l0)+124)
bi=Fn11463(m,dO,bh<<4)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
*_i32(a,uint32(l0)+124)=bi
ew= *_i64(a,uint32(l2))
bj=P<<4
bk=bi+bj
dQ= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(bk)+8)=dQ
*_i64(a,uint32(bk))=ew
dR= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(dR+bj)+12)=0
*_i32(a,uint32(l1)+8)=P
goto b
M:if I!=45{goto f
}
dB=int32(*_u8(a,uint32(u)+21))
if uint32((dB-58)&255)<246{goto f
}
goto N
O:a2=2
goto P
Q:a3=K^ -1+v
b0=W
L=a1+1
aL:dC=int32(*_u8(a,uint32(L)))
a4=dC-48
if 9<uint32(a4&255){k=n
goto g
}
X=b0*10+base.I64_extend_i32_u(a4)&255
*_i64(a,uint32(e))=X
a5=1
a6=a3-a5
if a6!=0{a3=a6
b0=X
L=L+a5
goto aL
}
B=X
goto R
S:if B-1<0{k=n
goto g
}
*_i64(a,uint32(e))=0-B
goto T
U:dH= *_i32(a,uint32(w)+16)
eu=Fn13773(m,w+20,dH)
a=m.M
*_i64(a,uint32(w)+8)=eu
goto V
E:if Q!=45{goto d
}
dT=int32(*_u8(a,uint32(x)+21))
if uint32((dT-58)&255)<246{goto d
}
goto F
G:bn=2
goto H
I:bo=S^ -1+y
b3=Y
T=bm+1
aM:dU=int32(*_u8(a,uint32(T)))
bp=dU-48
if 9<uint32(bp&255){l=o
goto e
}
Z=b3*10+base.I64_extend_i32_u(bp)&255
*_i64(a,uint32(e))=Z
bq=1
br=bo-bq
if br!=0{bo=br
b3=Z
T=T+bq
goto aM
}
C=Z
goto J
K:if C-1<0{l=o
goto e
}
*_i64(a,uint32(e))=0-C
goto L
C:Fn13646(m,l2)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5=int32(*_u8(a,uint32(l1)+24))
bz=d5
goto D
}
func Fn13494(m*base.Module,l0 int32)int32{a:=m.M
var w,h,c,bY,b,S,bZ,as,b0,b1,at,b2,au,b3,av,aw int32
var x,b4,ax,T,U,b5,V,ay,b6,n,b7,az,b8,b9,aA,ca int32
var aB,cb,aC,aD,y,cc,aE,W,t,cd,d,ce,i,cf,cg,ch int32
var aF,X,ci,aG,cj,z,aH,A,Y,ck,B,aI,cl,cm,aJ,cn int32
var o,aK,co,C,cp,cq,Z,cr,cs,aa,ab,ct,cu,cv,cw,cx int32
var cy,cz,ac,aL,aM,cA,aN,aO,cB,cC,cD,aP,e,cE,ad,p int32
var D,cF,aQ,cG,ae,af,aR,aS,aT,E,aU,F,aV,ag,cH,ah int32
var cI,cJ,cK,cL,cM,cN,ai,cO,aW,cP,q,cQ,aX,cR,cS,cT int32
var cU,r,cV,aY,cW,cX,cY,aZ,cZ,c0,c1,c2,c3,u,a0,c4 int32
var a1,a2,c5,a3,a4,a5,c6,a6,aj,a7,a8,c7,a9,c8,ba,c9 int32
var da,ak,bb,bc,db,dc,dd,G,bd,de,j,df,be,dg,bf,dh int32
var bg,di,bh,bi,dj,bj,dk,dl,dm,dn,do,bk,dp,dq,al,bl int32
var bm,dr,bn,bo,ds,dt,du,bp,f,dv,dw,dx,dy,dz,dA,H int32
var dB,g,dC,dD,bq,dE,br,dF,dG,bs,dH,am,dI,dJ,v,bt int32
var I,bu,an,bv,dK,J,bw,bx,dL,by,bz,K,bA,ao,dM,dN int32
var dO,bB,dP,k,bC,dQ,L,dR,dS,ap,dT,dU,aq,N,dV,dW int32
var dX,dY,dZ,d0,d1,d2,d3,d4,d5,O,bD,d6,l,d7,bE,d8 int32
var bF,d9,bG,ea,bH,bI,eb,bJ,ec,ed,ee,ef,eg,bK,eh,ei int32
var ej,ar,ek,bL,bM,el,bN,em,bO,en,bP,bQ,eo,P,ep,bR int32
var bS,eq,er,bT,es,bU,et,bV,bW,eu,s int32
var Q,ev,ew,R,ex,ey,bX,ez int64
_,_,_=bZ,b7,ei
w=0
h=m.G0
c=h+ -64
m.G0=c
bY= *_i32(a,uint32(l0)+12)
b=l0
S=bY
F:if 0<=S{goto G
}
b6= *_i32(a,uint32(b))
*_i32(a,uint32(b))=b6+1
n= *_i32(a,uint32(b)+16)
b7=28089768
R=int64(*_u32(a,uint32(b)+8))
az=0
b8=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if b8&4!=0{goto H
}
aB= *(*int32)(unsafe.Add(a,_consts[67]))
cb= *(*int32)(unsafe.Add(a,_consts[68]))
aC= *_i32(a,uint32(aB+(cb|base.I32_wrap_i64(R))<<2))
if aC== -1{W=az
goto i
}
aD=aC
I:y=aD+aB
ey= *_i64(a,uint32(y)+16)
if ey!=R{goto p
}
cc= *_i32(a,uint32(y)+24)
if cc!=0{goto p
}
t=y
q:if S&1073741824!=0{goto J
}
H= *_i32(a,uint32(t))
dB= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=dB&2147483647
g= *_i32(a,uint32(b)+24)
if g==0{goto r
}
dC=int32(*_u8(a,uint32(g)+4))
if dC&64!=0{goto r
}
dD= *_i32(a,uint32(g))
*_i32(a,uint32(g))=dD+1
r:bq= *_i32(a,uint32(n)+24)
if bq==0{k=w
goto s
}
dE=int32(*_u8(a,uint32(n)+19))
if dE&2==0{goto t
}
br= *_i32(a,uint32(n)+216)
if br==0{goto t
}
dF= *(*int32)(unsafe.Add(a,_consts[69]))
dG= *_i32(a,uint32(dF+br))
bs=dG
K:dH= *_i32(a,uint32(bs))
am=Fn11462(m,bq<<4)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(n)+24)
if dJ<=0{k=am
goto s
}
v=0
bt=w
L:I=b+v
bu=I+32
an= *_i32(a,uint32(bu))
bv=I+36
dK= *_i32(a,uint32(bv))
J=v+am
bw=I+40
bx= *_i32(a,uint32(bw))
*_i32(a,uint32(J+8))=bx
*_i32(a,uint32(J+4))=dK
*_i32(a,uint32(J))=an
if bx&65280!=0{goto M
}
N:by=I+44
bz= *_i32(a,uint32(by))
*_i32(a,uint32(J+12))=bz
if bz&4!=0{goto O
}
P:bB=bt+1
dP= *_i32(a,uint32(n)+24)
if bB<dP{v=v+16
bt=bB
goto L
}
k=am
s: *_i32(a,uint32(c)+40)=776
*_i32(a,uint32(c)+32)=b
bC= *_i32(a,uint32(H))
dQ=int32(*_u8(a,uint32(bC)+6))
if dQ&4==0{aq=bC
goto u
}
L=Fn11446(m)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS= *_i32(a,uint32(H))
base.MemoryCopy(m,L,dS,int32(156))
ap= *_i32(a,uint32(L)+8)
dT=int32(*_u8(a,uint32(ap)+4))
if dT&64!=0{aq=L
goto u
}
dU= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=dU+1
aq=L
u:N=0
dV= *_i32(a,uint32(H)+12)
dW= *_i32(a,uint32(H)+8)
Fn12023(m,aq,dV,dW,h+-16,1,h+-32,N,N)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY= *(*int32)(unsafe.Add(a,_consts[70]))
if dY!=0{goto Q
}
d0=int32(*_u8(a,uint32(c)+56))
if d0!=1{goto R
}
if k!=0{goto S
}
T:if g==0{goto j
}
ef=int32(*_u8(a,uint32(g)+4))
if ef&64!=0{goto j
}
eg= *_i32(a,uint32(g))
bK=eg-1
*_i32(a,uint32(g))=bK
if bK!=0{goto j
}
Fn13315(m,g)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
j:ez=int64(*_u32(a,uint32(b)+8))
ei=Fn13312(m,28089768,ez)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ar=b
v:ek= *_i32(a,uint32(b))
bL=ek-1
*_i32(a,uint32(b))=bL
if bL==0{goto U
}
bN= *_i32(a,uint32(b)+4)
if bN==26{goto V
}
bP=b
bQ=bN
W:if bQ&-1008!=0{goto w
}
Fn13207(m,bP)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
w:s=ar
d:m.G0=c- -64
return s
G:bZ=28089768
Q=int64(*_u32(a,uint32(b)+8))
as=0
b0=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if b0&4!=0{goto X
}
au= *(*int32)(unsafe.Add(a,_consts[67]))
b3= *(*int32)(unsafe.Add(a,_consts[68]))
av= *_i32(a,uint32(au+(b3|base.I32_wrap_i64(Q))<<2))
if av== -1{T=as
goto k
}
aw=av
Y:x=aw+au
ew= *_i64(a,uint32(x)+16)
if ew!=Q{goto x
}
b4= *_i32(a,uint32(x)+24)
if b4!=0{goto x
}
U=x
y:b5= *_i32(a,uint32(U))
V= *_i32(a,uint32(b5))
ay= *_i32(a,uint32(V)+12)
if 1073741823<uint32(ay){b=V
S=ay
goto F
}
s=V
goto d
k:U=T
goto y
X:ev=int64(*(*uint32)(unsafe.Add(a,_consts[71])))
if uint64(Q)<uint64(ev){goto Z
}
aa:U=0
goto y
Z:b1= *(*int32)(unsafe.Add(a,_consts[67]))
at=b1+base.I32_wrap_i64(Q)<<4
b2=int32(*_u8(a,uint32(at)+8))
if b2!=0{T=at
goto k
}
goto aa
ab:T=as
goto k
x:ax= *_i32(a,uint32(x)+12)
if ax!= -1{aw=ax
goto Y
}
goto ab
i:t=W
goto q
H:ex=int64(*(*uint32)(unsafe.Add(a,_consts[71])))
if uint64(R)<uint64(ex){goto ac
}
ad:t=0
goto q
ac:b9= *(*int32)(unsafe.Add(a,_consts[67]))
aA=b9+base.I32_wrap_i64(R)<<4
ca=int32(*_u8(a,uint32(aA)+8))
if ca!=0{W=aA
goto i
}
goto ad
ae:W=az
goto i
p:aE= *_i32(a,uint32(y)+12)
if aE!= -1{aD=aE
goto I
}
goto ae
af:bT= *_i32(a,uint32(b)+4)
if bT==26{goto ag
}
bV=b
bW=bT
ah:if bW&-1008!=0{goto ai
}
Fn13207(m,bV)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
s=P
goto d
z:Fn13596(m,b)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
s=0
goto d
A:ep= *_i32(a,uint32(b))
bR=ep-1
*_i32(a,uint32(b))=bR
if bR!=0{goto af
}
bS=0
Fn13876(m,bS,8726211,bS)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
goto z
J:if t!=0{goto aj
}
d=0
ak:ce= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ce&1073741823
i= *_i32(a,uint32(b)+24)
if i==0{goto B
}
cf=int32(*_u8(a,uint32(i)+4))
if cf&64!=0{goto B
}
cg= *_i32(a,uint32(i))
*_i32(a,uint32(i))=cg+1
B:ch= *_i32(a,uint32(b)+16)
aF= *_i32(a,uint32(ch)+24)
if aF==0{o=w
goto C
}
X=Fn11462(m,aF<<4)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
aG= *_i32(a,uint32(b)+16)
cj= *_i32(a,uint32(aG)+24)
if cj<=0{o=X
goto C
}
z=0
aH=w
al:A=b+z
Y= *_i32(a,uint32(A+32))
ck= *_i32(a,uint32(A+36))
B=z+X
aI= *_i32(a,uint32(A+40))
*_i32(a,uint32(B+8))=aI
*_i32(a,uint32(B+4))=ck
*_i32(a,uint32(B))=Y
if aI&65280!=0{goto am
}
an:cm= *_i32(a,uint32(A+44))
*_i32(a,uint32(B+12))=cm
aJ=aH+1
cn= *_i32(a,uint32(aG)+24)
if aJ<cn{z=z+16
aH=aJ
goto al
}
o=X
C: *_i32(a,uint32(c)+40)=776
*_i32(a,uint32(c)+32)=b
aK= *_i32(a,uint32(d))
co=int32(*_u8(a,uint32(aK)+6))
if co&4==0{aa=aK
goto D
}
C=Fn11446(m)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(d))
base.MemoryCopy(m,C,cq,int32(156))
Z= *_i32(a,uint32(C)+8)
cr=int32(*_u8(a,uint32(Z)+4))
if cr&64!=0{aa=C
goto D
}
cs= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=cs+1
aa=C
D:ab=0
ct= *_i32(a,uint32(d)+12)
cu= *_i32(a,uint32(d)+8)
Fn12023(m,aa,ct,cu,h+-16,1,h+-32,ab,ab)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *(*int32)(unsafe.Add(a,_consts[70]))
if cw==0{goto ao
}
ap:dz= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=dz| -1073741824
Fn13495(m,b,o,i)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
P=ab
goto A
aj:cd= *_i32(a,uint32(t))
d=cd
goto ak
a:return 0
am:cl= *_i32(a,uint32(Y))
*_i32(a,uint32(Y))=cl+1
goto an
ao:cx=int32(*_u8(a,uint32(c)+56))
if cx!=8{goto aq
}
ad= *_i32(a,uint32(c)+48)
p= *_i32(a,uint32(ad)+16)
D= *_i32(a,uint32(b)+16)
if p!=D{goto ar
}
ai=ad
as:if b!=ai{goto at
}
au:aW=0
Fn13876(m,aW,8520441,aW)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
E:Fn13803(m,h+-16)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto ap
aq:cy= *_i32(a,uint32(b)+16)
cz= *_i32(a,uint32(cy)+4)
ac=h+ -16
aL=int32(*_u8(a,uint32(ac)+8))
if aL==10{goto av
}
aN=ac
aO=aL
aw:switch aO&255-2{case 0:goto ax
case 1:goto ay
case 2:goto az
case 3:goto aA
case 4:goto aB
case 5:goto aC
case 6:goto aD
case 7:goto aE
case 8,9,13,15:goto aF
case 10:goto aG
case 11:goto aH
case 12:goto aI
case 14:goto aJ
case 16:goto aK
case 17:goto aL
default:aP=8793884
}
aM:e=aP
b: *_i32(a,uint32(c)+20)=e
*_i32(a,uint32(c)+16)=cz
Fn13878(m,9054850,h+-48)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto E
aK:aP=8787396
goto aM
ay:e=8879606
goto b
ax:e=8905609
goto b
aF:base.Wasm_trap_unreachable()
for{}
aL:e=8524527
goto b
aJ:e=9023364
goto b
aI:e=9017202
goto b
aC:e=8423666
goto b
aH:e=8952703
goto b
aG:e=8952984
goto b
aE:e=8987399
goto b
aB:e=8850815
goto b
aA:e=8524692
goto b
az:e=8482294
goto b
aD:cB= *_i32(a,uint32(aN))
cC= *_i32(a,uint32(cB)+16)
cD= *_i32(a,uint32(cC)+4)
e=cD+20
goto b
av:aM= *_i32(a,uint32(ac))
cA=int32(*_u8(a,uint32(aM)+16))
aN=aM+8
aO=cA
goto aw
e:al=h+ -16
bl=int32(*_u8(a,uint32(al)+8))
if bl==10{goto aN
}
bn=al
bo=bl
aO:switch bo&255-2{case 0:goto aP
case 1:goto aQ
case 2:goto aR
case 3:goto aS
case 4:goto aT
case 5:goto aU
case 6:goto aV
case 7:goto aW
case 8,9,13,15:goto aX
case 10:goto aY
case 11:goto aZ
case 12:goto a0
case 14:goto a1
case 16:goto a2
case 17:goto a3
default:bp=8793884
}
a4:f=bp
c:dv= *_i32(a,uint32(b)+16)
dw= *_i32(a,uint32(dv)+4)
*_i32(a,uint32(c)+4)=dw
*_i32(a,uint32(c))=f
Fn13878(m,9452419,c)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto E
ar:cF=int32(*_u8(a,uint32(p)+16))
if cF&1!=0{goto a5
}
aT=D
a6:E= *_i32(a,uint32(aT)+8)
aU=base.B2i32(E==p)
if E==p{F=aU
goto l
}
if E!=0{aT=E
goto a6
}
F=aU
l:aV=F
a7:if aV==0{goto e
}
ag= *_i32(a,uint32(b)+16)
cH= *_i32(a,uint32(ag)+128)
ah= *_i32(a,uint32(ad)+16)
cI= *_i32(a,uint32(ah)+128)
if cH!=cI{goto e
}
cJ= *_i32(a,uint32(ag)+232)
cK= *_i32(a,uint32(ah)+232)
if cJ!=cK{goto e
}
cL= *_i32(a,uint32(ag)+236)
cM= *_i32(a,uint32(ah)+236)
if cL!=cM{goto e
}
cN= *_i32(a,uint32(c)+48)
ai=cN
goto as
a5:aQ= *_i32(a,uint32(D)+312)
if aQ==0{goto a8
}
cG= *_i32(a,uint32(D)+328)
ae=cG
af=aQ-1
a9:aR= *_i32(a,uint32(ae))
aS=base.B2i32(aR==p)
if aR==p{F=aS
goto l
}
if af!=0{ae=ae+4
af=af-1
goto a9
}
F=aS
goto l
a8:aV=0
goto a7
ba:q= *_i32(a,uint32(d)+12)
if q==0{goto m
}
cQ= *_i32(a,uint32(q))
aX=cQ-1
*_i32(a,uint32(q))=aX
if aX==0{goto bb
}
cS= *_i32(a,uint32(q)+4)
if cS&-1008!=0{goto m
}
Fn13207(m,q)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
m:Fn11603(m,d)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
r= *_i32(a,uint32(d)+16)
if r==0{goto n
}
cV= *_i32(a,uint32(r))
aY=cV-1
*_i32(a,uint32(r))=aY
if aY==0{goto bc
}
cX= *_i32(a,uint32(r)+4)
if cX&-1008!=0{goto n
}
Fn13207(m,r)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
n:aZ=0
*_i32(a,uint32(d)+16)=aZ
bX=0
*_i64(a,uint32(d)+8)=bX
*_i64(a,uint32(d))=bX
Fn13803(m,d+24)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *_i32(a,uint32(c)+48)
*_i32(a,uint32(d))=c0
c1=int32(*_u8(a,uint32(d)+40))
c2=c1|4
*_u8(a,uint32(d)+40)=uint8(c2)
c3= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=c3|1073741824
u= *_i32(a,uint32(b)+24)
if u==0{goto f
}
a0= *_i32(a,uint32(u)+4)
if a0&64!=0{goto f
}
c4= *_i32(a,uint32(u))
a1=1
a2=c4-a1
*_i32(a,uint32(u))=a2
if a0&15==a1{goto f
}
if a2!=0{goto f
}
Fn13315(m,u)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
f:a3=0
*_i32(a,uint32(b)+24)=a3
a4= *_i32(a,uint32(c)+48)
a5= *_i32(a,uint32(a4)+16)
c6= *_i32(a,uint32(a5)+24)
if a3<c6{goto bd
}
be:if o!=0{goto bf
}
bg:if i==0{goto o
}
dn=int32(*_u8(a,uint32(i)+4))
if dn&64!=0{goto o
}
do= *_i32(a,uint32(i))
bk=do-1
*_i32(a,uint32(i))=bk
if bk!=0{goto o
}
Fn13315(m,i)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
o:dq= *_i32(a,uint32(c)+48)
P=dq
goto A
at:cO= *_i32(a,uint32(ai)+12)
if uint32(cO)<1073741824{goto ba
}
goto au
bb:Fn13596(m,q)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto m
bc:Fn13596(m,r)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto n
bd:a6=a5
aj=aZ
a7=a4
a8=0
bh:c7= *_i32(a,uint32(a6)+224)
a9= *_i32(a,uint32(c7+aj))
if a9!=0{goto bi
}
ak=a7
bj:bb=a8+1
bc= *_i32(a,uint32(ak)+16)
db= *_i32(a,uint32(bc)+24)
if bb<db{a6=bc
aj=aj+4
a7=ak
a8=bb
goto bh
}
goto be
bi:c8= *_i32(a,uint32(a9))
ba=b+32+(c8-32)&-16
Fn13599(m,b,ba)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i64(a,uint32(ba)+8)=21474836480
da= *_i32(a,uint32(c)+48)
ak=da
goto bj
bf:dc= *_i32(a,uint32(b)+16)
dd= *_i32(a,uint32(dc)+24)
if 0<dd{goto bk
}
bl:Fn11415(m,o)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto bg
bk:G=o
bd=0
bm:de=int32(*_u8(a,uint32(G+9)))
if de==0{goto g
}
j= *_i32(a,uint32(G))
df= *_i32(a,uint32(j))
be=df-1
*_i32(a,uint32(j))=be
if be==0{goto bn
}
bf= *_i32(a,uint32(j)+4)
if bf==26{goto bo
}
bh=j
bi=bf
bp:if bi&-1008!=0{goto g
}
Fn13207(m,bh)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
g:bj=bd+1
dk= *_i32(a,uint32(b)+16)
dl= *_i32(a,uint32(dk)+24)
if bj<dl{G=G+16
bd=bj
goto bm
}
goto bl
bn:Fn13802(m,j)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto g
bo:dh=int32(*_u8(a,uint32(j)+17))
if dh&2==0{goto g
}
bg= *_i32(a,uint32(j)+8)
di= *_i32(a,uint32(bg)+4)
bh=bg
bi=di
goto bp
a2:bp=8787396
goto a4
aQ:f=8879606
goto c
aP:f=8905609
goto c
aX:base.Wasm_trap_unreachable()
for{}
a3:f=8524527
goto c
a1:f=9023364
goto c
a0:f=9017202
goto c
aU:f=8423666
goto c
aZ:f=8952703
goto c
aY:f=8952984
goto c
aW:f=8987399
goto c
aT:f=8850815
goto c
aS:f=8524692
goto c
aR:f=8482294
goto c
aV:ds= *_i32(a,uint32(bn))
dt= *_i32(a,uint32(ds)+16)
du= *_i32(a,uint32(dt)+4)
f=du+20
goto c
aN:bm= *_i32(a,uint32(al))
dr=int32(*_u8(a,uint32(bm)+16))
bn=bm+8
bo=dr
goto aO
t:bs=n+32
goto K
M:dL= *_i32(a,uint32(an))
*_i32(a,uint32(an))=dL+1
goto N
O:K=v+dH
bA= *_i32(a,uint32(K+8))
ao= *_i32(a,uint32(K))
dM= *_i32(a,uint32(K+4))
*_i32(a,uint32(bv))=dM
*_i32(a,uint32(bu))=ao
*_i32(a,uint32(bw))=bA
if bA&65280!=0{goto bq
}
br:dO= *_i32(a,uint32(K+12))
*_i32(a,uint32(by))=dO
goto P
bq:dN= *_i32(a,uint32(ao))
*_i32(a,uint32(ao))=dN+1
goto br
Q:Fn13495(m,b,k,g)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
ar=N
goto v
R:Fn13495(m,b,k,g)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
Fn13803(m,h+-16)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
Fn13878(m,8882221,0)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
ar=N
goto v
S:d4= *_i32(a,uint32(b)+16)
d5= *_i32(a,uint32(d4)+24)
if 0<d5{goto bs
}
bt:Fn11415(m,k)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
goto T
bs:O=k
bD=0
bu:d6=int32(*_u8(a,uint32(O+9)))
if d6==0{goto h
}
l= *_i32(a,uint32(O))
d7= *_i32(a,uint32(l))
bE=d7-1
*_i32(a,uint32(l))=bE
if bE==0{goto bv
}
bF= *_i32(a,uint32(l)+4)
if bF==26{goto bw
}
bH=l
bI=bF
bx:if bI&-1008!=0{goto h
}
Fn13207(m,bH)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
h:bJ=bD+1
ec= *_i32(a,uint32(b)+16)
ed= *_i32(a,uint32(ec)+24)
if bJ<ed{O=O+16
bD=bJ
goto bu
}
goto bt
bv:Fn13802(m,l)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
goto h
bw:d9=int32(*_u8(a,uint32(l)+17))
if d9&2==0{goto h
}
bG= *_i32(a,uint32(l)+8)
ea= *_i32(a,uint32(bG)+4)
bH=bG
bI=ea
goto bx
U:bM=0
Fn13876(m,bM,8726211,bM)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
goto z
V:em=int32(*_u8(a,uint32(b)+17))
if em&2==0{goto w
}
bO= *_i32(a,uint32(b)+8)
en= *_i32(a,uint32(bO)+4)
bP=bO
bQ=en
goto W
ag:es=int32(*_u8(a,uint32(b)+17))
if es&2!=0{bU= *_i32(a,uint32(b)+8)
et= *_i32(a,uint32(bU)+4)
bV=bU
bW=et
goto ah
}
s=P
goto d
ai:s=P
goto d
}
func Fn14311(m*base.Module,l0 int32,l1 int32){a:=m.M
var b4,b,b5,b6,c,b7,b8,w,h,aC,b9,x,ca,cb,cc,i int32
var y,cd,aD,P,ce,aE,cf,cg,aF,ch,aG,ci,aH,aI,cj,aJ int32
var aK,aL,ck,aM,j,aN,aO,cl,z,aP,cm,aQ,Q,aR,cn,co int32
var cp,cq,cr,cs,ct,A,cu,cv,aS,cw,cx,cy,aT,cz,aU,aV int32
var aW,cA,aX,aY,aZ,R,a0,a1,B,S,cB,T,cC,U,cD,cE int32
var cF,V,a2,cG,cH,cI,cJ,cK,cL,W,cM,X,cN,Y,cO,cP int32
var cQ,Z,a3,cR,cS,cT,cU,cV,a4,a5,a6,cW,aa,a7,C,cX int32
var e,f,cY,cZ,a8,a9,ba,ab,c0,ac,c1,ad,c2,c3,c4,ae int32
var bb,c5,c6,bc,bd,c7,af,be,c8,c9,D,da,db,dc,dd,de int32
var df,dg,dh,di,dj,dk,dl,dm,dn,do,bf,dp,dq,ag,dr,bg int32
var ds,dt,k,du,dv,bh,dw,ah,dx,bi,dy,ai,l,dz,dA,aj int32
var dB,dC,g,bj,bk,ak,dD,E,al,n,dE,dF,am,dG,dH,bl int32
var dI,dJ,bm,an,ao,bn,dK,dL,dM,dN,o,bo,dO,dP,bp,dQ int32
var bq,dR,br,bs,F,dS,bt,ap,aq,p,bu,dT,dU,bv,dV,bw int32
var dW,bx,by,G,dX,bz,ar,as,at,bA,dY,dZ,d0,bB,d1,d2 int32
var d3,bC,d4,bD,H,d,d5,bE,d6,au,av,bF,bG,bH,I,bI int32
var J,bJ,bK,d7,d8,bL,bM,d9,ea,eb,ec,ed,ee,aw,K,q int32
var bN,ef,bO,eg,bP,bQ,eh,ei,ej,r,bR,ek,ax,el,bS,bT int32
var em,ay,en,eo,ep,bU,eq,er,es,et,bV,eu,ev,bW,ew,ex int32
var ey,ez,bX,s,eA,eB,az,eC,eD,L,eE,bY,t,eF,eG,aA int32
var eH,u,eI,eJ,aB,eK,eL,bZ,eM,b0,eN,b1,eO,eP,eQ,eR int32
var eS,eT,v,eU,eV,b2,eW,eX int32
var eY,eZ,e0,e1,e2,e3,e4,N,e5,e6,O,e7,e8,e9,fa,fb int64
var b3 int64
_,_,_,_,_,_,_,_=cD,cK,cO,c2,db,dp,ed,en
b4=m.G0
b=b4-96
m.G0=b
b5= *_i32(a,uint32(l0)+12)
b6= *(*int32)(unsafe.Add(a,_consts[72]))
c= *_i32(a,uint32(b5+b6<<2+68))
Fn14310(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[70]))
if b8!=0{goto b
}
w= *_i32(a,uint32(l0)+28)
h= *_i32(a,uint32(l0)+12)
aC= *_i32(a,uint32(h)+24)
if uint32(w)<uint32(aC){goto B
}
x= *_i32(a,uint32(h)+20)
if uint32(w)<=uint32(x){goto n
}
ca= *_i32(a,uint32(h)+4)
if ca&16384!=0{goto n
}
Fn11502(m,aC,x)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
b:m.G0=b+96
return
a:return
B:Fn12062(m,l0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto b
n:cc=int32(*_u8(a,uint32(l0)+27))
if cc&8==0{goto C
}
Fn11509(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto b
e: *_i64(a,uint32(b)+72)=0
aU= *(*int32)(unsafe.Add(a,_consts[73]))
aV= *_i32(a,uint32(l0)+12)
aW= *_i32(a,uint32(c)+24)
if aW&16!=0{goto D
}
if aW&64==0{goto h
}
*_i64(a,uint32(b)+80)=0
cV= *_i32(a,uint32(l0)+16)
a4=b+80
a5= *(*int32)(unsafe.Add(a,_consts[74]))
if a5==0{goto i
}
e2=int64(*_u32(a,uint32(cV)+8))
a6=Fn13327(m,a5,e2)
a=m.M
if a4==0{goto i
}
if a6==0{goto i
}
e3= *_i64(a,uint32(a6))
*_i64(a,uint32(a4))=e3
i:e4= *_i64(a,uint32(b)+80)
Fn14317(m,b+72,e4)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
h:aa= *_i32(a,uint32(l0)+28)
a7= *_i32(a,uint32(aV)+20)
if uint32(a7)<uint32(aa){goto E
}
C=a7
F:Fn14316(m,b+72,C)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if C!=0{goto G
}
H: *(*int32)(unsafe.Add(a,_consts[73]))=aU
dp=28159060
dq= *(*int32)(unsafe.Add(a,_consts[75]))
ag=dq+1
*(*int32)(unsafe.Add(a,_consts[75]))=ag
dr= *_i32(a,uint32(c)+20)
bg= *_i32(a,uint32(b)+72)
ds= *_i32(a,uint32(bg)+16)
dt=m.Gophper.Fn_call(m,dr,ag,bg+20,ds)
a=m.M
k= *_i32(a,uint32(b)+72)
if k!=0{goto I
}
J: *_i32(a,uint32(b)+76)=0
ah=Fn14308(m,dt,ag,b+60,b+59,b+52)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
bi=int32(*_u8(a,uint32(b)+59))
if bi!=114{goto K
}
ai= *_i32(a,uint32(l0)+12)
l=b+60
dz=int32(*_u8(a,uint32(l)+8))
if dz==0{goto L
}
M:dB=1
*_u8(a,uint32(l)+8)=uint8(dB)
g=0
N:if g==0{goto O
}
bk=0
ak=Fn11465(m,g,24,bk)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
E=ak
al=bk
P:n=b+60
dE=int32(*_u8(a,uint32(n)+8))
if dE==0{goto Q
}
R:dG=1
*_u8(a,uint32(n)+8)=uint8(dG)
bl=0
S: *_i32(a,uint32(E))=bl
dI=Fn14322(m,b+60,E+8)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if dI==0{an=al
ao=ak
goto o
}
bm=al+1
if g!=bm{E=E+24
al=bm
goto P
}
bn=ak
T:dK=int32(*_u8(a,uint32(c)+24))
if dK&32!=0{goto U
}
ed=Fn14322(m,b+60,l1)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
p:aw=g
K=bn
V:if aw!=0{goto W
}
if K==0{goto X
}
Y:Fn11415(m,K)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
X:er= *(*int32)(unsafe.Add(a,_consts[70]))
if er!=0{goto c
}
es=int32(*_u8(a,uint32(c)+24))
if es&32!=0{goto c
}
et=int32(*_u8(a,uint32(ai)+5))
if et&32==0{goto c
}
bV= *_i32(a,uint32(ai)+28)
eu=int32(*_u8(a,uint32(bV-11)))
if eu&64!=0{goto Z
}
bW=1
ew=Fn12060(m,bV-16,l1,bW,bW)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if ew!=0{goto c
}
ey= *(*int32)(unsafe.Add(a,_consts[70]))
if ey!=0{goto c
}
aa:Fn12063(m,ai,l1)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
c:bX=0
*_i32(a,uint32(b)+88)=bX
*_i32(a,uint32(b)+84)=ah+5
*_i32(a,uint32(b)+80)=ah+1
s=b+80
eA=int32(*_u8(a,uint32(s)+8))
if eA==bX{goto ab
}
ac:eC=1
*_u8(a,uint32(s)+8)=uint8(eC)
L=0
ad:eE= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=eE+L*12
if L!=0{goto ae
}
af:Fn11415(m,ah)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
b1= *_i32(a,uint32(b)+52)
if b1==0{goto q
}
eO= *(*int32)(unsafe.Add(a,_consts[70]))
if eO!=0{goto ag
}
ah:if b1==2{goto ai
}
Fn11995(m)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
q:eS= *(*int32)(unsafe.Add(a,_consts[70]))
if eS==0{goto b
}
Fn13803(m,l1)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
aj:aS= *_i32(a,uint32(l0)+12)
cw= *_i32(a,uint32(aS)+12)
cx= *_i32(a,uint32(cw)+4)
cy= *_i32(a,uint32(aS)+8)
aT=20
*_i32(a,uint32(b)+20)=cy+aT
*_i32(a,uint32(b)+16)=cx+aT
Fn13876(m,0,8420096,b+16)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto b
C:if w!=0{goto ak
}
al:ci=int32(*_u8(a,uint32(c)+24))
if ci&32==0{goto e
}
aH= *_i32(a,uint32(l0)+16)
aI= *_i32(a,uint32(aH)+16)
cj= *_i32(a,uint32(l0)+12)
aJ= *_i32(a,uint32(cj)+12)
aK=0
aL= *(*int32)(unsafe.Add(a,_consts[74]))
if aL==aK{aM=aK
goto am
}
eY=int64(*_u32(a,uint32(aH)+8))
ck=Fn13327(m,aL,eY)
a=m.M
aM=base.B2i32(ck!=0)
am:if aM!=0{goto aj
}
if aI==0{goto e
}
j=aI
an:aN=0
aO= *(*int32)(unsafe.Add(a,_consts[76]))
if aO==aN{Q=aN
goto r
}
cl= *(*int32)(unsafe.Add(a,_consts[77]))
z=cl
aP=aO
ao:cm= *_i32(a,uint32(z+68))
if cm==j{Q=z
goto r
}
aQ=aP-1
if aQ!=0{z=z+176
aP=aQ
goto ao
}
Q=0
r:if Q==0{goto ap
}
if j==aJ{goto e
}
cn= *_i32(a,uint32(l0)+16)
co= *_i32(a,uint32(cn)+16)
cp= *_i32(a,uint32(co)+4)
cq= *_i32(a,uint32(aJ)+4)
cr= *_i32(a,uint32(l0)+12)
cs= *_i32(a,uint32(cr)+8)
ct= *_i32(a,uint32(j)+4)
A=20
*_i32(a,uint32(b)+44)=ct+A
*_i32(a,uint32(b)+36)=cs+A
*_i32(a,uint32(b)+32)=cq+A
*_i32(a,uint32(b)+40)=cp+A
Fn13876(m,0,8707337,b+32)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto b
ak:i=0
y=l0+48
aq:cd= *_i32(a,uint32(h)+28)
if uint32(i)<uint32(x){goto ar
}
aD=x
as:P=cd+aD*20
ce= *_i32(a,uint32(P)+8)
if ce&33554431!=0{goto at
}
au:aG=i+1
if w!=aG{i=aG
y=y+16
goto aq
}
goto al
ar:aD=i
goto as
at:aE=0
cf=Fn12060(m,P+4,y,aE,aE)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aF= *(*int32)(unsafe.Add(a,_consts[70]))
if aF!=0{goto s
}
if cf!=0{goto s
}
Fn12047(m,h,P,i+1,y)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
s:if aF!=0{goto b
}
goto au
ap:aR= *_i32(a,uint32(j)+8)
if aR!=0{j=aR
goto an
}
goto e
d:v= *_i32(a,uint32(b)+72)
if v!=0{goto av
}
aw: *_i32(a,uint32(b)+76)=0
Fn14330(m,aU)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
goto b
D:cA= *_i32(a,uint32(l0)+16)
aX=b+80
aY=0
aZ= *(*int32)(unsafe.Add(a,_consts[74]))
if aZ==aY{B=aY
goto j
}
eZ=int64(*_u32(a,uint32(cA)+8))
R=Fn13327(m,aZ,eZ)
a=m.M
a0=0
a1=base.B2i32(R!=a0)
if aX==a0{B=a1
goto j
}
if R==0{B=a1
goto j
}
e0= *_i64(a,uint32(R))
*_i64(a,uint32(aX))=e0
B=1
j:if B!=0{goto ax
}
cT=Fn14320(m,b+72,l0+16)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if cT!=0{goto h
}
goto d
ax:S= *_i32(a,uint32(b)+72)
if S==0{goto ay
}
cB= *_i32(a,uint32(S)+16)
T=cB+1
cC= *_i32(a,uint32(b)+76)
if uint32(T)<uint32(cC){V=T
a2=S
goto az
}
U=T
aA:cD=Fn13743(m,b+72,U,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
cF= *_i32(a,uint32(b)+72)
V=U
a2=cF
az:cG=103
*_u8(a,uint32(V+a2+19))=uint8(cG)
cH= *_i32(a,uint32(b)+72)
*_i32(a,uint32(cH)+16)=V
e1= *_i64(a,uint32(b)+80)
Fn14317(m,b+72,e1)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
Fn14317(m,b+72,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK=Fn14319(m,b+72,9844351,0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
W= *_i32(a,uint32(b)+72)
if W==0{goto aB
}
cM= *_i32(a,uint32(W)+16)
X=cM+1
cN= *_i32(a,uint32(b)+76)
if uint32(X)<uint32(cN){Z=X
a3=W
goto aC
}
Y=X
aD:cO=Fn13743(m,b+72,Y,0)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ= *_i32(a,uint32(b)+72)
Z=Y
a3=cQ
aC:cR=0
*_u8(a,uint32(Z+a3+19))=uint8(cR)
cS= *_i32(a,uint32(b)+72)
*_i32(a,uint32(cS)+16)=Z
goto h
ay:U=1
goto aA
aB:Y=1
goto aD
E:C=aa
goto F
G:e=0
f=l0+48
aE:cY= *_i32(a,uint32(c)+36)
cZ= *_i32(a,uint32(c)+32)
a8=cZ-1
if uint32(e)<uint32(a8){goto aF
}
a9=a8
aG:ba= *_i32(a,uint32(cY+a9<<4)+12)
if ba&2!=0{goto aH
}
if uint32(e)<uint32(aa){goto aI
}
dh=Fn14306(m,b+80,aV,e)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh== -1{goto d
}
dj=Fn14320(m,b+72,b+80)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
Fn13803(m,b+80)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if dj==0{goto d
}
f:bf=e+1
if C!=bf{e=bf
f=f+16
goto aE
}
goto H
aF:a9=e
goto aG
aH:ab= *_i32(a,uint32(b)+72)
if ab==0{goto aJ
}
c0= *_i32(a,uint32(ab)+16)
ac=c0+1
c1= *_i32(a,uint32(b)+76)
if uint32(ac)<uint32(c1){ae=ac
bb=ab
goto aK
}
ad=ac
aL:c2=Fn13743(m,b+72,ad,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(b)+72)
ae=ad
bb=c4
aK:c5=78
*_u8(a,uint32(ae+bb+19))=uint8(c5)
c6= *_i32(a,uint32(b)+72)
*_i32(a,uint32(c6)+16)=ae
goto f
aJ:ad=1
goto aL
aM:dm=Fn14320(m,b+72,b+80)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
Fn13803(m,b+80)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dm==0{goto d
}
goto f
aI:if ba&32!=0{goto aN
}
df=Fn14320(m,b+72,f)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df!=0{goto f
}
goto d
aN:bc=int32(*_u8(a,uint32(f+8)))
if bc==10{goto aO
}
af=f
be=bc
aP:if be&254!=6{goto aQ
}
D=0
*_i32(a,uint32(b)+88)=D
da= *(*int32)(unsafe.Add(a,_consts[78]))
db=Fn13433(m,D,da,D,8952861,12,b+80,1,af,D)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd= *(*int32)(unsafe.Add(a,_consts[70]))
if dd==0{goto aM
}
Fn13803(m,b+80)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto d
aO:bd= *_i32(a,uint32(f))
c7=int32(*_u8(a,uint32(bd)+16))
af=bd+8
be=c7
goto aP
aQ:c8=Fn14320(m,b+72,af)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8!=0{goto f
}
goto d
I:du=int32(*_u8(a,uint32(k)+4))
if du&64!=0{goto t
}
dv= *_i32(a,uint32(k))
bh=dv-1
*_i32(a,uint32(k))=bh
if bh!=0{goto t
}
Fn11415(m,k)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
t: *_i32(a,uint32(b)+72)=0
goto J
K:Fn14309(m,bi,b+60)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto c
o:if an!=g{aw=an
K=ao
goto V
}
bn=ao
goto T
aR:dC= *_i32(a,uint32(aj))
*_i32(a,uint32(l))=aj+4
g=dC
goto N
L:dA= *_i32(a,uint32(l)+4)
aj= *_i32(a,uint32(l))
if 3<uint32(dA-aj){goto aR
}
goto M
O:bj=0
an=bj
ao=bj
goto o
aS:dH= *_i32(a,uint32(am))
*_i32(a,uint32(n))=am+4
bl=dH
goto S
Q:dF= *_i32(a,uint32(n)+4)
am= *_i32(a,uint32(n))
if 3<uint32(dF-am){goto aS
}
goto R
U:dL=Fn14322(m,b+60,b+80)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if dL==0{goto p
}
dN=int32(*_u8(a,uint32(b)+88))
if dN!=7{goto aT
}
o= *_i32(a,uint32(b)+80)
N=1
bo=0
dO=int32(*_u8(a,uint32(o)+8))
if dO&4!=0{goto aU
}
bq= *_i32(a,uint32(o)+16)
dR= *_i32(a,uint32(o)+12)
br= *_i32(a,uint32(bq+(dR|base.I32_wrap_i64(N))<<2))
if br== -1{ap=bo
goto k
}
bs=br
aV:F=bs+bq
e6= *_i64(a,uint32(F)+16)
if e6!=N{goto u
}
dS= *_i32(a,uint32(F)+24)
if dS!=0{goto u
}
aq=F
v:p= *_i32(a,uint32(b)+80)
O=0
bu=0
dT=int32(*_u8(a,uint32(p)+8))
if dT&4!=0{goto aW
}
bw= *_i32(a,uint32(p)+16)
dW= *_i32(a,uint32(p)+12)
bx= *_i32(a,uint32(bw+(dW|base.I32_wrap_i64(O))<<2))
if bx== -1{ar=bu
goto l
}
by=bx
aX:G=by+bw
e8= *_i64(a,uint32(G)+16)
if e8!=O{goto w
}
dX= *_i32(a,uint32(G)+24)
if dX!=0{goto w
}
as=G
x:at=aq
bA=as
aY:dY= *_i32(a,uint32(l0)+16)
e9= *_i64(a,uint32(bA))
dZ=Fn14324(m,dY,e9)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if dZ==0{goto aZ
}
if at==0{goto y
}
bD= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(bD)+16)
d= *(*int32)(unsafe.Add(a,_consts[79]))
if H!=d{goto a0
}
bL=d
bM=bD
a1:d9= *(*int32)(unsafe.Add(a,_consts[80]))
ea= *_i32(a,uint32(d9)+112)
Fn11630(m,bL,bM,ea,at)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
y:Fn13803(m,b+80)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto p
aT:at=0
bA=b+80
goto aY
k:aq=ap
goto v
aU:e5=int64(*_u32(a,uint32(o)+20))
if uint64(N)<uint64(e5){goto a2
}
a3:aq=0
goto v
a2:dP= *_i32(a,uint32(o)+16)
bp=dP+base.I32_wrap_i64(N)<<4
dQ=int32(*_u8(a,uint32(bp)+8))
if dQ!=0{ap=bp
goto k
}
goto a3
a4:ap=bo
goto k
u:bt= *_i32(a,uint32(F)+12)
if bt!= -1{bs=bt
goto aV
}
goto a4
l:as=ar
goto x
aW:e7=int64(*_u32(a,uint32(p)+20))
if uint64(O)<uint64(e7){goto a5
}
a6:as=0
goto x
a5:dU= *_i32(a,uint32(p)+16)
bv=dU+base.I32_wrap_i64(O)<<4
dV=int32(*_u8(a,uint32(bv)+8))
if dV!=0{ar=bv
goto l
}
goto a6
a7:ar=bu
goto l
w:bz= *_i32(a,uint32(G)+12)
if bz!= -1{by=bz
goto aX
}
goto a7
aZ:bB= *_i32(a,uint32(l0)+12)
d1= *_i32(a,uint32(bB)+12)
d2= *_i32(a,uint32(d1)+4)
d3= *_i32(a,uint32(bB)+8)
bC=20
*_i32(a,uint32(b)+4)=d3+bC
*_i32(a,uint32(b))=d2+bC
Fn13876(m,0,8420096,b)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto y
a0:d5=int32(*_u8(a,uint32(d)+16))
if d5&1!=0{goto a8
}
bH=H
a9:I= *_i32(a,uint32(bH)+8)
bI=base.B2i32(I==d)
if I==d{J=bI
goto m
}
if I!=0{bH=I
goto a9
}
J=bI
m:bJ=J
ba:if bJ&1!=0{goto bb
}
bK=28091152
bc:d7= *_i32(a,uint32(bK))
d8= *_i32(a,uint32(l0)+16)
bL=d7
bM=d8
goto a1
a8:bE= *_i32(a,uint32(H)+312)
if bE==0{goto bd
}
d6= *_i32(a,uint32(H)+328)
au=d6
av=bE-1
be:bF= *_i32(a,uint32(au))
bG=base.B2i32(bF==d)
if bF==d{J=bG
goto m
}
if av!=0{au=au+4
av=av-1
goto be
}
J=bG
goto m
bd:bJ=0
goto ba
bb:bK=28091028
goto bc
W:q=K
bN=aw
bf:ef= *(*int32)(unsafe.Add(a,_consts[70]))
if ef!=0{goto g
}
bO= *_i32(a,uint32(q))
eg= *_i32(a,uint32(l0)+28)
if uint32(eg)<=uint32(bO){goto g
}
bP=l0+bO<<4
bQ=bP+48
if bQ==0{goto g
}
eh=int32(*_u8(a,uint32(bP+56)))
if eh!=10{goto g
}
ei= *_i32(a,uint32(bQ))
ej=m.G0
r=ej-16
m.G0=r
bR=q+8
ek= *_i32(a,uint32(bR)+8)
*_i32(a,uint32(r)+8)=ek
fa= *_i64(a,uint32(bR))
*_i64(a,uint32(r))=fa
ax=0
el= *(*int32)(unsafe.Add(a,_consts[81]))
bS= *_i32(a,uint32(el)+32)
if bS==ax{ay=ax
goto z
}
bT= *_i32(a,uint32(bS)+12)
if bT==0{ay=ax
goto z
}
em= *_i32(a,uint32(bT)+4)
ay=int32(uint32(em)>>31)
z:en=Fn11612(m,ei,r,ay)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
m.G0=r+16
bg:bU=bN-1
if bU!=0{q=q+24
bN=bU
goto bf
}
goto Y
g:Fn13803(m,q+8)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
goto bg
Z:ev=int32(*_u8(a,uint32(l1)+8))
if ev!=1{goto aa
}
goto c
bh:eD= *_i32(a,uint32(az))
*_i32(a,uint32(s))=az+4
L=eD
goto ad
ab:eB= *_i32(a,uint32(s)+4)
az= *_i32(a,uint32(s))
if 3<uint32(eB-az){goto bh
}
goto ac
ae:bY=L
bi:t=b+80
eF=int32(*_u8(a,uint32(t)+8))
if eF==0{goto bj
}
bk:eH=1
*_u8(a,uint32(t)+8)=uint8(eH)
b3=0
bl:u=b+80
eI=int32(*_u8(a,uint32(u)+8))
if eI==0{goto bm
}
bn:eK=1
*_u8(a,uint32(u)+8)=uint8(eK)
bZ=0
bo:Fn14331(m,b3,bZ)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
b0=bY-1
if b0!=0{bY=b0
goto bi
}
goto af
bp:fb= *_i64(a,uint32(aA))
*_i32(a,uint32(t))=aA+8
b3=fb
goto bl
bj:eG= *_i32(a,uint32(t)+4)
aA= *_i32(a,uint32(t))
if 7<uint32(eG-aA){goto bp
}
goto bk
bq:eL= *_i32(a,uint32(aB))
*_i32(a,uint32(u))=aB+4
bZ=eL
goto bo
bm:eJ= *_i32(a,uint32(u)+4)
aB= *_i32(a,uint32(u))
if 3<uint32(eJ-aB){goto bq
}
goto bn
ag:Fn11968(m)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
goto ah
ai:Fn11996(m)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
goto q
av:eU=int32(*_u8(a,uint32(v)+4))
if eU&64!=0{goto A
}
eV= *_i32(a,uint32(v))
b2=eV-1
*_i32(a,uint32(v))=b2
if b2!=0{goto A
}
Fn11415(m,v)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
A: *_i32(a,uint32(b)+72)=0
goto aw
}
func Fn14917(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var df,e,bg,bh,bi,aE,bj,ah,aF,h,f,j,bk,ai,bl,b int32
var bm,bn,bo,bp,O,aG,bq,aj,br,aH,dg,aI,bs,bt,ak,P int32
var dh,bu,bv,Q,di,al,d,q,c,am,an,aJ,bw,dj,bx,R int32
var by,dk,dl,bz,aK,dm,o,S,aL,bA,ao,bB,bC,bD,w,bE int32
var bF,bG,bH,bI,T,x,dn,do,bJ,aM,y,dp,dq,bK,r,ap int32
var bL,bM,bN,bO,bP,z,bQ,bR,bS,bT,bU,U,A,dr,ds,bV int32
var aN,B,dt,du,bW,aO,bX,dv,dw,dx,dy,dz,dA,dB,dC,dD int32
var g,bY,V,bZ,aq,dE,aP,aQ,W,ar,aR,dF,dG,b0,b1,b2 int32
var aS,aT,n,as,at,au,aU,s,t,av,X,C,b3,b4,b5,b6 int32
var b7,b8,Y,D,b9,ca,cb,cc,E,aV,cd,aW,aX,ce,dH,aY int32
var cf,cg,ch,ci,cj,k,l,dI,ck,dJ,cl,dK,cm,dL,cn,dM int32
var co,dN,cp,dO,cq,dP,cr,cs,dQ,aZ,dR,dS,dT,u,ct,dU int32
var cu,aw,dV,ax,cv,cw,cx,cy,a0,cz,ay,cA,a1,dW,a2,cB int32
var cC,i,a3,cD,a4,F,a5,az,a6,aA,a7,cE,dX,cF,Z,dY int32
var dZ,cG,a8,d0,cH,p,aa,a9,cI,aB,cJ,cK,cL,G,cM,cN int32
var cO,cP,cQ,ab,H,d1,d2,cR,ba,I,d3,d4,cS,v,aC,cT int32
var cU,cV,cW,cX,J,cY,cZ,c0,c1,c2,ac,K,d5,d6,c3,bb int32
var L,d7,d8,c4,bc,bd,c5,d9,N,c6,ea,c7,eb,c8,aD,ad int32
var ae,af,ag,c9,da,db,dc int32
var dd,be,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em,en,eo,ep int64
var eq,er,de,bf,es,et,eu,ev int64
_,_,_=dl,dE,dZ
df=m.G0
e=df-16
m.G0=e
bg= *_i32(a,uint32(l2)+4)
bh= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
bi= *_i32(a,uint32(l0)+196)
aE=4
bj= *_i32(a,uint32(l0)+200)
if uint32(bj)<=uint32(aE){goto w
}
ah=bj
x:if 6<=uint32(ah){goto y
}
aF=ah
z:h= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+12)
j=h+f
bk=base.B2i32(l3==j)
ai= *_i32(a,uint32(l0)+28)
bl=8
b=l3+l4
bm=b-15
bn=ai+h
bo=bm-bn
if uint32(bl)<=uint32(bo){goto A
}
bp=bo
B:O=b-16
if uint32(bn)<=uint32(O){goto C
}
aG=0
D:if uint32(ai)<uint32(ai+aG){goto E
}
F:if bk<l4-16{goto G
}
c9=l3
da=bh
db=bg
H: *_i32(a,uint32(l2)+4)=db
*_i32(a,uint32(l2))=da
m.G0=e+16
return b-c9
w:ah=aE
goto x
y:aF=6
goto z
A:bp=bl
goto B
C:aG=bp
goto D
E:bq= *_i32(a,uint32(l0)+36)
dd=base.I64_extend_i32_u(56-bq)
be= *_i64(a,uint32(l0)+80)
aj=ai
br=aG
I:aH=aj+h
switch aF-5{case 0:goto J
case 1:goto K
default:}
dg= *_i32(a,uint32(aH))
aI=int32(uint32(dg*-1640531535^base.I32_wrap_i64(be))>>(uint(24-bq)%32))
h: *_i32(a,uint32(l0+44+aj&7<<2))=aI
bs=1
bt=br-bs
if bt!=0{aj=aj+bs
br=bt
goto I
}
goto F
K:ed= *_i64(a,uint32(aH))
aI=base.I32_wrap_i64(int64(uint64(ed*-3523014627193847808^be)>>(uint(dd)%64)))
goto h
J:ec= *_i64(a,uint32(aH))
aI=base.I32_wrap_i64(int64(uint64(ec*-3523014627271114752^be)>>(uint(dd)%64)))
goto h
G:if uint32(aE)<uint32(bi){goto L
}
ak=4
M:P= *_i32(a,uint32(l0)+8)
dh= *_i32(a,uint32(l0)+16)
bu=P+f
bv=1
Q=b-32
di= *_i32(a,uint32(l0)+184)
al=bv<<(uint(di)%32)
d=l3
q=bh
c=l3+bk
am=bg
N:an=c+(bv-h)
aJ= *_i32(a,uint32(l0)+16)
if uint32(al)<uint32(an-aJ){goto O
}
bw=aJ
P:dj= *_i32(a,uint32(l0)+24)
if dj!=0{goto Q
}
bx=bw
R:if uint32(an-bx)<uint32(q){goto b
}
R=an-q
if 4294967292<uint32(R-f){goto b
}
by=c+1
dk= *_i32(a,uint32(by))
dl=base.B2i32(uint32(R)<uint32(f))
if uint32(R)<uint32(f){goto S
}
bz=h
T:aK=bz+R
dm= *_i32(a,uint32(aK))
if dk!=dm{goto b
}
o=c+5
S=aK+4
if uint32(R)<uint32(f){goto U
}
aL=b
V:bA=o+(aL-S)
if uint32(bA)<uint32(b){goto W
}
ao=b
X:bB=ao-3
if uint32(o)<uint32(bB){goto Y
}
T=S
x=o
Z:if uint32(ao-1)<=uint32(x){aM=T
y=x
goto i
}
dn=int32(*_u16(a,uint32(T)))
do=int32(*_u16(a,uint32(x)))
if dn!=do{aM=T
y=x
goto i
}
bJ=2
aM=T+bJ
y=x+bJ
i:if uint32(y)<uint32(ao){goto aa
}
bK=y
ab:r=bK-o
j:if aL==r+S{goto ac
}
bX=r
ad:n=by
as=bX+4
at=q
au=am
aU=1
k:s=n-d
t= *_i32(a,uint32(l1)+12)
if uint32(n)<=uint32(Q){goto ae
}
if uint32(d)<=uint32(Q){goto af
}
E=d
aV=t
ag:if uint32(n)<=uint32(E){goto c
}
cd=(n-E)&7
if cd==0{goto ah
}
aW=E
aX=aV
ce=cd
ai:dH=int32(*_u8(a,uint32(aW)))
*_u8(a,uint32(aX))=uint8(dH)
aY=1
cf=aX+aY
cg=aW+aY
ch=ce-aY
if ch!=0{aW=cg
aX=cf
ce=ch
goto ai
}
ci=cg
cj=cf
aj:if 4294967288<uint32(E-n){goto c
}
k=ci
l=cj
ak:dI=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(l))=uint8(dI)
ck=1
dJ=int32(*_u8(a,uint32(k+ck)))
*_u8(a,uint32(l+ck))=uint8(dJ)
cl=2
dK=int32(*_u8(a,uint32(k+cl)))
*_u8(a,uint32(l+cl))=uint8(dK)
cm=3
dL=int32(*_u8(a,uint32(k+cm)))
*_u8(a,uint32(l+cm))=uint8(dL)
cn=4
dM=int32(*_u8(a,uint32(k+cn)))
*_u8(a,uint32(l+cn))=uint8(dM)
co=5
dN=int32(*_u8(a,uint32(k+co)))
*_u8(a,uint32(l+co))=uint8(dN)
cp=6
dO=int32(*_u8(a,uint32(k+cp)))
*_u8(a,uint32(l+cp))=uint8(dO)
cq=7
dP=int32(*_u8(a,uint32(k+cq)))
*_u8(a,uint32(l+cq))=uint8(dP)
cr=8
cs=k+cr
if cs!=n{k=cs
l=l+cr
goto ak
}
c:dQ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=dQ+s
aZ= *_i32(a,uint32(l1)+4)
if uint32(s)<65536{u=aZ
goto l
}
*_i32(a,uint32(l1)+36)=1
dR= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aZ-dR)>>3
u=aZ
l: *_i32(a,uint32(u))=aU
*_u16(a,uint32(u)+4)=uint16(s)
ct=as-3
if 65536<=uint32(ct){goto al
}
am: *_u16(a,uint32(u)+6)=uint16(ct)
cu=u+8
*_i32(a,uint32(l1)+4)=cu
aw=n+as
dV= *_i32(a,uint32(l0)+220)
if dV!=0{goto an
}
ao:if uint32(O)<uint32(aw){goto ap
}
a3=aw
a4=cu
a5=au
a6=at
i=a3
cD=a4
F=a5
az=a6
aq:aA=i-h
a7= *_i32(a,uint32(l0)+16)
if uint32(al)<uint32(aA-a7){goto ar
}
cE=a7
as:dX= *_i32(a,uint32(l0)+24)
if dX!=0{goto at
}
cF=cE
au:if uint32(aA-cF)<uint32(F){goto d
}
Z=aA-F
if 4294967292<uint32(Z-f){goto d
}
dY= *_i32(a,uint32(i))
dZ=base.B2i32(uint32(Z)<uint32(f))
if uint32(Z)<uint32(f){goto av
}
cG=h
aw:a8=cG+Z
d0= *_i32(a,uint32(a8))
if dY!=d0{goto d
}
cH=4
p=i+cH
aa=a8+cH
if uint32(Z)<uint32(f){goto ax
}
a9=b
ay:cI=p+(a9-aa)
if uint32(cI)<uint32(b){goto az
}
aB=b
aA:cJ=aB-3
if uint32(p)<uint32(cJ){goto aB
}
ab=aa
H=p
aC:if uint32(aB-1)<=uint32(H){ba=ab
I=H
goto m
}
d1=int32(*_u16(a,uint32(ab)))
d2=int32(*_u16(a,uint32(H)))
if d1!=d2{ba=ab
I=H
goto m
}
cR=2
ba=ab+cR
I=H+cR
m:if uint32(I)<uint32(aB){goto aD
}
cS=I
aE:v=cS-p
n:if a9==v+aa{goto aF
}
bd=v
aG:if uint32(i)<=uint32(Q){goto aH
}
N=cD
aI:c6=1
*_i32(a,uint32(N))=c6
ea=0
*_u16(a,uint32(N)+4)=uint16(ea)
c7=bd+c6
if 65536<=uint32(c7){goto aJ
}
aK: *_u16(a,uint32(N)+6)=uint16(c7)
c8=N+8
*_i32(a,uint32(l1)+4)=c8
aD=i+bd+4
if uint32(aD)<=uint32(O){a3=aD
a4=c8
a5=az
a6=F
i=a3
cD=a4
F=a5
az=a6
goto aq
}
ad=aD
ae=F
af=aD
ag=az
e:if uint32(af)<uint32(O){d=ad
q=ae
c=af
am=ag
goto N
}
c9=ad
da=ae
db=ag
goto H
L:ak=bi
goto M
b: *_i32(a,uint32(e)+12)=999999999
switch ah-4{case 0:goto aL
case 1:goto aM
default:}
switch ak-4{case 0:goto aN
case 1:goto aO
default:}
dD=Fn14926(m,l0,c,b,e+12)
a=m.M
g=dD
a:if uint32(g)<=3{goto aP
}
V= *_i32(a,uint32(e)+12)
if uint32(V)<4{goto aQ
}
if uint32(c)<=uint32(d){goto o
}
bZ=c-(h+V)
aq=bZ+3
dE=base.B2i32(uint32(aq)<uint32(f))
if uint32(aq)<uint32(f){goto aR
}
aP=h
aS:if uint32(aq)<uint32(f){goto aT
}
aQ=j
aU:if uint32(aP+aq)<=uint32(aQ){goto o
}
W=c-1
ar=bZ+aP+2
aR=g
aV:dF=int32(*_u8(a,uint32(W)))
dG=int32(*_u8(a,uint32(ar)))
if dF!=dG{goto aW
}
b0=1
b1=W-b0
b2=aR+b0
if uint32(d)<uint32(W){goto aX
}
aY:aS=b2
aT=b1+1
p:n=aT
as=aS
at=V-3
au=q
aU=V
goto k
O:bw=an-al
goto P
Q:bx=aJ
goto R
S:bz=P
goto T
U:aL=bu
goto V
aZ:r=int32(uint32(base.I32_ctz(bC^bD))>>3)
goto j
W:ao=bA
goto X
Y:bC= *_i32(a,uint32(S))
bD= *_i32(a,uint32(o))
if bC!=bD{goto aZ
}
w=0
a0:bE=w+(c+9)
if uint32(bB)<=uint32(bE){goto a1
}
bF=w+4
bG= *_i32(a,uint32(w+(aK+8)))
bH= *_i32(a,uint32(bE))
if bG==bH{w=bF
goto a0
}
r=int32(uint32(base.I32_ctz(bH^bG))>>3)+bF
goto j
a1:bI=4
T=S+w+bI
x=o+w+bI
goto Z
aa:dp=int32(*_u8(a,uint32(aM)))
dq=int32(*_u8(a,uint32(y)))
bK=y+base.B2i32(dp==dq)
goto ab
ac:ap=o+r
bL=b-3
if uint32(bL)<=uint32(ap){goto a2
}
bM= *_i32(a,uint32(j))
bN= *_i32(a,uint32(ap))
if bM!=bN{goto a3
}
bO=4
bP=o+r
z=0
a4:bQ=bP+bO+z
if uint32(bL)<=uint32(bQ){goto a5
}
bR=z+4
bS= *_i32(a,uint32(z+(j+bO)))
bT= *_i32(a,uint32(bQ))
if bS==bT{z=bR
goto a4
}
aO=int32(uint32(base.I32_ctz(bS^bT))>>3)+bR
q:bX=aO+r
goto ad
a3:aO=int32(uint32(base.I32_ctz(bM^bN))>>3)
goto q
f:if uint32(B)<uint32(b){goto a6
}
bW=B
a7:aO=bW-ap
goto q
r:if uint32(b-1)<=uint32(A){aN=U
B=A
goto f
}
dr=int32(*_u16(a,uint32(U)))
ds=int32(*_u16(a,uint32(A)))
if dr!=ds{aN=U
B=A
goto f
}
bV=2
aN=U+bV
B=A+bV
goto f
a2:U=j
A=ap
goto r
a5:bU=4
U=j+z+bU
A=bP+z+bU
goto r
a6:dt=int32(*_u8(a,uint32(aN)))
du=int32(*_u8(a,uint32(B)))
bW=B+base.B2i32(dt==du)
goto a7
aM:switch ak-4{case 0:goto a8
case 1:goto a9
default:}
dA=Fn14923(m,l0,c,b,e+12)
a=m.M
g=dA
goto a
aL:switch ak-4{case 0:goto ba
case 1:goto bb
default:}
dx=Fn14920(m,l0,c,b,e+12)
a=m.M
g=dx
goto a
bb:dw=Fn14919(m,l0,c,b,e+12)
a=m.M
g=dw
goto a
ba:dv=Fn14918(m,l0,c,b,e+12)
a=m.M
g=dv
goto a
a9:dz=Fn14922(m,l0,c,b,e+12)
a=m.M
g=dz
goto a
a8:dy=Fn14921(m,l0,c,b,e+12)
a=m.M
g=dy
goto a
aO:dC=Fn14925(m,l0,c,b,e+12)
a=m.M
g=dC
goto a
aN:dB=Fn14924(m,l0,c,b,e+12)
a=m.M
g=dB
goto a
aP:bY=c-d
*_i32(a,uint32(l0)+220)=base.B2i32(2303<uint32(bY))
ad=d
ae=q
af=c+int32(uint32(bY)>>8)+1
ag=am
goto e
aQ:n=c
as=g
at=q
au=am
aU=V
goto k
o:aS=g
aT=c
goto p
aR:aP=P
goto aS
aT:aQ=P+dh
goto aU
aW:aS=aR
aT=W+1
goto p
aX:if uint32(aQ)<uint32(ar){W=b1
ar=ar-1
aR=b2
goto aV
}
goto aY
s:dS= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=dS+s
dT= *_i32(a,uint32(l1)+4)
u=dT
goto l
ae:ee= *_i64(a,uint32(d))
ef= *_i64(a,uint32(d)+8)
*_i64(a,uint32(t)+8)=ef
*_i64(a,uint32(t))=ee
if uint32(s)<17{goto s
}
eg= *_i64(a,uint32(d)+16)
av= *_i32(a,uint32(l1)+12)
eh= *_i64(a,uint32(d)+24)
*_i64(a,uint32(av)+24)=eh
*_i64(a,uint32(av)+16)=eg
if uint32(s)<33{goto s
}
X=d+48
C=av+32
bc:b3=16
b4=X-b3
ei= *_i64(a,uint32(b4))
ej= *_i64(a,uint32(b4)+8)
*_i64(a,uint32(C)+8)=ej
*_i64(a,uint32(C))=ei
ek= *_i64(a,uint32(X))
el= *_i64(a,uint32(X)+8)
*_i64(a,uint32(C+24))=el
*_i64(a,uint32(C+b3))=ek
b5=32
b6=C+b5
if uint32(b6)<uint32(av+s){X=X+b5
C=b6
goto bc
}
goto c
af:em= *_i64(a,uint32(d))
en= *_i64(a,uint32(d)+8)
*_i64(a,uint32(t)+8)=en
*_i64(a,uint32(t))=em
b7=Q-d
b8=t+b7
if 17<=uint32(b7){goto bd
}
be:E=Q
aV=b8
goto ag
bd:Y=d+32
D=t+16
bf:b9=16
ca=Y-b9
eo= *_i64(a,uint32(ca))
ep= *_i64(a,uint32(ca)+8)
*_i64(a,uint32(D)+8)=ep
*_i64(a,uint32(D))=eo
eq= *_i64(a,uint32(Y))
er= *_i64(a,uint32(Y)+8)
*_i64(a,uint32(D+24))=er
*_i64(a,uint32(D+b9))=eq
cb=32
cc=D+cb
if uint32(cc)<uint32(b8){Y=Y+cb
D=cc
goto bf
}
goto be
ah:ci=E
cj=aV
goto aj
al: *_i32(a,uint32(l1)+36)=2
dU= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(u-dU)>>3
goto am
an:ax= *_i32(a,uint32(l0)+28)
cv=8
cw=ax+h
cx=bm-cw
if uint32(cv)<=uint32(cx){goto bg
}
cy=cx
bh:if uint32(cw)<=uint32(O){goto bi
}
a0=0
bj:if uint32(ax)<uint32(ax+a0){goto bk
}
bl: *_i32(a,uint32(l0)+220)=0
goto ao
bg:cy=cv
goto bh
bi:a0=cy
goto bj
bk:cz= *_i32(a,uint32(l0)+36)
de=base.I64_extend_i32_u(56-cz)
bf= *_i64(a,uint32(l0)+80)
ay=ax
cA=a0
bm:a1=ay+h
switch aF-5{case 0:goto bn
case 1:goto bo
default:}
dW= *_i32(a,uint32(a1))
a2=int32(uint32(dW*-1640531535^base.I32_wrap_i64(bf))>>(uint(24-cz)%32))
t: *_i32(a,uint32(l0+44+ay&7<<2))=a2
cB=1
cC=cA-cB
if cC!=0{ay=ay+cB
cA=cC
goto bm
}
goto bl
bo:et= *_i64(a,uint32(a1))
a2=base.I32_wrap_i64(int64(uint64(et*-3523014627193847808^bf)>>(uint(de)%64)))
goto t
bn:es= *_i64(a,uint32(a1))
a2=base.I32_wrap_i64(int64(uint64(es*-3523014627271114752^bf)>>(uint(de)%64)))
goto t
ap:ad=aw
ae=at
af=aw
ag=au
goto e
bp:ad=i
ae=az
af=i
ag=F
goto e
d:goto bp
ar:cE=aA-al
goto as
at:cF=a7
goto au
av:cG=P
goto aw
ax:a9=bu
goto ay
bq:v=int32(uint32(base.I32_ctz(cK^cL))>>3)
goto n
az:aB=cI
goto aA
aB:cK= *_i32(a,uint32(aa))
cL= *_i32(a,uint32(p))
if cK!=cL{goto bq
}
dc=8
G=0
br:cM=G+(i+dc)
if uint32(cJ)<=uint32(cM){goto bs
}
cN=G+4
cO= *_i32(a,uint32(G+(a8+dc)))
cP= *_i32(a,uint32(cM))
if cO==cP{G=cN
goto br
}
v=int32(uint32(base.I32_ctz(cP^cO))>>3)+cN
goto n
bs:cQ=4
ab=aa+G+cQ
H=p+G+cQ
goto aC
aD:d3=int32(*_u8(a,uint32(ba)))
d4=int32(*_u8(a,uint32(I)))
cS=I+base.B2i32(d3==d4)
goto aE
aF:aC=p+v
cT=b-3
if uint32(cT)<=uint32(aC){goto bt
}
cU= *_i32(a,uint32(j))
cV= *_i32(a,uint32(aC))
if cU!=cV{goto bu
}
cW=4
cX=p+v
J=0
bv:cY=cX+cW+J
if uint32(cT)<=uint32(cY){goto bw
}
cZ=J+4
c0= *_i32(a,uint32(J+(j+cW)))
c1= *_i32(a,uint32(cY))
if c0==c1{J=cZ
goto bv
}
bc=int32(uint32(base.I32_ctz(c0^c1))>>3)+cZ
u:bd=bc+v
goto aG
bu:bc=int32(uint32(base.I32_ctz(cU^cV))>>3)
goto u
g:if uint32(L)<uint32(b){goto bx
}
c4=L
by:bc=c4-aC
goto u
v:if uint32(b-1)<=uint32(K){bb=ac
L=K
goto g
}
d5=int32(*_u16(a,uint32(ac)))
d6=int32(*_u16(a,uint32(K)))
if d5!=d6{bb=ac
L=K
goto g
}
c3=2
bb=ac+c3
L=K+c3
goto g
bt:ac=j
K=aC
goto v
bw:c2=4
ac=j+J+c2
K=cX+J+c2
goto v
bx:d7=int32(*_u8(a,uint32(bb)))
d8=int32(*_u8(a,uint32(L)))
c4=L+base.B2i32(d7==d8)
goto by
aH:eu= *_i64(a,uint32(i))
c5= *_i32(a,uint32(l1)+12)
ev= *_i64(a,uint32(i)+8)
*_i64(a,uint32(c5)+8)=ev
*_i64(a,uint32(c5))=eu
d9= *_i32(a,uint32(l1)+4)
N=d9
goto aI
aJ: *_i32(a,uint32(l1)+36)=2
eb= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(N-eb)>>3
goto aK
}
func Fn14929(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var eQ,e,b8,b9,b,q,c,d,ca,F,eR,a0,S,ax,eS,t int32
var cb,cc,cd,bk,f,i,l,bl,ce,cf,bm,cg,a1,bn,ch,eT int32
var ci,ay,eU,eV,cj,bo,eW,u,az,bp,ck,a2,cl,cm,cn,T int32
var co,cp,cq,cr,cs,aA,U,eX,eY,ct,bq,V,eZ,e0,cu,G int32
var a3,cv,cw,cx,cy,cz,W,cA,cB,cC,cD,cE,aB,X,e1,e2 int32
var cF,br,Y,e3,e4,cG,bs,cH,v,e5,e6,e7,H,e8,a4,bt int32
var e9,bu,I,w,x,bv,J,cI,aC,K,bw,cJ,fa,cK,aD,fb int32
var fc,cL,bx,fd,y,aE,by,cM,a5,cN,cO,cP,Z,cQ,cR,cS int32
var cT,cU,aF,aa,fe,ff,cV,bz,ab,fg,fh,cW,L,a6,cX,cY int32
var cZ,c0,c1,ac,c2,c3,c4,c5,c6,aG,ad,fi,fj,c7,bA,ae int32
var fk,fl,c8,bB,bC,c9,da,g,h,j,fm,fn,fo,aH,db,dc int32
var dd,aI,af,bD,de,fp,df,aJ,fq,fr,dg,bE,fs,z,aK,bF int32
var dh,a7,di,dj,dk,ag,dl,dm,dn,do,dp,aL,ah,ft,fu,dq int32
var bG,ai,fv,fw,dr,N,a8,ds,dt,du,dv,dw,aj,dx,dy,dz int32
var dA,dB,aM,ak,fx,fy,dC,bH,al,fz,fA,dD,bI,bJ,dE,dF int32
var r,s,A,fB,fC,fD,aN,dG,dH,bK,bL,dI,aO,B,C,n int32
var dJ,a9,fE,bM,bN,aP,bO,ba,fF,fG,dK,dL,dM,bb,bc,bP int32
var bQ,D,bR,O,P,bd,aQ,am,dN,dO,dP,dQ,dR,dS,aR,an int32
var dT,dU,dV,dW,ao,bS,dX,bT,bU,dY,fH,bV,dZ,d0,d1,d2 int32
var d3,o,p,fI,d4,fJ,d5,fK,d6,fL,d7,fM,d8,fN,d9,fO int32
var ea,fP,eb,ec,fQ,bW,fR,fS,fT,ed,Q,ee,fU,ef,be,fV int32
var k,bX,eg,bY,bf,bZ,ap,b0,bg,b1,eh,fW,ei,aS,fX,fY int32
var ej,b2,fZ,ek,E,aT,b3,el,bh,em,en,eo,aq,ep,eq,er int32
var es,et,aU,ar,f0,f1,eu,b4,as,f2,f3,ev,R,bi,ew,ex int32
var ey,ez,eA,at,eB,eC,eD,eE,eF,aV,au,f4,f5,eG,b5,av int32
var f6,f7,eH,b6,b7,eI,f8,aw,eJ,f9,eK,ga,eL,bj,aW,aX int32
var aY,aZ,eM,eN,eO,eP int32
var gb,gc,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp,gq,gr int64
_,_,_,_,_,_=eV,e8,fc,fr,fE,fY
eQ=m.G0
e=eQ-16
m.G0=e
b8= *_i32(a,uint32(l2)+4)
b9= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
q= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+12)
d=q+c
ca=base.B2i32(l3==d)
if ca<l4-8{goto I
}
eM=l3
eN=b9
eO=b8
J: *_i32(a,uint32(l2)+4)=eO
*_i32(a,uint32(l2))=eN
m.G0=e+16
return b-eM
I:F= *_i32(a,uint32(l0)+8)
eR= *_i32(a,uint32(l0)+16)
a0=c+F
S=b-8
ax=b-32
eS= *_i32(a,uint32(l0)+184)
t=int32(1)<<(uint(eS)%32)
cb=4
cc= *_i32(a,uint32(l0)+200)
if uint32(cc)<=uint32(cb){goto K
}
cd=cc
L:bk=cd-4
f=l3
i=l3+ca
l=b9
bl=b8
M:ce=1
cf=i+ce
bm=0
cg=i-q
a1=cg+ce
bn= *_i32(a,uint32(l0)+16)
if uint32(t)<uint32(a1-bn){goto N
}
ch=bn
O:eT= *_i32(a,uint32(l0)+24)
if eT!=0{goto P
}
ci=ch
Q:if uint32(a1-ci)<uint32(l){v=bm
goto d
}
ay=a1-l
if 4294967292<uint32(ay-c){v=bm
goto d
}
eU= *_i32(a,uint32(cf))
eV=base.B2i32(uint32(ay)<uint32(c))
if uint32(ay)<uint32(c){goto R
}
cj=q
S:bo=cj+ay
eW= *_i32(a,uint32(bo))
if eU!=eW{v=bm
goto d
}
u=i+5
az=bo+4
if uint32(ay)<uint32(c){goto T
}
bp=b
U:ck=u+(bp-az)
if uint32(ck)<uint32(b){goto V
}
a2=b
W:cl=a2-3
if uint32(u)<uint32(cl){goto X
}
aA=az
U=u
Y:if uint32(a2-1)<=uint32(U){bq=aA
V=U
goto n
}
eX=int32(*_u16(a,uint32(aA)))
eY=int32(*_u16(a,uint32(U)))
if eX!=eY{bq=aA
V=U
goto n
}
ct=2
bq=aA+ct
V=U+ct
n:if uint32(V)<uint32(a2){goto Z
}
cu=V
aa:G=cu-u
o:if bp==G+az{goto ab
}
cH=G
ac:v=cH+4
d: *_i32(a,uint32(e)+12)=999999999
switch bk{case 0:goto ad
case 1:goto ae
default:}
e7=Fn14916(m,l0,i,b,e+12)
a=m.M
H=e7
p:e8=base.B2i32(uint32(v)<uint32(H))
if uint32(v)<uint32(H){goto af
}
a4=v
ag:if 4<=uint32(a4){goto ah
}
ed=i-f
*_i32(a,uint32(l0)+220)=base.B2i32(2303<uint32(ed))
aW=f
aX=i+int32(uint32(ed)>>8)+1
aY=l
aZ=bl
e:if uint32(aX)<uint32(S){f=aW
i=aX
l=aY
bl=aZ
goto M
}
eM=aW
eN=aY
eO=aZ
goto J
K:cd=cb
goto L
N:ch=a1-t
goto O
P:ci=bn
goto Q
R:cj=F
goto S
T:bp=a0
goto U
ai:G=int32(uint32(base.I32_ctz(cm^cn))>>3)
goto o
V:a2=ck
goto W
X:cm= *_i32(a,uint32(az))
cn= *_i32(a,uint32(u))
if cm!=cn{goto ai
}
T=0
aj:co=T+(i+9)
if uint32(cl)<=uint32(co){goto ak
}
cp=T+4
cq= *_i32(a,uint32(T+(bo+8)))
cr= *_i32(a,uint32(co))
if cq==cr{T=cp
goto aj
}
G=int32(uint32(base.I32_ctz(cr^cq))>>3)+cp
goto o
ak:cs=4
aA=az+T+cs
U=u+T+cs
goto Y
Z:eZ=int32(*_u8(a,uint32(bq)))
e0=int32(*_u8(a,uint32(V)))
cu=V+base.B2i32(eZ==e0)
goto aa
ab:a3=u+G
cv=b-3
if uint32(cv)<=uint32(a3){goto al
}
cw= *_i32(a,uint32(d))
cx= *_i32(a,uint32(a3))
if cw!=cx{goto am
}
cy=4
cz=u+G
W=0
an:cA=cz+cy+W
if uint32(cv)<=uint32(cA){goto ao
}
cB=W+4
cC= *_i32(a,uint32(W+(d+cy)))
cD= *_i32(a,uint32(cA))
if cC==cD{W=cB
goto an
}
bs=int32(uint32(base.I32_ctz(cC^cD))>>3)+cB
q:cH=bs+G
goto ac
am:bs=int32(uint32(base.I32_ctz(cw^cx))>>3)
goto q
f:if uint32(Y)<uint32(b){goto ap
}
cG=Y
aq:bs=cG-a3
goto q
r:if uint32(b-1)<=uint32(X){br=aB
Y=X
goto f
}
e1=int32(*_u16(a,uint32(aB)))
e2=int32(*_u16(a,uint32(X)))
if e1!=e2{br=aB
Y=X
goto f
}
cF=2
br=aB+cF
Y=X+cF
goto f
al:aB=d
X=a3
goto r
ao:cE=4
aB=d+W+cE
X=cz+W+cE
goto r
ap:e3=int32(*_u8(a,uint32(br)))
e4=int32(*_u8(a,uint32(Y)))
cG=Y+base.B2i32(e3==e4)
goto aq
g: *_i32(a,uint32(Q))=B
*_u16(a,uint32(Q)+4)=uint16(O)
ee=bQ-3
if 65536<=uint32(ee){goto ar
}
as: *_u16(a,uint32(Q)+6)=uint16(ee)
ef=Q+8
*_i32(a,uint32(l1)+4)=ef
be=bQ+D
fV= *_i32(a,uint32(l0)+220)
if fV!=0{goto at
}
au:if uint32(S)<uint32(be){goto av
}
bX=be
bY=ef
bZ=bP
b0=bR
k=bX
eg=bY
bf=bZ
ap=b0
aw:bg=k-q
b1= *_i32(a,uint32(l0)+16)
if uint32(t)<uint32(bg-b1){goto ax
}
eh=b1
ay:fW= *_i32(a,uint32(l0)+24)
if fW!=0{goto az
}
ei=eh
aA:if uint32(bg-ei)<uint32(ap){goto h
}
aS=bg-ap
if 4294967292<uint32(aS-c){goto h
}
fX= *_i32(a,uint32(k))
fY=base.B2i32(uint32(aS)<uint32(c))
if uint32(aS)<uint32(c){goto aB
}
ej=q
aC:b2=ej+aS
fZ= *_i32(a,uint32(b2))
if fX!=fZ{goto h
}
ek=4
E=k+ek
aT=b2+ek
if uint32(aS)<uint32(c){goto aD
}
b3=b
aE:el=E+(b3-aT)
if uint32(el)<uint32(b){goto aF
}
bh=b
aG:em=bh-3
if uint32(E)<uint32(em){goto aH
}
aU=aT
ar=E
aI:if uint32(bh-1)<=uint32(ar){b4=aU
as=ar
goto s
}
f0=int32(*_u16(a,uint32(aU)))
f1=int32(*_u16(a,uint32(ar)))
if f0!=f1{b4=aU
as=ar
goto s
}
eu=2
b4=aU+eu
as=ar+eu
s:if uint32(as)<uint32(bh){goto aJ
}
ev=as
aK:R=ev-E
t:if b3==R+aT{goto aL
}
b7=R
aM:if uint32(k)<=uint32(ax){goto aN
}
aw=eg
aO:eJ=1
*_i32(a,uint32(aw))=eJ
f9=0
*_u16(a,uint32(aw)+4)=uint16(f9)
eK=b7+eJ
if 65536<=uint32(eK){goto aP
}
aQ: *_u16(a,uint32(aw)+6)=uint16(eK)
eL=aw+8
*_i32(a,uint32(l1)+4)=eL
bj=k+b7+4
if uint32(bj)<=uint32(S){bX=bj
bY=eL
bZ=ap
b0=bf
k=bX
eg=bY
bf=bZ
ap=b0
goto aw
}
aW=bj
aX=bj
aY=ap
aZ=bf
goto e
ae:e6=Fn14915(m,l0,i,b,e+12)
a=m.M
H=e6
goto p
ad:e5=Fn14914(m,l0,i,b,e+12)
a=m.M
H=e5
goto p
af:a4=H
goto ag
ah:if uint32(v)<uint32(H){goto aR
}
bt=cf
aS:e9= *_i32(a,uint32(e)+12)
if uint32(v)<uint32(H){goto aT
}
bu=1
aU:if uint32(S)<=uint32(i){B=bu
C=a4
n=bt
goto c
}
I=i
w=bu
x=a4
bv=cg
J=bt
aV:cI=1
aC=bv+cI
K=I+cI
if w==0{goto aW
}
bw= *_i32(a,uint32(l0)+16)
if uint32(t)<uint32(aC-bw){goto aX
}
cJ=bw
aY:fa= *_i32(a,uint32(l0)+24)
if fa!=0{goto aZ
}
cK=cJ
a0:if uint32(aC-cK)<uint32(l){g=w
h=x
j=J
goto a
}
aD=aC-l
if 4294967292<uint32(aD-c){g=w
h=x
j=J
goto a
}
fb= *_i32(a,uint32(K))
fc=base.B2i32(uint32(aD)<uint32(c))
if uint32(aD)<uint32(c){goto a1
}
cL=q
a2:bx=cL+aD
fd= *_i32(a,uint32(bx))
if fb!=fd{g=w
h=x
j=J
goto a
}
y=I+5
aE=bx+4
if uint32(aD)<uint32(c){goto a3
}
by=b
a4:cM=y+(by-aE)
if uint32(cM)<uint32(b){goto a5
}
a5=b
a6:cN=a5-3
if uint32(y)<uint32(cN){goto a7
}
aF=aE
aa=y
a8:if uint32(a5-1)<=uint32(aa){bz=aF
ab=aa
goto u
}
fe=int32(*_u16(a,uint32(aF)))
ff=int32(*_u16(a,uint32(aa)))
if fe!=ff{bz=aF
ab=aa
goto u
}
cV=2
bz=aF+cV
ab=aa+cV
u:if uint32(ab)<uint32(a5){goto a9
}
cW=ab
ba:L=cW-y
v:if by==L+aE{goto bb
}
bC=L
bc:if 4294967291<uint32(bC){g=w
h=x
j=J
goto a
}
c9=3
da=bC+4
if da*c9<=base.I32_clz(w)+x*c9-30{g=w
h=x
j=J
goto a
}
g=1
h=da
j=K
a: *_i32(a,uint32(e)+8)=999999999
switch bk{case 0:goto bd
case 1:goto be
default:}
fo=Fn14916(m,l0,K,b,e+8)
a=m.M
aH=fo
w:if uint32(aH)<4{goto x
}
db= *_i32(a,uint32(e)+8)
dc=2
if base.I32_clz(db)+aH<<(uint(dc)%32)-31<=base.I32_clz(g)+h<<(uint(dc)%32)-27{goto x
}
bK=db
bL=aH
dI=aC
aO=K
bf:if uint32(aO)<uint32(S){I=aO
w=bK
x=bL
bv=dI
J=aO
goto aV
}
B=bK
C=bL
n=aO
c:if uint32(B)<4{goto bg
}
if uint32(n)<=uint32(f){bb=C
bc=n
goto i
}
dJ=n-(B+q)
a9=dJ+3
fE=base.B2i32(uint32(a9)<uint32(c))
if uint32(a9)<uint32(c){goto bh
}
bM=q
bi:if uint32(a9)<uint32(c){goto bj
}
bN=d
bk:if uint32(bM+a9)<=uint32(bN){bb=C
bc=n
goto i
}
aP=n-1
bO=C
ba=dJ+bM+2
bl:fF=int32(*_u8(a,uint32(aP)))
fG=int32(*_u8(a,uint32(ba)))
if fF!=fG{goto bm
}
dK=1
dL=aP-dK
dM=bO+dK
if uint32(f)<uint32(aP){goto bn
}
bo:bb=dM
bc=dL+1
i:bP=B-3
bQ=bb
D=bc
bR=l
bp:O=D-f
P= *_i32(a,uint32(l1)+12)
if uint32(D)<=uint32(ax){goto bq
}
if uint32(f)<=uint32(ax){goto br
}
ao=f
bS=P
bs:if uint32(D)<=uint32(ao){goto j
}
dX=(D-ao)&7
if dX==0{goto bt
}
bT=bS
bU=ao
dY=dX
bu:fH=int32(*_u8(a,uint32(bU)))
*_u8(a,uint32(bT))=uint8(fH)
bV=1
dZ=bT+bV
d0=bU+bV
d1=dY-bV
if d1!=0{bT=dZ
bU=d0
dY=d1
goto bu
}
d2=dZ
d3=d0
bv:if 4294967288<uint32(ao-D){goto j
}
o=d2
p=d3
bw:fI=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(o))=uint8(fI)
d4=1
fJ=int32(*_u8(a,uint32(p+d4)))
*_u8(a,uint32(o+d4))=uint8(fJ)
d5=2
fK=int32(*_u8(a,uint32(p+d5)))
*_u8(a,uint32(o+d5))=uint8(fK)
d6=3
fL=int32(*_u8(a,uint32(p+d6)))
*_u8(a,uint32(o+d6))=uint8(fL)
d7=4
fM=int32(*_u8(a,uint32(p+d7)))
*_u8(a,uint32(o+d7))=uint8(fM)
d8=5
fN=int32(*_u8(a,uint32(p+d8)))
*_u8(a,uint32(o+d8))=uint8(fN)
d9=6
fO=int32(*_u8(a,uint32(p+d9)))
*_u8(a,uint32(o+d9))=uint8(fO)
ea=7
fP=int32(*_u8(a,uint32(p+ea)))
*_u8(a,uint32(o+ea))=uint8(fP)
eb=8
ec=p+eb
if ec!=D{o=o+eb
p=ec
goto bw
}
j:fQ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fQ+O
bW= *_i32(a,uint32(l1)+4)
if uint32(O)<65536{Q=bW
goto g
}
*_i32(a,uint32(l1)+36)=1
fR= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bW-fR)>>3
Q=bW
goto g
aR:bt=i
goto aS
aT:bu=e9
goto aU
aW:g=0
h=x
j=J
goto a
aX:cJ=aC-t
goto aY
aZ:cK=bw
goto a0
a1:cL=F
goto a2
a3:by=a0
goto a4
bx:L=int32(uint32(base.I32_ctz(cO^cP))>>3)
goto v
a5:a5=cM
goto a6
a7:cO= *_i32(a,uint32(aE))
cP= *_i32(a,uint32(y))
if cO!=cP{goto bx
}
Z=0
by:cQ=Z+(I+9)
if uint32(cN)<=uint32(cQ){goto bz
}
cR=Z+4
cS= *_i32(a,uint32(Z+(bx+8)))
cT= *_i32(a,uint32(cQ))
if cS==cT{Z=cR
goto by
}
L=int32(uint32(base.I32_ctz(cT^cS))>>3)+cR
goto v
bz:cU=4
aF=aE+Z+cU
aa=y+Z+cU
goto a8
a9:fg=int32(*_u8(a,uint32(bz)))
fh=int32(*_u8(a,uint32(ab)))
cW=ab+base.B2i32(fg==fh)
goto ba
bb:a6=y+L
cX=b-3
if uint32(cX)<=uint32(a6){goto bA
}
cY= *_i32(a,uint32(d))
cZ= *_i32(a,uint32(a6))
if cY!=cZ{goto bB
}
c0=4
c1=y+L
ac=0
bC:c2=c1+c0+ac
if uint32(cX)<=uint32(c2){goto bD
}
c3=ac+4
c4= *_i32(a,uint32(ac+(d+c0)))
c5= *_i32(a,uint32(c2))
if c4==c5{ac=c3
goto bC
}
bB=int32(uint32(base.I32_ctz(c4^c5))>>3)+c3
y:bC=bB+L
goto bc
bB:bB=int32(uint32(base.I32_ctz(cY^cZ))>>3)
goto y
k:if uint32(ae)<uint32(b){goto bE
}
c8=ae
bF:bB=c8-a6
goto y
z:if uint32(b-1)<=uint32(ad){bA=aG
ae=ad
goto k
}
fi=int32(*_u16(a,uint32(aG)))
fj=int32(*_u16(a,uint32(ad)))
if fi!=fj{bA=aG
ae=ad
goto k
}
c7=2
bA=aG+c7
ae=ad+c7
goto k
bA:aG=d
ad=a6
goto z
bD:c6=4
aG=d+ac+c6
ad=c1+ac+c6
goto z
bE:fk=int32(*_u8(a,uint32(bA)))
fl=int32(*_u8(a,uint32(ae)))
c8=ae+base.B2i32(fk==fl)
goto bF
x:if uint32(S)<=uint32(K){B=g
C=h
n=j
goto c
}
dd=2
aI=bv+dd
af=I+dd
if g==0{goto bG
}
bD= *_i32(a,uint32(l0)+16)
if uint32(t)<uint32(aI-bD){goto bH
}
de=bD
bI:fp= *_i32(a,uint32(l0)+24)
if fp!=0{goto bJ
}
df=de
bK:if uint32(aI-df)<uint32(l){r=g
s=h
A=j
goto b
}
aJ=aI-l
if 4294967292<uint32(aJ-c){r=g
s=h
A=j
goto b
}
fq= *_i32(a,uint32(af))
fr=base.B2i32(uint32(aJ)<uint32(c))
if uint32(aJ)<uint32(c){goto bL
}
dg=q
bM:bE=dg+aJ
fs= *_i32(a,uint32(bE))
if fq!=fs{r=g
s=h
A=j
goto b
}
z=I+6
aK=bE+4
if uint32(aJ)<uint32(c){goto bN
}
bF=b
bO:dh=z+(bF-aK)
if uint32(dh)<uint32(b){goto bP
}
a7=b
bQ:di=a7-3
if uint32(z)<uint32(di){goto bR
}
aL=aK
ah=z
bS:if uint32(a7-1)<=uint32(ah){bG=aL
ai=ah
goto A
}
ft=int32(*_u16(a,uint32(aL)))
fu=int32(*_u16(a,uint32(ah)))
if ft!=fu{bG=aL
ai=ah
goto A
}
dq=2
bG=aL+dq
ai=ah+dq
A:if uint32(ai)<uint32(a7){goto bT
}
dr=ai
bU:N=dr-z
B:if bF==N+aK{goto bV
}
bJ=N
bW:if 4294967291<uint32(bJ){r=g
s=h
A=j
goto b
}
dE=2
dF=bJ+4
if dF<<(uint(dE)%32)<=base.I32_clz(g)+h<<(uint(dE)%32)-30{r=g
s=h
A=j
goto b
}
r=1
s=dF
A=af
b: *_i32(a,uint32(e)+4)=999999999
switch bk{case 0:goto bX
case 1:goto bY
default:}
fD=Fn14916(m,l0,af,b,e+4)
a=m.M
aN=fD
C:if uint32(aN)<4{B=r
C=s
n=A
goto c
}
dG= *_i32(a,uint32(e)+4)
dH=2
if base.I32_clz(dG)+aN<<(uint(dH)%32)-31<=base.I32_clz(r)+s<<(uint(dH)%32)-24{B=r
C=s
n=A
goto c
}
bK=dG
bL=aN
dI=aI
aO=af
goto bf
be:fn=Fn14915(m,l0,K,b,e+8)
a=m.M
aH=fn
goto w
bd:fm=Fn14914(m,l0,K,b,e+8)
a=m.M
aH=fm
goto w
bG:r=0
s=h
A=j
goto b
bH:de=aI-t
goto bI
bJ:df=bD
goto bK
bL:dg=F
goto bM
bN:bF=a0
goto bO
bZ:N=int32(uint32(base.I32_ctz(dj^dk))>>3)
goto B
bP:a7=dh
goto bQ
bR:dj= *_i32(a,uint32(aK))
dk= *_i32(a,uint32(z))
if dj!=dk{goto bZ
}
ag=0
b0:dl=ag+(I+10)
if uint32(di)<=uint32(dl){goto b1
}
dm=ag+4
dn= *_i32(a,uint32(ag+(bE+8)))
do= *_i32(a,uint32(dl))
if dn==do{ag=dm
goto b0
}
N=int32(uint32(base.I32_ctz(do^dn))>>3)+dm
goto B
b1:dp=4
aL=aK+ag+dp
ah=z+ag+dp
goto bS
bT:fv=int32(*_u8(a,uint32(bG)))
fw=int32(*_u8(a,uint32(ai)))
dr=ai+base.B2i32(fv==fw)
goto bU
bV:a8=z+N
ds=b-3
if uint32(ds)<=uint32(a8){goto b2
}
dt= *_i32(a,uint32(d))
du= *_i32(a,uint32(a8))
if dt!=du{goto b3
}
dv=4
dw=z+N
aj=0
b4:dx=dw+dv+aj
if uint32(ds)<=uint32(dx){goto b5
}
dy=aj+4
dz= *_i32(a,uint32(aj+(d+dv)))
dA= *_i32(a,uint32(dx))
if dz==dA{aj=dy
goto b4
}
bI=int32(uint32(base.I32_ctz(dz^dA))>>3)+dy
D:bJ=bI+N
goto bW
b3:bI=int32(uint32(base.I32_ctz(dt^du))>>3)
goto D
l:if uint32(al)<uint32(b){goto b6
}
dD=al
b7:bI=dD-a8
goto D
E:if uint32(b-1)<=uint32(ak){bH=aM
al=ak
goto l
}
fx=int32(*_u16(a,uint32(aM)))
fy=int32(*_u16(a,uint32(ak)))
if fx!=fy{bH=aM
al=ak
goto l
}
dC=2
bH=aM+dC
al=ak+dC
goto l
b2:aM=d
ak=a8
goto E
b5:dB=4
aM=d+aj+dB
ak=dw+aj+dB
goto E
b6:fz=int32(*_u8(a,uint32(bH)))
fA=int32(*_u8(a,uint32(al)))
dD=al+base.B2i32(fz==fA)
goto b7
bY:fC=Fn14915(m,l0,af,b,e+4)
a=m.M
aN=fC
goto C
bX:fB=Fn14914(m,l0,af,b,e+4)
a=m.M
aN=fB
goto C
bg:bP=l
bQ=C
D=n
bR=bl
goto bp
bh:bM=F
goto bi
bj:bN=F+eR
goto bk
bm:bb=bO
bc=aP+1
goto i
bn:if uint32(bN)<uint32(ba){aP=dL
bO=dM
ba=ba-1
goto bl
}
goto bo
F:fS= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fS+O
fT= *_i32(a,uint32(l1)+4)
Q=fT
goto g
bq:gb= *_i64(a,uint32(f))
gc= *_i64(a,uint32(f)+8)
*_i64(a,uint32(P)+8)=gc
*_i64(a,uint32(P))=gb
if uint32(O)<17{goto F
}
gd= *_i64(a,uint32(f)+16)
bd= *_i32(a,uint32(l1)+12)
ge= *_i64(a,uint32(f)+24)
*_i64(a,uint32(bd)+24)=ge
*_i64(a,uint32(bd)+16)=gd
if uint32(O)<33{goto F
}
aQ=f+48
am=bd+32
b8:dN=16
dO=aQ-dN
gf= *_i64(a,uint32(dO))
gg= *_i64(a,uint32(dO)+8)
*_i64(a,uint32(am)+8)=gg
*_i64(a,uint32(am))=gf
gh= *_i64(a,uint32(aQ))
gi= *_i64(a,uint32(aQ)+8)
*_i64(a,uint32(am+24))=gi
*_i64(a,uint32(am+dN))=gh
dP=32
dQ=am+dP
if uint32(dQ)<uint32(bd+O){aQ=aQ+dP
am=dQ
goto b8
}
goto j
br:gj= *_i64(a,uint32(f))
gk= *_i64(a,uint32(f)+8)
*_i64(a,uint32(P)+8)=gk
*_i64(a,uint32(P))=gj
dR=ax-f
dS=P+dR
if 17<=uint32(dR){goto b9
}
ca:ao=ax
bS=dS
goto bs
b9:aR=f+32
an=P+16
cb:dT=16
dU=aR-dT
gl= *_i64(a,uint32(dU))
gm= *_i64(a,uint32(dU)+8)
*_i64(a,uint32(an)+8)=gm
*_i64(a,uint32(an))=gl
gn= *_i64(a,uint32(aR))
gp= *_i64(a,uint32(aR)+8)
*_i64(a,uint32(an+24))=gp
*_i64(a,uint32(an+dT))=gn
dV=32
dW=an+dV
if uint32(dW)<uint32(dS){aR=aR+dV
an=dW
goto cb
}
goto ca
bt:d2=bS
d3=ao
goto bv
ar: *_i32(a,uint32(l1)+36)=2
fU= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(Q-fU)>>3
goto as
at: *_i32(a,uint32(l0)+220)=0
goto au
av:aW=be
aX=be
aY=bP
aZ=bR
goto e
cc:aW=k
aX=k
aY=bf
aZ=ap
goto e
h:goto cc
ax:eh=bg-t
goto ay
az:ei=b1
goto aA
aB:ej=F
goto aC
aD:b3=a0
goto aE
cd:R=int32(uint32(base.I32_ctz(en^eo))>>3)
goto t
aF:bh=el
goto aG
aH:en= *_i32(a,uint32(aT))
eo= *_i32(a,uint32(E))
if en!=eo{goto cd
}
eP=8
aq=0
ce:ep=aq+(k+eP)
if uint32(em)<=uint32(ep){goto cf
}
eq=aq+4
er= *_i32(a,uint32(aq+(b2+eP)))
es= *_i32(a,uint32(ep))
if er==es{aq=eq
goto ce
}
R=int32(uint32(base.I32_ctz(es^er))>>3)+eq
goto t
cf:et=4
aU=aT+aq+et
ar=E+aq+et
goto aI
aJ:f2=int32(*_u8(a,uint32(b4)))
f3=int32(*_u8(a,uint32(as)))
ev=as+base.B2i32(f2==f3)
goto aK
aL:bi=E+R
ew=b-3
if uint32(ew)<=uint32(bi){goto cg
}
ex= *_i32(a,uint32(d))
ey= *_i32(a,uint32(bi))
if ex!=ey{goto ch
}
ez=4
eA=E+R
at=0
ci:eB=eA+ez+at
if uint32(ew)<=uint32(eB){goto cj
}
eC=at+4
eD= *_i32(a,uint32(at+(d+ez)))
eE= *_i32(a,uint32(eB))
if eD==eE{at=eC
goto ci
}
b6=int32(uint32(base.I32_ctz(eD^eE))>>3)+eC
G:b7=b6+R
goto aM
ch:b6=int32(uint32(base.I32_ctz(ex^ey))>>3)
goto G
m:if uint32(av)<uint32(b){goto ck
}
eH=av
cl:b6=eH-bi
goto G
H:if uint32(b-1)<=uint32(au){b5=aV
av=au
goto m
}
f4=int32(*_u16(a,uint32(aV)))
f5=int32(*_u16(a,uint32(au)))
if f4!=f5{b5=aV
av=au
goto m
}
eG=2
b5=aV+eG
av=au+eG
goto m
cg:aV=d
au=bi
goto H
cj:eF=4
aV=d+at+eF
au=eA+at+eF
goto H
ck:f6=int32(*_u8(a,uint32(b5)))
f7=int32(*_u8(a,uint32(av)))
eH=av+base.B2i32(f6==f7)
goto cl
aN:gq= *_i64(a,uint32(k))
eI= *_i32(a,uint32(l1)+12)
gr= *_i64(a,uint32(k)+8)
*_i64(a,uint32(eI)+8)=gr
*_i64(a,uint32(eI))=gq
f8= *_i32(a,uint32(l1)+4)
aw=f8
goto aO
aP: *_i32(a,uint32(l1)+36)=2
ga= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aw-ga)>>3
goto aQ
}
func Fn14931(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var iN,h,dS,dT,b,s,d,f,dU,H,iO,bi,ac,aP,iP,v int32
var dV,dW,dX,bU,i,c,o,bV,dY,dZ,bW,d0,bj,bX,d1,iQ int32
var d2,aQ,iR,iS,d3,bY,iT,w,aR,bZ,d4,bk,d5,d6,d7,ad int32
var d8,d9,ea,eb,ec,aS,ae,iU,iV,ed,b0,af,iW,iX,ee,I int32
var bl,ef,eg,eh,ei,ej,ag,ek,el,em,en,eo,aT,ah,iY,iZ int32
var ep,b1,ai,i0,i1,eq,b2,er,x,bm,J,b3,b4,b5,i2,es int32
var b6,b7,b8,i3,b9,i4,et,i5,eu,ev,ew,aj,ex,i6,ey,ca int32
var ez,i7,eA,eB,bn,i8,eC,i9,eD,eE,eF,ja,eG,bo,K,cb int32
var cc,cd,jb,eH,ce,cf,cg,jc,eI,jd,eJ,eK,eL,ak,eM,ch int32
var eN,je,eO,eP,bp,eQ,jf,eR,eS,eT,jg,eU,bq,L,ci,cj int32
var ck,jh,eV,cl,cm,cn,ji,eW,jj,eX,eY,eZ,al,e0,co,e1 int32
var jk,e2,e3,br,e4,jl,e5,e6,e7,jm,e8,N,jn,bs,cp,jo int32
var cq,O,y,z,cr,P,e9,aU,e,cs,fa,jp,fb,aV,jq,jr int32
var fc,ct,js,A,aW,cu,fd,bt,fe,ff,fg,am,fh,fi,fj,fk int32
var fl,aX,an,jt,ju,fm,cv,ao,jv,jw,fn,Q,bu,fo,fp,fq int32
var fr,fs,ap,ft,fu,fv,fw,fx,aY,aq,jx,jy,fy,cw,ar,jz int32
var jA,fz,cx,cy,fA,fB,j,k,l,bv,R,cz,cA,cB,jB,fC int32
var cC,cD,cE,jC,cF,jD,fD,jE,fE,fF,fG,as,fH,jF,fI,cG int32
var fJ,jG,fK,fL,bw,jH,fM,jI,fN,fO,fP,jJ,fQ,bx,S,cH int32
var cI,cJ,jK,fR,cK,cL,cM,jL,fS,jM,fT,fU,fV,at,fW,cN int32
var fX,jN,fY,fZ,by,f0,jO,f1,f2,f3,jP,f4,bz,T,cO,cP int32
var cQ,jQ,f5,cR,cS,cT,jR,f6,jS,f7,f8,f9,au,ga,cU,gb int32
var jT,gc,gd,bA,ge,jU,gf,gg,gh,jV,gi,aZ,gj,gk,gl,a0 int32
var g,cV,gm,jW,gn,a1,jX,jY,gp,cW,jZ,B,a2,cX,gq,bB int32
var gr,gs,gt,av,gu,gv,gw,gx,gy,a3,aw,j0,j1,gz,cY,ax int32
var j2,j3,gA,U,bC,gB,gC,gD,gE,gF,ay,gG,gH,gI,gJ,gK int32
var a4,az,j4,j5,gL,cZ,aA,j6,j7,gM,c0,c1,gN,gO,t,u int32
var C,bD,V,c2,c3,c4,j8,gP,c5,c6,c7,j9,c8,ka,gQ,kb int32
var gR,gS,gT,aB,gU,kc,gV,c9,gW,kd,gX,gY,bE,ke,gZ,kf int32
var g0,g1,g2,kg,g3,bF,W,da,db,dc,kh,g4,dd,de,df,ki int32
var g5,kj,g6,g7,g8,aC,g9,dg,ha,kk,hb,hc,bG,hd,kl,he int32
var hf,hg,km,hh,bH,X,dh,di,dj,kn,hi,dk,dl,dm,ko,hj int32
var kp,hk,hl,hm,aD,hn,dn,ho,kq,hp,hq,bI,hr,kr,hs,ht int32
var hu,ks,hv,a5,hw,hx,do,dp,hy,a6,D,E,p,hz,bJ,kt int32
var dq,dr,a7,ds,bK,ku,kv,hA,hB,hC,bL,bM,dt,du,F,dv int32
var Y,Z,bN,a8,aE,hD,hE,hF,hG,hH,hI,a9,aF,hJ,hK,hL int32
var hM,aG,dw,hN,dx,dy,hO,kw,dz,hP,hQ,hR,hS,hT,q,r int32
var kx,hU,ky,hV,kz,hW,kA,hX,kB,hY,kC,hZ,kD,h0,kE,h1 int32
var h2,kF,dA,kG,kH,kI,h3,aa,h4,kJ,h5,bO,kK,n,dB,h6 int32
var dC,bP,dD,aH,dE,bQ,dF,h7,kL,h8,ba,kM,kN,h9,dG,kO int32
var ia,G,bb,dH,ib,bR,ic,id,ie,aI,ig,ih,ii,ij,ik,bc int32
var aJ,kP,kQ,il,dI,aK,kR,kS,im,ab,bS,in,io,ip,iq,ir int32
var aL,is,it,iu,iv,iw,bd,aM,kT,kU,ix,dJ,aN,kV,kW,iy int32
var dK,dL,iz,kX,aO,iA,kY,iB,kZ,iC,bT,be,bf,bg,bh,iD int32
var iE,iF,iG int32
var dM,k0,k1,iH,k2,dN,k3,k4,iI,k5,dO,k6,k7,iJ,k8,dP int64
var k9,la,iK,lb,dQ,lc,ld,iL,le,dR,lf,lg,iM,lh,li,lj int64
var lk,ll,lm,ln,lo,lp,lq,lr,ls,lt,lu,lv,lw,lx int64
_,_,_,_,_,_=iS,jn,jr,jY,kt,kN
iN=m.G0
h=iN-16
m.G0=h
dS= *_i32(a,uint32(l2)+4)
dT= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
b=l3+l4
s= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+12)
f=s+d
dU=base.B2i32(l3==f)
if dU<l4-8{goto R
}
iD=l3
iE=dT
iF=dS
S: *_i32(a,uint32(l2)+4)=iF
*_i32(a,uint32(l2))=iE
m.G0=h+16
return b-iD
R:H= *_i32(a,uint32(l0)+8)
iO= *_i32(a,uint32(l0)+16)
bi=d+H
ac=b-8
aP=b-32
iP= *_i32(a,uint32(l0)+184)
v=int32(1)<<(uint(iP)%32)
dV=4
dW= *_i32(a,uint32(l0)+200)
if uint32(dW)<=uint32(dV){goto T
}
dX=dW
U:bU=dX-4
i=l3
c=l3+dU
o=dT
bV=dS
V:dY=1
dZ=c+dY
bW=0
d0=c-s
bj=d0+dY
bX= *_i32(a,uint32(l0)+16)
if uint32(v)<uint32(bj-bX){goto W
}
d1=bX
X:iQ= *_i32(a,uint32(l0)+24)
if iQ!=0{goto Y
}
d2=d1
Z:if uint32(bj-d2)<uint32(o){x=bW
goto d
}
aQ=bj-o
if 4294967292<uint32(aQ-d){x=bW
goto d
}
iR= *_i32(a,uint32(dZ))
iS=base.B2i32(uint32(aQ)<uint32(d))
if uint32(aQ)<uint32(d){goto aa
}
d3=s
ab:bY=d3+aQ
iT= *_i32(a,uint32(bY))
if iR!=iT{x=bW
goto d
}
w=c+5
aR=bY+4
if uint32(aQ)<uint32(d){goto ac
}
bZ=b
ad:d4=w+(bZ-aR)
if uint32(d4)<uint32(b){goto ae
}
bk=b
af:d5=bk-3
if uint32(w)<uint32(d5){goto ag
}
aS=aR
ae=w
ah:if uint32(bk-1)<=uint32(ae){b0=aS
af=ae
goto n
}
iU=int32(*_u16(a,uint32(aS)))
iV=int32(*_u16(a,uint32(ae)))
if iU!=iV{b0=aS
af=ae
goto n
}
ed=2
b0=aS+ed
af=ae+ed
n:if uint32(af)<uint32(bk){goto ai
}
ee=af
aj:I=ee-w
o:if bZ==I+aR{goto ak
}
er=I
al:x=er+4
d: *_i32(a,uint32(h)+12)=999999999
switch bU{case 0:goto am
case 1:goto an
default:}
bq= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(l0)+28)
ci=bq+L
if uint32(ci)<=uint32(c){goto ao
}
e8=0
ap:N=e8
p:jn=base.B2i32(uint32(x)<uint32(N))
if uint32(x)<uint32(N){goto aq
}
bs=x
ar:if 4<=uint32(bs){goto as
}
h3=c-i
*_i32(a,uint32(l0)+220)=base.B2i32(2303<uint32(h3))
be=i
bf=c+int32(uint32(h3)>>8)+1
bg=o
bh=bV
e:if uint32(bf)<uint32(ac){i=be
c=bf
o=bg
bV=bh
goto V
}
iD=be
iE=bg
iF=bh
goto S
T:dX=dV
goto U
W:d1=bj-v
goto X
Y:d2=bX
goto Z
aa:d3=H
goto ab
ac:bZ=bi
goto ad
at:I=int32(uint32(base.I32_ctz(d6^d7))>>3)
goto o
ae:bk=d4
goto af
ag:d6= *_i32(a,uint32(aR))
d7= *_i32(a,uint32(w))
if d6!=d7{goto at
}
ad=0
au:d8=ad+(c+9)
if uint32(d5)<=uint32(d8){goto av
}
d9=ad+4
ea= *_i32(a,uint32(ad+(bY+8)))
eb= *_i32(a,uint32(d8))
if ea==eb{ad=d9
goto au
}
I=int32(uint32(base.I32_ctz(eb^ea))>>3)+d9
goto o
av:ec=4
aS=aR+ad+ec
ae=w+ad+ec
goto ah
ai:iW=int32(*_u8(a,uint32(b0)))
iX=int32(*_u8(a,uint32(af)))
ee=af+base.B2i32(iW==iX)
goto aj
ak:bl=w+I
ef=b-3
if uint32(ef)<=uint32(bl){goto aw
}
eg= *_i32(a,uint32(f))
eh= *_i32(a,uint32(bl))
if eg!=eh{goto ax
}
ei=4
ej=w+I
ag=0
ay:ek=ej+ei+ag
if uint32(ef)<=uint32(ek){goto az
}
el=ag+4
em= *_i32(a,uint32(ag+(f+ei)))
en= *_i32(a,uint32(ek))
if em==en{ag=el
goto ay
}
b2=int32(uint32(base.I32_ctz(em^en))>>3)+el
q:er=b2+I
goto al
ax:b2=int32(uint32(base.I32_ctz(eg^eh))>>3)
goto q
f:if uint32(ai)<uint32(b){goto aA
}
eq=ai
aB:b2=eq-bl
goto q
r:if uint32(b-1)<=uint32(ah){b1=aT
ai=ah
goto f
}
iY=int32(*_u16(a,uint32(aT)))
iZ=int32(*_u16(a,uint32(ah)))
if iY!=iZ{b1=aT
ai=ah
goto f
}
ep=2
b1=aT+ep
ai=ah+ep
goto f
aw:aT=f
ah=bl
goto r
az:eo=4
aT=f+ag+eo
ah=ej+ag+eo
goto r
aA:i0=int32(*_u8(a,uint32(b1)))
i1=int32(*_u8(a,uint32(ai)))
eq=ai+base.B2i32(i0==i1)
goto aB
g: *_i32(a,uint32(aa))=D
*_u16(a,uint32(aa)+4)=uint16(Y)
h4=du-3
if 65536<=uint32(h4){goto aC
}
aD: *_u16(a,uint32(aa)+6)=uint16(h4)
h5=aa+8
*_i32(a,uint32(l1)+4)=h5
bO=du+F
kK= *_i32(a,uint32(l0)+220)
if kK!=0{goto aE
}
aF:if uint32(ac)<uint32(bO){goto aG
}
dB=bO
dC=h5
dD=dt
dE=dv
n=dB
h6=dC
bP=dD
aH=dE
aH:bQ=n-s
dF= *_i32(a,uint32(l0)+16)
if uint32(v)<uint32(bQ-dF){goto aI
}
h7=dF
aJ:kL= *_i32(a,uint32(l0)+24)
if kL!=0{goto aK
}
h8=h7
aL:if uint32(bQ-h8)<uint32(aH){goto h
}
ba=bQ-aH
if 4294967292<uint32(ba-d){goto h
}
kM= *_i32(a,uint32(n))
kN=base.B2i32(uint32(ba)<uint32(d))
if uint32(ba)<uint32(d){goto aM
}
h9=s
aN:dG=h9+ba
kO= *_i32(a,uint32(dG))
if kM!=kO{goto h
}
ia=4
G=n+ia
bb=dG+ia
if uint32(ba)<uint32(d){goto aO
}
dH=b
aP:ib=G+(dH-bb)
if uint32(ib)<uint32(b){goto aQ
}
bR=b
aR:ic=bR-3
if uint32(G)<uint32(ic){goto aS
}
bc=bb
aJ=G
aT:if uint32(bR-1)<=uint32(aJ){dI=bc
aK=aJ
goto s
}
kP=int32(*_u16(a,uint32(bc)))
kQ=int32(*_u16(a,uint32(aJ)))
if kP!=kQ{dI=bc
aK=aJ
goto s
}
il=2
dI=bc+il
aK=aJ+il
s:if uint32(aK)<uint32(bR){goto aU
}
im=aK
aV:ab=im-G
t:if dH==ab+bb{goto aW
}
dL=ab
aX:if uint32(n)<=uint32(aP){goto aY
}
aO=h6
aZ:iA=1
*_i32(a,uint32(aO))=iA
kY=0
*_u16(a,uint32(aO)+4)=uint16(kY)
iB=dL+iA
if 65536<=uint32(iB){goto a0
}
a1: *_u16(a,uint32(aO)+6)=uint16(iB)
iC=aO+8
*_i32(a,uint32(l1)+4)=iC
bT=n+dL+4
if uint32(bT)<=uint32(ac){dB=bT
dC=iC
dD=aH
dE=bP
n=dB
h6=dC
bP=dD
aH=dE
goto aH
}
be=bT
bf=bT
bg=aH
bh=bP
goto e
an:bo= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(l0)+28)
cb=bo+K
if uint32(cb)<=uint32(c){goto a2
}
eU=0
a3:N=eU
goto p
am:bm= *_i32(a,uint32(l0)+4)
J= *_i32(a,uint32(l0)+28)
b3=bm+J
if uint32(b3)<=uint32(c){goto a4
}
eG=0
a5:N=eG
goto p
a4:b4=c-bm
if uint32(b4)<=uint32(J){goto u
}
b5= -1
i2= *_i32(a,uint32(l0)+188)
es=1
b6=int32(int64(b5<<(uint(i2-es)%32))^int64(b5))
b7= *_i32(a,uint32(l0)+100)
b8= *_i32(a,uint32(l0)+92)
i3= *_i32(a,uint32(l0)+192)
b9=32-i3
if(c-b3)&es!=0{goto a6
}
ew=J
a7:if J^b5+c==bm{goto u
}
aj=ew
a8:ex=aj+bm
i6= *_i32(a,uint32(ex))
ey= -1640531535
ca=2
ez=b8+int32(uint32(i6*ey)>>(uint(b9)%32))<<(uint(ca)%32)
i7= *_i32(a,uint32(ez))
*_i32(a,uint32(ez))=aj
eA=3
eB=b7+aj&b6<<(uint(eA)%32)
bn=1
*_i32(a,uint32(eB)+4)=bn
*_i32(a,uint32(eB))=i7
i8= *_i32(a,uint32(ex+bn))
eC=b8+int32(uint32(i8*ey)>>(uint(b9)%32))<<(uint(ca)%32)
i9= *_i32(a,uint32(eC))
eD=aj+bn
*_i32(a,uint32(eC))=eD
eE=b7+b6&eD<<(uint(eA)%32)
*_i32(a,uint32(eE)+4)=bn
*_i32(a,uint32(eE))=i9
eF=aj+ca
if uint32(eF)<uint32(b4){aj=eF
goto a8
}
u: *_i32(a,uint32(l0)+28)=b4
ja=Fn14935(m,l0,c,b,h+12,4,1)
a=m.M
eG=ja
goto a5
a6:i4= *_i32(a,uint32(b3))
et=b8+int32(uint32(i4*-1640531535)>>(uint(b9)%32))<<2
i5= *_i32(a,uint32(et))
*_i32(a,uint32(et))=J
eu=b7+J&b6<<3
ev=1
*_i32(a,uint32(eu)+4)=ev
*_i32(a,uint32(eu))=i5
ew=J+ev
goto a7
a2:cc=c-bo
if uint32(cc)<=uint32(K){goto v
}
cd= -1
jb= *_i32(a,uint32(l0)+188)
eH=1
ce=int32(int64(cd<<(uint(jb-eH)%32))^int64(cd))
cf= *_i32(a,uint32(l0)+100)
cg= *_i32(a,uint32(l0)+92)
jc= *_i32(a,uint32(l0)+192)
dM=base.I64_extend_i32_u(64-jc)
if(c-cb)&eH!=0{goto a9
}
eL=K
ba:if K^cd+c==bo{goto v
}
ak=eL
bb:eM=ak+bo
k1= *_i64(a,uint32(eM))
iH= -3523014627271114752
ch=2
eN=cg+base.I32_wrap_i64(int64(uint64(k1*iH)>>(uint(dM)%64)))<<(uint(ch)%32)
je= *_i32(a,uint32(eN))
*_i32(a,uint32(eN))=ak
eO=3
eP=cf+ak&ce<<(uint(eO)%32)
bp=1
*_i32(a,uint32(eP)+4)=bp
*_i32(a,uint32(eP))=je
k2= *_i64(a,uint32(eM+bp))
eQ=cg+base.I32_wrap_i64(int64(uint64(k2*iH)>>(uint(dM)%64)))<<(uint(ch)%32)
jf= *_i32(a,uint32(eQ))
eR=ak+bp
*_i32(a,uint32(eQ))=eR
eS=cf+ce&eR<<(uint(eO)%32)
*_i32(a,uint32(eS))=jf
*_i32(a,uint32(eS)+4)=bp
eT=ak+ch
if uint32(eT)<uint32(cc){ak=eT
goto bb
}
v: *_i32(a,uint32(l0)+28)=cc
jg=Fn14935(m,l0,c,b,h+12,5,1)
a=m.M
eU=jg
goto a3
a9:k0= *_i64(a,uint32(cb))
eI=cg+base.I32_wrap_i64(int64(uint64(k0*-3523014627271114752)>>(uint(dM)%64)))<<2
jd= *_i32(a,uint32(eI))
*_i32(a,uint32(eI))=K
eJ=cf+K&ce<<3
eK=1
*_i32(a,uint32(eJ)+4)=eK
*_i32(a,uint32(eJ))=jd
eL=K+eK
goto ba
ao:cj=c-bq
if uint32(cj)<=uint32(L){goto w
}
ck= -1
jh= *_i32(a,uint32(l0)+188)
eV=1
cl=int32(int64(ck<<(uint(jh-eV)%32))^int64(ck))
cm= *_i32(a,uint32(l0)+100)
cn= *_i32(a,uint32(l0)+92)
ji= *_i32(a,uint32(l0)+192)
dN=base.I64_extend_i32_u(64-ji)
if(c-ci)&eV!=0{goto bc
}
eZ=L
bd:if L^ck+c==bq{goto w
}
al=eZ
be:e0=al+bq
k4= *_i64(a,uint32(e0))
iI= -3523014627193847808
co=2
e1=cn+base.I32_wrap_i64(int64(uint64(k4*iI)>>(uint(dN)%64)))<<(uint(co)%32)
jk= *_i32(a,uint32(e1))
*_i32(a,uint32(e1))=al
e2=3
e3=cm+al&cl<<(uint(e2)%32)
br=1
*_i32(a,uint32(e3)+4)=br
*_i32(a,uint32(e3))=jk
k5= *_i64(a,uint32(e0+br))
e4=cn+base.I32_wrap_i64(int64(uint64(k5*iI)>>(uint(dN)%64)))<<(uint(co)%32)
jl= *_i32(a,uint32(e4))
e5=al+br
*_i32(a,uint32(e4))=e5
e6=cm+cl&e5<<(uint(e2)%32)
*_i32(a,uint32(e6))=jl
*_i32(a,uint32(e6)+4)=br
e7=al+co
if uint32(e7)<uint32(cj){al=e7
goto be
}
w: *_i32(a,uint32(l0)+28)=cj
jm=Fn14935(m,l0,c,b,h+12,6,1)
a=m.M
e8=jm
goto ap
bc:k3= *_i64(a,uint32(ci))
eW=cn+base.I32_wrap_i64(int64(uint64(k3*-3523014627193847808)>>(uint(dN)%64)))<<2
jj= *_i32(a,uint32(eW))
*_i32(a,uint32(eW))=L
eX=cm+L&cl<<3
eY=1
*_i32(a,uint32(eX)+4)=eY
*_i32(a,uint32(eX))=jj
eZ=L+eY
goto bd
aq:bs=N
goto ar
as:if uint32(x)<uint32(N){goto bf
}
cp=dZ
bg:jo= *_i32(a,uint32(h)+12)
if uint32(x)<uint32(N){goto bh
}
cq=1
bi:if uint32(ac)<=uint32(c){D=cq
E=bs
p=cp
goto c
}
O=c
y=cq
z=bs
cr=d0
P=cp
bj:e9=1
aU=cr+e9
e=O+e9
if y==0{goto bk
}
cs= *_i32(a,uint32(l0)+16)
if uint32(v)<uint32(aU-cs){goto bl
}
fa=cs
bm:jp= *_i32(a,uint32(l0)+24)
if jp!=0{goto bn
}
fb=fa
bo:if uint32(aU-fb)<uint32(o){j=y
k=z
l=P
goto a
}
aV=aU-o
if 4294967292<uint32(aV-d){j=y
k=z
l=P
goto a
}
jq= *_i32(a,uint32(e))
jr=base.B2i32(uint32(aV)<uint32(d))
if uint32(aV)<uint32(d){goto bp
}
fc=s
bq:ct=fc+aV
js= *_i32(a,uint32(ct))
if jq!=js{j=y
k=z
l=P
goto a
}
A=O+5
aW=ct+4
if uint32(aV)<uint32(d){goto br
}
cu=b
bs:fd=A+(cu-aW)
if uint32(fd)<uint32(b){goto bt
}
bt=b
bu:fe=bt-3
if uint32(A)<uint32(fe){goto bv
}
aX=aW
an=A
bw:if uint32(bt-1)<=uint32(an){cv=aX
ao=an
goto x
}
jt=int32(*_u16(a,uint32(aX)))
ju=int32(*_u16(a,uint32(an)))
if jt!=ju{cv=aX
ao=an
goto x
}
fm=2
cv=aX+fm
ao=an+fm
x:if uint32(ao)<uint32(bt){goto bx
}
fn=ao
by:Q=fn-A
y:if cu==Q+aW{goto bz
}
cy=Q
bA:if 4294967291<uint32(cy){j=y
k=z
l=P
goto a
}
fA=3
fB=cy+4
if fB*fA<=base.I32_clz(y)+z*fA-30{j=y
k=z
l=P
goto a
}
j=1
k=fB
l=e
a: *_i32(a,uint32(h)+8)=999999999
switch bU{case 0:goto bB
case 1:goto bC
default:}
bz= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(l0)+28)
cO=bz+T
if uint32(cO)<=uint32(e){goto bD
}
gi=0
bE:aZ=gi
z:if uint32(aZ)<4{goto A
}
gj= *_i32(a,uint32(h)+8)
gk=2
if base.I32_clz(gj)+aZ<<(uint(gk)%32)-31<=base.I32_clz(j)+k<<(uint(gk)%32)-27{goto A
}
do=gj
dp=aZ
hy=aU
a6=e
bF:if uint32(a6)<uint32(ac){O=a6
y=do
z=dp
cr=hy
P=a6
goto bj
}
D=do
E=dp
p=a6
c:if uint32(D)<4{goto bG
}
if uint32(p)<=uint32(i){bL=E
bM=p
goto i
}
hz=p-(D+s)
bJ=hz+3
kt=base.B2i32(uint32(bJ)<uint32(d))
if uint32(bJ)<uint32(d){goto bH
}
dq=s
bI:if uint32(bJ)<uint32(d){goto bJ
}
dr=f
bK:if uint32(dq+bJ)<=uint32(dr){bL=E
bM=p
goto i
}
a7=p-1
ds=E
bK=hz+dq+2
bL:ku=int32(*_u8(a,uint32(a7)))
kv=int32(*_u8(a,uint32(bK)))
if ku!=kv{goto bM
}
hA=1
hB=a7-hA
hC=ds+hA
if uint32(i)<uint32(a7){goto bN
}
bO:bL=hC
bM=hB+1
i:dt=D-3
du=bL
F=bM
dv=o
bP:Y=F-i
Z= *_i32(a,uint32(l1)+12)
if uint32(F)<=uint32(aP){goto bQ
}
if uint32(i)<=uint32(aP){goto bR
}
aG=i
dw=Z
bS:if uint32(F)<=uint32(aG){goto j
}
hN=(F-aG)&7
if hN==0{goto bT
}
dx=dw
dy=aG
hO=hN
bU:kw=int32(*_u8(a,uint32(dy)))
*_u8(a,uint32(dx))=uint8(kw)
dz=1
hP=dx+dz
hQ=dy+dz
hR=hO-dz
if hR!=0{dx=hP
dy=hQ
hO=hR
goto bU
}
hS=hP
hT=hQ
bV:if 4294967288<uint32(aG-F){goto j
}
q=hS
r=hT
bW:kx=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(q))=uint8(kx)
hU=1
ky=int32(*_u8(a,uint32(r+hU)))
*_u8(a,uint32(q+hU))=uint8(ky)
hV=2
kz=int32(*_u8(a,uint32(r+hV)))
*_u8(a,uint32(q+hV))=uint8(kz)
hW=3
kA=int32(*_u8(a,uint32(r+hW)))
*_u8(a,uint32(q+hW))=uint8(kA)
hX=4
kB=int32(*_u8(a,uint32(r+hX)))
*_u8(a,uint32(q+hX))=uint8(kB)
hY=5
kC=int32(*_u8(a,uint32(r+hY)))
*_u8(a,uint32(q+hY))=uint8(kC)
hZ=6
kD=int32(*_u8(a,uint32(r+hZ)))
*_u8(a,uint32(q+hZ))=uint8(kD)
h0=7
kE=int32(*_u8(a,uint32(r+h0)))
*_u8(a,uint32(q+h0))=uint8(kE)
h1=8
h2=r+h1
if h2!=F{q=q+h1
r=h2
goto bW
}
j:kF= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=kF+Y
dA= *_i32(a,uint32(l1)+4)
if uint32(Y)<65536{aa=dA
goto g
}
*_i32(a,uint32(l1)+36)=1
kG= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(dA-kG)>>3
aa=dA
goto g
bf:cp=c
goto bg
bh:cq=jo
goto bi
bk:j=0
k=z
l=P
goto a
bl:fa=aU-v
goto bm
bn:fb=cs
goto bo
bp:fc=H
goto bq
br:cu=bi
goto bs
bX:Q=int32(uint32(base.I32_ctz(ff^fg))>>3)
goto y
bt:bt=fd
goto bu
bv:ff= *_i32(a,uint32(aW))
fg= *_i32(a,uint32(A))
if ff!=fg{goto bX
}
am=0
bY:fh=am+(O+9)
if uint32(fe)<=uint32(fh){goto bZ
}
fi=am+4
fj= *_i32(a,uint32(am+(ct+8)))
fk= *_i32(a,uint32(fh))
if fj==fk{am=fi
goto bY
}
Q=int32(uint32(base.I32_ctz(fk^fj))>>3)+fi
goto y
bZ:fl=4
aX=aW+am+fl
an=A+am+fl
goto bw
bx:jv=int32(*_u8(a,uint32(cv)))
jw=int32(*_u8(a,uint32(ao)))
fn=ao+base.B2i32(jv==jw)
goto by
bz:bu=A+Q
fo=b-3
if uint32(fo)<=uint32(bu){goto b0
}
fp= *_i32(a,uint32(f))
fq= *_i32(a,uint32(bu))
if fp!=fq{goto b1
}
fr=4
fs=A+Q
ap=0
b2:ft=fs+fr+ap
if uint32(fo)<=uint32(ft){goto b3
}
fu=ap+4
fv= *_i32(a,uint32(ap+(f+fr)))
fw= *_i32(a,uint32(ft))
if fv==fw{ap=fu
goto b2
}
cx=int32(uint32(base.I32_ctz(fv^fw))>>3)+fu
B:cy=cx+Q
goto bA
b1:cx=int32(uint32(base.I32_ctz(fp^fq))>>3)
goto B
k:if uint32(ar)<uint32(b){goto b4
}
fz=ar
b5:cx=fz-bu
goto B
C:if uint32(b-1)<=uint32(aq){cw=aY
ar=aq
goto k
}
jx=int32(*_u16(a,uint32(aY)))
jy=int32(*_u16(a,uint32(aq)))
if jx!=jy{cw=aY
ar=aq
goto k
}
fy=2
cw=aY+fy
ar=aq+fy
goto k
b0:aY=f
aq=bu
goto C
b3:fx=4
aY=f+ap+fx
aq=fs+ap+fx
goto C
b4:jz=int32(*_u8(a,uint32(cw)))
jA=int32(*_u8(a,uint32(ar)))
fz=ar+base.B2i32(jz==jA)
goto b5
A:if uint32(ac)<=uint32(e){D=j
E=k
p=l
goto c
}
gl=2
a0=cr+gl
g=O+gl
if j==0{goto b6
}
cV= *_i32(a,uint32(l0)+16)
if uint32(v)<uint32(a0-cV){goto b7
}
gm=cV
b8:jW= *_i32(a,uint32(l0)+24)
if jW!=0{goto b9
}
gn=gm
ca:if uint32(a0-gn)<uint32(o){t=j
u=k
C=l
goto b
}
a1=a0-o
if 4294967292<uint32(a1-d){t=j
u=k
C=l
goto b
}
jX= *_i32(a,uint32(g))
jY=base.B2i32(uint32(a1)<uint32(d))
if uint32(a1)<uint32(d){goto cb
}
gp=s
cc:cW=gp+a1
jZ= *_i32(a,uint32(cW))
if jX!=jZ{t=j
u=k
C=l
goto b
}
B=O+6
a2=cW+4
if uint32(a1)<uint32(d){goto cd
}
cX=b
ce:gq=B+(cX-a2)
if uint32(gq)<uint32(b){goto cf
}
bB=b
cg:gr=bB-3
if uint32(B)<uint32(gr){goto ch
}
a3=a2
aw=B
ci:if uint32(bB-1)<=uint32(aw){cY=a3
ax=aw
goto D
}
j0=int32(*_u16(a,uint32(a3)))
j1=int32(*_u16(a,uint32(aw)))
if j0!=j1{cY=a3
ax=aw
goto D
}
gz=2
cY=a3+gz
ax=aw+gz
D:if uint32(ax)<uint32(bB){goto cj
}
gA=ax
ck:U=gA-B
E:if cX==U+a2{goto cl
}
c1=U
cm:if 4294967291<uint32(c1){t=j
u=k
C=l
goto b
}
gN=2
gO=c1+4
if gO<<(uint(gN)%32)<=base.I32_clz(j)+k<<(uint(gN)%32)-30{t=j
u=k
C=l
goto b
}
t=1
u=gO
C=g
b: *_i32(a,uint32(h)+4)=999999999
switch bU{case 0:goto cn
case 1:goto co
default:}
bH= *_i32(a,uint32(l0)+4)
X= *_i32(a,uint32(l0)+28)
dh=bH+X
if uint32(dh)<=uint32(g){goto cp
}
hv=0
cq:a5=hv
F:if uint32(a5)<4{D=t
E=u
p=C
goto c
}
hw= *_i32(a,uint32(h)+4)
hx=2
if base.I32_clz(hw)+a5<<(uint(hx)%32)-31<=base.I32_clz(t)+u<<(uint(hx)%32)-24{D=t
E=u
p=C
goto c
}
do=hw
dp=a5
hy=a0
a6=g
goto bF
bC:bx= *_i32(a,uint32(l0)+4)
S= *_i32(a,uint32(l0)+28)
cH=bx+S
if uint32(cH)<=uint32(e){goto cr
}
f4=0
cs:aZ=f4
goto z
bB:bv= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(l0)+28)
cz=bv+R
if uint32(cz)<=uint32(e){goto ct
}
fQ=0
cu:aZ=fQ
goto z
ct:cA=e-bv
if uint32(cA)<=uint32(R){goto G
}
cB= -1
jB= *_i32(a,uint32(l0)+188)
fC=1
cC=int32(int64(cB<<(uint(jB-fC)%32))^int64(cB))
cD= *_i32(a,uint32(l0)+100)
cE= *_i32(a,uint32(l0)+92)
jC= *_i32(a,uint32(l0)+192)
cF=32-jC
if(e-cz)&fC!=0{goto cv
}
fG=R
cw:if R^cB+e==bv{goto G
}
as=fG
cx:fH=as+bv
jF= *_i32(a,uint32(fH))
fI= -1640531535
cG=2
fJ=cE+int32(uint32(jF*fI)>>(uint(cF)%32))<<(uint(cG)%32)
jG= *_i32(a,uint32(fJ))
*_i32(a,uint32(fJ))=as
fK=3
fL=cD+as&cC<<(uint(fK)%32)
bw=1
*_i32(a,uint32(fL)+4)=bw
*_i32(a,uint32(fL))=jG
jH= *_i32(a,uint32(fH+bw))
fM=cE+int32(uint32(jH*fI)>>(uint(cF)%32))<<(uint(cG)%32)
jI= *_i32(a,uint32(fM))
fN=as+bw
*_i32(a,uint32(fM))=fN
fO=cD+cC&fN<<(uint(fK)%32)
*_i32(a,uint32(fO)+4)=bw
*_i32(a,uint32(fO))=jI
fP=as+cG
if uint32(fP)<uint32(cA){as=fP
goto cx
}
G: *_i32(a,uint32(l0)+28)=cA
jJ=Fn14935(m,l0,e,b,h+8,4,1)
a=m.M
fQ=jJ
goto cu
cv:jD= *_i32(a,uint32(cz))
fD=cE+int32(uint32(jD*-1640531535)>>(uint(cF)%32))<<2
jE= *_i32(a,uint32(fD))
*_i32(a,uint32(fD))=R
fE=cD+R&cC<<3
fF=1
*_i32(a,uint32(fE)+4)=fF
*_i32(a,uint32(fE))=jE
fG=R+fF
goto cw
cr:cI=e-bx
if uint32(cI)<=uint32(S){goto H
}
cJ= -1
jK= *_i32(a,uint32(l0)+188)
fR=1
cK=int32(int64(cJ<<(uint(jK-fR)%32))^int64(cJ))
cL= *_i32(a,uint32(l0)+100)
cM= *_i32(a,uint32(l0)+92)
jL= *_i32(a,uint32(l0)+192)
dO=base.I64_extend_i32_u(64-jL)
if(e-cH)&fR!=0{goto cy
}
fV=S
cz:if S^cJ+e==bx{goto H
}
at=fV
cA:fW=at+bx
k7= *_i64(a,uint32(fW))
iJ= -3523014627271114752
cN=2
fX=cM+base.I32_wrap_i64(int64(uint64(k7*iJ)>>(uint(dO)%64)))<<(uint(cN)%32)
jN= *_i32(a,uint32(fX))
*_i32(a,uint32(fX))=at
fY=3
fZ=cL+at&cK<<(uint(fY)%32)
by=1
*_i32(a,uint32(fZ)+4)=by
*_i32(a,uint32(fZ))=jN
k8= *_i64(a,uint32(fW+by))
f0=cM+base.I32_wrap_i64(int64(uint64(k8*iJ)>>(uint(dO)%64)))<<(uint(cN)%32)
jO= *_i32(a,uint32(f0))
f1=at+by
*_i32(a,uint32(f0))=f1
f2=cL+cK&f1<<(uint(fY)%32)
*_i32(a,uint32(f2))=jO
*_i32(a,uint32(f2)+4)=by
f3=at+cN
if uint32(f3)<uint32(cI){at=f3
goto cA
}
H: *_i32(a,uint32(l0)+28)=cI
jP=Fn14935(m,l0,e,b,h+8,5,1)
a=m.M
f4=jP
goto cs
cy:k6= *_i64(a,uint32(cH))
fS=cM+base.I32_wrap_i64(int64(uint64(k6*-3523014627271114752)>>(uint(dO)%64)))<<2
jM= *_i32(a,uint32(fS))
*_i32(a,uint32(fS))=S
fT=cL+S&cK<<3
fU=1
*_i32(a,uint32(fT)+4)=fU
*_i32(a,uint32(fT))=jM
fV=S+fU
goto cz
bD:cP=e-bz
if uint32(cP)<=uint32(T){goto I
}
cQ= -1
jQ= *_i32(a,uint32(l0)+188)
f5=1
cR=int32(int64(cQ<<(uint(jQ-f5)%32))^int64(cQ))
cS= *_i32(a,uint32(l0)+100)
cT= *_i32(a,uint32(l0)+92)
jR= *_i32(a,uint32(l0)+192)
dP=base.I64_extend_i32_u(64-jR)
if(e-cO)&f5!=0{goto cB
}
f9=T
cC:if T^cQ+e==bz{goto I
}
au=f9
cD:ga=au+bz
la= *_i64(a,uint32(ga))
iK= -3523014627193847808
cU=2
gb=cT+base.I32_wrap_i64(int64(uint64(la*iK)>>(uint(dP)%64)))<<(uint(cU)%32)
jT= *_i32(a,uint32(gb))
*_i32(a,uint32(gb))=au
gc=3
gd=cS+au&cR<<(uint(gc)%32)
bA=1
*_i32(a,uint32(gd)+4)=bA
*_i32(a,uint32(gd))=jT
lb= *_i64(a,uint32(ga+bA))
ge=cT+base.I32_wrap_i64(int64(uint64(lb*iK)>>(uint(dP)%64)))<<(uint(cU)%32)
jU= *_i32(a,uint32(ge))
gf=au+bA
*_i32(a,uint32(ge))=gf
gg=cS+cR&gf<<(uint(gc)%32)
*_i32(a,uint32(gg))=jU
*_i32(a,uint32(gg)+4)=bA
gh=au+cU
if uint32(gh)<uint32(cP){au=gh
goto cD
}
I: *_i32(a,uint32(l0)+28)=cP
jV=Fn14935(m,l0,e,b,h+8,6,1)
a=m.M
gi=jV
goto bE
cB:k9= *_i64(a,uint32(cO))
f6=cT+base.I32_wrap_i64(int64(uint64(k9*-3523014627193847808)>>(uint(dP)%64)))<<2
jS= *_i32(a,uint32(f6))
*_i32(a,uint32(f6))=T
f7=cS+T&cR<<3
f8=1
*_i32(a,uint32(f7)+4)=f8
*_i32(a,uint32(f7))=jS
f9=T+f8
goto cC
b6:t=0
u=k
C=l
goto b
b7:gm=a0-v
goto b8
b9:gn=cV
goto ca
cb:gp=H
goto cc
cd:cX=bi
goto ce
cE:U=int32(uint32(base.I32_ctz(gs^gt))>>3)
goto E
cf:bB=gq
goto cg
ch:gs= *_i32(a,uint32(a2))
gt= *_i32(a,uint32(B))
if gs!=gt{goto cE
}
av=0
cF:gu=av+(O+10)
if uint32(gr)<=uint32(gu){goto cG
}
gv=av+4
gw= *_i32(a,uint32(av+(cW+8)))
gx= *_i32(a,uint32(gu))
if gw==gx{av=gv
goto cF
}
U=int32(uint32(base.I32_ctz(gx^gw))>>3)+gv
goto E
cG:gy=4
a3=a2+av+gy
aw=B+av+gy
goto ci
cj:j2=int32(*_u8(a,uint32(cY)))
j3=int32(*_u8(a,uint32(ax)))
gA=ax+base.B2i32(j2==j3)
goto ck
cl:bC=B+U
gB=b-3
if uint32(gB)<=uint32(bC){goto cH
}
gC= *_i32(a,uint32(f))
gD= *_i32(a,uint32(bC))
if gC!=gD{goto cI
}
gE=4
gF=B+U
ay=0
cJ:gG=gF+gE+ay
if uint32(gB)<=uint32(gG){goto cK
}
gH=ay+4
gI= *_i32(a,uint32(ay+(f+gE)))
gJ= *_i32(a,uint32(gG))
if gI==gJ{ay=gH
goto cJ
}
c0=int32(uint32(base.I32_ctz(gI^gJ))>>3)+gH
J:c1=c0+U
goto cm
cI:c0=int32(uint32(base.I32_ctz(gC^gD))>>3)
goto J
l:if uint32(aA)<uint32(b){goto cL
}
gM=aA
cM:c0=gM-bC
goto J
K:if uint32(b-1)<=uint32(az){cZ=a4
aA=az
goto l
}
j4=int32(*_u16(a,uint32(a4)))
j5=int32(*_u16(a,uint32(az)))
if j4!=j5{cZ=a4
aA=az
goto l
}
gL=2
cZ=a4+gL
aA=az+gL
goto l
cH:a4=f
az=bC
goto K
cK:gK=4
a4=f+ay+gK
az=gF+ay+gK
goto K
cL:j6=int32(*_u8(a,uint32(cZ)))
j7=int32(*_u8(a,uint32(aA)))
gM=aA+base.B2i32(j6==j7)
goto cM
co:bF= *_i32(a,uint32(l0)+4)
W= *_i32(a,uint32(l0)+28)
da=bF+W
if uint32(da)<=uint32(g){goto cN
}
hh=0
cO:a5=hh
goto F
cn:bD= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(l0)+28)
c2=bD+V
if uint32(c2)<=uint32(g){goto cP
}
g3=0
cQ:a5=g3
goto F
cP:c3=g-bD
if uint32(c3)<=uint32(V){goto L
}
c4= -1
j8= *_i32(a,uint32(l0)+188)
gP=1
c5=int32(int64(c4<<(uint(j8-gP)%32))^int64(c4))
c6= *_i32(a,uint32(l0)+100)
c7= *_i32(a,uint32(l0)+92)
j9= *_i32(a,uint32(l0)+192)
c8=32-j9
if(g-c2)&gP!=0{goto cR
}
gT=V
cS:if V^c4+g==bD{goto L
}
aB=gT
cT:gU=aB+bD
kc= *_i32(a,uint32(gU))
gV= -1640531535
c9=2
gW=c7+int32(uint32(kc*gV)>>(uint(c8)%32))<<(uint(c9)%32)
kd= *_i32(a,uint32(gW))
*_i32(a,uint32(gW))=aB
gX=3
gY=c6+aB&c5<<(uint(gX)%32)
bE=1
*_i32(a,uint32(gY)+4)=bE
*_i32(a,uint32(gY))=kd
ke= *_i32(a,uint32(gU+bE))
gZ=c7+int32(uint32(ke*gV)>>(uint(c8)%32))<<(uint(c9)%32)
kf= *_i32(a,uint32(gZ))
g0=aB+bE
*_i32(a,uint32(gZ))=g0
g1=c6+c5&g0<<(uint(gX)%32)
*_i32(a,uint32(g1)+4)=bE
*_i32(a,uint32(g1))=kf
g2=aB+c9
if uint32(g2)<uint32(c3){aB=g2
goto cT
}
L: *_i32(a,uint32(l0)+28)=c3
kg=Fn14935(m,l0,g,b,h+4,4,1)
a=m.M
g3=kg
goto cQ
cR:ka= *_i32(a,uint32(c2))
gQ=c7+int32(uint32(ka*-1640531535)>>(uint(c8)%32))<<2
kb= *_i32(a,uint32(gQ))
*_i32(a,uint32(gQ))=V
gR=c6+V&c5<<3
gS=1
*_i32(a,uint32(gR)+4)=gS
*_i32(a,uint32(gR))=kb
gT=V+gS
goto cS
cN:db=g-bF
if uint32(db)<=uint32(W){goto M
}
dc= -1
kh= *_i32(a,uint32(l0)+188)
g4=1
dd=int32(int64(dc<<(uint(kh-g4)%32))^int64(dc))
de= *_i32(a,uint32(l0)+100)
df= *_i32(a,uint32(l0)+92)
ki= *_i32(a,uint32(l0)+192)
dQ=base.I64_extend_i32_u(64-ki)
if(g-da)&g4!=0{goto cU
}
g8=W
cV:if W^dc+g==bF{goto M
}
aC=g8
cW:g9=aC+bF
ld= *_i64(a,uint32(g9))
iL= -3523014627271114752
dg=2
ha=df+base.I32_wrap_i64(int64(uint64(ld*iL)>>(uint(dQ)%64)))<<(uint(dg)%32)
kk= *_i32(a,uint32(ha))
*_i32(a,uint32(ha))=aC
hb=3
hc=de+aC&dd<<(uint(hb)%32)
bG=1
*_i32(a,uint32(hc)+4)=bG
*_i32(a,uint32(hc))=kk
le= *_i64(a,uint32(g9+bG))
hd=df+base.I32_wrap_i64(int64(uint64(le*iL)>>(uint(dQ)%64)))<<(uint(dg)%32)
kl= *_i32(a,uint32(hd))
he=aC+bG
*_i32(a,uint32(hd))=he
hf=de+dd&he<<(uint(hb)%32)
*_i32(a,uint32(hf))=kl
*_i32(a,uint32(hf)+4)=bG
hg=aC+dg
if uint32(hg)<uint32(db){aC=hg
goto cW
}
M: *_i32(a,uint32(l0)+28)=db
km=Fn14935(m,l0,g,b,h+4,5,1)
a=m.M
hh=km
goto cO
cU:lc= *_i64(a,uint32(da))
g5=df+base.I32_wrap_i64(int64(uint64(lc*-3523014627271114752)>>(uint(dQ)%64)))<<2
kj= *_i32(a,uint32(g5))
*_i32(a,uint32(g5))=W
g6=de+W&dd<<3
g7=1
*_i32(a,uint32(g6)+4)=g7
*_i32(a,uint32(g6))=kj
g8=W+g7
goto cV
cp:di=g-bH
if uint32(di)<=uint32(X){goto N
}
dj= -1
kn= *_i32(a,uint32(l0)+188)
hi=1
dk=int32(int64(dj<<(uint(kn-hi)%32))^int64(dj))
dl= *_i32(a,uint32(l0)+100)
dm= *_i32(a,uint32(l0)+92)
ko= *_i32(a,uint32(l0)+192)
dR=base.I64_extend_i32_u(64-ko)
if(g-dh)&hi!=0{goto cX
}
hm=X
cY:if X^dj+g==bH{goto N
}
aD=hm
cZ:hn=aD+bH
lg= *_i64(a,uint32(hn))
iM= -3523014627193847808
dn=2
ho=dm+base.I32_wrap_i64(int64(uint64(lg*iM)>>(uint(dR)%64)))<<(uint(dn)%32)
kq= *_i32(a,uint32(ho))
*_i32(a,uint32(ho))=aD
hp=3
hq=dl+aD&dk<<(uint(hp)%32)
bI=1
*_i32(a,uint32(hq)+4)=bI
*_i32(a,uint32(hq))=kq
lh= *_i64(a,uint32(hn+bI))
hr=dm+base.I32_wrap_i64(int64(uint64(lh*iM)>>(uint(dR)%64)))<<(uint(dn)%32)
kr= *_i32(a,uint32(hr))
hs=aD+bI
*_i32(a,uint32(hr))=hs
ht=dl+dk&hs<<(uint(hp)%32)
*_i32(a,uint32(ht))=kr
*_i32(a,uint32(ht)+4)=bI
hu=aD+dn
if uint32(hu)<uint32(di){aD=hu
goto cZ
}
N: *_i32(a,uint32(l0)+28)=di
ks=Fn14935(m,l0,g,b,h+4,6,1)
a=m.M
hv=ks
goto cq
cX:lf= *_i64(a,uint32(dh))
hj=dm+base.I32_wrap_i64(int64(uint64(lf*-3523014627193847808)>>(uint(dR)%64)))<<2
kp= *_i32(a,uint32(hj))
*_i32(a,uint32(hj))=X
hk=dl+X&dk<<3
hl=1
*_i32(a,uint32(hk)+4)=hl
*_i32(a,uint32(hk))=kp
hm=X+hl
goto cY
bG:dt=o
du=E
F=p
dv=bV
goto bP
bH:dq=H
goto bI
bJ:dr=H+iO
goto bK
bM:bL=ds
bM=a7+1
goto i
bN:if uint32(dr)<uint32(bK){a7=hB
ds=hC
bK=bK-1
goto bL
}
goto bO
O:kH= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=kH+Y
kI= *_i32(a,uint32(l1)+4)
aa=kI
goto g
bQ:li= *_i64(a,uint32(i))
lj= *_i64(a,uint32(i)+8)
*_i64(a,uint32(Z)+8)=lj
*_i64(a,uint32(Z))=li
if uint32(Y)<17{goto O
}
lk= *_i64(a,uint32(i)+16)
bN= *_i32(a,uint32(l1)+12)
ll= *_i64(a,uint32(i)+24)
*_i64(a,uint32(bN)+24)=ll
*_i64(a,uint32(bN)+16)=lk
if uint32(Y)<33{goto O
}
a8=i+48
aE=bN+32
c0:hD=16
hE=a8-hD
lm= *_i64(a,uint32(hE))
ln= *_i64(a,uint32(hE)+8)
*_i64(a,uint32(aE)+8)=ln
*_i64(a,uint32(aE))=lm
lo= *_i64(a,uint32(a8))
lp= *_i64(a,uint32(a8)+8)
*_i64(a,uint32(aE+24))=lp
*_i64(a,uint32(aE+hD))=lo
hF=32
hG=aE+hF
if uint32(hG)<uint32(bN+Y){a8=a8+hF
aE=hG
goto c0
}
goto j
bR:lq= *_i64(a,uint32(i))
lr= *_i64(a,uint32(i)+8)
*_i64(a,uint32(Z)+8)=lr
*_i64(a,uint32(Z))=lq
hH=aP-i
hI=Z+hH
if 17<=uint32(hH){goto c1
}
c2:aG=aP
dw=hI
goto bS
c1:a9=i+32
aF=Z+16
c3:hJ=16
hK=a9-hJ
ls= *_i64(a,uint32(hK))
lt= *_i64(a,uint32(hK)+8)
*_i64(a,uint32(aF)+8)=lt
*_i64(a,uint32(aF))=ls
lu= *_i64(a,uint32(a9))
lv= *_i64(a,uint32(a9)+8)
*_i64(a,uint32(aF+24))=lv
*_i64(a,uint32(aF+hJ))=lu
hL=32
hM=aF+hL
if uint32(hM)<uint32(hI){a9=a9+hL
aF=hM
goto c3
}
goto c2
bT:hS=dw
hT=aG
goto bV
aC: *_i32(a,uint32(l1)+36)=2
kJ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aa-kJ)>>3
goto aD
aE: *_i32(a,uint32(l0)+220)=0
goto aF
aG:be=bO
bf=bO
bg=dt
bh=dv
goto e
c4:be=n
bf=n
bg=bP
bh=aH
goto e
h:goto c4
aI:h7=bQ-v
goto aJ
aK:h8=dF
goto aL
aM:h9=H
goto aN
aO:dH=bi
goto aP
c5:ab=int32(uint32(base.I32_ctz(id^ie))>>3)
goto t
aQ:bR=ib
goto aR
aS:id= *_i32(a,uint32(bb))
ie= *_i32(a,uint32(G))
if id!=ie{goto c5
}
iG=8
aI=0
c6:ig=aI+(n+iG)
if uint32(ic)<=uint32(ig){goto c7
}
ih=aI+4
ii= *_i32(a,uint32(aI+(dG+iG)))
ij= *_i32(a,uint32(ig))
if ii==ij{aI=ih
goto c6
}
ab=int32(uint32(base.I32_ctz(ij^ii))>>3)+ih
goto t
c7:ik=4
bc=bb+aI+ik
aJ=G+aI+ik
goto aT
aU:kR=int32(*_u8(a,uint32(dI)))
kS=int32(*_u8(a,uint32(aK)))
im=aK+base.B2i32(kR==kS)
goto aV
aW:bS=G+ab
in=b-3
if uint32(in)<=uint32(bS){goto c8
}
io= *_i32(a,uint32(f))
ip= *_i32(a,uint32(bS))
if io!=ip{goto c9
}
iq=4
ir=G+ab
aL=0
da:is=ir+iq+aL
if uint32(in)<=uint32(is){goto db
}
it=aL+4
iu= *_i32(a,uint32(aL+(f+iq)))
iv= *_i32(a,uint32(is))
if iu==iv{aL=it
goto da
}
dK=int32(uint32(base.I32_ctz(iu^iv))>>3)+it
P:dL=dK+ab
goto aX
c9:dK=int32(uint32(base.I32_ctz(io^ip))>>3)
goto P
m:if uint32(aN)<uint32(b){goto dc
}
iy=aN
dd:dK=iy-bS
goto P
Q:if uint32(b-1)<=uint32(aM){dJ=bd
aN=aM
goto m
}
kT=int32(*_u16(a,uint32(bd)))
kU=int32(*_u16(a,uint32(aM)))
if kT!=kU{dJ=bd
aN=aM
goto m
}
ix=2
dJ=bd+ix
aN=aM+ix
goto m
c8:bd=f
aM=bS
goto Q
db:iw=4
bd=f+aL+iw
aM=ir+aL+iw
goto Q
dc:kV=int32(*_u8(a,uint32(dJ)))
kW=int32(*_u8(a,uint32(aN)))
iy=aN+base.B2i32(kV==kW)
goto dd
aY:lw= *_i64(a,uint32(n))
iz= *_i32(a,uint32(l1)+12)
lx= *_i64(a,uint32(n)+8)
*_i64(a,uint32(iz)+8)=lx
*_i64(a,uint32(iz))=lw
kX= *_i32(a,uint32(l1)+4)
aO=kX
goto aZ
a0: *_i32(a,uint32(l1)+36)=2
kZ= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aO-kZ)>>3
goto a1
}
func Fn14943(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var G,cC,n,H,cD,ay,cE,az,aA,I,o,cF,aB,cG,cH,J int32
var K,cI,aC,cJ,d,aD,L,aE,aF,cK,N,O,aG,cL,aH,aI int32
var aJ,P,cM,aK,aL,Q,aM,aN,cN,R,S,aO,cO,aP,aQ,aR int32
var T,cP,aS,aT,U,aU,aV,cQ,V,W,aW,cR,aX,aY,aZ,X int32
var cS,a0,g,Y,p,a1,Z,cT,a2,cU,a3,a4,a5,aa,a6,ab int32
var q,cV,a7,r,ac,e,a8,a9,ba,bb,bc,ad,ae,af,ag,ah int32
var bd,be,ai,aj,bf,bg,bh,bi,cW,bj,bk,ak,al,bl,am,bm int32
var bn,bo,bp,bq,br,bs,cX,cY,s,h,bt,cZ,bu,bv,an,bw int32
var t,c0,c1,c2,c3,u,bx,v,by,ao,i,c4,w,bz,bA,c5 int32
var bB,bC,c6,bD,bE,c7,bF,bG,bH,bI,b,c8,c9,da,db,dc int32
var dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds int32
var dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,ap int32
var x,bJ,aq,bK,j,dI,y,bL,bM,dJ,bN,bO,dK,bP,bQ,dL int32
var bR,bS,bT,bU,bV,bW,bX,z,A,dM,B,dN,dO,dP,C,bY int32
var bZ,D,k,dQ,b0,b1,b2,dR,ar,b3,b4,dS,b5,b6,dT,b7 int32
var b8,c,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7 int32
var d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em,en int32
var eo,ep,as,E,b9,at,ca,l,eq,F,cb,cc,er,cd,ce,es int32
var cf,cg,et,ch,ci,cj,au,eu,ev,ck,cl,cm,cn,co,ew,cp int32
var cq,av,cr,f,ex,cs,ct,cu,ey,cv,cw,aw,ax,ez,cx,eA int32
var cy,cz,cA int32
var cB int64
G=0
cC=m.G0
n=cC-16
m.G0=n
*_i32(a,uint32(l0)+56)=G
H= *_i32(a,uint32(l0)+64)
cD= *_i32(a,uint32(l0)+28)
if cD==G{goto d
}
if H!=2{goto e
}
f:b= *_i32(a,uint32(l0)+4)
c8= *_i32(a,uint32(b)+140)
c9= *_i32(a,uint32(b)+136)
da= *_i32(a,uint32(b)+132)
db= *_i32(a,uint32(b)+128)
dc= *_i32(a,uint32(b)+124)
dd= *_i32(a,uint32(b)+120)
de= *_i32(a,uint32(b)+116)
df= *_i32(a,uint32(b)+112)
dg= *_i32(a,uint32(b)+108)
dh= *_i32(a,uint32(b)+104)
di= *_i32(a,uint32(b)+100)
dj= *_i32(a,uint32(b)+96)
dk= *_i32(a,uint32(b)+92)
dl= *_i32(a,uint32(b)+88)
dm= *_i32(a,uint32(b)+84)
dn= *_i32(a,uint32(b)+80)
do= *_i32(a,uint32(b)+76)
dp= *_i32(a,uint32(b)+72)
dq= *_i32(a,uint32(b)+68)
dr= *_i32(a,uint32(b)+64)
ds= *_i32(a,uint32(b)+60)
dt= *_i32(a,uint32(b)+56)
du= *_i32(a,uint32(b)+52)
dv= *_i32(a,uint32(b)+48)
dw= *_i32(a,uint32(b)+44)
dx= *_i32(a,uint32(b)+40)
dy= *_i32(a,uint32(b)+36)
dz= *_i32(a,uint32(b)+32)
dA= *_i32(a,uint32(b)+28)
dB= *_i32(a,uint32(b)+24)
dC= *_i32(a,uint32(b)+20)
dD= *_i32(a,uint32(b)+16)
dE= *_i32(a,uint32(b)+12)
dF= *_i32(a,uint32(b)+8)
dG= *_i32(a,uint32(b)+4)
dH= *_i32(a,uint32(b))
ap=c8+(c9+(da+(db+(dc+(dd+(de+(df+(dg+(dh+(di+(dj+(dk+(dl+(dm+(dn+(do+(dp+(dq+(dr+(ds+(dt+(du+(dv+(dw+(dx+(dy+(dz+(dA+(dB+(dC+(dD+(dE+(dF+(dG+dH))))))))))))))))))))))))))))))))))
if 4096<=uint32(ap){goto g
}
bU=ap
h: *_i32(a,uint32(l0)+28)=bU
bV= *_i32(a,uint32(l0)+8)
bW=0
bX=bW
z=bW
i:A=z+bV
dM= *_i32(a,uint32(A))
B=dM+bX
if z!=208{goto j
}
if uint32(B)<4096{b8=B
goto b
}
C=base.I32_clz(int32(uint32(B)>>11))^31
bY=0
bZ=bY
D=bY
k:k=D+bV
dQ= *_i32(a,uint32(k))
b0=int32(uint32(dQ)>>(uint(C)%32))+1
*_i32(a,uint32(k))=b0
b1=bZ+b0
if D==208{b8=b1
goto b
}
b2=k+4
dR= *_i32(a,uint32(b2))
ar=1
b3=int32(uint32(dR)>>(uint(C)%32))+ar
*_i32(a,uint32(b2))=b3
b4=k+8
dS= *_i32(a,uint32(b4))
b5=int32(uint32(dS)>>(uint(C)%32))+ar
*_i32(a,uint32(b4))=b5
b6=k+12
dT= *_i32(a,uint32(b6))
b7=int32(uint32(dT)>>(uint(C)%32))+ar
*_i32(a,uint32(b6))=b7
bZ=b7+(b5+(b1+b3))
D=D+16
goto k
c:eu= *_i32(a,uint32(l0)+64)
if eu!=2{goto l
}
m:ew= *_i32(a,uint32(l0)+28)
cp=ew+1
cq=base.I32_clz(cp)
if l3!=0{goto n
}
aw=7936
ax=8
ez= *_i32(a,uint32(l0)+36)
cx=1
eA= *_i32(a,uint32(l0)+32)
cy=aw-base.I32_clz(ez+cx)<<(uint(ax)%32)
cz=aw-cq<<(uint(ax)%32)
cA=aw-base.I32_clz(eA+cx)<<(uint(ax)%32)
o: *_i32(a,uint32(l0)+52)=cy
*_i32(a,uint32(l0)+48)=cA
*_i32(a,uint32(l0)+44)=cz
m.G0=n+16
return
a: *_i32(a,uint32(l0)+36)=au
goto c
d:if uint32(l2)<=8{goto p
}
q:ay= *_i32(a,uint32(l0)+60)
cE= *_i32(a,uint32(ay)+1028)
if cE==2{goto r
}
if H!=2{goto s
}
t:cX= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,cX,int32(24036304),int32(144))
*_i32(a,uint32(l0)+28)=40
cY= *_i32(a,uint32(l0)+8)
s= -192
u:h=cY+s
*_i32(a,uint32(h+208))=1
cB=4294967297
*_i64(a,uint32(h+200))=cB
*_i64(a,uint32(h+192))=cB
if s!=0{goto v
}
bt=53
*_i32(a,uint32(l0)+32)=bt
cZ= *_i32(a,uint32(l0)+12)
base.MemoryCopy(m,cZ,int32(24036448),int32(128))
au=bt
goto a
p: *_i32(a,uint32(l0)+56)=1
goto q
r:az=0
*_i32(a,uint32(l0)+56)=az
if H!=2{goto w
}
d=ay
x:aD=0
*_i32(a,uint32(l0)+28)=aD
L=1
aE=int32(*_u16(a,uint32(d)+3256))
if aE!=0{goto y
}
aF=L
z:cK= *_i32(a,uint32(l0)+4)
N=aD
O=aF<<2+d+3264
A:aG=1
cL= *_i32(a,uint32(O))
aH=cL+65535
aI=int32(uint32(aH)>>16)
if aI!=0{goto B
}
aJ=aG
C:if 655360<=uint32(aH){goto D
}
P=aJ
E: *_i32(a,uint32(N+cK))=P
cM= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=P+cM
aK=N+4
if aK!=144{N=aK
O=O+8
goto A
}
aL=0
*_i32(a,uint32(l0)+32)=aL
Q=1
aM=int32(*_u16(a,uint32(d)+1804))
if aM!=0{goto F
}
aN=Q
G:cN= *_i32(a,uint32(l0)+8)
R=aL
S=aN<<2+d+1812
H:aO=1
cO= *_i32(a,uint32(S))
aP=cO+65535
aQ=int32(uint32(aP)>>16)
if aQ!=0{goto I
}
aR=aO
J:if 655360<=uint32(aP){goto K
}
T=aR
L: *_i32(a,uint32(R+cN))=T
cP= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=T+cP
aS=R+4
if aS!=212{R=aS
S=S+8
goto H
}
aT=0
*_i32(a,uint32(l0)+36)=aT
U=1
aU=int32(*_u16(a,uint32(d)+1032))
if aU!=0{goto M
}
aV=U
N:cQ= *_i32(a,uint32(l0)+12)
V=aT
W=aV<<2+d+1040
O:aW=1
cR= *_i32(a,uint32(W))
aX=cR+65535
aY=int32(uint32(aX)>>16)
if aY!=0{goto P
}
aZ=aW
Q:if 655360<=uint32(aX){goto R
}
X=aZ
S: *_i32(a,uint32(V+cQ))=X
cS= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=X+cS
a0=V+4
if a0!=128{V=a0
W=W+8
goto O
}
goto c
w:aA=0
*_i32(a,uint32(l0)+24)=aA
I=az
o=aA
T:cF= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(l0)+60)
cG=int32(*_u8(a,uint32(aB)+1))
if uint32(o)<=uint32(cG){goto U
}
J=0
V:if 10<=uint32(J-1){goto W
}
K=int32(base.Ui32(int32(2048))>>(uint(J)%32))
X: *_i32(a,uint32(cF+I))=K
cI= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=cI+K
aC=o+1
if aC!=256{I=I+4
o=aC
goto T
}
cJ= *_i32(a,uint32(l0)+60)
d=cJ
goto x
U:cH=int32(*_u8(a,uint32(aB+o<<2)+4))
J=cH
goto V
W:K=1
goto X
y:aF=L<<(uint(aE-L)%32)
goto z
B:aJ=int32(base.Ui32(int32(1024))>>(uint(aI)%32))
goto C
D:P=aG
goto E
F:aN=Q<<(uint(aM-Q)%32)
goto G
I:aR=int32(base.Ui32(int32(1024))>>(uint(aQ)%32))
goto J
K:T=aO
goto L
M:aV=U<<(uint(aU-U)%32)
goto N
P:aZ=int32(base.Ui32(int32(1024))>>(uint(aY)%32))
goto Q
R:X=aW
goto S
s: *_i32(a,uint32(n)+12)=255
g= *_i32(a,uint32(l0))
Y=n+12
p= *_i32(a,uint32(Y))
a1=p<<2+4
if a1!=0{goto Y
}
Z:if l2!=0{goto aa
}
*_i32(a,uint32(Y))=0
ab:cW= *_i32(a,uint32(l0))
bj=0
bk=bj
ak=bj
ac:al=ak+cW
bl= *_i32(a,uint32(al))
am=8
bm=0
bn=int32(uint32(bl)>>(uint(am)%32))+base.B2i32(bl!=bm)
*_i32(a,uint32(al))=bn
bo=al+4
bp= *_i32(a,uint32(bo))
bq=int32(uint32(bp)>>(uint(am)%32))+base.B2i32(bp!=bm)
*_i32(a,uint32(bo))=bq
br=bq+(bk+bn)
bs=ak+am
if bs!=1024{bk=br
ak=bs
goto ac
}
*_i32(a,uint32(l0)+24)=br
goto t
Y:base.MemoryFill(m,g,int32(0),a1)
goto Z
aa:Z=l1
ad:cT=int32(*_u8(a,uint32(Z)))
a2=g+cT<<2
cU= *_i32(a,uint32(a2))
a3=1
*_i32(a,uint32(a2))=cU+a3
a4=Z+a3
if uint32(a4)<uint32(l1+l2){Z=a4
goto ad
}
a5=2
aa=g+p<<(uint(a5)%32)
a6=p+a5
ab=p+1
ae:q=a6-1
cV= *_i32(a,uint32(aa))
if cV==0{aa=aa-4
a6=q
ab=ab+3
goto ae
}
a7=q-1
*_i32(a,uint32(Y))=a7
r=0
if 3<=uint32(a7){goto af
}
bd=r
be=r
ag:ai=bd
aj=g+be<<2
bf=ab&3
ah:bg= *_i32(a,uint32(aj))
if uint32(ai)<uint32(bg){goto ai
}
bh=ai
aj:bi=bf-1
if bi!=0{ai=bh
aj=aj+4
bf=bi
goto ah
}
ak:goto ab
af:ac=r
e=g
a8=r
al:a9= *_i32(a,uint32(e+12))
ba= *_i32(a,uint32(e+8))
bb= *_i32(a,uint32(e+4))
bc= *_i32(a,uint32(e))
if uint32(ac)<uint32(bc){goto am
}
ad=ac
an:if uint32(ad)<uint32(bb){goto ao
}
ae=ad
ap:if uint32(ae)<uint32(ba){goto aq
}
af=ae
ar:if uint32(af)<uint32(a9){goto as
}
ag=af
at:ah=a8+4
if q&-4!=ah{ac=ag
e=e+16
a8=ah
goto al
}
if q&3==0{goto ak
}
bd=ag
be=ah
goto ag
am:ad=bc
goto an
ao:ae=bb
goto ap
aq:af=ba
goto ar
as:ag=a9
goto at
ai:bh=bg
goto aj
v: *_i32(a,uint32(h+220))=1
*_i64(a,uint32(h+212))=4294967297
s=s+32
goto u
e:bu= *_i32(a,uint32(l0))
bv=0
an=bv
bw=bv
au:t=an+bu
c0= *_i32(a,uint32(t+12))
c1= *_i32(a,uint32(t+8))
c2= *_i32(a,uint32(t+4))
c3= *_i32(a,uint32(t))
u=c0+(c1+(c2+(c3+bw)))
bx=an+16
if bx!=1024{an=bx
bw=u
goto au
}
if 8192<=uint32(u){goto av
}
bI=u
aw: *_i32(a,uint32(l0)+24)=bI
goto f
av:v=base.I32_clz(int32(uint32(u)>>12))^31
by=0
ao=G
ax:i=bu+ao
c4= *_i32(a,uint32(i))
w=1
bz=int32(uint32(c4)>>(uint(v)%32))+w
*_i32(a,uint32(i))=bz
bA=i+4
c5= *_i32(a,uint32(bA))
bB=int32(uint32(c5)>>(uint(v)%32))+w
*_i32(a,uint32(bA))=bB
bC=i+8
c6= *_i32(a,uint32(bC))
bD=int32(uint32(c6)>>(uint(v)%32))+w
*_i32(a,uint32(bC))=bD
bE=i+12
c7= *_i32(a,uint32(bE))
bF=int32(uint32(c7)>>(uint(v)%32))+w
*_i32(a,uint32(bE))=bF
bG=bF+(bD+(bB+(by+bz)))
bH=ao+16
if bH!=1024{by=bG
ao=bH
goto ax
}
bI=bG
goto aw
g:x=base.I32_clz(int32(uint32(ap)>>11))^31
bJ=0
aq=bJ
bK=bJ
ay:j=b+aq
dI= *_i32(a,uint32(j))
y=1
bL=int32(uint32(dI)>>(uint(x)%32))+y
*_i32(a,uint32(j))=bL
bM=j+4
dJ= *_i32(a,uint32(bM))
bN=int32(uint32(dJ)>>(uint(x)%32))+y
*_i32(a,uint32(bM))=bN
bO=j+8
dK= *_i32(a,uint32(bO))
bP=int32(uint32(dK)>>(uint(x)%32))+y
*_i32(a,uint32(bO))=bP
bQ=j+12
dL= *_i32(a,uint32(bQ))
bR=int32(uint32(dL)>>(uint(x)%32))+y
*_i32(a,uint32(bQ))=bR
bS=bR+(bP+(bN+(bK+bL)))
bT=aq+16
if bT!=144{aq=bT
bK=bS
goto ay
}
bU=bS
goto h
j:dN= *_i32(a,uint32(A+12))
dO= *_i32(a,uint32(A+8))
dP= *_i32(a,uint32(A+4))
bX=dN+(dO+(dP+B))
z=z+16
goto i
b: *_i32(a,uint32(l0)+32)=b8
c= *_i32(a,uint32(l0)+12)
dU= *_i32(a,uint32(c)+124)
dV= *_i32(a,uint32(c)+120)
dW= *_i32(a,uint32(c)+116)
dX= *_i32(a,uint32(c)+112)
dY= *_i32(a,uint32(c)+108)
dZ= *_i32(a,uint32(c)+104)
d0= *_i32(a,uint32(c)+100)
d1= *_i32(a,uint32(c)+96)
d2= *_i32(a,uint32(c)+92)
d3= *_i32(a,uint32(c)+88)
d4= *_i32(a,uint32(c)+84)
d5= *_i32(a,uint32(c)+80)
d6= *_i32(a,uint32(c)+76)
d7= *_i32(a,uint32(c)+72)
d8= *_i32(a,uint32(c)+68)
d9= *_i32(a,uint32(c)+64)
ea= *_i32(a,uint32(c)+60)
eb= *_i32(a,uint32(c)+56)
ec= *_i32(a,uint32(c)+52)
ed= *_i32(a,uint32(c)+48)
ee= *_i32(a,uint32(c)+44)
ef= *_i32(a,uint32(c)+40)
eg= *_i32(a,uint32(c)+36)
eh= *_i32(a,uint32(c)+32)
ei= *_i32(a,uint32(c)+28)
ej= *_i32(a,uint32(c)+24)
ek= *_i32(a,uint32(c)+20)
el= *_i32(a,uint32(c)+16)
em= *_i32(a,uint32(c)+12)
en= *_i32(a,uint32(c)+8)
eo= *_i32(a,uint32(c)+4)
ep= *_i32(a,uint32(c))
as=dU+(dV+(dW+(dX+(dY+(dZ+(d0+(d1+(d2+(d3+(d4+(d5+(d6+(d7+(d8+(d9+(ea+(eb+(ec+(ed+(ee+(ef+(eg+(eh+(ei+(ej+(ek+(el+(em+(en+(eo+ep))))))))))))))))))))))))))))))
if uint32(as)<4096{au=as
goto a
}
E=base.I32_clz(int32(uint32(as)>>11))^31
b9=0
at=b9
ca=b9
az:l=at+c
eq= *_i32(a,uint32(l))
F=1
cb=int32(uint32(eq)>>(uint(E)%32))+F
*_i32(a,uint32(l))=cb
cc=l+4
er= *_i32(a,uint32(cc))
cd=int32(uint32(er)>>(uint(E)%32))+F
*_i32(a,uint32(cc))=cd
ce=l+8
es= *_i32(a,uint32(ce))
cf=int32(uint32(es)>>(uint(E)%32))+F
*_i32(a,uint32(ce))=cf
cg=l+12
et= *_i32(a,uint32(cg))
ch=int32(uint32(et)>>(uint(E)%32))+F
*_i32(a,uint32(cg))=ch
ci=ch+(cf+(cd+(ca+cb)))
cj=at+16
if cj!=128{at=cj
ca=ci
goto az
}
au=ci
goto a
l:ev= *_i32(a,uint32(l0)+24)
ck=ev+1
cl=base.I32_clz(ck)
if l3!=0{goto aA
}
co=7936-cl<<8
aB: *_i32(a,uint32(l0)+40)=co
goto m
aA:cm=31-cl
cn=8
co=cm<<(uint(cn)%32)+int32(uint32(ck<<(uint(cn)%32))>>(uint(cm)%32))
goto aB
n:av=31
cr=av-cq
f=8
ex= *_i32(a,uint32(l0)+36)
cs=1
ct=ex+cs
cu=av-base.I32_clz(ct)
ey= *_i32(a,uint32(l0)+32)
cv=ey+cs
cw=av-base.I32_clz(cv)
cy=cu<<(uint(f)%32)+int32(uint32(ct<<(uint(f)%32))>>(uint(cu)%32))
cz=cr<<(uint(f)%32)+int32(uint32(cp<<(uint(f)%32))>>(uint(cr)%32))
cA=cw<<(uint(f)%32)+int32(uint32(cv<<(uint(f)%32))>>(uint(cw)%32))
goto o
}
func Fn15240(m*base.Module,l0 int32){a:=m.M
var Q,at,b,s,t,au,av,aw,ax,R,S,ay,T,az,aA,U int32
var V,aB,v,k,W,aC,aD,aE,aF,aG,X,aH,aI,aJ,aK,Y int32
var aL,i,aM,n,Z,aN,aa,aO,aP,aQ,ab,aR,j,aS,o,ac int32
var aT,ad,aU,aV,aW,aX,aY,ae,aZ,af,a0,w,l,C,g,D int32
var d,E,c,F,G,H,I,J,h,a1,p,ag,a2,ah,a3,a4 int32
var a5,K,a6,ai,a7,a8,a9,aj,ba,bb,ak,al,am,L,bc,an int32
var bd,be,x,bf,y,ao,e,r,bg,N,O,P,u,bh,bi,bj int32
var bk,z,A,ap,bl,aq,q,ar,bm,as,bn,bo,bp,bq,br,B int32
var bs,f,bt,bu int32
_,_,_=az,aJ,bg
Q=0
at=m.G0
b=at-32
m.G0=b
s= *_i32(a,uint32(l0)+36)
t= *_i32(a,uint32(s)+16)
au=int32(*_u8(a,uint32(t)))
if au!=60{goto c
}
av=int32(*_u8(a,uint32(t)+1))
if av!=33{goto c
}
aw=int32(*_u8(a,uint32(t)+2))
if aw!=91{goto c
}
ax=int32(*_u8(a,uint32(l0)+362))
R=3
S=t+R
*_i32(a,uint32(s)+16)=S
ay= *_i32(a,uint32(s)+32)
*_i32(a,uint32(s)+32)=ay+R
T=int32(*_u8(a,uint32(t)+3))
if T!=0{goto o
}
az=Fn15280(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
U= *_i32(a,uint32(l0)+36)
V= *_i32(a,uint32(U)+16)
aB=int32(*_u8(a,uint32(V)))
v=U
k=V
W=aB
p:if W&255!=67{goto c
}
aC=int32(*_u8(a,uint32(k)+1))
if aC!=68{goto c
}
aD=int32(*_u8(a,uint32(k)+2))
if aD!=65{goto c
}
aE=int32(*_u8(a,uint32(k)+3))
if aE!=84{goto c
}
aF=int32(*_u8(a,uint32(k)+4))
if aF!=65{goto c
}
aG=int32(*_u8(a,uint32(k)+5))
if aG!=91{goto c
}
X=6
*_i32(a,uint32(v)+16)=k+X
aH= *_i32(a,uint32(v)+32)
*_i32(a,uint32(v)+32)=aH+X
aI=int32(*_u8(a,uint32(k)+6))
if aI==0{goto q
}
r:Y=Fn15284(m,l0,b+28)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if Y==2097152{goto s
}
i=Y
t:if i<=255{goto u
}
if uint32(i)<55296{goto e
}
if uint32(i-57344)<8190{goto e
}
if uint32(i-65536)<1048576{goto e
}
j:Fn15278(m,l0,63,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
f=Q
b:bt= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[bt].(func(*base.Module,int32))(m,f)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
c:m.G0=b+32
return
o:v=s
k=S
W=T
goto p
a:return
q:aJ=Fn15280(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto r
e:n= *_i32(a,uint32(l0)+36)
Z= *_i32(a,uint32(n)+16)
aN=int32(*_u8(a,uint32(Z)))
if aN==10{goto v
}
aP= *_i32(a,uint32(n)+32)
*_i32(a,uint32(n)+32)=aP+1
w:aQ= *_i32(a,uint32(b)+28)
*_i32(a,uint32(n)+16)=Z+aQ
ab=Fn15284(m,l0,b+24)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if ab==2097152{goto x
}
j=ab
y:if j<=255{goto z
}
if uint32(j)<55296{goto f
}
if uint32(j-57344)<8190{goto f
}
if uint32(j-65536)<1048576{goto f
}
k:Fn15278(m,l0,63,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
f=Q
goto b
s:i=65533
goto t
u:if 31<i{goto e
}
if 13<uint32(i){goto j
}
if int32(1)<<(uint(i)%32)&9728==0{goto j
}
goto e
v:aa=1
*_i32(a,uint32(n)+32)=aa
aO= *_i32(a,uint32(n)+28)
*_i32(a,uint32(n)+28)=aO+aa
goto w
f:o= *_i32(a,uint32(l0)+36)
ac= *_i32(a,uint32(o)+16)
aT=int32(*_u8(a,uint32(ac)))
if aT==10{goto A
}
aV= *_i32(a,uint32(o)+32)
*_i32(a,uint32(o)+32)=aV+1
B:aW= *_i32(a,uint32(b)+24)
*_i32(a,uint32(o)+16)=ac+aW
aX=Fn15284(m,l0,b+20)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
ae=100
aZ= *(*int32)(unsafe.Add(a,_consts[0]))
af=m.T0[aZ].(func(*base.Module,int32)int32)(m,ae)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if af!=0{goto C
}
Fn15273(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
f=0
goto b
x:j=65533
goto y
z:if 31<j{goto f
}
if 13<uint32(j){goto k
}
if int32(1)<<(uint(j)%32)&9728==0{goto k
}
goto f
A:ad=1
*_i32(a,uint32(o)+32)=ad
aU= *_i32(a,uint32(o)+28)
*_i32(a,uint32(o)+28)=aU+ad
goto B
g:B=0
*_u8(a,uint32(g+c))=uint8(B)
*_i32(a,uint32(b)+16)=c
Fn15275(m,l0,1,63,3,c,B,B,B,9732307,b+16)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
f=c
goto b
C:if ax&8!=0{goto D
}
w=10000000
E:C=ae
D=0
E=i
F=af
H=j
J=aX
l=C
g=D
d=E
c=F
G=H
I=J
F:if I==2097152{goto G
}
h=I
H:if h<=255{goto I
}
if uint32(h)<55296{goto d
}
if uint32(h-57344)<8190{goto d
}
if 1048576<=uint32(h-65536){goto g
}
d:if g+5<l{goto J
}
if 0<l{goto K
}
L=1
L:bc= *(*int32)(unsafe.Add(a,_consts[83]))
an=m.T0[bc].(func(*base.Module,int32,int32)int32)(m,c,L)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if an!=0{y=an
ao=L
goto l
}
Fn15273(m,l0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
f=c
goto b
D:w=1000000000
goto E
M:if d!=93{goto d
}
if G!=93{goto d
}
if h!=62{goto d
}
a1=0
*_u8(a,uint32(g+c))=uint8(a1)
p= *_i32(a,uint32(l0)+36)
ag= *_i32(a,uint32(p)+16)
a2=int32(*_u8(a,uint32(ag)))
if a2==10{goto N
}
a4= *_i32(a,uint32(p)+32)
*_i32(a,uint32(p)+32)=a4+1
O:a5= *_i32(a,uint32(b)+20)
*_i32(a,uint32(p)+16)=ag+a5
K= *_i32(a,uint32(l0))
if K==0{f=c
goto b
}
a6= *_i32(a,uint32(l0)+212)
if a6!=0{f=c
goto b
}
ai= *_i32(a,uint32(K)+100)
if ai==0{goto m
}
a7=int32(*_u8(a,uint32(l0)+361))
if a7&64!=0{goto m
}
a8= *_i32(a,uint32(l0)+4)
m.T0[ai].(func(*base.Module,int32,int32,int32))(m,a8,c,g)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
f=c
goto b
G:h=65533
goto H
I:if 31<h{goto M
}
if 13<uint32(h){goto g
}
if int32(1)<<(uint(h)%32)&9728!=0{goto d
}
goto g
N:ah=1
*_i32(a,uint32(p)+32)=ah
a3= *_i32(a,uint32(p)+28)
*_i32(a,uint32(p)+28)=a3+ah
goto O
m:aj= *_i32(a,uint32(K)+68)
if aj==0{f=c
goto b
}
ba= *_i32(a,uint32(l0)+4)
m.T0[aj].(func(*base.Module,int32,int32,int32))(m,ba,c,g)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
f=c
goto b
l:if uint32(d)<=127{goto P
}
e=g+y
r=0
if e==r{z=r
goto h
}
if d<0{z=r
goto h
}
if 128<=uint32(d){goto Q
}
*_u8(a,uint32(e))=uint8(d)
z=1
h:A=z
i:ap=A+g
R:bl= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+28)=bl
aq= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+24)=aq
q= *_i32(a,uint32(l0)+36)
ar= *_i32(a,uint32(q)+16)
bm=int32(*_u8(a,uint32(ar)))
if bm==10{goto S
}
bo= *_i32(a,uint32(q)+32)
*_i32(a,uint32(q)+32)=bo+1
T: *_i32(a,uint32(q)+16)=aq+ar
bp=Fn15284(m,l0,b+20)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
C=ao
D=ap
E=G
F=y
H=h
J=bp
l=C
g=D
d=E
c=F
G=H
I=J
goto F
J:y=c
ao=l
goto l
U: *_i32(a,uint32(b))=9763300
x=0
Fn15275(m,l0,1,63,3,x,x,x,x,8635152,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
f=c
goto b
K:if uint32(w)<=uint32(l){goto U
}
ak=1
al=int32(uint32(l+ak)>>(uint(ak)%32))
if w-al<l{goto V
}
am=al+l
W:L=am
goto L
V:am=w
goto W
P: *_u8(a,uint32(g+y))=uint8(d)
ap=g+1
goto R
Q:bg=base.B2i32(uint32(d)<2048)
if uint32(d)<2048{goto X
}
if uint32(d)<65536{goto Y
}
if 1114111<uint32(d){z=r
goto h
}
N=1
O=240
P=18
u=12
n:bh=O|int32(uint32(d)>>(uint(P)%32))
*_u8(a,uint32(e))=uint8(bh)
bi=int32(uint32(d)>>(uint(u)%32))&63|128
*_u8(a,uint32(e)+1)=uint8(bi)
if uint32(d)<2048{goto Z
}
bj=int32(uint32(d)>>(uint(u-6)%32))&63|128
*_u8(a,uint32(e)+2)=uint8(bj)
if N==0{goto aa
}
bk=int32(uint32(d)>>(uint(u-12)%32))&63|128
*_u8(a,uint32(e)+3)=uint8(bk)
A=e+4-e
goto i
X:N=r
O=192
P=6
u=0
goto n
Y:N=r
O=224
P=12
u=6
goto n
Z:A=e+2-e
goto i
aa:A=e+3-e
goto i
S:as=1
*_i32(a,uint32(q)+32)=as
bn= *_i32(a,uint32(q)+28)
*_i32(a,uint32(q)+28)=bn+as
goto T
}
func Fn15467(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,aw,ba,bb,c4,ax,c5,l,c6,bc,c7,c8,bd,be,c9,bf int32
var d,bg,bh,ay,bi,bj,bk,da,p,bl,F,bm,db,bn,G,dc int32
var az,dd,de,bo,df,bp,aA,bq,br,bs,H,aB,dg,bt,I,ab int32
var q,dh,J,di,dj,bu,bv,bw,aC,r,dk,bx,by,bz,bA,aD int32
var dl,K,dm,bB,k,bC,aE,dn,do,ac,aF,v,n,ad,y,dp int32
var bD,ae,bE,aG,aH,af,dq,ag,dr,bF,aI,z,L,aJ,bG,bH int32
var ds,dt,N,O,ah,bI,s,du,bJ,dv,P,aK,aL,bK,dw,bL int32
var bM,dx,c,dy,ai,dz,dA,dB,aM,aN,bN,bO,dC,bP,bQ,dD int32
var dE,bR,dF,bS,dG,b,dH,bT,dI,dJ,dK,dL,dM,bU,dN,bV int32
var dO,bW,dP,bX,dQ,bY,dR,bZ,dS,b0,dT,b1,dU,dV,b2,dW int32
var b3,dX,b4,dY,b5,dZ,b6,d0,b7,d1,b8,d2,b9,d3,ca,d4 int32
var cb,d5,cc,d6,cd,d7,ce,d8,cf,cg,d9,ch,ea,ci,eb,cj int32
var ec,ck,ed,cl,ee,cm,ef,cn,eg,co,cp,eh,ei,cq,ej,ek int32
var cr,el,cs,em,ct,en,cu,eo,ep,cv,eq,cw,er,cx,es,et int32
var aj,eu,ev,cy,ew,ex,aO,cz,ey,cA,ak,ez,aP,eA,cB,aQ int32
var eB,Q,aR,cC,w,cD,cE,al,eC,eD,eE,cF,eF,aS,aT,eG int32
var t,eH,cG,cH,aU,eI,eJ,eK,eL,cI,eM,cJ,am,aV,an,cK int32
var eN,eO,cL,cM,cN,ao,eP,aW,u,aX,eQ,eR,ap,aY,x,o int32
var aq,A,eS,cO,ar,cP,aZ,a0,as,eT,at,eU,cQ,a1,B,R int32
var a2,cR,cS,eV,eW,S,T,au,cT,U,eX,cU,eY,cV,eZ,e0 int32
var cW,e1,cX,e2,cY,e3,cZ,C,D,E,a3,f,g,h,i,j int32
var e4,a4,a5,a6,a7,e5,c0,c1,c2,e6,a8,a9,av,c3,V,W int32
var X,e7,e8,e9,fa int32
var Y,Z,aa int64
_=dB
e=0
aw=1
if l2==e{av=aw
goto k
}
ba=0
*_i32(a,uint32(l2))=ba
if l0==ba{av=aw
goto k
}
if l1==0{goto V
}
ax=int32(*_u8(a,uint32(l0)))
if ax==0{goto W
}
c5= *(*int32)(unsafe.Add(a,_consts[0]))
l=m.T0[c5].(func(*base.Module,int32)int32)(m,44)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if l==0{goto X
}
*_i32(a,uint32(l)+40)=0
Y=0
*_i64(a,uint32(l)+32)=Y
*_i64(a,uint32(l)+24)=Y
*_i64(a,uint32(l)+16)=Y
*_i64(a,uint32(l)+8)=Y
*_i64(a,uint32(l))=Y
bc=Fn15449(m,l,l0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if bc!=0{goto Y
}
c8= *_i32(a,uint32(l))
if c8==0{d=l
goto s
}
bd=0
be=Fn15578(m,l0)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if be!=0{goto Z
}
bf= -1
aa:f=0
g=bd
h=bf
i=be
j=l
b:Fn15450(m,j)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
a4=f
a5=g
a6=h
a7=i
ab:if a4!=0{goto ac
}
t:if a5==0{a8=a6
a9=a7
goto u
}
c0=a5
c1=a6
c2=a7
ad:Fn15450(m,c0)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
a8=c1
a9=c2
u: *_i32(a,uint32(l2))=a9
av=a8
k:return av
d:e7= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[e7].(func(*base.Module,int32))(m,X)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
e9= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[e9].(func(*base.Module,int32))(m,V)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
return W
v:c3=0
V=c3
W= -1
X=c3
goto d
V:bb=Fn15578(m,l0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if bb==0{goto ae
}
*_i32(a,uint32(l2))=bb
return 0
a:return 0
ae:return-1
s:bg=9439340
bh=0
if l1==bh{goto l
}
ay=Fn37997(m,bg)
a=m.M
if ay<=0{goto af
}
bi=int32(*_u8(a,uint32(l1)))
if bi==0{goto l
}
bj=0
if bj<ay{goto ag
}
bk=bj
ah:da=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
p=l1
bl=bi
ai:if bl&255!=da{goto w
}
if p==bg{goto aj
}
F=0
ak:bm=int32(*_u8(a,uint32(p+F)))
db=int32(*_u8(a,uint32(F)+uint32(_consts[84])))
if bm!=db{goto w
}
if F==bk-1{goto al
}
if bm!=0{F=F+1
goto ak
}
G=p
f:if G==0{goto am
}
bM= -1
dx= *(*int32)(unsafe.Add(a,_consts[0]))
c=m.T0[dx].(func(*base.Module,int32)int32)(m,44)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if c==0{goto an
}
*_i32(a,uint32(c)+40)=0
Z=0
*_i64(a,uint32(c)+32)=Z
*_i64(a,uint32(c)+24)=Z
*_i64(a,uint32(c)+16)=Z
*_i64(a,uint32(c)+8)=Z
*_i64(a,uint32(c))=Z
ai=Fn15449(m,c,l1)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if ai!=0{goto ao
}
if ax==0{goto ap
}
dG= *(*int32)(unsafe.Add(a,_consts[0]))
b=m.T0[dG].(func(*base.Module,int32)int32)(m,44)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if b==0{C=c
D=bM
E=e
goto e
}
bT=0
*_i32(a,uint32(b)+40)=bT
aa=0
*_i64(a,uint32(b)+32)=aa
*_i64(a,uint32(b)+24)=aa
*_i64(a,uint32(b)+16)=aa
*_i64(a,uint32(b)+8)=aa
*_i64(a,uint32(b))=aa
dI= *_i32(a,uint32(d))
if dI==bT{goto aq
}
ce=Fn15463(m,d)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if ce!=0{goto ar
}
cf= -1
as:f=c
g=b
h=cf
i=ce
j=d
goto b
W:d=e
goto s
X:a8= -1
a9=e
goto u
Y:c0=l
c1=bc
c2=e
goto ad
Z:bf=bd
goto aa
l:G=bh
goto f
af:G=l1
goto f
ag:bk=ay
goto ah
w:bn=int32(*_u8(a,uint32(p)+1))
if bn!=0{p=p+1
bl=bn
goto ai
}
goto l
aj:G=p
goto f
al:G=p
goto f
am:Fn15450(m,d)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
az=0
*_i32(a,uint32(l2))=az
dd=int32(*_u8(a,uint32(l0)))
if dd==az{goto at
}
if l0==0{goto x
}
bp=int32(*_u8(a,uint32(l0)))
if bp==0{goto x
}
aA=l0
bq=bp
au:if 35==bq{goto av
}
br=aA+1
bs=int32(*_u8(a,uint32(br)))
if bs!=0{aA=br
bq=bs
goto au
}
x:H=0
aw:if H!=0{goto ax
}
bt=l0
I=az
ay:ab= -1
q=Fn15458(m,bt,ab)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if q==0{V=0
W=ab
X=I
goto d
}
J=0
di=int32(*_u8(a,uint32(l1)))
if di==J{P=J
goto y
}
dj=int32(*_u8(a,uint32(q)))
if dj==47{P=J
goto y
}
if l1==0{goto az
}
bu=Fn37997(m,l1)
a=m.M
bv=0
if bv<bu{goto aA
}
bw=bv
aB:aC=bw
aC:if aC<=0{k=J
goto m
}
r=aC
aD:dk=int32(*_u8(a,uint32(r+l1-1)))
if dk!=47{goto aE
}
if q==0{goto aF
}
by=Fn37997(m,q)
a=m.M
bz=0
if bz<by{goto aG
}
bA=bz
aH:aD=bA
aI:dl= *(*int32)(unsafe.Add(a,_consts[0]))
K=m.T0[dl].(func(*base.Module,int32)int32)(m,aD+r+1)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if K==0{goto aJ
}
if r!=0{goto aK
}
aL:bB=aD+1
if bB==0{k=K
goto m
}
base.MemoryCopy(m,r+K,q,bB)
k=K
m:bC=0
if k==bC{goto z
}
aE=int32(*_u8(a,uint32(k)))
if aE!=0{goto aM
}
z:P=k
y:if P!=0{goto aN
}
aK=0
aO:if P!=0{goto aP
}
aL=q
aQ:if H!=0{goto aR
}
bL=aL
aS: *_i32(a,uint32(l2))=bL
V=aK
W=0
X=I
goto d
at:de=int32(*_u8(a,uint32(l1)))
if de==0{av=aw
goto k
}
bo=Fn15578(m,l1)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if bo==0{goto v
}
*_i32(a,uint32(l2))=bo
return 0
av:H=aA
goto aw
ax:aB=Fn15577(m,l0,H-l0)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if aB==0{goto v
}
bt=aB
I=aB
goto ay
az:aC=0
goto aC
aA:bw=bu
goto aB
aE:bx=1
if bx<r{r=r-bx
goto aD
}
k=J
goto m
aF:aD=0
goto aI
aG:bA=by
goto aH
aJ:V=q
W=ab
X=I
goto d
aK:base.MemoryCopy(m,K,l1,r)
goto aL
aM:if aE==47{goto aT
}
ac=k
aF=aE
aU:if aF&255==0{s=ac
goto g
}
v=ac
n=ac
ad=aF
y=bC
A:switch ad&255-46{case 0:goto aV
case 1:goto aW
default:}
B:aI=y+1
aX:z=v
L=n+1
aJ=ad
aY:bG=aJ&255
if bG!=0{goto aZ
}
N=z
O=L-1
ah=aI
n:bI=int32(*_u8(a,uint32(O)))
if bI!=0{v=N
n=O
ad=bI
y=ah
goto A
}
s=N
g:if uint32(k)<uint32(s){bJ=s
goto a0
}
du=46
*_u8(a,uint32(s))=uint8(du)
bJ=s+1
a0:dv=0
*_u8(a,uint32(bJ))=uint8(dv)
goto z
aT:dn=47
*_u8(a,uint32(k))=uint8(dn)
do=int32(*_u8(a,uint32(k)+1))
ac=k+1
aF=do
goto aU
aV:bD=int32(*_u8(a,uint32(n)+1))
switch bD-46{case 0:goto a1
case 1:bF=2
goto C
default:}
if bD==0{s=v
goto g
}
goto B
aW:dp=int32(*_u8(a,uint32(n)+1))
n=n+1
ad=dp
goto A
C:N=v
O=n+bF
ah=y
goto n
a1:ae=int32(*_u8(a,uint32(n)+2))
if ae!=0{goto a2
}
bE=0
a3:if bE!=0{goto B
}
if 0<y{goto a4
}
dr=int32(*_u8(a,uint32(v)))
if dr!=47{aI=y
goto aX
}
if ae==0{s=v
goto g
}
bF=3
goto C
a2:bE=base.B2i32(ae!=47)
goto a3
a4:aG=v-1
if uint32(aG)<=uint32(k){ag=aG
goto D
}
aH=aG
a5:af=aH-1
dq=int32(*_u8(a,uint32(af)))
if dq==47{ag=aH
goto D
}
if uint32(k)<uint32(af){aH=af
goto a5
}
ag=af
D:if ae==0{s=ag
goto g
}
N=ag
O=n+3
ah=y-1
goto n
a6:dt=47
*_u8(a,uint32(z))=uint8(dt)
N=z+1
O=L
ah=aI
goto n
aZ:if bG==47{goto a6
}
*_u8(a,uint32(z))=uint8(aJ)
bH=1
ds=int32(*_u8(a,uint32(L)))
z=z+bH
L=L+bH
aJ=ds
goto aY
aN:aK=q
goto aO
aP:aL=P
goto aQ
aR:bK=Fn15592(m,aL,H)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if bK==0{V=aK
W=ab
X=I
goto d
}
bL=bK
goto aS
e:a3=0
if d==a3{a4=C
a5=a3
a6=D
a7=E
goto ab
}
f=C
g=a3
h=D
i=E
j=d
goto b
an:C=0
D=bM
E=e
goto e
ao:Fn15450(m,c)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB=base.B2i32(ai<0)
if ai<0{goto a7
}
aM=1
a8:if ai<0{goto a9
}
aN=0
if ax==aN{C=aN
D=aM
E=e
goto e
}
bN=0
bO=Fn15463(m,d)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if bO!=0{goto ba
}
bP= -1
bb:f=aN
g=bN
h=bP
i=bO
j=d
goto b
a7:aM= -1
goto a8
a9:C=0
D=aM
E=e
goto e
ba:bP=bN
goto bb
ap:bQ= *_i32(a,uint32(c)+32)
if bQ!=0{goto bc
}
bd:bR=Fn15463(m,c)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if bR!=0{goto be
}
bS= -1
bf:C=c
D=bS
E=bR
goto e
bc:dD= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[dD].(func(*base.Module,int32))(m,bQ)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
*_i32(a,uint32(c)+32)=0
goto bd
be:bS=0
goto bf
c:cY=Fn15463(m,b)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if cY!=0{goto bg
}
cZ= -1
bh:f=c
g=b
h=cZ
i=cY
j=d
goto b
h:cg= *_i32(a,uint32(c))
if cg==0{goto E
}
d9= *(*int32)(unsafe.Add(a,_consts[85]))
ch=m.T0[d9].(func(*base.Module,int32)int32)(m,cg)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
*_i32(a,uint32(b))=ch
if ch!=0{goto E
}
f=c
g=b
h= -1
i=e
j=d
goto b
aq:dJ= *_i32(a,uint32(d)+24)
if dJ!=0{goto h
}
dK= *_i32(a,uint32(d)+8)
if dK!=0{goto h
}
dL= *_i32(a,uint32(d)+12)
if dL!=0{goto h
}
dM= *_i32(a,uint32(d)+20)
if dM!=0{goto h
}
bU= *_i32(a,uint32(c))
if bU==0{goto bi
}
dN= *(*int32)(unsafe.Add(a,_consts[85]))
bV=m.T0[dN].(func(*base.Module,int32)int32)(m,bU)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
*_i32(a,uint32(b))=bV
if bV==0{f=c
g=b
h= -1
i=e
j=d
goto b
}
bi:bW= *_i32(a,uint32(c)+8)
if bW!=0{goto bj
}
bY= *_i32(a,uint32(c)+12)
if bY==0{goto F
}
dR= *(*int32)(unsafe.Add(a,_consts[85]))
bZ=m.T0[dR].(func(*base.Module,int32)int32)(m,bY)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
*_i32(a,uint32(b)+12)=bZ
if bZ!=0{goto F
}
f=c
g=b
h= -1
i=e
j=d
goto b
G:b2= *_i32(a,uint32(c)+24)
if b2==0{goto H
}
dW= *(*int32)(unsafe.Add(a,_consts[85]))
b3=m.T0[dW].(func(*base.Module,int32)int32)(m,b2)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*_i32(a,uint32(b)+24)=b3
if b3!=0{goto H
}
f=c
g=b
h= -1
i=e
j=d
goto b
bj:dP= *(*int32)(unsafe.Add(a,_consts[85]))
bX=m.T0[dP].(func(*base.Module,int32)int32)(m,bW)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
*_i32(a,uint32(b)+8)=bX
if bX!=0{goto G
}
f=c
g=b
h= -1
i=e
j=d
goto b
F:b0= *_i32(a,uint32(c)+16)
if b0==0{goto bk
}
dT= *(*int32)(unsafe.Add(a,_consts[85]))
b1=m.T0[dT].(func(*base.Module,int32)int32)(m,b0)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
*_i32(a,uint32(b)+16)=b1
if b1==0{f=c
g=b
h= -1
i=e
j=d
goto b
}
bk:dV= *_i32(a,uint32(c)+20)
*_i32(a,uint32(b)+20)=dV
goto G
H:b4= *_i32(a,uint32(d)+40)
if b4!=0{goto bl
}
b6= *_i32(a,uint32(d)+28)
if b6!=0{goto bm
}
b8= *_i32(a,uint32(c)+40)
if b8!=0{goto bn
}
ca= *_i32(a,uint32(c)+28)
if ca==0{goto i
}
d4= *(*int32)(unsafe.Add(a,_consts[85]))
cb=m.T0[d4].(func(*base.Module,int32)int32)(m,ca)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*_i32(a,uint32(b)+28)=cb
if cb==0{f=c
g=b
h= -1
i=e
j=d
goto b
}
i:cc= *_i32(a,uint32(d)+32)
if cc==0{goto c
}
d6= *(*int32)(unsafe.Add(a,_consts[85]))
cd=m.T0[d6].(func(*base.Module,int32)int32)(m,cc)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
*_i32(a,uint32(b)+32)=cd
if cd!=0{goto c
}
f=c
g=b
h= -1
i=e
j=d
goto b
bl:dY= *(*int32)(unsafe.Add(a,_consts[85]))
b5=m.T0[dY].(func(*base.Module,int32)int32)(m,b4)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
*_i32(a,uint32(b)+40)=b5
if b5!=0{goto i
}
f=c
g=b
h= -1
i=e
j=d
goto b
bm:d0= *(*int32)(unsafe.Add(a,_consts[85]))
b7=m.T0[d0].(func(*base.Module,int32)int32)(m,b6)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
*_i32(a,uint32(b)+28)=b7
if b7!=0{goto i
}
f=c
g=b
h= -1
i=e
j=d
goto b
bn:d2= *(*int32)(unsafe.Add(a,_consts[85]))
b9=m.T0[d2].(func(*base.Module,int32)int32)(m,b8)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
*_i32(a,uint32(b)+40)=b9
if b9!=0{goto i
}
f=c
g=b
h= -1
i=e
j=d
goto b
ar:cf=0
goto as
E:ci= *_i32(a,uint32(d)+40)
if ci!=0{goto bo
}
ck= *_i32(a,uint32(d)+28)
if ck==0{goto I
}
ed= *(*int32)(unsafe.Add(a,_consts[85]))
cl=m.T0[ed].(func(*base.Module,int32)int32)(m,ck)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
*_i32(a,uint32(b)+28)=cl
if cl==0{f=c
g=b
h= -1
i=e
j=d
goto b
}
I:cm= *_i32(a,uint32(d)+32)
if cm==0{goto J
}
ef= *(*int32)(unsafe.Add(a,_consts[85]))
cn=m.T0[ef].(func(*base.Module,int32)int32)(m,cm)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
*_i32(a,uint32(b)+32)=cn
if cn!=0{goto J
}
f=c
g=b
h= -1
i=e
j=d
goto b
bo:eb= *(*int32)(unsafe.Add(a,_consts[85]))
cj=m.T0[eb].(func(*base.Module,int32)int32)(m,ci)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
*_i32(a,uint32(b)+40)=cj
if cj!=0{goto I
}
f=c
g=b
h= -1
i=e
j=d
goto b
J:co= *_i32(a,uint32(d)+8)
if co==0{goto bp
}
ei= *(*int32)(unsafe.Add(a,_consts[85]))
cq=m.T0[ei].(func(*base.Module,int32)int32)(m,co)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
*_i32(a,uint32(b)+8)=cq
if cq==0{f=c
g=b
h= -1
i=e
j=d
goto b
}
bq:cW= *_i32(a,uint32(d)+24)
if cW==0{goto c
}
e1= *(*int32)(unsafe.Add(a,_consts[85]))
cX=m.T0[e1].(func(*base.Module,int32)int32)(m,cW)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
*_i32(a,uint32(b)+24)=cX
if cX!=0{goto c
}
f=c
g=b
h= -1
i=e
j=d
goto b
K:cU= *_i32(a,uint32(d)+16)
if cU==0{goto L
}
eY= *(*int32)(unsafe.Add(a,_consts[85]))
cV=m.T0[eY].(func(*base.Module,int32)int32)(m,cU)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
*_i32(a,uint32(b)+16)=cV
if cV!=0{goto L
}
f=c
g=b
h= -1
i=e
j=d
goto b
br:cs= *_i32(a,uint32(c)+8)
if cs!=0{goto bs
}
cu= *_i32(a,uint32(c)+12)
if cu==0{goto bt
}
ep= *(*int32)(unsafe.Add(a,_consts[85]))
cv=m.T0[ep].(func(*base.Module,int32)int32)(m,cu)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
*_i32(a,uint32(b)+12)=cv
if cv!=0{goto M
}
f=c
g=b
h= -1
i=e
j=d
goto b
bu:ek= *(*int32)(unsafe.Add(a,_consts[85]))
cr=m.T0[ek].(func(*base.Module,int32)int32)(m,cp)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
*_i32(a,uint32(b)+12)=cr
if cr!=0{goto K
}
f=c
g=b
h= -1
i=e
j=d
goto b
bp:cp= *_i32(a,uint32(d)+12)
if cp!=0{goto bu
}
eh= *_i32(a,uint32(d)+20)
if eh==0{goto br
}
goto K
o:aj= *_i32(a,uint32(d)+24)
if aj!=0{goto bv
}
aO=2
bw:cz= *_i32(a,uint32(c)+24)
if cz!=0{goto bx
}
cA=aO
by:ak=0
ez= *(*int32)(unsafe.Add(a,_consts[0]))
aP=m.T0[ez].(func(*base.Module,int32)int32)(m,cA)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
*_i32(a,uint32(b)+24)=aP
if aP==0{goto bz
}
cB=0
*_u8(a,uint32(aP))=uint8(cB)
aQ= *_i32(a,uint32(c)+24)
if aQ==cB{t=ak
goto p
}
eB=int32(*_u8(a,uint32(aQ)))
if eB==0{t=ak
goto p
}
Q=ak
aR=aQ
cC=e
bA:w=cC
bB:cD=int32(*_u8(a,uint32(w+aR)))
if cD==0{t=Q
goto p
}
if cD!=47{goto bC
}
cE=w+1
if Q<=w{goto bD
}
aS=Q
aT=aR
bE:eG=int32(*_u8(a,uint32(w+aT+1)))
if eG!=0{Q=aS
aR=aT
cC=cE
goto bA
}
t=aS
p:eH= *_i32(a,uint32(b)+24)
cG=0
*_u8(a,uint32(eH+t))=uint8(cG)
cH= *_i32(a,uint32(d)+24)
if cH==cG{ao=t
goto q
}
aU=int32(*_u8(a,uint32(cH)))
if aU==0{ao=t
goto q
}
if t!=0{am=t
aV=aU
goto N
}
eI= *_i32(a,uint32(c)+12)
if eI!=0{goto O
}
eJ= *_i32(a,uint32(c)+20)
if eJ!=0{goto O
}
am=0
aV=aU
N:an=0
cK=aV
bF:eN= *_i32(a,uint32(b)+24)
*_u8(a,uint32(eN+am+an))=uint8(cK)
eO= *_i32(a,uint32(d)+24)
cL=1
cM=an+cL
cN=int32(*_u8(a,uint32(eO+an+cL)))
if cN!=0{an=cM
cK=cN
goto bF
}
ao=am+cM
q:eP= *_i32(a,uint32(b)+24)
aW=0
*_u8(a,uint32(eP+ao))=uint8(aW)
u= *_i32(a,uint32(b)+24)
if u==aW{goto P
}
aX=int32(*_u8(a,uint32(u)))
if aX!=0{goto bG
}
P:goto c
bs:em= *(*int32)(unsafe.Add(a,_consts[85]))
ct=m.T0[em].(func(*base.Module,int32)int32)(m,cs)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
*_i32(a,uint32(b)+8)=ct
if ct!=0{goto o
}
f=c
g=b
h= -1
i=e
j=d
goto b
M:cw= *_i32(a,uint32(c)+16)
if cw==0{goto Q
}
er= *(*int32)(unsafe.Add(a,_consts[85]))
cx=m.T0[er].(func(*base.Module,int32)int32)(m,cw)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
*_i32(a,uint32(b)+16)=cx
if cx!=0{goto Q
}
f=c
g=b
h= -1
i=e
j=d
goto b
bt:eo= *_i32(a,uint32(c)+20)
if eo==0{goto o
}
goto M
Q:et= *_i32(a,uint32(c)+20)
*_i32(a,uint32(b)+20)=et
goto o
bv:eu=int32(*_u8(a,uint32(aj)))
if eu!=47{ex=Fn37997(m,aj)
a=m.M
aO=ex+2
goto bw
}
ev= *(*int32)(unsafe.Add(a,_consts[85]))
cy=m.T0[ev].(func(*base.Module,int32)int32)(m,aj)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
*_i32(a,uint32(b)+24)=cy
if cy!=0{goto c
}
f=c
g=b
h= -1
i=e
j=d
goto b
bx:ey=Fn37997(m,cz)
a=m.M
cA=ey+aO
goto by
bz:f=c
g=b
h= -1
i=ak
j=d
goto b
bC:w=w+1
goto bB
bD:al=Q
bH:eC= *_i32(a,uint32(b)+24)
eD= *_i32(a,uint32(c)+24)
eE=int32(*_u8(a,uint32(eD+al)))
*_u8(a,uint32(eC+al))=uint8(eE)
cF=al+1
if w+1!=cF{al=cF
goto bH
}
eF= *_i32(a,uint32(c)+24)
aS=cE
aT=eF
goto bE
O:eK= *_i32(a,uint32(b)+24)
eL=47
*_u8(a,uint32(eK))=uint8(eL)
cI=1
eM= *_i32(a,uint32(d)+24)
cJ=int32(*_u8(a,uint32(eM)))
if cJ==0{ao=cI
goto q
}
am=cI
aV=cJ
goto N
bG:if aX==47{goto bI
}
ap=u
aY=aX
bJ:if aY&255==0{U=ap
goto j
}
x=ap
o=ap
aq=aY
A=aW
R:switch aq&255-46{case 0:goto bK
case 1:goto bL
default:}
S:a1=A+1
bM:B=x
R=o+1
a2=aq
bN:cR=a2&255
if cR!=0{goto bO
}
S=B
T=R-1
au=a1
r:cT=int32(*_u8(a,uint32(T)))
if cT!=0{x=S
o=T
aq=cT
A=au
goto R
}
U=S
j:eX=0
*_u8(a,uint32(U))=uint8(eX)
goto P
bI:eQ=47
*_u8(a,uint32(u))=uint8(eQ)
eR=int32(*_u8(a,uint32(u)+1))
ap=u+1
aY=eR
goto bJ
bK:cO=int32(*_u8(a,uint32(o)+1))
switch cO-46{case 0:goto bP
case 1:cQ=2
goto T
default:}
if cO==0{U=x
goto j
}
goto S
bL:eS=int32(*_u8(a,uint32(o)+1))
o=o+1
aq=eS
goto R
T:S=x
T=o+cQ
au=A
goto r
bP:ar=int32(*_u8(a,uint32(o)+2))
if ar!=0{goto bQ
}
cP=0
bR:if cP!=0{goto S
}
if 0<A{goto bS
}
eU=int32(*_u8(a,uint32(x)))
if eU!=47{a1=A
goto bM
}
if ar==0{U=x
goto j
}
cQ=3
goto T
bQ:cP=base.B2i32(ar!=47)
goto bR
bS:aZ=x-1
if uint32(aZ)<=uint32(u){at=aZ
goto U
}
a0=aZ
bT:as=a0-1
eT=int32(*_u8(a,uint32(as)))
if eT==47{at=a0
goto U
}
if uint32(u)<uint32(as){a0=as
goto bT
}
at=as
U:if ar==0{U=at
goto j
}
S=at
T=o+3
au=A-1
goto r
bU:eW=47
*_u8(a,uint32(B))=uint8(eW)
S=B+1
T=R
au=a1
goto r
bO:if cR==47{goto bU
}
*_u8(a,uint32(B))=uint8(a2)
cS=1
eV=int32(*_u8(a,uint32(R)))
B=B+cS
R=R+cS
a2=eV
goto bN
L:e0= *_i32(a,uint32(d)+20)
*_i32(a,uint32(b)+20)=e0
goto bq
bg:cZ=0
goto bh
ac:Fn15450(m,a4)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
goto t
goto t
}
func Fn16325(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,aL,aM,aN,h,aO,aP,aQ,aR,aS,aT,aU,P,aV,A,aW int32
var aX,aY,Q,aZ,a0,a1,a2,a3,a4,R,a5,a6,a7,a8,S,a9 int32
var ba,bb,bc,bd,T,U,be,bf,bg,B,bh,V,bi,bj,bk,C int32
var bl,bm,bn,W,bo,bp,bq,br,q,X,D,bs,bt,bu,u,E int32
var bv,bw,bx,Y,by,bz,F,bA,Z,p,bB,aa,bC,bD,bE,bF int32
var G,bG,ab,ac,bH,H,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR int32
var bS,bT,bU,bV,bW,bX,ad,bY,ae,bZ,i,b0,b1,b2,af,ag int32
var b3,v,I,b4,r,ah,b5,b6,ai,aj,b7,s,b8,w,ak,J int32
var al,b9,K,am,ca,x,an,cb,ao,y,j,ap,d,cc,cd,ce int32
var cf,cg,aq,ch,ci,cj,ck,cl,k,cm,ar,as,cn,co,cp,cq int32
var cr,g,cs,at,e,ct,cu,cv,cw,cx,au,cy,cz,cA,cB,cC int32
var l,av,cD,cE,aw,cF,cG,ax,ay,cH,L,n,az,f,cI,cJ int32
var cK,cL,cM,aA,cN,cO,cP,cQ,cR,o,cS,cT,cU,cV,cW,cX int32
var cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,z,db,dc int32
var aB,aC,aD,dd,t,de,df,dg,dh,di,dj,dk,dl,dm,dn,do int32
var dp,aE,dq,aF,dr,aG,ds,aH,dt,du,N,aI,dv,dw,O,aJ int32
var dx,aK,dy,dz,dA,b int32
_=bE
c=0
aL=m.G0
aM=m.G4
if aL-aM<65536{goto o
}
aN=m.G0
h=aN-16
m.G0=h
if l0!=0{goto p
}
q:b=c
a:m.G0=h+16
return b
o:base.Wasm_trap_unreachable()
for{}
r: *_i32(a,uint32(h)+12)=0
switch l1-3{case 0:goto s
case 1:goto t
default:b=c
goto a
case 3:goto u
case 7:goto v
case 8:goto w
case 9:goto x
case 10:goto y
case 13:goto z
case 52:goto A
case 54:goto B
case 62:goto C
case 63:goto D
case 64:goto E
case 65:goto F
case 66:goto G
case 67:goto H
case 68:goto I
case 85:goto J
case 86:goto K
case 87:goto L
case 88:goto M
case 89:goto N
case 90:goto O
case 94:goto P
case 95:goto Q
case 98:goto R
case 99:goto S
case 100:goto T
case 101:goto U
case 102:goto V
case 103:goto W
case 104:goto X
case 105:goto Y
case 106:goto Z
case 108:goto aa
case 112:goto ab
case 113:goto ac
case 114:goto ad
case 115:goto ae
case 124:goto af
case 129:goto ag
case 130:goto ah
case 131:goto ai
case 132:goto aj
case 134:goto ak
case 135:goto al
case 137:goto am
case 138:goto an
case 139:goto ao
case 140:goto ap
}
p:aO= *_i32(a,uint32(l0))
if aO==0{goto r
}
goto q
c:b=1
goto a
z: *_i32(a,uint32(l0)+948)=l3
goto c
aj:if l3!=0{goto aq
}
ar:dA= *_i32(a,uint32(l0)+2164)
b=dA
goto a
aa:aK= *_i32(a,uint32(l0)+2152)
if aK==0{b=c
goto a
}
*_i32(a,uint32(l3))=aK
dy= *_i32(a,uint32(l0)+2148)
b=dy
goto a
ah:dw= *_i32(a,uint32(l0)+1896)
if dw==0{b=c
goto a
}
O= *_i32(a,uint32(l0)+612)
if O==0{b=c
goto a
}
aJ= *_i32(a,uint32(O)+20)
*_i32(a,uint32(O)+20)=aJ+1
if base.B2i32(0<aJ)==0{b=c
goto a
}
dx= *_i32(a,uint32(l0)+612)
*_i32(a,uint32(l3))=dx
goto c
Z:du= *_i32(a,uint32(l0)+1896)
if du==0{b=c
goto a
}
N= *_i32(a,uint32(l0)+932)
if N==0{b=c
goto a
}
aI= *_i32(a,uint32(N)+20)
*_i32(a,uint32(N)+20)=aI+1
if base.B2i32(0<aI)==0{b=c
goto a
}
dv= *_i32(a,uint32(l0)+932)
*_i32(a,uint32(l3))=dv
goto c
ag:aH= *_i32(a,uint32(l0)+716)
if aH==0{b=c
goto a
}
dt= *_i32(a,uint32(aH)+12)
*_i32(a,uint32(l3))=dt
goto c
am:if l3==0{b=c
goto a
}
aG= *_i32(a,uint32(l0)+716)
if aG==0{b=c
goto a
}
ds= *_i32(a,uint32(aG))
*_i32(a,uint32(l3))=ds
goto c
Y:aF= *_i32(a,uint32(l0)+740)
if aF==0{b=c
goto a
}
dr= *_i32(a,uint32(aF)+12)
*_i32(a,uint32(l3))=dr
goto c
an:if l3==0{b=c
goto a
}
aE= *_i32(a,uint32(l0)+740)
if aE==0{b=c
goto a
}
dq= *_i32(a,uint32(aE))
*_i32(a,uint32(l3))=dq
goto c
al:do= *_i32(a,uint32(l0)+1784)
dp= *_i32(a,uint32(do+60))
*_i32(a,uint32(l3))=dp
b=1
goto a
ak:dm= *_i32(a,uint32(l0)+1784)
dn= *_i32(a,uint32(dm+64))
*_i32(a,uint32(l3))=dn
b=1
goto a
X:dj= *_i32(a,uint32(l0)+1784)
dk=Fn16381(m,dj,l3,1,l2)
a=m.M
dl=m.ExcPending
if dl!=0{goto b
}
b=dk
goto a
W:dg= *_i32(a,uint32(l0)+1784)
dh=Fn16381(m,dg,l3,0,l2)
a=m.M
di=m.ExcPending
if di!=0{goto b
}
b=dh
goto a
V:de=Fn16380(m,l0,0,l2)
a=m.M
df=m.ExcPending
if df!=0{goto b
}
b=de
goto a
U:da= *_i32(a,uint32(l0)+60)
if da==0{b=c
goto a
}
z= *_i32(a,uint32(l0)+1784)
db= *_i32(a,uint32(z)+28)
Fn18829(m,db,9134262,5049)
a=m.M
dc=m.ExcPending
if dc!=0{goto b
}
*_i64(a,uint32(z)+28)=0
aB=1
if l3==0{t=aB
goto g
}
if l2==0{t=aB
goto g
}
aC=0
if 255<uint32(l2){t=aC
goto g
}
aD=Fn18843(m,l3,l2,9134262,5056)
a=m.M
dd=m.ExcPending
if dd!=0{goto b
}
*_i32(a,uint32(z)+28)=aD
if aD==0{t=aC
goto g
}
*_i32(a,uint32(z)+32)=l2
t=1
g:b=t
goto a
T:c6= *_i32(a,uint32(l0)+60)
if c6!=0{b=c
goto a
}
c7= *_i32(a,uint32(l0)+644)
if c7==0{b=c
goto a
}
if l3!=0{goto as
}
at:c9= *_i32(a,uint32(l0)+652)
b=c9
goto a
S:c2= *_i32(a,uint32(l0)+4)
c3= *_i32(a,uint32(l0)+1784)
c4=Fn16629(m,c2,c3,l3,1)
a=m.M
c5=m.ExcPending
if c5!=0{goto b
}
b=c4
goto a
R:cZ= *_i32(a,uint32(l0)+1784)
c0=Fn16632(m,cZ,l3,l2,1)
a=m.M
c1=m.ExcPending
if c1!=0{goto b
}
b=c0
goto a
Q:cV= *_i32(a,uint32(l0)+4)
cW= *_i32(a,uint32(l0)+1784)
cX=Fn16629(m,cV,cW,l3,0)
a=m.M
cY=m.ExcPending
if cY!=0{goto b
}
b=cX
goto a
P:cS= *_i32(a,uint32(l0)+1784)
cT=Fn16632(m,cS,l3,l2,0)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
b=cT
goto a
ai:av= *_i32(a,uint32(l0)+12)
cD= *_i32(a,uint32(av)+116)
cE=int32(*_u8(a,uint32(cD)+40))
if cE&8!=0{goto h
}
aw= *_i32(a,uint32(av))
if aw<772{goto h
}
if aw==65536{goto h
}
cF=int32(*_u8(a,uint32(l0)+929))
if cF==0{goto h
}
cG=int32(*_u16(a,uint32(l0)+930))
L=cG
j:n=L&65535
az=0
if n==az{goto au
}
f=az
av:cI=int32(*_u16(a,uint32(f)+uint32(_consts[86])))
if n!=cI{goto aw
}
cN= *_i32(a,uint32(f)+uint32(_consts[87]))
o=cN
d:b=o
goto a
O:g=Fn16599(m,l0,l2,2)
a=m.M
cs=m.ExcPending
if cs!=0{goto b
}
if l2== -1{b=g
goto a
}
at=0
if g==at{goto ax
}
e=at
ay:ct=int32(*_u16(a,uint32(e)+uint32(_consts[86])))
if g!=ct{goto az
}
cy= *_i32(a,uint32(e)+uint32(_consts[87]))
l=cy
e:b=l
goto a
N:cp= *_i32(a,uint32(l0)+4)
cq=Fn16601(m,cp,l0+2160,l0+2156,l0+2176,l0+2172,l0+2184,l0+2180,l3)
a=m.M
cr=m.ExcPending
if cr!=0{goto b
}
b=cq
goto a
M:cn=Fn16600(m,l0+2160,l0+2156,l0+2176,l0+2172,l0+2184,l0+2180,l3,l2)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
b=cn
goto a
L:b7= *_i32(a,uint32(l0)+1896)
if b7==0{b=c
goto a
}
s= *_i32(a,uint32(l0)+2164)
if l3==0{b=s
goto a
}
if s==0{b=s
goto a
}
b8= *_i32(a,uint32(l0)+2168)
w=b8
ak=s
J=l3
aA:al= *_i32(a,uint32(l0)+4)
b9=int32(*_u16(a,uint32(w)))
K=0
am= *_i32(a,uint32(al)+980)
if am==K{y=K
goto k
}
ca= *_i32(a,uint32(al)+976)
x=ca
an=am
aB:cb=int32(*_u16(a,uint32(x+16)))
if b9!=cb{goto aC
}
y=x
k:if y!=0{goto aD
}
cm=int32(*_u16(a,uint32(w)))
ar=cm|16777216
aE: *_i32(a,uint32(J))=ar
as=ak-1
if as!=0{w=w+2
ak=as
J=J+4
goto aA
}
b=s
goto a
ad:if l2==3{goto aF
}
i= *_i32(a,uint32(l0)+1784)
if i==0{goto i
}
switch l2-1{case 0:goto aG
case 1:goto aH
default:}
i:aj=0
aI:b=aj
goto a
ac:bU= *_i32(a,uint32(l0)+1784)
bV=Fn16363(m,bU,l3)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
b=bV
goto a
ab:bR= *_i32(a,uint32(l0)+1784)
bS= *_i32(a,uint32(bR))
bT= *_i32(a,uint32(bS)+8)
*_i32(a,uint32(l3))=bT
goto c
K:if l2!=0{goto aJ
}
bP=Fn16361(m,l0,0,l3)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
b=bP
goto a
J:if l2!=0{goto aK
}
bL=Fn16359(m,l0,0,l3)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
b=bL
goto a
ap:ac= *_i32(a,uint32(l0)+2120)
if ac!=0{goto aL
}
aM:H= *_i32(a,uint32(l0)+2128)
if H!=0{goto aN
}
aO:Fn19451(m,H,10557)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
*_i32(a,uint32(l0)+2128)=l3
goto c
ao:G= *_i32(a,uint32(l0)+2128)
*_i32(a,uint32(l3))=G
if G==0{goto aP
}
bG= *_i32(a,uint32(G))
ab=bG
aQ:b=ab
goto a
I:by= *_i32(a,uint32(l0)+2120)
Fn18829(m,by,9134262,4116)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
*_i64(a,uint32(l0)+2120)=0
F= *_i32(a,uint32(l0)+2128)
if F!=0{goto aR
}
aS:Fn19451(m,F,10557)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
Z=0
*_i32(a,uint32(l0)+2128)=Z
if l3==Z{goto c
}
p=Fn19436(m,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
if p!=0{goto aT
}
aU:if p!=0{goto aV
}
aW: *_i32(a,uint32(l0)+2128)=p
if p==0{b=c
goto a
}
*_i32(a,uint32(h)+12)=l3
aa=Fn19086(m,h+12,l2)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
if aa!=0{goto aX
}
aY: *_i32(a,uint32(l0)+2124)=l2
*_i32(a,uint32(l0)+2120)=l3
goto c
H:q=0
*_i32(a,uint32(l3))=q
X= -1
D= *_i32(a,uint32(l0)+2128)
if D==q{u=q
goto l
}
bs= *_i32(a,uint32(D))
if bs<=q{u=q
goto l
}
bt= *_i32(a,uint32(D)+4)
bu= *_i32(a,uint32(bt+0))
u=bu
l:if u==0{b=X
goto a
}
E=Fn19087(m,u,h+12)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
if E<=0{b=X
goto a
}
bw= *_i32(a,uint32(l0)+2120)
Fn18829(m,bw,9134262,4099)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
Y= *_i32(a,uint32(h)+12)
*_i32(a,uint32(l0)+2120)=Y
*_i32(a,uint32(l0)+2124)=E
*_i32(a,uint32(l3))=Y
b=E
goto a
G: *_i32(a,uint32(l0)+2112)=l3
goto c
F:br= *_i32(a,uint32(l0)+2112)
*_i32(a,uint32(l3))=br
goto c
E: *_i32(a,uint32(l0)+2116)=l3
goto c
D:bq= *_i32(a,uint32(l0)+2116)
*_i32(a,uint32(l3))=bq
goto c
C: *_i32(a,uint32(l0)+2096)=l2
goto c
af:bp= *_i32(a,uint32(l0)+2096)
b=bp
goto a
B: *_i32(a,uint32(l0)+2088)=l3
goto c
A:if l2==0{goto aZ
}
Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
Fn17929(m,9134262,4050,8785787)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
W=0
Fn17930(m,20,320,W,W)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
b=c
goto a
t:if l3==0{goto a0
}
ba=Fn16658(m,l0+2160,l0+2156,l0+2176,l0+2172,l0+2184,l0+2180,l3)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
b=ba
goto a
ae:a6= *_i32(a,uint32(l0)+1784)
*_i32(a,uint32(a6)+12)=l2
goto c
u:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
Fn17929(m,9134262,4000,8785787)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
R=0
Fn17930(m,20,786689,R,R)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
b=c
goto a
s:if l3==0{goto a1
}
A=Fn16657(m,l3)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if A==0{goto a2
}
a0=Fn16509(m,l0,A)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if a0!=0{goto c
}
Fn18570(m,A)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
b=c
goto a
y:aS= *_i32(a,uint32(l0)+224)
b=aS
goto a
x:aR= *_i32(a,uint32(l0)+324)
b=aR
goto a
w:aQ= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(l0)+328)=0
b=aQ
goto a
v:aP= *_i32(a,uint32(l0)+328)
b=aP
goto a
a1:Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
Fn17929(m,9134262,3985,8785787)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
P=0
Fn17930(m,20,786690,P,P)
a=m.M
aV=m.ExcPending
if aV==0{b=c
goto a
}
b:return 0
a2:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
Fn17929(m,9134262,3990,8785787)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
Q=0
Fn17930(m,20,524293,Q,Q)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
b=c
goto a
a0:Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
Fn17929(m,9134262,4010,8785787)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
S=0
Fn17930(m,20,786690,S,S)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
b=c
goto a
aZ:bc= *_i32(a,uint32(l0)+2092)
Fn18829(m,bc,9134262,4034)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
T=0
*_i32(a,uint32(l0)+2092)=T
U=1
if l3==T{b=U
goto a
}
be=Fn37997(m,l3)
a=m.M
if uint32(be-256)<=4294967040{goto a3
}
V=Fn18840(m,l3,9134262,4045)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
*_i32(a,uint32(l0)+2092)=V
if V!=0{b=U
goto a
}
Fn17928(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
Fn17929(m,9134262,4046,8785787)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
C=0
Fn17930(m,20,786691,C,C)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
b=C
goto a
a3:Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
Fn17929(m,9134262,4042,8785787)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
B=0
Fn17930(m,20,319,B,B)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
b=B
goto a
aR: *_i32(a,uint32(F)+24)=10556
goto aS
aT: *_i32(a,uint32(p)+20)=10558
goto aU
aV: *_i32(a,uint32(p)+24)=10556
goto aW
aX:bD= *_i32(a,uint32(l0)+2128)
bE=Fn19448(m,bD,aa)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
goto aY
aP:ab= -1
goto aQ
aL:Fn18829(m,ac,9134262,4156)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
*_i64(a,uint32(l0)+2120)=0
goto aM
aN: *_i32(a,uint32(H)+24)=10556
goto aO
aK:bJ=Fn16360(m,l0,0,l3)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
b=bJ
goto a
aJ:bN=Fn16362(m,l0,0,l3)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
b=bN
goto a
aF:bX= *_i32(a,uint32(l0)+60)
if bX==0{b=c
goto a
}
ad= *_i32(a,uint32(l0)+608)
if ad==0{b=c
goto a
}
bY=int32(*_u8(a,uint32(ad)+20))
if bY&68!=0{goto a4
}
ae= *_i32(a,uint32(l0)+720)
if ae==0{b=c
goto a
}
bZ= *_i32(a,uint32(l0)+1784)
*_i32(a,uint32(bZ))=ae
goto c
a4:b=2
goto a
m:if uint32(I)<=uint32(v){goto i
}
b4= *_i32(a,uint32(i)+20)
r=b4+v*20
ah=I-v
a5:b5= *_i32(a,uint32(r))
if b5==0{goto n
}
b6= *_i32(a,uint32(r+4))
if b6==0{goto n
}
*_i32(a,uint32(i))=r
aj=1
goto aI
aG:b3= *_i32(a,uint32(i)+24)
v=0
I=b3
goto m
aH:b0= *_i32(a,uint32(i))
b1= *_i32(a,uint32(i)+20)
b2=base.I32_div_s(b0-b1,int32(20))
af=b2+1
ag= *_i32(a,uint32(i)+24)
if uint32(af)<uint32(ag){v=af
I=ag
goto m
}
goto i
n:ai=ah-1
if ai!=0{r=r+20
ah=ai
goto a5
}
goto i
aC:ao=an-1
if ao!=0{x=x+40
an=ao
goto aB
}
y=K
goto k
aD:j=int32(*_u16(a,uint32(y)+16))
ap=0
if j==ap{goto a6
}
d=ap
a7:cc=int32(*_u16(a,uint32(d)+uint32(_consts[86])))
if j!=cc{goto a8
}
ch= *_i32(a,uint32(d)+uint32(_consts[87]))
k=ch
f:ar=k
goto aE
a6:k=0
goto f
a9:k=j|16777216
goto f
ba:cl= *_i32(a,uint32(d)+uint32(_consts[88]))
k=cl
goto f
bb:ck= *_i32(a,uint32(d)+uint32(_consts[89]))
k=ck
goto f
bc:cj= *_i32(a,uint32(d)+uint32(_consts[90]))
k=cj
goto f
bd:ci= *_i32(a,uint32(d)+uint32(_consts[91]))
k=ci
goto f
a8:cd=int32(*_u16(a,uint32(d)+uint32(_consts[92])))
if cd==j{goto ba
}
ce=int32(*_u16(a,uint32(d)+uint32(_consts[93])))
if ce==j{goto bb
}
cf=int32(*_u16(a,uint32(d)+uint32(_consts[94])))
if cf==j{goto bc
}
cg=int32(*_u16(a,uint32(d)+uint32(_consts[95])))
if cg==j{goto bd
}
aq=d+40
if aq!=360{d=aq
goto a7
}
goto a9
ax:l=0
goto e
be:l=g|16777216
goto e
bf:cC= *_i32(a,uint32(e)+uint32(_consts[88]))
l=cC
goto e
bg:cB= *_i32(a,uint32(e)+uint32(_consts[89]))
l=cB
goto e
bh:cA= *_i32(a,uint32(e)+uint32(_consts[90]))
l=cA
goto e
bi:cz= *_i32(a,uint32(e)+uint32(_consts[91]))
l=cz
goto e
az:cu=int32(*_u16(a,uint32(e)+uint32(_consts[92])))
if cu==g{goto bf
}
cv=int32(*_u16(a,uint32(e)+uint32(_consts[93])))
if cv==g{goto bg
}
cw=int32(*_u16(a,uint32(e)+uint32(_consts[94])))
if cw==g{goto bh
}
cx=int32(*_u16(a,uint32(e)+uint32(_consts[95])))
if cx==g{goto bi
}
au=e+40
if au!=360{e=au
goto ay
}
goto be
h:ax=0
ay= *_i32(a,uint32(l0)+1896)
if ay==ax{L=ax
goto j
}
cH= *_i32(a,uint32(ay)+724)
L=cH
goto j
au:o=0
goto d
bj:o=n|16777216
goto d
bk:cR= *_i32(a,uint32(f)+uint32(_consts[88]))
o=cR
goto d
bl:cQ= *_i32(a,uint32(f)+uint32(_consts[89]))
o=cQ
goto d
bm:cP= *_i32(a,uint32(f)+uint32(_consts[90]))
o=cP
goto d
bn:cO= *_i32(a,uint32(f)+uint32(_consts[91]))
o=cO
goto d
aw:cJ=int32(*_u16(a,uint32(f)+uint32(_consts[92])))
if cJ==n{goto bk
}
cK=int32(*_u16(a,uint32(f)+uint32(_consts[93])))
if cK==n{goto bl
}
cL=int32(*_u16(a,uint32(f)+uint32(_consts[94])))
if cL==n{goto bm
}
cM=int32(*_u16(a,uint32(f)+uint32(_consts[95])))
if cM==n{goto bn
}
aA=f+40
if aA!=360{f=aA
goto av
}
goto bj
as:c8= *_i32(a,uint32(l0)+648)
*_i32(a,uint32(l3))=c8
goto at
aq:dz= *_i32(a,uint32(l0)+2168)
*_i32(a,uint32(l3))=dz
goto ar
}
func Fn18330(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aB,b,i,t,j,k,u,h int32
var aC,aD,v,d,aE,aF,w,c,aG,aH,x,y,aI,aJ,z,aK int64
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,l,aU,aV,n,aW,aX,o int64
var aY,aZ,p,a0,a1,A,a2,a3,q,a4,a5,r,a6,a7,B,C int64
var D,E,F,G,H,a8,a9,e,I,ba,bb,J,bc,bd,K,L int64
var be,bf,s,N,bg,bh,O,bi,bj,bk,bl,bm,bn,P,Q,R int64
var bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,S,bC int64
var bD,T,U,V,W,X,Y,Z,aa,bE,f,ab,g,bF,ac,ad int64
var bG,ae,af,bH,ag,bI,ah,ai,bJ,aj,ak,bK,al,am,an,ao int64
var bL,ap,aq,ar,bM,bN,bO,bP,bQ,bR,bS,as,bT,at,au,av int64
var aw,ax,ay,az,aA int64
aB=m.G0
b=aB-256
m.G0=b
i= -64
Fn18315(m,b-i,l1)
a=m.M
t=192
j=b+t
Fn18315(m,j,l1-i)
a=m.M
aC= *_i64(a,uint32(b)+248)
aD= *_i64(a,uint32(b)+120)
v=aC+aD
d=72057594037927935
aE= *_i64(a,uint32(b)+240)
aF= *_i64(a,uint32(b)+112)
w=aE+aF
c=56
*_i64(a,uint32(b)+56)=v&d+int64(uint64(w)>>(uint(c)%64))
aG= *_i64(a,uint32(b)+232)
aH= *_i64(a,uint32(b)+104)
x=aG+aH
*_i64(a,uint32(b)+48)=w&d+int64(uint64(x)>>(uint(c)%64))
y=int64(uint64(v)>>(uint(c)%64))
aI= *_i64(a,uint32(b)+224)
aJ= *_i64(a,uint32(b)+96)
z=y+(aI+aJ)
*_i64(a,uint32(b)+40)=x&d+int64(uint64(z)>>(uint(c)%64))
aK= *_i64(a,uint32(b)+192)
aL= *_i64(a,uint32(b)+64)
aM= *_i64(a,uint32(b)+200)
aN= *_i64(a,uint32(b)+72)
aO= *_i64(a,uint32(b)+208)
aP= *_i64(a,uint32(b)+80)
aQ= *_i64(a,uint32(b)+216)
aR= *_i64(a,uint32(b)+88)
aS= *_i64(a,uint32(l1))
aT= *_i64(a,uint32(l1)+64)
l=aS+aT
*_i64(a,uint32(l0)+192)=l
aU= *_i64(a,uint32(l1)+8)
aV= *_i64(a,uint32(l1)+72)
n=aU+aV
*_i64(a,uint32(l0)+200)=n
aW= *_i64(a,uint32(l1)+16)
aX= *_i64(a,uint32(l1)+80)
o=aW+aX
*_i64(a,uint32(l0)+208)=o
aY= *_i64(a,uint32(l1)+24)
aZ= *_i64(a,uint32(l1)+88)
p=aY+aZ
*_i64(a,uint32(l0)+216)=p
a0= *_i64(a,uint32(l1)+32)
a1= *_i64(a,uint32(l1)+96)
A=a0+a1
*_i64(a,uint32(l0)+224)=A
a2= *_i64(a,uint32(l1)+40)
a3= *_i64(a,uint32(l1)+104)
q=a2+a3
*_i64(a,uint32(l0)+232)=q
a4= *_i64(a,uint32(l1)+48)
a5= *_i64(a,uint32(l1)+112)
r=a4+a5
*_i64(a,uint32(l0)+240)=r
a6= *_i64(a,uint32(l1)+56)
a7= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(l0)+240)=r&d+int64(uint64(q)>>(uint(c)%64))
*_i64(a,uint32(l0)+216)=p&d+int64(uint64(o)>>(uint(c)%64))
*_i64(a,uint32(l0)+208)=o&d+int64(uint64(n)>>(uint(c)%64))
*_i64(a,uint32(l0)+200)=n&d+int64(uint64(l)>>(uint(c)%64))
B=a6+a7
C=int64(uint64(B)>>(uint(c)%64))
*_i64(a,uint32(l0)+192)=l&d+C
*_i64(a,uint32(l0)+248)=B&d+int64(uint64(r)>>(uint(c)%64))
D=C+A
*_i64(a,uint32(l0)+232)=q&d+int64(uint64(D)>>(uint(c)%64))
*_i64(a,uint32(l0)+224)=D&d+int64(uint64(p)>>(uint(c)%64))
E=aQ+aR
F=aO+aP
*_i64(a,uint32(b)+24)=E&d+int64(uint64(F)>>(uint(c)%64))
*_i64(a,uint32(b)+32)=z&d+int64(uint64(E)>>(uint(c)%64))
G=aM+aN
*_i64(a,uint32(b)+16)=F&d+int64(uint64(G)>>(uint(c)%64))
H=aK+aL
*_i64(a,uint32(b)+8)=G&d+int64(uint64(H)>>(uint(c)%64))
*_i64(a,uint32(b))=H&d+y
k=128
u=b+k
h=l0+t
Fn18315(m,u,h)
a=m.M
a8= *_i64(a,uint32(b)+184)
a9= *_i64(a,uint32(b)+56)
e=144115188075855870
I=a8-a9+e
ba= *_i64(a,uint32(b)+176)
bb= *_i64(a,uint32(b)+48)
J=ba-bb+e
*_i64(a,uint32(b)+184)=I&d+int64(uint64(J)>>(uint(c)%64))
bc= *_i64(a,uint32(b)+168)
bd= *_i64(a,uint32(b)+40)
K=bc-bd+e
*_i64(a,uint32(b)+176)=J&d+int64(uint64(K)>>(uint(c)%64))
L=int64(uint64(I)>>(uint(c)%64))
be= *_i64(a,uint32(b)+160)
bf= *_i64(a,uint32(b)+32)
s=144115188075855868
N=L+(be-bf)+s
*_i64(a,uint32(b)+168)=K&d+int64(uint64(N)>>(uint(c)%64))
bg= *_i64(a,uint32(b)+152)
bh= *_i64(a,uint32(b)+24)
O=bg-bh+e
*_i64(a,uint32(b)+160)=N&d+int64(uint64(O)>>(uint(c)%64))
bi= *_i64(a,uint32(b))
bj= *_i64(a,uint32(b)+128)
bk= *_i64(a,uint32(b)+8)
bl= *_i64(a,uint32(b)+136)
bm= *_i64(a,uint32(b)+144)
bn= *_i64(a,uint32(b)+16)
P=bm-bn+e
*_i64(a,uint32(b)+152)=O&d+int64(uint64(P)>>(uint(c)%64))
Q=bl-bk+e
*_i64(a,uint32(b)+144)=P&d+int64(uint64(Q)>>(uint(c)%64))
R=bj-bi+e
*_i64(a,uint32(b)+136)=Q&d+int64(uint64(R)>>(uint(c)%64))
*_i64(a,uint32(b)+128)=L+R&d
bo= *_i64(a,uint32(b)+64)
bp= *_i64(a,uint32(b)+192)
bq= *_i64(a,uint32(b)+72)
br= *_i64(a,uint32(b)+200)
bs= *_i64(a,uint32(b)+80)
bt= *_i64(a,uint32(b)+208)
bu= *_i64(a,uint32(b)+88)
bv= *_i64(a,uint32(b)+216)
bw= *_i64(a,uint32(b)+96)
bx= *_i64(a,uint32(b)+224)
by= *_i64(a,uint32(b)+104)
bz= *_i64(a,uint32(b)+232)
bA= *_i64(a,uint32(b)+248)
bB= *_i64(a,uint32(b)+120)
S=bA-bB+e
bC= *_i64(a,uint32(b)+240)
bD= *_i64(a,uint32(b)+112)
T=bC-bD+e
*_i64(a,uint32(l0)+248)=S&d+int64(uint64(T)>>(uint(c)%64))
U=bz-by+e
*_i64(a,uint32(l0)+240)=T&d+int64(uint64(U)>>(uint(c)%64))
V=int64(uint64(S)>>(uint(c)%64))
W=bx-bw+V+s
*_i64(a,uint32(l0)+232)=U&d+int64(uint64(W)>>(uint(c)%64))
X=bv-bu+e
*_i64(a,uint32(l0)+224)=W&d+int64(uint64(X)>>(uint(c)%64))
Y=bt-bs+e
*_i64(a,uint32(l0)+216)=X&d+int64(uint64(Y)>>(uint(c)%64))
Z=br-bq+e
*_i64(a,uint32(l0)+208)=Y&d+int64(uint64(Z)>>(uint(c)%64))
aa=bp-bo+e
*_i64(a,uint32(l0)+200)=Z&d+int64(uint64(aa)>>(uint(c)%64))
*_i64(a,uint32(l0)+192)=V+aa&d
Fn18315(m,l0,l1+k)
a=m.M
bE= *_i64(a,uint32(l0)+56)
f=1
ab=bE<<(uint(f)%64)
g=72057594037927934
bF= *_i64(a,uint32(l0)+48)
ac=bF<<(uint(f)%64)
ad=ab&g+int64(uint64(ac)>>(uint(c)%64))
*_i64(a,uint32(l0)+184)=ad
bG= *_i64(a,uint32(l0)+40)
ae=bG<<(uint(f)%64)
af=ac&g+int64(uint64(ae)>>(uint(c)%64))
*_i64(a,uint32(l0)+176)=af
bH= *_i64(a,uint32(l0)+24)
ag=bH<<(uint(f)%64)
bI= *_i64(a,uint32(l0)+16)
ah=bI<<(uint(f)%64)
ai=ag&g+int64(uint64(ah)>>(uint(c)%64))
*_i64(a,uint32(l0)+152)=ai
bJ= *_i64(a,uint32(l0)+8)
aj=bJ<<(uint(f)%64)
ak=ah&g+int64(uint64(aj)>>(uint(c)%64))
*_i64(a,uint32(l0)+144)=ak
bK= *_i64(a,uint32(l0))
al=bK<<(uint(f)%64)
am=aj&g+int64(uint64(al)>>(uint(c)%64))
*_i64(a,uint32(l0)+136)=am
an=int64(uint64(ab)>>(uint(c)%64))
ao=an+al&g
*_i64(a,uint32(l0)+128)=ao
bL= *_i64(a,uint32(l0)+32)
ap=bL<<(uint(f)%64)+an
aq=ae&g+int64(uint64(ap)>>(uint(c)%64))
*_i64(a,uint32(l0)+168)=aq
ar=ap&d+int64(uint64(ag)>>(uint(c)%64))
*_i64(a,uint32(l0)+160)=ar
bM= *_i64(a,uint32(l0)+224)
bN= *_i64(a,uint32(l0)+232)
bO= *_i64(a,uint32(l0)+192)
bP= *_i64(a,uint32(l0)+200)
bQ= *_i64(a,uint32(l0)+216)
bR= *_i64(a,uint32(l0)+208)
bS= *_i64(a,uint32(l0)+248)
as=ad-bS+e
bT= *_i64(a,uint32(l0)+240)
at=af-bT+e
*_i64(a,uint32(b)+248)=as&d+int64(uint64(at)>>(uint(c)%64))
au=ai-bQ+e
av=ak-bR+e
*_i64(a,uint32(b)+216)=au&d+int64(uint64(av)>>(uint(c)%64))
aw=am-bP+e
*_i64(a,uint32(b)+208)=av&d+int64(uint64(aw)>>(uint(c)%64))
ax=ao-bO+e
*_i64(a,uint32(b)+200)=aw&d+int64(uint64(ax)>>(uint(c)%64))
ay=int64(uint64(as)>>(uint(c)%64))
*_i64(a,uint32(b)+192)=ay+ax&d
az=aq-bN+e
*_i64(a,uint32(b)+240)=at&d+int64(uint64(az)>>(uint(c)%64))
aA=ar-bM+ay+s
*_i64(a,uint32(b)+232)=az&d+int64(uint64(aA)>>(uint(c)%64))
*_i64(a,uint32(b)+224)=aA&d+int64(uint64(au)>>(uint(c)%64))
Fn18313(m,l0,j,u)
a=m.M
Fn18313(m,l0+k,h,j)
a=m.M
Fn18313(m,l0-i,h,b)
a=m.M
if l2==0{Fn18313(m,h,b+128,b)
a=m.M
}else{}
m.G0=b+256
return
}
func Fn19698(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aN,b,w,aO,aP,aQ,aR,x,aS,aT,aU,aV,aW,W,aX,X int32
var aY,aZ,a0,Y,a1,a2,a3,a4,a5,a6,a7,a8,a9,y,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,z,bj,bk,bl,bm,bn,n,bo,d int32
var A,B,bp,C,Z,aa,D,e,E,j,ab,F,ac,ad,o,p int32
var ae,af,bq,q,br,bs,bt,bu,bv,ag,bw,bx,by,G,bz,bA int32
var bB,bC,bD,ah,ai,bE,bF,bG,bH,aj,ak,bI,H,bJ,bK,al int32
var bL,bM,bN,am,an,I,f,J,k,ao,K,ap,aq,r,s,ar int32
var as,bO,g,bP,at,h,bQ,bR,bS,bT,bU,bV,bW,au,bX,bY int32
var L,bZ,N,b0,b1,av,aw,b2,b3,b4,b5,b6,b7,O,b8,ax int32
var ay,b9,ca,cb,cc,az,cd,ce,cf,cg,ch,aA,aB,P,i,Q int32
var l,aC,R,aD,aE,t,u,aF,aG,ci,cj,v,ck,S,cl,T int32
var cm,cn,U,co,aH,cp,cq,cr,cs,aI,aJ,ct,cu,cv,cw,cx int32
var cy,aK,cz,cA,cB,cC,cD,cE,cF,V,cG,cH,cI,cJ,cK,cL int32
var cM,aL,cN,cO,cP,cQ,cR,cS,cT,aM,c int32
aN=m.G0
b=aN-2480
m.G0=b
w= *_i32(a,uint32(l0)+4)
aO=Fn37990(m,w,8963489)
a=m.M
if aO==0{goto h
}
a6=Fn37990(m,w,8762867)
a=m.M
if a6==0{goto i
}
n=1
bo=Fn37990(m,w,8420496)
a=m.M
if bo!=0{c=n
goto b
}
d= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(l3))
if A==0{goto j
}
C=A
k:Z=9360568
aa=int32(*_u8(a,uint32(d)))
if aa==0{goto l
}
D=d+1
e=Z
E=3
j=aa
m:ab=int32(*_u8(a,uint32(e)))
if j!=ab{o=e
p=j
goto d
}
if ab==0{o=e
p=j
goto d
}
if E==0{o=e
p=j
goto d
}
F=1
ac=e+F
ad=int32(*_u8(a,uint32(D)))
if ad!=0{D=D+F
e=ac
E=E-F
j=ad
goto m
}
o=ac
p=0
d:ae=o
af=p
n:bq=int32(*_u8(a,uint32(ae)))
if af-bq==0{goto o
}
am=9361858
an=int32(*_u8(a,uint32(d)))
if an==0{goto p
}
I=d+1
f=am
J=4
k=an
q:ao=int32(*_u8(a,uint32(f)))
if k!=ao{r=f
s=k
goto e
}
if ao==0{r=f
s=k
goto e
}
if J==0{r=f
s=k
goto e
}
K=1
ap=f+K
aq=int32(*_u8(a,uint32(I)))
if aq!=0{I=I+K
f=ap
J=J-K
k=aq
goto q
}
r=ap
s=0
e:ar=r
as=s
r:bO=int32(*_u8(a,uint32(ar)))
if as-bO==0{goto s
}
aA=9360603
aB=int32(*_u8(a,uint32(d)))
if aB==0{goto t
}
P=d+1
i=aA
Q=4
l=aB
u:aC=int32(*_u8(a,uint32(i)))
if l!=aC{t=i
u=l
goto f
}
if aC==0{t=i
u=l
goto f
}
if Q==0{t=i
u=l
goto f
}
R=1
aD=i+R
aE=int32(*_u8(a,uint32(P)))
if aE!=0{P=P+R
i=aD
Q=Q-R
l=aE
goto u
}
t=aD
u=0
f:aF=t
aG=u
v:ci=int32(*_u8(a,uint32(aF)))
if aG-ci==0{goto w
}
Fn17928(m)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn17929(m,9128674,226,8880667)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
aK=0
Fn17930(m,34,152,aK,aK)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(l0))
cB= *_i32(a,uint32(l0)+4)
cC= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+404))=cC
*_i32(a,uint32(b+400))=9361622
*_i32(a,uint32(b)+396)=cB
*_i32(a,uint32(b)+392)=9361842
*_i32(a,uint32(b)+388)=cA
*_i32(a,uint32(b)+384)=9361290
Fn17926(m,6,b+384)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
c:if A!=0{goto x
}
cS= *_i32(a,uint32(l3))
Fn17052(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
aM=0
*_i32(a,uint32(l3))=aM
c=aM
b:m.G0=b+2480
return c
h:aP= *_i32(a,uint32(l1))
if aP!=0{goto y
}
W=0
aX= *_i32(a,uint32(l0)+8)
X=Fn19059(m,aX,W)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(l1))=X
if X!=0{goto z
}
Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9128674,107,8880667)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Y=0
Fn17930(m,34,110,Y,Y)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(l0)+4)
a4= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+20))=a4
*_i32(a,uint32(b+16))=9361622
*_i32(a,uint32(b)+12)=a3
*_i32(a,uint32(b)+8)=9361842
*_i32(a,uint32(b)+4)=a2
*_i32(a,uint32(b))=9361290
Fn17926(m,6,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
c=W
goto b
y:Fn17928(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn17929(m,9128674,102,8880667)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
x=0
Fn17930(m,34,155,x,x)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l0))
aU= *_i32(a,uint32(l0)+4)
aV= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+52))=aV
*_i32(a,uint32(b+48))=9361622
*_i32(a,uint32(b)+44)=aU
*_i32(a,uint32(b)+40)=9361842
*_i32(a,uint32(b)+36)=aT
*_i32(a,uint32(b)+32)=9361290
Fn17926(m,6,b+32)
a=m.M
aW=m.ExcPending
if aW==0{c=x
goto b
}
a:return 0
z:c=1
goto b
i:a7= *_i32(a,uint32(l2))
if a7!=0{goto A
}
bf=Fn19789(m,l0,l2)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{goto B
}
Fn17928(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn17929(m,9128674,119,8880667)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
z=0
Fn17930(m,34,156,z,z)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(l0))
bl= *_i32(a,uint32(l0)+4)
bm= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+84))=bm
*_i32(a,uint32(b+80))=9361622
*_i32(a,uint32(b)+76)=bl
*_i32(a,uint32(b)+72)=9361842
*_i32(a,uint32(b)+68)=bk
*_i32(a,uint32(b)+64)=9361290
Fn17926(m,6,b- -64)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
c=z
goto b
A:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9128674,114,8880667)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
y=0
Fn17930(m,34,157,y,y)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(l0))
bc= *_i32(a,uint32(l0)+4)
bd= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+116))=bd
*_i32(a,uint32(b+112))=9361622
*_i32(a,uint32(b)+108)=bc
*_i32(a,uint32(b)+104)=9361842
*_i32(a,uint32(b)+100)=bb
*_i32(a,uint32(b)+96)=9361290
Fn17926(m,6,b+96)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
c=y
goto b
B:c=1
goto b
C:Fn17928(m)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
Fn17929(m,9128674,171,8880667)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
aL=0
Fn17930(m,34,524320,aL,aL)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *_i32(a,uint32(l0))
cP= *_i32(a,uint32(l0)+4)
cQ= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+244))=cQ
*_i32(a,uint32(b+240))=9361622
*_i32(a,uint32(b)+236)=cP
*_i32(a,uint32(b)+232)=9361842
*_i32(a,uint32(b)+228)=cO
*_i32(a,uint32(b)+224)=9361290
Fn17926(m,6,b+224)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto c
D:Fn17928(m)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
Fn17929(m,9128674,131,8880667)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
V=0
Fn17930(m,34,524301,V,V)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH= *_i32(a,uint32(l0))
cI= *_i32(a,uint32(l0)+4)
cJ= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+148))=cJ
*_i32(a,uint32(b+144))=9361622
*_i32(a,uint32(b)+140)=cI
*_i32(a,uint32(b)+136)=9361842
*_i32(a,uint32(b)+132)=cH
*_i32(a,uint32(b)+128)=9361290
Fn17926(m,6,b+128)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
c=V
goto b
j:B=Fn17054(m,4)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(l3))=B
if B==0{goto D
}
C=B
goto k
l:ae=Z
af=0
goto n
o:q=Fn18849(m,d+4,b+2476)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if q==0{goto E
}
ag= *_i32(a,uint32(l3))
bw= *_i32(a,uint32(ag)+8)
bx= *_i32(a,uint32(ag))
by= *_i32(a,uint32(b)+2476)
G=Fn18828(m,bw,bx+by+1,9128674,146)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if G==0{goto F
}
aj= *_i32(a,uint32(l3))
*_i32(a,uint32(aj)+8)=G
ak= *_i32(a,uint32(b)+2476)
if ak!=0{goto G
}
H:H= *_i32(a,uint32(l3))
bJ= *_i32(a,uint32(H))
bK= *_i32(a,uint32(b)+2476)
al=bJ+bK
*_i32(a,uint32(H))=al
bL= *_i32(a,uint32(H)+8)
bM=0
*_u8(a,uint32(bL+al))=uint8(bM)
Fn18829(m,q,9128674,165)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
c=n
goto b
E:bs= *_i32(a,uint32(l0))
bt= *_i32(a,uint32(l0)+4)
bu= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+180))=bu
*_i32(a,uint32(b+176))=9361622
*_i32(a,uint32(b)+172)=bt
*_i32(a,uint32(b)+168)=9361842
*_i32(a,uint32(b)+164)=bs
*_i32(a,uint32(b)+160)=9361290
Fn17926(m,6,b+160)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto c
F:Fn18829(m,q,9128674,154)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(l3))
bC= *_i32(a,uint32(bB)+8)
Fn18829(m,bC,9128674,159)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
ah= *_i32(a,uint32(l3))
ai=0
*_i32(a,uint32(ah)+8)=ai
*_i32(a,uint32(ah))=ai
bE= *_i32(a,uint32(l0))
bF= *_i32(a,uint32(l0)+4)
bG= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+212))=bG
*_i32(a,uint32(b+208))=9361622
*_i32(a,uint32(b)+204)=bF
*_i32(a,uint32(b)+200)=9361842
*_i32(a,uint32(b)+196)=bE
*_i32(a,uint32(b)+192)=9361290
Fn17926(m,6,b+192)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto c
G:bI= *_i32(a,uint32(aj))
base.MemoryCopy(m,G+bI,q,ak)
goto H
p:ar=am
as=0
goto r
s:g=Fn17250(m,d+5,8685424)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if g==0{goto C
}
at=1
g:h=Fn17207(m,g,b+416,2048)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if h<=0{goto I
}
au= *_i32(a,uint32(l3))
bX= *_i32(a,uint32(au)+8)
bY= *_i32(a,uint32(au))
L=Fn18828(m,bX,h+bY+1,9128674,181)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
N= *_i32(a,uint32(l3))
if L==0{goto J
}
*_i32(a,uint32(N)+8)=L
if h!=0{goto K
}
L:O= *_i32(a,uint32(l3))
b8= *_i32(a,uint32(O))
ax=b8+h
*_i32(a,uint32(O))=ax
ay=0
b9= *_i32(a,uint32(O)+8)
*_u8(a,uint32(b9+ax))=uint8(ay)
at=ay
goto g
M:Fn17223(m,g)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn17928(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn17929(m,9128674,200,8880667)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
az=0
Fn17930(m,34,524320,az,az)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(l0))
cf= *_i32(a,uint32(l0)+4)
cg= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+340))=cg
*_i32(a,uint32(b+336))=9361622
*_i32(a,uint32(b)+332)=cf
*_i32(a,uint32(b)+328)=9361842
*_i32(a,uint32(b)+324)=ce
*_i32(a,uint32(b)+320)=9361290
Fn17926(m,6,b+320)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto c
I:if h!=0{goto M
}
bR= *_i32(a,uint32(g)+28)
if bR&8!=0{goto g
}
Fn17223(m,g)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if at&1==0{c=n
goto b
}
bT= *_i32(a,uint32(l0))
bU= *_i32(a,uint32(l0)+4)
bV= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+308))=bV
*_i32(a,uint32(b+304))=9361622
*_i32(a,uint32(b)+300)=bU
*_i32(a,uint32(b)+296)=9361842
*_i32(a,uint32(b)+292)=bT
*_i32(a,uint32(b)+288)=9361290
Fn17926(m,6,b+288)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto c
J:b0= *_i32(a,uint32(N)+8)
Fn18829(m,b0,9128674,184)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
av= *_i32(a,uint32(l3))
aw=0
*_i32(a,uint32(av)+8)=aw
*_i32(a,uint32(av))=aw
b2= *_i32(a,uint32(l0))
b3= *_i32(a,uint32(l0)+4)
b4= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+276))=b4
*_i32(a,uint32(b+272))=9361622
*_i32(a,uint32(b)+268)=b3
*_i32(a,uint32(b)+264)=9361842
*_i32(a,uint32(b)+260)=b2
*_i32(a,uint32(b)+256)=9361290
Fn17926(m,6,b+256)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn17223(m,g)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto c
K:b7= *_i32(a,uint32(N))
base.MemoryCopy(m,L+b7,b+416,h)
goto L
t:aF=aA
aG=0
goto v
w:cj= *_i32(a,uint32(C)+8)
v=Fn37997(m,d+5)
a=m.M
ck= *_i32(a,uint32(C))
S=Fn18828(m,cj,v+ck+1,9128674,207)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
T= *_i32(a,uint32(l3))
if S!=0{goto N
}
cr= *_i32(a,uint32(T)+8)
Fn18829(m,cr,9128674,219)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aI= *_i32(a,uint32(l3))
aJ=0
*_i32(a,uint32(aI)+8)=aJ
*_i32(a,uint32(aI))=aJ
ct= *_i32(a,uint32(l0))
cu= *_i32(a,uint32(l0)+4)
cv= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b+372))=cv
*_i32(a,uint32(b+368))=9361622
*_i32(a,uint32(b)+364)=cu
*_i32(a,uint32(b)+360)=9361842
*_i32(a,uint32(b)+356)=ct
*_i32(a,uint32(b)+352)=9361290
Fn17926(m,6,b+352)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto c
N: *_i32(a,uint32(T)+8)=S
if v!=0{goto O
}
P:U= *_i32(a,uint32(l3))
co= *_i32(a,uint32(U))
aH=co+v
*_i32(a,uint32(U))=aH
cp= *_i32(a,uint32(U)+8)
cq=0
*_u8(a,uint32(cp+aH))=uint8(cq)
c=n
goto b
O:cm= *_i32(a,uint32(T))
cn= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,S+cm,cn+5,v)
goto P
x:c=0
goto b
}
func Fn23553(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aD,br,b,bs,bt,O,bu,c,r,aa,ab,n,bv,bw,bx,by int32
var bz,bA,bB,aE,D,ac,bC,bD,bE,bF,E,aF,F,bG,ad,bH int32
var j,s,bI,bJ,bK,ae,bL,bM,aG,o,bN,aH,bO,aI,af,z int32
var aJ,bP,aK,aL,bQ,aM,aN,aO,e,bR,ag,bS,aP,aQ,ah,bT int32
var bU,bV,bW,G,aR,P,bX,aS,bY,aT,H,bZ,b0,aU,Q,aV int32
var aW,ai,b1,b2,b3,b4,I,aX,aY,A,aZ,b5,a0,a1,b6,a2 int32
var a3,a4,B,a5,b7,d,l,t,R,a6,b8,a7,aj,b9,ca,h int32
var cb,J,S,ak,cc,cd,ce,cf,K,a8,al,cg,ch,ci,cj,L int32
var am,ck,cl,T,cm,cn,an,ao,co,ap,cp,a9,U,cq,cr,aq int32
var ar,as,at,cs,ct,ba,bb,bc,bd,be,cu,cv,bf,V,bg,cw int32
var cx,u,C,v,w,au,cy,cz,bh,av,cA,cB,cC,cD,W,f int32
var k,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS int32
var cT,cU,cV,cW,cX,cY,bi,cZ,bj,c0,aw,c1,c2,g,i,bk int32
var X,c3,c4,c5,c6,c7,c8,bl,c9,ax,da,ay,az,p,aA,Y int32
var db,bm,dc,dd,de,Z,N,q,x,y,df,dg,aB,aC,dh,di int32
var dj,dk,bn,dl,bo,bp,dm,dn,do,bq int32
_,_,_,_,_,_,_,_,_=bD,bU,b2,cd,ch,cw,cB,cR,cT
aD=0
br= *_i32(a,uint32(l0)+40)
if br!=0{goto d
}
b= *_i32(a,uint32(l0)+8)
bs=1
*_u8(a,uint32(l2))=uint8(bs)
bt= *_i32(a,uint32(l2)+40)
if 0<bt{goto o
}
p:ax=0
if l1==ax{N=l0
q=l2
x=b
y=ax
goto f
}
da= *_i32(a,uint32(l2)+32)
if da==0{N=l0
q=l2
x=b
y=ax
goto f
}
ay=l0
az=l2
p=b
aA=l1
q:Y= *_i32(a,uint32(p)+108)
db= *_i32(a,uint32(p)+112)
if db<=Y{goto r
}
*_i32(a,uint32(p)+108)=Y+1
de= *_i32(a,uint32(p)+104)
Z=de+Y*20
*_i32(a,uint32(Z)+16)=0
*_i64(a,uint32(Z)+8)=0
*_i32(a,uint32(Z)+4)=aA
*_i32(a,uint32(Z))=16
N=ay
q=az
x=p
y=Y
f:df= *_i32(a,uint32(q)+32)
if 0<df{goto s
}
t:bo=0
*_u8(a,uint32(q))=uint8(bo)
if y==bo{goto d
}
bp= *_i32(a,uint32(x)+108)
if bp-1==y{goto u
}
dm= *_i32(a,uint32(x))
dn=int32(*_u8(a,uint32(dm)+87))
if dn!=0{goto v
}
do= *_i32(a,uint32(x)+104)
bq=do+y*20
w: *_i32(a,uint32(bq)+8)=bp
d:return
o:O=l0+136
bu= *_i32(a,uint32(l2)+36)
c=bu
r=aD
aa=aD
x:ab= *_i32(a,uint32(c))
n= *_i32(a,uint32(ab)+20)
bv=int32(*_u8(a,uint32(ab)+7))
if bv&1==0{goto y
}
bw= *_i32(a,uint32(ab)+44)
bx= *_i32(a,uint32(bw)+40)
by= *_i32(a,uint32(l2)+32)
if by==0{F=r
goto e
}
if l1==0{F=r
goto e
}
bz= *_i32(a,uint32(c)+4)
bA= *_i32(a,uint32(bz)+4)
if bA&32==0{F=r
goto e
}
if r==0{goto z
}
D=r
A:ac= *_i32(a,uint32(b)+108)
bC= *_i32(a,uint32(b)+112)
if bC<=ac{goto B
}
*_i32(a,uint32(b)+108)=ac+1
bF= *_i32(a,uint32(b)+104)
E=bF+ac*20
aF=0
*_i32(a,uint32(E)+16)=aF
*_i32(a,uint32(E)+12)=aF
*_i32(a,uint32(E)+8)=D
*_i32(a,uint32(E)+4)=l1
*_i32(a,uint32(E))=82
F=D
e:bG= *_i32(a,uint32(l0)+64)
ad=bG-1
*_i32(a,uint32(l0)+64)=ad
Fn23555(m,l0,bx,ad,16)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
j=F
s=ad
C:bI= *_i32(a,uint32(c)+16)
if 0<=bI{goto D
}
if n==0{goto E
}
A= *_i32(a,uint32(n))
if A==1{goto F
}
a2= *_i32(a,uint32(l0)+32)
if A<=a2{goto G
}
a4= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=a4+A
B=a4+1
g:a5=0
Fn23550(m,l0,n,B,a5,1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
d=B
l=A
t=a5
R=B
h:a6= *_i32(a,uint32(c)+8)
if a6<0{h=s
goto j
}
if n==0{h=s
goto j
}
if s==0{goto H
}
aj=s
I:b9=Fn23725(m,l0,l3,a6,aj,n,R)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(c)+8)=b9
h=aj
j:cb= *_i32(a,uint32(c)+16)
if 0<=cb{goto J
}
T=c+4
cm= *_i32(a,uint32(c)+4)
cn=int32(*_u8(a,uint32(cm)+4))
if cn&32==0{u=d
C=l
v=j
w=h
au=T
goto k
}
if l<=0{aq=d
ar=l
as=h
at=T
goto l
}
an=n+8
ao=1
K:co= *_i32(a,uint32(an))
ap=Fn23081(m,l0,co)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if ap==0{goto L
}
M:if ap!=0{ba=d
bb=l
bc=ap
bd=h
be=T
goto N
}
aq=d
ar=l
as=h
at=T
l:cs= *_i32(a,uint32(l0))
ct= *_i32(a,uint32(cs)+8)
ba=aq
bb=ar
bc=ct
bd=as
be=at
N:if j!=0{V=j
goto m
}
cu= *_i32(a,uint32(l2)+32)
if cu==0{goto O
}
cv= *_i32(a,uint32(l0)+48)
bf=cv+1
*_i32(a,uint32(l0)+48)=bf
V=bf
m:bg=0
cw=Fn23478(m,b,87,V,bg,bg,bc,-2)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
u=ba
C=bb
v=V
w=bd
au=be
k:cy= *_i32(a,uint32(l2)+28)
cz= *_i32(a,uint32(l2)+16)
bh=cy+(cz+aa)
av= *_i32(a,uint32(b)+108)
cA= *_i32(a,uint32(b)+112)
if cA<=av{goto P
}
*_i32(a,uint32(b)+108)=av+1
cD= *_i32(a,uint32(b)+104)
W=cD+av*20
*_i32(a,uint32(W)+16)=0
*_i32(a,uint32(W)+12)=bh
*_i32(a,uint32(W)+8)=u
*_i64(a,uint32(W))=164
Q:f= *_i32(a,uint32(au))
k= *_i32(a,uint32(b))
cE=int32(*_u8(a,uint32(k)+87))
if cE!=0{goto R
}
cX= *_i32(a,uint32(b)+104)
cY= *_i32(a,uint32(b)+108)
bi=cX+cY*20
*_i32(a,uint32(bi-4))=f
cZ=248
*_u8(a,uint32(bi-19))=uint8(cZ)
c:bj= *_i32(a,uint32(b)+108)
if 0<bj{goto S
}
T:if C==1{goto U
}
c2= *_i32(a,uint32(l0)+32)
if C<=c2{g=v
i=w
goto b
}
*_i32(a,uint32(l0)+36)=u
*_i32(a,uint32(l0)+32)=C
g=v
i=w
b:if i==0{goto n
}
bk=i^ -1
X= *_i32(a,uint32(b)+12)
c3= *_i32(a,uint32(X)+64)
c4= *_i32(a,uint32(X)+68)
if c3+c4<0{goto V
}
c6= *_i32(a,uint32(X)+72)
c7= *_i32(a,uint32(b)+108)
*_i32(a,uint32(c6+bk<<2))=c7
n:c8= *_i32(a,uint32(l0)+40)
if c8!=0{goto d
}
bl=aa+1
c9= *_i32(a,uint32(l2)+40)
if bl<c9{c=c+24
r=g
aa=bl
goto x
}
if g!=0{ay=l0
az=l2
p=b
aA=g
goto q
}
goto p
y:j=r
s=0
goto C
z:bB= *_i32(a,uint32(l0)+48)
aE=bB+1
*_i32(a,uint32(l0)+48)=aE
D=aE
goto A
B:bD=Fn23055(m,b,82,l1,D,0)
a=m.M
bE=m.ExcPending
if bE==0{F=D
goto e
}
a:return
E:a9=c+4
U=0
cq= *_i32(a,uint32(c)+4)
cr=int32(*_u8(a,uint32(cq)+4))
if cr&32!=0{aq=U
ar=U
as=s
at=a9
goto l
}
u=U
C=U
v=j
w=s
au=a9
goto k
D:bJ= *_i32(a,uint32(c))
bK= *_i32(a,uint32(bJ)+12)
ae= *_i32(a,uint32(bK)+20)
bL= *_i32(a,uint32(ae))
bM=int32(*_u8(a,uint32(c)+21))
aG=0
o= *_i32(a,uint32(n))
bN=int32(*_u8(a,uint32(c)+20))
if bN!=0{goto W
}
aH=aG
X:bO=int32(*_u8(a,uint32(c)+22))
if bO!=0{goto Y
}
aI=0
Z:af=bL+base.B2i32(bM==aG)+aH+aI
z=af+1
if af==0{goto aa
}
aM= *_i32(a,uint32(l0)+32)
if af<aM{goto ab
}
aO= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=aO+z
e=aO+1
i:Fn23550(m,l0,ae,e,0,1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
ag= *_i32(a,uint32(ae))
bS=int32(*_u8(a,uint32(c)+21))
if bS==0{goto ac
}
P=ag
ad:bX=int32(*_u8(a,uint32(c)+20))
if bX==0{goto ae
}
aS=P+e
Fn23550(m,l0,n,aS,0,1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aT=P+o
H=aS
af:bZ=int32(*_u8(a,uint32(c)+22))
if bZ==0{d=e
l=o
t=z
R=H
goto h
}
if o<=0{d=e
l=o
t=z
R=H
goto h
}
b0=int32(*_u8(a,uint32(c)+20))
if b0!=0{goto ag
}
aU=e
ah:Q=0
ai:aV=Q+(aT+e)
aW=Q+aU
ai= *_i32(a,uint32(b)+108)
b1= *_i32(a,uint32(b)+112)
if b1<=ai{goto aj
}
*_i32(a,uint32(b)+108)=ai+1
b4= *_i32(a,uint32(b)+104)
I=b4+ai*20
aX=0
*_i32(a,uint32(I)+16)=aX
*_i32(a,uint32(I)+12)=aX
*_i32(a,uint32(I)+8)=aV
*_i32(a,uint32(I)+4)=aW
*_i32(a,uint32(I))=183
ak:aY=Q+1
if o!=aY{Q=aY
goto ai
}
d=e
l=o
t=z
R=H
goto h
W:aH=o
goto X
Y:aI=o
goto Z
aa:aJ=int32(*_u8(a,uint32(l0)+19))
if aJ!=0{aL=aJ-1
*_u8(a,uint32(l0)+19)=uint8(aL)
bQ= *_i32(a,uint32(O+aL&255<<2))
e=bQ
goto i
}
bP= *_i32(a,uint32(l0)+48)
aK=bP+1
*_i32(a,uint32(l0)+48)=aK
e=aK
goto i
ab: *_i32(a,uint32(l0)+32)=aM-z
aN= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aN+z
e=aN
goto i
ac:aP=ag+e
aQ= *_i32(a,uint32(c)+16)
ah= *_i32(a,uint32(b)+108)
bT= *_i32(a,uint32(b)+112)
if bT<=ah{goto al
}
*_i32(a,uint32(b)+108)=ah+1
bW= *_i32(a,uint32(b)+104)
G=bW+ah*20
aR=0
*_i32(a,uint32(G)+16)=aR
*_i32(a,uint32(G)+12)=aR
*_i32(a,uint32(G)+8)=aP
*_i32(a,uint32(G)+4)=aQ
*_i32(a,uint32(G))=128
am:P=ag+1
goto ad
al:bU=Fn23055(m,b,128,aQ,aP,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto am
ae:aT=P
H=e
goto af
ag:aU=H
goto ah
aj:b2=Fn23055(m,b,183,aW,aV,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto ak
F:aZ=int32(*_u8(a,uint32(l0)+19))
if aZ!=0{a1=aZ-1
*_u8(a,uint32(l0)+19)=uint8(a1)
b6= *_i32(a,uint32(O+a1&255<<2))
B=b6
goto g
}
b5= *_i32(a,uint32(l0)+48)
a0=b5+1
*_i32(a,uint32(l0)+48)=a0
B=a0
goto g
G: *_i32(a,uint32(l0)+32)=a2-A
a3= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=a3+A
B=a3
goto g
H:b8= *_i32(a,uint32(l0)+64)
a7=b8-1
*_i32(a,uint32(l0)+64)=a7
aj=a7
goto I
J:J=t-1
S=J+d
ak= *_i32(a,uint32(b)+108)
cc= *_i32(a,uint32(b)+112)
if cc<=ak{goto an
}
*_i32(a,uint32(b)+108)=ak+1
cf= *_i32(a,uint32(b)+104)
K=cf+ak*20
*_i32(a,uint32(K)+16)=0
*_i32(a,uint32(K)+12)=S
*_i32(a,uint32(K)+8)=J
*_i32(a,uint32(K)+4)=d
*_i32(a,uint32(K))=99
ao:a8= *_i32(a,uint32(c)+16)
al= *_i32(a,uint32(b)+108)
cg= *_i32(a,uint32(b)+112)
if cg<=al{goto ap
}
*_i32(a,uint32(b)+108)=al+1
cj= *_i32(a,uint32(b)+104)
L=cj+al*20
*_i32(a,uint32(L)+16)=J
*_i32(a,uint32(L)+12)=d
*_i32(a,uint32(L)+8)=S
*_i32(a,uint32(L)+4)=a8
*_i32(a,uint32(L))=64908
aq:if t==1{goto ar
}
cl= *_i32(a,uint32(l0)+32)
if t<=cl{g=j
i=h
goto b
}
*_i32(a,uint32(l0)+36)=d
*_i32(a,uint32(l0)+32)=t
g=j
i=h
goto b
an:cd=Fn23055(m,b,99,d,J,S)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto ao
ap:ch=Fn23044(m,b,140,a8,S,d,J)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto aq
ar:if d==0{g=j
i=h
goto b
}
am=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(am){g=j
i=h
goto b
}
ck=am+1
*_u8(a,uint32(l0)+19)=uint8(ck)
*_i32(a,uint32(O+am<<2))=d
g=j
i=h
goto b
L:if ao<l{an=an+16
ao=ao+1
goto K
}
goto M
O:V=0
goto m
P:cB=Fn23055(m,b,164,0,u,bh)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto Q
R:cF=int32(*_u8(a,uint32(f)+4))
if cF&16==0{goto c
}
cG= *_i32(a,uint32(k)+356)
if uint32(cG)<=uint32(f){goto as
}
cH= *_i32(a,uint32(k)+348)
if uint32(cH)<=uint32(f){goto at
}
cJ= *_i32(a,uint32(k)+352)
if!(uint32(f)<uint32(cJ)){cK= *_i32(a,uint32(k)+336)
*_i32(a,uint32(f))=cK
*_i32(a,uint32(k)+336)=f
goto c
}
as:cL= *_i32(a,uint32(k)+528)
if cL!=0{goto au
}
cN= *(*int32)(unsafe.Add(a,_consts[96]))
if cN!=0{goto av
}
aw:cV= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[cV].(func(*base.Module,int32))(m,f)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto c
at:cI= *_i32(a,uint32(k)+344)
*_i32(a,uint32(f))=cI
*_i32(a,uint32(k)+344)=f
goto c
au:Fn22852(m,k,f)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto c
av:cO= *(*int32)(unsafe.Add(a,_consts[98]))
cP=m.T0[cO].(func(*base.Module,int32)int32)(m,f)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=28166848
cS= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=cS-cP
cT=28166884
cU= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=cU-1
goto aw
S:c0= *_i32(a,uint32(b)+104)
*_u16(a,uint32(c0+bj*20-18))=uint16(C)
goto T
U:if u==0{g=v
i=w
goto b
}
aw=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(aw){g=v
i=w
goto b
}
c1=aw+1
*_u8(a,uint32(l0)+19)=uint8(c1)
*_i32(a,uint32(O+aw<<2))=u
g=v
i=w
goto b
V:Fn23618(m,X,b,bk)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto n
r:bm=0
dc=Fn23055(m,p,16,aA,bm,bm)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
N=ay
q=az
x=p
y=dc
goto f
s:dg= *_i32(a,uint32(q)+24)
aB=dg+4
aC=0
ax:dh= *_i32(a,uint32(aB))
di= *_i32(a,uint32(q)+16)
Fn23480(m,N,dh,aC+di)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *_i32(a,uint32(N)+40)
if dk!=0{goto d
}
bn=aC+1
dl= *_i32(a,uint32(q)+32)
if bn<dl{aB=aB+20
aC=bn
goto ax
}
goto t
u: *_i32(a,uint32(x)+108)=y
return
v:bq=28167352
goto w
}
func Fn23770(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,aA,aB,aC,b,j,U,V,W,X,aD,aE,Y,f,aF,q int32
var aG,h,aH,Z,C,aa,aI,aJ,aK,aL,aM,D,ab,aN,aO,aP int32
var ac,aQ,aR,E,c,g,aS,n,aT,aU,aV,aW,aX,aY,aZ,a0 int32
var a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,F,ad,bd,be int32
var bf,ae,af,t,bg,bh,bi,bj,bk,G,bl,u,bm,v,ag,i int32
var d,H,e,bn,ah,ai,bo,bp,bq,br,bs,aj,bt,bu,bv,bw int32
var bx,by,ak,al,bz,bA,am,bB,bC,I,bD,J,bE,bF,bG,w int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,K int32
var bW,L,bX,bY,bZ,x,b0,an,b1,b2,b3,ao,ap,b4,b5,aq int32
var b6,N,b7,O,b8,b9,ca,y,cb,cc,P,cd,ce,cf,cg,ch int32
var ar,as,z,ci,cj,ck,cl,cm,Q,cn,R,co,cp,cq,A,cr int32
var cs,ct,at,cu,k,o,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE int32
var cF,cG,cH,cI,cJ,cK,cL,cM,au,cN,cO,cP,cQ,cR,cS,cT int32
var cU,cV,cW,l,p,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7 int32
var c8,c9,da,db,dc,dd,de,B int32
var S,T,s,av,aw,ax,ay,az,df int64
_,_,_,_,_,_,_,_,_,_,_,_=a5,a7,bq,bE,bX,b8,cf,co,cG,cI,c8,da
r=0
aA=m.G0
aB=m.G4
if aA-aB<65536{goto n
}
aC=m.G0
b=aC-368
m.G0=b
j= *_i32(a,uint32(l0))
U= -1
V=l0
o:W=U+1
X= *_i32(a,uint32(V)+168)
if X!=0{U=W
V=X
goto o
}
aD= *_i32(a,uint32(j)+160)
if aD<=W{goto p
}
Y= *_i32(a,uint32(l0)+120)
f=Fn22872(m,j,24)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if f==0{goto q
}
S=0
*_i64(a,uint32(f)+16)=S
*_i64(a,uint32(f)+8)=S
*_i64(a,uint32(f))=S
if Y!=0{goto r
}
q=l0
s:aG= *_i32(a,uint32(q)+128)
*_i32(a,uint32(f)+4)=aG
*_i32(a,uint32(q)+128)=f
h=Fn22872(m,j,28)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if h==0{goto t
}
C=0
*_i32(a,uint32(h)+24)=C
T=0
*_i64(a,uint32(h)+16)=T
*_i64(a,uint32(h)+8)=T
*_i64(a,uint32(h))=T
*_i32(a,uint32(f)+8)=h
*_i64(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=l3
*_i32(a,uint32(f))=l1
aa= *_i32(a,uint32(q)+8)
aI= *_i32(a,uint32(aa)+224)
*_i32(a,uint32(aa)+224)=h
*_i32(a,uint32(h)+24)=aI
base.MemoryFill(m,b+24,C,int32(132))
base.MemoryFill(m,b+228,C,int32(76))
*_i32(a,uint32(b)+20)=j
aJ= *_i32(a,uint32(j)+268)
*_i32(a,uint32(b)+188)=aJ
*_i32(a,uint32(j)+268)=b+20
aK=int32(*_u8(a,uint32(j)+87))
if aK!=0{goto u
}
D=r
v:s=0
*_i64(a,uint32(b)+332)=s
*_i64(a,uint32(b)+324)=s
*_i64(a,uint32(b)+316)=s
*_i64(a,uint32(b)+308)=s
*_i32(a,uint32(b)+144)=l2
*_i32(a,uint32(b)+140)=q
*_i64(a,uint32(b)+200)=s
ab= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+280)=ab
aN=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(b)+45)=uint8(aN)
aO=int32(*_u16(a,uint32(l0)+16))
*_u16(a,uint32(b)+36)=uint16(aO)
aP=int32(*_u8(a,uint32(l0)+22))
*_u8(a,uint32(b)+42)=uint8(aP)
*_i32(a,uint32(b)+304)=b+20
if D==0{goto w
}
E=ab
c=D
x:if E==0{goto b
}
*_i32(a,uint32(b)+16)=E
g=Fn23042(m,j,8620266,b+16)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
n= *_i32(a,uint32(c))
aT=int32(*_u8(a,uint32(n)+87))
if aT!=0{goto y
}
bb= *_i32(a,uint32(c)+104)
bc= *_i32(a,uint32(c)+108)
F=bb+bc*20
ad=F-19
bd=int32(*_u8(a,uint32(ad)))
if bd!=0{goto z
}
if g==0{goto b
}
bf=249
*_u8(a,uint32(ad))=uint8(bf)
*_i32(a,uint32(F-4))=g
b:ae= *_i32(a,uint32(l1)+12)
if ae==0{goto A
}
af=0
t=Fn23499(m,j,ae,af,af)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=int32(*_u8(a,uint32(j)+87))
if bh!=0{u=r
goto g
}
bi=Fn23490(m,b+304,t)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{u=r
goto g
}
bk= *_i32(a,uint32(b)+84)
G=bk-1
*_i32(a,uint32(b)+84)=G
Fn23555(m,b+20,t,G,16)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
u=G
g:if t==0{v=u
goto h
}
Fn22853(m,j,t)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
v=u
h:ag= *_i32(a,uint32(l1)+28)
if ag!=0{goto B
}
C:if v==0{goto i
}
as=v^ -1
z= *_i32(a,uint32(c)+12)
ci= *_i32(a,uint32(z)+64)
cj= *_i32(a,uint32(z)+68)
if ci+cj<0{goto D
}
cl= *_i32(a,uint32(z)+72)
cm= *_i32(a,uint32(c)+108)
*_i32(a,uint32(cl+as<<2))=cm
i:Q= *_i32(a,uint32(c)+108)
cn= *_i32(a,uint32(c)+112)
if cn<=Q{goto E
}
*_i32(a,uint32(c)+108)=Q+1
cq= *_i32(a,uint32(c)+104)
A=cq+Q*20
az=0
*_i64(a,uint32(A)+1)=az
cr=72
*_u8(a,uint32(A))=uint8(cr)
*_i64(a,uint32(A)+9)=az
*_i32(a,uint32(A)+16)=0
F:cs= *_i32(a,uint32(l0)+40)
if cs==0{goto G
}
k= *_i32(a,uint32(b)+24)
if k==0{goto e
}
o= *_i32(a,uint32(b)+20)
if o==0{goto j
}
cv= *_i32(a,uint32(o)+356)
if uint32(cv)<=uint32(k){goto k
}
cw= *_i32(a,uint32(o)+348)
if uint32(cw)<=uint32(k){goto H
}
cy= *_i32(a,uint32(o)+352)
if uint32(k)<uint32(cy){goto k
}
cz= *_i32(a,uint32(o)+336)
*_i32(a,uint32(k))=cz
*_i32(a,uint32(o)+336)=k
e:cM= *_i32(a,uint32(l0)+40)
au=cM
I:if au==0{goto J
}
K:df= *_i64(a,uint32(b)+64)
*_i64(a,uint32(h)+8)=base.I64_rotl(df,int64(32))
cQ= *_i32(a,uint32(b)+200)
*_i32(a,uint32(f)+16)=cQ
*_i32(a,uint32(h)+20)=l1
cR= *_i32(a,uint32(b)+204)
*_i32(a,uint32(f)+20)=cR
Fn22850(m,c)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
d:Fn22932(m,b+20)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
B=f
f:m.G0=b+368
return B
n:base.Wasm_trap_unreachable()
for{}
p:Fn22913(m,l0,8693884,0)
a=m.M
aE=m.ExcPending
if aE==0{B=r
goto f
}
a:return 0
q:B=0
goto f
r:q=Y
goto s
t:Z=0
*_i32(a,uint32(f)+8)=Z
B=Z
goto f
u:Fn22913(m,b+20,8402340,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b)+28)
D=aM
goto v
L:cT= *_i32(a,uint32(l0)+40)
if cT==0{goto M
}
l= *_i32(a,uint32(b)+24)
if l==0{goto d
}
p= *_i32(a,uint32(b)+20)
if p==0{goto l
}
cX= *_i32(a,uint32(p)+356)
if uint32(cX)<=uint32(l){goto m
}
cY= *_i32(a,uint32(p)+348)
if uint32(cY)<=uint32(l){goto N
}
c0= *_i32(a,uint32(p)+352)
if uint32(l)<uint32(c0){goto m
}
c1= *_i32(a,uint32(p)+336)
*_i32(a,uint32(l))=c1
*_i32(a,uint32(p)+336)=l
goto d
w:ac=Fn23043(m,b+20)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if ac==0{goto L
}
aR= *_i32(a,uint32(l1))
E=aR
c=ac
goto x
y:if g==0{goto b
}
aU= *_i32(a,uint32(n)+356)
if uint32(aU)<=uint32(g){goto O
}
aV= *_i32(a,uint32(n)+348)
if uint32(aV)<=uint32(g){goto P
}
aX= *_i32(a,uint32(n)+352)
if!(uint32(g)<uint32(aX)){aY= *_i32(a,uint32(n)+336)
*_i32(a,uint32(g))=aY
*_i32(a,uint32(n)+336)=g
goto b
}
O:aZ= *_i32(a,uint32(n)+528)
if aZ!=0{goto Q
}
a1= *(*int32)(unsafe.Add(a,_consts[96]))
if a1!=0{goto R
}
S:a9= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[a9].(func(*base.Module,int32))(m,g)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
P:aW= *_i32(a,uint32(n)+344)
*_i32(a,uint32(g))=aW
*_i32(a,uint32(n)+344)=g
goto b
Q:Fn22852(m,n,g)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
R:a2= *(*int32)(unsafe.Add(a,_consts[98]))
a3=m.T0[a2].(func(*base.Module,int32)int32)(m,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=28166848
a6= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=a6-a3
a7=28166884
a8= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=a8-1
goto S
z:Fn23046(m,c,F-20,g,-7)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
A:v=r
goto h
B:i= *_i32(a,uint32(b)+20)
d= *_i32(a,uint32(b)+28)
H=b+344
e=ag
T:if l3!=11{goto U
}
bn=int32(*_u8(a,uint32(e)+1))
ah=bn
V: *_u8(a,uint32(b)+46)=uint8(ah)
ai= *_i32(a,uint32(e)+32)
if ai!=0{goto W
}
X:bs=int32(*_u8(a,uint32(e)))
switch bs-128{case 0:goto Y
case 1:goto Z
case 2:goto aa
default:}
cc= *_i32(a,uint32(e)+8)
P=Fn23513(m,i,cc,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ay=0
*_i64(a,uint32(H))=ay
*_i64(a,uint32(H)+8)=ay
*_i32(a,uint32(H)+16)=0
ce=2
*_u8(a,uint32(b)+340)=uint8(ce)
cf=Fn23430(m,b+20,P,b+340)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if P==0{goto c
}
Fn23322(m,i,P,1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
c:ar= *_i32(a,uint32(e)+36)
if ar!=0{e=ar
goto T
}
goto C
U:ah=l3
goto V
W: *_i32(a,uint32(b))=ai
bo=Fn23042(m,i,8633563,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn23478(m,d,186,2147483647,1,0,bo,-7)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto X
Z:an=0
b1= *_i32(a,uint32(e)+12)
b2=Fn23623(m,i,b1,an)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
ao= *_i32(a,uint32(e)+16)
if ao!=0{goto ab
}
aq=an
ac:Fn23444(m,b+20,b2,aq)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
N= *_i32(a,uint32(d)+108)
b7= *_i32(a,uint32(d)+112)
if b7<=N{goto ad
}
*_i32(a,uint32(d)+108)=N+1
ca= *_i32(a,uint32(d)+104)
y=ca+N*20
ax=0
*_i64(a,uint32(y)+1)=ax
cb=133
*_u8(a,uint32(y))=uint8(cb)
*_i64(a,uint32(y)+9)=ax
*_i32(a,uint32(y)+16)=0
goto c
Y:bI= *_i32(a,uint32(e)+12)
bJ=Fn23623(m,i,bI,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(e)+8)
bM=Fn23513(m,i,bL,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(e)+24)
bP=Fn23673(m,i,bO)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR=int32(*_u8(a,uint32(b)+46))
bS= *_i32(a,uint32(e)+28)
bT=Fn23776(m,i,bS)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn23449(m,b+20,bJ,bM,bP,bR,bT)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
K= *_i32(a,uint32(d)+108)
bW= *_i32(a,uint32(d)+112)
if bW<=K{goto ae
}
*_i32(a,uint32(d)+108)=K+1
bZ= *_i32(a,uint32(d)+104)
x=bZ+K*20
aw=0
*_i64(a,uint32(x)+1)=aw
b0=133
*_u8(a,uint32(x))=uint8(b0)
*_i64(a,uint32(x)+9)=aw
*_i32(a,uint32(x)+16)=0
goto c
aa:aj=0
bt= *_i32(a,uint32(e)+12)
bu=Fn23623(m,i,bt,aj)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(e)+20)
bx=Fn23514(m,i,bw,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ak= *_i32(a,uint32(e)+16)
if ak!=0{goto af
}
am=aj
ag:bB=int32(*_u8(a,uint32(b)+46))
Fn23447(m,b+20,bu,bx,am,bB,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
I= *_i32(a,uint32(d)+108)
bD= *_i32(a,uint32(d)+112)
if bD<=I{goto ah
}
*_i32(a,uint32(d)+108)=I+1
bG= *_i32(a,uint32(d)+104)
w=bG+I*20
av=0
*_i64(a,uint32(w)+1)=av
bH=133
*_u8(a,uint32(w))=uint8(bH)
*_i64(a,uint32(w)+9)=av
*_i32(a,uint32(w)+16)=0
goto c
af:al=0
bz=Fn23499(m,i,ak,al,al)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
am=bz
goto ag
ah:J=0
bE=Fn23055(m,d,133,J,J,J)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto c
ae:L=0
bX=Fn23055(m,d,133,L,L,L)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto c
ab:ap=0
b4=Fn23499(m,i,ao,ap,ap)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aq=b4
goto ac
ad:O=0
b8=Fn23055(m,d,133,O,O,O)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto c
D:Fn23618(m,z,c,as)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto i
E:R=0
co=Fn23055(m,c,72,R,R,R)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto F
G:ct= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+4)=ct
at= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l0)+40)=at
cu= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+12)=cu
au=at
goto I
j:cC= *(*int32)(unsafe.Add(a,_consts[96]))
if cC!=0{goto ai
}
aj:cK= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[cK].(func(*base.Module,int32))(m,k)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto e
k:cA= *_i32(a,uint32(o)+528)
if cA==0{goto j
}
Fn22852(m,o,k)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto e
H:cx= *_i32(a,uint32(o)+344)
*_i32(a,uint32(k))=cx
*_i32(a,uint32(o)+344)=k
goto e
ai:cD= *(*int32)(unsafe.Add(a,_consts[98]))
cE=m.T0[cD].(func(*base.Module,int32)int32)(m,k)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG=28166848
cH= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=cH-cE
cI=28166884
cJ= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=cJ-1
goto aj
J:cN= *_i32(a,uint32(c)+104)
Fn23060(m,c,q+96)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
*_i32(a,uint32(c)+104)=0
*_i32(a,uint32(h))=cN
cP= *_i32(a,uint32(c)+108)
*_i32(a,uint32(h)+4)=cP
goto K
M:cU= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+4)=cU
cV= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l0)+40)=cV
cW= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+12)=cW
goto d
l:c4= *(*int32)(unsafe.Add(a,_consts[96]))
if c4!=0{goto ak
}
al:dc= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[dc].(func(*base.Module,int32))(m,l)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
goto d
m:c2= *_i32(a,uint32(p)+528)
if c2==0{goto l
}
Fn22852(m,p,l)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto d
N:cZ= *_i32(a,uint32(p)+344)
*_i32(a,uint32(l))=cZ
*_i32(a,uint32(p)+344)=l
goto d
ak:c5= *(*int32)(unsafe.Add(a,_consts[98]))
c6=m.T0[c5].(func(*base.Module,int32)int32)(m,l)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8=28166848
c9= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=c9-c6
da=28166884
db= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=db-1
goto al
}
func Fn24111(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ca,d9,ea,eb,b,cb,cc,cd,f,ce,aZ,a0,ec,y,ed,ee int32
var a1,ef,z,a2,cf,cg,ch,ci,eg,eh,a3,a4,cj,a5,ck,af int32
var cl,d,a6,cm,a7,a8,ei,A,ej,ek,a9,el,B,ba,cn,co int32
var cp,cq,em,en,bb,bc,cr,bd,cs,eo,ct,ag,ah,ai,aj,ak int32
var ep,be,cu,bf,eq,cv,er,es,cw,et,q,cx,cy,bg,c,h int32
var cz,eu,ev,ew,P,Q,bh,al,ex,bi,bj,ey,ez,cA,cB,C int32
var bk,am,cC,eA,cD,cE,eB,eC,eD,cF,an,cG,cH,bl,bm,cI int32
var eE,bn,cJ,bo,r,eF,eG,eH,eI,eJ,eK,eL,eM,cK,bp,s int32
var cL,cM,g,bq,br,eN,eO,cN,cO,eP,eQ,eR,cP,ao,ap,aq int32
var ar,as,cQ,cR,cS,cT,bs,k,cU,cV,eS,eT,bt,cW,cX,eU int32
var eV,eW,cY,eX,eY,v,l,cZ,eZ,bu,c0,e0,e1,e2,at,c1 int32
var e3,e4,e5,bv,e6,c2,c3,e7,au,c4,e8,e9,fa,bw,fb,fc int32
var fd,fe,c5,av,aw,ax,ay,ff,R,fg,t,bx,n,c6,fh,by int32
var c7,fi,fj,fk,az,c8,fl,fm,fn,bz,fo,c9,da,fp,aA,db int32
var fq,fr,fs,bA,ft,fu,fv,fw,D,dc,aB,aC,aD,aE,fx,S int32
var fy,E,o,dd,fz,bB,de,fA,fB,fC,aF,df,fD,fE,fF,bC int32
var fG,dg,dh,fH,aG,di,fI,fJ,fK,bD,fL,aH,fM,fN,T,dj int32
var fO,dk,fP,fQ,i,F,fR,fS,fT,U,V,bE,aI,fU,bF,bG int32
var fV,fW,dl,dm,G,bH,aJ,dn,fX,do,dp,fY,fZ,f0,dq,aK int32
var dr,ds,bI,bJ,dt,f1,bK,du,bL,u,f2,f3,f4,f5,f6,f7 int32
var f8,f9,dv,bM,dw,ga,bN,gb,gc,dx,aL,e,gd,ge,H,gf int32
var gg,gh,bO,dy,gi,I,bP,dz,dA,dB,dC,gj,gk,bQ,bR,dD int32
var bS,dE,gl,dF,aM,aN,aO,aP,aQ,gm,gn,dG,gp,dH,dI,gq int32
var J,gr,bT,dJ,gs,K,bU,dK,dL,dM,dN,gt,gu,bV,bW,dO int32
var bX,dP,L,dQ,gv,dR,aR,aS,aT,aU,dS,gw,bY,bZ,w,x int32
var b0,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG,b1,gH,gI,gJ,gK int32
var gL,gM,gN,gO,gP,gQ,aV int32
var aW,gR,gS,aX,gT,gU,dT,gV,gW,W,dU,gX,j,b2,dV,aY int64
var gY,gZ,dW,b3,g0,g1,X,Y,b4,dX,dY,Z,dZ,aa,b5,g2 int64
var g3,N,g4,b6,d0,d1,ab,d2,ac,b7,g5,g6,O,g7,b8,d3 int64
var d4,ad,d5,ae,p,b9,d6,g8,g9,ha,d7,hb,hc,hd,he,d8 int64
var hf,hg int64
_,_,_,_,_,_,_=eQ,fe,fw,gB,gD,gL,gN
ca=0
d9=m.G0
ea=m.G4
if d9-ea<65536{goto C
}
eb=m.G0
b=eb-944
m.G0=b
*_i32(a,uint32(b)+40)=0
*_i64(a,uint32(b)+32)=0
cb=56
cc=l2*cb
cd=cc+cb
if cd!=0{goto D
}
E:f=b+48+cc
aW=0
*_i64(a,uint32(f))=aW
*_i64(a,uint32(f)+8)=aW
*_i64(a,uint32(f)+16)=aW
*_i64(a,uint32(f)+24)=aW
*_i32(a,uint32(b)+44)=f
ce= *_i32(a,uint32(l1)+4)
if 0<ce{goto F
}
G:if l2<=0{aV=b
goto c
}
af=0
cl=ca
H:d=b+48+af*56
aX=0
*_i64(a,uint32(d)+24)=aX
*_i64(a,uint32(d)+16)=aX
*_i64(a,uint32(d)+8)=aX
*_i64(a,uint32(d))=aX
a6=l3+af*12
cm= *_i32(a,uint32(a6)+4)
if cm<=0{goto k
}
a7= *_i32(a,uint32(a6))
*_i32(a,uint32(d)+16)=a7
a8=cm+a7
*_i32(a,uint32(d))=a8
ei=m.G0
A=ei-16
m.G0=A
ej= *_i32(a,uint32(d)+20)
ek= *_i32(a,uint32(d)+24)
a9=ej+(a7+ek)
if uint32(a8)<=uint32(a9){goto I
}
el=Fn24086(m,a9,A)
a=m.M
gT= *_i64(a,uint32(d)+8)
gU= *_i64(a,uint32(A))
*_i64(a,uint32(d)+8)=gT+gU
B=el+a9
ba=int32(*_u8(a,uint32(B)))
cn=base.I32_extend8_s(ba)
if cn<0{goto J
}
cr=1
*_i32(a,uint32(d)+24)=cr
bd=int32(uint32(cn&254)>>(uint(cr)%32))
K: *_i32(a,uint32(d)+20)=bd
if uint32(bd+B)<=uint32(a8){goto L
}
cs=0
M: *_i32(a,uint32(d)+16)=cs
N:m.G0=A+16
eo= *_i32(a,uint32(d)+16)
if eo==0{goto k
}
ct=b+44
ag= *_i32(a,uint32(b)+44)
if ag==0{goto O
}
dT= *_i64(a,uint32(d)+8)
gV= *_i64(a,uint32(ag)+8)
if dT<=gV{aj=ag
ak=ct
goto d
}
ah=ag
P:ai= *_i32(a,uint32(ah)+48)
if ai!=0{goto Q
}
aj=0
ak=ah+48
d: *_i32(a,uint32(d)+48)=aj
*_i32(a,uint32(ak))=d
k:ep= *_i32(a,uint32(a6)+4)
be=ep+cl
cu=af+1
if cu!=l2{af=cu
cl=be
goto H
}
if be==0{aV=b
goto c
}
bf=0
eq= *_i32(a,uint32(l1)+4)
cv=eq+(l2*10+be)+9
if cv==bf{goto R
}
W=64
S:if uint64(W)<uint64(base.I64_extend_i32_u(cv)){W=W<<1
goto S
}
er=Fn22857(m)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
if er!=0{goto l
}
cw=Fn22861(m,0,W)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if cw==0{goto l
}
q=cw
cx=base.I32_wrap_i64(W)
T:cy= *_i32(a,uint32(b)+44)
if cy==0{w=bf
x=b
goto b
}
bg=bf
c=cy
dU=0
U:h=bg+q
gX= *_i64(a,uint32(c)+8)
j=gX-dU
if uint64(j)<=127{goto V
}
if uint64(j)<=16383{goto W
}
if uint64(j)<=72057594037927935{goto X
}
*_u8(a,uint32(h)+8)=uint8(j)
bo=base.I32_wrap_i64(j)
r=128
eF=int32(uint32(bo)>>8)|r
*_u8(a,uint32(h)+7)=uint8(eF)
eG=int32(uint32(bo)>>15)|r
*_u8(a,uint32(h)+6)=uint8(eG)
eH=int32(uint32(bo)>>22)|r
*_u8(a,uint32(h)+5)=uint8(eH)
eI=base.I32_wrap_i64(int64(uint64(j)>>29))|r
*_u8(a,uint32(h)+4)=uint8(eI)
eJ=base.I32_wrap_i64(int64(uint64(j)>>36))|r
*_u8(a,uint32(h)+3)=uint8(eJ)
eK=base.I32_wrap_i64(int64(uint64(j)>>43))|r
*_u8(a,uint32(h)+2)=uint8(eK)
eL=base.I32_wrap_i64(int64(uint64(j)>>50))|r
*_u8(a,uint32(h)+1)=uint8(eL)
eM=base.I32_wrap_i64(int64(uint64(j)>>57))|r
*_u8(a,uint32(h))=uint8(eM)
cK=9
Y:bp=cK
m:s=bp+bg
aY= *_i64(a,uint32(c)+8)
cL= *_i32(a,uint32(c)+48)
if cL==0{goto n
}
gY= *_i64(a,uint32(cL)+8)
if aY!=gY{goto n
}
cM=0
*_i32(a,uint32(b)+44)=cM
*_i64(a,uint32(b)+24)=0
g=c
bq=cM
br=8
Z:gZ= *_i64(a,uint32(g)+8)
if gZ!=aY{cS=g
cT=bq
bs=br
goto aa
}
*_i32(a,uint32(g)+40)=0
dW=0
*_i64(a,uint32(g)+32)=dW
eN= *_i32(a,uint32(g)+16)
eO= *_i32(a,uint32(g)+24)
cN=eN+eO
*_i32(a,uint32(g)+44)=cN
cO= *_i32(a,uint32(g)+48)
eP= *_i32(a,uint32(g)+20)
eQ=Fn24092(m,cN,eP,g+40,g+32)
a=m.M
eR= *_i32(a,uint32(g)+20)
b3= *_i64(a,uint32(g)+32)
if dW<=b3{goto ab
}
ac:cQ=bq+1
cR=br+eR+10
if cO!=0{g=cO
bq=cQ
br=cR
goto Z
}
cS=0
cT=cQ
bs=cR
aa:k= *_i32(a,uint32(b)+44)
if k!=0{goto ad
}
ae: *_i32(a,uint32(l0)+44)=267
cV= *_i32(a,uint32(l0))
eS= *_i32(a,uint32(cV)+12)
*_i32(a,uint32(b))=eS
Fn24032(m,cV,9593061,b)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
w=s
x=b
b:b0= *_i32(a,uint32(l1))
if b0!=0{goto af
}
ag: *_i32(a,uint32(l1)+8)=0
*_i64(a,uint32(l1))=0
b1= *_i32(a,uint32(x)+32)
if b1!=0{goto ah
}
ai: *_i64(a,uint32(w+q))=0
*_i32(a,uint32(l1)+8)=cx
*_i32(a,uint32(l1)+4)=w
*_i32(a,uint32(l1))=q
aV=x
c:m.G0=aV+944
return
C:base.Wasm_trap_unreachable()
for{}
D:base.MemoryFill(m,b+48,int32(0),cd)
goto E
F:aZ= *_i32(a,uint32(l1))
*_i32(a,uint32(f)+16)=aZ
a0=ce+aZ
*_i32(a,uint32(f))=a0
ec=m.G0
y=ec-16
m.G0=y
ed= *_i32(a,uint32(f)+20)
ee= *_i32(a,uint32(f)+24)
a1=ed+(aZ+ee)
if uint32(a0)<=uint32(a1){goto aj
}
ef=Fn24086(m,a1,y)
a=m.M
gR= *_i64(a,uint32(f)+8)
gS= *_i64(a,uint32(y))
*_i64(a,uint32(f)+8)=gR+gS
z=ef+a1
a2=int32(*_u8(a,uint32(z)))
cf=base.I32_extend8_s(a2)
if cf<0{goto ak
}
cj=1
*_i32(a,uint32(f)+24)=cj
a5=int32(uint32(cf&254)>>(uint(cj)%32))
al: *_i32(a,uint32(f)+20)=a5
if uint32(a5+z)<=uint32(a0){goto am
}
ck=0
an: *_i32(a,uint32(f)+16)=ck
ao:m.G0=y+16
goto G
aj: *_i32(a,uint32(f)+16)=0
goto ao
ak:cg=int32(*_i8(a,uint32(z)+1))
ch=cg&255
if 0<=cg{goto ap
}
ci=int32(*_i8(a,uint32(z)+2))
if 0<=ci{goto aq
}
eg=Fn24086(m,z,y+8)
a=m.M
eh= *_i32(a,uint32(y)+8)
a3=eh&2147483647
a4=eg
o: *_i32(a,uint32(f)+24)=a4
a5=int32(uint32(a3)>>1)
goto al
ap:a3=a2<<7&16256|ch
a4=2
goto o
aq:a3=ch<<7&16256|a2<<14&2080768|ci
a4=3
goto o
am:ck=z
goto an
I: *_i32(a,uint32(d)+16)=0
goto N
J:co=int32(*_i8(a,uint32(B)+1))
cp=co&255
if 0<=co{goto ar
}
cq=int32(*_i8(a,uint32(B)+2))
if 0<=cq{goto as
}
em=Fn24086(m,B,A+8)
a=m.M
en= *_i32(a,uint32(A)+8)
bb=en&2147483647
bc=em
p: *_i32(a,uint32(d)+24)=bc
bd=int32(uint32(bb)>>1)
goto K
ar:bb=ba<<7&16256|cp
bc=2
goto p
as:bb=cp<<7&16256|ba<<14&2080768|cq
bc=3
goto p
L:cs=B
goto M
O:aj=0
ak=ct
goto d
at:aj=ai
ak=ah+48
goto d
Q:gW= *_i64(a,uint32(ai)+8)
if gW<dT{ah=ai
goto P
}
goto at
l: *_i32(a,uint32(l0)+44)=7
aV=b
goto c
R:q=ca
cx=0
goto T
a:return
au:w=bY
x=b
goto b
V: *_u8(a,uint32(h))=uint8(j)
bp=1
goto m
W:cz=base.I32_wrap_i64(j)
eu=cz&127
*_u8(a,uint32(h)+1)=uint8(eu)
ev=int32(uint32(cz)>>7)|128
*_u8(a,uint32(h))=uint8(ev)
bp=2
goto m
X:ew=m.G0
P=ew-16
b2=j
Q=1
bh=P+3
al=0
av:ex=base.I32_wrap_i64(b2)|128
*_u8(a,uint32(al+(P+6)))=uint8(ex)
bi=1
bj=al+bi
dV=int64(uint64(b2)>>7)
if dV!=0{b2=dV
Q=Q+bi
bh=bh+bi
al=bj
goto av
}
ey=int32(*_u8(a,uint32(P)+6))
ez=ey&127
*_u8(a,uint32(P)+6)=uint8(ez)
cA=Q&3
cB=0
if 4<=uint32(Q){goto aw
}
cG=al
cH=cB
ax:bl=h+cH
bm=P+6+cG
cI=cA
ay:eE=int32(*_u8(a,uint32(bm)))
*_u8(a,uint32(bl))=uint8(eE)
bn=1
cJ=cI-bn
if cJ!=0{bl=bl+bn
bm=bm-bn
cI=cJ
goto ay
}
az:cK=bj
goto Y
aw:C=bh
bk=cB
aA:am=h+bk
cC=3
eA=int32(*_u8(a,uint32(C+cC)))
*_u8(a,uint32(am))=uint8(eA)
cD=1
cE=2
eB=int32(*_u8(a,uint32(C+cE)))
*_u8(a,uint32(am+cD))=uint8(eB)
eC=int32(*_u8(a,uint32(C+cD)))
*_u8(a,uint32(am+cE))=uint8(eC)
eD=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(am+cC))=uint8(eD)
cF=4
an=bk+cF
if Q&-4!=an{C=C-cF
bk=an
goto aA
}
if cA==0{goto az
}
cG=an^ -1+bj
cH=an
goto ax
q:if bZ!=0{bg=bY
c=bZ
dU=aY
goto U
}
goto au
r:gw= *_i32(a,uint32(b)+44)
bY=dS
bZ=gw
goto q
n:gm= *_i32(a,uint32(c)+24)
gn= *_i32(a,uint32(c)+20)
dG=gm+gn
if dG!=0{goto aB
}
aC:dH= *_i32(a,uint32(c)+24)
dI= *_i32(a,uint32(c)+20)
gq=m.G0
J=gq-16
m.G0=J
gr= *_i32(a,uint32(c)+16)
bT=dI+(gr+dH)
dJ= *_i32(a,uint32(c))
if uint32(dJ)<=uint32(bT){goto aD
}
gs=Fn24086(m,bT,J)
a=m.M
hd= *_i64(a,uint32(c)+8)
he= *_i64(a,uint32(J))
*_i64(a,uint32(c)+8)=hd+he
K=gs+bT
bU=int32(*_u8(a,uint32(K)))
dK=base.I32_extend8_s(bU)
if dK<0{goto aE
}
dO=1
*_i32(a,uint32(c)+24)=dO
bX=int32(uint32(dK&254)>>(uint(dO)%32))
aF: *_i32(a,uint32(c)+20)=bX
if uint32(bX+K)<=uint32(dJ){goto aG
}
dP=0
aH: *_i32(a,uint32(c)+16)=dP
aI:m.G0=J+16
L= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+44)=L
dQ=dH+(s+dI)
gv= *_i32(a,uint32(c)+16)
if gv==0{bY=dQ
bZ=L
goto q
}
dR=b+44
if L==0{goto aJ
}
d8= *_i64(a,uint32(c)+8)
hf= *_i64(a,uint32(L)+8)
if d8<=hf{aT=L
aU=dR
goto e
}
aR=L
aK:aS= *_i32(a,uint32(aR)+48)
if aS!=0{goto aL
}
aT=0
aU=aR+48
e: *_i32(a,uint32(c)+48)=aT
*_i32(a,uint32(aU))=c
dS=dQ
goto r
ab:cP=b+44
ao= *_i32(a,uint32(b)+44)
if ao==0{goto aM
}
g0= *_i64(a,uint32(ao)+32)
if b3<=g0{ar=ao
as=cP
goto f
}
ap=ao
aN:aq= *_i32(a,uint32(ap)+48)
if aq!=0{goto aO
}
ar=0
as=ap+48
f: *_i32(a,uint32(g)+48)=ar
*_i32(a,uint32(as))=g
goto ac
aM:ar=0
as=cP
goto f
aP:ar=aq
as=ap+48
goto f
aO:g1= *_i64(a,uint32(aq)+32)
if g1<b3{ap=aq
goto aN
}
goto aP
aQ:bt= *_i32(a,uint32(b)+40)
cW=cT*10+bs
if uint32(bt)<uint32(cW){goto aR
}
v=cU
aS: *_i32(a,uint32(b)+44)=v
*_i32(a,uint32(b)+36)=0
l=b+32
cZ=b+24
Y= *_i64(a,uint32(k)+32)
b4= *_i64(a,uint32(cZ))
if b4<=Y{goto aT
}
aU:fc= *_i32(a,uint32(k)+44)
fd= *_i32(a,uint32(k)+20)
fe=Fn24092(m,fc,fd,k+40,k+32)
a=m.M
b5= *_i64(a,uint32(k)+32)
if 0<=b5{goto aV
}
R=v
aW:fg= *_i32(a,uint32(R)+48)
if fg!=0{goto aX
}
E=R
aY:O= *_i64(a,uint32(E)+32)
g7= *_i64(a,uint32(b)+24)
if O!=g7{goto aZ
}
a0:aH= *_i32(a,uint32(b)+36)
fM= *_i32(a,uint32(E)+20)
fN= *_i32(a,uint32(E)+40)
T=fM-fN
dj=aH+T
if bs-8<dj{goto a1
}
i=s+q
F=dj<<1
if uint32(F)<=127{goto a2
}
if uint32(F)<=16383{goto a3
}
p=base.I64_extend_i32_s(F)
if uint64(p)<=72057594037927935{goto a4
}
*_u8(a,uint32(i)+8)=uint8(p)
bL=base.I32_wrap_i64(p)
u=128
f2=int32(uint32(bL)>>8)|u
*_u8(a,uint32(i)+7)=uint8(f2)
f3=int32(uint32(bL)>>15)|u
*_u8(a,uint32(i)+6)=uint8(f3)
f4=int32(uint32(bL)>>22)|u
*_u8(a,uint32(i)+5)=uint8(f4)
f5=base.I32_wrap_i64(int64(uint64(p)>>29))|u
*_u8(a,uint32(i)+4)=uint8(f5)
f6=base.I32_wrap_i64(int64(uint64(p)>>36))|u
*_u8(a,uint32(i)+3)=uint8(f6)
f7=base.I32_wrap_i64(int64(uint64(p)>>43))|u
*_u8(a,uint32(i)+2)=uint8(f7)
f8=base.I32_wrap_i64(int64(uint64(p)>>50))|u
*_u8(a,uint32(i)+1)=uint8(f8)
f9=base.I32_wrap_i64(int64(uint64(p)>>57))|u
*_u8(a,uint32(i))=uint8(f9)
dv=9
a5:bM=dv
s:dw=bM+s
if aH!=0{goto a6
}
a7:bN=aH+dw
if 0<T{goto a8
}
dx=bN
a9: *_i32(a,uint32(b)+44)=cS
aL=0
ba:e=b+48+aL*56
gd= *_i32(a,uint32(e)+16)
if gd==0{goto g
}
g8= *_i64(a,uint32(e)+8)
if g8!=aY{goto g
}
ge=m.G0
H=ge-16
m.G0=H
gf= *_i32(a,uint32(e)+20)
gg= *_i32(a,uint32(e)+16)
gh= *_i32(a,uint32(e)+24)
bO=gf+(gg+gh)
dy= *_i32(a,uint32(e))
if uint32(dy)<=uint32(bO){goto bb
}
gi=Fn24086(m,bO,H)
a=m.M
g9= *_i64(a,uint32(e)+8)
ha= *_i64(a,uint32(H))
*_i64(a,uint32(e)+8)=g9+ha
I=gi+bO
bP=int32(*_u8(a,uint32(I)))
dz=base.I32_extend8_s(bP)
if dz<0{goto bc
}
dD=1
*_i32(a,uint32(e)+24)=dD
bS=int32(uint32(dz&254)>>(uint(dD)%32))
bd: *_i32(a,uint32(e)+20)=bS
if uint32(bS+I)<=uint32(dy){goto be
}
dE=0
bf: *_i32(a,uint32(e)+16)=dE
bg:m.G0=H+16
gl= *_i32(a,uint32(e)+16)
if gl==0{goto g
}
dF=b+44
aM= *_i32(a,uint32(b)+44)
if aM==0{goto bh
}
d7= *_i64(a,uint32(e)+8)
hb= *_i64(a,uint32(aM)+8)
if d7<=hb{aP=aM
aQ=dF
goto h
}
aN=aM
bi:aO= *_i32(a,uint32(aN)+48)
if aO!=0{goto bj
}
aP=0
aQ=aN+48
h: *_i32(a,uint32(e)+48)=aP
*_i32(a,uint32(aQ))=e
g:if l2!=aL{aL=aL+1
goto ba
}
dS=dx
goto r
ad:cU= *_i32(a,uint32(k)+48)
if cU!=0{goto aQ
}
goto ae
t: *_i32(a,uint32(l0)+44)=7
w=s
x=b
goto b
aR:if bt!=0{goto bk
}
cX=64
bl:X=base.I64_extend_i32_s(cX)
bm:if uint64(X)<uint64(base.I64_extend_i32_u(cW)){X=X<<1
goto bm
}
eU= *_i32(a,uint32(b)+32)
eV=Fn22857(m)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if eV!=0{goto t
}
cY=Fn22861(m,eU,X)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
if cY==0{goto t
}
*_i32(a,uint32(b)+32)=cY
*_u32(a,uint32(b)+40)=uint32(X)
eY= *_i32(a,uint32(k)+48)
v=eY
goto aS
bk:cX=bt
goto bl
aT:dX=9223372032559808512
dY=Y&dX
if dY==b4&dX{goto bn
}
bu=1
c0= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=c0+bu
e0= *_i32(a,uint32(l))
*_u8(a,uint32(c0+e0))=uint8(bu)
e1= *_i32(a,uint32(l))
e2= *_i32(a,uint32(l)+4)
at=e1+e2
Z=Y>>32
if uint64(Z)<=127{goto bo
}
if uint64(Z)<=16383{goto bp
}
e5=Fn23282(m,at,Z)
a=m.M
bv=e5
u:e6= *_i32(a,uint32(l)+4)
c2=e6+bv
*_i32(a,uint32(l)+4)=c2
c3=c2
dZ=dY
bq:e7= *_i32(a,uint32(l))
au=e7+c3
aa=Y-dZ+2
if uint64(aa)<=127{goto br
}
if uint64(aa)<=16383{goto bs
}
fa=Fn23282(m,au,aa)
a=m.M
bw=fa
v: *_i64(a,uint32(cZ))=Y
fb= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=fb+bw
goto aU
bn:eZ= *_i32(a,uint32(l)+4)
c3=eZ
dZ=b4
goto bq
bo: *_u8(a,uint32(at))=uint8(Z)
bv=bu
goto u
bp:c1=base.I32_wrap_i64(Z)
e3=c1&127
*_u8(a,uint32(at)+1)=uint8(e3)
e4=int32(uint32(c1)>>7)|128
*_u8(a,uint32(at))=uint8(e4)
bv=2
goto u
br: *_u8(a,uint32(au))=uint8(aa)
bw=1
goto v
bs:c4=base.I32_wrap_i64(aa)
e8=c4&127
*_u8(a,uint32(au)+1)=uint8(e8)
e9=int32(uint32(c4)>>7)|128
*_u8(a,uint32(au))=uint8(e9)
bw=2
goto v
aV:c5=b+44
if v==0{goto bt
}
g2= *_i64(a,uint32(v)+32)
if b5<=g2{ax=v
ay=c5
goto i
}
av=v
bu:aw= *_i32(a,uint32(av)+48)
if aw!=0{goto bv
}
ax=0
ay=av+48
i: *_i32(a,uint32(k)+48)=ax
*_i32(a,uint32(ay))=k
ff= *_i32(a,uint32(b)+44)
R=ff
goto aW
bt:ax=0
ay=c5
goto i
bw:ax=aw
ay=av+48
goto i
bv:g3= *_i64(a,uint32(aw)+32)
if g3<b5{av=aw
goto bu
}
goto bw
aX:t=R
bx=R+48
bx:N= *_i64(a,uint32(t)+32)
g4= *_i64(a,uint32(b)+24)
if N!=g4{goto by
}
bz:fu= *_i32(a,uint32(t)+44)
fv= *_i32(a,uint32(t)+20)
fw=Fn24092(m,fu,fv,t+40,t+32)
a=m.M
D= *_i32(a,uint32(bx))
*_i32(a,uint32(b)+44)=D
b7= *_i64(a,uint32(t)+32)
if b7<0{goto bA
}
dc=b+44
if D==0{goto bB
}
g5= *_i64(a,uint32(D)+32)
if b7<=g5{aD=D
aE=dc
goto j
}
aB=D
bC:aC= *_i32(a,uint32(aB)+48)
if aC!=0{goto bD
}
aD=0
aE=aB+48
j: *_i32(a,uint32(bx))=aD
*_i32(a,uint32(aE))=t
fx= *_i32(a,uint32(b)+44)
S=fx
bE:fy= *_i32(a,uint32(S)+48)
if fy!=0{t=S
bx=S+48
goto bx
}
E=S
goto aY
by:n=b+32
c6=b+24
b6= *_i64(a,uint32(c6))
if b6<=N{goto bF
}
bG:goto bz
bF:d0=9223372032559808512
d1=N&d0
if d1==b6&d0{goto bH
}
by=1
c7= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=c7+by
fi= *_i32(a,uint32(n))
*_u8(a,uint32(c7+fi))=uint8(by)
fj= *_i32(a,uint32(n))
fk= *_i32(a,uint32(n)+4)
az=fj+fk
ab=N>>32
if uint64(ab)<=127{goto bI
}
if uint64(ab)<=16383{goto bJ
}
fn=Fn23282(m,az,ab)
a=m.M
bz=fn
w:fo= *_i32(a,uint32(n)+4)
c9=fo+bz
*_i32(a,uint32(n)+4)=c9
da=c9
d2=d1
bK:fp= *_i32(a,uint32(n))
aA=fp+da
ac=N-d2+2
if uint64(ac)<=127{goto bL
}
if uint64(ac)<=16383{goto bM
}
fs=Fn23282(m,aA,ac)
a=m.M
bA=fs
x: *_i64(a,uint32(c6))=N
ft= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=ft+bA
goto bG
bH:fh= *_i32(a,uint32(n)+4)
da=fh
d2=b6
goto bK
bI: *_u8(a,uint32(az))=uint8(ab)
bz=by
goto w
bJ:c8=base.I32_wrap_i64(ab)
fl=c8&127
*_u8(a,uint32(az)+1)=uint8(fl)
fm=int32(uint32(c8)>>7)|128
*_u8(a,uint32(az))=uint8(fm)
bz=2
goto w
bL: *_u8(a,uint32(aA))=uint8(ac)
bA=1
goto x
bM:db=base.I32_wrap_i64(ac)
fq=db&127
*_u8(a,uint32(aA)+1)=uint8(fq)
fr=int32(uint32(db)>>7)|128
*_u8(a,uint32(aA))=uint8(fr)
bA=2
goto x
bA:S=D
goto bE
bB:aD=0
aE=dc
goto j
bN:aD=aC
aE=aB+48
goto j
bD:g6= *_i64(a,uint32(aC)+32)
if g6<b7{aB=aC
goto bC
}
goto bN
aZ:o=b+32
dd=b+24
b8= *_i64(a,uint32(dd))
if b8<=O{goto bO
}
bP:goto a0
bO:d3=9223372032559808512
d4=O&d3
if d4==b8&d3{goto bQ
}
bB=1
de= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=de+bB
fA= *_i32(a,uint32(o))
*_u8(a,uint32(de+fA))=uint8(bB)
fB= *_i32(a,uint32(o))
fC= *_i32(a,uint32(o)+4)
aF=fB+fC
ad=O>>32
if uint64(ad)<=127{goto bR
}
if uint64(ad)<=16383{goto bS
}
fF=Fn23282(m,aF,ad)
a=m.M
bC=fF
y:fG= *_i32(a,uint32(o)+4)
dg=fG+bC
*_i32(a,uint32(o)+4)=dg
dh=dg
d5=d4
bT:fH= *_i32(a,uint32(o))
aG=fH+dh
ae=O-d5+2
if uint64(ae)<=127{goto bU
}
if uint64(ae)<=16383{goto bV
}
fK=Fn23282(m,aG,ae)
a=m.M
bD=fK
z: *_i64(a,uint32(dd))=O
fL= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=fL+bD
goto bP
bQ:fz= *_i32(a,uint32(o)+4)
dh=fz
d5=b8
goto bT
bR: *_u8(a,uint32(aF))=uint8(ad)
bC=bB
goto y
bS:df=base.I32_wrap_i64(ad)
fD=df&127
*_u8(a,uint32(aF)+1)=uint8(fD)
fE=int32(uint32(df)>>7)|128
*_u8(a,uint32(aF))=uint8(fE)
bC=2
goto y
bU: *_u8(a,uint32(aG))=uint8(ae)
bD=1
goto z
bV:di=base.I32_wrap_i64(ae)
fI=di&127
*_u8(a,uint32(aG)+1)=uint8(fI)
fJ=int32(uint32(di)>>7)|128
*_u8(a,uint32(aG))=uint8(fJ)
bD=2
goto z
a1:fO= *_i32(a,uint32(l0)+44)
if fO!=0{w=s
x=b
goto b
}
*_i32(a,uint32(l0)+44)=267
dk= *_i32(a,uint32(l0))
fP= *_i32(a,uint32(dk)+12)
*_i32(a,uint32(b)+16)=fP
Fn24032(m,dk,9593061,b+16)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
w=s
x=b
goto b
a2: *_u8(a,uint32(i))=uint8(F)
bM=1
goto s
a3:fR=F&126
*_u8(a,uint32(i)+1)=uint8(fR)
fS=int32(uint32(F)>>7)|128
*_u8(a,uint32(i))=uint8(fS)
bM=2
goto s
a4:fT=m.G0
U=fT-16
b9=p
V=1
bE=U+3
aI=0
bW:fU=base.I32_wrap_i64(b9)|128
*_u8(a,uint32(aI+(U+6)))=uint8(fU)
bF=1
bG=aI+bF
d6=int64(uint64(b9)>>7)
if d6!=0{b9=d6
V=V+bF
bE=bE+bF
aI=bG
goto bW
}
fV=int32(*_u8(a,uint32(U)+6))
fW=fV&127
*_u8(a,uint32(U)+6)=uint8(fW)
dl=V&3
dm=0
if 4<=uint32(V){goto bX
}
dr=aI
ds=dm
bY:bI=i+ds
bJ=U+6+dr
dt=dl
bZ:f1=int32(*_u8(a,uint32(bJ)))
*_u8(a,uint32(bI))=uint8(f1)
bK=1
du=dt-bK
if du!=0{bI=bI+bK
bJ=bJ-bK
dt=du
goto bZ
}
b0:dv=bG
goto a5
bX:G=bE
bH=dm
b1:aJ=i+bH
dn=3
fX=int32(*_u8(a,uint32(G+dn)))
*_u8(a,uint32(aJ))=uint8(fX)
do=1
dp=2
fY=int32(*_u8(a,uint32(G+dp)))
*_u8(a,uint32(aJ+do))=uint8(fY)
fZ=int32(*_u8(a,uint32(G+do)))
*_u8(a,uint32(aJ+dp))=uint8(fZ)
f0=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(aJ+dn))=uint8(f0)
dq=4
aK=bH+dq
if V&-4!=aK{G=G-dq
bH=aK
goto b1
}
if dl==0{goto b0
}
dr=aK^ -1+bG
ds=aK
goto bY
a6:ga= *_i32(a,uint32(b)+32)
base.MemoryCopy(m,dw+q,ga,aH)
goto a7
a8:if T!=0{goto b2
}
b3:dx=bN+T
goto a9
b2:gb= *_i32(a,uint32(E)+44)
gc= *_i32(a,uint32(E)+40)
base.MemoryCopy(m,bN+q,gb+gc,T)
goto b3
bb: *_i32(a,uint32(e)+16)=0
goto bg
bc:dA=int32(*_i8(a,uint32(I)+1))
dB=dA&255
if 0<=dA{goto b4
}
dC=int32(*_i8(a,uint32(I)+2))
if 0<=dC{goto b5
}
gj=Fn24086(m,I,H+8)
a=m.M
gk= *_i32(a,uint32(H)+8)
bQ=gk&2147483647
bR=gj
A: *_i32(a,uint32(e)+24)=bR
bS=int32(uint32(bQ)>>1)
goto bd
b4:bQ=bP<<7&16256|dB
bR=2
goto A
b5:bQ=dB<<7&16256|bP<<14&2080768|dC
bR=3
goto A
be:dE=I
goto bf
bh:aP=0
aQ=dF
goto h
b6:aP=aO
aQ=aN+48
goto h
bj:hc= *_i64(a,uint32(aO)+8)
if hc<d7{aN=aO
goto bi
}
goto b6
aB:gp= *_i32(a,uint32(c)+16)
base.MemoryCopy(m,s+q,gp,dG)
goto aC
aD: *_i32(a,uint32(c)+16)=0
goto aI
aE:dL=int32(*_i8(a,uint32(K)+1))
dM=dL&255
if 0<=dL{goto b7
}
dN=int32(*_i8(a,uint32(K)+2))
if 0<=dN{goto b8
}
gt=Fn24086(m,K,J+8)
a=m.M
gu= *_i32(a,uint32(J)+8)
bV=gu&2147483647
bW=gt
B: *_i32(a,uint32(c)+24)=bW
bX=int32(uint32(bV)>>1)
goto aF
b7:bV=bU<<7&16256|dM
bW=2
goto B
b8:bV=dM<<7&16256|bU<<14&2080768|dN
bW=3
goto B
aG:dP=K
goto aH
aJ:aT=0
aU=dR
goto e
b9:aT=aS
aU=aR+48
goto e
aL:hg= *_i64(a,uint32(aS)+8)
if hg<d8{aR=aS
goto aK
}
goto b9
af:gx= *(*int32)(unsafe.Add(a,_consts[96]))
if gx!=0{goto ca
}
cb:gF= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[gF].(func(*base.Module,int32))(m,b0)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
goto ag
ca:gy= *(*int32)(unsafe.Add(a,_consts[98]))
gz=m.T0[gy].(func(*base.Module,int32)int32)(m,b0)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
gB=28166848
gC= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=gC-gz
gD=28166884
gE= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=gE-1
goto cb
ah:gH= *(*int32)(unsafe.Add(a,_consts[96]))
if gH!=0{goto cc
}
cd:gP= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[gP].(func(*base.Module,int32))(m,b1)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
goto ai
cc:gI= *(*int32)(unsafe.Add(a,_consts[98]))
gJ=m.T0[gI].(func(*base.Module,int32)int32)(m,b1)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
gL=28166848
gM= *(*int32)(unsafe.Add(a,_consts[99]))
*(*int32)(unsafe.Add(a,_consts[99]))=gM-gJ
gN=28166884
gO= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=gO-1
goto cd
}
func Fn25850(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aH,d,C,g,f,aI,aJ,P,Q,aK,aL,aM,aN,R,aO,cp int32
var v,S,T,w,cq,aP,aQ,aR,aS,U,V,aT,aU,x,aV,D int32
var cr,E,F,W,G,aW,aX,cs,ct,aY,aZ,t,e,u,a0,a1 int32
var c,q,r,a2,b,cu,cv,cw,H,a3,X,Y,a4,cx,a5,cy int32
var cz,a6,cA,I,a7,cB,a8,Z,J,a9,ba,bb,cC,cD,aa,bc int32
var cE,s,bd,ab,ac,ad,ae,af,ag,ah,be,ai,aj,cF,bf,bg int32
var bh,bi,ak,bj,al,h,i,bk,cG,bl,cH,bm,cI,bn,cJ,bo int32
var cK,bp,cL,bq,cM,br,cN,am,bs,bt,bu,an,ao,bv,bw,y int32
var bx,by,K,cO,z,bz,bA,bB,j,k,bC,cP,bD,cQ,bE,cR int32
var bF,cS,bG,cT,bH,cU,bI,cV,bJ,cW,ap,bK,L,aq,ar,bL int32
var N,bM,bN,bO,as,bP,cX,cY,cZ,c0,c1,bQ,bR,at,au,av int32
var aw,ax,ay,bS,az,aA,c2,bT,bU,bV,bW,aB,bX,aC,l,n int32
var bY,c3,bZ,c4,b0,c5,b1,c6,b2,c7,b3,c8,b4,c9,b5,da int32
var aD,b6,b7,b8,aE,aF,b9,ca,A,cb,cc,O,db,B,cd,ce int32
var cf,o,p,cg,dc,ch,dd,ci,de,cj,df,ck,dg,cl,dh,cm int32
var di,cn,dj,aG,co int32
aH=0
d=int32(*_u8(a,uint32(l0)+447))
if d!=0{goto i
}
Fn25806(m,l0,8649099)
a=m.M
cY=m.ExcPending
if cY!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a:return
j:bQ=c-4
bR=2
at=(int32(uint32(bQ)>>(uint(bR)%32))+1)&7
au=q
av=r
aw=(f-U)*t-b
ax=e
ay=0
k:if at==0{goto l
}
bS=at
az=au
aA=av
m:c2= *_i32(a,uint32(az))
*_i32(a,uint32(aA))=c2
bT=4
bU=aA+bT
bV=az+bT
bW=bS-1
if bW!=0{bS=bW
az=bV
aA=bU
goto m
}
aB=bU
bX=c-at<<(uint(bR)%32)
aC=bV
n:if base.B2i32(uint32(bQ)<28)==0{goto o
}
aE=aC
aF=aB
p:if uint32(ax)<=uint32(b){goto a
}
b9=aF+s
ca=aE+s
A=ax-b
if uint32(c)<=uint32(A){au=ca
av=b9
aw=aw-b
ax=A
ay=ay+1
goto k
}
if A&7!=0{goto q
}
cd=ca
ce=b9
cf=A
r:if 4294967288<uint32(b-e+b*ay){goto a
}
o=cd
p=ce
cg=cf
s:dc=int32(*_u8(a,uint32(o)))
*_u8(a,uint32(p))=uint8(dc)
ch=1
dd=int32(*_u8(a,uint32(o+ch)))
*_u8(a,uint32(p+ch))=uint8(dd)
ci=2
de=int32(*_u8(a,uint32(o+ci)))
*_u8(a,uint32(p+ci))=uint8(de)
cj=3
df=int32(*_u8(a,uint32(o+cj)))
*_u8(a,uint32(p+cj))=uint8(df)
ck=4
dg=int32(*_u8(a,uint32(o+ck)))
*_u8(a,uint32(p+ck))=uint8(dg)
cl=5
dh=int32(*_u8(a,uint32(o+cl)))
*_u8(a,uint32(p+cl))=uint8(dh)
cm=6
di=int32(*_u8(a,uint32(o+cm)))
*_u8(a,uint32(p+cm))=uint8(di)
cn=7
dj=int32(*_u8(a,uint32(o+cn)))
*_u8(a,uint32(p+cn))=uint8(dj)
aG=8
co=cg-aG
if co!=0{o=o+aG
p=p+aG
cg=co
goto s
}
goto a
t:Fn25806(m,l0,8822672)
a=m.M
c1=m.ExcPending
if c1!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
u:Fn25806(m,l0,8647619)
a=m.M
c0=m.ExcPending
if c0!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
v:Fn25806(m,l0,8646424)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
i:C= *_i32(a,uint32(l0)+396)
g=int32(*_u8(a,uint32(l0)+437))
f= *_i32(a,uint32(l0)+360)
aI= *_i32(a,uint32(l0)+408)
if aI!=0{goto w
}
x:if f==0{goto u
}
P=f*d
Q=P&7
if Q==0{goto y
}
aK=3
aL=7
if uint32(aL)<uint32(d){goto z
}
aM=int32(uint32(P+aL)>>(uint(aK)%32))
A:aN=1
R=l1+aM-aN
aO=int32(*_u8(a,uint32(R)))
cp=int32(*_u8(a,uint32(l0)+226))
if cp&aN!=0{v=R
S=aO
T=int32(255)<<(uint(Q)%32)
goto f
}
v=R
S=aO
T=int32(base.Ui32(int32(255))>>(uint(Q)%32))
f:w=C+1
cq=int32(*_u8(a,uint32(l0)+436))
if cq==0{goto c
}
aP= *_i32(a,uint32(l0)+224)
if aP&2==0{goto c
}
if 5<uint32(g){goto c
}
switch l2{case 0:goto B
case 1:goto C
default:}
c:bN=3
bO=7
if uint32(bO)<uint32(d){goto D
}
as=int32(uint32(P+bO)>>(uint(bN)%32))
E:if as==0{goto g
}
base.MemoryCopy(m,l1,w,as)
g:if v==0{goto a
}
bP=int32(*_u8(a,uint32(v)))
cX=(S^bP)&T^bP
*_u8(a,uint32(v))=uint8(cX)
goto a
w:if 8<=uint32(d){goto F
}
aJ=int32(uint32(f*d+7)>>3)
G:if aJ!=aI{goto v
}
goto x
F:aJ=f*int32(uint32(d)>>3)
goto G
y:v=aH
S=aH
T=0
goto f
z:aM=f*int32(uint32(d)>>(uint(aK)%32))
goto A
h:aS=1
U=aR<<(uint(int32(uint32(g+aS)>>(uint(aS)%32))^3)%32)
V=U&7
if uint32(f)<=uint32(V){goto a
}
if uint32(d)<=7{goto H
}
if d&7!=0{goto t
}
t=int32(uint32(d)>>3)
e=t*(f-V)
u=V*t
if l2!=0{goto I
}
c=t
J:q=w+u
r=l1+u
a2=1
b=t<<(uint(int32(uint32(g^6)>>(uint(a2)%32)))%32)
switch c-a2{case 0:goto K
case 1:goto L
case 2:goto M
default:}
if 15<uint32(c){goto d
}
if r&1!=0{goto d
}
if int32(int64(q|c)|int64(b))&1!=0{goto d
}
s=b-c
if int32(int64(q|r|c)|int64(b))&2==0{goto j
}
bd=c-2
ab=1
ac=(int32(uint32(bd)>>(uint(ab)%32))+ab)&7
ad=q
ae=r
af=(f-U)*t-b
ag=e
ah=0
N:if ac==0{goto O
}
be=ac
ai=ad
aj=ae
P:cF=int32(*_u16(a,uint32(ai)))
*_u16(a,uint32(aj))=uint16(cF)
bf=2
bg=aj+bf
bh=ai+bf
bi=be-1
if bi!=0{be=bi
ai=bh
aj=bg
goto P
}
ak=bg
bj=c-ac<<(uint(ab)%32)
al=bh
Q:if base.B2i32(uint32(bd)<14)==0{goto R
}
an=al
ao=ak
S:if uint32(ag)<=uint32(b){goto a
}
bv=ao+s
bw=an+s
y=ag-b
if uint32(c)<=uint32(y){ad=bw
ae=bv
af=af-b
ag=y
ah=ah+1
goto N
}
if y&7!=0{goto T
}
bz=bw
bA=bv
bB=y
U:if 4294967288<uint32(b-e+b*ah){goto a
}
j=bz
k=bA
bC=bB
V:cP=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(k))=uint8(cP)
bD=1
cQ=int32(*_u8(a,uint32(j+bD)))
*_u8(a,uint32(k+bD))=uint8(cQ)
bE=2
cR=int32(*_u8(a,uint32(j+bE)))
*_u8(a,uint32(k+bE))=uint8(cR)
bF=3
cS=int32(*_u8(a,uint32(j+bF)))
*_u8(a,uint32(k+bF))=uint8(cS)
bG=4
cT=int32(*_u8(a,uint32(j+bG)))
*_u8(a,uint32(k+bG))=uint8(cT)
bH=5
cU=int32(*_u8(a,uint32(j+bH)))
*_u8(a,uint32(k+bH))=uint8(cU)
bI=6
cV=int32(*_u8(a,uint32(j+bI)))
*_u8(a,uint32(k+bI))=uint8(cV)
bJ=7
cW=int32(*_u8(a,uint32(j+bJ)))
*_u8(a,uint32(k+bJ))=uint8(cW)
ap=8
bK=bC-ap
if bK!=0{j=j+ap
k=k+ap
bC=bK
goto V
}
goto a
C:aQ=1
if g&aQ==0{goto c
}
aR=aQ
goto h
B:aR=g&1
goto h
H:aT=2
if d==aT{goto W
}
aU=aT
X:if d!=1{goto Y
}
x=0
Z:aV=base.I32_div_u_s(int32(8),d)
if aP&65536!=0{goto aa
}
if l2!=0{D=x*12+g<<1&508+24778596
goto e
}
D=x*24+g<<2+24778488
e:cr= *_i32(a,uint32(D))
E=cr
F=l1
W=f
G=w
ab:aW=E&255
if aW!=0{goto ac
}
ad:if uint32(W)<=uint32(aV){goto g
}
aZ=1
E=base.I32_rotl(E,int32(24))
F=F+aZ
W=W-aV
G=G+aZ
goto ab
W:aU=1
goto X
Y:x=aU
goto Z
aa:if l2!=0{D=x*12+g<<1&508+24778560
goto e
}
D=x*24+g<<2+24778416
goto e
ac:if aW!=255{goto ae
}
ct=int32(*_u8(a,uint32(G)))
aY=ct
af: *_u8(a,uint32(F))=uint8(aY)
goto ad
ae:aX=int32(*_u8(a,uint32(F)))
cs=int32(*_u8(a,uint32(G)))
aY=E&(aX^cs)^aX
goto af
I:a0=t<<(uint(int32(uint32(6-g)>>1))%32)
if uint32(a0)<uint32(e){goto ag
}
a1=e
ah:c=a1
goto J
ag:a1=a0
goto ah
L:Z=e
J=u
ai:a9=l1+J
ba=J+C
bb=1
cC=int32(*_u8(a,uint32(ba+bb)))
*_u8(a,uint32(a9))=uint8(cC)
cD=int32(*_u8(a,uint32(ba+2)))
*_u8(a,uint32(a9+bb))=uint8(cD)
if uint32(Z)<=uint32(b){goto a
}
aa=int32(int64(b)+int64(J))
bc=Z-b
if 1<uint32(bc){Z=bc
J=aa
goto ai
}
cE=int32(*_u8(a,uint32(aa+C+1)))
*_u8(a,uint32(l1+aa))=uint8(cE)
return
K:cA=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(r))=uint8(cA)
if uint32(e)<=uint32(b){goto a
}
I=int32(int64(b)+int64(u))
a7=e
aj:cB=int32(*_u8(a,uint32(I+w)))
*_u8(a,uint32(l1+I))=uint8(cB)
a8=a7-b
if uint32(b)<uint32(a8){I=int32(int64(b)+int64(I))
a7=a8
goto aj
}
goto a
M:cu=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(r))=uint8(cu)
cv=int32(*_u8(a,uint32(q)+1))
*_u8(a,uint32(r)+1)=uint8(cv)
cw=int32(*_u8(a,uint32(q)+2))
*_u8(a,uint32(r)+2)=uint8(cw)
if uint32(e)<=uint32(b){goto a
}
H=int32(int64(b)+int64(u))
a3=e
ak:X=l1+H
Y=H+C
a4=1
cx=int32(*_u8(a,uint32(Y+a4)))
*_u8(a,uint32(X))=uint8(cx)
a5=2
cy=int32(*_u8(a,uint32(Y+a5)))
*_u8(a,uint32(X+a4))=uint8(cy)
cz=int32(*_u8(a,uint32(Y+3)))
*_u8(a,uint32(X+a5))=uint8(cz)
a6=a3-b
if uint32(b)<uint32(a6){H=int32(int64(b)+int64(H))
a3=a6
goto ak
}
goto a
d:if c!=0{goto al
}
am:if uint32(e)<=uint32(b){goto a
}
L=int32(int64(b)+int64(u))
aq=e
ar=c
an:bL=0-b+aq
if uint32(ar)<uint32(bL){goto ao
}
N=bL
ap:if N!=0{goto aq
}
ar:bM=aq-b
if uint32(b)<uint32(bM){L=int32(int64(b)+int64(L))
aq=bM
ar=N
goto an
}
goto a
O:ak=ae
bj=c
al=ad
goto Q
R:h=al
i=ak
bk=bj
as:cG=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(i))=uint16(cG)
bl=2
cH=int32(*_u16(a,uint32(h+bl)))
*_u16(a,uint32(i+bl))=uint16(cH)
bm=4
cI=int32(*_u16(a,uint32(h+bm)))
*_u16(a,uint32(i+bm))=uint16(cI)
bn=6
cJ=int32(*_u16(a,uint32(h+bn)))
*_u16(a,uint32(i+bn))=uint16(cJ)
bo=8
cK=int32(*_u16(a,uint32(h+bo)))
*_u16(a,uint32(i+bo))=uint16(cK)
bp=10
cL=int32(*_u16(a,uint32(h+bp)))
*_u16(a,uint32(i+bp))=uint16(cL)
bq=12
cM=int32(*_u16(a,uint32(h+bq)))
*_u16(a,uint32(i+bq))=uint16(cM)
br=14
cN=int32(*_u16(a,uint32(h+br)))
*_u16(a,uint32(i+br))=uint16(cN)
am=16
bs=i+am
bt=h+am
bu=bk-am
if bu!=0{h=bt
i=bs
bk=bu
goto as
}
an=bt
ao=bs
goto S
T:bx=ao+s
by=an+s
K=0
at:cO=int32(*_u8(a,uint32(by+K)))
*_u8(a,uint32(K+bx))=uint8(cO)
z=K+1
if af&7!=z{K=z
goto at
}
bz=by+z
bA=z+bx
bB=y-z
goto U
al:base.MemoryCopy(m,r,q,c)
goto am
ao:N=ar
goto ap
aq:base.MemoryCopy(m,l1+L,L+w,N)
goto ar
D:as=f*int32(uint32(d)>>(uint(bN)%32))
goto E
b:return
l:aB=av
bX=c
aC=au
goto n
o:l=aC
n=aB
bY=bX
au:c3= *_i32(a,uint32(l))
*_i32(a,uint32(n))=c3
bZ=4
c4= *_i32(a,uint32(l+bZ))
*_i32(a,uint32(n+bZ))=c4
b0=8
c5= *_i32(a,uint32(l+b0))
*_i32(a,uint32(n+b0))=c5
b1=12
c6= *_i32(a,uint32(l+b1))
*_i32(a,uint32(n+b1))=c6
b2=16
c7= *_i32(a,uint32(l+b2))
*_i32(a,uint32(n+b2))=c7
b3=20
c8= *_i32(a,uint32(l+b3))
*_i32(a,uint32(n+b3))=c8
b4=24
c9= *_i32(a,uint32(l+b4))
*_i32(a,uint32(n+b4))=c9
b5=28
da= *_i32(a,uint32(l+b5))
*_i32(a,uint32(n+b5))=da
aD=32
b6=n+aD
b7=l+aD
b8=bY-aD
if b8!=0{l=b7
n=b6
bY=b8
goto au
}
aE=b7
aF=b6
goto p
q:cb=aF+s
cc=aE+s
O=0
av:db=int32(*_u8(a,uint32(cc+O)))
*_u8(a,uint32(O+cb))=uint8(db)
B=O+1
if aw&7!=B{O=B
goto av
}
cd=cc+B
ce=B+cb
cf=A-B
goto r
}
func Fn26054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f5,g,cA,cB,aH,cC,ai,bm,cD,cE,cF,bn,cG,i,cH,h int32
var b,d,f6,cI,aI,bo,aJ,cJ,bp,aK,aL,aM,bq,cK,br,cL int32
var aj,bs,ak,al,cM,bt,bu,D,cN,aN,S,E,bv,bw,aO,am int32
var cO,f7,cP,f8,cQ,cR,f9,bx,ga,gb,gc,by,cS,bz,cT,cU int32
var cV,cW,gd,ge,gf,cX,an,cY,cZ,gg,c0,gh,F,gi,gj,gk int32
var gl,bA,aP,gm,gn,c1,gp,c2,aQ,T,o,c3,G,c4,j,c5 int32
var v,c6,aR,c7,bB,aS,c8,aT,c9,bC,da,bD,bE,db,dc,bF int32
var bG,dd,de,U,gq,gr,gs,df,aU,bH,dg,dh,H,di,dj,dk int32
var dl,bI,dm,dn,gt,do,bJ,dp,dq,dr,ds,bK,dt,ao,du,dv int32
var I,V,dw,gu,gv,gw,bL,dx,gx,gy,gz,dy,dz,gA,gB,gC int32
var dA,gD,gE,gF,bM,bN,dB,W,aV,gG,gH,gI,gJ,gK,gL,aW int32
var bO,gM,gN,gO,dC,gP,gQ,gR,dD,bP,gS,dE,dF,gT,aX,gU int32
var aY,dG,dH,dI,gV,gW,dJ,bQ,ap,dK,aZ,gX,a0,dL,dM,dN int32
var gY,gZ,dO,g0,w,bR,g1,g2,bS,a1,g3,dP,g4,g5,g6,aq int32
var dQ,dR,dS,ar,dT,dU,g7,dV,g8,dW,g9,ha,hb,hc,dX,dY int32
var x,dZ,X,bT,hd,he,bU,a2,hf,d0,hg,hh,hi,as,d1,d2 int32
var d3,at,d4,d5,hj,d6,hk,d7,hl,hm,hn,ho,d8,d9,ea,J int32
var au,Y,bV,hp,hq,bW,a3,hr,eb,hs,ht,hu,av,ec,ed,ee int32
var aw,ef,eg,hv,eh,hw,ei,hx,hy,hz,hA,hB,c,a4,Z,p int32
var ej,K,ek,k,el,y,em,a5,en,bX,a6,eo,a7,ep,bY,eq int32
var bZ,b0,er,es,b1,b2,et,eu,aa,hC,hD,hE,ev,z,ew,ex int32
var ey,ez,ax,eA,eB,hF,hG,a8,hH,eC,eD,eE,hI,hJ,hK,eF int32
var eG,hL,ay,az,eH,aA,b3,A,aB,eI,b4,eJ,a9,hM,hN,hO int32
var eK,eL,b5,q,b6,b7,ab,ac,b8,b9,ba,aC,eM,hP,eN,hQ int32
var eO,eP,hR,ca,hS,hT,hU,cb,eQ,cc,eR,eS,eT,eU,hV,hW int32
var hX,eV,aD,eW,eX,hY,eY,hZ,L,h0,h1,h2,h3,cd,bb,h4 int32
var h5,eZ,h6,h7,h8,e0,e1,h9,e,bc,e2,e3,N,ad,r,e4 int32
var O,e5,l,e6,B,e7,bd,e8,ce,be,e9,bf,fa,cf,fb,cg int32
var ch,fc,fd,ci,cj,fe,ff,ae,ia,ib,ic,fg,aE,fh,fi,s int32
var fj,ck,cl,fk,P,af,cm,cn,bg,aF,fl,id,fm,ie,fn,fo int32
var ig,co,ih,ii,ij,cp,fp,cq,fq,fr,fs,ft,ik,il,im,fu int32
var aG,fv,fw,in,fx,io,Q,ip,iq,ir,is,cr,bh,it,iu,fy int32
var iv,fz,iw,ix,iy,iz,iA,fA,cs,fB,fC,iB,f,bi,ag,t int32
var fD,R,fE,n,fF,C,fG,bj,fH,ct,bk,fI,bl,fJ,cu,fK int32
var cv,cw,fL,fM,cx,cy,fN,fO,ah,iC,iD,iE,iF,fP,fQ,fR int32
var fS,iG,fT,cz,fU,iH,iI,iJ,iK,iL,fV,fW,u int32
var iM,iN,fX,iO,iP,iQ,iR,iS,iT,iU,iV,iW,fY,iX,iY,iZ int64
var fZ,i0,i1,i2,i3,i4,i5,i6,i7,i8,f0,i9,ja,f1,jb,jc int64
var jd,je,jf,jg,jh,ji,jj,f2,jk,jl,f3,jm,jn,jo,jp,jq int64
var jr,js,jt,ju,f4,jv,jw int64
_,_=f6,gS
f5=m.G0
g=f5-16
m.G0=g
cA=31
cB=l3>>(uint(cA)%32)
aH=l3^cB-cB
cC=l2>>(uint(cA)%32)
ai=l2^cC-cC
switch int32(1){case 0:goto l
case 1:goto P
default:bn=3
}
Q:if bn==1{goto R
}
cG=bn
S:i=cG
o:if 0<=l3{goto T
}
cH=0
h=l0+l1*(l3^-1)
b=cH-l3
d=cH-l1
U:f6=base.B2i32(l2!=l6)
if l2!=l6{goto p
}
if l7!=b{goto p
}
if l6<=0{goto f
}
if l7==0{goto f
}
if 0<=l7{goto V
}
cI=0
aI=cI-l7
bo=l4+l5*(l7^-1)
aJ=cI-l5
W:if l6!=d{bp=aI
aK=aJ
aL=l6
aM=d
goto q
}
if aJ!=l6{bp=aI
aK=aJ
aL=l6
aM=d
goto q
}
cJ=0
bp=1
aK=cJ
aL=aI*l6
aM=cJ
q:if base.B2i32(h==bo)&base.B2i32(aK==aM)!=0{goto f
}
bq=h
cK=bp
br=bo
X:if aL!=0{goto Y
}
Z:cL=cK-1
if cL!=0{bq=bq+aM
cK=cL
br=br+aK
goto X
}
f:u=0
a:m.G0=g+16
return u
aa:i=0
goto o
l:if ai==1{goto aa
}
bm=1
if l7*3==aH{goto ab
}
cD=2
ac:if l7==aH{goto ad
}
cE=cD
ae:if aH==1{goto af
}
cF=cE
ag:bn=cF
goto Q
P:if ai<=l6<<1{goto l
}
if aH<=l7<<1{goto l
}
i=3
goto o
ab:cD=bm
goto ac
ad:cE=bm
goto ae
af:cF=bm
goto ag
R:cG=base.B2i32(ai!=l6)&base.B2i32(l6*3!=ai)&base.B2i32(ai!=1)
goto S
T:h=l0
b=l3
d=l1
goto U
p:if l2!=l6{goto r
}
if i==3{goto r
}
if l7<=b{goto ah
}
bs=0
if uint32(l7)<2{goto ai
}
if uint32(b)<2{goto aj
}
iN=base.I64_div_s(base.I64_extend_i32_s(b)<<16-65537,base.I64_extend_i32_s(l7-1))
ak=bs
al=base.I32_wrap_i64(iN)
k:cM=0
if cM<l7{goto ak
}
al:u=cM
goto a
V:aI=l7
bo=l4
aJ=l5
goto W
Y:base.MemoryCopy(m,br,bq,aL)
goto Z
r:if i!=3{goto s
}
if b<=l7<<1{goto s
}
aQ=0
*_i32(a,uint32(g)+12)=aQ
*_i32(a,uint32(g)+8)=aQ
*_i32(a,uint32(g)+4)=aQ
*_i32(a,uint32(g))=aQ
T=g+12
o=g+4
if l7==1{goto am
}
c3=l7
an:if 32767<b{goto ao
}
G=l7
ap:if l6==1{goto aq
}
c4=l6
ar:if 32767<l2{goto as
}
j=l6
at:c5=l2>>31
v=l2^c5-c5
switch int32(2){case 0:goto au
case 1:goto av
case 2:goto aw
default:}
fY=16
iX=base.I64_div_s(base.I64_extend_i32_u(v)<<(uint(fY)%64),base.I64_extend_i32_s(j))
*_u32(a,uint32(o))=uint32(iX)
iY=base.I64_div_s(base.I64_extend_i32_s(b)<<(uint(fY)%64),base.I64_extend_i32_s(G))
*_u32(a,uint32(g))=uint32(iY)
bD=0
bE= *_i32(a,uint32(o))
db=1
if bE<bD{goto ax
}
dc=int32(uint32(bE)>>(uint(db)%32))
ay: *_i32(a,uint32(T))=dc
bF=0
bG= *_i32(a,uint32(g))
dd=1
if bG<bF{goto az
}
de=int32(uint32(bG)>>(uint(dd)%32))
aA:U=de
g: *_i32(a,uint32(g+8))=U
aB:if l2<0{goto aC
}
aD:df=l2>>31
aU=l2^df-df
bH=aU<<1
dg=63
dh=Fn38022(m,bH+dg)
a=m.M
H=(dh+dg)& -64
if H!=0{goto aE
}
aF:u=base.B2i32(H==0)
goto a
ah:iM=base.I64_div_s(base.I64_extend_i32_s(b)<<16,base.I64_extend_i32_s(l7))
aj=base.I32_wrap_i64(iM)
if!(aj<0){ak=int32(uint32(aj)>>1)-32768
al=aj
goto k
}
ak=32768-int32(uint32(0-aj)>>1)
al=aj
goto k
ai:ak=bs
al=0
goto k
aj:ak=bs
al=0
goto k
ak:if 1<b{goto aG
}
bt=0
aH:bu=ak
D=l4
cN=l7
aI:if bu<bt{goto aJ
}
aN=bt
aK:S=h+aN>>16*d
if i!=0{goto aL
}
E=0
aM:if E!=0{goto aN
}
if l6==0{goto b
}
base.MemoryCopy(m,D,S,l6)
t:c2=cN-1
if c2!=0{bu=aN+al
D=D+l5
cN=c2
goto aI
}
goto al
aG:bt=b<<16-65537
goto aH
aJ:aN=bu
goto aK
aL:E=int32(uint32(aN)>>8)&255
goto aM
b:goto t
aO:if l6<=0{goto b
}
cX=0
if l6!=1{goto aP
}
aP=cX
aQ:gm=int32(*_u8(a,uint32(S+aP)))
gn=int32(*_u8(a,uint32(aP+bv)))
c1=1
gp=int32(uint32(gm+gn+c1)>>(uint(c1)%32))
*_u8(a,uint32(D+aP))=uint8(gp)
goto b
aN:bv=S+d
if E==128{goto aO
}
if l6<=0{goto b
}
bw=256-E
if l6!=1{goto aR
}
cU=D
cV=S
cW=bv
aS:gd=int32(*_u8(a,uint32(cV)))
ge=int32(*_u8(a,uint32(cW)))
gf=int32(uint32(bw*gd+E*ge+128)>>8)
*_u8(a,uint32(cU))=uint8(gf)
goto t
aR:aO=D
am=S
cO=l6&2147483646
aT:f7=int32(*_u8(a,uint32(am)))
cP=am+d
f8=int32(*_u8(a,uint32(cP)))
cQ=128
cR=8
f9=int32(uint32(bw*f7+E*f8+cQ)>>(uint(cR)%32))
*_u8(a,uint32(aO))=uint8(f9)
bx=1
ga=int32(*_u8(a,uint32(am+bx)))
gb=int32(*_u8(a,uint32(cP+bx)))
gc=int32(uint32(bw*ga+E*gb+cQ)>>(uint(cR)%32))
*_u8(a,uint32(aO+bx))=uint8(gc)
by=2
cS=aO+by
bz=am+by
cT=cO-by
if cT!=0{aO=cS
am=bz
cO=cT
goto aT
}
if l6&1==0{goto b
}
cU=cS
cV=bz
cW=bz+d
goto aS
aP:an=cX
aU:cY=D+an
cZ=S+an
gg=int32(*_u8(a,uint32(cZ)))
c0=an+bv
gh=int32(*_u8(a,uint32(c0)))
F=1
gi=int32(uint32(gg+gh+F)>>(uint(F)%32))
*_u8(a,uint32(cY))=uint8(gi)
gj=int32(*_u8(a,uint32(cZ+F)))
gk=int32(*_u8(a,uint32(c0+F)))
gl=int32(uint32(gj+gk+F)>>(uint(F)%32))
*_u8(a,uint32(cY+F))=uint8(gl)
bA=an+2
if l6&2147483646!=bA{an=bA
goto aU
}
if l6&1==0{goto b
}
aP=bA
goto aQ
s:bP=base.I32_div_s(l6+1,int32(2))
gS=base.B2i32(bP!=l2)
if bP!=l2{goto u
}
if i!=1{goto u
}
dE=1
dF=b-dE
if l7==dE{goto aV
}
dJ=0
iZ=base.I64_div_s(base.I64_extend_i32_s(dF)<<16,base.I64_extend_i32_s(l7-1))
if l7<=0{u=dJ
goto a
}
bQ=32767
ap=l4
dK=l7
aW:aZ=h+bQ>>16*d
gX=int32(*_u8(a,uint32(aZ)))
*_u8(a,uint32(ap))=uint8(gX)
a0=l6-1
if 3<=l6{goto aX
}
aY:gY=base.I32_div_s(a0,int32(2))
gZ=int32(*_u8(a,uint32(aZ+gY)))
*_u8(a,uint32(ap+a0))=uint8(gZ)
dO=dK-1
if dO!=0{bQ=base.I32_wrap_i64(iZ)+bQ
ap=ap+l5
dK=dO
goto aW
}
u=dJ
goto a
am:c3=b
goto an
ao:G=c3
goto ap
aq:c4=l2
goto ar
as:j=c4
goto at
au:if j<=v{goto aZ
}
if l2<2{goto v
}
if uint32(j)<2{goto v
}
iV=base.I64_div_s(base.I64_extend_i32_u(v)<<16-65537,base.I64_extend_i32_u(j-1))
*_u32(a,uint32(o))=uint32(iV)
bC=0
w: *_i32(a,uint32(T))=bC
v:iW=base.I64_div_s(base.I64_extend_i32_s(b)<<16,base.I64_extend_i32_s(G))
da=base.I32_wrap_i64(iW)
*_i32(a,uint32(g))=da
U=da>>1
goto g
av:if j<=v{goto a0
}
if l2<2{goto x
}
if uint32(j)<2{goto x
}
iR=base.I64_div_s(base.I64_extend_i32_u(v)<<16-65537,base.I64_extend_i32_u(j-1))
*_u32(a,uint32(o))=uint32(iR)
bB=0
y: *_i32(a,uint32(T))=bB
x:if G<=b{goto a1
}
if b<2{goto aB
}
iT=base.I64_div_u_s(base.I64_extend_i32_u(b)<<16-65537,base.I64_extend_i32_u(G-1))
*_u32(a,uint32(g))=uint32(iT)
U=0
goto g
aw:fX=16
iO=base.I64_div_s(base.I64_extend_i32_u(v)<<(uint(fX)%64),base.I64_extend_i32_s(j))
*_u32(a,uint32(o))=uint32(iO)
iP=base.I64_div_s(base.I64_extend_i32_s(b)<<(uint(fX)%64),base.I64_extend_i32_s(G))
*_u32(a,uint32(g))=uint32(iP)
c6=0
*_i32(a,uint32(T))=c6
U=c6
goto g
a0:iQ=base.I64_div_s(base.I64_extend_i32_u(v)<<16,base.I64_extend_i32_s(j))
aR=base.I32_wrap_i64(iQ)
*_i32(a,uint32(o))=aR
c7=0
if aR<c7{bB=32768-int32(uint32(c7-aR)>>1)
goto y
}
bB=int32(uint32(aR)>>1)-32768
goto y
a1:iS=base.I64_div_s(base.I64_extend_i32_s(b)<<16,base.I64_extend_i32_s(G))
aS=base.I32_wrap_i64(iS)
*_i32(a,uint32(g))=aS
c8=0
if aS<c8{U=32768-int32(uint32(c8-aS)>>1)
goto g
}
U=int32(uint32(aS)>>1)-32768
goto g
aZ:iU=base.I64_div_s(base.I64_extend_i32_u(v)<<16,base.I64_extend_i32_s(j))
aT=base.I32_wrap_i64(iU)
*_i32(a,uint32(o))=aT
c9=0
if aT<c9{bC=32768-int32(uint32(c9-aT)>>1)
goto w
}
bC=int32(uint32(aT)>>1)-32768
goto w
ax:dc=bD-int32(uint32(bD-bE)>>(uint(db)%32))
goto ay
az:de=bF-int32(uint32(bF-bG)>>(uint(dd)%32))
goto aA
aC:gq= *_i32(a,uint32(T))
gr= *_i32(a,uint32(o))
*_i32(a,uint32(T))=gq+gr*(j-1)
gs= *_i32(a,uint32(o))
*_i32(a,uint32(o))=0-gs
goto aD
aE:di= *_i32(a,uint32(g)+4)
if 0<l7{goto a2
}
a3:Fn38023(m,dh)
a=m.M
goto aF
a2:dj=b<<16
if di==65536{goto a4
}
dk=16692
a5:if di&65535!=0{goto a6
}
dl=dk
a7:bI=l4
dm=0
a8:dn= *_i32(a,uint32(g)+8)
gt= *_i32(a,uint32(g))
do=dn+gt
if do<dj{goto a9
}
bJ=dj
ba: *_i32(a,uint32(g)+8)=bJ
if bH!=0{goto bb
}
bc:dp=16
dq=dn>>(uint(dp)%32)
dr=1
ds=bJ>>(uint(dp)%32)-dq
if ds<=dr{goto bd
}
bK=ds
be:dt=bK
ao=h+dq*d
bf:if aU<2{aW=H
bO=ao
goto z
}
du=aU-2
dv=int32(uint32(du)>>1)
if dv!=0{goto bg
}
W=H
aV=ao
bh:gG=int32(*_u16(a,uint32(W)))
gH=int32(*_u8(a,uint32(aV)))
gI=gG+gH
*_u16(a,uint32(W))=uint16(gI)
gJ=int32(*_u16(a,uint32(W)+2))
gK=int32(*_u8(a,uint32(aV)+1))
gL=gJ+gK
*_u16(a,uint32(W)+2)=uint16(gL)
aW=W+4
bO=aV+2
z:if aU&1!=0{goto bi
}
bj:dC=dt-1
if dC!=0{dt=dC
ao=ao+d
goto bf
}
gP= *_i32(a,uint32(g)+12)
gQ= *_i32(a,uint32(g)+4)
m.T0[dl+1].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l6,bK,gP,gQ,H,bI)
a=m.M
gR=m.ExcPending
if gR!=0{goto c
}
dD=dm+1
if dD!=l7{bI=bI+l5
dm=dD
goto a8
}
goto a3
a4:dk=16691
goto a5
a6:dl=16690
goto a7
a9:bJ=do
goto ba
bb:base.MemoryFill(m,H,int32(0),bH)
goto bc
bd:bK=dr
goto be
bg:I=H
V=ao
dw=(dv+1)& -2
bk:gu=int32(*_u16(a,uint32(I)))
gv=int32(*_u8(a,uint32(V)))
gw=gu+gv
*_u16(a,uint32(I))=uint16(gw)
bL=2
dx=I+bL
gx=int32(*_u16(a,uint32(dx)))
gy=int32(*_u8(a,uint32(V+1)))
gz=gx+gy
*_u16(a,uint32(dx))=uint16(gz)
dy=4
dz=I+dy
gA=int32(*_u16(a,uint32(dz)))
gB=int32(*_u8(a,uint32(V+bL)))
gC=gA+gB
*_u16(a,uint32(dz))=uint16(gC)
dA=I+6
gD=int32(*_u16(a,uint32(dA)))
gE=int32(*_u8(a,uint32(V+3)))
gF=gD+gE
*_u16(a,uint32(dA))=uint16(gF)
bM=I+8
bN=V+dy
dB=dw-bL
if dB!=0{I=bM
V=bN
dw=dB
goto bk
}
if du&2!=0{aW=bM
bO=bN
goto z
}
W=bM
aV=bN
goto bh
bi:gM=int32(*_u16(a,uint32(aW)))
gN=int32(*_u8(a,uint32(bO)))
gO=gM+gN
*_u16(a,uint32(aW))=uint16(gO)
goto bj
c:return 0
u:g0=base.I32_div_s(l7+1,int32(2))
if bP!=l2{goto m
}
if g0!=b{goto m
}
if i&-2!=2{goto m
}
w=0
bR=h+w
g1=int32(*_u8(a,uint32(bR)))
g2=int32(*_u8(a,uint32(h)))
bS=3
a1=2
g3=int32(uint32(g1+g2*bS+a1)>>(uint(a1)%32))
*_u8(a,uint32(l4))=uint8(g3)
dP=l4+w
g4=int32(*_u8(a,uint32(h)))
g5=int32(*_u8(a,uint32(bR)))
g6=int32(uint32(g4+g5*bS+a1)>>(uint(a1)%32))
*_u8(a,uint32(dP))=uint8(g6)
aq=l6-1
if bS<=l6{goto bl
}
bm:ar=2
dT=base.I32_div_s(aq,ar)
dU=bR+dT
g7=int32(*_u8(a,uint32(dU)))
dV=h+dT
g8=int32(*_u8(a,uint32(dV)))
dW=3
g9=int32(uint32(g7+g8*dW+ar)>>(uint(ar)%32))
*_u8(a,uint32(l4+aq))=uint8(g9)
ha=int32(*_u8(a,uint32(dV)))
hb=int32(*_u8(a,uint32(dU)))
hc=int32(uint32(ha+hb*dW+ar)>>(uint(ar)%32))
*_u8(a,uint32(aq+dP))=uint8(hc)
dX=l4+l5
if 2<=uint32(b){goto bn
}
J=h
au=dX
bo:if l7&1!=0{u=w
goto a
}
Y=0
bV=J+Y
hp=int32(*_u8(a,uint32(bV)))
hq=int32(*_u8(a,uint32(J)))
bW=3
a3=2
hr=int32(uint32(hp+hq*bW+a3)>>(uint(a3)%32))
*_u8(a,uint32(au))=uint8(hr)
eb=au+Y
hs=int32(*_u8(a,uint32(J)))
ht=int32(*_u8(a,uint32(bV)))
hu=int32(uint32(hs+ht*bW+a3)>>(uint(a3)%32))
*_u8(a,uint32(eb))=uint8(hu)
av=l6-1
if bW<=l6{goto bp
}
bq:aw=2
ef=base.I32_div_s(av,aw)
eg=bV+ef
hv=int32(*_u8(a,uint32(eg)))
eh=J+ef
hw=int32(*_u8(a,uint32(eh)))
ei=3
hx=int32(uint32(hv+hw*ei+aw)>>(uint(aw)%32))
*_u8(a,uint32(au+av))=uint8(hx)
hy=int32(*_u8(a,uint32(eh)))
hz=int32(*_u8(a,uint32(eg)))
hA=int32(uint32(hy+hz*ei+aw)>>(uint(aw)%32))
*_u8(a,uint32(av+eb))=uint8(hA)
u=w
goto a
aV:gT=base.I32_div_s(dF,int32(2))
aX=h+gT*d
gU=int32(*_u8(a,uint32(aX)))
*_u8(a,uint32(l4))=uint8(gU)
aY=l6-1
if 3<=l6{goto br
}
bs:gV=base.I32_div_s(aY,int32(2))
gW=int32(*_u8(a,uint32(aX+gV)))
*_u8(a,uint32(l4+aY))=uint8(gW)
goto f
br:dG=1
dH=l4+dG
dI=aY& -2
Fn26061(m,aX,dH,dI)
a=m.M
Fn26061(m,aX+int32(uint32(aY)>>(uint(dG)%32)),dH+dI,0)
a=m.M
goto bs
aX:dL=1
dM=ap+dL
dN=a0& -2
Fn26061(m,aZ,dM,dN)
a=m.M
Fn26061(m,aZ+int32(uint32(a0)>>(uint(dL)%32)),dM+dN,0)
a=m.M
goto aY
m:if i==0{goto A
}
if l7<=b{goto A
}
hB=m.G0
c=hB-16
m.G0=c
a4=0
*_i32(a,uint32(c)+12)=a4
*_i32(a,uint32(c)+8)=a4
*_i32(a,uint32(c)+4)=a4
*_i32(a,uint32(c))=a4
Z=c+12
p=c+4
if l7==1{goto bt
}
ej=l7
bu:if 32767<b{goto bv
}
K=l7
bw:if l6==1{goto bx
}
ek=l6
by:if 32767<l2{goto bz
}
k=l6
bA:el=l2>>31
y=l2^el-el
switch i-1{case 0:goto bB
case 1:goto bC
case 2:goto bD
default:}
f0=16
i9=base.I64_div_s(base.I64_extend_i32_u(y)<<(uint(f0)%64),base.I64_extend_i32_s(k))
*_u32(a,uint32(p))=uint32(i9)
ja=base.I64_div_s(base.I64_extend_i32_s(b)<<(uint(f0)%64),base.I64_extend_i32_s(K))
*_u32(a,uint32(c))=uint32(ja)
bZ=0
b0= *_i32(a,uint32(p))
er=1
if b0<bZ{goto bE
}
es=int32(uint32(b0)>>(uint(er)%32))
bF: *_i32(a,uint32(Z))=es
b1=0
b2= *_i32(a,uint32(c))
et=1
if b2<b1{goto bG
}
eu=int32(uint32(b2)>>(uint(et)%32))
bH:aa=eu
h: *_i32(a,uint32(c+8))=aa
bI:if l2<0{goto bJ
}
bK:ev= *_i32(a,uint32(c)+8)
z=b<<16-65536
if z<ev{goto bL
}
ew=ev
bM:ex=l6+31
ey=63
ez=Fn38022(m,ex<<1|ey)
a=m.M
ax=(ez+ey)& -64
if ax!=0{goto bN
}
bO:m.G0=c+16
u=base.B2i32(ax==0)
goto a
bl:dQ=1
dR=l4+dQ
dS=aq& -2
Fn26062(m,h,w,dR,w,dS)
a=m.M
Fn26062(m,h+int32(uint32(aq)>>(uint(dQ)%32)),w,dR+dS,w,0)
a=m.M
goto bm
bn:dY=1
x=h
dZ=b-dY
X=dX
bP:bT=x+d
hd=int32(*_u8(a,uint32(bT)))
he=int32(*_u8(a,uint32(x)))
bU=3
a2=2
hf=int32(uint32(hd+he*bU+a2)>>(uint(a2)%32))
*_u8(a,uint32(X))=uint8(hf)
d0=X+l5
hg=int32(*_u8(a,uint32(x)))
hh=int32(*_u8(a,uint32(bT)))
hi=int32(uint32(hg+hh*bU+a2)>>(uint(a2)%32))
*_u8(a,uint32(d0))=uint8(hi)
as=l6-1
if bU<=l6{goto bQ
}
bR:at=2
d4=base.I32_div_s(as,at)
d5=bT+d4
hj=int32(*_u8(a,uint32(d5)))
d6=x+d4
hk=int32(*_u8(a,uint32(d6)))
d7=3
hl=int32(uint32(hj+hk*d7+at)>>(uint(at)%32))
*_u8(a,uint32(X+as))=uint8(hl)
hm=int32(*_u8(a,uint32(d6)))
hn=int32(*_u8(a,uint32(d5)))
ho=int32(uint32(hm+hn*d7+at)>>(uint(at)%32))
*_u8(a,uint32(as+d0))=uint8(ho)
d8=X+l5<<(uint(dY)%32)
d9=x+d
ea=dZ-1
if ea!=0{x=d9
dZ=ea
X=d8
goto bP
}
J=d9
au=d8
goto bo
bQ:d1=1
d2=X+d1
d3=as& -2
Fn26062(m,x,d,d2,l5,d3)
a=m.M
Fn26062(m,x+int32(uint32(as)>>(uint(d1)%32)),d,d2+d3,l5,0)
a=m.M
goto bR
bp:ec=1
ed=au+ec
ee=av& -2
Fn26062(m,J,Y,ed,Y,ee)
a=m.M
Fn26062(m,J+int32(uint32(av)>>(uint(ec)%32)),Y,ed+ee,Y,0)
a=m.M
goto bq
A:if i!=0{goto bS
}
iB=m.G0
f=iB-16
m.G0=f
bi=0
*_i32(a,uint32(f)+12)=bi
*_i32(a,uint32(f)+8)=bi
*_i32(a,uint32(f)+4)=bi
*_i32(a,uint32(f))=bi
ag=f+12
t=f+4
if l7==1{goto bT
}
fD=l7
bU:if 32767<b{goto bV
}
R=l7
bW:if l6==1{goto bX
}
fE=l6
bY:if 32767<l2{goto bZ
}
n=l6
b0:fF=l2>>31
C=l2^fF-fF
switch int32(-1){case 0:goto b1
case 1:goto b2
case 2:goto b3
default:}
f4=16
jv=base.I64_div_s(base.I64_extend_i32_u(C)<<(uint(f4)%64),base.I64_extend_i32_s(n))
*_u32(a,uint32(t))=uint32(jv)
jw=base.I64_div_s(base.I64_extend_i32_s(b)<<(uint(f4)%64),base.I64_extend_i32_s(R))
*_u32(a,uint32(f))=uint32(jw)
cv=0
cw= *_i32(a,uint32(t))
fL=1
if cw<cv{goto b4
}
fM=int32(uint32(cw)>>(uint(fL)%32))
b5: *_i32(a,uint32(ag))=fM
cx=0
cy= *_i32(a,uint32(f))
fN=1
if cy<cx{goto b6
}
fO=int32(uint32(cy)>>(uint(fN)%32))
b7:ah=fO
i: *_i32(a,uint32(f+8))=ah
b8:if l2<0{goto b9
}
ca:iF= *_i32(a,uint32(f)+12)
if 0<l7{goto cb
}
cc:m.G0=f+16
goto f
bt:ej=b
goto bu
bv:K=ej
goto bw
bx:ek=l2
goto by
bz:k=ek
goto bA
bB:if k<=y{goto cd
}
if l2<2{goto B
}
if uint32(k)<2{goto B
}
i7=base.I64_div_s(base.I64_extend_i32_u(y)<<16-65537,base.I64_extend_i32_u(k-1))
*_u32(a,uint32(p))=uint32(i7)
bY=0
C: *_i32(a,uint32(Z))=bY
B:i8=base.I64_div_s(base.I64_extend_i32_s(b)<<16,base.I64_extend_i32_s(K))
eq=base.I32_wrap_i64(i8)
*_i32(a,uint32(c))=eq
aa=eq>>1
goto h
bC:if k<=y{goto ce
}
if l2<2{goto D
}
if uint32(k)<2{goto D
}
i3=base.I64_div_s(base.I64_extend_i32_u(y)<<16-65537,base.I64_extend_i32_u(k-1))
*_u32(a,uint32(p))=uint32(i3)
bX=0
E: *_i32(a,uint32(Z))=bX
D:if K<=b{goto cf
}
if b<2{goto bI
}
i5=base.I64_div_u_s(base.I64_extend_i32_u(b)<<16-65537,base.I64_extend_i32_u(K-1))
*_u32(a,uint32(c))=uint32(i5)
aa=0
goto h
bD:fZ=16
i0=base.I64_div_s(base.I64_extend_i32_u(y)<<(uint(fZ)%64),base.I64_extend_i32_s(k))
*_u32(a,uint32(p))=uint32(i0)
i1=base.I64_div_s(base.I64_extend_i32_s(b)<<(uint(fZ)%64),base.I64_extend_i32_s(K))
*_u32(a,uint32(c))=uint32(i1)
em=0
*_i32(a,uint32(Z))=em
aa=em
goto h
ce:i2=base.I64_div_s(base.I64_extend_i32_u(y)<<16,base.I64_extend_i32_s(k))
a5=base.I32_wrap_i64(i2)
*_i32(a,uint32(p))=a5
en=0
if a5<en{bX=32768-int32(uint32(en-a5)>>1)
goto E
}
bX=int32(uint32(a5)>>1)-32768
goto E
cf:i4=base.I64_div_s(base.I64_extend_i32_s(b)<<16,base.I64_extend_i32_s(K))
a6=base.I32_wrap_i64(i4)
*_i32(a,uint32(c))=a6
eo=0
if a6<eo{aa=32768-int32(uint32(eo-a6)>>1)
goto h
}
aa=int32(uint32(a6)>>1)-32768
goto h
cd:i6=base.I64_div_s(base.I64_extend_i32_u(y)<<16,base.I64_extend_i32_s(k))
a7=base.I32_wrap_i64(i6)
*_i32(a,uint32(p))=a7
ep=0
if a7<ep{bY=32768-int32(uint32(ep-a7)>>1)
goto C
}
bY=int32(uint32(a7)>>1)-32768
goto C
bE:es=bZ-int32(uint32(bZ-b0)>>(uint(er)%32))
goto bF
bG:eu=b1-int32(uint32(b1-b2)>>(uint(et)%32))
goto bH
bJ:hC= *_i32(a,uint32(Z))
hD= *_i32(a,uint32(p))
*_i32(a,uint32(Z))=hC+hD*(k-1)
hE= *_i32(a,uint32(p))
*_i32(a,uint32(p))=0-hE
goto bK
bL: *_i32(a,uint32(c)+8)=z
ew=z
goto bM
bN:eA=ew>>16
eB=h+eA*d
hF= *_i32(a,uint32(c)+12)
hG= *_i32(a,uint32(c)+4)
if uint32(l2-32768)<4294901761{goto cg
}
a8=16694
ch:m.T0[a8].(func(*base.Module,int32,int32,int32,int32,int32))(m,ax,eB,l6,hF,hG)
a=m.M
hH=m.ExcPending
if hH!=0{goto c
}
eC=ex& -32
if 1<uint32(b){goto ci
}
eD=0
cj:eE=eB+eD
hI= *_i32(a,uint32(c)+12)
hJ= *_i32(a,uint32(c)+4)
m.T0[a8].(func(*base.Module,int32,int32,int32,int32,int32))(m,ax+eC,eE,l6,hI,hJ)
a=m.M
hK=m.ExcPending
if hK!=0{goto c
}
if 2<uint32(b){goto ck
}
eF=0
cl:eG=z>>16
hL= *_i32(a,uint32(c)+8)
ay=eA
az=ax
eH=l7
aA=hL
b3=eE+eF
A=l4
aB=eC
cm:eI=aA>>16
if eI==ay{b5=ay
q=az
b6=aA
b7=b3
ab=aB
goto F
}
if z<aA{goto cn
}
b4=eI
eJ=aA
a9=b3
co:if ay==b4{b5=ay
q=az
b6=eJ
b7=a9
ab=aB
goto F
}
hM= *_i32(a,uint32(c)+12)
hN= *_i32(a,uint32(c)+4)
m.T0[a8].(func(*base.Module,int32,int32,int32,int32,int32))(m,az,a9,l6,hM,hN)
a=m.M
hO=m.ExcPending
if hO!=0{goto c
}
eK= *_i32(a,uint32(c)+8)
if eK+65536<z{goto cp
}
eL=0
cq:b5=b4
q=az+aB
b6=eK
b7=a9+eL
ab=0-aB
F:if i==1{goto cr
}
ac=int32(uint32(b6)>>8)&255
if ac!=0{goto cs
}
if l6==0{goto d
}
base.MemoryCopy(m,A,q,l6)
n:h7= *_i32(a,uint32(c)+8)
h8= *_i32(a,uint32(c))
e0=h7+h8
*_i32(a,uint32(c)+8)=e0
e1=eH-1
if e1!=0{ay=b5
az=q
eH=e1
aA=e0
b3=b7
A=l5+A
aB=ab
goto cm
}
Fn38023(m,ez)
a=m.M
goto bO
cg:a8=16695
goto ch
ci:eD=d
goto cj
ck:eF=d
goto cl
cn: *_i32(a,uint32(c)+8)=z
b4=eG
eJ=z
a9=h+eG*d
goto co
cp:eL=d
goto cq
cr:if l6==0{goto ct
}
base.MemoryCopy(m,A,q,l6)
ct:goto n
d:goto n
cu:if l6<=0{goto d
}
eV=0
if l6!=1{goto cv
}
bb=eV
cw:h4=int32(*_u8(a,uint32(q+bb)))
h5=int32(*_u8(a,uint32(bb+b8)))
eZ=1
h6=int32(uint32(h4+h5+eZ)>>(uint(eZ)%32))
*_u8(a,uint32(A+bb))=uint8(h6)
goto d
cs:b8=q+ab
if ac==128{goto cu
}
if l6<=0{goto d
}
b9=256-ac
if l6!=1{goto cx
}
eS=A
eT=q
eU=b8
cy:hV=int32(*_u8(a,uint32(eT)))
hW=int32(*_u8(a,uint32(eU)))
hX=int32(uint32(b9*hV+ac*hW+128)>>8)
*_u8(a,uint32(eS))=uint8(hX)
goto n
cx:ba=A
aC=q
eM=l6&2147483646
cz:hP=int32(*_u8(a,uint32(aC)))
eN=aC+ab
hQ=int32(*_u8(a,uint32(eN)))
eO=128
eP=8
hR=int32(uint32(b9*hP+ac*hQ+eO)>>(uint(eP)%32))
*_u8(a,uint32(ba))=uint8(hR)
ca=1
hS=int32(*_u8(a,uint32(aC+ca)))
hT=int32(*_u8(a,uint32(eN+ca)))
hU=int32(uint32(b9*hS+ac*hT+eO)>>(uint(eP)%32))
*_u8(a,uint32(ba+ca))=uint8(hU)
cb=2
eQ=ba+cb
cc=aC+cb
eR=eM-cb
if eR!=0{ba=eQ
aC=cc
eM=eR
goto cz
}
if l6&1==0{goto d
}
eS=eQ
eT=cc
eU=cc+ab
goto cy
cv:aD=eV
cA:eW=A+aD
eX=q+aD
hY=int32(*_u8(a,uint32(eX)))
eY=aD+b8
hZ=int32(*_u8(a,uint32(eY)))
L=1
h0=int32(uint32(hY+hZ+L)>>(uint(L)%32))
*_u8(a,uint32(eW))=uint8(h0)
h1=int32(*_u8(a,uint32(eX+L)))
h2=int32(*_u8(a,uint32(eY+L)))
h3=int32(uint32(h1+h2+L)>>(uint(L)%32))
*_u8(a,uint32(eW+L))=uint8(h3)
cd=aD+2
if l6&2147483646!=cd{aD=cd
goto cA
}
if l6&1==0{goto d
}
bb=cd
goto cw
bS:h9=m.G0
e=h9-16
m.G0=e
bc=0
*_i32(a,uint32(e)+12)=bc
*_i32(a,uint32(e)+8)=bc
*_i32(a,uint32(e)+4)=bc
*_i32(a,uint32(e))=bc
e2=63
e3=Fn38022(m,l2+e2)
a=m.M
N=(e3+e2)& -64
if N!=0{goto cB
}
fC=1
cC:m.G0=e+16
u=fC
goto a
cB:ad=e+12
r=e+4
if l7==1{goto cD
}
e4=l7
cE:if 32767<b{goto cF
}
O=l7
cG:if l6==1{goto cH
}
e5=l6
cI:if 32767<l2{goto cJ
}
l=l6
cK:e6=l2>>31
B=l2^e6-e6
switch i-1{case 0:goto cL
case 1:goto cM
case 2:goto cN
default:}
f2=16
jk=base.I64_div_s(base.I64_extend_i32_u(B)<<(uint(f2)%64),base.I64_extend_i32_s(l))
*_u32(a,uint32(r))=uint32(jk)
jl=base.I64_div_s(base.I64_extend_i32_s(b)<<(uint(f2)%64),base.I64_extend_i32_s(O))
*_u32(a,uint32(e))=uint32(jl)
cg=0
ch= *_i32(a,uint32(r))
fc=1
if ch<cg{goto cO
}
fd=int32(uint32(ch)>>(uint(fc)%32))
cP: *_i32(a,uint32(ad))=fd
ci=0
cj= *_i32(a,uint32(e))
fe=1
if cj<ci{goto cQ
}
ff=int32(uint32(cj)>>(uint(fe)%32))
cR:ae=ff
j: *_i32(a,uint32(e+8))=ae
cS:if l2<0{goto cT
}
cU:fg= *_i32(a,uint32(e)+8)
aE=b<<16-65536
if aE<fg{goto cV
}
fh=fg
cW:if 0<l7{goto cX
}
cY:Fn38023(m,e3)
a=m.M
fC=0
goto cC
cD:e4=b
goto cE
cF:O=e4
goto cG
cH:e5=l2
goto cI
cJ:l=e5
goto cK
cL:if l<=B{goto cZ
}
if l2<2{goto G
}
if uint32(l)<2{goto G
}
ji=base.I64_div_s(base.I64_extend_i32_u(B)<<16-65537,base.I64_extend_i32_u(l-1))
*_u32(a,uint32(r))=uint32(ji)
cf=0
H: *_i32(a,uint32(ad))=cf
G:jj=base.I64_div_s(base.I64_extend_i32_s(b)<<16,base.I64_extend_i32_s(O))
fb=base.I32_wrap_i64(jj)
*_i32(a,uint32(e))=fb
ae=fb>>1
goto j
cM:if l<=B{goto c0
}
if l2<2{goto I
}
if uint32(l)<2{goto I
}
je=base.I64_div_s(base.I64_extend_i32_u(B)<<16-65537,base.I64_extend_i32_u(l-1))
*_u32(a,uint32(r))=uint32(je)
ce=0
J: *_i32(a,uint32(ad))=ce
I:if O<=b{goto c1
}
if b<2{goto cS
}
jg=base.I64_div_u_s(base.I64_extend_i32_u(b)<<16-65537,base.I64_extend_i32_u(O-1))
*_u32(a,uint32(e))=uint32(jg)
ae=0
goto j
cN:f1=16
jb=base.I64_div_s(base.I64_extend_i32_u(B)<<(uint(f1)%64),base.I64_extend_i32_s(l))
*_u32(a,uint32(r))=uint32(jb)
jc=base.I64_div_s(base.I64_extend_i32_s(b)<<(uint(f1)%64),base.I64_extend_i32_s(O))
*_u32(a,uint32(e))=uint32(jc)
e7=0
*_i32(a,uint32(ad))=e7
ae=e7
goto j
c0:jd=base.I64_div_s(base.I64_extend_i32_u(B)<<16,base.I64_extend_i32_s(l))
bd=base.I32_wrap_i64(jd)
*_i32(a,uint32(r))=bd
e8=0
if bd<e8{ce=32768-int32(uint32(e8-bd)>>1)
goto J
}
ce=int32(uint32(bd)>>1)-32768
goto J
c1:jf=base.I64_div_s(base.I64_extend_i32_s(b)<<16,base.I64_extend_i32_s(O))
be=base.I32_wrap_i64(jf)
*_i32(a,uint32(e))=be
e9=0
if be<e9{ae=32768-int32(uint32(e9-be)>>1)
goto j
}
ae=int32(uint32(be)>>1)-32768
goto j
cZ:jh=base.I64_div_s(base.I64_extend_i32_u(B)<<16,base.I64_extend_i32_s(l))
bf=base.I32_wrap_i64(jh)
*_i32(a,uint32(r))=bf
fa=0
if bf<fa{cf=32768-int32(uint32(fa-bf)>>1)
goto H
}
cf=int32(uint32(bf)>>1)-32768
goto H
cO:fd=cg-int32(uint32(cg-ch)>>(uint(fc)%32))
goto cP
cQ:ff=ci-int32(uint32(ci-cj)>>(uint(fe)%32))
goto cR
cT:ia= *_i32(a,uint32(ad))
ib= *_i32(a,uint32(r))
*_i32(a,uint32(ad))=ia+ib*(l-1)
ic= *_i32(a,uint32(r))
*_i32(a,uint32(r))=0-ic
goto cU
cV: *_i32(a,uint32(e)+8)=aE
fh=aE
goto cW
cX:fi=l2>>31
s=l2^fi-fi
if 32767<l2{goto c2
}
fj=16694
c3:ck=fh
cl=l4
fk=l7
c4:P=h+ck>>16*d
if i==1{goto c5
}
af=int32(uint32(ck)>>8)&255
if af!=0{goto c6
}
if s==0{goto e
}
base.MemoryCopy(m,N,P,s)
K:fz=N
c7:iw= *_i32(a,uint32(e)+12)
ix= *_i32(a,uint32(e)+4)
m.T0[fj].(func(*base.Module,int32,int32,int32,int32,int32))(m,cl,fz,l6,iw,ix)
a=m.M
iy=m.ExcPending
if iy!=0{goto c
}
iz= *_i32(a,uint32(e)+8)
iA= *_i32(a,uint32(e))
fA=iz+iA
if fA<aE{goto c8
}
cs=aE
c9: *_i32(a,uint32(e)+8)=cs
fB=fk-1
if fB!=0{ck=cs
cl=cl+l5
fk=fB
goto c4
}
goto cY
c2:fj=16695
goto c3
c5:fz=P
goto c7
e:goto K
da:if s<=0{goto e
}
fu=0
if s!=1{goto db
}
bh=fu
dc:it=int32(*_u8(a,uint32(P+bh)))
iu=int32(*_u8(a,uint32(bh+cm)))
fy=1
iv=int32(uint32(it+iu+fy)>>(uint(fy)%32))
*_u8(a,uint32(N+bh))=uint8(iv)
goto e
c6:cm=P+d
if af==128{goto da
}
if s<=0{goto e
}
cn=256-af
if s!=1{goto dd
}
fr=N
fs=P
ft=cm
de:ik=int32(*_u8(a,uint32(fs)))
il=int32(*_u8(a,uint32(ft)))
im=int32(uint32(cn*ik+af*il+128)>>8)
*_u8(a,uint32(fr))=uint8(im)
goto K
dd:bg=N
aF=P
fl=s&2147483646
df:id=int32(*_u8(a,uint32(aF)))
fm=aF+d
ie=int32(*_u8(a,uint32(fm)))
fn=128
fo=8
ig=int32(uint32(cn*id+af*ie+fn)>>(uint(fo)%32))
*_u8(a,uint32(bg))=uint8(ig)
co=1
ih=int32(*_u8(a,uint32(aF+co)))
ii=int32(*_u8(a,uint32(fm+co)))
ij=int32(uint32(cn*ih+af*ii+fn)>>(uint(fo)%32))
*_u8(a,uint32(bg+co))=uint8(ij)
cp=2
fp=bg+cp
cq=aF+cp
fq=fl-cp
if fq!=0{bg=fp
aF=cq
fl=fq
goto df
}
if s&1==0{goto e
}
fr=fp
fs=cq
ft=cq+d
goto de
db:aG=fu
dg:fv=N+aG
fw=P+aG
in=int32(*_u8(a,uint32(fw)))
fx=aG+cm
io=int32(*_u8(a,uint32(fx)))
Q=1
ip=int32(uint32(in+io+Q)>>(uint(Q)%32))
*_u8(a,uint32(fv))=uint8(ip)
iq=int32(*_u8(a,uint32(fw+Q)))
ir=int32(*_u8(a,uint32(fx+Q)))
is=int32(uint32(iq+ir+Q)>>(uint(Q)%32))
*_u8(a,uint32(fv+Q))=uint8(is)
cr=aG+2
if s&2147483646!=cr{aG=cr
goto dg
}
if s&1==0{goto e
}
bh=cr
goto dc
c8:cs=fA
goto c9
bT:fD=b
goto bU
bV:R=fD
goto bW
bX:fE=l2
goto bY
bZ:n=fE
goto b0
b1:if n<=C{goto dh
}
if l2<2{goto L
}
if uint32(n)<2{goto L
}
jt=base.I64_div_s(base.I64_extend_i32_u(C)<<16-65537,base.I64_extend_i32_u(n-1))
*_u32(a,uint32(t))=uint32(jt)
cu=0
M: *_i32(a,uint32(ag))=cu
L:ju=base.I64_div_s(base.I64_extend_i32_s(b)<<16,base.I64_extend_i32_s(R))
fK=base.I32_wrap_i64(ju)
*_i32(a,uint32(f))=fK
ah=fK>>1
goto i
b2:if n<=C{goto di
}
if l2<2{goto N
}
if uint32(n)<2{goto N
}
jp=base.I64_div_s(base.I64_extend_i32_u(C)<<16-65537,base.I64_extend_i32_u(n-1))
*_u32(a,uint32(t))=uint32(jp)
ct=0
O: *_i32(a,uint32(ag))=ct
N:if R<=b{goto dj
}
if b<2{goto b8
}
jr=base.I64_div_u_s(base.I64_extend_i32_u(b)<<16-65537,base.I64_extend_i32_u(R-1))
*_u32(a,uint32(f))=uint32(jr)
ah=0
goto i
b3:f3=16
jm=base.I64_div_s(base.I64_extend_i32_u(C)<<(uint(f3)%64),base.I64_extend_i32_s(n))
*_u32(a,uint32(t))=uint32(jm)
jn=base.I64_div_s(base.I64_extend_i32_s(b)<<(uint(f3)%64),base.I64_extend_i32_s(R))
*_u32(a,uint32(f))=uint32(jn)
fG=0
*_i32(a,uint32(ag))=fG
ah=fG
goto i
di:jo=base.I64_div_s(base.I64_extend_i32_u(C)<<16,base.I64_extend_i32_s(n))
bj=base.I32_wrap_i64(jo)
*_i32(a,uint32(t))=bj
fH=0
if bj<fH{ct=32768-int32(uint32(fH-bj)>>1)
goto O
}
ct=int32(uint32(bj)>>1)-32768
goto O
dj:jq=base.I64_div_s(base.I64_extend_i32_s(b)<<16,base.I64_extend_i32_s(R))
bk=base.I32_wrap_i64(jq)
*_i32(a,uint32(f))=bk
fI=0
if bk<fI{ah=32768-int32(uint32(fI-bk)>>1)
goto i
}
ah=int32(uint32(bk)>>1)-32768
goto i
dh:js=base.I64_div_s(base.I64_extend_i32_u(C)<<16,base.I64_extend_i32_s(n))
bl=base.I32_wrap_i64(js)
*_i32(a,uint32(t))=bl
fJ=0
if bl<fJ{cu=32768-int32(uint32(fJ-bl)>>1)
goto M
}
cu=int32(uint32(bl)>>1)-32768
goto M
b4:fM=cv-int32(uint32(cv-cw)>>(uint(fL)%32))
goto b5
b6:fO=cx-int32(uint32(cx-cy)>>(uint(fN)%32))
goto b7
b9:iC= *_i32(a,uint32(ag))
iD= *_i32(a,uint32(t))
*_i32(a,uint32(ag))=iC+iD*(n-1)
iE= *_i32(a,uint32(t))
*_i32(a,uint32(t))=0-iE
goto ca
cb:fP=16696
if iF<32768{goto dk
}
fQ=fP
dl:fR=l2>>31
if(l2^fR-fR)<<1!=l6{goto dm
}
fS=fQ
dn:iG= *_i32(a,uint32(f)+8)
fT=iG
cz=l4
fU=l7
do:iH= *_i32(a,uint32(f)+12)
iI= *_i32(a,uint32(f)+4)
m.T0[fS].(func(*base.Module,int32,int32,int32,int32,int32))(m,cz,h+fT>>16*d,l6,iH,iI)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto c
}
iK= *_i32(a,uint32(f)+8)
iL= *_i32(a,uint32(f))
fV=iK+iL
*_i32(a,uint32(f)+8)=fV
fW=fU-1
if fW!=0{fT=fV
cz=cz+l5
fU=fW
goto do
}
goto cc
dk:fQ=16697
goto dl
dm:fS=fP
goto dn
}
func Fn34364(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,c1,b,c2,aG,c3,ae,c4,c5,c6,g,c7,c8,c9,da,aH int32
var bo,O,bp,aI,db,bq,dc,aJ,aK,aL,br,bs,dd,aM,bt,bu int32
var af,bv,bw,bx,by,bz,bA,P,Q,bB,aN,aO,aP,bC,bD,bE int32
var aQ,bF,bG,bH,D,aR,aS,aT,aU,aV,aW,aX,bI,bJ,e,bK int32
var bL,bM,bN,bO,bP,E,F,bQ,de,bR,df,aY,dg,bS,dh,bT int32
var aZ,a0,bU,bV,a1,a2,bW,di,bX,bY,bZ,R,S,y,b0,f int32
var ag,G,j,k,h,ah,p,H,ai,I,aj,n,z,T,dj,d int32
var b1,c,b2,a3,dk,b3,a4,dl,dm,dn,a5,do,dp,dq,dr,ak int32
var b4,a6,b5,b6,b7,ds,dt,al,du,dv,dw,am,dx,dy,dz,dA int32
var dB,dC,dD,an,ao,dE,b8,dF,U,dG,dH,a7,ap,aq,dI,b9 int32
var ca,V,ar,dJ,cb,dK,a8,cc,cd,ce,cf,cg,ch,o,W,A int32
var J,X,B,Y,ci,as,cj,ck,K,cl,cm,at,cn,au,av,co int32
var dL,cp,dM,cq,dN,dO,cr,a9,cs,ct,cu,ba,bb,cv,dP,cw int32
var cx,cy,aw,dQ,cz,cA,cB,bc,bd,be,bf,i,q,ax,L,N int32
var r,Z,ay,aa,ab,ac,dR,dS,az,aA,aB,bg,aC,cC,cD,aD int32
var cE,cF,aE,aF,cG,dT,cH,dU,bh,dV,dW,cI,cJ,cK,cL,cM int32
var cN,bi,bj,cO,dX,cP,cQ,cR,bk,cS,s,cT,cU,t,u,v int32
var w,x,cV,C,bl,bm,cW,bn,dY,cX,cY,cZ,c0,ad int32
var dZ int64
_,_=dj,dI
l=0
c1=m.G0
b=c1-96
m.G0=b
*_i32(a,uint32(b)+24)=l
*_i32(a,uint32(b)+20)=l
if l4==l{ad=l
goto c
}
c2= *_i32(a,uint32(l4))
if 0<c2{ad=l
goto c
}
if 0<=l3{goto y
}
z: *_i32(a,uint32(l4))=1
ad=l
c:m.G0=b+96
return ad
m: *_i32(a,uint32(b)+36)=0
aG=Fn35658(m,8859707,l1,b+36)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
ae=Fn35660(m,aG,25896672,0,b+36)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5=Fn35659(m,ae,25896693,b+24,b+36)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
g=Fn35659(m,ae,25896703,b+20,b+36)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if ae!=0{goto A
}
B:if aG!=0{goto C
}
D:da= *_i32(a,uint32(b)+24)
if da!=0{goto E
}
aH=25896592
F:bo= -1
O=Fn35764(m,aH,bo,25896610,bo)
a=m.M
bp= -1
aI=Fn35764(m,aH,bp,25896618,bp)
a=m.M
if O==0{goto n
}
if aI==0{goto n
}
if uint32(O)<=uint32(aI){goto G
}
n: *_i32(a,uint32(l4))=1
H:ad=0
goto c
y:if l2!=0{goto m
}
if l3==0{goto m
}
goto z
a:return 0
A:Fn35641(m,ae)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto B
C:Fn35641(m,aG)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto D
E:aH=c5
goto F
h:bI=1
bJ=bI
e=aR
bK=bI
bL=l
I:bM=0
if e==bM{R=l2
S=bM
goto d
}
if l3<e{R=l2
S=e
goto d
}
bN=0
if e<=bN{R=l2
S=bN
goto d
}
bO=e&3
bP=0
if 4<=uint32(e){goto J
}
bU=l2
bV=bP
K:a1=D+bV<<1
a2=bU
bW=bO
L:di=int32(*_u16(a,uint32(a1)))
*_u16(a,uint32(a2))=uint16(di)
bX=2
bY=a2+bX
bZ=bW-1
if bZ!=0{a1=a1+bX
a2=bY
bW=bZ
goto L
}
R=bY
S=e
d:y=0
b0=R
f=e
ag=bJ
G=y
j=e
k=y
h=S
ah=bK
p=y
H=y
ai=y
I=y
aj=y
n=bL
M:z=l3-f
T=0
dj=base.B2i32(T<z)
if T<z{goto N
}
d=T
O:b1=l2+f<<1
if T<z{goto P
}
c=b0
Q:if G==aW{goto R
}
if ag&255==0{goto S
}
switch H{case 0:goto T
case 1:goto U
case 2:goto V
case 3:goto W
default:an=k
}
X:ao=Fn35238(m,an,b+36,l4)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if ao==0{goto Y
}
dF= *_i32(a,uint32(l4))
if dF<=0{goto Z
}
aa: *_i32(a,uint32(b)+36)=0
V=c
ar=d
o:dJ= *_i32(a,uint32(l4))
if dJ==15{goto ab
}
ac:cb=Fn34365(m,l0,ao,l1,V,ar,l4)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
a8= *_i32(a,uint32(b)+36)
if a8==0{goto ad
}
if cb==0{goto ae
}
cd=a8
af:if T<z{goto ag
}
ce=V
ah:cf=cd
cg=ce
ch=d
ai:o=cg
W=ch
A=cf+cb
J=1
X=an
B=p
e:if 0<A{goto aj
}
if J!=0{bc=o
bd=f
be=I
bf=1
goto p
}
dQ= *_i32(a,uint32(b)+24)
if f!=B{goto ak
}
cz=0
al:cA=f-cz
cB=cA-B
bc=o
bd=cA
be=cB
bf=base.B2i32(0<cB)
p:i=bc
q=bd
ax=J
L=bf
N=X
r=ah
Z=B
ay=H+1
aa=ai
ab=be
ac=aj
i:dR= *_i32(a,uint32(l4))
if dR==15{goto am
}
an:if ax==0{goto ao
}
cV=i
C=q
bl=G
bm=j
cW=h
bn=n
ap:if bl<2{b0=cV
f=C
ag=L
G=bl
j=bm
k=N
h=cW
ah=r
p=Z
H=ay
ai=aa
I=ab
aj=ac
n=bn
goto M
}
if N!=0{goto aq
}
ar:if bn!=0{bJ=L
e=bm
bK=r
bL=1
goto I
}
if l4==0{goto f
}
if C<0{goto f
}
cX= *_i32(a,uint32(l4))
if 0<cX{goto f
}
if C<l3{goto as
}
if l3==C{goto at
}
cZ=15
au:c0=cZ
av: *_i32(a,uint32(l4))=c0
f:ad=C
goto c
aw:D=g
aR=aN
aS=aP
aT=65289
aU=65341
aV=aO
aW=bB
aX=65339
goto h
G: *_i32(a,uint32(b)+24)=(aI-O-6)>>1
db= *_i32(a,uint32(b)+20)
switch db{case 0:goto q
default:case 9:goto ax
}
ay:bw= -1
bx=Fn35764(m,g,bw,25896610,bw)
a=m.M
by= -1
bz=Fn35764(m,g,by,25896618,by)
a=m.M
if bx==0{goto r
}
if bz==0{goto r
}
bA=1
P=(bz-g)>>(uint(bA)%32)
Q=(bx-g)>>(uint(bA)%32)
bB=base.B2i32(P<Q)
if P<Q{goto az
}
aN=Q
aA:if Q<P{goto aB
}
aO=Q
aC:aP=65288
bC=int32(*_u16(a,uint32(g)))
if bC==aP{bG=g
goto aD
}
bD=g
bE=bC
aE:if bE==0{goto aF
}
aQ=bD+2
bF=int32(*_u16(a,uint32(aQ)))
if bF!=aP{bD=aQ
bE=bF
goto aE
}
bG=aQ
aD:bH=bG
aG:if bH!=0{goto aw
}
D=g
aR=aN
aS=40
aT=41
aU=93
aV=aO
aW=bB
aX=91
goto h
q: *_i32(a,uint32(b)+20)=9
D=25896640
aR=l
aS=40
aT=41
aU=93
aV=5
aW=l
aX=91
goto h
ax:bq=int32(*_u16(a,uint32(g)))
dc=int32(*(*uint16)(unsafe.Add(a,_consts[101])))
aJ=bq-dc
if bq==0{af=aJ
goto g
}
if aJ!=0{af=aJ
goto g
}
aK=g+2
aL=25896642
br=8
aH:bs=int32(*_u16(a,uint32(aK)))
dd=int32(*_u16(a,uint32(aL)))
aM=bs-dd
if bs==0{af=aM
goto g
}
if aM!=0{af=aM
goto g
}
bt=2
bu=br-1
if bu!=0{aK=aK+bt
aL=aL+bt
br=bu
goto aH
}
bv=0
aI:if bv!=0{goto ay
}
goto q
g:bv=af
goto aI
r: *_i32(a,uint32(l4))=1
goto H
az:aN=P
goto aA
aB:aO=P
goto aC
aF:bH=0
goto aG
J:E=D
F=l2
bQ=bP
aJ:de=int32(*_u16(a,uint32(E)))
*_u16(a,uint32(F))=uint16(de)
bR=2
df=int32(*_u16(a,uint32(E+bR)))
*_u16(a,uint32(F+bR))=uint16(df)
aY=4
dg=int32(*_u16(a,uint32(E+aY)))
*_u16(a,uint32(F+aY))=uint16(dg)
bS=6
dh=int32(*_u16(a,uint32(E+bS)))
*_u16(a,uint32(F+bS))=uint16(dh)
bT=8
aZ=F+bT
a0=bQ+aY
if e&2147483644!=a0{E=E+bT
F=aZ
bQ=a0
goto aJ
}
if bO==0{R=aZ
S=e
goto d
}
bU=aZ
bV=a0
goto K
N:d=z
goto O
P:c=b1
goto Q
R:if ah==0{goto aK
}
a3=Fn34360(m,l0,l1,c,d,l4)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
i=c
q=f+a3
ax=0
L=ag
N=k
r=base.B2i32(0<a3)
Z=p
ay=H
aa=a3
ab=I
ac=f
goto i
aK:b2=0
i=c
q=f
ax=b2
L=ag
N=k
r=b2
Z=p
ay=H
aa=ai
ab=I
ac=aj
goto i
S:b3=0
i=c
q=f
ax=b3
L=b3
N=k
r=ah
Z=p
ay=H
aa=ai
ab=I
ac=aj
goto i
W:dB=Fn35310(m,l0,l4)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if k!=0{goto aL
}
aM:an=dB
goto X
V:dz=Fn34363(m,l0,l1,c,d,l4)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
o=c
W=d
A=dz
J=1
X=k
B=p
goto e
U:dx=Fn34362(m,l0,l1,c,d,l4)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
o=c
W=d
A=dx
J=1
X=k
B=p
goto e
T:a4=0
dl= *_i32(a,uint32(l4))
if a4<dl{am=a4
goto j
}
if z<=0{goto s
}
if c!=0{goto s
}
*_i32(a,uint32(l4))=1
am=a4
j:o=c
W=d
A=am
J=1
X=k
B=f
goto e
s:if l0==0{goto aN
}
a5=l0
aO: *_i32(a,uint32(b)+92)=0
*_i32(a,uint32(b)+28)=a5
do=Fn37997(m,a5)
a=m.M
*_i32(a,uint32(b)+32)=do
dZ= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+8)=dZ
Fn35304(m,b+36,b+8,b+92)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(b)+92)
if 0<dq{goto aP
}
dr= *_i32(a,uint32(b)+88)
if dr==0{goto aQ
}
b7= *_i32(a,uint32(b)+36)
ds=Fn34361(m,8859707,l1,25896564,0,b7,b7,c,d,l4)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
al=ds
t:du=int32(*_u8(a,uint32(b)+44))
if du==0{am=al
goto j
}
dv= *_i32(a,uint32(b)+36)
Fn34280(m,dv)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
am=al
goto j
aN:dm=Fn34392(m)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
a5=dm
goto aO
aP: *_i32(a,uint32(l4))=1
al=0
goto t
aQ:ak=0
if l4==ak{goto k
}
b4= *_i32(a,uint32(l4))
if 0<b4{goto k
}
if ak<d{goto aR
}
if d==ak{goto aS
}
b5=15
aT:b6=b5
aU: *_i32(a,uint32(l4))=b6
k:al=ak
goto t
aR:a6=0
*_u16(a,uint32(c+a6))=uint16(a6)
if b4== -124{b6=a6
goto aU
}
goto k
aS:b5= -124
goto aT
aL:Fn35233(m,k)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto aM
Y:b8=0
o=c
W=d
A=b8
J=b8
X=an
B=p
goto e
u:U=Fn34361(m,8859707,l1,25896711,0,ao,ao,c,d,l4)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
*_i32(a,uint32(b)+36)=U
if U==0{goto aV
}
if U<d{goto aW
}
aX:a7=U+1
*_i32(a,uint32(b)+36)=a7
ap=0
aq=d-a7
dI=base.B2i32(aq<=ap)
if aq<=ap{goto aY
}
b9=aq
aZ:if aq<=ap{goto a0
}
ca=a7
a1:V=c+ca<<1
ar=b9
goto o
Z:if z<=0{goto u
}
if c!=0{goto u
}
*_i32(a,uint32(l4))=1
goto aa
aV:V=c
ar=d
goto o
aW:dH=61
*_u16(a,uint32(c+U<<1))=uint16(dH)
goto aX
aY:b9=ap
goto aZ
a0:ca=0
goto a1
ab: *_i32(a,uint32(l4))=0
goto ac
ad:cf=0
cg=V
ch=ar
goto ai
ae:cc=a8-1
*_i32(a,uint32(b)+36)=cc
cd=cc
goto af
ag:ce=b1
goto ah
aj:Y= *_i32(a,uint32(b)+24)
ci=Y+A
if W<ci{aw=o
goto l
}
as=o
a2:cj=int32(*_u16(a,uint32(as)))
if aS!=cj{goto a3
}
ck=aX
a4: *_u16(a,uint32(as))=uint16(ck)
a5:K=as+2
if uint32(K)<uint32(o+A<<1){as=K
goto a2
}
if Y<=0{aw=K
goto l
}
cl=Y&3
cm=0
if 4<=uint32(Y){goto a6
}
ct=K
cu=cm
a7:ba=O+6+cu<<1
bb=ct
cv=cl
a8:dP=int32(*_u16(a,uint32(ba)))
*_u16(a,uint32(bb))=uint16(dP)
cw=2
cx=bb+cw
cy=cv-1
if cy!=0{ba=ba+cw
bb=cx
cv=cy
goto a8
}
aw=cx
l:bc=aw
bd=f+ci
be=I
bf=1
goto p
a3:if cj!=aT{goto a5
}
ck=aU
goto a4
a6:at=0
cn=cm
a9:au=at+K
av=at+O
co=6
dL=int32(*_u16(a,uint32(av+co)))
*_u16(a,uint32(au))=uint16(dL)
cp=8
dM=int32(*_u16(a,uint32(av+cp)))
*_u16(a,uint32(au+2))=uint16(dM)
cq=4
dN=int32(*_u16(a,uint32(av+10)))
*_u16(a,uint32(au+cq))=uint16(dN)
dO=int32(*_u16(a,uint32(av+12)))
*_u16(a,uint32(au+co))=uint16(dO)
cr=at+cp
a9=cn+cq
if Y&2147483644!=a9{at=cr
cn=a9
goto a9
}
cs=cr+K
if cl==0{aw=cs
goto l
}
ct=cs
cu=a9
goto a7
ak:cz=dQ
goto al
am: *_i32(a,uint32(l4))=0
goto an
ao:if r==0{goto v
}
if L&255==0{goto v
}
dS= *_i32(a,uint32(b)+20)
if G!=0{goto ba
}
az=aV
bb:aA=h+3
aB=az-aA
bg=aB+q
if l3<bg{bk=i
goto w
}
aC=l2+q<<1
if aB<=0{goto bc
}
cC=3
cD=aB&cC
if uint32(cC)<=uint32(az-h-4){goto bd
}
cM=aC
cN=aA
be:bi=D+cN<<1
bj=cM
cO=cD
bf:dX=int32(*_u16(a,uint32(bi)))
*_u16(a,uint32(bj))=uint16(dX)
cP=2
cQ=bj+cP
cR=cO-1
if cR!=0{bi=bi+cP
bj=cQ
cO=cR
goto bf
}
bk=cQ
w:t=bk
u=bg
v=j
w=az
x=n
b:cV=t
C=u
bl=G+1
bm=v
cW=w
bn=x
goto ap
v:if G==0{goto bg
}
if q<=0{t=i
u=q
v=j
w=h
x=n
goto b
}
if r!=0{goto bh
}
s=ab
bi:if l2==0{t=i
u=s
v=j
w=h
x=n
goto b
}
if j==0{t=i
u=s
v=j
w=h
x=n
goto b
}
if l3<s+j{goto bj
}
if r!=0{goto bk
}
cT=Z
bl:if s<=0{goto x
}
cU=s<<1
if cU==0{goto x
}
base.MemoryCopy(m,l2,l2+cT<<1,cU)
x:t=i
u=s
v=j
w=h
x=n
goto b
ba:az=dS
goto bb
bc:t=aC
u=bg
v=j
w=aA
x=n
goto b
bd:aD=0
cE=aB&2147483644
cF=aA
bm:aE=aD+aC
aF=aD+(D+h<<1)
cG=6
dT=int32(*_u16(a,uint32(aF+cG)))
*_u16(a,uint32(aE))=uint16(dT)
cH=8
dU=int32(*_u16(a,uint32(aF+cH)))
*_u16(a,uint32(aE+2))=uint16(dU)
bh=4
dV=int32(*_u16(a,uint32(aF+10)))
*_u16(a,uint32(aE+bh))=uint16(dV)
dW=int32(*_u16(a,uint32(aF+12)))
*_u16(a,uint32(aE+cG))=uint16(dW)
cI=aD+cH
cJ=cF+bh
cK=cE-bh
if cK!=0{aD=cI
cE=cK
cF=cJ
goto bm
}
cL=cI+aC
if cD==0{bk=cL
goto w
}
cM=cL
cN=cJ
goto be
bg:cS=0
t=i
u=cS
v=cS
w=h
x=n
goto b
bh:s=aa
goto bi
bj:t=i
u=s
v=0
w=h
x=1
goto b
bk:cT=ac
goto bl
aq:Fn35233(m,N)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto ar
as:cY=0
*_u16(a,uint32(l2+C<<1))=uint16(cY)
if cX== -124{c0=cY
goto av
}
goto f
at:cZ= -124
goto au
}
func Fn35809(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var cj,p,c,q,C,ab,ac,ck,aD,L,cl,cm,b,u,a2,cn int32
var co,V,ad,a3,W,v,a4,cp,aE,cq,cr,cs,a5,ct,X,ae int32
var a6,Y,w,a7,aF,cu,a8,a9,af,ag,n,cv,cw,cx,aG,ba int32
var cy,cz,cA,x,aH,bb,cB,cC,aI,ah,y,bc,bd,cD,aJ,N int32
var be,bf,cE,bg,bh,cF,ai,i,cG,cH,e,r,Z,cI,bi,z int32
var bj,bk,aK,aj,s,f,aL,bl,aM,aN,bm,cJ,ak,al,g,t int32
var am,bn,cK,bo,bp,cL,bq,an,cM,br,bs,bt,bu,bv,ao,bw int32
var cN,bx,O,ap,by,o,j,bz,bA,cO,bB,cP,aq,bC,aO,bD int32
var bE,bF,ar,as,aP,bG,cQ,aQ,at,A,bH,bI,cR,aR,P,bJ int32
var bK,cS,bL,bM,cT,au,k,cU,d,D,cV,aS,bN,Q,aT,av int32
var E,aa,aw,bO,aU,F,R,bP,cW,cX,cY,S,ax,ay,l,bQ int32
var bR,bS,cZ,bT,az,G,bU,c0,c1,bV,bW,c2,bX,aV,H,c3 int32
var c4,c5,T,bY,c6,c7,aW,bZ,b0,aX,aA,aY,aB,U,aZ,b1 int32
var b2,b3,b4,b5,I,J,b6,b7,b8,b9,c8,ca,cb,aC,c9,da int32
var a0,B,db,dc,dd,cc,cd,ce,cf,h int32
var cg,ch,K,a1,de,ci,df int64
cj=m.G0
p=cj-16
m.G0=p
c= *_i32(a,uint32(l0)+60)
cg=2147483647
if uint64(cg)<=uint64(l1){goto y
}
ch=l1
z:if 0<=l1{goto A
}
q=0
B:C= *_i32(a,uint32(l0)+88)
if q<=C{b=q
u=C
goto f
}
if 0<=C{goto C
}
ab= *_i32(a,uint32(l0)+92)
if q<ab{b=q
u=C
goto f
}
if q<=ab{L=ab
goto l
}
ac=ab
D:ck=int32(*_u8(a,uint32(ac+c)))
if ck==0{L=ac
goto l
}
aD=ac+1
*_i32(a,uint32(l0)+92)=aD
if aD!=q{ac=aD
goto D
}
L=q
l:cl=int32(*_u8(a,uint32(L+c)))
if cl!=0{b=q
u=C
goto f
}
*_i32(a,uint32(l0)+88)=L
cm= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=cm& -3
b=L
u=L
f:K=base.I64_extend_i32_s(b)
if l2!=0{goto E
}
ci= *_i64(a,uint32(l0)+32)
if K!=ci{goto F
}
if b==0{goto m
}
X= *_i32(a,uint32(l0)+68)
ae= *_i32(a,uint32(X))
if b<=ae{Y=ae
w=X
goto n
}
a6= *_i32(a,uint32(X)+4)
if b<=a6{af=a6
ag=ae
n=X
goto g
}
Y=ae
w=X
n:if Y<b{goto G
}
H:if b==0{goto I
}
if K<=ci{goto o
}
df= *_i64(a,uint32(l0)+16)
if df<K{goto o
}
aF= *_i32(a,uint32(l0)+64)
cu= *_i32(a,uint32(aF)+20)
a8=int32(*_u8(a,uint32(aF+(b-cu)+132)))
a9= *_i32(a,uint32(aF)+8)
*_i32(a,uint32(l0)+40)=a8-a9
h=base.B2i32(a8!=a9)
a:m.G0=p+16
return h
y:ch=cg
goto z
A:q=base.I32_wrap_i64(ch)
goto B
C:b=C
u=C
goto f
m:cf=0
*_i32(a,uint32(l0)+40)=cf
h=cf
goto a
j:db= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=db
*_i32(a,uint32(l0)+64)=B
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(a0)
dc= *_i32(a,uint32(B)+16)
*_i32(a,uint32(l0)+28)=dc
dd= *_i32(a,uint32(B)+12)
cc= *_i32(a,uint32(B)+8)
cd=dd-cc
*_i32(a,uint32(l0)+44)=cd
ce= *_i32(a,uint32(B)+4)
*_i64(a,uint32(l0)+16)=base.I64_extend_i32_s(ce)
*_i32(a,uint32(l0)+48)=B+cc<<1+24
if ce!=b{goto m
}
*_i32(a,uint32(l0)+40)=cd
h=0
goto a
p:b8=I-r
*_u8(a,uint32(J+aK))=uint8(b8)
*_u8(a,uint32(b8+bk))=uint8(J)
*_i32(a,uint32(e)+12)=J
b9=0
*_i32(a,uint32(e)+8)=b9
*_i32(a,uint32(e)+4)=I
*_i32(a,uint32(e))=r
if b7==b9{goto J
}
*_i32(a,uint32(e)+16)=J
ca=J
K: *_i32(a,uint32(l0)+48)=aj
*_i32(a,uint32(e)+20)=r
*_i32(a,uint32(l0)+44)=J
cb=0
*_i32(a,uint32(l0)+40)=cb
*_i32(a,uint32(l0)+28)=ca
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(r)
*_i64(a,uint32(l0)+16)=base.I64_extend_i32_s(I)
aC=1
if cb<=Z{h=aC
goto a
}
c9= *_i32(a,uint32(l0)+92)
if I<=c9{h=aC
goto a
}
*_i32(a,uint32(l0)+92)=I
if b6==0{h=aC
goto a
}
*_i32(a,uint32(l0)+88)=I
da= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=da& -3
h=aC
goto a
L:b5=1
I=ap-b5
J=f
b6=b5
b7=0
goto p
o:if b==u{d=w
D=b
goto q
}
cQ=int32(*_i8(a,uint32(b+c)))
if-65<cQ{d=w
D=b
goto q
}
if b<=0{k=b
goto c
}
aQ=int32(*_i8(a,uint32(c+b)))
if-65<aQ{k=b
goto c
}
at=b-1
A=int32(*_u8(a,uint32(c+at)))
if uint32((A+62)&255)<=50{goto M
}
if at<=0{k=b
goto c
}
if-65<base.I32_extend8_s(A){k=b
goto c
}
aR=b-2
P=int32(*_u8(a,uint32(c+aR)))
if uint32((P+32)&255)<=20{goto N
}
if aR<=0{k=b
goto c
}
if-65<base.I32_extend8_s(P){k=b
goto c
}
bJ=b-3
bK=int32(*_u8(a,uint32(c+bJ)))
if 4<uint32((bK+16)&255){k=b
goto c
}
cS=int32(*_u8(a,uint32(int32(uint32(P)>>4))+uint32(_consts[102])))
if int32(uint32(cS)>>(uint(bK&7)%32))&1!=0{au=bJ
goto h
}
k=b
c:cU= *_i32(a,uint32(l0)+68)
d=cU
D=k
q:cV= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=cV
*_i32(a,uint32(l0)+64)=d
aS=34
*_u8(a,uint32(d)+233)=uint8(aS)
bN=101
*_u8(a,uint32(d)+130)=uint8(bN)
Q=D-bN
aT=d+96
av=d+24
E=D
aa=aS
aw=aS
O:if E<=0{aB=E
U=aa
aZ=aw
goto r
}
if E-Q<6{aB=E
U=aa
aZ=aw
goto r
}
bO=1
aU=E-bO
*_i32(a,uint32(p)+12)=aU
F=aa-bO
R=int32(*_u8(a,uint32(aU+c)))
bP=base.I32_extend8_s(R)
if 0<=bP{goto P
}
S=p+12
if R&192!=128{goto b
}
ax= *_i32(a,uint32(S))
if ax<=0{goto b
}
ay=ax-1
l=int32(*_u8(a,uint32(c+ay)))
if uint32((l+62)&255)<=50{goto Q
}
if ay<=0{goto b
}
if-65<base.I32_extend8_s(l){goto b
}
bT=R&63
az=ax-2
G=int32(*_u8(a,uint32(c+az)))
if uint32((G+32)&255)<=20{goto R
}
if az<=0{goto b
}
if-65<base.I32_extend8_s(G){goto b
}
bV=ax-3
bW=int32(*_u8(a,uint32(c+bV)))
if 4<uint32((bW+16)&255){goto b
}
c2=int32(*_u8(a,uint32(int32(uint32(G)>>4))+uint32(_consts[102])))
bX=bW&7
if int32(uint32(c2)>>(uint(bX)%32))&1==0{goto b
}
*_i32(a,uint32(S))=bV
aV=G<<12&258048|bX<<18|(l<<6&4032|bT)
s:H=aV
k:if 65536<=H{goto S
}
T=F
bY=H
T: *_u16(a,uint32(av+T<<1))=uint16(bY)
c6= *_i32(a,uint32(p)+12)
c7=c6-Q
*_u8(a,uint32(T+aT))=uint8(c7)
aW=E
U: *_u8(a,uint32(aW+(d-D+232)))=uint8(T)
bZ=aW-1
b0= *_i32(a,uint32(p)+12)
if b0<bZ{aW=bZ
goto U
}
aX=b0
aA=T
aY=T
V:if 2<aA{E=aX
aa=aA
aw=aY
goto O
}
aB=aX
U=aA
aZ=aY
r: *_i32(a,uint32(d)+20)=Q
b1=34
*_i32(a,uint32(d)+12)=b1
*_i32(a,uint32(d)+8)=U
*_i32(a,uint32(d)+4)=D
*_i32(a,uint32(d))=aB
b2=aZ-U
*_i32(a,uint32(d)+16)=b2
b3=b1-U
*_i32(a,uint32(l0)+44)=b3
*_i32(a,uint32(l0)+40)=b3
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(aB)
*_i32(a,uint32(l0)+28)=b2
*_i64(a,uint32(l0)+16)=base.I64_extend_i32_s(D)
b4=1
*_i32(a,uint32(l0)+48)=av+U<<(uint(b4)%32)
h=b4
goto a
t:cC=int32(*_i8(a,uint32(b+c)))
if cC<= -65{goto W
}
e=v
r=b
Z=u
X:cI= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=cI
*_i32(a,uint32(l0)+64)=e
bi=2147483647
if uint32(bi)<=uint32(Z){goto Y
}
z=Z
Z:bj=132
bk=e+bj
aK=e+96
aj=e+24
s=r
f=0
aL=0
aa:bl=s+c
aM=int32(*_i8(a,uint32(bl)))
if 0<aM{goto ab
}
if aL&255==0{goto ac
}
ak=aM
ad:al=ak&255
g=s+1
if 0<=base.I32_extend8_s(ak){goto ae
}
t=65533
if g==z{goto af
}
am=ak&255
if 224<=uint32(am){goto ag
}
if uint32(am)<194{goto ah
}
ao=g
bw=al&31
ai:cN=int32(*_u8(a,uint32(ao+c)))
bx=(cN^ -128)&255
if 63<uint32(bx){o=ao
j=t
goto e
}
O=bw<<6|bx
ap=ao+1
aj:by=0
if base.B2i32(O==by)&base.B2i32(Z<by)!=0{goto L
}
if 65535<uint32(O){goto ak
}
o=ap
j=O
e:bz=1
*_u16(a,uint32(aj+f<<(uint(bz)%32)))=uint16(j)
aq=o
bC=base.B2i32(j==0)
aO=f+bz
al:bD=aO-f
if bD!=0{goto am
}
an:if g<aq{goto ao
}
bE=g
ap:bF=bE-s
if bF!=0{goto aq
}
ar:ar=aq
as=aO
aP=1
bG=bC
as:if ar<z{goto at
}
au:I=ar
J=as
b6=bG
b7=base.B2i32(aP&255==0)
goto p
u:aH=0
*_u8(a,uint32(x)+132)=uint8(aH)
*_u8(a,uint32(x)+96)=uint8(aH)
*_i32(a,uint32(x))=b
*_i32(a,uint32(x)+20)=b
*_i32(a,uint32(x)+16)=aH
*_i64(a,uint32(x)+8)=0
*_i32(a,uint32(x)+4)=b
bb= *_i32(a,uint32(l0)+68)
cB= *_i32(a,uint32(bb))
a0=cB
B=bb
goto j
av:cA= *_i32(a,uint32(v)+4)
if b==cA{a0=W
B=v
goto j
}
x=v
goto u
g:cv= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=cv
*_i32(a,uint32(l0)+64)=n
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(ag)
*_i64(a,uint32(l0)+16)=base.I64_extend_i32_s(af)
cw= *_i32(a,uint32(n)+16)
*_i32(a,uint32(l0)+28)=cw
cx= *_i32(a,uint32(n)+12)
aG= *_i32(a,uint32(n)+8)
*_i32(a,uint32(l0)+44)=cx-aG
ba=1
*_i32(a,uint32(l0)+48)=n+aG<<(uint(ba)%32)+24
cy= *_i32(a,uint32(n)+20)
cz=int32(*_u8(a,uint32(n+(b-cy)+132)))
*_i32(a,uint32(l0)+40)=cz-aG
h=ba
goto a
E:a1= *_i64(a,uint32(l0)+16)
if K!=a1{goto aw
}
if b==u{goto ax
}
V= *_i32(a,uint32(l0)+68)
ad= *_i32(a,uint32(V))
if b<ad{W=ad
v=V
goto v
}
a3= *_i32(a,uint32(V)+4)
if b<a3{af=a3
ag=ad
n=V
goto g
}
W=ad
v=V
v:if W<=b{goto ay
}
az:if b==u{goto aA
}
if a1<=K{goto t
}
de= *_i64(a,uint32(l0)+32)
if K<de{goto t
}
aE= *_i32(a,uint32(l0)+64)
cq= *_i32(a,uint32(aE)+20)
cr=int32(*_u8(a,uint32(aE+(b-cq)+132)))
cs= *_i32(a,uint32(aE)+8)
*_i32(a,uint32(l0)+40)=cr-cs
h=1
goto a
aw:a2= *_i32(a,uint32(l0)+68)
cn= *_i32(a,uint32(a2))
W=cn
v=a2
goto v
ax:co= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+40)=co
h=0
goto a
ay:a4= *_i32(a,uint32(v)+4)
if b<a4{af=a4
ag=W
n=v
goto g
}
goto az
aA:if K!=a1{goto av
}
cp= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+40)=cp
h=0
goto a
F:a5= *_i32(a,uint32(l0)+68)
ct= *_i32(a,uint32(a5))
Y=ct
w=a5
goto n
G:a7= *_i32(a,uint32(w)+4)
if b<=a7{af=a7
ag=Y
n=w
goto g
}
goto H
I:if Y!=0{x=w
goto u
}
a0=0
B=w
goto j
W:if b<=0{i=b
goto d
}
aI=int32(*_i8(a,uint32(c+b)))
if-65<aI{i=b
goto d
}
ah=b-1
y=int32(*_u8(a,uint32(c+ah)))
if uint32((y+62)&255)<=50{goto aB
}
if ah<=0{i=b
goto d
}
if-65<base.I32_extend8_s(y){i=b
goto d
}
aJ=b-2
N=int32(*_u8(a,uint32(c+aJ)))
if uint32((N+32)&255)<=20{goto aC
}
if aJ<=0{i=b
goto d
}
if-65<base.I32_extend8_s(N){i=b
goto d
}
be=b-3
bf=int32(*_u8(a,uint32(c+be)))
if 4<uint32((bf+16)&255){i=b
goto d
}
cE=int32(*_u8(a,uint32(int32(uint32(N)>>4))+uint32(_consts[102])))
if int32(uint32(cE)>>(uint(bf&7)%32))&1!=0{ai=be
goto i
}
i=b
d:cG= *_i32(a,uint32(l0)+68)
cH= *_i32(a,uint32(l0)+88)
e=cG
r=i
Z=cH
goto X
i:i=ai
goto d
aB:if uint32(y)<224{ai=ah
goto i
}
if uint32(y)<=239{goto aD
}
bc=int32(uint32(aI&240)>>4)+26275337
bd=y&7
aE:cD=int32(*_u8(a,uint32(bc)))
if int32(uint32(cD)>>(uint(bd)%32))&1!=0{ai=ah
goto i
}
i=b
goto d
aD:bc=y&15+9432376
bd=int32(uint32(aI&224)>>5)
goto aE
w:cF=int32(*_u8(a,uint32(bg)))
if int32(uint32(cF)>>(uint(bh)%32))&1==0{i=b
goto d
}
ai=aJ
goto i
aF:bg=int32(uint32(y)>>4)+26275337
bh=N&7
goto w
aC:if 239<uint32(N){goto aF
}
bg=N&15+9432376
bh=int32(uint32(y)>>5)
goto w
Y:z=bi
goto Z
ab:aN=1
*_u16(a,uint32(aj+f<<(uint(aN)%32)))=uint16(aM)
bm=s-r
*_u8(a,uint32(f+aK))=uint8(bm)
*_u8(a,uint32(bm+bk))=uint8(f)
ar=s+aN
as=f+aN
aP=aL
bG=0
goto as
ac: *_i32(a,uint32(e)+16)=f
cJ=int32(*_u8(a,uint32(bl)))
ak=cJ
goto ad
ak:bA=aj+f<<1
cO=int32(uint32(O)>>10)-10304
*_u16(a,uint32(bA))=uint16(cO)
bB=2
cP=O&1023|56320
*_u16(a,uint32(bA+bB))=uint16(cP)
aq=ap
bC=0
aO=f+bB
goto al
ae:O=al
ap=g
goto aj
af:o=z
j=t
goto e
ag:if uint32(am)<=239{goto aG
}
if 244<uint32(am){goto aH
}
bp=int32(*_u8(a,uint32(g+c)))
cL=int32(*_i8(a,uint32(int32(uint32(bp)>>4))+uint32(_consts[103])))
bq=al-240
if int32(uint32(cL)>>(uint(bq)%32))&1==0{goto aI
}
an=s+2
if z==an{goto aJ
}
cM=int32(*_u8(a,uint32(an+c)))
br=cM^ -128
if 63<uint32(br&255){o=an
j=t
goto e
}
bs=an
bt=bp&63|bq<<6
bu=br
aK:bv=bs+1
if z==bv{goto aL
}
ao=bv
bw=bu&255|bt<<6
goto ai
aG:bn=al&15
cK=int32(*_u8(a,uint32(bn)+uint32(_consts[104])))
bo=int32(*_u8(a,uint32(g+c)))
if int32(uint32(cK)>>(uint(int32(uint32(bo)>>5))%32))&1!=0{bs=g
bt=bn
bu=bo&63
goto aK
}
o=g
j=t
goto e
aH:o=g
j=t
goto e
aI:o=g
j=t
goto e
aJ:o=z
j=t
goto e
aL:o=z
j=t
goto e
ah:o=g
j=t
goto e
am:base.MemoryFill(m,f+aK,s-r,bD)
goto an
ao:bE=aq
goto ap
aq:base.MemoryFill(m,s+(e-r+bj),f,bF)
goto ar
at:if as<32{s=ar
f=as
aL=aP
goto aa
}
goto au
h:k=au
goto c
M:if uint32(A)<224{au=at
goto h
}
if uint32(A)<=239{goto aM
}
bH=int32(uint32(aQ&240)>>4)+26275337
bI=A&7
aN:cR=int32(*_u8(a,uint32(bH)))
if int32(uint32(cR)>>(uint(bI)%32))&1!=0{au=at
goto h
}
k=b
goto c
aM:bH=A&15+9432376
bI=int32(uint32(aQ&224)>>5)
goto aN
x:cT=int32(*_u8(a,uint32(bL)))
if int32(uint32(cT)>>(uint(bM)%32))&1==0{k=b
goto c
}
au=aR
goto h
aO:bL=int32(uint32(A)>>4)+26275337
bM=P&7
goto x
N:if 239<uint32(P){goto aO
}
bL=P&15+9432376
bM=int32(uint32(A)>>5)
goto x
P: *_u16(a,uint32(av+F<<1))=uint16(bP)
*_u8(a,uint32(d+132+(aU-Q)))=uint8(F)
cW= *_i32(a,uint32(p)+12)
cX=cW-Q
*_u8(a,uint32(F+aT))=uint8(cX)
cY= *_i32(a,uint32(p)+12)
aX=cY
aA=F
aY=aw
goto V
aP:aV=65533
goto s
b:goto aP
Q:if uint32(l)<=223{goto aQ
}
if uint32(l)<=239{goto aR
}
bR=l&7
bS=int32(uint32(R)>>4)&11+26275337
aS:cZ=int32(*_u8(a,uint32(bS)))
if int32(uint32(cZ)>>(uint(bR)%32))&1==0{goto b
}
*_i32(a,uint32(S))=ay
H=65533
goto k
aQ: *_i32(a,uint32(S))=ay
H=R&63|l<<6-12288
goto k
aR:bQ=5
bR=int32(uint32(R)>>(uint(bQ)%32))&bQ
bS=l&15+9432376
goto aS
R:if uint32(G)<=239{goto aT
}
c1=int32(*_u8(a,uint32(int32(uint32(l)>>4))+uint32(_consts[102])))
if int32(uint32(c1)>>(uint(G&7)%32))&1==0{goto b
}
*_i32(a,uint32(S))=az
H=65533
goto k
aT:bU=G&15
c0=int32(*_u8(a,uint32(bU)+uint32(_consts[104])))
if int32(uint32(c0)>>(uint(int32(uint32(l)>>5))%32))&1==0{goto b
}
*_i32(a,uint32(S))=az
aV=l<<6&4032|bU<<12|bT
goto s
S:c3=H&1023|56320
*_u16(a,uint32(av+F<<1))=uint16(c3)
c4= *_i32(a,uint32(p)+12)
c5=c4-Q
*_u8(a,uint32(F+aT))=uint8(c5)
T=aa-2
bY=int32(uint32(H)>>10)-10304
goto T
J:c8= *_i32(a,uint32(e)+16)
ca=c8
goto K
}
func _f32(a unsafe.Pointer,x uint32)*float32{return(*float32)(unsafe.Add(a,x))}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
