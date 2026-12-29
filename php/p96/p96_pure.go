//go:build !arm64 && !amd64

package p96
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p95"
"unsafe"
)
func Fn5468(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aV,aW,aX,b,D,aY,E,aZ,a0,a1,a2,a3,a4,a5,F,a6 int32
var G,e,a7,a8,a9,ba,H,bb,I,bc,bd,be,bf,J,K,bg int32
var L,bh,bi,bj,bk,bl,bm,bn,bo,N,w,bp,bq,br,bs,O int32
var P,bt,Q,bu,bv,bw,bx,by,bz,bA,bB,R,x,bC,bD,bE int32
var bF,S,T,bG,U,bH,bI,bJ,bK,bL,bM,bN,bO,V,y,bP int32
var bQ,bR,bS,W,X,bT,Y,bU,bV,bW,bX,bY,bZ,b0,b1,Z int32
var z,b2,b3,b4,b5,aa,ab,b6,ac,b7,b8,b9,ca,cb,cc,cd int32
var ce,ad,A,cf,cg,ch,ci,ae,cj,ck,cl,cm,d,cn,co,k int32
var cp,cq,cr,cs,ct,af,cu,l,cv,cw,cx,cy,cz,ag,cA,n int32
var cB,cC,cD,cE,cF,ah,cG,o,cH,cI,cJ,cK,cL,ai,cM,p int32
var cN,cO,cP,cQ,cR,aj,cS,q,cT,cU,cV,cW,cX,ak,cY,r int32
var cZ,c0,c1,c2,c3,al,c4,s,c5,c6,c7,c8,c9,am,da,db int32
var an,dc,ao,f,dd,ap,aq,de,ar,df,c,dg,B,dh,as,di int32
var dj,at,dk,g,dl,t,au,dm,av,dn,do,dp,aw,dq,dr,ax int32
var ds,ay,h,dt,u,az,du,aA,dv,dw,dx,aB,dy,dz,aC,dA int32
var aD,i,dB,v,aE,dC,aF,dD,dE,dF,aG,dG,dH,aH,dI,aI int32
var j,dJ,C,aJ,dK,aK,dL,dM,dN,aL,dO,dP,dQ,dR,dS,dT int32
var aM int32
var aN,aO,aP,aQ,aR,aS,aT,aU,dU,dV int64
_,_,_=cq,cw,cC
aV=m.G0
aW=m.G4
if aV-aW<65536{goto j
}
aX=m.G0
b=aX-640
m.G0=b
D= *(*int32)(unsafe.Add(a,_consts[0]))
aY= *(*int32)(unsafe.Add(a,_consts[1]))
E= *_i32(a,uint32(aY)+376)
*_i32(a,uint32(b)+272)=4
*_i64(a,uint32(b)+264)=1000
aZ= *(*int32)(unsafe.Add(a,_consts[2]))
a0=m.T0[aZ].(func(*base.Module,int32,int32,int32)int32)(m,9220059,27,1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=Fn11626(m,D,a0,b+264,2049,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *(*int32)(unsafe.Add(a,_consts[1]))
a5= *_i32(a,uint32(a4)+336)
F=2
a6=int32(*_u8(a,uint32(D)))
G=0
e=Fn11708(m,a2+20,a5,F,base.B2i32(a6!=F),G,G)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *(*int32)(unsafe.Add(a,_consts[1]))
a9= *_i32(a,uint32(a8)+340)
*_i32(a,uint32(e)+40)=E
*_i32(a,uint32(e)+32)=a9
ba= *_i32(a,uint32(E)+4)
if ba&64!=0{goto k
}
H=262
l: *_i32(a,uint32(e)+48)=H
bb= *(*int32)(unsafe.Add(a,_consts[2]))
I=m.T0[bb].(func(*base.Module,int32,int32,int32)int32)(m,9083243,44,1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *(*int32)(unsafe.Add(a,_consts[1]))
be= *_i32(a,uint32(bd)+112)
*_i32(a,uint32(e)+64)=I
*_i32(a,uint32(e)+56)=be
bf= *_i32(a,uint32(I)+4)
if bf&64!=0{goto m
}
J=262
n: *_i32(a,uint32(e)+72)=J
K= *(*int32)(unsafe.Add(a,_consts[0]))
bg= *(*int32)(unsafe.Add(a,_consts[1]))
L= *_i32(a,uint32(bg)+376)
*_i32(a,uint32(b)+272)=4
*_i64(a,uint32(b)+264)=0
bh= *(*int32)(unsafe.Add(a,_consts[2]))
bi=m.T0[bh].(func(*base.Module,int32,int32,int32)int32)(m,9303182,22,1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn11626(m,K,bi,b+264,2049,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *(*int32)(unsafe.Add(a,_consts[1]))
bn= *_i32(a,uint32(bm)+336)
bo=int32(*_u8(a,uint32(K)))
N=0
w=Fn11708(m,bk+20,bn,1,base.B2i32(bo!=2),N,N)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *(*int32)(unsafe.Add(a,_consts[1]))
br= *_i32(a,uint32(bq)+340)
*_i32(a,uint32(w)+40)=L
*_i32(a,uint32(w)+32)=br
bs= *_i32(a,uint32(L)+4)
if bs&64!=0{goto o
}
O=262
p: *_i32(a,uint32(w)+48)=O
P= *(*int32)(unsafe.Add(a,_consts[0]))
bt= *(*int32)(unsafe.Add(a,_consts[1]))
Q= *_i32(a,uint32(bt)+376)
*_i32(a,uint32(b)+272)=4
*_i64(a,uint32(b)+264)=1
bu= *(*int32)(unsafe.Add(a,_consts[2]))
bv=m.T0[bu].(func(*base.Module,int32,int32,int32)int32)(m,9288937,24,1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=Fn11626(m,P,bv,b+264,2049,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *(*int32)(unsafe.Add(a,_consts[1]))
bA= *_i32(a,uint32(bz)+336)
bB=int32(*_u8(a,uint32(P)))
R=0
x=Fn11708(m,bx+20,bA,1,base.B2i32(bB!=2),R,R)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *(*int32)(unsafe.Add(a,_consts[1]))
bE= *_i32(a,uint32(bD)+340)
*_i32(a,uint32(x)+40)=Q
*_i32(a,uint32(x)+32)=bE
bF= *_i32(a,uint32(Q)+4)
if bF&64!=0{goto q
}
S=262
r: *_i32(a,uint32(x)+48)=S
T= *(*int32)(unsafe.Add(a,_consts[0]))
bG= *(*int32)(unsafe.Add(a,_consts[1]))
U= *_i32(a,uint32(bG)+376)
*_i32(a,uint32(b)+272)=4
*_i64(a,uint32(b)+264)=2
bH= *(*int32)(unsafe.Add(a,_consts[2]))
bI=m.T0[bH].(func(*base.Module,int32,int32,int32)int32)(m,9212281,25,1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=Fn11626(m,T,bI,b+264,2049,0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *(*int32)(unsafe.Add(a,_consts[1]))
bN= *_i32(a,uint32(bM)+336)
bO=int32(*_u8(a,uint32(T)))
V=0
y=Fn11708(m,bK+20,bN,1,base.B2i32(bO!=2),V,V)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *(*int32)(unsafe.Add(a,_consts[1]))
bR= *_i32(a,uint32(bQ)+340)
*_i32(a,uint32(y)+40)=U
*_i32(a,uint32(y)+32)=bR
bS= *_i32(a,uint32(U)+4)
if bS&64!=0{goto s
}
W=262
t: *_i32(a,uint32(y)+48)=W
X= *(*int32)(unsafe.Add(a,_consts[0]))
bT= *(*int32)(unsafe.Add(a,_consts[1]))
Y= *_i32(a,uint32(bT)+376)
*_i32(a,uint32(b)+272)=4
*_i64(a,uint32(b)+264)=3
bU= *(*int32)(unsafe.Add(a,_consts[2]))
bV=m.T0[bU].(func(*base.Module,int32,int32,int32)int32)(m,9228602,25,1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn11626(m,X,bV,b+264,2049,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *(*int32)(unsafe.Add(a,_consts[1]))
b0= *_i32(a,uint32(bZ)+336)
b1=int32(*_u8(a,uint32(X)))
Z=0
z=Fn11708(m,bX+20,b0,1,base.B2i32(b1!=2),Z,Z)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *(*int32)(unsafe.Add(a,_consts[1]))
b4= *_i32(a,uint32(b3)+340)
*_i32(a,uint32(z)+40)=Y
*_i32(a,uint32(z)+32)=b4
b5= *_i32(a,uint32(Y)+4)
if b5&64!=0{goto u
}
aa=262
v: *_i32(a,uint32(z)+48)=aa
ab= *(*int32)(unsafe.Add(a,_consts[0]))
b6= *(*int32)(unsafe.Add(a,_consts[1]))
ac= *_i32(a,uint32(b6)+376)
*_i32(a,uint32(b)+272)=4
*_i64(a,uint32(b)+264)=4
b7= *(*int32)(unsafe.Add(a,_consts[2]))
b8=m.T0[b7].(func(*base.Module,int32,int32,int32)int32)(m,9242790,25,1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=Fn11626(m,ab,b8,b+264,2049,0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *(*int32)(unsafe.Add(a,_consts[1]))
cd= *_i32(a,uint32(cc)+336)
ce=int32(*_u8(a,uint32(ab)))
ad=0
A=Fn11708(m,ca+20,cd,1,base.B2i32(ce!=2),ad,ad)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg= *(*int32)(unsafe.Add(a,_consts[1]))
ch= *_i32(a,uint32(cg)+340)
*_i32(a,uint32(A)+40)=ac
*_i32(a,uint32(A)+32)=ch
ci= *_i32(a,uint32(ac)+4)
if ci&64!=0{goto w
}
ae=262
x: *_i32(a,uint32(A)+48)=ae
cj= *(*int32)(unsafe.Add(a,_consts[0]))
base.MemoryFill(m,b+264,int32(0),int32(376))
ck= *(*int32)(unsafe.Add(a,_consts[2]))
cl=m.T0[ck].(func(*base.Module,int32,int32,int32)int32)(m,8786461,9,1)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
*_i32(a,uint32(b)+624)=23284640
*_i32(a,uint32(b)+544)=23768808
*_i32(a,uint32(b)+268)=cl
d=Fn11597(m,b+264,cj,536879104)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*_i32(a,uint32(b)+256)=4
*_i64(a,uint32(b)+248)=1000
co= *(*int32)(unsafe.Add(a,_consts[2]))
k=m.T0[co].(func(*base.Module,int32,int32,int32)int32)(m,9220065,21,1)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
aN=68719476736
*_i64(a,uint32(b)+64)=aN
*_i64(a,uint32(b)+240)=aN
cq=Fn11625(m,d,k,b+248,1,0,b- -64)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs=int32(*_u8(a,uint32(k)+4))
if cs&64!=0{goto b
}
ct= *_i32(a,uint32(k))
af=ct-1
*_i32(a,uint32(k))=af
if af!=0{goto b
}
Fn38023(m,k)
a=m.M
b: *_i32(a,uint32(b)+232)=4
*_i64(a,uint32(b)+224)=1001
cu= *(*int32)(unsafe.Add(a,_consts[2]))
l=m.T0[cu].(func(*base.Module,int32,int32,int32)int32)(m,9287145,23,1)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
aO=68719476736
*_i64(a,uint32(b)+56)=aO
*_i64(a,uint32(b)+216)=aO
cw=Fn11625(m,d,l,b+224,1,0,b+56)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy=int32(*_u8(a,uint32(l)+4))
if cy&64!=0{goto c
}
cz= *_i32(a,uint32(l))
ag=cz-1
*_i32(a,uint32(l))=ag
if ag!=0{goto c
}
Fn38023(m,l)
a=m.M
c: *_i32(a,uint32(b)+208)=4
*_i64(a,uint32(b)+200)=1002
cA= *(*int32)(unsafe.Add(a,_consts[2]))
n=m.T0[cA].(func(*base.Module,int32,int32,int32)int32)(m,9287569,15,1)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aP=68719476736
*_i64(a,uint32(b)+48)=aP
*_i64(a,uint32(b)+192)=aP
cC=Fn11625(m,d,n,b+200,1,0,b+48)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE=int32(*_u8(a,uint32(n)+4))
if cE&64!=0{goto d
}
cF= *_i32(a,uint32(n))
ah=cF-1
*_i32(a,uint32(n))=ah
if ah!=0{goto d
}
Fn38023(m,n)
a=m.M
d: *_i32(a,uint32(b)+184)=4
*_i64(a,uint32(b)+176)=0
cG= *(*int32)(unsafe.Add(a,_consts[2]))
o=m.T0[cG].(func(*base.Module,int32,int32,int32)int32)(m,9303188,16,1)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
aQ=68719476736
*_i64(a,uint32(b)+40)=aQ
*_i64(a,uint32(b)+168)=aQ
cI=Fn11625(m,d,o,b+176,2049,0,b+40)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK=int32(*_u8(a,uint32(o)+4))
if cK&64!=0{goto e
}
cL= *_i32(a,uint32(o))
ai=cL-1
*_i32(a,uint32(o))=ai
if ai!=0{goto e
}
Fn38023(m,o)
a=m.M
e: *_i32(a,uint32(b)+160)=4
*_i64(a,uint32(b)+152)=1
cM= *(*int32)(unsafe.Add(a,_consts[2]))
p=m.T0[cM].(func(*base.Module,int32,int32,int32)int32)(m,9288943,18,1)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aR=68719476736
*_i64(a,uint32(b)+32)=aR
*_i64(a,uint32(b)+144)=aR
cO=Fn11625(m,d,p,b+152,2049,0,b+32)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ=int32(*_u8(a,uint32(p)+4))
if cQ&64!=0{goto f
}
cR= *_i32(a,uint32(p))
aj=cR-1
*_i32(a,uint32(p))=aj
if aj!=0{goto f
}
Fn38023(m,p)
a=m.M
f: *_i32(a,uint32(b)+136)=4
*_i64(a,uint32(b)+128)=2
cS= *(*int32)(unsafe.Add(a,_consts[2]))
q=m.T0[cS].(func(*base.Module,int32,int32,int32)int32)(m,9212287,19,1)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
aS=68719476736
*_i64(a,uint32(b)+24)=aS
*_i64(a,uint32(b)+120)=aS
cU=Fn11625(m,d,q,b+128,2049,0,b+24)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW=int32(*_u8(a,uint32(q)+4))
if cW&64!=0{goto g
}
cX= *_i32(a,uint32(q))
ak=cX-1
*_i32(a,uint32(q))=ak
if ak!=0{goto g
}
Fn38023(m,q)
a=m.M
g: *_i32(a,uint32(b)+112)=4
*_i64(a,uint32(b)+104)=3
cY= *(*int32)(unsafe.Add(a,_consts[2]))
r=m.T0[cY].(func(*base.Module,int32,int32,int32)int32)(m,9228608,19,1)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
aT=68719476736
*_i64(a,uint32(b)+16)=aT
*_i64(a,uint32(b)+96)=aT
c0=Fn11625(m,d,r,b+104,2049,0,b+16)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=int32(*_u8(a,uint32(r)+4))
if c2&64!=0{goto h
}
c3= *_i32(a,uint32(r))
al=c3-1
*_i32(a,uint32(r))=al
if al!=0{goto h
}
Fn38023(m,r)
a=m.M
h: *_i32(a,uint32(b)+88)=4
*_i64(a,uint32(b)+80)=4
c4= *(*int32)(unsafe.Add(a,_consts[2]))
s=m.T0[c4].(func(*base.Module,int32,int32,int32)int32)(m,9242796,19,1)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
aU=68719476736
*_i64(a,uint32(b)+8)=aU
*_i64(a,uint32(b)+72)=aU
c6=Fn11625(m,d,s,b+80,2049,0,b+8)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8=int32(*_u8(a,uint32(s)+4))
if c8&64!=0{goto i
}
c9= *_i32(a,uint32(s))
am=c9-1
*_i32(a,uint32(s))=am
if am!=0{goto i
}
Fn38023(m,s)
a=m.M
i:da= *(*int32)(unsafe.Add(a,_consts[1]))
db= *_i32(a,uint32(da)+336)
an=2
dc=int32(*_u8(a,uint32(d)))
ao=0
f=Fn11708(m,cI+20,db,an,base.B2i32(dc!=an),ao,ao)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
ap= *(*int32)(unsafe.Add(a,_consts[1]))
aq= *_i32(a,uint32(ap)+376)
*_i32(a,uint32(f)+40)=aq
de= *_i32(a,uint32(aq)+4)
if de&64!=0{goto y
}
ar=262
z: *_i32(a,uint32(f)+48)=ar
df= *_i32(a,uint32(ap)+340)
*_i32(a,uint32(f)+32)=df
c=Fn11413(m,40)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(c)+16)=19
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=644245094401
B=0
*_u8(a,uint32(c)+39)=uint8(B)
dU= *(*int64)(unsafe.Add(a,_consts[3]))
*_i64(a,uint32(c)+20)=dU
dV= *(*int64)(unsafe.Add(a,_consts[4]))
*_i64(a,uint32(c)+28)=dV
dh= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(c)+35)=dh
*_i32(a,uint32(f)+64)=c
*_i32(a,uint32(f)+72)=262
as= *(*int32)(unsafe.Add(a,_consts[1]))
di= *_i32(a,uint32(as)+112)
*_i32(a,uint32(f)+56)=di
dj= *_i32(a,uint32(as)+336)
at=2
dk=int32(*_u8(a,uint32(d)))
g=Fn11708(m,cO+20,dj,at,base.B2i32(dk!=at),B,B)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[1]))
au= *_i32(a,uint32(t)+376)
*_i32(a,uint32(g)+40)=au
dm= *_i32(a,uint32(au)+4)
if dm&64!=0{goto A
}
av=262
B: *_i32(a,uint32(g)+48)=av
dn= *_i32(a,uint32(t)+340)
*_i32(a,uint32(g)+32)=dn
*_i32(a,uint32(g)+64)=c
do=int32(*_u8(a,uint32(c)+4))
if do&64!=0{goto C
}
dp= *_i32(a,uint32(c))
*_i32(a,uint32(c))=dp+1
aw=262
D: *_i32(a,uint32(g)+72)=aw
dq= *_i32(a,uint32(t)+112)
*_i32(a,uint32(g)+56)=dq
dr= *_i32(a,uint32(t)+336)
ax=2
ds=int32(*_u8(a,uint32(d)))
ay=0
h=Fn11708(m,cU+20,dr,ax,base.B2i32(ds!=ax),ay,ay)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[1]))
az= *_i32(a,uint32(u)+376)
*_i32(a,uint32(h)+40)=az
du= *_i32(a,uint32(az)+4)
if du&64!=0{goto E
}
aA=262
F: *_i32(a,uint32(h)+48)=aA
dv= *_i32(a,uint32(u)+340)
*_i32(a,uint32(h)+32)=dv
*_i32(a,uint32(h)+64)=c
dw=int32(*_u8(a,uint32(c)+4))
if dw&64!=0{goto G
}
dx= *_i32(a,uint32(c))
*_i32(a,uint32(c))=dx+1
aB=262
H: *_i32(a,uint32(h)+72)=aB
dy= *_i32(a,uint32(u)+112)
*_i32(a,uint32(h)+56)=dy
dz= *_i32(a,uint32(u)+336)
aC=2
dA=int32(*_u8(a,uint32(d)))
aD=0
i=Fn11708(m,c0+20,dz,aC,base.B2i32(dA!=aC),aD,aD)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[1]))
aE= *_i32(a,uint32(v)+376)
*_i32(a,uint32(i)+40)=aE
dC= *_i32(a,uint32(aE)+4)
if dC&64!=0{goto I
}
aF=262
J: *_i32(a,uint32(i)+48)=aF
dD= *_i32(a,uint32(v)+340)
*_i32(a,uint32(i)+32)=dD
*_i32(a,uint32(i)+64)=c
dE=int32(*_u8(a,uint32(c)+4))
if dE&64!=0{goto K
}
dF= *_i32(a,uint32(c))
*_i32(a,uint32(c))=dF+1
aG=262
L: *_i32(a,uint32(i)+72)=aG
dG= *_i32(a,uint32(v)+112)
*_i32(a,uint32(i)+56)=dG
dH= *_i32(a,uint32(v)+336)
aH=2
dI=int32(*_u8(a,uint32(d)))
aI=0
j=Fn11708(m,c6+20,dH,aH,base.B2i32(dI!=aH),aI,aI)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[1]))
aJ= *_i32(a,uint32(C)+376)
*_i32(a,uint32(j)+40)=aJ
dK= *_i32(a,uint32(aJ)+4)
if dK&64!=0{goto M
}
aK=262
N: *_i32(a,uint32(j)+48)=aK
dL= *_i32(a,uint32(C)+340)
*_i32(a,uint32(j)+32)=dL
*_i32(a,uint32(j)+64)=c
dM=int32(*_u8(a,uint32(c)+4))
if dM&64!=0{goto O
}
dN= *_i32(a,uint32(c))
*_i32(a,uint32(c))=dN+1
aL=262
P: *_i32(a,uint32(j)+72)=aL
dO= *_i32(a,uint32(C)+112)
*_i32(a,uint32(j)+56)=dO
*_i32(a,uint32(d)+292)=3975
*(*int32)(unsafe.Add(a,_consts[6]))=d
dP=Fn5337(m,23285560)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if dP!= -1{goto Q
}
aM= -1
R:m.G0=b+640
return aM
j:base.Wasm_trap_unreachable()
for{}
a:return 0
k:H=6
goto l
m:J=6
goto n
o:O=6
goto p
q:S=6
goto r
s:W=6
goto t
u:aa=6
goto v
w:ae=6
goto x
y:ar=6
goto z
A:av=6
goto B
C:aw=6
goto D
E:aA=6
goto F
G:aB=6
goto H
I:aF=6
goto J
K:aG=6
goto L
M:aK=6
goto N
O:aL=6
goto P
Q:dR= *(*int32)(unsafe.Add(a,_consts[6]))
dS=Fn5339(m,23285560,dR)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
aM=dS
goto R
}
func Fn5718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var bC,e,bD,bE,av,I,aw,J,K,bF,ax,bG,i,L,ay,az int32
var aA,N,o,O,p,P,bH,bI,Q,aB,aC,aD,x,y,bJ,bK int32
var bL,aE,aF,R,S,T,U,aG,aH,aI,V,aJ,W,aK,k,bM int32
var bN,X,aL,bO,bP,bQ,aM,bR,j,Y,c,bS,bT,bU,aN,Z int32
var bV,bW,aO,aa,bX,aP,ab,aQ,z,A,aR,bY,bZ,aS,ac,aT int32
var ad,B,ae,b0,b1,aU,aV,b2,aW,af,b3,aX,ag,aY,C,D int32
var aZ,b4,b5,a0,ah,a1,ai,aj,b6,b7,a2,b8,a3,b9,ca,a4 int32
var cb,cc,a5,cd,a6,g,ce,a7,cf,a8,cg,ch,ci,a9,cj,ck int32
var cl,cm,ba,cn,bb,co,bc,cp,bd,cq,be,bf,bg,cr,cs,f int32
var ct,cu,cv,bh,bi,cw,bj,bk,cx,bl,bm,q,E,F,cy,d int32
var cz,b,r,G,cA,cB,cC,cD,ak,al,am,an,cE,bn,cF,ao int32
var bo,cG,bp,ap,aq,ar,cH,s,t,u,cI,H,v,cJ,cK,l int32
var cL,cM,cN,cO,w,cP,cQ,cR,n,cS,cT,cU,cV,cW,bq,cX int32
var br,bs,bt,bu,cY,bv,cZ,bw,c0,bx,by,c1,h,c2,c3,c4 int32
var c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,dk int32
var dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy,dz,dA int32
var dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ int32
var dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6 int32
var d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,bz,eh int32
var bA,ei,ej,as,ek,bB,el,em,at,en,eo,au,ep,eq,er,es int64
var et,eu,ev,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI int64
var eJ,eK int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cc,cd,c2,c5,c8,db,de,dh,dk,dn,dq,dt,dw,dz,dC,dF
_,_,_,_,_,_,_,_,_,_,_,_,_,_=dI,dL,dO,dR,dU,dX,d0,d3,d6,d9,ec,ef,ei,el
bC=m.G0
e=bC-160
m.G0=e
if l1==0{goto z
}
bD=int32(*_u8(a,uint32(l0)))
if bD==47{goto c
}
bE=Fn38006(m,l0,9439340)
a=m.M
if bE!=0{goto c
}
base.MemoryFill(m,e+16,int32(0),int32(144))
av= *(*int32)(unsafe.Add(a,_consts[7]))
if av!=0{i=av
goto g
}
I=0
aw= *(*int32)(unsafe.Add(a,_consts[8]))
if aw==I{i=I
goto g
}
J=aw
A:K= *_i32(a,uint32(J)+12)
if K!=0{goto B
}
C:ax= *_i32(a,uint32(J)+32)
if ax!=0{J=ax
goto A
}
i=I
g:if i==0{goto c
}
L= *_i32(a,uint32(i)+16)
if uint32(L)<7{goto c
}
ay=i+20
az=9439202
aA=int32(*_u8(a,uint32(ay)))
if aA!=0{goto D
}
aD=az
E:x=aD
y=0
h:bJ=Fn37838(m,y)
a=m.M
bK=int32(*_u8(a,uint32(x)))
bL=Fn37838(m,bK)
a=m.M
if bJ-bL!=0{goto c
}
aE= *(*int32)(unsafe.Add(a,_consts[9]))
if aE==0{goto l
}
aF= *(*int32)(unsafe.Add(a,_consts[10]))
R= *_i32(a,uint32(aF)+16)
if uint32(L-7)<uint32(R){goto l
}
S=0
if R==S{W=S
goto m
}
T=i+27
U=aF+20
aG=R
F:aH=int32(*_u8(a,uint32(T)))
aI=int32(*_u8(a,uint32(U)))
if aH==aI{goto G
}
W=aH-aI
m:if W==0{j=aE
goto H
}
l:aK=0
k=Fn5851(m,ay,L,aK,2,aK)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if k==0{goto c
}
bN= *_i32(a,uint32(k)+16)
X=0
aL=Fn5892(m,k+20,bN,X,X,X)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP=int32(*_u8(a,uint32(k)+4))
if bP&64!=0{goto n
}
bQ= *_i32(a,uint32(k))
aM=bQ-1
*_i32(a,uint32(k))=aM
if aM!=0{goto n
}
Fn11415(m,k)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
n:if aL==0{goto c
}
j=aL
H:Y=j+40
c=Fn5849(m,l0,l1,1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=int32(*_u8(a,uint32(c)+20))
if bT==47{goto I
}
bA= *_i64(a,uint32(c)+8)
if bA==0{goto J
}
as=bA
K:aa= *_i32(a,uint32(Y)+16)
bX= *_i32(a,uint32(Y)+12)
aP= *_i32(a,uint32(aa+(bX|base.I32_wrap_i64(as))<<2))
if aP== -1{goto L
}
ab=aP+aa
aQ= *_i32(a,uint32(ab)+24)
if aQ==c{ad=ab
goto o
}
z=ab
A=aQ
M:ek= *_i64(a,uint32(z)+16)
if ek!=as{goto i
}
if A==0{goto i
}
aR= *_i32(a,uint32(A)+16)
bY= *_i32(a,uint32(c)+16)
if aR!=bY{goto i
}
bZ=Fn37983(m,A+20,c+20,aR)
a=m.M
if bZ==0{ad=z
goto o
}
i:aS= *_i32(a,uint32(z)+12)
if aS== -1{goto N
}
ac=aS+aa
aT= *_i32(a,uint32(ac)+24)
if aT!=c{z=ac
A=aT
goto M
}
ad=ac
o:B=ad
p:if B==0{goto O
}
ae= *_i32(a,uint32(B))
b0=int32(*_u8(a,uint32(c)+4))
if b0&64!=0{f=ae
goto e
}
b1= *_i32(a,uint32(c))
aU=b1-1
*_i32(a,uint32(c))=aU
if aU!=0{f=ae
goto e
}
aV=ae
P:Fn11415(m,c)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
f=aV
e:ct=int32(*_u8(a,uint32(f)+122))
if ct&8==0{goto Q
}
*_i64(a,uint32(e)+64)=0
cw= *_i32(a,uint32(f)+16)
bj=cw&511
bk=bj|16384
*_i32(a,uint32(e)+40)=bk
cx= *_i32(a,uint32(f)+108)
if cx!=0{goto R
}
bm=bk
S:q=f
E=bm
F=f+4
j:au=int64(*_u32(a,uint32(F)))
*_i64(a,uint32(e)+104)=au
*_i64(a,uint32(e)+120)=au
*_i64(a,uint32(e)+88)=au
cy=int32(*_u8(a,uint32(j)+268))
if cy&4==0{goto T
}
U: *_i64(a,uint32(e)+56)= -1
*_i64(a,uint32(e)+32)=1
*_i64(a,uint32(e)+16)=12
if q!=0{goto V
}
W: *_i64(a,uint32(e)+80)= -1
*_i32(a,uint32(e)+72)= -1
d=e+16
cz=m.G0
b=cz-224
m.G0=b
r=2
G=4
if uint32(r)<uint32(l2-9){goto X
}
cA= *_i32(a,uint32(d)+28)
cB=Fn14085(m)
a=m.M
if cA==cB{goto Y
}
cC= *_i32(a,uint32(d)+32)
cD=Fn14086(m)
a=m.M
if cC==cD{goto Z
}
ak=1
al=0
am=Fn14087(m,al,al)
a=m.M
if am<=al{s=ak
t=r
u=G
goto f
}
an=Fn11465(m,am,4,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
bn=Fn14087(m,am,an)
a=m.M
if bn<=0{ap=ak
aq=r
ar=G
goto q
}
cF= *_i32(a,uint32(d)+32)
ao=an
bo=bn
aa:cG= *_i32(a,uint32(ao))
if cG!=cF{goto ab
}
ap=8
aq=16
ar=32
q:Fn11415(m,an)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
s=ap
t=aq
u=ar
f:switch l2{case 0:goto ac
case 1:goto ad
case 2:goto ae
case 3:goto af
case 4:goto ag
case 5:goto ah
case 6:goto ai
case 7:goto aj
case 8:goto ak
case 9:goto al
case 10:goto am
case 11:goto an
case 12:goto ao
case 13:goto ap
case 14:goto aq
case 15:goto ar
case 16,17:goto as
default:}
bz=0
Fn10898(m,bz,2,8796039,bz)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
*_i32(a,uint32(l5)+8)=2
b:m.G0=b+224
d:m.G0=e+160
return
z: *_i32(a,uint32(l5)+8)=2
goto d
c:m.T0[l3].(func(*base.Module,int32,int32))(m,l4,l5)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto d
at:bG= *_i32(a,uint32(K)+104)
i=bG
goto g
B:bF=int32(*_u8(a,uint32(K)))
if bF!=1{goto at
}
goto C
D:N=i+21
o=az
O=6
p=aA
au:P=int32(*_u8(a,uint32(o)))
if P==0{x=o
y=p
goto h
}
if O==0{x=o
y=p
goto h
}
if p!=P{goto av
}
aw:Q=1
aB=o+Q
aC=int32(*_u8(a,uint32(N)))
if aC!=0{N=N+Q
o=aB
O=O-Q
p=aC
goto au
}
aD=aB
goto E
av:bH=Fn37838(m,p)
a=m.M
bI=Fn37838(m,P)
a=m.M
if bH!=bI{x=o
y=p
goto h
}
goto aw
G:V=1
aJ=aG-V
if aJ!=0{T=T+V
U=U+V
aG=aJ
goto F
}
W=S
goto m
a:return
r:b9=int32(*_u8(a,uint32(c)+4))
if b9&64!=0{goto s
}
ca= *_i32(a,uint32(c))
a4=ca-1
*_i32(a,uint32(c))=a4
if a4!=0{goto s
}
Fn11415(m,c)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
s:cc=27992744
a5= *(*int32)(unsafe.Add(a,_consts[11]))
*(*int32)(unsafe.Add(a,_consts[11]))=0
cd=27992740
a6= *(*int32)(unsafe.Add(a,_consts[12]))
*(*int32)(unsafe.Add(a,_consts[12]))=9440401
g=Fn5849(m,l0,l1,1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
a7=g+21
cf= *_i32(a,uint32(g)+16)
a8=Fn13251(m,j+40,a7,cf-1)
a=m.M
if a8!=0{goto ax
}
ck= *_i32(a,uint32(g)+16)
cl=Fn13251(m,j+96,a7,ck-1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[11]))=a5
*(*int32)(unsafe.Add(a,_consts[12]))=a6
cm= *_i32(a,uint32(g)+4)
ba=cm&64
if cl!=0{goto ay
}
if ba!=0{goto t
}
cp= *_i32(a,uint32(g))
bd=cp-1
*_i32(a,uint32(g))=bd
if bd!=0{goto t
}
Fn11415(m,g)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
t:if 7<=uint32(l2-9){goto az
}
aA: *_i32(a,uint32(l5)+8)=2
goto d
O:aW=j+96
bB= *_i64(a,uint32(c)+8)
if bB==0{goto aB
}
at=bB
aC:af= *_i32(a,uint32(aW)+16)
b3= *_i32(a,uint32(aW)+12)
aX= *_i32(a,uint32(af+(b3|base.I32_wrap_i64(at))<<2))
if aX== -1{goto aD
}
ag=aX+af
aY= *_i32(a,uint32(ag)+24)
if aY==c{ai=ag
goto u
}
C=ag
D=aY
aE:en= *_i64(a,uint32(C)+16)
if en!=at{goto k
}
if D==0{goto k
}
aZ= *_i32(a,uint32(D)+16)
b4= *_i32(a,uint32(c)+16)
if aZ!=b4{goto k
}
b5=Fn37983(m,D+20,c+20,aZ)
a=m.M
if b5==0{ai=C
goto u
}
k:a0= *_i32(a,uint32(C)+12)
if a0== -1{goto aF
}
ah=a0+af
a1= *_i32(a,uint32(ah)+24)
if a1!=c{C=ah
D=a1
goto aE
}
ai=ah
u:aj=ai
v:if aj==0{goto r
}
b6=int32(*_u8(a,uint32(c)+4))
if b6&64!=0{goto w
}
b7= *_i32(a,uint32(c))
a2=b7-1
*_i32(a,uint32(c))=a2
if a2!=0{goto w
}
Fn11415(m,c)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
w:if uint32(l2-9)<=6{goto aG
}
a3=16895
*_i32(a,uint32(e)+40)=a3
*_i64(a,uint32(e)+64)=0
q=0
E=a3
F=j+212
goto j
I:bU= *_i32(a,uint32(c)+16)
aN=Fn13251(m,Y,c+21,bU-1)
a=m.M
if aN==0{goto r
}
Z= *_i32(a,uint32(aN))
bV=int32(*_u8(a,uint32(c)+4))
if bV&64!=0{f=Z
goto e
}
bW= *_i32(a,uint32(c))
aO=bW-1
*_i32(a,uint32(c))=aO
if aO==0{aV=Z
goto P
}
f=Z
goto e
J:ei=Fn13772(m,c)
a=m.M
ej= *_i64(a,uint32(c)+8)
as=ej
goto K
L:B=0
goto p
N:B=0
goto p
aB:el=Fn13772(m,c)
a=m.M
em= *_i64(a,uint32(c)+8)
at=em
goto aC
aD:aj=0
goto v
aF:aj=0
goto v
aG: *_i32(a,uint32(l5)+8)=3
goto d
ax:cg= *_i32(a,uint32(a8))
*(*int32)(unsafe.Add(a,_consts[11]))=a5
*(*int32)(unsafe.Add(a,_consts[12]))=a6
ch=int32(*_u8(a,uint32(g)+4))
if ch&64!=0{goto x
}
ci= *_i32(a,uint32(g))
a9=ci-1
*_i32(a,uint32(g))=a9
if a9!=0{goto x
}
Fn11415(m,g)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
x:if 6<uint32(l2-9){f=cg
goto e
}
*_i32(a,uint32(l5)+8)=3
goto d
ay:if ba!=0{goto y
}
cn= *_i32(a,uint32(g))
bb=cn-1
*_i32(a,uint32(g))=bb
if bb!=0{goto y
}
Fn11415(m,g)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
y:if!(uint32(l2-9)<=6){bc=16895
*_i32(a,uint32(e)+40)=bc
*_i64(a,uint32(e)+64)=0
q=0
E=bc
F=j+212
goto j
}
*_i32(a,uint32(l5)+8)=3
goto d
az: *_i32(a,uint32(e)+4)=l0
be=9266079
if l2==16{goto aH
}
bf=9844351
aI:if l2==8{goto aJ
}
bg=bf
aK: *_i32(a,uint32(e))=bg
Fn10898(m,0,2,8613531,e)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto aA
aH:bf=be
goto aI
aJ:bg=be
goto aK
Q:eo=int64(*_u32(a,uint32(f)))
*_i64(a,uint32(e)+64)=eo
cu= *_i32(a,uint32(f)+16)
cv= *_i32(a,uint32(f)+108)
if cv!=0{goto aL
}
bh=32768
aM:bi=cu&511|bh
*_i32(a,uint32(e)+40)=bi
q=f
E=bi
F=f+4
goto j
aL:bh=40960
goto aM
R:bl=bj|57344
*_i32(a,uint32(e)+40)=bl
bm=bl
goto S
T: *_i32(a,uint32(e)+40)=E&65389
goto U
V:ep=int64(*_u16(a,uint32(q)+120))
*_i64(a,uint32(e)+24)=ep
goto W
X:s=1
t=r
u=G
goto f
Y:s=64
t=128
u=256
goto f
Z:s=8
t=16
u=32
goto f
ab:bp=bo-1
if bp!=0{ao=ao+4
bo=bp
goto aa
}
ap=ak
aq=r
ar=G
goto q
as:by=Fn13254(m)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(l5)+8)=775
*_i32(a,uint32(l5))=by
h=4
*_i32(a,uint32(b)+216)=h
*_i32(a,uint32(b)+200)=h
*_i32(a,uint32(b)+184)=h
*_i32(a,uint32(b)+168)=h
*_i32(a,uint32(b)+152)=h
*_i32(a,uint32(b)+136)=h
ey= *_i64(a,uint32(d))
*_i64(a,uint32(b)+208)=ey
ez= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+192)=ez
eA=int64(*_u32(a,uint32(d)+24))
*_i64(a,uint32(b)+176)=eA
eB= *_i64(a,uint32(d)+16)
*_i64(a,uint32(b)+160)=eB
eC=int64(*_u32(a,uint32(d)+28))
*_i64(a,uint32(b)+144)=eC
eD=int64(*_u32(a,uint32(d)+32))
*_i64(a,uint32(b)+128)=eD
eE= *_i64(a,uint32(d)+40)
*_i32(a,uint32(b)+120)=h
*_i64(a,uint32(b)+112)=eE
*_i32(a,uint32(b)+104)=h
*_i32(a,uint32(b)+88)=h
*_i32(a,uint32(b)+72)=h
*_i32(a,uint32(b)+56)=h
*_i32(a,uint32(b)+40)=h
eF= *_i64(a,uint32(d)+48)
*_i64(a,uint32(b)+96)=eF
eG= *_i64(a,uint32(d)+72)
*_i64(a,uint32(b)+80)=eG
eH= *_i64(a,uint32(d)+88)
*_i64(a,uint32(b)+64)=eH
eI= *_i64(a,uint32(d)+104)
*_i64(a,uint32(b)+48)=eI
eJ=int64(*_i32(a,uint32(d)+56))
*_i64(a,uint32(b)+32)=eJ
eK= *_i64(a,uint32(d)+64)
*_i32(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=eK
c2=Fn13301(m,by,b+208)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *_i32(a,uint32(l5))
c5=Fn13301(m,c4,b+192)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7= *_i32(a,uint32(l5))
c8=Fn13301(m,c7,b+176)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da= *_i32(a,uint32(l5))
db=Fn13301(m,da,b+160)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd= *_i32(a,uint32(l5))
de=Fn13301(m,dd,b+144)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *_i32(a,uint32(l5))
dh=Fn13301(m,dg,b+128)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj= *_i32(a,uint32(l5))
dk=Fn13301(m,dj,b+112)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *_i32(a,uint32(l5))
dn=Fn13301(m,dm,b+96)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
dp= *_i32(a,uint32(l5))
dq=Fn13301(m,dp,b+80)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds= *_i32(a,uint32(l5))
dt=Fn13301(m,ds,b- -64)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
dv= *_i32(a,uint32(l5))
dw=Fn13301(m,dv,b+48)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
dy= *_i32(a,uint32(l5))
dz=Fn13301(m,dy,b+32)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB= *_i32(a,uint32(l5))
dC=Fn13301(m,dB,b+16)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *_i32(a,uint32(l5))
dF=Fn13293(m,dE,8438497,3,b+208)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH= *_i32(a,uint32(l5))
dI=Fn13293(m,dH,8699406,3,b+192)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK= *_i32(a,uint32(l5))
dL=Fn13293(m,dK,8972887,4,b+176)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
dN= *_i32(a,uint32(l5))
dO=Fn13293(m,dN,8807834,5,b+160)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
dQ= *_i32(a,uint32(l5))
dR=Fn13293(m,dQ,9016816,3,b+144)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT= *_i32(a,uint32(l5))
dU=Fn13293(m,dT,9019853,3,b+128)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW= *_i32(a,uint32(l5))
dX=Fn13293(m,dW,8438469,4,b+112)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ= *_i32(a,uint32(l5))
d0=Fn13293(m,dZ,8872313,4,b+96)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
d2= *_i32(a,uint32(l5))
d3=Fn13293(m,d2,8929893,5,b+80)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
d5= *_i32(a,uint32(l5))
d6=Fn13293(m,d5,8929620,5,b- -64)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8= *_i32(a,uint32(l5))
d9=Fn13293(m,d8,8929883,5,b+48)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
eb= *_i32(a,uint32(l5))
ec=Fn13293(m,eb,8869383,7,b+32)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee= *_i32(a,uint32(l5))
ef=Fn13293(m,ee,8572928,6,b+16)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
goto b
ar: *_i32(a,uint32(l5)+8)=3
goto b
aq:c0= *_i32(a,uint32(d)+24)
if c0&61440==40960{goto aN
}
bx=2
aO: *_i32(a,uint32(l5)+8)=bx
goto b
ap:cZ= *_i32(a,uint32(d)+24)
if cZ&61440==16384{goto aP
}
bw=2
aQ: *_i32(a,uint32(l5)+8)=bw
goto b
ao:cY= *_i32(a,uint32(d)+24)
if cY&61440==32768{goto aR
}
bv=2
aS: *_i32(a,uint32(l5)+8)=bv
goto b
an:bs= *_i32(a,uint32(d)+24)
if bs&61440==16384{goto aT
}
bt=3
aU:if bs&s!=0{goto aV
}
bu=2
aW: *_i32(a,uint32(l5)+8)=bu
goto b
am:cX= *_i32(a,uint32(d)+24)
if cX&u!=0{goto aX
}
br=2
aY: *_i32(a,uint32(l5)+8)=br
goto b
al:cW= *_i32(a,uint32(d)+24)
if cW&t!=0{goto aZ
}
bq=2
a0: *_i32(a,uint32(l5)+8)=bq
goto b
ak:cI= *_i32(a,uint32(d)+24)
H=cI&61440
if H==40960{goto a1
}
if H!=32768{goto a2
}
w=Fn11437(m)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ=0
*_u8(a,uint32(w)+24)=uint8(cQ)
*_i64(a,uint32(w)+16)=7308332182123053060
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
*_i32(a,uint32(l5)+8)=262
*_i32(a,uint32(l5))=w
goto b
aj:ex= *_i64(a,uint32(d)+104)
*_i32(a,uint32(l5)+8)=4
*_i64(a,uint32(l5))=ex
goto b
ai:ew= *_i64(a,uint32(d)+88)
*_i32(a,uint32(l5)+8)=4
*_i64(a,uint32(l5))=ew
goto b
ah:ev= *_i64(a,uint32(d)+72)
*_i32(a,uint32(l5)+8)=4
*_i64(a,uint32(l5))=ev
goto b
ag:eu=int64(*_u32(a,uint32(d)+32))
*_i32(a,uint32(l5)+8)=4
*_i64(a,uint32(l5))=eu
goto b
af:et=int64(*_u32(a,uint32(d)+28))
*_i32(a,uint32(l5)+8)=4
*_i64(a,uint32(l5))=et
goto b
ae:es= *_i64(a,uint32(d)+48)
*_i32(a,uint32(l5)+8)=4
*_i64(a,uint32(l5))=es
goto b
ad:er= *_i64(a,uint32(d)+8)
*_i32(a,uint32(l5)+8)=4
*_i64(a,uint32(l5))=er
goto b
ac:eq=int64(*_u32(a,uint32(d)+24))
*_i32(a,uint32(l5)+8)=4
*_i64(a,uint32(l5))=eq
goto b
a1:v=Fn11437(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK=0
*_u8(a,uint32(v)+24)=uint8(cK)
*_i64(a,uint32(v)+16)=7741240722073845764
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=94489280513
*_i32(a,uint32(l5)+8)=262
*_i32(a,uint32(l5))=v
goto b
a3: *_i32(a,uint32(b))=H
Fn10898(m,0,8,9514627,b)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
n=Fn11437(m)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(n)+16)=7
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
cT=0
*_u8(a,uint32(n)+27)=uint8(cT)
*_i32(a,uint32(l5)+8)=262
*_i32(a,uint32(l5))=n
cU= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(n)+20)=cU
cV= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(n)+23)=cV
goto b
a2:if H!=16384{goto a3
}
l=Fn11436(m)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
*_i32(a,uint32(l)+16)=3
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
cM=0
*_u8(a,uint32(l)+23)=uint8(cM)
*_i32(a,uint32(l5)+8)=262
*_i32(a,uint32(l5))=l
cN=int32(*(*uint16)(unsafe.Add(a,_consts[15])))
*_u16(a,uint32(l)+20)=uint16(cN)
cO=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
*_u8(a,uint32(l)+22)=uint8(cO)
goto b
aZ:bq=3
goto a0
aX:br=3
goto aY
aT:bt=2
goto aU
aV:bu=bt
goto aW
aR:bv=3
goto aS
aP:bw=3
goto aQ
aN:bx=3
goto aO
}
func Fn5738(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,cj,b,ck,cl,cm,cn,co,cp,cq,cr,cs,aS,ct,cu,cv int32
var cw,cx,g,cy,cz,cA,cB,cC,cD,cE,cF,aT,ah,aU,ai,aj int32
var cG,aV,cH,o,c,f,ak,E,cI,aW,F,h,G,aX,aY,al int32
var p,am,y,aZ,an,a0,a1,H,I,a2,a3,cJ,a4,a5,ao,q int32
var ap,z,a6,aq,a7,a8,J,K,a9,ba,cK,ar,cL,cM,cN,bb int32
var bc,bd,as,r,at,A,be,au,bf,bg,L,N,bh,bi,cO,cP int32
var bj,s,cQ,cR,cS,av,cT,bk,i,aw,cU,bl,n,O,cV,bm int32
var bn,cW,cX,bo,bp,bq,br,bs,cY,cZ,c0,j,c1,bt,c2,t int32
var c3,c4,c5,c6,c7,c8,bu,c9,bv,bw,da,db,dc,bx,dd,by int32
var de,P,bz,ax,df,bA,bB,dg,bC,dh,di,B,k,Q,R,ay int32
var dj,C,dk,bD,dl,dm,dn,do,bE,bF,dp,bG,dq,dr,ds,dt int32
var du,dv,bH,dw,bI,dx,dy,dz,dA,bJ,dB,S,dC,dD,dE,az int32
var dF,bK,dG,bL,dH,dI,D,u,dJ,v,dK,dL,dM,dN,dO,dP int32
var dQ,dR,dS,dT,dU,dV,bM,bN,bO,T,bP,dW,bQ,bR,dX,bS int32
var dY,U,aA,V,bT,dZ,l,d0,d1,aB,bU,bV,W,bW,d2,d3 int32
var bX,d4,d5,d6,bY,X,bZ,w,e,d7,aC,Y,d8,aD,aE,d9 int32
var ea,eb,b0,aF,aG,aH,aI,ec,ed,ee,ef,eg,eh,b1,ei,ej int32
var b2,ek,el,aJ,em,en,b3,b4,aK,eo,ep,eq,er,es,et,eu int32
var ev,ew,ex,ey,aL,ez,eA,Z,aa,eB,b5,eC,eD,eE,b6,b7 int32
var eF,aM,ab,eG,b8,ac,b9,eH,ad,eI,ca,cb,eJ,eK,eL,eM int32
var cc,cd,eN,eO,eP,aN,eQ,ce,cf,eR,cg,ch,eS,eT,aO,eU int32
var aP,aQ,eV,eW,ae,eX,af,ag,eY,eZ,e0,e1,e2,e3 int32
var x,aR,ci int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_=cu,c5,du,dK,dM,dO,dQ,dU,ea,ei,et,ev,eK,eO
d=0
x=0
cj=m.G0
b=cj-272
m.G0=b
*_i32(a,uint32(b)+268)=d
*_i64(a,uint32(b)+256)=x
*_i64(a,uint32(b)+248)=x
*_i64(a,uint32(b)+240)=x
*_i64(a,uint32(b)+232)=x
*_i64(a,uint32(b)+224)=x
*_i64(a,uint32(b)+216)=x
*_i32(a,uint32(b)+188)=d
*_i32(a,uint32(b)+184)=d
*_i32(a,uint32(b)+176)=d
*_i32(a,uint32(b)+168)=d
ck= *(*int32)(unsafe.Add(a,_consts[17]))
cl=Fn37997(m,ck)
a=m.M
*_i32(a,uint32(b)+164)=d
cm= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+112))=b+268
*_i32(a,uint32(b+116))=b+216
*_i32(a,uint32(b+120))=b+196
*_i32(a,uint32(b)+96)=b+164
*_i32(a,uint32(b)+100)=b+188
*_i32(a,uint32(b)+104)=b+168
*_i32(a,uint32(b)+108)=b+184
cn=Fn11538(m,cm,9600974,b+96)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn== -1{goto b
}
Fn5844(m)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(b)+164)
cr=Fn5852(m,cq,b+192)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr!=0{goto E
}
g= *(*int32)(unsafe.Add(a,_consts[18]))
if g==0{goto b
}
cy= *(*int32)(unsafe.Add(a,_consts[19]))
if cy==0{goto b
}
cz=Fn37990(m,g,9196094)
a=m.M
if cz==0{goto c
}
cA=Fn37990(m,g,9182133)
a=m.M
if cA==0{goto c
}
cB=Fn37990(m,g,9291830)
a=m.M
if cB==0{goto c
}
cC=Fn37990(m,g,9319906)
a=m.M
if cC==0{goto c
}
cD=Fn37990(m,g,9211646)
a=m.M
if cD==0{goto c
}
cE=Fn37990(m,g,9276632)
a=m.M
if cE==0{goto c
}
cF=Fn37990(m,g,9180822)
a=m.M
if cF!=0{goto b
}
c:aT= *(*int32)(unsafe.Add(a,_consts[7]))
if aT!=0{o=aT
goto h
}
ah=0
aU= *(*int32)(unsafe.Add(a,_consts[8]))
if aU==ah{o=ah
goto h
}
ai=aU
F:aj= *_i32(a,uint32(ai)+12)
if aj!=0{goto G
}
H:aV= *_i32(a,uint32(ai)+32)
if aV!=0{ai=aV
goto F
}
o=ah
h:if o==0{goto b
}
c=o+20
f= *_i32(a,uint32(o)+16)
ak=0
if f==ak{F=ak
goto q
}
E=f
I:cI=int32(*_u8(a,uint32(E+(c-1))))
if 47!=cI{goto J
}
F=c+E-1
q:if F!=0{goto K
}
h=c
L:switch cl-3{case 0:goto M
default:case 5:goto N
case 6:goto O
}
d:P= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+180)=P
bz=Fn38006(m,P,h)
a=m.M
if bz==0{goto b
}
ax=c-h+f+bz
df=Fn37997(m,P)
a=m.M
bA=df+(P-ax)
bB=Fn11472(m,ax,bA)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(b)+172)=bB
bC= *_i32(a,uint32(b)+180)
dh=Fn11472(m,bC,ax-bC)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
B=bB
k=bA
Q=dh
R=d
ay=1
r:dj= *_i32(a,uint32(b)+216)
if dj==0{D=B
u=k
goto e
}
C=Fn11462(m,(k+28)&-8)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
*_i32(a,uint32(C)+16)=k
*_i64(a,uint32(C)+8)=0
*_i64(a,uint32(C))=94489280513
bD=C+20
if k!=0{goto P
}
Q:dl=0
*_u8(a,uint32(bD+k))=uint8(dl)
*_i32(a,uint32(b)+152)=262
*_i32(a,uint32(b)+144)=C
Fn11415(m,B)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
*_i32(a,uint32(b)+252)=1
*_i32(a,uint32(b)+244)=b+144
*_i32(a,uint32(b)+240)=b+128
dn=Fn12021(m,b+216,b+196)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
bE=int32(*_u8(a,uint32(b)+153))
if dn== -1{goto R
}
if bE&255==0{goto s
}
bH= *_i32(a,uint32(b)+144)
dw= *_i32(a,uint32(bH))
bI=dw-1
*_i32(a,uint32(bH))=bI
if bI!=0{goto s
}
dx= *_i32(a,uint32(b)+144)
Fn11415(m,dx)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
s:dz=int32(*_u8(a,uint32(b)+136))
switch dz-2{case 0,1:goto S
default:case 4:goto T
}
Fn13803(m,b+128)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT= *(*int32)(unsafe.Add(a,_consts[20]))
dU=Fn11991(m,dT,0,8905556,0)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
i:bM=0
af=bM
ag=bM
j:if ay==0{goto U
}
t:Fn11415(m,Q)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
Fn11415(m,af)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2= *(*int32)(unsafe.Add(a,_consts[21]))
if ag|e2!=0{goto b
}
Fn11995(m)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
b:m.G0=b+272
return
a:return
E:aS= *_i32(a,uint32(b)+192)
if aS==0{goto b
}
*_i32(a,uint32(b)+80)=aS
ct= *(*int32)(unsafe.Add(a,_consts[20]))
cu=Fn11991(m,ct,0,8635152,b+80)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(b)+192)
Fn11415(m,cw)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
goto b
V:cH= *_i32(a,uint32(aj)+104)
o=cH
goto h
G:cG=int32(*_u8(a,uint32(aj)))
if cG!=1{goto V
}
goto H
J:aW=E-1
if aW!=0{E=aW
goto I
}
F=ak
goto q
K:h=F+1
goto L
f:cP=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if cP!=0{goto W
}
j=Fn11080(m,9300243,11)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if j==0{goto b
}
bt=Fn38006(m,j,h)
a=m.M
if bt==0{goto X
}
t=Fn11080(m,9241924,9)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(b)+180)=t
if t!=0{goto Y
}
c7=Fn11471(m,j)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(b)+180)=c7
bu=Fn11472(m,9844351,0)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(b)+172)=bu
bv=bu
bw=d
Z:da=Fn11472(m,j,c+f-(j+h)+bt)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
Fn11415(m,j)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
B=bv
k=bw
Q=da
R=1
ay=d
goto r
O:bb= *(*int32)(unsafe.Add(a,_consts[17]))
bc=9072620
bd=int32(*_u8(a,uint32(bb)))
if bd==0{goto aa
}
as=bb+1
r=bc
at=8
A=bd
ab:be=int32(*_u8(a,uint32(r)))
if A!=be{L=r
N=A
goto k
}
if be==0{L=r
N=A
goto k
}
if at==0{L=r
N=A
goto k
}
au=1
bf=r+au
bg=int32(*_u8(a,uint32(as)))
if bg!=0{as=as+au
r=bf
at=at-au
A=bg
goto ab
}
L=bf
N=0
k:bh=L
bi=N
ac:cO=int32(*_u8(a,uint32(bh)))
if bi-cO!=0{goto d
}
goto f
M:ar= *(*int32)(unsafe.Add(a,_consts[17]))
cL=int32(*_u8(a,uint32(ar)))
if cL!=99{goto d
}
cM=int32(*_u8(a,uint32(ar)+1))
if cM!=103{goto d
}
cN=int32(*_u8(a,uint32(ar)+2))
if cN==105{goto f
}
goto d
N:G= *(*int32)(unsafe.Add(a,_consts[17]))
aX=8817747
aY=int32(*_u8(a,uint32(G)))
if aY==0{goto ad
}
al=G+1
p=aX
am=7
y=aY
ae:aZ=int32(*_u8(a,uint32(p)))
if y!=aZ{H=p
I=y
goto l
}
if aZ==0{H=p
I=y
goto l
}
if am==0{H=p
I=y
goto l
}
an=1
a0=p+an
a1=int32(*_u8(a,uint32(al)))
if a1!=0{al=al+an
p=a0
am=am-an
y=a1
goto ae
}
H=a0
I=0
l:a2=H
a3=I
af:cJ=int32(*_u8(a,uint32(a2)))
if a3-cJ==0{goto f
}
a4=8817738
a5=int32(*_u8(a,uint32(G)))
if a5==0{goto ag
}
ao=G+1
q=a4
ap=7
z=a5
ah:a6=int32(*_u8(a,uint32(q)))
if z!=a6{J=q
K=z
goto m
}
if a6==0{J=q
K=z
goto m
}
if ap==0{J=q
K=z
goto m
}
aq=1
a7=q+aq
a8=int32(*_u8(a,uint32(ao)))
if a8!=0{ao=ao+aq
q=a7
ap=ap-aq
z=a8
goto ah
}
J=a7
K=0
m:a9=J
ba=K
ai:cK=int32(*_u8(a,uint32(a9)))
if ba-cK!=0{goto d
}
goto f
ad:a2=aX
a3=0
goto af
ag:a9=a4
ba=0
goto ai
aa:bh=bc
bi=0
goto ac
aj:by=1
*_i32(a,uint32(b)+72)=by
*_i64(a,uint32(b)+64)= -4294967295
Fn13872(m,by,9513995,b- -64)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ak: *_i32(a,uint32(b)+56)=i
*_i32(a,uint32(b)+52)=n
bx=1
*_i32(a,uint32(b)+48)=bx
Fn13872(m,bx,9513995,b+48)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
W:bj= *(*int32)(unsafe.Add(a,_consts[23]))
s=Fn13251(m,bj,9300243,11)
a=m.M
if s==0{goto b
}
cQ=int32(*_u8(a,uint32(s)+8))
if cQ!=6{goto b
}
cR= *_i32(a,uint32(s))
cS=Fn38006(m,cR+20,h)
a=m.M
if cS==0{goto b
}
av=Fn13251(m,bj,9241924,9)
a=m.M
if av==0{goto u
}
cT=int32(*_u8(a,uint32(av)+8))
if cT!=6{goto u
}
bk= *_i32(a,uint32(av))
i= *_i32(a,uint32(bk)+16)
aw=Fn11472(m,bk+20,i)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(b)+172)=aw
bl= *_i32(a,uint32(s))
n= *_i32(a,uint32(bl)+16)
aR=base.I64_extend_i32_u(n)+base.I64_extend_i32_u(i)
if 4294967296<=uint64(aR){goto ak
}
if aR==4294967295{goto aj
}
O=Fn11462(m,base.I32_wrap_i64(aR)+1)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if n==0{goto v
}
if n==0{goto v
}
base.MemoryCopy(m,O,bl+20,n)
v:if i==0{goto w
}
if i==0{goto w
}
base.MemoryCopy(m,O+n,aw,i)
w:bm=0
*_u8(a,uint32(O+n+i))=uint8(bm)
bo=aw
bp=O
bq=i
br=bm
al: *_i32(a,uint32(b)+180)=bp
bs= *_i32(a,uint32(s))
cY= *_i32(a,uint32(bs)+16)
cZ=Fn11472(m,bs+20,cY)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
B=bo
k=bq
Q=cZ
R=1
ay=br
goto r
u:bn=Fn11472(m,9844351,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(b)+172)=bn
cX= *_i32(a,uint32(s))
bo=bn
bp=cX+20
bq=d
br=1
goto al
X:Fn11415(m,j)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto b
Y: *_i32(a,uint32(b)+172)=t
c4=Fn37997(m,t)
a=m.M
*_i32(a,uint32(b)+36)=t
*_i32(a,uint32(b)+32)=j
c5=Fn13850(m,b+180,0,8606821,b+32)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
bv=t
bw=c4
goto Z
x:Z=0
aa=Fn5892(m,c,f,Z,Z,Z)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if aa!=0{goto am
}
an:eD= *_i32(a,uint32(b)+184)
Fn5739(m,aa,c,eD)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
ae=Z
n:Fn11415(m,e)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
af=X
ag=ae
goto j
o:Fn11415(m,aC)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
aD= *_i32(a,uint32(b)+168)
if aD!=0{goto ao
}
*_i32(a,uint32(b)+172)=8693426
aF=10
aG=0
y:aH=0
aI=Fn5892(m,c,f,aH,aH,aH)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if aI!=0{goto ap
}
aq:eg= *_i32(a,uint32(b)+184)
Fn5739(m,aI,c,eg)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ar:aL=0
if aG==aL{af=Y
ag=aL
goto j
}
ez= *_i32(a,uint32(b)+172)
Fn11415(m,ez)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
af=Y
ag=aL
goto j
as:bN=1
bO=u-bN
T=D+bN
bP=Fn13251(m,27992512,c,f)
a=m.M
if bP==0{goto at
}
bQ=bP
au:bR=0
dX= *_i32(a,uint32(bQ))
bS=dX+40
dY=Fn13251(m,bS,T,bO)
a=m.M
if dY!=0{bY=bR
goto av
}
U=bR
aA=bO
V=d
bT=d
aw:dZ=Fn37997(m,T)
a=m.M
l=Fn37984(m,T,47,dZ+1)
a=m.M
if U!=0{goto ax
}
if l!=0{goto ay
}
if V==0{goto z
}
d1=47
*_u8(a,uint32(V))=uint8(d1)
z:bY=0
av:X=bY
bZ=0
w=u
az:e= *_i32(a,uint32(b)+172)
switch w{case 0:aC=e
Y=X
goto o
case 1:goto aA
default:goto x
}
S:dJ=m.G0
v=dJ-16
m.G0=v
*_i32(a,uint32(v)+4)=26
*_i64(a,uint32(v)+8)=403
*_i32(a,uint32(v))=9067946
dK=Fn11073(m,0,v)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM=Fn11074(m)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO=Fn10962(m,9606603,80)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
dQ=Fn10962(m,9338838,35)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
m.G0=v+16
goto i
e:if u!=0{goto as
}
aC=D
Y=0
goto o
P:base.MemoryCopy(m,bD,B,k)
goto Q
R:if bE&255==0{goto A
}
bF= *_i32(a,uint32(b)+144)
dp= *_i32(a,uint32(bF))
bG=dp-1
*_i32(a,uint32(bF))=bG
if bG!=0{goto A
}
dq= *_i32(a,uint32(b)+144)
Fn11415(m,dq)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
A:ds= *(*int32)(unsafe.Add(a,_consts[21]))
if ds!=0{goto i
}
dt= *(*int32)(unsafe.Add(a,_consts[20]))
du=Fn11991(m,dt,0,8812196,0)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto i
T:dA= *_i32(a,uint32(b)+240)
bJ= *_i32(a,uint32(dA))
dB= *_i32(a,uint32(bJ)+16)
S=Fn11472(m,bJ+20,dB)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
*_i32(a,uint32(b)+172)=S
dD= *_i32(a,uint32(b)+240)
dE= *_i32(a,uint32(dD))
az= *_i32(a,uint32(dE)+16)
dF=int32(*_u8(a,uint32(b)+137))
if dF==0{D=S
u=az
goto e
}
bK= *_i32(a,uint32(b)+128)
dG= *_i32(a,uint32(bK))
bL=dG-1
*_i32(a,uint32(bK))=bL
if bL!=0{D=S
u=az
goto e
}
dH= *_i32(a,uint32(b)+128)
Fn11415(m,dH)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
D=S
u=az
goto e
at:dW=Fn13251(m,27992888,c,f)
a=m.M
bQ=dW
goto au
aB:d3=47
*_u8(a,uint32(l))=uint8(d3)
bX=W+1
d4=Fn11472(m,l,bX)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6=0
*_u8(a,uint32(l))=uint8(d6)
X=d4
bZ=bX
w=aB-W
goto az
B:bV=0
*_u8(a,uint32(l))=uint8(bV)
W=Fn37997(m,l+1)
a=m.M
bW=aB+(W^ -1)
d2=Fn13251(m,bS,T,bW)
a=m.M
if d2==bV{U=l
aA=bW
V=bU
bT=W
goto aw
}
goto aB
ax:d0=47
*_u8(a,uint32(U))=uint8(d0)
if l==0{goto z
}
aB=aA+bT+1
bU=U
goto B
ay:aB=aA
bU=V
goto B
aA:d7=int32(*_u8(a,uint32(e)))
if d7!=47{goto x
}
aC=e
Y=X
goto o
ao:aE= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b)+172)=aE
d9=int32(*_u8(a,uint32(aE)))
if d9==47{aF=aD
aG=0
goto y
}
*_i32(a,uint32(b)+16)=aE
ea=Fn13850(m,b+172,0,8609774,b+16)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
b0=1
aF=aD+b0
aG=b0
goto y
aC: *_i32(a,uint32(b)+148)=30
*_i64(a,uint32(b)+152)=301
*_i32(a,uint32(b)+144)=8406378
b1=0
ei=Fn11073(m,b1,b+144)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
b2=0
if R==b2{goto aD
}
b3=b1
b4=b2
aE: *_i64(a,uint32(b)+152)=0
aK= *_i32(a,uint32(b)+180)
eo=Fn37997(m,aK)
a=m.M
ep=int32(*_u8(a,uint32(eo+aK-1)))
*_i32(a,uint32(b))=aK
eq= *_i32(a,uint32(b)+172)
*_i32(a,uint32(b)+4)=eq+base.B2i32(ep==47)
er=Fn13850(m,b+144,4096,8606760,b)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
*_i32(a,uint32(b)+148)=er
if R==0{goto aF
}
aG:et=Fn11073(m,0,b+144)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev=Fn11074(m)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
ex= *_i32(a,uint32(b)+144)
Fn11415(m,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
goto ar
ap:ed= *_i32(a,uint32(b)+172)
ee=Fn5898(m,aI,ed,aF,0)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if ee!=0{goto aC
}
goto aq
aD:ek= *_i32(a,uint32(b)+180)
el=Fn38006(m,ek,h)
a=m.M
aJ=el+(c-h)+f
em=int32(*_u8(a,uint32(aJ)))
en=0
*_u8(a,uint32(aJ))=uint8(en)
b3=aJ
b4=em
goto aE
aF: *_u8(a,uint32(b3))=uint8(b4)
goto aG
aH:b6= *_i32(a,uint32(b)+268)
if b6==0{goto g
}
b7= *_i32(a,uint32(b6))
eF= *_i32(a,uint32(b7)+24)
if eF==0{goto g
}
aM=0
if w==aM{ac=aM
goto C
}
ab=w
aI:eG=int32(*_u8(a,uint32(ab+(e-1))))
if 46!=eG{goto aJ
}
ac=e+ab-1
C:if ac==0{goto g
}
b9=ac+1
eH=Fn37997(m,b9)
a=m.M
ad=Fn13251(m,b7,b9,eH)
a=m.M
if ad==0{goto g
}
eI=int32(*_u8(a,uint32(ad)+8))
switch eI-4{case 0:goto aK
default:case 2:goto aL
}
cd=0
eN= *(*int32)(unsafe.Add(a,_consts[20]))
eO=Fn11991(m,eN,0,9025653,cd)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
ae=cd
goto n
am:b5=Fn5898(m,aa,e,w,0)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
if b5!=0{goto aH
}
goto an
p:eV=Fn5740(m,aa,b5,aP,aQ,e,w,c,Q,bZ)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
ae=eV
goto n
g:aN=b+176
eQ=Fn37997(m,e)
a=m.M
ce=Fn37984(m,e,46,eQ+1)
a=m.M
if ce==0{goto aM
}
cf=ce+1
eR=Fn37997(m,cf)
a=m.M
cg=Fn13251(m,27992776,cf,eR)
a=m.M
if cg==0{goto aN
}
ch= *_i32(a,uint32(cg))
eS= *_i32(a,uint32(ch))
*_i32(a,uint32(aN))=eS
eT=int32(*_i8(a,uint32(ch)+8))
aO=eT
D:eU= *_i32(a,uint32(b)+176)
aP=eU
aQ=aO
goto p
aJ:b8=ab-1
if b8!=0{ab=b8
goto aI
}
ac=aM
goto C
aL:eM= *_i32(a,uint32(ad))
cc=eM+20
*_i32(a,uint32(b)+176)=cc
aP=cc
aQ=2
goto p
aK:ci= *_i64(a,uint32(ad))
if uint64(ci)<=1{goto aO
}
cb=0
eJ= *(*int32)(unsafe.Add(a,_consts[20]))
eK=Fn11991(m,eJ,0,9025557,cb)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
ae=cb
goto n
aO:ca=9844351
*_i32(a,uint32(b)+176)=ca
aP=ca
aQ=base.I32_wrap_i64(ci)
goto p
aM: *_i32(a,uint32(aN))=8749369
aO=2
goto D
aN: *_i32(a,uint32(aN))=8781707
aO=2
goto D
U:eY= *_i32(a,uint32(b)+180)
Fn11415(m,eY)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
goto t
goto t
}
func Fn5756(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bQ,bR,bS,b,L,bT,Y,Z,bU,bV,f,bW,bX,j,bY,d int32
var bZ,b0,b1,b2,b3,b4,b5,b6,aA,b7,b8,b9,ca,cb,cc,aB int32
var cd,ce,cf,cg,ch,ci,cj,ck,aC,aD,aE,cl,cm,aF,cn,aG int32
var co,cp,t,cq,cr,aH,N,u,cs,aI,ct,aa,ab,aJ,aK,aL int32
var O,aM,P,aN,cu,C,cv,cw,cx,cy,aO,cz,Q,cA,cB,aP int32
var D,aQ,cC,cD,ac,ad,aR,cE,cF,cG,aS,cH,cI,cJ,cK,cL int32
var cM,v,cN,cO,E,cP,ae,cQ,af,ag,ah,ai,cR,R,aT,aU int32
var aV,aW,w,F,cS,aX,cT,x,cU,cV,g,cW,cX,aY,cY,aj int32
var cZ,c0,c1,aZ,c2,e,a0,a1,c3,c4,c5,ak,c6,c7,a2,c8 int32
var al,c9,da,db,a3,dc,dd,de,df,dg,a4,a5,dh,di,a6,dj int32
var dk,dl,dm,dn,do,dp,dq,a7,a8,a9,dr,ds,ba,dt,bb,du int32
var dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,l,dH,dI,dJ int32
var dK,k,n,am,bc,h,dL,dM,dN,dO,dP,y,bd,be,an,z int32
var ao,G,bf,ap,bg,bh,S,T,bi,bj,dQ,bk,U,dR,bl,bm int32
var bn,aq,ar,bo,bp,dS,dT,dU,dV,o,p,A,as,at,dW,dX int32
var dY,dZ,d0,d1,d2,d3,bq,d4,d5,d6,d7,d8,d9,ea,br,eb int32
var ec,q,r,s,V,B,W,ed,bs,bt,au,ee,ef,bu,eg,eh int32
var H,ei,ej,bv,ek,av,el,em,en,eo,ep,bw,bx,eq,X,er int32
var es,by,I,bz,et,eu,aw,ax,bA,ev,ew,ex,bB,bC,bD,ey int32
var ez,J,eA,i,eB,eC,bE,eD,eE,eF,eG,eH,eI,K,eJ,eK int32
var bF,eL,eM,eN,eO,ay,eP,eQ,eR,eS,eT,az,bG,eU,bH,eV int32
var eW,eX,eY,eZ,e0,e1,bI,e2,bJ,e3,e4,e5,e6,e7,e8,e9 int32
var fa,fb,bK,bL,fc,c int32
var fd,fe,bM,bN,ff,fg,bO,bP int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=b2,ca,cj,cx,cA,cJ,df,dp,dy,dF,dI,dN,dU,d0,d7,el
_,_,_,_,_,_,_,_=er,eA,eE,eN,eR,eW,e2,e4
bQ=m.G0
bR=m.G4
if bQ-bR<65536{goto B
}
bS=m.G0
b=bS-352
m.G0=b
L= *_i32(a,uint32(l1)+8)
if L!=0{goto C
}
Y=0
D:Z=0
bU=base.B2i32(Y==Z)
*_i32(a,uint32(b)+332)=Z
bV= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l1)+4)
bW= *_i32(a,uint32(l0)+64)
bX= *_i32(a,uint32(bW)+8)
j=m.T0[bX].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
d=2
bZ= *(*int32)(unsafe.Add(a,_consts[21]))
if bZ!=0{c=d
goto b
}
if j==0{goto E
}
b4=int32(*_u8(a,uint32(j)+8))
switch b4-6{case 0:goto F
default:case 2:goto G
case 3:goto H
}
I:dd= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+16)=dd
de= *(*int32)(unsafe.Add(a,_consts[24]))
df=Fn11991(m,de,0,9516511,b+16)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
c=d
b:m.G0=b+352
return c
B:base.Wasm_trap_unreachable()
for{}
C:bT= *_i32(a,uint32(L)+16)
Y=bT
goto D
a:return 0
E:b0= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b))=b0
b1= *(*int32)(unsafe.Add(a,_consts[24]))
b2=Fn11991(m,b1,0,8882274,b)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
c=d
goto b
o:if V==0{goto c
}
ed=int32(*_u8(a,uint32(s)))
bs=base.B2i32(ed==47)
bt=V-bs
if uint32(bt)<5{goto c
}
au=s+bs
ee= *_i32(a,uint32(au))
ef=int32(*_u8(a,uint32(au+4)))
if ee^1634234414|(ef^114)!=0{goto c
}
if bt==5{goto p
}
bu=int32(*_u8(a,uint32(au)+5))
if bu==92{goto p
}
if bu!=47{goto c
}
p:if r!=0{goto J
}
K:if q!=0{goto L
}
M:H= *_i32(a,uint32(b)+328)
if H==0{goto g
}
ei=int32(*_u8(a,uint32(H)+4))
if ei&64!=0{goto g
}
ej= *_i32(a,uint32(H))
bv=ej-1
*_i32(a,uint32(H))=bv
if bv!=0{goto g
}
Fn11415(m,H)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
g:av=0
if W==av{c=av
goto b
}
el=Fn11207(m,B,3)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
c=av
goto b
q:Fn11415(m,k)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
Fn11415(m,h)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
c=br
goto b
h:dW=Fn10881(m,A)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if dW!=0{goto N
}
bq=Fn11241(m,A,9137603,16,b+328,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if bq!=0{q=o
r=p
s=as
V=at
B=bq
W=1
goto o
}
d5= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+48)=d5
*_i32(a,uint32(b)+52)=A
d6= *(*int32)(unsafe.Add(a,_consts[24]))
d7=Fn11991(m,d6,0,9593607,b+48)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if p!=0{goto O
}
P:if o==0{c=d
goto b
}
Fn11415(m,o)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
c=d
goto b
r:if L!=0{goto Q
}
bc=0
R:h=Fn10879(m,bc,0)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if h==0{goto S
}
y=Fn37997(m,h)
a=m.M
if uint32(am)<uint32(y){goto i
}
if y==0{goto T
}
bd=int32(*_u8(a,uint32(n)))
if bd==0{goto U
}
be=1
an=n+be
z=h
ao=y-be
G=bd
V:bf=int32(*_u8(a,uint32(z)))
if G!=bf{S=z
T=G
goto j
}
if bf==0{S=z
T=G
goto j
}
if ao==0{S=z
T=G
goto j
}
ap=1
bg=z+ap
bh=int32(*_u8(a,uint32(an)))
if bh!=0{an=an+ap
z=bg
ao=ao-ap
G=bh
goto V
}
S=bg
T=0
j:bi=S
bj=T
W:dQ=int32(*_u8(a,uint32(bi)))
bk=bj-dQ
X:if bk!=0{goto i
}
U=n+y
dR=int32(*_u8(a,uint32(h+y-1)))
bl=47
bm=int32(*_u8(a,uint32(U-base.B2i32(dR==bl))))
if bm!=0{goto Y
}
bn=0
Z:if bn!=0{goto i
}
aq=am-y
if aq==0{goto aa
}
bo=int32(*_u8(a,uint32(U)))
if base.B2i32(bo!=92)&base.B2i32(bo!=47)!=0{o=h
p=k
A=n
as=U
at=aq
goto h
}
bp=1
o=h
p=k
A=n
as=U+bp
at=aq-bp
goto h
ab:dK=Fn37997(m,l)
a=m.M
k=l
n=l
am=dK
goto r
k:dH= *(*int32)(unsafe.Add(a,_consts[24]))
dI=Fn11991(m,dH,0,8827630,0)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
c=d
goto b
d:if l!=0{goto ab
}
goto k
ac:dD= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+32)=dD
dE= *(*int32)(unsafe.Add(a,_consts[24]))
dF=Fn11991(m,dE,0,9527631,b+32)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
c=d
goto b
ad:dA= *_i32(a,uint32(v)+16)
dB=Fn10879(m,dA+20,0)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
l=dB
goto d
ae:dw= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+144)=dw
dx= *(*int32)(unsafe.Add(a,_consts[24]))
dy=Fn11991(m,dx,0,9527631,b+144)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
c=d
goto b
F:a4= *_i32(a,uint32(j))
a5=a4+20
if bU==0{goto af
}
di= *_i32(a,uint32(l0)+64)
a6= *_i32(a,uint32(di)+12)
if a6==0{goto ac
}
m.T0[a6].(func(*base.Module,int32,int32))(m,l0,b+184)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *(*int32)(unsafe.Add(a,_consts[21]))
if dk!=0{c=d
goto b
}
dl=int32(*_u8(a,uint32(b)+192))
if dl!=6{goto ag
}
a7= *_i32(a,uint32(b)+184)
a8= *_i32(a,uint32(a7)+16)
a9=Fn11472(m,a7+20,a8)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds=int32(*_u8(a,uint32(b)+193))
if ds==0{goto s
}
ba= *_i32(a,uint32(b)+184)
dt= *_i32(a,uint32(ba))
bb=dt-1
*_i32(a,uint32(ba))=bb
if bb!=0{goto s
}
du= *_i32(a,uint32(b)+184)
Fn11415(m,du)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
s:o=0
p=a9
A=a5
as=a9
at=a8
goto h
G:aH= *_i32(a,uint32(j))
N= *_i32(a,uint32(aH)+16)
u= *(*int32)(unsafe.Add(a,_consts[25]))
if N!=u{goto ah
}
C=aH
ai:if Y==Z{goto aj
}
aO= *_i32(a,uint32(C)+16)
cz=int32(*_u8(a,uint32(aO)))
if cz==2{goto ak
}
cL= *_i32(a,uint32(C)+20)
cM= *_i32(a,uint32(cL))
v=C-cM
cN= *_i32(a,uint32(v)+20)
switch cN{case 0,2:goto ad
case 1:goto al
default:goto k
}
H:b5= *(*int32)(unsafe.Add(a,_consts[26]))
b6= *(*int32)(unsafe.Add(a,_consts[27]))
aA=Fn13506(m,j,8783558,b5,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if aA==0{goto am
}
cc= *_i32(a,uint32(l0)+64)
aB= *_i32(a,uint32(cc)+12)
if aB==0{goto ae
}
m.T0[aB].(func(*base.Module,int32,int32))(m,l0,b+184)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *(*int32)(unsafe.Add(a,_consts[21]))
if ce!=0{c=d
goto b
}
cf=int32(*_u8(a,uint32(b)+192))
if cf!=6{goto an
}
aC= *_i32(a,uint32(b)+184)
aD= *_i32(a,uint32(aC)+16)
aE=Fn11472(m,aC+20,aD)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm=int32(*_u8(a,uint32(b)+193))
if cm==0{goto t
}
aF= *_i32(a,uint32(b)+184)
cn= *_i32(a,uint32(aF))
aG=cn-1
*_i32(a,uint32(aF))=aG
if aG!=0{goto t
}
co= *_i32(a,uint32(b)+184)
Fn11415(m,co)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
t:t=Fn11437(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=0
*_u8(a,uint32(t)+28)=uint8(cr)
*_i64(a,uint32(t)+20)=6732144106328585051
*_i32(a,uint32(t)+16)=8
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
*_i32(a,uint32(b)+328)=t
q=0
r=aE
s=aE
V=aD
B=aA
W=0
goto o
am:b8= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+128)=b8
b9= *(*int32)(unsafe.Add(a,_consts[28]))
ca=Fn11991(m,b9,0,8948524,b+128)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
c=d
goto b
an:Fn13803(m,b+184)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+160)=ch
ci= *(*int32)(unsafe.Add(a,_consts[24]))
cj=Fn11991(m,ci,0,9527631,b+160)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
c=d
goto b
ah:cs=int32(*_u8(a,uint32(u)+16))
if cs&1!=0{goto ao
}
aL=N
ap:O= *_i32(a,uint32(aL)+8)
aM=base.B2i32(O==u)
if O==u{P=aM
goto l
}
if O!=0{aL=O
goto ap
}
P=aM
l:aN=P
aq:if aN==0{goto I
}
cu= *_i32(a,uint32(j))
C=cu
goto ai
ao:aI= *_i32(a,uint32(N)+312)
if aI==0{goto ar
}
ct= *_i32(a,uint32(N)+328)
aa=ct
ab=aI-1
as:aJ= *_i32(a,uint32(aa))
aK=base.B2i32(aJ==u)
if aJ==u{P=aK
goto l
}
if ab!=0{aa=aa+4
ab=ab-1
goto as
}
P=aK
goto l
ar:aN=0
goto aq
aj:cv= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+176)=cv
cw= *(*int32)(unsafe.Add(a,_consts[28]))
cx=Fn11991(m,cw,0,9070243,b+176)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
c=d
goto b
e:if e==0{goto k
}
a0=e+20
a1=0
c3=Fn11238(m,a0,a1,b+184,a1)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3!=0{goto u
}
c5= *_i32(a,uint32(b)+208)
if c5&61440!=16384{goto u
}
ak=0
c6=int32(*_u8(a,uint32(e)+4))
if c6&64!=0{c=ak
goto b
}
c7= *_i32(a,uint32(e))
a2=c7-1
*_i32(a,uint32(e))=a2
if a2!=0{c=ak
goto b
}
Fn11415(m,e)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c=ak
goto b
ak:Q=0
cA=Fn13433(m,C,aO,Q,8934247,11,b+184,Q,Q,Q)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
aP=int32(*_u8(a,uint32(b)+192))
if aP==10{goto at
}
aS=aP
au:if aS&255==6{goto av
}
cI= *(*int32)(unsafe.Add(a,_consts[24]))
cJ=Fn11991(m,cI,0,8850144,0)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
c=d
goto b
at:D= *_i32(a,uint32(b)+184)
aQ= *_i32(a,uint32(D))
if aQ==1{goto aw
}
*_i32(a,uint32(D))=aQ-1
ac= *_i32(a,uint32(b)+184)
ad= *_i32(a,uint32(ac)+8)
aR= *_i32(a,uint32(ac)+16)
*_i32(a,uint32(b)+192)=aR
cE= *_i32(a,uint32(ac)+12)
*_i32(a,uint32(b)+188)=cE
*_i32(a,uint32(b)+184)=ad
if aR&65280==0{goto v
}
cF= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=cF+1
v:cG=int32(*_u8(a,uint32(b)+192))
aS=cG
goto au
aw:fd= *_i64(a,uint32(D)+8)
cC= *_i32(a,uint32(D)+16)
*_i32(a,uint32(b)+192)=cC
*_i64(a,uint32(b)+184)=fd
Fn11458(m,D)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto v
av:cH= *_i32(a,uint32(b)+184)
e=cH
goto e
al:cO=m.G0
E=cO-16
m.G0=E
cP= *_i32(a,uint32(v)+20)
if cP!=1{goto m
}
ae= *_i32(a,uint32(v)+40)
if ae==0{goto m
}
cQ= *_i32(a,uint32(ae))
if cQ!=23672768{goto m
}
af=0
*_i32(a,uint32(E)+12)=af
ag=E+12
ah= *_i32(a,uint32(ae)+4)
if ah==af{goto w
}
ai= *_i32(a,uint32(ah)+56)
if ai==0{goto w
}
if ag==0{aV=ai
goto ax
}
cR= *_i32(a,uint32(ah)+60)
aT=cR
aU=ai
ay: *_i32(a,uint32(ag))=aT
aV=aU
ax:aW=aV
az:w= *_i32(a,uint32(E)+12)
if w==0{g=af
goto f
}
F=Fn11462(m,(w+28)&-8)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(F)+16)=w
*_i64(a,uint32(F)+8)=0
*_i64(a,uint32(F))=94489280513
aX=F+20
if w!=0{goto aA
}
aB:cT=0
*_u8(a,uint32(w+aX))=uint8(cT)
g=F
f:m.G0=E+16
cW=47
*_u8(a,uint32(b)+184)=uint8(cW)
cX= *_i32(a,uint32(g)+16)
aY=v+68
cY=Fn37997(m,aY)
a=m.M
aj=Fn13786(m,g+20,cX,b+184,1,aY,cY)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0=int32(*_u8(a,uint32(g)+4))
if c0&64!=0{e=aj
goto e
}
c1= *_i32(a,uint32(g))
aZ=c1-1
*_i32(a,uint32(g))=aZ
if aZ!=0{e=aj
goto e
}
Fn11415(m,g)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
e=aj
goto e
m:x= *_i32(a,uint32(v)+8)
if x==0{goto aC
}
cU=int32(*_u8(a,uint32(x)+4))
if cU&64!=0{g=x
goto f
}
cV= *_i32(a,uint32(x))
*_i32(a,uint32(x))=cV+1
g=x
goto f
w:R=0
if ag==R{aW=R
goto az
}
aT=R
aU=R
goto ay
aA:base.MemoryCopy(m,aX,aW,w)
goto aB
aC:g=0
goto f
u:al=Fn10879(m,a0,0)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da=int32(*_u8(a,uint32(e)+4))
if da&64!=0{l=al
goto d
}
db= *_i32(a,uint32(e))
a3=db-1
*_i32(a,uint32(e))=a3
if a3!=0{l=al
goto d
}
Fn11415(m,e)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
l=al
goto d
af:dh= *_i32(a,uint32(a4)+16)
k=0
n=a5
am=dh
goto r
ag:Fn13803(m,b+184)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+96)=dn
do= *(*int32)(unsafe.Add(a,_consts[24]))
dp=Fn11991(m,do,0,9527631,b+96)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
c=d
goto b
Q:bc=L+20
goto R
S:dM= *(*int32)(unsafe.Add(a,_consts[24]))
dN=Fn11991(m,dM,0,8827630,0)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if k==0{c=d
goto b
}
Fn11415(m,k)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
c=d
goto b
i:dS= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+112)=dS
*_i32(a,uint32(b)+116)=n
*_i32(a,uint32(b)+120)=h
dT= *(*int32)(unsafe.Add(a,_consts[24]))
dU=Fn11991(m,dT,0,9584833,b+112)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if k!=0{br=d
goto q
}
c=d
goto b
T:bk=0
goto X
U:bi=h
bj=0
goto W
Y:bn=base.B2i32(bm!=bl)
goto Z
aa:ar=0
if k==ar{c=ar
goto b
}
br=ar
goto q
N:dY= *_i32(a,uint32(f)+4)
*_i32(a,uint32(b)+80)=dY
*_i32(a,uint32(b)+84)=A
dZ= *(*int32)(unsafe.Add(a,_consts[24]))
d0=Fn11991(m,dZ,0,8853277,b+80)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if p!=0{goto aD
}
aE:if o==0{c=d
goto b
}
Fn11415(m,o)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
c=d
goto b
aD:Fn11415(m,p)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
goto aE
O:Fn11415(m,p)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto P
c:en= *_i32(a,uint32(bV))
eo= *_i32(a,uint32(en))
ep=int32(*_u8(a,uint32(j)+8))
if ep!=8{goto x
}
bw= *_i32(a,uint32(j))
bx= *_i32(a,uint32(bw)+16)
eq=int32(*_u8(a,uint32(bx)))
if eq!=2{goto x
}
X=0
er=Fn13433(m,bw,bx,X,8931704,8,b+336,X,X,X)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
by=int32(*_u8(a,uint32(b)+344))
if by==10{goto aF
}
bB=by
aG:if bB&255!=4{goto aH
}
bM= *_i64(a,uint32(b)+336)
if uint64(bM)<=4294967295{bO=bM
goto y
}
bC=8501904
aI:bD=Fn11471(m,bC)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
*_i32(a,uint32(b)+332)=bD
bE=bD
aJ: *_i32(a,uint32(b)+64)=s
*_i32(a,uint32(b)+68)=bE
eD= *(*int32)(unsafe.Add(a,_consts[28]))
eE=Fn11991(m,eD,0,8628651,b- -64)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG= *_i32(a,uint32(b)+332)
Fn11415(m,eG)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if r!=0{goto aK
}
aL:K= *_i32(a,uint32(b)+328)
if K==0{goto n
}
eJ=int32(*_u8(a,uint32(K)+4))
if eJ&64!=0{goto n
}
eK= *_i32(a,uint32(K))
bF=eK-1
*_i32(a,uint32(K))=bF
if bF!=0{goto n
}
Fn11415(m,K)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
n:if q!=0{goto aM
}
aN:if W==0{c=d
goto b
}
eN=Fn11207(m,B,3)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
c=d
goto b
J:Fn11415(m,r)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
goto K
L:Fn11415(m,q)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto M
aO:ay= *_i32(a,uint32(i)+24)
eP= *_i32(a,uint32(ay)+88)
if eP==2{goto aP
}
az=ay
aQ: *_i32(a,uint32(az)+88)=1
bG=0
*_i32(a,uint32(az)+80)=bG
eU= *_i32(a,uint32(l1)+16)
bP= *_i64(a,uint32(eU)+120)
*_i32(a,uint32(i)+4)=bG
bH= *_i32(a,uint32(i)+24)
*_i64(a,uint32(bH)+64)=bP
*_i64(a,uint32(bH)+56)=bP
eV= *_i32(a,uint32(l1)+16)
eW=Fn11230(m,B,eV,-1,b+336)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
eY=Fn11219(m,B,b+184)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
if eY!= -1{goto aR
}
bI=Fn13998(m,0)
a=m.M
e2=Fn13998(m,bI)
a=m.M
bJ= *_i32(a,uint32(i)+24)
e3= *_i32(a,uint32(bJ)+16)
*_i32(a,uint32(bJ)+16)=e3&(bI^ -1)
aS:if W!=0{goto aT
}
aU:e6= *_i32(a,uint32(l1)+12)
e7=Fn37997(m,s)
a=m.M
e8= *_i32(a,uint32(b)+328)
Fn11554(m,e6,s,e7,e8)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if r!=0{goto aV
}
aW:if q!=0{goto aX
}
z:bK= *_i32(a,uint32(i)+24)
bL= *_i32(a,uint32(b)+336)
*_i32(a,uint32(bK)+8)=bL
*_i32(a,uint32(bK))=bL
Fn5831(m,i)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
c=0
goto b
y:i=Fn5901(m,eo,s,V,9140521,0,b+332,base.I32_wrap_i64(bO))
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if i!=0{goto aO
}
eC= *_i32(a,uint32(b)+332)
bE=eC
goto aJ
x:ez=m.G0
J=ez-16
m.G0=J
*_i64(a,uint32(J)+8)=0
bN=1000000000
eA=Fn37745(m,0,bN,J+8)
a=m.M
ff= *_i64(a,uint32(J)+8)
fg=base.I64_div_u_s(ff,bN)
m.G0=J+16
bO=fg
goto y
aF:I= *_i32(a,uint32(b)+336)
bz= *_i32(a,uint32(I))
if bz==1{goto aY
}
*_i32(a,uint32(I))=bz-1
aw= *_i32(a,uint32(b)+336)
ax= *_i32(a,uint32(aw)+8)
bA= *_i32(a,uint32(aw)+16)
*_i32(a,uint32(b)+344)=bA
ev= *_i32(a,uint32(aw)+12)
*_i32(a,uint32(b)+340)=ev
*_i32(a,uint32(b)+336)=ax
if bA&65280==0{goto A
}
ew= *_i32(a,uint32(ax))
*_i32(a,uint32(ax))=ew+1
A:ex=int32(*_u8(a,uint32(b)+344))
bB=ex
goto aG
aY:fe= *_i64(a,uint32(I)+8)
et= *_i32(a,uint32(I)+16)
*_i32(a,uint32(b)+344)=et
*_i64(a,uint32(b)+336)=fe
Fn11458(m,I)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
goto A
aH:bC=8481951
goto aI
aK:Fn11415(m,r)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
goto aL
aM:Fn11415(m,q)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
goto aN
aP:eQ= *_i32(a,uint32(ay)+80)
eR=Fn11207(m,eQ,3)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
eT= *_i32(a,uint32(i)+24)
az=eT
goto aQ
aR:e0= *_i32(a,uint32(i)+24)
e1= *_i32(a,uint32(b)+208)
*_i32(a,uint32(e0)+16)=e1&511
goto aS
aT:e4=Fn11207(m,B,3)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
goto aU
aV:Fn11415(m,r)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
goto aW
aX:Fn11415(m,q)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
goto z
goto z
}
func Fn7178(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var di,b,dj,i,x,aN,y,dk,z,dl,dm,aO,dn,j,aP,aQ int32
var aR,aS,A,do,dp,dq,aT,dr,aU,aV,aW,ds,dt,du,k,B int32
var aX,C,dv,D,dw,dx,aY,dy,l,aZ,a0,a1,a2,E,n,dz int32
var dA,dB,a3,dC,a4,a5,a6,a7,o,dD,dE,dF,dG,a8,dH,dI int32
var dJ,a9,F,ba,G,dK,H,dL,dM,bb,dN,bc,bd,be,bf,dO int32
var dP,dQ,I,J,bg,K,dR,L,dS,dT,bh,dU,bi,bj,bk,bl int32
var dV,dW,dX,dY,bm,bn,N,bo,O,dZ,P,d0,d1,bp,d2,bq int32
var br,bs,bt,d3,d4,Q,bu,R,d5,S,d6,d7,bv,d8,bw,bx int32
var by,T,bz,U,d9,V,ea,eb,bA,ec,bB,bC,bD,bE,ed,W int32
var ee,ef,bF,X,bG,Y,eg,Z,eh,ei,bH,ej,bI,bJ,bK,bL int32
var aa,bM,ab,ek,ac,el,em,bN,en,bO,bP,bQ,bR,bS,eo,bT int32
var ad,bU,ae,ep,af,eq,er,bV,es,bW,bX,bY,bZ,et,eu,ev int32
var ew,ag,ah,b0,ai,ex,aj,ey,ez,b1,eA,b2,b3,b4,b5,eB int32
var eC,eD,b6,ak,b7,al,eE,am,eF,eG,b8,eH,b9,ca,cb,eI int32
var eJ,c,eK,p,an,cc,ao,eL,ap,eM,eN,cd,eO,aq,ce,cf int32
var cg,ch,q,eP,eQ,eR,eS,ci,eT,eU,cj,eV,ck,eW,ar,eX int32
var as,eY,at,eZ,e0,e1,h,cl,e2,cm,e3,e4,e5,cn,r,au int32
var co,av,e6,aw,e7,e8,cp,e9,cq,ax,cr,ay,s,fa,fb,fc int32
var cs,fd,ct,cu,cv,e,cw,cx,cy,fe,ff,az,cz,fg,fh,fi int32
var t,fj,cA,cB,aA,fk,fl,fm,cC,fn,cD,cE,cF,fo,fp,fq int32
var fr,f,fs,cG,aB,ft,aC,fu,fv,cH,fw,cI,d,cJ,fx,u int32
var fy,cK,cL,fz,aD,fA,fB,cM,fC,cN,cO,cP,fD,aE,fE,fF int32
var cQ,fG,cR,cS,cT,fH,fI,aF,cU,v,g,fJ,cV,cW,fK,aG int32
var fL,fM,cX,fN,cY,cZ,c0,fO,aH,fP,fQ,c1,fR,c2,c3,c4 int32
var fS,fT,aI,c5,c6,aJ,w,fU,fV,fW,c7,fX,c8,c9,fY,da int32
var fZ,aK,db,aL,f0,aM,f1,f2,dc,f3,dd,de,df,dg,f4,f5 int32
var dh,f6 int32
var f7,f8,f9,ga,gb,gc,gd,ge,gf,gg int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dl,dp,dw,dA,dE,dL,dS,d0,d6,ea,eh,el,eq,ey,eF,eM
_,_,_,_,_,_,_,_,_,_,_,_,_=eQ,eZ,e4,e7,fb,fl,fu,fA,fE,fL,fP,fV,f1
di=m.G0
b=di-32
m.G0=b
if l1==0{goto f
}
du= *_i32(a,uint32(l1)+12)
if du!=0{goto g
}
h: *_i32(a,uint32(b)+16)=l3
Fn13747(m,l0,9607424,b+16)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
a9= *_i32(a,uint32(l1)+4)
if a9&64!=0{goto i
}
I=a9
j:if I&32!=0{goto k
}
bm=I
l:bn=7
switch bm&bn-1{case 0:goto m
case 1:goto n
default:case 3:goto o
}
p:ef= *_i32(a,uint32(l1)+4)
bF=ef&7168
if bF!=2048{goto q
}
aa= *_i32(a,uint32(l0))
if aa==0{goto r
}
bM= *_i32(a,uint32(aa)+16)
ab=bM+15
ek= *_i32(a,uint32(l0)+4)
if uint32(ab)<uint32(ek){bO=ab
bP=aa
bQ=bM
goto s
}
ac=ab
t:el=Fn13743(m,l0,ac,0)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
bN= *_i32(a,uint32(l0))
en= *_i32(a,uint32(bN)+16)
bO=ac
bP=bN
bQ=en
s:bR=bP+bQ
gb= *(*int64)(unsafe.Add(a,_consts[29]))
*_i64(a,uint32(bR)+27)=gb
gc= *(*int64)(unsafe.Add(a,_consts[30]))
*_i64(a,uint32(bR)+20)=gc
bS=bO
u:eo= *_i32(a,uint32(l0))
*_i32(a,uint32(eo)+16)=bS
v:bT= *_i32(a,uint32(l1)+4)
if bT&16!=0{goto w
}
ag=bT
x:if ag&128!=0{goto y
}
b6=ag
z:if b6&512!=0{goto A
}
B:eJ= *_i32(a,uint32(l1)+28)
if eJ&33554431==0{goto b
}
ge= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+8)=ge
c=Fn11835(m,b+8)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
p= *_i32(a,uint32(c)+16)
an= *_i32(a,uint32(l0))
if an!=0{goto C
}
ap=p
D:eM=Fn13743(m,l0,ap,0)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
cd= *_i32(a,uint32(l0))
eO= *_i32(a,uint32(cd)+16)
aq=ap
ce=cd
cf=eO
E:if p!=0{goto F
}
G:ch= *_i32(a,uint32(l0))
*_i32(a,uint32(ch)+16)=aq
q=aq+1
eP= *_i32(a,uint32(l0)+4)
if uint32(eP)<=uint32(q){goto H
}
ci=ch
I:eT=32
*_u8(a,uint32(q+ci+19))=uint8(eT)
eU= *_i32(a,uint32(l0))
*_i32(a,uint32(eU)+16)=q
cj= *_i32(a,uint32(c)+4)
if cj&64!=0{goto b
}
eV= *_i32(a,uint32(c))
ck=eV-1
*_i32(a,uint32(c))=ck
if ck!=0{goto b
}
if cj&128!=0{goto J
}
Fn11415(m,c)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
b:ar= *_i32(a,uint32(l0))
if ar==0{goto K
}
eX= *_i32(a,uint32(ar)+16)
as=eX+1
eY= *_i32(a,uint32(l0)+4)
if uint32(as)<uint32(eY){h=as
cl=ar
goto L
}
at=as
M:eZ=Fn13743(m,l0,at,0)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
e1= *_i32(a,uint32(l0))
h=at
cl=e1
L:e2=36
*_u8(a,uint32(h+cl+19))=uint8(e2)
cm= *_i32(a,uint32(l0))
*_i32(a,uint32(cm)+16)=h
if l2==0{goto N
}
ay= *_i32(a,uint32(l2)+16)
s=ay+h
fa= *_i32(a,uint32(l0)+4)
if uint32(fa)<=uint32(s){goto O
}
ct=h
cu=cm
P:if ay==0{e=s
goto c
}
cv=20
base.MemoryCopy(m,ct+cu+cv,l2+cv,ay)
e=s
c:cw= *_i32(a,uint32(l0))
*_i32(a,uint32(cw)+16)=e
cx= *_i32(a,uint32(l1)+20)
cy= *_i32(a,uint32(l1)+4)
if cy&16!=0{goto Q
}
if cy&512!=0{goto d
}
fh= *_i32(a,uint32(cx)+32)
fi= *_i32(a,uint32(l1))
t=fh+(fi-32)&-16
R:if t==0{goto d
}
fj=int32(*_u8(a,uint32(t)+8))
cA=t
cB=fj
S:if cB&255==0{goto d
}
aA=e+3
fk= *_i32(a,uint32(l0)+4)
if uint32(fk)<=uint32(aA){goto T
}
cD=cw
cE=e
U:cF=cE+cD
fo=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
*_u8(a,uint32(cF)+22)=uint8(fo)
fp=int32(*(*uint16)(unsafe.Add(a,_consts[32])))
*_u16(a,uint32(cF)+20)=uint16(fp)
fq= *_i32(a,uint32(l0))
*_i32(a,uint32(fq)+16)=aA
Fn7093(m,l0,cA)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
d:f= *_i32(a,uint32(l0))
fs= *_i32(a,uint32(l1)+36)
if fs!=0{goto V
}
if f==0{goto W
}
fZ= *_i32(a,uint32(f)+16)
aK=fZ
db=f
X:aL=aK+3
f0= *_i32(a,uint32(l0)+4)
if uint32(aL)<uint32(f0){dd=aK
de=db
df=aL
goto Y
}
aM=aL
Z:f1=Fn13743(m,l0,aM,0)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
dc= *_i32(a,uint32(l0))
f3= *_i32(a,uint32(dc)+16)
dd=f3
de=dc
df=aM
Y:dg=dd+de
f4=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
*_u8(a,uint32(dg)+22)=uint8(f4)
f5=int32(*(*uint16)(unsafe.Add(a,_consts[34])))
*_u16(a,uint32(dg)+20)=uint16(f5)
dh=df
aa:f6= *_i32(a,uint32(l0))
*_i32(a,uint32(f6)+16)=dh
m.G0=b+32
return
f: *_i32(a,uint32(b))=l3
Fn13747(m,l0,9582667,b)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
i= *_i32(a,uint32(l2)+16)
x= *_i32(a,uint32(l0))
if x!=0{goto ab
}
z=i
ac:dl=Fn13743(m,l0,z,0)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
aO= *_i32(a,uint32(l0))
dn= *_i32(a,uint32(aO)+16)
j=z
aP=aO
aQ=dn
ad:if i!=0{goto ae
}
af:aS= *_i32(a,uint32(l0))
*_i32(a,uint32(aS)+16)=j
A=j+3
do= *_i32(a,uint32(l0)+4)
if uint32(do)<=uint32(A){goto ag
}
aU=aS
aV=j
ah:aW=aV+aU
ds=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
*_u8(a,uint32(aW)+22)=uint8(ds)
dt=int32(*(*uint16)(unsafe.Add(a,_consts[34])))
*_u16(a,uint32(aW)+20)=uint16(dt)
dh=A
goto aa
a:return
ab:aN= *_i32(a,uint32(x)+16)
y=aN+i
dk= *_i32(a,uint32(l0)+4)
if uint32(y)<uint32(dk){j=y
aP=x
aQ=aN
goto ad
}
z=y
goto ac
ae:aR=20
base.MemoryCopy(m,aP+aQ+aR,l2+aR,i)
goto af
ag:dp=Fn13743(m,l0,A,0)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
aT= *_i32(a,uint32(l0))
dr= *_i32(a,uint32(aT)+16)
aU=aT
aV=dr
goto ah
g:k=Fn37997(m,l3)
a=m.M
B= *_i32(a,uint32(l0))
if B!=0{goto ai
}
D=k
aj:dw=Fn13743(m,l0,D,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
aY= *_i32(a,uint32(l0))
dy= *_i32(a,uint32(aY)+16)
l=D
aZ=aY
a0=dy
ak:if k!=0{goto al
}
am:a1= *_i32(a,uint32(l0))
*_i32(a,uint32(a1)+16)=l
a2= *_i32(a,uint32(l1)+12)
E= *_i32(a,uint32(a2)+16)
n=E+l
dz= *_i32(a,uint32(l0)+4)
if uint32(dz)<=uint32(n){goto an
}
a4=l
a5=a1
ao:if E!=0{goto ap
}
aq:a7= *_i32(a,uint32(l0))
*_i32(a,uint32(a7)+16)=n
o=n+1
dD= *_i32(a,uint32(l0)+4)
if uint32(dD)<=uint32(o){goto ar
}
a8=a7
as:dH=10
*_u8(a,uint32(o+a8+19))=uint8(dH)
dI= *_i32(a,uint32(l0))
*_i32(a,uint32(dI)+16)=o
goto h
ai:aX= *_i32(a,uint32(B)+16)
C=aX+k
dv= *_i32(a,uint32(l0)+4)
if uint32(C)<uint32(dv){l=C
aZ=B
a0=aX
goto ak
}
D=C
goto aj
al:base.MemoryCopy(m,aZ+a0+20,l3,k)
goto am
an:dA=Fn13743(m,l0,n,0)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
a3= *_i32(a,uint32(l0))
dC= *_i32(a,uint32(a3)+16)
a4=dC
a5=a3
goto ao
ap:a6=20
base.MemoryCopy(m,a4+a5+a6,a2+a6,E)
goto aq
ar:dE=Fn13743(m,l0,o,0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG= *_i32(a,uint32(l0))
a8=dG
goto as
i:F= *_i32(a,uint32(l0))
if F==0{goto at
}
ba= *_i32(a,uint32(F)+16)
G=ba+9
dK= *_i32(a,uint32(l0)+4)
if uint32(G)<uint32(dK){bc=F
bd=G
be=ba
goto au
}
H=G
av:dL=Fn13743(m,l0,H,0)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
bb= *_i32(a,uint32(l0))
dN= *_i32(a,uint32(bb)+16)
bc=bb
bd=H
be=dN
au:bf=bc+be
dO=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
*_u8(a,uint32(bf)+28)=uint8(dO)
f7= *(*int64)(unsafe.Add(a,_consts[36]))
*_i64(a,uint32(bf)+20)=f7
dP= *_i32(a,uint32(l0))
*_i32(a,uint32(dP)+16)=bd
dQ= *_i32(a,uint32(l1)+4)
I=dQ
goto j
at:H=9
goto av
k:J= *_i32(a,uint32(l0))
if J==0{goto aw
}
bg= *_i32(a,uint32(J)+16)
K=bg+6
dR= *_i32(a,uint32(l0)+4)
if uint32(K)<uint32(dR){bi=J
bj=K
bk=bg
goto ax
}
L=K
ay:dS=Fn13743(m,l0,L,0)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
bh= *_i32(a,uint32(l0))
dU= *_i32(a,uint32(bh)+16)
bi=bh
bj=L
bk=dU
ax:bl=bi+bk
dV=int32(*(*uint16)(unsafe.Add(a,_consts[37])))
*_u16(a,uint32(bl)+24)=uint16(dV)
dW= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(bl)+20)=dW
dX= *_i32(a,uint32(l0))
*_i32(a,uint32(dX)+16)=bj
dY= *_i32(a,uint32(l1)+4)
bm=dY
goto l
aw:L=6
goto ay
e:ee= *_i32(a,uint32(l0))
*_i32(a,uint32(ee)+16)=W
goto p
n:T= *_i32(a,uint32(l0))
if T==0{goto az
}
bz= *_i32(a,uint32(T)+16)
U=bz+10
d9= *_i32(a,uint32(l0)+4)
if uint32(U)<uint32(d9){bB=T
bC=U
bD=bz
goto aA
}
V=U
aB:ea=Fn13743(m,l0,V,0)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
bA= *_i32(a,uint32(l0))
ec= *_i32(a,uint32(bA)+16)
bB=bA
bC=V
bD=ec
aA:bE=bB+bD
ed=int32(*(*uint16)(unsafe.Add(a,_consts[39])))
*_u16(a,uint32(bE)+28)=uint16(ed)
f8= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(bE)+20)=f8
W=bC
goto e
o:Q= *_i32(a,uint32(l0))
if Q==0{goto aC
}
bu= *_i32(a,uint32(Q)+16)
R=bu+8
d5= *_i32(a,uint32(l0)+4)
if uint32(R)<uint32(d5){bw=Q
bx=R
by=bu
goto aD
}
S=R
aE:d6=Fn13743(m,l0,S,0)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
bv= *_i32(a,uint32(l0))
d8= *_i32(a,uint32(bv)+16)
bw=bv
bx=S
by=d8
aD: *_i64(a,uint32(bw+by)+20)=2334399943808742000
W=bx
goto e
m:N= *_i32(a,uint32(l0))
if N!=0{goto aF
}
P=bn
aG:d0=Fn13743(m,l0,P,0)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
bp= *_i32(a,uint32(l0))
d2= *_i32(a,uint32(bp)+16)
bq=bp
br=P
bs=d2
aH:bt=bq+bs
d3= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(bt)+23)=d3
d4= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(bt)+20)=d4
W=br
goto e
aF:bo= *_i32(a,uint32(N)+16)
O=bo+7
dZ= *_i32(a,uint32(l0)+4)
if uint32(O)<uint32(dZ){bq=N
br=O
bs=bo
goto aH
}
P=O
goto aG
aC:S=8
goto aE
az:V=10
goto aB
q:if bF!=4096{goto v
}
X= *_i32(a,uint32(l0))
if X==0{goto aI
}
bG= *_i32(a,uint32(X)+16)
Y=bG+13
eg= *_i32(a,uint32(l0)+4)
if uint32(Y)<uint32(eg){bI=Y
bJ=X
bK=bG
goto aJ
}
Z=Y
aK:eh=Fn13743(m,l0,Z,0)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
bH= *_i32(a,uint32(l0))
ej= *_i32(a,uint32(bH)+16)
bI=Z
bJ=bH
bK=ej
aJ:bL=bJ+bK
f9= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(bL)+25)=f9
ga= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(bL)+20)=ga
bS=bI
goto u
aI:Z=13
goto aK
r:ac=15
goto t
w:ad= *_i32(a,uint32(l0))
if ad==0{goto aL
}
bU= *_i32(a,uint32(ad)+16)
ae=bU+7
ep= *_i32(a,uint32(l0)+4)
if uint32(ae)<uint32(ep){bW=ad
bX=ae
bY=bU
goto aM
}
af=ae
aN:eq=Fn13743(m,l0,af,0)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
bV= *_i32(a,uint32(l0))
es= *_i32(a,uint32(bV)+16)
bW=bV
bX=af
bY=es
aM:bZ=bW+bY
et= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(bZ)+23)=et
eu= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(bZ)+20)=eu
ev= *_i32(a,uint32(l0))
*_i32(a,uint32(ev)+16)=bX
ew= *_i32(a,uint32(l1)+4)
ag=ew
goto x
aL:af=7
goto aN
y:ah= *_i32(a,uint32(l0))
if ah==0{goto aO
}
b0= *_i32(a,uint32(ah)+16)
ai=b0+9
ex= *_i32(a,uint32(l0)+4)
if uint32(ai)<uint32(ex){b2=ah
b3=ai
b4=b0
goto aP
}
aj=ai
aQ:ey=Fn13743(m,l0,aj,0)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
b1= *_i32(a,uint32(l0))
eA= *_i32(a,uint32(b1)+16)
b2=b1
b3=aj
b4=eA
aP:b5=b2+b4
eB=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
*_u8(a,uint32(b5)+28)=uint8(eB)
gd= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(b5)+20)=gd
eC= *_i32(a,uint32(l0))
*_i32(a,uint32(eC)+16)=b3
eD= *_i32(a,uint32(l1)+4)
b6=eD
goto z
aO:aj=9
goto aQ
A:ak= *_i32(a,uint32(l0))
if ak==0{goto aR
}
b7= *_i32(a,uint32(ak)+16)
al=b7+8
eE= *_i32(a,uint32(l0)+4)
if uint32(al)<uint32(eE){b9=ak
ca=al
cb=b7
goto aS
}
am=al
aT:eF=Fn13743(m,l0,am,0)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
b8= *_i32(a,uint32(l0))
eH= *_i32(a,uint32(b8)+16)
b9=b8
ca=am
cb=eH
aS: *_i64(a,uint32(b9+cb)+20)=2336349463791167862
eI= *_i32(a,uint32(l0))
*_i32(a,uint32(eI)+16)=ca
goto B
aR:am=8
goto aT
C:cc= *_i32(a,uint32(an)+16)
ao=cc+p
eL= *_i32(a,uint32(l0)+4)
if uint32(ao)<uint32(eL){aq=ao
ce=an
cf=cc
goto E
}
ap=ao
goto D
F:cg=20
base.MemoryCopy(m,ce+cf+cg,c+cg,p)
goto G
H:eQ=Fn13743(m,l0,q,0)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
eS= *_i32(a,uint32(l0))
ci=eS
goto I
J:Fn38023(m,c)
a=m.M
goto b
K:at=1
goto M
N:e3= *_i32(a,uint32(l1)+8)
e4=Fn11837(m,e3,b+28,b+24,0)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
cn= *_i32(a,uint32(b)+24)
r=Fn37997(m,cn)
a=m.M
au= *_i32(a,uint32(l0))
if au!=0{goto aU
}
aw=r
aV:e7=Fn13743(m,l0,aw,0)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
cp= *_i32(a,uint32(l0))
e9= *_i32(a,uint32(cp)+16)
cq=cp
ax=aw
cr=e9
aW:if r==0{e=ax
goto c
}
base.MemoryCopy(m,cq+cr+20,cn,r)
e=ax
goto c
aU:co= *_i32(a,uint32(au)+16)
av=co+r
e6= *_i32(a,uint32(l0)+4)
if uint32(av)<uint32(e6){cq=au
ax=av
cr=co
goto aW
}
aw=av
goto aV
O:fb=Fn13743(m,l0,s,0)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
cs= *_i32(a,uint32(l0))
fd= *_i32(a,uint32(cs)+16)
ct=fd
cu=cs
goto P
Q:fe= *_i32(a,uint32(cx)+36)
ff= *_i32(a,uint32(l1))
az=fe+ff<<4
cz=int32(*_u8(a,uint32(az)+8))
if cz!=12{cA=az
cB=cz
goto S
}
fg= *_i32(a,uint32(az))
t=fg
goto R
T:fl=Fn13743(m,l0,aA,0)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
cC= *_i32(a,uint32(l0))
fn= *_i32(a,uint32(cC)+16)
cD=cC
cE=fn
goto U
V:if f==0{goto aX
}
cG= *_i32(a,uint32(f)+16)
aB=cG+2
ft= *_i32(a,uint32(l0)+4)
if uint32(aB)<uint32(ft){cI=f
d=aB
cJ=cG
goto aY
}
aC=aB
aZ:fu=Fn13743(m,l0,aC,0)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
cH= *_i32(a,uint32(l0))
fw= *_i32(a,uint32(cH)+16)
cI=cH
d=aC
cJ=fw
aY:fx=31520
*_u16(a,uint32(cI+cJ)+20)=uint16(fx)
u= *_i32(a,uint32(l0))
*_i32(a,uint32(u)+16)=d
fy= *_i32(a,uint32(l1)+36)
cK= *_i32(a,uint32(fy))
if cK==0{goto a0
}
cL= *_i32(a,uint32(l0)+4)
fz=int32(*_u8(a,uint32(cK)+4))
if fz&32!=0{goto a1
}
aE=d+5
if uint32(cL)<=uint32(aE){goto a2
}
cR=u
cS=d
a3:cT=cR+cS
fH=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
*_u8(a,uint32(cT)+24)=uint8(fH)
fI= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(cT)+20)=fI
aF=aE
a4:cU= *_i32(a,uint32(l0))
*_i32(a,uint32(cU)+16)=aF
v=cU
g=aF
a5:fJ= *_i32(a,uint32(l1)+36)
cV= *_i32(a,uint32(fJ)+4)
if cV==0{goto a6
}
cW= *_i32(a,uint32(l0)+4)
fK=int32(*_u8(a,uint32(cV)+4))
if fK&32!=0{goto a7
}
aH=g+5
if uint32(cW)<=uint32(aH){goto a8
}
c2=v
c3=g
a9:c4=c2+c3
fS=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
*_u8(a,uint32(c4)+24)=uint8(fS)
fT= *(*int32)(unsafe.Add(a,_consts[52]))
*_i32(a,uint32(c4)+20)=fT
aI=aH
ba:c5= *_i32(a,uint32(l0))
*_i32(a,uint32(c5)+16)=aI
c6=c5
aJ=aI
bb:w=aJ+2
fU= *_i32(a,uint32(l0)+4)
if uint32(fU)<=uint32(w){goto bc
}
c8=c6
c9=aJ
bd:fY=32032
*_u16(a,uint32(c8+c9)+20)=uint16(fY)
da= *_i32(a,uint32(l0))
*_i32(a,uint32(da)+16)=w
aK=w
db=da
goto X
aX:aC=2
goto aZ
a0:v=u
g=d
goto a5
a1:aD=d+11
if uint32(cL)<=uint32(aD){goto be
}
cN=u
cO=d
bf:cP=cN+cO
fD= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(cP)+27)=fD
gf= *(*int64)(unsafe.Add(a,_consts[54]))
*_i64(a,uint32(cP)+20)=gf
aF=aD
goto a4
be:fA=Fn13743(m,l0,aD,0)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
cM= *_i32(a,uint32(l0))
fC= *_i32(a,uint32(cM)+16)
cN=cM
cO=fC
goto bf
a2:fE=Fn13743(m,l0,aE,0)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
cQ= *_i32(a,uint32(l0))
fG= *_i32(a,uint32(cQ)+16)
cR=cQ
cS=fG
goto a3
a6:c6=v
aJ=g
goto bb
a7:aG=g+11
if uint32(cW)<=uint32(aG){goto bg
}
cY=v
cZ=g
bh:c0=cY+cZ
fO= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(c0)+27)=fO
gg= *(*int64)(unsafe.Add(a,_consts[56]))
*_i64(a,uint32(c0)+20)=gg
aI=aG
goto ba
bg:fL=Fn13743(m,l0,aG,0)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
cX= *_i32(a,uint32(l0))
fN= *_i32(a,uint32(cX)+16)
cY=cX
cZ=fN
goto bh
a8:fP=Fn13743(m,l0,aH,0)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
c1= *_i32(a,uint32(l0))
fR= *_i32(a,uint32(c1)+16)
c2=c1
c3=fR
goto a9
bc:fV=Fn13743(m,l0,w,0)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
c7= *_i32(a,uint32(l0))
fX= *_i32(a,uint32(c7)+16)
c8=c7
c9=fX
goto bd
W:aM=3
goto Z
}
func Fn13554(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var cl,cm,cn,c,d,co,G,cp,cq,cr,cs,a3,ab,ct,a4,ac int32
var a5,H,I,a6,cu,cv,a7,ad,a8,ae,J,cw,cx,af,cy,t int32
var u,a9,ba,ag,ah,ai,cz,bb,aj,g,cA,K,bc,L,bd,ak int32
var cB,cC,l,al,cD,cE,am,be,bf,N,bg,O,an,bh,i,ao int32
var cF,cG,cH,cI,ap,bi,h,n,bj,P,aq,bk,cJ,cK,Q,R int32
var ar,cL,bl,as,at,au,bm,bn,bo,av,bp,aw,cM,e,cN,bq int32
var cO,cP,cQ,cR,cS,cT,o,br,cU,cV,cW,ax,cX,bs,cY,ay int32
var cZ,c0,c1,c2,az,c3,c4,c5,aA,bt,c6,c7,c8,c9,da,bu int32
var bv,bw,db,dc,dd,de,df,dg,bx,dh,di,j,f,y,by,bz int32
var dj,aB,dk,dl,dm,dn,do,aC,bA,aD,dp,bB,dq,aE,dr,ds int32
var dt,bC,bD,p,v,z,du,bE,dv,aF,dw,A,bF,dx,bG,aG int32
var bH,S,aH,aI,aJ,aK,dy,bI,aL,bJ,T,U,bK,dz,dA,bL int32
var aM,bM,aN,w,dB,dC,q,r,dD,dE,bN,bO,dF,dG,dH,dI int32
var dJ,V,dK,dL,dM,dN,dO,bP,dP,bQ,dQ,s,dR,bR,bS,dS int32
var dT,dU,B,dV,bT,bU,dW,bV,dX,dY,dZ,d0,d1,bW,d2,d3 int32
var d4,d5,d6,W,d7,aO,d8,bX,d9,ea,bY,eb,aP,aQ,ec,bZ int32
var aR,b0,X,Y,b1,ed,ee,b2,aS,b3,aT,x,aU,ef,b4,eg int32
var eh,b5,ei,ej,ek,el,em,en,eo,aV,ep,b6,eq,er,b7,es int32
var C,et,eu,ev,b8,ew,ex,ey,D,ez,eA,eB,eC,eD,eE,b9 int32
var eF,eG,ca,cb,eH,eI,eJ,cc,cd,aW,E,aX,aY,eK,eL,F int32
var eM,eN,eO,eP,eQ,ce,Z,aa,eR,cf,eS,eT,eU,eV,eW,aZ int32
var eX,eY,eZ,e0,e1,e2,k,e3,cg,e4,e5,ch,e6,b int32
var ci,e7,e8,a0,e9,fa,fb,cj,fc,fd,a1,fe,ff,ck,fg,fh int64
var a2,fi int64
_,_,_,_=eC,e7,fc,fg
cl=m.G0
cm=m.G4
if cl-cm<65536{goto Z
}
cn=m.G0
c=cn-128
m.G0=c
d= *_i32(a,uint32(l0)+16)
if l2!=3{goto aa
}
G=0
ab:if l3==0{goto z
}
cp= *_i32(a,uint32(l3))
if d!=cp{goto z
}
cq= *_i32(a,uint32(l3)+4)
cr= *_i32(a,uint32(l3)+8)
h=cq
n=cr
ac:if 16<=h{goto ad
}
if h<0{goto ae
}
if h==0{A=n
goto e
}
e=n
A:cN= *_i32(a,uint32(e)+36)
bq= *_i32(a,uint32(cN))
if bq==0{goto af
}
ay= *_i32(a,uint32(l0)+16)
cZ=Fn13555(m,e,l1,bq,l0,l4)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if cZ==0{goto ag
}
if l3==0{goto d
}
c7= *(*int32)(unsafe.Add(a,_consts[57]))
if c7!=8755{goto d
}
c8= *_i32(a,uint32(ay)+280)
c9= *_i32(a,uint32(c8)+20)
if c9!=8630{goto d
}
da= *_i32(a,uint32(ay)+292)
if da!=0{goto d
}
bu= *(*int32)(unsafe.Add(a,_consts[8]))
if bu==0{goto o
}
bv= *_i32(a,uint32(bu)+12)
if bv==0{goto o
}
bw= *_i32(a,uint32(bv)+52)
if bw==0{goto o
}
db= *_i32(a,uint32(e)+32)
dc= *_i32(a,uint32(bw)+32)
if db==dc{goto d
}
o:dd= *_i32(a,uint32(e)+36)
de= *_i32(a,uint32(dd))
df=int32(*_u8(a,uint32(de)+5))
if df&16!=0{goto d
}
dg= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=dg|8
d:bx=int32(*_u8(a,uint32(l4)+8))
switch bx{case 0:b=28089048
goto b
default:case 10:goto c
}
if 5<uint32(l2){goto c
}
if int32(1)<<(uint(l2)%32)&38==0{goto c
}
if bx==8{goto c
}
dh= *_i32(a,uint32(ay)+4)
*_i32(a,uint32(c)+84)=l1
*_i32(a,uint32(c)+80)=dh
Fn13876(m,0,9024190,c+80)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
b=l4
b:m.G0=c+128
return b
Z:base.Wasm_trap_unreachable()
for{}
aa:co= *_i32(a,uint32(d)+240)
G=base.B2i32(co==0)
goto ab
B:Fn13207(m,l0)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
b=ch
goto b
p:eK= *_i32(a,uint32(l0)+12)
if uint32(eK)<1073741824{goto C
}
if E!=0{goto ah
}
ai:F=Fn13494(m,l0)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if F==0{goto aj
}
if aX!=0{goto q
}
eN= *_i32(a,uint32(F)+16)
eO=int32(*_u8(a,uint32(eN)+19))
if eO&64==0{goto q
}
if l2==3{goto ak
}
Z=1
al:aa=Fn13551(m,F,l1)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
cf= *_i32(a,uint32(aa))
if cf&Z!=0{goto q
}
*_i32(a,uint32(aa))=cf|Z
eS=Fn13554(m,F,l1,l2,l3,l4)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
eU= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=eU&(Z^ -1)
k=eS
f:if aY==0{b=k
goto b
}
e3= *_i32(a,uint32(l0))
cg=e3-1
*_i32(a,uint32(l0))=cg
if cg==0{goto am
}
e5= *_i32(a,uint32(l0)+4)
if e5&-1008!=0{b=k
goto b
}
ch=k
goto B
D:aW=cc
E=cd
aX=1
aY=0
goto p
r:bQ= *_i32(a,uint32(l0)+16)
if l2!=3{goto E
}
dQ= *_i32(a,uint32(bQ)+252)
if dQ==0{goto E
}
s=Fn13551(m,l0,l1)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
bR= *_i32(a,uint32(s))
bS=bR&8
if bS==0{goto an
}
if bR&1!=0{goto s
}
em= *_i32(a,uint32(l0)+16)
en= *_i32(a,uint32(em)+240)
if en!=0{b7=s
goto F
}
s:ca=28089048
cb=base.B2i32(bS==0)
ao:aW=ca
E=q
aX=0
aY=cb
goto p
c:b=l4
goto b
g:if l2==3{goto ap
}
bO=1
aq:dF= *_i32(a,uint32(l0)+12)
if dF&-1073741824!=1073741824{goto r
}
dG=int32(*_u8(a,uint32(l0)+15))
if dG&64!=0{goto ar
}
V=l0
as:dK= *_i32(a,uint32(V)+16)
dL=int32(*_u8(a,uint32(dK)+19))
if dL&64==0{goto r
}
dM=Fn13551(m,V,l1)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO= *_i32(a,uint32(dM))
if dO&bO==0{goto r
}
bP=Fn13554(m,V,l1,l2,l3,l4)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if bP!=28089048{b=bP
goto b
}
*_i32(a,uint32(l4)+8)=1
goto c
t:cj= *_i64(a,uint32(l1)+8)
if cj==0{goto at
}
a1=cj
au:aK= *_i32(a,uint32(S)+16)
dy= *_i32(a,uint32(S)+12)
bI= *_i32(a,uint32(aK+(dy|base.I32_wrap_i64(a1))<<2))
if bI== -1{goto av
}
aL=bI+aK
bJ= *_i32(a,uint32(aL)+24)
if bJ==l1{aN=aL
goto G
}
T=aL
U=bJ
aw:fe= *_i64(a,uint32(T)+16)
if fe!=a1{goto u
}
if U==0{goto u
}
bK= *_i32(a,uint32(U)+16)
dz= *_i32(a,uint32(l1)+16)
if bK!=dz{goto u
}
dA=Fn37983(m,U+20,l1+20,bK)
a=m.M
if dA==0{aN=T
goto G
}
u:bL= *_i32(a,uint32(T)+12)
if bL== -1{goto ax
}
aM=bL+aK
bM= *_i32(a,uint32(aM)+24)
if bM!=l1{T=aM
U=bM
goto aw
}
aN=aM
G:w=aN
H:if w==0{q=aH
r=aJ
goto g
}
if l3==0{b=w
goto b
}
dB= *_i32(a,uint32(aI))
dC= *_i32(a,uint32(dB)+16)
*_i32(a,uint32(l3)+4)=dC-w-2
b=w
goto b
i:bG= -1
aG=0
bH= *_i32(a,uint32(l0)+24)
if bH==aG{q=aG
r=bG
goto g
}
S=bH
aH=aG
aI=l0+24
aJ=bG
goto t
v:if l3==0{goto i
}
*_i64(a,uint32(l3)+4)=4294967295
*_i32(a,uint32(l3))=d
goto i
e:bF=0
dx= *(*int32)(unsafe.Add(a,_consts[21]))
if dx==bF{q=A
r=bF
goto g
}
b=28089048
goto b
I:aF=0
if G==aF{A=aF
goto e
}
Fn13548(m,t,d,l1)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
A=aF
goto e
h:du=int32(*_u8(a,uint32(p)+8))
if du!=0{b=p
goto b
}
bE=1
dv=int32(*_u8(a,uint32(p)+12))
if dv&bE==0{q=v
r=z
goto g
}
aW=p
E=v
aX=bE
aY=0
goto p
J:p=bC
v=0
z=bD
goto h
K:by= *_i32(a,uint32(f)+4)
if by&7296==0{p=j
v=f
z=y
goto h
}
if 5<uint32(l2){p=j
v=f
z=y
goto h
}
if int32(1)<<(uint(l2)%32)&38==0{p=j
v=f
z=y
goto h
}
if by&128==0{goto ay
}
az:bA=int32(*_u8(a,uint32(j)+8))
if bA==8{goto aA
}
aE=28089048
if base.B2i32(bA==0)&base.B2i32(l2==5)!=0{b=aE
goto b
}
dr=int32(*_u8(a,uint32(f)+4))
if dr&128!=0{goto aB
}
Fn12056(m,f,8411317)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
b=aE
goto b
z:cs= *_i32(a,uint32(d)+128)
if cs!=0{goto aC
}
aD:cw=int32(*_u8(a,uint32(l1)+20))
if cw!=0{goto v
}
cx= *_i32(a,uint32(l1)+16)
if cx==0{goto v
}
af=0
if G==af{A=af
goto e
}
Fn13545(m)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
A=af
goto e
aE:t= *_i32(a,uint32(J))
u= *_i32(a,uint32(t)+4)
if u&14==0{goto w
}
a9= *(*int32)(unsafe.Add(a,_consts[58]))
if a9==0{goto aF
}
g=a9
aG:cA= *_i32(a,uint32(t)+20)
if cA==g{goto w
}
if u&8!=0{goto aH
}
aI:if u&4!=0{goto aJ
}
cE= *_i32(a,uint32(t)+32)
am= *_i32(a,uint32(cE)+20)
if g==0{goto aK
}
be=1
if am==g{an=be
goto L
}
bf=am
aL:N= *_i32(a,uint32(bf)+8)
if N!=0{goto aM
}
aN:if N!=0{an=be
goto L
}
bg=g
aO:O= *_i32(a,uint32(bg)+8)
if am!=O{goto aP
}
aQ:an=base.B2i32(O!=0)
L:bh=an
aR:if bh==0{goto I
}
w:i=t
ao=u
M:if ao&16!=0{goto aS
}
cH= *_i32(a,uint32(i)+36)
if cH!=0{goto aT
}
cI= *_i32(a,uint32(i)+28)
if cI&33554431!=0{goto aU
}
ap=0
aV:bi= *_i32(a,uint32(i))
if l3!=0{goto aW
}
aX:h=bi
n=ap
goto ac
aC:a3=d+104
ci= *_i64(a,uint32(l1)+8)
if ci==0{goto aY
}
a0=ci
aZ:ab= *_i32(a,uint32(a3)+16)
ct= *_i32(a,uint32(a3)+12)
a4= *_i32(a,uint32(ab+(ct|base.I32_wrap_i64(a0))<<2))
if a4== -1{goto a0
}
ac=a4+ab
a5= *_i32(a,uint32(ac)+24)
if a5==l1{ae=ac
goto N
}
H=ac
I=a5
a1:e9= *_i64(a,uint32(H)+16)
if e9!=a0{goto x
}
if I==0{goto x
}
a6= *_i32(a,uint32(I)+16)
cu= *_i32(a,uint32(l1)+16)
if a6!=cu{goto x
}
cv=Fn37983(m,I+20,l1+20,a6)
a=m.M
if cv==0{ae=H
goto N
}
x:a7= *_i32(a,uint32(H)+12)
if a7== -1{goto a2
}
ad=a7+ab
a8= *_i32(a,uint32(ad)+24)
if a8!=l1{H=ad
I=a8
goto a1
}
ae=ad
N:J=ae
O:if J!=0{goto aE
}
goto aD
aY:e7=Fn13772(m,l1)
a=m.M
e8= *_i64(a,uint32(l1)+8)
a0=e8
goto aZ
a0:J=0
goto O
a2:J=0
goto O
a:return 0
aF:ba= *(*int32)(unsafe.Add(a,_consts[8]))
if ba!=0{goto a3
}
a4:aj=0
P:g=aj
goto aG
a3:ag=ba
a5:ah= *_i32(a,uint32(ag)+12)
if ah!=0{goto a6
}
a7:bb= *_i32(a,uint32(ag)+32)
if bb!=0{ag=bb
goto a5
}
goto a4
a6:ai= *_i32(a,uint32(ah)+12)
cz=int32(*_u8(a,uint32(ah)))
if cz!=1{aj=ai
goto P
}
if ai!=0{aj=ai
goto P
}
goto a7
aH:K=0
if g==K{l=K
goto j
}
if g==d{l=K
goto j
}
bc=d
a8:L= *_i32(a,uint32(bc)+8)
if L!=0{goto a9
}
ba:if L==0{l=K
goto j
}
bd=Fn13325(m,g+104,l1)
a=m.M
if bd==0{goto Q
}
ak= *_i32(a,uint32(bd))
cB=int32(*_u8(a,uint32(ak)+4))
if cB&4==0{goto Q
}
cC= *_i32(a,uint32(ak)+20)
if cC==g{l=ak
goto j
}
Q:l=0
j:if l!=0{goto bb
}
bc:if u&1!=0{goto w
}
goto aI
a9:if g!=L{bc=L
goto a8
}
goto ba
bb:al= *_i32(a,uint32(l)+4)
if u&16!=0{i=l
ao=al
goto M
}
if al&16==0{i=l
ao=al
goto M
}
goto bc
aJ:cD= *_i32(a,uint32(t)+20)
if cD!=d{goto v
}
goto I
aK:bh=0
goto aR
aM:if g!=N{bf=N
goto aL
}
goto aN
aP:if O!=0{bg=O
goto aO
}
goto aQ
aS:if G==0{goto i
}
cF= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c)+100)=l1
*_i32(a,uint32(c)+96)=cF
Fn13870(m,8,9113486,c+96)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto i
aT:if l3==0{e=i
goto A
}
*_i32(a,uint32(l3)+8)=i
*_i32(a,uint32(l3)+4)=1
*_i32(a,uint32(l3))=d
e=i
goto A
aU:ap=i
goto aV
aW: *_i32(a,uint32(l3)+8)=ap
*_i32(a,uint32(l3)+4)=bi
*_i32(a,uint32(l3))=d
goto aX
ad:bj=l0+h
if n!=0{j=bj
f=n
y=h
goto K
}
bC=bj
bD=h
goto J
ae:P= *_i32(a,uint32(l0)+24)
if P==0{q=n
r=h
goto g
}
aq=l0+24
if h== -1{goto bd
}
bk= -2-h
cJ= *_i32(a,uint32(P)+20)
if uint32(cJ<<5)<=uint32(bk){goto k
}
cK= *_i32(a,uint32(P)+16)
Q=cK+bk
R= *_i32(a,uint32(Q)+24)
if R==l1{b=Q
goto b
}
if R==0{goto k
}
fa= *_i64(a,uint32(Q)+16)
fb= *_i64(a,uint32(l1)+8)
if fa!=fb{goto k
}
ar= *_i32(a,uint32(R)+16)
cL= *_i32(a,uint32(l1)+16)
if ar!=cL{goto k
}
bl=20
as=0
if ar==as{aw=as
goto R
}
at=R+bl
au=l1+bl
bm=ar
be:bn=int32(*_u8(a,uint32(at)))
bo=int32(*_u8(a,uint32(au)))
if bn==bo{goto bf
}
aw=bn-bo
R:if aw==0{b=Q
goto b
}
k: *_i32(a,uint32(l3)+4)= -1
cM= *_i32(a,uint32(aq))
S=cM
aH=n
aI=aq
aJ=h
goto t
bd:S=P
aH=n
aI=aq
aJ= -1
goto t
bf:av=1
bp=bm-av
if bp!=0{at=at+av
au=au+av
bm=bp
goto be
}
aw=as
goto R
af:cO=int32(*_u8(a,uint32(e)+5))
if cO&2!=0{goto bg
}
if l3!=0{goto bh
}
bi:cT= *_i32(a,uint32(e))
o=l0+cT
br=int32(*_u8(a,uint32(o)+8))
if br==0{cc=o
cd=e
goto D
}
if 5<uint32(l2){b=o
goto b
}
if int32(1)<<(uint(l2)%32)&38==0{b=o
goto b
}
if br!=8{goto bj
}
ax= *_i32(a,uint32(o))
cX= *_i32(a,uint32(o)+4)
bs= *_i32(a,uint32(o)+8)
*_i32(a,uint32(l4)+8)=bs
*_i32(a,uint32(l4)+4)=cX
*_i32(a,uint32(l4))=ax
if bs&65280==0{goto c
}
cY= *_i32(a,uint32(ax))
*_i32(a,uint32(ax))=cY+1
b=l4
goto b
bg:cP= *_i32(a,uint32(l0)+16)
cQ= *_i32(a,uint32(cP)+4)
*_i32(a,uint32(c)+68)=l1
*_i32(a,uint32(c)+64)=cQ
Fn13876(m,0,9199696,c- -64)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
b=28089048
goto b
bh:cS= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=cS|2
goto bi
bj:cU= *_i32(a,uint32(l0)+16)
cV= *_i32(a,uint32(cU)+4)
*_i32(a,uint32(c)+52)=l1
*_i32(a,uint32(c)+48)=cV
Fn13876(m,0,9024190,c+48)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
b=o
goto b
ag:c1= *(*int32)(unsafe.Add(a,_consts[21]))
if c1!=0{goto bk
}
if l3==0{goto l
}
c2= *(*int32)(unsafe.Add(a,_consts[8]))
az= *_i32(a,uint32(c2))
if az==0{goto l
}
c3=int32(*_u8(a,uint32(az)+24))
if c3!=82{goto l
}
c4=int32(*_u8(a,uint32(az)+25))
if c4!=0{goto l
}
c5= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+4)=c5|2
l:aA= *_i32(a,uint32(e))
bt=l0+aA
c6= *_i32(a,uint32(e)+28)
if c6&33554431==0{bC=bt
bD=aA
goto J
}
j=bt
f=e
y=aA
goto K
bk:b=28089048
goto b
ay:bz= *(*int32)(unsafe.Add(a,_consts[58]))
if bz==0{goto bl
}
aB=bz
bm:dk= *_i32(a,uint32(f)+20)
if aB==dk{goto bn
}
dl=int32(*_u8(a,uint32(f)+5))
if dl&8==0{goto bo
}
dm= *_i32(a,uint32(f)+32)
dn= *_i32(a,uint32(dm)+20)
do=Fn13547(m,dn,aB)
a=m.M
aC=do
S:if aC!=0{p=j
v=f
z=y
goto h
}
goto az
bl:dj=Fn12017(m)
a=m.M
aB=dj
goto bm
bn:aC=1
goto S
bo:aC=0
goto S
aA:aD= *_i32(a,uint32(j))
dp= *_i32(a,uint32(j)+4)
bB= *_i32(a,uint32(j)+8)
*_i32(a,uint32(l4)+8)=bB
*_i32(a,uint32(l4)+4)=dp
*_i32(a,uint32(l4))=aD
if bB&65280==0{goto c
}
dq= *_i32(a,uint32(aD))
*_i32(a,uint32(aD))=dq+1
b=l4
goto b
aB:Fn12054(m,f)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
b=aE
goto b
at:fc=Fn13772(m,l1)
a=m.M
fd= *_i64(a,uint32(l1)+8)
a1=fd
goto au
av:w=0
goto H
ax:w=0
goto H
ap:dD= *_i32(a,uint32(l0)+16)
dE= *_i32(a,uint32(dD)+252)
if dE!=0{goto bp
}
bN=1
bq:bO=bN
goto aq
bp:bN=8
goto bq
ar:ff=int64(*_u32(a,uint32(l0)+8))
dH=Fn13327(m,28089768,ff)
a=m.M
dI= *_i32(a,uint32(dH))
dJ= *_i32(a,uint32(dI))
V=dJ
goto as
T:Fn13596(m,l0)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
b=l4
goto b
br:eH= *_i32(a,uint32(l0)+16)
Fn13557(m,eH,l1)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
b=aV
goto b
bs:if r==0{goto br
}
ca=aV
cb=0
goto ao
U:et= *_i32(a,uint32(C))
*_i32(a,uint32(C))=et|1
Fn13556(m,l0,l1,l4)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev= *_i32(a,uint32(C))
*_i32(a,uint32(C))=ev& -2
b8=int32(*_u8(a,uint32(l4)+8))
switch b8{case 0:D=28089048
goto bt
default:case 10:goto m
}
if 5<uint32(l2){goto m
}
if int32(1)<<(uint(l2)%32)&38==0{goto m
}
if b8==8{goto m
}
ew= *_i32(a,uint32(l0)+16)
ex= *_i32(a,uint32(ew)+4)
*_i32(a,uint32(c)+36)=l1
*_i32(a,uint32(c)+32)=ex
Fn13870(m,8,8523086,c+32)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
m:D=l4
bt:if q!=0{goto bu
}
bv:eE= *_i32(a,uint32(l0))
b9=eE-1
*_i32(a,uint32(l0))=b9
if b9==0{goto bw
}
eG= *_i32(a,uint32(l0)+4)
if eG&-1008==0{ch=D
goto B
}
b=D
goto b
F:es= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=es+1
C=b7
goto U
E:aV=28089048
ep= *_i32(a,uint32(bQ)+240)
if ep==0{cc=aV
cd=q
goto D
}
b6=Fn13551(m,l0,l1)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
er=int32(*_u8(a,uint32(b6)))
if er&1!=0{goto bs
}
b7=b6
goto F
V:Fn13207(m,l0)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
b=l4
goto b
an:dS= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=dS+1
dT= *_i32(a,uint32(s))
*_i32(a,uint32(s))=dT|8
dU=m.G0
B=dU-16
m.G0=B
*_i32(a,uint32(B))=l1
dV= *_i32(a,uint32(l1)+4)
if dV&64!=0{goto bx
}
bT=262
by: *_i32(a,uint32(B)+8)=bT
bU= *_i32(a,uint32(l0)+16)
dW= *_i32(a,uint32(bU)+252)
bV=0
Fn12023(m,dW,l0,bU,c+112,1,B,bV,bV)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
m.G0=B+16
dY= *_i32(a,uint32(s))
*_i32(a,uint32(s))=dY& -9
dZ=Fn13668(m,c+112)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if dZ==0{goto bz
}
Fn13803(m,c+112)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if 16<=r{goto bA
}
if 0<=r{goto n
}
aP= *_i32(a,uint32(l0)+24)
if aP==0{goto n
}
ck= *_i64(a,uint32(l1)+8)
if ck==0{goto bB
}
a2=ck
bC:aQ= *_i32(a,uint32(aP)+16)
ec= *_i32(a,uint32(aP)+12)
bZ= *_i32(a,uint32(aQ+(ec|base.I32_wrap_i64(a2))<<2))
if bZ== -1{goto bD
}
aR=bZ+aQ
b0= *_i32(a,uint32(aR)+24)
if b0==l1{aT=aR
goto W
}
X=aR
Y=b0
bE:fi= *_i64(a,uint32(X)+16)
if fi!=a2{goto y
}
if Y==0{goto y
}
b1= *_i32(a,uint32(Y)+16)
ed= *_i32(a,uint32(l1)+16)
if b1!=ed{goto y
}
ee=Fn37983(m,Y+20,l1+20,b1)
a=m.M
if ee==0{aT=X
goto W
}
y:b2= *_i32(a,uint32(X)+12)
if b2== -1{goto bF
}
aS=b2+aQ
b3= *_i32(a,uint32(aS)+24)
if b3!=l1{X=aS
Y=b3
goto bE
}
aT=aS
W:x=aT
X:if x==0{goto n
}
aU= *_i32(a,uint32(x))
ef= *_i32(a,uint32(x)+4)
b4= *_i32(a,uint32(x)+8)
*_i32(a,uint32(l4)+8)=b4
*_i32(a,uint32(l4)+4)=ef
*_i32(a,uint32(l4))=aU
if b4&65280!=0{goto bG
}
bH:eh= *_i32(a,uint32(l0))
b5=eh-1
*_i32(a,uint32(l0))=b5
if b5==0{goto T
}
ei= *_i32(a,uint32(l0)+4)
if ei&-1008==0{goto V
}
b=l4
goto b
bx:bT=6
goto by
bz:d1= *_i32(a,uint32(l0))
bW=d1-1
*_i32(a,uint32(l0))=bW
if bW==0{goto bI
}
d3= *_i32(a,uint32(l0)+4)
if d3&-1008!=0{goto Y
}
Fn13207(m,l0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
Y:Fn13803(m,c+112)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
b=28089048
goto b
bI:Fn13596(m,l0)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
goto Y
n:ej= *_i32(a,uint32(l0)+16)
ek= *_i32(a,uint32(ej)+240)
if ek==0{goto s
}
el=int32(*_u8(a,uint32(s)))
if el&1!=0{goto s
}
C=s
goto U
bA:W=l0+r
d7=int32(*_u8(a,uint32(W)+8))
if d7==0{goto n
}
aO= *_i32(a,uint32(W))
d8= *_i32(a,uint32(W)+4)
bX= *_i32(a,uint32(W)+8)
*_i32(a,uint32(l4)+8)=bX
*_i32(a,uint32(l4)+4)=d8
*_i32(a,uint32(l4))=aO
if bX&65280!=0{goto bJ
}
bK:ea= *_i32(a,uint32(l0))
bY=ea-1
*_i32(a,uint32(l0))=bY
if bY==0{goto T
}
eb= *_i32(a,uint32(l0)+4)
if eb&-1008==0{goto V
}
b=l4
goto b
bJ:d9= *_i32(a,uint32(aO))
*_i32(a,uint32(aO))=d9+1
goto bK
bB:fg=Fn13772(m,l1)
a=m.M
fh= *_i64(a,uint32(l1)+8)
a2=fh
goto bC
bD:x=0
goto X
bF:x=0
goto X
bG:eg= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=eg+1
goto bH
bu:ez= *_i32(a,uint32(l0)+16)
eA= *_i32(a,uint32(ez)+240)
eB= *_i32(a,uint32(eA)+4)
eC=Fn12094(m,q,D,int32(uint32(eB)>>31),1)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
goto bv
bw:Fn13596(m,l0)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
b=D
goto b
C:aZ=28089048
if l2==3{k=aZ
goto f
}
if E!=0{goto bL
}
e0= *_i32(a,uint32(l0)+16)
e1= *_i32(a,uint32(e0)+4)
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=e1
Fn13870(m,2,9200486,c)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
k=aZ
goto f
ah:eL=int32(*_u8(a,uint32(aW)+12))
if eL&4==0{goto C
}
goto ai
aj:k=28089048
goto f
q:eV=Fn13554(m,F,l1,l2,l3,l4)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
k=eV
goto f
ak:eP= *_i32(a,uint32(l0)+16)
eQ= *_i32(a,uint32(eP)+252)
if eQ!=0{goto bM
}
ce=1
bN:Z=ce
goto al
bM:ce=8
goto bN
bL:eX= *_i32(a,uint32(E)+20)
eY= *_i32(a,uint32(eX)+4)
*_i32(a,uint32(c)+20)=l1
*_i32(a,uint32(c)+16)=eY
Fn13876(m,0,8726567,c+16)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
k=aZ
goto f
am:Fn13596(m,l0)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
b=k
goto b
}
func Fn14899(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var eN,ks,cT,bI,bJ,eO,ci,eP,eQ,eR,cU,kt,eS,eT,ku,eU int32
var cj,eV,cV,eW,cW,Y,eX,eY,eZ,b,g,Z,i,d,w,c int32
var h,j,cX,p,q,aa,s,ab,x,J,ac,ad,ck,y,e0,kv int32
var kw,bK,e1,e2,e3,e4,bL,e5,e6,e7,e8,e9,bM,ae,kx,ky int32
var fa,cY,af,kz,kA,fb,cZ,P,fc,c0,cl,z,kB,fd,fe,kC int32
var c1,kD,ff,kE,fg,fh,cm,fi,kF,fj,ag,fk,kG,fl,kH,kI int32
var fm,fn,fo,fp,c2,fq,c3,fr,ah,ai,fs,c4,ft,kJ,kK,fu int32
var fv,cn,fw,c5,fx,fy,fz,aj,bN,kL,kM,fA,ak,c6,kN,kO int32
var fB,al,am,fC,fD,c7,c8,fE,c9,co,A,kP,fF,fG,kQ,da int32
var kR,kS,fH,fI,cp,fJ,kT,fK,an,fL,fM,kU,fN,fO,fP,fQ int32
var db,fR,dc,fS,ao,ap,fT,dd,fU,kV,kW,fV,fW,cq,fX,de int32
var fY,fZ,f0,aq,bO,kX,kY,f1,ar,df,kZ,k0,f2,as,at,f3 int32
var f4,dg,dh,f5,di,cr,B,k1,f6,f7,k2,dj,k3,k4,f8,f9 int32
var cs,ga,k5,gb,au,gc,gd,k6,ge,gf,gg,gh,dk,gi,dl,gj int32
var av,aw,gk,dm,gl,k7,k8,gm,gn,ct,gp,dn,gq,gr,gs,ax int32
var bP,k9,la,gt,ay,do,lb,lc,gu,az,aA,gv,gw,dp,dq,Q int32
var ld,cu,dr,le,ds,R,k,aB,S,e,lf,lg,bQ,gx,gy,gz int32
var aC,gA,gB,gC,gD,aD,bR,lh,li,gE,aE,dt,lj,lk,du,gF int32
var dv,l,r,n,gG,dw,cv,C,ll,gH,gI,lm,dx,ln,gJ,lo int32
var gK,gL,cw,gM,lp,gN,aF,gO,lq,gP,lr,ls,gQ,gR,gS,gT int32
var dy,dz,gU,aG,aH,gV,dA,gW,lt,lu,gX,gY,cx,gZ,dB,g0 int32
var g1,g2,aI,bS,lv,lw,g3,aJ,dC,lx,ly,g4,aK,aL,g5,g6 int32
var dD,dE,g7,dF,cy,D,lz,g8,g9,lA,dG,lB,lC,ha,hb,cz int32
var hc,lD,hd,aM,he,hf,lE,hg,hh,hi,hj,dH,dI,hk,aN,aO int32
var hl,dJ,hm,lF,lG,hn,ho,cA,hp,dK,hq,hr,hs,aP,bT,lH int32
var lI,ht,aQ,dL,lJ,lK,hu,aR,aS,hv,hw,dM,dN,hx,dO,cB int32
var E,lL,hy,hz,lM,dP,lN,lO,hA,hB,cC,hC,lP,hD,aT,hE int32
var hF,lQ,hG,hH,hI,hJ,dQ,dR,hK,aU,aV,hL,dS,hM,lR,lS int32
var hN,hO,cD,hP,dT,hQ,hR,hS,aW,bU,lT,lU,hT,aX,dU,lV int32
var lW,hU,aY,aZ,hV,hW,dV,dW,bV,hX,hY,f,lX,lY,bW,hZ int32
var h0,h1,a0,h2,h3,h4,h5,a1,bX,lZ,l5,h6,a2,dX,l6,l7 int32
var dY,h7,dZ,K,T,L,h8,d0,cE,F,l8,h9,ia,l9,d1,ma int32
var ib,mb,ic,id,cF,ie,mc,ig,a3,ih,md,ii,me,mf,ij,ik int32
var il,im,d2,d3,in,a4,a5,io,d4,ip,mg,mh,iq,ir,cG,is int32
var d5,it,iu,iv,a6,bY,mi,mj,iw,a7,d6,mk,ml,ix,a8,a9 int32
var iy,iz,d7,d8,iA,d9,cH,G,mm,iB,iC,mn,ea,mo,mp,iD int32
var iE,cI,iF,mq,iG,ba,iH,iI,mr,iJ,iK,iL,iM,eb,ec,iN int32
var bb,bc,iO,ed,iP,ms,mt,iQ,iR,cJ,iS,ee,iT,iU,iV,bd int32
var bZ,mu,mv,iW,be,ef,mw,mx,iX,bf,bg,iY,iZ,eg,eh,i0 int32
var ei,cK,H,my,i1,i2,mz,ej,mA,mB,i3,i4,cL,i5,mC,i6 int32
var bh,i7,i8,mD,i9,ja,jb,jc,ek,el,jd,bi,bj,je,em,jf int32
var mE,mF,jg,jh,cM,ji,en,jj,jk,jl,bk,b0,mG,mH,jm,bl int32
var eo,mI,mJ,jn,bm,bn,jo,jp,ep,eq,b1,jq,jr,b2,er,es int32
var I,t,N,cN,et,b3,mK,js,mL,eu,b4,b5,cO,O,ev,ew int32
var U,V,cP,b6,bo,jt,ju,jv,jw,jx,jy,b7,bp,jz,jA,jB int32
var jC,bq,ex,jD,ey,ez,jE,mM,eA,jF,jG,jH,jI,jJ,u,v int32
var mN,jK,mO,jL,mP,jM,mQ,jN,mR,jO,mS,jP,mT,jQ,mU,jR int32
var jS,mV,eB,mW,mX,mY,jT,W,jU,mZ,jV,m0,cQ,o,eC,X int32
var eD,jW,eE,br,eF,m1,m2,b8,eG,jX,jY,jZ,j0,b9,j1,j2 int32
var j3,j4,j5,bs,ca,m3,m4,j6,bt,eH,m5,m6,j7,cR,j8,m7 int32
var bu,j9,m8,ka,m9,kb,bv,cb,cc,bw,bx,by,bz,bA,bB,cd int32
var bC,bD,ce,bE,cf,bF,cg,ch,bG,bH,eI,kc,cS,kd,ke,eJ int32
var eK,kf,eL,kg,kh,ki,eM,kj,kk,kl int32
var km,na,nb,kn,nc,nd,ko,ne,nf,kp,ng,nh,kq,ni,nj,kr int64
var nk,nl,nm,nn,no,np,nq,nr,ns,nt,nu,nv,nw,nx,ny,nz int64
var nA,nB int64
_=ld
eN=0
ks=m.G0
cT=ks-16
m.G0=cT
bI= *_i32(a,uint32(l2)+4)
bJ= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=eN
eO= *_i32(a,uint32(l0)+4)
ci= *_i32(a,uint32(l0)+12)
eP=eO+ci
eQ=base.B2i32(l3==eP)
eR=l3+eQ
cU=eR-eO
kt= *_i32(a,uint32(l0)+184)
eS=int32(1)<<(uint(kt)%32)
if uint32(eS)<uint32(cU-ci){goto aL
}
eT=ci
aM:ku= *_i32(a,uint32(l0)+24)
if ku!=0{goto aN
}
eU=eT
aO:cj=cU-eU
eV=base.B2i32(uint32(cj)<uint32(bJ))
if uint32(cj)<uint32(bJ){goto aP
}
cV=bJ
aQ:eW=base.B2i32(uint32(cj)<uint32(bI))
if uint32(cj)<uint32(bI){goto aR
}
cW=bI
aS:Y=l3+l4
if eQ<l4-8{goto aT
}
eI=l2
kc=l3
cS=cV
kd=Y
ke=cT
eJ=cW
eK=bJ
kf=bI
eL=eV
kg=eW
aU:if eL!=0{goto aV
}
kh=0
aW:if cS!=0{goto aX
}
ki=kh
aY: *_i32(a,uint32(eI))=ki
if kg!=0{goto aZ
}
eM=0
a0:if cS!=0{goto a1
}
kj=eM
a2:if eL!=0{goto a3
}
kk=eM
a4:if eJ!=0{goto a5
}
kl=kk
a6: *_i32(a,uint32(eI)+4)=kl
m.G0=ke+16
return kd-kc
aL:eT=cU-eS
goto aM
aN:eU=ci
goto aO
aP:cV=eN
goto aQ
aR:cW=0
goto aS
aT:eX=4
eY= *_i32(a,uint32(l0)+200)
if uint32(eY)<=uint32(eX){goto a7
}
eZ=eY
a8:b=l0
g=l1
Z=l2
i=l3
d=eR
w=cV
c=Y
h=cT
j=Y-3
cX=cW
p=Y-8
q=Y-32
aa=bJ
s=Y-1
ab=bI
x=eZ-4
J=eP
ac=eV
ad=eW
a9:ck=0
y=ck-w
e0=d+1
if w==ck{P=ck
goto j
}
kv= *_i32(a,uint32(e0-w))
kw= *_i32(a,uint32(d)+1)
if kv!=kw{P=ck
goto j
}
bK=d+5
e1=bK+y
if uint32(j)<=uint32(bK){goto ba
}
e2= *_i32(a,uint32(e1))
e3= *_i32(a,uint32(bK))
if e2!=e3{goto bb
}
e4=d+9
bL=0
bc:e5=bL+e4
if uint32(j)<=uint32(e5){goto bd
}
e6=bL+4
e7= *_i32(a,uint32(bL+(e4+y)))
e8= *_i32(a,uint32(e5))
if e7==e8{bL=e6
goto bc
}
cZ=int32(uint32(base.I32_ctz(e8^e7))>>3)+e6
k:P=cZ+4
j: *_i32(a,uint32(h)+12)=999999999
switch x{case 0:goto be
case 1:goto bf
default:}
f5= *_i32(a,uint32(b)+188)
di= *_i32(a,uint32(b)+16)
cr= *_i32(a,uint32(b)+4)
B=d-cr
k1= *_i32(a,uint32(b)+184)
f6=int32(1)<<(uint(k1)%32)
if uint32(f6)<uint32(B-di){goto bg
}
f7=di
bh:k2= *_i32(a,uint32(b)+24)
if k2!=0{goto bi
}
dj=f7
bj:k3= *_i32(a,uint32(b)+196)
k4= *_i32(a,uint32(b)+192)
kn=base.I64_extend_i32_u(64-k4)
f8= *_i32(a,uint32(b)+92)
f9= *_i32(a,uint32(b)+100)
cs= *_i32(a,uint32(b)+28)
if uint32(B)<=uint32(cs){goto l
}
ga= -1
k5= *_i32(a,uint32(b)+220)
if uint32(B)<uint32(cs){goto bk
}
gb=B
bl:au=cs
bm:gc=2
nc= *_i64(a,uint32(au+cr))
gd=f8+base.I32_wrap_i64(int64(uint64(nc*-3523014627193847808)>>(uint(kn)%64)))<<(uint(gc)%32)
k6= *_i32(a,uint32(gd))
*_i32(a,uint32(f9+au&int32(int64(ga<<(uint(f5)%32))^int64(ga))<<(uint(gc)%32)))=k6
*_i32(a,uint32(gd))=au
if k5!=0{goto l
}
if au!=gb-1{au=au+1
goto bm
}
l: *_i32(a,uint32(b)+28)=B
nd= *_i64(a,uint32(d))
ge= *_i32(a,uint32(f8+base.I32_wrap_i64(int64(uint64(nd*-3523014627193847808)>>(uint(kn)%64)))<<2))
if uint32(ge)<uint32(dj){dp=3
goto m
}
gf=int32(1)<<(uint(f5)%32)
gg=B-gf
if uint32(gg)<=uint32(B){goto bn
}
gh=0
bo:dk=1
gi=4
dl=3
gj=c-dl
av=dl
aw=ge
gk=dk<<(uint(k3)%32)
bp:dm=aw+cr
gl=3
k7= *_i32(a,uint32(dm+av-gl))
k8= *_i32(a,uint32(d+av-gl))
if k7!=k8{aA=av
goto n
}
if uint32(gj)<=uint32(d){goto bq
}
gm= *_i32(a,uint32(dm))
gn= *_i32(a,uint32(d))
if gm==gn{goto br
}
az=int32(uint32(base.I32_ctz(gm^gn))>>3)
o:if uint32(az)<=uint32(av){aA=av
goto n
}
*_i32(a,uint32(h+12))=B+dl-aw
if d+az==c{dp=az
goto m
}
aA=az
n:if uint32(aw)<=uint32(gh){goto bs
}
gv=gk-1
if gv==0{goto bt
}
gw= *_i32(a,uint32(f9+aw&(gf-dk)<<2))
if uint32(dj)<=uint32(gw){av=aA
aw=gw
gk=gv
goto bp
}
dp=aA
m:dq=dp
p:Q=dq
q:ld=base.B2i32(uint32(P)<uint32(Q))
if uint32(P)<uint32(Q){goto bu
}
cu=P
bv:if 4<=uint32(cu){goto bw
}
jT=d-i
*_i32(a,uint32(b)+220)=base.B2i32(2047<uint32(jT))
cb=b
cc=g
bw=Z
bx=i
by=d+int32(uint32(jT)>>8)+1
bz=w
bA=c
bB=h
cd=j
bC=cX
bD=p
ce=q
bE=aa
cf=s
bF=ab
cg=x
ch=J
bG=ac
bH=ad
c:if uint32(by)<uint32(bD){b=cb
g=cc
Z=bw
i=bx
d=by
w=bz
c=bA
h=bB
j=cd
cX=bC
p=bD
q=ce
aa=bE
s=cf
ab=bF
x=cg
J=ch
ac=bG
ad=bH
goto a9
}
eI=bw
kc=bx
cS=bz
kd=bA
ke=bB
eJ=bC
eK=bE
kf=bF
eL=bG
kg=bH
goto aU
a7:eZ=eX
goto a8
bb:cZ=int32(uint32(base.I32_ctz(e3^e2))>>3)
goto k
r:if uint32(s)<=uint32(ae){cY=bM
af=ae
goto s
}
kx=int32(*_u16(a,uint32(bM)))
ky=int32(*_u16(a,uint32(ae)))
if kx!=ky{cY=bM
af=ae
goto s
}
fa=2
cY=bM+fa
af=ae+fa
s:if uint32(af)<uint32(c){goto bx
}
fb=af
by:cZ=fb-bK
goto k
ba:bM=e1
ae=bK
goto r
bd:e9=d+bL+9
bM=e9+y
ae=e9
goto r
bx:kz=int32(*_u8(a,uint32(cY)))
kA=int32(*_u8(a,uint32(af)))
fb=af+base.B2i32(kz==kA)
goto by
f: *_i32(a,uint32(W))=I
*_u16(a,uint32(W)+4)=uint16(U)
jU=ev-3
if 65536<=uint32(jU){goto bz
}
bA: *_u16(a,uint32(W)+6)=uint16(jU)
jV=W+8
*_i32(a,uint32(g)+4)=jV
m0= *_i32(a,uint32(b)+220)
if m0!=0{goto bB
}
bC:cQ=O+ev
if cO==0{goto t
}
if uint32(p)<uint32(cQ){goto t
}
eC=cQ
eD=cO
eE=jV
eF=ew
o=eC
X=eD
jW=eE
br=eF
bD:m1= *_i32(a,uint32(o))
m2= *_i32(a,uint32(o-X))
if m1!=m2{goto bE
}
b8=o+4
eG=0-X
jX=b8+eG
if uint32(j)<=uint32(b8){goto bF
}
jY= *_i32(a,uint32(jX))
jZ= *_i32(a,uint32(b8))
if jY!=jZ{goto bG
}
j0=o+8
b9=0
bH:j1=b9+j0
if uint32(j)<=uint32(j1){goto bI
}
j2=b9+4
j3= *_i32(a,uint32(b9+(j0+eG)))
j4= *_i32(a,uint32(j1))
if j3==j4{b9=j2
goto bH
}
cR=int32(uint32(base.I32_ctz(j3^j4))>>3)+j2
u:if uint32(o)<=uint32(q){goto bJ
}
bu=jW
bK:j9=1
*_i32(a,uint32(bu))=j9
m8=0
*_u16(a,uint32(bu)+4)=uint16(m8)
ka=cR+j9
if 65536<=uint32(ka){goto bL
}
bM: *_u16(a,uint32(bu)+6)=uint16(ka)
kb=bu+8
*_i32(a,uint32(g)+4)=kb
bv=o+cR+4
if br==0{goto bN
}
if uint32(bv)<=uint32(p){eC=bv
eD=br
eE=kb
eF=X
o=eC
X=eD
jW=eE
br=eF
goto bD
}
cb=b
cc=g
bw=Z
bx=bv
by=bv
bz=X
bA=c
bB=h
cd=j
bC=br
bD=p
ce=q
bE=aa
cf=s
bF=ab
cg=x
ch=J
bG=ac
bH=ad
goto c
bf:fE= *_i32(a,uint32(b)+188)
c9= *_i32(a,uint32(b)+16)
co= *_i32(a,uint32(b)+4)
A=d-co
kP= *_i32(a,uint32(b)+184)
fF=int32(1)<<(uint(kP)%32)
if uint32(fF)<uint32(A-c9){goto bO
}
fG=c9
bP:kQ= *_i32(a,uint32(b)+24)
if kQ!=0{goto bQ
}
da=fG
bR:kR= *_i32(a,uint32(b)+196)
kS= *_i32(a,uint32(b)+192)
km=base.I64_extend_i32_u(64-kS)
fH= *_i32(a,uint32(b)+92)
fI= *_i32(a,uint32(b)+100)
cp= *_i32(a,uint32(b)+28)
if uint32(A)<=uint32(cp){goto v
}
fJ= -1
kT= *_i32(a,uint32(b)+220)
if uint32(A)<uint32(cp){goto bS
}
fK=A
bT:an=cp
bU:fL=2
na= *_i64(a,uint32(an+co))
fM=fH+base.I32_wrap_i64(int64(uint64(na*-3523014627271114752)>>(uint(km)%64)))<<(uint(fL)%32)
kU= *_i32(a,uint32(fM))
*_i32(a,uint32(fI+an&int32(int64(fJ<<(uint(fE)%32))^int64(fJ))<<(uint(fL)%32)))=kU
*_i32(a,uint32(fM))=an
if kT!=0{goto v
}
if an!=fK-1{an=an+1
goto bU
}
v: *_i32(a,uint32(b)+28)=A
nb= *_i64(a,uint32(d))
fN= *_i32(a,uint32(fH+base.I32_wrap_i64(int64(uint64(nb*-3523014627271114752)>>(uint(km)%64)))<<2))
if uint32(fN)<uint32(da){dg=3
goto w
}
fO=int32(1)<<(uint(fE)%32)
fP=A-fO
if uint32(fP)<=uint32(A){goto bV
}
fQ=0
bW:db=1
fR=4
dc=3
fS=c-dc
ao=dc
ap=fN
fT=db<<(uint(kR)%32)
bX:dd=ap+co
fU=3
kV= *_i32(a,uint32(dd+ao-fU))
kW= *_i32(a,uint32(d+ao-fU))
if kV!=kW{at=ao
goto x
}
if uint32(fS)<=uint32(d){goto bY
}
fV= *_i32(a,uint32(dd))
fW= *_i32(a,uint32(d))
if fV==fW{goto bZ
}
as=int32(uint32(base.I32_ctz(fV^fW))>>3)
y:if uint32(as)<=uint32(ao){at=ao
goto x
}
*_i32(a,uint32(h+12))=A+dc-ap
if d+as==c{dg=as
goto w
}
at=as
x:if uint32(ap)<=uint32(fQ){goto b0
}
f3=fT-1
if f3==0{goto b1
}
f4= *_i32(a,uint32(fI+ap&(fO-db)<<2))
if uint32(da)<=uint32(f4){ao=at
ap=f4
fT=f3
goto bX
}
dg=at
w:dh=dg
z:Q=dh
goto q
be:fc= *_i32(a,uint32(b)+188)
c0= *_i32(a,uint32(b)+16)
cl= *_i32(a,uint32(b)+4)
z=d-cl
kB= *_i32(a,uint32(b)+184)
fd=int32(1)<<(uint(kB)%32)
if uint32(fd)<uint32(z-c0){goto b2
}
fe=c0
b3:kC= *_i32(a,uint32(b)+24)
if kC!=0{goto b4
}
c1=fe
b5:kD= *_i32(a,uint32(b)+192)
ff=32-kD
kE= *_i32(a,uint32(b)+196)
fg= *_i32(a,uint32(b)+92)
fh= *_i32(a,uint32(b)+100)
cm= *_i32(a,uint32(b)+28)
if uint32(z)<=uint32(cm){goto A
}
fi= -1
kF= *_i32(a,uint32(b)+220)
if uint32(z)<uint32(cm){goto b6
}
fj=z
b7:ag=cm
b8:fk=2
kG= *_i32(a,uint32(ag+cl))
fl=fg+int32(uint32(kG*-1640531535)>>(uint(ff)%32))<<(uint(fk)%32)
kH= *_i32(a,uint32(fl))
*_i32(a,uint32(fh+ag&int32(int64(fi<<(uint(fc)%32))^int64(fi))<<(uint(fk)%32)))=kH
*_i32(a,uint32(fl))=ag
if kF!=0{goto A
}
if ag!=fj-1{ag=ag+1
goto b8
}
A: *_i32(a,uint32(b)+28)=z
kI= *_i32(a,uint32(d))
fm= *_i32(a,uint32(fg+int32(uint32(kI*-1640531535)>>(uint(ff)%32))<<2))
if uint32(fm)<uint32(c1){c7=3
goto B
}
fn=int32(1)<<(uint(fc)%32)
fo=z-fn
if uint32(fo)<=uint32(z){goto b9
}
fp=0
ca:c2=1
fq=4
c3=3
fr=c-c3
ah=fm
ai=c3
fs=c2<<(uint(kE)%32)
cb:c4=ah+cl
ft=3
kJ= *_i32(a,uint32(c4+ai-ft))
kK= *_i32(a,uint32(d+ai-ft))
if kJ!=kK{am=ai
goto C
}
if uint32(fr)<=uint32(d){goto cc
}
fu= *_i32(a,uint32(c4))
fv= *_i32(a,uint32(d))
if fu==fv{goto cd
}
al=int32(uint32(base.I32_ctz(fu^fv))>>3)
D:if uint32(al)<=uint32(ai){am=ai
goto C
}
*_i32(a,uint32(h+12))=z+c3-ah
if d+al==c{c7=al
goto B
}
am=al
C:if uint32(ah)<=uint32(fp){goto ce
}
fC=fs-1
if fC==0{goto cf
}
fD= *_i32(a,uint32(fh+ah&(fn-c2)<<2))
if uint32(c1)<=uint32(fD){ah=fD
ai=am
fs=fC
goto cb
}
c7=am
B:c8=c7
E:Q=c8
goto q
b2:fe=z-fd
goto b3
b4:c1=c0
goto b5
b6:fj=cm
goto b7
b9:fp=fo
goto ca
F:if uint32(c-c2)<=uint32(aj){ak=aj
c6=bN
goto G
}
kL=int32(*_u16(a,uint32(bN)))
kM=int32(*_u16(a,uint32(aj)))
if kL!=kM{ak=aj
c6=bN
goto G
}
fA=2
ak=aj+fA
c6=bN+fA
G:if uint32(ak)<uint32(c){goto cg
}
fB=ak
ch:al=fB-d
goto D
cc:aj=d
bN=c4
goto F
cd:cn=0
ci:fw=cn+(ah+(cl+fq))
c5=d+fq+cn
if uint32(fr)<=uint32(c5){aj=c5
bN=fw
goto F
}
fx=cn+4
fy= *_i32(a,uint32(fw))
fz= *_i32(a,uint32(c5))
if fy==fz{cn=fx
goto ci
}
al=int32(uint32(base.I32_ctz(fz^fy))>>3)+fx
goto D
cg:kN=int32(*_u8(a,uint32(c6)))
kO=int32(*_u8(a,uint32(ak)))
fB=ak+base.B2i32(kN==kO)
goto ch
ce:c8=am
goto E
cf:c8=am
goto E
bO:fG=A-fF
goto bP
bQ:da=c9
goto bR
bS:fK=cp
goto bT
bV:fQ=fP
goto bW
H:if uint32(c-db)<=uint32(aq){ar=aq
df=bO
goto I
}
kX=int32(*_u16(a,uint32(bO)))
kY=int32(*_u16(a,uint32(aq)))
if kX!=kY{ar=aq
df=bO
goto I
}
f1=2
ar=aq+f1
df=bO+f1
I:if uint32(ar)<uint32(c){goto cj
}
f2=ar
ck:as=f2-d
goto y
bY:aq=d
bO=dd
goto H
bZ:cq=0
cl:fX=ap+(co+fR)+cq
de=cq+(d+fR)
if uint32(fS)<=uint32(de){aq=de
bO=fX
goto H
}
fY=cq+4
fZ= *_i32(a,uint32(fX))
f0= *_i32(a,uint32(de))
if fZ==f0{cq=fY
goto cl
}
as=int32(uint32(base.I32_ctz(f0^fZ))>>3)+fY
goto y
cj:kZ=int32(*_u8(a,uint32(df)))
k0=int32(*_u8(a,uint32(ar)))
f2=ar+base.B2i32(kZ==k0)
goto ck
b0:dh=at
goto z
b1:dh=at
goto z
bg:f7=B-f6
goto bh
bi:dj=di
goto bj
bk:gb=cs
goto bl
bn:gh=gg
goto bo
J:if uint32(c-dk)<=uint32(ax){ay=ax
do=bP
goto K
}
k9=int32(*_u16(a,uint32(bP)))
la=int32(*_u16(a,uint32(ax)))
if k9!=la{ay=ax
do=bP
goto K
}
gt=2
ay=ax+gt
do=bP+gt
K:if uint32(ay)<uint32(c){goto cm
}
gu=ay
cn:az=gu-d
goto o
bq:ax=d
bP=dm
goto J
br:ct=0
co:gp=aw+(cr+gi)+ct
dn=ct+(d+gi)
if uint32(gj)<=uint32(dn){ax=dn
bP=gp
goto J
}
gq=ct+4
gr= *_i32(a,uint32(gp))
gs= *_i32(a,uint32(dn))
if gr==gs{ct=gq
goto co
}
az=int32(uint32(base.I32_ctz(gs^gr))>>3)+gq
goto o
cm:lb=int32(*_u8(a,uint32(do)))
lc=int32(*_u8(a,uint32(ay)))
gu=ay+base.B2i32(lb==lc)
goto cn
bs:dq=aA
goto p
bt:dq=aA
goto p
bu:cu=Q
goto bv
bw:if uint32(P)<uint32(Q){goto cp
}
dr=e0
cq:le= *_i32(a,uint32(h)+12)
if uint32(P)<uint32(Q){goto cr
}
ds=1
cs:if uint32(p)<=uint32(d){I=ds
t=dr
N=cu
goto d
}
R=ds
k=d
aB=dr
S=cu
ct:e=k+1
if R==0{goto cu
}
if w==0{l=R
r=aB
n=S
goto a
}
lf= *_i32(a,uint32(e))
lg= *_i32(a,uint32(e+y))
if lf!=lg{l=R
r=aB
n=S
goto a
}
bQ=k+5
gx=bQ+y
if uint32(j)<=uint32(bQ){goto cv
}
gy= *_i32(a,uint32(gx))
gz= *_i32(a,uint32(bQ))
if gy==gz{goto cw
}
dv=int32(uint32(base.I32_ctz(gy^gz))>>3)|4
cx:if dv*3<=base.I32_clz(R)+S*3-30{l=R
r=aB
n=S
goto a
}
l=1
r=e
n=dv
a: *_i32(a,uint32(h)+8)=999999999
switch x{case 0:goto cy
case 1:goto cz
default:}
hx= *_i32(a,uint32(b)+188)
dO= *_i32(a,uint32(b)+16)
cB= *_i32(a,uint32(b)+4)
E=e-cB
lL= *_i32(a,uint32(b)+184)
hy=int32(1)<<(uint(lL)%32)
if uint32(hy)<uint32(E-dO){goto cA
}
hz=dO
cB:lM= *_i32(a,uint32(b)+24)
if lM!=0{goto cC
}
dP=hz
cD:lN= *_i32(a,uint32(b)+196)
lO= *_i32(a,uint32(b)+192)
kp=base.I64_extend_i32_u(64-lO)
hA= *_i32(a,uint32(b)+92)
hB= *_i32(a,uint32(b)+100)
cC= *_i32(a,uint32(b)+28)
if uint32(E)<=uint32(cC){goto L
}
hC= -1
lP= *_i32(a,uint32(b)+220)
if uint32(E)<uint32(cC){goto cE
}
hD=E
cF:aT=cC
cG:hE=2
ng= *_i64(a,uint32(aT+cB))
hF=hA+base.I32_wrap_i64(int64(uint64(ng*-3523014627193847808)>>(uint(kp)%64)))<<(uint(hE)%32)
lQ= *_i32(a,uint32(hF))
*_i32(a,uint32(hB+aT&int32(int64(hC<<(uint(hx)%32))^int64(hC))<<(uint(hE)%32)))=lQ
*_i32(a,uint32(hF))=aT
if lP!=0{goto L
}
if aT!=hD-1{aT=aT+1
goto cG
}
L: *_i32(a,uint32(b)+28)=E
nh= *_i64(a,uint32(e))
hG= *_i32(a,uint32(hA+base.I32_wrap_i64(int64(uint64(nh*-3523014627193847808)>>(uint(kp)%64)))<<2))
if uint32(hG)<uint32(dP){dV=3
goto M
}
hH=int32(1)<<(uint(hx)%32)
hI=E-hH
if uint32(hI)<=uint32(E){goto cH
}
hJ=0
cI:dQ=1
dR=3
hK=c-dR
aU=dR
aV=hG
hL=dQ<<(uint(lN)%32)
cJ:dS=aV+cB
hM=3
lR= *_i32(a,uint32(dS+aU-hM))
lS= *_i32(a,uint32(e+aU-hM))
if lR!=lS{aZ=aU
goto N
}
if uint32(hK)<=uint32(e){goto cK
}
hN= *_i32(a,uint32(dS))
hO= *_i32(a,uint32(e))
if hN==hO{goto cL
}
aY=int32(uint32(base.I32_ctz(hN^hO))>>3)
O:if uint32(aY)<=uint32(aU){aZ=aU
goto N
}
*_i32(a,uint32(h+8))=E+dR-aV
if e+aY==c{dV=aY
goto M
}
aZ=aY
N:if uint32(aV)<=uint32(hJ){goto cM
}
hV=hL-1
if hV==0{goto cN
}
hW= *_i32(a,uint32(hB+aV&(hH-dQ)<<2))
if uint32(dP)<=uint32(hW){aU=aZ
aV=hW
hL=hV
goto cJ
}
dV=aZ
M:dW=dV
P:bV=dW
Q:if uint32(bV)<4{goto R
}
hX= *_i32(a,uint32(h)+8)
hY=2
if base.I32_clz(hX)+bV<<(uint(hY)%32)-31<=base.I32_clz(l)+n<<(uint(hY)%32)-27{goto R
}
b2=e
er=bV
es=hX
cO:if uint32(b2)<uint32(p){R=es
k=b2
aB=b2
S=er
goto ct
}
I=es
t=b2
N=er
d:if uint32(I)<4{goto cP
}
if uint32(t)<=uint32(i){goto cQ
}
if uint32(t-I+3)<=uint32(J){goto cR
}
cN=t
et=N
cS:b3=cN-1
mK=int32(*_u8(a,uint32(b3)))
js=2-I+cN
mL=int32(*_u8(a,uint32(js)))
if mK!=mL{goto cT
}
eu=et+1
if uint32(b3)<=uint32(i){b4=b3
b5=eu
goto e
}
if uint32(J)<uint32(js){cN=b3
et=eu
goto cS
}
b4=b3
b5=eu
e:cO=w
O=b4
ev=b5
ew=I-3
cU:U=O-i
V= *_i32(a,uint32(g)+12)
if uint32(O)<=uint32(q){goto cV
}
if uint32(i)<=uint32(q){goto cW
}
bq=i
ex=V
cX:if uint32(O)<=uint32(bq){goto g
}
jD=(O-bq)&7
if jD==0{goto cY
}
ey=ex
ez=bq
jE=jD
cZ:mM=int32(*_u8(a,uint32(ez)))
*_u8(a,uint32(ey))=uint8(mM)
eA=1
jF=ey+eA
jG=ez+eA
jH=jE-eA
if jH!=0{ey=jF
ez=jG
jE=jH
goto cZ
}
jI=jF
jJ=jG
c0:if 4294967288<uint32(bq-O){goto g
}
u=jI
v=jJ
c1:mN=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(u))=uint8(mN)
jK=1
mO=int32(*_u8(a,uint32(v+jK)))
*_u8(a,uint32(u+jK))=uint8(mO)
jL=2
mP=int32(*_u8(a,uint32(v+jL)))
*_u8(a,uint32(u+jL))=uint8(mP)
jM=3
mQ=int32(*_u8(a,uint32(v+jM)))
*_u8(a,uint32(u+jM))=uint8(mQ)
jN=4
mR=int32(*_u8(a,uint32(v+jN)))
*_u8(a,uint32(u+jN))=uint8(mR)
jO=5
mS=int32(*_u8(a,uint32(v+jO)))
*_u8(a,uint32(u+jO))=uint8(mS)
jP=6
mT=int32(*_u8(a,uint32(v+jP)))
*_u8(a,uint32(u+jP))=uint8(mT)
jQ=7
mU=int32(*_u8(a,uint32(v+jQ)))
*_u8(a,uint32(u+jQ))=uint8(mU)
jR=8
jS=v+jR
if jS!=O{u=u+jR
v=jS
goto c1
}
g:mV= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=mV+U
eB= *_i32(a,uint32(g)+4)
if uint32(U)<65536{W=eB
goto f
}
*_i32(a,uint32(g)+36)=1
mW= *_i32(a,uint32(g))
*_i32(a,uint32(g)+40)=(eB-mW)>>3
W=eB
goto f
cp:dr=d
goto cq
cr:ds=le
goto cs
cu:l=0
r=aB
n=S
goto a
h:gF=du-bQ
if 4294967291<uint32(gF){l=R
r=aB
n=S
goto a
}
dv=gF+4
goto cx
S:if uint32(s)<=uint32(aD){aE=aD
dt=bR
goto T
}
lh=int32(*_u16(a,uint32(bR)))
li=int32(*_u16(a,uint32(aD)))
if lh!=li{aE=aD
dt=bR
goto T
}
gE=2
aE=aD+gE
dt=bR+gE
T:if uint32(c)<=uint32(aE){du=aE
goto h
}
lj=int32(*_u8(a,uint32(dt)))
lk=int32(*_u8(a,uint32(aE)))
du=aE+base.B2i32(lj==lk)
goto h
cv:aD=bQ
bR=gx
goto S
cw:aC=k+9
c2:gA=aC+y
if uint32(j)<=uint32(aC){aD=aC
bR=gA
goto S
}
gB= *_i32(a,uint32(aC))
gC=aC+4
gD= *_i32(a,uint32(gA))
if gB==gD{aC=gC
goto c2
}
du=gC+int32(uint32(base.I32_ctz(gD^gB))>>3)-4
goto h
R:if uint32(p)<=uint32(e){I=l
t=r
N=n
goto d
}
f=k+2
if l==0{goto c3
}
if w==0{K=l
T=r
L=n
goto b
}
lX= *_i32(a,uint32(f))
lY= *_i32(a,uint32(f+y))
if lX!=lY{K=l
T=r
L=n
goto b
}
bW=k+6
hZ=bW+y
if uint32(j)<=uint32(bW){goto c4
}
h0= *_i32(a,uint32(hZ))
h1= *_i32(a,uint32(bW))
if h0==h1{goto c5
}
dZ=int32(uint32(base.I32_ctz(h0^h1))>>3)|4
c6:if dZ<<2<=base.I32_clz(l)+n<<2-30{K=l
T=r
L=n
goto b
}
K=1
T=f
L=dZ
b: *_i32(a,uint32(h)+4)=999999999
switch x{case 0:goto c7
case 1:goto c8
default:}
i0= *_i32(a,uint32(b)+188)
ei= *_i32(a,uint32(b)+16)
cK= *_i32(a,uint32(b)+4)
H=f-cK
my= *_i32(a,uint32(b)+184)
i1=int32(1)<<(uint(my)%32)
if uint32(i1)<uint32(H-ei){goto c9
}
i2=ei
da:mz= *_i32(a,uint32(b)+24)
if mz!=0{goto db
}
ej=i2
dc:mA= *_i32(a,uint32(b)+196)
mB= *_i32(a,uint32(b)+192)
kr=base.I64_extend_i32_u(64-mB)
i3= *_i32(a,uint32(b)+92)
i4= *_i32(a,uint32(b)+100)
cL= *_i32(a,uint32(b)+28)
if uint32(H)<=uint32(cL){goto U
}
i5= -1
mC= *_i32(a,uint32(b)+220)
if uint32(H)<uint32(cL){goto dd
}
i6=H
de:bh=cL
df:i7=2
nk= *_i64(a,uint32(bh+cK))
i8=i3+base.I32_wrap_i64(int64(uint64(nk*-3523014627193847808)>>(uint(kr)%64)))<<(uint(i7)%32)
mD= *_i32(a,uint32(i8))
*_i32(a,uint32(i4+bh&int32(int64(i5<<(uint(i0)%32))^int64(i5))<<(uint(i7)%32)))=mD
*_i32(a,uint32(i8))=bh
if mC!=0{goto U
}
if bh!=i6-1{bh=bh+1
goto df
}
U: *_i32(a,uint32(b)+28)=H
nl= *_i64(a,uint32(f))
i9= *_i32(a,uint32(i3+base.I32_wrap_i64(int64(uint64(nl*-3523014627193847808)>>(uint(kr)%64)))<<2))
if uint32(i9)<uint32(ej){ep=3
goto V
}
ja=int32(1)<<(uint(i0)%32)
jb=H-ja
if uint32(jb)<=uint32(H){goto dg
}
jc=0
dh:ek=1
el=3
jd=c-el
bi=el
bj=i9
je=ek<<(uint(mA)%32)
di:em=bj+cK
jf=3
mE= *_i32(a,uint32(em+bi-jf))
mF= *_i32(a,uint32(f+bi-jf))
if mE!=mF{bn=bi
goto W
}
if uint32(jd)<=uint32(f){goto dj
}
jg= *_i32(a,uint32(em))
jh= *_i32(a,uint32(f))
if jg==jh{goto dk
}
bm=int32(uint32(base.I32_ctz(jg^jh))>>3)
X:if uint32(bm)<=uint32(bi){bn=bi
goto W
}
*_i32(a,uint32(h+4))=H+el-bj
if f+bm==c{ep=bm
goto V
}
bn=bm
W:if uint32(bj)<=uint32(jc){goto dl
}
jo=je-1
if jo==0{goto dm
}
jp= *_i32(a,uint32(i4+bj&(ja-ek)<<2))
if uint32(ej)<=uint32(jp){bi=bn
bj=jp
je=jo
goto di
}
ep=bn
V:eq=ep
Y:b1=eq
Z:if uint32(b1)<4{I=K
t=T
N=L
goto d
}
jq= *_i32(a,uint32(h)+4)
jr=2
if base.I32_clz(jq)+b1<<(uint(jr)%32)-31<=base.I32_clz(K)+L<<(uint(jr)%32)-24{I=K
t=T
N=L
goto d
}
b2=f
er=b1
es=jq
goto cO
cz:g7= *_i32(a,uint32(b)+188)
dF= *_i32(a,uint32(b)+16)
cy= *_i32(a,uint32(b)+4)
D=e-cy
lz= *_i32(a,uint32(b)+184)
g8=int32(1)<<(uint(lz)%32)
if uint32(g8)<uint32(D-dF){goto dn
}
g9=dF
do:lA= *_i32(a,uint32(b)+24)
if lA!=0{goto dp
}
dG=g9
dq:lB= *_i32(a,uint32(b)+196)
lC= *_i32(a,uint32(b)+192)
ko=base.I64_extend_i32_u(64-lC)
ha= *_i32(a,uint32(b)+92)
hb= *_i32(a,uint32(b)+100)
cz= *_i32(a,uint32(b)+28)
if uint32(D)<=uint32(cz){goto aa
}
hc= -1
lD= *_i32(a,uint32(b)+220)
if uint32(D)<uint32(cz){goto dr
}
hd=D
ds:aM=cz
dt:he=2
ne= *_i64(a,uint32(aM+cy))
hf=ha+base.I32_wrap_i64(int64(uint64(ne*-3523014627271114752)>>(uint(ko)%64)))<<(uint(he)%32)
lE= *_i32(a,uint32(hf))
*_i32(a,uint32(hb+aM&int32(int64(hc<<(uint(g7)%32))^int64(hc))<<(uint(he)%32)))=lE
*_i32(a,uint32(hf))=aM
if lD!=0{goto aa
}
if aM!=hd-1{aM=aM+1
goto dt
}
aa: *_i32(a,uint32(b)+28)=D
nf= *_i64(a,uint32(e))
hg= *_i32(a,uint32(ha+base.I32_wrap_i64(int64(uint64(nf*-3523014627271114752)>>(uint(ko)%64)))<<2))
if uint32(hg)<uint32(dG){dM=3
goto ab
}
hh=int32(1)<<(uint(g7)%32)
hi=D-hh
if uint32(hi)<=uint32(D){goto du
}
hj=0
dv:dH=1
dI=3
hk=c-dI
aN=dI
aO=hg
hl=dH<<(uint(lB)%32)
dw:dJ=aO+cy
hm=3
lF= *_i32(a,uint32(dJ+aN-hm))
lG= *_i32(a,uint32(e+aN-hm))
if lF!=lG{aS=aN
goto ac
}
if uint32(hk)<=uint32(e){goto dx
}
hn= *_i32(a,uint32(dJ))
ho= *_i32(a,uint32(e))
if hn==ho{goto dy
}
aR=int32(uint32(base.I32_ctz(hn^ho))>>3)
ad:if uint32(aR)<=uint32(aN){aS=aN
goto ac
}
*_i32(a,uint32(h+8))=D+dI-aO
if e+aR==c{dM=aR
goto ab
}
aS=aR
ac:if uint32(aO)<=uint32(hj){goto dz
}
hv=hl-1
if hv==0{goto dA
}
hw= *_i32(a,uint32(hb+aO&(hh-dH)<<2))
if uint32(dG)<=uint32(hw){aN=aS
aO=hw
hl=hv
goto dw
}
dM=aS
ab:dN=dM
ae:bV=dN
goto Q
cy:gG= *_i32(a,uint32(b)+188)
dw= *_i32(a,uint32(b)+16)
cv= *_i32(a,uint32(b)+4)
C=e-cv
ll= *_i32(a,uint32(b)+184)
gH=int32(1)<<(uint(ll)%32)
if uint32(gH)<uint32(C-dw){goto dB
}
gI=dw
dC:lm= *_i32(a,uint32(b)+24)
if lm!=0{goto dD
}
dx=gI
dE:ln= *_i32(a,uint32(b)+192)
gJ=32-ln
lo= *_i32(a,uint32(b)+196)
gK= *_i32(a,uint32(b)+92)
gL= *_i32(a,uint32(b)+100)
cw= *_i32(a,uint32(b)+28)
if uint32(C)<=uint32(cw){goto af
}
gM= -1
lp= *_i32(a,uint32(b)+220)
if uint32(C)<uint32(cw){goto dF
}
gN=C
dG:aF=cw
dH:gO=2
lq= *_i32(a,uint32(aF+cv))
gP=gK+int32(uint32(lq*-1640531535)>>(uint(gJ)%32))<<(uint(gO)%32)
lr= *_i32(a,uint32(gP))
*_i32(a,uint32(gL+aF&int32(int64(gM<<(uint(gG)%32))^int64(gM))<<(uint(gO)%32)))=lr
*_i32(a,uint32(gP))=aF
if lp!=0{goto af
}
if aF!=gN-1{aF=aF+1
goto dH
}
af: *_i32(a,uint32(b)+28)=C
ls= *_i32(a,uint32(e))
gQ= *_i32(a,uint32(gK+int32(uint32(ls*-1640531535)>>(uint(gJ)%32))<<2))
if uint32(gQ)<uint32(dx){dD=3
goto ag
}
gR=int32(1)<<(uint(gG)%32)
gS=C-gR
if uint32(gS)<=uint32(C){goto dI
}
gT=0
dJ:dy=1
dz=3
gU=c-dz
aG=gQ
aH=dz
gV=dy<<(uint(lo)%32)
dK:dA=aG+cv
gW=3
lt= *_i32(a,uint32(dA+aH-gW))
lu= *_i32(a,uint32(e+aH-gW))
if lt!=lu{aL=aH
goto ah
}
if uint32(gU)<=uint32(e){goto dL
}
gX= *_i32(a,uint32(dA))
gY= *_i32(a,uint32(e))
if gX==gY{goto dM
}
aK=int32(uint32(base.I32_ctz(gX^gY))>>3)
ai:if uint32(aK)<=uint32(aH){aL=aH
goto ah
}
*_i32(a,uint32(h+8))=C+dz-aG
if e+aK==c{dD=aK
goto ag
}
aL=aK
ah:if uint32(aG)<=uint32(gT){goto dN
}
g5=gV-1
if g5==0{goto dO
}
g6= *_i32(a,uint32(gL+aG&(gR-dy)<<2))
if uint32(dx)<=uint32(g6){aG=g6
aH=aL
gV=g5
goto dK
}
dD=aL
ag:dE=dD
aj:bV=dE
goto Q
dB:gI=C-gH
goto dC
dD:dx=dw
goto dE
dF:gN=cw
goto dG
dI:gT=gS
goto dJ
ak:if uint32(c-dy)<=uint32(aI){aJ=aI
dC=bS
goto al
}
lv=int32(*_u16(a,uint32(bS)))
lw=int32(*_u16(a,uint32(aI)))
if lv!=lw{aJ=aI
dC=bS
goto al
}
g3=2
aJ=aI+g3
dC=bS+g3
al:if uint32(aJ)<uint32(c){goto dP
}
g4=aJ
dQ:aK=g4-e
goto ai
dL:aI=e
bS=dA
goto ak
dM:cx=0
dR:gZ=cx+(aG+(cv+4))
dB=k+5+cx
if uint32(gU)<=uint32(dB){aI=dB
bS=gZ
goto ak
}
g0=cx+4
g1= *_i32(a,uint32(gZ))
g2= *_i32(a,uint32(dB))
if g1==g2{cx=g0
goto dR
}
aK=int32(uint32(base.I32_ctz(g2^g1))>>3)+g0
goto ai
dP:lx=int32(*_u8(a,uint32(dC)))
ly=int32(*_u8(a,uint32(aJ)))
g4=aJ+base.B2i32(lx==ly)
goto dQ
dN:dE=aL
goto aj
dO:dE=aL
goto aj
dn:g9=D-g8
goto do
dp:dG=dF
goto dq
dr:hd=cz
goto ds
du:hj=hi
goto dv
am:if uint32(c-dH)<=uint32(aP){aQ=aP
dL=bT
goto an
}
lH=int32(*_u16(a,uint32(bT)))
lI=int32(*_u16(a,uint32(aP)))
if lH!=lI{aQ=aP
dL=bT
goto an
}
ht=2
aQ=aP+ht
dL=bT+ht
an:if uint32(aQ)<uint32(c){goto dS
}
hu=aQ
dT:aR=hu-e
goto ad
dx:aP=e
bT=dJ
goto am
dy:cA=0
dU:hp=aO+(cy+4)+cA
dK=cA+(k+5)
if uint32(hk)<=uint32(dK){aP=dK
bT=hp
goto am
}
hq=cA+4
hr= *_i32(a,uint32(hp))
hs= *_i32(a,uint32(dK))
if hr==hs{cA=hq
goto dU
}
aR=int32(uint32(base.I32_ctz(hs^hr))>>3)+hq
goto ad
dS:lJ=int32(*_u8(a,uint32(dL)))
lK=int32(*_u8(a,uint32(aQ)))
hu=aQ+base.B2i32(lJ==lK)
goto dT
dz:dN=aS
goto ae
dA:dN=aS
goto ae
cA:hz=E-hy
goto cB
cC:dP=dO
goto cD
cE:hD=cC
goto cF
cH:hJ=hI
goto cI
ao:if uint32(c-dQ)<=uint32(aW){aX=aW
dU=bU
goto ap
}
lT=int32(*_u16(a,uint32(bU)))
lU=int32(*_u16(a,uint32(aW)))
if lT!=lU{aX=aW
dU=bU
goto ap
}
hT=2
aX=aW+hT
dU=bU+hT
ap:if uint32(aX)<uint32(c){goto dV
}
hU=aX
dW:aY=hU-e
goto O
cK:aW=e
bU=dS
goto ao
cL:cD=0
dX:hP=aV+(cB+4)+cD
dT=cD+(k+5)
if uint32(hK)<=uint32(dT){aW=dT
bU=hP
goto ao
}
hQ=cD+4
hR= *_i32(a,uint32(hP))
hS= *_i32(a,uint32(dT))
if hR==hS{cD=hQ
goto dX
}
aY=int32(uint32(base.I32_ctz(hS^hR))>>3)+hQ
goto O
dV:lV=int32(*_u8(a,uint32(dU)))
lW=int32(*_u8(a,uint32(aX)))
hU=aX+base.B2i32(lV==lW)
goto dW
cM:dW=aZ
goto P
cN:dW=aZ
goto P
c3:K=0
T=r
L=n
goto b
i:h7=dY-bW
if 4294967291<uint32(h7){K=l
T=r
L=n
goto b
}
dZ=h7+4
goto c6
aq:if uint32(s)<=uint32(a1){a2=a1
dX=bX
goto ar
}
lZ=int32(*_u16(a,uint32(bX)))
l5=int32(*_u16(a,uint32(a1)))
if lZ!=l5{a2=a1
dX=bX
goto ar
}
h6=2
a2=a1+h6
dX=bX+h6
ar:if uint32(c)<=uint32(a2){dY=a2
goto i
}
l6=int32(*_u8(a,uint32(dX)))
l7=int32(*_u8(a,uint32(a2)))
dY=a2+base.B2i32(l6==l7)
goto i
c4:a1=bW
bX=hZ
goto aq
c5:a0=k+10
dY:h2=a0+y
if uint32(j)<=uint32(a0){a1=a0
bX=h2
goto aq
}
h3= *_i32(a,uint32(a0))
h4=a0+4
h5= *_i32(a,uint32(h2))
if h3==h5{a0=h4
goto dY
}
dY=h4+int32(uint32(base.I32_ctz(h5^h3))>>3)-4
goto i
c8:iA= *_i32(a,uint32(b)+188)
d9= *_i32(a,uint32(b)+16)
cH= *_i32(a,uint32(b)+4)
G=f-cH
mm= *_i32(a,uint32(b)+184)
iB=int32(1)<<(uint(mm)%32)
if uint32(iB)<uint32(G-d9){goto dZ
}
iC=d9
d0:mn= *_i32(a,uint32(b)+24)
if mn!=0{goto d1
}
ea=iC
d2:mo= *_i32(a,uint32(b)+196)
mp= *_i32(a,uint32(b)+192)
kq=base.I64_extend_i32_u(64-mp)
iD= *_i32(a,uint32(b)+92)
iE= *_i32(a,uint32(b)+100)
cI= *_i32(a,uint32(b)+28)
if uint32(G)<=uint32(cI){goto as
}
iF= -1
mq= *_i32(a,uint32(b)+220)
if uint32(G)<uint32(cI){goto d3
}
iG=G
d4:ba=cI
d5:iH=2
ni= *_i64(a,uint32(ba+cH))
iI=iD+base.I32_wrap_i64(int64(uint64(ni*-3523014627271114752)>>(uint(kq)%64)))<<(uint(iH)%32)
mr= *_i32(a,uint32(iI))
*_i32(a,uint32(iE+ba&int32(int64(iF<<(uint(iA)%32))^int64(iF))<<(uint(iH)%32)))=mr
*_i32(a,uint32(iI))=ba
if mq!=0{goto as
}
if ba!=iG-1{ba=ba+1
goto d5
}
as: *_i32(a,uint32(b)+28)=G
nj= *_i64(a,uint32(f))
iJ= *_i32(a,uint32(iD+base.I32_wrap_i64(int64(uint64(nj*-3523014627271114752)>>(uint(kq)%64)))<<2))
if uint32(iJ)<uint32(ea){eg=3
goto at
}
iK=int32(1)<<(uint(iA)%32)
iL=G-iK
if uint32(iL)<=uint32(G){goto d6
}
iM=0
d7:eb=1
ec=3
iN=c-ec
bb=ec
bc=iJ
iO=eb<<(uint(mo)%32)
d8:ed=bc+cH
iP=3
ms= *_i32(a,uint32(ed+bb-iP))
mt= *_i32(a,uint32(f+bb-iP))
if ms!=mt{bg=bb
goto au
}
if uint32(iN)<=uint32(f){goto d9
}
iQ= *_i32(a,uint32(ed))
iR= *_i32(a,uint32(f))
if iQ==iR{goto ea
}
bf=int32(uint32(base.I32_ctz(iQ^iR))>>3)
av:if uint32(bf)<=uint32(bb){bg=bb
goto au
}
*_i32(a,uint32(h+4))=G+ec-bc
if f+bf==c{eg=bf
goto at
}
bg=bf
au:if uint32(bc)<=uint32(iM){goto eb
}
iY=iO-1
if iY==0{goto ec
}
iZ= *_i32(a,uint32(iE+bc&(iK-eb)<<2))
if uint32(ea)<=uint32(iZ){bb=bg
bc=iZ
iO=iY
goto d8
}
eg=bg
at:eh=eg
aw:b1=eh
goto Z
c7:h8= *_i32(a,uint32(b)+188)
d0= *_i32(a,uint32(b)+16)
cE= *_i32(a,uint32(b)+4)
F=f-cE
l8= *_i32(a,uint32(b)+184)
h9=int32(1)<<(uint(l8)%32)
if uint32(h9)<uint32(F-d0){goto ed
}
ia=d0
ee:l9= *_i32(a,uint32(b)+24)
if l9!=0{goto ef
}
d1=ia
eg:ma= *_i32(a,uint32(b)+192)
ib=32-ma
mb= *_i32(a,uint32(b)+196)
ic= *_i32(a,uint32(b)+92)
id= *_i32(a,uint32(b)+100)
cF= *_i32(a,uint32(b)+28)
if uint32(F)<=uint32(cF){goto ax
}
ie= -1
mc= *_i32(a,uint32(b)+220)
if uint32(F)<uint32(cF){goto eh
}
ig=F
ei:a3=cF
ej:ih=2
md= *_i32(a,uint32(a3+cE))
ii=ic+int32(uint32(md*-1640531535)>>(uint(ib)%32))<<(uint(ih)%32)
me= *_i32(a,uint32(ii))
*_i32(a,uint32(id+a3&int32(int64(ie<<(uint(h8)%32))^int64(ie))<<(uint(ih)%32)))=me
*_i32(a,uint32(ii))=a3
if mc!=0{goto ax
}
if a3!=ig-1{a3=a3+1
goto ej
}
ax: *_i32(a,uint32(b)+28)=F
mf= *_i32(a,uint32(f))
ij= *_i32(a,uint32(ic+int32(uint32(mf*-1640531535)>>(uint(ib)%32))<<2))
if uint32(ij)<uint32(d1){d7=3
goto ay
}
ik=int32(1)<<(uint(h8)%32)
il=F-ik
if uint32(il)<=uint32(F){goto ek
}
im=0
el:d2=1
d3=3
in=c-d3
a4=ij
a5=d3
io=d2<<(uint(mb)%32)
em:d4=a4+cE
ip=3
mg= *_i32(a,uint32(d4+a5-ip))
mh= *_i32(a,uint32(f+a5-ip))
if mg!=mh{a9=a5
goto az
}
if uint32(in)<=uint32(f){goto en
}
iq= *_i32(a,uint32(d4))
ir= *_i32(a,uint32(f))
if iq==ir{goto eo
}
a8=int32(uint32(base.I32_ctz(iq^ir))>>3)
aA:if uint32(a8)<=uint32(a5){a9=a5
goto az
}
*_i32(a,uint32(h+4))=F+d3-a4
if f+a8==c{d7=a8
goto ay
}
a9=a8
az:if uint32(a4)<=uint32(im){goto ep
}
iy=io-1
if iy==0{goto eq
}
iz= *_i32(a,uint32(id+a4&(ik-d2)<<2))
if uint32(d1)<=uint32(iz){a4=iz
a5=a9
io=iy
goto em
}
d7=a9
ay:d8=d7
aB:b1=d8
goto Z
ed:ia=F-h9
goto ee
ef:d1=d0
goto eg
eh:ig=cF
goto ei
ek:im=il
goto el
aC:if uint32(c-d2)<=uint32(a6){a7=a6
d6=bY
goto aD
}
mi=int32(*_u16(a,uint32(bY)))
mj=int32(*_u16(a,uint32(a6)))
if mi!=mj{a7=a6
d6=bY
goto aD
}
iw=2
a7=a6+iw
d6=bY+iw
aD:if uint32(a7)<uint32(c){goto er
}
ix=a7
es:a8=ix-f
goto aA
en:a6=f
bY=d4
goto aC
eo:cG=0
et:is=cG+(a4+(cE+4))
d5=k+6+cG
if uint32(in)<=uint32(d5){a6=d5
bY=is
goto aC
}
it=cG+4
iu= *_i32(a,uint32(is))
iv= *_i32(a,uint32(d5))
if iu==iv{cG=it
goto et
}
a8=int32(uint32(base.I32_ctz(iv^iu))>>3)+it
goto aA
er:mk=int32(*_u8(a,uint32(d6)))
ml=int32(*_u8(a,uint32(a7)))
ix=a7+base.B2i32(mk==ml)
goto es
ep:d8=a9
goto aB
eq:d8=a9
goto aB
dZ:iC=G-iB
goto d0
d1:ea=d9
goto d2
d3:iG=cI
goto d4
d6:iM=iL
goto d7
aE:if uint32(c-eb)<=uint32(bd){be=bd
ef=bZ
goto aF
}
mu=int32(*_u16(a,uint32(bZ)))
mv=int32(*_u16(a,uint32(bd)))
if mu!=mv{be=bd
ef=bZ
goto aF
}
iW=2
be=bd+iW
ef=bZ+iW
aF:if uint32(be)<uint32(c){goto eu
}
iX=be
ev:bf=iX-f
goto av
d9:bd=f
bZ=ed
goto aE
ea:cJ=0
ew:iS=bc+(cH+4)+cJ
ee=cJ+(k+6)
if uint32(iN)<=uint32(ee){bd=ee
bZ=iS
goto aE
}
iT=cJ+4
iU= *_i32(a,uint32(iS))
iV= *_i32(a,uint32(ee))
if iU==iV{cJ=iT
goto ew
}
bf=int32(uint32(base.I32_ctz(iV^iU))>>3)+iT
goto av
eu:mw=int32(*_u8(a,uint32(ef)))
mx=int32(*_u8(a,uint32(be)))
iX=be+base.B2i32(mw==mx)
goto ev
eb:eh=bg
goto aw
ec:eh=bg
goto aw
c9:i2=H-i1
goto da
db:ej=ei
goto dc
dd:i6=cL
goto de
dg:jc=jb
goto dh
aG:if uint32(c-ek)<=uint32(bk){bl=bk
eo=b0
goto aH
}
mG=int32(*_u16(a,uint32(b0)))
mH=int32(*_u16(a,uint32(bk)))
if mG!=mH{bl=bk
eo=b0
goto aH
}
jm=2
bl=bk+jm
eo=b0+jm
aH:if uint32(bl)<uint32(c){goto ex
}
jn=bl
ey:bm=jn-f
goto X
dj:bk=f
b0=em
goto aG
dk:cM=0
ez:ji=bj+(cK+4)+cM
en=cM+(k+6)
if uint32(jd)<=uint32(en){bk=en
b0=ji
goto aG
}
jj=cM+4
jk= *_i32(a,uint32(ji))
jl= *_i32(a,uint32(en))
if jk==jl{cM=jj
goto ez
}
bm=int32(uint32(base.I32_ctz(jl^jk))>>3)+jj
goto X
ex:mI=int32(*_u8(a,uint32(eo)))
mJ=int32(*_u8(a,uint32(bl)))
jn=bl+base.B2i32(mI==mJ)
goto ey
dl:eq=bn
goto Y
dm:eq=bn
goto Y
cP:cO=cX
O=t
ev=N
ew=w
goto cU
cQ:b4=t
b5=N
goto e
cR:b4=t
b5=N
goto e
cT:b4=cN
b5=et
goto e
aI:mX= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=mX+U
mY= *_i32(a,uint32(g)+4)
W=mY
goto f
cV:nm= *_i64(a,uint32(i))
nn= *_i64(a,uint32(i)+8)
*_i64(a,uint32(V)+8)=nn
*_i64(a,uint32(V))=nm
if uint32(U)<17{goto aI
}
no= *_i64(a,uint32(i)+16)
cP= *_i32(a,uint32(g)+12)
np= *_i64(a,uint32(i)+24)
*_i64(a,uint32(cP)+24)=np
*_i64(a,uint32(cP)+16)=no
if uint32(U)<33{goto aI
}
b6=i+48
bo=cP+32
eA:jt=16
ju=b6-jt
nq= *_i64(a,uint32(ju))
nr= *_i64(a,uint32(ju)+8)
*_i64(a,uint32(bo)+8)=nr
*_i64(a,uint32(bo))=nq
ns= *_i64(a,uint32(b6))
nt= *_i64(a,uint32(b6)+8)
*_i64(a,uint32(bo+24))=nt
*_i64(a,uint32(bo+jt))=ns
jv=32
jw=bo+jv
if uint32(jw)<uint32(cP+U){b6=b6+jv
bo=jw
goto eA
}
goto g
cW:nu= *_i64(a,uint32(i))
nv= *_i64(a,uint32(i)+8)
*_i64(a,uint32(V)+8)=nv
*_i64(a,uint32(V))=nu
jx=q-i
jy=V+jx
if 17<=uint32(jx){goto eB
}
eC:bq=q
ex=jy
goto cX
eB:b7=i+32
bp=V+16
eD:jz=16
jA=b7-jz
nw= *_i64(a,uint32(jA))
nx= *_i64(a,uint32(jA)+8)
*_i64(a,uint32(bp)+8)=nx
*_i64(a,uint32(bp))=nw
ny= *_i64(a,uint32(b7))
nz= *_i64(a,uint32(b7)+8)
*_i64(a,uint32(bp+24))=nz
*_i64(a,uint32(bp+jz))=ny
jB=32
jC=bp+jB
if uint32(jC)<uint32(jy){b7=b7+jB
bp=jC
goto eD
}
goto eC
cY:jI=ex
jJ=bq
goto c0
bz: *_i32(a,uint32(g)+36)=2
mZ= *_i32(a,uint32(g))
*_i32(a,uint32(g)+40)=(W-mZ)>>3
goto bA
bB: *_i32(a,uint32(b)+220)=0
goto bC
t:cb=b
cc=g
bw=Z
bx=cQ
by=cQ
bz=ew
bA=c
bB=h
cd=j
bC=cO
bD=p
ce=q
bE=aa
cf=s
bF=ab
cg=x
ch=J
bG=ac
bH=ad
goto c
bE:cb=b
cc=g
bw=Z
bx=o
by=o
bz=br
bA=c
bB=h
cd=j
bC=X
bD=p
ce=q
bE=aa
cf=s
bF=ab
cg=x
ch=J
bG=ac
bH=ad
goto c
bG:cR=int32(uint32(base.I32_ctz(jY^jZ))>>3)
goto u
aJ:if uint32(s)<=uint32(bs){bt=bs
eH=ca
goto aK
}
m3=int32(*_u16(a,uint32(ca)))
m4=int32(*_u16(a,uint32(bs)))
if m3!=m4{bt=bs
eH=ca
goto aK
}
j6=2
bt=bs+j6
eH=ca+j6
aK:if uint32(bt)<uint32(c){goto eE
}
j7=bt
eF:cR=j7-b8
goto u
bF:bs=b8
ca=jX
goto aJ
bI:j5=o+b9+8
bs=j5
ca=j5+eG
goto aJ
eE:m5=int32(*_u8(a,uint32(eH)))
m6=int32(*_u8(a,uint32(bt)))
j7=bt+base.B2i32(m5==m6)
goto eF
bJ:nA= *_i64(a,uint32(o))
j8= *_i32(a,uint32(g)+12)
nB= *_i64(a,uint32(o)+8)
*_i64(a,uint32(j8)+8)=nB
*_i64(a,uint32(j8))=nA
m7= *_i32(a,uint32(g)+4)
bu=m7
goto bK
bL: *_i32(a,uint32(g)+36)=2
m9= *_i32(a,uint32(g))
*_i32(a,uint32(g)+40)=(bu-m9)>>3
goto bM
bN:cb=b
cc=g
bw=Z
bx=bv
by=bv
bz=X
bA=c
bB=h
cd=j
bC=br
bD=p
ce=q
bE=aa
cf=s
bF=ab
cg=x
ch=J
bG=ac
bH=ad
goto c
aV:kh=eK
goto aW
aX:ki=cS
goto aY
aZ:eM=kf
goto a0
a1:kj=eK
goto a2
a3:kk=kj
goto a4
a5:kl=eJ
goto a6
}
func Fn14905(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var du,hl,bJ,aQ,aR,dv,bh,dw,dx,dy,bK,hm,dz,dA,hn,dB int32
var bi,dC,bL,dD,bM,Y,dE,dF,dG,b,c,Z,i,d,v,g int32
var e,j,bN,o,p,aa,r,ab,w,z,ac,ad,bj,x,dH,ho int32
var hp,aS,dI,dJ,dK,dL,aT,dM,dN,dO,dP,dQ,aU,ae,hq,hr int32
var dR,bO,af,hs,ht,dS,bP,E,bk,F,bQ,bR,bS,hu,dT,bT int32
var bU,bV,hv,bW,hw,dU,hx,dV,dW,dX,ag,dY,hy,dZ,bX,d0 int32
var hz,d1,d2,bl,hA,d3,hB,d4,d5,d6,hC,d7,bm,G,bY,bZ int32
var b0,hD,d8,b1,b2,b3,hE,d9,hF,ea,eb,ec,ah,ed,b4,ee int32
var hG,ef,eg,bn,eh,hH,ei,ej,ek,hI,el,bo,H,b5,b6,b7 int32
var hJ,em,b8,b9,ca,hK,en,hL,eo,ep,eq,ai,er,cb,es,hM int32
var et,eu,bp,ev,hN,ew,ex,ey,hO,ez,I,hP,bq,cc,hQ,cd int32
var J,K,aj,L,f,hR,hS,aV,eA,eB,eC,ak,eD,eE,eF,eG int32
var al,aW,hT,hU,eH,am,ce,hV,hW,cf,eI,cg,k,q,l,br int32
var N,ch,ci,cj,hX,eJ,ck,cl,cm,hY,cn,hZ,eK,h0,eL,eM int32
var eN,an,eO,h1,eP,co,eQ,h2,eR,eS,bs,h3,eT,h4,eU,eV int32
var eW,h5,eX,bt,O,cp,cq,cr,h6,eY,cs,ct,cu,h7,eZ,h8 int32
var e0,e1,e2,ao,e3,cv,e4,h9,e5,e6,bu,e7,ia,e8,e9,fa int32
var ib,fb,bv,P,cw,cx,cy,ic,fc,cz,cA,cB,id,fd,ie,fe int32
var ff,fg,ap,fh,cC,fi,ig,fj,fk,bw,fl,ih,fm,fn,fo,ii int32
var fp,aX,fq,fr,h,ij,ik,aY,fs,ft,fu,aq,fv,fw,fx,fy int32
var ar,aZ,il,im,fz,as,cD,in,io,cE,fA,cF,A,Q,B,bx int32
var R,cG,cH,cI,ip,fB,cJ,cK,cL,iq,cM,ir,fC,is,fD,fE int32
var fF,at,fG,it,fH,cN,fI,iu,fJ,fK,by,iv,fL,iw,fM,fN int32
var fO,ix,fP,bz,S,cO,cP,cQ,iy,fQ,cR,cS,cT,iz,fR,iA int32
var fS,fT,fU,au,fV,cU,fW,iB,fX,fY,bA,fZ,iC,f0,f1,f2 int32
var iD,f3,bB,T,cV,cW,cX,iE,f4,cY,cZ,c0,iF,f5,iG,f6 int32
var f7,f8,av,f9,c1,ga,iH,gb,gc,bC,gd,iI,ge,gf,gg,iJ int32
var gh,a0,gi,gj,a1,c2,c3,y,s,C,bD,c4,a2,iK,gk,iL int32
var c5,a3,a4,bE,D,c6,c7,U,V,bF,a5,aw,gl,gm,gn,gp int32
var gq,gr,a6,ax,gs,gt,gu,gv,ay,c8,gw,c9,da,gx,iM,db int32
var gy,gz,gA,gB,gC,t,u,iN,gD,iO,gE,iP,gF,iQ,gG,iR int32
var gH,iS,gI,iT,gJ,iU,gK,gL,iV,dc,iW,iX,iY,gM,W,gN int32
var iZ,gO,i0,bG,n,dd,X,de,gP,df,az,dg,i1,i2,a7,dh int32
var gQ,gR,gS,gT,a8,gU,gV,gW,gX,gY,aA,a9,i3,i4,gZ,aB int32
var di,i5,i6,g0,bH,g1,i7,aC,g2,i8,g3,i9,g4,aD,ba,bb int32
var aE,aF,aG,aH,aI,aJ,bc,aK,aL,bd,aM,be,aN,bf,bg,aO int32
var aP,dj,g5,bI,g6,g7,dk,dl,g8,dm,g9,ha,hb,dn,hc,hd int32
var he int32
var do,ja,jb,hf,jc,dp,jd,je,hg,jf,dq,jg,jh,hh,ji,dr int64
var jj,jk,hi,jl,ds,jm,jn,hj,jo,dt,jp,jq,hk,jr,js,jt int64
var ju,jv,jw,jx,jy,jz,jA,jB,jC,jD,jE,jF,jG,jH int64
_=hP
du=0
hl=m.G0
bJ=hl-16
m.G0=bJ
aQ= *_i32(a,uint32(l2)+4)
aR= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=du
dv= *_i32(a,uint32(l0)+4)
bh= *_i32(a,uint32(l0)+12)
dw=dv+bh
dx=base.B2i32(l3==dw)
dy=l3+dx
bK=dy-dv
hm= *_i32(a,uint32(l0)+184)
dz=int32(1)<<(uint(hm)%32)
if uint32(dz)<uint32(bK-bh){goto J
}
dA=bh
K:hn= *_i32(a,uint32(l0)+24)
if hn!=0{goto L
}
dB=dA
M:bi=bK-dB
dC=base.B2i32(uint32(bi)<uint32(aR))
if uint32(bi)<uint32(aR){goto N
}
bL=aR
O:dD=base.B2i32(uint32(bi)<uint32(aQ))
if uint32(bi)<uint32(aQ){goto P
}
bM=aQ
Q:Y=l3+l4
if dx<l4-8{goto R
}
dj=l2
g5=l3
bI=bL
g6=Y
g7=bJ
dk=bM
dl=aR
g8=aQ
dm=dC
g9=dD
S:if dm!=0{goto T
}
ha=0
U:if bI!=0{goto V
}
hb=ha
W: *_i32(a,uint32(dj))=hb
if g9!=0{goto X
}
dn=0
Y:if bI!=0{goto Z
}
hc=dn
aa:if dm!=0{goto ab
}
hd=dn
ac:if dk!=0{goto ad
}
he=hd
ae: *_i32(a,uint32(dj)+4)=he
m.G0=g7+16
return g6-g5
J:dA=bK-dz
goto K
L:dB=bh
goto M
N:bL=du
goto O
P:bM=0
goto Q
R:dE=4
dF= *_i32(a,uint32(l0)+200)
if uint32(dF)<=uint32(dE){goto af
}
dG=dF
ag:b=l0
c=l1
Z=l2
i=l3
d=dy
v=bL
g=Y
e=bJ
j=Y-3
bN=bM
o=Y-8
p=Y-32
aa=aR
r=Y-1
ab=aQ
w=dG-4
z=dw
ac=dC
ad=dD
ah:bj=0
x=bj-v
dH=d+1
if v==bj{E=bj
goto j
}
ho= *_i32(a,uint32(dH-v))
hp= *_i32(a,uint32(d)+1)
if ho!=hp{E=bj
goto j
}
aS=d+5
dI=aS+x
if uint32(j)<=uint32(aS){goto ai
}
dJ= *_i32(a,uint32(dI))
dK= *_i32(a,uint32(aS))
if dJ!=dK{goto aj
}
dL=d+9
aT=0
ak:dM=aT+dL
if uint32(j)<=uint32(dM){goto al
}
dN=aT+4
dO= *_i32(a,uint32(aT+(dL+x)))
dP= *_i32(a,uint32(dM))
if dO==dP{aT=dN
goto ak
}
bP=int32(uint32(base.I32_ctz(dP^dO))>>3)+dN
k:E=bP+4
j: *_i32(a,uint32(e)+12)=999999999
switch w{case 0:goto am
case 1:goto an
default:}
bo= *_i32(a,uint32(b)+4)
H= *_i32(a,uint32(b)+28)
b5=bo+H
if uint32(b5)<=uint32(d){goto ao
}
ez=0
ap:I=ez
l:hP=base.B2i32(uint32(E)<uint32(I))
if uint32(E)<uint32(I){goto aq
}
bq=E
ar:if 4<=uint32(bq){goto as
}
gM=d-i
*_i32(a,uint32(b)+220)=base.B2i32(2047<uint32(gM))
ba=b
bb=c
aE=Z
aF=i
aG=d+int32(uint32(gM)>>8)+1
aH=v
aI=g
aJ=e
bc=j
aK=bN
aL=o
bd=p
aM=aa
be=r
aN=ab
bf=w
bg=z
aO=ac
aP=ad
c:if uint32(aG)<uint32(aL){b=ba
c=bb
Z=aE
i=aF
d=aG
v=aH
g=aI
e=aJ
j=bc
bN=aK
o=aL
p=bd
aa=aM
r=be
ab=aN
w=bf
z=bg
ac=aO
ad=aP
goto ah
}
dj=aE
g5=aF
bI=aH
g6=aI
g7=aJ
dk=aK
dl=aM
g8=aN
dm=aO
g9=aP
goto S
af:dG=dE
goto ag
aj:bP=int32(uint32(base.I32_ctz(dK^dJ))>>3)
goto k
m:if uint32(r)<=uint32(ae){bO=aU
af=ae
goto n
}
hq=int32(*_u16(a,uint32(aU)))
hr=int32(*_u16(a,uint32(ae)))
if hq!=hr{bO=aU
af=ae
goto n
}
dR=2
bO=aU+dR
af=ae+dR
n:if uint32(af)<uint32(g){goto at
}
dS=af
au:bP=dS-aS
goto k
ai:aU=dI
ae=aS
goto m
al:dQ=d+aT+9
aU=dQ+x
ae=dQ
goto m
at:hs=int32(*_u8(a,uint32(bO)))
ht=int32(*_u8(a,uint32(af)))
dS=af+base.B2i32(hs==ht)
goto au
f: *_i32(a,uint32(W))=y
*_u16(a,uint32(W)+4)=uint16(U)
gN=c6-3
if 65536<=uint32(gN){goto av
}
aw: *_u16(a,uint32(W)+6)=uint16(gN)
gO=W+8
*_i32(a,uint32(c)+4)=gO
i0= *_i32(a,uint32(b)+220)
if i0!=0{goto ax
}
ay:bG=D+c6
if bE==0{goto o
}
if uint32(o)<uint32(bG){goto o
}
dd=bG
de=bE
df=gO
dg=c7
n=dd
X=de
gP=df
az=dg
az:i1= *_i32(a,uint32(n))
i2= *_i32(a,uint32(n-X))
if i1!=i2{goto aA
}
a7=n+4
dh=0-X
gQ=a7+dh
if uint32(j)<=uint32(a7){goto aB
}
gR= *_i32(a,uint32(gQ))
gS= *_i32(a,uint32(a7))
if gR!=gS{goto aC
}
gT=n+8
a8=0
aD:gU=a8+gT
if uint32(j)<=uint32(gU){goto aE
}
gV=a8+4
gW= *_i32(a,uint32(a8+(gT+dh)))
gX= *_i32(a,uint32(gU))
if gW==gX{a8=gV
goto aD
}
bH=int32(uint32(base.I32_ctz(gW^gX))>>3)+gV
p:if uint32(n)<=uint32(p){goto aF
}
aC=gP
aG:g2=1
*_i32(a,uint32(aC))=g2
i8=0
*_u16(a,uint32(aC)+4)=uint16(i8)
g3=bH+g2
if 65536<=uint32(g3){goto aH
}
aI: *_u16(a,uint32(aC)+6)=uint16(g3)
g4=aC+8
*_i32(a,uint32(c)+4)=g4
aD=n+bH+4
if az==0{goto aJ
}
if uint32(aD)<=uint32(o){dd=aD
de=az
df=g4
dg=X
n=dd
X=de
gP=df
az=dg
goto az
}
ba=b
bb=c
aE=Z
aF=aD
aG=aD
aH=X
aI=g
aJ=e
bc=j
aK=az
aL=o
bd=p
aM=aa
be=r
aN=ab
bf=w
bg=z
aO=ac
aP=ad
goto c
an:bm= *_i32(a,uint32(b)+4)
G= *_i32(a,uint32(b)+28)
bY=bm+G
if uint32(bY)<=uint32(d){goto aK
}
el=0
aL:I=el
goto l
am:bk= *_i32(a,uint32(b)+4)
F= *_i32(a,uint32(b)+28)
bQ=bk+F
if uint32(bQ)<=uint32(d){goto aM
}
d7=0
aN:I=d7
goto l
aM:bR=d-bk
if uint32(bR)<=uint32(F){goto q
}
bS= -1
hu= *_i32(a,uint32(b)+188)
dT=1
bT=int32(int64(bS<<(uint(hu-dT)%32))^int64(bS))
bU= *_i32(a,uint32(b)+100)
bV= *_i32(a,uint32(b)+92)
hv= *_i32(a,uint32(b)+192)
bW=32-hv
if(d-bQ)&dT!=0{goto aO
}
dX=F
aP:if F^bS+d==bk{goto q
}
ag=dX
aQ:dY=ag+bk
hy= *_i32(a,uint32(dY))
dZ= -1640531535
bX=2
d0=bV+int32(uint32(hy*dZ)>>(uint(bW)%32))<<(uint(bX)%32)
hz= *_i32(a,uint32(d0))
*_i32(a,uint32(d0))=ag
d1=3
d2=bU+ag&bT<<(uint(d1)%32)
bl=1
*_i32(a,uint32(d2)+4)=bl
*_i32(a,uint32(d2))=hz
hA= *_i32(a,uint32(dY+bl))
d3=bV+int32(uint32(hA*dZ)>>(uint(bW)%32))<<(uint(bX)%32)
hB= *_i32(a,uint32(d3))
d4=ag+bl
*_i32(a,uint32(d3))=d4
d5=bU+bT&d4<<(uint(d1)%32)
*_i32(a,uint32(d5)+4)=bl
*_i32(a,uint32(d5))=hB
d6=ag+bX
if uint32(d6)<uint32(bR){ag=d6
goto aQ
}
q: *_i32(a,uint32(b)+28)=bR
hC=Fn14935(m,b,d,g,e+12,4,0)
a=m.M
d7=hC
goto aN
aO:hw= *_i32(a,uint32(bQ))
dU=bV+int32(uint32(hw*-1640531535)>>(uint(bW)%32))<<2
hx= *_i32(a,uint32(dU))
*_i32(a,uint32(dU))=F
dV=bU+F&bT<<3
dW=1
*_i32(a,uint32(dV)+4)=dW
*_i32(a,uint32(dV))=hx
dX=F+dW
goto aP
aK:bZ=d-bm
if uint32(bZ)<=uint32(G){goto r
}
b0= -1
hD= *_i32(a,uint32(b)+188)
d8=1
b1=int32(int64(b0<<(uint(hD-d8)%32))^int64(b0))
b2= *_i32(a,uint32(b)+100)
b3= *_i32(a,uint32(b)+92)
hE= *_i32(a,uint32(b)+192)
do=base.I64_extend_i32_u(64-hE)
if(d-bY)&d8!=0{goto aR
}
ec=G
aS:if G^b0+d==bm{goto r
}
ah=ec
aT:ed=ah+bm
jb= *_i64(a,uint32(ed))
hf= -3523014627271114752
b4=2
ee=b3+base.I32_wrap_i64(int64(uint64(jb*hf)>>(uint(do)%64)))<<(uint(b4)%32)
hG= *_i32(a,uint32(ee))
*_i32(a,uint32(ee))=ah
ef=3
eg=b2+ah&b1<<(uint(ef)%32)
bn=1
*_i32(a,uint32(eg)+4)=bn
*_i32(a,uint32(eg))=hG
jc= *_i64(a,uint32(ed+bn))
eh=b3+base.I32_wrap_i64(int64(uint64(jc*hf)>>(uint(do)%64)))<<(uint(b4)%32)
hH= *_i32(a,uint32(eh))
ei=ah+bn
*_i32(a,uint32(eh))=ei
ej=b2+b1&ei<<(uint(ef)%32)
*_i32(a,uint32(ej))=hH
*_i32(a,uint32(ej)+4)=bn
ek=ah+b4
if uint32(ek)<uint32(bZ){ah=ek
goto aT
}
r: *_i32(a,uint32(b)+28)=bZ
hI=Fn14935(m,b,d,g,e+12,5,0)
a=m.M
el=hI
goto aL
aR:ja= *_i64(a,uint32(bY))
d9=b3+base.I32_wrap_i64(int64(uint64(ja*-3523014627271114752)>>(uint(do)%64)))<<2
hF= *_i32(a,uint32(d9))
*_i32(a,uint32(d9))=G
ea=b2+G&b1<<3
eb=1
*_i32(a,uint32(ea)+4)=eb
*_i32(a,uint32(ea))=hF
ec=G+eb
goto aS
ao:b6=d-bo
if uint32(b6)<=uint32(H){goto s
}
b7= -1
hJ= *_i32(a,uint32(b)+188)
em=1
b8=int32(int64(b7<<(uint(hJ-em)%32))^int64(b7))
b9= *_i32(a,uint32(b)+100)
ca= *_i32(a,uint32(b)+92)
hK= *_i32(a,uint32(b)+192)
dp=base.I64_extend_i32_u(64-hK)
if(d-b5)&em!=0{goto aU
}
eq=H
aV:if H^b7+d==bo{goto s
}
ai=eq
aW:er=ai+bo
je= *_i64(a,uint32(er))
hg= -3523014627193847808
cb=2
es=ca+base.I32_wrap_i64(int64(uint64(je*hg)>>(uint(dp)%64)))<<(uint(cb)%32)
hM= *_i32(a,uint32(es))
*_i32(a,uint32(es))=ai
et=3
eu=b9+ai&b8<<(uint(et)%32)
bp=1
*_i32(a,uint32(eu)+4)=bp
*_i32(a,uint32(eu))=hM
jf= *_i64(a,uint32(er+bp))
ev=ca+base.I32_wrap_i64(int64(uint64(jf*hg)>>(uint(dp)%64)))<<(uint(cb)%32)
hN= *_i32(a,uint32(ev))
ew=ai+bp
*_i32(a,uint32(ev))=ew
ex=b9+b8&ew<<(uint(et)%32)
*_i32(a,uint32(ex))=hN
*_i32(a,uint32(ex)+4)=bp
ey=ai+cb
if uint32(ey)<uint32(b6){ai=ey
goto aW
}
s: *_i32(a,uint32(b)+28)=b6
hO=Fn14935(m,b,d,g,e+12,6,0)
a=m.M
ez=hO
goto ap
aU:jd= *_i64(a,uint32(b5))
en=ca+base.I32_wrap_i64(int64(uint64(jd*-3523014627193847808)>>(uint(dp)%64)))<<2
hL= *_i32(a,uint32(en))
*_i32(a,uint32(en))=H
eo=b9+H&b8<<3
ep=1
*_i32(a,uint32(eo)+4)=ep
*_i32(a,uint32(eo))=hL
eq=H+ep
goto aV
aq:bq=I
goto ar
as:if uint32(E)<uint32(I){goto aX
}
cc=dH
aY:hQ= *_i32(a,uint32(e)+12)
if uint32(E)<uint32(I){goto aZ
}
cd=1
a0:if uint32(o)<=uint32(d){y=cd
s=cc
C=bq
goto d
}
J=cd
K=d
aj=cc
L=bq
a1:f=K+1
if J==0{goto a2
}
if v==0{k=J
q=aj
l=L
goto a
}
hR= *_i32(a,uint32(f))
hS= *_i32(a,uint32(f+x))
if hR!=hS{k=J
q=aj
l=L
goto a
}
aV=K+5
eA=aV+x
if uint32(j)<=uint32(aV){goto a3
}
eB= *_i32(a,uint32(eA))
eC= *_i32(a,uint32(aV))
if eB==eC{goto a4
}
cg=int32(uint32(base.I32_ctz(eB^eC))>>3)|4
a5:if cg*3<=base.I32_clz(J)+L*3-30{k=J
q=aj
l=L
goto a
}
k=1
q=f
l=cg
a: *_i32(a,uint32(e)+8)=999999999
switch w{case 0:goto a6
case 1:goto a7
default:}
bv= *_i32(a,uint32(b)+4)
P= *_i32(a,uint32(b)+28)
cw=bv+P
if uint32(cw)<=uint32(f){goto a8
}
fp=0
a9:aX=fp
t:if uint32(aX)<4{goto u
}
fq= *_i32(a,uint32(e)+8)
fr=2
if base.I32_clz(fq)+aX<<(uint(fr)%32)-31<=base.I32_clz(k)+l<<(uint(fr)%32)-27{goto u
}
a1=f
c2=aX
c3=fq
ba:if uint32(a1)<uint32(o){J=c3
K=a1
aj=a1
L=c2
goto a1
}
y=c3
s=a1
C=c2
d:if uint32(y)<4{goto bb
}
if uint32(s)<=uint32(i){goto bc
}
if uint32(s-y+3)<=uint32(z){goto bd
}
bD=s
c4=C
be:a2=bD-1
iK=int32(*_u8(a,uint32(a2)))
gk=2-y+bD
iL=int32(*_u8(a,uint32(gk)))
if iK!=iL{goto bf
}
c5=c4+1
if uint32(a2)<=uint32(i){a3=a2
a4=c5
goto e
}
if uint32(z)<uint32(gk){bD=a2
c4=c5
goto be
}
a3=a2
a4=c5
e:bE=v
D=a3
c6=a4
c7=y-3
bg:U=D-i
V= *_i32(a,uint32(c)+12)
if uint32(D)<=uint32(p){goto bh
}
if uint32(i)<=uint32(p){goto bi
}
ay=i
c8=V
bj:if uint32(D)<=uint32(ay){goto g
}
gw=(D-ay)&7
if gw==0{goto bk
}
c9=c8
da=ay
gx=gw
bl:iM=int32(*_u8(a,uint32(da)))
*_u8(a,uint32(c9))=uint8(iM)
db=1
gy=c9+db
gz=da+db
gA=gx-db
if gA!=0{c9=gy
da=gz
gx=gA
goto bl
}
gB=gy
gC=gz
bm:if 4294967288<uint32(ay-D){goto g
}
t=gB
u=gC
bn:iN=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(t))=uint8(iN)
gD=1
iO=int32(*_u8(a,uint32(u+gD)))
*_u8(a,uint32(t+gD))=uint8(iO)
gE=2
iP=int32(*_u8(a,uint32(u+gE)))
*_u8(a,uint32(t+gE))=uint8(iP)
gF=3
iQ=int32(*_u8(a,uint32(u+gF)))
*_u8(a,uint32(t+gF))=uint8(iQ)
gG=4
iR=int32(*_u8(a,uint32(u+gG)))
*_u8(a,uint32(t+gG))=uint8(iR)
gH=5
iS=int32(*_u8(a,uint32(u+gH)))
*_u8(a,uint32(t+gH))=uint8(iS)
gI=6
iT=int32(*_u8(a,uint32(u+gI)))
*_u8(a,uint32(t+gI))=uint8(iT)
gJ=7
iU=int32(*_u8(a,uint32(u+gJ)))
*_u8(a,uint32(t+gJ))=uint8(iU)
gK=8
gL=u+gK
if gL!=D{t=t+gK
u=gL
goto bn
}
g:iV= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=iV+U
dc= *_i32(a,uint32(c)+4)
if uint32(U)<65536{W=dc
goto f
}
*_i32(a,uint32(c)+36)=1
iW= *_i32(a,uint32(c))
*_i32(a,uint32(c)+40)=(dc-iW)>>3
W=dc
goto f
aX:cc=d
goto aY
aZ:cd=hQ
goto a0
a2:k=0
q=aj
l=L
goto a
h:eI=cf-aV
if 4294967291<uint32(eI){k=J
q=aj
l=L
goto a
}
cg=eI+4
goto a5
v:if uint32(r)<=uint32(al){am=al
ce=aW
goto w
}
hT=int32(*_u16(a,uint32(aW)))
hU=int32(*_u16(a,uint32(al)))
if hT!=hU{am=al
ce=aW
goto w
}
eH=2
am=al+eH
ce=aW+eH
w:if uint32(g)<=uint32(am){cf=am
goto h
}
hV=int32(*_u8(a,uint32(ce)))
hW=int32(*_u8(a,uint32(am)))
cf=am+base.B2i32(hV==hW)
goto h
a3:al=aV
aW=eA
goto v
a4:ak=K+9
bo:eD=ak+x
if uint32(j)<=uint32(ak){al=ak
aW=eD
goto v
}
eE= *_i32(a,uint32(ak))
eF=ak+4
eG= *_i32(a,uint32(eD))
if eE==eG{ak=eF
goto bo
}
cf=eF+int32(uint32(base.I32_ctz(eG^eE))>>3)-4
goto h
u:if uint32(o)<=uint32(f){y=k
s=q
C=l
goto d
}
h=K+2
if k==0{goto bp
}
if v==0{A=k
Q=q
B=l
goto b
}
ij= *_i32(a,uint32(h))
ik= *_i32(a,uint32(h+x))
if ij!=ik{A=k
Q=q
B=l
goto b
}
aY=K+6
fs=aY+x
if uint32(j)<=uint32(aY){goto bq
}
ft= *_i32(a,uint32(fs))
fu= *_i32(a,uint32(aY))
if ft==fu{goto br
}
cF=int32(uint32(base.I32_ctz(ft^fu))>>3)|4
bs:if cF<<2<=base.I32_clz(k)+l<<2-30{A=k
Q=q
B=l
goto b
}
A=1
Q=h
B=cF
b: *_i32(a,uint32(e)+4)=999999999
switch w{case 0:goto bt
case 1:goto bu
default:}
bB= *_i32(a,uint32(b)+4)
T= *_i32(a,uint32(b)+28)
cV=bB+T
if uint32(cV)<=uint32(h){goto bv
}
gh=0
bw:a0=gh
x:if uint32(a0)<4{y=A
s=Q
C=B
goto d
}
gi= *_i32(a,uint32(e)+4)
gj=2
if base.I32_clz(gi)+a0<<(uint(gj)%32)-31<=base.I32_clz(A)+B<<(uint(gj)%32)-24{y=A
s=Q
C=B
goto d
}
a1=h
c2=a0
c3=gi
goto ba
a7:bt= *_i32(a,uint32(b)+4)
O= *_i32(a,uint32(b)+28)
cp=bt+O
if uint32(cp)<=uint32(f){goto bx
}
fb=0
by:aX=fb
goto t
a6:br= *_i32(a,uint32(b)+4)
N= *_i32(a,uint32(b)+28)
ch=br+N
if uint32(ch)<=uint32(f){goto bz
}
eX=0
bA:aX=eX
goto t
bz:ci=f-br
if uint32(ci)<=uint32(N){goto y
}
cj= -1
hX= *_i32(a,uint32(b)+188)
eJ=1
ck=int32(int64(cj<<(uint(hX-eJ)%32))^int64(cj))
cl= *_i32(a,uint32(b)+100)
cm= *_i32(a,uint32(b)+92)
hY= *_i32(a,uint32(b)+192)
cn=32-hY
if(f-ch)&eJ!=0{goto bB
}
eN=N
bC:if N^cj+f==br{goto y
}
an=eN
bD:eO=an+br
h1= *_i32(a,uint32(eO))
eP= -1640531535
co=2
eQ=cm+int32(uint32(h1*eP)>>(uint(cn)%32))<<(uint(co)%32)
h2= *_i32(a,uint32(eQ))
*_i32(a,uint32(eQ))=an
eR=3
eS=cl+an&ck<<(uint(eR)%32)
bs=1
*_i32(a,uint32(eS)+4)=bs
*_i32(a,uint32(eS))=h2
h3= *_i32(a,uint32(eO+bs))
eT=cm+int32(uint32(h3*eP)>>(uint(cn)%32))<<(uint(co)%32)
h4= *_i32(a,uint32(eT))
eU=an+bs
*_i32(a,uint32(eT))=eU
eV=cl+ck&eU<<(uint(eR)%32)
*_i32(a,uint32(eV)+4)=bs
*_i32(a,uint32(eV))=h4
eW=an+co
if uint32(eW)<uint32(ci){an=eW
goto bD
}
y: *_i32(a,uint32(b)+28)=ci
h5=Fn14935(m,b,f,g,e+8,4,0)
a=m.M
eX=h5
goto bA
bB:hZ= *_i32(a,uint32(ch))
eK=cm+int32(uint32(hZ*-1640531535)>>(uint(cn)%32))<<2
h0= *_i32(a,uint32(eK))
*_i32(a,uint32(eK))=N
eL=cl+N&ck<<3
eM=1
*_i32(a,uint32(eL)+4)=eM
*_i32(a,uint32(eL))=h0
eN=N+eM
goto bC
bx:cq=f-bt
if uint32(cq)<=uint32(O){goto z
}
cr= -1
h6= *_i32(a,uint32(b)+188)
eY=1
cs=int32(int64(cr<<(uint(h6-eY)%32))^int64(cr))
ct= *_i32(a,uint32(b)+100)
cu= *_i32(a,uint32(b)+92)
h7= *_i32(a,uint32(b)+192)
dq=base.I64_extend_i32_u(64-h7)
if(f-cp)&eY!=0{goto bE
}
e2=O
bF:if O^cr+f==bt{goto z
}
ao=e2
bG:e3=ao+bt
jh= *_i64(a,uint32(e3))
hh= -3523014627271114752
cv=2
e4=cu+base.I32_wrap_i64(int64(uint64(jh*hh)>>(uint(dq)%64)))<<(uint(cv)%32)
h9= *_i32(a,uint32(e4))
*_i32(a,uint32(e4))=ao
e5=3
e6=ct+ao&cs<<(uint(e5)%32)
bu=1
*_i32(a,uint32(e6)+4)=bu
*_i32(a,uint32(e6))=h9
ji= *_i64(a,uint32(e3+bu))
e7=cu+base.I32_wrap_i64(int64(uint64(ji*hh)>>(uint(dq)%64)))<<(uint(cv)%32)
ia= *_i32(a,uint32(e7))
e8=ao+bu
*_i32(a,uint32(e7))=e8
e9=ct+cs&e8<<(uint(e5)%32)
*_i32(a,uint32(e9))=ia
*_i32(a,uint32(e9)+4)=bu
fa=ao+cv
if uint32(fa)<uint32(cq){ao=fa
goto bG
}
z: *_i32(a,uint32(b)+28)=cq
ib=Fn14935(m,b,f,g,e+8,5,0)
a=m.M
fb=ib
goto by
bE:jg= *_i64(a,uint32(cp))
eZ=cu+base.I32_wrap_i64(int64(uint64(jg*-3523014627271114752)>>(uint(dq)%64)))<<2
h8= *_i32(a,uint32(eZ))
*_i32(a,uint32(eZ))=O
e0=ct+O&cs<<3
e1=1
*_i32(a,uint32(e0)+4)=e1
*_i32(a,uint32(e0))=h8
e2=O+e1
goto bF
a8:cx=f-bv
if uint32(cx)<=uint32(P){goto A
}
cy= -1
ic= *_i32(a,uint32(b)+188)
fc=1
cz=int32(int64(cy<<(uint(ic-fc)%32))^int64(cy))
cA= *_i32(a,uint32(b)+100)
cB= *_i32(a,uint32(b)+92)
id= *_i32(a,uint32(b)+192)
dr=base.I64_extend_i32_u(64-id)
if(f-cw)&fc!=0{goto bH
}
fg=P
bI:if P^cy+f==bv{goto A
}
ap=fg
bJ:fh=ap+bv
jk= *_i64(a,uint32(fh))
hi= -3523014627193847808
cC=2
fi=cB+base.I32_wrap_i64(int64(uint64(jk*hi)>>(uint(dr)%64)))<<(uint(cC)%32)
ig= *_i32(a,uint32(fi))
*_i32(a,uint32(fi))=ap
fj=3
fk=cA+ap&cz<<(uint(fj)%32)
bw=1
*_i32(a,uint32(fk)+4)=bw
*_i32(a,uint32(fk))=ig
jl= *_i64(a,uint32(fh+bw))
fl=cB+base.I32_wrap_i64(int64(uint64(jl*hi)>>(uint(dr)%64)))<<(uint(cC)%32)
ih= *_i32(a,uint32(fl))
fm=ap+bw
*_i32(a,uint32(fl))=fm
fn=cA+cz&fm<<(uint(fj)%32)
*_i32(a,uint32(fn))=ih
*_i32(a,uint32(fn)+4)=bw
fo=ap+cC
if uint32(fo)<uint32(cx){ap=fo
goto bJ
}
A: *_i32(a,uint32(b)+28)=cx
ii=Fn14935(m,b,f,g,e+8,6,0)
a=m.M
fp=ii
goto a9
bH:jj= *_i64(a,uint32(cw))
fd=cB+base.I32_wrap_i64(int64(uint64(jj*-3523014627193847808)>>(uint(dr)%64)))<<2
ie= *_i32(a,uint32(fd))
*_i32(a,uint32(fd))=P
fe=cA+P&cz<<3
ff=1
*_i32(a,uint32(fe)+4)=ff
*_i32(a,uint32(fe))=ie
fg=P+ff
goto bI
bp:A=0
Q=q
B=l
goto b
i:fA=cE-aY
if 4294967291<uint32(fA){A=k
Q=q
B=l
goto b
}
cF=fA+4
goto bs
B:if uint32(r)<=uint32(ar){as=ar
cD=aZ
goto C
}
il=int32(*_u16(a,uint32(aZ)))
im=int32(*_u16(a,uint32(ar)))
if il!=im{as=ar
cD=aZ
goto C
}
fz=2
as=ar+fz
cD=aZ+fz
C:if uint32(g)<=uint32(as){cE=as
goto i
}
in=int32(*_u8(a,uint32(cD)))
io=int32(*_u8(a,uint32(as)))
cE=as+base.B2i32(in==io)
goto i
bq:ar=aY
aZ=fs
goto B
br:aq=K+10
bK:fv=aq+x
if uint32(j)<=uint32(aq){ar=aq
aZ=fv
goto B
}
fw= *_i32(a,uint32(aq))
fx=aq+4
fy= *_i32(a,uint32(fv))
if fw==fy{aq=fx
goto bK
}
cE=fx+int32(uint32(base.I32_ctz(fy^fw))>>3)-4
goto i
bu:bz= *_i32(a,uint32(b)+4)
S= *_i32(a,uint32(b)+28)
cO=bz+S
if uint32(cO)<=uint32(h){goto bL
}
f3=0
bM:a0=f3
goto x
bt:bx= *_i32(a,uint32(b)+4)
R= *_i32(a,uint32(b)+28)
cG=bx+R
if uint32(cG)<=uint32(h){goto bN
}
fP=0
bO:a0=fP
goto x
bN:cH=h-bx
if uint32(cH)<=uint32(R){goto D
}
cI= -1
ip= *_i32(a,uint32(b)+188)
fB=1
cJ=int32(int64(cI<<(uint(ip-fB)%32))^int64(cI))
cK= *_i32(a,uint32(b)+100)
cL= *_i32(a,uint32(b)+92)
iq= *_i32(a,uint32(b)+192)
cM=32-iq
if(h-cG)&fB!=0{goto bP
}
fF=R
bQ:if R^cI+h==bx{goto D
}
at=fF
bR:fG=at+bx
it= *_i32(a,uint32(fG))
fH= -1640531535
cN=2
fI=cL+int32(uint32(it*fH)>>(uint(cM)%32))<<(uint(cN)%32)
iu= *_i32(a,uint32(fI))
*_i32(a,uint32(fI))=at
fJ=3
fK=cK+at&cJ<<(uint(fJ)%32)
by=1
*_i32(a,uint32(fK)+4)=by
*_i32(a,uint32(fK))=iu
iv= *_i32(a,uint32(fG+by))
fL=cL+int32(uint32(iv*fH)>>(uint(cM)%32))<<(uint(cN)%32)
iw= *_i32(a,uint32(fL))
fM=at+by
*_i32(a,uint32(fL))=fM
fN=cK+cJ&fM<<(uint(fJ)%32)
*_i32(a,uint32(fN)+4)=by
*_i32(a,uint32(fN))=iw
fO=at+cN
if uint32(fO)<uint32(cH){at=fO
goto bR
}
D: *_i32(a,uint32(b)+28)=cH
ix=Fn14935(m,b,h,g,e+4,4,0)
a=m.M
fP=ix
goto bO
bP:ir= *_i32(a,uint32(cG))
fC=cL+int32(uint32(ir*-1640531535)>>(uint(cM)%32))<<2
is= *_i32(a,uint32(fC))
*_i32(a,uint32(fC))=R
fD=cK+R&cJ<<3
fE=1
*_i32(a,uint32(fD)+4)=fE
*_i32(a,uint32(fD))=is
fF=R+fE
goto bQ
bL:cP=h-bz
if uint32(cP)<=uint32(S){goto E
}
cQ= -1
iy= *_i32(a,uint32(b)+188)
fQ=1
cR=int32(int64(cQ<<(uint(iy-fQ)%32))^int64(cQ))
cS= *_i32(a,uint32(b)+100)
cT= *_i32(a,uint32(b)+92)
iz= *_i32(a,uint32(b)+192)
ds=base.I64_extend_i32_u(64-iz)
if(h-cO)&fQ!=0{goto bS
}
fU=S
bT:if S^cQ+h==bz{goto E
}
au=fU
bU:fV=au+bz
jn= *_i64(a,uint32(fV))
hj= -3523014627271114752
cU=2
fW=cT+base.I32_wrap_i64(int64(uint64(jn*hj)>>(uint(ds)%64)))<<(uint(cU)%32)
iB= *_i32(a,uint32(fW))
*_i32(a,uint32(fW))=au
fX=3
fY=cS+au&cR<<(uint(fX)%32)
bA=1
*_i32(a,uint32(fY)+4)=bA
*_i32(a,uint32(fY))=iB
jo= *_i64(a,uint32(fV+bA))
fZ=cT+base.I32_wrap_i64(int64(uint64(jo*hj)>>(uint(ds)%64)))<<(uint(cU)%32)
iC= *_i32(a,uint32(fZ))
f0=au+bA
*_i32(a,uint32(fZ))=f0
f1=cS+cR&f0<<(uint(fX)%32)
*_i32(a,uint32(f1))=iC
*_i32(a,uint32(f1)+4)=bA
f2=au+cU
if uint32(f2)<uint32(cP){au=f2
goto bU
}
E: *_i32(a,uint32(b)+28)=cP
iD=Fn14935(m,b,h,g,e+4,5,0)
a=m.M
f3=iD
goto bM
bS:jm= *_i64(a,uint32(cO))
fR=cT+base.I32_wrap_i64(int64(uint64(jm*-3523014627271114752)>>(uint(ds)%64)))<<2
iA= *_i32(a,uint32(fR))
*_i32(a,uint32(fR))=S
fS=cS+S&cR<<3
fT=1
*_i32(a,uint32(fS)+4)=fT
*_i32(a,uint32(fS))=iA
fU=S+fT
goto bT
bv:cW=h-bB
if uint32(cW)<=uint32(T){goto F
}
cX= -1
iE= *_i32(a,uint32(b)+188)
f4=1
cY=int32(int64(cX<<(uint(iE-f4)%32))^int64(cX))
cZ= *_i32(a,uint32(b)+100)
c0= *_i32(a,uint32(b)+92)
iF= *_i32(a,uint32(b)+192)
dt=base.I64_extend_i32_u(64-iF)
if(h-cV)&f4!=0{goto bV
}
f8=T
bW:if T^cX+h==bB{goto F
}
av=f8
bX:f9=av+bB
jq= *_i64(a,uint32(f9))
hk= -3523014627193847808
c1=2
ga=c0+base.I32_wrap_i64(int64(uint64(jq*hk)>>(uint(dt)%64)))<<(uint(c1)%32)
iH= *_i32(a,uint32(ga))
*_i32(a,uint32(ga))=av
gb=3
gc=cZ+av&cY<<(uint(gb)%32)
bC=1
*_i32(a,uint32(gc)+4)=bC
*_i32(a,uint32(gc))=iH
jr= *_i64(a,uint32(f9+bC))
gd=c0+base.I32_wrap_i64(int64(uint64(jr*hk)>>(uint(dt)%64)))<<(uint(c1)%32)
iI= *_i32(a,uint32(gd))
ge=av+bC
*_i32(a,uint32(gd))=ge
gf=cZ+cY&ge<<(uint(gb)%32)
*_i32(a,uint32(gf))=iI
*_i32(a,uint32(gf)+4)=bC
gg=av+c1
if uint32(gg)<uint32(cW){av=gg
goto bX
}
F: *_i32(a,uint32(b)+28)=cW
iJ=Fn14935(m,b,h,g,e+4,6,0)
a=m.M
gh=iJ
goto bw
bV:jp= *_i64(a,uint32(cV))
f5=c0+base.I32_wrap_i64(int64(uint64(jp*-3523014627193847808)>>(uint(dt)%64)))<<2
iG= *_i32(a,uint32(f5))
*_i32(a,uint32(f5))=T
f6=cZ+T&cY<<3
f7=1
*_i32(a,uint32(f6)+4)=f7
*_i32(a,uint32(f6))=iG
f8=T+f7
goto bW
bb:bE=bN
D=s
c6=C
c7=v
goto bg
bc:a3=s
a4=C
goto e
bd:a3=s
a4=C
goto e
bf:a3=bD
a4=c4
goto e
G:iX= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=iX+U
iY= *_i32(a,uint32(c)+4)
W=iY
goto f
bh:js= *_i64(a,uint32(i))
jt= *_i64(a,uint32(i)+8)
*_i64(a,uint32(V)+8)=jt
*_i64(a,uint32(V))=js
if uint32(U)<17{goto G
}
ju= *_i64(a,uint32(i)+16)
bF= *_i32(a,uint32(c)+12)
jv= *_i64(a,uint32(i)+24)
*_i64(a,uint32(bF)+24)=jv
*_i64(a,uint32(bF)+16)=ju
if uint32(U)<33{goto G
}
a5=i+48
aw=bF+32
bY:gl=16
gm=a5-gl
jw= *_i64(a,uint32(gm))
jx= *_i64(a,uint32(gm)+8)
*_i64(a,uint32(aw)+8)=jx
*_i64(a,uint32(aw))=jw
jy= *_i64(a,uint32(a5))
jz= *_i64(a,uint32(a5)+8)
*_i64(a,uint32(aw+24))=jz
*_i64(a,uint32(aw+gl))=jy
gn=32
gp=aw+gn
if uint32(gp)<uint32(bF+U){a5=a5+gn
aw=gp
goto bY
}
goto g
bi:jA= *_i64(a,uint32(i))
jB= *_i64(a,uint32(i)+8)
*_i64(a,uint32(V)+8)=jB
*_i64(a,uint32(V))=jA
gq=p-i
gr=V+gq
if 17<=uint32(gq){goto bZ
}
b0:ay=p
c8=gr
goto bj
bZ:a6=i+32
ax=V+16
b1:gs=16
gt=a6-gs
jC= *_i64(a,uint32(gt))
jD= *_i64(a,uint32(gt)+8)
*_i64(a,uint32(ax)+8)=jD
*_i64(a,uint32(ax))=jC
jE= *_i64(a,uint32(a6))
jF= *_i64(a,uint32(a6)+8)
*_i64(a,uint32(ax+24))=jF
*_i64(a,uint32(ax+gs))=jE
gu=32
gv=ax+gu
if uint32(gv)<uint32(gr){a6=a6+gu
ax=gv
goto b1
}
goto b0
bk:gB=c8
gC=ay
goto bm
av: *_i32(a,uint32(c)+36)=2
iZ= *_i32(a,uint32(c))
*_i32(a,uint32(c)+40)=(W-iZ)>>3
goto aw
ax: *_i32(a,uint32(b)+220)=0
goto ay
o:ba=b
bb=c
aE=Z
aF=bG
aG=bG
aH=c7
aI=g
aJ=e
bc=j
aK=bE
aL=o
bd=p
aM=aa
be=r
aN=ab
bf=w
bg=z
aO=ac
aP=ad
goto c
aA:ba=b
bb=c
aE=Z
aF=n
aG=n
aH=az
aI=g
aJ=e
bc=j
aK=X
aL=o
bd=p
aM=aa
be=r
aN=ab
bf=w
bg=z
aO=ac
aP=ad
goto c
aC:bH=int32(uint32(base.I32_ctz(gR^gS))>>3)
goto p
H:if uint32(r)<=uint32(aA){aB=aA
di=a9
goto I
}
i3=int32(*_u16(a,uint32(a9)))
i4=int32(*_u16(a,uint32(aA)))
if i3!=i4{aB=aA
di=a9
goto I
}
gZ=2
aB=aA+gZ
di=a9+gZ
I:if uint32(aB)<uint32(g){goto b2
}
g0=aB
b3:bH=g0-a7
goto p
aB:aA=a7
a9=gQ
goto H
aE:gY=n+a8+8
aA=gY
a9=gY+dh
goto H
b2:i5=int32(*_u8(a,uint32(di)))
i6=int32(*_u8(a,uint32(aB)))
g0=aB+base.B2i32(i5==i6)
goto b3
aF:jG= *_i64(a,uint32(n))
g1= *_i32(a,uint32(c)+12)
jH= *_i64(a,uint32(n)+8)
*_i64(a,uint32(g1)+8)=jH
*_i64(a,uint32(g1))=jG
i7= *_i32(a,uint32(c)+4)
aC=i7
goto aG
aH: *_i32(a,uint32(c)+36)=2
i9= *_i32(a,uint32(c))
*_i32(a,uint32(c)+40)=(aC-i9)>>3
goto aI
aJ:ba=b
bb=c
aE=Z
aF=aD
aG=aD
aH=X
aI=g
aJ=e
bc=j
aK=az
aL=o
bd=p
aM=aa
be=r
aN=ab
bf=w
bg=z
aO=ac
aP=ad
goto c
T:ha=dl
goto U
V:hb=bI
goto W
X:dn=g8
goto Y
Z:hc=dl
goto aa
ab:hd=hc
goto ac
ad:he=dk
goto ae
}
func Fn14928(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var es,c,bT,bU,bV,a3,bW,aG,a4,h,f,g,bX,aH,bY,b int32
var bZ,b0,b1,b2,C,a5,b3,aI,b4,a6,et,a7,b5,b6,D,O int32
var eu,a8,an,a9,ev,P,b7,e,d,p,ba,b8,b9,ca,aJ,bb int32
var cb,ew,cc,ao,ex,ey,cd,bc,ez,t,ap,bd,ce,aK,cf,cg int32
var ch,Q,ci,cj,ck,cl,cm,aq,R,eA,eB,cn,be,S,eC,eD int32
var co,E,aL,cp,cq,cr,cs,ct,T,cu,cv,cw,cx,cy,ar,U int32
var eE,eF,cz,bf,V,eG,eH,cA,bg,cB,u,eI,eJ,eK,eL,eM int32
var eN,eO,eP,eQ,i,eR,aM,bh,eS,bi,cC,F,v,w,x,bj int32
var j,cD,bk,cE,eT,cF,eU,aN,eV,bl,eW,cG,y,cH,as,bm int32
var cI,aO,cJ,cK,cL,W,cM,cN,cO,cP,cQ,at,X,eX,eY,cR int32
var bn,Y,eZ,e0,cS,G,aP,cT,cU,cV,cW,cX,Z,cY,cZ,c0 int32
var c1,c2,au,aa,e1,e2,c3,bo,ab,e3,e4,c4,bp,bq,c5,c6 int32
var z,q,r,e5,e6,e7,e8,e9,fa,fb,fc,fd,k,br,c7,c8 int32
var c9,s,H,I,da,aQ,fe,bs,bt,av,aR,bu,ff,fg,db,dc int32
var dd,aS,aT,A,bv,bw,bx,J,K,aU,aw,ac,de,df,dg,dh int32
var di,dj,ax,ad,dk,dl,dm,dn,ae,by,do,bz,bA,dp,fh,bB int32
var dq,dr,ds,dt,du,n,o,fi,dv,fj,dw,fk,dx,fl,dy,fm int32
var dz,fn,dA,fo,dB,fp,dC,dD,fq,bC,fr,dE,fs,ft,L,dF int32
var fu,dG,aV,fv,aW,dH,dI,dJ,dK,bD,dL,dM,aX,bE,fw,bF int32
var dN,dO,l,bG,dP,bH,af,bI,aY,bJ,aZ,bK,dQ,fx,dR,ay int32
var fy,fz,dS,bL,fA,dT,B,az,bM,dU,a0,dV,dW,dX,ag,dY int32
var dZ,d0,d1,d2,aA,ah,fB,fC,d3,bN,ai,fD,fE,d4,N,a1 int32
var d5,d6,d7,d8,d9,aj,ea,eb,ec,ed,ee,aB,ak,fF,fG,ef int32
var bO,al,fH,fI,eg,bP,bQ,eh,fJ,am,ei,fK,ej,fL,ek,a2 int32
var aC,aD,aE,aF,el,em,en,eo,ep int32
var eq,bR,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ int64
var f0,f1,er,bS,f2,f3,f4,f5 int64
_,_,_,_,_=ey,eR,eV,fe,fz
es=m.G0
c=es-16
m.G0=c
bT= *_i32(a,uint32(l2)+4)
bU= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+220)=0
bV= *_i32(a,uint32(l0)+196)
a3=4
bW= *_i32(a,uint32(l0)+200)
if uint32(bW)<=uint32(a3){goto C
}
aG=bW
D:if 6<=uint32(aG){goto E
}
a4=aG
F:h= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+12)
g=h+f
bX=base.B2i32(l3==g)
aH= *_i32(a,uint32(l0)+28)
bY=8
b=l3+l4
bZ=b-15
b0=aH+h
b1=bZ-b0
if uint32(bY)<=uint32(b1){goto G
}
b2=b1
H:C=b-16
if uint32(b0)<=uint32(C){goto I
}
a5=0
J:if uint32(aH)<uint32(aH+a5){goto K
}
L:if bX<l4-16{goto M
}
el=l3
em=bU
en=bT
N: *_i32(a,uint32(l2)+4)=en
*_i32(a,uint32(l2))=em
m.G0=c+16
return b-el
C:aG=a3
goto D
E:a4=6
goto F
G:b2=bY
goto H
I:a5=b2
goto J
K:b3= *_i32(a,uint32(l0)+36)
eq=base.I64_extend_i32_u(56-b3)
bR= *_i64(a,uint32(l0)+80)
aI=aH
b4=a5
O:a6=aI+h
switch a4-5{case 0:goto P
case 1:goto Q
default:}
et= *_i32(a,uint32(a6))
a7=int32(uint32(et*-1640531535^base.I32_wrap_i64(bR))>>(uint(24-b3)%32))
n: *_i32(a,uint32(l0+44+aI&7<<2))=a7
b5=1
b6=b4-b5
if b6!=0{aI=aI+b5
b4=b6
goto O
}
goto L
Q:fN= *_i64(a,uint32(a6))
a7=base.I32_wrap_i64(int64(uint64(fN*-3523014627193847808^bR)>>(uint(eq)%64)))
goto n
P:fM= *_i64(a,uint32(a6))
a7=base.I32_wrap_i64(int64(uint64(fM*-3523014627271114752^bR)>>(uint(eq)%64)))
goto n
M:if uint32(a3)<uint32(bV){goto R
}
D=4
S:O= *_i32(a,uint32(l0)+8)
eu= *_i32(a,uint32(l0)+16)
a8=O+f
an=b-32
a9=1
ev= *_i32(a,uint32(l0)+184)
P=a9<<(uint(ev)%32)
b7=aG-4
e=l3
d=l3+bX
p=bU
ba=bT
T:b8=1
b9=d+b8
ca=d-h
aJ=ca+b8
bb= *_i32(a,uint32(l0)+16)
if uint32(P)<uint32(aJ-bb){goto U
}
cb=bb
V:ew= *_i32(a,uint32(l0)+24)
if ew!=0{goto W
}
cc=cb
X:if uint32(aJ-cc)<uint32(p){u=0
goto d
}
ao=aJ-p
if 4294967292<uint32(ao-f){u=0
goto d
}
ex= *_i32(a,uint32(b9))
ey=base.B2i32(uint32(ao)<uint32(f))
if uint32(ao)<uint32(f){goto Y
}
cd=h
Z:bc=cd+ao
ez= *_i32(a,uint32(bc))
if ex!=ez{u=0
goto d
}
t=d+5
ap=bc+4
if uint32(ao)<uint32(f){goto aa
}
bd=b
ab:ce=t+(bd-ap)
if uint32(ce)<uint32(b){goto ac
}
aK=b
ad:cf=aK-3
if uint32(t)<uint32(cf){goto ae
}
aq=ap
R=t
af:if uint32(aK-1)<=uint32(R){be=aq
S=R
goto o
}
eA=int32(*_u16(a,uint32(aq)))
eB=int32(*_u16(a,uint32(R)))
if eA!=eB{be=aq
S=R
goto o
}
cn=2
be=aq+cn
S=R+cn
o:if uint32(S)<uint32(aK){goto ag
}
co=S
ah:E=co-t
p:if bd==E+ap{goto ai
}
cB=E
aj:u=cB+4
d: *_i32(a,uint32(c)+12)=999999999
switch b7{case 0:goto ak
case 1:goto al
default:}
switch D-4{case 0:goto am
case 1:goto an
default:}
eQ=Fn14926(m,l0,d,b,c+12)
a=m.M
i=eQ
a:eR=base.B2i32(uint32(u)<uint32(i))
if uint32(u)<uint32(i){goto ao
}
aM=u
ap:if 4<=uint32(aM){goto aq
}
dE=d-e
*_i32(a,uint32(l0)+220)=base.B2i32(2303<uint32(dE))
aC=e
aD=d+int32(uint32(dE)>>8)+1
aE=p
aF=ba
e:if uint32(aD)<uint32(C){e=aC
d=aD
p=aE
ba=aF
goto T
}
el=aC
em=aE
en=aF
goto N
R:D=bV
goto S
U:cb=aJ-P
goto V
W:cc=bb
goto X
Y:cd=O
goto Z
aa:bd=a8
goto ab
ar:E=int32(uint32(base.I32_ctz(cg^ch))>>3)
goto p
ac:aK=ce
goto ad
ae:cg= *_i32(a,uint32(ap))
ch= *_i32(a,uint32(t))
if cg!=ch{goto ar
}
Q=0
as:ci=Q+(d+9)
if uint32(cf)<=uint32(ci){goto at
}
cj=Q+4
ck= *_i32(a,uint32(Q+(bc+8)))
cl= *_i32(a,uint32(ci))
if ck==cl{Q=cj
goto as
}
E=int32(uint32(base.I32_ctz(cl^ck))>>3)+cj
goto p
at:cm=4
aq=ap+Q+cm
R=t+Q+cm
goto af
ag:eC=int32(*_u8(a,uint32(be)))
eD=int32(*_u8(a,uint32(S)))
co=S+base.B2i32(eC==eD)
goto ah
ai:aL=t+E
cp=b-3
if uint32(cp)<=uint32(aL){goto au
}
cq= *_i32(a,uint32(g))
cr= *_i32(a,uint32(aL))
if cq!=cr{goto av
}
cs=4
ct=t+E
T=0
aw:cu=ct+cs+T
if uint32(cp)<=uint32(cu){goto ax
}
cv=T+4
cw= *_i32(a,uint32(T+(g+cs)))
cx= *_i32(a,uint32(cu))
if cw==cx{T=cv
goto aw
}
bg=int32(uint32(base.I32_ctz(cw^cx))>>3)+cv
q:cB=bg+E
goto aj
av:bg=int32(uint32(base.I32_ctz(cq^cr))>>3)
goto q
f:if uint32(V)<uint32(b){goto ay
}
cA=V
az:bg=cA-aL
goto q
r:if uint32(b-1)<=uint32(U){bf=ar
V=U
goto f
}
eE=int32(*_u16(a,uint32(ar)))
eF=int32(*_u16(a,uint32(U)))
if eE!=eF{bf=ar
V=U
goto f
}
cz=2
bf=ar+cz
V=U+cz
goto f
au:ar=g
U=aL
goto r
ax:cy=4
ar=g+T+cy
U=ct+T+cy
goto r
ay:eG=int32(*_u8(a,uint32(bf)))
eH=int32(*_u8(a,uint32(V)))
cA=V+base.B2i32(eG==eH)
goto az
g: *_i32(a,uint32(L))=I
*_u16(a,uint32(L)+4)=uint16(J)
dF=bv-3
if 65536<=uint32(dF){goto aA
}
aB: *_u16(a,uint32(L)+6)=uint16(dF)
dG=L+8
*_i32(a,uint32(l1)+4)=dG
aV=A+bv
fv= *_i32(a,uint32(l0)+220)
if fv!=0{goto aC
}
aD:if uint32(C)<uint32(aV){goto aE
}
bG=aV
bH=dG
bI=bx
bJ=bw
l=bG
dP=bH
af=bI
aY=bJ
aF:aZ=l-h
bK= *_i32(a,uint32(l0)+16)
if uint32(P)<uint32(aZ-bK){goto aG
}
dQ=bK
aH:fx= *_i32(a,uint32(l0)+24)
if fx!=0{goto aI
}
dR=dQ
aJ:if uint32(aZ-dR)<uint32(af){goto h
}
ay=aZ-af
if 4294967292<uint32(ay-f){goto h
}
fy= *_i32(a,uint32(l))
fz=base.B2i32(uint32(ay)<uint32(f))
if uint32(ay)<uint32(f){goto aK
}
dS=h
aL:bL=dS+ay
fA= *_i32(a,uint32(bL))
if fy!=fA{goto h
}
dT=4
B=l+dT
az=bL+dT
if uint32(ay)<uint32(f){goto aM
}
bM=b
aN:dU=B+(bM-az)
if uint32(dU)<uint32(b){goto aO
}
a0=b
aP:dV=a0-3
if uint32(B)<uint32(dV){goto aQ
}
aA=az
ah=B
aR:if uint32(a0-1)<=uint32(ah){bN=aA
ai=ah
goto s
}
fB=int32(*_u16(a,uint32(aA)))
fC=int32(*_u16(a,uint32(ah)))
if fB!=fC{bN=aA
ai=ah
goto s
}
d3=2
bN=aA+d3
ai=ah+d3
s:if uint32(ai)<uint32(a0){goto aS
}
d4=ai
aT:N=d4-B
t:if bM==N+az{goto aU
}
bQ=N
aV:if uint32(l)<=uint32(an){goto aW
}
am=dP
aX:ei=1
*_i32(a,uint32(am))=ei
fK=0
*_u16(a,uint32(am)+4)=uint16(fK)
ej=bQ+ei
if 65536<=uint32(ej){goto aY
}
aZ: *_u16(a,uint32(am)+6)=uint16(ej)
ek=am+8
*_i32(a,uint32(l1)+4)=ek
a2=l+bQ+4
if uint32(a2)<=uint32(C){bG=a2
bH=ek
bI=aY
bJ=af
l=bG
dP=bH
af=bI
aY=bJ
goto aF
}
aC=a2
aD=a2
aE=af
aF=aY
goto e
u:fs= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fs+J
ft= *_i32(a,uint32(l1)+4)
L=ft
goto g
al:switch D-4{case 0:goto a0
case 1:goto a1
default:}
eN=Fn14923(m,l0,d,b,c+12)
a=m.M
i=eN
goto a
ak:switch D-4{case 0:goto a2
case 1:goto a3
default:}
eK=Fn14920(m,l0,d,b,c+12)
a=m.M
i=eK
goto a
a3:eJ=Fn14919(m,l0,d,b,c+12)
a=m.M
i=eJ
goto a
a2:eI=Fn14918(m,l0,d,b,c+12)
a=m.M
i=eI
goto a
a1:eM=Fn14922(m,l0,d,b,c+12)
a=m.M
i=eM
goto a
a0:eL=Fn14921(m,l0,d,b,c+12)
a=m.M
i=eL
goto a
an:eP=Fn14925(m,l0,d,b,c+12)
a=m.M
i=eP
goto a
am:eO=Fn14924(m,l0,d,b,c+12)
a=m.M
i=eO
goto a
ao:aM=i
goto ap
aq:if uint32(u)<uint32(i){goto a4
}
bh=b9
a5:eS= *_i32(a,uint32(c)+12)
if uint32(u)<uint32(i){goto a6
}
bi=1
a7:if uint32(C)<=uint32(d){s=bh
H=aM
I=bi
goto i
}
cC=d+(0-h)-p
F=bh
v=0
w=aM
x=bi
a8:bj=d+v
j=bj+1
if x==0{goto a9
}
cD=v+ca
bk= *_i32(a,uint32(l0)+16)
if uint32(P)<uint32(cD-bk+1){goto ba
}
cE=bk
bb:eT= *_i32(a,uint32(l0)+24)
if eT!=0{goto bc
}
cF=cE
bd:if uint32(cD-cF+1)<uint32(p){z=F
q=w
r=x
goto c
}
if 4294967292<uint32(v+(d+(a9-g)-p)){z=F
q=w
r=x
goto c
}
eU= *_i32(a,uint32(j))
aN=v+cC
eV=base.B2i32(uint32(aN+1)<uint32(f))
if uint32(aN+1)<uint32(f){goto be
}
bl=h
bf:eW= *_i32(a,uint32(aN+bl+1))
if eU!=eW{z=F
q=w
r=x
goto c
}
cG=5
y=bj+cG
cH=bl+cC+v
as=cH+cG
if uint32(aN+1)<uint32(f){goto bg
}
bm=b
bh:cI=y+(bm-as)
if uint32(cI)<uint32(b){goto bi
}
aO=b
bj:cJ=aO-3
if uint32(y)<uint32(cJ){goto bk
}
at=as
X=y
bl:if uint32(aO-1)<=uint32(X){bn=at
Y=X
goto v
}
eX=int32(*_u16(a,uint32(at)))
eY=int32(*_u16(a,uint32(X)))
if eX!=eY{bn=at
Y=X
goto v
}
cR=2
bn=at+cR
Y=X+cR
v:if uint32(Y)<uint32(aO){goto bm
}
cS=Y
bn:G=cS-y
w:if bm==G+as{goto bo
}
bq=G
bp:if 4294967291<uint32(bq){z=F
q=w
r=x
goto c
}
c5=3
c6=bq+4
if c6*c5<=base.I32_clz(x)+w*c5-30{z=F
q=w
r=x
goto c
}
z=j
q=c6
r=1
c: *_i32(a,uint32(c)+8)=999999999
switch b7{case 0:goto bq
case 1:goto br
default:}
switch D-4{case 0:goto bs
case 1:goto bt
default:}
fd=Fn14926(m,l0,j,b,c+8)
a=m.M
k=fd
b:if uint32(k)<4{s=z
H=q
I=r
goto i
}
br= *_i32(a,uint32(c)+8)
c7=2
if base.I32_clz(br)+k<<(uint(c7)%32)-31<=base.I32_clz(r)+q<<(uint(c7)%32)-27{s=z
H=q
I=r
goto i
}
c8=v+1
c9=d+c8
if uint32(c9)<uint32(C){F=j
v=c8
w=k
x=br
goto a8
}
s=c9
H=k
I=br
i:if uint32(I)<4{goto bu
}
if uint32(s)<=uint32(e){aS=s
aT=H
goto j
}
da=s-(I+h)
aQ=da+3
fe=base.B2i32(uint32(aQ)<uint32(f))
if uint32(aQ)<uint32(f){goto bv
}
bs=h
bw:if uint32(aQ)<uint32(f){goto bx
}
bt=g
by:if uint32(bs+aQ)<=uint32(bt){aS=s
aT=H
goto j
}
av=s-1
aR=da+bs+2
bu=H
bz:ff=int32(*_u8(a,uint32(av)))
fg=int32(*_u8(a,uint32(aR)))
if ff!=fg{goto bA
}
db=1
dc=av-db
dd=bu+db
if uint32(e)<uint32(av){goto bB
}
bC:aS=dc+1
aT=dd
j:A=aS
bv=aT
bw=I-3
bx=p
bD:J=A-e
K= *_i32(a,uint32(l1)+12)
if uint32(A)<=uint32(an){goto bE
}
if uint32(e)<=uint32(an){goto bF
}
ae=e
by=K
bG:if uint32(A)<=uint32(ae){goto k
}
do=(A-ae)&7
if do==0{goto bH
}
bz=ae
bA=by
dp=do
bI:fh=int32(*_u8(a,uint32(bz)))
*_u8(a,uint32(bA))=uint8(fh)
bB=1
dq=bA+bB
dr=bz+bB
ds=dp-bB
if ds!=0{bz=dr
bA=dq
dp=ds
goto bI
}
dt=dr
du=dq
bJ:if 4294967288<uint32(ae-A){goto k
}
n=dt
o=du
bK:fi=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(o))=uint8(fi)
dv=1
fj=int32(*_u8(a,uint32(n+dv)))
*_u8(a,uint32(o+dv))=uint8(fj)
dw=2
fk=int32(*_u8(a,uint32(n+dw)))
*_u8(a,uint32(o+dw))=uint8(fk)
dx=3
fl=int32(*_u8(a,uint32(n+dx)))
*_u8(a,uint32(o+dx))=uint8(fl)
dy=4
fm=int32(*_u8(a,uint32(n+dy)))
*_u8(a,uint32(o+dy))=uint8(fm)
dz=5
fn=int32(*_u8(a,uint32(n+dz)))
*_u8(a,uint32(o+dz))=uint8(fn)
dA=6
fo=int32(*_u8(a,uint32(n+dA)))
*_u8(a,uint32(o+dA))=uint8(fo)
dB=7
fp=int32(*_u8(a,uint32(n+dB)))
*_u8(a,uint32(o+dB))=uint8(fp)
dC=8
dD=n+dC
if dD!=A{n=dD
o=o+dC
goto bK
}
k:fq= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=fq+J
bC= *_i32(a,uint32(l1)+4)
if uint32(J)<65536{L=bC
goto g
}
*_i32(a,uint32(l1)+36)=1
fr= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bC-fr)>>3
L=bC
goto g
a4:bh=d
goto a5
a6:bi=eS
goto a7
a9:z=F
q=w
r=0
goto c
ba:cE=v+(d+(a9-int32(int64(P)+int64(h))))
goto bb
bc:cF=bk
goto bd
be:bl=O
goto bf
bg:bm=a8
goto bh
bL:G=int32(uint32(base.I32_ctz(cK^cL))>>3)
goto w
bi:aO=cI
goto bj
bk:cK= *_i32(a,uint32(as))
cL= *_i32(a,uint32(y))
if cK!=cL{goto bL
}
eo=9
W=0
bM:cM=W+(bj+eo)
if uint32(cJ)<=uint32(cM){goto bN
}
cN=W+4
cO= *_i32(a,uint32(W+(cH+eo)))
cP= *_i32(a,uint32(cM))
if cO==cP{W=cN
goto bM
}
G=int32(uint32(base.I32_ctz(cP^cO))>>3)+cN
goto w
bN:cQ=4
at=as+W+cQ
X=y+W+cQ
goto bl
bm:eZ=int32(*_u8(a,uint32(bn)))
e0=int32(*_u8(a,uint32(Y)))
cS=Y+base.B2i32(eZ==e0)
goto bn
bo:aP=y+G
cT=b-3
if uint32(cT)<=uint32(aP){goto bO
}
cU= *_i32(a,uint32(g))
cV= *_i32(a,uint32(aP))
if cU!=cV{goto bP
}
cW=4
cX=y+G
Z=0
bQ:cY=cX+cW+Z
if uint32(cT)<=uint32(cY){goto bR
}
cZ=Z+4
c0= *_i32(a,uint32(Z+(g+cW)))
c1= *_i32(a,uint32(cY))
if c0==c1{Z=cZ
goto bQ
}
bp=int32(uint32(base.I32_ctz(c0^c1))>>3)+cZ
x:bq=bp+G
goto bp
bP:bp=int32(uint32(base.I32_ctz(cU^cV))>>3)
goto x
l:if uint32(ab)<uint32(b){goto bS
}
c4=ab
bT:bp=c4-aP
goto x
y:if uint32(b-1)<=uint32(aa){bo=au
ab=aa
goto l
}
e1=int32(*_u16(a,uint32(au)))
e2=int32(*_u16(a,uint32(aa)))
if e1!=e2{bo=au
ab=aa
goto l
}
c3=2
bo=au+c3
ab=aa+c3
goto l
bO:au=g
aa=aP
goto y
bR:c2=4
au=g+Z+c2
aa=cX+Z+c2
goto y
bS:e3=int32(*_u8(a,uint32(bo)))
e4=int32(*_u8(a,uint32(ab)))
c4=ab+base.B2i32(e3==e4)
goto bT
br:switch D-4{case 0:goto bU
case 1:goto bV
default:}
fa=Fn14923(m,l0,j,b,c+8)
a=m.M
k=fa
goto b
bq:switch D-4{case 0:goto bW
case 1:goto bX
default:}
e7=Fn14920(m,l0,j,b,c+8)
a=m.M
k=e7
goto b
bX:e6=Fn14919(m,l0,j,b,c+8)
a=m.M
k=e6
goto b
bW:e5=Fn14918(m,l0,j,b,c+8)
a=m.M
k=e5
goto b
bV:e9=Fn14922(m,l0,j,b,c+8)
a=m.M
k=e9
goto b
bU:e8=Fn14921(m,l0,j,b,c+8)
a=m.M
k=e8
goto b
bt:fc=Fn14925(m,l0,j,b,c+8)
a=m.M
k=fc
goto b
bs:fb=Fn14924(m,l0,j,b,c+8)
a=m.M
k=fb
goto b
bu:A=s
bv=H
bw=p
bx=ba
goto bD
bv:bs=O
goto bw
bx:bt=O+eu
goto by
bA:aS=av+1
aT=bu
goto j
bB:if uint32(bt)<uint32(aR){av=dc
aR=aR-1
bu=dd
goto bz
}
goto bC
bE:fO= *_i64(a,uint32(e))
fP= *_i64(a,uint32(e)+8)
*_i64(a,uint32(K)+8)=fP
*_i64(a,uint32(K))=fO
if uint32(J)<17{goto u
}
fQ= *_i64(a,uint32(e)+16)
aU= *_i32(a,uint32(l1)+12)
fR= *_i64(a,uint32(e)+24)
*_i64(a,uint32(aU)+24)=fR
*_i64(a,uint32(aU)+16)=fQ
if uint32(J)<33{goto u
}
aw=e+48
ac=aU+32
bY:de=16
df=aw-de
fS= *_i64(a,uint32(df))
fT= *_i64(a,uint32(df)+8)
*_i64(a,uint32(ac)+8)=fT
*_i64(a,uint32(ac))=fS
fU= *_i64(a,uint32(aw))
fV= *_i64(a,uint32(aw)+8)
*_i64(a,uint32(ac+24))=fV
*_i64(a,uint32(ac+de))=fU
dg=32
dh=ac+dg
if uint32(dh)<uint32(aU+J){aw=aw+dg
ac=dh
goto bY
}
goto k
bF:fW= *_i64(a,uint32(e))
fX= *_i64(a,uint32(e)+8)
*_i64(a,uint32(K)+8)=fX
*_i64(a,uint32(K))=fW
di=an-e
dj=K+di
if 17<=uint32(di){goto bZ
}
b0:ae=an
by=dj
goto bG
bZ:ax=e+32
ad=K+16
b1:dk=16
dl=ax-dk
fY= *_i64(a,uint32(dl))
fZ= *_i64(a,uint32(dl)+8)
*_i64(a,uint32(ad)+8)=fZ
*_i64(a,uint32(ad))=fY
f0= *_i64(a,uint32(ax))
f1= *_i64(a,uint32(ax)+8)
*_i64(a,uint32(ad+24))=f1
*_i64(a,uint32(ad+dk))=f0
dm=32
dn=ad+dm
if uint32(dn)<uint32(dj){ax=ax+dm
ad=dn
goto b1
}
goto b0
bH:dt=ae
du=by
goto bJ
aA: *_i32(a,uint32(l1)+36)=2
fu= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(L-fu)>>3
goto aB
aC:aW= *_i32(a,uint32(l0)+28)
dH=8
dI=aW+h
dJ=bZ-dI
if uint32(dH)<=uint32(dJ){goto b2
}
dK=dJ
b3:if uint32(dI)<=uint32(C){goto b4
}
bD=0
b5:if uint32(aW)<uint32(aW+bD){goto b6
}
b7: *_i32(a,uint32(l0)+220)=0
goto aD
b2:dK=dH
goto b3
b4:bD=dK
goto b5
b6:dL= *_i32(a,uint32(l0)+36)
er=base.I64_extend_i32_u(56-dL)
bS= *_i64(a,uint32(l0)+80)
dM=bD
aX=aW
b8:bE=aX+h
switch a4-5{case 0:goto b9
case 1:goto ca
default:}
fw= *_i32(a,uint32(bE))
bF=int32(uint32(fw*-1640531535^base.I32_wrap_i64(bS))>>(uint(24-dL)%32))
z: *_i32(a,uint32(l0+44+aX&7<<2))=bF
dN=1
dO=dM-dN
if dO!=0{dM=dO
aX=aX+dN
goto b8
}
goto b7
ca:f3= *_i64(a,uint32(bE))
bF=base.I32_wrap_i64(int64(uint64(f3*-3523014627193847808^bS)>>(uint(er)%64)))
goto z
b9:f2= *_i64(a,uint32(bE))
bF=base.I32_wrap_i64(int64(uint64(f2*-3523014627271114752^bS)>>(uint(er)%64)))
goto z
aE:aC=aV
aD=aV
aE=bw
aF=bx
goto e
cb:aC=l
aD=l
aE=aY
aF=af
goto e
h:goto cb
aG:dQ=aZ-P
goto aH
aI:dR=bK
goto aJ
aK:dS=O
goto aL
aM:bM=a8
goto aN
cc:N=int32(uint32(base.I32_ctz(dW^dX))>>3)
goto t
aO:a0=dU
goto aP
aQ:dW= *_i32(a,uint32(az))
dX= *_i32(a,uint32(B))
if dW!=dX{goto cc
}
ep=8
ag=0
cd:dY=ag+(l+ep)
if uint32(dV)<=uint32(dY){goto ce
}
dZ=ag+4
d0= *_i32(a,uint32(ag+(bL+ep)))
d1= *_i32(a,uint32(dY))
if d0==d1{ag=dZ
goto cd
}
N=int32(uint32(base.I32_ctz(d1^d0))>>3)+dZ
goto t
ce:d2=4
aA=az+ag+d2
ah=B+ag+d2
goto aR
aS:fD=int32(*_u8(a,uint32(bN)))
fE=int32(*_u8(a,uint32(ai)))
d4=ai+base.B2i32(fD==fE)
goto aT
aU:a1=B+N
d5=b-3
if uint32(d5)<=uint32(a1){goto cf
}
d6= *_i32(a,uint32(g))
d7= *_i32(a,uint32(a1))
if d6!=d7{goto cg
}
d8=4
d9=B+N
aj=0
ch:ea=d9+d8+aj
if uint32(d5)<=uint32(ea){goto ci
}
eb=aj+4
ec= *_i32(a,uint32(aj+(g+d8)))
ed= *_i32(a,uint32(ea))
if ec==ed{aj=eb
goto ch
}
bP=int32(uint32(base.I32_ctz(ec^ed))>>3)+eb
A:bQ=bP+N
goto aV
cg:bP=int32(uint32(base.I32_ctz(d6^d7))>>3)
goto A
m:if uint32(al)<uint32(b){goto cj
}
eg=al
ck:bP=eg-a1
goto A
B:if uint32(b-1)<=uint32(ak){bO=aB
al=ak
goto m
}
fF=int32(*_u16(a,uint32(aB)))
fG=int32(*_u16(a,uint32(ak)))
if fF!=fG{bO=aB
al=ak
goto m
}
ef=2
bO=aB+ef
al=ak+ef
goto m
cf:aB=g
ak=a1
goto B
ci:ee=4
aB=g+aj+ee
ak=d9+aj+ee
goto B
cj:fH=int32(*_u8(a,uint32(bO)))
fI=int32(*_u8(a,uint32(al)))
eg=al+base.B2i32(fH==fI)
goto ck
aW:f4= *_i64(a,uint32(l))
eh= *_i32(a,uint32(l1)+12)
f5= *_i64(a,uint32(l)+8)
*_i64(a,uint32(eh)+8)=f5
*_i64(a,uint32(eh))=f4
fJ= *_i32(a,uint32(l1)+4)
am=fJ
goto aX
aY: *_i32(a,uint32(l1)+36)=2
fL= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(am-fL)>>3
goto aZ
}
func Fn15404(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,N,c,O,w,x,i,P,j,Q,b,R,y,S,T,U int32
var z,k,V,W,X,Y,l,A,n,e,o,B,Z,C,aa,ab int32
var D,ac,p,q,r,s,E,ad,F,f,ae,G,af,H,ag,t int32
var ah,h,I,ai,u,aj,J,K,ak,L,al,v,am,an,ao,ap int32
var aq,ar,g int32
d=0
N=m.G0
c=N-16
m.G0=c
if l2==d{g=d
goto d
}
if l1!=0{goto j
}
if l0!=0{j=l0
goto h
}
w= *_i32(a,uint32(l2)+20)
if w!=0{i=w
goto g
}
x= *_i32(a,uint32(l2)+12)
if x!=0{i=x
goto g
}
j=0
h:Q= *_i32(a,uint32(l2)+8)
b=Fn15375(m,j,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b==0{g=d
goto d
}
*_i32(a,uint32(b)+20)=l1
if l1==0{goto i
}
y= *_i32(a,uint32(l2)+36)
if y==0{goto i
}
S= *_i32(a,uint32(y)+12)
T=Fn15405(m,l1,S,c+12)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T<0{goto b
}
z= *_i32(a,uint32(l2)+36)
k= *_i32(a,uint32(c)+12)
if k==0{goto k
}
p= *_i32(a,uint32(k)+8)
q= *_i32(a,uint32(z)+8)
if p==q{goto l
}
if p==0{goto m
}
if q==0{goto n
}
r=p
s=q
o:E=int32(*_u8(a,uint32(r)))
ad=int32(*_u8(a,uint32(s)))
if E!=ad{goto p
}
F=1
if E!=0{r=r+F
s=s+F
goto o
}
f=1
e:if f!=0{goto q
}
ae= *_i32(a,uint32(l2)+36)
G=Fn15406(m,l1,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+36)=G
if G==0{goto b
}
f:H= *_i32(a,uint32(l2)+12)
if H!=0{goto r
}
s:if l1==0{goto c
}
aj= *_i32(a,uint32(l1)+32)
if aj==0{goto c
}
J= *_i32(a,uint32(l2)+32)
if J==0{goto c
}
K= *_i32(a,uint32(l2)+20)
if K==0{goto c
}
ak= *_i32(a,uint32(l2)+12)
if ak==0{goto c
}
L=Fn15507(m,J,K,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if L<0{goto b
}
if L==0{goto c
}
v=Fn15408(m,l2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if v==0{goto b
}
an=Fn15502(m,b,v)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[ap].(func(*base.Module,int32))(m,v)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if an<0{goto b
}
c:g=b
d:m.G0=c+16
return g
g:P= *_i32(a,uint32(i)+32)
j=P
goto h
j:O= *_i32(a,uint32(l1)+4)
if O!=1{g=d
goto d
}
i=l1
goto g
a:return 0
b:Fn15363(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
g=d
goto d
i: *_i32(a,uint32(b)+36)=0
goto f
k:V= *_i32(a,uint32(l2)+20)
W= *_i32(a,uint32(z)+12)
X=Fn15405(m,V,W,c+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X<0{goto b
}
l= *_i32(a,uint32(c)+12)
if l==0{goto f
}
n=0
o=l1
A=n
e=o
t:B= *_i32(a,uint32(e)+20)
if B!=0{n=e
o=B
A=n
e=o
goto t
}
Z= *_i32(a,uint32(l1)+32)
if e==Z{goto u
}
C=e
v:aa= *_i32(a,uint32(l)+8)
ab= *_i32(a,uint32(l)+12)
D=Fn15353(m,C,aa,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+36)=D
if D!=0{goto f
}
goto b
u:C=A
goto v
l:f=1
goto e
m:f=0
goto e
n:f=0
goto e
p:f=0
goto e
q: *_i32(a,uint32(b)+36)=k
goto f
r:ag= *_i32(a,uint32(b)+32)
t=Fn15407(m,H,ag,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+12)=t
if t==0{goto b
}
*_i32(a,uint32(b)+16)=0
h=t
w:I= *_i32(a,uint32(h)+24)
if I==0{goto x
}
u=I
y:if u!=0{h=u
goto w
}
goto s
x: *_i32(a,uint32(b)+16)=h
ai= *_i32(a,uint32(h)+24)
u=ai
goto y
}
func Fn15407(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,c,d,j,f,w,D,b,k,E,F,G,H,n,s int32
var x,y,o,z,A,I,e,p,q,B,C,l,g,t,u,J int32
var K,v,L,r int32
_=G
h=0
if l0==h{goto h
}
i=l0
c=h
d=h
j=h
f=h
i:w= *_i32(a,uint32(i)+24)
D= *_i32(a,uint32(i)+4)
if D==14{goto j
}
A=Fn15409(m,i,l1,l2,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if A==0{goto k
}
e=A
p=c
q=j
d:if d==0{goto l
}
if e==f{l=p
g=d
t=q
u=f
goto e
}
*_i32(a,uint32(f)+24)=e
B=d
C=f
m: *_i32(a,uint32(e)+28)=C
l=p
g=B
t=q
u=e
e:if w!=0{i=w
c=l
d=g
j=t
f=u
goto i
}
if l1==0{r=g
goto b
}
if l==0{r=g
goto b
}
*_i32(a,uint32(l1)+44)=l
return g
h:return 0
b:return r
c:v=0
if j==v{r=v
goto b
}
L= *_i32(a,uint32(l1)+44)
*_i64(a,uint32(L)+24)=0
r=v
goto b
k:Fn15364(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if c==0{goto c
}
Fn15358(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
j:if l1==0{l=c
g=d
t=j
u=f
goto e
}
b= *_i32(a,uint32(l1)+44)
if b|c==0{goto n
}
n= *_i32(a,uint32(b)+28)
if n==0{goto o
}
y= *_i32(a,uint32(b)+24)
*_i32(a,uint32(n)+24)=y
o=y
f:if o==0{goto p
}
*_i32(a,uint32(o)+28)=n
g: *_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=l2
e=b
p=c
q=1
goto d
n:k=Fn15410(m,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if k==0{goto q
}
G=Fn15390(m,k,l1)
a=m.M
H=m.ExcPending
if H==0{*_i32(a,uint32(k)+20)=l2
e=k
p=k
q=j
goto d
}
a:return 0
q:Fn15364(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
o:s= *_i32(a,uint32(b)+24)
x= *_i32(a,uint32(b)+20)
if x==0{o=s
goto f
}
*_i32(a,uint32(x)+12)=s
o=s
goto f
p:z= *_i32(a,uint32(b)+20)
if z==0{goto g
}
*_i32(a,uint32(z)+16)=n
goto g
l:B=e
C=0
goto m
}
func Fn15409(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,aj,ak,al,d,am,an,ao,ap,aq,ar,as,at,au,av,b int32
var aw,i,h,J,ax,ay,az,aA,t,aB,e,K,L,N,aC,aD int32
var u,O,P,aE,aF,l,Q,aG,aH,aI,R,aJ,aK,aL,aM,v int32
var w,S,aN,aO,aP,aQ,aR,aS,aT,x,T,U,aU,V,n,o int32
var y,j,aV,z,W,aW,p,X,aX,A,aY,B,Y,Z,aa,aZ int32
var ab,ac,ad,a0,C,a1,D,E,ae,a2,f,k,q,r,a3,af int32
var F,G,ag,a4,ah,H,I,ai,a5,a6,a7,a8,a9,ba,c int32
var g int64
s=0
aj=m.G0
ak=m.G4
if aj-ak<65536{goto q
}
al=m.G0
d=al-16
m.G0=d
if l0==0{c=s
goto c
}
am= *_i32(a,uint32(l0)+4)
switch am-1{case 0,2,3,4,6,7,10,18,19:goto r
case 1:goto s
default:c=s
case 8,12:goto t
case 13:goto u
case 17:goto v
}
c:m.G0=d+16
return c
q:base.Wasm_trap_unreachable()
for{}
r:av= *(*int32)(unsafe.Add(a,_consts[60]))
b=m.T0[av].(func(*base.Module,int32)int32)(m,60)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if b==0{c=s
goto c
}
g=0
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+16)=g
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
*_i32(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+20)=l2
i= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=i
h= *_i32(a,uint32(l0)+8)
if h==24056016{goto w
}
if h==24056021{goto x
}
if h==24056031{goto y
}
if h==0{e=i
goto d
}
if l1==0{goto i
}
J= *_i32(a,uint32(l1)+80)
if J==0{goto i
}
ax=Fn15102(m,J,h,-1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
t=ax
z: *_i32(a,uint32(b)+8)=t
if t==0{goto b
}
aB= *_i32(a,uint32(l0)+4)
e=aB
d:if e!=1{goto A
}
aD=int32(*_u16(a,uint32(l0)+56))
*_u16(a,uint32(b)+56)=uint16(aD)
g:if l3==0{goto e
}
u= *_i32(a,uint32(l0)+4)
switch u-1{case 0,18:goto B
default:l=u
}
j:if l!=1{A=l
goto k
}
Q= *_i32(a,uint32(l0)+36)
if Q!=0{goto C
}
D:U= *_i32(a,uint32(l0)+44)
if U==0{goto l
}
aU= *_i32(a,uint32(b)+4)
if aU!=1{goto h
}
V=0
n=V
o=V
y=U
E:j=Fn15404(m,0,b,y)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if j==0{goto F
}
if o!=0{goto G
}
p=j
H:X= *_i32(a,uint32(y)+24)
if X!=0{n=p
o=j
y=X
goto E
}
*_i32(a,uint32(b)+44)=p
if p==0{goto b
}
aX= *_i32(a,uint32(l0)+4)
A=aX
k:if A!=5{goto l
}
if l1!=0{goto I
}
J:B= *_i32(a,uint32(b)+8)
if l1==0{goto f
}
Y= *_i32(a,uint32(l1)+44)
if Y==0{goto m
}
Z= *_i32(a,uint32(Y)+48)
if Z==0{goto m
}
aa=Fn15177(m,Z,B)
a=m.M
if aa!=0{C=aa
goto n
}
m:aZ= *_i32(a,uint32(l1)+40)
if aZ==1{goto f
}
ab= *_i32(a,uint32(l1)+48)
if ab==0{goto f
}
ac= *_i32(a,uint32(ab)+48)
if ac==0{goto f
}
ad=Fn15177(m,ac,B)
a=m.M
if ad!=0{C=ad
goto n
}
f:a0=Fn15111(m,B)
a=m.M
C=a0
n:D=C
K: *_i32(a,uint32(b)+16)=D
*_i32(a,uint32(b)+12)=D
e:a6= *(*int32)(unsafe.Add(a,_consts[61]))
if a6==0{goto o
}
a7= *(*int32)(unsafe.Add(a,_consts[62]))
if a7==0{goto o
}
a8= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[a8].(func(*base.Module,int32))(m,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
o:c=b
goto c
t:at=Fn15411(m,l0,l3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=at
goto c
u:ar=Fn15410(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=ar
goto c
v:ap=Fn15403(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=ap
goto c
s:an=Fn15404(m,l1,l2,l0)
a=m.M
ao=m.ExcPending
if ao==0{c=an
goto c
}
a:return 0
b:Fn15359(m,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c=0
goto c
w: *_i32(a,uint32(b)+8)=24056016
e=i
goto d
x: *_i32(a,uint32(b)+8)=24056021
e=i
goto d
y: *_i32(a,uint32(b)+8)=24056031
e=i
goto d
i:az=Fn15578(m,h)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
t=az
goto z
A:K= *_i32(a,uint32(l0)+40)
if K==0{goto g
}
if int32(1)<<(uint(e)%32)&1572896!=0{goto L
}
L=0
M:if L!=0{goto g
}
N=Fn15578(m,K)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+40)=N
if N!=0{goto g
}
goto b
L:L=base.B2i32(uint32(e)<=20)
goto M
h: *_i32(a,uint32(b)+44)=0
goto b
B:O= *_i32(a,uint32(l0)+48)
if O==0{l=u
goto j
}
P=Fn15403(m,O)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+48)=P
if P==0{goto b
}
aF= *_i32(a,uint32(l0)+4)
l=aF
goto j
l:if l3==2{goto e
}
E= *_i32(a,uint32(l0)+12)
if E==0{goto e
}
ae=Fn15409(m,E,l1,b,2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if ae==0{goto b
}
f=ae
k=b
q=E
N:r= *_i32(a,uint32(k)+16)
if f!=r{goto O
}
P:a3= *_i32(a,uint32(q)+4)
if a3!=5{goto Q
}
R:F=k
G=q
S:ag= *_i32(a,uint32(G)+24)
if ag!=0{goto T
}
a4= *_i32(a,uint32(F)+20)
ah= *_i32(a,uint32(G)+20)
if ah!=l0{F=a4
G=ah
goto S
}
goto e
C: *_i32(a,uint32(d)+12)=0
aG= *_i32(a,uint32(Q)+12)
aH=Fn15405(m,b,aG,d+12)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH<0{goto b
}
R= *_i32(a,uint32(d)+12)
if R==0{goto U
}
*_i32(a,uint32(b)+36)=R
V:T= *_i32(a,uint32(l0)+4)
if T!=1{A=T
goto k
}
goto D
U:aJ= *_i32(a,uint32(l0)+36)
aK= *_i32(a,uint32(aJ)+12)
aL=Fn15405(m,l0,aK,d+12)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<0{goto b
}
v= *_i32(a,uint32(d)+12)
if v!=0{goto W
}
aR= *_i32(a,uint32(l0)+36)
aS=Fn15406(m,b,aR)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
x=aS
X: *_i32(a,uint32(b)+36)=x
if x==0{goto b
}
goto V
W:w=b
Y:S= *_i32(a,uint32(w)+20)
if S!=0{w=S
goto Y
}
aN= *_i32(a,uint32(v)+8)
aO= *_i32(a,uint32(v)+12)
aP=Fn15353(m,w,aN,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
x=aP
goto X
F:if n==0{goto h
}
z=n
Z:W= *_i32(a,uint32(z)+24)
Fn15363(m,z)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if W!=0{z=W
goto Z
}
goto h
G: *_i32(a,uint32(j)+28)=o
*_i32(a,uint32(o)+24)=j
p=n
goto H
aa:a1= *_i32(a,uint32(l0)+12)
D=a1
goto K
I:aY= *_i32(a,uint32(l0)+32)
if aY==l1{goto aa
}
goto J
O:if r==0{goto ab
}
*_i32(a,uint32(r)+24)=f
*_i32(a,uint32(f)+28)=r
ac: *_i32(a,uint32(k)+16)=f
goto P
ab: *_i32(a,uint32(k)+12)=f
goto ac
p:ai=Fn15409(m,H,l1,I,2)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if ai!=0{f=ai
k=I
q=H
goto N
}
goto b
Q:af= *_i32(a,uint32(q)+12)
if af!=0{H=af
I=f
goto p
}
goto R
T:H=ag
I=F
goto p
}
func Fn15410(m*base.Module,l0 int32)int32{a:=m.M
var a4,a5,a6,b,a7,T,U,a8,V,W,a9,X,Y,ba,Z,aa int32
var bb,ab,ac,bc,ad,ae,q,c,bd,be,k,n,g,af,ag,ah int32
var ai,aj,ak,r,al,am,s,an,ao,t,ap,aq,ar,as,u,v int32
var w,x,at,au,y,av,aw,ax,d,ay,z,az,bf,bg,bh,bi int32
var bj,bk,aA,A,B,aB,bl,h,l,o,i,aC,aD,aE,aF,aG int32
var aH,C,aI,aJ,D,aK,aL,E,aM,aN,aO,aP,F,G,H,I int32
var aQ,aR,J,aS,aT,aU,e,aV,K,aW,bm,bn,bo,bp,bq,br int32
var aX,L,N,aY,bs,j,bt,bu,bv,O,aZ,bw,P,bx,by,Q int32
var a0,bz,R,p,a1,S,a2,bA,f,a3,bB int32
if l0==0{goto p
}
a4= *_i32(a,uint32(l0)+8)
a5= *_i32(a,uint32(l0)+52)
a6= *_i32(a,uint32(l0)+56)
b=Fn15357(m,0,a4,a5,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if b!=0{goto q
}
r:return 0
p:return 0
a:return 0
q:T= *_i32(a,uint32(l0)+48)
if T!=0{goto s
}
t:V= *_i32(a,uint32(l0)+36)
if V!=0{goto u
}
v:X= *_i32(a,uint32(l0)+40)
if X!=0{goto w
}
x:Z= *_i32(a,uint32(l0)+44)
if Z!=0{goto y
}
z:ab= *_i32(a,uint32(l0)+60)
if ab!=0{goto A
}
B:ad= *_i32(a,uint32(l0)+12)
if ad==0{goto C
}
ae=ad
q=0
D:c=ae
E:bd= *_i32(a,uint32(c)+4)
switch bd-8{case 0:goto F
default:case 7:goto G
case 8:goto H
case 9:goto I
}
e:a1= *_i32(a,uint32(c)+24)
if a1!=0{c=a1
goto E
}
return b
b:Fn15358(m,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto r
s:U=Fn15115(m,T)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(b)+48)=U
if U==0{goto b
}
goto t
u:W=Fn15183(m,V,10360,10359)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(b)+36)=W
if W==0{goto b
}
goto v
w:Y=Fn15183(m,X,10356,10355)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+40)=Y
if Y==0{goto b
}
goto x
y:aa=Fn15183(m,Z,10358,10357)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(b)+44)=aa
if aa==0{goto b
}
goto z
A:ac=Fn15115(m,ab)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+60)=ac
if ac==0{goto b
}
goto B
C:return b
J:return b
k:if q==0{goto K
}
*_i32(a,uint32(q)+24)=f
L: *_i32(a,uint32(f)+24)=0
*_i32(a,uint32(f)+20)=b
*_i32(a,uint32(f)+28)=q
*_i32(a,uint32(b)+16)=f
a3= *_i32(a,uint32(c)+24)
if a3!=0{ae=a3
q=f
goto D
}
goto J
F:S=0
a2=Fn15409(m,c,S,S,S)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if a2==0{goto b
}
f=a2
goto k
f:if p!=0{f=p
goto k
}
goto e
G:bx= *_i32(a,uint32(c)+8)
by= *_i32(a,uint32(c)+48)
Q=0
if b==Q{R=Q
goto l
}
a0= *_i32(a,uint32(b)+40)
if a0==0{R=Q
goto l
}
bz=Fn15179(m,a0,bx,by)
a=m.M
R=bz
l:p=R
goto f
H:bt= *_i32(a,uint32(c)+60)
bu= *_i32(a,uint32(c)+8)
bv= *_i32(a,uint32(c)+56)
O=0
if b==O{P=O
goto m
}
aZ= *_i32(a,uint32(b)+44)
if aZ==0{P=O
goto m
}
bw=Fn15178(m,aZ,bu,bv,bt)
a=m.M
P=bw
m:p=P
goto f
I:be= *_i32(a,uint32(c)+48)
switch be-1{case 0,1,2:goto M
case 3,4:default:goto e
}
l= *_i32(a,uint32(b)+60)
if l==0{goto e
}
o= *_i32(a,uint32(c)+8)
i=0
if l==i{j=i
goto c
}
if o==0{j=i
goto c
}
aC= *_i32(a,uint32(l)+4)
if aC==0{j=i
goto c
}
aD= *_i32(a,uint32(l)+16)
aE=base.I32_rotl(aD,int32(15))
aF=aD^15104
aG=int32(*_u8(a,uint32(o)))
if aG!=0{goto N
}
E=aF
aM=aE
O:aN= *_i32(a,uint32(l))
aO=E*81
aP=7
F=5
G=base.I32_rotl(aO+base.I32_rotl(aM+E*9,aP)*F,aP)*F
H=G^aO+base.I32_rotl(G,int32(14))
I=H^G+base.I32_rotl(H,int32(26))
aQ=I^H+base.I32_rotl(I,F)
aR=aQ^I+base.I32_rotl(aQ,int32(24))
J=aC-1
aS=aR&J
aT=aN+aS*20
aU= *_i32(a,uint32(aT))
if aU==0{j=i
goto c
}
e=aT
aV=aU
K=0
P:if aV!=aR|-2147483648{goto g
}
aW= *_i32(a,uint32(e)+4)
bm= *_i32(a,uint32(l)+12)
if bm==0{goto h
}
if o!=aW{goto h
}
bn= *_i32(a,uint32(e)+8)
if bn!=0{goto h
}
bo= *_i32(a,uint32(e)+12)
if bo==0{goto n
}
h:bp=Fn37990(m,aW,o)
a=m.M
if bp!=0{goto g
}
bq= *_i32(a,uint32(e)+8)
if bq!=0{goto g
}
br= *_i32(a,uint32(e)+12)
if br==0{goto n
}
g:aX=K+(aS+1)
if aX&J!=0{goto Q
}
L=aN
R:N= *_i32(a,uint32(L))
if N==0{j=i
goto c
}
aY=K+1
if uint32(aY)<=uint32((aX-N)&J){e=L
aV=N
K=aY
goto P
}
j=i
c:p=j
goto f
M:k= *_i32(a,uint32(b)+48)
if k==0{goto e
}
n= *_i32(a,uint32(c)+8)
g=0
if k==g{h=g
goto d
}
if n==0{h=g
goto d
}
af= *_i32(a,uint32(k)+4)
if af==0{h=g
goto d
}
ag= *_i32(a,uint32(k)+16)
ah=base.I32_rotl(ag,int32(15))
ai=ag^15104
aj=int32(*_u8(a,uint32(n)))
if aj!=0{goto S
}
t=ai
ap=ah
T:aq= *_i32(a,uint32(k))
ar=t*81
as=7
u=5
v=base.I32_rotl(ar+base.I32_rotl(ap+t*9,as)*u,as)*u
w=v^ar+base.I32_rotl(v,int32(14))
x=w^v+base.I32_rotl(w,int32(26))
at=x^w+base.I32_rotl(x,u)
au=at^x+base.I32_rotl(at,int32(24))
y=af-1
av=au&y
aw=aq+av*20
ax= *_i32(a,uint32(aw))
if ax==0{h=g
goto d
}
d=aw
ay=ax
z=0
U:if ay!=au|-2147483648{goto i
}
az= *_i32(a,uint32(d)+4)
bf= *_i32(a,uint32(k)+12)
if bf==0{goto j
}
if n!=az{goto j
}
bg= *_i32(a,uint32(d)+8)
if bg!=0{goto j
}
bh= *_i32(a,uint32(d)+12)
if bh==0{goto o
}
j:bi=Fn37990(m,az,n)
a=m.M
if bi!=0{goto i
}
bj= *_i32(a,uint32(d)+8)
if bj!=0{goto i
}
bk= *_i32(a,uint32(d)+12)
if bk==0{goto o
}
i:aA=z+(av+1)
if aA&y!=0{goto V
}
A=aq
W:B= *_i32(a,uint32(A))
if B==0{h=g
goto d
}
aB=z+1
if uint32(aB)<=uint32((aA-B)&y){d=A
ay=B
z=aB
goto U
}
h=g
d:p=h
goto f
S:ak=aj
r=n+1
al=ai
am=ah
X:s=(al+ak&255)*9
an=base.I32_rotl(s+am,int32(7))*5
ao=int32(*_u8(a,uint32(r)))
if ao!=0{ak=ao
r=r+1
al=s
am=an
goto X
}
t=s
ap=an
goto T
Y:bl= *_i32(a,uint32(d)+16)
h=bl
goto d
o:goto Y
V:A=d+20
goto W
N:aH=aG
C=o+1
aI=aF
aJ=aE
Z:D=(aI+aH&255)*9
aK=base.I32_rotl(D+aJ,int32(7))*5
aL=int32(*_u8(a,uint32(C)))
if aL!=0{aH=aL
C=C+1
aI=D
aJ=aK
goto Z
}
E=D
aM=aK
goto O
aa:bs= *_i32(a,uint32(e)+16)
j=bs
goto c
n:goto aa
Q:L=e+20
goto R
K: *_i32(a,uint32(b)+12)=f
goto L
}
func Fn15411(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,h,z,b,A,i,j,B,C,D,E,F,G,H int32
var I,k,J,l,K,n,o,L,p,q,N,O,r,e,P,Q int32
var R,s,t,S,u,f,T,d,v,U,g,V,c,W int32
var X int64
_=Q
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
m.G0=y-32
if l0!=0{goto g
}
h:c=0
c:W=m.G0
m.G0=W+32
return c
f:base.Wasm_trap_unreachable()
for{}
g:h= *_i32(a,uint32(l0)+56)
z= *(*int32)(unsafe.Add(a,_consts[60]))
b=m.T0[z].(func(*base.Module,int32)int32)(m,96)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if b==0{goto d
}
base.MemoryFill(m,b,int32(0),int32(96))
*_i32(a,uint32(b)+4)=9
if h!=0{goto i
}
i=9433393
j:j=Fn15578(m,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+56)=j
if j==0{goto k
}
*_i64(a,uint32(b)+36)= -1
*_i64(a,uint32(b)+88)=137438953472
*_i32(a,uint32(b)+76)=1
*_i32(a,uint32(b)+32)=b
E= *(*int32)(unsafe.Add(a,_consts[61]))
if E==0{goto e
}
F= *(*int32)(unsafe.Add(a,_consts[62]))
if F==0{goto e
}
G= *(*int32)(unsafe.Add(a,_consts[62]))
m.T0[G].(func(*base.Module,int32))(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e:I= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=I
k= *_i32(a,uint32(l0)+8)
if k!=0{goto l
}
m:n= *_i32(a,uint32(l0)+60)
if n!=0{goto n
}
o:p= *_i32(a,uint32(l0)+72)
if p!=0{goto p
}
q:O= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(b)+76)=O
X= *_i64(a,uint32(l0)+36)
*_i64(a,uint32(b)+36)=X
if l1==0{goto r
}
*_i64(a,uint32(b)+12)=0
r= *_i32(a,uint32(l0)+44)
if r!=0{goto s
}
t:s= *_i32(a,uint32(l0)+52)
if s!=0{goto u
}
v:u= *_i32(a,uint32(l0)+12)
if u==0{goto w
}
f=Fn15407(m,u,b,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+12)=f
if f==0{goto b
}
*_i32(a,uint32(b)+16)=0
d=f
x:v= *_i32(a,uint32(d)+24)
if v!=0{goto y
}
*_i32(a,uint32(b)+16)=d
U= *_i32(a,uint32(d)+24)
g=U
z:if g!=0{d=g
goto x
}
c=b
goto c
d:goto h
a:return 0
i:i=h
goto j
k:C= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[C].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=0
goto c
b:Fn15366(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto d
l:J= *(*int32)(unsafe.Add(a,_consts[63]))
l=m.T0[J].(func(*base.Module,int32)int32)(m,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+8)=l
if l==0{goto b
}
goto m
n:o=Fn15578(m,n)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+60)=o
if o==0{goto b
}
goto o
p:q=Fn15578(m,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+72)=q
if q==0{goto b
}
goto q
r:c=b
goto c
s:e=Fn15410(m,r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+44)=e
if e==0{goto b
}
Q=Fn15390(m,e,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto t
u:t=Fn15403(m,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+52)=t
if t==0{goto b
}
goto v
w:c=b
goto c
y:g=v
goto z
}
func Fn15946(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var cy,cz,cA,g,cB,aa,r,b,k,aT,aU,J,cC,cD,cE,cF int32
var ab,K,ac,aV,cG,aW,aX,cH,aY,aZ,a0,L,s,a1,cI,a2 int32
var ad,cJ,cK,a3,a4,cL,cM,a5,a6,cN,cO,a7,a8,cP,a9,cQ int32
var h,ba,bb,cR,cS,ae,bc,cT,bd,be,n,cU,af,A,cV,cW int32
var cX,cY,cZ,c0,c1,e,f,N,ag,c2,ah,bf,c3,ai,bg,bh int32
var c4,c5,bi,aj,bj,ak,c6,c7,bk,B,c8,bl,al,am,C,O int32
var an,c9,ao,da,bm,db,dc,bn,bo,dd,P,de,o,D,ap,aq int32
var bp,ar,df,dg,bq,Q,dh,di,dj,dk,dl,dm,dn,as,E,br int32
var at,t,do,bs,dp,dq,dr,au,bt,av,u,ds,bu,dt,du,dv int32
var c,F,dw,bv,bw,aw,v,dx,dy,ax,R,ay,bx,dz,by,bz int32
var dA,bA,bB,bC,S,w,bD,dB,bE,az,dC,dD,bF,bG,dE,dF int32
var bH,bI,dG,dH,bJ,bK,dI,bL,bM,dJ,dK,dL,dM,aA,p,bN int32
var aB,dN,bO,bP,T,dO,dP,bQ,dQ,dR,bR,q,G,aC,bS,dS int32
var bT,bU,dT,bV,bW,dU,U,dV,bX,dW,bY,bZ,dX,b0,H,b1 int32
var dY,b2,aD,dZ,d0,aE,d1,d2,aF,b3,V,d3,i,j,b4,aG int32
var b5,W,x,b6,aH,y,X,aI,Y,b7,d4,aJ,I,d5,aK,b8 int32
var d6,b9,d7,aL,d8,ca,cb,d9,ea,eb,ec,cc,ed,ee,ef,cd int32
var ce,eg,eh,aM,aN,cf,ei,ej,cg,ek,ch,el,Z,em,ci,en int32
var eo,ep,eq,cj,ck,l,er,es,cl,aO,cm,et,cn,co,eu,aP int32
var aQ,z,cp,ev,cq,aR,ew,ex,cr,cs,ey,ez,ct,cu,eA,eB int32
var cv,cw,eC,cx,aS,d int32
_=c2
cy=m.G0
cz=m.G4
if cy-cz<65536{goto w
}
cA=m.G0
g=cA-16
m.G0=g
cB= *_i32(a,uint32(l2))
if l4!=0{goto x
}
y:aa= *_i32(a,uint32(l3)+4)
if 0<aa{goto z
}
b5=aa
A:W=0
if l4==W{d=W
goto c
}
if b5==0{d=W
goto c
}
x= *_i32(a,uint32(l4)+4)
if x<=0{d=W
goto c
}
b6=0
aH=b6-x
y=x
X=b6
aI=x<<2
B:Y=y-1
b7= *_i32(a,uint32(l3)+4)
if b7<=0{goto g
}
d4= *_i32(a,uint32(l4))
aJ= *_i32(a,uint32(d4+Y<<2))
I= *_i32(a,uint32(aJ)+8)
d5= *_i32(a,uint32(l3))
aK=d5
b8=b7
C:d6= *_i32(a,uint32(aK))
b9= *_i32(a,uint32(d6)+12)
d7= *_i32(a,uint32(b9)+8)
if I!=d7{goto j
}
aL= *_i32(a,uint32(aJ)+12)
d8= *_i32(a,uint32(b9)+56)
if aL!=d8{goto j
}
ca= *_i32(a,uint32(aJ)+4)
if aL==0{goto D
}
d9=Fn15578(m,8391101)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
eb=Fn15592(m,d9,aL)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
cc=Fn15592(m,eb,8390771)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if I==0{ce=cc
goto k
}
ee=Fn15592(m,cc,I)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
aM=ee
E:aN=aM
cf=aM
F: *_i32(a,uint32(g)+12)=0
Fn15903(m,g+12,l0,ca)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej= *_i32(a,uint32(g)+12)
cg=Fn15592(m,ej,8718895)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
*_i32(a,uint32(g)+12)=cg
ch=Fn15592(m,cg,9822789)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
*_i32(a,uint32(g)+12)=ch
Z=0
Fn15894(m,l0,1,3086,ca,Z,ch,cf,Z,Z,Z)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
ci= *_i32(a,uint32(g)+12)
if ci!=0{goto G
}
H:if aN!=0{goto I
}
J:cj= -1
ck= *_i32(a,uint32(l4))
if ck==0{d=cj
goto c
}
l= *_i32(a,uint32(l4)+4)
if l<y{d=cj
goto c
}
if l==1{goto K
}
if l!=y{goto L
}
*_i32(a,uint32(l4)+4)=Y
g:aS=1
if aS<y{aH=aH+aS
y=Y
X=X+aS
aI=aI-4
goto B
}
d=0
c:m.G0=g+16
return d
w:base.Wasm_trap_unreachable()
for{}
x: *_i32(a,uint32(l4)+4)=0
goto y
z:r=aa
b=0
k=base.B2i32(cB!=0)
M:aT= *_i32(a,uint32(l3))
aU=b<<2
J= *_i32(a,uint32(aT+aU))
cC= *_i32(a,uint32(J))
switch cC-2000{case 0:goto N
case 1:goto O
default:i=b
j=k
}
d:b4=i+1
aG= *_i32(a,uint32(l3)+4)
if b4<aG{r=aG
b=b4
k=j
goto M
}
b5=aG
goto A
h:b0=b-1
H= *_i32(a,uint32(l4)+8)
b1= *_i32(a,uint32(l4)+4)
if b1<H{goto P
}
if H<=0{goto Q
}
if 536870911<uint32(H){goto l
}
b2=1
aD=int32(uint32(H+b2)>>(uint(b2)%32))+H
R:dZ= *_i32(a,uint32(l4))
d0= *(*int32)(unsafe.Add(a,_consts[64]))
aE=m.T0[d0].(func(*base.Module,int32,int32)int32)(m,dZ,aD<<2)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if aE==0{goto l
}
*_i32(a,uint32(l4)+8)=aD
*_i32(a,uint32(l4))=aE
d2= *_i32(a,uint32(l4)+4)
aF=d2
b3=aE
S: *_i32(a,uint32(l4)+4)=aF+1
*_i32(a,uint32(b3+aF<<2))=J
i=b0
j=k
goto d
b:F= *_i32(a,uint32(h)+56)
if F==0{goto T
}
bv= *_i32(a,uint32(l3))
bw= *_i32(a,uint32(F)+4)
if bw!=0{goto U
}
aw=bv
V:if aw==0{goto W
}
v= *_i32(a,uint32(l3)+4)
if v<=b{d= -1
goto c
}
if v==1{goto X
}
ax=v-1
if ax==b{goto Y
}
if ax<=b{goto m
}
R=(v+(b^ -1))&3
if R!=0{goto Z
}
bB=b
aa:if uint32(v-b-2)<3{goto m
}
bC=2
S=R<<(uint(bC)%32)
w=b<<(uint(bC)%32)
bD=bB^ -1+v
ab:dB= *_i32(a,uint32(l3))
bE=dB+S+w
az=4
dC= *_i32(a,uint32(bE+az))
*_i32(a,uint32(bE))=dC
dD= *_i32(a,uint32(l3))
bF=dD+S+w
bG=8
dE= *_i32(a,uint32(bF+bG))
*_i32(a,uint32(bF+az))=dE
dF= *_i32(a,uint32(l3))
bH=dF+S+w
bI=12
dG= *_i32(a,uint32(bH+bI))
*_i32(a,uint32(bH+bG))=dG
dH= *_i32(a,uint32(l3))
bJ=dH+S+w
bK=16
dI= *_i32(a,uint32(bJ+bK))
*_i32(a,uint32(bJ+bI))=dI
bL=bD-az
if bL!=0{w=w+bK
bD=bL
goto ab
}
m: *_i32(a,uint32(l3)+4)=ax
i=b-1
j=c
goto d
n:br=E
at=0
ac:t= *_i32(a,uint32(br))
if t==0{goto ad
}
do= *_i32(a,uint32(t)+4)
if do!=0{br=t
at=t
goto ac
}
if at!=0{goto ae
}
bs=E
af:dp= *_i32(a,uint32(t))
*_i32(a,uint32(bs))=dp
dq= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[dq].(func(*base.Module,int32))(m,t)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ad:au=1
if as==0{c=au
goto b
}
bt=E
av=0
ag:u= *_i32(a,uint32(bt))
if u==0{c=au
goto b
}
ds= *_i32(a,uint32(u)+4)
if ds!=as{bt=u
av=u
goto ag
}
if av!=0{goto ah
}
bu=E
ai:dt= *_i32(a,uint32(u))
*_i32(a,uint32(bu))=dt
du= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[du].(func(*base.Module,int32))(m,u)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
c=au
goto b
aj:dl= *_i32(a,uint32(B)+4)
dm=Fn16029(m,l0,e,f)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if dm== -1{d= -1
goto c
}
as=dl
E=bm
goto n
ak: *_i32(a,uint32(l3)+4)=b
goto h
N:cQ= *_i32(a,uint32(J)+8)
if cQ!=16{i=b
j=k
goto d
}
h= *_i32(a,uint32(J)+4)
if h==0{goto al
}
ba= *_i32(a,uint32(h)+36)
if ba&1!=0{goto o
}
bb= *_i32(a,uint32(h)+56)
if bb==0{goto o
}
*_i32(a,uint32(h)+36)=ba|1
cR=Fn15946(m,l0,h,h+40,bb,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if cR== -1{d= -1
goto c
}
o:ae= *_i32(a,uint32(h)+40)
if ae==0{c=k
goto b
}
bc= *_i32(a,uint32(l2))
if bc==0{goto am
}
if k==0{goto an
}
e=bc
f=ae
ao:N= *_i32(a,uint32(e)+28)
ag= *_i32(a,uint32(f)+28)
c2=base.B2i32(N!=ag)
if N!=ag{goto p
}
ah= *_i32(a,uint32(e)+32)
bf=0
c3= *_i32(a,uint32(f)+32)
if base.B2i32(ah==bf)==base.B2i32(c3!=bf){goto f
}
ai= *_i32(a,uint32(e)+36)
bg=0
bh= *_i32(a,uint32(f)+36)
if base.B2i32(ai==bg)==base.B2i32(bh!=bg){goto f
}
if ai!=0{goto ap
}
aq:bi=1
if ah==0{c=bi
goto b
}
aj=ah
ar:bj=f+32
as:ak= *_i32(a,uint32(bj))
if ak==0{goto p
}
c6= *_i32(a,uint32(aj)+4)
c7= *_i32(a,uint32(ak)+4)
if c6!=c7{bj=ak
goto as
}
bk= *_i32(a,uint32(aj))
if bk!=0{aj=bk
goto ar
}
c=bi
goto b
O:if l4==0{goto at
}
if r==1{goto au
}
ab=r-1
if ab==b{goto ak
}
if ab<=b{goto q
}
K=(r+(b^ -1))&3
if K!=0{goto av
}
aZ=b
aw:if uint32(r-b-2)<3{goto q
}
a0=2
L=K<<(uint(a0)%32)
s=b<<(uint(a0)%32)
a1=aZ^ -1+r
ax:cI= *_i32(a,uint32(l3))
a2=cI+L+s
ad=4
cJ= *_i32(a,uint32(a2+ad))
*_i32(a,uint32(a2))=cJ
cK= *_i32(a,uint32(l3))
a3=cK+L+s
a4=8
cL= *_i32(a,uint32(a3+a4))
*_i32(a,uint32(a3+ad))=cL
cM= *_i32(a,uint32(l3))
a5=cM+L+s
a6=12
cN= *_i32(a,uint32(a5+a6))
*_i32(a,uint32(a5+a4))=cN
cO= *_i32(a,uint32(l3))
a7=cO+L+s
a8=16
cP= *_i32(a,uint32(a7+a8))
*_i32(a,uint32(a7+a6))=cP
a9=a1-ad
if a9!=0{s=s+a8
a1=a9
goto ax
}
q: *_i32(a,uint32(l3)+4)=ab
goto h
at:Fn15891(m,l0,8578218,9003562)
a=m.M
cD=m.ExcPending
if cD==0{d= -1
goto c
}
a:return 0
au:cE= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[cE].(func(*base.Module,int32))(m,aT)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(l3)+8)=0
*_i64(a,uint32(l3))=0
goto h
av:ac=aU
aV=K
ay:cG= *_i32(a,uint32(l3))
aW=cG+ac
aX=4
cH= *_i32(a,uint32(aW+aX))
*_i32(a,uint32(aW))=cH
aY=aV-1
if aY!=0{ac=ac+aX
aV=aY
goto ay
}
aZ=b+K
goto aw
al:d= -1
goto c
am: *_i32(a,uint32(l2))=ae
c=k
goto b
an:cT= *_i32(a,uint32(l0)+36)
bd=0
be= *_i32(a,uint32(l1))
switch be-2{case 0,19,20,21,22:goto az
case 1,7,8,9,10,11,16,17,18:af=bd
goto r
case 2,3,12:n=36
goto e
case 4,5,6:goto aA
case 13:goto aB
case 14:goto aC
case 15,23:goto aD
case 24:goto aE
default:}
if be!=2000{af=bd
goto r
}
aE:n=20
e:cU= *_i32(a,uint32(l1+n))
af=cU
r:A=Fn16014(m,l0,cT,21,af)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if A==0{goto aF
}
cW= *_i32(a,uint32(l2))
cX=Fn16029(m,l0,A,cW)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX== -1{d= -1
goto c
}
cZ= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=A
c0= *_i32(a,uint32(cZ)+24)
*_i32(a,uint32(A)+24)=c0
c1= *_i32(a,uint32(h)+40)
e=A
f=c1
goto ao
aC:n=32
goto e
aA:n=16
goto e
aD:n=24
goto e
az:n=12
goto e
aB:n=52
goto e
aF:d= -1
goto c
aG:dj=Fn16029(m,l0,e,f)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj== -1{d= -1
goto c
}
c=1
goto b
f:B= *_i32(a,uint32(e)+36)
if B!=0{goto aH
}
aI:bl=e+32
al= *_i32(a,uint32(e)+32)
am= *_i32(a,uint32(f)+36)
if am==0{goto aJ
}
if al!=0{bn=am
bo=bl
goto s
}
C=1
if B==0{c=C
goto b
}
O= *_i32(a,uint32(am)+4)
an= *_i32(a,uint32(B)+4)
if an==0{goto i
}
if O==an{goto i
}
if O==0{goto i
}
c9= *_i32(a,uint32(e)+12)
*_i64(a,uint32(g))=0
ao=0
Fn15910(m,l0,c9,1793,2,ao,ao,ao,9812124,g)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
c=C
goto b
p:if N==0{goto f
}
if N!=ag{goto aG
}
goto f
ap:c4= *_i32(a,uint32(ai)+4)
c5= *_i32(a,uint32(bh)+4)
if c4!=c5{goto f
}
goto aq
i:if an!=0{c=C
goto b
}
if O==0{c=C
goto b
}
*_i32(a,uint32(B)+4)=O
c=C
goto b
aJ:P=1
if al==0{c=P
goto b
}
de= *_i32(a,uint32(f)+32)
if de==0{c=P
goto b
}
D=al
aq=0
o=D
ap=aq
t:bp=f+32
aK:ar= *_i32(a,uint32(bp))
if ar==0{goto aL
}
df= *_i32(a,uint32(o)+4)
dg= *_i32(a,uint32(ar)+4)
if df!=dg{bp=ar
goto aK
}
bq= *_i32(a,uint32(o))
if bq!=0{D=bq
aq=o
o=D
ap=aq
goto t
}
c=P
goto b
s:dd= *_i32(a,uint32(bn)+4)
as=dd
E=bo
goto n
aM:bm=e+32
db= *_i32(a,uint32(e)+32)
if db==0{goto aj
}
dc= *_i32(a,uint32(f)+36)
bn=dc
bo=bm
goto s
aH:c8= *_i32(a,uint32(f)+32)
if c8!=0{goto aM
}
goto aI
aN:c=P
goto b
aL:Q= *_i32(a,uint32(o))
if ap==0{goto aO
}
*_i32(a,uint32(ap))=Q
aP:dh= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[dh].(func(*base.Module,int32))(m,o)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if Q!=0{D=Q
o=D
goto t
}
goto aN
aO: *_i32(a,uint32(bl))=Q
goto aP
ae:bs=at
goto af
ah:bu=av
goto ai
Y: *_i32(a,uint32(l3)+4)=b
i=b-1
j=c
goto d
U:bM=2
dJ= *_i32(a,uint32(F))
dK= *_i32(a,uint32(dJ))
*_i32(a,uint32(bv+b<<(uint(bM)%32)))=dK
if bw<bM{i=b
j=c
goto d
}
dL= *_i32(a,uint32(l3)+4)
dM= *_i32(a,uint32(l3)+8)
aA=dL
p=dM
bN=b
aB=1
aQ:dN= *_i32(a,uint32(F))
bO= *_i32(a,uint32(dN+aB<<2))
if aA<p{goto aR
}
if p<=0{goto aS
}
if 536870911<uint32(p){goto u
}
bP=1
T=int32(uint32(p+bP)>>(uint(bP)%32))+p
aT:dO= *_i32(a,uint32(l3))
dP= *(*int32)(unsafe.Add(a,_consts[64]))
bQ=m.T0[dP].(func(*base.Module,int32,int32)int32)(m,dO,T<<2)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if bQ==0{goto u
}
*_i32(a,uint32(l3)+8)=T
*_i32(a,uint32(l3))=bQ
dR= *_i32(a,uint32(l3)+4)
bR=T
q=dR
aU:G=bN+1
if q<=G{goto aV
}
aC=q<<2
bS=q
aW:dS= *_i32(a,uint32(l3))
bT=dS+aC
bU=4
dT= *_i32(a,uint32(bT-bU))
*_i32(a,uint32(bT))=dT
bV=bS-1
if G<bV{aC=aC-bU
bS=bV
goto aW
}
bW=q+1
*_i32(a,uint32(l3)+4)=bW
dU= *_i32(a,uint32(l3))
*_i32(a,uint32(dU+G<<2))=bO
bY=bW
aX:bZ=aB+1
dX= *_i32(a,uint32(F)+4)
if bZ<dX{aA=bY
p=bR
bN=G
aB=bZ
goto aQ
}
i=G
j=c
goto d
T:dw= *_i32(a,uint32(l3))
aw=dw
goto V
W:d= -1
goto c
X:dx= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[dx].(func(*base.Module,int32))(m,aw)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
*_i32(a,uint32(l3)+8)=0
*_i64(a,uint32(l3))=0
i=b-1
j=c
goto d
Z:ay=b<<2
bx=R
aY:dz= *_i32(a,uint32(l3))
by=dz+ay
bz=4
dA= *_i32(a,uint32(by+bz))
*_i32(a,uint32(by))=dA
bA=bx-1
if bA!=0{ay=ay+bz
bx=bA
goto aY
}
bB=b+R
goto aa
aV:bX=q+1
*_i32(a,uint32(l3)+4)=bX
dW= *_i32(a,uint32(l3))
*_i32(a,uint32(dW+q<<2))=bO
bY=bX
goto aX
u:U=0
Fn15147(m,U,U,U,16,U)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
d= -1
goto c
aR:bR=p
q=aA
goto aU
aS:T=20
goto aT
l:V=0
Fn15147(m,V,V,V,16,V)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
i=b0
j=k
goto d
P:dY= *_i32(a,uint32(l4))
aF=b1
b3=dY
goto S
Q:aD=2
goto R
aZ:eg=Fn15592(m,ce,9542285)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
aM=eg
goto E
k:goto aZ
j:cd=b8-1
if cd!=0{aK=aK+4
b8=cd
goto C
}
goto g
D:cb=0
if I!=0{aN=cb
cf=I
goto F
}
ce=cb
goto k
G:en= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[en].(func(*base.Module,int32))(m,ci)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
goto H
I:ep= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[ep].(func(*base.Module,int32))(m,aN)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
goto J
K:er= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[er].(func(*base.Module,int32))(m,ck)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
*_i32(a,uint32(l4)+8)=0
*_i64(a,uint32(l4))=0
goto g
L:if(l+(X-x))&3!=0{goto a0
}
aQ=Y
a1:if uint32(x-(l+X))<=4294967292{goto a2
}
v: *_i32(a,uint32(l4)+4)=l-1
goto g
a0:cl=0
aO=aI
cm=cl
a3:et= *_i32(a,uint32(l4))
cn=et+aO
co=4
eu= *_i32(a,uint32(cn))
*_i32(a,uint32(cn-co))=eu
aP=cm-1
if cl-(aH+l)&3!=aP{aO=aO+co
cm=aP
goto a3
}
aQ=aP^ -1+y
goto a1
a2:z=aQ<<2
cp=aQ^ -1+l
a4:ev= *_i32(a,uint32(l4))
cq=ev+z
aR=4
ew= *_i32(a,uint32(cq+aR))
*_i32(a,uint32(cq))=ew
ex= *_i32(a,uint32(l4))
cr=ex+z
cs=8
ey= *_i32(a,uint32(cr+cs))
*_i32(a,uint32(cr+aR))=ey
ez= *_i32(a,uint32(l4))
ct=ez+z
cu=12
eA= *_i32(a,uint32(ct+cu))
*_i32(a,uint32(ct+cs))=eA
eB= *_i32(a,uint32(l4))
cv=eB+z
cw=16
eC= *_i32(a,uint32(cv+cw))
*_i32(a,uint32(cv+cu))=eC
cx=cp-aR
if cx!=0{z=z+cw
cp=cx
goto a4
}
goto v
goto v
}
func Fn16982(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d3,d4,d,b,bD,t,d5,bE,V,bF,d6,bG,d7,d8,bH int32
var d9,ea,eb,bI,ec,ed,l,ee,F,ef,eg,W,eh,ei,ej,X int32
var ek,bJ,el,em,u,bK,en,eo,bL,ep,eq,bM,bN,bO,er,es int32
var et,G,Y,eu,ev,ew,H,bP,Z,bQ,bR,v,ex,ey,ez,eA int32
var eB,eC,eD,eE,eF,eG,q,eH,eI,j,eJ,eK,eL,k,eM,eN int32
var eO,eP,I,eQ,eR,aa,eS,eT,eU,bS,ab,eV,eW,eX,ac,w int32
var x,y,eY,eZ,e0,e1,e2,J,e3,e4,ad,e5,bT,bU,bV,e6 int32
var e7,e8,ae,e9,fa,fb,bW,fc,fd,fe,af,ff,r,z,bX,fg int32
var fh,fi,fj,fk,fl,bY,fm,fn,fo,fp,bZ,fq,b0,fr,fs,ft int32
var ag,fu,fv,fw,b1,fx,fy,fz,fA,fB,fC,fD,fE,fF,fG,ah int32
var fH,fI,fJ,fK,b2,fL,K,fM,fN,fO,b3,fP,fQ,ai,fR,b4 int32
var fS,fT,fU,b5,fV,b6,b7,b8,b9,fW,fX,aj,fY,fZ,f0,ak int32
var f1,L,N,i,ca,f2,f3,f4,f5,al,f6,n,f7,am,cb,cc int32
var f8,f9,ga,gb,an,gc,s,ao,gd,ge,cd,ce,gf,gg,A,ap int32
var aq,ar,gh,cf,gi,as,O,cg,ch,ci,at,cj,ck,au,av,cl int32
var cm,aw,ax,cn,ay,az,co,aA,aB,cp,cq,cr,cs,ct,cu,cv int32
var cw,gj,aC,cx,cy,aD,cz,aE,aF,cA,aG,aH,cB,aI,aJ,cC int32
var cD,aK,B,aL,aM,aN,gk,cE,gl,aO,P,cF,cG,cH,aP,cI int32
var cJ,aQ,aR,cK,cL,aS,aT,cM,aU,aV,cN,aW,aX,cO,cP,cQ int32
var cR,cS,cT,cU,cV,gm,aY,cW,cX,aZ,cY,a0,a1,cZ,a2,a3 int32
var c0,a4,a5,c1,c2,a6,c3,gn,gp,Q,gq,gr,gs,c4,C,a7 int32
var a8,a9,gt,c5,gu,ba,R,c6,c7,c8,bb,c9,da,bc,bd,db int32
var dc,be,bf,dd,bg,bh,de,bi,bj,df,dg,dh,di,dj,dk,dl int32
var dm,gv,bk,dn,do,bl,dp,bm,bn,dq,bo,bp,dr,bq,br,ds int32
var dt,bs,gw,gx,gy,gz,gA,S,gB,gC,bt,gD,T,du,dv,bu int32
var bv,dw,dx,dy,gE,dz,bw,D,bx,dA,dB,gF,gG,dC,dD,dE int32
var dF,dG,dH,gH,gI,gJ,gK,gL,gM,gN,gO,gP,by,gQ,gR,gS int32
var gT,dI,dJ,E,dK,dL,gU,gV,dM,dN,dO,dP,dQ,bz,dR,gW int32
var gX,bA,gY,gZ,g0,g1,g2,dS,g3,g4,dT,g5,g6,g7,g8,g9 int32
var dU,dV,ha,hb,hc,hd,he,hf,hg,hh,hi,hj,bB,hk,hl,hm int32
var hn,ho,bC,dW,hp,hq,hr,dX,dY,U,hs,ht,hu,hv,hw,hx int32
var hy,hz,hA,hB,hC,o,p,hD,hE,dZ,hF,e,d0,hG,hH,f int32
var g,h,hI,hJ,hK,hL,hM,hN,hO,hP,hQ,hR,hS,hT int32
var d1,d2,hU int64
_,_=eW,ge
c=0
d3=m.G0
d4=m.G4
if d3-d4<65536{goto F
}
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b)+60)=0
bD= *_i32(a,uint32(l0)+716)
t=Fn17984(m)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
bE=0
*_i32(a,uint32(b)+28)=bE
V= *_i32(a,uint32(l0)+4)
bF=d+ -44
if bF==bE{goto G
}
d6= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(bF))=d6
bG=1
H:if bG==0{goto I
}
if t==0{goto J
}
d1=0
*_i64(a,uint32(b)+32)=d1
*_i64(a,uint32(b)+40)=d1
ed= *_i32(a,uint32(l0)+608)
l= *_i32(a,uint32(ed)+16)
if l&72!=0{L=c
N=c
i=0
goto e
}
if l&258!=0{goto K
}
if l&132!=0{goto L
}
if l&32!=0{goto M
}
Fn17928(m)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
Fn17929(m,9123781,3011,8962319)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
ak=0
Fn16899(m,l0,80,250,ak,ak)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
f=ak
g=c
h=c
c:Fn18570(m,g)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
hJ= *_i32(a,uint32(b)+60)
Fn18829(m,hJ,9123781,3162)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
Fn17985(m,t)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
if h!=0{goto N
}
r:m.G0=b- -64
return f
F:base.Wasm_trap_unreachable()
for{}
a:return 0
s:f=1
g=0
h=i
goto c
O:hG= *_i32(a,uint32(b)+4)
Fn18829(m,hG,9123781,3156)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
goto s
b:d0=0
f=d0
g=d0
h=e
goto c
G:bG=0
goto H
I:Fn17928(m)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
Fn17929(m,9123781,2866,8962319)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
bH=0
Fn16899(m,l0,80,786691,bH,bH)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
e=c
goto b
J:Fn17928(m)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
Fn17929(m,9123781,2871,8962319)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
bI=0
Fn16899(m,l0,80,524294,bI,bI)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
e=c
goto b
e:ca= *_i32(a,uint32(l0)+608)
f2=int32(*_u8(a,uint32(ca)+20))
if f2&68!=0{n=c
goto k
}
f3=int32(*_u16(a,uint32(ca)+16))
if f3&456!=0{n=c
goto k
}
if bD!=0{n=bD
goto k
}
Fn17928(m)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
Fn17929(m,9123781,3019,8962319)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
al=0
Fn16899(m,l0,50,786691,al,al)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
f=al
g=0
h=i
goto c
K:ee= *_i32(a,uint32(l0)+1784)
F=Fn16599(m,l0,-2,0)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if F!=0{goto P
}
bJ= *_i32(a,uint32(l0)+1784)
el= *_i32(a,uint32(bJ)+12)
if el!=0{goto Q
}
bT= *_i32(a,uint32(ee)+4)
if bT!=0{r=c
z=bT
goto l
}
bU= *_i32(a,uint32(bJ)+8)
if bU!=0{goto R
}
Fn17928(m)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
Fn17929(m,9123781,2923,8962319)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
af=0
Fn16899(m,l0,80,171,af,af)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
e=af
goto b
t:fx=Fn18601(m,b1,8696614,d+-32)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
if fx==0{goto m
}
fz= *_i32(a,uint32(l0)+612)
fA=Fn18601(m,fz,8863197,d+-32|4)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA==0{goto m
}
fC= *_i32(a,uint32(l0)+612)
fD=Fn18601(m,fC,9137268,d+-32|8)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if fD==0{goto m
}
L=F
N=c
i=1
goto e
P:eg= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(eg)+724)=F
W=Fn16344(m,l0,F)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
*_i32(a,uint32(l0)+612)=W
if W!=0{b1=W
goto t
}
Fn17928(m)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
Fn17929(m,9123781,2896,8962319)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
X=0
Fn16899(m,l0,80,786691,X,X)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
e=X
goto b
l:bX=0
fg=Fn18558(m,z)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
fi=Fn16383(m,l0,262151,fg,0,z)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if fi==0{goto S
}
fn= *_i32(a,uint32(l0)+612)
if fn!=0{goto T
}
b0=Fn16343(m,l0,z)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
*_i32(a,uint32(l0)+612)=b0
if b0==0{goto U
}
Fn18570(m,r)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
fw= *_i32(a,uint32(l0)+612)
b1=fw
goto t
Q:em=m.G0
u=em-16
m.G0=u
*_i32(a,uint32(u)+12)=0
bK= *_i32(a,uint32(l0)+4)
en= *_i32(a,uint32(l0)+1784)
eo= *_i32(a,uint32(en)+12)
if eo==2{G=80
goto u
}
bL= *_i32(a,uint32(l0)+608)
ep=int32(*_u8(a,uint32(bL)+20))
if ep&20!=0{goto V
}
bN=0
bO= *_i32(a,uint32(l0)+720)
if bO==bN{J=bN
goto W
}
er= *_i32(a,uint32(bO)+4)
es=Fn18558(m,er)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
G=es
u:Y=0
if l0==Y{H=Y
goto v
}
eu= *_i32(a,uint32(l0))
if eu!=0{H=Y
goto v
}
ev= *_i32(a,uint32(l0)+1784)
ew= *_i32(a,uint32(ev)+80)
H=ew
v:bP=0
if bP<H{goto X
}
Z=bP
Y:if 5<=Z{goto Z
}
bQ=Z
aa:bR= *_i32(a,uint32(bQ<<2)+uint32(_consts[65]))
if bR<G{goto ab
}
v=bR
ac:if 192<=v{goto ad
}
if 152<=v{goto ae
}
if 128<=v{goto af
}
if 112<=v{goto ag
}
eF=Fn17317(m,24127632,128,0)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
q=eF
f:if q==0{goto w
}
eH= *_i32(a,uint32(bK))
eI= *_i32(a,uint32(bK)+672)
j=Fn18620(m,eH,9276512,eI)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if j==0{goto w
}
eK=Fn18616(m,j)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
if eK!=1{ac=j
goto n
}
k=Fn18877(m)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if k==0{ac=j
goto n
}
eN=Fn18882(m,k,8696614,q)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if eN==0{w=k
x=j
y=c
goto g
}
eP=m.G0
I=eP-16
m.G0=I
*_i32(a,uint32(I)+12)=2
if k==0{goto ah
}
eT=Fn18880(m,k,8863197,I+12,2)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
bS=eT
ai:m.G0=I+16
if bS==0{w=k
x=j
y=c
goto g
}
ab=Fn18887(m,k)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if ab==0{goto aj
}
eW=Fn18617(m,j,u+12,132,ab)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
w=k
x=j
y=ab
g:Fn18935(m,y)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
Fn18878(m,w)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
Fn18622(m,x)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
Fn17307(m,q)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2= *_i32(a,uint32(u)+12)
J=e2
W:m.G0=u+16
if J!=0{r=J
z=J
goto l
}
Fn17928(m)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
Fn17929(m,9123781,2904,8962319)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
ad=0
Fn16899(m,l0,80,786691,ad,ad)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
e=ad
goto b
n:w=0
x=ac
y=c
goto g
w:ac=0
goto n
V:eq= *_i32(a,uint32(bL)+56)
if eq==256{goto ak
}
bM=80
al:G=bM
goto u
ak:bM=128
goto al
X:Z=H
goto Y
Z:bQ=5
goto aa
ab:v=G
goto ac
ad:ex=Fn17311(m,24141200)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
q=ex
goto f
ae:ez=Fn17311(m,24138000)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
q=ez
goto f
af:eB=Fn17311(m,24137040)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
q=eB
goto f
ag:eD=Fn17311(m,24136336)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
q=eD
goto f
ah:Fn17928(m)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
Fn17929(m,9132556,136,8479113)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
aa=0
Fn17930(m,15,786690,aa,aa)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
bS=aa
goto ai
aj:w=k
x=j
y=0
goto g
R:bV=0
e6= *_i32(a,uint32(l0)+32)
e7=m.T0[bU].(func(*base.Module,int32,int32,int32)int32)(m,e6,bV,1024)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
ae=Fn16657(m,e7)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if ae!=0{r=ae
z=ae
goto l
}
Fn17928(m)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
Fn17929(m,9123781,2916,8962319)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
bW=0
Fn16899(m,l0,80,786691,bW,bW)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
e=bV
goto b
S:Fn17928(m)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
Fn17929(m,9123781,2928,8962319)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
bY=0
Fn16899(m,l0,40,394,bY,bY)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
f=0
g=r
h=bX
goto c
T:Fn17928(m)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
Fn17929(m,9123781,2932,8962319)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
bZ=0
Fn16899(m,l0,80,786691,bZ,bZ)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
f=0
g=r
h=bX
goto c
U:Fn17928(m)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
Fn17929(m,9123781,2938,8962319)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
ag=0
Fn16899(m,l0,80,786691,ag,ag)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
f=0
g=r
h=ag
goto c
m:Fn17928(m)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
Fn17929(m,9123781,2954,8962319)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
ah=0
Fn16899(m,l0,80,786691,ah,ah)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
f=ah
g=0
h=1
goto c
am:d2=0
*_i64(a,uint32(b)+40)=d2
*_i64(a,uint32(b)+32)=d2
L=K
N=b4
i=0
goto e
L:fI= *_i32(a,uint32(l0)+612)
if fI!=0{goto an
}
K=Fn16599(m,l0,-2,1)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if K==0{goto ao
}
fQ= *_i32(a,uint32(l0)+1896)
*_i32(a,uint32(fQ)+724)=K
ai=Fn16344(m,l0,K)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
*_i32(a,uint32(l0)+612)=ai
if ai==0{e=c
goto b
}
b4=Fn18596(m,ai,d+-4)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
if b4!=0{goto am
}
Fn17928(m)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
Fn17929(m,9123781,2985,8962319)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
b5=0
Fn16899(m,l0,80,524304,b5,b5)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
e=c
goto b
an:Fn17928(m)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
Fn17929(m,9123781,2960,8962319)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
b2=0
Fn16899(m,l0,80,786691,b2,b2)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
e=c
goto b
ao:Fn17928(m)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
Fn17929(m,9123781,2969,8962319)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
b3=0
Fn16899(m,l0,40,315,b3,b3)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
e=c
goto b
M:b6= *_i32(a,uint32(l0)+2660)
if b6==0{goto o
}
b7= *_i32(a,uint32(l0)+2664)
if b7==0{goto o
}
b8= *_i32(a,uint32(l0)+2668)
if b8==0{goto o
}
b9= *_i32(a,uint32(l0)+2672)
if b9!=0{goto ap
}
o:Fn17928(m)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
Fn17929(m,9123781,3001,8962319)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
aj=0
Fn16899(m,l0,80,358,aj,aj)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
e=aj
goto b
ap: *_i32(a,uint32(b)+44)=b9
*_i32(a,uint32(b)+40)=b8
*_i32(a,uint32(b)+36)=b7
*_i32(a,uint32(b)+32)=b6
L=c
N=c
i=0
goto e
k:if l&456==0{goto x
}
f7= *_i32(a,uint32(l0)+1784)
am= *_i32(a,uint32(f7)+88)
if am==0{goto aq
}
cb=Fn37997(m,am)
a=m.M
if 256<uint32(cb){goto ar
}
cc=cb
as:f8=Fn18873(m,l1,am,cc,2)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
if f8!=0{goto x
}
ar:Fn17928(m)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
Fn17929(m,9123781,3036,8962319)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
an=0
Fn16899(m,l0,80,786691,an,an)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
f=an
g=0
h=i
goto c
x:s=0
at:ao=d+ -32+s
gd= *_i32(a,uint32(ao))
if gd!=0{goto au
}
av:if l&132!=0{goto aw
}
ax:if n==0{goto s
}
gT= *_i32(a,uint32(l0)+720)
dI= *_i32(a,uint32(gT)+4)
dJ=0
*_i32(a,uint32(b))=dJ
E=786691
dK=3110
if dI==dJ{o=dK
p=E
goto d
}
dL=d+ -48
if n!=0{goto ay
}
az:dO=0
aA:dP=dO
aB:if dP==0{o=dK
p=E
goto d
}
dQ=d+ -40
bz=0
if dQ==bz{bA=bz
goto y
}
dR= *_i32(a,uint32(l1)+20)
if dR==0{bA=bz
goto y
}
gW= *_i32(a,uint32(l1)+12)
gX= *_i32(a,uint32(dR)+12)
*_i32(a,uint32(dQ))=gW-gX
bA=1
y:if bA==0{goto aC
}
gY= *_i32(a,uint32(l0)+12)
gZ= *_i32(a,uint32(gY)+116)
g0=int32(*_u8(a,uint32(gZ)+40))
if g0&2==0{goto z
}
hU=int64(*_u16(a,uint32(n)+8))
g1=Fn18870(m,l1,hU,2)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
if g1!=0{goto z
}
o=3120
p=E
d:Fn17928(m)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
Fn17929(m,9123781,o,8962319)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
dZ=0
Fn16899(m,l0,80,p,dZ,dZ)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
e=i
goto b
aq:cc=0
goto as
au:ge=base.B2i32(s!=8)
if s!=8{goto aD
}
cd=1
aE:if l&32!=0{goto aF
}
ce=2
aG:gf=Fn18859(m,l1,ce)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if gf==0{goto aH
}
if l&258==0{goto h
}
if s!=8{goto h
}
A= *_i32(a,uint32(b)+32)
ap=0
aq= *_i32(a,uint32(A)+4)
ar=aq-1
gh=int32(*_u8(a,uint32(A)+16))
if gh&4!=0{goto aI
}
if aq==0{goto aJ
}
gj= *_i32(a,uint32(A))
aC= *_i32(a,uint32(gj+ar<<2))
cx=0
cy=16
aD=int32(uint32(aC)>>(uint(cy)%32))
if aD!=0{goto aK
}
cz=cx
aL:if aD!=0{goto aM
}
aE=aC
aN:aF=int32(uint32(aE)>>8)
if aF!=0{goto aO
}
cA=0
aP:if aF!=0{goto aQ
}
aG=aE
aR:aH=int32(uint32(aG)>>4)
if aH!=0{goto aS
}
cB=0
aT:if aH!=0{goto aU
}
aI=aG
aV:aJ=int32(uint32(aI)>>2)
if aJ!=0{goto aW
}
cC=0
aX:if aJ!=0{goto aY
}
cD=aI
aZ:aK=ar<<5|base.B2i32(aC!=cx)|cz|cA|cB|cC+base.B2i32(1<uint32(cD))
A:B= *_i32(a,uint32(b)+40)
aL=0
aM= *_i32(a,uint32(B)+4)
aN=aM-1
gk=int32(*_u8(a,uint32(B)+16))
if gk&4!=0{goto a0
}
if aM==0{goto a1
}
gm= *_i32(a,uint32(B))
aY= *_i32(a,uint32(gm+aN<<2))
cW=0
cX=16
aZ=int32(uint32(aY)>>(uint(cX)%32))
if aZ!=0{goto a2
}
cY=cW
a3:if aZ!=0{goto a4
}
a0=aY
a5:a1=int32(uint32(a0)>>8)
if a1!=0{goto a6
}
cZ=0
a7:if a1!=0{goto a8
}
a2=a0
a9:a3=int32(uint32(a2)>>4)
if a3!=0{goto ba
}
c0=0
bb:if a3!=0{goto bc
}
a4=a2
bd:a5=int32(uint32(a4)>>2)
if a5!=0{goto be
}
c1=0
bf:if a5!=0{goto bg
}
c2=a4
bh:a6=aN<<5|base.B2i32(aY!=cW)|cY|cZ|c0|c1+base.B2i32(1<uint32(c2))
B:c3=7
gn=base.I32_div_s(a6+c3,int32(-8))
gp=base.I32_div_s(aK+c3,int32(8))
Q=gn+gp
if Q==0{goto h
}
gq=Fn18855(m,l1,Q,d+-40)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if gq==0{goto bi
}
if Q==0{goto h
}
gs= *_i32(a,uint32(b)+24)
base.MemoryFill(m,gs,int32(0),Q)
h:c4=3077
C= *_i32(a,uint32(ao))
a7=0
a8= *_i32(a,uint32(C)+4)
a9=a8-1
gt=int32(*_u8(a,uint32(C)+16))
if gt&4!=0{goto bj
}
if a8==0{goto bk
}
gv= *_i32(a,uint32(C))
bk= *_i32(a,uint32(gv+a9<<2))
dn=0
do=16
bl=int32(uint32(bk)>>(uint(do)%32))
if bl!=0{goto bl
}
dp=dn
bm:if bl!=0{goto bn
}
bm=bk
bo:bn=int32(uint32(bm)>>8)
if bn!=0{goto bp
}
dq=0
bq:if bn!=0{goto br
}
bo=bm
bs:bp=int32(uint32(bo)>>4)
if bp!=0{goto bt
}
dr=0
bu:if bp!=0{goto bv
}
bq=bo
bw:br=int32(uint32(bq)>>2)
if br!=0{goto bx
}
ds=0
by:if br!=0{goto bz
}
dt=bq
bA:bs=a9<<5|base.B2i32(bk!=dn)|dp|dq|dr|ds+base.B2i32(1<uint32(dt))
C:gw=base.I32_div_s(bs+7,int32(8))
gx=Fn18855(m,l1,gw,d+-40)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
if gx==0{S=c4
goto p
}
gz=Fn18860(m,l1)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
if gz!=0{goto bB
}
S=c4
p:Fn17928(m)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
Fn17929(m,9123781,S,8962319)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
bt=0
Fn16899(m,l0,80,786691,bt,bt)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
f=bt
g=0
h=i
goto c
bB:T= *_i32(a,uint32(ao))
du= *_i32(a,uint32(b)+24)
dv=0
bu=Fn17304(m,T)
a=m.M
bv=base.I32_div_s(bu+7,int32(8))
dw= *_i32(a,uint32(T)+8)
if dw==dv{goto bC
}
if uint32(bu+14)<15{goto i
}
dx=1
dy=0
gE= *_i32(a,uint32(T)+4)
dz=2
bw=dy-gE<<(uint(dz)%32)
D=dy
bx=bv
dA=dv
bD:dB=31
gF= *_i32(a,uint32(T))
gG= *_i32(a,uint32(gF+D&-4))
dC=255
dD=bw>>(uint(dB)%32)&int32(uint32(gG)>>(uint(D<<3)%32))&dC
dE=dD+dA
*_u8(a,uint32(bx+(du-dx)))=uint8(dE)
dF=1
dG=bx-dF
if dG!=0{bw=bw+dF
D=int32(uint32(D+(dx-dw<<(uint(dz)%32)))>>(uint(dB)%32))+D
bx=dG
dA=base.B2i32(uint32(dE&dC)<uint32(dD))
goto bD
}
i:dH=s+4
if dH!=16{s=dH
goto at
}
goto av
aD:cd=2
goto aE
aF:ce=cd
goto aG
aH:S=3054
goto p
aI:cf= *_i32(a,uint32(A)+8)
if 0<cf{goto bE
}
cv=ap
bF:if aq!=0{goto bG
}
cw=0
bH:aK=cw
goto A
bE:gi= *_i32(a,uint32(A))
as=gi
O=ar
cg=ap
ch=cf
ci=ap
bI:if O!=0{goto bJ
}
at= -1
bK:cj=0
ck=16
au= *_i32(a,uint32(as))
av=int32(uint32(au)>>(uint(ck)%32))
if av!=0{goto bL
}
cl=cj
bM:cm=0
if av!=0{goto bN
}
aw=au
bO:ax=int32(uint32(aw)>>8)
if ax!=0{goto bP
}
cn=cm
bQ:if ax!=0{goto bR
}
ay=aw
bS:az=int32(uint32(ay)>>4)
if az!=0{goto bT
}
co=0
bU:if az!=0{goto bV
}
aA=ay
bW:aB=int32(uint32(aA)>>2)
if aB!=0{goto bX
}
cp=0
bY:if aB!=0{goto bZ
}
cq=aA
b0:if O!=0{goto b1
}
cr=cl|base.B2i32(au!=cm)|cn|co|cp+base.B2i32(1<uint32(cq))
b2:cs=(at^-1)&32+cg+cr
ct=1
cu=ch-ct
if cu!=0{as=as+4
O=O-ct
cg=cs
ch=cu
ci=at
goto bI
}
cv=cs
goto bF
bJ:at=ci
goto bK
bL:cl=ck
goto bM
bN:aw=av
goto bO
bP:cn=8
goto bQ
bR:ay=ax
goto bS
bT:co=4
goto bU
bV:aA=az
goto bW
bX:cp=2
goto bY
bZ:cq=aB
goto b0
b1:cr=cj
goto b2
bG:cw=cv
goto bH
aJ:aK=0
goto A
aK:cz=cy
goto aL
aM:aE=aD
goto aN
aO:cA=8
goto aP
aQ:aG=aF
goto aR
aS:cB=4
goto aT
aU:aI=aH
goto aV
aW:cC=2
goto aX
aY:cD=aJ
goto aZ
a0:cE= *_i32(a,uint32(B)+8)
if 0<cE{goto b3
}
cU=aL
b4:if aM!=0{goto b5
}
cV=0
b6:a6=cV
goto B
b3:gl= *_i32(a,uint32(B))
aO=gl
P=aN
cF=aL
cG=cE
cH=aL
b7:if P!=0{goto b8
}
aP= -1
b9:cI=0
cJ=16
aQ= *_i32(a,uint32(aO))
aR=int32(uint32(aQ)>>(uint(cJ)%32))
if aR!=0{goto ca
}
cK=cI
cb:cL=0
if aR!=0{goto cc
}
aS=aQ
cd:aT=int32(uint32(aS)>>8)
if aT!=0{goto ce
}
cM=cL
cf:if aT!=0{goto cg
}
aU=aS
ch:aV=int32(uint32(aU)>>4)
if aV!=0{goto ci
}
cN=0
cj:if aV!=0{goto ck
}
aW=aU
cl:aX=int32(uint32(aW)>>2)
if aX!=0{goto cm
}
cO=0
cn:if aX!=0{goto co
}
cP=aW
cp:if P!=0{goto cq
}
cQ=cK|base.B2i32(aQ!=cL)|cM|cN|cO+base.B2i32(1<uint32(cP))
cr:cR=(aP^-1)&32+cF+cQ
cS=1
cT=cG-cS
if cT!=0{aO=aO+4
P=P-cS
cF=cR
cG=cT
cH=aP
goto b7
}
cU=cR
goto b4
b8:aP=cH
goto b9
ca:cK=cJ
goto cb
cc:aS=aR
goto cd
ce:cM=8
goto cf
cg:aU=aT
goto ch
ci:cN=4
goto cj
ck:aW=aV
goto cl
cm:cO=2
goto cn
co:cP=aX
goto cp
cq:cQ=cI
goto cr
b5:cV=cU
goto b6
a1:a6=0
goto B
a2:cY=cX
goto a3
a4:a0=aZ
goto a5
a6:cZ=8
goto a7
a8:a2=a1
goto a9
ba:c0=4
goto bb
bc:a4=a3
goto bd
be:c1=2
goto bf
bg:c2=a5
goto bh
bi:S=3068
goto p
bj:c5= *_i32(a,uint32(C)+8)
if 0<c5{goto cs
}
dl=a7
ct:if a8!=0{goto cu
}
dm=0
cv:bs=dm
goto C
cs:gu= *_i32(a,uint32(C))
ba=gu
R=a9
c6=a7
c7=c5
c8=a7
cw:if R!=0{goto cx
}
bb= -1
cy:c9=0
da=16
bc= *_i32(a,uint32(ba))
bd=int32(uint32(bc)>>(uint(da)%32))
if bd!=0{goto cz
}
db=c9
cA:dc=0
if bd!=0{goto cB
}
be=bc
cC:bf=int32(uint32(be)>>8)
if bf!=0{goto cD
}
dd=dc
cE:if bf!=0{goto cF
}
bg=be
cG:bh=int32(uint32(bg)>>4)
if bh!=0{goto cH
}
de=0
cI:if bh!=0{goto cJ
}
bi=bg
cK:bj=int32(uint32(bi)>>2)
if bj!=0{goto cL
}
df=0
cM:if bj!=0{goto cN
}
dg=bi
cO:if R!=0{goto cP
}
dh=db|base.B2i32(bc!=dc)|dd|de|df+base.B2i32(1<uint32(dg))
cQ:di=(bb^-1)&32+c6+dh
dj=1
dk=c7-dj
if dk!=0{ba=ba+4
R=R-dj
c6=di
c7=dk
c8=bb
goto cw
}
dl=di
goto ct
cx:bb=c8
goto cy
cz:db=da
goto cA
cB:be=bd
goto cC
cD:dd=8
goto cE
cF:bg=bf
goto cG
cH:de=4
goto cI
cJ:bi=bh
goto cK
cL:df=2
goto cM
cN:dg=bj
goto cO
cP:dh=c9
goto cQ
cu:dm=dl
goto cv
bk:bs=0
goto C
bl:dp=do
goto bm
bn:bm=bl
goto bo
bp:dq=8
goto bq
br:bo=bn
goto bs
bt:dr=4
goto bu
bv:bq=bp
goto bw
bx:ds=2
goto by
bz:dt=br
goto bA
bC:if uint32(bu+14)<15{goto i
}
if bv==0{goto i
}
base.MemoryFill(m,du,int32(0),bv)
goto i
aw:gH=Fn18870(m,l1,3,1)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
if gH==0{goto D
}
gJ=Fn18870(m,l1,base.I64_extend_i32_u(L),2)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
if gJ==0{goto D
}
gL= *_i32(a,uint32(b)+60)
gM=Fn18873(m,l1,gL,N,1)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
if gM!=0{goto cR
}
D:Fn17928(m)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
Fn17929(m,9123781,3094,8962319)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
by=0
Fn16899(m,l0,80,786691,by,by)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
f=by
g=0
h=i
goto c
cR:gR= *_i32(a,uint32(b)+60)
Fn18829(m,gR,9123781,3097)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
*_i32(a,uint32(b)+60)=0
goto ax
E:if dL==0{dO=1
goto aA
}
*_i32(a,uint32(dL))=dN
dP=1
goto aB
ay:gU= *_i32(a,uint32(n)+12)
if gU==0{goto cS
}
gV= *_i32(a,uint32(n)+16)
dM=Fn16391(m,V,gV)
a=m.M
if dM!=0{dN=dM
goto E
}
goto az
cS:dN=0
goto E
aC:o=3115
p=E
goto d
z:dS= *_i32(a,uint32(b)+16)
if dS!=0{goto cT
}
dT=0
cU:g5= *_i32(a,uint32(V))
g6= *_i32(a,uint32(V)+672)
g7=Fn18447(m,t,d+-36,dT,g5,g6,dI,0)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
if g7<=0{goto cV
}
g9= *_i32(a,uint32(n)+20)
if g9==912{goto cW
}
cX:hg= *_i32(a,uint32(l0)+172)
hh= *_i32(a,uint32(hg)+4)
hi= *_i32(a,uint32(b)+20)
hj= *_i32(a,uint32(b)+24)
bB=Fn16970(m,l0,d+-60,hh+hi,hj)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
if bB==0{e=i
goto b
}
hl= *_i32(a,uint32(b)+4)
hm=Fn18455(m,t,0,b,hl,bB)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
if hm<=0{goto j
}
ho= *_i32(a,uint32(b))
bC=d+ -52
dW=0
hp=int32(*_u8(a,uint32(l1)+24))
if hp&1!=0{U=dW
goto q
}
hq=Fn18856(m,l1,ho+2,bC)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
if hq==0{U=dW
goto q
}
dX=1
dY= *_i32(a,uint32(bC))
if dY==0{U=dX
goto q
}
*_i32(a,uint32(bC))=dY+2
U=dX
q:if U==0{goto j
}
hs= *_i32(a,uint32(b)+12)
ht= *_i32(a,uint32(b)+4)
hu=Fn18455(m,t,hs,b,ht,bB)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
if hu<=0{goto j
}
hw= *_i32(a,uint32(b))
hx=Fn18857(m,l1,hw,d+-56,2)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
if hx==0{goto j
}
hz= *_i32(a,uint32(b)+12)
hA= *_i32(a,uint32(b)+8)
if hz==hA{goto O
}
j:hB= *_i32(a,uint32(b)+4)
Fn18829(m,hB,9123781,3152)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
o=3153
p=786691
goto d
cT:g3=Fn18080(m,dS)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
dT=g3
goto cU
cV:o=3129
p=E
goto d
cW:dU=524294
dV=3135
ha= *_i32(a,uint32(b)+28)
hb=Fn19386(m,ha,6)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
if hb<=0{o=dV
p=dU
goto d
}
hd= *_i32(a,uint32(b)+28)
he=Fn19391(m,hd,-1)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
if he<=0{o=dV
p=dU
goto d
}
goto cX
N:hM= *_i32(a,uint32(b)+32)
Fn17307(m,hM)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
hO= *_i32(a,uint32(b)+36)
Fn17307(m,hO)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
hQ= *_i32(a,uint32(b)+40)
Fn17307(m,hQ)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
hS= *_i32(a,uint32(b)+44)
Fn17307(m,hS)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
goto r
goto r
}
func Fn22954(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aV,cT,cU,cV,c,E,aW,aX,aY,cW,ae,af,aZ,cX,j,a0 int32
var cY,cZ,c0,c1,ag,a1,a2,F,ah,a3,c2,c3,b,c4,k,c5 int32
var ai,aj,c6,c7,c8,c9,a4,a5,da,db,a6,dc,dd,de,df,a7 int32
var a8,dg,dh,di,dj,dk,a9,dl,dm,dn,do,dp,ba,dq,ak,n int32
var al,G,bb,dr,ds,dt,bc,du,bd,be,dv,bf,o,w,bg,dw int32
var am,dx,bh,dy,dz,dA,dB,dC,bi,dD,dE,bj,dF,dG,bk,bl int32
var dH,dI,bm,dJ,dK,bn,dL,g,an,h,ao,bo,dM,dN,dO,dP int32
var H,bp,dQ,bq,dR,dS,dT,br,dU,dV,dW,bs,dX,bt,ap,bu int32
var dY,dZ,d0,x,I,bv,bw,d1,bx,d2,d3,by,e,d4,bz,bA int32
var d5,d6,aq,d7,ar,bB,bC,J,bD,as,y,K,bE,L,bF,d8 int32
var d9,bG,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,bH,ek,bI,N int32
var bJ,bK,O,at,el,bL,bM,bN,bO,bP,em,en,P,Q,au,R int32
var bQ,av,aw,bR,bS,z,ax,ay,bT,bU,S,bV,az,eo,aA,ep int32
var bW,bX,d,bY,aB,eq,er,bZ,b0,es,et,b1,b2,eu,ev,b3 int32
var b4,ew,ex,b5,b6,ey,ez,b7,b8,eA,eB,b9,ca,eC,eD,cb int32
var cc,eE,eF,aC,cd,ce,aD,aE,aF,cf,cg,T,aG,ch,eG,eH int32
var aH,eI,p,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,ci,cj,eT int32
var ck,eU,cl,aI,eV,cm,cn,aJ,co,cp,eW,cq,aK,cr,eX,eY int32
var eZ,e0,q,A,e1,e2,e3,B,r,aL,U,aM,e4,cs,e5,e6 int32
var e7,V,W,ct,l,s,cu,aN,cv,X,e8,Y,e9,cw,cx,C int32
var t,Z,fa,cy,cz,cA,cB,cC,fb,cD,cE,fc,cF,cG,fd,fe int32
var cH,cI,ff,fg,i,fh,cJ,fi,fj,fk,aa,cK,ab,aO,fl,fm int32
var fn,cL,fo,f int32
var fp,fq,fr,fs,ft,fu,fv,fw,fx,fy,fz,fA,u,fB,fC,fD int64
var aP,aQ,D,ac,v,aR,cM,cN,fE,cO,aS,cP,fF,ad,aT,cQ int64
var aU,cR,cS,fG,fH,fI,fJ,fK,fL,fM,fN,fO,fP,fQ,fR int64
_,_,_,_,_=di,dn,dO,eN,eP
aV=0
cT=m.G0
cU=m.G4
if cT-cU<65536{goto q
}
cV=m.G0
c=cV-80
m.G0=c
*_i32(a,uint32(c)+12)=l1
if l3==0{goto r
}
E=l1
aW=aV
aX=c+12
s:aY= *_i32(a,uint32(E)+24)
cW=base.B2i32(uint32(aY)<=uint32(l2))
if uint32(aY)<=uint32(l2){goto t
}
ae=aX
u:af= *_i32(a,uint32(E)+16)
*_i32(a,uint32(ae))=af
aZ=aW+cW
if af!=0{E=af
aW=aZ
aX=ae
goto s
}
cX= *_i32(a,uint32(c)+12)
j=cX
a0=aZ
v:cY= *_i32(a,uint32(l0)+208)
*_i32(a,uint32(l0)+208)=cY+a0
cZ= *_i32(a,uint32(j)+24)
if cZ==1{goto w
}
x:b= *_i32(a,uint32(l0)+232)
fp= *_i64(a,uint32(b)+52)
c4= *_i32(a,uint32(b)+32)
k= *_i32(a,uint32(c4))
fq= *_i64(a,uint32(k))
fr= *_i64(a,uint32(b+60))
fs= *_i64(a,uint32(k+8))
ft= *_i64(a,uint32(b+68))
fu= *_i64(a,uint32(k+16))
fv= *_i64(a,uint32(b+76))
fw= *_i64(a,uint32(k+24))
fx= *_i64(a,uint32(b+84))
fy= *_i64(a,uint32(k+32))
fz= *_i64(a,uint32(b+92))
fA= *_i64(a,uint32(k+40))
if fp^fq|(fr^fs)|(ft^fu|(fv^fw))|(fx^fy|(fz^fA))==0{goto y
}
c5= *_i32(a,uint32(k)+16)
ai=c5+1
z:u= *_i64(a,uint32(l0)+168)
aj=int32(*_u8(a,uint32(l0)+11))
c6=int32(*_u16(a,uint32(b)+40))
if c6==0{goto A
}
B:n=base.I32_wrap_i64(u)
al= *_i32(a,uint32(b)+68)
if al!=0{goto e
}
*_i64(a,uint32(c)+16)=1793045081851592503
*_u8(a,uint32(c)+27)=uint8(u)
fB=int64(uint64(u)>>8)
*_u8(a,uint32(c)+26)=uint8(fB)
fC=int64(uint64(u)>>16)
*_u8(a,uint32(c)+25)=uint8(fC)
fD=int64(uint64(u)>>24)
*_u8(a,uint32(c)+24)=uint8(fD)
G= *_i32(a,uint32(b)+112)
bb=8
*_i32(a,uint32(c)+28)=int32(uint32((G^base.I32_rotr(G,int32(16)))&-16711936)>>(uint(bb)%32))^base.I32_rotr(G,bb)
if G==0{goto C
}
D:ds=0
*_u8(a,uint32(b)+65)=uint8(ds)
*_i32(a,uint32(b)+36)=n
dt= *_i32(a,uint32(c)+24)
bc= *_i32(a,uint32(c)+16)
du= *_i32(a,uint32(c)+20)
bd=bc+du
be=dt+(bd+bc)
aP= *_i64(a,uint32(b)+84)
dv= *_i32(a,uint32(c)+28)
bf=dv+bd+be
o=be+base.I32_wrap_i64(aP)+bf
*_i32(a,uint32(b)+76)=o
w=bf+base.I32_wrap_i64(int64(uint64(aP)>>32))+o
*_i32(a,uint32(b)+80)=w
*_i64(a,uint32(c)+32)=aP
*_u8(a,uint32(c)+43)=uint8(o)
*_u8(a,uint32(c)+47)=uint8(w)
bg=8
dw=int32(uint32(o)>>(uint(bg)%32))
*_u8(a,uint32(c)+42)=uint8(dw)
am=16
dx=int32(uint32(o)>>(uint(am)%32))
*_u8(a,uint32(c)+41)=uint8(dx)
bh=24
dy=int32(uint32(o)>>(uint(bh)%32))
*_u8(a,uint32(c)+40)=uint8(dy)
dz=int32(uint32(w)>>(uint(bg)%32))
*_u8(a,uint32(c)+46)=uint8(dz)
dA=int32(uint32(w)>>(uint(am)%32))
*_u8(a,uint32(c)+45)=uint8(dA)
dB=int32(uint32(w)>>(uint(bh)%32))
*_u8(a,uint32(c)+44)=uint8(dB)
dC=1
*_u8(a,uint32(b)+47)=uint8(dC)
bi= *_i32(a,uint32(b)+8)
dD= *_i32(a,uint32(bi))
dE= *_i32(a,uint32(dD)+12)
bj=m.T0[dE].(func(*base.Module,int32,int32,int32,int64)int32)(m,bi,c+am,32,0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if bj!=0{f=bj
goto b
}
dG=int32(*_u8(a,uint32(b)+48))
if dG==0{goto e
}
bk=int32(uint32(aj)>>2)&3
if bk==0{goto e
}
bl= *_i32(a,uint32(b)+8)
dH= *_i32(a,uint32(bl))
dI= *_i32(a,uint32(dH)+20)
bm=m.T0[dI].(func(*base.Module,int32,int32)int32)(m,bl,bk)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if bm!=0{f=bm
goto b
}
e:dK= *_i32(a,uint32(b)+36)
if n!=dK{goto E
}
g=b+52
*_i32(a,uint32(c)+68)=n
*_i32(a,uint32(c)+64)=aj
*_i64(a,uint32(c)+56)=0
*_i32(a,uint32(c)+48)=b
an= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+52)=an
aQ=32
D=(u<<(uint(aQ)%64)+103079215104)>>(uint(aQ)%64)
h=j
ac=D*base.I64_extend_i32_u(al)+aQ
ao=al
bo=aV
F:if ai==0{goto k
}
if l3!=0{goto G
}
H: *_i32(a,uint32(c)+16)=0
dN= *_i32(a,uint32(h)+24)
dO=Fn23189(m,b,dN,c+16)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
H= *_i32(a,uint32(c)+16)
if uint32(H)<uint32(ai){goto k
}
bp=1
dQ= *_i32(a,uint32(b)+104)
if uint32(H)<=uint32(dQ-bp){goto I
}
J:bq= *_i32(a,uint32(b)+8)
dR= *_i32(a,uint32(h)+4)
dS= *_i32(a,uint32(bq))
dT= *_i32(a,uint32(dS)+12)
br=m.T0[dT].(func(*base.Module,int32,int32,int32,int64)int32)(m,bq,dR,n,D*base.I64_extend_i32_u(H-bp)+56)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if br!=0{f=br
goto b
}
dV=int32(*_u16(a,uint32(h)+28))
dW=dV&65471
*_u16(a,uint32(h)+28)=uint16(dW)
v=ac
x=ao
I=bo
K:bv= *_i32(a,uint32(h)+16)
if bv!=0{h=bv
ac=v
ao=x
bo=I
goto F
}
if l3==0{goto L
}
d1= *_i32(a,uint32(b)+104)
if d1!=0{goto M
}
N:ci=aj&3
if ci==0{goto O
}
eT=int32(*_u8(a,uint32(b)+49))
if eT==0{goto P
}
ck= *_i32(a,uint32(b)+8)
eU= *_i32(a,uint32(ck))
cl= *_i32(a,uint32(eU)+44)
if cl!=0{goto Q
}
aS=4096
R:cP=aS+v-1
fF=base.I64_rem_s(cP,aS)
ad=cP-fF
*_i64(a,uint32(c)+56)=ad
aJ=0
if v<ad{goto S
}
aK=aJ
T:if v!=ad{q=aK
A=aJ
goto l
}
cr=aK
U:eX= *_i32(a,uint32(an))
eY= *_i32(a,uint32(eX)+20)
eZ=m.T0[eY].(func(*base.Module,int32,int32)int32)(m,an,ci)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
q=cr
A=eZ
l:e1=int32(*_u8(a,uint32(b)+47))
if e1==0{B=q
r=A
goto f
}
aU= *_i64(a,uint32(b)+16)
if aU<0{B=q
r=A
goto f
}
cR=D*base.I64_extend_i32_u(q+x)+32
if aU<cR{goto V
}
cS=aU
W:Fn23209(m,b,cS)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
e3=0
*_u8(a,uint32(b)+47)=uint8(e3)
B=q
r=A
f:aL= *_i32(a,uint32(b)+68)
if j==0{l=r
s=aL
goto g
}
if r!=0{l=r
s=aL
goto g
}
U=j
aM=aL
X:e4=int32(*_u8(a,uint32(U)+28))
if e4&64!=0{goto Y
}
V=0
W=aM
Z:ct= *_i32(a,uint32(U)+16)
if ct==0{l=V
s=W
goto g
}
if V==0{U=ct
aM=W
goto X
}
l=V
s=W
g:cu=base.B2i32(l==0)
if l!=0{goto aa
}
if B<=0{goto ab
}
aN=B
cv=s
ac:X=cv+1
e8= *_i32(a,uint32(I)+24)
Y=Fn23197(m,b,X,e8)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
cw=base.B2i32(Y==0)
if Y!=0{C=Y
t=X
Z=cw
goto h
}
cx=1
if uint32(cx)<uint32(aN){aN=aN-cx
cv=X
goto ac
}
C=Y
t=X
Z=cw
h:if Z!=0{goto ad
}
if C!=0{f=C
goto b
}
m:aa=0
cK= *_i32(a,uint32(l0)+96)
if cK==aa{f=aa
goto b
}
if j==0{f=aa
goto b
}
ab=j
aO=cK
ae:if aO!=0{goto af
}
n:cL= *_i32(a,uint32(ab)+16)
if cL==0{f=aa
goto b
}
fo= *_i32(a,uint32(l0)+96)
ab=cL
aO=fo
goto ae
q:base.Wasm_trap_unreachable()
for{}
r:j=l1
a0=1
goto v
t:ae=E+16
goto u
w:c0= *_i32(a,uint32(j)+4)
c1= *_i32(a,uint32(j)+20)
ag= *_i32(a,uint32(c1)+112)
a1=16
a2= -16711936
F=8
ah=int32(uint32((ag^base.I32_rotr(ag,a1))&a2)>>(uint(F)%32))^base.I32_rotr(ag,F)+1
a3=int32(uint32((ah^base.I32_rotr(ah,a1))&a2)>>(uint(F)%32))^base.I32_rotr(ah,F)
*_i32(a,uint32(c0)+24)=a3
c2= *_i32(a,uint32(j)+4)
*_i32(a,uint32(c2)+92)=a3
c3= *_i32(a,uint32(j)+4)
*_i32(a,uint32(c3)+96)= -862638592
goto x
y:ai=0
goto z
b:m.G0=c+80
return f
A:c7= *_i32(a,uint32(k)+96)
if c7==0{goto c
}
Fn22879(m,4,c+76)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9=int32(*_u8(a,uint32(b)+43))
if c9!=0{goto o
}
a4= *_i32(a,uint32(b)+4)
a5=4
da= *_i32(a,uint32(a4))
db= *_i32(a,uint32(da)+56)
a6=m.T0[db].(func(*base.Module,int32,int32,int32,int32)int32)(m,a4,a5,a5,10)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
switch a6{case 0:goto o
default:ak=a6
case 5:goto c
}
ag:if ak!=0{f=ak
goto b
}
goto B
c:dk=int32(*_u8(a,uint32(b)+43))
if dk==0{goto ah
}
ai:dp=65535
*_u16(a,uint32(b)+40)=uint16(dp)
*_i32(a,uint32(c)+16)=0
aj:ba=Fn23173(m,b,c+76,1,c+16)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if ba== -1{goto aj
}
ak=ba
goto ag
a:return 0
o:dd= *_i32(a,uint32(c)+76)
Fn23207(m,b,dd)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df=int32(*_u8(a,uint32(b)+43))
if df!=0{goto c
}
a7= *_i32(a,uint32(b)+4)
a8=4
dg= *_i32(a,uint32(a7))
dh= *_i32(a,uint32(dg)+56)
di=m.T0[dh].(func(*base.Module,int32,int32,int32,int32)int32)(m,a7,a8,a8,9)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
goto c
ah:a9= *_i32(a,uint32(b)+4)
dl= *_i32(a,uint32(a9))
dm= *_i32(a,uint32(dl)+56)
dn=m.T0[dm].(func(*base.Module,int32,int32,int32,int32)int32)(m,a9,3,1,5)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto ai
C:Fn22879(m,8,b+84)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto D
E: *_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=71645
*_i32(a,uint32(c))=8713303
bn=11
Fn22847(m,bn,9158234,c)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
f=bn
goto b
i:bu=Fn23208(m,c+48,h,ap,ac)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if bu!=0{f=bu
goto b
}
dZ=int32(*_u16(a,uint32(h)+28))
d0=dZ|64
*_u16(a,uint32(h)+28)=uint16(d0)
v=ac+D
x=ao+1
I=h
goto K
k:bs=0
if l3==bs{ap=bs
goto i
}
dX= *_i32(a,uint32(h)+16)
if dX!=0{goto ak
}
bt=l2
al:ap=bt
goto i
G:dM= *_i32(a,uint32(h)+16)
if dM==0{ap=l2
goto i
}
goto H
I: *_i32(a,uint32(b)+104)=H
goto J
ak:bt=0
goto al
j:f=7
goto b
L:bw=0
B=bw
r=bw
goto f
M:bx= *_i32(a,uint32(b)+36)
d2=Fn22857(m)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if bx< -23{goto j
}
if d2!=0{goto j
}
by=bx+24
aR=base.I64_extend_i32_u(by)
e=Fn22859(m,aR)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if e==0{goto j
}
bz= *_i32(a,uint32(b)+8)
bA= *_i32(a,uint32(b)+104)
if bA==1{goto am
}
cM=base.I64_extend_i32_u(bA-2)*aR+48
an:d5= *_i32(a,uint32(bz))
d6= *_i32(a,uint32(d5)+8)
aq=m.T0[d6].(func(*base.Module,int32,int32,int32,int64)int32)(m,bz,e,8,cM)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
ar= *_i32(a,uint32(e))
bB=16
bC= -16711936
J=8
*_i32(a,uint32(b)+76)=int32(uint32((ar^base.I32_rotr(ar,bB))&bC)>>(uint(J)%32))^base.I32_rotr(ar,J)
bD= *_i32(a,uint32(b)+104)
as= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+104)=0
*_i32(a,uint32(b)+80)=int32(uint32((as^base.I32_rotr(as,bB))&bC)>>(uint(J)%32))^base.I32_rotr(as,J)
if aq!=0{p=aq
goto d
}
if uint32(x)<uint32(bD){p=aq
goto d
}
y=b+76
K=e+24
bE=c+16|8
L=bD+1
ao:bF= *_i32(a,uint32(b)+8)
cN=base.I64_extend_i32_u(L-2)*aR+32
d8= *_i32(a,uint32(bF))
d9= *_i32(a,uint32(d8)+8)
bG=m.T0[d9].(func(*base.Module,int32,int32,int32,int64)int32)(m,bF,e,by,cN)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if bG!=0{p=bG
goto d
}
eb=int32(*_u8(a,uint32(e)))
ec=int32(*_u8(a,uint32(e)+1))
ed=int32(*_u8(a,uint32(e)+2))
ee=int32(*_u8(a,uint32(e)+3))
ef=int32(*_u8(a,uint32(e)+4))
eg=int32(*_u8(a,uint32(e)+5))
eh=int32(*_u8(a,uint32(e)+6))
ei=int32(*_u8(a,uint32(e)+7))
*_u8(a,uint32(c)+23)=uint8(ei)
*_u8(a,uint32(c)+22)=uint8(eh)
*_u8(a,uint32(c)+21)=uint8(eg)
*_u8(a,uint32(c)+20)=uint8(ef)
*_u8(a,uint32(c)+19)=uint8(ee)
*_u8(a,uint32(c)+18)=uint8(ed)
*_u8(a,uint32(c)+17)=uint8(ec)
*_u8(a,uint32(c)+16)=uint8(eb)
ej= *_i32(a,uint32(b)+104)
if ej==0{goto ap
}
cO=0
*_i64(a,uint32(bE)+8)=cO
*_i64(a,uint32(bE))=cO
aq:ch= *_i32(a,uint32(b)+8)
eG= *_i32(a,uint32(ch))
eH= *_i32(a,uint32(eG)+12)
aH=m.T0[eH].(func(*base.Module,int32,int32,int32,int64)int32)(m,ch,c+16,24,cN)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
if uint32(x)<uint32(L){p=aH
goto d
}
if aH==0{L=L+1
goto ao
}
p=aH
d:eJ= *(*int32)(unsafe.Add(a,_consts[66]))
if eJ!=0{goto ar
}
as:eR= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[eR].(func(*base.Module,int32))(m,e)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
if p!=0{f=p
goto b
}
goto N
am:cM=24
goto an
ap:fE= *_i64(a,uint32(b)+84)
*_i64(a,uint32(c)+24)=fE
bH= *_i32(a,uint32(b)+80)
ek= *_i32(a,uint32(b)+76)
bI=int32(*_u8(a,uint32(b)+65))
N= *_i32(a,uint32(c)+16)
if bI!=0{goto at
}
el= *_i32(a,uint32(c)+20)
bL=N
bM=el
au:bN=bL+(bH+ek)
*_i32(a,uint32(b)+76)=bN
*_i32(a,uint32(b)+80)=bM+bH+bN
bO= *_i32(a,uint32(b)+36)
bP=0
if y==bP{goto av
}
em= *_i32(a,uint32(y)+4)
en= *_i32(a,uint32(y))
P=em
Q=en
aw:au=K+bO
if base.B2i32(bI==0)==0{goto ax
}
if bO&63!=0{goto ay
}
d=K
bY=Q
aB=P
az:eq= *_i32(a,uint32(d+4))
er= *_i32(a,uint32(d))
bZ=er+(bY+aB)
b0=eq+aB+bZ
es= *_i32(a,uint32(d+12))
et= *_i32(a,uint32(d+8))
b1=bZ+et+b0
b2=b0+es+b1
eu= *_i32(a,uint32(d+20))
ev= *_i32(a,uint32(d+16))
b3=b1+ev+b2
b4=b2+eu+b3
ew= *_i32(a,uint32(d+28))
ex= *_i32(a,uint32(d+24))
b5=b3+ex+b4
b6=b4+ew+b5
ey= *_i32(a,uint32(d+36))
ez= *_i32(a,uint32(d+32))
b7=b5+ez+b6
b8=b6+ey+b7
eA= *_i32(a,uint32(d+44))
eB= *_i32(a,uint32(d+40))
b9=b7+eB+b8
ca=b8+eA+b9
eC= *_i32(a,uint32(d+52))
eD= *_i32(a,uint32(d+48))
cb=b9+eD+ca
cc=ca+eC+cb
eE= *_i32(a,uint32(d+60))
eF= *_i32(a,uint32(d+56))
aC=cb+eF+cc
cd=cc+eE+aC
ce=d- -64
if uint32(ce)<uint32(au){d=ce
bY=aC
aB=cd
goto az
}
aD=aC
aE=cd
p: *_i32(a,uint32(y)+4)=aE
*_i32(a,uint32(y))=aD
aF= *_i32(a,uint32(b)+76)
cf=16
cg= -16711936
T=8
*_i32(a,uint32(c)+32)=int32(uint32((aF^base.I32_rotr(aF,cf))&cg)>>(uint(T)%32))^base.I32_rotr(aF,T)
aG= *_i32(a,uint32(b)+80)
*_i32(a,uint32(c)+36)=int32(uint32((aG^base.I32_rotr(aG,cf))&cg)>>(uint(T)%32))^base.I32_rotr(aG,T)
goto aq
at:bJ=16
bK= -16711936
O=8
at= *_i32(a,uint32(c)+20)
bL=int32(uint32((N^base.I32_rotr(N,bJ))&bK)>>(uint(O)%32))^base.I32_rotr(N,O)
bM=int32(uint32((at^base.I32_rotr(at,bJ))&bK)>>(uint(O)%32))^base.I32_rotr(at,O)
goto au
av:P=bP
Q=0
goto aw
ax:R=K
bQ=Q
av=P
aA:aw= *_i32(a,uint32(R+4))
bR=16
bS= -16711936
z=8
ax= *_i32(a,uint32(R))
ay=bQ+av+(int32(uint32((ax^base.I32_rotr(ax,bR))&bS)>>(uint(z)%32))^base.I32_rotr(ax,z))
bT=int32(uint32((aw^base.I32_rotr(aw,bR))&bS)>>(uint(z)%32))^base.I32_rotr(aw,z)+av+ay
bU=R+z
if uint32(bU)<uint32(au){R=bU
bQ=ay
av=bT
goto aA
}
aD=ay
aE=bT
goto p
ay:S=K
bV=Q
az=P
aB:eo= *_i32(a,uint32(S))
aA=eo+(bV+az)
ep= *_i32(a,uint32(S+4))
bW=aA+(ep+az)
bX=S+8
if uint32(bX)<uint32(au){S=bX
bV=aA
az=bW
goto aB
}
aD=aA
aE=bW
goto p
ar:eK= *(*int32)(unsafe.Add(a,_consts[68]))
eL=m.T0[eK].(func(*base.Module,int32)int32)(m,e)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN=28166848
eO= *(*int32)(unsafe.Add(a,_consts[69]))
*(*int32)(unsafe.Add(a,_consts[69]))=eO-eL
eP=28166884
eQ= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=eQ-1
goto as
O:cj=0
q=cj
A=cj
goto l
P:cr=0
goto U
Q:aI=m.T0[cl].(func(*base.Module,int32)int32)(m,ck)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if 65536<=uint32(aI){goto aC
}
cm=aI
aD:if aI<32{goto aE
}
cn=cm
aF:aS=base.I64_extend_i32_u(cn)
goto R
aC:cm=65536
goto aD
aE:cn=512
goto aF
S:co=aJ
aT=v
aG:cp=Fn23208(m,c+48,I,l2,aT)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if cp!=0{f=cp
goto b
}
cq=co+1
cQ=D+aT
if cQ<ad{co=cq
aT=cQ
goto aG
}
aK=cq
goto T
V:cS=cR
goto W
Y:cs=aM+1
e5= *_i32(a,uint32(U)+24)
e6=Fn23197(m,b,cs,e5)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
V=e6
W=cs
goto Z
aa:C=l
t=s
Z=cu
goto h
ab:C=l
t=s
Z=cu
goto h
ad: *_i32(a,uint32(b)+68)=t
fa=n&65280|int32(uint32(n)>>16)
*_u16(a,uint32(b)+66)=uint16(fa)
if l3==0{goto m
}
cy=1
*_u8(a,uint32(b)+64)=uint8(cy)
cz=3007000
*_i32(a,uint32(b)+52)=cz
*_i32(a,uint32(b)+72)=l2
cA= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=cA+cy
cB= *_i32(a,uint32(b)+56)
cC=cA+cB+6014001
fb= *_i32(a,uint32(b)+64)
cD=cB+fb+cC+cz
cE=cC+t+cD
fc= *_i32(a,uint32(b)+76)
cF=l2+cD+cE
cG=cE+fc+cF
fd= *_i32(a,uint32(b)+84)
fe= *_i32(a,uint32(b)+80)
cH=cF+fe+cG
cI=cG+fd+cH
*_i32(a,uint32(b)+92)=cI
ff= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+96)=cH+ff+cI
fg= *_i32(a,uint32(b)+32)
i= *_i32(a,uint32(fg))
fG= *_i64(a,uint32(g)+32)
*_i64(a,uint32(i)+80)=fG
fH= *_i64(a,uint32(g)+24)
*_i64(a,uint32(i)+72)=fH
fI= *_i64(a,uint32(g)+16)
*_i64(a,uint32(i)+64)=fI
fJ= *_i64(a,uint32(g)+8)
*_i64(a,uint32(i)+56)=fJ
fK= *_i64(a,uint32(g))
*_i64(a,uint32(i)+48)=fK
fL= *_i64(a,uint32(g)+40)
*_i64(a,uint32(i)+88)=fL
fh=int32(*_u8(a,uint32(b)+43))
if fh!=2{goto aH
}
aI:fM= *_i64(a,uint32(g)+40)
*_i64(a,uint32(i)+40)=fM
fN= *_i64(a,uint32(g)+32)
*_i64(a,uint32(i)+32)=fN
fO= *_i64(a,uint32(g)+24)
*_i64(a,uint32(i)+24)=fO
fP= *_i64(a,uint32(g)+16)
*_i64(a,uint32(i)+16)=fP
fQ= *_i64(a,uint32(g)+8)
*_i64(a,uint32(i)+8)=fQ
fR= *_i64(a,uint32(g))
*_i64(a,uint32(i))=fR
*_i32(a,uint32(b)+12)=t
goto m
aH:cJ= *_i32(a,uint32(b)+4)
fi= *_i32(a,uint32(cJ))
fj= *_i32(a,uint32(fi)+60)
m.T0[fj].(func(*base.Module,int32))(m,cJ)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
goto aI
af:fl= *_i32(a,uint32(ab)+24)
fm= *_i32(a,uint32(ab)+4)
Fn23181(m,aO,fl,fm)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
goto n
goto n
}
func Fn23768(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,an,bh,bi,bj,bk,bl,bm,bn,b,T,ao,A,ap,d,e int32
var aq,bo,bp,ar,B,n,bq,C,br,D,as,bs,at,bt,bu,bv int32
var bw,o,bx,au,av,by,bz,bA,bB,p,aw,q,bC,ax,bD,ay int32
var az,bE,k,bF,aA,U,bG,bH,bI,bJ,r,E,bK,bL,bM,bN int32
var F,G,V,bO,s,bP,bQ,bR,H,bS,aB,bT,bU,bV,I,aC int32
var bW,aD,W,bX,bY,bZ,b0,J,aE,X,b1,b2,b3,b4,t,aF int32
var Y,aG,Z,b5,b6,b7,b8,u,b9,aH,aI,aa,ca,cb,cc,cd int32
var v,aJ,aK,ab,ce,cf,cg,aL,ch,w,aM,ac,ci,aN,cj,ck int32
var cl,K,aO,cm,cn,co,aP,cp,cq,cr,cs,aQ,aR,aS,ad,ct int32
var cu,cv,cw,L,cx,cy,x,aT,cz,g,aU,cA,aV,aW,cB,aX int32
var aY,aZ,i,a0,a1,y,ae,af,cC,N,ag,cD,ah,cE,cF,cG int32
var cH,z,a2,a3,O,a4,a5,cI,a6,cJ,P,cK,cL,cM,ai,Q int32
var a7,a8,cN,R,cO,cP,cQ,cR,S,cS,cT,cU,a9,j,h,cV int32
var aj,cW,cX,cY,ba,cZ,c0,c1,bb,c2,c3,bc,ak,c4,c5,c6 int32
var c7,l,al,f,c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj int32
var dk,dl,dm,dn,do,dp,dq,dr,ds,bd,dt,be,du,dv,am,dw int32
var dx,dy,dz,dA,bf,dB,bg int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bu,bz,bH,bY,b2,b6,cb,cf,cj,cu,cF,c2,c5,dl,dn
c= *_i32(a,uint32(l0))
an= *_i32(a,uint32(c)+8)
if an==0{goto p
}
b=an
q:if l1!=0{goto r
}
s:return
p:bh= *_i32(a,uint32(c)+120)
if bh!=0{goto j
}
bi= *_i32(a,uint32(c))
bj=int32(*_u8(a,uint32(bi)+80))
if bj&8!=0{goto j
}
bk=int32(*_u16(a,uint32(c)+27))
bl=bk|128
*_u16(a,uint32(c)+27)=uint16(bl)
j:bm=Fn23043(m,c)
a=m.M
bn=m.ExcPending
if bn==0{b=bm
goto q
}
a:return
r:if l3!=0{goto t
}
T=164
u:ao=1
A=c+136
ap=l4+ao
d=l1
v:e= *_i32(a,uint32(d)+44)
aq=0
bo=int32(*_u8(a,uint32(d)+96))
if bo!=0{q=aq
goto e
}
bp= *_i32(a,uint32(d)+72)
ar= *_i32(a,uint32(bp)+20)
if ar==0{q=aq
goto e
}
B= *_i32(a,uint32(ar))
if B<=0{q=B
goto e
}
n=0
w:if n!=1{goto x
}
C= *_i32(a,uint32(b)+108)
br= *_i32(a,uint32(e)+32)
if br==24582400{goto y
}
D=C
z:as=l4+n
bs= *_i32(a,uint32(d)+80)
at=n+bs
bt= *_i32(a,uint32(b)+112)
if bt<=D{goto A
}
*_i32(a,uint32(b)+108)=D+1
bw= *_i32(a,uint32(b)+104)
o=bw+D*20
*_i32(a,uint32(o)+16)=0
*_i32(a,uint32(o)+12)=as
*_i32(a,uint32(o)+8)=at
*_i32(a,uint32(o)+4)=l2
*_i32(a,uint32(o))=96
f:aw=n+1
if B!=aw{n=aw
goto w
}
q=B
e:bC= *_i32(a,uint32(d)+40)
if bC==0{goto B
}
ax=int32(*_u8(a,uint32(c)+19))
if ax==0{goto C
}
az=ax-1
*_u8(a,uint32(c)+19)=uint8(az)
bE= *_i32(a,uint32(A+az&255<<2))
k=bE
D:bF= *_i32(a,uint32(d)+80)
aA=bF+q
U= *_i32(a,uint32(b)+108)
bG= *_i32(a,uint32(b)+112)
if bG<=U{goto E
}
*_i32(a,uint32(b)+108)=U+1
bJ= *_i32(a,uint32(b)+104)
r=bJ+U*20
*_i32(a,uint32(r)+16)=0
*_i32(a,uint32(r)+12)=k
*_i32(a,uint32(r)+8)=aA
*_i32(a,uint32(r)+4)=l2
*_i32(a,uint32(r))=96
F:E= *_i32(a,uint32(b)+108)
bK= *_i32(a,uint32(b)+112)
if bK<=E{goto G
}
*_i32(a,uint32(b)+108)=E+1
bN= *_i32(a,uint32(b)+104)
F=bN+E*20
*_i32(a,uint32(F)+16)=0
*_i64(a,uint32(F)+8)=4294967296
*_i32(a,uint32(F)+4)=k
*_i32(a,uint32(F))=17
G=E
H:if k==0{s=G
goto g
}
V=int32(*_u8(a,uint32(c)+19))
if 7<uint32(V){s=G
goto g
}
bO=V+1
*_u8(a,uint32(c)+19)=uint8(bO)
*_i32(a,uint32(A+V<<2))=k
s=G
g:bP= *_i32(a,uint32(l1)+88)
if bP!=0{goto h
}
bQ=int32(*_u8(a,uint32(e)+5))
if bQ&16==0{goto h
}
bR=int32(*_u8(a,uint32(d)+17))
if bR==91{goto h
}
H= *_i32(a,uint32(b)+108)
bS= *_i32(a,uint32(b)+112)
if bS<=H{goto I
}
*_i32(a,uint32(b)+108)=H+1
bV= *_i32(a,uint32(b)+104)
I=bV+H*20
*_i32(a,uint32(I)+16)=0
*_i64(a,uint32(I)+8)=0
*_i32(a,uint32(I)+4)=l4
*_i32(a,uint32(I))=51
aC=H
J:if l3==0{goto K
}
aK= *_i32(a,uint32(d)+60)
ab= *_i32(a,uint32(b)+108)
ce= *_i32(a,uint32(b)+112)
if ce<=ab{goto L
}
aL=1
*_i32(a,uint32(b)+108)=ab+aL
ch= *_i32(a,uint32(b)+104)
w=ch+ab*20
*_i32(a,uint32(w)+16)=aL
*_i32(a,uint32(w)+12)=l4
*_i32(a,uint32(w)+8)=0
*_i32(a,uint32(w)+4)=aK
*_i32(a,uint32(w))=64791
M:aM= *_i32(a,uint32(d)+60)
ac= *_i32(a,uint32(b)+108)
ci= *_i32(a,uint32(b)+112)
if ci<=ac{goto N
}
*_i32(a,uint32(b)+108)=ac+1
cl= *_i32(a,uint32(b)+104)
K=cl+ac*20
*_i32(a,uint32(K)+16)=0
*_i64(a,uint32(K)+8)=0
*_i32(a,uint32(K)+4)=aM
*_i32(a,uint32(K))=132
O:aO= *_i32(a,uint32(b)+108)
cm= *_i32(a,uint32(b))
cn=int32(*_u8(a,uint32(cm)+87))
if cn!=0{goto P
}
co= *_i32(a,uint32(b)+104)
aP=co+aO*20-40
Q: *_i32(a,uint32(aP)+8)=aO
k:cp= *_i32(a,uint32(b)+108)
cq= *_i32(a,uint32(b))
cr=int32(*_u8(a,uint32(cq)+87))
if cr!=0{goto R
}
cs= *_i32(a,uint32(b)+104)
aQ=cs+aC*20
S: *_i32(a,uint32(aQ)+8)=cp
b:if s!=0{goto T
}
U:bg= *_i32(a,uint32(d)+36)
if bg!=0{d=bg
goto v
}
goto s
t:T=163
goto u
y:bx= *_i32(a,uint32(d)+80)
au=bx+1
av= *_i32(a,uint32(l1)+48)
by= *_i32(a,uint32(b)+112)
if by<=C{goto V
}
*_i32(a,uint32(b)+108)=C+1
bB= *_i32(a,uint32(b)+104)
p=bB+C*20
*_i32(a,uint32(p)+16)=0
*_i32(a,uint32(p)+12)=ap
*_i32(a,uint32(p)+8)=au
*_i32(a,uint32(p)+4)=av
*_i32(a,uint32(p))=96
goto f
x:bq= *_i32(a,uint32(b)+108)
D=bq
goto z
A:bu=Fn23055(m,b,96,l2,at,as)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto f
V:bz=Fn23055(m,b,96,av,au,ap)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto f
B:s=0
goto g
C:bD= *_i32(a,uint32(c)+48)
ay=bD+1
*_i32(a,uint32(c)+48)=ay
k=ay
goto D
E:bH=Fn23055(m,b,96,l2,aA,k)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto F
G:bL=Fn23055(m,b,17,k,0,1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
G=bL
goto H
h:aR= *_i32(a,uint32(d)+64)
if aR!=0{goto W
}
cx= *_i32(a,uint32(e)+16)
if cx==15677{goto b
}
cy=int32(*_u8(a,uint32(d)+96))
if cy==0{j=q
h=l4
goto d
}
x= *_i32(a,uint32(b)+108)
aT= *_i32(a,uint32(d)+72)
cz= *_i32(a,uint32(aT)+20)
g= *_i32(a,uint32(cz))
if g==1{goto X
}
aX= *_i32(a,uint32(c)+32)
if g<=aX{goto Y
}
aZ= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+48)=aZ+g
i=aZ+1
i:a0= *_i32(a,uint32(aT)+20)
a1= *_i32(a,uint32(a0))
if a1<=0{j=g
h=i
goto d
}
y= *_i32(a,uint32(c)+8)
ae=a0+8
af=0
Z:cC= *_i32(a,uint32(ae))
N=af+i
ag=Fn23601(m,c,cC,N)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if ag==N{goto l
}
ah= *_i32(a,uint32(y)+108)
cE= *_i32(a,uint32(y)+112)
if cE<=ah{goto aa
}
*_i32(a,uint32(y)+108)=ah+1
cH= *_i32(a,uint32(y)+104)
z=cH+ah*20
a2=0
*_i32(a,uint32(z)+16)=a2
*_i32(a,uint32(z)+12)=a2
*_i32(a,uint32(z)+8)=N
*_i32(a,uint32(z)+4)=ag
*_i32(a,uint32(z))=83
l:a3=af+1
if a1!=a3{ae=ae+16
af=a3
goto Z
}
O= *_i32(a,uint32(b)+108)
if O<=x{j=g
h=i
goto d
}
a4=1
a5=x+a4
cI= *_i32(a,uint32(b))
a6=int32(*_u8(a,uint32(cI)+87))
if(O-x)&a4!=0{goto ab
}
ai=x
ac:if a5==O{j=g
h=i
goto d
}
Q=ai*20
a7=O-ai
ad:a8=a6&255
if a8==0{goto ae
}
R=28167352
af:cO=int32(*_u8(a,uint32(R)))
if cO!=96{goto m
}
cP= *_i32(a,uint32(R)+4)
cQ= *_i32(a,uint32(l1)+48)
if cP!=cQ{goto m
}
*_i32(a,uint32(R)+4)=l2
m:if a8==0{goto ag
}
S=28167352
ah:cS=int32(*_u8(a,uint32(S)))
if cS!=96{goto n
}
cT= *_i32(a,uint32(S)+4)
cU= *_i32(a,uint32(l1)+48)
if cT!=cU{goto n
}
*_i32(a,uint32(S)+4)=l2
n:a9=a7-2
if a9!=0{Q=Q+40
a7=a9
goto ad
}
j=g
h=i
d:cV=int32(*_u8(a,uint32(e)+4))
if cV&32!=0{goto ai
}
aj:bc= *_i32(a,uint32(d)+52)
ak= *_i32(a,uint32(b)+108)
c4= *_i32(a,uint32(b)+112)
if c4<=ak{goto ak
}
*_i32(a,uint32(b)+108)=ak+1
c7= *_i32(a,uint32(b)+104)
l=c7+ak*20
al=0
*_i32(a,uint32(l)+16)=al
*_i32(a,uint32(l)+12)=bc
*_i32(a,uint32(l)+8)=h
*_i32(a,uint32(l)+4)=l3
*_u16(a,uint32(l)+2)=uint16(al)
*_u8(a,uint32(l))=uint8(T)
*_u8(a,uint32(l)+1)=uint8(al)
al:f= *_i32(a,uint32(b))
c8=int32(*_u8(a,uint32(f)+87))
if c8!=0{goto am
}
dr= *_i32(a,uint32(b)+104)
ds= *_i32(a,uint32(b)+108)
bd=dr+ds*20
*_i32(a,uint32(bd-4))=e
dt=248
*_u8(a,uint32(bd-19))=uint8(dt)
c:be= *_i32(a,uint32(b)+108)
if 0<be{goto an
}
ao:dv=int32(*_u8(a,uint32(d)+96))
if dv==0{goto b
}
if j==1{goto ap
}
dx= *_i32(a,uint32(c)+32)
if j<=dx{goto b
}
*_i32(a,uint32(c)+36)=h
*_i32(a,uint32(c)+32)=j
goto b
I:aB=0
bT=Fn23055(m,b,51,l4,aB,aB)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aC=bT
goto J
K:bW= *_i32(a,uint32(d)+64)
aD=bW+1
W= *_i32(a,uint32(b)+108)
bX= *_i32(a,uint32(b)+112)
if bX<=W{goto aq
}
*_i32(a,uint32(b)+108)=W+1
b0= *_i32(a,uint32(b)+104)
J=b0+W*20
*_i32(a,uint32(J)+16)=0
*_i64(a,uint32(J)+8)=1
*_i32(a,uint32(J)+4)=aD
*_i32(a,uint32(J))=88
ar:aE= *_i32(a,uint32(d)+64)
X= *_i32(a,uint32(b)+108)
b1= *_i32(a,uint32(b)+112)
if b1<=X{goto as
}
*_i32(a,uint32(b)+108)=X+1
b4= *_i32(a,uint32(b)+104)
t=b4+X*20
aF=0
*_i32(a,uint32(t)+16)=aF
*_i32(a,uint32(t)+12)=aF
*_i32(a,uint32(t)+8)=aE
*_i32(a,uint32(t)+4)=l4
*_i32(a,uint32(t))=83
at:Y= *_i32(a,uint32(d)+64)
aG=Y+2
Z= *_i32(a,uint32(b)+108)
b5= *_i32(a,uint32(b)+112)
if b5<=Z{goto au
}
*_i32(a,uint32(b)+108)=Z+1
b8= *_i32(a,uint32(b)+104)
u=b8+Z*20
*_i32(a,uint32(u)+16)=0
*_i32(a,uint32(u)+12)=aG
*_i32(a,uint32(u)+8)=2
*_i32(a,uint32(u)+4)=Y
*_i32(a,uint32(u))=99
av:b9= *_i32(a,uint32(d)+64)
aH=b9+2
aI= *_i32(a,uint32(d)+60)
aa= *_i32(a,uint32(b)+108)
ca= *_i32(a,uint32(b)+112)
if ca<=aa{goto aw
}
*_i32(a,uint32(b)+108)=aa+1
cd= *_i32(a,uint32(b)+104)
v=cd+aa*20
aJ=0
*_i32(a,uint32(v)+16)=aJ
*_i32(a,uint32(v)+12)=aJ
*_i32(a,uint32(v)+8)=aH
*_i32(a,uint32(v)+4)=aI
*_i32(a,uint32(v))=140
goto k
aq:bY=Fn23055(m,b,88,aD,1,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
goto ar
as:b2=Fn23055(m,b,83,l4,aE,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto at
au:b6=Fn23055(m,b,99,Y,2,aG)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto av
aw:cb=Fn23055(m,b,140,aI,aH,0)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto k
L:cf=Fn23044(m,b,23,aK,0,l4,1)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto M
N:aN=0
cj=Fn23055(m,b,132,aM,aN,aN)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto O
P:aP=28167352
goto Q
R:aQ=28167352
goto S
W:aS=aR+(l3^ao)
ad= *_i32(a,uint32(b)+108)
ct= *_i32(a,uint32(b)+112)
if!(ct<=ad){*_i32(a,uint32(b)+108)=ad+1
cw= *_i32(a,uint32(b)+104)
L=cw+ad*20
*_i32(a,uint32(L)+16)=0
*_i64(a,uint32(L)+8)=1
*_i32(a,uint32(L)+4)=aS
*_i32(a,uint32(L))=88
goto b
}
cu=Fn23055(m,b,88,aS,1,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto b
X:aU=int32(*_u8(a,uint32(c)+19))
if aU!=0{aW=aU-1
*_u8(a,uint32(c)+19)=uint8(aW)
cB= *_i32(a,uint32(A+aW&255<<2))
i=cB
goto i
}
cA= *_i32(a,uint32(c)+48)
aV=cA+1
*_i32(a,uint32(c)+48)=aV
i=aV
goto i
Y: *_i32(a,uint32(c)+32)=aX-g
aY= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=aY+g
i=aY
goto i
aa:cF=Fn23055(m,y,83,ag,N,0)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
goto l
ab:if a6&255==0{goto ax
}
P=28167352
ay:cK=int32(*_u8(a,uint32(P)))
if cK!=96{goto o
}
cL= *_i32(a,uint32(P)+4)
cM= *_i32(a,uint32(l1)+48)
if cL!=cM{goto o
}
*_i32(a,uint32(P)+4)=l2
o:ai=a5
goto ac
ax:cJ= *_i32(a,uint32(b)+104)
P=cJ+x*20
goto ay
ae:cN= *_i32(a,uint32(b)+104)
R=cN+Q
goto af
ag:cR= *_i32(a,uint32(b)+104)
S=cR+Q+20
goto ah
ai:aj=0
cW= *_i32(a,uint32(d)+72)
cX= *_i32(a,uint32(cW)+20)
cY= *_i32(a,uint32(cX)+8)
ba=Fn23081(m,c,cY)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if ba!=0{goto az
}
c0= *_i32(a,uint32(c))
c1= *_i32(a,uint32(c0)+8)
bb=c1
aA:c2=Fn23478(m,b,87,aj,aj,aj,bb,-2)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
goto aj
az:bb=ba
goto aA
ak:c5=Fn23055(m,b,T,l3,h,bc)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto al
am:c9=int32(*_u8(a,uint32(e)+4))
if c9&16==0{goto c
}
da= *_i32(a,uint32(f)+356)
if uint32(da)<=uint32(e){goto aB
}
db= *_i32(a,uint32(f)+348)
if uint32(db)<=uint32(e){goto aC
}
dd= *_i32(a,uint32(f)+352)
if!(uint32(e)<uint32(dd)){de= *_i32(a,uint32(f)+336)
*_i32(a,uint32(e))=de
*_i32(a,uint32(f)+336)=e
goto c
}
aB:df= *_i32(a,uint32(f)+528)
if df!=0{goto aD
}
dh= *(*int32)(unsafe.Add(a,_consts[66]))
if dh!=0{goto aE
}
aF:dp= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[dp].(func(*base.Module,int32))(m,e)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto c
aC:dc= *_i32(a,uint32(f)+344)
*_i32(a,uint32(e))=dc
*_i32(a,uint32(f)+344)=e
goto c
aD:Fn22852(m,f,e)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
goto c
aE:di= *(*int32)(unsafe.Add(a,_consts[68]))
dj=m.T0[di].(func(*base.Module,int32)int32)(m,e)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl=28166848
dm= *(*int32)(unsafe.Add(a,_consts[69]))
*(*int32)(unsafe.Add(a,_consts[69]))=dm-dj
dn=28166884
do= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=do-1
goto aF
an:du= *_i32(a,uint32(b)+104)
*_u16(a,uint32(du+be*20-18))=uint16(j)
goto ao
ap:if h==0{goto b
}
am=int32(*_u8(a,uint32(c)+19))
if 7<uint32(am){goto b
}
dw=am+1
*_u8(a,uint32(c)+19)=uint8(dw)
*_i32(a,uint32(A+am<<2))=h
goto b
T:dy= *_i32(a,uint32(b))
dz=int32(*_u8(a,uint32(dy)+87))
if dz!=0{goto aG
}
dA= *_i32(a,uint32(b)+104)
bf=dA+s*20
aH:dB= *_i32(a,uint32(b)+108)
*_i32(a,uint32(bf)+8)=dB
goto U
aG:bf=28167352
goto aH
}
func Fn24015(m*base.Module,l0 int32)int32{a:=m.M
var cz,hc,hd,he,c,hf,hg,hh,bj,ab,hi,hj,hk,hl,bk,e int32
var bl,bm,bn,g,cA,bo,cB,cC,cD,cE,s,bp,cF,cG,cH,bq int32
var cI,ad,cJ,aw,cK,br,cL,cM,bs,ax,cN,cO,cP,cQ,cR,cS int32
var hm,cT,t,hn,ay,u,cU,h,cV,bt,cW,cX,cY,v,bu,cZ int32
var c0,c1,bv,c2,ae,c3,az,c4,bw,c5,c6,bx,aA,c7,c8,c9 int32
var da,db,dc,ho,dd,w,hp,aB,Y,hq,hr,by,d,hs,de,ht int32
var df,x,y,bz,dg,dh,di,bA,dj,af,dk,aC,dl,bB,dm,dn int32
var bC,aD,do,dp,dq,dr,ds,dt,hu,du,z,aE,aF,ag,q,i int32
var dv,aG,dw,dx,dy,dz,dA,A,bD,dB,dC,dD,bE,dE,ah,dF int32
var aH,dG,bF,dH,dI,bG,aI,dJ,dK,dL,dM,dN,dO,hv,dP,B int32
var hw,dQ,aJ,aK,dR,j,dS,bH,dT,dU,dV,C,bI,dW,dX,dY int32
var bJ,dZ,ai,d0,aL,d1,bK,d2,d3,bL,aM,d4,d5,d6,d7,d8 int32
var d9,hx,ea,D,hy,aN,k,bM,hz,hA,bN,hB,eb,ec,ed,aj int32
var bO,ee,ef,hC,b,l,eg,bP,eh,ei,ej,E,bQ,ek,el,em int32
var bR,en,ak,eo,aO,ep,bS,eq,er,bT,aP,es,et,eu,ev,ew int32
var ex,hD,ey,F,hE,aQ,ez,n,eA,aR,eB,eC,eD,eE,eF,G int32
var bU,eG,eH,eI,bV,eJ,al,eK,aS,eL,bW,eM,eN,bX,aT,eO int32
var eP,eQ,eR,eS,eT,hF,eU,H,hG,eV,aU,aV,eW,o,eX,aW int32
var eY,eZ,e0,e1,e2,I,bY,e3,e4,e5,bZ,e6,am,e7,aX,e8 int32
var b0,e9,fa,b1,aY,fb,fc,fd,fe,ff,fg,hH,fh,J,hI,fi int32
var aZ,a0,b2,K,L,b3,fj,fk,fl,b4,fm,an,fn,a1,fo,b5 int32
var fp,fq,b6,a2,fr,fs,ft,fu,fv,fw,hJ,fx,N,fy,O,r int32
var b7,fz,fA,fB,b8,fC,ao,fD,a3,fE,b9,fF,fG,ca,a4,fH int32
var fI,fJ,fK,fL,fM,hK,fN,P,fO,p,fP,cb,fQ,fR,fS,Q int32
var cc,fT,fU,fV,cd,fW,ap,fX,a5,fY,ce,fZ,f0,cf,a6,f1 int32
var f2,f3,f4,f5,f6,hL,f7,R,hM,a7,f8,S,T,cg,f9,ga int32
var gb,ch,gc,aq,gd,a8,ge,ci,gf,gg,cj,a9,gh,gi,gj,gk int32
var gl,gm,hN,gn,U,gp,V,W,ck,gq,gr,gs,cl,gt,ar,gu int32
var ba,gv,cm,gw,gx,cn,bb,gy,gz,gA,gB,gC,gD,hO,gE,X int32
var hP,hQ,bc,gF,gG,gH,as,Z,hR,gI,gJ,co,cp,hS,gK,at int32
var gL,gM,bd,be,bf,gN,cq,gO,gP,bg,gQ,gR,gS,gT,gU,cr int32
var cs,hT,hU,hV,hW,hX,hY,hZ,h0,h1,h2,h3,ct,gV,h4,h5 int32
var h6,h7,h8,h9,ia,ib,ic,id,gW,ie,ig,gX,gY,ih,ii,ij int32
var ik,f,il,im,in,io,ip,iq,ir,is,it,iu,iv,cu,gZ,g0 int32
var g1,g2,cv,g3,cw,iw,ix,iy,iz,iA,iB,iC,iD,iE,iF,iG int32
var cx,g4,iH,iI,iJ,iK,iL,iM,iN,iO,iP,iQ,au,g5,iR,cy int32
var iS,g6 int32
var iT,g7,ac,g8,av,g9,ha,bh,aa,bi,hb int64
_,_,_,_,_,_,_,_,_,_=hX,hZ,h8,ia,ip,ir,iA,iC,iL,iN
cz=0
hc=m.G0
hd=m.G4
if hc-hd<65536{goto C
}
he=m.G0
c=he-16
m.G0=c
hf= *_i32(a,uint32(l0)+104)
if hf!=0{goto A
}
iT=Fn24058(m,l0)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
*_i64(a,uint32(l0)+96)=iT
hh= *_i32(a,uint32(l0)+44)
if hh!=0{goto A
}
bj= *_i32(a,uint32(l0))
ab=Fn24094(m,l0,10)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
hj= *_i32(a,uint32(l0)+44)
if hj!=0{au=cz
goto p
}
hk= *_i32(a,uint32(ab))
hl= *_i32(a,uint32(ab)+4)
bk=hk+hl
*_i32(a,uint32(bk)+16)=0
g7=0
*_i64(a,uint32(bk)+8)=g7
*_i64(a,uint32(bk))=g7
e= *_i32(a,uint32(ab))
bl= *_i32(a,uint32(e))
bm= *_i32(a,uint32(e)+4)
if bm==16777471{goto D
}
bn=4
E:g=e+bn
cA=int32(*_i8(a,uint32(g)))
bo=cA&255
cB= *_i32(a,uint32(ab)+4)
if 0<=cA{goto F
}
cC=int32(*_i8(a,uint32(g)+1))
cD=cC&255
if 0<=cC{goto G
}
cE=int32(*_i8(a,uint32(g)+2))
if 0<=cE{goto H
}
s=c+8
bp=int32(*_i8(a,uint32(g)))
if 0<=bp{goto I
}
cF=255
cG=bp&cF
cH=int32(*_i8(a,uint32(g)+1))
bq=cH&cF
if 0<=cH{goto J
}
cI=int32(*_i8(a,uint32(g)+2))
ad=(cI&127|cG<<14)&2080895
if 0<=cI{goto K
}
cJ=int32(*_i8(a,uint32(g)+3))
aw=(bq<<14|cJ&127)&2080895
if 0<=cJ{goto L
}
cK=int32(*_u8(a,uint32(g)+4))
br=cK|ad<<14
cL=base.I32_extend8_s(cK)
if 0<=cL{goto M
}
cM=int32(*_i8(a,uint32(g)+5))
bs=cM&255|aw<<14
ax=aw|ad<<7
if 0<=cM{goto N
}
cN=int32(*_i8(a,uint32(g)+6))
cO=cN&255|br<<14
if 0<=cN{goto O
}
cQ=int32(*_i8(a,uint32(g)+7))
cR=cQ&255|bs<<14
cS=cO&2080895
if 0<=cQ{goto P
}
hm=int32(*_u8(a,uint32(g)+8))
cT=15
*_i64(a,uint32(s))=base.I64_extend_i32_u(cR<<8&532709120|(hm|cS<<(uint(cT)%32)))|base.I64_extend_i32_u(int32(uint32(cL)>>3)&cT|ax<<4)<<32
t=9
b:hn= *_i32(a,uint32(c)+8)
ay=t
u=hn&2147483647
r:cU=bn+ay
h=e+cU
cV=int32(*_i8(a,uint32(h)))
bt=cV&255
if 0<=cV{aB=1
Y=bt
goto s
}
cW=int32(*_i8(a,uint32(h)+1))
cX=cW&255
if 0<=cW{goto Q
}
cY=int32(*_i8(a,uint32(h)+2))
if 0<=cY{goto R
}
v=c+8
bu=int32(*_i8(a,uint32(h)))
if 0<=bu{goto S
}
cZ=255
c0=bu&cZ
c1=int32(*_i8(a,uint32(h)+1))
bv=c1&cZ
if 0<=c1{goto T
}
c2=int32(*_i8(a,uint32(h)+2))
ae=(c2&127|c0<<14)&2080895
if 0<=c2{goto U
}
c3=int32(*_i8(a,uint32(h)+3))
az=(bv<<14|c3&127)&2080895
if 0<=c3{goto V
}
c4=int32(*_u8(a,uint32(h)+4))
bw=c4|ae<<14
c5=base.I32_extend8_s(c4)
if 0<=c5{goto W
}
c6=int32(*_i8(a,uint32(h)+5))
bx=c6&255|az<<14
aA=az|ae<<7
if 0<=c6{goto X
}
c7=int32(*_i8(a,uint32(h)+6))
c8=c7&255|bw<<14
if 0<=c7{goto Y
}
da=int32(*_i8(a,uint32(h)+7))
db=da&255|bx<<14
dc=c8&2080895
if 0<=da{goto Z
}
ho=int32(*_u8(a,uint32(h)+8))
dd=15
*_i64(a,uint32(v))=base.I64_extend_i32_u(db<<8&532709120|(ho|dc<<(uint(dd)%32)))|base.I64_extend_i32_u(int32(uint32(c5)>>3)&dd|aA<<4)<<32
w=9
c:hp= *_i32(a,uint32(c)+8)
aB=w
Y=hp&2147483647
s:if base.B2i32(uint32(Y)<2001)&base.B2i32(uint32(u)<=2000)==0{goto aa
}
hq=Fn22857(m)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
if hq!=0{goto B
}
by=u*12+32
d=Fn22859(m,base.I64_extend_i32_u(by))
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
if d==0{goto B
}
de=cU+aB
if by!=0{goto ab
}
ac:ht=base.B2i32(bm!=16777471)
*_i32(a,uint32(d)+28)=u
df=1
*_i32(a,uint32(d))=df
*_i32(a,uint32(d)+24)=Y
x=e+de
y=d+8
bz=int32(*_i8(a,uint32(x)))
if 0<=bz{goto ad
}
dg=255
dh=bz&dg
di=int32(*_i8(a,uint32(x)+1))
bA=di&dg
if 0<=di{goto ae
}
dj=int32(*_i8(a,uint32(x)+2))
af=(dj&127|dh<<14)&2080895
if 0<=dj{goto af
}
dk=int32(*_i8(a,uint32(x)+3))
aC=(bA<<14|dk&127)&2080895
if 0<=dk{goto ag
}
dl=int32(*_u8(a,uint32(x)+4))
bB=dl|af<<14
dm=base.I32_extend8_s(dl)
if 0<=dm{goto ah
}
dn=int32(*_i8(a,uint32(x)+5))
bC=dn&255|aC<<14
aD=aC|af<<7
if 0<=dn{goto ai
}
do=int32(*_i8(a,uint32(x)+6))
dp=do&255|bB<<14
if 0<=do{goto aj
}
dr=int32(*_i8(a,uint32(x)+7))
ds=dr&255|bC<<14
dt=dp&2080895
if 0<=dr{goto ak
}
hu=int32(*_u8(a,uint32(x)+8))
du=15
*_i64(a,uint32(y))=base.I64_extend_i32_u(ds<<8&532709120|(hu|dt<<(uint(du)%32)))|base.I64_extend_i32_u(int32(uint32(dm)>>3)&du|aD<<4)<<32
z=9
d:if u!=0{goto al
}
gN=df
cq=0
gO=Y
hb=1
am:if gN!=0{goto an
}
gP=cq
ao:if gO!=0{goto ap
}
bg=cq
aq:if ht==0{goto ar
}
as:if bg==0{goto at
}
gQ= *_i32(a,uint32(d))
gR=1
*_i32(a,uint32(d))=gQ-gR
if gQ<=gR{goto au
}
av: *_i32(a,uint32(l0)+44)=bg
if bg!=267{f=0
goto q
}
aw:gW= *_i32(a,uint32(l0))
ie= *_i32(a,uint32(gW)+12)
*_i32(a,uint32(c))=ie
Fn24032(m,gW,9593015,c)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
f=0
q:il= *(*int32)(unsafe.Add(a,_consts[66]))
if il!=0{goto ax
}
ay:it= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[it].(func(*base.Module,int32))(m,ab)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
iv= *_i32(a,uint32(l0)+44)
if iv==0{goto az
}
cu=0
if f==cu{au=cu
goto p
}
gZ= *_i32(a,uint32(f))
g0=1
*_i32(a,uint32(f))=gZ-g0
if g0<gZ{au=cu
goto p
}
g1= *_i32(a,uint32(f)+28)
if 0<g1{goto aA
}
aB:iH= *(*int32)(unsafe.Add(a,_consts[66]))
if iH!=0{goto aC
}
aD:iP= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[iP].(func(*base.Module,int32))(m,f)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
au=0
p: *_i32(a,uint32(l0)+104)=au
A:g5=0
iR= *_i32(a,uint32(l0)+44)
if iR==g5{goto aE
}
g6=g5
aF:m.G0=c+16
return g6
C:base.Wasm_trap_unreachable()
for{}
a:return 0
D:bn=8
goto E
F:ay=1
u=bo
goto r
G:ay=2
u=bo<<7&16256|cD
goto r
H:ay=3
u=cD<<7&16256|bo<<14&2080768|cE
goto r
I: *_i64(a,uint32(s))=base.I64_extend_i32_u(bp)&255
t=1
goto b
J: *_i64(a,uint32(s))=base.I64_extend_i32_u(cG<<7&16256|bq)
t=2
goto b
K: *_i64(a,uint32(s))=base.I64_extend_i32_u(ad|bq<<7&16256)
t=3
goto b
L: *_i64(a,uint32(s))=base.I64_extend_i32_u(aw|ad<<7)
t=4
goto b
M: *_i64(a,uint32(s))=base.I64_extend_i32_u(br|aw<<7)|base.I64_extend_i32_u(int32(uint32(ad)>>18))<<32
t=5
goto b
N: *_i64(a,uint32(s))=base.I64_extend_i32_u(bs|br<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ax)>>18))<<32
t=6
goto b
O:cP=7
*_i64(a,uint32(s))=base.I64_extend_i32_u(cO&-266354561|bs<<(uint(cP)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(ax)>>11))<<32
t=cP
goto b
P: *_i64(a,uint32(s))=base.I64_extend_i32_u(cR&-266354561|cS<<7)|base.I64_extend_i32_u(int32(uint32(ax)>>4))<<32
t=8
goto b
Q:aB=2
Y=bt<<7&16256|cX
goto s
R:aB=3
Y=cX<<7&16256|bt<<14&2080768|cY
goto s
S: *_i64(a,uint32(v))=base.I64_extend_i32_u(bu)&255
w=1
goto c
T: *_i64(a,uint32(v))=base.I64_extend_i32_u(c0<<7&16256|bv)
w=2
goto c
U: *_i64(a,uint32(v))=base.I64_extend_i32_u(ae|bv<<7&16256)
w=3
goto c
V: *_i64(a,uint32(v))=base.I64_extend_i32_u(az|ae<<7)
w=4
goto c
W: *_i64(a,uint32(v))=base.I64_extend_i32_u(bw|az<<7)|base.I64_extend_i32_u(int32(uint32(ae)>>18))<<32
w=5
goto c
X: *_i64(a,uint32(v))=base.I64_extend_i32_u(bx|bw<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aA)>>18))<<32
w=6
goto c
Y:c9=7
*_i64(a,uint32(v))=base.I64_extend_i32_u(c8&-266354561|bx<<(uint(c9)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aA)>>11))<<32
w=c9
goto c
Z: *_i64(a,uint32(v))=base.I64_extend_i32_u(db&-266354561|dc<<7)|base.I64_extend_i32_u(int32(uint32(aA)>>4))<<32
w=8
goto c
B: *_i32(a,uint32(l0)+44)=7
f=0
goto q
at:gX=8
gY=int32(uint32((bl^base.I32_rotr(bl,int32(16)))&-16711936)>>(uint(gX)%32))^base.I32_rotr(bl,gX)
*_i32(a,uint32(l0)+44)=0
ih= *_i32(a,uint32(bj)+120)
if ih!=0{goto aG
}
aH:ij=Fn24011(m,bj,gY)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
*_i32(a,uint32(l0)+44)=ij
f=d
goto q
aa: *_i32(a,uint32(l0)+44)=267
goto aw
ab:base.MemoryFill(m,d,int32(0),by)
goto ac
ad: *_i64(a,uint32(y))=base.I64_extend_i32_u(bz)&255
z=1
goto d
ae: *_i64(a,uint32(y))=base.I64_extend_i32_u(dh<<7&16256|bA)
z=2
goto d
af: *_i64(a,uint32(y))=base.I64_extend_i32_u(af|bA<<7&16256)
z=3
goto d
ag: *_i64(a,uint32(y))=base.I64_extend_i32_u(aC|af<<7)
z=4
goto d
ah: *_i64(a,uint32(y))=base.I64_extend_i32_u(bB|aC<<7)|base.I64_extend_i32_u(int32(uint32(af)>>18))<<32
z=5
goto d
ai: *_i64(a,uint32(y))=base.I64_extend_i32_u(bC|bB<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aD)>>18))<<32
z=6
goto d
aj:dq=7
*_i64(a,uint32(y))=base.I64_extend_i32_u(dp&-266354561|bC<<(uint(dq)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aD)>>11))<<32
z=dq
goto d
ak: *_i64(a,uint32(y))=base.I64_extend_i32_u(ds&-266354561|dt<<7)|base.I64_extend_i32_u(int32(uint32(aD)>>4))<<32
z=8
goto d
al:aE=z+de
aF=Y
ac=0
ag=cz
aI:if cB<=aE{goto aJ
}
q=d+32+ag*12
i=aE+e
dv=int32(*_i8(a,uint32(i)))
aG=dv&255
if 0<=dv{goto aK
}
dw=int32(*_i8(a,uint32(i)+1))
dx=dw&255
if 0<=dw{goto aL
}
dz=int32(*_i8(a,uint32(i)+2))
if 0<=dz{goto aM
}
A=c+8
bD=int32(*_i8(a,uint32(i)))
if 0<=bD{goto aN
}
dB=255
dC=bD&dB
dD=int32(*_i8(a,uint32(i)+1))
bE=dD&dB
if 0<=dD{goto aO
}
dE=int32(*_i8(a,uint32(i)+2))
ah=(dE&127|dC<<14)&2080895
if 0<=dE{goto aP
}
dF=int32(*_i8(a,uint32(i)+3))
aH=(bE<<14|dF&127)&2080895
if 0<=dF{goto aQ
}
dG=int32(*_u8(a,uint32(i)+4))
bF=dG|ah<<14
dH=base.I32_extend8_s(dG)
if 0<=dH{goto aR
}
dI=int32(*_i8(a,uint32(i)+5))
bG=dI&255|aH<<14
aI=aH|ah<<7
if 0<=dI{goto aS
}
dJ=int32(*_i8(a,uint32(i)+6))
dK=dJ&255|bF<<14
if 0<=dJ{goto aT
}
dM=int32(*_i8(a,uint32(i)+7))
dN=dM&255|bG<<14
dO=dK&2080895
if 0<=dM{goto aU
}
hv=int32(*_u8(a,uint32(i)+8))
dP=15
*_i64(a,uint32(A))=base.I64_extend_i32_u(dN<<8&532709120|(hv|dO<<(uint(dP)%32)))|base.I64_extend_i32_u(int32(uint32(dH)>>3)&dP|aI<<4)<<32
B=9
e:hw= *_i32(a,uint32(c)+8)
dQ=hw&2147483647
*_i32(a,uint32(q))=dQ
aJ=dQ
aK=B
t:dR=aE+aK
j=e+dR
dS=int32(*_i8(a,uint32(j)))
bH=dS&255
if 0<=dS{aN=1
k=bH
goto u
}
dT=int32(*_i8(a,uint32(j)+1))
dU=dT&255
if 0<=dT{goto aV
}
dV=int32(*_i8(a,uint32(j)+2))
if 0<=dV{goto aW
}
C=c+8
bI=int32(*_i8(a,uint32(j)))
if 0<=bI{goto aX
}
dW=255
dX=bI&dW
dY=int32(*_i8(a,uint32(j)+1))
bJ=dY&dW
if 0<=dY{goto aY
}
dZ=int32(*_i8(a,uint32(j)+2))
ai=(dZ&127|dX<<14)&2080895
if 0<=dZ{goto aZ
}
d0=int32(*_i8(a,uint32(j)+3))
aL=(bJ<<14|d0&127)&2080895
if 0<=d0{goto a0
}
d1=int32(*_u8(a,uint32(j)+4))
bK=d1|ai<<14
d2=base.I32_extend8_s(d1)
if 0<=d2{goto a1
}
d3=int32(*_i8(a,uint32(j)+5))
bL=d3&255|aL<<14
aM=aL|ai<<7
if 0<=d3{goto a2
}
d4=int32(*_i8(a,uint32(j)+6))
d5=d4&255|bK<<14
if 0<=d4{goto a3
}
d7=int32(*_i8(a,uint32(j)+7))
d8=d7&255|bL<<14
d9=d5&2080895
if 0<=d7{goto a4
}
hx=int32(*_u8(a,uint32(j)+8))
ea=15
*_i64(a,uint32(C))=base.I64_extend_i32_u(d8<<8&532709120|(hx|d9<<(uint(ea)%32)))|base.I64_extend_i32_u(int32(uint32(d2)>>3)&ea|aM<<4)<<32
D=9
f:hy= *_i32(a,uint32(c)+8)
aN=D
k=hy&2147483647
u:if uint32(k)<uint32(aJ){goto a5
}
bM=aN+dR
hz=Fn22857(m)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
if hz==0{goto a6
}
a7:if k==0{goto a8
}
eb=7
a9:ec=0
*_i32(a,uint32(q)+8)=ec
bd=ec
be=eb
bf=aF-k
bi=ac
v:gN=bd
cq=be
gO=bf
hb=bi+1
goto am
aJ:bd=0
be=267
bf=aF
bi=ac
goto v
aK: *_i32(a,uint32(q))=aG
aJ=aG
aK=1
goto t
aL:dy=aG<<7&16256|dx
*_i32(a,uint32(q))=dy
aJ=dy
aK=2
goto t
aM:dA=dx<<7&16256|aG<<14&2080768|dz
*_i32(a,uint32(q))=dA
aJ=dA
aK=3
goto t
aN: *_i64(a,uint32(A))=base.I64_extend_i32_u(bD)&255
B=1
goto e
aO: *_i64(a,uint32(A))=base.I64_extend_i32_u(dC<<7&16256|bE)
B=2
goto e
aP: *_i64(a,uint32(A))=base.I64_extend_i32_u(ah|bE<<7&16256)
B=3
goto e
aQ: *_i64(a,uint32(A))=base.I64_extend_i32_u(aH|ah<<7)
B=4
goto e
aR: *_i64(a,uint32(A))=base.I64_extend_i32_u(bF|aH<<7)|base.I64_extend_i32_u(int32(uint32(ah)>>18))<<32
B=5
goto e
aS: *_i64(a,uint32(A))=base.I64_extend_i32_u(bG|bF<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aI)>>18))<<32
B=6
goto e
aT:dL=7
*_i64(a,uint32(A))=base.I64_extend_i32_u(dK&-266354561|bG<<(uint(dL)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aI)>>11))<<32
B=dL
goto e
aU: *_i64(a,uint32(A))=base.I64_extend_i32_u(dN&-266354561|dO<<7)|base.I64_extend_i32_u(int32(uint32(aI)>>4))<<32
B=8
goto e
aV:aN=2
k=bH<<7&16256|dU
goto u
aW:aN=3
k=dU<<7&16256|bH<<14&2080768|dV
goto u
aX: *_i64(a,uint32(C))=base.I64_extend_i32_u(bI)&255
D=1
goto f
aY: *_i64(a,uint32(C))=base.I64_extend_i32_u(dX<<7&16256|bJ)
D=2
goto f
aZ: *_i64(a,uint32(C))=base.I64_extend_i32_u(ai|bJ<<7&16256)
D=3
goto f
a0: *_i64(a,uint32(C))=base.I64_extend_i32_u(aL|ai<<7)
D=4
goto f
a1: *_i64(a,uint32(C))=base.I64_extend_i32_u(bK|aL<<7)|base.I64_extend_i32_u(int32(uint32(ai)>>18))<<32
D=5
goto f
a2: *_i64(a,uint32(C))=base.I64_extend_i32_u(bL|bK<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aM)>>18))<<32
D=6
goto f
a3:d6=7
*_i64(a,uint32(C))=base.I64_extend_i32_u(d5&-266354561|bL<<(uint(d6)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aM)>>11))<<32
D=d6
goto f
a4: *_i64(a,uint32(C))=base.I64_extend_i32_u(d8&-266354561|d9<<7)|base.I64_extend_i32_u(int32(uint32(aM)>>4))<<32
D=8
goto f
o:if ag!=0{goto ba
}
co=Z
bb:cp=aF-k
if ag==u-1{goto bc
}
at=co
bd:gL=base.B2i32(at==0)
if at!=0{bd=gL
be=at
bf=cp
bi=aa
goto v
}
gM=ag+1
if gM<u{aE=as
aF=cp
ac=aa
ag=gM
goto aI
}
bd=gL
be=at
bf=cp
bi=aa
goto v
a8: *_i64(a,uint32(q)+4)=0
as=bM
Z=0
aa=ac
goto o
be:ed=base.I32_wrap_i64(g8)
if ed!=0{goto bf
}
bg: *_i32(a,uint32(q)+4)=k
*_i32(a,uint32(q)+8)=bN
if k==0{as=bM
Z=0
aa=ac
goto o
}
aj=bM
av=ac
bO=0
ee=k
bh:ef=267
if cB<=aj{as=aj
Z=ef
aa=av
goto o
}
hC= *_i32(a,uint32(q)+8)
b=hC+bO
l=aj+e
eg=int32(*_i8(a,uint32(l)))
bP=eg&255
if 0<=eg{goto bi
}
eh=int32(*_i8(a,uint32(l)+1))
ei=eh&255
if 0<=eh{goto bj
}
ej=int32(*_i8(a,uint32(l)+2))
if 0<=ej{goto bk
}
E=c+8
bQ=int32(*_i8(a,uint32(l)))
if 0<=bQ{goto bl
}
ek=255
el=bQ&ek
em=int32(*_i8(a,uint32(l)+1))
bR=em&ek
if 0<=em{goto bm
}
en=int32(*_i8(a,uint32(l)+2))
ak=(en&127|el<<14)&2080895
if 0<=en{goto bn
}
eo=int32(*_i8(a,uint32(l)+3))
aO=(bR<<14|eo&127)&2080895
if 0<=eo{goto bo
}
ep=int32(*_u8(a,uint32(l)+4))
bS=ep|ak<<14
eq=base.I32_extend8_s(ep)
if 0<=eq{goto bp
}
er=int32(*_i8(a,uint32(l)+5))
bT=er&255|aO<<14
aP=aO|ak<<7
if 0<=er{goto bq
}
es=int32(*_i8(a,uint32(l)+6))
et=es&255|bS<<14
if 0<=es{goto br
}
ev=int32(*_i8(a,uint32(l)+7))
ew=ev&255|bT<<14
ex=et&2080895
if 0<=ev{goto bs
}
hD=int32(*_u8(a,uint32(l)+8))
ey=15
*_i64(a,uint32(E))=base.I64_extend_i32_u(ew<<8&532709120|(hD|ex<<(uint(ey)%32)))|base.I64_extend_i32_u(int32(uint32(eq)>>3)&ey|aP<<4)<<32
F=9
g:hE= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b))=hE&2147483647
aQ=F
w:ez=aj+aQ
n=e+ez
eA=int32(*_i8(a,uint32(n)))
aR=eA&255
if 0<=eA{goto bt
}
eB=int32(*_i8(a,uint32(n)+1))
eC=eB&255
if 0<=eB{goto bu
}
eE=int32(*_i8(a,uint32(n)+2))
if 0<=eE{goto bv
}
G=c+8
bU=int32(*_i8(a,uint32(n)))
if 0<=bU{goto bw
}
eG=255
eH=bU&eG
eI=int32(*_i8(a,uint32(n)+1))
bV=eI&eG
if 0<=eI{goto bx
}
eJ=int32(*_i8(a,uint32(n)+2))
al=(eJ&127|eH<<14)&2080895
if 0<=eJ{goto by
}
eK=int32(*_i8(a,uint32(n)+3))
aS=(bV<<14|eK&127)&2080895
if 0<=eK{goto bz
}
eL=int32(*_u8(a,uint32(n)+4))
bW=eL|al<<14
eM=base.I32_extend8_s(eL)
if 0<=eM{goto bA
}
eN=int32(*_i8(a,uint32(n)+5))
bX=eN&255|aS<<14
aT=aS|al<<7
if 0<=eN{goto bB
}
eO=int32(*_i8(a,uint32(n)+6))
eP=eO&255|bW<<14
if 0<=eO{goto bC
}
eR=int32(*_i8(a,uint32(n)+7))
eS=eR&255|bX<<14
eT=eP&2080895
if 0<=eR{goto bD
}
hF=int32(*_u8(a,uint32(n)+8))
eU=15
*_i64(a,uint32(G))=base.I64_extend_i32_u(eS<<8&532709120|(hF|eT<<(uint(eU)%32)))|base.I64_extend_i32_u(int32(uint32(eM)>>3)&eU|aT<<4)<<32
H=9
h:hG= *_i32(a,uint32(c)+8)
eV=hG&2147483647
*_i32(a,uint32(b+4))=eV
aU=H
aV=eV
x:eW=ez+aU
o=e+eW
eX=int32(*_i8(a,uint32(o)))
aW=eX&255
if 0<=eX{goto bE
}
eY=int32(*_i8(a,uint32(o)+1))
eZ=eY&255
if 0<=eY{goto bF
}
e1=int32(*_i8(a,uint32(o)+2))
if 0<=e1{goto bG
}
I=c+8
bY=int32(*_i8(a,uint32(o)))
if 0<=bY{goto bH
}
e3=255
e4=bY&e3
e5=int32(*_i8(a,uint32(o)+1))
bZ=e5&e3
if 0<=e5{goto bI
}
e6=int32(*_i8(a,uint32(o)+2))
am=(e6&127|e4<<14)&2080895
if 0<=e6{goto bJ
}
e7=int32(*_i8(a,uint32(o)+3))
aX=(bZ<<14|e7&127)&2080895
if 0<=e7{goto bK
}
e8=int32(*_u8(a,uint32(o)+4))
b0=e8|am<<14
e9=base.I32_extend8_s(e8)
if 0<=e9{goto bL
}
fa=int32(*_i8(a,uint32(o)+5))
b1=fa&255|aX<<14
aY=aX|am<<7
if 0<=fa{goto bM
}
fb=int32(*_i8(a,uint32(o)+6))
fc=fb&255|b0<<14
if 0<=fb{goto bN
}
fe=int32(*_i8(a,uint32(o)+7))
ff=fe&255|b1<<14
fg=fc&2080895
if 0<=fe{goto bO
}
hH=int32(*_u8(a,uint32(o)+8))
fh=15
*_i64(a,uint32(I))=base.I64_extend_i32_u(ff<<8&532709120|(hH|fg<<(uint(fh)%32)))|base.I64_extend_i32_u(int32(uint32(e9)>>3)&fh|aY<<4)<<32
J=9
i:hI= *_i32(a,uint32(c)+8)
fi=hI&2147483647
*_i32(a,uint32(b+8))=fi
aZ=fi
a0=J
y:b2=eW+a0
if bm!=16777471{goto bP
}
K=b2+e
L=b+16
b3=int32(*_i8(a,uint32(K)))
if 0<=b3{goto bQ
}
fj=255
fk=b3&fj
fl=int32(*_i8(a,uint32(K)+1))
b4=fl&fj
if 0<=fl{goto bR
}
fm=int32(*_i8(a,uint32(K)+2))
an=(fm&127|fk<<14)&2080895
if 0<=fm{goto bS
}
fn=int32(*_i8(a,uint32(K)+3))
a1=(b4<<14|fn&127)&2080895
if 0<=fn{goto bT
}
fo=int32(*_u8(a,uint32(K)+4))
b5=fo|an<<14
fp=base.I32_extend8_s(fo)
if 0<=fp{goto bU
}
fq=int32(*_i8(a,uint32(K)+5))
b6=fq&255|a1<<14
a2=a1|an<<7
if 0<=fq{goto bV
}
fr=int32(*_i8(a,uint32(K)+6))
fs=fr&255|b5<<14
if 0<=fr{goto bW
}
fu=int32(*_i8(a,uint32(K)+7))
fv=fu&255|b6<<14
fw=fs&2080895
if 0<=fu{goto bX
}
hJ=int32(*_u8(a,uint32(K)+8))
fx=15
*_i64(a,uint32(L))=base.I64_extend_i32_u(fv<<8&532709120|(hJ|fw<<(uint(fx)%32)))|base.I64_extend_i32_u(int32(uint32(fp)>>3)&fx|a2<<4)<<32
N=9
j:fy=N+b2
O=fy+e
r=b+24
b7=int32(*_i8(a,uint32(O)))
if 0<=b7{goto bY
}
fz=255
fA=b7&fz
fB=int32(*_i8(a,uint32(O)+1))
b8=fB&fz
if 0<=fB{goto bZ
}
fC=int32(*_i8(a,uint32(O)+2))
ao=(fC&127|fA<<14)&2080895
if 0<=fC{goto b0
}
fD=int32(*_i8(a,uint32(O)+3))
a3=(b8<<14|fD&127)&2080895
if 0<=fD{goto b1
}
fE=int32(*_u8(a,uint32(O)+4))
b9=fE|ao<<14
fF=base.I32_extend8_s(fE)
if 0<=fF{goto b2
}
fG=int32(*_i8(a,uint32(O)+5))
ca=fG&255|a3<<14
a4=a3|ao<<7
if 0<=fG{goto b3
}
fH=int32(*_i8(a,uint32(O)+6))
fI=fH&255|b9<<14
if 0<=fH{goto b4
}
fK=int32(*_i8(a,uint32(O)+7))
fL=fK&255|ca<<14
fM=fI&2080895
if 0<=fK{goto b5
}
hK=int32(*_u8(a,uint32(O)+8))
fN=15
*_i64(a,uint32(r))=base.I64_extend_i32_u(fL<<8&532709120|(hK|fM<<(uint(fN)%32)))|base.I64_extend_i32_u(int32(uint32(fF)>>3)&fN|a4<<4)<<32
P=9
k:fO=P+fy
p=e+fO
fP=int32(*_i8(a,uint32(p)))
cb=fP&255
if 0<=fP{goto b6
}
fQ=int32(*_i8(a,uint32(p)+1))
fR=fQ&255
if 0<=fQ{goto b7
}
fS=int32(*_i8(a,uint32(p)+2))
if 0<=fS{goto b8
}
Q=c+8
cc=int32(*_i8(a,uint32(p)))
if 0<=cc{goto b9
}
fT=255
fU=cc&fT
fV=int32(*_i8(a,uint32(p)+1))
cd=fV&fT
if 0<=fV{goto ca
}
fW=int32(*_i8(a,uint32(p)+2))
ap=(fW&127|fU<<14)&2080895
if 0<=fW{goto cb
}
fX=int32(*_i8(a,uint32(p)+3))
a5=(cd<<14|fX&127)&2080895
if 0<=fX{goto cc
}
fY=int32(*_u8(a,uint32(p)+4))
ce=fY|ap<<14
fZ=base.I32_extend8_s(fY)
if 0<=fZ{goto cd
}
f0=int32(*_i8(a,uint32(p)+5))
cf=f0&255|a5<<14
a6=a5|ap<<7
if 0<=f0{goto ce
}
f1=int32(*_i8(a,uint32(p)+6))
f2=f1&255|ce<<14
if 0<=f1{goto cf
}
f4=int32(*_i8(a,uint32(p)+7))
f5=f4&255|cf<<14
f6=f2&2080895
if 0<=f4{goto cg
}
hL=int32(*_u8(a,uint32(p)+8))
f7=15
*_i64(a,uint32(Q))=base.I64_extend_i32_u(f5<<8&532709120|(hL|f6<<(uint(f7)%32)))|base.I64_extend_i32_u(int32(uint32(fZ)>>3)&f7|a6<<4)<<32
R=9
l:hM= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b+32))=hM&2147483647
a7=R
z:f8=fO+a7
S=f8+e
T=b+40
cg=int32(*_i8(a,uint32(S)))
if 0<=cg{goto ch
}
f9=255
ga=cg&f9
gb=int32(*_i8(a,uint32(S)+1))
ch=gb&f9
if 0<=gb{goto ci
}
gc=int32(*_i8(a,uint32(S)+2))
aq=(gc&127|ga<<14)&2080895
if 0<=gc{goto cj
}
gd=int32(*_i8(a,uint32(S)+3))
a8=(ch<<14|gd&127)&2080895
if 0<=gd{goto ck
}
ge=int32(*_u8(a,uint32(S)+4))
ci=ge|aq<<14
gf=base.I32_extend8_s(ge)
if 0<=gf{goto cl
}
gg=int32(*_i8(a,uint32(S)+5))
cj=gg&255|a8<<14
a9=a8|aq<<7
if 0<=gg{goto cm
}
gh=int32(*_i8(a,uint32(S)+6))
gi=gh&255|ci<<14
if 0<=gh{goto cn
}
gk=int32(*_i8(a,uint32(S)+7))
gl=gk&255|cj<<14
gm=gi&2080895
if 0<=gk{goto co
}
hN=int32(*_u8(a,uint32(S)+8))
gn=15
*_i64(a,uint32(T))=base.I64_extend_i32_u(gl<<8&532709120|(hN|gm<<(uint(gn)%32)))|base.I64_extend_i32_u(int32(uint32(gf)>>3)&gn|a9<<4)<<32
U=9
m:gp=U+f8
V=gp+e
W=b+48
ck=int32(*_i8(a,uint32(V)))
if 0<=ck{goto cp
}
gq=255
gr=ck&gq
gs=int32(*_i8(a,uint32(V)+1))
cl=gs&gq
if 0<=gs{goto cq
}
gt=int32(*_i8(a,uint32(V)+2))
ar=(gt&127|gr<<14)&2080895
if 0<=gt{goto cr
}
gu=int32(*_i8(a,uint32(V)+3))
ba=(cl<<14|gu&127)&2080895
if 0<=gu{goto cs
}
gv=int32(*_u8(a,uint32(V)+4))
cm=gv|ar<<14
gw=base.I32_extend8_s(gv)
if 0<=gw{goto ct
}
gx=int32(*_i8(a,uint32(V)+5))
cn=gx&255|ba<<14
bb=ba|ar<<7
if 0<=gx{goto cu
}
gy=int32(*_i8(a,uint32(V)+6))
gz=gy&255|cm<<14
if 0<=gy{goto cv
}
gB=int32(*_i8(a,uint32(V)+7))
gC=gB&255|cn<<14
gD=gz&2080895
if 0<=gB{goto cw
}
hO=int32(*_u8(a,uint32(V)+8))
gE=15
*_i64(a,uint32(W))=base.I64_extend_i32_u(gC<<8&532709120|(hO|gD<<(uint(gE)%32)))|base.I64_extend_i32_u(int32(uint32(gw)>>3)&gE|bb<<4)<<32
X=9
n:g9= *_i64(a,uint32(r))
if uint64(g9)<uint64(av){goto cx
}
ha=g9
cy:hP= *_i32(a,uint32(b+8))
hQ= *_i32(a,uint32(b+4))
bc=X+gp
gF=hP
bh=ha
gG=hQ
cz:if gF<gG{as=bc
Z=ef
aa=bh
goto o
}
gH=ee-1
if gH!=0{aj=bc
av=bh
bO=bO+56
ee=gH
goto bh
}
as=bc
Z=0
aa=bh
goto o
a5:eb=267
goto a9
a6:g8=base.I64_extend_i32_u(k)*56
bN=Fn22859(m,g8)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
if bN!=0{goto be
}
goto a7
bf:base.MemoryFill(m,bN,int32(0),ed)
goto bg
bi: *_i32(a,uint32(b))=bP
aQ=1
goto w
bj: *_i32(a,uint32(b))=bP<<7&16256|ei
aQ=2
goto w
bk: *_i32(a,uint32(b))=ei<<7&16256|bP<<14&2080768|ej
aQ=3
goto w
bl: *_i64(a,uint32(E))=base.I64_extend_i32_u(bQ)&255
F=1
goto g
bm: *_i64(a,uint32(E))=base.I64_extend_i32_u(el<<7&16256|bR)
F=2
goto g
bn: *_i64(a,uint32(E))=base.I64_extend_i32_u(ak|bR<<7&16256)
F=3
goto g
bo: *_i64(a,uint32(E))=base.I64_extend_i32_u(aO|ak<<7)
F=4
goto g
bp: *_i64(a,uint32(E))=base.I64_extend_i32_u(bS|aO<<7)|base.I64_extend_i32_u(int32(uint32(ak)>>18))<<32
F=5
goto g
bq: *_i64(a,uint32(E))=base.I64_extend_i32_u(bT|bS<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aP)>>18))<<32
F=6
goto g
br:eu=7
*_i64(a,uint32(E))=base.I64_extend_i32_u(et&-266354561|bT<<(uint(eu)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aP)>>11))<<32
F=eu
goto g
bs: *_i64(a,uint32(E))=base.I64_extend_i32_u(ew&-266354561|ex<<7)|base.I64_extend_i32_u(int32(uint32(aP)>>4))<<32
F=8
goto g
bt: *_i32(a,uint32(b+4))=aR
aU=1
aV=aR
goto x
bu:eD=aR<<7&16256|eC
*_i32(a,uint32(b+4))=eD
aU=2
aV=eD
goto x
bv:eF=eC<<7&16256|aR<<14&2080768|eE
*_i32(a,uint32(b+4))=eF
aU=3
aV=eF
goto x
bw: *_i64(a,uint32(G))=base.I64_extend_i32_u(bU)&255
H=1
goto h
bx: *_i64(a,uint32(G))=base.I64_extend_i32_u(eH<<7&16256|bV)
H=2
goto h
by: *_i64(a,uint32(G))=base.I64_extend_i32_u(al|bV<<7&16256)
H=3
goto h
bz: *_i64(a,uint32(G))=base.I64_extend_i32_u(aS|al<<7)
H=4
goto h
bA: *_i64(a,uint32(G))=base.I64_extend_i32_u(bW|aS<<7)|base.I64_extend_i32_u(int32(uint32(al)>>18))<<32
H=5
goto h
bB: *_i64(a,uint32(G))=base.I64_extend_i32_u(bX|bW<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aT)>>18))<<32
H=6
goto h
bC:eQ=7
*_i64(a,uint32(G))=base.I64_extend_i32_u(eP&-266354561|bX<<(uint(eQ)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aT)>>11))<<32
H=eQ
goto h
bD: *_i64(a,uint32(G))=base.I64_extend_i32_u(eS&-266354561|eT<<7)|base.I64_extend_i32_u(int32(uint32(aT)>>4))<<32
H=8
goto h
bE: *_i32(a,uint32(b+8))=aW
aZ=aW
a0=1
goto y
bF:e0=aW<<7&16256|eZ
*_i32(a,uint32(b+8))=e0
aZ=e0
a0=2
goto y
bG:e2=eZ<<7&16256|aW<<14&2080768|e1
*_i32(a,uint32(b+8))=e2
aZ=e2
a0=3
goto y
bH: *_i64(a,uint32(I))=base.I64_extend_i32_u(bY)&255
J=1
goto i
bI: *_i64(a,uint32(I))=base.I64_extend_i32_u(e4<<7&16256|bZ)
J=2
goto i
bJ: *_i64(a,uint32(I))=base.I64_extend_i32_u(am|bZ<<7&16256)
J=3
goto i
bK: *_i64(a,uint32(I))=base.I64_extend_i32_u(aX|am<<7)
J=4
goto i
bL: *_i64(a,uint32(I))=base.I64_extend_i32_u(b0|aX<<7)|base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
J=5
goto i
bM: *_i64(a,uint32(I))=base.I64_extend_i32_u(b1|b0<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aY)>>18))<<32
J=6
goto i
bN:fd=7
*_i64(a,uint32(I))=base.I64_extend_i32_u(fc&-266354561|b1<<(uint(fd)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aY)>>11))<<32
J=fd
goto i
bO: *_i64(a,uint32(I))=base.I64_extend_i32_u(ff&-266354561|fg<<7)|base.I64_extend_i32_u(int32(uint32(aY)>>4))<<32
J=8
goto i
bP:bc=b2
gF=aZ
bh=av
gG=aV
goto cz
bQ: *_i64(a,uint32(L))=base.I64_extend_i32_u(b3)&255
N=1
goto j
bR: *_i64(a,uint32(L))=base.I64_extend_i32_u(fk<<7&16256|b4)
N=2
goto j
bS: *_i64(a,uint32(L))=base.I64_extend_i32_u(an|b4<<7&16256)
N=3
goto j
bT: *_i64(a,uint32(L))=base.I64_extend_i32_u(a1|an<<7)
N=4
goto j
bU: *_i64(a,uint32(L))=base.I64_extend_i32_u(b5|a1<<7)|base.I64_extend_i32_u(int32(uint32(an)>>18))<<32
N=5
goto j
bV: *_i64(a,uint32(L))=base.I64_extend_i32_u(b6|b5<<7&266354560)|base.I64_extend_i32_u(int32(uint32(a2)>>18))<<32
N=6
goto j
bW:ft=7
*_i64(a,uint32(L))=base.I64_extend_i32_u(fs&-266354561|b6<<(uint(ft)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(a2)>>11))<<32
N=ft
goto j
bX: *_i64(a,uint32(L))=base.I64_extend_i32_u(fv&-266354561|fw<<7)|base.I64_extend_i32_u(int32(uint32(a2)>>4))<<32
N=8
goto j
bY: *_i64(a,uint32(r))=base.I64_extend_i32_u(b7)&255
P=1
goto k
bZ: *_i64(a,uint32(r))=base.I64_extend_i32_u(fA<<7&16256|b8)
P=2
goto k
b0: *_i64(a,uint32(r))=base.I64_extend_i32_u(ao|b8<<7&16256)
P=3
goto k
b1: *_i64(a,uint32(r))=base.I64_extend_i32_u(a3|ao<<7)
P=4
goto k
b2: *_i64(a,uint32(r))=base.I64_extend_i32_u(b9|a3<<7)|base.I64_extend_i32_u(int32(uint32(ao)>>18))<<32
P=5
goto k
b3: *_i64(a,uint32(r))=base.I64_extend_i32_u(ca|b9<<7&266354560)|base.I64_extend_i32_u(int32(uint32(a4)>>18))<<32
P=6
goto k
b4:fJ=7
*_i64(a,uint32(r))=base.I64_extend_i32_u(fI&-266354561|ca<<(uint(fJ)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(a4)>>11))<<32
P=fJ
goto k
b5: *_i64(a,uint32(r))=base.I64_extend_i32_u(fL&-266354561|fM<<7)|base.I64_extend_i32_u(int32(uint32(a4)>>4))<<32
P=8
goto k
b6: *_i32(a,uint32(b+32))=cb
a7=1
goto z
b7: *_i32(a,uint32(b+32))=cb<<7&16256|fR
a7=2
goto z
b8: *_i32(a,uint32(b+32))=fR<<7&16256|cb<<14&2080768|fS
a7=3
goto z
b9: *_i64(a,uint32(Q))=base.I64_extend_i32_u(cc)&255
R=1
goto l
ca: *_i64(a,uint32(Q))=base.I64_extend_i32_u(fU<<7&16256|cd)
R=2
goto l
cb: *_i64(a,uint32(Q))=base.I64_extend_i32_u(ap|cd<<7&16256)
R=3
goto l
cc: *_i64(a,uint32(Q))=base.I64_extend_i32_u(a5|ap<<7)
R=4
goto l
cd: *_i64(a,uint32(Q))=base.I64_extend_i32_u(ce|a5<<7)|base.I64_extend_i32_u(int32(uint32(ap)>>18))<<32
R=5
goto l
ce: *_i64(a,uint32(Q))=base.I64_extend_i32_u(cf|ce<<7&266354560)|base.I64_extend_i32_u(int32(uint32(a6)>>18))<<32
R=6
goto l
cf:f3=7
*_i64(a,uint32(Q))=base.I64_extend_i32_u(f2&-266354561|cf<<(uint(f3)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(a6)>>11))<<32
R=f3
goto l
cg: *_i64(a,uint32(Q))=base.I64_extend_i32_u(f5&-266354561|f6<<7)|base.I64_extend_i32_u(int32(uint32(a6)>>4))<<32
R=8
goto l
ch: *_i64(a,uint32(T))=base.I64_extend_i32_u(cg)&255
U=1
goto m
ci: *_i64(a,uint32(T))=base.I64_extend_i32_u(ga<<7&16256|ch)
U=2
goto m
cj: *_i64(a,uint32(T))=base.I64_extend_i32_u(aq|ch<<7&16256)
U=3
goto m
ck: *_i64(a,uint32(T))=base.I64_extend_i32_u(a8|aq<<7)
U=4
goto m
cl: *_i64(a,uint32(T))=base.I64_extend_i32_u(ci|a8<<7)|base.I64_extend_i32_u(int32(uint32(aq)>>18))<<32
U=5
goto m
cm: *_i64(a,uint32(T))=base.I64_extend_i32_u(cj|ci<<7&266354560)|base.I64_extend_i32_u(int32(uint32(a9)>>18))<<32
U=6
goto m
cn:gj=7
*_i64(a,uint32(T))=base.I64_extend_i32_u(gi&-266354561|cj<<(uint(gj)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(a9)>>11))<<32
U=gj
goto m
co: *_i64(a,uint32(T))=base.I64_extend_i32_u(gl&-266354561|gm<<7)|base.I64_extend_i32_u(int32(uint32(a9)>>4))<<32
U=8
goto m
cp: *_i64(a,uint32(W))=base.I64_extend_i32_u(ck)&255
X=1
goto n
cq: *_i64(a,uint32(W))=base.I64_extend_i32_u(gr<<7&16256|cl)
X=2
goto n
cr: *_i64(a,uint32(W))=base.I64_extend_i32_u(ar|cl<<7&16256)
X=3
goto n
cs: *_i64(a,uint32(W))=base.I64_extend_i32_u(ba|ar<<7)
X=4
goto n
ct: *_i64(a,uint32(W))=base.I64_extend_i32_u(cm|ba<<7)|base.I64_extend_i32_u(int32(uint32(ar)>>18))<<32
X=5
goto n
cu: *_i64(a,uint32(W))=base.I64_extend_i32_u(cn|cm<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bb)>>18))<<32
X=6
goto n
cv:gA=7
*_i64(a,uint32(W))=base.I64_extend_i32_u(gz&-266354561|cn<<(uint(gA)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bb)>>11))<<32
X=gA
goto n
cw: *_i64(a,uint32(W))=base.I64_extend_i32_u(gC&-266354561|gD<<7)|base.I64_extend_i32_u(int32(uint32(bb)>>4))<<32
X=8
goto n
cx:ha=av
goto cy
ba:hR= *_i32(a,uint32(q-12))
if hR!=0{goto cA
}
gI=Z
cB:if k!=0{goto cC
}
gJ=gI
cD:co=gJ
goto bb
cA:gI=267
goto cB
cC:gJ=Z
goto cD
bc:hS= *_i32(a,uint32(q))
if hS!=0{goto cE
}
gK=co
cF:at=gK
goto bd
cE:gK=267
goto cF
an:gP=267
goto ao
ap:bg=gP
goto aq
ar: *_i64(a,uint32(d)+16)=hb
goto as
au:gS= *_i32(a,uint32(d)+28)
if 0<gS{goto cG
}
cH:h4= *(*int32)(unsafe.Add(a,_consts[66]))
if h4!=0{goto cI
}
cJ:ic= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[ic].(func(*base.Module,int32))(m,d)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
goto av
cG:gT=0
gU=gS
cr=d+40
cK:cs= *_i32(a,uint32(cr))
if cs!=0{goto cL
}
ct=gU
cM:gV=gT+1
if gV<ct{gT=gV
gU=ct
cr=cr+12
goto cK
}
goto cH
cL:hT= *(*int32)(unsafe.Add(a,_consts[66]))
if hT!=0{goto cN
}
cO:h1= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[h1].(func(*base.Module,int32))(m,cs)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
h3= *_i32(a,uint32(d)+28)
ct=h3
goto cM
cN:hU= *(*int32)(unsafe.Add(a,_consts[68]))
hV=m.T0[hU].(func(*base.Module,int32)int32)(m,cs)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
hX=28166848
hY= *(*int32)(unsafe.Add(a,_consts[69]))
*(*int32)(unsafe.Add(a,_consts[69]))=hY-hV
hZ=28166884
h0= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=h0-1
goto cO
cI:h5= *(*int32)(unsafe.Add(a,_consts[68]))
h6=m.T0[h5].(func(*base.Module,int32)int32)(m,d)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
h8=28166848
h9= *(*int32)(unsafe.Add(a,_consts[69]))
*(*int32)(unsafe.Add(a,_consts[69]))=h9-h6
ia=28166884
ib= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=ib-1
goto cJ
aG:ii= *_i32(a,uint32(bj)+116)
if ii==gY{f=d
goto q
}
goto aH
ax:im= *(*int32)(unsafe.Add(a,_consts[68]))
in=m.T0[im].(func(*base.Module,int32)int32)(m,ab)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
ip=28166848
iq= *(*int32)(unsafe.Add(a,_consts[69]))
*(*int32)(unsafe.Add(a,_consts[69]))=iq-in
ir=28166884
is= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=is-1
goto ay
az:au=f
goto p
aA:g2=g1
cv=f+40
g3=0
cP:cw= *_i32(a,uint32(cv))
if cw!=0{goto cQ
}
cx=g2
cR:g4=g3+1
if g4<cx{g2=cx
cv=cv+12
g3=g4
goto cP
}
goto aB
cQ:iw= *(*int32)(unsafe.Add(a,_consts[66]))
if iw!=0{goto cS
}
cT:iE= *(*int32)(unsafe.Add(a,_consts[67]))
m.T0[iE].(func(*base.Module,int32))(m,cw)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
iG= *_i32(a,uint32(f)+28)
cx=iG
goto cR
cS:ix= *(*int32)(unsafe.Add(a,_consts[68]))
iy=m.T0[ix].(func(*base.Module,int32)int32)(m,cw)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
iA=28166848
iB= *(*int32)(unsafe.Add(a,_consts[69]))
*(*int32)(unsafe.Add(a,_consts[69]))=iB-iy
iC=28166884
iD= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=iD-1
goto cT
aC:iI= *(*int32)(unsafe.Add(a,_consts[68]))
iJ=m.T0[iI].(func(*base.Module,int32)int32)(m,f)
a=m.M
iK=m.ExcPending
if iK!=0{goto a
}
iL=28166848
iM= *(*int32)(unsafe.Add(a,_consts[69]))
*(*int32)(unsafe.Add(a,_consts[69]))=iM-iJ
iN=28166884
iO= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=iO-1
goto aD
aE:cy= *_i32(a,uint32(l0)+104)
iS= *_i32(a,uint32(cy))
*_i32(a,uint32(cy))=iS+1
g6=cy
goto aF
}
func Fn27114(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aX,cy,b,cz,cA,ak,cB,al,aY,aZ,y,am,cC,cD,cE,a0 int32
var a1,a2,a3,z,R,cF,cG,cH,a4,S,cI,cJ,cK,T,cL,cM int32
var cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,A,a5,a6,cY,e int32
var a7,an,a8,ao,a9,B,C,cZ,c0,c1,c2,ap,c3,c4,c5,ba int32
var c6,c7,c8,c9,da,k,l,D,aq,db,dc,n,dd,bb,de,bc int32
var df,dg,dh,bd,di,be,bf,dj,bg,ar,dk,as,bh,bi,dl,dm int32
var dn,U,bj,bk,bl,do,dp,o,at,dq,bm,dr,ds,dt,du,E int32
var V,bn,bo,dv,bp,dw,p,dx,au,av,bq,aw,dy,dz,dA,br int32
var f,bs,ax,q,W,ay,dB,dC,bt,bu,bv,bw,c,az,r,dD int32
var bx,by,aA,F,X,Y,bz,bA,dE,g,bB,G,dF,dG,dH,dI int32
var dJ,bC,aB,bD,H,I,dK,dL,dM,dN,aC,dO,dP,dQ,bE,dR int32
var dS,dT,bF,dU,dV,dW,dX,dY,bG,bH,dZ,aD,bI,bJ,d0,d1 int32
var aE,d2,d3,d4,bK,d5,s,Z,d6,d7,d8,d9,ea,eb,ec,bL int32
var bM,aF,bN,bO,bP,bQ,ed,ee,ef,eg,aa,J,eh,aG,bR,bS int32
var ei,ej,ek,bT,bU,bV,el,em,t,en,bW,bX,eo,ep,eq,er int32
var h,ab,bY,aH,bZ,b0,es,b1,et,K,ac,ad,eu,ev,ew,b2 int32
var i,b3,aI,u,ae,aJ,ex,ey,b4,b5,b6,b7,v,d,aK,ez int32
var b8,b9,L,aL,af,ag,ca,cb,eA,j,cc,N,eB,eC,eD,eE int32
var eF,cd,aM,ce,O,P,eG,eH,eI,eJ,aN,eK,eL,eM,cf,eN int32
var eO,eP,cg,eQ,eR,eS,eT,eU,ch,eV,ci,aO,cj,ck,eW,eX int32
var aP,eY,eZ,e0,cl,e1,w,ah,e2,e3,e4,e5,e6,e7,e8,cm int32
var cn,aQ,co,cp,cq,cr,e9,fa,cs,fb,ct,cu,fc,fd,ai,fe int32
var aR,aS,cv,aT,cw,Q,aj,aU,aV,ff,cx,aW,fg,fh,fi,fj int32
var fk,fl int32
var x int64
_=dx
aX=0
cy=m.G0
b=cy-304
m.G0=b
cz= *_i32(a,uint32(l0)+uint32(_consts[71]))
cA=int32(*_u8(a,uint32(cz)+77))
if cA!=0{goto u
}
ak=3
v:cB= *_i32(a,uint32(l1)+4048)
al= *_i32(a,uint32(cB))
aY= *_i32(a,uint32(l1)+4)
aZ= *_i32(a,uint32(l1))
y=aX
am=l1+4096
w:cC=int32(*_i8(a,uint32(al)+17))
if uint32(base.B2i32(0<cC))<uint32(y){goto x
}
A=int32(*_i8(a,uint32(y+(al+16))))
if 0<A{goto y
}
z:y=y+1
am=am+4
goto w
u:ak=1
goto v
A:c8=int32(*_u8(a,uint32(al)+24))
if c8==1{goto B
}
C:m.G0=b+304
return
c:goto A
x:cD= *_i32(a,uint32(l0)+uint32(_consts[71]))
cE=int32(*_u8(a,uint32(cD)+77))
if cE!=0{goto D
}
a0=4008
E:a1=l1+16
a2=2
a3=0
z=a3
R=a3
F:if z==a0{goto c
}
if z!=0{goto G
}
H:cG= *_i32(a,uint32(l1)+4048)
cH= *_i32(a,uint32(cG))
a4=0
S=l1+z
cI=int32(*_u8(a,uint32(S+132)))
cJ=int32(*_u8(a,uint32(S+133)))
Fn27120(m,l0,l1,R,cH,a4,cI,cJ,aY<<(uint(a2)%32),aZ<<(uint(a2)%32))
a=m.M
cK= *_i32(a,uint32(l1)+4048)
T= *_i32(a,uint32(cK))
cL=int32(*_i8(a,uint32(T)+16))
if cL<=a4{goto a
}
cM=int32(*_u8(a,uint32(T)+17))
if cM!=0{goto a
}
cN=int32(*_u8(a,uint32(T)))
if uint32((cN-10)&255)<249{goto a
}
cO=int32(*_u8(a,uint32(T)+2))
if uint32((cO-17)&255)<252{goto a
}
cP= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+144)=cP
cQ= *_i32(a,uint32(l1)+1364)
*_i32(a,uint32(b)+148)=cQ
cR= *_i32(a,uint32(l1)+2700)
*_i32(a,uint32(b)+152)=cR
cS= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(b)+156)=cS
cT= *_i32(a,uint32(l1)+1380)
*_i32(a,uint32(b)+160)=cT
cU= *_i32(a,uint32(l1)+2716)
*_i32(a,uint32(b)+164)=cU
cV= *_i32(a,uint32(S+28))
cW= *_i32(a,uint32(S+44))
Fn26808(m,l0,l1,cV,cW,b+144,R,l2)
a=m.M
cX=m.ExcPending
if cX!=0{goto b
}
a:z=z+1336
R=R+1
goto F
D:a0=1336
goto E
G:cF=int32(*_u8(a,uint32(l1)+12))
if cF!=1{goto c
}
goto H
b:return
y:a5=0
if 7<uint32((A-1)&255){e=a5
goto d
}
a6= *_i32(a,uint32(l0+A<<2+216))
if a6== -1{e=a5
goto d
}
cY= *_i32(a,uint32(l0+a6<<2+396))
e=cY
d:if 7<uint32((A-1)&255){goto e
}
a7= *_i32(a,uint32(l0+A<<2+216))
if a7== -1{goto e
}
an=l0+a7<<4+268
I: *_i32(a,uint32(am))=an
if e+1228==0{goto f
}
a8=0
if a8<ak{goto J
}
ao=a8
K:if 3<=ao{goto L
}
a9=ao
M:B=0
C=l1+24
N:if B==a9<<2{goto f
}
cZ= *_i32(a,uint32(l1)+4048)
c0= *_i32(a,uint32(cZ))
c1=int32(*_u8(a,uint32(c0)))
c2= *_i32(a,uint32(B+(e+1268)))
ap=base.B2i32(B!=0)<<2
c3= *_i32(a,uint32(e+1244+ap))
c4= *_i32(a,uint32(ap+(e+1252)))
c5= *_i32(a,uint32(ap+(e+1260)))
ba=4
c6= *_i32(a,uint32(C-ba))
c7= *_i32(a,uint32(C))
Fn26793(m,C+y*20+24,c1,c2,c3,c4,c5,aZ,aY,an,c6,c7)
a=m.M
B=B+ba
C=C+1336
goto N
e:an=0
goto I
f:goto z
J:ao=ak
goto K
L:a9=3
goto M
B:c9= *_i32(a,uint32(l0)+uint32(_consts[71]))
da=int32(*_u8(a,uint32(c9)+77))
k= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(b)+88)=k
x= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(b)+80)=x
*_i32(a,uint32(b)+72)=k
*_i64(a,uint32(b)+64)=x
*_i32(a,uint32(b)+56)=k
*_i64(a,uint32(b)+48)=x
*_i32(a,uint32(b)+40)=k
*_i64(a,uint32(b)+32)=x
*_i32(a,uint32(b)+24)=k
*_i64(a,uint32(b)+16)=x
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=x
l=b+104
D=b+92
aq= *_i32(a,uint32(l1)+uint32(_consts[74]))
db= *_i32(a,uint32(l1)+uint32(_consts[75]))
dc=int32(*_u8(a,uint32(db)+140))
if dc&8!=0{goto O
}
*_i32(a,uint32(l))=aq
bd=16384
*_i32(a,uint32(l)+4)=aq+bd
di= *_i32(a,uint32(l1)+uint32(_consts[74]))
be=32768
*_i32(a,uint32(l)+8)=di+be
bf= *_i32(a,uint32(l1)+uint32(_consts[76]))
*_i32(a,uint32(D))=bf
*_i32(a,uint32(D)+4)=bf+bd
dj= *_i32(a,uint32(l1)+uint32(_consts[76]))
bg=dj+be
P: *_i32(a,uint32(D)+8)=bg
ar= *_i32(a,uint32(l1)+4048)
dk=int32(*_u8(a,uint32(l1)+4052))
if dk==1{goto Q
}
aa=ar
R:J= *_i32(a,uint32(l1))
eh=int32(*_u8(a,uint32(l1)+4053))
if eh==1{goto S
}
ct=J
cu=aa
T:fc= *_i32(a,uint32(cu))
fd=int32(*_u8(a,uint32(fc)))
ai= *_i32(a,uint32(l0)+216)
fe= *_i32(a,uint32(l1)+4)
aR=0
if da!=0{goto U
}
aS=3
V:cv=3
if cv<=aS{goto W
}
aT=aS
X:if aT<aR{goto Y
}
cw=aT
Z:Q=l1+24
aj=aR
aU=ai+1268
aa:if aj==cw{goto g
}
aV=4
ff= *_i32(a,uint32(aU))
cx=0
aW=base.B2i32(cx<aj)<<2
fg= *_i32(a,uint32(ai+1244+aW))
fh= *_i32(a,uint32(aW+(ai+1252)))
fi= *_i32(a,uint32(aW+(ai+1260)))
fj= *_i32(a,uint32(Q-aV))
fk= *_i32(a,uint32(Q))
Fn26793(m,Q+aV,fd,ff,fg,fh,fi,ct,fe,cx,fj,fk)
a=m.M
Q=Q+1336
aj=aj+1
aU=aU+aV
goto aa
O:n=1
*_i32(a,uint32(l))=int32(uint32(aq)>>(uint(n)%32))
dd= *_i32(a,uint32(l1)+uint32(_consts[74]))
bb=16384
*_i32(a,uint32(l)+4)=int32(uint32(dd)>>(uint(n)%32))+bb
de= *_i32(a,uint32(l1)+uint32(_consts[74]))
bc=32768
*_i32(a,uint32(l)+8)=int32(uint32(de)>>(uint(n)%32))+bc
df= *_i32(a,uint32(l1)+uint32(_consts[76]))
*_i32(a,uint32(D))=int32(uint32(df)>>(uint(n)%32))
dg= *_i32(a,uint32(l1)+uint32(_consts[76]))
*_i32(a,uint32(D)+4)=int32(uint32(dg)>>(uint(n)%32))+bb
dh= *_i32(a,uint32(l1)+uint32(_consts[76]))
bg=int32(uint32(dh)>>(uint(n)%32))+bc
goto P
Q:as=int32(*_u8(a,uint32(l1)+uint32(_consts[77])))
if 16<=uint32(as){goto ab
}
bh=as<<4
ac:bi=as<<5-bh
dl= *_i32(a,uint32(l1)+4092)
*_i32(a,uint32(l1)+4092)=bi+dl
*_i32(a,uint32(b)+140)=l1
dm= *_i32(a,uint32(l1)+4084)
*_i32(a,uint32(b)+136)=dm
dn=int32(*_u8(a,uint32(l1)+uint32(_consts[78])))
U= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+116)=l0
bj=dn+U
bk= *_i32(a,uint32(l0)+484)
if bj<bk{goto ad
}
bl=bk
ae:do= *_i32(a,uint32(l0)+uint32(_consts[71]))
dp=int32(*_u8(a,uint32(do)+77))
if dp!=0{goto af
}
o=3
ag:at=2
dq= *_i32(a,uint32(l1)+8)
bm=ar-U<<(uint(at)%32)-dq<<(uint(at)%32)
dr= *_i32(a,uint32(ar))
ds=int32(*_u8(a,uint32(dr)))
dt=int32(*_u8(a,uint32(ds)+uint32(_consts[79])))
du= *_i32(a,uint32(dt<<(uint(at)%32))+uint32(_consts[80]))
*_i32(a,uint32(b)+132)=b+80
*_i32(a,uint32(b)+128)=b+16
*_i32(a,uint32(b)+124)=b+48
*_i32(a,uint32(b)+120)=b+104
E=U
V=aX
ah:if bl<=E{goto h
}
if du<=V{goto h
}
bn=E& -2
bo=bm+E<<2
dv= *_i32(a,uint32(bo))
bp=int32(*_u8(a,uint32(dv)))
if int32(1)<<(uint(bp)%32)&2033663!=0{goto ai
}
p=16
aj:dx=base.B2i32(p&255==1)
if p&255==1{goto ak
}
au=E
al:if p&255==1{goto am
}
av=p
an:if p&255==1{goto ao
}
bq=bo
ap:aw= *_i32(a,uint32(bq))
dy=int32(*_u8(a,uint32(aw)+155))
if dy&128==0{goto aq
}
ar:dA= *_i32(a,uint32(l1)+4)
br=int32(*_u8(a,uint32(l1)+uint32(_consts[78])))
base.MemoryCopy(m,b+144,aw,int32(160))
f=au-U
bs=av&255
if uint32(br)<uint32(bs){goto as
}
ax=bs
at:q=b+116
W=b+144
ay=0
*_u8(a,uint32(W)+75)=uint8(ay)
dB= *_i32(a,uint32(l1)+4)
dC=255
*_u8(a,uint32(W)+17)=uint8(dC)
if ay<o{goto au
}
bt=ay
av:bu=3
bv=int32(*_u8(a,uint32(W)))
if uint32(bv)<=uint32(bu){goto aw
}
bw=bv
ax:c=l1+28
az=bt
r=0
ay:if az==0{goto az
}
dT= *_i32(a,uint32(q)+4)
bF= *_i32(a,uint32(dT+r))
dU= *_i32(a,uint32(q)+8)
dV= *_i32(a,uint32(dU+r))
dW= *_i32(a,uint32(q)+12)
dX= *_i32(a,uint32(dW+r))
dY= *_i32(a,uint32(q)+16)
bG= *_i32(a,uint32(dY+r))
bH= *_i32(a,uint32(c-8))
dZ= *_i32(a,uint32(c-4))
if f&1==0{aD=f
goto i
}
if bH==0{aD=f
goto i
}
aD=f-base.B2i32(int32(1)<<(uint(bw)%32)&65539!=0)
i: *_i32(a,uint32(c)+16)=bG
*_i32(a,uint32(c)+12)=dX
*_i32(a,uint32(c)+8)=dV
*_i32(a,uint32(c)+4)=bF
*_i32(a,uint32(c))=bF+bG*(int32(0)>>(uint(dZ)%32))+aD<<2>>(uint(bH)%32)
c=c+1336
az=az-1
r=r+4
goto ay
ab:bh=256
goto ac
ad:bl=bj
goto ae
af:o=1
goto ag
aA:ed= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l1)+4084)=ed
ee= *_i32(a,uint32(l1)+4092)
*_i32(a,uint32(l1)+4092)=ee-bi
ef= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4080)=0-ef<<5
eg= *_i32(a,uint32(l1)+4048)
aa=eg
goto R
h:goto aA
ai:dw=int32(*_u8(a,uint32(bp)+uint32(_consts[81])))
p=dw
goto aj
ak:au=bn
goto al
am:av=2
goto an
j:E=au+av&255
V=bQ
goto ah
ao:bq=bm+bn<<2+4
goto ap
aq:dz=int32(*_i8(a,uint32(aw)+16))
if dz<=0{bQ=V
goto j
}
goto ar
as:ax=br
goto at
au:bt=o
goto av
aw:bw=bu
goto ax
aB:bI=0
bJ=5
*_i32(a,uint32(l1)+4080)=bI-by<<(uint(bJ)%32)
d0= *_i32(a,uint32(q)+20)
d1=int32(*_u8(a,uint32(l1)+uint32(_consts[78])))
*_i32(a,uint32(l1)+4084)=d0+(d1-(ax+f))<<(uint(bJ)%32)
aE=2
d2= *_i32(a,uint32(l1))
d3= *_i32(a,uint32(l1)+4048)
d4= *_i32(a,uint32(d3))
bK=int32(*_u8(a,uint32(d4)))
d5=int32(*_u8(a,uint32(bK)+uint32(_consts[82])))
s=a1
Z=bI
aC:if Z!=o{goto aD
}
bQ=V+1
goto j
az:dD=int32(*_i8(a,uint32(W)+17))
if 0<dD{goto aE
}
bx=1
aF:by=dB+f
aA=l1+4096
F=0
aG:if F==bx{goto aB
}
X= *_i32(a,uint32(q))
Y=int32(*_i8(a,uint32(F+(b+160))))
bz=0
if 7<uint32((Y-1)&255){g=bz
goto k
}
bA= *_i32(a,uint32(X+Y<<2+216))
if bA== -1{g=bz
goto k
}
dE= *_i32(a,uint32(X+bA<<2+396))
g=dE
k:if 7<uint32((Y-1)&255){goto l
}
bB= *_i32(a,uint32(X+Y<<2+216))
if bB== -1{goto l
}
G=X+bB<<4+268
aH: *_i32(a,uint32(aA))=G
dF= *_i32(a,uint32(G))
if dF!= -1{goto aI
}
aJ:dH= *_i32(a,uint32(l1)+uint32(_consts[83]))
Fn26098(m,dH,5,8565222,0)
a=m.M
dI=m.ExcPending
if dI!=0{goto b
}
aK:dJ= *_i32(a,uint32(l1))
if g+1228==0{goto m
}
bC=0
if bC<o{goto aL
}
aB=bC
aM:if 3<=aB{goto aN
}
bD=aB
aO:H=0
I=l1+24
aP:if H==bD<<2{goto m
}
dK= *_i32(a,uint32(l1)+4048)
dL= *_i32(a,uint32(dK))
dM=int32(*_u8(a,uint32(dL)))
dN= *_i32(a,uint32(H+(g+1268)))
aC=base.B2i32(H!=0)<<2
dO= *_i32(a,uint32(g+1244+aC))
dP= *_i32(a,uint32(aC+(g+1252)))
dQ= *_i32(a,uint32(aC+(g+1260)))
bE=4
dR= *_i32(a,uint32(I-bE))
dS= *_i32(a,uint32(I))
Fn26793(m,I+F*20+24,dM,dN,dO,dP,dQ,dJ,by,G,dR,dS)
a=m.M
H=H+bE
I=I+1336
goto aP
aE:bx=2
goto aF
l:G=0
goto aH
aI:dG= *_i32(a,uint32(G)+4)
if dG!= -1{goto aK
}
goto aJ
aQ:aA=aA+4
F=F+1
goto aG
m:goto aQ
aL:aB=o
goto aM
aN:bD=3
goto aO
aD:d6= *_i32(a,uint32(s+8))
d7= *_i32(a,uint32(s+4))
d8= *_i32(a,uint32(s)+8)
d9= *_i32(a,uint32(s)+4)
ea=int32(*_u8(a,uint32(d8+(bK<<2+24791040+d9<<1))))
if 1&base.B2i32(uint32(ea)<3)==0{goto aR
}
aS:s=s+1336
Z=Z+1
goto aC
aR:eb= *_i32(a,uint32(b)+116)
ec= *_i32(a,uint32(b)+140)
bL=1
bM=d6+bL
aF=int32(uint32(d5)>>(uint(bM)%32))
bN=int32(base.Ui32(int32(64))>>(uint(bM)%32))
if uint32(aF)<uint32(bN){goto aT
}
bO=bN
aU:if uint32(aF)<4{goto aV
}
bP=bO
aW:Fn27120(m,eb,ec,Z,b+144,bL,int32(uint32(ax<<(uint(aE)%32))>>(uint(d7)%32)),bP,(f+dA)<<(uint(aE)%32),d2<<(uint(aE)%32))
a=m.M
goto aS
aT:bO=aF
goto aU
aV:bP=4
goto aW
S:aG=int32(*_u8(a,uint32(l1)+uint32(_consts[78])))
if 16<=uint32(aG){goto aX
}
bR=aG<<4
aY:bS=aG<<5-bR
ei= *_i32(a,uint32(l1)+4084)
*_i32(a,uint32(l1)+4084)=bS+ei
*_i32(a,uint32(b)+140)=l1
ej= *_i32(a,uint32(l1)+4092)
*_i32(a,uint32(b)+136)=ej
ek=int32(*_u8(a,uint32(l1)+uint32(_consts[77])))
*_i32(a,uint32(b)+116)=l0
bT=ek+J
bU= *_i32(a,uint32(l0)+480)
if bT<bU{goto aZ
}
bV=bU
a0:el= *_i32(a,uint32(l0)+uint32(_consts[71]))
em=int32(*_u8(a,uint32(el)+77))
if em!=0{goto a1
}
t=3
a2:en= *_i32(a,uint32(l1)+8)
bW=2
bX=aa-J*en<<(uint(bW)%32)-4
eo= *_i32(a,uint32(aa))
ep=int32(*_u8(a,uint32(eo)))
eq=int32(*_u8(a,uint32(ep)+uint32(_consts[84])))
er= *_i32(a,uint32(eq<<(uint(bW)%32))+uint32(_consts[80]))
*_i32(a,uint32(b)+132)=b- -64
*_i32(a,uint32(b)+128)=b
*_i32(a,uint32(b)+124)=b+32
*_i32(a,uint32(b)+120)=b+92
h=J
ab=0
a3:if bV<=h{goto n
}
if er<=ab{goto n
}
bY= *_i32(a,uint32(l1)+8)
aH= *_i32(a,uint32(bX+bY*h<<2))
bZ=int32(*_u8(a,uint32(aH)))
b0=int32(1)<<(uint(bZ)%32)
if b0&3083263==0{K=aH
ac=h
ad=16
goto o
}
if b0&131077==0{goto a4
}
b1=2
et= *_i32(a,uint32(bX+bY*(h|1)<<(uint(b1)%32)))
K=et
ac=h& -2
ad=b1
o:eu=int32(*_u8(a,uint32(K)+155))
if eu&128==0{goto a5
}
a6:ew= *_i32(a,uint32(l1))
b2=int32(*_u8(a,uint32(l1)+uint32(_consts[77])))
base.MemoryCopy(m,b+144,K,int32(160))
i=ac-J
b3=ad&255
if uint32(b2)<uint32(b3){goto a7
}
aI=b3
a8:u=b+116
ae=b+144
aJ=0
*_u8(a,uint32(ae)+75)=uint8(aJ)
ex= *_i32(a,uint32(l1))
ey=255
*_u8(a,uint32(ae)+17)=uint8(ey)
if aJ<t{goto a9
}
b4=aJ
ba:b5=3
b6=int32(*_u8(a,uint32(ae)))
if uint32(b6)<=uint32(b5){goto bb
}
b7=b6
bc:v=0
d=l1+28
aK=b4
bd:if aK==0{goto be
}
eP= *_i32(a,uint32(u)+4)
cg= *_i32(a,uint32(eP+v))
eQ= *_i32(a,uint32(u)+8)
eR= *_i32(a,uint32(eQ+v))
eS= *_i32(a,uint32(u)+12)
eT= *_i32(a,uint32(eS+v))
eU= *_i32(a,uint32(u)+16)
ch= *_i32(a,uint32(eU+v))
eV= *_i32(a,uint32(d-8))
ci= *_i32(a,uint32(d-4))
if i&1==0{aO=i
goto p
}
if ci==0{aO=i
goto p
}
aO=i-base.B2i32(int32(1)<<(uint(b7)%32)&131077!=0)
p: *_i32(a,uint32(d)+16)=ch
*_i32(a,uint32(d)+12)=eT
*_i32(a,uint32(d)+8)=eR
*_i32(a,uint32(d)+4)=cg
*_i32(a,uint32(d))=cg+ch*(aO<<2>>(uint(ci)%32))+int32(0)>>(uint(eV)%32)
v=v+4
d=d+1336
aK=aK-1
goto bd
aX:bR=256
goto aY
aZ:bV=bT
goto a0
a1:t=1
goto a2
bf:e9= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l1)+4092)=e9
fa= *_i32(a,uint32(l1)+4084)
*_i32(a,uint32(l1)+4084)=fa-bS
cs= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+4088)=0-cs<<5
fb= *_i32(a,uint32(l1)+4048)
ct=cs
cu=fb
goto T
n:goto bf
a4:es=int32(*_u8(a,uint32(bZ)+uint32(_consts[85])))
K=aH
ac=h
ad=es
goto o
q:h=ac+ad&255
ab=cr
goto a3
a5:ev=int32(*_i8(a,uint32(K)+16))
if ev<=0{cr=ab
goto q
}
goto a6
a7:aI=b2
goto a8
a9:b4=t
goto ba
bb:b7=b5
goto bc
bg:cj=0
ck=5
*_i32(a,uint32(l1)+4088)=cj-b9<<(uint(ck)%32)
eW= *_i32(a,uint32(u)+20)
eX=int32(*_u8(a,uint32(l1)+uint32(_consts[77])))
*_i32(a,uint32(l1)+4092)=eW+(eX-(aI+i))<<(uint(ck)%32)
aP=2
eY= *_i32(a,uint32(l1)+4)
eZ= *_i32(a,uint32(l1)+4048)
e0= *_i32(a,uint32(eZ))
cl=int32(*_u8(a,uint32(e0)))
e1=int32(*_u8(a,uint32(cl)+uint32(_consts[86])))
w=a1
ah=cj
bh:if ah!=t{goto bi
}
cr=ab+1
goto q
be:ez=int32(*_i8(a,uint32(ae)+17))
if 0<ez{goto bj
}
b8=1
bk:b9=i+ex
L=0
aL=l1+4096
bl:if L==b8{goto bg
}
af= *_i32(a,uint32(u))
ag=int32(*_i8(a,uint32(L+(b+160))))
ca=0
if 7<uint32((ag-1)&255){j=ca
goto r
}
cb= *_i32(a,uint32(af+ag<<2+216))
if cb== -1{j=ca
goto r
}
eA= *_i32(a,uint32(af+cb<<2+396))
j=eA
r:if 7<uint32((ag-1)&255){goto s
}
cc= *_i32(a,uint32(af+ag<<2+216))
if cc== -1{goto s
}
N=af+cc<<4+268
bm: *_i32(a,uint32(aL))=N
eB= *_i32(a,uint32(N))
if eB!= -1{goto bn
}
bo:eD= *_i32(a,uint32(l1)+uint32(_consts[83]))
Fn26098(m,eD,5,8565222,0)
a=m.M
eE=m.ExcPending
if eE!=0{goto b
}
bp:eF= *_i32(a,uint32(l1)+4)
if j+1228==0{goto t
}
cd=0
if cd<t{goto bq
}
aM=cd
br:if 3<=aM{goto bs
}
ce=aM
bt:O=0
P=l1+24
bu:if O==ce<<2{goto t
}
eG= *_i32(a,uint32(l1)+4048)
eH= *_i32(a,uint32(eG))
eI=int32(*_u8(a,uint32(eH)))
eJ= *_i32(a,uint32(O+(j+1268)))
aN=base.B2i32(O!=0)<<2
eK= *_i32(a,uint32(j+1244+aN))
eL= *_i32(a,uint32(aN+(j+1252)))
eM= *_i32(a,uint32(aN+(j+1260)))
cf=4
eN= *_i32(a,uint32(P-cf))
eO= *_i32(a,uint32(P))
Fn26793(m,P+L*20+24,eI,eJ,eK,eL,eM,b9,eF,N,eN,eO)
a=m.M
O=O+cf
P=P+1336
goto bu
bj:b8=2
goto bk
s:N=0
goto bm
bn:eC= *_i32(a,uint32(N)+4)
if eC!= -1{goto bp
}
goto bo
bv:L=L+1
aL=aL+4
goto bl
t:goto bv
bq:aM=t
goto br
bs:ce=3
goto bt
bi:e2= *_i32(a,uint32(w+8))
e3= *_i32(a,uint32(w+4))
e4= *_i32(a,uint32(w)+8)
e5= *_i32(a,uint32(w)+4)
e6=int32(*_u8(a,uint32(e4+(cl<<2+24791040+e5<<1))))
if 0&base.B2i32(uint32(e6)<3)==0{goto bw
}
bx:w=w+1336
ah=ah+1
goto bh
bw:e7= *_i32(a,uint32(b)+116)
e8= *_i32(a,uint32(b)+140)
cm=1
cn=e3+cm
aQ=int32(uint32(e1)>>(uint(cn)%32))
co=int32(base.Ui32(int32(64))>>(uint(cn)%32))
if uint32(aQ)<uint32(co){goto by
}
cp=co
bz:if uint32(aQ)<4{goto bA
}
cq=cp
bB:Fn27120(m,e7,e8,ah,b+144,cm,cq,int32(uint32(aI<<(uint(aP)%32))>>(uint(e2)%32)),eY<<(uint(aP)%32),(i+ew)<<(uint(aP)%32))
a=m.M
goto bx
by:cp=aQ
goto bz
bA:cq=4
goto bB
U:aS=1
goto V
g:Fn26801(m,l0,l1,b+104,b+80,b+92,b- -64)
a=m.M
fl=m.ExcPending
if fl!=0{goto b
}
goto C
W:aT=cv
goto X
Y:cw=aR
goto Z
goto g
}
func Fn27576(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var p,q,e,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,b,bt,D int32
var i,bu,E,r,F,G,bv,s,d5,d6,X,H,I,d7,d8,d9 int32
var ea,eb,Y,bw,J,Z,ec,ed,ee,ef,bx,eg,eh,by,bz,ei int32
var bA,bB,aa,bC,bD,ab,bE,bF,ac,bG,bH,ad,ae,af,ag,ah int32
var ai,bI,bJ,bK,bL,bM,ej,ek,el,bN,em,en,bO,eo,ep,bP int32
var eq,c,er,es,bQ,et,aj,f,eu,x,bR,ak,bS,bT,ev,ew int32
var ex,ey,ez,eA,bU,j,k,bV,bW,bX,bY,eB,eC,eD,al,bZ int32
var b0,b1,am,K,eE,eF,eG,b2,an,L,l,eH,ao,y,b3,ap int32
var eI,eJ,eK,eL,eM,eN,eO,eP,b4,aq,eQ,eR,eS,eT,eU,b5 int32
var eV,eW,eX,eY,N,ar,O,as,eZ,at,e0,P,b6,e1,b7,e2 int32
var b8,b9,au,ca,cb,av,cc,cd,aw,ce,cf,ax,ay,az,aA,aB int32
var aC,cg,ch,ci,cj,aD,e3,e4,ck,cl,aE,cm,cn,aF,co,cp int32
var aG,cq,cr,aH,aI,aJ,aK,aL,aM,cs,ct,cu,cv,cw,Q,cx int32
var cy,e5,cz,e6,cA,cB,aN,cC,cD,aO,cE,cF,aP,cG,cH,aQ int32
var aR,aS,aT,aU,aV,cI,cJ,cK,cL,n,d,t,cM,cN,aW,cO int32
var cP,cQ,R,cR,z,cS,cT,cU,cV,g,e7,A,e8,B,h,cW int32
var cX,cY,cZ,aX,u,c0,c1,e9,c2,c3,aY,c4,c5,aZ,c6,c7 int32
var a0,c8,c9,a1,a2,a3,a4,a5,a6,da,db,dc,dd,a7,de,df int32
var dg,fa,dh,fb,fc,di,dj,fd,fe,dk,dl,dm,dn,do,dp,ff int32
var dq,dr,a8,fg,a9,ba,bb,S,bc,bd,C,fh,fi,fj,fk,v int32
var fl,fm,fn,be,ds,dt,du,dv,dw,dx,dy,bf,bg,bh,bi,fo int32
var fp,fq,fr,fs,ft,fu,fv,fw,fx,o,bj,dz,fy,bk,dA,fz int32
var fA,fB,T,dB,fC,fD,fE,fF,U,bl,bm,dC,fG,dD,fH,dE int32
var fI,fJ,fK,dF,dG,fL,dH,dI,bn,dJ,dK,dL,dM,dN,dO,dP int32
var fM,fN,fO,bo,dQ,bp,bq,w,br,dR,fP,V,W,bs,fQ,dS int32
var fR,fS,fT int32
var fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6,f7,f8,dT int64
var f9,ga,gb,dU int64
p=0
q=m.G0
e=q+ -64
m.G0=e
dV= *_i32(a,uint32(l0)+uint32(_consts[87]))
dW=int32(*_u8(a,uint32(dV)+77))
if l2==p{goto v
}
w:d3= *_i32(a,uint32(l0)+uint32(_consts[88]))
d4= *_i32(a,uint32(l1)+uint32(_consts[89]))
b= *_i32(a,uint32(d4))
bt=160
base.MemoryCopy(m,b,l2,bt)
D=l2+bt
i=int32(*_u8(a,uint32(l5)+uint32(_consts[90])))
if dW!=0{goto x
}
bu=3
y:E=l1+224
r=int32(*_u8(a,uint32(l5)+uint32(_consts[91])))
F=int32(*_i8(a,uint32(l2)+16))
G=int32(*_i8(a,uint32(l2)+17))
if G<=0{X=F
goto j
}
bv=5
if base.B2i32(F<bv)&base.B2i32(uint32(bv)<=uint32(G))!=0{goto m
}
s=0
z:if s==9{goto m
}
d5=int32(*_u8(a,uint32(s)+uint32(_consts[92])))
if d5==F&255{goto A
}
B:s=s+1
goto z
v:dX= *_i32(a,uint32(l0)+uint32(_consts[93]))
dY=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
fU= *_i64(a,uint32(l0)+uint32(_consts[95]))
*_i32(a,uint32(q+-12))=l5
*_i32(a,uint32(q+-16))=l3
*_i32(a,uint32(e)+44)=l4
*_i64(a,uint32(e)+36)=fU
*_i32(a,uint32(e)+32)=dY
Fn26098(m,dX,1,9834314,q+-32)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto C
}
d0= *_i32(a,uint32(l0)+uint32(_consts[93]))
d1=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
fV= *_i64(a,uint32(l0)+uint32(_consts[95]))
*_i32(a,uint32(q+-44))=l5
*_i32(a,uint32(q+-48))=l3
*_i32(a,uint32(e)+12)=l4
*_i64(a,uint32(e)+4)=fV
*_i32(a,uint32(e))=d1
Fn26098(m,d0,1,9834367,e)
a=m.M
d2=m.ExcPending
if d2==0{goto w
}
C:return
x:bu=1
goto y
j:H=X&255
I=l1+11376+H<<5
fW= *_i64(a,uint32(D)+24)
*_i64(a,uint32(I)+24)=fW
fX= *_i64(a,uint32(D)+16)
*_i64(a,uint32(I)+16)=fX
fY= *_i64(a,uint32(D)+8)
*_i64(a,uint32(I)+8)=fY
fZ= *_i64(a,uint32(D))
*_i64(a,uint32(I))=fZ
f0= *_i64(a,uint32(l2)+192)
*_i64(a,uint32(l1+H<<3)+uint32(_consts[96]))=f0
d7=int32(*_u16(a,uint32(l2)+236))
*_u16(a,uint32(l1+H<<1)+uint32(_consts[97]))=uint16(d7)
d8=int32(*_u8(a,uint32(l2)+200))
*_u8(a,uint32(l1+H)+uint32(_consts[98]))=uint8(d8)
f1= *_i64(a,uint32(l2)+228)
*_i64(a,uint32(l1)+uint32(_consts[99]))=f1
f2= *_i64(a,uint32(l2)+220)
*_i64(a,uint32(l1)+uint32(_consts[100]))=f2
f3= *_i64(a,uint32(l2)+212)
*_i64(a,uint32(l1)+uint32(_consts[101]))=f3
f4= *_i64(a,uint32(l2)+204)
*_i64(a,uint32(l1)+uint32(_consts[102]))=f4
*_i32(a,uint32(l1)+uint32(_consts[103]))=i
d9=int32(*_u8(a,uint32(l2)+360))
*_u8(a,uint32(l1)+uint32(_consts[104]))=uint8(d9)
ea= *_i32(a,uint32(l2)+312)
*_i32(a,uint32(l1)+uint32(_consts[105]))=ea
if l6==0{goto D
}
ef=int32(*_u8(a,uint32(l0)+uint32(_consts[106])))
if ef==0{goto a
}
E:bx=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if bx!=2{goto F
}
G:eh=int32(*_u8(a,uint32(l0)+uint32(_consts[108])))
if eh!=0{goto H
}
by=253708
I:bz= *_i32(a,uint32(l0+by))
if bz!=0{goto J
}
bM=0
K:ej=int32(*_u16(a,uint32(b)+155))
ek=bM|ej&65528
*_u16(a,uint32(b)+155)=uint16(ek)
el=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
bN=el
L:if bN&255!=3{goto c
}
em=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if em!=0{goto c
}
en=int32(*_u16(a,uint32(b)+155))
bO=7
if en&bO==bO{goto c
}
eo= *_i32(a,uint32(l0)+uint32(_consts[110]))
if eo!=0{goto c
}
f5=int64(*_i32(a,uint32(l2)+328))
f6= *_i64(a,uint32(l2)+336)
ep=int32(*_u8(a,uint32(l1)+uint32(_consts[104])))
bP= *_i32(a,uint32(l0)+uint32(_consts[111]))
eq= *_i32(a,uint32(l1)+uint32(_consts[89]))
c= *_i32(a,uint32(eq))
er= *_i32(a,uint32(l0)+uint32(_consts[112]))
if er!=0{goto M
}
bQ=1
N:et= *_i32(a,uint32(l0)+uint32(_consts[113]))
aj=l4+l3*bP
f= *_i32(a,uint32(l0)+uint32(_consts[114]))
eu=int32(*_i8(a,uint32(c)+17))
if eu<=0{goto O
}
if bQ==0{goto f
}
j=0
k=2
b:bV=et-l3
bW=int32(*_u8(a,uint32(l5)+uint32(_consts[115])))
bX=bP-l4
bY=int32(*_u8(a,uint32(l5)+uint32(_consts[116])))
eB= *_i32(a,uint32(f)+108)
eC= *_i32(a,uint32(f)+40)
eD=int32(*_u8(a,uint32(eC+aj)))
al=int32(*_u16(a,uint32(c)+155))
if 4294967294<=uint32(al&7-3){goto P
}
b1=al
Q:if eB!=0{goto R
}
am=1
S:K=b1&7
if 4294967294<=uint32(K-3){goto T
}
if j!=0{an=1
goto n
}
eF= *_i32(a,uint32(f)+40)
eG=int32(*_u8(a,uint32(eF+aj)))
if eG!=1{goto U
}
b2=0
V:an=b2
n:if bV<bW{goto W
}
L=bW
X:if bX<bY{goto Y
}
l=bY
Z:eH= *_i32(a,uint32(l0)+uint32(_consts[111]))
ao=0
y=aj
aa:if L<=ao{goto ab
}
b3=0
ap=base.B2i32(l==b3)
if ap==b3{goto ac
}
ad:if ap==0{goto ae
}
af:if ap==0{goto ag
}
ah:ao=am+ao
y=y+am*eH
goto aa
m:X=G<<2+F-13
goto j
ai:X=s+20
goto j
A:d6=int32(*_u8(a,uint32(s)+uint32(_consts[117])))
if d6==G&255{goto ai
}
goto B
a:a9=276
ba=252
bb=264
S=0
bc=288
bd=300
aj:if S!=bu*72{goto ak
}
fm= *_i32(a,uint32(l2)+244)
*_i32(a,uint32(l1)+352)=fm
fn= *_i32(a,uint32(l2)+248)
*_i32(a,uint32(l1)+1688)=fn
be=0
ds= *_i32(a,uint32(l1)+uint32(_consts[118]))
dt=ds>>5&(ds>>31)+r
if be<dt{goto al
}
du=be
am:dv= *_i32(a,uint32(l1)+uint32(_consts[119]))
dw=dv>>5&(dv>>31)+i
dx=0
if dx<dw{goto an
}
dy=dx
ao:bf=0
bg=be
ap:if du!=bf{goto aq
}
fp=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if fp==0{goto ar
}
as:fs=int32(*_u16(a,uint32(b)+155))
Fn27462(m,l0,l1,fs&7,0)
a=m.M
o:if l6!=0{goto k
}
ft=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
if ft&253==0{goto g
}
fu=int32(*_u8(a,uint32(l2)+155))
if fu&128==0{goto at
}
au:fw=int32(*_u8(a,uint32(l0)+uint32(_consts[120])))
if fw!=4{goto g
}
fx= *_i32(a,uint32(l1)+uint32(_consts[121]))
o=0
av:if o==2{goto g
}
bj= *_i32(a,uint32(l1)+uint32(_consts[89]))
dz= *_i32(a,uint32(bj))
fy=int32(*_i8(a,uint32(dz)+17))
bk=3
dA=int32(*_i8(a,uint32(dz)+16))
fz=int32(*_u8(a,uint32(l1)+uint32(_consts[122])))
if fz==1{goto aw
}
T=bk
ax:if 0<fy{goto ay
}
dB=0
az:fC=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
if fC==1{goto aA
}
U=bk
aB:bl=dB|o<<(uint(bk)%32)&8
if T==U{goto p
}
if T==3{goto aC
}
if U==3{goto p
}
bm=bl|3
q:if o!=0{goto aD
}
dC=20
aE:fG=int32(*_u8(a,uint32(b+dC)))
dD=fx+bm*12+fG<<2
fH= *_i32(a,uint32(dD))
dE=1
*_i32(a,uint32(dD))=fH+dE
o=o+dE
goto av
l:fd=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
if fd&253==0{goto a
}
fe=int32(*_u8(a,uint32(l2)+155))
dk=0
dl=int32(*_i8(a,uint32(l2)+16))
if base.B2i32(fe&128==dk)&base.B2i32(dl<=dk)!=0{goto a
}
if dl!=1{goto a
}
dm=int32(*_u16(a,uint32(l2)+8))
dn=base.I32_extend16_s(dm)>>15
if 7<uint32((dm^dn-dn)&65535){goto a
}
do=int32(*_u16(a,uint32(l2)+10))
dp=base.I32_extend16_s(do)>>15
if 7<uint32((do^dp-dp)&65535){goto a
}
ff= *_i32(a,uint32(l0)+uint32(_consts[113]))
dq=ff-l3
if dq<r{goto aF
}
dr=r
aG:a8=0
aH:if dr<=a8{goto a
}
fg= *_i32(a,uint32(l1)+uint32(_consts[124]))
*_i32(a,uint32(l1)+uint32(_consts[124]))=fg+i<<1
a8=a8+2
goto aH
D:eb= *_i32(a,uint32(l0)+uint32(_consts[125]))
Y= *_i32(a,uint32(l0)+uint32(_consts[88]))
bw=eb+Y*l3+l4
J=0
Z=bw
aI:if J!=r{goto aJ
}
*_i32(a,uint32(l1)+uint32(_consts[103]))=Y
*_i32(a,uint32(l1)+uint32(_consts[105]))=bw
ee=int32(*_u8(a,uint32(l0)+uint32(_consts[106])))
if ee!=0{goto E
}
goto l
aJ:if i!=0{goto aK
}
aL:J=J+1
Z=Y+Z
goto aI
aK:ec= *_i32(a,uint32(l1)+uint32(_consts[105]))
ed= *_i32(a,uint32(l1)+uint32(_consts[103]))
base.MemoryCopy(m,Z,ec+ed*J,i)
goto aL
F:eg=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if eg==0{bN=bx
goto L
}
goto G
H:by=442776
goto I
J:ei= *_i32(a,uint32(l0)+uint32(_consts[113]))
bA=ei-l3
bB=int32(*_u8(a,uint32(l5)+uint32(_consts[91])))
if bA<bB{goto aM
}
aa=bB
aN:bC=0
if bC<aa{goto aO
}
bD=bC
aP:ab= *_i32(a,uint32(l0)+uint32(_consts[111]))
bE=ab-l4
bF=int32(*_u8(a,uint32(l5)+uint32(_consts[90])))
if bE<bF{goto aQ
}
ac=bF
aR:bG=0
if bG<ac{goto aS
}
bH=bG
aT:ad=bz+l3*ab+l4
ae=8
af=0
aU:if bD!=af{goto aV
}
bM=ae&255&7
goto K
aM:aa=bA
goto aN
aO:bD=aa
goto aP
aQ:ac=bE
goto aR
aS:bH=ac
goto aT
aV:ag=bH
ah=ae
ai=ad
aW:if ag==0{ad=ad+ab
ae=ah
af=af+1
goto aU
}
bI=ah&255
bJ=int32(*_u8(a,uint32(ai)))
if uint32(bI)<uint32(bJ){goto aX
}
bK=bJ
aY:bL=1
ag=ag-bL
ah=bK
ai=ai+bL
goto aW
aX:bK=bI
goto aY
c:eO=int32(*_u8(a,uint32(b)+3))
if eO!=13{goto r
}
eP= *_i32(a,uint32(l1)+uint32(_consts[89]))
b4= *_i32(a,uint32(eP))
aq=int32(*_u8(a,uint32(b4)))
eQ=int32(*_u16(a,uint32(b4)+155))
eR= *_i32(a,uint32(E+eQ&7<<2)+uint32(_consts[126]))
if eR!=0{goto aZ
}
b5=int32(base.Ui32(int32(3083263))>>(uint(aq)%32))&base.B2i32(int32(1)<<(uint(aq)%32)&2033663!=0)
a0:if b5!=0{goto r
}
eV=0
*_u8(a,uint32(b)+3)=uint8(eV)
r:if l6!=0{goto a
}
eW=int32(*_u8(a,uint32(b)+132))
if eW!=0{goto l
}
eX= *_i32(a,uint32(l0)+uint32(_consts[114]))
eY= *_i32(a,uint32(eX)+108)
if eY!=0{goto a1
}
N=1
a2:ar=int32(*_u8(a,uint32(l1)+uint32(_consts[122])))
O= *_i32(a,uint32(l1)+228)
as= *_i32(a,uint32(l1)+224)
eZ= *_i32(a,uint32(l0)+uint32(_consts[127]))
at= *_i32(a,uint32(eZ)+80)
e0=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
if e0==1{goto a3
}
Q=255
if ar&1==0{cM=Q
cN=Q
goto a4
}
cx=Q
cy=Q
a5:e5=0
cz=O-N
e6= *_i32(a,uint32(l0)+uint32(_consts[113]))
cA=e6-as
cB=int32(*(*uint8)(unsafe.Add(a,_consts[91])))
if cA<cB{goto a6
}
aN=cB
a7:cC=0
if cC<aN{goto a8
}
cD=cC
a9:aO= *_i32(a,uint32(l0)+uint32(_consts[111]))
cE=aO-cz
cF=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if cE<cF{goto ba
}
aP=cF
bb:cG=0
if cG<aP{goto bc
}
cH=cG
bd:aQ=at+as*aO+cz
aR=8
aS=e5
be:if cD!=aS{goto bf
}
n=cx
d=cy
t=aR&255
bg:if d!=255{goto bh
}
cM=n
cN=t
a4:aW=cM
cO=255
cP=cN
cQ=0
bi:R=aW
cR=cO
z=cP
cS=cQ
cT=aW
bj:if R==255{goto bk
}
if z==255{g=R
goto s
}
if cR==cT{goto bl
}
cV=z
bm:g=cV
s:e7=int32(*_u16(a,uint32(b)+155))
A=e7&7
e8= *_i32(a,uint32(l0)+uint32(_consts[128]))
B=e8+1
if g==0{aX=A
goto t
}
if B-1<=g{goto bn
}
h=A-g
cW=h>>31
cX=h^cW-cW
if g<<1<B{goto bo
}
if cX<B-g{goto bp
}
aX=B+(A^ -1)
t:u=aX
d:dT=int64(*_i32(a,uint32(l1+cS<<5+u&255<<2)+uint32(_consts[129])))
f9= *_i64(a,uint32(l1)+uint32(_consts[130]))
*_i64(a,uint32(l1)+uint32(_consts[130]))=dT+f9
c0=0
c1= *_i32(a,uint32(l0)+uint32(_consts[131]))
if c1!=0{goto bq
}
a7=c0
br:de=int32(*_u16(a,uint32(b)+155))
df= *_i32(a,uint32(l1)+uint32(_consts[132]))
dg= *_i32(a,uint32(l1)+uint32(_consts[133]))
if dg!=0{goto bs
}
dh=c0
bt:fb=base.B2i32(a7==de&7)
ga= *_i64(a,uint32(l1)+uint32(_consts[134]))
if df!=0{goto bu
}
di=0
bv:dj=3
gb=int64(*_i32(a,uint32(l1+di<<(uint(dj)%32)+dh<<(uint(dj)%32)+fb<<2)+uint32(_consts[135])))
if a7==de&7{goto bw
}
dU=dT
bx: *_i64(a,uint32(l1)+uint32(_consts[134]))=ga+(gb+dU)
goto l
M:es= *_i32(a,uint32(l0)+uint32(_consts[136]))
bQ=base.B2i32(es<2)
goto N
f:if uint32(l5)<6{goto e
}
f8= *_i64(a,uint32(f)+48)
if f8<=f5{goto e
}
ex=int32(*_u8(a,uint32(c)+155))
if ex&128==0{goto by
}
bz:ez= *_i32(a,uint32(c)+8)
if ez!=0{goto e
}
eA= *_i32(a,uint32(f)+88)
if eA<=10{goto e
}
bU=2
bA:j=0
k=bU
goto b
O:f7= *_i64(a,uint32(f)+56)
if f6<=f7{goto f
}
x=1
bR=int32(*_i16(a,uint32(c)+8))
ak=int32(*_i16(a,uint32(f)+64))
if ak<bR{j=x
k=p
goto b
}
bS=0-ak
if bR<bS{j=x
k=p
goto b
}
bT=int32(*_i16(a,uint32(c)+10))
if ak<bT{j=x
k=p
goto b
}
if bT<bS{j=x
k=p
goto b
}
ev=int32(*_u8(a,uint32(c)+155))
if ev&128!=0{goto f
}
ew=int32(*_i8(a,uint32(c)+16))
if ew<=0{j=x
k=p
goto b
}
goto f
e:bU=1
goto bA
by:ey=int32(*_i8(a,uint32(c)+16))
if ey<=0{goto e
}
goto bz
P:if ep!=0{goto bB
}
bZ=k
bC:b0=al&65528|bZ
*_u16(a,uint32(c)+155)=uint16(b0)
b1=b0
goto Q
bB:bZ=0
goto bC
R:am=2
goto S
T:eE=int32(*_u8(a,uint32(f)+20))
an=0-eE
goto n
U:b2=eD
goto V
W:L=bV
goto X
Y:l=bX
goto Z
h:goto c
bD:eN= *_i32(a,uint32(l1)+uint32(_consts[137]))
*_i32(a,uint32(l1)+uint32(_consts[137]))=eN+l*L
goto h
bE:eM= *_i32(a,uint32(l1)+uint32(_consts[138]))
*_i32(a,uint32(l1)+uint32(_consts[138]))=eM+l*L
goto h
ab:if l6!=0{goto h
}
switch K-1{case 0:goto bE
case 1:goto bD
default:goto h
}
ac:eI= *_i32(a,uint32(f)+40)
base.MemoryFill(m,eI+y,an,l)
goto ad
ae:eJ= *_i32(a,uint32(l0)+uint32(_consts[139]))
base.MemoryFill(m,eJ+y,K,l)
goto af
ag:eK= *_i32(a,uint32(l0)+uint32(_consts[127]))
eL= *_i32(a,uint32(eK)+80)
base.MemoryFill(m,eL+y,K,l)
goto ah
aZ:eS= *_i32(a,uint32(E)+1360)
eT= *_i32(a,uint32(E)+1356)
eU=int32(*_u8(a,uint32(eS+(aq<<2+24791040+eT<<1))))
b5=base.B2i32(eU==0)
goto a0
a1:N=2
goto a2
bh:if n!=d{goto u
}
if d!=t{goto u
}
R=n
cR=d
z=d
cS=2
cT=d
goto bj
a3:P=as-N
b6=255
if ar&1!=0{goto bF
}
aD=b6
bG:e3=0
e4= *_i32(a,uint32(l0)+uint32(_consts[113]))
ck=e4-P
cl=int32(*(*uint8)(unsafe.Add(a,_consts[91])))
if ck<cl{goto bH
}
aE=cl
bI:cm=0
if cm<aE{goto bJ
}
cn=cm
bK:aF= *_i32(a,uint32(l0)+uint32(_consts[111]))
co=aF-O
cp=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if co<cp{goto bL
}
aG=cp
bM:cq=0
if cq<aG{goto bN
}
cr=cq
bO:aH=at+P*aF+O
aI=8
aJ=e3
bP:if cn!=aJ{goto bQ
}
cw=aI&255
if ar&1!=0{cx=cw
cy=aD
goto a5
}
n=cw
d=aD
t=b6
goto bg
bF:e1=0
b7=O-N
e2= *_i32(a,uint32(l0)+uint32(_consts[113]))
b8=e2-P
b9=int32(*(*uint8)(unsafe.Add(a,_consts[91])))
if b8<b9{goto bR
}
au=b9
bS:ca=0
if ca<au{goto bT
}
cb=ca
bU:av= *_i32(a,uint32(l0)+uint32(_consts[111]))
cc=av-b7
cd=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if cc<cd{goto bV
}
aw=cd
bW:ce=0
if ce<aw{goto bX
}
cf=ce
bY:ax=at+P*av+b7
ay=8
az=e1
bZ:if cb!=az{goto b0
}
aD=ay&255
goto bG
bR:au=b8
goto bS
bT:cb=au
goto bU
bV:aw=cc
goto bW
bX:cf=aw
goto bY
b0:aA=cf
aB=ay
aC=ax
b1:if aA==0{ax=ax+av
ay=aB
az=az+1
goto bZ
}
cg=aB&255
ch=int32(*_u8(a,uint32(aC)))
if uint32(cg)<uint32(ch){goto b2
}
ci=ch
b3:cj=1
aA=aA-cj
aB=ci
aC=aC+cj
goto b1
b2:ci=cg
goto b3
bH:aE=ck
goto bI
bJ:cn=aE
goto bK
bL:aG=co
goto bM
bN:cr=aG
goto bO
bQ:aK=cr
aL=aI
aM=aH
b4:if aK==0{aH=aH+aF
aI=aL
aJ=aJ+1
goto bP
}
cs=aL&255
ct=int32(*_u8(a,uint32(aM)))
if uint32(cs)<uint32(ct){goto b5
}
cu=ct
b6:cv=1
aK=aK-cv
aL=cu
aM=aM+cv
goto b4
b5:cu=cs
goto b6
a6:aN=cA
goto a7
a8:cD=aN
goto a9
ba:aP=cE
goto bb
bc:cH=aP
goto bd
bf:aT=cH
aU=aR
aV=aQ
b7:if aT==0{aQ=aQ+aO
aR=aU
aS=aS+1
goto be
}
cI=aU&255
cJ=int32(*_u8(a,uint32(aV)))
if uint32(cI)<uint32(cJ){goto b8
}
cK=cJ
b9:cL=1
aT=aT-cL
aU=cK
aV=aV+cL
goto b7
b8:cK=cI
goto b9
u:aW=n
cO=d
cP=t
cQ=base.B2i32(d==t)|base.B2i32(n==t)|base.B2i32(n==d)
goto bi
bk:if z!=255{goto ca
}
cU=0
cb:g=cU
goto s
ca:cU=z
goto cb
bl:cV=R
goto bm
bn:u=B+(A^ -1)
goto d
bo:if g<cX{aX=A
goto t
}
if!(0<h){u=0-h<<1
goto d
}
cY=1
u=h<<(uint(cY)%32)-cY
goto d
bp:if!(0<h){u=0-h<<1
goto d
}
cZ=1
u=h<<(uint(cZ)%32)-cZ
goto d
bq:e9= *_i32(a,uint32(l0)+uint32(_consts[113]))
c2=e9-l3
c3=int32(*_u8(a,uint32(l5)+uint32(_consts[91])))
if c2<c3{goto cc
}
aY=c3
cd:c4=0
if c4<aY{goto ce
}
c5=c4
cf:aZ= *_i32(a,uint32(l0)+uint32(_consts[111]))
c6=aZ-l4
c7=int32(*_u8(a,uint32(l5)+uint32(_consts[90])))
if c6<c7{goto cg
}
a0=c7
ch:c8=0
if c8<a0{goto ci
}
c9=c8
cj:a1=c1+l3*aZ+l4
a2=8
a3=0
ck:if c5!=a3{goto cl
}
a7=a2&255
goto br
cc:aY=c2
goto cd
ce:c5=aY
goto cf
cg:a0=c6
goto ch
ci:c9=a0
goto cj
cl:a4=c9
a5=a2
a6=a1
cm:if a4==0{a1=a1+aZ
a2=a5
a3=a3+1
goto ck
}
da=a5&255
db=int32(*_u8(a,uint32(a6)))
if uint32(da)<uint32(db){goto cn
}
dc=db
co:dd=1
a4=a4-dd
a5=dc
a6=a6+dd
goto cm
cn:dc=da
goto co
bs:fa=int32(*_u16(a,uint32(dg)+155))
dh=int32(uint32(fa)>>3)&1
goto bt
bu:fc=int32(*_u16(a,uint32(df)+155))
di=int32(uint32(fc)>>3)&1
goto bv
bw:dU=0
goto bx
aF:dr=dq
goto aG
ak:C=l1+S
fh= *_i32(a,uint32(l2+ba))
*_i32(a,uint32(C+12))=fh
fi= *_i32(a,uint32(l2+bb))
*_i32(a,uint32(C+8))=fi
fj= *_i32(a,uint32(l2+bc))
*_i32(a,uint32(C+16))=fj
fk= *_i32(a,uint32(l2+bd))
*_i32(a,uint32(C+20))=fk
v=4
fl= *_i32(a,uint32(l2+a9))
*_i32(a,uint32(C+v))=fl
a9=a9+v
ba=ba+v
bb=bb+v
S=S+72
bc=bc+v
bd=bd+v
goto aj
al:du=dt
goto am
an:dy=dw
goto ao
aq:bh=dy
bi=bg
cp:if bh==0{bf=bf+1
bg=bg+d3<<2
goto ap
}
fo= *_i32(a,uint32(l1)+uint32(_consts[89]))
*_i32(a,uint32(fo+bi))=b
bh=bh-1
bi=bi+4
goto cp
ar:fq=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if fq==0{goto o
}
fr= *_i32(a,uint32(l0)+uint32(_consts[140]))
if fr==0{goto o
}
goto as
k:m.G0=e- -64
return
g:fI= *_i32(a,uint32(l0)+uint32(_consts[87]))
fJ= *_i32(a,uint32(fI)+52)
if fJ==0{goto k
}
fK= *_i32(a,uint32(l0)+uint32(_consts[111]))
dF=fK-l4
if dF<i{goto cq
}
dG=i
cr:fL= *_i32(a,uint32(l0)+uint32(_consts[113]))
dH=fL-l3
if dH<r{goto cs
}
dI=r
ct:bn=0
dJ=1
dK=(dI+dJ)>>(uint(dJ)%32)
if bn<dK{goto cu
}
dL=bn
cv:dM=1
dN=(dG+dM)>>(uint(dM)%32)
dO=0
if dO<dN{goto cw
}
dP=dO
cx:fM= *_i32(a,uint32(l0)+uint32(_consts[127]))
fN= *_i32(a,uint32(fM)+76)
fO= *_i32(a,uint32(l0)+uint32(_consts[111]))
bo=1
dQ=(fO+bo)>>(uint(bo)%32)
bp=bn
bq=fN+dQ*int32(uint32(l3)>>(uint(bo)%32))<<3+l4<<2&-8
cy:if base.B2i32(bp==dL)==0{goto cz
}
goto k
at:fv=int32(*_i8(a,uint32(l2)+16))
if fv<=0{goto g
}
goto au
aw:fA= *_i32(a,uint32(bj-4))
fB=Fn27145(m,fA,o,dA)
a=m.M
T=fB
goto ax
ay:dB=4
goto az
aA:fD= *_i32(a,uint32(E)+8)
fE= *_i32(a,uint32(bj-fD<<2))
fF=Fn27145(m,fE,o,dA)
a=m.M
U=fF
goto aB
p:bm=bl+T
goto q
aC:bm=bl+U
goto q
aD:dC=22
goto aE
cq:dG=dF
goto cr
cs:dI=dH
goto ct
cu:dL=dK
goto cv
cw:dP=dN
goto cx
cz:w=bq
br=0
cA:if br==dP{bp=bp+1
bq=bq+dQ<<3
goto cy
}
dR=0
*_i32(a,uint32(w))=dR
fP=255
*_u8(a,uint32(w)+4)=uint8(fP)
V=dR
W=l2+10
cB:if V==2{goto cC
}
bs=int32(*_i8(a,uint32(V+(l2+8)+8)))
if bs<=0{goto i
}
fQ=int32(*_u8(a,uint32(l0+259760+bs)))
if fQ!=0{goto i
}
dS=W-2
fR=int32(*_u16(a,uint32(dS)))
if uint32((fR-4096)&65535)<57345{goto i
}
fS=int32(*_u16(a,uint32(W)))
if uint32((fS-4096)&65535)<57345{goto i
}
*_u8(a,uint32(w)+4)=uint8(bs)
fT= *_i32(a,uint32(dS))
*_i32(a,uint32(w))=fT
i:V=V+1
W=W+4
goto cB
cC:w=w+8
br=br+1
goto cA
}
func Fn29047(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cS,e,b,T,aL,cT,cU,cV,t,cW,U,cX,u,cY,aM,cZ int32
var aN,c0,aO,c1,V,aP,c2,c3,c4,c5,aQ,W,v,c6,c7,c8 int32
var aR,c9,da,db,dc,aS,dd,de,X,df,dg,aT,aU,aV,h,Y int32
var w,aW,aX,dh,aY,di,aZ,a0,dj,dk,dl,dm,x,a1,a2,a3 int32
var dn,a4,do,dp,a5,Z,aa,dq,dr,ds,dt,y,a6,z,du,dv int32
var a7,a8,a9,ba,bb,dw,dx,dy,dz,ab,dA,bc,ac,dB,dC,bd int32
var dD,dE,A,dF,ad,be,dG,dH,bf,dI,bg,ae,bh,B,dJ,dK int32
var dL,bi,af,bj,i,dM,dN,dO,bk,dP,dQ,j,bl,ag,bm,C int32
var dR,bn,ah,bo,D,dS,bp,ai,bq,E,dT,br,aj,bs,F,dU int32
var bt,dV,G,H,dW,bu,ak,bv,k,dX,dY,dZ,bw,d0,bx,by int32
var bz,al,bA,l,d1,d2,d3,bB,bC,c,d4,d5,d6,d7,am,bD int32
var bE,bF,bG,bH,an,bI,bJ,d8,d9,ea,n,ao,bK,ap,bL,aq int32
var ar,I,eb,ec,o,as,bM,ed,ee,J,ef,eg,eh,ei,ej,bN int32
var bO,ek,el,bP,bQ,at,au,em,en,eo,ep,eq,K,L,er,bR int32
var es,bS,et,av,eu,p,ev,ew,aw,ex,bT,bU,d,ax,N,bV int32
var bW,q,bX,ey,bY,ez,eA,eB,bZ,eC,b0,b1,eD,b2,eE,eF int32
var eG,eH,eI,eJ,b3,eK,b4,eL,b5,eM,b6,b7,f,b8,eN,ay int32
var az,aA,eO,eP,eQ,b9,ca,O,eR,eS,r,cb,cc,eT,cd,eU int32
var aB,aC,aD,eV,eW,eX,ce,aE,eY,eZ,e0,e1,e2,e3,s,e4 int32
var e5,e6,P,cf,cg,Q,aF,ch,R,ci,aG,cj,ck,cl,e7,e8 int32
var aH,cm,cn,e9,co,cp,g,aI,fa,cq,cr,fb,fc int32
var cs,ct,fd,fe,ff,fg,cu,cv,aJ,fh,fi,cw,S,cx,cy,cz int64
var fj,cA,cB,fk,cC,cD,cE,fl,cF,cG,fm,fn,cH,cI int64
var fo,fp,fq,cJ,cK,cL,cM,cN,cO,cP,aK,cQ,cR float64
cS=m.G0
e=cS-16
m.G0=e
b= *_i32(a,uint32(l0))
T= *_i32(a,uint32(l0)+uint32(_consts[87]))
aL= -1
cT= *_i32(a,uint32(b)+uint32(_consts[141]))
if cT==0{t=aL
goto h
}
cU=int32(*_u8(a,uint32(l0)+uint32(_consts[142])))
if cU!=1{t=aL
goto h
}
cV= *_i32(a,uint32(l0)+uint32(_consts[143]))
t=cV
h:cW=int32(*_u8(a,uint32(T)+76))
base.MemoryCopy(m,l0+259776,l1,int32(1128))
U= *_i32(a,uint32(l0)+uint32(_consts[144]))
if U!=0{goto H
}
I:aN= *_i32(a,uint32(l1)+896)
if aN!=0{goto J
}
c4= *_i32(a,uint32(l1)+884)
if c4!=0{goto K
}
dc= *_i32(a,uint32(l1)+892)
if dc==2{goto L
}
base.MemoryFill(m,l0+258092,int32(0),int32(648))
b: *_i32(a,uint32(l0)+uint32(_consts[145]))=l0+258760
dg= *_i32(a,uint32(T)+72)
*_i32(a,uint32(l0)+uint32(_consts[146]))=dg
aT= *_i32(a,uint32(l1)+268)
if aT!=4{goto M
}
aU=0
N: *_i32(a,uint32(l0)+uint32(_consts[147]))=aU
fd= *_i64(a,uint32(l0)+uint32(_consts[148]))
fe= *_i64(a,uint32(l0)+uint32(_consts[149]))
ff= *_i64(a,uint32(l0)+uint32(_consts[150]))
fg= *_i64(a,uint32(l0)+uint32(_consts[151]))
aV=0
*_i32(a,uint32(b)+uint32(_consts[152]))=aV
*_i64(a,uint32(b)+uint32(_consts[153]))=fg
*_i64(a,uint32(b)+uint32(_consts[154]))=ff
*_i64(a,uint32(b)+uint32(_consts[155]))=fe
*_i64(a,uint32(b)+uint32(_consts[156]))=fd
h=aV
Y=24072
O:if h==32{goto P
}
a3=int32(*_u8(a,uint32(h+b)+uint32(_consts[156])))
if base.B2i32(28<=uint32(a3))&base.B2i32(a3!=32)!=0{goto d
}
dn= *_i32(a,uint32(b)+uint32(_consts[152]))
*_i32(a,uint32(b)+uint32(_consts[152]))=int32(int64(dn)|int64(int32(1)<<(uint(h)%32)))
a4=b+Y
do= *_i32(a,uint32(a4))
if do!=0{goto d
}
dp=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(dp)<65488{goto i
}
a5=65488
Z=Fn26112(m,a5)
a=m.M
if Z==0{goto i
}
base.MemoryFill(m,Z,int32(0),a5)
aa=Z
Q: *_i32(a,uint32(a4))=aa
if aa!=0{goto d
}
dq= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn26098(m,dq,2,9159761,0)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
d:h=h+1
Y=Y+4
goto O
H:cX= *_i32(a,uint32(U))
u=cX
R:if u!=0{goto S
}
*_i64(a,uint32(U))=0
aM= *_i32(a,uint32(l0)+uint32(_consts[144]))
if aM!=0{goto T
}
U: *_i32(a,uint32(l0)+uint32(_consts[144]))=0
goto I
S:cY= *_i32(a,uint32(u)+664)
Fn26114(m,u)
a=m.M
u=cY
goto R
T:cZ= *_i32(a,uint32(aM-4))
Fn38023(m,cZ)
a=m.M
goto U
J:c0=int32(*_u8(a,uint32(l0)+uint32(_consts[94])))
if c0!=0{goto b
}
aO=648
base.MemoryCopy(m,l0+258092,aN*aO+25368888,aO)
c1=int32(*_u8(a,uint32(l1)+304))
if c1==1{goto V
}
W:aP= *_i32(a,uint32(l0)+uint32(_consts[87]))
c2= *_i32(a,uint32(aP)+72)
*_i32(a,uint32(l0)+uint32(_consts[157]))=c2
c3= *_i32(a,uint32(aP)+92)
if c3!=1{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[158]))=0
goto b
V:V=0
*_i32(a,uint32(l0)+uint32(_consts[159]))=V
cs=0
*_i64(a,uint32(l0)+uint32(_consts[160]))=cs
*_i64(a,uint32(l0)+uint32(_consts[161]))=cs
base.MemoryFill(m,l0+258216,V,int32(168))
base.MemoryFill(m,l0+258488,V,int32(200))
goto W
K:c5=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(c5)<8{goto j
}
aQ=8
W=Fn26112(m,aQ)
a=m.M
if W==0{goto j
}
base.MemoryFill(m,W,int32(0),aQ)
v=W
X: *_i32(a,uint32(l0)+uint32(_consts[144]))=v
if v!=0{goto Y
}
c6= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn26098(m,c6,2,8951311,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *_i32(a,uint32(l0)+uint32(_consts[144]))
aR=c8
Z:c9= *_i32(a,uint32(l1)+884)
da= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn28569(m,aR,c9,da)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
goto b
j:v=0
goto X
Y:aR=v
goto Z
a:return
L:aS= *_i32(a,uint32(l0)+uint32(_consts[87]))
dd= *_i32(a,uint32(aS)+72)
*_i32(a,uint32(l0)+uint32(_consts[157]))=dd
de=int32(*_u8(a,uint32(l1)+304))
if de==1{goto aa
}
ab:df= *_i32(a,uint32(aS)+92)
if df!=1{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[158]))=0
goto b
aa:X=0
*_i32(a,uint32(l0)+uint32(_consts[159]))=X
ct=0
*_i64(a,uint32(l0)+uint32(_consts[160]))=ct
*_i64(a,uint32(l0)+uint32(_consts[161]))=ct
base.MemoryFill(m,l0+258216,X,int32(168))
base.MemoryFill(m,l0+258488,X,int32(200))
goto ab
M:aU=aT
goto N
k:dw= *_i32(a,uint32(l0)+uint32(_consts[162]))
if dw!=0{goto ac
}
dx= *_i32(a,uint32(l0))
dy= *_i32(a,uint32(dx)+uint32(_consts[141]))
if dy==0{goto ad
}
dz=int32(*_u8(a,uint32(l0)+uint32(_consts[163])))
ab=base.B2i32(dz==1)
l:if ab!=0{goto ae
}
af:bc=18
ac=0
dB=Fn27568(m,l0)
a=m.M
if dB==ac{A=ac
goto e
}
dC= *_i32(a,uint32(l0)+uint32(_consts[143]))
if dC!=0{A=ac
goto e
}
bd=1
dD=int32(*_u8(a,uint32(l0)+uint32(_consts[163])))
if dD==bd{A=bd
goto e
}
dE= *_i32(a,uint32(l0)+uint32(_consts[164]))
A=base.B2i32(1<dE)
e:if A==0{ad=bc
goto m
}
dF= *_i32(a,uint32(l0)+uint32(_consts[165]))
if dF!=0{goto ag
}
ad=bc
m: *_i32(a,uint32(b)+uint32(_consts[166]))=ad
ag:be=0
*_u16(a,uint32(l0)+uint32(_consts[167]))=uint16(be)
dG=int32(*_u8(a,uint32(l1)+303))
dH=int32(*_u8(a,uint32(l1)+876))
if dH!=0{goto ah
}
bf=dG^1
ai: *_u8(a,uint32(l0)+uint32(_consts[168]))=uint8(bf)
dI= *_i32(a,uint32(l0)+uint32(_consts[169]))
if dI!=0{goto n
}
bg=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(20480))){B=bg
goto o
}
ae=Fn38022(m,20499)
a=m.M
if ae==0{B=bg
goto o
}
bh=(ae+19)& -16
*_i32(a,uint32(bh-4))=ae
B=bh
o: *_i32(a,uint32(l0)+uint32(_consts[169]))=B
if B!=0{goto n
}
dJ= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn26098(m,dJ,2,8669459,0)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
n:dL= *_i32(a,uint32(l0)+uint32(_consts[170]))
if dL==0{goto aj
}
ak:dP= *_i32(a,uint32(l0)+uint32(_consts[171]))
if dP==0{goto p
}
dQ= *_i32(a,uint32(l0)+uint32(_consts[172]))
if dQ!=0{goto q
}
j= *_i32(a,uint32(l0)+uint32(_consts[93]))
bl=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(32768))){C=bl
goto r
}
ag=Fn38022(m,32787)
a=m.M
if ag==0{C=bl
goto r
}
bm=(ag+19)& -16
*_i32(a,uint32(bm-4))=ag
C=bm
r: *_i32(a,uint32(l0)+uint32(_consts[172]))=C
if C==0{goto al
}
am:bn=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(32768))){D=bn
goto s
}
ah=Fn38022(m,32787)
a=m.M
if ah==0{D=bn
goto s
}
bo=(ah+19)& -16
*_i32(a,uint32(bo-4))=ah
D=bo
s: *_i32(a,uint32(l0)+uint32(_consts[173]))=D
if D==0{goto an
}
ao:bp=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(32768))){E=bp
goto t
}
ai=Fn38022(m,32803)
a=m.M
if ai==0{E=bp
goto t
}
bq=(ai+35)& -32
*_i32(a,uint32(bq-4))=ai
E=bq
t: *_i32(a,uint32(l0)+uint32(_consts[174]))=E
if E==0{goto ap
}
aq:br=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(32768))){F=br
goto u
}
aj=Fn38022(m,32803)
a=m.M
if aj==0{F=br
goto u
}
bs=(aj+35)& -32
*_i32(a,uint32(bs-4))=aj
F=bs
u: *_i32(a,uint32(l0)+uint32(_consts[175]))=F
if F==0{goto ar
}
as:bt=Fn26111(m,8,32768)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[176]))=bt
if bt!=0{goto q
}
Fn26098(m,j,2,8863632,0)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
q:G=0
at:if G==8{goto p
}
H=l0+G
dW= *_i32(a,uint32(H)+uint32(_consts[177]))
if dW==0{goto au
}
av:G=G+4
goto at
aw:ds= *_i32(a,uint32(l0)+uint32(_consts[178]))
dt= *_i32(a,uint32(e)+12)
y=ds
ax:if y<=0{goto v
}
if a1<<(uint(y)%32)<=dt{goto v
}
a6=y-1
*_i32(a,uint32(l0)+uint32(_consts[178]))=a6
y=a6
goto ax
w:goto aw
P:w=int32(*_u8(a,uint32(b)+uint32(_consts[156])))
if 28<=uint32(w){goto k
}
aW=int32(*_u8(a,uint32(T)+321))
aX= *_i32(a,uint32(l0)+uint32(_consts[87]))
dh=int32(*_i8(a,uint32(aX)+69))
fo=Fn29241(m,w*80+25383696,aW,dh)
a=m.M
cu= *_i64(a,uint32(l0)+uint32(_consts[179]))
cv=base.I64_trunc_sat_f64_s(base.F64_mul(fo,float64(0.7)))
if cu<cv{goto ay
}
aJ=cv
az: *_i64(a,uint32(l0)+uint32(_consts[179]))=aJ
aY= *_i32(a,uint32(l0))
di= *_i32(a,uint32(aY)+uint32(_consts[180]))
aZ= *_i32(a,uint32(di)+12)
if aZ!=0{goto aA
}
aB: *_i64(a,uint32(l0)+uint32(_consts[181]))=1095216660480
a0=w*80
dj= *_i32(a,uint32(a0)+uint32(_consts[182]))
*_i32(a,uint32(e+12))=dj
dk= *_i32(a,uint32(a0)+uint32(_consts[183]))
*_i32(a,uint32(e+8))=dk
dl= *_i32(a,uint32(l0)+uint32(_consts[184]))
dm= *_i32(a,uint32(e)+8)
x=dl
aC:a1=int32(1)<<(uint(x)%32)
if x<=0{goto w
}
if a1<=dm{goto w
}
a2=x-1
*_i32(a,uint32(l0)+uint32(_consts[184]))=a2
x=a2
goto aC
ay:aJ=cu
goto az
aA:fp= *_f64(a,uint32(aZ)+176)
*_i64(a,uint32(aY)+uint32(_consts[185]))=base.I64_trunc_sat_f64_s(base.F64_div(base.F64_mul(fp,base.F64_convert_i64_s(aJ)),float64(1e+07)))
goto aB
i:aa=0
goto Q
aD:z=w*80
du=int32(*_u8(a,uint32(aX)+57))
fh= *_i64(a,uint32(z)+uint32(_consts[186]))
if du!=0{goto aE
}
dv=int32(*_u8(a,uint32(z)+uint32(_consts[187])))
if uint32(dv)<8{goto aF
}
a7=72
aG:if aW!=0{goto aH
}
a8=64
aI:fq= *_f64(a,uint32(z+25383696+a8))
fi= *_i64(a,uint32(z)+uint32(_consts[188]))
cJ=base.F64_mul(fq,base.F64_div(base.F64_convert_i64_s(fh),base.F64_convert_i64_s(fi)))
cK=float64(0.8)
if base.F64_gt(cJ,cK)!=0{goto aJ
}
cL=cK
aK:cM=cL
aL:a9= *_i32(a,uint32(l0)+uint32(_consts[189]))
ba=base.I32_trunc_sat_f64_u(base.F64_mul(cM,float64(100)))
if uint32(ba)<uint32(a9){goto aM
}
bb=ba
aN: *_i32(a,uint32(l0)+uint32(_consts[189]))=bb
goto k
v:goto aD
aE:cM=float64(0.8)
goto aL
aF:a7=64
goto aG
aH:a8=a7
goto aI
aJ:cL=cJ
goto aK
aM:bb=a9
goto aN
ac:ab=0
goto l
ad:ab=1
goto l
ae:dA= *_i32(a,uint32(l1)+196)
if dA==3{ad=16
goto m
}
goto af
ah:bf=be
goto ai
aj:bi=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(32768))){i=bi
goto x
}
af=Fn38022(m,32803)
a=m.M
if af==0{i=bi
goto x
}
bj=(af+35)& -32
*_i32(a,uint32(bj-4))=af
i=bj
x: *_i32(a,uint32(l0)+uint32(_consts[170]))=i
if i!=0{goto aO
}
dM= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn26098(m,dM,2,8465236,0)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO= *_i32(a,uint32(l0)+uint32(_consts[170]))
bk=dO
aP: *_i32(a,uint32(l0)+uint32(_consts[190]))=bk
goto ak
aO:bk=i
goto aP
p:d0= *_i32(a,uint32(l0)+uint32(_consts[191]))
if d0==0{goto aQ
}
aR:bC=0
*_u8(a,uint32(l0)+uint32(_consts[192]))=uint8(bC)
*_u16(a,uint32(l0)+uint32(_consts[106]))=uint16(bC)
Fn27012(m,l0+253536)
a=m.M
c= *_i32(a,uint32(l0)+uint32(_consts[193]))
if c!=0{goto aS
}
aT:cw= *_i64(a,uint32(b)+uint32(_consts[194]))
S= *_i64(a,uint32(b)+uint32(_consts[195]))
if cw<S{goto aU
}
cx=S
aV: *_i64(a,uint32(b)+uint32(_consts[194]))=cx
cy= *_i64(a,uint32(b)+uint32(_consts[196]))
if cy<S{goto aW
}
cz=S
aX: *_i64(a,uint32(b)+uint32(_consts[196]))=cz
cN= *_f64(a,uint32(l0)+uint32(_consts[197]))
if base.F64_lt(cN,float64(0.1))!=0{goto aY
}
cO=cN
aZ: *_f64(a,uint32(l0)+uint32(_consts[197]))=cO
d5= *_i32(a,uint32(l0)+uint32(_consts[95]))
d6= *_i32(a,uint32(l0)+uint32(_consts[198]))
d7=Fn26207(m,d5,d6)
a=m.M
am= *_i32(a,uint32(l0)+uint32(_consts[199]))
*_i32(a,uint32(l0)+uint32(_consts[200]))=am
cP=float64(2.147483647e+09)
fj= *_i64(a,uint32(l0)+uint32(_consts[179]))
aK= *_f64(a,uint32(l0)+uint32(_consts[197]))
cQ=Fn37889(m,base.F64_div(base.F64_convert_i64_s(fj),aK))
a=m.M
if base.F64_ge(cQ,cP)!=0{goto a0
}
cR=cQ
a1:bD=base.I32_trunc_sat_f64_s(cR)
*_i32(a,uint32(l0)+uint32(_consts[201]))=bD
cA=2147483647
cB=base.I64_extend_i32_s(bD)
fk=int64(*_i32(a,uint32(l0)+uint32(_consts[202])))
cC=base.I64_div_s(cB*fk,int64(100))
if cA<=cC{goto a2
}
cD=cC
a3:bE=base.I32_wrap_i64(cD)
if bE<=200{goto a4
}
bF=bE
a5: *_i32(a,uint32(l0)+uint32(_consts[203]))=bF
bG=d7*250
cE=2147483647
fl=int64(*_i32(a,uint32(l0)+uint32(_consts[204])))
cF=base.I64_div_s(cB*fl,int64(100))
if cE<=cF{goto a6
}
cG=cF
a7:bH=base.I32_wrap_i64(cG)
if bH<bG{goto a8
}
an=bH
a9:if an<=2025000{goto ba
}
bI=an
bb: *_i32(a,uint32(l0)+uint32(_consts[205]))=bI
bJ= *_i32(a,uint32(l0)+uint32(_consts[206]))
if bJ==0{goto bc
}
n=bJ
bd:if am==0{goto be
}
I=am
bf:eb= *_i32(a,uint32(l0))
ec= *_i32(a,uint32(eb)+uint32(_consts[141]))
if ec!=0{goto bg
}
o=250
bh: *_i32(a,uint32(l0)+uint32(_consts[207]))=o
if o<I{goto bi
}
as=I
bj:if n<as{goto bk
}
bM=as
bl: *_i32(a,uint32(l0)+uint32(_consts[208]))=bM
fm= *_i64(a,uint32(l1)+184)
*_i64(a,uint32(l0)+uint32(_consts[209]))=fm
ed= *_i32(a,uint32(l0)+uint32(_consts[210]))
if ed!=0{goto f
}
ee= *_i32(a,uint32(l0)+uint32(_consts[211]))
if ee!=0{goto f
}
J=0
bm:if J==16{goto f
}
*_i32(a,uint32(J+(b+45132)))=0
J=J+4
goto bm
al:Fn26098(m,j,2,9426843,0)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
goto am
an:Fn26098(m,j,2,9418720,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto ao
ap:Fn26098(m,j,2,9418025,0)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto aq
ar:Fn26098(m,j,2,9430738,0)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
goto as
au:bu=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(98304))){k=bu
goto y
}
ak=Fn38022(m,98339)
a=m.M
if ak==0{k=bu
goto y
}
bv=(ak+35)& -32
*_i32(a,uint32(bv-4))=ak
k=bv
y: *_i32(a,uint32(H)+uint32(_consts[177]))=k
if k!=0{goto bn
}
dX= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn26098(m,dX,2,9159598,0)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
dZ= *_i32(a,uint32(H)+uint32(_consts[177]))
bw=dZ
bo: *_i32(a,uint32(H)+uint32(_consts[212]))=bw
goto av
bn:bw=k
goto bo
aQ:bx=20480
by=cW*bx
bz=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(by+bx)){l=bz
goto z
}
al=Fn38022(m,by+20499)
a=m.M
if al==0{l=bz
goto z
}
bA=(al+19)& -16
*_i32(a,uint32(bA-4))=al
l=bA
z: *_i32(a,uint32(l0)+uint32(_consts[191]))=l
if l!=0{goto bp
}
d1= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn26098(m,d1,2,9049957,0)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
d3= *_i32(a,uint32(l0)+uint32(_consts[191]))
bB=d3
bq: *_i32(a,uint32(l0)+uint32(_consts[213]))=bB
goto aR
bp:bB=l
goto bq
aS:d4=1
*_u8(a,uint32(l0)+uint32(_consts[214]))=uint8(d4)
*_i32(a,uint32(c)+uint32(_consts[215]))=c+524296
*_i32(a,uint32(c)+uint32(_consts[216]))=c+458752
*_i32(a,uint32(c)+uint32(_consts[217]))=c+327684
*_i32(a,uint32(c)+uint32(_consts[218]))=c+196616
*_i32(a,uint32(c)+uint32(_consts[219]))=c+65548
goto aT
aU:cx=cw
goto aV
aW:cz=cy
goto aX
aY:cO=float64(30)
goto aZ
a0:cR=cP
goto a1
a2:cD=cA
goto a3
a4:bF=200
goto a5
a6:cG=cE
goto a7
a8:an=bG
goto a9
ba:bI=2025000
goto bb
bc:d8= *_i32(a,uint32(l0)+uint32(_consts[220]))
d9= *_i32(a,uint32(l0)+uint32(_consts[221]))
ea=Fn29488(m,d8,d9,aK)
a=m.M
n=ea
goto bd
be:ao=32
bK=base.I32_trunc_sat_f64_s(base.F64_mul(aK,float64(0.75)))
if ao<=bK{goto br
}
ap=bK
bs:bL=ap&1+ap
if n<bL{goto bt
}
aq=n
bu:if aq<=32{goto bv
}
ar=aq
bw: *_i32(a,uint32(l0)+uint32(_consts[200]))=ar
I=ar
goto bf
br:ap=ao
goto bs
bt:aq=bL
goto bu
bv:ar=ao
goto bw
bg:o=I+1
goto bh
bi: *_i32(a,uint32(l0)+uint32(_consts[200]))=o
as=o
goto bj
bk:bM=n
goto bl
f:ef=int32(*_u8(a,uint32(l1)+966))
eg=int32(*_u8(a,uint32(l0)+uint32(_consts[222])))
eh=ef|eg
*_u8(a,uint32(l0)+uint32(_consts[223]))=uint8(eh)
ei=int32(*_u8(a,uint32(l1)+876))
ej=ei<<2^4
*_u8(a,uint32(l0)+uint32(_consts[120]))=uint8(ej)
bN= *_i32(a,uint32(l0)+uint32(_consts[224]))
if bN<=0{goto A
}
bO= *_i32(a,uint32(l0)+uint32(_consts[225]))
if bO<=0{goto A
}
*_i32(a,uint32(l0)+uint32(_consts[226]))=bO
*_i32(a,uint32(l0)+uint32(_consts[227]))=bN
ek= *_i32(a,uint32(l0)+uint32(_consts[221]))
el= *_i32(a,uint32(l0)+uint32(_consts[220]))
at=el
au=ek
bx:em= *_i32(a,uint32(l0)+uint32(_consts[198]))
*_i32(a,uint32(l0)+uint32(_consts[198]))=au
en= *_i32(a,uint32(l0)+uint32(_consts[95]))
*_i32(a,uint32(l0)+uint32(_consts[95]))=at
eo= *_i32(a,uint32(l0)+uint32(_consts[228]))
if eo<at{goto B
}
if l2!=0{goto B
}
ep= *_i32(a,uint32(l0)+uint32(_consts[229]))
if au<=ep{goto C
}
B:Fn26218(m,l0+243744)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
K=0
by:if K==12{goto bz
}
L=l0+239092+K
er= *_i32(a,uint32(L))
Fn26114(m,er)
a=m.M
bR=L+12
es= *_i32(a,uint32(bR))
Fn26114(m,es)
a=m.M
bS=L+24
et= *_i32(a,uint32(bS))
Fn26114(m,et)
a=m.M
av=0
*_i32(a,uint32(bS))=av
*_i32(a,uint32(bR))=av
*_i32(a,uint32(L))=av
K=K+4
goto by
A:bP= *_i32(a,uint32(l0)+uint32(_consts[220]))
*_i32(a,uint32(l0)+uint32(_consts[227]))=bP
bQ= *_i32(a,uint32(l0)+uint32(_consts[221]))
*_i32(a,uint32(l0)+uint32(_consts[226]))=bQ
at=bP
au=bQ
goto bx
C:Fn28615(m,l0)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG= *_i32(a,uint32(l0)+uint32(_consts[95]))
if en==eG{goto bA
}
bB:eI=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if eI!=3{goto c
}
eJ= *_i32(a,uint32(l0)+uint32(_consts[113]))
b3= *_i32(a,uint32(l0)+uint32(_consts[230]))
eK= *_i32(a,uint32(l0)+uint32(_consts[111]))
b4= *_i32(a,uint32(l0)+uint32(_consts[231]))
eL= *_i32(a,uint32(l0)+uint32(_consts[114]))
b5= *_i32(a,uint32(eL)+40)
if b5!=0{goto bC
}
bD:if b3!=0{goto bE
}
b6=eJ
bF:if b4!=0{goto bG
}
b7=eK
bH:f=b6*b7
b8=1
if f!=0{goto bI
}
bJ:ay=f*b8
az=Fn26112(m,ay)
a=m.M
if az==0{goto D
}
if ay!=0{goto bK
}
bL:aA=az
bM:eO= *_i32(a,uint32(l0)+uint32(_consts[114]))
*_i32(a,uint32(eO)+40)=aA
if aA==0{goto bN
}
bO:b9= *_i32(a,uint32(l0)+uint32(_consts[164]))
if b9<2{goto c
}
ca=b9
O=0
bP:if ca<=O{goto c
}
eR= *_i32(a,uint32(l0)+uint32(_consts[232]))
eS= *_i32(a,uint32(l0)+uint32(_consts[233]))
r=eR+eS*O*13568
cb=0
*_i32(a,uint32(r)+uint32(_consts[234]))=cb
*_i64(a,uint32(r)+uint32(_consts[235]))=0
*_i32(a,uint32(r)+uint32(_consts[236]))=cb
cc= *_i32(a,uint32(r)+uint32(_consts[237]))
if cc!=0{goto bQ
}
bR:cd=1
if f!=0{goto bS
}
bT:aB=f*cd
aC=Fn26112(m,aB)
a=m.M
if aC==0{goto E
}
if aB!=0{goto bU
}
bV:aD=aC
bW: *_i32(a,uint32(r)+uint32(_consts[237]))=aD
if aD==0{goto bX
}
bY:eX= *_i32(a,uint32(l0)+uint32(_consts[164]))
ca=eX
O=O+1
goto bP
bz:eu= *_i32(a,uint32(l0)+uint32(_consts[238]))
Fn26114(m,eu)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[238]))=0
p= *_i32(a,uint32(l0)+uint32(_consts[239]))
ev= *_i32(a,uint32(l0)+uint32(_consts[87]))
ew=int32(*_u8(a,uint32(ev)+77))
if ew!=0{goto bZ
}
aw=3
b0:if p==0{goto F
}
ex= *_i32(a,uint32(p)+312)
Fn26114(m,ex)
a=m.M
bT=0
if bT<aw{goto b1
}
bU=bT
b2:d=p+252
ax=bU
b3:if ax==0{goto b4
}
q=0
*_i32(a,uint32(d))=q
*_i32(a,uint32(d+24))=q
*_i32(a,uint32(d+12))=q
bX=d+36
ey= *_i32(a,uint32(bX))
Fn26114(m,ey)
a=m.M
*_i32(a,uint32(bX))=q
bY=d+48
ez= *_i32(a,uint32(bY))
Fn26114(m,ez)
a=m.M
*_i32(a,uint32(bY))=q
d=d+4
ax=ax-1
goto b3
bZ:aw=1
goto b0
b5: *_i32(a,uint32(l0)+uint32(_consts[239]))=0
Fn29048(m,l0)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
Fn29049(m,l0)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
bZ= *_i32(a,uint32(l1)+32)
if bZ!=0{goto b6
}
eC= *_i32(a,uint32(l0)+uint32(_consts[95]))
b0=eC
b7: *_i32(a,uint32(l0)+uint32(_consts[228]))=b0
b1= *_i32(a,uint32(l1)+36)
if b1==0{goto b8
}
b2=b1
b9:eE=0
*_u8(a,uint32(l0)+uint32(_consts[240]))=uint8(eE)
*_i32(a,uint32(l0)+uint32(_consts[229]))=b2
goto C
F:goto b5
b1:bU=aw
goto b2
b4:N=244
ca:if N==252{goto cb
}
bV=p+N
bW= *_i32(a,uint32(bV))
if bW!=0{goto cc
}
cd:N=N+4
goto ca
cb:Fn26114(m,p)
a=m.M
goto F
cc:Fn26114(m,bW)
a=m.M
*_i32(a,uint32(bV))=0
goto cd
b6:b0=bZ
goto b7
b8:eD= *_i32(a,uint32(l0)+uint32(_consts[198]))
b2=eD
goto b9
c:ce=0
*_i32(a,uint32(l0)+uint32(_consts[241]))=ce
aE= *_i32(a,uint32(l0))
eY= *_i32(a,uint32(aE)+uint32(_consts[242]))
if eY==ce{goto ce
}
cf:e0=0
*_u8(a,uint32(l0)+uint32(_consts[243]))=uint8(e0)
e1= *_i32(a,uint32(aE)+uint32(_consts[244]))
if e1!=0{goto cg
}
s=aE
ch:e4= *_i32(a,uint32(l0)+uint32(_consts[165]))
e5= *_i32(a,uint32(l0)+uint32(_consts[164]))
if uint32(e4)<=uint32(e5){goto g
}
e6= *_i32(a,uint32(s)+uint32(_consts[244]))
if e6!=0{goto ci
}
fa= *_i32(a,uint32(l0)+uint32(_consts[245]))
cq=fa>>1
cr= *_i32(a,uint32(l0)+uint32(_consts[201]))
fb=base.I32_div_s(cr,int32(3))
if base.B2i32(fb<=cq)&base.B2i32(cq<=cr)!=0{goto g
}
*_i64(a,uint32(l0)+uint32(_consts[246]))=0
cI= *_i64(a,uint32(s)+uint32(_consts[247]))
*_i64(a,uint32(s)+uint32(_consts[194]))=cI
*_i64(a,uint32(s)+uint32(_consts[196]))=cI
g:if t!= -1{goto cj
}
ck:fc=int32(*_u8(a,uint32(l1)+311))
*_u8(a,uint32(l0)+uint32(_consts[248]))=uint8(fc)
m.G0=e+16
return
bA:eH= *_i32(a,uint32(l0)+uint32(_consts[198]))
if eH==em{goto c
}
goto bB
bC:eM= *_i32(a,uint32(b5-4))
Fn38023(m,eM)
a=m.M
goto bD
bE:b6=(b3+7)>>2& -2
goto bF
bG:b7=(b4+7)>>2& -2
goto bH
D:aA=0
goto bM
bI:eN=base.I32_div_u_s(int32(2147418101),f)
if uint32(eN)<uint32(b8){goto D
}
goto bJ
bK:base.MemoryFill(m,az,int32(0),ay)
goto bL
bN:eP= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn26098(m,eP,2,8695160,0)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
goto bO
bQ:eT= *_i32(a,uint32(cc-4))
Fn38023(m,eT)
a=m.M
goto bR
E:aD=0
goto bW
bS:eU=base.I32_div_u_s(int32(2147418101),f)
if uint32(eU)<uint32(cd){goto E
}
goto bT
bU:base.MemoryFill(m,aC,int32(0),aB)
goto bV
bX:eV= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn26098(m,eV,2,8695204,0)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
goto bY
ce:eZ=0
*_u8(a,uint32(l0)+uint32(_consts[249]))=uint8(eZ)
goto cf
cg:fn= *_i64(a,uint32(l1)+144)
Fn29679(m,l0,fn)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
e3= *_i32(a,uint32(l0))
s=e3
goto ch
ci:P=0
cf= *_i32(a,uint32(l0)+uint32(_consts[164]))
if P<cf{goto cl
}
cg=P
cm:Q=P
aF=P
cn:if base.B2i32(Q==cg)==0{goto co
}
goto g
cl:cg=cf
goto cm
co:ch= *_i32(a,uint32(l0)+uint32(_consts[232]))
R= *_i32(a,uint32(l0)+uint32(_consts[233]))
ci=R*13568
aG=ch+ci*Q
cj=aG+ci
ck= *_i32(a,uint32(cj-13044))
if ck!=0{goto cp
}
cq:e7= *_i32(a,uint32(aG)+536)
e8= *_i32(a,uint32(aG)+524)
aH=e8
cm=e7
cr:cn=cm>>1
e9=base.I32_div_s(aH,int32(3))
if base.B2i32(e9<=cn)&base.B2i32(cn<=aH)!=0{goto G
}
co=0
if co<R{goto cs
}
cp=co
ct:g=ch+aF*R
aI=cp
cu:if aI==0{goto G
}
*_i64(a,uint32(g+588))=0
cH= *_i64(a,uint32(g)+uint32(_consts[250]))
*_i64(a,uint32(g)+uint32(_consts[251]))=cH
*_i64(a,uint32(g)+uint32(_consts[252]))=cH
g=g+13568
aI=aI-1
goto cu
cp:cl= *_i32(a,uint32(cj-13032))
if cl!=0{aH=ck
cm=cl
goto cr
}
goto cq
G:Q=Q+1
aF=aF+13568
goto cn
cs:cp=R
goto ct
cj: *_i32(a,uint32(l0)+uint32(_consts[143]))=t
goto ck
}
func Fn29768(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var fj,b,fk,fl,bO,bP,V,l,d,W,fm,c,fn,fo,aO,fp int32
var fq,X,fr,Y,fs,n,ft,fu,fv,Z,fw,aP,bQ,bR,bS,bT int32
var bU,bV,bW,aQ,bX,aR,aS,aT,aa,bY,bZ,b0,b1,b2,b3,ab int32
var b4,fx,o,fy,E,b5,fz,x,b6,b7,b8,b9,fA,ca,cb,cc int32
var fB,ac,fC,fD,cd,fE,ce,cf,fF,p,fG,ad,aU,cg,ch,ci int32
var cj,fH,fI,ck,cl,aV,cm,cn,F,ae,fJ,co,q,aW,fK,cp int32
var fL,cq,cr,cs,ct,cu,cv,cw,cx,fM,cy,cz,aX,cA,af,cB int32
var cC,ag,aY,aZ,a0,G,H,cD,a1,fN,cE,f,ah,fO,cF,fP int32
var cG,cH,a2,cI,cJ,fQ,cK,fR,a3,fS,cL,ai,a4,cM,cN,fT int32
var cO,cP,a5,I,cQ,aj,fU,fV,J,fW,cR,g,fX,cS,fY,cT int32
var cU,a6,cV,cW,ak,fZ,cX,f0,f1,cY,al,a7,cZ,c0,f2,c1 int32
var c2,f3,am,f4,an,f5,y,f6,f7,f8,ao,f9,a8,c3,c4,c5 int32
var c6,c7,c8,c9,a9,da,ba,bb,bc,ap,db,dc,dd,de,df,dg int32
var aq,dh,ga,r,gb,K,di,gc,z,dj,dk,dl,dm,gd,dn,do int32
var dp,ge,ar,gf,gg,dq,gh,dr,ds,gi,s,gj,as,bd,dt,du int32
var dv,dw,gk,gl,dx,dy,dz,be,dA,dB,L,at,gm,dC,t,bf int32
var gn,dD,gp,dE,dF,dG,dH,dI,gq,dJ,dK,bg,dL,au,dM,dN int32
var av,bh,bi,bj,N,A,dO,bk,gr,dP,h,aw,gs,dQ,gt,dR int32
var dS,dT,dU,dV,dW,bl,gu,gv,gw,dX,ax,bm,dY,dZ,gx,d0 int32
var d1,bn,B,d2,ay,gy,gz,O,gA,d3,i,gB,d4,gC,d5,d6 int32
var d7,d8,bo,bp,gD,gE,gF,d9,az,bq,ea,eb,gG,ec,ed,gH int32
var aA,gI,aB,gJ,C,gK,gL,gM,aC,gN,br,ee,ef,eg,eh,ei int32
var ej,ek,bs,el,bt,bu,bv,aD,em,en,eo,ep,eq,er,aE,es int32
var gO,u,gP,P,et,gQ,D,eu,ev,ew,ex,gR,ey,ez,eA,gS int32
var aF,gT,gU,eB,gV,eC,eD,gW,v,gX,aG,bw,eE,eF,eG,eH int32
var gY,gZ,eI,bx,eJ,by,eK,aH,aI,g0,eL,w,bz,g1,eM,g2 int32
var eN,eO,eP,eQ,eR,g3,eS,eT,bA,eU,aJ,bB,eV,Q,eW,bC int32
var bD,bE,R,S,eX,bF,g4,eY,j,aK,g5,eZ,g6,e0,e1,bG int32
var e2,e3,bH,g7,g8,g9,e4,aL,bI,e5,e6,ha,e7,e8,bJ,T int32
var e9,aM,hb,hc,U,hd,fa,k,he,fb,hf,fc,fd,bK,bL,bM int32
var hg,hh,hi,fe,aN,bN,ff,fg,hj,fh,fi,hk,hl,hm,hn,ho int32
var hp,e int32
_,_,_,_,_,_=fO,fX,gs,gB,g5,he
fj=m.G0
b=fj-5408
m.G0=b
fk=int32(*_u8(a,uint32(l3)+uint32(_consts[253])))
fl=int32(*_u8(a,uint32(l3)+uint32(_consts[254])))
bO=1
bP=0
V=base.B2i32(l1!=bP)
l=l0+int32(uint32(fk+fl+bO)>>(uint(bO)%32))*7552+V*3776
d=l+43396
W=l0+l1*72
fm= *_i32(a,uint32(W)+16)
c=int32(*_u16(a,uint32(fm+l2<<1)))
if c==bP{goto p
}
aO=l0+224
fp=int32(*_u8(a,uint32(l4)+uint32(_consts[255])))
switch fp{case 0:goto q
case 1:goto r
case 2:goto s
default:e=0
}
a:m.G0=b+5408
return e
p:fn= *_i32(a,uint32(l5))
fo= *_i32(a,uint32(d+fn<<3)+4)
e=fo
goto a
t:ho= *_i32(a,uint32(l5)+4)
hp= *_i32(a,uint32(d+ho<<3+int32(uint32(aI)>>31)<<2+1568))
e=hp+bA
goto a
u:hm= *_i32(a,uint32(l5)+4)
hn= *_i32(a,uint32(d+hm<<3+int32(uint32(at)>>31)<<2+1568))
e=hn+bg
goto a
v:hk= *_i32(a,uint32(l5)+4)
hl= *_i32(a,uint32(d+hk<<3+int32(uint32(ae)>>31)<<2+1568))
e=hl+aX
goto a
r:gH=int32(*_i8(a,uint32(l3)+uint32(_consts[256])))
aA= *_i32(a,uint32(l3<<7+25324160+l4<<3))
gI= *_i32(a,uint32(W)+8)
aB=gI+l2<<6
gJ=Fn27033(m,l3)
a=m.M
C= *_i32(a,uint32(gJ<<2)+uint32(_consts[257]))
gK= *_i32(a,uint32(l5))
gL= *_i32(a,uint32(d+gK<<3))
if c!=1{goto w
}
x:u=0
if u<l1{v=u
goto b
}
gP= *_i32(a,uint32(l0)+uint32(_consts[89]))
P= *_i32(a,uint32(gP))
et=int32(*_u16(a,uint32(P)+155))
if et&128==0{goto y
}
D=1
z:eu=int32(1)<<(uint(l3)%32)
if eu&399376!=0{v=u
goto b
}
ev=int32(*_u8(a,uint32(l3)+uint32(_consts[253])))
if eu&99848!=0{goto A
}
if l6!=0{goto B
}
ex=1
gR=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l3)%32))&ex|D<<(uint(ex)%32))+uint32(_consts[261])))
ey=gR
C:ez=ey&255
if ez==0{v=u
goto b
}
eA=ez
D:gS= *_i32(a,uint32(aO+et&7<<2)+uint32(_consts[126]))
if gS!=0{v=u
goto b
}
aF= *_i32(a,uint32(D*24+eA<<2)+uint32(_consts[260]))
if D!=0{goto E
}
if aF<=0{v=u
goto b
}
gT=int32(*_u8(a,uint32(P)+79))
if gT!=0{goto F
}
eB=P+2
G:gV=int32(*_u8(a,uint32(eB)))
eC=l0+aF*3328+ev*832+33256
eD=gV
H:gW= *_i32(a,uint32(eC+eD<<6+l4<<2))
v=gW
b:gX=m.G0
aG=gX-16
m.G0=aG
bw=Fn29104(m,c,aG+12)
a=m.M
eE= *_i32(a,uint32(l0+gH*176+V*88+81200+bw<<2-4))
eF=int32(*_i16(a,uint32(bw<<1)+uint32(_consts[262])))
if 0<eF{goto I
}
eI=eE
J:m.G0=aG+16
bx=1
Fn29106(m,b+4096,aA,c,l3,bx,b)
a=m.M
eJ=eI+(v+gL)
by=l+44988
eK=c-bx
aH=int32(*_i16(a,uint32(aA+eK<<(uint(bx)%32))))
aI= *_i32(a,uint32(aB+aH<<2))
if aI!=0{goto K
}
eU=eJ
L:aJ=l+43548
bB=1
eV=4
Q=int32(int64(bB<<(uint(C)%32))+int64(eV))
eW=Q<<(uint(bB)%32)
bC=c-2
bD=c<<(uint(bB)%32)+aA-eV
bE=bC
R=eU
M:if 0<bE{goto N
}
T=int32(*_i16(a,uint32(aA+bC&(bC>>31)<<1)))
e9=int32(*_i8(a,uint32(b+T)))
aM= *_i32(a,uint32(aB+T<<2))
if aM==0{goto O
}
hc= *_i32(a,uint32(l5)+4)
U=3
hd= *_i32(a,uint32(d+hc<<(uint(U)%32)+int32(uint32(aM)>>29)&4+1568))
fa=aM>>31
k=aM^fa-fa
he=base.B2i32(uint32(k)<uint32(U))
if uint32(k)<uint32(U){goto P
}
fb=U
Q:hf= *_i32(a,uint32(aJ+e9<<5+fb<<2))
fc=hd+(hf+R)
if uint32(k)<uint32(U){e=fc
goto a
}
fd=6
bK=T>>(uint(C)%32)
bL=b+4096+(T-bK<<(uint(C)%32))+bK*Q
bM=1
hg=int32(*_u8(a,uint32(bL+bM)))
hh=int32(*_u8(a,uint32(bL+Q)))
hi=int32(*_u8(a,uint32(bL+eW)))
fe=int32(uint32(hg+hh+hi+bM)>>(uint(bM)%32))
if uint32(fd)<=uint32(fe){goto R
}
aN=fe
S:if T==0{bN=aN
goto e
}
if bK==0{bN=aN+7
goto e
}
bN=aN+14
e:ff=15
if uint32(ff)<=uint32(k){goto T
}
fg=k
U:hj= *_i32(a,uint32(by+bN*104+fg<<2-12))
fh=14
if uint32(fh)<uint32(k){goto V
}
fi=0
W:e=hj+fi+fc
goto a
s:f3=int32(*_i8(a,uint32(l3)+uint32(_consts[256])))
am= *_i32(a,uint32(l3<<7+25324160+l4<<3))
f4= *_i32(a,uint32(W)+8)
an=f4+l2<<6
f5=Fn27033(m,l3)
a=m.M
y= *_i32(a,uint32(f5<<2)+uint32(_consts[257]))
f6= *_i32(a,uint32(l5))
f7= *_i32(a,uint32(d+f6<<3))
if c!=1{goto X
}
Y:r=0
if r<l1{s=r
goto c
}
gb= *_i32(a,uint32(l0)+uint32(_consts[89]))
K= *_i32(a,uint32(gb))
di=int32(*_u16(a,uint32(K)+155))
if di&128==0{goto Z
}
z=1
aa:dj=int32(1)<<(uint(l3)%32)
if dj&399376!=0{s=r
goto c
}
dk=int32(*_u8(a,uint32(l3)+uint32(_consts[253])))
if dj&99848!=0{goto ab
}
if l6!=0{goto ac
}
dm=1
gd=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l3)%32))&dm|z<<(uint(dm)%32))+uint32(_consts[261])))
dn=gd
ad:do=dn&255
if do==0{s=r
goto c
}
dp=do
ae:ge= *_i32(a,uint32(aO+di&7<<2)+uint32(_consts[126]))
if ge!=0{s=r
goto c
}
ar= *_i32(a,uint32(z*24+dp<<2)+uint32(_consts[260]))
if z!=0{goto af
}
if ar<=0{s=r
goto c
}
gf=int32(*_u8(a,uint32(K)+79))
if gf!=0{goto ag
}
dq=K+2
ah:gh=int32(*_u8(a,uint32(dq)))
dr=l0+ar*3328+dk*832+33256
ds=gh
ai:gi= *_i32(a,uint32(dr+ds<<6+l4<<2))
s=gi
c:gj=m.G0
as=gj-16
m.G0=as
bd=Fn29104(m,c,as+12)
a=m.M
dt= *_i32(a,uint32(l0+f3*176+V*88+81200+bd<<2-4))
du=int32(*_i16(a,uint32(bd<<1)+uint32(_consts[262])))
if 0<du{goto aj
}
dx=dt
ak:m.G0=as+16
dy=2
Fn29106(m,b+4096,am,c,l3,dy,b)
a=m.M
dz=dx+(s+f7)
be=l+44988
dA=1
dB=c-dA
L=int32(*_i16(a,uint32(am+dB<<(uint(dA)%32))))
at= *_i32(a,uint32(an+L<<(uint(dy)%32)))
if at!=0{goto al
}
dL=dz
am:au=l+43548
dM=1
dN=4
av=int32(int64(dM<<(uint(y)%32))+int64(dN))
bh=c-2
bi=bh
bj=c<<(uint(dM)%32)+am-dN
N=dL
an:if 0<bi{goto ao
}
B=int32(*_i16(a,uint32(am+bh&(bh>>31)<<1)))
d2=int32(*_i8(a,uint32(b+B)))
ay= *_i32(a,uint32(an+B<<2))
if ay==0{goto ap
}
gz= *_i32(a,uint32(l5)+4)
O=3
gA= *_i32(a,uint32(d+gz<<(uint(O)%32)+int32(uint32(ay)>>29)&4+1568))
d3=ay>>31
i=ay^d3-d3
gB=base.B2i32(uint32(i)<uint32(O))
if uint32(i)<uint32(O){goto aq
}
d4=O
ar:gC= *_i32(a,uint32(au+d2<<5+d4<<2))
d5=gA+(gC+N)
if uint32(i)<uint32(O){e=d5
goto a
}
d6=6
d7=B>>(uint(y)%32)
d8=d7<<(uint(y)%32)
bo=b+4096+(B-d8)+d7*av
bp=1
gD=int32(*_u8(a,uint32(bo+bp)))
gE=int32(*_u8(a,uint32(bo+av)))
gF=int32(*_u8(a,uint32(bo+2)))
d9=int32(uint32(gD+gE+gF+bp)>>(uint(bp)%32))
if uint32(d6)<=uint32(d9){goto as
}
az=d9
at:if B==0{bq=az
goto f
}
if B==d8{bq=az+7
goto f
}
bq=az+14
f:ea=15
if uint32(ea)<=uint32(i){goto au
}
eb=i
av:gG= *_i32(a,uint32(be+bq*104+eb<<2-12))
ec=14
if uint32(ec)<uint32(i){goto aw
}
ed=0
ax:e=gG+ed+d5
goto a
q:fq=int32(*_i8(a,uint32(l3)+uint32(_consts[256])))
X= *_i32(a,uint32(l3<<7+25324160+l4<<3))
fr= *_i32(a,uint32(W)+8)
Y=fr+l2<<6
fs=Fn27033(m,l3)
a=m.M
n= *_i32(a,uint32(fs<<2)+uint32(_consts[257]))
ft= *_i32(a,uint32(l5))
fu= *_i32(a,uint32(d+ft<<3))
if c!=1{goto ay
}
az:o=0
if o<l1{p=o
goto d
}
fy= *_i32(a,uint32(l0)+uint32(_consts[89]))
E= *_i32(a,uint32(fy))
b5=int32(*_u16(a,uint32(E)+155))
if b5&128==0{goto aA
}
x=1
aB:b6=int32(1)<<(uint(l3)%32)
if b6&399376!=0{p=o
goto d
}
b7=int32(*_u8(a,uint32(l3)+uint32(_consts[253])))
if b6&99848!=0{goto aC
}
if l6!=0{goto aD
}
b9=1
fA=int32(*_u8(a,uint32(int32(base.Ui32(int32(394756))>>(uint(l3)%32))&b9|x<<(uint(b9)%32))+uint32(_consts[261])))
ca=fA
aE:cb=ca&255
if cb==0{p=o
goto d
}
cc=cb
aF:fB= *_i32(a,uint32(aO+b5&7<<2)+uint32(_consts[126]))
if fB!=0{p=o
goto d
}
ac= *_i32(a,uint32(x*24+cc<<2)+uint32(_consts[260]))
if x!=0{goto aG
}
if ac<=0{p=o
goto d
}
fC=int32(*_u8(a,uint32(E)+79))
if fC!=0{goto aH
}
cd=E+2
aI:fE=int32(*_u8(a,uint32(cd)))
ce=l0+ac*3328+b7*832+33256
cf=fE
aJ:fF= *_i32(a,uint32(ce+cf<<6+l4<<2))
p=fF
d:fG=m.G0
ad=fG-16
m.G0=ad
aU=Fn29104(m,c,ad+12)
a=m.M
cg= *_i32(a,uint32(l0+fq*176+V*88+81156+aU<<2-4))
ch=int32(*_i16(a,uint32(aU<<1)+uint32(_consts[262])))
if 0<ch{goto aK
}
ck=cg
aL:m.G0=ad+16
Fn29106(m,b+4096,X,c,l3,0,b)
a=m.M
cl=ck+(p+fu)
aV=l+44988
cm=1
cn=c-cm
F=int32(*_i16(a,uint32(X+cn<<(uint(cm)%32))))
ae= *_i32(a,uint32(Y+F<<2))
if ae!=0{goto aM
}
cA=cl
aN:af=l+43548
cB=1
cC=4
ag=int32(int64(cB<<(uint(n)%32))+int64(cC))
aY=c-2
aZ=c<<(uint(cB)%32)+X-cC
a0=aY
G=cA
aO:if 0<a0{goto aP
}
I=int32(*_i16(a,uint32(X+aY&(aY>>31)<<1)))
cQ=int32(*_i8(a,uint32(b+I)))
aj= *_i32(a,uint32(Y+I<<2))
if aj==0{goto aQ
}
fV= *_i32(a,uint32(l5)+4)
J=3
fW= *_i32(a,uint32(d+fV<<(uint(J)%32)+int32(uint32(aj)>>29)&4+1568))
cR=aj>>31
g=aj^cR-cR
fX=base.B2i32(uint32(g)<uint32(J))
if uint32(g)<uint32(J){goto aR
}
cS=J
aS:fY= *_i32(a,uint32(af+cQ<<5+cS<<2))
cT=fW+(fY+G)
if uint32(g)<uint32(J){e=cT
goto a
}
cU=6
a6=I>>(uint(n)%32)
cV=I-a6<<(uint(n)%32)
cW=cV+(b+4096)+a6*ag
ak=1
fZ=int32(*_u8(a,uint32(cW+ak)))
cX=cW+ag
f0=int32(*_u8(a,uint32(cX)))
f1=int32(*_u8(a,uint32(cX+ak)))
cY=int32(uint32(fZ+f0+f1+ak)>>(uint(ak)%32))
if uint32(cU)<=uint32(cY){goto aT
}
al=cY
aU:if I==0{a7=al
goto g
}
if 1<a6{goto h
}
if 1<cV{goto h
}
a7=al+7
g:cZ=15
if uint32(cZ)<=uint32(g){goto aV
}
c0=g
aW:f2= *_i32(a,uint32(aV+a7*104+c0<<2-12))
c1=14
if uint32(c1)<uint32(g){goto aX
}
c2=0
aY:e=f2+c2+cT
goto a
ay:fv=Fn27033(m,l3)
a=m.M
Z= *_i32(a,uint32(fv<<2)+uint32(_consts[258]))
fw=Fn27033(m,l3)
a=m.M
aP= *_i32(a,uint32(fw<<2)+uint32(_consts[259]))
bQ=b+4096
bR=Z+4
bS=bR<<2+16
if bS!=0{goto aZ
}
a0:bT=0
if bT<aP{goto a1
}
bU=bT
a2:bV=0
if bV<Z{goto a3
}
bW=bV
a4:aQ=Y
bX=bQ
aR=0
a5:if aR==bU{goto az
}
aS=aQ
aT=bW
aa=bX
a6:if aT!=0{goto a7
}
ab=0
a8:b4=ab+aa
if ab==4{goto a9
}
fx=0
*_u8(a,uint32(b4))=uint8(fx)
ab=ab+1
goto a8
aZ:base.MemoryFill(m,bQ+aP*bR,int32(0),bS)
goto a0
a1:bU=aP
goto a2
a3:bW=Z
goto a4
a7:bY=127
bZ= *_i32(a,uint32(aS))
b0=bZ>>31
b1=bZ^b0-b0
if uint32(bY)<=uint32(b1){goto ba
}
b2=b1
bb: *_u8(a,uint32(aa))=uint8(b2)
b3=1
aS=aS+4
aT=aT-b3
aa=aa+b3
goto a6
ba:b2=bY
goto bb
a9:aQ=aQ+Z<<2
bX=b4
aR=aR+1
goto a5
aA:fz=int32(*_i8(a,uint32(E)+16))
x=base.B2i32(0<fz)
goto aB
aC:ca=x
goto aE
aD:if x!=0{goto bc
}
b8=2
bd:cc=b8
goto aF
bc:b8=1
goto bd
aG:if ac<=0{p=o
goto d
}
ce=l0+ac<<8+32232
cf=b7
goto aJ
aH:fD=int32(*_u8(a,uint32(E)+78))
cd=fD+25619648
goto aI
aK:ci=1
cj=ch-ci
fH= *_i32(a,uint32(ad)+12)
fI= *_i32(a,uint32(d+aU<<3+int32(uint32(fH)>>(uint(cj)%32))&ci<<2+1472))
ck=cj<<9+cg+fI
goto aL
aM:fJ=int32(*_i8(a,uint32(F+b)))
co=ae>>31
q=ae^co-co
aW=3
fK=base.B2i32(uint32(q)<uint32(aW))
if uint32(q)<uint32(aW){goto be
}
cp=aW
bf:fL= *_i32(a,uint32(d+fJ*12+cp<<2+100))
cq=fL+cl
if fK==0{goto bg
}
aX=cq
bh:if cn==0{goto v
}
cA=aX+512
goto aN
be:cp=q
goto bf
bg:if F!=0{goto bi
}
cv=0
bj:cw=15
if uint32(cw)<=uint32(q){goto bk
}
cx=q
bl:fM= *_i32(a,uint32(aV+cv*104+cx<<2-12))
cy=14
if uint32(cy)<uint32(q){goto bm
}
cz=0
bn:aX=fM+cz+cq
goto bh
bi:cr=14
cs=F>>(uint(n)%32)
if cs<2{goto bo
}
ct=cr
bp:if 2<=F-cs<<(uint(n)%32){goto bq
}
cu=ct
br:cv=cu
goto bj
bo:ct=7
goto bp
bq:cu=cr
goto br
bk:cx=cw
goto bl
bm:cz=base.I32_clz(q-cy)<<10^32256
goto bn
aP:H=int32(*_i16(a,uint32(aZ)))
cD=int32(*_i8(a,uint32(b+H)))
a1= *_i32(a,uint32(Y+H<<2))
if a1==0{goto bs
}
cE=a1>>31
f=a1^cE-cE
ah=3
fO=base.B2i32(uint32(f)<uint32(ah))
if uint32(f)<uint32(ah){goto bt
}
cF=ah
bu:fP= *_i32(a,uint32(af+cD<<5+cF<<2))
cG=G+fP+512
if uint32(f)<uint32(ah){a5=cG
goto i
}
cH=6
a2=H>>(uint(n)%32)
cI=H-a2<<(uint(n)%32)
cJ=cI+a2*ag
fQ=int32(*_u8(a,uint32(b+cJ)+uint32(_consts[263])))
cK=cJ+(ag+(b+4096))
fR=int32(*_u8(a,uint32(cK)))
a3=1
fS=int32(*_u8(a,uint32(cK+a3)))
cL=int32(uint32(fQ+fR+fS+a3)>>(uint(a3)%32))
if uint32(cH)<=uint32(cL){goto bv
}
ai=cL
bw:if H==0{a4=ai
goto j
}
if 1<a2{goto k
}
if 1<cI{goto k
}
a4=ai+7
j:cM=15
if uint32(cM)<=uint32(f){goto bx
}
cN=f
by:fT= *_i32(a,uint32(aV+a4*104+cN<<2-12))
cO=14
if uint32(cO)<uint32(f){goto bz
}
cP=0
bA:a5=fT+cP+cG
i:aZ=aZ-2
a0=a0-1
G=a5
goto aO
bs:fN= *_i32(a,uint32(af+cD<<5))
a5=fN+G
goto i
bt:cF=f
goto bu
bv:ai=cH
goto bw
k:a4=ai+14
goto j
bx:cN=cM
goto by
bz:cP=base.I32_clz(f-cO)<<10^32256
goto bA
aQ:fU= *_i32(a,uint32(af+cQ<<5))
e=fU+G
goto a
aR:cS=g
goto aS
aT:al=cU
goto aU
h:a7=al+14
goto g
aV:c0=cZ
goto aW
aX:c2=base.I32_clz(g-c1)<<10^32256
goto aY
X:f8=Fn27033(m,l3)
a=m.M
ao= *_i32(a,uint32(f8<<2)+uint32(_consts[258]))
f9=Fn27033(m,l3)
a=m.M
a8= *_i32(a,uint32(f9<<2)+uint32(_consts[259]))
c3=b+4096
c4=ao+4
c5=c4<<2+16
if c5!=0{goto bB
}
bC:c6=0
if c6<a8{goto bD
}
c7=c6
bE:c8=0
if c8<ao{goto bF
}
c9=c8
bG:a9=an
da=c3
ba=0
bH:if ba==c7{goto Y
}
bb=a9
bc=c9
ap=da
bI:if bc!=0{goto bJ
}
aq=0
bK:dh=aq+ap
if aq==4{goto bL
}
ga=0
*_u8(a,uint32(dh))=uint8(ga)
aq=aq+1
goto bK
bB:base.MemoryFill(m,c3+a8*c4,int32(0),c5)
goto bC
bD:c7=a8
goto bE
bF:c9=ao
goto bG
bJ:db=127
dc= *_i32(a,uint32(bb))
dd=dc>>31
de=dc^dd-dd
if uint32(db)<=uint32(de){goto bM
}
df=de
bN: *_u8(a,uint32(ap))=uint8(df)
dg=1
bb=bb+4
bc=bc-dg
ap=ap+dg
goto bI
bM:df=db
goto bN
bL:a9=a9+ao<<2
da=dh
ba=ba+1
goto bH
Z:gc=int32(*_i8(a,uint32(K)+16))
z=base.B2i32(0<gc)
goto aa
ab:dn=z
goto ad
ac:if z!=0{goto bO
}
dl=2
bP:dp=dl
goto ae
bO:dl=1
goto bP
af:if ar<=0{s=r
goto c
}
dr=l0+ar<<8+32232
ds=dk
goto ai
ag:gg=int32(*_u8(a,uint32(K)+78))
dq=gg+25619648
goto ah
aj:dv=1
dw=du-dv
gk= *_i32(a,uint32(as)+12)
gl= *_i32(a,uint32(d+bd<<3+int32(uint32(gk)>>(uint(dw)%32))&dv<<2+1472))
dx=dw<<9+dt+gl
goto ak
al:gm=int32(*_i8(a,uint32(L+b)))
dC=at>>31
t=at^dC-dC
bf=3
gn=base.B2i32(uint32(t)<uint32(bf))
if uint32(t)<uint32(bf){goto bQ
}
dD=bf
bR:gp= *_i32(a,uint32(d+gm*12+dD<<2+100))
dE=gp+dz
if gn==0{goto bS
}
bg=dE
bT:if dB==0{goto u
}
dL=bg+512
goto am
bQ:dD=t
goto bR
bS:if int32(-1)<<(uint(y)%32)&L==L{goto bU
}
dF=14
bV:if L!=0{goto bW
}
dG=0
bX:dH=15
if uint32(dH)<=uint32(t){goto bY
}
dI=t
bZ:gq= *_i32(a,uint32(be+dG*104+dI<<2-12))
dJ=14
if uint32(dJ)<uint32(t){goto b0
}
dK=0
b1:bg=gq+dK+dE
goto bT
bU:dF=7
goto bV
bW:dG=dF
goto bX
bY:dI=dH
goto bZ
b0:dK=base.I32_clz(t-dJ)<<10^32256
goto b1
ao:A=int32(*_i16(a,uint32(bj)))
dO=int32(*_i8(a,uint32(b+A)))
bk= *_i32(a,uint32(an+A<<2))
if bk==0{goto b2
}
dP=bk>>31
h=bk^dP-dP
aw=3
gs=base.B2i32(uint32(h)<uint32(aw))
if uint32(h)<uint32(aw){goto b3
}
dQ=aw
b4:gt= *_i32(a,uint32(au+dO<<5+dQ<<2))
dR=N+gt+512
if uint32(h)<uint32(aw){bn=dR
goto l
}
dS=6
dT=A>>(uint(y)%32)
dU=dT<<(uint(y)%32)
dV=A-dU+dT*av
dW=dV+(b+4096)
bl=1
gu=int32(*_u8(a,uint32(dW+bl)))
gv=int32(*_u8(a,uint32(dV+(av+(b+4096)))))
gw=int32(*_u8(a,uint32(dW+2)))
dX=int32(uint32(gu+gv+gw+bl)>>(uint(bl)%32))
if uint32(dS)<=uint32(dX){goto b5
}
ax=dX
b6:if A==0{bm=ax
goto m
}
if A==dU{bm=ax+7
goto m
}
bm=ax+14
m:dY=15
if uint32(dY)<=uint32(h){goto b7
}
dZ=h
b8:gx= *_i32(a,uint32(be+bm*104+dZ<<2-12))
d0=14
if uint32(d0)<uint32(h){goto b9
}
d1=0
ca:bn=gx+d1+dR
l:bi=bi-1
bj=bj-2
N=bn
goto an
b2:gr= *_i32(a,uint32(au+dO<<5))
bn=gr+N
goto l
b3:dQ=h
goto b4
b5:ax=dS
goto b6
b7:dZ=dY
goto b8
b9:d1=base.I32_clz(h-d0)<<10^32256
goto ca
ap:gy= *_i32(a,uint32(au+d2<<5))
e=gy+N
goto a
aq:d4=i
goto ar
as:az=d6
goto at
au:eb=ea
goto av
aw:ed=base.I32_clz(i-ec)<<10^32256
goto ax
w:gM=Fn27033(m,l3)
a=m.M
aC= *_i32(a,uint32(gM<<2)+uint32(_consts[258]))
gN=Fn27033(m,l3)
a=m.M
br= *_i32(a,uint32(gN<<2)+uint32(_consts[259]))
ee=b+4096
ef=aC+4
eg=ef<<2+16
if eg!=0{goto cb
}
cc:eh=0
if eh<br{goto cd
}
ei=eh
ce:ej=0
if ej<aC{goto cf
}
ek=ej
cg:bs=aB
el=ee
bt=0
ch:if bt==ei{goto x
}
bu=bs
bv=ek
aD=el
ci:if bv!=0{goto cj
}
aE=0
ck:es=aE+aD
if aE==4{goto cl
}
gO=0
*_u8(a,uint32(es))=uint8(gO)
aE=aE+1
goto ck
cb:base.MemoryFill(m,ee+br*ef,int32(0),eg)
goto cc
cd:ei=br
goto ce
cf:ek=aC
goto cg
cj:em=127
en= *_i32(a,uint32(bu))
eo=en>>31
ep=en^eo-eo
if uint32(em)<=uint32(ep){goto cm
}
eq=ep
cn: *_u8(a,uint32(aD))=uint8(eq)
er=1
bu=bu+4
bv=bv-er
aD=aD+er
goto ci
cm:eq=em
goto cn
cl:bs=bs+aC<<2
el=es
bt=bt+1
goto ch
y:gQ=int32(*_i8(a,uint32(P)+16))
D=base.B2i32(0<gQ)
goto z
A:ey=D
goto C
B:if D!=0{goto co
}
ew=2
cp:eA=ew
goto D
co:ew=1
goto cp
E:if aF<=0{v=u
goto b
}
eC=l0+aF<<8+32232
eD=ev
goto H
F:gU=int32(*_u8(a,uint32(P)+78))
eB=gU+25619648
goto G
I:eG=1
eH=eF-eG
gY= *_i32(a,uint32(aG)+12)
gZ= *_i32(a,uint32(d+bw<<3+int32(uint32(gY)>>(uint(eH)%32))&eG<<2+1472))
eI=eH<<9+eE+gZ
goto J
K:g0=int32(*_i8(a,uint32(aH+b)))
eL=aI>>31
w=aI^eL-eL
bz=3
g1=base.B2i32(uint32(w)<uint32(bz))
if uint32(w)<uint32(bz){goto cq
}
eM=bz
cr:g2= *_i32(a,uint32(d+g0*12+eM<<2+100))
eN=g2+eJ
if g1==0{goto cs
}
bA=eN
ct:if eK==0{goto t
}
eU=bA+512
goto L
cq:eM=w
goto cr
cs:if aH>>(uint(C)%32)!=0{goto cu
}
eO=7
cv:if aH!=0{goto cw
}
eP=0
cx:eQ=15
if uint32(eQ)<=uint32(w){goto cy
}
eR=w
cz:g3= *_i32(a,uint32(by+eP*104+eR<<2-12))
eS=14
if uint32(eS)<uint32(w){goto cA
}
eT=0
cB:bA=g3+eT+eN
goto ct
cu:eO=14
goto cv
cw:eP=eO
goto cx
cy:eR=eQ
goto cz
cA:eT=base.I32_clz(w-eS)<<10^32256
goto cB
N:S=int32(*_i16(a,uint32(bD)))
eX=int32(*_i8(a,uint32(b+S)))
bF= *_i32(a,uint32(aB+S<<2))
if bF==0{goto cC
}
eY=bF>>31
j=bF^eY-eY
aK=3
g5=base.B2i32(uint32(j)<uint32(aK))
if uint32(j)<uint32(aK){goto cD
}
eZ=aK
cE:g6= *_i32(a,uint32(aJ+eX<<5+eZ<<2))
e0=R+g6+512
if uint32(j)<uint32(aK){bJ=e0
goto n
}
e1=6
bG=S>>(uint(C)%32)
e2=S-bG<<(uint(C)%32)+bG*Q
e3=e2+(b+4096)
bH=1
g7=int32(*_u8(a,uint32(e3+bH)))
g8=int32(*_u8(a,uint32(e2+(b+4096+Q))))
g9=int32(*_u8(a,uint32(e3+eW)))
e4=int32(uint32(g7+g8+g9+bH)>>(uint(bH)%32))
if uint32(e1)<=uint32(e4){goto cF
}
aL=e4
cG:if S==0{bI=aL
goto o
}
if bG==0{bI=aL+7
goto o
}
bI=aL+14
o:e5=15
if uint32(e5)<=uint32(j){goto cH
}
e6=j
cI:ha= *_i32(a,uint32(by+bI*104+e6<<2-12))
e7=14
if uint32(e7)<uint32(j){goto cJ
}
e8=0
cK:bJ=ha+e8+e0
n:bD=bD-2
bE=bE-1
R=bJ
goto M
cC:g4= *_i32(a,uint32(aJ+eX<<5))
bJ=g4+R
goto n
cD:eZ=j
goto cE
cF:aL=e1
goto cG
cH:e6=e5
goto cI
cJ:e8=base.I32_clz(j-e7)<<10^32256
goto cK
O:hb= *_i32(a,uint32(aJ+e9<<5))
e=hb+R
goto a
P:fb=k
goto Q
R:aN=fd
goto S
T:fg=ff
goto U
V:fi=base.I32_clz(k-fh)<<10^32256
goto W
}
func Fn33877(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{a:=m.M
var bU,bV,bW,d,bX,ai,bY,bZ,b0,f,aj,b1,ak,al,am,b2 int32
var an,ao,b3,b4,b5,b6,ap,aq,b7,ar,b8,as,y,b9,ca,cb int32
var cc,cd,ce,cf,b,c,at,au,av,cg,ch,ci,cj,ck,cl,cm int32
var e,cn,co,cp,cq,cr,K,cs,ct,aw,cu,ax,cv,cw,cx,cy int32
var L,cz,cA,ay,cB,az,aA,aB,cC,cD,z,cE,cF,cG,cH,aC int32
var cI,cJ,cK,cL,N,cM,O,cN,r,cO,cP,cQ,aD,aE,cR,cS int32
var aF,A,cT,aG,aH,cU,s,aI,cV,cW,cX,cY,aJ,cZ,c0,c1 int32
var c2,c3,aK,c4,c5,aL,c6,l,o,P,c7,c8,aM,c9,da,Q int32
var aN,B,C,R,db,dc,aO,S,dd,de,aP,aQ,aR,aS,df,dg int32
var dh,aT,di,dj,aU,aV,aW,aX,dk,dl,dm,aY,dn,do,t,u int32
var v,dp,g,D,aZ,a0,a1,dq,dr,a2,ds,dt,du,dv,dw,a3 int32
var a4,w,dx,dy,dz,a5,a6,dA,dB,a7,T,a8,U,a9,dC,V int32
var ba,bb,bc,bd,be,bf,j,dD,bg,dE,dF,dG,dH,E,dI,dJ int32
var dK,dL,bh,dM,dN,n,F,dO,dP,dQ,dR,bi,dS,dT,bj,h int32
var dU,dV,dW,dX,bk,bl,bm,bn,dY,G,dZ,W,bo,bp,d0,d1 int32
var bq,d2,d3,X,br,Y,Z,bs,bt,bu,bv,p,bw,aa,bx,d4 int32
var ab,H,ac,d5,d6,d7,d8,d9,ea,eb,by,bz,ec,I,ed,ad int32
var bA,bB,ee,ef,bC,eg,eh,ae,bD,bE,af,q,bF,k,bG,ei int32
var bH,bI,bJ,ej,ag,ek,el int32
var J,em,en,eo,bK,bL,ep,bM,i,ah,bN,bO,bP,bQ,bR,bS int64
var bT,eq,x int64
_=en
bU=m.G0
bV=m.G4
if bU-bV<65536{goto r
}
bW=m.G0
d=bW-208
m.G0=d
J=9223372036854775807
bX= *_i32(a,uint32(l3))
if 0<bX{x=J
goto e
}
s:ai= *_i32(a,uint32(l0)+260)
if 0<ai{bI=ai
goto i
}
*_i64(a,uint32(d)+200)=68719476736
*_i32(a,uint32(d)+196)=d+4
j:bY= *_i32(a,uint32(l0)+272)
bZ=Fn33060(m,bY)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
f= *_i32(a,uint32(l0)+272)
aj=0
b1= *_i32(a,uint32(l3))
if aj<b1{h= -1
goto d
}
ak=int32(*_i8(a,uint32(f)+16))
if ak<0{goto t
}
switch ak&255{case 0:goto u
case 1:goto k
default:}
*_i32(a,uint32(l3))=27
h= -1
d:dU= *_i32(a,uint32(l0)+272)
dV=Fn33060(m,dU)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if h== -1{goto v
}
bk=1
bl= *_i32(a,uint32(l3))
if 0<bl{k=bk
goto b
}
bm= *_i32(a,uint32(d)+200)
bn= *_i32(a,uint32(d)+204)
if bm<bn{goto w
}
G=Fn34278(m,bn*12+96)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
if G==0{goto x
}
W= *_i32(a,uint32(d)+196)
bo= *_i32(a,uint32(d)+204)
bp=bo*12
if bp!=0{goto y
}
z:if d+4!=W{goto A
}
bq=bo
B: *_i32(a,uint32(d)+196)=G
*_i32(a,uint32(d)+204)=bq+8
d2= *_i32(a,uint32(l3))
d3= *_i32(a,uint32(d)+200)
X=d3
br=G
Y=d2
C:Z=br+X*12
*_i32(a,uint32(Z)+8)=bZ
*_i32(a,uint32(Z)+4)=dV
*_i32(a,uint32(Z))=h
bs=1
*_i32(a,uint32(d)+200)=X+bs
if 0<Y{k=bs
goto b
}
if uint32(h)<65536{goto j
}
bt=192
if h&bt==bt{goto j
}
bv=Y
D:p=bv
E:bw= *_i32(a,uint32(d)+200)
if 0<bw{goto F
}
bF=p
G:k=base.B2i32(0<bF)
b:bG= *_i32(a,uint32(d)+196)
if bG!=d+4{goto H
}
I:if k==0{goto s
}
if k!=6{x=J
goto e
}
bH= *_i32(a,uint32(l0)+260)
if 0<bH{bI=bH
goto i
}
if l1!=0{goto J
}
K:if l2==0{x=J
goto e
}
*_i32(a,uint32(l2))= -1
x=J
e:m.G0=d+208
return x
r:base.Wasm_trap_unreachable()
for{}
i:bJ=bI-1
*_i32(a,uint32(l0)+260)=bJ
ej= *_i32(a,uint32(l0)+256)
ag=ej+bJ<<4
if l1!=0{goto L
}
M:if l2!=0{goto N
}
O:eq= *_i64(a,uint32(ag))
x=eq
goto e
x: *_i32(a,uint32(l3))=7
k=bk
goto b
P:bu= *_i32(a,uint32(l3))
if bu<=0{bv=bu
goto D
}
k=1
goto b
a:return 0
l:ap= *_i32(a,uint32(f)+20)
if ap==0{goto Q
}
as=ap
R:y= *_i32(a,uint32(f)+4)
b9= *_i32(a,uint32(y)+16)
if b9==0{goto S
}
b=y
c=as
at=aj
T:au= *_i32(a,uint32(b)+16)
if 0<au{goto U
}
*_i32(a,uint32(c)+4)=0
ch= *_i32(a,uint32(b))
ci= *_i32(a,uint32(ch)+20)
cj=m.T0[ci].(func(*base.Module,int32)int32)(m,b)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *_i32(a,uint32(b))
cm= *_i32(a,uint32(cl)+28)
e=m.T0[cm].(func(*base.Module,int32,int32)int32)(m,b,l3)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if e<0{i=4311744768
goto c
}
co= *_i32(a,uint32(b)+8)
cp=int32(*_i8(a,uint32(b)+372))
cq=Fn33043(m,co,e,cp)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if cq!=0{goto V
}
l= *_i32(a,uint32(b)+8)
o= *_i32(a,uint32(l))
P= *_i32(a,uint32(o)+8)
if 55296<=uint32(e){goto W
}
aT=int32(uint32(e)>>5)<<1
di= *_i32(a,uint32(o))
dj=int32(*_u16(a,uint32(aT+di)))
aU=e&31
aV= *_i32(a,uint32(P+dj<<4+aU<<2))
if aV!=192{g=aV
D=l
goto g
}
aW= *_i32(a,uint32(l)+16)
aX= *_i32(a,uint32(aW))
dk= *_i32(a,uint32(aX))
dl=int32(*_u16(a,uint32(dk+aT)))
dm= *_i32(a,uint32(aX)+8)
t=dl<<2+aU
u=dm
v=aW
f:dp= *_i32(a,uint32(u+t<<2))
g=dp
D=v
g:aZ=192
a0=g&15
if base.B2i32(g&aZ==aZ)&base.B2i32(uint32(a0-3)<4294967294)==0{goto X
}
Fn33038(m,b,D,e,g,0,l3)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(l3))
if 0<dr{i=1
goto c
}
a2= *_i32(a,uint32(b)+16)
if a2<2{U=a2
goto m
}
ds= *_i32(a,uint32(b))
dt= *_i32(a,uint32(ds)+20)
du=m.T0[dt].(func(*base.Module,int32)int32)(m,b)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
Fn33044(m,c,du,l3)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
a3= *_i32(a,uint32(c)+4)
a4= *_i32(a,uint32(b)+16)
if a4<a3{U=a4
goto m
}
w=a3
Y:if-1<=w{goto Z
}
aa:dy=Fn35902(m,c,w+1,l3)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
a5= *_i32(a,uint32(c)+4)
if dy==0{T=a5
goto ab
}
a6=a5
ac:dA= *_i32(a,uint32(c)+16)
*_i32(a,uint32(dA+a6<<2))=cj
dB= *_i32(a,uint32(c)+4)
a7=dB+1
*_i32(a,uint32(c)+4)=a7
T=a7
ab:a8= *_i32(a,uint32(b)+16)
if T<=a8{w=T
goto Y
}
U=a8
m:a9=U-1
*_i32(a,uint32(b)+16)=a9
dC= *_i32(a,uint32(b)+24)
ep= *_i64(a,uint32(dC+a9<<3))
bM=ep
ad:i=bM
c:if i==4311744768{h= -1
goto d
}
V=base.I32_wrap_i64(i)
ba=16
bb=65280
bc=base.I32_wrap_i64(int64(uint64(i)>>32))
bd=int32(uint32(V)>>8)
be=int32(uint32(V)>>(uint(ba)%32))&bb|bc&-65536|bd&255
bf=V&63|(bd&bb|bc<<(uint(ba)%32))
if bf!=0{goto ae
}
bj=be
af:h=bj
goto d
t:al= *_i32(a,uint32(f)+12)
if al==0{goto l
}
*_i32(a,uint32(f)+12)=0
h=al
goto d
k:b6=255
*_u8(a,uint32(f)+16)=uint8(b6)
goto l
u:am= *_i32(a,uint32(f)+4)
b2= *_i32(a,uint32(f)+32)
an=int32(*_i16(a,uint32(f)+28))
if an<0{goto ag
}
ao=an>>5
ah:b3= *_i32(a,uint32(am))
b4= *_i32(a,uint32(b3)+16)
m.T0[b4].(func(*base.Module,int32,int32))(m,am,ao)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto k
ag:ao=b2
goto ah
ai: *_i32(a,uint32(l3))=7
*_i32(a,uint32(f)+20)=0
h= -1
goto d
Q:aq=Fn34278(m,20)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if aq==0{goto ai
}
ar=Fn35894(m,aq,l3)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(f)+20)=ar
as=ar
goto R
S:ca= *_i32(a,uint32(y))
cb= *_i32(a,uint32(ca)+20)
cc=m.T0[cb].(func(*base.Module,int32)int32)(m,y)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(f)+20)
cf= *_i32(a,uint32(f)+4)
b=cf
c=ce
at=cc
goto T
U:av=au-1
*_i32(a,uint32(b)+16)=av
cg= *_i32(a,uint32(b)+24)
em= *_i64(a,uint32(cg+av<<3))
i=em
goto c
V:K=1
aj:cs= *_i32(a,uint32(b))
ct= *_i32(a,uint32(cs)+28)
aw=m.T0[ct].(func(*base.Module,int32,int32)int32)(m,b,l3)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if 0<=aw{goto ak
}
L=K
al: *_i32(a,uint32(b)+360)=0
*_i32(a,uint32(b)+368)=L
cz= *_i32(a,uint32(b))
cA= *_i32(a,uint32(cz)+20)
ay=m.T0[cA].(func(*base.Module,int32)int32)(m,b)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
az= *_i32(a,uint32(b)+368)
if 0<az{goto am
}
cU= *_i32(a,uint32(c)+4)
s=cU
aI=ay
an:if-1<=s{goto ao
}
ap:cW=Fn35902(m,c,s+1,l3)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if cW==0{goto aq
}
cY= *_i32(a,uint32(c)+4)
aJ=cY
ar:cZ= *_i32(a,uint32(c)+16)
*_i32(a,uint32(cZ+aJ<<2))=aI
c0= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=c0+1
aq: *_i32(a,uint32(b)+368)= -1
c1= *_i32(a,uint32(b))
c2= *_i32(a,uint32(c1)+52)
m.T0[c2].(func(*base.Module,int32,int32,int32))(m,b,L,l3)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
aK=0
*_i32(a,uint32(b)+360)=aK
c4= *_i32(a,uint32(l3))
if c4<=aK{goto as
}
bK=1
at:i=bK
goto c
ak:ax=K+1
cv= *_i32(a,uint32(b)+8)
cw=int32(*_i8(a,uint32(b)+372))
cx=Fn33043(m,cv,aw,cw)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx!=0{K=ax
goto aj
}
L=ax
goto al
am:aA=ay
aB=az
au: *_i32(a,uint32(b)+368)=aB-1
en=Fn33062(m,b,l3)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+360)=cD
z= *_i32(a,uint32(c)+4)
if-1<=z{goto av
}
aw:cF=Fn35902(m,c,z+1,l3)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF==0{goto ax
}
cH= *_i32(a,uint32(c)+4)
aC=cH
ay:cI= *_i32(a,uint32(c)+16)
*_i32(a,uint32(cI+aC<<2))=aA
cJ= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=cJ+1
ax:cK= *_i32(a,uint32(b))
cL= *_i32(a,uint32(cK)+20)
N=m.T0[cL].(func(*base.Module,int32)int32)(m,b)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
O= *_i32(a,uint32(c)+4)
cN= *_i32(a,uint32(b)+16)
if O<cN{goto az
}
aG=O
aA:aH= *_i32(a,uint32(b)+368)
if 0<aH{aA=N
aB=aH
goto au
}
s=aG
aI=N
goto an
av:cE= *_i32(a,uint32(c)+8)
if z<cE{aC=z
goto ay
}
goto aw
az:r=O
aB:if-1<=r{goto aC
}
aD:cP=Fn35902(m,c,r+1,l3)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
aD= *_i32(a,uint32(c)+4)
if cP==0{A=aD
goto aE
}
aE=aD
aF:cR= *_i32(a,uint32(c)+16)
*_i32(a,uint32(cR+aE<<2))=N
cS= *_i32(a,uint32(c)+4)
aF=cS+1
*_i32(a,uint32(c)+4)=aF
A=aF
aE:cT= *_i32(a,uint32(b)+16)
if A<cT{r=A
goto aB
}
aG=A
goto aA
aC:cO= *_i32(a,uint32(c)+8)
if r<cO{aE=r
goto aF
}
goto aD
ao:cV= *_i32(a,uint32(c)+8)
if s<cV{aJ=s
goto ar
}
goto ap
as:c5= *_i32(a,uint32(b)+16)
aL=c5-1
*_i32(a,uint32(b)+16)=aL
c6= *_i32(a,uint32(b)+24)
eo= *_i64(a,uint32(c6+aL<<3))
bK=eo
goto at
aG:aY= *_i32(a,uint32(C))
dn=int32(*_u16(a,uint32(aY+int32(uint32(e)>>10)&4194302)+uint32(_consts[264])))
do=int32(*_u16(a,uint32(aY+int32(uint32(e)>>4)&126+dn<<1)))
t=e&31+do<<2
u=R
v=B
goto f
W:if 65536<=uint32(e){goto aH
}
aO=int32(uint32(e)>>4)&268435454
if uint32(e)<56320{goto aI
}
S=0
aJ:dd= *_i32(a,uint32(o))
de=int32(*_u16(a,uint32(aO+(S+dd))))
aP=e&31
aQ= *_i32(a,uint32(P+de<<4+aP<<2))
if aQ!=192{g=aQ
D=l
goto g
}
aR= *_i32(a,uint32(l)+16)
aS= *_i32(a,uint32(aR))
df= *_i32(a,uint32(aS))
dg=int32(*_u16(a,uint32(df+S+aO)))
dh= *_i32(a,uint32(aS)+8)
t=aP+dg<<2
u=dh
v=aR
goto f
aH:if 1114111<uint32(e){Q=128
goto n
}
c7= *_i32(a,uint32(o)+32)
if c7<=e{goto aK
}
aM= *_i32(a,uint32(o))
c9=int32(*_u16(a,uint32(aM+int32(uint32(e)>>10)&4194302)+uint32(_consts[264])))
da=int32(*_u16(a,uint32(aM+int32(uint32(e)>>4)&126+c9<<1)))
Q=e&31+da<<2
n:aN= *_i32(a,uint32(P+Q<<2))
if aN!=192{g=aN
D=l
goto g
}
B= *_i32(a,uint32(l)+16)
C= *_i32(a,uint32(B))
R= *_i32(a,uint32(C)+8)
if 1114111<uint32(e){t=128
u=R
v=B
goto f
}
db= *_i32(a,uint32(C)+32)
if e<db{goto aG
}
dc= *_i32(a,uint32(C)+36)
t=dc
u=R
v=B
goto f
aK:c8= *_i32(a,uint32(o)+36)
Q=c8
goto n
aI:S=640
goto aJ
X:a1=g&255
if uint32(a1)<=191{goto aL
}
bL=base.I64_extend_i32_u(g& -256)
if a0!=1{bM=bL
goto ad
}
i=bL<<32|83887360
goto c
aL:i=base.I64_extend_i32_u(a1<<8)|(base.I64_extend_i32_u(g<<16&-16777216)|base.I64_extend_i32_u(g&-65536)<<32)
goto c
Z:dx= *_i32(a,uint32(c)+8)
if w<dx{a6=w
goto ac
}
goto aa
ae:j= *_i32(a,uint32(f)+20)
dD= *_i32(a,uint32(j)+4)
if dD!=0{goto o
}
bg= *_i32(a,uint32(f)+4)
dE= *_i32(a,uint32(bg))
dF= *_i32(a,uint32(dE)+20)
dG=m.T0[dF].(func(*base.Module,int32)int32)(m,bg)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
E= *_i32(a,uint32(j)+4)
if-1<=E{goto aM
}
aN:dJ=Fn35902(m,j,E+1,l3)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ==0{goto aO
}
dL= *_i32(a,uint32(j)+4)
bh=dL
aP:dM= *_i32(a,uint32(j)+16)
*_i32(a,uint32(dM+bh<<2))=dG
dN= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=dN+1
aO:n= *_i32(a,uint32(f)+20)
F= *_i32(a,uint32(n)+4)
if-1<=F{goto aQ
}
aR:dP=Fn35902(m,n,F+1,l3)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if dP==0{goto o
}
dR= *_i32(a,uint32(n)+4)
bi=dR
aS:dS= *_i32(a,uint32(n)+16)
*_i32(a,uint32(dS+bi<<2))=at
dT= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=dT+1
o: *_i32(a,uint32(f)+12)=be
bj=bf|192
goto af
aM:dI= *_i32(a,uint32(j)+8)
if E<dI{bh=E
goto aP
}
goto aN
aQ:dO= *_i32(a,uint32(n)+8)
if F<dO{bi=F
goto aS
}
goto aR
v:dX= *_i32(a,uint32(d)+200)
if 0<dX{goto P
}
k=6
goto b
w:dY= *_i32(a,uint32(d)+196)
X=bm
br=dY
Y=bl
goto C
y:base.MemoryCopy(m,G,W,bp)
goto z
A:Fn34280(m,W)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
d1= *_i32(a,uint32(d)+204)
bq=d1
goto B
aT: *_i32(a,uint32(l3))=7
k=1
goto b
F:aa= *_i32(a,uint32(l0)+276)
bx=bw-1
*_i32(a,uint32(d)+200)=bx
d4= *_i32(a,uint32(d)+196)
ab=d4+bx*12
H= *_i32(a,uint32(ab))
ah=0
switch aa{case 0:bO=ah
bP=ah
goto aU
case 1:bN=ah
goto aV
default:}
bN=base.I64_extend_i32_u(H<<16&16711680)
aV:bO=base.I64_extend_i32_u(int32(uint32(H)>>8)&255)<<32
bP=bN
aU:ac=int32(uint32(H)>>16)
bQ=base.I64_extend_i32_u(ac)
d5=int32(*_u8(a,uint32(l0)+280))
if d5==0{goto p
}
if ac==0{goto p
}
d6= *_i32(a,uint32(l0)+284)
if uint32(H)<uint32(d6){goto aW
}
p:if ac==0{goto aX
}
aY:d8=0
*_u8(a,uint32(l0)+281)=uint8(d8)
if 2<aa{goto aZ
}
bR=0
a0:bS=bO|(bQ<<48|bR)|bP
if bS!=0{bT=bS
goto q
}
q=p
h:if q<=0{p=q
goto E
}
bF=q
goto G
q:ea= *_i32(a,uint32(ab)+8)
eb= *_i32(a,uint32(ab)+4)
by= *_i32(a,uint32(l0)+260)
bz= *_i32(a,uint32(l0)+264)
if by<bz{goto a1
}
I=Fn34278(m,bz<<4+128)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if I==0{goto aT
}
ad= *_i32(a,uint32(l0)+256)
bA= *_i32(a,uint32(l0)+264)
bB=bA<<4
if bB!=0{goto a2
}
a3:if l0!=ad{goto a4
}
bC=bA
a5: *_i32(a,uint32(l0)+256)=I
*_i32(a,uint32(l0)+264)=bC+8
eg= *_i32(a,uint32(l3))
eh= *_i32(a,uint32(l0)+260)
ae=eh
bD=I
bE=eg
a6: *_i32(a,uint32(l0)+260)=ae+1
af=bD+ae<<4
*_i32(a,uint32(af)+12)=ea
*_i32(a,uint32(af)+8)=eb
*_i64(a,uint32(af))=bT
q=bE
goto h
aW:d9=1
*_u8(a,uint32(l0)+281)=uint8(d9)
if aa<=2{q=p
goto h
}
bT=bQ
goto q
aX:d7=int32(*_u8(a,uint32(l0)+281))
if d7!=0{q=p
goto h
}
goto aY
aZ:bR=65535
goto a0
a1:ec= *_i32(a,uint32(l0)+256)
ae=by
bD=ec
bE=p
goto a6
a2:base.MemoryCopy(m,I,ad,bB)
goto a3
a4:Fn34280(m,ad)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
ef= *_i32(a,uint32(l0)+264)
bC=ef
goto a5
H:Fn34280(m,bG)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
goto I
J: *_i32(a,uint32(l1))= -1
goto K
L:ek= *_i32(a,uint32(ag)+8)
*_i32(a,uint32(l1))=ek
goto M
N:el= *_i32(a,uint32(ag)+12)
*_i32(a,uint32(l2))=el
goto O
}
func Fn37122(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var cm,cn,co,c,a8,a9,ba,cp,bb,bc,cq,cr,cs,d,p,f int32
var ct,g,bd,b,be,bf,t,I,cu,V,cv,ao,ap,bg,cw,bh int32
var J,bi,cx,W,X,aq,ar,bj,cy,bk,K,cz,as,B,bl,h int32
var at,bm,bn,q,au,av,cA,cB,aw,cC,ax,cD,bo,bp,ay,cE int32
var az,aA,cF,cG,aB,cH,aC,cI,bq,br,u,cJ,Y,cK,Z,cL int32
var aD,aE,bs,cM,bt,L,bu,cN,aa,ab,aF,aG,bv,cO,bw,N int32
var bx,cP,cQ,cR,ac,C,cS,by,cT,bz,aH,v,cU,ad,cV,cW int32
var cX,cY,r,cZ,c0,w,c1,aI,aJ,c2,c3,c4,c5,bA,c6,ae int32
var bB,c7,c8,c9,da,D,af,O,aK,bC,db,bD,aL,dc,bE,bF int32
var aM,aN,aO,dd,aP,bG,de,df,ag,dg,bH,dh,aQ,bI,di,dj int32
var dk,dl,P,dm,bJ,dn,aR,aS,bK,do,dp,bL,bM,ah,ai,aT int32
var dq,dr,bN,aU,aV,ds,dt,x,du,dv,aW,bO,dw,dx,dy,dz int32
var dA,dB,dC,dD,dE,bP,dF,dG,bQ,dH,aj,y,bR,ak,aX,bS int32
var bT,dI,dJ,aY,aZ,bU,dK,Q,R,E,al,bV,dL,F,z,S int32
var T,bW,bX,bY,bZ,b0,am,dM,dN,a0,dO,dP,dQ,dR,l,dS int32
var dT,dU,dV,b1,a1,dW,n,dX,dY,dZ,d0,d1,d2,s,d3,G int32
var b2,d4,d5,d6,b3,d7,a2,b4,b5,b6,b7,H,an,d8,b8,U int32
var b9,ca,e,a3,cb,cc,cd,ce,d9,cf,ea,a4,cg,eb,ec,a5 int32
var ed,a6,ee,ef,ch,a7,ci,eg,eh,ei,i,j,k,cj,ck,ej int32
var o,cl,ek,el,A int32
var em,en,eo int64
var ep float64
cm=m.G0
cn=m.G4
if cm-cn<65536{goto D
}
co=m.G0
c=co-16
m.G0=c
a8=0
*_i32(a,uint32(c)+8)=a8
*_i64(a,uint32(c))=0
if l2!=0{goto E
}
a9=a8
F:if a9==0{goto G
}
bb= *_i32(a,uint32(l1)+12)
if l3!=0{goto H
}
if bb==0{goto u
}
A=0
f:m.G0=c+16
return A
D:base.Wasm_trap_unreachable()
for{}
E:a9=l0
goto F
G:ba=0
Fn37099(m,l0,ba,l2,9755429,ba)
a=m.M
cp=m.ExcPending
if cp==0{A= -1
goto f
}
b:return 0
u:bc= *_i32(a,uint32(l1)+16)
if l4!=0{goto I
}
if bc==0{goto v
}
A=0
goto f
H:if l3==bb{goto u
}
A=0
goto f
v:cq= *_i32(a,uint32(l0)+100)
cr= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+100)=cr
cs= *_i32(a,uint32(l1)+32)
if cs<=0{o=1
goto e
}
d=l2
p=0
f=0
w:ct= *_i32(a,uint32(l1)+48)
g=ct+f<<5
bd= *_i32(a,uint32(g))
if bd==14{goto J
}
b=g
K:switch bd{case 0:o=1
goto e
default:case 4:goto L
case 5:goto M
case 14:goto N
}
dw=Fn37123(m,l0,d,g)
a=m.M
dx=m.ExcPending
if dx!=0{goto b
}
if dw!=1{e=b
goto a
}
i=d
j=b
k=f
c:cj=1
ck=k+cj
ej= *_i32(a,uint32(l1)+32)
if ck<ej{d=i
p=j
f=ck
goto w
}
o=cj
e: *_i32(a,uint32(l0)+100)=cq
cl= *_i32(a,uint32(c)+8)
if cl==0{A=o
goto f
}
ek= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[ek].(func(*base.Module,int32))(m,cl)
a=m.M
el=m.ExcPending
if el!=0{goto b
}
A=o
goto f
I:if bc==l4{goto v
}
A=0
goto f
J:b=p
goto K
x:a4= *_i32(a,uint32(c)+4)
cg= *_i32(a,uint32(c))
if cg<a4{goto O
}
ec= *_i32(a,uint32(c)+8)
if a4!=0{goto P
}
a5=4
Q:ed= *(*int32)(unsafe.Add(a,_consts[64]))
a6=m.T0[ed].(func(*base.Module,int32,int32)int32)(m,ec,a5<<3)
a=m.M
ee=m.ExcPending
if ee!=0{goto b
}
if a6==0{goto R
}
*_i32(a,uint32(c)+4)=a5
*_i32(a,uint32(c)+8)=a6
ef= *_i32(a,uint32(c))
ch=a6
a7=ef
S: *_i32(a,uint32(c))=a7+1
ci=ch+a7<<3
*_i32(a,uint32(ci))=f
*_i32(a,uint32(ci)+4)=u
T:i=u
j=h
k=ay
goto c
a:a3=0
cb= *_i32(a,uint32(c)+8)
if cb==a3{o=a3
goto e
}
cc= *_i32(a,uint32(c))
if cc<=0{o=a3
goto e
}
cd=cc-1
*_i32(a,uint32(c))=cd
ce=cb+cd<<3
d9= *_i32(a,uint32(ce)+4)
cf= *_i32(a,uint32(ce))
ea= *_i32(a,uint32(l1)+32)
if cf<ea{d=d9
p=e
f=cf
goto w
}
o=1
goto e
d:dS= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=d
dT= *_i32(a,uint32(g)+16)
dU= *_i32(a,uint32(l1)+40)
dV= *_i32(a,uint32(l1)+44)
if l0!=0{goto U
}
V:a1=0
Fn37099(m,l0,a1,a1,9744514,a1)
a=m.M
dW=m.ExcPending
if dW!=0{goto b
}
b9=0
W:if l==0{goto X
}
Y: *_i32(a,uint32(l0)+72)=dS
if b9!=0{i=d
j=b
k=f
goto c
}
e=b
goto a
y:am=0
if b0==am{l=am
goto d
}
if bZ==0{l=am
goto d
}
dM= *_i32(a,uint32(l0)+144)
dN= *_i32(a,uint32(p)+20)
a0=12
*_i32(a,uint32(dM+dN*a0)+8)=d
dO= *_i32(a,uint32(l0)+144)
dP= *_i32(a,uint32(b)+24)
*_i32(a,uint32(dO+dP*a0)+8)=bY
dQ= *_i32(a,uint32(l0)+144)
dR= *_i32(a,uint32(b)+28)
*_i32(a,uint32(dQ+dR*a0)+8)=bX
l=am
goto d
h:if z==0{goto Z
}
bW= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(bW)+72)=z
*_i32(a,uint32(bW)+68)=F
if aQ!=0{bX=F
bY=z
bZ=S
b0=T
goto y
}
l=0
goto d
z:if aj==0{goto aa
}
y=0
bR= *_i32(a,uint32(aj)+12)
if bR!=0{goto ab
}
Q=y
R=y
E=ag
ac:if E==0{goto ad
}
al=aj
ae:bV= *_i32(a,uint32(al)+20)
if bV!=0{al=bV
goto ae
}
dL= *_i32(a,uint32(al)+4)
switch dL-9{case 0,4:goto af
default:F=Q
z=R
S=E
T=y
goto h
}
ag:dE= *_i32(a,uint32(p)+20)
bP=12
*_i32(a,uint32(aV+dE*bP)+8)=d
dF= *_i32(a,uint32(l0)+144)
dG= *_i32(a,uint32(b)+24)
*_i32(a,uint32(dF+dG*bP)+8)=x
if x==0{goto ah
}
bQ= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(bQ)+72)=x
*_i32(a,uint32(bQ)+68)=aW
dH= *_i32(a,uint32(d)+32)
bX=aW
bY=x
bZ=dH
b0=1
goto y
ai:dB= *(*int32)(unsafe.Add(a,_consts[265]))
dC= *(*int32)(unsafe.Add(a,_consts[266]))
m.T0[dC].(func(*base.Module,int32,int32,int32))(m,dB,9811178,0)
a=m.M
dD=m.ExcPending
if dD!=0{goto b
}
*_i32(a,uint32(l0)+92)=2
i=q
j=h
k=ay
goto c
aj:dy= *(*int32)(unsafe.Add(a,_consts[265]))
dz= *(*int32)(unsafe.Add(a,_consts[266]))
m.T0[dz].(func(*base.Module,int32,int32,int32))(m,dy,9811178,0)
a=m.M
dA=m.ExcPending
if dA!=0{goto b
}
*_i32(a,uint32(l0)+92)=2
i=q
j=b
k=f
goto c
N:cP= *_i32(a,uint32(l1)+28)
if cP!=0{goto ak
}
de= *_i32(a,uint32(g)+4)
if de==0{e=b
goto a
}
if p==0{e=b
goto a
}
df= *_i32(a,uint32(g)+16)
if df==0{e=b
goto a
}
ag= *_i32(a,uint32(d)+32)
if ag==0{goto o
}
dg= *_i32(a,uint32(ag)+4)
if dg!=9{goto o
}
bH= *_i32(a,uint32(ag)+8)
if bH==0{goto o
}
dh=int32(*_u8(a,uint32(bH)))
if dh==32{aQ=0
goto al
}
o:aQ=1
al:bI= *_i32(a,uint32(l0)+88)
di= *_i32(a,uint32(bI)+72)
dj= *_i32(a,uint32(bI)+68)
dk= *_i32(a,uint32(l0)+144)
dl= *_i32(a,uint32(p)+20)
P= *_i32(a,uint32(dk+dl*12)+8)
if P==0{goto am
}
bJ= *_i32(a,uint32(d)+20)
dn= *_i32(a,uint32(P)+20)
if bJ!=dn{aj=bJ
goto z
}
aR=0
if d==P{aU=aR
goto p
}
aS=d
bK=aR
an:do=Fn37123(m,l0,aS,p)
a=m.M
dp=m.ExcPending
if dp!=0{goto b
}
bL=0
bM=bK+base.B2i32(do!=bL)
ah= *_i32(a,uint32(aS)+28)
if ah==bL{goto ao
}
if ah!=P{aS=ah
bK=bM
goto an
}
ao:if ah!=0{aU=bM
goto p
}
ai=d
aT=0
ap:if ai==P{aU=aT
goto p
}
dq=Fn37123(m,l0,ai,b)
a=m.M
dr=m.ExcPending
if dr!=0{goto b
}
bN= *_i32(a,uint32(ai)+24)
if bN!=0{ai=bN
aT=aT-base.B2i32(dq!=0)
goto ap
}
l=1
goto d
M:cz= *_i32(a,uint32(g)+4)
if cz!=0{goto aq
}
as=g+32
B= *_i32(a,uint32(as))
if uint32(B)<=9{goto ar
}
as:bl=7
if B!=bl{e=b
goto a
}
if d==0{e=b
goto a
}
h=as
at=bl
A:bm= *_i32(a,uint32(d)+4)
if int32(1)<<(uint(bm)%32)&270848!=0{goto at
}
bn=0
au:if bn!=0{e=b
goto a
}
q= *_i32(a,uint32(d)+20)
switch at-2{case 0,7:goto av
default:}
au= *_i32(a,uint32(c)+4)
av= *_i32(a,uint32(c))
if av<au{goto aw
}
cB= *_i32(a,uint32(c)+8)
if au!=0{goto ax
}
aw=4
ay:cC= *(*int32)(unsafe.Add(a,_consts[64]))
ax=m.T0[cC].(func(*base.Module,int32,int32)int32)(m,cB,aw<<3)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
if ax==0{goto aj
}
*_i32(a,uint32(c)+4)=aw
*_i32(a,uint32(c)+8)=ax
bo=ax
az:bp=bo+av<<3
*_i32(a,uint32(bp))=f
*_i32(a,uint32(bp)+4)=q
*_i32(a,uint32(c))=av+1
i=q
j=b
k=f
goto c
L:be= *_i32(a,uint32(d)+4)
if int32(1)<<(uint(be)%32)&270848!=0{goto aA
}
bf=0
aB:if bf!=0{e=b
goto a
}
t= *_i32(a,uint32(d)+20)
if t==0{e=b
goto a
}
I= *_i32(a,uint32(g)+4)
if I==0{goto aC
}
cu=int32(*_u8(a,uint32(I)))
V= *_i32(a,uint32(t)+8)
cv=int32(*_u8(a,uint32(V)))
if cu!=cv{e=b
goto a
}
if I==V{goto aD
}
if I==0{goto aE
}
if V==0{goto aF
}
ao=I
ap=V
aG:bg=int32(*_u8(a,uint32(ao)))
cw=int32(*_u8(a,uint32(ap)))
if bg!=cw{goto aH
}
bh=1
if bg!=0{ao=ao+bh
ap=ap+bh
goto aG
}
J=1
j:if J==0{e=b
goto a
}
bi= *_i32(a,uint32(t)+36)
if bi==0{goto aI
}
W= *_i32(a,uint32(bi)+8)
if W==0{goto aJ
}
X= *_i32(a,uint32(g)+8)
if X==0{e=b
goto a
}
if X==W{goto aK
}
if X==0{goto aL
}
if W==0{goto aM
}
aq=X
ar=W
aN:bj=int32(*_u8(a,uint32(aq)))
cy=int32(*_u8(a,uint32(ar)))
if bj!=cy{goto aO
}
bk=1
if bj!=0{aq=aq+bk
ar=ar+bk
goto aN
}
K=1
k:if K==0{e=b
goto a
}
i=t
j=b
k=f
goto c
aA:bf=base.B2i32(uint32(be)<=18)
goto aB
aC:i=t
j=b
k=f
goto c
aD:J=1
goto j
aE:J=0
goto j
aF:J=0
goto j
aH:J=0
goto j
aI:cx= *_i32(a,uint32(g)+8)
if cx!=0{e=b
goto a
}
i=t
j=b
k=f
goto c
aJ:i=t
j=b
k=f
goto c
aK:K=1
goto k
aL:K=0
goto k
aM:K=0
goto k
aO:K=0
goto k
aq:if d!=0{h=g
at=5
goto A
}
e=b
goto a
ar:if int32(1)<<(uint(B)%32)&836!=0{goto aP
}
if B==1{o=B
goto e
}
goto as
aP:if d!=0{h=as
at=B
goto A
}
e=b
goto a
at:bn=base.B2i32(uint32(bm)<=18)
goto au
av:ay=f+1
cE= *_i32(a,uint32(h)+4)
if cE!=0{goto aQ
}
az= *_i32(a,uint32(c)+4)
aA= *_i32(a,uint32(c))
if aA<az{goto aR
}
cG= *_i32(a,uint32(c)+8)
if az!=0{goto aS
}
aB=4
aT:cH= *(*int32)(unsafe.Add(a,_consts[64]))
aC=m.T0[cH].(func(*base.Module,int32,int32)int32)(m,cG,aB<<3)
a=m.M
cI=m.ExcPending
if cI!=0{goto b
}
if aC==0{goto ai
}
*_i32(a,uint32(c)+4)=aB
*_i32(a,uint32(c)+8)=aC
bq=aC
aU:br=bq+aA<<3
*_i32(a,uint32(br))=f
*_i32(a,uint32(br)+4)=q
*_i32(a,uint32(c))=aA+1
i=q
j=h
k=ay
goto c
aw:cA= *_i32(a,uint32(c)+8)
bo=cA
goto az
ax:aw=au<<1
goto ay
aV:u=q
aW:cJ= *_i32(a,uint32(u)+4)
if cJ!=1{goto g
}
Y= *_i32(a,uint32(h)+4)
cK=int32(*_u8(a,uint32(Y)))
Z= *_i32(a,uint32(u)+8)
cL=int32(*_u8(a,uint32(Z)))
if cK!=cL{goto g
}
if Y==Z{goto aX
}
if Y==0{goto aY
}
if Z==0{goto aZ
}
aD=Y
aE=Z
a0:bs=int32(*_u8(a,uint32(aD)))
cM=int32(*_u8(a,uint32(aE)))
if bs!=cM{goto a1
}
bt=1
if bs!=0{aD=aD+bt
aE=aE+bt
goto a0
}
L=1
l:if L==0{goto g
}
bu= *_i32(a,uint32(u)+36)
if bu==0{goto a2
}
aa= *_i32(a,uint32(bu)+8)
if aa==0{goto g
}
ab= *_i32(a,uint32(h)+8)
if ab==0{goto g
}
if ab==aa{goto a3
}
if ab==0{goto a4
}
if aa==0{goto a5
}
aF=ab
aG=aa
a6:bv=int32(*_u8(a,uint32(aF)))
cO=int32(*_u8(a,uint32(aG)))
if bv!=cO{goto a7
}
bw=1
if bv!=0{aF=aF+bw
aG=aG+bw
goto a6
}
N=1
m:if N!=0{goto x
}
g:bx= *_i32(a,uint32(u)+20)
if bx!=0{u=bx
goto aW
}
e=h
goto a
aQ:if q!=0{goto aV
}
e=h
goto a
aR:cF= *_i32(a,uint32(c)+8)
bq=cF
goto aU
aS:aB=az<<1
goto aT
aX:L=1
goto l
aY:L=0
goto l
aZ:L=0
goto l
a1:L=0
goto l
a2:cN= *_i32(a,uint32(h)+8)
if cN!=0{goto g
}
goto x
a3:N=1
goto m
a4:N=0
goto m
a5:N=0
goto m
a7:N=0
goto m
ak:cQ= *_i32(a,uint32(l1)+40)
cR= *_i32(a,uint32(l1)+44)
ac=0
C= *_i32(a,uint32(l2)+32)
if C==ac{goto q
}
cS= *_i32(a,uint32(C)+4)
if cS!=9{goto q
}
by= *_i32(a,uint32(C)+8)
if by==0{goto q
}
cT=int32(*_u8(a,uint32(by)))
if cT==32{bz=1
goto a8
}
q:bz=0
a8:aH= *_i32(a,uint32(l0)+144)
v= *_i32(a,uint32(l1)+48)
cU= *_i32(a,uint32(v)+28)
ad= *_i32(a,uint32(aH+cU*12))
if ad==0{goto B
}
cV= *_i32(a,uint32(v)+20)
cW= *_i32(a,uint32(aH+cV*12)+8)
if cW!=C{goto B
}
cX= *_i32(a,uint32(v)+24)
cY= *_i32(a,uint32(aH+cX*12)+8)
D=ad
af=cY
O=0
r:aK= *_i32(a,uint32(D)+4)
if aK==0{goto n
}
bC= *_i32(a,uint32(aK))
if bC<=0{goto n
}
if af!=0{goto n
}
db= *_i32(a,uint32(aK)+8)
bD=bC
aL=db
a9:dc= *_i32(a,uint32(aL))
if l2!=dc{goto ba
}
bF=1
if O!=0{aN=D
aO=bF
goto s
}
aP=bF
C:bG=aP
bb:o=bG
goto e
s:Fn16142(m,aN)
a=m.M
dd=m.ExcPending
if dd!=0{goto b
}
aP=aO
goto C
B:r= *_i32(a,uint32(l0)+88)
em= *_i64(a,uint32(r))
*_i32(a,uint32(r)+4)=l2
en= *_i64(a,uint32(r)+56)
*_i32(a,uint32(r)+60)=cR
*_i32(a,uint32(r)+56)=cQ
*_i32(a,uint32(r))=C
cZ= *_i32(a,uint32(l2)+20)
eo= *_i64(a,uint32(r)+68)
c0= *_i32(a,uint32(l1)+8)
w=Fn16251(m,c0,r)
a=m.M
c1=m.ExcPending
if c1!=0{goto b
}
aI= *_i32(a,uint32(l0)+88)
*_i64(a,uint32(aI)+68)=eo
*_i64(a,uint32(aI)+56)=en
*_i64(a,uint32(aI))=em
if w==0{bG= -1
goto bb
}
aJ=1
c2= *_i32(a,uint32(w))
if c2!=aJ{aN=w
aO= -1
goto s
}
if cZ==0{D=w
af=ac
O=aJ
goto r
}
c3= *_i32(a,uint32(l2)+32)
if bz|base.B2i32(c3==0)!=0{D=w
af=ac
O=aJ
goto r
}
if ad!=0{goto bc
}
bd:c5= *_i32(a,uint32(v)+28)
bA= *_i32(a,uint32(l0)+144)
c6= *_i32(a,uint32(v)+20)
ae=12
*_i32(a,uint32(bA+c6*ae)+8)=C
*_i32(a,uint32(bA+c5*ae))=w
bB=0
c7= *_i32(a,uint32(l0)+144)
c8= *_i32(a,uint32(v)+24)
*_i32(a,uint32(c7+c8*ae)+8)=bB
c9= *_i32(a,uint32(l0)+144)
da= *_i32(a,uint32(v)+28)
*_i32(a,uint32(c9+da*ae)+4)=23489
D=w
af=ac
O=bB
goto r
bc:Fn16142(m,ad)
a=m.M
c4=m.ExcPending
if c4!=0{goto b
}
goto bd
n:aM=0
if O==aM{aP=aM
goto C
}
aN=D
aO=aM
goto s
ba:bE=bD-1
if bE!=0{bD=bE
aL=aL+4
goto a9
}
goto n
am:dm= *_i32(a,uint32(d)+20)
aj=dm
goto z
p:aV= *_i32(a,uint32(l0)+144)
ds= *_i32(a,uint32(b)+24)
dt= *_i32(a,uint32(aV+ds*12)+8)
x=dt+aU
du= *_i32(a,uint32(d)+32)
if du==0{goto be
}
dv= *_i32(a,uint32(b)+28)
aW= *_i32(a,uint32(aV+dv*12)+8)
if aQ!=0{goto ag
}
if x==0{goto bf
}
bO= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(bO)+72)=x
*_i32(a,uint32(bO)+68)=aW
l=0
goto d
be:F=0
z=x
S=aR
T=1
goto h
bf:l=1
goto d
ah:l=1
goto d
aa:l=1
goto d
ab:ak=bR
aX=y
bS=y
bg:if ak==d{goto bh
}
dI=Fn37123(m,l0,ak,b)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto b
}
aY=aX+base.B2i32(dI!=0)
aZ=bS
bi:bU= *_i32(a,uint32(ak)+24)
if bU!=0{ak=bU
aX=aY
bS=aZ
goto bg
}
dK= *_i32(a,uint32(d)+32)
Q=aY
R=aZ
E=dK
goto ac
bh:bT=aX+1
aY=bT
aZ=bT
goto bi
ad:F=Q
z=R
S=0
T=y
goto h
af:if al!=E{F=Q
z=R
S=E
T=y
goto h
}
F=Q
z=R
S=E
T=1
goto h
Z:l=1
goto d
bj:n= *_i32(a,uint32(l0)+88)
dX= *_i32(a,uint32(n)+60)
*_i32(a,uint32(n)+60)=dV
dY= *_i32(a,uint32(n)+56)
*_i32(a,uint32(n)+56)=dU
dZ= *_i32(a,uint32(n)+4)
d0= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(n)+4)=d0
d1= *_i32(a,uint32(n)+72)
d2= *_i32(a,uint32(n)+68)
s=Fn16244(m,dT,n)
a=m.M
d3=m.ExcPending
if d3!=0{goto b
}
if s!=0{goto bk
}
*_i32(a,uint32(l0)+92)=2
b8=0
bl: *_i32(a,uint32(l0)+100)=b1
U= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(U)+60)=dX
*_i32(a,uint32(U)+4)=dZ
*_i32(a,uint32(U)+56)=dY
*_i32(a,uint32(U)+72)=d1
*_i32(a,uint32(U)+68)=d2
b9=b8
goto W
U:b1= *_i32(a,uint32(l0)+100)
if b1!=0{goto bj
}
goto V
bk:G=0
b2= *_i32(a,uint32(l0)+88)
if b2==G{H=G
goto i
}
if s==0{H=G
goto i
}
d4= *_i32(a,uint32(s))
switch d4-1{case 0,8:goto bm
case 1:goto bn
case 2:goto bo
case 3:goto bp
default:H=G
}
i:an=H
t:Fn16142(m,s)
a=m.M
d8=m.ExcPending
if d8!=0{goto b
}
b8=an
goto bl
bp:a2= *_i32(a,uint32(s)+24)
if a2==0{H=G
goto i
}
if a2==0{goto bq
}
b4=Fn37997(m,a2)
a=m.M
b5=0
if b5<b4{goto br
}
b6=b5
bs:b7=b6
bt:H=base.B2i32(b7!=0)
goto i
bm:b3= *_i32(a,uint32(s)+4)
if b3==0{H=G
goto i
}
d7= *_i32(a,uint32(b3))
an=base.B2i32(d7!=0)
goto t
bo:ep= *_f64(a,uint32(s)+16)
d6= *_i32(a,uint32(b2)+72)
an=base.F64_eq(ep,base.F64_convert_i32_s(d6))
goto t
bn:d5= *_i32(a,uint32(s)+8)
an=d5
goto t
bq:b7=0
goto bt
br:b6=b4
goto bs
X:ca= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(ca)+72)=di
*_i32(a,uint32(ca)+68)=dj
goto Y
R:eg= *(*int32)(unsafe.Add(a,_consts[265]))
eh= *(*int32)(unsafe.Add(a,_consts[266]))
m.T0[eh].(func(*base.Module,int32,int32,int32))(m,eg,9811178,0)
a=m.M
ei=m.ExcPending
if ei!=0{goto b
}
*_i32(a,uint32(l0)+92)=2
goto T
O:eb= *_i32(a,uint32(c)+8)
ch=eb
a7=cg
goto S
P:a5=a4<<1
goto Q
}
func Fn38000(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var i,j,f,a,g,b,k,h,l,n,c,d,o,p,q int32
if l2==0{goto b
}
i=int32(*(*uint8)(unsafe.Add(e,uint32(l0))))
if i==0{goto c
}
j=1
f=l0+j
a=l1
g=l2-j
b=i
d:k=int32(*(*uint8)(unsafe.Add(e,uint32(a))))
if b!=k{c=a
d=b
goto a
}
if k==0{c=a
d=b
goto a
}
if g==0{c=a
d=b
goto a
}
h=1
l=a+h
n=int32(*(*uint8)(unsafe.Add(e,uint32(f))))
if n!=0{f=f+h
a=l
g=g-h
b=n
goto d
}
c=l
d=0
a:o=c
p=d
e:q=int32(*(*uint8)(unsafe.Add(e,uint32(o))))
return p-q
b:return 0
c:o=l1
p=0
goto e
}
func Fn38018(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ah,cT,b,cU,cV,cW,cX,aE,h,aF,bp,bq,ai,br,bs,D int32
var bt,aG,bu,u,cY,E,bv,cZ,c0,c1,c2,bw,c3,c4,c5,aj int32
var bx,ak,by,bz,w,c6,c7,c8,c9,bA,bB,g,p,F,G,l int32
var da,al,aH,bC,db,dc,dd,aI,de,df,dg,dh,aJ,bD,bE,bF int32
var di,aK,dj,dk,dl,dm,aL,dn,do,dp,dq,am,aM,dr,ds,dt int32
var du,an,ao,dv,dw,dx,dy,bG,dz,aN,dA,dB,x,d,S,aO int32
var bH,bI,bJ,bK,bL,bM,bN,aP,aQ,ap,aR,T,aS,dC,bO,e int32
var f,o,y,U,aT,dD,bP,bQ,aU,dE,bR,bS,c,H,V,dF int32
var I,s,bT,bU,dG,dH,dI,aV,dJ,dK,dL,dM,aW,bV,bW,bX int32
var dN,aq,dO,aX,aY,aZ,bY,dP,dQ,dR,dS,dT,a0,a1,ar,dU int32
var bZ,b0,b1,b2,b3,b4,as,dV,dW,dX,dY,dZ,d0,d1,a2,b5 int32
var q,a3,b6,at,b7,au,b8,b9,ca,a4,cb,cc,cd,av,aw,W int32
var d2,X,ce,cf,cg,v,a5,J,a6,d3,d4,d5,d6,a7,d7,K int32
var a8,ch,Y,ax,a9,ba,ci,cj,ck,d8,cl,d9,cm,cn,ay,co int32
var bb,cp,az,cq,cr,cs,ct,z,ea,Z,cu,cv,cw,cx,cy,eb int32
var cz,cA,cB,L,bc,aA,bd,ec,ed,ee,ef,be,eg,bf,cC,cD int32
var cE,aB,bg,eh,ei,ej,ek,bh,el,bi,em,en,eo,ep,cF,eq int32
var aC,aa,aD,t,r,cG,cH,cI,er,es,i,j,k,et,eu,bj int32
var bk,bl,bm,cJ,cK,A,B,C,cL,ab,ac,ad,N,cM,cN,cO int32
var O,P,Q,R,cP,ae,cQ int32
var n,ev,ew,ex,ey,ez,eA,bn,af,eB,ag,eC,eD,eE,eF,cR int64
var eG,bo int64
var cS float64
_,_,_,_,_=c4,c7,dD,dE,dF
ah=0
cT=m.G0
b=cT-304
m.G0=b
cU= *_i32(a,uint32(l0)+68)
if cU<ah{goto H
}
cV= *_i32(a,uint32(l0)+68)
cW=28255056
cX= *(*int32)(unsafe.Add(a,_consts[267]))
if cX!=cW{goto I
}
J:aE= *(*int32)(unsafe.Add(a,_consts[268]))
if cV&-1073741825==aE{ak=0
goto l
}
h=l0+68
aF= *_i32(a,uint32(h))
if aF!=0{goto K
}
bp=aE
L: *_i32(a,uint32(h))=bp
bq=1
if aF==0{ak=bq
goto l
}
ai= *_i32(a,uint32(h))
br=aE|1073741824
if ai!=0{goto M
}
bs=br
N: *_i32(a,uint32(h))=bs
if ai==0{ak=bq
goto l
}
D=ai
O:if D&1073741824==0{goto P
}
u=D
Q:cY=m.G0
E=cY-16
m.G0=E
bv= -100
R:cZ= *_i32(a,uint32(h))
if cZ!=u{goto g
}
*_i32(a,uint32(E)+12)=0
c0= *_i32(a,uint32(h))
if c0!=u{goto g
}
*_i32(a,uint32(E)+12)=0
c1= *_i32(a,uint32(h))
if c1!=u{goto g
}
*_i32(a,uint32(E)+12)=0
c2= *_i32(a,uint32(h))
if c2!=u{goto g
}
*_i32(a,uint32(E)+12)=0
bw=bv+4
if bw!=0{bv=bw
goto R
}
c3= *_i32(a,uint32(h))
if c3!=u{goto g
}
S:c4=Fn38010(m,h,u,0)
a=m.M
c5= *_i32(a,uint32(h))
if c5==u{goto S
}
g:m.G0=E+16
T:aj= *_i32(a,uint32(h))
if aj!=0{goto U
}
bx=br
V: *_i32(a,uint32(h))=bx
if aj!=0{D=aj
goto O
}
ak=1
l:by=ak
W:bz=0
w=base.B2i32(by==bz)
c6= *_i32(a,uint32(l0)+4)
if c6==bz{goto X
}
Y:bA=b+16
bB=bA|10
g=l1
p=l2
F=ah
n=0
G=ah
l=ah
c:da=int32(*_u8(a,uint32(g)))
switch da{case 0:O=l0
P=b
Q=l
R=w
goto e
default:case 9,10,11,12,13,32:goto Z
case 37:goto aa
}
ab: *_i64(a,uint32(l0)+96)=0
dj= *_i32(a,uint32(l0)+40)
dk= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(dj-dk)
dl= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=dl
dm=int32(*_u8(a,uint32(g)))
if dm==37{goto m
}
aM= *_i32(a,uint32(l0)+4)
dr= *_i32(a,uint32(l0)+92)
if aM!=dr{goto ac
}
dt=Fn37976(m,l0)
a=m.M
du=m.ExcPending
if du!=0{goto b
}
an=g
ao=dt
s:dv=int32(*_u8(a,uint32(an)))
if dv!=ao{goto ad
}
dx= *_i32(a,uint32(l0)+4)
dy= *_i32(a,uint32(l0)+40)
ey= *_i64(a,uint32(l0)+104)
g=an+1
n=base.I64_extend_i32_s(dx-dy)+(ey+n)
goto c
H:by=0
goto W
I:Fn37797(m)
a=m.M
goto J
K:bp=aF
goto L
M:bs=ai
goto N
P:bt=D|1073741824
aG= *_i32(a,uint32(h))
if D==aG{goto ae
}
bu=aG
af: *_i32(a,uint32(h))=bu
if D!=aG{goto T
}
u=bt
goto Q
ae:bu=bt
goto af
U:bx=aj
goto V
e:if R==0{goto ag
}
ah:m.G0=P+304
return Q
t:O=cM
P=cN
Q= -1
R=cO
goto e
X:c7=Fn37928(m,l0)
a=m.M
c8=m.ExcPending
if c8!=0{goto b
}
c9= *_i32(a,uint32(l0)+4)
if c9==0{cM=l0
cN=b
cO=w
goto t
}
goto Y
b:return 0
h:if ad==0{O=l0
P=b
Q=N
R=w
goto e
}
Fn38023(m,ab)
a=m.M
Fn38023(m,ac)
a=m.M
O=l0
P=b
Q=N
R=w
goto e
d:if l!=0{goto ai
}
cL= -1
aj:ab=A
ac=B
ad=C
N=cL
goto h
u:cK=0
A=cK
B=cK
C=1
goto d
v:A=cJ
B=v
C=o
goto d
ak:cJ=0
goto v
n:aO=int32(*_u8(a,uint32(S)))
if 9<uint32((aO-48)&255){goto al
}
bH=S
bI=aO
bJ=0
am:bK=10
bL=255
bM=48
bN=bJ*bK+bI&bL-bM
aP=bH+1
aQ=int32(*_u8(a,uint32(aP)))
if uint32((aQ-bM)&bL)<uint32(bK){bH=aP
bI=aQ
bJ=bN
goto am
}
ap=aP
aR=aQ
T=bN
an:if aR&255!=109{goto ao
}
aS=0
dC=int32(*_u8(a,uint32(ap)+1))
bO=dC
e=aS
f=aS
o=base.B2i32(d!=aS)
y=ap+1
ap:U=y+1
switch bO&255-65{case 0,2,4,5,6,18,23,26,32,34,35,36,37,38,40,45,46,47,50,52,55:goto aq
default:A=e
B=f
C=o
goto d
case 11:goto ar
case 39:goto as
case 41:c=U
H=3
goto f
case 43:goto at
case 51,57:goto au
}
av:bG=aK-48
if 9<uint32(bG){goto w
}
dz=int32(*_u8(a,uint32(g)+2))
if dz!=36{goto w
}
*_i32(a,uint32(b)+300)=p
if 49<uint32(aK){goto aw
}
aN=p
ax: *_i32(a,uint32(b)+296)=aN+4
dA= *_i32(a,uint32(aN))
x=p
d=dA
S=g+3
goto n
ay:x=p
d=0
S=g+2
goto n
aa:aK=int32(*_u8(a,uint32(g)+1))
switch aK-37{case 0:goto ab
default:goto av
case 5:goto ay
}
Z:al=g
x:aH=al+1
bC=int32(*_u8(a,uint32(aH)))
if uint32(bC-9)<5{al=aH
goto x
}
if bC==32{al=aH
goto x
}
*_i64(a,uint32(l0)+96)=0
db= *_i32(a,uint32(l0)+40)
dc= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(db-dc)
dd= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=dd
y:aI= *_i32(a,uint32(l0)+4)
de= *_i32(a,uint32(l0)+92)
if aI!=de{goto az
}
dg=Fn37976(m,l0)
a=m.M
dh=m.ExcPending
if dh!=0{goto b
}
aJ=dg
aA:if uint32(aJ-9)<5{goto y
}
if aJ==32{goto y
}
bD= *_i32(a,uint32(l0)+4)
ev= *_i64(a,uint32(l0)+96)
if 0<=ev{goto aB
}
bF=bD
aC:di= *_i32(a,uint32(l0)+40)
ew= *_i64(a,uint32(l0)+104)
g=al+1
n=base.I64_extend_i32_s(bF-di)+(ew+n)
goto c
az: *_i32(a,uint32(l0)+4)=aI+1
df=int32(*_u8(a,uint32(aI)))
aJ=df
goto aA
aB:bE=bD-1
*_i32(a,uint32(l0)+4)=bE
bF=bE
goto aC
m:aL= *_i32(a,uint32(l0)+4)
dn= *_i32(a,uint32(l0)+92)
if aL!=dn{goto aD
}
dp=Fn37976(m,l0)
a=m.M
dq=m.ExcPending
if dq!=0{goto b
}
am=dp
aE:if uint32(am-9)<5{goto m
}
if am==32{goto m
}
an=g+1
ao=am
goto s
aD: *_i32(a,uint32(l0)+4)=aL+1
do=int32(*_u8(a,uint32(aL)))
am=do
goto aE
ac: *_i32(a,uint32(l0)+4)=aM+1
ds=int32(*_u8(a,uint32(aM)))
an=g
ao=ds
goto s
ad:ex= *_i64(a,uint32(l0)+96)
if 0<=ex{goto aF
}
aG:if 0<=ao{O=l0
P=b
Q=l
R=w
goto e
}
if l!=0{O=l0
P=b
Q=l
R=w
goto e
}
cM=l0
cN=b
cO=w
goto t
aF:dw= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dw-1
goto aG
w:dB= *_i32(a,uint32(p))
x=p+4
d=dB
S=g+1
goto n
aw:aN=p+bG<<2-4
goto ax
al:ap=S
aR=aO
T=0
goto an
ao:bO=aR
e=F
f=G
o=0
y=ap
goto ap
f:V=int32(*_u8(a,uint32(c)))
dF=base.B2i32(V&47==3)
if V&47==3{goto aH
}
I=H
aI:if V&47==3{goto aJ
}
s=V
aK:switch s-91{case 0:aq=T
bn=n
goto z
default:case 8:goto aL
case 19:goto aM
}
*_i64(a,uint32(l0)+96)=0
dG= *_i32(a,uint32(l0)+40)
dH= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(dG-dH)
dI= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+92)=dI
A:aV= *_i32(a,uint32(l0)+4)
dJ= *_i32(a,uint32(l0)+92)
if aV!=dJ{goto aN
}
dL=Fn37976(m,l0)
a=m.M
dM=m.ExcPending
if dM!=0{goto b
}
aW=dL
aO:if uint32(aW-9)<5{goto A
}
if aW==32{goto A
}
bV= *_i32(a,uint32(l0)+4)
ez= *_i64(a,uint32(l0)+96)
if 0<=ez{goto aP
}
bX=bV
aQ:dN= *_i32(a,uint32(l0)+40)
eA= *_i64(a,uint32(l0)+104)
aq=T
bn=base.I64_extend_i32_s(bX-dN)+(eA+n)
z:af=base.I64_extend_i32_s(aq)
*_i64(a,uint32(l0)+96)=af
dO= *_i32(a,uint32(l0)+40)
aX= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+104)=base.I64_extend_i32_s(dO-aX)
aY= *_i32(a,uint32(l0)+8)
if af==0{aZ=aY
goto B
}
if base.I64_extend_i32_s(aY-aX)<=af{aZ=aY
goto B
}
aZ=aX+base.I32_wrap_i64(af)
B: *_i32(a,uint32(l0)+92)=aZ
bY= *_i32(a,uint32(l0)+4)
dP= *_i32(a,uint32(l0)+92)
if bY!=dP{goto aR
}
dQ=Fn37976(m,l0)
a=m.M
dR=m.ExcPending
if dR!=0{goto b
}
if dQ<0{A=e
B=f
C=o
goto d
}
aS:eB= *_i64(a,uint32(l0)+96)
if 0<=eB{goto aT
}
aU:switch s-65{case 0,4,5,6,32,36,37,38:goto aV
default:i=c
j=e
k=f
case 23,47,55:as=16
goto j
case 26,34,50:goto aW
case 35,52:goto aX
case 40:goto aY
case 46:goto aZ
}
a:et= *_i32(a,uint32(l0)+4)
eu= *_i32(a,uint32(l0)+40)
eG= *_i64(a,uint32(l0)+104)
bj=i
bk=j
bo=base.I64_extend_i32_s(et-eu)+(eG+bn)
bl=k
bm=l+base.B2i32(d!=0)
C:g=bj+1
p=x
F=bk
n=bo
G=bl
l=bm
goto c
aq:c=y
H=0
goto f
ar:c=U
H=2
goto f
au:c=U
H=1
goto f
at:aU=int32(*_u8(a,uint32(y)+1))
dE=base.B2i32(aU==108)
if aU==108{goto a0
}
bR=U
a1:if aU==108{goto a2
}
bS=1
a3:c=bR
H=bS
goto f
as:aT=int32(*_u8(a,uint32(y)+1))
dD=base.B2i32(aT==104)
if aT==104{goto a4
}
bP=U
a5:if aT==104{goto a6
}
bQ= -1
a7:c=bP
H=bQ
goto f
a4:bP=y+2
goto a5
a6:bQ= -2
goto a7
a0:bR=y+2
goto a1
a2:bS=3
goto a3
aH:I=1
goto aI
aM:if d==0{bj=c
bk=e
bo=n
bl=f
bm=l
goto C
}
switch I+2{case 0:goto a8
case 1:goto a9
case 2,3:goto ba
default:bj=c
bk=e
bo=n
bl=f
bm=l
goto C
case 5:goto bb
}
aL:bT=1
if T<=bT{goto bc
}
bU=T
bd:aq=bU
bn=n
goto z
aJ:s=V|32
goto aK
bc:bU=bT
goto bd
bb: *_i64(a,uint32(d))=n
g=c+1
p=x
F=e
G=f
goto c
ba: *_u32(a,uint32(d))=uint32(n)
g=c+1
p=x
F=e
G=f
goto c
a9: *_u16(a,uint32(d))=uint16(n)
g=c+1
p=x
F=e
G=f
goto c
a8: *_u8(a,uint32(d))=uint8(n)
g=c+1
p=x
F=e
G=f
goto c
aN: *_i32(a,uint32(l0)+4)=aV+1
dK=int32(*_u8(a,uint32(aV)))
aW=dK
goto aO
aP:bW=bV-1
*_i32(a,uint32(l0)+4)=bW
bX=bW
goto aQ
aR: *_i32(a,uint32(l0)+4)=bY+1
goto aS
aT:dS= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dS-1
goto aU
o:d2=base.B2i32(s!=99)
if s!=99{goto be
}
X=aq+1
bf:if I==1{goto bg
}
if o!=0{goto bh
}
if d!=0{goto bi
}
bj:bi= *_i32(a,uint32(l0)+4)
em= *_i32(a,uint32(l0)+92)
if bi!=em{goto bk
}
eo=Fn37976(m,l0)
a=m.M
ep=m.ExcPending
if ep!=0{goto b
}
cF=eo
bl:eq=int32(*_u8(a,uint32(cF+b+17)))
if eq!=0{goto bj
}
aC=0
aa=aC
aD=aC
t=aC
r=aC
p:cG= *_i32(a,uint32(l0)+4)
eE= *_i64(a,uint32(l0)+96)
if 0<=eE{goto bm
}
cI=cG
bn:eF= *_i64(a,uint32(l0)+104)
er= *_i32(a,uint32(l0)+40)
cR=eF+base.I64_extend_i32_s(cI-er)
if cR==0{ab=t
ac=r
ad=o
N=l
goto h
}
if d2|base.B2i32(af==cR)==0{ab=t
ac=r
ad=o
N=l
goto h
}
if o!=0{goto bo
}
bp:if s==99{i=W
j=t
k=r
goto a
}
if r!=0{goto bq
}
br:if t==0{goto bs
}
es=0
*_u8(a,uint32(aa+t))=uint8(es)
i=W
j=t
k=r
goto a
D:q=bZ
a3=b5
E:if a3==0{goto bt
}
at=int32(*_u8(a,uint32(q)))
if at!=45{goto bu
}
b7=45
au=int32(*_u8(a,uint32(q)+1))
if au==0{av=q
aw=b7
goto q
}
if au==93{av=q
aw=b7
goto q
}
b8=1
b9=q+b8
ca=int32(*_u8(a,uint32(q-b8)))
if uint32(au)<=uint32(ca){goto bv
}
a4=ca
bw: *_u8(a,uint32(a4+(bA|1)))=uint8(a2)
cb=a4+1
cc=int32(*_u8(a,uint32(b9)))
if uint32(cb)<uint32(cc){a4=cb
goto bw
}
cd=cc
bx:av=b9
aw=cd
q: *_u8(a,uint32(b+16+aw)+1)=uint8(a2)
q=av
a3=0
goto E
by:a2=ar^1
b5=1
goto D
aV:cS=Fn38016(m,l0,I,0)
a=m.M
dY=m.ExcPending
if dY!=0{goto b
}
eD= *_i64(a,uint32(l0)+104)
dZ= *_i32(a,uint32(l0)+4)
d0= *_i32(a,uint32(l0)+40)
if eD==0-base.I64_extend_i32_s(dZ-d0){ab=e
ac=f
ad=o
N=l
goto h
}
if d==0{i=c
j=e
k=f
goto a
}
switch I{case 0:goto bz
case 1:goto bA
case 2:goto bB
default:i=c
j=e
k=f
goto a
}
j:ag=Fn37977(m,l0,as,0,-1)
a=m.M
dV=m.ExcPending
if dV!=0{goto b
}
eC= *_i64(a,uint32(l0)+104)
dW= *_i32(a,uint32(l0)+4)
dX= *_i32(a,uint32(l0)+40)
if eC==0-base.I64_extend_i32_s(dW-dX){ab=e
ac=f
ad=o
N=l
goto h
}
if s!=112{goto F
}
if d==0{goto F
}
*_u32(a,uint32(d))=uint32(ag)
i=c
j=e
k=f
goto a
aY:as=0
goto j
aX:as=10
goto j
aZ:as=8
goto j
aW:switch s-99{case 0,16:goto bC
default:}
a1=int32(*_u8(a,uint32(c)+1))
ar=base.B2i32(a1==94)
base.MemoryFill(m,b+16,ar,int32(257))
dU=0
*_u8(a,uint32(b)+16)=uint8(dU)
if a1==94{goto bD
}
bZ=c+1
bE:if a1==94{goto bF
}
b0=1
bG:b1=int32(*_u8(a,uint32(c+b0)))
if b1!=45{goto bH
}
b2=ar^1
*_u8(a,uint32(b)+62)=uint8(b2)
b4=b2
bI:a2=b4
b5=0
goto D
bC:base.MemoryFill(m,b+16,int32(255),int32(257))
dT=0
*_u8(a,uint32(b)+16)=uint8(dT)
if s!=115{W=c
goto o
}
a0=0
*_i32(a,uint32(bB))=a0
*_u8(a,uint32(bB)+4)=uint8(a0)
*_u8(a,uint32(b)+49)=uint8(a0)
W=c
goto o
bD:bZ=c+2
goto bE
bJ:b3=ar^1
*_u8(a,uint32(b)+110)=uint8(b3)
b4=b3
goto bI
bF:b0=2
goto bG
bH:if b1==93{goto bJ
}
goto by
F:if d==0{i=c
j=e
k=f
goto a
}
switch I+2{case 0:goto bK
case 1:goto bL
case 2,3:goto bM
default:i=c
j=e
k=f
goto a
case 5:}
*_i64(a,uint32(d))=ag
i=c
j=e
k=f
goto a
bM: *_u32(a,uint32(d))=uint32(ag)
i=c
j=e
k=f
goto a
bL: *_u16(a,uint32(d))=uint16(ag)
i=c
j=e
k=f
goto a
bK: *_u8(a,uint32(d))=uint8(ag)
i=c
j=e
k=f
goto a
bB:Fn38015(m)
a=m.M
d1=m.ExcPending
if d1!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
bA: *_f64(a,uint32(d))=cS
i=c
j=e
k=f
goto a
bz: *_f32(a,uint32(d))=base.F32_demote_f64(cS)
i=c
j=e
k=f
goto a
bt:b6=1
q=q+b6
a3=b6
goto E
bu:if at==0{A=e
B=f
C=o
goto d
}
if at!=93{av=q
aw=at
goto q
}
W=q
goto o
bv:cd=au
goto bx
be:X=31
goto bf
bg:if o!=0{goto bN
}
cf=d
bO: *_i64(a,uint32(b)+288)=0
cg=0
v=cf
a5=X
bP:J=cg
r:a6= *_i32(a,uint32(l0)+4)
d3= *_i32(a,uint32(l0)+92)
if a6!=d3{goto bQ
}
d5=Fn37976(m,l0)
a=m.M
d6=m.ExcPending
if d6!=0{goto b
}
a7=d5
bR:d7=int32(*_u8(a,uint32(b+a7+17)))
if d7==0{goto bS
}
*_u8(a,uint32(b)+11)=uint8(a7)
K=b+12
a8=b+11
ch=b+288
if ch!=0{goto bT
}
Y=28255504
bU:ax= *_i32(a,uint32(Y))
if a8==0{goto bV
}
if ax!=0{goto bW
}
a9=int32(*_u8(a,uint32(a8)))
ba=base.I32_extend8_s(a9)
if 0<=ba{goto bX
}
ci= *(*int32)(unsafe.Add(a,_consts[269]))
if ci!=0{goto bY
}
cj=28255024
*(*int32)(unsafe.Add(a,_consts[269]))=cj
ck=cj
bZ:d8= *_i32(a,uint32(ck))
if d8==0{goto b0
}
cl=a9-194
if 50<uint32(cl){goto k
}
d9= *_i32(a,uint32(cl<<2)+uint32(_consts[270]))
ct=d9
b1: *_i32(a,uint32(Y))=ct
z= -2
i:if z== -2{goto r
}
if z== -1{goto ak
}
if v!=0{goto b2
}
Z=J
b3:if o==0{J=Z
goto r
}
if Z!=a5{J=Z
goto r
}
cu=1
cv=a5<<(uint(cu)%32)|cu
cw=Fn38025(m,v,cv<<2)
a=m.M
if cw!=0{cg=Z
v=cw
a5=cv
goto bP
}
A=0
B=v
C=1
goto d
bN:ce=Fn38022(m,X<<2)
a=m.M
if ce==0{goto u
}
cf=ce
goto bO
bS:cx=0
cy=b+288
if cy!=0{goto b4
}
cz=1
b5:if cz!=0{aa=J
aD=v
t=cx
r=v
goto p
}
cJ=cx
goto v
bQ: *_i32(a,uint32(l0)+4)=a6+1
d4=int32(*_u8(a,uint32(a6)))
a7=d4
goto bR
bT:Y=ch
goto bU
G:z=cs
goto i
k: *(*int32)(unsafe.Add(a,_consts[271]))=25
*_i32(a,uint32(Y))=0
cs= -1
goto G
bV:if ax!=0{goto k
}
z=0
goto i
bW:cm=int32(*_u8(a,uint32(a8)))
cn=int32(uint32(cm)>>3)
if 7<uint32(cn-16|(ax>>26+cn)){goto k
}
ay=0
co=ax
bb=b+12
cp=cm
b6:az=cp&255-128|co<<6
if 0<=az{goto b7
}
if ay==0{ct=az
goto b1
}
cq=1
cr=int32(*_i8(a,uint32(bb)))
if cr< -64{ay=ay-cq
co=az
bb=bb+cq
cp=cr
goto b6
}
goto k
bX:if K!=0{goto b8
}
b9:z=base.B2i32(ba!=0)
goto i
b8: *_i32(a,uint32(K))=a9
goto b9
bY:ck=ci
goto bZ
b0:if K==0{cs=1
goto G
}
*_i32(a,uint32(K))=ba&57343
z=1
goto i
b7: *_i32(a,uint32(Y))=0
if K!=0{goto ca
}
cb:z=1-ay
goto i
ca: *_i32(a,uint32(K))=az
goto cb
b2:ea= *_i32(a,uint32(b)+12)
*_i32(a,uint32(v+J<<2))=ea
Z=J+1
goto b3
b4:eb= *_i32(a,uint32(cy))
cz=base.B2i32(eb==0)
goto b5
bh:cA=Fn38022(m,X)
a=m.M
if cA==0{goto u
}
cB=0
L=cA
bc=X
cc:aA=cB
cd:bd= *_i32(a,uint32(l0)+4)
ec= *_i32(a,uint32(l0)+92)
if bd!=ec{goto ce
}
ee=Fn37976(m,l0)
a=m.M
ef=m.ExcPending
if ef!=0{goto b
}
be=ee
cf:eg=int32(*_u8(a,uint32(b+be+17)))
if eg==0{goto cg
}
*_u8(a,uint32(aA+L))=uint8(be)
bf=aA+1
if bc!=bf{aA=bf
goto cd
}
cC=1
cD=bc<<(uint(cC)%32)|cC
cE=Fn38025(m,L,cD)
a=m.M
if cE!=0{cB=bf
L=cE
bc=cD
goto cc
}
A=L
B=0
C=1
goto d
ce: *_i32(a,uint32(l0)+4)=bd+1
ed=int32(*_u8(a,uint32(bd)))
be=ed
goto cf
cg:aa=aA
aD=L
t=L
r=0
goto p
bi:aB=0
ch:bg= *_i32(a,uint32(l0)+4)
eh= *_i32(a,uint32(l0)+92)
if bg!=eh{goto ci
}
ej=Fn37976(m,l0)
a=m.M
ek=m.ExcPending
if ek!=0{goto b
}
bh=ej
cj:el=int32(*_u8(a,uint32(b+bh+17)))
if el!=0{goto ck
}
aa=aB
aD=d
t=d
r=0
goto p
ci: *_i32(a,uint32(l0)+4)=bg+1
ei=int32(*_u8(a,uint32(bg)))
bh=ei
goto cj
ck: *_u8(a,uint32(aB+d))=uint8(bh)
aB=aB+1
goto ch
bk: *_i32(a,uint32(l0)+4)=bi+1
en=int32(*_u8(a,uint32(bi)))
cF=en
goto bl
bm:cH=cG-1
*_i32(a,uint32(l0)+4)=cH
cI=cH
goto bn
bo: *_i32(a,uint32(d))=aD
goto bp
bq: *_i32(a,uint32(r+aa<<2))=0
goto br
bs:i=W
j=0
k=r
goto a
ai:cL=l
goto aj
ag:cP=O+68
cl:ae= *_i32(a,uint32(cP))
if ae!=ae{goto cm
}
cQ=0
cn: *_i32(a,uint32(cP))=cQ
if ae!=ae{goto cl
}
goto ah
cm:cQ=ae
goto cn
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
