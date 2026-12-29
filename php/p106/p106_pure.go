//go:build !arm64 && !amd64

package p106
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p105"
"math"
"unsafe"
)
func Fn538(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,bE,bF,bG,d,ad,bH,E,bI,aq,ar,bJ,as,bK,F,at int32
var bL,au,av,G,bM,aw,ax,bN,ay,bO,H,az,bP,aA,aB,bQ int32
var I,ae,bR,aC,bS,bT,u,aD,aE,b,bU,af,bV,aF,aG,aH int32
var c,bW,v,bX,aI,bY,g,bZ,aJ,aK,h,b0,b1,b2,b3,b4 int32
var b5,b6,b7,f,aL,b8,aM,aN,b9,w,aO,ca,J,cb,cc,aP int32
var cd,ce,aQ,cf,cg,ch,aR,ci,aS,cj,ck,cl,cm,aT,cn,aU int32
var co,aV,ag,cp,aW,cq,aX,aY,cr,cs,aZ,ct,cu,cv,cw,cx int32
var i,y,cy,cz,cA,cB,cC,z,ah,cD,cE,a0,a1,A,K,cF int32
var cG,cH,e,ai,cI,L,a2,a3,cJ,cK,cL,a4,cM,aj,a5,cN int32
var cO,cP,a6,cQ,cR,cS,n,cT,a7,B,N,cU,cV,cW,C,ak int32
var cX,cY,cZ,c0,c1,c2,c3,c4,a8,a9,ba,bb,c5,bc,c6,O int32
var c7,o,bd,c8,c9,da,db,dc,dd,de,df,P,dg,dh,di,dj int32
var dk,dl,al,Q,dm,dn,do,dp,dq,be,dr,ds,dt,du,dv,dw int32
var bf,dx,am,dy,dz,dA,dB,dC,bg,dD,dE,dF,dG,dH,bh,bi int32
var bj,dI,bk,dJ,dK,dL,dM,bl,dN,bm,j,bn,dO,bo,R,dP int32
var dQ,an,dR,D,dS,dT,bp,dU,dV,t,bq,ao,dW,dX,dY,dZ int32
var ap,S,T,U,V,W,X,Y,br,d0,bs,bt,d1,x,bu,d2 int32
var Z,d3,d4,bv,d5,d6,p,q,r,k,l,d7,d8,d9,ea,eb int32
var ec,ed,ee,ef,eg,bw,bx,aa,ab,ac,by,bz,bA,bB,eh,bC int32
var ei,bD int64
_,_,_=d8,ea,ec
s=0
bE=m.G0
bF=m.G4
if bE-bF<65536{goto C
}
bG=m.G0
d=bG-32
m.G0=d
*_i64(a,uint32(d)+16)=1
*_i32(a,uint32(d)+12)=0
ad= *_i32(a,uint32(l0)+28)
if uint32(ad-6)<=4294967292{goto D
}
E=l0+48
bI=int32(*_u8(a,uint32(l0)+56))
if bI!=6{goto E
}
as= *_i32(a,uint32(E))
if as!=0{F=as
goto m
}
bK= *_i32(a,16)
au=bK
av=0
F:G=l0- -64
bM=int32(*_u8(a,uint32(l0)+72))
if bM!=6{goto G
}
ay= *_i32(a,uint32(G))
if ay!=0{H=ay
goto n
}
bO= *_i32(a,16)
aA=bO
aB=0
H:if ad==3{u=s
goto e
}
bQ=int32(*_u8(a,uint32(l0)+104))
if bQ!=1{goto I
}
I=0
J:if ad!=5{u=I
goto e
}
ae=l0+112
bR=int32(*_u8(a,uint32(l0)+120))
if bR==4{goto K
}
aC=5
bS=Fn11526(m,ae,d+16,aC)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS!=0{u=I
goto e
}
aa=ae
ab=aC
ac=0
g:by=ac
bz=aa
bA=ab
bB=9
L:Fn11503(m,bB,bA,0,by,bz)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
bC=d
M:m.G0=bC+32
return
C:base.Wasm_trap_unreachable()
for{}
D:Fn11502(m,3,5)
a=m.M
bH=m.ExcPending
if bH==0{by=s
bz=s
bA=s
bB=1
goto L
}
a:return
o:aa=bw
ab=bx
ac=16
goto g
m:at= *_i32(a,uint32(F)+16)
bL=Fn37997(m,F+20)
a=m.M
if at==bL{au=at
av=F
goto F
}
aa=E
ab=1
ac=16
goto g
E:aq=1
ar=Fn11520(m,E,aq)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if ar!=0{F=ar
goto m
}
bw=E
bx=aq
goto o
n:az= *_i32(a,uint32(H)+16)
bP=Fn37997(m,H+20)
a=m.M
if az==bP{aA=az
aB=H
goto H
}
aa=G
ab=2
ac=16
goto g
G:aw=2
ax=Fn11520(m,G,aw)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if ax==0{bw=G
bx=aw
goto o
}
H=ax
goto n
e: *_i32(a,uint32(l1)+8)=2
aD=l0+80
aE=0
b=Fn568(m,aD,d+31,3,aE,aE)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if b==0{goto N
}
if u!=0{goto O
}
aF=aD
P:aG=0
if u!=0{goto Q
}
aH=3
R:c=Fn577(m,aF,aG,9844351,aG,aH)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if c==0{goto S
}
g=Fn582(m,av+20,au,1,8685424)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if g!=0{goto T
}
aJ=c
U:aK=0
p=aJ
q=aK
r=aK
k=d
l=b
b:d7= *_i32(a,uint32(k)+12)
d8=Fn17198(m,d7)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea=Fn17198(m,q)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec=Fn17198(m,r)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if l==0{goto p
}
ee=int32(*_u8(a,uint32(k)+31))
if ee&1==0{goto p
}
Fn20024(m,l)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
p:Fn18570(m,p)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
bC=k
goto M
I:I=l0+96
goto J
K:ei= *_i64(a,uint32(ae))
*_i64(a,uint32(d)+16)=ei
u=I
goto e
T:h=Fn582(m,aB+20,aA,2,8437053)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if h==0{goto V
}
bD= *_i64(a,uint32(d)+16)
if uint64(bD)<=2{goto W
}
Fn11511(m,5,8494689,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
p=c
q=g
r=h
k=d
l=b
goto b
N:af=0
Fn10898(m,af,2,9027122,af)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aJ=af
goto U
O:aF=u
goto P
Q:aH=4
goto R
S:v=0
bX= *(*int32)(unsafe.Add(a,_consts[0]))
if bX!=0{p=v
q=v
r=v
k=d
l=b
goto b
}
aI=0
Fn10898(m,aI,2,8414972,aI)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
p=v
q=v
r=v
k=d
l=b
goto b
V:p=c
q=g
r=0
k=d
l=b
goto b
h:if f==0{goto X
}
ce= *_i32(a,uint32(f))
aQ=Fn19065(m,ce)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if aQ==23{goto q
}
if aQ==1059{goto q
}
Fn17928(m)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn17929(m,9131675,921,8473957)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
aR=0
Fn17930(m,46,146,aR,aR)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
S=c
T=f
U=g
V=h
W=d
X=b
Y=0
i:if Y!=0{goto Y
}
br=Fn17917(m)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if br==0{goto r
}
bs= *(*int32)(unsafe.Add(a,_consts[1]))
if bs==0{goto Z
}
x=bs
aa:bu=br
ab:d2= *_i32(a,uint32(x)+64)
Z=base.I32_rem_s(d2+1,int32(16))
*_i32(a,uint32(x)+64)=Z
d3= *_i32(a,uint32(x)+68)
if d3==Z{goto ac
}
ad: *_i32(a,uint32(x+Z<<2))=bu
bv=Fn17917(m)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if bv!=0{bu=bv
goto ab
}
r:Fn17520(m,T)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
p=S
q=U
r=V
k=W
l=X
goto b
ae:b6=Fn605(m,g)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
f=b6
goto h
W:switch base.I32_wrap_i64(bD)-1{case 0:case 1:goto af
default:goto ae
}
b3=Fn606(m,g,d+12)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
f=b3
goto h
af:b1=Fn604(m,g)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
f=b1
goto h
X:aL=Fn17917(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if aL==0{p=c
q=g
r=h
k=d
l=b
goto b
}
aM= *(*int32)(unsafe.Add(a,_consts[1]))
if aM==0{goto ag
}
w=aM
ah:aO=aL
ai:ca= *_i32(a,uint32(w)+64)
J=base.I32_rem_s(ca+1,int32(16))
*_i32(a,uint32(w)+64)=J
cb= *_i32(a,uint32(w)+68)
if cb==J{goto aj
}
ak: *_i32(a,uint32(w+J<<2))=aO
aP=Fn17917(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if aP!=0{aO=aP
goto ai
}
p=c
q=g
r=h
k=d
l=b
goto b
ag:aN=Fn11492(m,1,72)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=aN
w=aN
goto ah
aj:cc=base.I32_rem_s(base.I32_extend8_s(J+1),int32(16))
*_i32(a,uint32(w)+68)=cc
goto ak
q:aS=Fn17525(m,f)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if aS!=0{goto al
}
am:Fn17928(m)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
Fn17929(m,9131675,122,8482845)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
aT=0
Fn17930(m,46,127,aT,aT)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
S=c
T=f
U=g
V=h
W=d
X=b
Y=0
goto i
an:aU=Fn17511(m,f)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
aV=0
*_i32(a,uint32(aU)+36)=base.B2i32(b==aV)
*_i32(a,uint32(aU)+32)=aV
if b!=0{goto s
}
if c!=0{goto s
}
if h==0{ap=1
goto t
}
s:if c!=0{goto ao
}
ap:bq=0
ao=Fn17527(m,f,bq)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if ao==0{S=c
T=f
U=g
V=h
W=d
X=b
Y=bq
goto i
}
dX=Fn17565(m,h,ao,0)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
Fn17223(m,ao)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
ap=dX
t:S=c
T=f
U=g
V=h
W=d
X=b
Y=ap
goto i
al:ck= *_i32(a,uint32(aS))
if ck!=0{goto an
}
goto am
ao:ag=0
cp= *_i32(a,uint32(f))
aW=Fn19065(m,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if aW==1059{goto aq
}
aX=ag
ar:if aW==23{goto as
}
aY=aX
at:switch aY-1{case 0:goto au
case 1:goto av
default:}
Fn17928(m)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn17929(m,9120591,57,8916501)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aZ=0
Fn17930(m,46,107,aZ,aZ)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
i=0
u:y=Fn17511(m,f)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if y==0{z=s
goto v
}
cz= *_i32(a,uint32(y)+16)
cA= *_i32(a,uint32(y)+20)
Fn18831(m,cz,cA,9131675,760)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
*_i64(a,uint32(y)+16)=0
if i==0{z=s
goto v
}
cC= *_i32(a,uint32(y)+32)
z=base.B2i32(cC!=0)
v:ah=Fn17513(m,c)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if ah!= -1{goto aw
}
Fn17928(m)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Fn17929(m,9131675,770,8671247)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
bp=0
Fn17930(m,46,125,bp,bp)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
t=0
d:if t==0{ap=ag
goto t
}
goto ap
av:cw= *_i32(a,uint32(f)+4)
cx= *_i32(a,uint32(cw)+8)
i=cx
goto u
au:cu= *_i32(a,uint32(f)+4)
cv= *_i32(a,uint32(cu)+8)
i=cv
goto u
aq:aX=2
goto ar
as:aY=1
goto at
w:Fn17914(m)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
t=1
goto d
aw:if i==0{goto ax
}
cE= *_i32(a,uint32(i))
a0=cE
ay:if 0<a0{goto az
}
aA:Fn17928(m)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
Fn17929(m,9131675,837,8671247)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
an=0
Fn17930(m,46,132,an,an)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
D=an
f:t=D
goto d
ax:a0= -1
goto ay
az:a1=ag
A=s
aB:K=0
if i==K{e=K
goto j
}
if A<0{e=K
goto j
}
cF= *_i32(a,uint32(i))
if cF<=A{e=K
goto j
}
cG= *_i32(a,uint32(i)+4)
cH= *_i32(a,uint32(cG+A<<2))
e=cH
j:ai= *_i32(a,uint32(e)+8)
cI=m.G0
L=cI-16
m.G0=L
a2= *_i32(a,uint32(c)+8)
if a2==0{goto k
}
a3= *_i32(a,uint32(a2)+92)
if a3==0{goto k
}
cJ=m.T0[a3].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,11,ai,L+12)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ<=0{goto k
}
cL= *_i32(a,uint32(L)+12)
aj=cL
x:m.G0=L+16
if aj==0{j=a1
goto c
}
switch ai-1{case 0:goto aC
default:case 4:goto aD
}
if b==0{goto y
}
dA= *_i32(a,uint32(e)+8)
if dA!=0{goto aE
}
dE= *_i32(a,uint32(e)+4)
dF= *_i32(a,uint32(dE)+4)
dG=Fn17555(m,dF,b)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
bh=dG
aF:if bh==0{goto y
}
j=1
c:bn=A+1
if i==0{goto aG
}
dO= *_i32(a,uint32(i))
bo=dO
aH:if bn<bo{a1=j
A=bn
goto aB
}
R=0
if z|(base.B2i32(j==R)|base.B2i32(b|ah!=R))==R{goto w
}
if j!=0{D=R
goto f
}
goto aA
k:a4=Fn17513(m,c)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if a4<0{aj=0
goto x
}
aj=base.B2i32(a4==ai)
goto x
aD:if b==0{goto z
}
do= *_i32(a,uint32(e)+8)
if do!=5{goto aI
}
ds= *_i32(a,uint32(e)+4)
dt= *_i32(a,uint32(ds)+4)
du= *_i32(a,uint32(dt)+4)
dv=Fn17555(m,du,b)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
bf=dv
aJ:if bf==0{goto z
}
j=1
goto c
aC:a5=1
cN= *_i32(a,uint32(e)+8)
if cN!=a5{goto aK
}
cR= *_i32(a,uint32(e)+4)
cS= *_i32(a,uint32(cR)+16)
n=cS
aL:if n==0{goto aM
}
cT= *_i32(a,uint32(n))
a7=cT
aN:if a7<=0{j=a5
goto c
}
B=0
aO:N=0
if n==N{C=N
goto l
}
if B<0{C=N
goto l
}
cU= *_i32(a,uint32(n))
if cU<=B{C=N
goto l
}
cV= *_i32(a,uint32(n)+4)
cW= *_i32(a,uint32(cV+B<<2))
C=cW
l:if b==0{goto A
}
ak= *_i32(a,uint32(C))
cX= *_i32(a,uint32(ak))
switch cX{case 0:goto aP
case 1:goto aQ
default:a8= -1
}
aR:a9=a8
aS:if a9==0{goto A
}
ba=1
bb=B+ba
if n==0{goto aT
}
c5= *_i32(a,uint32(n))
bc=c5
aU:if bb<bc{B=bb
goto aO
}
j=ba
goto c
aK:Fn17928(m)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
Fn17929(m,9128476,43,8572795)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
a6=0
Fn17930(m,46,181,a6,a6)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
n=0
goto aL
aM:a7= -1
goto aN
aV:Fn17505(m,e,c)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
O=0
c7=m.G0
o=c7-16
m.G0=o
*_i32(a,uint32(o)+12)=O
bd= *_i32(a,uint32(C)+4)
c8= *_i32(a,uint32(bd)+8)
c9= *_i32(a,uint32(bd))
da=Fn17510(m,e,1)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da==0{al=O
Q=O
goto B
}
dc= *_i32(a,uint32(e)+4)
dd=Fn17507(m,o+12,o+8,c8,c9,dc,0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd==0{goto aW
}
P=Fn17511(m,f)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(P)+16)
di= *_i32(a,uint32(P)+20)
Fn18831(m,dh,di,9128476,275)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *_i32(a,uint32(o)+12)
*_i32(a,uint32(P)+16)=dk
dl= *_i32(a,uint32(o)+8)
*_i32(a,uint32(P)+20)=dl
al=O
Q=1
B:Fn18829(m,al,9128476,281)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
m.G0=o+16
Fn17505(m,e,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if Q<=0{goto aX
}
aY:t=base.B2i32(0<Q)
goto d
A:goto aV
aQ:c1= *_i32(a,uint32(ak)+4)
c2= *_i32(a,uint32(c1))
c3=Fn17537(m,c2,b)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
a8=c3
goto aR
aP:cY= *_i32(a,uint32(ak)+4)
cZ=Fn17536(m,cY,b)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
a9=cZ
goto aS
aT:bc= -1
goto aU
aW:df= *_i32(a,uint32(o)+12)
al=df
Q=0
goto B
aX:if b==0{j=1
goto c
}
goto aY
z:Fn17500(m,e,c)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
am=Fn17516(m,f,e)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
Fn17500(m,e,0)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if b!=0{D=am
goto f
}
if 0<am{D=am
goto f
}
j=1
goto c
aI:Fn17928(m)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
Fn17929(m,9128453,43,8690994)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
be=0
Fn17930(m,46,197,be,be)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
bf= -2
goto aJ
y:bi=0
bj= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=bj+1
if base.B2i32(bi<bj)==0{t=bi
goto d
}
Fn17515(m,e,c)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
bk=Fn17516(m,f,e)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
Fn17515(m,e,0)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if b!=0{goto aZ
}
bm=1
if base.B2i32(0<bk)&(z|base.B2i32(ah!=0))!=0{D=bm
goto f
}
j=bm
goto c
aE:Fn17928(m)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
Fn17929(m,9120591,511,8690962)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
bg=0
Fn17930(m,46,124,bg,bg)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
bh= -2
goto aF
aZ:if z==0{goto w
}
if 0<bk{t=1
goto d
}
Fn17928(m)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
Fn17929(m,9131675,815,8671247)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
bl=0
Fn17930(m,46,112,bl,bl)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
t=0
goto d
aG:bo= -1
goto aH
Y: *_i32(a,uint32(l1)+8)=3
goto r
Z:bt=Fn11492(m,1,72)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=bt
x=bt
goto aa
ac:d4=base.I32_rem_s(base.I32_extend8_s(Z+1),int32(16))
*_i32(a,uint32(x)+68)=d4
goto ad
}
func Fn564(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bc,b,ah,bd,H,be,bf,I,ai,bg,J,bh,bi,u,aj,bj int32
var bk,bl,bm,ak,bn,bo,bp,bq,br,bs,bt,K,bu,bv,bw,bx int32
var v,by,bz,w,bA,bB,al,d,am,bC,an,ao,ap,aq,bD,ar int32
var j,bE,as,bF,at,h,au,bG,av,aw,o,ax,ay,bH,az,aA int32
var aB,bI,bJ,aC,x,aD,bK,aE,bL,aF,y,p,bM,bN,bO,aG int32
var bP,bQ,bR,bS,k,aH,bT,l,bU,bV,bW,L,bX,bY,bZ,b0 int32
var e,b1,b2,aI,q,z,b3,b4,b5,f,b6,b7,b8,b9,ca,cb int32
var cc,aJ,cd,ce,cf,cg,aK,ch,aL,ci,cj,r,ck,N,cl,cm int32
var cn,co,cp,cq,aM,cr,cs,ct,cu,cv,O,cw,cx,cy,cz,cA int32
var cB,aN,cC,cD,cE,cF,cG,P,cH,cI,cJ,cK,cL,cM,aO,cN int32
var cO,cP,cQ,cR,Q,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1,R int32
var c2,S,c3,c4,T,c5,aP,c6,aQ,U,c7,c8,c9,da,aR,db int32
var dc,dd,de,df,dg,dh,aS,di,dj,dk,A,dl,dm,dn,aT,V int32
var do,W,dp,aU,dq,aV,dr,i,aW,ds,dt,du,dv,X,dw,dx int32
var dy,dz,Y,dA,dB,dC,B,aX,aY,dD,dE,Z,dF,aZ,aa,a0 int32
var dG,dH,dI,dJ,a1,dK,C,dL,dM,a2,dN,dO,dP,dQ,dR,dS int32
var dT,c,dU,dV,dW,ab,dX,D,a3,a4,ac,n,ad,s,a5,ae int32
var a6,a7,E,F,a8,a9,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7 int32
var t,G,d8,af,d9,ba,ag,bb,ea,eb,ec,ed,g int32
var ee,ef,eg int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bs,bv,bQ,bV,bY,cp,cs,cA,cD,cL,cO,cV,cX,cZ,c9,dc
_,_,_,_,_,_=dg,dj,du,dx,dS,dV
bc=m.G0
b=bc-4192
m.G0=b
if l1!=0{goto C
}
*_i32(a,uint32(l0)+20)=27964832
u=8686117
i: *_i32(a,uint32(l0)+16)=u
aj=Fn600(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l0))=aj
bk=Fn17597(m,aj,27964832)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{goto D
}
E:ak=Fn600(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l0)+4)=ak
bo= *_i32(a,uint32(l0)+20)
bp=Fn17597(m,ak,bo)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{goto F
}
br= *_i32(a,uint32(l0)+4)
bs=Fn17932(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
K=Fn17592(m,br,0,8943702)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=Fn17933(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if K==0{goto j
}
bx=Fn37997(m,K)
a=m.M
v=0
by=Fn493(m,K,bx,b- -64,v,v,v,8943702,v)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by==0{goto j
}
w=Fn17250(m,b- -64,8685424)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if w==0{goto j
}
bB=m.G0
al=512
d=bB-al
m.G0=d
am=Fn17214(m,w,d,al)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if am<=0{goto d
}
an=am
ao=0
G:ap=0
*_u8(a,uint32(an+d-1))=uint8(ap)
aq=int32(*_i8(a,uint32(d)))
if uint32(aq)<=127{goto H
}
ar=ap
I:if ar==0{goto d
}
j=d
J:bE=int32(*_i8(a,uint32(j)))
if uint32(bE-48)<10{goto t
}
as=int32(*_u8(a,uint32(j)))
if as==46{goto t
}
if as==0{goto u
}
bF=0
*_u8(a,uint32(j))=uint8(bF)
at=j
K:h=at+1
au=int32(*_i8(a,uint32(h)))
if uint32(au)<=127{goto L
}
av=0
M:if av!=0{at=h
goto K
}
aw=int32(*_u8(a,uint32(h)))
if aw==0{goto u
}
o=h
ax=aw
N:ay=base.I32_extend8_s(ax)
if uint32(ay)<=127{goto O
}
az=0
P:if az!=0{goto Q
}
aA=o+1
aB=int32(*_u8(a,uint32(aA)))
if aB!=0{o=aA
ax=aB
goto N
}
y=h
p=0
k:bM=int32(*_u8(a,uint32(d)))
if bM==0{goto d
}
bN=Fn19068(m,d,y,p)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{goto d
}
aG=Fn17214(m,w,d,512)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if 0<aG{an=aG
ao=p
goto G
}
d:m.G0=d+512
bQ=Fn17198(m,w)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn492(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
j:k= -1
aH=0
bT=m.G0
l=bT-32
m.G0=l
bU= *_i32(a,uint32(l0)+4)
bV=Fn17932(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
L=Fn17592(m,bU,0,8722716)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=Fn17933(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if L==0{r=aH
goto e
}
b0= *_i32(a,uint32(l0)+4)
e=Fn17591(m,b0,L)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if e!=0{goto R
}
Fn492(m)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
*_i32(a,uint32(l))=L
Fn10898(m,0,2,8615368,l)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
r= -1
e:m.G0=l+32
if r== -1{g=k
goto b
}
if l1==0{goto l
}
ck= *_i32(a,uint32(l1))
N=Fn13251(m,ck,8859880,10)
a=m.M
if N==0{goto l
}
cl=int32(*_u8(a,uint32(N)+8))
if cl!=6{goto l
}
cm= *_i32(a,uint32(N))
*_i32(a,uint32(l0)+24)=cm+20
S:cv= *_i32(a,uint32(l1))
O=Fn13251(m,cv,8564656,15)
a=m.M
if O==0{goto m
}
cw=int32(*_u8(a,uint32(O)+8))
if cw!=6{goto m
}
cx= *_i32(a,uint32(O))
*_i32(a,uint32(l0)+28)=cx+20
T:cG= *_i32(a,uint32(l1))
P=Fn13251(m,cG,8564501,14)
a=m.M
if P==0{goto n
}
cH=int32(*_u8(a,uint32(P)+8))
if cH!=6{goto n
}
cI= *_i32(a,uint32(P))
*_i32(a,uint32(l0)+32)=cI+20
U:cR= *_i32(a,uint32(l1))
Q=Fn13251(m,cR,8541269,16)
a=m.M
if Q==0{goto o
}
cS=int32(*_u8(a,uint32(Q)+8))
if cS!=4{goto o
}
ef= *_i64(a,uint32(Q))
*_u32(a,uint32(l0)+36)=uint32(ef)
V:R=0
c2= *_i32(a,uint32(l1))
S=Fn13251(m,c2,8915481,16)
a=m.M
if S==R{T=R
goto v
}
c3=int32(*_u8(a,uint32(S)+8))
if c3!=4{T=R
goto v
}
c4= *_i32(a,uint32(S))
T=c4
v: *_i32(a,uint32(l0)+40)=T
c5= *_i32(a,uint32(l1))
aP=Fn13251(m,c5,8413272,11)
a=m.M
if aP==0{goto w
}
c6=int32(*_u8(a,uint32(aP)+8))
aQ=base.B2i32(c6==3)
*_i32(a,uint32(l0)+44)=aQ
U=0
if l1==U{i=U
goto c
}
if aQ==0{i=U
goto c
}
W:V=0
do= *_i32(a,uint32(l1))
W=Fn13251(m,do,8666931,18)
a=m.M
if W==V{i=V
goto c
}
dp=int32(*_u8(a,uint32(W)+8))
if dp!=4{i=V
goto c
}
eg= *_i64(a,uint32(W))
aU=Fn594(m,eg)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if aU!=0{i=aU
goto c
}
aV=0
Fn10898(m,aV,2,8415240,aV)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
g=k
b:m.G0=b+4192
return g
C:ah=27964832
bd= *_i32(a,uint32(l1))
H=Fn13251(m,bd,8860860,6)
a=m.M
if H==0{I=ah
goto x
}
be=int32(*_u8(a,uint32(H)+8))
if be!=6{I=ah
goto x
}
bf= *_i32(a,uint32(H))
I=bf+20
x: *_i32(a,uint32(l0)+20)=I
ai=8686117
bg= *_i32(a,uint32(l1))
J=Fn13251(m,bg,8935797,19)
a=m.M
if J==0{u=ai
goto i
}
bh=int32(*_u8(a,uint32(J)+8))
if bh!=6{u=ai
goto i
}
bi= *_i32(a,uint32(J))
u=bi+20
goto i
a:return 0
D:Fn492(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto E
F:g= -1
goto b
H:bD=int32(*_u16(a,uint32(aq<<1)+uint32(_consts[2])))
ar=base.B2i32(7&bD!=0)
goto I
t:j=j+1
goto J
u:y=0
p=ao
goto k
L:bG=int32(*_u16(a,uint32(au<<1)+uint32(_consts[2])))
av=base.B2i32(8&bG!=0)
goto M
Q:bI=int32(*_u8(a,uint32(o)))
if bI==0{goto X
}
bJ=0
*_u8(a,uint32(o))=uint8(bJ)
aC=o
Y:x=aC+1
aD=int32(*_i8(a,uint32(x)))
if uint32(aD)<=127{goto Z
}
aE=0
aa:if aE!=0{aC=x
goto Y
}
bL=int32(*_u8(a,uint32(x)))
if bL!=0{goto ab
}
aF=0
ac:y=h
p=aF
goto k
O:bH=int32(*_u16(a,uint32(ay<<1)+uint32(_consts[2])))
az=base.B2i32(8&bH!=0)
goto P
X:y=h
p=0
goto k
Z:bK=int32(*_u16(a,uint32(aD<<1)+uint32(_consts[2])))
aE=base.B2i32(8&bK!=0)
goto aa
ab:aF=x
goto ac
R:if e==0{goto ad
}
b2= *_i32(a,uint32(e))
aI=b2
ae:if aI<=0{r=aH
goto e
}
q=0
af:z=0
if e==z{f=z
goto p
}
if q<0{f=z
goto p
}
b3= *_i32(a,uint32(e))
if b3<=q{f=z
goto p
}
b4= *_i32(a,uint32(e)+4)
b5= *_i32(a,uint32(b4+q<<2))
f=b5
p:b6= *_i32(a,uint32(f)+4)
b7=Fn19060(m,b6)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto q
}
b9= *_i32(a,uint32(f)+4)
ca=Fn19061(m,b9)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca!=0{goto q
}
cc= *_i32(a,uint32(f)+8)
aJ= *_i32(a,uint32(f)+4)
cd=Fn19068(m,cc,aJ,aJ)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd!=0{goto q
}
Fn492(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
ee= *_i64(a,uint32(f)+4)
*_i64(a,uint32(l)+16)=ee
Fn10898(m,0,2,8607469,l+16)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
r= -1
goto e
ad:aI= -1
goto ae
ag:r=0
goto e
q:aK=q+1
if e==0{goto ah
}
ch= *_i32(a,uint32(e))
aL=ch
ai:if aK<aL{q=aK
goto af
}
goto ag
ah:aL= -1
goto ai
c: *_i32(a,uint32(l0)+56)=i
aW= *_i32(a,uint32(l0)+24)
if aW!=0{Y=aW
goto y
}
ds= *_i32(a,uint32(l0)+16)
dt= *_i32(a,uint32(l0)+4)
du=Fn17932(m)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
X=Fn17592(m,dt,ds,9008861)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx=Fn17933(m)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
*_i32(a,uint32(l0)+24)=X
if X!=0{Y=X
goto y
}
dz= *_i32(a,uint32(l0)+8)
aX=dz
aj:if aX==0{goto ak
}
al:Z= *_i32(a,uint32(l0)+28)
if Z==0{goto z
}
dF= *_i32(a,uint32(l0)+20)
aZ= *_i32(a,uint32(l0)+4)
aa=0
if b+4160!=0{goto am
}
an:if b+4160!=0{goto ao
}
ap:dG=Fn19530(m,aZ,b+4160,Z,0)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if dG!=0{goto z
}
Fn492(m)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
*_i32(a,uint32(b)+56)=dF
*_i32(a,uint32(b)+52)=Z
*_i32(a,uint32(b)+48)=8722657
Fn10898(m,0,2,8617071,b+48)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
g=k
goto b
w:c7= *_i32(a,uint32(l0)+16)
c8= *_i32(a,uint32(l0)+4)
c9=Fn17932(m)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
aR=Fn17592(m,c8,c7,8414148)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc=Fn17933(m)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if aR==0{goto aq
}
A=aR
ar:dl=int32(*_u8(a,uint32(A)))
if dl!=110{goto f
}
dm=int32(*_u8(a,uint32(A)+1))
if dm!=111{goto f
}
dn=int32(*_u8(a,uint32(A)+2))
if dn!=0{goto f
}
aT=0
*_i32(a,uint32(l0)+44)=aT
i=aT
goto c
as: *_i32(a,uint32(l0)+40)=0
goto w
o:cT= *_i32(a,uint32(l0)+16)
cU= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+uint32(_consts[3]))=0
cV=Fn17932(m)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX=Fn17593(m,cU,cT,8541286,b+4160)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ=Fn17933(m)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1= *_i32(a,uint32(b)+uint32(_consts[3]))
*_i32(a,uint32(l0)+36)=c1
if l1==0{goto as
}
goto V
n:cJ= *_i32(a,uint32(l0)+16)
cK= *_i32(a,uint32(l0)+4)
cL=Fn17932(m)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
aO=Fn17592(m,cK,cJ,8564501)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO=Fn17933(m)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(l0)+32)=aO
if aO==0{goto at
}
au:if l1==0{goto o
}
goto U
m:cy= *_i32(a,uint32(l0)+16)
cz= *_i32(a,uint32(l0)+4)
cA=Fn17932(m)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aN=Fn17592(m,cz,cy,8564656)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD=Fn17933(m)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
*_i32(a,uint32(l0)+28)=aN
if aN==0{goto av
}
aw:if l1==0{goto n
}
goto T
l:cn= *_i32(a,uint32(l0)+16)
co= *_i32(a,uint32(l0)+4)
cp=Fn17932(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
aM=Fn17592(m,co,cn,9008861)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs=Fn17933(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_i32(a,uint32(l0)+24)=aM
if aM==0{goto ax
}
ay:if l1==0{goto m
}
goto S
ax:Fn492(m)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto ay
av:Fn492(m)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto aw
at:Fn492(m)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto au
f: *_i32(a,uint32(l0)+44)=1
if l1!=0{goto W
}
i=0
goto c
aq:de= *_i32(a,uint32(l0)+16)
df= *_i32(a,uint32(l0)+4)
dg=Fn17932(m)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
aS=Fn17592(m,df,de,8413272)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj=Fn17933(m)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if aS==0{goto f
}
A=aS
goto ar
y:dA=Fn37990(m,Y,8793884)
a=m.M
if dA!=0{goto az
}
B=24237676
aA: *_i32(a,uint32(l0)+12)=B
*_i32(a,uint32(l0)+8)=B
aX=B
goto aj
az:dB=Fn590(m,Y)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
B=dB
goto aA
ak:aY=Fn590(m,9419206)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
*_i32(a,uint32(l0)+8)=aY
*_i32(a,uint32(l0)+12)=aY
Fn492(m)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto al
z:a1=0
*_i32(a,uint32(l0)+48)=a1
if l1==a1{goto g
}
dK= *_i32(a,uint32(l1))
C=Fn13251(m,dK,8935976,10)
a=m.M
if C==0{goto g
}
dL=int32(*_u8(a,uint32(C)+8))
if dL!=6{goto g
}
dM= *_i32(a,uint32(C))
a2=Fn19060(m,dM+20)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
*_i32(a,uint32(l0)+48)=a2
if a2!=0{goto g
}
dO= *_i32(a,uint32(C))
*_i32(a,uint32(b)+32)=dO+20
Fn10898(m,0,2,8617911,b+32)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
g=k
goto b
am:a0=0
*_i32(a,uint32(b)+uint32(_consts[4]))=a0
*_i64(a,uint32(b)+uint32(_consts[5]))=0
*_i32(a,uint32(b)+uint32(_consts[6]))=a0
*_i32(a,uint32(b)+uint32(_consts[7]))=aa
*_i32(a,uint32(b)+uint32(_consts[8]))=aa
*_i32(a,uint32(b)+uint32(_consts[9]))=aa
*_i32(a,uint32(b)+uint32(_consts[3]))=1
goto an
ao: *_i32(a,uint32(b)+uint32(_consts[10]))=aZ
*_i32(a,uint32(b)+uint32(_consts[5]))=27911248
goto ap
g:dQ= *_i32(a,uint32(l0)+16)
dR= *_i32(a,uint32(l0)+4)
dS=Fn17932(m)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
c=Fn17592(m,dR,dQ,8805891)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
dV=Fn17933(m)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if c==0{goto A
}
ab=0
dX=m.G0
D=dX-16
m.G0=D
a3=9362224
a4=int32(*_u8(a,uint32(c)))
if a4==0{goto aB
}
ac=c+1
n=a3
ad=4
s=a4
aC:a5=int32(*_u8(a,uint32(n)))
if s!=a5{E=n
F=s
goto r
}
if a5==0{E=n
F=s
goto r
}
if ad==0{E=n
F=s
goto r
}
ae=1
a6=n+ae
a7=int32(*_u8(a,uint32(ac)))
if a7!=0{ac=ac+ae
n=a6
ad=ad-ae
s=a7
goto aC
}
E=a6
F=0
r:a8=E
a9=F
aD:dY=int32(*_u8(a,uint32(a8)))
if a9-dY==0{goto aE
}
d4=Fn37990(m,c,8635930)
a=m.M
if d4==0{goto aF
}
d5=Fn37990(m,c,8426963)
a=m.M
if d5==0{goto aG
}
d6=Fn37990(m,c,8407690)
a=m.M
if d6==0{goto aH
}
d7=Fn37990(m,c,8497425)
a=m.M
if d7!=0{G=ab
goto s
}
t= -1
h: *(*int32)(unsafe.Add(a,_consts[11]))=t
G=1
s:m.G0=D+16
if G!=0{goto A
}
*_i32(a,uint32(b)+16)=c
Fn10898(m,0,2,8616630,b+16)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
g=k
goto b
A:af= *_i32(a,uint32(l0)+32)
if af==0{goto B
}
d9= *_i32(a,uint32(l0)+20)
ba= *_i32(a,uint32(l0)+4)
ag=0
if b+4160!=0{goto aI
}
aJ:if b+4160!=0{goto aK
}
aL:ea=Fn19530(m,ba,b+4160,af,0)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if ea!=0{goto B
}
Fn492(m)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
*_i32(a,uint32(b)+8)=d9
*_i32(a,uint32(b)+4)=af
*_i32(a,uint32(b))=8722649
Fn10898(m,0,2,8617071,b)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
g=k
goto b
aB:a8=a3
a9=0
goto aD
aE:dZ=int32(*_u8(a,uint32(c)+5))
if dZ==0{G=ab
goto s
}
d0=Fn37980(m,c+5,D+12,0)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
d2= *_i32(a,uint32(D)+12)
d3=int32(*_u8(a,uint32(d2)))
if d3==0{t=d0
goto h
}
G=ab
goto s
aF:t= -10241
goto h
aG:t= -5
goto h
aH:t=8192
goto h
B:g=0
goto b
aI:bb=0
*_i32(a,uint32(b)+uint32(_consts[4]))=bb
*_i64(a,uint32(b)+uint32(_consts[5]))=0
*_i32(a,uint32(b)+uint32(_consts[6]))=bb
*_i32(a,uint32(b)+uint32(_consts[7]))=ag
*_i32(a,uint32(b)+uint32(_consts[8]))=ag
*_i32(a,uint32(b)+uint32(_consts[9]))=ag
*_i32(a,uint32(b)+uint32(_consts[3]))=1
goto aJ
aK: *_i32(a,uint32(b)+uint32(_consts[10]))=ba
*_i32(a,uint32(b)+uint32(_consts[5]))=27911248
goto aL
}
func Fn705(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var s,cl,c,cm,bl,g,cn,co,cp,cq,bm,cr,d,cs,t,ct int32
var cu,aR,cv,at,bn,bo,bp,aS,bq,br,bs,bt,cw,bu,bv,bw int32
var b,R,S,aT,aU,bx,cx,T,cy,cz,by,cA,cB,aV,aW,U int32
var bz,j,bA,u,bB,F,v,bC,bD,V,cC,aX,cD,au,cE,av int32
var cF,aY,aZ,bE,cG,cH,a0,p,y,G,bF,bG,W,cI,a1,cJ int32
var aw,cK,ax,cL,a2,a3,bH,cM,cN,a4,bI,bJ,bK,z,A,B int32
var C,bL,bM,a5,a6,bN,H,a7,q,X,cO,cP,cQ,I,cR,cS int32
var J,cT,cU,bO,bP,cV,cW,h,Y,ay,a8,az,cX,bQ,cY,bR int32
var cZ,bS,Z,r,a9,aa,bT,ab,bU,ac,w,ad,ae,bV,bW,af int32
var c0,ba,c1,aA,c2,aB,c3,aC,bb,bX,bc,c4,bd,K,ag,bY int32
var c5,ah,ai,aD,aE,c6,bZ,D,aj,e,c7,b0,c8,c9,aF,da int32
var b1,b2,b3,db,be,b4,dc,b5,b6,bf,dd,de,aG,df,dg,dh int32
var aH,aI,bg,aJ,ak,aK,aL,al,aM,am,an,x,bh,bi,f,aN int32
var ao,bj,ap,aq,di,dj,bk,k,dk,dl,ar,dm,dn,L,do,b7 int32
var b8,b9,ca,dp,dq,aO,dr,N,cb,ds,E,aP,O,P,Q,cc int32
var aQ,as,dt,du,cd,ce,cf,cg,ch,ci,dv,l,i,n,o,dw int32
var dx,cj,ck int32
_,_,_=cE,cK,c2
s=0
cl=m.G0
c=cl-16
m.G0=c
*(*int32)(unsafe.Add(a,_consts[12]))=s
cm= *_i32(a,uint32(l0)+16)
bl=cm+1
g=int32(*(*uint8)(unsafe.Add(a,_consts[13])))
if g!=0{goto m
}
if 32<uint32(bl){goto m
}
cn=1
*(*uint8)(unsafe.Add(a,_consts[13]))=uint8(cn)
co= *(*int32)(unsafe.Add(a,_consts[14]))
d=co
B:cs= *_i32(a,uint32(l0)+20)
t=d+56
ct= *_i32(a,uint32(l0))
cu= *(*int32)(unsafe.Add(a,_consts[15]))
aR=Fn675(m,ct,l2,l3,0,(cs^-1)<<11&1073741824,d,cu)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if aR<0{goto n
}
if l5==0{goto n
}
at=l4+20
bn=l5
bo=s
bp=s
aS=aR
bq=s
br=s
bs=l2
C:if aS==0{goto D
}
bu=aS
E:bv=bn
bw=bo
b=bp
R=bu
S=bq
aT=br
aU=bs
F:bx= *_i32(a,uint32(t))
cx= *_i32(a,uint32(t)+4)
if uint32(cx)<uint32(bx){goto G
}
if l6!=0{goto H
}
aV=bx
I:aW= *_i32(a,uint32(l4)+16)
U=at+aW
bz=S-bw+aV
if aW==0{goto J
}
j=at
bA=0
u=bz
bB=1
K:F=int32(*_u8(a,uint32(j)))
if F==92{goto o
}
if F==36{goto o
}
z=j
A=F
B=u
C=bB
c:bL=z
bM=A
a5=B+1
a6=C
L:bN=bL+1
if uint32(bN)<uint32(U){j=bN
bA=bM
u=a5
bB=a6
goto K
}
H=a5
a7=a6
p:if uint32(H)<uint32(aT){h=b
Y=aT
goto f
}
if 2147483636<=uint32(H){goto M
}
q=H<<1
if b==0{goto N
}
cP=int32(*_u8(a,uint32(b)+4))
if cP&64!=0{goto q
}
cQ= *_i32(a,uint32(b))
if cQ!=1{goto q
}
I=Fn11479(m,b,1,q,24)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if I==0{goto r
}
*_i64(a,uint32(I)+8)=0
*_i32(a,uint32(I)+16)=q
cS= *_i32(a,uint32(I)+4)
*_i32(a,uint32(I)+4)=cS& -513
h=I
Y=q
f:ay=l2+aV-aU
if 0<ay{goto O
}
a8=S
P:az=h+a8+20
if a7&1==0{goto Q
}
cX= *_i32(a,uint32(l4)+16)
bQ=cX+1
if bQ!=0{goto R
}
S:cY= *_i32(a,uint32(l4)+16)
bZ=cY
T:D=bv-1
aj=bZ+a8
e= *_i32(a,uint32(t)+4)
c7= *_i32(a,uint32(t))
if e!=c7{goto U
}
b0=l2+e
c8= *_i32(a,uint32(l0))
c9= *(*int32)(unsafe.Add(a,_consts[15]))
aF=Fn675(m,c8,l2,l3,e,-1073741816,d,c9)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
b1=0
if D!=0{goto V
}
b2=b1
W:if b2!=0{bv=D
bw=e
b=h
R=aF
S=aj
aT=Y
aU=b0
goto F
}
if D!=0{goto X
}
b3=0
Y:if b3!=0{E=h
aP=aF
O=d
P=c
Q=g
goto g
}
if uint32(l3)<=uint32(e){x=l1
bh=l3
bi=e
f=h
aN=aj
ao=d
bj=b0
ap=c
aq=g
goto h
}
db=int32(*_u8(a,uint32(l0)+22))
if db&8!=0{goto Z
}
b5=1
aa:b6=e+b5
ab:bf=l2+e
dd= *_i32(a,uint32(l0))
de= *(*int32)(unsafe.Add(a,_consts[15]))
aG=Fn675(m,dd,l2,l3,b6,1073741824,d,de)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if aG<0{aH=l1
aI=l3
bg=D
aJ=e
ak=h
aK=aG
aL=aj
al=d
aM=bf
am=c
an=g
goto i
}
if D==0{aH=l1
aI=l3
bg=D
aJ=e
ak=h
aK=aG
aL=aj
al=d
aM=bf
am=c
an=g
goto i
}
bn=D
bo=e
bp=h
aS=aG
bq=aj
br=Y
bs=bf
goto C
s:m.G0=ck+16
return cj
m:cp= *_i32(a,uint32(l0))
cq= *(*int32)(unsafe.Add(a,_consts[16]))
bm=Fn672(m,cp,cq)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if bm!=0{d=bm
goto B
}
*(*int32)(unsafe.Add(a,_consts[12]))=1
cj=0
ck=c
goto s
a:return 0
b:dw= *(*int32)(unsafe.Add(a,_consts[14]))
if dw!=i{goto ac
}
t: *(*uint8)(unsafe.Add(a,_consts[13]))=uint8(o)
cj=l
ck=n
goto s
u:Fn11415(m,cf)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
l=ce
i=cg
n=ch
o=ci
goto b
g:switch aP+53{case 0:goto ad
default:case 6:aQ=2
goto j
case 17:goto ae
}
if uint32(aP+23)<21{goto af
}
cc=1
ag:aQ=cc
j: *(*int32)(unsafe.Add(a,_consts[12]))=aQ
as=0
if E==as{l=as
i=O
n=P
o=Q
goto b
}
dt=int32(*_u8(a,uint32(E)+4))
if dt&64!=0{l=as
i=O
n=P
o=Q
goto b
}
du= *_i32(a,uint32(E))
cd=du-1
*_i32(a,uint32(E))=cd
if cd!=0{l=as
i=O
n=P
o=Q
goto b
}
ce=as
cf=E
cg=O
ch=P
ci=Q
goto u
h:if x==0{goto v
}
if f!=0{goto v
}
di=int32(*_u8(a,uint32(x)+4))
if di&64!=0{l=x
i=ao
n=ap
o=aq
goto b
}
dj= *_i32(a,uint32(x))
*_i32(a,uint32(x))=dj+1
l=x
i=ao
n=ap
o=aq
goto b
i:if aK== -1{x=aH
bh=aI
bi=aJ
f=ak
aN=aL
ao=al
bj=aM
ap=am
aq=an
goto h
}
if bg!=0{E=ak
aP=aK
O=al
P=am
Q=an
goto g
}
x=aH
bh=aI
bi=aJ
f=ak
aN=aL
ao=al
bj=aM
ap=am
aq=an
goto h
n:aH=l1
aI=l3
bg=l5
aJ=s
ak=s
aK=aR
aL=s
al=d
aM=l2
am=c
an=g
goto i
d:E=0
aP=R
O=d
P=c
Q=g
goto g
ah:Fn11415(m,b)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto d
M: *_i32(a,uint32(c)+8)=24
*_i32(a,uint32(c)+4)=H
*_i32(a,uint32(c))=2
Fn13872(m,1,9513995,c)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
D:bt=0
Fn10898(m,bt,8,8575773,bt)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
bu=bl
goto E
G: *(*int32)(unsafe.Add(a,_consts[12]))=1
T=0
if b==T{l=T
i=d
n=c
o=g
goto b
}
cy=int32(*_u8(a,uint32(b)+4))
if cy&64!=0{l=T
i=d
n=c
o=g
goto b
}
cz= *_i32(a,uint32(b))
by=cz-1
*_i32(a,uint32(b))=by
if by==0{ce=T
cf=b
cg=d
ch=c
ci=g
goto u
}
l=T
i=d
n=c
o=g
goto b
H:cA= *_i32(a,uint32(l6))
*_i32(a,uint32(l6))=cA+1
cB= *_i32(a,uint32(t))
aV=cB
goto I
J:H=bz
a7=1
goto p
o:if bA&255==92{goto ai
}
v=0
bC=int32(*_u8(a,uint32(j)+1))
if bC==v{goto aj
}
bD=base.B2i32(F!=36)|base.B2i32(bC!=123)
if bD!=0{goto ak
}
V=j+1
al:cC=int32(*_u8(a,uint32(V)+1))
aX=(cC-48)&255
if 9<uint32(aX){goto am
}
cD=int32(*_u8(a,uint32(V)+2))
au=cD-48
cE=base.B2i32(uint32(au&255)<10)
if uint32(au&255)<10{goto an
}
av=V+2
ao:if bD!=0{goto ap
}
cF=int32(*_u8(a,uint32(av)))
if cF!=125{bJ=j
bK=u
goto w
}
aY=av+1
aq:if uint32(au&255)<10{goto ar
}
aZ=aX
as:if aZ<R{goto at
}
a0=u
au:if uint32(aY)<uint32(U){goto av
}
bI=a0
aw:H=bI
a7=v
goto p
ai:bL=j
bM=0
a5=u
a6=0
goto L
aj:z=j
A=F
B=u
C=v
goto c
ak:V=j
goto al
am:z=j
A=F
B=u
C=v
goto c
an:av=V+3
goto ao
w:z=bJ
A=36
B=bK
C=v
goto c
ap:aY=av
goto aq
ar:aZ=au+aX*10
goto as
at:bE=t+aZ<<3
cG= *_i32(a,uint32(bE+4))
cH= *_i32(a,uint32(bE))
a0=cG+u-cH
goto au
av:p=aY
y=a0
ax:G=int32(*_u8(a,uint32(p)))
if base.B2i32(G!=92)&base.B2i32(G!=36)!=0{z=p
A=G
B=y
C=v
goto c
}
bF=int32(*_u8(a,uint32(p)+1))
if bF==0{z=p
A=G
B=y
C=v
goto c
}
bG=base.B2i32(G!=36)|base.B2i32(bF!=123)
if bG!=0{goto ay
}
W=p+1
az:cI=int32(*_u8(a,uint32(W)+1))
a1=(cI-48)&255
if 9<uint32(a1){z=p
A=G
B=y
C=v
goto c
}
cJ=int32(*_u8(a,uint32(W)+2))
aw=cJ-48
cK=base.B2i32(uint32(aw&255)<10)
if uint32(aw&255)<10{goto aA
}
ax=W+2
aB:if bG!=0{goto aC
}
cL=int32(*_u8(a,uint32(ax)))
if cL!=125{bJ=p
bK=y
goto w
}
a2=ax+1
aD:if uint32(aw&255)<10{goto aE
}
a3=a1
aF:if a3<R{goto aG
}
a4=y
aH:if uint32(a2)<uint32(U){p=a2
y=a4
goto ax
}
bI=a4
goto aw
ay:W=p
goto az
aA:ax=W+3
goto aB
aC:a2=ax
goto aD
aE:a3=aw+a1*10
goto aF
aG:bH=t+a3<<3
cM= *_i32(a,uint32(bH+4))
cN= *_i32(a,uint32(bH))
a4=cM+y-cN
goto aH
Q:if aW==0{aE=az
goto x
}
Z=at
r=az
a9=0
aI:aa=int32(*_u8(a,uint32(Z)))
if aa==92{goto y
}
if aa==36{goto y
}
K=Z
ag=aa
e: *_u8(a,uint32(r))=uint8(ag)
bY=1
c5=int32(*_u8(a,uint32(K)))
ah=K+bY
ai=r+bY
aD=c5
k:if uint32(ah)<uint32(U){Z=ah
r=ai
a9=aD
goto aI
}
aE=ai
x:c6=0
*_u8(a,uint32(aE))=uint8(c6)
bZ=aE-az
goto T
r:bR= *_i32(a,uint32(b)+4)
if bR&64!=0{goto d
}
cZ= *_i32(a,uint32(b))
bS=cZ-1
*_i32(a,uint32(b))=bS
if bS!=0{goto d
}
if bR&128==0{goto ah
}
Fn38023(m,b)
a=m.M
goto d
N:X=Fn11474(m,(q+28)&-8)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if X==0{goto d
}
*_i32(a,uint32(X)+16)=q
*_i64(a,uint32(X)+8)=0
*_i64(a,uint32(X))=94489280513
h=X
Y=q
goto f
q:J=Fn11474(m,(q+28)&-8)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if J==0{goto r
}
*_i32(a,uint32(J)+16)=q
*_i64(a,uint32(J))=94489280513
*_i64(a,uint32(J)+8)=0
cU= *_i32(a,uint32(b)+16)
bO=cU+1
if bO!=0{goto aJ
}
aK:cV=int32(*_u8(a,uint32(b)+4))
if cV&64==0{goto aL
}
aM:h=J
Y=q
goto f
aJ:bP=20
base.MemoryCopy(m,J+bP,b+bP,bO)
goto aK
aL:cW= *_i32(a,uint32(b))
*_i32(a,uint32(b))=cW-1
goto aM
O:if ay!=0{goto aN
}
aO:a8=ay+S
goto P
aN:base.MemoryCopy(m,h+S+20,aU,ay)
goto aO
R:base.MemoryCopy(m,az,at,bQ)
goto S
y:if a9!=92{goto aP
}
bT=1
*_u8(a,uint32(r-bT))=uint8(aa)
ab=Z+bT
if uint32(U)<=uint32(ab){aE=r
goto x
}
bU=0
ac=int32(*_u8(a,uint32(ab)))
if ac==92{w=ab
ad=ac
ae=bU
goto z
}
if ac!=36{K=ab
ag=ac
goto e
}
w=ab
ad=ac
ae=bU
z:bV=int32(*_u8(a,uint32(w)+1))
if bV==0{K=w
ag=ad
goto e
}
bW=base.B2i32(ad!=36)|base.B2i32(bV!=123)
if bW!=0{goto aQ
}
af=w+1
aR:c0=int32(*_u8(a,uint32(af)+1))
ba=(c0-48)&255
if 9<uint32(ba){K=w
ag=ad
goto e
}
c1=int32(*_u8(a,uint32(af)+2))
aA=c1-48
c2=base.B2i32(uint32(aA&255)<10)
if uint32(aA&255)<10{goto aS
}
aB=af+2
aT:if bW==0{goto aU
}
aC=aB
aV:if uint32(aA&255)<10{goto aW
}
bb=ba
aX:if R<=bb{ah=aC
ai=r
aD=ae
goto k
}
bX=t+bb<<3
bc= *_i32(a,uint32(bX))
if bc== -1{ah=aC
ai=r
aD=ae
goto k
}
c4= *_i32(a,uint32(bX+4))
bd=c4-bc
if bd!=0{goto aY
}
aZ:ah=aC
ai=bd+r
aD=ae
goto k
aP:w=Z
ad=aa
ae=a9
goto z
aQ:af=w
goto aR
aS:aB=af+3
goto aT
aU:c3=int32(*_u8(a,uint32(aB)))
if c3!=125{K=w
ag=36
goto e
}
aC=aB+1
goto aV
aW:bb=aA+ba*10
goto aX
aY:base.MemoryCopy(m,r,l2+bc,bd)
goto aZ
U:b6=e
goto ab
V:b2=base.B2i32(b1<=aF)
goto W
X:b3=base.B2i32(aF!= -1)
goto Y
Z:be=0
a0:b4=be+1
dc=int32(*_i8(a,uint32(e+(l2+1)+be)))
if dc< -64{be=b4
goto a0
}
b5=b4
goto aa
v:bk=bh-bi
k=bk+aN
if f!=0{goto a1
}
aO=Fn11462(m,(k+28)&-8)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
*_i32(a,uint32(aO)+16)=k
*_i64(a,uint32(aO)+8)=0
*_i64(a,uint32(aO))=94489280513
N=aO
l:cb=N+20
if bk!=0{goto a2
}
a3: *_i32(a,uint32(N)+16)=k
ds=0
*_u8(a,uint32(k+cb))=uint8(ds)
l=N
i=ao
n=ap
o=aq
goto b
a1:dk=int32(*_u8(a,uint32(f)+4))
if dk&64!=0{goto A
}
dl= *_i32(a,uint32(f))
if dl!=1{goto A
}
ar=Fn11467(m,f,1,k,24)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
*_i64(a,uint32(ar)+8)=0
*_i32(a,uint32(ar)+16)=k
dn= *_i32(a,uint32(ar)+4)
*_i32(a,uint32(ar)+4)=dn& -513
N=ar
goto l
A:L=Fn11462(m,(k+28)&-8)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
*_i32(a,uint32(L)+16)=k
*_i64(a,uint32(L))=94489280513
*_i64(a,uint32(L)+8)=0
b7= *_i32(a,uint32(f)+16)
if uint32(k)<uint32(b7){goto a4
}
b8=b7
a5:b9=b8+1
if b9!=0{goto a6
}
a7:dp=int32(*_u8(a,uint32(f)+4))
if dp&64!=0{N=L
goto l
}
dq= *_i32(a,uint32(f))
*_i32(a,uint32(f))=dq-1
N=L
goto l
a4:b8=k
goto a5
a6:ca=20
base.MemoryCopy(m,L+ca,f+ca,b9)
goto a7
a2:base.MemoryCopy(m,cb+aN,bj,bk)
goto a3
ae:aQ=5
goto j
ad:aQ=3
goto j
af:cc=4
goto ag
ac:Fn673(m,i)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto t
goto t
}
func Fn2488(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,dc,dd,de,e,df,dg,dh,di,dj,dk,ag,dl,u,dm,dn int32
var do,dp,ah,a4,bD,bE,bF,bG,bH,bI,z,dq,p,bJ,dr,ds int32
var dt,du,ai,dv,dw,v,bK,dx,dy,dz,q,w,bL,dA,dB,dC int32
var dD,aj,dE,a5,A,dF,dG,dH,dI,dJ,g,dK,bM,dL,bN,bO int32
var dM,a6,dN,dO,bP,bQ,dP,ak,dQ,bR,bS,dR,dS,I,dT,dU int32
var c,dV,b,al,am,an,J,bT,bU,dW,ao,ap,dX,bV,O,dY int32
var dZ,bW,d0,d1,P,d2,aq,d3,ar,as,d4,bX,Q,d5,d6,bY int32
var d7,d8,R,d9,bZ,at,ea,au,av,eb,b0,S,ec,ed,b1,ee int32
var ef,T,eg,b2,a7,eh,b3,aw,B,a8,ax,ay,az,a9,ba,b4 int32
var b5,bb,b6,aA,ei,ej,bc,ek,U,bd,b7,b8,be,K,bf,V int32
var b9,bg,ca,cb,aB,aC,cc,cd,el,em,en,ce,L,cf,eo,cg int32
var bh,ch,ci,d,ep,cj,aD,W,j,bi,ck,X,aE,C,x,eq int32
var aF,er,cl,aG,es,et,cm,eu,Y,cn,ev,ew,ex,ey,ez,aH int32
var eA,co,aI,eB,eC,cp,eD,Z,eE,r,eF,eG,cq,aJ,eH,eI int32
var cr,eJ,aa,eK,eL,eM,eN,eO,eP,y,bj,cs,eQ,eR,aK,aL int32
var eS,ct,ab,eT,eU,cu,eV,eW,h,D,l,cv,bk,cw,cx,eX int32
var eY,aM,cy,eZ,cz,e0,e1,e2,aN,e3,e4,cA,bl,e5,cB,e6 int32
var bm,e7,e8,aO,aP,e9,cC,ac,fa,fb,cD,fc,fd,E,F,s int32
var fe,cE,ff,fg,fh,aQ,fi,fj,cF,bn,fk,cG,fl,bo,fm,fn int32
var aR,aS,fo,cH,ad,fp,fq,cI,fr,fs,i,G,n,cJ,bp,cK int32
var cL,ft,fu,aT,cM,fv,cN,fw,fx,fy,aU,fz,fA,cO,bq,fB int32
var cP,fC,br,fD,fE,cQ,aV,bs,aW,aX,aY,bt,bu,cR,cS,bv int32
var cT,aZ,fF,fG,bw,fH,ae,bx,cU,cV,by,N,bz,af,cW,bA int32
var cX,cY,a0,a1,cZ,c0,fI,H,c1,t,fJ,c2,fK,fL,fM,a2 int32
var fN,fO,c3,bB,fP,c4,fQ,bC,fR,c5,c6,fS,c7,a3,fT,fU int32
var fV,fW,fX,f,c8,fY,c9,k,fZ,f0,f1,f2,f3,f4 int32
var da,f5,f6,db,f7,f8,f9,ga,gb,gc,gd,ge,gf,gg,gh,gi int64
var gj,gk,gl,gm,gn int64
_,_=dx,f0
o=0
dc=m.G0
dd=m.G4
if dc-dd<65536{goto Q
}
de=m.G0
e=de-80
m.G0=e
da= -1
*_i64(a,uint32(e)+64)=da
*_i64(a,uint32(e)+56)=da
df= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e+16))=e+56
*_i32(a,uint32(e)+52)=0
dg= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(e)+4)=dg
*_i32(a,uint32(e)+12)=e- -64
*_i32(a,uint32(e)+8)=e+52
*_i32(a,uint32(e))=e+76
dh=Fn11538(m,df,8796877,e)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh== -1{goto v
}
dj= *_i32(a,uint32(e)+76)
dk= *_i32(a,uint32(dj))
ag= *_i32(a,uint32(dk-8))
dl= *_i32(a,uint32(e)+52)
u=Fn2485(m,dl)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if u==0{goto R
}
f5= *_i64(a,uint32(e)+64)
if uint64(f5-10)<=18446744073709551604{goto S
}
ah=e+32
if ah!=0{goto T
}
U:f6= *_i64(a,uint32(e)+64)
*_u32(a,uint32(e)+36)=uint32(f6)
db= *_i64(a,uint32(e)+56)
if db<0{goto V
}
a4=base.I32_wrap_i64(db)
bD=3
if a4&16!=0{goto W
}
bE=1
X:bF=int32(uint32(a4)>>(uint(bD)%32))&28|bE
if a4&-249!=0{goto Y
}
bG=bF
Z:bH=bG
aa: *_i32(a,uint32(e)+40)=bH
bI=32
z=e+bI
dq=m.G0
p=dq-bI
m.G0=p
bJ=0
*_i32(a,uint32(p)+8)=bJ
if ag==bJ{goto e
}
if u==0{goto e
}
if z==0{goto ab
}
dr= *_i32(a,uint32(z))
if uint32(dr)<20{ai=9757203
goto w
}
ds= *_i32(a,uint32(z)+4)
if uint32(ds-10)<4294967285{ai=9793001
goto w
}
dt= *_i32(a,uint32(z)+8)
if 31<uint32(dt){ai=9754783
goto w
}
du= *_i32(a,uint32(z)+12)
if uint32(du)<5{goto ac
}
ai=9722930
w:Fn2708(m,ai,0)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
e:m.G0=p+32
f3= *_i32(a,uint32(u)+24)
m.T0[f3].(func(*base.Module,int32))(m,u)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
v:m.G0=e+80
return
Q:base.Wasm_trap_unreachable()
for{}
a:return
R: *_i32(a,uint32(l1)+8)=2
goto v
S:Fn11511(m,3,9365136,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do= *_i32(a,uint32(u)+24)
m.T0[do].(func(*base.Module,int32))(m,u)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto v
T: *_i64(a,uint32(ah)+8)=0
*_i64(a,uint32(ah))= -4294967276
*_i32(a,uint32(ah)+16)=0
goto U
V:bH=1
goto aa
W:bE=bD
goto X
Y:bG=bF| -2147483648
goto Z
E:if bK!=0{goto ad
}
dz=m.G0
q=dz-32
m.G0=q
w=p+8
if w==0{k=o
goto c
}
bL=0
*_i32(a,uint32(w))=bL
if ag==bL{k=o
goto c
}
if v==0{goto ae
}
dA= *_i32(a,uint32(v))
if uint32(dA)<20{aj=9757203
goto x
}
dB= *_i32(a,uint32(v)+4)
if uint32(dB-10)<4294967285{aj=9793001
goto x
}
dC= *_i32(a,uint32(v)+8)
if 31<uint32(dC){aj=9754783
goto x
}
dD= *_i32(a,uint32(v)+12)
if uint32(dD)<5{a5=v
goto F
}
aj=9722930
x:Fn2708(m,aj,0)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
k=o
c:m.G0=q+32
if k==0{goto e
}
fZ= *_i32(a,uint32(p)+8)
f0=Fn2654(m,k,fZ,u)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
Fn11415(m,k)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
goto e
ab: *_i64(a,uint32(p)+20)=0
*_i64(a,uint32(p)+12)= -4294967276
*_i32(a,uint32(p)+28)=0
v=p+12
bK=1
goto E
ac:dw= *_i32(a,uint32(z)+16)
v=z
bK=base.B2i32(dw==0)
goto E
ad:dx=Fn2682(m,ag,u,v)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto e
F:A=Fn2629(m,2048,0,1)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if A==0{k=o
goto c
}
dG=Fn2682(m,ag,A,a5)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if dG!=0{goto af
}
g= *_i32(a,uint32(A)+32)
dK= *_i32(a,uint32(g)+12)
if dK!=0{goto ag
}
bR=0
*_i32(a,uint32(w))=bR
bS= *_i32(a,uint32(g))
if bS==bR{I=o
goto y
}
dR= *_i32(a,uint32(g)+20)
if dR==0{I=o
goto y
}
Fn11415(m,bS)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
I=o
y: *_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
*_i32(a,uint32(q)+8)=I
dT= *_i32(a,uint32(A)+24)
m.T0[dT].(func(*base.Module,int32))(m,A)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if I==0{k=o
goto c
}
c= *_i32(a,uint32(a5)+16)
if c==0{k=I
goto c
}
dV=m.G0
b=dV-32
m.G0=b
al= -6
am=q+8
if am==0{f=al
goto b
}
if w==0{f=al
goto b
}
an= *_i32(a,uint32(am))
if an==0{f=al
goto b
}
J= *_i32(a,uint32(w))
if J<0{f=al
goto b
}
bT=0
if c==bT{f=bT
goto b
}
bU= -1
if uint32(J)<8{f=bU
goto b
}
f7= *_i64(a,uint32(an))
if f7!=727905341920923785{f=bU
goto b
}
dW=8866466
ao=b+28
ap=0
if ao!=0{goto ah
}
ai:if c==0{P=ap
goto g
}
dX=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
if dX==0{P=ap
goto g
}
bV= *_i32(a,uint32(c))
if bV==0{P=ap
goto g
}
O=bV
aj:dY= *_i32(a,uint32(O))
dZ=Fn37990(m,dY,dW)
a=m.M
if dZ!=0{goto ak
}
if ao!=0{goto al
}
am:d1= *_i32(a,uint32(O)+4)
P=d1
g:d2= *_i32(a,uint32(b)+28)
if P!=0{goto an
}
aq=0
ao:d3=9116821
ar=b+28
as=0
if ar!=0{goto ap
}
aq:if c==0{R=as
goto h
}
d4=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
if d4==0{R=as
goto h
}
bX= *_i32(a,uint32(c))
if bX==0{R=as
goto h
}
Q=bX
ar:d5= *_i32(a,uint32(Q))
d6=Fn37990(m,d5,d3)
a=m.M
if d6!=0{goto as
}
if ar!=0{goto at
}
au:d8= *_i32(a,uint32(Q)+4)
R=d8
h:if R!=0{goto av
}
at=aq
aw:ea=8690355
au=b+28
av=0
if au!=0{goto ax
}
ay:if c==0{T=av
goto i
}
eb=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if eb==0{T=av
goto i
}
b0= *_i32(a,uint32(c))
if b0==0{T=av
goto i
}
S=b0
az:ec= *_i32(a,uint32(S))
ed=Fn37990(m,ec,ea)
a=m.M
if ed!=0{goto aA
}
if au!=0{goto aB
}
aC:ef= *_i32(a,uint32(S)+4)
T=ef
i:if T!=0{goto aD
}
a7=at
aE:if c==0{goto aF
}
eh= *_i32(a,uint32(c)+4)
b3=eh
aG:if b3!=0{goto aH
}
bh=a7
aI:ch= -4
if uint32(J^-1)<uint32(bh){f=ch
goto b
}
ci=bh+J
if ci<0{f=ch
goto b
}
d=Fn11474(m,ci)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if d==0{goto aJ
}
f8= *_i64(a,uint32(an))
*_i64(a,uint32(d))=f8
cj=8
*_i32(a,uint32(b)+24)=cj
aD=0
W=cj
aK:if uint32(J)<uint32(W+12){goto G
}
j=W+an
bi= *_i32(a,uint32(j))
ck=8
X=int32(uint32((bi^base.I32_rotr(bi,int32(16)))&-16711936)>>(uint(ck)%32))^base.I32_rotr(bi,ck)
if uint32(J-12-W)<uint32(X){goto G
}
aE=X+12
C=j+4
x=j+8
eq=8866466
aF=0
if c==0{Y=aF
goto j
}
er=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
if er==0{Y=aF
goto j
}
cl= *_i32(a,uint32(c))
if cl==0{Y=aF
goto j
}
aG=cl
aL:es= *_i32(a,uint32(aG))
et=Fn37990(m,es,eq)
a=m.M
if et!=0{goto aM
}
eu= *_i32(a,uint32(aG)+4)
Y=eu
j:if Y==0{goto f
}
cn=1
ev= *_i32(a,uint32(C))
if ev==1716082789{y=cn
goto d
}
if uint32(X)<22{goto f
}
ew= *_i32(a,uint32(C))
if ew!=1951945850{goto f
}
f9= *_i64(a,uint32(x))
ga= *_i64(a,uint32(j+16))
gb=int64(*_u8(a,uint32(j+24)))
if f9^7381244140190130514|(ga^7309475734889000041)|(gb^32)!=0{goto f
}
ex= *_i32(a,uint32(x)+17)
if ex!=1718188133{goto f
}
ey=int32(*_u8(a,uint32(x)+21))
if ey==0{y=cn
goto d
}
f:ez=9116821
aH=0
if c==0{Z=aH
goto k
}
eA=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
if eA==0{Z=aH
goto k
}
co= *_i32(a,uint32(c))
if co==0{Z=aH
goto k
}
aI=co
aN:eB= *_i32(a,uint32(aI))
eC=Fn37990(m,eB,ez)
a=m.M
if eC!=0{goto aO
}
eD= *_i32(a,uint32(aI)+4)
Z=eD
k:if Z==0{goto H
}
eE= *_i32(a,uint32(C))
if eE!=1346585449{goto H
}
bj=1
I:if bj==0{goto aP
}
aQ:eQ= *_i32(a,uint32(C))
if eQ!=1380206665{a3=aD
goto l
}
if aD!=0{a3=aD
goto l
}
eR=8866466
aK=b+28
aL=0
if aK!=0{goto aR
}
aS:if c==0{h=aL
goto m
}
eS=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
if eS==0{h=aL
goto m
}
ct= *_i32(a,uint32(c))
if ct==0{h=aL
goto m
}
ab=ct
aT:eT= *_i32(a,uint32(ab))
eU=Fn37990(m,eT,eR)
a=m.M
if eU!=0{goto aU
}
if aK!=0{goto aV
}
aW:eW= *_i32(a,uint32(ab)+4)
h=eW
m:if h==0{goto J
}
D=b+24
l= *_i32(a,uint32(b)+28)
cv=8866466
bk=0
cw=Fn37997(m,cv)
a=m.M
cx=cw+17
if uint32(l)<=uint32(cx){aM=bk
goto z
}
gi= *_i64(a,uint32(h))
gj= *_i64(a,uint32(h+8))
gk=int64(*_u8(a,uint32(h+16)))
if gi^7381244140190130514|(gj^7309475734889000041)|(gk^32)!=0{aM=bk
goto z
}
eX=Fn37983(m,h+17,cv,cw)
a=m.M
if eX!=0{aM=bk
goto z
}
eY=int32(*_u8(a,uint32(h+cx)))
aM=base.B2i32(eY==0)
z:if aM!=0{goto aX
}
cy=8868640
aY:if h==0{goto aZ
}
eZ= *_i32(a,uint32(D))
cz=8
*_i32(a,uint32(d+eZ))=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(cz)%32))^base.I32_rotr(l,cz)
e0= *_i32(a,uint32(D))
e1= *_i32(a,uint32(cy))
*_i32(a,uint32(d+e0)+4)=e1
if l==0{goto K
}
if l==0{goto K
}
e2= *_i32(a,uint32(D))
base.MemoryCopy(m,d+e2+8,h,l)
K:aN=0
e3=Fn14991(m,aN,aN,aN)
a=m.M
e4= *_i32(a,uint32(D))
cA=4
bl=Fn14991(m,e3,d+e4+cA,l+cA)
a=m.M
e5= *_i32(a,uint32(D))
cB=8
*_i32(a,uint32(d+e5+l)+8)=int32(uint32((bl^base.I32_rotr(bl,int32(16)))&-16711936)>>(uint(cB)%32))^base.I32_rotr(bl,cB)
e6= *_i32(a,uint32(D))
*_i32(a,uint32(D))=l+e6+12
bm=aN
a0:if bm==0{goto J
}
Fn11415(m,d)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
f=bm
b:m.G0=b+32
c8= *_i32(a,uint32(q)+8)
if f==0{k=c8
goto c
}
Fn11415(m,c8)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
c9=0
*_i32(a,uint32(w))=c9
k=c9
goto c
ae: *_i64(a,uint32(q)+20)=0
*_i64(a,uint32(q)+12)= -4294967276
*_i32(a,uint32(q)+28)=0
a5=q+12
goto F
af:dI= *_i32(a,uint32(A)+24)
m.T0[dI].(func(*base.Module,int32))(m,A)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
k=o
goto c
ag:bM= *_i32(a,uint32(g))
dL= *_i32(a,uint32(g)+20)
if dL==0{ak=bM
goto A
}
bN= *_i32(a,uint32(g)+4)
bO=Fn11479(m,bM,1,bN,0)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if bO!=0{ak=bO
goto A
}
a6=Fn11474(m,bN)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if a6==0{goto a1
}
bP= *_i32(a,uint32(g))
bQ= *_i32(a,uint32(g)+4)
if bQ!=0{goto a2
}
a3:Fn11415(m,bP)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
ak=a6
A:dQ= *_i32(a,uint32(g)+4)
*_i32(a,uint32(w))=dQ
I=ak
goto y
a1: *_i32(a,uint32(g)+12)=0
dO= *_i32(a,uint32(g))
ak=dO
goto A
a2:base.MemoryCopy(m,a6,bP,bQ)
goto a3
ah: *_i32(a,uint32(ao))=0
goto ai
ak:bW= *_i32(a,uint32(O)+12)
if bW!=0{O=bW
goto aj
}
P=ap
goto g
al:d0= *_i32(a,uint32(O)+8)
*_i32(a,uint32(ao))=d0
goto am
an:aq=d2+12
goto ao
ap: *_i32(a,uint32(ar))=0
goto aq
as:bY= *_i32(a,uint32(Q)+12)
if bY!=0{Q=bY
goto ar
}
R=as
goto h
at:d7= *_i32(a,uint32(Q)+8)
*_i32(a,uint32(ar))=d7
goto au
av:d9= *_i32(a,uint32(b)+28)
bZ=d9+12
if!(uint32(aq^-1)<uint32(bZ)){at=bZ+aq
goto aw
}
f= -4
goto b
ax: *_i32(a,uint32(au))=0
goto ay
aA:b1= *_i32(a,uint32(S)+12)
if b1!=0{S=b1
goto az
}
T=av
goto i
aB:ee= *_i32(a,uint32(S)+8)
*_i32(a,uint32(au))=ee
goto aC
aD:eg= *_i32(a,uint32(b)+28)
b2=eg+12
if!(uint32(at^-1)<uint32(b2)){a7=b2+at
goto aE
}
f= -4
goto b
a4:f= -4
goto b
aF:b3=0
goto aG
aH:aw=0
B=a7
a5:a8=0
*_i32(a,uint32(b)+24)=a8
*_i32(a,uint32(b)+20)=a8
*_i32(a,uint32(b)+16)=a8
ax=b+24
ay=b+20
az=b+16
if ax!=0{goto a6
}
a7:if ay!=0{goto a8
}
a9:if az!=0{goto ba
}
bb:a9= -6
if c==0{U=a9
goto n
}
ba= *_i32(a,uint32(c))
if ba==0{U=a9
goto n
}
if aw!=0{goto bc
}
aA=ba
bd:if ax!=0{goto be
}
bf:if ay!=0{goto bg
}
bh:bc=0
if az==bc{U=bc
goto n
}
ek= *_i32(a,uint32(aA)+8)
*_i32(a,uint32(az))=ek
U=bc
n:if U!=0{L=B
goto o
}
bd= *_i32(a,uint32(b)+24)
if bd==0{L=B
goto o
}
b7=9360599
b8=int32(*_u8(a,uint32(bd)))
if b8==0{goto bi
}
be=bd+1
K=b7
bf=8
V=b8
bj:b9=int32(*_u8(a,uint32(K)))
if V!=b9{aB=K
aC=V
goto B
}
if b9==0{aB=K
aC=V
goto B
}
if bf==0{aB=K
aC=V
goto B
}
bg=1
ca=K+bg
cb=int32(*_u8(a,uint32(be)))
if cb!=0{be=be+bg
K=ca
bf=bf-bg
V=cb
goto bj
}
aB=ca
aC=0
B:cc=aB
cd=aC
bk:el=int32(*_u8(a,uint32(cc)))
if cd-el!=0{L=B
goto o
}
em= *_i32(a,uint32(b)+20)
if em==0{L=B
goto o
}
en= *_i32(a,uint32(b)+16)
ce=en+12
if uint32(B^-1)<uint32(ce){goto a4
}
L=B+ce
o:cf=aw+1
if c==0{goto bl
}
eo= *_i32(a,uint32(c)+4)
cg=eo
bm:if uint32(cf)<uint32(cg){aw=cf
B=L
goto a5
}
bh=L
goto aI
a6: *_i32(a,uint32(ax))=0
goto a7
a8: *_i32(a,uint32(ay))=0
goto a9
ba: *_i32(a,uint32(az))=0
goto bb
bc:b4=ba
b5=aw
bn:bb= *_i32(a,uint32(b4)+12)
if bb==0{U=a9
goto n
}
b6=b5-1
if b6!=0{b4=bb
b5=b6
goto bn
}
aA=bb
goto bd
be:ei= *_i32(a,uint32(aA))
*_i32(a,uint32(ax))=ei
goto bf
bg:ej= *_i32(a,uint32(aA)+4)
*_i32(a,uint32(ay))=ej
goto bh
bi:cc=b7
cd=0
goto bk
bl:cg=0
goto bm
aJ:f= -3
goto b
G:Fn11415(m,d)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
f= -2
goto b
bo:fU= *_i32(a,uint32(am))
Fn11415(m,fU)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
*_i32(a,uint32(am))=d
fW= *_i32(a,uint32(b)+24)
*_i32(a,uint32(w))=fW
f=0
goto b
d:bj=y
goto I
aM:cm= *_i32(a,uint32(aG)+12)
if cm!=0{aG=cm
goto aL
}
Y=aF
goto j
H:r=0
eF=8690355
if c==0{aa=r
goto p
}
eG=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if eG==0{aa=r
goto p
}
cq= *_i32(a,uint32(c))
if cq==0{aa=r
goto p
}
aJ=cq
bp:eH= *_i32(a,uint32(aJ))
eI=Fn37990(m,eH,eF)
a=m.M
if eI!=0{goto bq
}
eJ= *_i32(a,uint32(aJ)+4)
aa=eJ
p:if aa==0{y=r
goto d
}
if uint32(X)<18{goto q
}
eK= *_i32(a,uint32(C))
if eK!=1951945833{goto q
}
gc= *_i64(a,uint32(x))
gd= *_i64(a,uint32(j+16))
ge=int64(*_u8(a,uint32(j+24)))
if gc^3345452570176671064|(gd^7888105760317465697)|(ge^112)!=0{goto q
}
eL=int32(*_u8(a,uint32(x)+17))
if eL!=0{goto q
}
bj=1
goto I
aO:cp= *_i32(a,uint32(aI)+12)
if cp!=0{aI=cp
goto aN
}
Z=aH
goto k
bq:cr= *_i32(a,uint32(aJ)+12)
if cr!=0{aJ=cr
goto bp
}
aa=r
goto p
q:if uint32(X)<21{y=r
goto d
}
eM= *_i32(a,uint32(C))
if eM!=1951945850{y=r
goto d
}
gf= *_i64(a,uint32(x))
gg= *_i64(a,uint32(j+16))
gh=int64(*_u8(a,uint32(j+24)))
if gf^7381244140190130514|(gg^7309475734889000041)|(gh^32)!=0{y=r
goto d
}
eN=int32(*_u16(a,uint32(x)+17))
eO=int32(*_u8(a,uint32(j+27)))
if eN^28024|(eO^112)!=0{y=r
goto d
}
eP=int32(*_u8(a,uint32(x)+20))
y=base.B2i32(eP==0)
goto d
aP:cs= *_i32(a,uint32(b)+24)
if aE!=0{goto br
}
bs: *_i32(a,uint32(b)+24)=cs+aE
goto aQ
br:base.MemoryCopy(m,d+cs,j,aE)
goto bs
l:fT= *_i32(a,uint32(C))
if fT!=1145980233{aD=a3
W=W+aE
goto aK
}
goto bo
J:e8=9116821
aO=b+28
aP=0
if aO!=0{goto bt
}
bu:if c==0{E=aP
goto r
}
e9=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
if e9==0{E=aP
goto r
}
cC= *_i32(a,uint32(c))
if cC==0{E=aP
goto r
}
ac=cC
bv:fa= *_i32(a,uint32(ac))
fb=Fn37990(m,fa,e8)
a=m.M
if fb!=0{goto bw
}
if aO!=0{goto bx
}
by:fd= *_i32(a,uint32(ac)+4)
E=fd
r:if E==0{goto L
}
F=b+24
s= *_i32(a,uint32(b)+28)
if E==0{goto bz
}
fe= *_i32(a,uint32(F))
cE=8
*_i32(a,uint32(d+fe))=int32(uint32((s^base.I32_rotr(s,int32(16)))&-16711936)>>(uint(cE)%32))^base.I32_rotr(s,cE)
ff= *_i32(a,uint32(F))
fg= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(d+ff)+4)=fg
if s==0{goto M
}
if s==0{goto M
}
fh= *_i32(a,uint32(F))
base.MemoryCopy(m,d+fh+8,E,s)
M:aQ=0
fi=Fn14991(m,aQ,aQ,aQ)
a=m.M
fj= *_i32(a,uint32(F))
cF=4
bn=Fn14991(m,fi,d+fj+cF,s+cF)
a=m.M
fk= *_i32(a,uint32(F))
cG=8
*_i32(a,uint32(d+fk+s)+8)=int32(uint32((bn^base.I32_rotr(bn,int32(16)))&-16711936)>>(uint(cG)%32))^base.I32_rotr(bn,cG)
fl= *_i32(a,uint32(F))
*_i32(a,uint32(F))=s+fl+12
bo=aQ
bA:if bo==0{goto L
}
Fn11415(m,d)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
f=bo
goto b
aR: *_i32(a,uint32(aK))=0
goto aS
aU:cu= *_i32(a,uint32(ab)+12)
if cu!=0{ab=cu
goto aT
}
h=aL
goto m
aV:eV= *_i32(a,uint32(ab)+8)
*_i32(a,uint32(aK))=eV
goto aW
aX:cy=8527364
goto aY
aZ:bm= -6
goto a0
L:fn=8690355
aR=b+28
aS=0
if aR!=0{goto bB
}
bC:if c==0{i=aS
goto s
}
fo=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if fo==0{i=aS
goto s
}
cH= *_i32(a,uint32(c))
if cH==0{i=aS
goto s
}
ad=cH
bD:fp= *_i32(a,uint32(ad))
fq=Fn37990(m,fp,fn)
a=m.M
if fq!=0{goto bE
}
if aR!=0{goto bF
}
bG:fs= *_i32(a,uint32(ad)+4)
i=fs
s:if i==0{goto N
}
G=b+24
n= *_i32(a,uint32(b)+28)
cJ=8690355
bp=0
cK=Fn37997(m,cJ)
a=m.M
cL=cK+17
if uint32(n)<=uint32(cL){aT=bp
goto C
}
gl= *_i64(a,uint32(i))
gm= *_i64(a,uint32(i+8))
gn=int64(*_u8(a,uint32(i+16)))
if gl^7381244140190130514|(gm^7309475734889000041)|(gn^32)!=0{aT=bp
goto C
}
ft=Fn37983(m,i+17,cJ,cK)
a=m.M
if ft!=0{aT=bp
goto C
}
fu=int32(*_u8(a,uint32(i+cL)))
aT=base.B2i32(fu==0)
C:if aT!=0{goto bH
}
cM=8527369
bI:if i==0{goto bJ
}
fv= *_i32(a,uint32(G))
cN=8
*_i32(a,uint32(d+fv))=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(cN)%32))^base.I32_rotr(n,cN)
fw= *_i32(a,uint32(G))
fx= *_i32(a,uint32(cM))
*_i32(a,uint32(d+fw)+4)=fx
if n==0{goto O
}
if n==0{goto O
}
fy= *_i32(a,uint32(G))
base.MemoryCopy(m,d+fy+8,i,n)
O:aU=0
fz=Fn14991(m,aU,aU,aU)
a=m.M
fA= *_i32(a,uint32(G))
cO=4
bq=Fn14991(m,fz,d+fA+cO,n+cO)
a=m.M
fB= *_i32(a,uint32(G))
cP=8
*_i32(a,uint32(d+fB+n)+8)=int32(uint32((bq^base.I32_rotr(bq,int32(16)))&-16711936)>>(uint(cP)%32))^base.I32_rotr(bq,cP)
fC= *_i32(a,uint32(G))
*_i32(a,uint32(G))=n+fC+12
br=aU
bK:if br==0{goto N
}
Fn11415(m,d)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
f=br
goto b
bt: *_i32(a,uint32(aO))=0
goto bu
bw:cD= *_i32(a,uint32(ac)+12)
if cD!=0{ac=cD
goto bv
}
E=aP
goto r
bx:fc= *_i32(a,uint32(ac)+8)
*_i32(a,uint32(aO))=fc
goto by
bz:bo= -6
goto bA
N:if c==0{goto bL
}
fE= *_i32(a,uint32(c)+4)
cQ=fE
bM:if cQ==0{goto bN
}
aV=0
bO:bs=0
*_i32(a,uint32(b)+20)=bs
*_i32(a,uint32(b)+16)=bs
*_i32(a,uint32(b)+12)=bs
aW=b+20
aX=b+16
aY=b+12
if aW!=0{goto bP
}
bQ:if aX!=0{goto bR
}
bS:if aY!=0{goto bT
}
bU:bt= -6
if c==0{ae=bt
goto t
}
bu= *_i32(a,uint32(c))
if bu==0{ae=bt
goto t
}
if aV!=0{goto bV
}
aZ=bu
bW:if aW!=0{goto bX
}
bY:if aX!=0{goto bZ
}
b0:bw=0
if aY==bw{ae=bw
goto t
}
fH= *_i32(a,uint32(aZ)+8)
*_i32(a,uint32(aY))=fH
ae=bw
t:if ae!=0{goto u
}
bx= *_i32(a,uint32(b)+20)
if bx==0{goto u
}
cU=9360599
cV=int32(*_u8(a,uint32(bx)))
if cV==0{goto b1
}
by=bx+1
N=cU
bz=8
af=cV
b2:cW=int32(*_u8(a,uint32(N)))
if af!=cW{a0=N
a1=af
goto D
}
if cW==0{a0=N
a1=af
goto D
}
if bz==0{a0=N
a1=af
goto D
}
bA=1
cX=N+bA
cY=int32(*_u8(a,uint32(by)))
if cY!=0{by=by+bA
N=cX
bz=bz-bA
af=cY
goto b2
}
a0=cX
a1=0
D:cZ=a0
c0=a1
b3:fI=int32(*_u8(a,uint32(cZ)))
if c0-fI!=0{goto u
}
H=b+24
c1= *_i32(a,uint32(b)+16)
t= *_i32(a,uint32(b)+12)
if c1==0{goto b4
}
fJ= *_i32(a,uint32(H))
c2=8
*_i32(a,uint32(d+fJ))=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(c2)%32))^base.I32_rotr(t,c2)
fK= *_i32(a,uint32(H))
fL= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(d+fK)+4)=fL
if t==0{goto P
}
if t==0{goto P
}
fM= *_i32(a,uint32(H))
base.MemoryCopy(m,d+fM+8,c1,t)
P:a2=0
fN=Fn14991(m,a2,a2,a2)
a=m.M
fO= *_i32(a,uint32(H))
c3=4
bB=Fn14991(m,fN,d+fO+c3,t+c3)
a=m.M
fP= *_i32(a,uint32(H))
c4=8
*_i32(a,uint32(d+fP+t)+8)=int32(uint32((bB^base.I32_rotr(bB,int32(16)))&-16711936)>>(uint(c4)%32))^base.I32_rotr(bB,c4)
fQ= *_i32(a,uint32(H))
*_i32(a,uint32(H))=t+fQ+12
bC=a2
b5:if bC==0{goto u
}
Fn11415(m,d)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
f=bC
goto b
bB: *_i32(a,uint32(aR))=0
goto bC
bE:cI= *_i32(a,uint32(ad)+12)
if cI!=0{ad=cI
goto bD
}
i=aS
goto s
bF:fr= *_i32(a,uint32(ad)+8)
*_i32(a,uint32(aR))=fr
goto bG
bH:cM=8527364
goto bI
bJ:br= -6
goto bK
bL:cQ=0
goto bM
bN:a3=1
goto l
b6:a3=c5
goto l
u:c5=1
c6=aV+c5
if c==0{goto b7
}
fS= *_i32(a,uint32(c)+4)
c7=fS
b8:if uint32(c6)<uint32(c7){aV=c6
goto bO
}
goto b6
bP: *_i32(a,uint32(aW))=0
goto bQ
bR: *_i32(a,uint32(aX))=0
goto bS
bT: *_i32(a,uint32(aY))=0
goto bU
bV:cR=bu
cS=aV
b9:bv= *_i32(a,uint32(cR)+12)
if bv==0{ae=bt
goto t
}
cT=cS-1
if cT!=0{cR=bv
cS=cT
goto b9
}
aZ=bv
goto bW
bX:fF= *_i32(a,uint32(aZ))
*_i32(a,uint32(aW))=fF
goto bY
bZ:fG= *_i32(a,uint32(aZ)+4)
*_i32(a,uint32(aX))=fG
goto b0
b1:cZ=cU
c0=0
goto b3
b4:bC= -6
goto b5
b7:c7=0
goto b8
}
func Fn2721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var a1,a2,a3,c,ak,al,am,an,a4,ao,a5,a6,ap,aq,ar,a7 int32
var a8,as,a9,ba,b,bb,g,bc,h,at,bd,v,be,bf,bg,bh int32
var bi,au,bj,bk,bl,bm,bn,i,bo,bp,w,av,bq,br,bs,bt int32
var x,bu,bv,bw,bx,by,aw,bz,bA,bB,bC,bD,e,bE,bF,F int32
var G,H,I,J,ax,bG,p,ay,j,l,y,z,q,bH,bI,bJ int32
var az,bK,aA,bL,aB,bM,aC,K,n,r,A,aD,L,s,aE,N int32
var bN,bO,bP,bQ,bR,bS,bT,bU,aF,bV,k,bW,t,u,aG,O int32
var B,C,P,o,D,Q,R,bX,bY,S,bZ,b0,T,aH,aI,aJ int32
var U,E,V,aK,aL,b1,b2,aM,aN,aO,W,X,aP,aQ,b3,b4 int32
var aR,aS,Y,Z,aT,aU,b5,b6,aV,aW,aa,ab,b7,ac,f,aX int32
var aY,aZ,b8,ad,a0,ae,d,b9,af,ag,ca,ah,cb,ai,cc,cd int32
var ce,aj,cf,cg,ch,ci,cj,ck int32
a1=m.G0
a2=m.G4
if a1-a2<65536{goto i
}
a3=m.G0
m.G0=a3-32
c=l3
b:switch c+7{case 0:goto j
default:case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
}
bP= *_i32(a,uint32(l0)+uint32(_consts[23]))
if l2<bP{goto a
}
bQ= *_i32(a,uint32(l0)+uint32(_consts[24]))
if bQ<l2{goto a
}
bR= *_i32(a,uint32(l0)+uint32(_consts[25]))
if l1<bR{goto a
}
bS= *_i32(a,uint32(l0)+uint32(_consts[26]))
if bS<l1{goto a
}
bT= *_i32(a,uint32(l0)+uint32(_consts[27]))
if bT!=0{goto o
}
ci= *_i32(a,uint32(l0))
cj= *_i32(a,uint32(ci+l2<<2))
*_u8(a,uint32(cj+l1))=uint8(c)
a:ck=m.G0
m.G0=ck+32
return
i:base.Wasm_trap_unreachable()
for{}
j:bO= *_i32(a,uint32(l0)+uint32(_consts[28]))
c=bO
goto b
k:b= *_i32(a,uint32(l0)+uint32(_consts[29]))
if b==0{goto a
}
bb= *_i32(a,uint32(b)+8)
g=base.I32_rem_s(l2,bb)
bc= *_i32(a,uint32(b)+4)
h=base.I32_rem_s(l1,bc)
at= *_i32(a,uint32(b)+uint32(_consts[23]))
bd= *_i32(a,uint32(l0)+uint32(_consts[27]))
if bd!=0{goto p
}
x=0
if g<at{e=x
goto c
}
bu= *_i32(a,uint32(b)+uint32(_consts[24]))
if bu<g{e=x
goto c
}
bv= *_i32(a,uint32(b)+uint32(_consts[25]))
if h<bv{e=x
goto c
}
bw= *_i32(a,uint32(b)+uint32(_consts[26]))
if bw<h{e=x
goto c
}
bx= *_i32(a,uint32(b)+uint32(_consts[27]))
if bx!=0{goto q
}
bB= *_i32(a,uint32(b))
bC= *_i32(a,uint32(bB+g<<2))
bD=int32(*_u8(a,uint32(bC+h)))
e=bD
c:bE= *_i32(a,uint32(b)+uint32(_consts[30]))
if e==bE{goto a
}
bF= *_i32(a,uint32(b)+uint32(_consts[27]))
if bF!=0{goto r
}
bN= *_i32(a,uint32(l0+5156+e<<2))
c=bN
goto b
m:Fn2722(m,l0,l1,l2)
a=m.M
goto a
l:ap= *_i32(a,uint32(l0)+uint32(_consts[31]))
if ap==0{goto a
}
aq= *_i32(a,uint32(l0)+uint32(_consts[32]))
ar=aq+1
*_i32(a,uint32(l0)+uint32(_consts[32]))=ar
a7= *_i32(a,uint32(ap+aq<<2))
switch a7+6{case 0,6:as=ar
goto s
default:}
Fn2722(m,l0,l1,l2)
a=m.M
a8= *_i32(a,uint32(l0)+uint32(_consts[32]))
as=a8
s:a9= *_i32(a,uint32(l0)+uint32(_consts[33]))
ba=base.I32_rem_s(as,a9)
*_i32(a,uint32(l0)+uint32(_consts[32]))=ba
goto a
n:ak= *_i32(a,uint32(l0)+uint32(_consts[31]))
if ak==0{goto a
}
al= *_i32(a,uint32(l0)+uint32(_consts[32]))
am=al+1
*_i32(a,uint32(l0)+uint32(_consts[32]))=am
an= *_i32(a,uint32(ak+al<<2))
if an!= -6{goto t
}
ao=am
u:a5= *_i32(a,uint32(l0)+uint32(_consts[33]))
a6=base.I32_rem_s(ao,a5)
*_i32(a,uint32(l0)+uint32(_consts[32]))=a6
goto a
t:Fn2721(m,l0,l1,l2,an)
a=m.M
a4= *_i32(a,uint32(l0)+uint32(_consts[32]))
ao=a4
goto u
p:v=0
if g<at{i=v
goto d
}
be= *_i32(a,uint32(b)+uint32(_consts[24]))
if be<g{i=v
goto d
}
bf= *_i32(a,uint32(b)+uint32(_consts[25]))
if h<bf{i=v
goto d
}
bg= *_i32(a,uint32(b)+uint32(_consts[26]))
if bg<h{i=v
goto d
}
bh= *_i32(a,uint32(b)+uint32(_consts[27]))
if bh!=0{goto v
}
bl= *_i32(a,uint32(b))
bm= *_i32(a,uint32(bl+g<<2))
bn=int32(*_u8(a,uint32(bm+h)))
i=bn
d:bo= *_i32(a,uint32(b)+uint32(_consts[30]))
if i==bo{goto a
}
bp= *_i32(a,uint32(b)+uint32(_consts[27]))
if bp!=0{c=i
goto b
}
w=b+i<<2
av=16
bq= *_i32(a,uint32(w+av))
br= *_i32(a,uint32(w)+uint32(_consts[34]))
bs= *_i32(a,uint32(w+1040))
bt= *_i32(a,uint32(w+2064))
c=bq<<(uint(av)%32)+br<<24+bs<<8+bt
goto b
v:bi= *_i32(a,uint32(b)+uint32(_consts[35]))
au=2
bj= *_i32(a,uint32(bi+g<<(uint(au)%32)))
bk= *_i32(a,uint32(bj+h<<(uint(au)%32)))
i=bk
goto d
q:by= *_i32(a,uint32(b)+uint32(_consts[35]))
aw=2
bz= *_i32(a,uint32(by+g<<(uint(aw)%32)))
bA= *_i32(a,uint32(bz+h<<(uint(aw)%32)))
e=bA
goto c
r:F=255
G=int32(uint32(e)>>16)&F
H=int32(uint32(e)>>8)&F
I=e&F
J=int32(uint32(e)>>24)&127
ax=0
bG= *_i32(a,uint32(l0)+uint32(_consts[27]))
if bG==ax{goto w
}
N=H<<8+G<<16+I+J<<24
f:c=N
goto b
w:p= *_i32(a,uint32(l0)+12)
if 0<p{goto x
}
y: *_i32(a,uint32(l0)+12)=p+1
L=p
z:s=l0+L<<2
*_i32(a,uint32(s+1040))=H
*_i32(a,uint32(s+16))=G
*_i32(a,uint32(s+2064))=I
*_i32(a,uint32(s)+uint32(_consts[34]))=J
*_i32(a,uint32(s+3088))=0
N=L
goto f
g:N=aE
goto f
x:ay= -1
j=l0+6200
l=ax
y=ay
z=ay
q=260100
A:bH= *_i32(a,uint32(j-3112))
if bH!=0{goto B
}
bI= *_i32(a,uint32(l0)+uint32(_consts[30]))
if l==bI{n=y
r=z
A=q
goto e
}
bJ= *_i32(a,uint32(j-5160))
az=bJ-H
bK= *_i32(a,uint32(j-6184))
aA=bK-G
bL= *_i32(a,uint32(j-4136))
aB=bL-I
bM= *_i32(a,uint32(j))
aC=bM-J
K=az*az+aA*aA+aB*aB+aC*aC
if q<=K{n=y
r=z
A=q
goto e
}
if K!=0{n=y
r=l
A=K
goto e
}
aE=l
goto g
C:if n!= -1{L=n
goto z
}
if p==256{aE=r
goto g
}
goto y
e:aD=l+1
if p!=aD{j=j+4
l=aD
y=n
z=r
q=A
goto A
}
goto C
B:n=l
r=z
A=q
goto e
o:bU= *_i32(a,uint32(l0)+uint32(_consts[35]))
aF=2
bV= *_i32(a,uint32(bU+l2<<(uint(aF)%32)))
k=bV+l1<<(uint(aF)%32)
bW= *_i32(a,uint32(l0)+uint32(_consts[36]))
switch bW-1{case 0,1:goto D
case 2:goto E
case 3:goto F
default:}
*_i32(a,uint32(k))=c
goto a
F:ac=24
f=127
aX=int32(uint32(c)>>(uint(ac)%32))&f
aY= *_i32(a,uint32(k))
aZ=int32(uint32(aY)>>(uint(ac)%32))&f
b8=base.I32_div_u_s(aX*aZ,f)
ad=aX^f
a0= -1
ae=c^a0
d=255
b9=base.I32_div_u_s(ad*(ae&d),f)
af=aZ^f
ag=aY^a0
ca=base.I32_div_u_s(af*(ag&d),f)
ah=65535
cb=base.I32_div_u_s((b9^d)*(ca^d)&ah,d)
ai=16
cc=base.I32_div_u_s(ad*(int32(uint32(ae)>>(uint(ai)%32))&d),f)
cd=base.I32_div_u_s(af*(int32(uint32(ag)>>(uint(ai)%32))&d),f)
ce=base.I32_div_u_s((cc^d)*(cd^d)&ah,d)
aj=8
cf=base.I32_div_u_s(ad*(int32(uint32(ae)>>(uint(aj)%32))&d),f)
cg=base.I32_div_u_s(af*(int32(uint32(ag)>>(uint(aj)%32))&d),f)
ch=base.I32_div_u_s((cf^d)*(cg^d)&ah,d)
*_i32(a,uint32(k))=b8<<(uint(ac)%32)|cb+ce<<(uint(ai)%32)+ch<<(uint(aj)%32)
goto a
E:aI=16
aJ=255
U=int32(uint32(c)>>(uint(aI)%32))&aJ
E= *_i32(a,uint32(k))
V=int32(uint32(E)>>(uint(aI)%32))&aJ
aK=V<<1
if 128<=uint32(V){goto G
}
b2=base.I32_div_u_s(U*aK,int32(255))
aM=b2
H:aN=8
aO=255
W=int32(uint32(c)>>(uint(aN)%32))&aO
X=int32(uint32(E)>>(uint(aN)%32))&aO
aP=X<<1
if 128<=uint32(X){goto I
}
b4=base.I32_div_u_s(W*aP,int32(255))
aR=b4
J:aS=255
Y=c&aS
Z=E&aS
aT=Z<<1
if 128<=uint32(Z){goto K
}
b6=base.I32_div_u_s(Y*aT,int32(255))
aV=b6
L:aW= -1
aa=24
ab=127
b7=base.I32_div_u_s(int32(uint32(c^aW)>>(uint(aa)%32))&ab*(int32(uint32(E^aW)>>(uint(aa)%32))&ab),ab)
*_i32(a,uint32(k))=aV+(aM<<16-b7<<(uint(aa)%32)+aR<<8)+2130706432
goto a
D:t= *_i32(a,uint32(k))
u=int32(uint32(c)>>24)&127
if u==0{T=c
goto h
}
if u==127{goto M
}
aG=127
O=int32(uint32(t)>>24)&aG
if O==aG{T=c
goto h
}
B=127
C=base.I32_div_u_s((O^B)*u,B)
P=16
o=255
D=u^B
Q=65535
R=C+D
bX=base.I32_div_u_s((C*(int32(uint32(t)>>(uint(P)%32))&o)+D*(int32(uint32(c)>>(uint(P)%32))&o))&Q,R)
bY=base.I32_div_u_s(u*O,B)
S=8
bZ=base.I32_div_u_s((int32(uint32(t)>>(uint(S)%32))&o*C+D*(int32(uint32(c)>>(uint(S)%32))&o))&Q,R)
b0=base.I32_div_u_s((t&o*C+D*(c&o))&Q,R)
T=bX<<(uint(P)%32)+bY<<24+bZ<<(uint(S)%32)+b0
h:aH=T
N: *_i32(a,uint32(k))=aH
goto a
M:aH=t
goto N
G:aL=255
b1=base.I32_div_u_s(U*aK,aL)
aM=(U+V)<<1-b1-aL
goto H
I:aQ=255
b3=base.I32_div_u_s(W*aP,aQ)
aR=(W+X)<<1-b3-aQ
goto J
K:aU=255
b5=base.I32_div_u_s(Y*aT,aU)
aV=(Y+Z)<<1-b5-aU
goto L
}
func Fn2722(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,ad,aJ,j,J,B,aK,C,K,aL,n,L,ae,N int32
var o,D,e,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,c,aX int32
var aY,O,P,Q,R,S,af,aZ,u,ag,k,p,E,F,v,a0 int32
var a1,a2,ah,a3,ai,a4,aj,a5,ak,T,q,w,G,al,U,x int32
var am,V,a6,an,ao,ap,aq,ar,as,a7,r,W,at,s,X,H int32
var d,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,f,au,bj,bk int32
var av,Y,aw,bl,bm,bn,Z,ax,ay,az,i,aa,aA,g,I,aB int32
var b,bo,ab,bp,bq,br,bs,bt,bu,bv,bw,bx,by,l,bz,bA int32
var bB,bC,bD,bE,bF,bG,bH,t,h,aC,bI,bJ,aD,ac,aE,bK int32
var bL,bM,aF,aG,aH,aI int32
y=0
z= *_i32(a,uint32(l0)+uint32(_consts[37]))
if z==y{goto a
}
A= *_i32(a,uint32(z)+4)
ad= -2
aJ=base.I32_div_s(A,ad)
j=aJ+l1
J=j+A
B= *_i32(a,uint32(z)+8)
aK=base.I32_div_s(B,ad)
C=aK+l2
K=C+B
aL= *_i32(a,uint32(l0)+uint32(_consts[27]))
if aL==0{goto i
}
ar=0
as=base.B2i32(ar<B)&base.B2i32(ar<A)
a7= *_i32(a,uint32(z)+uint32(_consts[27]))
if a7!=0{goto j
}
if as==0{goto a
}
i=y
aa=C
k:aA=0
g=aA
I=aA
l:aB=0
b= *_i32(a,uint32(l0)+uint32(_consts[37]))
bo= *_i32(a,uint32(b)+uint32(_consts[23]))
if i<bo{goto m
}
ab=0
bp= *_i32(a,uint32(b)+uint32(_consts[24]))
if bp<i{t=aB
h=ab
goto b
}
bq= *_i32(a,uint32(b)+uint32(_consts[25]))
if g<bq{l=0
goto f
}
br= *_i32(a,uint32(b)+uint32(_consts[26]))
if br<g{l=0
goto f
}
bs= *_i32(a,uint32(b)+uint32(_consts[27]))
if bs!=0{goto n
}
bw= *_i32(a,uint32(b))
bx= *_i32(a,uint32(bw+i<<2))
by=int32(*_u8(a,uint32(bx+g)))
l=by
f:bz= *_i32(a,uint32(b)+uint32(_consts[25]))
if g<bz{t=l
h=ab
goto b
}
bA= *_i32(a,uint32(b)+uint32(_consts[26]))
if bA<g{t=l
h=ab
goto b
}
bB= *_i32(a,uint32(b)+uint32(_consts[27]))
if bB!=0{goto o
}
bF= *_i32(a,uint32(b))
bG= *_i32(a,uint32(bF+i<<2))
bH=int32(*_u8(a,uint32(bG+g)))
t=l
h=bH
b:aC= *_i32(a,uint32(b)+uint32(_consts[30]))
bI= *_i32(a,uint32(b)+uint32(_consts[27]))
if bI==0{goto p
}
aF=h
q:if t!=aC{goto r
}
s:aG=g+1
if j+aG<J{g=aG
I=I+4
goto l
}
aH=1
aI=aa+aH
if aI<K{i=i+aH
aa=aI
goto k
}
a:return
i:if B<=0{goto a
}
if A<=0{goto a
}
n=y
L=C
t:ae=0
N=ae
o=ae
u:D=0
e= *_i32(a,uint32(l0)+uint32(_consts[37]))
aM= *_i32(a,uint32(e)+uint32(_consts[23]))
if n<aM{c=D
goto c
}
aN= *_i32(a,uint32(e)+uint32(_consts[24]))
if aN<n{c=D
goto c
}
aO= *_i32(a,uint32(e)+uint32(_consts[25]))
if o<aO{c=D
goto c
}
aP= *_i32(a,uint32(e)+uint32(_consts[26]))
if aP<o{c=D
goto c
}
aQ= *_i32(a,uint32(e)+uint32(_consts[27]))
if aQ!=0{goto v
}
aU= *_i32(a,uint32(e))
aV= *_i32(a,uint32(aU+n<<2))
aW=int32(*_u8(a,uint32(aV+o)))
c=aW
c:aX= *_i32(a,uint32(e)+uint32(_consts[30]))
if aX!=c{goto w
}
x:ao=o+1
if j+ao<J{N=N+4
o=ao
goto u
}
ap=1
aq=L+ap
if aq<K{n=n+ap
L=aq
goto t
}
goto a
v:aR= *_i32(a,uint32(e)+uint32(_consts[35]))
aS= *_i32(a,uint32(aR+n<<2))
aT= *_i32(a,uint32(aS+N))
c=aT
goto c
w:aY= *_i32(a,uint32(e)+uint32(_consts[27]))
if aY!=0{goto y
}
a6= *_i32(a,uint32(l0+4132+c<<2))
an=a6
z:Fn2721(m,l0,o+j,L,an)
a=m.M
goto x
y:O=255
P=int32(uint32(c)>>16)&O
Q=int32(uint32(c)>>8)&O
R=c&O
S=int32(uint32(c)>>24)&127
af=0
aZ= *_i32(a,uint32(l0)+uint32(_consts[27]))
if aZ==af{goto A
}
V=Q<<8+P<<16+R+S<<24
g:an=V
goto z
A:u= *_i32(a,uint32(l0)+12)
if 0<u{goto B
}
C: *_i32(a,uint32(l0)+12)=u+1
U=u
D:x=l0+U<<2
*_i32(a,uint32(x+1040))=Q
*_i32(a,uint32(x+16))=P
*_i32(a,uint32(x+2064))=R
*_i32(a,uint32(x)+uint32(_consts[34]))=S
*_i32(a,uint32(x+3088))=0
V=U
goto g
h:V=am
goto g
B:ag= -1
k=l0+6200
p=af
E=ag
F=ag
v=260100
E:a0= *_i32(a,uint32(k-3112))
if a0!=0{goto F
}
a1= *_i32(a,uint32(l0)+uint32(_consts[30]))
if p==a1{q=E
w=F
G=v
goto e
}
a2= *_i32(a,uint32(k-5160))
ah=a2-Q
a3= *_i32(a,uint32(k-6184))
ai=a3-P
a4= *_i32(a,uint32(k-4136))
aj=a4-R
a5= *_i32(a,uint32(k))
ak=a5-S
T=ah*ah+ai*ai+aj*aj+ak*ak
if v<=T{q=E
w=F
G=v
goto e
}
if T!=0{q=E
w=p
G=T
goto e
}
am=p
goto h
G:if q!= -1{U=q
goto D
}
if u==256{am=w
goto h
}
goto C
e:al=p+1
if u!=al{k=k+4
p=al
E=q
F=w
v=G
goto E
}
goto G
F:q=p
w=F
G=v
goto e
j:if as==0{goto a
}
r=y
W=C
H:at=0
s=at
X=at
I:H=0
d= *_i32(a,uint32(l0)+uint32(_consts[37]))
a8= *_i32(a,uint32(d)+uint32(_consts[23]))
if r<a8{f=H
goto d
}
a9= *_i32(a,uint32(d)+uint32(_consts[24]))
if a9<r{f=H
goto d
}
ba= *_i32(a,uint32(d)+uint32(_consts[25]))
if s<ba{f=H
goto d
}
bb= *_i32(a,uint32(d)+uint32(_consts[26]))
if bb<s{f=H
goto d
}
bc= *_i32(a,uint32(d)+uint32(_consts[27]))
if bc!=0{goto J
}
bg= *_i32(a,uint32(d))
bh= *_i32(a,uint32(bg+r<<2))
bi=int32(*_u8(a,uint32(bh+s)))
f=bi
d:au= *_i32(a,uint32(d)+uint32(_consts[30]))
bj= *_i32(a,uint32(d)+uint32(_consts[27]))
if bj==0{goto K
}
Z=f
L:if Z!=au{goto M
}
N:ax=s+1
if j+ax<J{s=ax
X=X+4
goto I
}
ay=1
az=W+ay
if az<K{r=r+ay
W=az
goto H
}
goto a
J:bd= *_i32(a,uint32(d)+uint32(_consts[35]))
be= *_i32(a,uint32(bd+r<<2))
bf= *_i32(a,uint32(be+X))
f=bf
goto d
K:if f!=au{goto O
}
av=2130706432
P:Y=d+f<<2
aw=16
bl= *_i32(a,uint32(Y+aw))
bm= *_i32(a,uint32(Y+1040))
bn= *_i32(a,uint32(Y+2064))
Z=av+bl<<(uint(aw)%32)+bm<<8+bn
goto L
O:bk= *_i32(a,uint32(d+f<<2)+uint32(_consts[34]))
av=bk<<24
goto P
M:Fn2721(m,l0,s+j,W,Z)
a=m.M
goto N
m:t=aB
h=0
goto b
n:bt= *_i32(a,uint32(b)+uint32(_consts[35]))
bu= *_i32(a,uint32(bt+i<<2))
bv= *_i32(a,uint32(bu+I))
l=bv
goto f
o:bC= *_i32(a,uint32(b)+uint32(_consts[35]))
bD= *_i32(a,uint32(bC+i<<2))
bE= *_i32(a,uint32(bD+I))
t=l
h=bE
goto b
p:if h!=aC{goto Q
}
aD=2130706432
R:ac=b+h<<2
aE=16
bK= *_i32(a,uint32(ac+aE))
bL= *_i32(a,uint32(ac+1040))
bM= *_i32(a,uint32(ac+2064))
aF=aD+bK<<(uint(aE)%32)+bL<<8+bM
goto q
Q:bJ= *_i32(a,uint32(b+h<<2)+uint32(_consts[34]))
aD=bJ<<24
goto R
r:Fn2721(m,l0,g+j,aa,aF)
a=m.M
goto s
}
func Fn5687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int32{a:=m.M
var aK,cl,b,cm,cn,co,cp,K,cq,aL,cr,cs,ct,L,aM,N int32
var cu,O,cv,cw,aN,cx,P,u,aO,aP,aQ,cy,cz,cA,cB,Q int32
var aR,aS,R,cC,S,v,cD,cE,aT,cF,T,U,aU,aV,aW,cG int32
var cH,cI,V,aX,W,cJ,X,cK,cL,aY,cM,aZ,Y,a0,cN,Z int32
var aa,a1,cO,a2,o,p,a3,cP,cQ,h,a4,cR,cS,a5,q,w int32
var cT,cU,x,ab,a6,ac,cV,ad,cW,cX,a7,cY,a8,a9,ba,cZ int32
var ae,bb,af,c0,ag,c1,c2,bc,c3,bd,ah,be,bf,c4,bg,bh int32
var ai,c5,aj,c6,c7,c8,ak,bi,c9,bj,y,bk,da,al,am,bl int32
var z,db,dc,dd,bm,de,bn,r,bo,df,an,bp,bq,dg,d,e int32
var br,bs,dh,di,ao,bt,dj,dk,dl,A,dm,bu,dn,ap,do,dp int32
var aq,dq,ar,dr,as,ds,dt,du,s,bv,dv,bw,B,dw,dx,dy int32
var bx,dz,by,bz,bA,C,dA,dB,dC,dD,bB,dE,dF,dG,dH,dI int32
var bC,D,bD,at,dJ,au,dK,dL,bE,dM,bF,bG,bH,bI,bJ,dN int32
var av,dO,aw,dP,dQ,bK,ax,dR,ay,E,bL,az,dS,aA,dT,dU int32
var bM,dV,bN,bO,bP,bQ,bR,aB,dW,aC,dX,dY,bS,dZ,bT,bU int32
var bV,bW,bX,bY,d0,bZ,b0,d1,d2,d3,b1,c,d4,d5,b2,t int32
var d6,aD,d7,aE,d8,d9,ea,b3,aF,eb,b4,F,b5,ec,aG,aH int32
var b6,b7,G,ed,ee,ef,b8,eg,b9,ca,eh,cb,cc,aI,cd,H int32
var ce,ei,ej,ek,cf,i,j,f,k,el,l,em,en,cg,eo int32
var ep,eq,er,es,et,aJ,I,ch,ci,J,cj,ck,g,n int64
var eu float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=co,cv,cD,cK,cW,c1,c6,dc,ds,dx,dB,dK,dT,dX,d8,ee
aK=0
cl=m.G0
b=cl-96
m.G0=b
*_i32(a,uint32(b)+56)=aK
*_i64(a,uint32(b)+40)=0
cm= *_i32(a,uint32(l2))
cn= *_i32(a,uint32(cm)+24)
if cn==aK{goto m
}
aQ=12
if l3&4352!=0{S=l2
v=aQ
goto g
}
cy=Fn13254(m)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=cy
cA=Fn5683(m,l0,l1,l2,b+48,l3&14)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA== -1{goto n
}
Q= *_i32(a,uint32(b)+40)
if Q==0{goto o
}
aR=b+48
aS= *_i32(a,uint32(Q)+16)
R=aS+12
cC= *_i32(a,uint32(b)+44)
if uint32(R)<uint32(cC){T=aR
U=Q
aU=R
aV=aS
goto p
}
S=aR
v=R
g:cD=Fn13743(m,b+40,v,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
aT= *_i32(a,uint32(b)+40)
cF= *_i32(a,uint32(aT)+16)
T=S
U=aT
aU=v
aV=cF
p: *_i32(a,uint32(U)+16)=aU
aW=U+aV
cG= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(aW)+28)=cG
es= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(aW)+20)=es
cH=Fn5688(m,b+40,l0,l1)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH== -1{goto q
}
V= *_i32(a,uint32(b)+40)
if V==0{goto r
}
aX= *_i32(a,uint32(V)+16)
W=aX+2
cJ= *_i32(a,uint32(b)+44)
if uint32(W)<uint32(cJ){aZ=V
Y=W
a0=aX
goto s
}
X=W
t:cK=Fn13743(m,b+40,X,0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aY= *_i32(a,uint32(b)+40)
cM= *_i32(a,uint32(aY)+16)
aZ=aY
Y=X
a0=cM
s:cN=10272
*_u16(a,uint32(aZ+a0)+20)=uint16(cN)
Z= *_i32(a,uint32(b)+40)
*_i32(a,uint32(Z)+16)=Y
aa= *_i32(a,uint32(T))
a1= *_i32(a,uint32(aa)+20)
if a1!=0{goto u
}
al=Y
am=Z
v:bl=al-1
*_i32(a,uint32(am)+16)=bl
z=al+9
db= *_i32(a,uint32(b)+44)
if uint32(db)<=uint32(z){goto w
}
bn=bl
r=am
x: *_i32(a,uint32(r)+16)=z
bo=bn+r
df=int32(*(*uint16)(unsafe.Add(a,_consts[40])))
*_u16(a,uint32(bo)+28)=uint16(df)
et= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(bo)+20)=et
an= *_i32(a,uint32(T))
bp= *_i32(a,uint32(an)+20)
if bp!=0{goto y
}
aG=z
aH=r
z:b6=1
b7=aG-b6
*_i32(a,uint32(aH)+16)=b7
G=aG+b6
ed= *_i32(a,uint32(b)+44)
if uint32(ed)<=uint32(G){goto A
}
b9=aH
ca=b7
B:eh=15145
*_u16(a,uint32(b9+ca)+20)=uint16(eh)
cb= *_i32(a,uint32(b)+40)
*_i32(a,uint32(cb)+16)=G
cc=G
g=l3
aI=l4
cd=cb
H=b
C:ce=0
*_u8(a,uint32(cc+cd)+20)=uint8(ce)
if g&1536!=0{goto D
}
E:ek=base.B2i32(g&2048==0)
if g&2048==0{goto F
}
cf=0
G:n=g
i=aI
j=cf
f=H
k=ek
c:Fn13803(m,f+48)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
l= *_i32(a,uint32(f)+40)
if n&2048==0{goto h
}
if k!=0{goto h
}
*_i32(a,uint32(i))=l
d:m.G0=f+96
return j
e:n=l3
i=l4
j= -1
f=b
k=1
goto c
m:co=Fn13743(m,b+40,12,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
K= *_i32(a,uint32(b)+40)
cq= *_i32(a,uint32(K)+16)
*_i32(a,uint32(K)+16)=12
aL=K+cq
ep= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(aL)+20)=ep
cr= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(aL)+28)=cr
cs=Fn5688(m,b+40,l0,l1)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs== -1{goto H
}
L= *_i32(a,uint32(b)+40)
if L==0{goto I
}
aM= *_i32(a,uint32(L)+16)
N=aM+15
cu= *_i32(a,uint32(b)+44)
if uint32(N)<uint32(cu){P=N
u=L
aO=aM
goto J
}
O=N
K:cv=Fn13743(m,b+40,O,0)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
aN= *_i32(a,uint32(b)+40)
cx= *_i32(a,uint32(aN)+16)
P=O
u=aN
aO=cx
J: *_i32(a,uint32(u)+16)=P
aP=u+aO
eq= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(aP)+27)=eq
er= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(aP)+20)=er
cc=P
g=l3
aI=l4
cd=u
H=b
goto C
a:return 0
H:n=l3
i=l4
j= -1
f=b
k=1
goto c
I:O=15
goto K
n:n=l3
i=l4
j= -1
f=b
k=1
goto c
o:S=b+48
v=aQ
goto g
q:n=l3
i=l4
j= -1
f=b
k=1
goto c
r:X=2
goto t
u:cO= *_i32(a,uint32(aa)+16)
a2=0
o=cO
p=Z
a3=a1
L:cP=int32(*_u8(a,uint32(aa)+8))
if cP&4!=0{goto M
}
cQ= *_i32(a,uint32(o)+24)
h=cQ
a4=o+32
N:cR=int32(*_u8(a,uint32(o)+8))
if cR!=0{goto O
}
y=p
P:bk=a3-1
if bk!=0{a2=h
o=a4
p=y
a3=bk
goto L
}
da= *_i32(a,uint32(y)+16)
al=da
am=y
goto v
M:h=a2
a4=o+16
goto N
O:if h==0{goto Q
}
a5=h+20
q= *_i32(a,uint32(h)+16)
if l3&4096!=0{goto R
}
if p!=0{goto S
}
ag=q
T:c1=Fn13743(m,b+40,ag,0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
bc= *_i32(a,uint32(b)+40)
c3= *_i32(a,uint32(bc)+16)
bd=bc
ah=ag
be=c3
U:if q!=0{goto V
}
W:bf= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bf)+16)=ah
bg=bf
bh=ah
X:ai=bh+1
c5= *_i32(a,uint32(b)+44)
if uint32(ai)<uint32(c5){ak=ai
bi=bg
goto Y
}
aj=ai
Z:c6=Fn13743(m,b+40,aj,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *_i32(a,uint32(b)+40)
ak=aj
bi=c8
Y:c9=44
*_u8(a,uint32(ak+bi+19))=uint8(c9)
bj= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bj)+16)=ak
y=bj
goto P
Q:Fn13880(m,8528213,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto e
aa:c4= *_i32(a,uint32(ae)+16)
bg=ae
bh=c4
goto X
R:w=Fn36683(m,l0,a5,q)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if w==0{goto ab
}
x=Fn37997(m,w)
a=m.M
ab= *_i32(a,uint32(b)+40)
if ab!=0{goto ac
}
ad=x
ad:cW=Fn13743(m,b+40,ad,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
a7= *_i32(a,uint32(b)+40)
cY= *_i32(a,uint32(a7)+16)
a8=ad
a9=a7
ba=cY
ae:if x!=0{goto af
}
ag:cZ= *_i32(a,uint32(b)+40)
*_i32(a,uint32(cZ)+16)=a8
Fn38023(m,w)
a=m.M
ae= *_i32(a,uint32(b)+40)
if ae!=0{goto aa
}
aj=1
goto Z
ab: *_i32(a,uint32(b)+32)=h
Fn10898(m,0,8,9576498,b+32)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto e
ac:a6= *_i32(a,uint32(ab)+16)
ac=a6+x
cV= *_i32(a,uint32(b)+44)
if uint32(ac)<uint32(cV){a8=ac
a9=ab
ba=a6
goto ae
}
ad=ac
goto ad
af:base.MemoryCopy(m,a9+ba+20,w,x)
goto ag
S:bb= *_i32(a,uint32(p)+16)
af=bb+q
c0= *_i32(a,uint32(b)+44)
if uint32(af)<uint32(c0){bd=p
ah=af
be=bb
goto U
}
ag=af
goto T
V:base.MemoryCopy(m,bd+be+20,a5,q)
goto W
w:dc=Fn13743(m,b+40,z,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
bm= *_i32(a,uint32(b)+40)
de= *_i32(a,uint32(bm)+16)
bn=de
r=bm
goto x
y:bq=b+95
dg= *_i32(a,uint32(an)+16)
d=dg
e=r
br=bp
bs=0
ah:dh=int32(*_u8(a,uint32(an)+8))
if dh&4!=0{goto ai
}
di= *_i32(a,uint32(d)+24)
ao=di
bt=d+32
aj:dj=int32(*_u8(a,uint32(d)+8))
switch dj{case 0:F=e
goto i
case 1:goto ak
default:case 4:goto al
case 5:goto am
case 6:goto an
}
bX=int32(*_u8(a,uint32(d)+8))
if bX==10{goto ao
}
bZ=d
b0=bX
ap:switch b0&255-2{case 0:goto aq
case 1:goto ar
case 2:goto as
case 3:goto at
case 4:goto au
case 5:goto av
case 6:goto aw
case 7:goto ax
case 8,9,13,15:goto ay
case 10:goto az
case 11:goto aA
case 12:goto aB
case 14:goto aC
case 16:goto aD
case 17:goto aE
default:b1=8793884
}
aF:c=b1
b: *_i32(a,uint32(b))=c
Fn13878(m,8755936,b)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto e
aG:ec= *_i32(a,uint32(F)+16)
aG=ec
aH=F
goto z
ai:ao=bs
bt=d+16
goto aj
i:b5=br-1
if b5!=0{d=bt
e=F
br=b5
bs=ao
goto ah
}
goto aG
j:eb=44
*_u8(a,uint32(b3+aF+19))=uint8(eb)
b4= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b4)+16)=aF
F=b4
goto i
k:d8=Fn13743(m,b+40,aE,0)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea= *_i32(a,uint32(b)+40)
b3=ea
aF=aE
goto j
f:d6= *_i32(a,uint32(t)+16)
aD=d6+1
d7= *_i32(a,uint32(b)+44)
if uint32(aD)<uint32(d7){b3=t
aF=aD
goto j
}
aE=aD
goto k
l:b2= *_i32(a,uint32(b)+40)
if b2!=0{t=b2
goto f
}
aE=1
goto k
am:eu= *_f64(a,uint32(d))
Fn13746(m,b+40,eu,6,0)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
goto l
ak:if e==0{goto aH
}
bR= *_i32(a,uint32(e)+16)
aB=bR+4
dW= *_i32(a,uint32(b)+44)
if uint32(aB)<uint32(dW){bT=bR
bU=aB
bV=e
goto aI
}
aC=aB
aJ:dX=Fn13743(m,b+40,aC,0)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
bS= *_i32(a,uint32(b)+40)
dZ= *_i32(a,uint32(bS)+16)
bT=dZ
bU=aC
bV=bS
aI: *_i32(a,uint32(bT+bV)+20)=1280070990
bW= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bW)+16)=bU
t=bW
goto f
al:aJ= *_i64(a,uint32(d))
if aJ<0{goto aK
}
dQ=0
*_u8(a,uint32(b)+95)=uint8(dQ)
bK=bq
J=aJ
aL:ax=bK-1
cj=10
ck=base.I64_div_u_s(J,cj)
dR=base.I32_wrap_i64(J-ck*cj)|48
*_u8(a,uint32(ax))=uint8(dR)
if 9<uint64(J){bK=ax
J=ck
goto aL
}
ay=ax
aM:E=bq-ay
if e!=0{goto aN
}
aA=E
aO:dT=Fn13743(m,b+40,aA,0)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
bM= *_i32(a,uint32(b)+40)
dV= *_i32(a,uint32(bM)+16)
bN=dV
bO=bM
bP=aA
aP:if E!=0{goto aQ
}
aR:bQ= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bQ)+16)=bP
t=bQ
goto f
an:if l3&4096!=0{goto aS
}
bC= *_i32(a,uint32(d))
D= *_i32(a,uint32(bC)+16)
if e!=0{goto aT
}
au=D
aU:dK=Fn13743(m,b+40,au,0)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bE= *_i32(a,uint32(b)+40)
dM= *_i32(a,uint32(bE)+16)
bF=dM
bG=bE
bH=au
aV:if D!=0{goto aW
}
aX:bJ= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bJ)+16)=bH
t=bJ
goto f
aS:dk= *_i32(a,uint32(d))
dl= *_i32(a,uint32(dk)+16)
A=Fn11465(m,dl,2,1)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
bu= *_i32(a,uint32(d))
dn= *_i32(a,uint32(bu)+16)
ap=Fn36679(m,l0,A,bu+20,dn,b- -64)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp= *_i32(a,uint32(b)+64)
if dp==0{goto aY
}
*_i32(a,uint32(b)+16)=ao
Fn10898(m,0,8,8884965,b+16)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn11415(m,A)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto e
aY:aq= *_i32(a,uint32(b)+40)
if aq==0{goto aZ
}
dq= *_i32(a,uint32(aq)+16)
ar=dq+1
dr= *_i32(a,uint32(b)+44)
if uint32(ar)<uint32(dr){s=ar
bv=aq
goto a0
}
as=ar
a1:ds=Fn13743(m,b+40,as,0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du= *_i32(a,uint32(b)+40)
s=as
bv=du
a0:dv=39
*_u8(a,uint32(s+bv+19))=uint8(dv)
bw= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bw)+16)=s
B=ap+s
dw= *_i32(a,uint32(b)+44)
if uint32(dw)<=uint32(B){goto a2
}
by=bw
bz=s
a3:if ap!=0{goto a4
}
a5:bA= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bA)+16)=B
C=B+1
dA= *_i32(a,uint32(b)+44)
if uint32(dA)<=uint32(C){goto a6
}
bB=bA
a7:dE=39
*_u8(a,uint32(bB+C+19))=uint8(dE)
dF= *_i32(a,uint32(b)+40)
*_i32(a,uint32(dF)+16)=C
Fn11415(m,A)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto l
aZ:as=1
goto a1
a2:dx=Fn13743(m,b+40,B,0)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
bx= *_i32(a,uint32(b)+40)
dz= *_i32(a,uint32(bx)+16)
by=bx
bz=dz
goto a3
a4:base.MemoryCopy(m,by+bz+20,A,ap)
goto a5
a6:dB=Fn13743(m,b+40,C,0)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD= *_i32(a,uint32(b)+40)
bB=dD
goto a7
aT:bD= *_i32(a,uint32(e)+16)
at=bD+D
dJ= *_i32(a,uint32(b)+44)
if uint32(at)<uint32(dJ){bF=bD
bG=e
bH=at
goto aV
}
au=at
goto aU
aW:bI=20
base.MemoryCopy(m,bF+bG+bI,bC+bI,D)
goto aX
aK:dN=0
*_u8(a,uint32(b)+95)=uint8(dN)
av=b+94
I=0-aJ
a8:ch=10
ci=base.I64_div_u_s(I,ch)
dO=base.I32_wrap_i64(I-ci*ch)|48
*_u8(a,uint32(av))=uint8(dO)
aw=av-1
if 9<uint64(I){av=aw
I=ci
goto a8
}
dP=45
*_u8(a,uint32(aw))=uint8(dP)
ay=aw
goto aM
aN:bL= *_i32(a,uint32(e)+16)
az=bL+E
dS= *_i32(a,uint32(b)+44)
if uint32(az)<uint32(dS){bN=bL
bO=e
bP=az
goto aP
}
aA=az
goto aO
aQ:base.MemoryCopy(m,bN+bO+20,ay,E)
goto aR
aH:aC=4
goto aJ
aD:b1=8787396
goto aF
ar:c=8879606
goto b
aq:c=8905609
goto b
ay:base.Wasm_trap_unreachable()
for{}
aE:c=8524527
goto b
aC:c=9023364
goto b
aB:c=9017202
goto b
av:c=8423666
goto b
aA:c=8952703
goto b
az:c=8952984
goto b
ax:c=8987399
goto b
au:c=8850815
goto b
at:c=8524692
goto b
as:c=8482294
goto b
aw:d1= *_i32(a,uint32(bZ))
d2= *_i32(a,uint32(d1)+16)
d3= *_i32(a,uint32(d2)+4)
c=d3+20
goto b
ao:bY= *_i32(a,uint32(d))
d0=int32(*_u8(a,uint32(bY)+16))
bZ=bY+8
b0=d0
goto ap
A:ee=Fn13743(m,b+40,G,0)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
b8= *_i32(a,uint32(b)+40)
eg= *_i32(a,uint32(b8)+16)
b9=b8
ca=eg
goto B
D:ei=Fn5689(m,H+40,l0,g&14)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if ei!=0{n=g
i=aI
j=0
f=H
k=ce
goto c
}
goto E
F:cf= -1
goto G
h:if l==0{goto d
}
em=int32(*_u8(a,uint32(l)+4))
if em&64!=0{goto d
}
en= *_i32(a,uint32(l))
cg=en-1
*_i32(a,uint32(l))=cg
if cg!=0{goto d
}
Fn11415(m,l)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
goto d
goto d
}
func Fn5907(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var b8,b,b9,ca,cb,cc,cd,ce,cf,cg,ch,aL,ci,cj,f,W int32
var ck,cl,cm,X,Y,cn,co,cp,g,cq,cr,cs,aM,Z,ct,cu int32
var cv,aN,cw,s,cx,cy,cz,cA,cB,aO,cC,l,cD,cE,cF,cG int32
var cH,cI,cJ,aP,aQ,aa,ab,cK,cL,cM,aR,aS,cN,cO,cP,cQ int32
var cR,cS,aT,cT,cU,cV,cW,cX,ac,B,C,aU,cY,cZ,c0,c1 int32
var ad,c2,c3,aV,aW,c4,ae,aX,aY,h,aZ,af,a0,c5,a1,ag int32
var n,o,ah,D,t,a2,E,a3,a4,ai,a5,a6,aj,ak,a7,c6 int32
var a8,c7,c8,c9,da,db,dc,dd,a9,F,G,de,df,dg,dh,ba int32
var di,dj,bb,bc,dk,u,bd,al,be,dl,bf,am,j,p,an,ao int32
var bg,bh,dm,H,v,bi,I,bj,bk,bl,ap,bm,aq,ar,bn,dn int32
var bo,do,dp,dq,dr,ds,dt,du,bp,J,K,dv,dw,dx,dy,bq int32
var dz,dA,br,bs,dB,L,bt,as,bu,dC,bv,at,k,q,au,av int32
var bw,bx,dD,N,w,by,O,bz,bA,bB,aw,bC,ax,ay,bD,dE int32
var dF,dG,dH,dI,dJ,dK,dL,dM,dN,bE,P,Q,dO,bF,dP,dQ int32
var dR,dS,dT,bG,bH,dU,az,bI,aA,bJ,dV,bK,aB,i,r,R int32
var aC,bL,dW,aD,bM,bN,x,dX,aE,y,dY,bO,aF,aG,aH,bP int32
var dZ,e,c,z,bQ,bR,aI,d0,bS,S,bT,d1,d2,bU,bV,bW int32
var bX,bY,d3,d4,d5,d6,T,d7,d8,d9,ea,eb,ec,ed,ee,ef int32
var eg,eh,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev int32
var bZ,U,V,ew,ex,ey,ez,b0,eA,eB,b1,b2,eC,eD,eE,A int32
var eF,eG,d int32
var b3,aJ,b4,b5,b6,aK,b7,eH,eI,eJ,eK,eL,eM,eN,eO,eP int64
var eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5 int64
var e6,e7,e8,e9,fa,fb,fc,fd int64
_,_,_,_,_,_,_,_,_,_=b9,cb,ci,ck,cr,cy,cI,dX,d1,d4
b8=m.G0
b=b8-1328
m.G0=b
b9=Fn11225(m,l0,0,0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if 4294967292<uint32(l2-19){goto g
}
*_i32(a,uint32(b)+16)=l5
cb=Fn13850(m,b+32,0,8413153,b+16)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd= *_i32(a,uint32(b)+32)
ce=Fn11238(m,cd,2,b+304,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *_i32(a,uint32(b)+32)
Fn11415(m,cg)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if ce!=0{goto g
}
if l8==0{goto c
}
aL=0
ci=Fn13850(m,l8,aL,8785046,aL)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
d= -1
b:m.G0=b+1328
return d
a:return 0
c:d= -1
goto b
g:f= -1
switch l2-1{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
default:case 15:goto o
case 16:goto p
case 17:goto q
}
if l8==0{d=f
goto b
}
eD=Fn11471(m,8909800)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
*_i32(a,uint32(l8))=eD
d=f
goto b
d:eF=Fn11471(m,A)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
*_i32(a,uint32(l8))=eF
goto c
k:if uint32(l4)<=15{goto r
}
az=b+32
*_i64(a,uint32(az)+16)=1167088121787636990
*_i64(a,uint32(az)+8)= -1167088121787636991
*_i64(a,uint32(az))=0
bI=1024
if uint32(bI)<=uint32(l1){goto s
}
aA=l1
t:bJ=Fn11211(m,l0,b+304,aA)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if bJ!=0{goto u
}
v:e=b+240
c=b+32
z=b+56
bQ= *_i32(a,uint32(c))
bR=63
aI=bQ&bR
d0=128
*_u8(a,uint32(z+aI))=uint8(d0)
bS=aI+1
S=aI^bR
if 7<uint32(S){goto w
}
if S!=0{goto x
}
y:bT=64
d1=Fn9135(m,c,z,bT)
a=m.M
d2= *_i32(a,uint32(c))
bU=bT
bV=d2
bW=0
z:bX=bU-8
if bX!=0{goto A
}
B:bY=bV<<3
*_i32(a,uint32(c)+80)=bY
*_i32(a,uint32(c))=bY
d3= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+84)=d3
d4=Fn9135(m,c,z,64)
a=m.M
d5= *_i32(a,uint32(c)+8)
*_u8(a,uint32(e))=uint8(d5)
d6= *_i32(a,uint32(c)+8)
T=8
d7=int32(uint32(d6)>>(uint(T)%32))
*_u8(a,uint32(e)+1)=uint8(d7)
d8=int32(*_u16(a,uint32(c)+10))
*_u8(a,uint32(e)+2)=uint8(d8)
d9=int32(*_u8(a,uint32(c)+11))
*_u8(a,uint32(e)+3)=uint8(d9)
ea= *_i32(a,uint32(c)+12)
*_u8(a,uint32(e)+4)=uint8(ea)
eb= *_i32(a,uint32(c)+12)
ec=int32(uint32(eb)>>(uint(T)%32))
*_u8(a,uint32(e)+5)=uint8(ec)
ed=int32(*_u16(a,uint32(c)+14))
*_u8(a,uint32(e)+6)=uint8(ed)
ee=int32(*_u8(a,uint32(c)+15))
*_u8(a,uint32(e)+7)=uint8(ee)
ef= *_i32(a,uint32(c)+16)
*_u8(a,uint32(e)+8)=uint8(ef)
eg= *_i32(a,uint32(c)+16)
eh=int32(uint32(eg)>>(uint(T)%32))
*_u8(a,uint32(e)+9)=uint8(eh)
ei=int32(*_u16(a,uint32(c)+18))
*_u8(a,uint32(e)+10)=uint8(ei)
ej=int32(*_u8(a,uint32(c)+19))
*_u8(a,uint32(e)+11)=uint8(ej)
ek= *_i32(a,uint32(c)+20)
*_u8(a,uint32(e)+12)=uint8(ek)
el= *_i32(a,uint32(c)+20)
em=int32(uint32(el)>>(uint(T)%32))
*_u8(a,uint32(e)+13)=uint8(em)
en=int32(*_u16(a,uint32(c)+22))
*_u8(a,uint32(e)+14)=uint8(en)
eo=int32(*_u8(a,uint32(c)+23))
*_u8(a,uint32(e)+15)=uint8(eo)
Fn30705(m,c,152)
a=m.M
fa= *_i64(a,uint32(b)+240)
fb= *_i64(a,uint32(l3))
fc= *_i64(a,uint32(b)+248)
fd= *_i64(a,uint32(l3+8))
if fa^fb|(fc^fd)==0{goto C
}
if l8==0{d=f
goto b
}
D:ep=Fn11471(m,8909452)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
*_i32(a,uint32(l8))=ep
d=f
goto b
l:if uint32(l4)<=19{goto E
}
L=b+32
*_i32(a,uint32(L)+24)=0
*_i64(a,uint32(L)+16)=3285377520
*_i64(a,uint32(L)+8)=1167088121787636990
*_i64(a,uint32(L))= -1167088121787636991
bt=1024
if uint32(bt)<=uint32(l1){goto F
}
as=l1
G:bu=Fn11211(m,l0,b+304,as)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if bu!=0{goto H
}
I:Fn9192(m,b+240,b+32)
a=m.M
dF= *_i32(a,uint32(b+256))
dG= *_i32(a,uint32(l3+16))
e6= *_i64(a,uint32(b)+240)
e7= *_i64(a,uint32(l3))
e8= *_i64(a,uint32(b)+248)
e9= *_i64(a,uint32(l3+8))
if base.I64_extend_i32_u(dF^dG)|(e6^e7|(e8^e9))==0{goto J
}
if l8==0{d=f
goto b
}
K:dH=Fn11471(m,8909452)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
*_i32(a,uint32(l8))=dH
d=f
goto b
m:if uint32(l4)<=31{goto L
}
u=b+32
*_i64(a,uint32(u)+32)=0
*_i64(a,uint32(u)+24)=6620516960021240235
*_i64(a,uint32(u)+16)= -7276294671082564993
*_i64(a,uint32(u)+8)= -6534734903820487822
*_i64(a,uint32(u))= -4942790177982912921
bd=1024
if uint32(bd)<=uint32(l1){goto M
}
al=l1
N:be=Fn11211(m,l0,b+304,al)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if be!=0{goto O
}
P:Fn2940(m,b+240,b+32)
a=m.M
eY= *_i64(a,uint32(b)+240)
eZ= *_i64(a,uint32(l3))
e0= *_i64(a,uint32(b)+248)
e1= *_i64(a,uint32(l3+8))
e2= *_i64(a,uint32(b+256))
e3= *_i64(a,uint32(l3+16))
e4= *_i64(a,uint32(b+264))
e5= *_i64(a,uint32(l3+24))
if eY^eZ|(e0^e1)|(e2^e3|(e4^e5))==0{goto Q
}
if l8==0{d=f
goto b
}
bo=8909452
R:do=Fn11471(m,bo)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(l8))=do
d=f
goto b
n:if uint32(l4)<=63{goto S
}
h=b+32
b6=0
*_i64(a,uint32(h)+72)=b6
*_i64(a,uint32(h)+64)=b6
*_i64(a,uint32(h)+56)=6620516959819538809
*_i64(a,uint32(h)+48)=2270897969802886507
*_i64(a,uint32(h)+40)= -7276294671716946913
*_i64(a,uint32(h)+32)=5840696475078001361
*_i64(a,uint32(h)+24)= -6534734903238641935
*_i64(a,uint32(h)+16)=4354685564936845355
*_i64(a,uint32(h)+8)= -4942790177534073029
*_i64(a,uint32(h))=7640891576956012808
aZ=1024
if uint32(aZ)<=uint32(l1){goto T
}
af=l1
U:a0=Fn11211(m,l0,b+304,af)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if a0!=0{goto V
}
W:a8=32
Fn2950(m,b+240,b+a8)
a=m.M
eI= *_i64(a,uint32(b)+240)
eJ= *_i64(a,uint32(l3))
eK= *_i64(a,uint32(b)+248)
eL= *_i64(a,uint32(l3+8))
eM= *_i64(a,uint32(b+256))
eN= *_i64(a,uint32(l3+16))
eO= *_i64(a,uint32(b+264))
eP= *_i64(a,uint32(l3+24))
eQ= *_i64(a,uint32(b+272))
eR= *_i64(a,uint32(l3+a8))
eS= *_i64(a,uint32(b+280))
eT= *_i64(a,uint32(l3+40))
eU= *_i64(a,uint32(b+288))
eV= *_i64(a,uint32(l3+48))
eW= *_i64(a,uint32(b+296))
eX= *_i64(a,uint32(l3+56))
if eI^eJ|(eK^eL)|(eM^eN|(eO^eP))|(eQ^eR|(eS^eT)|(eU^eV|(eW^eX)))==0{goto X
}
if l8==0{d=f
goto b
}
Y:c7=Fn11471(m,8909469)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(l8))=c7
d=f
goto b
e: *_i32(a,uint32(b))=l5
ck=Fn13850(m,b+32,0,8413153,b)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(b)+32)
X=0
Y=Fn11241(m,cm,9137603,X,X,X)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *_i32(a,uint32(b)+32)
Fn11415(m,co)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if Y==0{goto Z
}
g=Fn11229(m,Y,-1)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=Fn11207(m,Y,3)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if g!=0{goto aa
}
ab:if l8==0{goto c
}
ac:A=9090122
goto d
o:W=24236220
goto e
p:W=24236444
goto e
q:W=24236892
goto e
ad:Z=Fn17258(m,g+20,aM)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if Z==0{goto ae
}
s=Fn19135(m,Z)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy=Fn17198(m,Z)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=int32(*_u8(a,uint32(g)+4))
if cA&64!=0{goto h
}
cB= *_i32(a,uint32(g))
aO=cB-1
*_i32(a,uint32(g))=aO
if aO!=0{goto h
}
Fn11415(m,g)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
h:if s==0{goto af
}
l=Fn17984(m)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if l!=0{goto ag
}
ah:Fn18570(m,s)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if l8==0{goto c
}
A=9068441
goto d
Z:if l8!=0{goto ac
}
goto c
aa:aM= *_i32(a,uint32(g)+16)
if aM!=0{goto ad
}
goto ab
ae:cu=int32(*_u8(a,uint32(g)+4))
if cu&64!=0{goto i
}
cv= *_i32(a,uint32(g))
aN=cv-1
*_i32(a,uint32(g))=aN
if aN!=0{goto i
}
Fn11415(m,g)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
i:if l8==0{goto c
}
A=9047031
goto d
af:if l8==0{goto c
}
A=9047031
goto d
ai:cI=Fn11225(m,l0,0,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if l1==0{goto j
}
aP=1024
if uint32(aP)<=uint32(l1){goto aj
}
aQ=l1
ak:aa=aQ
b3=base.I64_extend_i32_u(l1)
al:ab=Fn11211(m,l0,b+304,aa)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if ab==0{goto j
}
cL=Fn17992(m,l,b+304,ab)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL==0{goto am
}
aJ=b3-base.I64_extend_i32_u(ab)
b4=base.I64_extend_i32_u(aa)
if aJ<b4{goto an
}
b5=b4
ao:aR=base.I32_wrap_i64(b5)
if aR!=0{aa=aR
b3=aJ
goto al
}
j:aS=0
cN=Fn18605(m,l,l3,l4,s,aS,aS)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==1{goto ap
}
am:Fn18570(m,s)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Fn17985(m,l)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if l8==0{goto c
}
A=8909469
goto d
ag:cE=Fn17990(m,l,W)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if cE!=0{goto ai
}
Fn17985(m,l)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto ah
ap:Fn18570(m,s)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
Fn17985(m,l)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
aT=0
cT=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if cT==1{goto aq
}
cW=Fn11465(m,l4,2,1)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
ac=cW
ar: *_i32(a,uint32(l6))=ac
if l4!=0{goto as
}
ae=aT
aX=ac
at:aY=0
*_u8(a,uint32(aX+ae))=uint8(aY)
*_i32(a,uint32(l7))=ae
d=aY
goto b
aj:aQ=aP
goto ak
an:b5=aJ
goto ao
aq:cU=Fn11466(m,l4,2,1)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
ac=cU
goto ar
as:B=aT
C=l3
aU=l4
au:cY= *_i32(a,uint32(l6))
cZ=int32(*_u8(a,uint32(C)))
c0=int32(*_u8(a,uint32(int32(uint32(cZ)>>4))+uint32(_consts[45])))
*_u8(a,uint32(cY+B))=uint8(c0)
c1= *_i32(a,uint32(l6))
ad=1
c2=int32(*_u8(a,uint32(C)))
c3=int32(*_u8(a,uint32(c2&15)+uint32(_consts[45])))
*_u8(a,uint32(c1+B+ad))=uint8(c3)
aV=B+2
aW=aU-ad
if aW!=0{B=aV
C=C+ad
aU=aW
goto au
}
c4= *_i32(a,uint32(l6))
ae=aV
aX=c4
goto at
X:c9=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if c9==1{goto av
}
dc=Fn11465(m,64,2,1)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
a9=dc
aw: *_i32(a,uint32(l6))=a9
F=b+240
G=0
ax:de= *_i32(a,uint32(l6))
df=int32(*_u8(a,uint32(F)))
dg=int32(*_u8(a,uint32(int32(uint32(df)>>4))+uint32(_consts[45])))
*_u8(a,uint32(de+G))=uint8(dg)
dh= *_i32(a,uint32(l6))
ba=1
di=int32(*_u8(a,uint32(F)))
dj=int32(*_u8(a,uint32(di&15)+uint32(_consts[45])))
*_u8(a,uint32(dh+G+ba))=uint8(dj)
bb=G+2
if bb!=128{F=F+ba
G=bb
goto ax
}
bc=0
dk= *_i32(a,uint32(l6))
*_u8(a,uint32(dk)+128)=uint8(bc)
*_i32(a,uint32(l7))=128
d=bc
goto b
S:if l8!=0{goto Y
}
d=f
goto b
T:af=aZ
goto U
V:a1=l1
ag=af
n=a0
ay:o=b+32
ah=b+304
aK= *_i64(a,uint32(o)+64)
b7=aK+base.I64_extend_i32_u(n)<<3
*_i64(a,uint32(o)+64)=b7
D=int32(uint32(base.I32_wrap_i64(aK))>>3)&127
if uint64(b7)<uint64(aK){goto az
}
aA:t=128-D
if uint32(t)<=uint32(n){goto aB
}
ai=0
a5=D
aC:a6=n-ai
if a6!=0{goto aD
}
aE:aj=a1-n
if uint32(ag)<uint32(aj){goto aF
}
ak=aj
aG:a7=Fn11211(m,l0,b+304,ak)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if a7!=0{a1=aj
ag=ak
n=a7
goto ay
}
goto W
az:eH= *_i64(a,uint32(o)+72)
*_i64(a,uint32(o)+72)=eH+1
goto aA
aB:a2=b+112
if t!=0{goto aH
}
aI:Fn2945(m,o,a2)
a=m.M
if uint32(D^255)<uint32(n){goto aJ
}
a4=t
aK:ai=a4
a5=0
goto aC
aH:base.MemoryCopy(m,a2+D,ah,t)
goto aI
aJ:E=t
aL:Fn2945(m,o,ah+E)
a=m.M
a3=E+128
if uint32(E+255)<uint32(n){E=a3
goto aL
}
a4=a3
goto aK
aD:base.MemoryCopy(m,o+a5+80,ah+ai,a6)
goto aE
aF:ak=ag
goto aG
av:da=Fn11466(m,64,2,1)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
a9=da
goto aw
Q:dq=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if dq==1{goto aM
}
dt=Fn11465(m,32,2,1)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
bp=dt
aN: *_i32(a,uint32(l6))=bp
J=b+240
K=0
aO:dv= *_i32(a,uint32(l6))
dw=int32(*_u8(a,uint32(J)))
dx=int32(*_u8(a,uint32(int32(uint32(dw)>>4))+uint32(_consts[45])))
*_u8(a,uint32(dv+K))=uint8(dx)
dy= *_i32(a,uint32(l6))
bq=1
dz=int32(*_u8(a,uint32(J)))
dA=int32(*_u8(a,uint32(dz&15)+uint32(_consts[45])))
*_u8(a,uint32(dy+K+bq))=uint8(dA)
br=K+2
if br!=64{J=J+bq
K=br
goto aO
}
bs=0
dB= *_i32(a,uint32(l6))
*_u8(a,uint32(dB)+64)=uint8(bs)
*_i32(a,uint32(l7))=64
d=bs
goto b
L:if l8==0{d=f
goto b
}
bo=8909469
goto R
M:al=bd
goto N
O:bf=l1
am=al
j=be
aP:p=b+32
an=b+304
ao= *_i32(a,uint32(p)+32)
bg=3
bh=ao+j<<(uint(bg)%32)
*_i32(a,uint32(p)+32)=bh
dm= *_i32(a,uint32(p)+36)
*_i32(a,uint32(p)+36)=dm+base.B2i32(uint32(bh)<uint32(ao))+int32(uint32(j)>>29)
H=int32(uint32(ao)>>(uint(bg)%32))&63
v=64-H
if uint32(v)<=uint32(j){goto aQ
}
bl=H
ap=0
aR:bm=j-ap
if bm!=0{goto aS
}
aT:aq=bf-j
if uint32(am)<uint32(aq){goto aU
}
ar=aq
aV:bn=Fn11211(m,l0,b+304,ar)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if bn!=0{bf=aq
am=ar
j=bn
goto aP
}
goto P
aQ:bi=b+72
if v!=0{goto aW
}
aX:Fn2939(m,p,bi)
a=m.M
if uint32(H^127)<uint32(j){goto aY
}
bk=v
aZ:bl=0
ap=bk
goto aR
aW:base.MemoryCopy(m,bi+H,an,v)
goto aX
aY:I=v
a0:Fn2939(m,p,an+I)
a=m.M
bj=I- -64
if uint32(I+127)<uint32(j){I=bj
goto a0
}
bk=bj
goto aZ
aS:base.MemoryCopy(m,p+bl+40,an+ap,bm)
goto aT
aU:ar=am
goto aV
aM:dr=Fn11466(m,32,2,1)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
bp=dr
goto aN
J:dJ=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if dJ==1{goto a1
}
dM=Fn11465(m,20,2,1)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
bE=dM
a2: *_i32(a,uint32(l6))=bE
P=1
Q=b+240
a3:dO= *_i32(a,uint32(l6))
bF=1
dP=int32(*_u8(a,uint32(Q)))
dQ=int32(*_u8(a,uint32(int32(uint32(dP)>>4))+uint32(_consts[45])))
*_u8(a,uint32(dO+P-bF))=uint8(dQ)
dR= *_i32(a,uint32(l6))
dS=int32(*_u8(a,uint32(Q)))
dT=int32(*_u8(a,uint32(dS&15)+uint32(_consts[45])))
*_u8(a,uint32(dR+P))=uint8(dT)
bG=P+2
if bG!=41{P=bG
Q=Q+bF
goto a3
}
bH=0
dU= *_i32(a,uint32(l6))
*_u8(a,uint32(dU)+40)=uint8(bH)
*_i32(a,uint32(l7))=40
d=bH
goto b
E:if l8!=0{goto K
}
d=f
goto b
F:as=bt
goto G
H:bv=l1
at=as
k=bu
a4:q=b+32
au=b+304
av= *_i32(a,uint32(q)+20)
bw=3
bx=av+k<<(uint(bw)%32)
*_i32(a,uint32(q)+20)=bx
dD= *_i32(a,uint32(q)+24)
*_i32(a,uint32(q)+24)=dD+base.B2i32(uint32(bx)<uint32(av))+int32(uint32(k)>>29)
N=int32(uint32(av)>>(uint(bw)%32))&63
w=64-N
if uint32(w)<=uint32(k){goto a5
}
bB=N
aw=0
a6:bC=k-aw
if bC!=0{goto a7
}
a8:ax=bv-k
if uint32(at)<uint32(ax){goto a9
}
ay=ax
ba:bD=Fn11211(m,l0,b+304,ay)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if bD!=0{bv=ax
at=ay
k=bD
goto a4
}
goto I
a5:by=b+60
if w!=0{goto bb
}
bc:Fn9191(m,q,by)
a=m.M
if uint32(N^127)<uint32(k){goto bd
}
bA=w
be:bB=0
aw=bA
goto a6
bb:base.MemoryCopy(m,by+N,au,w)
goto bc
bd:O=w
bf:Fn9191(m,q,au+O)
a=m.M
bz=O- -64
if uint32(O+127)<uint32(k){O=bz
goto bf
}
bA=bz
goto be
a7:base.MemoryCopy(m,q+bB+28,au+aw,bC)
goto a8
a9:ay=at
goto ba
a1:dK=Fn11466(m,20,2,1)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bE=dK
goto a2
C:er=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if er==1{goto bg
}
eu=Fn11465(m,16,2,1)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
bZ=eu
bh: *_i32(a,uint32(l6))=bZ
U=b+240
V=0
bi:ew= *_i32(a,uint32(l6))
ex=int32(*_u8(a,uint32(U)))
ey=int32(*_u8(a,uint32(int32(uint32(ex)>>4))+uint32(_consts[45])))
*_u8(a,uint32(ew+V))=uint8(ey)
ez= *_i32(a,uint32(l6))
b0=1
eA=int32(*_u8(a,uint32(U)))
eB=int32(*_u8(a,uint32(eA&15)+uint32(_consts[45])))
*_u8(a,uint32(ez+V+b0))=uint8(eB)
b1=V+2
if b1!=32{U=U+b0
V=b1
goto bi
}
b2=0
eC= *_i32(a,uint32(l6))
*_u8(a,uint32(eC)+32)=uint8(b2)
*_i32(a,uint32(l7))=32
d=b2
goto b
r:if l8!=0{goto D
}
d=f
goto b
s:aA=bI
goto t
u:bK=l1
aB=aA
i=bJ
bj:r=b+32
R=b+304
aC= *_i32(a,uint32(r))
bL=(aC+i)&536870911
*_i32(a,uint32(r))=bL
dW= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=dW+base.B2i32(uint32(bL)<uint32(aC))+int32(uint32(i)>>29)
aD=aC&63
if aD!=0{goto bk
}
aE=R
y=i
bl:if uint32(y)<64{goto bm
}
dY=Fn9135(m,r,aE,y&-64)
a=m.M
bO=dY
aF=y&63
bn:if aF==0{goto f
}
base.MemoryCopy(m,b+56,bO,aF)
f:aG=bK-i
if uint32(aB)<uint32(aG){goto bo
}
aH=aG
bp:bP=Fn11211(m,l0,b+304,aH)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if bP!=0{bK=aG
aB=aH
i=bP
goto bj
}
goto v
bk:bM=b+56
bN=bM+aD
x=64-aD
if uint32(i)<uint32(x){goto bq
}
if x!=0{goto br
}
bs:dX=Fn9135(m,r,bM,64)
a=m.M
aE=R+x
y=i-x
goto bl
bq:if i==0{goto f
}
base.MemoryCopy(m,bN,R,i)
goto f
br:base.MemoryCopy(m,bN,R,x)
goto bs
bm:bO=aE
aF=y
goto bn
bo:aH=aB
goto bp
w:bU=S
bV=bQ
bW=bS
goto z
x:base.MemoryFill(m,z+bS,int32(0),S)
goto y
A:base.MemoryFill(m,z+bW,int32(0),bX)
goto B
bg:es=Fn11466(m,16,2,1)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
bZ=es
goto bh
}
func Fn8601(m*base.Module,l0 int32,l1 int32){a:=m.M
var bz,gr,c,ao,gs,c2,c3,c4,a9,gt,gu,f,gv,ap,gw,gx int32
var gy,gz,gA,gB,bA,gC,c5,gD,gE,c6,c7,c8,c9,gF,da,db int32
var dc,gG,gH,dd,gI,gJ,de,gK,gL,aq,ba,gM,gN,bB,gO,gP int32
var gQ,gR,df,gS,dg,dh,t,b,gT,g,bb,u,di,ar,bC,dj int32
var dk,gU,gV,bD,dl,dm,dn,bE,do,as,v,gW,bF,dp,dq,at int32
var gX,bG,dr,ds,bH,dt,w,gY,du,bc,gZ,bd,g0,au,x,y int32
var g1,g2,g3,g4,bI,dv,z,bJ,dw,dx,g5,g6,g7,dy,A,g8 int32
var dz,g9,ha,dA,hb,dB,bK,B,dC,av,bL,dD,dE,hc,hd,bM int32
var dF,dG,dH,bN,dI,aw,C,he,bO,dJ,dK,ax,hf,bP,dL,dM int32
var bQ,dN,bR,dO,bS,dP,dQ,be,D,E,bT,r,ay,i,hg,hh int32
var hi,dR,hj,hk,hl,hm,hn,dS,F,bU,dT,dU,ho,hp,hq,dV int32
var G,hr,dW,hs,ht,dX,hu,dY,bV,H,dZ,az,bW,d0,d1,hv int32
var hw,bX,d2,d3,d4,bY,d5,aA,I,hx,bZ,d6,d7,aB,hy,b0 int32
var d8,d9,b1,ea,b2,bf,eb,b3,bg,aC,j,hz,hA,hB,hC,ec int32
var J,b4,ed,ee,hD,hE,hF,ef,K,hG,eg,hH,hI,eh,hJ,ei int32
var b5,L,ej,aD,b6,ek,el,hK,hL,b7,em,en,eo,b8,ep,aE int32
var N,hM,b9,eq,er,aF,hN,ca,es,et,cb,eu,cc,bh,ev,O int32
var k,ew,hO,hP,P,ex,hQ,hR,ey,hS,hT,hU,ez,eA,hV,bi int32
var aG,aH,eB,hW,hX,hY,hZ,cd,eC,Q,ce,eD,eE,h0,h1,h2 int32
var eF,R,h3,eG,h4,h5,eH,h6,eI,cf,S,eJ,aI,cg,eK,eL int32
var h7,h8,ch,eM,eN,eO,ci,eP,aJ,T,h9,cj,eQ,eR,aK,ia int32
var ck,eS,eT,cl,eU,cm,eV,ib,eW,cn,s,U,V,ic,eX,id int32
var ie,ig,ih,ii,co,eY,W,cp,eZ,e0,ij,ik,il,e1,X,im int32
var e2,in,io,e3,ip,e4,cq,Y,e5,aL,cr,e6,e7,iq,ir,cs int32
var e8,e9,fa,ct,fb,aM,Z,is,cu,fc,fd,aN,it,cv,fe,ff int32
var cw,fg,cx,fh,cy,fi,fj,aa,aO,ab,h,bj,iu,iv,iw,fk int32
var ix,fl,iy,iz,iA,iB,iC,fm,fn,aP,bk,iD,iE,iF,fo,fp int32
var ac,o,ad,fq,aQ,cz,fr,fs,iG,iH,cA,ft,fu,fv,cB,fw int32
var aR,ae,iI,cC,fx,fy,aS,iJ,cD,fz,fA,cE,fB,cF,fC,iK int32
var iL,af,fD,iM,iN,fE,iO,iP,iQ,fF,fG,ag,fH,aT,aU,iR int32
var fI,iS,iT,iU,iV,iW,cG,fJ,ah,cH,fK,fL,iX,iY,iZ,fM int32
var ai,i0,fN,i1,i2,fO,i3,fP,cI,aj,fQ,aV,cJ,fR,fS,i4 int32
var i5,cK,fT,fU,fV,cL,fW,aW,ak,i6,cM,fX,fY,aX,i7,cN int32
var fZ,f0,cO,f1,cP,f2,i8,cQ,f3,bl,i9,ja,f4,jb,jc,f5 int32
var jd,je,jf,jg,jh,ji,jj,jk,jl,aY,aZ,a0,a1,jm int32
var jn,jo,bm,a2,bn,f6,f7,f8,cR,bo,f9,cS,ga,gb,bp,bq int64
var al,gc,gd,ge,d,gf,e,a3,gg,jp,gh,am,a4,jq,br,l int64
var gi,bs,gj,a5,cT,gk,bt,p,cU,cV,cW,a6,bu,gl,gm,an int64
var a7,jr,bv,n,gn,bw,bx,cX,cY,q,cZ,c0,c1,a8,by,gp int64
var gq,js int64
_,_,_,_,_,_,_,_,_,_,_=g2,hk,hT,hX,id,ig,iy,iA,iP,iS,iU
bz=0
gr=m.G0
c=gr-80
m.G0=c
*_i64(a,uint32(c)+8)=0
ao= *_i32(a,uint32(l0)+28)
if uint32(ao-5)<=4294967292{goto W
}
c2=l0+48
c3=1
c4=6
a9=9
gt=int32(*_u8(a,uint32(l0)+56))
if gt==10{goto X
}
f=c2
Y:gv=int32(*_u8(a,uint32(f)+8))
if gv!=7{goto Z
}
ap= *_i32(a,uint32(f))
gw= *_i32(a,uint32(ap))
if uint32(gw)<2{goto i
}
gx=Fn13279(m,ap)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=gx
gz=int32(*_u8(a,uint32(ap)+4))
if gz&64!=0{goto i
}
gA= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=gA-1
gB=int32(*_u8(a,uint32(f)+8))
if gB==7{goto i
}
aY=f
aZ=c4
a0=c3
a1=a9
d:Fn11503(m,a1,a0,0,aZ,aY)
a=m.M
jm=m.ExcPending
if jm!=0{goto a
}
j:m.G0=c+80
return
W:Fn11502(m,2,4)
a=m.M
gs=m.ExcPending
if gs==0{aY=bz
aZ=bz
a0=bz
a1=1
goto d
}
a:return
X:gu= *_i32(a,uint32(c2))
f=gu+8
goto Y
Z:aY=f
aZ=c4
a0=c3
a1=a9
goto d
i:bA=l0- -64
gC=int32(*_u8(a,uint32(l0)+72))
if gC==4{goto aa
}
c5=2
gD=Fn11526(m,bA,c+16,c5)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
if gD==0{aY=bA
aZ=0
a0=c5
a1=a9
goto d
}
ab:if ao==2{goto ac
}
c6=int32(*_u8(a,uint32(l0)+88))
if c6==4{goto ad
}
c7=1
if c6!=c7{goto ae
}
if ao==4{goto af
}
c8=0
ag:c9=c8
ah:gF= *_i32(a,uint32(f))
da= *_i32(a,uint32(gF)+24)
*_i64(a,uint32(c)+8)=base.I64_extend_i32_s(da)
aq=c9
ba=da
m:gM= *_i32(a,uint32(l0)+28)
if gM==4{goto ai
}
aj:bB= *_i32(a,uint32(l0)+32)
if bB==0{goto k
}
gO= *_i32(a,uint32(bB)+12)
gP=int32(*_u8(a,uint32(gO)))
if gP==1{goto k
}
gQ= *_i32(a,uint32(bB))
gR=int32(*_u8(a,uint32(gQ)+27))
if gR!=0{goto k
}
dg=7
dh=23707240
t=0
ak: *_i32(a,uint32(l1)+8)=dg
*_i32(a,uint32(l1))=dh
b= *_i32(a,uint32(f))
bp= *_i64(a,uint32(c)+16)
if aq!=0{goto al
}
g=0
am:bq= *_i64(a,uint32(c)+8)
bb=0
u= *_i32(a,uint32(b)+20)
di= *(*int32)(unsafe.Add(a,_consts[46]))
if di==bb{w=u
goto n
}
ar= *(*int32)(unsafe.Add(a,_consts[47]))
bC=12
dj=di*bC
dk=dj-bC
gU=base.I32_div_u_s(dk,bC)
if gU&1!=0{goto an
}
gV= *_i32(a,uint32(ar))
if b==gV{goto ao
}
dn=u
ap:bE=dn
do=ar+12
aq:if uint32(dk)<12{w=bE
goto n
}
as=bE
v=do
ar:gW= *_i32(a,uint32(v))
if b==gW{goto as
}
at=as
at:gX= *_i32(a,uint32(v+12))
if b==gX{goto au
}
bH=at
av:dt=v+24
if dt!=ar+dj{as=bH
v=dt
goto ar
}
w=bH
n:gY= *_i32(a,uint32(b))
*_i32(a,uint32(b))=gY+1
du= *_i32(a,uint32(b)+24)
al=base.I64_extend_i32_u(du)
if al<bp{d=al
goto o
}
if 0<=bp{goto aw
}
gc=al+bp
gd=0
if gd<gc{goto ax
}
ge=gd
ay:d=ge
o:if bq<0{goto az
}
if uint32(du)<uint32(base.I32_wrap_i64(d)+base.I32_wrap_i64(bq)){goto aA
}
gf=bq
aB:e=gf
aC:a3=0
if a3<e{goto aD
}
gg=a3
aE:bc=0
if g!=0{goto aF
}
gh=a3
aG:Fn13253(m,c+24,base.I32_wrap_i64(gh+gg),501,0)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
bd= *_i32(a,uint32(b)+16)
g0=int32(*_u8(a,uint32(b)+8))
if g0&4!=0{goto aH
}
if d==0{goto aI
}
s=bd
U=w
an=0
V=bc
a7=a3
aJ:jr=int64(*_u32(a,uint32(b)+20))
if uint64(jr)<=uint64(a7){aa=s
aO=U
n=an
ab=V
goto p
}
ic=int32(*_u8(a,uint32(s+8)))
if ic!=0{goto aK
}
cy=U
bv=an
aL:fi=s+32
fj=V+1
if bv<d{s=fi
U=cy
an=bv
V=fj
a7=a7+1
goto aJ
}
aa=fi
aO=cy
n=bv
ab=fj
p:gn=n-d
if t!=0{goto aM
}
if e<=gn{ac=aa
q=n
o=ab
goto b
}
aP=aa
bk=ab
cX=n
aN:iD= *_i32(a,uint32(b)+20)
if uint32(iD)<=uint32(bk){ac=aP
q=n
o=bk
goto b
}
iE=int32(*_u8(a,uint32(aP+8)))
if iE!=0{goto aO
}
cY=cX
aP:fo=aP+32
fp=bk+1
if cY-d<e{aP=fo
bk=fp
cX=cY
goto aN
}
ac=fo
q=n
o=fp
b:ad= *_i32(a,uint32(b)+20)
fq= *(*int32)(unsafe.Add(a,_consts[46]))
if fq==0{cF=ad
goto q
}
aQ= *(*int32)(unsafe.Add(a,_consts[47]))
cz=12
fr=fq*cz
fs=fr-cz
iG=base.I32_div_u_s(fs,cz)
if iG&1!=0{goto aQ
}
iH= *_i32(a,uint32(aQ))
if b==iH{goto aR
}
fv=ad
aS:cB=fv
fw=aQ+12
aT:if uint32(fs)<12{cF=cB
goto q
}
aR=cB
ae=fw
aU:iI= *_i32(a,uint32(ae))
if b==iI{goto aV
}
aS=aR
aW:iJ= *_i32(a,uint32(ae+12))
if b==iJ{goto aX
}
cE=aS
aY:fB=ae+24
if fB!=aQ+fr{aR=cE
ae=fB
goto aU
}
cF=cE
q:if g==0{c1=q
goto r
}
fC= *_i32(a,uint32(g)+20)
if fC==0{c1=q
goto r
}
iK= *_i32(a,uint32(g)+8)
iL= *_i32(a,uint32(g)+16)
af=iL
cZ=q
fD=fC
aZ:iM=int32(*_u8(a,uint32(af+8)))
if iM!=0{goto a0
}
c0=cZ
a1:fF=fD-1
if fF!=0{af=af+(32-iK<<2&16)
cZ=c0
fD=fF
goto aZ
}
c1=c0
r:fG= *_i32(a,uint32(b)+20)
if uint32(fG)<=uint32(o){goto l
}
ag=ac
fH=fG
a8=c1
aT=o
by=base.I64_extend_i32_u(o)
aU=cF
a2:iR=int32(*_u8(a,uint32(ag+8)))
if iR!=0{goto a3
}
cQ=fH
gp=a8
f3=aU
a4:gq=by+1
if uint64(gq)<uint64(base.I64_extend_i32_u(cQ)){ag=ag+32
fH=cQ
a8=gp
aT=aT+1
by=gq
aU=f3
goto a2
}
l:bl=0
*_i32(a,uint32(b)+48)=bl
*_i32(a,uint32(b)+32)=bl
i9=int32(*_u8(a,uint32(b)+10))
*_u8(a,uint32(c)+34)=uint8(i9)
*_u8(a,uint32(b)+10)=uint8(bl)
ja= *_i32(a,uint32(b))
f4=ja-1
*_i32(a,uint32(b))=f4
if f4==bl{goto a5
}
Fn13313(m,b)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
jf= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+8)=jf
jg= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+12)=jg
js= *_i64(a,uint32(c)+64)
jh= *_i32(a,uint32(c)+48)
ji= *_i32(a,uint32(c)+44)
jj= *_i32(a,uint32(c)+52)
jk= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+16)=jk
*_i32(a,uint32(b)+28)=jj
*_i32(a,uint32(b)+20)=ji
*_i32(a,uint32(b)+24)=jh
*_i64(a,uint32(b)+40)=js
jl= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+48)=jl
goto j
aa:jn= *_i64(a,uint32(bA))
*_i64(a,uint32(c)+16)=jn
goto ab
ad:jo= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(c)+8)=jo
if ao==4{goto a6
}
de=0
a7:gK= *_i32(a,uint32(f))
gL= *_i32(a,uint32(gK)+24)
aq=de
ba=gL
goto m
ae:db=3
dc=l0+80
gG=Fn11526(m,dc,c+8,db)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
if gG==0{aY=dc
aZ=c7
a0=db
a1=a9
goto d
}
if ao==4{goto a8
}
dd=0
a9:gI= *_i32(a,uint32(f))
gJ= *_i32(a,uint32(gI)+24)
aq=dd
ba=gJ
goto m
ac:c9=0
goto ah
af:c8=l0+96
goto ag
a8:dd=l0+96
goto a9
a6:de=l0+96
goto a7
ai:Fn13650(m,aq)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
goto aj
k:bm= *_i64(a,uint32(c)+8)
a2=base.I64_extend_i32_s(ba)
bn= *_i64(a,uint32(c)+16)
if bn<=a2{goto ba
}
cR=a2
bb: *_i64(a,uint32(c)+16)=cR
bo=cR
bc:if bm<0{goto bd
}
if uint64(base.I64_extend_i32_u(ba))<uint64(bo+bm){goto be
}
f9=bm
bf:cS=f9
bg:ga=0
if ga<cS{goto bh
}
gb=ga
bi:df=Fn13257(m,base.I32_wrap_i64(gb))
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
dg=775
dh=df
t=df
goto ak
ba:if 0<=bn{goto bj
}
f6=a2+bn
f7=0
if f7<f6{goto bk
}
f8=f7
bl:cR=f8
goto bb
bj:bo=bn
goto bc
bk:f8=f6
goto bl
bd:cS=a2+bm-bo
goto bg
be:f9=a2-bo
goto bf
bh:gb=cS
goto bi
al:gT= *_i32(a,uint32(aq))
g=gT
goto am
an:bE=u
do=ar
goto aq
ao:bD= *_i32(a,uint32(ar)+4)
if uint32(bD)<uint32(u){goto bm
}
dl=u
bn:if uint32(bD)<uint32(bb){goto bo
}
dm=dl
bp:dn=dm
goto ap
bm:dl=bD
goto bn
bo:dm=u
goto bp
as:bF= *_i32(a,uint32(v+4))
if uint32(bF)<uint32(as){goto bq
}
dp=as
br:if uint32(bF)<uint32(bb){goto bs
}
dq=dp
bt:at=dq
goto at
bq:dp=bF
goto br
bs:dq=as
goto bt
au:bG= *_i32(a,uint32(v+16))
if uint32(bG)<uint32(at){goto bu
}
dr=at
bv:if uint32(bG)<uint32(bb){goto bw
}
ds=dr
bx:bH=ds
goto av
bu:dr=bG
goto bv
bw:ds=at
goto bx
aw:d=bp
goto o
ax:ge=gc
goto ay
az:e=al+bq-d
goto aC
aA:gf=al-d
goto aB
aD:gg=al-e
goto aE
aF:jp=int64(*_u32(a,uint32(g)+24))
gh=jp
goto aG
aH:if d==0{goto by
}
au=bd
x=w
am=0
y=bc
a4=a3
bz:jq=int64(*_u32(a,uint32(b)+20))
if uint64(jq)<=uint64(a4){be=au
D=x
l=am
E=y
goto s
}
g1=int32(*_u8(a,uint32(au+8)))
if g1!=0{goto bA
}
bS=x
br=am
bB:dP=au+16
dQ=y+1
if br<d{au=dP
x=bS
am=br
y=dQ
a4=a4+1
goto bz
}
be=dP
D=bS
l=br
E=dQ
s:gi=l-d
if t!=0{goto bC
}
if e<=gi{O=D
p=l
k=E
goto c
}
b3=base.I32_wrap_i64(d+e)
bg=be
aC=D
j=E
cT=l
bD:hz= *_i32(a,uint32(b)+20)
if uint32(hz)<=uint32(j){O=aC
p=l
k=j
goto c
}
hA=int32(*_u8(a,uint32(bg+8)))
if hA==0{bh=aC
bt=cT
goto t
}
Fn13307(m,b,bg)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
gk=cT+1
if aC!=j{bh=aC
bt=gk
goto t
}
hC=int32(*_u8(a,uint32(b)+10))
if hC!=0{goto bE
}
bF:b5=j+1
L= *_i32(a,uint32(b)+20)
ej= *(*int32)(unsafe.Add(a,_consts[46]))
if ej==0{cc=L
goto u
}
aD= *(*int32)(unsafe.Add(a,_consts[47]))
b6=12
ek=ej*b6
el=ek-b6
hK=base.I32_div_u_s(el,b6)
if hK&1!=0{goto bG
}
hL= *_i32(a,uint32(aD))
if b==hL{goto bH
}
eo=L
bI:b8=eo
ep=aD+12
bJ:if uint32(el)<12{cc=b8
goto u
}
aE=b8
N=ep
bK:hM= *_i32(a,uint32(N))
if b==hM{goto bL
}
aF=aE
bM:hN= *_i32(a,uint32(N+12))
if b==hN{goto bN
}
cb=aF
bO:eu=N+24
if eu!=aD+ek{aE=cb
N=eu
goto bK
}
cc=cb
u:bh=cc
bt=gk
t:ev=j+1
if bt-d<e{bg=bg+16
aC=bh
j=ev
cT=bt
goto bD
}
O=bh
p=l
k=ev
c:if g==0{cW=p
goto v
}
ew= *_i32(a,uint32(g)+20)
if ew==0{cW=p
goto v
}
hO= *_i32(a,uint32(g)+8)
hP= *_i32(a,uint32(g)+16)
P=hP
cU=p
ex=ew
bP:hQ=int32(*_u8(a,uint32(P+8)))
if hQ!=0{goto bQ
}
cV=cU
bR:ez=ex-1
if ez!=0{P=P+(32-hO<<2&16)
cU=cV
ex=ez
goto bP
}
cW=cV
v:eA= *_i32(a,uint32(b)+20)
if uint32(eA)<=uint32(k){goto l
}
hV= *_i32(a,uint32(b)+16)
bi=hV+k<<4
aG=O
a6=cW
aH=k
eB=eA
bu=base.I64_extend_i32_u(k)
bS:hW=int32(*_u8(a,uint32(bi+8)))
if hW!=0{goto bT
}
eW=aG
gl=a6
cn=eB
bU:gm=bu+1
if uint64(gm)<uint64(base.I64_extend_i32_u(cn)){bi=bi+16
aG=eW
a6=gl
aH=aH+1
eB=cn
bu=gm
goto bS
}
goto l
by:be=bd
D=w
l=0
E=bc
goto s
bA:g2=Fn13302(m,c+24,au)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
if base.I64_extend_i32_u(x)==a4{goto bV
}
dO=x
bW:bS=dO
br=am+1
goto bB
bV:if am==a4{goto e
}
g4=int32(*_u8(a,uint32(b)+10))
if g4==0{goto e
}
bI=base.I32_wrap_i64(am)
dv= *(*int32)(unsafe.Add(a,_consts[46]))
if dv==0{goto e
}
z= *(*int32)(unsafe.Add(a,_consts[47]))
bJ=12
dw=dv*bJ
dx=dw-bJ
g5=base.I32_div_u_s(dx,bJ)
if g5&1==0{goto bX
}
dy=z
bY:if uint32(dx)<12{goto e
}
A=dy
bZ:g8= *_i32(a,uint32(A))
if g8!=b{goto w
}
dz=A+4
g9= *_i32(a,uint32(dz))
if g9!=y{goto w
}
*_i32(a,uint32(dz))=bI
w:ha= *_i32(a,uint32(A+12))
if ha!=b{goto x
}
dA=A+16
hb= *_i32(a,uint32(dA))
if hb!=y{goto x
}
*_i32(a,uint32(dA))=bI
x:dB=A+24
if dB!=z+dw{A=dB
goto bZ
}
e:bK=x+1
B= *_i32(a,uint32(b)+20)
dC= *(*int32)(unsafe.Add(a,_consts[46]))
if dC==0{bR=B
goto y
}
av= *(*int32)(unsafe.Add(a,_consts[47]))
bL=12
dD=dC*bL
dE=dD-bL
hc=base.I32_div_u_s(dE,bL)
if hc&1!=0{goto b0
}
hd= *_i32(a,uint32(av))
if b==hd{goto b1
}
dH=B
b2:bN=dH
dI=av+12
b3:if uint32(dE)<12{bR=bN
goto y
}
aw=bN
C=dI
b4:he= *_i32(a,uint32(C))
if b==he{goto b5
}
ax=aw
b6:hf= *_i32(a,uint32(C+12))
if b==hf{goto b7
}
bQ=ax
b8:dN=C+24
if dN!=av+dD{aw=bQ
C=dN
goto b4
}
bR=bQ
y:dO=bR
goto bW
bX:g6= *_i32(a,uint32(z))
if g6!=b{goto z
}
g7= *_i32(a,uint32(z)+4)
if g7!=y{goto z
}
*_i32(a,uint32(z)+4)=bI
z:dy=z+12
goto bY
b0:bN=B
dI=av
goto b3
b1:bM= *_i32(a,uint32(av)+4)
if uint32(bM)<uint32(B){goto b9
}
dF=B
ca:if uint32(bM)<uint32(bK){goto cb
}
dG=dF
cc:dH=dG
goto b2
b9:dF=bM
goto ca
cb:dG=B
goto cc
b5:bO= *_i32(a,uint32(C+4))
if uint32(bO)<uint32(aw){goto cd
}
dJ=aw
ce:if uint32(bO)<uint32(bK){goto cf
}
dK=dJ
cg:ax=dK
goto b6
cd:dJ=bO
goto ce
cf:dK=aw
goto cg
b7:bP= *_i32(a,uint32(C+16))
if uint32(bP)<uint32(ax){goto ch
}
dL=ax
ci:if uint32(bP)<uint32(bK){goto cj
}
dM=dL
ck:bQ=dM
goto b8
ch:dL=bP
goto ci
cj:dM=ax
goto ck
bC:if e<=gi{O=D
p=l
k=E
goto c
}
bT=base.I32_wrap_i64(d+e)
r=be
ay=D
bs=l
i=E
cl:hg= *_i32(a,uint32(b)+20)
if uint32(hg)<=uint32(i){O=ay
p=bs
k=i
goto c
}
hh=int32(*_u8(a,uint32(r+8)))
if hh==0{bf=ay
a5=bs
goto A
}
hi=int32(*_u8(a,uint32(r+9)))
if hi!=0{goto cm
}
cn:gj=bs+1
hk=Fn13302(m,t,r)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
Fn13307(m,b,r)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
if ay!=i{bf=ay
a5=gj
goto A
}
hn=int32(*_u8(a,uint32(b)+10))
if hn!=0{goto co
}
cp:bV=i+1
H= *_i32(a,uint32(b)+20)
dZ= *(*int32)(unsafe.Add(a,_consts[46]))
if dZ==0{b2=H
goto B
}
az= *(*int32)(unsafe.Add(a,_consts[47]))
bW=12
d0=dZ*bW
d1=d0-bW
hv=base.I32_div_u_s(d1,bW)
if hv&1!=0{goto cq
}
hw= *_i32(a,uint32(az))
if b==hw{goto cr
}
d4=H
cs:bY=d4
d5=az+12
ct:if uint32(d1)<12{b2=bY
goto B
}
aA=bY
I=d5
cu:hx= *_i32(a,uint32(I))
if b==hx{goto cv
}
aB=aA
cw:hy= *_i32(a,uint32(I+12))
if b==hy{goto cx
}
b1=aB
cy:ea=I+24
if ea!=az+d0{aA=b1
I=ea
goto cu
}
b2=b1
B:bf=b2
a5=gj
A:eb=i+1
if a5-d<e{r=r+16
ay=bf
bs=a5
i=eb
goto cl
}
O=bf
p=a5
k=eb
goto c
cm:dR= *_i32(a,uint32(r))
hj= *_i32(a,uint32(dR))
*_i32(a,uint32(dR))=hj+1
goto cn
co:dS= *(*int32)(unsafe.Add(a,_consts[46]))
if dS==0{goto C
}
F= *(*int32)(unsafe.Add(a,_consts[47]))
bU=12
dT=dS*bU
dU=dT-bU
ho=base.I32_div_u_s(dU,bU)
if ho&1==0{goto cz
}
dV=F
cA:if uint32(dU)<12{goto C
}
G=dV
cB:hr= *_i32(a,uint32(G))
if hr!=b{goto D
}
dW=G+4
hs= *_i32(a,uint32(dW))
if hs!=i{goto D
}
*_i32(a,uint32(dW))=bT
D:ht= *_i32(a,uint32(G+12))
if ht!=b{goto E
}
dX=G+16
hu= *_i32(a,uint32(dX))
if hu!=i{goto E
}
*_i32(a,uint32(dX))=bT
E:dY=G+24
if dY!=F+dT{G=dY
goto cB
}
C:goto cp
cz:hp= *_i32(a,uint32(F))
if hp!=b{goto F
}
hq= *_i32(a,uint32(F)+4)
if hq!=i{goto F
}
*_i32(a,uint32(F)+4)=bT
F:dV=F+12
goto cA
cq:bY=H
d5=az
goto ct
cr:bX= *_i32(a,uint32(az)+4)
if uint32(bX)<uint32(H){goto cC
}
d2=H
cD:if uint32(bX)<uint32(bV){goto cE
}
d3=d2
cF:d4=d3
goto cs
cC:d2=bX
goto cD
cE:d3=H
goto cF
cv:bZ= *_i32(a,uint32(I+4))
if uint32(bZ)<uint32(aA){goto cG
}
d6=aA
cH:if uint32(bZ)<uint32(bV){goto cI
}
d7=d6
cJ:aB=d7
goto cw
cG:d6=bZ
goto cH
cI:d7=aA
goto cJ
cx:b0= *_i32(a,uint32(I+16))
if uint32(b0)<uint32(aB){goto cK
}
d8=aB
cL:if uint32(b0)<uint32(bV){goto cM
}
d9=d8
cN:b1=d9
goto cy
cK:d8=b0
goto cL
cM:d9=aB
goto cN
bE:ec= *(*int32)(unsafe.Add(a,_consts[46]))
if ec==0{goto G
}
J= *(*int32)(unsafe.Add(a,_consts[47]))
b4=12
ed=ec*b4
ee=ed-b4
hD=base.I32_div_u_s(ee,b4)
if hD&1==0{goto cO
}
ef=J
cP:if uint32(ee)<12{goto G
}
K=ef
cQ:hG= *_i32(a,uint32(K))
if hG!=b{goto H
}
eg=K+4
hH= *_i32(a,uint32(eg))
if hH!=j{goto H
}
*_i32(a,uint32(eg))=b3
H:hI= *_i32(a,uint32(K+12))
if hI!=b{goto I
}
eh=K+16
hJ= *_i32(a,uint32(eh))
if hJ!=j{goto I
}
*_i32(a,uint32(eh))=b3
I:ei=K+24
if ei!=J+ed{K=ei
goto cQ
}
G:goto bF
cO:hE= *_i32(a,uint32(J))
if hE!=b{goto J
}
hF= *_i32(a,uint32(J)+4)
if hF!=j{goto J
}
*_i32(a,uint32(J)+4)=b3
J:ef=J+12
goto cP
bG:b8=L
ep=aD
goto bJ
bH:b7= *_i32(a,uint32(aD)+4)
if uint32(b7)<uint32(L){goto cR
}
em=L
cS:if uint32(b7)<uint32(b5){goto cT
}
en=em
cU:eo=en
goto bI
cR:em=b7
goto cS
cT:en=L
goto cU
bL:b9= *_i32(a,uint32(N+4))
if uint32(b9)<uint32(aE){goto cV
}
eq=aE
cW:if uint32(b9)<uint32(b5){goto cX
}
er=eq
cY:aF=er
goto bM
cV:eq=b9
goto cW
cX:er=aE
goto cY
bN:ca= *_i32(a,uint32(N+16))
if uint32(ca)<uint32(aF){goto cZ
}
es=aF
c0:if uint32(ca)<uint32(b5){goto c1
}
et=es
c2:cb=et
goto bO
cZ:es=ca
goto c0
c1:et=aF
goto c2
bQ:hR=int32(*_u8(a,uint32(P+9)))
if hR!=0{goto c3
}
c4:hT=Fn13302(m,c+24,P)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
cV=cU+1
goto bR
c3:ey= *_i32(a,uint32(P))
hS= *_i32(a,uint32(ey))
*_i32(a,uint32(ey))=hS+1
goto c4
bT:hX=Fn13302(m,c+24,bi)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
if base.I64_extend_i32_u(aG)==bu{goto c5
}
eV=aG
c6:ib= *_i32(a,uint32(b)+20)
eW=eV
gl=a6+1
cn=ib
goto bU
c5:if a6==bu{goto f
}
hZ=int32(*_u8(a,uint32(b)+10))
if hZ==0{goto f
}
cd=base.I32_wrap_i64(a6)
eC= *(*int32)(unsafe.Add(a,_consts[46]))
if eC==0{goto f
}
Q= *(*int32)(unsafe.Add(a,_consts[47]))
ce=12
eD=eC*ce
eE=eD-ce
h0=base.I32_div_u_s(eE,ce)
if h0&1==0{goto c7
}
eF=Q
c8:if uint32(eE)<12{goto f
}
R=eF
c9:h3= *_i32(a,uint32(R))
if h3!=b{goto K
}
eG=R+4
h4= *_i32(a,uint32(eG))
if h4!=aH{goto K
}
*_i32(a,uint32(eG))=cd
K:h5= *_i32(a,uint32(R+12))
if h5!=b{goto L
}
eH=R+16
h6= *_i32(a,uint32(eH))
if h6!=aH{goto L
}
*_i32(a,uint32(eH))=cd
L:eI=R+24
if eI!=Q+eD{R=eI
goto c9
}
f:cf=aG+1
S= *_i32(a,uint32(b)+20)
eJ= *(*int32)(unsafe.Add(a,_consts[46]))
if eJ==0{cm=S
goto M
}
aI= *(*int32)(unsafe.Add(a,_consts[47]))
cg=12
eK=eJ*cg
eL=eK-cg
h7=base.I32_div_u_s(eL,cg)
if h7&1!=0{goto da
}
h8= *_i32(a,uint32(aI))
if b==h8{goto db
}
eO=S
dc:ci=eO
eP=aI+12
dd:if uint32(eL)<12{cm=ci
goto M
}
aJ=ci
T=eP
de:h9= *_i32(a,uint32(T))
if b==h9{goto df
}
aK=aJ
dg:ia= *_i32(a,uint32(T+12))
if b==ia{goto dh
}
cl=aK
di:eU=T+24
if eU!=aI+eK{aJ=cl
T=eU
goto de
}
cm=cl
M:eV=cm
goto c6
c7:h1= *_i32(a,uint32(Q))
if h1!=b{goto N
}
h2= *_i32(a,uint32(Q)+4)
if h2!=aH{goto N
}
*_i32(a,uint32(Q)+4)=cd
N:eF=Q+12
goto c8
da:ci=S
eP=aI
goto dd
db:ch= *_i32(a,uint32(aI)+4)
if uint32(ch)<uint32(S){goto dj
}
eM=S
dk:if uint32(ch)<uint32(cf){goto dl
}
eN=eM
dm:eO=eN
goto dc
dj:eM=ch
goto dk
dl:eN=S
goto dm
df:cj= *_i32(a,uint32(T+4))
if uint32(cj)<uint32(aJ){goto dn
}
eQ=aJ
do:if uint32(cj)<uint32(cf){goto dp
}
eR=eQ
dq:aK=eR
goto dg
dn:eQ=cj
goto do
dp:eR=aJ
goto dq
dh:ck= *_i32(a,uint32(T+16))
if uint32(ck)<uint32(aK){goto dr
}
eS=aK
ds:if uint32(ck)<uint32(cf){goto dt
}
eT=eS
du:cl=eT
goto di
dr:eS=ck
goto ds
dt:eT=aK
goto du
aI:aa=bd
aO=w
n=0
ab=bc
goto p
aK:eX= *_i32(a,uint32(s+24))
if eX==0{goto dv
}
ig=Fn13285(m,c+24,eX,s)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
dw:if base.I64_extend_i32_u(U)==a7{goto dx
}
fh=U
dy:cy=fh
bv=an+1
goto aL
dv:id=Fn13302(m,c+24,s)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
goto dw
dx:if an==a7{goto g
}
ii=int32(*_u8(a,uint32(b)+10))
if ii==0{goto g
}
co=base.I32_wrap_i64(an)
eY= *(*int32)(unsafe.Add(a,_consts[46]))
if eY==0{goto g
}
W= *(*int32)(unsafe.Add(a,_consts[47]))
cp=12
eZ=eY*cp
e0=eZ-cp
ij=base.I32_div_u_s(e0,cp)
if ij&1==0{goto dz
}
e1=W
dA:if uint32(e0)<12{goto g
}
X=e1
dB:im= *_i32(a,uint32(X))
if im!=b{goto O
}
e2=X+4
in= *_i32(a,uint32(e2))
if in!=V{goto O
}
*_i32(a,uint32(e2))=co
O:io= *_i32(a,uint32(X+12))
if io!=b{goto P
}
e3=X+16
ip= *_i32(a,uint32(e3))
if ip!=V{goto P
}
*_i32(a,uint32(e3))=co
P:e4=X+24
if e4!=W+eZ{X=e4
goto dB
}
g:cq=U+1
Y= *_i32(a,uint32(b)+20)
e5= *(*int32)(unsafe.Add(a,_consts[46]))
if e5==0{cx=Y
goto Q
}
aL= *(*int32)(unsafe.Add(a,_consts[47]))
cr=12
e6=e5*cr
e7=e6-cr
iq=base.I32_div_u_s(e7,cr)
if iq&1!=0{goto dC
}
ir= *_i32(a,uint32(aL))
if b==ir{goto dD
}
fa=Y
dE:ct=fa
fb=aL+12
dF:if uint32(e7)<12{cx=ct
goto Q
}
aM=ct
Z=fb
dG:is= *_i32(a,uint32(Z))
if b==is{goto dH
}
aN=aM
dI:it= *_i32(a,uint32(Z+12))
if b==it{goto dJ
}
cw=aN
dK:fg=Z+24
if fg!=aL+e6{aM=cw
Z=fg
goto dG
}
cx=cw
Q:fh=cx
goto dy
dz:ik= *_i32(a,uint32(W))
if ik!=b{goto R
}
il= *_i32(a,uint32(W)+4)
if il!=V{goto R
}
*_i32(a,uint32(W)+4)=co
R:e1=W+12
goto dA
dC:ct=Y
fb=aL
goto dF
dD:cs= *_i32(a,uint32(aL)+4)
if uint32(cs)<uint32(Y){goto dL
}
e8=Y
dM:if uint32(cs)<uint32(cq){goto dN
}
e9=e8
dO:fa=e9
goto dE
dL:e8=cs
goto dM
dN:e9=Y
goto dO
dH:cu= *_i32(a,uint32(Z+4))
if uint32(cu)<uint32(aM){goto dP
}
fc=aM
dQ:if uint32(cu)<uint32(cq){goto dR
}
fd=fc
dS:aN=fd
goto dI
dP:fc=cu
goto dQ
dR:fd=aM
goto dS
dJ:cv= *_i32(a,uint32(Z+16))
if uint32(cv)<uint32(aN){goto dT
}
fe=aN
dU:if uint32(cv)<uint32(cq){goto dV
}
ff=fe
dW:cw=ff
goto dK
dT:fe=cv
goto dU
dV:ff=aN
goto dW
aM:if e<=gn{ac=aa
q=n
o=ab
goto b
}
h=aa
bw=n
bj=ab
dX:iu= *_i32(a,uint32(b)+20)
if uint32(iu)<=uint32(bj){ac=h
q=bw
o=bj
goto b
}
iv=int32(*_u8(a,uint32(h+8)))
if iv!=0{goto dY
}
bx=bw
dZ:fm=h+32
fn=bj+1
if bx-d<e{h=fm
bw=bx
bj=fn
goto dX
}
ac=fm
q=bx
o=fn
goto b
dY:iw=int32(*_u8(a,uint32(h+9)))
if iw!=0{goto d0
}
d1:fl= *_i32(a,uint32(h+24))
if fl==0{goto d2
}
iA=Fn13285(m,t,fl,h)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
d3:Fn13308(m,b,h)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
bx=bw+1
goto dZ
d0:fk= *_i32(a,uint32(h))
ix= *_i32(a,uint32(fk))
*_i32(a,uint32(fk))=ix+1
goto d1
d2:iy=Fn13302(m,t,h)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
goto d3
aO:Fn13308(m,b,aP)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
cY=cX+1
goto aP
aQ:cB=ad
fw=aQ
goto aT
aR:cA= *_i32(a,uint32(aQ)+4)
if uint32(cA)<uint32(ad){goto d4
}
ft=ad
d5:if uint32(cA)<uint32(aO){goto d6
}
fu=ft
d7:fv=fu
goto aS
d4:ft=cA
goto d5
d6:fu=ad
goto d7
aV:cC= *_i32(a,uint32(ae+4))
if uint32(cC)<uint32(aR){goto d8
}
fx=aR
d9:if uint32(cC)<uint32(aO){goto ea
}
fy=fx
eb:aS=fy
goto aW
d8:fx=cC
goto d9
ea:fy=aR
goto eb
aX:cD= *_i32(a,uint32(ae+16))
if uint32(cD)<uint32(aS){goto ec
}
fz=aS
ed:if uint32(cD)<uint32(aO){goto ee
}
fA=fz
ef:cE=fA
goto aY
ec:fz=cD
goto ed
ee:fA=aS
goto ef
a0:iN=int32(*_u8(a,uint32(af+9)))
if iN!=0{goto eg
}
eh:iP=Fn13302(m,c+24,af)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
c0=cZ+1
goto a1
eg:fE= *_i32(a,uint32(af))
iO= *_i32(a,uint32(fE))
*_i32(a,uint32(fE))=iO+1
goto eh
a3:fI= *_i32(a,uint32(ag+24))
if fI==0{goto ei
}
iU=Fn13285(m,c+24,fI,ag)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
ej:if base.I64_extend_i32_u(aU)==by{goto ek
}
f2=aU
el:i8= *_i32(a,uint32(b)+20)
cQ=i8
gp=a8+1
f3=f2
goto a4
ei:iS=Fn13302(m,c+24,ag)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
goto ej
ek:if a8==by{goto h
}
iW=int32(*_u8(a,uint32(b)+10))
if iW==0{goto h
}
cG=base.I32_wrap_i64(a8)
fJ= *(*int32)(unsafe.Add(a,_consts[46]))
if fJ==0{goto h
}
ah= *(*int32)(unsafe.Add(a,_consts[47]))
cH=12
fK=fJ*cH
fL=fK-cH
iX=base.I32_div_u_s(fL,cH)
if iX&1==0{goto em
}
fM=ah
en:if uint32(fL)<12{goto h
}
ai=fM
eo:i0= *_i32(a,uint32(ai))
if i0!=b{goto S
}
fN=ai+4
i1= *_i32(a,uint32(fN))
if i1!=aT{goto S
}
*_i32(a,uint32(fN))=cG
S:i2= *_i32(a,uint32(ai+12))
if i2!=b{goto T
}
fO=ai+16
i3= *_i32(a,uint32(fO))
if i3!=aT{goto T
}
*_i32(a,uint32(fO))=cG
T:fP=ai+24
if fP!=ah+fK{ai=fP
goto eo
}
h:cI=aU+1
aj= *_i32(a,uint32(b)+20)
fQ= *(*int32)(unsafe.Add(a,_consts[46]))
if fQ==0{cP=aj
goto U
}
aV= *(*int32)(unsafe.Add(a,_consts[47]))
cJ=12
fR=fQ*cJ
fS=fR-cJ
i4=base.I32_div_u_s(fS,cJ)
if i4&1!=0{goto ep
}
i5= *_i32(a,uint32(aV))
if b==i5{goto eq
}
fV=aj
er:cL=fV
fW=aV+12
es:if uint32(fS)<12{cP=cL
goto U
}
aW=cL
ak=fW
et:i6= *_i32(a,uint32(ak))
if b==i6{goto eu
}
aX=aW
ev:i7= *_i32(a,uint32(ak+12))
if b==i7{goto ew
}
cO=aX
ex:f1=ak+24
if f1!=aV+fR{aW=cO
ak=f1
goto et
}
cP=cO
U:f2=cP
goto el
em:iY= *_i32(a,uint32(ah))
if iY!=b{goto V
}
iZ= *_i32(a,uint32(ah)+4)
if iZ!=aT{goto V
}
*_i32(a,uint32(ah)+4)=cG
V:fM=ah+12
goto en
ep:cL=aj
fW=aV
goto es
eq:cK= *_i32(a,uint32(aV)+4)
if uint32(cK)<uint32(aj){goto ey
}
fT=aj
ez:if uint32(cK)<uint32(cI){goto eA
}
fU=fT
eB:fV=fU
goto er
ey:fT=cK
goto ez
eA:fU=aj
goto eB
eu:cM= *_i32(a,uint32(ak+4))
if uint32(cM)<uint32(aW){goto eC
}
fX=aW
eD:if uint32(cM)<uint32(cI){goto eE
}
fY=fX
eF:aX=fY
goto ev
eC:fX=cM
goto eD
eE:fY=aW
goto eF
ew:cN= *_i32(a,uint32(ak+16))
if uint32(cN)<uint32(aX){goto eG
}
fZ=aX
eH:if uint32(cN)<uint32(cI){goto eI
}
f0=fZ
eJ:cO=f0
goto ex
eG:fZ=cN
goto eH
eI:f0=aX
goto eJ
a5:Fn13315(m,b)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
Fn13313(m,c+24)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
f5=0
Fn13876(m,f5,8730411,f5)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
goto j
goto j
}
func Fn9262(m*base.Module,l0 int32,l1 int32){a:=m.M
var bV,dT,j,bW,dU,aH,dV,dW,bX,bY,dX,g,aI,dY,dZ,bZ int32
var b0,d0,h,aJ,d1,b1,d2,d3,b2,b3,b4,d4,d5,aK,d6,d7 int32
var d8,d9,ea,eb,ab,b5,k,u,ac,o,c,b6,b7,b8,ec,b9 int32
var ed,aL,ad,ee,aM,aN,aO,ca,cb,cc,aP,cd,aQ,ce,ef,eg int32
var aR,eh,q,cf,v,aS,w,cg,ch,ci,K,aT,aw,ei,L,cj int32
var ej,ek,ck,el,cl,aU,aV,aW,aX,cm,em,aY,cn,aZ,G,ae int32
var en,eo,co,cp,ep,eq,cq,N,a0,er,es,cr,et,eu,ev,a1 int32
var ew,ex,b,ey,cs,af,ax,ct,l,ez,eA,eB,eC,eD,eE,eF int32
var eG,ay,O,ag,eH,cu,eI,eJ,eK,eL,az,eM,cv,P,cw,d int32
var i,eN,eO,cx,a2,cy,cz,eP,cA,eQ,a3,ah,eR,a4,a5,a6 int32
var cB,cC,cD,a7,cE,a8,cF,a9,eS,r,cG,x,ba,y,cH,cI int32
var cJ,Q,bb,aA,eT,R,cK,eU,eV,cL,eW,cM,bc,bd,be,bf int32
var cN,eX,bg,cO,bh,H,ai,eY,eZ,cP,cQ,e0,e1,cR,S,aj int32
var e2,e3,e4,e5,e6,bi,T,ak,e7,cS,e8,e9,fa,fb,aB,fc int32
var cT,bj,fd,fe,ff,al,cU,n,z,am,A,e,cV,cW,cX,fg int32
var cY,fh,bk,an,fi,bl,bm,bn,cZ,c0,c1,bo,c2,bp,c3,fj int32
var fk,bq,fl,s,c4,B,br,C,c5,c6,c7,U,bs,aC,fm,V int32
var c8,fn,fo,c9,fp,da,bt,bu,bv,bw,db,fq,bx,dc,by,I int32
var ao,fr,fs,dd,de,ft,fu,df,W,bz,bA,dg,fv,dh,ap,aD int32
var bB,fw,di,fx,fy,D,dj,f,p,dk,fz,fA,dl,bC,dm,dn int32
var fB,do,fC,bD,aq,fD,bE,bF,bG,dp,dq,dr,bH,ds,bI,dt int32
var bJ,fE,t,du,E,bK,F,dv,dw,dx,X,bL,aE,fF,Y,dy int32
var fG,fH,dz,fI,dA,bM,bN,bO,bP,dB,fJ,bQ,dC,bR,J,ar int32
var fK,fL,dD,dE,fM,fN,dF,Z,as,fO,bS,dG,fP,fQ,dH,aF int32
var aa,at,fR,dI,fS,fT,fU,fV,aG,fW,dJ,fX,fY,fZ,f0,au int32
var f1,f2,f3,f4,dK,dL,f5,f6,dM,dN,dO,dP,dQ,dR,f7 int32
var f8,av,bT,dS,bU int64
_,_,_,_=d9,eu,fY,f5
bV=0
dT=m.G0
j=dT-32
m.G0=j
*_i64(a,uint32(j)+24)=9223372036854775807
bW= *_i32(a,uint32(l0)+28)
if bW&-2!=2{goto B
}
aH=l0+48
dV=int32(*_u8(a,uint32(l0)+56))
if dV==6{goto C
}
bX=1
bY=Fn11520(m,aH,bX)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if bY==0{dM=bX
dN=aH
goto q
}
g=bY
D:aI=l0- -64
dY=int32(*_u8(a,uint32(l0)+72))
if dY==6{goto E
}
bZ=2
b0=Fn11520(m,aI,bZ)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if b0==0{dM=bZ
dN=aI
goto q
}
h=b0
F:if bW==2{goto l
}
aJ=l0+80
d1=int32(*_u8(a,uint32(l0)+88))
if d1==4{goto G
}
b1=3
d2=Fn11526(m,aJ,j+24,b1)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if d2!=0{goto l
}
b2=b1
b3=aJ
b4=9
H:dO=b4
dP=b2
dQ=b3
dR=0
I:Fn11503(m,dO,dP,0,dR,dQ)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
b:m.G0=j+32
return
q:dO=9
dP=dM
dQ=dN
dR=4
goto I
l:d4= *_i32(a,uint32(g)+16)
if d4==0{goto J
}
aK=Fn13254(m)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aK
av= *_i64(a,uint32(j)+24)
d7= *_i32(a,uint32(h)+16)
if d7==0{goto K
}
if 2<=av{goto L
}
if av<0{goto M
}
*_i32(a,uint32(j)+8)=h
f2=int32(*_u8(a,uint32(h)+4))
if f2&64==0{goto N
}
dK=aK
dL=6
O: *_i32(a,uint32(j)+16)=dL
f5=Fn13300(m,dK,0,j+8)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
goto b
B:Fn11502(m,2,3)
a=m.M
dU=m.ExcPending
if dU==0{b2=bV
b3=bV
b4=1
goto H
}
a:return
C:dW= *_i32(a,uint32(aH))
g=dW
goto D
E:dZ= *_i32(a,uint32(aI))
h=dZ
goto F
G:f8= *_i64(a,uint32(aJ))
*_i64(a,uint32(j)+24)=f8
goto l
J:Fn11511(m,1,8553261,0)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
goto b
K:if av<0{goto b
}
*_i32(a,uint32(j)+16)=6
d8= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(j)+8)=d8
d9=Fn13300(m,aK,0,j+8)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
goto b
L:eb=m.G0
ab=eb-16
m.G0=ab
b5=20
k=g+b5
u=h+b5
ac= *_i32(a,uint32(h)+16)
o=u+ac
c= *_i32(a,uint32(g)+16)
switch c{case 0:a1=u
goto m
case 1:goto P
default:}
if uint32(ac)<uint32(c){goto i
}
if base.B2i32(8<uint32(c))&base.B2i32(1024<=uint32(ac))!=0{goto Q
}
if ac-c<0{goto i
}
b6=c-2
b7=o-c
b8=1
ec=int32(*_i8(a,uint32(g)+20))
b9=c-b8
ed=int32(*_u8(a,uint32(k+b9)))
aL=u
R:ad=Fn37982(m,aL,ec,b7+b8-aL)
a=m.M
if ad==0{goto i
}
ee=int32(*_u8(a,uint32(ad+b9)))
if ee==ed{goto S
}
T:ce=ad+1
if uint32(ce)<=uint32(b7){aL=ce
goto R
}
i: *_i32(a,uint32(ab))=h
er=int32(*_u8(a,uint32(h)+4))
if er&64!=0{goto U
}
es= *_i32(a,uint32(h))
*_i32(a,uint32(h))=es+1
cr=262
V: *_i32(a,uint32(ab)+8)=cr
et= *_i32(a,uint32(l1))
eu=Fn13302(m,et,ab)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
r:m.G0=ab+16
goto b
m:ew= *_i32(a,uint32(l1))
Fn13263(m,ew)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
b= *_i32(a,uint32(l1))
ey= *_i32(a,uint32(b)+16)
cs= *_i32(a,uint32(b)+20)
af=u
ax=a1
ct=ey+cs<<4
l=cs
bT=av
W:ez= *(*int32)(unsafe.Add(a,_consts[49]))
if ez!=0{goto X
}
eC= *_i32(a,uint32(b)+28)
if uint32(eC)<=uint32(l){goto Y
}
ay=ct
Z:O=ax-af
if 2<=uint32(O){goto aa
}
if af==ax{goto ab
}
eK=int32(*_u8(a,uint32(af)))
eL= *_i32(a,uint32(eK<<2)+uint32(_consts[50]))
az=eL
s: *_i32(a,uint32(ay))=az
eM= *_i32(a,uint32(az)+4)
if eM&64!=0{goto ac
}
cv=262
ad: *_i32(a,uint32(ay)+8)=cv
P=l+1
cw=ay+16
d= *_i32(a,uint32(g)+16)
i=ax+d
switch d{case 0:aj=i
goto n
case 1:goto ae
default:}
cx=o-i
if uint32(cx)<uint32(d){goto c
}
if base.B2i32(1023<uint32(cx))&base.B2i32(9<=uint32(d))==0{goto af
}
a9=0
eS=m.G0
r=eS-1024
m.G0=r
cG=d-1
if uint32(o-i)<=uint32(cG){goto ag
}
x=d+1
ba= -1024
ah:y=r+ba
*_i32(a,uint32(y+1052))=x
*_i32(a,uint32(y+1048))=x
*_i32(a,uint32(y+1044))=x
*_i32(a,uint32(y+1040))=x
*_i32(a,uint32(y+1036))=x
*_i32(a,uint32(y+1032))=x
*_i32(a,uint32(y+1028))=x
*_i32(a,uint32(y+1024))=x
cH=ba+32
if cH!=0{ba=cH
goto ah
}
cI=3
cJ=d&cI
if uint32(cI)<=uint32(cG){goto ai
}
bd=a9
aj:be=d-bd
bf=k+bd
cN=cJ
ak:eX=int32(*_u8(a,uint32(bf)))
*_i32(a,uint32(r+eX<<2))=be
bg=1
cO=cN-bg
if cO!=0{be=be-bg
bf=bf+bg
cN=cO
goto ak
}
al:bh=o-d
if uint32(bh)<uint32(i){goto am
}
H=i
an:ai=0
ao:eY=int32(*_u8(a,uint32(k+ai)))
eZ=int32(*_u8(a,uint32(H+ai)))
if eY!=eZ{goto ap
}
cP=ai+1
if d!=cP{ai=cP
goto ao
}
S=H
d:m.G0=r+1024
aj=S
n:if aj==0{goto c
}
if 2<bT{af=i
ax=aj
ct=cw
l=P
bT=bT-1
goto W
}
c:e2= *_i32(a,uint32(b)+28)
if uint32(e2)<=uint32(P){goto aq
}
bi=cw
ar:T=o-i
if 2<=uint32(T){goto as
}
if i==o{goto at
}
fa=int32(*_u8(a,uint32(i)))
fb= *_i32(a,uint32(fa<<2)+uint32(_consts[50]))
aB=fb
t: *_i32(a,uint32(bi))=aB
fc= *_i32(a,uint32(aB)+4)
if fc&64!=0{goto au
}
cT=262
av: *_i32(a,uint32(bi)+8)=cT
bj=l+2
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(bj)
*_i32(a,uint32(b)+32)=0
fd= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=bj
fe= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=fe+(bj-fd)
goto r
u:if a0!=0{a1=a0
goto m
}
goto i
Q:aR=0
eh=m.G0
q=eh-1024
m.G0=q
cf=c-1
if uint32(o-u)<=uint32(cf){goto aw
}
v=c+1
aS= -1024
ax:w=q+aS
*_i32(a,uint32(w+1052))=v
*_i32(a,uint32(w+1048))=v
*_i32(a,uint32(w+1044))=v
*_i32(a,uint32(w+1040))=v
*_i32(a,uint32(w+1036))=v
*_i32(a,uint32(w+1032))=v
*_i32(a,uint32(w+1028))=v
*_i32(a,uint32(w+1024))=v
cg=aS+32
if cg!=0{aS=cg
goto ax
}
ch=3
ci=c&ch
if uint32(ch)<=uint32(cf){goto ay
}
aV=aR
az:aW=c-aV
aX=k+aV
cm=ci
aA:em=int32(*_u8(a,uint32(aX)))
*_i32(a,uint32(q+em<<2))=aW
aY=1
cn=cm-aY
if cn!=0{aW=aW-aY
aX=aX+aY
cm=cn
goto aA
}
aB:aZ=o-c
if uint32(aZ)<uint32(u){goto aC
}
G=u
aD:ae=0
aE:en=int32(*_u8(a,uint32(k+ae)))
eo=int32(*_u8(a,uint32(G+ae)))
if en!=eo{goto aF
}
co=ae+1
if c!=co{ae=co
goto aE
}
N=G
e:m.G0=q+1024
a0=N
goto u
P:ef=int32(*_i8(a,uint32(k)))
eg=Fn37982(m,u,ef,ac)
a=m.M
a0=eg
goto u
S:aM=0
if b6==aM{aQ=aM
goto v
}
aN=g+21
aO=ad+1
ca=b6
aG:cb=int32(*_u8(a,uint32(aN)))
cc=int32(*_u8(a,uint32(aO)))
if cb==cc{goto aH
}
aQ=cb-cc
v:if aQ==0{a1=ad
goto m
}
goto T
aH:aP=1
cd=ca-aP
if cd!=0{aN=aN+aP
aO=aO+aP
ca=cd
goto aG
}
aQ=aM
goto v
aw:N=aR
goto e
ay:K=c
aT=aR
aI:aw=k+aT
ei=int32(*_u8(a,uint32(aw)))
L=2
*_i32(a,uint32(q+ei<<(uint(L)%32)))=K
cj=1
ej=int32(*_u8(a,uint32(aw+cj)))
*_i32(a,uint32(q+ej<<(uint(L)%32)))=K-cj
ek=int32(*_u8(a,uint32(aw+L)))
*_i32(a,uint32(q+ek<<(uint(L)%32)))=K-L
ck=3
el=int32(*_u8(a,uint32(aw+ck)))
*_i32(a,uint32(q+el<<(uint(L)%32)))=K-ck
cl=4
aU=aT+cl
if c&-4!=aU{K=K-cl
aT=aU
goto aI
}
if ci==0{goto aB
}
aV=aU
goto az
aC:N=0
goto e
aJ:N=cp
goto e
aF:if c==ae{goto aK
}
cp=0
if G==aZ{N=cp
goto e
}
ep=int32(*_u8(a,uint32(G+c)))
eq= *_i32(a,uint32(q+ep<<2))
cq=G+eq
if uint32(cq)<=uint32(aZ){G=cq
goto aD
}
goto aJ
aK:N=G
goto e
U:cr=6
goto V
X: *_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(l)
eA= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=l
eB= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=eB+(l-eA)
goto r
Y: *_i64(a,uint32(b)+40)=base.I64_extend_i32_u(l)
eD= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=l
eE= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=eE+(l-eD)
Fn13261(m,b)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG= *_i32(a,uint32(b)+16)
ay=eG+l<<4
goto Z
aa:ag=Fn11465(m,O,1,24)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
*_i32(a,uint32(ag)+16)=O
*_i64(a,uint32(ag)+8)=0
*_i64(a,uint32(ag))=94489280513
cu=ag+20
if O!=0{goto aL
}
aM:eI=0
*_u8(a,uint32(O+cu))=uint8(eI)
az=ag
goto s
aL:base.MemoryCopy(m,cu,af,O)
goto aM
ab:eJ= *(*int32)(unsafe.Add(a,_consts[48]))
az=eJ
goto s
ac:cv=6
goto ad
ae:eN=int32(*_i8(a,uint32(k)))
eO=Fn37982(m,i,eN,o-i)
a=m.M
aj=eO
goto n
af:a2=o-d
if uint32(a2)<uint32(i){goto c
}
cy=d-2
cz=1
eP=int32(*_i8(a,uint32(k)))
cA=d-cz
eQ=int32(*_u8(a,uint32(k+cA)))
a3=i
aN:ah=Fn37982(m,a3,eP,a2+cz-a3)
a=m.M
if ah==0{goto c
}
eR=int32(*_u8(a,uint32(ah+cA)))
if eR==eQ{goto aO
}
aP:cF=ah+1
if uint32(cF)<=uint32(a2){a3=cF
goto aN
}
goto c
aO:a4=0
if cy==a4{a8=a4
goto w
}
a5=g+21
a6=ah+1
cB=cy
aQ:cC=int32(*_u8(a,uint32(a5)))
cD=int32(*_u8(a,uint32(a6)))
if cC==cD{goto aR
}
a8=cC-cD
w:if a8==0{aj=ah
goto n
}
goto aP
aR:a7=1
cE=cB-a7
if cE!=0{a5=a5+a7
a6=a6+a7
cB=cE
goto aQ
}
a8=a4
goto w
ag:S=a9
goto d
ai:Q=d
bb=a9
aS:aA=k+bb
eT=int32(*_u8(a,uint32(aA)))
R=2
*_i32(a,uint32(r+eT<<(uint(R)%32)))=Q
cK=1
eU=int32(*_u8(a,uint32(aA+cK)))
*_i32(a,uint32(r+eU<<(uint(R)%32)))=Q-cK
eV=int32(*_u8(a,uint32(aA+R)))
*_i32(a,uint32(r+eV<<(uint(R)%32)))=Q-R
cL=3
eW=int32(*_u8(a,uint32(aA+cL)))
*_i32(a,uint32(r+eW<<(uint(R)%32)))=Q-cL
cM=4
bc=bb+cM
if d&-4!=bc{Q=Q-cM
bb=bc
goto aS
}
if cJ==0{goto al
}
bd=bc
goto aj
am:S=0
goto d
aT:S=cQ
goto d
ap:if d==ai{goto aU
}
cQ=0
if H==bh{S=cQ
goto d
}
e0=int32(*_u8(a,uint32(H+d)))
e1= *_i32(a,uint32(r+e0<<2))
cR=H+e1
if uint32(cR)<=uint32(bh){H=cR
goto an
}
goto aT
aU:S=H
goto d
aq: *_i64(a,uint32(b)+40)=base.I64_extend_i32_u(P)
e3= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=P
e4= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=e4+(P-e3)
Fn13261(m,b)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
e6= *_i32(a,uint32(b)+16)
bi=e6+P<<4
goto ar
as:ak=Fn11465(m,T,1,24)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
*_i32(a,uint32(ak)+16)=T
*_i64(a,uint32(ak)+8)=0
*_i64(a,uint32(ak))=94489280513
cS=ak+20
if T!=0{goto aV
}
aW:e8=0
*_u8(a,uint32(T+cS))=uint8(e8)
aB=ak
goto t
aV:base.MemoryCopy(m,cS,i,T)
goto aW
at:e9= *(*int32)(unsafe.Add(a,_consts[48]))
aB=e9
goto t
au:cT=6
goto av
M:ff=m.G0
al=ff-16
m.G0=al
cU=20
n=g+cU
z=h+cU
am= *_i32(a,uint32(h)+16)
A=z+am
e= *_i32(a,uint32(g)+16)
switch e{case 0:bA=z
goto o
case 1:goto aX
default:}
if uint32(am)<uint32(e){goto f
}
if base.B2i32(8<uint32(e))&base.B2i32(1024<=uint32(am))!=0{goto aY
}
if am-e<0{goto f
}
cV=e-2
cW=A-e
cX=1
fg=int32(*_i8(a,uint32(g)+20))
cY=e-cX
fh=int32(*_u8(a,uint32(n+cY)))
bk=z
aZ:an=Fn37982(m,bk,fg,cW+cX-bk)
a=m.M
if an==0{goto f
}
fi=int32(*_u8(a,uint32(an+cY)))
if fi==fh{goto a0
}
a1:c3=an+1
if uint32(c3)<=uint32(cW){bk=c3
goto aZ
}
f:m.G0=al+16
goto b
o:dg=Fn11449(m)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
*_i32(a,uint32(dg))=z
dh=bA
ap=1
aD=dg
bB=64
a2:fw= *(*int32)(unsafe.Add(a,_consts[49]))
if fw!=0{au=aD
goto j
}
if uint32(bB)<=uint32(ap){goto a3
}
D=aD
dj=bB
a4:f= *_i32(a,uint32(g)+16)
p=dh+f
*_i32(a,uint32(D+ap<<2))=p
dk=ap+1
switch f{case 0:as=p
goto p
case 1:goto a5
default:}
dl=A-p
if uint32(dl)<uint32(f){goto k
}
if base.B2i32(1023<uint32(dl))&base.B2i32(9<=uint32(f))==0{goto a6
}
bJ=0
fE=m.G0
t=fE-1024
m.G0=t
du=f-1
if uint32(A-p)<=uint32(du){goto a7
}
E=f+1
bK= -1024
a8:F=t+bK
*_i32(a,uint32(F+1052))=E
*_i32(a,uint32(F+1048))=E
*_i32(a,uint32(F+1044))=E
*_i32(a,uint32(F+1040))=E
*_i32(a,uint32(F+1036))=E
*_i32(a,uint32(F+1032))=E
*_i32(a,uint32(F+1028))=E
*_i32(a,uint32(F+1024))=E
dv=bK+32
if dv!=0{bK=dv
goto a8
}
dw=3
dx=f&dw
if uint32(dw)<=uint32(du){goto a9
}
bN=bJ
ba:bO=f-bN
bP=n+bN
dB=dx
bb:fJ=int32(*_u8(a,uint32(bP)))
*_i32(a,uint32(t+fJ<<2))=bO
bQ=1
dC=dB-bQ
if dC!=0{bO=bO-bQ
bP=bP+bQ
dB=dC
goto bb
}
bc:bR=A-f
if uint32(bR)<uint32(p){goto bd
}
J=p
be:ar=0
bf:fK=int32(*_u8(a,uint32(n+ar)))
fL=int32(*_u8(a,uint32(J+ar)))
if fK!=fL{goto bg
}
dD=ar+1
if f!=dD{ar=dD
goto bf
}
Z=J
g:m.G0=t+1024
as=Z
p:if as!=0{dh=as
ap=dk
aD=D
bB=dj
goto a2
}
k:dS=av+base.I64_extend_i32_u(dk)
if dS<=0{au=D
goto j
}
fO= *(*int32)(unsafe.Add(a,_consts[49]))
if fO!=0{au=D
goto j
}
bS=D
bU=1
bh:dG=bS+4
fP= *_i32(a,uint32(dG))
fQ= *_i32(a,uint32(g)+16)
dH=fP-fQ
aF= *_i32(a,uint32(bS))
aa=dH-aF
if 2<=uint32(aa){goto bi
}
if aF==dH{goto bj
}
fU=int32(*_u8(a,uint32(aF)))
fV= *_i32(a,uint32(fU<<2)+uint32(_consts[50]))
aG=fV
x: *_i32(a,uint32(al))=aG
fW= *_i32(a,uint32(aG)+4)
if fW&64!=0{goto bk
}
dJ=262
bl: *_i32(a,uint32(al)+8)=dJ
fX= *_i32(a,uint32(l1))
fY=Fn13302(m,fX,al)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if dS<=bU{au=D
goto j
}
f0= *(*int32)(unsafe.Add(a,_consts[49]))
if f0==0{bS=dG
bU=bU+1
goto bh
}
au=D
j:Fn11415(m,au)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
goto f
y:if bz==0{goto f
}
bA=bz
goto o
aY:bq=0
fl=m.G0
s=fl-1024
m.G0=s
c4=e-1
if uint32(A-z)<=uint32(c4){goto bm
}
B=e+1
br= -1024
bn:C=s+br
*_i32(a,uint32(C+1052))=B
*_i32(a,uint32(C+1048))=B
*_i32(a,uint32(C+1044))=B
*_i32(a,uint32(C+1040))=B
*_i32(a,uint32(C+1036))=B
*_i32(a,uint32(C+1032))=B
*_i32(a,uint32(C+1028))=B
*_i32(a,uint32(C+1024))=B
c5=br+32
if c5!=0{br=c5
goto bn
}
c6=3
c7=e&c6
if uint32(c6)<=uint32(c4){goto bo
}
bu=bq
bp:bv=e-bu
bw=n+bu
db=c7
bq:fq=int32(*_u8(a,uint32(bw)))
*_i32(a,uint32(s+fq<<2))=bv
bx=1
dc=db-bx
if dc!=0{bv=bv-bx
bw=bw+bx
db=dc
goto bq
}
br:by=A-e
if uint32(by)<uint32(z){goto bs
}
I=z
bt:ao=0
bu:fr=int32(*_u8(a,uint32(n+ao)))
fs=int32(*_u8(a,uint32(I+ao)))
if fr!=fs{goto bv
}
dd=ao+1
if e!=dd{ao=dd
goto bu
}
W=I
h:m.G0=s+1024
bz=W
goto y
aX:fj=int32(*_i8(a,uint32(n)))
fk=Fn37982(m,z,fj,am)
a=m.M
bz=fk
goto y
a0:bl=0
if cV==bl{bp=bl
goto z
}
bm=g+21
bn=an+1
cZ=cV
bw:c0=int32(*_u8(a,uint32(bm)))
c1=int32(*_u8(a,uint32(bn)))
if c0==c1{goto bx
}
bp=c0-c1
z:if bp==0{bA=an
goto o
}
goto a1
bx:bo=1
c2=cZ-bo
if c2!=0{bm=bm+bo
bn=bn+bo
cZ=c2
goto bw
}
bp=bl
goto z
bm:W=bq
goto h
bo:U=e
bs=bq
by:aC=n+bs
fm=int32(*_u8(a,uint32(aC)))
V=2
*_i32(a,uint32(s+fm<<(uint(V)%32)))=U
c8=1
fn=int32(*_u8(a,uint32(aC+c8)))
*_i32(a,uint32(s+fn<<(uint(V)%32)))=U-c8
fo=int32(*_u8(a,uint32(aC+V)))
*_i32(a,uint32(s+fo<<(uint(V)%32)))=U-V
c9=3
fp=int32(*_u8(a,uint32(aC+c9)))
*_i32(a,uint32(s+fp<<(uint(V)%32)))=U-c9
da=4
bt=bs+da
if e&-4!=bt{U=U-da
bs=bt
goto by
}
if c7==0{goto br
}
bu=bt
goto bp
bs:W=0
goto h
bz:W=de
goto h
bv:if e==ao{goto bA
}
de=0
if I==by{W=de
goto h
}
ft=int32(*_u8(a,uint32(I+e)))
fu= *_i32(a,uint32(s+ft<<2))
df=I+fu
if uint32(df)<=uint32(by){I=df
goto bt
}
goto bz
bA:W=I
goto h
a3:di=ap- -64
fx=Fn11463(m,aD,di<<2)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
D=fx
dj=di
goto a4
a5:fz=int32(*_i8(a,uint32(n)))
fA=Fn37982(m,p,fz,A-p)
a=m.M
as=fA
goto p
a6:bC=A-f
if uint32(bC)<uint32(p){goto k
}
dm=f-2
dn=1
fB=int32(*_i8(a,uint32(n)))
do=f-dn
fC=int32(*_u8(a,uint32(n+do)))
bD=p
bB:aq=Fn37982(m,bD,fB,bC+dn-bD)
a=m.M
if aq==0{goto k
}
fD=int32(*_u8(a,uint32(aq+do)))
if fD==fC{goto bC
}
bD:dt=aq+1
if uint32(dt)<=uint32(bC){bD=dt
goto bB
}
goto k
bC:bE=0
if dm==bE{bI=bE
goto A
}
bF=g+21
bG=aq+1
dp=dm
bE:dq=int32(*_u8(a,uint32(bF)))
dr=int32(*_u8(a,uint32(bG)))
if dq==dr{goto bF
}
bI=dq-dr
A:if bI==0{as=aq
goto p
}
goto bD
bF:bH=1
ds=dp-bH
if ds!=0{bF=bF+bH
bG=bG+bH
dp=ds
goto bE
}
bI=bE
goto A
a7:Z=bJ
goto g
a9:X=f
bL=bJ
bG:aE=n+bL
fF=int32(*_u8(a,uint32(aE)))
Y=2
*_i32(a,uint32(t+fF<<(uint(Y)%32)))=X
dy=1
fG=int32(*_u8(a,uint32(aE+dy)))
*_i32(a,uint32(t+fG<<(uint(Y)%32)))=X-dy
fH=int32(*_u8(a,uint32(aE+Y)))
*_i32(a,uint32(t+fH<<(uint(Y)%32)))=X-Y
dz=3
fI=int32(*_u8(a,uint32(aE+dz)))
*_i32(a,uint32(t+fI<<(uint(Y)%32)))=X-dz
dA=4
bM=bL+dA
if f&-4!=bM{X=X-dA
bL=bM
goto bG
}
if dx==0{goto bc
}
bN=bM
goto ba
bd:Z=0
goto g
bH:Z=dE
goto g
bg:if f==ar{goto bI
}
dE=0
if J==bR{Z=dE
goto g
}
fM=int32(*_u8(a,uint32(J+f)))
fN= *_i32(a,uint32(t+fM<<2))
dF=J+fN
if uint32(dF)<=uint32(bR){J=dF
goto be
}
goto bH
bI:Z=J
goto g
bi:at=Fn11465(m,aa,1,24)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
*_i32(a,uint32(at)+16)=aa
*_i64(a,uint32(at)+8)=0
*_i64(a,uint32(at))=94489280513
dI=at+20
if aa!=0{goto bJ
}
bK:fS=0
*_u8(a,uint32(aa+dI))=uint8(fS)
aG=at
goto x
bJ:base.MemoryCopy(m,dI,aF,aa)
goto bK
bj:fT= *(*int32)(unsafe.Add(a,_consts[48]))
aG=fT
goto x
bk:dJ=6
goto bl
N:f3= *_i32(a,uint32(h))
*_i32(a,uint32(h))=f3+1
f4= *_i32(a,uint32(l1))
dK=f4
dL=262
goto O
}
func Fn9446(m*base.Module,l0 int32,l1 int32){a:=m.M
var P,ba,bb,bc,b,bd,be,d,e,Q,R,bf,bg,S,bh,bi int32
var T,bj,bk,U,bl,bm,V,bn,bo,bp,bq,W,br,bs,X,bt int32
var bu,bv,bw,bx,f,A,by,bz,bA,bB,Y,bC,bD,Z,B,bE int32
var aa,ab,j,v,bF,bG,r,ac,ad,bH,bI,bJ,bK,bL,bM,bN int32
var bO,bP,bQ,bR,bS,bT,bU,ae,C,bV,af,bW,bX,bY,bZ,b0 int32
var b1,h,s,b2,b3,b4,b5,ag,b6,b7,ah,b8,b9,k,ai,aj int32
var ca,cb,c,cc,D,cd,ak,ce,cf,al,E,cg,am,ch,ci,an int32
var F,ao,cj,ck,cl,cm,t,cn,ap,aq,ar,as,at,co,au,G int32
var cp,av,cq,cr,aw,H,ax,cs,ct,cu,cv,ay,cw,az,w,cx int32
var aA,aB,i,x,cy,cz,l,aC,aD,cA,g,o,cB,n,I,aE int32
var cC,cD,aF,aG,J,cE,cF,aH,cG,u,aI,cH,cI,aJ,aK,cJ int32
var y,cK,cL,aL,aM,aN,cM,z,aO,cN,aP,cO,aQ,aR,aS,K int32
var L,cP,p,cQ,aT,aU,aV,cR,cS,cT,cU,cV,cW,cX,cY,cZ int32
var N,aW,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd int32
var de,df,q,dg,dh,di,aX,dj,aY,dk,dl,aZ,dm,dn,a0,do int32
var dp,dq,dr,ds,dt,du,dv,a1,dw,dx,O,dy,a2,a3,dz,dA int32
var a4,a5,dB,a6,a7,dC,dD int32
var dE,dF,dG,a8,dH,a9,dI,dJ,dK,dL int64
var dM float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bd,bf,bh,bj,bl,bn,br,bu,bw,by,bC,bJ,bL,bN,bQ,bS
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bY,b0,b6,ca,cj,cs,cS,cU,cY,c1,c3,c5,c8,da,dd,dh
_,_,_,_=dp,dr,dz,dC
P=0
ba=m.G0
bb=m.G4
if ba-bb<65536{goto r
}
bc=m.G0
b=bc-432
m.G0=b
if 2<=l1{goto s
}
t:d=l0
e=0
u:Q=int32(*_u8(a,uint32(d)+8))
if Q!=10{goto v
}
a4=1
a5= *_i32(a,uint32(d))
dB= *_i32(a,uint32(a5))
if uint32(a4)<uint32(dB){goto w
}
a6=e
x:d=a5+8
e=a6
goto u
r:base.Wasm_trap_unreachable()
for{}
s: *_i32(a,uint32(b)+420)=32
*_i32(a,uint32(b)+416)=l1-1
bd=Fn10895(m,9135780,b+416)
a=m.M
be=m.ExcPending
if be==0{goto t
}
a:return
b:m.G0=b+432
return
y:if e!=0{goto z
}
a7=9844351
A: *_i32(a,uint32(b))=a7
dC=Fn10895(m,9793682,b)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto b
v:switch Q-1{case 0:goto B
case 1:goto C
case 2:goto D
case 3:goto E
case 4:goto F
case 5:goto G
case 6:goto H
case 7:goto I
case 8:goto J
default:}
goto y
J:dv= *_i32(a,uint32(d))
dK=int64(*_i32(a,uint32(dv)+16))
a1=Fn13327(m,28094152,dK)
a=m.M
if a1==0{goto K
}
dw= *_i32(a,uint32(a1))
dx= *_i32(a,uint32(dw)+8)
O=dx
L:dy= *_i32(a,uint32(d))
dL= *_i64(a,uint32(dy)+8)
if O!=0{goto M
}
a2=8707961
N: *_i32(a,uint32(b+400))=a2
*_i64(a,uint32(b)+392)=dL
if e!=0{goto O
}
a3=9844351
P: *_i32(a,uint32(b)+384)=a3
dz=Fn10895(m,9823892,b+384)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto b
I:h= *_i32(a,uint32(d))
s= *_i32(a,uint32(h)+16)
b2=int32(*_u8(a,uint32(s)+19))
if b2&16==0{goto i
}
b3= *_i32(a,uint32(s)+268)
if b3!=0{goto i
}
b4= *_i32(a,uint32(s)+4)
b5= *_i32(a,uint32(h)+32)
*_i32(a,uint32(b)+376)=b5
*_i32(a,uint32(b)+372)=b4
if e!=0{goto Q
}
ag=9844351
R: *_i32(a,uint32(b)+368)=ag
b6=Fn10895(m,9825246,b+368)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto b
H:f= *_i32(a,uint32(d))
A= *_i32(a,uint32(f)+4)
if A&64==0{goto S
}
T:bB= *_i32(a,uint32(f)+24)
*_i32(a,uint32(b)+180)=bB
if e!=0{goto U
}
Y=9844351
V: *_i32(a,uint32(b)+176)=Y
bC=Fn10895(m,9720949,b+176)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Z= *_i32(a,uint32(f)+20)
if Z!=0{goto W
}
X:C= *_i32(a,uint32(f)+4)
if C&64!=0{goto d
}
*_i32(a,uint32(f)+4)=C& -97
bV= *_i32(a,uint32(f))
af=bV-1
*_i32(a,uint32(f))=af
if af==0{goto Y
}
if C&-1008!=0{goto d
}
Fn13207(m,f)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
d:if 2<=l1{goto Z
}
aa:b0=Fn10962(m,9720376,2)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto b
G:bp= *_i32(a,uint32(d))
bq= *_i32(a,uint32(bp)+16)
*_i32(a,uint32(b)+100)=bq
if e!=0{goto ab
}
W=9844351
ac: *_i32(a,uint32(b)+96)=W
br=Fn10895(m,9599207,b+96)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
X= *_i32(a,uint32(d))
bt= *_i32(a,uint32(X)+16)
bu=Fn10962(m,X+20,bt)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn10962(m,9830350,2)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto b
F:dM= *_f64(a,uint32(d))
if e!=0{goto ad
}
V=9844351
ae: *_i32(a,uint32(b)+80)=V
dF= *(*int64)(unsafe.Add(a,_consts[51]))
*_u32(a,uint32(b)+84)=uint32(dF)
*_f64(a,uint32(b)+88)=dM
bn=Fn10895(m,9825444,b+80)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
E:dE= *_i64(a,uint32(d))
*_i64(a,uint32(b)+72)=dE
if e!=0{goto af
}
U=9844351
ag: *_i32(a,uint32(b)+64)=U
bl=Fn10895(m,9824964,b- -64)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
B:if e!=0{goto ah
}
T=9844351
ai: *_i32(a,uint32(b)+48)=T
bj=Fn10895(m,9775228,b+48)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
D:if e!=0{goto aj
}
S=9844351
ak: *_i32(a,uint32(b)+32)=S
bh=Fn10895(m,9824710,b+32)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
C:if e!=0{goto al
}
R=9844351
am: *_i32(a,uint32(b)+16)=R
bf=Fn10895(m,9824724,b+16)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
al:R=9582293
goto am
aj:S=9582293
goto ak
ah:T=9582293
goto ai
af:U=9582293
goto ag
ad:V=9582293
goto ae
ab:W=9582293
goto ac
S:if A&32==0{*_i32(a,uint32(f)+4)=A|32
bA= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bA+1
goto T
}
by=Fn10962(m,9823275,12)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto b
U:Y=9582293
goto V
W:B=l1+1
bE= *_i32(a,uint32(f)+16)
aa=0
ab=Z
j=bE
v=P
an:bF=int32(*_u8(a,uint32(f)+8))
if bF&4!=0{goto ao
}
bG= *_i32(a,uint32(j)+24)
dG= *_i64(a,uint32(j)+16)
r=bG
ac=v
a8=dG
ad=j+32
ap:bH=int32(*_u8(a,uint32(j)+8))
if bH==0{goto j
}
bI= *(*int32)(unsafe.Add(a,_consts[52]))
if uint32(b)<=uint32(bI){goto aq
}
if r==0{goto ar
}
*_i32(a,uint32(b)+148)=32
*_i32(a,uint32(b)+144)=B
bN=Fn10895(m,9595559,b+144)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(r)+16)
bQ=Fn10962(m,r+20,bP)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=Fn10895(m,9790130,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
as:Fn9446(m,j,l1+2)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
j:ae=ab-1
if ae!=0{aa=r
ab=ae
j=ad
v=ac
goto an
}
goto X
ao:r=aa
ac=v+1
a8=base.I64_extend_i32_u(v)
ad=j+16
goto ap
aq: *_i32(a,uint32(b)+164)=32
*_i32(a,uint32(b)+160)=B
bJ=Fn10895(m,8693794,b+160)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto j
ar: *_i64(a,uint32(b)+136)=a8
*_i32(a,uint32(b)+132)=32
*_i32(a,uint32(b)+128)=B
bL=Fn10895(m,9790117,b+128)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto as
Y:Fn13802(m,f)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto d
Z: *_i32(a,uint32(b)+116)=32
*_i32(a,uint32(b)+112)=l1-1
bY=Fn10895(m,9135780,b+112)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto aa
i:ah= *_i32(a,uint32(h)+16)
b8=int32(*_u8(a,uint32(ah)+19))
if b8&64!=0{goto at
}
k=0
au:if k!=0{goto av
}
aj= *_i32(a,uint32(h)+4)
if aj&32==0{goto aw
}
ax:ca=Fn10962(m,9823275,12)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto b
Q:ag=9582293
goto R
k:c=Fn13592(m,d,0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
D= *_i32(a,uint32(d))
cd=int32(*_u8(a,uint32(s)+19))
if cd&16!=0{goto ay
}
cl= *_i32(a,uint32(D)+20)
cm= *_i32(a,uint32(cl)+68)
t=m.T0[cm].(func(*base.Module,int32)int32)(m,D)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
ap= *_i32(a,uint32(d))
aq= *_i32(a,uint32(ap)+12)
if 1073741824<=uint32(aq){goto az
}
as=9844351
aA:if e!=0{goto aB
}
at=9844351
aC:co= *_i32(a,uint32(ap)+8)
if c!=0{goto aD
}
ax=0
aE: *_i32(a,uint32(b+336))=ax
*_i32(a,uint32(b)+332)=co
*_i32(a,uint32(b)+324)=as
*_i32(a,uint32(b)+320)=at
*_i32(a,uint32(b)+328)=t
cs=Fn10895(m,9720964,b+320)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu=int32(*_u8(a,uint32(t)+4))
if cu&64!=0{goto e
}
cv= *_i32(a,uint32(t))
ay=cv-1
*_i32(a,uint32(t))=ay
if ay!=0{goto e
}
Fn11415(m,t)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
e:if c==0{goto f
}
az= *_i32(a,uint32(c)+20)
if az!=0{goto aF
}
aG:dm=int32(*_u8(a,uint32(c)+4))
if dm&64!=0{goto f
}
dn= *_i32(a,uint32(c))
a0=dn-1
*_i32(a,uint32(c))=a0
if a0!=0{goto f
}
Fn13315(m,c)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
f:if 2<=l1{goto aH
}
aI:dr=Fn10962(m,9720376,2)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if k!=0{goto aJ
}
du= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=du& -33
goto b
aw: *_i32(a,uint32(h)+4)=aj|32
goto k
at:b9= *_i32(a,uint32(ah)+24)
k=h+b9<<4+44
goto au
av:ai= *_i32(a,uint32(k))
if ai&32!=0{goto ax
}
*_i32(a,uint32(k))=ai|32
goto k
ay:if e!=0{goto aK
}
ak=9844351
aL:ce= *_i32(a,uint32(D)+32)
cf= *_i32(a,uint32(s)+4)
if c!=0{goto aM
}
ao=0
aN: *_i32(a,uint32(b)+364)=ao
*_i32(a,uint32(b)+360)=ce
*_i32(a,uint32(b)+356)=cf
*_i32(a,uint32(b)+352)=ak
cj=Fn10895(m,9720991,b+352)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto e
aK:ak=9582293
goto aL
aM:al= *_i32(a,uint32(c)+8)
if al&32!=0{goto aO
}
am=28089216
if am==c{goto aP
}
ci= *_i32(a,uint32(c)+24)
an=ci
aQ:F=an
l:ao=F
goto aN
aO:E=Fn13273(m,c)
a=m.M
cg= *_i32(a,uint32(c)+24)
if E!=cg{an=E
goto aQ
}
*_i32(a,uint32(c)+8)=al& -33
F=E
goto l
aP:ch=Fn13273(m,am)
a=m.M
F=ch
goto l
az:if aq&1073741824!=0{goto aR
}
ar=9604173
aS:as=ar
goto aA
aR:ar=9603528
goto aS
aB:at=9582293
goto aC
aD:au= *_i32(a,uint32(c)+8)
if au&32!=0{goto aT
}
av=28089216
if av==c{goto aU
}
cr= *_i32(a,uint32(c)+24)
aw=cr
aV:H=aw
m:ax=H
goto aE
aT:G=Fn13273(m,c)
a=m.M
cp= *_i32(a,uint32(c)+24)
if G!=cp{aw=G
goto aV
}
*_i32(a,uint32(c)+8)=au& -33
H=G
goto m
aU:cq=Fn13273(m,av)
a=m.M
H=cq
goto m
aF:w=l1+1
cx= *_i32(a,uint32(c)+16)
aA=0
aB=az
i=cx
x=P
aW:cy=int32(*_u8(a,uint32(c)+8))
if cy&4!=0{goto aX
}
cz= *_i32(a,uint32(i)+24)
dH= *_i64(a,uint32(i)+16)
l=cz
a9=dH
aC=x
aD=i+32
aY:cA=int32(*_u8(a,uint32(i)+8))
switch cA{case 0:goto c
default:p=i
case 12:goto aZ
}
g:cQ=int32(*_u8(a,uint32(p)+8))
if cQ==0{goto c
}
aT=p
aU=0
aV=p+8
a0:cR= *(*int32)(unsafe.Add(a,_consts[52]))
if uint32(b)<=uint32(cR){goto a1
}
if l==0{goto a2
}
cW=Fn11837(m,l,b+424,b+428,0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
*_i32(a,uint32(b)+292)=32
*_i32(a,uint32(b)+288)=w
cY=Fn10895(m,9165870,b+288)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
N= *_i32(a,uint32(b)+424)
if N==0{goto n
}
if cW!=0{goto n
}
aW= *_i32(a,uint32(b)+428)
c0=int32(*_u8(a,uint32(N)))
if c0==42{goto a3
}
*_i32(a,uint32(b)+276)=N
*_i32(a,uint32(b)+272)=aW
c3=Fn10895(m,8890921,b+272)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
o:dc= *(*int32)(unsafe.Add(a,_consts[53]))
dd=m.T0[dc].(func(*base.Module,int32,int32)int32)(m,9790131,4)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
a4:df=int32(*_u8(a,uint32(aV)))
if df==0{goto a5
}
Fn9446(m,aT,l1+2)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
c:aZ=aB-1
if aZ!=0{aA=l
aB=aZ
i=aD
x=aC
goto aW
}
goto aG
aX:l=aA
a9=base.I64_extend_i32_u(x)
aC=x+1
aD=i+16
goto aY
aZ:g= *_i32(a,uint32(i))
if l==0{p=g
goto g
}
o= *_i32(a,uint32(d))
cB=int32(*_u8(a,uint32(o)+15))
if cB&64!=0{goto a6
}
cK= *_i32(a,uint32(o)+16)
cL= *_i32(a,uint32(cK)+224)
aL= *_i32(a,uint32(cL+(g-o-32)>>2))
if aL!=0{L=aL
goto a7
}
aM= *_i32(a,uint32(o)+16)
aN= *_i32(a,uint32(aM)+124)
if aN!=0{goto a8
}
a9:aS=0
ba:K=aS
bb:if K==0{p=g
goto g
}
L=K
a7:cP= *_i32(a,uint32(L)+28)
if cP&33554431==0{p=g
goto g
}
aT=g
aU=L
aV=g+8
goto a0
a6:n=o
bc:I=(g-n-32)>>4
if I<0{goto p
}
aE= *_i32(a,uint32(n)+16)
cC= *_i32(a,uint32(aE)+24)
if cC<=I{goto p
}
cD= *_i32(a,uint32(aE)+224)
aF= *_i32(a,uint32(cD+I<<2))
if aF==0{aK=n
goto q
}
y=aF
h:K=y
goto bb
q:cJ=Fn13597(m,aK,g)
a=m.M
y=cJ
goto h
bd:cH= *_i32(a,uint32(u)+16)
cI= *_i32(a,uint32(cH)+224)
aJ= *_i32(a,uint32(cI+(g-u-32)>>2))
if aJ!=0{y=aJ
goto h
}
aK=u
goto q
p:aG=0
J= *_i32(a,uint32(n)+12)
if J<aG{y=aG
goto h
}
if 1073741824<=uint32(J){goto be
}
u=n
aI=J
bf:if aI&1073741824!=0{n=u
goto bc
}
goto bd
be:dI=int64(*_u32(a,uint32(n)+8))
cE=Fn13327(m,28089768,dI)
a=m.M
cF= *_i32(a,uint32(cE))
aH= *_i32(a,uint32(cF))
cG= *_i32(a,uint32(aH)+12)
u=aH
aI=cG
goto bf
a8:cM= *_i32(a,uint32(aM)+120)
z=cM
aO=aN<<5
bg:cN=int32(*_u8(a,uint32(z+8)))
if cN!=0{goto bh
}
bi:aQ=32
aR=aO-aQ
if aR!=0{z=z+aQ
aO=aR
goto bg
}
goto a9
bh:aP= *_i32(a,uint32(z))
cO= *_i32(a,uint32(aP))
if cO==g-o{aS=aP
goto ba
}
goto bi
a1: *_i32(a,uint32(b)+308)=32
*_i32(a,uint32(b)+304)=w
cS=Fn10895(m,8693794,b+304)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
goto c
a2: *_i64(a,uint32(b)+248)=a9
*_i32(a,uint32(b)+244)=32
*_i32(a,uint32(b)+240)=w
cU=Fn10895(m,9790117,b+240)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
goto a4
n:c5=Fn10895(m,9599225,0)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7= *_i32(a,uint32(l)+16)
c8=Fn10962(m,l+20,c7)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da=Fn10895(m,9599225,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto o
a3: *_i32(a,uint32(b)+256)=aW
c1=Fn10895(m,9037279,b+256)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto o
a5:dJ= *_i64(a,uint32(aU)+24)
*_i64(a,uint32(b)+232)=dJ
q=Fn11835(m,b+232)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(b)+216)=q
*_i32(a,uint32(b)+212)=32
*_i32(a,uint32(b)+208)=w
dh=Fn10895(m,9825264,b+208)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
aX= *_i32(a,uint32(q)+4)
if aX&64!=0{goto c
}
dj= *_i32(a,uint32(q))
aY=dj-1
*_i32(a,uint32(q))=aY
if aY!=0{goto c
}
if aX&128!=0{goto bj
}
Fn11415(m,q)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
goto c
bj:Fn38023(m,q)
a=m.M
goto c
aH: *_i32(a,uint32(b)+196)=32
*_i32(a,uint32(b)+192)=l1-1
dp=Fn10895(m,9135780,b+192)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto aI
aJ:dt= *_i32(a,uint32(k))
*_i32(a,uint32(k))=dt& -33
goto b
K:O=0
goto L
M:a2=O
goto N
O:a3=9582293
goto P
w:a6=a4
goto x
z:a7=9582293
goto A
}
func Fn11472(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,d,g,h,i,c,j,k,e int32
f=m.G0
b=f-16
m.G0=b
d=l1+1
if d==0{goto a
}
c=Fn11462(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto b
}
if l1!=0{goto c
}
d:k=0
*_u8(a,uint32(l1+c))=uint8(k)
e=c
e:m.G0=b+16
return e
a:g= *(*int32)(unsafe.Add(a,_consts[54]))
h=int32(*_u8(a,uint32(g)+172))
*_i32(a,uint32(b))=l1
Fn11410(m,h,9545943,b)
a=m.M
i=m.ExcPending
if i==0{e=0
goto e
}
b:return 0
c:base.MemoryCopy(m,c,l0,l1)
goto d
}
func Fn14826(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32)int32{a:=m.M
var cB,cC,cD,cE,f1,f2,cF,f3,f4,cG,f5,c,cH,cI,f6,b int32
var cJ,f7,cK,a8,cL,cM,a9,ap,f8,e,n,f9,cN,aq,cO,cP int32
var ba,L,B,cQ,ga,cR,gb,bb,cS,cT,cU,gc,cV,gd,cW,cX int32
var bc,cY,bd,be,bf,bg,bh,ar,bi,cZ,bj,ge,c0,c1,bk,c2 int32
var c3,bl,c4,c5,as,bm,c6,c7,c8,c9,da,bn,bo,db,dc,at int32
var au,dd,de,gf,av,df,gg,gh,gi,dg,gj,gk,bp,dh,gl,di int32
var dj,gm,gn,bq,dk,dl,br,N,O,dm,dn,do,aw,gp,ax,ay int32
var dp,dq,gq,dr,gr,ds,gs,dt,du,dv,dw,dx,dy,dz,bs,bt int32
var bu,dA,dB,gt,dC,dD,az,dE,dF,bv,dG,dH,dI,gu,dJ,r int32
var gv,gw,f,dK,bw,s,bx,aA,by,bz,j,dL,dM,aa,o,t int32
var gx,ab,aB,bA,bB,dN,dO,dP,gy,gz,P,dQ,dR,gA,dS,aC int32
var C,aD,bC,dT,dU,aE,dV,ac,dW,bD,dX,bE,bF,dY,dZ,aF int32
var ad,bG,d0,d1,d2,bH,d3,u,d4,d5,d6,bI,d7,d8,d9,aG int32
var bJ,ea,gB,gC,eb,ec,bK,aH,ed,gD,D,ee,ef,gE,eg,gF int32
var eh,ei,gG,gH,bL,bM,gI,aI,ej,ek,gJ,gK,el,bN,E,Q int32
var em,bO,en,aJ,eo,bP,ep,eq,er,es,v,bQ,aK,bR,bS,k int32
var et,eu,ae,p,w,gL,af,aL,bT,bU,ev,ew,ex,gM,gN,R int32
var ey,ez,gO,eA,aM,F,aN,bV,eB,eC,aO,eD,ag,eE,bW,eF int32
var bX,bY,eG,eH,aP,ah,bZ,eI,eJ,eK,b0,eL,x,eM,eN,eO int32
var b1,eP,eQ,eR,aQ,b2,eS,gP,gQ,eT,eU,b3,aR,eV,gR,G int32
var eW,eX,gS,eY,gT,eZ,e0,gU,gV,b4,b5,gW,aS,e1,e2,gX int32
var gY,e3,b6,H,S,e4,b7,e5,aT,e6,b8,e7,e8,b9,ai,gZ int32
var aU,aV,g0,g1,g2,g3,T,ca,e9,y,cb,aW,cc,cd,l,fa int32
var fb,aj,q,z,g4,ak,aX,ce,cf,fc,fd,fe,g5,g6,U,ff int32
var fg,g7,fh,aY,I,aZ,cg,fi,fj,a0,fk,al,fl,ch,fm,ci int32
var cj,fn,fo,a1,am,ck,fp,fq,fr,cl,fs,A,ft,fu,fv,cm int32
var fw,fx,fy,a2,cn,fz,g8,g9,fA,fB,co,a3,fC,ha,J,fD int32
var fE,hb,fF,hc,fG,fH,hd,he,cp,cq,hf,a4,fI,fJ,hg,hh int32
var fK,cr,K,V,fL,cs,fM,a5,fN,ct,fO,fP,an,hi,cu,a6 int32
var hj,hk,hl,hm,fQ,W,a7,cv,fR,fS,fT,fU,ao,cw,hn,cx int32
var fV,ho,fW,fX,cy,d,cz,hp,hq,hr,cA,hs,ht,hu,X int32
var hv,Y,Z,fY,g,fZ,h,f0,i int64
cB=0
*_i32(a,uint32(l11))=cB
if 7<uint32(l6){goto v
}
cC=cB
w:if cC==0{goto x
}
cE=0
*_i32(a,uint32(l0)+uint32(_consts[55]))=cE
*_i64(a,uint32(l0)+uint32(_consts[56]))=0
*_i32(a,uint32(l0)+1028)=cE
f1= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(l0)+uint32(_consts[58]))=f1
hv= *(*int64)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(l0)+uint32(_consts[60]))=hv
if l7==1{goto y
}
f2= *_i32(a,uint32(l5))
if f2== -332356553{goto z
}
switch l7{case 0:goto A
default:case 2:X= -32
goto b
}
z:cF=0
f3= *_i32(a,uint32(l4)+40)
if f3==cF{goto B
}
cG=cF
C:f5=m.G0
c=f5-192
m.G0=c
cH=1
*_i32(a,uint32(l0)+1028)=cH
*_i32(a,uint32(c)+124)=31
*_i32(a,uint32(c)+16)=255
*_i32(a,uint32(c)+128)=cH
cI=c+16
f6=m.G0
b=f6-400
m.G0=b
cJ=0
*_i32(a,uint32(b)+76)=cJ
*_i32(a,uint32(b)+72)=cJ
f7=m.G0
cK=880
a8=f7-cK
m.G0=a8
cL=8
cM=l5+cL
a9=l6-cL
ap=Fn14795(m,b+144,b+80,b+72,b+76,cM,a9,a8)
a=m.M
m.G0=a8+cK
if 4294967176<uint32(ap){r=ap
goto e
}
f8= *_i32(a,uint32(b)+80)
*_i32(a,uint32(c+128))=base.B2i32(f8!=0)
e= *_i32(a,uint32(b)+76)
if 12<uint32(e){goto D
}
n= *_i32(a,uint32(b)+72)
f9= *_i32(a,uint32(cI))
if uint32(f9+1)<uint32(n){goto E
}
cN=n-1
*_i32(a,uint32(cI))=cN
aq=0
*_u16(a,uint32(l0)+2)=uint16(aq)
*_u8(a,uint32(l0)+1)=uint8(cN)
*_u8(a,uint32(l0))=uint8(e)
if e==aq{goto f
}
cO=e&3
cP=1
if 4<=uint32(e){goto F
}
cY=aq
bd=cP
G:bf=cY
bh=bd-1
bi=b+80+bd<<2
bj=cO
be=bf
bg=bh
ar=bi
cZ=bj
H:ge= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=be
c0=1
c1=cZ-c0
if c1!=0{bf=int32(int64(ge<<(uint(bg)%32))+int64(be))
bh=bg+c0
bi=ar+4
bj=c1
be=bf
bg=bh
ar=bi
cZ=bj
goto H
}
f:bk=l0+4
if n==0{goto I
}
c3=1
bl=e+c3
c4=0
c5=n-c3
if c5!=0{goto J
}
bo=c4
K:db=int32(*_u8(a,uint32(b+144+bo)))
if db!=0{goto L
}
dc=0
M: *_i32(a,uint32(bk+bo<<2))=dc&255
N:at=0
*_i32(a,uint32(b)+56)=at
Z=0
*_i64(a,uint32(b)+48)=Z
*_i64(a,uint32(b)+40)=Z
*_i64(a,uint32(b)+32)=Z
*_i32(a,uint32(b)+24)=at
*_i64(a,uint32(b)+16)=Z
*_i64(a,uint32(b)+8)=Z
*_i64(a,uint32(b))=Z
if c5!=0{goto O
}
dh=at
P:gl=int32(*_u8(a,uint32(bk+dh<<2)))
di=1
dj=b+32+gl<<(uint(di)%32)
gm=int32(*_u16(a,uint32(dj)))
gn=gm+di
*_u16(a,uint32(dj))=uint16(gn)
g:bq=0
*_u16(a,uint32(b+e<<1+2))=uint16(bq)
if e==bq{goto h
}
dk=e&3
if 4<=uint32(e){goto Q
}
dx=bq
dy=e
R:dz=dy<<1
bs=dx
bt=b+32+dz
bu=b+dz
dA=dk
S: *_u16(a,uint32(bu))=uint16(bs)
dB=2
gt=int32(*_u16(a,uint32(bt)))
dC=1
dD=dA-dC
if dD!=0{bs=int32(uint32((gt+bs)&65534)>>(uint(dC)%32))
bt=bt-dB
bu=bu-dB
dA=dD
goto S
}
h:if n==0{r=ap
goto e
}
az=bk
dE=n
T:dF= *_i32(a,uint32(az))
bv=dF&255
dG=1
dH=b+bv<<(uint(dG)%32)
dI=int32(*_u16(a,uint32(dH)))
gu=dI+dG
*_u16(a,uint32(dH))=uint16(gu)
if bv!=0{goto U
}
V:dJ=dE-1
if dJ!=0{az=az+4
dE=dJ
goto T
}
r=ap
e:m.G0=b+400
gv= *_i32(a,uint32(c)+128)
if gv!=0{goto i
}
gw= *_i32(a,uint32(c)+16)
if gw!=255{goto i
}
*_i32(a,uint32(l0)+1028)=2
i:f= -30
if 4294967176<uint32(r){d=f
goto a
}
dK=r+cM
bw=Fn14794(m,c+128,c+124,c+16,dK,a9-r)
a=m.M
if 4294967176<uint32(bw){d=f
goto a
}
s= *_i32(a,uint32(c)+16)
if 8<uint32(s){d=f
goto a
}
bx=l0+1032
aA=c+128
by=31
fY=1
if uint64(base.I64_extend_i32_u(int32(8704)))<uint64((base.I64_extend_i32_u(int32(33))+fY<<(uint(base.I64_extend_i32_u(s))%64))<<(uint(fY)%64)&-4+8){goto W
}
bz=1
j=bz<<(uint(s)%32)
dL=3
dM=int32(uint32(j)>>(uint(bz)%32))
aa=int32(uint32(j)>>(uint(dL)%32))+dM+dL
o=j-bz
t=l10+66
*_u16(a,uint32(bx)+2)=uint16(by)
*_u16(a,uint32(bx))=uint16(s)
gx=0
*_u16(a,uint32(l10))=uint16(gx)
ab=l10
aB=o
bA=aA
bB=0
X:dN=int32(*_u16(a,uint32(ab)))
dO=int32(*_u16(a,uint32(bA)))
if dO==65535{goto Y
}
gz=dO+dN
*_u16(a,uint32(ab+2))=uint16(gz)
P=aB
Z:dQ=2
dR=bB+1
if 32!=dR{ab=ab+dQ
aB=P
bA=bA+dQ
bB=dR
goto X
}
gA=int32(int64(j)+int64(int32(1)))
*_u16(a,uint32(l10+64))=uint16(gA)
if P!=o{goto aa
}
dY=l10+int32(int64(j)+int64(int32(62)))
dZ=0
aF=dZ
g=0
ad=dZ
ab: *_i64(a,uint32(ad+int32(int64(j)+int64(t))))=g
bG=int32(*_i16(a,uint32(aA+aF<<1)))
if bG<9{goto j
}
d0=bG-9
d1=int32(uint32(d0)>>3)+1
d2=d1&7
if 56<=uint32(d0){goto ac
}
d6=8
ad:bI=dY+4+(d6+ad)
d7=d2
ae: *_i64(a,uint32(bI))=g
d8=d7-1
if d8!=0{bI=bI+8
d7=d8
goto ae
}
j:if by!=aF{aF=aF+1
g=g+72340172838076673
ad=ad+bG
goto ab
}
d9=0
aG=d9
bJ=d9
af:ea=bJ+(l10+int32(int64(j)+int64(int32(62))))
gB=int32(*_u8(a,uint32(ea+4)))
*_u8(a,uint32(t+aG&o))=uint8(gB)
gC=int32(*_u8(a,uint32(ea+5)))
*_u8(a,uint32(t+(aG+aa)&o))=uint8(gC)
eb=bJ+2
if uint32(eb)<uint32(j){aG=(aG+aa<<1)&o
bJ=eb
goto af
}
ag:if s!=0{goto ah
}
ec=1
ai:bK=l0+1036
if o==0{goto aj
}
aH=0
ak:ed=aH+(l10+62)
gD=int32(*_u8(a,uint32(ed+4)))
D=1
ee=l10+gD<<(uint(D)%32)
ef=int32(*_u16(a,uint32(ee)))
gE=ef+D
*_u16(a,uint32(ee))=uint16(gE)
eg=int32(int64(aH)+int64(j))
*_u16(a,uint32(bK+ef<<(uint(D)%32)))=uint16(eg)
gF=int32(*_u8(a,uint32(ed+5)))
eh=l10+gF<<(uint(D)%32)
ei=int32(*_u16(a,uint32(eh)))
gG=ei+D
*_u16(a,uint32(eh))=uint16(gG)
gH=eg+D
*_u16(a,uint32(bK+ei<<(uint(D)%32)))=uint16(gH)
bL=aH+2
if j&-2!=bL{aH=bL
goto ak
}
if s!=0{goto al
}
bM=bL
am:gI=int32(*_u8(a,uint32(bM+t)))
aI=1
ej=l10+gI<<(uint(aI)%32)
ek=int32(*_u16(a,uint32(ej)))
gJ=ek+aI
*_u16(a,uint32(ej))=uint16(gJ)
gK=bM+aI
*_u16(a,uint32(bK+ek<<(uint(aI)%32)))=uint16(gK)
al:el=s<<16-j
bN=aA
E=ec<<2+bx+8
Q=0
em=32
an:bO=int32(*_u16(a,uint32(bN)))
switch bO{case 0:goto ao
case 1:goto ap
default:}
if bO!=65535{goto aq
}
ap: *_i32(a,uint32(E))=el
en=1
*_i32(a,uint32(E-4))=Q-en
bP=Q+en
k:ep=em-1
if ep!=0{bN=bN+2
E=E+8
Q=bP
em=ep
goto an
}
eq=0
ar:if 4294967176<uint32(eq){d=f
goto a
}
*_i32(a,uint32(c)+12)=52
er=bw+dK
es=Fn14794(m,c+16,c+12,c+8,er,a9-(r+bw))
a=m.M
if 4294967176<uint32(es){d=f
goto a
}
v= *_i32(a,uint32(c)+8)
if 9<uint32(v){d=f
goto a
}
bQ=l0+1804
aK=c+16
bR=52
fZ=1
if uint64(base.I64_extend_i32_u(int32(8704)))<uint64((base.I64_extend_i32_u(int32(54))+fZ<<(uint(base.I64_extend_i32_u(v))%64))<<(uint(fZ)%64)&-4+8){goto as
}
bS=1
k=bS<<(uint(v)%32)
et=3
eu=int32(uint32(k)>>(uint(bS)%32))
ae=int32(uint32(k)>>(uint(et)%32))+eu+et
p=k-bS
w=l10+108
*_u16(a,uint32(bQ)+2)=uint16(bR)
*_u16(a,uint32(bQ))=uint16(v)
gL=0
*_u16(a,uint32(l10))=uint16(gL)
af=l10
aL=p
bT=aK
bU=0
at:ev=int32(*_u16(a,uint32(af)))
ew=int32(*_u16(a,uint32(bT)))
if ew==65535{goto au
}
gN=ew+ev
*_u16(a,uint32(af+2))=uint16(gN)
R=aL
av:ey=2
ez=bU+1
if 53!=ez{af=af+ey
aL=R
bT=bT+ey
bU=ez
goto at
}
gO=int32(int64(k)+int64(int32(1)))
*_u16(a,uint32(l10+106))=uint16(gO)
if R!=p{goto aw
}
eG=l10+int32(int64(k)+int64(int32(104)))
eH=0
aP=eH
h=0
ah=eH
ax: *_i64(a,uint32(ah+int32(int64(k)+int64(w))))=h
bZ=int32(*_i16(a,uint32(aK+aP<<1)))
if bZ<9{goto l
}
eI=bZ-9
eJ=int32(uint32(eI)>>3)+1
eK=eJ&7
if 56<=uint32(eI){goto ay
}
eO=8
az:b1=eG+4+(eO+ah)
eP=eK
aA: *_i64(a,uint32(b1))=h
eQ=eP-1
if eQ!=0{b1=b1+8
eP=eQ
goto aA
}
l:if bR!=aP{aP=aP+1
h=h+72340172838076673
ah=ah+bZ
goto ax
}
eR=0
aQ=eR
b2=eR
aB:eS=b2+(l10+int32(int64(k)+int64(int32(104))))
gP=int32(*_u8(a,uint32(eS+4)))
*_u8(a,uint32(w+aQ&p))=uint8(gP)
gQ=int32(*_u8(a,uint32(eS+5)))
*_u8(a,uint32(w+(aQ+ae)&p))=uint8(gQ)
eT=b2+2
if uint32(eT)<uint32(k){aQ=(aQ+ae<<1)&p
b2=eT
goto aB
}
aC:if v!=0{goto aD
}
eU=1
aE:b3=l0+1808
if p==0{goto aF
}
aR=0
aG:eV=aR+(l10+104)
gR=int32(*_u8(a,uint32(eV+4)))
G=1
eW=l10+gR<<(uint(G)%32)
eX=int32(*_u16(a,uint32(eW)))
gS=eX+G
*_u16(a,uint32(eW))=uint16(gS)
eY=int32(int64(aR)+int64(k))
*_u16(a,uint32(b3+eX<<(uint(G)%32)))=uint16(eY)
gT=int32(*_u8(a,uint32(eV+5)))
eZ=l10+gT<<(uint(G)%32)
e0=int32(*_u16(a,uint32(eZ)))
gU=e0+G
*_u16(a,uint32(eZ))=uint16(gU)
gV=eY+G
*_u16(a,uint32(b3+e0<<(uint(G)%32)))=uint16(gV)
b4=aR+2
if k&-2!=b4{aR=b4
goto aG
}
if v!=0{goto aH
}
b5=b4
aI:gW=int32(*_u8(a,uint32(b5+w)))
aS=1
e1=l10+gW<<(uint(aS)%32)
e2=int32(*_u16(a,uint32(e1)))
gX=e2+aS
*_u16(a,uint32(e1))=uint16(gX)
gY=b5+aS
*_u16(a,uint32(b3+e2<<(uint(aS)%32)))=uint16(gY)
aH:e3=v<<16-k
b6=aK
H=eU<<2+bQ+8
S=0
e4=53
aJ:b7=int32(*_u16(a,uint32(b6)))
switch b7{case 0:goto aK
case 1:goto aL
default:}
if b7!=65535{goto aM
}
aL: *_i32(a,uint32(H))=e3
e5=1
*_i32(a,uint32(H-4))=S-e5
b8=S+e5
m:e7=e4-1
if e7!=0{b6=b6+2
H=H+8
S=b8
e4=e7
goto aJ
}
e8=0
aN:if 4294967176<uint32(e8){d=f
goto a
}
b9=l5+l6
ai=1
gZ= *_i32(a,uint32(c)+12)
if uint32(gZ)<52{T=ai
goto c
}
aU=0
aO:aV=c+16+aU
g0=int32(*_u16(a,uint32(aV)))
if g0==0{T=ai
goto c
}
if aU==104{goto aP
}
g1=int32(*_u16(a,uint32(aV+2)))
if g1==0{T=ai
goto c
}
g2=int32(*_u16(a,uint32(aV+4)))
if g2==0{T=ai
goto c
}
g3=int32(*_u16(a,uint32(aV+6)))
if g3==0{T=ai
goto c
}
aU=aU+8
goto aO
v:cC=l5
goto w
x:if l7==2{goto aQ
}
cD=0
aR:return cD
aQ:cD= -32
goto aR
y:Fn14827(m,l1,l2,l3,l4,l5,l6,l8,l9)
a=m.M
return 0
b:return X
n:X=0
goto b
A:Fn14827(m,l1,l2,l3,l4,l5,l6,l8,l9)
a=m.M
goto n
B:f4= *_i32(a,uint32(l5)+4)
cG=f4
goto C
D:r= -44
goto e
E:r= -48
goto e
F:ba=aq
L=cP
B=b+96
aS:cQ=B-12
ga= *_i32(a,uint32(cQ))
*_i32(a,uint32(cQ))=ba
cR=B-8
gb= *_i32(a,uint32(cR))
bb=1
cS=int32(int64(ga<<(uint(L-bb)%32))+int64(ba))
*_i32(a,uint32(cR))=cS
cT=4
cU=B-cT
gc= *_i32(a,uint32(cU))
cV=int32(int64(gb<<(uint(L)%32))+int64(cS))
*_i32(a,uint32(cU))=cV
gd= *_i32(a,uint32(B))
cW=int32(int64(gc<<(uint(L+bb)%32))+int64(cV))
*_i32(a,uint32(B))=cW
cX=int32(int64(gd<<(uint(L+2)%32))+int64(cW))
bc=L+cT
if 0-e&12+bc!=bb{ba=cX
L=bc
B=B+16
goto aS
}
if cO==0{goto f
}
cY=cX
bd=bc
goto G
I:c2=0
*_i32(a,uint32(b)+56)=c2
Y=0
*_i64(a,uint32(b)+48)=Y
*_i64(a,uint32(b)+40)=Y
*_i64(a,uint32(b)+32)=Y
*_i32(a,uint32(b)+24)=c2
*_i64(a,uint32(b)+16)=Y
*_i64(a,uint32(b)+8)=Y
*_i64(a,uint32(b))=Y
goto g
J:as=l0+8
bm=c4
aT:c6=b+144+bm
c7=int32(*_u8(a,uint32(c6)))
if c7!=0{goto aU
}
c8=0
aV: *_i32(a,uint32(as-4))=c8&255
c9=int32(*_u8(a,uint32(c6+1)))
if c9!=0{goto aW
}
da=0
aX: *_i32(a,uint32(as))=da&255
bn=bm+2
if n&-2!=bn{as=as+8
bm=bn
goto aT
}
if n&1==0{goto N
}
bo=bn
goto K
aU:c8=bl-c7
goto aV
aW:da=bl-c9
goto aX
L:dc=bl-db
goto M
O:au=l0+8
dd=at
aY:de=b+32
gf=int32(*_u8(a,uint32(au-4)))
av=1
df=de+gf<<(uint(av)%32)
gg=int32(*_u16(a,uint32(df)))
gh=gg+av
*_u16(a,uint32(df))=uint16(gh)
gi=int32(*_u8(a,uint32(au)))
dg=de+gi<<(uint(av)%32)
gj=int32(*_u16(a,uint32(dg)))
gk=gj+av
*_u16(a,uint32(dg))=uint16(gk)
bp=dd+2
if n&-2!=bp{au=au+8
dd=bp
goto aY
}
if n&1==0{goto g
}
dh=bp
goto P
Q:dl=e<<1-6
br=0
N=b+32+dl
O=b+dl
dm=e
dn=e&12
aZ:do=6
*_u16(a,uint32(O+do))=uint16(br)
aw=4
gp=int32(*_u16(a,uint32(N+do)))
ax=65534
ay=1
dp=int32(uint32((gp+br)&ax)>>(uint(ay)%32))
*_u16(a,uint32(O+aw))=uint16(dp)
dq=2
gq=int32(*_u16(a,uint32(N+aw)))
dr=int32(uint32((gq+dp)&ax)>>(uint(ay)%32))
*_u16(a,uint32(O+dq))=uint16(dr)
gr=int32(*_u16(a,uint32(N+dq)))
ds=int32(uint32((gr+dr)&ax)>>(uint(ay)%32))
*_u16(a,uint32(O))=uint16(ds)
gs=int32(*_u16(a,uint32(N)))
dt=int32(uint32((gs+ds)&ax)>>(uint(ay)%32))
du=8
dv=dm-aw
dw=dn-aw
if dw!=0{br=dt
N=N-du
O=O-du
dm=dv
dn=dw
goto aZ
}
if dk==0{goto h
}
dx=dt
dy=dv
goto R
U: *_i32(a,uint32(az))=int32(int64(dI<<(uint(32-bv)%32))|int64(dF))
goto V
a:m.G0=c+192
if 4294967176<uint32(d){X=d
goto b
}
Fn14827(m,l1,0,l3,l4,l5+d,l6-d,l8,l9)
a=m.M
if l9!=0{goto a0
}
o: *_i32(a,uint32(l11))=cG
goto n
W:eq= -44
goto ar
Y:dP=1
gy=dN+dP
*_u16(a,uint32(ab+2))=uint16(gy)
*_u8(a,uint32(aB+t))=uint8(bB)
P=aB-dP
goto Z
aa:dS=0
aC=dS
C=dS
a1:aD=int32(*_i16(a,uint32(aA+C<<1)))
if aD<=0{bF=aC
goto p
}
if aD!=1{goto a2
}
bD=aC
a3: *_u8(a,uint32(bD+t))=uint8(C)
dX=bD
a4:bE=(dX+aa)&o
if uint32(P)<uint32(bE){dX=bE
goto a4
}
bF=bE
p:if by!=C{aC=bF
C=C+1
goto a1
}
goto ag
a2:bC=aC
dT=0
a5: *_u8(a,uint32(bC+t))=uint8(C)
dU=bC
a6:aE=(dU+aa)&o
if uint32(P)<uint32(aE){dU=aE
goto a6
}
*_u8(a,uint32(aE+t))=uint8(C)
dV=aE
a7:ac=(dV+aa)&o
if uint32(P)<uint32(ac){dV=ac
goto a7
}
dW=dT+2
if dW!=aD&32766{bC=ac
dT=dW
goto a5
}
if aD&1==0{bF=ac
goto p
}
bD=ac
goto a3
ac:bH=0
d3=d1&1073741816
a8:u=bH+(ad+dY)
*_i64(a,uint32(u+68))=g
*_i64(a,uint32(u+60))=g
*_i64(a,uint32(u+52))=g
*_i64(a,uint32(u+44))=g
*_i64(a,uint32(u+36))=g
*_i64(a,uint32(u+28))=g
*_i64(a,uint32(u+20))=g
*_i64(a,uint32(u+12))=g
d4=bH- -64
d5=d3-8
if d5!=0{bH=d4
d3=d5
goto a8
}
if d2==0{goto j
}
d6=d4+8
goto ad
ah:ec=dM
goto ai
aj:bM=0
goto am
aq:aJ=base.I32_extend16_s(bO)
*_i32(a,uint32(E-4))=Q-aJ
eo=s-31+base.I32_clz(aJ-1)
*_i32(a,uint32(E))=eo<<16-aJ<<(uint(eo)%32)
bP=Q+aJ
goto k
ao: *_i32(a,uint32(E))=el+65536
bP=Q
goto k
as:e8= -44
goto aN
au:ex=1
gM=ev+ex
*_u16(a,uint32(af+2))=uint16(gM)
*_u8(a,uint32(aL+w))=uint8(bU)
R=aL-ex
goto av
aw:eA=0
aM=eA
F=eA
a9:aN=int32(*_i16(a,uint32(aK+F<<1)))
if aN<=0{bY=aM
goto q
}
if aN!=1{goto ba
}
bW=aM
bb: *_u8(a,uint32(bW+w))=uint8(F)
eF=bW
bc:bX=(eF+ae)&p
if uint32(R)<uint32(bX){eF=bX
goto bc
}
bY=bX
q:if bR!=F{aM=bY
F=F+1
goto a9
}
goto aC
ba:bV=aM
eB=0
bd: *_u8(a,uint32(bV+w))=uint8(F)
eC=bV
be:aO=(eC+ae)&p
if uint32(R)<uint32(aO){eC=aO
goto be
}
*_u8(a,uint32(aO+w))=uint8(F)
eD=aO
bf:ag=(eD+ae)&p
if uint32(R)<uint32(ag){eD=ag
goto bf
}
eE=eB+2
if eE!=aN&32766{bV=ag
eB=eE
goto bd
}
if aN&1==0{bY=ag
goto q
}
bW=ag
goto bb
ay:b0=0
eL=eJ&1073741816
bg:x=b0+(ah+eG)
*_i64(a,uint32(x+68))=h
*_i64(a,uint32(x+60))=h
*_i64(a,uint32(x+52))=h
*_i64(a,uint32(x+44))=h
*_i64(a,uint32(x+36))=h
*_i64(a,uint32(x+28))=h
*_i64(a,uint32(x+20))=h
*_i64(a,uint32(x+12))=h
eM=b0- -64
eN=eL-8
if eN!=0{b0=eM
eL=eN
goto bg
}
if eK==0{goto l
}
eO=eM+8
goto az
aD:eU=eu
goto aE
aF:b5=0
goto aI
aM:aT=base.I32_extend16_s(b7)
*_i32(a,uint32(H-4))=S-aT
e6=v-31+base.I32_clz(aT-1)
*_i32(a,uint32(H))=e6<<16-aT<<(uint(e6)%32)
b8=S+aT
goto m
aK: *_i32(a,uint32(H))=e3+65536
b8=S
goto m
c: *_i32(a,uint32(l0)+uint32(_consts[61]))=T
*_i32(a,uint32(c)+12)=35
ca=es+er
e9=Fn14794(m,c+16,c+12,c+8,ca,b9-ca)
a=m.M
if 4294967176<uint32(e9){d=f
goto a
}
y= *_i32(a,uint32(c)+8)
if 9<uint32(y){d=f
goto a
}
cb=l0+3256
aW=c+16
cc=35
f0=1
if uint64(base.I64_extend_i32_u(int32(8704)))<uint64((base.I64_extend_i32_u(int32(37))+f0<<(uint(base.I64_extend_i32_u(y))%64))<<(uint(f0)%64)&-4+8){goto bh
}
cd=1
l=cd<<(uint(y)%32)
fa=3
fb=int32(uint32(l)>>(uint(cd)%32))
aj=int32(uint32(l)>>(uint(fa)%32))+fb+fa
q=l-cd
z=l10+74
*_u16(a,uint32(cb)+2)=uint16(cc)
*_u16(a,uint32(cb))=uint16(y)
g4=0
*_u16(a,uint32(l10))=uint16(g4)
ak=l10
aX=q
ce=aW
cf=0
bi:fc=int32(*_u16(a,uint32(ak)))
fd=int32(*_u16(a,uint32(ce)))
if fd==65535{goto bj
}
g6=fd+fc
*_u16(a,uint32(ak+2))=uint16(g6)
U=aX
bk:ff=2
fg=cf+1
if 36!=fg{ak=ak+ff
aX=U
ce=ce+ff
cf=fg
goto bi
}
g7=int32(int64(l)+int64(int32(1)))
*_u16(a,uint32(l10+72))=uint16(g7)
if U!=q{goto bl
}
fn=l10+int32(int64(l)+int64(int32(70)))
fo=0
a1=fo
i=0
am=fo
bm: *_i64(a,uint32(am+int32(int64(l)+int64(z))))=i
ck=int32(*_i16(a,uint32(aW+a1<<1)))
if ck<9{goto r
}
fp=ck-9
fq=int32(uint32(fp)>>3)+1
fr=fq&7
if 56<=uint32(fp){goto bn
}
fv=8
bo:cm=fn+4+(fv+am)
fw=fr
bp: *_i64(a,uint32(cm))=i
fx=fw-1
if fx!=0{cm=cm+8
fw=fx
goto bp
}
r:if cc!=a1{a1=a1+1
i=i+72340172838076673
am=am+ck
goto bm
}
fy=0
a2=fy
cn=fy
bq:fz=cn+(l10+int32(int64(l)+int64(int32(70))))
g8=int32(*_u8(a,uint32(fz+4)))
*_u8(a,uint32(z+a2&q))=uint8(g8)
g9=int32(*_u8(a,uint32(fz+5)))
*_u8(a,uint32(z+(a2+aj)&q))=uint8(g9)
fA=cn+2
if uint32(fA)<uint32(l){a2=(a2+aj<<1)&q
cn=fA
goto bq
}
br:if y!=0{goto bs
}
fB=1
bt:co=l0+3260
if q==0{goto bu
}
a3=0
bv:fC=a3+(l10+70)
ha=int32(*_u8(a,uint32(fC+4)))
J=1
fD=l10+ha<<(uint(J)%32)
fE=int32(*_u16(a,uint32(fD)))
hb=fE+J
*_u16(a,uint32(fD))=uint16(hb)
fF=int32(int64(a3)+int64(l))
*_u16(a,uint32(co+fE<<(uint(J)%32)))=uint16(fF)
hc=int32(*_u8(a,uint32(fC+5)))
fG=l10+hc<<(uint(J)%32)
fH=int32(*_u16(a,uint32(fG)))
hd=fH+J
*_u16(a,uint32(fG))=uint16(hd)
he=fF+J
*_u16(a,uint32(co+fH<<(uint(J)%32)))=uint16(he)
cp=a3+2
if l&-2!=cp{a3=cp
goto bv
}
if y!=0{goto bw
}
cq=cp
bx:hf=int32(*_u8(a,uint32(cq+z)))
a4=1
fI=l10+hf<<(uint(a4)%32)
fJ=int32(*_u16(a,uint32(fI)))
hg=fJ+a4
*_u16(a,uint32(fI))=uint16(hg)
hh=cq+a4
*_u16(a,uint32(co+fJ<<(uint(a4)%32)))=uint16(hh)
bw:fK=y<<16-l
cr=aW
K=fB<<2+cb+8
V=0
fL=36
by:cs=int32(*_u16(a,uint32(cr)))
switch cs{case 0:goto bz
case 1:goto bA
default:}
if cs!=65535{goto bB
}
bA: *_i32(a,uint32(K))=fK
fM=1
*_i32(a,uint32(K-4))=V-fM
ct=V+fM
s:fO=fL-1
if fO!=0{cr=cr+2
K=K+8
V=ct
fL=fO
goto by
}
fP=0
bC:if 4294967176<uint32(fP){d=f
goto a
}
an=1
hi= *_i32(a,uint32(c)+12)
if uint32(hi)<35{W=an
goto d
}
cu=0
bD:a6=c+16+cu
hj=int32(*_u16(a,uint32(a6)))
if hj==0{W=an
goto d
}
hk=int32(*_u16(a,uint32(a6+2)))
if hk==0{W=an
goto d
}
hl=int32(*_u16(a,uint32(a6+4)))
if hl==0{W=an
goto d
}
hm=int32(*_u16(a,uint32(a6+6)))
if hm==0{W=an
goto d
}
fQ=cu+8
if fQ!=72{cu=fQ
goto bD
}
W=2
d: *_i32(a,uint32(l0)+uint32(_consts[55]))=W
a7=ca+e9
cv=a7+12
if uint32(b9)<uint32(cv){d=f
goto a
}
fR= *_i32(a,uint32(a7))
*_i32(a,uint32(l0)+uint32(_consts[60]))=fR
fS= *_i32(a,uint32(a7)+4)
*_i32(a,uint32(l0)+uint32(_consts[62]))=fS
fT= *_i32(a,uint32(a7)+8)
*_i32(a,uint32(l0)+uint32(_consts[58]))=fT
fU=31
ao=b9-cv
if 4294836224<=uint32(ao){goto bE
}
cw=base.I32_clz(ao+131072)^fU
bF:hn= *_i32(a,uint32(c)+124)
if uint32(hn)<uint32(cw){cy=1
goto t
}
cx=c+128
fV=cw+1
bG:ho=int32(*_u16(a,uint32(cx)))
if ho!=0{goto bH
}
cy=1
t: *_i32(a,uint32(l0)+uint32(_consts[56]))=cy
if uint32(ao)<=uint32(fR-1){d=f
goto a
}
if uint32(ao)<=uint32(fS-1){d=f
goto a
}
if uint32(ao)<=uint32(fT-1){d=f
goto a
}
d=cv-l5
goto a
aP:T=2
goto c
bh:fP= -44
goto bC
bj:fe=1
g5=fc+fe
*_u16(a,uint32(ak+2))=uint16(g5)
*_u8(a,uint32(aX+z))=uint8(cf)
U=aX-fe
goto bk
bl:fh=0
aY=fh
I=fh
bI:aZ=int32(*_i16(a,uint32(aW+I<<1)))
if aZ<=0{cj=aY
goto u
}
if aZ!=1{goto bJ
}
ch=aY
bK: *_u8(a,uint32(ch+z))=uint8(I)
fm=ch
bL:ci=(fm+aj)&q
if uint32(U)<uint32(ci){fm=ci
goto bL
}
cj=ci
u:if cc!=I{aY=cj
I=I+1
goto bI
}
goto br
bJ:cg=aY
fi=0
bM: *_u8(a,uint32(cg+z))=uint8(I)
fj=cg
bN:a0=(fj+aj)&q
if uint32(U)<uint32(a0){fj=a0
goto bN
}
*_u8(a,uint32(a0+z))=uint8(I)
fk=a0
bO:al=(fk+aj)&q
if uint32(U)<uint32(al){fk=al
goto bO
}
fl=fi+2
if fl!=aZ&32766{cg=al
fi=fl
goto bM
}
if aZ&1==0{cj=al
goto u
}
ch=al
goto bK
bn:cl=0
fs=fq&1073741816
bP:A=cl+(am+fn)
*_i64(a,uint32(A+68))=i
*_i64(a,uint32(A+60))=i
*_i64(a,uint32(A+52))=i
*_i64(a,uint32(A+44))=i
*_i64(a,uint32(A+36))=i
*_i64(a,uint32(A+28))=i
*_i64(a,uint32(A+20))=i
*_i64(a,uint32(A+12))=i
ft=cl- -64
fu=fs-8
if fu!=0{cl=ft
fs=fu
goto bP
}
if fr==0{goto r
}
fv=ft+8
goto bo
bs:fB=fb
goto bt
bu:cq=0
goto bx
bB:a5=base.I32_extend16_s(cs)
*_i32(a,uint32(K-4))=V-a5
fN=y-31+base.I32_clz(a5-1)
*_i32(a,uint32(K))=fN<<16-a5<<(uint(fN)%32)
ct=V+a5
goto s
bz: *_i32(a,uint32(K))=fK+65536
ct=V
goto s
bE:cw=fU
goto bF
bH:fW=2
fX=fV-1
if fX!=0{cx=cx+fW
fV=fX
goto bG
}
cy=fW
goto t
a0:cz= -30
hp= *_i32(a,uint32(l1))
hq= *_i32(a,uint32(l1)+16)
hr= *_i32(a,uint32(l1)+4)
cA=hp-(hq+hr)
hs= *_i32(a,uint32(l0)+uint32(_consts[60]))
if uint32(cA)<=uint32(hs-1){X=cz
goto b
}
ht= *_i32(a,uint32(l0)+uint32(_consts[62]))
if uint32(cA)<=uint32(ht-1){X=cz
goto b
}
hu= *_i32(a,uint32(l0)+uint32(_consts[58]))
if uint32(cA)<=uint32(hu-1){X=cz
goto b
}
goto o
goto o
}
func Fn14961(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var a6,d1,au,av,a7,Z,a8,d2,bJ,bK,g,b,d3,d4,d5,bL int32
var bM,bN,d6,q,aa,d7,a9,d8,bO,bP,d9,ab,ac,ba,aw,ax int32
var bQ,bR,bb,bS,bc,j,ea,eb,bT,bU,bV,bW,c,w,h,k int32
var ec,ed,ad,bd,bX,ee,ef,bY,bZ,b0,b1,ay,b2,be,b3,b4 int32
var b5,bf,eg,eh,ae,b6,az,b7,b8,b9,x,ca,cb,cc,cd,ce int32
var af,y,ei,ej,cf,bg,z,ek,el,cg,r,aA,ch,ci,cj,ck int32
var cl,A,cm,cn,co,cp,cq,ag,B,em,en,cr,bh,C,eo,ep int32
var cs,bi,ct,D,ah,eq,er,cu,E,bj,es,et,cv,aB,ai,cw int32
var bk,l,n,aj,F,cx,aC,eu,G,bl,H,ak,cy,cz,aD,ev int32
var cA,cB,cC,cD,s,aE,ew,aF,I,cE,ex,ey,cF,ez,cG,aG int32
var cH,cI,cJ,cK,cL,cM,J,cN,cO,cP,cQ,cR,al,K,eA,eB int32
var cS,bm,L,eC,eD,cT,t,cU,N,O,cV,cW,cX,bn,bo,cY int32
var cZ,bp,bq,c0,c1,c2,am,e,aH,br,aI,an,aJ,aK,aL,c3 int32
var P,c4,aM,c5,c6,aN,c7,bs,c8,c9,da,ao,Q,eE,eF,db int32
var bt,R,eG,eH,dc,bu,f,dd,bv,de,aO,bw,aP,bx,eI,eJ int32
var df,aQ,dg,aR,dh,di,aS,dj,aT,aU,ap,by,bz,dk,bA,dl int32
var eK,eL,dm,dn,bB,do,eM,dp,aV,bC,u,aW,aX,bD,aY,aZ int32
var i,dq,S,dr,a0,ds,dt,du,dv,T,dw,dx,dy,dz,dA,aq int32
var U,eN,eO,dB,bE,V,eP,eQ,dC,v,a1,dD,dE,dF,dG,dH int32
var W,dI,dJ,dK,dL,dM,ar,X,eR,eS,dN,bF,Y,eT,eU,dO int32
var bG,dP,d,dQ,bH,a2,bI,as,dR,at,dS,a3,a4,eV,dT,dU int32
var dV,dW,dX,o,p,dY,dZ,a5,d0 int32
_=eV
a6=0
d1=m.G0
au=d1-16
m.G0=au
av= *_i32(a,uint32(l1)+4)
a7= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(av+a7){a5=a6
goto d
}
Z=l3-av
if uint32(Z)<=uint32(a7){goto A
}
a8=a7
B:d2=Fn14939(m,l1,a8+av,l4,Z,3,0)
a=m.M
bJ=d2+a8
if uint32(bJ)<uint32(Z){a8=bJ
goto B
}
bK= *_i32(a,uint32(l1)+4)
g=bK
b=l3-bK
C: *_i32(a,uint32(l1)+28)=Z
d3= *_i32(a,uint32(l1)+92)
d4= *_i32(a,uint32(l3))
d5= *_i32(a,uint32(l1)+192)
bL=d3+int32(uint32(d4*-1640531535)>>(uint(32-d5)%32))<<2
bM= *_i32(a,uint32(bL))
bN= *_i32(a,uint32(l1)+100)
d6= *_i32(a,uint32(l1)+188)
q= *_i32(a,uint32(l1)+180)
aa= *_i32(a,uint32(q)+16)
d7= *_i32(a,uint32(q)+188)
a9= *_i32(a,uint32(l1)+16)
d8= *_i32(a,uint32(l1)+184)
bO=int32(1)<<(uint(d8)%32)
if uint32(bO)<uint32(b-a9){goto D
}
bP=a9
E:d9= *_i32(a,uint32(l1)+24)
if d9!=0{goto F
}
ab=bP
G:ac= *_i32(a,uint32(q))
ba= *_i32(a,uint32(q)+4)
aw=ac-ba
ax=ab-aw
bQ=4095
bR= *_i32(a,uint32(l1)+204)
if uint32(bQ)<=uint32(bR){goto H
}
bb=bR
I:bS=l7-1
bc= *_i32(a,uint32(l1)+12)
j=g+bc
ea= *_i32(a,uint32(l1)+196)
eb= *_i32(a,uint32(q)+192)
if 4294967292<uint32(l6){goto J
}
bT=l3+7
bU=1
bV=3
bW=l4-bV
c=l3+bV
w=l6
h=a6
k=bS
K:if w==3{goto L
}
ed= *_i32(a,uint32(l5+w<<2))
ad=ed
M:bd=b-ad
bX=ad-1
if uint32(bX)<uint32(b-bc){goto N
}
if uint32(b-(aa+ax))<=uint32(bX){l=h
n=k
goto b
}
if 4294967292<uint32(bd-bc){l=h
n=k
goto b
}
bf=bd+(ba-ax)
eg= *_i32(a,uint32(bf))
eh= *_i32(a,uint32(l3))
if(eg^eh)&16777215!=0{l=h
n=k
goto b
}
ae=bf+3
b6=c+(ac-ae)
if uint32(b6)<uint32(l4){goto O
}
az=l4
P:b7=az-3
if uint32(c)<uint32(b7){goto Q
}
af=ae
y=c
R:if uint32(az-1)<=uint32(y){bg=af
z=y
goto j
}
ei=int32(*_u16(a,uint32(af)))
ej=int32(*_u16(a,uint32(y)))
if ei!=ej{bg=af
z=y
goto j
}
cf=2
bg=af+cf
z=y+cf
j:if uint32(z)<uint32(az){goto S
}
cg=z
T:r=cg-c
k:if ac==r+ae{goto U
}
ct=r
V:aB=ct
e:ai=aB+3
if uint32(ai)<=uint32(k){l=h
n=k
goto b
}
cw=l0+h<<3
*_i32(a,uint32(cw)+4)=ai
*_i32(a,uint32(cw))=w+(bU-l6)
bk=h+1
if uint32(bb)<uint32(ai){a5=bk
goto d
}
if l3+ai==l4{a5=bk
goto d
}
l=bk
n=ai
b:if w!=l6+2{w=w+1
h=l
k=n
goto K
}
aj=l
F=n
W:cx=1
if uint32(ab)<=uint32(cx){goto X
}
aC=ab
Y:if 2<uint32(F){N=aj
O=F
goto c
}
eu= *_i32(a,uint32(l1)+32)
G=32-eu
bl= *_i32(a,uint32(l3))
H= *_i32(a,uint32(l1)+96)
ak= *_i32(a,uint32(l2))
if uint32(b)<=uint32(ak){goto l
}
cy=(b-ak)&3
if cy!=0{goto Z
}
cD=ak
aa:if 4294967292<uint32(ak-b){goto l
}
s=cD
ab:aE=s+g
ew= *_i32(a,uint32(aE))
aF=900185344
I=2
*_i32(a,uint32(H+int32(uint32(ew*aF)>>(uint(G)%32))<<(uint(I)%32)))=s
cE=1
ex= *_i32(a,uint32(aE+cE))
*_i32(a,uint32(H+int32(uint32(ex*aF)>>(uint(G)%32))<<(uint(I)%32)))=s+cE
ey= *_i32(a,uint32(aE+I))
*_i32(a,uint32(H+int32(uint32(ey*aF)>>(uint(G)%32))<<(uint(I)%32)))=s+I
cF=3
ez= *_i32(a,uint32(aE+cF))
*_i32(a,uint32(H+int32(uint32(ez*aF)>>(uint(G)%32))<<(uint(I)%32)))=s+cF
cG=s+4
if uint32(cG)<uint32(b){s=cG
goto ab
}
l: *_i32(a,uint32(l2))=b
aG= *_i32(a,uint32(H+int32(uint32(bl*900185344)>>(uint(G)%32))<<2))
if uint32(aG)<uint32(aC){N=aj
O=F
goto c
}
cH=b-aG
if 262143<uint32(cH){N=aj
O=F
goto c
}
cI=aG+g
cJ=l4-3
if uint32(cJ)<=uint32(l3){goto ac
}
cK= *_i32(a,uint32(cI))
if cK!=bl{goto ad
}
cL=4
cM=aG+g
J=0
ae:cN=J+(l3+cL)
if uint32(cJ)<=uint32(cN){goto af
}
cO=J+4
cP= *_i32(a,uint32(cM+cL+J))
cQ= *_i32(a,uint32(cN))
if cP==cQ{J=cO
goto ae
}
t=int32(uint32(base.I32_ctz(cP^cQ))>>3)+cO
m:if uint32(t)<3{N=aj
O=F
goto c
}
*_i32(a,uint32(l0)+4)=t
*_i32(a,uint32(l0))=cH+3
if uint32(t)<=uint32(bb){goto ag
}
ah:cU=1
dY=cU
dZ=b+cU
ai: *_i32(a,uint32(l1)+28)=dZ
a5=dY
d:m.G0=au+16
return a5
A:g=av
b=Z
goto C
D:bP=b-bO
goto E
F:ab=a9
goto G
H:bb=bQ
goto I
J:aj=a6
F=bS
goto W
L:ec= *_i32(a,uint32(l5))
ad=ec-1
goto M
n:if uint32(l4-bU)<=uint32(D){E=D
bj=ah
goto o
}
eq=int32(*_u16(a,uint32(ah)))
er=int32(*_u16(a,uint32(D)))
if eq!=er{E=D
bj=ah
goto o
}
cu=2
E=D+cu
bj=ah+cu
o:if uint32(E)<uint32(l4){goto aj
}
cv=E
ak:aB=cv-c
goto e
al:aB=int32(uint32(base.I32_ctz(b0^b1))>>3)
goto e
N:if uint32(bd)<uint32(ab){l=h
n=k
goto b
}
ee= *_i32(a,uint32(l3-ad))
ef= *_i32(a,uint32(l3))
if(ee^ef)&16777215!=0{l=h
n=k
goto b
}
bY=0-ad
bZ=c+bY
if uint32(bW)<=uint32(c){goto am
}
b0= *_i32(a,uint32(bZ))
b1= *_i32(a,uint32(c))
if b0!=b1{goto al
}
ay=0
an:b2=ay+(bY+bT)
be=ay+bT
if uint32(bW)<=uint32(be){D=be
ah=b2
goto n
}
b3=ay+4
b4= *_i32(a,uint32(b2))
b5= *_i32(a,uint32(be))
if b4==b5{ay=b3
goto an
}
aB=int32(uint32(base.I32_ctz(b5^b4))>>3)+b3
goto e
am:D=c
ah=bZ
goto n
ao:r=int32(uint32(base.I32_ctz(b8^b9))>>3)
goto k
O:az=b6
goto P
Q:b8= *_i32(a,uint32(ae))
b9= *_i32(a,uint32(c))
if b8!=b9{goto ao
}
d0=7
x=0
ap:ca=x+(l3+d0)
if uint32(b7)<=uint32(ca){goto aq
}
cb=x+4
cc= *_i32(a,uint32(x+(bf+d0)))
cd= *_i32(a,uint32(ca))
if cc==cd{x=cb
goto ap
}
r=int32(uint32(base.I32_ctz(cd^cc))>>3)+cb
goto k
aq:ce=4
af=ae+x+ce
y=c+x+ce
goto R
S:ek=int32(*_u8(a,uint32(bg)))
el=int32(*_u8(a,uint32(z)))
cg=z+base.B2i32(ek==el)
goto T
U:aA=c+r
ch=l4-3
if uint32(ch)<=uint32(aA){goto ar
}
ci= *_i32(a,uint32(j))
cj= *_i32(a,uint32(aA))
if ci!=cj{goto as
}
ck=4
cl=c+r
A=0
at:cm=cl+ck+A
if uint32(ch)<=uint32(cm){goto au
}
cn=A+4
co= *_i32(a,uint32(A+(j+ck)))
cp= *_i32(a,uint32(cm))
if co==cp{A=cn
goto at
}
bi=int32(uint32(base.I32_ctz(co^cp))>>3)+cn
p:ct=bi+r
goto V
as:bi=int32(uint32(base.I32_ctz(ci^cj))>>3)
goto p
f:if uint32(C)<uint32(l4){goto av
}
cs=C
aw:bi=cs-aA
goto p
q:if uint32(l4-1)<=uint32(B){bh=ag
C=B
goto f
}
em=int32(*_u16(a,uint32(ag)))
en=int32(*_u16(a,uint32(B)))
if em!=en{bh=ag
C=B
goto f
}
cr=2
bh=ag+cr
C=B+cr
goto f
ar:ag=j
B=aA
goto q
au:cq=4
ag=j+A+cq
B=cl+A+cq
goto q
av:eo=int32(*_u8(a,uint32(bh)))
ep=int32(*_u8(a,uint32(C)))
cs=C+base.B2i32(eo==ep)
goto aw
aj:es=int32(*_u8(a,uint32(bj)))
et=int32(*_u8(a,uint32(E)))
cv=E+base.B2i32(es==et)
goto ak
X:aC=cx
goto Y
c:cV=b+9
cW= -1
cX=1
bn=int32(int64(cW<<(uint(d6-cX)%32))^int64(cW))
bo=bN+b&bn<<3
cY=cX<<(uint(ea)%32)
*_i32(a,uint32(bL))=b
if uint32(bM)<uint32(aC){goto ax
}
cZ=b-bn
if uint32(cZ)<=uint32(b){goto ay
}
bp=0
az:bq=4
c0=3
c1=l4-c0
c2=0
am=bo+bq
e=bM
aH=N
br=O
aI=cV
an=bo
aJ=cY
aK=c2
aL=c2
aA:c3=e+g
if uint32(aK)<uint32(aL){goto aB
}
P=aL
aC:c4=c3+P
aM=l3+P
if uint32(c1)<=uint32(aM){goto aD
}
c5= *_i32(a,uint32(c4))
c6= *_i32(a,uint32(aM))
if c5==c6{goto aE
}
bu=int32(uint32(base.I32_ctz(c5^c6))>>3)
r:f=bu+P
if uint32(br)<uint32(f){goto aF
}
aO=aH
bw=br
aP=aI
aG:bx=bN+e&bn<<3
eI=int32(*_u8(a,uint32(f+c3)))
eJ=int32(*_u8(a,uint32(l3+f)))
if uint32(eI)<uint32(eJ){goto aH
}
*_i32(a,uint32(am))=e
if uint32(bp)<uint32(e){goto aI
}
aT=au+12
aU=an
ap=aJ
g:by=0
*_i32(a,uint32(aT))=by
*_i32(a,uint32(aU))=by
if ap==by{o=aO
p=aP
goto a
}
bz=aO
dk=bw
bA=aP
dl=ap
aJ:eK= *_i32(a,uint32(q)+92)
eL= *_i32(a,uint32(l3))
dm= *_i32(a,uint32(eK+int32(uint32(eL*-1640531535)>>(uint(32-eb)%32))<<2))
if uint32(dm)<=uint32(aa){o=bz
p=bA
goto a
}
dn= -1
bB=int32(int64(dn<<(uint(d7-1)%32))^int64(dn))
if uint32(bB)<uint32(aw-aa){goto aK
}
do=aa
aL:eM= *_i32(a,uint32(q)+100)
dp=0
aV=dp
bC=dl-1
u=dm
aW=dp
aX=bz
bD=dk
aY=bA
aM:if uint32(aV)<uint32(aW){goto aN
}
aZ=aW
aO:i=l3+aZ
dq=u+ba
S=dq+aZ
dr=i+(ac-S)
if uint32(dr)<uint32(l4){goto aP
}
a0=l4
aQ:ds=a0-3
if uint32(i)<uint32(ds){goto aR
}
aq=S
U=i
aS:if uint32(a0-1)<=uint32(U){bE=aq
V=U
goto s
}
eN=int32(*_u16(a,uint32(aq)))
eO=int32(*_u16(a,uint32(U)))
if eN!=eO{bE=aq
V=U
goto s
}
dB=2
bE=aq+dB
V=U+dB
s:if uint32(V)<uint32(a0){goto aT
}
dC=V
aU:v=dC-i
t:if ac==v+S{goto aV
}
dP=v
aW:d=dP+aZ
if uint32(bD)<uint32(d){goto aX
}
as=aX
dR=bD
at=aY
aY:if uint32(u)<=uint32(do){o=as
p=at
goto a
}
if bC==0{o=as
p=at
goto a
}
if uint32(d+u)<uint32(aw){goto aZ
}
dS=u+(g+ax)
a0:a3=int32(*_u8(a,uint32(dS+d)))
a4=int32(*_u8(a,uint32(l3+d)))
eV=base.B2i32(uint32(a3)<uint32(a4))
if uint32(a3)<uint32(a4){goto a1
}
dT=aV
a2:if uint32(a3)<uint32(a4){goto a3
}
dU=d
a4:if uint32(a3)<uint32(a4){goto a5
}
dV=0
a6:dW= *_i32(a,uint32(eM+u&bB<<3+dV))
if uint32(aa)<uint32(dW){aV=dT
bC=bC-1
u=dW
aW=dU
aX=as
bD=dR
aY=at
goto aM
}
o=as
p=at
a:dY=o
dZ=p-8
goto ai
Z:cz=cy
aD=ak
a7:ev= *_i32(a,uint32(aD+g))
*_i32(a,uint32(H+int32(uint32(ev*900185344)>>(uint(G)%32))<<2))=aD
cA=1
cB=aD+cA
cC=cz-cA
if cC!=0{cz=cC
aD=cB
goto a7
}
cD=cB
goto aa
ad:t=int32(uint32(base.I32_ctz(bl^cK))>>3)
goto m
h:if uint32(L)<uint32(l4){goto a8
}
cT=L
a9:t=cT-l3
goto m
ac:al=cI
K=l3
ba:if uint32(l4-1)<=uint32(K){bm=al
L=K
goto h
}
eA=int32(*_u16(a,uint32(al)))
eB=int32(*_u16(a,uint32(K)))
if eA!=eB{bm=al
L=K
goto h
}
cS=2
bm=al+cS
L=K+cS
goto h
af:cR=4
al=J+cM+cR
K=l3+J+cR
goto ba
a8:eC=int32(*_u8(a,uint32(bm)))
eD=int32(*_u8(a,uint32(L)))
cT=L+base.B2i32(eC==eD)
goto a9
ag:if l3+t!=l4{N=1
O=t
goto c
}
goto ah
u:dX=0
*_i32(a,uint32(am))=dX
*_i32(a,uint32(an))=dX
o=de
p=bv
goto a
ax: *_i64(a,uint32(bo))=0
bz=N
dk=O
bA=cV
dl=cY
goto aJ
ay:bp=cZ
goto az
aB:P=aK
goto aC
v:if uint32(l4-1)<=uint32(Q){bt=ao
R=Q
goto w
}
eE=int32(*_u16(a,uint32(ao)))
eF=int32(*_u16(a,uint32(Q)))
if eE!=eF{bt=ao
R=Q
goto w
}
db=2
bt=ao+db
R=Q+db
w:if uint32(R)<uint32(l4){goto bb
}
dc=R
bc:bu=dc-aM
goto r
aD:ao=c4
Q=aM
goto v
aE:aN=0
bd:c7=g+bq+(e+P)+aN
bs=aN+(P+(l3+bq))
if uint32(c1)<=uint32(bs){ao=c7
Q=bs
goto v
}
c8=aN+4
c9= *_i32(a,uint32(c7))
da= *_i32(a,uint32(bs))
if c9==da{aN=c8
goto bd
}
bu=int32(uint32(base.I32_ctz(c9^da))>>3)+c8
goto r
bb:eG=int32(*_u8(a,uint32(bt)))
eH=int32(*_u8(a,uint32(R)))
dc=R+base.B2i32(eG==eH)
goto bc
aF:dd=l0+aH<<3
*_i32(a,uint32(dd)+4)=f
*_i32(a,uint32(dd))=b+c0-e
if uint32(aI-e)<uint32(f){goto be
}
bv=aI
bf:de=aH+1
if 4096<uint32(f){goto u
}
if l3+f==l4{goto u
}
aO=de
bw=f
aP=bv
goto aG
be:bv=f+e
goto bf
x:aS=aJ-1
if aS==0{aT=aQ
aU=aR
ap=aS
goto g
}
dj= *_i32(a,uint32(dg))
if uint32(aC)<=uint32(dj){am=aQ
e=dj
aH=aO
br=bw
aI=aP
an=aR
aJ=aS
aK=dh
aL=di
goto aA
}
aT=aQ
aU=aR
ap=aS
goto g
bg:df=bx+4
aQ=am
dg=df
aR=df
dh=f
di=aL
goto x
aH: *_i32(a,uint32(an))=e
if uint32(bp)<uint32(e){goto bg
}
aT=am
aU=au+12
ap=aJ
goto g
aI:aQ=bx
dg=bx
aR=an
dh=aK
di=f
goto x
aK:do=aw-bB
goto aL
aN:aZ=aV
goto aO
bh:v=int32(uint32(base.I32_ctz(dt^du))>>3)
goto t
aP:a0=dr
goto aQ
aR:dt= *_i32(a,uint32(S))
du= *_i32(a,uint32(i))
if dt!=du{goto bh
}
dv=4
T=0
bi:dw=T+(i+dv)
if uint32(ds)<=uint32(dw){goto bj
}
dx=T+4
dy= *_i32(a,uint32(T+(S+dv)))
dz= *_i32(a,uint32(dw))
if dy==dz{T=dx
goto bi
}
v=int32(uint32(base.I32_ctz(dz^dy))>>3)+dx
goto t
bj:dA=4
aq=S+T+dA
U=i+T+dA
goto aS
aT:eP=int32(*_u8(a,uint32(bE)))
eQ=int32(*_u8(a,uint32(V)))
dC=V+base.B2i32(eP==eQ)
goto aU
aV:a1=i+v
dD=l4-3
if uint32(dD)<=uint32(a1){goto bk
}
dE= *_i32(a,uint32(j))
dF= *_i32(a,uint32(a1))
if dE!=dF{goto bl
}
dG=4
dH=i+v
W=0
bm:dI=dH+dG+W
if uint32(dD)<=uint32(dI){goto bn
}
dJ=W+4
dK= *_i32(a,uint32(W+(j+dG)))
dL= *_i32(a,uint32(dI))
if dK==dL{W=dJ
goto bm
}
bG=int32(uint32(base.I32_ctz(dK^dL))>>3)+dJ
y:dP=bG+v
goto aW
bl:bG=int32(uint32(base.I32_ctz(dE^dF))>>3)
goto y
i:if uint32(Y)<uint32(l4){goto bo
}
dO=Y
bp:bG=dO-a1
goto y
z:if uint32(l4-1)<=uint32(X){bF=ar
Y=X
goto i
}
eR=int32(*_u16(a,uint32(ar)))
eS=int32(*_u16(a,uint32(X)))
if eR!=eS{bF=ar
Y=X
goto i
}
dN=2
bF=ar+dN
Y=X+dN
goto i
bk:ar=j
X=a1
goto z
bn:dM=4
ar=j+W+dM
X=dH+W+dM
goto z
bo:eT=int32(*_u8(a,uint32(bF)))
eU=int32(*_u8(a,uint32(Y)))
dO=Y+base.B2i32(eT==eU)
goto bp
aX:dQ=l0+aX<<3
*_i32(a,uint32(dQ)+4)=d
bH=u+ax
*_i32(a,uint32(dQ))=b+3-bH
if uint32(aY-bH)<uint32(d){goto bq
}
a2=aY
br:bI=aX+1
if 4096<uint32(d){o=bI
p=a2
goto a
}
if l3+d==l4{o=bI
p=a2
goto a
}
as=bI
dR=d
at=a2
goto aY
bq:a2=d+bH
goto br
aZ:dS=dq
goto a0
a1:dT=d
goto a2
a3:dU=aW
goto a4
a5:dV=4
goto a6
}
func Fn15016(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,cJ,rG,f0,rH,a5,a6,rI,rJ,f1,rK,rL,rM,cK,a7,rN int32
var rO,rP,rQ,f2,a8,ae,cL,rR,g,d,f3,f4,f5,cM,aR,a9 int32
var f6,rS,rT,f7,rU,rV,ba,f8,cN,f9,ga,gb,af,gc,gd,bb int32
var ge,rW,bc,gf,gg,rX,rY,rZ,r0,cO,cP,gh,bd,be,ag,D int32
var cQ,gi,gj,E,gk,bf,gl,bg,gm,gn,gp,gq,r1,r2,F,gr int32
var gs,cR,gt,r3,r4,gu,gv,bh,gw,r,j,r5,bi,A,gx,gy int32
var cS,bj,gz,G,gA,bk,gB,bl,gC,gD,gE,gF,r6,r7,H,gG int32
var gH,cT,gI,r8,r9,gJ,gK,bm,ah,sa,gL,gM,cU,sb,gN,gO int32
var gP,sc,gQ,sd,se,gR,gS,gT,gU,gV,sf,gW,I,gX,bn,gY int32
var bo,gZ,g0,g1,g2,sg,sh,J,g3,g4,cV,g5,si,sj,g6,g7 int32
var bp,g8,g9,sk,ha,cW,sl,bq,hb,sm,ai,hc,hd,br,sn,so int32
var sp,cX,cY,cZ,he,hf,bs,hg,hh,c0,sq,c1,sr,bt,hi,hj int32
var ss,st,su,c2,sv,hk,sw,sx,c3,hl,hm,hn,c4,c5,bu,ho int32
var bv,hp,sy,sz,sA,sB,sC,c6,aj,hq,c7,hr,c8,hs,c9,ht int32
var da,hu,sD,sE,hv,hw,hx,sF,sG,k,hy,hz,sH,hA,sI,hB int32
var sJ,hC,sK,hD,sL,hE,sM,hF,sN,hG,sO,hH,sP,hI,sQ,hJ int32
var sR,hK,sS,hL,sT,sU,bw,hM,aS,hN,hO,db,sV,hP,hQ,hR int32
var ak,hS,aT,dc,hT,hU,hV,hW,hX,hY,hZ,dd,h0,h1,bx,h2 int32
var h3,h4,al,de,sW,h,e,h5,h6,h7,df,aU,by,h8,sX,sY int32
var h9,sZ,s0,bz,ia,dg,ib,ic,id,am,ie,ig,bA,ih,s1,bB int32
var ii,ij,s2,s3,s4,s5,dh,di,ik,bC,bD,an,K,dj,il,im int32
var L,in,bE,io,bF,ip,iq,ir,is,s6,s7,N,it,iu,dk,iv int32
var s8,s9,iw,ix,bG,iy,s,l,ta,bH,B,iz,iA,dl,bI,iB int32
var O,iC,bJ,iD,bK,iE,iF,iG,iH,tb,tc,P,iI,iJ,dm,iK int32
var td,te,iL,iM,bL,ao,tf,iN,iO,dn,tg,iP,iQ,iR,th,iS int32
var ti,tj,iT,iU,iV,iW,iX,tk,iY,Q,iZ,bM,i0,bN,i1,i2 int32
var i3,i4,tl,tm,R,i5,i6,do,i7,tn,to,i8,i9,bO,ja,jb int32
var tp,jc,dp,tq,bP,jd,tr,ap,je,jf,bQ,ts,tt,tu,dq,dr int32
var ds,jg,jh,bR,ji,jj,dt,tv,du,tw,bS,jk,jl,tx,ty,tz int32
var dv,tA,jm,tB,tC,dw,jn,jo,jp,dx,dy,bT,jq,bU,jr,tD int32
var tE,tF,tG,tH,dz,aq,js,dA,jt,dB,ju,dC,jv,dD,jw,tI int32
var tJ,jx,jy,jz,tK,tL,n,jA,jB,tM,jC,tN,jD,tO,jE,tP int32
var jF,tQ,jG,tR,jH,tS,jI,tT,jJ,tU,jK,tV,jL,tW,jM,tX int32
var jN,tY,tZ,bV,jO,aV,jP,jQ,dE,t0,jR,jS,jT,ar,jU,aW int32
var dF,jV,jW,jX,jY,jZ,j0,j1,dG,j2,j3,bW,j4,j5,j6,dH int32
var S,dI,t1,j7,j8,j9,t,dJ,dK,ka,dL,dM,dN,as,bX,kb int32
var t2,t3,kc,t4,t5,t6,t7,t8,t9,ua,ub,kd,uc,ke,kf,kg int32
var kh,ki,kj,kk,kl,km,dO,bY,dP,ud,kn,ko,kp,kq,u,dQ int32
var dR,kr,dS,dT,dU,at,bZ,ks,ue,uf,kt,ug,uh,ui,uj,uk int32
var ul,um,un,ku,uo,kv,kw,kx,ky,kz,kA,kB,kC,kD,au,dV int32
var up,i,f,kE,kF,kG,dW,aX,b0,kH,uq,ur,kI,us,ut,b1 int32
var kJ,dX,kK,kL,kM,av,kN,kO,b2,kP,uu,b3,kQ,kR,uv,uw int32
var ux,uy,dY,dZ,kS,b4,b5,aw,T,d0,kT,kU,U,kV,b6,kW int32
var b7,kX,kY,kZ,k0,uz,uA,V,k1,k2,d1,k3,uB,uC,k4,k5 int32
var b8,k6,v,o,uD,b9,C,k7,k8,d2,ca,k9,W,la,cb,lb int32
var cc,lc,ld,le,lf,uE,uF,X,lg,lh,d3,li,uG,uH,lj,lk int32
var cd,ax,uI,ll,lm,d4,uJ,ln,lo,lp,uK,lq,uL,uM,lr,ls int32
var lt,lu,lv,uN,lw,Y,lx,ce,ly,cf,lz,lA,lB,lC,uO,uP int32
var Z,lD,lE,d5,lF,uQ,uR,lG,lH,cg,lI,lJ,uS,lK,d6,uT int32
var ch,lL,uU,ay,lM,lN,ci,uV,uW,uX,d7,d8,d9,lO,lP,cj int32
var lQ,lR,ea,uY,eb,uZ,ck,lS,lT,u0,u1,u2,ec,u3,lU,u4 int32
var u5,ed,lV,lW,lX,ee,ef,cl,lY,cm,lZ,u6,u7,u8,u9,va int32
var eg,az,l4,eh,l5,ei,l6,ej,l7,ek,l8,vb,vc,l9,ma,mb int32
var vd,ve,p,mc,md,vf,me,vg,mf,vh,mg,vi,mh,vj,mi,vk int32
var mj,vl,mk,vm,ml,vn,mm,vo,mn,vp,mo,vq,mp,vr,vs,cn int32
var mq,aY,mr,ms,el,vt,mt,mu,mv,aA,mw,aZ,em,mx,my,mz int32
var mA,mB,mC,mD,en,mE,mF,co,mG,mH,mI,vu,vv,vw,vx,vy int32
var vz,vA,vB,vC,vD,vE,vF,vG,vH,vI,vJ,vK,mJ,c,eo,mK int32
var vL,ep,mL,vM,mM,eq,cp,vN,mN,mO,mP,vO,mQ,vP,vQ,mR int32
var er,cq,vR,mS,mT,mU,vS,mV,vT,vU,mW,mX,vV,mY,es,cr int32
var mZ,m0,vW,m1,vX,vY,m2,vZ,et,v0,m3,aB,v1,m4,v2,m5 int32
var v3,m6,v4,m7,m8,v5,v6,v7,v8,v9,eu,cs,wa,m9,na,nb int32
var wb,nc,wc,wd,nd,we,wf,wg,ne,wh,nf,wi,wj,ev,wk,ng int32
var ew,ex,nh,ey,wl,ni,ez,nj,nk,nl,wm,nm,wn,wo,nn,no int32
var wp,np,ct,eA,wq,nq,eB,eC,nr,ns,wr,nt,ws,wt,nu,nv int32
var nw,cu,aa,wu,eD,eE,nx,ny,nz,wv,nA,ww,wx,nB,nC,nD int32
var nE,nF,eF,cv,nG,eG,nH,nI,cw,eH,nJ,eI,nK,nL,wy,nM int32
var wz,wA,nN,nO,nP,eJ,ab,wB,eK,eL,nQ,nR,nS,wC,nT,wD int32
var wE,nU,nV,wF,wG,a0,nW,nX,wH,cx,eM,wI,nY,nZ,n0,n1 int32
var wJ,n2,wK,wL,n3,n4,wM,wN,eN,aC,eO,eP,a1,n5,n6,n7 int32
var wO,n8,wP,wQ,n9,eQ,aD,oa,ob,oc,wR,od,wS,wT,oe,eR int32
var aE,eS,of,og,oh,wU,oi,wV,wW,oj,ok,eT,cy,ol,eU,wX int32
var om,eV,on,oo,wY,op,wZ,w0,oq,or,os,eW,ot,eX,eY,ou int32
var ov,ow,eZ,aF,e0,e1,w,e2,ox,oy,aG,a2,oz,w1,oA,cz int32
var w2,oB,oC,e3,oD,oE,w3,oF,w4,w5,oG,oH,w6,e4,oI,x int32
var w7,oJ,oK,oL,e5,oM,oN,w8,oO,w9,xa,oP,oQ,xb,e6,cA int32
var oR,xc,oS,e7,e8,oT,oU,xd,oV,xe,xf,oW,oX,aH,e9,fa int32
var oY,oZ,o0,xg,o1,xh,xi,o2,xj,xk,o3,o4,fb,fc,o5,o6 int32
var xl,o7,xm,xn,o8,o9,aI,fd,fe,pa,pb,pc,xo,pd,xp,xq int32
var pe,xr,xs,pf,ff,fg,pg,ph,xt,pi,xu,xv,pj,pk,aJ,fh int32
var fi,pl,pm,pn,xw,po,xx,xy,pp,xz,xA,aK,pq,xB,pr,ps int32
var pt,pu,pv,pw,px,py,fj,fk,pz,pA,pB,fl,aL,fm,fn,y int32
var fo,pC,pD,aM,a3,pE,xC,pF,cB,xD,pG,pH,fp,pI,pJ,xE int32
var pK,xF,xG,pL,pM,xH,fq,pN,z,xI,pO,pP,pQ,fr,pR,pS int32
var xJ,pT,xK,xL,pU,pV,xM,fs,cC,pW,xN,pX,ft,fu,pY,pZ int32
var xO,p0,xP,xQ,p1,p2,aN,fv,fw,p3,p4,p5,xR,p6,xS,xT int32
var p7,xU,xV,p8,p9,fx,fy,qa,qb,xW,qc,xX,xY,qd,qe,aO int32
var fz,fA,qf,qg,qh,xZ,qi,x0,x1,qj,x2,x3,qk,fB,fC,ql int32
var qm,x4,qn,x5,x6,qo,qp,aP,fD,fE,qq,qr,qs,x7,qt,x8 int32
var x9,qu,ya,yb,aQ,qv,yc,qw,qx,qy,qz,qA,qB,qC,qD,qE int32
var yd,ye,fF,yf,qF,fG,fH,qG,fI,yg,qH,fJ,qI,qJ,qK,yh int32
var qL,yi,yj,qM,qN,yk,qO,fK,qP,fL,yl,qQ,fM,fN,qR,qS int32
var ym,qT,yn,yo,qU,qV,qW,cD,ac,yp,fO,fP,qX,qY,qZ,yq int32
var q0,yr,ys,q1,q2,q3,q4,q5,fQ,cE,q6,fR,q7,q8,fS,q9 int32
var fT,ra,fU,rb,rc,yt,rd,yu,yv,re,rf,rg,fV,ad,yw,fW int32
var fX,rh,ri,rj,yx,rk,yy,yz,rl,rm,yA,yB,a4,rn,ro,yC int32
var cF,fY,yD,rp,rq,rr,rs,yE,rt,yF,yG,ru,rv,yH,fZ,rw int32
var rx,ry,b,yI,rz,rA,rB,yJ,yK,rC,yL,yM,rD,yN,yO,rE int32
var yP,rF int32
var cG,cH,cI int64
_,_,_,_,_,_,_,_=rW,s1,uc,uo,uu,wh,xB,yc
q=l2
cJ=0
rG= *_i32(a,uint32(l0)+132)
if cJ<rG{goto ac
}
er=q+5
E:if l1==0{goto F
}
if uint32(er)<uint32(q+4){goto F
}
ad:cq= *_i32(a,uint32(l0)+uint32(_consts[63]))
if 14<=cq{goto ae
}
vV=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
mY=int32(int64(vV)|int64(l3<<(uint(cq)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(mY)
es=mY
cr=cq+3
af: *_i32(a,uint32(l0)+uint32(_consts[63]))=cr
if 9<=cr{goto ag
}
if cr<=0{goto G
}
m2= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=m2+1
vZ= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(m2+vZ))=uint8(es)
G:et=0
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(et)
v0= *_i32(a,uint32(l0)+uint32(_consts[63]))
*_i32(a,uint32(l0)+uint32(_consts[63]))=et
m3= *_i32(a,uint32(l0)+20)
aB=1
*_i32(a,uint32(l0)+20)=m3+aB
*_i32(a,uint32(l0)+uint32(_consts[65]))=(v0-aB)&7+aB
v1= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(m3+v1))=uint8(q)
m4= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=m4+aB
v2= *_i32(a,uint32(l0)+8)
m5=8
v3=int32(uint32(q)>>(uint(m5)%32))
*_u8(a,uint32(m4+v2))=uint8(v3)
m6= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=m6+aB
v4= *_i32(a,uint32(l0)+8)
m7=q^65535
*_u8(a,uint32(m6+v4))=uint8(m7)
m8= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=m8+aB
v5= *_i32(a,uint32(l0)+8)
v6=int32(uint32(m7)>>(uint(m5)%32))
*_u8(a,uint32(m8+v5))=uint8(v6)
if q==et{goto H
}
if q==0{goto H
}
v7= *_i32(a,uint32(l0)+8)
v8= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,v7+v8,l1,q)
H:v9= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=v9+q
I:fZ=0
ah:rw=l0+fZ
rx=0
*_u16(a,uint32(rw+152))=uint16(rx)
*_u16(a,uint32(rw+148))=uint16(rx)
ry=fZ+8
if ry!=1144{fZ=ry
goto ah
}
b=0
*_u16(a,uint32(l0)+2756)=uint16(b)
*_u16(a,uint32(l0)+2752)=uint16(b)
*_u16(a,uint32(l0)+2748)=uint16(b)
*_u16(a,uint32(l0)+2744)=uint16(b)
*_u16(a,uint32(l0)+2740)=uint16(b)
*_u16(a,uint32(l0)+2736)=uint16(b)
*_u16(a,uint32(l0)+2732)=uint16(b)
*_u16(a,uint32(l0)+2728)=uint16(b)
*_u16(a,uint32(l0)+2724)=uint16(b)
*_u16(a,uint32(l0)+2720)=uint16(b)
*_u16(a,uint32(l0)+2716)=uint16(b)
*_u16(a,uint32(l0)+2712)=uint16(b)
*_u16(a,uint32(l0)+2708)=uint16(b)
*_u16(a,uint32(l0)+2704)=uint16(b)
*_u16(a,uint32(l0)+2700)=uint16(b)
*_u16(a,uint32(l0)+2696)=uint16(b)
*_u16(a,uint32(l0)+2692)=uint16(b)
*_u16(a,uint32(l0)+2688)=uint16(b)
*_u16(a,uint32(l0)+2684)=uint16(b)
*_u16(a,uint32(l0)+2556)=uint16(b)
*_u16(a,uint32(l0)+2552)=uint16(b)
*_u16(a,uint32(l0)+2548)=uint16(b)
*_u16(a,uint32(l0)+2544)=uint16(b)
*_u16(a,uint32(l0)+2540)=uint16(b)
*_u16(a,uint32(l0)+2536)=uint16(b)
*_u16(a,uint32(l0)+2532)=uint16(b)
*_u16(a,uint32(l0)+2528)=uint16(b)
*_u16(a,uint32(l0)+2524)=uint16(b)
*_u16(a,uint32(l0)+2520)=uint16(b)
*_u16(a,uint32(l0)+2516)=uint16(b)
*_u16(a,uint32(l0)+2512)=uint16(b)
*_u16(a,uint32(l0)+2508)=uint16(b)
*_u16(a,uint32(l0)+2504)=uint16(b)
*_u16(a,uint32(l0)+2500)=uint16(b)
*_u16(a,uint32(l0)+2496)=uint16(b)
*_u16(a,uint32(l0)+2492)=uint16(b)
*_u16(a,uint32(l0)+2488)=uint16(b)
*_u16(a,uint32(l0)+2484)=uint16(b)
*_u16(a,uint32(l0)+2480)=uint16(b)
*_u16(a,uint32(l0)+2476)=uint16(b)
*_u16(a,uint32(l0)+2472)=uint16(b)
*_u16(a,uint32(l0)+2468)=uint16(b)
*_u16(a,uint32(l0)+2464)=uint16(b)
*_u16(a,uint32(l0)+2460)=uint16(b)
*_u16(a,uint32(l0)+2456)=uint16(b)
*_u16(a,uint32(l0)+2452)=uint16(b)
*_u16(a,uint32(l0)+2448)=uint16(b)
*_u16(a,uint32(l0)+2444)=uint16(b)
*_u16(a,uint32(l0)+2440)=uint16(b)
*_i64(a,uint32(l0)+uint32(_consts[66]))=0
yI=1
*_u16(a,uint32(l0)+1172)=uint16(yI)
*_i32(a,uint32(l0)+uint32(_consts[67]))=b
*_i32(a,uint32(l0)+uint32(_consts[68]))=b
if l3!=0{goto ai
}
aj:return
J: *_i32(a,uint32(l0)+uint32(_consts[63]))=aC
eO= *_i32(a,uint32(l0)+2844)
eP=eO+65280
a1= *_i32(a,uint32(l0)+2856)
if 12<=aC{goto ak
}
eQ=int32(int64(eN)|int64(eP<<(uint(aC)%32)))
aD=aC+5
al: *_i32(a,uint32(l0)+uint32(_consts[63]))=aD
if 12<=aD{goto am
}
eR=int32(int64(eQ)|int64(a1<<(uint(aD)%32)))
aE=aD+5
an: *_i32(a,uint32(l0)+uint32(_consts[63]))=aE
eS=c+65533
if 13<=aE{goto ao
}
ok=int32(int64(eR)|int64(eS<<(uint(aE)%32)))
eT=aE+4
ap: *_i32(a,uint32(l0)+uint32(_consts[63]))=eT
cy=eT
ol=ok
eU= -1
aq:wX=int32(*_u8(a,uint32(eU)+uint32(_consts[69])))
om=int32(*_u16(a,uint32(l0+wX<<2)+2686))
eV=int32(int64(ol)|int64(om<<(uint(cy)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(eV)
if 14<=cy{goto ar
}
os=eV
eW=cy+3
as: *_i32(a,uint32(l0)+uint32(_consts[63]))=eW
ot=eU+1
if c!=ot{cy=eW
ol=os
eU=ot
goto aq
}
eX=0
if eX<=eO{goto at
}
au:fj=0
if fj<=a1{goto av
}
aw:qE=0
yd= *_i32(a,uint32(l0)+uint32(_consts[68]))
if yd==qE{goto ax
}
fF=qE
ay:yf= *_i32(a,uint32(l0)+uint32(_consts[70]))
qF=yf+fF
fG=int32(*_u8(a,uint32(qF+2)))
fH=int32(*_u16(a,uint32(qF)))
if fH==0{goto az
}
qO=int32(*_u8(a,uint32(fG)+uint32(_consts[71])))
fK=qO<<2
qP=S+fK
fL=int32(*_u16(a,uint32(qP)+1030))
yl=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
qQ=int32(*_u16(a,uint32(qP)+1028))
fM= *_i32(a,uint32(l0)+uint32(_consts[63]))
fN=int32(int64(yl)|int64(qQ<<(uint(fM)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(fN)
if 16-fL<fM{goto aA
}
cD=fN
ac=fL+fM
aB: *_i32(a,uint32(l0)+uint32(_consts[63]))=ac
if 236<=uint32((qO-28)&255){goto aC
}
cE=ac
q6=cD
aD:fR=fH-1
if uint32(fH)<257{goto aE
}
q7=int32(uint32(fR)>>7)+24047872
aF:q8=int32(*_u8(a,uint32(q7)))
fS=q8<<2
q9=bY+fS
fT=int32(*_u16(a,uint32(q9)+2))
ra=int32(*_u16(a,uint32(q9)))
fU=int32(int64(q6)|int64(ra<<(uint(cE)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(fU)
if 16-fT<cE{goto aG
}
fV=fU
ad=cE+fT
aH: *_i32(a,uint32(l0)+uint32(_consts[63]))=ad
if uint32(q8)<4{rn=ad
goto aI
}
yw= *_i32(a,uint32(fS)+uint32(_consts[72]))
fW=fR-yw
fX= *_i32(a,uint32(fS)+uint32(_consts[73]))
if 16-fX<ad{goto aJ
}
yB=int32(int64(fV)|int64(fW<<(uint(ad)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(yB)
a4=ad+fX
e: *_i32(a,uint32(l0)+uint32(_consts[63]))=a4
rn=a4
aI:ro=fF+3
yC= *_i32(a,uint32(l0)+uint32(_consts[68]))
if uint32(ro)<uint32(yC){fF=ro
goto ay
}
cF=rn
aK:fY=int32(*_u16(a,uint32(S)+1026))
yD=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
rp=int32(*_u16(a,uint32(S)+1024))
rq=int32(int64(yD)|int64(rp<<(uint(cF)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(rq)
if 16-fY<cF{goto aL
}
*_i32(a,uint32(l0)+uint32(_consts[63]))=cF+fY
aM:goto I
aN:wN=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
eN=int32(int64(wN)|int64(eq<<(uint(cp)%32)))
aC=cp+3
goto J
F:eu=l3+2
cs= *_i32(a,uint32(l0)+uint32(_consts[63]))
if 14<=cs{goto aO
}
wf=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
wg=int32(int64(wf)|int64(eu<<(uint(cs)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(wg)
ne=cs+3
aP: *_i32(a,uint32(l0)+uint32(_consts[63]))=ne
wh=24048384
nf=0
wi= *_i32(a,uint32(l0)+uint32(_consts[68]))
if wi==nf{goto aQ
}
ev=nf
aR:wk= *_i32(a,uint32(l0)+uint32(_consts[70]))
ng=wk+ev
ew=int32(*_u8(a,uint32(ng+2)))
ex=int32(*_u16(a,uint32(ng)))
if ex==0{goto aS
}
np=int32(*_u8(a,uint32(ew)+uint32(_consts[71])))
ct=np<<2
eA=int32(*_u16(a,uint32(ct)+uint32(_consts[74])))
wq=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
nq=int32(*_u16(a,uint32(ct)+uint32(_consts[75])))
eB= *_i32(a,uint32(l0)+uint32(_consts[63]))
eC=int32(int64(wq)|int64(nq<<(uint(eB)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(eC)
if 16-eA<eB{goto aT
}
cu=eC
aa=eA+eB
aU: *_i32(a,uint32(l0)+uint32(_consts[63]))=aa
if 236<=uint32((np-28)&255){goto aV
}
cv=aa
nG=cu
aW:eG=ex-1
if uint32(ex)<257{goto aX
}
nH=int32(uint32(eG)>>7)+24047872
aY:nI=int32(*_u8(a,uint32(nH)))
cw=nI<<2
eH=int32(*_u16(a,uint32(cw)+uint32(_consts[76])))
nJ=int32(*_u16(a,uint32(cw)+uint32(_consts[77])))
eI=int32(int64(nG)|int64(nJ<<(uint(cv)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(eI)
if 16-eH<cv{goto aZ
}
eJ=eI
ab=cv+eH
a0: *_i32(a,uint32(l0)+uint32(_consts[63]))=ab
if uint32(nI)<4{nW=ab
goto a1
}
wB= *_i32(a,uint32(cw)+uint32(_consts[72]))
eK=eG-wB
eL= *_i32(a,uint32(cw)+uint32(_consts[73]))
if 16-eL<ab{goto a2
}
wG=int32(int64(eJ)|int64(eK<<(uint(ab)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(wG)
a0=ab+eL
f: *_i32(a,uint32(l0)+uint32(_consts[63]))=a0
nW=a0
a1:nX=ev+3
wH= *_i32(a,uint32(l0)+uint32(_consts[68]))
if uint32(nX)<uint32(wH){ev=nX
goto aR
}
cx=nW
a3:eM=int32(*(*uint16)(unsafe.Add(a,_consts[78])))
wI=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
nY=int32(*(*uint16)(unsafe.Add(a,_consts[79])))
nZ=int32(int64(wI)|int64(nY<<(uint(cx)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(nZ)
if 16-eM<cx{goto a4
}
*_i32(a,uint32(l0)+uint32(_consts[63]))=cx+eM
a5:goto I
ac:f0= *_i32(a,uint32(l0))
rH= *_i32(a,uint32(f0)+44)
if rH==2{goto a6
}
a7:ae=l0+2840
cL=0
rR=m.G0
g=rR-32
*_i64(a,uint32(l0)+uint32(_consts[80]))=2461016260608
d= *_i32(a,uint32(ae))
f3= *_i32(a,uint32(ae)+8)
f4= *_i32(a,uint32(f3))
f5= -1
cM= *_i32(a,uint32(f3)+12)
if cL<cM{goto a8
}
f9=cL
ga=f5
a9:gb=f9
af=ga
ba:gc=1
gd=gb+gc
*_i32(a,uint32(l0)+uint32(_consts[80]))=gd
bb=2
ge=af+gc
rW=base.B2i32(af<bb)
if af<bb{goto bb
}
bc=0
bc: *_i32(a,uint32(l0+2908+gd<<(uint(bb)%32)))=bc
gf=bc<<2
gg=1
*_u16(a,uint32(d+gf))=uint16(gg)
rX=0
*_u8(a,uint32(bc+(l0+5208)))=uint8(rX)
rY= *_i32(a,uint32(l0)+uint32(_consts[67]))
*_i32(a,uint32(l0)+uint32(_consts[67]))=rY-gg
if f4!=0{goto bd
}
be:if af<bb{goto bf
}
cO=af
bg:cP= *_i32(a,uint32(l0)+uint32(_consts[80]))
if cP<2{gb=cP
af=cO
goto ba
}
gh=cP
bd=cO
bh: *_i32(a,uint32(ae)+4)=bd
be=l0+5208
ag=l0+2908
D=int32(uint32(gh)>>1)
bi:cQ= *_i32(a,uint32(ag+D<<2))
gi=D<<1
gj= *_i32(a,uint32(l0)+uint32(_consts[80]))
if gj<gi{bh=D
goto g
}
E=gi
gk=gj
bf=D
bj:if gk<=E{F=E
goto h
}
gl=E|1
bg=2
gm= *_i32(a,uint32(ag+gl<<(uint(bg)%32)))
gn=int32(*_u16(a,uint32(d+gm<<(uint(bg)%32))))
gp= *_i32(a,uint32(ag+E<<(uint(bg)%32)))
gq=int32(*_u16(a,uint32(d+gp<<(uint(bg)%32))))
if uint32(gq)<=uint32(gn){goto bk
}
bl:F=gl
h:gr=int32(*_u16(a,uint32(d+cQ<<2)))
gs=2
cR= *_i32(a,uint32(ag+F<<(uint(gs)%32)))
gt=int32(*_u16(a,uint32(d+cR<<(uint(gs)%32))))
if uint32(gr)<uint32(gt){goto bm
}
if gr!=gt{goto K
}
r3=int32(*_u8(a,uint32(be+cQ)))
r4=int32(*_u8(a,uint32(cR+be)))
if uint32(r4)<uint32(r3){goto K
}
bh=bf
g: *_i32(a,uint32(ag+bh<<2))=cQ
gw=1
if gw<D{D=D-gw
goto bi
}
r=l0+5208
j=l0+2908
r5= *_i32(a,uint32(l0)+uint32(_consts[80]))
bi=r5
A=cM
bn:gx=1
gy=bi-gx
*_i32(a,uint32(l0)+uint32(_consts[80]))=gy
cS= *_i32(a,uint32(l0)+2912)
bj= *_i32(a,uint32(j+bi<<2))
*_i32(a,uint32(l0)+2912)=bj
if bi<3{bm=gx
goto i
}
gz=2
G=gz
gA=gy
bk=1
bo:if gA<=G{H=G
goto j
}
gB=G|1
bl=2
gC= *_i32(a,uint32(j+gB<<(uint(bl)%32)))
gD=int32(*_u16(a,uint32(d+gC<<(uint(bl)%32))))
gE= *_i32(a,uint32(j+G<<(uint(bl)%32)))
gF=int32(*_u16(a,uint32(d+gE<<(uint(bl)%32))))
if uint32(gF)<=uint32(gD){goto bp
}
bq:H=gB
j:gG=int32(*_u16(a,uint32(d+bj<<(uint(gz)%32))))
gH=2
cT= *_i32(a,uint32(j+H<<(uint(gH)%32)))
gI=int32(*_u16(a,uint32(d+cT<<(uint(gH)%32))))
if uint32(gG)<uint32(gI){goto br
}
if gG!=gI{goto L
}
r8=int32(*_u8(a,uint32(r+bj)))
r9=int32(*_u8(a,uint32(cT+r)))
if uint32(r9)<uint32(r8){goto L
}
bm=bk
i:ah=2
*_i32(a,uint32(j+bm<<(uint(ah)%32)))=bj
sa= *_i32(a,uint32(l0)+uint32(_consts[81]))
gL=1
gM=sa-gL
*_i32(a,uint32(l0)+uint32(_consts[81]))=gM
cU= *_i32(a,uint32(l0)+2912)
*_i32(a,uint32(j+gM<<(uint(ah)%32)))=cS
sb= *_i32(a,uint32(l0)+uint32(_consts[81]))
gN=sb-gL
*_i32(a,uint32(l0)+uint32(_consts[81]))=gN
*_i32(a,uint32(j+gN<<(uint(ah)%32)))=cU
gO=d+A<<(uint(ah)%32)
gP=d+cU<<(uint(ah)%32)
sc=int32(*_u16(a,uint32(gP)))
gQ=d+cS<<(uint(ah)%32)
sd=int32(*_u16(a,uint32(gQ)))
se=sc+sd
*_u16(a,uint32(gO))=uint16(se)
gR=r+A
gS=int32(*_u8(a,uint32(r+cS)))
gT=int32(*_u8(a,uint32(cU+r)))
if uint32(gT)<uint32(gS){goto bs
}
gU=gT
bt:gV=1
sf=gU+gV
*_u8(a,uint32(gR))=uint8(sf)
*_u16(a,uint32(gP)+2)=uint16(A)
*_u16(a,uint32(gQ)+2)=uint16(A)
*_i32(a,uint32(l0)+2912)=A
gW= *_i32(a,uint32(l0)+uint32(_consts[80]))
if gW<2{bp=gV
goto k
}
I=2
gX=gW
bn=1
bu:if gX<=I{J=I
goto l
}
gY=I|1
bo=2
gZ= *_i32(a,uint32(j+gY<<(uint(bo)%32)))
g0=int32(*_u16(a,uint32(d+gZ<<(uint(bo)%32))))
g1= *_i32(a,uint32(j+I<<(uint(bo)%32)))
g2=int32(*_u16(a,uint32(d+g1<<(uint(bo)%32))))
if uint32(g2)<=uint32(g0){goto bv
}
bw:J=gY
l:g3=int32(*_u16(a,uint32(gO)))
g4=2
cV= *_i32(a,uint32(j+J<<(uint(g4)%32)))
g5=int32(*_u16(a,uint32(d+cV<<(uint(g4)%32))))
if uint32(g3)<uint32(g5){goto bx
}
if g3!=g5{goto M
}
si=int32(*_u8(a,uint32(gR)))
sj=int32(*_u8(a,uint32(cV+r)))
if uint32(sj)<uint32(si){goto M
}
bp=bn
k:g8=1
*_i32(a,uint32(j+bp<<2))=A
g9= *_i32(a,uint32(l0)+uint32(_consts[80]))
if g8<g9{bi=g9
A=A+g8
goto bn
}
sk= *_i32(a,uint32(l0)+uint32(_consts[81]))
ha=sk-1
*_i32(a,uint32(l0)+uint32(_consts[81]))=ha
cW=2
sl= *_i32(a,uint32(l0)+2912)
*_i32(a,uint32(j+ha<<(uint(cW)%32)))=sl
bq= *_i32(a,uint32(ae)+8)
hb= *_i32(a,uint32(bq))
sm= *_i32(a,uint32(bq)+4)
ai= *_i32(a,uint32(bq)+16)
hc= *_i32(a,uint32(bq)+8)
hd= *_i32(a,uint32(ae)+4)
br= *_i32(a,uint32(ae))
cG=0
*_i64(a,uint32(l0)+2900)=cG
*_i64(a,uint32(l0)+2892)=cG
*_i64(a,uint32(l0)+2884)=cG
*_i64(a,uint32(l0)+2876)=cG
sn= *_i32(a,uint32(l0)+uint32(_consts[81]))
so= *_i32(a,uint32(j+sn<<(uint(cW)%32)))
sp=0
*_u16(a,uint32(br+so<<(uint(cW)%32))+2)=uint16(sp)
cX= *_i32(a,uint32(l0)+uint32(_consts[81]))
if 571<cX{goto m
}
cY=l0+2876
cZ=cX<<2+l0+2912
he=0
hf=cX-572
by:bs= *_i32(a,uint32(cZ))
hg=2
hh=bs<<(uint(hg)%32)
c0=br+hh
sq=int32(*_u16(a,uint32(c0)+2))
c1=int32(*_u16(a,uint32(br+sq<<(uint(hg)%32))+2))
sr=base.B2i32(ai<=c1)
if ai<=c1{goto bz
}
bt=c1+1
bA: *_u16(a,uint32(c0)+2)=uint16(bt)
if hd<bs{goto N
}
hi=1
hj=cY+bt<<(uint(hi)%32)
ss=int32(*_u16(a,uint32(hj)))
st=ss+hi
*_u16(a,uint32(hj))=uint16(st)
if hc<=bs{goto bB
}
c2=0
bC:sv= *_i32(a,uint32(l0)+uint32(_consts[67]))
hk=int32(*_u16(a,uint32(c0)))
*_i32(a,uint32(l0)+uint32(_consts[67]))=sv+hk*(c2+bt)
if hb==0{goto N
}
sw= *_i32(a,uint32(l0)+uint32(_consts[66]))
sx=int32(*_u16(a,uint32(hb+hh)+2))
*_i32(a,uint32(l0)+uint32(_consts[66]))=sw+(c2+sx)*hk
N:c3=he+sr
hl=hf+1
if hl!=0{cZ=cZ+4
he=c3
hf=hl
goto by
}
if c3==0{goto m
}
hm=ai<<1
hn=cY+hm
c4=c3
bD:c5=l0+hm+2878
bE:bu=c5-2
ho=int32(*_u16(a,uint32(c5-4)))
if ho==0{c5=bu
goto bE
}
bv=2
hp=1
sy=ho-hp
*_u16(a,uint32(bu-bv))=uint16(sy)
sz=int32(*_u16(a,uint32(bu)))
sA=sz+bv
*_u16(a,uint32(bu))=uint16(sA)
sB=int32(*_u16(a,uint32(hn)))
sC=sB-hp
*_u16(a,uint32(hn))=uint16(sC)
if bv<c4{c4=c4-bv
goto bD
}
if ai==0{goto m
}
c6=573
aj=ai
bF:hq=int32(*_u16(a,uint32(cY+aj<<1)))
if hq!=0{goto bG
}
hw=c6
bH:hx=aj-1
if hx!=0{c6=hw
aj=hx
goto bF
}
m:sF=int32(*_u16(a,uint32(l0+2878)))
sG=int32(*_u16(a,uint32(l0)+2876))
k=1
hy=sG<<(uint(k)%32)
*_u16(a,uint32(g)+2)=uint16(hy)
hz=(sF+hy)<<(uint(k)%32)
*_u16(a,uint32(g)+4)=uint16(hz)
sH=int32(*_u16(a,uint32(l0+2880)))
hA=(hz+sH)<<(uint(k)%32)
*_u16(a,uint32(g)+6)=uint16(hA)
sI=int32(*_u16(a,uint32(l0+2882)))
hB=(hA+sI)<<(uint(k)%32)
*_u16(a,uint32(g)+8)=uint16(hB)
sJ=int32(*_u16(a,uint32(l0+2884)))
hC=(hB+sJ)<<(uint(k)%32)
*_u16(a,uint32(g)+10)=uint16(hC)
sK=int32(*_u16(a,uint32(l0+2886)))
hD=(hC+sK)<<(uint(k)%32)
*_u16(a,uint32(g)+12)=uint16(hD)
sL=int32(*_u16(a,uint32(l0+2888)))
hE=(hD+sL)<<(uint(k)%32)
*_u16(a,uint32(g)+14)=uint16(hE)
sM=int32(*_u16(a,uint32(l0+2890)))
hF=(hE+sM)<<(uint(k)%32)
*_u16(a,uint32(g)+16)=uint16(hF)
sN=int32(*_u16(a,uint32(l0+2892)))
hG=(hF+sN)<<(uint(k)%32)
*_u16(a,uint32(g)+18)=uint16(hG)
sO=int32(*_u16(a,uint32(l0+2894)))
hH=(hG+sO)<<(uint(k)%32)
*_u16(a,uint32(g)+20)=uint16(hH)
sP=int32(*_u16(a,uint32(l0+2896)))
hI=(hH+sP)<<(uint(k)%32)
*_u16(a,uint32(g)+22)=uint16(hI)
sQ=int32(*_u16(a,uint32(l0+2898)))
hJ=(hI+sQ)<<(uint(k)%32)
*_u16(a,uint32(g)+24)=uint16(hJ)
sR=int32(*_u16(a,uint32(l0+2900)))
hK=(sR+hJ)<<(uint(k)%32)
*_u16(a,uint32(g)+26)=uint16(hK)
sS=int32(*_u16(a,uint32(l0+2902)))
hL=(sS+hK)<<(uint(k)%32)
*_u16(a,uint32(g)+28)=uint16(hL)
sT=int32(*_u16(a,uint32(l0+2904)))
sU=(hL+sT)<<(uint(k)%32)
*_u16(a,uint32(g)+30)=uint16(sU)
if 0<=bd{goto bI
}
bJ:al=l0+2852
de=0
sW=m.G0
h=sW-32
*_i64(a,uint32(l0)+uint32(_consts[80]))=2461016260608
e= *_i32(a,uint32(al))
h5= *_i32(a,uint32(al)+8)
h6= *_i32(a,uint32(h5))
h7= -1
df= *_i32(a,uint32(h5)+12)
if de<df{goto bK
}
ib=de
ic=h7
bL:id=ib
am=ic
bM:ie=1
ig=id+ie
*_i32(a,uint32(l0)+uint32(_consts[80]))=ig
bA=2
ih=am+ie
s1=base.B2i32(am<bA)
if am<bA{goto bN
}
bB=0
bO: *_i32(a,uint32(l0+2908+ig<<(uint(bA)%32)))=bB
ii=bB<<2
ij=1
*_u16(a,uint32(e+ii))=uint16(ij)
s2=0
*_u8(a,uint32(bB+(l0+5208)))=uint8(s2)
s3= *_i32(a,uint32(l0)+uint32(_consts[67]))
*_i32(a,uint32(l0)+uint32(_consts[67]))=s3-ij
if h6!=0{goto bP
}
bQ:if am<bA{goto bR
}
dh=am
bS:di= *_i32(a,uint32(l0)+uint32(_consts[80]))
if di<2{id=di
am=dh
goto bM
}
ik=di
bC=dh
bT: *_i32(a,uint32(al)+4)=bC
bD=l0+5208
an=l0+2908
K=int32(uint32(ik)>>1)
bU:dj= *_i32(a,uint32(an+K<<2))
il=K<<1
im= *_i32(a,uint32(l0)+uint32(_consts[80]))
if im<il{bG=K
goto n
}
L=il
in=im
bE=K
bV:if in<=L{N=L
goto o
}
io=L|1
bF=2
ip= *_i32(a,uint32(an+io<<(uint(bF)%32)))
iq=int32(*_u16(a,uint32(e+ip<<(uint(bF)%32))))
ir= *_i32(a,uint32(an+L<<(uint(bF)%32)))
is=int32(*_u16(a,uint32(e+ir<<(uint(bF)%32))))
if uint32(is)<=uint32(iq){goto bW
}
bX:N=io
o:it=int32(*_u16(a,uint32(e+dj<<2)))
iu=2
dk= *_i32(a,uint32(an+N<<(uint(iu)%32)))
iv=int32(*_u16(a,uint32(e+dk<<(uint(iu)%32))))
if uint32(it)<uint32(iv){goto bY
}
if it!=iv{goto O
}
s8=int32(*_u8(a,uint32(bD+dj)))
s9=int32(*_u8(a,uint32(dk+bD)))
if uint32(s9)<uint32(s8){goto O
}
bG=bE
n: *_i32(a,uint32(an+bG<<2))=dj
iy=1
if iy<K{K=K-iy
goto bU
}
s=l0+5208
l=l0+2908
ta= *_i32(a,uint32(l0)+uint32(_consts[80]))
bH=ta
B=df
bZ:iz=1
iA=bH-iz
*_i32(a,uint32(l0)+uint32(_consts[80]))=iA
dl= *_i32(a,uint32(l0)+2912)
bI= *_i32(a,uint32(l+bH<<2))
*_i32(a,uint32(l0)+2912)=bI
if bH<3{bL=iz
goto p
}
iB=2
O=iB
iC=iA
bJ=1
b0:if iC<=O{P=O
goto q
}
iD=O|1
bK=2
iE= *_i32(a,uint32(l+iD<<(uint(bK)%32)))
iF=int32(*_u16(a,uint32(e+iE<<(uint(bK)%32))))
iG= *_i32(a,uint32(l+O<<(uint(bK)%32)))
iH=int32(*_u16(a,uint32(e+iG<<(uint(bK)%32))))
if uint32(iH)<=uint32(iF){goto b1
}
b2:P=iD
q:iI=int32(*_u16(a,uint32(e+bI<<(uint(iB)%32))))
iJ=2
dm= *_i32(a,uint32(l+P<<(uint(iJ)%32)))
iK=int32(*_u16(a,uint32(e+dm<<(uint(iJ)%32))))
if uint32(iI)<uint32(iK){goto b3
}
if iI!=iK{goto P
}
td=int32(*_u8(a,uint32(s+bI)))
te=int32(*_u8(a,uint32(dm+s)))
if uint32(te)<uint32(td){goto P
}
bL=bJ
p:ao=2
*_i32(a,uint32(l+bL<<(uint(ao)%32)))=bI
tf= *_i32(a,uint32(l0)+uint32(_consts[81]))
iN=1
iO=tf-iN
*_i32(a,uint32(l0)+uint32(_consts[81]))=iO
dn= *_i32(a,uint32(l0)+2912)
*_i32(a,uint32(l+iO<<(uint(ao)%32)))=dl
tg= *_i32(a,uint32(l0)+uint32(_consts[81]))
iP=tg-iN
*_i32(a,uint32(l0)+uint32(_consts[81]))=iP
*_i32(a,uint32(l+iP<<(uint(ao)%32)))=dn
iQ=e+B<<(uint(ao)%32)
iR=e+dn<<(uint(ao)%32)
th=int32(*_u16(a,uint32(iR)))
iS=e+dl<<(uint(ao)%32)
ti=int32(*_u16(a,uint32(iS)))
tj=th+ti
*_u16(a,uint32(iQ))=uint16(tj)
iT=s+B
iU=int32(*_u8(a,uint32(s+dl)))
iV=int32(*_u8(a,uint32(dn+s)))
if uint32(iV)<uint32(iU){goto b4
}
iW=iV
b5:iX=1
tk=iW+iX
*_u8(a,uint32(iT))=uint8(tk)
*_u16(a,uint32(iR)+2)=uint16(B)
*_u16(a,uint32(iS)+2)=uint16(B)
*_i32(a,uint32(l0)+2912)=B
iY= *_i32(a,uint32(l0)+uint32(_consts[80]))
if iY<2{bO=iX
goto r
}
Q=2
iZ=iY
bM=1
b6:if iZ<=Q{R=Q
goto s
}
i0=Q|1
bN=2
i1= *_i32(a,uint32(l+i0<<(uint(bN)%32)))
i2=int32(*_u16(a,uint32(e+i1<<(uint(bN)%32))))
i3= *_i32(a,uint32(l+Q<<(uint(bN)%32)))
i4=int32(*_u16(a,uint32(e+i3<<(uint(bN)%32))))
if uint32(i4)<=uint32(i2){goto b7
}
b8:R=i0
s:i5=int32(*_u16(a,uint32(iQ)))
i6=2
do= *_i32(a,uint32(l+R<<(uint(i6)%32)))
i7=int32(*_u16(a,uint32(e+do<<(uint(i6)%32))))
if uint32(i5)<uint32(i7){goto b9
}
if i5!=i7{goto Q
}
tn=int32(*_u8(a,uint32(iT)))
to=int32(*_u8(a,uint32(do+s)))
if uint32(to)<uint32(tn){goto Q
}
bO=bM
r:ja=1
*_i32(a,uint32(l+bO<<2))=B
jb= *_i32(a,uint32(l0)+uint32(_consts[80]))
if ja<jb{bH=jb
B=B+ja
goto bZ
}
tp= *_i32(a,uint32(l0)+uint32(_consts[81]))
jc=tp-1
*_i32(a,uint32(l0)+uint32(_consts[81]))=jc
dp=2
tq= *_i32(a,uint32(l0)+2912)
*_i32(a,uint32(l+jc<<(uint(dp)%32)))=tq
bP= *_i32(a,uint32(al)+8)
jd= *_i32(a,uint32(bP))
tr= *_i32(a,uint32(bP)+4)
ap= *_i32(a,uint32(bP)+16)
je= *_i32(a,uint32(bP)+8)
jf= *_i32(a,uint32(al)+4)
bQ= *_i32(a,uint32(al))
cH=0
*_i64(a,uint32(l0)+2900)=cH
*_i64(a,uint32(l0)+2892)=cH
*_i64(a,uint32(l0)+2884)=cH
*_i64(a,uint32(l0)+2876)=cH
ts= *_i32(a,uint32(l0)+uint32(_consts[81]))
tt= *_i32(a,uint32(l+ts<<(uint(dp)%32)))
tu=0
*_u16(a,uint32(bQ+tt<<(uint(dp)%32))+2)=uint16(tu)
dq= *_i32(a,uint32(l0)+uint32(_consts[81]))
if 571<dq{goto t
}
dr=l0+2876
ds=dq<<2+l0+2912
jg=0
jh=dq-572
ca:bR= *_i32(a,uint32(ds))
ji=2
jj=bR<<(uint(ji)%32)
dt=bQ+jj
tv=int32(*_u16(a,uint32(dt)+2))
du=int32(*_u16(a,uint32(bQ+tv<<(uint(ji)%32))+2))
tw=base.B2i32(ap<=du)
if ap<=du{goto cb
}
bS=du+1
cc: *_u16(a,uint32(dt)+2)=uint16(bS)
if jf<bR{goto R
}
jk=1
jl=dr+bS<<(uint(jk)%32)
tx=int32(*_u16(a,uint32(jl)))
ty=tx+jk
*_u16(a,uint32(jl))=uint16(ty)
if je<=bR{goto cd
}
dv=0
ce:tA= *_i32(a,uint32(l0)+uint32(_consts[67]))
jm=int32(*_u16(a,uint32(dt)))
*_i32(a,uint32(l0)+uint32(_consts[67]))=tA+jm*(dv+bS)
if jd==0{goto R
}
tB= *_i32(a,uint32(l0)+uint32(_consts[66]))
tC=int32(*_u16(a,uint32(jd+jj)+2))
*_i32(a,uint32(l0)+uint32(_consts[66]))=tB+(dv+tC)*jm
R:dw=jg+tw
jn=jh+1
if jn!=0{ds=ds+4
jg=dw
jh=jn
goto ca
}
if dw==0{goto t
}
jo=ap<<1
jp=dr+jo
dx=dw
cf:dy=l0+jo+2878
cg:bT=dy-2
jq=int32(*_u16(a,uint32(dy-4)))
if jq==0{dy=bT
goto cg
}
bU=2
jr=1
tD=jq-jr
*_u16(a,uint32(bT-bU))=uint16(tD)
tE=int32(*_u16(a,uint32(bT)))
tF=tE+bU
*_u16(a,uint32(bT))=uint16(tF)
tG=int32(*_u16(a,uint32(jp)))
tH=tG-jr
*_u16(a,uint32(jp))=uint16(tH)
if bU<dx{dx=dx-bU
goto cf
}
if ap==0{goto t
}
dz=573
aq=ap
ch:js=int32(*_u16(a,uint32(dr+aq<<1)))
if js!=0{goto ci
}
jy=dz
cj:jz=aq-1
if jz!=0{dz=jy
aq=jz
goto ch
}
t:tK=int32(*_u16(a,uint32(l0+2878)))
tL=int32(*_u16(a,uint32(l0)+2876))
n=1
jA=tL<<(uint(n)%32)
*_u16(a,uint32(h)+2)=uint16(jA)
jB=(tK+jA)<<(uint(n)%32)
*_u16(a,uint32(h)+4)=uint16(jB)
tM=int32(*_u16(a,uint32(l0+2880)))
jC=(jB+tM)<<(uint(n)%32)
*_u16(a,uint32(h)+6)=uint16(jC)
tN=int32(*_u16(a,uint32(l0+2882)))
jD=(jC+tN)<<(uint(n)%32)
*_u16(a,uint32(h)+8)=uint16(jD)
tO=int32(*_u16(a,uint32(l0+2884)))
jE=(jD+tO)<<(uint(n)%32)
*_u16(a,uint32(h)+10)=uint16(jE)
tP=int32(*_u16(a,uint32(l0+2886)))
jF=(jE+tP)<<(uint(n)%32)
*_u16(a,uint32(h)+12)=uint16(jF)
tQ=int32(*_u16(a,uint32(l0+2888)))
jG=(jF+tQ)<<(uint(n)%32)
*_u16(a,uint32(h)+14)=uint16(jG)
tR=int32(*_u16(a,uint32(l0+2890)))
jH=(jG+tR)<<(uint(n)%32)
*_u16(a,uint32(h)+16)=uint16(jH)
tS=int32(*_u16(a,uint32(l0+2892)))
jI=(jH+tS)<<(uint(n)%32)
*_u16(a,uint32(h)+18)=uint16(jI)
tT=int32(*_u16(a,uint32(l0+2894)))
jJ=(jI+tT)<<(uint(n)%32)
*_u16(a,uint32(h)+20)=uint16(jJ)
tU=int32(*_u16(a,uint32(l0+2896)))
jK=(jJ+tU)<<(uint(n)%32)
*_u16(a,uint32(h)+22)=uint16(jK)
tV=int32(*_u16(a,uint32(l0+2898)))
jL=(jK+tV)<<(uint(n)%32)
*_u16(a,uint32(h)+24)=uint16(jL)
tW=int32(*_u16(a,uint32(l0+2900)))
jM=(tW+jL)<<(uint(n)%32)
*_u16(a,uint32(h)+26)=uint16(jM)
tX=int32(*_u16(a,uint32(l0+2902)))
jN=(tX+jM)<<(uint(n)%32)
*_u16(a,uint32(h)+28)=uint16(jN)
tY=int32(*_u16(a,uint32(l0+2904)))
tZ=(jN+tY)<<(uint(n)%32)
*_u16(a,uint32(h)+30)=uint16(tZ)
if 0<=bC{goto ck
}
cl:dH=int32(*_u16(a,uint32(l0)+150))
S=l0+148
dI= *_i32(a,uint32(l0)+2844)
t1=65535
*_u16(a,uint32(S+dI<<2+6))=uint16(t1)
if 0<=dI{goto cm
}
cn:dO=int32(*_u16(a,uint32(l0)+2442))
bY=l0+2440
dP= *_i32(a,uint32(l0)+2856)
ud=65535
*_u16(a,uint32(bY+dP<<2+6))=uint16(ud)
kn=0
if kn<=dP{goto co
}
cp:au=l0+2864
dV=0
up=m.G0
i=up-32
*_i64(a,uint32(l0)+uint32(_consts[80]))=2461016260608
f= *_i32(a,uint32(au))
kE= *_i32(a,uint32(au)+8)
kF= *_i32(a,uint32(kE))
kG= -1
dW= *_i32(a,uint32(kE)+12)
if dV<dW{goto cq
}
kK=dV
kL=kG
cr:kM=kK
av=kL
cs:kN=1
kO=kM+kN
*_i32(a,uint32(l0)+uint32(_consts[80]))=kO
b2=2
kP=av+kN
uu=base.B2i32(av<b2)
if av<b2{goto ct
}
b3=0
cu: *_i32(a,uint32(l0+2908+kO<<(uint(b2)%32)))=b3
kQ=b3<<2
kR=1
*_u16(a,uint32(f+kQ))=uint16(kR)
uv=0
*_u8(a,uint32(b3+(l0+5208)))=uint8(uv)
uw= *_i32(a,uint32(l0)+uint32(_consts[67]))
*_i32(a,uint32(l0)+uint32(_consts[67]))=uw-kR
if kF!=0{goto cv
}
cw:if av<b2{goto cx
}
dY=av
cy:dZ= *_i32(a,uint32(l0)+uint32(_consts[80]))
if dZ<2{kM=dZ
av=dY
goto cs
}
kS=dZ
b4=dY
cz: *_i32(a,uint32(au)+4)=b4
b5=l0+5208
aw=l0+2908
T=int32(uint32(kS)>>1)
cA:d0= *_i32(a,uint32(aw+T<<2))
kT=T<<1
kU= *_i32(a,uint32(l0)+uint32(_consts[80]))
if kU<kT{b8=T
goto u
}
U=kT
kV=kU
b6=T
cB:if kV<=U{V=U
goto v
}
kW=U|1
b7=2
kX= *_i32(a,uint32(aw+kW<<(uint(b7)%32)))
kY=int32(*_u16(a,uint32(f+kX<<(uint(b7)%32))))
kZ= *_i32(a,uint32(aw+U<<(uint(b7)%32)))
k0=int32(*_u16(a,uint32(f+kZ<<(uint(b7)%32))))
if uint32(k0)<=uint32(kY){goto cC
}
cD:V=kW
v:k1=int32(*_u16(a,uint32(f+d0<<2)))
k2=2
d1= *_i32(a,uint32(aw+V<<(uint(k2)%32)))
k3=int32(*_u16(a,uint32(f+d1<<(uint(k2)%32))))
if uint32(k1)<uint32(k3){goto cE
}
if k1!=k3{goto S
}
uB=int32(*_u8(a,uint32(b5+d0)))
uC=int32(*_u8(a,uint32(d1+b5)))
if uint32(uC)<uint32(uB){goto S
}
b8=b6
u: *_i32(a,uint32(aw+b8<<2))=d0
k6=1
if k6<T{T=T-k6
goto cA
}
v=l0+5208
o=l0+2908
uD= *_i32(a,uint32(l0)+uint32(_consts[80]))
b9=uD
C=dW
cF:k7=1
k8=b9-k7
*_i32(a,uint32(l0)+uint32(_consts[80]))=k8
d2= *_i32(a,uint32(l0)+2912)
ca= *_i32(a,uint32(o+b9<<2))
*_i32(a,uint32(l0)+2912)=ca
if b9<3{cd=k7
goto w
}
k9=2
W=k9
la=k8
cb=1
cG:if la<=W{X=W
goto x
}
lb=W|1
cc=2
lc= *_i32(a,uint32(o+lb<<(uint(cc)%32)))
ld=int32(*_u16(a,uint32(f+lc<<(uint(cc)%32))))
le= *_i32(a,uint32(o+W<<(uint(cc)%32)))
lf=int32(*_u16(a,uint32(f+le<<(uint(cc)%32))))
if uint32(lf)<=uint32(ld){goto cH
}
cI:X=lb
x:lg=int32(*_u16(a,uint32(f+ca<<(uint(k9)%32))))
lh=2
d3= *_i32(a,uint32(o+X<<(uint(lh)%32)))
li=int32(*_u16(a,uint32(f+d3<<(uint(lh)%32))))
if uint32(lg)<uint32(li){goto cJ
}
if lg!=li{goto T
}
uG=int32(*_u8(a,uint32(v+ca)))
uH=int32(*_u8(a,uint32(d3+v)))
if uint32(uH)<uint32(uG){goto T
}
cd=cb
w:ax=2
*_i32(a,uint32(o+cd<<(uint(ax)%32)))=ca
uI= *_i32(a,uint32(l0)+uint32(_consts[81]))
ll=1
lm=uI-ll
*_i32(a,uint32(l0)+uint32(_consts[81]))=lm
d4= *_i32(a,uint32(l0)+2912)
*_i32(a,uint32(o+lm<<(uint(ax)%32)))=d2
uJ= *_i32(a,uint32(l0)+uint32(_consts[81]))
ln=uJ-ll
*_i32(a,uint32(l0)+uint32(_consts[81]))=ln
*_i32(a,uint32(o+ln<<(uint(ax)%32)))=d4
lo=f+C<<(uint(ax)%32)
lp=f+d4<<(uint(ax)%32)
uK=int32(*_u16(a,uint32(lp)))
lq=f+d2<<(uint(ax)%32)
uL=int32(*_u16(a,uint32(lq)))
uM=uK+uL
*_u16(a,uint32(lo))=uint16(uM)
lr=v+C
ls=int32(*_u8(a,uint32(v+d2)))
lt=int32(*_u8(a,uint32(d4+v)))
if uint32(lt)<uint32(ls){goto cK
}
lu=lt
cL:lv=1
uN=lu+lv
*_u8(a,uint32(lr))=uint8(uN)
*_u16(a,uint32(lp)+2)=uint16(C)
*_u16(a,uint32(lq)+2)=uint16(C)
*_i32(a,uint32(l0)+2912)=C
lw= *_i32(a,uint32(l0)+uint32(_consts[80]))
if lw<2{cg=lv
goto y
}
Y=2
lx=lw
ce=1
cM:if lx<=Y{Z=Y
goto z
}
ly=Y|1
cf=2
lz= *_i32(a,uint32(o+ly<<(uint(cf)%32)))
lA=int32(*_u16(a,uint32(f+lz<<(uint(cf)%32))))
lB= *_i32(a,uint32(o+Y<<(uint(cf)%32)))
lC=int32(*_u16(a,uint32(f+lB<<(uint(cf)%32))))
if uint32(lC)<=uint32(lA){goto cN
}
cO:Z=ly
z:lD=int32(*_u16(a,uint32(lo)))
lE=2
d5= *_i32(a,uint32(o+Z<<(uint(lE)%32)))
lF=int32(*_u16(a,uint32(f+d5<<(uint(lE)%32))))
if uint32(lD)<uint32(lF){goto cP
}
if lD!=lF{goto U
}
uQ=int32(*_u8(a,uint32(lr)))
uR=int32(*_u8(a,uint32(d5+v)))
if uint32(uR)<uint32(uQ){goto U
}
cg=ce
y:lI=1
*_i32(a,uint32(o+cg<<2))=C
lJ= *_i32(a,uint32(l0)+uint32(_consts[80]))
if lI<lJ{b9=lJ
C=C+lI
goto cF
}
uS= *_i32(a,uint32(l0)+uint32(_consts[81]))
lK=uS-1
*_i32(a,uint32(l0)+uint32(_consts[81]))=lK
d6=2
uT= *_i32(a,uint32(l0)+2912)
*_i32(a,uint32(o+lK<<(uint(d6)%32)))=uT
ch= *_i32(a,uint32(au)+8)
lL= *_i32(a,uint32(ch))
uU= *_i32(a,uint32(ch)+4)
ay= *_i32(a,uint32(ch)+16)
lM= *_i32(a,uint32(ch)+8)
lN= *_i32(a,uint32(au)+4)
ci= *_i32(a,uint32(au))
cI=0
*_i64(a,uint32(l0)+2900)=cI
*_i64(a,uint32(l0)+2892)=cI
*_i64(a,uint32(l0)+2884)=cI
*_i64(a,uint32(l0)+2876)=cI
uV= *_i32(a,uint32(l0)+uint32(_consts[81]))
uW= *_i32(a,uint32(o+uV<<(uint(d6)%32)))
uX=0
*_u16(a,uint32(ci+uW<<(uint(d6)%32))+2)=uint16(uX)
d7= *_i32(a,uint32(l0)+uint32(_consts[81]))
if 571<d7{goto A
}
d8=l0+2876
d9=d7<<2+l0+2912
lO=0
lP=d7-572
cQ:cj= *_i32(a,uint32(d9))
lQ=2
lR=cj<<(uint(lQ)%32)
ea=ci+lR
uY=int32(*_u16(a,uint32(ea)+2))
eb=int32(*_u16(a,uint32(ci+uY<<(uint(lQ)%32))+2))
uZ=base.B2i32(ay<=eb)
if ay<=eb{goto cR
}
ck=eb+1
cS: *_u16(a,uint32(ea)+2)=uint16(ck)
if lN<cj{goto V
}
lS=1
lT=d8+ck<<(uint(lS)%32)
u0=int32(*_u16(a,uint32(lT)))
u1=u0+lS
*_u16(a,uint32(lT))=uint16(u1)
if lM<=cj{goto cT
}
ec=0
cU:u3= *_i32(a,uint32(l0)+uint32(_consts[67]))
lU=int32(*_u16(a,uint32(ea)))
*_i32(a,uint32(l0)+uint32(_consts[67]))=u3+lU*(ec+ck)
if lL==0{goto V
}
u4= *_i32(a,uint32(l0)+uint32(_consts[66]))
u5=int32(*_u16(a,uint32(lL+lR)+2))
*_i32(a,uint32(l0)+uint32(_consts[66]))=u4+(ec+u5)*lU
V:ed=lO+uZ
lV=lP+1
if lV!=0{d9=d9+4
lO=ed
lP=lV
goto cQ
}
if ed==0{goto A
}
lW=ay<<1
lX=d8+lW
ee=ed
cV:ef=l0+lW+2878
cW:cl=ef-2
lY=int32(*_u16(a,uint32(ef-4)))
if lY==0{ef=cl
goto cW
}
cm=2
lZ=1
u6=lY-lZ
*_u16(a,uint32(cl-cm))=uint16(u6)
u7=int32(*_u16(a,uint32(cl)))
u8=u7+cm
*_u16(a,uint32(cl))=uint16(u8)
u9=int32(*_u16(a,uint32(lX)))
va=u9-lZ
*_u16(a,uint32(lX))=uint16(va)
if cm<ee{ee=ee-cm
goto cV
}
if ay==0{goto A
}
eg=573
az=ay
cX:l4=int32(*_u16(a,uint32(d8+az<<1)))
if l4!=0{goto cY
}
ma=eg
cZ:mb=az-1
if mb!=0{eg=ma
az=mb
goto cX
}
A:vd=int32(*_u16(a,uint32(l0+2878)))
ve=int32(*_u16(a,uint32(l0)+2876))
p=1
mc=ve<<(uint(p)%32)
*_u16(a,uint32(i)+2)=uint16(mc)
md=(vd+mc)<<(uint(p)%32)
*_u16(a,uint32(i)+4)=uint16(md)
vf=int32(*_u16(a,uint32(l0+2880)))
me=(md+vf)<<(uint(p)%32)
*_u16(a,uint32(i)+6)=uint16(me)
vg=int32(*_u16(a,uint32(l0+2882)))
mf=(me+vg)<<(uint(p)%32)
*_u16(a,uint32(i)+8)=uint16(mf)
vh=int32(*_u16(a,uint32(l0+2884)))
mg=(mf+vh)<<(uint(p)%32)
*_u16(a,uint32(i)+10)=uint16(mg)
vi=int32(*_u16(a,uint32(l0+2886)))
mh=(mg+vi)<<(uint(p)%32)
*_u16(a,uint32(i)+12)=uint16(mh)
vj=int32(*_u16(a,uint32(l0+2888)))
mi=(mh+vj)<<(uint(p)%32)
*_u16(a,uint32(i)+14)=uint16(mi)
vk=int32(*_u16(a,uint32(l0+2890)))
mj=(mi+vk)<<(uint(p)%32)
*_u16(a,uint32(i)+16)=uint16(mj)
vl=int32(*_u16(a,uint32(l0+2892)))
mk=(mj+vl)<<(uint(p)%32)
*_u16(a,uint32(i)+18)=uint16(mk)
vm=int32(*_u16(a,uint32(l0+2894)))
ml=(mk+vm)<<(uint(p)%32)
*_u16(a,uint32(i)+20)=uint16(ml)
vn=int32(*_u16(a,uint32(l0+2896)))
mm=(ml+vn)<<(uint(p)%32)
*_u16(a,uint32(i)+22)=uint16(mm)
vo=int32(*_u16(a,uint32(l0+2898)))
mn=(mm+vo)<<(uint(p)%32)
*_u16(a,uint32(i)+24)=uint16(mn)
vp=int32(*_u16(a,uint32(l0+2900)))
mo=(vp+mn)<<(uint(p)%32)
*_u16(a,uint32(i)+26)=uint16(mo)
vq=int32(*_u16(a,uint32(l0+2902)))
mp=(vq+mo)<<(uint(p)%32)
*_u16(a,uint32(i)+28)=uint16(mp)
vr=int32(*_u16(a,uint32(l0+2904)))
vs=(mp+vr)<<(uint(p)%32)
*_u16(a,uint32(i)+30)=uint16(vs)
if 0<=b4{goto c0
}
c1:vu= *_i32(a,uint32(l0)+uint32(_consts[67]))
vv=int32(*_u16(a,uint32(l0)+2746))
if vv!=0{c=18
goto a
}
vw=int32(*_u16(a,uint32(l0)+2690))
if vw!=0{c=17
goto a
}
vx=int32(*_u16(a,uint32(l0)+2742))
if vx!=0{c=16
goto a
}
vy=int32(*_u16(a,uint32(l0)+2694))
if vy!=0{c=15
goto a
}
vz=int32(*_u16(a,uint32(l0)+2738))
if vz!=0{c=14
goto a
}
vA=int32(*_u16(a,uint32(l0)+2698))
if vA!=0{c=13
goto a
}
vB=int32(*_u16(a,uint32(l0)+2734))
if vB!=0{c=12
goto a
}
vC=int32(*_u16(a,uint32(l0)+2702))
if vC!=0{c=11
goto a
}
vD=int32(*_u16(a,uint32(l0)+2730))
if vD!=0{c=10
goto a
}
vE=int32(*_u16(a,uint32(l0)+2706))
if vE!=0{c=9
goto a
}
vF=int32(*_u16(a,uint32(l0)+2726))
if vF!=0{c=8
goto a
}
vG=int32(*_u16(a,uint32(l0)+2710))
if vG!=0{c=7
goto a
}
vH=int32(*_u16(a,uint32(l0)+2722))
if vH!=0{c=6
goto a
}
vI=int32(*_u16(a,uint32(l0)+2714))
if vI!=0{c=5
goto a
}
vJ=int32(*_u16(a,uint32(l0)+2718))
if vJ!=0{c=4
goto a
}
vK=int32(*_u16(a,uint32(l0)+2686))
if vK!=0{goto c2
}
mJ=2
c3:c=mJ
a:eo=3
mK=vu+c*eo
*_i32(a,uint32(l0)+uint32(_consts[67]))=mK+17
vL= *_i32(a,uint32(l0)+uint32(_consts[66]))
ep=int32(uint32(vL+10)>>(uint(eo)%32))
mL=int32(uint32(mK+27)>>(uint(eo)%32))
if uint32(ep)<=uint32(mL){er=ep
goto E
}
vM= *_i32(a,uint32(l0)+136)
if vM==4{er=ep
goto E
}
if uint32(q+4)<=uint32(mL){goto c4
}
mM=0
c5:if mM!=0{goto ad
}
eq=l3+4
cp= *_i32(a,uint32(l0)+uint32(_consts[63]))
if cp<14{goto aN
}
vN=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
mN=int32(int64(vN)|int64(eq<<(uint(cp)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(mN)
mO= *_i32(a,uint32(l0)+20)
mP=1
*_i32(a,uint32(l0)+20)=mO+mP
vO= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(mO+vO))=uint8(mN)
mQ= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=mQ+mP
vP= *_i32(a,uint32(l0)+8)
vQ=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(mQ+vP))=uint8(vQ)
mR= *_i32(a,uint32(l0)+uint32(_consts[63]))
eN=int32(uint32(eq&65535)>>(uint(16-mR)%32))
aC=mR-13
goto J
a6:a5= -201342849
a6=cJ
c6:if a5&1==0{goto W
}
rI=int32(*_u16(a,uint32(l0+a6+148)))
if rI==0{goto W
}
a8=0
B: *_i32(a,uint32(f0)+44)=a8
goto a7
c7:rK=int32(*_u16(a,uint32(l0)+184))
if rK!=0{goto b
}
rL=int32(*_u16(a,uint32(l0)+188))
if rL!=0{goto b
}
rM=int32(*_u16(a,uint32(l0)+200))
if rM!=0{goto b
}
cK=0
c8:a7=l0+cK
rN=int32(*_u16(a,uint32(a7+276)))
if rN!=0{goto b
}
rO=int32(*_u16(a,uint32(a7+280)))
if rO!=0{goto b
}
rP=int32(*_u16(a,uint32(a7+284)))
if rP!=0{goto b
}
rQ=int32(*_u16(a,uint32(a7+288)))
if rQ!=0{goto b
}
f2=cK+16
if f2!=896{cK=f2
goto c8
}
a8=0
goto B
W:if a5&2==0{goto c9
}
rJ=int32(*_u16(a,uint32(l0+a6+152)))
if rJ!=0{a8=0
goto B
}
c9:f1=a6+8
if f1!=128{a5=int32(uint32(a5)>>2)
a6=f1
goto c6
}
goto c7
b:a8=1
goto B
a8:aR=cL
a9=d
f6=f5
da:rS=int32(*_u16(a,uint32(a9)))
if rS!=0{goto db
}
rV=0
*_u16(a,uint32(a9+2))=uint16(rV)
ba=f6
dc:f8=aR+1
if cM!=f8{aR=f8
a9=a9+4
f6=ba
goto da
}
cN= *_i32(a,uint32(l0)+uint32(_consts[80]))
if 1<cN{gh=cN
bd=ba
goto bh
}
f9=cN
ga=ba
goto a9
db:rT= *_i32(a,uint32(l0)+uint32(_consts[80]))
f7=rT+1
*_i32(a,uint32(l0)+uint32(_consts[80]))=f7
*_i32(a,uint32(l0+2908+f7<<2))=aR
rU=0
*_u8(a,uint32(aR+(l0+5208)))=uint8(rU)
ba=aR
goto dc
bb:bc=ge
goto bc
bd:rZ= *_i32(a,uint32(l0)+uint32(_consts[66]))
r0=int32(*_u16(a,uint32(f4+gf)+2))
*_i32(a,uint32(l0)+uint32(_consts[66]))=rZ-r0
goto be
bf:cO=ge
goto bg
dd:bh=F
goto g
bk:if gn!=gq{F=E
goto h
}
r1=int32(*_u8(a,uint32(be+gm)))
r2=int32(*_u8(a,uint32(be+gp)))
if uint32(r2)<uint32(r1){F=E
goto h
}
goto bl
bm:bh=bf
goto g
K: *_i32(a,uint32(ag+bf<<2))=cR
gu=F<<1
gv= *_i32(a,uint32(l0)+uint32(_consts[80]))
if gu<=gv{E=gu
gk=gv
bf=F
goto bj
}
goto dd
de:bm=H
goto i
bp:if gD!=gF{H=G
goto j
}
r6=int32(*_u8(a,uint32(r+gC)))
r7=int32(*_u8(a,uint32(r+gE)))
if uint32(r7)<uint32(r6){H=G
goto j
}
goto bq
br:bm=bk
goto i
L: *_i32(a,uint32(j+bk<<2))=cT
gJ=H<<1
gK= *_i32(a,uint32(l0)+uint32(_consts[80]))
if gJ<=gK{G=gJ
gA=gK
bk=H
goto bo
}
goto de
bs:gU=gS
goto bt
df:bp=J
goto k
bv:if g0!=g2{J=I
goto l
}
sg=int32(*_u8(a,uint32(r+gZ)))
sh=int32(*_u8(a,uint32(r+g1)))
if uint32(sh)<uint32(sg){J=I
goto l
}
goto bw
bx:bp=bn
goto k
M: *_i32(a,uint32(j+bn<<2))=cV
g6=J<<1
g7= *_i32(a,uint32(l0)+uint32(_consts[80]))
if g6<=g7{I=g6
gX=g7
bn=J
goto bu
}
goto df
bz:bt=ai
goto bA
bB:su= *_i32(a,uint32(sm+(bs-hc)<<2))
c2=su
goto bC
bG:c7=c6
hr=hq
dg:c8=l0+2904+c7<<2
hs=c7
dh:c9=hs-1
ht= *_i32(a,uint32(c8))
if hd<ht{c8=c8-4
hs=c9
goto dh
}
da=br+ht<<2
hu=int32(*_u16(a,uint32(da)+2))
if hu!=aj{goto di
}
dj:hv=hr-1
if hv!=0{c7=c9
hr=hv
goto dg
}
hw=c9
goto bH
di:sD= *_i32(a,uint32(l0)+uint32(_consts[67]))
sE=int32(*_u16(a,uint32(da)))
*_i32(a,uint32(l0)+uint32(_consts[67]))=sD+sE*(aj-hu)
*_u16(a,uint32(da)+2)=uint16(aj)
goto dj
bI:bw=0
dk:hM=d+bw<<2
aS=int32(*_u16(a,uint32(hM)+2))
if aS!=0{goto dl
}
dm:if bw!=bd{bw=bw+1
goto dk
}
goto bJ
dl:hN=1
hO=g+aS<<(uint(hN)%32)
db=int32(*_u16(a,uint32(hO)))
sV=db+hN
*_u16(a,uint32(hO))=uint16(sV)
hP=aS&3
hQ=0
if 4<=uint32(aS){goto dn
}
hY=db
hZ=hQ
do:dd=hY
h0=hZ
h1=hP
dp:bx=1
h2=h0|dd&bx
h3=h1-bx
if h3!=0{dd=int32(uint32(dd)>>(uint(bx)%32))
h0=h2<<(uint(bx)%32)
h1=h3
goto dp
}
h4=h2
dq: *_u16(a,uint32(hM))=uint16(h4)
goto dm
dn:hR=aS&65532
ak=db
hS=hQ
dr:aT=1
dc=2
hT=int32(uint32(ak)>>3)&aT|(int32(uint32(ak)>>(uint(dc)%32))&aT|(ak&dc|(hS|ak&aT)<<(uint(dc)%32)))<<(uint(aT)%32)
hU=hT<<(uint(aT)%32)
hV=4
hW=int32(uint32(ak)>>(uint(hV)%32))
hX=hR-hV
if hX!=0{hR=hX
ak=hW
hS=hU
goto dr
}
if hP==0{h4=hT
goto dq
}
hY=hW
hZ=hU
goto do
bK:aU=de
by=e
h8=h7
ds:sX=int32(*_u16(a,uint32(by)))
if sX!=0{goto dt
}
s0=0
*_u16(a,uint32(by+2))=uint16(s0)
bz=h8
du:ia=aU+1
if df!=ia{aU=ia
by=by+4
h8=bz
goto ds
}
dg= *_i32(a,uint32(l0)+uint32(_consts[80]))
if 1<dg{ik=dg
bC=bz
goto bT
}
ib=dg
ic=bz
goto bL
dt:sY= *_i32(a,uint32(l0)+uint32(_consts[80]))
h9=sY+1
*_i32(a,uint32(l0)+uint32(_consts[80]))=h9
*_i32(a,uint32(l0+2908+h9<<2))=aU
sZ=0
*_u8(a,uint32(aU+(l0+5208)))=uint8(sZ)
bz=aU
goto du
bN:bB=ih
goto bO
bP:s4= *_i32(a,uint32(l0)+uint32(_consts[66]))
s5=int32(*_u16(a,uint32(h6+ii)+2))
*_i32(a,uint32(l0)+uint32(_consts[66]))=s4-s5
goto bQ
bR:dh=ih
goto bS
dv:bG=N
goto n
bW:if iq!=is{N=L
goto o
}
s6=int32(*_u8(a,uint32(bD+ip)))
s7=int32(*_u8(a,uint32(bD+ir)))
if uint32(s7)<uint32(s6){N=L
goto o
}
goto bX
bY:bG=bE
goto n
O: *_i32(a,uint32(an+bE<<2))=dk
iw=N<<1
ix= *_i32(a,uint32(l0)+uint32(_consts[80]))
if iw<=ix{L=iw
in=ix
bE=N
goto bV
}
goto dv
dw:bL=P
goto p
b1:if iF!=iH{P=O
goto q
}
tb=int32(*_u8(a,uint32(s+iE)))
tc=int32(*_u8(a,uint32(s+iG)))
if uint32(tc)<uint32(tb){P=O
goto q
}
goto b2
b3:bL=bJ
goto p
P: *_i32(a,uint32(l+bJ<<2))=dm
iL=P<<1
iM= *_i32(a,uint32(l0)+uint32(_consts[80]))
if iL<=iM{O=iL
iC=iM
bJ=P
goto b0
}
goto dw
b4:iW=iU
goto b5
dx:bO=R
goto r
b7:if i2!=i4{R=Q
goto s
}
tl=int32(*_u8(a,uint32(s+i1)))
tm=int32(*_u8(a,uint32(s+i3)))
if uint32(tm)<uint32(tl){R=Q
goto s
}
goto b8
b9:bO=bM
goto r
Q: *_i32(a,uint32(l+bM<<2))=do
i8=R<<1
i9= *_i32(a,uint32(l0)+uint32(_consts[80]))
if i8<=i9{Q=i8
iZ=i9
bM=R
goto b6
}
goto dx
cb:bS=ap
goto cc
cd:tz= *_i32(a,uint32(tr+(bR-je)<<2))
dv=tz
goto ce
ci:dA=dz
jt=js
dy:dB=l0+2904+dA<<2
ju=dA
dz:dC=ju-1
jv= *_i32(a,uint32(dB))
if jf<jv{dB=dB-4
ju=dC
goto dz
}
dD=bQ+jv<<2
jw=int32(*_u16(a,uint32(dD)+2))
if jw!=aq{goto dA
}
dB:jx=jt-1
if jx!=0{dA=dC
jt=jx
goto dy
}
jy=dC
goto cj
dA:tI= *_i32(a,uint32(l0)+uint32(_consts[67]))
tJ=int32(*_u16(a,uint32(dD)))
*_i32(a,uint32(l0)+uint32(_consts[67]))=tI+tJ*(aq-jw)
*_u16(a,uint32(dD)+2)=uint16(aq)
goto dB
ck:bV=0
dC:jO=e+bV<<2
aV=int32(*_u16(a,uint32(jO)+2))
if aV!=0{goto dD
}
dE:if bV!=bC{bV=bV+1
goto dC
}
goto cl
dD:jP=1
jQ=h+aV<<(uint(jP)%32)
dE=int32(*_u16(a,uint32(jQ)))
t0=dE+jP
*_u16(a,uint32(jQ))=uint16(t0)
jR=aV&3
jS=0
if 4<=uint32(aV){goto dF
}
j0=dE
j1=jS
dG:dG=j0
j2=j1
j3=jR
dH:bW=1
j4=j2|dG&bW
j5=j3-bW
if j5!=0{dG=int32(uint32(dG)>>(uint(bW)%32))
j2=j4<<(uint(bW)%32)
j3=j5
goto dH
}
j6=j4
dI: *_u16(a,uint32(jO))=uint16(j6)
goto dE
dF:jT=aV&65532
ar=dE
jU=jS
dJ:aW=1
dF=2
jV=int32(uint32(ar)>>3)&aW|(int32(uint32(ar)>>(uint(dF)%32))&aW|(ar&dF|(jU|ar&aW)<<(uint(dF)%32)))<<(uint(aW)%32)
jW=jV<<(uint(aW)%32)
jX=4
jY=int32(uint32(ar)>>(uint(jX)%32))
jZ=jT-jX
if jZ!=0{jT=jZ
ar=jY
jU=jW
goto dJ
}
if jR==0{j6=jV
goto dI
}
j0=jY
j1=jW
goto dG
cm:if dH!=0{goto dK
}
j7=138
dL:if dH!=0{goto dM
}
j8=3
dN:j9=l0+2684
t=dH
dJ=l0+154
dK=cJ
ka=dI+1
dL=j7
dM=j8
dN= -1
dO:as=int32(*_u16(a,uint32(dJ)))
bX=dK+1
if dL<=bX{goto X
}
if as!=t{goto X
}
ki=bX
kj=dL
kk=dM
kl=dN
dP:km=ka-1
if km!=0{t=as
dJ=dJ+4
dK=ki
ka=km
dL=kj
dM=kk
dN=kl
goto dO
}
goto cn
dK:j7=7
goto dL
dM:j8=4
goto dN
X:if bX<dM{goto dQ
}
if t!=0{goto dR
}
if dK<=9{goto dS
}
ua=int32(*_u16(a,uint32(l0)+2756))
ub=ua+1
*_u16(a,uint32(l0)+2756)=uint16(ub)
C:kd=0
if as==kd{goto dT
}
uc=base.B2i32(as==t)
if as==t{goto dU
}
ke=4
dV:if as==t{goto dW
}
kf=7
dX:kg=ke
kh=kf
dY:ki=kd
kj=kh
kk=kg
kl=t
goto dP
dQ:kb=j9+t<<2
t2=int32(*_u16(a,uint32(kb)))
t3=t2+bX
*_u16(a,uint32(kb))=uint16(t3)
goto C
dR:if t!=dN{goto dZ
}
d0:t6=int32(*_u16(a,uint32(l0)+2748))
t7=t6+1
*_u16(a,uint32(l0)+2748)=uint16(t7)
goto C
dZ:kc=j9+t<<2
t4=int32(*_u16(a,uint32(kc)))
t5=t4+1
*_u16(a,uint32(kc))=uint16(t5)
goto d0
dS:t8=int32(*_u16(a,uint32(l0)+2752))
t9=t8+1
*_u16(a,uint32(l0)+2752)=uint16(t9)
goto C
dT:kg=3
kh=138
goto dY
dU:ke=3
goto dV
dW:kf=6
goto dX
co:if dO!=0{goto d1
}
ko=138
d2:if dO!=0{goto d3
}
kp=3
d4:kq=l0+2684
u=dO
dQ=l0+2446
dR=kn
kr=dP+1
dS=ko
dT=kp
dU= -1
d5:at=int32(*_u16(a,uint32(dQ)))
bZ=dR+1
if dS<=bZ{goto Y
}
if at!=u{goto Y
}
kz=bZ
kA=dS
kB=dT
kC=dU
d6:kD=kr-1
if kD!=0{u=at
dQ=dQ+4
dR=kz
kr=kD
dS=kA
dT=kB
dU=kC
goto d5
}
goto cp
d1:ko=7
goto d2
d3:kp=4
goto d4
Y:if bZ<dT{goto d7
}
if u!=0{goto d8
}
if dR<=9{goto d9
}
um=int32(*_u16(a,uint32(l0)+2756))
un=um+1
*_u16(a,uint32(l0)+2756)=uint16(un)
D:ku=0
if at==ku{goto ea
}
uo=base.B2i32(at==u)
if at==u{goto eb
}
kv=4
ec:if at==u{goto ed
}
kw=7
ee:kx=kv
ky=kw
ef:kz=ku
kA=ky
kB=kx
kC=u
goto d6
d7:ks=kq+u<<2
ue=int32(*_u16(a,uint32(ks)))
uf=ue+bZ
*_u16(a,uint32(ks))=uint16(uf)
goto D
d8:if u!=dU{goto eg
}
eh:ui=int32(*_u16(a,uint32(l0)+2748))
uj=ui+1
*_u16(a,uint32(l0)+2748)=uint16(uj)
goto D
eg:kt=kq+u<<2
ug=int32(*_u16(a,uint32(kt)))
uh=ug+1
*_u16(a,uint32(kt))=uint16(uh)
goto eh
d9:uk=int32(*_u16(a,uint32(l0)+2752))
ul=uk+1
*_u16(a,uint32(l0)+2752)=uint16(ul)
goto D
ea:kx=3
ky=138
goto ef
eb:kv=3
goto ec
ed:kw=6
goto ee
cq:aX=dV
b0=f
kH=kG
ei:uq=int32(*_u16(a,uint32(b0)))
if uq!=0{goto ej
}
ut=0
*_u16(a,uint32(b0+2))=uint16(ut)
b1=kH
ek:kJ=aX+1
if dW!=kJ{aX=kJ
b0=b0+4
kH=b1
goto ei
}
dX= *_i32(a,uint32(l0)+uint32(_consts[80]))
if 1<dX{kS=dX
b4=b1
goto cz
}
kK=dX
kL=b1
goto cr
ej:ur= *_i32(a,uint32(l0)+uint32(_consts[80]))
kI=ur+1
*_i32(a,uint32(l0)+uint32(_consts[80]))=kI
*_i32(a,uint32(l0+2908+kI<<2))=aX
us=0
*_u8(a,uint32(aX+(l0+5208)))=uint8(us)
b1=aX
goto ek
ct:b3=kP
goto cu
cv:ux= *_i32(a,uint32(l0)+uint32(_consts[66]))
uy=int32(*_u16(a,uint32(kF+kQ)+2))
*_i32(a,uint32(l0)+uint32(_consts[66]))=ux-uy
goto cw
cx:dY=kP
goto cy
el:b8=V
goto u
cC:if kY!=k0{V=U
goto v
}
uz=int32(*_u8(a,uint32(b5+kX)))
uA=int32(*_u8(a,uint32(b5+kZ)))
if uint32(uA)<uint32(uz){V=U
goto v
}
goto cD
cE:b8=b6
goto u
S: *_i32(a,uint32(aw+b6<<2))=d1
k4=V<<1
k5= *_i32(a,uint32(l0)+uint32(_consts[80]))
if k4<=k5{U=k4
kV=k5
b6=V
goto cB
}
goto el
em:cd=X
goto w
cH:if ld!=lf{X=W
goto x
}
uE=int32(*_u8(a,uint32(v+lc)))
uF=int32(*_u8(a,uint32(v+le)))
if uint32(uF)<uint32(uE){X=W
goto x
}
goto cI
cJ:cd=cb
goto w
T: *_i32(a,uint32(o+cb<<2))=d3
lj=X<<1
lk= *_i32(a,uint32(l0)+uint32(_consts[80]))
if lj<=lk{W=lj
la=lk
cb=X
goto cG
}
goto em
cK:lu=ls
goto cL
en:cg=Z
goto y
cN:if lA!=lC{Z=Y
goto z
}
uO=int32(*_u8(a,uint32(v+lz)))
uP=int32(*_u8(a,uint32(v+lB)))
if uint32(uP)<uint32(uO){Z=Y
goto z
}
goto cO
cP:cg=ce
goto y
U: *_i32(a,uint32(o+ce<<2))=d5
lG=Z<<1
lH= *_i32(a,uint32(l0)+uint32(_consts[80]))
if lG<=lH{Y=lG
lx=lH
ce=Z
goto cM
}
goto en
cR:ck=ay
goto cS
cT:u2= *_i32(a,uint32(uU+(cj-lM)<<2))
ec=u2
goto cU
cY:eh=eg
l5=l4
eo:ei=l0+2904+eh<<2
l6=eh
ep:ej=l6-1
l7= *_i32(a,uint32(ei))
if lN<l7{ei=ei-4
l6=ej
goto ep
}
ek=ci+l7<<2
l8=int32(*_u16(a,uint32(ek)+2))
if l8!=az{goto eq
}
er:l9=l5-1
if l9!=0{eh=ej
l5=l9
goto eo
}
ma=ej
goto cZ
eq:vb= *_i32(a,uint32(l0)+uint32(_consts[67]))
vc=int32(*_u16(a,uint32(ek)))
*_i32(a,uint32(l0)+uint32(_consts[67]))=vb+vc*(az-l8)
*_u16(a,uint32(ek)+2)=uint16(az)
goto er
c0:cn=0
es:mq=f+cn<<2
aY=int32(*_u16(a,uint32(mq)+2))
if aY!=0{goto et
}
eu:if cn!=b4{cn=cn+1
goto es
}
goto c1
et:mr=1
ms=i+aY<<(uint(mr)%32)
el=int32(*_u16(a,uint32(ms)))
vt=el+mr
*_u16(a,uint32(ms))=uint16(vt)
mt=aY&3
mu=0
if 4<=uint32(aY){goto ev
}
mC=el
mD=mu
ew:en=mC
mE=mD
mF=mt
ex:co=1
mG=mE|en&co
mH=mF-co
if mH!=0{en=int32(uint32(en)>>(uint(co)%32))
mE=mG<<(uint(co)%32)
mF=mH
goto ex
}
mI=mG
ey: *_u16(a,uint32(mq))=uint16(mI)
goto eu
ev:mv=aY&65532
aA=el
mw=mu
ez:aZ=1
em=2
mx=int32(uint32(aA)>>3)&aZ|(int32(uint32(aA)>>(uint(em)%32))&aZ|(aA&em|(mw|aA&aZ)<<(uint(em)%32)))<<(uint(aZ)%32)
my=mx<<(uint(aZ)%32)
mz=4
mA=int32(uint32(aA)>>(uint(mz)%32))
mB=mv-mz
if mB!=0{mv=mB
aA=mA
mw=my
goto ez
}
if mt==0{mI=mx
goto ey
}
mC=mA
mD=my
goto ew
c2:mJ=3
goto c3
c4:mM=l1
goto c5
ae:vR=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
mS=int32(int64(vR)|int64(l3<<(uint(cq)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(mS)
mT= *_i32(a,uint32(l0)+20)
mU=1
*_i32(a,uint32(l0)+20)=mT+mU
vS= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(mT+vS))=uint8(mS)
mV= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=mV+mU
vT= *_i32(a,uint32(l0)+8)
vU=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(mV+vT))=uint8(vU)
mW= *_i32(a,uint32(l0)+uint32(_consts[63]))
mX=int32(uint32(l3&65535)>>(uint(16-mW)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(mX)
es=mX
cr=mW-13
goto af
ag:mZ= *_i32(a,uint32(l0)+20)
m0=1
*_i32(a,uint32(l0)+20)=mZ+m0
vW= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(mZ+vW))=uint8(es)
m1= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=m1+m0
vX= *_i32(a,uint32(l0)+8)
vY=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(m1+vX))=uint8(vY)
goto G
aO:wa=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
m9=int32(int64(wa)|int64(eu<<(uint(cs)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(m9)
na= *_i32(a,uint32(l0)+20)
nb=1
*_i32(a,uint32(l0)+20)=na+nb
wb= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(na+wb))=uint8(m9)
nc= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=nc+nb
wc= *_i32(a,uint32(l0)+8)
wd=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(nc+wc))=uint8(wd)
nd= *_i32(a,uint32(l0)+uint32(_consts[63]))
we=int32(uint32(eu&65535)>>(uint(16-nd)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(we)
ne=nd-13
goto aP
aQ:wj= *_i32(a,uint32(l0)+uint32(_consts[63]))
cx=wj
goto a3
aS:nh=ew<<2
ey=int32(*_u16(a,uint32(nh)+uint32(_consts[83])))
wl=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
ni=int32(*_u16(a,uint32(nh)+uint32(_consts[84])))
ez= *_i32(a,uint32(l0)+uint32(_consts[63]))
nj=int32(int64(wl)|int64(ni<<(uint(ez)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(nj)
if!(16-ey<ez){a0=ey+ez
goto f
}
nk= *_i32(a,uint32(l0)+20)
nl=1
*_i32(a,uint32(l0)+20)=nk+nl
wm= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(nk+wm))=uint8(nj)
nm= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=nm+nl
wn= *_i32(a,uint32(l0)+8)
wo=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(nm+wn))=uint8(wo)
nn=16
no= *_i32(a,uint32(l0)+uint32(_consts[63]))
wp=int32(uint32(ni)>>(uint(nn-no)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(wp)
a0=ey+no-nn
goto f
aT:nr= *_i32(a,uint32(l0)+20)
ns=1
*_i32(a,uint32(l0)+20)=nr+ns
wr= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(nr+wr))=uint8(eC)
nt= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=nt+ns
ws= *_i32(a,uint32(l0)+8)
wt=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(nt+ws))=uint8(wt)
nu=16
nv= *_i32(a,uint32(l0)+uint32(_consts[63]))
nw=int32(uint32(nq)>>(uint(nu-nv)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(nw)
cu=nw
aa=eA+nv-nu
goto aU
aV:wu= *_i32(a,uint32(ct)+uint32(_consts[85]))
eD=ew-wu
eE= *_i32(a,uint32(ct)+uint32(_consts[86]))
if 16-eE<aa{goto eA
}
nE=int32(int64(cu)|int64(eD<<(uint(aa)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(nE)
nF=nE
eF=aa+eE
eB: *_i32(a,uint32(l0)+uint32(_consts[63]))=eF
cv=eF
nG=nF
goto aW
eA:nx=int32(int64(cu)|int64(eD<<(uint(aa)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(nx)
ny= *_i32(a,uint32(l0)+20)
nz=1
*_i32(a,uint32(l0)+20)=ny+nz
wv= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(ny+wv))=uint8(nx)
nA= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=nA+nz
ww= *_i32(a,uint32(l0)+8)
wx=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(nA+ww))=uint8(wx)
nB=16
nC= *_i32(a,uint32(l0)+uint32(_consts[63]))
nD=int32(uint32(eD&65535)>>(uint(nB-nC)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(nD)
nF=nD
eF=nC+eE-nB
goto eB
aX:nH=24047616+eG
goto aY
aZ:nK= *_i32(a,uint32(l0)+20)
nL=1
*_i32(a,uint32(l0)+20)=nK+nL
wy= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(nK+wy))=uint8(eI)
nM= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=nM+nL
wz= *_i32(a,uint32(l0)+8)
wA=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(nM+wz))=uint8(wA)
nN=16
nO= *_i32(a,uint32(l0)+uint32(_consts[63]))
nP=int32(uint32(nJ)>>(uint(nN-nO)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(nP)
eJ=nP
ab=nO+eH-nN
goto a0
a2:nQ=int32(int64(eJ)|int64(eK<<(uint(ab)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(nQ)
nR= *_i32(a,uint32(l0)+20)
nS=1
*_i32(a,uint32(l0)+20)=nR+nS
wC= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(nR+wC))=uint8(nQ)
nT= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=nT+nS
wD= *_i32(a,uint32(l0)+8)
wE=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(nT+wD))=uint8(wE)
nU=16
nV= *_i32(a,uint32(l0)+uint32(_consts[63]))
wF=int32(uint32(eK&65535)>>(uint(nU-nV)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(wF)
a0=nV+eL-nU
goto f
a4:n0= *_i32(a,uint32(l0)+20)
n1=1
*_i32(a,uint32(l0)+20)=n0+n1
wJ= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(n0+wJ))=uint8(nZ)
n2= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=n2+n1
wK= *_i32(a,uint32(l0)+8)
wL=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(n2+wK))=uint8(wL)
n3=16
n4= *_i32(a,uint32(l0)+uint32(_consts[63]))
wM=int32(uint32(nY)>>(uint(n3-n4)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(wM)
*_i32(a,uint32(l0)+uint32(_consts[63]))=n4+eM-n3
goto a5
ak:n5=int32(int64(eN)|int64(eP<<(uint(aC)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(n5)
n6= *_i32(a,uint32(l0)+20)
n7=1
*_i32(a,uint32(l0)+20)=n6+n7
wO= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(n6+wO))=uint8(n5)
n8= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=n8+n7
wP= *_i32(a,uint32(l0)+8)
wQ=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(n8+wP))=uint8(wQ)
n9= *_i32(a,uint32(l0)+uint32(_consts[63]))
eQ=int32(uint32(eP&65535)>>(uint(16-n9)%32))
aD=n9-11
goto al
am:oa=int32(int64(eQ)|int64(a1<<(uint(aD)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(oa)
ob= *_i32(a,uint32(l0)+20)
oc=1
*_i32(a,uint32(l0)+20)=ob+oc
wR= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(ob+wR))=uint8(oa)
od= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=od+oc
wS= *_i32(a,uint32(l0)+8)
wT=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(od+wS))=uint8(wT)
oe= *_i32(a,uint32(l0)+uint32(_consts[63]))
eR=int32(uint32(a1&65535)>>(uint(16-oe)%32))
aE=oe-11
goto an
ao:of=int32(int64(eR)|int64(eS<<(uint(aE)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(of)
og= *_i32(a,uint32(l0)+20)
oh=1
*_i32(a,uint32(l0)+20)=og+oh
wU= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(og+wU))=uint8(of)
oi= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=oi+oh
wV= *_i32(a,uint32(l0)+8)
wW=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(oi+wV))=uint8(wW)
oj= *_i32(a,uint32(l0)+uint32(_consts[63]))
ok=int32(uint32(eS&65535)>>(uint(16-oj)%32))
eT=oj-12
goto ap
ar:on= *_i32(a,uint32(l0)+20)
oo=1
*_i32(a,uint32(l0)+20)=on+oo
wY= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(on+wY))=uint8(eV)
op= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=op+oo
wZ= *_i32(a,uint32(l0)+8)
w0=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(op+wZ))=uint8(w0)
oq= *_i32(a,uint32(l0)+uint32(_consts[63]))
or=int32(uint32(om)>>(uint(16-oq)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(or)
os=or
eW=oq-13
goto as
at:eY=int32(*_u16(a,uint32(S)+2))
if eY!=0{goto eC
}
ou=3
eD:if eY!=0{goto eE
}
ov=138
eF:ow=l0+2684
eZ=ov
aF=eX
e0=ou
e1= -1
w=eY
e2=eX
eG:ox=1
oy=e2+ox
aG=int32(*_u16(a,uint32(S+oy<<2)+2))
a2=aF+ox
if eZ<=a2{goto Z
}
if w!=aG{goto Z
}
pv=eZ
pw=a2
px=e0
py=e1
eH:if eO!=e2{eZ=pv
aF=pw
e0=px
e1=py
w=aG
e2=oy
goto eG
}
goto au
eC:ou=4
goto eD
eE:ov=7
goto eF
Z:if a2<e0{goto eI
}
x= *_i32(a,uint32(l0)+uint32(_consts[63]))
if w!=0{goto eJ
}
o3=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
if aF<=9{goto eK
}
pf=int32(*_u16(a,uint32(l0)+2756))
ff=int32(int64(o3)|int64(pf<<(uint(x)%32)))
fg=int32(*_u16(a,uint32(l0)+2758))
if 16-fg<x{goto eL
}
aJ=fg+x
fh=ff
eM: *_i32(a,uint32(l0)+uint32(_consts[63]))=aJ
fi=aF+65526
if 10<=aJ{goto eN
}
xA=int32(int64(fh)|int64(fi<<(uint(aJ)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xA)
aK=aJ+7
c: *_i32(a,uint32(l0)+uint32(_consts[63]))=aK
eO:pq=0
if aG==pq{goto eP
}
xB=base.B2i32(w==aG)
if w==aG{goto eQ
}
pr=7
eR:if w==aG{goto eS
}
ps=4
eT:pt=pr
pu=ps
eU:pv=pt
pw=pq
px=pu
py=w
goto eH
eI:oz=ow+w<<2
w1= *_i32(a,uint32(l0)+uint32(_consts[63]))
oA=a2
cz=w1
eV:w2=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
oB=int32(*_u16(a,uint32(oz)))
oC=int32(int64(w2)|int64(oB<<(uint(cz)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(oC)
e3=int32(*_u16(a,uint32(oz)+2))
if 16-e3<cz{goto eW
}
e4=cz+e3
eX: *_i32(a,uint32(l0)+uint32(_consts[63]))=e4
oI=oA-1
if oI!=0{oA=oI
cz=e4
goto eV
}
goto eO
eW:oD= *_i32(a,uint32(l0)+20)
oE=1
*_i32(a,uint32(l0)+20)=oD+oE
w3= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(oD+w3))=uint8(oC)
oF= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=oF+oE
w4= *_i32(a,uint32(l0)+8)
w5=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(oF+w4))=uint8(w5)
oG=16
oH= *_i32(a,uint32(l0)+uint32(_consts[63]))
w6=int32(uint32(oB)>>(uint(oG-oH)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(w6)
e4=oH+e3-oG
goto eX
eJ:if e1==w{goto eY
}
w7=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
oJ=ow+w<<2
oK=int32(*_u16(a,uint32(oJ)))
oL=int32(int64(w7)|int64(oK<<(uint(x)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(oL)
e5=int32(*_u16(a,uint32(oJ)+2))
if 16-e5<x{goto eZ
}
e6=e5+x
e0: *_i32(a,uint32(l0)+uint32(_consts[63]))=e6
cA=e6
oR=aF
e1:xc=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
oS=int32(*_u16(a,uint32(l0)+2748))
e7=int32(int64(xc)|int64(oS<<(uint(cA)%32)))
e8=int32(*_u16(a,uint32(l0)+2750))
if 16-e8<cA{goto e2
}
aH=e8+cA
e9=e7
e3: *_i32(a,uint32(l0)+uint32(_consts[63]))=aH
fa=oR+65533
if 15<=aH{goto e4
}
xk=int32(int64(e9)|int64(fa<<(uint(aH)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xk)
aK=aH+2
goto c
eY:cA=x
oR=a2
goto e1
eZ:oM= *_i32(a,uint32(l0)+20)
oN=1
*_i32(a,uint32(l0)+20)=oM+oN
w8= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(oM+w8))=uint8(oL)
oO= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=oO+oN
w9= *_i32(a,uint32(l0)+8)
xa=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(oO+w9))=uint8(xa)
oP=16
oQ= *_i32(a,uint32(l0)+uint32(_consts[63]))
xb=int32(uint32(oK)>>(uint(oP-oQ)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xb)
e6=e5+oQ-oP
goto e0
e2: *_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(e7)
oT= *_i32(a,uint32(l0)+20)
oU=1
*_i32(a,uint32(l0)+20)=oT+oU
xd= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(oT+xd))=uint8(e7)
oV= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=oV+oU
xe= *_i32(a,uint32(l0)+8)
xf=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(oV+xe))=uint8(xf)
oW= *_i32(a,uint32(l0)+uint32(_consts[63]))
oX=16
aH=e8+oW-oX
e9=int32(uint32(oS)>>(uint(oX-oW)%32))
goto e3
e4:oY=int32(int64(e9)|int64(fa<<(uint(aH)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(oY)
oZ= *_i32(a,uint32(l0)+20)
o0=1
*_i32(a,uint32(l0)+20)=oZ+o0
xg= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(oZ+xg))=uint8(oY)
o1= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=o1+o0
xh= *_i32(a,uint32(l0)+8)
xi=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(o1+xh))=uint8(xi)
o2= *_i32(a,uint32(l0)+uint32(_consts[63]))
xj=int32(uint32(fa&65535)>>(uint(16-o2)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xj)
aK=o2-14
goto c
eK:o4=int32(*_u16(a,uint32(l0)+2752))
fb=int32(int64(o3)|int64(o4<<(uint(x)%32)))
fc=int32(*_u16(a,uint32(l0)+2754))
if 16-fc<x{goto e5
}
aI=fc+x
fd=fb
e6: *_i32(a,uint32(l0)+uint32(_consts[63]))=aI
fe=aF+65534
if 14<=aI{goto e7
}
xs=int32(int64(fd)|int64(fe<<(uint(aI)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xs)
aK=aI+3
goto c
e5: *_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(fb)
o5= *_i32(a,uint32(l0)+20)
o6=1
*_i32(a,uint32(l0)+20)=o5+o6
xl= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(o5+xl))=uint8(fb)
o7= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=o7+o6
xm= *_i32(a,uint32(l0)+8)
xn=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(o7+xm))=uint8(xn)
o8= *_i32(a,uint32(l0)+uint32(_consts[63]))
o9=16
aI=fc+o8-o9
fd=int32(uint32(o4)>>(uint(o9-o8)%32))
goto e6
e7:pa=int32(int64(fd)|int64(fe<<(uint(aI)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(pa)
pb= *_i32(a,uint32(l0)+20)
pc=1
*_i32(a,uint32(l0)+20)=pb+pc
xo= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(pb+xo))=uint8(pa)
pd= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=pd+pc
xp= *_i32(a,uint32(l0)+8)
xq=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(pd+xp))=uint8(xq)
pe= *_i32(a,uint32(l0)+uint32(_consts[63]))
xr=int32(uint32(fe&65535)>>(uint(16-pe)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xr)
aK=pe-13
goto c
eL: *_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(ff)
pg= *_i32(a,uint32(l0)+20)
ph=1
*_i32(a,uint32(l0)+20)=pg+ph
xt= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(pg+xt))=uint8(ff)
pi= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=pi+ph
xu= *_i32(a,uint32(l0)+8)
xv=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(pi+xu))=uint8(xv)
pj= *_i32(a,uint32(l0)+uint32(_consts[63]))
pk=16
aJ=fg+pj-pk
fh=int32(uint32(pf)>>(uint(pk-pj)%32))
goto eM
eN:pl=int32(int64(fh)|int64(fi<<(uint(aJ)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(pl)
pm= *_i32(a,uint32(l0)+20)
pn=1
*_i32(a,uint32(l0)+20)=pm+pn
xw= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(pm+xw))=uint8(pl)
po= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=po+pn
xx= *_i32(a,uint32(l0)+8)
xy=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(po+xx))=uint8(xy)
pp= *_i32(a,uint32(l0)+uint32(_consts[63]))
xz=int32(uint32(fi&65535)>>(uint(16-pp)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xz)
aK=pp-9
goto c
eP:pt=138
pu=3
goto eU
eQ:pr=6
goto eR
eS:ps=3
goto eT
av:fk=int32(*_u16(a,uint32(bY)+2))
if fk!=0{goto e8
}
pz=3
e9:if fk!=0{goto fa
}
pA=138
fb:pB=l0+2684
fl=pA
aL=fj
fm=pz
fn= -1
y=fk
fo=fj
fc:pC=1
pD=fo+pC
aM=int32(*_u16(a,uint32(bY+pD<<2)+2))
a3=aL+pC
if fl<=a3{goto aa
}
if y!=aM{goto aa
}
qA=fl
qB=a3
qC=fm
qD=fn
fd:if a1!=fo{fl=qA
aL=qB
fm=qC
fn=qD
y=aM
fo=pD
goto fc
}
goto aw
e8:pz=4
goto e9
fa:pA=7
goto fb
aa:if a3<fm{goto fe
}
z= *_i32(a,uint32(l0)+uint32(_consts[63]))
if y!=0{goto ff
}
p8=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
if aL<=9{goto fg
}
qk=int32(*_u16(a,uint32(l0)+2756))
fB=int32(int64(p8)|int64(qk<<(uint(z)%32)))
fC=int32(*_u16(a,uint32(l0)+2758))
if 16-fC<z{goto fh
}
aP=fC+z
fD=fB
fi: *_i32(a,uint32(l0)+uint32(_consts[63]))=aP
fE=aL+65526
if 10<=aP{goto fj
}
yb=int32(int64(fD)|int64(fE<<(uint(aP)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(yb)
aQ=aP+7
d: *_i32(a,uint32(l0)+uint32(_consts[63]))=aQ
fk:qv=0
if aM==qv{goto fl
}
yc=base.B2i32(y==aM)
if y==aM{goto fm
}
qw=7
fn:if y==aM{goto fo
}
qx=4
fp:qy=qw
qz=qx
fq:qA=qy
qB=qv
qC=qz
qD=y
goto fd
fe:pE=pB+y<<2
xC= *_i32(a,uint32(l0)+uint32(_consts[63]))
pF=a3
cB=xC
fr:xD=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
pG=int32(*_u16(a,uint32(pE)))
pH=int32(int64(xD)|int64(pG<<(uint(cB)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(pH)
fp=int32(*_u16(a,uint32(pE)+2))
if 16-fp<cB{goto fs
}
fq=cB+fp
ft: *_i32(a,uint32(l0)+uint32(_consts[63]))=fq
pN=pF-1
if pN!=0{pF=pN
cB=fq
goto fr
}
goto fk
fs:pI= *_i32(a,uint32(l0)+20)
pJ=1
*_i32(a,uint32(l0)+20)=pI+pJ
xE= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(pI+xE))=uint8(pH)
pK= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=pK+pJ
xF= *_i32(a,uint32(l0)+8)
xG=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(pK+xF))=uint8(xG)
pL=16
pM= *_i32(a,uint32(l0)+uint32(_consts[63]))
xH=int32(uint32(pG)>>(uint(pL-pM)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xH)
fq=pM+fp-pL
goto ft
ff:if fn==y{goto fu
}
xI=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
pO=pB+y<<2
pP=int32(*_u16(a,uint32(pO)))
pQ=int32(int64(xI)|int64(pP<<(uint(z)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(pQ)
fr=int32(*_u16(a,uint32(pO)+2))
if 16-fr<z{goto fv
}
fs=fr+z
fw: *_i32(a,uint32(l0)+uint32(_consts[63]))=fs
cC=fs
pW=aL
fx:xN=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
pX=int32(*_u16(a,uint32(l0)+2748))
ft=int32(int64(xN)|int64(pX<<(uint(cC)%32)))
fu=int32(*_u16(a,uint32(l0)+2750))
if 16-fu<cC{goto fy
}
aN=fu+cC
fv=ft
fz: *_i32(a,uint32(l0)+uint32(_consts[63]))=aN
fw=pW+65533
if 15<=aN{goto fA
}
xV=int32(int64(fv)|int64(fw<<(uint(aN)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xV)
aQ=aN+2
goto d
fu:cC=z
pW=a3
goto fx
fv:pR= *_i32(a,uint32(l0)+20)
pS=1
*_i32(a,uint32(l0)+20)=pR+pS
xJ= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(pR+xJ))=uint8(pQ)
pT= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=pT+pS
xK= *_i32(a,uint32(l0)+8)
xL=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(pT+xK))=uint8(xL)
pU=16
pV= *_i32(a,uint32(l0)+uint32(_consts[63]))
xM=int32(uint32(pP)>>(uint(pU-pV)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xM)
fs=fr+pV-pU
goto fw
fy: *_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(ft)
pY= *_i32(a,uint32(l0)+20)
pZ=1
*_i32(a,uint32(l0)+20)=pY+pZ
xO= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(pY+xO))=uint8(ft)
p0= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=p0+pZ
xP= *_i32(a,uint32(l0)+8)
xQ=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(p0+xP))=uint8(xQ)
p1= *_i32(a,uint32(l0)+uint32(_consts[63]))
p2=16
aN=fu+p1-p2
fv=int32(uint32(pX)>>(uint(p2-p1)%32))
goto fz
fA:p3=int32(int64(fv)|int64(fw<<(uint(aN)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(p3)
p4= *_i32(a,uint32(l0)+20)
p5=1
*_i32(a,uint32(l0)+20)=p4+p5
xR= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(p4+xR))=uint8(p3)
p6= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=p6+p5
xS= *_i32(a,uint32(l0)+8)
xT=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(p6+xS))=uint8(xT)
p7= *_i32(a,uint32(l0)+uint32(_consts[63]))
xU=int32(uint32(fw&65535)>>(uint(16-p7)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(xU)
aQ=p7-14
goto d
fg:p9=int32(*_u16(a,uint32(l0)+2752))
fx=int32(int64(p8)|int64(p9<<(uint(z)%32)))
fy=int32(*_u16(a,uint32(l0)+2754))
if 16-fy<z{goto fB
}
aO=fy+z
fz=fx
fC: *_i32(a,uint32(l0)+uint32(_consts[63]))=aO
fA=aL+65534
if 14<=aO{goto fD
}
x3=int32(int64(fz)|int64(fA<<(uint(aO)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(x3)
aQ=aO+3
goto d
fB: *_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(fx)
qa= *_i32(a,uint32(l0)+20)
qb=1
*_i32(a,uint32(l0)+20)=qa+qb
xW= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(qa+xW))=uint8(fx)
qc= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=qc+qb
xX= *_i32(a,uint32(l0)+8)
xY=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(qc+xX))=uint8(xY)
qd= *_i32(a,uint32(l0)+uint32(_consts[63]))
qe=16
aO=fy+qd-qe
fz=int32(uint32(p9)>>(uint(qe-qd)%32))
goto fC
fD:qf=int32(int64(fz)|int64(fA<<(uint(aO)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(qf)
qg= *_i32(a,uint32(l0)+20)
qh=1
*_i32(a,uint32(l0)+20)=qg+qh
xZ= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(qg+xZ))=uint8(qf)
qi= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=qi+qh
x0= *_i32(a,uint32(l0)+8)
x1=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(qi+x0))=uint8(x1)
qj= *_i32(a,uint32(l0)+uint32(_consts[63]))
x2=int32(uint32(fA&65535)>>(uint(16-qj)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(x2)
aQ=qj-13
goto d
fh: *_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(fB)
ql= *_i32(a,uint32(l0)+20)
qm=1
*_i32(a,uint32(l0)+20)=ql+qm
x4= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(ql+x4))=uint8(fB)
qn= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=qn+qm
x5= *_i32(a,uint32(l0)+8)
x6=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(qn+x5))=uint8(x6)
qo= *_i32(a,uint32(l0)+uint32(_consts[63]))
qp=16
aP=fC+qo-qp
fD=int32(uint32(qk)>>(uint(qp-qo)%32))
goto fi
fj:qq=int32(int64(fD)|int64(fE<<(uint(aP)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(qq)
qr= *_i32(a,uint32(l0)+20)
qs=1
*_i32(a,uint32(l0)+20)=qr+qs
x7= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(qr+x7))=uint8(qq)
qt= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=qt+qs
x8= *_i32(a,uint32(l0)+8)
x9=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(qt+x8))=uint8(x9)
qu= *_i32(a,uint32(l0)+uint32(_consts[63]))
ya=int32(uint32(fE&65535)>>(uint(16-qu)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(ya)
aQ=qu-9
goto d
fl:qy=138
qz=3
goto fq
fm:qw=6
goto fn
fo:qx=3
goto fp
ax:ye= *_i32(a,uint32(l0)+uint32(_consts[63]))
cF=ye
goto aK
az:qG=S+fG<<2
fI=int32(*_u16(a,uint32(qG)+2))
yg=int32(*_u16(a,uint32(l0)+uint32(_consts[64])))
qH=int32(*_u16(a,uint32(qG)))
fJ= *_i32(a,uint32(l0)+uint32(_consts[63]))
qI=int32(int64(yg)|int64(qH<<(uint(fJ)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(qI)
if!(16-fI<fJ){a4=fI+fJ
goto e
}
qJ= *_i32(a,uint32(l0)+20)
qK=1
*_i32(a,uint32(l0)+20)=qJ+qK
yh= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(qJ+yh))=uint8(qI)
qL= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=qL+qK
yi= *_i32(a,uint32(l0)+8)
yj=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(qL+yi))=uint8(yj)
qM=16
qN= *_i32(a,uint32(l0)+uint32(_consts[63]))
yk=int32(uint32(qH)>>(uint(qM-qN)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(yk)
a4=fI+qN-qM
goto e
aA:qR= *_i32(a,uint32(l0)+20)
qS=1
*_i32(a,uint32(l0)+20)=qR+qS
ym= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(qR+ym))=uint8(fN)
qT= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=qT+qS
yn= *_i32(a,uint32(l0)+8)
yo=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(qT+yn))=uint8(yo)
qU=16
qV= *_i32(a,uint32(l0)+uint32(_consts[63]))
qW=int32(uint32(qQ)>>(uint(qU-qV)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(qW)
cD=qW
ac=fL+qV-qU
goto aB
aC:yp= *_i32(a,uint32(fK)+uint32(_consts[85]))
fO=fG-yp
fP= *_i32(a,uint32(fK)+uint32(_consts[86]))
if 16-fP<ac{goto fE
}
q4=int32(int64(cD)|int64(fO<<(uint(ac)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(q4)
q5=q4
fQ=ac+fP
fF: *_i32(a,uint32(l0)+uint32(_consts[63]))=fQ
cE=fQ
q6=q5
goto aD
fE:qX=int32(int64(cD)|int64(fO<<(uint(ac)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(qX)
qY= *_i32(a,uint32(l0)+20)
qZ=1
*_i32(a,uint32(l0)+20)=qY+qZ
yq= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(qY+yq))=uint8(qX)
q0= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=q0+qZ
yr= *_i32(a,uint32(l0)+8)
ys=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(q0+yr))=uint8(ys)
q1=16
q2= *_i32(a,uint32(l0)+uint32(_consts[63]))
q3=int32(uint32(fO&65535)>>(uint(q1-q2)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(q3)
q5=q3
fQ=q2+fP-q1
goto fF
aE:q7=24047616+fR
goto aF
aG:rb= *_i32(a,uint32(l0)+20)
rc=1
*_i32(a,uint32(l0)+20)=rb+rc
yt= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(rb+yt))=uint8(fU)
rd= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=rd+rc
yu= *_i32(a,uint32(l0)+8)
yv=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(rd+yu))=uint8(yv)
re=16
rf= *_i32(a,uint32(l0)+uint32(_consts[63]))
rg=int32(uint32(ra)>>(uint(re-rf)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(rg)
fV=rg
ad=rf+fT-re
goto aH
aJ:rh=int32(int64(fV)|int64(fW<<(uint(ad)%32)))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(rh)
ri= *_i32(a,uint32(l0)+20)
rj=1
*_i32(a,uint32(l0)+20)=ri+rj
yx= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(ri+yx))=uint8(rh)
rk= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=rk+rj
yy= *_i32(a,uint32(l0)+8)
yz=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(rk+yy))=uint8(yz)
rl=16
rm= *_i32(a,uint32(l0)+uint32(_consts[63]))
yA=int32(uint32(fW&65535)>>(uint(rl-rm)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(yA)
a4=rm+fX-rl
goto e
aL:rr= *_i32(a,uint32(l0)+20)
rs=1
*_i32(a,uint32(l0)+20)=rr+rs
yE= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(rr+yE))=uint8(rq)
rt= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=rt+rs
yF= *_i32(a,uint32(l0)+8)
yG=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(rt+yF))=uint8(yG)
ru=16
rv= *_i32(a,uint32(l0)+uint32(_consts[63]))
yH=int32(uint32(rp)>>(uint(ru-rv)%32))
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(yH)
*_i32(a,uint32(l0)+uint32(_consts[63]))=rv+fY-ru
goto aM
ai:rz= *_i32(a,uint32(l0)+uint32(_consts[63]))
if 9<=rz{goto fG
}
if rz<=0{goto ab
}
rD= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=rD+1
yN= *_i32(a,uint32(l0)+8)
yO=int32(*_u8(a,uint32(l0)+uint32(_consts[64])))
*_u8(a,uint32(rD+yN))=uint8(yO)
ab:rE=0
*_u16(a,uint32(l0)+uint32(_consts[64]))=uint16(rE)
yP= *_i32(a,uint32(l0)+uint32(_consts[63]))
*_i32(a,uint32(l0)+uint32(_consts[63]))=rE
rF=1
*_i32(a,uint32(l0)+uint32(_consts[65]))=(yP-rF)&7+rF
goto aj
fG:rA= *_i32(a,uint32(l0)+20)
rB=1
*_i32(a,uint32(l0)+20)=rA+rB
yJ= *_i32(a,uint32(l0)+8)
yK=int32(*_u8(a,uint32(l0)+uint32(_consts[64])))
*_u8(a,uint32(rA+yJ))=uint8(yK)
rC= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=rC+rB
yL= *_i32(a,uint32(l0)+8)
yM=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
*_u8(a,uint32(rC+yL))=uint8(yM)
goto ab
}
func Fn20674(m*base.Module,l0 int32)int32{a:=m.M
var h,bd,be,bf,s,bg,A,bh,bi,bj,bk,bl,bm,B,ap,bn int32
var d,bo,C,c,bp,bq,br,aq,ar,bs,bt,D,as,E,t,F int32
var bu,at,au,u,bv,bw,i,bx,by,bz,bA,bB,bC,bD,v,av int32
var bE,aw,bF,e,ax,ay,az,j,G,aA,H,bG,bH,bI,bJ,aB int32
var bK,aC,I,aD,bL,bM,bN,J,bO,bP,aE,w,bQ,bR,bS,bT int32
var bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b,x,K,aF int32
var b6,r,y,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,L,N,aG int32
var ch,ci,cj,aH,O,aI,ck,cl,cm,aJ,P,aK,Q,cn,co,k int32
var l,aL,R,aM,n,o,S,p,aN,T,aO,U,aP,V,aQ,W int32
var aR,X,aS,Y,aT,Z,aU,aa,aV,ab,aW,ac,aX,ad,aY,ae int32
var aZ,af,a0,ag,a1,ah,q,a2,a3,a4,cp,a5,cq,cr,cs,ct int32
var cu,cv,cw,cx,ai,f,g,cy,cz,cA,cB,cC,a6,aj,ak,al int32
var a7,a8,a9,am,ba,an,cD,cE,cF,cG,cH,cI,ao,cJ,cK,cL int32
var z int32
var cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,c0,c1 int64
var c2,c3,c4,c5,bb,bc,c6 int64
_,_=ct,cv
h=0
bd=m.G0
be=m.G4
if bd-be<65536{goto k
}
bf=m.G0
s=bf-16
m.G0=s
bg= *_i32(a,uint32(l0)+152)
if bg!=0{goto f
}
A=Fn18826(m,32,9118877,479)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l0)+152)=A
if A==0{z=h
goto d
}
bi= *_i32(a,uint32(l0))
bj=Fn19278(m,bi,A,32,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if 0<bj{goto f
}
bl= *_i32(a,uint32(l0)+152)
Fn18829(m,bl,9118877,482)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(l0)+152)=0
z=h
d:m.G0=s+16
return z
k:base.Wasm_trap_unreachable()
for{}
f:B= *_i32(a,uint32(l0)+148)
ap=0
*_i32(a,uint32(l0)+148)=ap
bn=m.G0
d=bn-176
m.G0=d
bo= *_i32(a,uint32(l0)+152)
if bo==ap{goto g
}
C= *_i32(a,uint32(l0)+4)
c=Fn17984(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if c==0{goto g
}
bq= *_i32(a,uint32(l0)+160)
if bq!=0{f=h
g=c
goto b
}
br= *_i32(a,uint32(l0)+4)
aq= *_i32(a,uint32(br)+24)
ar=Fn18720(m,aq,1024,8835436,35)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l0)+160)=ar
if ar==0{f=h
g=c
goto b
}
*_i32(a,uint32(l0)+164)=aq
bt= *_i32(a,uint32(l0)+184)
if bt!=0{f=h
g=c
goto b
}
D=l0+184
as= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(as)+28)
t= *_i32(a,uint32(as)+24)
F=Fn18724(m,E+t<<1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(D))=F
if F==0{f=h
g=c
goto b
}
*_i32(a,uint32(l0)+180)=t
*_i32(a,uint32(l0)+188)=E
*_i32(a,uint32(l0)+172)=t
at=10
au=F+E<<(uint(at)%32)
*_i32(a,uint32(l0)+176)=au
*_i32(a,uint32(l0)+168)=au+t<<(uint(at)%32)
u= *_i32(a,uint32(l0)+152)
cM= *_i64(a,uint32(u)+24)
*_i64(a,uint32(d)+152)=cM
cN= *_i64(a,uint32(u)+16)
cO= *_i64(a,uint32(u)+8)
cP= *_i64(a,uint32(u))
bv= *_i32(a,uint32(C)+24)
*_u8(a,uint32(d)+160)=uint8(bv)
*_i64(a,uint32(d)+128)=cP
*_i64(a,uint32(d)+136)=cO
*_i64(a,uint32(d)+144)=cN
bw= *_i32(a,uint32(C)+28)
*_u8(a,uint32(d)+161)=uint8(bw)
i=0
bx= *_i32(a,uint32(l0)+12)
by=Fn17987(m,c,bx,i)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!=1{f=i
g=c
goto b
}
bA=Fn17992(m,c,d+128,34)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA!=1{f=i
g=c
goto b
}
bC=Fn17997(m,c,d,128)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC!=1{f=i
g=c
goto b
}
cQ= *_i64(a,uint32(d)+24)
*_i64(a,uint32(l0)+40)=cQ
cR= *_i64(a,uint32(d)+16)
*_i64(a,uint32(l0)+32)=cR
cS= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l0)+24)=cS
cT= *_i64(a,uint32(d))
*_i64(a,uint32(l0)+16)=cT
v=d+96
cU= *_i64(a,uint32(v))
*_i64(a,uint32(l0)+112)=cU
cV= *_i64(a,uint32(v)+8)
*_i64(a,uint32(l0)+120)=cV
cW= *_i64(a,uint32(v)+16)
*_i64(a,uint32(l0)+128)=cW
cX= *_i64(a,uint32(v)+24)
*_i64(a,uint32(l0)+136)=cX
av= *_i32(a,uint32(l0)+12)
bE= *_i32(a,uint32(C)+32)
aw=0
bF=m.G0
e=bF-80
m.G0=e
ax=l0+176
ay= *_i32(a,uint32(ax)+4)
az= *_i32(a,uint32(D)+4)
*_u16(a,uint32(e)+64)=uint16(aw)
j=d+32
cY= *_i64(a,uint32(j)+56)
*_i64(a,uint32(e)+56)=cY
cZ= *_i64(a,uint32(j)+48)
*_i64(a,uint32(e)+48)=cZ
c0= *_i64(a,uint32(j)+40)
*_i64(a,uint32(e)+40)=c0
c1= *_i64(a,uint32(j)+32)
*_i64(a,uint32(e)+32)=c1
c2= *_i64(a,uint32(j)+24)
*_i64(a,uint32(e)+24)=c2
c3= *_i64(a,uint32(j)+16)
*_i64(a,uint32(e)+16)=c3
c4= *_i64(a,uint32(j)+8)
*_i64(a,uint32(e)+8)=c4
c5= *_i64(a,uint32(j))
*_i64(a,uint32(e))=c5
if bE==4{goto l
}
G=12914
m:if az!=0{goto n
}
o:if ay==0{goto p
}
I=0
aD=ay
q:bL= *_i32(a,uint32(ax))
bM=Fn20662(m,c,av,G,e,bL+I)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM==0{goto r
}
J=1
bO=int32(*_u8(a,uint32(e)+64))
bP=bO+J
*_u8(a,uint32(e)+64)=uint8(bP)
aE=aD-J
if aE!=0{I=I+1024
aD=aE
goto q
}
w=J
e:Fn18832(m,e,66)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
m.G0=e+80
if w==0{f=i
g=c
goto b
}
bR=Fn20673(m,l0,c,l0+160,l0+168)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{f=i
g=c
goto b
}
bT=Fn20645(m,l0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT==0{f=i
g=c
goto b
}
bV= *_i32(a,uint32(l0)+144)
bW= *_i32(a,uint32(l0)+4)
bX= *_i32(a,uint32(bW)+52)
bY= *_i32(a,uint32(l0)+12)
bZ=Fn17987(m,c,bY,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ!=1{f=i
g=c
goto b
}
b1=Fn17992(m,c,bV,bX)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1!=1{f=i
g=c
goto b
}
b3=Fn17997(m,c,l0+48,64)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3!=1{f=i
g=c
goto b
}
b5=m.G0
b=b5-48
m.G0=b
x= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+36)=0
K= *_i32(a,uint32(x)+24)
aF= *_i32(a,uint32(x)+28)
b6= *_i32(a,uint32(l0)+168)
r= *_i32(a,uint32(x)+48)
y=Fn18826(m,r,9122885,716)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if y==0{ai=h
goto h
}
b8= *_i32(a,uint32(x)+32)
b9=Fn18862(m,b+8,y,r)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{goto c
}
cb=Fn18872(m,b+8,l0+16,32)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb==0{goto c
}
cd=Fn18872(m,b+8,l0+112,32)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{goto c
}
cf=Fn18872(m,b+8,l0+48,64)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf==0{goto c
}
if b8==4{goto s
}
L=12904
t:if aF!=0{goto u
}
v:if K!=0{goto w
}
x:a4=b+36
if a4==0{goto y
}
cp= *_i32(a,uint32(b+8)+12)
*_i32(a,uint32(a4))=cp
a5=1
z:if a5==0{goto c
}
cq= *_i32(a,uint32(b)+36)
if cq!=r{goto c
}
cr= *_i32(a,uint32(l0)+148)
Fn18836(m,cr,r,9122885,744)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i32(a,uint32(l0)+148)=y
ct=Fn18868(m,b+8)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
ai=1
h:m.G0=b+48
f=ai
g=c
b:Fn17985(m,g)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn18832(m,d+128,34)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
Fn18832(m,d,128)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
m.G0=d+176
if B==0{goto A
}
if f==0{ao=h
goto i
}
cB= *_i32(a,uint32(l0)+148)
cC= *_i32(a,uint32(l0)+4)
a6= *_i32(a,uint32(cC)+48)
aj=0
if a6==aj{an=aj
goto j
}
ak=cB
al=B
a7=a6
B:a8=int32(*_u8(a,uint32(ak)))
a9=int32(*_u8(a,uint32(al)))
if a8==a9{goto C
}
an=a8-a9
j:if an==0{goto D
}
Fn20670(m,l0)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn17928(m)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
Fn17929(m,9118877,497,8413840)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *_i32(a,uint32(l0)+4)
cH= *_i32(a,uint32(cG))
*_i32(a,uint32(s))=cH
Fn17930(m,57,158,9072435,s)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
ao=h
i:cJ= *_i32(a,uint32(l0)+4)
cK= *_i32(a,uint32(cJ)+48)
Fn18836(m,B,cK,9118877,501)
a=m.M
cL=m.ExcPending
if cL==0{z=ao
goto d
}
a:return 0
g:f=h
g=0
goto b
l:G=12913
goto m
n:aA=az
H=aw
E:bG= *_i32(a,uint32(D))
bH=Fn20662(m,c,av,G,e,bG+H)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{goto F
}
bJ=int32(*_u8(a,uint32(e)+64))
aB=1
bK=bJ+aB
*_u8(a,uint32(e)+64)=uint8(bK)
aC=aA-aB
if aC!=0{aA=aC
H=H+1024
goto E
}
goto o
F:w=0
goto e
p:w=1
goto e
r:w=0
goto e
c:cv=Fn18868(m,b+8)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn18836(m,y,r,9122885,750)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
ai=h
goto h
s:L=12903
goto t
u:N=0
aG=aF
G:ch= *_i32(a,uint32(l0)+184)
ci=m.T0[L].(func(*base.Module,int32,int32)int32)(m,ch+N,b+8)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci==0{goto c
}
aH=aG-1
if aH!=0{N=N+1024
aG=aH
goto G
}
goto v
w:O=0
aI=K
H:ck= *_i32(a,uint32(l0)+176)
cl=m.T0[L].(func(*base.Module,int32,int32)int32)(m,ck+O,b+8)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl==0{goto c
}
aJ=aI-1
if aJ!=0{O=O+1024
aI=aJ
goto H
}
P=b6
aK=h
I:Q= -32
J:cn=Fn18855(m,b+8,13,b+40)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn==0{goto c
}
k=4096
l=Q+P
aL=32
R= *_i32(a,uint32(l+aL))
aM=k-R
n=8384514
o=31
S=aM&(R-n)>>(uint(o)%32)
*_i32(a,uint32(b)+44)=S
p= -1
aN=S^p
*_i32(a,uint32(b)+44)=aN
T= *_i32(a,uint32(l+36))
aO=k-T
U=aO&(T-n)>>(uint(o)%32)
*_i32(a,uint32(b)+44)=U
aP=U^p
*_i32(a,uint32(b)+44)=aP
V= *_i32(a,uint32(l+40))
aQ=k-V
W=aQ&(V-n)>>(uint(o)%32)
*_i32(a,uint32(b)+44)=W
aR=W^p
*_i32(a,uint32(b)+44)=aR
X= *_i32(a,uint32(l+44))
aS=k-X
Y=aS&(X-n)>>(uint(o)%32)
*_i32(a,uint32(b)+44)=Y
aT=Y^p
*_i32(a,uint32(b)+44)=aT
Z= *_i32(a,uint32(l+48))
aU=k-Z
aa=aU&(Z-n)>>(uint(o)%32)
*_i32(a,uint32(b)+44)=aa
aV=aa^p
*_i32(a,uint32(b)+44)=aV
ab= *_i32(a,uint32(l+52))
aW=k-ab
ac=aW&(ab-n)>>(uint(o)%32)
*_i32(a,uint32(b)+44)=ac
aX=ac^p
*_i32(a,uint32(b)+44)=aX
ad= *_i32(a,uint32(l+56))
aY=k-ad
ae=aY&(ad-n)>>(uint(o)%32)
*_i32(a,uint32(b)+44)=ae
aZ=ae^p
*_i32(a,uint32(b)+44)=aZ
af= *_i32(a,uint32(l+60))
a0=k-af
ag=a0&(af-n)>>(uint(o)%32)
*_i32(a,uint32(b)+44)=ag
a1=ag^p
*_i32(a,uint32(b)+44)=a1
ah= *_i32(a,uint32(b)+40)
q=8384513
bb=base.I64_extend_i32_u(aU&aV|aa&(q-Z))
*_i64(a,uint32(ah))=base.I64_extend_i32_u(aM&aN|S&(q-R))|base.I64_extend_i32_u(aO&aP|U&(q-T))<<13|base.I64_extend_i32_u(aQ&aR|W&(q-V))<<26|base.I64_extend_i32_u(aS&aT|Y&(q-X))<<39|bb<<52
bc=base.I64_extend_i32_u(aW&aX|ac&(q-ab))<<1|int64(uint64(bb)>>12)|base.I64_extend_i32_u(aY&aZ|ae&(q-ad))<<14|base.I64_extend_i32_u(a0&a1|ag&(q-af))<<27
*_u32(a,uint32(ah)+8)=uint32(bc)
c6=int64(uint64(bc)>>32)
*_u8(a,uint32(ah)+12)=uint8(c6)
a2=Q+aL
if uint32(a2)<992{Q=a2
goto J
}
a3=aK+1
if a3!=K{P=P+1024
aK=a3
goto I
}
goto x
y:a5=0
goto z
A:z=f
goto d
C:am=1
ba=a7-am
if ba!=0{ak=ak+am
al=al+am
a7=ba
goto B
}
an=aj
goto j
D:ao=1
goto i
}
func Fn22841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cb,cc,cd,aA,p,ce,c,b,z,Q,aB,F,R,S,T,U int32
var cf,cg,ch,G,V,W,X,H,q,A,B,i,Y,aC,aD,aE int32
var Z,r,aa,ab,aF,I,ci,ac,cj,k,aG,ck,aH,cl,g,aI int32
var cm,aJ,cn,aK,co,aL,cp,aM,cq,aN,cr,aO,cs,aP,ct,aQ int32
var cu,aR,cv,cw,ad,aS,aT,ae,s,aU,af,ag,cx,J,aV,cy int32
var aW,cz,h,aX,cA,aY,cB,aZ,cC,a0,cD,a1,cE,a2,cF,a3 int32
var cG,a4,cH,a5,cI,a6,cJ,cK,cL,cM,cN,a7,t,a8,C,a9 int32
var ba,cO,bb,cP,cQ,ah,cR,cS,cT,ai,aj,ak,bc,K,al,am int32
var an,ao,cU,cV,cW,L,ap,aq,ar,N,j,l,u,n,bd,as int32
var O,at,cX,cY,be,cZ,e,bf,c0,bg,c1,bh,c2,bi,c3,bj int32
var c4,bk,c5,bl,c6,bm,c7,bn,c8,bo,c9,bp,da,bq,db,br int32
var dc,bs,dd,de,df,dg,dh,P,bt,bu,bv,v,w,di,dj,bw int32
var dk,d,bx,dl,by,dm,bz,dn,bA,do,bB,dp,bC,dq,bD,dr int32
var bE,ds,bF,dt,bG,du,bH,dv,bI,dw,bJ,dx,bK,dy,dz,dA int32
var dB,bL,dC,dD,dE,dF,bM,dG,dH,au,bN,bO,av,x,aw,o int32
var ax,dI,dJ,bP,bQ,dK,f,bR,dL,bS,dM,bT,dN,bU,dO,bV int32
var dP,bW,dQ,bX,dR,bY,dS,bZ,dT,b0,dU,b1,dV,b2,dW,b3 int32
var dX,b4,dY,dZ,d0,d1,d2,b5,y,b6,D,b7,b8,d3,b9,d4 int32
var d5,ay,d6,d7,d8,az,E,d9 int32
var ca int64
_=ci
cb=m.G0
cc=m.G4
if cb-cc<65536{goto f
}
cd=m.G0
aA=16
p=cd-aA
m.G0=p
ce= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(p)+12)=ce
c=l0+aA
b=l0+32
z= *_i32(a,uint32(l0)+116)
Q= *_i32(a,uint32(l0)+52)
if Q!=0{goto g
}
ak= *_i32(a,uint32(l0)+48)
bc=p+12
K= *_i32(a,uint32(bc))
if K==0{goto h
}
if l3==0{goto i
}
al=l2
am=l3
an=K
ao=l1
j:cU=int32(*_u8(a,uint32(an+c)))
cV=int32(*_u8(a,uint32(al)))
cW=cU^cV
*_u8(a,uint32(ao))=uint8(cW)
L=1
ap=am-L
aq=ao+L
ar=al+L
N=(an+L)&15
if N==0{j=ap
l=ar
u=N
n=aq
goto c
}
if am!=1{al=ar
am=ap
an=N
ao=aq
goto j
}
j=ap
l=ar
u=N
n=aq
c:if(n|c|l)&3!=0{goto k
}
if 16<=uint32(j){goto l
}
x=j
aw=l
o=u
ax=n
m:if x==0{E=o
goto b
}
m.T0[ak].(func(*base.Module,int32,int32,int32))(m,b,c,z)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ=int32(*_u8(a,uint32(b)+15))
bP=1
bQ=dJ+bP
*_u8(a,uint32(b)+15)=uint8(bQ)
dK=int32(*_u8(a,uint32(b)+14))
f=8
bR=dK+int32(uint32(bQ)>>(uint(f)%32))
*_u8(a,uint32(b)+14)=uint8(bR)
dL=int32(*_u8(a,uint32(b)+13))
bS=dL+int32(uint32(bR)>>(uint(f)%32))
*_u8(a,uint32(b)+13)=uint8(bS)
dM=int32(*_u8(a,uint32(b)+12))
bT=dM+int32(uint32(bS)>>(uint(f)%32))
*_u8(a,uint32(b)+12)=uint8(bT)
dN=int32(*_u8(a,uint32(b)+11))
bU=dN+int32(uint32(bT)>>(uint(f)%32))
*_u8(a,uint32(b)+11)=uint8(bU)
dO=int32(*_u8(a,uint32(b)+10))
bV=dO+int32(uint32(bU)>>(uint(f)%32))
*_u8(a,uint32(b)+10)=uint8(bV)
dP=int32(*_u8(a,uint32(b)+9))
bW=dP+int32(uint32(bV)>>(uint(f)%32))
*_u8(a,uint32(b)+9)=uint8(bW)
dQ=int32(*_u8(a,uint32(b)+8))
bX=dQ+int32(uint32(bW)>>(uint(f)%32))
*_u8(a,uint32(b)+8)=uint8(bX)
dR=int32(*_u8(a,uint32(b)+7))
bY=dR+int32(uint32(bX)>>(uint(f)%32))
*_u8(a,uint32(b)+7)=uint8(bY)
dS=int32(*_u8(a,uint32(b)+6))
bZ=dS+int32(uint32(bY)>>(uint(f)%32))
*_u8(a,uint32(b)+6)=uint8(bZ)
dT=int32(*_u8(a,uint32(b)+5))
b0=dT+int32(uint32(bZ)>>(uint(f)%32))
*_u8(a,uint32(b)+5)=uint8(b0)
dU=int32(*_u8(a,uint32(b)+4))
b1=dU+int32(uint32(b0)>>(uint(f)%32))
*_u8(a,uint32(b)+4)=uint8(b1)
dV=int32(*_u8(a,uint32(b)+3))
b2=dV+int32(uint32(b1)>>(uint(f)%32))
*_u8(a,uint32(b)+3)=uint8(b2)
dW=int32(*_u8(a,uint32(b)+2))
b3=dW+int32(uint32(b2)>>(uint(f)%32))
*_u8(a,uint32(b)+2)=uint8(b3)
dX=int32(*_u8(a,uint32(b)+1))
b4=dX+int32(uint32(b3)>>(uint(f)%32))
*_u8(a,uint32(b)+1)=uint8(b4)
dY=int32(*_u8(a,uint32(b)))
dZ=dY+int32(uint32(b4)>>(uint(f)%32))
*_u8(a,uint32(b))=uint8(dZ)
if x&bP!=0{goto n
}
y=o
b6=x
o:if x==1{E=y
goto b
}
D=0
p:b7=D+(y+ax)
b8=D+(y+c)
d3=int32(*_u8(a,uint32(b8)))
b9=D+(aw+y)
d4=int32(*_u8(a,uint32(b9)))
d5=d3^d4
*_u8(a,uint32(b7))=uint8(d5)
ay=1
d6=int32(*_u8(a,uint32(b8+ay)))
d7=int32(*_u8(a,uint32(b9+ay)))
d8=d6^d7
*_u8(a,uint32(b7+ay))=uint8(d8)
az=D+2
if b6!=az{D=az
goto p
}
E=az+y
b: *_i32(a,uint32(bc))=E
q:d9= *_i32(a,uint32(p)+12)
*_i32(a,uint32(l0)+108)=d9
m.G0=p+16
return 1
f:base.Wasm_trap_unreachable()
for{}
g:aB=p+12
F= *_i32(a,uint32(aB))
if F==0{goto r
}
if l3==0{goto s
}
R=l3
S=l1
T=l2
U=F
t:cf=int32(*_u8(a,uint32(c+U)))
cg=int32(*_u8(a,uint32(T)))
ch=cf^cg
*_u8(a,uint32(S))=uint8(ch)
G=1
V=R-G
W=S+G
X=T+G
H=(U+G)&15
if H==0{q=V
A=W
B=X
i=H
goto d
}
if R!=1{R=V
S=W
T=X
U=H
goto t
}
q=V
A=W
B=X
i=H
d:Y= *_i32(a,uint32(b)+12)
aC=16
aD=8
aE=int32(uint32((Y^base.I32_rotr(Y,aC))&-16711936)>>(uint(aD)%32))^base.I32_rotr(Y,aD)
if uint32(aC)<=uint32(q){goto u
}
s=q
aU=aE
af=A
ag=B
v:if s==0{aj=i
goto e
}
ca=0
*_i64(a,uint32(c)+8)=ca
*_i64(a,uint32(c))=ca
m.T0[Q].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,c,1,z,b)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
J=aU+1
aV=8
*_i32(a,uint32(b)+12)=int32(uint32((J^base.I32_rotr(J,int32(16)))&-16711936)>>(uint(aV)%32))^base.I32_rotr(J,aV)
if J==0{goto w
}
x:if s&1!=0{goto y
}
t=i
a8=s
z:if s==1{aj=t
goto e
}
C=0
A:a9=af+t+C
ba=C+(c+t)
cO=int32(*_u8(a,uint32(ba)))
bb=C+(ag+t)
cP=int32(*_u8(a,uint32(bb)))
cQ=cO^cP
*_u8(a,uint32(a9))=uint8(cQ)
ah=1
cR=int32(*_u8(a,uint32(ba+ah)))
cS=int32(*_u8(a,uint32(bb+ah)))
cT=cR^cS
*_u8(a,uint32(a9+ah))=uint8(cT)
ai=C+2
if a8!=ai{C=ai
goto A
}
aj=ai+t
e: *_i32(a,uint32(aB))=aj
goto q
r:q=l3
A=l1
B=l2
i=F
goto d
s:q=l3
A=l1
B=l2
i=F
goto d
u:Z=q
r=aE
aa=A
ab=B
B:aF=int32(uint32(Z)>>4)
I=aF+r
ci=base.B2i32(uint32(I)<uint32(r))
if uint32(I)<uint32(r){goto C
}
ac=aF
D:m.T0[Q].(func(*base.Module,int32,int32,int32,int32,int32))(m,ab,aa,ac,z,b)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if uint32(I)<uint32(r){goto E
}
k=I
F:aG=8
*_i32(a,uint32(b)+12)=int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(aG)%32))^base.I32_rotr(k,aG)
if k==0{goto G
}
H:ad=ac<<4
aS=ab+ad
aT=ad+aa
ae=Z-ad
if 15<uint32(ae){Z=ae
r=k
aa=aT
ab=aS
goto B
}
s=ae
aU=k
af=aT
ag=aS
goto v
C:ac=0-r
goto D
a:return 0
E:k=0
goto F
G:ck=int32(*_u8(a,uint32(b)+11))
aH=ck+1
*_u8(a,uint32(b)+11)=uint8(aH)
cl=int32(*_u8(a,uint32(b)+10))
g=8
aI=cl+int32(uint32(aH)>>(uint(g)%32))
*_u8(a,uint32(b)+10)=uint8(aI)
cm=int32(*_u8(a,uint32(b)+9))
aJ=cm+int32(uint32(aI)>>(uint(g)%32))
*_u8(a,uint32(b)+9)=uint8(aJ)
cn=int32(*_u8(a,uint32(b)+8))
aK=cn+int32(uint32(aJ)>>(uint(g)%32))
*_u8(a,uint32(b)+8)=uint8(aK)
co=int32(*_u8(a,uint32(b)+7))
aL=co+int32(uint32(aK)>>(uint(g)%32))
*_u8(a,uint32(b)+7)=uint8(aL)
cp=int32(*_u8(a,uint32(b)+6))
aM=cp+int32(uint32(aL)>>(uint(g)%32))
*_u8(a,uint32(b)+6)=uint8(aM)
cq=int32(*_u8(a,uint32(b)+5))
aN=cq+int32(uint32(aM)>>(uint(g)%32))
*_u8(a,uint32(b)+5)=uint8(aN)
cr=int32(*_u8(a,uint32(b)+4))
aO=cr+int32(uint32(aN)>>(uint(g)%32))
*_u8(a,uint32(b)+4)=uint8(aO)
cs=int32(*_u8(a,uint32(b)+3))
aP=cs+int32(uint32(aO)>>(uint(g)%32))
*_u8(a,uint32(b)+3)=uint8(aP)
ct=int32(*_u8(a,uint32(b)+2))
aQ=ct+int32(uint32(aP)>>(uint(g)%32))
*_u8(a,uint32(b)+2)=uint8(aQ)
cu=int32(*_u8(a,uint32(b)+1))
aR=cu+int32(uint32(aQ)>>(uint(g)%32))
*_u8(a,uint32(b)+1)=uint8(aR)
cv=int32(*_u8(a,uint32(b)))
cw=cv+int32(uint32(aR)>>(uint(g)%32))
*_u8(a,uint32(b))=uint8(cw)
goto H
w:cy=int32(*_u8(a,uint32(b)+11))
aW=cy+1
*_u8(a,uint32(b)+11)=uint8(aW)
cz=int32(*_u8(a,uint32(b)+10))
h=8
aX=cz+int32(uint32(aW)>>(uint(h)%32))
*_u8(a,uint32(b)+10)=uint8(aX)
cA=int32(*_u8(a,uint32(b)+9))
aY=cA+int32(uint32(aX)>>(uint(h)%32))
*_u8(a,uint32(b)+9)=uint8(aY)
cB=int32(*_u8(a,uint32(b)+8))
aZ=cB+int32(uint32(aY)>>(uint(h)%32))
*_u8(a,uint32(b)+8)=uint8(aZ)
cC=int32(*_u8(a,uint32(b)+7))
a0=cC+int32(uint32(aZ)>>(uint(h)%32))
*_u8(a,uint32(b)+7)=uint8(a0)
cD=int32(*_u8(a,uint32(b)+6))
a1=cD+int32(uint32(a0)>>(uint(h)%32))
*_u8(a,uint32(b)+6)=uint8(a1)
cE=int32(*_u8(a,uint32(b)+5))
a2=cE+int32(uint32(a1)>>(uint(h)%32))
*_u8(a,uint32(b)+5)=uint8(a2)
cF=int32(*_u8(a,uint32(b)+4))
a3=cF+int32(uint32(a2)>>(uint(h)%32))
*_u8(a,uint32(b)+4)=uint8(a3)
cG=int32(*_u8(a,uint32(b)+3))
a4=cG+int32(uint32(a3)>>(uint(h)%32))
*_u8(a,uint32(b)+3)=uint8(a4)
cH=int32(*_u8(a,uint32(b)+2))
a5=cH+int32(uint32(a4)>>(uint(h)%32))
*_u8(a,uint32(b)+2)=uint8(a5)
cI=int32(*_u8(a,uint32(b)+1))
a6=cI+int32(uint32(a5)>>(uint(h)%32))
*_u8(a,uint32(b)+1)=uint8(a6)
cJ=int32(*_u8(a,uint32(b)))
cK=cJ+int32(uint32(a6)>>(uint(h)%32))
*_u8(a,uint32(b))=uint8(cK)
goto x
y:cL=int32(*_u8(a,uint32(c+i)))
cM=int32(*_u8(a,uint32(ag+i)))
cN=cL^cM
*_u8(a,uint32(af+i))=uint8(cN)
a7=1
t=i+a7
a8=s-a7
goto z
h:j=l3
l=l2
u=K
n=l1
goto c
i:j=l3
l=l2
u=K
n=l1
goto c
k:if j==0{E=u
goto b
}
bd=j
as=l
O=u
at=n
I:if O==0{goto J
}
K:df=int32(*_u8(a,uint32(O+c)))
dg=int32(*_u8(a,uint32(as)))
dh=df^dg
*_u8(a,uint32(at))=uint8(dh)
P=1
bt=(O+P)&15
bu=bd-P
if bu!=0{bd=bu
as=as+P
O=bt
at=at+P
goto I
}
E=bt
goto b
J:m.T0[ak].(func(*base.Module,int32,int32,int32))(m,b,c,z)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY=int32(*_u8(a,uint32(b)+15))
be=cY+1
*_u8(a,uint32(b)+15)=uint8(be)
cZ=int32(*_u8(a,uint32(b)+14))
e=8
bf=cZ+int32(uint32(be)>>(uint(e)%32))
*_u8(a,uint32(b)+14)=uint8(bf)
c0=int32(*_u8(a,uint32(b)+13))
bg=c0+int32(uint32(bf)>>(uint(e)%32))
*_u8(a,uint32(b)+13)=uint8(bg)
c1=int32(*_u8(a,uint32(b)+12))
bh=c1+int32(uint32(bg)>>(uint(e)%32))
*_u8(a,uint32(b)+12)=uint8(bh)
c2=int32(*_u8(a,uint32(b)+11))
bi=c2+int32(uint32(bh)>>(uint(e)%32))
*_u8(a,uint32(b)+11)=uint8(bi)
c3=int32(*_u8(a,uint32(b)+10))
bj=c3+int32(uint32(bi)>>(uint(e)%32))
*_u8(a,uint32(b)+10)=uint8(bj)
c4=int32(*_u8(a,uint32(b)+9))
bk=c4+int32(uint32(bj)>>(uint(e)%32))
*_u8(a,uint32(b)+9)=uint8(bk)
c5=int32(*_u8(a,uint32(b)+8))
bl=c5+int32(uint32(bk)>>(uint(e)%32))
*_u8(a,uint32(b)+8)=uint8(bl)
c6=int32(*_u8(a,uint32(b)+7))
bm=c6+int32(uint32(bl)>>(uint(e)%32))
*_u8(a,uint32(b)+7)=uint8(bm)
c7=int32(*_u8(a,uint32(b)+6))
bn=c7+int32(uint32(bm)>>(uint(e)%32))
*_u8(a,uint32(b)+6)=uint8(bn)
c8=int32(*_u8(a,uint32(b)+5))
bo=c8+int32(uint32(bn)>>(uint(e)%32))
*_u8(a,uint32(b)+5)=uint8(bo)
c9=int32(*_u8(a,uint32(b)+4))
bp=c9+int32(uint32(bo)>>(uint(e)%32))
*_u8(a,uint32(b)+4)=uint8(bp)
da=int32(*_u8(a,uint32(b)+3))
bq=da+int32(uint32(bp)>>(uint(e)%32))
*_u8(a,uint32(b)+3)=uint8(bq)
db=int32(*_u8(a,uint32(b)+2))
br=db+int32(uint32(bq)>>(uint(e)%32))
*_u8(a,uint32(b)+2)=uint8(br)
dc=int32(*_u8(a,uint32(b)+1))
bs=dc+int32(uint32(br)>>(uint(e)%32))
*_u8(a,uint32(b)+1)=uint8(bs)
dd=int32(*_u8(a,uint32(b)))
de=dd+int32(uint32(bs)>>(uint(e)%32))
*_u8(a,uint32(b))=uint8(de)
goto K
l:bv=j
v=l
w=n
L:m.T0[ak].(func(*base.Module,int32,int32,int32))(m,b,c,z)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj=int32(*_u8(a,uint32(b)+15))
bw=dj+1
*_u8(a,uint32(b)+15)=uint8(bw)
dk=int32(*_u8(a,uint32(b)+14))
d=8
bx=dk+int32(uint32(bw)>>(uint(d)%32))
*_u8(a,uint32(b)+14)=uint8(bx)
dl=int32(*_u8(a,uint32(b)+13))
by=dl+int32(uint32(bx)>>(uint(d)%32))
*_u8(a,uint32(b)+13)=uint8(by)
dm=int32(*_u8(a,uint32(b)+12))
bz=dm+int32(uint32(by)>>(uint(d)%32))
*_u8(a,uint32(b)+12)=uint8(bz)
dn=int32(*_u8(a,uint32(b)+11))
bA=dn+int32(uint32(bz)>>(uint(d)%32))
*_u8(a,uint32(b)+11)=uint8(bA)
do=int32(*_u8(a,uint32(b)+10))
bB=do+int32(uint32(bA)>>(uint(d)%32))
*_u8(a,uint32(b)+10)=uint8(bB)
dp=int32(*_u8(a,uint32(b)+9))
bC=dp+int32(uint32(bB)>>(uint(d)%32))
*_u8(a,uint32(b)+9)=uint8(bC)
dq=int32(*_u8(a,uint32(b)+8))
bD=dq+int32(uint32(bC)>>(uint(d)%32))
*_u8(a,uint32(b)+8)=uint8(bD)
dr=int32(*_u8(a,uint32(b)+7))
bE=dr+int32(uint32(bD)>>(uint(d)%32))
*_u8(a,uint32(b)+7)=uint8(bE)
ds=int32(*_u8(a,uint32(b)+6))
bF=ds+int32(uint32(bE)>>(uint(d)%32))
*_u8(a,uint32(b)+6)=uint8(bF)
dt=int32(*_u8(a,uint32(b)+5))
bG=dt+int32(uint32(bF)>>(uint(d)%32))
*_u8(a,uint32(b)+5)=uint8(bG)
du=int32(*_u8(a,uint32(b)+4))
bH=du+int32(uint32(bG)>>(uint(d)%32))
*_u8(a,uint32(b)+4)=uint8(bH)
dv=int32(*_u8(a,uint32(b)+3))
bI=dv+int32(uint32(bH)>>(uint(d)%32))
*_u8(a,uint32(b)+3)=uint8(bI)
dw=int32(*_u8(a,uint32(b)+2))
bJ=dw+int32(uint32(bI)>>(uint(d)%32))
*_u8(a,uint32(b)+2)=uint8(bJ)
dx=int32(*_u8(a,uint32(b)+1))
bK=dx+int32(uint32(bJ)>>(uint(d)%32))
*_u8(a,uint32(b)+1)=uint8(bK)
dy=int32(*_u8(a,uint32(b)))
dz=dy+int32(uint32(bK)>>(uint(d)%32))
*_u8(a,uint32(b))=uint8(dz)
dA= *_i32(a,uint32(c))
dB= *_i32(a,uint32(v))
*_i32(a,uint32(w))=dA^dB
bL=4
dC= *_i32(a,uint32(c)+4)
dD= *_i32(a,uint32(v+bL))
*_i32(a,uint32(w+bL))=dC^dD
dE= *_i32(a,uint32(c)+8)
dF= *_i32(a,uint32(v+d))
*_i32(a,uint32(w+d))=dE^dF
bM=12
dG= *_i32(a,uint32(c)+12)
dH= *_i32(a,uint32(v+bM))
*_i32(a,uint32(w+bM))=dG^dH
au=16
bN=v+au
bO=w+au
av=bv-au
if 15<uint32(av){bv=av
v=bN
w=bO
goto L
}
x=av
aw=bN
o=0
ax=bO
goto m
n:d0=int32(*_u8(a,uint32(o+c)))
d1=int32(*_u8(a,uint32(aw+o)))
d2=d0^d1
*_u8(a,uint32(o+ax))=uint8(d2)
b5=1
y=o+b5
b6=x-b5
goto o
}
func Fn23006(m*base.Module,l0 int32)int32{a:=m.M
var ab,ac,ad,z,ae,af,ag,A,B,C,ah,ai,c,f,aj,D int32
var ak,al,am,E,an,n,ao,ap,aq,ar,as,at,au,av,aw,ax int32
var F,ay,G,az,o,H,g,p,aA,I,aB,J,d,K,aC,aD int32
var aE,aF,L,aG,N,aH,q,aI,aJ,O,P,aK,aL,Q,aM,R int32
var e,aN,h,aO,aP,aQ,aR,aS,r,S,aT,aU,aV,aW,i,aX int32
var aY,aZ,a0,a1,T,a2,s,a3,t,U,a4,a5,a6,u,V,W int32
var a7,j,a8,a9,ba,bb,bc,X,bd,v,be,w,Y,bf,b,bg int32
var k,bh,bi,bj,bk,bl,Z,bm,x,bn,y,aa,bo,l,bp int32
var bq int64
_,_=as,au
ab=m.G0
ac=m.G4
if ab-ac<65536{goto g
}
ad=m.G0
m.G0=ad-32
z=0
*_u16(a,uint32(l0)+50)=uint16(z)
ae=int32(*_u8(a,uint32(l0)+1))
af=ae&249
*_u8(a,uint32(l0)+1)=uint8(af)
ag=int32(*_u8(a,uint32(l0)))
if ag==z{goto h
}
i:ai=m.G0
c=ai-16
m.G0=c
f=int32(*_u8(a,uint32(l0)))
if f==0{goto c
}
if uint32(f)<3{g=f
goto d
}
*_i32(a,uint32(c)+12)=0
if f==4{goto j
}
aj=1
*_u8(a,uint32(l0))=uint8(aj)
D= *(*int32)(unsafe.Add(a,_consts[87]))
if D!=0{goto k
}
l:am= *_i32(a,uint32(l0)+16)
bq= *_i64(a,uint32(l0)+56)
E=Fn23298(m,l0,am,bq,0,c+12)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if E!=0{b=E
goto a
}
n= *_i32(a,uint32(l0)+16)
if n!=0{goto m
}
n: *_i32(a,uint32(l0)+16)=0
F= *_i32(a,uint32(c)+12)
if F!=0{goto o
}
G=int32(*_u8(a,uint32(l0)))
az= *_i32(a,uint32(l0)+4)
if az==0{g=G
goto d
}
o=G
p:if o&255!=0{g=o
goto d
}
H=2
*_u8(a,uint32(l0))=uint8(H)
g=H
d:switch g&255-1{case 0:b=101
goto a
case 1:goto q
default:}
c:aB=int32(*_u16(a,uint32(l0)+70))
J=aB+1
*_u16(a,uint32(l0)+70)=uint16(J)
d= *_i32(a,uint32(l0)+116)
K= *(*int32)(unsafe.Add(a,_consts[87]))
if K==0{goto f
}
aC=m.T0[K].(func(*base.Module,int32)int32)(m,412)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC==0{goto f
}
aE=0
*_u8(a,uint32(d))=uint8(aE)
r: *_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=79580
*_i32(a,uint32(c))=8713303
L=11
Fn22847(m,L,9158234,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
b=L
a:m.G0=c+16
l=b
e:bp=m.G0
m.G0=bp+32
return l
g:base.Wasm_trap_unreachable()
for{}
s:bg=int32(*_u8(a,uint32(C)+8))
if bg!=0{goto t
}
u:k= *_i32(a,uint32(l0)+116)
bh=int32(*_u8(a,uint32(k)+8))
if bh!=0{goto v
}
bi= *_i32(a,uint32(k)+56)
bj=int32(*_u16(a,uint32(k)+26))
bk= *_i32(a,uint32(k)+64)
bl=int32(*_u16(a,uint32(l0)+70))
Z=bk+bl<<1
bm=int32(*_u8(a,uint32(Z)))
x=8
bn=int32(*_u8(a,uint32(Z)+1))
y= *_i32(a,uint32(bi+bj&(bm<<(uint(x)%32)|bn)))
aa=Fn23290(m,l0,int32(uint32((y^base.I32_rotr(y,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(y,x))
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
if aa==0{goto u
}
l=aa
goto e
h:A=int32(*_u16(a,uint32(l0)+70))
B=A+1
*_u16(a,uint32(l0)+70)=uint16(B)
C= *_i32(a,uint32(l0)+116)
ah=int32(*_u16(a,uint32(C)+24))
if uint32(B&65535)<uint32(ah){goto s
}
*_u16(a,uint32(l0)+70)=uint16(A)
goto i
j:I= *_i32(a,uint32(l0)+4)
if I!=0{b=I
goto a
}
goto c
k:ak=m.T0[D].(func(*base.Module,int32)int32)(m,410)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if ak!=0{b=10
goto a
}
goto l
b:return 0
m:ao= *(*int32)(unsafe.Add(a,_consts[88]))
if ao!=0{goto w
}
x:aw= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[aw].(func(*base.Module,int32))(m,n)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
goto n
w:ap= *(*int32)(unsafe.Add(a,_consts[90]))
aq=m.T0[ap].(func(*base.Module,int32)int32)(m,n)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
as=28166848
at= *(*int32)(unsafe.Add(a,_consts[91]))
*(*int32)(unsafe.Add(a,_consts[91]))=at-aq
au=28166884
av= *(*int32)(unsafe.Add(a,_consts[92]))
*(*int32)(unsafe.Add(a,_consts[92]))=av-1
goto x
o: *_i32(a,uint32(l0)+4)=F
ay=int32(*_u8(a,uint32(l0)))
o=ay
goto p
q:p=0
*_u8(a,uint32(l0))=uint8(p)
aA= *_i32(a,uint32(l0)+4)
if p<aA{b=p
goto a
}
goto c
y:N=int32(*_u8(a,uint32(d)+8))
aH=int32(*_u16(a,uint32(d)+24))
if uint32(aH)<=uint32(J&65535){goto z
}
if N&255!=0{goto A
}
B:i= *_i32(a,uint32(l0)+116)
aX=int32(*_u8(a,uint32(i)+8))
if aX!=0{goto C
}
aY= *_i32(a,uint32(i)+56)
aZ=int32(*_u16(a,uint32(i)+26))
a0= *_i32(a,uint32(i)+64)
a1=int32(*_u16(a,uint32(l0)+70))
T=a0+a1<<1
a2=int32(*_u8(a,uint32(T)))
s=8
a3=int32(*_u8(a,uint32(T)+1))
t= *_i32(a,uint32(aY+aZ&(a2<<(uint(s)%32)|a3)))
U=Fn23290(m,l0,int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(s)%32))^base.I32_rotr(t,s))
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if U==0{goto B
}
b=U
goto a
f:aF=int32(*_u8(a,uint32(d)))
if aF!=0{goto y
}
goto r
D:a5= *_i32(a,uint32(d)+56)
a6=int32(*_u8(a,uint32(d)+9))
u= *_i32(a,uint32(a5+a6)+8)
V=8
W=Fn23290(m,l0,int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(u,V))
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if W!=0{b=W
goto a
}
E:j= *_i32(a,uint32(l0)+116)
a8=int32(*_u8(a,uint32(j)+8))
if a8!=0{goto F
}
a9= *_i32(a,uint32(j)+56)
ba=int32(*_u16(a,uint32(j)+26))
bb= *_i32(a,uint32(j)+64)
bc=int32(*_u16(a,uint32(l0)+70))
X=bb+bc<<1
bd=int32(*_u8(a,uint32(X)))
v=8
be=int32(*_u8(a,uint32(X)+1))
w= *_i32(a,uint32(a9+ba&(bd<<(uint(v)%32)|be)))
Y=Fn23290(m,l0,int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(w,v))
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
if Y==0{goto E
}
b=Y
goto a
z:if N&255==0{goto D
}
G:q=int32(*_u8(a,uint32(l0)+68))
if q==0{goto H
}
aJ=0
*_u16(a,uint32(l0)+50)=uint16(aJ)
O=1
P=q-O
*_u8(a,uint32(l0)+68)=uint8(P)
aK=int32(*_u8(a,uint32(l0)+1))
aL=aK&249
*_u8(a,uint32(l0)+1)=uint8(aL)
Q=int32(*_u16(a,uint32(l0+70+base.I32_extend8_s(q)<<(uint(O)%32))))
*_u16(a,uint32(l0)+70)=uint16(Q)
aM= *_i32(a,uint32(l0)+116)
R= *_i32(a,uint32(l0+120+base.I32_extend8_s(P)<<2))
*_i32(a,uint32(l0)+116)=R
e= *_i32(a,uint32(aM)+72)
aN=int32(*_u8(a,uint32(e)+28))
if aN&32!=0{goto I
}
Fn22906(m,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
aR=int32(*_u16(a,uint32(l0)+70))
aS= *_i32(a,uint32(l0)+116)
r=aS
S=aR
J:aT=int32(*_u16(a,uint32(r)+24))
if uint32(aT)<=uint32(S&65535){goto G
}
aU=int32(*_u8(a,uint32(r)+1))
if aU==0{goto K
}
aV=Fn23006(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
b=aV
goto a
H:aI=1
*_u8(a,uint32(l0))=uint8(aI)
b=101
goto a
I:h= *_i32(a,uint32(e)+20)
aO= *_i32(a,uint32(h)+144)
*_i32(a,uint32(h)+144)=e
*_i32(a,uint32(e)+16)=aO
aP= *_i32(a,uint32(h)+128)
*_i32(a,uint32(h)+128)=aP-1
r=R
S=Q
goto J
K:b=0
goto a
A:b=0
goto a
C:b=0
goto a
F:b=0
goto a
t:l=0
goto e
v:l=0
goto e
}
func Fn23284(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var ak,g,al,B,C,q,am,an,D,ao,b,E,F,G,H,ap int32
var aq,d,i,r,I,ar,as,J,j,at,K,au,L,av,c,e int32
var s,N,t,O,P,h,Q,k,R,u,S,T,v,l,U,V int32
var W,X,Y,aw,Z,aa,w,x,ax,y,ay,az,ab,ac,aA,n int32
var ad,aB,o,aC,aD,aE,ae,aF,af,aG,p,aH,aI,aJ,ag,ah int32
var aK,ai,aL,aj,aM,f int32
var z,aN,A int64
ak=m.G0
g=ak-32
m.G0=g
al=int32(*_u8(a,uint32(l0)))
if al!=0{goto c
}
B=int32(*_u8(a,uint32(l0)+1))
if B&2==0{goto c
}
z= *_i64(a,uint32(l0)+32)
if l1==z{goto i
}
if l1<=z{goto c
}
if B&8!=0{goto j
}
if z+1!=l1{goto c
}
*_i32(a,uint32(l3))=0
q=Fn23006(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto d
}
if q==101{goto c
}
if q!=0{f=q
goto a
}
Fn23008(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto d
}
aN= *_i64(a,uint32(l0)+32)
if aN==l1{f=0
goto a
}
c:D=Fn23274(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto d
}
switch D{case 0:goto e
default:f=D
case 16:goto k
}
a:m.G0=g+32
return f
i:C=0
*_i32(a,uint32(l3))=C
f=C
goto a
j: *_i32(a,uint32(l3))= -1
f=0
goto a
d:return 0
e:b= *_i32(a,uint32(l0)+116)
E=int32(*_u16(a,uint32(b)+24))
F=E-1
G= *_i32(a,uint32(b)+64)
H=int32(*_u16(a,uint32(b)+26))
ap= *_i32(a,uint32(b)+68)
aq=int32(*_u8(a,uint32(b)+2))
d=F>>(uint(l2^1)%32)
i=0
r=F
l:I=G+d<<1
ar=int32(*_u8(a,uint32(I)))
as=int32(*_u8(a,uint32(I)+1))
J=ap+(ar<<8|as)&H
if aq!=0{goto m
}
c=J
n:e=g+24
s=int32(*_u8(a,uint32(c)))
N=base.I32_extend8_s(s)
if 0<=N{goto o
}
t=int32(*_i8(a,uint32(c)+1))
if 0<=t{goto p
}
O=t&255
P=int32(*_i8(a,uint32(c)+2))
h=(P&127|s<<14)&2080895
if 0<=P{goto q
}
Q=int32(*_i8(a,uint32(c)+3))
k=(Q&127|O<<14)&2080895
if 0<=Q{goto r
}
R=int32(*_u8(a,uint32(c)+4))
u=R|h<<14
S=base.I32_extend8_s(R)
if 0<=S{goto s
}
T=int32(*_i8(a,uint32(c)+5))
v=T&255|k<<14
l=k|h<<7
if 0<=T{goto t
}
U=int32(*_i8(a,uint32(c)+6))
V=U&255|u<<14
if 0<=U{goto u
}
W=int32(*_i8(a,uint32(c)+7))
X=W&255|v<<14
Y=V&2080895
if 0<=W{goto v
}
aw=int32(*_u8(a,uint32(c)+8))
Z=15
*_i64(a,uint32(e))=base.I64_extend_i32_u(X<<8&532709120|(aw|Y<<(uint(Z)%32)))|base.I64_extend_i32_u(int32(uint32(S)>>3)&Z|l<<4)<<32
b:A= *_i64(a,uint32(g)+24)
if A<l1{goto w
}
if A<=l1{goto x
}
if d<=i{goto y
}
w=i
x=d-1
z:d=(w+x)>>1
i=w
r=x
goto l
k: *_i32(a,uint32(l3))= -1
f=0
goto a
A:aM=0
*_u16(a,uint32(l0)+50)=uint16(aM)
f=aj
goto a
f:goto A
g:ad= *_i32(a,uint32(b)+56)
if E<=n{goto B
}
ae=G+n<<1
aF=int32(*_u8(a,uint32(ae)))
af=8
aG=int32(*_u8(a,uint32(ae)+1))
p=ad+(aF<<(uint(af)%32)|aG)&H
aH=int32(*_u8(a,uint32(p)+1))
aI=int32(*_u8(a,uint32(p)))
aJ=int32(*_u8(a,uint32(p)+2))
ag=aH<<16|aI<<24|aJ<<(uint(af)%32)
ah=p+3
C:aK=int32(*_u8(a,uint32(ah)))
*_u16(a,uint32(l0)+70)=uint16(n)
ai=Fn23290(m,l0,ag|aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto d
}
if ai==0{goto e
}
aj=ai
goto f
h:aA=int32(*_u8(a,uint32(b)+8))
if aA==0{n=ab
goto g
}
*_i32(a,uint32(l3))=ac
*_u16(a,uint32(l0)+70)=uint16(d)
aj=0
goto f
y:ab=i
ac=1
goto h
x: *_u16(a,uint32(l0)+70)=uint16(d)
ax=int32(*_u8(a,uint32(b)+8))
if ax==0{goto D
}
y=0
*_u16(a,uint32(l0)+50)=uint16(y)
*_i64(a,uint32(l0)+32)=A
*_i32(a,uint32(l3))=y
ay=int32(*_u8(a,uint32(l0)+1))
az=ay|2
*_u8(a,uint32(l0)+1)=uint8(az)
f=y
goto a
m:j=J
E:at=int32(*_i8(a,uint32(j)))
if 0<=at{goto F
}
K=j+1
au= *_i32(a,uint32(b)+60)
if uint32(K)<uint32(au){j=K
goto E
}
*_i32(a,uint32(g)+8)=9116851
*_i32(a,uint32(g)+4)=79120
*_i32(a,uint32(g))=8713303
L=11
Fn22847(m,L,9158234,g)
a=m.M
av=m.ExcPending
if av!=0{goto d
}
f=L
goto a
F:c=j+1
goto n
o: *_i64(a,uint32(e))=base.I64_extend_i32_u(s)
goto b
p: *_i64(a,uint32(e))=base.I64_extend_i32_u(t)&255|base.I64_extend_i32_u(N)&127<<7
goto b
q: *_i64(a,uint32(e))=base.I64_extend_i32_u(h|O<<7&16256)
goto b
r: *_i64(a,uint32(e))=base.I64_extend_i32_u(k|h<<7)
goto b
s: *_i64(a,uint32(e))=base.I64_extend_i32_u(u|k<<7)|base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
goto b
t: *_i64(a,uint32(e))=base.I64_extend_i32_u(v|u<<7&266354560)|base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
goto b
u: *_i64(a,uint32(e))=base.I64_extend_i32_u(V&-266354561|v<<7&266354560)|base.I64_extend_i32_u(int32(uint32(l)>>11))<<32
goto b
v: *_i64(a,uint32(e))=base.I64_extend_i32_u(X&-266354561|Y<<7)|base.I64_extend_i32_u(int32(uint32(l)>>4))<<32
goto b
w:aa=d+1
if d<r{w=aa
x=r
goto z
}
ab=aa
ac= -1
goto h
D:n=d
goto g
B:aB=int32(*_u8(a,uint32(b)+9))
o=ad+aB
aC=int32(*_u8(a,uint32(o)+9))
aD=int32(*_u8(a,uint32(o)+8))
aE=int32(*_u8(a,uint32(o)+10))
ag=aC<<16|aD<<24|aE<<8
ah=o+11
goto C
}
func Fn23298(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{a:=m.M
var l,d,f,h,n,o,p,q,b,r,s,t,i,u,j,v int32
var w,x,g,y,c,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,e int32
var T,k int64
_,_=K,N
l=m.G0
d=l-16
m.G0=d
if l1!=0{goto e
}
R=Fn23284(m,l0,l2,l3,l4)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=R
b:m.G0=d+16
return e
e:f= *_i32(a,uint32(l0)+112)
T=int64(*_u16(a,uint32(f)+6))
k=T*40+72
h= *_i32(a,uint32(f)+12)
if h!=0{goto f
}
p=Fn22859(m,k)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
b=p
g:if b==0{goto h
}
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+4)=b+32
r=int32(*_u16(a,uint32(f)+6))
s=r+1
*_u16(a,uint32(b)+20)=uint16(s)
Fn23281(m,base.I32_wrap_i64(l2),l1,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=int32(*_u16(a,uint32(b)+20))
if i!=0{goto i
}
j: *_i32(a,uint32(d)+8)=9116851
*_i32(a,uint32(d)+4)=74102
*_i32(a,uint32(d))=8713303
j=11
Fn22847(m,j,9158234,d)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=j
k:y= *_i32(a,uint32(l0)+112)
c= *_i32(a,uint32(y)+12)
if c==0{goto c
}
z= *_i32(a,uint32(c)+356)
if uint32(z)<=uint32(b){goto d
}
A= *_i32(a,uint32(c)+348)
if uint32(A)<=uint32(b){goto l
}
C= *_i32(a,uint32(c)+352)
if uint32(b)<uint32(C){goto d
}
D= *_i32(a,uint32(c)+336)
*_i32(a,uint32(b))=D
*_i32(a,uint32(c)+336)=b
e=g
goto b
f:n=Fn22872(m,h,k)
a=m.M
o=m.ExcPending
if o==0{b=n
goto g
}
a:return 0
h:e=7
goto b
m:w=Fn23268(m,l0,b,l4)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=w
goto k
i:u=int32(*_u16(a,uint32(f)+8))
if uint32(i)<=uint32(u){goto m
}
goto j
c:G= *(*int32)(unsafe.Add(a,_consts[88]))
if G!=0{goto n
}
o:P= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[P].(func(*base.Module,int32))(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e=g
goto b
d:E= *_i32(a,uint32(c)+528)
if E==0{goto c
}
Fn22852(m,c,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=g
goto b
l:B= *_i32(a,uint32(c)+344)
*_i32(a,uint32(b))=B
*_i32(a,uint32(c)+344)=b
e=g
goto b
n:H= *(*int32)(unsafe.Add(a,_consts[90]))
I=m.T0[H].(func(*base.Module,int32)int32)(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=28166848
L= *(*int32)(unsafe.Add(a,_consts[91]))
*(*int32)(unsafe.Add(a,_consts[91]))=L-I
N=28166884
O= *(*int32)(unsafe.Add(a,_consts[92]))
*(*int32)(unsafe.Add(a,_consts[92]))=O-1
goto o
}
func Fn23711(m*base.Module,l0 int32,l1 int64,l2 int64)int32{a:=m.M
var z,ch,c,D,ci,d,cj,aN,t,W,E,u,k,F,X,aO int32
var aP,ck,o,aQ,h,Y,Z,cl,cm,cn,aR,aS,aT,co,cp,i int32
var aU,aa,aV,G,aW,ab,H,e,aX,p,aY,cq,cr,cs,ct,cu int32
var aZ,cv,cw,ac,cx,cy,cz,ad,cA,a0,a1,ae,a2,a3,a4,cB int32
var a5,af,a6,a7,ag,ah,ai,a8,cC,cD,a9,ba,l,I,bb,cE int32
var aj,ak,v,al,bc,cF,cG,cH,cI,b,cJ,am,an,cK,bd,J int32
var cL,K,be,bf,L,bg,bh,bi,bj,bk,bl,bm,ao,bn,bo,bp int32
var bq,N,br,ap,O,aq,P,ar,bs,cM,q,as,n,f,bt,cN int32
var bu,j,bv,w,cO,bw,cP,cQ,cR,cS,cT,Q,bx,cU,by,bz int32
var cV,bA,cW,cX,bB,at,cY,cZ,g,au,av,aw,bC,ax,ay,bD int32
var bE,x,R,A,bF,az,bG,c0,c1,c2,c3,bH,c4,c5,bI,c6 int32
var S,bJ,bK,c7,c8,bL,c9,aA,da,db,dc,dd,bM,de,df,dg int32
var bN,dh,di,aB,bO,bP,bQ,dj,aC,r,B,bR,dk,aD,aE,bS int32
var bT,bU,aF,aG,bV,bW,bX,dl,bY,bZ,b0,b1,dm,b2,dn,b3 int32
var C,T,U,b4,b5,do,dp,dq,b6,aH,b7,dr,ds,y,dt,du int32
var aI int32
var dv,b8,aJ,b9,aK,ca,cb,aL,dw,cc,dx,cd,ce,cf,V,dy int64
var aM,cg,s,dz int64
_,_=cr,c1
z=0
ch=m.G0
c=ch-32
m.G0=c
*_i32(a,uint32(c))=z
D= *_i32(a,uint32(l0))
ci= *_i32(a,uint32(D)+4)
d= *_i32(a,uint32(l0)+8)
cj=int32(*_u8(a,uint32(d)+16))
aN=ci+cj*48
t=aN+8
W= *_i32(a,uint32(aN)+16)
E= *_i32(a,uint32(D)+8)
u= *_i32(a,uint32(D))
k= *_i32(a,uint32(l0)+4)
if k!=0{goto q
}
G=z
r:aW=0
if E==aW{ak=z
v=aW
goto g
}
ab=0
H= *_i32(a,uint32(E))
if H<=ab{l=ab
goto c
}
e=ab
s:aX=E+8+e<<4
p= *_i32(a,uint32(aX))
*_i32(a,uint32(c)+12)=15580
*_i32(a,uint32(c)+8)=15581
aY=0
*_i32(a,uint32(c)+4)=aY
cq=1
*_u16(a,uint32(c)+24)=uint16(cq)
if p==aY{goto e
}
cr=Fn23462(m,c+4,p)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct=int32(*_u16(a,uint32(c)+24))
if ct!=0{goto e
}
cu=int32(*_u8(a,uint32(aX)+8))
if cu&2!=0{l=e
goto c
}
aZ=int32(*_u8(a,uint32(p)))
if aZ!=114{goto t
}
ac= *_i32(a,uint32(p)+12)
cx=int32(*_u8(a,uint32(ac)))
if cx!=168{l=e
goto c
}
cy= *_i32(a,uint32(ac)+28)
cz= *_i32(a,uint32(t)+16)
if cy!=cz{l=e
goto c
}
ad=int32(*_i16(a,uint32(ac)+32))
*_u16(a,uint32(p)+32)=uint16(ad)
if ad<0{goto e
}
cA= *_i32(a,uint32(W)+4)
a0=cA+ad&65535*12
a1=int32(*_u16(a,uint32(a0)+10))
if a1&512!=0{goto u
}
af=0
v:a6= *_i32(a,uint32(p)+8)
if a6==0{l=e
goto c
}
if af!=0{goto w
}
a7=24563632
x:ag=a6
ah=a7
y:ai=int32(*_u8(a,uint32(ag)))
a8=int32(*_u8(a,uint32(ah)))
if ai==a8{goto z
}
cC=int32(*_u8(a,uint32(ai)+uint32(_consts[93])))
cD=int32(*_u8(a,uint32(a8)+uint32(_consts[93])))
if cC!=cD{l=e
goto c
}
A:a9=1
ag=ag+a9
ah=ah+a9
goto y
q:F=k
X=z
B:aO= *_i32(a,uint32(F)+12)
if 0<aO{goto C
}
aa=X
D:aV= *_i32(a,uint32(F)+4)
if aV!=0{F=aV
X=aa
goto B
}
G=aa
goto r
C:aP= *_i32(a,uint32(t)+16)
ck= *_i32(a,uint32(F)+24)
o=ck
aQ=aO
h=X
E:Y=o+10
Z=int32(*_u16(a,uint32(Y)))
cl=Z&65471
*_u16(a,uint32(Y))=uint16(cl)
cm= *_i32(a,uint32(o+20))
if cm!=aP{i=h
goto d
}
dv= *_i64(a,uint32(o+32))
if dv&l2!=0{i=h
goto d
}
cn=int32(*_u16(a,uint32(o+12)))
if cn&63487==0{i=h
goto d
}
if Z&128!=0{i=h
goto d
}
aR=int32(*_u8(a,uint32(t)+12))
if aR&88==0{goto i
}
aS= *_i32(a,uint32(o))
aT= *_i32(a,uint32(aS)+4)
if aT&3==0{i=h
goto d
}
co= *_i32(a,uint32(aS)+36)
if co!=aP{i=h
goto d
}
if aR&24==0{goto i
}
if aT&2!=0{i=h
goto d
}
i:cp=Z|64
*_u16(a,uint32(Y))=uint16(cp)
i=h+1
d:aU=aQ-1
if aU!=0{o=o+48
aQ=aU
h=i
goto E
}
aa=i
goto D
g:al=G*24+v<<3+92
b8=base.I64_extend_i32_u(al)
bc= *_i32(a,uint32(u))
if bc!=0{goto F
}
cH=Fn22859(m,b8)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
b=cH
G:if b==0{goto H
}
if al!=0{goto I
}
J:aJ= *_i64(a,uint32(t)+24)
*_i64(a,uint32(b)+64)=aJ
am=b+G<<2+92
*_i32(a,uint32(b)+4)=am
an=am+G*12
*_i32(a,uint32(b)+12)=an
*_i32(a,uint32(b)+16)=an+v<<3
cK=int32(*_u8(a,uint32(W)+28))
if cK&128==0{goto j
}
bd=W+8
K:J= *_i32(a,uint32(bd))
cL=int32(*_u16(a,uint32(J)+55))
if cL&3!=2{bd=J+20
goto K
}
K=int32(*_u16(a,uint32(J)+50))
if K==0{goto j
}
be= *_i32(a,uint32(J)+4)
bf=0
if K!=1{goto L
}
ca=aJ
bn=bf
M:bo=63
bp=int32(*_i16(a,uint32(be+bn<<1)))
if bo<=bp{goto N
}
bq=bp
O:cb=int64(1)<<(uint(base.I64_extend_i32_u(bq))%64)|ca
P: *_i64(a,uint32(b)+64)=cb
j:N=0
*_i32(a,uint32(b)+84)=N
*_i32(a,uint32(b)+80)=ak
*_i32(a,uint32(b)+76)=u
*_i32(a,uint32(b)+72)=k
if k==N{goto Q
}
ap=0
O=ap
aq=ap
P=k
ar=ap
R:bs= *_i32(a,uint32(P)+12)
if 0<bs{goto S
}
bC=O
ax=aq
ay=ar
T:bD= *_i32(a,uint32(P)+4)
if bD!=0{O=bC
aq=ax
P=bD
ar=ay
goto R
}
bE=ax
x=ay
U: *_i32(a,uint32(b))=bE
if 0<v{goto V
}
bK=N
W: *_i32(a,uint32(b)+8)=bK
c7=int32(*_u8(a,uint32(d)+28))
c8=c7&254
*_u8(a,uint32(d)+28)=uint8(c8)
bL=0
*_u16(a,uint32(d)+44)=uint16(bL)
*_i32(a,uint32(d)+40)=1024
*_u16(a,uint32(d)+18)=uint16(bL)
c9= *_i32(a,uint32(u))
aA= *_i32(a,uint32(b))
da=Fn23741(m,c9,d,aA)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da!=0{goto X
}
bM=x&65535
de=Fn23756(m,l0,l1,-1,0,b,bM,c+4,c)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *_i32(a,uint32(c))
if dg!=0{goto Y
}
aB=de
Z:if aB!=0{y=aB
goto f
}
bO= *_i32(a,uint32(c)+4)
aL=l1^ -1
dw= *_i64(a,uint32(d))
cc=aL&dw
if cc==0{goto aa
}
ab:if bO!=0{goto ac
}
aC=0
ce=0
ad:cf=0
r=aC
B=aC
ae:if aA<=0{goto k
}
bR= *_i32(a,uint32(k)+12)
dk= *_i32(a,uint32(b)+4)
V= -1
aD=0
af:aE= *_i32(a,uint32(dk+aD*12)+8)
if bR<=aE{goto ag
}
bW=k
bX=aE
ah:dl= *_i32(a,uint32(bW)+24)
dy= *_i64(a,uint32(dl+bX*48)+32)
aM=dy&aL
if uint64(aM)<uint64(V){goto ai
}
cg=V
aj:if uint64(cf)<uint64(aM){goto ak
}
s=V
al:bY=aD+1
if bY!=aA{V=s
aD=bY
goto af
}
if s== -1{goto k
}
bZ=0
if s==cc{C=bZ
T=r
U=B
goto h
}
if s==ce{C=bZ
T=r
U=B
goto h
}
b0=0
b1=Fn23756(m,l0,l1,l1|s,b0,b,x&65535,c+4,b0)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dz= *_i64(a,uint32(d))
if dz!=l1{C=b1
T=r
U=B
goto h
}
b2=1
dn= *_i32(a,uint32(c)+4)
if dn!=0{goto am
}
b3=b2
an:C=b1
T=b3
U=b2
h:if C==0{cf=s
r=T
B=U
goto ae
}
y=C
f:dt= *_i32(a,uint32(u))
Fn23755(m,dt,b)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
aI=y
l:m.G0=c+32
return aI
m:I=int32(*_u16(a,uint32(D)+40))
bb=int32(uint32(I)>>9)&1
if I&128==0{goto n
}
cE=int32(*_i16(a,uint32(t)+13))
if cE<0{goto n
}
aj=bb|2
o:ak=aj
v=H
goto g
c:if l!=H{ak=z
v=0
goto g
}
goto m
e:ba=e+1
if ba!=H{e=ba
goto s
}
goto m
a:return 0
t:if aZ!=168{l=e
goto c
}
cv= *_i32(a,uint32(p)+28)
cw= *_i32(a,uint32(t)+16)
if cv==cw{goto e
}
l=e
goto c
u:ae= *_i32(a,uint32(a0))
a2=Fn37997(m,ae)
a=m.M
a3=a2+ae
if a1&4!=0{goto ao
}
a5=a3
ap:af=a5+1
goto v
ao:a4=1
cB=Fn37997(m,a3+a4)
a=m.M
a5=cB+ae+a2+a4
goto ap
w:a7=af
goto x
z:if ai!=0{goto A
}
goto e
n:if I&64!=0{aj=bb^1
goto o
}
aj=I<<23>>31&3
goto o
F:cF=Fn22872(m,bc,b8)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
b=cF
goto G
H:Fn22913(m,u,8402340,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
aI=7
goto l
I:base.MemoryFill(m,b,int32(0),al)
goto J
L:b9=aJ
L=be
bg=bf
aq:bh=63
bi=int32(*_i16(a,uint32(L+2)))
if bh<=bi{goto ar
}
bj=bi
as:bk=63
bl=int32(*_i16(a,uint32(L)))
if bk<=bl{goto at
}
bm=bl
au:aK=int64(1)<<(uint(base.I64_extend_i32_u(bj))%64)|(int64(1)<<(uint(base.I64_extend_i32_u(bm))%64)|b9)
ao=bg+2
if K&65534!=ao{b9=aK
L=L+4
bg=ao
goto aq
}
if K&1==0{cb=aK
goto P
}
ca=aK
bn=ao
goto M
ar:bj=bh
goto as
at:bm=bk
goto au
N:bq=bo
goto O
Q:br=0
bE=br
x=br
goto U
S:cM= *_i32(a,uint32(P)+24)
q=cM
as=O
n=aq
f=ar
av:bt=int32(*_u16(a,uint32(q+10)))
if bt&64!=0{goto aw
}
au=n
av=f
ax:aw=as+1
if aw<bs+O{q=q+48
as=aw
n=au
f=av
goto av
}
bC=aw
ax=au
ay=av
goto T
aw:cN= *_i32(a,uint32(q+24))
bu=12
j=am+n*bu
*_i32(a,uint32(j)+8)=as
*_i32(a,uint32(j))=cN
bv=int32(*_u16(a,uint32(q+bu)))
w=bv&16383
if w==1{goto ay
}
if w==64{goto az
}
if w&384!=0{goto aA
}
*_u8(a,uint32(j)+4)=uint8(bv)
if w&60==0{g=f
goto b
}
cT= *_i32(a,uint32(q))
Q= *_i32(a,uint32(cT)+16)
bx=int32(*_u8(a,uint32(Q)))
if bx==176{goto aB
}
by=bx
aC:bz=by&255
if bz!=177{goto aD
}
bA=Q
aE:cW= *_i32(a,uint32(bA)+20)
cX= *_i32(a,uint32(cW))
if cX<2{g=f
goto b
}
if n<16{goto aF
}
bB=0
aG:at=bB|f
switch w-4{case 0:goto aH
default:g=at
case 12:goto aI
}
b:au=n+1
av=g
goto ax
ay:if 0<=base.I32_extend16_s(bt){goto aJ
}
aK:cP=2
*_u8(a,uint32(j)+4)=uint8(cP)
g=f
goto b
aJ:cO= *_i32(a,uint32(b)+84)
if n<32{goto aL
}
bw=0
aM: *_i32(a,uint32(b)+84)=cO|bw
goto aK
aL:bw=int32(1)<<(uint(n)%32)
goto aM
az:cQ=int32(*_u8(a,uint32(q+15)))
*_u8(a,uint32(j)+4)=uint8(cQ)
g=f
goto b
aA:if w!=256{cS=72
*_u8(a,uint32(j)+4)=uint8(cS)
g=f
goto b
}
cR=71
*_u8(a,uint32(j)+4)=uint8(cR)
g=f
goto b
aB:cU=int32(*_u8(a,uint32(Q)+2))
by=cU
goto aC
aD:if bz!=139{g=f
goto b
}
cV= *_i32(a,uint32(Q)+20)
bA=cV
goto aE
aF:bB=int32(1)<<(uint(n)%32)
goto aG
aH:cZ=32
*_u8(a,uint32(j)+4)=uint8(cZ)
g=at
goto b
aI:cY=8
*_u8(a,uint32(j)+4)=uint8(cY)
g=at
goto b
V:R=E+16
A=N
bF=v
aN:az= *_i32(a,uint32(R-8))
*_i32(a,uint32(c)+12)=15580
*_i32(a,uint32(c)+8)=15581
bG=0
*_i32(a,uint32(c)+4)=bG
c0=1
*_u16(a,uint32(c)+24)=uint16(c0)
if az==bG{S=A
goto p
}
c1=Fn23462(m,c+4,az)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c3=int32(*_u16(a,uint32(c)+24))
if c3!=0{S=A
goto p
}
bH=an+A<<3
c4=int32(*_i16(a,uint32(az)+32))
*_i32(a,uint32(bH))=c4
c5=int32(*_u8(a,uint32(R)))
bI=1
c6=c5&bI
*_u8(a,uint32(bH)+4)=uint8(c6)
S=A+bI
p:bJ=bF-1
if bJ!=0{R=R+16
A=S
bF=bJ
goto aN
}
bK=S
goto W
X:dc= *_i32(a,uint32(u))
Fn23755(m,dc,b)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
aI=7
goto l
Y:bN=0
dh=Fn23756(m,l0,l1,-1,bN,b,bM,c+4,bN)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
aB=dh
goto Z
aa:bP=0
if bO==bP{y=bP
goto f
}
goto ab
ac:bQ=Fn23756(m,l0,l1,-1,1,b,x&65535,c+4,0)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if bQ!=0{y=bQ
goto f
}
dx= *_i64(a,uint32(d))
cd=dx&aL
aC=base.B2i32(cd==0)
ce=cd
goto ad
aO:b4=0
if B==b4{goto aP
}
aH=b4
b7=r
aQ:if aH|b7!=0{y=aH
goto f
}
dr=Fn23756(m,l0,l1,l1,1,b,x&65535,c+4,0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
y=dr
goto f
k:goto aO
ag:bS=k
bT=aE
bU=bR
aR:aF=bT-bU
aG= *_i32(a,uint32(bS)+4)
bV= *_i32(a,uint32(aG)+12)
if bV<=aF{bS=aG
bT=aF
bU=bV
goto aR
}
bW=aG
bX=aF
goto ah
ai:cg=aM
goto aj
ak:s=cg
goto al
am:b3=r
goto an
aP:b5=0
do=Fn23756(m,l0,l1,l1,b5,b,x&65535,c+4,b5)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(c)+4)
if dq!=0{goto aS
}
b6=1
aT:aH=do
b7=b6
goto aQ
aS:b6=r
goto aT
}
func Fn24018(m*base.Module,l0 int32,l1 int32){a:=m.M
var h8,h9,eL,ia,ib,R,ic,ce,eM,bd,eN,cf,b,T,id,ie int32
var ig,ay,az,cg,be,ih,ch,ci,ii,ij,eO,eP,U,cj,bf,eQ int32
var ik,eR,eS,il,im,in,eT,bg,eU,eV,ck,cl,eW,io,cm,eX int32
var cn,C,ip,iq,ir,is,it,iu,iv,iw,eY,co,eZ,c,V,ix int32
var iy,iz,aA,aB,cp,bh,iA,cq,cr,iB,iC,e0,e1,W,cs,bi int32
var e2,iD,e3,e4,iE,iF,iG,e5,bj,e6,e7,ct,cu,e8,iH,cv int32
var e9,cw,D,iI,iJ,iK,iL,iM,iN,iO,iP,fa,cx,fb,d,fc int32
var iQ,iR,iS,aC,aD,cy,bk,iT,cz,cA,iU,iV,fd,fe,X,cB int32
var bl,ff,iW,fg,fh,iX,iY,iZ,fi,bm,fj,fk,cC,cD,fl,i0 int32
var cE,fm,cF,E,i1,i2,i3,i4,i5,i6,i7,i8,fn,cG,cH,cI int32
var fo,i9,aE,Y,bn,cJ,aF,Z,cK,fp,ja,jb,fq,jc,fr,cL int32
var e,jd,je,jf,aG,aH,cM,bo,jg,cN,cO,jh,ji,fs,ft,aa int32
var cP,bp,fu,jj,fv,fw,jk,jl,jm,fx,bq,fy,fz,cQ,cR,fA int32
var jn,cS,fB,cT,F,jo,jp,jq,jr,js,jt,ju,jv,fC,cU,fD int32
var cV,br,ab,bs,ac,fE,jw,jx,fF,jy,fG,cW,f,jz,jA,jB int32
var aI,aJ,cX,bt,jC,cY,cZ,jD,jE,fH,fI,ad,c0,bu,fJ,jF int32
var fK,fL,jG,jH,jI,fM,bv,fN,fO,c1,c2,fP,jJ,c3,fQ,c4 int32
var G,jK,jL,jM,jN,jO,jP,jQ,jR,fR,c5,c6,c7,c8,jS,aK int32
var ae,bw,c9,jT,H,af,da,fS,jU,jV,fT,jW,fU,db,g,jX int32
var jY,jZ,aL,aM,dc,bx,j0,dd,de,j1,j2,fV,fW,ag,df,by int32
var fX,j3,fY,fZ,j4,j5,j6,f0,bz,f1,f2,dg,dh,f3,j7,di int32
var f4,dj,I,j8,j9,ka,kb,kc,kd,ke,kf,f5,dk,f6,bA,bB int32
var ah,bC,ai,f7,kg,kh,f8,ki,f9,dl,h,kj,kk,kl,aN,aO int32
var dm,bD,km,dn,do,kn,ko,ga,gb,aj,dp,bE,gc,kp,gd,ge int32
var kq,kr,ks,gf,bF,gg,gh,dq,dr,gi,kt,ds,gj,dt,J,ku int32
var kv,kw,kx,ky,kz,kA,kB,gk,du,gl,dv,bG,ak,bH,al,gm int32
var kC,kD,gn,kE,gp,dw,i,kF,kG,kH,aP,aQ,dx,bI,kI,dy int32
var dz,kJ,kK,gq,gr,am,dA,bJ,gs,kL,gt,gu,kM,kN,kO,gv int32
var bK,gw,gx,dB,dC,gy,kP,dD,gz,dE,K,kQ,kR,kS,kT,kU int32
var kV,kW,kX,gA,dF,an,S,aR,dG,gB,kY,kZ,gC,k0,gD,dH int32
var j,gE,k1,k2,k3,aS,aT,dI,bL,k4,dJ,dK,k5,k6,gF,gG int32
var ao,dL,bM,gH,k7,gI,gJ,k8,k9,la,gK,bN,gL,gM,dM,dN int32
var gN,lb,dO,gO,dP,L,lc,ld,le,lf,lg,lh,li,lj,gP,dQ int32
var gQ,bO,bP,ap,bQ,gR,lk,ll,gS,lm,gT,dR,k,gU,ln,lo int32
var lp,aU,aV,dS,bR,lq,dT,dU,lr,ls,gV,gW,aq,dV,bS,gX int32
var lt,gY,gZ,lu,lv,lw,g0,bT,g1,g2,dW,dX,g3,lx,dY,g4 int32
var dZ,N,ly,lz,lA,lB,lC,lD,lE,lF,g5,d0,g6,bU,bV,ar int32
var bW,as,g7,lG,lH,g8,lI,g9,d1,l,lJ,lK,lL,aW,aX,d2 int32
var bX,lM,d3,d4,lN,lO,ha,hb,at,d5,bY,hc,lP,hd,he,lQ int32
var lR,lS,hf,bZ,hg,hh,d6,d7,hi,lT,d8,hj,d9,O,lU,lV int32
var lW,lX,lY,lZ,l2,l3,hk,ea,hl,b0,b1,au,b2,hm,l4,l5 int32
var hn,l6,ho,eb,n,hp,l7,l8,l9,aY,aZ,ec,b3,ma,ed,ee int32
var mb,mc,hq,hr,av,ef,b4,hs,md,ht,hu,me,mf,mg,hv,b5 int32
var hw,hx,eg,eh,hy,mh,ei,hz,ej,P,mi,mj,mk,ml,mm,mn int32
var mo,mp,hA,ek,hB,el,b6,aw,b7,hC,mq,mr,hD,ms,hE,em int32
var o,hF,mt,mu,mv,a0,a1,en,b8,mw,eo,ep,mx,my,hG,hH int32
var ax,eq,b9,hI,mz,hJ,hK,mA,mB,mC,hL,ca,hM,hN,er,es int32
var hO,mD,et,hP,eu,Q,mE,mF,mG,mH,mI,mJ,mK,mL,hQ,ev int32
var cb,cc,cd,hR,mM,ew,hS,ex,hT,mN,hU,a2,mO,mP,mQ,mR int32
var mS,mT,mU,mV,mW,mX,mY int32
var mZ,u,ey,hV,v,ez,hW,p,eA,hX,a3,w,eB,hY,a4,x int64
var eC,hZ,a5,y,eD,h0,a6,z,eE,h1,a7,A,eF,h2,m0,q int64
var a8,eG,h3,r,a9,eH,h4,ba,B,eI,h5,s,bb,eJ,h6,t int64
var bc,eK,h7 int64
_,_=mT,mV
h8= *_i32(a,uint32(l0)+44)
if h8!=0{goto b
}
h9= *_i32(a,uint32(l0))
eL= *_i32(a,uint32(h9)+116)
ia=Fn22857(m)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
if ia==0{goto A
}
B: *_i32(a,uint32(l0)+44)=7
ce=0
cH=ce
cI=ce
fo=ce
C:i9= *_i32(a,uint32(l1)+28)
if 0<i9{goto D
}
hU=cH
a2=cI
E:Fn24056(m,l0,10,a2,hU)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
if a2==0{goto b
}
mP= *(*int32)(unsafe.Add(a,_consts[88]))
if mP!=0{goto F
}
G:mX= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[mX].(func(*base.Module,int32))(m,a2)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
b:return
H:eM=0
if eM<eL{goto I
}
bd=eM
J:eN=8
*_i32(a,uint32(R))=int32(uint32((bd^base.I32_rotr(bd,int32(16)))&-16711936)>>(uint(eN)%32))^base.I32_rotr(bd,eN)
mZ= *_i64(a,uint32(l1)+16)
if mZ==0{goto K
}
*_i32(a,uint32(R)+4)=16777471
cf=8
L:b=cf+R
T= *_i32(a,uint32(l1)+28)
if uint32(T)<=127{goto M
}
if uint32(T)<=16383{goto N
}
u=base.I64_extend_i32_s(T)
if uint64(u)<=72057594037927935{goto O
}
*_u8(a,uint32(b)+8)=uint8(u)
cn=base.I32_wrap_i64(u)
C=128
ip=int32(uint32(cn)>>8)|C
*_u8(a,uint32(b)+7)=uint8(ip)
iq=int32(uint32(cn)>>15)|C
*_u8(a,uint32(b)+6)=uint8(iq)
ir=int32(uint32(cn)>>22)|C
*_u8(a,uint32(b)+5)=uint8(ir)
is=base.I32_wrap_i64(int64(uint64(u)>>29))|C
*_u8(a,uint32(b)+4)=uint8(is)
it=base.I32_wrap_i64(int64(uint64(u)>>36))|C
*_u8(a,uint32(b)+3)=uint8(it)
iu=base.I32_wrap_i64(int64(uint64(u)>>43))|C
*_u8(a,uint32(b)+2)=uint8(iu)
iv=base.I32_wrap_i64(int64(uint64(u)>>50))|C
*_u8(a,uint32(b)+1)=uint8(iv)
iw=base.I32_wrap_i64(int64(uint64(u)>>57))|C
*_u8(a,uint32(b))=uint8(iw)
eY=9
P:co=eY
c:eZ=co+cf
c=R+eZ
V= *_i32(a,uint32(l1)+24)
if uint32(V)<=127{goto Q
}
if uint32(V)<=16383{goto R
}
v=base.I64_extend_i32_s(V)
if uint64(v)<=72057594037927935{goto S
}
*_u8(a,uint32(c)+8)=uint8(v)
cw=base.I32_wrap_i64(v)
D=128
iI=int32(uint32(cw)>>8)|D
*_u8(a,uint32(c)+7)=uint8(iI)
iJ=int32(uint32(cw)>>15)|D
*_u8(a,uint32(c)+6)=uint8(iJ)
iK=int32(uint32(cw)>>22)|D
*_u8(a,uint32(c)+5)=uint8(iK)
iL=base.I32_wrap_i64(int64(uint64(v)>>29))|D
*_u8(a,uint32(c)+4)=uint8(iL)
iM=base.I32_wrap_i64(int64(uint64(v)>>36))|D
*_u8(a,uint32(c)+3)=uint8(iM)
iN=base.I32_wrap_i64(int64(uint64(v)>>43))|D
*_u8(a,uint32(c)+2)=uint8(iN)
iO=base.I32_wrap_i64(int64(uint64(v)>>50))|D
*_u8(a,uint32(c)+1)=uint8(iO)
iP=base.I32_wrap_i64(int64(uint64(v)>>57))|D
*_u8(a,uint32(c))=uint8(iP)
fa=9
T:cx=fa
d:fb=cx+eZ
d=R+fb
p= *_i64(a,uint32(l1)+8)
if uint64(p)<=127{goto U
}
if uint64(p)<=16383{goto V
}
if uint64(p)<=72057594037927935{goto W
}
*_u8(a,uint32(d)+8)=uint8(p)
cF=base.I32_wrap_i64(p)
E=128
i1=int32(uint32(cF)>>8)|E
*_u8(a,uint32(d)+7)=uint8(i1)
i2=int32(uint32(cF)>>15)|E
*_u8(a,uint32(d)+6)=uint8(i2)
i3=int32(uint32(cF)>>22)|E
*_u8(a,uint32(d)+5)=uint8(i3)
i4=base.I32_wrap_i64(int64(uint64(p)>>29))|E
*_u8(a,uint32(d)+4)=uint8(i4)
i5=base.I32_wrap_i64(int64(uint64(p)>>36))|E
*_u8(a,uint32(d)+3)=uint8(i5)
i6=base.I32_wrap_i64(int64(uint64(p)>>43))|E
*_u8(a,uint32(d)+2)=uint8(i6)
i7=base.I32_wrap_i64(int64(uint64(p)>>50))|E
*_u8(a,uint32(d)+1)=uint8(i7)
i8=base.I32_wrap_i64(int64(uint64(p)>>57))|E
*_u8(a,uint32(d))=uint8(i8)
fn=9
X:cG=fn
e:cH=cG+fb
cI=R
fo=64
goto C
a:return
A:R=Fn22861(m,0,64)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
if R!=0{goto H
}
goto B
I:bd=eL
goto J
K:cf=4
goto L
M: *_u8(a,uint32(b))=uint8(T)
co=1
goto c
N:id=T&127
*_u8(a,uint32(b)+1)=uint8(id)
ie=int32(uint32(T)>>7)|128
*_u8(a,uint32(b))=uint8(ie)
co=2
goto c
O:ig=m.G0
ay=ig-16
ey=u
az=1
cg=ay+3
be=0
Y:ih=base.I32_wrap_i64(ey)|128
*_u8(a,uint32(be+(ay+6)))=uint8(ih)
ch=1
ci=be+ch
hV=int64(uint64(ey)>>7)
if hV!=0{ey=hV
az=az+ch
cg=cg+ch
be=ci
goto Y
}
ii=int32(*_u8(a,uint32(ay)+6))
ij=ii&127
*_u8(a,uint32(ay)+6)=uint8(ij)
eO=az&3
eP=0
if 4<=uint32(az){goto Z
}
eU=be
eV=eP
aa:ck=b+eV
cl=ay+6+eU
eW=eO
ab:io=int32(*_u8(a,uint32(cl)))
*_u8(a,uint32(ck))=uint8(io)
cm=1
eX=eW-cm
if eX!=0{ck=ck+cm
cl=cl-cm
eW=eX
goto ab
}
ac:eY=ci
goto P
Z:U=cg
cj=eP
ad:bf=b+cj
eQ=3
ik=int32(*_u8(a,uint32(U+eQ)))
*_u8(a,uint32(bf))=uint8(ik)
eR=1
eS=2
il=int32(*_u8(a,uint32(U+eS)))
*_u8(a,uint32(bf+eR))=uint8(il)
im=int32(*_u8(a,uint32(U+eR)))
*_u8(a,uint32(bf+eS))=uint8(im)
in=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(bf+eQ))=uint8(in)
eT=4
bg=cj+eT
if az&-4!=bg{U=U-eT
cj=bg
goto ad
}
if eO==0{goto ac
}
eU=bg^ -1+ci
eV=bg
goto aa
Q: *_u8(a,uint32(c))=uint8(V)
cx=1
goto d
R:ix=V&127
*_u8(a,uint32(c)+1)=uint8(ix)
iy=int32(uint32(V)>>7)|128
*_u8(a,uint32(c))=uint8(iy)
cx=2
goto d
S:iz=m.G0
aA=iz-16
ez=v
aB=1
cp=aA+3
bh=0
ae:iA=base.I32_wrap_i64(ez)|128
*_u8(a,uint32(bh+(aA+6)))=uint8(iA)
cq=1
cr=bh+cq
hW=int64(uint64(ez)>>7)
if hW!=0{ez=hW
aB=aB+cq
cp=cp+cq
bh=cr
goto ae
}
iB=int32(*_u8(a,uint32(aA)+6))
iC=iB&127
*_u8(a,uint32(aA)+6)=uint8(iC)
e0=aB&3
e1=0
if 4<=uint32(aB){goto af
}
e6=bh
e7=e1
ag:ct=c+e7
cu=aA+6+e6
e8=e0
ah:iH=int32(*_u8(a,uint32(cu)))
*_u8(a,uint32(ct))=uint8(iH)
cv=1
e9=e8-cv
if e9!=0{ct=ct+cv
cu=cu-cv
e8=e9
goto ah
}
ai:fa=cr
goto T
af:W=cp
cs=e1
aj:bi=c+cs
e2=3
iD=int32(*_u8(a,uint32(W+e2)))
*_u8(a,uint32(bi))=uint8(iD)
e3=1
e4=2
iE=int32(*_u8(a,uint32(W+e4)))
*_u8(a,uint32(bi+e3))=uint8(iE)
iF=int32(*_u8(a,uint32(W+e3)))
*_u8(a,uint32(bi+e4))=uint8(iF)
iG=int32(*_u8(a,uint32(W)))
*_u8(a,uint32(bi+e2))=uint8(iG)
e5=4
bj=cs+e5
if aB&-4!=bj{W=W-e5
cs=bj
goto aj
}
if e0==0{goto ai
}
e6=bj^ -1+cr
e7=bj
goto ag
U: *_u8(a,uint32(d))=uint8(p)
cG=1
goto e
V:fc=base.I32_wrap_i64(p)
iQ=fc&127
*_u8(a,uint32(d)+1)=uint8(iQ)
iR=int32(uint32(fc)>>7)|128
*_u8(a,uint32(d))=uint8(iR)
cG=2
goto e
W:iS=m.G0
aC=iS-16
eA=p
aD=1
cy=aC+3
bk=0
ak:iT=base.I32_wrap_i64(eA)|128
*_u8(a,uint32(bk+(aC+6)))=uint8(iT)
cz=1
cA=bk+cz
hX=int64(uint64(eA)>>7)
if hX!=0{eA=hX
aD=aD+cz
cy=cy+cz
bk=cA
goto ak
}
iU=int32(*_u8(a,uint32(aC)+6))
iV=iU&127
*_u8(a,uint32(aC)+6)=uint8(iV)
fd=aD&3
fe=0
if 4<=uint32(aD){goto al
}
fj=bk
fk=fe
am:cC=d+fk
cD=aC+6+fj
fl=fd
an:i0=int32(*_u8(a,uint32(cD)))
*_u8(a,uint32(cC))=uint8(i0)
cE=1
fm=fl-cE
if fm!=0{cC=cC+cE
cD=cD-cE
fl=fm
goto an
}
ao:fn=cA
goto X
al:X=cy
cB=fe
ap:bl=d+cB
ff=3
iW=int32(*_u8(a,uint32(X+ff)))
*_u8(a,uint32(bl))=uint8(iW)
fg=1
fh=2
iX=int32(*_u8(a,uint32(X+fh)))
*_u8(a,uint32(bl+fg))=uint8(iX)
iY=int32(*_u8(a,uint32(X+fg)))
*_u8(a,uint32(bl+fh))=uint8(iY)
iZ=int32(*_u8(a,uint32(X)))
*_u8(a,uint32(bl+ff))=uint8(iZ)
fi=4
bm=cB+fi
if aD&-4!=bm{X=X-fi
cB=bm
goto ap
}
if fd==0{goto ao
}
fj=bm^ -1+cA
fk=bm
goto am
D:aE=cH
Y=fo
bn=cI
cJ=0
aq:aF=l1+32+cJ*12
Z= *_i32(a,uint32(aF))
cK=aE+9
if uint32(Y)<uint32(cK){goto ar
}
fr=Y
cL=bn
as:e=aE+cL
if uint32(Z)<=127{goto at
}
if uint32(Z)<=16383{goto au
}
w=base.I64_extend_i32_s(Z)
if uint64(w)<=72057594037927935{goto av
}
*_u8(a,uint32(e)+8)=uint8(w)
cT=base.I32_wrap_i64(w)
F=128
jo=int32(uint32(cT)>>8)|F
*_u8(a,uint32(e)+7)=uint8(jo)
jp=int32(uint32(cT)>>15)|F
*_u8(a,uint32(e)+6)=uint8(jp)
jq=int32(uint32(cT)>>22)|F
*_u8(a,uint32(e)+5)=uint8(jq)
jr=base.I32_wrap_i64(int64(uint64(w)>>29))|F
*_u8(a,uint32(e)+4)=uint8(jr)
js=base.I32_wrap_i64(int64(uint64(w)>>36))|F
*_u8(a,uint32(e)+3)=uint8(js)
jt=base.I32_wrap_i64(int64(uint64(w)>>43))|F
*_u8(a,uint32(e)+2)=uint8(jt)
ju=base.I32_wrap_i64(int64(uint64(w)>>50))|F
*_u8(a,uint32(e)+1)=uint8(ju)
jv=base.I32_wrap_i64(int64(uint64(w)>>57))|F
*_u8(a,uint32(e))=uint8(jv)
fC=9
aw:cU=fC
f:fD=cU+aE
cV=fD+9
br=fD
ab=fr
bs=cL
ax:ac= *_i32(a,uint32(aF)+4)
if uint32(ab)<uint32(cV){goto ay
}
fG=ab
cW=bs
az:f=br+cW
if uint32(ac)<=127{goto aA
}
if uint32(ac)<=16383{goto aB
}
x=base.I64_extend_i32_s(ac)
if uint64(x)<=72057594037927935{goto aC
}
*_u8(a,uint32(f)+8)=uint8(x)
c4=base.I32_wrap_i64(x)
G=128
jK=int32(uint32(c4)>>8)|G
*_u8(a,uint32(f)+7)=uint8(jK)
jL=int32(uint32(c4)>>15)|G
*_u8(a,uint32(f)+6)=uint8(jL)
jM=int32(uint32(c4)>>22)|G
*_u8(a,uint32(f)+5)=uint8(jM)
jN=base.I32_wrap_i64(int64(uint64(x)>>29))|G
*_u8(a,uint32(f)+4)=uint8(jN)
jO=base.I32_wrap_i64(int64(uint64(x)>>36))|G
*_u8(a,uint32(f)+3)=uint8(jO)
jP=base.I32_wrap_i64(int64(uint64(x)>>43))|G
*_u8(a,uint32(f)+2)=uint8(jP)
jQ=base.I32_wrap_i64(int64(uint64(x)>>50))|G
*_u8(a,uint32(f)+1)=uint8(jQ)
jR=base.I32_wrap_i64(int64(uint64(x)>>57))|G
*_u8(a,uint32(f))=uint8(jR)
fR=9
aD:c5=fR
g:c6=c5+br
c7=fG
c8=cW
aE:jS= *_i32(a,uint32(aF)+4)
if 0<jS{goto aF
}
ew=c6
hS=c7
ex=c8
aG:hT=cJ+1
mN= *_i32(a,uint32(l1)+28)
if hT<mN{aE=ew
Y=hS
bn=ex
cJ=hT
goto aq
}
hU=ew
a2=ex
goto E
h: *_i32(a,uint32(l0)+44)=7
cV=cK
br=aE
ab=Y
bs=bn
goto ax
ar:if Y!=0{goto aH
}
fp=64
aI:a3=base.I64_extend_i32_s(fp)
aJ:if uint64(a3)<uint64(base.I64_extend_i32_u(cK)){a3=a3<<1
goto aJ
}
ja=Fn22857(m)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
if ja!=0{goto h
}
fq=Fn22861(m,bn,a3)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
if fq==0{goto h
}
fr=base.I32_wrap_i64(a3)
cL=fq
goto as
aH:fp=Y
goto aI
at: *_u8(a,uint32(e))=uint8(Z)
cU=1
goto f
au:jd=Z&127
*_u8(a,uint32(e)+1)=uint8(jd)
je=int32(uint32(Z)>>7)|128
*_u8(a,uint32(e))=uint8(je)
cU=2
goto f
av:jf=m.G0
aG=jf-16
eB=w
aH=1
cM=aG+3
bo=0
aK:jg=base.I32_wrap_i64(eB)|128
*_u8(a,uint32(bo+(aG+6)))=uint8(jg)
cN=1
cO=bo+cN
hY=int64(uint64(eB)>>7)
if hY!=0{eB=hY
aH=aH+cN
cM=cM+cN
bo=cO
goto aK
}
jh=int32(*_u8(a,uint32(aG)+6))
ji=jh&127
*_u8(a,uint32(aG)+6)=uint8(ji)
fs=aH&3
ft=0
if 4<=uint32(aH){goto aL
}
fy=bo
fz=ft
aM:cQ=e+fz
cR=aG+6+fy
fA=fs
aN:jn=int32(*_u8(a,uint32(cR)))
*_u8(a,uint32(cQ))=uint8(jn)
cS=1
fB=fA-cS
if fB!=0{cQ=cQ+cS
cR=cR-cS
fA=fB
goto aN
}
aO:fC=cO
goto aw
aL:aa=cM
cP=ft
aP:bp=e+cP
fu=3
jj=int32(*_u8(a,uint32(aa+fu)))
*_u8(a,uint32(bp))=uint8(jj)
fv=1
fw=2
jk=int32(*_u8(a,uint32(aa+fw)))
*_u8(a,uint32(bp+fv))=uint8(jk)
jl=int32(*_u8(a,uint32(aa+fv)))
*_u8(a,uint32(bp+fw))=uint8(jl)
jm=int32(*_u8(a,uint32(aa)))
*_u8(a,uint32(bp+fu))=uint8(jm)
fx=4
bq=cP+fx
if aH&-4!=bq{aa=aa-fx
cP=bq
goto aP
}
if fs==0{goto aO
}
fy=bq^ -1+cO
fz=bq
goto aM
i: *_i32(a,uint32(l0)+44)=7
c6=br
c7=ab
c8=bs
goto aE
ay:if ab!=0{goto aQ
}
fE=64
aR:a4=base.I64_extend_i32_s(fE)
aS:if uint64(a4)<uint64(base.I64_extend_i32_u(cV)){a4=a4<<1
goto aS
}
jw=Fn22857(m)
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
if jw!=0{goto i
}
fF=Fn22861(m,bs,a4)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
if fF==0{goto i
}
fG=base.I32_wrap_i64(a4)
cW=fF
goto az
aQ:fE=ab
goto aR
aA: *_u8(a,uint32(f))=uint8(ac)
c5=1
goto g
aB:jz=ac&127
*_u8(a,uint32(f)+1)=uint8(jz)
jA=int32(uint32(ac)>>7)|128
*_u8(a,uint32(f))=uint8(jA)
c5=2
goto g
aC:jB=m.G0
aI=jB-16
eC=x
aJ=1
cX=aI+3
bt=0
aT:jC=base.I32_wrap_i64(eC)|128
*_u8(a,uint32(bt+(aI+6)))=uint8(jC)
cY=1
cZ=bt+cY
hZ=int64(uint64(eC)>>7)
if hZ!=0{eC=hZ
aJ=aJ+cY
cX=cX+cY
bt=cZ
goto aT
}
jD=int32(*_u8(a,uint32(aI)+6))
jE=jD&127
*_u8(a,uint32(aI)+6)=uint8(jE)
fH=aJ&3
fI=0
if 4<=uint32(aJ){goto aU
}
fN=bt
fO=fI
aV:c1=f+fO
c2=aI+6+fN
fP=fH
aW:jJ=int32(*_u8(a,uint32(c2)))
*_u8(a,uint32(c1))=uint8(jJ)
c3=1
fQ=fP-c3
if fQ!=0{c1=c1+c3
c2=c2-c3
fP=fQ
goto aW
}
aX:fR=cZ
goto aD
aU:ad=cX
c0=fI
aY:bu=f+c0
fJ=3
jF=int32(*_u8(a,uint32(ad+fJ)))
*_u8(a,uint32(bu))=uint8(jF)
fK=1
fL=2
jG=int32(*_u8(a,uint32(ad+fL)))
*_u8(a,uint32(bu+fK))=uint8(jG)
jH=int32(*_u8(a,uint32(ad+fK)))
*_u8(a,uint32(bu+fL))=uint8(jH)
jI=int32(*_u8(a,uint32(ad)))
*_u8(a,uint32(bu+fJ))=uint8(jI)
fM=4
bv=c0+fM
if aJ&-4!=bv{ad=ad-fM
c0=bv
goto aY
}
if fH==0{goto aX
}
fN=bv^ -1+cZ
fO=bv
goto aV
aF:aK=c6
ae=c7
bw=c8
c9=0
aZ:jT= *_i32(a,uint32(aF)+8)
H=jT+c9*56
af= *_i32(a,uint32(H))
da=aK+9
if uint32(ae)<uint32(da){goto a0
}
fU=ae
db=bw
a1:g=aK+db
if uint32(af)<=127{goto a2
}
if uint32(af)<=16383{goto a3
}
y=base.I64_extend_i32_s(af)
if uint64(y)<=72057594037927935{goto a4
}
*_u8(a,uint32(g)+8)=uint8(y)
dj=base.I32_wrap_i64(y)
I=128
j8=int32(uint32(dj)>>8)|I
*_u8(a,uint32(g)+7)=uint8(j8)
j9=int32(uint32(dj)>>15)|I
*_u8(a,uint32(g)+6)=uint8(j9)
ka=int32(uint32(dj)>>22)|I
*_u8(a,uint32(g)+5)=uint8(ka)
kb=base.I32_wrap_i64(int64(uint64(y)>>29))|I
*_u8(a,uint32(g)+4)=uint8(kb)
kc=base.I32_wrap_i64(int64(uint64(y)>>36))|I
*_u8(a,uint32(g)+3)=uint8(kc)
kd=base.I32_wrap_i64(int64(uint64(y)>>43))|I
*_u8(a,uint32(g)+2)=uint8(kd)
ke=base.I32_wrap_i64(int64(uint64(y)>>50))|I
*_u8(a,uint32(g)+1)=uint8(ke)
kf=base.I32_wrap_i64(int64(uint64(y)>>57))|I
*_u8(a,uint32(g))=uint8(kf)
f5=9
a5:dk=f5
j:f6=dk+aK
bA=f6+9
bB=f6
ah=fU
bC=db
a6:ai= *_i32(a,uint32(H)+4)
if uint32(ah)<uint32(bA){goto a7
}
f9=ah
dl=bC
a8:h=bB+dl
if uint32(ai)<=127{goto a9
}
if uint32(ai)<=16383{goto ba
}
z=base.I64_extend_i32_s(ai)
if uint64(z)<=72057594037927935{goto bb
}
*_u8(a,uint32(h)+8)=uint8(z)
dt=base.I32_wrap_i64(z)
J=128
ku=int32(uint32(dt)>>8)|J
*_u8(a,uint32(h)+7)=uint8(ku)
kv=int32(uint32(dt)>>15)|J
*_u8(a,uint32(h)+6)=uint8(kv)
kw=int32(uint32(dt)>>22)|J
*_u8(a,uint32(h)+5)=uint8(kw)
kx=base.I32_wrap_i64(int64(uint64(z)>>29))|J
*_u8(a,uint32(h)+4)=uint8(kx)
ky=base.I32_wrap_i64(int64(uint64(z)>>36))|J
*_u8(a,uint32(h)+3)=uint8(ky)
kz=base.I32_wrap_i64(int64(uint64(z)>>43))|J
*_u8(a,uint32(h)+2)=uint8(kz)
kA=base.I32_wrap_i64(int64(uint64(z)>>50))|J
*_u8(a,uint32(h)+1)=uint8(kA)
kB=base.I32_wrap_i64(int64(uint64(z)>>57))|J
*_u8(a,uint32(h))=uint8(kB)
gk=9
bc:du=gk
k:gl=du+bB
dv=gl+9
bG=gl
ak=f9
bH=dl
bd:al= *_i32(a,uint32(H)+8)
if uint32(ak)<uint32(dv){goto be
}
gp=ak
dw=bH
bf:i=bG+dw
if uint32(al)<=127{goto bg
}
if uint32(al)<=16383{goto bh
}
A=base.I64_extend_i32_s(al)
if uint64(A)<=72057594037927935{goto bi
}
*_u8(a,uint32(i)+8)=uint8(A)
dE=base.I32_wrap_i64(A)
K=128
kQ=int32(uint32(dE)>>8)|K
*_u8(a,uint32(i)+7)=uint8(kQ)
kR=int32(uint32(dE)>>15)|K
*_u8(a,uint32(i)+6)=uint8(kR)
kS=int32(uint32(dE)>>22)|K
*_u8(a,uint32(i)+5)=uint8(kS)
kT=base.I32_wrap_i64(int64(uint64(A)>>29))|K
*_u8(a,uint32(i)+4)=uint8(kT)
kU=base.I32_wrap_i64(int64(uint64(A)>>36))|K
*_u8(a,uint32(i)+3)=uint8(kU)
kV=base.I32_wrap_i64(int64(uint64(A)>>43))|K
*_u8(a,uint32(i)+2)=uint8(kV)
kW=base.I32_wrap_i64(int64(uint64(A)>>50))|K
*_u8(a,uint32(i)+1)=uint8(kW)
kX=base.I32_wrap_i64(int64(uint64(A)>>57))|K
*_u8(a,uint32(i))=uint8(kX)
gA=9
bj:dF=gA
l:an=dF+bG
S=gp
aR=dw
bk:m0= *_i64(a,uint32(l1)+16)
if m0==0{cb=an
cc=S
cd=aR
goto m
}
q= *_i64(a,uint32(H)+16)
dG=an+9
if uint32(S)<uint32(dG){goto bl
}
gD=S
dH=aR
bm:j=an+dH
if uint64(q)<=127{goto bn
}
if uint64(q)<=16383{goto bo
}
if uint64(q)<=72057594037927935{goto bp
}
*_u8(a,uint32(j)+8)=uint8(q)
dP=base.I32_wrap_i64(q)
L=128
lc=int32(uint32(dP)>>8)|L
*_u8(a,uint32(j)+7)=uint8(lc)
ld=int32(uint32(dP)>>15)|L
*_u8(a,uint32(j)+6)=uint8(ld)
le=int32(uint32(dP)>>22)|L
*_u8(a,uint32(j)+5)=uint8(le)
lf=base.I32_wrap_i64(int64(uint64(q)>>29))|L
*_u8(a,uint32(j)+4)=uint8(lf)
lg=base.I32_wrap_i64(int64(uint64(q)>>36))|L
*_u8(a,uint32(j)+3)=uint8(lg)
lh=base.I32_wrap_i64(int64(uint64(q)>>43))|L
*_u8(a,uint32(j)+2)=uint8(lh)
li=base.I32_wrap_i64(int64(uint64(q)>>50))|L
*_u8(a,uint32(j)+1)=uint8(li)
lj=base.I32_wrap_i64(int64(uint64(q)>>57))|L
*_u8(a,uint32(j))=uint8(lj)
gP=9
bq:dQ=gP
n:gQ=dQ+an
bO=gQ+9
bP=gQ
ap=gD
bQ=dH
br:r= *_i64(a,uint32(H)+24)
if uint32(ap)<uint32(bO){goto bs
}
gT=ap
dR=bQ
bt:k=bP+dR
if uint64(r)<=127{goto bu
}
if uint64(r)<=16383{goto bv
}
if uint64(r)<=72057594037927935{goto bw
}
*_u8(a,uint32(k)+8)=uint8(r)
dZ=base.I32_wrap_i64(r)
N=128
ly=int32(uint32(dZ)>>8)|N
*_u8(a,uint32(k)+7)=uint8(ly)
lz=int32(uint32(dZ)>>15)|N
*_u8(a,uint32(k)+6)=uint8(lz)
lA=int32(uint32(dZ)>>22)|N
*_u8(a,uint32(k)+5)=uint8(lA)
lB=base.I32_wrap_i64(int64(uint64(r)>>29))|N
*_u8(a,uint32(k)+4)=uint8(lB)
lC=base.I32_wrap_i64(int64(uint64(r)>>36))|N
*_u8(a,uint32(k)+3)=uint8(lC)
lD=base.I32_wrap_i64(int64(uint64(r)>>43))|N
*_u8(a,uint32(k)+2)=uint8(lD)
lE=base.I32_wrap_i64(int64(uint64(r)>>50))|N
*_u8(a,uint32(k)+1)=uint8(lE)
lF=base.I32_wrap_i64(int64(uint64(r)>>57))|N
*_u8(a,uint32(k))=uint8(lF)
g5=9
bx:d0=g5
o:g6=d0+bP
bU=g6+9
bV=g6
ar=gT
bW=dR
by:as= *_i32(a,uint32(H)+32)
if uint32(ar)<uint32(bU){goto bz
}
g9=ar
d1=bW
bA:l=bV+d1
if uint32(as)<=127{goto bB
}
if uint32(as)<=16383{goto bC
}
B=base.I64_extend_i32_s(as)
if uint64(B)<=72057594037927935{goto bD
}
*_u8(a,uint32(l)+8)=uint8(B)
d9=base.I32_wrap_i64(B)
O=128
lU=int32(uint32(d9)>>8)|O
*_u8(a,uint32(l)+7)=uint8(lU)
lV=int32(uint32(d9)>>15)|O
*_u8(a,uint32(l)+6)=uint8(lV)
lW=int32(uint32(d9)>>22)|O
*_u8(a,uint32(l)+5)=uint8(lW)
lX=base.I32_wrap_i64(int64(uint64(B)>>29))|O
*_u8(a,uint32(l)+4)=uint8(lX)
lY=base.I32_wrap_i64(int64(uint64(B)>>36))|O
*_u8(a,uint32(l)+3)=uint8(lY)
lZ=base.I32_wrap_i64(int64(uint64(B)>>43))|O
*_u8(a,uint32(l)+2)=uint8(lZ)
l2=base.I32_wrap_i64(int64(uint64(B)>>50))|O
*_u8(a,uint32(l)+1)=uint8(l2)
l3=base.I32_wrap_i64(int64(uint64(B)>>57))|O
*_u8(a,uint32(l))=uint8(l3)
hk=9
bE:ea=hk
p:hl=ea+bV
b0=hl+9
b1=hl
au=g9
b2=d1
bF:s= *_i64(a,uint32(H)+40)
if uint32(au)<uint32(b0){goto bG
}
ho=au
eb=b2
bH:n=b1+eb
if uint64(s)<=127{goto bI
}
if uint64(s)<=16383{goto bJ
}
if uint64(s)<=72057594037927935{goto bK
}
*_u8(a,uint32(n)+8)=uint8(s)
ej=base.I32_wrap_i64(s)
P=128
mi=int32(uint32(ej)>>8)|P
*_u8(a,uint32(n)+7)=uint8(mi)
mj=int32(uint32(ej)>>15)|P
*_u8(a,uint32(n)+6)=uint8(mj)
mk=int32(uint32(ej)>>22)|P
*_u8(a,uint32(n)+5)=uint8(mk)
ml=base.I32_wrap_i64(int64(uint64(s)>>29))|P
*_u8(a,uint32(n)+4)=uint8(ml)
mm=base.I32_wrap_i64(int64(uint64(s)>>36))|P
*_u8(a,uint32(n)+3)=uint8(mm)
mn=base.I32_wrap_i64(int64(uint64(s)>>43))|P
*_u8(a,uint32(n)+2)=uint8(mn)
mo=base.I32_wrap_i64(int64(uint64(s)>>50))|P
*_u8(a,uint32(n)+1)=uint8(mo)
mp=base.I32_wrap_i64(int64(uint64(s)>>57))|P
*_u8(a,uint32(n))=uint8(mp)
hA=9
bL:ek=hA
q:hB=ek+b1
el=hB+9
b6=hB
aw=ho
b7=eb
bM:t= *_i64(a,uint32(H)+48)
if uint32(aw)<uint32(el){goto bN
}
hE=aw
em=b7
bO:o=b6+em
if uint64(t)<=127{goto bP
}
if uint64(t)<=16383{goto bQ
}
if uint64(t)<=72057594037927935{goto bR
}
*_u8(a,uint32(o)+8)=uint8(t)
eu=base.I32_wrap_i64(t)
Q=128
mE=int32(uint32(eu)>>8)|Q
*_u8(a,uint32(o)+7)=uint8(mE)
mF=int32(uint32(eu)>>15)|Q
*_u8(a,uint32(o)+6)=uint8(mF)
mG=int32(uint32(eu)>>22)|Q
*_u8(a,uint32(o)+5)=uint8(mG)
mH=base.I32_wrap_i64(int64(uint64(t)>>29))|Q
*_u8(a,uint32(o)+4)=uint8(mH)
mI=base.I32_wrap_i64(int64(uint64(t)>>36))|Q
*_u8(a,uint32(o)+3)=uint8(mI)
mJ=base.I32_wrap_i64(int64(uint64(t)>>43))|Q
*_u8(a,uint32(o)+2)=uint8(mJ)
mK=base.I32_wrap_i64(int64(uint64(t)>>50))|Q
*_u8(a,uint32(o)+1)=uint8(mK)
mL=base.I32_wrap_i64(int64(uint64(t)>>57))|Q
*_u8(a,uint32(o))=uint8(mL)
hQ=9
bS:ev=hQ
r:cb=ev+b6
cc=hE
cd=em
m:hR=c9+1
mM= *_i32(a,uint32(aF)+4)
if hR<mM{aK=cb
ae=cc
bw=cd
c9=hR
goto aZ
}
ew=cb
hS=cc
ex=cd
goto aG
s: *_i32(a,uint32(l0)+44)=7
bA=da
bB=aK
ah=ae
bC=bw
goto a6
a0:if ae!=0{goto bT
}
fS=64
bU:a5=base.I64_extend_i32_s(fS)
bV:if uint64(a5)<uint64(base.I64_extend_i32_u(da)){a5=a5<<1
goto bV
}
jU=Fn22857(m)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
if jU!=0{goto s
}
fT=Fn22861(m,bw,a5)
a=m.M
jW=m.ExcPending
if jW!=0{goto a
}
if fT==0{goto s
}
fU=base.I32_wrap_i64(a5)
db=fT
goto a1
bT:fS=ae
goto bU
a2: *_u8(a,uint32(g))=uint8(af)
dk=1
goto j
a3:jX=af&127
*_u8(a,uint32(g)+1)=uint8(jX)
jY=int32(uint32(af)>>7)|128
*_u8(a,uint32(g))=uint8(jY)
dk=2
goto j
a4:jZ=m.G0
aL=jZ-16
eD=y
aM=1
dc=aL+3
bx=0
bW:j0=base.I32_wrap_i64(eD)|128
*_u8(a,uint32(bx+(aL+6)))=uint8(j0)
dd=1
de=bx+dd
h0=int64(uint64(eD)>>7)
if h0!=0{eD=h0
aM=aM+dd
dc=dc+dd
bx=de
goto bW
}
j1=int32(*_u8(a,uint32(aL)+6))
j2=j1&127
*_u8(a,uint32(aL)+6)=uint8(j2)
fV=aM&3
fW=0
if 4<=uint32(aM){goto bX
}
f1=bx
f2=fW
bY:dg=g+f2
dh=aL+6+f1
f3=fV
bZ:j7=int32(*_u8(a,uint32(dh)))
*_u8(a,uint32(dg))=uint8(j7)
di=1
f4=f3-di
if f4!=0{dg=dg+di
dh=dh-di
f3=f4
goto bZ
}
b0:f5=de
goto a5
bX:ag=dc
df=fW
b1:by=g+df
fX=3
j3=int32(*_u8(a,uint32(ag+fX)))
*_u8(a,uint32(by))=uint8(j3)
fY=1
fZ=2
j4=int32(*_u8(a,uint32(ag+fZ)))
*_u8(a,uint32(by+fY))=uint8(j4)
j5=int32(*_u8(a,uint32(ag+fY)))
*_u8(a,uint32(by+fZ))=uint8(j5)
j6=int32(*_u8(a,uint32(ag)))
*_u8(a,uint32(by+fX))=uint8(j6)
f0=4
bz=df+f0
if aM&-4!=bz{ag=ag-f0
df=bz
goto b1
}
if fV==0{goto b0
}
f1=bz^ -1+de
f2=bz
goto bY
t: *_i32(a,uint32(l0)+44)=7
dv=bA
bG=bB
ak=ah
bH=bC
goto bd
a7:if ah!=0{goto b2
}
f7=64
b3:a6=base.I64_extend_i32_s(f7)
b4:if uint64(a6)<uint64(base.I64_extend_i32_u(bA)){a6=a6<<1
goto b4
}
kg=Fn22857(m)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
if kg!=0{goto t
}
f8=Fn22861(m,bC,a6)
a=m.M
ki=m.ExcPending
if ki!=0{goto a
}
if f8==0{goto t
}
f9=base.I32_wrap_i64(a6)
dl=f8
goto a8
b2:f7=ah
goto b3
a9: *_u8(a,uint32(h))=uint8(ai)
du=1
goto k
ba:kj=ai&127
*_u8(a,uint32(h)+1)=uint8(kj)
kk=int32(uint32(ai)>>7)|128
*_u8(a,uint32(h))=uint8(kk)
du=2
goto k
bb:kl=m.G0
aN=kl-16
eE=z
aO=1
dm=aN+3
bD=0
b5:km=base.I32_wrap_i64(eE)|128
*_u8(a,uint32(bD+(aN+6)))=uint8(km)
dn=1
do=bD+dn
h1=int64(uint64(eE)>>7)
if h1!=0{eE=h1
aO=aO+dn
dm=dm+dn
bD=do
goto b5
}
kn=int32(*_u8(a,uint32(aN)+6))
ko=kn&127
*_u8(a,uint32(aN)+6)=uint8(ko)
ga=aO&3
gb=0
if 4<=uint32(aO){goto b6
}
gg=bD
gh=gb
b7:dq=h+gh
dr=aN+6+gg
gi=ga
b8:kt=int32(*_u8(a,uint32(dr)))
*_u8(a,uint32(dq))=uint8(kt)
ds=1
gj=gi-ds
if gj!=0{dq=dq+ds
dr=dr-ds
gi=gj
goto b8
}
b9:gk=do
goto bc
b6:aj=dm
dp=gb
ca:bE=h+dp
gc=3
kp=int32(*_u8(a,uint32(aj+gc)))
*_u8(a,uint32(bE))=uint8(kp)
gd=1
ge=2
kq=int32(*_u8(a,uint32(aj+ge)))
*_u8(a,uint32(bE+gd))=uint8(kq)
kr=int32(*_u8(a,uint32(aj+gd)))
*_u8(a,uint32(bE+ge))=uint8(kr)
ks=int32(*_u8(a,uint32(aj)))
*_u8(a,uint32(bE+gc))=uint8(ks)
gf=4
bF=dp+gf
if aO&-4!=bF{aj=aj-gf
dp=bF
goto ca
}
if ga==0{goto b9
}
gg=bF^ -1+do
gh=bF
goto b7
u: *_i32(a,uint32(l0)+44)=7
an=bG
S=ak
aR=bH
goto bk
be:if ak!=0{goto cb
}
gm=64
cc:a7=base.I64_extend_i32_s(gm)
cd:if uint64(a7)<uint64(base.I64_extend_i32_u(dv)){a7=a7<<1
goto cd
}
kC=Fn22857(m)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
if kC!=0{goto u
}
gn=Fn22861(m,bH,a7)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
if gn==0{goto u
}
gp=base.I32_wrap_i64(a7)
dw=gn
goto bf
cb:gm=ak
goto cc
bg: *_u8(a,uint32(i))=uint8(al)
dF=1
goto l
bh:kF=al&127
*_u8(a,uint32(i)+1)=uint8(kF)
kG=int32(uint32(al)>>7)|128
*_u8(a,uint32(i))=uint8(kG)
dF=2
goto l
bi:kH=m.G0
aP=kH-16
eF=A
aQ=1
dx=aP+3
bI=0
ce:kI=base.I32_wrap_i64(eF)|128
*_u8(a,uint32(bI+(aP+6)))=uint8(kI)
dy=1
dz=bI+dy
h2=int64(uint64(eF)>>7)
if h2!=0{eF=h2
aQ=aQ+dy
dx=dx+dy
bI=dz
goto ce
}
kJ=int32(*_u8(a,uint32(aP)+6))
kK=kJ&127
*_u8(a,uint32(aP)+6)=uint8(kK)
gq=aQ&3
gr=0
if 4<=uint32(aQ){goto cf
}
gw=bI
gx=gr
cg:dB=i+gx
dC=aP+6+gw
gy=gq
ch:kP=int32(*_u8(a,uint32(dC)))
*_u8(a,uint32(dB))=uint8(kP)
dD=1
gz=gy-dD
if gz!=0{dB=dB+dD
dC=dC-dD
gy=gz
goto ch
}
ci:gA=dz
goto bj
cf:am=dx
dA=gr
cj:bJ=i+dA
gs=3
kL=int32(*_u8(a,uint32(am+gs)))
*_u8(a,uint32(bJ))=uint8(kL)
gt=1
gu=2
kM=int32(*_u8(a,uint32(am+gu)))
*_u8(a,uint32(bJ+gt))=uint8(kM)
kN=int32(*_u8(a,uint32(am+gt)))
*_u8(a,uint32(bJ+gu))=uint8(kN)
kO=int32(*_u8(a,uint32(am)))
*_u8(a,uint32(bJ+gs))=uint8(kO)
gv=4
bK=dA+gv
if aQ&-4!=bK{am=am-gv
dA=bK
goto cj
}
if gq==0{goto ci
}
gw=bK^ -1+dz
gx=bK
goto cg
v: *_i32(a,uint32(l0)+44)=7
bO=dG
bP=an
ap=S
bQ=aR
goto br
bl:if S!=0{goto ck
}
gB=64
cl:a8=base.I64_extend_i32_s(gB)
cm:if uint64(a8)<uint64(base.I64_extend_i32_u(dG)){a8=a8<<1
goto cm
}
kY=Fn22857(m)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto a
}
if kY!=0{goto v
}
gC=Fn22861(m,aR,a8)
a=m.M
k0=m.ExcPending
if k0!=0{goto a
}
if gC==0{goto v
}
gD=base.I32_wrap_i64(a8)
dH=gC
goto bm
ck:gB=S
goto cl
bn: *_u8(a,uint32(j))=uint8(q)
dQ=1
goto n
bo:gE=base.I32_wrap_i64(q)
k1=gE&127
*_u8(a,uint32(j)+1)=uint8(k1)
k2=int32(uint32(gE)>>7)|128
*_u8(a,uint32(j))=uint8(k2)
dQ=2
goto n
bp:k3=m.G0
aS=k3-16
eG=q
aT=1
dI=aS+3
bL=0
cn:k4=base.I32_wrap_i64(eG)|128
*_u8(a,uint32(bL+(aS+6)))=uint8(k4)
dJ=1
dK=bL+dJ
h3=int64(uint64(eG)>>7)
if h3!=0{eG=h3
aT=aT+dJ
dI=dI+dJ
bL=dK
goto cn
}
k5=int32(*_u8(a,uint32(aS)+6))
k6=k5&127
*_u8(a,uint32(aS)+6)=uint8(k6)
gF=aT&3
gG=0
if 4<=uint32(aT){goto co
}
gL=bL
gM=gG
cp:dM=j+gM
dN=aS+6+gL
gN=gF
cq:lb=int32(*_u8(a,uint32(dN)))
*_u8(a,uint32(dM))=uint8(lb)
dO=1
gO=gN-dO
if gO!=0{dM=dM+dO
dN=dN-dO
gN=gO
goto cq
}
cr:gP=dK
goto bq
co:ao=dI
dL=gG
cs:bM=j+dL
gH=3
k7=int32(*_u8(a,uint32(ao+gH)))
*_u8(a,uint32(bM))=uint8(k7)
gI=1
gJ=2
k8=int32(*_u8(a,uint32(ao+gJ)))
*_u8(a,uint32(bM+gI))=uint8(k8)
k9=int32(*_u8(a,uint32(ao+gI)))
*_u8(a,uint32(bM+gJ))=uint8(k9)
la=int32(*_u8(a,uint32(ao)))
*_u8(a,uint32(bM+gH))=uint8(la)
gK=4
bN=dL+gK
if aT&-4!=bN{ao=ao-gK
dL=bN
goto cs
}
if gF==0{goto cr
}
gL=bN^ -1+dK
gM=bN
goto cp
w: *_i32(a,uint32(l0)+44)=7
bU=bO
bV=bP
ar=ap
bW=bQ
goto by
bs:if ap!=0{goto ct
}
gR=64
cu:a9=base.I64_extend_i32_s(gR)
cv:if uint64(a9)<uint64(base.I64_extend_i32_u(bO)){a9=a9<<1
goto cv
}
lk=Fn22857(m)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
if lk!=0{goto w
}
gS=Fn22861(m,bQ,a9)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
if gS==0{goto w
}
gT=base.I32_wrap_i64(a9)
dR=gS
goto bt
ct:gR=ap
goto cu
bu: *_u8(a,uint32(k))=uint8(r)
d0=1
goto o
bv:gU=base.I32_wrap_i64(r)
ln=gU&127
*_u8(a,uint32(k)+1)=uint8(ln)
lo=int32(uint32(gU)>>7)|128
*_u8(a,uint32(k))=uint8(lo)
d0=2
goto o
bw:lp=m.G0
aU=lp-16
eH=r
aV=1
dS=aU+3
bR=0
cw:lq=base.I32_wrap_i64(eH)|128
*_u8(a,uint32(bR+(aU+6)))=uint8(lq)
dT=1
dU=bR+dT
h4=int64(uint64(eH)>>7)
if h4!=0{eH=h4
aV=aV+dT
dS=dS+dT
bR=dU
goto cw
}
lr=int32(*_u8(a,uint32(aU)+6))
ls=lr&127
*_u8(a,uint32(aU)+6)=uint8(ls)
gV=aV&3
gW=0
if 4<=uint32(aV){goto cx
}
g1=bR
g2=gW
cy:dW=k+g2
dX=aU+6+g1
g3=gV
cz:lx=int32(*_u8(a,uint32(dX)))
*_u8(a,uint32(dW))=uint8(lx)
dY=1
g4=g3-dY
if g4!=0{dW=dW+dY
dX=dX-dY
g3=g4
goto cz
}
cA:g5=dU
goto bx
cx:aq=dS
dV=gW
cB:bS=k+dV
gX=3
lt=int32(*_u8(a,uint32(aq+gX)))
*_u8(a,uint32(bS))=uint8(lt)
gY=1
gZ=2
lu=int32(*_u8(a,uint32(aq+gZ)))
*_u8(a,uint32(bS+gY))=uint8(lu)
lv=int32(*_u8(a,uint32(aq+gY)))
*_u8(a,uint32(bS+gZ))=uint8(lv)
lw=int32(*_u8(a,uint32(aq)))
*_u8(a,uint32(bS+gX))=uint8(lw)
g0=4
bT=dV+g0
if aV&-4!=bT{aq=aq-g0
dV=bT
goto cB
}
if gV==0{goto cA
}
g1=bT^ -1+dU
g2=bT
goto cy
x: *_i32(a,uint32(l0)+44)=7
b0=bU
b1=bV
au=ar
b2=bW
goto bF
bz:if ar!=0{goto cC
}
g7=64
cD:ba=base.I64_extend_i32_s(g7)
cE:if uint64(ba)<uint64(base.I64_extend_i32_u(bU)){ba=ba<<1
goto cE
}
lG=Fn22857(m)
a=m.M
lH=m.ExcPending
if lH!=0{goto a
}
if lG!=0{goto x
}
g8=Fn22861(m,bW,ba)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
if g8==0{goto x
}
g9=base.I32_wrap_i64(ba)
d1=g8
goto bA
cC:g7=ar
goto cD
bB: *_u8(a,uint32(l))=uint8(as)
ea=1
goto p
bC:lJ=as&127
*_u8(a,uint32(l)+1)=uint8(lJ)
lK=int32(uint32(as)>>7)|128
*_u8(a,uint32(l))=uint8(lK)
ea=2
goto p
bD:lL=m.G0
aW=lL-16
eI=B
aX=1
d2=aW+3
bX=0
cF:lM=base.I32_wrap_i64(eI)|128
*_u8(a,uint32(bX+(aW+6)))=uint8(lM)
d3=1
d4=bX+d3
h5=int64(uint64(eI)>>7)
if h5!=0{eI=h5
aX=aX+d3
d2=d2+d3
bX=d4
goto cF
}
lN=int32(*_u8(a,uint32(aW)+6))
lO=lN&127
*_u8(a,uint32(aW)+6)=uint8(lO)
ha=aX&3
hb=0
if 4<=uint32(aX){goto cG
}
hg=bX
hh=hb
cH:d6=l+hh
d7=aW+6+hg
hi=ha
cI:lT=int32(*_u8(a,uint32(d7)))
*_u8(a,uint32(d6))=uint8(lT)
d8=1
hj=hi-d8
if hj!=0{d6=d6+d8
d7=d7-d8
hi=hj
goto cI
}
cJ:hk=d4
goto bE
cG:at=d2
d5=hb
cK:bY=l+d5
hc=3
lP=int32(*_u8(a,uint32(at+hc)))
*_u8(a,uint32(bY))=uint8(lP)
hd=1
he=2
lQ=int32(*_u8(a,uint32(at+he)))
*_u8(a,uint32(bY+hd))=uint8(lQ)
lR=int32(*_u8(a,uint32(at+hd)))
*_u8(a,uint32(bY+he))=uint8(lR)
lS=int32(*_u8(a,uint32(at)))
*_u8(a,uint32(bY+hc))=uint8(lS)
hf=4
bZ=d5+hf
if aX&-4!=bZ{at=at-hf
d5=bZ
goto cK
}
if ha==0{goto cJ
}
hg=bZ^ -1+d4
hh=bZ
goto cH
y: *_i32(a,uint32(l0)+44)=7
el=b0
b6=b1
aw=au
b7=b2
goto bM
bG:if au!=0{goto cL
}
hm=64
cM:bb=base.I64_extend_i32_s(hm)
cN:if uint64(bb)<uint64(base.I64_extend_i32_u(b0)){bb=bb<<1
goto cN
}
l4=Fn22857(m)
a=m.M
l5=m.ExcPending
if l5!=0{goto a
}
if l4!=0{goto y
}
hn=Fn22861(m,b2,bb)
a=m.M
l6=m.ExcPending
if l6!=0{goto a
}
if hn==0{goto y
}
ho=base.I32_wrap_i64(bb)
eb=hn
goto bH
cL:hm=au
goto cM
bI: *_u8(a,uint32(n))=uint8(s)
ek=1
goto q
bJ:hp=base.I32_wrap_i64(s)
l7=hp&127
*_u8(a,uint32(n)+1)=uint8(l7)
l8=int32(uint32(hp)>>7)|128
*_u8(a,uint32(n))=uint8(l8)
ek=2
goto q
bK:l9=m.G0
aY=l9-16
eJ=s
aZ=1
ec=aY+3
b3=0
cO:ma=base.I32_wrap_i64(eJ)|128
*_u8(a,uint32(b3+(aY+6)))=uint8(ma)
ed=1
ee=b3+ed
h6=int64(uint64(eJ)>>7)
if h6!=0{eJ=h6
aZ=aZ+ed
ec=ec+ed
b3=ee
goto cO
}
mb=int32(*_u8(a,uint32(aY)+6))
mc=mb&127
*_u8(a,uint32(aY)+6)=uint8(mc)
hq=aZ&3
hr=0
if 4<=uint32(aZ){goto cP
}
hw=b3
hx=hr
cQ:eg=n+hx
eh=aY+6+hw
hy=hq
cR:mh=int32(*_u8(a,uint32(eh)))
*_u8(a,uint32(eg))=uint8(mh)
ei=1
hz=hy-ei
if hz!=0{eg=eg+ei
eh=eh-ei
hy=hz
goto cR
}
cS:hA=ee
goto bL
cP:av=ec
ef=hr
cT:b4=n+ef
hs=3
md=int32(*_u8(a,uint32(av+hs)))
*_u8(a,uint32(b4))=uint8(md)
ht=1
hu=2
me=int32(*_u8(a,uint32(av+hu)))
*_u8(a,uint32(b4+ht))=uint8(me)
mf=int32(*_u8(a,uint32(av+ht)))
*_u8(a,uint32(b4+hu))=uint8(mf)
mg=int32(*_u8(a,uint32(av)))
*_u8(a,uint32(b4+hs))=uint8(mg)
hv=4
b5=ef+hv
if aZ&-4!=b5{av=av-hv
ef=b5
goto cT
}
if hq==0{goto cS
}
hw=b5^ -1+ee
hx=b5
goto cQ
z: *_i32(a,uint32(l0)+44)=7
cb=b6
cc=aw
cd=b7
goto m
bN:if aw!=0{goto cU
}
hC=64
cV:bc=base.I64_extend_i32_s(hC)
cW:if uint64(bc)<uint64(base.I64_extend_i32_u(el)){bc=bc<<1
goto cW
}
mq=Fn22857(m)
a=m.M
mr=m.ExcPending
if mr!=0{goto a
}
if mq!=0{goto z
}
hD=Fn22861(m,b7,bc)
a=m.M
ms=m.ExcPending
if ms!=0{goto a
}
if hD==0{goto z
}
hE=base.I32_wrap_i64(bc)
em=hD
goto bO
cU:hC=aw
goto cV
bP: *_u8(a,uint32(o))=uint8(t)
ev=1
goto r
bQ:hF=base.I32_wrap_i64(t)
mt=hF&127
*_u8(a,uint32(o)+1)=uint8(mt)
mu=int32(uint32(hF)>>7)|128
*_u8(a,uint32(o))=uint8(mu)
ev=2
goto r
bR:mv=m.G0
a0=mv-16
eK=t
a1=1
en=a0+3
b8=0
cX:mw=base.I32_wrap_i64(eK)|128
*_u8(a,uint32(b8+(a0+6)))=uint8(mw)
eo=1
ep=b8+eo
h7=int64(uint64(eK)>>7)
if h7!=0{eK=h7
a1=a1+eo
en=en+eo
b8=ep
goto cX
}
mx=int32(*_u8(a,uint32(a0)+6))
my=mx&127
*_u8(a,uint32(a0)+6)=uint8(my)
hG=a1&3
hH=0
if 4<=uint32(a1){goto cY
}
hM=b8
hN=hH
cZ:er=o+hN
es=a0+6+hM
hO=hG
c0:mD=int32(*_u8(a,uint32(es)))
*_u8(a,uint32(er))=uint8(mD)
et=1
hP=hO-et
if hP!=0{er=er+et
es=es-et
hO=hP
goto c0
}
c1:hQ=ep
goto bS
cY:ax=en
eq=hH
c2:b9=o+eq
hI=3
mz=int32(*_u8(a,uint32(ax+hI)))
*_u8(a,uint32(b9))=uint8(mz)
hJ=1
hK=2
mA=int32(*_u8(a,uint32(ax+hK)))
*_u8(a,uint32(b9+hJ))=uint8(mA)
mB=int32(*_u8(a,uint32(ax+hJ)))
*_u8(a,uint32(b9+hK))=uint8(mB)
mC=int32(*_u8(a,uint32(ax)))
*_u8(a,uint32(b9+hI))=uint8(mC)
hL=4
ca=eq+hL
if a1&-4!=ca{ax=ax-hL
eq=ca
goto c2
}
if hG==0{goto c1
}
hM=ca^ -1+ep
hN=ca
goto cZ
F:mQ= *(*int32)(unsafe.Add(a,_consts[90]))
mR=m.T0[mQ].(func(*base.Module,int32)int32)(m,a2)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
mT=28166848
mU= *(*int32)(unsafe.Add(a,_consts[91]))
*(*int32)(unsafe.Add(a,_consts[91]))=mU-mR
mV=28166884
mW= *(*int32)(unsafe.Add(a,_consts[92]))
*(*int32)(unsafe.Add(a,_consts[92]))=mW-1
goto G
}
func Fn27046(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,iA,b,iB,iC,iD,iE,iF,iG,iH,iI,iJ,iK,iL,iM,iN int32
var iO,iP,iQ,a8,f,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj int32
var bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz int32
var bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP int32
var bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,g,iR,b2,n int32
var k,o,b3,b4,j,l,b5,b6,b7,h,b8,b9,ca,cb,cc,cd int32
var ce,cf,cg,iS,iT,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr int32
var cs,ct,cu,cv,cw,cx,cy,cz,cA,cB,iU,iV,iW,cC,cD,cE int32
var cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU int32
var cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da int32
var db,e,dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp int32
var dq,dr,ds,dt,du,dv,dw,iX,dx,iY,dy,dz,dA,dB,dC,dD int32
var dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT int32
var dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8,d9 int32
var ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em,en,eo,ep int32
var eq,er,es,et,eu,ev,ew,ex,ey,ez,eA int32
var eB,iZ,i0,i1,d,c,i2,i3,i4,i5,i6,i7,i8,i9,ja,jb int64
var jc,jd,je,p,eC,eD,q,eE,eF,eG,r,eH,eI,s,eJ,eK int64
var eL,t,eM,eN,u,eO,eP,eQ,v,eR,eS,w,eT,eU,eV,x int64
var eW,eX,y,eY,eZ,e0,z,e1,e2,A,e3,e4,e5,B,e6,e7 int64
var C,e8,e9,fa,D,fb,fc,E,fd,fe,ff,fg,jf,jg,jh,ji int64
var F,fh,fi,G,fj,fk,fl,H,fm,fn,I,fo,fp,fq,J,fr int64
var fs,K,ft,fu,fv,L,fw,fx,N,fy,fz,fA,jj,jk,jl,jm int64
var jn,O,fB,fC,P,fD,fE,fF,Q,fG,fH,R,fI,fJ,fK,S int64
var fL,fM,T,fN,fO,fP,U,fQ,fR,V,fS,fT,fU,fV,jo,jp int64
var W,fW,fX,X,fY,fZ,f0,Y,f1,f2,Z,f3,f4,f5,aa,f6 int64
var f7,ab,f8,f9,ga,ac,gb,gc,ad,gd,ge,gf,ae,gg,gh,af int64
var gi,gj,gk,ag,gl,gm,ah,gn,gp,gq,ai,gr,gs,aj,gt,gu int64
var gv,ak,gw,gx,al,gy,gz,gA,am,gB,gC,an,gD,gE,gF,ao int64
var gG,gH,ap,gI,gJ,gK,aq,gL,gM,ar,gN,gO,gP,as,gQ,gR int64
var at,gS,gT,gU,au,gV,gW,av,gX,gY,gZ,aw,g0,g1,ax,g2 int64
var g3,g4,ay,g5,g6,az,g7,g8,g9,aA,ha,hb,aB,hc,hd,he int64
var jq,jr,hf,js,jt,hg,ju,jv,aC,hh,hi,aD,hj,hk,hl,aE int64
var hm,hn,aF,ho,hp,hq,aG,hr,hs,aH,ht,hu,hv,aI,hw,hx int64
var aJ,hy,hz,hA,aK,hB,hC,aL,hD,hE,hF,aM,hG,hH,aN,hI int64
var hJ,hK,aO,hL,hM,aP,hN,hO,hP,aQ,hQ,hR,aR,hS,hT,hU int64
var aS,hV,hW,aT,hX,hY,hZ,aU,h0,h1,aV,h2,h3,h4,aW,h5 int64
var h6,aX,h7,h8,h9,aY,ia,ib,aZ,ic,id,ie,a0,ig,ih,a1 int64
var ii,ij,ik,a2,il,im,a3,in,io,ip,a4,iq,ir,a5,is,it int64
var iu,a6,iv,iw,a7,ix,iy,iz int64
i=0
iA=m.G0
b=iA+ -64
m.G0=b
iB= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=iB
iC= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+4)=iC
iD= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+8)=iD
iE= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l1)+12)=iE
iF= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+16)=iF
iG= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l1)+20)=iG
iH= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+24)=iH
iI= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+28)=iI
iJ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+32)=iJ
iK= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1)+36)=iK
iL= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+40)=iL
iM= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l1)+44)=iM
iN= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+48)=iN
iO= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+52)=iO
iP= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+56)=iP
iQ= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l1)+60)=iQ
eB= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=eB
iZ= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=iZ
i0= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=i0
i1= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=i1
d=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
a8= *_i32(a,uint32(l1)+32)
f=l2<<8+25277216
a9= *_i32(a,uint32(f-2320))
ba= *_i32(a,uint32(f-2544))
bb= *_i32(a,uint32(l1)+60)
c=base.I64_extend_i32_u(l2)
i2=(d+base.I64_extend_i32_s(a8*a9)+base.I64_extend_i32_s(i-ba*bb))>>(uint(c)%64)
*_u32(a,uint32(b)+32)=uint32(i2)
bc= *_i32(a,uint32(f-2416))
bd= *_i32(a,uint32(l1)+56)
be= *_i32(a,uint32(l1)+36)
bf= *_i32(a,uint32(f-2448))
i3=(base.I64_extend_i32_s(i-bc*bd)+(d+base.I64_extend_i32_s(be*bf)))>>(uint(c)%64)
*_u32(a,uint32(b)+36)=uint32(i3)
bg= *_i32(a,uint32(f-2480))
bh= *_i32(a,uint32(l1)+52)
bi= *_i32(a,uint32(l1)+40)
bj= *_i32(a,uint32(f-2384))
i4=(base.I64_extend_i32_s(i-bg*bh)+(d+base.I64_extend_i32_s(bi*bj)))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(i4)
i5=(base.I64_extend_i32_s(bj*bh)+(d+base.I64_extend_i32_s(bi*bg)))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(i5)
i6=(base.I64_extend_i32_s(bf*bd)+(d+base.I64_extend_i32_s(be*bc)))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(i6)
i7=(base.I64_extend_i32_s(bb*a9)+(d+base.I64_extend_i32_s(a8*ba)))>>(uint(c)%64)
*_u32(a,uint32(b)+60)=uint32(i7)
bk= *_i32(a,uint32(l1)+48)
bl= *_i32(a,uint32(f-2512))
bm= *_i32(a,uint32(f-2352))
bn= *_i32(a,uint32(l1)+44)
i8=(base.I64_extend_i32_s(bk*bl)+(d+base.I64_extend_i32_s(bm*bn)))>>(uint(c)%64)
*_u32(a,uint32(b)+48)=uint32(i8)
i9=(base.I64_extend_i32_s(i-bm*bk)+(d+base.I64_extend_i32_s(bn*bl)))>>(uint(c)%64)
*_u32(a,uint32(b)+44)=uint32(i9)
*_i64(a,uint32(l1))=eB
ja= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1)+8)=ja
bo= *_i32(a,uint32(f-2528))
bp= *_i32(a,uint32(b)+28)
bq= *_i32(a,uint32(b)+16)
br= *_i32(a,uint32(f-2336))
jb=(base.I64_extend_i32_s(i-bo*bp)+(d+base.I64_extend_i32_s(bq*br)))>>(uint(c)%64)
*_u32(a,uint32(l1)+16)=uint32(jb)
jc=(base.I64_extend_i32_s(br*bp)+(d+base.I64_extend_i32_s(bq*bo)))>>(uint(c)%64)
*_u32(a,uint32(l1)+28)=uint32(jc)
bs= *_i32(a,uint32(b)+24)
bt= *_i32(a,uint32(f-2464))
bu= *_i32(a,uint32(f-2400))
bv= *_i32(a,uint32(b)+20)
jd=(base.I64_extend_i32_s(bs*bt)+(d+base.I64_extend_i32_s(bu*bv)))>>(uint(c)%64)
*_u32(a,uint32(l1)+24)=uint32(jd)
je=(base.I64_extend_i32_s(i-bu*bs)+(d+base.I64_extend_i32_s(bv*bt)))>>(uint(c)%64)
*_u32(a,uint32(l1)+20)=uint32(je)
bw= *_i32(a,uint32(b)+36)
bx= *_i32(a,uint32(b)+32)
by=bw+bx
bz=int32(*_i8(a,uint32(l3)+3))
if i<bz{p=1
eC=p<<(uint(base.I64_extend_i32_u(bz)-p)%64)
eD=0-eC
q=base.I64_extend_i32_s(by)
eE=eC-p
if q<eE{eF=q
}else{eF=eE
}
if q<eD{eG=eD
}else{eG=eF
}
bA=base.I32_wrap_i64(eG)
}else{bA=by
}
*_i32(a,uint32(l1)+32)=bA
bB=bx-bw
bC=int32(*_i8(a,uint32(l3)+3))
if 0<bC{r=1
eH=r<<(uint(base.I64_extend_i32_u(bC)-r)%64)
eI=0-eH
s=base.I64_extend_i32_s(bB)
eJ=eH-r
if s<eJ{eK=s
}else{eK=eJ
}
if s<eI{eL=eI
}else{eL=eK
}
bD=base.I32_wrap_i64(eL)
}else{bD=bB
}
*_i32(a,uint32(l1)+36)=bD
bE= *_i32(a,uint32(b)+44)
bF= *_i32(a,uint32(b)+40)
bG=bE-bF
bH=int32(*_i8(a,uint32(l3)+3))
if 0<bH{t=1
eM=t<<(uint(base.I64_extend_i32_u(bH)-t)%64)
eN=0-eM
u=base.I64_extend_i32_s(bG)
eO=eM-t
if u<eO{eP=u
}else{eP=eO
}
if u<eN{eQ=eN
}else{eQ=eP
}
bI=base.I32_wrap_i64(eQ)
}else{bI=bG
}
*_i32(a,uint32(l1)+40)=bI
bJ=bE+bF
bK=int32(*_i8(a,uint32(l3)+3))
if 0<bK{v=1
eR=v<<(uint(base.I64_extend_i32_u(bK)-v)%64)
eS=0-eR
w=base.I64_extend_i32_s(bJ)
eT=eR-v
if w<eT{eU=w
}else{eU=eT
}
if w<eS{eV=eS
}else{eV=eU
}
bL=base.I32_wrap_i64(eV)
}else{bL=bJ
}
*_i32(a,uint32(l1)+44)=bL
bM= *_i32(a,uint32(b)+52)
bN= *_i32(a,uint32(b)+48)
bO=bM+bN
bP=int32(*_i8(a,uint32(l3)+3))
if 0<bP{x=1
eW=x<<(uint(base.I64_extend_i32_u(bP)-x)%64)
eX=0-eW
y=base.I64_extend_i32_s(bO)
eY=eW-x
if y<eY{eZ=y
}else{eZ=eY
}
if y<eX{e0=eX
}else{e0=eZ
}
bQ=base.I32_wrap_i64(e0)
}else{bQ=bO
}
*_i32(a,uint32(l1)+48)=bQ
bR=bN-bM
bS=int32(*_i8(a,uint32(l3)+3))
if 0<bS{z=1
e1=z<<(uint(base.I64_extend_i32_u(bS)-z)%64)
e2=0-e1
A=base.I64_extend_i32_s(bR)
e3=e1-z
if A<e3{e4=A
}else{e4=e3
}
if A<e2{e5=e2
}else{e5=e4
}
bT=base.I32_wrap_i64(e5)
}else{bT=bR
}
*_i32(a,uint32(l1)+52)=bT
bU= *_i32(a,uint32(b)+60)
bV= *_i32(a,uint32(b)+56)
bW=bU-bV
bX=int32(*_i8(a,uint32(l3)+3))
if 0<bX{B=1
e6=B<<(uint(base.I64_extend_i32_u(bX)-B)%64)
e7=0-e6
C=base.I64_extend_i32_s(bW)
e8=e6-B
if C<e8{e9=C
}else{e9=e8
}
if C<e7{fa=e7
}else{fa=e9
}
bY=base.I32_wrap_i64(fa)
}else{bY=bW
}
*_i32(a,uint32(l1)+56)=bY
bZ=bU+bV
b0=int32(*_i8(a,uint32(l3)+3))
if 0<b0{D=1
fb=D<<(uint(base.I64_extend_i32_u(b0)-D)%64)
fc=0-fb
E=base.I64_extend_i32_s(bZ)
fd=fb-D
if E<fd{fe=E
}else{fe=fd
}
if E<fc{ff=fc
}else{ff=fe
}
b1=base.I32_wrap_i64(ff)
}else{b1=bZ
}
*_i32(a,uint32(l1)+60)=b1
g= *_i32(a,uint32(f-2432))
iR= *_i32(a,uint32(l1))
fg=d+base.I64_extend_i32_s(g*iR)
b2= *_i32(a,uint32(l1)+4)
n=0
k=n-g
jf=(fg+base.I64_extend_i32_s(b2*k))>>(uint(c)%64)
*_u32(a,uint32(b)+4)=uint32(jf)
jg=(fg+base.I64_extend_i32_s(g*b2))>>(uint(c)%64)
*_u32(a,uint32(b))=uint32(jg)
o= *_i32(a,uint32(f-2496))
b3= *_i32(a,uint32(l1)+8)
b4= *_i32(a,uint32(l1)+12)
j= *_i32(a,uint32(f-2368))
jh=(d+base.I64_extend_i32_s(o*b3)+base.I64_extend_i32_s(b4*j))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(jh)
l=n-o
ji=(base.I64_extend_i32_s(b4*l)+(d+base.I64_extend_i32_s(j*b3)))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(ji)
b5= *_i32(a,uint32(l1)+20)
b6= *_i32(a,uint32(l1)+16)
b7=b5+b6
h=int32(*_i8(a,uint32(l3)+4))
if n<h{F=1
fh=F<<(uint(base.I64_extend_i32_u(h)-F)%64)
fi=0-fh
G=base.I64_extend_i32_s(b7)
fj=fh-F
if G<fj{fk=G
}else{fk=fj
}
if G<fi{fl=fi
}else{fl=fk
}
b8=base.I32_wrap_i64(fl)
}else{b8=b7
}
*_i32(a,uint32(b)+16)=b8
b9=b6-b5
if 0<h{H=1
fm=H<<(uint(base.I64_extend_i32_u(h)-H)%64)
fn=0-fm
I=base.I64_extend_i32_s(b9)
fo=fm-H
if I<fo{fp=I
}else{fp=fo
}
if I<fn{fq=fn
}else{fq=fp
}
ca=base.I32_wrap_i64(fq)
}else{ca=b9
}
*_i32(a,uint32(b)+20)=ca
cb= *_i32(a,uint32(l1)+28)
cc= *_i32(a,uint32(l1)+24)
cd=cb-cc
if 0<h{J=1
fr=J<<(uint(base.I64_extend_i32_u(h)-J)%64)
fs=0-fr
K=base.I64_extend_i32_s(cd)
ft=fr-J
if K<ft{fu=K
}else{fu=ft
}
if K<fs{fv=fs
}else{fv=fu
}
ce=base.I32_wrap_i64(fv)
}else{ce=cd
}
*_i32(a,uint32(b)+24)=ce
cf=cb+cc
if 0<h{L=1
fw=L<<(uint(base.I64_extend_i32_u(h)-L)%64)
fx=0-fw
N=base.I64_extend_i32_s(cf)
fy=fw-L
if N<fy{fz=N
}else{fz=fy
}
if N<fx{fA=fx
}else{fA=fz
}
cg=base.I32_wrap_i64(fA)
}else{cg=cf
}
*_i32(a,uint32(b)+28)=cg
iS= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+32)=iS
jj= *_i64(a,uint32(l1)+44)
*_i64(a,uint32(b)+44)=jj
iT= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(b)+60)=iT
ch= *_i32(a,uint32(l1)+56)
ci= *_i32(a,uint32(l1)+36)
jk=(base.I64_extend_i32_s(j*ch)+(d+base.I64_extend_i32_s(ci*l)))>>(uint(c)%64)
*_u32(a,uint32(b)+36)=uint32(jk)
jl=(base.I64_extend_i32_s(o*ch)+(d+base.I64_extend_i32_s(j*ci)))>>(uint(c)%64)
*_u32(a,uint32(b)+56)=uint32(jl)
cj= *_i32(a,uint32(l1)+52)
ck= *_i32(a,uint32(l1)+40)
jm=(base.I64_extend_i32_s(j*cj)+(d+base.I64_extend_i32_s(ck*l)))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(jm)
cl=0
jn=(base.I64_extend_i32_s(l*cj)+(d+base.I64_extend_i32_s(cl-j*ck)))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(jn)
cm= *_i32(a,uint32(b)+12)
cn= *_i32(a,uint32(b))
co=cm+cn
cp=int32(*_i8(a,uint32(l3)+5))
if cl<cp{O=1
fB=O<<(uint(base.I64_extend_i32_u(cp)-O)%64)
fC=0-fB
P=base.I64_extend_i32_s(co)
fD=fB-O
if P<fD{fE=P
}else{fE=fD
}
if P<fC{fF=fC
}else{fF=fE
}
cq=base.I32_wrap_i64(fF)
}else{cq=co
}
*_i32(a,uint32(l1))=cq
cr= *_i32(a,uint32(b)+8)
cs= *_i32(a,uint32(b)+4)
ct=cr+cs
cu=int32(*_i8(a,uint32(l3)+5))
if 0<cu{Q=1
fG=Q<<(uint(base.I64_extend_i32_u(cu)-Q)%64)
fH=0-fG
R=base.I64_extend_i32_s(ct)
fI=fG-Q
if R<fI{fJ=R
}else{fJ=fI
}
if R<fH{fK=fH
}else{fK=fJ
}
cv=base.I32_wrap_i64(fK)
}else{cv=ct
}
*_i32(a,uint32(l1)+4)=cv
cw=cs-cr
cx=int32(*_i8(a,uint32(l3)+5))
if 0<cx{S=1
fL=S<<(uint(base.I64_extend_i32_u(cx)-S)%64)
fM=0-fL
T=base.I64_extend_i32_s(cw)
fN=fL-S
if T<fN{fO=T
}else{fO=fN
}
if T<fM{fP=fM
}else{fP=fO
}
cy=base.I32_wrap_i64(fP)
}else{cy=cw
}
*_i32(a,uint32(l1)+8)=cy
cz=cn-cm
cA=int32(*_i8(a,uint32(l3)+5))
if 0<cA{U=1
fQ=U<<(uint(base.I64_extend_i32_u(cA)-U)%64)
fR=0-fQ
V=base.I64_extend_i32_s(cz)
fS=fQ-U
if V<fS{fT=V
}else{fT=fS
}
if V<fR{fU=fR
}else{fU=fT
}
cB=base.I32_wrap_i64(fU)
}else{cB=cz
}
*_i32(a,uint32(l1)+12)=cB
iU= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+16)=iU
iV= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+28)=iV
iW= *_i32(a,uint32(b)+24)
fV=d+base.I64_extend_i32_s(g*iW)
cC= *_i32(a,uint32(b)+20)
jo=(fV+base.I64_extend_i32_s(g*cC))>>(uint(c)%64)
*_u32(a,uint32(l1)+24)=uint32(jo)
jp=(fV+base.I64_extend_i32_s(cC*k))>>(uint(c)%64)
*_u32(a,uint32(l1)+20)=uint32(jp)
cD= *_i32(a,uint32(b)+44)
cE= *_i32(a,uint32(b)+32)
cF=cD+cE
cG=int32(*_i8(a,uint32(l3)+5))
if 0<cG{W=1
fW=W<<(uint(base.I64_extend_i32_u(cG)-W)%64)
fX=0-fW
X=base.I64_extend_i32_s(cF)
fY=fW-W
if X<fY{fZ=X
}else{fZ=fY
}
if X<fX{f0=fX
}else{f0=fZ
}
cH=base.I32_wrap_i64(f0)
}else{cH=cF
}
*_i32(a,uint32(l1)+32)=cH
cI= *_i32(a,uint32(b)+40)
cJ= *_i32(a,uint32(b)+36)
cK=cI+cJ
cL=int32(*_i8(a,uint32(l3)+5))
if 0<cL{Y=1
f1=Y<<(uint(base.I64_extend_i32_u(cL)-Y)%64)
f2=0-f1
Z=base.I64_extend_i32_s(cK)
f3=f1-Y
if Z<f3{f4=Z
}else{f4=f3
}
if Z<f2{f5=f2
}else{f5=f4
}
cM=base.I32_wrap_i64(f5)
}else{cM=cK
}
*_i32(a,uint32(l1)+36)=cM
cN=cJ-cI
cO=int32(*_i8(a,uint32(l3)+5))
if 0<cO{aa=1
f6=aa<<(uint(base.I64_extend_i32_u(cO)-aa)%64)
f7=0-f6
ab=base.I64_extend_i32_s(cN)
f8=f6-aa
if ab<f8{f9=ab
}else{f9=f8
}
if ab<f7{ga=f7
}else{ga=f9
}
cP=base.I32_wrap_i64(ga)
}else{cP=cN
}
*_i32(a,uint32(l1)+40)=cP
cQ=cE-cD
cR=int32(*_i8(a,uint32(l3)+5))
if 0<cR{ac=1
gb=ac<<(uint(base.I64_extend_i32_u(cR)-ac)%64)
gc=0-gb
ad=base.I64_extend_i32_s(cQ)
gd=gb-ac
if ad<gd{ge=ad
}else{ge=gd
}
if ad<gc{gf=gc
}else{gf=ge
}
cS=base.I32_wrap_i64(gf)
}else{cS=cQ
}
*_i32(a,uint32(l1)+44)=cS
cT= *_i32(a,uint32(b)+60)
cU= *_i32(a,uint32(b)+48)
cV=cT-cU
cW=int32(*_i8(a,uint32(l3)+5))
if 0<cW{ae=1
gg=ae<<(uint(base.I64_extend_i32_u(cW)-ae)%64)
gh=0-gg
af=base.I64_extend_i32_s(cV)
gi=gg-ae
if af<gi{gj=af
}else{gj=gi
}
if af<gh{gk=gh
}else{gk=gj
}
cX=base.I32_wrap_i64(gk)
}else{cX=cV
}
*_i32(a,uint32(l1)+48)=cX
cY= *_i32(a,uint32(b)+56)
cZ= *_i32(a,uint32(b)+52)
c0=cY-cZ
c1=int32(*_i8(a,uint32(l3)+5))
if 0<c1{ag=1
gl=ag<<(uint(base.I64_extend_i32_u(c1)-ag)%64)
gm=0-gl
ah=base.I64_extend_i32_s(c0)
gn=gl-ag
if ah<gn{gp=ah
}else{gp=gn
}
if ah<gm{gq=gm
}else{gq=gp
}
c2=base.I32_wrap_i64(gq)
}else{c2=c0
}
*_i32(a,uint32(l1)+52)=c2
c3=cY+cZ
c4=int32(*_i8(a,uint32(l3)+5))
if 0<c4{ai=1
gr=ai<<(uint(base.I64_extend_i32_u(c4)-ai)%64)
gs=0-gr
aj=base.I64_extend_i32_s(c3)
gt=gr-ai
if aj<gt{gu=aj
}else{gu=gt
}
if aj<gs{gv=gs
}else{gv=gu
}
c5=base.I32_wrap_i64(gv)
}else{c5=c3
}
*_i32(a,uint32(l1)+56)=c5
c6=cT+cU
c7=int32(*_i8(a,uint32(l3)+5))
if 0<c7{ak=1
gw=ak<<(uint(base.I64_extend_i32_u(c7)-ak)%64)
gx=0-gw
al=base.I64_extend_i32_s(c6)
gy=gw-ak
if al<gy{gz=al
}else{gz=gy
}
if al<gx{gA=gx
}else{gA=gz
}
c8=base.I32_wrap_i64(gA)
}else{c8=c6
}
*_i32(a,uint32(l1)+60)=c8
c9= *_i32(a,uint32(l1)+28)
da= *_i32(a,uint32(l1))
db=c9+da
e=int32(*_i8(a,uint32(l3)+6))
if 0<e{am=1
gB=am<<(uint(base.I64_extend_i32_u(e)-am)%64)
gC=0-gB
an=base.I64_extend_i32_s(db)
gD=gB-am
if an<gD{gE=an
}else{gE=gD
}
if an<gC{gF=gC
}else{gF=gE
}
dc=base.I32_wrap_i64(gF)
}else{dc=db
}
*_i32(a,uint32(b))=dc
dd= *_i32(a,uint32(l1)+24)
de= *_i32(a,uint32(l1)+4)
df=dd+de
if 0<e{ao=1
gG=ao<<(uint(base.I64_extend_i32_u(e)-ao)%64)
gH=0-gG
ap=base.I64_extend_i32_s(df)
gI=gG-ao
if ap<gI{gJ=ap
}else{gJ=gI
}
if ap<gH{gK=gH
}else{gK=gJ
}
dg=base.I32_wrap_i64(gK)
}else{dg=df
}
*_i32(a,uint32(b)+4)=dg
dh= *_i32(a,uint32(l1)+20)
di= *_i32(a,uint32(l1)+8)
dj=dh+di
if 0<e{aq=1
gL=aq<<(uint(base.I64_extend_i32_u(e)-aq)%64)
gM=0-gL
ar=base.I64_extend_i32_s(dj)
gN=gL-aq
if ar<gN{gO=ar
}else{gO=gN
}
if ar<gM{gP=gM
}else{gP=gO
}
dk=base.I32_wrap_i64(gP)
}else{dk=dj
}
*_i32(a,uint32(b)+8)=dk
dl= *_i32(a,uint32(l1)+16)
dm= *_i32(a,uint32(l1)+12)
dn=dl+dm
if 0<e{as=1
gQ=as<<(uint(base.I64_extend_i32_u(e)-as)%64)
gR=0-gQ
at=base.I64_extend_i32_s(dn)
gS=gQ-as
if at<gS{gT=at
}else{gT=gS
}
if at<gR{gU=gR
}else{gU=gT
}
do=base.I32_wrap_i64(gU)
}else{do=dn
}
*_i32(a,uint32(b)+12)=do
dp=dm-dl
if 0<e{au=1
gV=au<<(uint(base.I64_extend_i32_u(e)-au)%64)
gW=0-gV
av=base.I64_extend_i32_s(dp)
gX=gV-au
if av<gX{gY=av
}else{gY=gX
}
if av<gW{gZ=gW
}else{gZ=gY
}
dq=base.I32_wrap_i64(gZ)
}else{dq=dp
}
*_i32(a,uint32(b)+16)=dq
dr=di-dh
if 0<e{aw=1
g0=aw<<(uint(base.I64_extend_i32_u(e)-aw)%64)
g1=0-g0
ax=base.I64_extend_i32_s(dr)
g2=g0-aw
if ax<g2{g3=ax
}else{g3=g2
}
if ax<g1{g4=g1
}else{g4=g3
}
ds=base.I32_wrap_i64(g4)
}else{ds=dr
}
*_i32(a,uint32(b)+20)=ds
dt=de-dd
if 0<e{ay=1
g5=ay<<(uint(base.I64_extend_i32_u(e)-ay)%64)
g6=0-g5
az=base.I64_extend_i32_s(dt)
g7=g5-ay
if az<g7{g8=az
}else{g8=g7
}
if az<g6{g9=g6
}else{g9=g8
}
du=base.I32_wrap_i64(g9)
}else{du=dt
}
*_i32(a,uint32(b)+24)=du
dv=da-c9
if 0<e{aA=1
ha=aA<<(uint(base.I64_extend_i32_u(e)-aA)%64)
hb=0-ha
aB=base.I64_extend_i32_s(dv)
hc=ha-aA
if aB<hc{hd=aB
}else{hd=hc
}
if aB<hb{he=hb
}else{he=hd
}
dw=base.I32_wrap_i64(he)
}else{dw=dv
}
*_i32(a,uint32(b)+28)=dw
jq= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=jq
jr= *_i64(a,uint32(l1)+56)
*_i64(a,uint32(b)+56)=jr
iX= *_i32(a,uint32(l1)+52)
hf=d+base.I64_extend_i32_s(g*iX)
dx= *_i32(a,uint32(l1)+40)
js=(hf+base.I64_extend_i32_s(dx*k))>>(uint(c)%64)
*_u32(a,uint32(b)+40)=uint32(js)
jt=(hf+base.I64_extend_i32_s(g*dx))>>(uint(c)%64)
*_u32(a,uint32(b)+52)=uint32(jt)
iY= *_i32(a,uint32(l1)+48)
hg=d+base.I64_extend_i32_s(g*iY)
dy= *_i32(a,uint32(l1)+44)
ju=(hg+base.I64_extend_i32_s(g*dy))>>(uint(c)%64)
*_u32(a,uint32(b)+48)=uint32(ju)
jv=(hg+base.I64_extend_i32_s(dy*k))>>(uint(c)%64)
*_u32(a,uint32(b)+44)=uint32(jv)
dz= *_i32(a,uint32(b)+60)
dA= *_i32(a,uint32(b))
dB=dz+dA
dC=int32(*_i8(a,uint32(l3)+7))
if 0<dC{aC=1
hh=aC<<(uint(base.I64_extend_i32_u(dC)-aC)%64)
hi=0-hh
aD=base.I64_extend_i32_s(dB)
hj=hh-aC
if aD<hj{hk=aD
}else{hk=hj
}
if aD<hi{hl=hi
}else{hl=hk
}
dD=base.I32_wrap_i64(hl)
}else{dD=dB
}
*_i32(a,uint32(l1))=dD
dE= *_i32(a,uint32(b)+56)
dF= *_i32(a,uint32(b)+4)
dG=dE+dF
dH=int32(*_i8(a,uint32(l3)+7))
if 0<dH{aE=1
hm=aE<<(uint(base.I64_extend_i32_u(dH)-aE)%64)
hn=0-hm
aF=base.I64_extend_i32_s(dG)
ho=hm-aE
if aF<ho{hp=aF
}else{hp=ho
}
if aF<hn{hq=hn
}else{hq=hp
}
dI=base.I32_wrap_i64(hq)
}else{dI=dG
}
*_i32(a,uint32(l1)+4)=dI
dJ= *_i32(a,uint32(b)+52)
dK= *_i32(a,uint32(b)+8)
dL=dJ+dK
dM=int32(*_i8(a,uint32(l3)+7))
if 0<dM{aG=1
hr=aG<<(uint(base.I64_extend_i32_u(dM)-aG)%64)
hs=0-hr
aH=base.I64_extend_i32_s(dL)
ht=hr-aG
if aH<ht{hu=aH
}else{hu=ht
}
if aH<hs{hv=hs
}else{hv=hu
}
dN=base.I32_wrap_i64(hv)
}else{dN=dL
}
*_i32(a,uint32(l1)+8)=dN
dO= *_i32(a,uint32(b)+48)
dP= *_i32(a,uint32(b)+12)
dQ=dO+dP
dR=int32(*_i8(a,uint32(l3)+7))
if 0<dR{aI=1
hw=aI<<(uint(base.I64_extend_i32_u(dR)-aI)%64)
hx=0-hw
aJ=base.I64_extend_i32_s(dQ)
hy=hw-aI
if aJ<hy{hz=aJ
}else{hz=hy
}
if aJ<hx{hA=hx
}else{hA=hz
}
dS=base.I32_wrap_i64(hA)
}else{dS=dQ
}
*_i32(a,uint32(l1)+12)=dS
dT= *_i32(a,uint32(b)+44)
dU= *_i32(a,uint32(b)+16)
dV=dT+dU
dW=int32(*_i8(a,uint32(l3)+7))
if 0<dW{aK=1
hB=aK<<(uint(base.I64_extend_i32_u(dW)-aK)%64)
hC=0-hB
aL=base.I64_extend_i32_s(dV)
hD=hB-aK
if aL<hD{hE=aL
}else{hE=hD
}
if aL<hC{hF=hC
}else{hF=hE
}
dX=base.I32_wrap_i64(hF)
}else{dX=dV
}
*_i32(a,uint32(l1)+16)=dX
dY= *_i32(a,uint32(b)+40)
dZ= *_i32(a,uint32(b)+20)
d0=dY+dZ
d1=int32(*_i8(a,uint32(l3)+7))
if 0<d1{aM=1
hG=aM<<(uint(base.I64_extend_i32_u(d1)-aM)%64)
hH=0-hG
aN=base.I64_extend_i32_s(d0)
hI=hG-aM
if aN<hI{hJ=aN
}else{hJ=hI
}
if aN<hH{hK=hH
}else{hK=hJ
}
d2=base.I32_wrap_i64(hK)
}else{d2=d0
}
*_i32(a,uint32(l1)+20)=d2
d3= *_i32(a,uint32(b)+36)
d4= *_i32(a,uint32(b)+24)
d5=d3+d4
d6=int32(*_i8(a,uint32(l3)+7))
if 0<d6{aO=1
hL=aO<<(uint(base.I64_extend_i32_u(d6)-aO)%64)
hM=0-hL
aP=base.I64_extend_i32_s(d5)
hN=hL-aO
if aP<hN{hO=aP
}else{hO=hN
}
if aP<hM{hP=hM
}else{hP=hO
}
d7=base.I32_wrap_i64(hP)
}else{d7=d5
}
*_i32(a,uint32(l1)+24)=d7
d8= *_i32(a,uint32(b)+32)
d9= *_i32(a,uint32(b)+28)
ea=d8+d9
eb=int32(*_i8(a,uint32(l3)+7))
if 0<eb{aQ=1
hQ=aQ<<(uint(base.I64_extend_i32_u(eb)-aQ)%64)
hR=0-hQ
aR=base.I64_extend_i32_s(ea)
hS=hQ-aQ
if aR<hS{hT=aR
}else{hT=hS
}
if aR<hR{hU=hR
}else{hU=hT
}
ec=base.I32_wrap_i64(hU)
}else{ec=ea
}
*_i32(a,uint32(l1)+28)=ec
ed=d9-d8
ee=int32(*_i8(a,uint32(l3)+7))
if 0<ee{aS=1
hV=aS<<(uint(base.I64_extend_i32_u(ee)-aS)%64)
hW=0-hV
aT=base.I64_extend_i32_s(ed)
hX=hV-aS
if aT<hX{hY=aT
}else{hY=hX
}
if aT<hW{hZ=hW
}else{hZ=hY
}
ef=base.I32_wrap_i64(hZ)
}else{ef=ed
}
*_i32(a,uint32(l1)+32)=ef
eg=d4-d3
eh=int32(*_i8(a,uint32(l3)+7))
if 0<eh{aU=1
h0=aU<<(uint(base.I64_extend_i32_u(eh)-aU)%64)
h1=0-h0
aV=base.I64_extend_i32_s(eg)
h2=h0-aU
if aV<h2{h3=aV
}else{h3=h2
}
if aV<h1{h4=h1
}else{h4=h3
}
ei=base.I32_wrap_i64(h4)
}else{ei=eg
}
*_i32(a,uint32(l1)+36)=ei
ej=dZ-dY
ek=int32(*_i8(a,uint32(l3)+7))
if 0<ek{aW=1
h5=aW<<(uint(base.I64_extend_i32_u(ek)-aW)%64)
h6=0-h5
aX=base.I64_extend_i32_s(ej)
h7=h5-aW
if aX<h7{h8=aX
}else{h8=h7
}
if aX<h6{h9=h6
}else{h9=h8
}
el=base.I32_wrap_i64(h9)
}else{el=ej
}
*_i32(a,uint32(l1)+40)=el
em=dU-dT
en=int32(*_i8(a,uint32(l3)+7))
if 0<en{aY=1
ia=aY<<(uint(base.I64_extend_i32_u(en)-aY)%64)
ib=0-ia
aZ=base.I64_extend_i32_s(em)
ic=ia-aY
if aZ<ic{id=aZ
}else{id=ic
}
if aZ<ib{ie=ib
}else{ie=id
}
eo=base.I32_wrap_i64(ie)
}else{eo=em
}
*_i32(a,uint32(l1)+44)=eo
ep=dP-dO
eq=int32(*_i8(a,uint32(l3)+7))
if 0<eq{a0=1
ig=a0<<(uint(base.I64_extend_i32_u(eq)-a0)%64)
ih=0-ig
a1=base.I64_extend_i32_s(ep)
ii=ig-a0
if a1<ii{ij=a1
}else{ij=ii
}
if a1<ih{ik=ih
}else{ik=ij
}
er=base.I32_wrap_i64(ik)
}else{er=ep
}
*_i32(a,uint32(l1)+48)=er
es=dK-dJ
et=int32(*_i8(a,uint32(l3)+7))
if 0<et{a2=1
il=a2<<(uint(base.I64_extend_i32_u(et)-a2)%64)
im=0-il
a3=base.I64_extend_i32_s(es)
in=il-a2
if a3<in{io=a3
}else{io=in
}
if a3<im{ip=im
}else{ip=io
}
eu=base.I32_wrap_i64(ip)
}else{eu=es
}
*_i32(a,uint32(l1)+52)=eu
ev=dF-dE
ew=int32(*_i8(a,uint32(l3)+7))
if 0<ew{a4=1
iq=a4<<(uint(base.I64_extend_i32_u(ew)-a4)%64)
ir=0-iq
a5=base.I64_extend_i32_s(ev)
is=iq-a4
if a5<is{it=a5
}else{it=is
}
if a5<ir{iu=ir
}else{iu=it
}
ex=base.I32_wrap_i64(iu)
}else{ex=ev
}
*_i32(a,uint32(l1)+56)=ex
ey=dA-dz
ez=int32(*_i8(a,uint32(l3)+7))
if 0<ez{a6=1
iv=a6<<(uint(base.I64_extend_i32_u(ez)-a6)%64)
iw=0-iv
a7=base.I64_extend_i32_s(ey)
ix=iv-a6
if a7<ix{iy=a7
}else{iy=ix
}
if a7<iw{iz=iw
}else{iz=iy
}
eA=base.I32_wrap_i64(iz)
}else{eA=ey
}
*_i32(a,uint32(l1)+60)=eA
m.G0=b- -64
return
}
func Fn32338(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ax,eg,eh,ei,T,U,ej,b,V,ek,el,em,en,bN,bO,W int32
var bP,ay,eo,az,aA,ep,eq,bQ,f,e,aB,er,es,et,z,A int32
var aC,g,h,n,bR,o,bS,i,bT,bU,eu,ev,aD,aE,ew,X int32
var bV,bW,aF,bX,bY,bZ,aG,b0,ex,aH,Y,b1,b2,aI,b3,b4 int32
var b5,p,ey,b6,aJ,ez,B,eA,aK,aL,b7,b8,aM,b9,aN,ca int32
var cb,cc,cd,ce,C,cf,cg,c,eB,eC,eD,ch,Z,ci,eE,eF int32
var D,eG,aO,cj,aa,eH,eI,eJ,eK,eL,eM,ck,ab,cl,eN,eO int32
var eP,cm,cn,co,aP,eQ,cp,cq,eR,eS,cr,eT,eU,eV,cs,aQ int32
var aR,ct,cu,eW,eX,eY,cv,eZ,e0,e1,cw,cx,ac,aS,cy,e2 int32
var cz,aT,cA,cB,E,e3,cC,j,ad,cD,F,e4,ae,cE,aU,G int32
var af,e5,e6,aV,e7,ag,cF,cG,aW,cH,cI,cJ,cK,cL,cM,cN int32
var q,e8,cO,cP,H,aX,e9,r,fa,cQ,aY,ah,cR,cS,aZ,cT int32
var cU,cV,a0,cW,a1,a2,fb,fc,fd,fe,ff,fg,s,cX,ai,cY int32
var a3,a4,cZ,c0,c1,fh,d,c2,c3,c4,c5,a5,fi,a6,a7,aj int32
var c6,c7,c8,t,fj,a8,ak,a9,c9,da,I,al,ba,fk,fl,db int32
var fm,dc,dd,fn,de,bb,bc,df,dg,fo,dh,fp,fq,fr,di,fs int32
var ft,fu,bd,am,be,bf,fv,an,fw,bg,fx,J,dj,bh,dk,fy int32
var bi,ao,bj,dl,dm,dn,u,fz,do,bk,fA,K,fB,bl,bm,dp int32
var dq,bn,dr,bo,ds,dt,du,dv,dw,L,dx,dy,fC,fD,fE,fF int32
var fG,fH,fI,fJ,bp,k,v,ap,fK,aq,fL,fM,fN,fO,fP,w int32
var fQ,dz,N,dA,dB,fR,fS,dC,bq,dD,x,O,br,ar,fT,fU int32
var dE,dF,l,dG,fV,fW,bs,bt,fX,as,dH,dI,bu,dJ,dK,dL int32
var bv,dM,fY,bw,at,dN,dO,bx,dP,dQ,dR,y,fZ,dS,by,f0 int32
var P,f1,bz,bA,dT,dU,bB,dV,bC,dW,dX,dY,dZ,d0,Q,d1 int32
var d2,d3,f2,f3,f4,bD,au,d4,f5,d5,d6,bE,d7,bF,d8,d9 int32
var av,f6,f7,f8,aw,f9,ga,gb,gc,gd,ge,gf,gg,gh,gi,gj int32
var bG,gk,ea,gl,gm,gn,gp,gq,bH,eb,ec,bI,gr,gs,gt,R int32
var ed,ee int64
var S,gu,ef,bJ,bK,bL,bM float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=eU,e0,fb,ff,fq,ft,fD,fF,fH,fT,ga,gc,ge,gg,gi,gn
ax=0
eg=m.G0
eh=m.G4
if eg-eh<65536{goto u
}
ei=m.G0
T=ei-16
m.G0=T
U=0
*_i32(a,uint32(T)+12)=U
ej=m.G0
b=ej-304
m.G0=b
*_i32(a,uint32(l3))=U
V=T+12
ek= *_i32(a,uint32(V))
if U<ek{goto v
}
em=int32(*_u8(a,uint32(l0)+208))
if em!=0{goto w
}
bN=1
bO= *_i32(a,uint32(l0)+224)
if uint32(bO)<=uint32(bN){goto x
}
W=bO
y:ed=base.I64_extend_i32_u(W)*96
if base.I32_wrap_i64(int64(uint64(ed)>>32))!=0{goto z
}
bP=base.I32_wrap_i64(ed)|8
A:ay=Fn34278(m,bP)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if ay!=0{goto B
}
f=ax
C:e=l0+112
aB= *_i32(a,uint32(l0)+188)
er=int32(*_u16(a,uint32(aB)+8))
es= *_i32(a,uint32(aB)+4)
et= *_i32(a,uint32(l2)+4)
*_i64(a,uint32(b)+264)= -4294967296
*_i32(a,uint32(b)+260)=25935596
z=l0+120
A=U
aC=aB
g=et
h=es+er
l:n=A+1
bR=n<<4
o=aC+bR
bS= *_i32(a,uint32(o)+4)
i=bS-h
bT= *_i32(a,uint32(o))
if h!=bS{goto D
}
E:c=g+i
if bT==1{goto F
}
if bT&-2==2{goto G
}
ch= *_i32(a,uint32(l0)+188)
Z=int32(*_i16(a,uint32(ch+A<<4+42)))
ci= *_i32(a,uint32(ch+bR)+12)
eE=int32(*_i16(a,uint32(o)+10))
eF= *_i32(a,uint32(o))
*_i32(a,uint32(b)+196)=26254004
if n<ci{goto H
}
D=n
I:eG=2
*_u16(a,uint32(b)+200)=uint16(eG)
aO=f+Z*96
cj= *_i32(a,uint32(l0)+244)
if cj==0{goto i
}
aa=Fn35250(m,cj,n)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if aa==0{goto i
}
eI=Fn15043(m,aa,25842296,25852404,0)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if eI!=0{goto i
}
*_i32(a,uint32(b)+264)=c
eK= *_i32(a,uint32(aa))
eL= *_i32(a,uint32(eK)+28)
m.T0[eL].(func(*base.Module,int32,int32,int32,int32))(m,aa,l1,aO,b+260)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
ck= *_i32(a,uint32(b)+264)
if ck!=c{aw=ck
goto j
}
*_i32(a,uint32(l2)+8)=c
c:gc=Fn35521(m,b+196)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
J:bH=0
if f==bH{R=bH
goto d
}
eb= *_i32(a,uint32(f-4))
if eb!=0{goto K
}
m:Fn33742(m,f-8)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
R=bH
d:m.G0=b+304
m.G0=T+16
return R
u:base.Wasm_trap_unreachable()
for{}
v:el= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+8)=el
R=ax
goto d
w: *_i32(a,uint32(V))=65804
en= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+8)=en
R=ax
goto d
x:W=bN
goto y
z:bP= -1
goto A
a:return 0
B: *_i32(a,uint32(ay)+4)=W
az=ay+8
aA=az
L:ep=Fn32037(m,aA)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
bQ=96
if ep+bQ!=az+W*96{aA=aA+bQ
goto L
}
f=az
goto C
M: *_i32(a,uint32(l2)+8)=g
goto J
D:bU=int32(*_u16(a,uint32(l1)+4))
if bU&1!=0{goto N
}
ev= *_i32(a,uint32(l1)+16)
aD=base.I32_extend16_s(bU)
if aD&2!=0{goto O
}
aE=ev
P:ew= *_i32(a,uint32(l1)+8)
if aD<0{goto Q
}
X=aD>>5
R:if g<X{goto S
}
bV=X
T:bW=0
if bW<=g{goto U
}
aF=bW
V:bX=X-aF
if i<bX{goto W
}
bY=bX
X:bZ=0
if bZ<=i{goto Y
}
aG=bZ
Z:b0=int32(*_u16(a,uint32(z)+4))
if b0&1!=0{C=255
goto e
}
ex= *_i32(a,uint32(z)+8)
aH=base.I32_extend16_s(b0)
if aH<0{goto aa
}
Y=aH>>5
ab:if h<Y{goto ac
}
b1=Y
ad:b2=0
if b2<=h{goto ae
}
aI=b2
af:b3=Y-aI
if i<b3{goto ag
}
b4=b3
ah:b5=0
if b5<=i{goto ai
}
p=b5
aj:if aE==0{goto ak
}
ey= *_i32(a,uint32(z)+16)
b6=aF<<1
aJ=aE+b6
if aG<0{goto al
}
B=aG
am:eA=base.B2i32(p<B)
aK=base.B2i32(B<p)-eA
if p<B{goto an
}
aL=B
ao:if aL<=0{C=aK
goto e
}
if aH&2!=0{goto ap
}
b7=ey
aq:b8=aI<<1+b7
if b8==aJ{C=aK
goto e
}
aM=b8
b9=aL+1
aN=aJ
ar:ca=int32(*_u16(a,uint32(aM)))
cb=int32(*_u16(a,uint32(aN)))
if ca==cb{goto as
}
C=int32(uint32(ca-cb)>>15)|1
e:cf=base.I32_extend8_s(C)
at:cg=cf
au:if cg!=0{goto M
}
goto E
N:eu=int32(*_u8(a,uint32(l0)+124))
cg=(eu^ -1)&1
goto au
O:aE=l1+6
goto P
Q:X=ew
goto R
S:bV=g
goto T
U:aF=bV
goto V
W:bY=i
goto X
Y:aG=bY
goto Z
aa:Y=ex
goto ab
ac:b1=h
goto ad
ae:aI=b1
goto af
ag:b4=i
goto ah
ai:p=b4
goto aj
ak:cf=base.I32_extend8_s(base.B2i32(p!=0))
goto at
al:ez=Fn35766(m,aJ+b6)
a=m.M
B=ez
goto am
an:aL=p
goto ao
ap:b7=l0+126
goto aq
as:cc=2
cd=1
ce=b9-cd
if cd<ce{aM=aM+cc
b9=ce
aN=aN+cc
goto ar
}
C=aK
goto e
F: *_i32(a,uint32(l2)+4)=c
R=f
goto d
G:eB= *_i32(a,uint32(o)+4)
eC=int32(*_u16(a,uint32(o)+8))
eD= *_i32(a,uint32(l0)+188)
A=n
aC=eD
g=c
h=eB+eC
goto l
H:D=ci
goto I
k:gk= *_i32(a,uint32(l0)+188)
ea=gk+D<<4
gl= *_i32(a,uint32(ea)+4)
gm=int32(*_u16(a,uint32(ea)+8))
gn=Fn35521(m,b+196)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq= *_i32(a,uint32(l0)+188)
A=D
aC=gq
g=bG
h=gl+gm
goto l
av:ge=Fn35521(m,b+4)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
gg=Fn35521(m,b+68)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
gi=Fn35521(m,b+132)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
bG=H
goto k
f: *_i32(a,uint32(l2)+8)=c
ga=Fn35521(m,b+132)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
goto c
j:f9= *_i32(a,uint32(l3))
if Z<f9{bG=aw
goto k
}
*_i32(a,uint32(l3))=Z+1
bG=aw
goto k
i:if uint32(eF-5)<2{goto aw
}
ab=0
ax:if ab!=0{goto ay
}
az:eP=2
*_u16(a,uint32(b)+136)=uint16(eP)
*_i32(a,uint32(b)+132)=26254004
cm= *_i32(a,uint32(l0)+188)
cn=D+1
co=4
aP=cm+cn<<(uint(co)%32)
eQ= *_i32(a,uint32(aP))
cp=D<<(uint(co)%32)
cq=cm+cp
eR= *_i32(a,uint32(cq)+4)
eS=int32(*_u16(a,uint32(cq)+8))
cr=eR+eS
eT= *_i32(a,uint32(aP)+4)
eU=Fn35560(m,b+132,z,cr,eT-cr)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if eQ&-5!=1{goto aA
}
aB:ac=int32(*_u16(a,uint32(b)+136))
if 32<=uint32(ac){goto aC
}
e8= *_i32(a,uint32(l1)+8)
cO=int32(*_i16(a,uint32(l1)+4))
if cO<0{goto aD
}
cP=cO>>5
aE:H=cP
aF:if H<0{goto f
}
aX=H-c
e9=m.G0
r=e9-16
m.G0=r
fa= *_i32(a,uint32(l1)+8)
cQ=int32(*_u16(a,uint32(l1)+4))
aY=base.I32_extend16_s(cQ)
if aY<0{goto aG
}
ah=aY>>5
aH:if c<ah{goto aI
}
cR=ah
aJ:cS=0
if cS<=c{goto aK
}
aZ=cS
aL:if cQ&17==0{goto aM
}
aN:a1= -2
a2=l1+6
n: *_i32(a,uint32(r)+12)=a2+aZ<<1
fb=Fn35510(m,b+68,0,r+12,a1)
a=m.M
fc= *_i32(a,uint32(r)+12)
*_i32(a,uint32(r)+8)=fc
m.G0=r+16
fd=2
*_u16(a,uint32(b)+8)=uint16(fd)
*_i32(a,uint32(b)+4)=26254004
fe=123
*_u16(a,uint32(b)+272)=uint16(fe)
ff=Fn35502(m,b+4,b+272,0,1)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
s=b+272
cX=16
ai=Z
cY=0
a3=s
aO:a4=10
cZ=base.I32_div_u_s(ai,a4)
c0=ai-cZ*a4
if c0<a4{goto aP
}
c1=55
aQ:fh=c1+c0
*_u16(a,uint32(a3))=uint16(fh)
d=cY+1
c2=a3+2
if uint32(ai)<10{goto aR
}
if d<cX{ai=cZ
cY=d
a3=c2
goto aO
}
aR:if 0<=d{t=d
goto o
}
c3=0-d
if c3&7!=0{goto aS
}
a7=d
aT:if uint32(c3-1)<7{t=0
goto o
}
aj=s+a7<<1
c6=a7
aU:ee=13511005043687472
*_i64(a,uint32(aj))=ee
c7=8
*_i64(a,uint32(aj+c7))=ee
c8=c6+c7
if c8!=0{aj=aj+16
c6=c8
goto aU
}
t=0
o:if t<cX{goto aV
}
aW:if uint32(t)<2{goto p
}
a8=s+t<<1
ak=0
if ak<=d{goto aX
}
a9=ak
aY:c9=1
da=int32(uint32(a9)>>(uint(c9)%32))
if da!=c9{goto aZ
}
bc=ak
a0:df=1
dg=a8+(bc^-1)<<(uint(df)%32)
fo=int32(*_u16(a,uint32(dg)))
dh=s+bc<<(uint(df)%32)
fp=int32(*_u16(a,uint32(dh)))
*_u16(a,uint32(dg))=uint16(fp)
*_u16(a,uint32(dh))=uint16(fo)
p:fq=Fn35502(m,b+4,b+272,0,-1)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
di=b+272
*_i32(a,uint32(b))=di
fs=125
*_u16(a,uint32(b)+272)=uint16(fs)
ft=Fn35502(m,b+4,di,0,1)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
bd=int32(*_i16(a,uint32(b)+72))
am=int32(*_i16(a,uint32(b)+8))
if am&1!=0{goto a1
}
be=b+68
bf=0
fv= *_i32(a,uint32(b)+76)
if bd<bf{goto a2
}
an=bd>>5
a3:fw= *_i32(a,uint32(b)+20)
if am&2!=0{goto a4
}
bg=fw
a5:fx= *_i32(a,uint32(b)+12)
if am<0{goto a6
}
J=am>>5
a7:dj=0
if dj<J{goto a8
}
bh=dj
a9:dk=int32(*_u16(a,uint32(be)+4))
if dk&1!=0{L=255
goto g
}
fy= *_i32(a,uint32(be)+8)
bi=base.I32_extend16_s(dk)
if bi<0{goto ba
}
ao=bi>>5
bb:if bf<ao{goto bc
}
bj=ao
bd:dl=ao-bj
if an<dl{goto be
}
dm=dl
bf:dn=0
if dn<=an{goto bg
}
u=dn
bh:if bg==0{goto bi
}
fz= *_i32(a,uint32(be)+16)
do=J&(J>>31)<<1
bk=bg+do
if bh<0{goto bj
}
K=bh
bk:fB=base.B2i32(u<K)
bl=base.B2i32(K<u)-fB
if u<K{goto bl
}
bm=K
bm:if bm<=0{L=bl
goto g
}
if bi&2!=0{goto bn
}
dp=fz
bo:dq=bj<<1+dp
if dq==bk{L=bl
goto g
}
bn=dq
dr=bm+1
bo=bk
bp:ds=int32(*_u16(a,uint32(bn)))
dt=int32(*_u16(a,uint32(bo)))
if ds==dt{goto bq
}
L=int32(uint32(ds-dt)>>15)|1
g:dx=base.I32_extend8_s(L)
br:dy=dx
bs:if dy==0{goto av
}
Fn32054(m,aO,b+68)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
fD=Fn35521(m,b+4)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
fF=Fn35521(m,b+68)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
fH=Fn35521(m,b+132)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
aw=H
goto j
q:if ab==2{goto bt
}
if uint32(ab-3)<=2{goto bu
}
*_i32(a,uint32(V))=5
goto c
aw:ab=eE
goto ax
ay:cl= *_i32(a,uint32(l0)+244)
if cl==0{goto q
}
eN=Fn35250(m,cl,n)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if eN==0{goto q
}
goto az
aA:cs=cn
aQ=aP
aR=cp+36
bv:ct= *_i32(a,uint32(l0)+188)
cu=ct+aR
eW= *_i32(a,uint32(cu-4))
eX= *_i32(a,uint32(aQ)+4)
eY=int32(*_u16(a,uint32(aQ)+8))
cv=eX+eY
eZ= *_i32(a,uint32(cu))
e0=Fn35560(m,b+132,z,cv,eZ-cv)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
cw=1
cx=cs+cw
if eW&-5!=cw{cs=cx
aQ=ct+cx<<4
aR=aR+16
goto bv
}
goto aB
aC:aS=int32(*_i16(a,uint32(l1)+4))
cy=aS>>5
if c<0{goto bw
}
cz= *_i32(a,uint32(l1)+8)
if aS<0{goto bx
}
aT=cy
by:if c<aT{goto bz
}
cA=aT
bA:cB=cz
E=cA
bB:if ac&1!=0{goto f
}
e3= *_i32(a,uint32(b)+140)
cC=base.I32_extend16_s(ac)
if cC<0{goto bC
}
j=cC>>5
bD:if j<0{goto f
}
ad=j&(j>>31)
cD=j-ad
if uint32(j)<uint32(cD){goto bE
}
F=cD
bF:if F==0{goto f
}
e4= *_i32(a,uint32(b)+148)
if ac&2!=0{goto bG
}
ae=e4
bH:if aS<0{goto bI
}
cE=cy
bJ:aU=cE-E
G= -1
if F==0{q=G
goto b
}
if ad<0{q=G
goto b
}
if ae==0{q=G
goto b
}
af=int32(*_i16(a,uint32(l1)+4))
if af&1!=0{q=G
goto b
}
if F<0{goto bK
}
bL:e6= *_i32(a,uint32(l1)+16)
if af&2!=0{goto bM
}
aV=e6
bN:e7= *_i32(a,uint32(l1)+8)
if af<0{goto bO
}
ag=af>>5
bP:if E<ag{goto bQ
}
cF=ag
bR:cG=0
if cG<=E{goto bS
}
aW=cG
bT:cH=ag-aW
if aU<cH{goto bU
}
cI=cH
bV:cJ=0
if cJ<=aU{goto bW
}
cK=cJ
bX:cL=1
cM=Fn35764(m,aV+aW<<1,cK,ae+ad<<(uint(cL)%32),F)
a=m.M
if cM!=0{goto bY
}
cN= -1
bZ:q=cN
b:H=q
goto aF
bw:e2= *_i32(a,uint32(l1)+8)
cB=e2
E=0
goto bB
bx:aT=cz
goto by
bz:cA=c
goto bA
bC:j=e3
goto bD
bE:F=j
goto bF
bG:ae=b+138
goto bH
bI:cE=cB
goto bJ
bK:e5=int32(*_u16(a,uint32(ae+ad<<1)))
if e5==0{q=G
goto b
}
goto bL
bM:aV=l1+6
goto bN
bO:ag=e7
goto bP
bQ:cF=E
goto bR
bS:aW=cF
goto bT
bU:cI=aU
goto bV
bW:cK=cI
goto bX
bY:cN=(cM-aV)>>(uint(cL)%32)
goto bZ
aD:cP=e8
goto aE
aG:ah=fa
goto aH
aI:cR=c
goto aJ
aK:aZ=cR
goto aL
aM:cT=ah-aZ
if aX<cT{goto b0
}
cU=cT
b1:cV=0
if cV<=aX{goto b2
}
a0=cV
b3:if aY&2!=0{goto b4
}
cW= *_i32(a,uint32(l1)+16)
if cW!=0{a1=a0
a2=cW
goto n
}
goto aN
b0:cU=aX
goto b1
b2:a0=cU
goto b3
b4:a1=a0
a2=l1+6
goto n
aP:c1=48
goto aQ
aS:c4=0
c5=c4
a5=c2
b5:fi=48
*_u16(a,uint32(a5))=uint16(fi)
a6=c5-1
if c4-(d-1^-1)&7!=a6{c5=a6
a5=a5+2
goto b5
}
a7=d-a6
goto aT
aV:fj=0
*_u16(a,uint32(s+t<<1))=uint16(fj)
goto aW
aX:a9=d
goto aY
aZ:I=s
al=a8-2
ba=ak
b6:fk=int32(*_u16(a,uint32(al)))
fl=int32(*_u16(a,uint32(I)))
*_u16(a,uint32(al))=uint16(fl)
*_u16(a,uint32(I))=uint16(fk)
db=a8+(ba^2147483646)<<1
fm=int32(*_u16(a,uint32(db)))
dc=2
dd=I+dc
fn=int32(*_u16(a,uint32(dd)))
*_u16(a,uint32(db))=uint16(fn)
*_u16(a,uint32(dd))=uint16(fm)
de=4
bb=ba+dc
if da&2147483646!=bb{I=I+de
al=al-de
ba=bb
goto b6
}
if a9&2==0{goto p
}
bc=bb
goto a0
a1:dy=(bd^ -1)&1
goto bs
a2:an=fv
goto a3
a4:bg=b+10
goto a5
a6:J=fx
goto a7
a8:bh=J
goto a9
ba:ao=fy
goto bb
bc:bj=bf
goto bd
be:dm=an
goto bf
bg:u=dm
goto bh
bi:dx=base.I32_extend8_s(base.B2i32(u!=0))
goto br
bj:fA=Fn35766(m,bk+do)
a=m.M
K=fA
goto bk
bl:bm=u
goto bm
bn:dp=b+74
goto bo
bq:du=2
dv=1
dw=dr-dv
if dv<dw{bn=bn+du
dr=dw
bo=bo+du
goto bp
}
L=bl
goto g
b7:Fn32050(m,aO,bM)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
f8= *_i32(a,uint32(b)+264)
aw=f8
goto j
bt: *_i32(a,uint32(b)+264)=c
fJ= *_i32(a,uint32(e)+80)
bp=b+260
k= *_i32(a,uint32(bp)+4)
v=k
ap=A+3
S=math.Float64frombits(uint64(0x7ff8000000000000))
b8:if fJ<=ap{av=v
bM=S
goto r
}
fK= *_i32(a,uint32(e)+76)
aq=fK+ap<<4
fL= *_i32(a,uint32(aq))
if fL==6{av=v
bM=S
goto r
}
fM= *_i32(a,uint32(aq))
switch fM-12{case 0:goto b9
case 1:goto ca
default:ef=float64(-1.23456789e+08)
}
cb:bJ=ef
cc:w=ap+2
fQ= *_i32(a,uint32(e)+76)
dz= *_i32(a,uint32(fQ+w<<4)+12)
if w<dz{goto cd
}
N=w
ce:dA= *_i32(a,uint32(e)+76)
dB=dA+w<<4
fR= *_i32(a,uint32(dB)+4)
fS=int32(*_u16(a,uint32(dB)+8))
dC=0
bq=w
dD=dA
x=fR+fS
cf:O=dD+bq<<4+24
br=bq
cg:ar=br+1
fT=base.B2i32(N==ar)
if N==ar{goto ch
}
fU= *_i32(a,uint32(O-8))
if fU!=2{O=O+16
br=ar
goto cg
}
ch:dE=O-4
dF= *_i32(a,uint32(dE))
l=dF-x
if dF==x{goto s
}
dG=int32(*_u16(a,uint32(e)+12))
if dG&1!=0{goto ci
}
fW= *_i32(a,uint32(e)+24)
bs=base.I32_extend16_s(dG)
if bs&2!=0{goto cj
}
bt=fW
ck:fX= *_i32(a,uint32(e)+16)
if bs<0{goto cl
}
as=bs>>5
cm:if x<as{goto cn
}
dH=as
co:dI=0
if dI<=x{goto cp
}
bu=dI
cq:dJ=as-bu
if l<dJ{goto cr
}
dK=dJ
cs:dL=0
if dL<=l{goto ct
}
bv=dL
cu:dM=int32(*_u16(a,uint32(l1)+4))
if dM&1!=0{Q=255
goto h
}
fY= *_i32(a,uint32(l1)+8)
bw=base.I32_extend16_s(dM)
if bw<0{goto cv
}
at=bw>>5
cw:if k<at{goto cx
}
dN=at
cy:dO=0
if dO<=k{goto cz
}
bx=dO
cA:dP=at-bx
if l<dP{goto cB
}
dQ=dP
cC:dR=0
if dR<=l{goto cD
}
y=dR
cE:if bt==0{goto cF
}
fZ= *_i32(a,uint32(l1)+16)
dS=bu<<1
by=bt+dS
if bv<0{goto cG
}
P=bv
cH:f1=base.B2i32(y<P)
bz=base.B2i32(P<y)-f1
if y<P{goto cI
}
bA=P
cJ:if bA<=0{Q=bz
goto h
}
if bw&2!=0{goto cK
}
dT=fZ
cL:dU=bx<<1+dT
if dU==by{Q=bz
goto h
}
bB=dU
dV=bA+1
bC=by
cM:dW=int32(*_u16(a,uint32(bB)))
dX=int32(*_u16(a,uint32(bC)))
if dW==dX{goto cN
}
Q=int32(uint32(dW-dX)>>15)|1
h:d1=base.I32_extend8_s(Q)
cO:d2=d1
cP:if d2==0{goto s
}
bD= -1
cQ:if bD<0{bE=v
bK=S
goto t
}
au=bD+k
if au<=v{bE=v
bK=S
goto t
}
d4=0
f5= *_i32(a,uint32(l1)+8)
d5=int32(*_i16(a,uint32(l1)+4))
if d5<d4{goto cR
}
d6=d5>>5
cS:if d6==au{bF=au
d8=w
bL=bJ
d9=d4
goto cT
}
bE=au
bK=bJ
t:d7=1
bF=bE
d8=N+d7
bL=bK
d9=d7
cT:if d9!=0{v=bF
ap=d8
S=bL
goto b8
}
av=bF
bM=bL
r:if av==k{goto cU
}
*_i32(a,uint32(bp)+4)=av
cV:f6= *_i32(a,uint32(b)+264)
if f6!=c{goto b7
}
*_i32(a,uint32(l2)+8)=c
goto c
ca:fO= *_i32(a,uint32(e)+88)
fP=int32(*_i16(a,uint32(aq)+10))
gu= *_f64(a,uint32(fO+fP<<3))
ef=gu
goto cb
b9:fN=int32(*_i16(a,uint32(aq)+10))
bJ=base.F64_convert_i32_s(fN)
goto cc
cd:N=dz
goto ce
s:d3=dC+l
if N==ar{bD=d3
goto cQ
}
f2= *_i32(a,uint32(dE))
f3=int32(*_u16(a,uint32(O)))
f4= *_i32(a,uint32(e)+76)
dC=d3
bq=br+1
dD=f4
x=f2+f3
goto cf
ci:fV=int32(*_u8(a,uint32(l1)+4))
d2=(fV^ -1)&1
goto cP
cj:bt=l0+126
goto ck
cl:as=fX
goto cm
cn:dH=x
goto co
cp:bu=dH
goto cq
cr:dK=l
goto cs
ct:bv=dK
goto cu
cv:at=fY
goto cw
cx:dN=k
goto cy
cz:bx=dN
goto cA
cB:dQ=l
goto cC
cD:y=dQ
goto cE
cF:d1=base.I32_extend8_s(base.B2i32(y!=0))
goto cO
cG:f0=Fn35766(m,by+dS)
a=m.M
P=f0
goto cH
cI:bA=y
goto cJ
cK:dT=l1+6
goto cL
cN:dY=2
dZ=1
d0=dV-dZ
if dZ<d0{bB=bB+dY
dV=d0
bC=bC+dY
goto cM
}
Q=bz
goto h
cR:d6=f5
goto cS
cU: *_i32(a,uint32(bp)+8)=k
goto cV
bu: *_i32(a,uint32(V))=16
goto c
K:ec=96
bI=eb*ec+f-ec
cW:gr=Fn32044(m,bI)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
if gr!=f{bI=bI-96
goto cW
}
goto m
goto m
}
func Fn32408(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var z,fw,q,fx,W,a2,X,A,fy,fz,b,j,r,fA,Y,cj int32
var c,fB,o,au,av,ck,cl,Z,fC,a3,fD,cm,cn,co,h,aa int32
var cp,B,fE,fF,aw,cq,fG,cr,a4,a5,fH,cs,ct,C,fI,cu int32
var a6,a7,fJ,cv,cw,a8,ab,D,fK,a9,ba,cx,fL,fM,fN,cy int32
var E,fO,bb,F,fP,fQ,fR,fS,fT,fU,fV,fW,fX,v,w,x int32
var fY,G,H,ac,cz,cA,cB,cC,cD,fZ,I,ax,cE,f0,y,ay int32
var J,bc,cF,cG,f1,k,az,f2,cH,aA,K,aB,aC,bd,cI,be int32
var aD,bf,cJ,f3,cK,f4,cL,f5,f6,bg,ad,cM,bh,cN,cO,bi int32
var bj,f7,f8,cP,cQ,cR,cS,cT,cU,cV,L,aE,aF,aG,bk,cW int32
var bl,aH,bm,cX,f9,cY,ga,cZ,gb,gc,bn,ae,c0,bo,c1,c2 int32
var bp,bq,gd,ge,c3,c4,c5,c6,c7,c8,c9,af,br,da,db,dc int32
var dd,de,df,dg,dh,di,ag,bs,aI,bt,dj,dk,dl,bu,N,dm int32
var dn,do,bv,dp,i,dq,bw,dr,p,ds,s,dt,gf,du,gg,dv int32
var gh,dw,gi,dx,gj,dy,gk,dz,gl,gm,dA,dB,dC,gn,dD,gp int32
var dE,bx,gq,gr,aJ,ah,dF,gs,gt,dG,aK,gu,dH,dI,dJ,by int32
var dK,aL,ai,bz,bA,d,dL,aj,ak,gv,al,dM,bB,bC,am,bD int32
var dN,gw,gx,O,dO,gy,dP,dQ,gz,aM,bE,dR,dS,bF,dT,aN int32
var dU,bG,aO,an,ao,dV,gA,gB,dW,dX,dY,P,dZ,gC,d0,d1 int32
var gD,aP,bH,aQ,ap,d2,d3,aR,gE,bI,bJ,d4,d5,bK,d6,aS int32
var d7,d8,d9,bL,gF,bM,ea,eb,gG,ec,aq,e,bN,bO,bP,ed int32
var Q,gH,bQ,f,gI,gJ,g,aT,R,bR,ee,bS,bT,ef,gK,bU int32
var eg,eh,ei,ej,ek,el,l,n,em,gL,en,gM,eo,gN,ep,gO int32
var eq,gP,er,gQ,es,gR,et,gS,aU,eu,gT,gU,gV,gW,ev,aV int32
var aW,ew,ex,ey,bV,ez,gX,bW,eA,gY,gZ,S,eB,eC,g0,eD int32
var eE,g1,eF,eG,g2,eH,eI,g3,eJ,aX,eK,eL,eM,eN,eO,eP int32
var bX,eQ,g4,eR,bY,eS,eT,eU,eV,ar,bZ,eW,as,at,b0,eX int32
var eY,eZ,T,e0,e1,e2,b1,e3,b2,b3,g5,e4,e5,e6,e7,e8 int32
var e9,aY,t,u,fa,g6,fb,g7,fc,g8,fd,g9,fe,ha,ff,hb int32
var fg,hc,aZ,hd,fh,fi,he,b4,hf,fj,b5,hg,a0,fk,fl,fm int32
var hh,fn,hi,hj,b6,b7,b8,fo,fp,b9,hk,ca,fq,fr,hl,hm int32
var hn,ho,cb,cc,cd,hp,hq,hr,U,hs,ce,ht,hu,hv,hw,hx int32
var hy,hz,cf,hA,a1,hB,hC,hD,cg int32
var hE,hF,hG,V,fs,ch,hH,ft,fu,fv,hI,ci int64
_,_=fY,gv
z=0
fw=m.G0
q=fw-96
m.G0=q
fx= *_i32(a,uint32(l0)+12)
if fx==z{cg=q
goto l
}
W=q+8
a2=0
*_u8(a,uint32(W)+8)=uint8(a2)
*_i32(a,uint32(W)+4)=34
*_i32(a,uint32(W))=q+20
X=q+68
*_u8(a,uint32(X)+24)=uint8(a2)
*_i64(a,uint32(X)+16)=8927
*_i64(a,uint32(X)+8)=11884901889
*_i64(a,uint32(X))=4294967291705032713
*_i32(a,uint32(X)+12)=3
*_i32(a,uint32(W)+76)=a2
A=Fn32405(m,l0,W,l2)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
fz= *_i32(a,uint32(l2))
if 0<fz{a1=q
goto m
}
b= *_i32(a,uint32(A))
j= *_i32(a,uint32(l1))
r=A+60
fA=m.G0
Y=fA-16
m.G0=Y
cj=0
*_i32(a,uint32(Y)+12)=cj
c=Y+12
fB=m.G0
o=fB-256
m.G0=o
*_i32(a,uint32(o)+252)=cj
au=int32(*_u8(a,uint32(j)+8))
av=int32(*_u8(a,uint32(b)+8))
ck=(au^av)&128
cl=av|au
if cl&112!=0{goto y
}
v= *_i32(a,uint32(b))
w= *_i32(a,uint32(j))
if w<v{goto z
}
x=w
A:fY=base.B2i32(v<w)
if v<w{goto B
}
G=b
C:if v<w{goto D
}
H=j
E:if v<w{goto F
}
ac=w
G:if 3<=ac{goto H
}
if x<=49{goto I
}
dD=x
J:gp=int32(*_u8(a,uint32(ac)+uint32(_consts[94])))
dE=dD+gp
if 146<=uint32(dE){goto K
}
aJ=x
ah=o
dF=z
L:gs=0
*_u8(a,uint32(ah))=uint8(gs)
if aJ<=49{goto M
}
dG=aJ
N:aK= *_i32(a,uint32(H))
if aK<=49{goto O
}
dH=aK
P:dI=9
dJ=G+dI
by=H+dI
dK=0
aL=1
ai=dK
bz=dK
Q:bA=int32(*_u8(a,uint32(ai+by)))
if bA!=0{goto R
}
gF=0
*_u8(a,uint32(aL+ah))=uint8(gF)
bM=aL+1
S:ea=1
eb=ai+ea
if uint32(by+eb)<uint32(by+dH){aL=bM
ai=eb
bz=bz-ea
goto Q
}
ec=bM
T:aq=ec
e=ah
bN=dF
bO=z
bP=z
n: *_u8(a,uint32(b)+8)=uint8(ck)
if uint32(aq+e-1)<uint32(e){f=aq
goto i
}
ed=e-1
Q=aq
U:gH=int32(*_u8(a,uint32(Q+ed)))
if gH!=0{f=Q
goto i
}
if Q==1{f=Q
goto i
}
bQ=Q-1
if uint32(e)<=uint32(ed+bQ){Q=bQ
goto U
}
f=bQ
i: *_i32(a,uint32(b))=f
gI= *_i32(a,uint32(H)+4)
gJ= *_i32(a,uint32(G)+4)
*_i32(a,uint32(b)+4)=gI+gJ
g=o+252
aT= *_i32(a,uint32(r))
R=f-aT
if R<=0{goto V
}
gV= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=gV+R
gW= *_i32(a,uint32(c))
*_i32(a,uint32(c))=gW|2048
ev=1
aV= *_i32(a,uint32(g))
if aV<=ev{goto W
}
*_i32(a,uint32(g))=1
if aT<0{goto e
}
aW=ev
X:if R==1{ar=e
bZ=aW
eW=0
goto Y
}
ew=f+(aT^ -1)
ex=3
ey=ew&ex
if uint32(ex)<=uint32(R-2){goto Z
}
eN=e
eO=aW
aa:eP=ey
bX=eN
eQ=eO
ab:g4=int32(*_u8(a,uint32(bX)))
if g4!=0{goto ac
}
bY=eQ
ad:eS=1
eT=eP-eS
if eT!=0{eP=eT
bX=bX+eS
eQ=bY
goto ab
}
eU=bY
ae:eV=R-1
ar=e+eV
bZ=eU
eW=eV
Y:as=int32(*_u8(a,uint32(ar)))
at=R-eW
b0=at-1
if b0==0{goto af
}
fi=b0<<2
he= *_i32(a,uint32(fi)+uint32(_consts[95]))
b4=int32(uint32(he*int32(uint32(as)>>(uint(b0)%32)))>>17)
hf= *_i32(a,uint32(fi)+uint32(_consts[96]))
if b4*hf!=as{goto ag
}
fj=bZ
ah:b5=int32(uint32(b4*6554)>>16)
hg=int32(*_u8(a,uint32(b5*-10+b4)+uint32(_consts[97])))
*_i32(a,uint32(g))=fj+hg
a0= *_i32(a,uint32(r))
if a0<=0{goto o
}
*_u8(a,uint32(b)+9)=uint8(b5)
*_i32(a,uint32(b))=a0
fk=1-at
if a0-fk<=0{goto b
}
fl=1
fm=2
hh= *_i32(a,uint32(fk<<(uint(fm)%32))+uint32(_consts[96]))
fn=at<<(uint(fm)%32)
hi= *_i32(a,uint32(fn)+uint32(_consts[96]))
hj= *_i32(a,uint32(fn)+uint32(_consts[95]))
b6=ar+fl
b7=b+9
b8=a0-fl
fo=b5
ai:fp=int32(*_u8(a,uint32(b6)))
b9=int32(uint32(int32(uint32(fp)>>(uint(at)%32))*hj)>>17)
hk=(fp-b9*hi)*hh+fo
*_u8(a,uint32(b7))=uint8(hk)
if b8<=0{goto b
}
ca=1
fq=b7+ca
*_u8(a,uint32(fq))=uint8(b9)
fr=b8-ca
if 0<at+fr{b6=b6+ca
b7=fq
b8=fr
fo=b9
goto ai
}
b:hm= *_i32(a,uint32(g))
if hm==0{goto f
}
hn= *_i32(a,uint32(c))
*_i32(a,uint32(c))=hn|32
f:Fn32740(m,b,r,o+252,c)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
cb=bN
cc=bO
cd=bP
aj:if cb!=0{goto ak
}
al:if cc!=0{goto am
}
an:if cd==0{goto c
}
Fn34280(m,cd)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
c:m.G0=o+256
U= *_i32(a,uint32(Y)+12)
if U!=0{goto ao
}
ap:m.G0=Y+16
hu= *_i32(a,uint32(A)+80)
if hu!=0{goto aq
}
ar:hv= *_i32(a,uint32(l2))
if 0<hv{a1=q
goto m
}
hw=int32(*_u8(a,uint32(l0)+56))
if hw==1{goto as
}
at:cf=0
*_i32(a,uint32(l0)+44)=cf
*_i32(a,uint32(l0)+32)=cf
ci=0
*_i64(a,uint32(l0)+24)=ci
*_i64(a,uint32(l0)+48)=ci
*_i64(a,uint32(l0)+8)=ci
*_u16(a,uint32(l0)+16)=uint16(cf)
Fn32411(m,l0,A,l2)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
a1=q
m:hB=int32(*_u8(a,uint32(A)+8))
if hB==0{cg=a1
goto l
}
hC= *_i32(a,uint32(A))
Fn34280(m,hC)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
cg=a1
l:m.G0=cg+96
return
a:return
y:if cl&48!=0{goto au
}
if av&64!=0{goto j
}
fR=int32(*_u8(a,uint32(b)+9))
if fR!=0{goto j
}
if av&48!=0{goto j
}
fS= *_i32(a,uint32(b))
if fS==1{goto av
}
j:if au&64!=0{goto g
}
fT=int32(*_u8(a,uint32(j)+9))
if fT!=0{goto g
}
if au&48!=0{goto g
}
fU= *_i32(a,uint32(j))
if fU!=1{goto g
}
av:fV= *_i32(a,uint32(c))
*_i32(a,uint32(c))=fV|128
goto c
au:Z=int32(*_u8(a,uint32(b)+8))
if Z&16!=0{goto aw
}
if j==0{h=b
aa=Z
goto k
}
a3=int32(*_u8(a,uint32(j)+8))
if a3&16!=0{goto ax
}
cm=Z&32
if cm!=0{goto ay
}
cn=a3
az:if cm!=0{goto aA
}
co=j
aB:h=co
aa=cn
k:cp= *_i32(a,uint32(h))
B= *_i32(a,uint32(r))
if cp<=B{goto aC
}
*_u8(a,uint32(b)+8)=uint8(aa)
C=b+9
if B<=49{goto aD
}
cu=B
aE:a6=C
a7=h+9
aF:fJ=int32(*_u8(a,uint32(a7)))
*_u8(a,uint32(a6))=uint8(fJ)
cv=1
cw=a6+cv
if uint32(cw)<uint32(C+cu){a6=cw
a7=a7+cv
goto aF
}
a8= *_i32(a,uint32(r))
if 49<a8{F=a8
goto d
}
ab=a8
aG:D=int32(*_u8(a,uint32(ab)+uint32(_consts[94])))
*_i32(a,uint32(b))=D
if D<=ab{goto h
}
if ab<=0{goto aH
}
a9=1
ba=D+C-a9
cx=ab-D+a9
if cx!=a9{goto aI
}
aJ:if uint32(ba)<uint32(C){goto aK
}
cy=b+8
E=D
aL:fO=int32(*_u8(a,uint32(E+cy)))
if fO!=0{F=E
goto d
}
if E==1{F=E
goto d
}
bb=E-1
if uint32(C)<=uint32(cy+bb){E=bb
goto aL
}
F=bb
d: *_i32(a,uint32(b))=F
h: *_i32(a,uint32(b)+4)=0
fP=int32(*_u8(a,uint32(b)+8))
fQ=fP&207|32
*_u8(a,uint32(b)+8)=uint8(fQ)
goto c
aw:fC= *_i32(a,uint32(c))
*_i32(a,uint32(c))=fC|1073741952
h=b
aa=Z
goto k
ax:fD= *_i32(a,uint32(c))
*_i32(a,uint32(c))=fD|1073741952
h=j
aa=a3
goto k
ay:cn=Z
goto az
aA:co=b
goto aB
aC:if b==h{goto h
}
*_u8(a,uint32(b)+8)=uint8(aa)
*_i32(a,uint32(b))=cp
fE= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b)+4)=fE
fF=int32(*_u8(a,uint32(h)+9))
*_u8(a,uint32(b)+9)=uint8(fF)
aw= *_i32(a,uint32(h))
if aw<2{goto h
}
cq=10
if uint32(aw)<=49{goto aM
}
cr=aw
aN:a4=h+cq
a5=b+cq
aO:fH=int32(*_u8(a,uint32(a4)))
*_u8(a,uint32(a5))=uint8(fH)
cs=1
ct=a4+cs
if uint32(ct)<uint32(cr+(h+9)){a4=ct
a5=a5+cs
goto aO
}
goto h
aM:fG=int32(*_u8(a,uint32(aw)+uint32(_consts[94])))
cr=fG
goto aN
aD:if B==0{ab=B
goto aG
}
fI=int32(*_u8(a,uint32(B)+uint32(_consts[94])))
cu=fI
goto aE
aH:fK=0
*_u8(a,uint32(C))=uint8(fK)
F=1
goto d
aI:fL=int32(*_u8(a,uint32(ba)))
fM= *_i32(a,uint32(cx<<2)+uint32(_consts[96]))
fN=base.I32_rem_u_s(fL,fM)
*_u8(a,uint32(ba))=uint8(fN)
goto aJ
aK:F=D
goto d
g:fW=0
*_u8(a,uint32(b)+9)=uint8(fW)
*_i64(a,uint32(b))=1
fX=ck|64
*_u8(a,uint32(b)+8)=uint8(fX)
goto c
z:x=v
goto A
B:G=j
goto C
D:H=b
goto E
F:ac=v
goto G
H:cz=8
cA=9
cB=base.I32_div_u_s(ac+cz,cA)
cC=base.I32_div_s(x+cz,cA)
if 91<=x{goto aP
}
I=o+208
ax=z
aQ:if 91<=uint32(ac){goto aR
}
y=o+160
ay=z
aS:J=cB+cC
bc=base.I32_div_s(J+7,int32(8))
cF=(J+bc)<<3
if cF<161{goto aT
}
cG=Fn34278(m,cF)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
k=cG
az=cG
aU:if I==0{goto p
}
if y==0{goto p
}
if k!=0{goto aV
}
p:f2= *_i32(a,uint32(c))
*_i32(a,uint32(c))=f2|16
cb=az
cc=ay
cd=ax
goto aj
aP:cD=Fn34278(m,cC<<2)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
I=cD
ax=cD
goto aQ
aR:cE=Fn34278(m,cB<<2)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
y=cE
ay=cE
goto aS
aT:k=o
az=0
goto aU
aV:cH= *_i32(a,uint32(G))
if 0<cH{goto aW
}
cU=I
aX:cV= *_i32(a,uint32(H))
if 0<cV{goto aY
}
c8=y
aZ:c9=3
af=bc<<(uint(c9)%32)+k
br=c8-4
da=J<<(uint(c9)%32)
if J<=0{goto q
}
db=bc<<3
dc=db+k
dd=dc+da
de=dc+8
if uint32(de)<uint32(dd){goto a0
}
df=de
a1:dg=(k^-1+df-db)&-8+8
if dg==0{goto q
}
base.MemoryFill(m,af,int32(0),dg)
q:dh=da+af
if uint32(y)<=uint32(br){goto a2
}
a3:if J<=0{goto a4
}
i=k
dq=k
bw=af
a5:dr=8
p= *_i32(a,uint32(bw))
ds=base.I32_div_u_s(p,int32(100000000))
*_u8(a,uint32(i+dr))=uint8(ds)
s=246
dt=base.I32_div_u_s(p,int32(10000000))
gf=ds*s+dt
*_u8(a,uint32(i+7))=uint8(gf)
du=base.I32_div_u_s(p,int32(1000000))
gg=dt*s+du
*_u8(a,uint32(i+6))=uint8(gg)
dv=base.I32_div_u_s(p,int32(100000))
gh=du*s+dv
*_u8(a,uint32(i+5))=uint8(gh)
dw=base.I32_div_u_s(p,int32(10000))
gi=dv*s+dw
*_u8(a,uint32(i+4))=uint8(gi)
dx=base.I32_div_u_s(p,int32(1000))
gj=dw*s+dx
*_u8(a,uint32(i+3))=uint8(gj)
dy=base.I32_div_u_s(p,int32(100))
gk=dx*s+dy
*_u8(a,uint32(i+2))=uint8(gk)
dz=base.I32_div_u_s(p,int32(10))
gl=dy*s+dz
*_u8(a,uint32(i+1))=uint8(gl)
gm=p+dz*s
*_u8(a,uint32(i))=uint8(gm)
dA=9
dB=dq+dA
dC=bw+dr
if uint32(dC)<uint32(dh){i=i+dA
dq=dB
bw=dC
goto a5
}
aq=dB-k
e=k
bN=az
bO=ay
bP=ax
goto n
aW:aA=G+9
K=I
aB=cH
a6:aC=0
*_i32(a,uint32(K))=aC
bd=aB-1
if bd==aC{goto a7
}
cI=8
if uint32(cI)<=uint32(bd){goto a8
}
be=bd
a9:aD=25861776
bf=0
cJ=aC
ba:f3= *_i32(a,uint32(aD))
cK=bf+aA
f4=int32(*_u8(a,uint32(cK)))
cL=cJ+f3*f4
*_i32(a,uint32(K))=cL
f5= *_i32(a,uint32(aD+4))
f6=int32(*_u8(a,uint32(cK+1)))
bg=cL+f5*f6
*_i32(a,uint32(K))=bg
ad=bf+2
if(be+1)&30!=ad{aD=aD+8
bf=ad
cJ=bg
goto ba
}
cM=ad+aA
bh=aB-ad
if be&1!=0{goto bb
}
cN=ad
cO=bg
bi=cM
bj=bh
bc:f7= *_i32(a,uint32(cN<<2)+uint32(_consts[96]))
f8=int32(*_u8(a,uint32(bi)))
*_i32(a,uint32(K))=cO+f7*f8
cP=1
cQ=bj
cR=bi+cP
cS=bj-cP
bd:cT=K+4
if 1<cQ{aA=cR
K=cT
aB=cS
goto a6
}
cU=cT
goto aX
bb:cQ=bh+1
cR=cM
cS=bh
goto bd
a7:cN=0
cO=aC
bi=aA
bj=aB
goto bc
a8:be=cI
goto a9
aY:L=y
aE=H+9
aF=cV
be:aG=0
*_i32(a,uint32(L))=aG
bk=aF-1
if bk==aG{goto bf
}
cW=8
if uint32(cW)<=uint32(bk){goto bg
}
bl=bk
bh:aH=25861776
bm=0
cX=aG
bi:f9= *_i32(a,uint32(aH))
cY=bm+aE
ga=int32(*_u8(a,uint32(cY)))
cZ=cX+f9*ga
*_i32(a,uint32(L))=cZ
gb= *_i32(a,uint32(aH+4))
gc=int32(*_u8(a,uint32(cY+1)))
bn=cZ+gb*gc
*_i32(a,uint32(L))=bn
ae=bm+2
if(bl+1)&30!=ae{aH=aH+8
bm=ae
cX=bn
goto bi
}
c0=ae+aE
bo=aF-ae
if bl&1!=0{goto bj
}
c1=ae
c2=bn
bp=c0
bq=bo
bk:gd= *_i32(a,uint32(c1<<2)+uint32(_consts[96]))
ge=int32(*_u8(a,uint32(bp)))
*_i32(a,uint32(L))=c2+gd*ge
c3=1
c4=bq
c5=bp+c3
c6=bq-c3
bl:c7=L+4
if 1<c4{L=c7
aE=c5
aF=c6
goto be
}
c8=c7
goto aZ
bj:c4=bo+1
c5=c0
c6=bo
goto bl
bf:c1=0
c2=aG
bp=aE
bq=aF
goto bk
bg:bl=cW
goto bh
a0:df=dd
goto a1
a2:di=cU-4
ag=y
bs=18
bm:if uint32(I)<=uint32(di){goto bn
}
bo:dk=1
dl=base.B2i32(ag!=br)&base.B2i32(dk<bs)
if dl!=0{goto bp
}
bu=18
bq:if dl!=0{bv=bu
goto r
}
if J<=0{bv=bu
goto r
}
N=af
br:V= *_i64(a,uint32(N))
if 1000000000<=uint64(V){goto bs
}
bt:do=N+8
if uint32(do)<uint32(dh){N=do
goto br
}
bv=18
r:dp=ag+4
if uint32(dp)<=uint32(br){ag=dp
bs=bv
goto bm
}
goto a3
bn:hE=int64(*_u32(a,uint32(ag)))
aI=af+(ag-y)<<1
bt=I
bu:hF= *_i64(a,uint32(aI))
hG=int64(*_u32(a,uint32(bt)))
*_i64(a,uint32(aI))=hF+hE*hG
dj=bt+4
if uint32(dj)<=uint32(di){aI=aI+8
bt=dj
goto bu
}
goto bo
bp:bu=bs-dk
goto bq
bs:fs=base.I64_div_u_s(V,int64(1000000000))
if 1000000000000000000<=uint64(V){goto bv
}
ft=V
fu=fs
bw:fv=fu&4294967295
*_i64(a,uint32(N))=fv*-1000000000+ft
dn=N+8
hI= *_i64(a,uint32(dn))
*_i64(a,uint32(dn))=hI+fv
goto bt
bv:dm=N+16
ch=base.I64_div_u_s(V,int64(1000000000000000000))
hH= *_i64(a,uint32(dm))
*_i64(a,uint32(dm))=ch+hH
ft=ch*-1000000000000000000+V
fu=ch*3294967296+fs
goto bw
a4:aq=0
e=k
bN=az
bO=ay
bP=ax
goto n
bx:ec=1
goto T
by:gG= *_i32(a,uint32(c))
*_i32(a,uint32(c))=gG|16
goto c
I:gn=int32(*_u8(a,uint32(x)+uint32(_consts[94])))
dD=gn
goto J
K:bx=Fn34278(m,dE)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
if bx==0{goto by
}
gr= *_i32(a,uint32(G))
aJ=gr
ah=bx
dF=bx
goto L
M:gt=int32(*_u8(a,uint32(aJ)+uint32(_consts[94])))
dG=gt
goto N
O:if aK==0{goto bx
}
gu=int32(*_u8(a,uint32(aK)+uint32(_consts[94])))
dH=gu
goto P
R:d=ai+ah
dL=aL+bz
aj=dG+d
ak=dL+d
gv=base.B2i32(uint32(ak)<uint32(aj))
if uint32(ak)<uint32(aj){goto bz
}
al=ak
bA:dM=0
if uint32(ak)<uint32(aj){goto bB
}
bB=aj
bC:if uint32(d)<uint32(bB){goto bD
}
dT=dJ
aN=d
dU=d
bG=dM
bE:if uint32(aN)<uint32(al){goto bF
}
aQ=aN
ap=bG
bG:if ap!=0{goto bH
}
d8=aQ
d9=d
bI:bL=d8-d9
s:bM=bL+ai
goto S
bz:al=aj
goto bA
bB:bB=ak
goto bC
bD:bC=dJ
am=d
bD=d
dN=dM
bJ:gw=int32(*_u8(a,uint32(bD)))
gx=int32(*_u8(a,uint32(bC)))
O=dN+gw+bA*gx
if uint32(O)<=9{goto bK
}
if 0<=O{goto bL
}
dP=O+100
dQ=int32(uint32(int32(uint32(dP)>>1)*26215)>>17)
gz=dQ*246+dP
*_u8(a,uint32(am))=uint8(gz)
aM=dQ-10
t:bE=1
dR=bC+bE
dS=bD+bE
bF=am+bE
if uint32(bF)<uint32(bB){bC=dR
am=bF
bD=dS
dN=aM
goto bJ
}
dT=dR
aN=bF
dU=dS
bG=aM
goto bE
bK: *_u8(a,uint32(am))=uint8(O)
aM=0
goto t
bL:dO=int32(uint32(int32(uint32(O)>>1)*26215)>>17)
gy=dO*246+O
*_u8(a,uint32(am))=uint8(gy)
aM=dO
goto t
bF:aO=dT
an=aN
ao=dU
dV=bG
bM:if uint32(ao)<uint32(d+dL){goto bN
}
gB=int32(*_u8(a,uint32(aO)))
dW=aO+1
dX=ao
dY=bA*gB
bO:P=dV+dY
if uint32(P)<=9{goto bP
}
if 0<=P{goto bQ
}
d0=P+100
d1=int32(uint32(int32(uint32(d0)>>1)*26215)>>17)
gD=d1*246+d0
*_u8(a,uint32(an))=uint8(gD)
aP=d1-10
u:bH=an+1
if uint32(bH)<uint32(al){aO=dW
an=bH
ao=dX
dV=aP
goto bM
}
aQ=bH
ap=aP
goto bG
bN:gA=int32(*_u8(a,uint32(ao)))
dW=aO
dX=ao+1
dY=gA
goto bO
bP: *_u8(a,uint32(an))=uint8(P)
aP=0
goto u
bQ:dZ=int32(uint32(int32(uint32(P)>>1)*26215)>>17)
gC=dZ*246+P
*_u8(a,uint32(an))=uint8(gC)
aP=dZ
goto u
bR: *_u8(a,uint32(aQ))=uint8(ap)
bL=aQ+1-d
goto s
bH:if 0<ap{goto bR
}
d2=1
if uint32(d)<uint32(al){goto bS
}
d6=d2
aS=d
bT:d7=d6+(ap^ -1)
if d7==0{goto bU
}
*_u8(a,uint32(aS))=uint8(d7)
d8=d
d9=aS+1
goto bI
bS:d3=d2
aR=d
bV:gE=int32(*_u8(a,uint32(aR)))
bI=9
bJ=d3-gE+bI
d4=base.B2i32(bI<bJ)
if bI<bJ{goto bW
}
d5=bJ
bX: *_u8(a,uint32(aR))=uint8(d5)
bK=aR+1
if uint32(bK)<uint32(al){d3=d4
aR=bK
goto bV
}
d6=d4
aS=bK
goto bT
bW:d5=0
goto bX
bU:bL=d-aS
goto s
V:bR=b+9
if e!=bR{goto bY
}
bZ:gT= *_i32(a,uint32(g))
if gT==0{goto f
}
gU= *_i32(a,uint32(c))
*_i32(a,uint32(c))=gU|2080
goto f
bY:if f<=0{goto v
}
ee=f&7
if ee==0{goto b0
}
bS=e
bT=bR
ef=ee
b1:gK=int32(*_u8(a,uint32(bS)))
*_u8(a,uint32(bT))=uint8(gK)
bU=1
eg=bS+bU
eh=bT+bU
ei=ef-bU
if ei!=0{bS=eg
bT=eh
ef=ei
goto b1
}
ej=eg
ek=eh
el=f& -8
b2:if uint32(f)<8{goto v
}
l=ej
n=ek
em=el+8
b3:gL=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(n))=uint8(gL)
en=1
gM=int32(*_u8(a,uint32(l+en)))
*_u8(a,uint32(n+en))=uint8(gM)
eo=2
gN=int32(*_u8(a,uint32(l+eo)))
*_u8(a,uint32(n+eo))=uint8(gN)
ep=3
gO=int32(*_u8(a,uint32(l+ep)))
*_u8(a,uint32(n+ep))=uint8(gO)
eq=4
gP=int32(*_u8(a,uint32(l+eq)))
*_u8(a,uint32(n+eq))=uint8(gP)
er=5
gQ=int32(*_u8(a,uint32(l+er)))
*_u8(a,uint32(n+er))=uint8(gQ)
es=6
gR=int32(*_u8(a,uint32(l+es)))
*_u8(a,uint32(n+es))=uint8(gR)
et=7
gS=int32(*_u8(a,uint32(l+et)))
*_u8(a,uint32(n+et))=uint8(gS)
aU=8
eu=em-aU
if aU<eu{l=l+aU
n=n+aU
em=eu
goto b3
}
v: *_i32(a,uint32(b))=f
goto bZ
b0:ej=e
ek=bR
el=f
goto b2
Z:S=e
eB=aW
eC=ew& -4
b4:g0=int32(*_u8(a,uint32(S)))
if g0!=0{goto b5
}
eE=eB
b6:g1=int32(*_u8(a,uint32(S+1)))
if g1!=0{goto b7
}
eG=eE
b8:g2=int32(*_u8(a,uint32(S+2)))
if g2!=0{goto b9
}
eI=eG
ca:g3=int32(*_u8(a,uint32(S+3)))
if g3!=0{goto cb
}
aX=eI
cc:eK=4
eL=S+eK
eM=eC-eK
if eM!=0{S=eL
eB=aX
eC=eM
goto b4
}
if ey==0{eU=aX
goto ae
}
eN=eL
eO=aX
goto aa
w: *_i32(a,uint32(b))=1
gZ=0
*_u8(a,uint32(b)+9)=uint8(gZ)
goto f
e:gY= *_i32(a,uint32(c))
*_i32(a,uint32(c))=gY|32
goto w
cd:if aV==1{goto e
}
if 0<f{goto ce
}
cf:if aV==0{goto w
}
goto e
W:if aT<0{goto cd
}
aW=aV
goto X
ce:bV=e
ez=f+1
cg:gX=int32(*_u8(a,uint32(bV)))
if gX!=0{goto ch
}
bW=1
eA=ez-bW
if bW<eA{bV=bV+bW
ez=eA
goto cg
}
goto cf
ch: *_i32(a,uint32(g))=1
goto e
b5:eD=1
*_i32(a,uint32(g))=eD
eE=eD
goto b6
b7:eF=1
*_i32(a,uint32(g))=eF
eG=eF
goto b8
b9:eH=1
*_i32(a,uint32(g))=eH
eI=eH
goto ca
cb:eJ=1
*_i32(a,uint32(g))=eJ
aX=eJ
goto cc
ac:eR=1
*_i32(a,uint32(g))=eR
bY=eR
goto ad
o: *_i32(a,uint32(b))=1
hl=0
*_u8(a,uint32(b)+9)=uint8(hl)
goto b
af:if 5<=uint32(as){goto ci
}
if as==0{goto cj
}
eZ=3
ck: *_i32(a,uint32(g))=eZ
cj:T= *_i32(a,uint32(r))
if T<=0{goto o
}
*_i32(a,uint32(b))=T
e0=b+9
e1=T&7
if e1==0{goto cl
}
e2=ar
b1=e0
e3=e1
cm:b2=1
b3=e2+b2
g5=int32(*_u8(a,uint32(b3)))
*_u8(a,uint32(b1))=uint8(g5)
e4=b1+b2
e5=e3-b2
if e5!=0{e2=b3
b1=e4
e3=e5
goto cm
}
e6=b3
e7=e4
e8=T& -8
cn:if uint32(T)<8{goto b
}
e9=e8+8
aY=0
co:t=e7+aY
u=e6+aY
fa=1
g6=int32(*_u8(a,uint32(u+fa)))
*_u8(a,uint32(t))=uint8(g6)
fb=2
g7=int32(*_u8(a,uint32(u+fb)))
*_u8(a,uint32(t+fa))=uint8(g7)
fc=3
g8=int32(*_u8(a,uint32(u+fc)))
*_u8(a,uint32(t+fb))=uint8(g8)
fd=4
g9=int32(*_u8(a,uint32(u+fd)))
*_u8(a,uint32(t+fc))=uint8(g9)
fe=5
ha=int32(*_u8(a,uint32(u+fe)))
*_u8(a,uint32(t+fd))=uint8(ha)
ff=6
hb=int32(*_u8(a,uint32(u+ff)))
*_u8(a,uint32(t+fe))=uint8(hb)
fg=7
hc=int32(*_u8(a,uint32(u+fg)))
*_u8(a,uint32(t+ff))=uint8(hc)
aZ=8
hd=int32(*_u8(a,uint32(u+aZ)))
*_u8(a,uint32(t+fg))=uint8(hd)
fh=e9-aZ
if aZ<fh{e9=fh
aY=aY+aZ
goto co
}
goto b
ci:eX=5
if as!=eX{goto cp
}
eY=bZ+eX
cq:eZ=eY
goto ck
cp:eY=7
goto cq
cl:e6=ar
e7=e0
e8=T
goto cn
ag:fj=1
goto ah
ak:Fn34280(m,cb)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
goto al
am:Fn34280(m,cc)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
goto an
ao:if U&221==0{ce=U
goto x
}
if U&1073741824!=0{goto cr
}
*_i64(a,uint32(b))=1
hs=32
*_u16(a,uint32(b)+8)=uint16(hs)
ce=U
x:ht= *_i32(a,uint32(r)+20)
*_i32(a,uint32(r)+20)=ht|ce
goto ap
cr:ce=U& -1073741825
goto x
aq: *_i32(a,uint32(l2))=5
goto ar
as:hx= *_i32(a,uint32(l0)+48)
Fn34280(m,hx)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
hz=0
*_u8(a,uint32(l0)+56)=uint8(hz)
goto at
}
func Fn32665(m*base.Module,l0 int32,l1 int32){a:=m.M
var cp,cq,aW,gf,cr,cs,gg,aK,gh,gi,aX,aY,gj,ct,cu,gk int32
var cv,gl,gm,cw,cx,cy,cz,gn,gp,gq,gr,cA,gs,cB,aZ,gt int32
var cC,cD,cE,gu,gv,gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG int32
var cF,a0,gH,cG,cH,gI,aL,gJ,gK,a1,a2,gL,cI,cJ,gM,cK int32
var gN,gO,cL,cM,cN,cO,gP,gQ,gR,b,cP,a3,gS,cQ,cR,cS int32
var ay,az,gT,a4,a5,gU,a6,cT,e,cU,cV,cW,E,a7,gV,gW int32
var gX,gY,gZ,g0,g1,cX,g2,g3,g4,a8,g5,g6,g7,g8,a9,g9 int32
var ha,hb,z,F,hc,cY,cZ,hd,ba,bb,he,bc,c0,f,c1,c2 int32
var c3,G,c4,hf,hg,A,H,hh,c5,c6,hi,bd,be,hj,bf,c7 int32
var g,c8,c9,da,I,db,dc,hk,ak,J,hl,dd,de,hm,bg,bh int32
var hn,bi,df,h,dg,dh,di,K,dj,dk,ho,hp,aM,dl,dm,bj int32
var hq,dn,do,dp,dq,al,hr,am,L,dr,bk,ds,dt,hs,bl,bm int32
var ht,bn,du,i,dv,dw,dx,N,dy,O,B,aN,hu,aA,an,dz int32
var dA,dB,dC,hv,bo,bp,hw,bq,dD,j,dE,dF,dG,P,dH,aB int32
var ao,hx,dI,dJ,hy,br,bs,hz,bt,dK,k,dL,dM,dN,Q,dO int32
var dP,hA,aC,ap,hB,dQ,dR,hC,bu,bv,hD,bw,dS,l,dT,dU int32
var dV,R,bx,aO,hE,dW,hF,aq,ar,hG,dX,dY,hH,by,bz,hI int32
var bA,dZ,n,d0,d1,d2,S,d3,d4,hJ,d5,d6,hK,d7,hL,bB int32
var bC,hM,bD,d8,o,d9,ea,eb,T,ec,ed,hN,ee,ef,bE,eg int32
var hO,eh,ei,bF,hP,ej,ek,c,aD,aE,aP,hQ,bG,bH,hR,bI int32
var el,p,em,en,eo,U,bJ,hS,aQ,hT,hU,hV,hW,bK,hX,hY int32
var as,V,ep,bL,eq,er,hZ,bM,bN,h0,bO,es,q,et,eu,ev int32
var W,ew,bP,ex,h1,h2,aF,ey,at,ez,eA,eB,h3,bQ,bR,h4 int32
var bS,eC,r,eD,eE,eF,X,eG,eH,h5,bT,au,Y,h6,eI,eJ int32
var h7,bU,bV,h8,bW,eK,s,eL,eM,eN,Z,eO,eP,h9,ia,aR int32
var eQ,eR,bX,ib,eS,eT,ic,aG,av,id,eU,eV,d,ie,bY,bZ int32
var ig,b0,eW,t,eX,eY,eZ,aa,e0,aw,ab,ih,e1,e2,ii,b1 int32
var b2,ij,b3,e3,u,e4,e5,e6,ac,e7,e8,ik,il,e9,C,fa int32
var ad,im,in,fb,fc,io,b4,b5,ip,b6,fd,v,fe,ff,fg,ae int32
var fh,D,af,iq,fi,fj,ir,b7,b8,is,b9,fk,w,fl,fm,fn int32
var ag,fo,fp,it,iu,fq,fr,fs,ft,fu,iv,aH,aS,iw,fv,fw int32
var aI,aJ,ix,ca,cb,iy,cc,fx,x,fy,fz,fA,ah,fB,ax,ai int32
var iz,fC,fD,iA,cd,ce,iB,cf,fE,y,fF,fG,fH,aj,fI,fJ int32
var iC,iD,fK,aT,fL,cg,iE,fM,iF,iG,fN,fO,iH,fP,ch,iI int32
var fQ,fR,iJ,aU,iK,iL,ci,cj,iM,fS,fT,iN,fU,iO,iP,fV int32
var fW,fX,fY,iQ,iR,iS,iT,fZ,iU,f0,ck,iV,f1,f2,f3,iW int32
var iX,iY,iZ,i0,i1,i2,i3,i4,i5,i6,i7,i8,f4,cl,i9,f5 int32
var f6,ja,aV,jb,jc,cm,cn,jd,f7,f8,je,f9,jf,jg,ga,gb int32
var gc,gd,jh,ji int32
var jj,jk,jl,jm,co,ge,jn int64
cp=0
cq= *_i32(a,uint32(l0)+396)
aW= *_i32(a,uint32(l0)+392)
gf= *_i32(a,uint32(aW)+8)
cr=int32(*_i16(a,uint32(aW)+4))
if cr<cp{goto N
}
cs=cr>>5
O:if cq==cs{goto B
}
gg=Fn35538(m,aW,cq)
a=m.M
if gg!=42{goto B
}
aK= *_i32(a,uint32(l0)+400)
gh=int32(*_u8(a,uint32(aK)+48))
if gh==1{goto P
}
gi=1
*_u8(a,uint32(aK)+48)=uint8(gi)
*_i32(a,uint32(aK)+52)=cp
aX= *_i32(a,uint32(l0)+396)
aY= *_i32(a,uint32(l0)+392)
gj= *_i32(a,uint32(aY)+8)
ct=int32(*_i16(a,uint32(aY)+4))
if ct<0{goto Q
}
cu=ct>>5
R:if aX!=cu{goto S
}
cw=aX
cx=2
cy=aK
T:cz=cw+cx
*_i32(a,uint32(cy)+152)=cz
*_i32(a,uint32(l0)+396)=cz
Fn32679(m,l0,l1)
a=m.M
gn= *_i32(a,uint32(l0)+400)
gp= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(gn)+156)=gp
B:gq= *_i32(a,uint32(l1))
if 0<gq{goto a
}
gr= *_i32(a,uint32(l0)+400)
cA=gr+136
gs= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(cA))=gs
U:cB= *_i32(a,uint32(l0)+396)
aZ= *_i32(a,uint32(l0)+392)
gt= *_i32(a,uint32(aZ)+8)
cC=int32(*_i16(a,uint32(aZ)+4))
if cC<0{goto V
}
cD=cC>>5
W:if cB==cD{goto E
}
cE=Fn35538(m,aZ,cB)
a=m.M
switch cE+1{case 0,36,43,45,47,49,50,51,52,53,54,55,56,57,58,60,65:goto E
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,37,39,40,41,42,48,59,61,62,63,64,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164:goto c
case 38:goto X
case 44:goto Y
case 46:goto Z
case 165:goto aa
default:}
if cE!=8240{goto c
}
gw= *_i32(a,uint32(l0)+400)
gx=1
*_u8(a,uint32(gw)+129)=uint8(gx)
c:Fn32679(m,l0,l1)
a=m.M
gE= *_i32(a,uint32(l1))
if gE<=0{goto U
}
ab:gG= *_i32(a,uint32(l1))
if 0<gG{goto a
}
cF= *_i32(a,uint32(l0)+396)
a0= *_i32(a,uint32(l0)+392)
gH= *_i32(a,uint32(a0)+8)
cG=int32(*_i16(a,uint32(a0)+4))
if cG<0{goto ac
}
cH=cG>>5
ad:if cF==cH{goto C
}
gI=Fn35538(m,a0,cF)
a=m.M
if gI!=42{goto C
}
aL= *_i32(a,uint32(l0)+400)
gJ=int32(*_u8(a,uint32(aL)+48))
if gJ==1{goto ae
}
gK=1
*_u8(a,uint32(aL)+48)=uint8(gK)
*_i32(a,uint32(aL)+52)=1
a1= *_i32(a,uint32(l0)+396)
a2= *_i32(a,uint32(l0)+392)
gL= *_i32(a,uint32(a2)+8)
cI=int32(*_i16(a,uint32(a2)+4))
if cI<0{goto af
}
cJ=cI>>5
ag:if a1!=cJ{goto ah
}
cL=a1
cM=2
cN=aL
ai:cO=cL+cM
*_i32(a,uint32(cN)+152)=cO
*_i32(a,uint32(l0)+396)=cO
Fn32679(m,l0,l1)
a=m.M
gP= *_i32(a,uint32(l0)+400)
gQ= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(gP)+156)=gQ
C:gR= *_i32(a,uint32(l1))
if 0<gR{goto a
}
b= *_i32(a,uint32(l0)+400)
cP= *_i32(a,uint32(l0)+396)
a3= *_i32(a,uint32(l0)+392)
gS= *_i32(a,uint32(a3)+8)
cQ=int32(*_i16(a,uint32(a3)+4))
if cQ<0{goto aj
}
cR=cQ>>5
ak:if cP==cR{goto F
}
cS=b+56
ay=a3
az=cP
al:gT= *_i32(a,uint32(ay)+8)
a4=int32(*_i16(a,uint32(ay)+4))
if a4<0{goto am
}
a5=a4>>5
an:if uint32(a5)<=uint32(az){E=65535
goto d
}
gU= *_i32(a,uint32(ay)+16)
if a4&2!=0{goto ao
}
a6=gU
ap:cT=a6+az<<1
e=int32(*_u16(a,uint32(cT)))
if e&63488!=55296{E=e
goto d
}
if e&1024==0{goto aq
}
if az<=0{E=e
goto d
}
cW=int32(*_u16(a,uint32(cT-2)))
if cW&64512!=55296{E=e
goto d
}
E=e+cW<<10-56613888
d:a7=E
ar:if 10<=uint32(a7-48){goto as
}
g7= *_i32(a,uint32(b)+20)
if 0<g7{goto at
}
g8= *_i32(a,uint32(b)+44)
a9=1
*_i32(a,uint32(b)+44)=g8+a9
jm= *_i64(a,uint32(b))
*_i64(a,uint32(b))=jm+1
g9= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=g9+a9
ha= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=ha+a9
hb= *_i32(a,uint32(cS)+12)
z= *_i32(a,uint32(l0)+392)
F= *_i32(a,uint32(l0)+396)
if base.B2i32(hb==0)==0{A=z
H=F
goto G
}
hc= *_i32(a,uint32(z)+8)
cY=int32(*_i16(a,uint32(z)+4))
if cY<0{goto au
}
cZ=cY>>5
av:if F==cZ{A=z
H=F
goto G
}
hd= *_i32(a,uint32(z)+8)
ba=int32(*_i16(a,uint32(z)+4))
if ba<0{goto aw
}
bb=ba>>5
ax:if uint32(bb)<=uint32(F){G=65535
goto e
}
he= *_i32(a,uint32(z)+16)
if ba&2!=0{goto ay
}
bc=he
az:c0=bc+F<<1
f=int32(*_u16(a,uint32(c0)))
if f&63488!=55296{G=f
goto e
}
if f&1024==0{goto aA
}
if F<=0{G=f
goto e
}
c3=int32(*_u16(a,uint32(c0-2)))
if c3&64512!=55296{G=f
goto e
}
G=f+c3<<10-56613888
e:c4=G
aB:if c4==48{goto A
}
hf= *_i32(a,uint32(l0)+392)
hg= *_i32(a,uint32(l0)+396)
A=hf
H=hg
G:hh= *_i32(a,uint32(A)+8)
c5=int32(*_i16(a,uint32(A)+4))
if c5<0{goto aC
}
c6=c5>>5
aD:if c6!=H{goto aE
}
dc=207
aF:Fn32435(m,cS,base.I32_extend8_s(dc),0,1)
a=m.M
hk=m.ExcPending
if hk!=0{goto H
}
A:ak= *_i32(a,uint32(l0)+396)
J= *_i32(a,uint32(l0)+392)
hl= *_i32(a,uint32(J)+8)
dd=int32(*_i16(a,uint32(J)+4))
if dd<0{goto aG
}
de=dd>>5
aH:if ak!=de{goto aI
}
aM=J
dl=ak
dm=2
aJ:bj=dl+dm
*_i32(a,uint32(l0)+396)=bj
hq= *_i32(a,uint32(aM)+8)
dn=int32(*_i16(a,uint32(aM)+4))
if dn<0{goto aK
}
do=dn>>5
aL:if bj!=do{ay=aM
az=bj
goto al
}
F:co= *_i64(a,uint32(b))
dp=base.I32_wrap_i64(int64(uint64(co)>>16))
if co&65535!=0{goto I
}
dq=65535
if dp&dq==dq{goto I
}
al=65792
y: *_i32(a,uint32(l1))=al
J:hr= *_i32(a,uint32(l1))
if 0<hr{goto b
}
am= *_i32(a,uint32(l0)+396)
L= *_i32(a,uint32(l0)+392)
dr= *_i32(a,uint32(L)+8)
bk=int32(*_i16(a,uint32(L)+4))
ds=bk>>5
if bk<0{goto aM
}
dt=ds
aN:if am!=dt{goto aO
}
aA=L
an=am
dz=bk
dA=ds
dB=dr
aP:if dz<0{goto aQ
}
dC=dA
aR:if dC==an{goto b
}
hv= *_i32(a,uint32(aA)+8)
bo=int32(*_i16(a,uint32(aA)+4))
if bo<0{goto aS
}
bp=bo>>5
aT:if uint32(bp)<=uint32(an){P=65535
goto f
}
hw= *_i32(a,uint32(aA)+16)
if bo&2!=0{goto aU
}
bq=hw
aV:dD=bq+an<<1
j=int32(*_u16(a,uint32(dD)))
if j&63488!=55296{P=j
goto f
}
if j&1024==0{goto aW
}
if an<=0{P=j
goto f
}
dG=int32(*_u16(a,uint32(dD-2)))
if dG&64512!=55296{P=j
goto f
}
P=j+dG<<10-56613888
f:dH=P
aX:if dH!=164{goto b
}
aB= *_i32(a,uint32(l0)+396)
ao= *_i32(a,uint32(l0)+392)
hx= *_i32(a,uint32(ao)+8)
dI=int32(*_i16(a,uint32(ao)+4))
if dI<0{goto aY
}
dJ=dI>>5
aZ:if aB==dJ{goto b
}
hy= *_i32(a,uint32(ao)+8)
br=int32(*_i16(a,uint32(ao)+4))
if br<0{goto a0
}
bs=br>>5
a1:if uint32(bs)<=uint32(aB){Q=65535
goto g
}
hz= *_i32(a,uint32(ao)+16)
if br&2!=0{goto a2
}
bt=hz
a3:dK=bt+aB<<1
k=int32(*_u16(a,uint32(dK)))
if k&63488!=55296{Q=k
goto g
}
if k&1024==0{goto a4
}
if aB<=0{Q=k
goto g
}
dN=int32(*_u16(a,uint32(dK-2)))
if dN&64512!=55296{Q=k
goto g
}
Q=k+dN<<10-56613888
g:dO=Q
a5:if uint32(dO)<65536{goto a6
}
dP=2
a7:hA= *_i32(a,uint32(l0)+396)
aC=dP+hA
ap= *_i32(a,uint32(l0)+392)
hB= *_i32(a,uint32(ap)+8)
dQ=int32(*_i16(a,uint32(ap)+4))
if dQ<0{goto a8
}
dR=dQ>>5
a9:if aC==dR{goto b
}
hC= *_i32(a,uint32(ap)+8)
bu=int32(*_i16(a,uint32(ap)+4))
if bu<0{goto ba
}
bv=bu>>5
bb:if uint32(bv)<=uint32(aC){R=65535
goto h
}
hD= *_i32(a,uint32(ap)+16)
if bu&2!=0{goto bc
}
bw=hD
bd:dS=bw+aC<<1
l=int32(*_u16(a,uint32(dS)))
if l&63488!=55296{R=l
goto h
}
if l&1024==0{goto be
}
if aC<=0{R=l
goto h
}
dV=int32(*_u16(a,uint32(dS-2)))
if dV&64512!=55296{R=l
goto h
}
R=l+dV<<10-56613888
h:bx=R
bf:if base.B2i32(10<=uint32(bx-48))&base.B2i32(bx!=35)!=0{goto b
}
aO= *_i32(a,uint32(l0)+400)
hE=257
*_u16(a,uint32(aO)+130)=uint16(hE)
dW=1
*_u8(a,uint32(aO)+40)=uint8(dW)
hF= *_i32(a,uint32(aO)+44)
*_i32(a,uint32(aO)+44)=hF+dW
aq= *_i32(a,uint32(l0)+396)
ar= *_i32(a,uint32(l0)+392)
hG= *_i32(a,uint32(ar)+8)
dX=int32(*_i16(a,uint32(ar)+4))
if dX<0{goto bg
}
dY=dX>>5
bh:if aq!=dY{goto bi
}
d5=2
d6=aq
bj: *_i32(a,uint32(l0)+396)=d6+d5
bk:eh=0
ei= *_i32(a,uint32(l0)+396)
bF= *_i32(a,uint32(l0)+392)
hP= *_i32(a,uint32(bF)+8)
ej=int32(*_i16(a,uint32(bF)+4))
if ej<eh{goto bl
}
ek=ej>>5
bm:if ei==ek{goto b
}
c= *_i32(a,uint32(l0)+400)
aD=bF
aE=ei
aP=eh
bn:hQ= *_i32(a,uint32(aD)+8)
bG=int32(*_i16(a,uint32(aD)+4))
if bG<0{goto bo
}
bH=bG>>5
bp:if uint32(bH)<=uint32(aE){U=65535
goto i
}
hR= *_i32(a,uint32(aD)+16)
if bG&2!=0{goto bq
}
bI=hR
br:el=bI+aE<<1
p=int32(*_u16(a,uint32(el)))
if p&63488!=55296{U=p
goto i
}
if p&1024==0{goto bs
}
if aE<=0{U=p
goto i
}
eo=int32(*_u16(a,uint32(el-2)))
if eo&64512!=55296{U=p
goto i
}
U=p+eo<<10-56613888
i:bJ=U
bt:if 10<=uint32(bJ-48){goto bu
}
hV= *_i32(a,uint32(c)+32)
if 0<hV{goto bv
}
hW= *_i32(a,uint32(c)+44)
bK=1
*_i32(a,uint32(c)+44)=hW+bK
hX= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=hX+bK
hY= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=hY+bK
as= *_i32(a,uint32(l0)+396)
V= *_i32(a,uint32(l0)+392)
ep= *_i32(a,uint32(V)+8)
bL=int32(*_i16(a,uint32(V)+4))
eq=bL>>5
if bL<0{goto bw
}
er=eq
bx:if as!=er{goto by
}
aF=V
ey=bL
at=as
ez=ep
eA=eq
bz:if ey<0{goto bA
}
eB=eA
bB:if eB!=at{goto bC
}
eH=207
bD:Fn32435(m,c+56,base.I32_extend8_s(eH),aP,0)
a=m.M
h5=m.ExcPending
if h5!=0{goto H
}
bT=0
K:au= *_i32(a,uint32(l0)+396)
Y= *_i32(a,uint32(l0)+392)
h6= *_i32(a,uint32(Y)+8)
eI=int32(*_i16(a,uint32(Y)+4))
if eI<0{goto bE
}
eJ=eI>>5
bF:if au!=eJ{goto bG
}
aR=Y
eQ=au
eR=2
bH:bX=eQ+eR
*_i32(a,uint32(l0)+396)=bX
ib= *_i32(a,uint32(aR)+8)
eS=int32(*_i16(a,uint32(aR)+4))
if eS<0{goto bI
}
eT=eS>>5
bJ:if bX!=eT{aD=aR
aE=bX
aP=bT
goto bn
}
b:ic= *_i32(a,uint32(l1))
if 0<ic{goto a
}
aG= *_i32(a,uint32(l0)+396)
av= *_i32(a,uint32(l0)+392)
id= *_i32(a,uint32(av)+8)
eU=int32(*_i16(a,uint32(av)+4))
if eU<0{goto bK
}
eV=eU>>5
bL:if aG==eV{goto z
}
d= *_i32(a,uint32(l0)+400)
ie= *_i32(a,uint32(av)+8)
bY=int32(*_i16(a,uint32(av)+4))
if bY<0{goto bM
}
bZ=bY>>5
bN:if uint32(bZ)<=uint32(aG){aa=65535
goto j
}
ig= *_i32(a,uint32(av)+16)
if bY&2!=0{goto bO
}
b0=ig
bP:eW=b0+aG<<1
t=int32(*_u16(a,uint32(eW)))
if t&63488!=55296{aa=t
goto j
}
if t&1024==0{goto bQ
}
if aG<=0{aa=t
goto j
}
eZ=int32(*_u16(a,uint32(eW-2)))
if eZ&64512!=55296{aa=t
goto j
}
aa=t+eZ<<10-56613888
j:e0=aa
bR:if e0!=69{goto z
}
jn=int64(*_u16(a,uint32(d)+2))
if jn<<16!=4294901760{goto bS
}
aw= *_i32(a,uint32(l0)+396)
ab= *_i32(a,uint32(l0)+392)
ih= *_i32(a,uint32(ab)+8)
e1=int32(*_i16(a,uint32(ab)+4))
if e1<0{goto bT
}
e2=e1>>5
bU:if aw!=e2{goto bV
}
e9=2
C=ab
fa=aw
bW:ad=e9+fa
*_i32(a,uint32(l0)+396)=ad
im= *_i32(a,uint32(d)+44)
*_i32(a,uint32(d)+44)=im+1
in= *_i32(a,uint32(C)+8)
fb=int32(*_i16(a,uint32(C)+4))
if fb<0{goto bX
}
fc=fb>>5
bY:if ad==fc{aH=C
aS=ad
goto L
}
io= *_i32(a,uint32(C)+8)
b4=int32(*_i16(a,uint32(C)+4))
if b4<0{goto bZ
}
b5=b4>>5
b0:if uint32(b5)<=uint32(ad){ae=65535
goto k
}
ip= *_i32(a,uint32(C)+16)
if b4&2!=0{goto b1
}
b6=ip
b2:fd=b6+ad<<1
v=int32(*_u16(a,uint32(fd)))
if v&63488!=55296{ae=v
goto k
}
if v&1024==0{goto b3
}
if ad<=0{ae=v
goto k
}
fg=int32(*_u16(a,uint32(fd-2)))
if fg&64512!=55296{ae=v
goto k
}
ae=v+fg<<10-56613888
k:fh=ae
b4:D= *_i32(a,uint32(l0)+392)
af= *_i32(a,uint32(l0)+396)
if fh!=43{aH=D
aS=af
goto L
}
iq= *_i32(a,uint32(D)+8)
fi=int32(*_i16(a,uint32(D)+4))
if fi<0{goto b5
}
fj=fi>>5
b6:if fj!=af{goto b7
}
fq=2
fr=D
fs=af
b8:ft=1
*_u8(a,uint32(d)+120)=uint8(ft)
fu=fq+fs
*_i32(a,uint32(l0)+396)=fu
iv= *_i32(a,uint32(d)+44)
*_i32(a,uint32(d)+44)=iv+ft
aH=fr
aS=fu
L:iw= *_i32(a,uint32(aH)+8)
fv=int32(*_i16(a,uint32(aH)+4))
if fv<0{goto b9
}
fw=fv>>5
ca:if aS==fw{goto z
}
aI=aH
aJ=aS
cb:ix= *_i32(a,uint32(aI)+8)
ca=int32(*_i16(a,uint32(aI)+4))
if ca<0{goto cc
}
cb=ca>>5
cd:if uint32(cb)<=uint32(aJ){ah=65535
goto l
}
iy= *_i32(a,uint32(aI)+16)
if ca&2!=0{goto ce
}
cc=iy
cf:fx=cc+aJ<<1
x=int32(*_u16(a,uint32(fx)))
if x&63488!=55296{ah=x
goto l
}
if x&1024==0{goto cg
}
if aJ<=0{ah=x
goto l
}
fA=int32(*_u16(a,uint32(fx-2)))
if fA&64512!=55296{ah=x
goto l
}
ah=x+fA<<10-56613888
l:fB=ah
ch:if fB!=48{goto z
}
ax= *_i32(a,uint32(l0)+396)
ai= *_i32(a,uint32(l0)+392)
iz= *_i32(a,uint32(ai)+8)
fC=int32(*_i16(a,uint32(ai)+4))
if fC<0{goto ci
}
fD=fC>>5
cj:if ax!=fD{goto ck
}
fK=2
aT=ai
fL=ax
cl:cg=fK+fL
*_i32(a,uint32(l0)+396)=cg
iE= *_i32(a,uint32(d)+124)
fM=1
*_i32(a,uint32(d)+124)=iE+fM
iF= *_i32(a,uint32(d)+44)
*_i32(a,uint32(d)+44)=iF+fM
iG= *_i32(a,uint32(aT)+8)
fN=int32(*_i16(a,uint32(aT)+4))
if fN<0{goto cm
}
fO=fN>>5
cn:if cg!=fO{aI=aT
aJ=cg
goto cb
}
z:iH= *_i32(a,uint32(l1))
if 0<iH{goto a
}
fP= *_i32(a,uint32(l0)+396)
ch= *_i32(a,uint32(l0)+392)
iI= *_i32(a,uint32(ch)+8)
fQ=int32(*_i16(a,uint32(ch)+4))
if fQ<0{goto co
}
fR=fQ>>5
cp:if fP==fR{goto D
}
iJ=Fn35538(m,ch,fP)
a=m.M
if iJ!=42{goto D
}
aU= *_i32(a,uint32(l0)+400)
iK=int32(*_u8(a,uint32(aU)+48))
if iK==1{goto cq
}
iL=1
*_u8(a,uint32(aU)+48)=uint8(iL)
*_i32(a,uint32(aU)+52)=2
ci= *_i32(a,uint32(l0)+396)
cj= *_i32(a,uint32(l0)+392)
iM= *_i32(a,uint32(cj)+8)
fS=int32(*_i16(a,uint32(cj)+4))
if fS<0{goto cr
}
fT=fS>>5
cs:if ci!=fT{goto ct
}
fV=ci
fW=2
fX=aU
cu:fY=fV+fW
*_i32(a,uint32(fX)+152)=fY
*_i32(a,uint32(l0)+396)=fY
Fn32679(m,l0,l1)
a=m.M
iQ= *_i32(a,uint32(l0)+400)
iR= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(iQ)+156)=iR
D:iS= *_i32(a,uint32(l1))
if 0<iS{goto a
}
iT= *_i32(a,uint32(l0)+400)
fZ=iT+144
iU= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(fZ))=iU
cv:f0= *_i32(a,uint32(l0)+396)
ck= *_i32(a,uint32(l0)+392)
iV= *_i32(a,uint32(ck)+8)
f1=int32(*_i16(a,uint32(ck)+4))
if f1<0{goto cw
}
f2=f1>>5
cx:if f0==f2{goto M
}
f3=Fn35538(m,ck,f0)
a=m.M
switch f3+1{case 0,36,43,45,47,49,50,51,52,53,54,55,56,57,58,60,65:goto M
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,37,39,40,41,42,48,59,61,62,63,64,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164:goto m
case 38:goto cy
case 44:goto cz
case 46:goto cA
case 165:goto cB
default:}
if f3!=8240{goto m
}
iY= *_i32(a,uint32(l0)+400)
iZ=1
*_u8(a,uint32(iY)+129)=uint8(iZ)
m:Fn32679(m,l0,l1)
a=m.M
i6= *_i32(a,uint32(l1))
if i6<=0{goto cv
}
cC:i8= *_i32(a,uint32(l1))
if 0<i8{goto a
}
f4= *_i32(a,uint32(l0)+396)
cl= *_i32(a,uint32(l0)+392)
i9= *_i32(a,uint32(cl)+8)
f5=int32(*_i16(a,uint32(cl)+4))
if f5<0{goto cD
}
f6=f5>>5
cE:if f4==f6{goto a
}
ja=Fn35538(m,cl,f4)
a=m.M
if ja!=42{goto a
}
aV= *_i32(a,uint32(l0)+400)
jb=int32(*_u8(a,uint32(aV)+48))
if jb==1{goto cF
}
jc=1
*_u8(a,uint32(aV)+48)=uint8(jc)
*_i32(a,uint32(aV)+52)=3
cm= *_i32(a,uint32(l0)+396)
cn= *_i32(a,uint32(l0)+392)
jd= *_i32(a,uint32(cn)+8)
f7=int32(*_i16(a,uint32(cn)+4))
if f7<0{goto cG
}
f8=f7>>5
cH:if cm!=f8{goto cI
}
ga=cm
gb=2
gc=aV
cJ:gd=ga+gb
*_i32(a,uint32(gc)+152)=gd
*_i32(a,uint32(l0)+396)=gd
Fn32679(m,l0,l1)
a=m.M
jh= *_i32(a,uint32(l0)+400)
ji= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(jh)+156)=ji
a:return
N:cs=gf
goto O
P: *_i32(a,uint32(l1))=65798
goto B
Q:cu=gj
goto R
S:gk=Fn35538(m,aY,aX)
a=m.M
if uint32(gk)<65536{goto cK
}
cv=2
cL:gl= *_i32(a,uint32(l0)+396)
gm= *_i32(a,uint32(l0)+400)
cw=gl
cx=cv
cy=gm
goto T
cK:cv=1
goto cL
cM:gF= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(cA)+4)=gF
goto ab
E:goto cM
V:cD=gt
goto W
Y:gC= *_i32(a,uint32(l0)+400)
gD=1
*_u8(a,uint32(gC)+133)=uint8(gD)
goto c
Z:gA= *_i32(a,uint32(l0)+400)
gB=1
*_u8(a,uint32(gA)+132)=uint8(gB)
goto c
aa:gy= *_i32(a,uint32(l0)+400)
gz=1
*_u8(a,uint32(gy)+130)=uint8(gz)
goto c
X:gu= *_i32(a,uint32(l0)+400)
gv=1
*_u8(a,uint32(gu)+128)=uint8(gv)
goto c
ac:cH=gH
goto ad
ae: *_i32(a,uint32(l1))=65798
goto C
af:cJ=gL
goto ag
ah:gM=Fn35538(m,a2,a1)
a=m.M
if uint32(gM)<65536{goto cN
}
cK=2
cO:gN= *_i32(a,uint32(l0)+396)
gO= *_i32(a,uint32(l0)+400)
cL=gN
cM=cK
cN=gO
goto ai
cN:cK=1
goto cO
aj:cR=gS
goto ak
am:a5=gT
goto an
ao:a6=ay+6
goto ap
aq:cU=az+1
if cU==a5{E=e
goto d
}
cV=int32(*_u16(a,uint32(a6+cU<<1)))
if cV&64512!=56320{E=e
goto d
}
a7=e<<10+cV-56613888
goto ar
as:switch a7-35{case 0:goto cP
default:goto F
case 9:goto cQ
case 29:}
cX=65792
g2= *_i32(a,uint32(b)+16)
if 0<g2{al=cX
goto y
}
g3= *_i32(a,uint32(b)+12)
if 0<g3{al=cX
goto y
}
g4= *_i32(a,uint32(b)+44)
a8=1
*_i32(a,uint32(b)+44)=g4+a8
jl= *_i64(a,uint32(b))
*_i64(a,uint32(b))=jl+1
g5= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=g5+a8
g6= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=g6+a8
goto A
cP:gW= *_i32(a,uint32(b)+16)
if 0<gW{goto cR
}
gX= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=gX+1
jk= *_i64(a,uint32(b))
*_i64(a,uint32(b))=jk+1
gY= *_i32(a,uint32(b)+20)
if 0<gY{goto cS
}
g0= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=g0+1
cT:g1= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=g1+1
goto A
cQ:gV= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=gV+1
jj= *_i64(a,uint32(b))
*_i64(a,uint32(b))=jj<<16
goto A
cR:al=65792
goto y
cS:gZ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=gZ+1
goto cT
at:al=65792
goto y
au:cZ=hc
goto av
aw:bb=hd
goto ax
ay:bc=z+6
goto az
aA:c1=F+1
if c1==bb{G=f
goto e
}
c2=int32(*_u16(a,uint32(bc+c1<<1)))
if c2&64512!=56320{G=f
goto e
}
c4=f<<10+c2-56613888
goto aB
aC:c6=hh
goto aD
aE:hi= *_i32(a,uint32(A)+8)
bd=int32(*_i16(a,uint32(A)+4))
if bd<0{goto cU
}
be=bd>>5
cV:if uint32(be)<=uint32(H){I=65535
goto n
}
hj= *_i32(a,uint32(A)+16)
if bd&2!=0{goto cW
}
bf=hj
cX:c7=bf+H<<1
g=int32(*_u16(a,uint32(c7)))
if g&63488!=55296{I=g
goto n
}
if g&1024==0{goto cY
}
if H<=0{I=g
goto n
}
da=int32(*_u16(a,uint32(c7-2)))
if da&64512!=55296{I=g
goto n
}
I=g+da<<10-56613888
n:db=I
cZ:dc=db-48
goto aF
cU:be=hi
goto cV
cW:bf=A+6
goto cX
cY:c8=H+1
if c8==be{I=g
goto n
}
c9=int32(*_u16(a,uint32(bf+c8<<1)))
if c9&64512!=56320{I=g
goto n
}
db=g<<10+c9-56613888
goto cZ
H:return
aG:de=hl
goto aH
aI:hm= *_i32(a,uint32(J)+8)
bg=int32(*_i16(a,uint32(J)+4))
if bg<0{goto c0
}
bh=bg>>5
c1:if uint32(bh)<=uint32(ak){K=65535
goto o
}
hn= *_i32(a,uint32(J)+16)
if bg&2!=0{goto c2
}
bi=hn
c3:df=bi+ak<<1
h=int32(*_u16(a,uint32(df)))
if h&63488!=55296{K=h
goto o
}
if h&1024==0{goto c4
}
if ak<=0{K=h
goto o
}
di=int32(*_u16(a,uint32(df-2)))
if di&64512!=55296{K=h
goto o
}
K=h+di<<10-56613888
o:dj=K
c5:if uint32(dj)<65536{goto c6
}
dk=2
c7:ho= *_i32(a,uint32(l0)+396)
hp= *_i32(a,uint32(l0)+392)
aM=hp
dl=ho
dm=dk
goto aJ
c0:bh=hm
goto c1
c2:bi=J+6
goto c3
c4:dg=ak+1
if dg==bh{K=h
goto o
}
dh=int32(*_u16(a,uint32(bi+dg<<1)))
if dh&64512!=56320{K=h
goto o
}
dj=h<<10+dh-56613888
goto c5
c6:dk=1
goto c7
aK:do=hq
goto aL
I:ge=281470681743360
if co&ge==ge{goto J
}
if dp&65535!=0{goto J
}
al=65799
goto y
c8:hK= *_i32(a,uint32(B)+8)
if aN<0{goto c9
}
d7=aN>>5
da:if d7!=O{goto db
}
ee=2
ef=O
dc: *_i32(a,uint32(l0)+396)=ef+ee
bE= *_i32(a,uint32(l0)+400)
eg=1
*_u8(a,uint32(bE)+40)=uint8(eg)
hO= *_i32(a,uint32(bE)+44)
*_i32(a,uint32(bE)+44)=hO+eg
goto bk
aM:dt=dr
goto aN
aO:hs= *_i32(a,uint32(L)+8)
bl=int32(*_i16(a,uint32(L)+4))
if bl<0{goto dd
}
bm=bl>>5
de:if uint32(bm)<=uint32(am){N=65535
goto p
}
ht= *_i32(a,uint32(L)+16)
if bl&2!=0{goto df
}
bn=ht
dg:du=bn+am<<1
i=int32(*_u16(a,uint32(du)))
if i&63488!=55296{N=i
goto p
}
if i&1024==0{goto dh
}
if am<=0{N=i
goto p
}
dx=int32(*_u16(a,uint32(du-2)))
if dx&64512!=55296{N=i
goto p
}
N=i+dx<<10-56613888
p:dy=N
di:O= *_i32(a,uint32(l0)+396)
B= *_i32(a,uint32(l0)+392)
aN=int32(*_i16(a,uint32(B)+4))
if dy==46{goto c8
}
hu= *_i32(a,uint32(B)+8)
aA=B
an=O
dz=aN
dA=aN>>5
dB=hu
goto aP
dd:bm=hs
goto de
df:bn=L+6
goto dg
dh:dv=am+1
if dv==bm{N=i
goto p
}
dw=int32(*_u16(a,uint32(bn+dv<<1)))
if dw&64512!=56320{N=i
goto p
}
dy=i<<10+dw-56613888
goto di
aQ:dC=dB
goto aR
aS:bp=hv
goto aT
aU:bq=aA+6
goto aV
aW:dE=an+1
if dE==bp{P=j
goto f
}
dF=int32(*_u16(a,uint32(bq+dE<<1)))
if dF&64512!=56320{P=j
goto f
}
dH=j<<10+dF-56613888
goto aX
aY:dJ=hx
goto aZ
a0:bs=hy
goto a1
a2:bt=ao+6
goto a3
a4:dL=aB+1
if dL==bs{Q=k
goto g
}
dM=int32(*_u16(a,uint32(bt+dL<<1)))
if dM&64512!=56320{Q=k
goto g
}
dO=k<<10+dM-56613888
goto a5
a6:dP=1
goto a7
a8:dR=hB
goto a9
ba:bv=hC
goto bb
bc:bw=ap+6
goto bd
be:dT=aC+1
if dT==bv{R=l
goto h
}
dU=int32(*_u16(a,uint32(bw+dT<<1)))
if dU&64512!=56320{R=l
goto h
}
bx=l<<10+dU-56613888
goto bf
bg:dY=hG
goto bh
bi:hH= *_i32(a,uint32(ar)+8)
by=int32(*_i16(a,uint32(ar)+4))
if by<0{goto dj
}
bz=by>>5
dk:if uint32(bz)<=uint32(aq){S=65535
goto q
}
hI= *_i32(a,uint32(ar)+16)
if by&2!=0{goto dl
}
bA=hI
dm:dZ=bA+aq<<1
n=int32(*_u16(a,uint32(dZ)))
if n&63488!=55296{S=n
goto q
}
if n&1024==0{goto dn
}
if aq<=0{S=n
goto q
}
d2=int32(*_u16(a,uint32(dZ-2)))
if d2&64512!=55296{S=n
goto q
}
S=n+d2<<10-56613888
q:d3=S
do:if uint32(d3)<65536{goto dp
}
d4=2
dq:hJ= *_i32(a,uint32(l0)+396)
d5=d4
d6=hJ
goto bj
dj:bz=hH
goto dk
dl:bA=ar+6
goto dm
dn:d0=aq+1
if d0==bz{S=n
goto q
}
d1=int32(*_u16(a,uint32(bA+d0<<1)))
if d1&64512!=56320{S=n
goto q
}
d3=n<<10+d1-56613888
goto do
dp:d4=1
goto dq
c9:d7=hK
goto da
db:hL= *_i32(a,uint32(B)+8)
bB=int32(*_i16(a,uint32(B)+4))
if bB<0{goto dr
}
bC=bB>>5
ds:if uint32(bC)<=uint32(O){T=65535
goto r
}
hM= *_i32(a,uint32(B)+16)
if bB&2!=0{goto dt
}
bD=hM
du:d8=bD+O<<1
o=int32(*_u16(a,uint32(d8)))
if o&63488!=55296{T=o
goto r
}
if o&1024==0{goto dv
}
if O<=0{T=o
goto r
}
eb=int32(*_u16(a,uint32(d8-2)))
if eb&64512!=55296{T=o
goto r
}
T=o+eb<<10-56613888
r:ec=T
dw:if uint32(ec)<65536{goto dx
}
ed=2
dy:hN= *_i32(a,uint32(l0)+396)
ee=ed
ef=hN
goto dc
dr:bC=hL
goto ds
dt:bD=B+6
goto du
dv:d9=O+1
if d9==bC{T=o
goto r
}
ea=int32(*_u16(a,uint32(bD+d9<<1)))
if ea&64512!=56320{T=o
goto r
}
ec=o<<10+ea-56613888
goto dw
dx:ed=1
goto dy
bl:ek=hP
goto bm
bo:bH=hQ
goto bp
bq:bI=aD+6
goto br
bs:em=aE+1
if em==bH{U=p
goto i
}
en=int32(*_u16(a,uint32(bI+em<<1)))
if en&64512!=56320{U=p
goto i
}
bJ=p<<10+en-56613888
goto bt
bu:if bJ!=35{goto b
}
hS= *_i32(a,uint32(c)+44)
aQ=1
*_i32(a,uint32(c)+44)=hS+aQ
hT= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=hT+aQ
hU= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=hU+aQ
bT=aP+aQ
goto K
bv: *_i32(a,uint32(l1))=65792
goto b
dz:bT=aP+1
goto K
bw:er=ep
goto bx
by:hZ= *_i32(a,uint32(V)+8)
bM=int32(*_i16(a,uint32(V)+4))
if bM<0{goto dA
}
bN=bM>>5
dB:if uint32(bN)<=uint32(as){W=65535
goto s
}
h0= *_i32(a,uint32(V)+16)
if bM&2!=0{goto dC
}
bO=h0
dD:es=bO+as<<1
q=int32(*_u16(a,uint32(es)))
if q&63488!=55296{W=q
goto s
}
if q&1024==0{goto dE
}
if as<=0{W=q
goto s
}
ev=int32(*_u16(a,uint32(es-2)))
if ev&64512!=55296{W=q
goto s
}
W=q+ev<<10-56613888
s:ew=W
dF:if ew==48{goto dz
}
bP= *_i32(a,uint32(l0)+392)
ex=int32(*_i16(a,uint32(bP)+4))
h1= *_i32(a,uint32(bP)+8)
h2= *_i32(a,uint32(l0)+396)
aF=bP
ey=ex
at=h2
ez=h1
eA=ex>>5
goto bz
dA:bN=hZ
goto dB
dC:bO=V+6
goto dD
dE:et=as+1
if et==bN{W=q
goto s
}
eu=int32(*_u16(a,uint32(bO+et<<1)))
if eu&64512!=56320{W=q
goto s
}
ew=q<<10+eu-56613888
goto dF
bA:eB=ez
goto bB
bC:h3= *_i32(a,uint32(aF)+8)
bQ=int32(*_i16(a,uint32(aF)+4))
if bQ<0{goto dG
}
bR=bQ>>5
dH:if uint32(bR)<=uint32(at){X=65535
goto t
}
h4= *_i32(a,uint32(aF)+16)
if bQ&2!=0{goto dI
}
bS=h4
dJ:eC=bS+at<<1
r=int32(*_u16(a,uint32(eC)))
if r&63488!=55296{X=r
goto t
}
if r&1024==0{goto dK
}
if at<=0{X=r
goto t
}
eF=int32(*_u16(a,uint32(eC-2)))
if eF&64512!=55296{X=r
goto t
}
X=r+eF<<10-56613888
t:eG=X
dL:eH=eG-48
goto bD
dG:bR=h3
goto dH
dI:bS=aF+6
goto dJ
dK:eD=at+1
if eD==bR{X=r
goto t
}
eE=int32(*_u16(a,uint32(bS+eD<<1)))
if eE&64512!=56320{X=r
goto t
}
eG=r<<10+eE-56613888
goto dL
bE:eJ=h6
goto bF
bG:h7= *_i32(a,uint32(Y)+8)
bU=int32(*_i16(a,uint32(Y)+4))
if bU<0{goto dM
}
bV=bU>>5
dN:if uint32(bV)<=uint32(au){Z=65535
goto u
}
h8= *_i32(a,uint32(Y)+16)
if bU&2!=0{goto dO
}
bW=h8
dP:eK=bW+au<<1
s=int32(*_u16(a,uint32(eK)))
if s&63488!=55296{Z=s
goto u
}
if s&1024==0{goto dQ
}
if au<=0{Z=s
goto u
}
eN=int32(*_u16(a,uint32(eK-2)))
if eN&64512!=55296{Z=s
goto u
}
Z=s+eN<<10-56613888
u:eO=Z
dR:if uint32(eO)<65536{goto dS
}
eP=2
dT:h9= *_i32(a,uint32(l0)+396)
ia= *_i32(a,uint32(l0)+392)
aR=ia
eQ=h9
eR=eP
goto bH
dM:bV=h7
goto dN
dO:bW=Y+6
goto dP
dQ:eL=au+1
if eL==bV{Z=s
goto u
}
eM=int32(*_u16(a,uint32(bW+eL<<1)))
if eM&64512!=56320{Z=s
goto u
}
eO=s<<10+eM-56613888
goto dR
dS:eP=1
goto dT
bI:eT=ib
goto bJ
bK:eV=id
goto bL
bM:bZ=ie
goto bN
bO:b0=av+6
goto bP
bQ:eX=aG+1
if eX==bZ{aa=t
goto j
}
eY=int32(*_u16(a,uint32(b0+eX<<1)))
if eY&64512!=56320{aa=t
goto j
}
e0=t<<10+eY-56613888
goto bR
bS: *_i32(a,uint32(l1))=65795
goto z
bT:e2=ih
goto bU
bV:ii= *_i32(a,uint32(ab)+8)
b1=int32(*_i16(a,uint32(ab)+4))
if b1<0{goto dU
}
b2=b1>>5
dV:if uint32(b2)<=uint32(aw){ac=65535
goto v
}
ij= *_i32(a,uint32(ab)+16)
if b1&2!=0{goto dW
}
b3=ij
dX:e3=b3+aw<<1
u=int32(*_u16(a,uint32(e3)))
if u&63488!=55296{ac=u
goto v
}
if u&1024==0{goto dY
}
if aw<=0{ac=u
goto v
}
e6=int32(*_u16(a,uint32(e3-2)))
if e6&64512!=55296{ac=u
goto v
}
ac=u+e6<<10-56613888
v:e7=ac
dZ:if uint32(e7)<65536{goto d0
}
e8=2
d1:ik= *_i32(a,uint32(l0)+396)
il= *_i32(a,uint32(l0)+392)
e9=e8
C=il
fa=ik
goto bW
dU:b2=ii
goto dV
dW:b3=ab+6
goto dX
dY:e4=aw+1
if e4==b2{ac=u
goto v
}
e5=int32(*_u16(a,uint32(b3+e4<<1)))
if e5&64512!=56320{ac=u
goto v
}
e7=u<<10+e5-56613888
goto dZ
d0:e8=1
goto d1
bX:fc=in
goto bY
bZ:b5=io
goto b0
b1:b6=C+6
goto b2
b3:fe=ad+1
if fe==b5{ae=v
goto k
}
ff=int32(*_u16(a,uint32(b6+fe<<1)))
if ff&64512!=56320{ae=v
goto k
}
fh=v<<10+ff-56613888
goto b4
b5:fj=iq
goto b6
b7:ir= *_i32(a,uint32(D)+8)
b7=int32(*_i16(a,uint32(D)+4))
if b7<0{goto d2
}
b8=b7>>5
d3:if uint32(b8)<=uint32(af){ag=65535
goto w
}
is= *_i32(a,uint32(D)+16)
if b7&2!=0{goto d4
}
b9=is
d5:fk=b9+af<<1
w=int32(*_u16(a,uint32(fk)))
if w&63488!=55296{ag=w
goto w
}
if w&1024==0{goto d6
}
if af<=0{ag=w
goto w
}
fn=int32(*_u16(a,uint32(fk-2)))
if fn&64512!=55296{ag=w
goto w
}
ag=w+fn<<10-56613888
w:fo=ag
d7:if uint32(fo)<65536{goto d8
}
fp=2
d9:it= *_i32(a,uint32(l0)+396)
iu= *_i32(a,uint32(l0)+392)
fq=fp
fr=iu
fs=it
goto b8
d2:b8=ir
goto d3
d4:b9=D+6
goto d5
d6:fl=af+1
if fl==b8{ag=w
goto w
}
fm=int32(*_u16(a,uint32(b9+fl<<1)))
if fm&64512!=56320{ag=w
goto w
}
fo=w<<10+fm-56613888
goto d7
d8:fp=1
goto d9
b9:fw=iw
goto ca
cc:cb=ix
goto cd
ce:cc=aI+6
goto cf
cg:fy=aJ+1
if fy==cb{ah=x
goto l
}
fz=int32(*_u16(a,uint32(cc+fy<<1)))
if fz&64512!=56320{ah=x
goto l
}
fB=x<<10+fz-56613888
goto ch
ci:fD=iz
goto cj
ck:iA= *_i32(a,uint32(ai)+8)
cd=int32(*_i16(a,uint32(ai)+4))
if cd<0{goto ea
}
ce=cd>>5
eb:if uint32(ce)<=uint32(ax){aj=65535
goto x
}
iB= *_i32(a,uint32(ai)+16)
if cd&2!=0{goto ec
}
cf=iB
ed:fE=cf+ax<<1
y=int32(*_u16(a,uint32(fE)))
if y&63488!=55296{aj=y
goto x
}
if y&1024==0{goto ee
}
if ax<=0{aj=y
goto x
}
fH=int32(*_u16(a,uint32(fE-2)))
if fH&64512!=55296{aj=y
goto x
}
aj=y+fH<<10-56613888
x:fI=aj
ef:if uint32(fI)<65536{goto eg
}
fJ=2
eh:iC= *_i32(a,uint32(l0)+396)
iD= *_i32(a,uint32(l0)+392)
fK=fJ
aT=iD
fL=iC
goto cl
ea:ce=iA
goto eb
ec:cf=ai+6
goto ed
ee:fF=ax+1
if fF==ce{aj=y
goto x
}
fG=int32(*_u16(a,uint32(cf+fF<<1)))
if fG&64512!=56320{aj=y
goto x
}
fI=y<<10+fG-56613888
goto ef
eg:fJ=1
goto eh
cm:fO=iG
goto cn
co:fR=iI
goto cp
cq: *_i32(a,uint32(l1))=65798
goto D
cr:fT=iM
goto cs
ct:iN=Fn35538(m,cj,ci)
a=m.M
if uint32(iN)<65536{goto ei
}
fU=2
ej:iO= *_i32(a,uint32(l0)+396)
iP= *_i32(a,uint32(l0)+400)
fV=iO
fW=fU
fX=iP
goto cu
ei:fU=1
goto ej
ek:i7= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(fZ)+4)=i7
goto cC
M:goto ek
cw:f2=iV
goto cx
cz:i4= *_i32(a,uint32(l0)+400)
i5=1
*_u8(a,uint32(i4)+133)=uint8(i5)
goto m
cA:i2= *_i32(a,uint32(l0)+400)
i3=1
*_u8(a,uint32(i2)+132)=uint8(i3)
goto m
cB:i0= *_i32(a,uint32(l0)+400)
i1=1
*_u8(a,uint32(i0)+130)=uint8(i1)
goto m
cy:iW= *_i32(a,uint32(l0)+400)
iX=1
*_u8(a,uint32(iW)+128)=uint8(iX)
goto m
cD:f6=i9
goto cE
cF: *_i32(a,uint32(l1))=65798
goto a
cG:f8=jd
goto cH
cI:je=Fn35538(m,cn,cm)
a=m.M
if uint32(je)<65536{goto el
}
f9=2
em:jf= *_i32(a,uint32(l0)+396)
jg= *_i32(a,uint32(l0)+400)
ga=jf
gb=f9
gc=jg
goto cJ
el:f9=1
goto em
}
func Fn33626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,ei,Y,bt,b1,ej,Z,ek,a3,b2,el,bu,a4,b3,b4,bv int32
var b5,b6,b7,a5,em,b8,b9,ca,a6,cb,en,bw,a7,bx,cc,eo int32
var aa,ep,a8,cd,eq,by,a9,ce,cf,bz,cg,ch,ci,ba,er,cj int32
var ck,cl,bb,cm,es,bA,bc,bB,cn,et,ab,eu,bd,co,ev,bC int32
var be,cp,cq,bD,cr,cs,ct,bf,ew,cu,cv,cw,bg,cx,ex,bE int32
var bh,aR,bF,c,ey,bG,bH,cy,ez,cz,eA,cA,eB,h,eC,cB int32
var cC,cD,eD,cE,cF,cG,bI,cH,eE,cI,cJ,k,eF,eG,eH,eI int32
var eJ,eK,eL,eM,eN,eO,cK,l,eP,ac,eQ,L,eR,cL,cM,cN int32
var bJ,cO,eS,cP,cQ,n,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2 int32
var cR,o,e3,bi,cS,e4,p,bj,cT,Q,bK,cU,aw,e5,bL,bM int32
var e6,cV,e7,cW,cX,bN,cY,e8,cZ,c0,q,e9,fa,fb,fc,fd int32
var fe,ff,fg,fh,fi,c1,r,fj,bk,fk,ax,fl,c2,c3,c4,bO int32
var c5,fm,c6,c7,s,fn,fo,fp,fq,fr,fs,ft,fu,fv,fw,c8 int32
var t,fx,bl,ay,fy,R,S,fz,bP,bQ,fA,c9,fB,da,db,bR int32
var dc,fC,dd,de,u,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM,df int32
var v,fN,bm,fO,az,fP,dg,dh,di,bS,dj,fQ,dk,dl,w,fR int32
var fS,fT,fU,fV,fW,fX,fY,fZ,f0,dm,x,f1,bn,dn,f2,do int32
var dp,N,T,U,aS,aA,f3,dq,dr,g,f4,d,ds,dt,f5,du int32
var dv,y,f6,f7,f8,f9,ga,gb,gc,gd,ge,gf,dw,z,gg,b int32
var dx,aB,dy,bT,dz,gh,dA,dB,A,gi,gj,gk,gl,gm,gn,gp int32
var gq,gr,gs,dC,B,gt,aC,gu,ad,dD,bU,dE,gv,dF,dG,C int32
var gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,dH,D,gG,ae,dI,dJ int32
var dK,gH,af,dL,bV,dM,gI,dN,dO,E,gJ,gK,gL,gM,gN,gO int32
var gP,gQ,gR,gS,dP,F,gT,aD,gU,aE,dQ,bW,dR,gV,dS,dT int32
var G,gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5,dU,H,g6,aT,dV int32
var g7,aF,dW,bX,dX,g8,dY,dZ,I,g9,ha,hb,hc,hd,he,hf int32
var hg,hh,hi,d0,J,hj,bo,bY,hk,bp,aU,aG,aH,aI,aV,aW int32
var aX,aY,K,aZ,aJ,i,aK,j,e,bq,V,W,X,O,ag,d1 int32
var d2,d3,ah,ai,aj,ak,d4,d5,al,am,an,ao,d6,d7,ap,aq int32
var ar,as,d8,d9,at,au,av,br,ea,eb,bZ,b0,a0,a1,a2,aL int32
var aM,aN,aO,hl,ec,ed,P,bs,hm,ee,ef,eg,eh,aP,aQ int32
_=hm
f=0
ei=m.G0
Y=ei-16
m.G0=Y
bt=f
ah:b1=bt+2
ej=int32(*_u16(a,uint32(bt)+uint32(_consts[98])))
if ej!=0{bt=b1
goto ah
}
Z=(b1-2)>>1
ek=m.G0
a3=ek-16
m.G0=a3
b2=int32(*_u16(a,uint32(l1)+4))
if b2&1!=0{a7=255
goto y
}
el= *_i32(a,uint32(l1)+8)
bu=base.I32_extend16_s(b2)
if bu<0{goto ai
}
a4=bu>>5
aj:if l2<a4{goto ak
}
b3=a4
al:b4=0
if b4<=l2{goto am
}
bv=b4
an:b5=a4-bv
if Z<b5{goto ao
}
b6=b5
ap:b7=0
if b7<=Z{goto aq
}
a5=b7
ar:em= *_i32(a,uint32(l1)+16)
if bu&2!=0{goto as
}
b8=em
at:b9=bv<<1+b8
ca=25885808
if b9!=ca{goto au
}
if Z<0{goto av
}
bw=Z
aw:if a5==bw{goto G
}
a7=int32(uint32(a5-bw)>>24)|1
y:m.G0=a3+16
if base.I32_extend8_s(a7)==0{aR=Z
goto H
}
bx=0
ax:cc=bx+2
eo=int32(*_u16(a,uint32(bx)+uint32(_consts[99])))
if eo!=0{bx=cc
goto ax
}
aa=(cc-2)>>1
ep=m.G0
a8=ep-16
m.G0=a8
cd=int32(*_u16(a,uint32(l1)+4))
if cd&1!=0{bc=255
goto z
}
eq= *_i32(a,uint32(l1)+8)
by=base.I32_extend16_s(cd)
if by<0{goto ay
}
a9=by>>5
az:if l2<a9{goto aA
}
ce=a9
aB:cf=0
if cf<=l2{goto aC
}
bz=cf
aD:cg=a9-bz
if aa<cg{goto aE
}
ch=cg
aF:ci=0
if ci<=aa{goto aG
}
ba=ci
aH:er= *_i32(a,uint32(l1)+16)
if by&2!=0{goto aI
}
cj=er
aJ:ck=bz<<1+cj
cl=25885816
if ck!=cl{goto aK
}
if aa<0{goto aL
}
bA=aa
aM:if ba==bA{goto I
}
bc=int32(uint32(ba-bA)>>24)|1
z:m.G0=a8+16
if base.I32_extend8_s(bc)==0{aR=aa
goto H
}
bB=0
aN:cn=bB+2
et=int32(*_u16(a,uint32(bB)+uint32(_consts[100])))
if et!=0{bB=cn
goto aN
}
ab=(cn-2)>>1
eu=m.G0
bd=eu-16
m.G0=bd
co=int32(*_u16(a,uint32(l1)+4))
if co&1!=0{bh=255
goto A
}
ev= *_i32(a,uint32(l1)+8)
bC=base.I32_extend16_s(co)
if bC<0{goto aO
}
be=bC>>5
aP:if l2<be{goto aQ
}
cp=be
aR:cq=0
if cq<=l2{goto aS
}
bD=cq
aT:cr=be-bD
if ab<cr{goto aU
}
cs=cr
aV:ct=0
if ct<=ab{goto aW
}
bf=ct
aX:ew= *_i32(a,uint32(l1)+16)
if bC&2!=0{goto aY
}
cu=ew
aZ:cv=bD<<1+cu
cw=25885824
if cv!=cw{goto a0
}
if ab<0{goto a1
}
bE=ab
a2:if bf==bE{goto J
}
bh=int32(uint32(bf-bE)>>24)|1
A:m.G0=bd+16
if base.I32_extend8_s(bh)!=0{aP=f
aQ=f
goto p
}
aR=ab
H:if aR==0{aP=f
aQ=f
goto p
}
bF=l2+aR
c=bF+1
ey= *_i32(a,uint32(l1)+8)
bG=int32(*_i16(a,uint32(l1)+4))
if bG<0{goto a3
}
bH=bG>>5
a4:if bH<=c{goto a5
}
if uint32(bH)<=uint32(bF){goto a6
}
cy=1
ez= *_i32(a,uint32(l1)+16)
if bG&2!=0{goto a7
}
cz=ez
a8:eA=int32(*_u16(a,uint32(bF<<(uint(cy)%32)+cz)))
switch eA-43{case 0:cA=cy
goto K
default:aP=0
aQ=f
case 2:goto a9
}
p: *_i32(a,uint32(l3))=aQ
m.G0=Y+16
return aP
ai:a4=el
goto aj
ak:b3=l2
goto al
am:bv=b3
goto an
ao:b6=Z
goto ap
aq:a5=b6
goto ar
G:a7=0
goto y
as:b8=l1+6
goto at
au:a6=0
*_i32(a,uint32(a3)+12)=a6
cb=Fn35747(m,b9,a5,ca,Z,65536,a6,a6,a3+12)
a=m.M
if cb==a6{goto G
}
a7=int32(uint32(cb)>>24)|1
goto y
av:en=Fn35766(m,25885808)
a=m.M
bw=en
goto aw
ay:a9=eq
goto az
aA:ce=l2
goto aB
aC:bz=ce
goto aD
aE:ch=aa
goto aF
aG:ba=ch
goto aH
I:bc=0
goto z
aI:cj=l1+6
goto aJ
aK:bb=0
*_i32(a,uint32(a8)+12)=bb
cm=Fn35747(m,ck,ba,cl,aa,65536,bb,bb,a8+12)
a=m.M
if cm==bb{goto I
}
bc=int32(uint32(cm)>>24)|1
goto z
aL:es=Fn35766(m,25885816)
a=m.M
bA=es
goto aM
aO:be=ev
goto aP
aQ:cp=l2
goto aR
aS:bD=cp
goto aT
aU:cs=ab
goto aV
aW:bf=cs
goto aX
J:bh=0
goto A
aY:cu=l1+6
goto aZ
a0:bg=0
*_i32(a,uint32(bd)+12)=bg
cx=Fn35747(m,cv,bf,cw,ab,65536,bg,bg,bd+12)
a=m.M
if cx==bg{goto J
}
bh=int32(uint32(cx)>>24)|1
goto A
a1:ex=Fn35766(m,25885824)
a=m.M
bE=ex
goto a2
a3:bH=ey
goto a4
a5:aP=0
aQ=f
goto p
a6:aP=0
aQ=f
goto p
K:eB=m.G0
h=eB-16
m.G0=h
eC= *_i32(a,uint32(l1)+8)
cB=int32(*_i16(a,uint32(l1)+4))
cC=Y+12
cD=0
*_i32(a,uint32(cC))=cD
eD= *_i32(a,uint32(l1)+8)
cE=int32(*_i16(a,uint32(l1)+4))
if cE<cD{goto ba
}
cF=cE>>5
bb:if cF<=c{goto L
}
cG=h+4
bI=0
*_i32(a,uint32(cG))=bI
cH= -1
eE= *_i32(a,uint32(l1)+8)
cI=int32(*_i16(a,uint32(l1)+4))
if cI<bI{goto bc
}
cJ=cI>>5
bd:if cJ<=c{ac=cH
goto M
}
k=Fn35538(m,l1,c)
a=m.M
eF= *_i32(a,uint32(l0)+572)
if k==eF{l=bI
goto a
}
eG= *_i32(a,uint32(l0)+576)
if eG==k{goto be
}
eH= *_i32(a,uint32(l0)+580)
if eH==k{goto bf
}
eI= *_i32(a,uint32(l0)+584)
if eI==k{goto bg
}
eJ= *_i32(a,uint32(l0)+588)
if eJ==k{goto bh
}
eK= *_i32(a,uint32(l0)+592)
if eK==k{goto bi
}
eL= *_i32(a,uint32(l0)+596)
if eL==k{goto bj
}
eM= *_i32(a,uint32(l0)+600)
if eM==k{goto bk
}
eN= *_i32(a,uint32(l0)+604)
if eN==k{goto bl
}
eO= *_i32(a,uint32(l0)+608)
if eO==k{goto bm
}
cK=Fn34927(m,k)
a=m.M
if 9<uint32(cK){ac=cH
goto M
}
l=cK
a:eP=Fn35541(m,l1,c,1)
a=m.M
*_i32(a,uint32(cG))=eP-c
ac=l
M:if ac<0{goto L
}
eQ= *_i32(a,uint32(h)+4)
L=eQ+c
eR= *_i32(a,uint32(l1)+8)
cL=int32(*_i16(a,uint32(l1)+4))
if cL<0{goto bn
}
cM=cL>>5
bo:if cM<=L{goto bp
}
cN=h+4
bJ=0
*_i32(a,uint32(cN))=bJ
cO= -1
eS= *_i32(a,uint32(l1)+8)
cP=int32(*_i16(a,uint32(l1)+4))
if cP<bJ{goto bq
}
cQ=cP>>5
br:if cQ<=L{bi=cO
goto N
}
n=Fn35538(m,l1,L)
a=m.M
eT= *_i32(a,uint32(l0)+572)
if n==eT{o=bJ
goto b
}
eU= *_i32(a,uint32(l0)+576)
if eU==n{goto bs
}
eV= *_i32(a,uint32(l0)+580)
if eV==n{goto bt
}
eW= *_i32(a,uint32(l0)+584)
if eW==n{goto bu
}
eX= *_i32(a,uint32(l0)+588)
if eX==n{goto bv
}
eY= *_i32(a,uint32(l0)+592)
if eY==n{goto bw
}
eZ= *_i32(a,uint32(l0)+596)
if eZ==n{goto bx
}
e0= *_i32(a,uint32(l0)+600)
if e0==n{goto by
}
e1= *_i32(a,uint32(l0)+604)
if e1==n{goto bz
}
e2= *_i32(a,uint32(l0)+608)
if e2==n{goto bA
}
cR=Fn34927(m,n)
a=m.M
if 9<uint32(cR){bi=cO
goto N
}
o=cR
b:e3=Fn35541(m,l1,L,1)
a=m.M
*_i32(a,uint32(cN))=e3-L
bi=o
N:if bi<0{goto bB
}
cS=bi+ac*10
if uint32(cS)<=23{goto bC
}
p=L
bj=ac
B:cT=0
if p==c{aS=cT
goto C
}
Q=p+1
if cB<0{goto bD
}
bK=cB>>5
bE:if bK<=Q{goto bF
}
aw=0
e5= *_i32(a,uint32(l1)+8)
bL=int32(*_i16(a,uint32(l1)+4))
if bL<aw{goto bG
}
bM=bL>>5
bH:if uint32(p)<uint32(bM){goto bI
}
cW=65535
bJ:if cW&65535!=58{goto bK
}
if bM<=Q{goto v
}
cX=h+8
bN=0
*_i32(a,uint32(cX))=bN
cY= -1
e8= *_i32(a,uint32(l1)+8)
cZ=int32(*_i16(a,uint32(l1)+4))
if cZ<bN{goto bL
}
c0=cZ>>5
bM:if c0<=Q{bk=cY
goto O
}
q=Fn35538(m,l1,Q)
a=m.M
e9= *_i32(a,uint32(l0)+572)
if q==e9{r=bN
goto c
}
fa= *_i32(a,uint32(l0)+576)
if fa==q{goto bN
}
fb= *_i32(a,uint32(l0)+580)
if fb==q{goto bO
}
fc= *_i32(a,uint32(l0)+584)
if fc==q{goto bP
}
fd= *_i32(a,uint32(l0)+588)
if fd==q{goto bQ
}
fe= *_i32(a,uint32(l0)+592)
if fe==q{goto bR
}
ff= *_i32(a,uint32(l0)+596)
if ff==q{goto bS
}
fg= *_i32(a,uint32(l0)+600)
if fg==q{goto bT
}
fh= *_i32(a,uint32(l0)+604)
if fh==q{goto bU
}
fi= *_i32(a,uint32(l0)+608)
if fi==q{goto bV
}
c1=Fn34927(m,q)
a=m.M
if 9<uint32(c1){bk=cY
goto O
}
r=c1
c:fj=Fn35541(m,l1,Q,1)
a=m.M
*_i32(a,uint32(cX))=fj-Q
bk=r
O:if bk<0{goto v
}
fk= *_i32(a,uint32(h)+8)
ax=fk+Q
fl= *_i32(a,uint32(l1)+8)
c2=int32(*_i16(a,uint32(l1)+4))
if c2<0{goto bW
}
c3=c2>>5
bX:if c3<=ax{goto v
}
c4=h+8
bO=0
*_i32(a,uint32(c4))=bO
c5= -1
fm= *_i32(a,uint32(l1)+8)
c6=int32(*_i16(a,uint32(l1)+4))
if c6<bO{goto bY
}
c7=c6>>5
bZ:if c7<=ax{bl=c5
goto P
}
s=Fn35538(m,l1,ax)
a=m.M
fn= *_i32(a,uint32(l0)+572)
if s==fn{t=bO
goto d
}
fo= *_i32(a,uint32(l0)+576)
if fo==s{goto b0
}
fp= *_i32(a,uint32(l0)+580)
if fp==s{goto b1
}
fq= *_i32(a,uint32(l0)+584)
if fq==s{goto b2
}
fr= *_i32(a,uint32(l0)+588)
if fr==s{goto b3
}
fs= *_i32(a,uint32(l0)+592)
if fs==s{goto b4
}
ft= *_i32(a,uint32(l0)+596)
if ft==s{goto b5
}
fu= *_i32(a,uint32(l0)+600)
if fu==s{goto b6
}
fv= *_i32(a,uint32(l0)+604)
if fv==s{goto b7
}
fw= *_i32(a,uint32(l0)+608)
if fw==s{goto b8
}
c8=Fn34927(m,s)
a=m.M
if 9<uint32(c8){bl=c5
goto P
}
t=c8
d:fx=Fn35541(m,l1,ax,1)
a=m.M
*_i32(a,uint32(c4))=fx-ax
bl=t
P:if bl<0{goto v
}
ay=bl+bk*10
if uint32(ay)<60{goto b9
}
v:N=p
T=aw
U= -1
n:if N==c{aS=cT
goto C
}
*_i32(a,uint32(cC))=N-c
aS=U*60000+bj*3600000+T
C:m.G0=h+16
aA= *_i32(a,uint32(Y)+12)
f3= *_i32(a,uint32(l1)+8)
dq=int32(*_i16(a,uint32(l1)+4))
if dq<0{goto ca
}
dr=dq>>5
cb:if aA!=dr-c{goto cc
}
eg=aA
eh=aS
cd:aP=eh*cA
aQ=eg+aR+1
goto p
a9:cA= -1
goto K
a7:cz=l1+6
goto a8
bC:e4= *_i32(a,uint32(h)+4)
p=e4+L
bj=cS
goto B
L:aS=0
goto C
ba:cF=eD
goto bb
bc:cJ=eE
goto bd
be:l=1
goto a
bf:l=2
goto a
bg:l=3
goto a
bh:l=4
goto a
bi:l=5
goto a
bj:l=6
goto a
bk:l=7
goto a
bl:l=8
goto a
bm:l=9
goto a
bn:cM=eR
goto bo
bp:p=L
bj=ac
goto B
bq:cQ=eS
goto br
bs:o=1
goto b
bt:o=2
goto b
bu:o=3
goto b
bv:o=4
goto b
bw:o=5
goto b
bx:o=6
goto b
by:o=7
goto b
bz:o=8
goto b
bA:o=9
goto b
bB:p=L
bj=ac
goto B
bD:bK=eC
goto bE
bF:cU=0
N=p
T=cU
U=cU
goto n
bG:bM=e5
goto bH
bI:e6= *_i32(a,uint32(l1)+16)
if bL&2!=0{goto ce
}
cV=e6
cf:e7=int32(*_u16(a,uint32(p<<1+cV)))
cW=e7
goto bJ
ce:cV=l1+6
goto cf
bK:N=p
T=aw
U=0
goto n
b9:fy= *_i32(a,uint32(h)+8)
R=fy+ax
if R==Q{N=p
T=aw
U=ay
goto n
}
S=R+1
if bK<=S{goto cg
}
fz= *_i32(a,uint32(l1)+8)
bP=int32(*_i16(a,uint32(l1)+4))
if bP<0{goto ch
}
bQ=bP>>5
ci:if uint32(R)<uint32(bQ){goto cj
}
da=65535
ck:if da&65535!=58{goto cl
}
if bQ<=S{goto w
}
db=h+12
bR=0
*_i32(a,uint32(db))=bR
dc= -1
fC= *_i32(a,uint32(l1)+8)
dd=int32(*_i16(a,uint32(l1)+4))
if dd<bR{goto cm
}
de=dd>>5
cn:if de<=S{bm=dc
goto Q
}
u=Fn35538(m,l1,S)
a=m.M
fD= *_i32(a,uint32(l0)+572)
if u==fD{v=bR
goto e
}
fE= *_i32(a,uint32(l0)+576)
if fE==u{goto co
}
fF= *_i32(a,uint32(l0)+580)
if fF==u{goto cp
}
fG= *_i32(a,uint32(l0)+584)
if fG==u{goto cq
}
fH= *_i32(a,uint32(l0)+588)
if fH==u{goto cr
}
fI= *_i32(a,uint32(l0)+592)
if fI==u{goto cs
}
fJ= *_i32(a,uint32(l0)+596)
if fJ==u{goto ct
}
fK= *_i32(a,uint32(l0)+600)
if fK==u{goto cu
}
fL= *_i32(a,uint32(l0)+604)
if fL==u{goto cv
}
fM= *_i32(a,uint32(l0)+608)
if fM==u{goto cw
}
df=Fn34927(m,u)
a=m.M
if 9<uint32(df){bm=dc
goto Q
}
v=df
e:fN=Fn35541(m,l1,S,1)
a=m.M
*_i32(a,uint32(db))=fN-S
bm=v
Q:if bm<0{goto w
}
fO= *_i32(a,uint32(h)+12)
az=fO+S
fP= *_i32(a,uint32(l1)+8)
dg=int32(*_i16(a,uint32(l1)+4))
if dg<0{goto cx
}
dh=dg>>5
cy:if dh<=az{goto w
}
di=h+12
bS=0
*_i32(a,uint32(di))=bS
dj= -1
fQ= *_i32(a,uint32(l1)+8)
dk=int32(*_i16(a,uint32(l1)+4))
if dk<bS{goto cz
}
dl=dk>>5
cA:if dl<=az{bn=dj
goto R
}
w=Fn35538(m,l1,az)
a=m.M
fR= *_i32(a,uint32(l0)+572)
if w==fR{x=bS
goto f
}
fS= *_i32(a,uint32(l0)+576)
if fS==w{goto cB
}
fT= *_i32(a,uint32(l0)+580)
if fT==w{goto cC
}
fU= *_i32(a,uint32(l0)+584)
if fU==w{goto cD
}
fV= *_i32(a,uint32(l0)+588)
if fV==w{goto cE
}
fW= *_i32(a,uint32(l0)+592)
if fW==w{goto cF
}
fX= *_i32(a,uint32(l0)+596)
if fX==w{goto cG
}
fY= *_i32(a,uint32(l0)+600)
if fY==w{goto cH
}
fZ= *_i32(a,uint32(l0)+604)
if fZ==w{goto cI
}
f0= *_i32(a,uint32(l0)+608)
if f0==w{goto cJ
}
dm=Fn34927(m,w)
a=m.M
if 9<uint32(dm){bn=dj
goto R
}
x=dm
f:f1=Fn35541(m,l1,az,1)
a=m.M
*_i32(a,uint32(di))=f1-az
bn=x
R:if bn<0{goto w
}
dn=bn+bm*10
if uint32(dn)<60{goto cK
}
w:N=R
T= -1000
U=ay
goto n
bL:c0=e8
goto bM
bN:r=1
goto c
bO:r=2
goto c
bP:r=3
goto c
bQ:r=4
goto c
bR:r=5
goto c
bS:r=6
goto c
bT:r=7
goto c
bU:r=8
goto c
bV:r=9
goto c
bW:c3=fl
goto bX
bY:c7=fm
goto bZ
b0:t=1
goto d
b1:t=2
goto d
b2:t=3
goto d
b3:t=4
goto d
b4:t=5
goto d
b5:t=6
goto d
b6:t=7
goto d
b7:t=8
goto d
b8:t=9
goto d
cg:N=R
T=aw
U=ay
goto n
ch:bQ=fz
goto ci
cj:fA= *_i32(a,uint32(l1)+16)
if bP&2!=0{goto cL
}
c9=fA
cM:fB=int32(*_u16(a,uint32(R<<1+c9)))
da=fB
goto ck
cL:c9=l1+6
goto cM
cl:N=R
T=aw
U=ay
goto n
cK:f2= *_i32(a,uint32(h)+12)
do=f2+az
if S==do{goto cN
}
dp=do
cO:N=dp
T=dn*1000
U=ay
goto n
cm:de=fC
goto cn
co:v=1
goto e
cp:v=2
goto e
cq:v=3
goto e
cr:v=4
goto e
cs:v=5
goto e
ct:v=6
goto e
cu:v=7
goto e
cv:v=8
goto e
cw:v=9
goto e
cx:dh=fP
goto cy
cz:dl=fQ
goto cA
cB:x=1
goto f
cC:x=2
goto f
cD:x=3
goto f
cE:x=4
goto f
cF:x=5
goto f
cG:x=6
goto f
cH:x=7
goto f
cI:x=8
goto f
cJ:x=9
goto f
cN:dp=R
goto cO
ca:dr=f3
goto cb
cc:g=0
*_i32(a,uint32(Y)+8)=g
f4=m.G0
d=f4-48
m.G0=d
ds=d+12
*_i32(a,uint32(ds))=g
dt= -1
f5= *_i32(a,uint32(l1)+8)
du=int32(*_i16(a,uint32(l1)+4))
if du<g{goto cP
}
dv=du>>5
cQ:if dv<=c{b=dt
goto S
}
y=Fn35538(m,l1,c)
a=m.M
f6= *_i32(a,uint32(l0)+572)
if y==f6{z=g
goto g
}
f7= *_i32(a,uint32(l0)+576)
if f7==y{goto cR
}
f8= *_i32(a,uint32(l0)+580)
if f8==y{goto cS
}
f9= *_i32(a,uint32(l0)+584)
if f9==y{goto cT
}
ga= *_i32(a,uint32(l0)+588)
if ga==y{goto cU
}
gb= *_i32(a,uint32(l0)+592)
if gb==y{goto cV
}
gc= *_i32(a,uint32(l0)+596)
if gc==y{goto cW
}
gd= *_i32(a,uint32(l0)+600)
if gd==y{goto cX
}
ge= *_i32(a,uint32(l0)+604)
if ge==y{goto cY
}
gf= *_i32(a,uint32(l0)+608)
if gf==y{goto cZ
}
dw=Fn34927(m,y)
a=m.M
if 9<uint32(dw){b=dt
goto S
}
z=dw
g:gg=Fn35541(m,l1,c,1)
a=m.M
*_i32(a,uint32(ds))=gg-c
b=z
S:if 0<=b{goto c0
}
ec=g
ed=0
c1: *_i32(a,uint32(Y+8))=ed
P=ec
m:m.G0=d+48
bs= *_i32(a,uint32(Y)+8)
hm=base.B2i32(bs<aA)
if bs<aA{goto c2
}
ee=P
c3:if bs<aA{goto c4
}
ef=bs
c5:eg=ef
eh=ee
goto cd
cP:dv=f5
goto cQ
cR:z=1
goto g
cS:z=2
goto g
cT:z=3
goto g
cU:z=4
goto g
cV:z=5
goto g
cW:z=6
goto g
cX:z=7
goto g
cY:z=8
goto g
cZ:z=9
goto g
c0:dx= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+16)=dx
aB=c+dx
dy=d+12
bT=0
*_i32(a,uint32(dy))=bT
dz= -1
gh= *_i32(a,uint32(l1)+8)
dA=int32(*_i16(a,uint32(l1)+4))
if dA<bT{goto c6
}
dB=dA>>5
c7:if dB<=aB{aC=dz
goto T
}
A=Fn35538(m,l1,aB)
a=m.M
gi= *_i32(a,uint32(l0)+572)
if A==gi{B=bT
goto h
}
gj= *_i32(a,uint32(l0)+576)
if gj==A{goto c8
}
gk= *_i32(a,uint32(l0)+580)
if gk==A{goto c9
}
gl= *_i32(a,uint32(l0)+584)
if gl==A{goto da
}
gm= *_i32(a,uint32(l0)+588)
if gm==A{goto db
}
gn= *_i32(a,uint32(l0)+592)
if gn==A{goto dc
}
gp= *_i32(a,uint32(l0)+596)
if gp==A{goto dd
}
gq= *_i32(a,uint32(l0)+600)
if gq==A{goto de
}
gr= *_i32(a,uint32(l0)+604)
if gr==A{goto df
}
gs= *_i32(a,uint32(l0)+608)
if gs==A{goto dg
}
dC=Fn34927(m,A)
a=m.M
if 9<uint32(dC){aC=dz
goto T
}
B=dC
h:gt=Fn35541(m,l1,aB,1)
a=m.M
*_i32(a,uint32(dy))=gt-aB
aC=B
T:if aC<0{goto dh
}
gu= *_i32(a,uint32(d)+12)
ad=gu+aB
*_i32(a,uint32(d)+20)=ad-c
dD=d+12
bU=0
*_i32(a,uint32(dD))=bU
dE= -1
gv= *_i32(a,uint32(l1)+8)
dF=int32(*_i16(a,uint32(l1)+4))
if dF<bU{goto di
}
dG=dF>>5
dj:if dG<=ad{ae=dE
goto U
}
C=Fn35538(m,l1,ad)
a=m.M
gw= *_i32(a,uint32(l0)+572)
if C==gw{D=bU
goto i
}
gx= *_i32(a,uint32(l0)+576)
if gx==C{goto dk
}
gy= *_i32(a,uint32(l0)+580)
if gy==C{goto dl
}
gz= *_i32(a,uint32(l0)+584)
if gz==C{goto dm
}
gA= *_i32(a,uint32(l0)+588)
if gA==C{goto dn
}
gB= *_i32(a,uint32(l0)+592)
if gB==C{goto do
}
gC= *_i32(a,uint32(l0)+596)
if gC==C{goto dp
}
gD= *_i32(a,uint32(l0)+600)
if gD==C{goto dq
}
gE= *_i32(a,uint32(l0)+604)
if gE==C{goto dr
}
gF= *_i32(a,uint32(l0)+608)
if gF==C{goto ds
}
dH=Fn34927(m,C)
a=m.M
if 9<uint32(dH){ae=dE
goto U
}
D=dH
i:gG=Fn35541(m,l1,ad,1)
a=m.M
*_i32(a,uint32(dD))=gG-ad
ae=D
U:if 0<=ae{goto dt
}
dI=ad
dJ= -1
dK=2
du:aU=l1
aG=dI
aH=g
aI=dJ
aV=g
aW=g
aX=f
aY=f
K=dK
x:aZ=10
aJ=aG*aZ+aH
i=aC*aZ+aI
aK=aH*aZ+aU
j=aI*aZ+aG
e=b*aZ+aC
bq=0
switch K-1{case 0:goto dv
case 1:goto dw
case 2:goto dx
case 3:goto dy
case 4:goto dz
case 5:goto dA
default:V=bq
W=bq
X=g
}
o:if 23<V{goto D
}
if 59<W{goto D
}
if 59<X{goto D
}
aL=V
aM=W
aN=X
aO=K
q:hl= *_i32(a,uint32(aO<<2+d+12))
ec=aM*60000+aL*3600000+aN*1000
ed=hl
goto c1
dt:gH= *_i32(a,uint32(d)+12)
af=gH+ad
*_i32(a,uint32(d)+24)=af-c
dL=d+12
bV=0
*_i32(a,uint32(dL))=bV
dM= -1
gI= *_i32(a,uint32(l1)+8)
dN=int32(*_i16(a,uint32(l1)+4))
if dN<bV{goto dB
}
dO=dN>>5
dC:if dO<=af{aD=dM
goto V
}
E=Fn35538(m,l1,af)
a=m.M
gJ= *_i32(a,uint32(l0)+572)
if E==gJ{F=bV
goto j
}
gK= *_i32(a,uint32(l0)+576)
if gK==E{goto dD
}
gL= *_i32(a,uint32(l0)+580)
if gL==E{goto dE
}
gM= *_i32(a,uint32(l0)+584)
if gM==E{goto dF
}
gN= *_i32(a,uint32(l0)+588)
if gN==E{goto dG
}
gO= *_i32(a,uint32(l0)+592)
if gO==E{goto dH
}
gP= *_i32(a,uint32(l0)+596)
if gP==E{goto dI
}
gQ= *_i32(a,uint32(l0)+600)
if gQ==E{goto dJ
}
gR= *_i32(a,uint32(l0)+604)
if gR==E{goto dK
}
gS= *_i32(a,uint32(l0)+608)
if gS==E{goto dL
}
dP=Fn34927(m,E)
a=m.M
if 9<uint32(dP){aD=dM
goto V
}
F=dP
j:gT=Fn35541(m,l1,af,1)
a=m.M
*_i32(a,uint32(dL))=gT-af
aD=F
V:if aD<0{goto dM
}
gU= *_i32(a,uint32(d)+12)
aE=gU+af
*_i32(a,uint32(d)+28)=aE-c
dQ=d+12
bW=0
*_i32(a,uint32(dQ))=bW
dR= -1
gV= *_i32(a,uint32(l1)+8)
dS=int32(*_i16(a,uint32(l1)+4))
if dS<bW{goto dN
}
dT=dS>>5
dO:if dT<=aE{aT=dR
goto W
}
G=Fn35538(m,l1,aE)
a=m.M
gW= *_i32(a,uint32(l0)+572)
if G==gW{H=bW
goto k
}
gX= *_i32(a,uint32(l0)+576)
if gX==G{goto dP
}
gY= *_i32(a,uint32(l0)+580)
if gY==G{goto dQ
}
gZ= *_i32(a,uint32(l0)+584)
if gZ==G{goto dR
}
g0= *_i32(a,uint32(l0)+588)
if g0==G{goto dS
}
g1= *_i32(a,uint32(l0)+592)
if g1==G{goto dT
}
g2= *_i32(a,uint32(l0)+596)
if g2==G{goto dU
}
g3= *_i32(a,uint32(l0)+600)
if g3==G{goto dV
}
g4= *_i32(a,uint32(l0)+604)
if g4==G{goto dW
}
g5= *_i32(a,uint32(l0)+608)
if g5==G{goto dX
}
dU=Fn34927(m,G)
a=m.M
if 9<uint32(dU){aT=dR
goto W
}
H=dU
k:g6=Fn35541(m,l1,aE,1)
a=m.M
*_i32(a,uint32(dQ))=g6-aE
aT=H
W:if aT<0{goto dY
}
g7= *_i32(a,uint32(d)+12)
aF=g7+aE
*_i32(a,uint32(d)+32)=aF-c
dW=d+12
bX=0
*_i32(a,uint32(dW))=bX
dX= -1
g8= *_i32(a,uint32(l1)+8)
dY=int32(*_i16(a,uint32(l1)+4))
if dY<bX{goto dZ
}
dZ=dY>>5
d0:if dZ<=aF{bo=dX
goto X
}
I=Fn35538(m,l1,aF)
a=m.M
g9= *_i32(a,uint32(l0)+572)
if I==g9{J=bX
goto l
}
ha= *_i32(a,uint32(l0)+576)
if ha==I{goto d1
}
hb= *_i32(a,uint32(l0)+580)
if hb==I{goto d2
}
hc= *_i32(a,uint32(l0)+584)
if hc==I{goto d3
}
hd= *_i32(a,uint32(l0)+588)
if hd==I{goto d4
}
he= *_i32(a,uint32(l0)+592)
if he==I{goto d5
}
hf= *_i32(a,uint32(l0)+596)
if hf==I{goto d6
}
hg= *_i32(a,uint32(l0)+600)
if hg==I{goto d7
}
hh= *_i32(a,uint32(l0)+604)
if hh==I{goto d8
}
hi= *_i32(a,uint32(l0)+608)
if hi==I{goto d9
}
d0=Fn34927(m,I)
a=m.M
if 9<uint32(d0){bo=dX
goto X
}
J=d0
l:hj=Fn35541(m,l1,aF,1)
a=m.M
*_i32(a,uint32(dW))=hj-aF
bo=J
X:if bo<0{goto ea
}
hk= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+36)=hk+aF-c
bp=1
aU=bo
aG=aD
aH=aT
aI=ae
aV=bp
aW=bp
aX=bp
aY=bp
K=6
goto x
c6:dB=gh
goto c7
c8:B=1
goto h
c9:B=2
goto h
da:B=3
goto h
db:B=4
goto h
dc:B=5
goto h
dd:B=6
goto h
de:B=7
goto h
df:B=8
goto h
dg:B=9
goto h
dh:dI=g
dJ=aB
dK=1
goto du
di:dG=gv
goto dj
dk:D=1
goto i
dl:D=2
goto i
dm:D=3
goto i
dn:D=4
goto i
do:D=5
goto i
dp:D=6
goto i
dq:D=7
goto i
dr:D=8
goto i
ds:D=9
goto i
dB:dO=gI
goto dC
dD:F=1
goto j
dE:F=2
goto j
dF:F=3
goto j
dG:F=4
goto j
dH:F=5
goto j
dI:F=6
goto j
dJ:F=7
goto j
dK:F=8
goto j
dL:F=9
goto j
dM:aU=l1
aG= -1
aH=af
aI=ae
aV=1
aW=g
aX=f
aY=f
K=3
goto x
dN:dT=gV
goto dO
dP:H=1
goto k
dQ:H=2
goto k
dR:H=3
goto k
dS:H=4
goto k
dT:H=5
goto k
dU:H=6
goto k
dV:H=7
goto k
dW:H=8
goto k
dX:H=9
goto k
dY:dV=1
aU=l1
aG=aD
aH= -1
aI=ae
aV=dV
aW=dV
aX=f
aY=f
K=4
goto x
dZ:dZ=g8
goto d0
d1:J=1
goto l
d2:J=2
goto l
d3:J=3
goto l
d4:J=4
goto l
d5:J=5
goto l
d6:J=6
goto l
d7:J=7
goto l
d8:J=8
goto l
d9:J=9
goto l
ea:bY=1
aU= -1
aG=aD
aH=aT
aI=ae
aV=bY
aW=bY
aX=bY
aY=f
K=5
goto x
dA:V=e
W=j
X=aK
goto o
dz:V=b
W=i
X=aJ
goto o
dy:V=e
W=j
X=g
goto o
dx:V=b
W=i
X=g
goto o
dw:V=e
W=bq
X=g
goto o
dv:V=b
W=bq
X=g
goto o
D:O=0
if aC<O{P=O
goto m
}
ag=0
d1=1
d2=K-d1
switch d2-d1{case 0:goto eb
case 1:goto ec
case 2:goto ed
case 3:goto ee
case 4:goto ef
case 5:goto eg
default:ah=ag
ai=ag
aj=ag
}
r:if 23<ah{goto Y
}
if 59<ai{goto Y
}
if aj<60{aL=ah
aM=ai
aN=aj
aO=d2
goto q
}
Y:if aV==0{P=O
goto m
}
ak=0
d4=K-2
switch d4-1{case 0:goto eh
case 1:goto ei
case 2:goto ej
case 3:goto ek
case 4:goto el
case 5:goto em
default:al=ak
am=ak
an=ak
}
s:if 23<al{goto Z
}
if 59<am{goto Z
}
if an<60{aL=al
aM=am
aN=an
aO=d4
goto q
}
Z:if aW==0{P=O
goto m
}
ao=0
d6=K-3
switch d6-1{case 0:goto en
case 1:goto eo
case 2:goto ep
case 3:goto eq
case 4:goto er
case 5:goto es
default:ap=ao
aq=ao
ar=ao
}
t:if 23<ap{goto aa
}
if 59<aq{goto aa
}
if ar<60{aL=ap
aM=aq
aN=ar
aO=d6
goto q
}
aa:if aX==0{P=O
goto m
}
as=0
d8=K-4
switch d8-1{case 0:goto et
case 1:goto eu
case 2:goto ev
case 3:goto ew
case 4:goto ex
case 5:goto ey
default:at=as
au=as
av=as
}
u:if 23<at{goto ab
}
if 59<au{goto ab
}
if av<60{aL=at
aM=au
aN=av
aO=d8
goto q
}
ab:if aY==0{P=O
goto m
}
br=0
ea=K-5
switch ea-1{case 0:goto ez
case 1:goto eA
case 2:goto eB
case 3:goto eC
case 4:goto eD
case 5:goto eE
default:a0=br
a1=br
a2=br
}
E:if 23<a0{P=O
goto m
}
if 59<a1{P=O
goto m
}
if 60<=a2{P=O
goto m
}
aL=a0
aM=a1
aN=a2
aO=ea
goto q
ac:ah=d3
ai=ag
aj=ag
goto r
eb:d3=b
goto ac
ec:d3=e
goto ac
ed:ah=b
ai=i
aj=ag
goto r
ee:ah=e
ai=j
aj=ag
goto r
ef:ah=b
ai=i
aj=aJ
goto r
eg:ah=e
ai=j
aj=aK
goto r
ad:al=d5
am=ak
an=ak
goto s
eh:d5=b
goto ad
ei:d5=e
goto ad
ej:al=b
am=i
an=ak
goto s
ek:al=e
am=j
an=ak
goto s
el:al=b
am=i
an=aJ
goto s
em:al=e
am=j
an=aK
goto s
ae:ap=d7
aq=ao
ar=ao
goto t
en:d7=b
goto ae
eo:d7=e
goto ae
ep:ap=b
aq=i
ar=ao
goto t
eq:ap=e
aq=j
ar=ao
goto t
er:ap=b
aq=i
ar=aJ
goto t
es:ap=e
aq=j
ar=aK
goto t
af:at=d9
au=as
av=as
goto u
et:d9=b
goto af
eu:d9=e
goto af
ev:at=b
au=i
av=as
goto u
ew:at=e
au=j
av=as
goto u
ex:at=b
au=i
av=aJ
goto u
ey:at=e
au=j
av=aK
goto u
F:a0=bZ
a1=b0
a2=br
goto E
ag:bZ=eb
b0=0
goto F
ez:eb=b
goto ag
eA:eb=e
goto ag
eB:bZ=b
b0=i
goto F
eC:bZ=e
b0=j
goto F
eD:a0=b
a1=i
a2=aJ
goto E
eE:a0=e
a1=j
a2=aK
goto E
c2:ee=aS
goto c3
c4:ef=aA
goto c5
}
func Fn35118(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,d,ay,W,cr,g,cs,v,ct,be,r,n,aQ,F,az,w int32
var p,s,aR,ac,bf,bg,bh,aS,h,t,aT,i,X,aU,aA,cu int32
var cv,bi,cw,aV,aW,bj,aX,bk,aY,bl,bm,cx,cy,cz,aZ,a0 int32
var bn,bo,bp,bq,br,bs,bt,o,ad,cA,bu,bv,a1,a2,a3,a4 int32
var a5,b,G,f,H,e,I,c,J,aB,K,u,ae,Y,L,N int32
var a6,q,a7,cB,bw,cC,bx,by,bz,cD,cE,cF,bA,cG,bB,cH int32
var bC,bD,bE,cI,cJ,bF,bG,bH,bI,cK,cL,cM,bJ,cN,bK,cO int32
var bL,bM,bN,cP,cQ,bO,bP,bQ,cR,cS,cT,O,x,P,bR,aC int32
var a8,cU,bS,Q,y,R,aD,bT,aE,cV,Z,S,aa,aF,bU,bV int32
var aG,cW,bW,bX,bY,af,aH,aI,ag,aJ,aK,ah,aL,cX,bZ,z int32
var A,aM,T,ai,ab,aN,aj,cY,cZ,b0,a9,ba,c0,c1,b1,b2 int32
var b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,aO,ak int32
var aP,al,bb,bc,am,an,ao,ap,aq,ar,as,at,l,j,B,C int32
var D,U,E,V,c2,ch,bd,ci,c3,au,av,c4,cj,ck,c5,cl int32
var cm,cn,c6,c7,aw,ax,c8,c9,co,cp,cq int32
k=0
d= *_i32(a,uint32(l0)+4)
ay= *_i32(a,uint32(d)+52)
if uint32(ay)<268435456{goto B
}
W=26238512
C:cr= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+20)
cs= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(l0)+12)
ct= *_i32(a,uint32(l0)+8)
if ay&16777216!=0{goto D
}
be=1
E:r=cr
n=cs
aQ=be
F=k
az=k
w=ct
p=int32(uint32(ay)>>16)
s=ay
aR=k
ac=k
j:if aQ==0{goto F
}
if uint32(v)<=uint32(w){b9=w
goto k
}
o=w
G:if uint32(g)<=uint32(n){goto H
}
ad=int32(*_u16(a,uint32(o)))
if 128<=uint32(ad){goto l
}
cA=int32(*_u8(a,uint32(ad+W)))
if cA==0{goto l
}
bu=0
if p&255==bu{z=r
A=n
aM=ad
T=F
ai=s
ab=o
aN=ac
aj=bu
goto e
}
af=r
aH=n
aI=ad
ag=F
aJ=o
aK=p
ah=s
aL=ac
m:cX=int32(*_u8(a,uint32(ah&255)+uint32(_consts[101])))
*_u8(a,uint32(aH))=uint8(cX)
bZ=aH+1
if af==0{goto I
}
*_i32(a,uint32(af))=ag-1
z=af+4
A=bZ
aM=aI
T=ag
ai=ah
ab=aJ
aN=aL
aj=aK
e:cY=int32(*_u8(a,uint32(aM)+uint32(_consts[102])))
if cY==255{a9=z
ba=A
goto n
}
if uint32(g)<=uint32(A){goto J
}
cZ=45
*_u8(a,uint32(A))=uint8(cZ)
b0=A+1
if z==0{goto K
}
*_i32(a,uint32(z))=T-1
a9=z+4
ba=b0
n:r=a9
n=ba
aQ=0
F=T
az=T
w=ab
p=aj
s=ai
aR=ab
ac=aN
goto j
B:W=26238384
goto C
D:be=0
goto E
a:c2=int32(*_u8(a,uint32(l0)+2))
if c2==0{goto o
}
if uint32(C)<uint32(v){goto o
}
if U==0{goto L
}
if D&255!=0{goto M
}
N:au=l
av=j
O:if uint32(g)<=uint32(av){cl=au
cm=av
goto p
}
c4=45
*_u8(a,uint32(av))=uint8(c4)
cj=av+1
if au!=0{goto P
}
aw=0
ax=cj
c:c8= *_i32(a,uint32(d)+52)
co=aw
cp=ax
cq=c8&-268435456|16777216
Q: *_i32(a,uint32(l0)+24)=co
*_i32(a,uint32(l0)+16)=cp
*_i32(a,uint32(l0)+8)=C
*_i32(a,uint32(d)+52)=cq
return
b: *_i32(a,uint32(l1))=15
l=am
j=an
B=ao
C=ap
D=aq
U=ar
E=as
V=at
goto a
q:bb=16777216
bc=0
if uint32(v)<=uint32(al){l=aO
j=ak
B=aP
C=al
D=p
U=bc
E=s
V=bb
goto a
}
if uint32(ak)<uint32(g){l=aO
j=ak
B=aP
C=al
D=p
U=bc
E=s
V=bb
goto a
}
am=aO
an=ak
ao=aP
ap=al
aq=p
ar=bc
as=s
at=bb
goto b
r:aO=cd
ak=ce
aP=cf
al=cg
goto q
s:cd=ca
ce=cb
cf=cc
cg=X+2
goto r
R:l=r
j=n
B=F
C=b9
D=p
U=1
E=s
V=k
goto a
F:bf=v-w
bg=bf>>1
bh=g-n
if bg<bh{goto S
}
aS=bh
T:if aS<=0{cd=r
ce=n
cf=az
cg=w
goto r
}
h=r
t=n
aT=bf-2
i=az
X=w
aU=aS
U:aA=int32(*_u16(a,uint32(X)))
if 127<uint32(aA){goto t
}
cu=int32(*_u8(a,uint32(aA+W)))
if cu!=0{goto V
}
if aA!=43{goto t
}
cv=43
*_u8(a,uint32(t))=uint8(cv)
bi=t+1
if uint32(bi)<uint32(g){goto W
}
if h!=0{goto X
}
bl=i
bm=0
Y:cx=45
*_u8(a,uint32(d)+76)=uint8(cx)
cy=1
*_u8(a,uint32(d)+63)=uint8(cy)
*_i32(a,uint32(l1))=15
aO=bm
ak=bi
aP=bl
al=X+2
goto q
S:aS=bg
goto T
u:r=bt
n=t+1
aQ=1
F=i
az=i
w=X
p=0
goto j
Z: *_i32(a,uint32(h))=i
bt=h+4
goto u
v:bs=2
h=bo
t=bp
aT=aT-bs
i=bq
X=X+bs
aU=br
goto U
w:bn=t+1
if aU<2{ca=a0
cb=bn
cc=aZ
goto s
}
bo=a0
bp=bn
bq=aZ
br=aU-1
goto v
aa: *_i32(a,uint32(h))=i
aZ=i+1
a0=h+4
goto w
t:cz=43
*_u8(a,uint32(t))=uint8(cz)
if h!=0{goto Z
}
bt=0
goto u
V: *_u8(a,uint32(t))=uint8(aA)
if h!=0{goto aa
}
aZ=i
a0=0
goto w
W:cw=45
*_u8(a,uint32(t)+1)=uint8(cw)
if h!=0{goto ab
}
aV=i
aW=0
ac:bj=aT>>1
aX=t+2
bk=g-aX
if bj<bk{goto ad
}
aY=bk
ae:if 0<aY{bo=aW
bp=aX
bq=aV
br=aY
goto v
}
ca=aW
cb=aX
cc=aV
goto s
ab: *_i32(a,uint32(h)+4)=i
*_i32(a,uint32(h))=i
aV=i+1
aW=h+8
goto ac
ad:aY=bj
goto ae
X: *_i32(a,uint32(h))=i
bl=i+1
bm=h+4
goto Y
k:goto R
x:am=b1
an=b2
ao=b8
ap=b7
aq=b3
ar=b4
as=b5
at=b6
goto b
f:G=r
H=n
I=ad
J=F
K=a2
ae=a3
L=s
a6=a4
a7=a5
b=G
f=H
e=I
c=J
aB=K
u=ae
Y=L
N=a6
q=a7
g:switch aB{case 0:goto af
case 1:goto ag
default:}
cM=int32(*_u8(a,uint32(Y&255|int32(uint32(e)>>12))+uint32(_consts[101])))
*_u8(a,uint32(f))=uint8(cM)
bJ=f+1
if uint32(bJ)<uint32(g){goto ah
}
if b!=0{goto ai
}
bO=c
bP=0
aj:bQ=63
cR=int32(*_u8(a,uint32(e&bQ)+uint32(_consts[101])))
*_u8(a,uint32(d)+77)=uint8(cR)
cS=int32(*_u8(a,uint32(int32(uint32(e)>>6)&bQ)+uint32(_consts[101])))
*_u8(a,uint32(d)+76)=uint8(cS)
cT=2
*_u8(a,uint32(d)+63)=uint8(cT)
*_i32(a,uint32(l1))=15
O=bP
x=bJ
P=bO
h:if uint32(N)<uint32(v){goto ak
}
bS=0
l=O
j=x
B=P
C=N
D=bS
U=1
E=bS
V=k
goto a
al:b9=a1
goto k
H:am=r
an=n
ao=F
ap=o
aq=p
ar=1
as=s
at=k
goto b
l:switch p&255{case 0:goto am
case 1:goto an
case 2:goto ao
default:}
a1=o+2
if uint32(a1)<uint32(v){o=a1
goto G
}
goto al
ao:bv=2
a2=bv
a3=o
a4=o+bv
a5=ac
goto f
an:a2=1
a3=o
a4=aR
a5=o+2
goto f
am:a2=0
a3=o+2
a4=aR
a5=ac
goto f
y:G=Q
H=y
I=aE
J=R
K=2
ae=bY
L=aD
a6=q+bT
b=G
f=H
e=I
c=J
aB=K
u=ae
Y=L
N=a6
goto g
z:G=Z
H=S
I=aG
J=aa
K=1
L=aF
a7=bV
b=G
f=H
e=I
c=J
aB=K
Y=L
q=a7
goto g
A:G=O
H=x
I=aC
J=P
K=0
ae=N+2
L=bX
b=G
f=H
e=I
c=J
aB=K
u=ae
Y=L
goto g
i:aF=e<<2&60
if uint32(u)<uint32(v){goto ap
}
bW=1
l=Z
j=S
B=aa
C=u
D=bW
U=bW
E=aF
V=k
goto a
aq: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=c
Z=b+8
S=bx
aa=c+1
goto i
d:aD=e<<4&48
if uint32(q)<uint32(v){goto ar
}
l=Q
j=y
B=R
C=q
D=2
U=1
E=aD
V=k
goto a
as: *_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=c
Q=b+12
y=bC
R=c+1
goto d
ag:cF=int32(*_u8(a,uint32(Y&255|int32(uint32(e)>>14))+uint32(_consts[101])))
*_u8(a,uint32(f))=uint8(cF)
bA=f+1
if uint32(bA)<uint32(g){goto at
}
if b!=0{goto au
}
bF=c
bG=0
av:bH=2
bI=63
cK=int32(*_u8(a,uint32(int32(uint32(e)>>(uint(bH)%32))&bI)+uint32(_consts[101])))
*_u8(a,uint32(d)+77)=uint8(cK)
cL=int32(*_u8(a,uint32(int32(uint32(e)>>8)&bI)+uint32(_consts[101])))
*_u8(a,uint32(d)+76)=uint8(cL)
*_u8(a,uint32(d)+63)=uint8(bH)
*_i32(a,uint32(l1))=15
Q=bG
y=bA
R=bF
goto d
af:cB=int32(*_u8(a,uint32(int32(uint32(e)>>10))+uint32(_consts[101])))
*_u8(a,uint32(f))=uint8(cB)
bw=f+1
if uint32(bw)<uint32(g){goto aw
}
if b!=0{goto ax
}
by=c
bz=0
ay:cD=int32(*_u8(a,uint32(int32(uint32(e)>>4)&63)+uint32(_consts[101])))
*_u8(a,uint32(d)+76)=uint8(cD)
cE=1
*_u8(a,uint32(d)+63)=uint8(cE)
*_i32(a,uint32(l1))=15
Z=bz
S=bw
aa=by
goto i
aw:cC=int32(*_u8(a,uint32(int32(uint32(e)>>4)&63)+uint32(_consts[101])))
*_u8(a,uint32(f)+1)=uint8(cC)
bx=f+2
if b!=0{goto aq
}
Z=0
S=bx
aa=c
goto i
ax: *_i32(a,uint32(b))=c
by=c+1
bz=b+4
goto ay
at:cG=int32(*_u8(a,uint32(int32(uint32(e)>>8)&63)+uint32(_consts[101])))
*_u8(a,uint32(f)+1)=uint8(cG)
bB=f+2
if uint32(bB)<uint32(g){goto az
}
if b!=0{goto aA
}
bD=c
bE=0
aB:cI=int32(*_u8(a,uint32(int32(uint32(e)>>2)&63)+uint32(_consts[101])))
*_u8(a,uint32(d)+76)=uint8(cI)
cJ=1
*_u8(a,uint32(d)+63)=uint8(cJ)
*_i32(a,uint32(l1))=15
Q=bE
y=bB
R=bD
goto d
az:cH=int32(*_u8(a,uint32(int32(uint32(e)>>2)&63)+uint32(_consts[101])))
*_u8(a,uint32(f)+2)=uint8(cH)
bC=f+3
if b!=0{goto as
}
Q=0
y=bC
R=c
goto d
aA: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=c
bD=c+1
bE=b+8
goto aB
au: *_i32(a,uint32(b))=c
bF=c+1
bG=b+4
goto av
aC: *_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=c
O=b+12
x=bL
P=c+1
goto h
ah:cN=int32(*_u8(a,uint32(int32(uint32(e)>>6)&63)+uint32(_consts[101])))
*_u8(a,uint32(f)+1)=uint8(cN)
bK=f+2
if uint32(bK)<uint32(g){goto aD
}
if b!=0{goto aE
}
bM=c
bN=0
aF:cP=int32(*_u8(a,uint32(e&63)+uint32(_consts[101])))
*_u8(a,uint32(d)+76)=uint8(cP)
cQ=1
*_u8(a,uint32(d)+63)=uint8(cQ)
*_i32(a,uint32(l1))=15
O=bN
x=bK
P=bM
goto h
aD:cO=int32(*_u8(a,uint32(e&63)+uint32(_consts[101])))
*_u8(a,uint32(f)+2)=uint8(cO)
bL=f+3
if b!=0{goto aC
}
O=0
x=bL
P=c
goto h
aE: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=c
bM=c+1
bN=b+8
goto aF
ai: *_i32(a,uint32(b))=c
bO=c+1
bP=b+4
goto aj
ak:if uint32(g)<=uint32(x){goto aG
}
aC=int32(*_u16(a,uint32(N)))
if 128<=uint32(aC){bX=Y
goto A
}
a8=0
cU=int32(*_u8(a,uint32(aC+W)))
if cU!=0{z=O
A=x
aM=aC
T=P
ai=a8
ab=N
aN=q
aj=a8
goto e
}
bX=a8
goto A
aG:bR=0
b1=O
b2=x
b3=bR
b4=1
b5=bR
b6=k
b7=N
b8=P
goto x
ar:if uint32(g)<=uint32(y){goto aH
}
bT=2
aE=int32(*_u16(a,uint32(q)))
if 128<=uint32(aE){bY=u
goto y
}
cV=int32(*_u8(a,uint32(aE+W)))
if cV!=0{af=Q
aH=y
aI=aE
ag=R
aJ=q
aK=bT
ah=aD
aL=q
goto m
}
bY=q
goto y
aH:am=Q
an=y
ao=R
ap=q
aq=2
ar=1
as=aD
at=k
goto b
ap:if uint32(g)<=uint32(S){goto aI
}
bV=u+2
aG=int32(*_u16(a,uint32(u)))
if 128<=uint32(aG){goto z
}
cW=int32(*_u8(a,uint32(aG+W)))
if cW!=0{af=Z
aH=S
aI=aG
ag=aa
aJ=u
aK=1
ah=aF
aL=bV
goto m
}
goto z
aI:bU=1
am=Z
an=S
ao=aa
ap=u
aq=bU
ar=bU
as=aF
at=k
goto b
I:z=0
A=bZ
aM=aI
T=ag
ai=ah
ab=aJ
aN=aL
aj=aK
goto e
J:c0=1
*_u8(a,uint32(d)+63)=uint8(c0)
c1=45
*_u8(a,uint32(d)+76)=uint8(c1)
b1=z
b2=A
b3=aj
b4=0
b5=ai
b6=16777216
b7=ab
b8=T
goto x
K:a9=0
ba=b0
goto n
o:c9= *_i32(a,uint32(d)+52)
co=l
cp=j
cq=c9&-268435456|(V|E&255|base.I32_extend8_s(D)<<16)
goto Q
L:aw=l
ax=j
goto c
p:cn=int32(*_i8(a,uint32(d)+63))
c6=cn+1
*_u8(a,uint32(d)+63)=uint8(c6)
c7=45
*_u8(a,uint32(cn+d+76))=uint8(c7)
*_i32(a,uint32(l1))=15
aw=cl
ax=cm
goto c
P: *_i32(a,uint32(au))=B-1
aw=au+4
ax=cj
goto c
aJ:ck=0
if uint32(g)<=uint32(bd){cl=ck
cm=bd
goto p
}
c5=45
*_u8(a,uint32(j)+1)=uint8(c5)
aw=ck
ax=j+2
goto c
M:ch=int32(*_u8(a,uint32(E&255)+uint32(_consts[101])))
if!(uint32(j)<uint32(g)){ci=int32(*_i8(a,uint32(d)+63))
c3=ci+1
*_u8(a,uint32(d)+63)=uint8(c3)
*_u8(a,uint32(ci+d+76))=uint8(ch)
*_i32(a,uint32(l1))=15
goto N
}
*_u8(a,uint32(j))=uint8(ch)
bd=j+1
if l==0{goto aJ
}
*_i32(a,uint32(l))=B-1
au=l+4
av=bd
goto O
}
func Fn35166(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bH,b,bI,bJ,q,r,ao,ap,aq,ar,s,t,u,j,as,P int32
var g,bK,at,bL,au,bM,bN,bO,bP,c,bQ,bR,bS,bT,bU,bV int32
var bW,bX,av,aw,bY,bZ,b0,b1,ax,ay,Q,b2,b3,b4,az,v int32
var aA,k,b5,b6,aB,b7,w,R,l,b8,aC,b9,aD,ca,aE,cb int32
var aF,S,aG,x,aH,aI,cc,cd,ce,aJ,aK,cf,cg,ch,ci,cj int32
var ck,aL,y,z,aM,aN,T,U,cl,aO,V,W,aP,aQ,aR,aS int32
var cm,aT,aU,cn,co,aV,cp,cq,cr,aW,d,cs,aX,ct,cu,X int32
var aY,A,B,Y,aZ,C,a0,cv,cw,a1,cx,cy,a2,cz,cA,cB int32
var cC,a3,cD,cE,a4,h,cF,n,D,a5,a6,cG,a7,cH,a8,a9 int32
var ba,cI,cJ,cK,E,Z,aa,ab,e,cL,bb,bc,bd,be,bf,bg int32
var bh,bi,cM,bj,bk,F,ac,bl,cN,ad,ae,bm,G,H,bn,i int32
var o,cO,cP,cQ,bo,f,bp,p,I,af,bq,br,cR,cS,cT,cU int32
var J,bs,bt,ag,K,ah,bu,bv,cV,cW,ai,aj,cX,bw,L,cY int32
var bx,ak,al,by,am,cZ,c0,c1,c2,c3,bz,c4,bA,N,bB,c5 int32
var bC,c6,c7,an,bD,c8,c9,da,bE,bF,bG int32
var db,dc,dd,de,O int64
_=c6
bH=m.G0
b=bH-160
m.G0=b
bI=int32(*_u8(a,uint32(l2)))
switch bI-4{case 0:goto q
case 1:goto r
default:}
g: *_i32(a,uint32(l3))=13
a:m.G0=b+160
return
e:as=int32(uint32(s)>>8)
if as!=0{goto s
}
t:P=s&255
if 14<uint32(P){goto h
}
g=l0+28
if int32(1)<<(uint(P)%32)&4879!=0{goto u
}
if P!=14{goto h
}
bK= *(*int32)(unsafe.Add(a,_consts[103]))
*_i32(a,uint32(b)+56)=bK
db= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(b)+48)=db
dc= *(*int64)(unsafe.Add(a,_consts[105]))
*_i64(a,uint32(b)+40)=dc
dd= *(*int64)(unsafe.Add(a,_consts[106]))
*_i64(a,uint32(b)+32)=dd
at= *_i32(a,uint32(l0)+224)
if at==0{goto v
}
bL= *_i32(a,uint32(l1)+4)
if bL!=1{goto w
}
au=l2+t
bM= *_i32(a,uint32(l0)+12)
bN=Fn37990(m,au,bM+4)
a=m.M
if bN==0{goto x
}
*_i64(a,uint32(b)+32)=8589934620
*_i32(a,uint32(b)+52)=au
bO=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(b)+40)=uint8(bO)
bP=int32(*_u16(a,uint32(l1)+10))
*_u16(a,uint32(b)+42)=uint16(bP)
de= *_i64(a,uint32(l1)+12)
*_i64(a,uint32(b)+44)=de
c=Fn35027(m,b+32,l3)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto c
}
bR= *_i32(a,uint32(l3))
if 0<bR{goto a
}
bS= *_i32(a,uint32(c)+12)
bT=int32(*_u8(a,uint32(bS)+69))
if bT==2{goto y
}
z:Fn35030(m,c)
a=m.M
bV=m.ExcPending
if bV!=0{goto c
}
*_i32(a,uint32(l3))=13
goto a
q:ar= *_i32(a,uint32(l2)+24)
*_u8(a,uint32(l0)+200)=uint8(ar)
s=ar
t=32
u=1
j=l0+200
goto e
A:r= *_i32(a,uint32(l2)+24)
*_u8(a,uint32(l0)+200)=uint8(r)
ao=l0+200
ap=q<<2&252
aq=base.B2i32(q&64==0)
if q&64==0{s=r
t=ap
u=aq
j=ao
goto e
}
if r&255!=0{s=r
t=ap
u=aq
j=ao
goto e
}
*_i32(a,uint32(l3))=13
goto a
r:bJ=int32(*_u8(a,uint32(l2)+1))
if uint32(bJ)<3{goto g
}
q= *_i32(a,uint32(l2)+32)
if q&65408==0{goto A
}
goto g
s: *_i32(a,uint32(l0)+224)=l2+as
goto t
b:c8=int32(*_u8(a,uint32(l0)+202))
if c8!=0{goto B
}
C:da=int32(*_u8(a,uint32(j)))
bF=da
D:bG=bF&255
if base.B2i32(bG!=219)&base.B2i32(bG!=12)!=0{goto a
}
*_i32(a,uint32(l0)+208)=0
goto a
u:ce=int32(*_u8(a,uint32(l1)+8))
if ce!=0{goto a
}
aJ= *_i32(a,uint32(l2)+4)
*_u8(a,uint32(l0)+28)=uint8(aJ)
aK=l2+t
*_i32(a,uint32(l0)+36)=aK
cf= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l0)+32)=cf
cg= *_i32(a,uint32(l2)+28)
*_i32(a,uint32(l0)+196)=cg
ch= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l0)+44)=l2+ch
ci= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l0)+52)=l2+ci
cj= *_i32(a,uint32(l2)+20)
*_i32(a,uint32(l0)+188)=l2+cj
*_i32(a,uint32(l0)+48)=aK+aJ<<10
ck=20
*_u16(a,uint32(b)+12)=uint16(ck)
aL= *_i32(a,uint32(l0)+8)
y=b+12
if y==0{goto f
}
if aL==0{goto i
}
z= *_i32(a,uint32(aL)+4)
if z==0{goto i
}
aM=int32(*_u16(a,uint32(y)))
aN=0
T=z+4
if T==aN{V=aN
goto j
}
U=int32(*_u16(a,uint32(T)))
cl=int32(*_u8(a,uint32(T)+4))
if cl==0{V=U
goto j
}
aO=8
V=U<<(uint(aO)%32)|int32(uint32(U&65280)>>(uint(aO)%32))
j:W=V&65535
if uint32(W)<uint32(aM){goto E
}
aP=aM
F:aQ=z+6
aR=b+14
aS=aP-2
if aS!=0{goto G
}
H:cm=int32(*_u8(a,uint32(z)+8))
if cm==0{goto f
}
aT=int32(*_u16(a,uint32(aQ)))
aU=8
cn=aT<<(uint(aU)%32)|int32(uint32(aT)>>(uint(aU)%32))
*_u16(a,uint32(aR))=uint16(cn)
f:aV=int32(*_u8(a,uint32(b)+24))
if uint32(aV)<=6{goto I
}
J:cq= *_i32(a,uint32(l0)+12)
cr=int32(*_u8(a,uint32(cq)+79))
aW=3
d=cr&aW
*_u8(a,uint32(l0)+201)=uint8(d)
cs=int32(*_u8(a,uint32(l2)+1))
if uint32(cs)<uint32(aW){h=d
goto d
}
if 2<=uint32(d){h=d
goto d
}
aX=int32(*_u8(a,uint32(l2)+2))
ct=int32(*_u8(a,uint32(g)))
if ct==1{goto K
}
if uint32(aX&255)<=214{h=d
goto d
}
cA=1
*_u8(a,uint32(l0)+202)=uint8(cA)
cB= *_i32(a,uint32(l0)+188)
if u!=0{goto L
}
a3=0
M: *_i32(a,uint32(l0)+56)=a3+cB
cD=int32(*_u8(a,uint32(l2)+2))
cE=cD<<8|255
*_u16(a,uint32(l0)+204)=uint16(cE)
h=d
d:cF= *_i32(a,uint32(l0)+36)
n=0
D=cF
a5= -1
N:a6=base.I32_rotl(int32(-2),int32(uint32(n)>>2))
cG= *_i32(a,uint32(D+4))
if cG==n-2147483647{goto O
}
a7=a6
P:cH= *_i32(a,uint32(D))
if cH==n- -2147483648{goto Q
}
a8=a6
R:a9=a7&(a8&a5)
ba=n+2
if ba!=128{n=ba
D=D+8
a5=a9
goto N
}
*_i32(a,uint32(l0)+208)=a9
if u!=0{goto b
}
cI= *_i32(a,uint32(l2)+16)
cJ= *_i32(a,uint32(l2)+20)
cK= *_i32(a,uint32(l0)+196)
if h&1!=0{goto S
}
E=64
T:Z=E<<1
aa= *_i32(a,uint32(l2)+36)
ab=cK+(Z+aa<<2)
e=Fn34278(m,ab)
a=m.M
cL=m.ExcPending
if cL!=0{goto c
}
*_i32(a,uint32(l0)+212)=e
if e==0{goto U
}
if ab!=0{goto V
}
W:bb= *_i32(a,uint32(l0)+52)
if Z!=0{goto X
}
Y:bc=1
bd=int32(uint32(E)>>(uint(bc)%32))
be=E<<(uint(bc)%32)
bf=e+be
bg=2
bh=int32(uint32(cJ-cI)>>(uint(bg)%32))-bd
bi=bh<<(uint(bg)%32)
if bi!=0{goto Z
}
aa: *_i32(a,uint32(l0)+188)=bf+aa<<2
*_i32(a,uint32(l0)+52)=e
cM=int32(*_u16(a,uint32(l0)+204))
bj=int32(uint32(cM+1)>>6)
if bj!=0{goto ab
}
ac:i=b+32
base.MemoryFill(m,i,int32(255),int32(128))
o= *_i32(a,uint32(l0)+36)
cO=m.G0
cP=m.G4
if cO-cP<65536{goto ad
}
cQ=m.G0
bo=32
m.G0=cQ-bo
f=b+bo
bp=0
*_u8(a,uint32(f))=uint8(bp)
p= -1
I=o+bp
ae:af= *_i32(a,uint32(I))
bq=int32(uint32(af)>>24)&127
br=i+bq
cR=int32(*_u8(a,uint32(br)))
if cR==255{goto af
}
ag:if 0<=af{goto ah
}
if uint32(af&14680064)<6291456{goto k
}
ai:if p==254{goto aj
}
p=p+1
I=I+4
goto ae
h: *_i32(a,uint32(l3))=13
goto a
v: *_i32(a,uint32(l3))=13
goto a
w: *_i32(a,uint32(l3))=14
goto a
x: *_i32(a,uint32(l3))=13
goto a
c:return
ak:bW=int32(*_u8(a,uint32(l1)+8))
if bW!=0{goto al
}
base.MemoryCopy(m,g,c+28,int32(184))
*_i32(a,uint32(l0)+224)=at
*_i32(a,uint32(l0)+220)=c
av=0
*_i32(a,uint32(l0)+192)=av
*_i32(a,uint32(l0)+40)=av
*_i64(a,uint32(l0)+212)=0
aw= *_i32(a,uint32(l0)+12)
bY=int32(*_u8(a,uint32(aw)+69))
switch bY-1{case 0:goto l
case 1:goto am
default:goto b
}
y:bU= *_i32(a,uint32(c)+220)
if bU==0{goto ak
}
goto z
al:Fn35030(m,c)
a=m.M
bX=m.ExcPending
if bX!=0{goto c
}
goto a
l:b0=int32(*_u8(a,uint32(c)+200))
if b0==12{goto an
}
Q= *_i32(a,uint32(c)+12)
b2=int32(*_u8(a,uint32(Q)+69))
if b2!=2{goto b
}
b3=int32(*_u8(a,uint32(Q)+70))
if b3!=1{goto b
}
b4=int32(*_u8(a,uint32(Q)+71))
if b4!=2{goto b
}
az=int32(*_i8(a,uint32(g)))
if az<0{goto b
}
v=az&255
aA=v+1
k=Fn34278(m,aA<<10)
a=m.M
b5=m.ExcPending
if b5!=0{goto c
}
if k==0{goto ao
}
aB=v<<10
if aB!=0{goto ap
}
aq:w=v<<24
R=0
ar:l=R+k
b8= *_i32(a,uint32(l))
if b8<0{goto as
}
at:aC=l+4
b9= *_i32(a,uint32(aC))
if b9<0{goto au
}
av:aD=l+8
ca= *_i32(a,uint32(aD))
if ca<0{goto aw
}
ax:aE=l+12
cb= *_i32(a,uint32(aE))
if cb<0{goto ay
}
az:aF=R+16
if aF!=1024{R=aF
goto ar
}
S=v<<10
aG=256
aA:x=S+k
O= -9191846837308358656
*_i64(a,uint32(x))=O
*_i64(a,uint32(x+24))=O
*_i64(a,uint32(x+16))=O
aH=8
*_i64(a,uint32(x+aH))=O
aI=aG-aH
if aI!=0{S=S+32
aG=aI
goto aA
}
cc=1
*_u8(a,uint32(l0)+30)=uint8(cc)
*_u8(a,uint32(l0)+28)=uint8(aA)
*_i32(a,uint32(l0)+36)=k
aB:cd=219
*_u8(a,uint32(j))=uint8(cd)
goto b
am:bZ=int32(*_i8(a,uint32(aw)+70))
if bZ<2{goto b
}
goto l
an:b1= *_i32(a,uint32(l0)+36)
ax= *_i32(a,uint32(b1)+56)
if ax&-2131755008!= -2139095040{goto b
}
ay=int32(uint32(ax)>>24)&127
if ay==0{goto b
}
*_u8(a,uint32(l0)+29)=uint8(ay)
goto aB
ao:Fn35030(m,c)
a=m.M
b6=m.ExcPending
if b6!=0{goto c
}
*_i32(a,uint32(l3))=7
goto a
ap:b7= *_i32(a,uint32(l0)+36)
base.MemoryCopy(m,k,b7,aB)
goto aq
as: *_i32(a,uint32(l))=w
goto at
au: *_i32(a,uint32(aC))=w
goto av
aw: *_i32(a,uint32(aD))=w
goto ax
ay: *_i32(a,uint32(aE))=w
goto az
i:co=0
*_u16(a,uint32(y))=uint16(co)
goto f
E: *_u16(a,uint32(y))=uint16(W)
aP=W
goto F
G:base.MemoryCopy(m,aR,aQ,aS)
goto H
m:a4=3
*_u8(a,uint32(l0)+201)=uint8(a4)
h=a4
goto d
I:if aV!=6{goto m
}
cp=int32(*_u8(a,uint32(b)+25))
if cp==0{goto m
}
goto J
K:if uint32(aX&255)<=14{h=d
goto d
}
cu=1
*_u8(a,uint32(l0)+202)=uint8(cu)
X= *_i32(a,uint32(l0)+52)
aY=0
A=l0+62
B=aY
Y=aY
aC:aZ=2
C=1
a0=X+int32(uint32(Y)>>3)&536870910
cv=int32(*_u16(a,uint32(a0)))
cw=int32(*_u16(a,uint32(X+B&56<<(uint(C)%32)+cv<<(uint(C)%32))))
*_u16(a,uint32(A-aZ))=uint16(cw)
a1=4
cx=int32(*_u16(a,uint32(a0)))
cy=int32(*_u16(a,uint32(X+(B+a1)&60<<(uint(C)%32)+cx<<(uint(C)%32))))
*_u16(a,uint32(A))=uint16(cy)
a2=B+8
if a2!=256{A=A+a1
B=a2
Y=Y+aZ
goto aC
}
cz=4095
*_u16(a,uint32(l0)+204)=uint16(cz)
h=d
goto d
L:cC= *_i32(a,uint32(l0)+196)
a3=cC
goto M
O:a7= -1
goto P
Q:a8= -1
goto R
S:E=1088
goto T
U: *_i32(a,uint32(l3))=7
goto b
V:base.MemoryFill(m,e,int32(0),ab)
goto W
X:base.MemoryCopy(m,e,bb,Z)
goto Y
Z:base.MemoryCopy(m,bf+(aa-bh)<<2,be+bb,bi)
goto aa
ab:bk=0
F=bk
ac=bk
aD:bl=int32(*_u16(a,uint32(e+F<<1)))
if bl!=bd{goto aE
}
aF:if F!=int32(uint32(bj-1)>>4){F=F+1
ac=ac+32
goto aD
}
goto ac
aE:cN= *_i32(a,uint32(l0)+56)
ad=cN+ac
ae= -256
aG:bm=int32(*_u16(a,uint32(ad)))
if bm!=0{goto aH
}
aI:bn=ae+16
if bn!=0{ad=ad+2
ae=bn
goto aG
}
goto aF
aH:G=e+bl<<2+ae
H=int32(uint32(bm)>>4)
*_i32(a,uint32(G+268))=H+3
*_i32(a,uint32(G+264))=H+2
*_i32(a,uint32(G+260))=H+1
*_i32(a,uint32(G+256))=H
goto aI
aJ:bA=int32(*_u8(a,uint32(l0)+28))
if bA==0{goto b
}
N=0
bB=bA
aK:c5=int32(*_i8(a,uint32(b+32+N)))
if 64<=c5{goto aL
}
an=bB
aM:bD=N+1
if uint32(bD)<uint32(an&255){N=bD
bB=an
goto aK
}
goto b
ad:base.Wasm_trap_unreachable()
for{}
n:c4=m.G0
m.G0=c4+32
goto aJ
aN:cU=int32(*_u8(a,uint32(f)))
J=p+1
bs=cU|int32(uint32(J)>>2)&1073741816
*_u8(a,uint32(f))=uint8(bs)
bt=255
if uint32(J)<=254{goto aO
}
bw=bs
L=bt
aP:cY=bw|int32(uint32(L)>>5)
*_u8(a,uint32(f))=uint8(cY)
if J<=L{goto aQ
}
aR:goto n
af:Fn35167(m,o,i,bq)
a=m.M
goto ag
k:goto aN
ah:cS=int32(*_i8(a,uint32(br)))
if cS<0{goto ai
}
goto k
aj:cT=192
*_u8(a,uint32(f))=uint8(cT)
goto n
aO:ag=o+1020
K=bt
aS:ah= *_i32(a,uint32(ag))
bu=int32(uint32(ah)>>24)&127
bv=i+bu
cV=int32(*_u8(a,uint32(bv)))
if cV==255{goto aT
}
aU:if 0<=ah{goto aV
}
if uint32(ah&14680064)<6291456{aj=K
goto o
}
aW:ai=K-1
if uint32(J)<uint32(ai){ag=ag-4
K=ai
goto aS
}
aj=ai
o:cX=int32(*_u8(a,uint32(f)))
bw=cX
L=aj
goto aP
aT:Fn35167(m,o,i,bu)
a=m.M
goto aU
aV:cW=int32(*_i8(a,uint32(bv)))
if cW<0{goto aW
}
aj=K
goto o
aQ:bx=L-p
ak=I
aX:al= *_i32(a,uint32(ak))
by=int32(uint32(al)>>24)&127
am=i+by
cZ=int32(*_u8(a,uint32(am)))
if cZ==255{goto aY
}
aZ:if 0<=al{goto p
}
c0=int32(*_u8(a,uint32(am)))
c1=c0|64
*_u8(a,uint32(am))=uint8(c1)
if al&12582912!=0{goto p
}
c2=int32(*_u8(a,uint32(f)))
c3=c2|64
*_u8(a,uint32(f))=uint8(c3)
p:bz=bx-1
if bz!=0{bx=bz
ak=ak+4
goto aX
}
goto aR
aY:Fn35167(m,o,i,by)
a=m.M
goto aZ
aL:bC=0
c6=Fn35168(m,g,b+32,N,bC,bC,g)
a=m.M
c7=int32(*_u8(a,uint32(g)))
an=c7
goto aM
a0:bE=int32(*_u8(a,uint32(j)))
if bE!=1{bF=bE
goto D
}
*_i32(a,uint32(l0)+20)=26243232
goto a
B:c9=int32(*_u8(a,uint32(g)))
if c9!=1{goto a0
}
*_i32(a,uint32(l0)+20)=26243160
goto C
}
func Fn36232(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var bE,bF,v,bG,b,aA,T,U,aB,bH,aC,aD,bI,bJ,D,aE int32
var aF,aG,aH,bK,V,aI,w,aJ,aK,aL,aM,aN,bL,aO,bM,bN int32
var aP,aQ,bO,l,bP,bQ,bR,W,aR,X,aS,aT,aU,bS,g,aV int32
var bT,bU,bV,aW,Y,aX,aY,bW,aZ,bX,Z,a0,aa,a1,a2,bY int32
var j,q,bZ,E,b0,b1,b2,a3,b3,ab,b4,ac,k,b5,b6,b7 int32
var ad,b8,r,a4,x,F,ae,b9,ca,cb,cc,G,y,af,ag,cd int32
var ce,cf,cg,ah,d,c,ai,ch,ci,cj,ck,H,cl,cm,aj,a5 int32
var I,cn,co,a6,J,cp,z,ak,cq,cr,cs,ct,cu,a7,a8,K int32
var cv,al,cw,a9,cx,cy,cz,s,am,cA,cB,cC,cD,cE,A,ba int32
var cF,cG,cH,cI,L,cJ,cK,cL,cM,N,cN,cO,cP,cQ,t,bb int32
var cR,O,cS,cT,cU,cV,bc,an,P,bd,cW,cX,cY,cZ,c0,ao int32
var c1,be,c2,c3,c4,c5,c6,ap,bf,aq,c7,B,bg,c8,c9,da int32
var bh,db,dc,bi,n,bj,bk,dd,Q,ar,de,df,u,dg,bl,bm int32
var dh,C,R,di,dj,dk,dl,dm,S,as,dn,do,at,dp,e,bn int32
var dq,dr,ds,bo,au,o,p,bp,h,bq,dt,br,du,dv,dw,av int32
var bs,aw,bt,bu,bv,dx,i,bw,dy,dz,dA,bx,ax,by,bz,dB int32
var bA,dC,ay,bB,az,bC,bD,dD,f int32
var dE,dF int64
bE=m.G0
bF=m.G4
if bE-bF<65536{goto u
}
if uint32(l3)<uint32(l4){goto v
}
v=l2
w:bG=m.G0
b=bG-80
m.G0=b
aA=0
*_i32(a,uint32(l6)+24)=aA
T= *_i32(a,uint32(l0)+388)
if T==aA{goto i
}
U= *_i32(a,uint32(T)+12)
if U==0{goto i
}
aB= *_i32(a,uint32(l6)+32)
if U<=aB{goto x
}
aC=U<<6
aD= *_i32(a,uint32(l6)+28)
if aD!=0{goto y
}
bJ=Fn38022(m,aC)
a=m.M
D=bJ
z:if D==0{goto A
}
*_i32(a,uint32(l6)+28)=D
aE= *_i32(a,uint32(T)+12)
*_i32(a,uint32(l6)+32)=aE
aF=D
aG=aE
B:aH=aG<<6
if aH==0{goto i
}
base.MemoryFill(m,aF,int32(0),aH)
i:if l5==0{goto l
}
bK= *_i32(a,uint32(l0)+28)
V=bK+1
*_i32(a,uint32(l5)+4)=V
aI=10
if V<=aI{goto C
}
w=V
D:aJ= *_i32(a,uint32(l5))
if aJ==0{goto E
}
if w<=aJ{l=0
goto g
}
bL= *_i32(a,uint32(l5)+8)
aO=w<<2
bM=Fn38025(m,bL,aO)
a=m.M
*_i32(a,uint32(l5)+8)=bM
bN= *_i32(a,uint32(l5)+12)
aP=Fn38025(m,bN,aO)
a=m.M
*_i32(a,uint32(l5)+12)=aP
aQ= -5
if aP==0{l=aQ
goto g
}
bO= *_i32(a,uint32(l5)+8)
if bO==0{l=aQ
goto g
}
F: *_i32(a,uint32(l5))=w
l=0
g:if l!=0{f=l
goto c
}
bP= *_i32(a,uint32(l5)+4)
if 0<bP{goto G
}
H:g= *_i32(a,uint32(l5)+16)
if g==0{goto l
}
aV=0
bT=m.G0
bU=m.G4
if bT-bU<65536{goto I
}
bV=m.G0
m.G0=bV-32
aW= *_i32(a,uint32(g)+16)
if 0<aW{goto J
}
K:aa= *_i32(a,uint32(g)+20)
a1= *_i32(a,uint32(g)+12)
if a1<=0{goto m
}
a2=a1<<2
if a2==0{goto m
}
base.MemoryFill(m,aa,int32(0),a2)
m: *_i32(a,uint32(g)+8)= -1
*_i32(a,uint32(g)+16)=0
*_i64(a,uint32(g))= -1
if aa!=0{goto L
}
M:Fn38023(m,g)
a=m.M
bY=m.G0
m.G0=bY+32
*_i32(a,uint32(l5)+16)=0
l:j= -1
if uint32(l2)<uint32(l3){f=j
goto c
}
if uint32(l3)<uint32(l1){f=j
goto c
}
if uint32(l2)<=uint32(l1){goto n
}
q= *_i32(a,uint32(l0)+96)
if q==0{goto n
}
if q&64!=0{goto N
}
if q&16!=0{goto O
}
if q&128!=0{r=l2
goto j
}
if q&256!=0{goto P
}
if uint32(l4)<=uint32(l3){d=l3
c=l4
goto d
}
if q&32768!=0{goto o
}
d=l3
c=l4
d:ai=0
*_i32(a,uint32(b)+20)=ai
*_i32(a,uint32(b)+40)=l3
*_i32(a,uint32(b)+32)=l5
*_i32(a,uint32(b)+72)=ai
*_i32(a,uint32(b)+56)=ai
*_i32(a,uint32(b)+64)= -1
*_i32(a,uint32(b)+76)=l3
ch= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+28)=ch
*_i32(a,uint32(b)+60)=l6
ci= *_i32(a,uint32(l6))
*_i32(a,uint32(b)+44)=ci
dF= *_i64(a,uint32(l6)+4)
*_i64(a,uint32(b)+48)=dF
cj= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=cj<<1+2
if uint32(l3)<uint32(l4){goto Q
}
if uint32(c)<uint32(l1){e=l1
goto b
}
if uint32(l3)<uint32(l2){goto R
}
ao=l3
S:c1= *_i32(a,uint32(l0)+88)
if c1!=0{goto T
}
U:S=d
V:as=Fn36227(m,l0,l1,l2,ao,S,b+20)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if as!= -1{goto W
}
do= *_i32(a,uint32(l0)+68)
at=Fn36242(m,do,l1,S)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
if at==0{e=l1
goto b
}
if uint32(c)<=uint32(at){S=at
goto V
}
e=l1
b:bn= -1
dq=int32(*_u8(a,uint32(l0)+72))
if dq&16==0{h=bn
goto e
}
dr= *_i32(a,uint32(b)+64)
if dr<0{h=bn
goto e
}
ds= *_i32(a,uint32(b)+68)
o=ds
p=e
f:bp= *_i32(a,uint32(b)+20)
if bp!=0{goto X
}
Y:f=o-p
c:m.G0=b+80
return f
u:base.Wasm_trap_unreachable()
for{}
v:v=l4
goto w
x:bH= *_i32(a,uint32(l6)+28)
aF=bH
aG=aB
goto B
y:bI=Fn38025(m,aD,aC)
a=m.M
D=bI
goto z
A:f= -5
goto c
C:w=aI
goto D
E:aK=w<<2
aL=Fn38022(m,aK)
a=m.M
*_i32(a,uint32(l5)+8)=aL
aM=Fn38022(m,aK)
a=m.M
*_i32(a,uint32(l5)+12)=aM
aN= -5
if aL==0{l=aN
goto g
}
if aM!=0{goto F
}
l=aN
goto g
G:bQ= *_i32(a,uint32(l5)+8)
bR= *_i32(a,uint32(l5)+12)
W=bR
aR=0
X=bQ
Z:aS= -1
*_i32(a,uint32(W))=aS
*_i32(a,uint32(X))=aS
aT=4
aU=aR+1
bS= *_i32(a,uint32(l5)+4)
if aU<bS{W=W+aT
aR=aU
X=X+aT
goto Z
}
goto H
I:base.Wasm_trap_unreachable()
for{}
J:Y=aV
aX=aV
aY=aW
aa:bW= *_i32(a,uint32(g)+20)
aZ= *_i32(a,uint32(bW+Y))
if aZ!=0{goto ab
}
Z=aY
ac:a0=aX+1
if a0<Z{Y=Y+4
aX=a0
aY=Z
goto aa
}
goto K
ab:Fn36221(m,aZ)
a=m.M
bX= *_i32(a,uint32(g)+16)
Z=bX
goto ac
L:Fn38023(m,aa)
a=m.M
goto M
e:bq= *_i32(a,uint32(b)+20)
if bq!=0{goto ad
}
ae:if l5==0{f=h
goto c
}
dt= *_i32(a,uint32(l0)+72)
if dt&32==0{f=h
goto c
}
br=0
du= *_i32(a,uint32(l5)+4)
if br<du{goto af
}
ag:i= *_i32(a,uint32(l5)+16)
if i!=0{goto ah
}
ai:f=h
goto c
p:if au<0{h=au
goto e
}
o=bo
p=l1
goto f
aj:if am<0{h=am
goto e
}
o=s
p=l1
goto f
o:d=l3
c=l3+1
goto d
j:a4=l2-l1
x= *_i32(a,uint32(l0)+100)
if uint32(a4)<uint32(x){f=j
goto c
}
F= *_i32(a,uint32(l0)+104)
if uint32(l3)<uint32(l4){goto ak
}
if uint32(F)<uint32(r-l4){goto al
}
ag=l4
am:if uint32(l2-l3)<uint32(x){goto an
}
ah=l3
ao:if uint32(ag)<=uint32(ah){d=ah
c=ag
goto d
}
f=j
goto c
ap:if uint32(l1)<uint32(l4){f=j
goto c
}
d=l1
c=l1
goto d
n:if l2!=l1{d=l3
c=l4
goto d
}
b4= *_i32(a,uint32(l0)+92)
if b4!=0{f=j
goto c
}
ac=0
*_i32(a,uint32(b)+20)=ac
k=9844351
*_i32(a,uint32(b)+40)=k
*_i32(a,uint32(b)+32)=l5
*_i32(a,uint32(b)+72)=ac
*_i32(a,uint32(b)+56)=ac
*_i32(a,uint32(b)+76)=k
b5= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+28)=b5
*_i32(a,uint32(b)+60)=l6
b6= *_i32(a,uint32(l6))
*_i32(a,uint32(b)+44)=b6
dE= *_i64(a,uint32(l6)+4)
*_i64(a,uint32(b)+48)=dE
b7= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=b7<<1+2
*_i32(a,uint32(b)+64)= -1
ad=Fn36227(m,l0,k,k,k,k,b+20)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if ad== -1{e=k
goto b
}
if 0<=ad{o=9844351
p=k
goto f
}
h=ad
goto e
N:if uint32(l4)<=uint32(l3){d=l3
c=l3
goto d
}
goto o
O:if uint32(l4)<=uint32(l3){goto ap
}
if l3!=l1{f=j
goto c
}
d=l3
c=l1+1
goto d
P:bZ= *_i32(a,uint32(l0)+68)
E=Fn36243(m,bZ,l1,l2,1)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1= *_i32(a,uint32(l0)+68)
b2= *_i32(a,uint32(b1)+16)
a3=m.T0[b2].(func(*base.Module,int32,int32)int32)(m,E,l2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if a3!=0{goto aq
}
ab=l2
ar:if base.B2i32(uint32(l1)<uint32(E))&base.B2i32(uint32(l3)<=uint32(E))!=0{r=ab
goto j
}
if a3==0{r=ab
goto j
}
d=l3
c=l4
goto d
a:return 0
aq:ab=E
goto ar
ak:if uint32(r-l3)<=uint32(F){goto as
}
ae=r-F
if uint32(l2)<=uint32(ae){G=ae
y=x
goto q
}
b9= *_i32(a,uint32(l0)+68)
ca=Fn36241(m,b9,l1,ae)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0)+100)
G=ca
y=cc
q:if uint32(l2-l4+1)<uint32(y){goto at
}
af=l4
au:if uint32(G)<=uint32(af){d=G
c=af
goto d
}
f=j
goto c
as:G=l3
y=x
goto q
at:if uint32(a4+1)<uint32(y){f=j
goto c
}
af=l2-y+1
goto au
al:ag=r-F
goto am
an:cd= *_i32(a,uint32(l0)+68)
ce= *_i32(a,uint32(cd)+56)
cf=m.T0[ce].(func(*base.Module,int32,int32)int32)(m,l1,l2-x)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ah=cf
goto ao
Q:ck= *_i32(a,uint32(l0)+88)
if ck==0{goto r
}
H= *_i32(a,uint32(l0)+384)
switch H+1{case 0:goto av
case 1:goto aw
default:}
cm= *_i32(a,uint32(l0)+92)
if l2-d<cm{e=l1
goto b
}
if uint32(l2-c)<uint32(H){goto ax
}
aj=c+H
ay:if H== -1{a9=aj
goto s
}
a5=aj
az:I=d
aA:cn=Fn36230(m,l0,l1,l2,I,a5,b+16,b+12)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn==0{e=l1
goto b
}
a6= *_i32(a,uint32(b)+16)
if uint32(I)<uint32(a6){goto aB
}
J=I
aC:cp= *_i32(a,uint32(b)+12)
if uint32(J)<=uint32(cp){goto aD
}
al=J
aE:if uint32(al)<uint32(c){I=al
goto aA
}
e=l1
goto b
r:bb=Fn36227(m,l0,l1,l2,v,d,b+20)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if bb!= -1{bo=d
au=bb
goto p
}
O=d
aF:if uint32(c)<=uint32(O){e=l1
goto b
}
cS= *_i32(a,uint32(l0)+68)
cT= *_i32(a,uint32(cS))
cU=m.T0[cT].(func(*base.Module,int32)int32)(m,O)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
bc=cU+O
an= *_i32(a,uint32(b)+76)
if uint32(bc)<uint32(an){goto aG
}
P=bc
aH:bd=Fn36227(m,l0,l1,l2,v,P,b+20)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if bd== -1{O=P
goto aF
}
bo=P
au=bd
goto p
s:cx=Fn36230(m,l0,l1,l2,d,a9,b+16,b+12)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx==0{e=l1
goto b
}
cz= *_i32(a,uint32(l0)+96)
if cz&16390!=16384{goto r
}
if uint32(c)<=uint32(d){e=l1
goto b
}
s=d
aI:am=Fn36227(m,l0,l1,l2,v,s,b+20)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if am!= -1{goto aj
}
cB= *_i32(a,uint32(l0)+68)
cC= *_i32(a,uint32(cB))
cD=m.T0[cC].(func(*base.Module,int32)int32)(m,s)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
A=cD+s
ba= *_i32(a,uint32(b)+76)
if uint32(A)<uint32(ba){t=ba
goto h
}
cF= *_i32(a,uint32(l0)+68)
cG= *_i32(a,uint32(cF)+16)
cH=m.T0[cG].(func(*base.Module,int32,int32)int32)(m,s,l2)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH!=0{goto aJ
}
if uint32(c)<=uint32(A){goto aK
}
L=A
aL:cJ= *_i32(a,uint32(l0)+68)
cK= *_i32(a,uint32(cJ))
cL=m.T0[cK].(func(*base.Module,int32)int32)(m,L)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
N=cL+L
cN= *_i32(a,uint32(l0)+68)
cO= *_i32(a,uint32(cN)+16)
cP=m.T0[cO].(func(*base.Module,int32,int32)int32)(m,L,l2)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP!=0{t=N
goto h
}
if uint32(N)<uint32(c){L=N
goto aL
}
t=N
h:if uint32(t)<uint32(c){s=t
goto aI
}
e=l1
goto b
av:cw= *_i32(a,uint32(l0)+92)
if l2-d<cw{e=l1
goto b
}
a9=l2
goto s
aw:cl= *_i32(a,uint32(l0)+92)
if cl<=l2-d{a5=c
goto az
}
e=l1
goto b
ax:aj=l2
goto ay
aB:J=a6
goto aC
aD:z=J
aM:ak=Fn36227(m,l0,l1,l2,v,z,b+20)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if ak!= -1{goto aN
}
cr= *_i32(a,uint32(l0)+68)
cs= *_i32(a,uint32(cr))
ct=m.T0[cs].(func(*base.Module,int32)int32)(m,z)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
a7= *_i32(a,uint32(b)+76)
a8=z+ct
if uint32(a8)<uint32(a7){goto aO
}
K=a8
aP:cv= *_i32(a,uint32(b)+12)
if uint32(K)<=uint32(cv){z=K
goto aM
}
al=K
goto aE
aN:if ak<0{h=ak
goto e
}
o=z
p=l1
goto f
aO:K=a7
goto aP
aJ:t=A
goto h
aK:t=A
goto h
aG:if uint32(c)<uint32(an){e=l1
goto b
}
P=an
goto aH
R:cX= *_i32(a,uint32(l0)+68)
cY= *_i32(a,uint32(cX))
cZ=m.T0[cY].(func(*base.Module,int32)int32)(m,l3)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
ao=cZ+l3
goto S
T:be=l2-c
c2= *_i32(a,uint32(l0)+92)
if be<c2{e=l1
goto b
}
if uint32(c)<uint32(l2){goto aQ
}
ap=l2
aR:bf= *_i32(a,uint32(l0)+380)
if uint32(bf)<uint32(be){goto aS
}
aq=l2
aT:c7= *_i32(a,uint32(l0)+384)
if c7!= -1{goto aU
}
di= *_i32(a,uint32(l0)+68)
dj=Fn36242(m,di,l1,l2)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl=Fn36231(m,l0,l1,l2,dj,aq,ap,b+16,b+12)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if dl==0{e=l1
goto b
}
goto U
aQ:c3= *_i32(a,uint32(l0)+68)
c4= *_i32(a,uint32(c3)+56)
c5=m.T0[c4].(func(*base.Module,int32,int32)int32)(m,l1,c)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
ap=c5
goto aR
aS:aq=c+bf
goto aT
aU:B=d
aV:bg= *_i32(a,uint32(l0)+384)
if uint32(bg)<uint32(l2-B){goto aW
}
c8= *_i32(a,uint32(l0)+68)
c9=Fn36242(m,c8,l1,l2)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bh=c9
aX:db=Fn36231(m,l0,l1,l2,bh,aq,ap,b+16,b+12)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db==0{e=l1
goto b
}
bi= *_i32(a,uint32(b)+12)
if uint32(bi)<uint32(B){goto aY
}
n=B
aZ:bj=0
bk=base.B2i32(n!=bj)
if n==bj{C=n
R=bk
goto k
}
dd= *_i32(a,uint32(b)+16)
if uint32(n)<uint32(dd){C=n
R=bk
goto k
}
Q=n
a0:ar=Fn36227(m,l0,l1,l2,ao,Q,b+20)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if ar!= -1{goto a1
}
df= *_i32(a,uint32(l0)+68)
u=Fn36242(m,df,l1,Q)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
bl=0
bm=base.B2i32(u!=bl)
if u==bl{C=u
R=bm
goto k
}
dh= *_i32(a,uint32(b)+16)
if uint32(dh)<=uint32(u){Q=u
goto a0
}
C=u
R=bm
k:if R==0{e=l1
goto b
}
if uint32(c)<=uint32(C){B=C
goto aV
}
e=l1
goto b
aW:bh=B+bg
goto aX
aY:n=bi
goto aZ
a1:if ar<0{h=ar
goto e
}
o=Q
p=l1
goto f
W:if as<0{h=as
goto e
}
o=S
p=l1
goto f
X:Fn38023(m,bp)
a=m.M
goto Y
ad:Fn38023(m,bq)
a=m.M
goto ae
af:dv= *_i32(a,uint32(l5)+8)
dw= *_i32(a,uint32(l5)+12)
av=dv
bs=br
aw=dw
a2:bt= -1
*_i32(a,uint32(aw))=bt
*_i32(a,uint32(av))=bt
bu=4
bv=bs+1
dx= *_i32(a,uint32(l5)+4)
if bv<dx{av=av+bu
bs=bv
aw=aw+bu
goto a2
}
goto ag
ah:bw=0
dy=m.G0
dz=m.G4
if dy-dz<65536{goto a3
}
dA=m.G0
m.G0=dA-32
bx= *_i32(a,uint32(i)+16)
if 0<bx{goto a4
}
a5:az= *_i32(a,uint32(i)+20)
bC= *_i32(a,uint32(i)+12)
if bC<=0{goto t
}
bD=bC<<2
if bD==0{goto t
}
base.MemoryFill(m,az,int32(0),bD)
t: *_i32(a,uint32(i)+8)= -1
*_i32(a,uint32(i)+16)=0
*_i64(a,uint32(i))= -1
if az!=0{goto a6
}
a7:Fn38023(m,i)
a=m.M
dD=m.G0
m.G0=dD+32
*_i32(a,uint32(l5)+16)=0
goto ai
a3:base.Wasm_trap_unreachable()
for{}
a4:ax=bw
by=bw
bz=bx
a8:dB= *_i32(a,uint32(i)+20)
bA= *_i32(a,uint32(dB+ax))
if bA!=0{goto a9
}
ay=bz
ba:bB=by+1
if bB<ay{ax=ax+4
by=bB
bz=ay
goto a8
}
goto a5
a9:Fn36221(m,bA)
a=m.M
dC= *_i32(a,uint32(i)+16)
ay=dC
goto ba
a6:Fn38023(m,az)
a=m.M
goto a7
}
func Fn36477(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var I,ca,b,ar,cb,cc,cd,ce,cf,cg,J,ch,as,u,ci,cj int32
var e,ck,at,K,cl,l,cm,cn,co,cp,cq,cr,cs,ct,au,cu int32
var av,aw,cv,L,cw,ax,v,w,n,ay,cx,cy,cz,cA,az,cB int32
var f,cC,p,cD,cE,x,cF,cG,cH,cI,cJ,aA,cK,aB,cL,aC int32
var aD,aE,cM,cN,aF,cO,aG,N,aH,aI,aJ,aK,cP,aL,cQ,cR int32
var cS,cT,aM,aN,aO,cU,cV,cW,cX,aP,h,aQ,aR,cY,cZ,k int32
var c0,aS,c1,aT,c2,c3,y,c4,aU,c5,c6,c7,c8,c9,da,O int32
var P,Q,aV,db,dc,dd,de,R,aW,aX,aY,g,aZ,a0,S,a1 int32
var a2,T,a3,df,a4,z,U,dg,a5,a6,a7,a8,dh,di,a9,dj int32
var ba,bb,bc,bd,be,bf,dk,dl,bg,V,q,r,W,X,dm,dn int32
var bh,bi,Y,bj,do,bk,A,dp,bl,bm,dq,bn,Z,dr,bo,aa int32
var ab,ds,dt,d,du,dv,dw,dx,bp,bq,dy,dz,dA,dB,dC,ac int32
var dD,br,dE,bs,dF,bt,bu,bv,dG,dH,bw,dI,bx,ad,by,bz int32
var bA,bB,dJ,bC,dK,dL,dM,dN,dO,dP,bD,bE,dQ,dR,bF,s int32
var bG,bH,dS,dT,dU,dV,dW,dX,dY,bI,bJ,bK,bL,ae,B,C int32
var bM,D,bN,dZ,d0,d1,d2,bO,d3,i,bP,bQ,bR,d4,bS,d5 int32
var d6,d7,t,d8,d9,ea,bT,bU,eb,ec,ed,af,ag,ee,ef,bV int32
var bW,E,F,o,bX,bY,eg,bZ,eh,ei,b0,ah,ai,aj,ej,ak int32
var ek,b1,el,b2,al,G,b3,em,b4,b5,b6,en,eo,b7,am,an int32
var ep,j,eq,er,es,et,eu,ev,ew,ex,ey,ez,H,b8,eA,b9 int32
var c int32
var ao,eB,ap,aq int64
_,_,_,_=co,cr,di,d9
I=0
ca=m.G0
b=ca-384
m.G0=b
ar=Fn36487(m,l0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
switch ar{case 0,15,21,22,23,24,25,32,42:goto l
default:c=ar
}
b:m.G0=b+384
return c
l:cc=int32(*_u8(a,uint32(l0)+2))
if cc&4!=0{goto m
}
if l5==0{goto n
}
J=Fn36506(m,l0,l3,l4,l5)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
switch J{case 0,15,21,22,23,24,25,32,42:goto o
default:c=J
goto b
}
a:return 0
m:cd=Fn36462(m,l0,28,9422208)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
c=cd
goto b
n:cf=Fn36456(m,l0,38,9372429,8698529,33)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
c=cf
goto b
o:as=0
u=base.B2i32(l1!=as)&base.B2i32(l2!=as)
if u!=0{goto p
}
e= -1
q:if l0==0{goto r
}
ck= *_i32(a,uint32(l0)+36)
at=ck
s:if at!=0{goto t
}
u:aw=int32(*_u16(a,uint32(l0)+1))
if aw&2!=0{goto v
}
bI=aw&128
if bI!=0{goto w
}
bJ=8515688
x:if bI!=0{goto y
}
bK=3
z:bL=0
ae=bL
B=l3
C=l4
bM=l5
D=bL
bN=J
A:if u!=0{goto B
}
dZ= *_i32(a,uint32(B))
d0= *_i32(a,uint32(C))
d1=Fn36478(m,l0,dZ,d0)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
bO=d1
C:if l0==0{goto D
}
d3= *_i32(a,uint32(l0)+40)
i=d3+bO*16800
E: *_i32(a,uint32(b)+12)=1
*_i32(a,uint32(b)+8)=9718121
*_i32(a,uint32(b)+4)=bK
*_i32(a,uint32(b))=bJ
bP= *_i32(a,uint32(l0)+544)
if bP!=0{goto F
}
bQ=0
G: *_i32(a,uint32(b)+16)=bQ
bR= *_i32(a,uint32(l0)+544)
if bR==0{goto H
}
d4= *_i32(a,uint32(bR)+4)
bS=d4
I: *_i32(a,uint32(b)+20)=bS
d5= *_i32(a,uint32(B))
*_i32(a,uint32(b)+24)=d5
d6= *_i32(a,uint32(C))
*_i32(a,uint32(b)+28)=d6
d7= *_i32(a,uint32(i)+12)
if d7==0{goto J
}
af=D
ag=bN
K:ee=Fn36502(m,i,b|8,3,0)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if ee!=0{E=ae
F=af
o=ag
goto e
}
*_i32(a,uint32(i)+12)=0
bV=af
bW=ag
L:E=1
F=bV
o=bW
e:bX=4
bY=bM-1
if bY!=0{ae=E
B=B+bX
C=C+bX
bM=bY
D=F
bN=o
goto A
}
if F!=0{goto M
}
if(base.I32_wrap_i64(int64(base.Ui64(int64(4393686499326))>>(uint(base.I64_extend_i32_u(o))%64)))|base.B2i32(42<uint32(o)))&1!=0{c=o
goto b
}
eh=Fn36462(m,l0,20,9400206)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
c=eh
goto b
p:ci=Fn36478(m,l0,l1,l2)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
e=ci
goto q
r:at=0
goto s
t:K=I
N:if l0==0{goto O
}
cl= *_i32(a,uint32(l0)+40)
l=cl+K*16800
P:cm= *_i32(a,uint32(l)+12)
if cm==0{goto f
}
cn=int32(*_u8(a,uint32(l0)+1))
if cn&20!=0{goto Q
}
g:cr=Fn36535(m,l,b,350,l0+128)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(l)+12)
if ct!=0{goto g
}
f:au=K+1
if l0==0{goto R
}
cu= *_i32(a,uint32(l0)+36)
av=cu
S:if uint32(au)<uint32(av){K=au
goto N
}
goto u
O:l=0
goto P
Q:co=Fn36499(m,l)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(l)+12)
if cq==0{goto f
}
goto g
R:av=0
goto S
T:if l6==0{c=h
goto b
}
aq=0
*_i64(a,uint32(b))=aq
*_i64(a,uint32(b)+16)=aq
*_i64(a,uint32(b)+8)=aq
en=10
*_u8(a,uint32(b)+1)=uint8(en)
if l0==0{goto U
}
eo= *_i32(a,uint32(l0)+36)
b7=eo
V:if b7==0{c=h
goto b
}
am=0
an=h
W:if l0==0{goto X
}
ep= *_i32(a,uint32(l0)+40)
j=ep+am*16800
Y:eq= *_i32(a,uint32(j)+12)
if eq==0{H=an
goto h
}
er= *_i32(a,uint32(j)+28)
*_i32(a,uint32(j)+28)=er+1
es=128
*_u8(a,uint32(b))=uint8(es)
et=int32(*_u16(a,uint32(j)+28))
eu=Fn2321(m,et)
a=m.M
*_i32(a,uint32(b)+12)=eu
ev=Fn36499(m,j)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if ev!=0{goto Z
}
aa: *_i32(a,uint32(j)+12)=0
Fn36504(m,j)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
H=19
h:b8=am+1
if l0==0{goto ab
}
eA= *_i32(a,uint32(l0)+36)
b9=eA
ac:if uint32(b8)<uint32(b9){am=b8
an=H
goto W
}
c=H
goto b
v:cv= *_i32(a,uint32(l0)+120)
if cv==0{goto ad
}
cY= *_i32(a,uint32(l0)+508)
cZ= *_i32(a,uint32(l0)+504)
k=m.T0[cZ].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,0,l5<<2,cY)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
aS=0
if l0==aS{goto ae
}
c1= *_i32(a,uint32(l0)+36)
aT=c1
af:c2= *_i32(a,uint32(l0)+508)
c3= *_i32(a,uint32(l0)+492)
y=m.T0[c3].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,aT,1,c2)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if y!=0{goto ag
}
aU=aS
ah:if aU==0{goto ai
}
if u==0{goto aj
}
aX=l5&7
aY=0
if 8<=uint32(l5){goto ak
}
a1=aY
al:a2=aX
T=k+a1<<2
am: *_i32(a,uint32(T))=e
a3=a2-1
if a3!=0{a2=a3
T=T+4
goto am
}
i:eB=Fn36448(m,l0,30)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
a4=base.B2i32(eB==0)
if a4==0{goto an
}
bg=I
ao:V=I
ap:q=0
r=1
j:W=q<<2
X=k+W
dm= *_i32(a,uint32(X))
if l0==0{goto aq
}
dn= *_i32(a,uint32(l0)+36)
bh=dn
ar:if dm==bh{s=r
goto d
}
bi= *_i32(a,uint32(X))
Y=bi+V
if a4==0{goto as
}
A=Y
at:if l0==0{goto au
}
dp= *_i32(a,uint32(l0)+36)
bl=dp
av:if uint32(bl)<=uint32(A){goto aw
}
aa=A
ax:ab=aa+y
ds=int32(*_u8(a,uint32(ab)))
if ds!=0{s=r
goto d
}
if l0==0{goto ay
}
dt= *_i32(a,uint32(l0)+40)
d=dt+aa*16800
az:du= *_i32(a,uint32(d)+12)
if du!=0{goto k
}
dv=Fn36452(m,d)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
switch dv{case 0,15,21,22,23,24,25,32,42:goto k
default:}
Fn36504(m,d)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
bp=1
*_u8(a,uint32(ab))=uint8(bp)
bq=q+bp
if bq!=l5{q=bq
r=0
goto j
}
aA:bH=V+1
dS= *_i32(a,uint32(l0)+120)
if uint32(bH)<=uint32(dS){V=bH
goto ap
}
aB:dT= *_i32(a,uint32(l0)+508)
dU= *_i32(a,uint32(l0)+496)
m.T0[dU].(func(*base.Module,int32,int32,int32))(m,l0,k,dT)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW= *_i32(a,uint32(l0)+508)
dX= *_i32(a,uint32(l0)+496)
m.T0[dX].(func(*base.Module,int32,int32,int32))(m,l0,y,dW)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
c=0
goto b
ad:L=Fn36506(m,l0,l3,l4,l5)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
switch L{case 0,15,21,22,23,24,25,32,42:default:c=L
goto b
}
if l6!=0{goto aC
}
ax=12
aD:v=0
w=l3
n=l4
ay=L
aE:if u!=0{goto aF
}
cx= *_i32(a,uint32(w))
cy= *_i32(a,uint32(n))
cz=Fn36478(m,l0,cx,cy)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
az=cz
aG:if l0==0{goto aH
}
cB= *_i32(a,uint32(l0)+40)
f=cB+az*16800
aI:cC= *_i32(a,uint32(f)+12)
if cC!=0{goto aJ
}
p=Fn36452(m,f)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if 42<uint32(p){h=p
goto c
}
if base.I32_wrap_i64(int64(base.Ui64(int64(4402406522881))>>(uint(base.I64_extend_i32_u(p))%64)))&1==0{h=p
goto c
}
cE=int32(*_u8(a,uint32(p)+uint32(_consts[107])))
x=cE
aK:ao=0
*_i64(a,uint32(b)+16)=ao
*_i64(a,uint32(b)+8)=ao
*_i64(a,uint32(b))=ao
cF= *_i32(a,uint32(f)+28)
*_i32(a,uint32(f)+28)=cF+1
cG=128
*_u8(a,uint32(b))=uint8(cG)
cH=int32(*_u16(a,uint32(f)+28))
cI=Fn2321(m,cH)
a=m.M
*_i32(a,uint32(b)+12)=cI
*_u8(a,uint32(b)+1)=uint8(ax)
cJ= *_i32(a,uint32(n))
aA= *_i32(a,uint32(l0)+544)
if aA==0{goto aL
}
cK= *_i32(a,uint32(aA)+4)
aB=cK
aM:cL=0
*_u8(a,uint32(b)+5)=uint8(cL)
aC=65535
aD=(aB+cJ)&aC
aE=8
cM=(aD<<(uint(aE)%32)|int32(uint32(aD)>>(uint(aE)%32)))&aC
*_u16(a,uint32(b)+2)=uint16(cM)
cN= *_i32(a,uint32(n))
aF= *_i32(a,uint32(l0)+544)
if aF==0{goto aN
}
cO= *_i32(a,uint32(aF)+4)
aG=cO
aO:N=cN+aG
aH=8
*_i32(a,uint32(b)+8)=int32(uint32((N^base.I32_rotr(N,int32(16)))&-16711936)>>(uint(aH)%32))^base.I32_rotr(N,aH)
*_i32(a,uint32(b)+356)=24
*_i32(a,uint32(b)+352)=b
aI= *_i32(a,uint32(l0)+544)
if aI!=0{goto aP
}
aJ=0
aQ: *_i32(a,uint32(b)+360)=aJ
aK= *_i32(a,uint32(l0)+544)
if aK==0{goto aR
}
cP= *_i32(a,uint32(aK)+4)
aL=cP
aS: *_i32(a,uint32(b)+364)=aL
cQ= *_i32(a,uint32(w))
*_i32(a,uint32(b)+368)=cQ
cR= *_i32(a,uint32(n))
*_i32(a,uint32(b)+372)=cR
cS=Fn36502(m,f,b+352,3,base.B2i32(l5==1))
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
aM=0
*_i32(a,uint32(f)+12)=aM
if cS==aM{h=19
goto c
}
aN=int32(*_u16(a,uint32(f)+6))
aO=aN|1
if aO&65535!=aN{goto aT
}
aU:cU= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=cU+1
if v==0{goto aV
}
cV= *_i32(a,uint32(l0)+72)
if cV!=v{goto aW
}
cW=Fn36476(m,l0)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if cW!=0{goto aX
}
aP=x
aY:h=aP
c:aQ=4
aR=v+1
if aR!=l5{v=aR
w=w+aQ
n=n+aQ
ay=h
goto aE
}
goto T
aC:ax=13
goto aD
aF:az=e
goto aG
aH:f=0
goto aI
aJ:x=ay
goto aK
aL:aB=0
goto aM
aN:aG=0
goto aO
aP:aJ=aI+8
goto aQ
aR:aL=0
goto aS
aT: *_u16(a,uint32(f)+6)=uint16(aO)
goto aU
aV:h=x
goto c
aW:h=x
goto c
aX:aP=19
goto aY
ae:aT=0
goto af
ag:aU=k
goto ah
ai:c5= *_i32(a,uint32(l0)+508)
c6= *_i32(a,uint32(l0)+496)
m.T0[c6].(func(*base.Module,int32,int32,int32))(m,l0,k,c5)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *_i32(a,uint32(l0)+508)
c9= *_i32(a,uint32(l0)+496)
m.T0[c9].(func(*base.Module,int32,int32,int32))(m,l0,y,c8)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
c=17
goto b
aj:O=l4
P=l3
Q=k
aV=l5
aZ:db= *_i32(a,uint32(P))
dc= *_i32(a,uint32(O))
dd=Fn36478(m,l0,db,dc)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
*_i32(a,uint32(Q))=dd
R=4
aW=aV-1
if aW!=0{O=O+R
P=P+R
Q=Q+R
aV=aW
goto aZ
}
goto i
ak:g=k
aZ=aY
a0: *_i32(a,uint32(g))=e
*_i32(a,uint32(g+28))=e
*_i32(a,uint32(g+24))=e
*_i32(a,uint32(g+20))=e
*_i32(a,uint32(g+16))=e
*_i32(a,uint32(g+12))=e
a0=8
*_i32(a,uint32(g+a0))=e
*_i32(a,uint32(g+4))=e
S=aZ+a0
if l5&-8!=S{g=g+32
aZ=S
goto a0
}
if aX==0{goto i
}
a1=S
goto al
an:z= *(*int32)(unsafe.Add(a,_consts[108]))
U= *(*int32)(unsafe.Add(a,_consts[109]))
if U==0{goto a1
}
a6= *(*int32)(unsafe.Add(a,_consts[110]))
a7=2
a8=z+a6<<(uint(a7)%32)
dh= *_i32(a,uint32(a8))
di=28255520
a9= *(*int32)(unsafe.Add(a,_consts[111]))
dj= *_i32(a,uint32(z+a9<<(uint(a7)%32)))
ba=dh+dj
*_i32(a,uint32(a8))=ba
bb=a9+1
if bb!=U{goto a2
}
bc=0
a3: *(*int32)(unsafe.Add(a,_consts[111]))=bc
bd=a6+1
if U!=bd{goto a4
}
be=0
a5: *(*int32)(unsafe.Add(a,_consts[110]))=be
bf=int32(uint32(ba)>>1)
a6:dk= *_i32(a,uint32(l0)+120)
dl=base.I32_rem_u_s(bf,dk+1)
bg=dl
goto ao
a1:dg= *_i32(a,uint32(z))
a5=(dg*1103515245+12345)&2147483647
*_i32(a,uint32(z))=a5
bf=a5
goto a6
a2:bc=bb
goto a3
a4:be=bd
goto a5
a7:if s!=0{goto aB
}
goto aA
d:bG=q+1
if bG!=l5{q=bG
r=s
goto j
}
goto a7
aq:bh=0
goto ar
as:bj=Y+bg
do= *_i32(a,uint32(l0)+120)
if uint32(do+bi)<uint32(bj){goto a8
}
bk=bj
a9:A=bk
goto at
a8:bk=Y
goto a9
au:bl=0
goto av
aw:bm=A
ba:if l0==0{goto bb
}
dq= *_i32(a,uint32(l0)+36)
bn=dq
bc:Z=bm-bn
if l0==0{goto bd
}
dr= *_i32(a,uint32(l0)+36)
bo=dr
be:if uint32(bo)<=uint32(Z){bm=Z
goto ba
}
aa=Z
goto ax
bb:bn=0
goto bc
bd:bo=0
goto be
k:ap=0
*_i64(a,uint32(b)+16)=ap
*_i64(a,uint32(b)+8)=ap
*_i64(a,uint32(b))=ap
dy= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=dy+1
dz=128
*_u8(a,uint32(b))=uint8(dz)
dA=int32(*_u16(a,uint32(d)+28))
dB=Fn2321(m,dA)
a=m.M
*_i32(a,uint32(b)+12)=dB
dC=12
*_u8(a,uint32(b)+1)=uint8(dC)
ac=l4+W
dD= *_i32(a,uint32(ac))
br= *_i32(a,uint32(l0)+544)
if br==0{goto bf
}
dE= *_i32(a,uint32(br)+4)
bs=dE
bg:dF=0
*_u8(a,uint32(b)+5)=uint8(dF)
bt=65535
bu=(dD+bs)&bt
bv=8
dG=(bu<<(uint(bv)%32)|int32(uint32(bu)>>(uint(bv)%32)))&bt
*_u16(a,uint32(b)+2)=uint16(dG)
dH= *_i32(a,uint32(ac))
bw= *_i32(a,uint32(l0)+544)
if bw==0{goto bh
}
dI= *_i32(a,uint32(bw)+4)
bx=dI
bi:ad=dH+bx
by=8
*_i32(a,uint32(b)+8)=int32(uint32((ad^base.I32_rotr(ad,int32(16)))&-16711936)>>(uint(by)%32))^base.I32_rotr(ad,by)
*_i32(a,uint32(b)+356)=24
*_i32(a,uint32(b)+352)=b
bz= *_i32(a,uint32(l0)+544)
if bz!=0{goto bj
}
bA=0
bk: *_i32(a,uint32(b)+360)=bA
bB= *_i32(a,uint32(l0)+544)
if bB==0{goto bl
}
dJ= *_i32(a,uint32(bB)+4)
bC=dJ
bm: *_i32(a,uint32(b)+364)=bC
dK= *_i32(a,uint32(l3+W))
*_i32(a,uint32(b)+368)=dK
dL= *_i32(a,uint32(ac))
*_i32(a,uint32(b)+372)=dL
dM=Fn36502(m,d,b+352,3,1)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if dM==0{goto bn
}
bD=int32(*_u16(a,uint32(d)+6))
bE=bD|1
if bE&65535!=bD{goto bo
}
bp:dQ= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=dQ+1
if l0==0{goto bq
}
dR= *_i32(a,uint32(l0)+36)
bF=dR
br: *_i32(a,uint32(X))=bF
s=r
goto d
ay:d=0
goto az
bf:bs=0
goto bg
bh:bx=0
goto bi
bj:bA=bz+8
goto bk
bl:bC=0
goto bm
bn:Fn36504(m,d)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP=1
*_u8(a,uint32(ab))=uint8(dP)
s=0
goto d
bo: *_u16(a,uint32(d)+6)=uint16(bE)
goto bp
bq:bF=0
goto br
w:bJ=8542305
goto x
y:bK=4
goto z
B:bO=e
goto C
D:i=0
goto E
F:bQ=bP+8
goto G
H:bS=0
goto I
J:t=Fn36452(m,i)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
switch t{case 0,15,21,22,23,24,25,32,42:goto bs
default:}
d9=Fn36461(m,i,t,9400795)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
E=ae
F=D
o=t
goto e
bs:bT=1
bU=D+bT
eb=Fn36502(m,i,b,bT,0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if eb==0{bV=bU
bW=t
goto L
}
ed= *_i32(a,uint32(i)+12)
*_i32(a,uint32(i)+12)=ed+1
af=bU
ag=t
goto K
bt:b0=0
ah=E
ai=b0
aj=b0
bu:if l0==0{goto bv
}
ej= *_i32(a,uint32(l0)+40)
ak=ej+ai*16800
bw:ek= *_i32(a,uint32(ak)+12)
if ek!=0{goto bx
}
al=ah
G=aj
by:b3=ai+1
if l0==0{goto bz
}
em= *_i32(a,uint32(l0)+36)
b4=em
bA:if uint32(b3)<uint32(b4){ah=al
ai=b3
aj=G
goto bu
}
b5=1
if al&G&b5!=0{goto bB
}
b6=(G^ -1)&b5
bC:c=b6
goto b
M:if l0==0{goto bD
}
eg= *_i32(a,uint32(l0)+36)
bZ=eg
bE:if bZ!=0{goto bt
}
c=1
goto b
bD:bZ=0
goto bE
bv:ak=0
goto bw
bx:b1=Fn36501(m,ak,9836296,2)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
b2= -1
al=base.B2i32(b1==b2)|ah
G=base.B2i32(b1!=b2)|aj
goto by
bz:b4=0
goto bA
bB:b6=19
goto bC
U:b7=0
goto V
X:j=0
goto Y
Z:ex=Fn36501(m,j,b,24)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if ex!= -1{H=an
goto h
}
goto aa
ab:b9=0
goto ac
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
