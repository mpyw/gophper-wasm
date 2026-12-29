//go:build !arm64 && !amd64

package p117
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p116"
"unsafe"
)
func Fn524(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,e,E,F,G,H,I,J,c,h,K,L,N,O,P,r int32
var Q,s,t,R,g,u,S,l,T,U,v,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,b,ag,ah,ai,w,aj,i,x,ak,y int32
var o,al,n,z,am,an,ao,f,ap,aq,ar,as,at,au,av,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int32
var aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2 int32
var a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi int32
var bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4 int32
var b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,j,k,ch,p int32
var ci,cj,A,ck,q,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv int32
var cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL int32
var cM,cN,cO int32
var B,C,d int64
_,_=O,cN
D=m.G0
e=D-16
m.G0=e
E= *_i32(a,uint32(l0)+28)
F= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(e)+4)=F
*_i32(a,uint32(e))=e+12
G=Fn11538(m,E,9242667,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto d
}
I= *_i32(a,uint32(e)+12)
J= *_i32(a,uint32(I))
c= *_i32(a,uint32(J-8))
h=Fn17197(m,24127388)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if h!=0{goto g
}
h:O=Fn17198(m,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
r=Fn17917(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if r!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=2
d:m.G0=e+16
return
a:return
k:W=Fn17205(m,h,3,0,e+8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn13254(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=Y
aa=Fn18557(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn11550(m,l1,8541551,4,base.I64_extend_i32_s(aa))
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(e)+8)
Fn11556(m,l1,8418371,3,ad,W)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=m.G0
b=af-112
m.G0=b
ag= *_i32(a,uint32(c))
if ag!= -1{goto l
}
B= -1
w=0
aj=m.G0
i=aj-16
m.G0=i
*_i32(a,uint32(i)+12)=w
x= *_i32(a,uint32(c)+48)
if x!=0{goto m
}
y= *_i32(a,uint32(c)+8)
if y==0{n=w
goto e
}
o=0
Fn18385(m,o,o,o,i+12,y)
a=m.M
al= *_i32(a,uint32(i)+12)
n=al
e:m.G0=i+16
if n==0{d=B
goto b
}
z=Fn19066(m,n)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if z==0{d=B
goto b
}
an=Fn18392(m,z)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f=an
n:C= -1
if f<=407{goto o
}
switch f-1034{case 0:goto p
case 1:goto q
default:}
switch f-1087{case 0:goto r
case 1:goto s
default:}
if f!=408{d=C
goto b
}
cc=Fn13254(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(b)+96)=775
*_i32(a,uint32(b)+88)=cc
Fn11557(m,l1,9116742,2,b+88)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn18594(m,c,b,64,b+108)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf<=0{goto c
}
j= *_i32(a,uint32(b)+108)
k=Fn11462(m,(j+28)&-8)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
p=k+20
if j!=0{goto t
}
u:ci=0
*_u8(a,uint32(j+p))=uint8(ci)
Fn11554(m,b+88,8935976,10,k)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
A=Fn19060(m,p)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if A==0{goto c
}
q=Fn19055(m,A)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if q==0{goto c
}
cm=Fn19064(m,b,80,q,1)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn11556(m,b+88,9017253,9,b,cm)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
Fn17014(m,q)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
c: *_i32(a,uint32(b))=0
cq=Fn18601(m,c,8425763,b)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if 0<cq{goto v
}
w: *_i32(a,uint32(b))=0
cw=Fn18601(m,c,8405819,b)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if 0<cw{goto x
}
y: *_i32(a,uint32(b))=0
cC=Fn18601(m,c,8438167,b)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if 0<cC{goto z
}
f:d=3
b:m.G0=b+112
Fn11550(m,l1,8922776,4,d)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=Fn17198(m,h)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto d
g:L=Fn19111(m,h,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto k
}
goto h
i:s= *(*int32)(unsafe.Add(a,_consts[1]))
if s==0{goto A
}
g=s
B:u=r
C:S= *_i32(a,uint32(g)+64)
l=base.I32_rem_s(S+1,int32(16))
*_i32(a,uint32(g)+64)=l
T= *_i32(a,uint32(g)+68)
if T==l{goto D
}
E: *_i32(a,uint32(g+l<<2))=u
v=Fn17917(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if v!=0{u=v
goto C
}
goto j
A:t=Fn11492(m,1,72)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=t
g=t
goto B
D:U=base.I32_rem_s(base.I32_extend8_s(l+1),int32(16))
*_i32(a,uint32(g)+68)=U
goto E
l:ah=Fn18585(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f=ah
goto n
m:ak= *_i32(a,uint32(x)+12)
n=ak
goto e
s:Fn589(m,l1,9368420,c)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
d=7
goto b
q:Fn589(m,l1,9368415,c)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
d=6
goto b
r:Fn589(m,l1,9364125,c)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
d=5
goto b
p:Fn589(m,l1,9363848,c)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
d=4
goto b
F:bL=Fn13254(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+96)=775
*_i32(a,uint32(b)+88)=bL
Fn11557(m,l1,8831294,2,b+88)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(b))=0
bO=Fn18601(m,c,8696614,b)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if 0<bO{goto G
}
H: *_i32(a,uint32(b))=0
bU=Fn18601(m,c,8863197,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if 0<bU{goto I
}
J: *_i32(a,uint32(b))=0
b0=Fn18601(m,c,8438167,b)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if 0<b0{goto K
}
L: *_i32(a,uint32(b))=0
b6=Fn18601(m,c,9137268,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if 0<b6{goto M
}
N:d=2
goto b
O:aW=Fn13254(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+96)=775
*_i32(a,uint32(b)+88)=aW
Fn11557(m,l1,9149553,3,b+88)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b))=0
aZ=Fn18601(m,c,8768921,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if 0<aZ{goto P
}
Q: *_i32(a,uint32(b))=0
a5=Fn18601(m,c,8996497,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if 0<a5{goto R
}
S: *_i32(a,uint32(b))=0
bb=Fn18601(m,c,9106488,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if 0<bb{goto T
}
U: *_i32(a,uint32(b))=0
bh=Fn18601(m,c,9417561,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if 0<bh{goto V
}
W: *_i32(a,uint32(b))=0
bn=Fn18601(m,c,9403664,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if 0<bn{goto X
}
Y: *_i32(a,uint32(b))=0
bt=Fn18601(m,c,9413714,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if 0<bt{goto Z
}
aa: *_i32(a,uint32(b))=0
bz=Fn18601(m,c,9403278,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if 0<bz{goto ab
}
ac: *_i32(a,uint32(b))=0
bF=Fn18601(m,c,9413728,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if 0<bF{goto ad
}
ae:d=0
goto b
o:if f==6{goto O
}
if f==28{goto F
}
if f!=116{d=C
goto b
}
ap=Fn13254(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+96)=775
*_i32(a,uint32(b)+88)=ap
Fn11557(m,l1,9150121,3,b+88)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(b))=0
as=Fn18601(m,c,8696614,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if 0<as{goto af
}
ag: *_i32(a,uint32(b))=0
ay=Fn18601(m,c,8686703,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if 0<ay{goto ah
}
ai: *_i32(a,uint32(b))=0
aE=Fn18601(m,c,8863197,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if 0<aE{goto aj
}
ak: *_i32(a,uint32(b))=0
aK=Fn18601(m,c,8438167,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if 0<aK{goto al
}
am: *_i32(a,uint32(b))=0
aQ=Fn18601(m,c,9137268,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if 0<aQ{goto an
}
ao:d=1
goto b
af:au= *_i32(a,uint32(b))
Fn581(m,b+88,au,8696614)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b))
Fn17307(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto ag
ah:aA= *_i32(a,uint32(b))
Fn581(m,b+88,aA,8686703)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b))
Fn17307(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto ai
aj:aG= *_i32(a,uint32(b))
Fn581(m,b+88,aG,8863197)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(b))
Fn17307(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto ak
al:aM= *_i32(a,uint32(b))
Fn581(m,b+88,aM,8413241)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b))
Fn17307(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto am
an:aS= *_i32(a,uint32(b))
Fn581(m,b+88,aS,8414140)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(b))
Fn17307(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto ao
P:a1= *_i32(a,uint32(b))
Fn581(m,b+88,a1,8768921)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(b))
Fn17307(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto Q
R:a7= *_i32(a,uint32(b))
Fn581(m,b+88,a7,8996497)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(b))
Fn17307(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto S
T:bd= *_i32(a,uint32(b))
Fn581(m,b+88,bd,9106488)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b))
Fn17307(m,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto U
V:bj= *_i32(a,uint32(b))
Fn581(m,b+88,bj,8696614)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(b))
Fn17307(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto W
X:bp= *_i32(a,uint32(b))
Fn581(m,b+88,bp,8686703)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(b))
Fn17307(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto Y
Z:bv= *_i32(a,uint32(b))
Fn581(m,b+88,bv,9417902)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(b))
Fn17307(m,bx)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto aa
ab:bB= *_i32(a,uint32(b))
Fn581(m,b+88,bB,9417892)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(b))
Fn17307(m,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto ac
ad:bH= *_i32(a,uint32(b))
Fn581(m,b+88,bH,8690601)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(b))
Fn17307(m,bJ)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto ae
G:bQ= *_i32(a,uint32(b))
Fn581(m,b+88,bQ,8696614)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(b))
Fn17307(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto H
I:bW= *_i32(a,uint32(b))
Fn581(m,b+88,bW,8863197)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(b))
Fn17307(m,bY)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto J
K:b2= *_i32(a,uint32(b))
Fn581(m,b+88,b2,8413241)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(b))
Fn17307(m,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto L
M:b8= *_i32(a,uint32(b))
Fn581(m,b+88,b8,8414140)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(b))
Fn17307(m,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto N
t:base.MemoryCopy(m,p,b,j)
goto u
v:cs= *_i32(a,uint32(b))
Fn581(m,b+88,cs,8433110)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *_i32(a,uint32(b))
Fn17307(m,cu)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto w
x:cy= *_i32(a,uint32(b))
Fn581(m,b+88,cy,8424937)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(b))
Fn17307(m,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto y
z:cE= *_i32(a,uint32(b))
Fn581(m,b+88,cE,9106488)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *_i32(a,uint32(b))
Fn17307(m,cG)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
goto f
goto f
}
func Fn1113(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32){a:=m.M
var aq,bL,c,H,I,bM,ar,as,at,J,K,bN,h,L,au,N int32
var O,p,g,av,aw,q,ax,ay,bO,az,aA,bP,x,aB,y,aC int32
var r,aD,aE,P,aF,bQ,bR,aG,aH,bS,aI,bT,aJ,aK,aL,aM int32
var aN,aO,Q,R,bU,S,T,z,A,aP,s,aQ,U,aR,e int32
var aS,aT,V,aU,aV,aW,aX,aY,W,aZ,a0,a1,a2,a3,a4,a5 int64
var X,k,B,a6,a7,a8,a9,ba,bb,t,i,C,bc,Y,Z,aa int64
var j,ab,u,b,bd,l,be,d,f,bf,bg,bh,v,ac,ad,bi int64
var n,bj,ae,bk,af,bl,ag,bm,bn,bV,bo,bp,bq,br,bs,bt int64
var D,ah,bu,bv,bw,bx,by,bz,bA,ai,E,aj,bB,bC,bD,bE int64
var bF,bG,ak,F,al,am,w,an,ao,bH,o,bI,ap,G,bJ,bK int64
_=bO
aq=0
bL=m.G0
c=bL-32
m.G0=c
if uint64(l0-324542847)<=18446744073385356766{goto m
}
I=base.I32_div_u_s(base.I32_wrap_i64(l0)-347687,int32(6940))
aS=base.I64_extend_i32_u(I)
aT=aS*45971+31524
V=16
aU=int64(uint64(aT)>>(uint(V)%64))+aS*2744
bM=base.I32_div_u_s(base.I32_wrap_i64(aU),int32(25920))
aV=base.I64_extend_i32_u(bM)
aW=(aV*281474976684736+aU)<<(uint(V)%64)|aT&65535
aX=base.I64_div_u_s(aW,int64(25920))
aY=aX*-25920+aW
W=aX|aV<<(uint(V)%64)
aZ=l0-354627
if W<aZ{goto n
}
k=W
B=aY
at=I
o:a6=l0-348071
if k<=a6{goto p
}
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c)+16)=B
*_i64(a,uint32(c)+24)=k
bc=base.I64_rem_u_s(k,int64(7))
Y=k
Z=bc
N=base.I32_wrap_i64(bc)
aa=B
O=aq
f:j=Y
ab=Z
p=N
u=aa
g=O
av=1
q:b=l0-347997
if u<=19439{goto r
}
bd=j+1
aw=p+1
if aw==7{be=bd
goto s
}
l=bd
q=aw
c:if 5<uint32(q){d=l
goto g
}
if int32(1)<<(uint(q)%32)&41==0{d=l
goto g
}
be=l
s:d=be+1
g:ax=at*19
f=d<<32
ay=base.I32_wrap_i64(d)
if base.I64_extend32_s(d)<=b{goto t
}
aD=ax+g
*_i32(a,uint32(l1))=aD
if(f-760209211392)>>32<=b{goto u
}
*_i32(a,uint32(l2))=7
P=base.I32_wrap_i64(b-d)+207
*_i32(a,uint32(l3))=P
aF=1
bQ=base.I32_rem_s(aD-aF,int32(19))
if aF<<(uint(bQ)%32)&337060!=0{goto v
}
if 0<P{goto b
}
aH= -2
w:bS= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=aH+bS
aI= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=aI+30
if-30<aI{goto b
}
bT= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bT-1
aJ= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=aJ+29
if-29<aJ{goto b
}
bk=0
aK=0
af=j-365
bl=base.I64_div_s(af+310,int64(6940))
ag=base.I64_extend32_s(bl)
bm=ag*45971+31524
bn=int64(uint64(bm)>>16)
bV=base.I64_div_u_s(bn^9223372036854775800,int64(2744))
if uint64(ag)<=uint64(bV){goto x
}
D=bk
ah=bk
y:aL=base.I32_wrap_i64(bl)
bu=af-6630
if D<bu{goto z
}
E=D
aj=ah
aO=aL
A:bB=af-74
if bB<E{al=E
T=aK
am=aj
goto h
}
bC=E
Q=aK
bD=aj
R=10393648
B:bU= *_i32(a,uint32(R))
bE=bD+base.I64_extend_i32_s(bU*765433)
bF=25920
bG=base.I64_div_s(bE,bF)
ak=bE-bG*bF
S=Q+1
F=bC+bG
if 16<uint32(Q){al=F
T=S
am=ak
goto h
}
if F<=bB{bC=F
Q=S
bD=ak
R=R+4
goto B
}
al=F
T=S
am=ak
h: *_i32(a,uint32(c+12))=aO
*_i64(a,uint32(c+24))=al
*_i32(a,uint32(c+8))=T
*_i64(a,uint32(c+16))=am
z= *_i32(a,uint32(c)+8)
w= *_i64(a,uint32(c)+24)
an=base.I64_rem_s(w,int64(7))
A=base.I32_wrap_i64(an)
ao= *_i64(a,uint32(c)+16)
if ao<=19439{goto C
}
bH=w+1
aP=A+1
if aP==7{bI=bH
goto D
}
o=bH
s=aP
d:if 5<uint32(s){ap=o
goto i
}
if int32(1)<<(uint(s)%32)&41==0{ap=o
goto i
}
bI=o
D:ap=bI+1
i:aQ=ay
U=base.I32_wrap_i64(ap)
E:G=b-base.I64_extend_i32_s(U)
bJ=G-29
aR=aQ-U
if base.B2i32(aR!=385)&base.B2i32(aR!=355)==0{goto F
}
if G<=58{goto G
}
bK= -58
H: *_i32(a,uint32(l2))=3
e=base.I32_wrap_i64(G+bK)
a: *_i32(a,uint32(l3))=e
b:m.G0=c+32
return
m:H=0
*_i32(a,uint32(l1))=H
*_i32(a,uint32(l2))=H
e=H
goto a
n:a0=W
a1=aY
ar=I
I:a2=a1+179876755
a3=25920
a4=base.I64_div_s(a2,a3)
a5=a2-a4*a3
as=ar+1
X=a0+a4
if X<aZ{a0=X
a1=a5
ar=as
goto I
}
k=X
B=a5
at=as
goto o
p:a7=k
J=aq
a8=B
K=10393648
J:bN= *_i32(a,uint32(K))
a9=a8+base.I64_extend_i32_s(bN*765433)
ba=25920
bb=base.I64_div_s(a9,ba)
t=a9-bb*ba
h=J+1
i=a7+bb
if 16<uint32(J){goto K
}
if i<=a6{a7=i
J=h
a8=t
K=K+4
goto J
}
K: *_i32(a,uint32(c)+8)=h
*_i64(a,uint32(c)+16)=t
*_i64(a,uint32(c)+24)=i
C=base.I64_rem_s(i,int64(7))
L=base.I32_wrap_i64(C)
if 18<uint32(h){Y=i
Z=C
N=L
aa=t
O=h
goto f
}
au=0
if int32(1)<<(uint(h)%32)&337060==au{Y=i
Z=C
N=L
aa=t
O=h
goto f
}
j=i
ab=C
p=L
u=t
g=h
av=au
goto q
r:if base.B2i32(ab==2)&av&base.B2i32(9924<=u)!=0{goto L
}
if u<16789{goto M
}
if int32(base.Ui32(int32(149833))>>(uint(g)%32))&base.B2i32(uint32(g)<18)&base.B2i32(ab==1)==0{l=j
q=p
goto c
}
L:l=j+1
q=p+1
goto c
M:l=j
q=p
goto c
t: *_i32(a,uint32(l1))=ax+g+1
if b<(f+253403070464)>>32{goto N
}
bP= *_i32(a,uint32(g<<2)+uint32(_consts[2]))
bf=u+base.I64_extend_i32_s(bP*765433)
bg=25920
bh=base.I64_div_s(bf,bg)
v=bh+j
ac=base.I64_rem_s(v,int64(7))
x=base.I32_wrap_i64(ac)
ad=bf-bh*bg
if ad<=19439{goto O
}
bi=v+1
aC=x+1
if aC==7{bj=bi
goto P
}
n=bi
r=aC
e:if 5<uint32(r){ae=n
goto j
}
if int32(1)<<(uint(r)%32)&41==0{ae=n
goto j
}
bj=n
P:ae=bj+1
j:aQ=base.I32_wrap_i64(ae)
U=ay
goto E
N:bO=base.B2i32(b<(f+128849018880)>>32)
if b<(f+128849018880)>>32{goto Q
}
az=2
R: *_i32(a,uint32(l2))=az
if b<(f+128849018880)>>32{goto S
}
aA= -29
T:e=base.I32_wrap_i64(b-d)+aA
goto a
Q:az=1
goto R
S:aA=1
goto T
O:if uint32(g)<18{goto U
}
aB= -18
V:y=aB+g
if ad<9924{goto k
}
if ac!=2{goto k
}
if(int32(base.Ui32(int32(187227))>>(uint(y)%32))|base.B2i32(18<uint32(y)))&1!=0{goto W
}
k:if ad<16789{n=v
r=x
goto e
}
if int32(base.Ui32(int32(149833))>>(uint(y)%32))&base.B2i32(uint32(y)<18)&base.B2i32(ac==1)==0{n=v
r=x
goto e
}
W:n=v+1
r=x+1
goto e
U:aB=1
goto V
u:if(f-128849018880)>>32<b{goto X
}
if(f-257698037760)>>32<b{goto Y
}
if(f-382252089344)>>32<b{goto Z
}
if(f-511101108224)>>32<b{goto aa
}
aE=base.I32_wrap_i64(b-d)
if(f-635655159808)>>32<b{goto ab
}
*_i32(a,uint32(l2))=8
e=aE+178
goto a
X: *_i32(a,uint32(l2))=13
e=base.I32_wrap_i64(b-d)+30
goto a
Y: *_i32(a,uint32(l2))=12
e=base.I32_wrap_i64(b-d)+60
goto a
Z: *_i32(a,uint32(l2))=11
e=base.I32_wrap_i64(b-d)+89
goto a
aa: *_i32(a,uint32(l2))=10
e=base.I32_wrap_i64(b-d)+119
goto a
ab: *_i32(a,uint32(l2))=9
e=aE+148
goto a
v:if 0<P{goto b
}
bR= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=bR-1
aG= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=aG+30
if aG<= -30{aH= -1
goto w
}
goto b
x:bo=bn+ag*2744
bp=25920
bq=base.I64_div_u_s(bo,bp)
br=16
bs=bm&65535|(bq*281474976684736+bo)<<(uint(br)%64)
bt=base.I64_div_u_s(bs,bp)
D=bt|bq<<(uint(br)%64)
ah=bt*-25920+bs
goto y
z:bv=D
bw=ah
aM=aL
ac:bx=bw+179876755
by=25920
bz=base.I64_div_s(bx,by)
bA=bx-bz*by
aN=aM+1
ai=bv+bz
if ai<bu{bv=ai
bw=bA
aM=aN
goto ac
}
E=ai
aj=bA
aO=aN
goto A
C:if ao<9924{goto l
}
if an!=2{goto l
}
if(int32(base.Ui32(int32(187227))>>(uint(z)%32))|base.B2i32(18<uint32(z)))&1!=0{goto ad
}
l:if ao<16789{o=w
s=A
goto d
}
if int32(base.Ui32(int32(149833))>>(uint(z)%32))&base.B2i32(uint32(z)<18)&base.B2i32(an==1)==0{o=w
s=A
goto d
}
ad:o=w+1
s=A+1
goto d
G: *_i32(a,uint32(l2))=2
e=base.I32_wrap_i64(bJ)
goto a
F:if 59<G{bK= -59
goto H
}
*_i32(a,uint32(l2))=2
e=base.I32_wrap_i64(bJ)
goto a
}
func Fn2553(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,b3,b4,b5,f,b6,b7,b8,b9,ca,b,cb,c,cc,cd,d int32
var ce,p,cf,cg,aO,ch,j,q,r,s,ci,aP,W,X,t,Y int32
var k,aQ,Z,B,cj,aa,ab,ac,ad,u,aR,C,ae,af,g,aS int32
var ag,h,ck,ah,aT,cl,cm,cn,aU,ai,co,cp,aV,cq,cr,aW int32
var e,aX,aj,aY,v,D,ak,E,al,F,am,aZ,a0,a1,a2,a3 int32
var a4,a5,an,w,x,G,cs,ao,ap,ct,aq,ar,cu,cv,cw,a6 int32
var as,H,cx,a7,cy,at,au,cz,cA,cB,a8,I,cC,a9,cD,av int32
var aw,cE,cF,cG,ba,bb,J,K,L,bc,cH,y,ax,ay,cI,bd int32
var az,z,be,aA,aB,cJ,bf,i,aC,aD,N,aE,cK,cL,bg,cM int32
var bh,cN,bi,cO,bj,bk,bl,bm,bn,bo,aF,bp,bq,aG,br,bs int32
var cP,aH,bt,bu,bv,bw,cQ,aI,bx int32
var aJ,by,bz,bA,bB,bC,bD,cR,cS,cT,bE,O,bF,P,bG,Q float32
var bH,R,bI,S,bJ,bK,aK,aL,aM,l,n,o,cU,cV,cW,cX float32
var cY,cZ,c0,c1,c2,aN,bL,bM,bN,c3,c4,bO,bP,c5,c6,c7 float32
var bQ,bR,c8,c9,da,bS,bT,T,U,db,V,bU,bV,bW,bX,bY float32
var bZ,b0,b1,b2 float32
A=0
b3=m.G0
b4=m.G4
if b3-b4<65536{goto f
}
b5=m.G0
f=b5-16
m.G0=f
b6= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(f)+4)=b6
*_i32(a,uint32(f))=f+12
b7=Fn11538(m,1,9242667,f)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!= -1{goto g
}
h:m.G0=f+16
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:b9= *_i32(a,uint32(f)+12)
ca= *_i32(a,uint32(b9))
b= *_i32(a,uint32(ca-8))
cb=m.G0
c=cb-144
m.G0=c
if b==0{aI=A
goto b
}
cc= *_i32(a,uint32(b)+4)
cd= *_i32(a,uint32(b)+8)
d=Fn2712(m,cc,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if d==0{aI=A
goto b
}
p=0
cf= *_i32(a,uint32(b)+4)
cg= *_i32(a,uint32(b)+8)
Fn2740(m,d,b,p,p,p,p,cf,cg)
a=m.M
aO= *_i32(a,uint32(b)+8)
if p<aO{goto i
}
j:Fn2713(m,d)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
aI=1
b:m.G0=c+144
if aI!=0{goto k
}
bx=2
l: *_i32(a,uint32(l1)+8)=bx
goto h
i:ch= *_i32(a,uint32(b)+uint32(_consts[4]))
if ch!=0{goto m
}
j=1752
n:q=d+2064
r=d+1040
s=d+16
ci= *_i32(a,uint32(b)+4)
aP=aO
W=ci
X=A
t=A
Y= -1
o:if 0<W{goto p
}
aH=aP
bt=W
bu=X
q:bv=1
bw=t+bv
if bw<aH{aP=aH
W=bt
X=bu
t=bw
Y=Y+bv
goto o
}
goto j
m:j=1751
goto n
p:k=0
aQ=X
Z= -1
r:B=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,b,k,t)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
aa=B<<2
ab=255
aJ=float32(0)
by=aJ
ac=c+96
ad=c+48
bz=aJ
bA=aJ
u=0
aR=aQ
C=c
s:ae=u*12
af=Z
g= -12
bB=by
bC=bz
bD=bA
aS=aR
t:if u!=1{goto c
}
if g!= -8{goto c
}
ag=1056964608
*_i32(a,uint32(c)+16)=ag
*_i32(a,uint32(c)+64)=ag
*_i32(a,uint32(c)+112)=ag
cR= *_f32(a,uint32(c+ae)+4)
cS= *_f32(a,uint32(c+48+ae)+4)
cT= *_f32(a,uint32(c+96+ae)+4)
aK=cS
aL=cR
aM=cT
e=aS
d:l=base.F32_add(bB,aL)
n=base.F32_add(bC,aK)
o=base.F32_add(bD,aM)
aX=g+4
if aX!=0{af=af+1
g=aX
bB=l
bC=n
bD=o
aS=e
goto t
}
aj=12
aY=u+1
if aY!=3{by=l
ac=ac+aj
ad=ad+aj
bz=n
bA=o
u=aY
aR=e
C=C+aj
goto s
}
v=0
u:D=c+96+v
ak=base.F32_eq(o,float32(0))
if ak==0{goto v
}
w:E=c+48+v
al=base.F32_eq(n,float32(0))
if al==0{goto x
}
y:F=v+c
am=base.F32_eq(l,float32(0))
if am==0{goto z
}
A:if ak==0{goto B
}
C:if al==0{goto D
}
E:if am==0{goto F
}
G:if ak==0{goto H
}
I:if al==0{goto J
}
K:if am==0{goto L
}
M:a5=v+12
if a5!=36{v=a5
goto u
}
an=k+1
aN=float32(0)
w=Y
x=0
bL=aN
bM=aN
bN=aN
N:G=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,b,k-1,w)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ao=c+48+x
c3= *_f32(a,uint32(ao))
ap=c+96+x
c4= *_f32(a,uint32(ap))
ct= *_i32(a,uint32(d)+uint32(_consts[4]))
if ct!=0{goto O
}
ar=G<<2
cu= *_i32(a,uint32(q+ar))
cv= *_i32(a,uint32(ar+r))
cw= *_i32(a,uint32(ar+s))
bO=base.F32_convert_i32_s(cv)
a6=cu
bP=base.F32_convert_i32_s(cw)
P:as=x+c
c5= *_f32(a,uint32(as))
H=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,b,k,w)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
a7=4
c6= *_f32(a,uint32(ao+a7))
c7= *_f32(a,uint32(ap+a7))
cy= *_i32(a,uint32(d)+uint32(_consts[4]))
if cy!=0{goto Q
}
au=H<<2
cz= *_i32(a,uint32(q+au))
cA= *_i32(a,uint32(au+r))
cB= *_i32(a,uint32(au+s))
bQ=base.F32_convert_i32_s(cA)
a8=cz
bR=base.F32_convert_i32_s(cB)
R:c8= *_f32(a,uint32(as+4))
I=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,b,an,w)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
a9=8
c9= *_f32(a,uint32(ao+a9))
da= *_f32(a,uint32(ap+a9))
cD= *_i32(a,uint32(d)+uint32(_consts[4]))
if cD!=0{goto S
}
aw=I<<2
cE= *_i32(a,uint32(q+aw))
cF= *_i32(a,uint32(aw+r))
cG= *_i32(a,uint32(aw+s))
bS=base.F32_convert_i32_s(cF)
ba=cE
bT=base.F32_convert_i32_s(cG)
T:T=base.F32_add(base.F32_add(base.F32_add(bN,base.F32_mul(c3,bO)),base.F32_mul(c6,bQ)),base.F32_mul(c9,bS))
U=base.F32_add(base.F32_add(base.F32_add(bM,base.F32_mul(c4,bP)),base.F32_mul(c7,bR)),base.F32_mul(da,bT))
db= *_f32(a,uint32(as+8))
V=base.F32_add(base.F32_add(base.F32_add(bL,base.F32_mul(c5,base.F32_convert_i32_s(a6))),base.F32_mul(c8,base.F32_convert_i32_s(a8))),base.F32_mul(db,base.F32_convert_i32_s(ba)))
bb=x+12
if bb!=36{w=w+1
x=bb
bL=V
bM=U
bN=T
goto N
}
bU=float32(0)
if base.F32_lt(U,bU)!=0{goto U
}
bV=U
V:if base.F32_gt(U,float32(255))!=0{goto W
}
bW=bV
X:J=base.I32_trunc_sat_f32_s(bW)
bX=float32(0)
if base.F32_lt(T,bX)!=0{goto Y
}
bY=T
Z:if base.F32_gt(T,float32(255))!=0{goto aa
}
bZ=bY
ab:K=base.I32_trunc_sat_f32_s(bZ)
b0=float32(0)
if base.F32_lt(V,b0)!=0{goto ac
}
b1=V
ad:if base.F32_gt(V,float32(255))!=0{goto ae
}
b2=b1
af:L=base.I32_trunc_sat_f32_s(b2)
bc=0
cH= *_i32(a,uint32(b)+uint32(_consts[4]))
if cH==bc{goto ag
}
aA=K<<8+J<<16+L+e<<24
ah:if aA== -1{goto ai
}
br=aA
aj:Fn2721(m,b,k,t,br)
a=m.M
bs= *_i32(a,uint32(b)+4)
if an<bs{k=an
aQ=e
Z=Z+1
goto r
}
cP= *_i32(a,uint32(b)+8)
aH=cP
bt=bs
bu=e
goto q
c:h=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,b,af,u+(t-1))
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
ah= *_i32(a,uint32(d)+uint32(_consts[4]))
if ah!=0{goto ak
}
aT=h<<2
cl= *_i32(a,uint32(s+aT))
cm= *_i32(a,uint32(aT+(d+6200)))
cn= *_i32(a,uint32(aa+s))
aU=cl
ai=cm
bE=base.F32_convert_i32_s(cn)
al:O=base.F32_sub(bE,base.F32_convert_i32_s(aU))
if base.F32_eq(O,float32(0))!=0{goto am
}
if base.F32_lt(O,float32(0))!=0{goto an
}
bF=O
ao:P=base.F32_div(float32(1),bF)
ap: *_f32(a,uint32(g+ac+12))=P
if ah!=0{goto aq
}
co= *_i32(a,uint32(r+h<<2))
cp= *_i32(a,uint32(aa+r))
aV=co
bG=base.F32_convert_i32_s(cp)
ar:Q=base.F32_sub(bG,base.F32_convert_i32_s(aV))
if base.F32_eq(Q,float32(0))!=0{goto as
}
if base.F32_lt(Q,float32(0))!=0{goto at
}
bH=Q
au:R=base.F32_div(float32(1),bH)
av: *_f32(a,uint32(g+ad+12))=R
if ah!=0{goto aw
}
cq= *_i32(a,uint32(q+h<<2))
cr= *_i32(a,uint32(q+aa))
aW=cq
bI=base.F32_convert_i32_s(cr)
ax:S=base.F32_sub(bI,base.F32_convert_i32_s(aW))
if base.F32_ne(S,float32(0))!=0{goto ay
}
*_i32(a,uint32(g+C+12))=1065353216
aK=R
aL=float32(1)
aM=P
e=ai
goto d
ak:aU=int32(uint32(h)>>16)&255
ai=int32(uint32(h)>>24)&127
bE=base.F32_convert_i32_u(int32(uint32(B)>>16)&ab)
goto al
am:P=float32(1)
goto ap
an:bF=base.F32_neg(O)
goto ao
aq:aV=int32(uint32(h)>>8)&255
bG=base.F32_convert_i32_u(int32(uint32(B)>>8)&ab)
goto ar
as:R=float32(1)
goto av
at:bH=base.F32_neg(Q)
goto au
aw:aW=h&255
bI=base.F32_convert_i32_u(B&ab)
goto ax
ay:if base.F32_lt(S,float32(0))!=0{goto az
}
bJ=S
aA:bK=base.F32_div(float32(1),bJ)
*_f32(a,uint32(g+C+12))=bK
aK=R
aL=bK
aM=P
e=ai
goto d
az:bJ=base.F32_neg(S)
goto aA
v:cU= *_f32(a,uint32(D))
*_f32(a,uint32(D))=base.F32_div(cU,o)
goto w
x:cV= *_f32(a,uint32(E))
*_f32(a,uint32(E))=base.F32_div(cV,n)
goto y
z:cW= *_f32(a,uint32(F))
*_f32(a,uint32(F))=base.F32_div(cW,l)
goto A
B:aZ=D+4
cX= *_f32(a,uint32(aZ))
*_f32(a,uint32(aZ))=base.F32_div(cX,o)
goto C
D:a0=E+4
cY= *_f32(a,uint32(a0))
*_f32(a,uint32(a0))=base.F32_div(cY,n)
goto E
F:a1=F+4
cZ= *_f32(a,uint32(a1))
*_f32(a,uint32(a1))=base.F32_div(cZ,l)
goto G
H:a2=D+8
c0= *_f32(a,uint32(a2))
*_f32(a,uint32(a2))=base.F32_div(c0,o)
goto I
J:a3=E+8
c1= *_f32(a,uint32(a3))
*_f32(a,uint32(a3))=base.F32_div(c1,n)
goto K
L:a4=F+8
c2= *_f32(a,uint32(a4))
*_f32(a,uint32(a4))=base.F32_div(c2,l)
goto M
O:aq=255
bO=base.F32_convert_i32_u(int32(uint32(G)>>8)&aq)
a6=G&aq
bP=base.F32_convert_i32_u(int32(uint32(G)>>16)&aq)
goto P
Q:at=255
bQ=base.F32_convert_i32_u(int32(uint32(H)>>8)&at)
a8=H&at
bR=base.F32_convert_i32_u(int32(uint32(H)>>16)&at)
goto R
S:av=255
bS=base.F32_convert_i32_u(int32(uint32(I)>>8)&av)
ba=I&av
bT=base.F32_convert_i32_u(int32(uint32(I)>>16)&av)
goto T
U:bV=bU
goto V
W:bW=float32(255)
goto X
Y:bY=bX
goto Z
aa:bZ=float32(255)
goto ab
ac:b1=b0
goto ad
ae:b2=float32(255)
goto af
ag:y= *_i32(a,uint32(b)+12)
if 0<y{goto aB
}
aC: *_i32(a,uint32(b)+12)=y+1
az=y
aD:z=b+az<<2
*_i32(a,uint32(z+1040))=K
*_i32(a,uint32(z+16))=J
*_i32(a,uint32(z+2064))=L
*_i32(a,uint32(z)+uint32(_consts[5]))=e
*_i32(a,uint32(z+3088))=0
be=az
aE:aA=be
goto ah
aB:ax=b+3088
ay=bc
aF:cI= *_i32(a,uint32(ax))
if cI!=0{goto aG
}
bd=ay+1
if y!=bd{ax=ax+4
ay=bd
goto aF
}
if y==256{be= -1
goto aE
}
goto aC
aG:az=ay
goto aD
ai:aB=0
cJ= *_i32(a,uint32(b)+uint32(_consts[4]))
if cJ==aB{goto aH
}
aG=K<<8+J<<16+L+e<<24
e:br=aG
goto aj
aI:i=b+6200
aC=1
aD= -1
N=aB
aE=aB
aJ:cK= *_i32(a,uint32(i-3112))
if cK==0{goto aK
}
bo=aC
aF=aD
bp=N
aL:bq=aE+1
if bf!=bq{i=i+4
aC=bo
aD=aF
N=bp
aE=bq
goto aJ
}
aG=aF
goto e
aH:bf= *_i32(a,uint32(b)+12)
if 0<bf{goto aI
}
aG= -1
goto e
aK:cL= *_i32(a,uint32(i-5160))
bg=cL-K
cM= *_i32(a,uint32(i-6184))
bh=cM-J
cN= *_i32(a,uint32(i-4136))
bi=cN-L
cO= *_i32(a,uint32(i))
bj=cO-e
bk=bg*bg+bh*bh+bi*bi+bj*bj
bl=aC|base.B2i32(bk<N)
if bl!=0{goto aM
}
bm=N
aN:if bl!=0{goto aO
}
bn=aD
aP:bo=0
aF=bn
bp=bm
goto aL
aM:bm=bk
goto aN
aO:bn=aE
goto aP
k:bx=3
goto l
}
func Fn3222(m*base.Module,l0 int32,l1 int32){a:=m.M
var aJ,aK,h,b,aL,R,aM,S,T,aN,U,k,l,E,V,W int32
var X,p,i,aO,Y,aP,F,G,Z,aa,ab,q,ac,r,ad,aQ int32
var aR,ae,af,aS,aT,aU,aV,ag,ah,ai,aj,aW,ak,aX,s,aY int32
var c,d,aZ,a0,t,a1,al,a2,H,I,am,an,ao,u,ap,v int32
var aq,a3,J,a4,a5,a6,n,K,ar,as,at,w,j,a7,au,a8 int32
var L,N,av,aw,ax,x,ay,y,az,a9,ba,aA,aB,bb,bc,bd int32
var be,bf,z,A,e,f,g,B,C,bg,O,bh,aC,bi,bj,bk int32
var D,bl,bm,bn,aD,bo,bp,aE,bq,br,bs,aF,bt,bu,P,bv int32
var bw,bx,aG,by,bz,Q,bA,bB,bC,bD,bE,aH,aI,bF,bG,bH int32
var o,bI,bJ int32
var bK,bL,bM,bN int64
_=bI
aJ=m.G0
aK=m.G4
if aJ-aK<65536{goto l
}
h=m.G0
b=h+ -64
m.G0=b
*_i64(a,uint32(b)+56)=0
Fn3096(m,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
R= *_i32(a,uint32(l0)+28)
aM=int32(*_u8(a,uint32(l0)+24))
if aM==8{goto m
}
if R!=2{goto n
}
c=l0+48
d= *(*int32)(unsafe.Add(a,_consts[6]))
aZ=int32(*_u8(a,uint32(l0)+56))
if aZ==8{goto o
}
J=d
p:if J==0{goto q
}
a5= *_i32(a,uint32(J)+4)
Fn11503(m,3,1,a5+20,0,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
c:m.G0=b- -64
return
l:base.Wasm_trap_unreachable()
for{}
a:return
b:B= *_i32(a,uint32(f))
C=B-32
Fn3096(m,C)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
O=B-24
bh= *_i32(a,uint32(O))
if bh==0{goto r
}
bj= *_i32(a,uint32(B-8))
Fn34412(m,b,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
D=2
bM= *_i64(a,uint32(b)+56)
bl=Fn3230(m,e,bM,g,b,C,h+-12,h+-24,h+-25)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl== -1{o=D
goto d
}
bn=int32(*_u8(a,uint32(b)+39))
if bn==1{goto s
}
aG= *_i32(a,uint32(b)+52)
by= *_i32(a,uint32(aG))
bz= *_i32(a,uint32(by)+12)
Q=m.T0[bz].(func(*base.Module,int32)int32)(m,aG)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(b)+52)=Q
if Q!=0{aH=Q
goto j
}
Fn3102(m,C,7,8684495)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
o=D
d: *_i32(a,uint32(l1)+8)=o
bI=Fn34397(m,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto c
e:e=z
f=A
g=0
goto b
m:S=1
if R!=S{goto t
}
k=l0+16
l=l0+48
E=0
V=int32(*_u8(a,uint32(l0)+56))
if V==8{goto u
}
ae=V
v:af=ae&255
if af!=4{goto w
}
bK= *_i64(a,uint32(l))
*_i64(a,uint32(b)+56)=bK
z=E
A=k
goto e
k:Fn11503(m,ai,ag,aj,0,ah)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto c
t:T=1
Fn11502(m,T,T)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
U=0
ag=U
ah=0
ai=S
aj=U
goto k
x:aS=Fn11526(m,l,h+-8,1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{z=E
A=k
goto e
}
aU= *(*int32)(unsafe.Add(a,_consts[7]))
aV= *_i32(a,uint32(aU)+4)
ag=1
ah=l
ai=8
aj=aV+20
goto k
u:W=0
X= *_i32(a,uint32(l))
p= *_i32(a,uint32(X)+16)
i= *(*int32)(unsafe.Add(a,_consts[7]))
if p==i{goto y
}
aO=int32(*_u8(a,uint32(i)+16))
if aO&1!=0{goto z
}
ab=p
A:q= *_i32(a,uint32(ab)+8)
ac=base.B2i32(q==i)
if q==i{r=ac
goto f
}
if q!=0{ab=q
goto A
}
r=ac
f:ad=r
B:if ad!=0{goto C
}
aR=int32(*_u8(a,uint32(l0)+56))
ae=aR
goto v
y:e=X
f=k
g=W
goto b
z:Y= *_i32(a,uint32(p)+312)
if Y==0{goto D
}
aP= *_i32(a,uint32(p)+328)
F=aP
G=Y-1
E:Z= *_i32(a,uint32(F))
aa=base.B2i32(Z==i)
if Z==i{r=aa
goto f
}
if G!=0{F=F+4
G=G-1
goto E
}
r=aa
goto f
D:ad=0
goto B
C:aQ= *_i32(a,uint32(l))
e=aQ
f=k
g=W
goto b
w:if af!=1{goto x
}
e=E
f=k
g=1
goto b
n:ak=2
Fn11502(m,ak,ak)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
s=0
Fn11503(m,1,s,s,s,s)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto c
g:n=l0- -64
K=0
ar=int32(*_u8(a,uint32(l0)+72))
if ar==8{goto F
}
aA=ar
G:aB=aA&255
if aB!=4{goto H
}
bL= *_i64(a,uint32(n))
*_i64(a,uint32(b)+56)=bL
z=K
A=c
goto e
o:if d==0{goto g
}
a0= *_i32(a,uint32(c))
t= *_i32(a,uint32(a0)+16)
if t==d{goto g
}
a1=int32(*_u8(a,uint32(d)+16))
if a1&1!=0{goto I
}
ao=t
J:u= *_i32(a,uint32(ao)+8)
ap=base.B2i32(u==d)
if u==d{v=ap
goto h
}
if u!=0{ao=u
goto J
}
v=ap
h:aq=v
K:if aq!=0{goto g
}
a3= *(*int32)(unsafe.Add(a,_consts[6]))
J=a3
goto p
I:al= *_i32(a,uint32(t)+312)
if al==0{goto L
}
a2= *_i32(a,uint32(t)+328)
H=a2
I=al-1
M:am= *_i32(a,uint32(H))
an=base.B2i32(am==d)
if am==d{v=an
goto h
}
if I!=0{H=H+4
I=I-1
goto M
}
v=an
goto h
L:aq=0
goto K
q:Fn11503(m,9,1,0,18,c)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto c
N:bb=Fn11526(m,n,h+-8,2)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{z=K
A=c
goto e
}
bd= *(*int32)(unsafe.Add(a,_consts[7]))
be= *_i32(a,uint32(bd)+4)
Fn11503(m,8,2,be+20,0,n)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto c
F:as=0
at= *_i32(a,uint32(n))
w= *_i32(a,uint32(at)+16)
j= *(*int32)(unsafe.Add(a,_consts[7]))
if w==j{goto O
}
a7=int32(*_u8(a,uint32(j)+16))
if a7&1!=0{goto P
}
ax=w
Q:x= *_i32(a,uint32(ax)+8)
ay=base.B2i32(x==j)
if x==j{y=ay
goto i
}
if x!=0{ax=x
goto Q
}
y=ay
i:az=y
R:if az!=0{goto S
}
ba=int32(*_u8(a,uint32(l0)+72))
aA=ba
goto G
O:e=at
f=c
g=as
goto b
P:au= *_i32(a,uint32(w)+312)
if au==0{goto T
}
a8= *_i32(a,uint32(w)+328)
L=a8
N=au-1
U:av= *_i32(a,uint32(L))
aw=base.B2i32(av==j)
if av==j{y=aw
goto i
}
if N!=0{L=L+4
N=N-1
goto U
}
y=aw
goto i
T:az=0
goto R
S:a9= *_i32(a,uint32(n))
e=a9
f=c
g=as
goto b
H:if aB!=1{goto N
}
e=K
f=c
g=1
goto b
r:aC=0
Fn13876(m,aC,8656298,aC)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto c
j:aI= *_i32(a,uint32(O))
bF= *_i32(a,uint32(aI))
bG= *_i32(a,uint32(bF)+68)
m.T0[bG].(func(*base.Module,int32,int32))(m,aI,aH)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bN= *_i64(a,uint32(b)+40)
*_u32(a,uint32(B-12))=uint32(bN)
o=3
goto d
V:bC= *_i32(a,uint32(b)+52)
Fn31676(m,bC,aF)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(b)+52)
aH=bE
goto j
s:aD= *_i32(a,uint32(O))
bo= *_i32(a,uint32(aD))
bp= *_i32(a,uint32(bo)+88)
aE=m.T0[bp].(func(*base.Module,int32)int32)(m,aD)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(aE))
bs= *_i32(a,uint32(br)+48)
aF=m.T0[bs].(func(*base.Module,int32)int32)(m,aE)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if aF!=0{goto V
}
Fn3102(m,C,7,8684495)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
P= *_i32(a,uint32(b)+52)
if P==0{o=D
goto d
}
bv= *_i32(a,uint32(P))
bw= *_i32(a,uint32(bv)+4)
m.T0[bw].(func(*base.Module,int32))(m,P)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
o=D
goto d
}
func Fn3694(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var D,aT,b,aU,aV,aW,aX,aY,aZ,n,a0,T,a1,a2,E,a3 int32
var U,e,a4,V,F,W,G,a5,X,p,Y,g,a6,a7,o,Z int32
var a8,aa,a9,ab,ac,ba,q,bb,ad,bc,r,bd,h,ae,af,be int32
var i,ag,H,bf,bg,bh,bi,bj,bk,s,bl,bm,bn,bo,bp,bq int32
var br,j,bs,ah,bt,bu,bv,bw,k,I,bx,by,ai,bz,t,aj int32
var bA,bB,ak,al,am,bC,bD,bE,an,bF,bG,J,ao,bH,bI,u int32
var v,ap,bJ,K,bK,bL,bM,L,N,bN,bO,bP,bQ,bR,bS,aq int32
var ar,bT,bU,as,at,O,au,bV,av,bW,d,f,w,aw,bX,bY int32
var bZ,b0,b1,ax,b2,b3,l,ay,b4,b5,b6,b7,az,b8,b9,ca int32
var x,aA,cb,cc,cd,ce,cf,cg,ch,ci,cj,y,ck,cl,aB,cm int32
var aC,cn,co,aD,cp,aE,cq,z,cr,cs,ct,cu,aF,cv,aG,cw int32
var aH,cx,cy,cz,cA,cB,cC,cD,cE,cF,c,aI,A,P,B,aJ int32
var Q,R,aK,aL,C,cG,aM,cH,cI,aN,cJ,aO,cK,cL,aP,cM int32
var aQ,aR,S,cN,aS,cO int32
_,_=cf,cB
D=0
aT=m.G0
b=aT-128
m.G0=b
*_i32(a,uint32(b)+112)=D
aU= *_i32(a,uint32(l0)+28)
aV= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(b)+68)=aV
*_i32(a,uint32(b+80))=b+116
*_i32(a,uint32(b+84))=b+112
*_i32(a,uint32(b)+64)=b+124
*_i32(a,uint32(b)+72)=b+120
*_i32(a,uint32(b)+76)=b+104
aW=Fn11538(m,aU,9600795,b- -64)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW!=0{goto c
}
aY= *_i32(a,uint32(b)+124)
aZ= *_i32(a,uint32(aY))
n=aZ-24
a0= *_i32(a,uint32(n))
if a0==0{goto l
}
a2= *_i32(a,uint32(b)+116)
E= *_i32(a,uint32(a2)+24)
if E==0{goto m
}
U=E+1
e=Fn11465(m,U,4,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
V=U<<2
if V!=0{goto n
}
o:F= *_i32(a,uint32(b)+116)
W= *_i32(a,uint32(F)+20)
if W!=0{goto p
}
q:O=0
*_i32(a,uint32(e+E<<2))=O
au= *_i32(a,uint32(b)+112)
if au==O{d=O
goto e
}
bV= *_i32(a,uint32(n))
av=Fn3674(m,bV,au,4)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if av!=0{d=av
goto e
}
*_i32(a,uint32(l1)+8)=2
c=0
b:aI= *_i32(a,uint32(e))
if aI!=0{goto r
}
s:Fn11415(m,e)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if c==0{goto c
}
aQ= *_i32(a,uint32(c))
if aQ!=0{goto t
}
f:Fn11415(m,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
c:m.G0=b+128
return
a:return
l:T=0
Fn13876(m,T,9048938,T)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto c
m:Fn11516(m,3)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto c
n:base.MemoryFill(m,e,int32(0),V)
goto o
u: *_i32(a,uint32(l1)+8)=2
c=0
goto b
v: *_i32(a,uint32(b)+48)=q
Fn11511(m,3,8528525,b+48)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c=0
goto b
p:if l2!=255{goto w
}
G=0
x:a5= *_i32(a,uint32(F)+16)
X=D
p=D
Y=W
g=a5
y:a6=int32(*_u8(a,uint32(F)+8))
if a6&4!=0{goto z
}
a7= *_i32(a,uint32(g)+24)
o=a7
Z=g+32
A:a8=int32(*_u8(a,uint32(g)+8))
if a8!=0{goto B
}
as=p
C:at=Y-1
if at!=0{X=o
p=as
Y=at
g=Z
goto y
}
goto q
w:G=l2
goto x
z:o=X
Z=g+16
goto A
B:if o==0{goto D
}
ab= *_i32(a,uint32(o)+16)
if ab==0{goto E
}
q=o+20
bb=Fn37997(m,q)
a=m.M
if bb!=ab{goto F
}
r=Fn11435(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(r)+8)=0
*_i32(a,uint32(r)+4)=q
*_i32(a,uint32(r))=G|128
h=e+p<<2
*_i32(a,uint32(h))=r
ae=int32(*_u8(a,uint32(g)+8))
if ae==10{goto G
}
i=g
ag=ae
H:if ag&255!=7{goto I
}
j= *_i32(a,uint32(i))
bs= *_i32(a,uint32(j))
if uint32(bs)<2{goto J
}
ah=Fn13279(m,j)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=ah
bu=int32(*_u8(a,uint32(j)+4))
if bu&64!=0{k=ah
goto g
}
bv= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bv-1
bw= *_i32(a,uint32(i))
k=bw
g:I= *_i32(a,uint32(k)+24)
if I==0{goto K
}
by=int32(*_u8(a,uint32(k)+8))
if by&4!=0{goto h
}
ai= *_i32(a,uint32(k)+20)
if ai==0{goto h
}
bz= *_i32(a,uint32(k)+16)
t=bz+24
aj=ai<<5
L:bA=int32(*_u8(a,uint32(t-16)))
if bA!=0{goto M
}
N:ak=32
al=aj-ak
if al!=0{t=t+ak
aj=al
goto L
}
h:am=I+1
bC=Fn11465(m,am,4,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(h))
*_i32(a,uint32(bE)+8)=bC
an=am<<2
if an!=0{goto O
}
P:J= *_i32(a,uint32(i))
ao= *_i32(a,uint32(J)+20)
if ao!=0{goto Q
}
R:bT= *_i32(a,uint32(h))
bU= *_i32(a,uint32(bT)+8)
*_i32(a,uint32(bU+I<<2))=0
i:as=p+1
goto C
D:aa=0
Fn11511(m,3,8580701,aa)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c=aa
goto b
E:ac=0
Fn11511(m,3,8395009,ac)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c=ac
goto b
F:ad=0
Fn11511(m,3,8582036,ad)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c=ad
goto b
G:af= *_i32(a,uint32(g))
be=int32(*_u8(a,uint32(af)+16))
i=af+8
ag=be
goto H
I:H=Fn3695(m,i)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if H==0{goto S
}
bg=Fn11465(m,2,4,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(h))
*_i32(a,uint32(bi)+8)=bg
bj=Fn11434(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
s= *_i32(a,uint32(h))
bl= *_i32(a,uint32(s)+8)
*_i32(a,uint32(bl))=bj
bm= *_i32(a,uint32(s)+8)
bn= *_i32(a,uint32(bm))
*_i32(a,uint32(bn)+4)=H+20
bo= *_i32(a,uint32(s)+8)
bp= *_i32(a,uint32(bo))
bq= *_i32(a,uint32(H)+16)
*_i32(a,uint32(bp))=bq
br= *_i32(a,uint32(s)+8)
*_i32(a,uint32(br)+4)=0
goto i
S: *_i32(a,uint32(l1)+8)=2
c=0
goto b
J:k=j
goto g
K:if G!=0{goto i
}
*_i32(a,uint32(b)+32)=q
Fn11511(m,3,8580368,b+32)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c=0
goto b
M:bB= *_i32(a,uint32(t))
if bB!=0{goto v
}
goto N
O:bF= *_i32(a,uint32(h))
bG= *_i32(a,uint32(bF)+8)
base.MemoryFill(m,bG,int32(0),an)
goto P
Q:bH= *_i32(a,uint32(J)+8)
bI= *_i32(a,uint32(J)+16)
u=bI
v=0
ap=ao
T:bJ=int32(*_u8(a,uint32(u+8)))
if bJ!=0{goto U
}
aq=v
V:ar=ap-1
if ar!=0{u=u+(32-bH<<2&16)
v=aq
ap=ar
goto T
}
goto R
U:K=Fn3695(m,u)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if K==0{goto u
}
bL=Fn11434(m)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
L=v<<2
N= *_i32(a,uint32(h))
bN= *_i32(a,uint32(N)+8)
*_i32(a,uint32(L+bN))=bL
bO= *_i32(a,uint32(N)+8)
bP= *_i32(a,uint32(bO+L))
*_i32(a,uint32(bP)+4)=K+20
bQ= *_i32(a,uint32(N)+8)
bR= *_i32(a,uint32(bQ+L))
bS= *_i32(a,uint32(K)+16)
*_i32(a,uint32(bR))=bS
aq=v+1
goto V
e:f= *_i32(a,uint32(n))
w= *_i32(a,uint32(b)+120)
if l2==255{goto W
}
if l3!=0{goto X
}
aG=Fn35927(m,f,w,e,d)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if aG==0{goto Y
}
aH=aG
Z:cx=Fn35913(m,aH)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(b)+16)=cx
Fn10898(m,0,2,8620882,b+16)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c=d
goto b
W:if l3!=0{goto aa
}
b3=m.G0
l=b3-16
m.G0=l
ay=Fn35928(m,f,w,e,d,l+12)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if ay!=0{x=ay
goto j
}
b5= *_i32(a,uint32(l)+12)
b6=Fn35910(m,f,b5,0,l+8)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6!= -1{goto ab
}
ac:b8= *_i32(a,uint32(f)+4)
x=b8
j:m.G0=l+16
if x==0{goto ad
}
aA=x
ae:cb=Fn35913(m,aA)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(b))=cb
Fn10898(m,0,2,8630812,b)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c=d
goto b
ad: *_i32(a,uint32(l1)+8)=3
c=d
goto b
af:ce= *(*int32)(unsafe.Add(a,_consts[9]))
cf=Fn11547(m,l1,ce)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(l1))
ci= *_i32(a,uint32(b)+108)
*_i32(a,uint32(ch-8))=ci
c=d
goto b
aa:aw=Fn35928(m,f,w,e,d,b+100)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if aw!=0{aA=aw
goto ae
}
bY= *_i32(a,uint32(n))
bZ= *_i32(a,uint32(b)+100)
b0=Fn35910(m,bY,bZ,0,b+108)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0!= -1{goto af
}
ax=0
Fn10898(m,ax,2,9060623,ax)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c=d
goto b
ag:b9=Fn35914(m,f,az,1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
x=b9
goto j
ab:az= *_i32(a,uint32(l)+8)
if az!=0{goto ag
}
goto ac
Y: *_i32(a,uint32(l1)+8)=3
c=d
goto b
ah:cA= *(*int32)(unsafe.Add(a,_consts[9]))
cB=Fn11547(m,l1,cA)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD= *_i32(a,uint32(l1))
cE= *_i32(a,uint32(b)+108)
*_i32(a,uint32(cD-8))=cE
c=d
goto b
X:cj=m.G0
y=cj-16
m.G0=y
ck=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if ck&1!=0{goto ai
}
aj:aB=Fn35922(m,f)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if aB!=0{z=aB
goto k
}
aC=Fn35926(m,f,w,e,d,y+12)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if aC!=0{goto ak
}
al:cq= *_i32(a,uint32(f)+4)
z=cq
k:m.G0=y+16
if z!=0{aH=z
goto Z
}
cr= *_i32(a,uint32(n))
cs= *_i32(a,uint32(b)+100)
ct=Fn35910(m,cr,cs,0,b+108)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if ct!= -1{goto ah
}
aF=0
Fn10898(m,aF,2,9060505,aF)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c=d
goto b
ai:Fn36001(m,1,9724791,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto aj
ak:co= *_i32(a,uint32(y)+12)
aD=Fn35965(m,f,aC,co)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
*_i32(a,uint32(b+100))=aD
aE=0
if aE<=aD{z=aE
goto k
}
goto al
r:A=aI
P=e
am:B= *_i32(a,uint32(A)+8)
if B!=0{goto an
}
ao:Fn11415(m,A)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aP= *_i32(a,uint32(P)+4)
if aP!=0{A=aP
P=P+4
goto am
}
goto s
an:aJ= *_i32(a,uint32(B))
if aJ!=0{goto ap
}
aO=B
aq:Fn11415(m,aO)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto ao
ap:Q=aJ
R=B+4
ar:aK= *_i32(a,uint32(Q)+4)
aL= *_i32(a,uint32(aK-16))
if aL&64!=0{goto d
}
C=aK-20
cG= *_i32(a,uint32(C))
aM=cG-1
*_i32(a,uint32(C))=aM
if aM!=0{goto d
}
if aL&128!=0{goto as
}
Fn11415(m,C)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
d:Fn11415(m,Q)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
aN= *_i32(a,uint32(R))
if aN!=0{Q=aN
R=R+4
goto ar
}
cJ= *_i32(a,uint32(A)+8)
aO=cJ
goto aq
as:Fn38023(m,C)
a=m.M
goto d
t:aR=aQ
S=c+4
at:Fn35919(m,aR)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aS= *_i32(a,uint32(S))
if aS!=0{aR=aS
S=S+4
goto at
}
goto f
goto f
}
func Fn3955(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,av,be,aw,ax,bf,ay,az,bg,aA,bh,bi,bj,X,bk,i int32
var q,v,r,s,Y,bl,bm,Z,bn,bo,aB,bp,aC,bq,br,bs int32
var aD,aE,w,x,y,z,A,B,C,D,E,t,f,c,aa,e int32
var F,d,G,j,ab,n,ac,O,ad,o,H,g,I,J,ae,bt int32
var aF,aG,aH,aI,af,P,ag,aJ,aK,bu,ah,aL,aM,bv,bw,aN int32
var aO,bx,aP,aQ,by,aR,bz,bA,bB,aS,u,ai,h,aT,aj,bC int32
var aU,aV,aW,bD,aX,bE,bF,bG,aY,bH,aZ,bI,bJ,bK,a0,bL int32
var bM,bN,ak,a1,bO,a2,bP,bQ,bR,Q,al,a3,am,bS,an,ao int32
var ap,aq,bT,bU,bV,ar,a4,p,K,R,L,S,T,bW,U,a5 int32
var V,W,a6,a7,as,at,bX,au,a8,a9,ba,bY,bZ,b0,bb,b1 int32
var k,l,N,bc,bd int32
b=0
*_i32(a,uint32(l0)+36)=b
av=1
be=int32(*_u8(a,uint32(l0)+33))
if be==av{goto l
}
m:X=int32(*_u8(a,uint32(l0)+40))
if X!=0{goto n
}
w=b
x=b
y=b
z=b
A=b
B=b
C=b
D=b
E=2
d:f=E
aa=w
F=x
G=y
ab=z
ac=A
ad=X
H=B
I=C
ae=D
t=f
c=aa
e=F
d=G
j=ab
n=ac
O=ad
o=H
g=I
J=ae
b:switch t{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
default:}
u=J+1
*_i32(a,uint32(l1))=u
ai=int32(*_u8(a,uint32(J)))
h=base.I32_extend8_s(ai)
if uint32((ai-58)&255)<=245{goto s
}
if l2!=u{goto t
}
bc=h
u: *_u8(a,uint32(l0)+41)=uint8(bc)
*_u8(a,uint32(l0)+40)=uint8(O)
v:bd=14
*_i32(a,uint32(l0)+36)=bd
return bd
c:return N
l:aw=0
*_u8(a,uint32(l0)+33)=uint8(aw)
ax= *_i32(a,uint32(l0)+16)
if ax==aw{N=av
goto c
}
bf= *_i32(a,uint32(l0)+8)
ay= *_i32(a,uint32(l0)+20)
az= *_i32(a,uint32(l0)+12)
if uint32(bf)<uint32(ay+az){goto w
}
aA=ay<<2
if aA!=0{goto x
}
y:bi= *_i32(a,uint32(l0)+12)
bj= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bi+bj
goto m
w:bg=1
*_u8(a,uint32(l0)+33)=uint8(bg)
return 15
x:bh= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bh+az<<2,ax,aA)
goto y
z:w=i
x=s
y=r
z=b
A=q
B=b
C=b
D=br
E=4
goto d
h:w=i
x=aD
y=r
z=aE
A=q
B=b
C=b
D=b
E=3
goto d
n:bk= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(bk){goto v
}
i= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(l0)+8)
if uint32(q)<=uint32(i){N=15
goto c
}
v=l0+40
r=int32(*_u8(a,uint32(l0)+41))
s=int32(*_u8(a,uint32(l0)+42))
if s!=0{goto A
}
if r!=0{goto B
}
aC=0
*_u8(a,uint32(l0)+40)=uint8(aC)
bq=int32(*_u8(a,uint32(l0)+32))
if bq==aC{goto C
}
bs=0
*_u8(a,uint32(l0)+32)=uint8(bs)
aD=X
aE=i
goto h
A:Y=0
*_u8(a,uint32(v)+2)=uint8(Y)
*_u16(a,uint32(v))=uint16(Y)
bl=int32(*_u8(a,uint32(l0)+32))
if bl==Y{goto D
}
Z=i+1
*_i32(a,uint32(l0)+12)=Z
bn= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bn+i<<2))=r
if Z==q{goto E
}
bo=0
*_u8(a,uint32(l0)+32)=uint8(bo)
aD=s
aE=Z
goto h
D:bm= *_i32(a,uint32(l1))
w=i
x=s
y=r
z=b
A=q
B=bm
C=b
D=b
E=0
goto d
E: *_u8(a,uint32(v))=uint8(s)
return 15
B:aB=0
*_u8(a,uint32(v)+2)=uint8(aB)
*_u16(a,uint32(v))=uint16(aB)
bp= *_i32(a,uint32(l1))
w=i
x=s
y=r
z=b
A=q
B=b
C=bp
D=b
E=1
goto d
C:br= *_i32(a,uint32(l1))
goto z
a:f=2
G=k
I=l
t=f
d=G
g=I
goto b
i: *_i32(a,uint32(l0)+12)=c+1
b1= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b1+c<<2))=bb
k=d
l=g
goto a
j:a8= *_i32(a,uint32(l0)+16)
if a8==0{goto F
}
a9= *_i32(a,uint32(l0)+20)
if uint32(n)<uint32(a9+c){goto G
}
ba=a9<<2
if ba!=0{goto H
}
I:bZ= *_i32(a,uint32(l0)+12)
b0= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bZ+b0
k=d
l=g
goto a
e:bX= *_i32(a,uint32(as<<3)+uint32(_consts[11]))
au=bX+(p-at)
*_i32(a,uint32(l0)+24)=au
if au!=2097151{bb=au
goto i
}
goto j
f:as=L
at=S
goto e
t:f=1
G=h
I=u
t=f
d=G
g=I
goto b
J:f=0
F=ag
H=P
t=f
e=F
o=H
goto b
K:a7=14
*_i32(a,uint32(l0)+36)=a7
*_u8(a,uint32(l0)+40)=uint8(e)
N=a7
goto c
L: *_i32(a,uint32(l1))=o+1
bV=int32(*_u8(a,uint32(o)))
ar=255
a4=bV+(O&ar*12600+d&ar*1260+e&ar*10)
p=a4-1687218
if base.B2i32(uint32(p)<=1237575)&base.B2i32(149580<uint32(a4-1726637))==0{goto M
}
if p!=7457{goto N
}
a6=59335
*_i32(a,uint32(l0)+24)=a6
bb=a6
goto i
O:bT=0
*_u16(a,uint32(l0)+41)=uint16(bT)
*_u8(a,uint32(l0)+40)=uint8(e)
bU=1
*_u8(a,uint32(l0)+32)=uint8(bU)
return 15
g:f=3
F=an
ab=ao
ac=ap
H=aq
t=f
e=F
j=ab
n=ac
o=H
goto b
P:a2=aH<<2
if a2!=0{goto Q
}
R:bQ= *_i32(a,uint32(l0)+12)
bR= *_i32(a,uint32(l0)+20)
Q=bQ+bR
*_i32(a,uint32(l0)+12)=Q
al= *_i32(a,uint32(l0)+8)
if uint32(al)<=uint32(Q){goto S
}
am=Q+1
*_i32(a,uint32(l0)+12)=am
bS= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bS+Q<<2))=d&255
if uint32(al)<=uint32(am){goto O
}
an=e
ao=am
ap=al
aq=o
goto g
T:if l2!=P{goto J
}
*_u8(a,uint32(l0)+42)=uint8(ag)
bc=d
goto u
U:a0=aK<<2
if a0!=0{goto V
}
W:bM= *_i32(a,uint32(l0)+12)
bN= *_i32(a,uint32(l0)+20)
ak=bM+bN
*_i32(a,uint32(l0)+12)=ak
a1= *_i32(a,uint32(l0)+8)
if uint32(ak)<uint32(a1){goto X
}
*_u8(a,uint32(l0)+40)=uint8(d)
bO=1
*_u8(a,uint32(l0)+32)=uint8(bO)
return 15
r:if 0<=base.I32_extend8_s(e){goto Y
}
aN=255
aO=e&aN
if aO!=aN{goto Z
}
aP= *_i32(a,uint32(l0)+16)
if aP==0{goto aa
}
aQ= *_i32(a,uint32(l0)+20)
if uint32(n)<uint32(aQ+j){goto ab
}
aR=aQ<<2
if aR!=0{goto ac
}
ad:bA= *_i32(a,uint32(l0)+12)
bB= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bA+bB
k=d
l=g
goto a
q:ah= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(ah){goto ae
}
aL= *_i32(a,uint32(l0)+12)
aM= *_i32(a,uint32(l0)+8)
if uint32(aM)<=uint32(aL){goto af
}
*_i32(a,uint32(l1))=ah+1
bv=int32(*_u8(a,uint32(ah)))
an=bv
ao=aL
ap=aM
aq=o
goto g
p:af=1
P=g+af
*_i32(a,uint32(l1))=P
ag=int32(*_u8(a,uint32(g)))
if 129<uint32((ag+af)&255){goto T
}
*_i32(a,uint32(l1))=g
aJ= *_i32(a,uint32(l0)+16)
if aJ==0{N=af
goto c
}
aK= *_i32(a,uint32(l0)+20)
if uint32(aK+c)<=uint32(n){goto U
}
*_u8(a,uint32(l0)+40)=uint8(d)
bu=257
*_u16(a,uint32(l0)+32)=uint16(bu)
return 15
o:bt=int32(*_u8(a,uint32(o)))
if 245<uint32((bt-58)&255){goto L
}
aF=1
*_u8(a,uint32(l0)+32)=uint8(aF)
aG= *_i32(a,uint32(l0)+16)
if aG==0{N=aF
goto c
}
aH= *_i32(a,uint32(l0)+20)
if uint32(aH+c)<=uint32(n){goto P
}
*_u8(a,uint32(l0)+42)=uint8(e)
*_u8(a,uint32(l0)+41)=uint8(d)
aI=1
*_u8(a,uint32(l0)+40)=uint8(aI)
*_u8(a,uint32(l0)+33)=uint8(aI)
return 15
ae:return 0
af:return 15
Y: *_i32(a,uint32(l0)+12)=j+1
bw= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bw+j<<2))=e&255
k=d
l=g
goto a
ag:aS= *_i32(a,uint32(l1))
if aS==l2{goto K
}
f=4
aa=j
ad=e
ae=aS
t=f
c=aa
O=ad
J=ae
goto b
Z:if aO!=128{goto ag
}
*_i32(a,uint32(l0)+12)=j+1
bx= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bx+j<<2))=8364
k=d
l=g
goto a
aa:return 1
ab:by= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=by-1
return 15
ac:bz= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bz+j<<2,aP,aR)
goto ad
s:if-1<=h{goto ah
}
ai:if uint32(h)<127{goto aj
}
aT= -260
ak:aj= *_i32(a,uint32(O&255*760+aT+ai<<2)+uint32(_consts[12]))
*_i32(a,uint32(l0)+24)=aj
if aj!=2097151{goto al
}
if 0<=h{goto am
}
an:aU= *_i32(a,uint32(l0)+16)
if aU==0{return 1
}
aY= *_i32(a,uint32(l0)+20)
if uint32(n)<uint32(aY+c){goto ao
}
aZ=aY<<2
if aZ!=0{goto ap
}
aq:bJ= *_i32(a,uint32(l0)+12)
bK= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bJ+bK
k=h
l=u
goto a
ar:if 0<=h{goto as
}
at:aV= *_i32(a,uint32(l0)+16)
if aV==0{goto au
}
aW= *_i32(a,uint32(l0)+20)
if uint32(n)<uint32(aW+c){goto av
}
aX=aW<<2
if aX!=0{goto aw
}
ax:bF= *_i32(a,uint32(l0)+12)
bG= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bF+bG
k=h
l=u
goto a
ah:if 62<uint32((h+-64)&255){goto ar
}
goto ai
aj:aT= -256
goto ak
al: *_i32(a,uint32(l0)+12)=c+1
bC= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bC+c<<2))=aj
k=h
l=u
goto a
am: *_i32(a,uint32(l1))=J
goto an
as: *_i32(a,uint32(l1))=J
goto at
au:return 1
av:bD=1
*_u8(a,uint32(l0)+33)=uint8(bD)
return 15
aw:bE= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bE+c<<2,aV,aX)
goto ax
ao:bH=1
*_u8(a,uint32(l0)+33)=uint8(bH)
return 15
ap:bI= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bI+c<<2,aU,aZ)
goto aq
V:bL= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bL+c<<2,aJ,a0)
goto W
X:an=d
ao=ak
ap=a1
aq=P
goto g
Q:bP= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bP+c<<2,aG,a2)
goto R
S: *_u8(a,uint32(l0)+42)=uint8(e)
*_u8(a,uint32(l0)+41)=uint8(d)
a3=1
*_u8(a,uint32(l0)+40)=uint8(a3)
*_u8(a,uint32(l0)+32)=uint8(a3)
return 15
M: *_i32(a,uint32(l0)+24)=2097151
goto j
N:K=207
R=0
ay:L=int32(uint32(K-R)>>1)+R
S= *_i32(a,uint32(L<<3)+uint32(_consts[13]))
if uint32(S)<uint32(p){goto az
}
if uint32(S)<=uint32(p){goto f
}
U=L-1
if U==0{goto f
}
a5= *_i32(a,uint32(U<<3)+uint32(_consts[13]))
if uint32(a5)<=uint32(p){as=U
at=a5
goto e
}
V=U
W=R
k:if uint32(W)<uint32(V){K=V
R=W
goto ay
}
as=L
at=S
goto e
az:T=L+1
if uint32(K)<=uint32(T){V=K
W=T
goto k
}
bW= *_i32(a,uint32(T<<3)+uint32(_consts[13]))
if uint32(p)<uint32(bW){goto f
}
V=K
W=T
goto k
F:return 1
G:return 15
H:bY= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bY+c<<2,a8,ba)
goto I
}
func Fn4185(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a6,a7,a8,a9,ak,ba,bb,bc,b,G,al,H,am,i,I,an int32
var t,bd,ao,be,J,ap,aq,bf,j,bg,ar,bh,K,bi,as,bj int32
var bk,bl,bm,bn,bo,at,bp,bq,br,au,L,av,k,N,aw,u int32
var bs,ax,bt,O,ay,az,bu,l,bv,aA,bw,P,bx,aB,by,bz int32
var bA,aC,aD,bB,bC,bD,bE,Q,bF,bG,bH,aE,bI,bJ,d,bK int32
var bL,bM,v,f,w,n,o,R,aF,x,bN,aG,bO,S,aH,p int32
var T,aI,y,bP,aJ,bQ,U,aK,aL,z,aM,V,bR,aN,aO,aP int32
var W,aQ,q,X,aR,A,bS,aS,bT,Y,aT,B,bU,bV,Z,aa int32
var bW,bX,bY,bZ,ab,r,b0,b1,aU,b2,b3,ac,b4,aV,b5,b6 int32
var b7,aW,b8,b9,aX,ca,cb,cc,aY,cd,ce,e,cf,cg,ch,aZ int32
var ad,a0,C,ci,D,cj,ck,cl,cm,cn,a1,co,E,ae,cp,af int32
var ag,a2,ah,s,ai,a3,F,cq,a4,cr,aj,a5,c,cs int32
var g,h int64
_=bR
a6=m.G0
a7=m.G4
if a6-a7<65536{goto e
}
a8=m.G0
m.G0=a8-32
a9= *_i32(a,uint32(l0)+32)
ak= *_i32(a,uint32(a9)+28)
ba= *_i32(a,uint32(ak)+8)
if ba!=0{goto d
}
bb=int32(*_u8(a,uint32(l0)+128))
if bb!=0{goto d
}
*_i32(a,uint32(ak)+8)=l1
bc= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bc
d: *_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
b=l1
g:G=int32(*_u8(a,uint32(b)))
switch G{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12:E=b
goto c
case 13:goto i
default:}
if G!=62{goto j
}
*_i32(a,uint32(l0))=3087
at= *_i32(a,uint32(l0)+32)
bp= *_i32(a,uint32(at)+44)
*_i32(a,uint32(at)+44)=bp|4
bq= *_i32(a,uint32(l0)+44)
Fn3912(m,bq,b,1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
au= *_i32(a,uint32(l0)+72)
L= *_i32(a,uint32(l0)+68)
av= *_i32(a,uint32(l0)+76)
k=b-av
if uint32(au)<uint32(L+k){goto k
}
O=L
ay=av
l:if k!=0{goto m
}
n:az=k+O
*_i32(a,uint32(l0)+68)=az
bu= *_i32(a,uint32(l0)+32)
l= *_i32(a,uint32(bu)+28)
bv= *_i32(a,uint32(l0)+64)
aA=az-bv
*_i32(a,uint32(l)+24)=aA
bw= *_i32(a,uint32(l0)+24)
P=Fn3779(m,bw,aA+1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l)+20)=P
if P==0{goto o
}
aB= *_i32(a,uint32(l)+24)
if aB!=0{goto p
}
q:bz= *_i32(a,uint32(l)+20)
bA= *_i32(a,uint32(l)+24)
aC=0
*_u8(a,uint32(bz+bA))=uint8(aC)
aD= *_i32(a,uint32(l0)+32)
bB= *_i32(a,uint32(aD)+28)
*_i32(a,uint32(bB)+12)=b
bC=int32(*_u8(a,uint32(l0)+120))
if bC&16==aC{goto r
}
Q=aD
s:bF=int32(*_u8(a,uint32(Q)+44))
if bF&1!=0{goto t
}
aE=Q
u:bI= *_i32(a,uint32(l0)+12)
bJ= *_i32(a,uint32(l0)+8)
d=m.T0[bJ].(func(*base.Module,int32,int32,int32)int32)(m,l0,aE,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto v
}
g=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
bM= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bM
c=b+1
b:cs=m.G0
m.G0=cs+32
return c
e:base.Wasm_trap_unreachable()
for{}
w: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
x: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
y: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
z: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
A: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
B: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
C: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
f:af=l1
ag=l1
D:a2= *_i32(a,uint32(l0)+72)
ah= *_i32(a,uint32(l0)+68)
s=af-ag
if uint32(a2)<uint32(ah+s){goto E
}
aj=ah
a5=ag
F:if s!=0{goto G
}
H: *_i32(a,uint32(l0)+68)=s+aj
c=af
goto b
I:cp= *_i32(a,uint32(l0)+76)
af=ae
ag=cp
goto D
c:ae=E+1
if ae!=l2{b=ae
goto g
}
goto I
h:aP= *_i32(a,uint32(l0)+72)
W= *_i32(a,uint32(l0)+68)
aQ= *_i32(a,uint32(l0)+76)
q=b-aQ
if uint32(aP)<uint32(W+q){goto J
}
Y=W
aT=aQ
K:if q!=0{goto L
}
M:B=q+Y
*_i32(a,uint32(l0)+68)=B
bU=int32(*_u8(a,uint32(l0)+128))
if bU==1{goto N
}
*_i32(a,uint32(l0)+76)=b+1
aZ= *_i32(a,uint32(l0)+72)
if uint32(aZ)<uint32(B+3){goto O
}
D=B
P:cj=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
*_u8(a,uint32(D)+2)=uint8(cj)
ck=int32(*(*uint16)(unsafe.Add(a,_consts[15])))
*_u16(a,uint32(D))=uint16(ck)
*_i32(a,uint32(l0)+68)=D+3
cl= *_i32(a,uint32(l0)+44)
Fn3912(m,cl,b,45)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0)+32)
a1= *_i32(a,uint32(cn)+28)
co= *_i32(a,uint32(a1)+36)
*_i32(a,uint32(a1)+36)=co|2
E=b
goto c
i:v= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l0)+68)
w= *_i32(a,uint32(l0)+76)
n=b+1
if uint32(l2)<=uint32(n){goto Q
}
p=n-w
if uint32(v)<uint32(f+p){goto R
}
U=f
aK=w
S:if p!=0{goto T
}
U:aL=U+p
*_i32(a,uint32(l0)+68)=aL
z=10
*_u8(a,uint32(aL-1))=uint8(z)
aM=b+2
*_i32(a,uint32(l0)+76)=aM
V=int32(*_u8(a,uint32(b)+1))
bR=base.B2i32(V==z)
if V==z{goto V
}
aN=n
W: *_i32(a,uint32(l0)+76)=aN
if V==z{goto X
}
aO=b
Y:E=aO
goto c
j:if G!=34{E=b
goto c
}
al= *_i32(a,uint32(l0)+72)
H= *_i32(a,uint32(l0)+68)
am= *_i32(a,uint32(l0)+76)
i=b-am
if uint32(al)<uint32(H+i){goto Z
}
J=H
ap=am
aa:if i!=0{goto ab
}
ac:aq=i+J
*_i32(a,uint32(l0)+68)=aq
bf= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(bf)+28)
bg= *_i32(a,uint32(l0)+64)
ar=aq-bg
*_i32(a,uint32(j)+24)=ar
bh= *_i32(a,uint32(l0)+24)
K=Fn3779(m,bh,ar+1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(j)+20)=K
if K==0{goto ad
}
as= *_i32(a,uint32(j)+24)
if as!=0{goto ae
}
af:bk= *_i32(a,uint32(j)+20)
bl= *_i32(a,uint32(j)+24)
bm=0
*_u8(a,uint32(bk+bl))=uint8(bm)
*_i32(a,uint32(l0))=3116
bn= *_i32(a,uint32(l0)+32)
bo= *_i32(a,uint32(bn)+28)
*_i32(a,uint32(bo)+12)=b
c=b+1
goto b
Z:I= *_i32(a,uint32(l0)+64)
an=i+al-I+4096
t=Fn4328(m,I,an)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto C
}
*_i32(a,uint32(l0)+72)=t+an
ao=t+(H-I)
*_i32(a,uint32(l0)+68)=ao
be= *_i32(a,uint32(l0)+76)
J=ao
ap=be
goto aa
a:return 0
ab:base.MemoryCopy(m,J,ap,i)
goto ac
ad: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
ae:bj= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,K,bj,as)
goto af
k:N= *_i32(a,uint32(l0)+64)
aw=k+au-N+4096
u=Fn4328(m,N,aw)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto B
}
*_i32(a,uint32(l0)+72)=u+aw
ax=u+(L-N)
*_i32(a,uint32(l0)+68)=ax
bt= *_i32(a,uint32(l0)+76)
O=ax
ay=bt
goto l
m:base.MemoryCopy(m,O,ay,k)
goto n
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
p:by= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,P,by,aB)
goto q
r:Fn4163(m,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l0)+32)
Q=bE
goto s
t:Fn4164(m,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l0)+32)
aE=bH
goto u
v:bL= *_i32(a,uint32(l0)+124)
if bL==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
Q:o=b-w
if uint32(v)<uint32(f+o){goto ag
}
S=f
aH=w
ah:if o!=0{goto ai
}
aj: *_i32(a,uint32(l0)+4)=3111
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=o+S
c=n
goto b
ag:R= *_i32(a,uint32(l0)+64)
aF=o+v-R+4096
x=Fn4328(m,R,aF)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto A
}
*_i32(a,uint32(l0)+72)=x+aF
aG=x+(f-R)
*_i32(a,uint32(l0)+68)=aG
bO= *_i32(a,uint32(l0)+76)
S=aG
aH=bO
goto ah
ai:base.MemoryCopy(m,S,aH,o)
goto aj
R:T= *_i32(a,uint32(l0)+64)
aI=p+v-T+4096
y=Fn4328(m,T,aI)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto z
}
*_i32(a,uint32(l0)+72)=y+aI
aJ=y+(f-T)
*_i32(a,uint32(l0)+68)=aJ
bQ= *_i32(a,uint32(l0)+76)
U=aJ
aK=bQ
goto S
T:base.MemoryCopy(m,U,aK,p)
goto U
V:aN=aM
goto W
X:aO=n
goto Y
J:X= *_i32(a,uint32(l0)+64)
aR=q+aP-X+4096
A=Fn4328(m,X,aR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(l0)+64)=A
if A==0{goto y
}
*_i32(a,uint32(l0)+72)=A+aR
aS=A+(W-X)
*_i32(a,uint32(l0)+68)=aS
bT= *_i32(a,uint32(l0)+76)
Y=aS
aT=bT
goto K
L:base.MemoryCopy(m,Y,aT,q)
goto M
N:bV= *_i32(a,uint32(l0)+32)
Z= *_i32(a,uint32(bV)+28)
aa= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(Z)+12)=aa
bW= *_i32(a,uint32(Z)+8)
if bW==0{goto ak
}
al:bY= *_i32(a,uint32(l0)+44)
Fn3912(m,bY,aa,14)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ab= *_i32(a,uint32(l0)+32)
r= *_i32(a,uint32(ab)+28)
b0= *_i32(a,uint32(l0)+68)
b1= *_i32(a,uint32(l0)+64)
aU=b0-b1
*_i32(a,uint32(r)+24)=aU
b2= *_i32(a,uint32(ab)+44)
*_i32(a,uint32(ab)+44)=b2|4
b3= *_i32(a,uint32(l0)+24)
ac=Fn3779(m,b3,aU+1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(r)+20)=ac
if ac==0{goto am
}
aV= *_i32(a,uint32(r)+24)
if aV!=0{goto an
}
ao:b6= *_i32(a,uint32(r)+20)
b7= *_i32(a,uint32(r)+24)
aW=0
*_u8(a,uint32(b6+b7))=uint8(aW)
b8=int32(*_u8(a,uint32(l0)+120))
if b8&16==aW{goto ap
}
aq:aX= *_i32(a,uint32(l0)+32)
ca=int32(*_u8(a,uint32(aX)+44))
if ca&1!=0{goto ar
}
aY=aX
as:cd= *_i32(a,uint32(l0)+12)
ce= *_i32(a,uint32(l0)+8)
e=m.T0[ce].(func(*base.Module,int32,int32,int32)int32)(m,l0,aY,cd)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(l0)+32)=e
if e==0{goto at
}
h=0
*_i64(a,uint32(e)+40)=h
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
ch= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=ch
c=l2
goto b
ak: *_i32(a,uint32(Z)+8)=aa
bX= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bX
goto al
am: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
an:b5= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,ac,b5,aV)
goto ao
ap:Fn4163(m,l0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto aq
ar:Fn4164(m,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0)+32)
aY=cc
goto as
at:cg= *_i32(a,uint32(l0)+124)
if cg==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
O:ad= *_i32(a,uint32(l0)+64)
a0=aZ-ad+4099
C=Fn4328(m,ad,a0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(l0)+64)=C
if C==0{goto x
}
*_i32(a,uint32(l0)+72)=C+a0
D=C+(B-ad)
goto P
E:ai= *_i32(a,uint32(l0)+64)
a3=s+a2-ai+4096
F=Fn4328(m,ai,a3)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(l0)+64)=F
if F==0{goto w
}
*_i32(a,uint32(l0)+72)=F+a3
a4=F+(ah-ai)
*_i32(a,uint32(l0)+68)=a4
cr= *_i32(a,uint32(l0)+76)
aj=a4
a5=cr
goto F
G:base.MemoryCopy(m,aj,a5,s)
goto H
}
func Fn4186(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a6,a7,a8,a9,ak,ba,bb,bc,b,G,al,H,am,i,I,an int32
var t,bd,ao,be,J,ap,aq,bf,j,bg,ar,bh,K,bi,as,bj int32
var bk,bl,bm,bn,bo,at,bp,bq,br,au,L,av,k,N,aw,u int32
var bs,ax,bt,O,ay,az,bu,l,bv,aA,bw,P,bx,aB,by,bz int32
var bA,aC,aD,bB,bC,bD,bE,Q,bF,bG,bH,aE,bI,bJ,d,bK int32
var bL,bM,v,f,w,n,o,R,aF,x,bN,aG,bO,S,aH,p int32
var T,aI,y,bP,aJ,bQ,U,aK,aL,z,aM,V,bR,aN,aO,aP int32
var W,aQ,q,X,aR,A,bS,aS,bT,Y,aT,B,bU,bV,Z,aa int32
var bW,bX,bY,bZ,ab,r,b0,b1,aU,b2,b3,ac,b4,aV,b5,b6 int32
var b7,aW,b8,b9,aX,ca,cb,cc,aY,cd,ce,e,cf,cg,ch,aZ int32
var ad,a0,C,ci,D,cj,ck,cl,cm,cn,a1,co,E,ae,cp,af int32
var ag,a2,ah,s,ai,a3,F,cq,a4,cr,aj,a5,c,cs int32
var g,h int64
_=bR
a6=m.G0
a7=m.G4
if a6-a7<65536{goto e
}
a8=m.G0
m.G0=a8-32
a9= *_i32(a,uint32(l0)+32)
ak= *_i32(a,uint32(a9)+28)
ba= *_i32(a,uint32(ak)+8)
if ba!=0{goto d
}
bb=int32(*_u8(a,uint32(l0)+128))
if bb!=0{goto d
}
*_i32(a,uint32(ak)+8)=l1
bc= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bc
d: *_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
b=l1
g:G=int32(*_u8(a,uint32(b)))
switch G{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12:E=b
goto c
case 13:goto i
default:}
if G!=62{goto j
}
*_i32(a,uint32(l0))=3087
at= *_i32(a,uint32(l0)+32)
bp= *_i32(a,uint32(at)+44)
*_i32(a,uint32(at)+44)=bp|4
bq= *_i32(a,uint32(l0)+44)
Fn3912(m,bq,b,1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
au= *_i32(a,uint32(l0)+72)
L= *_i32(a,uint32(l0)+68)
av= *_i32(a,uint32(l0)+76)
k=b-av
if uint32(au)<uint32(L+k){goto k
}
O=L
ay=av
l:if k!=0{goto m
}
n:az=k+O
*_i32(a,uint32(l0)+68)=az
bu= *_i32(a,uint32(l0)+32)
l= *_i32(a,uint32(bu)+28)
bv= *_i32(a,uint32(l0)+64)
aA=az-bv
*_i32(a,uint32(l)+24)=aA
bw= *_i32(a,uint32(l0)+24)
P=Fn3779(m,bw,aA+1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l)+20)=P
if P==0{goto o
}
aB= *_i32(a,uint32(l)+24)
if aB!=0{goto p
}
q:bz= *_i32(a,uint32(l)+20)
bA= *_i32(a,uint32(l)+24)
aC=0
*_u8(a,uint32(bz+bA))=uint8(aC)
aD= *_i32(a,uint32(l0)+32)
bB= *_i32(a,uint32(aD)+28)
*_i32(a,uint32(bB)+12)=b
bC=int32(*_u8(a,uint32(l0)+120))
if bC&16==aC{goto r
}
Q=aD
s:bF=int32(*_u8(a,uint32(Q)+44))
if bF&1!=0{goto t
}
aE=Q
u:bI= *_i32(a,uint32(l0)+12)
bJ= *_i32(a,uint32(l0)+8)
d=m.T0[bJ].(func(*base.Module,int32,int32,int32)int32)(m,l0,aE,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto v
}
g=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
bM= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bM
c=b+1
b:cs=m.G0
m.G0=cs+32
return c
e:base.Wasm_trap_unreachable()
for{}
w: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
x: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
y: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
z: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
A: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
B: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
C: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
f:af=l1
ag=l1
D:a2= *_i32(a,uint32(l0)+72)
ah= *_i32(a,uint32(l0)+68)
s=af-ag
if uint32(a2)<uint32(ah+s){goto E
}
aj=ah
a5=ag
F:if s!=0{goto G
}
H: *_i32(a,uint32(l0)+68)=s+aj
c=af
goto b
I:cp= *_i32(a,uint32(l0)+76)
af=ae
ag=cp
goto D
c:ae=E+1
if ae!=l2{b=ae
goto g
}
goto I
h:aP= *_i32(a,uint32(l0)+72)
W= *_i32(a,uint32(l0)+68)
aQ= *_i32(a,uint32(l0)+76)
q=b-aQ
if uint32(aP)<uint32(W+q){goto J
}
Y=W
aT=aQ
K:if q!=0{goto L
}
M:B=q+Y
*_i32(a,uint32(l0)+68)=B
bU=int32(*_u8(a,uint32(l0)+128))
if bU==1{goto N
}
*_i32(a,uint32(l0)+76)=b+1
aZ= *_i32(a,uint32(l0)+72)
if uint32(aZ)<uint32(B+3){goto O
}
D=B
P:cj=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
*_u8(a,uint32(D)+2)=uint8(cj)
ck=int32(*(*uint16)(unsafe.Add(a,_consts[15])))
*_u16(a,uint32(D))=uint16(ck)
*_i32(a,uint32(l0)+68)=D+3
cl= *_i32(a,uint32(l0)+44)
Fn3912(m,cl,b,45)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0)+32)
a1= *_i32(a,uint32(cn)+28)
co= *_i32(a,uint32(a1)+36)
*_i32(a,uint32(a1)+36)=co|2
E=b
goto c
i:v= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l0)+68)
w= *_i32(a,uint32(l0)+76)
n=b+1
if uint32(l2)<=uint32(n){goto Q
}
p=n-w
if uint32(v)<uint32(f+p){goto R
}
U=f
aK=w
S:if p!=0{goto T
}
U:aL=U+p
*_i32(a,uint32(l0)+68)=aL
z=10
*_u8(a,uint32(aL-1))=uint8(z)
aM=b+2
*_i32(a,uint32(l0)+76)=aM
V=int32(*_u8(a,uint32(b)+1))
bR=base.B2i32(V==z)
if V==z{goto V
}
aN=n
W: *_i32(a,uint32(l0)+76)=aN
if V==z{goto X
}
aO=b
Y:E=aO
goto c
j:if G!=39{E=b
goto c
}
al= *_i32(a,uint32(l0)+72)
H= *_i32(a,uint32(l0)+68)
am= *_i32(a,uint32(l0)+76)
i=b-am
if uint32(al)<uint32(H+i){goto Z
}
J=H
ap=am
aa:if i!=0{goto ab
}
ac:aq=i+J
*_i32(a,uint32(l0)+68)=aq
bf= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(bf)+28)
bg= *_i32(a,uint32(l0)+64)
ar=aq-bg
*_i32(a,uint32(j)+24)=ar
bh= *_i32(a,uint32(l0)+24)
K=Fn3779(m,bh,ar+1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(j)+20)=K
if K==0{goto ad
}
as= *_i32(a,uint32(j)+24)
if as!=0{goto ae
}
af:bk= *_i32(a,uint32(j)+20)
bl= *_i32(a,uint32(j)+24)
bm=0
*_u8(a,uint32(bk+bl))=uint8(bm)
*_i32(a,uint32(l0))=3116
bn= *_i32(a,uint32(l0)+32)
bo= *_i32(a,uint32(bn)+28)
*_i32(a,uint32(bo)+12)=b
c=b+1
goto b
Z:I= *_i32(a,uint32(l0)+64)
an=i+al-I+4096
t=Fn4328(m,I,an)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto C
}
*_i32(a,uint32(l0)+72)=t+an
ao=t+(H-I)
*_i32(a,uint32(l0)+68)=ao
be= *_i32(a,uint32(l0)+76)
J=ao
ap=be
goto aa
a:return 0
ab:base.MemoryCopy(m,J,ap,i)
goto ac
ad: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
ae:bj= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,K,bj,as)
goto af
k:N= *_i32(a,uint32(l0)+64)
aw=k+au-N+4096
u=Fn4328(m,N,aw)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto B
}
*_i32(a,uint32(l0)+72)=u+aw
ax=u+(L-N)
*_i32(a,uint32(l0)+68)=ax
bt= *_i32(a,uint32(l0)+76)
O=ax
ay=bt
goto l
m:base.MemoryCopy(m,O,ay,k)
goto n
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
p:by= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,P,by,aB)
goto q
r:Fn4163(m,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l0)+32)
Q=bE
goto s
t:Fn4164(m,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l0)+32)
aE=bH
goto u
v:bL= *_i32(a,uint32(l0)+124)
if bL==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
Q:o=b-w
if uint32(v)<uint32(f+o){goto ag
}
S=f
aH=w
ah:if o!=0{goto ai
}
aj: *_i32(a,uint32(l0)+4)=3112
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=o+S
c=n
goto b
ag:R= *_i32(a,uint32(l0)+64)
aF=o+v-R+4096
x=Fn4328(m,R,aF)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto A
}
*_i32(a,uint32(l0)+72)=x+aF
aG=x+(f-R)
*_i32(a,uint32(l0)+68)=aG
bO= *_i32(a,uint32(l0)+76)
S=aG
aH=bO
goto ah
ai:base.MemoryCopy(m,S,aH,o)
goto aj
R:T= *_i32(a,uint32(l0)+64)
aI=p+v-T+4096
y=Fn4328(m,T,aI)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto z
}
*_i32(a,uint32(l0)+72)=y+aI
aJ=y+(f-T)
*_i32(a,uint32(l0)+68)=aJ
bQ= *_i32(a,uint32(l0)+76)
U=aJ
aK=bQ
goto S
T:base.MemoryCopy(m,U,aK,p)
goto U
V:aN=aM
goto W
X:aO=n
goto Y
J:X= *_i32(a,uint32(l0)+64)
aR=q+aP-X+4096
A=Fn4328(m,X,aR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(l0)+64)=A
if A==0{goto y
}
*_i32(a,uint32(l0)+72)=A+aR
aS=A+(W-X)
*_i32(a,uint32(l0)+68)=aS
bT= *_i32(a,uint32(l0)+76)
Y=aS
aT=bT
goto K
L:base.MemoryCopy(m,Y,aT,q)
goto M
N:bV= *_i32(a,uint32(l0)+32)
Z= *_i32(a,uint32(bV)+28)
aa= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(Z)+12)=aa
bW= *_i32(a,uint32(Z)+8)
if bW==0{goto ak
}
al:bY= *_i32(a,uint32(l0)+44)
Fn3912(m,bY,aa,14)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ab= *_i32(a,uint32(l0)+32)
r= *_i32(a,uint32(ab)+28)
b0= *_i32(a,uint32(l0)+68)
b1= *_i32(a,uint32(l0)+64)
aU=b0-b1
*_i32(a,uint32(r)+24)=aU
b2= *_i32(a,uint32(ab)+44)
*_i32(a,uint32(ab)+44)=b2|4
b3= *_i32(a,uint32(l0)+24)
ac=Fn3779(m,b3,aU+1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(r)+20)=ac
if ac==0{goto am
}
aV= *_i32(a,uint32(r)+24)
if aV!=0{goto an
}
ao:b6= *_i32(a,uint32(r)+20)
b7= *_i32(a,uint32(r)+24)
aW=0
*_u8(a,uint32(b6+b7))=uint8(aW)
b8=int32(*_u8(a,uint32(l0)+120))
if b8&16==aW{goto ap
}
aq:aX= *_i32(a,uint32(l0)+32)
ca=int32(*_u8(a,uint32(aX)+44))
if ca&1!=0{goto ar
}
aY=aX
as:cd= *_i32(a,uint32(l0)+12)
ce= *_i32(a,uint32(l0)+8)
e=m.T0[ce].(func(*base.Module,int32,int32,int32)int32)(m,l0,aY,cd)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(l0)+32)=e
if e==0{goto at
}
h=0
*_i64(a,uint32(e)+40)=h
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
ch= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=ch
c=l2
goto b
ak: *_i32(a,uint32(Z)+8)=aa
bX= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bX
goto al
am: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
an:b5= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,ac,b5,aV)
goto ao
ap:Fn4163(m,l0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto aq
ar:Fn4164(m,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0)+32)
aY=cc
goto as
at:cg= *_i32(a,uint32(l0)+124)
if cg==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
O:ad= *_i32(a,uint32(l0)+64)
a0=aZ-ad+4099
C=Fn4328(m,ad,a0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(l0)+64)=C
if C==0{goto x
}
*_i32(a,uint32(l0)+72)=C+a0
D=C+(B-ad)
goto P
E:ai= *_i32(a,uint32(l0)+64)
a3=s+a2-ai+4096
F=Fn4328(m,ai,a3)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(l0)+64)=F
if F==0{goto w
}
*_i32(a,uint32(l0)+72)=F+a3
a4=F+(ah-ai)
*_i32(a,uint32(l0)+68)=a4
cr= *_i32(a,uint32(l0)+76)
aj=a4
a5=cr
goto F
G:base.MemoryCopy(m,aj,a5,s)
goto H
}
func Fn4188(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a6,a7,a8,a9,ak,ba,bb,bc,b,G,al,H,am,i,I,an int32
var t,bd,ao,be,J,ap,aq,bf,j,bg,ar,bh,K,bi,as,bj int32
var bk,bl,bm,bn,bo,at,bp,bq,br,au,L,av,k,N,aw,u int32
var bs,ax,bt,O,ay,az,bu,l,bv,aA,bw,P,bx,aB,by,bz int32
var bA,aC,aD,bB,bC,bD,bE,Q,bF,bG,bH,aE,bI,bJ,d,bK int32
var bL,bM,v,f,w,n,o,R,aF,x,bN,aG,bO,S,aH,p int32
var T,aI,y,bP,aJ,bQ,U,aK,aL,z,aM,V,bR,aN,aO,aP int32
var W,aQ,q,X,aR,A,bS,aS,bT,Y,aT,B,bU,bV,Z,aa int32
var bW,bX,bY,bZ,ab,r,b0,b1,aU,b2,b3,ac,b4,aV,b5,b6 int32
var b7,aW,b8,b9,aX,ca,cb,cc,aY,cd,ce,e,cf,cg,ch,aZ int32
var ad,a0,C,ci,D,cj,ck,cl,cm,cn,a1,co,E,ae,cp,af int32
var ag,a2,ah,s,ai,a3,F,cq,a4,cr,aj,a5,c,cs int32
var g,h int64
_=bR
a6=m.G0
a7=m.G4
if a6-a7<65536{goto e
}
a8=m.G0
m.G0=a8-32
a9= *_i32(a,uint32(l0)+32)
ak= *_i32(a,uint32(a9)+28)
ba= *_i32(a,uint32(ak)+8)
if ba!=0{goto d
}
bb=int32(*_u8(a,uint32(l0)+128))
if bb!=0{goto d
}
*_i32(a,uint32(ak)+8)=l1
bc= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bc
d: *_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
b=l1
g:G=int32(*_u8(a,uint32(b)))
switch G{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12:E=b
goto c
case 13:goto i
default:}
if G!=62{goto j
}
*_i32(a,uint32(l0))=3087
at= *_i32(a,uint32(l0)+32)
bp= *_i32(a,uint32(at)+44)
*_i32(a,uint32(at)+44)=bp|4
bq= *_i32(a,uint32(l0)+44)
Fn3912(m,bq,b,2)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
au= *_i32(a,uint32(l0)+72)
L= *_i32(a,uint32(l0)+68)
av= *_i32(a,uint32(l0)+76)
k=b-av
if uint32(au)<uint32(L+k){goto k
}
O=L
ay=av
l:if k!=0{goto m
}
n:az=k+O
*_i32(a,uint32(l0)+68)=az
bu= *_i32(a,uint32(l0)+32)
l= *_i32(a,uint32(bu)+28)
bv= *_i32(a,uint32(l0)+64)
aA=az-bv
*_i32(a,uint32(l)+24)=aA
bw= *_i32(a,uint32(l0)+24)
P=Fn3779(m,bw,aA+1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l)+20)=P
if P==0{goto o
}
aB= *_i32(a,uint32(l)+24)
if aB!=0{goto p
}
q:bz= *_i32(a,uint32(l)+20)
bA= *_i32(a,uint32(l)+24)
aC=0
*_u8(a,uint32(bz+bA))=uint8(aC)
aD= *_i32(a,uint32(l0)+32)
bB= *_i32(a,uint32(aD)+28)
*_i32(a,uint32(bB)+12)=b
bC=int32(*_u8(a,uint32(l0)+120))
if bC&16==aC{goto r
}
Q=aD
s:bF=int32(*_u8(a,uint32(Q)+44))
if bF&1!=0{goto t
}
aE=Q
u:bI= *_i32(a,uint32(l0)+12)
bJ= *_i32(a,uint32(l0)+8)
d=m.T0[bJ].(func(*base.Module,int32,int32,int32)int32)(m,l0,aE,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto v
}
g=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
bM= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bM
c=b+1
b:cs=m.G0
m.G0=cs+32
return c
e:base.Wasm_trap_unreachable()
for{}
w: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
x: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
y: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
z: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
A: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
B: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
C: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
f:af=l1
ag=l1
D:a2= *_i32(a,uint32(l0)+72)
ah= *_i32(a,uint32(l0)+68)
s=af-ag
if uint32(a2)<uint32(ah+s){goto E
}
aj=ah
a5=ag
F:if s!=0{goto G
}
H: *_i32(a,uint32(l0)+68)=s+aj
c=af
goto b
I:cp= *_i32(a,uint32(l0)+76)
af=ae
ag=cp
goto D
c:ae=E+1
if ae!=l2{b=ae
goto g
}
goto I
h:aP= *_i32(a,uint32(l0)+72)
W= *_i32(a,uint32(l0)+68)
aQ= *_i32(a,uint32(l0)+76)
q=b-aQ
if uint32(aP)<uint32(W+q){goto J
}
Y=W
aT=aQ
K:if q!=0{goto L
}
M:B=q+Y
*_i32(a,uint32(l0)+68)=B
bU=int32(*_u8(a,uint32(l0)+128))
if bU==1{goto N
}
*_i32(a,uint32(l0)+76)=b+1
aZ= *_i32(a,uint32(l0)+72)
if uint32(aZ)<uint32(B+3){goto O
}
D=B
P:cj=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
*_u8(a,uint32(D)+2)=uint8(cj)
ck=int32(*(*uint16)(unsafe.Add(a,_consts[15])))
*_u16(a,uint32(D))=uint16(ck)
*_i32(a,uint32(l0)+68)=D+3
cl= *_i32(a,uint32(l0)+44)
Fn3912(m,cl,b,45)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0)+32)
a1= *_i32(a,uint32(cn)+28)
co= *_i32(a,uint32(a1)+36)
*_i32(a,uint32(a1)+36)=co|2
E=b
goto c
i:v= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l0)+68)
w= *_i32(a,uint32(l0)+76)
n=b+1
if uint32(l2)<=uint32(n){goto Q
}
p=n-w
if uint32(v)<uint32(f+p){goto R
}
U=f
aK=w
S:if p!=0{goto T
}
U:aL=U+p
*_i32(a,uint32(l0)+68)=aL
z=10
*_u8(a,uint32(aL-1))=uint8(z)
aM=b+2
*_i32(a,uint32(l0)+76)=aM
V=int32(*_u8(a,uint32(b)+1))
bR=base.B2i32(V==z)
if V==z{goto V
}
aN=n
W: *_i32(a,uint32(l0)+76)=aN
if V==z{goto X
}
aO=b
Y:E=aO
goto c
j:if G!=34{E=b
goto c
}
al= *_i32(a,uint32(l0)+72)
H= *_i32(a,uint32(l0)+68)
am= *_i32(a,uint32(l0)+76)
i=b-am
if uint32(al)<uint32(H+i){goto Z
}
J=H
ap=am
aa:if i!=0{goto ab
}
ac:aq=i+J
*_i32(a,uint32(l0)+68)=aq
bf= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(bf)+28)
bg= *_i32(a,uint32(l0)+64)
ar=aq-bg
*_i32(a,uint32(j)+24)=ar
bh= *_i32(a,uint32(l0)+24)
K=Fn3779(m,bh,ar+1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(j)+20)=K
if K==0{goto ad
}
as= *_i32(a,uint32(j)+24)
if as!=0{goto ae
}
af:bk= *_i32(a,uint32(j)+20)
bl= *_i32(a,uint32(j)+24)
bm=0
*_u8(a,uint32(bk+bl))=uint8(bm)
*_i32(a,uint32(l0))=3117
bn= *_i32(a,uint32(l0)+32)
bo= *_i32(a,uint32(bn)+28)
*_i32(a,uint32(bo)+12)=b
c=b+1
goto b
Z:I= *_i32(a,uint32(l0)+64)
an=i+al-I+4096
t=Fn4328(m,I,an)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto C
}
*_i32(a,uint32(l0)+72)=t+an
ao=t+(H-I)
*_i32(a,uint32(l0)+68)=ao
be= *_i32(a,uint32(l0)+76)
J=ao
ap=be
goto aa
a:return 0
ab:base.MemoryCopy(m,J,ap,i)
goto ac
ad: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
ae:bj= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,K,bj,as)
goto af
k:N= *_i32(a,uint32(l0)+64)
aw=k+au-N+4096
u=Fn4328(m,N,aw)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto B
}
*_i32(a,uint32(l0)+72)=u+aw
ax=u+(L-N)
*_i32(a,uint32(l0)+68)=ax
bt= *_i32(a,uint32(l0)+76)
O=ax
ay=bt
goto l
m:base.MemoryCopy(m,O,ay,k)
goto n
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
p:by= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,P,by,aB)
goto q
r:Fn4163(m,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l0)+32)
Q=bE
goto s
t:Fn4164(m,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l0)+32)
aE=bH
goto u
v:bL= *_i32(a,uint32(l0)+124)
if bL==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
Q:o=b-w
if uint32(v)<uint32(f+o){goto ag
}
S=f
aH=w
ah:if o!=0{goto ai
}
aj: *_i32(a,uint32(l0)+4)=3114
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=o+S
c=n
goto b
ag:R= *_i32(a,uint32(l0)+64)
aF=o+v-R+4096
x=Fn4328(m,R,aF)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto A
}
*_i32(a,uint32(l0)+72)=x+aF
aG=x+(f-R)
*_i32(a,uint32(l0)+68)=aG
bO= *_i32(a,uint32(l0)+76)
S=aG
aH=bO
goto ah
ai:base.MemoryCopy(m,S,aH,o)
goto aj
R:T= *_i32(a,uint32(l0)+64)
aI=p+v-T+4096
y=Fn4328(m,T,aI)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto z
}
*_i32(a,uint32(l0)+72)=y+aI
aJ=y+(f-T)
*_i32(a,uint32(l0)+68)=aJ
bQ= *_i32(a,uint32(l0)+76)
U=aJ
aK=bQ
goto S
T:base.MemoryCopy(m,U,aK,p)
goto U
V:aN=aM
goto W
X:aO=n
goto Y
J:X= *_i32(a,uint32(l0)+64)
aR=q+aP-X+4096
A=Fn4328(m,X,aR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(l0)+64)=A
if A==0{goto y
}
*_i32(a,uint32(l0)+72)=A+aR
aS=A+(W-X)
*_i32(a,uint32(l0)+68)=aS
bT= *_i32(a,uint32(l0)+76)
Y=aS
aT=bT
goto K
L:base.MemoryCopy(m,Y,aT,q)
goto M
N:bV= *_i32(a,uint32(l0)+32)
Z= *_i32(a,uint32(bV)+28)
aa= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(Z)+12)=aa
bW= *_i32(a,uint32(Z)+8)
if bW==0{goto ak
}
al:bY= *_i32(a,uint32(l0)+44)
Fn3912(m,bY,aa,14)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ab= *_i32(a,uint32(l0)+32)
r= *_i32(a,uint32(ab)+28)
b0= *_i32(a,uint32(l0)+68)
b1= *_i32(a,uint32(l0)+64)
aU=b0-b1
*_i32(a,uint32(r)+24)=aU
b2= *_i32(a,uint32(ab)+44)
*_i32(a,uint32(ab)+44)=b2|4
b3= *_i32(a,uint32(l0)+24)
ac=Fn3779(m,b3,aU+1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(r)+20)=ac
if ac==0{goto am
}
aV= *_i32(a,uint32(r)+24)
if aV!=0{goto an
}
ao:b6= *_i32(a,uint32(r)+20)
b7= *_i32(a,uint32(r)+24)
aW=0
*_u8(a,uint32(b6+b7))=uint8(aW)
b8=int32(*_u8(a,uint32(l0)+120))
if b8&16==aW{goto ap
}
aq:aX= *_i32(a,uint32(l0)+32)
ca=int32(*_u8(a,uint32(aX)+44))
if ca&1!=0{goto ar
}
aY=aX
as:cd= *_i32(a,uint32(l0)+12)
ce= *_i32(a,uint32(l0)+8)
e=m.T0[ce].(func(*base.Module,int32,int32,int32)int32)(m,l0,aY,cd)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(l0)+32)=e
if e==0{goto at
}
h=0
*_i64(a,uint32(e)+40)=h
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
ch= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=ch
c=l2
goto b
ak: *_i32(a,uint32(Z)+8)=aa
bX= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bX
goto al
am: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
an:b5= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,ac,b5,aV)
goto ao
ap:Fn4163(m,l0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto aq
ar:Fn4164(m,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0)+32)
aY=cc
goto as
at:cg= *_i32(a,uint32(l0)+124)
if cg==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
O:ad= *_i32(a,uint32(l0)+64)
a0=aZ-ad+4099
C=Fn4328(m,ad,a0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(l0)+64)=C
if C==0{goto x
}
*_i32(a,uint32(l0)+72)=C+a0
D=C+(B-ad)
goto P
E:ai= *_i32(a,uint32(l0)+64)
a3=s+a2-ai+4096
F=Fn4328(m,ai,a3)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(l0)+64)=F
if F==0{goto w
}
*_i32(a,uint32(l0)+72)=F+a3
a4=F+(ah-ai)
*_i32(a,uint32(l0)+68)=a4
cr= *_i32(a,uint32(l0)+76)
aj=a4
a5=cr
goto F
G:base.MemoryCopy(m,aj,a5,s)
goto H
}
func Fn4189(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a6,a7,a8,a9,ak,ba,bb,bc,b,G,al,H,am,i,I,an int32
var t,bd,ao,be,J,ap,aq,bf,j,bg,ar,bh,K,bi,as,bj int32
var bk,bl,bm,bn,bo,at,bp,bq,br,au,L,av,k,N,aw,u int32
var bs,ax,bt,O,ay,az,bu,l,bv,aA,bw,P,bx,aB,by,bz int32
var bA,aC,aD,bB,bC,bD,bE,Q,bF,bG,bH,aE,bI,bJ,d,bK int32
var bL,bM,v,f,w,n,o,R,aF,x,bN,aG,bO,S,aH,p int32
var T,aI,y,bP,aJ,bQ,U,aK,aL,z,aM,V,bR,aN,aO,aP int32
var W,aQ,q,X,aR,A,bS,aS,bT,Y,aT,B,bU,bV,Z,aa int32
var bW,bX,bY,bZ,ab,r,b0,b1,aU,b2,b3,ac,b4,aV,b5,b6 int32
var b7,aW,b8,b9,aX,ca,cb,cc,aY,cd,ce,e,cf,cg,ch,aZ int32
var ad,a0,C,ci,D,cj,ck,cl,cm,cn,a1,co,E,ae,cp,af int32
var ag,a2,ah,s,ai,a3,F,cq,a4,cr,aj,a5,c,cs int32
var g,h int64
_=bR
a6=m.G0
a7=m.G4
if a6-a7<65536{goto e
}
a8=m.G0
m.G0=a8-32
a9= *_i32(a,uint32(l0)+32)
ak= *_i32(a,uint32(a9)+28)
ba= *_i32(a,uint32(ak)+8)
if ba!=0{goto d
}
bb=int32(*_u8(a,uint32(l0)+128))
if bb!=0{goto d
}
*_i32(a,uint32(ak)+8)=l1
bc= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bc
d: *_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
b=l1
g:G=int32(*_u8(a,uint32(b)))
switch G{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12:E=b
goto c
case 13:goto i
default:}
if G!=62{goto j
}
*_i32(a,uint32(l0))=3087
at= *_i32(a,uint32(l0)+32)
bp= *_i32(a,uint32(at)+44)
*_i32(a,uint32(at)+44)=bp|4
bq= *_i32(a,uint32(l0)+44)
Fn3912(m,bq,b,2)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
au= *_i32(a,uint32(l0)+72)
L= *_i32(a,uint32(l0)+68)
av= *_i32(a,uint32(l0)+76)
k=b-av
if uint32(au)<uint32(L+k){goto k
}
O=L
ay=av
l:if k!=0{goto m
}
n:az=k+O
*_i32(a,uint32(l0)+68)=az
bu= *_i32(a,uint32(l0)+32)
l= *_i32(a,uint32(bu)+28)
bv= *_i32(a,uint32(l0)+64)
aA=az-bv
*_i32(a,uint32(l)+24)=aA
bw= *_i32(a,uint32(l0)+24)
P=Fn3779(m,bw,aA+1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l)+20)=P
if P==0{goto o
}
aB= *_i32(a,uint32(l)+24)
if aB!=0{goto p
}
q:bz= *_i32(a,uint32(l)+20)
bA= *_i32(a,uint32(l)+24)
aC=0
*_u8(a,uint32(bz+bA))=uint8(aC)
aD= *_i32(a,uint32(l0)+32)
bB= *_i32(a,uint32(aD)+28)
*_i32(a,uint32(bB)+12)=b
bC=int32(*_u8(a,uint32(l0)+120))
if bC&16==aC{goto r
}
Q=aD
s:bF=int32(*_u8(a,uint32(Q)+44))
if bF&1!=0{goto t
}
aE=Q
u:bI= *_i32(a,uint32(l0)+12)
bJ= *_i32(a,uint32(l0)+8)
d=m.T0[bJ].(func(*base.Module,int32,int32,int32)int32)(m,l0,aE,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto v
}
g=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
bM= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bM
c=b+1
b:cs=m.G0
m.G0=cs+32
return c
e:base.Wasm_trap_unreachable()
for{}
w: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
x: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
y: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
z: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
A: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
B: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
C: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
f:af=l1
ag=l1
D:a2= *_i32(a,uint32(l0)+72)
ah= *_i32(a,uint32(l0)+68)
s=af-ag
if uint32(a2)<uint32(ah+s){goto E
}
aj=ah
a5=ag
F:if s!=0{goto G
}
H: *_i32(a,uint32(l0)+68)=s+aj
c=af
goto b
I:cp= *_i32(a,uint32(l0)+76)
af=ae
ag=cp
goto D
c:ae=E+1
if ae!=l2{b=ae
goto g
}
goto I
h:aP= *_i32(a,uint32(l0)+72)
W= *_i32(a,uint32(l0)+68)
aQ= *_i32(a,uint32(l0)+76)
q=b-aQ
if uint32(aP)<uint32(W+q){goto J
}
Y=W
aT=aQ
K:if q!=0{goto L
}
M:B=q+Y
*_i32(a,uint32(l0)+68)=B
bU=int32(*_u8(a,uint32(l0)+128))
if bU==1{goto N
}
*_i32(a,uint32(l0)+76)=b+1
aZ= *_i32(a,uint32(l0)+72)
if uint32(aZ)<uint32(B+3){goto O
}
D=B
P:cj=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
*_u8(a,uint32(D)+2)=uint8(cj)
ck=int32(*(*uint16)(unsafe.Add(a,_consts[15])))
*_u16(a,uint32(D))=uint16(ck)
*_i32(a,uint32(l0)+68)=D+3
cl= *_i32(a,uint32(l0)+44)
Fn3912(m,cl,b,45)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(l0)+32)
a1= *_i32(a,uint32(cn)+28)
co= *_i32(a,uint32(a1)+36)
*_i32(a,uint32(a1)+36)=co|2
E=b
goto c
i:v= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l0)+68)
w= *_i32(a,uint32(l0)+76)
n=b+1
if uint32(l2)<=uint32(n){goto Q
}
p=n-w
if uint32(v)<uint32(f+p){goto R
}
U=f
aK=w
S:if p!=0{goto T
}
U:aL=U+p
*_i32(a,uint32(l0)+68)=aL
z=10
*_u8(a,uint32(aL-1))=uint8(z)
aM=b+2
*_i32(a,uint32(l0)+76)=aM
V=int32(*_u8(a,uint32(b)+1))
bR=base.B2i32(V==z)
if V==z{goto V
}
aN=n
W: *_i32(a,uint32(l0)+76)=aN
if V==z{goto X
}
aO=b
Y:E=aO
goto c
j:if G!=39{E=b
goto c
}
al= *_i32(a,uint32(l0)+72)
H= *_i32(a,uint32(l0)+68)
am= *_i32(a,uint32(l0)+76)
i=b-am
if uint32(al)<uint32(H+i){goto Z
}
J=H
ap=am
aa:if i!=0{goto ab
}
ac:aq=i+J
*_i32(a,uint32(l0)+68)=aq
bf= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(bf)+28)
bg= *_i32(a,uint32(l0)+64)
ar=aq-bg
*_i32(a,uint32(j)+24)=ar
bh= *_i32(a,uint32(l0)+24)
K=Fn3779(m,bh,ar+1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(j)+20)=K
if K==0{goto ad
}
as= *_i32(a,uint32(j)+24)
if as!=0{goto ae
}
af:bk= *_i32(a,uint32(j)+20)
bl= *_i32(a,uint32(j)+24)
bm=0
*_u8(a,uint32(bk+bl))=uint8(bm)
*_i32(a,uint32(l0))=3117
bn= *_i32(a,uint32(l0)+32)
bo= *_i32(a,uint32(bn)+28)
*_i32(a,uint32(bo)+12)=b
c=b+1
goto b
Z:I= *_i32(a,uint32(l0)+64)
an=i+al-I+4096
t=Fn4328(m,I,an)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto C
}
*_i32(a,uint32(l0)+72)=t+an
ao=t+(H-I)
*_i32(a,uint32(l0)+68)=ao
be= *_i32(a,uint32(l0)+76)
J=ao
ap=be
goto aa
a:return 0
ab:base.MemoryCopy(m,J,ap,i)
goto ac
ad: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
ae:bj= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,K,bj,as)
goto af
k:N= *_i32(a,uint32(l0)+64)
aw=k+au-N+4096
u=Fn4328(m,N,aw)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto B
}
*_i32(a,uint32(l0)+72)=u+aw
ax=u+(L-N)
*_i32(a,uint32(l0)+68)=ax
bt= *_i32(a,uint32(l0)+76)
O=ax
ay=bt
goto l
m:base.MemoryCopy(m,O,ay,k)
goto n
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
p:by= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,P,by,aB)
goto q
r:Fn4163(m,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l0)+32)
Q=bE
goto s
t:Fn4164(m,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l0)+32)
aE=bH
goto u
v:bL= *_i32(a,uint32(l0)+124)
if bL==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
Q:o=b-w
if uint32(v)<uint32(f+o){goto ag
}
S=f
aH=w
ah:if o!=0{goto ai
}
aj: *_i32(a,uint32(l0)+4)=3115
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=o+S
c=n
goto b
ag:R= *_i32(a,uint32(l0)+64)
aF=o+v-R+4096
x=Fn4328(m,R,aF)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto A
}
*_i32(a,uint32(l0)+72)=x+aF
aG=x+(f-R)
*_i32(a,uint32(l0)+68)=aG
bO= *_i32(a,uint32(l0)+76)
S=aG
aH=bO
goto ah
ai:base.MemoryCopy(m,S,aH,o)
goto aj
R:T= *_i32(a,uint32(l0)+64)
aI=p+v-T+4096
y=Fn4328(m,T,aI)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto z
}
*_i32(a,uint32(l0)+72)=y+aI
aJ=y+(f-T)
*_i32(a,uint32(l0)+68)=aJ
bQ= *_i32(a,uint32(l0)+76)
U=aJ
aK=bQ
goto S
T:base.MemoryCopy(m,U,aK,p)
goto U
V:aN=aM
goto W
X:aO=n
goto Y
J:X= *_i32(a,uint32(l0)+64)
aR=q+aP-X+4096
A=Fn4328(m,X,aR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(l0)+64)=A
if A==0{goto y
}
*_i32(a,uint32(l0)+72)=A+aR
aS=A+(W-X)
*_i32(a,uint32(l0)+68)=aS
bT= *_i32(a,uint32(l0)+76)
Y=aS
aT=bT
goto K
L:base.MemoryCopy(m,Y,aT,q)
goto M
N:bV= *_i32(a,uint32(l0)+32)
Z= *_i32(a,uint32(bV)+28)
aa= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(Z)+12)=aa
bW= *_i32(a,uint32(Z)+8)
if bW==0{goto ak
}
al:bY= *_i32(a,uint32(l0)+44)
Fn3912(m,bY,aa,14)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ab= *_i32(a,uint32(l0)+32)
r= *_i32(a,uint32(ab)+28)
b0= *_i32(a,uint32(l0)+68)
b1= *_i32(a,uint32(l0)+64)
aU=b0-b1
*_i32(a,uint32(r)+24)=aU
b2= *_i32(a,uint32(ab)+44)
*_i32(a,uint32(ab)+44)=b2|4
b3= *_i32(a,uint32(l0)+24)
ac=Fn3779(m,b3,aU+1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(r)+20)=ac
if ac==0{goto am
}
aV= *_i32(a,uint32(r)+24)
if aV!=0{goto an
}
ao:b6= *_i32(a,uint32(r)+20)
b7= *_i32(a,uint32(r)+24)
aW=0
*_u8(a,uint32(b6+b7))=uint8(aW)
b8=int32(*_u8(a,uint32(l0)+120))
if b8&16==aW{goto ap
}
aq:aX= *_i32(a,uint32(l0)+32)
ca=int32(*_u8(a,uint32(aX)+44))
if ca&1!=0{goto ar
}
aY=aX
as:cd= *_i32(a,uint32(l0)+12)
ce= *_i32(a,uint32(l0)+8)
e=m.T0[ce].(func(*base.Module,int32,int32,int32)int32)(m,l0,aY,cd)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*_i32(a,uint32(l0)+32)=e
if e==0{goto at
}
h=0
*_i64(a,uint32(e)+40)=h
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
ch= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=ch
c=l2
goto b
ak: *_i32(a,uint32(Z)+8)=aa
bX= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bX
goto al
am: *_i32(a,uint32(l0)+124)=2
c=l2
goto b
an:b5= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,ac,b5,aV)
goto ao
ap:Fn4163(m,l0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto aq
ar:Fn4164(m,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0)+32)
aY=cc
goto as
at:cg= *_i32(a,uint32(l0)+124)
if cg==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto b
}
c=l2
goto b
O:ad= *_i32(a,uint32(l0)+64)
a0=aZ-ad+4099
C=Fn4328(m,ad,a0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(l0)+64)=C
if C==0{goto x
}
*_i32(a,uint32(l0)+72)=C+a0
D=C+(B-ad)
goto P
E:ai= *_i32(a,uint32(l0)+64)
a3=s+a2-ai+4096
F=Fn4328(m,ai,a3)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(l0)+64)=F
if F==0{goto w
}
*_i32(a,uint32(l0)+72)=F+a3
a4=F+(ah-ai)
*_i32(a,uint32(l0)+68)=a4
cr= *_i32(a,uint32(l0)+76)
aj=a4
a5=cr
goto F
G:base.MemoryCopy(m,aj,a5,s)
goto H
}
func Fn4315(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bm,c,t,bn,ao,ap,bo,bp,bq,br,bs,bt,aq,u,bu,v int32
var ar,w,as,at,bv,au,x,av,bw,j,y,bx,z,A,by,B int32
var aw,C,bz,d,D,E,ax,F,bA,bB,ay,az,G,aA,bC,bD int32
var bE,bF,bG,bH,bI,bJ,aB,bK,bL,aC,aD,bM,bN,aE,H,bO int32
var bP,aF,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,k,b2 int32
var b3,aG,aH,b4,aI,b5,aJ,b6,b7,b8,b9,ca,cb,cc,cd,l int32
var ce,cf,aK,aL,cg,aM,ch,ci,cj,ck,n,cl,cm,aN,aO,cn int32
var aP,co,cp,cq,cr,o,cs,ct,aQ,aR,cu,aS,cv,cw,cx,cy int32
var p,cz,cA,aT,aU,cB,aV,cC,cD,cE,cF,aW,cG,aX,I,cH int32
var J,aY,K,aZ,a0,cI,a1,L,q,N,cJ,O,P,cK,Q,a2 int32
var R,cL,e,S,T,a3,U,cM,cN,a4,a5,V,a6,cO,cP,cQ int32
var cR,cS,cT,cU,a7,h,a8,cV,cW,cX,W,X,Y,cY,a9,cZ int32
var ba,Z,bb,bc,c0,c1,c2,c3,c4,c5,c6,c7,bd,c8,c9,da int32
var i,r,aa,db,ab,ac,dc,ad,dd,ae,be,de,af,df,bf,ag int32
var dg,ah,bg,ai,dh,di,bh,bi,bj,aj,dj,dk,dl,s,ak,dm int32
var al,am,dn,an,do,dp,bk,dq,dr,ds,dt,du,dv,dw,bl,dx int32
var b int32
var f,g int64
_,_,_,_=bo,bQ,c0,dq
bm=m.G0
c=bm-48
m.G0=c
t= *_i32(a,uint32(l1)+40)
bn=int32(*_u8(a,uint32(l1)+44))
if bn&1!=0{goto C
}
switch t-1{case 0:goto D
case 1:goto E
default:case 3:goto F
case 4:goto G
case 34:goto h
case 39:goto H
case 40:goto i
case 86:goto I
case 105:goto J
case 160,172,180:goto K
case 177:goto L
case 178,183,185:goto j
case 179,184,188:goto M
}
bk=1
*_u8(a,uint32(l0)+40)=uint8(bk)
dq=Fn4303(m,l0,l1)
a=m.M
dr=m.ExcPending
if dr!=0{goto b
}
ds= *_i32(a,uint32(l0)+60)
if ds!=0{goto N
}
dw=0
*_u8(a,uint32(l0)+40)=uint8(dw)
b=bk
a:m.G0=c+48
return b
C:switch t-101{case 0,78,79,83,84,85,88:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,81,82,86,87:goto k
case 77:goto O
case 80:goto P
default:}
ao=t-31
if 10<uint32(ao){goto k
}
if int32(1)<<(uint(ao)%32)&1553!=0{goto e
}
k:ap=1
*_u8(a,uint32(l0)+40)=uint8(ap)
bo=Fn4303(m,l0,l1)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
bq= *_i32(a,uint32(l0)+60)
if bq==0{goto Q
}
br= *_i32(a,uint32(l0)+60)
if br==0{goto R
}
S:bs= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(bs)+8)=0
bt= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bt)+144)=3
b=1
goto a
Q:bJ=0
*_u8(a,uint32(l0)+40)=uint8(bJ)
b=ap
goto a
P:bH=Fn4311(m,l0,l1)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
b=bH
goto a
T:j= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(j)+8)
if y!=0{goto U
}
l:aw= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(aw)+8)
if C==0{goto c
}
bz= *_i32(a,uint32(aw))
d=C-1
D=bz+C<<2-4
V:E= *_i32(a,uint32(D))
if d==0{goto W
}
bB= *_i32(a,uint32(E)+12)
if bB!=2{goto m
}
ay=E
X:az= *_i32(a,uint32(ay)+4)
switch az-89{case 0:goto Y
case 1,2,3,4,5,6,7,9,10,11,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,93,94,98,99:goto Z
case 8:goto aa
case 12:goto ab
case 89:goto ac
case 90,95,97:goto ad
case 91,96:goto ae
case 92:goto af
case 100:goto ag
default:}
switch az-31{case 0:goto ah
default:case 4:goto ai
case 10:goto aj
}
Z:if d!=0{goto m
}
n: *_i32(a,uint32(l0)+48)=3184
c:b=1
goto a
e:av=1
Fn4265(m,l0,l1,av)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
b=av
goto a
O:aq= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(aq)+8)
if u==0{goto o
}
bu= *_i32(a,uint32(aq))
v=bu+u<<2-4
ar=u
ak:w= *_i32(a,uint32(v))
as= *_i32(a,uint32(w)+12)
at= *_i32(a,uint32(w)+4)
if base.B2i32(178==at)&base.B2i32(as==2)!=0{x=w
goto al
}
bv=Fn4148(m,at,as,64)
a=m.M
if bv!=0{goto o
}
au=ar-1
if au!=0{v=v-4
ar=au
goto ak
}
o:x=0
al:if x!=0{goto T
}
goto e
b:return 0
R: *_i32(a,uint32(l0)+60)=16
goto S
U:bx= *_i32(a,uint32(j))
z=bx+y<<2-4
A=y
am:by= *_i32(a,uint32(z))
if x!=by{goto an
}
*_i32(a,uint32(j)+8)=A-1
goto l
ao: *_i32(a,uint32(j)+8)=B
goto l
an:B=A-1
if B!=0{z=z-4
A=B
goto am
}
goto ao
m:d=d-1
D=D-4
goto V
W:ax= *_i32(a,uint32(l0)+8)
if ax!=0{goto ap
}
F=E
aq:bA= *_i32(a,uint32(F)+12)
if bA==2{ay=F
goto X
}
*_i32(a,uint32(l0)+48)=3184
goto c
ap:F=ax
goto aq
ab:bF= *_i32(a,uint32(l0)+4)
bG= *_i32(a,uint32(bF)+128)
if bG==0{goto ar
}
*_i32(a,uint32(l0)+48)=3194
goto c
Y: *_i32(a,uint32(l0)+48)=3192
goto c
ah: *_i32(a,uint32(l0)+48)=3184
goto c
aa:if d==0{goto n
}
*_i32(a,uint32(l0)+48)=3191
goto c
af:G= *_i32(a,uint32(l0)+24)
aA= *_i32(a,uint32(G)+8)
if aA==0{goto as
}
bC= *_i32(a,uint32(G))
bD= *_i32(a,uint32(G)+12)
bE= *_i32(a,uint32(bC+bD*(aA-1)))
*_i32(a,uint32(l0)+48)=bE
goto c
ac: *_i32(a,uint32(l0)+48)=3190
goto c
aj: *_i32(a,uint32(l0)+48)=3189
goto c
ai: *_i32(a,uint32(l0)+48)=3188
goto c
ad: *_i32(a,uint32(l0)+48)=3187
goto c
ag: *_i32(a,uint32(l0)+48)=3186
goto c
ae:if d==0{goto n
}
*_i32(a,uint32(l0)+48)=3185
goto c
as: *_i32(a,uint32(l0)+48)=0
goto c
ar: *_i32(a,uint32(l0)+48)=3193
goto c
f:Fn4265(m,l0,l1,11)
a=m.M
dx=m.ExcPending
if dx!=0{goto b
}
b=i
goto a
p:bl=ae-168
if 28<uint32(bl){goto f
}
if int32(1)<<(uint(bl)%32)&272629761!=0{b=i
goto a
}
goto f
D:do=Fn4303(m,l0,l1)
a=m.M
dp=m.ExcPending
if dp!=0{goto b
}
b=do
goto a
I:Fn4265(m,l0,l1,0)
a=m.M
de=m.ExcPending
if de!=0{goto b
}
af=1
df= *_i32(a,uint32(l0)+12)
if df!=0{b=af
goto a
}
bf= *_i32(a,uint32(l0)+16)
ag= *_i32(a,uint32(bf)+8)
if ag!=0{goto at
}
au:bj=0
av:if bj!=0{b=af
goto a
}
aj=Fn4268(m,l0,l1,2)
a=m.M
dj=m.ExcPending
if dj!=0{goto b
}
if aj==0{goto aw
}
*_i32(a,uint32(l0)+12)=aj
s= *_i32(a,uint32(l0)+16)
ak= *_i32(a,uint32(s)+8)
if ak!=0{goto ax
}
q:b=af
goto a
J:a7= *_i32(a,uint32(l1)+24)
if a7!=0{goto ay
}
az:bc=1
*_u8(a,uint32(l0)+40)=uint8(bc)
c0=Fn4303(m,l0,l1)
a=m.M
c1=m.ExcPending
if c1!=0{goto b
}
c2= *_i32(a,uint32(l0)+60)
if c2!=0{goto aA
}
c6=0
*_u8(a,uint32(l0)+40)=uint8(c6)
b=bc
goto a
K:cT=Fn4311(m,l0,l1)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
b=cT
goto a
L:aW=0
Fn4265(m,l0,l1,aW)
a=m.M
cG=m.ExcPending
if cG!=0{goto b
}
aX= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(aX)+8)
if I==0{goto r
}
cH= *_i32(a,uint32(aX))
J=cH+I<<2-4
aY=I
aB:K= *_i32(a,uint32(J))
aZ= *_i32(a,uint32(K)+12)
a0= *_i32(a,uint32(K)+4)
if base.B2i32(178==a0)&base.B2i32(aZ==2)!=0{L=K
goto aC
}
cI=Fn4148(m,a0,aZ,64)
a=m.M
if cI!=0{goto r
}
a1=aY-1
if a1!=0{J=J-4
aY=a1
goto aB
}
r:L=0
aC:if L==0{goto aD
}
q= *_i32(a,uint32(l0)+16)
N= *_i32(a,uint32(q)+8)
if N!=0{goto aE
}
s:a2= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(a2)+8)
if R==0{goto d
}
cL= *_i32(a,uint32(a2))
e=R-1
S=cL+R<<2-4
aF:T= *_i32(a,uint32(S))
if e==0{goto aG
}
cN= *_i32(a,uint32(T)+12)
if cN!=2{goto t
}
a4=T
aH:a5= *_i32(a,uint32(a4)+4)
switch a5-89{case 0:goto aI
case 1,2,3,4,5,6,7,9,10,11,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,93,94,98,99:goto aJ
case 8:goto aK
case 12:goto aL
case 89:goto aM
case 90,95,97:goto aN
case 91,96:goto aO
case 92:goto aP
case 100:goto aQ
default:}
switch a5-31{case 0:goto aR
default:case 4:goto aS
case 10:goto aT
}
aJ:if e!=0{goto t
}
u: *_i32(a,uint32(l0)+48)=3184
d:b=aW
goto a
M:g=0
*_i64(a,uint32(c)+40)=g
*_i64(a,uint32(c)+32)=g
*_i64(a,uint32(c)+24)=g
*_i64(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=g
*_i64(a,uint32(c))=g
aU:p= *_i32(a,uint32(l0)+16)
cz= *_i32(a,uint32(p))
cA= *_i32(a,uint32(p)+8)
aT= *_i32(a,uint32(cz+cA<<2-4))
aU= *_i32(a,uint32(aT)+4)
switch aU-178{case 0,3:goto aV
case 1,2:goto v
default:}
if aU!=101{goto v
}
aV:cB= *_i32(a,uint32(aT)+12)
if cB==2{goto aW
}
v:aV= *_i32(a,uint32(p)+8)
if aV==0{goto aX
}
*_i32(a,uint32(p)+8)=aV-1
aX:goto aU
j:o= *_i32(a,uint32(l0)+16)
cs= *_i32(a,uint32(o))
ct= *_i32(a,uint32(o)+8)
aQ= *_i32(a,uint32(cs+ct<<2-4))
aR= *_i32(a,uint32(aQ)+4)
switch aR-178{case 0,3:goto aY
case 1,2:goto w
default:}
if aR!=101{goto w
}
aY:cu= *_i32(a,uint32(aQ)+12)
if cu==2{goto aZ
}
w:aS= *_i32(a,uint32(o)+8)
if aS==0{goto a0
}
*_i32(a,uint32(o)+8)=aS-1
a0:goto j
H:f=0
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=f
a1:n= *_i32(a,uint32(l0)+16)
cl= *_i32(a,uint32(n))
cm= *_i32(a,uint32(n)+8)
aN= *_i32(a,uint32(cl+cm<<2-4))
aO= *_i32(a,uint32(aN)+4)
switch aO-178{case 0,3:goto a2
case 1,2:goto x
default:}
if aO!=101{goto x
}
a2:cn= *_i32(a,uint32(aN)+12)
if cn==2{goto a3
}
x:aP= *_i32(a,uint32(n)+8)
if aP==0{goto a4
}
*_i32(a,uint32(n)+8)=aP-1
a4:goto a1
i:l= *_i32(a,uint32(l0)+16)
ce= *_i32(a,uint32(l))
cf= *_i32(a,uint32(l)+8)
aK= *_i32(a,uint32(ce+cf<<2-4))
aL= *_i32(a,uint32(aK)+4)
switch aL-178{case 0,3:goto a5
case 1,2:goto y
default:}
if aL!=101{goto y
}
a5:cg= *_i32(a,uint32(aK)+12)
if cg==2{goto a6
}
y:aM= *_i32(a,uint32(l)+8)
if aM==0{goto a7
}
*_i32(a,uint32(l)+8)=aM-1
a7:goto i
h:k= *_i32(a,uint32(l0)+16)
b2= *_i32(a,uint32(k))
b3= *_i32(a,uint32(k)+8)
aG= *_i32(a,uint32(b2+b3<<2-4))
aH= *_i32(a,uint32(aG)+4)
switch aH-178{case 0,3:goto a8
case 1,2:goto z
default:}
if aH!=101{goto z
}
a8:b4= *_i32(a,uint32(aG)+12)
if b4==2{goto a9
}
z:aI= *_i32(a,uint32(k)+8)
if aI==0{goto ba
}
*_i32(a,uint32(k)+8)=aI-1
ba:goto h
G:Fn4265(m,l0,l1,30)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
b=1
goto a
F:bX=Fn4274(m,l0,l1,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
if bX!=0{goto bb
}
*_i32(a,uint32(l0)+60)=2
bZ= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(bZ)+8)=0
b0= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b0)+144)=3
b=1
goto a
E:aB= *_i32(a,uint32(l0)+16)
bK= *_i32(a,uint32(aB))
bL= *_i32(a,uint32(aB)+8)
aC=2
aD= *_i32(a,uint32(bK+bL<<(uint(aC)%32)-4))
bM= *_i32(a,uint32(aD)+12)
if bM!=aC{goto A
}
bN= *_i32(a,uint32(aD)+4)
aE=bN-178
if 11<uint32(aE){goto A
}
if int32(1)<<(uint(aE)%32)&2371!=0{H=0
*_u8(a,uint32(l0)+32)=uint8(H)
bO= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(bO)+8)=H
bP= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=3204
*_i32(a,uint32(l0)+52)=bP
b=H
goto a
}
A:aF=1
*_u8(a,uint32(l0)+40)=uint8(aF)
bQ=Fn4303(m,l0,l1)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
bS= *_i32(a,uint32(l0)+60)
if bS==0{bW=0
*_u8(a,uint32(l0)+40)=uint8(bW)
b=aF
goto a
}
bT= *_i32(a,uint32(l0)+60)
if bT==0{goto bc
}
bd:bU= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(bU)+8)=0
bV= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bV)+144)=3
b=1
goto a
bc: *_i32(a,uint32(l0)+60)=16
goto bd
bb:b=1
goto a
a9:b5= *_i32(a,uint32(l0)+20)
aJ=Fn3749(m,b5,27983344)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
*_i32(a,uint32(l0)+60)=aJ
if aJ!=0{goto be
}
ca=Fn4268(m,l0,l1,2)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
if ca==0{goto bf
}
*_i32(a,uint32(l0)+48)=3188
b=1
goto a
be:b7= *_i32(a,uint32(l0)+60)
if b7==0{goto bg
}
bh:b8= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b8)+8)=0
b9= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b9)+144)=3
b=1
goto a
bg: *_i32(a,uint32(l0)+60)=16
goto bh
bf: *_i32(a,uint32(l0)+60)=2
cc= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cc)+8)=0
cd= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(cd)+144)=3
b=1
goto a
a6:ch=Fn4268(m,l0,l1,2)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
if ch!=0{*_i32(a,uint32(l0)+48)=3189
b=1
goto a
}
*_i32(a,uint32(l0)+60)=2
cj= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cj)+8)=0
ck= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ck)+144)=3
b=1
goto a
a3: *_i64(a,uint32(c)+24)=0
*_i32(a,uint32(c)+40)=41
co=Fn4268(m,l0,c,2)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
if co!=0{*_i32(a,uint32(l0)+48)=3189
b=0
goto a
}
*_i32(a,uint32(l0)+60)=2
cq= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cq)+8)=0
cr= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(cr)+144)=3
b=1
goto a
aZ:cv=Fn4268(m,l0,l1,2)
a=m.M
cw=m.ExcPending
if cw!=0{goto b
}
if cv!=0{*_i32(a,uint32(l0)+48)=3187
b=1
goto a
}
*_i32(a,uint32(l0)+60)=2
cx= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cx)+8)=0
cy= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(cy)+144)=3
b=1
goto a
aW: *_i64(a,uint32(c)+24)=0
*_i32(a,uint32(c)+40)=179
cC=Fn4268(m,l0,c,2)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
if cC!=0{*_i32(a,uint32(l0)+48)=3187
b=0
goto a
}
*_i32(a,uint32(l0)+60)=2
cE= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cE)+8)=0
cF= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(cF)+144)=3
b=1
goto a
aD:b=1
goto a
aE:cJ= *_i32(a,uint32(q))
O=cJ+N<<2-4
P=N
bi:cK= *_i32(a,uint32(O))
if L!=cK{goto bj
}
*_i32(a,uint32(q)+8)=P-1
goto s
bk: *_i32(a,uint32(q)+8)=Q
goto s
bj:Q=P-1
if Q!=0{O=O-4
P=Q
goto bi
}
goto bk
t:e=e-1
S=S-4
goto aF
aG:a3= *_i32(a,uint32(l0)+8)
if a3!=0{goto bl
}
U=T
bm:cM= *_i32(a,uint32(U)+12)
if cM==2{a4=U
goto aH
}
*_i32(a,uint32(l0)+48)=3184
goto d
bl:U=a3
goto bm
aL:cR= *_i32(a,uint32(l0)+4)
cS= *_i32(a,uint32(cR)+128)
if cS==0{goto bn
}
*_i32(a,uint32(l0)+48)=3194
goto d
aI: *_i32(a,uint32(l0)+48)=3192
goto d
aR: *_i32(a,uint32(l0)+48)=3184
goto d
aK:if e==0{goto u
}
*_i32(a,uint32(l0)+48)=3191
goto d
aP:V= *_i32(a,uint32(l0)+24)
a6= *_i32(a,uint32(V)+8)
if a6==0{goto bo
}
cO= *_i32(a,uint32(V))
cP= *_i32(a,uint32(V)+12)
cQ= *_i32(a,uint32(cO+cP*(a6-1)))
*_i32(a,uint32(l0)+48)=cQ
goto d
aM: *_i32(a,uint32(l0)+48)=3190
goto d
aT: *_i32(a,uint32(l0)+48)=3189
goto d
aS: *_i32(a,uint32(l0)+48)=3188
goto d
aN: *_i32(a,uint32(l0)+48)=3187
goto d
aQ: *_i32(a,uint32(l0)+48)=3186
goto d
aO:if e==0{goto u
}
*_i32(a,uint32(l0)+48)=3185
goto d
bo: *_i32(a,uint32(l0)+48)=0
goto d
bn: *_i32(a,uint32(l0)+48)=3193
goto d
bp:Fn4265(m,l0,l1,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto b
}
bd=Fn4268(m,l0,l1,2)
a=m.M
c8=m.ExcPending
if c8!=0{goto b
}
if bd==0{goto bq
}
i=1
r= *_i32(a,uint32(l0)+16)
aa= *_i32(a,uint32(r)+8)
if aa!=0{goto br
}
B:dd=int32(*_u8(a,uint32(l1)+44))
if dd&2==0{b=i
goto a
}
ae= *_i32(a,uint32(l1)+40)
switch ae-18{case 0,5,14,22,37:b=i
goto a
case 1,2,3,4,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,23,24,25,26,27,28,29,30,31,32,33,34,35,36:goto f
default:}
be=ae-100
if 24<uint32(be){goto p
}
if int32(1)<<(uint(be)%32)&16810081==0{goto p
}
b=i
goto a
ay:h=a7
bs:a8= *_i32(a,uint32(h)+16)
if a8==0{goto g
}
cV= *_i32(a,uint32(a8)+28)
if cV!=35{goto g
}
cW= *_i32(a,uint32(h)+24)
if cW!=6{goto g
}
cX= *_i32(a,uint32(h)+20)
W=cX
X=8765464
Y=5
bt:cY=int32(*_u8(a,uint32(W)))
a9=int32(*_u8(a,uint32(cY)+uint32(_consts[16])))
cZ=int32(*_u8(a,uint32(X)))
ba=int32(*_u8(a,uint32(cZ)+uint32(_consts[16])))
if a9!=ba{goto bu
}
Z=1
if Y!=0{W=W+Z
X=X+Z
Y=Y-Z
goto bt
}
bu:if a9==ba{goto bp
}
g:bb= *_i32(a,uint32(h)+28)
if bb!=0{h=bb
goto bs
}
goto az
aA:c3= *_i32(a,uint32(l0)+60)
if c3==0{goto bv
}
bw:c4= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c4)+8)=0
c5= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(c5)+144)=3
b=1
goto a
bv: *_i32(a,uint32(l0)+60)=16
goto bw
bq: *_i32(a,uint32(l0)+60)=2
c9= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c9)+8)=0
da= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(da)+144)=3
b=1
goto a
br:db= *_i32(a,uint32(r))
ab=db+aa<<2-4
ac=aa
bx:dc= *_i32(a,uint32(ab))
if bd!=dc{goto by
}
*_i32(a,uint32(r)+8)=ac-1
goto B
bz: *_i32(a,uint32(r)+8)=ad
goto B
by:ad=ac-1
if ad!=0{ab=ab-4
ac=ad
goto bx
}
goto bz
bA:bj=ai
goto av
at:dg= *_i32(a,uint32(bf))
ah=dg+ag<<2-4
bg=1-ag
bB:ai= *_i32(a,uint32(ah))
dh= *_i32(a,uint32(ai)+4)
if dh!=181{goto bC
}
di= *_i32(a,uint32(ai)+12)
if di==2{goto bA
}
bC:bh=1
bi=bg+bh
if bi!=bh{ah=ah-4
bg=bi
goto bB
}
goto au
aw: *_i32(a,uint32(l0)+60)=2
dk= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(dk)+8)=0
dl= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(dl)+144)=3
b=1
goto a
ax:dm= *_i32(a,uint32(s))
al=dm+ak<<2-4
am=ak
bD:dn= *_i32(a,uint32(al))
if aj!=dn{goto bE
}
*_i32(a,uint32(s)+8)=am-1
goto q
bF: *_i32(a,uint32(s)+8)=an
goto q
bE:an=am-1
if an!=0{al=al-4
am=an
goto bD
}
goto bF
N:dt= *_i32(a,uint32(l0)+60)
if dt==0{goto bG
}
bH:du= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(du)+8)=0
dv= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(dv)+144)=3
b=1
goto a
bG: *_i32(a,uint32(l0)+60)=16
goto bH
}
func Fn4768(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var P,aN,b,g,aO,p,aP,v,aQ,aR,Q,R,aS,aT,q,aU int32
var w,aV,aW,S,aX,aY,T,aZ,x,U,a0,a1,y,V,W,a2 int32
var a3,z,a4,a5,a6,a7,a8,h,A,a9,ba,X,Y,bb,i,bc int32
var B,Z,bd,be,C,aa,ab,bf,bg,D,bh,bi,bj,bk,bl,c int32
var j,ac,k,ad,ae,bm,r,af,ag,ah,s,ai,aj,bn,l,bo int32
var bp,E,bq,br,ak,bs,bt,t,al,F,bu,am,an,ao,G,ap int32
var aq,ar,bv,bw,bx,as,by,bz,bA,bB,bC,bD,bE,at,bF,bG int32
var bH,bI,bJ,bK,H,bL,I,au,bM,n,bN,bO,bP,av,o,bQ int32
var aw,bR,u,bS,ax,bT,bU,ay,bV,bW,az,e,J,bX,bY,aA int32
var aB,bZ,aC,b0,b1,K,L,b2,aD,b3,aE,aF,aG,b4,b5,aH int32
var b6,N,b7,aI,b8,f,b9,ca,cb,cc,cd,ce,cf,O,cg,aJ int32
var aK,ch int32
var d,ci,cj,ck,cl,cm,cn,aL,co,cp,aM int64
P=0
d=0
aN=m.G0
b=aN-192
m.G0=b
*_i64(a,uint32(b)+104)=d
*_i64(a,uint32(b)+96)=d
*_i64(a,uint32(b)+88)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i32(a,uint32(b)+24)=P
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
g= *_i32(a,uint32(l0)+28)
if l2!=0{goto r
}
*_i32(a,uint32(b)+128)=0
if uint32(g-4)<=4294967292{goto s
}
w=l0+48
aV=int32(*_u8(a,uint32(l0)+56))
if aV==6{goto t
}
S=Fn11520(m,w,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if S!=0{T=S
goto j
}
Fn11503(m,9,1,0,4,w)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
b:m.G0=b+192
return
k:Fn11503(m,9,aK,0,4,aJ)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto b
d:ac= *_i32(a,uint32(l0)+16)
k=ac-16
ad= *_i32(a,uint32(k))
if ad==0{goto u
}
if ad!=0{}
r=ac-8
*_i64(a,uint32(r))=0
af= *_i32(a,uint32(c)+16)
if af==0{goto e
}
ag=250
ah= *_i32(a,uint32(k))
s=b+128
if ah==0{goto v
}
if s!=0{goto w
}
x:aj= *_i32(a,uint32(ah)+544)
if aj==0{goto y
}
bn=Fn1794(m,aj)
a=m.M
l=bn
h:bo= *_i32(a,uint32(b)+128)
if bo!=0{E=ag
goto l
}
if l==0{E=ag
goto l
}
bp=Fn37997(m,l)
a=m.M
E=250-bp
l:if uint32(E)<uint32(af){goto e
}
bq= *_i32(a,uint32(k))
ck=Fn36448(m,bq,18)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if ck==0{goto z
}
bv= *_i32(a,uint32(c)+16)
bw=Fn37982(m,c+20,10,bv)
a=m.M
if bw==0{goto f
}
e: *_i32(a,uint32(r))=33
*_i32(a,uint32(l1)+8)=2
goto b
m:A=l0- -64
a9=int32(*_u8(a,uint32(l0)+72))
if a9==6{goto A
}
X=2
Y=Fn11520(m,A,X)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if Y==0{aJ=A
aK=X
goto k
}
i=Y
B:if g==2{c=i
j=h
goto d
}
bc=int32(*_u8(a,uint32(l0)+88))
if bc==1{goto C
}
Z=l0+80
bd=Fn11608(m,Z,b+32,b+8,b+128)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{goto n
}
C= *_i32(a,uint32(b)+128)
if C!=0{goto D
}
aa=9
E:if C!=0{goto F
}
ab=13
G:Fn11503(m,aa,3,C,ab,Z)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
r: *_i32(a,uint32(b)+128)=0
if uint32(g-5)<=4294967292{goto H
}
v=l0+48
aQ=int32(*_u8(a,uint32(l0)+56))
if aQ==6{goto I
}
Q=1
R=Fn11520(m,v,Q)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if R!=0{h=R
goto m
}
aJ=v
aK=Q
goto k
H:Fn11502(m,2,4)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
p=0
Fn11503(m,1,p,p,p,p)
a=m.M
aP=m.ExcPending
if aP==0{goto b
}
a:return
I:aR= *_i32(a,uint32(v))
h=aR
goto m
s:Fn11502(m,1,3)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
q=0
Fn11503(m,1,q,q,q,q)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
j:if g==1{goto g
}
aZ=int32(*_u8(a,uint32(l0)+72))
if aZ==1{goto J
}
U=l0- -64
a0=Fn11608(m,U,b+32,b+8,b+128)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto o
}
y= *_i32(a,uint32(b)+128)
if y!=0{goto K
}
V=9
L:if y!=0{goto M
}
W=13
N:Fn11503(m,V,2,y,W,U)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
t:aW= *_i32(a,uint32(w))
T=aW
goto j
g:c=T
j=P
goto d
o:Fn11603(m,b+8)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if g!=3{goto g
}
z=l0+80
a4=int32(*_u8(a,uint32(l0)+88))
if a4==4{goto O
}
a5=Fn11526(m,z,b+80,3)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!=0{goto g
}
a7= *_i32(a,uint32(b)+128)
Fn11503(m,9,3,a7,0,z)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
J:x=0
*_i32(a,uint32(b)+8)=x
*_i32(a,uint32(b)+32)=x
*_i32(a,uint32(b)+128)=x
goto o
K:V=11
goto L
M:W=0
goto N
O:ci= *_i64(a,uint32(z))
*_i64(a,uint32(b)+80)=ci
goto g
A:ba= *_i32(a,uint32(A))
i=ba
goto B
n:Fn11603(m,b+8)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if g!=4{c=i
j=h
goto d
}
D=l0+96
bh=int32(*_u8(a,uint32(l0)+104))
if bh==4{goto P
}
bi=Fn11526(m,D,b+80,4)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{c=i
j=h
goto d
}
bk= *_i32(a,uint32(b)+128)
Fn11503(m,9,4,bk,0,D)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
C:B=0
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+32)=B
*_i32(a,uint32(b)+128)=B
goto n
D:aa=11
goto E
F:ab=0
goto G
P:cj= *_i64(a,uint32(D))
*_i64(a,uint32(b)+80)=cj
c=i
j=h
goto d
u:ae=0
Fn13876(m,ae,9058008,ae)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
f: *_i32(a,uint32(b)+108)=l1
bx=int32(*_u8(a,uint32(b)+80))
as=1
by=int32(uint32(bx)>>(uint(as)%32))&as
*_u8(a,uint32(b)+104)=uint8(by)
bz=Fn13254(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(b)+136)=775
*_i32(a,uint32(b)+128)=bz
bB=int32(*_u8(a,uint32(c)+4))
if bB&64==0{goto Q
}
R:Fn11570(m,b+128,c)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(b)+128)
at=0
Fn4769(m,b+88,bE,at,at)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn13803(m,b+128)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=int32(*_u8(a,uint32(b)+104))
bI=Fn4771(m,k,j,b+88,3550,bH,b+104)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn4772(m,b+88)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bI!=0{goto p
}
H= *_i32(a,uint32(r))
if H!=16{O=H
goto i
}
bL= *_i32(a,uint32(b)+32)
if bL==0{O=H
goto i
}
I=int32(*_u8(a,uint32(b)+104))
au= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+136)=au
bM= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+132)=bM
n= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+128)=n
if au&65280!=0{goto S
}
T: *_i32(a,uint32(b)+144)=c
bO=int32(*_u8(a,uint32(c)+4))
if bO&64!=0{goto U
}
bP= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bP+1
av=262
V: *_i32(a,uint32(b)+152)=av
o=Fn11437(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i64(a,uint32(o))=111669149697
aw=0
*_i32(a,uint32(o)+24)=aw
bR= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(o)+16)=bR
cm= *_i64(a,uint32(l1))
*_i64(a,uint32(o)+8)=cm
*_i32(a,uint32(b)+168)=778
*_i32(a,uint32(b)+160)=o
if I&1==aw{goto W
}
ax=3
X: *_i32(a,uint32(b)+68)=ax
*_i32(a,uint32(b)+60)=b+128
*_i32(a,uint32(b)+56)=b+112
bT=Fn12021(m,b+32,b+8)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT==0{goto Y
}
*_i64(a,uint32(n-8))=16
f=0
c:Fn13803(m,b+128)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn13803(m,b+144)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn13803(m,b+160)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if I&1==0{goto Z
}
q:Fn13803(m,b+112)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if f!=0{goto p
}
Fn13803(m,l1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
aa:l=ai
goto h
v:ai=0
if s==ai{goto aa
}
*_i32(a,uint32(s))=38
l=0
goto h
w: *_i32(a,uint32(s))=0
goto x
y:l=0
goto h
z:ak=c+20
bs= *_i32(a,uint32(k))
cl=Fn36448(m,bs,13)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
t= *_i32(a,uint32(c)+16)
if cl!=0{goto ab
}
if t==0{goto f
}
ao=t
G=ak
ac:ap=int32(*_i8(a,uint32(G)))
if ap==32{goto e
}
if 4294967291<=uint32(ap-14){goto e
}
aq=1
ar=ao-aq
if ar!=0{ao=ar
G=G+aq
goto ac
}
goto f
ad:al=t
F=ak
ae:bu=int32(*_i8(a,uint32(F)))
if 94<=uint32(bu-33){goto e
}
am=1
an=al-am
if an!=0{al=an
F=F+am
goto ae
}
goto f
ab:if t==0{goto f
}
goto ad
Q:bC= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bC+1
goto R
i:switch O{case 0,15,21,22,24,32:goto b
default:}
Fn13803(m,l1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:cf= *_i32(a,uint32(r))
O=cf
goto i
S:bN= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bN+1
goto T
U:av=6
goto V
W:u=Fn11437(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(u)+24)=0
*_i64(a,uint32(u))=111669149697
*_i32(a,uint32(u)+16)=1
*_i32(a,uint32(b)+184)=778
*_i32(a,uint32(b)+176)=u
ax=4
goto X
Y:ay=0
bV=Fn13668(m,b+112)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==0{f=ay
goto c
}
az=n-16
e= *_i32(a,uint32(b)+160)
J=e+8
if I&1!=0{goto af
}
aE= *_i32(a,uint32(b)+176)
aF=aE+8
aG=0
b4=int32(*_u8(a,uint32(aE)+16))
if b4==4{goto ag
}
cp=Fn13641(m,aF,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aM=cp
ah:aH=Fn4773(m,az,aG,aG,c,J,aM)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
N= *_i32(a,uint32(e)+8)
b7= *_i32(a,uint32(e)+12)
aI= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=aI
*_i32(a,uint32(l1)+4)=b7
*_i32(a,uint32(l1))=N
if aI&65280==0{f=aH
goto c
}
b8= *_i32(a,uint32(N))
*_i32(a,uint32(N))=b8+1
f=aH
goto c
af:bX=int32(*_u8(a,uint32(e)+16))
if bX!=7{f=ay
goto c
}
bY= *_i32(a,uint32(J))
aA=Fn13251(m,bY,8884994,5)
a=m.M
if aA!=0{goto ai
}
K=0
aj:L= *_i32(a,uint32(e)+8)
b2= *_i32(a,uint32(e)+12)
aD= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=aD
*_i32(a,uint32(l1)+4)=b2
*_i32(a,uint32(l1))=L
if aD&65280==0{f=K
goto c
}
b3= *_i32(a,uint32(L))
*_i32(a,uint32(L))=b3+1
f=K
goto c
ai:aB=0
bZ= *_i32(a,uint32(J))
aC=Fn13251(m,bZ,8603347,3)
a=m.M
if aC!=0{goto ak
}
aL=0
al:b0=Fn4773(m,az,aB,aB,c,aA,aL)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
K=b0
goto aj
ak:cn= *_i64(a,uint32(aC))
aL=cn
goto al
ag:co= *_i64(a,uint32(aF))
aM=co
goto ah
Z:Fn13803(m,b+176)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto q
goto q
}
func Fn6261(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,bC,e,bD,bE,c,bF,bG,bH,bI,bJ,bK,am,bL,b,G int32
var an,bM,H,bN,bO,ao,ap,bP,f,bQ,s,I,aq,ar,as,bR int32
var at,au,av,aw,ax,ay,az,bS,bT,d,o,aA,aB,aC,J,K int32
var aD,bU,aE,bV,aF,L,aG,N,bW,O,aH,aI,P,Q,aJ,bX int32
var aK,bY,aL,R,aM,S,bZ,aN,y,aO,T,U,aP,b0,aQ,b1 int32
var aR,V,aS,W,b2,aT,b3,b4,aU,aV,b5,aW,b6,b7,z,b8 int32
var b9,X,aX,aY,ca,cb,t,aZ,a0,a1,cc,Y,a2,u,cd,ce int32
var cf,cg,j,ch,a3,ci,a4,cj,a5,ck,a6,Z,aa,a7,cl,a8 int32
var cm,a9,ab,ba,ac,cn,co,cp,v,cq,cr,cs,ct,k,cu,bb int32
var cv,bc,cw,cx,cy,cz,bd,be,cA,bf,cB,cC,ad,ae,bg,cD int32
var bh,n,bi,cE,cF,A,bj,bk,cG,B,cH,cI,w,cJ,cK,cL int32
var cM,l,cN,bl,cO,bm,cP,bn,cQ,bo,cR,cS,cT,cU,cV,g int32
var h,cW,cX,af,p,C,cY,bp,cZ,bq,c0,c1,c2,br,ag,c3 int32
var c4,c5,c6,bs,c7,c8,c9,D,da,bt,bu,ah,q,ai,x,bv int32
var aj,bw,bx,E,F,by,bz,db,dc,dd,ak,de,df,r,dg,dh int32
var bA,di,al,dj,bB,dk int32
_,_=bG,c8
i=0
bC=m.G0
e=bC-16
m.G0=e
*_i32(a,uint32(e)+8)=i
bD=int32(*_u8(a,uint32(l0)+24))
if bD==8{goto z
}
A:bF= *(*int32)(unsafe.Add(a,_consts[17]))
bG=Fn11970(m,bF,8421528,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
B: *_i32(a,uint32(l1)+8)=2
b:m.G0=e+16
return
C:am=4
bL=m.G0
b=bL-32
m.G0=b
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
G= *_i32(a,uint32(l0)+28)
if uint32(G-am)<=4294967292{goto D
}
H=l0+48
bN=int32(*_u8(a,uint32(l0)+56))
if bN==6{goto E
}
ao=1
ap=Fn11520(m,H,ao)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if ap!=0{f=ap
goto j
}
at=ao
au=H
av=4
F:aw=9
ax=av
ay=at
az=au
G:Fn11503(m,aw,ay,0,ax,az)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
af= -1
k:m.G0=b+32
if af== -1{goto H
}
p= *_i32(a,uint32(e)+4)
C= *_i32(a,uint32(e))
cY=int32(*_u8(a,uint32(c)+148))
if cY&2!=0{goto I
}
c3=Fn6489(m,c,C,p)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if 0<=c3{goto l
}
Fn11415(m,C)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
J:bI=Fn6590(m,c)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if 0<=bI{goto C
}
Fn6055(m,c)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto B
z:bE= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(bE-8))
if c!=0{goto J
}
goto A
a:return
d:aA= *_i32(a,uint32(f)+16)
if aA==9{goto K
}
O=aA
L:if O==7{goto M
}
aN=O
N:if aN!=3{goto g
}
y=f+20
aO=9196094
if y==aO{goto O
}
T=y
U=aO
aP=3
P:b0=int32(*_u8(a,uint32(T)))
aQ=int32(*_u8(a,uint32(b0)+uint32(_consts[18])))
b1=int32(*_u8(a,uint32(U)))
aR=int32(*_u8(a,uint32(b1)+uint32(_consts[18])))
if aQ==aR{goto Q
}
W=aQ-aR
m:if W==0{goto R
}
ck= *_i32(a,uint32(f)+16)
if ck!=3{goto g
}
a6=9194927
if y==a6{goto S
}
Z=y
aa=a6
a7=3
T:cl=int32(*_u8(a,uint32(Z)))
a8=int32(*_u8(a,uint32(cl)+uint32(_consts[18])))
cm=int32(*_u8(a,uint32(aa)))
a9=int32(*_u8(a,uint32(cm)+uint32(_consts[18])))
if a8==a9{goto U
}
ac=a8-a9
n:if ac!=0{goto g
}
if o==0{goto o
}
if d==0{goto o
}
Fn6483(m,b+16,3,9283119,6)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn6484(m,b+16,9194927,3)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
cp=int32(*_u8(a,uint32(d)+8))
if cp==6{goto V
}
cs=Fn13655(m,d)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
k=cs
p:Fn6524(m,b+16,k)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
bb= *_i32(a,uint32(k)+4)
if bb&64!=0{goto h
}
cv= *_i32(a,uint32(k))
bc=cv-1
*_i32(a,uint32(k))=bc
if bc!=0{goto h
}
if bb&128!=0{goto W
}
Fn11415(m,k)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
h:Fn6524(m,b+16,o)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
X:g=0
h=4577
c: *_i32(a,uint32(e+8))=h
cW= *_i32(a,uint32(b)+20)
*_i32(a,uint32(e+am))=cW
cX= *_i32(a,uint32(b)+16)
*_i32(a,uint32(e))=cX
af=g
goto k
Y:bT= *_i32(a,uint32(I))
d=s
o=bT
goto d
D:an=1
Fn11502(m,an,3)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aw=an
ax=i
ay=i
az=i
goto G
j:if G==1{d=i
o=i
goto d
}
bQ=int32(*_u8(a,uint32(l0)+72))
if bQ!=1{goto Z
}
s=0
aa:if G!=3{d=s
o=i
goto d
}
I=l0+80
aq=int32(*_u8(a,uint32(l0)+88))
if aq==6{goto Y
}
if aq==1{d=s
o=i
goto d
}
ar=3
as=Fn11520(m,I,ar)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if as!=0{d=s
o=as
goto d
}
at=ar
au=I
av=5
goto F
E:bO= *_i32(a,uint32(H))
f=bO
goto j
Z:s=l0- -64
goto aa
q:g= -1
h=4916
goto c
r:Fn6483(m,b+16,1,9283119,6)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
Fn6524(m,b+16,f)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto X
K:aB=f+20
aC=9197581
if aB==aC{goto ab
}
J=aB
K=aC
aD=9
ac:bU=int32(*_u8(a,uint32(J)))
aE=int32(*_u8(a,uint32(bU)+uint32(_consts[18])))
bV=int32(*_u8(a,uint32(K)))
aF=int32(*_u8(a,uint32(bV)+uint32(_consts[18])))
if aE==aF{goto ad
}
N=aE-aF
s:if N==0{goto r
}
bW= *_i32(a,uint32(f)+16)
O=bW
goto L
ab:N=0
goto s
ae:N=0
goto s
ad:L=1
aG=aD-L
if aG!=0{J=J+L
K=K+L
aD=aG
goto ac
}
goto ae
af:bo=0
Fn10898(m,bo,2,8580511,bo)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS= *_i32(a,uint32(b)+16)
Fn11415(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
g= -1
h=ad
goto c
g: *_i32(a,uint32(b))=f+20
Fn10898(m,0,2,9566127,b)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
af= -1
goto k
M:aH=f+20
aI=9291627
if aH==aI{goto ag
}
P=aH
Q=aI
aJ=7
ah:bX=int32(*_u8(a,uint32(P)))
aK=int32(*_u8(a,uint32(bX)+uint32(_consts[18])))
bY=int32(*_u8(a,uint32(Q)))
aL=int32(*_u8(a,uint32(bY)+uint32(_consts[18])))
if aK==aL{goto ai
}
S=aK-aL
t:if S==0{goto r
}
bZ= *_i32(a,uint32(f)+16)
aN=bZ
goto N
ag:S=0
goto t
aj:S=0
goto t
ai:R=1
aM=aJ-R
if aM!=0{P=P+R
Q=Q+R
aJ=aM
goto ah
}
goto aj
O:W=0
goto m
ak:W=0
goto m
Q:V=1
aS=aP-V
if aS!=0{T=T+V
U=U+V
aP=aS
goto P
}
goto ak
R:if d==0{goto al
}
b2=int32(*_u8(a,uint32(d)+8))
switch b2-6{case 0:aW=2
goto u
case 1:goto am
default:}
al:aT=0
Fn10898(m,aT,2,9196046,aT)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto q
u:Fn6483(m,b+16,aW,9283119,6)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn6484(m,b+16,9196094,3)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
z= *_i32(a,uint32(d))
b8=int32(*_u8(a,uint32(d)+8))
if b8==6{goto an
}
X=0
aX=4916
aY= *_i32(a,uint32(z)+20)
if aY==X{g=X
h=aX
goto c
}
ca= *_i32(a,uint32(z)+8)
cb= *_i32(a,uint32(z)+16)
t=cb
aZ=aY
ao:a0=int32(*_u8(a,uint32(t+8)))
switch a0{case 0:goto e
default:Y=t
a2=a0
case 10:goto ap
}
aq:if a2&255==6{goto ar
}
cf=Fn13655(m,Y)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
j=cf
v:Fn6524(m,b+16,j)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
a3= *_i32(a,uint32(j)+4)
if a3&64!=0{goto e
}
ci= *_i32(a,uint32(j))
a4=ci-1
*_i32(a,uint32(j))=a4
if a4!=0{goto e
}
if a3&128!=0{goto as
}
Fn11415(m,j)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
e:a5=aZ-1
if a5!=0{t=t+(32-ca<<2&16)
aZ=a5
goto ao
}
g=X
h=aX
goto c
am:b4= *_i32(a,uint32(d))
aU= *_i32(a,uint32(b4)+24)
if aU!=0{aW=aU+1
goto u
}
aV=0
Fn10898(m,aV,2,9196005,aV)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto q
an:Fn6524(m,b+16,z)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
g=0
h=4916
goto c
ap:a1= *_i32(a,uint32(t))
cc=int32(*_u8(a,uint32(a1)+16))
Y=a1+8
a2=cc
goto aq
ar:u= *_i32(a,uint32(Y))
cd=int32(*_u8(a,uint32(u)+4))
if cd&64!=0{j=u
goto v
}
ce= *_i32(a,uint32(u))
*_i32(a,uint32(u))=ce+1
j=u
goto v
as:Fn38023(m,j)
a=m.M
goto e
S:ac=0
goto n
at:ac=0
goto n
U:ab=1
ba=a7-ab
if ba!=0{Z=Z+ab
aa=aa+ab
a7=ba
goto T
}
goto at
o:if d==0{goto w
}
cy=int32(*_u8(a,uint32(d)+8))
if cy!=7{goto w
}
cz= *_i32(a,uint32(d))
bd= *_i32(a,uint32(cz)+24)
if bd!=0{goto au
}
w:be=0
Fn10898(m,be,2,8580294,be)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
g= -1
h=4577
goto c
V:v= *_i32(a,uint32(d))
cq=int32(*_u8(a,uint32(v)+4))
if cq&64!=0{k=v
goto p
}
cr= *_i32(a,uint32(v))
*_i32(a,uint32(v))=cr+1
k=v
goto p
W:Fn38023(m,k)
a=m.M
goto h
au:bf=1
Fn6483(m,b+16,bd<<(uint(bf)%32)|bf,9283119,6)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Fn6484(m,b+16,9194927,3)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
ad=4577
ae= *_i32(a,uint32(d))
bg= *_i32(a,uint32(ae)+20)
if bg==0{goto av
}
cD= *_i32(a,uint32(ae)+16)
bh=0
n=cD
bi=bg
aw:cE=int32(*_u8(a,uint32(ae)+8))
if cE&4!=0{goto ax
}
cF= *_i32(a,uint32(n)+24)
A=cF
bj=n+32
ay:bk=int32(*_u8(a,uint32(n)+8))
if bk==0{goto f
}
if A==0{goto af
}
if bk==10{goto az
}
B=n
aA:Fn6524(m,b+16,A)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI=int32(*_u8(a,uint32(B)+8))
if cI==6{goto aB
}
cL=Fn13655(m,B)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
l=cL
x:Fn6524(m,b+16,l)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
bl= *_i32(a,uint32(l)+4)
if bl&64!=0{goto f
}
cO= *_i32(a,uint32(l))
bm=cO-1
*_i32(a,uint32(l))=bm
if bm!=0{goto f
}
if bl&128!=0{goto aC
}
Fn11415(m,l)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
f:bn=bi-1
if bn!=0{bh=A
n=bj
bi=bn
goto aw
}
g=0
h=ad
goto c
av:g=0
h=ad
goto c
ax:A=bh
bj=n+16
goto ay
az:cG= *_i32(a,uint32(n))
B=cG+8
goto aA
aB:w= *_i32(a,uint32(B))
cJ=int32(*_u8(a,uint32(w)+4))
if cJ&64!=0{l=w
goto x
}
cK= *_i32(a,uint32(w))
*_i32(a,uint32(w))=cK+1
l=w
goto x
aC:Fn38023(m,l)
a=m.M
goto f
H: *_i32(a,uint32(l1)+8)=2
goto b
l:Fn11415(m,C)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
bs=int32(*_u16(a,uint32(c)+148))
if bs==0{goto aD
}
if bs&2!=0{goto y
}
D=Fn6501(m,c,e+12)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if D!=0{goto aE
}
aF: *_i32(a,uint32(l1)+8)=2
goto b
I:bp= *_i32(a,uint32(c)+164)
if bp!=0{goto aG
}
aH:Fn13748(m,c+164,p)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1= *_i32(a,uint32(c)+164)
c2= *_i32(a,uint32(c)+168)
br=c1
ag=c2
aI:if p!=0{goto aJ
}
aK: *_i32(a,uint32(c)+168)=p+ag
goto l
aG:cZ= *_i32(a,uint32(c)+172)
bq= *_i32(a,uint32(c)+168)
if uint32(p)<uint32(cZ-bq){br=bp
ag=bq
goto aI
}
goto aH
aJ:base.MemoryCopy(m,br+ag,C,p)
goto aK
aD:c7= *_i32(a,uint32(e)+8)
c8=Fn6530(m,l0,l1,c,0,c7)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto b
y:dd= *_i32(a,uint32(e)+8)
ak=Fn6595(m,c)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
*_i32(a,uint32(ak)+8)=dd
*_i32(a,uint32(ak))=4613
df=int32(*_u8(a,uint32(c)+200))
*_u8(a,uint32(ak)+4)=uint8(df)
r= *_i32(a,uint32(l0)+16)
dg=int32(*_u8(a,uint32(l0)+24))
if dg!=10{goto aL
}
al= *_i32(a,uint32(r)+8)
dj= *_i32(a,uint32(r)+12)
bB= *_i32(a,uint32(r)+16)
*_i32(a,uint32(l1)+8)=bB
*_i32(a,uint32(l1)+4)=dj
*_i32(a,uint32(l1))=al
if bB&65280==0{goto b
}
dk= *_i32(a,uint32(al))
*_i32(a,uint32(al))=dk+1
goto b
aE:bt=9314852
bu=int32(*_u8(a,uint32(D)))
if bu==0{goto aM
}
ah=D+1
q=bt
ai=6
x=bu
aN:bv=int32(*_u8(a,uint32(q)))
if x!=bv{E=q
F=x
goto i
}
if bv==0{E=q
F=x
goto i
}
if ai==0{E=q
F=x
goto i
}
aj=1
bw=q+aj
bx=int32(*_u8(a,uint32(ah)))
if bx!=0{ah=ah+aj
q=bw
ai=ai-aj
x=bx
goto aN
}
E=bw
F=0
i:by=E
bz=F
aO:db=int32(*_u8(a,uint32(by)))
Fn11415(m,D)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if bz-db==0{goto y
}
goto aF
aM:by=bt
bz=0
goto aO
aL:dh= *_i32(a,uint32(l0)+20)
bA= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=bA
*_i32(a,uint32(l1)+4)=dh
*_i32(a,uint32(l1))=r
if bA&65280==0{goto b
}
di= *_i32(a,uint32(r))
*_i32(a,uint32(r))=di+1
goto b
}
func Fn8762(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var da,db,dc,f,e,dd,de,n,df,T,bf,bg,bh,U,V,bi int32
var dg,bj,dh,bk,W,bl,X,bm,di,Y,Z,bn,bo,aa,ab,bp int32
var dj,bq,dk,br,ac,bs,ad,bt,dl,ae,af,bu,bv,ag,ah,bw int32
var dm,bx,dn,by,ai,bz,aj,bA,do,ak,al,bB,bC,am,an,bD int32
var dp,bE,dq,bF,ao,bG,ap,bH,dr,aq,ar,bI,bJ,as,at,bK int32
var ds,bL,dt,bM,au,bN,av,bO,du,aw,ax,bP,bQ,ay,az,bR int32
var dv,bS,dw,bT,aA,bU,aB,bV,dx,aC,bW,bX,bY,aD,aE,bZ int32
var dy,b0,dz,b1,aF,b2,aG,dA,d,dB,b3,t,aH,aI,dC,b4 int32
var aJ,b5,B,C,b6,dD,dE,b7,aK,b8,aL,D,u,dF,dG,dH int32
var dI,dJ,dK,dL,E,dM,dN,aM,o,b9,dO,dP,dQ,dR,p,dS int32
var ca,dT,dU,cb,dV,dW,dX,dY,dZ,b,g,d0,d1,d2,q,cc int32
var d3,cd,d4,d5,d6,d7,d8,F,ce,aN,v,cf,cg,G,ch,ci int32
var aO,H,I,cj,i,w,ck,cl,cm,cn,h,x,co,cp,cq,J int32
var y,cr,cs,ct,cu,d9,ea,K,eb,cv,k,aP,ec,cw,cx,cy int32
var aQ,aR,cz,ed,cA,ee,cB,aS,cC,aT,ef,L,eg,eh,r,ei int32
var N,ej,ek,cD,c,O,cE,aU,cF,aV,aW,el,em,cG,cH,en int32
var aX,aY,eo,cI,aZ,cJ,P,Q,cK,ep,eq,cL,a0,cM,a1,R int32
var z,er,es,A,cN,et,eu,ev,ew,cO,j,cP,ex,ey,ez,eA int32
var S,eB,eC,a2,eD,a3,eE,eF,a4,cQ,l,eG,cR,cS,cT,a5 int32
var a6,cU,eH,cV,eI,cW,a7,cX,a8,eJ,eK,cY,eL,cZ,eM,c0 int32
var a9,c1,eN,eO,s,c2,eP,c3,eQ,eR,ba,c4,eS,eT,eU,eV int32
var bb,eW,bc,c5,c6,eX,c7 int32
var c8,eY,eZ,bd,e0,c9,e1,e2,be,e3 int64
_,_,_,_,_,_=dM,d1,eg,eB,eY,e1
da=m.G0
db=m.G4
if da-db<65536{goto G
}
dc=m.G0
f=dc-48
m.G0=f
if l0==0{goto b
}
e= *_i32(a,uint32(l4))
dd= *_i32(a,uint32(e))
de= *_i32(a,uint32(dd)+4)
n=de&128
switch l3-1{case 0:goto H
case 1:goto I
default:}
b:m.G0=f+48
return
G:base.Wasm_trap_unreachable()
for{}
g:eb= *(*int32)(unsafe.Add(a,_consts[19]))
cv= *_i32(a,uint32(eb)+264)
k= *_i32(a,uint32(cv)+16)
aP= *_i32(a,uint32(l0))
ec= *_i32(a,uint32(aP)+16)
if k==ec{goto J
}
L=aP
K:eg=base.B2i32(n!=0)
eh=m.G0
r=eh-16
m.G0=r
ei= *_i32(a,uint32(L)+16)
N=(ei+28)& -8
if 32769<=uint32(N){goto L
}
cD=r-(N+15)&-16
m.G0=cD
c=cD
M: *_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
O= *_i32(a,uint32(L)+16)
*_i32(a,uint32(c)+16)=O
cE=20
aU=c+cE
cF=L+cE
if O!=0{goto N
}
O:en=0
*_u8(a,uint32(aU+O))=uint8(en)
aX=l4+16
c9= *_i64(a,uint32(c)+8)
if c9==0{goto P
}
be=c9
Q:aY= *_i32(a,uint32(aX)+16)
eo= *_i32(a,uint32(aX)+12)
cI= *_i32(a,uint32(aY+(eo|base.I32_wrap_i64(be))<<2))
if cI== -1{goto R
}
aZ=cI+aY
cJ= *_i32(a,uint32(aZ)+24)
if cJ==c{a1=aZ
goto n
}
P=aZ
Q=cJ
S:e3= *_i64(a,uint32(P)+16)
if e3!=be{goto h
}
if Q==0{goto h
}
cK= *_i32(a,uint32(Q)+16)
ep= *_i32(a,uint32(c)+16)
if cK!=ep{goto h
}
eq=Fn37983(m,Q+20,c+20,cK)
a=m.M
if eq==0{a1=P
goto n
}
h:cL= *_i32(a,uint32(P)+12)
if cL== -1{goto T
}
a0=cL+aY
cM= *_i32(a,uint32(a0)+24)
if cM!=c{P=a0
Q=cM
goto S
}
a1=a0
n:R=a1
o:if R!=0{goto U
}
A= *_i32(a,uint32(c)+16)
cN=(A+28)& -8
if n!=0{goto V
}
ev=Fn11462(m,cN)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
cO=22
j=ev
W: *_i32(a,uint32(j)+16)=A
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+4)=cO
*_i32(a,uint32(j))=1
cP=j+20
if A!=0{goto X
}
Y:ex=0
*_u8(a,uint32(cP+A))=uint8(ex)
if n!=0{goto Z
}
S=j
aa: *_i32(a,uint32(r)+8)=13
*_i32(a,uint32(r))=S
eB=Fn13285(m,aX,S,r)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
a2=S
p:if 32769<=uint32(N){goto ab
}
ac:m.G0=r+16
a3= *_i32(a,uint32(e)+8)
eE= *_i32(a,uint32(e)+12)
if a3==eE{goto ad
}
eF= *_i32(a,uint32(e)+4)
bc=a3
c5=eF
ae:c6=bc+1
*_i32(a,uint32(e)+8)=c6
eX= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(eX)+12)=c6
c7=c5+bc<<3
*_i32(a,uint32(c7)+4)=K
*_i32(a,uint32(c7))=a2
goto b
c:ea= *(*int32)(unsafe.Add(a,_consts[20]))
K=ea
goto g
i:d9= *(*int32)(unsafe.Add(a,_consts[21]))
K=d9
goto g
I:o= *_i32(a,uint32(l0))
b9= *_i32(a,uint32(o)+16)
if 65536<=uint32(b9){goto af
}
if n!=0{goto ag
}
dY=Fn11437(m)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
b=o
g=dY
ah: *_i32(a,uint32(l4)+4)=g
d0= *_i32(a,uint32(e))
*_i32(a,uint32(f)+40)=13
*_i32(a,uint32(f)+32)=g
d1=Fn13286(m,d0,b,f+32)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
q= *_i32(a,uint32(l4)+8)
if q==0{goto d
}
cc= *_i32(a,uint32(q)+4)
if cc&64!=0{goto d
}
d3= *_i32(a,uint32(q))
cd=d3-1
*_i32(a,uint32(q))=cd
if cd!=0{goto d
}
if cc&128!=0{goto ai
}
Fn11415(m,q)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d:d5=int32(*_u8(a,uint32(b)+4))
if d5&64==0{goto aj
}
ak: *_i32(a,uint32(l4)+8)=b
d7=int32(*_u8(a,uint32(b)+4))
if d7&64==0{goto al
}
am: *_i32(a,uint32(g))=b
F=0
*_i32(a,uint32(g)+4)=F
ce= *_i32(a,uint32(e)+8)
*_i32(a,uint32(g)+12)=ce
*_i32(a,uint32(g)+8)=ce
aN= *_i32(a,uint32(b)+16)
if aN!=0{goto an
}
aO=F
ao: *_u8(a,uint32(g)+31)=uint8(aO)
H=aO&255
I=F
ap:cj=g+16+I<<1
i= *_i32(a,uint32(b)+16)
if uint32(i)<=uint32(H){h=H
goto q
}
w=H
aq:ck=b+w
cl=int32(*_u8(a,uint32(ck+20)))
if cl==42{goto e
}
if cl==63{goto e
}
if uint32(i)<=uint32(w+1){goto e
}
cm=int32(*_u8(a,uint32(ck+21)))
if cm==63{goto e
}
if cm!=42{h=w
goto q
}
e:cn=w+1
if i!=cn{w=cn
goto aq
}
*_u16(a,uint32(cj))=uint16(i)
cq=i
ar:J=cq
y=i
j:cr=255
cs=y-J&65535
if uint32(cr)<=uint32(cs){goto as
}
ct=cs
at: *_u8(a,uint32(I+(g+26)))=uint8(ct)
cu=I+1
if cu!=5{H=y
I=cu
goto ap
}
goto b
H:if l1==0{goto b
}
df= *_i32(a,uint32(l4)+4)
if df==0{goto b
}
T= *_i32(a,uint32(l1))
bf= *_i32(a,uint32(T)+16)
if bf==2{goto au
}
Y=bf
Z=T
av:if Y==3{goto aw
}
ae=Y
af=Z
ax:if ae==4{goto ay
}
ak=ae
al=af
az:if ak==2{goto aA
}
aq=ak
ar=al
aB:if aq==3{goto aC
}
aw=aq
ax=ar
aD:if aw==4{goto aE
}
aC=ax
bW=aw
aF:if bW==5{goto aG
}
d=aC
aH:dB=m.G0
b3=16
t=dB-b3
m.G0=t
aH=l4+b3
c8= *_i64(a,uint32(d)+8)
if c8==0{goto aI
}
bd=c8
aJ:aI= *_i32(a,uint32(aH)+16)
dC= *_i32(a,uint32(aH)+12)
b4= *_i32(a,uint32(aI+(dC|base.I32_wrap_i64(bd))<<2))
if b4== -1{goto aK
}
aJ=b4+aI
b5= *_i32(a,uint32(aJ)+24)
if b5==d{aL=aJ
goto r
}
B=aJ
C=b5
aL:e0= *_i64(a,uint32(B)+16)
if e0!=bd{goto k
}
if C==0{goto k
}
b6= *_i32(a,uint32(C)+16)
dD= *_i32(a,uint32(d)+16)
if b6!=dD{goto k
}
dE=Fn37983(m,C+20,d+20,b6)
a=m.M
if dE==0{aL=B
goto r
}
k:b7= *_i32(a,uint32(B)+12)
if b7== -1{goto aM
}
aK=b7+aI
b8= *_i32(a,uint32(aK)+24)
if b8!=d{B=aK
C=b8
goto aL
}
aL=aK
r:D=aL
s:if D!=0{goto aN
}
dH=int32(*_u8(a,uint32(d)+4))
if dH&64==0{goto aO
}
aP:if n!=0{goto aQ
}
E=d
aR: *_i32(a,uint32(t)+8)=13
*_i32(a,uint32(t))=E
dM=Fn13285(m,aH,E,t)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
aM=E
t:m.G0=t+16
K=aM
goto g
au:bg=T+20
bh=8746113
if bg==bh{goto aS
}
U=bg
V=bh
bi=2
aT:dg=int32(*_u8(a,uint32(U)))
bj=int32(*_u8(a,uint32(dg)+uint32(_consts[18])))
dh=int32(*_u8(a,uint32(V)))
bk=int32(*_u8(a,uint32(dh)+uint32(_consts[18])))
if bj==bk{goto aU
}
X=bj-bk
u:if X==0{goto i
}
bm= *_i32(a,uint32(l1))
di= *_i32(a,uint32(bm)+16)
Y=di
Z=bm
goto av
aS:X=0
goto u
aV:X=0
goto u
aU:W=1
bl=bi-W
if bl!=0{U=U+W
V=V+W
bi=bl
goto aT
}
goto aV
aw:bn=Z+20
bo=8578816
if bn==bo{goto aW
}
aa=bn
ab=bo
bp=3
aX:dj=int32(*_u8(a,uint32(aa)))
bq=int32(*_u8(a,uint32(dj)+uint32(_consts[18])))
dk=int32(*_u8(a,uint32(ab)))
br=int32(*_u8(a,uint32(dk)+uint32(_consts[18])))
if bq==br{goto aY
}
ad=bq-br
v:if ad==0{goto i
}
bt= *_i32(a,uint32(l1))
dl= *_i32(a,uint32(bt)+16)
ae=dl
af=bt
goto ax
aW:ad=0
goto v
aZ:ad=0
goto v
aY:ac=1
bs=bp-ac
if bs!=0{aa=aa+ac
ab=ab+ac
bp=bs
goto aX
}
goto aZ
ay:bu=af+20
bv=8879606
if bu==bv{goto a0
}
ag=bu
ah=bv
bw=4
a1:dm=int32(*_u8(a,uint32(ag)))
bx=int32(*_u8(a,uint32(dm)+uint32(_consts[18])))
dn=int32(*_u8(a,uint32(ah)))
by=int32(*_u8(a,uint32(dn)+uint32(_consts[18])))
if bx==by{goto a2
}
aj=bx-by
w:if aj==0{goto i
}
bA= *_i32(a,uint32(l1))
do= *_i32(a,uint32(bA)+16)
ak=do
al=bA
goto az
a0:aj=0
goto w
a3:aj=0
goto w
a2:ai=1
bz=bw-ai
if bz!=0{ag=ag+ai
ah=ah+ai
bw=bz
goto a1
}
goto a3
aA:bB=al+20
bC=8699616
if bB==bC{goto a4
}
am=bB
an=bC
bD=2
a5:dp=int32(*_u8(a,uint32(am)))
bE=int32(*_u8(a,uint32(dp)+uint32(_consts[18])))
dq=int32(*_u8(a,uint32(an)))
bF=int32(*_u8(a,uint32(dq)+uint32(_consts[18])))
if bE==bF{goto a6
}
ap=bE-bF
x:if ap==0{goto c
}
bH= *_i32(a,uint32(l1))
dr= *_i32(a,uint32(bH)+16)
aq=dr
ar=bH
goto aB
a4:ap=0
goto x
a7:ap=0
goto x
a6:ao=1
bG=bD-ao
if bG!=0{am=am+ao
an=an+ao
bD=bG
goto a5
}
goto a7
aC:bI=ar+20
bJ=8866974
if bI==bJ{goto a8
}
as=bI
at=bJ
bK=3
a9:ds=int32(*_u8(a,uint32(as)))
bL=int32(*_u8(a,uint32(ds)+uint32(_consts[18])))
dt=int32(*_u8(a,uint32(at)))
bM=int32(*_u8(a,uint32(dt)+uint32(_consts[18])))
if bL==bM{goto ba
}
av=bL-bM
y:if av==0{goto c
}
bO= *_i32(a,uint32(l1))
du= *_i32(a,uint32(bO)+16)
aw=du
ax=bO
goto aD
a8:av=0
goto y
bb:av=0
goto y
ba:au=1
bN=bK-au
if bN!=0{as=as+au
at=at+au
bK=bN
goto a9
}
goto bb
aE:bP=ax+20
bQ=8926596
if bP==bQ{goto bc
}
ay=bP
az=bQ
bR=4
bd:dv=int32(*_u8(a,uint32(ay)))
bS=int32(*_u8(a,uint32(dv)+uint32(_consts[18])))
dw=int32(*_u8(a,uint32(az)))
bT=int32(*_u8(a,uint32(dw)+uint32(_consts[18])))
if bS==bT{goto be
}
aB=bS-bT
z:if aB==0{goto c
}
bV= *_i32(a,uint32(l1))
dx= *_i32(a,uint32(bV)+16)
aC=bV
bW=dx
goto aF
bc:aB=0
goto z
bf:aB=0
goto z
be:aA=1
bU=bR-aA
if bU!=0{ay=ay+aA
az=az+aA
bR=bU
goto bd
}
goto bf
aG:bX=aC+20
bY=8905609
if bX==bY{goto bg
}
aD=bX
aE=bY
bZ=5
bh:dy=int32(*_u8(a,uint32(aD)))
b0=int32(*_u8(a,uint32(dy)+uint32(_consts[18])))
dz=int32(*_u8(a,uint32(aE)))
b1=int32(*_u8(a,uint32(dz)+uint32(_consts[18])))
if b0==b1{goto bi
}
aG=b0-b1
A:if aG==0{goto c
}
dA= *_i32(a,uint32(l1))
d=dA
goto aH
bg:aG=0
goto A
bj:aG=0
goto A
bi:aF=1
b2=bZ-aF
if b2!=0{aD=aD+aF
aE=aE+aF
bZ=b2
goto bh
}
goto bj
aI:eY=Fn13772(m,d)
a=m.M
eZ= *_i64(a,uint32(d)+8)
bd=eZ
goto aJ
aK:D=0
goto s
aM:D=0
goto s
aN:u= *_i32(a,uint32(D))
dF=int32(*_u8(a,uint32(u)+4))
if dF&64!=0{aM=u
goto t
}
dG= *_i32(a,uint32(u))
*_i32(a,uint32(u))=dG+1
aM=u
goto t
aO:dI= *_i32(a,uint32(d))
*_i32(a,uint32(d))=dI+1
goto aP
aQ:dJ= *(*int32)(unsafe.Add(a,_consts[22]))
dK=m.T0[dJ].(func(*base.Module,int32)int32)(m,d)
a=m.M
dL=m.ExcPending
if dL==0{E=dK
goto aR
}
a:return
af: *_i32(a,uint32(f)+16)=b9
Fn10898(m,0,2,8996623,f+16)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto b
ag:dP= *(*int32)(unsafe.Add(a,_consts[22]))
dQ=int32(*_u8(a,uint32(o)+4))
if dQ&64==0{goto bk
}
bl:p=m.T0[dP].(func(*base.Module,int32)int32)(m,o)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
ca= *_i32(a,uint32(p)+4)
if ca&64!=0{goto bm
}
dU= *_i32(a,uint32(p))
cb=dU-1
*_i32(a,uint32(p))=cb
if cb!=0{goto l
}
if ca&128!=0{goto bn
}
Fn11415(m,p)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
l:dW=Fn11413(m,32)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
b=p
g=dW
goto ah
bk:dR= *_i32(a,uint32(o))
*_i32(a,uint32(o))=dR+1
goto bl
bm:dT=0
*_u8(a,uint32(l0)+9)=uint8(dT)
goto l
bn:Fn38023(m,p)
a=m.M
goto l
ai:Fn38023(m,q)
a=m.M
goto d
aj:d6= *_i32(a,uint32(b))
*_i32(a,uint32(b))=d6+1
goto ak
al:d8= *_i32(a,uint32(b))
*_i32(a,uint32(b))=d8+1
goto am
an:v=F
bo:cf=int32(*_u8(a,uint32(v+(b+20))))
if cf==42{G=v
goto B
}
if cf==63{G=v
goto B
}
cg=v+1
if aN!=cg{v=cg
goto bo
}
G=aN
B:ch=255
if uint32(ch)<=uint32(G){goto bp
}
ci=G
bq:aO=ci
goto ao
bp:ci=ch
goto bq
q: *_u16(a,uint32(cj))=uint16(h)
if uint32(i)<=uint32(h){J=h
y=h
goto j
}
x=h
br:co=int32(*_u8(a,uint32(x+(b+20))))
if co==42{J=h
y=x
goto j
}
if co==63{J=h
y=x
goto j
}
cp=x+1
if i!=cp{x=cp
goto br
}
cq=h
goto ar
as:ct=cr
goto at
ad:ba=a3<<1
*_i32(a,uint32(e)+12)=ba
c4= *_i32(a,uint32(e)+4)
if n!=0{goto bs
}
eU=Fn11467(m,c4,8,ba,0)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
bb=eU
bt: *_i32(a,uint32(e)+4)=bb
eW= *_i32(a,uint32(e)+8)
bc=eW
c5=bb
goto ae
bu:a4= *_i32(a,uint32(l4)+8)
if a4==0{goto m
}
cQ= *_i32(a,uint32(l1))
l= *_i32(a,uint32(cQ)+16)
eG= *_i32(a,uint32(a4)+16)
if l!=eG{goto m
}
cR=20
cS=a4+cR
cT=cQ+cR
if cS==cT{goto bv
}
if l==0{goto C
}
a5=cS
a6=cT
cU=l
bw:eH=int32(*_u8(a,uint32(a5)))
cV=int32(*_u8(a,uint32(eH)+uint32(_consts[18])))
eI=int32(*_u8(a,uint32(a6)))
cW=int32(*_u8(a,uint32(eI)+uint32(_consts[18])))
if cV==cW{goto bx
}
a8=cV-cW
D:if a8!=0{goto m
}
eJ= *_i32(a,uint32(l4)+8)
eK= *(*int32)(unsafe.Add(a,_consts[23]))
cY=Fn13251(m,eK,8695741,8)
a=m.M
if cY!=0{goto by
}
a9=0
bz:if a9!=0{goto bA
}
c1=0
bB: *_i32(a,uint32(f)+4)=c1
*_i32(a,uint32(f))=eJ
Fn13870(m,16,9522463,f)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
goto b
J:cw=20
cx=aP+cw
cy=cv+cw
if cx==cy{goto bC
}
if k==0{goto E
}
aQ=cx
aR=cy
cz=k
bD:ed=int32(*_u8(a,uint32(aQ)))
cA=int32(*_u8(a,uint32(ed)+uint32(_consts[18])))
ee=int32(*_u8(a,uint32(aR)))
cB=int32(*_u8(a,uint32(ee)+uint32(_consts[18])))
if cA==cB{goto bE
}
aT=cA-cB
F:if aT==0{goto bu
}
ef= *_i32(a,uint32(l0))
L=ef
goto K
bC:aT=0
goto F
E:aT=base.B2i32(uint32(k)<uint32(k))-base.B2i32(uint32(k)<uint32(k))
goto F
bE:aS=1
cC=cz-aS
if cC!=0{aQ=aQ+aS
aR=aR+aS
cz=cC
goto bD
}
goto E
L:ej=Fn11462(m,N)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
c=ej
goto M
N:aV=cF
aW=aU
bF:el=int32(*_u8(a,uint32(aV)))
em=int32(*_u8(a,uint32(el)+uint32(_consts[18])))
*_u8(a,uint32(aW))=uint8(em)
cG=1
cH=aV+cG
if uint32(cH)<uint32(cF+O){aV=cH
aW=aW+cG
goto bF
}
goto O
P:e1=Fn13772(m,c)
a=m.M
e2= *_i64(a,uint32(c)+8)
be=e2
goto Q
R:R=0
goto o
T:R=0
goto o
U:z= *_i32(a,uint32(R))
er=int32(*_u8(a,uint32(z)+4))
if er&64!=0{a2=z
goto p
}
es= *_i32(a,uint32(z))
*_i32(a,uint32(z))=es+1
a2=z
goto p
V:et=Fn11413(m,cN)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
cO=150
j=et
goto W
X:base.MemoryCopy(m,cP,aU,A)
goto Y
Z:ey= *(*int32)(unsafe.Add(a,_consts[22]))
ez=m.T0[ey].(func(*base.Module,int32)int32)(m,j)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
S=ez
goto aa
ab:Fn11415(m,c)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
goto ac
m:eO= *_i32(a,uint32(l4)+4)
s= *_i32(a,uint32(eO)+4)
if s==0{goto f
}
c2= *_i32(a,uint32(s)+4)
if c2&64!=0{goto f
}
eP= *_i32(a,uint32(s))
c3=eP-1
*_i32(a,uint32(s))=c3
if c3!=0{goto f
}
if c2&128!=0{goto bG
}
Fn11415(m,s)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
f:eR= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(eR)+4)=K
goto b
bv:a8=0
goto D
C:a8=base.B2i32(uint32(l)<uint32(l))-base.B2i32(uint32(l)<uint32(l))
goto D
bx:a7=1
cX=cU-a7
if cX!=0{a5=a5+a7
a6=a6+a7
cU=cX
goto bw
}
goto C
by:eL= *_i32(a,uint32(cY))
cZ= *_i32(a,uint32(eL+20))
eM= *(*int32)(unsafe.Add(a,_consts[20]))
if cZ!=0{goto bH
}
c0=eM
bI:a9=c0
goto bz
bH:c0=cZ
goto bI
bA:c1=a9+20
goto bB
bG:Fn38023(m,s)
a=m.M
goto f
bs:eS=Fn11468(m,c4,8,ba,0)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
bb=eS
goto bt
}
func Fn9081(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bn,b,bo,ak,bp,al,bq,am,F,e,an,br,ao,bs,ap,bt int32
var aq,g,ar,bu,as,G,at,H,I,bv,au,bw,l,av,aw,ax int32
var t,J,bx,ay,u,by,bz,bA,bB,bC,az,bD,bE,K,v,aA int32
var bF,bG,aB,bH,aC,bI,L,w,bJ,bK,aD,bL,N,bM,bN,bO int32
var bP,bQ,aE,bR,n,bS,x,bT,bU,bV,bW,bX,aF,O,bY,bZ int32
var b0,b1,b2,aG,b3,b4,b5,b6,b7,b8,o,b9,ca,aH,h,cb int32
var aI,P,aJ,Q,R,cc,aK,cd,p,S,ce,aL,j,cf,cg,ch int32
var ci,cj,ck,cl,cm,T,cn,co,aM,cp,f,q,r,aN,U,cq int32
var aO,aP,aQ,k,aR,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB int32
var c,cC,aS,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP int32
var s,y,z,V,W,A,cQ,cR,X,cS,cT,B,Y,Z,aT,aU int32
var cU,cV,C,cW,cX,aa,cY,ab,i,ac,aV,ad,cZ,aW,aX,ae int32
var af,aY,aZ,a0,c0,c1,c2,c3,c4,c5,c6,c7,D,c8,ag,a1 int32
var a2,a3,a4,c9,da,db,a5,dc,E,a6,a7,ah,dd,a8,a9,ba int32
var bb,bc,bd,be,de,df,bf,dg,bg,bh,bi,dh,bj,di,ai,dj int32
var aj,dk,d,bk,dl int32
var bl,bm,dm,dn,do,dp,dq int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bF,bS,bZ,b1,ci,cl,cv,cE,cG,cI,cK,cM,cW,cZ,c1,c4
_=c6
bn=m.G0
b=bn-272
m.G0=b
bo= *(*int32)(unsafe.Add(a,_consts[23]))
ak=Fn13251(m,bo,8827156,13)
a=m.M
if ak!=0{goto x
}
F=0
y:if F!=0{goto z
}
e=0
A:an=0
*_i32(a,uint32(b)+268)=an
br= *(*int32)(unsafe.Add(a,_consts[23]))
ao=Fn13251(m,br,8836867,8)
a=m.M
if ao==an{goto B
}
bs= *_i32(a,uint32(ao))
ap= *_i32(a,uint32(20+bs))
bt= *(*int32)(unsafe.Add(a,_consts[20]))
if ap!=0{goto C
}
aq=bt
D:g=aq
E:ar=0
*_i32(a,uint32(b)+264)=ar
if g==ar{goto n
}
bu= *_i32(a,uint32(g)+16)
if bu==0{goto n
}
as= *(*int32)(unsafe.Add(a,_consts[24]))
if as!=0{l=as
goto f
}
G=0
at= *(*int32)(unsafe.Add(a,_consts[25]))
if at==G{l=G
goto f
}
H=at
F:I= *_i32(a,uint32(H)+12)
if I!=0{goto G
}
H:au= *_i32(a,uint32(H)+32)
if au!=0{H=au
goto F
}
l=G
f:if l!=0{goto I
}
av=9160371
J:aw=0
bl= *(*int64)(unsafe.Add(a,_consts[26]))
if bl== -1{goto K
}
v=base.I32_wrap_i64(bl)
g: *_i32(a,uint32(b+240))=l1
if l3!=0{goto L
}
aA=9844351
M: *_i32(a,uint32(b)+236)=aA
*_i32(a,uint32(b)+232)=l0
*_i32(a,uint32(b)+228)=v
*_i32(a,uint32(b)+224)=av
bF=Fn13850(m,b+260,0,8622113,b+224)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if l3==0{goto o
}
aB= *_i32(a,uint32(b)+260)
bH=Fn37992(m,aB,9836296)
a=m.M
aC=bH+aB
bI=int32(*_u8(a,uint32(aC)))
if bI!=0{goto N
}
L=0
O:if L==0{goto o
}
w=L
P:bJ=32
*_u8(a,uint32(w))=uint8(bJ)
bK=Fn37992(m,w,9836296)
a=m.M
aD=bK+w
bL=int32(*_u8(a,uint32(aD)))
if bL!=0{goto Q
}
N=0
R:if N!=0{w=N
goto P
}
o:bM= *_i32(a,uint32(g)+16)
if bM!=6{goto p
}
bN= *_i32(a,uint32(g)+20)
bO=int32(*_u16(a,uint32(g+24)))
if bN^1819507059|(bO^26479)!=0{goto p
}
bP= *_i32(a,uint32(b)+260)
*_i32(a,uint32(b)+192)=bP
Fn11028(m,b+192)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
S:b6= *_i32(a,uint32(b)+260)
Fn11415(m,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
n:b8= *(*int32)(unsafe.Add(a,_consts[27]))
if b8!=0{goto h
}
o= *(*int32)(unsafe.Add(a,_consts[28]))
if o!=0{goto T
}
U:ca=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if ca!=0{goto V
}
aH=9836296
W:h=aH
X:cb=int32(*(*uint8)(unsafe.Add(a,_consts[30])))
if cb!=1{f=l3
goto i
}
aI= *(*int32)(unsafe.Add(a,_consts[24]))
if aI!=0{p=aI
goto j
}
P=0
aJ= *(*int32)(unsafe.Add(a,_consts[25]))
if aJ==P{p=P
goto j
}
Q=aJ
Y:R= *_i32(a,uint32(Q)+12)
if R!=0{goto Z
}
aa:aK= *_i32(a,uint32(Q)+32)
if aK!=0{Q=aK
goto Y
}
p=P
j:if p!=0{goto ab
}
S=9160371
ac:ce=Fn37997(m,S)
a=m.M
aL=0
j=Fn9274(m,S,ce,aL,aL)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if l3==0{goto q
}
cg=int32(*_u8(a,uint32(l3)))
if cg==0{goto q
}
dp=Fn9149(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(b+176))=l3
*_i32(a,uint32(b)+172)=h
*_i64(a,uint32(b)+160)=dp
*_i32(a,uint32(b)+168)=j+20
ci=Fn13850(m,b+264,0,8605891,b+160)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ad:T= *_i32(a,uint32(b)+264)
cn=int32(*_u8(a,uint32(j)+4))
if cn&64!=0{f=T
goto i
}
co= *_i32(a,uint32(j))
aM=co-1
*_i32(a,uint32(j))=aM
if aM!=0{f=T
goto i
}
Fn11415(m,j)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
f=T
i:if f==0{goto k
}
q=int32(*_i8(a,uint32(f)))
if q==0{goto k
}
if q<33{goto c
}
if q==58{goto c
}
if q&255==127{goto c
}
r=f
aN=q
ae:switch aN&255{case 0:goto k
default:k=1
case 10:goto af
case 13:goto ag
}
d:aR=r+k
cr=int32(*_u8(a,uint32(aR)))
r=aR
aN=cr
goto ae
x:bp= *_i32(a,uint32(ak))
al= *_i32(a,uint32(bp+20))
bq= *(*int32)(unsafe.Add(a,_consts[20]))
if al!=0{goto ah
}
am=bq
ai:F=am
goto y
ah:am=al
goto ai
z:e=F+20
goto A
B:g=0
goto E
C:aq=ap
goto D
aj:bw= *_i32(a,uint32(I)+104)
l=bw
goto f
G:bv=int32(*_u8(a,uint32(I)))
if bv!=1{goto aj
}
goto H
I:av=l+20
goto J
K:ax= *(*int32)(unsafe.Add(a,_consts[25]))
if ax==0{K=aw
goto r
}
t=ax
ak:J= *_i32(a,uint32(t)+12)
if J!=0{goto al
}
am:ay= *_i32(a,uint32(t)+32)
if ay!=0{t=ay
goto ak
}
K=aw
r:v=K
goto g
an:u= *_i32(a,uint32(t))
if u==0{goto ao
}
bA= *(*int32)(unsafe.Add(a,_consts[27]))
if bA==0{goto e
}
bB=int32(*_u8(a,uint32(u)+24))
if bB!=149{goto e
}
bC= *_i32(a,uint32(u)+20)
if bC!=0{goto e
}
az= *(*int32)(unsafe.Add(a,_consts[31]))
if az==0{goto e
}
bD= *_i32(a,uint32(az)+20)
v=bD
goto g
al:bx=int32(*_u8(a,uint32(J)))
if bx!=1{goto an
}
goto am
ao:by= *_i32(a,uint32(J)+68)
bz= *_i32(a,uint32(by)+20)
v=bz
goto g
e:bE= *_i32(a,uint32(u)+20)
K=bE
goto r
L:aA=l3
goto M
a:return 0
N:L=aC
goto O
Q:N=aD
goto R
p:aE=b+248
bR=m.G0
n=bR-16
m.G0=n
*_i64(a,uint32(n)+8)=0
bm=1000000000
bS=Fn37745(m,0,bm,n+8)
a=m.M
dm= *_i64(a,uint32(n)+8)
dn=base.I64_div_u_s(dm,bm)
if aE!=0{goto ap
}
aq:m.G0=n+16
do= *_i64(a,uint32(b)+248)
x=Fn170(m,8996476,13,do,1)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(b)+216)=9843598
*_i32(a,uint32(b)+208)=x+20
bU= *_i32(a,uint32(b)+260)
*_i32(a,uint32(b)+212)=bU
bV=Fn13850(m,b+256,0,8606689,b+208)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(b)+256)
aF=0
O=Fn11241(m,g+20,9154951,1032,aF,aF)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if O!=0{goto ar
}
as:aG= *_i32(a,uint32(x)+4)
if aG&64!=0{goto s
}
if aG&128!=0{goto at
}
Fn11415(m,x)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
s:b4= *_i32(a,uint32(b)+256)
Fn11415(m,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto S
ap: *_i64(a,uint32(aE))=dn
goto aq
ar:bZ=Fn11217(m,O,bX,bV)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=Fn11207(m,O,3)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto as
at:Fn38023(m,x)
a=m.M
goto s
b:bk= *_i32(a,uint32(b)+264)
if bk!=0{goto au
}
t:m.G0=b+272
return d
h:d=0
goto b
T:b9= *_i32(a,uint32(o)+16)
if b9!=4{h=9843598
goto X
}
goto U
V:aH=9843598
goto W
av:cd= *_i32(a,uint32(R)+104)
p=cd
goto j
Z:cc=int32(*_u8(a,uint32(R)))
if cc!=1{goto av
}
goto aa
ab:S=p+20
goto ac
q:dq=Fn9149(m)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i64(a,uint32(b)+144)=dq
*_i32(a,uint32(b)+152)=j+20
cl=Fn13850(m,b+264,0,8609348,b+144)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto ad
c:aj=0
Fn10898(m,aj,2,8677585,aj)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
d=aj
goto b
k:if e==0{goto h
}
cs=int32(*_u8(a,uint32(e)))
if cs==0{goto h
}
if l4==0{goto aw
}
*_i32(a,uint32(b)+128)=e
*_i32(a,uint32(b)+132)=l4+20
cv=Fn13850(m,b+268,0,8612938,b+128)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[32]))=0
cx= *_i32(a,uint32(b)+268)
cy=Fn14082(m,cx,8437053)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(b)+268)
Fn11415(m,cA)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
c=cy
ax:if c!=0{goto ay
}
*_i32(a,uint32(b))=e
bj=0
Fn10898(m,bj,2,9567057,b)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
d=bj
goto b
af:aP=2
aQ=int32(*_u8(a,uint32(r)+1))
if 13<uint32(aQ){k=aP
goto d
}
if int32(1)<<(uint(aQ)%32)&9217!=0{goto c
}
k=aP
goto d
ag:U=2
cq=int32(*_u8(a,uint32(r)+1))
switch cq{case 0,13:goto c
default:k=U
goto d
case 10:}
aO=int32(*_u8(a,uint32(r)+2))
if 13<uint32(aO){k=U
goto d
}
if int32(1)<<(uint(aO)%32)&9217==0{k=U
goto d
}
goto c
aw: *(*int32)(unsafe.Add(a,_consts[32]))=0
*_i32(a,uint32(b)+268)=e
ct=Fn14082(m,e,8437053)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
c=ct
goto ax
az:ai=0
Fn10898(m,ai,2,8498156,ai)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
d=ai
goto b
ay:cC= *(*int32)(unsafe.Add(a,_consts[32]))
if cC==2{goto aA
}
*_i32(a,uint32(b)+116)=h
*_i32(a,uint32(b)+112)=l0
cG=Fn37939(m,c,8606751,b+112)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_i32(a,uint32(b)+100)=h
*_i32(a,uint32(b)+96)=l1
cI=Fn37939(m,c,8606699,b+96)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if f!=0{goto aB
}
aC:cM=Fn37943(m,h,c)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if o==0{goto l
}
cO= *_i32(a,uint32(o)+16)
if cO!=2{goto l
}
cP=int32(*_u16(a,uint32(o)+20))
if cP!=26220{goto l
}
s=Fn37997(m,l2)
a=m.M
if s==0{goto m
}
y=s-1
if y!=0{goto aD
}
aE:cW=Fn37943(m,l2,c)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
m:c6=Fn37943(m,h,c)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
D=Fn14083(m,c)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if D== -1{goto aF
}
E=D&127
if uint32(D&65535-1)<=254{goto aG
}
if E!=0{goto az
}
bg=int32(uint32(D)>>8)
bh=bg&255
if bh==0{goto u
}
if bh==75{goto u
}
*_i32(a,uint32(b)+64)=bg&255
bi=0
Fn10898(m,bi,2,9101043,b- -64)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
d=bi
goto b
aA: *_i32(a,uint32(b)+16)=e
aS=0
Fn10898(m,aS,2,9563464,b+16)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE=Fn14083(m,c)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
d=aS
goto b
aB: *_i32(a,uint32(b)+84)=h
*_i32(a,uint32(b)+80)=f
cK=Fn37939(m,c,8606821,b+80)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto aC
l:c4=Fn37943(m,l2,c)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
goto m
aH:aa=Fn11462(m,s-C+1)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
ab=aa
i=0
aI:ac=int32(*_u8(a,uint32(l2+i)))
if uint32(y)<=uint32(i){ae=i
af=ac
goto v
}
if ac&255!=13{ae=i
af=ac
goto v
}
aV=i+1
ad=int32(*_u8(a,uint32(l2+aV)))
cZ=base.B2i32(ad==10)
if ad==10{goto aJ
}
aW=i
aK:if ad==10{goto aL
}
aX=13
aM:ae=aW
af=aX
v: *_u8(a,uint32(ab))=uint8(af)
aY=1
aZ=ab+aY
a0=ae+aY
if uint32(a0)<uint32(s){ab=aZ
i=a0
goto aI
}
c0=0
*_u8(a,uint32(aZ))=uint8(c0)
c1=Fn37943(m,aa,c)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
Fn11415(m,aa)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto m
aD:z=0
if s!=2{goto aN
}
Z=z
aT=z
aO:aU=l2+aT
cU=int32(*_u8(a,uint32(aU)))
if cU!=13{C=Z
goto w
}
cV=int32(*_u8(a,uint32(aU)+1))
C=Z+base.B2i32(cV==10)
w:if C!=0{goto aH
}
goto aE
aN:V=z
W=z
aP:A=l2+W
cQ=int32(*_u8(a,uint32(A)))
if cQ==13{goto aQ
}
X=V
aR:cS=int32(*_u8(a,uint32(A+1)))
if cS==13{goto aS
}
B=X
aT:Y=W+2
if y&-2!=Y{V=B
W=Y
goto aP
}
if y&1==0{C=B
goto w
}
Z=B
aT=Y
goto aO
aQ:cR=int32(*_u8(a,uint32(A+1)))
X=V+base.B2i32(cR==10)
goto aR
aS:cT=int32(*_u8(a,uint32(A+2)))
B=X+base.B2i32(cT==10)
goto aT
aJ:aW=aV
goto aK
aL:aX=10
goto aM
aF:ag= *(*int32)(unsafe.Add(a,_consts[32]))
a1= *(*int32)(unsafe.Add(a,_consts[33]))
if a1==0{goto aU
}
a3=a1
aV:if uint32(ag)<=76{goto aW
}
a4=0
aX:c9=int32(*_u16(a,uint32(a4<<1)+uint32(_consts[34])))
da= *_i32(a,uint32(a3)+20)
db=Fn37851(m,c9+26781896,da)
a=m.M
*_i32(a,uint32(b)+36)=db
*_i32(a,uint32(b)+32)=ag
a5=0
Fn10898(m,a5,2,9521779,b+32)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
d=a5
goto b
aU:a2=28255024
*(*int32)(unsafe.Add(a,_consts[33]))=a2
a3=a2
goto aV
aW:a4=ag
goto aX
aG:a6=23815632
if 4294967232<=uint32(E-65){goto aY
}
bb=a6
aZ:bc= *(*int32)(unsafe.Add(a,_consts[33]))
if bc!=0{goto a0
}
bd=28255024
*(*int32)(unsafe.Add(a,_consts[33]))=bd
be=bd
a1:de= *_i32(a,uint32(be)+20)
df=Fn37851(m,bb,de)
a=m.M
*_i32(a,uint32(b)+52)=df
*_i32(a,uint32(b)+48)=E
bf=0
Fn10898(m,bf,2,9521745,b+48)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
d=bf
goto b
aY:a7=E
ah=a6
a2:dd=Fn37997(m,ah)
a=m.M
a8=1
a9=dd+ah+a8
ba=a7-a8
if ba!=0{a7=ba
ah=a9
goto a2
}
bb=a9
goto aZ
a0:be=bc
goto a1
u:d=1
goto b
au:Fn11415(m,bk)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
goto t
goto t
}
func Fn9779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a8,a9,ba,bb,bc,C,ao,ap,bd,aq,D,be,ag,bf,ah,K int32
var bg,ar,L,bh,h,as,at,bi,au,av,aw,bj,E,bk,bl,bm int32
var s,bn,N,ai,i,bo,n,f,ax,O,bp,ay,P,bq,az,aA int32
var Q,br,aB,bs,c,bt,bu,bv,bw,bx,by,aC,R,j,aD,aE int32
var aF,bz,bA,aG,aH,bB,aI,bC,bD,bE,S,aJ,aK,bF,bG,T int32
var bH,bI,t,bJ,aj,b,ak,k,bK,o,aL,U,bL,aM,V,bM int32
var aN,aO,W,bN,aP,bO,d,bP,bQ,bR,bS,bT,al,bU,bV,am int32
var aQ,X,bW,bX,u,bY,Y,an,l,bZ,p,g,aR,Z,b0,aS int32
var aa,b1,aT,aU,ab,b2,aV,b3,e,b4,b5,b6,b7,b8,b9,q int32
var aW,aX,r,aY,ac,ca,aZ,F,v,cb,cc,w,cd,ce,a0,a1 int32
var G,cf,cg,ch,ci,ad,cj,ck,cl,cm,a2,cn,x,co,cp,y int32
var cq,ae,cr,a3,a4,H,cs,ct,af,cu,I,z,cv,cw,A,cx int32
var cy,a5,a6,J,cz,cA,cB,cC,a7,B,cD int32
_,_,_=ce,cr,cy
a8=m.G0
a9=m.G4
if a8-a9<65536{goto p
}
ba=m.G0
m.G0=ba-32
if uint32(l2)<=uint32(l1){goto q
}
bc=int32(*_u8(a,uint32(l1)))
if bc==47{goto r
}
cl= *_i32(a,uint32(l0))
*_i32(a,uint32(cl)+72)=1
cm=int32(*_u8(a,uint32(l1)))
switch cm-33{case 0,3,4,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,25,26,28,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto s
default:a7=l1
}
t:B=a7
f:cD=m.G0
m.G0=cD+32
return B
p:base.Wasm_trap_unreachable()
for{}
q:bb= *_i32(a,uint32(l0))
*_i32(a,uint32(bb)+72)=1
B=l2
goto f
e:a7=0
goto t
r:C=l1+1
if uint32(l2)<=uint32(C){goto u
}
bd=int32(*_u8(a,uint32(C)))
switch bd-33{case 0,3,4,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,25,26,28,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto v
default:case 58:goto w
}
aW= *_i32(a,uint32(l0))
aX= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(aW)+20)=aX
*_i32(a,uint32(aW)+16)=aX
r=C
g:if uint32(l2)<=uint32(r){goto i
}
aY= *(*int32)(unsafe.Add(a,_consts[35]))
ac=r
x:ca=int32(*_u8(a,uint32(ac)))
if ca!=47{goto y
}
aZ=0
F=ac+1
v=Fn9775(m,l0,F,l2,l3)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if v==0{ad=aZ
goto j
}
cc= *_i32(a,uint32(l3)+4)
w=m.T0[cc].(func(*base.Module,int32,int32,int32)int32)(m,l3,1,16)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if w!=0{goto z
}
cg= *_i32(a,uint32(l0))
Fn9780(m,cg,l3)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
ad=aZ
j:cj= *_i32(a,uint32(l0))
Fn9751(m,cj,l3)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
B=ad
goto f
i:ad=l2
goto j
u:ao= *_i32(a,uint32(l0))
ap= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(ao)+20)=ap
*_i32(a,uint32(ao)+16)=ap
goto i
v:bh= *_i32(a,uint32(l0))
*_i32(a,uint32(bh)+8)=C
h=C
A:if uint32(l2)<=uint32(h){goto B
}
as=int32(*_u8(a,uint32(h)))
switch as-33{case 0,3,4,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto C
default:}
switch as-58{case 0:goto D
default:case 6:goto E
}
B:E= *_i32(a,uint32(l0))
if h==C{goto F
}
*_i32(a,uint32(E)+20)=h
bl= *_i32(a,uint32(E)+8)
*_i32(a,uint32(E)+16)=bl
*_i32(a,uint32(E)+8)=0
bm= *_i32(a,uint32(l3))
s=m.T0[bm].(func(*base.Module,int32,int32)int32)(m,l3,4)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
N= *_i32(a,uint32(l0))
*_i32(a,uint32(N)+24)=s
if s!=0{goto G
}
Fn9780(m,N,l3)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
B=0
goto f
w:aq=l1+2
D=Fn9782(m,l0,aq,l2,l3)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if D==0{goto e
}
ag= *_i32(a,uint32(l0))
*_i32(a,uint32(ag)+16)=aq
if uint32(l2)<=uint32(D){goto i
}
bf=int32(*_u8(a,uint32(D)))
if bf!=58{r=D
goto g
}
ah=D+1
if uint32(l2)<=uint32(ah){L=l2
goto l
}
K=ah
H:bg=int32(*_u8(a,uint32(K)))
if 9<uint32((bg-48)&255){L=K
goto l
}
ar=K+1
if ar!=l2{K=ar
goto H
}
L=l2
l: *_i32(a,uint32(ag)+44)=L
*_i32(a,uint32(ag)+40)=ah
r=L
goto g
a:return 0
D:aC= *_i32(a,uint32(l0))
R=h+1
*_i32(a,uint32(aC)+40)=R
*_i32(a,uint32(aC)+20)=h
if uint32(l2)<=uint32(R){aQ=R
goto I
}
j=R
J:aD=int32(*_u8(a,uint32(j)))
if 10<=uint32(aD-48){goto K
}
aG=j+1
if aG!=l2{j=aG
goto J
}
aQ=l2
I:X= *_i32(a,uint32(l0))
*_i32(a,uint32(X)+44)=aQ
bW= *_i32(a,uint32(X)+8)
*_i32(a,uint32(X)+16)=bW
*_i32(a,uint32(X)+8)=0
bX= *_i32(a,uint32(l3))
u=m.T0[bX].(func(*base.Module,int32,int32)int32)(m,l3,4)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Y= *_i32(a,uint32(l0))
*_i32(a,uint32(Y)+24)=u
if u!=0{goto L
}
Fn9780(m,Y,l3)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
q=0
h:if q!=0{r=q
goto g
}
goto e
C:at=Fn9783(m,l0,h,l2,l3)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if at!=0{h=at
goto A
}
goto e
E:au= *_i32(a,uint32(l0))
av=h+1
*_i32(a,uint32(au)+16)=av
*_i32(a,uint32(au)+12)=h
aw=Fn9784(m,l0,av,l2,l3)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if aw!=0{r=aw
goto g
}
goto e
F:Fn9780(m,E,l3)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l0)+4)=1
*_i32(a,uint32(l0)+8)=l2
goto e
G:ai= *_i32(a,uint32(N)+16)
i= *_i32(a,uint32(N)+20)
bo=m.G0
n=bo-16
m.G0=n
f=1
if s==0{c=f
goto b
}
if ai==0{c=f
goto b
}
if uint32(i)<=uint32(ai){c=f
goto b
}
ax=0
*_u8(a,uint32(n)+12)=uint8(ax)
O=Fn9755(m,n+12,ai,i)
a=m.M
if O==ax{c=f
goto b
}
if uint32(i)<=uint32(O){c=f
goto b
}
bp=int32(*_u8(a,uint32(O)))
if bp!=46{c=f
goto b
}
ay=n+12
Fn9756(m,ay,s)
a=m.M
P=Fn9755(m,ay,O+1,i)
a=m.M
if P==0{c=f
goto b
}
if uint32(i)<=uint32(P){c=f
goto b
}
bq=int32(*_u8(a,uint32(P)))
if bq!=46{c=f
goto b
}
az=n+12
aA=1
Fn9756(m,az,s+aA)
a=m.M
Q=Fn9755(m,az,P+aA,i)
a=m.M
if Q==0{c=f
goto b
}
if uint32(i)<=uint32(Q){c=f
goto b
}
br=int32(*_u8(a,uint32(Q)))
if br!=46{c=f
goto b
}
aB=n+12
Fn9756(m,aB,s+2)
a=m.M
bs=Fn9755(m,aB,Q+1,i)
a=m.M
if bs!=i{c=f
goto b
}
Fn9756(m,n+12,s+3)
a=m.M
c=0
b:m.G0=n+16
if c==0{r=h
goto g
}
bt= *_i32(a,uint32(l0))
bu= *_i32(a,uint32(bt)+24)
bv= *_i32(a,uint32(l3)+16)
m.T0[bv].(func(*base.Module,int32,int32))(m,l3,bu)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(l0))
*_i32(a,uint32(bx)+24)=0
r=h
goto g
k:q=am
goto h
M:T= *_i32(a,uint32(l0))
*_i32(a,uint32(T)+44)=j
bH= *_i32(a,uint32(T)+8)
*_i32(a,uint32(T)+16)=bH
*_i32(a,uint32(T)+8)=0
bI= *_i32(a,uint32(l3))
t=m.T0[bI].(func(*base.Module,int32,int32)int32)(m,l3,4)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
aj= *_i32(a,uint32(l0))
*_i32(a,uint32(aj)+24)=t
if t==0{al=0
goto m
}
b=1
ak= *_i32(a,uint32(aj)+16)
k= *_i32(a,uint32(aj)+20)
bK=m.G0
o=bK-16
m.G0=o
if t==0{d=b
goto c
}
if ak==0{d=b
goto c
}
if uint32(k)<=uint32(ak){d=b
goto c
}
aL=0
*_u8(a,uint32(o)+12)=uint8(aL)
U=Fn9755(m,o+12,ak,k)
a=m.M
if U==aL{d=b
goto c
}
if uint32(k)<=uint32(U){d=b
goto c
}
bL=int32(*_u8(a,uint32(U)))
if bL!=46{d=b
goto c
}
aM=o+12
Fn9756(m,aM,t)
a=m.M
V=Fn9755(m,aM,U+1,k)
a=m.M
if V==0{d=b
goto c
}
if uint32(k)<=uint32(V){d=b
goto c
}
bM=int32(*_u8(a,uint32(V)))
if bM!=46{d=b
goto c
}
aN=o+12
aO=1
Fn9756(m,aN,t+aO)
a=m.M
W=Fn9755(m,aN,V+aO,k)
a=m.M
if W==0{d=b
goto c
}
if uint32(k)<=uint32(W){d=b
goto c
}
bN=int32(*_u8(a,uint32(W)))
if bN!=46{d=b
goto c
}
aP=o+12
Fn9756(m,aP,t+2)
a=m.M
bO=Fn9755(m,aP,W+1,k)
a=m.M
if bO!=k{d=b
goto c
}
Fn9756(m,o+12,t+3)
a=m.M
d=0
c:m.G0=o+16
if d==0{al=b
goto m
}
bP= *_i32(a,uint32(l0))
bQ= *_i32(a,uint32(bP)+24)
bR= *_i32(a,uint32(l3)+16)
m.T0[bR].(func(*base.Module,int32,int32))(m,l3,bQ)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l0))
*_i32(a,uint32(bT)+24)=0
al=b
m:if al!=0{am=j
goto k
}
bU= *_i32(a,uint32(l0))
Fn9780(m,bU,l3)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
am=0
goto k
N:S= *_i32(a,uint32(l0))
aJ=0
*_i32(a,uint32(S)+40)=aJ
*_i32(a,uint32(S)+20)=aJ
aK=j+1
*_i32(a,uint32(S)+16)=aK
*_i32(a,uint32(S)+12)=j
bF=Fn9784(m,l0,aK,l2,l3)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
q=bF
goto h
O:aH=0
bB= *_i32(a,uint32(l0))
*_i32(a,uint32(bB)+40)=aH
aI=Fn9773(m,l0,j,l2,l3)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if aI==0{am=aH
goto k
}
bD=Fn9787(m,l0,aI,l2,l3)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
q=bD
goto h
K:switch aD-33{case 0,3,5,6,7,8,9,10,11,12,13,25,26,28,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:default:goto M
case 4:goto O
case 31:goto N
}
aE= *_i32(a,uint32(l0))
aF=0
*_i32(a,uint32(aE)+40)=aF
*_i32(a,uint32(aE)+20)=aF
bz=Fn9787(m,l0,j+1,l2,l3)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
q=bz
goto h
L:an= *_i32(a,uint32(Y)+16)
l= *_i32(a,uint32(Y)+20)
bZ=m.G0
p=bZ-16
m.G0=p
g=1
if u==0{e=g
goto d
}
if an==0{e=g
goto d
}
if uint32(l)<=uint32(an){e=g
goto d
}
aR=0
*_u8(a,uint32(p)+12)=uint8(aR)
Z=Fn9755(m,p+12,an,l)
a=m.M
if Z==aR{e=g
goto d
}
if uint32(l)<=uint32(Z){e=g
goto d
}
b0=int32(*_u8(a,uint32(Z)))
if b0!=46{e=g
goto d
}
aS=p+12
Fn9756(m,aS,u)
a=m.M
aa=Fn9755(m,aS,Z+1,l)
a=m.M
if aa==0{e=g
goto d
}
if uint32(l)<=uint32(aa){e=g
goto d
}
b1=int32(*_u8(a,uint32(aa)))
if b1!=46{e=g
goto d
}
aT=p+12
aU=1
Fn9756(m,aT,u+aU)
a=m.M
ab=Fn9755(m,aT,aa+aU,l)
a=m.M
if ab==0{e=g
goto d
}
if uint32(l)<=uint32(ab){e=g
goto d
}
b2=int32(*_u8(a,uint32(ab)))
if b2!=46{e=g
goto d
}
aV=p+12
Fn9756(m,aV,u+2)
a=m.M
b3=Fn9755(m,aV,ab+1,l)
a=m.M
if b3!=l{e=g
goto d
}
Fn9756(m,p+12,u+3)
a=m.M
e=0
d:m.G0=p+16
if e==0{q=l2
goto h
}
b4= *_i32(a,uint32(l0))
b5= *_i32(a,uint32(b4)+24)
b6= *_i32(a,uint32(l3)+16)
m.T0[b6].(func(*base.Module,int32,int32))(m,l3,b5)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(l0))
*_i32(a,uint32(b8)+24)=0
q=l2
goto h
y:ad=ac
goto j
n:if uint32(v)<uint32(l2){ac=v
goto x
}
goto i
P:ci= *_i32(a,uint32(G)+52)
*_i32(a,uint32(ci)+8)=w
*_i32(a,uint32(G)+52)=w
goto n
z:ce=base.B2i32(v==F)
if v==F{goto Q
}
a0=v
R: *_i32(a,uint32(w)+4)=a0
if v==F{goto S
}
a1=F
T: *_i32(a,uint32(w))=a1
G= *_i32(a,uint32(l0))
cf= *_i32(a,uint32(G)+48)
if cf!=0{goto P
}
*_i32(a,uint32(G)+52)=w
*_i32(a,uint32(G)+48)=w
goto n
Q:a0=aY
goto R
S:a1=aY
goto T
s:a2=Fn9785(m,l0,l1,l2,l3)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if a2==0{goto e
}
x=Fn9775(m,l0,a2,l2,l3)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if x==0{goto e
}
cp= *_i32(a,uint32(l3)+4)
y=m.T0[cp].(func(*base.Module,int32,int32,int32)int32)(m,l3,1,16)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if y==0{goto o
}
ae= *(*int32)(unsafe.Add(a,_consts[35]))
cr=base.B2i32(l1==x)
if l1==x{goto U
}
a3=x
V: *_i32(a,uint32(y)+4)=a3
if l1==x{goto W
}
a4=l1
X: *_i32(a,uint32(y))=a4
H= *_i32(a,uint32(l0))
cs= *_i32(a,uint32(H)+48)
if cs==0{goto Y
}
ct= *_i32(a,uint32(H)+52)
*_i32(a,uint32(ct)+8)=y
*_i32(a,uint32(H)+52)=y
Z:if uint32(l2)<=uint32(x){goto aa
}
af=x
ab:cu=int32(*_u8(a,uint32(af)))
if cu!=47{goto ac
}
I=af+1
z=Fn9775(m,l0,I,l2,l3)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if z==0{goto e
}
cw= *_i32(a,uint32(l3)+4)
A=m.T0[cw].(func(*base.Module,int32,int32,int32)int32)(m,l3,1,16)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if A==0{goto o
}
cy=base.B2i32(I==z)
if I==z{goto ad
}
a5=z
ae: *_i32(a,uint32(A)+4)=a5
if I==z{goto af
}
a6=I
ag: *_i32(a,uint32(A))=a6
J= *_i32(a,uint32(l0))
cz= *_i32(a,uint32(J)+48)
if cz==0{goto ah
}
cA= *_i32(a,uint32(J)+52)
*_i32(a,uint32(cA)+8)=A
*_i32(a,uint32(J)+52)=A
ai:if uint32(z)<uint32(l2){af=z
goto ab
}
B=l2
goto f
o:cB= *_i32(a,uint32(l0))
Fn9780(m,cB,l3)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
goto e
U:a3=ae
goto V
W:a4=ae
goto X
Y: *_i32(a,uint32(H)+52)=y
*_i32(a,uint32(H)+48)=y
goto Z
aa:B=l2
goto f
ac:B=af
goto f
ad:a5=ae
goto ae
af:a6=ae
goto ag
ah: *_i32(a,uint32(J)+52)=A
*_i32(a,uint32(J)+48)=A
goto ai
}
func Fn10223(m*base.Module,l0 int32){a:=m.M
var aQ,aR,b,aS,P,aT,Q,R,aU,S,T,aV,aW,B,U,V int32
var W,C,D,A,aX,y,aY,aZ,X,a0,a1,z,Y,a2,Z,a3 int32
var E,a4,c,a5,aa,a6,a7,a8,a9,d,ba,ab,bb,bc,bd,ac int32
var F,be,e,bf,ad,bg,bh,bi,bj,f,bk,ae,bl,bm,bn,af int32
var G,bo,g,bp,ag,bq,br,bs,bt,h,bu,ah,bv,bw,bx,ai int32
var H,by,i,bz,aj,bA,bB,bC,bD,j,bE,ak,bF,bG,bH,al int32
var I,bI,k,bJ,am,bK,bL,bM,bN,l,bO,an,bP,bQ,bR,ao int32
var J,bS,n,bT,ap,bU,bV,bW,bX,o,bY,aq,bZ,b0,b1,ar int32
var K,b2,p,b3,as,b4,b5,b6,b7,q,b8,at,b9,ca,cb,au int32
var L,cc,r,cd,av,ce,cf,cg,ch,s,ci,aw,cj,ck,cl,ax int32
var N,cm,t,cn,ay,co,cp,cq,cr,u,cs,az,ct,cu,cv,aA int32
var O,cw,v,cx,aB,cy,cz,cA,cB,w,cC,aC,cD,cE,cF,aD int32
var aE,cG,x,cH,aF,cI,cJ,cK,cL,cM int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP int64
Fn13803(m,l0-56)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn13803(m,l0-72)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
b= *_i32(a,uint32(l0-288))
if b!=0{goto y
}
z:B=l0-16
U= *_i32(a,uint32(B))
if U!=0{goto A
}
B:E=l0-276
a4= *_i32(a,uint32(E))
if a4!=0{goto C
}
D:F=l0-256
be= *_i32(a,uint32(F))
if be!=0{goto E
}
F:G=l0-236
bo= *_i32(a,uint32(G))
if bo!=0{goto G
}
H:H=l0-216
by= *_i32(a,uint32(H))
if by!=0{goto I
}
J:I=l0-196
bI= *_i32(a,uint32(I))
if bI!=0{goto K
}
L:J=l0-176
bS= *_i32(a,uint32(J))
if bS!=0{goto M
}
N:K=l0-156
b2= *_i32(a,uint32(K))
if b2!=0{goto O
}
P:L=l0-136
cc= *_i32(a,uint32(L))
if cc!=0{goto Q
}
R:N=l0-116
cm= *_i32(a,uint32(N))
if cm!=0{goto S
}
T:O=l0-96
cw= *_i32(a,uint32(O))
if cw!=0{goto U
}
V:aE= *_i32(a,uint32(l0-4))
if aE!=0{goto W
}
X:x= *_i32(a,uint32(l0-280))
if x==0{goto w
}
cH= *_i32(a,uint32(x))
aF=cH-1
*_i32(a,uint32(x))=aF
if aF==0{goto Y
}
cK= *_i32(a,uint32(x)+4)
if cK&-1008!=0{goto w
}
Fn13207(m,x)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
w:Fn13600(m,l0)
a=m.M
cM=m.ExcPending
if cM==0{return
}
a:return
y:aS= *_i32(a,uint32(b))
if aS==0{goto x
}
P= *_i32(a,uint32(b)+4)
if P==0{goto x
}
Fn11415(m,P)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
x:Q= *_i32(a,uint32(b)+12)
R= *_i32(a,uint32(Q)+8)
if R!=0{goto Z
}
T=Q
aa:Fn15304(m,T)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn11415(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto z
Z:Fn15366(m,R)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
S= *_i32(a,uint32(b)+12)
*_i32(a,uint32(S)+8)=0
T=S
goto aa
A:V=l0-40
W= *_i32(a,uint32(V))
if 0<W{goto ab
}
Z=U
ac:Fn11415(m,Z)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto B
ab:C=0
D=0
A=W
ad:aX= *_i32(a,uint32(B))
y= *_i32(a,uint32(aX+C))
if y==0{z=A
goto b
}
aY=int32(*_u8(a,uint32(y)+4))
if aY&64!=0{z=A
goto b
}
aZ= *_i32(a,uint32(y))
X=aZ-1
*_i32(a,uint32(y))=X
if X!=0{z=A
goto b
}
Fn11415(m,y)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(V))
z=a1
b:Y=D+1
if Y<z{goto ae
}
af:a2= *_i32(a,uint32(B))
Z=a2
goto ac
ae:if uint32(D)<254{C=C+4
D=Y
A=z
goto ad
}
goto af
C:c= *_i32(a,uint32(l0-264))
if c==0{goto c
}
a5= *_i32(a,uint32(c))
aa=a5-1
*_i32(a,uint32(c))=aa
if aa==0{goto ag
}
a7= *_i32(a,uint32(c)+4)
if a7&-1008!=0{goto c
}
Fn13207(m,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
c:Fn11603(m,E)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
d= *_i32(a,uint32(l0-260))
if d==0{goto d
}
ba= *_i32(a,uint32(d))
ab=ba-1
*_i32(a,uint32(d))=ab
if ab==0{goto ah
}
bc= *_i32(a,uint32(d)+4)
if bc&-1008!=0{goto d
}
Fn13207(m,d)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
d: *_i32(a,uint32(E))=0
ac=l0-272
aG=0
*_i64(a,uint32(ac)+8)=aG
*_i64(a,uint32(ac))=aG
goto D
ag:Fn13596(m,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto c
ah:Fn13596(m,d)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto d
E:e= *_i32(a,uint32(l0-244))
if e==0{goto e
}
bf= *_i32(a,uint32(e))
ad=bf-1
*_i32(a,uint32(e))=ad
if ad==0{goto ai
}
bh= *_i32(a,uint32(e)+4)
if bh&-1008!=0{goto e
}
Fn13207(m,e)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
e:Fn11603(m,F)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
f= *_i32(a,uint32(l0-240))
if f==0{goto f
}
bk= *_i32(a,uint32(f))
ae=bk-1
*_i32(a,uint32(f))=ae
if ae==0{goto aj
}
bm= *_i32(a,uint32(f)+4)
if bm&-1008!=0{goto f
}
Fn13207(m,f)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
f: *_i32(a,uint32(F))=0
af=l0-252
aH=0
*_i64(a,uint32(af)+8)=aH
*_i64(a,uint32(af))=aH
goto F
ai:Fn13596(m,e)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto e
aj:Fn13596(m,f)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto f
G:g= *_i32(a,uint32(l0-224))
if g==0{goto g
}
bp= *_i32(a,uint32(g))
ag=bp-1
*_i32(a,uint32(g))=ag
if ag==0{goto ak
}
br= *_i32(a,uint32(g)+4)
if br&-1008!=0{goto g
}
Fn13207(m,g)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
g:Fn11603(m,G)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
h= *_i32(a,uint32(l0-220))
if h==0{goto h
}
bu= *_i32(a,uint32(h))
ah=bu-1
*_i32(a,uint32(h))=ah
if ah==0{goto al
}
bw= *_i32(a,uint32(h)+4)
if bw&-1008!=0{goto h
}
Fn13207(m,h)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
h: *_i32(a,uint32(G))=0
ai=l0-232
aI=0
*_i64(a,uint32(ai)+8)=aI
*_i64(a,uint32(ai))=aI
goto H
ak:Fn13596(m,g)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto g
al:Fn13596(m,h)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto h
I:i= *_i32(a,uint32(l0-204))
if i==0{goto i
}
bz= *_i32(a,uint32(i))
aj=bz-1
*_i32(a,uint32(i))=aj
if aj==0{goto am
}
bB= *_i32(a,uint32(i)+4)
if bB&-1008!=0{goto i
}
Fn13207(m,i)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
i:Fn11603(m,H)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
j= *_i32(a,uint32(l0-200))
if j==0{goto j
}
bE= *_i32(a,uint32(j))
ak=bE-1
*_i32(a,uint32(j))=ak
if ak==0{goto an
}
bG= *_i32(a,uint32(j)+4)
if bG&-1008!=0{goto j
}
Fn13207(m,j)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
j: *_i32(a,uint32(H))=0
al=l0-212
aJ=0
*_i64(a,uint32(al)+8)=aJ
*_i64(a,uint32(al))=aJ
goto J
am:Fn13596(m,i)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto i
an:Fn13596(m,j)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto j
K:k= *_i32(a,uint32(l0-184))
if k==0{goto k
}
bJ= *_i32(a,uint32(k))
am=bJ-1
*_i32(a,uint32(k))=am
if am==0{goto ao
}
bL= *_i32(a,uint32(k)+4)
if bL&-1008!=0{goto k
}
Fn13207(m,k)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
k:Fn11603(m,I)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
l= *_i32(a,uint32(l0-180))
if l==0{goto l
}
bO= *_i32(a,uint32(l))
an=bO-1
*_i32(a,uint32(l))=an
if an==0{goto ap
}
bQ= *_i32(a,uint32(l)+4)
if bQ&-1008!=0{goto l
}
Fn13207(m,l)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
l: *_i32(a,uint32(I))=0
ao=l0-192
aK=0
*_i64(a,uint32(ao)+8)=aK
*_i64(a,uint32(ao))=aK
goto L
ao:Fn13596(m,k)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto k
ap:Fn13596(m,l)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto l
M:n= *_i32(a,uint32(l0-164))
if n==0{goto m
}
bT= *_i32(a,uint32(n))
ap=bT-1
*_i32(a,uint32(n))=ap
if ap==0{goto aq
}
bV= *_i32(a,uint32(n)+4)
if bV&-1008!=0{goto m
}
Fn13207(m,n)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
m:Fn11603(m,J)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
o= *_i32(a,uint32(l0-160))
if o==0{goto n
}
bY= *_i32(a,uint32(o))
aq=bY-1
*_i32(a,uint32(o))=aq
if aq==0{goto ar
}
b0= *_i32(a,uint32(o)+4)
if b0&-1008!=0{goto n
}
Fn13207(m,o)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
n: *_i32(a,uint32(J))=0
ar=l0-172
aL=0
*_i64(a,uint32(ar)+8)=aL
*_i64(a,uint32(ar))=aL
goto N
aq:Fn13596(m,n)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto m
ar:Fn13596(m,o)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto n
O:p= *_i32(a,uint32(l0-144))
if p==0{goto o
}
b3= *_i32(a,uint32(p))
as=b3-1
*_i32(a,uint32(p))=as
if as==0{goto as
}
b5= *_i32(a,uint32(p)+4)
if b5&-1008!=0{goto o
}
Fn13207(m,p)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
o:Fn11603(m,K)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
q= *_i32(a,uint32(l0-140))
if q==0{goto p
}
b8= *_i32(a,uint32(q))
at=b8-1
*_i32(a,uint32(q))=at
if at==0{goto at
}
ca= *_i32(a,uint32(q)+4)
if ca&-1008!=0{goto p
}
Fn13207(m,q)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
p: *_i32(a,uint32(K))=0
au=l0-152
aM=0
*_i64(a,uint32(au)+8)=aM
*_i64(a,uint32(au))=aM
goto P
as:Fn13596(m,p)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto o
at:Fn13596(m,q)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto p
Q:r= *_i32(a,uint32(l0-124))
if r==0{goto q
}
cd= *_i32(a,uint32(r))
av=cd-1
*_i32(a,uint32(r))=av
if av==0{goto au
}
cf= *_i32(a,uint32(r)+4)
if cf&-1008!=0{goto q
}
Fn13207(m,r)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
q:Fn11603(m,L)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
s= *_i32(a,uint32(l0-120))
if s==0{goto r
}
ci= *_i32(a,uint32(s))
aw=ci-1
*_i32(a,uint32(s))=aw
if aw==0{goto av
}
ck= *_i32(a,uint32(s)+4)
if ck&-1008!=0{goto r
}
Fn13207(m,s)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
r: *_i32(a,uint32(L))=0
ax=l0-132
aN=0
*_i64(a,uint32(ax)+8)=aN
*_i64(a,uint32(ax))=aN
goto R
au:Fn13596(m,r)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto q
av:Fn13596(m,s)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto r
S:t= *_i32(a,uint32(l0-104))
if t==0{goto s
}
cn= *_i32(a,uint32(t))
ay=cn-1
*_i32(a,uint32(t))=ay
if ay==0{goto aw
}
cp= *_i32(a,uint32(t)+4)
if cp&-1008!=0{goto s
}
Fn13207(m,t)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
s:Fn11603(m,N)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
u= *_i32(a,uint32(l0-100))
if u==0{goto t
}
cs= *_i32(a,uint32(u))
az=cs-1
*_i32(a,uint32(u))=az
if az==0{goto ax
}
cu= *_i32(a,uint32(u)+4)
if cu&-1008!=0{goto t
}
Fn13207(m,u)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
t: *_i32(a,uint32(N))=0
aA=l0-112
aO=0
*_i64(a,uint32(aA)+8)=aO
*_i64(a,uint32(aA))=aO
goto T
aw:Fn13596(m,t)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto s
ax:Fn13596(m,u)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto t
U:v= *_i32(a,uint32(l0-84))
if v==0{goto u
}
cx= *_i32(a,uint32(v))
aB=cx-1
*_i32(a,uint32(v))=aB
if aB==0{goto ay
}
cz= *_i32(a,uint32(v)+4)
if cz&-1008!=0{goto u
}
Fn13207(m,v)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
u:Fn11603(m,O)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
w= *_i32(a,uint32(l0-80))
if w==0{goto v
}
cC= *_i32(a,uint32(w))
aC=cC-1
*_i32(a,uint32(w))=aC
if aC==0{goto az
}
cE= *_i32(a,uint32(w)+4)
if cE&-1008!=0{goto v
}
Fn13207(m,w)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
v: *_i32(a,uint32(O))=0
aD=l0-92
aP=0
*_i64(a,uint32(aD)+8)=aP
*_i64(a,uint32(aD))=aP
goto V
ay:Fn13596(m,v)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto u
az:Fn13596(m,w)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto v
W:Fn11415(m,aE)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto X
Y:Fn13596(m,x)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
Fn13600(m,l0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
return
}
func Fn10915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aL,b,d,U,f,aM,l,s,aN,V,t,u,v,W,X,Y int32
var w,Z,x,aO,aP,y,z,aQ,aa,A,B,C,ab,ac,ad,D int32
var ae,E,e,F,aR,af,aS,aT,aU,aV,aW,aX,aY,aZ,c,a0 int32
var a1,a2,j,a3,a4,a5,a6,h,a7,a8,a9,ba,ag,bb,ah,bc int32
var bd,be,bf,bg,ai,G,aj,ak,al,H,bh,bi,g,I,bj,bk int32
var am,an,bl,bm,bn,bo,bp,bq,br,ao,bs,bt,bu,bv,bw,J int32
var ap,bx,by,bz,aq,bA,ar,bB,as,K,i,bC,at,bD,au,bE int32
var av,L,k,bF,N,bG,n,bH,aw,bI,bJ,ax,bK,bL,ay,az int32
var bM,bN,O,bO,bP,bQ,bR,bS,P,bT,bU,bV,bW,bX,bY,aA int32
var aB,bZ,b0,b1,aC,aD,aE,b2,b3,aF,b4,aG,b5,Q,b6,b7 int32
var aH,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,o,p,aI,R,ci int32
var aJ,q,S,cj,T,ck,aK,cl,cm,cn,co,cp,r,cq,cr int32
var cs int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bd,bl,bx,bI,bM,bT,bW,bZ,b2,cc,cf,ch,cn,co,cp
aL=m.G0
b=aL-208
m.G0=b
d=l0&30719
U= *(*int32)(unsafe.Add(a,_consts[20]))
f=1
aM=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
if aM!=f{e=f
goto c
}
l= *(*int32)(unsafe.Add(a,_consts[37]))
if l==0{e=f
goto c
}
if l3!=l{goto v
}
w:aO=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if aO!=0{goto j
}
aP= *(*int32)(unsafe.Add(a,_consts[39]))
if aP!=l2{e=f
goto c
}
y= *(*int32)(unsafe.Add(a,_consts[40]))
if y==l1{goto j
}
z= *_i32(a,uint32(y)+16)
aQ= *_i32(a,uint32(l1)+16)
if z!=aQ{e=f
goto c
}
aa=20
A=0
if z==A{E=A
goto k
}
B=y+aa
C=l1+aa
ab=z
x:ac=int32(*_u8(a,uint32(B)))
ad=int32(*_u8(a,uint32(C)))
if ac==ad{goto y
}
E=ac-ad
k:if E!=0{e=f
goto c
}
j:e=0
c:F=base.I32_popcnt(d)
aR= *(*int32)(unsafe.Add(a,_consts[41]))
if aR!=1{goto e
}
if F!=1{goto e
}
af=base.I32_ctz(d)
if 9<uint32(af){goto e
}
if int32(1)<<(uint(af)%32)&674==0{goto e
}
aS= *(*int32)(unsafe.Add(a,_consts[27]))
if aS!=0{goto d
}
aT= *(*int32)(unsafe.Add(a,_consts[42]))
Fn11992(m,aT,l3,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
d:m.G0=b+208
return
v:s= *_i32(a,uint32(l)+16)
aN= *_i32(a,uint32(l3)+16)
if s!=aN{e=f
goto c
}
V=20
t=0
if s==t{x=t
goto l
}
u=l+V
v=l3+V
W=s
z:X=int32(*_u8(a,uint32(u)))
Y=int32(*_u8(a,uint32(v)))
if X==Y{goto A
}
x=X-Y
l:if x!=0{e=f
goto c
}
goto w
A:w=1
Z=W-w
if Z!=0{u=u+w
v=v+w
W=Z
goto z
}
x=t
goto l
y:D=1
ae=ab-D
if ae!=0{B=B+D
C=C+D
ab=ae
goto x
}
E=A
goto k
e:aV=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if aV!=1{c=U
goto m
}
aW=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if aW==0{c=U
goto m
}
aX= *(*int32)(unsafe.Add(a,_consts[45]))
aY=Fn11985(m,aX,1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c=aY
m:if e!=0{goto B
}
h=l1
C:a7= *(*int32)(unsafe.Add(a,_consts[46]))
a8= *_i32(a,uint32(a7)+168)
if a8==0{goto f
}
a9=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
ba= *(*int32)(unsafe.Add(a,_consts[48]))
if ba!=0{goto D
}
ag=0
E:bb= *(*int32)(unsafe.Add(a,_consts[49]))
if bb!=0{goto F
}
ah=0
G:if(a9|ag|ah)&32!=0{goto f
}
bc= *(*int32)(unsafe.Add(a,_consts[48]))
if bc!=0{goto n
}
f:if e==0{goto b
}
bg= *(*int32)(unsafe.Add(a,_consts[50]))
if bg&d|l0&48==0{goto b
}
ai=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
G=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
aj=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if aj!=0{goto o
}
if G&255!=0{goto o
}
if ai&1!=0{goto b
}
o:ak=5
al=8646096
if F!=1{g=al
I=ak
goto p
}
H=base.I32_ctz(d)
if 14<uint32(H){g=al
I=ak
goto p
}
bh= *_i32(a,uint32(H<<2)+uint32(_consts[54]))
bi=int32(*_u8(a,uint32(H)+uint32(_consts[55])))
g=bh
I=bi
p:if aj!=0{goto q
}
if ai&1!=0{ao=G
goto H
}
bj=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if bj!=1{goto q
}
if G&255!=0{goto I
}
q:bk= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b+180))=c+20
if bk!=0{goto J
}
am=9844351
K: *_i32(a,uint32(b+176))=am
*_i32(a,uint32(b)+172)=l2
an=20
*_i32(a,uint32(b)+168)=h+an
*_i32(a,uint32(b)+164)=l3+an
*_i32(a,uint32(b)+160)=g
bl=Fn13850(m,b+192,0,8605505,b+160)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(b)+192)
Fn10894(m,bn,I)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(b)+192)
Fn11415(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
ao=br
H:if ao&255==0{goto b
}
I:bs=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
bt=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
if bs&(bt^-1)&1==0{goto L
}
M:bv=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
if bv==1{goto N
}
bz= *(*int32)(unsafe.Add(a,_consts[23]))
aq=Fn13251(m,bz,8847392,20)
a=m.M
if aq!=0{goto O
}
K=0
P:if K!=0{goto Q
}
i=0
R:bC= *(*int32)(unsafe.Add(a,_consts[23]))
at=Fn13251(m,bC,8847372,19)
a=m.M
if at!=0{goto S
}
L=0
T:if L!=0{goto U
}
k=0
V:bF=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if bF==1{goto W
}
O= *(*int32)(unsafe.Add(a,_consts[60]))
bO=Fn37990(m,O,8816925)
a=m.M
if bO==0{goto r
}
bP=Fn37990(m,O,8817765)
a=m.M
if bP==0{goto r
}
bQ=Fn37990(m,O,8861825)
a=m.M
if bQ!=0{goto s
}
bR=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if bR==2{goto t
}
s:b1= *_i32(a,uint32(c)+16)
if k!=0{goto X
}
aC=9844351
Y: *_i32(a,uint32(b+156))=aC
*_i32(a,uint32(b+152))=c+20
*_i32(a,uint32(b+144))=l2
if b1!=0{goto Z
}
aD=9844351
aa: *_i32(a,uint32(b+148))=aD
*_i32(a,uint32(b)+140)=h+20
*_i32(a,uint32(b)+136)=l3
*_i32(a,uint32(b)+132)=g
if i!=0{goto ab
}
aE=9844351
ac: *_i32(a,uint32(b)+128)=aE
b2=Fn10895(m,8634879,b+128)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b:aF= *_i32(a,uint32(c)+4)
if aF&64!=0{goto g
}
b4= *_i32(a,uint32(c))
aG=b4-1
*_i32(a,uint32(c))=aG
if aG!=0{goto g
}
if aF&128!=0{goto ad
}
Fn11415(m,c)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
g:if F!=1{goto d
}
Q=base.I32_ctz(d)
if 12<uint32(Q){goto d
}
if int32(1)<<(uint(Q)%32)&4421==0{goto ae
}
af:b7=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if b7!=0{goto ag
}
aH=255
ah: *(*int32)(unsafe.Add(a,_consts[62]))=aH
b8=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if b8==0{goto d
}
b9=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if b9!=0{goto h
}
ca=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if ca&1!=0{goto h
}
cb= *(*int32)(unsafe.Add(a,_consts[64]))
if cb!=200{goto h
}
*_i32(a,uint32(b)+196)=34
*_i32(a,uint32(b)+192)=8650023
*_i64(a,uint32(b)+200)=0
cc=Fn11073(m,0,b+192)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
h:if l0&32768!=0{goto d
}
ce= *(*int32)(unsafe.Add(a,_consts[65]))
cf=Fn11480(m,ce)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=28089748
o= *(*int32)(unsafe.Add(a,_consts[66]))
if o==0{goto i
}
p= *(*int32)(unsafe.Add(a,_consts[67]))
if uint32(p)<2{goto i
}
aI=o+4
if p&1==0{goto ai
}
aJ=aI
aj:if p&1073741823==2{goto i
}
q=aJ
ak:S= *_i32(a,uint32(q))
if S&1==0{goto al
}
am:T= *_i32(a,uint32(q+4))
if T&1==0{goto an
}
ao:aK=q+8
if aK!=o+p<<2{q=aK
goto ak
}
i:cl=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
if cl!=1{goto u
}
if base.B2i32(d!=64)&base.B2i32(d!=4)!=0{goto u
}
Fn11820(m)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn=28088568
*(*int32)(unsafe.Add(a,_consts[69]))=0
*(*int64)(unsafe.Add(a,_consts[70]))=0
*(*int32)(unsafe.Add(a,_consts[71]))=12
co=28088900
*(*int32)(unsafe.Add(a,_consts[72]))=0
*(*int64)(unsafe.Add(a,_consts[73]))=0
*(*int32)(unsafe.Add(a,_consts[74]))=28
cp=28088968
*(*int32)(unsafe.Add(a,_consts[75]))=0
*(*int64)(unsafe.Add(a,_consts[76]))=0
*(*int32)(unsafe.Add(a,_consts[77]))=4
*(*int64)(unsafe.Add(a,_consts[78]))=0
r=0
*(*uint8)(unsafe.Add(a,_consts[79]))=uint8(r)
*(*uint8)(unsafe.Add(a,_consts[80]))=uint8(r)
*(*uint8)(unsafe.Add(a,_consts[68]))=uint8(r)
*(*int32)(unsafe.Add(a,_consts[81]))=r
u:Fn13860(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
B:Fn10907(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if l1==0{goto ap
}
j=l1
aq: *(*int32)(unsafe.Add(a,_consts[82]))=d
a3=int32(*_u8(a,uint32(l3)+4))
if a3&64==0{goto ar
}
as: *(*int32)(unsafe.Add(a,_consts[37]))=l3
a5=int32(*_u8(a,uint32(j)+4))
if a5&64==0{goto at
}
au: *(*int32)(unsafe.Add(a,_consts[39]))=l2
*(*int32)(unsafe.Add(a,_consts[40]))=j
h=j
goto C
ap:a1= *(*int32)(unsafe.Add(a,_consts[19]))
a2= *_i32(a,uint32(a1)+44)
j=a2
goto aq
ar:a4= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=a4+1
goto as
at:a6= *_i32(a,uint32(j))
*_i32(a,uint32(j))=a6+1
goto au
D:ag=16
goto E
F:ah=32
goto G
n:bd=Fn10967(m,17)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[48]))
if bf!=0{goto n
}
goto f
J:am=9792602
goto K
L:bu=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if bu&1==0{goto b
}
goto M
N:bw= *_i32(a,uint32(c)+16)
J=20
*_i32(a,uint32(b+16))=h+J
*_i32(a,uint32(b+J))=l2
*_i32(a,uint32(b+28))=c+J
if bw!=0{goto av
}
ap=9844351
aw: *_i32(a,uint32(b+24))=ap
cs= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(b))=cs
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+12)=l3+20
bx=Fn10895(m,9341899,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto b
av:ap=9792602
goto aw
O:bA= *_i32(a,uint32(aq))
ar= *_i32(a,uint32(bA+20))
bB= *(*int32)(unsafe.Add(a,_consts[20]))
if ar!=0{goto ax
}
as=bB
ay:K=as
goto P
ax:as=ar
goto ay
Q:i=K+20
goto R
S:bD= *_i32(a,uint32(at))
au= *_i32(a,uint32(bD+20))
bE= *(*int32)(unsafe.Add(a,_consts[20]))
if au!=0{goto az
}
av=bE
aA:L=av
goto T
az:av=au
goto aA
U:k=L+20
goto V
W:if k!=0{goto aB
}
N=9844351
aC:switch d-1{case 0,3:goto aD
default:}
bL= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b+60))=N
*_i32(a,uint32(b+56))=c+20
*_i32(a,uint32(b+48))=l2
if bL!=0{goto aE
}
ay=9844351
aF: *_i32(a,uint32(b+52))=ay
*_i32(a,uint32(b)+44)=h+20
*_i32(a,uint32(b)+40)=l3
*_i32(a,uint32(b)+36)=g
if i!=0{goto aG
}
az=9844351
aH: *_i32(a,uint32(b)+32)=az
bM=Fn10895(m,8634913,b+32)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto b
aB:N=k
goto aC
aD:bG= *_i32(a,uint32(l3)+16)
n=Fn10897(m,l3+20,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(b+84))=N
*_i32(a,uint32(b+80))=l2
*_i32(a,uint32(b)+76)=h+20
*_i32(a,uint32(b)+68)=g
if i!=0{goto aI
}
aw=9844351
aJ: *_i32(a,uint32(b)+64)=aw
*_i32(a,uint32(b)+72)=n+20
bI=Fn10895(m,8635008,b- -64)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
ax= *_i32(a,uint32(n)+4)
if ax&64!=0{goto b
}
if ax&128!=0{goto aK
}
Fn11415(m,n)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto b
aI:aw=i
goto aJ
aK:Fn38023(m,n)
a=m.M
goto b
aE:ay=9792602
goto aF
aG:az=i
goto aH
t: *_i32(a,uint32(b)+112)=g
P= *(*int32)(unsafe.Add(a,_consts[84]))
bT=Fn37939(m,P,9612762,b+112)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(l3)+16)
bW=Fn37951(m,l3+20,1,bV,P)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(c)+16)
aA=20
*_i32(a,uint32(b)+108)=c+aA
*_i32(a,uint32(b)+100)=l2
*_i32(a,uint32(b)+96)=h+aA
if bY!=0{goto aL
}
aB=9844351
aM: *_i32(a,uint32(b)+104)=aB
bZ=Fn37939(m,P,9732644,b+96)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto b
r:bS=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if bS!=2{goto s
}
goto t
aL:aB=9792602
goto aM
X:aC=k
goto Y
Z:aD=9792602
goto aa
ab:aE=i
goto ac
ad:Fn38023(m,c)
a=m.M
goto g
aN:Fn37793(m,-2)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ae:if Q!=4{goto d
}
b6=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if b6==0{goto aN
}
goto af
ag:aH=121
goto ah
ai:R= *_i32(a,uint32(aI))
if R&1==0{goto aO
}
aP:aJ=o+8
goto aj
aO:ci= *_i32(a,uint32(R)+4)
*_i32(a,uint32(R)+4)=ci|256
goto aP
al:cj= *_i32(a,uint32(S)+4)
*_i32(a,uint32(S)+4)=cj|256
goto am
an:ck= *_i32(a,uint32(T)+4)
*_i32(a,uint32(T)+4)=ck|256
goto ao
}
func Fn12827(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bj,bk,bl,g,bm,W,am,an,bn,h,ao,ap,aq,ar,bo,as int32
var at,bp,bq,br,au,d,bs,bt,bu,u,bv,N,O,bw,bx,P int32
var z,X,av,by,bz,bA,bB,bC,aw,bD,Y,k,A,ax,bE,bF int32
var bG,bH,bI,B,C,bJ,ay,bK,i,az,bL,bM,c,bN,bO,D int32
var aA,p,E,aB,aC,Z,bP,aD,bQ,aE,bR,bS,aF,bT,Q,aG int32
var bU,aH,bV,F,q,bW,bX,aa,ab,bY,aI,bZ,ac,ad,b0,aJ int32
var G,b1,R,b2,b3,j,ae,aK,e,H,b4,b5,b6,b7,v,b8 int32
var r,af,aL,b9,ca,aM,aN,ag,cb,cc,aO,cd,I,aP,ce,cf int32
var aQ,aR,cg,S,ch,ci,aS,aT,aU,cj,T,aV,ck,aW,cl,aX int32
var aY,aZ,a0,w,cm,cn,co,cp,cq,cr,cs,ct,cu,x,cv,cw int32
var a1,cx,a2,cy,cz,a3,cA,cB,l,n,cC,cD,cE,cF,s,cG int32
var a4,cH,cI,ah,cJ,cK,cL,cM,cN,cO,J,K,cP,a5,a6,cQ int32
var a7,cR,cS,cT,cU,cV,cW,U,cX,cY,cZ,c0,c1,c2,c3,c4 int32
var c5,c6,c7,c8,c9,da,ai,db,dc,dd,de,df,dg,dh,aj,a8 int32
var di,dj,dk,dl,dm,dn,b,f,do,y,dp,dq,dr,ak,L,V int32
var ds,dt,t,du,a9,dv,ba,dw,bb,dx,bc,bd,dy,be,dz,bf int32
var dA,al,dB,dC,dD,bg,dE,bh,dF,dG,dH,o int32
var dI,dJ,dK,dL,dM,dN,bi,dO int64
_,_=cL,dC
bj=m.G0
bk=m.G4
if bj-bk<65536{goto t
}
bl=m.G0
g=bl-48
m.G0=g
bm= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
W=l0+bm
am=int32(*_u8(a,uint32(W)+8))
if am==10{goto u
}
h=W
ao=am
v:ap=ao&255
if ap!=7{goto w
}
bt= *_i32(a,uint32(l1)+4)
bu= *_i32(a,uint32(l0+bt)+12)
u=Fn13278(m,bu,h)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
N= *_i32(a,uint32(h))
O= *_i32(a,uint32(N)+20)
bw=int32(*_u8(a,uint32(N)+8))
if bw&4!=0{goto x
}
if uint32(O)<=uint32(u){goto e
}
bD= *_i32(a,uint32(N)+16)
Y=u
k=bD+u<<5
y:A= *_i32(a,uint32(k+8))
if A==0{goto z
}
bE= *(*int32)(unsafe.Add(a,_consts[85]))
bF= *_i32(a,uint32(l1)+4)
bG= *_i32(a,uint32(l0+bF)+12)
*_i32(a,uint32(bE+bG*12)+4)=Y+1
bH=int32(*_u8(a,uint32(l1)+27))
if bH==0{b=k
f=A
goto c
}
bI= *_i32(a,uint32(l1)+12)
B=l0+bI
C= *_i32(a,uint32(k+24))
if C==0{goto A
}
*_i32(a,uint32(B))=C
bJ=int32(*_u8(a,uint32(C)+4))
if bJ&64==0{goto B
}
*_i32(a,uint32(B)+8)=6
b=k
f=A
c:if f&255!=10{goto C
}
D:dr=int32(*_u8(a,uint32(l1)+26))
if dr==8{goto E
}
be= *_i32(a,uint32(b))
dz= *_i32(a,uint32(be))
*_i32(a,uint32(be))=dz+1
bf= *_i32(a,uint32(l1)+8)
dA= *_i32(a,uint32(b))
*_i32(a,uint32(l0+bf))=dA
al=bf
l: *_i32(a,uint32(l0+al)+8)=778
F:dB= *_i32(a,uint32(l0))
o=dB+28
d:m.G0=g+48
return o
t:base.Wasm_trap_unreachable()
for{}
e:dC=27830836
dD= *(*int32)(unsafe.Add(a,_consts[86]))
bg=dD-1
*(*int32)(unsafe.Add(a,_consts[86]))=bg
dE= *_i32(a,uint32(l1)+16)
if bg==0{goto G
}
H:bh=l1+dE
dF=int32(*(*uint8)(unsafe.Add(a,_consts[87])))
if dF!=1{o=bh
goto d
}
dG=Fn12112(m,l0,bh)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
o=dG
goto d
I:dN= *_i64(a,uint32(i)+72)
bi=dN+1
*_i64(a,uint32(i)+72)=bi
U= *_i32(a,uint32(i)+64)
if bi==0{goto m
}
cX= *_i32(a,uint32(U)+16)
m.T0[cX].(func(*base.Module,int32))(m,i)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ= *(*int32)(unsafe.Add(a,_consts[27]))
if cZ!=0{goto J
}
c3= *_i32(a,uint32(U)+4)
c4=m.T0[c3].(func(*base.Module,int32)int32)(m,i)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if c4!= -1{goto m
}
c6= *(*int32)(unsafe.Add(a,_consts[27]))
if c6==0{goto e
}
c7=int32(*_u8(a,uint32(l1)+27))
if c7&6!=0{goto K
}
L:c9= *_i32(a,uint32(l0))
o=c9
goto d
B:cW= *_i32(a,uint32(C))
*_i32(a,uint32(C))=cW+1
*_i32(a,uint32(B)+8)=262
b=k
f=A
goto c
i:cS= *(*int32)(unsafe.Add(a,_consts[27]))
if cS==0{goto e
}
cT=int32(*_u8(a,uint32(l1)+27))
if cT&6!=0{goto M
}
N:cV= *_i32(a,uint32(l0))
o=cV
goto d
O:ay= *_i32(a,uint32(h))
bK= *_i32(a,uint32(ay)+20)
if bK==23711184{goto P
}
i=0
Q:if i!=0{goto I
}
az= *_i32(a,uint32(h))
bL= *_i32(a,uint32(az)+20)
bM= *_i32(a,uint32(bL)+56)
c=m.T0[bM].(func(*base.Module,int32)int32)(m,az)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(l0+bO)+12)
aA= *(*int32)(unsafe.Add(a,_consts[85]))
p=aA+D*12
E= *_i32(a,uint32(p))
if c!=E{goto R
}
S:b1= *_i32(a,uint32(p)+4)
R=b1
T:b2= *_i32(a,uint32(c)+20)
if uint32(b2)<=uint32(R){goto i
}
b3= *_i32(a,uint32(c)+16)
j=b3+R<<5
ae=R
U:aK= *_i32(a,uint32(j+8))
switch aK{case 0:goto f
default:case 12:goto V
}
a2= *_i32(a,uint32(h))
cy= *_i32(a,uint32(a2)+16)
cz= *_i32(a,uint32(cy)+24)
if cz==0{goto n
}
a3= *_i32(a,uint32(j+24))
if a3==0{goto n
}
cA=Fn13549(m,a2,a3,1)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA!=0{goto f
}
n:l=j
n=aK
g:cC= *(*int32)(unsafe.Add(a,_consts[85]))
cD= *_i32(a,uint32(l1)+4)
cE= *_i32(a,uint32(l0+cD)+12)
*_i32(a,uint32(cC+cE*12)+4)=ae+1
cF=int32(*_u8(a,uint32(l1)+27))
if cF==0{b=l
f=n
goto c
}
s= *_i32(a,uint32(j+24))
if s==0{goto W
}
cH=int32(*_u8(a,uint32(s)+20))
if cH!=0{goto X
}
cL=Fn11837(m,s,g+44,g+40,g+36)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN= *_i32(a,uint32(l1)+12)
cO= *_i32(a,uint32(g)+40)
J= *_i32(a,uint32(g)+36)
K=Fn11462(m,(J+28)&-8)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(K)+16)=J
*_i64(a,uint32(K)+8)=0
*_i64(a,uint32(K))=94489280513
a5=K+20
if J!=0{goto Y
}
Z:a6=l0+cN
*_i32(a,uint32(a6)+8)=262
*_i32(a,uint32(a6))=K
cQ=0
*_u8(a,uint32(J+a5))=uint8(cQ)
b=l
f=n
goto c
u:an= *_i32(a,uint32(W))
bn=int32(*_u8(a,uint32(an)+16))
h=an+8
ao=bn
goto v
w:if ap==8{goto O
}
aq=int32(*_u8(a,uint32(h)+8))
if aq==10{goto aa
}
as=h
at=aq
ab:switch at&255-2{case 0:goto ac
case 1:goto ad
case 2:goto ae
case 3:goto af
case 4:goto ag
case 5:goto ah
case 6:goto ai
case 7:goto aj
case 8,9,13,15:goto ak
case 10:goto al
case 11:goto am
case 12:goto an
case 14:goto ao
case 16:goto ap
case 17:goto aq
default:au=8793884
}
ar:d=au
b: *_i32(a,uint32(g))=d
Fn13870(m,2,8753679,g)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto i
ap:au=8787396
goto ar
ad:d=8879606
goto b
ac:d=8905609
goto b
ak:base.Wasm_trap_unreachable()
for{}
aq:d=8524527
goto b
ao:d=9023364
goto b
an:d=9017202
goto b
ah:d=8423666
goto b
am:d=8952703
goto b
al:d=8952984
goto b
aj:d=8987399
goto b
ag:d=8850815
goto b
af:d=8524692
goto b
ae:d=8482294
goto b
ai:bp= *_i32(a,uint32(as))
bq= *_i32(a,uint32(bp)+16)
br= *_i32(a,uint32(bq)+4)
d=br+20
goto b
aa:ar= *_i32(a,uint32(h))
bo=int32(*_u8(a,uint32(ar)+16))
as=ar+8
at=bo
goto ab
a:return 0
x:if uint32(O)<=uint32(u){goto e
}
bx= *_i32(a,uint32(N)+16)
P=u
z=bx+u<<4
as:X= *_i32(a,uint32(z+8))
if X==0{goto at
}
by= *(*int32)(unsafe.Add(a,_consts[85]))
bz= *_i32(a,uint32(l1)+4)
bA= *_i32(a,uint32(l0+bz)+12)
*_i32(a,uint32(by+bA*12)+4)=P+1
bB=int32(*_u8(a,uint32(l1)+27))
if bB==0{b=z
f=X
goto c
}
bC= *_i32(a,uint32(l1)+12)
aw=l0+bC
*_i32(a,uint32(aw)+8)=4
*_i64(a,uint32(aw))=base.I64_extend_i32_u(P)
b=z
f=X
goto c
at:av=P+1
if O!=av{P=av
z=z+16
goto as
}
goto e
z:ax=Y+1
if ax!=O{Y=ax
k=k+32
goto y
}
goto e
A:dI= *_i64(a,uint32(k+16))
*_i32(a,uint32(B)+8)=4
*_i64(a,uint32(B))=dI
b=k
f=A
goto c
P:i=ay
goto Q
R:aB= *_i32(a,uint32(p)+8)
if D!=aB{goto au
}
Q=E
av:if 4294967293<uint32(Q-1){goto o
}
aG=int32(*_u8(a,uint32(Q)+10))
if aG==255{goto o
}
bU=aG-1
*_u8(a,uint32(Q)+10)=uint8(bU)
o:aH=int32(*_u8(a,uint32(c)+10))
if aH!=255{goto aw
}
ax: *_i32(a,uint32(p))=c
F= *_i32(a,uint32(c)+20)
q= *_i32(a,uint32(c)+32)
bW=int32(*_u8(a,uint32(c)+8))
if bW&4!=0{goto ay
}
if uint32(F)<=uint32(q){G=q
goto h
}
bZ= *_i32(a,uint32(c)+16)
ac=q
ad=bZ+q<<5+8
az:b0=int32(*_u8(a,uint32(ad)))
if b0!=0{G=ac
goto h
}
aJ=ac+1
if F!=aJ{ac=aJ
ad=ad+32
goto az
}
aA:G=F
h: *_i32(a,uint32(p)+4)=G
goto S
au:aC=aB
aB:Z=aA+aC*12
bP= *_i32(a,uint32(Z))
if c==bP{goto aC
}
aF= *_i32(a,uint32(Z)+8)
if aF!=D{aC=aF
goto aB
}
Fn13277(m,D)
a=m.M
bT= *_i32(a,uint32(p))
Q=bT
goto av
aC:if 4294967293<uint32(E-1){goto p
}
aD=int32(*_u8(a,uint32(E)+10))
if aD==255{goto p
}
bQ=aD-1
*_u8(a,uint32(E)+10)=uint8(bQ)
p:aE=int32(*_u8(a,uint32(c)+10))
if aE!=255{goto aD
}
aE:dJ= *_i64(a,uint32(Z))
*_i64(a,uint32(p))=dJ
Fn13277(m,D)
a=m.M
bS= *_i32(a,uint32(p)+4)
R=bS
goto T
aD:bR=aE+1
*_u8(a,uint32(c)+10)=uint8(bR)
goto aE
aw:bV=aH+1
*_u8(a,uint32(c)+10)=uint8(bV)
goto ax
ay:if uint32(F)<=uint32(q){G=q
goto h
}
bX= *_i32(a,uint32(c)+16)
aa=q
ab=bX+q<<4+8
aF:bY=int32(*_u8(a,uint32(ab)))
if bY!=0{G=aa
goto h
}
aI=aa+1
if F!=aI{aa=aI
ab=ab+16
goto aF
}
goto aA
f:a7=ae+1
cR= *_i32(a,uint32(c)+20)
if uint32(a7)<uint32(cR){j=j+32
ae=a7
goto U
}
goto i
V:e= *_i32(a,uint32(j))
H= *_i32(a,uint32(e)+8)
if H==0{goto f
}
b4= *_i32(a,uint32(h))
b5= *_i32(a,uint32(j+24))
b6=Fn13549(m,b4,b5,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6!=0{goto f
}
if H&255==10{l=e
n=H
goto g
}
v= *_i32(a,uint32(h))
b8=int32(*_u8(a,uint32(v)+15))
if b8&64!=0{goto aG
}
ch= *_i32(a,uint32(v)+16)
ci= *_i32(a,uint32(ch)+224)
aS= *_i32(a,uint32(ci+(e-v-32)>>2))
if aS!=0{goto aH
}
aT= *_i32(a,uint32(v)+16)
aU= *_i32(a,uint32(aT)+124)
if aU!=0{goto aI
}
aJ:aZ=0
aK:a0=aZ
aL:w=a0
aM:if w==0{l=e
n=H
goto g
}
cm=int32(*_u8(a,uint32(w)+4))
if cm&128!=0{goto aN
}
cu= *_i32(a,uint32(w)+28)
if cu&33554431==0{l=e
n=H
goto g
}
x=Fn11437(m)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
*_i64(a,uint32(x))=111669149697
dL= *_i64(a,uint32(e))
cw= *_i32(a,uint32(e)+8)
*_i32(a,uint32(x)+24)=0
*_i32(a,uint32(x)+16)=cw
*_i64(a,uint32(x)+8)=dL
a1=778
*_i32(a,uint32(e)+8)=a1
*_i32(a,uint32(e))=x
Fn12096(m,x+24,w)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
l=e
n=a1
goto g
aG:r=v
aO:af=(e-r-32)>>4
if af<0{goto q
}
aL= *_i32(a,uint32(r)+16)
b9= *_i32(a,uint32(aL)+24)
if b9<=af{goto q
}
ca= *_i32(a,uint32(aL)+224)
aM= *_i32(a,uint32(ca+af<<2))
if aM==0{aR=r
goto r
}
S=aM
j:w=S
goto aM
r:cg=Fn13597(m,aR,e)
a=m.M
S=cg
goto j
aP:ce= *_i32(a,uint32(I)+16)
cf= *_i32(a,uint32(ce)+224)
aQ= *_i32(a,uint32(cf+(e-I-32)>>2))
if aQ!=0{S=aQ
goto j
}
aR=I
goto r
q:aN=0
ag= *_i32(a,uint32(r)+12)
if ag<aN{S=aN
goto j
}
if 1073741824<=uint32(ag){goto aQ
}
I=r
aP=ag
aR:if aP&1073741824!=0{r=I
goto aO
}
goto aP
aQ:dK=int64(*_u32(a,uint32(r)+8))
cb=Fn13327(m,28089768,dK)
a=m.M
cc= *_i32(a,uint32(cb))
aO= *_i32(a,uint32(cc))
cd= *_i32(a,uint32(aO)+12)
I=aO
aP=cd
goto aR
aH:a0=aS
goto aL
aI:cj= *_i32(a,uint32(aT)+120)
T=cj
aV=aU<<5
aS:ck=int32(*_u8(a,uint32(T+8)))
if ck!=0{goto aT
}
aU:aX=32
aY=aV-aX
if aY!=0{T=T+aX
aV=aY
goto aS
}
goto aJ
aT:aW= *_i32(a,uint32(T))
cl= *_i32(a,uint32(aW))
if cl==e-v{aZ=aW
goto aK
}
goto aU
aN:cn= *_i32(a,uint32(w)+20)
co= *_i32(a,uint32(cn)+4)
cp= *_i32(a,uint32(j+24))
*_i32(a,uint32(g)+20)=cp
*_i32(a,uint32(g)+16)=co
Fn13876(m,0,9199522,g+16)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=int32(*_u8(a,uint32(l1)+27))
if cr&6!=0{goto aV
}
aW:ct= *_i32(a,uint32(l0))
o=ct
goto d
aV:cs= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+cs)+8)=0
goto aW
W:dM= *_i64(a,uint32(j+16))
cG= *_i32(a,uint32(l1)+12)
a4=l0+cG
*_i32(a,uint32(a4)+8)=4
*_i64(a,uint32(a4))=dM
b=l
f=n
goto c
X:cI= *_i32(a,uint32(l1)+12)
ah=l0+cI
*_i32(a,uint32(ah))=s
cJ=int32(*_u8(a,uint32(s)+4))
if cJ&64==0{cK= *_i32(a,uint32(s))
*_i32(a,uint32(s))=cK+1
*_i32(a,uint32(ah)+8)=262
b=l
f=n
goto c
}
*_i32(a,uint32(ah)+8)=6
b=l
f=n
goto c
Y:base.MemoryCopy(m,a5,cO,J)
goto Z
M:cU= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+cU)+8)=0
goto N
m:da= *_i32(a,uint32(U)+8)
ai=m.T0[da].(func(*base.Module,int32)int32)(m,i)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc= *(*int32)(unsafe.Add(a,_consts[27]))
if dc!=0{goto aX
}
if ai==0{goto e
}
dg=int32(*_u8(a,uint32(l1)+27))
if dg==0{goto s
}
dh= *_i32(a,uint32(l1)+12)
aj=l0+dh
a8= *_i32(a,uint32(U)+12)
if a8!=0{goto aY
}
dO= *_i64(a,uint32(i)+72)
*_i32(a,uint32(aj)+8)=4
*_i64(a,uint32(aj))=dO
s:dn= *_i32(a,uint32(ai)+8)
b=ai
f=dn
goto c
J:c0=int32(*_u8(a,uint32(l1)+27))
if c0&6!=0{goto aZ
}
a0:c2= *_i32(a,uint32(l0))
o=c2
goto d
aZ:c1= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+c1)+8)=0
goto a0
K:c8= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+c8)+8)=0
goto L
aX:dd=int32(*_u8(a,uint32(l1)+27))
if dd&6!=0{goto a1
}
a2:df= *_i32(a,uint32(l0))
o=df
goto d
a1:de= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+de)+8)=0
goto a2
aY:m.T0[a8].(func(*base.Module,int32,int32))(m,i,aj)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj= *(*int32)(unsafe.Add(a,_consts[27]))
if dj==0{goto s
}
dk=int32(*_u8(a,uint32(l1)+27))
if dk&6!=0{goto a3
}
a4:dm= *_i32(a,uint32(l0))
o=dm
goto d
a3:dl= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+dl)+8)=0
goto a4
C:do= *_i32(a,uint32(b))
y=Fn11437(m)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(y)+24)=0
*_i64(a,uint32(y))=111669149697
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=y
dq= *_i32(a,uint32(b)+4)
*_i32(a,uint32(y)+16)=f
*_i32(a,uint32(y)+12)=dq
*_i32(a,uint32(y)+8)=do
goto D
E:ak= *_i32(a,uint32(l1)+8)
L=l0+ak
if L==b{goto F
}
V= *_i32(a,uint32(b))
ds= *_i32(a,uint32(V))
*_i32(a,uint32(V))=ds+1
dt=int32(*_u8(a,uint32(L)+9))
if dt==0{goto k
}
t= *_i32(a,uint32(L))
du= *_i32(a,uint32(t))
a9=du-1
*_i32(a,uint32(t))=a9
if a9==0{goto a5
}
ba= *_i32(a,uint32(t)+4)
if ba==26{goto a6
}
bc=t
bd=ba
a7:if bd&-1008!=0{goto k
}
Fn13207(m,bc)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
k: *_i32(a,uint32(L))=V
al=ak
goto l
a5:Fn13802(m,t)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(L))=V
al=ak
goto l
a6:dw=int32(*_u8(a,uint32(t)+17))
if dw&2==0{goto k
}
bb= *_i32(a,uint32(t)+8)
dx= *_i32(a,uint32(bb)+4)
bc=bb
bd=dx
goto a7
G: *(*int32)(unsafe.Add(a,_consts[86]))=65536
m.Gophper.Yield(m)
a=m.M
goto H
}
func Fn13813(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var bd,be,bf,i,X,c,n,Y,Z,t,bg,aa,d,ab,bh,ac int32
var bi,bj,z,ad,ae,af,o,bk,ag,p,bl,ah,j,u,A,bm int32
var bn,bo,bp,bq,v,br,bs,bt,bu,ai,bv,bw,bx,aj,ak,by int32
var q,bz,B,al,am,an,C,e,bA,bB,bC,bD,bE,D,E,F int32
var ao,ap,aq,G,ar,H,I,as,bF,bG,r,h,bH,bI,bJ,bK int32
var bL,at,bM,bN,au,f,av,aw,bO,J,ax,s,ay,bP,bQ,bR int32
var az,aA,aB,bS,bT,aC,aD,bU,aE,K,bV,aF,bW,aG,bX,L int32
var bY,aH,aI,bZ,aJ,aK,l,b0,b1,w,x,aL,b2,aM,aN,k int32
var aO,b3,N,O,P,aP,aQ,aR,Q,aS,R,aT,aU,g,S,aV int32
var y,aW,aX,b4,aY,b5,aZ,b6,b7,b int32
var b8,a0,a1,b9,a2,a3,a4,ca,T,cb,U,cc,a5,cd,ce,cf int64
var a6,cg,ch,a7,a8,a9,ci,V,cj,ba,bb,ck,W,cl,bc,cm int64
_=bz
bd=m.G0
be=m.G4
if bd-be<65536{goto t
}
bf=m.G0
i=bf-160
m.G0=i
X=0
*_i32(a,uint32(i)+156)=X
base.MemoryFill(m,i+8,X,int32(144))
if uint32(l1)<uint32(l2){goto u
}
v:if l7==0{goto w
}
*_i32(a,uint32(l7))=1
b=l1
a:m.G0=i+160
return b
t:base.Wasm_trap_unreachable()
for{}
d:aj=l0+c
ak=0
*_u8(a,uint32(aj))=uint8(ak)
if l1==ak{goto e
}
if l5==0{goto e
}
b8= *(*int64)(unsafe.Add(a,_consts[88]))
if b8==0{goto e
}
a0= *_i64(a,uint32(l4))
if a0==0{goto x
}
a3=a0
y:B=l0
a4=2166136261
z:ca=int64(*_i8(a,uint32(B)))
T=ca^a4*16777619
al=B+1
if uint32(al)<uint32(aj){B=al
a4=T
goto z
}
am=base.I32_wrap_i64(T)&1023<<2
an= *_i32(a,uint32(am)+uint32(_consts[89]))
if an==0{goto A
}
cb= *(*int64)(unsafe.Add(a,_consts[90]))
C=am+28095864
e=an
U=cb
B:if U==0{goto g
}
cc= *_i64(a,uint32(e)+24)
if a3<=cc{goto g
}
bA= *_i32(a,uint32(e)+16)
*_i32(a,uint32(C))=bA
a5=int64(*_u16(a,uint32(e)+32))
bB= *_i32(a,uint32(e)+8)
bC= *_i32(a,uint32(e)+12)
if bB==bC{goto C
}
ce= *(*int64)(unsafe.Add(a,_consts[91]))
cf=int64(*_u16(a,uint32(e)+34))
a6=ce-(a5+cf)-42
D: *(*int64)(unsafe.Add(a,_consts[91]))=a6
Fn38023(m,e)
a=m.M
cg= *(*int64)(unsafe.Add(a,_consts[90]))
I=C
a7=cg
E:as= *_i32(a,uint32(I))
if as!=0{C=I
e=as
U=a7
goto B
}
e:if l5==0{r=0
goto h
}
A:bF=Fn14105(m,l0,i+8)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
if 0<=bF{r=1
goto h
}
if l5==2{b= -1
goto a
}
r=0
h:h=c+1
if uint32(h)<32769{goto F
}
bH=Fn11462(m,h)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
f=bH
G:av=0
aw=base.B2i32(h==av)
if aw==av{goto H
}
I:if r==0{goto i
}
bO= *_i32(a,uint32(i)+32)
J=bO&61440
if J==40960{goto J
}
aH=base.B2i32(J==16384)
*_i32(a,uint32(i)+156)=aH
if l7!=0{goto K
}
L:if n&base.B2i32(J!=16384)==0{goto i
}
aI= -1
if uint32(h)<32769{b=aI
goto a
}
Fn11415(m,f)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
b=aI
goto a
M:af=1
o=Fn13813(m,l0,l1,d-af,l3,l4,l5,af,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if uint32(o)<=uint32(l1){goto j
}
if o== -1{goto j
}
ag=o-1
if uint32(ag)<=uint32(l1){goto N
}
p=ag
O:bl=int32(*_u8(a,uint32(l0+p)))
if bl==47{goto P
}
ah=p-1
if uint32(l1)<uint32(ah){p=ah
goto O
}
j=l1
u=z
k:if l1!=0{b=j
goto a
}
if j==0{goto Q
}
v=l0+u
br=int32(*_u8(a,uint32(v)))
if br!=46{b=j
goto a
}
bs=int32(*_u8(a,uint32(v+1)))
if bs!=46{b=j
goto a
}
bt=int32(*_u8(a,uint32(v+2)))
if bt!=47{b=j
goto a
}
bu=11822
*_u16(a,uint32(v+3))=uint16(bu)
ai=u+5
bv=47
*_u8(a,uint32(l0+ai))=uint8(bv)
b=ai
goto a
u:c=l2
n=l6
R:Y=c-1
if uint32(l1)<uint32(Y){goto S
}
Z=Y
T:t=c
U:bg=int32(*_u8(a,uint32(l0+t-1)))
if bg==47{d=t
goto V
}
aa=t-1
if uint32(l1)<uint32(aa){t=aa
goto U
}
d=Z
V:if c==d{goto l
}
ab=d+1
if c==ab{goto W
}
ac=ab
X:if d+2!=c{goto d
}
bi=int32(*_u8(a,uint32(l0+d)))
if bi!=46{goto d
}
bj=int32(*_u8(a,uint32(l0+ac)))
if bj!=46{goto d
}
if l7!=0{goto Y
}
Z:z=l1+1
if uint32(z)<uint32(d){goto M
}
if l1!=0{goto aa
}
ad=c
ab:b=ad
goto a
S:Z=l1
goto T
l:ae=d-base.B2i32(d!=0)
if uint32(l1)<uint32(ae){c=ae
n=1
goto R
}
goto v
W:bh=int32(*_u8(a,uint32(l0+d)))
if bh==46{goto l
}
ac=c
goto X
Y: *_i32(a,uint32(l7))=1
goto Z
aa:ad=l1
goto ab
w:b=l1
goto a
j:if l1|o!=0{b=o
goto a
}
bw=47
*_u8(a,uint32(l0)+2)=uint8(bw)
bx=11822
*_u16(a,uint32(l0))=uint16(bx)
b=2
goto a
b:return 0
N:j=l1
u=z
goto k
P:j=p
u=p+1
goto k
Q:A=0
bm=int32(*_u8(a,uint32(l0)))
if bm!=46{b=A
goto a
}
bn=int32(*_u8(a,uint32(l0)+1))
if bn!=46{b=A
goto a
}
bo=int32(*_u8(a,uint32(l0)+2))
if bo!=47{b=A
goto a
}
bp=47
*_u8(a,uint32(l0)+5)=uint8(bp)
bq=11822
*_u16(a,uint32(l0)+3)=uint16(bq)
b=5
goto a
F:au=i-(c+16)&-16
m.G0=au
f=au
goto G
ac:if n&1!=0{goto ad
}
ae:if l7!=0{goto af
}
ag:bL=int32(*_u16(a,uint32(e)+34))
at=bL+1
if at!=0{goto ah
}
ai:bN=int32(*_u16(a,uint32(e)+34))
b=bN
goto a
x:by=m.G0
q=by-16
m.G0=q
*_i64(a,uint32(q)+8)=0
a1=1000000000
bz=Fn37745(m,0,a1,q+8)
a=m.M
b9= *_i64(a,uint32(q)+8)
a2=base.I64_div_u_s(b9,a1)
m.G0=q+16
*_i64(a,uint32(l4))=a2
a3=a2
goto y
g:ch= *_i64(a,uint32(e))
if T!=ch{goto m
}
bD=int32(*_u16(a,uint32(e)+32))
if c!=bD{goto m
}
bE= *_i32(a,uint32(e)+8)
D=0
if c==D{H=D
goto n
}
E=l0
F=bE
ao=c
aj:ap=int32(*_u8(a,uint32(E)))
aq=int32(*_u8(a,uint32(F)))
if ap==aq{goto ak
}
H=ap-aq
n:if H==0{goto ac
}
m:I=e+16
a7=U
goto E
C:cd= *(*int64)(unsafe.Add(a,_consts[91]))
a6=cd-a5-41
goto D
ak:G=1
ar=ao-G
if ar!=0{E=E+G
F=F+G
ao=ar
goto aj
}
H=D
goto n
ad:bJ=int32(*_u8(a,uint32(e)+36))
if bJ&1==0{b= -1
goto a
}
goto ae
af:bK=int32(*_u8(a,uint32(e)+36))
*_i32(a,uint32(l7))=bK&1
goto ag
ah:bM= *_i32(a,uint32(e)+12)
base.MemoryCopy(m,l0,bM,at)
goto ai
H:base.MemoryCopy(m,f,l0,h)
goto I
f:aO=0
if base.B2i32(l1==aO)|base.B2i32(r==aO)!=0{goto c
}
a8= *(*int64)(unsafe.Add(a,_consts[88]))
if a8==0{goto c
}
a9=base.I64_extend_i32_u(c+41)
ci= *_i64(a,uint32(l4))
b3= *_i32(a,uint32(i)+156)
if c!=k{goto o
}
N=0
if c==N{R=N
goto p
}
O=f
P=l0
aP=c
al:aQ=int32(*_u8(a,uint32(O)))
aR=int32(*_u8(a,uint32(P)))
if aQ==aR{goto am
}
R=aQ-aR
p:if R!=0{goto o
}
V=a9
aU=0
an:cj= *(*int64)(unsafe.Add(a,_consts[91]))
ba=cj+V
if a8<ba{goto c
}
g=Fn38022(m,base.I32_wrap_i64(V))
a=m.M
if g==0{goto c
}
S=f
bb=2166136261
ao:ck=int64(*_i8(a,uint32(S)))
W=ck^bb*16777619
aV=S+1
if uint32(aV)<uint32(c+f){S=aV
bb=W
goto ao
}
*_i64(a,uint32(g))=W
y=g+40
*_i32(a,uint32(g)+8)=y
if aw==0{goto ap
}
aq: *_u16(a,uint32(g)+32)=uint16(c)
if aU==0{goto ar
}
aW=y+h
*_i32(a,uint32(g)+12)=aW
aX=k+1
if aX!=0{goto as
}
at:cl= *_i64(a,uint32(g))
b4=int32(*_u8(a,uint32(g)+36))
bc=cl
aY=b4& -2
au: *_u16(a,uint32(g)+34)=uint16(k)
*(*int64)(unsafe.Add(a,_consts[91]))=ba
b5=aY|base.B2i32(0<b3)
*_u8(a,uint32(g)+36)=uint8(b5)
cm= *(*int64)(unsafe.Add(a,_consts[90]))
*_i64(a,uint32(g)+24)=cm+ci
aZ=base.I32_wrap_i64(bc)&1023<<2
b6= *_i32(a,uint32(aZ)+uint32(_consts[89]))
*_i32(a,uint32(aZ)+uint32(_consts[89]))=g
*_i32(a,uint32(g)+16)=b6
c:if 32769<=uint32(h){goto av
}
q:b=k
goto a
i:if uint32(l1+1)<uint32(d){goto aw
}
x=l1
ax:if uint32(c+x)<uint32(d+4095){goto ay
}
az:aL= -1
if uint32(h)<32769{b=aL
goto a
}
Fn11415(m,f)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
b=aL
goto a
J:ax= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=ax+1
if ax<=31{goto aA
}
aB:ay= -1
if uint32(h)<32769{b=ay
goto a
}
Fn11415(m,f)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
b=ay
goto a
aC:bQ=0
*_u8(a,uint32(l0+s))=uint8(bQ)
bR=int32(*_u8(a,uint32(l0)))
if bR==47{goto aD
}
aC=d+s
if 4095<=uint32(aC){goto aE
}
aE=s+1
if aE!=0{goto aF
}
aG:K=d-1
if K!=0{goto aH
}
aI:bV=47
*_u8(a,uint32(l0+K))=uint8(bV)
aF=Fn13813(m,l0,l1,aC,l3,l4,l5,n&1,i+156)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
if aF!= -1{L=aF
goto r
}
aG= -1
if uint32(h)<32769{b=aG
goto a
}
Fn11415(m,f)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
b=aG
goto a
aA:s=Fn37772(m,f,l0,4096)
a=m.M
if s!= -1{goto aC
}
goto aB
r:if l7==0{k=L
goto f
}
bY= *_i32(a,uint32(i)+156)
*_i32(a,uint32(l7))=bY
k=L
goto f
aD:az= -1
aA=1
aB=Fn13813(m,l0,aA,s,l3,l4,l5,n&aA,i+156)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
if aB!= -1{L=aB
goto r
}
if uint32(h)<32769{b=az
goto a
}
Fn11415(m,f)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
b=az
goto a
aE:aD= -1
if uint32(h)<32769{b=aD
goto a
}
Fn11415(m,f)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
b=aD
goto a
aF:base.MemoryCopy(m,l0+d,l0,aE)
goto aG
aH:base.MemoryCopy(m,l0,f,K)
goto aI
K: *_i32(a,uint32(l7))=aH
goto L
ay:aM=c-d
aN=aM+1
if aN!=0{goto aJ
}
aK:k=x+aM
goto f
aw:aJ=1
if r!=0{goto aL
}
aK=l5
aM:l=Fn13813(m,l0,l1,d-aJ,l3,l4,aK,1,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
if uint32(l)<=uint32(l1){w=l
goto s
}
if l== -1{w=l
goto s
}
b1=47
*_u8(a,uint32(l0+l))=uint8(b1)
w=l+1
s:if w== -1{goto az
}
x=w
goto ax
aL:aK=aJ
goto aM
aJ:base.MemoryCopy(m,l0+x,d+f,aN)
goto aK
o:aT=1
V=base.I64_extend_i32_u(k+aT)+a9
aU=aT
goto an
am:Q=1
aS=aP-Q
if aS!=0{O=O+Q
P=P+Q
aP=aS
goto al
}
R=N
goto p
ap:base.MemoryCopy(m,y,f,h)
goto aq
ar: *_i32(a,uint32(g)+12)=y
bc=W
aY=0
goto au
as:base.MemoryCopy(m,aW,l0,aX)
goto at
av:Fn11415(m,f)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
goto q
goto q
}
func Fn14876(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cD,f,c,b,cE,aK,af,aL,cF,g,cG,cH,aM,cI,aN,aO int32
var aP,cJ,aQ,aR,aS,aT,ag,H,I,cK,J,u,K,aU,aV,aW int32
var aX,cL,cM,aY,ah,aZ,cN,a0,a1,ai,a2,a3,cO,cP,aj,ak int32
var h,a4,a5,a6,a7,a8,a9,al,cQ,cR,L,ba,cS,bb,bc,N int32
var am,an,cT,cU,v,bd,be,bf,cV,cW,bg,ao,bh,cX,bi,bj int32
var ap,bk,bl,bm,cY,cZ,w,bn,bo,O,bp,c0,bq,br,P,aq int32
var ar,bs,c1,bt,Q,bu,bv,c2,bw,bx,by,x,R,bz,bA,bB int32
var S,y,z,A,bC,bD,bE,as,bF,bG,at,bH,au,i,av,aw int32
var bI,c3,c4,bJ,bK,T,bL,ax,bM,bN,bO,j,B,c5,c6,bP int32
var k,ay,c7,c8,bQ,l,U,bR,n,bS,az,aA,bT,c9,aB,bU int32
var da,bV,V,bW,bX,db,bY,bZ,C,aC,b0,b1,b2,W,aD,X int32
var d,dc,b3,aE,Y,b4,aF,dd,D,b5,Z,b6,b7,b8,o,b9 int32
var ca,cb,cc,cd,E,p,de,df,ce,aG,q,dg,dh,cf,e,aa int32
var cg,ch,ci,cj,ck,r,cl,cm,cn,co,cp,F,s,di,dj,cq int32
var aH,t,dk,dl,cr,aI,cs,ab,ac,ct,G,cu int32
var cv,cw,aJ,ad,cx,cy,cz,cA,cB,ae,cC int64
cD=m.G0
f=cD-256
m.G0=f
c= *_i32(a,uint32(l0)+4)
b=l1-c
cE= *_i32(a,uint32(l0)+184)
aK=int32(1)<<(uint(cE)%32)
af= *_i32(a,uint32(l0)+16)
if uint32(aK)<uint32(b-af){goto p
}
aL=af
q:cF= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+180)
cG= *_i32(a,uint32(g)+40)
cH= *_i32(a,uint32(l1))
aM=cH* -1640531535
cI= *_i32(a,uint32(g)+36)
aN=int32(uint32(aM)>>(uint(24-cI)%32))
aO=2
aP=int32(uint32(aN)>>(uint(aO)%32))&1073741760
cJ= *_i32(a,uint32(g)+92)
aQ= *_i32(a,uint32(l0)+12)
aR=6
aS= *_i32(a,uint32(l0)+196)
if uint32(aR)<=uint32(aS){goto r
}
aT=aS
s:cv= *_i64(a,uint32(l0)+80)
ag= *_i32(a,uint32(l0)+36)
H= *_i32(a,uint32(l0)+40)
I= *_i32(a,uint32(l0)+92)
cK= *_i32(a,uint32(l0)+220)
if cK==0{goto t
}
*_i32(a,uint32(l0)+28)=b
w=int32(uint32(aM^base.I32_wrap_i64(cv))>>(uint(24-ag)%32))
u:if cF!=0{goto v
}
bn=aL
w:bo=cG+aP
O=c+aQ
bp=int32(1)<<(uint(aT)%32)
c0= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=c0+w
bq=w&255*16843009
br=int32(uint32(w)>>2)&1073741760
P=H+br
aq=int32(*_u8(a,uint32(P)))
ar=72
cw=0
x:bs=ar+P
c1= *_i32(a,uint32(bs-12))
bt=c1^bq
Q= -2139062144
bu=16843009
bv=2113665
c2= *_i32(a,uint32(bs-16))
bw=c2^bq
aJ=base.I64_extend_i32_u(int32(uint32((bt|Q-bu|bt)&Q*bv)>>24)&240)|cw<<8|base.I64_extend_i32_u(int32(uint32((bw|Q-bu|bw)&Q*bv)>>28))
bx=ar-8
if 11<bx{ar=bx
cw=aJ
goto x
}
by=I+br<<2
if aJ== -1{goto y
}
ad=base.I64_rotr(aJ^-1,base.I64_extend_i32_u(aq))
x=0
R=bp
z:bz=(base.I32_wrap_i64(base.I64_ctz(ad))+aq)&63
if bz!=0{goto A
}
S=x
y=R
B:cx=(ad-1)&ad
if cx==0{z=S
A=y
goto b
}
if y!=0{ad=cx
x=S
R=y
goto z
}
z=S
A=y
b:bC=63
bD=(aq-1)&bC
if bD!=0{goto C
}
bE=bC
D:as=bE+bD
*_u8(a,uint32(P))=uint8(as)
*_u8(a,uint32(as+P))=uint8(w)
bF= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bF+1
*_i32(a,uint32(by+as<<2))=bF
if z==0{goto E
}
bG=4
at=3
bH=l2-at
au=0
i=at
F:av= *_i32(a,uint32(f+au<<2))
aw=c+av
bI=3
c3= *_i32(a,uint32(aw+i-bI))
c4= *_i32(a,uint32(l1+i-bI))
if c3!=c4{U=i
goto d
}
if uint32(bH)<=uint32(l1){goto G
}
bJ= *_i32(a,uint32(aw))
bK= *_i32(a,uint32(l1))
if bJ==bK{goto H
}
l=int32(uint32(base.I32_ctz(bJ^bK))>>3)
e:if uint32(l)<=uint32(i){U=i
goto d
}
*_i32(a,uint32(l3))=b+at-av
if l1+l==l2{n=l
goto f
}
U=l
d:bR=au+1
if bR!=z{au=bR
i=U
goto F
}
n=U
f:bS=aN&255*16843009
az=int32(*_u8(a,uint32(bo)))
aA= *_i32(a,uint32(g))
bT= *_i32(a,uint32(g)+4)
c9= *_i32(a,uint32(g)+12)
aB=72
cy=0
I:bU=aB+bo
da= *_i32(a,uint32(bU-12))
bV=da^bS
V= -2139062144
bW=16843009
bX=2113665
db= *_i32(a,uint32(bU-16))
bY=db^bS
cz=base.I64_extend_i32_u(int32(uint32((bV|V-bW|bV)&V*bX)>>24)&240)|cy<<8|base.I64_extend_i32_u(int32(uint32((bY|V-bW|bY)&V*bX)>>28))
bZ=aB-8
if 11<bZ{aB=bZ
cy=cz
goto I
}
cA=cz^ -1
cB=cA<<(uint(base.I64_extend_i32_u(0-az))%64)|int64(uint64(cA)>>(uint(base.I64_extend_i32_u(az))%64))
if cB==0{G=n
goto a
}
if A==0{G=n
goto a
}
C=0
ae=cB
aC=A
J:b0=(base.I32_wrap_i64(base.I64_ctz(ae))+az&63)&63
if b0!=0{goto K
}
W=C
aD=aC
L:cC=(ae-1)&ae
if cC==0{X=W
goto g
}
if aD!=0{C=W
ae=cC
aC=aD
goto J
}
X=W
g:if X==0{G=n
goto a
}
d=l1+4
dc= *_i32(a,uint32(l1))
b3=X
aE=f
Y=n
M:b4= *_i32(a,uint32(aE))
aF=bT+b4
dd= *_i32(a,uint32(aF))
if dd!=dc{ac=Y
goto h
}
D=aF+4
b5=d+(aA-D)
if uint32(b5)<uint32(l2){goto N
}
Z=l2
O:b6=Z-3
if uint32(d)<uint32(b6){goto P
}
E=D
p=d
Q:if uint32(Z-1)<=uint32(p){aG=E
q=p
goto i
}
de=int32(*_u16(a,uint32(E)))
df=int32(*_u16(a,uint32(p)))
if de!=df{aG=E
q=p
goto i
}
ce=2
aG=E+ce
q=p+ce
i:if uint32(q)<uint32(Z){goto R
}
cf=q
S:e=cf-d
j:if aA==e+D{goto T
}
cs=e
U:ab=cs+4
if uint32(ab)<=uint32(Y){ac=Y
goto h
}
*_i32(a,uint32(l3))=aA+b+3-(b4+(bT+aQ))
if l1+ab==l2{G=ab
goto a
}
ac=ab
h:ct=b3-1
if ct!=0{b3=ct
aE=aE+4
Y=ac
goto M
}
G=ac
a:m.G0=f+256
return G
p:aL=b-aK
goto q
r:aT=aR
goto s
t:J=l0+44
u= *_i32(a,uint32(l0)+28)
if uint32(b-u)<385{goto V
}
if uint32(u)<=4294967199{goto W
}
aj=H
ak=I
X:h=b-32
a4=8
a5=1
a6=l1+a5
a7=h+c
a8=a6-a7+a5
if uint32(a4)<=uint32(a8){goto Y
}
a9=a8
Z:if uint32(a7)<=uint32(a6){goto aa
}
al=0
ab:if uint32(h+al)<=uint32(h){N=h
am=aj
an=ak
goto k
}
cQ= *_i32(a,uint32(l0)+36)
cR= *_i32(a,uint32(l0)+80)
L=h
ba=al
ac:cS= *_i32(a,uint32(L+c))
*_i32(a,uint32(J+L&7<<2))=int32(uint32(cS*-1640531535^cR)>>(uint(24-cQ)%32))
bb=1
bc=ba-bb
if bc!=0{L=L+bb
ba=bc
goto ac
}
N=h
am=aj
an=ak
k:if uint32(N)<uint32(b){goto ad
}
ae: *_i32(a,uint32(l0)+28)=b
bm=J+b&7<<2
cY= *_i32(a,uint32(bm))
cZ= *_i32(a,uint32(b+c)+8)
*_i32(a,uint32(bm))=int32(uint32(base.I32_wrap_i64(cv)^cZ*-1640531535)>>(uint(24-ag)%32))
w=cY
goto u
V:N=u
am=H
an=I
goto k
W:K=0
af:aU=u+K
aV=2
aW=J+aU&7<<(uint(aV)%32)
aX= *_i32(a,uint32(aW))
cL= *_i32(a,uint32(l0)+80)
cM= *_i32(a,uint32(K+(u+c+8)))
*_i32(a,uint32(aW))=int32(uint32(cL^cM*-1640531535)>>(uint(24-ag)%32))
aY=int32(uint32(aX)>>(uint(aV)%32))&1073741760
ah=H+aY
aZ=63
cN=int32(*_u8(a,uint32(ah)))
a0=(cN-1)&aZ
if a0!=0{goto ag
}
a1=aZ
ah:ai=a1+a0
*_u8(a,uint32(ah))=uint8(ai)
*_u8(a,uint32(ah+ai))=uint8(aX)
a2=2
*_i32(a,uint32(I+aY<<(uint(a2)%32)+ai<<(uint(a2)%32)))=aU
a3=K+1
if a3!=96{K=a3
goto af
}
cO= *_i32(a,uint32(l0)+92)
cP= *_i32(a,uint32(l0)+40)
aj=cP
ak=cO
goto X
ag:a1=0
goto ah
Y:a9=a4
goto Z
aa:al=a9
goto ab
ad:cT= *_i32(a,uint32(l0)+4)
cU= *_i32(a,uint32(l0)+36)
v=N
ai:bd=2
be=J+v&7<<(uint(bd)%32)
bf= *_i32(a,uint32(be))
cV= *_i32(a,uint32(l0)+80)
cW= *_i32(a,uint32(v+(cT+8)))
*_i32(a,uint32(be))=int32(uint32(cV^cW*-1640531535)>>(uint(24-cU)%32))
bg=int32(uint32(bf)>>(uint(bd)%32))&1073741760
ao=am+bg
bh=63
cX=int32(*_u8(a,uint32(ao)))
bi=(cX-1)&bh
if bi!=0{goto aj
}
bj=bh
ak:ap=bj+bi
*_u8(a,uint32(ao))=uint8(ap)
*_u8(a,uint32(ao+ap))=uint8(bf)
bk=2
*_i32(a,uint32(an+bg<<(uint(bk)%32)+ap<<(uint(bk)%32)))=v
bl=v+1
if uint32(bl)<uint32(b){v=bl
goto ai
}
goto ae
aj:bj=0
goto ak
v:bn=af
goto w
y:z=0
A=bp
goto b
A:bA= *_i32(a,uint32(by+bz<<2))
if uint32(bA)<uint32(bn){z=x
A=R
goto b
}
*_i32(a,uint32(f+x<<2))=bA
bB=1
S=x+bB
y=R-bB
goto B
C:bE=0
goto D
E:n=3
goto f
l:if uint32(l2-1)<=uint32(j){k=j
ay=B
goto m
}
c5=int32(*_u16(a,uint32(B)))
c6=int32(*_u16(a,uint32(j)))
if c5!=c6{k=j
ay=B
goto m
}
bP=2
k=j+bP
ay=B+bP
m:if uint32(k)<uint32(l2){goto al
}
bQ=k
am:l=bQ-l1
goto e
G:j=l1
B=aw
goto l
H:T=0
an:bL=T+(av+(c+bG))
ax=T+(l1+bG)
if uint32(bH)<=uint32(ax){j=ax
B=bL
goto l
}
bM=T+4
bN= *_i32(a,uint32(bL))
bO= *_i32(a,uint32(ax))
if bN==bO{T=bM
goto an
}
l=int32(uint32(base.I32_ctz(bO^bN))>>3)+bM
goto e
al:c7=int32(*_u8(a,uint32(ay)))
c8=int32(*_u8(a,uint32(k)))
bQ=k+base.B2i32(c7==c8)
goto am
K:b1= *_i32(a,uint32(aP<<(uint(aO)%32)+cJ+b0<<2))
if uint32(b1)<uint32(c9){X=C
goto g
}
*_i32(a,uint32(f+C<<2))=b1
b2=1
W=C+b2
aD=aC-b2
goto L
ao:e=int32(uint32(base.I32_ctz(b7^b8))>>3)
goto j
N:Z=b5
goto O
P:b7= *_i32(a,uint32(D))
b8= *_i32(a,uint32(d))
if b7!=b8{goto ao
}
cu=8
o=0
ap:b9=o+(l1+cu)
if uint32(b6)<=uint32(b9){goto aq
}
ca=o+4
cb= *_i32(a,uint32(o+(aF+cu)))
cc= *_i32(a,uint32(b9))
if cb==cc{o=ca
goto ap
}
e=int32(uint32(base.I32_ctz(cc^cb))>>3)+ca
goto j
aq:cd=4
E=D+o+cd
p=d+o+cd
goto Q
R:dg=int32(*_u8(a,uint32(aG)))
dh=int32(*_u8(a,uint32(q)))
cf=q+base.B2i32(dg==dh)
goto S
T:aa=d+e
cg=l2-3
if uint32(cg)<=uint32(aa){goto ar
}
ch= *_i32(a,uint32(O))
ci= *_i32(a,uint32(aa))
if ch!=ci{goto as
}
cj=4
ck=d+e
r=0
at:cl=ck+cj+r
if uint32(cg)<=uint32(cl){goto au
}
cm=r+4
cn= *_i32(a,uint32(r+(O+cj)))
co= *_i32(a,uint32(cl))
if cn==co{r=cm
goto at
}
aI=int32(uint32(base.I32_ctz(cn^co))>>3)+cm
n:cs=aI+e
goto U
as:aI=int32(uint32(base.I32_ctz(ch^ci))>>3)
goto n
c:if uint32(t)<uint32(l2){goto av
}
cr=t
aw:aI=cr-aa
goto n
o:if uint32(l2-1)<=uint32(s){aH=F
t=s
goto c
}
di=int32(*_u16(a,uint32(F)))
dj=int32(*_u16(a,uint32(s)))
if di!=dj{aH=F
t=s
goto c
}
cq=2
aH=F+cq
t=s+cq
goto c
ar:F=O
s=aa
goto o
au:cp=4
F=O+r+cp
s=ck+r+cp
goto o
av:dk=int32(*_u8(a,uint32(aH)))
dl=int32(*_u8(a,uint32(t)))
cr=t+base.B2i32(dk==dl)
goto aw
}
func Fn18818(m*base.Module,l0 int32){a:=m.M
var p,aq,ar,as,at,au,av,aw,ax,z,ay,i,az,A,aA,aB int32
var aC,aD,B,aE,q,aF,C,aG,aH,aI,aJ,aK,D,E,F,aL int32
var G,H,aM,aN,aO,aP,aQ,aR,aS,b,I,aT,aU,aV,aW,aX int32
var aY,J,K,aZ,a0,a1,a2,a3,a4,L,N,a5,a6,a7,a8,a9 int32
var ba,O,P,bb,bc,bd,be,bf,bg,bh,bi,Q,bj,bk,bl,R int32
var h,bm,j,bn,bo,bp,bq,br,d,bs,bt,bu,bv,S,r,s int32
var T,bw,bx,by,e,U,V,bz,bA,t,bB,bC,bD,bE,bF,bG int32
var bH,W,bI,k,X,c,bJ,g,bK,bL,u,v,f,l,bM,bN int32
var bO,n,o,bP,Y,Z,aa,ab,ac,bQ,bR,bS,ad,ae,bT,af int32
var bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9 int32
var ca,ag,ah,cb,cc,cd,ce,cf,cg,ai,aj,ak,ch,ci,cj,al int32
var am,an,ck,cl,cm,cn,co,cp,w,cq,x,cr,cs,ct,cu,cv int32
var y,ao,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ int32
var ap,cK int32
var cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0 int64
var c1,c2,c3,c4,c5,c6,c7,c8 int64
_,_,_,_,_,_,_,_,_=aK,aY,a4,ba,bg,br,bR,cg,cj
p=0
aq=m.G0
ar=m.G4
if aq-ar<65536{goto p
}
as=m.G0
m.G0=as-32
at=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if at==0{goto f
}
au=int32(*(*uint8)(unsafe.Add(a,_consts[93])))
if au&1==0{goto f
}
av=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if av&1!=0{goto f
}
aw=1
*(*uint8)(unsafe.Add(a,_consts[94]))=uint8(aw)
ax= *(*int32)(unsafe.Add(a,_consts[95]))
if ax!= -1{goto q
}
r:aG= *(*int32)(unsafe.Add(a,_consts[96]))
Fn19031(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[96]))=0
aI= *(*int32)(unsafe.Add(a,_consts[97]))
Fn19031(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[97]))=0
aK=28161912
D= *(*int32)(unsafe.Add(a,_consts[98]))
if uint32(D)<=255{goto s
}
t:aL=int32(*(*uint8)(unsafe.Add(a,_consts[99])))
if aL!=0{goto u
}
v:bl=m.G0
R=16
h=bl-R
m.G0=h
bm=m.G0
j=bm-R
m.G0=j
*_i32(a,uint32(j)+12)=0
bn=Fn19032(m,28160872,11124)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{k=p
goto g
}
bp= *(*int32)(unsafe.Add(a,_consts[100]))
if bp==0{k=p
goto g
}
bq= *(*int32)(unsafe.Add(a,_consts[101]))
if bq==0{k=p
goto g
}
br=28160880
d= *(*int32)(unsafe.Add(a,_consts[102]))
bs= *_i32(a,uint32(j+12))
*(*int32)(unsafe.Add(a,_consts[102]))=bs
bt= *(*int32)(unsafe.Add(a,_consts[101]))
Fn19025(m,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if d==0{goto w
}
bv= *_i32(a,uint32(d))
S=bv
x:if 0<S{goto k
}
y:Fn19439(m,d)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
k=1
g:m.G0=j+16
if k==0{goto l
}
X= *(*int32)(unsafe.Add(a,_consts[103]))
c=Fn19434(m,X)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(h)+12)=c
if c==0{goto l
}
g=Fn19435(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if g!=0{goto z
}
A:if c==0{goto B
}
bL= *_i32(a,uint32(c))
u=bL
C:if 0<u{goto D
}
E:if c==0{goto F
}
bT= *_i32(a,uint32(c))
af=bT
G:if af==0{goto H
}
I:bV= *_i32(a,uint32(h+12))
*(*int32)(unsafe.Add(a,_consts[103]))=bV
bW= *(*int32)(unsafe.Add(a,_consts[101]))
Fn19025(m,bW)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn19439(m,X)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if g!=0{goto J
}
K:Fn19451(m,g,11127)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
l:m.G0=h+16
b0= *(*int32)(unsafe.Add(a,_consts[101]))
Fn19024(m,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[101]))=0
b2= *(*int32)(unsafe.Add(a,_consts[103]))
Fn19439(m,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[103]))=0
b4= *(*int32)(unsafe.Add(a,_consts[102]))
Fn19439(m,b4)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[102]))=0
b6= *(*int32)(unsafe.Add(a,_consts[104]))
Fn18712(m,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[104]))=0
b8= *(*int32)(unsafe.Add(a,_consts[105]))
Fn19031(m,b8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[105]))=0
ca=int32(*(*uint8)(unsafe.Add(a,_consts[106])))
if ca!=0{goto L
}
M:Fn18822(m,0,1)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=27910780
al= *(*int32)(unsafe.Add(a,_consts[95]))
if uint32(al)<=255{goto N
}
O: *(*int32)(unsafe.Add(a,_consts[95]))= -1
ck= *(*int32)(unsafe.Add(a,_consts[107]))
Fn19031(m,ck)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[107]))=0
Fn19048(m,6)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn19048(m,2)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn19048(m,1)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
Fn19048(m,-1)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[108]))
if w!=0{goto P
}
Q:Fn19451(m,w,11341)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[108]))=0
x= *(*int32)(unsafe.Add(a,_consts[109]))
if x!=0{goto R
}
S:Fn19451(m,x,11756)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *(*int32)(unsafe.Add(a,_consts[110]))
Fn19439(m,cs)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *(*int32)(unsafe.Add(a,_consts[111]))
Fn19031(m,cu)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
y=0
*(*int32)(unsafe.Add(a,_consts[110]))=y
*(*int32)(unsafe.Add(a,_consts[109]))=y
*(*int32)(unsafe.Add(a,_consts[111]))=y
ao= *(*int32)(unsafe.Add(a,_consts[112]))
if ao!=0{goto T
}
U:cE= *(*int32)(unsafe.Add(a,_consts[113]))
Fn19031(m,cE)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[113]))=0
cG= *(*int32)(unsafe.Add(a,_consts[114]))
Fn19031(m,cG)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[114]))=0
cI= *(*int32)(unsafe.Add(a,_consts[115]))
Fn18712(m,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
ap=0
*(*int32)(unsafe.Add(a,_consts[115]))=ap
*(*uint8)(unsafe.Add(a,_consts[92]))=uint8(ap)
f:cK=m.G0
m.G0=cK+32
return
p:base.Wasm_trap_unreachable()
for{}
q:z= *(*int32)(unsafe.Add(a,_consts[95]))
if uint32(z)<=255{goto V
}
i=0
W:az= *(*int32)(unsafe.Add(a,_consts[95]))
if az!= -1{goto X
}
Y:Fn18820(m,0,i)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn18821(m,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn18829(m,i,9132944,274)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=int32(*(*uint8)(unsafe.Add(a,_consts[116])))
if aD==0{goto h
}
B= *(*int32)(unsafe.Add(a,_consts[117]))
if uint32(B)<=255{goto Z
}
q=0
aa:if q==0{goto h
}
Fn19021(m,q)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[117]))
if uint32(C)<=255{goto ab
}
h:goto r
V:ay= *_i32(a,uint32(z<<3)+uint32(_consts[118]))
i=ay
goto W
X:A= *(*int32)(unsafe.Add(a,_consts[95]))
if uint32(A)<=255{goto ac
}
ad:goto Y
ac: *_i32(a,uint32(A<<3)+uint32(_consts[118]))=0
goto ad
a:return
Z:aE= *_i32(a,uint32(B<<3)+uint32(_consts[118]))
q=aE
goto aa
ab: *_i32(a,uint32(C<<3)+uint32(_consts[118]))=0
goto h
s: *(*int32)(unsafe.Add(a,_consts[98]))=257
E=D<<3
F=0
*_i32(a,uint32(E)+uint32(_consts[118]))=F
*_u8(a,uint32(E)+uint32(_consts[119]))=uint8(F)
goto t
u:G= *(*int32)(unsafe.Add(a,_consts[120]))
if G==0{goto m
}
H= *_i32(a,uint32(G)+8)
if H==0{goto m
}
m.T0[H].(func(*base.Module))(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
m:aN=Fn19032(m,28164220,11857)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{goto n
}
aP= *(*int32)(unsafe.Add(a,_consts[121]))
if aP==0{goto n
}
aQ= *(*int32)(unsafe.Add(a,_consts[122]))
aR= *_i32(a,uint32(aQ))
if base.B2i32(aR==1)!=0{*(*int32)(unsafe.Add(a,_consts[120]))=0
}
n:aS=m.G0
b=aS-144
m.G0=b
I= *(*int32)(unsafe.Add(a,_consts[123]))
if I== -1{goto b
}
aT=Fn14066(m,I,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT== -1{goto b
}
cL= *(*int64)(unsafe.Add(a,_consts[124]))
cM= *_i64(a,uint32(b))
if cL!=cM{goto b
}
cN= *(*int64)(unsafe.Add(a,_consts[125]))
cO= *_i64(a,uint32(b)+8)
if cN!=cO{goto b
}
aV= *_i32(a,uint32(b)+24)
aW= *(*int32)(unsafe.Add(a,_consts[126]))
if 512<=uint32(aV^aW){goto b
}
cP= *(*int64)(unsafe.Add(a,_consts[127]))
cQ= *_i64(a,uint32(b)+40)
if cP!=cQ{goto b
}
aX= *(*int32)(unsafe.Add(a,_consts[123]))
aY=Fn14042(m,aX)
a=m.M
b:J= -1
*(*int32)(unsafe.Add(a,_consts[123]))=J
K= *(*int32)(unsafe.Add(a,_consts[128]))
if K==J{goto c
}
aZ=Fn14066(m,K,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ== -1{goto c
}
cR= *(*int64)(unsafe.Add(a,_consts[129]))
cS= *_i64(a,uint32(b))
if cR!=cS{goto c
}
cT= *(*int64)(unsafe.Add(a,_consts[130]))
cU= *_i64(a,uint32(b)+8)
if cT!=cU{goto c
}
a1= *_i32(a,uint32(b)+24)
a2= *(*int32)(unsafe.Add(a,_consts[131]))
if 511<uint32(a1^a2){goto c
}
cV= *(*int64)(unsafe.Add(a,_consts[132]))
cW= *_i64(a,uint32(b)+40)
if cV!=cW{goto c
}
a3= *(*int32)(unsafe.Add(a,_consts[128]))
a4=Fn14042(m,a3)
a=m.M
c:L= -1
*(*int32)(unsafe.Add(a,_consts[128]))=L
N= *(*int32)(unsafe.Add(a,_consts[133]))
if N==L{goto d
}
a5=Fn14066(m,N,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5== -1{goto d
}
cX= *(*int64)(unsafe.Add(a,_consts[134]))
cY= *_i64(a,uint32(b))
if cX!=cY{goto d
}
cZ= *(*int64)(unsafe.Add(a,_consts[135]))
c0= *_i64(a,uint32(b)+8)
if cZ!=c0{goto d
}
a7= *_i32(a,uint32(b)+24)
a8= *(*int32)(unsafe.Add(a,_consts[136]))
if 511<uint32(a7^a8){goto d
}
c1= *(*int64)(unsafe.Add(a,_consts[137]))
c2= *_i64(a,uint32(b)+40)
if c1!=c2{goto d
}
a9= *(*int32)(unsafe.Add(a,_consts[133]))
ba=Fn14042(m,a9)
a=m.M
d:O= -1
*(*int32)(unsafe.Add(a,_consts[133]))=O
P= *(*int32)(unsafe.Add(a,_consts[138]))
if P==O{goto e
}
bb=Fn14066(m,P,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb== -1{goto e
}
c3= *(*int64)(unsafe.Add(a,_consts[139]))
c4= *_i64(a,uint32(b))
if c3!=c4{goto e
}
c5= *(*int64)(unsafe.Add(a,_consts[140]))
c6= *_i64(a,uint32(b)+8)
if c5!=c6{goto e
}
bd= *_i32(a,uint32(b)+24)
be= *(*int32)(unsafe.Add(a,_consts[141]))
if 511<uint32(bd^be){goto e
}
c7= *(*int64)(unsafe.Add(a,_consts[142]))
c8= *_i64(a,uint32(b)+40)
if c7!=c8{goto e
}
bf= *(*int32)(unsafe.Add(a,_consts[138]))
bg=Fn14042(m,bf)
a=m.M
e: *(*int32)(unsafe.Add(a,_consts[138]))= -1
m.G0=b+144
bh= *(*int32)(unsafe.Add(a,_consts[122]))
Fn19031(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[122]))=0
Q= *(*int32)(unsafe.Add(a,_consts[143]))
if Q!=0{goto ae
}
af:bk=0
*(*uint8)(unsafe.Add(a,_consts[99]))=uint8(bk)
goto v
ae:Fn19285(m,Q)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[143]))=0
goto af
w:S= -1
goto x
k:r=0
if d==r{e=r
goto o
}
s= *_i32(a,uint32(d))
if s==0{e=r
goto o
}
T=s-1
*_i32(a,uint32(d))=T
bw= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=base.B2i32(bw!=0)|base.B2i32(s<3)
bx= *_i32(a,uint32(d)+4)
by= *_i32(a,uint32(bx+T<<2))
e=by
o:if e!=0{goto ag
}
ah:if d==0{goto ai
}
bH= *_i32(a,uint32(d))
W=bH
aj:if 0<W{goto k
}
goto y
ag:U= *_i32(a,uint32(e))
V= *_i32(a,uint32(U)+12)
if V!=0{goto ak
}
t=U
al:bB= *_i32(a,uint32(t)+16)
*_i32(a,uint32(t)+16)=bB-1
bC= *_i32(a,uint32(e)+8)
Fn18829(m,bC,9132328,575)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(e)+12)
Fn18829(m,bE,9132328,576)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn18829(m,e,9132328,577)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto ah
ak:m.T0[V].(func(*base.Module,int32))(m,e)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(e))
t=bA
goto al
ai:W= -1
goto aj
z: *_i32(a,uint32(g)+24)=11126
goto A
B:u= -1
goto C
D:v=u+1
am:f=v-2
l=0
if c==l{n=l
goto i
}
if f<0{n=l
goto i
}
bM= *_i32(a,uint32(c))
if bM<=f{n=l
goto i
}
bN= *_i32(a,uint32(c)+4)
bO= *_i32(a,uint32(bN+f<<2))
n=bO
i:if c==0{goto j
}
if f<0{goto j
}
o= *_i32(a,uint32(c))
if o<=f{goto j
}
bP= *_i32(a,uint32(c)+4)
Y=bP+f<<2
if o-1!=f{goto an
}
ab=o
ac=f
ao: *_i32(a,uint32(c))=ac
bQ= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=base.B2i32(bQ!=0)|base.B2i32(ab<3)
j:bR=Fn19448(m,g,n)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
ad=1
ae=v-ad
if uint32(ad)<uint32(ae){v=ae
goto am
}
goto E
an:Z=(o+(f^ -1))<<2
if Z!=0{goto ap
}
aq:aa= *_i32(a,uint32(c))
ab=aa
ac=aa-1
goto ao
ap:base.MemoryCopy(m,Y,Y+4,Z)
goto aq
F:af= -1
goto G
H:Fn19439(m,c)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(h)+12)=0
goto I
J: *_i32(a,uint32(g)+24)=11126
goto K
L:ag= *(*int32)(unsafe.Add(a,_consts[144]))
if ag!=0{goto ar
}
as:Fn18824(m,28160908)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn18733(m,28160908)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn18781(m,28160908)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *(*int32)(unsafe.Add(a,_consts[145]))
Fn19031(m,ce)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[145]))=0
cg=28161072
ai= *(*int32)(unsafe.Add(a,_consts[146]))
if uint32(ai)<=255{goto at
}
au:ch=0
*(*uint8)(unsafe.Add(a,_consts[106]))=uint8(ch)
goto M
ar:ah=0
*_i32(a,uint32(ag)+4)=ah
*(*int32)(unsafe.Add(a,_consts[144]))=ah
goto as
at: *(*int32)(unsafe.Add(a,_consts[146]))=257
aj=ai<<3
ak=0
*_i32(a,uint32(aj)+uint32(_consts[118]))=ak
*_u8(a,uint32(aj)+uint32(_consts[119]))=uint8(ak)
goto au
N: *(*int32)(unsafe.Add(a,_consts[95]))=257
am=al<<3
an=0
*_i32(a,uint32(am)+uint32(_consts[118]))=an
*_u8(a,uint32(am)+uint32(_consts[119]))=uint8(an)
goto O
P: *_i32(a,uint32(w)+24)=11340
goto Q
R: *_i32(a,uint32(x)+24)=11755
goto S
T: *_i32(a,uint32(ao)+48)=0
cw= *(*int32)(unsafe.Add(a,_consts[112]))
Fn18717(m,cw,11736)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *(*int32)(unsafe.Add(a,_consts[112]))
Fn18717(m,cy,11737)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *(*int32)(unsafe.Add(a,_consts[112]))
Fn18717(m,cA,11738)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *(*int32)(unsafe.Add(a,_consts[112]))
Fn18712(m,cC)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[112]))=0
goto U
}
func Fn22086(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,a6,a7,a8,af,a9,ag,n,E,O,ah,ba,P,bb,b,ai int32
var aj,bc,ak,bd,be,Q,bf,bg,s,bh,bi,t,bj,bk,f,bl int32
var bm,g,al,am,an,R,S,T,p,c,j,q,U,d,e,u int32
var h,V,v,bn,F,bo,ao,bp,bq,ap,br,bs,aq,bt,bu,ar int32
var bv,as,at,G,au,bw,H,w,W,bx,by,bz,av,bA,X,aw int32
var ax,ay,x,Y,bB,bC,bD,az,bE,aA,aB,aC,Z,bF,aD,I int32
var aE,aF,y,i,aG,bG,aH,bH,aI,J,aJ,k,aK,bI,bJ,aa int32
var aL,K,aM,aN,aO,aP,aQ,bK,aR,ab,bL,bM,L,z,aS,bN int32
var bO,aT,bP,aU,aV,bQ,bR,aW,bS,ac,aX,aY,r,bT,bU,bV int32
var ad,A,bW,N,bX,aZ,bY,bZ,a0,b0,b1,a1,b2,b3,a2,a3 int32
var b4,b5,b6,b7,ae,b8,b9,ca,o,cb,B,cc,cd,ce,C,cf int32
var cg,ch,a4,a5,ci,cj,l int64
_,_,_=bw,bG,bH
D=0
a6=m.G0
a7=m.G4
if a6-a7<65536{goto j
}
a8=m.G0
m.G0=a8-32
af= *_i32(a,uint32(l0)+24)
if af!=0{goto k
}
cc= *_i32(a,uint32(l0)+4)
cd=Fn18690(m,cc,l1,l2)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
C=cd
c:cf=m.G0
m.G0=cf+32
return C
j:base.Wasm_trap_unreachable()
for{}
k:a9= *_i32(a,uint32(l0)+44)
if a9==0{goto l
}
if uint32(af)<uint32(l2){goto m
}
n= *_i32(a,uint32(l0+8))
E=l0+112
O=l0+28
ah= *_i32(a,uint32(l0)+24)
ba= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(l0)+20)
bb=m.G0
b=bb-688
m.G0=b
if 1048575<uint32(ah){B=D
goto d
}
ai=b+448|8
aj=Fn18072(m,n,9385462)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if aj!=0{goto n
}
bd=Fn18072(m,n,9420218)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{goto o
}
bf=Fn18072(m,n,9394632)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{goto p
}
bh=Fn18072(m,n,9380767)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{goto q
}
bj=Fn18072(m,n,9392597)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto r
}
bl=Fn18072(m,n,9409957)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{goto s
}
if E==0{B=D
goto d
}
*_i32(a,uint32(E))=0
B=D
d:m.G0=b+688
C=B
goto c
l:if l2==13{cg= *_i64(a,uint32(l1)+5)
*_i64(a,uint32(l0)+33)=cg
ch= *_i64(a,uint32(l1))
*_i64(a,uint32(l0)+28)=ch
ag=1
*_i32(a,uint32(l0)+44)=ag
C=ag
goto c
}
C=0
goto c
m:C=0
goto c
e:e=base.I32_ctz(c)
u=int32(uint32(p+c+255)>>(uint(e)%32))+1
h=l2+13
if c!=0{goto t
}
u:if 128<uint32(P){B=D
goto d
}
if P!=0{goto v
}
w:V=0
x:v=b+320+V
bn=int32(*_u8(a,uint32(v)))
F=54
bo=bn^F
*_u8(a,uint32(v))=uint8(bo)
ao=v+1
bp=int32(*_u8(a,uint32(ao)))
bq=bp^F
*_u8(a,uint32(ao))=uint8(bq)
ap=v+2
br=int32(*_u8(a,uint32(ap)))
bs=br^F
*_u8(a,uint32(ap))=uint8(bs)
aq=v+3
bt=int32(*_u8(a,uint32(aq)))
bu=bt^F
*_u8(a,uint32(aq))=uint8(bu)
ar=V+4
if c!=ar{V=ar
goto x
}
m.T0[j].(func(*base.Module,int32,int32))(m,b+464,b+320)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
as=c-1
at=ah+13
G=int32(uint32(as+(d+at)-p)>>(uint(e)%32))
au=G-u
bw=base.B2i32(uint32(u)<uint32(G))
if uint32(u)<uint32(G){goto y
}
H=0
z:w=(c+h)<<3
if aj==0{goto A
}
if d!=0{goto B
}
C: *_i32(a,uint32(q-8))=w
D:if H==0{goto f
}
ci= *_i64(a,uint32(O)+5)
*_i64(a,uint32(b)+197)=ci
cj= *_i64(a,uint32(O))
*_i64(a,uint32(b)+192)=cj
av=c-13
if av!=0{goto E
}
F:m.T0[j].(func(*base.Module,int32,int32))(m,b+464,b+192)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
X=int32(uint32(H)>>(uint(e)%32))
if uint32(X)<2{goto f
}
aw=X-1
ax=3
ay=aw&ax
if uint32(ax)<=uint32(X-2){goto G
}
aB=1
H:aC=ay
Z=aB*c+l1-13
I:m.T0[j].(func(*base.Module,int32,int32))(m,b+464,Z)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aD=aC-1
if aD!=0{aC=aD
Z=Z+c
goto I
}
f:l=0
*_i64(a,uint32(b)+184)=l
*_i64(a,uint32(b)+176)=l
*_i64(a,uint32(b)+168)=l
*_i64(a,uint32(b)+160)=l
*_i64(a,uint32(b)+152)=l
*_i64(a,uint32(b)+144)=l
*_i64(a,uint32(b)+136)=l
*_i64(a,uint32(b)+128)=l
if uint32(u)<uint32(G){goto J
}
I=0
K:aE=I+u
if uint32(I)<=uint32(aE){goto L
}
M:r=Fn17984(m)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if r==0{goto N
}
bU=Fn17991(m,r,n)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU<=0{o=0
goto b
}
ad=0
O:A=b+320+ad
bW=int32(*_u8(a,uint32(A)))
N=106
bX=bW^N
*_u8(a,uint32(A))=uint8(bX)
aZ=A+1
bY=int32(*_u8(a,uint32(aZ)))
bZ=bY^N
*_u8(a,uint32(aZ))=uint8(bZ)
a0=A+2
b0=int32(*_u8(a,uint32(a0)))
b1=b0^N
*_u8(a,uint32(a0))=uint8(b1)
a1=A+3
b2=int32(*_u8(a,uint32(a1)))
b3=b2^N
*_u8(a,uint32(a1))=uint8(b3)
a2=ad+4
if c!=a2{ad=a2
goto O
}
a3=0
b4=Fn17992(m,r,b+320,c)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4<=0{o=a3
goto b
}
b6=Fn17992(m,r,b+128,p)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if b6<=0{o=a3
goto b
}
ae=1
b8=Fn17993(m,r,l0+48,b)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if E==0{o=ae
goto b
}
if b8==0{o=ae
goto b
}
ca= *_i32(a,uint32(b))
*_i32(a,uint32(E))=ca
o=ae
b:Fn17985(m,r)
a=m.M
cb=m.ExcPending
if cb==0{B=o
goto d
}
a:return 0
n:ak=b+464
base.MemoryFill(m,b+480,int32(0),int32(76))
*_i64(a,uint32(ak)+8)=1167088121787636990
*_i64(a,uint32(ak))= -1167088121787636991
p=16
c=64
j=15368
q=ai
U=15367
d=8
goto e
g:p=R
c=64
j=S
q=ai
U=T
d=8
goto e
o:Q=b+464
base.MemoryFill(m,b+484,int32(0),int32(76))
*_i32(a,uint32(Q)+16)= -1009589776
*_i64(a,uint32(Q)+8)=1167088121787636990
*_i64(a,uint32(Q))= -1167088121787636991
R=20
S=15370
T=15369
goto g
p:s=b+464
base.MemoryFill(m,b+496,int32(0),int32(76))
*_i32(a,uint32(s)+108)=28
*_i64(a,uint32(s)+24)= -4685344894838272089
*_i64(a,uint32(s)+16)=7518782744944446257
*_i64(a,uint32(s)+8)= -644479594506691305
*_i64(a,uint32(s))=3926247204440088280
R=28
S=15372
T=15371
goto g
q:t=b+464
base.MemoryFill(m,b+496,int32(0),int32(76))
*_i32(a,uint32(t)+108)=32
*_i64(a,uint32(t)+24)=6620516960021240235
*_i64(a,uint32(t)+16)= -7276294671082564993
*_i64(a,uint32(t)+8)= -6534734903820487822
*_i64(a,uint32(t))= -4942790177982912921
R=32
S=15372
T=15371
goto g
h:p=al
c=128
j=am
q=b+464
U=an
d=16
goto e
r:f=b+464
*_i64(a,uint32(f)+56)=5167115440072839076
*_i64(a,uint32(f)+48)= -2662702644619276377
*_i64(a,uint32(f)+40)= -8163818279084223215
*_i64(a,uint32(f)+32)=7436329637833083697
*_i64(a,uint32(f)+24)=1526699215303891257
*_i64(a,uint32(f)+16)= -7973340178411365097
*_i64(a,uint32(f)+8)=7105036623409894663
*_i64(a,uint32(f))= -3766243637369397544
a4=0
*_i64(a,uint32(f)+64)=a4
*_i64(a,uint32(f)+72)=a4
*_i64(a,uint32(f)+208)=206158430208
al=48
am=15374
an=15373
goto h
s:g=b+464
*_i64(a,uint32(g)+56)=6620516959819538809
*_i64(a,uint32(g)+48)=2270897969802886507
*_i64(a,uint32(g)+40)= -7276294671716946913
*_i64(a,uint32(g)+32)=5840696475078001361
*_i64(a,uint32(g)+24)= -6534734903238641935
*_i64(a,uint32(g)+16)=4354685564936845355
*_i64(a,uint32(g)+8)= -4942790177534073029
*_i64(a,uint32(g))=7640891576956012808
a5=0
*_i64(a,uint32(g)+64)=a5
*_i64(a,uint32(g)+72)=a5
*_i64(a,uint32(g)+208)=274877906944
al=64
am=15374
an=15373
goto h
t:base.MemoryFill(m,b+320,int32(0),c)
goto u
v:base.MemoryCopy(m,b+320,ba,P)
goto w
y:H=au*c
goto z
A:W=d-4
if W!=0{goto P
}
Q:bx=int32(uint32(w)>>24)
*_u8(a,uint32(b+448+W))=uint8(bx)
*_u8(a,uint32(q-1))=uint8(w)
by=int32(uint32(w)>>8)
*_u8(a,uint32(q-2))=uint8(by)
bz=int32(uint32(w)>>16)
*_u8(a,uint32(q-3))=uint8(bz)
goto D
P:base.MemoryFill(m,b+448,int32(0),W)
goto Q
B:base.MemoryFill(m,b+448,int32(0),d)
goto C
E:base.MemoryCopy(m,b+192|13,l1,av)
goto F
G:x=l1-13
Y=0
R:m.T0[j].(func(*base.Module,int32,int32))(m,b+464,x+c)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
m.T0[j].(func(*base.Module,int32,int32))(m,b+464,x+c<<1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
m.T0[j].(func(*base.Module,int32,int32))(m,b+464,x+c*3)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
az=x+c<<2
m.T0[j].(func(*base.Module,int32,int32))(m,b+464,az)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
aA=Y+4
if aw&-4!=aA{x=az
Y=aA
goto R
}
if ay==0{goto f
}
aB=Y+5
goto H
J:I=au
goto K
L:aF=h&as
y=H
i=I
S:aG= -1
bG=base.B2i32(i==int32(uint32(d+h)>>(uint(e)%32)))
if i==int32(uint32(d+h)>>(uint(e)%32)){goto T
}
aH=aG
U:bH=base.B2i32(i==int32(uint32(h)>>(uint(e)%32)))
if i==int32(uint32(h)>>(uint(e)%32)){goto V
}
aI=aH
W:if i==int32(uint32(d+h)>>(uint(e)%32)){goto X
}
J=0
Y:aJ=J^ -1
k=0
Z:aK=k+y
if uint32(aK)<13{goto aa
}
if uint32(at)<=uint32(aK){aa=0
goto i
}
bJ=int32(*_u8(a,uint32(k+(y+(l1-13)))))
aa=bJ
i:if uint32(aF)<=uint32(k){goto ab
}
aL=0
ac:if i==int32(uint32(h)>>(uint(e)%32)){goto ad
}
K=0
ae: *_i32(a,uint32(b)+684)=K
aM=K^ -1
*_i32(a,uint32(b)+684)=aM
aN=aM&aa|K&128
if uint32(k)<=uint32(aF){goto af
}
aO=0
ag:if i==int32(uint32(h)>>(uint(e)%32)){goto ah
}
aP=aN
ai:aQ=aP&aI
if uint32(c-d)<=uint32(k){goto aj
}
aR=aQ
ak: *_u8(a,uint32(k+b))=uint8(aR)
ab=k+1
if c!=ab{k=ab
goto Z
}
m.T0[j].(func(*base.Module,int32,int32))(m,b+464,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
m.T0[U].(func(*base.Module,int32,int32))(m,b+464,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
L=b
z=b+128
aS=p
al:bN=int32(*_u8(a,uint32(z)))
bO=int32(*_u8(a,uint32(L)))
if i==int32(uint32(d+h)>>(uint(e)%32)){goto am
}
aT=0
an:bP=bN|aT
*_u8(a,uint32(z))=uint8(bP)
aU=1
aV=z+aU
bQ=int32(*_u8(a,uint32(aV)))
bR=int32(*_u8(a,uint32(L+aU)))
if i==int32(uint32(d+h)>>(uint(e)%32)){goto ao
}
aW=0
ap:bS=bQ|aW
*_u8(a,uint32(aV))=uint8(bS)
ac=2
aX=aS-ac
if aX!=0{L=L+ac
z=z+ac
aS=aX
goto al
}
aY=i+1
if uint32(aY)<=uint32(aE){y=ab+y
i=aY
goto S
}
goto M
T:aH=0
goto U
V:aI=aG
goto W
X:J=255
goto Y
aa:bI=int32(*_u8(a,uint32(k+(y+O))))
aa=bI
goto i
ab:aL=255
goto ac
ad:K=aL
goto ae
af:aO=aN
goto ag
ah:aP=aO
goto ai
aj:bK=int32(*_u8(a,uint32(k+(b+448+(d-c)))))
*_i32(a,uint32(b)+684)=J
*_i32(a,uint32(b)+684)=aJ
aR=aQ&aJ&255|J&bK
goto ak
am:aT=bO
goto an
ao:aW=bR
goto ap
N:o=0
goto b
}
func Fn24066(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var z,ay,az,aA,g,aB,aC,aD,aE,aF,aG,q,r,aH,aI,e int32
var aJ,R,S,T,aK,A,U,B,aL,aM,aN,aO,aP,V,aQ,aR int32
var aS,s,aT,aU,aV,aW,aX,C,aY,aZ,a0,D,a1,a2,W,a3 int32
var c,X,Y,E,a4,a5,F,a6,a7,G,Z,aa,a8,t,a9,ab int32
var ac,ba,k,bb,bc,u,bd,be,bf,H,bg,bh,I,bi,bj,bk int32
var bl,ad,bm,bn,bo,ae,J,bp,bq,af,br,K,bs,bt,bu,bv int32
var bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL int32
var l,ag,bM,bN,L,bO,bP,h,v,bQ,bR,b,bS,w,bT,N int32
var bU,bV,bW,n,ah,ai,O,aj,ak,al,bX,am,bY,x,an,bZ int32
var b0,b1,b2,ao,ap,aq,b3,y,b4,b5,b6,b7,b8,b9,ca,ar int32
var o,i,j,d,cb,cc,cd,as,P,ce,cf,at,cg,Q,ch,ci int32
var cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy int32
var cz,cA,f int32
var au,av,aw,ax,p int64
_,_,_,_,_,_,_,_,_=aZ,bw,by,bG,bI,cl,cn,cv,cx
z=0
ay=m.G0
az=m.G4
if ay-az<65536{goto s
}
aA=m.G0
g=aA-32
m.G0=g
aB= *_i32(a,uint32(l0)+8)
if aB!=0{i=l2
j=l3
d=l4
goto c
}
if l1!=9{goto m
}
if l4!=0{goto m
}
f=z
b:m.G0=g+32
return f
s:base.Wasm_trap_unreachable()
for{}
c:Fn24001(m,i)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn24001(m,j)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if d==0{goto t
}
cd= *_i32(a,uint32(d)+8)
if 0<cd{goto u
}
v:Q= *_i32(a,uint32(d)+4)
if Q!=0{goto w
}
x:cr= *(*int32)(unsafe.Add(a,_consts[147]))
if cr!=0{goto y
}
z:cz= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[cz].(func(*base.Module,int32))(m,d)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
f=0
goto b
m:if l1==9{goto A
}
if l2==0{f=l3
goto b
}
A:if l1==9{goto B
}
if l3==0{f=l2
goto b
}
B:if l1==9{goto C
}
ag=2
if l1==3{h=ag
goto d
}
if 2<uint32(l1){goto D
}
bM= *_i32(a,uint32(l2))
if l1==bM{goto E
}
L=ag
F:bO= *_i32(a,uint32(l3))
if bO!=l1{h=L
goto d
}
bP= *_i32(a,uint32(l3)+36)
h=L+bP-1
d:v=h<<2+40
bQ=Fn22857(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{goto G
}
H:if v==0{i=l2
j=l3
d=l4
goto c
}
*_i32(a,uint32(l0)+8)=7
i=l2
j=l3
d=l4
goto c
e:if o!=0{f=o
goto b
}
i=l2
j=l3
d=l4
goto c
C:aC= *_i32(a,uint32(l0)+24)
if aC==0{h=z
goto d
}
aD= *_i32(a,uint32(l4)+12)
aE= *_i32(a,uint32(aD)+16)
if aE<2{h=z
goto d
}
aF= *_i32(a,uint32(l0)+8)
if aF!=0{l=0
goto f
}
aG= *_i32(a,uint32(l4)+12)
q= *_i32(a,uint32(aG)+16)
r=q<<2+44
aH=Fn22857(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto I
}
J:R=0
if r<=R{l=R
goto f
}
*_i32(a,uint32(l0)+8)=7
l=0
f:o=l
goto e
K:if r!=0{goto L
}
M:S=l4+12
*_i32(a,uint32(e)+36)=q
*_i32(a,uint32(e))=2
T=1
*_i32(a,uint32(e)+12)=T
*_i32(a,uint32(e)+16)=15702
aK= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aK-T
if 0<q{goto N
}
O:bm= *_i32(a,uint32(l0)+8)
if bm!=0{goto P
}
if l4!=0{goto Q
}
R:l=e
goto f
a:return 0
I:e=Fn22859(m,base.I64_extend_i32_s(r))
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if e!=0{goto K
}
goto J
L:base.MemoryFill(m,e,int32(0),r)
goto M
N:A=e+40
U=q
B=32
S:aL= *_i32(a,uint32(l0)+8)
if aL!=0{goto h
}
aM=Fn22857(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto i
}
aO= *(*int32)(unsafe.Add(a,_consts[147]))
if aO!=0{goto T
}
a2= *(*int32)(unsafe.Add(a,_consts[149]))
W=m.T0[a2].(func(*base.Module,int32)int32)(m,44)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if W!=0{c=W
goto j
}
i: *_i32(a,uint32(l0)+8)=7
h:ad=U-1
if ad!=0{A=A+4
U=ad
B=B+24
goto S
}
goto O
j:X=0
*_i32(a,uint32(c)+40)=X
p=0
*_i64(a,uint32(c)+32)=p
*_i64(a,uint32(c)+24)=p
*_i64(a,uint32(c)+16)=p
*_i64(a,uint32(c)+8)=p
*_i64(a,uint32(c))=p
Y= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l0)+12)
if E&7==X{goto U
}
G=E
Z=Y
V:aa=1
*_i32(a,uint32(l0)+12)=G+aa
*_i32(a,uint32(c)+16)=aa
a8= *_i32(a,uint32(S))
*_i32(a,uint32(Z+G<<2))=c
t=a8+B
a9= *_i32(a,uint32(l0)+8)
if a9!=0{H=0
goto n
}
ab= *_i32(a,uint32(t-8))
ac= *_i32(a,uint32(t))
if ac<0{goto W
}
k=ac
X:bb=Fn22857(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto o
}
u=Fn22859(m,base.I64_extend_i32_s(k)+1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if u==0{goto o
}
if k!=0{goto Y
}
Z:be=0
*_u8(a,uint32(u+k))=uint8(be)
H=u
n: *_i32(a,uint32(c)+24)=H
bg= *_i32(a,uint32(t))
*_i32(a,uint32(c)+32)=bg
bh= *_i32(a,uint32(t-4))
*_i32(a,uint32(c)+28)=bh
I=0
bi=Fn24068(m,l0,I,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn24066(m,l0,9,I,I,bi)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(A))=bk
goto h
T:aP= *(*int32)(unsafe.Add(a,_consts[150]))
V=m.T0[aP].(func(*base.Module,int32)int32)(m,44)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *(*int32)(unsafe.Add(a,_consts[151]))
if uint32(aR)<=43{goto aa
}
ab:au= *(*int64)(unsafe.Add(a,_consts[152]))
if au<=0{goto k
}
av=base.I64_extend_i32_s(V)
aw=int64(*(*uint32)(unsafe.Add(a,_consts[153])))
if au-av<=aw{goto ac
}
*(*int32)(unsafe.Add(a,_consts[154]))=0
k:aS= *(*int32)(unsafe.Add(a,_consts[149]))
s=m.T0[aS].(func(*base.Module,int32)int32)(m,V)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if s==0{goto i
}
aU= *(*int32)(unsafe.Add(a,_consts[155]))
aV=m.T0[aU].(func(*base.Module,int32)int32)(m,s)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *(*int32)(unsafe.Add(a,_consts[153]))
C=aV+aX
*(*int32)(unsafe.Add(a,_consts[153]))=C
aY= *(*int32)(unsafe.Add(a,_consts[156]))
if uint32(aY)<uint32(C){goto ad
}
ae:aZ=28166884
a0= *(*int32)(unsafe.Add(a,_consts[157]))
D=a0+1
*(*int32)(unsafe.Add(a,_consts[157]))=D
a1= *(*int32)(unsafe.Add(a,_consts[158]))
if uint32(D)<=uint32(a1){c=s
goto j
}
*(*int32)(unsafe.Add(a,_consts[158]))=D
c=s
goto j
aa: *(*int32)(unsafe.Add(a,_consts[151]))=44
goto ab
ac: *(*int32)(unsafe.Add(a,_consts[154]))=1
ax= *(*int64)(unsafe.Add(a,_consts[159]))
if ax==0{goto k
}
if aw<ax-av{goto k
}
goto i
ad: *(*int32)(unsafe.Add(a,_consts[156]))=C
goto ae
o: *_i32(a,uint32(l0)+8)=7
H=0
goto n
p: *_i32(a,uint32(l0)+8)=7
Fn24059(m,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto h
U:a4=Fn22857(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4!=0{goto p
}
F=Fn22861(m,Y,base.I64_extend_i32_u(E<<2+32))
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if F==0{goto p
}
*_i32(a,uint32(l0)+16)=F
a7= *_i32(a,uint32(l0)+12)
G=a7
Z=F
goto V
W:ba=Fn37997(m,ab)
a=m.M
k=ba
goto X
Y:base.MemoryCopy(m,u,ab,k)
goto Z
P:Fn24001(m,e)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
l=0
goto f
Q:bo= *_i32(a,uint32(l4)+8)
if 0<bo{goto af
}
ag:K= *_i32(a,uint32(l4)+4)
if K!=0{goto ah
}
ai:bC= *(*int32)(unsafe.Add(a,_consts[147]))
if bC!=0{goto aj
}
ak:bK= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[bK].(func(*base.Module,int32))(m,l4)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto R
af:ae=0
J=S
al:bp= *_i32(a,uint32(J))
Fn24059(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
af=ae+1
br= *_i32(a,uint32(l4)+8)
if af<br{ae=af
J=J+4
goto al
}
goto ag
ah:bs= *(*int32)(unsafe.Add(a,_consts[147]))
if bs!=0{goto am
}
an:bA= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[bA].(func(*base.Module,int32))(m,K)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto ai
am:bt= *(*int32)(unsafe.Add(a,_consts[155]))
bu=m.T0[bt].(func(*base.Module,int32)int32)(m,K)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=28166848
bx= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=bx-bu
by=28166884
bz= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=bz-1
goto an
aj:bD= *(*int32)(unsafe.Add(a,_consts[155]))
bE=m.T0[bD].(func(*base.Module,int32)int32)(m,l4)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG=28166848
bH= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=bH-bE
bI=28166884
bJ= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=bJ-1
goto ak
D:h=0
goto d
E:bN= *_i32(a,uint32(l2)+36)
L=bN+1
goto F
ao:if v!=0{goto ap
}
aq: *_i32(a,uint32(b)+32)=l4
*_i32(a,uint32(b))=l1
switch l1-1{case 0:ah=15699
goto q
case 1:goto ar
default:case 8:goto as
}
*_i32(a,uint32(b)+16)=15703
if l1!=9{goto r
}
at:ai= *_i32(a,uint32(l4)+8)
if 0<ai{goto au
}
b1= *_i32(a,uint32(l0))
b2= *_i32(a,uint32(b1)+68)
if b2==0{f=b
goto b
}
y=9235724
l: *_i32(a,uint32(g))=y
Fn24062(m,l0,9526289,g)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn24001(m,b)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
i=l2
j=l3
d=0
goto c
G:b=Fn22859(m,base.I64_extend_i32_u(v))
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if b!=0{goto ao
}
goto H
ap:base.MemoryFill(m,b,int32(0),v)
goto aq
r:Fn24075(m,b,l2)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn24075(m,b,l3)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(b)+12)
if b8<257{f=b
goto b
}
*_i32(a,uint32(g)+16)=256
Fn24062(m,l0,9538018,g+16)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn24001(m,b)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
ar=0
i=ar
j=ar
d=l4
goto c
q: *_i32(a,uint32(b)+16)=ah
goto r
ar:ah=15702
goto q
as:w=15700
bT= *_i32(a,uint32(l4)+8)
if bT!=1{n=w
goto g
}
N= *_i32(a,uint32(l4)+12)
bU= *_i32(a,uint32(N)+16)
if bU!=1{n=w
goto g
}
bV= *_i32(a,uint32(N)+40)
if bV!=0{n=w
goto g
}
bW=int32(*_u8(a,uint32(N)+21))
if bW!=0{n=w
goto g
}
*_i32(a,uint32(b))=4
n=15701
g: *_i32(a,uint32(b)+16)=n
goto at
av:ao=8906206
ap= *_i32(a,uint32(l4)+12)
aq= *_i32(a,uint32(ap)+16)
if 1<aq{y=ao
goto l
}
if aq!=1{o=b
goto e
}
b3=int32(*_u8(a,uint32(ap)+21))
if b3==0{o=b
goto e
}
y=ao
goto l
au:O=l4+12
aj=0
ak=ai
aw:al= *_i32(a,uint32(O))
*_i32(a,uint32(al))=b
bX= *_i32(a,uint32(al)+16)
if bX==0{goto ax
}
x=ak
ay:an=aj+1
if an<x{O=O+4
aj=an
ak=x
goto aw
}
bZ= *_i32(a,uint32(l0))
b0= *_i32(a,uint32(bZ)+68)
if b0==0{o=b
goto e
}
if x==1{goto av
}
y=9235724
goto l
ax:am=0
*_i32(a,uint32(b))=am
*_i32(a,uint32(b)+16)=am
bY= *_i32(a,uint32(l4)+8)
x=bY
goto ay
t:f=0
goto b
u:as=0
P=d+12
az:ce= *_i32(a,uint32(P))
Fn24059(m,ce)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
at=as+1
cg= *_i32(a,uint32(d)+8)
if at<cg{as=at
P=P+4
goto az
}
goto v
w:ch= *(*int32)(unsafe.Add(a,_consts[147]))
if ch!=0{goto aA
}
aB:cp= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[cp].(func(*base.Module,int32))(m,Q)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
goto x
aA:ci= *(*int32)(unsafe.Add(a,_consts[155]))
cj=m.T0[ci].(func(*base.Module,int32)int32)(m,Q)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=28166848
cm= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=cm-cj
cn=28166884
co= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=co-1
goto aB
y:cs= *(*int32)(unsafe.Add(a,_consts[155]))
ct=m.T0[cs].(func(*base.Module,int32)int32)(m,d)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv=28166848
cw= *(*int32)(unsafe.Add(a,_consts[153]))
*(*int32)(unsafe.Add(a,_consts[153]))=cw-ct
cx=28166884
cy= *(*int32)(unsafe.Add(a,_consts[157]))
*(*int32)(unsafe.Add(a,_consts[157]))=cy-1
goto z
}
func Fn24241(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var R,S,b,aj,bE,ak,t,g,o,T,bF,u,bG,bH,al,U int32
var p,bI,am,an,V,h,c,v,w,ao,ap,W,aq,ar,i,X int32
var as,at,x,y,au,av,bJ,bK,bL,bM,aw,ax,z,A,ay,az int32
var aA,aB,aC,bN,aD,aE,j,aF,Y,bO,bP,bQ,B,C,d,D int32
var E,aG,aH,Z,aI,aJ,k,aa,aK,aL,F,q,aM,aN,aO,aP int32
var aQ,aR,G,r,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,bR,bS,bT,a5,ab,ac int32
var l,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8 int64
var b9,ca,cb,a6,e,ad,cc,cd,ce,cf,cg,ch,ci,cj,a7,ck int64
var cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA int64
var cB,cC,cD,H,ae int64
var f,I,a8,a9,ba,bb,J,bc,bd,be,bf,af,bg,n,K,s float64
var L,bh,bi,bj,bk,N,O,bl,bm,bn,bo,P,bp,bq,br,bs float64
var bt,bu,bv,bw,Q,bx,ag,ah,ai float64
var cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT float32
var cU,cV,cW,cX,cY,cZ,c0,c1,by,bz,bA,bB,bC,bD,c2,c3 float32
var c4,c5,c6,c7,c8,c9,da,db float32
_=bS
R=0
S=m.G0
b=S+ -64
m.G0=b
*_i32(a,uint32(b)+60)=R
aj=Fn24230(m,l0,1,R,S+-4)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
ak= *_i32(a,uint32(b)+60)
if aj!=0{ab=aj
ac=ak
goto c
}
t=l1+12
g=S+ -44
o=ak
T=R
B:bF= *_i32(a,uint32(l0)+28)
if bF-l2<=T{goto C
}
u= *_i32(a,uint32(o)+24)
bG=int32(*_u8(a,uint32(u)+3))
bH=int32(*_u8(a,uint32(u)+2))
al=0
*_i32(a,uint32(b)+56)=al
U=bG|bH<<8
if U==al{goto D
}
p=int32(*_u8(a,uint32(l0)+21))
bI=int32(*_u8(a,uint32(l0)+23))
am=0
an=int32(*_u8(a,uint32(l0)+22))
V=am
h=am
l=0
f=float64(0)
E:c=u+V*bI
bU=int64(*_u8(a,uint32(c+5)))
bV=int64(*_u8(a,uint32(c+4)))
bW=int64(*_u8(a,uint32(c+6)))
bX=int64(*_u8(a,uint32(c+7)))
bY=int64(*_u8(a,uint32(c+8)))
bZ=int64(*_u8(a,uint32(c+9)))
b0=int64(*_u8(a,uint32(c+10)))
b1=int64(*_u8(a,uint32(c+11)))
v=g
w=c+12
ao=0
F:ap=4
W= *_i32(a,uint32(w))
aq=16
ar= -16711936
i=8
*_i32(a,uint32(v-ap))=int32(uint32((W^base.I32_rotr(W,aq))&ar)>>(uint(i)%32))^base.I32_rotr(W,i)
X= *_i32(a,uint32(w+ap))
*_i32(a,uint32(v))=int32(uint32((X^base.I32_rotr(X,aq))&ar)>>(uint(i)%32))^base.I32_rotr(X,i)
as=ao+2
if uint32(as)<uint32(p){v=v+i
w=w+i
ao=as
goto F
}
at=0
if base.B2i32(an==1)==at{goto G
}
if p==0{goto H
}
x=t
y=g
au=0
I:av=4
bJ= *_i32(a,uint32(x-av))
bK= *_i32(a,uint32(y-av))
if bJ<bK{j=h
e=l
n=f
goto a
}
bL= *_i32(a,uint32(x))
bM= *_i32(a,uint32(y))
if bM<bL{j=h
e=l
n=f
goto a
}
aw=8
ax=au+2
if uint32(ax)<uint32(p){x=x+aw
y=y+aw
au=ax
goto I
}
d:aC=int32(*_u8(a,uint32(l0)+20))
if an!=0{aD=aC
goto e
}
I=float64(1)
switch aC-2{case 0:ba=I
goto f
case 1:a9=I
goto g
case 2:a8=I
goto h
case 3:goto J
default:bb=I
}
K:cQ= *_f32(a,uint32(b)+20)
cR= *_f32(a,uint32(b)+16)
af=base.F64_mul(bb,base.F64_promote_f32(base.F32_sub(cQ,cR)))
L:aE=base.B2i32(h==at)|base.F64_lt(af,f)
if aE!=0{goto M
}
a6=l
N:if aE!=0{goto O
}
bg=f
P:j=1
e=a6
n=bg
a:aF=V+1
if aF!=U{V=aF
h=j
l=e
f=n
goto E
}
if j!=0{ae=e
goto i
}
Y=int32(*_u8(a,uint32(l0)+21))
bO=int32(*_u8(a,uint32(l0)+23))
bP=int32(*_u8(a,uint32(l0)+22))
bQ=int32(*_u8(a,uint32(l0)+20))
B=bQ-2
C=0
ad=e
K=n
s=float64(0)
Q:d=u+C*bO
cc=int64(*_u8(a,uint32(d+5)))
cd=int64(*_u8(a,uint32(d+4)))
ce=int64(*_u8(a,uint32(d+6)))
cf=int64(*_u8(a,uint32(d+7)))
cg=int64(*_u8(a,uint32(d+8)))
ch=int64(*_u8(a,uint32(d+9)))
ci=int64(*_u8(a,uint32(d+10)))
cj=int64(*_u8(a,uint32(d+11)))
a7=cc<<48|cd<<56|ce<<40|cf<<32|cg<<24|ch<<16|ci<<8+cj
*_i64(a,uint32(b)+8)=a7
D=g
E=d+12
aG=0
R:aH=4
Z= *_i32(a,uint32(E))
aI=16
aJ= -16711936
k=8
*_i32(a,uint32(D-aH))=int32(uint32((Z^base.I32_rotr(Z,aI))&aJ)>>(uint(k)%32))^base.I32_rotr(Z,k)
aa= *_i32(a,uint32(E+aH))
*_i32(a,uint32(D))=int32(uint32((aa^base.I32_rotr(aa,aI))&aJ)>>(uint(k)%32))^base.I32_rotr(aa,k)
aK=aG+2
if uint32(aK)<uint32(Y){D=D+k
E=E+k
aG=aK
goto R
}
if bP==0{goto S
}
O=float64(1)
switch B{case 0:bn=O
goto j
case 1:bm=O
goto k
case 2:bl=O
goto l
case 3:goto T
default:bo=O
}
U:aR=b+20
cs=int64(*_i32(a,uint32(aR)))
ct=int64(*_i32(a,uint32(b)+16))
G=t
r=g
aS=0
V:aT= *_i32(a,uint32(r))
aU= *_i32(a,uint32(G))
if aU<aT{goto W
}
aV=aU
X: *_i32(a,uint32(r))=aV
aW=4
aX=r-aW
aY= *_i32(a,uint32(aX))
aZ= *_i32(a,uint32(G-aW))
if aY<aZ{goto Y
}
a0=aZ
Z: *_i32(a,uint32(aX))=a0
a1=8
a2=aS+2
if uint32(a2)<uint32(Y){G=G+a1
r=r+a1
aS=a2
goto V
}
P=float64(1)
switch B{case 0:bv=P
goto m
case 1:bu=P
goto n
case 2:bt=P
goto o
case 3:goto aa
default:bw=P
}
ab:cC=int64(*_i32(a,uint32(aR)))
cD=int64(*_i32(a,uint32(b)+16))
Q=base.F64_mul(bo,base.F64_convert_i64_s(cs-ct))
bx=base.F64_mul(bw,base.F64_convert_i64_s(cC-cD))
ac:ag=base.F64_sub(bx,Q)
if C==0{goto p
}
if base.F64_lt(ag,s)!=0{goto p
}
if base.F64_ne(ag,s)!=0{H=ad
ah=K
ai=s
goto q
}
if base.F64_gt(K,Q)==0{H=ad
ah=K
ai=s
goto q
}
p:H=a7
ah=Q
ai=ag
q:a3=C+1
if a3!=U{C=a3
ad=H
K=ah
s=ai
goto Q
}
ae=H
i:a4=Fn24230(m,l0,ae,o,b+56)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
bS=Fn24232(m,l0,o)
a=m.M
bT=m.ExcPending
if bT!=0{goto b
}
a5= *_i32(a,uint32(b)+56)
if a4==0{o=a5
T=T+1
goto B
}
ab=a4
ac=a5
c: *_i32(a,uint32(l3))=ac
m.G0=b- -64
return ab
b:return 0
C:ab=0
ac=o
goto c
D:ae=0
goto i
e:J=float64(1)
switch aD&255-2{case 0:be=J
goto r
case 1:bd=J
goto s
case 2:bc=J
goto t
case 3:goto ad
default:bf=J
}
ae:ca=int64(*_i32(a,uint32(b)+20))
cb=int64(*_i32(a,uint32(b)+16))
af=base.F64_mul(bf,base.F64_convert_i64_s(ca-cb))
goto L
H:bN=int32(*_u8(a,uint32(l0)+20))
aD=bN
goto e
af:z=t
A=g
ay=0
ag:az=4
cE= *_f32(a,uint32(z-az))
cF= *_f32(a,uint32(A-az))
if base.F32_lt(cE,cF)!=0{j=h
e=l
n=f
goto a
}
cG= *_f32(a,uint32(z))
cH= *_f32(a,uint32(A))
if base.F32_gt(cG,cH)!=0{j=h
e=l
n=f
goto a
}
aA=8
aB=ay+2
if uint32(aB)<uint32(p){z=z+aA
A=A+aA
ay=aB
goto ag
}
goto d
G:if p==0{goto d
}
goto af
f:cO= *_f32(a,uint32(b)+28)
cP= *_f32(a,uint32(b)+24)
bb=base.F64_mul(ba,base.F64_promote_f32(base.F32_sub(cO,cP)))
goto K
g:cM= *_f32(a,uint32(b)+36)
cN= *_f32(a,uint32(b)+32)
ba=base.F64_mul(a9,base.F64_promote_f32(base.F32_sub(cM,cN)))
goto f
h:cK= *_f32(a,uint32(b)+44)
cL= *_f32(a,uint32(b)+40)
a9=base.F64_mul(a8,base.F64_promote_f32(base.F32_sub(cK,cL)))
goto g
J:cI= *_f32(a,uint32(b)+52)
cJ= *_f32(a,uint32(b)+48)
a8=base.F64_promote_f32(base.F32_sub(cI,cJ))
goto h
r:b8=int64(*_i32(a,uint32(b)+28))
b9=int64(*_i32(a,uint32(b)+24))
bf=base.F64_mul(be,base.F64_convert_i64_s(b8-b9))
goto ae
s:b6=int64(*_i32(a,uint32(b)+36))
b7=int64(*_i32(a,uint32(b)+32))
be=base.F64_mul(bd,base.F64_convert_i64_s(b6-b7))
goto r
t:b4=int64(*_i32(a,uint32(b)+44))
b5=int64(*_i32(a,uint32(b)+40))
bd=base.F64_mul(bc,base.F64_convert_i64_s(b4-b5))
goto s
ad:b2=int64(*_i32(a,uint32(b)+52))
b3=int64(*_i32(a,uint32(b)+48))
bc=base.F64_convert_i64_s(b2-b3)
goto t
M:a6=bU<<48|bV<<56|bW<<40|bX<<32|bY<<24|bZ<<16|b0<<8+b1
goto N
O:bg=af
goto P
m:cA=int64(*_i32(a,uint32(b)+28))
cB=int64(*_i32(a,uint32(b)+24))
bw=base.F64_mul(bv,base.F64_convert_i64_s(cA-cB))
goto ab
n:cy=int64(*_i32(a,uint32(b)+36))
cz=int64(*_i32(a,uint32(b)+32))
bv=base.F64_mul(bu,base.F64_convert_i64_s(cy-cz))
goto m
o:cw=int64(*_i32(a,uint32(b)+44))
cx=int64(*_i32(a,uint32(b)+40))
bu=base.F64_mul(bt,base.F64_convert_i64_s(cw-cx))
goto n
aa:cu=int64(*_i32(a,uint32(b)+52))
cv=int64(*_i32(a,uint32(b)+48))
bt=base.F64_convert_i64_s(cu-cv)
goto o
u:da= *_f32(a,uint32(aL))
db= *_f32(a,uint32(b)+16)
Q=base.F64_mul(bk,base.F64_promote_f32(base.F32_sub(c0,c1)))
bx=base.F64_mul(bs,base.F64_promote_f32(base.F32_sub(da,db)))
goto ac
v:c8= *_f32(a,uint32(b)+28)
c9= *_f32(a,uint32(b)+24)
bs=base.F64_mul(br,base.F64_promote_f32(base.F32_sub(c8,c9)))
goto u
w:c6= *_f32(a,uint32(b)+36)
c7= *_f32(a,uint32(b)+32)
br=base.F64_mul(bq,base.F64_promote_f32(base.F32_sub(c6,c7)))
goto v
x:c4= *_f32(a,uint32(b)+44)
c5= *_f32(a,uint32(b)+40)
bq=base.F64_mul(bp,base.F64_promote_f32(base.F32_sub(c4,c5)))
goto w
ah:c2= *_f32(a,uint32(b)+52)
c3= *_f32(a,uint32(b)+48)
bp=base.F64_promote_f32(base.F32_sub(c2,c3))
goto x
S:L=float64(1)
switch B{case 0:bj=L
goto y
case 1:bi=L
goto z
case 2:bh=L
goto A
case 3:goto ai
default:bk=L
}
aj:aL=b+20
c0= *_f32(a,uint32(aL))
c1= *_f32(a,uint32(b)+16)
F=t
q=g
aM=0
ak:by= *_f32(a,uint32(q))
bz= *_f32(a,uint32(F))
if base.F32_gt(by,bz)!=0{goto al
}
bA=bz
am: *_f32(a,uint32(q))=bA
aN=4
aO=q-aN
bB= *_f32(a,uint32(aO))
bC= *_f32(a,uint32(F-aN))
if base.F32_lt(bB,bC)!=0{goto an
}
bD=bC
ao: *_f32(a,uint32(aO))=bD
aP=8
aQ=aM+2
if uint32(aQ)<uint32(Y){F=F+aP
q=q+aP
aM=aQ
goto ak
}
N=float64(1)
switch B{case 0:br=N
goto v
case 1:bq=N
goto w
case 2:bp=N
goto x
case 3:goto ah
default:bs=N
goto u
}
y:cY= *_f32(a,uint32(b)+28)
cZ= *_f32(a,uint32(b)+24)
bk=base.F64_mul(bj,base.F64_promote_f32(base.F32_sub(cY,cZ)))
goto aj
z:cW= *_f32(a,uint32(b)+36)
cX= *_f32(a,uint32(b)+32)
bj=base.F64_mul(bi,base.F64_promote_f32(base.F32_sub(cW,cX)))
goto y
A:cU= *_f32(a,uint32(b)+44)
cV= *_f32(a,uint32(b)+40)
bi=base.F64_mul(bh,base.F64_promote_f32(base.F32_sub(cU,cV)))
goto z
ai:cS= *_f32(a,uint32(b)+52)
cT= *_f32(a,uint32(b)+48)
bh=base.F64_promote_f32(base.F32_sub(cS,cT))
goto A
al:bA=by
goto am
an:bD=bB
goto ao
j:cq=int64(*_i32(a,uint32(b)+28))
cr=int64(*_i32(a,uint32(b)+24))
bo=base.F64_mul(bn,base.F64_convert_i64_s(cq-cr))
goto U
k:co=int64(*_i32(a,uint32(b)+36))
cp=int64(*_i32(a,uint32(b)+32))
bn=base.F64_mul(bm,base.F64_convert_i64_s(co-cp))
goto j
l:cm=int64(*_i32(a,uint32(b)+44))
cn=int64(*_i32(a,uint32(b)+40))
bm=base.F64_mul(bl,base.F64_convert_i64_s(cm-cn))
goto k
T:ck=int64(*_i32(a,uint32(b)+52))
cl=int64(*_i32(a,uint32(b)+48))
bl=base.F64_convert_i64_s(ck-cl)
goto l
W:aV=aT
goto X
Y:a0=aY
goto Z
}
func Fn24792(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bn,f3,z,x,d7,X,F,w,d,v,l,s,n,t,u,bo int32
var p,d8,d9,R,G,Y,b,S,C,c,Z,ea,f4,aa,ab,eb int32
var ac,ad,f5,T,D,f6,f7,bp,bq,ec,f8,ae,ed,H,f9,br int32
var ee,ef,eg,bs,eh,ei,ej,ek,el,af,em,en,bt,eo,U,ep int32
var A,eq,er,es,et,eu,ev,ew,ex,ey,ga,ez,eA,gb,eB,eC int32
var eD,B,I,gc,ag,bu,bv,bw,eE,gd,ge,gf,eF,bx,by,ah int32
var eG,ai,aj,ak,gg,gh,gi,eH,al,J,gj,am,bz,bA,bB,eI int32
var gk,gl,gm,eJ,bC,bD,an,eK,ao,ap,aq,gn,gp,gq,eL,ar int32
var K,gr,as,bE,bF,bG,eM,gs,gt,gu,eN,bH,bI,at,eO,au int32
var av,aw,gv,gw,gx,eP,ax,L,gy,ay,bJ,bK,bL,eQ,gz,gA int32
var gB,eR,bM,bN,az,eS,aA,aB,aC,gC,gD,gE,eT,aD,N,gF int32
var aE,bO,bP,bQ,eU,gG,gH,gI,eV,bR,bS,aF,eW,aG,aH,aI int32
var gJ,gK,gL,eX,aJ,O,gM,aK,bT,bU,bV,eY,gN,gO,gP,eZ int32
var bW,bX,aL,e0,aM,aN,aO,gQ,gR,gS,e1,aP,P,gT,aQ,bY int32
var bZ,b0,e2,gU,gV,gW,e3,b1,b2,aR,e4,aS,aT,aU,gX,gY int32
var gZ,e5,aV,b3,e6,b4,b5,b6,b7,e7,g0,g1,g2,e8,b8,b9 int32
var aW,e9,ca,cb,cc,g3,g4,g5,aX,cd,fa,ce,cf,cg,ch,fb int32
var g6,g7,g8,fc,ci,cj,aY,fd,ck,cl,cm,g9,ha,hb,aZ,cn int32
var fe,co,cp,cq,cr,ff,hc,hd,he,fg,cs,ct,a0,fh,cu,cv int32
var cw,hf,hg,hh,a1,cx,fi,cy,cz,cA,cB,fj,hi,hj,hk,fk int32
var cC,cD,a2,fl,cE,cF,cG,hl,hm,hn,a3,cH,fm,cI,cJ,cK int32
var cL,fn,ho,hp,hq,fo,cM,cN,a4,fp,cO,cP,cQ,hr,hs,ht int32
var a5,cR,fq,cS,cT,cU,cV,fr,hu,hv,hw,fs,cW,cX,a6,ft int32
var cY,cZ,c0,hx,hy,hz,a7,c1,fu,c2,c3,c4,c5,fv,hA,hB int32
var hC,fw,c6,c7,a8,fx,c8,c9,da,hD,hE,hF,a9,db,fy,dc int32
var dd,de,df,fz,hG,hH,hI,fA,dg,dh,ba,fB,di,dj,dk,hJ int32
var hK,hL,bb,dl,fC,dm,dn,do,dp,fD,hM,hN,hO,fE,dq,dr int32
var bc,fF,ds,dt,du,hP,hQ,hR,bd,dv,fG,dw,dx,dy,dz,fH int32
var hS,hT,hU,fI,dA,dB,be,fJ,dC,dD,dE,hV,hW,hX,bf,dF int32
var fK,dG,dH,dI,dJ,fL,hY,hZ,h0,fM,dK,dL,bg,fN,dM,dN int32
var dO,h1,h2,h3,bh,dP,fO,dQ,dR,dS,dT,fP,h4,h5,h6,fQ int32
var dU,dV,bi,fR,dW,dX,dY,h7,h8,h9,bj,bk,dZ,ia,ib,fS int32
var fT,ic,id,o,e,f,q,g,h,i,j,k,r,fU,Q,V int32
var W,E,bl,d0,d1,bm,ie,d2,d3,fV,fW,fX,d4,d5,ig,ih int32
var y int32
var fY,d6,fZ,ii,f0,f1,ij,f2 int64
_,_=f5,ie
bn=0
f3=m.G0
z=f3-16
m.G0=z
x= -1
d7=int32(*_u8(a,uint32(l0)))
if d7==bn{Q=x
V=x
W=x
E=x
bl=x
d0=x
d1=x
goto K
}
X=l0
F=d7
w=x
d=x
v= -1
l=x
s=x
n=x
t=x
u=x
bo=bn
p=bn
an:d8=F&223
if 245<uint32((F-58)&255){goto ao
}
if 229<uint32((F&-33-91)&255){goto ap
}
d9=X
aq:R=d9+1
G=int32(*_u8(a,uint32(R)))
Y=G& -33
if 229<uint32((Y-91)&255){b=R
S=Y
C=G
goto d
}
if G&255==0{b=R
S=Y
C=G
goto d
}
if uint32((G-58)&255)<246{d9=R
goto aq
}
b=R
S=Y
C=G
d:if uint32((S-65)&255)<=25{goto ar
}
if 9<uint32((C-48)&255){goto as
}
if s!= -1{goto c
}
aa=int32(*_u8(a,uint32(b)+1))
ab=255
eb=C&ab
ac=10
ad=48
f5=base.B2i32(uint32((aa-ad)&ab)<uint32(ac))
if uint32((aa-ad)&ab)<uint32(ac){goto at
}
T=eb-ad
au:if 23<T{goto c
}
if uint32((aa-ad)&ab)<uint32(ac){goto av
}
D=b+1
aw:f6=int32(*_u8(a,uint32(D)))
if f6!=58{goto c
}
f7=int32(*_u8(a,uint32(D)+1))
bp=f7-48
if 9<uint32(bp&255){goto c
}
bq=int32(*_u8(a,uint32(D)+2))
if 9<uint32((bq-48)&255){goto ax
}
ec=bp*10+bq-48
if 59<uint32(ec){goto c
}
f8=int32(*_u8(a,uint32(D)+3))
ae=ec
ed=f8
H=D+3
ay:if ed!=58{goto L
}
f9=int32(*_u8(a,uint32(H)+1))
br=f9-48
if 9<uint32(br&255){goto L
}
ee=int32(*_u8(a,uint32(H)+2))
if 9<uint32((ee-48)&255){goto az
}
ef=br*10+ee-48
if 61<=uint32(ef){goto c
}
o=H+3
e=w
f=d
q=v
g=l
h=ef
i=n
j=T
k=ae
r=p
a:fU=int32(*_u8(a,uint32(o)))
if fU==0{Q=e
V=f
W=g
E=h
bl=i
d0=j
d1=k
goto K
}
if uint32(bo)<5{X=o
F=fU
w=e
d=f
v=q
l=g
s=h
n=i
t=j
u=k
bo=bo+1
p=r
goto an
}
Q=e
V=f
W=g
E=h
bl=i
d0=j
d1=k
K:if V== -1{goto aA
}
if Q== -1{goto aB
}
if W<1583{goto aC
}
bm= -1
if 11<Q{y=bm
goto b
}
if 31<V{y=bm
goto b
}
ie=base.B2i32(E== -1)
if E== -1{goto aD
}
d2=d1
aE:if 59<d2{y=bm
goto b
}
if E== -1{goto aF
}
d3=E
aG:if 60<d3{y=bm
goto b
}
fV=0
if bl!= -1{goto aH
}
fW=fV
aI:if E== -1{goto aJ
}
fX=d0
aK:d4=2
ij=int64(*_i32(a,uint32(Q<<(uint(d4)%32))+uint32(_consts[160])))
d5=W-base.B2i32(Q<d4)
ig=base.I32_div_u_s(d5,int32(100))
ih=base.I32_div_u_s(d5,int32(400))
f2=60
*_i64(a,uint32(l1))=base.I64_extend_i32_s(fW)+base.I64_extend_i32_s(d3)+(base.I64_extend_i32_s(d2)+(base.I64_extend_i32_s(fX)+(ij+(base.I64_extend_i32_s(int32(uint32(d5)>>(uint(d4)%32))-ig+ih-477)+(base.I64_extend_i32_s(V)+base.I64_extend_i32_s(W-1970)*365)))*24)*f2)*f2-86400
y=fV
b:m.G0=z+16
return base.B2i32(y== -1)
ao:b=X
S=d8
C=F
goto d
ap:b=X
S=d8
C=F
goto d
e:if c==12{goto aL
}
if v!= -1{goto i
}
if 3<uint32(c){goto aM
}
if c!=3{goto f
}
B=24601520
aN:I= *_i32(a,uint32(B))
gc=Fn37997(m,I)
a=m.M
if gc!=c{goto M
}
if b==0{goto N
}
if I==0{goto N
}
ag=int32(*_u8(a,uint32(b)))
if c==0{goto aO
}
if ag==0{goto aP
}
bu=b+1
bv=I
bw=c
eE=ag
aQ:gd=int32(*_u8(a,uint32(eE)+uint32(_consts[161])))
ge=int32(*_u8(a,uint32(bv)))
gf=int32(*_u8(a,uint32(ge)+uint32(_consts[161])))
if gd!=gf{goto aR
}
eF=1
bx=bv+eF
by=bw-eF
ah=int32(*_u8(a,uint32(bu)))
if ah==0{ai=bx
aj=ah
ak=by
goto j
}
eG=1
if bw!=eG{bu=bu+eG
bv=bx
bw=by
eE=ah
goto aQ
}
ai=bx
aj=ah
ak=by
j:if ak==0{goto aS
}
gg=int32(*_u8(a,uint32(aj)+uint32(_consts[161])))
gh=int32(*_u8(a,uint32(ai)))
gi=int32(*_u8(a,uint32(gh)+uint32(_consts[161])))
al=base.B2i32(gg==gi)
k:if al==0{goto M
}
o=b+c
e=w
f=d
q=0
g=l
h=s
i=n
j=t
k=u
r=p
goto a
ar:c=0
Z=C
aT:if 26<=uint32((Z-97)&255){goto aU
}
if 11<uint32(c){goto e
}
aV:ea=1
f4=int32(*_u8(a,uint32(b+c+ea)))
c=c+ea
Z=f4
goto aT
aU:if base.I32_extend8_s(Z)<65{goto e
}
if 90<uint32(Z&255){goto e
}
if uint32(c)<12{goto aV
}
goto e
as:o=b
e=w
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
L:o=H
e=w
f=d
q=v
g=l
h=0
i=n
j=T
k=ae
r=p
goto a
c: *_i32(a,uint32(z)+4)=b
eg=z+4
bs=8
eh=z+bs
fY=0
*_i64(a,uint32(eh))=fY
ei= *_i32(a,uint32(eg))
ej=int32(*_u8(a,uint32(ei)))
if uint32((ej-58)&255)<246{bt=bs
goto O
}
ek=int32(*_u8(a,uint32(ej)+uint32(_consts[162])))
if ek==0{bt=bs
goto O
}
el=ek
af=ei+1
d6=fY
aW:fZ=base.I64_extend_i32_u(el)&15
ii=base.I64_div_s(99999999-fZ,int64(10))
if ii<d6{goto aX
}
f0=d6*10+fZ
em=int32(*_u8(a,uint32(af)))
if uint32((em-58)&255)<246{goto aY
}
en=int32(*_u8(a,uint32(em)+uint32(_consts[162])))
if en!=0{el=en
af=af+1
d6=f0
goto aW
}
aY: *_i32(a,uint32(eg))=af
*_i64(a,uint32(eh))=f0
bt=0
O:eo=bt
aZ:if eo!=0{goto l
}
U= *_i32(a,uint32(z)+4)
ep=U-b
f1= *_i64(a,uint32(z)+8)
A=base.I32_wrap_i64(f1)
if uint32(b)<=uint32(l0){goto g
}
if n!= -1{goto g
}
if ep!=4{goto g
}
if 1400<uint32(A){goto g
}
eq=int32(*_u8(a,uint32(b-1)))
switch eq-43{case 0,2:goto a0
default:}
h:if p!=0{goto P
}
if d!= -1{goto l
}
eB=1
if 31<=uint32(A-eB){goto P
}
o=U
e=w
f=A
q=v
g=l
h=s
i=n
j=t
k=u
r=eB
goto a
at:T=aa+eb*ac-528
goto au
av:D=b+2
goto aw
ax:ae=bp
ed=bq
H=D+2
goto ay
az:o=H+2
e=w
f=d
q=v
g=l
h=br
i=n
j=T
k=ae
r=p
goto a
l:y= -1
goto b
aX:eo=7
goto aZ
g:if ep!=8{goto h
}
if l!= -1{goto h
}
if w!= -1{goto h
}
if d!= -1{goto h
}
ey=100
ga=base.I32_rem_u_s(A,ey)
ez=10000
eA=base.I32_div_u_s(A,ez)
gb=base.I32_div_u_s((A-eA*ez)&65535,ey)
o=U
e=gb-1
f=ga
q=v
g=eA
h=s
i=n
j=t
k=u
r=p
goto a
a0:er=base.I32_wrap_i64(f1)
es=65535
et=100
eu=base.I32_div_u_s(er&es,et)
ev=60
ew=(eu*ev+(er-eu*et))&es*ev
if eq==43{goto a1
}
ex=ew
a2:o=U
e=w
f=d
q=v
g=l
h=s
i=ex
j=t
k=u
r=p
goto a
a1:ex=0-ew
goto a2
P:if l!= -1{goto l
}
if 70<A{goto a3
}
eC=2000
a4:if A<100{goto a5
}
eD=0
a6:o=U
e=w
f=d
q=v
g=eD+A
h=s
i=n
j=t
k=u
r=base.B2i32(d!= -1)
goto a
a3:eC=1900
goto a4
a5:eD=eC
goto a6
aL:y= -1
goto b
f:bk= -1
if n!=bk{y=bk
goto b
}
if 4<uint32(c){y=bk
goto b
}
dZ=z+8
if uint32(c)<5{goto a7
}
ib=0
*_u8(a,uint32(dZ))=uint8(ib)
a8:fS=8
fT=Fn37970(m,z+fS,24601632,69,fS,16296)
a=m.M
ic=m.ExcPending
if ic!=0{goto a9
}
if fT==0{y=bk
goto b
}
id=int32(*_i16(a,uint32(fT)+6))
o=b+c
e=w
f=d
q=v
g=l
h=s
i=id*60
j=t
k=u
r=p
goto a
i:if w!= -1{goto f
}
if c!=3{goto f
}
b3=8767790
e6=3
if b==0{goto ba
}
b4=int32(*_u8(a,uint32(b)))
if b4==0{goto bb
}
b5=b+1
b6=b3
b7=e6
e7=b4
bc:g0=int32(*_u8(a,uint32(e7)+uint32(_consts[161])))
g1=int32(*_u8(a,uint32(b6)))
g2=int32(*_u8(a,uint32(g1)+uint32(_consts[161])))
if g0!=g2{goto bd
}
e8=1
b8=b6+e8
b9=b7-e8
aW=int32(*_u8(a,uint32(b5)))
if aW==0{ca=b8
cb=aW
cc=b9
goto Q
}
e9=1
if b7!=e9{b5=b5+e9
b6=b8
b7=b9
e7=aW
goto bc
}
ca=b8
cb=aW
cc=b9
Q:if cc==0{goto be
}
g3=int32(*_u8(a,uint32(cb)+uint32(_consts[161])))
g4=int32(*_u8(a,uint32(ca)))
g5=int32(*_u8(a,uint32(g4)+uint32(_consts[161])))
aX=base.B2i32(g3==g5)
m:if aX!=0{goto bf
}
cd=9139541
fa=3
if b==0{goto bg
}
ce=int32(*_u8(a,uint32(b)))
if ce==0{goto bh
}
cf=b+1
cg=cd
ch=fa
fb=ce
bi:g6=int32(*_u8(a,uint32(fb)+uint32(_consts[161])))
g7=int32(*_u8(a,uint32(cg)))
g8=int32(*_u8(a,uint32(g7)+uint32(_consts[161])))
if g6!=g8{goto bj
}
fc=1
ci=cg+fc
cj=ch-fc
aY=int32(*_u8(a,uint32(cf)))
if aY==0{ck=ci
cl=aY
cm=cj
goto R
}
fd=1
if ch!=fd{cf=cf+fd
cg=ci
ch=cj
fb=aY
goto bi
}
ck=ci
cl=aY
cm=cj
R:if cm==0{goto bk
}
g9=int32(*_u8(a,uint32(cl)+uint32(_consts[161])))
ha=int32(*_u8(a,uint32(ck)))
hb=int32(*_u8(a,uint32(ha)+uint32(_consts[161])))
aZ=base.B2i32(g9==hb)
n:if aZ!=0{goto bl
}
cn=8685038
fe=3
if b==0{goto bm
}
co=int32(*_u8(a,uint32(b)))
if co==0{goto bn
}
cp=b+1
cq=cn
cr=fe
ff=co
bo:hc=int32(*_u8(a,uint32(ff)+uint32(_consts[161])))
hd=int32(*_u8(a,uint32(cq)))
he=int32(*_u8(a,uint32(hd)+uint32(_consts[161])))
if hc!=he{goto bp
}
fg=1
cs=cq+fg
ct=cr-fg
a0=int32(*_u8(a,uint32(cp)))
if a0==0{cu=cs
cv=a0
cw=ct
goto S
}
fh=1
if cr!=fh{cp=cp+fh
cq=cs
cr=ct
ff=a0
goto bo
}
cu=cs
cv=a0
cw=ct
S:if cw==0{goto bq
}
hf=int32(*_u8(a,uint32(cv)+uint32(_consts[161])))
hg=int32(*_u8(a,uint32(cu)))
hh=int32(*_u8(a,uint32(hg)+uint32(_consts[161])))
a1=base.B2i32(hf==hh)
o:if a1!=0{goto br
}
cx=8637738
fi=3
if b==0{goto bs
}
cy=int32(*_u8(a,uint32(b)))
if cy==0{goto bt
}
cz=b+1
cA=cx
cB=fi
fj=cy
bu:hi=int32(*_u8(a,uint32(fj)+uint32(_consts[161])))
hj=int32(*_u8(a,uint32(cA)))
hk=int32(*_u8(a,uint32(hj)+uint32(_consts[161])))
if hi!=hk{goto bv
}
fk=1
cC=cA+fk
cD=cB-fk
a2=int32(*_u8(a,uint32(cz)))
if a2==0{cE=cC
cF=a2
cG=cD
goto T
}
fl=1
if cB!=fl{cz=cz+fl
cA=cC
cB=cD
fj=a2
goto bu
}
cE=cC
cF=a2
cG=cD
T:if cG==0{goto bw
}
hl=int32(*_u8(a,uint32(cF)+uint32(_consts[161])))
hm=int32(*_u8(a,uint32(cE)))
hn=int32(*_u8(a,uint32(hm)+uint32(_consts[161])))
a3=base.B2i32(hl==hn)
p:if a3!=0{goto bx
}
cH=8424581
fm=3
if b==0{goto by
}
cI=int32(*_u8(a,uint32(b)))
if cI==0{goto bz
}
cJ=b+1
cK=cH
cL=fm
fn=cI
bA:ho=int32(*_u8(a,uint32(fn)+uint32(_consts[161])))
hp=int32(*_u8(a,uint32(cK)))
hq=int32(*_u8(a,uint32(hp)+uint32(_consts[161])))
if ho!=hq{goto bB
}
fo=1
cM=cK+fo
cN=cL-fo
a4=int32(*_u8(a,uint32(cJ)))
if a4==0{cO=cM
cP=a4
cQ=cN
goto U
}
fp=1
if cL!=fp{cJ=cJ+fp
cK=cM
cL=cN
fn=a4
goto bA
}
cO=cM
cP=a4
cQ=cN
U:if cQ==0{goto bC
}
hr=int32(*_u8(a,uint32(cP)+uint32(_consts[161])))
hs=int32(*_u8(a,uint32(cO)))
ht=int32(*_u8(a,uint32(hs)+uint32(_consts[161])))
a5=base.B2i32(hr==ht)
q:if a5!=0{goto bD
}
cR=8708729
fq=3
if b==0{goto bE
}
cS=int32(*_u8(a,uint32(b)))
if cS==0{goto bF
}
cT=b+1
cU=cR
cV=fq
fr=cS
bG:hu=int32(*_u8(a,uint32(fr)+uint32(_consts[161])))
hv=int32(*_u8(a,uint32(cU)))
hw=int32(*_u8(a,uint32(hv)+uint32(_consts[161])))
if hu!=hw{goto bH
}
fs=1
cW=cU+fs
cX=cV-fs
a6=int32(*_u8(a,uint32(cT)))
if a6==0{cY=cW
cZ=a6
c0=cX
goto V
}
ft=1
if cV!=ft{cT=cT+ft
cU=cW
cV=cX
fr=a6
goto bG
}
cY=cW
cZ=a6
c0=cX
V:if c0==0{goto bI
}
hx=int32(*_u8(a,uint32(cZ)+uint32(_consts[161])))
hy=int32(*_u8(a,uint32(cY)))
hz=int32(*_u8(a,uint32(hy)+uint32(_consts[161])))
a7=base.B2i32(hx==hz)
r:if a7!=0{goto bJ
}
c1=8784827
fu=3
if b==0{goto bK
}
c2=int32(*_u8(a,uint32(b)))
if c2==0{goto bL
}
c3=b+1
c4=c1
c5=fu
fv=c2
bM:hA=int32(*_u8(a,uint32(fv)+uint32(_consts[161])))
hB=int32(*_u8(a,uint32(c4)))
hC=int32(*_u8(a,uint32(hB)+uint32(_consts[161])))
if hA!=hC{goto bN
}
fw=1
c6=c4+fw
c7=c5-fw
a8=int32(*_u8(a,uint32(c3)))
if a8==0{c8=c6
c9=a8
da=c7
goto W
}
fx=1
if c5!=fx{c3=c3+fx
c4=c6
c5=c7
fv=a8
goto bM
}
c8=c6
c9=a8
da=c7
W:if da==0{goto bO
}
hD=int32(*_u8(a,uint32(c9)+uint32(_consts[161])))
hE=int32(*_u8(a,uint32(c8)))
hF=int32(*_u8(a,uint32(hE)+uint32(_consts[161])))
a9=base.B2i32(hD==hF)
s:if a9!=0{goto bP
}
db=8835925
fy=3
if b==0{goto bQ
}
dc=int32(*_u8(a,uint32(b)))
if dc==0{goto bR
}
dd=b+1
de=db
df=fy
fz=dc
bS:hG=int32(*_u8(a,uint32(fz)+uint32(_consts[161])))
hH=int32(*_u8(a,uint32(de)))
hI=int32(*_u8(a,uint32(hH)+uint32(_consts[161])))
if hG!=hI{goto bT
}
fA=1
dg=de+fA
dh=df-fA
ba=int32(*_u8(a,uint32(dd)))
if ba==0{di=dg
dj=ba
dk=dh
goto X
}
fB=1
if df!=fB{dd=dd+fB
de=dg
df=dh
fz=ba
goto bS
}
di=dg
dj=ba
dk=dh
X:if dk==0{goto bU
}
hJ=int32(*_u8(a,uint32(dj)+uint32(_consts[161])))
hK=int32(*_u8(a,uint32(di)))
hL=int32(*_u8(a,uint32(hK)+uint32(_consts[161])))
bb=base.B2i32(hJ==hL)
t:if bb!=0{goto bV
}
dl=8693985
fC=3
if b==0{goto bW
}
dm=int32(*_u8(a,uint32(b)))
if dm==0{goto bX
}
dn=b+1
do=dl
dp=fC
fD=dm
bY:hM=int32(*_u8(a,uint32(fD)+uint32(_consts[161])))
hN=int32(*_u8(a,uint32(do)))
hO=int32(*_u8(a,uint32(hN)+uint32(_consts[161])))
if hM!=hO{goto bZ
}
fE=1
dq=do+fE
dr=dp-fE
bc=int32(*_u8(a,uint32(dn)))
if bc==0{ds=dq
dt=bc
du=dr
goto Y
}
fF=1
if dp!=fF{dn=dn+fF
do=dq
dp=dr
fD=bc
goto bY
}
ds=dq
dt=bc
du=dr
Y:if du==0{goto b0
}
hP=int32(*_u8(a,uint32(dt)+uint32(_consts[161])))
hQ=int32(*_u8(a,uint32(ds)))
hR=int32(*_u8(a,uint32(hQ)+uint32(_consts[161])))
bd=base.B2i32(hP==hR)
u:if bd!=0{goto b1
}
dv=8524100
fG=3
if b==0{goto b2
}
dw=int32(*_u8(a,uint32(b)))
if dw==0{goto b3
}
dx=b+1
dy=dv
dz=fG
fH=dw
b4:hS=int32(*_u8(a,uint32(fH)+uint32(_consts[161])))
hT=int32(*_u8(a,uint32(dy)))
hU=int32(*_u8(a,uint32(hT)+uint32(_consts[161])))
if hS!=hU{goto b5
}
fI=1
dA=dy+fI
dB=dz-fI
be=int32(*_u8(a,uint32(dx)))
if be==0{dC=dA
dD=be
dE=dB
goto Z
}
fJ=1
if dz!=fJ{dx=dx+fJ
dy=dA
dz=dB
fH=be
goto b4
}
dC=dA
dD=be
dE=dB
Z:if dE==0{goto b6
}
hV=int32(*_u8(a,uint32(dD)+uint32(_consts[161])))
hW=int32(*_u8(a,uint32(dC)))
hX=int32(*_u8(a,uint32(hW)+uint32(_consts[161])))
bf=base.B2i32(hV==hX)
v:if bf!=0{goto b7
}
dF=8437636
fK=3
if b==0{goto b8
}
dG=int32(*_u8(a,uint32(b)))
if dG==0{goto b9
}
dH=b+1
dI=dF
dJ=fK
fL=dG
ca:hY=int32(*_u8(a,uint32(fL)+uint32(_consts[161])))
hZ=int32(*_u8(a,uint32(dI)))
h0=int32(*_u8(a,uint32(hZ)+uint32(_consts[161])))
if hY!=h0{goto cb
}
fM=1
dK=dI+fM
dL=dJ-fM
bg=int32(*_u8(a,uint32(dH)))
if bg==0{dM=dK
dN=bg
dO=dL
goto aa
}
fN=1
if dJ!=fN{dH=dH+fN
dI=dK
dJ=dL
fL=bg
goto ca
}
dM=dK
dN=bg
dO=dL
aa:if dO==0{goto cc
}
h1=int32(*_u8(a,uint32(dN)+uint32(_consts[161])))
h2=int32(*_u8(a,uint32(dM)))
h3=int32(*_u8(a,uint32(h2)+uint32(_consts[161])))
bh=base.B2i32(h1==h3)
w:if bh!=0{goto cd
}
dP=9116452
fO=3
if b==0{goto ce
}
dQ=int32(*_u8(a,uint32(b)))
if dQ==0{goto cf
}
dR=b+1
dS=dP
dT=fO
fP=dQ
cg:h4=int32(*_u8(a,uint32(fP)+uint32(_consts[161])))
h5=int32(*_u8(a,uint32(dS)))
h6=int32(*_u8(a,uint32(h5)+uint32(_consts[161])))
if h4!=h6{goto ch
}
fQ=1
dU=dS+fQ
dV=dT-fQ
bi=int32(*_u8(a,uint32(dR)))
if bi==0{dW=dU
dX=bi
dY=dV
goto ab
}
fR=1
if dT!=fR{dR=dR+fR
dS=dU
dT=dV
fP=bi
goto cg
}
dW=dU
dX=bi
dY=dV
ab:if dY==0{goto ci
}
h7=int32(*_u8(a,uint32(dX)+uint32(_consts[161])))
h8=int32(*_u8(a,uint32(dW)))
h9=int32(*_u8(a,uint32(h8)+uint32(_consts[161])))
bj=base.B2i32(h7==h9)
x:if bj==0{goto f
}
o=b+c
e=11
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
M:J= *_i32(a,uint32(B)+4)
gj=Fn37997(m,J)
a=m.M
if gj!=c{goto ac
}
if b==0{goto ad
}
if J==0{goto ad
}
am=int32(*_u8(a,uint32(b)))
if c==0{goto cj
}
if am==0{goto ck
}
bz=b+1
bA=J
bB=c
eI=am
cl:gk=int32(*_u8(a,uint32(eI)+uint32(_consts[161])))
gl=int32(*_u8(a,uint32(bA)))
gm=int32(*_u8(a,uint32(gl)+uint32(_consts[161])))
if gk!=gm{goto cm
}
eJ=1
bC=bA+eJ
bD=bB-eJ
an=int32(*_u8(a,uint32(bz)))
if an==0{ao=bC
ap=an
aq=bD
goto y
}
eK=1
if bB!=eK{bz=bz+eK
bA=bC
bB=bD
eI=an
goto cl
}
ao=bC
ap=an
aq=bD
y:if aq==0{goto cn
}
gn=int32(*_u8(a,uint32(ap)+uint32(_consts[161])))
gp=int32(*_u8(a,uint32(ao)))
gq=int32(*_u8(a,uint32(gp)+uint32(_consts[161])))
ar=base.B2i32(gn==gq)
z:if ar==0{goto ac
}
o=b+c
e=w
f=d
q=1
g=l
h=s
i=n
j=t
k=u
r=p
goto a
aM:B=24601600
goto aN
N:eH=0
al=base.B2i32(b|I==eH)&base.B2i32(c!=eH)
goto k
aO:ai=I
aj=ag
ak=c
goto j
aP:ai=I
aj=ag
ak=c
goto j
aR:al=0
goto k
aS:al=1
goto k
ac:K= *_i32(a,uint32(B)+8)
gr=Fn37997(m,K)
a=m.M
if gr!=c{goto ae
}
if b==0{goto af
}
if K==0{goto af
}
as=int32(*_u8(a,uint32(b)))
if c==0{goto co
}
if as==0{goto cp
}
bE=b+1
bF=K
bG=c
eM=as
cq:gs=int32(*_u8(a,uint32(eM)+uint32(_consts[161])))
gt=int32(*_u8(a,uint32(bF)))
gu=int32(*_u8(a,uint32(gt)+uint32(_consts[161])))
if gs!=gu{goto cr
}
eN=1
bH=bF+eN
bI=bG-eN
at=int32(*_u8(a,uint32(bE)))
if at==0{au=bH
av=at
aw=bI
goto A
}
eO=1
if bG!=eO{bE=bE+eO
bF=bH
bG=bI
eM=at
goto cq
}
au=bH
av=at
aw=bI
A:if aw==0{goto cs
}
gv=int32(*_u8(a,uint32(av)+uint32(_consts[161])))
gw=int32(*_u8(a,uint32(au)))
gx=int32(*_u8(a,uint32(gw)+uint32(_consts[161])))
ax=base.B2i32(gv==gx)
B:if ax==0{goto ae
}
o=b+c
e=w
f=d
q=2
g=l
h=s
i=n
j=t
k=u
r=p
goto a
ad:eL=0
ar=base.B2i32(b|J==eL)&base.B2i32(c!=eL)
goto z
cj:ao=J
ap=am
aq=c
goto y
ck:ao=J
ap=am
aq=c
goto y
cm:ar=0
goto z
cn:ar=1
goto z
ae:L= *_i32(a,uint32(B)+12)
gy=Fn37997(m,L)
a=m.M
if gy!=c{goto ag
}
if b==0{goto ah
}
if L==0{goto ah
}
ay=int32(*_u8(a,uint32(b)))
if c==0{goto ct
}
if ay==0{goto cu
}
bJ=b+1
bK=L
bL=c
eQ=ay
cv:gz=int32(*_u8(a,uint32(eQ)+uint32(_consts[161])))
gA=int32(*_u8(a,uint32(bK)))
gB=int32(*_u8(a,uint32(gA)+uint32(_consts[161])))
if gz!=gB{goto cw
}
eR=1
bM=bK+eR
bN=bL-eR
az=int32(*_u8(a,uint32(bJ)))
if az==0{aA=bM
aB=az
aC=bN
goto C
}
eS=1
if bL!=eS{bJ=bJ+eS
bK=bM
bL=bN
eQ=az
goto cv
}
aA=bM
aB=az
aC=bN
C:if aC==0{goto cx
}
gC=int32(*_u8(a,uint32(aB)+uint32(_consts[161])))
gD=int32(*_u8(a,uint32(aA)))
gE=int32(*_u8(a,uint32(gD)+uint32(_consts[161])))
aD=base.B2i32(gC==gE)
D:if aD==0{goto ag
}
o=b+c
e=w
f=d
q=3
g=l
h=s
i=n
j=t
k=u
r=p
goto a
af:eP=0
ax=base.B2i32(b|K==eP)&base.B2i32(c!=eP)
goto B
co:au=K
av=as
aw=c
goto A
cp:au=K
av=as
aw=c
goto A
cr:ax=0
goto B
cs:ax=1
goto B
ag:N= *_i32(a,uint32(B)+16)
gF=Fn37997(m,N)
a=m.M
if gF!=c{goto ai
}
if b==0{goto aj
}
if N==0{goto aj
}
aE=int32(*_u8(a,uint32(b)))
if c==0{goto cy
}
if aE==0{goto cz
}
bO=b+1
bP=N
bQ=c
eU=aE
cA:gG=int32(*_u8(a,uint32(eU)+uint32(_consts[161])))
gH=int32(*_u8(a,uint32(bP)))
gI=int32(*_u8(a,uint32(gH)+uint32(_consts[161])))
if gG!=gI{goto cB
}
eV=1
bR=bP+eV
bS=bQ-eV
aF=int32(*_u8(a,uint32(bO)))
if aF==0{aG=bR
aH=aF
aI=bS
goto E
}
eW=1
if bQ!=eW{bO=bO+eW
bP=bR
bQ=bS
eU=aF
goto cA
}
aG=bR
aH=aF
aI=bS
E:if aI==0{goto cC
}
gJ=int32(*_u8(a,uint32(aH)+uint32(_consts[161])))
gK=int32(*_u8(a,uint32(aG)))
gL=int32(*_u8(a,uint32(gK)+uint32(_consts[161])))
aJ=base.B2i32(gJ==gL)
F:if aJ==0{goto ai
}
o=b+c
e=w
f=d
q=4
g=l
h=s
i=n
j=t
k=u
r=p
goto a
ah:eT=0
aD=base.B2i32(b|L==eT)&base.B2i32(c!=eT)
goto D
ct:aA=L
aB=ay
aC=c
goto C
cu:aA=L
aB=ay
aC=c
goto C
cw:aD=0
goto D
cx:aD=1
goto D
ai:O= *_i32(a,uint32(B)+20)
gM=Fn37997(m,O)
a=m.M
if gM!=c{goto ak
}
if b==0{goto al
}
if O==0{goto al
}
aK=int32(*_u8(a,uint32(b)))
if c==0{goto cD
}
if aK==0{goto cE
}
bT=b+1
bU=O
bV=c
eY=aK
cF:gN=int32(*_u8(a,uint32(eY)+uint32(_consts[161])))
gO=int32(*_u8(a,uint32(bU)))
gP=int32(*_u8(a,uint32(gO)+uint32(_consts[161])))
if gN!=gP{goto cG
}
eZ=1
bW=bU+eZ
bX=bV-eZ
aL=int32(*_u8(a,uint32(bT)))
if aL==0{aM=bW
aN=aL
aO=bX
goto G
}
e0=1
if bV!=e0{bT=bT+e0
bU=bW
bV=bX
eY=aL
goto cF
}
aM=bW
aN=aL
aO=bX
G:if aO==0{goto cH
}
gQ=int32(*_u8(a,uint32(aN)+uint32(_consts[161])))
gR=int32(*_u8(a,uint32(aM)))
gS=int32(*_u8(a,uint32(gR)+uint32(_consts[161])))
aP=base.B2i32(gQ==gS)
H:if aP==0{goto ak
}
o=b+c
e=w
f=d
q=5
g=l
h=s
i=n
j=t
k=u
r=p
goto a
aj:eX=0
aJ=base.B2i32(b|N==eX)&base.B2i32(c!=eX)
goto F
cy:aG=N
aH=aE
aI=c
goto E
cz:aG=N
aH=aE
aI=c
goto E
cB:aJ=0
goto F
cC:aJ=1
goto F
ak:P= *_i32(a,uint32(B)+24)
gT=Fn37997(m,P)
a=m.M
if gT!=c{goto i
}
if b==0{goto am
}
if P==0{goto am
}
aQ=int32(*_u8(a,uint32(b)))
if c==0{goto cI
}
if aQ==0{goto cJ
}
bY=b+1
bZ=P
b0=c
e2=aQ
cK:gU=int32(*_u8(a,uint32(e2)+uint32(_consts[161])))
gV=int32(*_u8(a,uint32(bZ)))
gW=int32(*_u8(a,uint32(gV)+uint32(_consts[161])))
if gU!=gW{goto cL
}
e3=1
b1=bZ+e3
b2=b0-e3
aR=int32(*_u8(a,uint32(bY)))
if aR==0{aS=b1
aT=aR
aU=b2
goto I
}
e4=1
if b0!=e4{bY=bY+e4
bZ=b1
b0=b2
e2=aR
goto cK
}
aS=b1
aT=aR
aU=b2
I:if aU==0{goto cM
}
gX=int32(*_u8(a,uint32(aT)+uint32(_consts[161])))
gY=int32(*_u8(a,uint32(aS)))
gZ=int32(*_u8(a,uint32(gY)+uint32(_consts[161])))
aV=base.B2i32(gX==gZ)
J:if aV==0{goto i
}
o=b+c
e=w
f=d
q=6
g=l
h=s
i=n
j=t
k=u
r=p
goto a
al:e1=0
aP=base.B2i32(b|O==e1)&base.B2i32(c!=e1)
goto H
cD:aM=O
aN=aK
aO=c
goto G
cE:aM=O
aN=aK
aO=c
goto G
cG:aP=0
goto H
cH:aP=1
goto H
am:e5=0
aV=base.B2i32(b|P==e5)&base.B2i32(c!=e5)
goto J
cI:aS=P
aT=aQ
aU=c
goto I
cJ:aS=P
aT=aQ
aU=c
goto I
cL:aV=0
goto J
cM:aV=1
goto J
ba:aX=base.B2i32(b|b3==0)&1
goto m
bb:ca=b3
cb=b4
cc=e6
goto Q
bd:aX=0
goto m
be:aX=1
goto m
bf:o=b+c
e=0
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
bg:aZ=base.B2i32(b|cd==0)&1
goto n
bh:ck=cd
cl=ce
cm=fa
goto R
bj:aZ=0
goto n
bk:aZ=1
goto n
bl:o=b+c
e=1
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
bm:a1=base.B2i32(b|cn==0)&1
goto o
bn:cu=cn
cv=co
cw=fe
goto S
bp:a1=0
goto o
bq:a1=1
goto o
br:o=b+c
e=2
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
bs:a3=base.B2i32(b|cx==0)&1
goto p
bt:cE=cx
cF=cy
cG=fi
goto T
bv:a3=0
goto p
bw:a3=1
goto p
bx:o=b+c
e=3
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
by:a5=base.B2i32(b|cH==0)&1
goto q
bz:cO=cH
cP=cI
cQ=fm
goto U
bB:a5=0
goto q
bC:a5=1
goto q
bD:o=b+c
e=4
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
bE:a7=base.B2i32(b|cR==0)&1
goto r
bF:cY=cR
cZ=cS
c0=fq
goto V
bH:a7=0
goto r
bI:a7=1
goto r
bJ:o=b+c
e=5
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
bK:a9=base.B2i32(b|c1==0)&1
goto s
bL:c8=c1
c9=c2
da=fu
goto W
bN:a9=0
goto s
bO:a9=1
goto s
bP:o=b+c
e=6
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
bQ:bb=base.B2i32(b|db==0)&1
goto t
bR:di=db
dj=dc
dk=fy
goto X
bT:bb=0
goto t
bU:bb=1
goto t
bV:o=b+c
e=7
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
bW:bd=base.B2i32(b|dl==0)&1
goto u
bX:ds=dl
dt=dm
du=fC
goto Y
bZ:bd=0
goto u
b0:bd=1
goto u
b1:o=b+c
e=8
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
b2:bf=base.B2i32(b|dv==0)&1
goto v
b3:dC=dv
dD=dw
dE=fG
goto Z
b5:bf=0
goto v
b6:bf=1
goto v
b7:o=b+c
e=9
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
b8:bh=base.B2i32(b|dF==0)&1
goto w
b9:dM=dF
dN=dG
dO=fK
goto aa
cb:bh=0
goto w
cc:bh=1
goto w
cd:o=b+c
e=10
f=d
q=v
g=l
h=s
i=n
j=t
k=u
r=p
goto a
ce:bj=base.B2i32(b|dP==0)&1
goto x
cf:dW=dP
dX=dQ
dY=fO
goto ab
ch:bj=0
goto x
ci:bj=1
goto x
a7:if c!=0{goto cN
}
cO:ia=0
*_u8(a,uint32(dZ+c))=uint8(ia)
goto a8
cN:base.MemoryCopy(m,dZ,b,c)
goto cO
a9:return 0
aA:y= -1
goto b
aB:y= -1
goto b
aC:y= -1
goto b
aD:d2=0
goto aE
aF:d3=0
goto aG
aH:fW=bl
goto aI
aJ:fX=0
goto aK
}
func Fn29238(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var jf,jg,jh,u,eL,ji,b,az,jj,jk,jl,jm,eM,eN,eO,jn int32
var jo,eP,bj,eQ,jp,jq,jr,aA,eR,bk,eS,eT,bl,bm,bn,js int32
var O,jt,eU,eV,bo,eW,ju,jv,bp,bq,br,jw,jx,P,jy,jz int32
var aB,aC,bs,eX,bt,jA,eY,F,eZ,c,e0,bu,jB,jC,e1,e2 int32
var aD,jD,jE,jF,jG,e3,e4,e5,jH,jI,e6,bv,e7,jJ,jK,jL int32
var aE,e8,bw,e9,fa,bx,by,bz,jM,Q,jN,fb,fc,bA,fd,jO int32
var jP,bB,bC,bD,jQ,jR,R,jS,jT,aF,aG,bE,fe,bF,jU,jV int32
var v,ff,d,fg,bG,jW,jX,fh,fi,aH,jY,jZ,j0,j1,fj,fk int32
var fl,j2,j3,fm,bH,fn,j4,j5,j6,aI,fo,bI,fp,fq,bJ,bK int32
var bL,j7,S,j8,fr,fs,bM,ft,j9,ka,bN,bO,bP,kb,kc,T int32
var kd,ke,fu,bQ,kf,kg,w,kh,e,fv,bR,ki,kj,fw,fx,aJ int32
var kk,kl,km,kn,fy,fz,fA,ko,kp,fB,bS,fC,kq,kr,ks,aK int32
var fD,bT,fE,fF,bU,bV,bW,kt,U,ku,fG,fH,bX,fI,kv,kw int32
var bY,bZ,b0,kx,ky,V,kz,kA,b1,kB,kC,x,kD,f,fJ,b2 int32
var kE,kF,fK,fL,aL,kG,kH,kI,kJ,fM,fN,fO,kK,kL,fP,b3 int32
var fQ,kM,kN,kO,aM,fR,b4,fS,fT,b5,b6,b7,kP,W,kQ,fU int32
var fV,b8,fW,kR,kS,b9,ca,cb,kT,kU,X,kV,kW,cc,kX,kY int32
var y,kZ,g,fX,cd,k0,k1,fY,fZ,aN,k2,k3,k4,k5,f0,f1 int32
var f2,k6,k7,f3,ce,f4,k8,k9,la,aO,f5,cf,f6,f7,cg,ch int32
var ci,lb,Y,lc,f8,f9,cj,ga,ld,le,ck,cl,cm,lf,lg,Z int32
var lh,li,cn,lj,gb,G,lk,h,gc,co,ll,lm,gd,ge,aP,ln int32
var lo,lp,lq,gf,gg,gh,lr,ls,gi,cp,gj,lt,lu,lv,aQ,gk int32
var cq,gl,gm,cr,cs,ct,lw,aa,lx,gn,gp,cu,gq,ly,lz,cv int32
var cw,cx,lA,lB,ab,lC,lD,cy,lE,lF,z,lG,i,gr,cz,lH int32
var lI,gs,gt,aR,lJ,lK,lL,lM,gu,gv,gw,lN,lO,gx,cA,gy int32
var lP,lQ,lR,aS,gz,cB,gA,gB,cC,cD,cE,lS,ac,lT,gC,gD int32
var cF,gE,lU,lV,cG,cH,cI,lW,lX,ad,lY,lZ,cJ,l4,gF,H int32
var l5,j,gG,cK,l6,l7,gH,gI,aT,l8,l9,ma,mb,gJ,gK,gL int32
var mc,md,gM,cL,gN,me,mf,mg,aU,gO,cM,gP,gQ,cN,cO,cP int32
var mh,ae,mi,gR,gS,cQ,gT,mj,mk,cR,cS,cT,ml,mm,af,mn int32
var mo,cU,mp,mq,A,mr,k,gU,cV,ms,mt,gV,gW,aV,mu,mv int32
var mw,mx,gX,gY,gZ,my,mz,g0,cW,g1,mA,mB,mC,aW,g2,cX int32
var g3,g4,cY,cZ,c0,mD,ag,mE,g5,g6,c1,g7,mF,mG,c2,c3 int32
var c4,mH,mI,ah,mJ,mK,c5,mL,g8,I,mM,l,g9,c6,mN,mO int32
var ha,hb,aX,mP,mQ,mR,mS,hc,hd,he,mT,mU,hf,c7,hg,mV int32
var mW,mX,aY,hh,c8,hi,hj,c9,da,db,mY,ai,mZ,hk,hl,dc int32
var hm,m0,m1,dd,de,df,m2,m3,aj,m4,m5,dg,m6,m7,B,m8 int32
var n,hn,dh,m9,na,ho,hp,aZ,nb,nc,nd,ne,hq,hr,hs,nf int32
var ng,ht,di,hu,nh,ni,nj,a0,hv,dj,hw,hx,dk,dl,dm,nk int32
var ak,nl,hy,hz,dn,hA,nm,nn,do,dp,dq,no,np,al,nq,nr int32
var ns,J,a1,a2,am,hB,hC,hD,a3,a4,dr,nt,nu,C,ds,o int32
var dt,nv,nw,hE,hF,a5,hG,nx,ny,nz,hH,hI,hJ,nA,nB,hK int32
var du,hL,nC,nD,nE,a6,dv,hM,hN,dw,dx,dy,nF,an,nG,hO int32
var hP,dz,hQ,nH,nI,dA,dB,dC,nJ,nK,ao,nL,nM,dD,nN,hR int32
var K,nO,p,hS,dE,nP,nQ,hT,hU,a7,nR,nS,nT,nU,hV,hW int32
var hX,nV,nW,hY,dF,hZ,nX,nY,nZ,a8,h0,dG,h1,h2,dH,dI int32
var dJ,n0,ap,n1,h3,h4,dK,h5,n2,n3,dL,dM,dN,n4,n5,aq int32
var n6,n7,n8,n9,oa,dO,ob,h6,L,oc,q,h7,dP,od,oe,h8 int32
var h9,a9,of,og,oh,oi,ia,ib,ic,oj,ok,id,dQ,ie,ol,om int32
var on,ba,ig,dR,ih,ii,dS,dT,dU,oo,ar,op,ij,ik,dV,il int32
var oq,or,dW,dX,dY,os,ot,as,ou,ov,dZ,ow,ox,D,oy,r int32
var im,d0,oz,oA,in,io,bb,oB,oC,oD,oE,ip,iq,ir,oF,oG int32
var is,d1,it,oH,oI,oJ,bc,iu,d2,iv,iw,d3,d4,d5,oK,at int32
var oL,ix,iy,d6,iz,oM,oN,d7,d8,d9,oO,oP,au,oQ,oR,oS int32
var iA,N,iB,oT,s,bd,oU,oV,oW,oX,iC,iD,iE,oY,oZ,iF int32
var ea,iG,o0,o1,o2,be,iH,eb,iI,iJ,ec,ed,ee,o3,av,o4 int32
var iK,iL,ef,iM,o5,o6,eg,eh,ei,o7,o8,aw,o9,pa,bf,ej int32
var bg,iN,pb,pc,E,iO,pd,t,bh,pe,pf,pg,ph,iP,iQ,iR int32
var pi,pj,iS,ek,iT,pk,pl,pm,bi,iU,el,iV,iW,em,en,eo int32
var pn,ax,po,iX,iY,ep,iZ,pp,pq,eq,er,es,pr,ps,ay,pt int32
var pu,i0 int32
var et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,i1,pv,i2,pw int64
var i3,i4,i5,i6,i7,i8,px,i9,py,ja,jb,jc,jd,je,pz,pA int64
var eF,eG,eH,eI,eJ,eK int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=jj,jD,jY,kG,k2,ln,lJ,l8,mu,mP,nb,nR,of,oB,oU,pe
jf=int32(*_u8(a,uint32(l3)+1))
switch jf{case 0:goto b
case 1:goto c
case 2:goto d
case 3:goto e
case 4:goto f
case 5:goto g
case 6:goto h
case 7:goto i
case 8:goto j
case 9:goto k
case 10:goto l
case 11:goto m
case 12:goto n
case 13:goto o
case 14:goto p
case 15:goto q
case 16:goto r
case 17:goto s
case 18:goto t
default:}
u:return
t:pb= *_i32(a,uint32(l3)+8)
pc=m.G0
E=pc-4160
m.G0=E
iO=0
pd=18
t=E+12
*_u8(a,uint32(t))=uint8(pd)
*_i32(a,uint32(t)+8)=iO
*_i32(a,uint32(t)+4)=iO
bh=2
pe=72
pf= *(*int32)(unsafe.Add(a,_consts[177]))
*_i32(a,uint32(t)+12)=pf
eK=0
*_i64(a,uint32(t)+34)=eK
*_i64(a,uint32(t)+26)=eK
*_i64(a,uint32(t)+18)=eK
pg=int32(*(*uint8)(unsafe.Add(a,_consts[166])))
ph= *(*int32)(unsafe.Add(a,_consts[178]))
iP=ph-bh
iQ=25278320
iR=int32(*_u8(a,uint32(pg+(iP<<(uint(bh)%32)+iQ))))
*_u8(a,uint32(t)+43)=uint8(iR)
pi=int32(*(*uint8)(unsafe.Add(a,_consts[168])))
pj= *(*int32)(unsafe.Add(a,_consts[179]))
iS=pj-bh
ek=int32(*_u8(a,uint32(pi+(iS<<(uint(bh)%32)+iQ))))
*_u8(a,uint32(t)+42)=uint8(ek)
iT=iP*5+iS
pk=int32(*_u8(a,uint32(iT)+uint32(_consts[170])))
*_u8(a,uint32(t)+17)=uint8(pk)
pl=int32(*_u8(a,uint32(iT)+uint32(_consts[171])))
*_u8(a,uint32(t)+16)=uint8(pl)
pm=int32(*_i8(a,uint32(iR)+uint32(_consts[172])))
*_i32(a,uint32(t)+48)=pm
bi=int32(*_i8(a,uint32(ek)+uint32(_consts[172])))
*_i32(a,uint32(t)+44)=bi
iU=0
if iU<bi{goto v
}
el=iU
w:if 12<=el{goto x
}
iV=el
y:iW= *_i32(a,uint32(ek<<2)+uint32(_consts[173]))
em=iV
en=E+30
eo=iW
z:if em!=0{goto A
}
iX= *_i32(a,uint32(t)+48)
iY=0
if iY<iX{goto B
}
ep=iY
C:if 12<=ep{goto D
}
iZ=ep
E:pp=int32(*_u8(a,uint32(t)+43))
pq= *_i32(a,uint32(pp<<2)+uint32(_consts[173]))
eq=iZ
er=E+42
es=pq
F:if eq!=0{goto G
}
Fn29235(m,l0,l1,l2,E+12,E- -64,pb)
a=m.M
pu=m.ExcPending
if pu!=0{goto a
}
i0=2048
base.MemoryFill(m,l1+i0,int32(0),i0)
m.G0=E+4160
goto u
s:oS= *_i32(a,uint32(l3)+8)
iA=m.G0
N=(iA-4160)& -32
m.G0=N
iB=0
oT=17
s=N+12
*_u8(a,uint32(s))=uint8(oT)
*_i32(a,uint32(s)+8)=iB
*_i32(a,uint32(s)+4)=iB
bd=2
oU=68
oV= *(*int32)(unsafe.Add(a,_consts[180]))
*_i32(a,uint32(s)+12)=oV
eJ=0
*_i64(a,uint32(s)+34)=eJ
*_i64(a,uint32(s)+26)=eJ
*_i64(a,uint32(s)+18)=eJ
oW=int32(*(*uint8)(unsafe.Add(a,_consts[166])))
oX= *(*int32)(unsafe.Add(a,_consts[181]))
iC=oX-bd
iD=25278320
iE=int32(*_u8(a,uint32(oW+(iC<<(uint(bd)%32)+iD))))
*_u8(a,uint32(s)+43)=uint8(iE)
oY=int32(*(*uint8)(unsafe.Add(a,_consts[168])))
oZ= *(*int32)(unsafe.Add(a,_consts[182]))
iF=oZ-bd
ea=int32(*_u8(a,uint32(oY+(iF<<(uint(bd)%32)+iD))))
*_u8(a,uint32(s)+42)=uint8(ea)
iG=iC*5+iF
o0=int32(*_u8(a,uint32(iG)+uint32(_consts[170])))
*_u8(a,uint32(s)+17)=uint8(o0)
o1=int32(*_u8(a,uint32(iG)+uint32(_consts[171])))
*_u8(a,uint32(s)+16)=uint8(o1)
o2=int32(*_i8(a,uint32(iE)+uint32(_consts[172])))
*_i32(a,uint32(s)+48)=o2
be=int32(*_i8(a,uint32(ea)+uint32(_consts[172])))
*_i32(a,uint32(s)+44)=be
iH=0
if iH<be{goto H
}
eb=iH
I:if 12<=eb{goto J
}
iI=eb
K:iJ= *_i32(a,uint32(ea<<2)+uint32(_consts[173]))
ec=iI
ed=N+30
ee=iJ
L:if ec!=0{goto M
}
iK= *_i32(a,uint32(s)+48)
iL=0
if iL<iK{goto N
}
ef=iL
O:if 12<=ef{goto P
}
iM=ef
Q:o5=int32(*_u8(a,uint32(s)+43))
o6= *_i32(a,uint32(o5<<2)+uint32(_consts[173]))
eg=iM
eh=N+42
ei=o6
R:if eg!=0{goto S
}
Fn29235(m,l0,l1,l2,N+12,N- -64,oS)
a=m.M
pa=m.ExcPending
if pa!=0{goto a
}
bf=0
T:if bf==4096{goto U
}
base.MemoryFill(m,l1+128+bf,int32(0),int32(128))
bf=bf+256
goto T
r:dZ=int32(*_u8(a,uint32(l3)))
ow= *_i32(a,uint32(l3)+8)
ox=m.G0
D=ox-1088
m.G0=D
oy=16
r=D+12
im=0
*_u8(a,uint32(r))=uint8(oy)
d0=(dZ-4)&255
if uint32(d0)<=11{goto V
}
in=im
io=im
W: *_i32(a,uint32(r)+8)=io
*_i32(a,uint32(r)+4)=in
bb=2
oB=64
oC= *(*int32)(unsafe.Add(a,_consts[183]))
*_i32(a,uint32(r)+12)=oC
eI=0
*_i64(a,uint32(r)+34)=eI
*_i64(a,uint32(r)+26)=eI
*_i64(a,uint32(r)+18)=eI
oD=int32(*_u8(a,uint32(dZ)+uint32(_consts[166])))
oE= *(*int32)(unsafe.Add(a,_consts[184]))
ip=oE-bb
iq=25278320
ir=int32(*_u8(a,uint32(oD+(ip<<(uint(bb)%32)+iq))))
*_u8(a,uint32(r)+43)=uint8(ir)
oF=int32(*_u8(a,uint32(dZ)+uint32(_consts[168])))
oG= *(*int32)(unsafe.Add(a,_consts[185]))
is=oG-bb
d1=int32(*_u8(a,uint32(oF+(is<<(uint(bb)%32)+iq))))
*_u8(a,uint32(r)+42)=uint8(d1)
it=ip*5+is
oH=int32(*_u8(a,uint32(it)+uint32(_consts[170])))
*_u8(a,uint32(r)+17)=uint8(oH)
oI=int32(*_u8(a,uint32(it)+uint32(_consts[171])))
*_u8(a,uint32(r)+16)=uint8(oI)
oJ=int32(*_i8(a,uint32(ir)+uint32(_consts[172])))
*_i32(a,uint32(r)+48)=oJ
bc=int32(*_i8(a,uint32(d1)+uint32(_consts[172])))
*_i32(a,uint32(r)+44)=bc
iu=0
if iu<bc{goto X
}
d2=iu
Y:if 12<=d2{goto Z
}
iv=d2
aa:iw= *_i32(a,uint32(d1<<2)+uint32(_consts[173]))
d3=iv
d4=D+30
d5=iw
ab:if d3!=0{goto ac
}
ix= *_i32(a,uint32(r)+48)
iy=0
if iy<ix{goto ad
}
d6=iy
ae:if 12<=d6{goto af
}
iz=d6
ag:oM=int32(*_u8(a,uint32(r)+43))
oN= *_i32(a,uint32(oM<<2)+uint32(_consts[173]))
d7=iz
d8=D+42
d9=oN
ah:if d7!=0{goto ai
}
Fn29235(m,l0,l1,l2,D+12,D- -64,ow)
a=m.M
oR=m.ExcPending
if oR!=0{goto a
}
m.G0=D+1088
return
q:dO=int32(*_u8(a,uint32(l3)))
ob= *_i32(a,uint32(l3)+8)
h6=m.G0
L=(h6-1088)& -32
m.G0=L
oc=15
q=L+12
h7=0
*_u8(a,uint32(q))=uint8(oc)
dP=(dO-4)&255
if uint32(dP)<=11{goto aj
}
h8=h7
h9=h7
ak: *_i32(a,uint32(q)+8)=h9
*_i32(a,uint32(q)+4)=h8
a9=2
of=60
og= *(*int32)(unsafe.Add(a,_consts[186]))
*_i32(a,uint32(q)+12)=og
eH=0
*_i64(a,uint32(q)+34)=eH
*_i64(a,uint32(q)+26)=eH
*_i64(a,uint32(q)+18)=eH
oh=int32(*_u8(a,uint32(dO)+uint32(_consts[166])))
oi= *(*int32)(unsafe.Add(a,_consts[187]))
ia=oi-a9
ib=25278320
ic=int32(*_u8(a,uint32(oh+(ia<<(uint(a9)%32)+ib))))
*_u8(a,uint32(q)+43)=uint8(ic)
oj=int32(*_u8(a,uint32(dO)+uint32(_consts[168])))
ok= *(*int32)(unsafe.Add(a,_consts[188]))
id=ok-a9
dQ=int32(*_u8(a,uint32(oj+(id<<(uint(a9)%32)+ib))))
*_u8(a,uint32(q)+42)=uint8(dQ)
ie=ia*5+id
ol=int32(*_u8(a,uint32(ie)+uint32(_consts[170])))
*_u8(a,uint32(q)+17)=uint8(ol)
om=int32(*_u8(a,uint32(ie)+uint32(_consts[171])))
*_u8(a,uint32(q)+16)=uint8(om)
on=int32(*_i8(a,uint32(ic)+uint32(_consts[172])))
*_i32(a,uint32(q)+48)=on
ba=int32(*_i8(a,uint32(dQ)+uint32(_consts[172])))
*_i32(a,uint32(q)+44)=ba
ig=0
if ig<ba{goto al
}
dR=ig
am:if 12<=dR{goto an
}
ih=dR
ao:ii= *_i32(a,uint32(dQ<<2)+uint32(_consts[173]))
dS=ih
dT=L+30
dU=ii
ap:if dS!=0{goto aq
}
ij= *_i32(a,uint32(q)+48)
ik=0
if ik<ij{goto ar
}
dV=ik
as:if 12<=dV{goto at
}
il=dV
au:oq=int32(*_u8(a,uint32(q)+43))
or= *_i32(a,uint32(oq<<2)+uint32(_consts[173]))
dW=il
dX=L+42
dY=or
av:if dW!=0{goto aw
}
Fn29235(m,l0,l1,l2,L+12,L- -64,ob)
a=m.M
ov=m.ExcPending
if ov!=0{goto a
}
m.G0=h6
return
p:n8=int32(*_u8(a,uint32(l3)))
n9= *_i32(a,uint32(l3)+8)
Fn29237(m,l0,l1,l2,n8,n9)
a=m.M
oa=m.ExcPending
if oa!=0{goto a
}
return
o:dD=int32(*_u8(a,uint32(l3)))
nN= *_i32(a,uint32(l3)+8)
hR=m.G0
K=(hR-320)& -32
m.G0=K
nO=13
p=K+12
hS=0
*_u8(a,uint32(p))=uint8(nO)
dE=(dD-4)&255
if uint32(dE)<=11{goto ax
}
hT=hS
hU=hS
ay: *_i32(a,uint32(p)+8)=hU
*_i32(a,uint32(p)+4)=hT
a7=2
nR=52
nS= *(*int32)(unsafe.Add(a,_consts[189]))
*_i32(a,uint32(p)+12)=nS
eG=0
*_i64(a,uint32(p)+34)=eG
*_i64(a,uint32(p)+26)=eG
*_i64(a,uint32(p)+18)=eG
nT=int32(*_u8(a,uint32(dD)+uint32(_consts[166])))
nU= *(*int32)(unsafe.Add(a,_consts[190]))
hV=nU-a7
hW=25278320
hX=int32(*_u8(a,uint32(nT+(hV<<(uint(a7)%32)+hW))))
*_u8(a,uint32(p)+43)=uint8(hX)
nV=int32(*_u8(a,uint32(dD)+uint32(_consts[168])))
nW= *(*int32)(unsafe.Add(a,_consts[191]))
hY=nW-a7
dF=int32(*_u8(a,uint32(nV+(hY<<(uint(a7)%32)+hW))))
*_u8(a,uint32(p)+42)=uint8(dF)
hZ=hV*5+hY
nX=int32(*_u8(a,uint32(hZ)+uint32(_consts[170])))
*_u8(a,uint32(p)+17)=uint8(nX)
nY=int32(*_u8(a,uint32(hZ)+uint32(_consts[171])))
*_u8(a,uint32(p)+16)=uint8(nY)
nZ=int32(*_i8(a,uint32(hX)+uint32(_consts[172])))
*_i32(a,uint32(p)+48)=nZ
a8=int32(*_i8(a,uint32(dF)+uint32(_consts[172])))
*_i32(a,uint32(p)+44)=a8
h0=0
if h0<a8{goto az
}
dG=h0
aA:if 12<=dG{goto aB
}
h1=dG
aC:h2= *_i32(a,uint32(dF<<2)+uint32(_consts[173]))
dH=h1
dI=K+30
dJ=h2
aD:if dH!=0{goto aE
}
h3= *_i32(a,uint32(p)+48)
h4=0
if h4<h3{goto aF
}
dK=h4
aG:if 12<=dK{goto aH
}
h5=dK
aI:n2=int32(*_u8(a,uint32(p)+43))
n3= *_i32(a,uint32(n2<<2)+uint32(_consts[173]))
dL=h5
dM=K+42
dN=n3
aJ:if dL!=0{goto aK
}
Fn29235(m,l0,l1,l2,K+12,K- -64,nN)
a=m.M
n7=m.ExcPending
if n7!=0{goto a
}
m.G0=hR
return
b:ns= *_i32(a,uint32(l3)+4)
if ns!=0{goto aL
}
dr=int32(*_u8(a,uint32(l3)))
nt= *_i32(a,uint32(l3)+8)
nu=m.G0
C=nu-128
m.G0=C
ds=0
o=C+12
*_u8(a,uint32(o))=uint8(ds)
dt=(dr-4)&255
if uint32(dt)<=11{goto aM
}
hE=ds
hF=ds
aN: *_i32(a,uint32(o)+8)=hF
*_i32(a,uint32(o)+4)=hE
a5=2
hG=0
nx= *(*int32)(unsafe.Add(a,_consts[165]))
*_i32(a,uint32(o)+12)=nx
eF=0
*_i64(a,uint32(o)+34)=eF
*_i64(a,uint32(o)+26)=eF
*_i64(a,uint32(o)+18)=eF
ny=int32(*_u8(a,uint32(dr)+uint32(_consts[166])))
nz= *(*int32)(unsafe.Add(a,_consts[167]))
hH=nz-a5
hI=25278320
hJ=int32(*_u8(a,uint32(ny+(hH<<(uint(a5)%32)+hI))))
*_u8(a,uint32(o)+43)=uint8(hJ)
nA=int32(*_u8(a,uint32(dr)+uint32(_consts[168])))
nB= *(*int32)(unsafe.Add(a,_consts[169]))
hK=nB-a5
du=int32(*_u8(a,uint32(nA+(hK<<(uint(a5)%32)+hI))))
*_u8(a,uint32(o)+42)=uint8(du)
hL=hH*5+hK
nC=int32(*_u8(a,uint32(hL)+uint32(_consts[170])))
*_u8(a,uint32(o)+17)=uint8(nC)
nD=int32(*_u8(a,uint32(hL)+uint32(_consts[171])))
*_u8(a,uint32(o)+16)=uint8(nD)
nE=int32(*_i8(a,uint32(hJ)+uint32(_consts[172])))
*_i32(a,uint32(o)+48)=nE
a6=int32(*_i8(a,uint32(du)+uint32(_consts[172])))
*_i32(a,uint32(o)+44)=a6
if hG<a6{goto aO
}
dv=hG
aP:if 12<=dv{goto aQ
}
hM=dv
aR:hN= *_i32(a,uint32(du<<2)+uint32(_consts[173]))
dw=hM
dx=C+30
dy=hN
aS:if dw!=0{goto aT
}
hO= *_i32(a,uint32(o)+48)
hP=0
if hP<hO{goto aU
}
dz=hP
aV:if 12<=dz{goto aW
}
hQ=dz
aX:nH=int32(*_u8(a,uint32(o)+43))
nI= *_i32(a,uint32(nH<<2)+uint32(_consts[173]))
dA=hQ
dB=C+42
dC=nI
aY:if dA!=0{goto aZ
}
Fn29235(m,l0,l1,l2,C+12,C- -64,nt)
a=m.M
nM=m.ExcPending
if nM!=0{goto a
}
m.G0=C+128
return
l:dg=int32(*_u8(a,uint32(l3)))
m6= *_i32(a,uint32(l3)+8)
m7=m.G0
B=m7-2112
m.G0=B
m8=10
n=B+12
hn=0
*_u8(a,uint32(n))=uint8(m8)
dh=(dg-4)&255
if uint32(dh)<=11{goto a0
}
ho=hn
hp=hn
a1: *_i32(a,uint32(n)+8)=hp
*_i32(a,uint32(n)+4)=ho
aZ=2
nb=40
nc= *(*int32)(unsafe.Add(a,_consts[192]))
*_i32(a,uint32(n)+12)=nc
eE=0
*_i64(a,uint32(n)+34)=eE
*_i64(a,uint32(n)+26)=eE
*_i64(a,uint32(n)+18)=eE
nd=int32(*_u8(a,uint32(dg)+uint32(_consts[166])))
ne= *(*int32)(unsafe.Add(a,_consts[193]))
hq=ne-aZ
hr=25278320
hs=int32(*_u8(a,uint32(nd+(hq<<(uint(aZ)%32)+hr))))
*_u8(a,uint32(n)+43)=uint8(hs)
nf=int32(*_u8(a,uint32(dg)+uint32(_consts[168])))
ng= *(*int32)(unsafe.Add(a,_consts[194]))
ht=ng-aZ
di=int32(*_u8(a,uint32(nf+(ht<<(uint(aZ)%32)+hr))))
*_u8(a,uint32(n)+42)=uint8(di)
hu=hq*5+ht
nh=int32(*_u8(a,uint32(hu)+uint32(_consts[170])))
*_u8(a,uint32(n)+17)=uint8(nh)
ni=int32(*_u8(a,uint32(hu)+uint32(_consts[171])))
*_u8(a,uint32(n)+16)=uint8(ni)
nj=int32(*_i8(a,uint32(hs)+uint32(_consts[172])))
*_i32(a,uint32(n)+48)=nj
a0=int32(*_i8(a,uint32(di)+uint32(_consts[172])))
*_i32(a,uint32(n)+44)=a0
hv=0
if hv<a0{goto a2
}
dj=hv
a3:if 12<=dj{goto a4
}
hw=dj
a5:hx= *_i32(a,uint32(di<<2)+uint32(_consts[173]))
dk=hw
dl=B+30
dm=hx
a6:if dk!=0{goto a7
}
hy= *_i32(a,uint32(n)+48)
hz=0
if hz<hy{goto a8
}
dn=hz
a9:if 12<=dn{goto ba
}
hA=dn
bb:nm=int32(*_u8(a,uint32(n)+43))
nn= *_i32(a,uint32(nm<<2)+uint32(_consts[173]))
do=hA
dp=B+42
dq=nn
bc:if do!=0{goto bd
}
Fn29235(m,l0,l1,l2,B+12,B- -64,m6)
a=m.M
nr=m.ExcPending
if nr!=0{goto a
}
m.G0=B+2112
return
k:c5=int32(*_u8(a,uint32(l3)))
mL= *_i32(a,uint32(l3)+8)
g8=m.G0
I=(g8-2112)& -32
m.G0=I
mM=9
l=I+12
g9=0
*_u8(a,uint32(l))=uint8(mM)
c6=(c5-4)&255
if uint32(c6)<=11{goto be
}
ha=g9
hb=g9
bf: *_i32(a,uint32(l)+8)=hb
*_i32(a,uint32(l)+4)=ha
aX=2
mP=36
mQ= *(*int32)(unsafe.Add(a,_consts[195]))
*_i32(a,uint32(l)+12)=mQ
eD=0
*_i64(a,uint32(l)+34)=eD
*_i64(a,uint32(l)+26)=eD
*_i64(a,uint32(l)+18)=eD
mR=int32(*_u8(a,uint32(c5)+uint32(_consts[166])))
mS= *(*int32)(unsafe.Add(a,_consts[196]))
hc=mS-aX
hd=25278320
he=int32(*_u8(a,uint32(mR+(hc<<(uint(aX)%32)+hd))))
*_u8(a,uint32(l)+43)=uint8(he)
mT=int32(*_u8(a,uint32(c5)+uint32(_consts[168])))
mU= *(*int32)(unsafe.Add(a,_consts[197]))
hf=mU-aX
c7=int32(*_u8(a,uint32(mT+(hf<<(uint(aX)%32)+hd))))
*_u8(a,uint32(l)+42)=uint8(c7)
hg=hc*5+hf
mV=int32(*_u8(a,uint32(hg)+uint32(_consts[170])))
*_u8(a,uint32(l)+17)=uint8(mV)
mW=int32(*_u8(a,uint32(hg)+uint32(_consts[171])))
*_u8(a,uint32(l)+16)=uint8(mW)
mX=int32(*_i8(a,uint32(he)+uint32(_consts[172])))
*_i32(a,uint32(l)+48)=mX
aY=int32(*_i8(a,uint32(c7)+uint32(_consts[172])))
*_i32(a,uint32(l)+44)=aY
hh=0
if hh<aY{goto bg
}
c8=hh
bh:if 12<=c8{goto bi
}
hi=c8
bj:hj= *_i32(a,uint32(c7<<2)+uint32(_consts[173]))
c9=hi
da=I+30
db=hj
bk:if c9!=0{goto bl
}
hk= *_i32(a,uint32(l)+48)
hl=0
if hl<hk{goto bm
}
dc=hl
bn:if 12<=dc{goto bo
}
hm=dc
bp:m0=int32(*_u8(a,uint32(l)+43))
m1= *_i32(a,uint32(m0<<2)+uint32(_consts[173]))
dd=hm
de=I+42
df=m1
bq:if dd!=0{goto br
}
Fn29235(m,l0,l1,l2,I+12,I- -64,mL)
a=m.M
m5=m.ExcPending
if m5!=0{goto a
}
m.G0=g8
return
j:cU=int32(*_u8(a,uint32(l3)))
mp= *_i32(a,uint32(l3)+8)
mq=m.G0
A=mq-576
m.G0=A
mr=8
k=A+12
gU=0
*_u8(a,uint32(k))=uint8(mr)
cV=(cU-4)&255
if uint32(cV)<=11{goto bs
}
gV=gU
gW=gU
bt: *_i32(a,uint32(k)+8)=gW
*_i32(a,uint32(k)+4)=gV
aV=2
mu=32
mv= *(*int32)(unsafe.Add(a,_consts[198]))
*_i32(a,uint32(k)+12)=mv
eC=0
*_i64(a,uint32(k)+34)=eC
*_i64(a,uint32(k)+26)=eC
*_i64(a,uint32(k)+18)=eC
mw=int32(*_u8(a,uint32(cU)+uint32(_consts[166])))
mx= *(*int32)(unsafe.Add(a,_consts[199]))
gX=mx-aV
gY=25278320
gZ=int32(*_u8(a,uint32(mw+(gX<<(uint(aV)%32)+gY))))
*_u8(a,uint32(k)+43)=uint8(gZ)
my=int32(*_u8(a,uint32(cU)+uint32(_consts[168])))
mz= *(*int32)(unsafe.Add(a,_consts[200]))
g0=mz-aV
cW=int32(*_u8(a,uint32(my+(g0<<(uint(aV)%32)+gY))))
*_u8(a,uint32(k)+42)=uint8(cW)
g1=gX*5+g0
mA=int32(*_u8(a,uint32(g1)+uint32(_consts[170])))
*_u8(a,uint32(k)+17)=uint8(mA)
mB=int32(*_u8(a,uint32(g1)+uint32(_consts[171])))
*_u8(a,uint32(k)+16)=uint8(mB)
mC=int32(*_i8(a,uint32(gZ)+uint32(_consts[172])))
*_i32(a,uint32(k)+48)=mC
aW=int32(*_i8(a,uint32(cW)+uint32(_consts[172])))
*_i32(a,uint32(k)+44)=aW
g2=0
if g2<aW{goto bu
}
cX=g2
bv:if 12<=cX{goto bw
}
g3=cX
bx:g4= *_i32(a,uint32(cW<<2)+uint32(_consts[173]))
cY=g3
cZ=A+30
c0=g4
by:if cY!=0{goto bz
}
g5= *_i32(a,uint32(k)+48)
g6=0
if g6<g5{goto bA
}
c1=g6
bB:if 12<=c1{goto bC
}
g7=c1
bD:mF=int32(*_u8(a,uint32(k)+43))
mG= *_i32(a,uint32(mF<<2)+uint32(_consts[173]))
c2=g7
c3=A+42
c4=mG
bE:if c2!=0{goto bF
}
Fn29235(m,l0,l1,l2,A+12,A- -64,mp)
a=m.M
mK=m.ExcPending
if mK!=0{goto a
}
m.G0=A+576
return
i:cJ=int32(*_u8(a,uint32(l3)))
l4= *_i32(a,uint32(l3)+8)
gF=m.G0
H=(gF-576)& -32
m.G0=H
l5=7
j=H+12
gG=0
*_u8(a,uint32(j))=uint8(l5)
cK=(cJ-4)&255
if uint32(cK)<=11{goto bG
}
gH=gG
gI=gG
bH: *_i32(a,uint32(j)+8)=gI
*_i32(a,uint32(j)+4)=gH
aT=2
l8=28
l9= *(*int32)(unsafe.Add(a,_consts[201]))
*_i32(a,uint32(j)+12)=l9
eB=0
*_i64(a,uint32(j)+34)=eB
*_i64(a,uint32(j)+26)=eB
*_i64(a,uint32(j)+18)=eB
ma=int32(*_u8(a,uint32(cJ)+uint32(_consts[166])))
mb= *(*int32)(unsafe.Add(a,_consts[202]))
gJ=mb-aT
gK=25278320
gL=int32(*_u8(a,uint32(ma+(gJ<<(uint(aT)%32)+gK))))
*_u8(a,uint32(j)+43)=uint8(gL)
mc=int32(*_u8(a,uint32(cJ)+uint32(_consts[168])))
md= *(*int32)(unsafe.Add(a,_consts[203]))
gM=md-aT
cL=int32(*_u8(a,uint32(mc+(gM<<(uint(aT)%32)+gK))))
*_u8(a,uint32(j)+42)=uint8(cL)
gN=gJ*5+gM
me=int32(*_u8(a,uint32(gN)+uint32(_consts[170])))
*_u8(a,uint32(j)+17)=uint8(me)
mf=int32(*_u8(a,uint32(gN)+uint32(_consts[171])))
*_u8(a,uint32(j)+16)=uint8(mf)
mg=int32(*_i8(a,uint32(gL)+uint32(_consts[172])))
*_i32(a,uint32(j)+48)=mg
aU=int32(*_i8(a,uint32(cL)+uint32(_consts[172])))
*_i32(a,uint32(j)+44)=aU
gO=0
if gO<aU{goto bI
}
cM=gO
bJ:if 12<=cM{goto bK
}
gP=cM
bL:gQ= *_i32(a,uint32(cL<<2)+uint32(_consts[173]))
cN=gP
cO=H+30
cP=gQ
bM:if cN!=0{goto bN
}
gR= *_i32(a,uint32(j)+48)
gS=0
if gS<gR{goto bO
}
cQ=gS
bP:if 12<=cQ{goto bQ
}
gT=cQ
bR:mj=int32(*_u8(a,uint32(j)+43))
mk= *_i32(a,uint32(mj<<2)+uint32(_consts[173]))
cR=gT
cS=H+42
cT=mk
bS:if cR!=0{goto bT
}
Fn29235(m,l0,l1,l2,H+12,H- -64,l4)
a=m.M
mo=m.ExcPending
if mo!=0{goto a
}
m.G0=gF
return
h:cy=int32(*_u8(a,uint32(l3)))
lE= *_i32(a,uint32(l3)+8)
lF=m.G0
z=lF-192
m.G0=z
lG=6
i=z+12
gr=0
*_u8(a,uint32(i))=uint8(lG)
cz=(cy-4)&255
if uint32(cz)<=11{goto bU
}
gs=gr
gt=gr
bV: *_i32(a,uint32(i)+8)=gt
*_i32(a,uint32(i)+4)=gs
aR=2
lJ=24
lK= *(*int32)(unsafe.Add(a,_consts[204]))
*_i32(a,uint32(i)+12)=lK
eA=0
*_i64(a,uint32(i)+34)=eA
*_i64(a,uint32(i)+26)=eA
*_i64(a,uint32(i)+18)=eA
lL=int32(*_u8(a,uint32(cy)+uint32(_consts[166])))
lM= *(*int32)(unsafe.Add(a,_consts[205]))
gu=lM-aR
gv=25278320
gw=int32(*_u8(a,uint32(lL+(gu<<(uint(aR)%32)+gv))))
*_u8(a,uint32(i)+43)=uint8(gw)
lN=int32(*_u8(a,uint32(cy)+uint32(_consts[168])))
lO= *(*int32)(unsafe.Add(a,_consts[206]))
gx=lO-aR
cA=int32(*_u8(a,uint32(lN+(gx<<(uint(aR)%32)+gv))))
*_u8(a,uint32(i)+42)=uint8(cA)
gy=gu*5+gx
lP=int32(*_u8(a,uint32(gy)+uint32(_consts[170])))
*_u8(a,uint32(i)+17)=uint8(lP)
lQ=int32(*_u8(a,uint32(gy)+uint32(_consts[171])))
*_u8(a,uint32(i)+16)=uint8(lQ)
lR=int32(*_i8(a,uint32(gw)+uint32(_consts[172])))
*_i32(a,uint32(i)+48)=lR
aS=int32(*_i8(a,uint32(cA)+uint32(_consts[172])))
*_i32(a,uint32(i)+44)=aS
gz=0
if gz<aS{goto bW
}
cB=gz
bX:if 12<=cB{goto bY
}
gA=cB
bZ:gB= *_i32(a,uint32(cA<<2)+uint32(_consts[173]))
cC=gA
cD=z+30
cE=gB
b0:if cC!=0{goto b1
}
gC= *_i32(a,uint32(i)+48)
gD=0
if gD<gC{goto b2
}
cF=gD
b3:if 12<=cF{goto b4
}
gE=cF
b5:lU=int32(*_u8(a,uint32(i)+43))
lV= *_i32(a,uint32(lU<<2)+uint32(_consts[173]))
cG=gE
cH=z+42
cI=lV
b6:if cG!=0{goto b7
}
Fn29235(m,l0,l1,l2,z+12,z- -64,lE)
a=m.M
lZ=m.ExcPending
if lZ!=0{goto a
}
m.G0=z+192
return
g:cn=int32(*_u8(a,uint32(l3)))
lj= *_i32(a,uint32(l3)+8)
gb=m.G0
G=(gb-192)& -32
m.G0=G
lk=5
h=G+12
gc=0
*_u8(a,uint32(h))=uint8(lk)
co=(cn-4)&255
if uint32(co)<=11{goto b8
}
gd=gc
ge=gc
b9: *_i32(a,uint32(h)+8)=ge
*_i32(a,uint32(h)+4)=gd
aP=2
ln=20
lo= *(*int32)(unsafe.Add(a,_consts[207]))
*_i32(a,uint32(h)+12)=lo
ez=0
*_i64(a,uint32(h)+34)=ez
*_i64(a,uint32(h)+26)=ez
*_i64(a,uint32(h)+18)=ez
lp=int32(*_u8(a,uint32(cn)+uint32(_consts[166])))
lq= *(*int32)(unsafe.Add(a,_consts[208]))
gf=lq-aP
gg=25278320
gh=int32(*_u8(a,uint32(lp+(gf<<(uint(aP)%32)+gg))))
*_u8(a,uint32(h)+43)=uint8(gh)
lr=int32(*_u8(a,uint32(cn)+uint32(_consts[168])))
ls= *(*int32)(unsafe.Add(a,_consts[209]))
gi=ls-aP
cp=int32(*_u8(a,uint32(lr+(gi<<(uint(aP)%32)+gg))))
*_u8(a,uint32(h)+42)=uint8(cp)
gj=gf*5+gi
lt=int32(*_u8(a,uint32(gj)+uint32(_consts[170])))
*_u8(a,uint32(h)+17)=uint8(lt)
lu=int32(*_u8(a,uint32(gj)+uint32(_consts[171])))
*_u8(a,uint32(h)+16)=uint8(lu)
lv=int32(*_i8(a,uint32(gh)+uint32(_consts[172])))
*_i32(a,uint32(h)+48)=lv
aQ=int32(*_i8(a,uint32(cp)+uint32(_consts[172])))
*_i32(a,uint32(h)+44)=aQ
gk=0
if gk<aQ{goto ca
}
cq=gk
cb:if 12<=cq{goto cc
}
gl=cq
cd:gm= *_i32(a,uint32(cp<<2)+uint32(_consts[173]))
cr=gl
cs=G+30
ct=gm
ce:if cr!=0{goto cf
}
gn= *_i32(a,uint32(h)+48)
gp=0
if gp<gn{goto cg
}
cu=gp
ch:if 12<=cu{goto ci
}
gq=cu
cj:ly=int32(*_u8(a,uint32(h)+43))
lz= *_i32(a,uint32(ly<<2)+uint32(_consts[173]))
cv=gq
cw=G+42
cx=lz
ck:if cv!=0{goto cl
}
Fn29235(m,l0,l1,l2,G+12,G- -64,lj)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
m.G0=gb
return
c:cc=int32(*_u8(a,uint32(l3)))
kX= *_i32(a,uint32(l3)+8)
kY=m.G0
y=kY-320
m.G0=y
kZ=1
g=y+12
fX=0
*_u8(a,uint32(g))=uint8(kZ)
cd=(cc-4)&255
if uint32(cd)<=11{goto cm
}
fY=fX
fZ=fX
cn: *_i32(a,uint32(g)+8)=fZ
*_i32(a,uint32(g)+4)=fY
aN=2
k2=4
k3= *(*int32)(unsafe.Add(a,_consts[174]))
*_i32(a,uint32(g)+12)=k3
ey=0
*_i64(a,uint32(g)+34)=ey
*_i64(a,uint32(g)+26)=ey
*_i64(a,uint32(g)+18)=ey
k4=int32(*_u8(a,uint32(cc)+uint32(_consts[166])))
k5= *(*int32)(unsafe.Add(a,_consts[175]))
f0=k5-aN
f1=25278320
f2=int32(*_u8(a,uint32(k4+(f0<<(uint(aN)%32)+f1))))
*_u8(a,uint32(g)+43)=uint8(f2)
k6=int32(*_u8(a,uint32(cc)+uint32(_consts[168])))
k7= *(*int32)(unsafe.Add(a,_consts[176]))
f3=k7-aN
ce=int32(*_u8(a,uint32(k6+(f3<<(uint(aN)%32)+f1))))
*_u8(a,uint32(g)+42)=uint8(ce)
f4=f0*5+f3
k8=int32(*_u8(a,uint32(f4)+uint32(_consts[170])))
*_u8(a,uint32(g)+17)=uint8(k8)
k9=int32(*_u8(a,uint32(f4)+uint32(_consts[171])))
*_u8(a,uint32(g)+16)=uint8(k9)
la=int32(*_i8(a,uint32(f2)+uint32(_consts[172])))
*_i32(a,uint32(g)+48)=la
aO=int32(*_i8(a,uint32(ce)+uint32(_consts[172])))
*_i32(a,uint32(g)+44)=aO
f5=0
if f5<aO{goto co
}
cf=f5
cp:if 12<=cf{goto cq
}
f6=cf
cr:f7= *_i32(a,uint32(ce<<2)+uint32(_consts[173]))
cg=f6
ch=y+30
ci=f7
cs:if cg!=0{goto ct
}
f8= *_i32(a,uint32(g)+48)
f9=0
if f9<f8{goto cu
}
cj=f9
cv:if 12<=cj{goto cw
}
ga=cj
cx:ld=int32(*_u8(a,uint32(g)+43))
le= *_i32(a,uint32(ld<<2)+uint32(_consts[173]))
ck=ga
cl=y+42
cm=le
cy:if ck!=0{goto cz
}
Fn29235(m,l0,l1,l2,y+12,y- -64,kX)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
m.G0=y+320
return
d:b1=int32(*_u8(a,uint32(l3)))
kB= *_i32(a,uint32(l3)+8)
kC=m.G0
x=kC-1088
m.G0=x
kD=2
f=x+12
fJ=0
*_u8(a,uint32(f))=uint8(kD)
b2=(b1-4)&255
if uint32(b2)<=11{goto cA
}
fK=fJ
fL=fJ
cB: *_i32(a,uint32(f)+8)=fL
*_i32(a,uint32(f)+4)=fK
aL=2
kG=8
kH= *(*int32)(unsafe.Add(a,_consts[210]))
*_i32(a,uint32(f)+12)=kH
ex=0
*_i64(a,uint32(f)+34)=ex
*_i64(a,uint32(f)+26)=ex
*_i64(a,uint32(f)+18)=ex
kI=int32(*_u8(a,uint32(b1)+uint32(_consts[166])))
kJ= *(*int32)(unsafe.Add(a,_consts[211]))
fM=kJ-aL
fN=25278320
fO=int32(*_u8(a,uint32(kI+(fM<<(uint(aL)%32)+fN))))
*_u8(a,uint32(f)+43)=uint8(fO)
kK=int32(*_u8(a,uint32(b1)+uint32(_consts[168])))
kL= *(*int32)(unsafe.Add(a,_consts[212]))
fP=kL-aL
b3=int32(*_u8(a,uint32(kK+(fP<<(uint(aL)%32)+fN))))
*_u8(a,uint32(f)+42)=uint8(b3)
fQ=fM*5+fP
kM=int32(*_u8(a,uint32(fQ)+uint32(_consts[170])))
*_u8(a,uint32(f)+17)=uint8(kM)
kN=int32(*_u8(a,uint32(fQ)+uint32(_consts[171])))
*_u8(a,uint32(f)+16)=uint8(kN)
kO=int32(*_i8(a,uint32(fO)+uint32(_consts[172])))
*_i32(a,uint32(f)+48)=kO
aM=int32(*_i8(a,uint32(b3)+uint32(_consts[172])))
*_i32(a,uint32(f)+44)=aM
fR=0
if fR<aM{goto cC
}
b4=fR
cD:if 12<=b4{goto cE
}
fS=b4
cF:fT= *_i32(a,uint32(b3<<2)+uint32(_consts[173]))
b5=fS
b6=x+30
b7=fT
cG:if b5!=0{goto cH
}
fU= *_i32(a,uint32(f)+48)
fV=0
if fV<fU{goto cI
}
b8=fV
cJ:if 12<=b8{goto cK
}
fW=b8
cL:kR=int32(*_u8(a,uint32(f)+43))
kS= *_i32(a,uint32(kR<<2)+uint32(_consts[173]))
b9=fW
ca=x+42
cb=kS
cM:if b9!=0{goto cN
}
Fn29235(m,l0,l1,l2,x+12,x- -64,kB)
a=m.M
kW=m.ExcPending
if kW!=0{goto a
}
m.G0=x+1088
return
e:bQ=int32(*_u8(a,uint32(l3)))
kf= *_i32(a,uint32(l3)+8)
kg=m.G0
w=kg-4160
m.G0=w
kh=3
e=w+12
fv=0
*_u8(a,uint32(e))=uint8(kh)
bR=(bQ-4)&255
if uint32(bR)<=11{goto cO
}
fw=fv
fx=fv
cP: *_i32(a,uint32(e)+8)=fx
*_i32(a,uint32(e)+4)=fw
aJ=2
kk=12
kl= *(*int32)(unsafe.Add(a,_consts[213]))
*_i32(a,uint32(e)+12)=kl
ew=0
*_i64(a,uint32(e)+34)=ew
*_i64(a,uint32(e)+26)=ew
*_i64(a,uint32(e)+18)=ew
km=int32(*_u8(a,uint32(bQ)+uint32(_consts[166])))
kn= *(*int32)(unsafe.Add(a,_consts[214]))
fy=kn-aJ
fz=25278320
fA=int32(*_u8(a,uint32(km+(fy<<(uint(aJ)%32)+fz))))
*_u8(a,uint32(e)+43)=uint8(fA)
ko=int32(*_u8(a,uint32(bQ)+uint32(_consts[168])))
kp= *(*int32)(unsafe.Add(a,_consts[215]))
fB=kp-aJ
bS=int32(*_u8(a,uint32(ko+(fB<<(uint(aJ)%32)+fz))))
*_u8(a,uint32(e)+42)=uint8(bS)
fC=fy*5+fB
kq=int32(*_u8(a,uint32(fC)+uint32(_consts[170])))
*_u8(a,uint32(e)+17)=uint8(kq)
kr=int32(*_u8(a,uint32(fC)+uint32(_consts[171])))
*_u8(a,uint32(e)+16)=uint8(kr)
ks=int32(*_i8(a,uint32(fA)+uint32(_consts[172])))
*_i32(a,uint32(e)+48)=ks
aK=int32(*_i8(a,uint32(bS)+uint32(_consts[172])))
*_i32(a,uint32(e)+44)=aK
fD=0
if fD<aK{goto cQ
}
bT=fD
cR:if 12<=bT{goto cS
}
fE=bT
cT:fF= *_i32(a,uint32(bS<<2)+uint32(_consts[173]))
bU=fE
bV=w+30
bW=fF
cU:if bU!=0{goto cV
}
fG= *_i32(a,uint32(e)+48)
fH=0
if fH<fG{goto cW
}
bX=fH
cX:if 12<=bX{goto cY
}
fI=bX
cZ:kv=int32(*_u8(a,uint32(e)+43))
kw= *_i32(a,uint32(kv<<2)+uint32(_consts[173]))
bY=fI
bZ=w+42
b0=kw
c0:if bY!=0{goto c1
}
Fn29235(m,l0,l1,l2,w+12,w- -64,kf)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
m.G0=w+4160
return
n:bF=int32(*_u8(a,uint32(l3)))
jU= *_i32(a,uint32(l3)+8)
jV=m.G0
v=jV-8256
m.G0=v
ff=12
d=v+ff
fg=0
*_u8(a,uint32(d))=uint8(ff)
bG=(bF-4)&255
if uint32(bG)<=11{goto c2
}
fh=fg
fi=fg
c3: *_i32(a,uint32(d)+8)=fi
*_i32(a,uint32(d)+4)=fh
aH=2
jY=48
jZ= *(*int32)(unsafe.Add(a,_consts[216]))
*_i32(a,uint32(d)+12)=jZ
ev=0
*_i64(a,uint32(d)+34)=ev
*_i64(a,uint32(d)+26)=ev
*_i64(a,uint32(d)+18)=ev
j0=int32(*_u8(a,uint32(bF)+uint32(_consts[166])))
j1= *(*int32)(unsafe.Add(a,_consts[217]))
fj=j1-aH
fk=25278320
fl=int32(*_u8(a,uint32(j0+(fj<<(uint(aH)%32)+fk))))
*_u8(a,uint32(d)+43)=uint8(fl)
j2=int32(*_u8(a,uint32(bF)+uint32(_consts[168])))
j3= *(*int32)(unsafe.Add(a,_consts[218]))
fm=j3-aH
bH=int32(*_u8(a,uint32(j2+(fm<<(uint(aH)%32)+fk))))
*_u8(a,uint32(d)+42)=uint8(bH)
fn=fj*5+fm
j4=int32(*_u8(a,uint32(fn)+uint32(_consts[170])))
*_u8(a,uint32(d)+17)=uint8(j4)
j5=int32(*_u8(a,uint32(fn)+uint32(_consts[171])))
*_u8(a,uint32(d)+16)=uint8(j5)
j6=int32(*_i8(a,uint32(fl)+uint32(_consts[172])))
*_i32(a,uint32(d)+48)=j6
aI=int32(*_i8(a,uint32(bH)+uint32(_consts[172])))
*_i32(a,uint32(d)+44)=aI
fo=0
if fo<aI{goto c4
}
bI=fo
c5:if 12<=bI{goto c6
}
fp=bI
c7:fq= *_i32(a,uint32(bH<<2)+uint32(_consts[173]))
bJ=fp
bK=v+30
bL=fq
c8:if bJ!=0{goto c9
}
fr= *_i32(a,uint32(d)+48)
fs=0
if fs<fr{goto da
}
bM=fs
db:if 12<=bM{goto dc
}
ft=bM
dd:j9=int32(*_u8(a,uint32(d)+43))
ka= *_i32(a,uint32(j9<<2)+uint32(_consts[173]))
bN=ft
bO=v+42
bP=ka
de:if bN!=0{goto df
}
Fn29235(m,l0,l1,l2,v+12,v- -64,jU)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
fu=4096
base.MemoryFill(m,l1+fu,int32(0),fu)
m.G0=v+8256
return
m:bt=int32(*_u8(a,uint32(l3)))
jA= *_i32(a,uint32(l3)+8)
eY=m.G0
F=(eY-8256)& -32
m.G0=F
eZ=11
c=F+12
e0=0
*_u8(a,uint32(c))=uint8(eZ)
bu=(bt-4)&255
if uint32(bu)<=uint32(eZ){goto dg
}
e1=e0
e2=e0
dh: *_i32(a,uint32(c)+8)=e2
*_i32(a,uint32(c)+4)=e1
aD=2
jD=44
jE= *(*int32)(unsafe.Add(a,_consts[219]))
*_i32(a,uint32(c)+12)=jE
eu=0
*_i64(a,uint32(c)+34)=eu
*_i64(a,uint32(c)+26)=eu
*_i64(a,uint32(c)+18)=eu
jF=int32(*_u8(a,uint32(bt)+uint32(_consts[166])))
jG= *(*int32)(unsafe.Add(a,_consts[220]))
e3=jG-aD
e4=25278320
e5=int32(*_u8(a,uint32(jF+(e3<<(uint(aD)%32)+e4))))
*_u8(a,uint32(c)+43)=uint8(e5)
jH=int32(*_u8(a,uint32(bt)+uint32(_consts[168])))
jI= *(*int32)(unsafe.Add(a,_consts[221]))
e6=jI-aD
bv=int32(*_u8(a,uint32(jH+(e6<<(uint(aD)%32)+e4))))
*_u8(a,uint32(c)+42)=uint8(bv)
e7=e3*5+e6
jJ=int32(*_u8(a,uint32(e7)+uint32(_consts[170])))
*_u8(a,uint32(c)+17)=uint8(jJ)
jK=int32(*_u8(a,uint32(e7)+uint32(_consts[171])))
*_u8(a,uint32(c)+16)=uint8(jK)
jL=int32(*_i8(a,uint32(e5)+uint32(_consts[172])))
*_i32(a,uint32(c)+48)=jL
aE=int32(*_i8(a,uint32(bv)+uint32(_consts[172])))
*_i32(a,uint32(c)+44)=aE
e8=0
if e8<aE{goto di
}
bw=e8
dj:if 12<=bw{goto dk
}
e9=bw
dl:fa= *_i32(a,uint32(bv<<2)+uint32(_consts[173]))
bx=e9
by=F+30
bz=fa
dm:if bx!=0{goto dn
}
fb= *_i32(a,uint32(c)+48)
fc=0
if fc<fb{goto do
}
bA=fc
dp:if 12<=bA{goto dq
}
fd=bA
dr:jO=int32(*_u8(a,uint32(c)+43))
jP= *_i32(a,uint32(jO<<2)+uint32(_consts[173]))
bB=fd
bC=F+42
bD=jP
ds:if bB!=0{goto dt
}
Fn29235(m,l0,l1,l2,F+12,F- -64,jA)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
aF=0
du:if aF==8192{goto dv
}
base.MemoryFill(m,aF+(l1+128),int32(0),int32(128))
aF=aF+256
goto du
f:jg= *_i32(a,uint32(l3)+8)
jh=m.G0
u=jh-16448
m.G0=u
eL=0
ji=4
b=u+12
*_u8(a,uint32(b))=uint8(ji)
*_i32(a,uint32(b)+8)=eL
*_i32(a,uint32(b)+4)=eL
az=2
jj=16
jk= *(*int32)(unsafe.Add(a,_consts[222]))
*_i32(a,uint32(b)+12)=jk
et=0
*_i64(a,uint32(b)+34)=et
*_i64(a,uint32(b)+26)=et
*_i64(a,uint32(b)+18)=et
jl=int32(*(*uint8)(unsafe.Add(a,_consts[166])))
jm= *(*int32)(unsafe.Add(a,_consts[223]))
eM=jm-az
eN=25278320
eO=int32(*_u8(a,uint32(jl+(eM<<(uint(az)%32)+eN))))
*_u8(a,uint32(b)+43)=uint8(eO)
jn=int32(*(*uint8)(unsafe.Add(a,_consts[168])))
jo= *(*int32)(unsafe.Add(a,_consts[224]))
eP=jo-az
bj=int32(*_u8(a,uint32(jn+(eP<<(uint(az)%32)+eN))))
*_u8(a,uint32(b)+42)=uint8(bj)
eQ=eM*5+eP
jp=int32(*_u8(a,uint32(eQ)+uint32(_consts[170])))
*_u8(a,uint32(b)+17)=uint8(jp)
jq=int32(*_u8(a,uint32(eQ)+uint32(_consts[171])))
*_u8(a,uint32(b)+16)=uint8(jq)
jr=int32(*_i8(a,uint32(eO)+uint32(_consts[172])))
*_i32(a,uint32(b)+48)=jr
aA=int32(*_i8(a,uint32(bj)+uint32(_consts[172])))
*_i32(a,uint32(b)+44)=aA
eR=0
if eR<aA{goto dw
}
bk=eR
dx:if 12<=bk{goto dy
}
eS=bk
dz:eT= *_i32(a,uint32(bj<<2)+uint32(_consts[173]))
bl=eS
bm=u+30
bn=eT
dA:if bl!=0{goto dB
}
eU= *_i32(a,uint32(b)+48)
eV=0
if eV<eU{goto dC
}
bo=eV
dD:if 12<=bo{goto dE
}
eW=bo
dF:ju=int32(*_u8(a,uint32(b)+43))
jv= *_i32(a,uint32(ju<<2)+uint32(_consts[173]))
bp=eW
bq=u+42
br=jv
dG:if bp!=0{goto dH
}
Fn29235(m,l0,l1,l2,u+12,u- -64,jg)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
aB=0
dI:if aB==8192{goto dJ
}
base.MemoryFill(m,aB+(l1+128),int32(0),int32(128))
aB=aB+256
goto dI
dw:bk=aA
goto dx
dy:eS=12
goto dz
dB:js=int32(*_i8(a,uint32(bn)))
O=1
jt=int32(uint32(js+O)>>(uint(O)%32))
*_u8(a,uint32(bm))=uint8(jt)
bl=bl-O
bm=bm+O
bn=bn+O
goto dA
dC:bo=eU
goto dD
dE:eW=12
goto dF
dH:jw=int32(*_i8(a,uint32(aA+eT-1)))
jx=int32(*_i8(a,uint32(br)))
P=1
jy=int32(uint32(jw+jx+P)>>(uint(P)%32))
*_u8(a,uint32(bq))=uint8(jy)
bp=bp-P
bq=bq+P
br=br+P
goto dG
a:return
dK:m.G0=u+16448
return
dJ:base.MemoryFill(m,l1- -8192,int32(0),int32(8192))
aC=256
bs=l1+128
dL:if aC==8192{goto dK
}
eX=128
base.MemoryCopy(m,bs,aC+l1,eX)
aC=aC+256
bs=bs+eX
goto dL
dg:jB=int32(*_u8(a,uint32(bu)+uint32(_consts[163])))
jC=int32(*_u8(a,uint32(bu)+uint32(_consts[164])))
e1=jC
e2=jB
goto dh
di:bw=aE
goto dj
dk:e9=12
goto dl
dn:jM=int32(*_i8(a,uint32(bz)))
Q=1
jN=int32(uint32(jM+Q)>>(uint(Q)%32))
*_u8(a,uint32(by))=uint8(jN)
bx=bx-Q
by=by+Q
bz=bz+Q
goto dm
do:bA=fb
goto dp
dq:fd=12
goto dr
dt:jQ=int32(*_i8(a,uint32(aE+fa-1)))
jR=int32(*_i8(a,uint32(bD)))
R=1
jS=int32(uint32(jQ+jR+R)>>(uint(R)%32))
*_u8(a,uint32(bC))=uint8(jS)
bB=bB-R
bC=bC+R
bD=bD+R
goto ds
dM:m.G0=eY
return
dv:aG=256
bE=l1+128
dN:if aG==8192{goto dM
}
fe=128
base.MemoryCopy(m,bE,l1+aG,fe)
aG=aG+256
bE=bE+fe
goto dN
c2:jW=int32(*_u8(a,uint32(bG)+uint32(_consts[163])))
jX=int32(*_u8(a,uint32(bG)+uint32(_consts[164])))
fh=jX
fi=jW
goto c3
c4:bI=aI
goto c5
c6:fp=12
goto c7
c9:j7=int32(*_i8(a,uint32(bL)))
S=1
j8=int32(uint32(j7+S)>>(uint(S)%32))
*_u8(a,uint32(bK))=uint8(j8)
bJ=bJ-S
bK=bK+S
bL=bL+S
goto c8
da:bM=fr
goto db
dc:ft=12
goto dd
df:kb=int32(*_i8(a,uint32(aI+fq-1)))
kc=int32(*_i8(a,uint32(bP)))
T=1
kd=int32(uint32(kb+kc+T)>>(uint(T)%32))
*_u8(a,uint32(bO))=uint8(kd)
bN=bN-T
bO=bO+T
bP=bP+T
goto de
cO:ki=int32(*_u8(a,uint32(bR)+uint32(_consts[163])))
kj=int32(*_u8(a,uint32(bR)+uint32(_consts[164])))
fw=kj
fx=ki
goto cP
cQ:bT=aK
goto cR
cS:fE=kk
goto cT
cV:kt=int32(*_i8(a,uint32(bW)))
U=1
ku=int32(uint32(kt+U)>>(uint(U)%32))
*_u8(a,uint32(bV))=uint8(ku)
bU=bU-U
bV=bV+U
bW=bW+U
goto cU
cW:bX=fG
goto cX
cY:fI=12
goto cZ
c1:kx=int32(*_i8(a,uint32(aK+fF-1)))
ky=int32(*_i8(a,uint32(b0)))
V=1
kz=int32(uint32(kx+ky+V)>>(uint(V)%32))
*_u8(a,uint32(bZ))=uint8(kz)
bY=bY-V
bZ=bZ+V
b0=b0+V
goto c0
cA:kE=int32(*_u8(a,uint32(b2)+uint32(_consts[163])))
kF=int32(*_u8(a,uint32(b2)+uint32(_consts[164])))
fK=kF
fL=kE
goto cB
cC:b4=aM
goto cD
cE:fS=12
goto cF
cH:kP=int32(*_i8(a,uint32(b7)))
W=1
kQ=int32(uint32(kP+W)>>(uint(W)%32))
*_u8(a,uint32(b6))=uint8(kQ)
b5=b5-W
b6=b6+W
b7=b7+W
goto cG
cI:b8=fU
goto cJ
cK:fW=12
goto cL
cN:kT=int32(*_i8(a,uint32(aM+fT-1)))
kU=int32(*_i8(a,uint32(cb)))
X=1
kV=int32(uint32(kT+kU+X)>>(uint(X)%32))
*_u8(a,uint32(ca))=uint8(kV)
b9=b9-X
ca=ca+X
cb=cb+X
goto cM
cm:k0=int32(*_u8(a,uint32(cd)+uint32(_consts[163])))
k1=int32(*_u8(a,uint32(cd)+uint32(_consts[164])))
fY=k1
fZ=k0
goto cn
co:cf=aO
goto cp
cq:f6=12
goto cr
ct:lb=int32(*_i8(a,uint32(ci)))
Y=1
lc=int32(uint32(lb+Y)>>(uint(Y)%32))
*_u8(a,uint32(ch))=uint8(lc)
cg=cg-Y
ch=ch+Y
ci=ci+Y
goto cs
cu:cj=f8
goto cv
cw:ga=12
goto cx
cz:lf=int32(*_i8(a,uint32(aO+f7-1)))
lg=int32(*_i8(a,uint32(cm)))
Z=1
lh=int32(uint32(lf+lg+Z)>>(uint(Z)%32))
*_u8(a,uint32(cl))=uint8(lh)
ck=ck-Z
cl=cl+Z
cm=cm+Z
goto cy
b8:ll=int32(*_u8(a,uint32(co)+uint32(_consts[163])))
lm=int32(*_u8(a,uint32(co)+uint32(_consts[164])))
gd=lm
ge=ll
goto b9
ca:cq=aQ
goto cb
cc:gl=12
goto cd
cf:lw=int32(*_i8(a,uint32(ct)))
aa=1
lx=int32(uint32(lw+aa)>>(uint(aa)%32))
*_u8(a,uint32(cs))=uint8(lx)
cr=cr-aa
cs=cs+aa
ct=ct+aa
goto ce
cg:cu=gn
goto ch
ci:gq=12
goto cj
cl:lA=int32(*_i8(a,uint32(aQ+gm-1)))
lB=int32(*_i8(a,uint32(cx)))
ab=1
lC=int32(uint32(lA+lB+ab)>>(uint(ab)%32))
*_u8(a,uint32(cw))=uint8(lC)
cv=cv-ab
cw=cw+ab
cx=cx+ab
goto ck
bU:lH=int32(*_u8(a,uint32(cz)+uint32(_consts[163])))
lI=int32(*_u8(a,uint32(cz)+uint32(_consts[164])))
gs=lI
gt=lH
goto bV
bW:cB=aS
goto bX
bY:gA=12
goto bZ
b1:lS=int32(*_i8(a,uint32(cE)))
ac=1
lT=int32(uint32(lS+ac)>>(uint(ac)%32))
*_u8(a,uint32(cD))=uint8(lT)
cC=cC-ac
cD=cD+ac
cE=cE+ac
goto b0
b2:cF=gC
goto b3
b4:gE=12
goto b5
b7:lW=int32(*_i8(a,uint32(aS+gB-1)))
lX=int32(*_i8(a,uint32(cI)))
ad=1
lY=int32(uint32(lW+lX+ad)>>(uint(ad)%32))
*_u8(a,uint32(cH))=uint8(lY)
cG=cG-ad
cH=cH+ad
cI=cI+ad
goto b6
bG:l6=int32(*_u8(a,uint32(cK)+uint32(_consts[163])))
l7=int32(*_u8(a,uint32(cK)+uint32(_consts[164])))
gH=l7
gI=l6
goto bH
bI:cM=aU
goto bJ
bK:gP=12
goto bL
bN:mh=int32(*_i8(a,uint32(cP)))
ae=1
mi=int32(uint32(mh+ae)>>(uint(ae)%32))
*_u8(a,uint32(cO))=uint8(mi)
cN=cN-ae
cO=cO+ae
cP=cP+ae
goto bM
bO:cQ=gR
goto bP
bQ:gT=12
goto bR
bT:ml=int32(*_i8(a,uint32(aU+gQ-1)))
mm=int32(*_i8(a,uint32(cT)))
af=1
mn=int32(uint32(ml+mm+af)>>(uint(af)%32))
*_u8(a,uint32(cS))=uint8(mn)
cR=cR-af
cS=cS+af
cT=cT+af
goto bS
bs:ms=int32(*_u8(a,uint32(cV)+uint32(_consts[163])))
mt=int32(*_u8(a,uint32(cV)+uint32(_consts[164])))
gV=mt
gW=ms
goto bt
bu:cX=aW
goto bv
bw:g3=12
goto bx
bz:mD=int32(*_i8(a,uint32(c0)))
ag=1
mE=int32(uint32(mD+ag)>>(uint(ag)%32))
*_u8(a,uint32(cZ))=uint8(mE)
cY=cY-ag
cZ=cZ+ag
c0=c0+ag
goto by
bA:c1=g5
goto bB
bC:g7=12
goto bD
bF:mH=int32(*_i8(a,uint32(aW+g4-1)))
mI=int32(*_i8(a,uint32(c4)))
ah=1
mJ=int32(uint32(mH+mI+ah)>>(uint(ah)%32))
*_u8(a,uint32(c3))=uint8(mJ)
c2=c2-ah
c3=c3+ah
c4=c4+ah
goto bE
be:mN=int32(*_u8(a,uint32(c6)+uint32(_consts[163])))
mO=int32(*_u8(a,uint32(c6)+uint32(_consts[164])))
ha=mO
hb=mN
goto bf
bg:c8=aY
goto bh
bi:hi=12
goto bj
bl:mY=int32(*_i8(a,uint32(db)))
ai=1
mZ=int32(uint32(mY+ai)>>(uint(ai)%32))
*_u8(a,uint32(da))=uint8(mZ)
c9=c9-ai
da=da+ai
db=db+ai
goto bk
bm:dc=hk
goto bn
bo:hm=12
goto bp
br:m2=int32(*_i8(a,uint32(aY+hj-1)))
m3=int32(*_i8(a,uint32(df)))
aj=1
m4=int32(uint32(m2+m3+aj)>>(uint(aj)%32))
*_u8(a,uint32(de))=uint8(m4)
dd=dd-aj
de=de+aj
df=df+aj
goto bq
a0:m9=int32(*_u8(a,uint32(dh)+uint32(_consts[163])))
na=int32(*_u8(a,uint32(dh)+uint32(_consts[164])))
ho=na
hp=m9
goto a1
a2:dj=a0
goto a3
a4:hw=12
goto a5
a7:nk=int32(*_i8(a,uint32(dm)))
ak=1
nl=int32(uint32(nk+ak)>>(uint(ak)%32))
*_u8(a,uint32(dl))=uint8(nl)
dk=dk-ak
dl=dl+ak
dm=dm+ak
goto a6
a8:dn=hy
goto a9
ba:hA=12
goto bb
bd:no=int32(*_i8(a,uint32(a0+hx-1)))
np=int32(*_i8(a,uint32(dq)))
al=1
nq=int32(uint32(no+np+al)>>(uint(al)%32))
*_u8(a,uint32(dp))=uint8(nq)
do=do-al
dp=dp+al
dq=dq+al
goto bc
aL:J=l0
a1=0
dO:if a1==64{goto dP
}
a4=l1+a1
i8=int64(*_i16(a,uint32(J+l2<<1)))
px=int64(*_i16(a,uint32(J)))
i9=i8+px
py=int64(*_i16(a,uint32(J+l2*6)))
ja=int64(*_i16(a,uint32(J+l2<<2)))
jb=py-ja
jc=(i9-jb)>>1
jd=jc-i8
*_u32(a,uint32(a4+12))=uint32(jd)
je=jc-ja
*_u32(a,uint32(a4+4))=uint32(je)
pz=jd+jb
*_u32(a,uint32(a4+8))=uint32(pz)
pA=i9-je
*_u32(a,uint32(a4))=uint32(pA)
J=J+2
a1=a1+16
goto dO
dQ:return
dP:a2=0
dR:if a2==16{goto dQ
}
am=l1+a2
hB=am+48
hC=am+16
i1=int64(*_u32(a,uint32(hC)))
pv=int64(*_u32(a,uint32(am)))
i2=i1+pv
pw=int64(*_u32(a,uint32(hB)))
hD=am+32
i3=int64(*_u32(a,uint32(hD)))
i4=pw-i3
i5=(i2-i4)>>1
i6=i5-i1
a3=2
*_i32(a,uint32(hB))=base.I32_wrap_i64(i6)<<(uint(a3)%32)
i7=i5-i3
*_i32(a,uint32(hC))=base.I32_wrap_i64(i7)<<(uint(a3)%32)
*_i32(a,uint32(hD))=base.I32_wrap_i64(i6+i4)<<(uint(a3)%32)
*_i32(a,uint32(am))=base.I32_wrap_i64(i2-i7)<<(uint(a3)%32)
a2=a2+4
goto dR
aM:nv=int32(*_u8(a,uint32(dt)+uint32(_consts[163])))
nw=int32(*_u8(a,uint32(dt)+uint32(_consts[164])))
hE=nw
hF=nv
goto aN
aO:dv=a6
goto aP
aQ:hM=12
goto aR
aT:nF=int32(*_i8(a,uint32(dy)))
an=1
nG=int32(uint32(nF+an)>>(uint(an)%32))
*_u8(a,uint32(dx))=uint8(nG)
dw=dw-an
dx=dx+an
dy=dy+an
goto aS
aU:dz=hO
goto aV
aW:hQ=12
goto aX
aZ:nJ=int32(*_i8(a,uint32(a6+hN-1)))
nK=int32(*_i8(a,uint32(dC)))
ao=1
nL=int32(uint32(nJ+nK+ao)>>(uint(ao)%32))
*_u8(a,uint32(dB))=uint8(nL)
dA=dA-ao
dB=dB+ao
dC=dC+ao
goto aY
ax:nP=int32(*_u8(a,uint32(dE)+uint32(_consts[163])))
nQ=int32(*_u8(a,uint32(dE)+uint32(_consts[164])))
hT=nQ
hU=nP
goto ay
az:dG=a8
goto aA
aB:h1=12
goto aC
aE:n0=int32(*_i8(a,uint32(dJ)))
ap=1
n1=int32(uint32(n0+ap)>>(uint(ap)%32))
*_u8(a,uint32(dI))=uint8(n1)
dH=dH-ap
dI=dI+ap
dJ=dJ+ap
goto aD
aF:dK=h3
goto aG
aH:h5=12
goto aI
aK:n4=int32(*_i8(a,uint32(a8+h2-1)))
n5=int32(*_i8(a,uint32(dN)))
aq=1
n6=int32(uint32(n4+n5+aq)>>(uint(aq)%32))
*_u8(a,uint32(dM))=uint8(n6)
dL=dL-aq
dM=dM+aq
dN=dN+aq
goto aJ
aj:od=int32(*_u8(a,uint32(dP)+uint32(_consts[163])))
oe=int32(*_u8(a,uint32(dP)+uint32(_consts[164])))
h8=oe
h9=od
goto ak
al:dR=ba
goto am
an:ih=12
goto ao
aq:oo=int32(*_i8(a,uint32(dU)))
ar=1
op=int32(uint32(oo+ar)>>(uint(ar)%32))
*_u8(a,uint32(dT))=uint8(op)
dS=dS-ar
dT=dT+ar
dU=dU+ar
goto ap
ar:dV=ij
goto as
at:il=12
goto au
aw:os=int32(*_i8(a,uint32(ba+ii-1)))
ot=int32(*_i8(a,uint32(dY)))
as=1
ou=int32(uint32(os+ot+as)>>(uint(as)%32))
*_u8(a,uint32(dX))=uint8(ou)
dW=dW-as
dX=dX+as
dY=dY+as
goto av
V:oz=int32(*_u8(a,uint32(d0)+uint32(_consts[163])))
oA=int32(*_u8(a,uint32(d0)+uint32(_consts[164])))
in=oA
io=oz
goto W
X:d2=bc
goto Y
Z:iv=12
goto aa
ac:oK=int32(*_i8(a,uint32(d5)))
at=1
oL=int32(uint32(oK+at)>>(uint(at)%32))
*_u8(a,uint32(d4))=uint8(oL)
d3=d3-at
d4=d4+at
d5=d5+at
goto ab
ad:d6=ix
goto ae
af:iz=12
goto ag
ai:oO=int32(*_i8(a,uint32(bc+iw-1)))
oP=int32(*_i8(a,uint32(d9)))
au=1
oQ=int32(uint32(oO+oP+au)>>(uint(au)%32))
*_u8(a,uint32(d8))=uint8(oQ)
d7=d7-au
d8=d8+au
d9=d9+au
goto ah
H:eb=be
goto I
J:iI=12
goto K
M:o3=int32(*_i8(a,uint32(ee)))
av=1
o4=int32(uint32(o3+av)>>(uint(av)%32))
*_u8(a,uint32(ed))=uint8(o4)
ec=ec-av
ed=ed+av
ee=ee+av
goto L
N:ef=iK
goto O
P:iM=12
goto Q
S:o7=int32(*_i8(a,uint32(be+iJ-1)))
o8=int32(*_i8(a,uint32(ei)))
aw=1
o9=int32(uint32(o7+o8+aw)>>(uint(aw)%32))
*_u8(a,uint32(eh))=uint8(o9)
eg=eg-aw
eh=eh+aw
ei=ei+aw
goto R
dS:m.G0=iA
return
U:ej=l1+128
bg=256
dT:if bg==4096{goto dS
}
iN=128
base.MemoryCopy(m,ej,l1+bg,iN)
ej=ej+iN
bg=bg+256
goto dT
v:el=bi
goto w
x:iV=12
goto y
A:pn=int32(*_i8(a,uint32(eo)))
ax=1
po=int32(uint32(pn+ax)>>(uint(ax)%32))
*_u8(a,uint32(en))=uint8(po)
em=em-ax
en=en+ax
eo=eo+ax
goto z
B:ep=iX
goto C
D:iZ=12
goto E
G:pr=int32(*_i8(a,uint32(bi+iW-1)))
ps=int32(*_i8(a,uint32(es)))
ay=1
pt=int32(uint32(pr+ps+ay)>>(uint(ay)%32))
*_u8(a,uint32(er))=uint8(pt)
eq=eq-ay
er=er+ay
es=es+ay
goto F
}
func Fn29638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int64,l10 int32,l11 int32){a:=m.M
var x,b8,b,b9,ca,cb,cc,cd,y,aK,z,aL,aM,aN,aO,ce int32
var cf,G,H,I,J,aP,o,h,K,L,aQ,aR,cg,e,p,N int32
var O,ch,ci,cj,ck,cl,cm,i,cn,aS,P,Q,R,S,T,U int32
var q,V,W,co,cp,X,aT,aU,r,aV,aW,Y,A,cq,cr,cs int32
var ct,cu,aX,aY,cv,cw,cx,aZ,f,B,cy,cz,cA,a0,a1,a2 int32
var Z,a3,cB,cC,a4,cD,cE,cF,cG,s,aa,a5,ab,ac,a6,a7 int32
var a8,cH,cI,ad,ae,af,ag,ah,t,c,d,ai,aj,a9,ba,u int32
var ak,al,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,j,cT,bb,am int32
var an,ao,ap,aq,ar,v,as,at,cU,cV,au,bc,av,g,bd,be int32
var k,aw,bf,ax,bg,bh,cW,cX,cY,bi,ay,bj,cZ,bk,c0,c1 int32
var c2,c3,bl,bm,bn,bo,bp,bq,br,bs,bt,c4,bu,c5,c6,c7 int32
var bv,bw,az,bx,C,by,D,c8,bz,bA,bB,E,c9,bC,bD,bE int32
var aA,da,aB,aC,bF,bG,bH,aD,bI,bJ,bK,F,bL,bM,w,aE int32
var aF,bN,bO,bP,bQ,bR,l,aG,aH,aI,bS,n,db,dc,bT,dd int32
var de,bU,bV,df,dg,bW,dh,di,bX,bY,bZ,dj,dk,aJ,dl,dm int32
var dn,do int32
var b0,b1,b2,b3,dp,b4,b5,b6,b7,dq int64
var dr,ds float64
x=0
b8=m.G0
b=b8-3600
m.G0=b
b9= *_i32(a,uint32(l4)+uint32(_consts[225]))
if b9!=0{goto l
}
if uint32(l1)<10{goto d
}
ca=int32(*_u8(a,uint32(l4)+uint32(_consts[228])))
if ca==0{goto d
}
cb= *_i32(a,uint32(l5)+4048)
cc= *_i32(a,uint32(cb))
cd=2
*_u8(a,uint32(cc)+133)=uint8(cd)
y=0
aK=256
base.MemoryFill(m,b+2560,y,aK)
base.MemoryFill(m,b+1536,y,aK)
*_i32(a,uint32(b)+512)=y
*_i32(a,uint32(b)+256)=y
z=4
aL=int32(*_u8(a,uint32(l1)+uint32(_consts[226])))
aM=int32(*_u8(a,uint32(l1)+uint32(_consts[227])))
aN= *_i32(a,uint32(l5)+44)
aO= *_i32(a,uint32(l4)+40)
ce= *_i32(a,uint32(l5)+28)
cf= *_i32(a,uint32(l4)+24)
G=ce
H=x
I=cf
J=x
m:if J<z<<(uint(aL)%32){goto n
}
r= *_i32(a,uint32(b)+512)
aV= *_i32(a,uint32(b)+256)
b2=base.I64_extend_i32_s(aV)
aW=aL+aM
Y=r-base.I32_wrap_i64(int64(uint64(b2*b2)>>(uint(base.I64_extend_i32_u(aW+4))%64)))
if l10!=0{goto o
}
p:A=0
*_i32(a,uint32(l7))=A
b3=base.I64_extend_i32_u(r)
*_i64(a,uint32(l6)+24)=b3
cq=int32(*_u8(a,uint32(l4)+uint32(_consts[228])))
if cq!=2{f=A
goto a
}
cr= *_i32(a,uint32(l0)+uint32(_consts[229]))
if cr<2{f=0
goto a
}
cs= *_i32(a,uint32(l4)+68)
ct=int32(*_i16(a,uint32(cs)+2))
cu= *_i32(a,uint32(l4)+uint32(_consts[230]))
aX=ct>>(uint(cu-5)%32)
aY=aX*aX
if uint32(aY)<=uint32(r){f=0
goto a
}
cv= *_i32(a,uint32(l4)+uint32(_consts[231]))
if uint32(aY)<=uint32(cv){f=0
goto a
}
cw=int32(*_u8(a,uint32(l4)+uint32(_consts[232])))
if cw!=0{f=0
goto a
}
cx=int32(*_u8(a,uint32(l4)+uint32(_consts[233])))
if cx!=0{f=0
goto a
}
aZ=1
*_i32(a,uint32(l7))=aZ
f=aZ
a:if l8!=0{Z=A
goto e
}
B= *_i32(a,uint32(l0)+uint32(_consts[234]))
if B==0{Z=A
goto e
}
cy= *_i32(a,uint32(l5)+4048)
cz= *_i32(a,uint32(cy))
cA=int32(*_u8(a,uint32(cz)+2))
a0=int32(*_u8(a,uint32(l1)+uint32(_consts[235])))
if B!=4{goto q
}
switch cA-13{case 0,3:goto r
default:}
q:if B<=0{goto s
}
a1=B<<5+a0<<3+25572064
t:dr= *_f64(a,uint32(a1))
if base.F64_lt(base.F64_convert_i64_s(l9),base.F64_mul(dr,base.F64_convert_i64_s(b3)))!=0{a2=1
goto u
}
s:a2=0
u:Z=a2
e:if(f|Z)&1!=0{goto v
}
a3=2
Fn29644(m,l0,l4,l1,l5,l2,l3,l7,int32(1)<<(uint(aW-a3)%32)>>(uint(a3)%32),b+2560,b+1536,aV,Y,r)
a=m.M
cB=m.ExcPending
if cB!=0{goto f
}
cC= *_i32(a,uint32(b)+512)
a4=cC
w:if l8==0{goto b
}
cD= *_i32(a,uint32(l7))
if cD==0{goto x
}
y: *_i32(a,uint32(l6))=0
*_i64(a,uint32(l6)+8)=base.I64_extend_i32_u(a4<<4)
b:m.G0=b+3600
return
l: *_i32(a,uint32(l7))=1
b0=0
*_i64(a,uint32(l6)+24)=b0
*_i64(a,uint32(l6)+8)=b0
*_i32(a,uint32(l6))=0
goto b
d:s=0
aa=1024
base.MemoryFill(m,b+2560,s,aa)
base.MemoryFill(m,b+1536,s,aa)
base.MemoryFill(m,b+512,s,aa)
*_i32(a,uint32(b)+3596)=s
*_i32(a,uint32(b)+3592)=s
a5=4
ab=int32(*_u8(a,uint32(l1)+uint32(_consts[226])))
ac=int32(*_u8(a,uint32(l1)+uint32(_consts[227])))
a6= *_i32(a,uint32(l5)+44)
a7=3
a8= *_i32(a,uint32(l4)+40)
cH= *_i32(a,uint32(l5)+28)
cI= *_i32(a,uint32(l4)+24)
ad=x
ae=cI
af=cH
ag=x
z:if ag<a5<<(uint(ab)%32){goto A
}
g= *_i32(a,uint32(b)+3596)
bd= *_i32(a,uint32(b)+3592)
b5=base.I64_extend_i32_s(bd)
be=ac+ab
k=g-base.I32_wrap_i64(int64(uint64(b5*b5)>>(uint(base.I64_extend_i32_u(be+4))%64)))
if l10!=0{goto B
}
C:aw=0
*_i32(a,uint32(l7))=aw
b6=base.I64_extend_i32_u(g)
*_i64(a,uint32(l6)+24)=b6
bf=2
ax=int32(*_u8(a,uint32(l4)+uint32(_consts[228])))
if ax==bf{goto D
}
bv=int32(*_u8(a,uint32(l1)+uint32(_consts[236])))
bw=int32(*_u8(a,uint32(ax)+uint32(_consts[237])))
if uint32(bv)<uint32(bw){goto E
}
az=bw
F:if 2<=uint32(az){goto G
}
bx=az
H:C=bx
g:if ax!=0{goto I
}
by=C
J:if 9<uint32(l1){goto K
}
D=C
L:c8= *_i32(a,uint32(l5)+4048)
bz= *_i32(a,uint32(c8))
bA=1
if uint32(D)<=uint32(bA){goto M
}
bB=D
N: *_u8(a,uint32(bz)+133)=uint8(bB)
if l8!=0{aA=aw
goto h
}
E= *_i32(a,uint32(l0)+uint32(_consts[234]))
if E==0{aA=aw
goto h
}
c9=int32(*_u8(a,uint32(bz)+2))
bC=int32(*_u8(a,uint32(l1)+uint32(_consts[235])))
if E!=4{goto O
}
switch c9-13{case 0,3:goto P
default:}
O:if E<=0{goto Q
}
bD=E<<5+bC<<3+25572064
R:ds= *_f64(a,uint32(bD))
if base.F64_lt(base.F64_convert_i64_s(l9),base.F64_mul(ds,base.F64_convert_i64_s(b6)))!=0{bE=1
goto S
}
Q:bE=0
S:aA=bE
h:da= *_i32(a,uint32(l7))
if da!=0{aJ=g
goto i
}
if aA!=0{aJ=g
goto i
}
aB=0
aC=256
base.MemoryFill(m,b+aC,aB,aC)
base.MemoryFill(m,b,aB,aC)
bF=2
bG=int32(1)<<(uint(be-bF)%32)
if uint32(D)<uint32(bF){goto T
}
bH=1
aD=ac-bH
bI=bH<<(uint(aD)%32)
bJ=0
if bJ<bI{goto U
}
bK=bJ
V:F=1
bL=int32(uint32(bK+F)>>(uint(F)%32))
bM=bL<<2
w=aB
aE=b+256
aF=b
W:if w<F<<(uint(ab-F)%32){goto X
}
bX=b+256
bY=int32(uint32(bG)>>2)
bZ=b
Y:Fn29644(m,l0,l4,l1,l5,l2,l3,l7,bY,bX,bZ,bd,k,g)
a=m.M
dj=m.ExcPending
if dj!=0{goto f
}
dk= *_i32(a,uint32(b)+3596)
aJ=dk
i:if l8==0{goto j
}
dl= *_i32(a,uint32(l7))
if dl==0{goto Z
}
k: *_i32(a,uint32(l6))=0
*_i64(a,uint32(l6)+8)=base.I64_extend_i32_u(aJ<<4)
j:goto b
n:aP=H<<2
o=0
h=aP+(b+2560)
K=b+1536+aP
L=H
aa:if z<<(uint(aM)%32)<=o{goto ab
}
aQ=b+512
aR=b+256
cg=m.G0
e=cg-16
m.G0=e
*_i64(a,uint32(e)+8)=0
p=0
N=o+I
O=o+G
ac:if p==8{goto ad
}
aS=16
P=0
Q=N
R=O
S=P
T=P
U=P
ae:if base.B2i32(S==aS)==0{goto af
}
*_i32(a,uint32(e+8+p))=T
*_i32(a,uint32(p+h))=U
aT=16
p=p+4
N=N+aT
O=O+aT
goto ac
ab:G=G+aN<<(uint(z)%32)
H=L
I=I+aO<<(uint(z)%32)
J=J+16
goto m
ag:m.G0=e+16
aU=8
o=o+32
h=h+aU
K=K+aU
L=L+2
goto aa
ad:ch= *_i32(a,uint32(aQ))
ci= *_i32(a,uint32(h)+4)
cj= *_i32(a,uint32(h))
*_i32(a,uint32(aQ))=ch+(ci+cj)
ck= *_i32(a,uint32(aR))
cl= *_i32(a,uint32(e)+12)
cm= *_i32(a,uint32(e)+8)
*_i32(a,uint32(aR))=ck+(cl+cm)
i=0
ah:if i==8{goto ag
}
cn= *_i32(a,uint32(i+h))
b1=int64(*_i32(a,uint32(e+8+i)))
*_i32(a,uint32(i+K))=cn-base.I32_wrap_i64(int64(uint64(b1*b1)>>8))
i=i+4
goto ah
af:q=0
V=T
W=U
ai:if base.B2i32(q==aS)!=0{Q=Q+aO
R=R+aN
S=S+1
T=V
U=W
goto ae
}
co=int32(*_u8(a,uint32(Q+q)))
cp=int32(*_u8(a,uint32(R+q)))
X=co-cp
q=q+1
V=X+V
W=X*X+W
goto ai
o: *_i32(a,uint32(l10))=Y
if uint32(l11)<uint32(Y){goto b
}
goto p
r:a1=a0<<3+25572224
goto t
v:a4=r
goto w
f:return
x:dp= *_i64(a,uint32(l6)+24)
cE=int32(*_u8(a,uint32(l1)+uint32(_consts[238])))
cF=int32(*_u8(a,uint32(l1)+uint32(_consts[239])))
Fn29647(m,l4,l1,dp,cE*cF,l6,l6+8)
a=m.M
cG= *_i32(a,uint32(l7))
if cG==0{goto b
}
goto y
A:ah=ad<<2
t=0
c=ah+(b+2560)
d=b+1536+ah
ai=ad
aj=b+512+ah
aj:if a5<<(uint(ac)%32)<=t{goto ak
}
a9=b+3596
ba=b+3592
u=0
ak=t+ae
al=t+af
al:if u==16{goto am
}
bb=8
am=0
an=ak
ao=al
ap=am
aq=am
ar=am
an:if base.B2i32(ap==bb)==0{goto ao
}
*_i32(a,uint32(u+d))=aq
*_i32(a,uint32(u+c))=ar
bc=8
u=u+4
ak=ak+bc
al=al+bc
goto al
ak:ad=ai
ae=ae+a8<<(uint(a7)%32)
af=af+a6<<(uint(a7)%32)
ag=ag+8
goto z
ap:av=16
t=t+32
c=c+av
d=d+av
ai=ai+4
aj=aj+av
goto aj
am:cJ= *_i32(a,uint32(a9))
cK= *_i32(a,uint32(c)+12)
cL= *_i32(a,uint32(c)+8)
cM= *_i32(a,uint32(c)+4)
cN= *_i32(a,uint32(c))
*_i32(a,uint32(a9))=cJ+(cK+(cL+(cM+cN)))
cO= *_i32(a,uint32(ba))
cP= *_i32(a,uint32(d)+12)
cQ= *_i32(a,uint32(d)+8)
cR= *_i32(a,uint32(d)+4)
cS= *_i32(a,uint32(d))
*_i32(a,uint32(ba))=cO+(cP+(cQ+(cR+cS)))
j=0
aq:if j==16{goto ap
}
cT= *_i32(a,uint32(j+c))
b4=int64(*_i32(a,uint32(j+d)))
*_i32(a,uint32(j+aj))=cT-base.I32_wrap_i64(int64(uint64(b4*b4)>>6))
j=j+4
goto aq
ao:v=0
as=aq
at=ar
ar:if base.B2i32(v==bb)!=0{an=an+a8
ao=ao+a6
ap=ap+1
aq=as
ar=at
goto an
}
cU=int32(*_u8(a,uint32(an+v)))
cV=int32(*_u8(a,uint32(ao+v)))
au=cU-cV
v=v+1
as=au+as
at=au*au+at
goto ar
B: *_i32(a,uint32(l10))=k
if uint32(l11)<uint32(k){goto b
}
goto C
D:bg= *_i32(a,uint32(l0)+uint32(_consts[229]))
if bg==0{goto as
}
bh=1
cW= *_i32(a,uint32(l4)+68)
cX=int32(*_i16(a,uint32(cW)+2))
cY= *_i32(a,uint32(l4)+uint32(_consts[230]))
bi=cX>>(uint(cY-5)%32)
ay=bi*bi
bj=ay<<(uint(bh)%32)
cZ= *_i32(a,uint32(l4)+uint32(_consts[240]))
bk=2
c0= *_i32(a,uint32(cZ>>6<<(uint(bk)%32))+uint32(_consts[241]))
if bk<=bg{goto at
}
bl=bh
au:bm=c0
bn=bl
bo=base.B2i32(uint32(k)<uint32(bj))
av:bp=0
if base.B2i32(bo==bp)&base.B2i32(uint32(g)<=uint32(int32(uint32(k*bm)>>2)))==bp{goto aw
}
bt=1
ax:c4=int32(*_u8(a,uint32(l0)+uint32(_consts[242])))
if c4==3{goto ay
}
az:C=bt
goto g
as:bm=8
bn=1
bo=0
goto av
at:if uint32(ay)<=uint32(g){goto c
}
c1= *_i32(a,uint32(l4)+uint32(_consts[231]))
if uint32(ay)<=uint32(c1){goto c
}
c2=int32(*_u8(a,uint32(l4)+uint32(_consts[232])))
if c2!=0{goto c
}
c3=int32(*_u8(a,uint32(l4)+uint32(_consts[233])))
if c3!=0{goto c
}
*_i32(a,uint32(l7))=1
c:bl=base.B2i32(uint32(bj)<=uint32(k))
goto au
aw:bq=2
br=int32(*_u8(a,uint32(l1)+uint32(_consts[236])))
if uint32(bq)<=uint32(br){goto aA
}
bs=br
aB:bt=bs
goto ax
aA:bs=bq
goto aB
ay:bu=1
c5= *_i32(a,uint32(l4)+uint32(_consts[243]))
c6= *_i32(a,uint32(c5))
c7=int32(*_u16(a,uint32(c6)+155))
if base.B2i32(uint32(c7&7-bu)<2)&bn!=0{C=bu
goto g
}
goto az
E:az=bv
goto F
G:bx=2
goto H
I:by=bf
goto J
K:D=by
goto L
M:bB=bA
goto N
P:bD=bC<<3+25572224
goto R
T:bX=b+2560
bY=bG
bZ=b+512
goto Y
U:bK=bI
goto V
X:bN=2
bO=w<<(uint(aD)%32)<<(uint(bN)%32)
bP=b+2560
bQ=b+1536
bR=(w|1)<<(uint(aD)%32)<<(uint(bN)%32)
l=0
aG=bL
aH=aF
aI=aE
aC:if aG==0{w=w+2
aE=bM+aE
aF=bM+aF
goto W
}
bS=l+(bO+bP)
n=4
db= *_i32(a,uint32(bS+n))
dc= *_i32(a,uint32(bS))
bT=l+(bR+bP)
dd= *_i32(a,uint32(bT))
de= *_i32(a,uint32(bT+n))
bU=db+dc+dd+de
*_i32(a,uint32(aI))=bU
bV=l+(bQ+bO)
df= *_i32(a,uint32(bV+n))
dg= *_i32(a,uint32(bV))
bW=l+(bQ+bR)
dh= *_i32(a,uint32(bW))
di= *_i32(a,uint32(bW+n))
b7=base.I64_extend_i32_s(df+dg+dh+di)
*_i32(a,uint32(aH))=bU-base.I32_wrap_i64(int64(uint64(b7*b7)>>8))
l=l+8
aG=aG-1
aH=aH+n
aI=aI+n
goto aC
Z:dq= *_i64(a,uint32(l6)+24)
dm=int32(*_u8(a,uint32(l1)+uint32(_consts[238])))
dn=int32(*_u8(a,uint32(l1)+uint32(_consts[239])))
Fn29647(m,l4,l1,dq,dm*dn,l6,l6+8)
a=m.M
do= *_i32(a,uint32(l7))
if do==0{goto j
}
goto k
goto k
}
func Fn29973(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var cD,B,q,cE,cF,C,f,cG,cH,g,D,E,F,G,H,I int32
var J,cI,K,L,N,O,P,Q,R,S,T,U,V,W,cJ,X int32
var h,Y,cK,Z,r,aa,ab,ac,ad,ae,af,ag,cL,ah,ai,aj int32
var ak,al,am,an,ao,ap,aq,ar,as,cM,b,at,i,c,j,k int32
var l,n,o,au,cN,av,s,cO,cP,aw,d,cQ,cR,e,ax,ay int32
var az,aA,aB,aC,aD,aE,aF,aG,cS,t,aH,aI,aJ,aK,cT,u int32
var aL,aM,aN,aO,aP,cU,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,cV,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,cW int32
var p,cX,be,v,bf,bg,bh,bi,bj,bk,bl,cY,bm,cZ,bn,w int32
var bo,bp,bq,br,bs,bt,bu,c0,bv,bw,bx,by,bz,bA,bB,bC int32
var bD,bE,bF,bG,bH,c1,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR int32
var bS,bT,c2,bU,bV,x,y,bW,bX,c3,bY,z,bZ,b0,b1,b2 int32
var b3,b4,b5,c4,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch int32
var c5,ci,c6,cj,A,ck,cl,cm,cn,co,cp,cq,c7,cr,cs,ct int32
var cu,cv,cw,cx,cy,cz,cA,cB,cC,c8 int32
cD=int32(*_u8(a,uint32(l0)))
B=8
q=int32(uint32(cD*19077)>>(uint(B)%32))
cE=int32(*_u8(a,uint32(l4)))
cF=int32(*_u8(a,uint32(l5)))
C=16
f=cE|cF<<(uint(C)%32)
cG=int32(*_u8(a,uint32(l2)))
cH=int32(*_u8(a,uint32(l3)))
g=cG|cH<<(uint(C)%32)
D=f+g*3+131074
E=int32(uint32(D)>>2)&255
F=q+int32(uint32(E*33050)>>(uint(B)%32))
G=17685
H=F-G
if uint32(G)<=uint32(F){I=240
}else{I=0
}
if uint32(H)<16384{J=int32(uint32(H)>>6)
}else{J=I
}
cI=J|15
*_u8(a,uint32(l6)+1)=uint8(cI)
K=int32(uint32(D)>>18)
L=8
N=q-(int32(uint32(K*13320)>>(uint(L)%32))+int32(uint32(E*6419)>>(uint(L)%32)))
O=N+8708
if-8708<=N{P=240
}else{P=0
}
if uint32(O)<16384{Q=int32(uint32(O)>>6)
}else{Q=P
}
R=int32(uint32(K*26149)>>8)+q
S=14234
T=R-S
U=240
if uint32(S)<=uint32(R){V=U
}else{V=0
}
if uint32(T)<16384{W=int32(uint32(T)>>6)&U
}else{W=V
}
cJ=int32(uint32(Q)>>4)|W
*_u8(a,uint32(l6))=uint8(cJ)
X=1
h=l8-X
Y=h>>(uint(X)%32)
if l1!=0{cK=int32(*_u8(a,uint32(l1)))
Z=8
r=int32(uint32(cK*19077)>>(uint(Z)%32))
aa=g+f*3+131074
ab=int32(uint32(aa)>>2)&255
ac=r+int32(uint32(ab*33050)>>(uint(Z)%32))
ad=17685
ae=ac-ad
if uint32(ad)<=uint32(ac){af=240
}else{af=0
}
if uint32(ae)<16384{ag=int32(uint32(ae)>>6)
}else{ag=af
}
cL=ag|15
*_u8(a,uint32(l7)+1)=uint8(cL)
ah=int32(uint32(aa)>>18)
ai=r+int32(uint32(ah*26149)>>8)
aj=14234
ak=ai-aj
al=240
if uint32(aj)<=uint32(ai){am=al
}else{am=0
}
if uint32(ak)<16384{an=int32(uint32(ak)>>6)&al
}else{an=am
}
ao=8
ap=r-(int32(uint32(ab*6419)>>(uint(ao)%32))+int32(uint32(ah*13320)>>(uint(ao)%32)))
aq=ap+8708
if-8708<=ap{ar=240
}else{ar=0
}
if uint32(aq)<16384{as=int32(uint32(aq)>>6)
}else{as=ar
}
cM=an|int32(uint32(as)>>4)
*_u8(a,uint32(l7))=uint8(cM)
}else{}
if Y<=0{x=f
y=g
}else{b=1
at=0
i=at
c=at
j=l0+b
k=g
l=f
n=l1+b
for{o=i+l6
au=3
cN=int32(*_u8(a,uint32(j)))
av=8
s=int32(uint32(cN*19077)>>(uint(av)%32))
cO=int32(*_u8(a,uint32(c+(l4+b))))
cP=int32(*_u8(a,uint32(c+(l5+b))))
aw=16
d=cO|cP<<(uint(aw)%32)
cQ=int32(*_u8(a,uint32(c+(l2+b))))
cR=int32(*_u8(a,uint32(c+(l3+b))))
e=cQ|cR<<(uint(aw)%32)
ax=d+(e+(k+l))+524296
ay=1
az=int32(uint32(ax+(e+l)<<(uint(ay)%32))>>(uint(au)%32))
aA=az+k
aB=int32(uint32(aA)>>(uint(ay)%32))&255
aC=s+int32(uint32(aB*33050)>>(uint(av)%32))
aD=17685
aE=aC-aD
if uint32(aD)<=uint32(aC){aF=240
}else{aF=0
}
if uint32(aE)<16384{aG=int32(uint32(aE)>>6)
}else{aG=aF
}
cS=aG|15
*_u8(a,uint32(o+au))=uint8(cS)
t=1
aH=int32(uint32(ax+(d+k)<<(uint(t)%32))>>3)
aI=aH+e
aJ=int32(uint32(aI)>>(uint(t)%32))&255
aK=8
cT=int32(*_u8(a,uint32(j+t)))
u=int32(uint32(cT*19077)>>(uint(aK)%32))
aL=int32(uint32(aJ*33050)>>(uint(aK)%32))+u
aM=17685
aN=aL-aM
if uint32(aM)<=uint32(aL){aO=240
}else{aO=0
}
if uint32(aN)<16384{aP=int32(uint32(aN)>>6)
}else{aP=aO
}
cU=aP|15
*_u8(a,uint32(o+5))=uint8(cU)
aQ=int32(uint32(aA)>>17)
aR=8
aS=s-(int32(uint32(aQ*13320)>>(uint(aR)%32))+int32(uint32(aB*6419)>>(uint(aR)%32)))
aT=aS+8708
if-8708<=aS{aU=240
}else{aU=0
}
if uint32(aT)<16384{aV=int32(uint32(aT)>>6)
}else{aV=aU
}
aW=int32(uint32(aQ*26149)>>8)+s
aX=14234
aY=aW-aX
aZ=240
if uint32(aX)<=uint32(aW){a0=aZ
}else{a0=0
}
if uint32(aY)<16384{a1=int32(uint32(aY)>>6)&aZ
}else{a1=a0
}
cV=int32(uint32(aV)>>4)|a1
*_u8(a,uint32(o+2))=uint8(cV)
a2=int32(uint32(aI)>>17)
a3=8
a4=u-(int32(uint32(a2*13320)>>(uint(a3)%32))+int32(uint32(aJ*6419)>>(uint(a3)%32)))
a5=a4+8708
if-8708<=a4{a6=240
}else{a6=0
}
if uint32(a5)<16384{a7=int32(uint32(a5)>>6)
}else{a7=a6
}
a8=int32(uint32(a2*26149)>>8)+u
a9=14234
ba=a8-a9
bb=240
if uint32(a9)<=uint32(a8){bc=bb
}else{bc=0
}
if uint32(ba)<16384{bd=int32(uint32(ba)>>6)&bb
}else{bd=bc
}
cW=int32(uint32(a7)>>4)|bd
*_u8(a,uint32(o+4))=uint8(cW)
if l1!=0{p=i+l7
cX=int32(*_u8(a,uint32(n)))
be=8
v=int32(uint32(cX*19077)>>(uint(be)%32))
bf=l+aH
bg=int32(uint32(bf)>>1)&255
bh=v+int32(uint32(bg*33050)>>(uint(be)%32))
bi=17685
bj=bh-bi
if uint32(bi)<=uint32(bh){bk=240
}else{bk=0
}
if uint32(bj)<16384{bl=int32(uint32(bj)>>6)
}else{bl=bk
}
cY=bl|15
*_u8(a,uint32(p+3))=uint8(cY)
bm=1
cZ=int32(*_u8(a,uint32(n+bm)))
bn=8
w=int32(uint32(cZ*19077)>>(uint(bn)%32))
bo=d+az
bp=int32(uint32(bo)>>(uint(bm)%32))&255
bq=w+int32(uint32(bp*33050)>>(uint(bn)%32))
br=17685
bs=bq-br
if uint32(br)<=uint32(bq){bt=240
}else{bt=0
}
if uint32(bs)<16384{bu=int32(uint32(bs)>>6)
}else{bu=bt
}
c0=bu|15
*_u8(a,uint32(p+5))=uint8(c0)
bv=int32(uint32(bf)>>17)
bw=v+int32(uint32(bv*26149)>>8)
bx=14234
by=bw-bx
bz=240
if uint32(bx)<=uint32(bw){bA=bz
}else{bA=0
}
if uint32(by)<16384{bB=int32(uint32(by)>>6)&bz
}else{bB=bA
}
bC=8
bD=v-(int32(uint32(bg*6419)>>(uint(bC)%32))+int32(uint32(bv*13320)>>(uint(bC)%32)))
bE=bD+8708
if-8708<=bD{bF=240
}else{bF=0
}
if uint32(bE)<16384{bG=int32(uint32(bE)>>6)
}else{bG=bF
}
bH=4
c1=bB|int32(uint32(bG)>>(uint(bH)%32))
*_u8(a,uint32(p+2))=uint8(c1)
bI=int32(uint32(bo)>>17)
bJ=w+int32(uint32(bI*26149)>>8)
bK=14234
bL=bJ-bK
bM=240
if uint32(bK)<=uint32(bJ){bN=bM
}else{bN=0
}
if uint32(bL)<16384{bO=int32(uint32(bL)>>6)&bM
}else{bO=bN
}
bP=8
bQ=w-(int32(uint32(bp*6419)>>(uint(bP)%32))+int32(uint32(bI*13320)>>(uint(bP)%32)))
bR=bQ+8708
if-8708<=bQ{bS=240
}else{bS=0
}
if uint32(bR)<16384{bT=int32(uint32(bR)>>6)
}else{bT=bS
}
c2=bO|int32(uint32(bT)>>4)
*_u8(a,uint32(p+bH))=uint8(c2)
}else{}
bU=2
bV=c+1
if Y!=bV{i=i+4
c=bV
j=j+bU
k=e
l=d
n=n+bU
continue
}
break
break
}
x=d
y=e
}
if l8&1!=0{}else{bW=h<<1
bX=l6+bW
c3=int32(*_u8(a,uint32(l0+h)))
bY=8
z=int32(uint32(c3*19077)>>(uint(bY)%32))
bZ=x+y*3+131074
b0=int32(uint32(bZ)>>2)&255
b1=z+int32(uint32(b0*33050)>>(uint(bY)%32))
b2=17685
b3=b1-b2
if uint32(b2)<=uint32(b1){b4=240
}else{b4=0
}
if uint32(b3)<16384{b5=int32(uint32(b3)>>6)
}else{b5=b4
}
c4=b5|15
*_u8(a,uint32(bX)+1)=uint8(c4)
b6=int32(uint32(bZ)>>18)
b7=z+int32(uint32(b6*26149)>>8)
b8=14234
b9=b7-b8
ca=240
if uint32(b8)<=uint32(b7){cb=ca
}else{cb=0
}
if uint32(b9)<16384{cc=int32(uint32(b9)>>6)&ca
}else{cc=cb
}
cd=8
ce=z-(int32(uint32(b0*6419)>>(uint(cd)%32))+int32(uint32(b6*13320)>>(uint(cd)%32)))
cf=ce+8708
if-8708<=ce{cg=240
}else{cg=0
}
if uint32(cf)<16384{ch=int32(uint32(cf)>>6)
}else{ch=cg
}
c5=cc|int32(uint32(ch)>>4)
*_u8(a,uint32(bX))=uint8(c5)
if l1==0{}else{ci=l7+bW
c6=int32(*_u8(a,uint32(l1+h)))
cj=8
A=int32(uint32(c6*19077)>>(uint(cj)%32))
ck=y+x*3+131074
cl=int32(uint32(ck)>>2)&255
cm=A+int32(uint32(cl*33050)>>(uint(cj)%32))
cn=17685
co=cm-cn
if uint32(cn)<=uint32(cm){cp=240
}else{cp=0
}
if uint32(co)<16384{cq=int32(uint32(co)>>6)
}else{cq=cp
}
c7=cq|15
*_u8(a,uint32(ci)+1)=uint8(c7)
cr=int32(uint32(ck)>>18)
cs=A+int32(uint32(cr*26149)>>8)
ct=14234
cu=cs-ct
cv=240
if uint32(ct)<=uint32(cs){cw=cv
}else{cw=0
}
if uint32(cu)<16384{cx=int32(uint32(cu)>>6)&cv
}else{cx=cw
}
cy=8
cz=A-(int32(uint32(cl*6419)>>(uint(cy)%32))+int32(uint32(cr*13320)>>(uint(cy)%32)))
cA=cz+8708
if-8708<=cz{cB=240
}else{cB=0
}
if uint32(cA)<16384{cC=int32(uint32(cA)>>6)
}else{cC=cB
}
c8=cx|int32(uint32(cC)>>4)
*_u8(a,uint32(ci))=uint8(c8)
}
}
return
}
func Fn31886(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bj,du,dv,dw,b,dx,dy,bk,dz,w,Y,an,dA,dB,dC,dD int32
var dE,dF,ao,bl,dG,ap,aq,dH,ar,j,bm,H,as,at,dI,dJ int32
var bn,dK,bo,bp,dL,bq,au,br,av,bs,I,dM,aw,ax,dN,ay int32
var bt,g,bu,bv,bw,k,az,aA,aB,dO,dP,bx,dQ,by,bz,dR int32
var bA,dS,dT,h,dU,dV,dW,bB,bC,bD,Z,J,dX,i,dY,dZ int32
var d0,bE,d1,d2,d3,d4,d5,K,aC,bF,d6,d7,d8,d9,ea,eb int32
var ec,ed,ee,ef,L,aD,bG,eg,eh,ei,ej,ek,el,bH,aa,bI int32
var em,en,eo,ep,eq,er,es,N,et,eu,ev,ew,ex,ey,ez,ab int32
var bJ,eA,eB,eC,eD,eE,eF,eG,bK,eH,eI,eJ,eK,c,eL,eM int32
var eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2 int32
var e3,e4,e5,e6,e7,e8,e9,bL,fa,fb,fc,fd,fe,ff,fg,fh int32
var fi,fj,fk,fl,fm,e,x,bM,bN,fn,bO,bP,fo,bQ,ac,aE int32
var bR,bS,fp,bT,fq,aF,aG,fr,aH,l,bU,O,f,y,bV,bW int32
var fs,bX,bY,ft,bZ,ad,aI,b0,b1,fu,b2,fv,aJ,aK,fw,aL int32
var n,b3,P,b4,z,b5,b6,fx,b7,b8,fy,b9,ae,aM,ca,cb int32
var fz,cc,fA,aN,aO,fB,aP,o,cd,Q,ce,A,cf,cg,fC,ch int32
var ci,fD,cj,af,aQ,ck,cl,fE,cm,fF,aR,aS,fG,aT,p,cn int32
var R,co,B,cp,cq,fH,cr,cs,fI,ct,ag,aU,cu,cv,fJ,cw int32
var fK,aV,aW,fL,aX,q,cx,S,cy,C,cz,cA,fM,cB,cC,fN int32
var cD,ah,aY,cE,cF,fO,cG,fP,aZ,a0,fQ,a1,r,cH,T,cI int32
var D,cJ,cK,fR,cL,cM,fS,cN,ai,a2,cO,cP,fT,cQ,fU,a3 int32
var a4,fV,a5,s,cR,U,cS,E,cT,cU,fW,cV,cW,fX,cX,aj int32
var a6,cY,cZ,fY,c0,fZ,a7,a8,f0,a9,t,c1,V,c2,F,c3 int32
var c4,f1,c5,c6,f2,c7,ak,ba,c8,c9,f3,da,f4,bb,bc,f5 int32
var bd,u,db,W,dc,G,dd,de,f6,df,dg,f7,dh,al,be,di int32
var dj,f8,dk,f9,bf,bg,ga,bh,v,dl,X,dm,dn,d,gb,gc int32
var gd,ge,gf,bi,gg,gh,gi,gj,gk,gl,do,gm,gn,gp,gq,gr int32
var gs,dp,gt,gu,gv,gw,gx,gy,dq,gz,gA,gB,gC,gD,gE,dr int32
var gF,gG,gH,gI,gJ,gK,ds,gL,gM,gN,gO,gP,gQ,dt,gR,gS int32
var gT,gU,gV,gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5,g6 int32
var am int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dS,dU,d7,d9,eh,ej,eD,fh,fl,gn,gu,gA,gC,gG,gM,gS
_,_=gU,gX
bj=0
du=m.G0
dv=m.G4
if du-dv<65536{goto y
}
dw=m.G0
b=dw-224
m.G0=b
dx= *_i32(a,uint32(l2))
if 0<dx{goto r
}
Fn31887(m,l0)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if l4==0{goto z
}
w=l4
Y=bj
A:an=25837996
dA= *_i32(a,uint32(l2))
if 0<dA{h=an
goto s
}
dB= *_i32(a,uint32(w)+68)
if dB!=10{h=an
goto s
}
dC=int32(*_i8(a,uint32(w)+72))
if dC!=0{h=an
goto s
}
dD= *_i32(a,uint32(w))
dE= *_i32(a,uint32(dD)+12)
m.T0[dE].(func(*base.Module,int32,int32))(m,b+160,w)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
ao=b+160
bl=0
dG= *_i32(a,uint32(ao)+8)
ap=int32(*_i16(a,uint32(ao)+4))
if ap<bl{goto B
}
aq=ap>>5
C:if uint32(aq)<=uint32(bl){H=65535
goto e
}
dH= *_i32(a,uint32(ao)+16)
if ap&2!=0{goto D
}
ar=dH
E:j=int32(*_u16(a,uint32(ar+0)))
if j&63488!=55296{H=j
goto e
}
if j&1024==0{goto F
}
H=j
e:as=H
G:at=l0+260
dI=int32(*_u8(a,uint32(at)+4))
if dI&1!=0{goto H
}
I:bn=0
dK= *_i32(a,uint32(l0)+268)
bo=int32(*_i16(a,uint32(l0)+264))
if bo<bn{goto J
}
bp=bo>>5
K:Fn35557(m,at,bn,bp,as)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bq=as
au=0
br=bj
L:av=b+160
if uint32(bq)<65536{goto M
}
bs=2
N:I=bs+br
dM= *_i32(a,uint32(av)+8)
aw=int32(*_i16(a,uint32(av)+4))
if aw<0{goto O
}
ax=aw>>5
P:if uint32(ax)<=uint32(I){k=65535
goto c
}
dN= *_i32(a,uint32(av)+16)
if aw&2!=0{goto Q
}
ay=dN
R:bt=ay+I<<1
g=int32(*_u16(a,uint32(bt)))
if g&63488!=55296{k=g
goto c
}
if g&1024==0{goto S
}
if I<=0{k=g
goto c
}
bw=int32(*_u16(a,uint32(bt-2)))
if bw&64512!=55296{k=g
goto c
}
k=g+bw<<10-56613888
c:az=k
T:aA=l0+au
aB=aA+1156
dO=int32(*_u8(a,uint32(aB)+4))
if dO&1!=0{goto U
}
V:bx=0
dQ= *_i32(a,uint32(aA+1164))
by=int32(*_i16(a,uint32(aA+1160)))
if by<bx{goto W
}
bz=by>>5
X:Fn35557(m,aB,bx,bz,az)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
bA=au- -64
if bA!=576{bq=az
au=bA
br=I
goto L
}
dS=Fn35521(m,b+160)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
h=w+73
s:dU=Fn37985(m,l0+2426,h)
a=m.M
dV=int32(*_u8(a,uint32(l1)+4))
switch dV{case 0:bD=9844351
goto u
case 1:goto Y
case 2:goto Z
default:}
base.Wasm_trap_unreachable()
for{}
y:base.Wasm_trap_unreachable()
for{}
r:m.G0=b+224
return
a:return
z:bk=Fn32906(m,l1,l2)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
w=bk
Y=bk
goto A
B:aq=dG
goto C
D:ar=b+166
goto E
F:if 1==aq{H=j
goto e
}
bm=int32(*_u16(a,uint32(ar+2)))
if bm&64512!=56320{H=j
goto e
}
as=j<<10+bm-56613888
goto G
H:dJ=2
*_u16(a,uint32(at)+4)=uint16(dJ)
goto I
J:bp=dK
goto K
M:bs=1
goto N
O:ax=dM
goto P
Q:ay=b+166
goto R
S:bu=I+1
if bu==ax{k=g
goto c
}
bv=int32(*_u16(a,uint32(ay+bu<<1)))
if bv&64512!=56320{k=g
goto c
}
az=g<<10+bv-56613888
goto T
U:dP=2
*_u16(a,uint32(aB)+4)=uint16(dP)
goto V
W:bz=dQ
goto X
v:J=Fn35658(m,0,Z,l2)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
i=Fn35660(m,J,25838001,0,l2)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ= *_i32(a,uint32(l2))
if 0<dZ{goto aa
}
bE=0
if l2==bE{goto ab
}
d1= *_i32(a,uint32(l2))
if d1<=0{goto ac
}
ad:K=0
f:aC=0
bF=Fn34401(m,b+160,K,aC,aC,aC)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
d7=Fn34405(m,l0+1964,bF)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
d9=Fn34397(m,bF)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if l2==0{goto ae
}
eb= *_i32(a,uint32(l2))
if eb<=0{goto af
}
ag:L=0
g:aD=0
bG=Fn34401(m,b+160,L,aD,aD,aD)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh=Fn34405(m,l0+2000,bG)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej=Fn34397(m,bG)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
am=0
*_i64(a,uint32(b)+128)=am
*_i32(a,uint32(b)+124)=l0
*_i32(a,uint32(b)+120)=25838140
*_i64(a,uint32(b)+136)=am
*_i64(a,uint32(b)+144)=am
*_i64(a,uint32(b)+149)=am
el=Fn37990(m,h,25837996)
a=m.M
if el!=0{goto ah
}
bL=1
ai:if bL&1!=0{goto t
}
fa=int32(*_u8(a,uint32(b)+154))
if fa==0{goto t
}
fb=int32(*_u8(a,uint32(b)+155))
if fb==0{goto t
}
fc=int32(*_u8(a,uint32(b)+156))
if fc!=0{goto aj
}
t:Fn35664(m,J,25838032,b+120,l2)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe= *_i32(a,uint32(l2))
if 0<fe{goto d
}
aj:ff=int32(*_u8(a,uint32(b)+138))
if ff==0{goto ak
}
al:fj=int32(*_u8(a,uint32(b)+145))
if fj==0{goto am
}
an:e= -1
x=l0+260
bM=0
bN=2147483647
fn= *_i32(a,uint32(x)+16)
bO=int32(*_u16(a,uint32(x)+4))
if bO&2!=0{goto ao
}
bP=fn
ap:fo= *_i32(a,uint32(x)+8)
bQ=base.I32_extend16_s(bO)
if bQ<0{goto aq
}
ac=bQ>>5
ar:if bM<ac{goto as
}
aE=ac
at:bR=ac-aE
if bN<bR{goto au
}
bS=bR
av:fp=Fn35775(m,bP+aE<<1,bS)
a=m.M
if fp!=1{d=e
goto b
}
bT=0
fq= *_i32(a,uint32(x)+8)
aF=int32(*_i16(a,uint32(x)+4))
if aF<bT{goto aw
}
aG=aF>>5
ax:if uint32(aG)<=uint32(bT){O=65535
goto h
}
fr= *_i32(a,uint32(x)+16)
if aF&2!=0{goto ay
}
aH=fr
az:l=int32(*_u16(a,uint32(aH+0)))
if l&63488!=55296{O=l
goto h
}
if l&1024==0{goto aA
}
O=l
h:f=O
aB:y=l0+1156
bV=0
bW=2147483647
fs= *_i32(a,uint32(y)+16)
bX=int32(*_u16(a,uint32(y)+4))
if bX&2!=0{goto aC
}
bY=fs
aD:ft= *_i32(a,uint32(y)+8)
bZ=base.I32_extend16_s(bX)
if bZ<0{goto aE
}
ad=bZ>>5
aF:if bV<ad{goto aG
}
aI=ad
aH:b0=ad-aI
if bW<b0{goto aI
}
b1=b0
aJ:fu=Fn35775(m,bY+aI<<1,b1)
a=m.M
if fu!=1{d=e
goto b
}
b2=0
fv= *_i32(a,uint32(y)+8)
aJ=int32(*_i16(a,uint32(y)+4))
if aJ<b2{goto aK
}
aK=aJ>>5
aL:if uint32(aK)<=uint32(b2){P=65535
goto i
}
fw= *_i32(a,uint32(y)+16)
if aJ&2!=0{goto aM
}
aL=fw
aN:n=int32(*_u16(a,uint32(aL+0)))
if n&63488!=55296{P=n
goto i
}
if n&1024==0{goto aO
}
P=n
i:b4=P
aP:if b4!=f+1{d=e
goto b
}
z=l0+1220
b5=0
b6=2147483647
fx= *_i32(a,uint32(z)+16)
b7=int32(*_u16(a,uint32(z)+4))
if b7&2!=0{goto aQ
}
b8=fx
aR:fy= *_i32(a,uint32(z)+8)
b9=base.I32_extend16_s(b7)
if b9<0{goto aS
}
ae=b9>>5
aT:if b5<ae{goto aU
}
aM=ae
aV:ca=ae-aM
if b6<ca{goto aW
}
cb=ca
aX:fz=Fn35775(m,b8+aM<<1,cb)
a=m.M
if fz!=1{d=e
goto b
}
cc=0
fA= *_i32(a,uint32(z)+8)
aN=int32(*_i16(a,uint32(z)+4))
if aN<cc{goto aY
}
aO=aN>>5
aZ:if uint32(aO)<=uint32(cc){Q=65535
goto j
}
fB= *_i32(a,uint32(z)+16)
if aN&2!=0{goto a0
}
aP=fB
a1:o=int32(*_u16(a,uint32(aP+0)))
if o&63488!=55296{Q=o
goto j
}
if o&1024==0{goto a2
}
Q=o
j:ce=Q
a3:if ce!=f+2{d=e
goto b
}
A=l0+1284
cf=0
cg=2147483647
fC= *_i32(a,uint32(A)+16)
ch=int32(*_u16(a,uint32(A)+4))
if ch&2!=0{goto a4
}
ci=fC
a5:fD= *_i32(a,uint32(A)+8)
cj=base.I32_extend16_s(ch)
if cj<0{goto a6
}
af=cj>>5
a7:if cf<af{goto a8
}
aQ=af
a9:ck=af-aQ
if cg<ck{goto ba
}
cl=ck
bb:fE=Fn35775(m,ci+aQ<<1,cl)
a=m.M
if fE!=1{d=e
goto b
}
cm=0
fF= *_i32(a,uint32(A)+8)
aR=int32(*_i16(a,uint32(A)+4))
if aR<cm{goto bc
}
aS=aR>>5
bd:if uint32(aS)<=uint32(cm){R=65535
goto k
}
fG= *_i32(a,uint32(A)+16)
if aR&2!=0{goto be
}
aT=fG
bf:p=int32(*_u16(a,uint32(aT+0)))
if p&63488!=55296{R=p
goto k
}
if p&1024==0{goto bg
}
R=p
k:co=R
bh:if co!=f+3{d=e
goto b
}
B=l0+1348
cp=0
cq=2147483647
fH= *_i32(a,uint32(B)+16)
cr=int32(*_u16(a,uint32(B)+4))
if cr&2!=0{goto bi
}
cs=fH
bj:fI= *_i32(a,uint32(B)+8)
ct=base.I32_extend16_s(cr)
if ct<0{goto bk
}
ag=ct>>5
bl:if cp<ag{goto bm
}
aU=ag
bn:cu=ag-aU
if cq<cu{goto bo
}
cv=cu
bp:fJ=Fn35775(m,cs+aU<<1,cv)
a=m.M
if fJ!=1{d=e
goto b
}
cw=0
fK= *_i32(a,uint32(B)+8)
aV=int32(*_i16(a,uint32(B)+4))
if aV<cw{goto bq
}
aW=aV>>5
br:if uint32(aW)<=uint32(cw){S=65535
goto l
}
fL= *_i32(a,uint32(B)+16)
if aV&2!=0{goto bs
}
aX=fL
bt:q=int32(*_u16(a,uint32(aX+0)))
if q&63488!=55296{S=q
goto l
}
if q&1024==0{goto bu
}
S=q
l:cy=S
bv:if cy!=f+4{d=e
goto b
}
C=l0+1412
cz=0
cA=2147483647
fM= *_i32(a,uint32(C)+16)
cB=int32(*_u16(a,uint32(C)+4))
if cB&2!=0{goto bw
}
cC=fM
bx:fN= *_i32(a,uint32(C)+8)
cD=base.I32_extend16_s(cB)
if cD<0{goto by
}
ah=cD>>5
bz:if cz<ah{goto bA
}
aY=ah
bB:cE=ah-aY
if cA<cE{goto bC
}
cF=cE
bD:fO=Fn35775(m,cC+aY<<1,cF)
a=m.M
if fO!=1{d=e
goto b
}
cG=0
fP= *_i32(a,uint32(C)+8)
aZ=int32(*_i16(a,uint32(C)+4))
if aZ<cG{goto bE
}
a0=aZ>>5
bF:if uint32(a0)<=uint32(cG){T=65535
goto m
}
fQ= *_i32(a,uint32(C)+16)
if aZ&2!=0{goto bG
}
a1=fQ
bH:r=int32(*_u16(a,uint32(a1+0)))
if r&63488!=55296{T=r
goto m
}
if r&1024==0{goto bI
}
T=r
m:cI=T
bJ:if cI!=f+5{d=e
goto b
}
D=l0+1476
cJ=0
cK=2147483647
fR= *_i32(a,uint32(D)+16)
cL=int32(*_u16(a,uint32(D)+4))
if cL&2!=0{goto bK
}
cM=fR
bL:fS= *_i32(a,uint32(D)+8)
cN=base.I32_extend16_s(cL)
if cN<0{goto bM
}
ai=cN>>5
bN:if cJ<ai{goto bO
}
a2=ai
bP:cO=ai-a2
if cK<cO{goto bQ
}
cP=cO
bR:fT=Fn35775(m,cM+a2<<1,cP)
a=m.M
if fT!=1{d=e
goto b
}
cQ=0
fU= *_i32(a,uint32(D)+8)
a3=int32(*_i16(a,uint32(D)+4))
if a3<cQ{goto bS
}
a4=a3>>5
bT:if uint32(a4)<=uint32(cQ){U=65535
goto n
}
fV= *_i32(a,uint32(D)+16)
if a3&2!=0{goto bU
}
a5=fV
bV:s=int32(*_u16(a,uint32(a5+0)))
if s&63488!=55296{U=s
goto n
}
if s&1024==0{goto bW
}
U=s
n:cS=U
bX:if cS!=f+6{d=e
goto b
}
E=l0+1540
cT=0
cU=2147483647
fW= *_i32(a,uint32(E)+16)
cV=int32(*_u16(a,uint32(E)+4))
if cV&2!=0{goto bY
}
cW=fW
bZ:fX= *_i32(a,uint32(E)+8)
cX=base.I32_extend16_s(cV)
if cX<0{goto b0
}
aj=cX>>5
b1:if cT<aj{goto b2
}
a6=aj
b3:cY=aj-a6
if cU<cY{goto b4
}
cZ=cY
b5:fY=Fn35775(m,cW+a6<<1,cZ)
a=m.M
if fY!=1{d=e
goto b
}
c0=0
fZ= *_i32(a,uint32(E)+8)
a7=int32(*_i16(a,uint32(E)+4))
if a7<c0{goto b6
}
a8=a7>>5
b7:if uint32(a8)<=uint32(c0){V=65535
goto o
}
f0= *_i32(a,uint32(E)+16)
if a7&2!=0{goto b8
}
a9=f0
b9:t=int32(*_u16(a,uint32(a9+0)))
if t&63488!=55296{V=t
goto o
}
if t&1024==0{goto ca
}
V=t
o:c2=V
cb:if c2!=f+7{d=e
goto b
}
F=l0+1604
c3=0
c4=2147483647
f1= *_i32(a,uint32(F)+16)
c5=int32(*_u16(a,uint32(F)+4))
if c5&2!=0{goto cc
}
c6=f1
cd:f2= *_i32(a,uint32(F)+8)
c7=base.I32_extend16_s(c5)
if c7<0{goto ce
}
ak=c7>>5
cf:if c3<ak{goto cg
}
ba=ak
ch:c8=ak-ba
if c4<c8{goto ci
}
c9=c8
cj:f3=Fn35775(m,c6+ba<<1,c9)
a=m.M
if f3!=1{d=e
goto b
}
da=0
f4= *_i32(a,uint32(F)+8)
bb=int32(*_i16(a,uint32(F)+4))
if bb<da{goto ck
}
bc=bb>>5
cl:if uint32(bc)<=uint32(da){W=65535
goto p
}
f5= *_i32(a,uint32(F)+16)
if bb&2!=0{goto cm
}
bd=f5
cn:u=int32(*_u16(a,uint32(bd+0)))
if u&63488!=55296{W=u
goto p
}
if u&1024==0{goto co
}
W=u
p:dc=W
cp:if dc!=f+8{d=e
goto b
}
G=l0+1668
dd=0
de=2147483647
f6= *_i32(a,uint32(G)+16)
df=int32(*_u16(a,uint32(G)+4))
if df&2!=0{goto cq
}
dg=f6
cr:f7= *_i32(a,uint32(G)+8)
dh=base.I32_extend16_s(df)
if dh<0{goto cs
}
al=dh>>5
ct:if dd<al{goto cu
}
be=al
cv:di=al-be
if de<di{goto cw
}
dj=di
cx:f8=Fn35775(m,dg+be<<1,dj)
a=m.M
if f8!=1{d=e
goto b
}
dk=0
f9= *_i32(a,uint32(G)+8)
bf=int32(*_i16(a,uint32(G)+4))
if bf<dk{goto cy
}
bg=bf>>5
cz:if uint32(bg)<=uint32(dk){X=65535
goto q
}
ga= *_i32(a,uint32(G)+16)
if bf&2!=0{goto cA
}
bh=ga
cB:v=int32(*_u16(a,uint32(bh+0)))
if v&63488!=55296{X=v
goto q
}
if v&1024==0{goto cC
}
X=v
q:dm=X
cD:if dm!=f+9{goto cE
}
dn=f
cF:d=dn
b: *_i32(a,uint32(l0)+1924)=d
*_i32(a,uint32(b)+92)=0
gb=2
*_u16(a,uint32(b)+24)=uint16(gb)
*_i32(a,uint32(b)+20)=26254004
gc=Fn35198(m,Z,b+84,4,b+92)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
ge= *_i32(a,uint32(b)+92)
if 0<ge{goto w
}
if gc!=3{goto w
}
Fn31888(m,l0,b+84,l2)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
w:bi=Fn35658(m,8636814,Z,l2)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
gh=0
*_u16(a,uint32(b)+16)=uint16(gh)
*_i32(a,uint32(b)+12)=l0
*_i32(a,uint32(b)+8)=25838348
Fn35664(m,bi,25838064,b+8,l2)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
gj=int32(*_u8(a,uint32(b)+16))
if gj!=0{goto cG
}
cH:gl= *_i32(a,uint32(b)+12)
do=Fn35512(m,b+160,9162031,-1)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
gn=Fn35527(m,gl+2232,do)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq=Fn35521(m,do)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
gs= *_i32(a,uint32(b)+12)
dp=Fn35512(m,gq,9162021,-1)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
gu=Fn35527(m,gs+2296,dp)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
gw=Fn35521(m,dp)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
gy= *_i32(a,uint32(b)+12)
dq=Fn35512(m,gw,9718121,-1)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
gA=Fn35527(m,gy+2360,dq)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
gC=Fn35521(m,dq)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
gE= *_i32(a,uint32(b)+12)
dr=Fn35512(m,b+160,9162031,-1)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
gG=Fn35527(m,gE+2040,dr)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
gI=Fn35521(m,dr)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
gK= *_i32(a,uint32(b)+12)
ds=Fn35512(m,gI,9162021,-1)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
gM=Fn35527(m,gK+2104,ds)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
gO=Fn35521(m,ds)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
gQ= *_i32(a,uint32(b)+12)
dt=Fn35512(m,gO,9718121,-1)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
gS=Fn35527(m,gQ+2168,dt)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
gU=Fn35521(m,dt)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
cI:if bi!=0{goto cJ
}
cK:gX=Fn35521(m,b+20)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
d:if i!=0{goto cL
}
cM:if J!=0{goto cN
}
x:if Y==0{goto r
}
g4= *_i32(a,uint32(Y))
g5= *_i32(a,uint32(g4)+4)
m.T0[g5].(func(*base.Module,int32))(m,Y)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
goto r
u:Z=bD
goto v
Y:bD=l1+19
goto u
Z:dW= *_i32(a,uint32(l1)+28)
bB= *_i32(a,uint32(dW)+4)
if bB!=0{goto cO
}
bC=9844351
cP:Z=bC
goto v
cO:bC=bB
goto cP
aa:if l3==0{goto d
}
*_i32(a,uint32(l2))= -127
Fn31887(m,l0)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
goto d
ab:K=0
goto f
ac:if i==0{goto cQ
}
switch bE{case 0:goto cR
case 1:goto cS
default:}
*_i32(a,uint32(l2))=1
goto ad
cQ: *_i32(a,uint32(l2))=1
K=0
goto f
cS:d4= *_i32(a,uint32(i)+12)
d5= *_i32(a,uint32(d4))
K=d5
goto f
cR:d2= *_i32(a,uint32(i)+4)
d3= *_i32(a,uint32(d2))
K=d3
goto f
ae:L=0
goto g
af:if i==0{goto cT
}
switch int32(1){case 0:goto cU
case 1:goto cV
default:}
*_i32(a,uint32(l2))=1
goto ag
cT: *_i32(a,uint32(l2))=1
L=0
goto g
cV:ee= *_i32(a,uint32(i)+12)
ef= *_i32(a,uint32(ee))
L=ef
goto g
cU:ec= *_i32(a,uint32(i)+4)
ed= *_i32(a,uint32(ec))
L=ed
goto g
cW:gZ=int32(*_u8(a,uint32(b)+168))
if gZ==0{goto d
}
g0= *_i32(a,uint32(b)+160)
Fn34280(m,g0)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
goto d
ah:bH=0
*_i32(a,uint32(b)+212)=bH
*_i32(a,uint32(b)+164)=40
*_u16(a,uint32(b)+168)=uint16(bH)
*_i32(a,uint32(b)+160)=b+169
aa=b+112
bI=25838001
*_i32(a,uint32(aa))=bI
em=Fn37997(m,bI)
a=m.M
*_i32(a,uint32(aa)+4)=em
en= *_i32(a,uint32(aa))
eo= *_i32(a,uint32(aa)+4)
ep=Fn34270(m,b+160,en,eo,l2)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
er=Fn34273(m,ep,47,l2)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
N=b+104
*_i32(a,uint32(N))=h
if h==0{goto cX
}
et=Fn37997(m,h)
a=m.M
*_i32(a,uint32(N)+4)=et
cY:eu= *_i32(a,uint32(N))
ev= *_i32(a,uint32(N)+4)
ew=Fn34270(m,er,eu,ev,l2)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
ey=Fn34273(m,ew,47,l2)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
ab=b+96
bJ=25838016
*_i32(a,uint32(ab))=bJ
eA=Fn37997(m,bJ)
a=m.M
*_i32(a,uint32(ab)+4)=eA
eB= *_i32(a,uint32(ab))
eC= *_i32(a,uint32(ab)+4)
eD=Fn34270(m,ey,eB,eC,l2)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
eF= *_i32(a,uint32(b)+160)
Fn35664(m,J,eF,b+120,l2)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
bK= *_i32(a,uint32(l2))
if bK==2{goto cZ
}
if 0<bK{goto cW
}
c0:eH=int32(*_u8(a,uint32(b)+168))
if eH!=0{goto c1
}
c2:eK=int32(*_u8(a,uint32(b)+153))
c=0
eL=int32(*_u8(a,uint32(b)+152))
eM=int32(*_u8(a,uint32(b)+151))
eN=int32(*_u8(a,uint32(b)+150))
eO=int32(*_u8(a,uint32(b)+149))
eP=int32(*_u8(a,uint32(b)+148))
eQ=int32(*_u8(a,uint32(b)+147))
eR=int32(*_u8(a,uint32(b)+146))
eS=int32(*_u8(a,uint32(b)+145))
eT=int32(*_u8(a,uint32(b)+144))
eU=int32(*_u8(a,uint32(b)+143))
eV=int32(*_u8(a,uint32(b)+142))
eW=int32(*_u8(a,uint32(b)+141))
eX=int32(*_u8(a,uint32(b)+140))
eY=int32(*_u8(a,uint32(b)+139))
eZ=int32(*_u8(a,uint32(b)+138))
e0=int32(*_u8(a,uint32(b)+137))
e1=int32(*_u8(a,uint32(b)+136))
e2=int32(*_u8(a,uint32(b)+135))
e3=int32(*_u8(a,uint32(b)+134))
e4=int32(*_u8(a,uint32(b)+133))
e5=int32(*_u8(a,uint32(b)+132))
e6=int32(*_u8(a,uint32(b)+131))
e7=int32(*_u8(a,uint32(b)+130))
e8=int32(*_u8(a,uint32(b)+128))
e9=int32(*_u8(a,uint32(b)+129))
bL=base.B2i32(eK==c)|(base.B2i32(eL==c)|(base.B2i32(eM==c)|(base.B2i32(eN==c)|(base.B2i32(eO==c)|(base.B2i32(eP==c)|(base.B2i32(eQ==c)|(base.B2i32(eR==c)|(base.B2i32(eS==c)|(base.B2i32(eT==c)|(base.B2i32(eU==c)|(base.B2i32(eV==c)|(base.B2i32(eW==c)|(base.B2i32(eX==c)|(base.B2i32(eY==c)|(base.B2i32(eZ==c)|(base.B2i32(e0==c)|(base.B2i32(e1==c)|(base.B2i32(e2==c)|(base.B2i32(e3==c)|(base.B2i32(e4==c)|(base.B2i32(e5==c)|(base.B2i32(e6==c)|(base.B2i32(e7==c)|(base.B2i32(e8==c)|base.B2i32(e9==c)))))))))))))))))))))))))
goto ai
cX: *_i32(a,uint32(N)+4)=0
goto cY
cZ: *_i32(a,uint32(l2))=0
goto c0
c1:eI= *_i32(a,uint32(b)+160)
Fn34280(m,eI)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
goto c2
ak:fg= *_i32(a,uint32(b)+124)
fh=Fn35527(m,fg+644,l0+4)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
goto al
am:fk= *_i32(a,uint32(b)+124)
fl=Fn35527(m,fk+1092,l0+68)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
goto an
ao:bP=l0+266
goto ap
aq:ac=fo
goto ar
as:aE=bM
goto at
au:bS=bN
goto av
aw:aG=fq
goto ax
ay:aH=l0+266
goto az
aA:if 1==aG{O=l
goto h
}
bU=int32(*_u16(a,uint32(aH+2)))
if bU&64512!=56320{O=l
goto h
}
f=l<<10+bU-56613888
goto aB
aC:bY=l0+1162
goto aD
aE:ad=ft
goto aF
aG:aI=bV
goto aH
aI:b1=bW
goto aJ
aK:aK=fv
goto aL
aM:aL=l0+1162
goto aN
aO:if 1==aK{P=n
goto i
}
b3=int32(*_u16(a,uint32(aL+2)))
if b3&64512!=56320{P=n
goto i
}
b4=n<<10+b3-56613888
goto aP
aQ:b8=l0+1226
goto aR
aS:ae=fy
goto aT
aU:aM=b5
goto aV
aW:cb=b6
goto aX
aY:aO=fA
goto aZ
a0:aP=l0+1226
goto a1
a2:if 1==aO{Q=o
goto j
}
cd=int32(*_u16(a,uint32(aP+2)))
if cd&64512!=56320{Q=o
goto j
}
ce=o<<10+cd-56613888
goto a3
a4:ci=l0+1290
goto a5
a6:af=fD
goto a7
a8:aQ=cf
goto a9
ba:cl=cg
goto bb
bc:aS=fF
goto bd
be:aT=l0+1290
goto bf
bg:if 1==aS{R=p
goto k
}
cn=int32(*_u16(a,uint32(aT+2)))
if cn&64512!=56320{R=p
goto k
}
co=p<<10+cn-56613888
goto bh
bi:cs=l0+1354
goto bj
bk:ag=fI
goto bl
bm:aU=cp
goto bn
bo:cv=cq
goto bp
bq:aW=fK
goto br
bs:aX=l0+1354
goto bt
bu:if 1==aW{S=q
goto l
}
cx=int32(*_u16(a,uint32(aX+2)))
if cx&64512!=56320{S=q
goto l
}
cy=q<<10+cx-56613888
goto bv
bw:cC=l0+1418
goto bx
by:ah=fN
goto bz
bA:aY=cz
goto bB
bC:cF=cA
goto bD
bE:a0=fP
goto bF
bG:a1=l0+1418
goto bH
bI:if 1==a0{T=r
goto m
}
cH=int32(*_u16(a,uint32(a1+2)))
if cH&64512!=56320{T=r
goto m
}
cI=r<<10+cH-56613888
goto bJ
bK:cM=l0+1482
goto bL
bM:ai=fS
goto bN
bO:a2=cJ
goto bP
bQ:cP=cK
goto bR
bS:a4=fU
goto bT
bU:a5=l0+1482
goto bV
bW:if 1==a4{U=s
goto n
}
cR=int32(*_u16(a,uint32(a5+2)))
if cR&64512!=56320{U=s
goto n
}
cS=s<<10+cR-56613888
goto bX
bY:cW=l0+1546
goto bZ
b0:aj=fX
goto b1
b2:a6=cT
goto b3
b4:cZ=cU
goto b5
b6:a8=fZ
goto b7
b8:a9=l0+1546
goto b9
ca:if 1==a8{V=t
goto o
}
c1=int32(*_u16(a,uint32(a9+2)))
if c1&64512!=56320{V=t
goto o
}
c2=t<<10+c1-56613888
goto cb
cc:c6=l0+1610
goto cd
ce:ak=f2
goto cf
cg:ba=c3
goto ch
ci:c9=c4
goto cj
ck:bc=f4
goto cl
cm:bd=l0+1610
goto cn
co:if 1==bc{W=u
goto p
}
db=int32(*_u16(a,uint32(bd+2)))
if db&64512!=56320{W=u
goto p
}
dc=u<<10+db-56613888
goto cp
cq:dg=l0+1674
goto cr
cs:al=f7
goto ct
cu:be=dd
goto cv
cw:dj=de
goto cx
cy:bg=f9
goto cz
cA:bh=l0+1674
goto cB
cC:if 1==bg{X=v
goto q
}
dl=int32(*_u16(a,uint32(bh+2)))
if dl&64512!=56320{X=v
goto q
}
dm=v<<10+dl-56613888
goto cD
cE:dn= -1
goto cF
cG:gk=int32(*_u8(a,uint32(b)+17))
if gk!=0{goto cI
}
goto cH
cJ:Fn35641(m,bi)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
goto cK
cL:Fn35641(m,i)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
goto cM
cN:Fn35641(m,J)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
goto x
goto x
}
func Fn33232(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var au,av,aw,b,ax,D,g,E,F,ay,az,G,q,aA,H,r int32
var k,I,J,e,K,L,aB,N,O,P,s,Q,R,aC,aD,aE int32
var aF,aG,S,aH,t,T,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,af,aI,ag,h,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT int32
var aU,ah,c,aV,aW,aX,aY,aZ,a0,ai,a1,l,aj,a2,i,u int32
var a3,a4,a5,v,j,a6,a7,a8,a9,w,ba,bb,bc,ak,al,bd int32
var be,am,an,x,bf,bg,y,bh,bi,bj,bk,ao,bl,ap,f,bm int32
var bn,bo,bp,bq,br,aq,n,o,ar,bs,z,bt,bu,bv,A,bw int32
var bx,by,bz,bA,as,bB,at,bC,bD,bE,bF,B,bG,bH,bI,C int32
var bJ,bK,bL,d int32
var p int64
_,_,_,_,_,_,_,_,_,_=aL,aO,aQ,aS,ba,bf,bn,bz,bC,bE
au=m.G0
av=m.G4
if au-av<65536{goto m
}
aw=m.G0
b=aw-272
m.G0=b
ax= *_i32(a,uint32(l4))
if 0<ax{d=0
goto b
}
D=192
if l2&D!=D{goto n
}
g= *_i32(a,uint32(l0)+8)
switch l2&15-1{case 0,1,3:d=l2
goto b
default:case 4:C=l2
goto c
case 5:B=l2
goto d
case 7:goto o
case 8:goto p
case 11:af=l2
goto e
case 13:S=l2
goto f
case 14:goto g
}
q:base.Wasm_trap_unreachable()
for{}
m:base.Wasm_trap_unreachable()
for{}
b:m.G0=b+272
return d
n:d=l2
goto b
c:bJ= *_i32(a,uint32(g)+4)
bK=Fn33236(m,l0,bJ+int32(uint32(C)>>11)&2097148,int32(uint32(C)>>8)&31,l4)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
d=bK
goto b
d:bG= *_i32(a,uint32(g)+8)
bH=Fn33235(m,l0,bG+int32(uint32(B)>>10)&4194296,int32(uint32(B)>>8)&31,l4)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
d=bH
goto b
r: *_i32(a,uint32(b)+264)= -1
*_i64(a,uint32(b)+256)= -4294967295
*_i64(a,uint32(b)+248)=4294967296
aU=2
*_u16(a,uint32(b)+188)=uint16(aU)
ah=26254004
*_i32(a,uint32(b)+184)=ah
c=b+116
aV=0
*_u16(a,uint32(c)+6)=uint16(aV)
aW=34
*_u16(a,uint32(c)+4)=uint16(aW)
*_i32(a,uint32(c))=ah
if H&207==201{goto s
}
aZ=Fn33232(m,l0,l1,r,1,l4)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
ai=Fn33230(m,l0,c,aZ,l4)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+264)=ai
l=ai
t:aj=0
a2= *_i32(a,uint32(l4))
if a2<=aj{goto u
}
at=aj
v:bC=Fn35521(m,c)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn35521(m,b+184)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
d=at
goto b
w: *_i32(a,uint32(b)+100)= -1
*_i64(a,uint32(b)+92)= -4294967295
*_i64(a,uint32(b)+84)=4294967296
aI=2
*_u16(a,uint32(b)+24)=uint16(aI)
ag=26254004
*_i32(a,uint32(b)+20)=ag
h=b+180
aJ=0
*_u16(a,uint32(h)+6)=uint16(aJ)
aK=34
*_u16(a,uint32(h)+4)=uint16(aK)
*_i32(a,uint32(h))=ag
aL=Fn33234(m,l0,h,l1,l2,b+16,l4)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(b)+100)
aO=Fn35407(m,l0+84,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn35521(m,h)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn35521(m,b+20)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
d=aN<<13|199
goto b
e: *_i32(a,uint32(l4))=16
d=af
goto b
f:aH= *_i32(a,uint32(g)+8)
p= *_i64(a,uint32(aH+int32(uint32(S)>>10)&4194296))
t=base.I32_wrap_i64(p)
T=255
U=(l1-t>>8)*(t&127)+base.I32_wrap_i64(int64(uint64(p)>>40))&T-2
V=base.I32_div_s(U,int32(254))
W=V+base.I32_wrap_i64(int64(uint64(p)>>48))&T
if t&128!=0{goto x
}
aa=W-2
ab=254
ac=base.I32_div_s(aa,ab)
ad=ac
ae=(aa-ac*ab)<<16+131072
y:d=base.I32_wrap_i64(int64(uint64(p)>>32))&-16777216+ad<<24|(ae|((U-V*254)<<8+512))|193
goto b
g:s=l1+1
Q=18
R=base.I32_div_s(s,Q)
aC=base.I32_rem_s(R,int32(254))
aD=base.I32_div_s(s,int32(4572))
aE=base.I32_rem_s(aD,int32(251))
aF=Fn33233(m,l0,base.I64_extend_i32_u((s-R*Q)*14+2|(aC<<8+512)|(aE<<16+262144)|-33554432)<<32|83887360,l4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
d=aF
goto b
h:J=192
if k&J!=J{d=k
goto b
}
e=k
z:K=e&15
if 2<=uint32(K-8){goto A
}
L=I+int32(uint32(e)>>12)&1048574
aB=int32(*_u16(a,uint32(L)))
N=int32(*_u16(a,uint32(L)+2))
O=aB<<16|N
P=192
if N&P==P{e=O
goto z
}
d=O
goto b
o:G= *_i32(a,uint32(g)+12)
q=G+int32(uint32(l2)>>12)&1048574
aA=int32(*_u16(a,uint32(q)))
H=int32(*_u16(a,uint32(q)+2))
r=aA<<16|H
if l3!=0{goto r
}
k=r
I=G
goto h
p:if l3!=0{goto w
}
E= *_i32(a,uint32(g)+12)
F=E+int32(uint32(l2)>>12)&1048574
ay=int32(*_u16(a,uint32(F)))
az=int32(*_u16(a,uint32(F)+2))
k=ay<<16|az
I=E
goto h
A:switch K-1{case 0,1,3:d=e
goto b
default:goto q
case 4:goto B
case 5:goto C
case 11:goto D
case 13:case 14:goto g
}
S=e
goto f
D:af=e
goto e
C:B=e
goto d
B:C=e
goto c
a:return 0
x:X=W-4
Y=251
Z=base.I32_div_s(X,Y)
ad=Z
ae=(X-Z*Y)<<16+262144
goto y
s:aX=Fn33234(m,l0,c,l1,r,b+180,l4)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
l=aX
goto t
u:i=l0+60
u=0
if l<u{v=u
goto i
}
a3= *_i32(a,uint32(i)+4)
if a3<=l{v=u
goto i
}
a4= *_i32(a,uint32(i)+12)
a5= *_i32(a,uint32(a4+l<<2))
v=a5
i: *_i32(a,uint32(b)+12)=q+4
j=Fn34966(m,b+16,b+12,l4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=a7
a8=Fn34968(m,j,l4)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto E
}
F:by= *_i32(a,uint32(b)+264)
bz=Fn35407(m,l0+84,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
as=by<<13|199
G:Fn34967(m,j)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
at=as
goto v
E:w=v
H:ba=Fn35527(m,c,j+24)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(c)+8)
ak=int32(*_i16(a,uint32(c)+4))
if ak<0{goto I
}
al=ak>>5
J:Fn35564(m,c,al)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=int32(*_u16(a,uint32(c)+8))
am=int32(*_i16(a,uint32(c)+4))
if am<0{goto K
}
an=int32(uint32(am)>>5)
L: *_u16(a,uint32(b)+270)=uint16(an)
x=0
bf=Fn35518(m,c,x,x,b+270,x,1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
y= *_i32(a,uint32(j)+92)
if y&207==201{goto M
}
bj=Fn33232(m,l0,l1,y,1,l4)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
ao= -1
bl= *_i32(a,uint32(l4))
if 0<bl{n=ao
goto j
}
ap= *_i32(a,uint32(l0)+64)
if 524288<=ap{goto N
}
f=Fn34278(m,88)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if f!=0{goto O
}
bp= *_i32(a,uint32(l4))
if 0<bp{goto k
}
*_i32(a,uint32(l4))=7
k:Fn35879(m,i,f,l4)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(l4))
if 0<br{goto P
}
aq=ap
Q:n=aq
j: *_i32(a,uint32(w)+84)=n
o=n
R:ar=0
bs= *_i32(a,uint32(l4))
if ar<bs{as=ar
goto G
}
z=0
if o<z{A=z
goto l
}
bt= *_i32(a,uint32(i)+4)
if bt<=o{A=z
goto l
}
bu= *_i32(a,uint32(i)+12)
bv= *_i32(a,uint32(bu+o<<2))
A=bv
l:bw=Fn34968(m,j,l4)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw!=0{w=A
goto H
}
goto F
I:al=bc
goto J
K:an=be
goto L
M:bh=Fn33234(m,l0,c,l1,y,w,l4)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
o=bh
goto R
N: *_i32(a,uint32(l4))=15
n=ao
goto j
O:bn=Fn35514(m,f+4,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i64(a,uint32(f)+80)= -1
*_i64(a,uint32(f)+72)=4294967297
*_i32(a,uint32(f)+68)=bj
goto k
P:aq= -1
goto Q
}
func Fn33234(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,J,b,K,L,N,l,O,P,Q,R,w,S,g,d,T int32
var U,V,W,X,x,n,y,z,o,Y,Z,aa,p,A,B,ab int32
var C,c,ac,ad,ae,af,e,q,r,D,ag,E,F,ah,ai,aj int32
var ak,al,am,h,f,an,ao,ap,aq,ar,G,s,H,t,as,at int32
var au,u,i,av,aw,ax,I,ay,az,aA,aB,j,aC,k int32
_,_,_=U,ah,ao
v=0
J=m.G0
b=J-112
m.G0=b
K= *_i32(a,uint32(l5))
if v<K{k=v
goto c
}
L= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(L)+12)
l=N+int32(uint32(l3)>>12)&1048574
if l3&256==0{goto j
}
A=l4
B= -1
k: *_i32(a,uint32(b)+8)=l+4
ab= *_i32(a,uint32(l1)+8)
C=int32(*_i16(a,uint32(l1)+4))
c=Fn34966(m,b+12,b+8,l5)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=ad
ae=Fn34968(m,c,l5)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{j=B
goto d
}
if C<0{goto l
}
e=C>>5
m:q=l0+60
r=A
n:D=0
ag= *_i32(a,uint32(c)+32)
E=int32(*_i16(a,uint32(c)+28))
if E<D{goto o
}
F=E>>5
p:ah=Fn35560(m,l1,c+24,D,F)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(c)+92)
ak=Fn33232(m,l0,l2,aj,1,l5)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l5))
if am<=0{goto q
}
r: *_i32(a,uint32(r)+84)= -1
j=0
d:Fn34967(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
k=j
c:m.G0=b+112
return k
j:O=int32(*_u16(a,uint32(l)+2))
P=int32(*_u16(a,uint32(l)))
Q=Fn33232(m,l0,l2,O|P<<16,1,l5)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
w=0
S= *_i32(a,uint32(l5))
if S<=w{goto s
}
t: *_i32(a,uint32(l4)+84)= -1
k=w
goto c
a:return 0
u:d=Fn34278(m,88)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if d!=0{goto v
}
W= *_i32(a,uint32(l5))
if 0<W{goto e
}
*_i32(a,uint32(l5))=7
e:Fn35879(m,l0+60,d,l5)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
x= *_i32(a,uint32(l5))
if 0<x{goto w
}
n=g
x: *_i32(a,uint32(l4)+84)=n
y=0
if y<x{k=y
goto c
}
z=l0+60
o=0
if g<o{p=o
goto f
}
Y= *_i32(a,uint32(z)+4)
if Y<=g{p=o
goto f
}
Z= *_i32(a,uint32(z)+12)
aa= *_i32(a,uint32(Z+g<<2))
p=aa
f:A=p
B=n
goto k
s:g= *_i32(a,uint32(l0)+64)
if g<524288{goto u
}
*_i32(a,uint32(l5))=15
goto t
v:U=Fn35514(m,d+4,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i64(a,uint32(d)+80)= -1
*_i64(a,uint32(d)+72)=4294967297
*_i32(a,uint32(d)+68)=Q
goto e
w:n= -1
goto x
l:e=ab
goto m
y:j=s
goto d
o:F=ag
goto p
z:f=Fn34278(m,88)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if f!=0{goto A
}
aq= *_i32(a,uint32(l5))
if 0<aq{goto g
}
*_i32(a,uint32(l5))=7
g:Fn35879(m,q,f,l5)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
G= *_i32(a,uint32(l5))
if 0<G{goto B
}
s=h
C: *_i32(a,uint32(r)+84)=s
H=0
if H<G{j=H
goto d
}
t=0
if h<t{u=t
goto h
}
as= *_i32(a,uint32(q)+4)
if as<=h{u=t
goto h
}
at= *_i32(a,uint32(q)+12)
au= *_i32(a,uint32(at+h<<2))
u=au
h:i=int32(*_i16(a,uint32(l1)+4))
if e!=0{goto i
}
if i&1==0{goto i
}
av=int32(*_u8(a,uint32(l1)+4))
if av&1!=0{goto D
}
b:aA=Fn34968(m,c,l5)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{r=u
goto n
}
goto y
q:h= *_i32(a,uint32(l0)+64)
if h<524288{goto z
}
*_i32(a,uint32(l5))=15
goto r
A:ao=Fn35514(m,f+4,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i64(a,uint32(f)+80)= -1
*_i64(a,uint32(f)+72)=4294967297
*_i32(a,uint32(f)+68)=ak
goto g
B:s= -1
goto C
i:ax= *_i32(a,uint32(l1)+8)
if i<0{goto E
}
I=i>>5
F:if uint32(I)<=uint32(e){goto b
}
if base.B2i32(1023<e)==0{goto G
}
*_i32(a,uint32(l1)+8)=e
az=i|65504
*_u16(a,uint32(l1)+4)=uint16(az)
goto b
D:aw=2
*_u16(a,uint32(l1)+4)=uint16(aw)
goto b
E:I=ax
goto F
G:ay=i&31|e<<5
*_u16(a,uint32(l1)+4)=uint16(ay)
goto b
}
func Fn34679(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ab,c,bo,ac,n,p,b,bp,bq,y,br,bs,bt,bu,bv,z int32
var ad,bw,bx,by,A,bz,ae,af,bA,ag,bB,d,ah,bC,h,bD int32
var bE,bF,bG,bH,q,bI,ai,bJ,aj,ak,B,al,am,bK,C,an int32
var ao,bL,ap,bM,aq,bN,r,bO,ar,bP,D,bQ,as,bR,bS,E int32
var at,bT,bU,bV,bW,bX,F,bY,bZ,b0,b1,b2,G,au,b3,b4 int32
var b5,H,b6,av,aw,b7,ax,b8,e,ay,b9,i,ca,cb,cc,cd int32
var ce,s,cf,az,cg,aA,aB,I,aC,aD,ch,J,aE,aF,ci,aG int32
var cj,aH,ck,t,cl,aI,cm,K,cn,aJ,co,cp,L,aK,cq,cr int32
var cs,ct,cu,N,cv,cw,cx,cy,cz,O,aL,cA,cB,cC,P,cD int32
var aM,aN,cE,aO,cF,f,aP,cG,j,cH,cI,cJ,cK,cL,u,cM int32
var aQ,cN,aR,aS,Q,aT,aU,cO,R,aV,aW,cP,aX,cQ,aY,cR int32
var v,cS,aZ,cT,S,cU,a0,cV,cW,T,a1,cX,cY,cZ,c0,c1 int32
var U,c2,c3,c4,c5,c6,V,a2,c7,c8,c9,W,da,a3,a4,db int32
var a5,dc,g,a6,dd,k,de,df,dg,dh,di,w,dj,a7,dk,a8 int32
var a9,X,ba,bb,dl,Y,bc,bd,dm,be,dn,bf,do,x,bg,dp int32
var bh,dq,Z,dr,bi,ds,dt,aa,bj,du,dv,dw,dx int32
var o,dy,l,dz,dA,bk,dB,dC,dD,dE,bl,dF,dG,dH,dI,bm int64
var dJ,dK,dL,dM,bn,dN,dO int64
ab= *_i32(a,uint32(l0)+224)
c= *_i32(a,uint32(ab)+8)
bo= *_i32(a,uint32(ab)+24)
ac=int32(*_i8(a,uint32(bo)+23))
o=base.I64_extend_i32_s(l1)
dy= *_i64(a,uint32(l0)+144)
l=o-dy
n= *_i32(a,uint32(l0)+140)
p=base.B2i32(0<=l)&base.B2i32(l<base.I64_extend_i32_s(n))
b=l0+112
bp=int32(*_u8(a,uint32(c)+16))
if bp&4!=0{goto v
}
if ac==2{goto w
}
if p==0{goto f
}
c1= *_i32(a,uint32(l0)+160)
U=base.I32_wrap_i64(l)
c2=int32(*_u16(a,uint32(c1+U<<1)))
if 56319<uint32(c2){goto f
}
*_i32(a,uint32(l0)+152)=U
V=U
a2=n
x:if V<=a2{goto y
}
c7= *_i32(a,uint32(l0)+164)
c8= *_i32(a,uint32(c7)+40)
dM=m.T0[c8].(func(*base.Module,int32)int64)(m,b)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
bn=dM
z:if bn==0{goto A
}
W= *_i32(a,uint32(l0)+152)
if W<=0{goto g
}
da= *_i32(a,uint32(l0)+160)
a3=int32(*_u16(a,uint32(da+W<<1-2)))
if 55295<uint32(a3){goto g
}
*_i32(a,uint32(l0)+152)=W-1
a5=a3
B:dc= *_i32(a,uint32(c)+4)
g=a5
a6=dc
C:dd= *_i32(a,uint32(l0)+224)
k= *_i32(a,uint32(dd)+24)
de= *_i32(a,uint32(k)+4)
if uint32(g)<=65535{goto D
}
if uint32(g)<=1114111{goto E
}
do= *_i32(a,uint32(k)+12)
x=do-1
b:bg=1
dp=int32(*_u16(a,uint32(de+x<<(uint(bg)%32))))
bh=int32(*_u16(a,uint32(c+a6+dp<<(uint(bg)%32))+26))
if bh==0{goto h
}
dq= *_i32(a,uint32(c)+4)
Z= *_i32(a,uint32(l0)+152)
if Z<=0{goto i
}
dr= *_i32(a,uint32(l0)+160)
bi=int32(*_u16(a,uint32(dr+Z<<1-2)))
if 55295<uint32(bi){goto i
}
*_i32(a,uint32(l0)+152)=Z-1
aa=bi
F:if aa!= -1{g=aa
a6=bh*dq
goto C
}
h:bj= *_i32(a,uint32(l0)+152)
du= *_i32(a,uint32(l0)+140)
if bj<=du{goto G
}
dv= *_i32(a,uint32(l0)+164)
dw= *_i32(a,uint32(dv)+40)
dO=m.T0[dw].(func(*base.Module,int32)int64)(m,b)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
return base.I32_wrap_i64(dO)
v:if ac==2{goto H
}
if p==0{goto j
}
bX= *_i32(a,uint32(l0)+160)
F=base.I32_wrap_i64(l)
bY=int32(*_u16(a,uint32(bX+F<<1)))
if 56319<uint32(bY){goto j
}
*_i32(a,uint32(l0)+152)=F
G=F
au=n
I:if G<=au{goto J
}
b3= *_i32(a,uint32(l0)+164)
b4= *_i32(a,uint32(b3)+40)
dE=m.T0[b4].(func(*base.Module,int32)int64)(m,b)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
bl=dE
K:if bl==0{goto L
}
H= *_i32(a,uint32(l0)+152)
if H<=0{goto k
}
b6= *_i32(a,uint32(l0)+160)
av=int32(*_u16(a,uint32(b6+H<<1-2)))
if 55295<uint32(av){goto k
}
*_i32(a,uint32(l0)+152)=H-1
ax=av
M:b8= *_i32(a,uint32(c)+4)
e=ax
ay=b8
N:b9= *_i32(a,uint32(l0)+224)
i= *_i32(a,uint32(b9)+24)
ca= *_i32(a,uint32(i)+4)
if uint32(e)<=65535{goto O
}
if uint32(e)<=1114111{goto P
}
ck= *_i32(a,uint32(i)+12)
t=ck-1
c:cl=int32(*_u16(a,uint32(ca+t<<1)))
aI=int32(*_u8(a,uint32(cl+(c+ay))+23))
if aI==0{goto l
}
cm= *_i32(a,uint32(c)+4)
K= *_i32(a,uint32(l0)+152)
if K<=0{goto m
}
cn= *_i32(a,uint32(l0)+160)
aJ=int32(*_u16(a,uint32(cn+K<<1-2)))
if 55295<uint32(aJ){goto m
}
*_i32(a,uint32(l0)+152)=K-1
L=aJ
Q:if L!= -1{e=L
ay=aI*cm
goto N
}
l:aK= *_i32(a,uint32(l0)+152)
cq= *_i32(a,uint32(l0)+140)
if aK<=cq{goto R
}
cr= *_i32(a,uint32(l0)+164)
cs= *_i32(a,uint32(cr)+40)
dG=m.T0[cs].(func(*base.Module,int32)int64)(m,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
return base.I32_wrap_i64(dG)
H:if p==0{goto n
}
bq= *_i32(a,uint32(l0)+160)
y=base.I32_wrap_i64(l)
br=int32(*_u16(a,uint32(bq+y<<1)))
if 56319<uint32(br){goto n
}
*_i32(a,uint32(l0)+152)=y
z=y
ad=n
S:if z<=ad{goto T
}
bw= *_i32(a,uint32(l0)+164)
bx= *_i32(a,uint32(bw)+40)
dA=m.T0[bx].(func(*base.Module,int32)int64)(m,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bk=dA
U:if bk==0{goto V
}
A= *_i32(a,uint32(l0)+152)
if A<=0{goto o
}
bz= *_i32(a,uint32(l0)+160)
ae=int32(*_u16(a,uint32(bz+A<<1-2)))
if 55295<uint32(ae){goto o
}
*_i32(a,uint32(l0)+152)=A-1
ag=ae
W:bB= *_i32(a,uint32(c)+4)
d=ag
ah=bB
X:bC= *_i32(a,uint32(l0)+224)
h= *_i32(a,uint32(bC)+24)
bD= *_i32(a,uint32(h)+4)
if uint32(d)<=65535{goto Y
}
if uint32(d)<=1114111{goto Z
}
bN= *_i32(a,uint32(h)+12)
r=bN-1
d:bO=int32(*_u8(a,uint32(r+bD)))
ar=int32(*_u8(a,uint32(bO+(c+ah))+23))
if ar==0{goto p
}
bP= *_i32(a,uint32(c)+4)
D= *_i32(a,uint32(l0)+152)
if D<=0{goto q
}
bQ= *_i32(a,uint32(l0)+160)
as=int32(*_u16(a,uint32(bQ+D<<1-2)))
if 55295<uint32(as){goto q
}
*_i32(a,uint32(l0)+152)=D-1
E=as
aa:if E!= -1{d=E
ah=ar*bP
goto X
}
p:at= *_i32(a,uint32(l0)+152)
bT= *_i32(a,uint32(l0)+140)
if at<=bT{goto ab
}
bU= *_i32(a,uint32(l0)+164)
bV= *_i32(a,uint32(bU)+40)
dC=m.T0[bV].(func(*base.Module,int32)int64)(m,b)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
return base.I32_wrap_i64(dC)
n:Fn35793(m,b,o)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(l0)+224)
if bt==0{goto ac
}
bu= *_i32(a,uint32(l0)+140)
bv= *_i32(a,uint32(l0)+152)
z=bv
ad=bu
goto S
a:return 0
ac:return-1
T:dz= *_i64(a,uint32(l0)+144)
bk=dz+base.I64_extend_i32_s(z)
goto U
V:return-1
o:af=Fn35790(m,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if af== -1{goto p
}
ag=af
goto W
Y:bE= *_i32(a,uint32(h))
bF=int32(*_u16(a,uint32(bE+int32(uint32(d)>>5)&134217726)))
r=bF+d&63
goto d
Z:bG= *_i32(a,uint32(h)+16)
if bG<=d{goto ad
}
q= *_i32(a,uint32(h))
bI=int32(*_u8(a,uint32(h)+22))
if bI!=0{goto ae
}
ai=2040
af:bJ=int32(*_u16(a,uint32(q+d>>14<<1+ai)))
aj=int32(*_i16(a,uint32(q+int32(uint32(d)>>8)&62+bJ<<1)))
ak=aj&65535
B=int32(uint32(d)>>4)
al=B&31
if 0<=aj{goto ag
}
C=1
an=2
ao=q+ak&32767<<(uint(C)%32)+B&24<<(uint(C)%32)+int32(uint32(al)>>(uint(an)%32))&6
bL=int32(*_u16(a,uint32(ao)))
ap=B&7<<(uint(C)%32)
bM=int32(*_u16(a,uint32(ao+ap)+2))
aq=bL<<(uint(ap+an)%32)&196608|bM
ah:r=aq+d&15
goto d
ad:bH= *_i32(a,uint32(h)+12)
r=bH-2
goto d
ae:ai=128
goto af
ag:am=1
bK=int32(*_u16(a,uint32(q+al<<(uint(am)%32)+ak<<(uint(am)%32))))
aq=bK
goto ah
q:bR=Fn35790(m,b)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
E=bR
goto aa
ab:dB= *_i64(a,uint32(l0)+144)
return base.I32_wrap_i64(dB+base.I64_extend_i32_u(at))
j:Fn35793(m,b,o)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(l0)+224)
if b0!=0{b1= *_i32(a,uint32(l0)+140)
b2= *_i32(a,uint32(l0)+152)
G=b2
au=b1
goto I
}
return-1
J:dD= *_i64(a,uint32(l0)+144)
bl=dD+base.I64_extend_i32_s(G)
goto K
L:return-1
k:aw=Fn35790(m,b)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if aw== -1{goto l
}
ax=aw
goto M
O:cb= *_i32(a,uint32(i))
cc=int32(*_u16(a,uint32(cb+int32(uint32(e)>>5)&134217726)))
t=cc+e&63
goto c
P:cd= *_i32(a,uint32(i)+16)
if cd<=e{goto ai
}
s= *_i32(a,uint32(i))
cf=int32(*_u8(a,uint32(i)+22))
if cf!=0{goto aj
}
az=2040
ak:cg=int32(*_u16(a,uint32(s+e>>14<<1+az)))
aA=int32(*_i16(a,uint32(s+int32(uint32(e)>>8)&62+cg<<1)))
aB=aA&65535
I=int32(uint32(e)>>4)
aC=I&31
if 0<=aA{goto al
}
J=1
aE=2
aF=s+aB&32767<<(uint(J)%32)+I&24<<(uint(J)%32)+int32(uint32(aC)>>(uint(aE)%32))&6
ci=int32(*_u16(a,uint32(aF)))
aG=I&7<<(uint(J)%32)
cj=int32(*_u16(a,uint32(aF+aG)+2))
aH=ci<<(uint(aG+aE)%32)&196608|cj
am:t=aH+e&15
goto c
ai:ce= *_i32(a,uint32(i)+12)
t=ce-2
goto c
aj:az=128
goto ak
al:aD=1
ch=int32(*_u16(a,uint32(s+aC<<(uint(aD)%32)+aB<<(uint(aD)%32))))
aH=ch
goto am
m:co=Fn35790(m,b)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
L=co
goto Q
R:dF= *_i64(a,uint32(l0)+144)
return base.I32_wrap_i64(dF+base.I64_extend_i32_u(aK))
w:if p==0{goto r
}
cu= *_i32(a,uint32(l0)+160)
N=base.I32_wrap_i64(l)
cv=int32(*_u16(a,uint32(cu+N<<1)))
if 56319<uint32(cv){goto r
}
*_i32(a,uint32(l0)+152)=N
O=N
aL=n
an:if O<=aL{goto ao
}
cA= *_i32(a,uint32(l0)+164)
cB= *_i32(a,uint32(cA)+40)
dI=m.T0[cB].(func(*base.Module,int32)int64)(m,b)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
bm=dI
ap:if bm==0{goto aq
}
P= *_i32(a,uint32(l0)+152)
if P<=0{goto s
}
cD= *_i32(a,uint32(l0)+160)
aM=int32(*_u16(a,uint32(cD+P<<1-2)))
if 55295<uint32(aM){goto s
}
*_i32(a,uint32(l0)+152)=P-1
aO=aM
ar:cF= *_i32(a,uint32(c)+4)
f=aO
aP=cF
as:cG= *_i32(a,uint32(l0)+224)
j= *_i32(a,uint32(cG)+24)
cH= *_i32(a,uint32(j)+4)
if uint32(f)<=65535{goto at
}
if uint32(f)<=1114111{goto au
}
cR= *_i32(a,uint32(j)+12)
v=cR-1
e:cS=int32(*_u8(a,uint32(v+cH)))
aZ=int32(*_u16(a,uint32(c+aP+cS<<1)+26))
if aZ==0{goto t
}
cT= *_i32(a,uint32(c)+4)
S= *_i32(a,uint32(l0)+152)
if S<=0{goto u
}
cU= *_i32(a,uint32(l0)+160)
a0=int32(*_u16(a,uint32(cU+S<<1-2)))
if 55295<uint32(a0){goto u
}
*_i32(a,uint32(l0)+152)=S-1
T=a0
av:if T!= -1{f=T
aP=aZ*cT
goto as
}
t:a1= *_i32(a,uint32(l0)+152)
cX= *_i32(a,uint32(l0)+140)
if a1<=cX{goto aw
}
cY= *_i32(a,uint32(l0)+164)
cZ= *_i32(a,uint32(cY)+40)
dK=m.T0[cZ].(func(*base.Module,int32)int64)(m,b)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
return base.I32_wrap_i64(dK)
r:Fn35793(m,b,o)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx= *_i32(a,uint32(l0)+224)
if cx!=0{cy= *_i32(a,uint32(l0)+140)
cz= *_i32(a,uint32(l0)+152)
O=cz
aL=cy
goto an
}
return-1
ao:dH= *_i64(a,uint32(l0)+144)
bm=dH+base.I64_extend_i32_s(O)
goto ap
aq:return-1
s:aN=Fn35790(m,b)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if aN== -1{goto t
}
aO=aN
goto ar
at:cI= *_i32(a,uint32(j))
cJ=int32(*_u16(a,uint32(cI+int32(uint32(f)>>5)&134217726)))
v=cJ+f&63
goto e
au:cK= *_i32(a,uint32(j)+16)
if cK<=f{goto ax
}
u= *_i32(a,uint32(j))
cM=int32(*_u8(a,uint32(j)+22))
if cM!=0{goto ay
}
aQ=2040
az:cN=int32(*_u16(a,uint32(u+f>>14<<1+aQ)))
aR=int32(*_i16(a,uint32(u+int32(uint32(f)>>8)&62+cN<<1)))
aS=aR&65535
Q=int32(uint32(f)>>4)
aT=Q&31
if 0<=aR{goto aA
}
R=1
aV=2
aW=u+aS&32767<<(uint(R)%32)+Q&24<<(uint(R)%32)+int32(uint32(aT)>>(uint(aV)%32))&6
cP=int32(*_u16(a,uint32(aW)))
aX=Q&7<<(uint(R)%32)
cQ=int32(*_u16(a,uint32(aW+aX)+2))
aY=cP<<(uint(aX+aV)%32)&196608|cQ
aB:v=aY+f&15
goto e
ax:cL= *_i32(a,uint32(j)+12)
v=cL-2
goto e
ay:aQ=128
goto az
aA:aU=1
cO=int32(*_u16(a,uint32(u+aT<<(uint(aU)%32)+aS<<(uint(aU)%32))))
aY=cO
goto aB
u:cV=Fn35790(m,b)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
T=cV
goto av
aw:dJ= *_i64(a,uint32(l0)+144)
return base.I32_wrap_i64(dJ+base.I64_extend_i32_u(a1))
f:Fn35793(m,b,o)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(l0)+224)
if c4!=0{c5= *_i32(a,uint32(l0)+140)
c6= *_i32(a,uint32(l0)+152)
V=c6
a2=c5
goto x
}
return-1
y:dL= *_i64(a,uint32(l0)+144)
bn=dL+base.I64_extend_i32_s(V)
goto z
A:return-1
g:a4=Fn35790(m,b)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if a4== -1{goto h
}
a5=a4
goto B
D:df= *_i32(a,uint32(k))
dg=int32(*_u16(a,uint32(df+int32(uint32(g)>>5)&134217726)))
x=dg+g&63
goto b
E:dh= *_i32(a,uint32(k)+16)
if dh<=g{goto aC
}
w= *_i32(a,uint32(k))
dj=int32(*_u8(a,uint32(k)+22))
if dj!=0{goto aD
}
a7=2040
aE:dk=int32(*_u16(a,uint32(w+g>>14<<1+a7)))
a8=int32(*_i16(a,uint32(w+int32(uint32(g)>>8)&62+dk<<1)))
a9=a8&65535
X=int32(uint32(g)>>4)
ba=X&31
if 0<=a8{goto aF
}
Y=1
bc=2
bd=w+a9&32767<<(uint(Y)%32)+X&24<<(uint(Y)%32)+int32(uint32(ba)>>(uint(bc)%32))&6
dm=int32(*_u16(a,uint32(bd)))
be=X&7<<(uint(Y)%32)
dn=int32(*_u16(a,uint32(bd+be)+2))
bf=dm<<(uint(be+bc)%32)&196608|dn
aG:x=bf+g&15
goto b
aC:di= *_i32(a,uint32(k)+12)
x=di-2
goto b
aD:a7=128
goto aE
aF:bb=1
dl=int32(*_u16(a,uint32(w+ba<<(uint(bb)%32)+a9<<(uint(bb)%32))))
bf=dl
goto aG
i:ds=Fn35790(m,b)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
aa=ds
goto F
G:dN= *_i64(a,uint32(l0)+144)
return base.I32_wrap_i64(dN+base.I64_extend_i32_u(bj))
}
func Fn36212(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bg,bh,bi,c,d,ae,bj,bk,s,bl,bm,af,t,bn,u,bo int32
var g,v,w,ag,ah,ai,h,x,y,aj,ak,al,bp,bq,am,an int32
var br,ao,bs,ap,bt,bu,z,aq,bv,ar,bw,e,i,j,bx,by int32
var as,A,at,au,av,B,aw,C,ax,ay,az,bz,bA,bB,D,bC int32
var aA,E,aB,F,bD,bE,bF,bG,aC,bH,G,aD,bI,bJ,H,bK int32
var k,aE,aF,aG,aH,aI,aJ,aK,aL,aM,bL,I,bM,l,J,aN int32
var aO,bN,aP,aQ,aR,aS,bO,aT,aU,bP,aV,bQ,bR,bS,bT,K int32
var bU,n,bV,bW,L,bX,o,bY,bZ,b0,b1,N,b2,aW,O,b3 int32
var p,P,Q,R,aX,aY,aZ,q,S,T,a0,a1,a2,b4,b5,a3 int32
var a4,U,b6,b7,V,r,a5,b8,b9,a6,a7,ca,W,X,a8,Y int32
var a9,Z,cb,cc,aa,cd,ba,ce,cf,ab,bb,cg,ch,ac,ci,f int32
var ad,bc,cj,ck,bd,cl,be,cm,bf,b int32
var cn,co,cp int64
bg=m.G0
bh=m.G4
if bg-bh<65536{goto j
}
bi=m.G0
c=bi-32
m.G0=c
d=l4+1
ae= -11
bj= *_i32(a,uint32(l0))
switch bj{case 0:goto k
case 1,2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto e
case 7:goto p
case 8:goto q
case 9:goto r
case 10:goto s
default:b=ae
}
a:m.G0=c+32
return b
j:base.Wasm_trap_unreachable()
for{}
e:bf=0
*_i32(a,uint32(l2)+8)=bf
*_i64(a,uint32(l2))=0
b=bf
goto a
m:W= *_i32(a,uint32(l0)+4)
if W&131072!=0{goto e
}
if W&64!=0{goto t
}
a8= *_i32(a,uint32(l3)+128)
if a8!=0{goto u
}
Y=l3- -64
v:a9= *_i32(a,uint32(l0)+40)
if a9!=0{goto w
}
Z=l0+16
x:cb= *_i32(a,uint32(Z))
cc= *_i32(a,uint32(Y+cb<<3))
aa=Fn36212(m,cc,l1,l2,l3,d)
a=m.M
cd=m.ExcPending
if cd!=0{goto b
}
if aa<0{b=aa
goto a
}
ba= *_i32(a,uint32(l2))
if ba!= -1{goto y
}
z: *_i32(a,uint32(l2)+8)=0
A:cf= *_i32(a,uint32(l0)+12)
if cf<2{b=aa
goto a
}
ab=Z+4
bb=1
B:cg= *_i32(a,uint32(ab))
ch= *_i32(a,uint32(Y+cg<<3))
ac=Fn36212(m,ch,l1,c+20,l3,d)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
if ac<0{b=ac
goto a
}
f= *_i32(a,uint32(c)+20)
ad= *_i32(a,uint32(c)+24)
if base.B2i32(f!= -1)&base.B2i32(ad==f)==0{goto C
}
D:bc= *_i32(a,uint32(l2))
if uint32(f)<uint32(bc){goto E
}
if f!=bc{goto f
}
ck= *_i32(a,uint32(c)+28)
if ck==0{goto f
}
bd=1
F: *_i32(a,uint32(l2)+8)=bd
f:cl= *_i32(a,uint32(l2)+4)
if uint32(cl)<uint32(ad){goto G
}
H:be=bb+1
cm= *_i32(a,uint32(l0)+12)
if be<cm{ab=ab+4
bb=be
goto B
}
b=ac
goto a
s: *_i32(a,uint32(l2)+8)=1
*_i64(a,uint32(l2))=0
b=0
goto a
o:bT= *_i32(a,uint32(l0)+16)
switch bT{case 0:goto I
case 1,2:goto J
case 3:goto K
default:b=ae
goto a
}
l: *_i32(a,uint32(l2)+8)=1
*_i64(a,uint32(l2))=4294967297
b=0
goto a
r:bP=int32(*_u8(a,uint32(l0)+4))
if bP&64!=0{goto L
}
bQ= *_i32(a,uint32(l0)+12)
bR=Fn36212(m,bQ,l1,l2,l3,d)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
b=bR
goto a
n:aD= *_i32(a,uint32(l0)+16)
bI= *_i32(a,uint32(l0)+20)
if aD==bI{goto M
}
bL= *_i32(a,uint32(l0)+12)
I=Fn36212(m,bL,l1,l2,l3,d)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
if I<0{b=I
goto a
}
l= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(l0)+16)
if J!=0{goto N
}
aQ=0
O: *_i32(a,uint32(l2))=aQ
if uint32(l-1)<=4294967293{goto P
}
aU=l
Q: *_i32(a,uint32(l2)+4)=aU
b=I
goto a
k:az= *_i32(a,uint32(l0)+12)
bz=int32(*_u8(a,uint32(l0)+6))
if bz&32==0{goto c
}
bA=int32(*_u8(a,uint32(l0)+20))
if bA&1!=0{goto c
}
bB=int32(*_u8(a,uint32(l3)+4))
if bB&1!=0{goto c
}
b= -122
goto a
q:br= *_i32(a,uint32(l0)+12)
ao=Fn36212(m,br,l1,l2,l3,d)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
if ao<0{b=ao
goto a
}
ap= *_i32(a,uint32(l0)+16)
if ap==0{goto R
}
z=ap
aq=1
S:bv= *_i32(a,uint32(z)+12)
ar=Fn36212(m,bv,l1,c+20,l3,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
if ar<0{b=ar
goto a
}
e= *_i32(a,uint32(c)+20)
i= *_i32(a,uint32(c)+24)
j= *_i32(a,uint32(l2))
if uint32(e)<uint32(j){goto T
}
if e!=j{A=j
goto g
}
by= *_i32(a,uint32(c)+28)
if by==0{A=j
goto g
}
as=1
U: *_i32(a,uint32(l2)+8)=as
A=e
g:if e!=i{goto V
}
at=aq
W:au= *_i32(a,uint32(l2)+4)
if uint32(au)<uint32(i){goto X
}
av=au
Y:if e== -1{goto Z
}
B=at
aa:aw= *_i32(a,uint32(z)+16)
if aw!=0{z=aw
aq=B
goto S
}
C=A
ax=av
ay=base.B2i32(B!=0)
ab:if C== -1{goto h
}
if C!=ax{goto h
}
b=0
goto a
p:bk= *_i32(a,uint32(l0)+12)
s=Fn36212(m,bk,l1,c+20,l3,d)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if s<0{b=s
goto a
}
bm= *_i32(a,uint32(c)+28)
*_i32(a,uint32(l2)+8)=bm
cn= *_i64(a,uint32(c)+20)
*_i64(a,uint32(l2))=cn
af= *_i32(a,uint32(l0)+16)
if af==0{b=s
goto a
}
t=af
ac:bn= *_i32(a,uint32(t)+12)
u=Fn36212(m,bn,l1,c+20,l3,d)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
if u<0{b=u
goto a
}
g= -1
v= *_i32(a,uint32(c)+20)
w= *_i32(a,uint32(l2))
if v==g{goto ad
}
ag=v+w
ae:if w== -1{goto af
}
ah=ag
ag:if uint32(v^-1)<uint32(w){goto ah
}
ai=ah
ai: *_i32(a,uint32(l2))=ai
h= -1
x= *_i32(a,uint32(c)+24)
y= *_i32(a,uint32(l2)+4)
if x==h{goto aj
}
aj=x+y
ak:if y== -1{goto al
}
ak=aj
am:if uint32(x^-1)<uint32(y){goto an
}
al=ak
ao: *_i32(a,uint32(l2)+4)=al
bp= *_i32(a,uint32(c)+28)
if bp!=0{goto ap
}
am=0
aq: *_i32(a,uint32(l2)+8)=am
an= *_i32(a,uint32(t)+16)
if an!=0{t=an
goto ac
}
b=u
goto a
b:return 0
ad:ag=g
goto ae
af:ah=g
goto ag
ah:ai=g
goto ai
aj:aj=h
goto ak
al:ak=h
goto am
an:al=h
goto ao
ap:bq= *_i32(a,uint32(l2)+8)
am=base.B2i32(bq!=0)
goto aq
R:bt= *_i32(a,uint32(l2)+4)
bu= *_i32(a,uint32(l2))
C=bu
ax=bt
ay=1
goto ab
T: *_i32(a,uint32(l2))=e
bx= *_i32(a,uint32(c)+28)
as=bx
goto U
V:at=0
goto W
X: *_i32(a,uint32(l2)+4)=i
av=i
goto Y
Z:B=0
goto aa
h:b=base.B2i32(l4==0)&ay
goto a
c:D=0
bC= *_i32(a,uint32(l0)+16)
if uint32(az)<uint32(bC){goto ar
}
G=D
as: *_i32(a,uint32(l2)+8)=1
*_i32(a,uint32(l2)+4)=G
*_i32(a,uint32(l2))=G
b=D
goto a
ar:aA=D
E=az
at:aB=aA+1
if aB!=0{goto au
}
F= -1
av:bD= *_i32(a,uint32(l1)+68)
bE= *_i32(a,uint32(bD))
bF=m.T0[bE].(func(*base.Module,int32)int32)(m,E)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
aC=bF+E
bH= *_i32(a,uint32(l0)+16)
if uint32(aC)<uint32(bH){aA=F
E=aC
goto at
}
G=F
goto as
au:F=aB
goto av
M:if aD==0{goto aw
}
bJ= *_i32(a,uint32(l0)+12)
H=Fn36212(m,bJ,l1,l2,l3,d)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
if H<0{b=H
goto a
}
k= *_i32(a,uint32(l0)+16)
if k==0{goto ax
}
aF= -1
aG= *_i32(a,uint32(l2)+4)
aH=base.I32_div_u_s(aF,k)
if uint32(aH)<=uint32(aG){goto ay
}
aI=aG*k
az:aJ= *_i32(a,uint32(l2))
if uint32(aH)<=uint32(aJ){goto aA
}
aK=aJ*k
aB:aL=aI
aM=aK
aC: *_i32(a,uint32(l2)+4)=aL
*_i32(a,uint32(l2))=aM
b=H
goto a
aw: *_i32(a,uint32(l2)+8)=1
*_i64(a,uint32(l2))=0
b=0
goto a
ax:aE=0
aL=aE
aM=aE
goto aC
ay:aI=aF
goto az
aA:aK= -1
goto aB
N:aN= -1
aO= *_i32(a,uint32(l2))
bN=base.I32_div_u_s(aN,J)
if uint32(bN)<=uint32(aO){goto aD
}
aP=aO*J
aE:aQ=aP
goto O
aD:aP=aN
goto aE
P:aR= -1
aS= *_i32(a,uint32(l2)+4)
bO=base.I32_div_u_s(aR,l)
if uint32(bO)<=uint32(aS){goto aF
}
aT=aS*l
aG:aU=aT
goto Q
aF:aT=aR
goto aG
L:aV=0
*_i32(a,uint32(l2)+8)=aV
*_i64(a,uint32(l2))= -4294967296
b=aV
goto a
K:b1= *_i32(a,uint32(l0)+12)
N=Fn36212(m,b1,l1,l2,l3,d)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
if N<0{b=N
goto a
}
aW= *_i32(a,uint32(l0)+20)
if aW!=0{goto aH
}
a3=N
aI:a4= *_i32(a,uint32(l0)+24)
if a4!=0{goto aJ
}
*_i64(a,uint32(c)+12)=4294967296
V=a3
r=0
aK:a5= *_i32(a,uint32(l2))
if uint32(r)<uint32(a5){goto aL
}
if r!=a5{goto i
}
b9= *_i32(a,uint32(c)+16)
if b9==0{goto i
}
a6=1
aM: *_i32(a,uint32(l2)+8)=a6
i:a7= *_i32(a,uint32(c)+12)
ca= *_i32(a,uint32(l2)+4)
if uint32(a7)<=uint32(ca){b=V
goto a
}
*_i32(a,uint32(l2)+4)=a7
b=V
goto a
J:bY= *_i32(a,uint32(l0)+12)
bZ=Fn36212(m,bY,l1,l2,l3,d)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
b=bZ
goto a
I:K= *_i32(a,uint32(l0)+4)
if K&4!=0{goto aN
}
if K&8!=0{goto aO
}
*_i32(a,uint32(l0)+4)=K|8
bU= *_i32(a,uint32(l0)+12)
n=Fn36212(m,bU,l1,l2,l3,d)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
bW= *_i32(a,uint32(l0)+4)
L=bW& -9
*_i32(a,uint32(l0)+4)=L
if n<0{b=n
goto a
}
cp= *_i64(a,uint32(l2))
*_i32(a,uint32(l0)+4)=L|4
*_i64(a,uint32(l0)+44)=cp
bX= *_i32(a,uint32(l2)+8)
if bX==0{o=n
goto d
}
*_i32(a,uint32(l0)+4)=L|33554436
o=n
d: *_i32(a,uint32(l2)+8)=0
b=o
goto a
aN:co= *_i64(a,uint32(l0)+44)
*_i64(a,uint32(l2))=co
o=0
goto d
aO: *_i64(a,uint32(l2))= -4294967296
o=0
goto d
aH:O=Fn36212(m,aW,l1,c+20,l3,d)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
if O<0{b=O
goto a
}
p= -1
P=c+20
Q= *_i32(a,uint32(P))
R= *_i32(a,uint32(l2))
if Q==p{goto aP
}
aX=Q+R
aQ:if R== -1{goto aR
}
aY=aX
aS:if uint32(Q^-1)<uint32(R){goto aT
}
aZ=aY
aU: *_i32(a,uint32(l2))=aZ
q= -1
S= *_i32(a,uint32(P)+4)
T= *_i32(a,uint32(l2)+4)
if S==q{goto aV
}
a0=S+T
aW:if T== -1{goto aX
}
a1=a0
aY:if uint32(S^-1)<uint32(T){goto aZ
}
a2=a1
a0: *_i32(a,uint32(l2)+4)=a2
b4= *_i32(a,uint32(P)+8)
if b4==0{goto a1
}
b5= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=base.B2i32(b5!=0)
a2:a3=O
goto aI
aP:aX=p
goto aQ
aR:aY=p
goto aS
aT:aZ=p
goto aU
aV:a0=q
goto aW
aX:a1=q
goto aY
aZ:a2=q
goto a0
a1: *_i32(a,uint32(l2)+8)=0
goto a2
aJ:U=Fn36212(m,a4,l1,c+8,l3,d)
a=m.M
b6=m.ExcPending
if b6!=0{goto b
}
if U<0{b=U
goto a
}
b7= *_i32(a,uint32(c)+8)
V=U
r=b7
goto aK
aL: *_i32(a,uint32(l2))=r
b8= *_i32(a,uint32(c)+16)
a6=b8
goto aM
t:X=0
*_i32(a,uint32(l2))=X
if W&8192==0{*_i64(a,uint32(l2)+4)=0
b=X
goto a
}
*_i64(a,uint32(l2)+4)=4294967295
b=X
goto a
u:Y=a8
goto v
w:Z=a9
goto x
y:ce= *_i32(a,uint32(l2)+4)
if ba==ce{goto A
}
goto z
C: *_i32(a,uint32(c)+28)=0
goto D
E: *_i32(a,uint32(l2))=f
cj= *_i32(a,uint32(c)+28)
bd=cj
goto F
G: *_i32(a,uint32(l2)+4)=ad
goto H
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
