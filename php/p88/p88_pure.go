//go:build !arm64 && !amd64

package p88
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p87"
"math"
"unsafe"
)
func Fn3068(m*base.Module)int32{a:=m.M
var cZ,b,c0,c1,aO,c2,c3,c4,aP,ad,c5,ae,c6,aQ,c7,c8 int32
var g,c9,da,aR,z,e,aS,db,aT,f,dc,dd,aU,de,df,A int32
var dg,dh,aV,di,aW,af,dj,n,aX,aY,aZ,B,a0,ag,dk,dl int32
var C,a1,a2,D,a3,ah,dm,dn,do,a4,a5,E,a6,ai,dp,dq int32
var dr,ds,dt,du,dv,a7,a8,u,dw,dx,dy,dz,dA,a9,ba,aj int32
var dB,dC,dD,bb,bc,bd,dE,dF,F,ak,be,al,dG,am,bf,dH int32
var o,bg,bh,bi,G,bj,an,dI,dJ,dK,dL,bk,bl,bm,dM,dN int32
var ao,H,bn,bo,I,bp,ap,dO,dP,dQ,bq,br,J,bs,aq,dR int32
var dS,dT,dU,dV,bt,bu,v,dW,dX,dY,dZ,bv,bw,ar,d0,d1 int32
var bx,d2,by,bz,bA,d3,j,bB,bC,K,d4,d5,p,bD,bE,d6 int32
var d7,bF,bG,bH,bI,d8,bJ,L,bK,as,d9,ea,bL,bM,bN,bO int32
var eb,ec,q,bP,bQ,ed,bR,N,bS,at,ee,ef,bT,bU,au,bV int32
var eg,eh,O,bW,ei,bX,P,bY,av,ej,ek,bZ,b0,w,b1,el int32
var em,b2,en,b3,Q,b4,aw,eo,ep,b5,b6,h,b7,eq,er,d int32
var b8,ax,b9,es,ca,R,cb,ay,et,cc,cd,ce,cf,eu,ev,ew int32
var ex,ey,ez,r,i,cg,ch,eA,ci,S,cj,az,eB,eC,ck,cl int32
var cm,eD,T,cn,eE,co,U,cp,aA,eF,eG,cq,cr,aB,eH,eI int32
var cs,eJ,ct,V,cu,aC,eK,eL,cv,cw,x,eM,cx,eN,eO,aD int32
var eP,eQ,cy,eR,s,cz,cA,cB,eS,cC,W,cD,aE,eT,eU,cE int32
var cF,aF,eV,X,cG,cH,eW,cI,Y,cJ,aG,eX,eY,cK,cL,Z int32
var eZ,e0,cM,cN,e1,cO,aa,cP,aH,e2,e3,cQ,cR,t,e4,e5 int32
var e6,e7,aI,aJ,aK,e8,aL,e9,fa,fb,fc,fd,fe,ff,cS,fg int32
var fh,fi,k,fj,y,fk,cT,fl,ab,fm,cU,fn,fo,fp,aM,cV int32
var aN,cW,fq,cX,fr,ac int32
var fs,l,cY,c,ft,fu,fv,fw,fx,fy,fz,fA,fB,fC,fD int64
cZ=m.G0
b=cZ-80
m.G0=b
c0=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
c1= *(*int32)(unsafe.Add(a,_consts[1]))
aO=Fn11437(m)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if aO==0{goto s
}
aP=0
*_i32(a,uint32(b)+56)=aP
*_i64(a,uint32(b)+16)=137438953472
*_u8(a,uint32(b)+24)=uint8(aP)
*_i32(a,uint32(b)+12)=aO
ad=b+28
Fn3082(m,ad)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
ae=b+40
Fn3085(m,ae)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
aQ=0
*_i32(a,uint32(b)+68)=aQ
*_i64(a,uint32(b)+60)=0
*_i32(a,uint32(b)+52)=aQ
c7=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
*_u8(a,uint32(b)+25)=uint8(c7)
c8= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c8))=33554432
*_i32(a,uint32(b)+16)=4
if c0!=10{goto t
}
g=c1+8
u:c9=int32(*_u8(a,uint32(g)+8))
if c9==10{goto v
}
aR=g
w:z= *_i32(a,uint32(aR))
e= *_i32(a,uint32(z)+24)
aS= *_i32(a,uint32(b)+52)
if aS!=0{goto x
}
aT=27981244
y:f=Fn3087(m,ae,aT,aS)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if f== -1{goto z
}
n= *_i32(a,uint32(b)+16)
if uint32(f)<=255{goto A
}
C= *_i32(a,uint32(b)+20)
if uint32(f)<=65535{goto B
}
a4=n+5
if uint32(a4)<uint32(C){goto C
}
a5=C
D:E=a5<<1
if uint32(E)<=uint32(a4){a5=E
goto D
}
*_i32(a,uint32(b)+20)=E
a6= *_i32(a,uint32(b)+12)
ai=Fn11463(m,a6,E)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(b)+12)=ai
if ai!=0{goto E
}
Fn11415(m,a6)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
b:Fn13870(m,2,8593088,0)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
fi= *(*int32)(unsafe.Add(a,_consts[3]))
ab=fi
F:fm=int32(*_u8(a,uint32(b)+24))
cU= *_i32(a,uint32(b)+12)
if cU!=0{goto G
}
H:if fm&1!=0{ac=ab
goto f
}
Fn3083(m,ad)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
Fn3086(m,ae)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
aM= *_i32(a,uint32(b)+60)
if aM==0{ac=ab
goto f
}
cV= *_i32(a,uint32(b)+64)
if cV!=0{goto I
}
k:Fn11415(m,aM)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
ac=ab
f:m.G0=b+80
return ac
a:return 0
s:Fn13870(m,2,8997848,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4= *(*int32)(unsafe.Add(a,_consts[3]))
ac=c4
goto f
t:g=27997200
goto u
v:da= *_i32(a,uint32(g))
aR=da+8
goto w
d:fj= *_i32(a,uint32(b)+12)
y=Fn11462(m,(k+28)&-8)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
*_i32(a,uint32(y)+16)=k
*_i64(a,uint32(y)+8)=0
*_i64(a,uint32(y))=94489280513
cT=y+20
if k!=0{goto J
}
K:fl=0
*_u8(a,uint32(k+cT))=uint8(fl)
ab=y
goto F
e:o= *_i32(a,uint32(b)+16)
if uint32(e)<=255{goto L
}
H= *_i32(a,uint32(b)+20)
if uint32(e)<=65535{goto M
}
bq=o+5
if uint32(bq)<uint32(H){goto N
}
br=H
O:J=br<<1
if uint32(J)<=uint32(bq){br=J
goto O
}
*_i32(a,uint32(b)+20)=J
bs= *_i32(a,uint32(b)+12)
aq=Fn11463(m,bs,J)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
*_i32(a,uint32(b)+12)=aq
if aq==0{goto P
}
dS= *_i32(a,uint32(b)+16)
bt=aq
bu=dS
Q:v=bt+bu
*_u8(a,uint32(v)+4)=uint8(e)
dW=int32(uint32(e)>>8)
*_u8(a,uint32(v)+3)=uint8(dW)
dX=int32(uint32(e)>>16)
*_u8(a,uint32(v)+2)=uint8(dX)
dY=int32(uint32(e)>>24)
*_u8(a,uint32(v)+1)=uint8(dY)
dZ=22
*_u8(a,uint32(v))=uint8(dZ)
bx=5
R:d2= *_i32(a,uint32(b)+16)
by=bx+d2
*_i32(a,uint32(b)+16)=by
bz=by
S:bA= *_i32(a,uint32(z)+20)
if bA==0{k=bz
goto d
}
d3= *_i32(a,uint32(z)+16)
j=d3
bB=0
bC=bA
K=0
T:d4=int32(*_u8(a,uint32(z)+8))
if d4&4!=0{goto U
}
d5= *_i32(a,uint32(j)+24)
fs= *_i64(a,uint32(j)+16)
p=d5
l=fs
bD=K
bE=j+32
V:d6=int32(*_u8(a,uint32(j)+8))
switch d6{case 0:goto l
default:bF=j
case 12:goto W
}
X:if p==0{goto Y
}
d= *_i32(a,uint32(p)+16)
if d==0{goto Z
}
ev=int32(*_u8(a,uint32(b)+24))
if ev!=0{goto g
}
ew=int32(*_u8(a,uint32(b)+25))
if ew&1==0{goto g
}
ex= *_i32(a,uint32(b)+56)
Fn3084(m,b+72,ad,p,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
ez= *_i32(a,uint32(b)+72)
switch ez{case 0:goto g
case 1:goto aa
default:goto b
}
h:be= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=be+1
al= *_i32(a,uint32(g))
dG= *_i32(a,uint32(g)+4)
am=ak+be<<4
bf= *_i32(a,uint32(g)+8)
*_i32(a,uint32(am)+8)=bf
*_i32(a,uint32(am)+4)=dG
*_i32(a,uint32(am))=al
if bf&65280==0{goto e
}
dH= *_i32(a,uint32(al))
*_i32(a,uint32(al))=dH+1
goto e
x:db= *_i32(a,uint32(g))
aT=db
goto y
z:dd= *_i32(a,uint32(b)+52)
aU=dd+1
*_i32(a,uint32(b)+52)=aU
if aU==0{goto ab
}
df=int32(*_u8(a,uint32(g)+9))
if df==0{goto e
}
A= *_i32(a,uint32(b)+68)
dg= *_i32(a,uint32(b)+64)
if uint32(dg)<uint32(A){goto ac
}
if A==0{goto ad
}
*_i32(a,uint32(b)+68)=A<<1
aW= *_i32(a,uint32(b)+60)
af=Fn11463(m,aW,A<<5)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*_i32(a,uint32(b)+60)=af
if af!=0{ak=af
goto h
}
*_i32(a,uint32(b)+60)=aW
goto e
ab:Fn13870(m,2,8597896,0)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto b
ac:dh= *_i32(a,uint32(b)+60)
ak=dh
goto h
ad: *_i32(a,uint32(b)+68)=2
aV=Fn11437(m)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
*_i32(a,uint32(b)+60)=aV
ak=aV
goto h
i: *_i32(a,uint32(b)+16)=F
k=F
goto d
m:bd=bb+bc
*_u8(a,uint32(bd)+1)=uint8(f)
dE=1
*_u8(a,uint32(bd))=uint8(dE)
dF= *_i32(a,uint32(b)+16)
F=dF+2
goto i
n:aj=a9+ba
*_u8(a,uint32(aj)+2)=uint8(f)
dB=int32(uint32(f)>>8)
*_u8(a,uint32(aj)+1)=uint8(dB)
dC=2
*_u8(a,uint32(aj))=uint8(dC)
dD= *_i32(a,uint32(b)+16)
F=dD+3
goto i
o:u=a7+a8
*_u8(a,uint32(u)+4)=uint8(f)
dw=int32(uint32(f)>>8)
*_u8(a,uint32(u)+3)=uint8(dw)
dx=int32(uint32(f)>>16)
*_u8(a,uint32(u)+2)=uint8(dx)
dy=int32(uint32(f)>>24)
*_u8(a,uint32(u)+1)=uint8(dy)
dz=3
*_u8(a,uint32(u))=uint8(dz)
dA= *_i32(a,uint32(b)+16)
F=dA+5
goto i
C:dv= *_i32(a,uint32(b)+12)
a7=dv
a8=n
goto o
ae:du= *_i32(a,uint32(b)+12)
a9=du
ba=n
goto n
af:dt= *_i32(a,uint32(b)+12)
bb=dt
bc=n
goto m
ag:Fn11415(m,a0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto b
A:aX=n+2
aY= *_i32(a,uint32(b)+20)
if uint32(aX)<uint32(aY){goto af
}
aZ=aY
ah:B=aZ<<1
if uint32(B)<=uint32(aX){aZ=B
goto ah
}
*_i32(a,uint32(b)+20)=B
a0= *_i32(a,uint32(b)+12)
ag=Fn11463(m,a0,B)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
*_i32(a,uint32(b)+12)=ag
if ag==0{goto ag
}
dl= *_i32(a,uint32(b)+16)
bb=ag
bc=dl
goto m
B:a1=n+3
if uint32(a1)<uint32(C){goto ae
}
a2=C
ai:D=a2<<1
if uint32(D)<=uint32(a1){a2=D
goto ai
}
*_i32(a,uint32(b)+20)=D
a3= *_i32(a,uint32(b)+12)
ah=Fn11463(m,a3,D)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
*_i32(a,uint32(b)+12)=ah
if ah!=0{goto aj
}
Fn11415(m,a3)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto b
aj:dn= *_i32(a,uint32(b)+16)
a9=ah
ba=dn
goto n
E:dq= *_i32(a,uint32(b)+16)
a7=ai
a8=dq
goto o
L:bg=o+2
bh= *_i32(a,uint32(b)+20)
if uint32(bh)<=uint32(bg){goto ak
}
dL= *_i32(a,uint32(b)+12)
bk=dL
bl=o
al:bm=bk+bl
*_u8(a,uint32(bm)+1)=uint8(e)
dM=20
*_u8(a,uint32(bm))=uint8(dM)
dN= *_i32(a,uint32(b)+16)
ao=dN+2
*_i32(a,uint32(b)+16)=ao
if e==0{k=ao
goto d
}
bz=ao
goto S
ak:bi=bh
am:G=bi<<1
if uint32(G)<=uint32(bg){bi=G
goto am
}
*_i32(a,uint32(b)+20)=G
bj= *_i32(a,uint32(b)+12)
an=Fn11463(m,bj,G)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
*_i32(a,uint32(b)+12)=an
if an!=0{goto an
}
Fn11415(m,bj)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
goto b
an:dJ= *_i32(a,uint32(b)+16)
bk=an
bl=dJ
goto al
p:ar=bv+bw
*_u8(a,uint32(ar)+2)=uint8(e)
d0=int32(uint32(e)>>8)
*_u8(a,uint32(ar)+1)=uint8(d0)
d1=21
*_u8(a,uint32(ar))=uint8(d1)
bx=3
goto R
P:Fn11415(m,bs)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
goto b
N:dU= *_i32(a,uint32(b)+12)
bt=dU
bu=o
goto Q
ao:dT= *_i32(a,uint32(b)+12)
bv=dT
bw=o
goto p
M:bn=o+3
if uint32(bn)<uint32(H){goto ao
}
bo=H
ap:I=bo<<1
if uint32(I)<=uint32(bn){bo=I
goto ap
}
*_i32(a,uint32(b)+20)=I
bp= *_i32(a,uint32(b)+12)
ap=Fn11463(m,bp,I)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
*_i32(a,uint32(b)+12)=ap
if ap!=0{goto aq
}
Fn11415(m,bp)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto b
aq:dP= *_i32(a,uint32(b)+16)
bv=ap
bw=dP
goto p
ar:fg= *_i32(a,uint32(b)+16)
k=fg
goto d
U:p=bB
l=base.I64_extend_i32_u(K)
bD=K+1
bE=j+16
goto V
l:cS=bC-1
if cS!=0{j=bE
bB=p
bC=cS
K=bD
goto T
}
goto ar
W:d7= *_i32(a,uint32(j))
bF=d7
goto X
c:fe=Fn3073(m,b+12,bF)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe!=0{goto b
}
goto l
Y:cY=l>>63
c=l^cY-cY
if uint64(c)<=255{goto as
}
q= *_i32(a,uint32(b)+16)
if uint64(c)<=65535{goto at
}
O= *_i32(a,uint32(b)+20)
if uint64(c)<=4294967295{goto au
}
b2=q+9
if uint32(b2)<uint32(O){goto av
}
b3=O
aw:Q=b3<<1
if uint32(Q)<=uint32(b2){b3=Q
goto aw
}
*_i32(a,uint32(b)+20)=Q
b4= *_i32(a,uint32(b)+12)
aw=Fn11463(m,b4,Q)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
*_i32(a,uint32(b)+12)=aw
if aw==0{goto ax
}
ep= *_i32(a,uint32(b)+16)
b5=aw
b6=ep
ay:h=b5+b6
*_u8(a,uint32(h)+8)=uint8(c)
fx=int64(uint64(c)>>8)
*_u8(a,uint32(h)+7)=uint8(fx)
fy=int64(uint64(c)>>16)
*_u8(a,uint32(h)+6)=uint8(fy)
fz=int64(uint64(c)>>24)
*_u8(a,uint32(h)+5)=uint8(fz)
fA=int64(uint64(c)>>32)
*_u8(a,uint32(h)+4)=uint8(fA)
fB=int64(uint64(c)>>40)
*_u8(a,uint32(h)+3)=uint8(fB)
fC=int64(uint64(c)>>48)
*_u8(a,uint32(h)+2)=uint8(fC)
fD=int64(uint64(c)>>56)
*_u8(a,uint32(h)+1)=uint8(fD)
if 0<=l{goto az
}
b7=33
aA: *_u8(a,uint32(h))=uint8(b7)
eq= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=eq+9
goto c
as:bG= *_i32(a,uint32(b)+16)
bH=bG+2
bI= *_i32(a,uint32(b)+20)
if uint32(bH)<uint32(bI){goto aB
}
bJ=bI
aC:L=bJ<<1
if uint32(L)<=uint32(bH){bJ=L
goto aC
}
*_i32(a,uint32(b)+20)=L
bK= *_i32(a,uint32(b)+12)
as=Fn11463(m,bK,L)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(b)+12)=as
if as==0{goto aD
}
ea= *_i32(a,uint32(b)+16)
bL=as
bM=ea
aE:bN=bL+bM
*_u8(a,uint32(bN)+1)=uint8(c)
if 0<=l{goto aF
}
bO=7
aG: *_u8(a,uint32(bN))=uint8(bO)
eb= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=eb+2
goto c
aD:Fn11415(m,bK)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto b
aB:d8= *_i32(a,uint32(b)+12)
bL=d8
bM=bG
goto aE
aF:bO=6
goto aG
at:bP=q+3
bQ= *_i32(a,uint32(b)+20)
if uint32(bP)<uint32(bQ){goto aH
}
bR=bQ
aI:N=bR<<1
if uint32(N)<=uint32(bP){bR=N
goto aI
}
*_i32(a,uint32(b)+20)=N
bS= *_i32(a,uint32(b)+12)
at=Fn11463(m,bS,N)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
*_i32(a,uint32(b)+12)=at
if at==0{goto aJ
}
ef= *_i32(a,uint32(b)+16)
bT=at
bU=ef
aK:au=bT+bU
*_u8(a,uint32(au)+2)=uint8(c)
ft=int64(uint64(c)>>8)
*_u8(a,uint32(au)+1)=uint8(ft)
if 0<=l{goto aL
}
bV=9
aM: *_u8(a,uint32(au))=uint8(bV)
eg= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=eg+3
goto c
aJ:Fn11415(m,bS)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto b
aH:ed= *_i32(a,uint32(b)+12)
bT=ed
bU=q
goto aK
aL:bV=8
goto aM
au:bW=q+5
if uint32(bW)<uint32(O){goto aN
}
bX=O
aO:P=bX<<1
if uint32(P)<=uint32(bW){bX=P
goto aO
}
*_i32(a,uint32(b)+20)=P
bY= *_i32(a,uint32(b)+12)
av=Fn11463(m,bY,P)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
*_i32(a,uint32(b)+12)=av
if av==0{goto aP
}
ek= *_i32(a,uint32(b)+16)
bZ=av
b0=ek
aQ:w=bZ+b0
*_u8(a,uint32(w)+4)=uint8(c)
fu=int64(uint64(c)>>8)
*_u8(a,uint32(w)+3)=uint8(fu)
fv=int64(uint64(c)>>16)
*_u8(a,uint32(w)+2)=uint8(fv)
fw=int64(uint64(c)>>24)
*_u8(a,uint32(w)+1)=uint8(fw)
if 0<=l{goto aR
}
b1=11
aS: *_u8(a,uint32(w))=uint8(b1)
el= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=el+5
goto c
aP:Fn11415(m,bY)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
goto b
aN:ei= *_i32(a,uint32(b)+12)
bZ=ei
b0=q
goto aQ
aR:b1=10
goto aS
ax:Fn11415(m,b4)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
goto b
av:en= *_i32(a,uint32(b)+12)
b5=en
b6=q
goto ay
az:b7=32
goto aA
aT:Fn11415(m,cP)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
goto b
aU:Fn11415(m,cJ)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
goto b
aV:Fn11415(m,cD)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
goto b
aW:Fn11415(m,cb)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
goto b
Z:b8= *_i32(a,uint32(b)+16)
ax=b8+1
b9= *_i32(a,uint32(b)+20)
if uint32(ax)<uint32(b9){goto aX
}
ca=b9
aY:R=ca<<1
if uint32(R)<=uint32(ax){ca=R
goto aY
}
*_i32(a,uint32(b)+20)=R
cb= *_i32(a,uint32(b)+12)
ay=Fn11463(m,cb,R)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
*_i32(a,uint32(b)+12)=ay
if ay==0{goto aW
}
cc= *_i32(a,uint32(b)+16)
cd=ay
ce=cc+1
cf=cc
aZ: *_i32(a,uint32(b)+16)=ce
eu=13
*_u8(a,uint32(cd+cf))=uint8(eu)
goto c
aX:es= *_i32(a,uint32(b)+12)
cd=es
ce=ax
cf=b8
goto aZ
j:Fn11415(m,aL)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
goto b
g:eQ= *_i32(a,uint32(b)+56)
cy=eQ+1
*_i32(a,uint32(b)+56)=cy
if cy==0{goto a0
}
s= *_i32(a,uint32(b)+16)
if uint32(d)<=255{goto a1
}
X= *_i32(a,uint32(b)+20)
if uint32(d)<=65535{goto a2
}
cM=d+5
cN=cM+s
if uint32(cN)<uint32(X){goto a3
}
cO=X
a4:aa=cO<<1
if uint32(aa)<=uint32(cN){cO=aa
goto a4
}
*_i32(a,uint32(b)+20)=aa
cP= *_i32(a,uint32(b)+12)
aH=Fn11463(m,cP,aa)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
*_i32(a,uint32(b)+12)=aH
if aH==0{goto aT
}
e3= *_i32(a,uint32(b)+16)
cQ=aH
cR=e3
a5:t=cQ+cR
*_u8(a,uint32(t)+4)=uint8(d)
e4=int32(uint32(d)>>8)
*_u8(a,uint32(t)+3)=uint8(e4)
e5=int32(uint32(d)>>16)
*_u8(a,uint32(t)+2)=uint8(e5)
e6=int32(uint32(d)>>24)
*_u8(a,uint32(t)+1)=uint8(e6)
e7=19
*_u8(a,uint32(t))=uint8(e7)
aI=t
aJ=cM
aK=5
q:if d!=0{goto a6
}
a7:e8= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aJ+e8
goto c
aa:r= *_i32(a,uint32(b)+16)
i= *_i32(a,uint32(b)+76)
if uint32(i)<=255{goto a8
}
T= *_i32(a,uint32(b)+20)
if uint32(i)<=65535{goto a9
}
cs=r+5
if uint32(cs)<uint32(T){goto ba
}
ct=T
bb:V=ct<<1
if uint32(V)<=uint32(cs){ct=V
goto bb
}
*_i32(a,uint32(b)+20)=V
cu= *_i32(a,uint32(b)+12)
aC=Fn11463(m,cu,V)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
*_i32(a,uint32(b)+12)=aC
if aC==0{aL=cu
goto j
}
eL= *_i32(a,uint32(b)+16)
cv=aC
cw=eL
bc:x=cv+cw
*_u8(a,uint32(x)+4)=uint8(i)
eM=int32(uint32(i)>>8)
*_u8(a,uint32(x)+3)=uint8(eM)
cx=16
eN=int32(uint32(i)>>(uint(cx)%32))
*_u8(a,uint32(x)+2)=uint8(eN)
eO=int32(uint32(i)>>24)
*_u8(a,uint32(x)+1)=uint8(eO)
*_u8(a,uint32(x))=uint8(cx)
aD=5
r:eP= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=aD+eP
goto c
a8:cg=r+2
ch= *_i32(a,uint32(b)+20)
if uint32(cg)<uint32(ch){goto bd
}
ci=ch
be:S=ci<<1
if uint32(S)<=uint32(cg){ci=S
goto be
}
*_i32(a,uint32(b)+20)=S
cj= *_i32(a,uint32(b)+12)
az=Fn11463(m,cj,S)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
*_i32(a,uint32(b)+12)=az
if az==0{aL=cj
goto j
}
eC= *_i32(a,uint32(b)+16)
ck=az
cl=eC
bf:cm=ck+cl
*_u8(a,uint32(cm)+1)=uint8(i)
eD=14
*_u8(a,uint32(cm))=uint8(eD)
aD=2
goto r
bd:eA= *_i32(a,uint32(b)+12)
ck=eA
cl=r
goto bf
a9:cn=r+3
if uint32(cn)<uint32(T){goto bg
}
co=T
bh:U=co<<1
if uint32(U)<=uint32(cn){co=U
goto bh
}
*_i32(a,uint32(b)+20)=U
cp= *_i32(a,uint32(b)+12)
aA=Fn11463(m,cp,U)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
*_i32(a,uint32(b)+12)=aA
if aA==0{aL=cp
goto j
}
eG= *_i32(a,uint32(b)+16)
cq=aA
cr=eG
bi:aB=cq+cr
*_u8(a,uint32(aB)+2)=uint8(i)
eH=int32(uint32(i)>>8)
*_u8(a,uint32(aB)+1)=uint8(eH)
eI=15
*_u8(a,uint32(aB))=uint8(eI)
aD=3
goto r
bg:eE= *_i32(a,uint32(b)+12)
cq=eE
cr=r
goto bi
ba:eJ= *_i32(a,uint32(b)+12)
cv=eJ
cw=r
goto bc
a0:Fn13870(m,2,8575933,0)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
goto b
a1:cz=d+2
cA=cz+s
cB= *_i32(a,uint32(b)+20)
if uint32(cA)<uint32(cB){goto bj
}
cC=cB
bk:W=cC<<1
if uint32(W)<=uint32(cA){cC=W
goto bk
}
*_i32(a,uint32(b)+20)=W
cD= *_i32(a,uint32(b)+12)
aE=Fn11463(m,cD,W)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
*_i32(a,uint32(b)+12)=aE
if aE==0{goto aV
}
eU= *_i32(a,uint32(b)+16)
cE=aE
cF=eU
bl:aF=cE+cF
*_u8(a,uint32(aF)+1)=uint8(d)
eV=17
*_u8(a,uint32(aF))=uint8(eV)
aI=aF
aJ=cz
aK=2
goto q
bj:eS= *_i32(a,uint32(b)+12)
cE=eS
cF=s
goto bl
a2:cG=d+3
cH=cG+s
if uint32(cH)<uint32(X){goto bm
}
cI=X
bn:Y=cI<<1
if uint32(Y)<=uint32(cH){cI=Y
goto bn
}
*_i32(a,uint32(b)+20)=Y
cJ= *_i32(a,uint32(b)+12)
aG=Fn11463(m,cJ,Y)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
*_i32(a,uint32(b)+12)=aG
if aG==0{goto aU
}
eY= *_i32(a,uint32(b)+16)
cK=aG
cL=eY
bo:Z=cK+cL
*_u8(a,uint32(Z)+2)=uint8(d)
eZ=int32(uint32(d)>>8)
*_u8(a,uint32(Z)+1)=uint8(eZ)
e0=18
*_u8(a,uint32(Z))=uint8(e0)
aI=Z
aJ=cG
aK=3
goto q
bm:eW= *_i32(a,uint32(b)+12)
cK=eW
cL=s
goto bo
a3:e1= *_i32(a,uint32(b)+12)
cQ=e1
cR=s
goto a5
a6:base.MemoryCopy(m,aI+aK,p+20,d)
goto a7
J:base.MemoryCopy(m,cT,fj,k)
goto K
G:Fn11415(m,cU)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
goto H
I:aN=aM
cW=cV
bp:Fn13803(m,aN)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
cX=cW-1
if cX!=0{aN=aN+16
cW=cX
goto bp
}
goto k
goto k
}
func Fn4785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var du,az,dv,dw,dx,i,j,k,l,d,bl,dy,dz,dA,bm,ap int32
var bn,Q,t,R,dB,bo,dC,bp,dD,K,e,dE,bq,aA,aq,H int32
var I,aB,br,aC,h,n,J,bs,dF,o,ah,bt,bu,bv,ar,bw int32
var bx,dG,S,T,U,as,aD,dH,dI,by,bz,bA,ai,bB,bC,dJ int32
var aE,bD,bE,bF,bG,aF,bH,u,v,bI,dK,bJ,dL,bK,dM,bL int32
var dN,bM,dO,bN,dP,bO,dQ,bP,dR,aG,bQ,bR,bS,dS,bT,aH int32
var aI,bU,aJ,aK,bV,dT,aL,bW,aM,bX,aN,aO,bY,bZ,w,x int32
var b0,dU,b1,dV,b2,dW,b3,dX,b4,dY,b5,dZ,b6,d0,b7,d1 int32
var aP,b8,aQ,b9,at,au,aR,d2,L,V,W,X,ca,cb,aS,g int32
var N,p,cc,cd,aT,ce,cf,cg,ch,Y,q,ci,cj,ck,d3,d4 int32
var O,Z,cl,cm,d5,aa,ab,ac,av,aU,d6,d7,aV,cn,co,aW int32
var aX,cp,d8,aY,cq,cr,cs,aZ,ct,cu,y,z,cv,d9,cw,ea int32
var cx,eb,cy,ec,cz,ed,cA,ee,cB,ef,cC,eg,a0,cD,cE,cF int32
var eh,cG,a1,a2,a3,a4,a5,cH,ei,a6,cI,a7,cJ,a8,a9,cK int32
var cL,A,B,cM,ej,cN,ek,cO,el,cP,em,cQ,en,cR,eo,cS int32
var ep,cT,eq,ba,cU,bb,cV,aw,ax,bc,er,P,ad,ae,af,cW int32
var C,cX,cY,cZ,es,et,eu,c0,ev,c1,ew,c2,ex,c3,ey,aj int32
var ez,c4,eA,c5,ag,ak,al,am,c,b,bd,c6,c7,eB,eC,eD int32
var eE,eF,eG,eH,c8,c9,da,eI,eJ,eK,eL,eM,eN,eO,eP,eQ int32
var eR,be,eS,eT,eU,eV,db,bf,eW,eX,dc,eY,eZ,e0,e1,e2 int32
var e3,bg,e4,f,dd,e5,de,e6,r,D,E,F,s,e7,e8,e9 int32
var df,fa,dg,bh,an,fb,dh,fc,fd,di,dj,G,fe,dk,ff,dl int32
var fg,dm,fh,dn,fi,fj,fk,do,fl,fm,fn,dp,dq,dr,ds,dt int32
var bi,bj,ao,ay,fo int32
var fp,fq,fr,fs,ft,bk int64
var fu float64
_,_,_=dw,eZ,e2
du=m.G0
az=du-400
m.G0=az
dv= *_i32(a,uint32(l0))
dw=Fn36536(m,dv,az- -64)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
i=l0
j=l1
k=l2
l=l3
d=az
bl=0
s:dy= *_i32(a,uint32(i))
dz=Fn36475(m,dy,d- -64,d+60)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
bm= *_i32(a,uint32(d)+60)
switch bm{case 0,15,19,21,22,24,32:ap=bl
goto t
default:}
ap=bm
t:if dz==0{ao=d
ay=ap
goto g
}
bn= *_i32(a,uint32(i))
Q= *_i32(a,uint32(d- -64+36)+4)
t=Fn36558(m,d- -64+36)
a=m.M
R= *_i32(a,uint32(d- -64))
if Q!=0{goto j
}
if t==0{goto j
}
*_i32(a,uint32(d))=t
Fn10898(m,0,2,8440130,d)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
r=i
D=j
E=k
F=l
s=d
c:e7= *(*int32)(unsafe.Add(a,_consts[4]))
if e7==0{goto u
}
e8= *_i32(a,uint32(r))
Fn36532(m,e8)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
ao=s
ay= -1001
g:Fn36538(m,ao- -64)
a=m.M
fo=m.ExcPending
if fo==0{m.G0=ao+400
return ay
}
a:return 0
k:if dt!=2{i=dp
j=dq
k=dr
l=ds
d=bi
bl=bj
goto s
}
ao=bi
ay=bj
goto g
l:df=b- -64
fa= *_i32(a,uint32(df)+16)
if fa!=0{goto v
}
dg=0
w:bh=b- -64
an= *_i32(a,uint32(bh)+16)
fb= *_i32(a,uint32(bh))
bk= *_i64(a,uint32(bh)+24)
if 9223372036854775807<=uint64(bk){goto x
}
*_i64(a,uint32(b)+24)=bk
dj=4
y: *_i32(a,uint32(b)+32)=dj
G=Fn11462(m,(an+28)&-8)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
*_i32(a,uint32(G)+16)=an
*_i64(a,uint32(G)+8)=0
*_i64(a,uint32(G))=94489280513
dk=G+20
if an!=0{goto z
}
A:ff=0
*_u8(a,uint32(an+dk))=uint8(ff)
dl=m.T0[ak].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,ag,G,b+40,b+24,fb,am)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
dm= *_i32(a,uint32(G)+4)
if dm&64!=0{goto h
}
fh= *_i32(a,uint32(G))
dn=fh-1
*_i32(a,uint32(G))=dn
if dn!=0{goto h
}
if dm&128!=0{goto B
}
Fn11415(m,G)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
h:Fn13803(m,b+40)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
Fn13803(m,b+24)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
if al|dl!=0{goto C
}
D:fl= *_i32(a,uint32(ag))
fm=Fn36475(m,fl,b- -64,b+60)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
if fm!=0{goto D
}
ao=b
ay=bd
goto g
j:if R&16!=0{goto E
}
aj=Fn11462(m,(t+28)&-8)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
*_i32(a,uint32(aj)+16)=t
*_i64(a,uint32(aj)+8)=0
*_i64(a,uint32(aj))=94489280513
c4=aj+20
if t!=0{goto F
}
G:eA=0
*_u8(a,uint32(t+c4))=uint8(eA)
ag=i
ak=j
al=k
am=l
c=aj
b=d
bd=ap
c6=1
H:switch R&15{case 0:goto I
case 1:goto J
case 2:goto K
case 3:goto L
case 4:goto M
case 5:goto N
case 6:goto O
case 7:goto P
default:}
bg=0
Fn10898(m,bg,2,8922432,bg)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
f=bg
b:dd= *_i32(a,uint32(c)+4)
if dd&64!=0{goto m
}
e5= *_i32(a,uint32(c))
de=e5-1
*_i32(a,uint32(c))=de
if de!=0{goto m
}
if dd&128!=0{goto Q
}
Fn11415(m,c)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
m:if f!=0{goto l
}
r=ag
D=ak
E=al
F=am
s=b
goto c
n: *_i64(a,uint32(e)+8)=0
c5= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=c5& -513
ag=i
ak=j
al=k
am=l
c=e
b=d
bd=ap
c6=base.B2i32(c5&64==0)
goto H
E:if uint32(t)<4{r=i
D=j
E=k
F=l
s=d
goto c
}
if R&128!=0{goto R
}
if R&96==0{goto S
}
K= *_i32(a,uint32(Q))
e=Fn11462(m,(K+28)&-8)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
*_i32(a,uint32(e)+16)=K
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
bq=4
aA=t-bq
aq=Q+bq
if R&64!=0{goto T
}
if R&32!=0{goto U
}
ev=0
*_u8(a,uint32(e+K)+20)=uint8(ev)
o:c1=0
Fn10898(m,c1,2,8881838,c1)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
c2= *_i32(a,uint32(e)+4)
if c2&64!=0{r=i
D=j
E=k
F=l
s=d
goto c
}
ex= *_i32(a,uint32(e))
c3=ex-1
*_i32(a,uint32(e))=c3
if c3!=0{r=i
D=j
E=k
F=l
s=d
goto c
}
if c2&128!=0{goto V
}
Fn11415(m,e)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
r=i
D=j
E=k
F=l
s=d
goto c
R:bo=0
Fn10898(m,bo,2,8750071,bo)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
r=i
D=j
E=k
F=l
s=d
goto c
S:bp=0
Fn10898(m,bp,2,8919753,bp)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
r=i
D=j
E=k
F=l
s=d
goto c
T:H=e+20
I=0
aB=int32(*_u8(a,uint32(aq)))
switch int32(uint32(aB)>>5){case 0:goto W
case 1:goto X
default:C=I
}
d:cX=C
Y:cY=0
*_u8(a,uint32(K+H))=uint8(cY)
if cX==cY{goto o
}
goto n
X:cb=K+H
aS=aq+aA
g=H
N=Q+5
p=aB&31
Z:if 32<=uint32(p){goto aa
}
cF=p+1
if uint32(cb)<uint32(g+cF){C=I
goto d
}
if uint32(aS)<uint32(cF+N){C=I
goto d
}
eh=int32(*_u8(a,uint32(N)))
*_u8(a,uint32(g))=uint8(eh)
cG=1
a1=g+cG
a2=N+cG
if p==0{aw=a1
ax=a2
bc=N
goto p
}
a3=p&7
if a3==0{goto ab
}
a4=a1
a5=a2
cH=a3
ac:ei=int32(*_u8(a,uint32(a5)))
*_u8(a,uint32(a4))=uint8(ei)
a6=1
cI=a4+a6
a7=a5+a6
cJ=cH-a6
if cJ!=0{a4=cI
a5=a7
cH=cJ
goto ac
}
a8=cI
a9=a7
cK=a7-1
cL=p& -8
ad:if uint32(p)<8{aw=a8
ax=a9
bc=cK
goto p
}
A=a8
B=a9
cM=cL
ae:ej=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(A))=uint8(ej)
cN=1
ek=int32(*_u8(a,uint32(B+cN)))
*_u8(a,uint32(A+cN))=uint8(ek)
cO=2
el=int32(*_u8(a,uint32(B+cO)))
*_u8(a,uint32(A+cO))=uint8(el)
cP=3
em=int32(*_u8(a,uint32(B+cP)))
*_u8(a,uint32(A+cP))=uint8(em)
cQ=4
en=int32(*_u8(a,uint32(B+cQ)))
*_u8(a,uint32(A+cQ))=uint8(en)
cR=5
eo=int32(*_u8(a,uint32(B+cR)))
*_u8(a,uint32(A+cR))=uint8(eo)
cS=6
ep=int32(*_u8(a,uint32(B+cS)))
*_u8(a,uint32(A+cS))=uint8(ep)
cT=7
eq=int32(*_u8(a,uint32(B+cT)))
*_u8(a,uint32(A+cT))=uint8(eq)
ba=8
cU=A+ba
bb=B+ba
cV=cM-ba
if cV!=0{A=cU
B=bb
cM=cV
goto ae
}
aw=cU
ax=bb
bc=bb-1
p:if uint32(aS)<=uint32(ax){cW=aw
goto af
}
er=int32(*_u8(a,uint32(ax)))
P=aw
ad=bc+2
ae=er
af=1
e:if af!=0{g=P
N=ad
p=ae
goto Z
}
cW=P
af:C=cW-H
goto d
W:br=K+H
aC=aq+aA
h=H
n=aB&31
J=Q+5
ag:if 32<=uint32(n){goto ah
}
bS=n+1
if uint32(br)<uint32(h+bS){C=I
goto d
}
if uint32(aC)<uint32(bS+J){C=I
goto d
}
dS=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(h))=uint8(dS)
bT=1
aH=h+bT
aI=J+bT
if n==0{at=aH
au=aI
aR=J
goto q
}
bU=n&7
if bU==0{goto ai
}
aJ=aH
aK=aI
bV=bU
aj:dT=int32(*_u8(a,uint32(aK)))
*_u8(a,uint32(aJ))=uint8(dT)
aL=1
bW=aJ+aL
aM=aK+aL
bX=bV-aL
if bX!=0{aJ=bW
aK=aM
bV=bX
goto aj
}
aN=bW
aO=aM
bY=n& -8
bZ=aM-1
ak:if uint32(n)<8{at=aN
au=aO
aR=bZ
goto q
}
w=aN
x=aO
b0=bY
al:dU=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(w))=uint8(dU)
b1=1
dV=int32(*_u8(a,uint32(x+b1)))
*_u8(a,uint32(w+b1))=uint8(dV)
b2=2
dW=int32(*_u8(a,uint32(x+b2)))
*_u8(a,uint32(w+b2))=uint8(dW)
b3=3
dX=int32(*_u8(a,uint32(x+b3)))
*_u8(a,uint32(w+b3))=uint8(dX)
b4=4
dY=int32(*_u8(a,uint32(x+b4)))
*_u8(a,uint32(w+b4))=uint8(dY)
b5=5
dZ=int32(*_u8(a,uint32(x+b5)))
*_u8(a,uint32(w+b5))=uint8(dZ)
b6=6
d0=int32(*_u8(a,uint32(x+b6)))
*_u8(a,uint32(w+b6))=uint8(d0)
b7=7
d1=int32(*_u8(a,uint32(x+b7)))
*_u8(a,uint32(w+b7))=uint8(d1)
aP=8
b8=w+aP
aQ=x+aP
b9=b0-aP
if b9!=0{w=b8
x=aQ
b0=b9
goto al
}
at=b8
au=aQ
aR=aQ-1
q:if uint32(aC)<=uint32(au){ca=at
goto am
}
d2=int32(*_u8(a,uint32(au)))
L=at
V=d2
W=aR+2
X=1
f:if X!=0{h=L
n=V
J=W
goto ag
}
ca=L
am:cX=ca-H
goto Y
ah:bs=int32(uint32(n)>>5)-1
if bs!=6{goto an
}
dF=int32(*_u8(a,uint32(J)))
o=dF+6
ah=J+1
ao:if uint32(br)<uint32(h+o+3){C=I
goto d
}
bt=n<<8&7936
bu=int32(*_u8(a,uint32(ah)))
bv=bt|bu
ar=h-bv
bw=ar-1
if uint32(bw)<uint32(H){C=I
goto d
}
bx=ah+1
if uint32(aC)<=uint32(bx){goto ap
}
dG=int32(*_u8(a,uint32(ah)+1))
S=dG
T=ah+2
U=1
aq:as=int32(*_u8(a,uint32(bw)))
*_u8(a,uint32(h))=uint8(as)
if bv==0{goto ar
}
dH=int32(*_u8(a,uint32(ar)))
*_u8(a,uint32(h)+1)=uint8(dH)
dI=int32(*_u8(a,uint32(ar)+1))
*_u8(a,uint32(h)+2)=uint8(dI)
by=h+3
if o==0{goto as
}
bz=o&7
if bz==0{goto at
}
bA=bt+bu
ai=h
bB=o
bC=bz
au:dJ=int32(*_u8(a,uint32(ai+(2-bA))))
*_u8(a,uint32(ai+3))=uint8(dJ)
aE=1
bD=ai+aE
bE=bB-aE
bF=bC-aE
if bF!=0{ai=bD
bB=bE
bC=bF
goto au
}
bG=bD-bA+2
aF=ai+4
bH=bE
av:if uint32(o)<8{goto aw
}
u=bG
v=aF
bI=bH
ax:dK=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(v))=uint8(dK)
bJ=1
dL=int32(*_u8(a,uint32(u+bJ)))
*_u8(a,uint32(v+bJ))=uint8(dL)
bK=2
dM=int32(*_u8(a,uint32(u+bK)))
*_u8(a,uint32(v+bK))=uint8(dM)
bL=3
dN=int32(*_u8(a,uint32(u+bL)))
*_u8(a,uint32(v+bL))=uint8(dN)
bM=4
dO=int32(*_u8(a,uint32(u+bM)))
*_u8(a,uint32(v+bM))=uint8(dO)
bN=5
dP=int32(*_u8(a,uint32(u+bN)))
*_u8(a,uint32(v+bN))=uint8(dP)
bO=6
dQ=int32(*_u8(a,uint32(u+bO)))
*_u8(a,uint32(v+bO))=uint8(dQ)
bP=7
dR=int32(*_u8(a,uint32(u+bP)))
*_u8(a,uint32(v+bP))=uint8(dR)
aG=8
bQ=v+aG
bR=bI-aG
if bR!=0{u=u+aG
v=bQ
bI=bR
goto ax
}
L=bQ
V=S
W=T
X=U
goto f
an:o=bs
ah=J
goto ao
ap:S=n
T=bx
U=0
goto aq
ar: *_u8(a,uint32(h)+2)=uint8(as)
*_u8(a,uint32(h)+1)=uint8(as)
aD=h+3
if o==0{L=aD
V=S
W=T
X=U
goto f
}
if o!=0{goto ay
}
az:L=aD+o
V=S
W=T
X=U
goto f
ay:base.MemoryFill(m,aD,as,o)
goto az
as:L=by
V=S
W=T
X=U
goto f
at:bG=ar+2
aF=by
bH=o
goto av
aw:L=aF
V=S
W=T
X=U
goto f
ai:aN=aH
aO=aI
bY=n
bZ=J
goto ak
aa:cc=p<<8&7936
cd=int32(uint32(p)>>5)-1
if cd==6{goto aA
}
Y=N
q=cd
aB:ci=Y+1
cj=int32(*_u8(a,uint32(Y)))
ck=g-cc-cj
if cj!=255{O=ck
Z=ci
goto r
}
if cc!=7936{O=ck
Z=ci
goto r
}
d3=int32(*_u8(a,uint32(Y)+2))
d4=int32(*_u8(a,uint32(Y)+1))
O=g-(d3|d4<<8)-8191
Z=Y+3
r:if uint32(cb)<uint32(g+q+3){C=I
goto d
}
cl=O-1
if uint32(cl)<uint32(H){C=I
goto d
}
if uint32(aS)<=uint32(Z){goto aC
}
cm=1
d5=int32(*_u8(a,uint32(Z)))
aa=d5
ab=cm
ac=Z+cm
aD:av=int32(*_u8(a,uint32(cl)))
*_u8(a,uint32(g))=uint8(av)
if g==O{goto aE
}
d6=int32(*_u8(a,uint32(O)))
*_u8(a,uint32(g)+1)=uint8(d6)
d7=int32(*_u8(a,uint32(O)+1))
*_u8(a,uint32(g)+2)=uint8(d7)
aV=g+3
if q==0{P=aV
ad=ac
ae=aa
af=ab
goto e
}
cn=O+2
co=q&7
if co==0{goto aF
}
aW=aV
aX=cn
cp=co
aG:d8=int32(*_u8(a,uint32(aX)))
*_u8(a,uint32(aW))=uint8(d8)
aY=1
cq=aW+aY
cr=aX+aY
cs=cp-aY
if cs!=0{aW=cq
aX=cr
cp=cs
goto aG
}
aZ=cq
ct=cr
cu=q& -8
aH:if uint32(q)<8{P=aZ
ad=ac
ae=aa
af=ab
goto e
}
y=aZ
z=ct
cv=cu
aI:d9=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(y))=uint8(d9)
cw=1
ea=int32(*_u8(a,uint32(z+cw)))
*_u8(a,uint32(y+cw))=uint8(ea)
cx=2
eb=int32(*_u8(a,uint32(z+cx)))
*_u8(a,uint32(y+cx))=uint8(eb)
cy=3
ec=int32(*_u8(a,uint32(z+cy)))
*_u8(a,uint32(y+cy))=uint8(ec)
cz=4
ed=int32(*_u8(a,uint32(z+cz)))
*_u8(a,uint32(y+cz))=uint8(ed)
cA=5
ee=int32(*_u8(a,uint32(z+cA)))
*_u8(a,uint32(y+cA))=uint8(ee)
cB=6
ef=int32(*_u8(a,uint32(z+cB)))
*_u8(a,uint32(y+cB))=uint8(ef)
cC=7
eg=int32(*_u8(a,uint32(z+cC)))
*_u8(a,uint32(y+cC))=uint8(eg)
a0=8
cD=y+a0
cE=cv-a0
if cE!=0{y=cD
z=z+a0
cv=cE
goto aI
}
P=cD
ad=ac
ae=aa
af=ab
goto e
aA:aT=N
ce=6
aJ:cf=aT+1
cg=int32(*_u8(a,uint32(aT)))
ch=ce+cg
if cg==255{aT=cf
ce=ch
goto aJ
}
Y=cf
q=ch
goto aB
aC:aa=p
ab=0
ac=Z
goto aD
aE: *_u8(a,uint32(g)+2)=uint8(av)
*_u8(a,uint32(g)+1)=uint8(av)
aU=g+3
if q==0{P=aU
ad=ac
ae=aa
af=ab
goto e
}
if q!=0{goto aK
}
aL:P=aU+q
ad=ac
ae=aa
af=ab
goto e
aK:base.MemoryFill(m,aU,av,q)
goto aL
aF:aZ=aV
ct=cn
cu=q
goto aH
ab:a8=a1
a9=a2
cK=a3
cL=p
goto ad
U: *_i32(a,uint32(d)+396)=K
cZ=e+20
es=Fn15024(m,cZ,d+396,aq,aA)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu= *_i32(a,uint32(d)+396)
*_i32(a,uint32(e)+16)=eu
c0=0
*_u8(a,uint32(K+cZ))=uint8(c0)
if es==c0{goto n
}
goto o
V:Fn38023(m,e)
a=m.M
r=i
D=j
E=k
F=l
s=d
goto c
F:base.MemoryCopy(m,c4,Q,t)
goto G
P:e1= *_i32(a,uint32(c)+16)
e2=Fn4886(m,b+40,c+20,e1)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
f=1
goto b
O:if bn==0{goto aM
}
eX= *_i32(a,uint32(bn)+104)
dc=eX
aN:eY= *_i32(a,uint32(c)+16)
ft= *_i64(a,uint32(dc)+8)
eZ=Fn3655(m,b+40,c+20,eY,base.I64_extend_i32_u(base.B2i32(ft==4)),512)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
f=1
goto b
N:eT= *_i32(a,uint32(c)+16)
eU=Fn3066(m,c+20,eT,b+40)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if eU==0{f=1
goto b
}
db=2
*_i32(a,uint32(b)+48)=db
bf=0
Fn10898(m,bf,db,8405270,bf)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
f=bf
goto b
M:da=c+20
*_i32(a,uint32(b)+392)=da
eI= *_i32(a,uint32(c)+16)
eJ=Fn9432(m)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
*_i32(a,uint32(b)+396)=eJ
eL=Fn9440(m,b+40,b+392,da+eI,b+396)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if eL!=0{goto aO
}
Fn13803(m,b+40)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
*_i32(a,uint32(b)+48)=2
eQ= *_i32(a,uint32(b)+396)
Fn9433(m,eQ)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
be=0
Fn10898(m,be,2,8883877,be)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
f=be
goto b
L:if t!=0{goto aP
}
c9=2
aQ: *_i32(a,uint32(b)+48)=c9
f=1
goto b
K:eD= *_i32(a,uint32(c)+16)
switch eD-3{case 0:goto aR
default:case 5:goto aS
case 6:goto aT
}
i:fu=Fn13787(m,c+20,0)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
*_i32(a,uint32(b)+48)=5
*_f64(a,uint32(b)+40)=fu
f=1
goto b
J:fp=Fn37979(m,c+20,0,10)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
*_i32(a,uint32(b)+48)=4
*_i64(a,uint32(b)+40)=fp
f=1
goto b
I: *_i32(a,uint32(b)+40)=c
if c6!=0{c7=1
eB= *_i32(a,uint32(c))
*_i32(a,uint32(c))=eB+c7
*_i32(a,uint32(b)+48)=262
f=c7
goto b
}
*_i32(a,uint32(b)+48)=6
f=1
goto b
aR:eE=int32(*_u16(a,uint32(c)+20))
eF=int32(*_u8(a,uint32(c+22)))
if eE^24910|(eF^78)!=0{goto i
}
*_i32(a,uint32(b)+48)=5
*_f64(a,uint32(b)+40)=math.Float64frombits(uint64(0x7ff8000000000000))
f=1
goto b
aT:fr= *_i64(a,uint32(c)+20)
fs=int64(*_u8(a,uint32(c+28)))
if fr^8388357179923384621|(fs^121)!=0{goto i
}
*_i32(a,uint32(b)+48)=5
*_f64(a,uint32(b)+40)=math.Float64frombits(uint64(0xfff0000000000000))
f=1
goto b
aS:fq= *_i64(a,uint32(c)+20)
if fq!=8751735898823355977{goto i
}
*_i32(a,uint32(b)+48)=5
*_f64(a,uint32(b)+40)=math.Float64frombits(uint64(0x7ff0000000000000))
f=1
goto b
aP:eH=int32(*_u8(a,uint32(c)+20))
if eH==49{goto aU
}
c8=2
aV:c9=c8
goto aQ
aU:c8=3
goto aV
aO:eN= *_i32(a,uint32(b)+396)
Fn9433(m,eN)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
f=1
goto b
aM:dc=0
goto aN
Q:Fn38023(m,c)
a=m.M
if f==0{r=ag
D=ak
E=al
F=am
s=b
goto c
}
goto l
u:dp=r
dq=D
dr=E
ds=F
dt=3
bi=s
bj=19
goto k
v:dg=df+72
goto w
x: *_i64(a,uint32(b)+16)=bk
dh=Fn13852(m,0,8442292,b+16)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
*_i32(a,uint32(b)+24)=dh
fd=int32(*_u8(a,uint32(dh)+4))
if fd&64!=0{goto aW
}
di=262
aX:dj=di
goto y
aW:di=6
goto aX
z:base.MemoryCopy(m,dk,dg,an)
goto A
B:Fn38023(m,G)
a=m.M
goto h
C:if dl!=0{goto aY
}
do=2
aZ:dp=ag
dq=ak
dr=al
ds=am
dt=do
bi=b
bj=bd
goto k
aY:do=0
goto aZ
}
func Fn5175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bO,bP,bQ,S,T,bR,bS,U,bT,V,W,bU,X,bV,Y,bW int32
var Z,bX,aa,bY,h,ab,bZ,b0,b1,b2,b3,ac,i,ad,b4,b5 int32
var b6,b7,b8,ae,af,b9,ag,ca,j,ah,cb,cc,cd,ce,cf,ai int32
var t,cg,aj,ak,al,ch,am,ci,an,cj,ao,ck,ap,cl,A,aq int32
var ar,as,cm,B,at,au,av,C,D,cn,aw,E,ax,ay,az,F int32
var aA,b,aB,co,cp,aC,cq,aD,aE,G,cr,aF,aG,aH,cs,ct int32
var aI,aJ,cu,cv,aK,aL,cw,aM,aN,aO,cx,aP,aQ,cy,cz,aR int32
var aS,cA,aT,cB,cC,k,aU,aV,cD,aW,cE,d,l,cF,cG,cH int32
var c,cI,cJ,cK,cL,aX,aY,H,aZ,cM,I,cN,cO,cP,cQ,cR int32
var cS,f,a0,cT,cU,a1,cV,a2,cW,a3,a4,u,cX,a5,J,K int32
var a6,L,a7,a8,a9,ba,bb,cY,bc,bd,N,g,n,cZ,be,c0 int32
var c1,c2,c3,c4,bf,c5,bg,o,bh,c6,c7,c8,c9,da,bi,bj int32
var O,bk,bl,bm,P,v,p,db,bn,dc,dd,de,df,dg,bo,bp int32
var dh,Q,bq,br,bs,bt,w,bu,R,bv,bw,bx,by,di,bz,dj int32
var q,bA,dk,dl,dm,dn,do,bB,r,bC,dp,dq,dr,ds,dt,bD int32
var bE,du,bF,dv,s,bG,dw,dx,dy,dz,dA,bH,x,dB,bI,bJ int32
var bK,dC,bL,dD,bM,dE,bN,dF,dG int32
var e,y,dH,z,dI,dJ,dK int64
_=cP
bO=m.G0
bP=m.G4
if bO-bP<65536{goto B
}
bQ=m.G0
m.G0=bQ-32
S=0
*_i32(a,uint32(l0)+36)=S
*_i32(a,uint32(l0)+72)=S
T= *_i32(a,uint32(l0)+68)
bR= *_i32(a,uint32(l1)+320)
if uint32(T)<=uint32(bR){goto c
}
bS= *_i32(a,uint32(l0)+12)
if bS!=0{goto C
}
D:A= *_i32(a,uint32(l0)+76)
if A!=0{goto E
}
F:B= *_i32(a,uint32(l0)+124)
if B==0{goto f
}
at= *_i32(a,uint32(l1)+316)
au=B-at
*_i32(a,uint32(l0)+124)=au
av= *_i32(a,uint32(l0)+116)
if av==0{goto f
}
if B!=at{goto G
}
C=0
H:D=C
I:Fn5182(m,D,l1,l2,l3)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
aw=D+16
if uint32(aw)<uint32(C+av<<4){D=aw
goto I
}
f:E= *_i32(a,uint32(l0)+68)
if E!=0{goto J
}
F=0
K:aA= *_i32(a,uint32(l0)+64)
if aA!=0{goto L
}
M:L= *_i32(a,uint32(l0)+28)
if L==0{goto g
}
a7= *_i32(a,uint32(l1)+316)
a8=L-a7
*_i32(a,uint32(l0)+28)=a8
a9= *_i32(a,uint32(l0)+4)
ba=31
bb=a9<<18>>(uint(ba)%32)& -20
cY= *_i32(a,uint32(l0)+20)
bc=20
bd=cY*bc+a9<<17>>(uint(ba)%32)&bc
if bd<=bb{goto g
}
if L!=a7{goto N
}
N=0
O:g=N+bb
P:n= *_i32(a,uint32(g))
cZ= *_i32(a,uint32(l1)+320)
if uint32(cZ)<uint32(n){goto Q
}
R:Fn5186(m,g+4,l1,l2,l3)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
bg=g+16
o= *_i32(a,uint32(bg))
if o!=0{goto S
}
T:bj=g+20
if uint32(bj)<uint32(N+bd){g=bj
goto P
}
g:O= *_i32(a,uint32(l0)+80)
if O==0{goto h
}
bk= *_i32(a,uint32(l1)+316)
bl=O-bk
*_i32(a,uint32(l0)+80)=bl
bm= *_i32(a,uint32(l0)+60)
if bm<=0{goto h
}
if O!=bk{goto U
}
P=0
V:v=P
W:p= *_i32(a,uint32(v))
db= *_i32(a,uint32(l1)+320)
if uint32(db)<uint32(p){goto X
}
Y:bp=v+4
if uint32(bp)<uint32(P+bm<<2){v=bp
goto W
}
h:dh= *_i32(a,uint32(l0)+120)
if dh!=0{goto Z
}
aa:q= *_i32(a,uint32(l0)+8)
if q!=0{goto ab
}
ac:r= *_i32(a,uint32(l0)+104)
if r!=0{goto ad
}
ae:bE= *_i32(a,uint32(l0)+96)
if bE!=0{goto af
}
ag:bF= *_i32(a,uint32(l0)+12)
if bF!=0{goto ah
}
ai:s= *_i32(a,uint32(l0)+40)
if s!=0{goto aj
}
ak:x= *_i32(a,uint32(l0)+32)
if x==0{goto i
}
dB= *_i32(a,uint32(l1)+320)
if uint32(x)<=uint32(dB){goto i
}
bI= *_i32(a,uint32(l1)+316)
bJ=x-bI
*_i32(a,uint32(l0)+32)=bJ
if x!=bI{goto al
}
bK=0
am:Fn5173(m,bK,l1,l2,l3,3887)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
i:bL= *_i32(a,uint32(l0)+100)
if bL!=0{goto an
}
ao:bM= *_i32(a,uint32(l0)+16)
if bM!=0{goto ap
}
aq:bN= *_i32(a,uint32(l0)+52)
if bN==0{goto c
}
dF= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+52)=bN-dF
c:dG=m.G0
m.G0=dG+32
return
B:base.Wasm_trap_unreachable()
for{}
C:U=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(T),int64(61)))
a=m.M
if U==0{goto ar
}
bT= *_i32(a,uint32(U))
V=bT
as:if V!=0{goto at
}
ap= *_i32(a,uint32(l0)+68)
Fn5226(m,ap,ap)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto D
ar:V=0
goto as
at: *_i32(a,uint32(l0)+84)= -1
W= *_i32(a,uint32(l0)+76)
if W!=0{goto au
}
av:X= *_i32(a,uint32(l0)+124)
if X!=0{goto aw
}
ax:Y= *_i32(a,uint32(l0)+68)
if Y!=0{goto ay
}
az:Z= *_i32(a,uint32(l0)+28)
if Z!=0{goto aA
}
aB:aa= *_i32(a,uint32(l0)+80)
if aa!=0{goto aC
}
aD:h= *_i32(a,uint32(l0)+8)
if h!=0{goto aE
}
aF:i= *_i32(a,uint32(l0)+104)
if i!=0{goto aG
}
aH:af= *_i32(a,uint32(l0)+96)
if af!=0{goto aI
}
aJ:ag= *_i32(a,uint32(l0)+12)
if ag!=0{goto aK
}
aL:j= *_i32(a,uint32(l0)+40)
if j!=0{goto aM
}
aN:t= *_i32(a,uint32(l0)+32)
if t==0{goto j
}
cg= *_i32(a,uint32(l1)+320)
if uint32(t)<=uint32(cg){goto j
}
aj= *_i32(a,uint32(l1)+316)
ak=t-aj
*_i32(a,uint32(l0)+32)=ak
if t!=aj{goto aO
}
al=0
aP:Fn5173(m,al,l1,l2,l3,3887)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
j:am= *_i32(a,uint32(l0)+100)
if am!=0{goto aQ
}
aR:an= *_i32(a,uint32(l0)+16)
if an!=0{goto aS
}
aT:ao= *_i32(a,uint32(l0)+52)
if ao==0{goto c
}
ck= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+52)=ao-ck
goto c
au:bU= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+76)=W-bU
goto av
aw:bV= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+124)=X-bV
goto ax
ay:bW= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+68)=Y-bW
goto az
aA:bX= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+28)=Z-bX
goto aB
aC:bY= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+80)=aa-bY
goto aD
aE:ab= *(*int32)(unsafe.Add(a,_consts[5]))
bZ= *_i32(a,uint32(ab)+152)
if uint32(h)<uint32(bZ){goto k
}
b0= *_i32(a,uint32(ab)+156)
if uint32(b0)<=uint32(h){goto k
}
b1=Fn5171(m,h,l2)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
ac=b1
aU: *_i32(a,uint32(l0)+8)=ac
goto aF
k:b3= *_i32(a,uint32(l1)+316)
ac=h-b3
goto aU
a:return
aG:ad= *(*int32)(unsafe.Add(a,_consts[5]))
b4= *_i32(a,uint32(ad)+152)
if uint32(i)<uint32(b4){goto l
}
b5= *_i32(a,uint32(ad)+156)
if uint32(b5)<=uint32(i){goto l
}
b6=Fn5171(m,i,l2)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
ae=b6
aV: *_i32(a,uint32(l0)+104)=ae
goto aH
l:b8= *_i32(a,uint32(l1)+316)
ae=i-b8
goto aV
aI:b9= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+96)=af-b9
goto aJ
aK:ca= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+12)=ag-ca
goto aL
aM:ah= *(*int32)(unsafe.Add(a,_consts[5]))
cb= *_i32(a,uint32(ah)+152)
if uint32(j)<uint32(cb){goto m
}
cc= *_i32(a,uint32(ah)+156)
if uint32(cc)<=uint32(j){goto m
}
cd=Fn5171(m,j,l2)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
ai=cd
aW: *_i32(a,uint32(l0)+40)=ai
goto aN
m:cf= *_i32(a,uint32(l1)+316)
ai=j-cf
goto aW
aO:al=l3+ak
goto aP
aQ:ci= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+100)=am-ci
goto aR
aS:cj= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+16)=an-cj
goto aT
E:aq= *_i32(a,uint32(l1)+316)
ar=A-aq
*_i32(a,uint32(l0)+76)=ar
if A!=aq{goto aX
}
as=0
aY:Fn5173(m,as,l1,l2,l3,3889)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto F
aX:as=l3+ar
goto aY
G:C=l3+au
goto H
J:ax= *_i32(a,uint32(l1)+316)
ay=E-ax
*_i32(a,uint32(l0)+68)=ay
if E!=ax{goto aZ
}
az=0
a0:F=az
goto K
aZ:az=l3+ay
goto a0
L:b=F
a1:aB=b+24
co=int32(*_u8(a,uint32(aB)))
if co!=137{goto d
}
cp=int32(*_u8(a,uint32(b-4)))
if cp!=210{goto d
}
aC= *_i32(a,uint32(b+4))
if aC!=0{goto a2
}
aD=0
a3:aE=aD+l3
G= *_i32(a,uint32(aE))
cr= *_i32(a,uint32(l1)+320)
if uint32(G)<=uint32(cr){goto d
}
aF= *_i32(a,uint32(l1)+316)
aG=G-aF
*_i32(a,uint32(aE))=aG
if G!=aF{goto a4
}
aH=0
a5:Fn5173(m,aH,l1,l2,l3,3887)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
d:ct=int32(*_u8(a,uint32(b+25)))
if ct!=1{goto n
}
aI=b+4
aJ= *_i32(a,uint32(aI))
if aJ==0{goto n
}
cu= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(aI))=aJ-cu
n:cv=int32(*_u8(a,uint32(b+26)))
if cv!=1{goto o
}
aK=b+8
aL= *_i32(a,uint32(aK))
if aL==0{goto o
}
cw= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(aK))=aL-cw
o:aM=int32(*_u8(a,uint32(aB)))
switch aM-125{case 0,26,27,44,73,78,83:goto p
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,28,29,30,31,32,33,34,35,36,38,39,40,41,42,43,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,74,75,76,77,79,80,81,82,84,85,86:goto b
case 37:goto q
case 87:goto a6
default:}
switch aM-42{case 0:goto q
case 1,2,4,5,35:goto p
default:case 65:goto a7
}
b:cC=m.G0
k=cC-16
m.G0=k
aU= *(*int32)(unsafe.Add(a,_consts[6]))
if aU!=0{goto a8
}
aV=Fn38022(m,56)
a=m.M
*(*int32)(unsafe.Add(a,_consts[6]))=aV
cD=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if cD!=0{goto a9
}
aW=0
ba:Fn13253(m,aV,aW,0,1)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[6]))
l= *_i32(a,uint32(d)+28)
cF=int32(*_u8(a,uint32(d)+4))
if cF&128!=0{goto bb
}
if l==8{goto bc
}
cK=Fn11462(m,l*40)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aX=cK
bd:aY=0-l<<1
*_i32(a,uint32(d)+12)=aY
*_i32(a,uint32(d)+8)=16
H=l<<3
aZ=aX+H
*_i32(a,uint32(d)+16)=aZ
if H!=0{goto be
}
r: *_i32(a,uint32(k)+8)=4
cM=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if cM==0{goto s
}
I=0
y=0
bf:cN= *(*int32)(unsafe.Add(a,_consts[8]))
*_i64(a,uint32(k))=y
cO= *(*int32)(unsafe.Add(a,_consts[6]))
dH=int64(*_u32(a,uint32(I+cN)))
cP=Fn13297(m,cO,dH,k)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
if cR==0{goto s
}
if uint64(y)<3484{I=I+4
y=y+1
goto bf
}
s:cS= *(*int32)(unsafe.Add(a,_consts[6]))
f=cS
bg:z=int64(*_u32(a,uint32(b)))
a0=0
cT=int32(*_u8(a,uint32(f)+8))
if cT&4!=0{goto bh
}
a2= *_i32(a,uint32(f)+16)
cW= *_i32(a,uint32(f)+12)
a3= *_i32(a,uint32(a2+(cW|base.I32_wrap_i64(z))<<2))
if a3== -1{J=a0
goto e
}
a4=a3
bi:u=a4+a2
dJ= *_i64(a,uint32(u)+16)
if dJ!=z{goto t
}
cX= *_i32(a,uint32(u)+24)
if cX!=0{goto t
}
K=u
u:dK= *_i64(a,uint32(K))
*_u32(a,uint32(b))=uint32(dK)
m.G0=k+16
a6=b+28
if uint32(a6)<uint32(F+aA*28){b=a6
goto a1
}
goto M
a2:cq= *_i32(a,uint32(l1)+316)
aD=aC-cq
goto a3
a4:aH=l3+aG
goto a5
a6:aT=b+16
cB= *_i32(a,uint32(aT))
*_i32(a,uint32(aT))=cB|2
goto b
a7:cz=int32(*_u8(a,uint32(b+16)))
if cz&1!=0{goto b
}
aR=b+8
aS= *_i32(a,uint32(aR))
if aS==0{goto b
}
cA= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(aR))=aS-cA
goto b
p:aP=b+8
aQ= *_i32(a,uint32(aP))
if aQ==0{goto b
}
cy= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(aP))=aQ-cy
goto b
q:aN=b+4
aO= *_i32(a,uint32(aN))
if aO==0{goto b
}
cx= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(aN))=aO-cx
goto b
a8:f=aU
goto bg
a9:aW=3485
goto ba
bb:cG=Fn11413(m,l*40)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
aX=cG
goto bd
bc:c=Fn11450(m)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
*_i32(a,uint32(d)+12)= -16
cJ=16
*_u8(a,uint32(d)+8)=uint8(cJ)
e= -1
*_i64(a,uint32(c))=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+48)=e
*_i64(a,uint32(c)+56)=e
*_i32(a,uint32(d)+16)=c- -64
goto r
be:base.MemoryFill(m,aZ+aY<<2,int32(255),H)
goto r
e:K=J
goto u
bh:dI=int64(*_u32(a,uint32(f)+20))
if uint64(z)<uint64(dI){goto bj
}
bk:K=0
goto u
bj:cU= *_i32(a,uint32(f)+16)
a1=cU+base.I32_wrap_i64(z)<<4
cV=int32(*_u8(a,uint32(a1)+8))
if cV!=0{J=a1
goto e
}
goto bk
bl:J=a0
goto e
t:a5= *_i32(a,uint32(u)+12)
if a5!= -1{a4=a5
goto bi
}
goto bl
N:N=l3+a8
goto O
Q:be= *(*int32)(unsafe.Add(a,_consts[5]))
c0= *_i32(a,uint32(be)+152)
if uint32(n)<uint32(c0){goto v
}
c1= *_i32(a,uint32(be)+156)
if uint32(c1)<=uint32(n){goto v
}
c2=Fn5171(m,n,l2)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
bf=c2
bm: *_i32(a,uint32(g))=bf
goto R
v:c4= *_i32(a,uint32(l1)+316)
bf=n-c4
goto bm
S:bh= *(*int32)(unsafe.Add(a,_consts[5]))
c6= *_i32(a,uint32(bh)+152)
if uint32(o)<uint32(c6){goto w
}
c7= *_i32(a,uint32(bh)+156)
if uint32(c7)<=uint32(o){goto w
}
c8=Fn5171(m,o,l2)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
bi=c8
bn: *_i32(a,uint32(bg))=bi
goto T
w:da= *_i32(a,uint32(l1)+316)
bi=o-da
goto bn
U:P=l3+bl
goto V
X:bn= *(*int32)(unsafe.Add(a,_consts[5]))
dc= *_i32(a,uint32(bn)+152)
if uint32(p)<uint32(dc){goto x
}
dd= *_i32(a,uint32(bn)+156)
if uint32(dd)<=uint32(p){goto x
}
de=Fn5171(m,p,l2)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
bo=de
bo: *_i32(a,uint32(v))=bo
goto Y
x:dg= *_i32(a,uint32(l1)+316)
bo=p-dg
goto bo
Z:Q= *_i32(a,uint32(l0)+128)
if Q!=0{goto bp
}
bt=0
bq:w=bt
bu=0
br:R= *_i32(a,uint32(w))
if R!=0{goto bs
}
by=0
bt:Fn5175(m,by,l1,l2,l3)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
bz=bu+1
dj= *_i32(a,uint32(l0)+120)
if uint32(bz)<uint32(dj){w=w+4
bu=bz
goto br
}
goto aa
bp:bq= *_i32(a,uint32(l1)+316)
br=Q-bq
*_i32(a,uint32(l0)+128)=br
if bq!=Q{goto bu
}
bs=0
bv:bt=bs
goto bq
bu:bs=l3+br
goto bv
bs:bv= *_i32(a,uint32(l1)+316)
bw=R-bv
*_i32(a,uint32(w))=bw
if R!=bv{goto bw
}
bx=0
bx:by=bx
goto bt
bw:bx=l3+bw
goto bx
ab:bA= *(*int32)(unsafe.Add(a,_consts[5]))
dk= *_i32(a,uint32(bA)+152)
if uint32(q)<uint32(dk){goto y
}
dl= *_i32(a,uint32(bA)+156)
if uint32(dl)<=uint32(q){goto y
}
dm=Fn5171(m,q,l2)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
bB=dm
by: *_i32(a,uint32(l0)+8)=bB
goto ac
y:do= *_i32(a,uint32(l1)+316)
bB=q-do
goto by
ad:bC= *(*int32)(unsafe.Add(a,_consts[5]))
dp= *_i32(a,uint32(bC)+152)
if uint32(r)<uint32(dp){goto z
}
dq= *_i32(a,uint32(bC)+156)
if uint32(dq)<=uint32(r){goto z
}
dr=Fn5171(m,r,l2)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
bD=dr
bz: *_i32(a,uint32(l0)+104)=bD
goto ae
z:dt= *_i32(a,uint32(l1)+316)
bD=r-dt
goto bz
af:du= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+96)=bE-du
goto ag
ah:dv= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+12)=bF-dv
goto ai
aj:bG= *(*int32)(unsafe.Add(a,_consts[5]))
dw= *_i32(a,uint32(bG)+152)
if uint32(s)<uint32(dw){goto A
}
dx= *_i32(a,uint32(bG)+156)
if uint32(dx)<=uint32(s){goto A
}
dy=Fn5171(m,s,l2)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
bH=dy
bA: *_i32(a,uint32(l0)+40)=bH
goto ak
A:dA= *_i32(a,uint32(l1)+316)
bH=s-dA
goto bA
al:bK=l3+bJ
goto am
an:dD= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+100)=bL-dD
goto ao
ap:dE= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0)+16)=bM-dE
goto aq
}
func Fn5182(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,b,l,d,n,o,p,q,r,c,s,e,f,g,t,h int32
var u,v,i,w,j,x int32
k=int32(*_u8(a,uint32(l0)+8))
switch k-6{case 0:goto d
case 1:goto e
default:case 5:goto f
case 6:goto g
}
a:return
g:j= *_i32(a,uint32(l0))
if j==0{goto a
}
x= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0))=j-x
goto a
f:h= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l1)+320)
if uint32(h)<=uint32(u){goto a
}
v= *_i32(a,uint32(l1)+316)
i=h-v
*_i32(a,uint32(l0))=i
Fn5187(m,l3+i+8,l1,l2,l3)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
return
e:c= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l1)+320)
if uint32(c)<=uint32(s){goto a
}
e= *_i32(a,uint32(l1)+316)
f=c-e
*_i32(a,uint32(l0))=f
if e!=c{goto h
}
g=0
i:Fn5173(m,g,l1,l2,l3,3889)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
return
d:b= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l1)+320)
if uint32(b)<=uint32(l){goto a
}
d= *(*int32)(unsafe.Add(a,_consts[5]))
n= *_i32(a,uint32(d)+152)
if uint32(b)<uint32(n){goto c
}
o= *_i32(a,uint32(d)+156)
if uint32(o)<=uint32(b){goto c
}
p=Fn5171(m,b,l2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
*_i32(a,uint32(l0))=p
return
c:r= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(l0))=b-r
return
b:return
h:g=l3+f
goto i
}
func Fn5187(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var O,P,Q,p,b,e,q,f,k,r,g,R,s,t,u,S int32
var T,h,v,w,x,U,l,V,W,X,c,y,Y,Z,aa,ab int32
var ac,z,d,A,ad,ae,af,ag,ah,B,n,ai,C,D,o,E int32
var F,G,i,H,j,aj,I,J,K,ak,L,N,al,am int32
O=m.G0
P=m.G4
if O-P<65536{goto i
}
Q=m.G0
m.G0=Q-32
p=int32(*_u16(a,uint32(l0)))
if p&65534==64{goto j
}
b=l0
e=p
k:if e&128!=0{goto l
}
w=e&65535
if w!=3{goto m
}
*_i32(a,uint32(b)+20)=0
W=int32(*_u16(a,uint32(b)+2))
X=W|2
*_u16(a,uint32(b)+2)=uint16(X)
c= *_i32(a,uint32(b)+8)
if c!=0{goto n
}
o:d= *_i32(a,uint32(b)+12)
if d!=0{goto p
}
q:n= *_i32(a,uint32(b)+16)
ai= *_i32(a,uint32(l1)+320)
if uint32(n)<=uint32(ai){goto b
}
C= *_i32(a,uint32(l1)+316)
D=n-C
*_i32(a,uint32(b)+16)=D
o=l3+D
if n!=C{goto r
}
E=0
s:F=int32(*_u16(a,uint32(o)))
if F&65534==64{N=o
goto d
}
b=E
e=F
goto k
i:base.Wasm_trap_unreachable()
for{}
c:am=m.G0
m.G0=am+32
return
d:Fn5182(m,N+8,l1,l2,l3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
j:N=l0
goto d
b:goto c
t:G=int32(uint32(e)>>8)&255
if G==0{goto b
}
i=b+8
H=G
u:j= *_i32(a,uint32(i))
if j==0{goto e
}
aj= *_i32(a,uint32(l1)+320)
if uint32(j)<=uint32(aj){goto e
}
I= *_i32(a,uint32(l1)+316)
J=j-I
*_i32(a,uint32(i))=J
if j!=I{goto v
}
K=0
w:Fn5187(m,K,l1,l2,l3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
e:L=H-1
if L!=0{i=i+4
H=L
goto u
}
goto b
l:q= *_i32(a,uint32(b)+8)
if q==0{goto b
}
f=b+12
k=q
r=0
x:g= *_i32(a,uint32(f))
if g==0{h=k
goto f
}
R= *_i32(a,uint32(l1)+320)
if uint32(g)<=uint32(R){h=k
goto f
}
s= *_i32(a,uint32(l1)+316)
t=g-s
*_i32(a,uint32(f))=t
if g!=s{goto y
}
u=0
z:Fn5187(m,u,l1,l2,l3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+8)
h=T
f:v=r+1
if uint32(v)<uint32(h){f=f+4
k=h
r=v
goto x
}
goto b
y:u=l3+t
goto z
a:return
m:if w!=66{goto t
}
x= *_i32(a,uint32(b)+8)
if x!=0{goto A
}
l=0
B:Fn5175(m,l+l3,l1,l2,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+8)=l
goto c
A:U= *_i32(a,uint32(l1)+316)
l=x-U
goto B
n:y= *(*int32)(unsafe.Add(a,_consts[5]))
Y= *_i32(a,uint32(y)+152)
if uint32(c)<uint32(Y){goto g
}
Z= *_i32(a,uint32(y)+156)
if uint32(Z)<=uint32(c){goto g
}
aa=Fn5171(m,c,l2)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
z=aa
C: *_i32(a,uint32(b)+8)=z
goto o
g:ac= *_i32(a,uint32(l1)+316)
z=c-ac
goto C
p:A= *(*int32)(unsafe.Add(a,_consts[5]))
ad= *_i32(a,uint32(A)+152)
if uint32(d)<uint32(ad){goto h
}
ae= *_i32(a,uint32(A)+156)
if uint32(ae)<=uint32(d){goto h
}
af=Fn5171(m,d,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
B=af
D: *_i32(a,uint32(b)+12)=B
goto q
h:ah= *_i32(a,uint32(l1)+316)
B=d-ah
goto D
r:E=o
goto s
v:K=l3+J
goto w
}
func Fn7950(m*base.Module,l0 int32,l1 int32){a:=m.M
var dH,B,dI,dJ,dK,dL,dM,dN,dO,dP,d,dQ,a6,dR,c,a7 int32
var J,n,bF,bG,bH,bI,bJ,bK,bL,P,dS,bM,dT,bN,dU,bO int32
var dV,bP,dW,bQ,dX,bR,dY,bS,bT,dZ,bU,aa,a8,Q,K,d0 int32
var d1,b,bV,R,e,i,L,f,g,h,C,D,E,bW,bX,bY int32
var bZ,b0,b1,ab,ac,W,X,a9,aU,b2,ba,b3,bb,b4,b5,d2 int32
var d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei int32
var ej,ek,el,b6,b7,bc,b8,b9,ca,bd,cb,cc,cd,be,ce,bf int32
var cf,cg,bg,bh,o,p,ad,bi,em,ch,en,bj,ae,eo,bk,ep int32
var aV,eq,af,ci,er,es,et,ag,eu,cj,ev,ck,ew,ah,cl,ex int32
var ey,ez,ai,eA,eB,eC,aj,eD,eE,eF,ak,eG,eH,eI,al,eJ int32
var eK,eL,aW,eM,eN,eO,eP,cm,eQ,q,bl,aX,eR,eS,eT,eU int32
var eV,eW,eX,eY,eZ,e0,e1,e2,cn,e3,co,cp,cq,cr,cs,ct int32
var cu,cv,cw,cx,cy,cz,cA,bm,bn,r,s,am,bo,e4,cB,e5 int32
var bp,an,e6,bq,e7,aY,e8,ao,cC,e9,fa,fb,ap,fc,cD,fd int32
var cE,fe,aq,cF,ff,fg,fh,ar,fi,fj,fk,as,fl,fm,fn,at int32
var fo,fp,fq,au,fr,fs,ft,aZ,fu,fv,fw,fx,cG,fy,t,br int32
var a0,fz,fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ,fK,cH,fL,u int32
var bs,cI,bt,cJ,bu,cK,bv,cL,bw,F,cM,cN,cO,cP,cQ,cR int32
var cS,cT,j,cU,cV,cW,cX,cY,bx,cZ,c0,c1,c2,c3,c4,c5 int32
var c6,c7,c8,by,k,l,av,bz,fM,fN,bA,aw,fO,bB,fP,a1 int32
var fQ,ax,c9,fR,fS,fT,ay,fU,da,fV,fW,az,db,fX,fY,fZ int32
var aA,f0,f1,f2,aB,f3,f4,f5,aC,f6,f7,f8,aD,f9,ga,gb int32
var a2,gc,gd,ge,gf,a3,gg,gh,gi,gj,gk,gl,dc,dd,de,bC int32
var df int32
var gm,gn,gp,gq,gr,gs,gt,gu,gv,gw,gx,gy,gz,gA,gB,G int64
var gC,gD,gE,gF,gG,gH,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,H int64
var aE,v,w,N,x,S,aF,Y,y,aG,aH,a4,z,T,aI,O int64
var A,I,aJ,aK,aL,aM,Z,aN,aO,aP,dg,U,dh,V,di,aQ int64
var dj,aR,dk,dl,aS,gR,bD,a5,dm,dn,do,dp,dq,dr,ds,gS int64
var bE,dt,du,aT,gT,dv,dw,gU,dx,dy,dz,gV,dA,dB,dC,gW int64
var gX,dD,dE,gY,dF,dG,gZ,g0 int64
_=gi
dH=m.G0
B=dH-16
m.G0=B
dI= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(B)+4)=B+8
*_i32(a,uint32(B))=B+12
dJ=Fn11538(m,dI,8635180,B)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ== -1{goto e
}
dN= *_i32(a,uint32(B)+8)
if dN!=32{goto f
}
d=Fn11440(m)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
*_i32(a,uint32(d)+16)=32
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
a6= *_i32(a,uint32(B)+12)
dR=m.G0
c=dR-256
m.G0=c
a7= -1
J=0
n=J
bF=J
bG=J
bH=J
bI=J
bJ=J
bK=J
bL=J
g:P=int32(*_u8(a,uint32(a6+n)))
dS=int32(*_u8(a,uint32(n)+uint32(_consts[9])))
bM=bF|(P^dS)
dT=int32(*_u8(a,uint32(n)+uint32(_consts[10])))
bN=bL|(P^dT)
dU=int32(*_u8(a,uint32(n)+uint32(_consts[11])))
bO=bK|(P^dU)
dV=int32(*_u8(a,uint32(n)+uint32(_consts[12])))
bP=bJ|(P^dV)
dW=int32(*_u8(a,uint32(n)+uint32(_consts[13])))
bQ=bI|(P^dW)
dX=int32(*_u8(a,uint32(n+26720112- -64)))
bR=bH|(P^dX)
dY=int32(*_u8(a,uint32(n)+uint32(_consts[14])))
bS=bG|(P^dY)
bT=n+1
if bT!=31{n=bT
bF=bM
bG=bS
bH=bR
bI=bQ
bJ=bP
bK=bO
bL=bN
goto g
}
dZ=int32(*_u8(a,uint32(a6+31)))
bU=127
aa=dZ&bU
a8=aa^bU
Q=255
K=1
if int32(uint32((bN|a8)&Q-K|((a8|bO)&Q-K|((a8|bP)&Q-K|((bQ|(aa^122))&Q-K|((bR|(aa^5))&Q-K|((aa|bS)&Q-K|((aa|bM)&Q-K)))))))>>8)&K!=0{a3=a7
goto b
}
d0=Fn36973(m,c+96,a6)
a=m.M
if d0!=0{a3=a7
goto b
}
d1=m.G0
b=d1-2048
m.G0=b
bV=b+640
R=c+96
Fn36975(m,bV,R)
a=m.M
gm= *_i64(a,uint32(R)+32)
*_i64(a,uint32(b)+352)=gm
gn= *_i64(a,uint32(R)+24)
*_i64(a,uint32(b)+344)=gn
gp= *_i64(a,uint32(R)+16)
*_i64(a,uint32(b)+336)=gp
gq= *_i64(a,uint32(R)+8)
*_i64(a,uint32(b)+328)=gq
gr= *_i64(a,uint32(R))
*_i64(a,uint32(b)+320)=gr
gs= *_i64(a,uint32(c+136))
*_i64(a,uint32(b)+360)=gs
gt= *_i64(a,uint32(c+144))
*_i64(a,uint32(b)+368)=gt
gu= *_i64(a,uint32(c+152))
*_i64(a,uint32(b)+376)=gu
gv= *_i64(a,uint32(R- -64))
*_i64(a,uint32(b)+384)=gv
gw= *_i64(a,uint32(c+168))
*_i64(a,uint32(b)+392)=gw
gx= *_i64(a,uint32(c+208))
*_i64(a,uint32(b)+432)=gx
dd=200
gy= *_i64(a,uint32(c+dd))
*_i64(a,uint32(b)+424)=gy
gz= *_i64(a,uint32(c+192))
*_i64(a,uint32(b)+416)=gz
gA= *_i64(a,uint32(c+184))
*_i64(a,uint32(b)+408)=gA
gB= *_i64(a,uint32(c+176))
*_i64(a,uint32(b)+400)=gB
e=b+480
i=b+320
Fn36978(m,e,i)
a=m.M
L=b+160
f=b+600
Fn36970(m,L,e,f)
a=m.M
g=b+520
h=b+560
Fn36970(m,b+dd,g,h)
a=m.M
Fn36970(m,b+240,h,f)
a=m.M
Fn36970(m,b+280,e,g)
a=m.M
Fn36971(m,e,L,bV)
a=m.M
Fn36970(m,i,e,f)
a=m.M
C=b+360
Fn36970(m,C,g,h)
a=m.M
D=b+400
Fn36970(m,D,h,f)
a=m.M
E=b+440
Fn36970(m,E,e,g)
a=m.M
bW=b+800
Fn36975(m,bW,i)
a=m.M
Fn36971(m,e,L,bW)
a=m.M
Fn36970(m,i,e,f)
a=m.M
Fn36970(m,C,g,h)
a=m.M
Fn36970(m,D,h,f)
a=m.M
Fn36970(m,E,e,g)
a=m.M
bX=b+960
Fn36975(m,bX,i)
a=m.M
Fn36971(m,e,L,bX)
a=m.M
Fn36970(m,i,e,f)
a=m.M
Fn36970(m,C,g,h)
a=m.M
Fn36970(m,D,h,f)
a=m.M
Fn36970(m,E,e,g)
a=m.M
bY=b+1120
Fn36975(m,bY,i)
a=m.M
Fn36971(m,e,L,bY)
a=m.M
Fn36970(m,i,e,f)
a=m.M
Fn36970(m,C,g,h)
a=m.M
Fn36970(m,D,h,f)
a=m.M
Fn36970(m,E,e,g)
a=m.M
bZ=b+1280
Fn36975(m,bZ,i)
a=m.M
Fn36971(m,e,L,bZ)
a=m.M
Fn36970(m,i,e,f)
a=m.M
Fn36970(m,C,g,h)
a=m.M
Fn36970(m,D,h,f)
a=m.M
Fn36970(m,E,e,g)
a=m.M
b0=b+1440
Fn36975(m,b0,i)
a=m.M
Fn36971(m,e,L,b0)
a=m.M
Fn36970(m,i,e,f)
a=m.M
Fn36970(m,C,g,h)
a=m.M
Fn36970(m,D,h,f)
a=m.M
Fn36970(m,E,e,g)
a=m.M
b1=b+1600
Fn36975(m,b1,i)
a=m.M
Fn36971(m,e,L,b1)
a=m.M
Fn36970(m,i,e,f)
a=m.M
Fn36970(m,C,g,h)
a=m.M
Fn36970(m,D,h,f)
a=m.M
Fn36970(m,E,e,g)
a=m.M
Fn36975(m,b+1760,i)
a=m.M
G=0
*_i64(a,uint32(b)+32)=G
*_i64(a,uint32(b)+24)=G
*_i64(a,uint32(b)+16)=G
*_i64(a,uint32(b)+8)=G
*_i64(a,uint32(b))=G
*_i64(a,uint32(b)+44)=G
*_i32(a,uint32(b)+40)=1
*_i64(a,uint32(b)+52)=G
*_i64(a,uint32(b)+60)=G
*_i64(a,uint32(b)+68)=G
*_i64(a,uint32(b)+76)=4294967296
base.MemoryFill(m,b+84,int32(0),int32(76))
ab=b+2008
ac=b+1968
W=b+80
X=b+40
a9=252
h:gC= *_i64(a,uint32(X))
*_i64(a,uint32(ac))=gC
gD= *_i64(a,uint32(X)+8)
*_i64(a,uint32(ac)+8)=gD
gE= *_i64(a,uint32(X)+16)
*_i64(a,uint32(ac)+16)=gE
gF= *_i64(a,uint32(X)+24)
*_i64(a,uint32(ac)+24)=gF
gG= *_i64(a,uint32(X)+32)
*_i64(a,uint32(ac)+32)=gG
gH= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+1960)=gH
gI= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+1952)=gI
gJ= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+1944)=gJ
gK= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+1936)=gK
gL= *_i64(a,uint32(b))
*_i64(a,uint32(b)+1928)=gL
gM= *_i64(a,uint32(W)+32)
*_i64(a,uint32(ab)+32)=gM
gN= *_i64(a,uint32(W)+24)
*_i64(a,uint32(ab)+24)=gN
gO= *_i64(a,uint32(W)+16)
*_i64(a,uint32(ab)+16)=gO
gP= *_i64(a,uint32(W)+8)
*_i64(a,uint32(ab)+8)=gP
gQ= *_i64(a,uint32(W))
*_i64(a,uint32(ab))=gQ
aU=int32(*_i8(a,uint32(a9)+uint32(_consts[15])))
Fn36978(m,b+480,b+1928)
a=m.M
if 0<aU{goto i
}
if 0<=aU{goto d
}
b3=b+320
bb=b+480
Fn36970(m,b3,bb,f)
a=m.M
Fn36970(m,C,g,h)
a=m.M
Fn36970(m,D,h,f)
a=m.M
Fn36970(m,E,bb,g)
a=m.M
Fn36977(m,bb,b3,b+640+int32(uint32((0-aU)&254)>>1)*160)
a=m.M
d:b4=b+480
Fn36970(m,b,b4,f)
a=m.M
Fn36970(m,X,g,h)
a=m.M
Fn36970(m,W,h,f)
a=m.M
Fn36970(m,b+120,b4,g)
a=m.M
b5=a9-1
if b5!= -1{a9=b5
goto h
}
d2= *_i32(a,uint32(b)+40)
d3= *_i32(a,uint32(b)+80)
d4= *_i32(a,uint32(b)+44)
d5= *_i32(a,uint32(b)+84)
d6= *_i32(a,uint32(b)+48)
d7= *_i32(a,uint32(b)+88)
d8= *_i32(a,uint32(b)+52)
d9= *_i32(a,uint32(b)+92)
ea= *_i32(a,uint32(b)+56)
eb= *_i32(a,uint32(b)+96)
ec= *_i32(a,uint32(b)+60)
ed= *_i32(a,uint32(b)+100)
ee= *_i32(a,uint32(b)+64)
ef= *_i32(a,uint32(b)+104)
eg= *_i32(a,uint32(b)+68)
eh= *_i32(a,uint32(b)+108)
ei= *_i32(a,uint32(b)+72)
ej= *_i32(a,uint32(b)+112)
ek= *_i32(a,uint32(b)+76)
el= *_i32(a,uint32(b)+116)
*_i32(a,uint32(b)+676)=ek-el
*_i32(a,uint32(b)+672)=ei-ej
*_i32(a,uint32(b)+668)=eg-eh
*_i32(a,uint32(b)+664)=ee-ef
*_i32(a,uint32(b)+660)=ec-ed
*_i32(a,uint32(b)+656)=ea-eb
*_i32(a,uint32(b)+652)=d8-d9
*_i32(a,uint32(b)+648)=d6-d7
*_i32(a,uint32(b)+644)=d4-d5
*_i32(a,uint32(b)+640)=d2-d3
b6= *_i32(a,uint32(b+32))
b7= *_i32(a,uint32(b+28))
bc=24
b8= *_i32(a,uint32(b+bc))
b9=20
ca= *_i32(a,uint32(b+b9))
bd=16
cb= *_i32(a,uint32(b+bd))
cc=12
cd= *_i32(a,uint32(b+cc))
be=8
ce= *_i32(a,uint32(b+be))
bf=4
cf= *_i32(a,uint32(b+bf))
cg= *_i32(a,uint32(b))
bg= *_i32(a,uint32(b+36))
bh=19
o=25
p=26
ad=((b6+(b7+(b8+(ca+(cb+(cd+(ce+(cf+(cg+int32(uint32(bg*bh+16777216)>>(uint(o)%32)))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32)+bg)>>(uint(o)%32)*bh+cg
*_u8(a,uint32(b+480))=uint8(ad)
bi=2
em=int32(uint32(ad)>>(uint(bd)%32))
*_u8(a,uint32(b+482))=uint8(em)
ch=1
en=int32(uint32(ad)>>(uint(be)%32))
*_u8(a,uint32(b+481))=uint8(en)
bj=5
ae=cf+ad>>(uint(p)%32)
eo=int32(uint32(ae)>>14)
*_u8(a,uint32(b+485))=uint8(eo)
bk=6
ep=int32(uint32(ae)>>(uint(bk)%32))
*_u8(a,uint32(b+484))=uint8(ep)
aV=3
eq=int32(uint32(ad)>>(uint(bc)%32))&aV|ae<<(uint(bi)%32)
*_u8(a,uint32(b+483))=uint8(eq)
af=ce+ae>>(uint(o)%32)
ci=13
er=int32(uint32(af)>>(uint(ci)%32))
*_u8(a,uint32(b+488))=uint8(er)
es=int32(uint32(af)>>(uint(bj)%32))
*_u8(a,uint32(b+487))=uint8(es)
et=af<<(uint(aV)%32)|int32(uint32(ae&29360128)>>22)
*_u8(a,uint32(b+486))=uint8(et)
ag=cd+af>>(uint(p)%32)
eu=int32(uint32(ag)>>11)
*_u8(a,uint32(b+491))=uint8(eu)
cj=10
ev=int32(uint32(ag)>>(uint(aV)%32))
*_u8(a,uint32(b+490))=uint8(ev)
ck=21
ew=ag<<(uint(bj)%32)|int32(uint32(af&65011712)>>(uint(ck)%32))
*_u8(a,uint32(b+489))=uint8(ew)
ah=cb+ag>>(uint(o)%32)
cl=18
ex=int32(uint32(ah)>>(uint(cl)%32))
*_u8(a,uint32(b+495))=uint8(ex)
ey=int32(uint32(ah)>>(uint(cj)%32))
*_u8(a,uint32(b+494))=uint8(ey)
ez=int32(uint32(ah)>>(uint(bi)%32))
*_u8(a,uint32(b+493))=uint8(ez)
ai=ca+ah>>(uint(p)%32)
*_u8(a,uint32(b+496))=uint8(ai)
eA=ah<<(uint(bk)%32)|int32(uint32(ag&33030144)>>(uint(bh)%32))
*_u8(a,uint32(b+492))=uint8(eA)
eB=int32(uint32(ai)>>(uint(bd)%32))
*_u8(a,uint32(b+498))=uint8(eB)
eC=int32(uint32(ai)>>(uint(be)%32))
*_u8(a,uint32(b+497))=uint8(eC)
aj=b8+ai>>(uint(o)%32)
eD=int32(uint32(aj)>>15)
*_u8(a,uint32(b+501))=uint8(eD)
eE=int32(uint32(aj)>>7)
*_u8(a,uint32(b+500))=uint8(eE)
eF=int32(uint32(ai)>>(uint(bc)%32))&ch|aj<<(uint(ch)%32)
*_u8(a,uint32(b+499))=uint8(eF)
ak=b7+aj>>(uint(p)%32)
eG=int32(uint32(ak)>>(uint(ci)%32))
*_u8(a,uint32(b+504))=uint8(eG)
eH=int32(uint32(ak)>>(uint(bj)%32))
*_u8(a,uint32(b+503))=uint8(eH)
eI=ak<<(uint(aV)%32)|int32(uint32(aj&58720256)>>23)
*_u8(a,uint32(b+502))=uint8(eI)
al=b6+ak>>(uint(o)%32)
eJ=int32(uint32(al)>>(uint(cc)%32))
*_u8(a,uint32(b+507))=uint8(eJ)
eK=int32(uint32(al)>>(uint(bf)%32))
*_u8(a,uint32(b+506))=uint8(eK)
eL=al<<(uint(bf)%32)|int32(uint32(ak&31457280)>>(uint(ck)%32))
*_u8(a,uint32(b+505))=uint8(eL)
aW=bg+al>>(uint(p)%32)
eM=int32(uint32(aW)>>(uint(cj)%32))
*_u8(a,uint32(b+510))=uint8(eM)
eN=int32(uint32(aW)>>(uint(bi)%32))
*_u8(a,uint32(b+509))=uint8(eN)
eO=int32(uint32(aW&33292288)>>(uint(cl)%32))
*_u8(a,uint32(b+511))=uint8(eO)
eP=aW<<(uint(bk)%32)|int32(uint32(al&66060288)>>(uint(b9)%32))
*_u8(a,uint32(b+508))=uint8(eP)
cm=0
eQ=m.G0
q=eQ-16
*_u8(a,uint32(q)+15)=uint8(cm)
bl=cm
j:aX=b+480+bl
eR=int32(*_u8(a,uint32(aX)))
eS=int32(*_u8(a,uint32(q)+15))
eT=eR|eS
*_u8(a,uint32(q)+15)=uint8(eT)
eU=int32(*_u8(a,uint32(aX+1)))
eV=int32(*_u8(a,uint32(q)+15))
eW=eU|eV
*_u8(a,uint32(q)+15)=uint8(eW)
eX=int32(*_u8(a,uint32(aX+2)))
eY=int32(*_u8(a,uint32(q)+15))
eZ=eX|eY
*_u8(a,uint32(q)+15)=uint8(eZ)
e0=int32(*_u8(a,uint32(aX+3)))
e1=int32(*_u8(a,uint32(q)+15))
e2=e0|e1
*_u8(a,uint32(q)+15)=uint8(e2)
cn=bl+4
if 32!=cn{bl=cn
goto j
}
e3=int32(*_u8(a,uint32(q)+15))
co= *_i32(a,uint32(b+672))
cp= *_i32(a,uint32(b+668))
cq=24
cr= *_i32(a,uint32(b+664))
cs= *_i32(a,uint32(b+660))
ct=16
cu= *_i32(a,uint32(b+656))
cv= *_i32(a,uint32(b+652))
cw=8
cx= *_i32(a,uint32(b+648))
cy=4
cz= *_i32(a,uint32(b+644))
cA= *_i32(a,uint32(b+640))
bm= *_i32(a,uint32(b+676))
bn=19
r=25
s=26
am=((co+(cp+(cr+(cs+(cu+(cv+(cx+(cz+(cA+int32(uint32(bm*bn+16777216)>>(uint(r)%32)))>>(uint(s)%32))>>(uint(r)%32))>>(uint(s)%32))>>(uint(r)%32))>>(uint(s)%32))>>(uint(r)%32))>>(uint(s)%32))>>(uint(r)%32))>>(uint(s)%32)+bm)>>(uint(r)%32)*bn+cA
*_u8(a,uint32(b+480))=uint8(am)
bo=2
e4=int32(uint32(am)>>(uint(ct)%32))
*_u8(a,uint32(b+482))=uint8(e4)
cB=1
e5=int32(uint32(am)>>(uint(cw)%32))
*_u8(a,uint32(b+481))=uint8(e5)
bp=5
an=cz+am>>(uint(s)%32)
e6=int32(uint32(an)>>14)
*_u8(a,uint32(b+485))=uint8(e6)
bq=6
e7=int32(uint32(an)>>(uint(bq)%32))
*_u8(a,uint32(b+484))=uint8(e7)
aY=3
e8=int32(uint32(am)>>(uint(cq)%32))&aY|an<<(uint(bo)%32)
*_u8(a,uint32(b+483))=uint8(e8)
ao=cx+an>>(uint(r)%32)
cC=13
e9=int32(uint32(ao)>>(uint(cC)%32))
*_u8(a,uint32(b+488))=uint8(e9)
fa=int32(uint32(ao)>>(uint(bp)%32))
*_u8(a,uint32(b+487))=uint8(fa)
fb=ao<<(uint(aY)%32)|int32(uint32(an&29360128)>>22)
*_u8(a,uint32(b+486))=uint8(fb)
ap=cv+ao>>(uint(s)%32)
fc=int32(uint32(ap)>>11)
*_u8(a,uint32(b+491))=uint8(fc)
cD=10
fd=int32(uint32(ap)>>(uint(aY)%32))
*_u8(a,uint32(b+490))=uint8(fd)
cE=21
fe=ap<<(uint(bp)%32)|int32(uint32(ao&65011712)>>(uint(cE)%32))
*_u8(a,uint32(b+489))=uint8(fe)
aq=cu+ap>>(uint(r)%32)
cF=18
ff=int32(uint32(aq)>>(uint(cF)%32))
*_u8(a,uint32(b+495))=uint8(ff)
fg=int32(uint32(aq)>>(uint(cD)%32))
*_u8(a,uint32(b+494))=uint8(fg)
fh=int32(uint32(aq)>>(uint(bo)%32))
*_u8(a,uint32(b+493))=uint8(fh)
ar=cs+aq>>(uint(s)%32)
*_u8(a,uint32(b+496))=uint8(ar)
fi=aq<<(uint(bq)%32)|int32(uint32(ap&33030144)>>(uint(bn)%32))
*_u8(a,uint32(b+492))=uint8(fi)
fj=int32(uint32(ar)>>(uint(ct)%32))
*_u8(a,uint32(b+498))=uint8(fj)
fk=int32(uint32(ar)>>(uint(cw)%32))
*_u8(a,uint32(b+497))=uint8(fk)
as=cr+ar>>(uint(r)%32)
fl=int32(uint32(as)>>15)
*_u8(a,uint32(b+501))=uint8(fl)
fm=int32(uint32(as)>>7)
*_u8(a,uint32(b+500))=uint8(fm)
fn=int32(uint32(ar)>>(uint(cq)%32))&cB|as<<(uint(cB)%32)
*_u8(a,uint32(b+499))=uint8(fn)
at=cp+as>>(uint(s)%32)
fo=int32(uint32(at)>>(uint(cC)%32))
*_u8(a,uint32(b+504))=uint8(fo)
fp=int32(uint32(at)>>(uint(bp)%32))
*_u8(a,uint32(b+503))=uint8(fp)
fq=at<<(uint(aY)%32)|int32(uint32(as&58720256)>>23)
*_u8(a,uint32(b+502))=uint8(fq)
au=co+at>>(uint(r)%32)
fr=int32(uint32(au)>>12)
*_u8(a,uint32(b+507))=uint8(fr)
fs=int32(uint32(au)>>(uint(cy)%32))
*_u8(a,uint32(b+506))=uint8(fs)
ft=au<<(uint(cy)%32)|int32(uint32(at&31457280)>>(uint(cE)%32))
*_u8(a,uint32(b+505))=uint8(ft)
aZ=bm+au>>(uint(s)%32)
fu=int32(uint32(aZ)>>(uint(cD)%32))
*_u8(a,uint32(b+510))=uint8(fu)
fv=int32(uint32(aZ)>>(uint(bo)%32))
*_u8(a,uint32(b+509))=uint8(fv)
fw=int32(uint32(aZ&33292288)>>(uint(cF)%32))
*_u8(a,uint32(b+511))=uint8(fw)
fx=aZ<<(uint(bq)%32)|int32(uint32(au&66060288)>>20)
*_u8(a,uint32(b+508))=uint8(fx)
cG=0
fy=m.G0
t=fy-16
*_u8(a,uint32(t)+15)=uint8(cG)
br=cG
k:a0=b+480+br
fz=int32(*_u8(a,uint32(a0)))
fA=int32(*_u8(a,uint32(t)+15))
fB=fz|fA
*_u8(a,uint32(t)+15)=uint8(fB)
fC=int32(*_u8(a,uint32(a0+1)))
fD=int32(*_u8(a,uint32(t)+15))
fE=fC|fD
*_u8(a,uint32(t)+15)=uint8(fE)
fF=int32(*_u8(a,uint32(a0+2)))
fG=int32(*_u8(a,uint32(t)+15))
fH=fF|fG
*_u8(a,uint32(t)+15)=uint8(fH)
fI=int32(*_u8(a,uint32(a0+3)))
fJ=int32(*_u8(a,uint32(t)+15))
fK=fI|fJ
*_u8(a,uint32(t)+15)=uint8(fK)
cH=br+4
if 32!=cH{br=cH
goto k
}
fL=int32(*_u8(a,uint32(t)+15))
m.G0=b+2048
if int32(uint32(e3-1)>>31)&int32(uint32(fL-1)>>31)==0{a3=a7
goto b
}
u=0
bs= *_i32(a,uint32(c)+172)
*_i32(a,uint32(c)+36)=u-bs
cI= *_i32(a,uint32(c)+168)
*_i32(a,uint32(c)+32)=u-cI
bt= *_i32(a,uint32(c)+164)
*_i32(a,uint32(c)+28)=u-bt
cJ= *_i32(a,uint32(c)+160)
*_i32(a,uint32(c)+24)=u-cJ
bu= *_i32(a,uint32(c)+156)
*_i32(a,uint32(c)+20)=u-bu
cK= *_i32(a,uint32(c)+152)
*_i32(a,uint32(c)+16)=u-cK
bv= *_i32(a,uint32(c)+148)
*_i32(a,uint32(c)+12)=u-bv
cL= *_i32(a,uint32(c)+144)
*_i32(a,uint32(c)+8)=u-cL
bw= *_i32(a,uint32(c)+140)
*_i32(a,uint32(c)+4)=u-bw
F=1
cM= *_i32(a,uint32(c)+136)
*_i32(a,uint32(c))=F-cM
Fn36968(m,c,c)
a=m.M
cN= *_i32(a,uint32(c)+4)
H=base.I64_extend_i32_s(cN)
aE=base.I64_extend_i32_s(bu<<(uint(F)%32))
v=int64(*_i32(a,uint32(c)))
w=base.I64_extend_i32_s(cJ)
cO= *_i32(a,uint32(c)+8)
N=base.I64_extend_i32_s(cO)
x=base.I64_extend_i32_s(cK)
cP= *_i32(a,uint32(c)+12)
S=base.I64_extend_i32_s(cP)
aF=base.I64_extend_i32_s(bv<<(uint(F)%32))
cQ= *_i32(a,uint32(c)+16)
Y=base.I64_extend_i32_s(cQ)
y=base.I64_extend_i32_s(cL)
cR= *_i32(a,uint32(c)+20)
aG=base.I64_extend_i32_s(cR)
aH=base.I64_extend_i32_s(bw<<(uint(F)%32))
cS= *_i32(a,uint32(c)+24)
a4=base.I64_extend_i32_s(cS)
z=base.I64_extend_i32_s(cM+F)
cT= *_i32(a,uint32(c)+28)
j=19
T=base.I64_extend_i32_s(cT*j)
aI=base.I64_extend_i32_s(bs<<(uint(F)%32))
cU= *_i32(a,uint32(c)+32)
O=base.I64_extend_i32_s(cU*j)
A=base.I64_extend_i32_s(cI)
cV= *_i32(a,uint32(c)+36)
I=base.I64_extend_i32_s(cV*j)
aJ=base.I64_extend_i32_s(bt<<(uint(F)%32))
aK=base.I64_extend_i32_s(bu)
aL=base.I64_extend_i32_s(bv)
aM=base.I64_extend_i32_s(bw)
Z=base.I64_extend_i32_s(cS*j)
aN=base.I64_extend_i32_s(bs)
aO=base.I64_extend_i32_s(bt)
aP=base.I64_extend_i32_s(cR*j)
dg=H*aF+v*x+y*N+S*aH+z*Y+aP*aI+A*Z+T*aJ+O*w+I*aE
U=33554432
dh=dg+U
V=26
di=x*H+v*aK+N*aL+y*S+Y*aM+z*aG+Z*aN+A*T+O*aO+I*w+dh>>(uint(V)%64)
aQ=16777216
dj=di+aQ
aR=25
dk=H*aE+v*w+N*x+S*aF+Y*y+aG*aH+a4*z+T*aI+O*A+I*aJ+dj>>(uint(aR)%64)
dl=dk+U
aS=4227858432
gR=dk-dl&aS
*_u32(a,uint32(c)+72)=uint32(gR)
bD=base.I64_extend_i32_s(cP*j)
a5=base.I64_extend_i32_s(cQ*j)
dm=base.I64_extend_i32_s(cO*j)
dn=base.I64_extend_i32_s(cN*j)*aI+v*z+A*dm+bD*aJ+w*a5+aE*aP+x*Z+T*aF+O*y+I*aH
do=dn+U
dp=z*H+v*aM+dm*aN+A*bD+a5*aO+w*aP+Z*aK+x*T+O*aL+I*y+do>>(uint(V)%64)
dq=dp+aQ
dr=H*aH+v*y+z*N+bD*aI+a5*A+aJ*aP+w*Z+T*aE+O*x+I*aF+dq>>(uint(aR)%64)
ds=dr+U
gS=dr-ds&aS
*_u32(a,uint32(c)+56)=uint32(gS)
bE=base.I64_extend_i32_s(cT)
dt=w*H+v*aO+N*aK+x*S+Y*aL+y*aG+aM*a4+bE*z+O*aN+I*A+dl>>(uint(V)%64)
du=dt+aQ
aT=4261412864
gT=dt-du&aT
*_u32(a,uint32(c)+76)=uint32(gT)
dv=y*H+v*aL+N*aM+z*S+a5*aN+A*aP+Z*aO+w*T+O*aK+I*x+ds>>(uint(V)%64)
dw=dv+aQ
gU=dv-dw&aT
*_u32(a,uint32(c)+60)=uint32(gU)
dx=base.I64_extend_i32_s(cU)
dy=H*aJ+v*A+w*N+S*aE+x*Y+aF*aG+y*a4+bE*aH+dx*z+I*aI+du>>(uint(aR)%64)
dz=dy+U
gV=dy-dz&aS
*_u32(a,uint32(c)+80)=uint32(gV)
dA= -67108864
dB=dg-dh&dA+dw>>(uint(aR)%64)
dC=dB+U
gW=di-dj&aT+int64(uint64(dC)>>(uint(V)%64))
*_u32(a,uint32(c)+68)=uint32(gW)
gX=dB-dC&aS
*_u32(a,uint32(c)+64)=uint32(gX)
dD=A*H+v*aN+N*aO+w*S+Y*aK+x*aG+aL*a4+y*bE+dx*aM+base.I64_extend_i32_s(cV)*z+dz>>(uint(V)%64)
dE=dD+aQ
gY=dD-dE&aT
*_u32(a,uint32(c)+84)=uint32(gY)
dF=dn-do&dA+dE>>(uint(aR)%64)*19
dG=dF+U
gZ=dp-dq&aT+int64(uint64(dG)>>(uint(V)%64))
*_u32(a,uint32(c)+52)=uint32(gZ)
g0=dF-dG&aS
*_u32(a,uint32(c)+48)=uint32(g0)
cW=48
cX= *_i32(a,uint32(c+80))
cY= *_i32(a,uint32(c+76))
bx=24
cZ= *_i32(a,uint32(c+72))
c0= *_i32(a,uint32(c+68))
c1=16
c2= *_i32(a,uint32(c+64))
c3= *_i32(a,uint32(c+60))
c4=8
c5= *_i32(a,uint32(c+56))
c6=4
c7= *_i32(a,uint32(c+52))
c8= *_i32(a,uint32(c+cW))
by= *_i32(a,uint32(c+84))
k=25
l=26
av=((cX+(cY+(cZ+(c0+(c2+(c3+(c5+(c7+(c8+int32(uint32(by*j+16777216)>>(uint(k)%32)))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32)+by)>>(uint(k)%32)*j+c8
*_u8(a,uint32(d+20))=uint8(av)
bz=2
de=22
fM=int32(uint32(av)>>(uint(c1)%32))
*_u8(a,uint32(d+de))=uint8(fM)
bC=21
fN=int32(uint32(av)>>(uint(c4)%32))
*_u8(a,uint32(d+bC))=uint8(fN)
bA=5
aw=c7+av>>(uint(l)%32)
fO=int32(uint32(aw)>>14)
*_u8(a,uint32(d+k))=uint8(fO)
bB=6
fP=int32(uint32(aw)>>(uint(bB)%32))
*_u8(a,uint32(d+bx))=uint8(fP)
a1=3
df=23
fQ=int32(uint32(av)>>(uint(bx)%32))&a1|aw<<(uint(bz)%32)
*_u8(a,uint32(d+df))=uint8(fQ)
ax=c5+aw>>(uint(k)%32)
c9=13
fR=int32(uint32(ax)>>(uint(c9)%32))
*_u8(a,uint32(d+28))=uint8(fR)
fS=int32(uint32(ax)>>(uint(bA)%32))
*_u8(a,uint32(d+27))=uint8(fS)
fT=ax<<(uint(a1)%32)|int32(uint32(aw&29360128)>>(uint(de)%32))
*_u8(a,uint32(d+l))=uint8(fT)
ay=c3+ax>>(uint(l)%32)
fU=int32(uint32(ay)>>11)
*_u8(a,uint32(d+31))=uint8(fU)
da=10
fV=int32(uint32(ay)>>(uint(a1)%32))
*_u8(a,uint32(d+30))=uint8(fV)
fW=ay<<(uint(bA)%32)|int32(uint32(ax&65011712)>>(uint(bC)%32))
*_u8(a,uint32(d+29))=uint8(fW)
az=c2+ay>>(uint(k)%32)
db=18
fX=int32(uint32(az)>>(uint(db)%32))
*_u8(a,uint32(d+35))=uint8(fX)
fY=int32(uint32(az)>>(uint(da)%32))
*_u8(a,uint32(d+34))=uint8(fY)
fZ=int32(uint32(az)>>(uint(bz)%32))
*_u8(a,uint32(d+33))=uint8(fZ)
aA=c0+az>>(uint(l)%32)
*_u8(a,uint32(d+36))=uint8(aA)
f0=az<<(uint(bB)%32)|int32(uint32(ay&33030144)>>(uint(j)%32))
*_u8(a,uint32(d+32))=uint8(f0)
f1=int32(uint32(aA)>>(uint(c1)%32))
*_u8(a,uint32(d+38))=uint8(f1)
f2=int32(uint32(aA)>>(uint(c4)%32))
*_u8(a,uint32(d+37))=uint8(f2)
aB=cZ+aA>>(uint(k)%32)
f3=int32(uint32(aB)>>15)
*_u8(a,uint32(d+41))=uint8(f3)
f4=int32(uint32(aB)>>7)
*_u8(a,uint32(d+40))=uint8(f4)
f5=int32(uint32(aA)>>(uint(bx)%32))&F|aB<<(uint(F)%32)
*_u8(a,uint32(d+39))=uint8(f5)
aC=cY+aB>>(uint(l)%32)
f6=int32(uint32(aC)>>(uint(c9)%32))
*_u8(a,uint32(d+44))=uint8(f6)
f7=int32(uint32(aC)>>(uint(bA)%32))
*_u8(a,uint32(d+43))=uint8(f7)
f8=aC<<(uint(a1)%32)|int32(uint32(aB&58720256)>>(uint(df)%32))
*_u8(a,uint32(d+42))=uint8(f8)
aD=cX+aC>>(uint(k)%32)
f9=int32(uint32(aD)>>12)
*_u8(a,uint32(d+47))=uint8(f9)
ga=int32(uint32(aD)>>(uint(c6)%32))
*_u8(a,uint32(d+46))=uint8(ga)
gb=aD<<(uint(c6)%32)|int32(uint32(aC&31457280)>>(uint(bC)%32))
*_u8(a,uint32(d+45))=uint8(gb)
a2=by+aD>>(uint(l)%32)
gc=int32(uint32(a2)>>(uint(da)%32))
*_u8(a,uint32(d+50))=uint8(gc)
gd=int32(uint32(a2)>>(uint(bz)%32))
*_u8(a,uint32(d+49))=uint8(gd)
ge=int32(uint32(a2&33292288)>>(uint(db)%32))
*_u8(a,uint32(d+51))=uint8(ge)
gf=a2<<(uint(bB)%32)|int32(uint32(aD&66060288)>>20)
*_u8(a,uint32(d+cW))=uint8(gf)
a3=u
b:m.G0=c+256
if a3!=0{goto l
}
*_i32(a,uint32(l1))=d
gk=0
*_u8(a,uint32(d)+52)=uint8(gk)
gl= *_i32(a,uint32(d)+4)
if gl&64!=0{goto m
}
dc=262
n: *_i32(a,uint32(l1)+8)=dc
c:m.G0=B+16
return
a:return
e:dL= *(*int32)(unsafe.Add(a,_consts[4]))
Fn7880(m,dL)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
goto c
f:dO= *(*int32)(unsafe.Add(a,_consts[16]))
Fn11514(m,dO,1,8838962,0)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
goto c
i:b2=b+320
ba=b+480
Fn36970(m,b2,ba,f)
a=m.M
Fn36970(m,C,g,h)
a=m.M
Fn36970(m,D,h,f)
a=m.M
Fn36970(m,E,ba,g)
a=m.M
Fn36971(m,ba,b2,b+640+int32(uint32(aU&254)>>1)*160)
a=m.M
goto d
l:Fn11415(m,d)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
gh= *(*int32)(unsafe.Add(a,_consts[16]))
gi=Fn11970(m,gh,9061353,0)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
goto c
m:dc=6
goto n
}
func Fn11337(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ab,dq,o,B,dr,aG,ac,K,C,aH,ad,aI,aJ,ae,t,ds int32
var aK,b,aL,aM,aN,aO,aP,e,L,i,f,u,af,h,aQ,aR int32
var aS,aT,aU,aV,dt,aW,aX,aY,ag,aZ,a0,a1,a2,a3,a4,du int32
var dv,dw,dx,a5,a6,a7,s,ah,dy,a8,ai,a9,N,O,ba,dz int32
var dA,bb,aj,bc,ak,P,dB,dC,k,dD,bd,dE,be,dF,dG,dH int32
var bf,bg,bh,bi,Q,v,dI,dJ,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,dK,dL,bs,bt,bu,bv,bw,dM,bx,by,dN,dO,bz,bA,bB int32
var bC,bD,bE,dP,dQ,dR,bF,bG,bH,bI,bJ,dS,dT,bK,bL,bM int32
var bN,bO,bP,dU,dV,bQ,bR,bS,bT,bU,bV,dW,dX,dY,dZ,bW int32
var al,bX,d0,d1,am,R,bY,d2,d3,d4,bZ,b0,an,b1,b2,d5 int32
var d6,b3,b4,b5,b6,b7,b8,b9,d7,d8,d9,ea,eb,ca,cb,c int32
var d,cc,ao,ap,ec,D,E,S,ed,ee,cd,w,ce,ef,cf,cg int32
var ch,ci,cj,ck,aq,cl,cm,cn,ar,co,cp,cq,as,cr,eg,cs int32
var at,x,F,ct,au,cu,cv,av,y,eh,cw,j,cx,aw,ei,G int32
var T,U,ej,cy,ek,cz,p,V,ax,el,W,cA,cB,em,l,g int32
var ay,cC,en,z,cD,cE,n,cF,cG,eo,ep,eq,er,es,et,eu int32
var cH,ev,ew,ex,ey,cI,cJ,ez,eA,cK,eB,eC,cL,eD,eE,eF int32
var cM,eG,eH,eI,cN,eJ,eK,eL,eM,cO,X,eN,cP,H,eO,cQ int32
var az,Y,I,cR,aA,cS,cT,aB,A,eP,cU,J,cV,cW,cX,eQ int32
var eR,Z,aa,cY,eS,eT,eU,eV,eW,aC,cZ,c0,c1,eX,eY,eZ int32
var e0,e1,c2,e2,e3,e4,e5,e6,e7 int32
var c3,e8,e9,aD,fa,fb,fc,fd,fe,ff,fg,fh,fi,c4,q,c5 int64
var c6,c7,c8,c9,da,db,dc,dd,r,de,df,dg,dh,di,dj,dk int64
var dl,dm,dn,do,aE,dp,aF int64
_,_=dr,e8
ab=0
dq=m.G0
o=dq-48
m.G0=o
*_i32(a,uint32(l3)+20)=l2&1090519040
B= *_i32(a,uint32(l1)+64)
dr=base.B2i32(uint32(B)<1073741824)
if uint32(B)<1073741824{goto m
}
*_i32(a,uint32(o)+4)=B
*_i32(a,uint32(o))=4
Fn13872(m,1,9514124,o)
a=m.M
e5=m.ExcPending
if e5!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(o)+36)=H
*_i32(a,uint32(o)+32)=4
Fn13872(m,1,9514124,o+32)
a=m.M
e7=m.ExcPending
if e7!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
o: *_i32(a,uint32(o)+20)=56
*_i32(a,uint32(o)+16)=at
Fn13872(m,1,9514124,o+16)
a=m.M
e6=m.ExcPending
if e6!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
m:if uint32(B)<1073741824{goto p
}
aG=1073741824
q:ac=aG<<2
K=(ac+4)& -8
C= *_i32(a,uint32(l0))
aH= *_i32(a,uint32(C)+4)
ad= *_i32(a,uint32(C))
if uint32(K)<=uint32(aH-ad){goto r
}
aI=K+16
aJ=aH-C
if uint32(aJ)<uint32(aI){goto s
}
ae=aJ
t:t=Fn11462(m,ae)
a=m.M
ds=m.ExcPending
if ds!=0{goto c
}
*_i32(a,uint32(t)+8)=C
*_i32(a,uint32(l0))=t
*_i32(a,uint32(t)+4)=t+ae
aK=t+16
*_i32(a,uint32(t))=aK+K
b=aK
u:if ac!=0{goto v
}
w:aL= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aL+1
*_i32(a,uint32(l3)+16)=b
aM=0
aN=base.B2i32(aL==aM)
aO= *_i32(a,uint32(l1)+64)
if aO==aM{goto x
}
aP=l2&1073741824
e=aN
L=aO
i=0
f=ab
y:u= *_i32(a,uint32(l1)+68)
af=i*28
h=u+af
aQ=int32(*_u8(a,uint32(h)+24))
switch aQ-42{case 0:goto z
case 1,2,4,5,109,110,127,156,161,166:goto A
default:c=e
d=f
case 18,88,89:goto B
case 19,27:goto C
case 20,69,119,159:goto D
case 21,22:goto E
case 28:goto F
case 31:goto G
case 32,38,41,44,47,50,53,72:goto H
case 35,83:goto I
case 36,84:goto J
case 59:goto K
case 60,61:goto L
case 65:goto M
case 66,155:goto N
case 85:goto O
case 87:goto P
case 97,118,124:ag=f
goto h
case 120:goto Q
case 121:goto R
case 130:goto S
case 145,146,153:goto T
}
a:cc=i+1
ao= *_i32(a,uint32(l1)+64)
if uint32(cc)<uint32(ao){e=c
L=ao
i=cc
f=d
goto y
}
ap=0
if l2&33554432==ap{D=c
E=ap
S=d
goto e
}
if ao==0{D=c
E=ap
S=d
goto e
}
ec= *_i32(a,uint32(b))
D=c
E=base.B2i32(1<uint32(ec))
S=d
e:ed= *_i32(a,uint32(l1)+92)
if ed!=0{goto U
}
cs=D
V:at=cs+E
*_i32(a,uint32(l3))=at
do=base.I64_extend_i32_u(at)*56
if base.I32_wrap_i64(int64(uint64(do)>>32))!=0{goto o
}
x=base.I32_wrap_i64(do)
F= *_i32(a,uint32(l0))
ct= *_i32(a,uint32(F)+4)
au= *_i32(a,uint32(F))
if uint32(x)<=uint32(ct-au){goto W
}
cu=x+16
cv=ct-F
if uint32(cv)<uint32(cu){goto X
}
av=cv
Y:y=Fn11462(m,av)
a=m.M
eh=m.ExcPending
if eh!=0{goto c
}
*_i32(a,uint32(y)+8)=F
*_i32(a,uint32(l0))=y
*_i32(a,uint32(y)+4)=av+y
cw=y+16
*_i32(a,uint32(y))=cw+x
j=cw
Z:if x!=0{goto aa
}
ab: *_i32(a,uint32(l3)+8)=j
if E!=0{goto ac
}
aw= -1
ad:ei= *_i32(a,uint32(l1)+64)
if ei==0{goto ae
}
G=aw
T=0
U=b
af:ej= *_i32(a,uint32(U))
if ej!=0{goto ag
}
V=G
ah: *_i32(a,uint32(U))=V
ax=T+1
el= *_i32(a,uint32(l1)+64)
if uint32(ax)<uint32(el){G=V
T=ax
U=U+4
goto af
}
W=V
cA=ax
ai:cB=j+W*56
em= *_i32(a,uint32(cB)+8)
*_i32(a,uint32(cB)+12)=cA-em
if 0<=W{goto aj
}
ak:e3= *_i32(a,uint32(l3)+20)
*_i32(a,uint32(l3)+20)=e3|S
Fn11335(m,l1,l3,0)
a=m.M
e4=m.ExcPending
if e4!=0{goto c
}
m.G0=o+48
return
p:aG=B
goto q
r: *_i32(a,uint32(C))=K+ad
b=ad
goto u
s:ae=aI
goto t
c:return
v:base.MemoryFill(m,b,int32(0),ac)
goto w
x:D=aN
E=ab
S=ab
goto e
i:ea=int32(*_u8(a,uint32(h-4)))
if ea==197{goto al
}
am:ca=b+i<<2
cb= *_i32(a,uint32(ca))
*_i32(a,uint32(ca))=cb+1
c=e+base.B2i32(cb==0)
d=f|32
goto a
F:d9= *_i32(a,uint32(h)+16)
if d9!=2{c=e
d=f
goto a
}
goto i
O:d8= *_i32(a,uint32(h)+16)
if d8!=1{goto i
}
c=e
d=f
goto a
L:c=e
d=f|1024
goto a
K:c=e
d=f|2048
goto a
S:c=e
d=f|4
goto a
H:b9= *_i32(a,uint32(h)+16)
if b9&4!=0{goto an
}
if b9&10==0{c=e
d=f
goto a
}
d7= *_i32(a,uint32(l1)+8)
c=e
d=f|base.B2i32(d7==0)
goto a
T:dW=int32(*_u8(a,uint32(l1)+7))
if dW&2!=0{goto ao
}
dY= *_i32(a,uint32(l1)+124)
dZ= *_i32(a,uint32(h)+8)
bW=dY+dZ<<4
ap:al= *_i32(a,uint32(bW))
bX= *_i32(a,uint32(al)+20)
if bX!=0{goto aq
}
b2=e
ar:d5= *_i32(a,uint32(h)+16)
d6=base.I32_div_s(d5+af,int32(7))
b3=b+d6
b4= *_i32(a,uint32(b3))
b5=1
*_i32(a,uint32(b3))=b4+b5
b6=b+i<<2+4
b7= *_i32(a,uint32(b6))
*_i32(a,uint32(b6))=b7+b5
b8=0
c=base.B2i32(b7==b8)+(b2+base.B2i32(b4==b8))
d=f
goto a
I:dU= *_i32(a,uint32(h)+8)
dV=base.I32_div_s(dU-u,int32(7))
bQ=b+dV
bR= *_i32(a,uint32(bQ))
bS=1
*_i32(a,uint32(bQ))=bR+bS
bT=b+i<<2+4
bU= *_i32(a,uint32(bT))
*_i32(a,uint32(bT))=bU+bS
bV=0
c=base.B2i32(bU==bV)+(e+base.B2i32(bR==bV))
d=f
goto a
J:dS= *_i32(a,uint32(h)+16)
dT=base.I32_div_s(dS+i*28,int32(7))
bK=b+dT
bL= *_i32(a,uint32(bK))
bM=1
*_i32(a,uint32(bK))=bL+bM
bN=b+i<<2+4
bO= *_i32(a,uint32(bN))
*_i32(a,uint32(bN))=bO+bM
bP=0
c=base.B2i32(bO==bP)+(e+base.B2i32(bL==bP))
d=f
goto a
M:dP=int32(*_u8(a,uint32(h)+16))
if dP&1==0{goto as
}
bH=e
at:bI=b+i<<2+4
bJ= *_i32(a,uint32(bI))
*_i32(a,uint32(bI))=bJ+1
c=bH+base.B2i32(bJ==0)
d=f
goto a
A:dN= *_i32(a,uint32(h)+8)
dO=base.I32_div_s(dN-u,int32(7))
bz=b+dO
bA= *_i32(a,uint32(bz))
bB=1
*_i32(a,uint32(bz))=bA+bB
bC=b+i<<2+4
bD= *_i32(a,uint32(bC))
*_i32(a,uint32(bC))=bD+bB
bE=0
c=base.B2i32(bD==bE)+(e+base.B2i32(bA==bE))
d=f
goto a
z:dK= *_i32(a,uint32(h)+4)
dL=base.I32_div_s(dK-u,int32(7))
bs=b+dL
bt= *_i32(a,uint32(bs))
bu=1
*_i32(a,uint32(bs))=bt+bu
bv=e+base.B2i32(bt==0)
bw=i+bu
dM= *_i32(a,uint32(l1)+64)
if uint32(dM)<=uint32(bw){c=bv
d=f
goto a
}
bx=b+bw<<2
by= *_i32(a,uint32(bx))
*_i32(a,uint32(bx))=by+1
c=bv+base.B2i32(by==0)
d=f
goto a
R:bp=i+1
if uint32(L)<=uint32(bp){c=e
d=f
goto a
}
bq=b+bp<<2
br= *_i32(a,uint32(bq))
*_i32(a,uint32(bq))=br+1
c=e+base.B2i32(br==0)
d=f
goto a
Q:dI= *_i32(a,uint32(h)+4)
dJ=base.I32_div_s(dI-u,int32(7))
bj=b+dJ
bk= *_i32(a,uint32(bj))
bl=1
*_i32(a,uint32(bj))=bk+bl
bm=b+i<<2+4
bn= *_i32(a,uint32(bm))
*_i32(a,uint32(bm))=bn+bl
bo=0
c=base.B2i32(bn==bo)+(e+base.B2i32(bk==bo))
d=f
goto a
C:a4= *(*int32)(unsafe.Add(a,_consts[17]))
du=int32(*_u8(a,uint32(l1)+7))
if du&2!=0{goto au
}
dw= *_i32(a,uint32(l1)+124)
dx= *_i32(a,uint32(h)+8)
a5=dw+dx<<4
av:if aQ==69{goto aw
}
a6=0
ax:a7=a5+a6
s= *_i32(a,uint32(a7))
c3= *_i64(a,uint32(s)+8)
if c3==0{goto ay
}
aD=c3
az:ah= *_i32(a,uint32(a4)+16)
dy= *_i32(a,uint32(a4)+12)
a8= *_i32(a,uint32(ah+(dy|base.I32_wrap_i64(aD))<<2))
if a8== -1{goto aA
}
ai=a8+ah
a9= *_i32(a,uint32(ai)+24)
if a9==s{ak=ai
goto j
}
N=ai
O=a9
aB:fa= *_i64(a,uint32(N)+16)
if fa!=aD{goto f
}
if O==0{goto f
}
ba= *_i32(a,uint32(O)+16)
dz= *_i32(a,uint32(s)+16)
if ba!=dz{goto f
}
dA=Fn37983(m,O+20,s+20,ba)
a=m.M
if dA==0{ak=N
goto j
}
f:bb= *_i32(a,uint32(N)+12)
if bb== -1{goto aC
}
aj=bb+ah
bc= *_i32(a,uint32(aj)+24)
if bc!=s{N=aj
O=bc
goto aB
}
ak=aj
j:P=ak
k:if P==0{c=e
d=f
goto a
}
dB= *_i32(a,uint32(P))
dC=int32(*_u8(a,uint32(dB)))
if dC!=1{c=e
d=f
goto a
}
k= *_i32(a,uint32(a7))
dD= *_i32(a,uint32(k)+16)
switch dD-7{case 0:goto aD
default:Q=0
case 4:goto aE
case 5:goto aF
case 6:goto aG
case 9:goto aH
}
g:v=Q
d:c=e
d=v|f
goto a
P:c=e
d=f|2
goto a
B:a1=f|2
if aP==0{c=e
d=a1
goto a
}
a2=b+i<<2+4
a3= *_i32(a,uint32(a2))
*_i32(a,uint32(a2))=a3+1
c=e+base.B2i32(a3==0)
d=a1
goto a
h:if aP==0{c=e
d=ag
goto a
}
aZ=b+i<<2+4
a0= *_i32(a,uint32(aZ))
*_i32(a,uint32(aZ))=a0+1
c=e+base.B2i32(a0==0)
d=ag
goto a
G:ag=f|1
goto h
N:dt= *_i32(a,uint32(h)+16)
if dt==1{c=e
d=f
goto a
}
aW=i+1
if uint32(L)<=uint32(aW){c=e
d=f
goto a
}
aX=b+aW<<2
aY= *_i32(a,uint32(aX))
*_i32(a,uint32(aX))=aY+1
c=e+base.B2i32(aY==0)
d=f
goto a
D:aT=i+1
if uint32(L)<=uint32(aT){c=e
d=f
goto a
}
aU=b+aT<<2
aV= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=aV+1
c=e+base.B2i32(aV==0)
d=f
goto a
E:if l2&16777216==0{c=e
d=f
goto a
}
aR=b+i<<2+4
aS= *_i32(a,uint32(aR))
*_i32(a,uint32(aR))=aS+1
c=e+base.B2i32(aS==0)
d=f
goto a
au:dv= *_i32(a,uint32(h)+8)
a5=dv
goto av
aw:a6=32
goto ax
ay:e8=Fn13772(m,s)
a=m.M
e9= *_i64(a,uint32(s)+8)
aD=e9
goto az
aA:P=0
goto k
aC:P=0
goto k
l:v=0
goto d
aI:c4=7382928537225225588
q= *_i64(a,uint32(k)+20)
c5=56
c6=65280
c7=40
c8=16711680
c9=24
da=4278190080
db=8
dc=q<<(uint(c5)%64)|q&c6<<(uint(c7)%64)|(q&c8<<(uint(c9)%64)|q&da<<(uint(db)%64))|(int64(uint64(q)>>(uint(db)%64))&da|int64(uint64(q)>>(uint(c9)%64))&c8|(int64(uint64(q)>>(uint(c7)%64))&c6|int64(uint64(q)>>(uint(c5)%64))))
if dc==c4{goto aJ
}
dm=dc
dn=c4
aK:if uint64(dm)<uint64(dn){goto aL
}
bg=1
aM:bh=bg
aN:if bh!=0{goto aO
}
bi=4
aP:Q=bi
goto g
aF:fh= *_i64(a,uint32(k)+20)
fi=int64(*_u32(a,uint32(k+28)))
if fh^8387223540435154278|(fi^1735549279)==0{goto aQ
}
bf=0
aR:v=bf
goto d
aG:ff= *_i64(a,uint32(k)+20)
fg= *_i64(a,uint32(k+25))
if ff^7887331678378423654|(fg^8315740999501313390)!=0{goto aI
}
v=4
goto d
aE:fd= *_i64(a,uint32(k)+20)
fe= *_i64(a,uint32(k+23))
v=base.B2i32(fd^7162263159186809444|(fe^7310597164893758815)==0)
goto d
aH:fb= *_i64(a,uint32(k)+20)
fc= *_i64(a,uint32(k+28))
if fb^7594869303379518823|(fc^8318818622741177710)!=0{goto l
}
v=1
goto d
aD:bd=1
dE= *_i32(a,uint32(k)+20)
be=k+23
dF= *_i32(a,uint32(be))
if dE^1920235621|(dF^1952670066)==0{Q=bd
goto g
}
dG= *_i32(a,uint32(k)+20)
dH= *_i32(a,uint32(be))
if dG^1886220131|(dH^1952670064)==0{Q=bd
goto g
}
goto l
aQ:bf=4
goto aR
aJ:dd=7450489111559956339
r= *_i64(a,uint32(k+25))
de=56
df=65280
dg=40
dh=16711680
di=24
dj=4278190080
dk=8
dl=r<<(uint(de)%64)|r&df<<(uint(dg)%64)|(r&dh<<(uint(di)%64)|r&dj<<(uint(dk)%64))|(int64(uint64(r)>>(uint(dk)%64))&dj|int64(uint64(r)>>(uint(di)%64))&dh|(int64(uint64(r)>>(uint(dg)%64))&df|int64(uint64(r)>>(uint(de)%64))))
if dl==dd{bh=0
goto aN
}
dm=dl
dn=dd
goto aK
aL:bg= -1
goto aM
aO:bi=0
goto aP
as:dQ= *_i32(a,uint32(h)+8)
dR=base.I32_div_s(dQ-u,int32(7))
bF=b+dR
bG= *_i32(a,uint32(bF))
*_i32(a,uint32(bF))=bG+1
bH=e+base.B2i32(bG==0)
goto at
ao:dX= *_i32(a,uint32(h)+8)
bW=dX
goto ap
aq:d0= *_i32(a,uint32(al)+8)
d1= *_i32(a,uint32(al)+16)
am=e
R=d1
bY=bX
aS:d2=int32(*_u8(a,uint32(R+8)))
if d2!=0{goto aT
}
an=am
aU:b1=bY-1
if b1!=0{am=an
R=R+(32-d0<<2&16)
bY=b1
goto aS
}
b2=an
goto ar
aT:d3= *_i32(a,uint32(R))
d4=base.I32_div_s(af+d3,int32(7))
bZ=b+d4
b0= *_i32(a,uint32(bZ))
*_i32(a,uint32(bZ))=b0+1
an=am+base.B2i32(b0==0)
goto aU
an:c=e
d=f|1
goto a
al:eb= *_i32(a,uint32(h-12))
if eb==1{c=e
d=f
goto a
}
goto am
U:ee= *_i32(a,uint32(l1)+100)
cd=D
w=ee
ce=0
aV:ef= *_i32(a,uint32(w))
cf=b+ef<<2
cg= *_i32(a,uint32(cf))
*_i32(a,uint32(cf))=cg+1
ch=cd+base.B2i32(cg==0)
ci= *_i32(a,uint32(w+4))
if ci!=0{goto aW
}
aq=ch
aX:cl= *_i32(a,uint32(w+8))
if cl!=0{goto aY
}
ar=aq
aZ:co= *_i32(a,uint32(w+12))
if co!=0{goto a0
}
as=ar
a1:cr=ce+1
eg= *_i32(a,uint32(l1)+92)
if uint32(cr)<uint32(eg){cd=as
w=w+16
ce=cr
goto aV
}
cs=as
goto V
aW:cj=b+ci<<2
ck= *_i32(a,uint32(cj))
*_i32(a,uint32(cj))=ck+1
aq=ch+base.B2i32(ck==0)
goto aX
aY:cm=b+cl<<2
cn= *_i32(a,uint32(cm))
*_i32(a,uint32(cm))=cn+1
ar=aq+base.B2i32(cn==0)
goto aZ
a0:cp=b+co<<2
cq= *_i32(a,uint32(cp))
*_i32(a,uint32(cp))=cq+1
as=ar+base.B2i32(cq==0)
goto a1
W: *_i32(a,uint32(F))=x+au
j=au
goto Z
X:av=cu
goto Y
aa:base.MemoryFill(m,j,int32(0),x)
goto ab
ac:aE= -1
*_i64(a,uint32(j)+24)=aE
cx=0
*_i32(a,uint32(j)+20)=cx
dp=0
*_i64(a,uint32(j)+4)=dp
*_i64(a,uint32(j)+32)=aE
*_i64(a,uint32(j)+40)=aE
*_i64(a,uint32(j)+12)=dp
*_i32(a,uint32(j))=j+48
aw=cx
goto ad
ae:W=aw
cA=0
goto ai
ag:if 0<=G{goto a2
}
a3:cz=G+1
p=j+cz*56
aF= -1
*_i64(a,uint32(p)+24)=aF
*_i64(a,uint32(p)+16)=0
*_i32(a,uint32(p)+4)=0
*_i64(a,uint32(p)+32)=aF
*_i64(a,uint32(p)+40)=aF
*_i32(a,uint32(p)+8)=T
*_i32(a,uint32(p))=p+48
V=cz
goto ah
a2:cy=j+G*56
ek= *_i32(a,uint32(cy)+8)
*_i32(a,uint32(cy)+12)=T-ek
goto a3
aj:l=0
a4:g=j+l*56
ay= *_i32(a,uint32(g)+12)
if ay==0{goto a5
}
z= *_i32(a,uint32(l1)+68)
cD= *_i32(a,uint32(g)+8)
cE=28
n=z+cD*cE+ay*cE
cF=n-4
cG=int32(*_u8(a,uint32(cF)))
switch cG-42{case 0:goto a6
case 1,2,4,5,109,110,127,156,161,166:goto a7
default:case 20,66,69,119,121,155,159:goto b
case 35,83:goto a8
case 36,84:goto a9
case 65:goto ba
case 120:goto bb
case 145,146,153:goto bc
}
c2=1
*_i32(a,uint32(g)+16)=c2
e2= *_i32(a,uint32(g))
*_i32(a,uint32(e2))=l+c2
b:if W!=l{l=l+1
goto a4
}
goto ak
a5:cC=1
*_i32(a,uint32(g)+16)=cC
en= *_i32(a,uint32(g))
*_i32(a,uint32(en))=l+cC
goto b
bc:eJ=int32(*_u8(a,uint32(l1)+7))
if eJ&2!=0{goto bd
}
eL= *_i32(a,uint32(l1)+124)
eM= *_i32(a,uint32(n-20))
cO=eL+eM<<4
be:X= *_i32(a,uint32(cO))
eN= *_i32(a,uint32(X)+24)
if cG==195{goto bf
}
cP=2
bg:H=eN+cP
*_i32(a,uint32(g)+16)=H
eO=base.B2i32(uint32(H)<1073741824)
if eO==0{goto n
}
if uint32(H)<1073741824{goto bh
}
cQ=1073741824
bi:az=cQ<<2
Y=(az+4)& -8
I= *_i32(a,uint32(l0))
cR= *_i32(a,uint32(I)+4)
aA= *_i32(a,uint32(I))
if uint32(Y)<=uint32(cR-aA){goto bj
}
cS=Y+16
cT=cR-I
if uint32(cT)<uint32(cS){goto bk
}
aB=cT
bl:A=Fn11462(m,aB)
a=m.M
eP=m.ExcPending
if eP!=0{goto c
}
*_i32(a,uint32(A)+8)=I
*_i32(a,uint32(l0))=A
*_i32(a,uint32(A)+4)=A+aB
cU=A+16
*_i32(a,uint32(A))=cU+Y
J=cU
bm:cV=0
if az!=0{goto bn
}
bo:cW=n-28
*_i32(a,uint32(g))=J
cX= *_i32(a,uint32(X)+20)
if cX!=0{goto bp
}
c0=cV
bq:c1=J+c0<<2
eX= *_i32(a,uint32(n-12))
eY= *_i32(a,uint32(l1)+68)
eZ=base.I32_div_s(cW+eX-eY,int32(7))
e0= *_i32(a,uint32(b+eZ))
*_i32(a,uint32(c1))=e0
e1=int32(*_u8(a,uint32(cF)))
if e1==195{goto b
}
*_i32(a,uint32(c1+4))=l+1
goto b
bb: *_i32(a,uint32(g)+16)=2
eG= *_i32(a,uint32(n-24))
eH=base.I32_div_s(eG-z,int32(7))
eI= *_i32(a,uint32(b+eH))
cN= *_i32(a,uint32(g))
*_i32(a,uint32(cN)+4)=l+1
*_i32(a,uint32(cN))=eI
goto b
a8: *_i32(a,uint32(g)+16)=2
eD= *_i32(a,uint32(n-20))
eE=base.I32_div_s(eD-z,int32(7))
eF= *_i32(a,uint32(b+eE))
cM= *_i32(a,uint32(g))
*_i32(a,uint32(cM)+4)=l+1
*_i32(a,uint32(cM))=eF
goto b
a9: *_i32(a,uint32(g)+16)=2
eA= *_i32(a,uint32(n-12))
cK=28
eB=base.I32_div_s(eA+(ay+cD)*cK-cK,int32(7))
eC= *_i32(a,uint32(b+eB))
cL= *_i32(a,uint32(g))
*_i32(a,uint32(cL)+4)=l+1
*_i32(a,uint32(cL))=eC
goto b
ba:ev=int32(*_u8(a,uint32(n-12)))
if ev&1==0{goto br
}
cJ=1
*_i32(a,uint32(g)+16)=cJ
ez= *_i32(a,uint32(g))
*_i32(a,uint32(ez))=l+cJ
goto b
a7: *_i32(a,uint32(g)+16)=2
es= *_i32(a,uint32(n-20))
et=base.I32_div_s(es-z,int32(7))
eu= *_i32(a,uint32(b+et))
cH= *_i32(a,uint32(g))
*_i32(a,uint32(cH)+4)=l+1
*_i32(a,uint32(cH))=eu
goto b
a6: *_i32(a,uint32(g)+16)=1
eo= *_i32(a,uint32(g))
ep= *_i32(a,uint32(n-24))
eq=base.I32_div_s(ep-z,int32(7))
er= *_i32(a,uint32(b+eq))
*_i32(a,uint32(eo))=er
goto b
br: *_i32(a,uint32(g)+16)=2
ew= *_i32(a,uint32(n-20))
ex=base.I32_div_s(ew-z,int32(7))
ey= *_i32(a,uint32(b+ex))
cI= *_i32(a,uint32(g))
*_i32(a,uint32(cI)+4)=l+1
*_i32(a,uint32(cI))=ey
goto b
bd:eK= *_i32(a,uint32(n-20))
cO=eK
goto be
bf:cP=1
goto bg
bh:cQ=H
goto bi
bj: *_i32(a,uint32(I))=aA+Y
J=aA
goto bm
bk:aB=cS
goto bl
bn:base.MemoryFill(m,J,int32(0),az)
goto bo
bp:eQ= *_i32(a,uint32(X)+8)
eR= *_i32(a,uint32(X)+16)
Z=eR
aa=cV
cY=cX
bs:eS=int32(*_u8(a,uint32(Z+8)))
if eS!=0{goto bt
}
aC=aa
bu:cZ=cY-1
if cZ!=0{Z=32-eQ<<2&16+Z
aa=aC
cY=cZ
goto bs
}
c0=aC
goto bq
bt:eT= *_i32(a,uint32(Z))
eU= *_i32(a,uint32(l1)+68)
eV=base.I32_div_s(cW+eT-eU,int32(7))
eW= *_i32(a,uint32(b+eV))
*_i32(a,uint32(J+aa<<2))=eW
aC=aa+1
goto bu
}
func Fn17299(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var l,c0,c1,c2,t,c3,c4,c5,bc,c6,c7,bd,c8,c9,da,db int32
var dc,dd,de,y,df,z,ab,dg,be,ac,bf,ad,ae,af,dh,bg int32
var di,ag,A,bh,bi,bj,ah,bk,bl,ai,aj,bm,bn,ak,al,bo int32
var am,an,bp,ao,ap,bq,br,bs,bt,bu,bv,bw,bx,dj,aq,by int32
var bz,ar,bA,as,at,bB,au,av,bC,aw,ax,bD,bE,h,B,dk int32
var dl,dm,bF,bG,dn,do,dp,bH,dq,d,dr,i,ds,C,dt,du int32
var dv,b,dw,ay,dx,c,bI,bJ,D,E,dy,dz,n,o,g,az int32
var bK,aA,bL,u,v,bM,bN,aB,bO,bP,aC,bQ,bR,bS,bT,bU int32
var F,dA,bV,aD,bW,aE,bX,aF,bY,bZ,b0,b1,b2,G,b3,dB int32
var H,b4,b5,aG,aH,I,b6,b7,dC,J,b8,b9,dD,K,ca,cb int32
var cc,cd,w,ce,dE,L,cf,aI,aJ,N,cg,ch,dF,O,ci,cj int32
var dG,P,ck,cl,cm,j,cn,dH,dI,co,p,dJ,dK,x,dL,dM int32
var aK,aL,cp,aM,dN,dO,dP,dQ,aN,dR,q,dS,dT,dU,aO,aP int32
var dV,cq,cr,cs,ct,Q,aQ,R,aR,S,dW,T,cu,dX,cv,dY int32
var aS,dZ,cw,cx,cy,aT,aU,cz,d0,cA,cB,d1,d2,aV,cC,cD int32
var cE,k,aW,aX,cF,d3,d4,d5,aY,U,cG,V,r,W,X,aZ int32
var cH,d6,d7,d8,Y,a0,a1,cI,cJ,cK,cL,cM,a2,d9,ea,cN int32
var cO,eb,ec,cP,ed,ee,ef,cQ,eg,eh,e,f,a3,a4,ei,cR int32
var cS,ej,cT,a5,ek,Z,cU,aa,a6,a7,cV,cW,el,em,a8,a9 int32
var ba,cX,en,eo,bb,ep,eq,cY,cZ,s int32
l=0
c0=m.G0
c1=m.G4
if c0-c1<65536{goto u
}
c2=m.G0
t=c2-128
m.G0=t
c3= *_i32(a,uint32(l3)+4)
if c3<=0{goto v
}
c4= *_i32(a,uint32(l3))
c5= *_i32(a,uint32(c4))
bc=c5&1
w:if bc==0{goto x
}
c9= *_i32(a,uint32(l3)+4)
if 2097151<c9{goto f
}
da= *_i32(a,uint32(l2)+16)
if da&4!=0{goto g
}
db= *_i32(a,uint32(l1)+16)
if db&4!=0{goto g
}
dc= *_i32(a,uint32(l3)+16)
if dc&4==0{goto f
}
g:dd=Fn17300(m,l0,l1,l2,l3,l4,l5)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd==0{s=l
goto d
}
y= *_i32(a,uint32(l0)+4)
if 0<y{goto y
}
bf=y
z:if bf==0{goto A
}
B:s=1
d:m.G0=t+128
return s
u:base.Wasm_trap_unreachable()
for{}
v:bc=0
goto w
x:Fn17928(m)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
Fn17929(m,9124600,327,8478733)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
bd=0
Fn17930(m,3,102,bd,bd)
a=m.M
c8=m.ExcPending
if c8==0{s=l
goto d
}
a:return 0
f:ad=0
ae= *_i32(a,uint32(l2)+4)
af=ae-1
dh=int32(*_u8(a,uint32(l2)+16))
if dh&4!=0{goto C
}
if ae==0{goto D
}
dj= *_i32(a,uint32(l2))
aq= *_i32(a,uint32(dj+af<<2))
by=0
bz=16
ar=int32(uint32(aq)>>(uint(bz)%32))
if ar!=0{goto E
}
bA=by
F:if ar!=0{goto G
}
as=aq
H:at=int32(uint32(as)>>8)
if at!=0{goto I
}
bB=0
J:if at!=0{goto K
}
au=as
L:av=int32(uint32(au)>>4)
if av!=0{goto M
}
bC=0
N:if av!=0{goto O
}
aw=au
P:ax=int32(uint32(aw)>>2)
if ax!=0{goto Q
}
bD=0
R:if ax!=0{goto S
}
bE=aw
T:h=af<<5|base.B2i32(aq!=by)|bA|bB|bC|bD+base.B2i32(1<uint32(bE))
h:if h==0{goto U
}
Fn17286(m,l4)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
bH=Fn17288(m,l4)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
d=Fn17288(m,l4)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
i=Fn17288(m,l4)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*_i32(a,uint32(t))=i
if i==0{e=l
f=l
goto b
}
if l5==0{goto V
}
b=l5
W:dw= *_i32(a,uint32(l1)+12)
if dw==0{goto X
}
Y:dH=Fn17352(m,i,l1,l3,l4)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if dH!=0{co=i
goto i
}
e=0
f=b
b:if l5!=0{cR=e
goto Z
}
a3=e
a4=f
j:Fn17373(m,a4)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
cR=a3
Z:if l4!=0{goto aa
}
k:s=cR
goto d
y:df= *_i32(a,uint32(l0))
z=y
ab=df+y<<2-4
ab:dg= *_i32(a,uint32(ab))
if dg!=0{ac=z
goto ac
}
be=1
if be<z{z=z-be
ab=ab-4
goto ab
}
ac=0
ac: *_i32(a,uint32(l0)+4)=ac
bf=ac
goto z
A: *_i32(a,uint32(l0)+12)=0
goto B
C:bg= *_i32(a,uint32(l2)+8)
if 0<bg{goto ad
}
bw=ad
ae:if ae!=0{goto af
}
bx=0
ag:h=bx
goto h
ad:di= *_i32(a,uint32(l2))
ag=di
A=af
bh=ad
bi=bg
bj=ad
ah:if A!=0{goto ai
}
ah= -1
aj:bk=0
bl=16
ai= *_i32(a,uint32(ag))
aj=int32(uint32(ai)>>(uint(bl)%32))
if aj!=0{goto ak
}
bm=bk
al:bn=0
if aj!=0{goto am
}
ak=ai
an:al=int32(uint32(ak)>>8)
if al!=0{goto ao
}
bo=bn
ap:if al!=0{goto aq
}
am=ak
ar:an=int32(uint32(am)>>4)
if an!=0{goto as
}
bp=0
at:if an!=0{goto au
}
ao=am
av:ap=int32(uint32(ao)>>2)
if ap!=0{goto aw
}
bq=0
ax:if ap!=0{goto ay
}
br=ao
az:if A!=0{goto aA
}
bs=bm|base.B2i32(ai!=bn)|bo|bp|bq+base.B2i32(1<uint32(br))
aB:bt=(ah^-1)&32+bh+bs
bu=1
bv=bi-bu
if bv!=0{ag=ag+4
A=A-bu
bh=bt
bi=bv
bj=ah
goto ah
}
bw=bt
goto ae
ai:ah=bj
goto aj
ak:bm=bl
goto al
am:ak=aj
goto an
ao:bo=8
goto ap
aq:am=al
goto ar
as:bp=4
goto at
au:ao=an
goto av
aw:bq=2
goto ax
ay:br=ap
goto az
aA:bs=bk
goto aB
af:bx=bw
goto ag
D:h=0
goto h
E:bA=bz
goto F
G:as=ar
goto H
I:bB=8
goto J
K:au=at
goto L
M:bC=4
goto N
O:aw=av
goto P
Q:bD=2
goto R
S:bE=ax
goto T
U:B=1
dk= *_i32(a,uint32(l3)+4)
if dk==B{goto aC
}
aD:bF=0
aE:if bF!=0{goto aF
}
dn=Fn17316(m,l0,1)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
s=dn
goto d
aC:dl= *_i32(a,uint32(l3))
dm= *_i32(a,uint32(dl))
if dm==B{bF=B
goto aE
}
goto aD
aF:bG=0
*_i32(a,uint32(l0)+4)=bG
*_i32(a,uint32(l0)+12)=bG
s=B
goto d
V:C=Fn17372(m)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if C==0{goto aG
}
du=Fn17374(m,C,l3,l4)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if du==0{a3=l
a4=C
goto j
}
b=C
goto W
aG:a3=l
a4=0
goto j
i:p=0
dJ=Fn17371(m,i,co,b,l4)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if dJ==0{e=p
f=b
goto b
}
if 671<h{x=6
goto e
}
if 239<h{x=5
goto e
}
if 79<h{x=4
goto e
}
if h<24{aN=1
goto aH
}
x=3
e:dL=Fn17367(m,bH,i,i,b,l4)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if dL==0{e=p
f=b
goto b
}
aK=t
aL=2
aI:cp=aK+4
aM=Fn17288(m,l4)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
*_i32(a,uint32(cp))=aM
if aM==0{e=p
f=b
goto b
}
dO= *_i32(a,uint32(aK))
dP=Fn17367(m,aM,dO,bH,b,l4)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if dP==0{e=p
f=b
goto b
}
if int32(uint32(aL)>>(uint(x-1)%32))==0{aK=cp
aL=aL+1
goto aI
}
aN=x
aH:dR= *_i32(a,uint32(l3))
q= *_i32(a,uint32(l3)+4)
dS= *_i32(a,uint32(dR+q<<2-4))
if dS<0{goto aJ
}
d1=Fn17371(m,d,24142280,b,l4)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if d1==0{e=p
f=b
goto b
}
aK:aV=h-1
cC=0
aL:cD=1
cE=cC&cD
k=aV
aW=aV-cD
aM:aX=0
if k<aX{aY=aX
goto l
}
cF=int32(uint32(k)>>5)
d3= *_i32(a,uint32(l2)+4)
if d3<=cF{aY=aX
goto l
}
d4= *_i32(a,uint32(l2))
d5= *_i32(a,uint32(d4+cF<<2))
aY=int32(uint32(d5)>>(uint(k)%32))&1
l:if aY!=0{goto aN
}
if cE==0{goto m
}
d9=Fn17367(m,d,d,d,b,l4)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if d9!=0{goto m
}
e=0
f=b
goto b
X:ay=0
dx=m.G0
c=dx-16
if l3!=0{goto aO
}
bI=ay
aP:if bI==0{goto aQ
}
D= *_i32(a,uint32(l3))
E= *_i32(a,uint32(l1))
dy=int32(*_u8(a,uint32(l1)+16))
if dy&4==0{goto aR
}
aS:n= *_i32(a,uint32(l1)+4)
o= *_i32(a,uint32(l3)+4)
if n<o{goto aT
}
g=o
aU:if g<=0{G=ay
goto aV
}
az=E
bK=ay
aA=D
bL=g
aW:u= *_i32(a,uint32(az))
v= *_i32(a,uint32(aA))
bM=u^v
bN=31
aB=(u-v^v|bM^u)>>(uint(bN)%32)
*_i32(a,uint32(c)+12)=aB
bO= -1
bP=aB^bO
*_i32(a,uint32(c)+12)=bP
aC=(v^(u^(v-u)|bM))>>(uint(bN)%32)
*_i32(a,uint32(c)+12)=aC
bQ=aC^bO
*_i32(a,uint32(c)+12)=bQ
bR=1
bS=bQ&(aB|bK&bP)|aC&bR
bT=4
bU=bL-bR
if bU!=0{az=az+bT
bK=bS
aA=aA+bT
bL=bU
goto aW
}
G=bS
aV:if n<=o{w=G
goto n
}
b3=n-g
if b3&1!=0{goto aX
}
aG=G
aH=g
aY:if b3==1{w=aG
goto n
}
I=E+aH<<2
b6=n-aH
b7=aG
aZ:dC= *_i32(a,uint32(I))
if dC!=0{goto a0
}
J= -1
a1: *_i32(a,uint32(c)+12)=J
b8= -1
b9=J^b8
*_i32(a,uint32(c)+12)=b9
dD= *_i32(a,uint32(I+4))
if dD!=0{goto a2
}
K=b8
a3: *_i32(a,uint32(c)+12)=K
ca=K^ -1
*_i32(a,uint32(c)+12)=ca
cb=1
cc=ca&cb|K&(b9&cb|b7&J)
cd=b6-2
if cd!=0{I=I+8
b6=cd
b7=cc
goto aZ
}
w=cc
n:if o<=n{j=w
goto c
}
ce=o-g
if ce&1!=0{goto a4
}
aI=w
aJ=g
a5:if ce==1{j=aI
goto c
}
N=D+aJ<<2
cg=o-aJ
ch=aI
a6:dF= *_i32(a,uint32(N))
if dF!=0{goto a7
}
O= -1
a8: *_i32(a,uint32(c)+12)=O
ci= -1
cj=O^ci
*_i32(a,uint32(c)+12)=cj
dG= *_i32(a,uint32(N+4))
if dG!=0{goto a9
}
P=ci
ba: *_i32(a,uint32(c)+12)=P
ck=P^ -1
*_i32(a,uint32(c)+12)=ck
cl=ck|P&(cj|ch&O)
cm=cg-2
if cm!=0{N=N+8
cg=cm
ch=cl
goto a6
}
j=cl
c:cn=j
bb:if cn<0{co=l1
goto i
}
goto Y
aO:bI=l1
goto aP
aQ:bJ=0
cn=base.B2i32(l3==bJ)-base.B2i32(l1==bJ)
goto bb
bc:F= *_i32(a,uint32(l1)+4)
dA= *_i32(a,uint32(l3)+4)
bV=F-dA
if bV!=0{j=bV
goto c
}
aD=0
if F<=aD{j=aD
goto c
}
bW=F<<2-4
aE=bW+D
bX=F+1
aF=E+bW
bd:bY= *_i32(a,uint32(aF))
bZ= *_i32(a,uint32(aE))
if bY==bZ{goto be
}
if uint32(bZ)<uint32(bY){goto bf
}
b2= -1
bg:j=b2
goto c
aR:dz=int32(*_u8(a,uint32(l3)+16))
if dz&4==0{goto bc
}
goto aS
aT:g=n
goto aU
be:b0=4
b1=bX-1
if 2<=b1{aE=aE-b0
bX=b1
aF=aF-b0
goto bd
}
j=aD
goto c
bf:b2=1
goto bg
aX:dB= *_i32(a,uint32(E+g<<2))
if dB!=0{goto bh
}
H= -1
bi: *_i32(a,uint32(c)+12)=H
b4=H^ -1
*_i32(a,uint32(c)+12)=b4
b5=1
aG=b4&b5|H&G
aH=g+b5
goto aY
bh:H=0
goto bi
a0:J=0
goto a1
a2:K=0
goto a3
a4:dE= *_i32(a,uint32(D+g<<2))
if dE!=0{goto bj
}
L= -1
bk: *_i32(a,uint32(c)+12)=L
cf=L^ -1
*_i32(a,uint32(c)+12)=cf
aI=cf|L&w
aJ=g+1
goto a5
bj:L=0
goto bk
a7:O=0
goto a8
a9:P=0
goto ba
aJ:dT=Fn17313(m,d,q)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if dT==0{e=p
f=b
goto b
}
aO= *_i32(a,uint32(d))
aP= *_i32(a,uint32(l3))
dV= *_i32(a,uint32(aP))
*_i32(a,uint32(aO))=0-dV
if q<2{goto o
}
cq=q-1
cr=3
cs=cq&cr
if uint32(cr)<=uint32(q-2){goto bl
}
cx=1
bm:cy=cx<<2
aT=aP+cy
aU=cy+aO
cz=cs
bn:d0= *_i32(a,uint32(aT))
*_i32(a,uint32(aU))=d0^ -1
cA=4
cB=cz-1
if cB!=0{aT=aT+cA
aU=aU+cA
cz=cB
goto bn
}
o: *_i32(a,uint32(d)+4)=q
goto aK
bl:ct=0
Q=ct
aQ=ct
bo:R=Q+aO
aR=4
S=Q+aP
dW= *_i32(a,uint32(S+aR))
T= -1
*_i32(a,uint32(R+aR))=dW^T
cu=8
dX= *_i32(a,uint32(S+cu))
*_i32(a,uint32(R+cu))=dX^T
cv=12
dY= *_i32(a,uint32(S+cv))
*_i32(a,uint32(R+cv))=dY^T
aS=16
dZ= *_i32(a,uint32(S+aS))
*_i32(a,uint32(R+aS))=dZ^T
cw=aQ+aR
if cq&-4!=cw{Q=Q+aS
aQ=cw
goto bo
}
if cs==0{goto o
}
cx=aQ+5
goto bm
bp:eg=Fn17369(m,l0,d,b,l4)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
e=base.B2i32(eg!=0)
f=b
goto b
p:goto bp
q:ed= *_i32(a,uint32(t+cM<<2))
ee=Fn17367(m,d,d,ed,b,l4)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if ee==0{goto bq
}
cQ=k+(a2^ -1)
if 0<=cQ{aV=cQ
cC=1
goto aL
}
goto p
br:cO=a2+1
bs:eb=Fn17367(m,d,d,d,b,l4)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if eb!=0{goto bt
}
e=0
f=b
goto b
aN:U=0
if base.B2i32(uint32(aN)<2)==U{goto bu
}
cM=U
a2=U
bv:if cE==0{goto q
}
goto br
bu:cG=1
V=cG
r=aW
W=U
X=cG
bw:if 0<=r{goto bx
}
cK=W
cL=X
by:cM=cL>>1
a2=cK
goto bv
bx:aZ=0
if r<aZ{Y=aZ
goto r
}
cH=int32(uint32(r)>>5)
d6= *_i32(a,uint32(l2)+4)
if d6<=cH{Y=aZ
goto r
}
d7= *_i32(a,uint32(l2))
d8= *_i32(a,uint32(d7+cH<<2))
Y=int32(uint32(d8)>>(uint(r)%32))&1
r:if Y!=0{goto bz
}
a0=X
bA:if Y!=0{goto bB
}
a1=W
bC:cI=1
cJ=V+cI
if aN!=cJ{V=cJ
r=r-cI
W=a1
X=a0
goto bw
}
cK=a1
cL=a0
goto by
bz:a0=int32(int64(X<<(uint(V-W)%32))|int64(int32(1)))
goto bA
bB:a1=V
goto bC
m:cN=1
if k!=0{k=k-cN
aW=aW-cN
goto aM
}
goto p
bt:cP=cO-1
if cP!=0{cO=cP
goto bs
}
goto q
bq:e=0
f=b
goto b
aa:cS= *_i32(a,uint32(l4)+36)
if cS!=0{goto bD
}
ej= *_i32(a,uint32(l4)+24)
cT=ej-1
*_i32(a,uint32(l4)+24)=cT
a5= *_i32(a,uint32(l4)+32)
ek= *_i32(a,uint32(l4)+20)
Z= *_i32(a,uint32(ek+cT<<2))
if uint32(a5)<=uint32(Z){goto s
}
cU= *_i32(a,uint32(l4)+12)
aa=a5-Z
*_i32(a,uint32(l4)+12)=cU-aa
a6=1
a7=(cU-a6)&15
if aa&a6==0{a8=aa
a9=a7
goto t
}
cV=1
cW=aa-cV
if a7!=0{a8=cW
a9=a7-cV
goto t
}
el= *_i32(a,uint32(l4)+4)
em= *_i32(a,uint32(el)+320)
*_i32(a,uint32(l4)+4)=em
a8=cW
a9=15
t:if a5==Z+a6{goto s
}
ba=a9
cX=a8
bE:if ba==0{goto bF
}
bb=ba-1
bG:if bb!=0{goto bH
}
ep= *_i32(a,uint32(l4)+4)
eq= *_i32(a,uint32(ep)+320)
*_i32(a,uint32(l4)+4)=eq
cY=15
bI:cZ=cX-2
if cZ!=0{ba=cY
cX=cZ
goto bE
}
s: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=Z
goto k
bD: *_i32(a,uint32(l4)+36)=cS-1
goto k
bF:en= *_i32(a,uint32(l4)+4)
eo= *_i32(a,uint32(en)+320)
*_i32(a,uint32(l4)+4)=eo
bb=15
goto bG
bH:cY=bb-1
goto bI
}
func Fn17300(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,dO,c,dP,dQ,dR,bo,dS,dT,bp,dU,e,dV,dW,v,R int32
var dX,dY,dZ,bq,br,d0,d1,d2,S,d3,d4,d5,s,d6,ar,d7 int32
var f,bs,bt,T,U,d8,d9,w,x,p,as,bu,at,bv,H,I int32
var bw,bx,au,by,bz,av,bA,bB,bC,bD,bE,V,ea,bF,aw,bG int32
var ax,bH,ay,bI,bJ,bK,bL,bM,W,bN,eb,X,bO,bP,az,aA int32
var Y,bQ,bR,ec,Z,bS,bT,ed,aa,bU,bV,bW,bX,J,bY,ee int32
var ab,bZ,aB,aC,ac,b0,b1,ef,ad,b2,b3,eg,ae,b4,b5,b6 int32
var t,b7,aD,eh,ei,ej,b8,b9,o,ca,cb,b,cc,g,cd,ce int32
var aE,ek,h,q,r,cf,i,aF,aG,aH,aI,af,el,em,cg,ch int32
var ci,ag,aJ,ah,ai,cj,en,aj,eo,ep,ck,eq,cl,cm,cn,aK int32
var aL,co,er,cp,cq,es,et,u,eu,ev,cr,y,cs,ct,cu,aM int32
var aN,z,A,cv,ew,cw,ex,ey,ez,aO,cx,cy,aP,aQ,aR,cz int32
var eA,cA,cB,K,cC,cD,aS,B,C,cE,cF,eB,cG,eC,eD,eE int32
var cH,aT,cI,cJ,aU,aV,aW,cK,eF,cL,cM,eG,eH,cN,L,cO int32
var cP,cQ,cR,aX,D,E,cS,cT,eI,cU,eJ,eK,eL,cV,aY,cW int32
var cX,aZ,a0,a1,cY,eM,cZ,c0,c1,c2,a2,c3,ak,a3,c4,eN int32
var eO,c5,N,c6,c7,c8,F,G,c9,da,eP,db,eQ,eR,eS,dc int32
var a4,dd,de,df,a5,a6,dg,eT,dh,di,dj,dk,eU,dl,al,dm int32
var am,dn,do,dp,a7,dq,dr,eV,O,ds,eW,eX,a8,eY,eZ,dt int32
var a9,e0,e1,du,an,dv,ao,dw,dx,dy,ba,dz,dA,e2,P,e3 int32
var e4,dB,e5,e6,j,k,l,n,bb,bc,bd,be,bf,e7,dC,bg int32
var dD,dE,e8,e9,dF,fa,dG,bh,fb,ap,dH,aq,bi,bj,dI,dJ int32
var fc,fd,bk,bl,bm,dK,fe,ff,bn,fg,fh,dL,dM,Q int32
var dN int64
d=0
dO=m.G0
c=dO-48
m.G0=c
dP= *_i32(a,uint32(l3)+4)
if dP<=d{goto v
}
dQ= *_i32(a,uint32(l3))
dR= *_i32(a,uint32(dQ))
bo=dR&1
w:if bo==0{goto x
}
e= *_i32(a,uint32(l3)+4)
if 2097152<=e{goto y
}
v= *_i32(a,uint32(l2)+4)
if v==0{goto z
}
Fn17286(m,l4)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
if l5!=0{s=l5
goto h
}
S=Fn17372(m)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if S==0{goto A
}
d4=Fn17374(m,S,l3,l4)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if d4!=0{s=S
goto h
}
bb=S
bc=d
bd=d
be=d
bf=d
i:Fn17373(m,bb)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
dC=bc
bg=bd
dD=be
dE=bf
B:if bg!=0{goto C
}
D:if l4!=0{goto E
}
j:Q=dC
d:m.G0=c+48
return Q
v:bo=0
goto w
x:Fn17928(m)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Fn17929(m,9124600,622,8689714)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
bp=0
Fn17930(m,3,102,bp,bp)
a=m.M
dU=m.ExcPending
if dU==0{Q=d
goto d
}
a:return 0
y:dV=Fn17299(m,l0,l1,l2,l3,l4,l5)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
Q=dV
goto d
z:R=1
dX= *_i32(a,uint32(l3)+4)
if dX==R{goto F
}
G:bq=0
H:if bq!=0{goto I
}
d0=Fn17316(m,l0,1)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
Q=d0
goto d
F:dY= *_i32(a,uint32(l3))
dZ= *_i32(a,uint32(dY))
if dZ==R{bq=R
goto H
}
goto G
I:br=0
*_i32(a,uint32(l0)+4)=br
*_i32(a,uint32(l0)+12)=br
Q=R
goto d
h:d6= *_i32(a,uint32(l1)+12)
if d6!=0{goto k
}
ar=0
d7=m.G0
f=d7-16
if l3!=0{goto J
}
bs=ar
K:if bs==0{goto L
}
T= *_i32(a,uint32(l3))
U= *_i32(a,uint32(l1))
d8=int32(*_u8(a,uint32(l1)+16))
if d8&4==0{goto M
}
N:w= *_i32(a,uint32(l1)+4)
x= *_i32(a,uint32(l3)+4)
if w<x{goto O
}
p=x
P:if p<=0{W=ar
goto Q
}
as=U
bu=ar
at=T
bv=p
R:H= *_i32(a,uint32(as))
I= *_i32(a,uint32(at))
bw=H^I
bx=31
au=(H-I^I|bw^H)>>(uint(bx)%32)
*_i32(a,uint32(f)+12)=au
by= -1
bz=au^by
*_i32(a,uint32(f)+12)=bz
av=(I^(H^(I-H)|bw))>>(uint(bx)%32)
*_i32(a,uint32(f)+12)=av
bA=av^by
*_i32(a,uint32(f)+12)=bA
bB=1
bC=bA&(au|bu&bz)|av&bB
bD=4
bE=bv-bB
if bE!=0{as=as+bD
bu=bC
at=at+bD
bv=bE
goto R
}
W=bC
Q:if w<=x{J=W
goto l
}
bN=w-p
if bN&1!=0{goto S
}
az=W
aA=p
T:if bN==1{J=az
goto l
}
Y=U+aA<<2
bQ=w-aA
bR=az
U:ec= *_i32(a,uint32(Y))
if ec!=0{goto V
}
Z= -1
W: *_i32(a,uint32(f)+12)=Z
bS= -1
bT=Z^bS
*_i32(a,uint32(f)+12)=bT
ed= *_i32(a,uint32(Y+4))
if ed!=0{goto X
}
aa=bS
Y: *_i32(a,uint32(f)+12)=aa
bU=aa^ -1
*_i32(a,uint32(f)+12)=bU
bV=1
bW=bU&bV|aa&(bT&bV|bR&Z)
bX=bQ-2
if bX!=0{Y=Y+8
bQ=bX
bR=bW
goto U
}
J=bW
l:if x<=w{t=J
goto c
}
bY=x-p
if bY&1!=0{goto Z
}
aB=J
aC=p
aa:if bY==1{t=aB
goto c
}
ac=T+aC<<2
b0=x-aC
b1=aB
ab:ef= *_i32(a,uint32(ac))
if ef!=0{goto ac
}
ad= -1
ad: *_i32(a,uint32(f)+12)=ad
b2= -1
b3=ad^b2
*_i32(a,uint32(f)+12)=b3
eg= *_i32(a,uint32(ac+4))
if eg!=0{goto ae
}
ae=b2
af: *_i32(a,uint32(f)+12)=ae
b4=ae^ -1
*_i32(a,uint32(f)+12)=b4
b5=b4|ae&(b3|b1&ad)
b6=b0-2
if b6!=0{ac=ac+8
b0=b6
b1=b5
goto ab
}
t=b5
c:b7=t
ag:if 0<=b7{goto k
}
b8=l1
ah:if 29<v{o=6
goto g
}
if 9<v{o=5
goto g
}
if 2<v{o=4
goto g
}
if v<=0{goto ai
}
b9=3
aj:o=b9
g:ca=1
cb=e<<(uint(ca)%32)
b=ca<<(uint(o)%32)
if b<cb{goto ak
}
cc=b
al:g=int32(int64(e<<(uint(o)%32))+int64(cc))<<2
cd=g- -64
if g<=3071{goto am
}
aE=Fn18826(m,cd,9124600,730)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if aE!=0{h=aE
q=aE
goto m
}
j=d
k=d
l=g
n=0
b:if l5!=0{dC=j
bg=k
dD=l
dE=n
goto B
}
bb=s
bc=j
bd=k
be=l
bf=n
goto i
A:bb=0
bc=d
bd=d
be=d
bf=d
goto i
k:aD=Fn17288(m,l4)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if aD==0{j=d
k=d
l=d
n=d
goto b
}
ei=Fn17352(m,aD,l1,l3,l4)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if ei==0{j=d
k=d
l=d
n=d
goto b
}
b8=aD
goto ah
J:bs=l1
goto K
L:bt=0
b7=base.B2i32(l3==bt)-base.B2i32(l1==bt)
goto ag
an:V= *_i32(a,uint32(l1)+4)
ea= *_i32(a,uint32(l3)+4)
bF=V-ea
if bF!=0{t=bF
goto c
}
aw=0
if V<=aw{t=aw
goto c
}
bG=V<<2-4
ax=bG+T
bH=V+1
ay=U+bG
ao:bI= *_i32(a,uint32(ay))
bJ= *_i32(a,uint32(ax))
if bI==bJ{goto ap
}
if uint32(bJ)<uint32(bI){goto aq
}
bM= -1
ar:t=bM
goto c
M:d9=int32(*_u8(a,uint32(l3)+16))
if d9&4==0{goto an
}
goto N
O:p=w
goto P
ap:bK=4
bL=bH-1
if 2<=bL{ax=ax-bK
bH=bL
ay=ay-bK
goto ao
}
t=aw
goto c
aq:bM=1
goto ar
S:eb= *_i32(a,uint32(U+p<<2))
if eb!=0{goto as
}
X= -1
at: *_i32(a,uint32(f)+12)=X
bO=X^ -1
*_i32(a,uint32(f)+12)=bO
bP=1
az=bO&bP|X&W
aA=p+bP
goto T
as:X=0
goto at
V:Z=0
goto W
X:aa=0
goto Y
Z:ee= *_i32(a,uint32(T+p<<2))
if ee!=0{goto au
}
ab= -1
av: *_i32(a,uint32(f)+12)=ab
bZ=ab^ -1
*_i32(a,uint32(f)+12)=bZ
aB=bZ|ab&J
aC=p+1
goto aa
au:ab=0
goto av
ac:ad=0
goto ad
ae:ae=0
goto af
ai:b9=1
goto aj
ak:cc=cb
goto al
m:r=h&63
cf=64-r
i=h+cf
if g!=0{goto aw
}
ax:aF=0
*_i32(a,uint32(c)+12)=aF
*_i32(a,uint32(c)+32)=aF
*_i32(a,uint32(c)+16)=e
*_i32(a,uint32(c)+36)=e
dN=8589934592
*_i64(a,uint32(c)+20)=dN
*_i64(a,uint32(c)+40)=dN
aG=e<<2
aH=aG<<(uint(o)%32)
aI=int32(int64(i)+int64(aH))
*_i32(a,uint32(c)+28)=aI
*_i32(a,uint32(c)+8)=aG+aI
af= *_i32(a,uint32(l3))
el= *_i32(a,uint32(af+aG-4))
if el<aF{goto ay
}
es=Fn17371(m,c+28,24142280,s,l4)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if es!=0{goto n
}
j=0
k=i
l=g
n=q
goto b
am:ce=c-(cd+15)&-16
m.G0=ce
h=ce
q=d
goto m
aw:base.MemoryFill(m,i,int32(0),g)
goto ax
n:u=0
eu=Fn17371(m,c+8,b8,s,l4)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if eu==0{j=u
k=i
l=g
n=q
goto b
}
cr= *_i32(a,uint32(c)+32)
if e<cr{goto az
}
y=cr
aA:if y<=0{goto o
}
cs=y&3
ct=0
cu= *_i32(a,uint32(c)+28)
if 4<=uint32(y){goto aB
}
cx=ct
cy=d
aC:aP=2
aQ=cu+cx<<(uint(aP)%32)
aR=cy<<(uint(aP)%32)-r+h- -64
cz=cs
aD:eA= *_i32(a,uint32(aQ))
*_i32(a,uint32(aR))=eA
cA=cz-1
if cA!=0{aQ=aQ+4
aR=aR+b<<(uint(aP)%32)
cz=cA
goto aD
}
o:cB= *_i32(a,uint32(c)+12)
if e<cB{goto aE
}
K=cB
aF:if K<=0{goto p
}
cC=K&3
cD= *_i32(a,uint32(c)+8)
if uint32(K)<4{goto aG
}
aS=68
B=h-r
C=cD
cE=0
cF=1
aH:eB= *_i32(a,uint32(C))
*_i32(a,uint32(B+68))=eB
cG=4
eC= *_i32(a,uint32(C+cG))
*_i32(a,uint32(B+(b<<2+aS)))=eC
eD= *_i32(a,uint32(C+8))
*_i32(a,uint32(B+(b<<3+aS)))=eD
eE= *_i32(a,uint32(C+12))
*_i32(a,uint32(B+(b*12+aS)))=eE
cH=int32(int64(int32(int64(int32(int64(int32(int64(b)+int64(cF)))+int64(b)))+int64(b)))+int64(b))
aT=cE+cG
if K&2147483644!=aT{B=B+b<<4
C=C+16
cE=aT
cF=cH
goto aH
}
if cC==0{goto p
}
cI=aT
cJ=cH
aI:aU=2
aV=cD+cI<<(uint(aU)%32)
aW=cJ<<(uint(aU)%32)-r+h- -64
cK=cC
aJ:eF= *_i32(a,uint32(aV))
*_i32(a,uint32(aW))=eF
cL=cK-1
if cL!=0{aV=aV+4
aW=aW+b<<(uint(aU)%32)
cK=cL
goto aJ
}
p:if 2<=uint32(o){goto aK
}
aL:dj=v<<5
dk=1
eU=base.I32_rem_s(dj-dk,o)
dl=eU+dk
al=dj-dl
dm=0
am=base.I32_div_s(al,int32(32))
if al< -31{O=dm
goto e
}
dn= *_i32(a,uint32(l2)+4)
if dn<=am{O=dm
goto e
}
do= *_i32(a,uint32(l2))
dp= *_i32(a,uint32(do+am<<2))
a7=al-am<<5
if a7==0{O=dp
goto e
}
dq=int32(uint32(dp)>>(uint(a7)%32))
dr=am+1
if dn<=dr{O=dq
goto e
}
eV= *_i32(a,uint32(do+dr<<2))
O=int32(int64(eV<<(uint(32-a7)%32))|int64(dq))
e:ds= -1
eW=Fn17302(m,c+28,e,i,O&int32(int64(ds<<(uint(dl)%32))^int64(ds)),o)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
if eW==0{j=u
k=i
l=g
n=q
goto b
}
a8=al
aM:if a8<=0{goto aN
}
dt=o
aO:a9=c+28
e0=Fn17367(m,a9,a9,a9,s,l4)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if e0==0{j=u
k=i
l=g
n=q
goto b
}
du=dt-1
if du!=0{dt=du
goto aO
}
an=a8-o
dv=0
ao=base.I32_div_s(an,int32(32))
if an< -31{P=dv
goto f
}
dw= *_i32(a,uint32(l2)+4)
if dw<=ao{P=dv
goto f
}
dx= *_i32(a,uint32(l2))
dy= *_i32(a,uint32(dx+ao<<2))
ba=an-ao<<5
if ba==0{P=dy
goto f
}
dz=int32(uint32(dy)>>(uint(ba)%32))
dA=ao+1
if dw<=dA{P=dz
goto f
}
e2= *_i32(a,uint32(dx+dA<<2))
P=int32(int64(e2<<(uint(32-ba)%32))|int64(dz))
f:e3=Fn17302(m,c+8,e,i,P&(b-1),o)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
if e3==0{j=u
k=i
l=g
n=q
goto b
}
dB=c+28
e5=Fn17367(m,dB,dB,c+8,s,l4)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if e5!=0{a8=an
goto aM
}
j=u
k=i
l=g
n=q
goto b
ay:em= *_i32(a,uint32(af))
*_i32(a,uint32(aI))=0-em
if e<2{goto q
}
cg=e-1
ch=3
ci=cg&ch
if uint32(ch)<=uint32(e-2){goto aP
}
cm=1
aQ:cn=cm<<2
aK=af+cn
aL=int32(int64(cn)+int64(aH))-r+h- -64
co=ci
aR:er= *_i32(a,uint32(aK))
*_i32(a,uint32(aL))=er^ -1
cp=4
cq=co-1
if cq!=0{aK=aK+cp
aL=aL+cp
co=cq
goto aR
}
q: *_i32(a,uint32(c)+32)=e
goto n
aP:ag=0
aJ=d
aS:ah=ag+(h+(aH-r))
ai=ag+af
cj=4
en= *_i32(a,uint32(ai+cj))
aj= -1
*_i32(a,uint32(ah+68))=en^aj
eo= *_i32(a,uint32(ai+8))
*_i32(a,uint32(ah+72))=eo^aj
ep= *_i32(a,uint32(ai+12))
*_i32(a,uint32(ah+76))=ep^aj
ck=16
eq= *_i32(a,uint32(ai+ck))
*_i32(a,uint32(ah+80))=eq^aj
cl=aJ+cj
if cg&-4!=cl{ag=ag+ck
aJ=cl
goto aS
}
if ci==0{goto q
}
cm=aJ+5
goto aQ
az:y=e
goto aA
aB:aM=2
aN= -64
z=h-r
A=cu
cv=ct
aT:ew= *_i32(a,uint32(A))
*_i32(a,uint32(z- -64))=ew
cw=4
ex= *_i32(a,uint32(A+cw))
*_i32(a,uint32(z+(b<<(uint(aM)%32)-aN)))=ex
ey= *_i32(a,uint32(A+8))
*_i32(a,uint32(z+(b<<3-aN)))=ey
ez= *_i32(a,uint32(A+12))
*_i32(a,uint32(z+(b*12-aN)))=ez
aO=cv+cw
if y&2147483644!=aO{z=z+b<<4
A=A+16
cv=aO
goto aT
}
if cs==0{goto o
}
cx=aO
cy=b*(int32(uint32(y)>>(uint(aM)%32))&536870911)<<(uint(aM)%32)
goto aC
aE:K=e
goto aF
aG:cI=0
cJ=1
goto aI
aK:cM=c+8
eG=Fn17367(m,c+28,cM,cM,s,l4)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if eG==0{j=u
k=i
l=g
n=q
goto b
}
cN= *_i32(a,uint32(c)+32)
if e<cN{goto aU
}
L=cN
aV:if L<=0{goto r
}
cO=L&3
cP=0
cQ= *_i32(a,uint32(c)+28)
cR=2
if 4<=uint32(L){goto aW
}
cW=cP
cX=cR
aX:aZ=2
a0=cQ+cW<<(uint(aZ)%32)
a1=cX<<(uint(aZ)%32)-r+h- -64
cY=cO
aY:eM= *_i32(a,uint32(a0))
*_i32(a,uint32(a1))=eM
cZ=cY-1
if cZ!=0{a0=a0+4
a1=a1+b<<(uint(aZ)%32)
cY=cZ
goto aY
}
r:c0=4
if uint32(b)<=uint32(c0){goto aZ
}
c1=b
a0:c2=b<<2
a2=76
c3=3
ak=c3
a3=h-r
a1:c4=c+28
eN=Fn17367(m,c4,c+8,c4,s,l4)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if eN==0{j=u
k=i
l=g
n=q
goto b
}
c5= *_i32(a,uint32(c)+32)
if e<c5{goto a2
}
N=c5
a3:if N<=0{goto s
}
c6=N&3
c7=0
c8= *_i32(a,uint32(c)+28)
if 4<=uint32(N){goto a4
}
dd=c7
de=ak
a5:df=2
a5=h+cf+de<<(uint(df)%32)
a6=c8+dd<<(uint(df)%32)
dg=c6
a6:eT= *_i32(a,uint32(a6))
*_i32(a,uint32(a5))=eT
dh=dg-1
if dh!=0{a5=a5+c2
a6=a6+4
dg=dh
goto a6
}
s:di=ak+1
if di!=c1{ak=di
a3=a3+4
goto a1
}
goto aL
aU:L=e
goto aV
aW:aX=72
D=h-r
E=cQ
cS=cP
cT=cR
a7:eI= *_i32(a,uint32(E))
*_i32(a,uint32(D+72))=eI
cU=4
eJ= *_i32(a,uint32(E+cU))
*_i32(a,uint32(D+(b<<2+aX)))=eJ
eK= *_i32(a,uint32(E+8))
*_i32(a,uint32(D+(b<<3+aX)))=eK
eL= *_i32(a,uint32(E+12))
*_i32(a,uint32(D+(b*12+aX)))=eL
cV=int32(int64(int32(int64(int32(int64(int32(int64(b)+int64(cT)))+int64(b)))+int64(b)))+int64(b))
aY=cS+cU
if L&2147483644!=aY{D=D+b<<4
E=E+16
cS=aY
cT=cV
goto a7
}
if cO==0{goto r
}
cW=aY
cX=cV
goto aX
aZ:c1=c0
goto a0
a2:N=e
goto a3
a4:F=a3
G=c8
c9=c7
da=ak
a8:eP= *_i32(a,uint32(G))
*_i32(a,uint32(F+76))=eP
db=4
eQ= *_i32(a,uint32(G+db))
*_i32(a,uint32(F+(c2+a2)))=eQ
eR= *_i32(a,uint32(G+8))
*_i32(a,uint32(F+(b<<(uint(c3)%32)+a2)))=eR
eS= *_i32(a,uint32(G+12))
*_i32(a,uint32(F+(b*12+a2)))=eS
dc=int32(int64(int32(int64(int32(int64(int32(int64(b)+int64(da)))+int64(b)))+int64(b)))+int64(b))
a4=c9+db
if N&2147483644!=a4{F=F+b<<4
G=G+16
c9=a4
da=dc
goto a8
}
if c6==0{goto s
}
dd=a4
de=dc
goto a5
aN:eY=Fn17370(m,l0,c+28,s,l4)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
j=base.B2i32(eY!=0)
k=i
l=g
n=q
goto b
C:Fn18832(m,bg,dD)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
Fn18829(m,dE,9124600,1141)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
goto D
E:dF= *_i32(a,uint32(l4)+36)
if dF!=0{goto a9
}
fa= *_i32(a,uint32(l4)+24)
dG=fa-1
*_i32(a,uint32(l4)+24)=dG
bh= *_i32(a,uint32(l4)+32)
fb= *_i32(a,uint32(l4)+20)
ap= *_i32(a,uint32(fb+dG<<2))
if uint32(bh)<=uint32(ap){goto t
}
dH= *_i32(a,uint32(l4)+12)
aq=bh-ap
*_i32(a,uint32(l4)+12)=dH-aq
bi=1
bj=(dH-bi)&15
if aq&bi==0{bk=aq
bl=bj
goto u
}
dI=1
dJ=aq-dI
if bj!=0{bk=dJ
bl=bj-dI
goto u
}
fc= *_i32(a,uint32(l4)+4)
fd= *_i32(a,uint32(fc)+320)
*_i32(a,uint32(l4)+4)=fd
bk=dJ
bl=15
u:if bh==ap+bi{goto t
}
bm=bl
dK=bk
ba:if bm==0{goto bb
}
bn=bm-1
bc:if bn!=0{goto bd
}
fg= *_i32(a,uint32(l4)+4)
fh= *_i32(a,uint32(fg)+320)
*_i32(a,uint32(l4)+4)=fh
dL=15
be:dM=dK-2
if dM!=0{bm=dL
dK=dM
goto ba
}
t: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=ap
goto j
a9: *_i32(a,uint32(l4)+36)=dF-1
goto j
bb:fe= *_i32(a,uint32(l4)+4)
ff= *_i32(a,uint32(fe)+320)
*_i32(a,uint32(l4)+4)=ff
bn=15
goto bc
bd:dL=bn-1
goto be
}
func Fn19406(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,ep,eq,er,t,es,h,et,d,eu,ev,p,ew,K,ex,ey int32
var ez,bO,eA,L,aG,aH,aI,eB,bP,eC,aJ,V,bQ,bR,bS,aK int32
var bT,bU,aL,aM,bV,bW,aN,aO,bX,aP,aQ,bY,aR,aS,bZ,b0 int32
var b1,b2,b3,b4,b5,b6,eD,aT,b7,b8,aU,b9,aV,aW,ca,aX int32
var aY,cb,aZ,a0,cc,cd,a1,b,c,eE,eF,eG,ce,eH,eI,eJ int32
var cf,eK,eL,eM,D,a2,eN,j,cg,ch,W,X,eO,eP,E,F int32
var n,a3,ci,a4,cj,N,O,ck,cl,a5,cm,cn,a6,co,cp,cq int32
var cr,cs,Y,eQ,ct,a7,cu,a8,cv,a9,cw,cx,cy,cz,cA,Z int32
var cB,eR,aa,cC,cD,ba,bb,ab,cE,cF,eS,ac,cG,cH,eT,ad int32
var cI,cJ,cK,cL,P,cM,eU,ae,cN,bc,bd,af,cO,cP,eV,ag int32
var cQ,cR,eW,ah,cS,cT,cU,A,cV,eX,eY,cW,eZ,cX,e0,e1 int32
var e2,e3,e4,be,bf,e5,e6,e7,cY,e8,e9,fa,fb,bg,cZ,fc int32
var fd,fe,ff,fg,fh,fi,fj,fk,fl,u,fm,fn,fo,c0,fp,ai int32
var fq,fr,c1,fs,ft,fu,fv,fw,fx,fy,fz,fA,fB,fC,fD,fE int32
var c2,bh,fF,o,v,fG,fH,fI,c3,fJ,aj,fK,fL,bi,fM,fN int32
var fO,fP,c4,fQ,fR,bj,fS,c5,fT,fU,bk,fV,q,fW,fX,fY int32
var c6,fZ,f0,f1,f2,f3,c7,f4,r,f5,f6,f7,bl,f8,f9,ga int32
var gb,gc,c8,gd,bm,ge,gf,gg,gh,bn,gi,gj,gk,gl,gm,c9 int32
var gn,gp,gq,gr,gs,bo,gt,bp,da,w,x,y,gu,gv,gw,k int32
var db,gx,l,gy,gz,dc,gA,ak,gB,gC,gD,dd,gE,gF,gG,gH int32
var gI,bq,de,df,dg,dh,al,di,dj,gJ,gK,dk,am,dl,dm,dn int32
var an,gL,gM,ao,br,do,dp,ap,dq,dr,ds,dt,du,aq,dv,dw int32
var dx,bs,Q,dy,ar,bt,dz,G,gN,gO,gP,as,gQ,gR,dA,gS int32
var at,gT,bu,au,gU,gV,gW,gX,dB,gY,gZ,i,av,g0,g1,dC int32
var g2,s,g3,dD,dE,aw,dF,bv,dG,dH,dI,g4,dJ,bw,dK,bx int32
var dL,dM,by,g5,dN,bz,dO,g6,dP,dQ,g7,dR,g8,ax,bA,dS int32
var dT,ay,dU,dV,dW,R,dX,dY,az,dZ,bB,d0,S,g9,d1,B int32
var z,H,bC,T,d2,d3,d4,ha,d5,hb,hc,d6,d7,hd,he,hf int32
var d8,d9,bD,hg,hh,hi,ea,I,bE,aA,bF,eb,hj,hk,bG,ec int32
var hl,aB,ed,hm,hn,ho,ee,hp,hq,ef,U,J,hr,hs,eg,ht int32
var hu,e,f,g,eh,hv,ei,bH,hw,aC,ej,aD,bI,bJ,ek,el int32
var hx,hy,bK,bL,bM,em,hz,hA,bN,hB,hC,en,eo,hD,hE int32
var aE,hF,hG,aF,hH,hI int64
C=0
ep=m.G0
eq=m.G4
if ep-eq<65536{goto v
}
er=m.G0
t=er-32
m.G0=t
aE=0
*_i64(a,uint32(t)+24)=aE
*_i64(a,uint32(t)+16)=aE
*_i64(a,uint32(t)+8)=aE
*_i64(a,uint32(t))=aE
es= *_i32(a,uint32(l3)+88)
h= -1
et= *_i32(a,uint32(l3)+4)
d=Fn17281(m,et)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if d==0{e=C
f=h
g=C
goto b
}
Fn17286(m,d)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
p=Fn17288(m,d)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
K=Fn17288(m,d)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if K==0{goto w
}
L= *_i32(a,uint32(l3)+16)
aG=0
aH= *_i32(a,uint32(L)+4)
aI=aH-1
eB=int32(*_u8(a,uint32(L)+16))
if eB&4!=0{goto x
}
if aH==0{goto y
}
eD= *_i32(a,uint32(L))
aT= *_i32(a,uint32(eD+aI<<2))
b7=0
b8=16
aU=int32(uint32(aT)>>(uint(b8)%32))
if aU!=0{goto z
}
b9=b7
A:if aU!=0{goto B
}
aV=aT
C:aW=int32(uint32(aV)>>8)
if aW!=0{goto D
}
ca=0
E:if aW!=0{goto F
}
aX=aV
G:aY=int32(uint32(aX)>>4)
if aY!=0{goto H
}
cb=0
I:if aY!=0{goto J
}
aZ=aX
K:a0=int32(uint32(aZ)>>2)
if a0!=0{goto L
}
cc=0
M:if a0!=0{goto N
}
cd=aZ
O:a1=aI<<5|base.B2i32(aT!=b7)|b9|ca|cb|cc+base.B2i32(1<uint32(cd))
i:b=base.I32_div_s(a1+7,int32(8))
c=Fn18826(m,b,9127193,553)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if c==0{goto P
}
if b<l0{goto Q
}
if l0<=0{goto R
}
eL=Fn17317(m,l1,l0,p)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if eL==0{e=b
f=h
g=c
goto b
}
D= *_i32(a,uint32(l3)+16)
a2=0
eN=m.G0
j=eN-16
if D!=0{goto S
}
cg=a2
T:if cg==0{goto U
}
W= *_i32(a,uint32(D))
X= *_i32(a,uint32(p))
eO=int32(*_u8(a,uint32(p)+16))
if eO&4==0{goto V
}
W:E= *_i32(a,uint32(p)+4)
F= *_i32(a,uint32(D)+4)
if E<F{goto X
}
n=F
Y:if n<=0{Z=a2
goto Z
}
a3=X
ci=a2
a4=W
cj=n
aa:N= *_i32(a,uint32(a3))
O= *_i32(a,uint32(a4))
ck=N^O
cl=31
a5=(N-O^O|ck^N)>>(uint(cl)%32)
*_i32(a,uint32(j)+12)=a5
cm= -1
cn=a5^cm
*_i32(a,uint32(j)+12)=cn
a6=(O^(N^(O-N)|ck))>>(uint(cl)%32)
*_i32(a,uint32(j)+12)=a6
co=a6^cm
*_i32(a,uint32(j)+12)=co
cp=1
cq=co&(a5|ci&cn)|a6&cp
cr=4
cs=cj-cp
if cs!=0{a3=a3+cr
ci=cq
a4=a4+cr
cj=cs
goto aa
}
Z=cq
Z:if E<=F{P=Z
goto j
}
cB=E-n
if cB&1!=0{goto ab
}
ba=Z
bb=n
ac:if cB==1{P=ba
goto j
}
ab=X+bb<<2
cE=E-bb
cF=ba
ad:eS= *_i32(a,uint32(ab))
if eS!=0{goto ae
}
ac= -1
af: *_i32(a,uint32(j)+12)=ac
cG= -1
cH=ac^cG
*_i32(a,uint32(j)+12)=cH
eT= *_i32(a,uint32(ab+4))
if eT!=0{goto ag
}
ad=cG
ah: *_i32(a,uint32(j)+12)=ad
cI=ad^ -1
*_i32(a,uint32(j)+12)=cI
cJ=1
cK=cI&cJ|ad&(cH&cJ|cF&ac)
cL=cE-2
if cL!=0{ab=ab+8
cE=cL
cF=cK
goto ad
}
P=cK
j:if F<=E{A=P
goto d
}
cM=F-n
if cM&1!=0{goto ai
}
bc=P
bd=n
aj:if cM==1{A=bc
goto d
}
af=W+bd<<2
cO=F-bd
cP=bc
ak:eV= *_i32(a,uint32(af))
if eV!=0{goto al
}
ag= -1
am: *_i32(a,uint32(j)+12)=ag
cQ= -1
cR=ag^cQ
*_i32(a,uint32(j)+12)=cR
eW= *_i32(a,uint32(af+4))
if eW!=0{goto an
}
ah=cQ
ao: *_i32(a,uint32(j)+12)=ah
cS=ah^ -1
*_i32(a,uint32(j)+12)=cS
cT=cS|ah&(cR|cP&ag)
cU=cO-2
if cU!=0{af=af+8
cO=cU
cP=cT
goto ak
}
A=cT
d:cV=A
ap:if 0<=cV{goto aq
}
cX= *_i32(a,uint32(l3)+88)
if cX&2!=0{goto ar
}
be=cX
as:if be&128!=0{goto at
}
bf=Fn19404(m,l3,d)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if bf==0{goto au
}
e9=Fn19359(m,p,bf,d)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
if e9==0{e=b
f=h
g=c
goto b
}
fb= *_i32(a,uint32(l3)+88)
bg=bf
cZ=fb
av:if cZ&32!=0{goto k
}
fc= *_i32(a,uint32(l3)+8)
if fc==1{goto k
}
fd= *_i32(a,uint32(l3)+28)
if fd==0{goto e
}
fe= *_i32(a,uint32(l3)+32)
if fe==0{goto e
}
ff= *_i32(a,uint32(l3)+36)
if ff==0{goto e
}
fg= *_i32(a,uint32(l3)+40)
if fg==0{goto e
}
fh= *_i32(a,uint32(l3)+44)
if fh==0{goto e
}
k:fi= *_i32(a,uint32(l3)+12)
fj= *_i32(a,uint32(fi)+20)
fk=m.T0[fj].(func(*base.Module,int32,int32,int32,int32)int32)(m,K,p,l3,d)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
if fk!=0{goto l
}
e=b
f=h
g=c
b:if d!=0{goto aw
}
m:Fn17285(m,d)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
Fn18831(m,g,e,9127193,698)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
m.G0=t+32
return f
v:base.Wasm_trap_unreachable()
for{}
a:return 0
w:Fn17928(m)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
Fn17929(m,9127193,549,8473799)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
bO=0
Fn17930(m,4,524291,bO,bO)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
e=C
f=h
g=C
goto b
x:bP= *_i32(a,uint32(L)+8)
if 0<bP{goto ax
}
b5=aG
ay:if aH!=0{goto az
}
b6=0
aA:a1=b6
goto i
ax:eC= *_i32(a,uint32(L))
aJ=eC
V=aI
bQ=aG
bR=bP
bS=aG
aB:if V!=0{goto aC
}
aK= -1
aD:bT=0
bU=16
aL= *_i32(a,uint32(aJ))
aM=int32(uint32(aL)>>(uint(bU)%32))
if aM!=0{goto aE
}
bV=bT
aF:bW=0
if aM!=0{goto aG
}
aN=aL
aH:aO=int32(uint32(aN)>>8)
if aO!=0{goto aI
}
bX=bW
aJ:if aO!=0{goto aK
}
aP=aN
aL:aQ=int32(uint32(aP)>>4)
if aQ!=0{goto aM
}
bY=0
aN:if aQ!=0{goto aO
}
aR=aP
aP:aS=int32(uint32(aR)>>2)
if aS!=0{goto aQ
}
bZ=0
aR:if aS!=0{goto aS
}
b0=aR
aT:if V!=0{goto aU
}
b1=bV|base.B2i32(aL!=bW)|bX|bY|bZ+base.B2i32(1<uint32(b0))
aV:b2=(aK^-1)&32+bQ+b1
b3=1
b4=bR-b3
if b4!=0{aJ=aJ+4
V=V-b3
bQ=b2
bR=b4
bS=aK
goto aB
}
b5=b2
goto ay
aC:aK=bS
goto aD
aE:bV=bU
goto aF
aG:aN=aM
goto aH
aI:bX=8
goto aJ
aK:aP=aO
goto aL
aM:bY=4
goto aN
aO:aR=aQ
goto aP
aQ:bZ=2
goto aR
aS:b0=aS
goto aT
aU:b1=bT
goto aV
az:b6=b5
goto aA
y:a1=0
goto i
z:b9=b8
goto A
B:aV=aU
goto C
D:ca=8
goto E
F:aX=aW
goto G
H:cb=4
goto I
J:aZ=aY
goto K
L:cc=2
goto M
N:cd=a0
goto O
P:e=b
f=h
g=0
goto b
Q:Fn17928(m)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
Fn17929(m,9127193,562,8473799)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
ce=0
Fn17930(m,4,108,ce,ce)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
e=b
f=h
g=c
goto b
R:Fn17928(m)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
Fn17929(m,9127193,567,8473799)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
cf=0
Fn17930(m,4,111,cf,cf)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
e=b
f=h
g=c
goto b
S:cg=p
goto T
U:ch=0
cV=base.B2i32(D==ch)-base.B2i32(p==ch)
goto ap
aW:Y= *_i32(a,uint32(p)+4)
eQ= *_i32(a,uint32(D)+4)
ct=Y-eQ
if ct!=0{A=ct
goto d
}
a7=0
if Y<=a7{A=a7
goto d
}
cu=Y<<2-4
a8=cu+W
cv=Y+1
a9=X+cu
aX:cw= *_i32(a,uint32(a9))
cx= *_i32(a,uint32(a8))
if cw==cx{goto aY
}
if uint32(cx)<uint32(cw){goto aZ
}
cA= -1
a0:A=cA
goto d
V:eP=int32(*_u8(a,uint32(D)+16))
if eP&4==0{goto aW
}
goto W
X:n=E
goto Y
aY:cy=4
cz=cv-1
if 2<=cz{a8=a8-cy
cv=cz
a9=a9-cy
goto aX
}
A=a7
goto d
aZ:cA=1
goto a0
ab:eR= *_i32(a,uint32(X+n<<2))
if eR!=0{goto a1
}
aa= -1
a2: *_i32(a,uint32(j)+12)=aa
cC=aa^ -1
*_i32(a,uint32(j)+12)=cC
cD=1
ba=cC&cD|aa&Z
bb=n+cD
goto ac
a1:aa=0
goto a2
ae:ac=0
goto af
ag:ad=0
goto ah
ai:eU= *_i32(a,uint32(W+n<<2))
if eU!=0{goto a3
}
ae= -1
a4: *_i32(a,uint32(j)+12)=ae
cN=ae^ -1
*_i32(a,uint32(j)+12)=cN
bc=cN|ae&P
bd=n+1
goto aj
a3:ae=0
goto a4
al:ag=0
goto am
an:ah=0
goto ao
aq:Fn17928(m)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
Fn17929(m,9127193,606,8473799)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
cW=0
Fn17930(m,4,132,cW,cW)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
e=b
f=h
g=c
goto b
ar:e0= *_i32(a,uint32(l3)+108)
e1= *_i32(a,uint32(l3)+16)
e2=Fn17376(m,l3+92,e0,e1,d)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if e2==0{e=b
f=h
g=c
goto b
}
e4= *_i32(a,uint32(l3)+88)
be=e4
goto as
l:if bg!=0{goto a5
}
a6:if int32(uint32(es&32)>>5)!=0{goto a7
}
c2=l4
a8:if l4==1{goto a9
}
bh=l4
ba:if bh==1{goto bb
}
bc:if b<0{goto bd
}
gw=Fn17320(m,K,c,b,0,1)
a=m.M
k=gw
be:if k<0{e=b
f=h
g=c
goto b
}
switch bh-1{case 0:goto bf
default:case 2:goto bg
case 3:goto bh
case 7:goto bi
}
Fn17928(m)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
Fn17929(m,9127193,682,8473799)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
dB=0
Fn17930(m,4,118,dB,dB)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
e=b
f=h
g=c
goto b
e:u=Fn17308(m)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
if u==0{goto bj
}
ai= *_i32(a,uint32(l3)+24)
if ai==0{goto bk
}
hF= *_i64(a,uint32(ai))
*_i64(a,uint32(u))=hF
hG= *_i64(a,uint32(ai)+8)
*_i64(a,uint32(u)+8)=hG
fu= *_i32(a,uint32(ai)+16)
fv= *_i32(a,uint32(u)+16)
*_i32(a,uint32(u)+16)=fu&-4|(fv&1|4)|2
fw= *_i32(a,uint32(l3)+16)
fx= *_i32(a,uint32(l3)+92)
fy= *_i32(a,uint32(l3)+12)
fz= *_i32(a,uint32(fy)+24)
fA=m.T0[fz].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,K,p,u,fw,d,fx)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
Fn17307(m,u)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
if fA==0{e=b
f=h
g=c
goto b
}
goto l
at:bg=C
cZ=be
goto av
au:Fn17928(m)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
Fn17929(m,9127193,618,8473799)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
cY=0
Fn17930(m,4,786691,cY,cY)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
e=b
f=h
g=c
goto b
bj:Fn17928(m)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
Fn17929(m,9127193,633,8473799)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
c0=0
Fn17930(m,4,524291,c0,c0)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
e=b
f=h
g=c
goto b
bk:Fn17928(m)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
Fn17929(m,9127193,637,8473799)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
c1=0
Fn17930(m,4,179,c1,c1)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
Fn17307(m,u)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
e=b
f=h
g=c
goto b
a5:fD=Fn19405(m,bg,K,d)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if fD==0{e=b
f=h
g=c
goto b
}
goto a6
a7:c2=8
goto a8
a9:bh=c2
goto ba
bb:fF=m.G0
o=fF-48
m.G0=o
*_i32(a,uint32(o)+44)=32
aF=0
*_i64(a,uint32(o)+24)=aF
*_i64(a,uint32(o)+16)=aF
*_i64(a,uint32(o)+8)=aF
*_i64(a,uint32(o))=aF
v=Fn17308(m)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
if v==0{goto bl
}
aj= *_i32(a,uint32(l3)+24)
if aj==0{goto bm
}
hH= *_i64(a,uint32(aj))
*_i64(a,uint32(v))=hH
hI= *_i64(a,uint32(aj)+8)
*_i64(a,uint32(v)+8)=hI
fN= *_i32(a,uint32(aj)+16)
fO= *_i32(a,uint32(v)+16)
*_i32(a,uint32(v)+16)=fN&-4|(fO&1|4)|2
if b<0{goto bn
}
fP=Fn17320(m,v,c,b,0,1)
a=m.M
c4=fP
bo:if 0<=c4{goto bp
}
Fn17928(m)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
Fn17929(m,9127193,467,8809254)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
bj=0
Fn17930(m,4,786691,bj,bj)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
c5=bj
bq:Fn17307(m,v)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
bp=c5
n:da=0
w=bp
x=da
y=da
c:Fn18694(m,w)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
Fn17981(m,x)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
m.G0=o+48
if y==0{e=b
f=h
g=c
goto b
}
goto bc
bl:Fn17928(m)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
Fn17929(m,9127193,457,8809254)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
c3=0
Fn17930(m,4,524303,c3,c3)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
bp=0
goto n
bp:Fn17307(m,v)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
bk=0
fV= *_i32(a,uint32(l3)+4)
q=Fn18003(m,fV,9376522,bk)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
if q==0{goto br
}
f0=Fn18001(m,c,b,o,0,q)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
if f0<=0{goto bs
}
r=Fn18693(m)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if r==0{goto bt
}
f9=Fn18689(m,r,o,32,q)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
if f9<=0{goto bu
}
if b<=l0{goto o
}
bm=b-l0
if bm!=0{goto bv
}
bw:ge=Fn18690(m,r,c,bm)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
if 0<ge{goto o
}
Fn17928(m)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
Fn17929(m,9127193,505,8809254)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
bn=0
Fn17930(m,4,786691,bn,bn)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
w=r
x=q
y=bn
goto c
bm:Fn17928(m)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
Fn17929(m,9127193,461,8809254)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
bi=0
Fn17930(m,4,179,bi,bi)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
c5=bi
goto bq
bn:c4= -1
goto bo
br:Fn17928(m)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
Fn17929(m,9127193,482,8809254)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
c6=0
Fn17930(m,4,524557,c6,c6)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
bp=bk
goto n
bs:Fn17928(m)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
Fn17929(m,9127193,487,8809254)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
c7=0
Fn17930(m,4,786691,c7,c7)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
w=bk
x=q
y=0
goto c
bt:Fn17928(m)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
Fn17929(m,9127193,493,8809254)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
bl=0
Fn17930(m,4,524303,bl,bl)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
w=bl
x=q
y=0
goto c
bu:Fn17928(m)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
Fn17929(m,9127193,498,8809254)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
c8=0
Fn17930(m,4,786691,c8,c8)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
w=r
x=q
y=0
goto c
o:gj=Fn18690(m,r,l1,l0)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
if gj<=0{goto bx
}
*_i32(a,uint32(o)+44)=32
gp=Fn18691(m,r,t,o+44)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
if 0<gp{w=r
x=q
y=1
goto c
}
Fn17928(m)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
Fn17929(m,9127193,516,8809254)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
bo=0
Fn17930(m,4,786691,bo,bo)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
w=r
x=q
y=bo
goto c
bv:base.MemoryFill(m,c,int32(0),bm)
goto bw
bx:Fn17928(m)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
Fn17929(m,9127193,510,8809254)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
c9=0
Fn17930(m,4,786691,c9,c9)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
w=r
x=q
y=0
goto c
bd:k= -1
goto be
f:Fn17928(m)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
Fn17929(m,9127193,691,8473799)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
eg=0
Fn17930(m,4,114,eg,eg)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
Fn17927(m,int32(uint32(J^-1)>>31))
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
e=b
f=J
g=c
goto b
bi:gZ=m.G0
i=gZ-16
m.G0=i
av= -1
if b<=0{U=av
goto g
}
if k<=0{U=av
goto g
}
if base.B2i32(k<=b)&base.B2i32(10<b)==0{goto by
}
s=Fn18826(m,b,9135599,193)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
if s==0{U=av
goto g
}
dD=b+s
dE=0
aw=k
dF=k+c
bv=dE
bz:dG=0
dH=base.B2i32(aw!=dG)
dI=dF-dH
g4=int32(*_u8(a,uint32(dI)))
if aw!=0{goto bA
}
dJ=dG
bB: *_u8(a,uint32(bv+dD-1))=uint8(dJ)
bw=bv-2
dK=bw+dD
bx=aw-dH
dL=0
dM=base.B2i32(bx!=dL)
by=dI-dM
g5=int32(*_u8(a,uint32(by)))
if bx!=0{goto bC
}
dN=dL
bD: *_u8(a,uint32(dK))=uint8(dN)
bz=bx-dM
if bw!=dE-b&2147483646{aw=bz
dF=by
bv=bw
goto bz
}
if b&1!=0{goto bE
}
bF:dQ=2
g7=int32(*_u8(a,uint32(s)))
dR=0
g8=int32(*_u8(a,uint32(s)+1))
ax=dQ
bA=dR
dS=C
bG:dT=int32(*_u8(a,uint32(ax+s)))
if dT!=0{goto bH
}
ay=bA^ -1
bI: *_i32(a,uint32(i)+12)=ay
dU= -1
dV=ay^dU
*_i32(a,uint32(i)+12)=dV
dW=dV&dS
R=dW|ax&ay
if dT!=0{goto bJ
}
dX=dU
bK:dY=ax+1
if b!=dY{ax=dY
bA=dX
dS=R
goto bG
}
az=b-11
dZ=31
bB=(az-b)&(10-b)>>(uint(dZ)%32)
*_i32(a,uint32(i)+12)=bB
*_i32(a,uint32(i)+12)=bB^ -1
if(base.B2i32(g7!=dR)|base.B2i32(g8!=dQ))&1!=0{goto bL
}
d0=(9-R|dW)>>(uint(dZ)%32)
bM:S=b+(R^ -1)
g9= *_i32(a,uint32(i)+12)
d1=g9&b|az&bB
if 13<=uint32(b){goto bN
}
bO:if b-S^S|(S^b)^b<0{goto bP
}
I=d0
bQ:if 0<d1{goto bR
}
bS:Fn18831(m,s,b,9135599,263)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
Fn17928(m)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
Fn17929(m,9135599,270,9404564)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
ee=0
Fn17930(m,4,159,ee,ee)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
Fn17927(m,I&1)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
*_i32(a,uint32(i)+12)=I
ef=I^ -1
*_i32(a,uint32(i)+12)=ef
U=ef|I&S
g:m.G0=i+16
J=U
goto f
bg:if k==0{J=k
goto f
}
base.MemoryCopy(m,l2,c,k)
J=k
goto f
bh:au=0
gU=Fn19398(m,l2,b,c,k,b,au,au,au,au)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
J=gU
goto f
bf:db= *_i32(a,uint32(l3)+4)
gx=m.G0
l=gx-272
m.G0=l
if k<=0{goto p
}
if b<=0{goto p
}
if k==b{goto bT
}
p:Fn17928(m)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
Fn17929(m,9135599,419,9404528)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
dc=0
Fn17930(m,4,786691,dc,dc)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
bu= -1
q:m.G0=l+272
J=bu
goto f
bT:ak=Fn18826(m,b,9135599,424)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if ak==0{goto bU
}
gF=Fn19410(m,db,ak,b,8965495,7,t,b<<3&65528)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
if gF<0{goto r
}
gH=Fn19410(m,db,l,256,8826332,6,t,2048)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
if gH<0{goto r
}
bq=(b+65526)&65535
de=int32(uint32(bq)>>1)|bq
df=int32(uint32(de)>>2)|de
dg=int32(uint32(df)>>4)|df
dh=0
al=dh
di=dh
bV:dj=al+l
gJ=int32(*_u8(a,uint32(dj)))
gK=int32(*_u8(a,uint32(dj+1)))
dk=(gJ<<8|gK)&(int32(uint32(dg)>>8)|dg)
if uint32(dk)<uint32(bq){goto bW
}
am=0
bX: *_i32(a,uint32(l)+268)=am
dl=am^ -1
*_i32(a,uint32(l)+268)=dl
dm=dl&di|dk&am
if uint32(al)<254{al=al+2
di=dm
goto bV
}
dn=2
an=0
gL=int32(*_u8(a,uint32(c)))
gM=int32(*_u8(a,uint32(c)+1))
if 3<=b{goto bY
}
aq=an
bZ:if(base.B2i32(gL!=an)|base.B2i32(gM!=dn))&1!=0{goto b0
}
dv=(9-aq|aq)>>31
b1:dw=0
dx=aq+1
bs=b-dx
if dw<=b-bs^bs|(bs^b)^b{goto b2
}
Q=dw
b3: *_i32(a,uint32(l)+268)=Q
dy=Q^ -1
*_i32(a,uint32(l)+268)=dy
ar=dy&(b-dm)|dx&Q
if b<=ar{at=an
goto h
}
bt=Q&255
dz=bt^ -1
G=0
b4:gN=int32(*_u8(a,uint32(G+(ar+ak))))
gO=int32(*_u8(a,uint32(G+(c+ar))))
*_i32(a,uint32(l)+268)=bt
*_i32(a,uint32(l)+268)=dz
gP=gN&dz|gO&bt
*_u8(a,uint32(G+l2))=uint8(gP)
as=G+1
if b<=G+(ar+1){at=as
goto h
}
if as<b{G=as
goto b4
}
at=as
h:Fn18829(m,ak,9135599,521)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
bu=at
goto q
bU:Fn17928(m)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
Fn17929(m,9135599,426,9404528)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
dd=0
Fn17930(m,4,786688,dd,dd)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
bu= -1
goto q
r:Fn17928(m)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
Fn17929(m,9135599,520,9404528)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
dA=0
Fn17930(m,4,786691,dA,dA)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
at= -1
goto h
bW:am= -1
goto bX
bY:ao=dn
br=0
do=an
b5:dp=int32(*_u8(a,uint32(ao+c)))
if dp!=0{goto b6
}
ap=br^ -1
b7: *_i32(a,uint32(l)+268)=ap
dq= -1
dr=ap^dq
*_i32(a,uint32(l)+268)=dr
ds=dr&do|ao&ap
if dp!=0{goto b8
}
dt=dq
b9:du=ao+1
if b!=du{ao=du
br=dt
do=ds
goto b5
}
aq=ds
goto bZ
b6:ap=0
goto b7
b8:dt=br
goto b9
b0:dv=0
goto b1
b2:Q=dv
goto b3
by:Fn17928(m)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
Fn17929(m,9135599,189,9404564)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
dC=0
Fn17930(m,4,159,dC,dC)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
U=av
goto g
bA:dJ=g4
goto bB
bC:dN=g5
goto bD
bE:dO=0
g6=int32(*_u8(a,uint32(by-base.B2i32(bz!=dO))))
if bz!=0{goto ca
}
dP=dO
cb: *_u8(a,uint32(dK-1))=uint8(dP)
goto bF
ca:dP=g6
goto cb
bH:ay=0
goto bI
bJ:dX=bA
goto bK
bL:d0=0
goto bM
bN:B=1
cc:if b-B<12{goto s
}
if(R-10)&B!=0{goto cd
}
z=0
ce:H=z^ -1
bC=az-B
if bC!=1{goto cf
}
d9=11
cg:bD=d9+s
hg=int32(*_u8(a,uint32(bD)))
hh=int32(*_u8(a,uint32(bD+B)))
*_i32(a,uint32(i)+12)=z
*_i32(a,uint32(i)+12)=H
hi=hg&H|z&hh
*_u8(a,uint32(bD))=uint8(hi)
s:ea=B<<1
if ea<az{B=ea
goto cc
}
goto bO
cd:z=255
goto ce
cf:T=0
ch:d2=T+s
d3=11
d4=d2+d3
ha=int32(*_u8(a,uint32(d4)))
d5=T+(s+B)
hb=int32(*_u8(a,uint32(d5+d3)))
*_i32(a,uint32(i)+12)=z
*_i32(a,uint32(i)+12)=H
hc=ha&H|z&hb
*_u8(a,uint32(d4))=uint8(hc)
d6=12
d7=d2+d6
hd=int32(*_u8(a,uint32(d7)))
he=int32(*_u8(a,uint32(d5+d6)))
*_i32(a,uint32(i)+12)=z
*_i32(a,uint32(i)+12)=H
hf=hd&H|he&z
*_u8(a,uint32(d7))=uint8(hf)
d8=T+2
if bC&-2!=d8{T=d8
goto ch
}
if bC&1==0{goto s
}
d9=T+13
goto cg
bP:I=0
goto bQ
bR:bE=s+11
aA=l2
bF=R-b+1
eb=d1
ci:hj=int32(*_u8(a,uint32(aA)))
hk=int32(*_u8(a,uint32(bE)))
bG=(S|bF)>>31&(I&255)
*_i32(a,uint32(i)+12)=bG
ec=bG^ -1
*_i32(a,uint32(i)+12)=ec
hl=hj&ec|hk&bG
*_u8(a,uint32(aA))=uint8(hl)
aB=1
ed=eb-aB
if ed!=0{bE=bE+aB
aA=aA+aB
bF=bF+aB
eb=ed
goto ci
}
goto bS
aw:eh= *_i32(a,uint32(d)+36)
if eh!=0{goto cj
}
hv= *_i32(a,uint32(d)+24)
ei=hv-1
*_i32(a,uint32(d)+24)=ei
bH= *_i32(a,uint32(d)+32)
hw= *_i32(a,uint32(d)+20)
aC= *_i32(a,uint32(hw+ei<<2))
if uint32(bH)<=uint32(aC){goto t
}
ej= *_i32(a,uint32(d)+12)
aD=bH-aC
*_i32(a,uint32(d)+12)=ej-aD
bI=1
bJ=(ej-bI)&15
if aD&bI==0{bK=aD
bL=bJ
goto u
}
ek=1
el=aD-ek
if bJ!=0{bK=el
bL=bJ-ek
goto u
}
hx= *_i32(a,uint32(d)+4)
hy= *_i32(a,uint32(hx)+320)
*_i32(a,uint32(d)+4)=hy
bK=el
bL=15
u:if bH==aC+bI{goto t
}
bM=bL
em=bK
ck:if bM==0{goto cl
}
bN=bM-1
cm:if bN!=0{goto cn
}
hB= *_i32(a,uint32(d)+4)
hC= *_i32(a,uint32(hB)+320)
*_i32(a,uint32(d)+4)=hC
en=15
co:eo=em-2
if eo!=0{bM=en
em=eo
goto ck
}
t: *_i32(a,uint32(d)+40)=0
*_i32(a,uint32(d)+32)=aC
goto m
cj: *_i32(a,uint32(d)+36)=eh-1
goto m
cl:hz= *_i32(a,uint32(d)+4)
hA= *_i32(a,uint32(hz)+320)
*_i32(a,uint32(d)+4)=hA
bN=15
goto cm
cn:en=bN-1
goto co
}
func Fn19792(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var r,l,B,Q,C,s,D,E,h,t,n,u,v,R,w,x int32
var c,S,T,F,i,b,e,o,U,V,W,f,X,Y,Z,aa int32
var ab,ac,G,ad,p,j,ae,H,af,ag,g,d,I,ah,J,K int32
var ai,q,L,k,aj,y,ak,al,am,an,z,A,ao,N,O,ap int32
var P int32
r=1
l=l3& -32769
B=22
switch l4-r{case 0:h=l
t=B
n=12209
u=48
v=r
goto f
case 1:goto h
default:}
E=0
h=l
t=4
n=12212
u=E
v=E
f:if l2==0{goto i
}
w=l2
j:x=0
c=Fn19842(m,l0,85,x)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if c==0{goto d
}
if c==0{goto k
}
T= *_i32(a,uint32(c))
F=T
l:if 0<F{goto m
}
K=x
n:Fn19551(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if h&1!=0{goto d
}
if K==0{goto d
}
return 0
h:if 2<=uint32(l2){goto o
}
s=l
p:if s&2!=0{goto q
}
D=12211
r:h=s
t=B
n=D
u=13
v=r
goto f
o:Q=int32(*_u8(a,uint32(l1)))
if Q==46{goto s
}
C=0
t:s=C|l
goto p
s:C=32768
goto t
q:D=12210
goto r
i:R=Fn37997(m,l1)
a=m.M
w=R
goto j
d:if base.B2i32(v==0)|int32(uint32(h&32)>>5)!=0{goto u
}
q= *_i32(a,uint32(l0)+40)
L= -1
v:k=Fn19948(m,q,u,L)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if k<0{P=0
goto w
}
y=0
if q==y{goto x
}
ak= *_i32(a,uint32(q))
al=Fn19452(m,ak)
a=m.M
if k<0{z=y
goto g
}
if al<=k{z=y
goto g
}
am= *_i32(a,uint32(q))
an=Fn19453(m,am,k)
a=m.M
z=an
g:A=z
y:if A==0{goto z
}
ao= *_i32(a,uint32(A)+4)
N=ao
A:O=Fn19797(m,N,-1,n,h,l1,w,l6)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
if O==0{L=k
goto v
}
P=O
w:return P
b:return 0
k:F= -1
goto l
m:i=x
b=t
e=0
B:o=0
if c==o{f=o
goto e
}
if i<0{f=o
goto e
}
U= *_i32(a,uint32(c))
if U<=i{f=o
goto e
}
V= *_i32(a,uint32(c)+4)
W= *_i32(a,uint32(V+i<<2))
f=W
e:X= *_i32(a,uint32(f))
switch X{case 0:goto C
case 1:goto D
case 2:goto E
default:g=b
d=e
case 7:goto F
}
a:I=i+1
if c==0{goto G
}
ah= *_i32(a,uint32(c))
J=ah
H:if I<J{i=I
b=g
e=d
goto B
}
K=d
goto n
c:ae= *_i32(a,uint32(p)+4)
H=Fn19797(m,ae,j,n,h,l1,w,l6)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if H==0{g=j
d=1
goto a
}
Fn19551(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
return H
D:if l4!=1{g=b
d=e
goto a
}
p=f
j=b
goto c
F:if l4!=7{g=b
d=e
goto a
}
p=f
j=b
goto c
E:if l4==2{p=f
j=b
goto c
}
g=b
d=e
goto a
C:if l4!=0{g=b
d=e
goto a
}
Y= *_i32(a,uint32(f)+4)
Z= *_i32(a,uint32(Y))
aa=Fn19065(m,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if l5!=1208{g=b
d=e
goto a
}
if aa!=1208{g=b
d=e
goto a
}
ac= *_i32(a,uint32(f)+4)
G= *_i32(a,uint32(ac)+4)
ad= *_i32(a,uint32(G))
if ad==12{p=G
j=0
goto c
}
g=b
d=e
goto a
G:J= -1
goto H
u:return 0
x:A=0
goto y
z:N=0
goto A
}
func Fn20384(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,aT,w,aU,c7,D,c8,E,aj,c9,da,F,x,db,dc,ak int32
var dd,de,y,df,dg,al,dh,di,z,dj,dk,am,dl,dm,A,an int32
var aV,aW,G,ao,ap,aq,aX,aY,ar,aZ,a0,H,a1,as,a2,at int32
var au,a3,a4,av,I,k,e,dn,l,n,do,o,dp,p,dq,J int32
var dr,ds,dt,du,a5,a6,a7,K,dv,dw,dx,dy,a8,L,a9,N int32
var dz,dA,dB,dC,ba,bb,O,dD,dE,dF,dG,bc,P,dH,dI,dJ int32
var dK,bd,be,u,Q,dL,dM,dN,dO,bf,v,R,dP,dQ,dR,dS int32
var bg,B,C,c,bh,d,bi,bj,bk,bl,bm,bn,bo,bp,bq,br int32
var bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH int32
var bI,bJ,bK,q,bL,r,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV int32
var bW,bX,bY,aw,bZ,b0,b1,b2,ax,S,b3,b4,b5,b6,ay,T int32
var b7,b8,az,b9,ca,aA,cb,U,V,j,dT,W,f,dU,X,dV int32
var Y,dW,aB,cc,Z,dX,dY,dZ,d0,cd,ce,aC,aa,aD,cf,ab int32
var cg,g,ch,ci,cj,ck,ac,d1,d2,d3,d4,cl,ad,d5,d6,d7 int32
var d8,cm,aE,aF,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,s int32
var t,h,cy,i,cz,cA,cB,aG,cC,cD,cE,aH,cF,cG,cH,aI int32
var cI,cJ,aJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,aK,cT,aL,cU int32
var aM,cV,aN,aO,ae,aP,af,aQ,ag,aR,ah,cW,cX,cY,cZ,c0 int32
var c1,c2,c3,c4,ai,d9,ea,c5,eb,aS,ec,c6 int32
b=l0+128
*_i32(a,uint32(l0)+116)=b
aT= *_i32(a,uint32(l0)+56)
w=l2<<3
aU= -1
if l1==0{ai=aU
goto a
}
if b==0{ai=aU
goto a
}
if w==128{goto b
}
if w==256{goto b
}
if w!=192{ai= -2
goto a
}
b:c7=int32(*_u8(a,uint32(l1)+1))
D=16
c8=int32(*_u8(a,uint32(l1)))
E=24
aj=c7<<(uint(D)%32)|c8<<(uint(E)%32)
c9=int32(*_u8(a,uint32(l1)+3))
da=int32(*_u8(a,uint32(l1)+2))
F=8
x=aj|(c9|da<<(uint(F)%32))
*_i32(a,uint32(b))=x
db=int32(*_u8(a,uint32(l1)+5))
dc=int32(*_u8(a,uint32(l1)+4))
ak=db<<(uint(D)%32)|dc<<(uint(E)%32)
dd=int32(*_u8(a,uint32(l1)+7))
de=int32(*_u8(a,uint32(l1)+6))
y=ak|(dd|de<<(uint(F)%32))
*_i32(a,uint32(b)+4)=y
df=int32(*_u8(a,uint32(l1)+9))
dg=int32(*_u8(a,uint32(l1)+8))
al=df<<(uint(D)%32)|dg<<(uint(E)%32)
dh=int32(*_u8(a,uint32(l1)+11))
di=int32(*_u8(a,uint32(l1)+10))
z=al|(dh|di<<(uint(F)%32))
*_i32(a,uint32(b)+8)=z
dj=int32(*_u8(a,uint32(l1)+13))
dk=int32(*_u8(a,uint32(l1)+12))
am=dj<<(uint(D)%32)|dk<<(uint(E)%32)
dl=int32(*_u8(a,uint32(l1)+15))
dm=int32(*_u8(a,uint32(l1)+14))
A=am|(dl|dm<<(uint(F)%32))
*_i32(a,uint32(b)+12)=A
if w!=128{goto d
}
au=y
a3=A
a4=z
av=x
e:I=au^1003262091
k=6
e=1020
dn= *_i32(a,uint32(int32(uint32(I)>>(uint(k)%32))&e)+uint32(_consts[18]))
l=255
n=2
do= *_i32(a,uint32(I&l<<(uint(n)%32))+uint32(_consts[19]))
o=14
dp= *_i32(a,uint32(int32(uint32(I)>>(uint(o)%32))&e)+uint32(_consts[20]))
p=22
dq= *_i32(a,uint32(int32(uint32(I)>>(uint(p)%32))&e)+uint32(_consts[21]))
J=av^ -1600231809
dr= *_i32(a,uint32(int32(uint32(J)>>(uint(k)%32))&e)+uint32(_consts[20]))
ds= *_i32(a,uint32(J&l<<(uint(n)%32))+uint32(_consts[18]))
dt= *_i32(a,uint32(int32(uint32(J)>>(uint(o)%32))&e)+uint32(_consts[21]))
du= *_i32(a,uint32(int32(uint32(J)>>(uint(p)%32))&e)+uint32(_consts[19]))
a5=dr^ds^dt^du
a6=dn^do^dp^dq^a5
a7=a6^a4
K=a7^ -1233459112
dv= *_i32(a,uint32(int32(uint32(K)>>(uint(k)%32))&e)+uint32(_consts[20]))
dw= *_i32(a,uint32(K&l<<(uint(n)%32))+uint32(_consts[18]))
dx= *_i32(a,uint32(int32(uint32(K)>>(uint(o)%32))&e)+uint32(_consts[21]))
dy= *_i32(a,uint32(int32(uint32(K)>>(uint(p)%32))&e)+uint32(_consts[19]))
a8=dv^dw^dx^dy
L=24
a9=base.I32_rotl(a5,L)^a3^a6
N=a9^1286239154
dz= *_i32(a,uint32(int32(uint32(N)>>(uint(k)%32))&e)+uint32(_consts[18]))
dA= *_i32(a,uint32(N&l<<(uint(n)%32))+uint32(_consts[19]))
dB= *_i32(a,uint32(int32(uint32(N)>>(uint(o)%32))&e)+uint32(_consts[20]))
dC= *_i32(a,uint32(int32(uint32(N)>>(uint(p)%32))&e)+uint32(_consts[21]))
ba=dz^dA^dB^dC^a8
bb=y^base.I32_rotl(a8,L)^au^ba
O=bb^ -380665154
dD= *_i32(a,uint32(int32(uint32(O)>>(uint(k)%32))&e)+uint32(_consts[18]))
dE= *_i32(a,uint32(O&l<<(uint(n)%32))+uint32(_consts[19]))
dF= *_i32(a,uint32(int32(uint32(O)>>(uint(o)%32))&e)+uint32(_consts[20]))
dG= *_i32(a,uint32(int32(uint32(O)>>(uint(p)%32))&e)+uint32(_consts[21]))
bc=av^x^ba
P=bc^ -957401297
dH= *_i32(a,uint32(int32(uint32(P)>>(uint(k)%32))&e)+uint32(_consts[20]))
dI= *_i32(a,uint32(P&l<<(uint(n)%32))+uint32(_consts[18]))
dJ= *_i32(a,uint32(int32(uint32(P)>>(uint(o)%32))&e)+uint32(_consts[21]))
dK= *_i32(a,uint32(int32(uint32(P)>>(uint(p)%32))&e)+uint32(_consts[19]))
bd=dH^dI^dJ^dK
be=dD^dE^dF^dG^bd
u=a7^z^be
Q=u^1426019237
dL= *_i32(a,uint32(int32(uint32(Q)>>(uint(k)%32))&e)+uint32(_consts[20]))
dM= *_i32(a,uint32(Q&l<<(uint(n)%32))+uint32(_consts[18]))
dN= *_i32(a,uint32(int32(uint32(Q)>>(uint(o)%32))&e)+uint32(_consts[21]))
dO= *_i32(a,uint32(int32(uint32(Q)>>(uint(p)%32))&e)+uint32(_consts[19]))
bf=dL^dM^dN^dO
v=A^base.I32_rotl(bd,L)^a9^be
R=v^ -237801700
dP= *_i32(a,uint32(int32(uint32(R)>>(uint(k)%32))&e)+uint32(_consts[18]))
dQ= *_i32(a,uint32(R&l<<(uint(n)%32))+uint32(_consts[19]))
dR= *_i32(a,uint32(int32(uint32(R)>>(uint(o)%32))&e)+uint32(_consts[20]))
dS= *_i32(a,uint32(int32(uint32(R)>>(uint(p)%32))&e)+uint32(_consts[21]))
bg=dP^dQ^dR^dS^bf
B=base.I32_rotl(bf,L)^bb^bg
C=bg^bc
if w==128{goto f
}
aA= *_i32(a,uint32(b)+36)
cb=aA^B
U=cb^ -563598051
V=6
j=1020
dT= *_i32(a,uint32(int32(uint32(U)>>(uint(V)%32))&j)+uint32(_consts[18]))
W=255
f=2
dU= *_i32(a,uint32(U&W<<(uint(f)%32))+uint32(_consts[19]))
X=14
dV= *_i32(a,uint32(int32(uint32(U)>>(uint(X)%32))&j)+uint32(_consts[20]))
Y=22
dW= *_i32(a,uint32(int32(uint32(U)>>(uint(Y)%32))&j)+uint32(_consts[21]))
aB= *_i32(a,uint32(b)+32)
cc=aB^C
Z=cc^283453434
dX= *_i32(a,uint32(int32(uint32(Z)>>(uint(V)%32))&j)+uint32(_consts[20]))
dY= *_i32(a,uint32(Z&W<<(uint(f)%32))+uint32(_consts[18]))
dZ= *_i32(a,uint32(int32(uint32(Z)>>(uint(X)%32))&j)+uint32(_consts[21]))
d0= *_i32(a,uint32(int32(uint32(Z)>>(uint(Y)%32))&j)+uint32(_consts[19]))
cd=dX^dY^dZ^d0
ce=dT^dU^dV^dW^cd
aC= *_i32(a,uint32(b)+40)
aa=ce^(aC^u)
*_i32(a,uint32(b)+24)=aa
aD= *_i32(a,uint32(b)+44)
cf=24
ab=aD^(v^base.I32_rotl(cd,cf))^ce
*_i32(a,uint32(b)+28)=ab
cg=int32(uint32(ab)>>(uint(f)%32))
g=30
ch=cg|aa<<(uint(g)%32)
*_i32(a,uint32(b)+88)=ch
ci=int32(uint32(ch)>>(uint(f)%32))
cj=int32(uint32(aa)>>(uint(f)%32))
ck=ci|cj<<(uint(g)%32)
*_i32(a,uint32(b)+164)=ck
ac=aa^ -1336506174
d1= *_i32(a,uint32(int32(uint32(ac)>>(uint(V)%32))&j)+uint32(_consts[20]))
d2= *_i32(a,uint32(ac&W<<(uint(f)%32))+uint32(_consts[18]))
d3= *_i32(a,uint32(int32(uint32(ac)>>(uint(X)%32))&j)+uint32(_consts[21]))
d4= *_i32(a,uint32(int32(uint32(ac)>>(uint(Y)%32))&j)+uint32(_consts[19]))
cl=d1^d2^d3^d4
ad=ab^ -1276722691
d5= *_i32(a,uint32(int32(uint32(ad)>>(uint(V)%32))&j)+uint32(_consts[18]))
d6= *_i32(a,uint32(ad&W<<(uint(f)%32))+uint32(_consts[19]))
d7= *_i32(a,uint32(int32(uint32(ad)>>(uint(X)%32))&j)+uint32(_consts[20]))
d8= *_i32(a,uint32(int32(uint32(ad)>>(uint(Y)%32))&j)+uint32(_consts[21]))
cm=cl^(d5^d6^d7^d8)
aE=base.I32_rotl(cl,cf)^cb^cm
*_i32(a,uint32(b)+20)=aE
aF=cm^cc
*_i32(a,uint32(b)+16)=aF
cn=int32(uint32(aF)>>(uint(f)%32))
co=ab<<(uint(g)%32)|cn
*_i32(a,uint32(b)+92)=co
cp=aE<<(uint(g)%32)|cj
*_i32(a,uint32(b)+84)=cp
cq=int32(uint32(aE)>>(uint(f)%32))
cr=cq|aF<<(uint(g)%32)
*_i32(a,uint32(b)+80)=cr
cs=int32(uint32(cr)>>(uint(f)%32))
ct=cn<<(uint(g)%32)|cs
*_i32(a,uint32(b)+172)=ct
cu=int32(uint32(co)>>(uint(f)%32))
cv=cu|cg<<(uint(g)%32)
*_i32(a,uint32(b)+168)=cv
cw=int32(uint32(cp)>>(uint(f)%32))
cx=cq<<(uint(g)%32)|cw
*_i32(a,uint32(b)+160)=cx
s=19
t=13
*_i32(a,uint32(b)+268)=cw<<(uint(s)%32)|int32(uint32(ck)>>(uint(t)%32))
*_i32(a,uint32(b)+264)=cs<<(uint(s)%32)|int32(uint32(cx)>>(uint(t)%32))
*_i32(a,uint32(b)+260)=cu<<(uint(s)%32)|int32(uint32(ct)>>(uint(t)%32))
*_i32(a,uint32(b)+256)=ci<<(uint(s)%32)|int32(uint32(cv)>>(uint(t)%32))
h=15
cy=aC<<(uint(h)%32)
i=17
cz=int32(uint32(cy)>>(uint(i)%32))
cA=aA<<(uint(h)%32)
cB=cA|int32(uint32(aC)>>(uint(i)%32))
aG=cz|cB<<(uint(h)%32)
*_i32(a,uint32(b)+220)=aG
cC=int32(uint32(cA)>>(uint(i)%32))
cD=aB<<(uint(h)%32)
cE=cD|int32(uint32(aA)>>(uint(i)%32))
aH=cC|cE<<(uint(h)%32)
*_i32(a,uint32(b)+216)=aH
cF=int32(uint32(cD)>>(uint(i)%32))
cG=aD<<(uint(h)%32)
cH=cG|int32(uint32(aB)>>(uint(i)%32))
aI=cF|cH<<(uint(h)%32)
*_i32(a,uint32(b)+212)=aI
cI=cy|int32(uint32(aD)>>(uint(i)%32))
cJ=int32(uint32(cG)>>(uint(i)%32))
aJ=cI<<(uint(h)%32)|cJ
*_i32(a,uint32(b)+208)=aJ
*_i32(a,uint32(b)+156)=cF<<(uint(g)%32)|int32(uint32(aH)>>(uint(f)%32))
*_i32(a,uint32(b)+152)=cJ<<(uint(g)%32)|int32(uint32(aI)>>(uint(f)%32))
*_i32(a,uint32(b)+148)=cz<<(uint(g)%32)|int32(uint32(aJ)>>(uint(f)%32))
*_i32(a,uint32(b)+144)=cC<<(uint(g)%32)|int32(uint32(aG)>>(uint(f)%32))
*_i32(a,uint32(b)+76)=aI
*_i32(a,uint32(b)+72)=aJ
*_i32(a,uint32(b)+68)=aG
*_i32(a,uint32(b)+64)=aH
*_i32(a,uint32(b)+44)=cH
*_i32(a,uint32(b)+40)=cI
*_i32(a,uint32(b)+36)=cB
*_i32(a,uint32(b)+32)=cE
cK=int32(uint32(B)>>(uint(i)%32))
cL=cK|C<<(uint(h)%32)
*_i32(a,uint32(b)+48)=cL
cM=int32(uint32(u)>>(uint(i)%32))
cN=B<<(uint(h)%32)|cM
*_i32(a,uint32(b)+52)=cN
cO=int32(uint32(v)>>(uint(i)%32))
cP=cO|u<<(uint(h)%32)
*_i32(a,uint32(b)+56)=cP
cQ=int32(uint32(C)>>(uint(i)%32))
cR=cQ|v<<(uint(h)%32)
*_i32(a,uint32(b)+60)=cR
cS=int32(uint32(cN)>>(uint(f)%32))
aK=cK<<(uint(g)%32)|cS
*_i32(a,uint32(b)+112)=aK
cT=int32(uint32(cP)>>(uint(f)%32))
aL=cT|cM<<(uint(g)%32)
*_i32(a,uint32(b)+116)=aL
cU=int32(uint32(cR)>>(uint(f)%32))
aM=cO<<(uint(g)%32)|cU
*_i32(a,uint32(b)+120)=aM
cV=int32(uint32(cL)>>(uint(f)%32))
aN=cV|cQ<<(uint(g)%32)
*_i32(a,uint32(b)+124)=aN
*_i32(a,uint32(b)+192)=aL
*_i32(a,uint32(b)+196)=aM
*_i32(a,uint32(b)+200)=aN
*_i32(a,uint32(b)+204)=aK
*_i32(a,uint32(b)+224)=cT<<(uint(i)%32)|int32(uint32(aM)>>(uint(h)%32))
*_i32(a,uint32(b)+228)=cU<<(uint(i)%32)|int32(uint32(aN)>>(uint(h)%32))
*_i32(a,uint32(b)+232)=cV<<(uint(i)%32)|int32(uint32(aK)>>(uint(h)%32))
*_i32(a,uint32(b)+236)=cS<<(uint(i)%32)|int32(uint32(aL)>>(uint(h)%32))
aO=y<<(uint(t)%32)
ae=aO|int32(uint32(al)>>(uint(s)%32))
*_i32(a,uint32(b)+188)=ae
aP=x<<(uint(t)%32)
af=aP|int32(uint32(ak)>>(uint(s)%32))
*_i32(a,uint32(b)+184)=af
aQ=A<<(uint(t)%32)
ag=aQ|int32(uint32(aj)>>(uint(s)%32))
*_i32(a,uint32(b)+180)=ag
aR=z<<(uint(t)%32)
ah=aR|int32(uint32(am)>>(uint(s)%32))
*_i32(a,uint32(b)+176)=ah
*_i32(a,uint32(b)+140)=af<<(uint(h)%32)|int32(uint32(aO)>>(uint(i)%32))
*_i32(a,uint32(b)+136)=ag<<(uint(h)%32)|int32(uint32(aP)>>(uint(i)%32))
*_i32(a,uint32(b)+132)=ah<<(uint(h)%32)|int32(uint32(aQ)>>(uint(i)%32))
*_i32(a,uint32(b)+128)=ae<<(uint(h)%32)|int32(uint32(aR)>>(uint(i)%32))
*_i32(a,uint32(b)+108)=af
*_i32(a,uint32(b)+104)=ag
*_i32(a,uint32(b)+100)=ah
*_i32(a,uint32(b)+96)=ae
cW=ah<<(uint(f)%32)|int32(uint32(aQ)>>(uint(g)%32))
cX=252
cY=244
cZ=248
c0=ae<<(uint(f)%32)|int32(uint32(aR)>>(uint(g)%32))
c1=af<<(uint(f)%32)|int32(uint32(aO)>>(uint(g)%32))
c2=4
c3=ag<<(uint(f)%32)|int32(uint32(aP)>>(uint(g)%32))
c4=240
g: *_i32(a,uint32(c4+b))=c3
*_i32(a,uint32(b+cY))=c1
*_i32(a,uint32(b+cZ))=c0
*_i32(a,uint32(b+cX))=cW
*_i32(a,uint32(b)+272)=c2
ai=0
a:if ai<0{goto h
}
if aT==2{goto i
}
aS=0
j:ec=int32(*_u8(a,uint32(l0)+80))
c6=0
if base.B2i32(ec&2==c6)&base.B2i32(4294967293<uint32(aT-3))==c6{goto k
}
*_i32(a,uint32(l0)+52)=aS
*_i32(a,uint32(l0)+48)=12721
return 1
d:an= *_i32(a,uint32(l1)+16)
aV=16
aW= -16711936
G=8
ao=int32(uint32((an^base.I32_rotr(an,aV))&aW)>>(uint(G)%32))^base.I32_rotr(an,G)
*_i32(a,uint32(b)+32)=ao
ap= *_i32(a,uint32(l1)+20)
aq=int32(uint32((ap^base.I32_rotr(ap,aV))&aW)>>(uint(G)%32))^base.I32_rotr(ap,G)
*_i32(a,uint32(b)+36)=aq
if w==192{goto l
}
ar= *_i32(a,uint32(l1)+24)
aZ=16
a0= -16711936
H=8
a1=int32(uint32((ar^base.I32_rotr(ar,aZ))&a0)>>(uint(H)%32))^base.I32_rotr(ar,H)
*_i32(a,uint32(b)+40)=a1
as= *_i32(a,uint32(l1)+28)
a2=a1
at=int32(uint32((as^base.I32_rotr(as,aZ))&a0)>>(uint(H)%32))^base.I32_rotr(as,H)
m: *_i32(a,uint32(b)+44)=at
au=aq^y
a3=at^A
a4=a2^z
av=ao^x
goto e
l:aX= -1
aY=ao^aX
*_i32(a,uint32(b)+40)=aY
a2=aY
at=aq^aX
goto m
f: *_i32(a,uint32(b)+28)=v
*_i32(a,uint32(b)+24)=u
*_i32(a,uint32(b)+20)=B
*_i32(a,uint32(b)+16)=C
c=15
bh=v<<(uint(c)%32)
d=17
bi=bh|int32(uint32(C)>>(uint(d)%32))
*_i32(a,uint32(b)+60)=bi
bj=u<<(uint(c)%32)
bk=bj|int32(uint32(v)>>(uint(d)%32))
*_i32(a,uint32(b)+56)=bk
bl=B<<(uint(c)%32)
bm=bl|int32(uint32(u)>>(uint(d)%32))
*_i32(a,uint32(b)+52)=bm
bn=C<<(uint(c)%32)
bo=bn|int32(uint32(B)>>(uint(d)%32))
*_i32(a,uint32(b)+48)=bo
bp=bi<<(uint(c)%32)
bq=bp|int32(uint32(bn)>>(uint(d)%32))
*_i32(a,uint32(b)+76)=bq
br=bk<<(uint(c)%32)
bs=br|int32(uint32(bh)>>(uint(d)%32))
*_i32(a,uint32(b)+72)=bs
bt=bm<<(uint(c)%32)
bu=bt|int32(uint32(bj)>>(uint(d)%32))
*_i32(a,uint32(b)+68)=bu
bv=bo<<(uint(c)%32)
bw=bv|int32(uint32(bl)>>(uint(d)%32))
*_i32(a,uint32(b)+64)=bw
bx=bu<<(uint(c)%32)
by=bx|int32(uint32(br)>>(uint(d)%32))
*_i32(a,uint32(b)+100)=by
bz=bw<<(uint(c)%32)
bA=bz|int32(uint32(bt)>>(uint(d)%32))
*_i32(a,uint32(b)+96)=bA
bB=bq<<(uint(c)%32)
bC=(bB|int32(uint32(bv)>>(uint(d)%32)))<<(uint(c)%32)
bD=bC|int32(uint32(bz)>>(uint(d)%32))
*_i32(a,uint32(b)+124)=bD
bE=bs<<(uint(c)%32)
bF=(bE|int32(uint32(bp)>>(uint(d)%32)))<<(uint(c)%32)
bG=bF|int32(uint32(bB)>>(uint(d)%32))
*_i32(a,uint32(b)+120)=bG
bH=by<<(uint(c)%32)
bI=bH|int32(uint32(bE)>>(uint(d)%32))
*_i32(a,uint32(b)+116)=bI
bJ=bA<<(uint(c)%32)
bK=bJ|int32(uint32(bx)>>(uint(d)%32))
*_i32(a,uint32(b)+112)=bK
q=2
bL=bK<<(uint(q)%32)
r=30
bM=bL|int32(uint32(bH)>>(uint(r)%32))
*_i32(a,uint32(b)+172)=bM
bN=bD<<(uint(q)%32)
bO=bN|int32(uint32(bJ)>>(uint(r)%32))
*_i32(a,uint32(b)+168)=bO
bP=bG<<(uint(q)%32)
bQ=bP|int32(uint32(bC)>>(uint(r)%32))
*_i32(a,uint32(b)+164)=bQ
bR=bI<<(uint(q)%32)
bS=bR|int32(uint32(bF)>>(uint(r)%32))
*_i32(a,uint32(b)+160)=bS
*_i32(a,uint32(b)+204)=bM<<(uint(d)%32)|int32(uint32(bR)>>(uint(c)%32))
*_i32(a,uint32(b)+200)=bO<<(uint(d)%32)|int32(uint32(bL)>>(uint(c)%32))
*_i32(a,uint32(b)+196)=bQ<<(uint(d)%32)|int32(uint32(bN)>>(uint(c)%32))
*_i32(a,uint32(b)+192)=bS<<(uint(d)%32)|int32(uint32(bP)>>(uint(c)%32))
bT=int32(uint32(al)>>(uint(d)%32))
bU=bT|y<<(uint(c)%32)
bV=int32(uint32(bU)>>(uint(q)%32))
bW=int32(uint32(am)>>(uint(d)%32))
bX=bW|z<<(uint(c)%32)
bY=int32(uint32(bX)>>(uint(q)%32))
aw=bY|bT<<(uint(r)%32)
bZ=int32(uint32(aw)>>(uint(c)%32))
b0=bV<<(uint(d)%32)|bZ
*_i32(a,uint32(b)+156)=b0
b1=int32(uint32(ak)>>(uint(d)%32))
b2=b1|x<<(uint(c)%32)
ax=int32(uint32(b2)>>(uint(q)%32))
S=b1<<(uint(r)%32)|bV
b3=int32(uint32(S)>>(uint(c)%32))
b4=ax<<(uint(d)%32)|b3
*_i32(a,uint32(b)+152)=b4
b5=int32(uint32(aj)>>(uint(d)%32))
b6=b5|A<<(uint(c)%32)
ay=int32(uint32(b6)>>(uint(q)%32))
T=b5<<(uint(r)%32)|ax
b7=int32(uint32(T)>>(uint(c)%32))
b8=ay<<(uint(d)%32)|b7
*_i32(a,uint32(b)+148)=b8
az=bW<<(uint(r)%32)|ay
b9=int32(uint32(az)>>(uint(c)%32))
ca=b9|bY<<(uint(d)%32)
*_i32(a,uint32(b)+144)=ca
*_i32(a,uint32(b)+140)=S
*_i32(a,uint32(b)+136)=T
*_i32(a,uint32(b)+132)=az
*_i32(a,uint32(b)+128)=aw
*_i32(a,uint32(b)+108)=ax<<(uint(c)%32)|int32(uint32(S)>>(uint(d)%32))
*_i32(a,uint32(b)+104)=ay<<(uint(c)%32)|int32(uint32(T)>>(uint(d)%32))
*_i32(a,uint32(b)+92)=T
*_i32(a,uint32(b)+88)=az
*_i32(a,uint32(b)+84)=aw
*_i32(a,uint32(b)+80)=S
*_i32(a,uint32(b)+44)=b6
*_i32(a,uint32(b)+40)=bX
*_i32(a,uint32(b)+36)=bU
*_i32(a,uint32(b)+32)=b2
cW=bZ<<(uint(d)%32)|int32(uint32(ca)>>(uint(c)%32))
cX=188
cY=180
cZ=184
c0=b3<<(uint(d)%32)|int32(uint32(b0)>>(uint(c)%32))
c1=b7<<(uint(d)%32)|int32(uint32(b4)>>(uint(c)%32))
c2=3
c3=b9<<(uint(d)%32)|int32(uint32(b8)>>(uint(c)%32))
c4=176
goto g
h:Fn17928(m)
a=m.M
d9=m.ExcPending
if d9!=0{goto c
}
Fn17929(m,9119594,30,8411861)
a=m.M
ea=m.ExcPending
if ea!=0{goto c
}
c5=0
Fn17930(m,57,101,c5,c5)
a=m.M
eb=m.ExcPending
if eb==0{return 0
}
c:return 0
i:aS=12722
goto j
k: *_i32(a,uint32(l0)+52)=aS
*_i32(a,uint32(l0)+48)=12720
return 1
}
func Fn21978(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,iv,iw,ix,dK,dL,iy,iz,dM,dN,iA,c,iB,q,iC,p int32
var o,r,iD,dO,N,iE,ai,dP,dQ,iF,iG,dR,iH,iI,bJ,bK int32
var bL,iJ,dS,iK,bM,aB,dT,dU,dV,bN,dW,dX,bO,bP,dY,dZ int32
var bQ,bR,d0,bS,bT,d1,bU,bV,d2,d3,d4,d5,d6,d7,d8,d9 int32
var iL,bW,ea,eb,bX,ec,bY,bZ,ed,b0,b1,ee,b2,b3,ef,eg int32
var b4,eh,ei,ej,iM,ek,iN,el,iO,em,iP,en,iQ,eo,iR,ep int32
var iS,eq,iT,er,iU,es,iV,et,iW,eu,iX,ev,iY,ew,iZ,ex int32
var i0,ey,i1,ez,i2,eA,i3,i4,eB,eC,i5,i6,i7,eD,i8,b int32
var i9,aC,ja,jb,jc,F,x,jd,je,eE,jf,jg,jh,eF,ji,jj int32
var eG,jk,jl,aD,jm,R,jn,O,jo,jp,jq,eH,eI,jr,b5,js int32
var eJ,jt,eK,b6,ju,eL,jv,jw,jx,jy,jz,jA,jB,eM,jC,jD int32
var jE,eN,jF,eO,jG,jH,jI,jJ,v,jK,jL,jM,jN,jO,jP,jQ int32
var eP,jR,eQ,b7,jS,aE,eR,aF,b8,b9,eS,eT,jT,jU,ca,cb int32
var cc,eU,jV,jW,cd,jX,jY,eV,eW,ce,aj,ak,eX,eY,cf,aG int32
var jZ,al,eZ,e0,e1,j0,j1,cg,ch,e2,e3,e4,e5,e6,aH,aI int32
var e7,j2,j3,G,j4,z,j5,e8,j6,e9,ci,j7,aJ,fa,aK,cj int32
var ck,fb,fc,j8,j9,cl,cm,cn,fd,ka,kb,co,kc,kd,fe,ff int32
var ke,kf,kg,kh,ki,kj,kk,kl,km,kn,ko,fg,fh,cp,aL,kp int32
var am,fi,fj,fk,kq,kr,cq,cr,fl,fm,fn,fo,fp,aM,aN,fq int32
var ks,fr,cs,kt,aO,fs,aP,ct,cu,ft,fu,ku,kv,cv,cw,cx int32
var fv,kw,kx,cy,ky,kz,fw,fx,kA,kB,fy,kC,fz,kD,fA,cz int32
var kE,aQ,fB,aR,cA,cB,fC,fD,kF,kG,cC,cD,cE,fE,kH,kI int32
var cF,kJ,kK,fF,fG,cG,aS,cH,cI,kL,fH,kM,cJ,kN,kO,cK int32
var kP,kQ,kR,cL,kS,kT,kU,fI,kV,kW,fJ,fK,cM,kX,kY,cN int32
var kZ,t,k0,y,cO,l,k1,d,k2,k3,g,k4,k5,S,k6,P int32
var k7,A,k8,fL,T,an,fM,U,V,fN,cP,cQ,cR,cS,fO,fP int32
var fQ,n,k9,la,fR,lb,fS,cT,lc,cU,ld,le,fT,lf,H,fU int32
var cV,lg,cW,lh,I,fV,cX,li,cY,lj,fW,J,lk,aT,ll,fX int32
var B,lm,cZ,ln,fY,lo,fZ,lp,f0,lq,lr,ls,lt,lu,lv,lw int32
var lx,ly,aU,lz,lA,f1,w,f2,lB,lC,lD,f3,C,s,c0,f4 int32
var c1,aV,lE,lF,lG,ao,c2,aW,u,lH,c3,c4,c5,c6,c7,f5 int32
var f6,c8,lI,lJ,W,ap,aX,f7,aq,c9,aY,lK,lL,lM,aZ,da int32
var ar,f8,f9,db,a0,lN,as,ga,gb,gc,lO,lP,dc,dd,gd,ge int32
var gf,gg,gh,a1,a2,gi,a3,lQ,lR,lS,lT,lU,lV,lW,lX,lY int32
var lZ,l3,l4,l5,l6,l7,l8,l9,ma,mb,mc,md,me,mf,mg,mh int32
var gj,mi,gk,mj,gl,mk,ml,mm,mn,gm,mo,mp,a4,mq,mr,gn int32
var ms,gp,a5,mt,a6,gq,de,mu,mv,mw,mx,my,mz,mA,mB,mC int32
var mD,mE,gr,mF,mG,gs,mH,mI,df,dg,e,dh,gt,D,at,au int32
var gu,gv,di,a7,mJ,av,gw,gx,gy,mK,mL,dj,dk,gz,gA,gB int32
var gC,gD,a8,a9,mM,mN,X,ba,gE,gF,mO,gG,gH,gI,gJ,mP int32
var dl,mQ,mR,mS,mT,mU,mV,mW,mX,mY,mZ,gK,gL,aw,bb,m0 int32
var m1,m2,Y,m3,m4,m5,m6,m7,m8,m9,gM,na,nb,nc,nd,ne int32
var nf,ng,Q,bc,gN,gO,nh,gP,gQ,gR,gS,ni,dm,nj,Z,bd int32
var gT,gU,nk,gV,gW,gX,gY,nl,dn,nm,aa,be,gZ,g0,nn,g1 int32
var g2,g3,g4,no,do,ab,bf,g5,g6,np,g7,g8,g9,ha,nq,dp int32
var ac,bg,hb,hc,nr,hd,he,hf,hg,ns,dq,hh,hi,ax,bh,nt int32
var nu,nv,ad,ae,bi,hj,hk,nw,hl,hm,hn,ho,nx,bj,ny,nz int32
var nA,nB,af,bk,hp,hq,nC,hr,hs,ht,hu,nD,bl,nE,nF,nG int32
var nH,hv,ag,bm,hw,hx,nI,hy,hz,hA,hB,nJ,bn,nK,nL,nM int32
var nN,hC,h,f,i,j,k,nO,nP,nQ,nR,nS,dr,nT,hD,hE int32
var nU,hF,ds,nV,bo,hG,bp,dt,du,hH,hI,nW,nX,dv,dw,dx int32
var hJ,nY,nZ,dy,n0,n1,hK,hL,n2,n3,n4,dz,n5,E,dA,dB int32
var n6,n7,n8,n9,dC,dD,dE,oa,ob,bq,oc int32
var od,oe,of,og,hM,ah,dF,hN,ay,hO,az,hP,hQ,br,hR,hS int64
var bs,hT,hU,bt,hV,hW,bu,hX,hY,bv,hZ,h0,bw,h1,h2,bx int64
var h3,h4,by,h5,h6,bz,h7,h8,bA,h9,ia,bB,ib,ic,bC,id int64
var ie,bD,ig,ih,bE,ii,ij,dG,ik,K,dH,aA,il,im,in,bF int64
var dI,io,ip,iq,bG,ir,bH,is,it,bI,iu,dJ,oh,oi,oj,ok int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=iM,iN,iO,iP,iQ,iR,iS,iT,iU,iV,iW,iX,iY,iZ,i0,i1
_,_,_,_,_,_,_,_=i2,i3,i4,lz,lU,l5,nz,oh
L=0
iv=m.G0
iw=m.G4
if iv-iw<65536{goto ay
}
ix=m.G0
m.G0=ix-32
if l0==0{bq=L
goto k
}
dK= *_i32(a,uint32(l0)+8)
if dK==4096{goto y
}
if dK!=0{bq=L
goto k
}
dL=l0+24
if dL==0{goto az
}
iy= *_i32(a,uint32(l0+40))
iz= *(*int32)(unsafe.Add(a,_consts[22]))
od= *_i64(a,uint32(dL))
oe= *(*int64)(unsafe.Add(a,_consts[23]))
of= *_i64(a,uint32(l0+32))
og= *(*int64)(unsafe.Add(a,_consts[24]))
dM=base.B2i32(base.I64_extend_i32_u(iy^iz)|(od^oe|(of^og))==0)
aA:if dM!=0{goto y
}
dN=0
dC=dN
dD=L
dE=dN
z:Fn17345(m,dC)
a=m.M
oa=m.ExcPending
if oa!=0{goto a
}
Fn19369(m,dE)
a=m.M
ob=m.ExcPending
if ob!=0{goto a
}
bq=dD
k:oc=m.G0
m.G0=oc+32
return bq
ay:base.Wasm_trap_unreachable()
for{}
y:iA= *_i32(a,uint32(l0))
c=Fn19368(m,iA)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
if c==0{bq=L
goto k
}
*_i32(a,uint32(l0)+52)=l2
*_i32(a,uint32(l0)+48)=l1
q=Fn17344(m)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
if q!=0{goto aB
}
aC:p= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(l0)+20)
r= *_i32(a,uint32(l0)+16)
iD= *_i32(a,uint32(l0)+56)
dO= *_i32(a,uint32(l0)+60)
N=0
iE=m.G0
ai=iE-32
m.G0=ai
dP= *_i32(a,uint32(c)+12)
dQ= *_i32(a,uint32(dP)+56)
if dQ!=0{goto aD
}
dR= *_i32(a,uint32(dP)+52)
if dR!=0{goto aE
}
if p<2048{goto A
}
if o!=2{goto A
}
if r!=0{goto aF
}
aG:eh=base.I32_rotl(p-2048,int32(23))
if base.B2i32(uint32(eh)<=26)&(int32(base.Ui32(int32(67115285))>>(uint(eh)%32))&1)==0{goto aH
}
l:eB= *_i32(a,uint32(c)+4)
eC=Fn18739(m,eB,5)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
if eC!=0{goto aI
}
eD=0
aJ:if eD==0{cJ=N
goto B
}
i8= *_i32(a,uint32(c)+4)
b=Fn17281(m,i8)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
if b==0{cJ=N
goto B
}
if r!=0{F=r
goto m
}
aC=Fn17308(m)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
if aC==0{goto aK
}
jb=Fn17316(m,aC,65537)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
if jb!=0{F=aC
goto m
}
cH=N
cI=aC
C:Fn17307(m,cI)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
fH=cH
aL:Fn17285(m,b)
a=m.M
kM=m.ExcPending
if kM!=0{goto a
}
cJ=fH
B:E=cJ
e:m.G0=ai+32
if E==0{dC=q
dD=L
dE=c
goto z
}
dA=c+48
dB=l0+24
n6= *_i32(a,uint32(dB)+16)
*_i32(a,uint32(dA)+16)=n6
oj= *_i64(a,uint32(dB)+8)
*_i64(a,uint32(dA)+8)=oj
ok= *_i64(a,uint32(dB))
*_i64(a,uint32(dA))=ok
n7= *_i32(a,uint32(c)+88)
*_i32(a,uint32(c)+88)=n7& -61441
n8= *_i32(a,uint32(l0)+8)
n9= *_i32(a,uint32(c)+88)
*_i32(a,uint32(c)+88)=n9|n8
dC=q
dD=c
dE=0
goto z
az:dM=1
goto aA
a:return 0
aB: *_i32(a,uint32(q)+8)=14788
*_i32(a,uint32(q)+4)=l0
*_i32(a,uint32(q))=2
goto aC
aD:iF=m.T0[dQ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,p,o,r,q)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
E=iF
goto e
aE:if o!=2{E=0
goto e
}
iH=m.T0[dR].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,p,r,q)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
E=iH
goto e
D:Fn17928(m)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
Fn17929(m,9126105,299,8764623)
a=m.M
n4=m.ExcPending
if n4!=0{goto a
}
dz=0
Fn17930(m,4,178,dz,dz)
a=m.M
n5=m.ExcPending
if n5!=0{goto a
}
E=dz
goto e
aM:t=Fn19435(m)
a=m.M
k0=m.ExcPending
if k0!=0{goto a
}
if t!=0{goto aN
}
aO:if t==0{goto aP
}
y= -1
cO=1
l=Fn19435(m)
a=m.M
k1=m.ExcPending
if k1!=0{goto a
}
if l!=0{goto aQ
}
aR:if l==0{goto E
}
d=Fn19435(m)
a=m.M
k2=m.ExcPending
if k2!=0{goto a
}
if d!=0{goto aS
}
aT:if d==0{goto E
}
k3= *_i32(a,uint32(c)+4)
g=Fn17281(m,k3)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
if g==0{goto aU
}
Fn17286(m,g)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
S=Fn17288(m,g)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
P=Fn17288(m,g)
a=m.M
k7=m.ExcPending
if k7!=0{goto a
}
A=Fn17288(m,g)
a=m.M
k8=m.ExcPending
if k8!=0{goto a
}
if A==0{h=y
f=g
i=t
j=cO
k=d
goto b
}
fL=o&3
T=base.I32_div_u_s(p,o)
an=p-T*o
fM=0
if 4<=uint32(o){goto aV
}
cQ=fM
aW:cR=cQ
cS=ai+cQ<<2
fO=fL
aX: *_i32(a,uint32(cS))=T+base.B2i32(cR<an)
fP=1
fQ=fO-fP
if fQ!=0{cR=cR+fP
cS=cS+4
fO=fQ
goto aX
}
aY:n=1
k9= *_i32(a,uint32(c)+112)
*_i32(a,uint32(c)+112)=k9+n
la= *_i32(a,uint32(c)+16)
if la==0{goto aZ
}
a0:fS= *_i32(a,uint32(c)+24)
if fS!=0{cU=fS
goto F
}
cT=Fn17309(m)
a=m.M
lc=m.ExcPending
if lc!=0{goto a
}
*_i32(a,uint32(c)+24)=cT
if cT!=0{cU=cT
goto F
}
h=y
f=g
i=t
j=n
k=d
b:Fn19439(m,i)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
Fn19439(m,l)
a=m.M
nP=m.ExcPending
if nP!=0{goto a
}
Fn19439(m,k)
a=m.M
nQ=m.ExcPending
if nQ!=0{goto a
}
if j!=0{goto a1
}
hD=h
a2:if f!=0{goto a3
}
G:Fn17285(m,f)
a=m.M
n2=m.ExcPending
if n2!=0{goto a
}
E=hD
goto e
H:Fn17928(m)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
Fn17929(m,9126105,304,8764623)
a=m.M
kY=m.ExcPending
if kY!=0{goto a
}
cN=0
Fn17930(m,4,165,cN,cN)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto a
}
E=cN
goto e
I:if p<1024{goto a4
}
if uint32(p)<4096{goto a5
}
if uint32(p)<8192{goto a6
}
fK=5
a7:cM=fK
J:if o<=cM{goto aM
}
goto H
a8:kV=Fn17340(m,r)
a=m.M
if kV==0{goto a9
}
kW=Fn17326(m,r,24142280)
a=m.M
fJ=base.B2i32(0<kW)
ba:if fJ==0{goto D
}
if o<2{goto H
}
goto I
bb:kT=Fn17340(m,r)
a=m.M
if kT==0{goto bc
}
kU=Fn17326(m,r,24142280)
a=m.M
fI=base.B2i32(0<kU)
bd:if fI!=0{goto I
}
goto D
A:if p<=511{goto be
}
if r!=0{goto a8
}
Fn17928(m)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
Fn17929(m,9126105,294,8764623)
a=m.M
kR=m.ExcPending
if kR!=0{goto a
}
cL=0
Fn17930(m,4,101,cL,cL)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
E=cL
goto e
aF:bJ=0
bK= *_i32(a,uint32(r)+4)
bL=bK-1
iJ=int32(*_u8(a,uint32(r)+16))
if iJ&4!=0{goto bf
}
if bK==0{goto bg
}
iL= *_i32(a,uint32(r))
bW= *_i32(a,uint32(iL+bL<<2))
ea=0
eb=16
bX=int32(uint32(bW)>>(uint(eb)%32))
if bX!=0{goto bh
}
ec=ea
bi:if bX!=0{goto bj
}
bY=bW
bk:bZ=int32(uint32(bY)>>8)
if bZ!=0{goto bl
}
ed=0
bm:if bZ!=0{goto bn
}
b0=bY
bo:b1=int32(uint32(b0)>>4)
if b1!=0{goto bp
}
ee=0
bq:if b1!=0{goto br
}
b2=b0
bs:b3=int32(uint32(b2)>>2)
if b3!=0{goto bt
}
ef=0
bu:if b3!=0{goto bv
}
eg=b2
bw:b4=bL<<5|base.B2i32(bW!=ea)|ec|ed|ee|ef+base.B2i32(1<uint32(eg))
K:if b4<17{goto bb
}
goto aG
bf:dS= *_i32(a,uint32(r)+8)
if 0<dS{goto bx
}
d8=bJ
by:if bK!=0{goto bz
}
d9=0
bA:b4=d9
goto K
bx:iK= *_i32(a,uint32(r))
bM=iK
aB=bL
dT=bJ
dU=dS
dV=bJ
bB:if aB!=0{goto bC
}
bN= -1
bD:dW=0
dX=16
bO= *_i32(a,uint32(bM))
bP=int32(uint32(bO)>>(uint(dX)%32))
if bP!=0{goto bE
}
dY=dW
bF:dZ=0
if bP!=0{goto bG
}
bQ=bO
bH:bR=int32(uint32(bQ)>>8)
if bR!=0{goto bI
}
d0=dZ
bJ:if bR!=0{goto bK
}
bS=bQ
bL:bT=int32(uint32(bS)>>4)
if bT!=0{goto bM
}
d1=0
bN:if bT!=0{goto bO
}
bU=bS
bP:bV=int32(uint32(bU)>>2)
if bV!=0{goto bQ
}
d2=0
bR:if bV!=0{goto bS
}
d3=bU
bT:if aB!=0{goto bU
}
d4=dY|base.B2i32(bO!=dZ)|d0|d1|d2+base.B2i32(1<uint32(d3))
bV:d5=(bN^-1)&32+dT+d4
d6=1
d7=dU-d6
if d7!=0{bM=bM+4
aB=aB-d6
dT=d5
dU=d7
dV=bN
goto bB
}
d8=d5
goto by
bC:bN=dV
goto bD
bE:dY=dX
goto bF
bG:bQ=bP
goto bH
bI:d0=8
goto bJ
bK:bS=bR
goto bL
bM:d1=4
goto bN
bO:bU=bT
goto bP
bQ:d2=2
goto bR
bS:d3=bV
goto bT
bU:d4=dW
goto bV
bz:d9=d8
goto bA
bg:b4=0
goto K
bh:ec=eb
goto bi
bj:bY=bX
goto bk
bl:ed=8
goto bm
bn:b0=bZ
goto bo
bp:ee=4
goto bq
br:b2=b1
goto bs
bt:ef=2
goto bu
bv:eg=b3
goto bw
aH:if 687736<p{goto l
}
if p<8{goto l
}
hM=base.I64_extend_i32_u(p)*181704
ah=hM
ei=0
bW:ej=ei+262144
dF=int64(uint64(ah)>>1)
if 1048575<uint64(ah){ah=dF
ei=ej
goto bW
}
iM=base.B2i32(741455<uint64(ah))
if 741455<uint64(ah){goto bX
}
ek=0
bY:if 741455<uint64(ah){goto bZ
}
hN=18
b0:ay=int64(uint64(dF*dF)>>(uint(hN)%64))
iN=base.B2i32(370727<uint64(ay))
if 370727<uint64(ay){goto b1
}
el=0
b2:if 370727<uint64(ay){goto b3
}
hO=18
b4:az=int64(uint64(ay*ay)>>(uint(hO)%64))
iO=base.B2i32(370727<uint64(az))
if 370727<uint64(az){goto b5
}
em=0
b6:if 370727<uint64(az){goto b7
}
hP=18
b8:hQ=int64(uint64(az*az)>>(uint(hP)%64))
br=hQ*hQ
iP=base.B2i32(137438953471<uint64(br))
if 137438953471<uint64(br){goto b9
}
en=0
ca:if 137438953471<uint64(br){goto cb
}
hR=18
cc:hS=int64(uint64(br)>>(uint(hR)%64))
bs=hS*hS
iQ=base.B2i32(137438953471<uint64(bs))
if 137438953471<uint64(bs){goto cd
}
eo=0
ce:if 137438953471<uint64(bs){goto cf
}
hT=18
cg:hU=int64(uint64(bs)>>(uint(hT)%64))
bt=hU*hU
iR=base.B2i32(137438953471<uint64(bt))
if 137438953471<uint64(bt){goto ch
}
ep=0
ci:if 137438953471<uint64(bt){goto cj
}
hV=18
ck:hW=int64(uint64(bt)>>(uint(hV)%64))
bu=hW*hW
iS=base.B2i32(137438953471<uint64(bu))
if 137438953471<uint64(bu){goto cl
}
eq=0
cm:if 137438953471<uint64(bu){goto cn
}
hX=18
co:hY=int64(uint64(bu)>>(uint(hX)%64))
bv=hY*hY
iT=base.B2i32(137438953471<uint64(bv))
if 137438953471<uint64(bv){goto cp
}
er=0
cq:if 137438953471<uint64(bv){goto cr
}
hZ=18
cs:h0=int64(uint64(bv)>>(uint(hZ)%64))
bw=h0*h0
iU=base.B2i32(137438953471<uint64(bw))
if 137438953471<uint64(bw){goto ct
}
es=0
cu:if 137438953471<uint64(bw){goto cv
}
h1=18
cw:h2=int64(uint64(bw)>>(uint(h1)%64))
bx=h2*h2
iV=base.B2i32(137438953471<uint64(bx))
if 137438953471<uint64(bx){goto cx
}
et=0
cy:if 137438953471<uint64(bx){goto cz
}
h3=18
cA:h4=int64(uint64(bx)>>(uint(h3)%64))
by=h4*h4
iW=base.B2i32(137438953471<uint64(by))
if 137438953471<uint64(by){goto cB
}
eu=0
cC:if 137438953471<uint64(by){goto cD
}
h5=18
cE:h6=int64(uint64(by)>>(uint(h5)%64))
bz=h6*h6
iX=base.B2i32(137438953471<uint64(bz))
if 137438953471<uint64(bz){goto cF
}
ev=0
cG:if 137438953471<uint64(bz){goto cH
}
h7=18
cI:h8=int64(uint64(bz)>>(uint(h7)%64))
bA=h8*h8
iY=base.B2i32(137438953471<uint64(bA))
if 137438953471<uint64(bA){goto cJ
}
ew=0
cK:if 137438953471<uint64(bA){goto cL
}
h9=18
cM:ia=int64(uint64(bA)>>(uint(h9)%64))
bB=ia*ia
iZ=base.B2i32(137438953471<uint64(bB))
if 137438953471<uint64(bB){goto cN
}
ex=0
cO:if 137438953471<uint64(bB){goto cP
}
ib=18
cQ:ic=int64(uint64(bB)>>(uint(ib)%64))
bC=ic*ic
i0=base.B2i32(137438953471<uint64(bC))
if 137438953471<uint64(bC){goto cR
}
ey=0
cS:if 137438953471<uint64(bC){goto cT
}
id=18
cU:ie=int64(uint64(bC)>>(uint(id)%64))
bD=ie*ie
i1=base.B2i32(137438953471<uint64(bD))
if 137438953471<uint64(bD){goto cV
}
ez=0
cW:if 137438953471<uint64(bD){goto cX
}
ig=18
cY:ih=int64(uint64(bD)>>(uint(ig)%64))
bE=ih*ih
i2=base.B2i32(137438953471<uint64(bE))
if 137438953471<uint64(bE){goto cZ
}
eA=0
c0:if 137438953471<uint64(bE){goto c1
}
ii=18
c2:ij=int64(uint64(bE)>>(uint(ii)%64))
dG=18
ik=base.I64_div_u_s(base.I64_extend_i32_u(ej|(ek|el|em|en|eo|ep)+eq+er+es+et+eu+ev+ew+ex+ey+ez+eA+base.B2i32(137438953471<uint64(ij*ij)))<<(uint(dG)%64),int64(378193))
K=63
dH=0
aA=int64(uint64(int64(uint64(ik*hM)>>(uint(dG)%64))*ik)>>(uint(dG)%64))
c3:il=1
im=dH<<(uint(il)%64)
in=im|il
bF=dH*in*6
i3=base.B2i32(uint64(bF)<uint64(int64(uint64(aA)>>(uint(K)%64))))
if uint64(bF)<uint64(int64(uint64(aA)>>(uint(K)%64))){goto c4
}
dI=im
c5:io=1
ip=dI<<(uint(io)%64)
iq=ip|io
bG=dI*iq*6
ir= -1
bH=K-3
is=0
if uint64(bF)<uint64(int64(uint64(aA)>>(uint(K)%64))){goto c6
}
it=is
c7:bI=it+aA
i4=base.B2i32(uint64(bG)<uint64(int64(uint64(bI)>>(uint(bH)%64))))
if uint64(bG)<uint64(int64(uint64(bI)>>(uint(bH)%64))){goto c8
}
iu=is
c9:if uint64(bG)<uint64(int64(uint64(bI)>>(uint(bH)%64))){goto da
}
dJ=ip
db:if 5<K{K=K-6
dH=dJ
aA=iu+bI
goto c3
}
oh=base.I64_div_u_s(int64(uint64(dJ*2064801792)>>18)-1229455,int64(181704))
goto l
bX:ek=131072
goto bY
bZ:hN=19
goto b0
b1:el=65536
goto b2
b3:hO=19
goto b4
b5:em=32768
goto b6
b7:hP=19
goto b8
b9:en=16384
goto ca
cb:hR=19
goto cc
cd:eo=8192
goto ce
cf:hT=19
goto cg
ch:ep=4096
goto ci
cj:hV=19
goto ck
cl:eq=2048
goto cm
cn:hX=19
goto co
cp:er=1024
goto cq
cr:hZ=19
goto cs
ct:es=512
goto cu
cv:h1=19
goto cw
cx:et=256
goto cy
cz:h3=19
goto cA
cB:eu=128
goto cC
cD:h5=19
goto cE
cF:ev=64
goto cG
cH:h7=19
goto cI
cJ:ew=32
goto cK
cL:h9=19
goto cM
cN:ex=16
goto cO
cP:ib=19
goto cQ
cR:ey=8
goto cS
cT:id=19
goto cU
cV:ez=4
goto cW
cX:ig=19
goto cY
cZ:eA=2
goto c0
c1:ii=19
goto c2
c4:dI=in
goto c5
c6:it=(bF^ir)<<(uint(K)%64)
goto c7
c8:iu=(bG^ir)<<(uint(bH)%64)
goto c9
da:dJ=iq
goto db
aI:i6=Fn19279(m,eB,eC)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
eD=i6
goto aJ
m:x=0
if p<=2047{goto dc
}
jg=Fn17340(m,F)
a=m.M
if jg==0{goto dd
}
jh=Fn17326(m,F,24142280)
a=m.M
eF=base.B2i32(0<jh)
de:if eF==0{goto df
}
Fn17286(m,b)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
aD=Fn17288(m,b)
a=m.M
jm=m.ExcPending
if jm!=0{goto a
}
R=Fn17288(m,b)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
O=Fn17288(m,b)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
if aD==0{v=x
goto d
}
if R==0{v=x
goto d
}
if O==0{v=x
goto d
}
jp= *_i32(a,uint32(R)+16)
*_i32(a,uint32(R)+16)=jp|4
jq= *_i32(a,uint32(O)+16)
*_i32(a,uint32(O)+16)=jq|4
eH= *_i32(a,uint32(c)+28)
if eH==0{goto dg
}
b5=eH
dh:js= *_i32(a,uint32(c)+32)
if js==0{goto di
}
if b5!=0{b6=b5
goto L
}
v=x
d:Fn17314(m,R)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
Fn17314(m,O)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
Fn17314(m,aD)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
if v==0{goto dj
}
dk:if b!=0{goto dl
}
M:ce=v
N:if ce==0{aS=N
goto O
}
aj= *_i32(a,uint32(c)+28)
ak= *_i32(a,uint32(c)+32)
if ak!=0{goto dm
}
eX=0
dn:if eX==0{goto do
}
cf= *_i32(a,uint32(aj)+12)
if cf!=0{goto dp
}
aG=1
dq:jZ= *_i32(a,uint32(ak)+12)
if cf!=jZ{aH=aG
goto f
}
al= *_i32(a,uint32(aj)+4)
eZ= *_i32(a,uint32(ak)+4)
if eZ<al{aH=aG
goto f
}
if cf!=0{goto dr
}
e0= -1
ds:if al<eZ{goto P
}
if al<=0{goto dt
}
e1=al<<2-4
j0= *_i32(a,uint32(aj))
j1= *_i32(a,uint32(ak))
cg=e1+j0
ch=j1+e1
e2=al+1
du:e3= *_i32(a,uint32(cg))
e4= *_i32(a,uint32(ch))
if uint32(e4)<uint32(e3){aH=aG
goto f
}
if uint32(e3)<uint32(e4){goto P
}
e5=4
e6=e2-1
if 2<=e6{cg=cg-e5
ch=ch-e5
e2=e6
goto du
}
aI=0
n:if aI<0{goto dv
}
dw:e7=Fn19428(m,c,p,F,b)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
if e7<0{aS=N
goto O
}
if e7==0{goto m
}
Fn17286(m,b)
a=m.M
j3=m.ExcPending
if j3!=0{goto a
}
G=Fn17288(m,b)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
z=Fn17288(m,b)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
if z==0{goto dx
}
ke= *_i32(a,uint32(z)+16)
*_i32(a,uint32(z)+16)=ke|4
kf=Fn17316(m,z,2)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
if kf==0{goto g
}
kh= *_i32(a,uint32(c)+20)
ki= *_i32(a,uint32(c)+16)
kj=Fn17298(m,G,z,kh,ki,b)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
if kj==0{goto g
}
kl= *_i32(a,uint32(c)+24)
km= *_i32(a,uint32(c)+16)
kn=Fn17298(m,G,G,kl,km,b)
a=m.M
ko=m.ExcPending
if ko!=0{goto a
}
if kn==0{goto g
}
if G!=0{goto dy
}
fg=0
dz:if fg==0{goto dA
}
cp= *_i32(a,uint32(z)+12)
if cp!=0{goto dB
}
aL=1
dC:kp= *_i32(a,uint32(G)+12)
if cp!=kp{aM=aL
goto h
}
am= *_i32(a,uint32(z)+4)
fi= *_i32(a,uint32(G)+4)
if fi<am{aM=aL
goto h
}
if cp!=0{goto dD
}
fj= -1
dE:if am<fi{goto Q
}
if am<=0{goto dF
}
fk=am<<2-4
kq= *_i32(a,uint32(z))
kr= *_i32(a,uint32(G))
cq=fk+kq
cr=kr+fk
fl=am+1
dG:fm= *_i32(a,uint32(cq))
fn= *_i32(a,uint32(cr))
if uint32(fn)<uint32(fm){aM=aL
goto h
}
if uint32(fm)<uint32(fn){goto Q
}
fo=4
fp=fl-1
if 2<=fp{cq=cq-fo
cr=cr-fo
fl=fp
goto dG
}
aN=0
o:if aN!=0{goto g
}
if b!=0{goto dH
}
R:cG=1
S:aS=cG
O:if r!=0{fH=aS
goto aL
}
cH=aS
cI=F
goto C
aK:cH=N
cI=0
goto C
dc:Fn17928(m)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
Fn17929(m,9126074,97,8590194)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
eE=0
Fn17930(m,4,120,eE,eE)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
ce=0
goto N
dd:eF=0
goto de
df:Fn17928(m)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
Fn17929(m,9126074,103,8590194)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
eG=0
Fn17930(m,4,178,eG,eG)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
ce=0
goto N
dg:eI=Fn17309(m)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
*_i32(a,uint32(c)+28)=eI
b5=eI
goto dh
L:ju= *_i32(a,uint32(b6)+16)
*_i32(a,uint32(b6)+16)=ju|4
eL= *_i32(a,uint32(c)+32)
jv= *_i32(a,uint32(eL)+16)
*_i32(a,uint32(eL)+16)=jv|4
jw= *_i32(a,uint32(c)+28)
jx=Fn19424(m,jw,R,p,F,b,q,iD)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
if jx==0{v=x
goto d
}
jz= *_i32(a,uint32(c)+32)
jA=Fn19424(m,jz,O,p,F,b,q,dO)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
if jA==0{v=x
goto d
}
dI:eM=Fn19427(m,aD,R,O,p)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
if eM<0{v=x
goto d
}
if eM==0{goto T
}
jD= *_i32(a,uint32(c)+28)
jE= *_i32(a,uint32(c)+32)
eN=Fn19427(m,aD,jD,jE,p)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
if eN<0{v=x
goto d
}
if eN==0{goto T
}
eO=1
jG= *_i32(a,uint32(c)+112)
*_i32(a,uint32(c)+112)=jG+eO
v=eO
goto d
di:eJ=Fn17309(m)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
*_i32(a,uint32(c)+32)=eJ
eK= *_i32(a,uint32(c)+28)
if eK==0{v=x
goto d
}
if eJ==0{v=x
goto d
}
b6=eK
goto L
dJ:v=x
goto d
T:jH= *_i32(a,uint32(c)+32)
jI=Fn19424(m,jH,O,p,F,b,q,dO)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
if jI!=0{goto dI
}
goto dJ
dj:jN= *_i32(a,uint32(c)+28)
Fn17305(m,jN)
a=m.M
jO=m.ExcPending
if jO!=0{goto a
}
*_i32(a,uint32(c)+28)=0
jP= *_i32(a,uint32(c)+32)
Fn17305(m,jP)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
*_i32(a,uint32(c)+32)=0
goto dk
dl:eP= *_i32(a,uint32(b)+36)
if eP!=0{goto dK
}
jR= *_i32(a,uint32(b)+24)
eQ=jR-1
*_i32(a,uint32(b)+24)=eQ
b7= *_i32(a,uint32(b)+32)
jS= *_i32(a,uint32(b)+20)
aE= *_i32(a,uint32(jS+eQ<<2))
if uint32(b7)<=uint32(aE){goto U
}
eR= *_i32(a,uint32(b)+12)
aF=b7-aE
*_i32(a,uint32(b)+12)=eR-aF
b8=1
b9=(eR-b8)&15
if aF&b8==0{ca=aF
cb=b9
goto V
}
eS=1
eT=aF-eS
if b9!=0{ca=eT
cb=b9-eS
goto V
}
jT= *_i32(a,uint32(b)+4)
jU= *_i32(a,uint32(jT)+320)
*_i32(a,uint32(b)+4)=jU
ca=eT
cb=15
V:if b7==aE+b8{goto U
}
cc=cb
eU=ca
dL:if cc==0{goto dM
}
cd=cc-1
dN:if cd!=0{goto dO
}
jX= *_i32(a,uint32(b)+4)
jY= *_i32(a,uint32(jX)+320)
*_i32(a,uint32(b)+4)=jY
eV=15
dP:eW=eU-2
if eW!=0{cc=eV
eU=eW
goto dL
}
U: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=aE
goto M
dK: *_i32(a,uint32(b)+36)=eP-1
goto M
dM:jV= *_i32(a,uint32(b)+4)
jW= *_i32(a,uint32(jV)+320)
*_i32(a,uint32(b)+4)=jW
cd=15
goto dN
dO:eV=cd-1
goto dP
dm:eX=aj
goto dn
do:if aj!=0{goto dQ
}
eY=base.B2i32(ak!=0)
dR:aI=eY
goto n
dQ:eY= -1
goto dR
dp:aG= -1
goto dq
f:aI=aH
goto n
dr:e0=1
goto ds
P:aH=e0
goto f
dt:aI=0
goto n
dv:oi= *_i64(a,uint32(c)+28)
*_i64(a,uint32(c)+28)=base.I64_rotl(oi,int64(32))
goto dw
dx:if b!=0{goto dS
}
W:cG=0
goto S
dS:e8= *_i32(a,uint32(b)+36)
if e8!=0{goto dT
}
j6= *_i32(a,uint32(b)+24)
e9=j6-1
*_i32(a,uint32(b)+24)=e9
ci= *_i32(a,uint32(b)+32)
j7= *_i32(a,uint32(b)+20)
aJ= *_i32(a,uint32(j7+e9<<2))
if uint32(ci)<=uint32(aJ){goto X
}
fa= *_i32(a,uint32(b)+12)
aK=ci-aJ
*_i32(a,uint32(b)+12)=fa-aK
cj=1
ck=(fa-cj)&15
if aK&cj==0{cl=aK
cm=ck
goto Y
}
fb=1
fc=aK-fb
if ck!=0{cl=fc
cm=ck-fb
goto Y
}
j8= *_i32(a,uint32(b)+4)
j9= *_i32(a,uint32(j8)+320)
*_i32(a,uint32(b)+4)=j9
cl=fc
cm=15
Y:if ci==aJ+cj{goto X
}
cn=cm
fd=cl
dU:if cn==0{goto dV
}
co=cn-1
dW:if co!=0{goto dX
}
kc= *_i32(a,uint32(b)+4)
kd= *_i32(a,uint32(kc)+320)
*_i32(a,uint32(b)+4)=kd
fe=15
dY:ff=fd-2
if ff!=0{cn=fe
fd=ff
goto dU
}
X: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=aJ
goto W
dT: *_i32(a,uint32(b)+36)=e8-1
goto W
dV:ka= *_i32(a,uint32(b)+4)
kb= *_i32(a,uint32(ka)+320)
*_i32(a,uint32(b)+4)=kb
co=15
goto dW
dX:fe=co-1
goto dY
g:Fn17928(m)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
Fn17929(m,9126074,470,8464077)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
fy=0
Fn17930(m,4,177,fy,fy)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
if b!=0{goto dZ
}
Z:cG=0
goto S
dy:fg=z
goto dz
dA:if z!=0{goto d0
}
fh=base.B2i32(G!=0)
d1:aN=fh
goto o
d0:fh= -1
goto d1
dB:aL= -1
goto dC
h:aN=aM
goto o
dD:fj=1
goto dE
Q:aM=fj
goto h
dF:aN=0
goto o
dH:fq= *_i32(a,uint32(b)+36)
if fq!=0{goto d2
}
ks= *_i32(a,uint32(b)+24)
fr=ks-1
*_i32(a,uint32(b)+24)=fr
cs= *_i32(a,uint32(b)+32)
kt= *_i32(a,uint32(b)+20)
aO= *_i32(a,uint32(kt+fr<<2))
if uint32(cs)<=uint32(aO){goto aa
}
fs= *_i32(a,uint32(b)+12)
aP=cs-aO
*_i32(a,uint32(b)+12)=fs-aP
ct=1
cu=(fs-ct)&15
if aP&ct==0{cv=aP
cw=cu
goto ab
}
ft=1
fu=aP-ft
if cu!=0{cv=fu
cw=cu-ft
goto ab
}
ku= *_i32(a,uint32(b)+4)
kv= *_i32(a,uint32(ku)+320)
*_i32(a,uint32(b)+4)=kv
cv=fu
cw=15
ab:if cs==aO+ct{goto aa
}
cx=cw
fv=cv
d3:if cx==0{goto d4
}
cy=cx-1
d5:if cy!=0{goto d6
}
ky= *_i32(a,uint32(b)+4)
kz= *_i32(a,uint32(ky)+320)
*_i32(a,uint32(b)+4)=kz
fw=15
d7:fx=fv-2
if fx!=0{cx=fw
fv=fx
goto d3
}
aa: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=aO
goto R
d2: *_i32(a,uint32(b)+36)=fq-1
goto R
d4:kw= *_i32(a,uint32(b)+4)
kx= *_i32(a,uint32(kw)+320)
*_i32(a,uint32(b)+4)=kx
cy=15
goto d5
d6:fw=cy-1
goto d7
dZ:fz= *_i32(a,uint32(b)+36)
if fz!=0{goto d8
}
kD= *_i32(a,uint32(b)+24)
fA=kD-1
*_i32(a,uint32(b)+24)=fA
cz= *_i32(a,uint32(b)+32)
kE= *_i32(a,uint32(b)+20)
aQ= *_i32(a,uint32(kE+fA<<2))
if uint32(cz)<=uint32(aQ){goto ac
}
fB= *_i32(a,uint32(b)+12)
aR=cz-aQ
*_i32(a,uint32(b)+12)=fB-aR
cA=1
cB=(fB-cA)&15
if aR&cA==0{cC=aR
cD=cB
goto ad
}
fC=1
fD=aR-fC
if cB!=0{cC=fD
cD=cB-fC
goto ad
}
kF= *_i32(a,uint32(b)+4)
kG= *_i32(a,uint32(kF)+320)
*_i32(a,uint32(b)+4)=kG
cC=fD
cD=15
ad:if cz==aQ+cA{goto ac
}
cE=cD
fE=cC
d9:if cE==0{goto ea
}
cF=cE-1
eb:if cF!=0{goto ec
}
kJ= *_i32(a,uint32(b)+4)
kK= *_i32(a,uint32(kJ)+320)
*_i32(a,uint32(b)+4)=kK
fF=15
ed:fG=fE-2
if fG!=0{cE=fF
fE=fG
goto d9
}
ac: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=aQ
goto Z
d8: *_i32(a,uint32(b)+36)=fz-1
goto Z
ea:kH= *_i32(a,uint32(b)+4)
kI= *_i32(a,uint32(kH)+320)
*_i32(a,uint32(b)+4)=kI
cF=15
goto eb
ec:fF=cF-1
goto ed
be:Fn17928(m)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
Fn17929(m,9126105,290,8764623)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
cK=0
Fn17930(m,4,120,cK,cK)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
E=cK
goto e
bc:fI=0
goto bd
a9:fJ=0
goto ba
a4:cM=2
goto J
a5:cM=3
goto J
a6:fK=4
goto a7
aN: *_i32(a,uint32(t)+24)=11899
goto aO
aP:E=0
goto e
E:h=y
f=L
i=t
j=cO
k=0
goto b
aQ: *_i32(a,uint32(l)+24)=11899
goto aR
aS: *_i32(a,uint32(d)+24)=11899
goto aT
aU:h=y
f=0
i=t
j=cO
k=d
goto b
aV:U=fM
V=ai
ee: *_i32(a,uint32(V))=T+base.B2i32(U<an)
*_i32(a,uint32(V+12))=T+base.B2i32(U+3<an)
*_i32(a,uint32(V+8))=T+base.B2i32(U+2<an)
fN=4
*_i32(a,uint32(V+fN))=T+base.B2i32(U+1<an)
cP=U+fN
if cP!=o&-4{U=cP
V=V+16
goto ee
}
if fL==0{goto aY
}
cQ=cP
goto aW
aZ:fR=Fn17308(m)
a=m.M
lb=m.ExcPending
if lb!=0{goto a
}
*_i32(a,uint32(c)+16)=fR
if fR==0{h=y
f=g
i=t
j=n
k=d
goto b
}
goto a0
F:ld= *_i32(a,uint32(cU)+16)
*_i32(a,uint32(cU)+16)=ld|4
le= *_i32(a,uint32(c)+20)
if le!=0{goto ef
}
fT=Fn17308(m)
a=m.M
lf=m.ExcPending
if lf!=0{goto a
}
*_i32(a,uint32(c)+20)=fT
if fT==0{h=y
f=g
i=t
j=n
k=d
goto b
}
ef:H=c+28
fU= *_i32(a,uint32(c)+28)
if fU!=0{cW=fU
goto ae
}
cV=Fn17309(m)
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
*_i32(a,uint32(H))=cV
if cV!=0{cW=cV
goto ae
}
h=y
f=g
i=t
j=n
k=d
goto b
ae:lh= *_i32(a,uint32(cW)+16)
*_i32(a,uint32(cW)+16)=lh|4
I=c+32
fV= *_i32(a,uint32(c)+32)
if fV!=0{cY=fV
goto af
}
cX=Fn17309(m)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
*_i32(a,uint32(I))=cX
if cX!=0{cY=cX
goto af
}
h=y
f=g
i=t
j=n
k=d
goto b
af:lj= *_i32(a,uint32(cY)+16)
*_i32(a,uint32(cY)+16)=lj|4
fW=0
if o!=2{goto eg
}
w=fW
f2=fW
eh:lB= *_i32(a,uint32(c)+20)
lC=Fn17312(m,lB,r)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
if lC==0{h=y
f=g
i=t
j=n
k=d
goto b
}
f3=N
C=0
s=t
c0=f2
f4=L
ei:switch C{case 0:c2=H
aW=c0
goto ag
case 1:goto ej
default:}
c1=C-2
aV=0
if w==aV{ao=aV
goto p
}
if c1<0{ao=aV
goto p
}
lE= *_i32(a,uint32(w))
if lE<=c1{ao=aV
goto p
}
lF= *_i32(a,uint32(w)+4)
lG= *_i32(a,uint32(lF+c1<<2))
ao=lG
p:c2=ao
aW=ao
ag:u= *_i32(a,uint32(c2))
lH= *_i32(a,uint32(u)+16)
*_i32(a,uint32(u)+16)=lH|4
c3= *_i32(a,uint32(ai+C<<2))
c4=c3+f4
c5=0
c6=f3
c7=c5
f5=c5
ek:f6=c7+c3
c8=0
lI=Fn18128(m,u,f6,c8,c8,c8,q,g)
a=m.M
lJ=m.ExcPending
if lJ!=0{goto a
}
if lI==0{goto c
}
W=c6
ap=c7
aX=f5
f7=f6
el:if C<=c5{goto ah
}
aq=0
ai:switch aq{case 0:da=H
goto aj
case 1:goto em
default:}
c9=aq-2
aY=0
if w==aY{aZ=aY
goto q
}
if c9<0{aZ=aY
goto q
}
lK= *_i32(a,uint32(w))
if lK<=c9{aZ=aY
goto q
}
lL= *_i32(a,uint32(w)+4)
lM= *_i32(a,uint32(lL+c9<<2))
aZ=lM
q:da=aZ
aj:ar= *_i32(a,uint32(da))
if ar!=0{goto en
}
f8=0
eo:if f8==0{goto ep
}
db= *_i32(a,uint32(u)+12)
if db!=0{goto eq
}
a0=1
er:lN= *_i32(a,uint32(ar)+12)
if db!=lN{a1=a0
goto i
}
as= *_i32(a,uint32(u)+4)
ga= *_i32(a,uint32(ar)+4)
if ga<as{a1=a0
goto i
}
if db!=0{goto es
}
gb= -1
et:if as<ga{goto ak
}
if as<=0{goto eu
}
gc=as<<2-4
lO= *_i32(a,uint32(u))
lP= *_i32(a,uint32(ar))
dc=gc+lO
dd=lP+gc
gd=as+1
ev:ge= *_i32(a,uint32(dc))
gf= *_i32(a,uint32(dd))
if uint32(gf)<uint32(ge){a1=a0
goto i
}
if uint32(ge)<uint32(gf){goto ak
}
gg=4
gh=gd-1
if 2<=gh{dc=dc-gg
dd=dd-gg
gd=gh
goto ev
}
a2=0
r:if a2!=0{goto ew
}
a3=0
lQ=Fn18128(m,u,f7,a3,a3,a3,q,g)
a=m.M
lR=m.ExcPending
if lR!=0{goto a
}
if lQ!=0{aq=a3
goto ai
}
c:h= -1
f=g
i=s
j=n
k=d
goto b
eg: *_i32(a,uint32(c)+8)=1
J=Fn19436(m,o-2)
a=m.M
lk=m.ExcPending
if lk!=0{goto a
}
if J!=0{goto ex
}
ey:if J!=0{goto ez
}
eA:if J==0{h=y
f=g
i=t
j=n
k=d
goto b
}
aT= *_i32(a,uint32(c)+72)
if aT!=0{goto eB
}
eC: *_i32(a,uint32(c)+72)=J
fX=o-2
eD:B=Fn18827(m,20,9124828,36)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
if B!=0{goto eE
}
eF:aU=0
eG:if aU==0{h=y
f=g
i=t
j=n
k=d
goto b
}
lz=Fn19448(m,J,aU)
a=m.M
lA=m.ExcPending
if lA!=0{goto a
}
f1=fX-1
if f1!=0{fX=f1
goto eD
}
w=J
f2=aU
goto eh
ex: *_i32(a,uint32(J)+20)=11902
goto ey
ez: *_i32(a,uint32(J)+24)=11900
goto eA
eB:if aT!=0{goto eH
}
eI:Fn19451(m,aT,11901)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
goto eC
eH: *_i32(a,uint32(aT)+24)=11900
goto eI
eE:cZ=Fn17309(m)
a=m.M
ln=m.ExcPending
if ln!=0{goto a
}
*_i32(a,uint32(B))=cZ
if cZ==0{goto s
}
fY=Fn17309(m)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
*_i32(a,uint32(B)+4)=fY
if fY==0{goto s
}
fZ=Fn17309(m)
a=m.M
lp=m.ExcPending
if lp!=0{goto a
}
*_i32(a,uint32(B)+8)=fZ
if fZ==0{goto s
}
f0=Fn17309(m)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
*_i32(a,uint32(B)+12)=f0
if f0!=0{aU=B
goto eG
}
s:Fn17307(m,cZ)
a=m.M
lr=m.ExcPending
if lr!=0{goto a
}
ls= *_i32(a,uint32(B)+4)
Fn17307(m,ls)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
lu= *_i32(a,uint32(B)+8)
Fn17307(m,lu)
a=m.M
lv=m.ExcPending
if lv!=0{goto a
}
lw= *_i32(a,uint32(B)+12)
Fn17307(m,lw)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
Fn18829(m,B,9124828,54)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
goto eF
eJ:D= -1
at= *_i32(a,uint32(H))
au= *_i32(a,uint32(I))
if au!=0{goto eK
}
gu=0
eL:if gu==0{goto eM
}
di= *_i32(a,uint32(at)+12)
if di!=0{goto eN
}
a7=1
eO:mJ= *_i32(a,uint32(au)+12)
if di!=mJ{a8=a7
goto j
}
av= *_i32(a,uint32(at)+4)
gw= *_i32(a,uint32(au)+4)
if gw<av{a8=a7
goto j
}
if di!=0{goto eP
}
gx= -1
eQ:if av<gw{goto al
}
if av<=0{goto eR
}
gy=av<<2-4
mK= *_i32(a,uint32(at))
mL= *_i32(a,uint32(au))
dj=gy+mK
dk=mL+gy
gz=av+1
eS:gA= *_i32(a,uint32(dj))
gB= *_i32(a,uint32(dk))
if uint32(gB)<uint32(gA){a8=a7
goto j
}
if uint32(gA)<uint32(gB){goto al
}
gC=4
gD=gz-1
if 2<=gD{dj=dj-gC
dk=dk-gC
gz=gD
goto eS
}
a9=0
t:if a9<0{goto eT
}
eU:mS= *_i32(a,uint32(H))
mT=Fn17351(m,P,mS,24142280)
a=m.M
mU=m.ExcPending
if mU!=0{goto a
}
if mT==0{h=D
f=g
i=e
j=n
k=d
goto b
}
mV= *_i32(a,uint32(I))
mW=Fn17351(m,A,mV,24142280)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
if mW==0{h=D
f=g
i=e
j=n
k=d
goto b
}
mY=Fn17381(m,S,P,A,g)
a=m.M
mZ=m.ExcPending
if mZ!=0{goto a
}
if mY==0{h=D
f=g
i=e
j=n
k=d
goto b
}
if o!=2{goto eV
}
eW:na= *_i32(a,uint32(S)+16)
*_i32(a,uint32(S)+16)=na|4
nb= *_i32(a,uint32(c)+24)
nc= *_i32(a,uint32(c)+20)
nd=Fn17364(m,nb,nc,S,g)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
if nd==0{h=D
f=g
i=e
j=n
k=d
goto b
}
nf=Fn19367(m,c,e,l,d)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
if nf==0{h=D
f=g
i=e
j=n
k=d
goto b
}
Q=0
if e==Q{dm=Q
goto am
}
bc= *_i32(a,uint32(e))
if bc<=Q{dm=Q
goto am
}
gN= *_i32(a,uint32(e)+4)
gO=gN+0
nh= *_i32(a,uint32(gO))
if bc-1!=Q{goto eX
}
gR=bc
gS=Q
eY: *_i32(a,uint32(e))=gS
ni= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=base.B2i32(ni!=0)|base.B2i32(gR<3)
dm=nh
am:Fn17305(m,dm)
a=m.M
nj=m.ExcPending
if nj!=0{goto a
}
Z=0
if e==Z{dn=Z
goto an
}
bd= *_i32(a,uint32(e))
if bd<=Z{dn=Z
goto an
}
gT= *_i32(a,uint32(e)+4)
gU=gT+0
nk= *_i32(a,uint32(gU))
if bd-1!=Z{goto eZ
}
gX=bd
gY=Z
e0: *_i32(a,uint32(e))=gY
nl= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=base.B2i32(nl!=0)|base.B2i32(gX<3)
dn=nk
an:Fn17305(m,dn)
a=m.M
nm=m.ExcPending
if nm!=0{goto a
}
aa=0
if l==aa{do=aa
goto ao
}
be= *_i32(a,uint32(l))
if be<=aa{do=aa
goto ao
}
gZ= *_i32(a,uint32(l)+4)
g0=gZ+0
nn= *_i32(a,uint32(g0))
if be-1!=aa{goto e1
}
g3=be
g4=aa
e2: *_i32(a,uint32(l))=g4
no= *_i32(a,uint32(l)+8)
*_i32(a,uint32(l)+8)=base.B2i32(no!=0)|base.B2i32(g3<3)
do=nn
ao: *_i32(a,uint32(c)+36)=do
ab=0
if l==ab{dp=ab
goto ap
}
bf= *_i32(a,uint32(l))
if bf<=ab{dp=ab
goto ap
}
g5= *_i32(a,uint32(l)+4)
g6=g5+0
np= *_i32(a,uint32(g6))
if bf-1!=ab{goto e3
}
g9=bf
ha=ab
e4: *_i32(a,uint32(l))=ha
nq= *_i32(a,uint32(l)+8)
*_i32(a,uint32(l)+8)=base.B2i32(nq!=0)|base.B2i32(g9<3)
dp=np
ap: *_i32(a,uint32(c)+40)=dp
ac=0
if d==ac{dq=ac
goto aq
}
bg= *_i32(a,uint32(d))
if bg<=ac{dq=ac
goto aq
}
hb= *_i32(a,uint32(d)+4)
hc=hb+0
nr= *_i32(a,uint32(hc))
if bg-1!=ac{goto e5
}
hf=bg
hg=ac
e6: *_i32(a,uint32(d))=hg
ns= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=base.B2i32(ns!=0)|base.B2i32(hf<3)
dq=nr
aq: *_i32(a,uint32(c)+44)=dq
if o==2{goto e7
}
hh=3
if o<=hh{goto e8
}
hi=o
e9:ax=0
fa:bh=0
if w==bh{ad=bh
goto u
}
if ax<0{ad=bh
goto u
}
nt= *_i32(a,uint32(w))
if nt<=ax{ad=bh
goto u
}
nu= *_i32(a,uint32(w)+4)
nv= *_i32(a,uint32(nu+ax<<2))
ad=nv
u:ae=0
if e==ae{bj=ae
goto ar
}
bi= *_i32(a,uint32(e))
if bi<=ae{bj=ae
goto ar
}
hj= *_i32(a,uint32(e)+4)
hk=hj+0
nw= *_i32(a,uint32(hk))
if bi-1!=ae{goto fb
}
hn=bi
ho=ae
fc: *_i32(a,uint32(e))=ho
nx= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=base.B2i32(nx!=0)|base.B2i32(hn<3)
bj=nw
ar:ny= *_i32(a,uint32(ad))
nz=Fn17312(m,ny,bj)
a=m.M
nA=m.ExcPending
if nA!=0{goto a
}
Fn17305(m,bj)
a=m.M
nB=m.ExcPending
if nB!=0{goto a
}
af=0
if l==af{bl=af
goto as
}
bk= *_i32(a,uint32(l))
if bk<=af{bl=af
goto as
}
hp= *_i32(a,uint32(l)+4)
hq=hp+0
nC= *_i32(a,uint32(hq))
if bk-1!=af{goto fd
}
ht=bk
hu=af
fe: *_i32(a,uint32(l))=hu
nD= *_i32(a,uint32(l)+8)
*_i32(a,uint32(l)+8)=base.B2i32(nD!=0)|base.B2i32(ht<3)
bl=nC
as:nE= *_i32(a,uint32(ad)+4)
nF=Fn17312(m,nE,bl)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
Fn17305(m,bl)
a=m.M
nH=m.ExcPending
if nH!=0{goto a
}
hv=1
if nF==0{h=D
f=g
i=e
j=hv
k=d
goto b
}
ag=0
if d==ag{bn=ag
goto at
}
bm= *_i32(a,uint32(d))
if bm<=ag{bn=ag
goto at
}
hw= *_i32(a,uint32(d)+4)
hx=hw+0
nI= *_i32(a,uint32(hx))
if bm-1!=ag{goto ff
}
hA=bm
hB=ag
fg: *_i32(a,uint32(d))=hB
nJ= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=base.B2i32(nJ!=0)|base.B2i32(hA<3)
bn=nI
at:nK= *_i32(a,uint32(ad)+8)
nL=Fn17312(m,nK,bn)
a=m.M
nM=m.ExcPending
if nM!=0{goto a
}
Fn17305(m,bn)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
if nL==0{h=D
f=g
i=e
j=hv
k=d
goto b
}
hC=ax+1
if hi-2!=hC{ax=hC
goto fa
}
h=1
f=g
i=e
j=0
k=d
goto b
ej:c2=I
aW=c0
goto ag
v:gt=dg+1
if gt<o{f3=df
C=gt
s=e
c0=aW
f4=dh
goto ei
}
goto eJ
fh:if 2<=C{goto fi
}
fj:mA= *_i32(a,uint32(c)+16)
mB=Fn17312(m,mA,P)
a=m.M
mC=m.ExcPending
if mC!=0{goto a
}
if mB==0{goto c
}
mD=Fn18127(m,q,3,C)
a=m.M
mE=m.ExcPending
if mE!=0{goto a
}
if mD==0{goto c
}
gr=Fn17311(m,u)
a=m.M
mF=m.ExcPending
if mF!=0{goto a
}
if gr==0{goto c
}
if s==0{goto fk
}
mG= *_i32(a,uint32(s))
gs=mG
fl:mH=Fn19443(m,s,gr,gs)
a=m.M
mI=m.ExcPending
if mI!=0{goto a
}
if mH==0{goto c
}
df=W
dg=C
e=s
dh=c4
goto v
fm:h= -1
f=g
i=s
j=n
k=d
goto b
ah:lS=Fn17351(m,A,u,24142280)
a=m.M
lT=m.ExcPending
if lT!=0{goto a
}
if lS==0{goto c
}
lU=Fn17932(m)
a=m.M
lV=m.ExcPending
if lV!=0{goto a
}
lW= *_i32(a,uint32(A)+16)
*_i32(a,uint32(A)+16)=lW|4
lX= *_i32(a,uint32(c)+20)
lY=Fn17364(m,P,A,lX,g)
a=m.M
lZ=m.ExcPending
if lZ!=0{goto a
}
if lY==0{goto fn
}
switch C{case 0:goto fo
case 1:goto fp
default:}
md= *_i32(a,uint32(c)+16)
me=Fn17381(m,P,md,u,g)
a=m.M
mf=m.ExcPending
if mf!=0{goto a
}
if me==0{goto c
}
fq:mm=Fn17389(m,A,P,c4-4)
a=m.M
mn=m.ExcPending
if mn!=0{goto a
}
if mm==0{goto c
}
gm= *_i32(a,uint32(A)+4)
if 1<gm{goto fr
}
if gm!=1{goto fs
}
mo= *_i32(a,uint32(A))
mp= *_i32(a,uint32(mo))
a4=mp
au:if 4294967288<uint32(a4-16){goto fh
}
mq=Fn18127(m,q,2,W)
a=m.M
mr=m.ExcPending
if mr!=0{goto a
}
if mq==0{goto ft
}
gn=W+1
if base.B2i32(o<5)==0{goto fu
}
if aX!=4{a6=ap
goto w
}
if s!=0{goto fv
}
fw:Fn19451(m,s,11895)
a=m.M
ms=m.ExcPending
if ms!=0{goto a
}
gp= -1
a5=Fn19435(m)
a=m.M
mt=m.ExcPending
if mt!=0{goto a
}
if a5!=0{goto fx
}
fy:if a5!=0{goto fz
}
h=gp
f=g
i=0
j=n
k=d
goto b
em:da=I
goto aj
en:f8=u
goto eo
ep:if u!=0{goto fA
}
f9=base.B2i32(ar!=0)
fB:a2=f9
goto r
fA:f9= -1
goto fB
eq:a0= -1
goto er
i:a2=a1
goto r
es:gb=1
goto et
ak:a1=gb
goto i
eu:a2=0
goto r
ew:gi=aq+1
if gi==C{goto ah
}
aq=gi
goto ai
fn:l3=Fn17921(m)
a=m.M
l4=m.ExcPending
if l4!=0{goto a
}
if l3!=25165932{goto c
}
l5=Fn17933(m)
a=m.M
l6=m.ExcPending
if l6!=0{goto a
}
l7=Fn18127(m,q,2,W)
a=m.M
l8=m.ExcPending
if l8!=0{goto a
}
if l7!=0{c6=W+1
c7=ap
f5=aX
goto ek
}
h= -1
f=g
i=s
j=n
k=d
goto b
fo:mg=Fn18127(m,q,3,0)
a=m.M
mh=m.ExcPending
if mh!=0{goto a
}
if mg==0{goto c
}
gj=Fn17311(m,u)
a=m.M
mi=m.ExcPending
if mi!=0{goto a
}
if gj==0{goto c
}
gk=0
if s==gk{goto fC
}
mj= *_i32(a,uint32(s))
gl=mj
fD:mk=Fn19443(m,s,gj,gl)
a=m.M
ml=m.ExcPending
if ml!=0{goto a
}
if mk==0{goto c
}
df=c6
dg=gk
e=s
dh=c4
goto v
fp:l9= *_i32(a,uint32(H))
ma= *_i32(a,uint32(I))
mb=Fn17381(m,P,l9,ma,g)
a=m.M
mc=m.ExcPending
if mc!=0{goto a
}
if mb==0{goto c
}
goto fq
fC:gl= -1
goto fD
fr:a4= -1
goto au
fs:a4=0
goto au
ft:h= -1
f=g
i=s
j=n
k=d
goto b
w:gq=a6+c3
de=0
mu=Fn18128(m,u,gq,de,de,de,q,g)
a=m.M
mv=m.ExcPending
if mv!=0{goto a
}
if mu!=0{W=gn
ap=a6
aX=aX+1
f7=gq
goto el
}
goto fm
fE:a6=ap-1
goto w
fu:if 8<uint32(a4){goto fE
}
a6=ap+1
goto w
fv: *_i32(a,uint32(s)+24)=11899
goto fw
fx: *_i32(a,uint32(a5)+24)=11899
goto fy
fz:df=gn
dg=gp
e=a5
dh=0
goto v
fi:mw= *_i32(a,uint32(aW)+12)
mx= *_i32(a,uint32(c)+16)
my=Fn17312(m,mw,mx)
a=m.M
mz=m.ExcPending
if mz!=0{goto a
}
if my==0{goto c
}
goto fj
fk:gs= -1
goto fl
eK:gu=at
goto eL
eM:if at!=0{goto fF
}
gv=base.B2i32(au!=0)
fG:a9=gv
goto t
fF:gv= -1
goto fG
eN:a7= -1
goto eO
j:a9=a8
goto t
eP:gx=1
goto eQ
al:a8=gx
goto j
eR:a9=0
goto t
eT:mM= *_i32(a,uint32(H))
mN= *_i32(a,uint32(I))
*_i32(a,uint32(H))=mN
*_i32(a,uint32(I))=mM
X=0
if e==X{dl=X
goto av
}
ba= *_i32(a,uint32(e))
if ba<=X{dl=X
goto av
}
gE= *_i32(a,uint32(e)+4)
gF=gE+0
mO= *_i32(a,uint32(gF))
if ba-1!=X{goto fH
}
gI=ba
gJ=X
fI: *_i32(a,uint32(e))=gJ
mP= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=base.B2i32(mP!=0)|base.B2i32(gI<3)
dl=mO
av:mQ=Fn19443(m,e,dl,1)
a=m.M
mR=m.ExcPending
if mR!=0{goto a
}
if mQ==0{h=D
f=g
i=e
j=n
k=d
goto b
}
goto eU
fH:gG=(ba+ -1)<<2
if gG!=0{goto fJ
}
fK:gH= *_i32(a,uint32(e))
gI=gH
gJ=gH-1
goto fI
fJ:base.MemoryCopy(m,gF,gE+4,gG)
goto fK
eV:gK=3
if o<=gK{goto fL
}
gL=o
fM:aw=0
fN:bb=0
if w==bb{Y=bb
goto x
}
if aw<0{Y=bb
goto x
}
m0= *_i32(a,uint32(w))
if m0<=aw{Y=bb
goto x
}
m1= *_i32(a,uint32(w)+4)
m2= *_i32(a,uint32(m1+aw<<2))
Y=m2
x:m3= *_i32(a,uint32(Y)+4)
m4= *_i32(a,uint32(Y))
m5=Fn17351(m,m3,m4,24142280)
a=m.M
m6=m.ExcPending
if m6!=0{goto a
}
if m5==0{h=D
f=g
i=e
j=n
k=d
goto b
}
m7= *_i32(a,uint32(Y)+4)
m8=Fn17381(m,S,S,m7,g)
a=m.M
m9=m.ExcPending
if m9!=0{goto a
}
if m8==0{h=D
f=g
i=e
j=n
k=d
goto b
}
gM=aw+1
if gL-2!=gM{aw=gM
goto fN
}
goto eW
fL:gL=gK
goto fM
eX:gP=(bc+ -1)<<2
if gP!=0{goto fO
}
fP:gQ= *_i32(a,uint32(e))
gR=gQ
gS=gQ-1
goto eY
fO:base.MemoryCopy(m,gO,gN+4,gP)
goto fP
eZ:gV=(bd+ -1)<<2
if gV!=0{goto fQ
}
fR:gW= *_i32(a,uint32(e))
gX=gW
gY=gW-1
goto e0
fQ:base.MemoryCopy(m,gU,gT+4,gV)
goto fR
e1:g1=(be+ -1)<<2
if g1!=0{goto fS
}
fT:g2= *_i32(a,uint32(l))
g3=g2
g4=g2-1
goto e2
fS:base.MemoryCopy(m,g0,gZ+4,g1)
goto fT
e3:g7=(bf+ -1)<<2
if g7!=0{goto fU
}
fV:g8= *_i32(a,uint32(l))
g9=g8
ha=g8-1
goto e4
fU:base.MemoryCopy(m,g6,g5+4,g7)
goto fV
e5:hd=(bg+ -1)<<2
if hd!=0{goto fW
}
fX:he= *_i32(a,uint32(d))
hf=he
hg=he-1
goto e6
fW:base.MemoryCopy(m,hc,hb+4,hd)
goto fX
e7:h=1
f=g
i=e
j=Q
k=d
goto b
e8:hi=hh
goto e9
fb:hl=(bi+ -1)<<2
if hl!=0{goto fY
}
fZ:hm= *_i32(a,uint32(e))
hn=hm
ho=hm-1
goto fc
fY:base.MemoryCopy(m,hk,hj+4,hl)
goto fZ
fd:hr=(bk+ -1)<<2
if hr!=0{goto f0
}
f1:hs= *_i32(a,uint32(l))
ht=hs
hu=hs-1
goto fe
f0:base.MemoryCopy(m,hq,hp+4,hr)
goto f1
ff:hy=(bm+ -1)<<2
if hy!=0{goto f2
}
f3:hz= *_i32(a,uint32(d))
hA=hz
hB=hz-1
goto fg
f2:base.MemoryCopy(m,hx,hw+4,hy)
goto f3
a1:Fn17928(m)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
Fn17929(m,9126105,610,8764623)
a=m.M
nS=m.ExcPending
if nS!=0{goto a
}
dr=0
Fn17930(m,4,524291,dr,dr)
a=m.M
nT=m.ExcPending
if nT!=0{goto a
}
hD=dr
goto a2
a3:hE= *_i32(a,uint32(f)+36)
if hE!=0{goto f4
}
nU= *_i32(a,uint32(f)+24)
hF=nU-1
*_i32(a,uint32(f)+24)=hF
ds= *_i32(a,uint32(f)+32)
nV= *_i32(a,uint32(f)+20)
bo= *_i32(a,uint32(nV+hF<<2))
if uint32(ds)<=uint32(bo){goto aw
}
hG= *_i32(a,uint32(f)+12)
bp=ds-bo
*_i32(a,uint32(f)+12)=hG-bp
dt=1
du=(hG-dt)&15
if bp&dt==0{dv=bp
dw=du
goto ax
}
hH=1
hI=bp-hH
if du!=0{dv=hI
dw=du-hH
goto ax
}
nW= *_i32(a,uint32(f)+4)
nX= *_i32(a,uint32(nW)+320)
*_i32(a,uint32(f)+4)=nX
dv=hI
dw=15
ax:if ds==bo+dt{goto aw
}
dx=dw
hJ=dv
f5:if dx==0{goto f6
}
dy=dx-1
f7:if dy!=0{goto f8
}
n0= *_i32(a,uint32(f)+4)
n1= *_i32(a,uint32(n0)+320)
*_i32(a,uint32(f)+4)=n1
hK=15
f9:hL=hJ-2
if hL!=0{dx=hK
hJ=hL
goto f5
}
aw: *_i32(a,uint32(f)+40)=0
*_i32(a,uint32(f)+32)=bo
goto G
f4: *_i32(a,uint32(f)+36)=hE-1
goto G
f6:nY= *_i32(a,uint32(f)+4)
nZ= *_i32(a,uint32(nY)+320)
*_i32(a,uint32(f)+4)=nZ
dy=15
goto f7
f8:hK=dy-1
goto f9
}
func Fn23097(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var b3,d4,d5,d6,b,b4,d7,b5,d8,b6,b7,d9,ea,b8,eb,ec int32
var ed,b9,ee,ef,aS,eg,eh,ei,ej,P,Q,ek,el,aT,aU,f int32
var ca,em,en,aV,cb,cc,eo,cd,ep,n,eq,R,ce,aq,cf,S int32
var ar,cg,aW,ch,er,ci,es,et,as,eu,ev,ew,cj,ck,ex,cl int32
var ey,ez,eA,eB,aX,y,at,r,cm,eC,T,eD,cn,eE,eF,U int32
var au,co,cp,h,eG,cq,av,aY,g,eH,eI,cr,aZ,aw,eJ,cs int32
var a0,ct,k,ax,cu,cv,a1,eK,a2,cw,eL,z,cx,o,V,cy int32
var A,eM,eN,cz,eO,eP,eQ,cA,eR,cB,a3,a4,a5,cC,cD,cE int32
var cF,W,a6,cG,a7,a8,ay,cH,X,D,cI,cJ,cK,az,a9,E int32
var F,aA,ba,bb,cL,eS,cM,eT,eU,eV,cN,cO,Y,cP,Z,cQ int32
var bc,cR,eW,cS,eX,eY,aa,cT,cU,aB,cV,cW,bd,aC,be,bf int32
var cX,cY,cZ,c0,c1,c2,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8 int32
var bg,c3,c4,c5,ab,aD,aE,G,c6,ac,ad,c7,bh,bi,H,I int32
var aF,bj,bk,c8,e9,c9,fa,fb,fc,da,db,ae,dc,af,dd,bl int32
var de,fd,df,fe,ff,ag,dg,dh,bm,di,bn,dj,dk,dl,aG,c int32
var ah,B,J,ai,aj,e,i,ak,s,fg,dm,fh,fi,bo,fj,fk int32
var fl,fm,fn,fo,aH,dn,fp,fq,do,fr,dp,fs,ft,fu,fv,dq int32
var fw,fx,dr,fy,ds,fz,dt,du,fA,fB,fC,dv,dw,dx,fD,bp int32
var al,aI,dy,K,bq,dz,fE,fF,br,dA,dB,bs,fG,bt,t,u int32
var fH,fI,dC,dD,fJ,fK,dE,fL,dF,fM,fN,dG,fO,dH,v,dI int32
var dJ,fP,fQ,fR,fS,fT,fU,dK,fV,fW,dL,fX,dM,fY,fZ,dN int32
var f0,L,f1,dO,f2,f3,f4,f5,bu,bv,bw,bx,by,bz,bA,bB int32
var bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,aJ,bM,bN,bO,dP,j int32
var aK,aL,bP,am,aM,aN,an,N,C,bQ,f6,f7,f8,f9,dQ,dR int32
var ga,gb,bR,gc,gd,ge,gf,gg,dS,gh,gi,gj,gk,bS,gl,dT int32
var dU,gm,gn,gp,gq,p,gr,gs,gt,gu,gv,gw,gx,gy,gz,gA int32
var aO,aP,bT,bU,ao,aQ,aR,ap,bV,bW,bX,bY,bZ,b0,gB,gC int32
var gD,gE,d,w,l,q,x,gF,gG,gH,dV,gI,gJ,gK,gL,b1 int32
var gM,gN,dW,dX,gO,gP,gQ,gR,gS,dY,dZ,d0,d1 int32
var gT,gU,b2,d2,d3,gV,gW,O int64
_,_,_,_,_,_,_,_,_,_,_,_,_=em,eA,e3,e5,fu,fB,fQ,f4,gp,gv,gx,gK,gQ
b3=0
d4=m.G0
d5=m.G4
if d4-d5<65536{goto G
}
d6=m.G0
b=d6-160
m.G0=b
b4=0
*_i32(a,uint32(b)+28)=b4
d7=int32(*_u8(a,uint32(l0)+46))
if d7==b4{goto H
}
d0=8
d1=b
I:m.G0=d1+160
return d0
G:base.Wasm_trap_unreachable()
for{}
H:b5= -1
if l2==b5{goto J
}
d8=int32(*_u8(a,uint32(l0)+43))
if d8==0{goto K
}
L:ec=1
*_u8(a,uint32(l0)+45)=uint8(ec)
if l2==0{goto M
}
N:ed=int32(*_u8(a,uint32(l0)+43))
if ed!=0{goto l
}
b9= *_i32(a,uint32(l0)+4)
ee= *_i32(a,uint32(b9))
ef= *_i32(a,uint32(ee)+56)
aS=m.T0[ef].(func(*base.Module,int32,int32,int32,int32)int32)(m,b9,0,1,10)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if l3==0{goto m
}
if aS!=5{goto m
}
eh=m.T0[l3].(func(*base.Module,int32)int32)(m,l4)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if eh!=0{goto N
}
P=0
Q=b3
e:ek=Fn23193(m,l0,b+28)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
aT=Q
aU=ek
f=P
O:if aU!=0{d=l0
w=l2
l=aU
q=b
x=f
goto b
}
ca= *(*int32)(unsafe.Add(a,_consts[25]))
if ca!=0{goto P
}
Q:aV= *_i32(a,uint32(l0)+68)
if aV==0{goto n
}
cb=int32(*_u16(a,uint32(l0)+66))
if(cb<<16|cb)&130560==l6{goto n
}
*_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=71911
*_i32(a,uint32(b)+16)=8713303
cc=11
Fn22847(m,cc,9158234,b+16)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
d=l0
w=l2
l=cc
q=b
x=f
b:gF= *_i32(a,uint32(q)+28)
if gF!=0{goto R
}
S:gG=int32(*_u8(a,uint32(d)+44))
if gG!=0{goto T
}
U:gM=int32(*_u8(a,uint32(d)+45))
if gM!=0{goto V
}
W:if l!=0{goto X
}
dY=5
Y:if w==x{goto Z
}
dZ=dY
aa:d0=dZ
d1=q
goto I
J:P=b5
Q=l3
goto e
K:b6= *_i32(a,uint32(l0)+4)
b7=1
d9= *_i32(a,uint32(b6))
ea= *_i32(a,uint32(d9)+56)
b8=m.T0[ea].(func(*base.Module,int32,int32,int32,int32)int32)(m,b6,b7,b7,10)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if b8!=0{d=l0
w=l2
l=b8
q=b
x=l2
goto b
}
goto L
a:return 0
M:P=0
Q=l3
goto e
l:ej=1
*_u8(a,uint32(l0)+44)=uint8(ej)
P=l2
Q=l3
goto e
m:switch aS{case 0:goto l
default:aT=l3
aU=aS
f=l2
goto O
case 5:P=0
Q=b3
goto e
}
P:em=m.T0[ca].(func(*base.Module,int32)int32)(m,660)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto Q
n:if f== -1{goto ab
}
cd=int32(*_u16(a,uint32(l0)+66))
ep= *_i32(a,uint32(l0)+32)
n= *_i32(a,uint32(ep))
eq= *_i32(a,uint32(n)+96)
if uint32(aV)<=uint32(eq){goto ac
}
R=(cd<<16|cd)&130560
ce= *_i32(a,uint32(l0)+72)
aq=aT
cf=0
S=1
ar=aV
ad:cg=n+100+S<<2
aW= *_i32(a,uint32(cg))
if uint32(ar)<=uint32(aW){aX=cf
goto g
}
ch=S+3
ae:er=int32(*_u8(a,uint32(l0)+43))
if er!=0{goto o
}
ci= *_i32(a,uint32(l0)+4)
es= *_i32(a,uint32(ci))
et= *_i32(a,uint32(es)+56)
as=m.T0[et].(func(*base.Module,int32,int32,int32,int32)int32)(m,ci,ch,1,10)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if aq==0{goto p
}
if as!=5{goto p
}
ev=m.T0[aq].(func(*base.Module,int32)int32)(m,l4)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
if ev!=0{goto ae
}
y=0
at=5
r=aW
q:cm=S+1
if cm!=5{aq=y
cf=at
S=cm
ar=r
goto ad
}
eC= *_i32(a,uint32(n)+96)
if uint32(r)<=uint32(eC){bF=l0
bG=l2
bH=y
bI=l4
bJ=0
bK=l8
bL=l9
aJ=at
bM=b
bN=f
bO=n
goto h
}
T= *_i32(a,uint32(l0)+68)
eD= *_i32(a,uint32(n)+96)
cn=7
eE=Fn22857(m)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if eE!=0{d=l0
w=l2
l=cn
q=b
x=f
goto b
}
U=int32(uint32(T+33)>>12)
au=U*20+T<<1+28
co=4096
if uint32(co)<=uint32(T){goto af
}
cp=T
ag:h=Fn22859(m,base.I64_extend_i32_u(au)+base.I64_extend_i32_u(cp<<1))
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
if h==0{d=l0
w=l2
l=cn
q=b
x=f
goto b
}
if au!=0{goto ah
}
ai: *_i32(a,uint32(h)+4)=U+1
cq=int32(uint32(eD+34)>>12)
if uint32(cq)<=uint32(U){goto aj
}
c=l0
ah=l2
B=y
J=l4
ai=l8
aj=l9
e=b
i=h
ak=f
s=n
r:fg=int32(*_u8(a,uint32(c)+43))
if fg!=0{goto s
}
dm= *_i32(a,uint32(c)+4)
fh= *_i32(a,uint32(dm))
fi= *_i32(a,uint32(fh)+56)
bo=m.T0[fi].(func(*base.Module,int32,int32,int32,int32)int32)(m,dm,3,1,10)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if B==0{goto t
}
if bo!=5{goto t
}
fk=m.T0[B].(func(*base.Module,int32)int32)(m,J)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
if fk!=0{goto r
}
j=c
aK=ah
aL=B
bP=J
am=i
aM=ai
aN=aj
an=0
N=e
C=ak
bQ=s
u:if C==0{p=an
goto c
}
if an!=0{p=an
goto c
}
f6= *_i32(a,uint32(bQ)+96)
f7= *_i32(a,uint32(j)+68)
if uint32(f6)<uint32(f7){goto ak
}
if C<2{goto al
}
Fn22879(m,4,N+48)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
am:f9=int32(*_u8(a,uint32(j)+43))
if f9!=0{goto v
}
dQ= *_i32(a,uint32(j)+4)
dR=4
ga= *_i32(a,uint32(dQ))
gb= *_i32(a,uint32(ga)+56)
bR=m.T0[gb].(func(*base.Module,int32,int32,int32,int32)int32)(m,dQ,dR,dR,10)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
if aL==0{goto w
}
if bR!=5{goto w
}
gd=m.T0[aL].(func(*base.Module,int32)int32)(m,bP)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
if gd!=0{goto am
}
p=5
c:if am==0{aO=j
aP=aK
bT=aM
bU=aN
ao=p
aQ=N
aR=C
goto x
}
gr= *(*int32)(unsafe.Add(a,_consts[26]))
if gr!=0{goto an
}
ao:gz= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[gz].(func(*base.Module,int32))(m,am)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
aO=j
aP=aK
bT=aM
bU=aN
ao=p
aQ=N
aR=C
x:switch ao{case 0,5:ap=aO
bV=aP
bW=bT
bX=bU
bY=ao
bZ=aQ
b0=aR
default:d=aO
w=aP
l=ao
q=aQ
x=aR
goto b
}
ap:if bW!=0{goto aq
}
ar:if bX==0{d=ap
w=bV
l=bY
q=bZ
x=b0
goto b
}
gC= *_i32(a,uint32(ap)+32)
gD= *_i32(a,uint32(gC))
gE= *_i32(a,uint32(gD)+96)
*_i32(a,uint32(bX))=gE
d=ap
w=bV
l=bY
q=bZ
x=b0
goto b
ab:ap=l0
bV=l2
bW=l8
bX=l9
bY=0
bZ=b
b0=f
goto ap
ac:j=l0
aK=l2
aL=aT
bP=l4
am=0
aM=l8
aN=l9
an=0
N=b
C=f
bQ=n
goto u
g:y=aq
at=aX
r=ar
goto q
o:if S!=1{goto as
}
cj=ar
at: *_i32(a,uint32(cg))=cj
ck=0
ex=int32(*_u8(a,uint32(l0)+43))
if ex!=0{aX=ck
goto g
}
cl= *_i32(a,uint32(l0)+4)
ey= *_i32(a,uint32(cl))
ez= *_i32(a,uint32(ey)+56)
eA=m.T0[ez].(func(*base.Module,int32,int32,int32,int32)int32)(m,cl,ch,1,9)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
aX=ck
goto g
p:switch as{case 0:goto o
default:aO=l0
aP=l2
bT=l8
bU=l9
ao=as
aQ=b
aR=f
goto x
case 5:y=0
at=as
r=aW
goto q
}
as:cj= -1
goto at
h:if aJ!=5{goto au
}
dP=0
av:j=bF
aK=bG
aL=bH
bP=bI
am=bJ
aM=bK
aN=bL
an=dP
N=bM
C=bN
bQ=bO
goto u
af:cp=co
goto ag
ah:base.MemoryFill(m,h,int32(0),au)
goto ai
aj:av=au+h
aY=h+8
g=cq
aw:eH= *_i32(a,uint32(l0)+24)
if eH<=g{goto y
}
eI= *_i32(a,uint32(l0)+32)
cr= *_i32(a,uint32(eI+g<<2))
if cr==0{goto y
}
if g!=0{goto ax
}
aZ=136
ay:ct=aZ
k=cr+aZ
az:if g!=0{goto aA
}
ax=0
aB:cu=1
cv=ax|cu
*_i32(a,uint32(b)+40)=cv
a1=ax<<(uint(cu)%32)
eK= *_i32(a,uint32(h)+4)
a2=eK*20
cw=a1+(aY+a2)
eL=base.B2i32(g==U)
if g==U{goto aC
}
z=int32(uint32(16384-ct)>>2)
aD:if z<=0{goto aE
}
cx=z&7
if 8<=uint32(z){goto aF
}
a3=0
aG:a4=aY+(a1+a2+a3<<1)
a5=a3
cC=cx
aH: *_u16(a,uint32(a4))=uint16(a5)
cD=1
cE=cC-cD
if cE!=0{a4=a4+2
a5=a5+cD
cC=cE
goto aH
}
aI:cF=0
base.MemoryFill(m,b+48,cF,int32(104))
W=cF
aJ:a6=1
cG=cw+W<<(uint(a6)%32)
if W&a6==0{goto aK
}
a7=0
a8=cG
ay=1
aL:cH=b+48+a7<<3
X= *_i32(a,uint32(cH))
D= *_i32(a,uint32(cH)+4)
cI=0
cJ=base.B2i32(cI<ay)
if cJ==cI{goto aM
}
aN:az=0
a9=base.B2i32(az<X)
E=az
F=az
aA=av
ba=az
bb=cJ
z:if a9&1==0{goto A
}
if bb&1!=0{goto aO
}
aP:cN=1
Y=F
cP=D+E<<(uint(cN)%32)
Z=E+cN
aQ:cQ=int32(*_u16(a,uint32(cP)))
*_u16(a,uint32(aA))=uint16(cQ)
bc=ba+1
cR=aA+2
if X<=Z{goto aR
}
eW=int32(*_u16(a,uint32(D+Z<<1)))
cS=2
eX= *_i32(a,uint32(k+eW<<(uint(cS)%32)))
eY= *_i32(a,uint32(k+cQ<<(uint(cS)%32)))
aa=Z+base.B2i32(eX==eY)
aS:cT=base.B2i32(aa<X)
cU=base.B2i32(Y<ay)
if Y<ay{a9=cT
E=aa
F=Y
aA=cR
ba=bc
bb=cU
goto z
}
if aa<X{a9=cT
E=aa
F=Y
aA=cR
ba=bc
bb=cU
goto z
}
aB=bc
aT:cV=aB<<1
if cV!=0{goto aU
}
aV:cW=1
bd=a7+cW
if int32(uint32(W)>>(uint(bd)%32))&cW!=0{a7=bd
a8=D
ay=aB
goto aL
}
aC=aB
be=D
bf=bd
aW:cX=b+48+bf<<3
*_i32(a,uint32(cX))=aC
*_i32(a,uint32(cX)+4)=be
cY=W+1
if cY!=z{W=cY
goto aJ
}
cZ=bf+1
if 13<=uint32(cZ){dl=aC
goto aX
}
c3=aC
c4=be
c5=cZ
aY:ab=c3
aD=c4
aE=c5
aZ:if int32(uint32(z)>>(uint(aE)%32))&1!=0{goto a0
}
bn=ab
dj=aD
a1:dk=aE+1
if dk!=13{ab=bn
aD=dj
aE=dk
goto aZ
}
dl=bn
aX:aG=aY+g*20
*_i32(a,uint32(aG)+12)=dl
*_i32(a,uint32(aG)+16)=cv
*_i32(a,uint32(aG)+8)=k
*_i32(a,uint32(aG)+4)=cw
if eL==0{g=g+1
goto aw
}
c=l0
ah=l2
B=y
J=l4
ai=l8
aj=l9
e=b
i=h
ak=f
s=n
goto r
aE:bg=0
base.MemoryFill(m,b+48,bg,int32(104))
c3=bg
c4=bg
c5=1
goto aY
B:eZ= *(*int32)(unsafe.Add(a,_consts[26]))
if eZ!=0{goto a2
}
a3:e7= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[e7].(func(*base.Module,int32))(m,h)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
bF=l0
bG=l2
bH=y
bI=l4
bJ=0
bK=l8
bL=l9
aJ=c2
bM=b
bN=f
bO=n
goto h
a4:c0=1
if uint32(aw)<=uint32(c0){goto a5
}
c1=aw
a6:c2=c1
goto B
y:aw=Fn23190(m,l0,g,b+36)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
cs= *_i32(a,uint32(b)+36)
if cs==0{goto a4
}
if aw!=0{c2=aw
goto B
}
if g!=0{goto a7
}
a0=136
a8:ct=a0
k=cs+a0
goto az
ax:aZ=0
goto ay
a7:a0=0
goto a8
aA:ax=g<<12-34
goto aB
aC:z=T-ax
goto aD
aF:o=h+(a1+a2)
V=7
a9: *_u16(a,uint32(o+22))=uint16(V)
cy=8
A=V-7
*_u16(a,uint32(o+cy))=uint16(A)
eM=A+6
*_u16(a,uint32(o+20))=uint16(eM)
eN=A+5
*_u16(a,uint32(o+18))=uint16(eN)
cz=o+16
eO=A+4
*_u16(a,uint32(cz))=uint16(eO)
eP=A+3
*_u16(a,uint32(o+14))=uint16(eP)
eQ=A+2
*_u16(a,uint32(o+12))=uint16(eQ)
cA=1
eR=A+cA
*_u16(a,uint32(o+10))=uint16(eR)
cB=V+cy
if V+cA!=z&2147483640{o=cz
V=cB
goto a9
}
if cx==0{goto aI
}
a3=cB-7
goto aG
aK:aC=a6
be=cG
bf=0
goto aW
aM:cK=0
if X<=cK{aB=cK
goto aT
}
goto aN
A:cO=1
Y=F+cO
cP=a8+F<<(uint(cO)%32)
Z=E
goto aQ
aO:cL=1
eS=int32(*_u16(a,uint32(D+E<<(uint(cL)%32))))
cM=2
eT= *_i32(a,uint32(k+eS<<(uint(cM)%32)))
eU=int32(*_u16(a,uint32(a8+F<<(uint(cL)%32))))
eV= *_i32(a,uint32(k+eU<<(uint(cM)%32)))
if uint32(eV)<=uint32(eT){goto A
}
goto aP
aR:aa=Z
goto aS
aU:base.MemoryCopy(m,D,av,cV)
goto aV
a5:c1=c0
goto a6
a2:e0= *(*int32)(unsafe.Add(a,_consts[28]))
e1=m.T0[e0].(func(*base.Module,int32)int32)(m,h)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
e3=28166848
e4= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=e4-e1
e5=28166884
e6= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=e6-1
goto a3
a0:G=0
c6=b+48+aE<<3
ac= *_i32(a,uint32(c6))
ad= *_i32(a,uint32(c6)+4)
c7=base.B2i32(G<ab)
if base.B2i32(c7==G)&base.B2i32(ac<=G)==G{goto ba
}
bm=G
bb:di=bm<<1
if di!=0{goto bc
}
bd:bn=bm
dj=ad
goto a1
ba:bh=0
bi=base.B2i32(bh<ac)
H=bh
I=bh
aF=av
bj=G
bk=c7
C:if bi&1==0{goto D
}
if bk&1!=0{goto be
}
bf:da=1
ae=I
dc=ad+H<<(uint(da)%32)
af=H+da
bg:dd=int32(*_u16(a,uint32(dc)))
*_u16(a,uint32(aF))=uint16(dd)
bl=bj+1
de=aF+2
if ac<=af{goto bh
}
fd=int32(*_u16(a,uint32(ad+af<<1)))
df=2
fe= *_i32(a,uint32(k+fd<<(uint(df)%32)))
ff= *_i32(a,uint32(k+dd<<(uint(df)%32)))
ag=af+base.B2i32(fe==ff)
bi:dg=base.B2i32(ag<ac)
dh=base.B2i32(ae<ab)
if ae<ab{bi=dg
H=ag
I=ae
aF=de
bj=bl
bk=dh
goto C
}
if ag<ac{bi=dg
H=ag
I=ae
aF=de
bj=bl
bk=dh
goto C
}
bm=bl
goto bb
D:db=1
ae=I+db
dc=aD+I<<(uint(db)%32)
af=H
goto bg
be:c8=1
e9=int32(*_u16(a,uint32(ad+H<<(uint(c8)%32))))
c9=2
fa= *_i32(a,uint32(k+e9<<(uint(c9)%32)))
fb=int32(*_u16(a,uint32(aD+I<<(uint(c8)%32))))
fc= *_i32(a,uint32(k+fb<<(uint(c9)%32)))
if uint32(fc)<=uint32(fa){goto D
}
goto bf
bh:ag=af
goto bi
bc:base.MemoryCopy(m,ad,av,di)
goto bd
i:bF=bu
bG=bv
bH=bw
bI=bx
bJ=bC
bK=by
bL=bz
aJ=bA
bM=bB
bN=bD
bO=bE
goto h
s:fm= *_i32(a,uint32(s)+96)
fn= *_i32(a,uint32(c)+32)
fo= *_i32(a,uint32(fn))
gT= *_i64(a,uint32(fo)+32)
gU= *_i64(a,uint32(c)+84)
if gT!=gU{L=0
goto f
}
*_i32(a,uint32(s)+128)=r
aH=int32(uint32(l5)>>2)&3
if aH!=0{goto bj
}
bk:b2=base.I64_extend_i32_u(R)
*_i64(a,uint32(e)+48)=b2*base.I64_extend_i32_u(ce)
dp= *_i32(a,uint32(c)+4)
fs= *_i32(a,uint32(dp))
ft= *_i32(a,uint32(fs)+40)
fu=m.T0[ft].(func(*base.Module,int32,int32,int32)int32)(m,dp,39,0)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
dq= *_i32(a,uint32(c)+4)
fw= *_i32(a,uint32(dq))
fx= *_i32(a,uint32(fw)+24)
dr=m.T0[fx].(func(*base.Module,int32,int32)int32)(m,dq,e+32)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
if dr!=0{v=dr
goto d
}
d2= *_i64(a,uint32(e)+32)
d3= *_i64(a,uint32(e)+48)
if d3<=d2{goto E
}
gV=int64(*_u32(a,uint32(c)+68))
if d2+gV*b2+65536<d3{goto bl
}
dt= *_i32(a,uint32(c)+4)
du= *_i32(a,uint32(dt))
if du==0{goto E
}
fA= *_i32(a,uint32(du)+40)
fB=m.T0[fA].(func(*base.Module,int32,int32,int32)int32)(m,dt,5,e+48)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
E:dv= *_i32(a,uint32(i)+4)
if 0<dv{goto bm
}
bn: *_i32(a,uint32(i))= -1
bo:v=0
d:dI= *_i32(a,uint32(c)+4)
dJ= *_i32(a,uint32(dI))
if dJ!=0{goto bp
}
bq:if v!=0{L=v
goto f
}
fS= *_i32(a,uint32(c)+32)
fT= *_i32(a,uint32(fS))
fU= *_i32(a,uint32(fT)+16)
if r!=fU{goto F
}
dK= *_i32(a,uint32(c)+4)
gW=int64(*_u32(a,uint32(c)+72))
fV= *_i32(a,uint32(dK))
fW= *_i32(a,uint32(fV)+16)
dL=m.T0[fW].(func(*base.Module,int32,int64)int32)(m,dK,gW*base.I64_extend_i32_u(R))
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
if dL!=0{L=dL
goto f
}
if aH==0{goto F
}
dM= *_i32(a,uint32(c)+4)
fY= *_i32(a,uint32(dM))
fZ= *_i32(a,uint32(fY)+20)
dN=m.T0[fZ].(func(*base.Module,int32,int32)int32)(m,dM,aH)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if dN!=0{L=dN
goto f
}
F: *_i32(a,uint32(s)+96)=r
L=0
f:f1=int32(*_u8(a,uint32(c)+43))
if f1!=0{bu=c
bv=ah
bw=B
bx=J
by=ai
bz=aj
bA=L
bB=e
bC=i
bD=ak
bE=s
goto i
}
dO= *_i32(a,uint32(c)+4)
f2= *_i32(a,uint32(dO))
f3= *_i32(a,uint32(f2)+56)
f4=m.T0[f3].(func(*base.Module,int32,int32,int32,int32)int32)(m,dO,3,1,9)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
bu=c
bv=ah
bw=B
bx=J
by=ai
bz=aj
bA=L
bB=e
bC=i
bD=ak
bE=s
goto i
t:if bo!=0{bu=c
bv=ah
bw=B
bx=J
by=ai
bz=aj
bA=bo
bB=e
bC=i
bD=ak
bE=s
goto i
}
goto s
bj:dn= *_i32(a,uint32(c)+8)
fp= *_i32(a,uint32(dn))
fq= *_i32(a,uint32(fp)+20)
do=m.T0[fq].(func(*base.Module,int32,int32)int32)(m,dn,aH)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if do!=0{v=do
goto d
}
goto bk
bl: *_i32(a,uint32(e)+8)=9116851
*_i32(a,uint32(e)+4)=69810
*_i32(a,uint32(e))=8713303
ds=11
Fn22847(m,ds,9158234,e)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
v=ds
goto d
bm:dw=dv
dx=0
br:fD= *_i32(a,uint32(i))
bp=dw
al= -1
aI=dx
bs:dy=bp-1
K=i+8+dy*20
bq= *_i32(a,uint32(K))
dz= *_i32(a,uint32(K)+12)
if dz<=bq{t=al
u=aI
goto j
}
fE= *_i32(a,uint32(K)+4)
fF= *_i32(a,uint32(K)+8)
br=fE+bq<<1
dA=bq
bt:dB=int32(*_u16(a,uint32(br)))
bs= *_i32(a,uint32(fF+dB<<2))
if uint32(fD)<uint32(bs){goto bu
}
bt=dA+1
*_i32(a,uint32(K))=bt
if bt!=dz{br=br+2
dA=bt
goto bt
}
t=al
u=aI
j:if 1<bp{bp=dy
al=t
aI=u
goto bs
}
*_i32(a,uint32(i))=t
if t== -1{goto bo
}
fH= *_i32(a,uint32(l1)+296)
if fH!=0{goto bv
}
if uint32(u)<=uint32(fm){goto k
}
if uint32(r)<uint32(u){goto k
}
if uint32(ce)<uint32(t){goto k
}
dD= *_i32(a,uint32(c)+8)
fJ= *_i32(a,uint32(dD))
fK= *_i32(a,uint32(fJ)+8)
dE=m.T0[fK].(func(*base.Module,int32,int32,int32,int64)int32)(m,dD,l7,R,base.I64_extend_i32_u(u-1)*base.I64_extend_i32_u(R|24)+56)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
if dE!=0{v=dE
goto d
}
dF= *_i32(a,uint32(c)+4)
fM= *_i32(a,uint32(dF))
fN= *_i32(a,uint32(fM)+12)
dG=m.T0[fN].(func(*base.Module,int32,int32,int32,int64)int32)(m,dF,l7,R,base.I64_extend_i32_u(t-1)*b2)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
if dG!=0{v=dG
goto d
}
k:dH= *_i32(a,uint32(i)+4)
if 0<dH{dw=dH
dx=u
goto br
}
goto bn
bu:if uint32(al)<=uint32(bs){t=al
u=aI
goto j
}
fG= *_i32(a,uint32(K)+16)
t=bs
u=fG+dB
goto j
bv:fI=int32(*_u8(a,uint32(l1)+87))
if fI!=0{goto bw
}
dC=9
bx:v=dC
goto d
bw:dC=7
goto bx
bp:fP= *_i32(a,uint32(dJ)+40)
fQ=m.T0[fP].(func(*base.Module,int32,int32,int32)int32)(m,dI,37,0)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
goto bq
au:dP=aJ
goto av
ak:p=5
goto c
al:p=0
goto c
v:if C==3{goto by
}
bS=0
bz:gl=int32(*_u8(a,uint32(j)+43))
if gl!=0{p=bS
goto c
}
dT= *_i32(a,uint32(j)+4)
dU=4
gm= *_i32(a,uint32(dT))
gn= *_i32(a,uint32(gm)+56)
gp=m.T0[gn].(func(*base.Module,int32,int32,int32,int32)int32)(m,dT,dU,dU,9)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
p=bS
goto c
w:if bR!=0{p=bR
goto c
}
goto v
by:gf= *_i32(a,uint32(N)+48)
Fn23207(m,j,gf)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
dS= *_i32(a,uint32(j)+8)
gh= *_i32(a,uint32(dS))
gi= *_i32(a,uint32(gh)+16)
gj=m.T0[gi].(func(*base.Module,int32,int64)int32)(m,dS,0)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
bS=gj
goto bz
an:gs= *(*int32)(unsafe.Add(a,_consts[28]))
gt=m.T0[gs].(func(*base.Module,int32)int32)(m,am)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
gv=28166848
gw= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=gw-gt
gx=28166884
gy= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=gy-1
goto ao
aq:gB= *_i32(a,uint32(ap)+68)
*_i32(a,uint32(bW))=gB
goto ar
R:O=0
*_i64(a,uint32(d)+92)=O
*_i64(a,uint32(d)+84)=O
*_i64(a,uint32(d)+76)=O
*_i64(a,uint32(d)+68)=O
*_i64(a,uint32(d)+60)=O
*_i64(a,uint32(d)+52)=O
goto S
T:gH=int32(*_u8(a,uint32(d)+43))
if gH==0{goto bA
}
bB:b1=0
*_i32(a,uint32(d)+104)=b1
*_u8(a,uint32(d)+44)=uint8(b1)
*_u8(a,uint32(d)+47)=uint8(b1)
goto U
bA:dV= *_i32(a,uint32(d)+4)
gI= *_i32(a,uint32(dV))
gJ= *_i32(a,uint32(gI)+56)
gK=m.T0[gJ].(func(*base.Module,int32,int32,int32,int32)int32)(m,dV,0,1,9)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
goto bB
V:gN=int32(*_u8(a,uint32(d)+43))
if gN==0{goto bC
}
bD:gS=0
*_u8(a,uint32(d)+45)=uint8(gS)
goto W
bC:dW= *_i32(a,uint32(d)+4)
dX=1
gO= *_i32(a,uint32(dW))
gP= *_i32(a,uint32(gO)+56)
gQ=m.T0[gP].(func(*base.Module,int32,int32,int32,int32)int32)(m,dW,dX,dX,9)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
goto bD
X:dY=l
goto Y
Z:dZ=l
goto aa
}
func Fn23905(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cA,cB,cC,b,x,Y,Z,cD,cE,cF,cG,p,cH,cI,G,cJ int32
var cK,cL,e,cM,cN,aa,ab,cO,cP,ac,ad,y,ae,cQ,cR,cS int32
var af,ag,cT,ah,ai,cU,aj,cV,cW,cX,cY,cZ,ak,al,c0,j int32
var c1,c2,c3,am,c4,an,ao,c5,ap,H,aq,ar,as,at,au,c6 int32
var c7,c8,c9,da,I,db,av,aw,dc,ax,J,ay,K,az,c,d int32
var aA,aB,aC,D,aD,dd,de,df,k,o,dg,dh,di,dj,dk,dl int32
var aE,dm,aF,aG,dn,aH,aI,aJ,aK,aL,aM,do,dp,dq,dr,aN int32
var ds,L,aO,N,aP,aQ,dt,du,aR,f,dv,dw,aS,aT,dx,dy int32
var aU,aV,z,aW,dz,dA,dB,aX,aY,dC,aZ,a0,dD,a1,dE,dF int32
var dG,dH,dI,a2,a3,dJ,dK,dL,dM,dN,dO,dP,O,E,a4,dQ int32
var P,dR,dS,dT,Q,dU,dV,dW,dX,dY,dZ,d0,d1,d2,a5,a6 int32
var d3,a7,a8,a9,ba,bb,bc,R,d4,bd,d5,be,g,d6,d7,bf int32
var bg,d8,d9,bh,bi,A,bj,ea,eb,ec,bk,bl,ed,bm,bn,ee int32
var bo,ef,eg,eh,ei,ej,bp,bq,ek,S,el,em,en,eo,ep,eq int32
var er,es,et,eu,ev,q,br,ew,bs,bt,ex,bu,bv,bw,bx,by int32
var ey,bz,bA,bB,bC,ez,eA,eB,eC,h,eD,eE,bD,bE,eF,eG int32
var bF,bG,B,bH,eH,eI,eJ,bI,bJ,eK,bK,bL,eL,bM,eM,eN int32
var eO,eP,eQ,bN,bO,eR,eS,eT,eU,bP,i,eV,eW,bQ,bR,eX int32
var eY,bS,bT,C,bU,eZ,e0,e1,bV,bW,e2,bX,bY,e3,bZ,e4 int32
var e5,e6,e7,e8,b0,b1,e9,T,fa,fb,fc,fd,fe,b2,ff,b3 int32
var b4,b5,U,fg,fh,b6,fi,l,n,fj,fk,fl,fm,fn,fo,fp int32
var fq,fr,fs,ft,fu,fv,fw,fx,fy,fz,fA,b7,fB,b8,b9,F int32
var ca,fC,fD,fE,fF int32
var r,cb,cc,cd,s,ce,fG,fH,fI,cf,fJ,cg,ch,fK,fL,fM int64
var fN,fO,fP,t,ci,cj,fQ,fR,fS,fT,fU,ck,fV,fW,fX,fY int64
var fZ,f0,f1,f2,f3,f4,f5,f6,u,cl,cm,cn,f7,co,f8,f9 int64
var ga,gb,cp,gc,V,W,cq,X,gd,ge,v,cr,cs,gf,gg,gh int64
var gi,gj,gk,gl,gm,w,ct,cu,gn,cv,gp,cw,gq,gr,gs,gt int64
var gu,cx,cy,cz,gv,gw,gx,gy,gz,gA float64
_,_=fu,fw
cA=m.G0
cB=m.G4
if cA-cB<65536{goto p
}
cC=m.G0
b=cC-480
m.G0=b
if l1==0{goto c
}
x= *_i32(a,uint32(l2))
if x==0{goto c
}
Y=int32(*_u16(a,uint32(x)+16))
Z=514
if Y&Z!=Z{goto l
}
cD=int32(*_u8(a,uint32(x)+18))
if cD!=1{goto l
}
cE= *_i32(a,uint32(x)+8)
p=cE
q:if p==0{goto c
}
cH=Fn23898(m,l0,l1-1,l2+4,b+384)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH!=0{goto c
}
G=0
*_u16(a,uint32(b)+380)=uint16(G)
*_i32(a,uint32(b)+376)=G
*_i32(a,uint32(b)+368)=G
*_i64(a,uint32(b)+360)=0
cJ= *_i32(a,uint32(l0))
cK= *_i32(a,uint32(cJ)+20)
cL= *_i32(a,uint32(cK)+120)
*_i32(a,uint32(b)+372)=cL
e=b+384
cM=int32(*_u8(a,uint32(e)+40))
if cM!=0{goto e
}
cN=int32(*_u8(a,uint32(e)+41))
if cN==0{goto r
}
ab= *_i32(a,uint32(e)+8)
if uint32(ab-10000)<4294952583{goto s
}
cO= *_i32(a,uint32(e)+16)
cP= *_i32(a,uint32(e)+12)
ac=ab
ad=cO
y=cP
t:ae=int32(*_u8(a,uint32(e)+44))
if ae&1==0{goto u
}
s:r=0
*_i64(a,uint32(e)+40)=r
*_i64(a,uint32(e)+32)=r
*_i64(a,uint32(e)+24)=r
*_i64(a,uint32(e)+16)=r
*_i64(a,uint32(e)+8)=r
*_i64(a,uint32(e))=r
cQ=2
*_u8(a,uint32(e)+44)=uint8(cQ)
v:j=b+384
c1=int32(*_u8(a,uint32(j)+41))
if c1!=0{goto m
}
c2=int32(*_u8(a,uint32(j)+40))
if c2==0{goto w
}
cd= *_i64(a,uint32(j))
if 464269060800000<=uint64(cd){goto x
}
ce=base.I64_div_u_s(cd+43200000,int64(86400000))
am=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(ce),float64(32044.75)),float64(36524.25)))
c4=base.I32_div_s(am+48,int32(-4))
an=base.I32_wrap_i64(ce)+am+c4+1498
ao=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(an),float64(-122.1)),float64(365.25)))
c5=base.I32_div_u_s(ao&32767*36525,int32(100))
ap=an-c5
H=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(ap),float64(30.6001)))
if H<14{goto y
}
aq= -13
z:ar=aq+H
*_i32(a,uint32(j)+12)=ar
*_i32(a,uint32(j)+16)=ap-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(H),float64(30.6001)))
if 2<ar{goto A
}
as= -4715
B:at=as+ao
au=8
C:c6=1
*_u8(a,uint32(j)+41)=uint8(c6)
*_i32(a,uint32(j+au))=at
m:c7=int32(*_u8(a,uint32(j)+42))
if c7==0{goto D
}
E:ax=b+477
J=b+452
ay=b+429
K=b+404
az=0
c=az
d=az
b:aA=int32(*_u8(a,uint32(c+p)))
if aA!=37{goto F
}
if uint32(c)<=uint32(d){goto k
}
aB=p+d
aC= *_i32(a,uint32(b)+376)
D=c-d
aD=aC+D
dd= *_i32(a,uint32(b)+368)
if uint32(dd)<=uint32(aD){goto G
}
*_i32(a,uint32(b)+376)=aD
if D==0{goto k
}
df= *_i32(a,uint32(b)+364)
base.MemoryCopy(m,df+aC,aB,D)
k:k=c+2
o=int32(*_u8(a,uint32(p+(c+1))))
switch o-37{case 0:goto H
default:case 33:goto I
case 34,66:goto J
case 35,70:goto K
case 36,71:goto L
case 37:goto M
case 40:goto N
case 43,75:goto O
case 45:goto P
case 46:goto Q
case 47:goto R
case 48:goto S
case 49:goto T
case 50:goto U
case 52:goto V
case 63,64:goto W
case 65:goto X
case 69:goto Y
case 72:goto Z
case 78:goto aa
case 80,82:goto ab
}
fi=int32(*_u8(a,uint32(b)+381))
if fi&4==0{goto c
}
l= *_i32(a,uint32(b)+364)
if l==0{goto c
}
n= *_i32(a,uint32(b)+360)
if n==0{goto n
}
fj= *_i32(a,uint32(n)+356)
if uint32(fj)<=uint32(l){goto o
}
fk= *_i32(a,uint32(n)+348)
if uint32(fk)<=uint32(l){goto ac
}
fm= *_i32(a,uint32(n)+352)
if uint32(l)<uint32(fm){goto o
}
fn= *_i32(a,uint32(n)+336)
*_i32(a,uint32(l))=fn
*_i32(a,uint32(n)+336)=l
c:m.G0=b+480
return
p:base.Wasm_trap_unreachable()
for{}
l:if Y&1!=0{goto c
}
cF=Fn22866(m,x,1)
a=m.M
cG=m.ExcPending
if cG==0{p=cF
goto q
}
a:return
e:goto v
u:cR=1
*_u8(a,uint32(e)+40)=uint8(cR)
cS=base.B2i32(y<3)
if y<3{goto ad
}
af=y
ae:ag=306001
cT=base.I32_div_s(af*ag+ag,int32(10000))
ah=ac-cS
ai=100
cU=base.I32_div_u_s(ah*36525+172251900,ai)
aj=(ah+4800)&65535
cV=base.I32_div_u_s(aj,ai)
cW=base.I32_div_u_s(aj,int32(400))
cb=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(ad+cT+cU-cV+cW+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(e))=cb
cX=int32(*_u8(a,uint32(e)+42))
if cX==0{goto e
}
cY= *_i32(a,uint32(e)+24)
cZ= *_i32(a,uint32(e)+20)
gu= *_f64(a,uint32(e)+32)
cc=base.I64_extend_i32_s(cY*60000+cZ*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gu,float64(1000)),float64(0.5)))+cb)
*_i64(a,uint32(e))=cc
ak= *_i32(a,uint32(e)+28)
if ak==0{goto e
}
al=0
*_u16(a,uint32(e)+41)=uint16(al)
*_i32(a,uint32(e)+28)=al
c0=ae&230|8
*_u8(a,uint32(e)+44)=uint8(c0)
*_i64(a,uint32(e))=cc-base.I64_extend_i32_s(ak*60000)
goto e
r:aa=1
ac=2000
ad=aa
y=aa
goto t
ad:af=y+12
goto ae
w: *_i64(a,uint32(j)+8)=4294969296
at=1
au=16
goto C
x:s=0
*_i64(a,uint32(j)+40)=s
*_i64(a,uint32(j)+32)=s
*_i64(a,uint32(j)+24)=s
*_i64(a,uint32(j)+16)=s
*_i64(a,uint32(j)+8)=s
*_i64(a,uint32(j))=s
c3=2
*_u8(a,uint32(j)+44)=uint8(c3)
goto m
y:aq= -1
goto z
A:as= -4716
goto B
D:Fn23899(m,j)
a=m.M
c8=1
*_u8(a,uint32(j)+42)=uint8(c8)
c9=int32(*_u8(a,uint32(j)+44))
da=c9&254
*_u8(a,uint32(j)+44)=uint8(da)
fG= *_i64(a,uint32(j))
fH=base.I64_rem_s(fG+43200000,int64(86400000))
I=base.I32_wrap_i64(fH)
db=base.I32_div_s(I,int32(3600000))
*_i32(a,uint32(j)+20)=db
av=60000
aw=base.I32_div_s(I,av)
dc=base.I32_rem_s(base.I32_extend16_s(aw),int32(60))
*_i32(a,uint32(j)+24)=dc
*_f64(a,uint32(j)+32)=base.F64_div(base.F64_convert_i32_s(I-aw*av),float64(1000))
goto E
af:if uint32(c)<=uint32(d){goto f
}
b8=p+d
b9= *_i32(a,uint32(b)+376)
F=c-d
ca=b9+F
fC= *_i32(a,uint32(b)+368)
if uint32(fC)<=uint32(ca){goto ag
}
*_i32(a,uint32(b)+376)=ca
if F==0{goto f
}
fE= *_i32(a,uint32(b)+364)
base.MemoryCopy(m,fE+b9,b8,F)
f:Fn23791(m,l0,b+360)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
goto c
F:if aA==0{goto af
}
c=c+1
goto b
G:Fn22863(m,b+360,aB,D)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto k
d:c=c+2
d=k
goto b
W:fA= *_i32(a,uint32(b)+400)
*_i32(a,uint32(b))=fA
if o==100{goto ah
}
b7=9091584
ai:Fn22868(m,b+360,b7,b)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
goto d
H:gs=int64(*_u32(a,uint32(b)+368))
gt=int64(*_u32(a,uint32(b)+376))
if uint64(gs)<=uint64(gt+1){goto aj
}
b3=1
ak:b4=b3+1
al:b5= *_i32(a,uint32(b)+376)
U=1
*_i32(a,uint32(b)+376)=b5+U
fg= *_i32(a,uint32(b)+364)
fh=37
*_u8(a,uint32(b5+fg))=uint8(fh)
b6=b4-U
if uint32(U)<uint32(b6){b4=b6
goto al
}
goto d
V:fd= *_i32(a,uint32(b)+392)
*_i32(a,uint32(b)+304)=fd
Fn22868(m,b+360,9090943,b+304)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
c=c+2
d=k
goto b
U:gh= *_i64(a,uint32(b)+424)
*_i64(a,uint32(b)+472)=gh
gi= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+448)=gi
gj= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+440)=gj
gk= *_i64(a,uint32(b)+416)
*_i64(a,uint32(b)+464)=gk
gl= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+456)=gl
gm= *_i64(a,uint32(b)+384)
*_i64(a,uint32(b)+432)=gm
eU=0
*_u8(a,uint32(b)+472)=uint8(eU)
bP=1
*_i32(a,uint32(b)+448)=bP
*_i32(a,uint32(b)+444)=bP
i=b+432
eV=int32(*_u8(a,uint32(i)+40))
if eV!=0{goto g
}
eW=int32(*_u8(a,uint32(i)+41))
if eW==0{goto am
}
bR= *_i32(a,uint32(i)+8)
if uint32(bR-10000)<4294952583{goto an
}
eX= *_i32(a,uint32(i)+16)
eY= *_i32(a,uint32(i)+12)
bS=bR
bT=eX
C=eY
ao:bU=int32(*_u8(a,uint32(i)+44))
if bU&1==0{goto ap
}
an:w=0
*_i64(a,uint32(i)+40)=w
*_i64(a,uint32(i)+32)=w
*_i64(a,uint32(i)+24)=w
*_i64(a,uint32(i)+16)=w
*_i64(a,uint32(i)+8)=w
*_i64(a,uint32(i))=w
eZ=2
*_u8(a,uint32(i)+44)=uint8(eZ)
aq:gn= *_i64(a,uint32(b)+384)
cv=gn+43200000
gp= *_i64(a,uint32(b)+432)
cw=86400000
gq=base.I64_div_s(cv-gp,cw)
gr=base.I64_div_s(cv,cw)
T=7
fa=base.I32_rem_s(base.I32_wrap_i64(gr),T)
fb=base.I32_div_s(base.I32_wrap_i64(gq)-fa+T,T)
*_i32(a,uint32(b)+288)=fb
Fn22868(m,b+360,9091559,b+288)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
c=c+2
d=k
goto b
T:eo= *_i32(a,uint32(b)+392)
*_i32(a,uint32(b)+352)=eo
ga= *_i64(a,uint32(K))
*_i64(a,uint32(b)+320)=ga
gb= *_i64(a,uint32(K)+8)
*_i64(a,uint32(b)+328)=gb
ep= *_i32(a,uint32(K)+16)
*_i32(a,uint32(b)+336)=ep
eq=int32(*_u16(a,uint32(ay)))
*_u16(a,uint32(b)+316)=uint16(eq)
er=int32(*_u8(a,uint32(ay)+2))
*_u8(a,uint32(b)+318)=uint8(er)
cp= *_i64(a,uint32(b)+384)
gc=base.I64_div_s(cp+43200000,int64(86400000))
es=base.I32_rem_s(base.I32_wrap_i64(gc),int32(7))
V=cp+base.I64_extend_i32_s((3-es)*86400000)
et=int32(*_u8(a,uint32(b)+428))
eu=int32(*_u16(a,uint32(b)+426))
ev=int32(*_u8(a,uint32(b)+424))
if ev==0{goto ar
}
if 464269060800000<=uint64(V){goto as
}
cq=base.I64_div_u_s(V+43200000,int64(86400000))
br=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(cq),float64(32044.75)),float64(36524.25)))
ew=base.I32_div_s(br+48,int32(-4))
bs=base.I32_wrap_i64(cq)+br+ew+1498
bt=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(bs),float64(-122.1)),float64(365.25)))
ex=base.I32_div_u_s(bt&32767*36525,int32(100))
bu=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(bs-ex),float64(30.6001)))
if bu<14{goto at
}
bv= -13
au:if 2<bv+bu{goto av
}
bw= -4715
aw:bx=bw+bt
by=b+352
ax: *_i32(a,uint32(by))=bx
ey= *_i32(a,uint32(b)+352)
bz=et
bA=eu
X=V
bB=ey
bC=1
ay:gd= *_i64(a,uint32(b)+320)
*_i64(a,uint32(J))=gd
ge= *_i64(a,uint32(b)+328)
*_i64(a,uint32(J)+8)=ge
ez= *_i32(a,uint32(b)+336)
*_i32(a,uint32(J)+16)=ez
eA=int32(*_u16(a,uint32(b)+316))
*_u16(a,uint32(ax))=uint16(eA)
eB=int32(*_u8(a,uint32(b)+318))
*_u8(a,uint32(ax)+2)=uint8(eB)
*_i32(a,uint32(b)+440)=bB
*_u8(a,uint32(b)+476)=uint8(bz)
*_u16(a,uint32(b)+474)=uint16(bA)
*_u8(a,uint32(b)+473)=uint8(bC)
eC=0
*_u8(a,uint32(b)+472)=uint8(eC)
*_i64(a,uint32(b)+444)=4294967297
*_i64(a,uint32(b)+432)=X
h=b+432
eD=int32(*_u8(a,uint32(h)+40))
if eD!=0{goto h
}
eE=int32(*_u8(a,uint32(h)+41))
if eE==0{goto az
}
bE= *_i32(a,uint32(h)+8)
if uint32(bE-10000)<4294952583{goto aA
}
eF= *_i32(a,uint32(h)+16)
eG= *_i32(a,uint32(h)+12)
bF=bE
bG=eF
B=eG
aB:bH=int32(*_u8(a,uint32(h)+44))
if bH&1==0{goto aC
}
aA:v=0
*_i64(a,uint32(h)+40)=v
*_i64(a,uint32(h)+32)=v
*_i64(a,uint32(h)+24)=v
*_i64(a,uint32(h)+16)=v
*_i64(a,uint32(h)+8)=v
*_i64(a,uint32(h))=v
eH=2
*_u8(a,uint32(h)+44)=uint8(eH)
aD:gf= *_i64(a,uint32(b)+432)
gg=base.I64_div_s(X-gf+43200000,int64(86400000))
eS=base.I32_div_s(base.I32_wrap_i64(gg),int32(7))
*_i32(a,uint32(b)+272)=eS+1
Fn22868(m,b+360,9091559,b+272)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
c=c+2
d=k
goto b
S:f1= *_i64(a,uint32(b)+424)
*_i64(a,uint32(b)+472)=f1
f2= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+448)=f2
f3= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+440)=f3
f4= *_i64(a,uint32(b)+416)
*_i64(a,uint32(b)+464)=f4
f5= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+456)=f5
f6= *_i64(a,uint32(b)+384)
*_i64(a,uint32(b)+432)=f6
d5=0
*_u8(a,uint32(b)+472)=uint8(d5)
be=1
*_i32(a,uint32(b)+448)=be
*_i32(a,uint32(b)+444)=be
g=b+432
d6=int32(*_u8(a,uint32(g)+40))
if d6!=0{goto i
}
d7=int32(*_u8(a,uint32(g)+41))
if d7==0{goto aE
}
bg= *_i32(a,uint32(g)+8)
if uint32(bg-10000)<4294952583{goto aF
}
d8= *_i32(a,uint32(g)+16)
d9= *_i32(a,uint32(g)+12)
bh=bg
bi=d8
A=d9
aG:bj=int32(*_u8(a,uint32(g)+44))
if bj&1==0{goto aH
}
aF:u=0
*_i64(a,uint32(g)+40)=u
*_i64(a,uint32(g)+32)=u
*_i64(a,uint32(g)+24)=u
*_i64(a,uint32(g)+16)=u
*_i64(a,uint32(g)+8)=u
*_i64(a,uint32(g))=u
ea=2
*_u8(a,uint32(g)+44)=uint8(ea)
aI:cn= *_i64(a,uint32(b)+384)
f7= *_i64(a,uint32(b)+432)
co=86400000
f8=base.I64_div_s(cn-f7+43200000,co)
f9=base.I64_div_s(cn+129600000,co)
S=7
el=base.I32_rem_s(base.I32_wrap_i64(f9),S)
em=base.I32_div_s(base.I32_wrap_i64(f8)-el+S,S)
*_i32(a,uint32(b)+256)=em
Fn22868(m,b+360,9091559,b+256)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
c=c+2
d=k
goto b
ab:fX= *_i64(a,uint32(b)+384)
fY=base.I64_div_s(fX+129600000,int64(86400000))
a5=base.I32_rem_s(base.I32_wrap_i64(fY),int32(7))
fZ=int64(*_u32(a,uint32(b)+368))
f0=int64(*_u32(a,uint32(b)+376))
if uint64(fZ)<=uint64(f0+1){goto aJ
}
a7=1
aK:a8=a5+48
if a5!=0{goto aL
}
a9=55
aM:if o==117{goto aN
}
ba=a8
aO:bb=a7+1
aP:bc= *_i32(a,uint32(b)+376)
R=1
*_i32(a,uint32(b)+376)=bc+R
d4= *_i32(a,uint32(b)+364)
*_u8(a,uint32(bc+d4))=uint8(ba)
bd=bb-R
if uint32(R)<uint32(bd){bb=bd
goto aP
}
goto d
R:fW= *_i64(a,uint32(b)+404)
*_i64(a,uint32(b)+240)=fW
gx= *_f64(a,uint32(b)+416)
*_i32(a,uint32(b)+248)=base.I32_trunc_sat_f64_s(gx)
Fn22868(m,b+360,9091488,b+240)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
c=c+2
d=k
goto b
Q:gw= *_f64(a,uint32(b)+416)
*_i32(a,uint32(b)+224)=base.I32_trunc_sat_f64_s(gw)
Fn22868(m,b+360,9091559,b+224)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
c=c+2
d=k
goto b
aa:ck= *_i64(a,uint32(b)+384)
dY=int32(*_u8(a,uint32(b)+428))
if dY&4!=0{goto aQ
}
fV=base.I64_div_s(ck,int64(1000))
*_i64(a,uint32(b)+192)=fV-210866760000
Fn22868(m,b+360,9012999,b+192)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
c=c+2
d=k
goto b
P:fU= *_i64(a,uint32(b)+404)
*_i64(a,uint32(b)+176)=fU
Fn22868(m,b+360,9091493,b+176)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
c=c+2
d=k
goto b
O:O= *_i32(a,uint32(b)+376)
E=O+2
a4= *_i32(a,uint32(b)+368)
dQ= *_i32(a,uint32(b)+404)
if 12<=dQ{goto aR
}
if o==112{goto aS
}
Q=8783746
aT:if uint32(a4)<=uint32(E){goto aU
}
*_i32(a,uint32(b)+376)=E
dV= *_i32(a,uint32(b)+364)
dW=int32(*_u16(a,uint32(Q)))
*_u16(a,uint32(dV+O))=uint16(dW)
c=c+2
d=k
goto b
N:dO= *_i32(a,uint32(b)+408)
*_i32(a,uint32(b)+160)=dO
Fn22868(m,b+360,9091559,b+160)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
c=c+2
d=k
goto b
Z:dM= *_i32(a,uint32(b)+396)
*_i32(a,uint32(b)+144)=dM
Fn22868(m,b+360,9091559,b+144)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
c=c+2
d=k
goto b
M:fT= *_i64(a,uint32(b)+384)
*_f64(a,uint32(b)+128)=base.F64_div(base.F64_convert_i64_s(fT),float64(8.64e+07))
Fn22868(m,b+360,8863015,b+128)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
c=c+2
d=k
goto b
Y:fK= *_i64(a,uint32(b)+424)
*_i64(a,uint32(b)+472)=fK
fL= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+448)=fL
fM= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+440)=fM
fN= *_i64(a,uint32(b)+416)
*_i64(a,uint32(b)+464)=fN
fO= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+456)=fO
fP= *_i64(a,uint32(b)+384)
*_i64(a,uint32(b)+432)=fP
du=0
*_u8(a,uint32(b)+472)=uint8(du)
aR=1
*_i32(a,uint32(b)+448)=aR
*_i32(a,uint32(b)+444)=aR
f=b+432
dv=int32(*_u8(a,uint32(f)+40))
if dv!=0{goto j
}
dw=int32(*_u8(a,uint32(f)+41))
if dw==0{goto aV
}
aT= *_i32(a,uint32(f)+8)
if uint32(aT-10000)<4294952583{goto aW
}
dx= *_i32(a,uint32(f)+16)
dy= *_i32(a,uint32(f)+12)
aU=aT
aV=dx
z=dy
aX:aW=int32(*_u8(a,uint32(f)+44))
if aW&1==0{goto aY
}
aW:t=0
*_i64(a,uint32(f)+40)=t
*_i64(a,uint32(f)+32)=t
*_i64(a,uint32(f)+24)=t
*_i64(a,uint32(f)+16)=t
*_i64(a,uint32(f)+8)=t
*_i64(a,uint32(f))=t
dz=2
*_u8(a,uint32(f)+44)=uint8(dz)
aZ:fQ= *_i64(a,uint32(b)+384)
fR= *_i64(a,uint32(b)+432)
fS=base.I64_div_s(fQ-fR+43200000,int64(86400000))
*_i32(a,uint32(b)+112)=base.I32_wrap_i64(fS)+1
Fn22868(m,b+360,9091202,b+112)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
c=c+2
d=k
goto b
L:L= *_i32(a,uint32(b)+404)
aO=12
if aO<L{goto a0
}
N=L
a1:if N!=0{goto a2
}
aP=12
a3: *_i32(a,uint32(b)+96)=aP
if o==73{goto a4
}
aQ=9091584
a5:Fn22868(m,b+360,aQ,b+96)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
c=c+2
d=k
goto b
K:dr= *_i32(a,uint32(b)+404)
*_i32(a,uint32(b)+80)=dr
if o==72{goto a6
}
aN=9091584
a7:Fn22868(m,b+360,aN,b+80)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
c=c+2
d=k
goto b
J:dj= *_i32(a,uint32(b)+392)
*_i32(a,uint32(b)+432)=dj
cf= *_i64(a,uint32(b)+384)
fJ=base.I64_div_s(cf+43200000,int64(86400000))
dk=base.I32_rem_s(base.I32_wrap_i64(fJ),int32(7))
dl=int32(*_u8(a,uint32(b)+424))
if dl==0{goto a8
}
cg=cf+base.I64_extend_i32_s((3-dk)*86400000)
if 464269060800000<=uint64(cg){goto a9
}
ch=base.I64_div_u_s(cg+43200000,int64(86400000))
aE=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(ch),float64(32044.75)),float64(36524.25)))
dm=base.I32_div_s(aE+48,int32(-4))
aF=base.I32_wrap_i64(ch)+aE+dm+1498
aG=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(aF),float64(-122.1)),float64(365.25)))
dn=base.I32_div_u_s(aG&32767*36525,int32(100))
aH=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(aF-dn),float64(30.6001)))
if aH<14{goto ba
}
aI= -13
bb:if 2<aI+aH{goto bc
}
aJ= -4715
bd:aK=aJ+aG
aL=b+432
be: *_i32(a,uint32(aL))=aK
bf:aM= *_i32(a,uint32(b)+432)
if o==103{goto bg
}
*_i32(a,uint32(b)+64)=aM
Fn22868(m,b+360,9090943,b- -64)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
c=c+2
d=k
goto b
I:dh= *_i32(a,uint32(b)+392)
*_i32(a,uint32(b)+32)=dh
fI= *_i64(a,uint32(b)+396)
*_i64(a,uint32(b)+36)=fI
Fn22868(m,b+360,9091549,b+32)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
c=c+2
d=k
goto b
X:cx=float64(59.999)
cy= *_f64(a,uint32(b)+416)
if base.F64_gt(cy,cx)!=0{goto bh
}
cz=cy
bi: *_f64(a,uint32(b)+16)=cz
Fn22868(m,b+360,8868950,b+16)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
c=c+2
d=k
goto b
bh:cz=cx
goto bi
a8: *_i32(a,uint32(b)+432)=2000
aK=1
aL=b+320
goto be
a9: *_i32(a,uint32(b)+432)=0
goto bf
ba:aI= -1
goto bb
bc:aJ= -4716
goto bd
bg:do=base.I32_rem_s(aM,int32(100))
*_i32(a,uint32(b)+48)=do
Fn22868(m,b+360,9091559,b+48)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
c=c+2
d=k
goto b
a6:aN=9091559
goto a7
a0:N=L-aO
goto a1
a2:aP=N
goto a3
a4:aQ=9091559
goto a5
j:goto aZ
aY:dA=1
*_u8(a,uint32(f)+40)=uint8(dA)
dB=base.B2i32(z<3)
if z<3{goto bj
}
aX=z
bk:aY=306001
dC=base.I32_div_s(aX*aY+aY,int32(10000))
aZ=aU-dB
a0=100
dD=base.I32_div_u_s(aZ*36525+172251900,a0)
a1=(aZ+4800)&65535
dE=base.I32_div_u_s(a1,a0)
dF=base.I32_div_u_s(a1,int32(400))
ci=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(aV+dC+dD-dE+dF+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(f))=ci
dG=int32(*_u8(a,uint32(f)+42))
if dG==0{goto j
}
dH= *_i32(a,uint32(f)+24)
dI= *_i32(a,uint32(f)+20)
gv= *_f64(a,uint32(f)+32)
cj=base.I64_extend_i32_s(dH*60000+dI*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gv,float64(1000)),float64(0.5)))+ci)
*_i64(a,uint32(f))=cj
a2= *_i32(a,uint32(f)+28)
if a2==0{goto j
}
a3=0
*_u16(a,uint32(f)+41)=uint16(a3)
*_i32(a,uint32(f)+28)=a3
dJ=aW&230|8
*_u8(a,uint32(f)+44)=uint8(dJ)
*_i64(a,uint32(f))=cj-base.I64_extend_i32_s(a2*60000)
goto j
aV:aS=1
aU=2000
aV=aS
z=aS
goto aX
bj:aX=z+12
goto bk
aR:if o==112{goto bl
}
P=8773210
bm:if uint32(a4)<=uint32(E){goto bn
}
*_i32(a,uint32(b)+376)=E
dS= *_i32(a,uint32(b)+364)
dT=int32(*_u16(a,uint32(P)))
*_u16(a,uint32(dS+O))=uint16(dT)
c=c+2
d=k
goto b
bl:P=9253660
goto bm
bn:Fn22863(m,b+360,P,2)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
c=c+2
d=k
goto b
aS:Q=9255841
goto aT
aU:Fn22863(m,b+360,Q,2)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
c=c+2
d=k
goto b
aQ: *_f64(a,uint32(b)+208)=base.F64_div(base.F64_convert_i64_s(ck-210866760000000),float64(1000))
Fn22868(m,b+360,8868957,b+208)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
c=c+2
d=k
goto b
aJ:a6=Fn22867(m,b+360,1)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if a6<=0{goto d
}
a7=a6
goto aK
aL:a9=a8
goto aM
aN:ba=a9
goto aO
i:goto aI
aH:eb=1
*_u8(a,uint32(g)+40)=uint8(eb)
ec=base.B2i32(A<3)
if A<3{goto bo
}
bk=A
bp:bl=306001
ed=base.I32_div_s(bk*bl+bl,int32(10000))
bm=bh-ec
bn=100
ee=base.I32_div_u_s(bm*36525+172251900,bn)
bo=(bm+4800)&65535
ef=base.I32_div_u_s(bo,bn)
eg=base.I32_div_u_s(bo,int32(400))
cl=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bi+ed+ee-ef+eg+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(g))=cl
eh=int32(*_u8(a,uint32(g)+42))
if eh==0{goto i
}
ei= *_i32(a,uint32(g)+24)
ej= *_i32(a,uint32(g)+20)
gy= *_f64(a,uint32(g)+32)
cm=base.I64_extend_i32_s(ei*60000+ej*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gy,float64(1000)),float64(0.5)))+cl)
*_i64(a,uint32(g))=cm
bp= *_i32(a,uint32(g)+28)
if bp==0{goto i
}
bq=0
*_u16(a,uint32(g)+41)=uint16(bq)
*_i32(a,uint32(g)+28)=bq
ek=bj&230|8
*_u8(a,uint32(g)+44)=uint8(ek)
*_i64(a,uint32(g))=cm-base.I64_extend_i32_s(bp*60000)
goto i
aE:bf=1
bh=2000
bi=bf
A=bf
goto aG
bo:bk=A+12
goto bp
ar: *_i32(a,uint32(b)+352)=2000
bx=1
by=b+344
goto ax
as:q=0
*_i32(a,uint32(b)+336)=q
W=0
*_i64(a,uint32(b)+328)=W
*_i64(a,uint32(b)+320)=W
*_u16(a,uint32(b)+316)=uint16(q)
*_u8(a,uint32(b)+318)=uint8(q)
bz=2
bA=q
X=W
bB=q
bC=q
goto ay
at:bv= -1
goto au
av:bw= -4716
goto aw
h:goto aD
aC:eI=1
*_u8(a,uint32(h)+40)=uint8(eI)
eJ=base.B2i32(B<3)
if B<3{goto bq
}
bI=B
br:bJ=306001
eK=base.I32_div_s(bI*bJ+bJ,int32(10000))
bK=bF-eJ
bL=100
eL=base.I32_div_u_s(bK*36525+172251900,bL)
bM=(bK+4800)&65535
eM=base.I32_div_u_s(bM,bL)
eN=base.I32_div_u_s(bM,int32(400))
cr=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bG+eK+eL-eM+eN+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(h))=cr
eO=int32(*_u8(a,uint32(h)+42))
if eO==0{goto h
}
eP= *_i32(a,uint32(h)+24)
eQ= *_i32(a,uint32(h)+20)
gz= *_f64(a,uint32(h)+32)
cs=base.I64_extend_i32_s(eP*60000+eQ*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gz,float64(1000)),float64(0.5)))+cr)
*_i64(a,uint32(h))=cs
bN= *_i32(a,uint32(h)+28)
if bN==0{goto h
}
bO=0
*_u16(a,uint32(h)+41)=uint16(bO)
*_i32(a,uint32(h)+28)=bO
eR=bH&230|8
*_u8(a,uint32(h)+44)=uint8(eR)
*_i64(a,uint32(h))=cs-base.I64_extend_i32_s(bN*60000)
goto h
az:bD=1
bF=2000
bG=bD
B=bD
goto aB
bq:bI=B+12
goto br
g:goto aq
ap:e0=1
*_u8(a,uint32(i)+40)=uint8(e0)
e1=base.B2i32(C<3)
if C<3{goto bs
}
bV=C
bt:bW=306001
e2=base.I32_div_s(bV*bW+bW,int32(10000))
bX=bS-e1
bY=100
e3=base.I32_div_u_s(bX*36525+172251900,bY)
bZ=(bX+4800)&65535
e4=base.I32_div_u_s(bZ,bY)
e5=base.I32_div_u_s(bZ,int32(400))
ct=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bT+e2+e3-e4+e5+38),float64(-1524.5)),float64(8.64e+07)))
*_i64(a,uint32(i))=ct
e6=int32(*_u8(a,uint32(i)+42))
if e6==0{goto g
}
e7= *_i32(a,uint32(i)+24)
e8= *_i32(a,uint32(i)+20)
gA= *_f64(a,uint32(i)+32)
cu=base.I64_extend_i32_s(e7*60000+e8*3600000)+(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gA,float64(1000)),float64(0.5)))+ct)
*_i64(a,uint32(i))=cu
b0= *_i32(a,uint32(i)+28)
if b0==0{goto g
}
b1=0
*_u16(a,uint32(i)+41)=uint16(b1)
*_i32(a,uint32(i)+28)=b1
e9=bU&230|8
*_u8(a,uint32(i)+44)=uint8(e9)
*_i64(a,uint32(i))=cu-base.I64_extend_i32_s(b0*60000)
goto g
am:bQ=1
bS=2000
bT=bQ
C=bQ
goto ao
bs:bV=C+12
goto bt
aj:b2=Fn22867(m,b+360,1)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if b2<=0{goto d
}
b3=b2
goto ak
n:fq= *(*int32)(unsafe.Add(a,_consts[26]))
if fq!=0{goto bu
}
bv:fy= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[fy].(func(*base.Module,int32))(m,l)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
goto c
o:fo= *_i32(a,uint32(n)+528)
if fo==0{goto n
}
Fn22852(m,n,l)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
goto c
ac:fl= *_i32(a,uint32(n)+344)
*_i32(a,uint32(l))=fl
*_i32(a,uint32(n)+344)=l
goto c
bu:fr= *(*int32)(unsafe.Add(a,_consts[28]))
fs=m.T0[fr].(func(*base.Module,int32)int32)(m,l)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
fu=28166848
fv= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=fv-fs
fw=28166884
fx= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=fx-1
goto bv
ah:b7=9091559
goto ai
ag:Fn22863(m,b+360,b8,F)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
goto f
goto f
}
func Fn23965(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var g,cD,cE,cF,b,bj,bk,cG,cH,cI,cJ,bl,cK,z,aO,cL int32
var cM,bm,W,cN,cO,cP,cQ,an,X,bn,bo,cR,cS,cT,cU,Y int32
var bp,Z,bq,br,cV,cW,cX,cY,aa,bs,ab,bt,bu,cZ,c0,c1 int32
var c2,ac,ao,e,ap,c3,c4,bv,ad,c5,c6,c7,c8,c9,ae,da int32
var j,aq,db,dc,bw,af,dd,de,df,dg,dh,c,ar,di,dj,bx int32
var ag,dk,dl,dm,dn,by,do,A,as,dp,dq,bz,ah,dr,ds,dt int32
var du,f,bA,dv,at,dw,dx,dy,bB,dz,dA,dB,dC,au,s,aP int32
var aQ,bC,bD,h,t,u,av,aw,dD,bE,dE,dF,bF,dG,dH,dI int32
var dJ,dK,dL,bG,dM,dN,bH,dO,dP,aR,L,N,B,dQ,aS,dR int32
var dS,dT,dU,bI,bJ,bK,bL,bM,l,dV,d,dW,aT,dX,aU,dY int32
var ax,C,ai,O,dZ,ay,d0,d1,az,bN,bO,d2,d3,d4,d5,d6 int32
var bP,bQ,D,E,F,d7,aj,aA,ak,aB,d8,bR,aV,bS,bT,bU int32
var bV,d9,P,Q,G,aC,aW,bW,bX,bY,bZ,aD,aX,aY,ea,b0 int32
var aZ,a0,eb,aE,ec,b1,a1,ed,a2,ee,ef,aF,R,eg,aG,eh int32
var ei,b2,b3,b4,ej,ek,el,em,en,b5,H,eo,S,aH,ep,b6 int32
var b7,b8,eq,n,o,p,q,b9,er,v,w,x,I,ca,a3,T int32
var aI,es,cb,et,eu,ev,ew,ex,r,y,k,ey,a4,ez,eA,aJ int32
var al,eB,eC,cc,eD,cd,aK,ce,cf,aL,cg,eE,ch,eF,eG,eH int32
var a5,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,ci,cj,eS,ck,eT int32
var a6,eU,aM,cl,am,eV,cm,eW,eX,eY,eZ,e0,e1,e2,e3,U int32
var e4,a7,e5,e6,cn,e7,e8,e9,fa,fb,aN,co,cp,cq,fc,cr int32
var fd,cs,fe,ct,ff,cu,fg,fh,cv,fi,cw,i,fj,cx,fk,fl int32
var fm,cy,a8,fn,V,fo,a9,fp,fq,fr,fs,ft,fu,fv,fw,fx int32
var fy,fz,fA,fB,fC,fD,fE,fF,fG,fH,fI,ba,fJ,fK,fL,fM int32
var fN,fO,fP,fQ,fR,fS int32
var cz,fT,fU,J,fV,fW,bb,fX,fY,bc,fZ,f0,bd,f1,cA,f2 int64
var K,cB,cC int64
var be,bf,bg,bh,bi float64
_,_,_,_,_,_,_,_,_,_,_,_,_=cH,cQ,c8,dg,dn,du,em,ft,fv,fD,fF,fN,fP
g=0
cz=0
cD=m.G0
cE=m.G4
if cD-cE<65536{goto J
}
cF=m.G0
b=cF-208
m.G0=b
bj=0
*_i32(a,uint32(b)+120)=bj
*_i32(a,uint32(b)+116)=bj
if l3!=5{goto K
}
cJ= *_i32(a,uint32(l0)+8)
bl=m.T0[cJ].(func(*base.Module,int32)int32)(m,l1)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
base.MemoryFill(m,b+124,int32(0),int32(68))
z= *_i32(a,uint32(l4))
aO=int32(*_u16(a,uint32(z)+16))
if aO&36!=0{goto L
}
if aO&8!=0{goto M
}
if aO&18==0{J=cz
goto c
}
cL= *_i32(a,uint32(z)+8)
if cL==0{J=cz
goto c
}
cM=m.G0
bm=16
W=cM-bm
m.G0=W
*_i64(a,uint32(W)+8)=0
cN= *_i32(a,uint32(z)+8)
cO= *_i32(a,uint32(z)+12)
cP=int32(*_u8(a,uint32(z)+18))
cQ=Fn23037(m,cN,W+8,cO,cP)
a=m.M
fU= *_i64(a,uint32(W)+8)
m.G0=W+bm
J=fU
c:an=0
X= *_i32(a,uint32(l4)+4)
if X==an{Y=an
goto m
}
bn=int32(*_u16(a,uint32(X)+16))
bo=514
if bn&bo!=bo{goto t
}
cR=int32(*_u8(a,uint32(X)+18))
if cR!=1{goto t
}
cS= *_i32(a,uint32(X)+8)
Y=cS
m:if Y!=0{goto N
}
bp=9844351
O: *_i32(a,uint32(b)+132)=bp
Z= *_i32(a,uint32(l4)+8)
if Z==0{aa=an
goto n
}
bq=int32(*_u16(a,uint32(Z)+16))
br=514
if bq&br!=br{goto u
}
cV=int32(*_u8(a,uint32(Z)+18))
if cV!=1{goto u
}
cW= *_i32(a,uint32(Z)+8)
aa=cW
n: *_i32(a,uint32(b)+128)= -1
if aa!=0{goto P
}
bs=9844351
Q: *_i32(a,uint32(b)+136)=bs
ab= *_i32(a,uint32(l4)+12)
if ab==0{ac=g
goto o
}
bt=int32(*_u16(a,uint32(ab)+16))
bu=514
if bt&bu!=bu{goto v
}
cZ=int32(*_u8(a,uint32(ab)+18))
if cZ!=1{goto v
}
c0= *_i32(a,uint32(ab)+8)
ac=c0
o:ao=base.I32_wrap_i64(J)
e= *_i32(a,uint32(l4)+16)
ap=int32(*_u16(a,uint32(e)+16))
if ap&36!=0{goto R
}
if ap&8!=0{goto S
}
if ap&18==0{c=e
goto b
}
c3= *_i32(a,uint32(e)+8)
if c3==0{c=e
goto b
}
c4=m.G0
bv=16
ad=c4-bv
m.G0=ad
*_i64(a,uint32(ad)+8)=0
c5= *_i32(a,uint32(e)+8)
c6= *_i32(a,uint32(e)+12)
c7=int32(*_u8(a,uint32(e)+18))
c8=Fn23037(m,c5,ad+8,c6,c7)
a=m.M
fW= *_i64(a,uint32(ad)+8)
m.G0=ad+bv
c9= *_i32(a,uint32(l4)+16)
ae=c9
bb=fW
w:if bb<=0{c=ae
goto b
}
da=int32(*_u16(a,uint32(ae)+16))
j=ae
aq=da
T:if aq&36!=0{goto U
}
if aq&8!=0{goto V
}
if aq&18==0{c=j
goto b
}
db= *_i32(a,uint32(j)+8)
if db==0{c=j
goto b
}
dc=m.G0
bw=16
af=dc-bw
m.G0=af
*_i64(a,uint32(af)+8)=0
dd= *_i32(a,uint32(j)+8)
de= *_i32(a,uint32(j)+12)
df=int32(*_u8(a,uint32(j)+18))
dg=Fn23037(m,dd,af+8,de,df)
a=m.M
fY= *_i64(a,uint32(af)+8)
m.G0=af+bw
bc=fY
x:if 63<bc{goto W
}
dh= *_i32(a,uint32(l4)+16)
c=dh
b:ar=int32(*_u16(a,uint32(c)+16))
if ar&36!=0{goto X
}
if ar&8!=0{goto Y
}
if ar&18==0{f=g
goto d
}
di= *_i32(a,uint32(c)+8)
if di==0{f=g
goto d
}
dj=m.G0
bx=16
ag=dj-bx
m.G0=ag
*_i64(a,uint32(ag)+8)=0
dk= *_i32(a,uint32(c)+8)
dl= *_i32(a,uint32(c)+12)
dm=int32(*_u8(a,uint32(c)+18))
dn=Fn23037(m,dk,ag+8,dl,dm)
a=m.M
f0= *_i64(a,uint32(ag)+8)
m.G0=ag+bx
bd=f0
y:if bd<=0{f=g
goto d
}
by= *_i32(a,uint32(l4)+16)
do=int32(*_u16(a,uint32(by)+16))
A=by
as=do
Z:if as&36!=0{goto aa
}
if as&8!=0{goto ab
}
cA=0
if as&18==0{K=cA
goto e
}
dp= *_i32(a,uint32(A)+8)
if dp==0{K=cA
goto e
}
dq=m.G0
bz=16
ah=dq-bz
m.G0=ah
*_i64(a,uint32(ah)+8)=0
dr= *_i32(a,uint32(A)+8)
ds= *_i32(a,uint32(A)+12)
dt=int32(*_u8(a,uint32(A)+18))
du=Fn23037(m,dr,ah+8,ds,dt)
a=m.M
f2= *_i64(a,uint32(ah)+8)
m.G0=ah+bz
K=f2
e:f=base.I32_wrap_i64(K)
d:bA=7
dv= *_i32(a,uint32(l0)+24)
at=m.T0[dv].(func(*base.Module,int32)int32)(m,l1)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx=Fn22857(m)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if dx!=0{goto ac
}
bB=Fn22859(m,base.I64_extend_i32_s(at))
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if bB==0{au=bA
s=g
aP=1
goto z
}
dA= *_i32(a,uint32(l0)+32)
dB=m.T0[dA].(func(*base.Module,int32,int32)int32)(m,l1,b+120)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
au=dB
s=bB
aP=0
z:if 0<ao{goto ad
}
aQ=0
ae:bC=0
*_i32(a,uint32(b)+112)=bC
cB=0
*_i64(a,uint32(b)+104)=cB
*_i64(a,uint32(b)+96)=cB
if bC<bl{goto af
}
a3=au
T=aQ
aI=g
ag:if a3!=0{r=a3
y=T
k=aI
goto f
}
es= *_i32(a,uint32(l0)+44)
cb=m.T0[es].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,T,b+140,b+144)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu= *_i32(a,uint32(b)+116)
if cb|eu!=0{r=cb
y=T
k=aI
goto f
}
ev= *_i32(a,uint32(l0)+48)
ew=m.T0[ev].(func(*base.Module,int32,int32,int32)int32)(m,l1,T,b+116)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
r=ew
y=T
k=aI
f:ey= *_i32(a,uint32(b)+140)
if ey==0{i=r
goto g
}
a4=0
*_i32(a,uint32(b)+192)=a4
*_i32(a,uint32(b)+92)=a4
if r==a4{goto ah
}
aJ=r
ai:if ac!=0{goto aj
}
al=9844351
ak: *_i32(a,uint32(b)+124)=k
*_i32(a,uint32(b)+128)=f+k-1
if k<=0{aK=aJ
goto A
}
if aJ!=0{aK=aJ
goto A
}
eB=Fn37997(m,al)
a=m.M
*_i32(a,uint32(b)+52)=eB
*_i32(a,uint32(b)+56)=al
eC= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b)+48)=eC
cc=Fn22877(m,8604520,b+48)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
*_i32(a,uint32(b)+188)=cc
if cc!=0{goto al
}
cd=7
am:aK=cd
A:ce= *_i32(a,uint32(b)+168)
if ce<0{am=aK
goto p
}
cf=ce
aL=aK
an:if k<=cf{am=aL
goto p
}
if aL!=0{am=aL
goto p
}
*_i64(a,uint32(b)+168)= -1
cg= *_i32(a,uint32(b)+160)
eE= *_i32(a,uint32(b)+164)
if eE<=cg{goto ao
}
ch=cg
ap:eF= *_i32(a,uint32(b)+152)
eG= *_i32(a,uint32(b)+148)
eH= *_i32(a,uint32(eG)+36)
a5=m.T0[eH].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,eF,ch,b+204,b+200,b+196)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
if a5!=0{aM=a5
goto B
}
eJ= *_i32(a,uint32(b)+200)
eK= *_i32(a,uint32(b)+156)
if eJ!=eK{goto C
}
eL= *_i32(a,uint32(b)+196)
eM= *_i32(a,uint32(b)+152)
eN= *_i32(a,uint32(b)+204)
eO= *_i32(a,uint32(b)+148)
eP= *_i32(a,uint32(eO)+28)
eQ=m.T0[eP].(func(*base.Module,int32,int32)int32)(m,eM,eN)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
ci=eL+eQ-1
cj= *_i32(a,uint32(b)+196)
eS= *_i32(a,uint32(b)+168)
if eS<0{goto aq
}
ck= *_i32(a,uint32(b)+172)
if ck<cj{aM=a5
goto B
}
if ci<=ck{goto C
}
ar: *_i32(a,uint32(b)+172)=ci
C:eT= *_i32(a,uint32(b)+160)
a6=eT+1
*_i32(a,uint32(b)+160)=a6
eU= *_i32(a,uint32(b)+164)
if a6<eU{ch=a6
goto ap
}
aM=0
B:cl= *_i32(a,uint32(b)+168)
if 0<=cl{cf=cl
aL=aM
goto an
}
am=aM
p:if am!=0{U=am
goto D
}
ao:eV= *_i32(a,uint32(l0)+88)
cm=m.T0[eV].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,y,b+192,b+92)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if cm!=0{U=cm
goto D
}
eX= *_i32(a,uint32(b)+140)
eY= *_i32(a,uint32(b)+144)
eZ= *_i32(a,uint32(b)+192)
e0= *_i32(a,uint32(b)+92)
e1= *_i32(a,uint32(l0)+92)
e2=m.T0[e1].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l1,eX,eY,eZ,e0,b+124,15691)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
U=e2
D:e4= *_i32(a,uint32(b)+184)
if e4==0{goto q
}
if U!=0{goto q
}
a7= *_i32(a,uint32(b)+136)
if a7==0{goto q
}
e5=Fn37997(m,a7)
a=m.M
*_i32(a,uint32(b)+36)=e5
*_i32(a,uint32(b)+40)=a7
e6= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b)+32)=e6
cn=Fn22877(m,8604520,b+32)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
*_i32(a,uint32(b)+188)=cn
if cn!=0{goto as
}
i=7
g:if i==0{goto at
}
*_i32(a,uint32(l2)+20)=i
fl= *_i32(a,uint32(l2))
fm=int32(*_u8(a,uint32(fl)+16))
if fm&1==0{goto E
}
switch i-100{case 0:goto au
case 1:goto av
default:}
if i==516{V=9269090
goto j
}
cy=8646069
a8=i&255
if 28<uint32(a8){V=cy
goto j
}
if int32(1)<<(uint(a8)%32)&21037060!=0{V=cy
goto j
}
fn= *_i32(a,uint32(a8<<2)+uint32(_consts[31]))
V=fn
j:Fn22991(m,l2,V,-1,1,0)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
E:a9= *_i32(a,uint32(b)+188)
if a9!=0{goto aw
}
ax:if aP==0{goto ay
}
az:ba= *_i32(a,uint32(b)+108)
if ba==0{goto F
}
fJ= *(*int32)(unsafe.Add(a,_consts[26]))
if fJ!=0{goto aA
}
aB:fR= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[fR].(func(*base.Module,int32))(m,ba)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
F:m.G0=b+208
return
J:base.Wasm_trap_unreachable()
for{}
K:bk=1
*_i32(a,uint32(l2)+20)=bk
cG= *_i32(a,uint32(l2))
cH=Fn22917(m,cG,9552189,-1,bk,-1)
a=m.M
cI=m.ExcPending
if cI==0{goto F
}
a:return
L:fT= *_i64(a,uint32(z))
J=fT
goto c
M:be= *_f64(a,uint32(z))
if base.F64_lt(be,float64(-9.223372036854775e+18))!=0{goto aC
}
if base.F64_gt(be,float64(9.223372036854775e+18))!=0{goto aD
}
J=base.I64_trunc_sat_f64_s(be)
goto c
aC:J=int64(-9223372036854775807-1)
goto c
aD:J=9223372036854775807
goto c
t:if bn&1!=0{Y=0
goto m
}
cT=Fn22866(m,X,1)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
Y=cT
goto m
N:bp=Y
goto O
u:if bq&1!=0{aa=an
goto n
}
cX=Fn22866(m,Z,1)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
aa=cX
goto n
P:bs=aa
goto Q
v:if bt&1!=0{ac=g
goto o
}
c1=Fn22866(m,ab,1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
ac=c1
goto o
R:fV= *_i64(a,uint32(e))
ae=e
bb=fV
goto w
S:bf= *_f64(a,uint32(e))
if base.F64_lt(bf,float64(-9.223372036854775e+18))!=0{c=e
goto b
}
if base.F64_gt(bf,float64(9.223372036854775e+18))!=0{j=e
aq=ap
goto T
}
ae=e
bb=base.I64_trunc_sat_f64_s(bf)
goto w
U:fX= *_i64(a,uint32(j))
bc=fX
goto x
V:bg= *_f64(a,uint32(j))
if base.F64_lt(bg,float64(-9.223372036854775e+18))!=0{c=j
goto b
}
if base.F64_gt(bg,float64(9.223372036854775e+18))==0{bc=base.I64_trunc_sat_f64_s(bg)
goto x
}
f=64
goto d
W:f=64
goto d
X:fZ= *_i64(a,uint32(c))
bd=fZ
goto y
Y:bh= *_f64(a,uint32(c))
if base.F64_lt(bh,float64(-9.223372036854775e+18))!=0{f=g
goto d
}
if base.F64_gt(bh,float64(9.223372036854775e+18))!=0{A=c
as=ar
goto Z
}
bd=base.I64_trunc_sat_f64_s(bh)
goto y
aa:f1= *_i64(a,uint32(A))
K=f1
goto e
ab:bi= *_f64(a,uint32(A))
if base.F64_lt(bi,float64(-9.223372036854775e+18))!=0{goto aE
}
if base.F64_gt(bi,float64(9.223372036854775e+18))!=0{goto aF
}
K=base.I64_trunc_sat_f64_s(bi)
goto e
aE:K=int64(-9223372036854775807-1)
goto e
aF:K=9223372036854775807
goto e
ac:au=bA
s=g
aP=1
goto z
ad:aQ=ao
goto ae
af:bD=au
h=0
t=aQ
u=g
av=g
aG:if base.B2i32(h!=ao)&base.B2i32(0<=ao)!=0{v=bD
w=t
x=u
I=av
goto h
}
aw=0
*_i32(a,uint32(b)+92)=aw
*_i32(a,uint32(b)+88)=aw
*_i32(a,uint32(b)+104)=aw
*_i32(a,uint32(b)+96)=aw
dD= *_i32(a,uint32(l0)+44)
bE=m.T0[dD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,h,b+112,b+84)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if bE!=0{r=bE
y=t
k=u
goto f
}
dF= *_i32(a,uint32(l0)+88)
bF=m.T0[dF].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,h,b+92,b+88)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if bF!=0{r=bF
y=t
k=u
goto f
}
dH= *_i32(a,uint32(b)+112)
dI= *_i32(a,uint32(b)+84)
dJ= *_i32(a,uint32(b)+92)
dK= *_i32(a,uint32(b)+88)
dL= *_i32(a,uint32(l0)+92)
bG=m.T0[dL].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l1,dH,dI,dJ,dK,b+96,15690)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if bG!=0{r=bG
y=t
k=u
goto f
}
dN= *_i32(a,uint32(l0)+48)
bH=m.T0[dN].(func(*base.Module,int32,int32,int32)int32)(m,l1,h,b+80)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if bH!=0{r=bH
y=t
k=u
goto f
}
dP= *_i32(a,uint32(b)+120)
if dP<=0{goto aH
}
aR=0
L=t
N=u
B=av
aI:dQ= *_i32(a,uint32(l0)+36)
aS=m.T0[dQ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,aR,b+76,b+72,b+68)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS= *_i32(a,uint32(b)+72)
if dS!=h{n=aS
o=L
p=N
q=B
goto i
}
dT= *_i32(a,uint32(b)+68)
dU= *_i32(a,uint32(b)+80)
if dU<dT{goto aJ
}
if aS!=0{v=aS
w=L
x=N
I=B
goto h
}
bI=0
bJ=base.B2i32(at==bI)
if bJ==bI{goto aK
}
aL:bK= *_i32(a,uint32(b)+80)
bL= *_i32(a,uint32(b)+68)
bM=b- -64
l=0
dV=m.G0
d=dV-16
m.G0=d
*_i32(a,uint32(d)+12)=l
*_i32(a,uint32(d)+8)=l
*_i32(a,uint32(d)+4)=l
cC=base.I64_extend_i32_s(f)
dW= *_i32(a,uint32(l0)+32)
aT=m.T0[dW].(func(*base.Module,int32,int32)int32)(m,l1,d)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
aU= -1
dY= *_i32(a,uint32(d))
if dY<=0{aj=aU
aA=l
ak=aT
aB=l
goto r
}
if aT!=0{aj=aU
aA=l
ak=aT
aB=l
goto r
}
ax=1
C=aU
ai=l
O=l
aM:dZ= *_i32(a,uint32(l0)+36)
ay=m.T0[dZ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,ax-1,d+12,d+8,d+4)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if ay!=0{D=C
E=ai
F=O
goto k
}
d1= *_i32(a,uint32(d)+8)
if d1!=h{D=C
E=ai
F=O
goto k
}
az= *_i32(a,uint32(d)+4)
if az<bL{D=C
E=ai
F=O
goto k
}
if cC+base.I64_extend_i32_s(bL)<=base.I64_extend_i32_s(az){D=C
E=ai
F=O
goto k
}
bN= *_i32(a,uint32(d)+12)
bO=s+bN
d2=int32(*_u8(a,uint32(bO)))
d3=1
*_u8(a,uint32(bO))=uint8(d3)
d4= *_i32(a,uint32(l0)+28)
d5=m.T0[d4].(func(*base.Module,int32,int32)int32)(m,l1,bN)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if C<0{goto aN
}
bP=C
aO:if d2!=0{goto aP
}
bQ=1000
aQ:D=bP
E=d5+az
F=bQ+O
k:d7= *_i32(a,uint32(d))
if d7<=ax{aj=D
aA=E
ak=ay
aB=F
goto r
}
if ay==0{ax=ax+1
C=D
ai=E
O=F
goto aM
}
aj=D
aA=E
ak=ay
aB=F
r: *_i32(a,uint32(b+60))=aB
if bM!=0{goto aR
}
aS:m.G0=d+16
if ak!=0{v=ak
w=L
x=N
I=B
goto h
}
bU= *_i32(a,uint32(b)+80)
bV= *_i32(a,uint32(b)+60)
if B<bV{goto aT
}
P=L
Q=N
G=B
aU:aC=0
aW= *_i32(a,uint32(b)+104)
if aW==aC{n=aC
o=P
p=Q
q=G
goto i
}
if bU<=f{n=aC
o=P
p=Q
q=G
goto i
}
bW= *_i32(a,uint32(b)+68)
bX= *_i32(a,uint32(b)+108)
bY=1
if aW<=bY{goto aV
}
bZ=aW
aW:aD=bZ-1
if aD==0{aZ=aD
goto G
}
aX=bX+4
aY=0
aX:ea= *_i32(a,uint32(aX))
if ea<=bW{goto aY
}
aZ=aY
G:a0=aZ<<2
eb= *_i32(a,uint32(bX+a0))
if bW<=eb{n=aC
o=P
p=Q
q=G
goto i
}
aE=0
if bJ==aE{goto aZ
}
a0:ec= *_i32(a,uint32(b)+108)
b1= *_i32(a,uint32(ec+a0))
a1=0
*_i32(a,uint32(b)+204)=a1
*_i32(a,uint32(b)+200)=a1
*_i32(a,uint32(b)+196)=a1
ed= *_i32(a,uint32(l0)+32)
a2=m.T0[ed].(func(*base.Module,int32,int32)int32)(m,l1,b+192)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
ef= *_i32(a,uint32(b)+192)
if ef<=0{S=a2
aH=aE
goto s
}
if a2!=0{S=a2
aH=aE
goto s
}
aF=1
R=aE
a1:eg= *_i32(a,uint32(l0)+36)
aG=m.T0[eg].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,aF-1,b+204,b+200,b+196)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if aG!=0{H=R
goto l
}
ei= *_i32(a,uint32(b)+200)
if ei!=h{H=R
goto l
}
b2= *_i32(a,uint32(b)+196)
if b2<b1{H=R
goto l
}
if base.I64_extend_i32_s(b1)+base.I64_extend_i32_s(f)<=base.I64_extend_i32_s(b2){H=R
goto l
}
b3= *_i32(a,uint32(b)+204)
b4=s+b3
ej=int32(*_u8(a,uint32(b4)))
ek=1
*_u8(a,uint32(b4))=uint8(ek)
el= *_i32(a,uint32(l0)+28)
em=m.T0[el].(func(*base.Module,int32,int32)int32)(m,l1,b3)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if ej!=0{goto a2
}
b5=1000
a3:H=b5+R
l:if aG!=0{S=aG
aH=H
goto s
}
eo= *_i32(a,uint32(b)+192)
if aF<eo{aF=aF+1
R=H
goto a1
}
S=aG
aH=H
s:if S!=0{n=S
o=P
p=Q
q=G
goto i
}
ep= *_i32(a,uint32(b)+108)
b6= *_i32(a,uint32(ep+a0))
if b6!=0{goto a4
}
b7=120
a5:b8=b7+aH
if b8<=G{n=S
o=P
p=Q
q=G
goto i
}
eq= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+116)=eq
n=0
o=h
p=b6
q=b8
i:if n!=0{v=n
w=o
x=p
I=q
goto h
}
b9=aR+1
er= *_i32(a,uint32(b)+120)
if b9<er{aR=b9
L=o
N=p
B=q
goto aI
}
v=n
w=o
x=p
I=q
h:ca=h+1
if ca!=bl{bD=v
h=ca
t=w
u=x
av=I
goto aG
}
a3=v
T=w
aI=x
goto ag
aH:v=0
w=t
x=u
I=av
goto h
aJ:v=267
w=L
x=N
I=B
goto h
aK:base.MemoryFill(m,s,int32(0),at)
goto aL
aN:bP=az
goto aO
aP:bQ=1
goto aQ
aR:d8=base.I32_div_s(aj+f-aA,int32(-2))
bR=d8+aj
if base.I64_extend_i32_s(bK)<base.I64_extend_i32_s(bR)+cC{goto a6
}
aV=bR
a7:bS=0
if bS<aV{goto a8
}
bT=bS
a9: *_i32(a,uint32(bM))=bT
goto aS
a6:aV=bK-f
goto a7
a8:bT=aV
goto a9
aT: *_i32(a,uint32(b)+116)=bU
d9= *_i32(a,uint32(b)+64)
P=h
Q=d9
G=bV
goto aU
aV:bZ=bY
goto aW
aY:b0=aY+1
if b0!=aD{aX=aX+4
aY=b0
goto aX
}
aZ=aD
goto G
aZ:base.MemoryFill(m,s,int32(0),at)
goto a0
a2:b5=1
goto a3
a4:b7=100
goto a5
ah:ez=Fn24181(m,l0,l1,y,b+148)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
aJ=ez
goto ai
aj:al=ac
goto ak
al:cd=0
goto am
aq: *_i32(a,uint32(b)+168)=cj
goto ar
H:fg=Fn37997(m,al)
a=m.M
*_i32(a,uint32(b)+4)=fg
*_i32(a,uint32(b)+8)=al
fh= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b))=fh
cv=Fn22877(m,8604520,b)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
*_i32(a,uint32(b)+188)=cv
if cv!=0{goto ba
}
cw=7
bb:i=cw
goto g
I:if aN!=0{i=aN
goto g
}
co= *_i32(a,uint32(b)+140)
if co==0{i=aN
goto g
}
cp= *_i32(a,uint32(b)+180)
cq=co+cp
fc= *_i32(a,uint32(b)+144)
cr=fc-cp
if cr<0{goto bc
}
cs=cr
bd:fe= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b)+16)=fe
*_i32(a,uint32(b)+20)=cs
*_i32(a,uint32(b)+24)=cq
ct=Fn22877(m,8604520,b+16)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
*_i32(a,uint32(b)+188)=ct
if ct!=0{goto be
}
cu=7
bf:i=cu
goto g
as:fa= *_i32(a,uint32(b)+128)
fb= *_i32(a,uint32(b)+116)
if fa<fb-1{goto H
}
aN=0
goto I
q:e8= *_i32(a,uint32(b)+128)
e9= *_i32(a,uint32(b)+116)
if e9-1<=e8{aN=U
goto I
}
if U!=0{i=U
goto g
}
goto H
bc:fd=Fn37997(m,cq)
a=m.M
cs=fd
goto bd
be:cu=0
goto bf
ba:cw=0
goto bb
at:fj= *_i32(a,uint32(b)+188)
cx= -1
Fn22991(m,l2,fj,cx,1,cx)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
goto E
av:V=8953956
goto j
au:V=8953370
goto j
aw:fp= *(*int32)(unsafe.Add(a,_consts[26]))
if fp!=0{goto bg
}
bh:fx= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[fx].(func(*base.Module,int32))(m,a9)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
goto ax
bg:fq= *(*int32)(unsafe.Add(a,_consts[28]))
fr=m.T0[fq].(func(*base.Module,int32)int32)(m,a9)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
ft=28166848
fu= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=fu-fr
fv=28166884
fw= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=fw-1
goto bh
ay:fz= *(*int32)(unsafe.Add(a,_consts[26]))
if fz!=0{goto bi
}
bj:fH= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[fH].(func(*base.Module,int32))(m,s)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
goto az
bi:fA= *(*int32)(unsafe.Add(a,_consts[28]))
fB=m.T0[fA].(func(*base.Module,int32)int32)(m,s)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
fD=28166848
fE= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=fE-fB
fF=28166884
fG= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=fG-1
goto bj
aA:fK= *(*int32)(unsafe.Add(a,_consts[28]))
fL=m.T0[fK].(func(*base.Module,int32)int32)(m,ba)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
fN=28166848
fO= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=fO-fL
fP=28166884
fQ= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=fQ-1
goto aB
}
func Fn24014(m*base.Module,l0 int32){a:=m.M
var am,fL,fM,fN,f,cL,fO,fP,aP,w,fQ,O,cM,cN,cO,br int32
var cP,cQ,bs,fR,fS,fT,fU,fV,fW,fX,fY,fZ,f0,f1,bt,cR int32
var f2,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc,gd,aa,ge,cS,cT int32
var bu,cU,aQ,cV,cW,aR,cX,gf,bv,cY,gg,gh,bw,cZ,gi,bx int32
var c0,gj,by,c1,gk,c2,bz,c3,c4,c5,bA,c6,bB,ab,bC,c7 int32
var gl,gm,gn,gp,c8,c9,gq,da,r,d,b,ac,aS,s,an,bD int32
var bE,db,gr,ad,ao,W,gs,gt,dc,dd,gu,gv,gw,ap,P,de int32
var bF,df,gx,gy,dg,gz,dh,gA,gB,di,aq,dj,dk,ar,y,gC int32
var as,gD,gE,gF,dl,dm,gG,gH,gI,aT,bG,l,ae,D,bH,dn int32
var do,dp,bI,dq,at,dr,aU,ds,bJ,dt,du,bK,aV,dv,dw,dx int32
var dy,dz,dA,gJ,dB,E,n,gK,gL,gM,aW,gN,dC,gO,gP,gQ int32
var gR,gS,g,z,gT,gU,dD,gV,dE,aX,dF,gW,i,dG,gX,gY int32
var gZ,au,av,bL,aY,g0,bM,bN,g1,g2,dH,dI,af,bO,aZ,dJ int32
var g3,dK,dL,g4,g5,g6,dM,a0,dN,dO,bP,bQ,dP,g7,bR,dQ int32
var bS,Q,g8,g9,ha,hb,hc,hd,he,hf,dR,bT,hg,hh,dS,hi int32
var j,dT,hj,hk,hl,aw,ax,bU,a1,hm,bV,bW,hn,ho,dU,dV int32
var ag,bX,a2,dW,hp,dX,dY,hq,hr,hs,dZ,a3,d0,d1,bY,bZ int32
var d2,ht,b0,d3,b1,R,hu,hv,hw,hx,hy,hz,hA,hB,d4,b2 int32
var hC,hD,a4,hE,d5,hF,d6,b3,b4,hG,hH,d7,d8,t,d9,b5 int32
var ea,eb,ec,F,b6,ed,ee,ef,b7,eg,ay,eh,a5,ei,b8,ej int32
var ek,b9,a6,el,em,en,eo,ep,eq,hI,er,G,hJ,A,ah,ca int32
var a7,es,cb,hK,et,hL,hM,hN,cc,hO,eu,ev,k,hP,hQ,hR int32
var az,aA,cd,a8,hS,ce,cf,hT,hU,ew,ex,ai,cg,a9,ey,hV int32
var ez,eA,hW,hX,hY,eB,ba,eC,eD,ch,ci,eE,hZ,cj,eF,ck int32
var S,h0,h1,h2,h3,h4,h5,h6,h7,eG,cl,eH,h8,bb,aB,T int32
var eI,h9,ia,eJ,aC,ib,eK,cm,eL,cn,o,ic,id,ie,H,co int32
var eM,eN,eO,cp,eP,aD,eQ,bc,eR,cq,eS,eT,cr,bd,eU,eV int32
var eW,eX,eY,eZ,ig,e0,I,aj,be,u,ih,ii,ij,J,cs,e1 int32
var e2,e3,ct,e4,aE,e5,bf,e6,cu,e7,e8,cv,bg,e9,fa,fb int32
var fc,fd,fe,ik,ff,K,bh,fg,ak,il,fh,fi,im,bi,aF,in int32
var io,cw,aG,aH,bj,cx,aI,ip,cy,x,p,L,X,B,iq,bk int32
var ir,is,it,h,iu,iv,iw,ix,iy,fj,bl,iz,iA,Y,iB,fk int32
var fl,al,iC,iD,c,v,C,aJ,cz,iE,fm,iF,iG,iH,fn,iI int32
var iJ,iK,iL,cA,U,iM,iN,iO,iP,bm,cB,cC,iQ,iR,aK,iS int32
var iT,iU,bn,iV,V,fo,fp,fq,cD,fr,fs,cE,iW,iX,iY,iZ int32
var i0,i1,i2,i3,i4,i5,i6,cF,ft,i7,i8,i9,ja,jb,jc,jd int32
var je,jf,jg,fu,aL,cG,fv,cH,jh,fw,bo,fx,ji,jj,jk,jl int32
var jm,jn,jo,jp,jq,jr,js,bp,fy,fz,fA,jt,fB,ju,jv,aM int32
var fC,fD,aN,jw,e,cI,fE,q,cJ,fF,aO,N,cK,fG,bq,Z int64
var fH,jx,jy,jz,fI,fJ,fK,jA,jB int64
_,_,_,_,_,_,_,_,_,_,_,_=fV,fX,f6,f8,gy,iI,i0,i2,jb,jd,jm,jo
am=0
fL=m.G0
fM=m.G4
if fL-fM<65536{goto I
}
fN=m.G0
f=fN-288
m.G0=f
cL= *_i32(a,uint32(l0)+48)
if cL!=0{goto J
}
fO= *_i32(a,uint32(l0)+16)
if fO==0{goto K
}
L:aP= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(f)+8)=0
w=Fn24015(m,l0)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
*_i32(a,uint32(f)+12)=w
O= *_i32(a,uint32(l0)+104)
if O!=0{goto M
}
N:gc= *_i32(a,uint32(aP)+8)
if gc==0{c=l0
v=f
C=w
aJ=am
goto h
}
gd= *_i32(a,uint32(l0)+44)
if gd!=0{c=l0
v=f
C=w
aJ=am
goto h
}
aa=l0+44
ge= *_i32(a,uint32(w)+24)
if 2000<=ge{goto O
}
cS=0
base.MemoryFill(m,f+16,cS,int32(252))
cT= *_i32(a,uint32(w)+28)
if cS<cT{goto P
}
Q:bz=f+16
c3= -32
R:c4=c3+32
c5= *_i32(a,uint32(bz))
if c5== -1{bz=bz+4
c3=c4
goto R
}
bA=0
c6=c4
S:bB=1
ab=c6+bB
if int32(uint32(c5)>>(uint(bA)%32))&bB!=0{bA=bA+bB
c6=ab
goto S
}
bC= *_i32(a,uint32(l0))
c7= *_i32(a,uint32(bC)+148)
gl= *_i32(a,uint32(bC)+68)
gm= *_i32(a,uint32(bC)+120)
Fn24125(m,l0,f+16,ab)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
gp= *_i32(a,uint32(l0)+44)
if gp!=0{x=l0
p=f
L=w
X=ab
B=aa
goto g
}
c8=0
c9=Fn24116(m,aP,c8,c8)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
*_i32(a,uint32(aa))=c9
if c9!=0{x=l0
p=f
L=w
X=ab
B=aa
goto g
}
da= *_i32(a,uint32(aP)+16)
if da==0{x=l0
p=f
L=w
X=ab
B=aa
goto g
}
r=l0
d=da
b=f
ac=w
aS=ab
s=aa
an=gm
bD=aP
bE=c7
db=gl
gr=base.B2i32(c7==0)
T:ad= *_i32(a,uint32(d)+20)
ao= *_i32(a,uint32(d)+12)
if ao==0{goto U
}
W= *_i32(a,uint32(d)+16)
gs= *_i32(a,uint32(bD))
if gs==1{goto V
}
gw=int32(*_u8(a,uint32(d)+24))
ap=W+(ao^ -1)
P=gw+ap<<1
if P<=127{goto W
}
if 16384<=uint32(P){goto X
}
if ap!=0{goto Y
}
Z:gz= *_i32(a,uint32(d)+12)
dh=d+gz
gA=P&127
*_u8(a,uint32(dh)+1)=uint8(gA)
gB=int32(uint32(P)>>7)|128
*_u8(a,uint32(dh))=uint8(gB)
di=2
aa:aq=W+di-1
i:dj=0
*_u16(a,uint32(d)+24)=uint16(dj)
*_i32(a,uint32(d)+12)=dj
*_i32(a,uint32(d)+16)=aq
U:dk=40
ar=d+dk
y=ad+ar
gC= *_i32(a,uint32(d)+16)
as=gC-ad-dk
if bE!=0{goto ab
}
Fn24126(m,r,b+16,ad,ar)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
gF= *_i32(a,uint32(r)+44)
if gF!=0{x=r
p=b
L=ac
X=aS
B=s
goto g
}
dl= *_i32(a,uint32(b)+32)
dm=dl+as
gG= *_i32(a,uint32(b)+44)
if an<=dm+gG{aT=0
goto u
}
if as!=0{goto ac
}
ad: *_i32(a,uint32(b)+32)=dm
gI= *_i32(a,uint32(s))
aI=gI
j:if aI!=0{x=r
p=b
L=ac
X=aS
B=s
goto g
}
ip= *_i32(a,uint32(bD)+16)
cy= *_i32(a,uint32(ip)+4)
*_i32(a,uint32(bD)+16)=cy
if cy!=0{d=cy
goto T
}
x=r
p=b
L=ac
X=aS
B=s
g:Fn24130(m,x,p+16,p+8)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
bk= *_i32(a,uint32(p)+8)
if bk<=0{c=x
v=p
C=L
aJ=bk
goto h
}
ir= *_i32(a,uint32(L)+28)
if ir==0{goto ae
}
h=L
af:iu= *_i32(a,uint32(B))
if iu!=0{goto n
}
iv= *_i32(a,uint32(h)+40)
iw= *_i32(a,uint32(h)+36)
ix=Fn22857(m)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
if ix==0{goto ag
}
ah: *_i32(a,uint32(B))=7
n:Fn24132(m,x,0,h)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
c=x
v=p
C=h
aJ=bk
h:cz= *_i32(a,uint32(c))
iE= *_i32(a,uint32(c)+44)
if iE!=0{cA=cz
U=C
goto v
}
fm= *_i32(a,uint32(cz)+124)
if fm<=0{cA=cz
U=C
goto v
}
if C==0{goto ai
}
fI= *_i64(a,uint32(C)+8)
iG= *_i32(a,uint32(c)+36)
fJ=fI+base.I64_extend_i32_s(iG+aJ)
*_i64(a,uint32(C)+8)=fJ
iH= *_i32(a,uint32(C)+28)
fn= *_i32(a,uint32(c)+8)
fK=base.I64_extend_i32_s(fn)
jA=base.I64_div_u_s(fJ,fK)
jB=base.I64_div_u_s(fI,fK)
iI=Fn24017(m,c,v+12,iH*(fn*base.I32_wrap_i64(jA-jB)),fm)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
iK= *_i32(a,uint32(c))
iL= *_i32(a,uint32(v)+12)
cA=iK
U=iL
v:iM= *_i32(a,uint32(cA)+128)
*_i32(a,uint32(v)+16)=U
if U==0{goto aj
}
iO= *_i32(a,uint32(U)+28)
if iO<=0{bn=U
goto o
}
iP= *_i32(a,uint32(c)+44)
if iP!=0{bn=U
goto o
}
bm=1
cB=36
cC=U
ak:iQ= *_i32(a,uint32(cB+cC))
if iQ<iM{bn=cC
goto o
}
Fn24019(m,c,v+16,bm-1,0)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
aK= *_i32(a,uint32(v)+16)
Fn24132(m,c,bm,aK)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
iT= *_i32(a,uint32(c)+44)
if iT==0{bm=bm+1
cB=cB+12
cC=aK
goto ak
}
Fn24018(m,c,aK)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
if aK!=0{V=aK
goto w
}
k:fu= *_i32(a,uint32(c)+44)
if fu==0{goto al
}
ju= *_i32(a,uint32(c)+16)
if ju==0{goto am
}
x: *_i32(a,uint32(c)+48)=fu
aM=v
l:m.G0=aM+288
return
I:base.Wasm_trap_unreachable()
for{}
J: *_i32(a,uint32(l0)+44)=cL
aM=f
goto l
K:fP= *_i32(a,uint32(l0)+36)
if fP==0{aM=f
goto l
}
goto L
a:return
M:cM= *_i32(a,uint32(O))
cN=1
*_i32(a,uint32(O))=cM-cN
if cM<=cN{goto an
}
ao: *_i32(a,uint32(l0)+104)=0
goto N
an:cO= *_i32(a,uint32(O)+28)
if 0<cO{goto ap
}
aq:f2= *(*int32)(unsafe.Add(a,_consts[26]))
if f2!=0{goto ar
}
as:ga= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[ga].(func(*base.Module,int32))(m,O)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
goto ao
ap:br=O+40
cP=am
cQ=cO
at:bs= *_i32(a,uint32(br))
if bs!=0{goto au
}
bt=cQ
av:cR=cP+1
if cR<bt{br=br+12
cP=cR
cQ=bt
goto at
}
goto aq
au:fR= *(*int32)(unsafe.Add(a,_consts[26]))
if fR!=0{goto aw
}
ax:fZ= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[fZ].(func(*base.Module,int32))(m,bs)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
f1= *_i32(a,uint32(O)+28)
bt=f1
goto av
aw:fS= *(*int32)(unsafe.Add(a,_consts[28]))
fT=m.T0[fS].(func(*base.Module,int32)int32)(m,bs)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
fV=28166848
fW= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=fW-fT
fX=28166884
fY= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=fY-1
goto ax
ar:f3= *(*int32)(unsafe.Add(a,_consts[28]))
f4=m.T0[f3].(func(*base.Module,int32)int32)(m,O)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
f6=28166848
f7= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=f7-f4
f8=28166884
f9= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=f9-1
goto as
O: *_i32(a,uint32(aa))=13
c=l0
v=f
C=w
aJ=am
goto h
P:bu=am
ay:cU=w+32+bu*12
aQ= *_i32(a,uint32(cU)+4)
if aQ<=0{goto p
}
cV= *_i32(a,uint32(cU)+8)
cW=0
if aQ!=1{goto az
}
c0=cW
aA:gj= *_i32(a,uint32(cV+c0*56))
by=gj-1
if 1999<uint32(by){goto p
}
c1=f+16+int32(uint32(by)>>3)&536870908
gk= *_i32(a,uint32(c1))
*_i32(a,uint32(c1))=int32(int64(gk)|int64(int32(1)<<(uint(by)%32)))
p:c2=bu+1
if c2!=cT{bu=c2
goto ay
}
goto Q
az:aR=cV
cX=cW
aB:gf= *_i32(a,uint32(aR))
bv=gf-1
if uint32(bv)<=1999{goto aC
}
aD:gh= *_i32(a,uint32(aR+56))
bw=gh-1
if uint32(bw)<=1999{goto aE
}
aF:bx=cX+2
if aQ&2147483646!=bx{aR=aR+112
cX=bx
goto aB
}
if aQ&1==0{goto p
}
c0=bx
goto aA
aC:cY=f+16+int32(uint32(bv)>>3)&536870908
gg= *_i32(a,uint32(cY))
*_i32(a,uint32(cY))=int32(int64(gg)|int64(int32(1)<<(uint(bv)%32)))
goto aD
aE:cZ=f+16+int32(uint32(bw)>>3)&536870908
gi= *_i32(a,uint32(cZ))
*_i32(a,uint32(cZ))=int32(int64(gi)|int64(int32(1)<<(uint(bw)%32)))
goto aF
V:gt=int32(*_u8(a,uint32(d)+24))
if gt==0{aq=W
goto i
}
dc=0
*_u8(a,uint32(W+d))=uint8(dc)
dd=W+1
gu=int32(*_u8(a,uint32(d)+25))
if gu!=dc{gv=0
*_u8(a,uint32(dd+d))=uint8(gv)
aq=W+2
goto i
}
aq=dd
goto i
W: *_u8(a,uint32(ao+d))=uint8(P)
aq=W
goto i
X:if uint32(P)<268435456{goto aG
}
de=5
aH:if uint32(P)<2097152{goto aI
}
bF=de
aJ:if ap!=0{goto aK
}
aL:gx= *_i32(a,uint32(d)+12)
gy=Fn23282(m,d+gx,base.I64_extend_i32_u(P))
a=m.M
di=bF
goto aa
aG:de=4
goto aH
aI:bF=3
goto aJ
aK:df=ao+d
base.MemoryCopy(m,df+bF,df+1,ap)
goto aL
Y:dg=ao+d
base.MemoryCopy(m,dg+2,dg+1,ap)
goto Z
u:if aT!=0{aI=aT
goto j
}
if as<=0{aI=aT
goto j
}
fC=0
bG=0
fD=fC
aN=fC
l=as
ae=gr
aM:D=bG+y
bH=int32(*_i8(a,uint32(D)))
if 0<=bH{goto aN
}
dn=255
do=bH&dn
dp=int32(*_i8(a,uint32(D)+1))
bI=dp&dn
if 0<=dp{goto aO
}
dq=int32(*_i8(a,uint32(D)+2))
at=(dq&127|do<<14)&2080895
if 0<=dq{goto aP
}
dr=int32(*_i8(a,uint32(D)+3))
aU=(bI<<14|dr&127)&2080895
if 0<=dr{goto aQ
}
ds=int32(*_u8(a,uint32(D)+4))
bJ=ds|at<<14
dt=base.I32_extend8_s(ds)
if 0<=dt{goto aR
}
du=int32(*_i8(a,uint32(D)+5))
bK=du&255|aU<<14
aV=aU|at<<7
if 0<=du{goto aS
}
dv=int32(*_i8(a,uint32(D)+6))
dw=dv&255|bJ<<14
if 0<=dv{goto aT
}
dy=int32(*_i8(a,uint32(D)+7))
dz=dy&255|bK<<14
dA=dw&2080895
if 0<=dy{goto aU
}
gJ=int32(*_u8(a,uint32(D)+8))
dB=15
*_i64(a,uint32(b))=base.I64_extend_i32_u(dz<<8&532709120|(gJ|dA<<(uint(dB)%32)))|base.I64_extend_i32_u(int32(uint32(dt)>>3)&dB|aV<<4)<<32
E=9
b:n=E+bG
jw= *_i64(a,uint32(b))
e=jw+fD
if bE==0{g=n
z=l
goto c
}
if db==1{goto aV
}
dC=n+y
gO=int32(*_u8(a,uint32(dC)))
if gO&1==0{g=n
z=l
goto c
}
gP=Fn24127(m,r,ac,ar,ad,e)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
if gP!=0{g=n
z=l
goto c
}
gR= *_i32(a,uint32(s))
if gR==0{goto aW
}
aX:aG=n+1
bq=aN
aH=l
bj=ae
q:cx= *_i32(a,uint32(s))
if cx!=0{aI=cx
goto j
}
if aG<aH{bG=aG
fD=e
aN=bq
l=aH
ae=bj
goto aM
}
aI=cx
goto j
ab:gD= *_i32(a,uint32(s))
aT=gD
goto u
ac:gH= *_i32(a,uint32(b)+28)
base.MemoryCopy(m,gH+dl,y,as)
goto ad
aN: *_i64(a,uint32(b))=base.I64_extend_i32_u(bH)&255
E=1
goto b
aO: *_i64(a,uint32(b))=base.I64_extend_i32_u(do<<7&16256|bI)
E=2
goto b
aP: *_i64(a,uint32(b))=base.I64_extend_i32_u(at|bI<<7&16256)
E=3
goto b
aQ: *_i64(a,uint32(b))=base.I64_extend_i32_u(aU|at<<7)
E=4
goto b
aR: *_i64(a,uint32(b))=base.I64_extend_i32_u(bJ|aU<<7)|base.I64_extend_i32_u(int32(uint32(at)>>18))<<32
E=5
goto b
aS: *_i64(a,uint32(b))=base.I64_extend_i32_u(bK|bJ<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aV)>>18))<<32
E=6
goto b
aT:dx=7
*_i64(a,uint32(b))=base.I64_extend_i32_u(dw&-266354561|bK<<(uint(dx)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aV)>>11))<<32
E=dx
goto b
aU: *_i64(a,uint32(b))=base.I64_extend_i32_u(dz&-266354561|dA<<7)|base.I64_extend_i32_u(int32(uint32(aV)>>4))<<32
E=8
goto b
c:gT= *_i32(a,uint32(s))
if gT|ae==0{goto aY
}
dD=ae
aZ:gV=int32(*_u8(a,uint32(b)+73))
if gV!=0{goto a0
}
dS= *_i32(a,uint32(b)+32)
hi= *_i32(a,uint32(b)+28)
j=dS+hi
q=e-aN
if uint64(q)<=127{goto a1
}
if uint64(q)<=16383{goto a2
}
if uint64(q)<=72057594037927935{goto a3
}
*_u8(a,uint32(j)+8)=uint8(q)
b1=base.I32_wrap_i64(q)
R=128
hu=int32(uint32(b1)>>8)|R
*_u8(a,uint32(j)+7)=uint8(hu)
hv=int32(uint32(b1)>>15)|R
*_u8(a,uint32(j)+6)=uint8(hv)
hw=int32(uint32(b1)>>22)|R
*_u8(a,uint32(j)+5)=uint8(hw)
hx=base.I32_wrap_i64(int64(uint64(q)>>29))|R
*_u8(a,uint32(j)+4)=uint8(hx)
hy=base.I32_wrap_i64(int64(uint64(q)>>36))|R
*_u8(a,uint32(j)+3)=uint8(hy)
hz=base.I32_wrap_i64(int64(uint64(q)>>43))|R
*_u8(a,uint32(j)+2)=uint8(hz)
hA=base.I32_wrap_i64(int64(uint64(q)>>50))|R
*_u8(a,uint32(j)+1)=uint8(hA)
hB=base.I32_wrap_i64(int64(uint64(q)>>57))|R
*_u8(a,uint32(j))=uint8(hB)
d4=9
a4:b2=d4
y: *_i32(a,uint32(b)+32)=b2+dS
a5:hC= *_i32(a,uint32(s))
if hC!=0{x=r
p=b
L=ac
X=aS
B=s
goto g
}
if db==1{goto a6
}
t=g+y
d9=int32(*_i8(a,uint32(t)))
b5=d9&255
if 0<=d9{A=b5
ah=1
goto r
}
ea=int32(*_i8(a,uint32(t)+1))
eb=ea&255
if 0<=ea{goto a7
}
ec=int32(*_i8(a,uint32(t)+2))
if 0<=ec{goto a8
}
F=b+280
b6=int32(*_i8(a,uint32(t)))
if 0<=b6{goto a9
}
ed=255
ee=b6&ed
ef=int32(*_i8(a,uint32(t)+1))
b7=ef&ed
if 0<=ef{goto ba
}
eg=int32(*_i8(a,uint32(t)+2))
ay=(eg&127|ee<<14)&2080895
if 0<=eg{goto bb
}
eh=int32(*_i8(a,uint32(t)+3))
a5=(b7<<14|eh&127)&2080895
if 0<=eh{goto bc
}
ei=int32(*_u8(a,uint32(t)+4))
b8=ei|ay<<14
ej=base.I32_extend8_s(ei)
if 0<=ej{goto bd
}
ek=int32(*_i8(a,uint32(t)+5))
b9=ek&255|a5<<14
a6=a5|ay<<7
if 0<=ek{goto be
}
el=int32(*_i8(a,uint32(t)+6))
em=el&255|b8<<14
if 0<=el{goto bf
}
eo=int32(*_i8(a,uint32(t)+7))
ep=eo&255|b9<<14
eq=em&2080895
if 0<=eo{goto bg
}
hI=int32(*_u8(a,uint32(t)+8))
er=15
*_i64(a,uint32(F))=base.I64_extend_i32_u(ep<<8&532709120|(hI|eq<<(uint(er)%32)))|base.I64_extend_i32_u(int32(uint32(ej)>>3)&er|a6<<4)<<32
G=9
d:hJ= *_i32(a,uint32(b)+280)
A=hJ&2147483647
ah=G
r:ca=int32(uint32(A)>>1)
if bE==0{goto z
}
if A&1==0{goto z
}
a7= *_i32(a,uint32(b)+32)
es=a7+9
cb= *_i32(a,uint32(b)+36)
if uint32(es)<=uint32(cb){goto bh
}
if cb!=0{goto bi
}
et=64
bj:aO=base.I64_extend_i32_s(et)
bk:if uint64(aO)<uint64(base.I64_extend_i32_u(es)){aO=aO<<1
goto bk
}
hL= *_i32(a,uint32(b)+28)
hM=Fn22857(m)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
if hM!=0{goto A
}
cc=Fn22861(m,hL,aO)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
if cc==0{goto A
}
*_i32(a,uint32(b)+28)=cc
*_u32(a,uint32(b)+36)=uint32(aO)
eu=cc
bl:ev=A& -2
k=a7+eu
if uint32(A)<=127{goto bm
}
if uint32(A)<=16383{goto bn
}
N=base.I64_extend_i32_u(ev)
if uint64(N)<=72057594037927935{goto bo
}
*_u8(a,uint32(k)+8)=uint8(N)
ck=base.I32_wrap_i64(N)
S=128
h0=int32(uint32(ck)>>8)|S
*_u8(a,uint32(k)+7)=uint8(h0)
h1=int32(uint32(ck)>>15)|S
*_u8(a,uint32(k)+6)=uint8(h1)
h2=int32(uint32(ck)>>22)|S
*_u8(a,uint32(k)+5)=uint8(h2)
h3=base.I32_wrap_i64(int64(uint64(N)>>29))|S
*_u8(a,uint32(k)+4)=uint8(h3)
h4=base.I32_wrap_i64(int64(uint64(N)>>36))|S
*_u8(a,uint32(k)+3)=uint8(h4)
h5=base.I32_wrap_i64(int64(uint64(N)>>43))|S
*_u8(a,uint32(k)+2)=uint8(h5)
h6=base.I32_wrap_i64(int64(uint64(N)>>50))|S
*_u8(a,uint32(k)+1)=uint8(h6)
h7=base.I32_wrap_i64(int64(uint64(N)>>57))|S
*_u8(a,uint32(k))=uint8(h7)
eG=9
bp:cl=eG
B:eH=cl+a7
*_i32(a,uint32(b)+32)=eH
bb=eH
aB=ah+g
T=ca
C:eI=bb+T
h9= *_i32(a,uint32(b)+44)
if eI+h9<=an{goto bq
}
eJ=aB+y
aC=0
br:ib= *_i32(a,uint32(s))
if ib!=0{goto D
}
eK=T-aC
cm= *_i32(a,uint32(b)+32)
eL= *_i32(a,uint32(b)+44)
cn=an-(cm+eL)
if eK<=cn{ak=eK
goto E
}
o=aC+eJ
ic=int32(*_i8(a,uint32(o)))
if 0<=ic{aj=1
goto s
}
id=int32(*_i8(a,uint32(o)+1))
if 0<=id{aj=2
goto s
}
ie=int32(*_i8(a,uint32(o)+2))
if 0<=ie{aj=3
goto s
}
H=b+280
co=int32(*_i8(a,uint32(o)))
if 0<=co{goto bs
}
eM=255
eN=co&eM
eO=int32(*_i8(a,uint32(o)+1))
cp=eO&eM
if 0<=eO{goto bt
}
eP=int32(*_i8(a,uint32(o)+2))
aD=(eP&127|eN<<14)&2080895
if 0<=eP{goto bu
}
eQ=int32(*_i8(a,uint32(o)+3))
bc=(cp<<14|eQ&127)&2080895
if 0<=eQ{goto bv
}
eR=int32(*_u8(a,uint32(o)+4))
cq=eR|aD<<14
eS=base.I32_extend8_s(eR)
if 0<=eS{goto bw
}
eT=int32(*_i8(a,uint32(o)+5))
cr=eT&255|bc<<14
bd=bc|aD<<7
if 0<=eT{goto bx
}
eU=int32(*_i8(a,uint32(o)+6))
eV=eU&255|cq<<14
if 0<=eU{goto by
}
eX=int32(*_i8(a,uint32(o)+7))
eY=eX&255|cr<<14
eZ=eV&2080895
if 0<=eX{goto bz
}
ig=int32(*_u8(a,uint32(o)+8))
e0=15
*_i64(a,uint32(H))=base.I64_extend_i32_u(eY<<8&532709120|(ig|eZ<<(uint(e0)%32)))|base.I64_extend_i32_u(int32(uint32(eS)>>3)&e0|bd<<4)<<32
I=9
e:aj=I
s:if cn<=aj{goto bA
}
be=aj
bB:u=o+be
ih=int32(*_i8(a,uint32(u)))
if 0<=ih{bh=1
goto t
}
ii=int32(*_i8(a,uint32(u)+1))
if 0<=ii{bh=2
goto t
}
ij=int32(*_i8(a,uint32(u)+2))
if 0<=ij{bh=3
goto t
}
J=b+280
cs=int32(*_i8(a,uint32(u)))
if 0<=cs{goto bC
}
e1=255
e2=cs&e1
e3=int32(*_i8(a,uint32(u)+1))
ct=e3&e1
if 0<=e3{goto bD
}
e4=int32(*_i8(a,uint32(u)+2))
aE=(e4&127|e2<<14)&2080895
if 0<=e4{goto bE
}
e5=int32(*_i8(a,uint32(u)+3))
bf=(ct<<14|e5&127)&2080895
if 0<=e5{goto bF
}
e6=int32(*_u8(a,uint32(u)+4))
cu=e6|aE<<14
e7=base.I32_extend8_s(e6)
if 0<=e7{goto bG
}
e8=int32(*_i8(a,uint32(u)+5))
cv=e8&255|bf<<14
bg=bf|aE<<7
if 0<=e8{goto bH
}
e9=int32(*_i8(a,uint32(u)+6))
fa=e9&255|cu<<14
if 0<=e9{goto bI
}
fc=int32(*_i8(a,uint32(u)+7))
fd=fc&255|cv<<14
fe=fa&2080895
if 0<=fc{goto bJ
}
ik=int32(*_u8(a,uint32(u)+8))
ff=15
*_i64(a,uint32(J))=base.I64_extend_i32_u(fd<<8&532709120|(ik|fe<<(uint(ff)%32)))|base.I64_extend_i32_u(int32(uint32(e7)>>3)&ff|bg<<4)<<32
K=9
f:bh=K
t:fg=be+bh
if fg<=cn{be=fg
goto bB
}
ak=be
E:if ak!=0{goto bK
}
bL:fh=ak+aC
fi=ak+cm
*_i32(a,uint32(b)+32)=fi
if an<=fi+eL{goto bM
}
bN:if fh<T{aC=fh
goto br
}
D:cw=aB+T
F:aG=cw
bq=e
aH=z
bj=dD
goto q
bO:g=n+2
z=0
goto c
aV:if l<=n{g=n
z=l
goto c
}
gK=int32(*_u8(a,uint32(n+y)))
if gK!=0{g=n
z=l
goto c
}
gL=Fn24127(m,r,ac,ar,ad,e)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
if gL!=0{g=n
z=l
goto c
}
aW=n+1
if l<=aW{goto bP
}
gN=int32(*_u8(a,uint32(aW+y)))
if gN==0{goto bO
}
aG=aW
bq=aN
aH=l
bj=ae
goto q
bP:aG=aW
bq=aN
aH=l
bj=ae
goto q
aW:gS=int32(*_u8(a,uint32(dC)))
if gS!=1{g=n
z=l
goto c
}
goto aX
aY:Fn24126(m,r,b+16,ad,ar)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
dD=1
goto aZ
a0:dE= *_i32(a,uint32(b)+28)
aX= *_i32(a,uint32(b)+32)
dF=8
gW=aX<<(uint(dF)%32)|int32(uint32(aX&65280)>>(uint(dF)%32))
*_u16(a,uint32(dE))=uint16(gW)
i=aX+dE
if uint64(e)<=127{goto bQ
}
if uint64(e)<=16383{goto bR
}
if uint64(e)<=72057594037927935{goto bS
}
*_u8(a,uint32(i)+8)=uint8(e)
bS=base.I32_wrap_i64(e)
Q=128
g8=int32(uint32(bS)>>8)|Q
*_u8(a,uint32(i)+7)=uint8(g8)
g9=int32(uint32(bS)>>15)|Q
*_u8(a,uint32(i)+6)=uint8(g9)
ha=int32(uint32(bS)>>22)|Q
*_u8(a,uint32(i)+5)=uint8(ha)
hb=base.I32_wrap_i64(int64(uint64(e)>>29))|Q
*_u8(a,uint32(i)+4)=uint8(hb)
hc=base.I32_wrap_i64(int64(uint64(e)>>36))|Q
*_u8(a,uint32(i)+3)=uint8(hc)
hd=base.I32_wrap_i64(int64(uint64(e)>>43))|Q
*_u8(a,uint32(i)+2)=uint8(hd)
he=base.I32_wrap_i64(int64(uint64(e)>>50))|Q
*_u8(a,uint32(i)+1)=uint8(he)
hf=base.I32_wrap_i64(int64(uint64(e)>>57))|Q
*_u8(a,uint32(i))=uint8(hf)
dR=9
bT:bT=dR
G:hg=0
*_u8(a,uint32(b)+73)=uint8(hg)
*_i32(a,uint32(b)+32)=aX+bT
Fn24128(m,r,b+16,e)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
goto a5
bQ: *_u8(a,uint32(i))=uint8(e)
bT=1
goto G
bR:dG=base.I32_wrap_i64(e)
gX=dG&127
*_u8(a,uint32(i)+1)=uint8(gX)
gY=int32(uint32(dG)>>7)|128
*_u8(a,uint32(i))=uint8(gY)
bT=2
goto G
bS:gZ=m.G0
au=gZ-16
cI=e
av=1
bL=au+3
aY=0
bU:g0=base.I32_wrap_i64(cI)|128
*_u8(a,uint32(aY+(au+6)))=uint8(g0)
bM=1
bN=aY+bM
fE=int64(uint64(cI)>>7)
if fE!=0{cI=fE
av=av+bM
bL=bL+bM
aY=bN
goto bU
}
g1=int32(*_u8(a,uint32(au)+6))
g2=g1&127
*_u8(a,uint32(au)+6)=uint8(g2)
dH=av&3
dI=0
if 4<=uint32(av){goto bV
}
dN=aY
dO=dI
bW:bP=i+dO
bQ=au+6+dN
dP=dH
bX:g7=int32(*_u8(a,uint32(bQ)))
*_u8(a,uint32(bP))=uint8(g7)
bR=1
dQ=dP-bR
if dQ!=0{bP=bP+bR
bQ=bQ-bR
dP=dQ
goto bX
}
bY:dR=bN
goto bT
bV:af=bL
bO=dI
bZ:aZ=i+bO
dJ=3
g3=int32(*_u8(a,uint32(af+dJ)))
*_u8(a,uint32(aZ))=uint8(g3)
dK=1
dL=2
g4=int32(*_u8(a,uint32(af+dL)))
*_u8(a,uint32(aZ+dK))=uint8(g4)
g5=int32(*_u8(a,uint32(af+dK)))
*_u8(a,uint32(aZ+dL))=uint8(g5)
g6=int32(*_u8(a,uint32(af)))
*_u8(a,uint32(aZ+dJ))=uint8(g6)
dM=4
a0=bO+dM
if av&-4!=a0{af=af-dM
bO=a0
goto bZ
}
if dH==0{goto bY
}
dN=a0^ -1+bN
dO=a0
goto bW
a1: *_u8(a,uint32(j))=uint8(q)
b2=1
goto y
a2:dT=base.I32_wrap_i64(q)
hj=dT&127
*_u8(a,uint32(j)+1)=uint8(hj)
hk=int32(uint32(dT)>>7)|128
*_u8(a,uint32(j))=uint8(hk)
b2=2
goto y
a3:hl=m.G0
aw=hl-16
cJ=q
ax=1
bU=aw+3
a1=0
b0:hm=base.I32_wrap_i64(cJ)|128
*_u8(a,uint32(a1+(aw+6)))=uint8(hm)
bV=1
bW=a1+bV
fF=int64(uint64(cJ)>>7)
if fF!=0{cJ=fF
ax=ax+bV
bU=bU+bV
a1=bW
goto b0
}
hn=int32(*_u8(a,uint32(aw)+6))
ho=hn&127
*_u8(a,uint32(aw)+6)=uint8(ho)
dU=ax&3
dV=0
if 4<=uint32(ax){goto b1
}
d0=a1
d1=dV
b2:bY=j+d1
bZ=aw+6+d0
d2=dU
b3:ht=int32(*_u8(a,uint32(bZ)))
*_u8(a,uint32(bY))=uint8(ht)
b0=1
d3=d2-b0
if d3!=0{bY=bY+b0
bZ=bZ-b0
d2=d3
goto b3
}
b4:d4=bW
goto a4
b1:ag=bU
bX=dV
b5:a2=j+bX
dW=3
hp=int32(*_u8(a,uint32(ag+dW)))
*_u8(a,uint32(a2))=uint8(hp)
dX=1
dY=2
hq=int32(*_u8(a,uint32(ag+dY)))
*_u8(a,uint32(a2+dX))=uint8(hq)
hr=int32(*_u8(a,uint32(ag+dX)))
*_u8(a,uint32(a2+dY))=uint8(hr)
hs=int32(*_u8(a,uint32(ag)))
*_u8(a,uint32(a2+dW))=uint8(hs)
dZ=4
a3=bX+dZ
if ax&-4!=a3{ag=ag-dZ
bX=a3
goto b5
}
if dU==0{goto b4
}
d0=a3^ -1+bW
d1=a3
goto b2
m:in= *_i32(a,uint32(b)+44)
if in+bi<an{cw=aF
goto F
}
Fn24129(m,r,b+16)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
cw=aF
goto F
H:bi=b3
aF=b4
goto m
a6:if z<=g{goto b6
}
a4= *_i32(a,uint32(b)+32)
hE=int32(*_u8(a,uint32(g+y)))
if hE!=0{bi=a4
aF=g
goto m
}
d5= *_i32(a,uint32(b)+28)
hF=0
*_u8(a,uint32(d5+a4))=uint8(hF)
d6=1
b3=a4+d6
*_i32(a,uint32(b)+32)=b3
b4=g+d6
if z<=b4{goto H
}
hG=int32(*_u8(a,uint32(b4+y)))
if hG!=0{goto H
}
hH=0
*_u8(a,uint32(d5+b3))=uint8(hH)
d7=2
d8=a4+d7
*_i32(a,uint32(b)+32)=d8
bi=d8
aF=g+d7
goto m
b6:hD= *_i32(a,uint32(b)+32)
bi=hD
aF=g
goto m
a7:A=b5<<7&16256|eb
ah=2
goto r
a8:A=eb<<7&16256|b5<<14&2080768|ec
ah=3
goto r
a9: *_i64(a,uint32(F))=base.I64_extend_i32_u(b6)&255
G=1
goto d
ba: *_i64(a,uint32(F))=base.I64_extend_i32_u(ee<<7&16256|b7)
G=2
goto d
bb: *_i64(a,uint32(F))=base.I64_extend_i32_u(ay|b7<<7&16256)
G=3
goto d
bc: *_i64(a,uint32(F))=base.I64_extend_i32_u(a5|ay<<7)
G=4
goto d
bd: *_i64(a,uint32(F))=base.I64_extend_i32_u(b8|a5<<7)|base.I64_extend_i32_u(int32(uint32(ay)>>18))<<32
G=5
goto d
be: *_i64(a,uint32(F))=base.I64_extend_i32_u(b9|b8<<7&266354560)|base.I64_extend_i32_u(int32(uint32(a6)>>18))<<32
G=6
goto d
bf:en=7
*_i64(a,uint32(F))=base.I64_extend_i32_u(em&-266354561|b9<<(uint(en)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(a6)>>11))<<32
G=en
goto d
bg: *_i64(a,uint32(F))=base.I64_extend_i32_u(ep&-266354561|eq<<7)|base.I64_extend_i32_u(int32(uint32(a6)>>4))<<32
G=8
goto d
A: *_i32(a,uint32(s))=7
bb=a7
aB=ah+g
T=ca
goto C
z:h8= *_i32(a,uint32(b)+32)
bb=h8
aB=g
T=ah+ca
goto C
bh:hK= *_i32(a,uint32(b)+28)
eu=hK
goto bl
bi:et=cb
goto bj
bm: *_u8(a,uint32(k))=uint8(ev)
cl=1
goto B
bn:hP=A&126
*_u8(a,uint32(k)+1)=uint8(hP)
hQ=int32(uint32(A)>>7)|128
*_u8(a,uint32(k))=uint8(hQ)
cl=2
goto B
bo:hR=m.G0
az=hR-16
cK=N
aA=1
cd=az+3
a8=0
b7:hS=base.I32_wrap_i64(cK)|128
*_u8(a,uint32(a8+(az+6)))=uint8(hS)
ce=1
cf=a8+ce
fG=int64(uint64(cK)>>7)
if fG!=0{cK=fG
aA=aA+ce
cd=cd+ce
a8=cf
goto b7
}
hT=int32(*_u8(a,uint32(az)+6))
hU=hT&127
*_u8(a,uint32(az)+6)=uint8(hU)
ew=aA&3
ex=0
if 4<=uint32(aA){goto b8
}
eC=a8
eD=ex
b9:ch=k+eD
ci=az+6+eC
eE=ew
ca:hZ=int32(*_u8(a,uint32(ci)))
*_u8(a,uint32(ch))=uint8(hZ)
cj=1
eF=eE-cj
if eF!=0{ch=ch+cj
ci=ci-cj
eE=eF
goto ca
}
cb:eG=cf
goto bp
b8:ai=cd
cg=ex
cc:a9=k+cg
ey=3
hV=int32(*_u8(a,uint32(ai+ey)))
*_u8(a,uint32(a9))=uint8(hV)
ez=1
eA=2
hW=int32(*_u8(a,uint32(ai+eA)))
*_u8(a,uint32(a9+ez))=uint8(hW)
hX=int32(*_u8(a,uint32(ai+ez)))
*_u8(a,uint32(a9+eA))=uint8(hX)
hY=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(a9+ey))=uint8(hY)
eB=4
ba=cg+eB
if aA&-4!=ba{ai=ai-eB
cg=ba
goto cc
}
if ew==0{goto cb
}
eC=ba^ -1+cf
eD=ba
goto b9
bq:if T!=0{goto cd
}
ce: *_i32(a,uint32(b)+32)=eI
goto D
cd:ia= *_i32(a,uint32(b)+28)
base.MemoryCopy(m,ia+bb,aB+y,T)
goto ce
bs: *_i64(a,uint32(H))=base.I64_extend_i32_u(co)&255
I=1
goto e
bt: *_i64(a,uint32(H))=base.I64_extend_i32_u(eN<<7&16256|cp)
I=2
goto e
bu: *_i64(a,uint32(H))=base.I64_extend_i32_u(aD|cp<<7&16256)
I=3
goto e
bv: *_i64(a,uint32(H))=base.I64_extend_i32_u(bc|aD<<7)
I=4
goto e
bw: *_i64(a,uint32(H))=base.I64_extend_i32_u(cq|bc<<7)|base.I64_extend_i32_u(int32(uint32(aD)>>18))<<32
I=5
goto e
bx: *_i64(a,uint32(H))=base.I64_extend_i32_u(cr|cq<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bd)>>18))<<32
I=6
goto e
by:eW=7
*_i64(a,uint32(H))=base.I64_extend_i32_u(eV&-266354561|cr<<(uint(eW)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bd)>>11))<<32
I=eW
goto e
bz: *_i64(a,uint32(H))=base.I64_extend_i32_u(eY&-266354561|eZ<<7)|base.I64_extend_i32_u(int32(uint32(bd)>>4))<<32
I=8
goto e
bA:ak=aj
goto E
bC: *_i64(a,uint32(J))=base.I64_extend_i32_u(cs)&255
K=1
goto f
bD: *_i64(a,uint32(J))=base.I64_extend_i32_u(e2<<7&16256|ct)
K=2
goto f
bE: *_i64(a,uint32(J))=base.I64_extend_i32_u(aE|ct<<7&16256)
K=3
goto f
bF: *_i64(a,uint32(J))=base.I64_extend_i32_u(bf|aE<<7)
K=4
goto f
bG: *_i64(a,uint32(J))=base.I64_extend_i32_u(cu|bf<<7)|base.I64_extend_i32_u(int32(uint32(aE)>>18))<<32
K=5
goto f
bH: *_i64(a,uint32(J))=base.I64_extend_i32_u(cv|cu<<7&266354560)|base.I64_extend_i32_u(int32(uint32(bg)>>18))<<32
K=6
goto f
bI:fb=7
*_i64(a,uint32(J))=base.I64_extend_i32_u(fa&-266354561|cv<<(uint(fb)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(bg)>>11))<<32
K=fb
goto f
bJ: *_i64(a,uint32(J))=base.I64_extend_i32_u(fd&-266354561|fe<<7)|base.I64_extend_i32_u(int32(uint32(bg)>>4))<<32
K=8
goto f
bK:il= *_i32(a,uint32(b)+28)
base.MemoryCopy(m,il+cm,aC+eJ,ak)
goto bL
bM:Fn24129(m,r,b+16)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
goto bN
ae:Fn24131(m,B,p+12)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
it= *_i32(a,uint32(p)+12)
h=it
goto af
cf:iA= *_i32(a,uint32(h)+36)
Y=bl+iA*56
Z=0
*_i64(a,uint32(Y)+48)=Z
*_i64(a,uint32(Y)+40)=Z
*_i64(a,uint32(Y)+32)=Z
*_i64(a,uint32(Y)+24)=Z
*_i64(a,uint32(Y)+16)=Z
*_i64(a,uint32(Y)+8)=Z
*_i64(a,uint32(Y))=Z
*_i32(a,uint32(h)+40)=bl
iB= *_i32(a,uint32(B))
if iB!=0{goto n
}
fk= *_i32(a,uint32(h)+36)
fl=1
*_i32(a,uint32(h)+36)=fk+fl
al=bl+fk*56
*_i32(a,uint32(al)+8)=bk
*_i32(a,uint32(al)+4)=fl
*_i32(a,uint32(al))=X
fH= *_i64(a,uint32(h)+16)
if fH!=0{goto cg
}
ch:iC= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=iC+1
goto n
ag:fj=56
bl=Fn22861(m,iv,base.I64_extend_i32_u(iw*fj+fj))
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
if bl!=0{goto cf
}
goto ah
cg: *_i64(a,uint32(al)+16)=fH
jx= *_i64(a,uint32(h)+16)
*_i64(a,uint32(al)+24)=jx
jy=int64(*_i32(a,uint32(x)+40))
*_i64(a,uint32(al)+48)=jy
jz= *_i64(a,uint32(h)+16)
*_i64(a,uint32(h)+16)=jz+1
goto ch
ai:Fn24018(m,c,0)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
goto k
aj:Fn24018(m,c,0)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
goto k
w:fo= *_i32(a,uint32(V))
fp=1
*_i32(a,uint32(V))=fo-fp
if fp<fo{goto k
}
fq= *_i32(a,uint32(V)+28)
if 0<fq{goto ci
}
cj:i7= *(*int32)(unsafe.Add(a,_consts[26]))
if i7!=0{goto ck
}
cl:jf= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[jf].(func(*base.Module,int32))(m,V)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
goto k
o:Fn24018(m,c,bn)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
V=bn
goto w
ci:cD=V+40
fr=0
fs=fq
cm:cE= *_i32(a,uint32(cD))
if cE!=0{goto cn
}
cF=fs
co:ft=fr+1
if ft<cF{cD=cD+12
fr=ft
fs=cF
goto cm
}
goto cj
cn:iW= *(*int32)(unsafe.Add(a,_consts[26]))
if iW!=0{goto cp
}
cq:i4= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[i4].(func(*base.Module,int32))(m,cE)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
i6= *_i32(a,uint32(V)+28)
cF=i6
goto co
cp:iX= *(*int32)(unsafe.Add(a,_consts[28]))
iY=m.T0[iX].(func(*base.Module,int32)int32)(m,cE)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
i0=28166848
i1= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=i1-iY
i2=28166884
i3= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=i3-1
goto cq
ck:i8= *(*int32)(unsafe.Add(a,_consts[28]))
i9=m.T0[i8].(func(*base.Module,int32)int32)(m,V)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
jb=28166848
jc= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=jc-i9
jd=28166884
je= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=je-1
goto cl
al:aL= *_i32(a,uint32(c)+12)
cG= *_i32(a,uint32(aL)+12)
if 0<cG{goto cr
}
fz=cG
cs:fA=fz<<2
if fA!=0{goto ct
}
cu:fB=0
*_i32(a,uint32(c)+16)=fB
*_i32(a,uint32(aL)+8)=fB
*_i64(a,uint32(c)+36)=0
aM=v
goto l
cr:fv=cG
cH=0
cv:jh= *_i32(a,uint32(aL)+20)
fw= *_i32(a,uint32(jh+cH<<2))
if fw!=0{goto cw
}
bp=fv
cx:fy=cH+1
if fy<bp{fv=bp
cH=fy
goto cv
}
fz=bp
goto cs
cw:bo=fw
cy:fx= *_i32(a,uint32(bo))
ji= *(*int32)(unsafe.Add(a,_consts[26]))
if ji!=0{goto cz
}
cA:jq= *(*int32)(unsafe.Add(a,_consts[27]))
m.T0[jq].(func(*base.Module,int32))(m,bo)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
if fx!=0{bo=fx
goto cy
}
js= *_i32(a,uint32(aL)+12)
bp=js
goto cx
cz:jj= *(*int32)(unsafe.Add(a,_consts[28]))
jk=m.T0[jj].(func(*base.Module,int32)int32)(m,bo)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
jm=28166848
jn= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=jn-jk
jo=28166884
jp= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=jp-1
goto cA
ct:jt= *_i32(a,uint32(aL)+20)
base.MemoryFill(m,jt,int32(0),fA)
goto cu
am:jv= *_i32(a,uint32(c)+36)
if jv==0{aM=v
goto l
}
goto x
goto x
}
func Fn26978(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var D,gR,b,e,f,r,s,cJ,t,i,cK,gS,gT,cL,gU,gV int32
var gW,gX,gY,gZ,g0,cM,g1,Y,cN,g2,cO,g3,cP,g4,g5,g6 int32
var Z,cQ,u,cR,cS,g7,j,aa,g8,g9,cT,ha,hb,hc,hd,he int32
var hf,hg,cU,hh,ab,cV,hi,cW,hj,cX,hk,hl,hm,cY,v,hn int32
var k,ho,hp,cZ,hq,hr,hs,ht,hu,hv,hw,c0,hx,ac,c1,hy int32
var c2,hz,c3,hA,hB,hC,E,aQ,aR,F,hD,hE,c4,c5,aS,c6 int32
var aT,w,ad,c7,aU,aV,aW,hF,aX,hG,aY,hH,hI,hJ,c8,c9 int32
var da,c,db,hK,hL,dc,aZ,ae,dd,h,de,hM,hN,df,dg,dh int32
var hO,af,hP,di,dj,dk,l,ag,hQ,hR,dl,dm,dn,hS,ah,hT int32
var do,dp,dq,n,g,d,a0,dr,hU,ds,a1,a2,dt,du,hV,hW int32
var dv,dw,ai,aj,dx,dy,a3,ak,dz,dA,a4,a5,dB,dC,a6,dD int32
var dE,a7,dF,dG,dH,hX,dI,a8,a9,dJ,dK,dL,al,am,hY,hZ int32
var dM,dN,ba,an,dO,dP,bb,bc,dQ,ao,dR,dS,bd,dT,dU,h0 int32
var G,h1,h2,h3,dV,h4,h5,h6,ap,be,aq,h7,h8,ar,dW,h9 int32
var x,dX,y,bf,dY,as,dZ,d0,d1,d2,d3,d4,d5,d6,H,bg int32
var bh,I,ia,d7,d8,d9,ea,ib,ic,eb,at,ec,ed,ee,id,ie int32
var ef,eg,ig,J,ih,ii,ij,ik,au,o,p,K,L,av,eh,il int32
var im,ei,aw,bi,ej,ek,in,io,ip,el,bj,em,ax,ay,en,eo int32
var bk,z,ep,eq,er,es,et,bl,bm,eu,ev,bn,ew,ex,bo,ey int32
var iq,ir,ez,az,bp,eA,is,eB,bq,eC,eD,aA,aB,it,iu,eE int32
var eF,eG,br,A,eH,eI,eJ,eK,eL,bs,bt,eM,aC,eN,eO,bu int32
var bv,iv,iw,eP,eQ,ix,iy,iz,iA,eR,bw,eS,eT,eU,iB,iC int32
var eV,N,bx,aD,O,P,by,eW,eX,iD,eY,eZ,iE,e0,iF,bz int32
var B,bA,e1,aE,bB,bC,bD,iG,e2,e3,e4,iH,iI,e5,e6,e7 int32
var bE,bF,iJ,e8,e9,fa,bG,bH,Q,aF,iK,iL,iM,fb,bI,fc int32
var R,fd,fe,ff,fg,bJ,bK,iN,bL,fh,bM,bN,bO,fi,fj,iO int32
var fk,fl,iP,iQ,iR,iS,iT,bP,aG,iU,iV,bQ,fm,S,fn,bR int32
var bS,T,bT,bU,bV,fo,bW,fp,iW,iX,bX,fq,fr,bY,fs,ft int32
var bZ,b0,iY,fu,fv,iZ,fw,i0,i1,aH,i2,i3,b1,fx,U,fy int32
var b2,b3,V,b4,b5,b6,fz,b7,fA,i4,i5,b8,fB,fC,b9,fD int32
var fE,ca,cb,i6,fF,fG,i7,fH,i8,i9,aI,cc,aJ,cd,fI,ce int32
var fJ,fK,cf,aK,fL,aL,cg,fM,fN,ja,jb,jc,jd,fO,je,jf int32
var fP,ch,ci,cj,jg,jh,aM,aN,ck,fQ,ji,cl,cm,jj,fR,fS int32
var fT,jk,jl,jm,jn,jo,jp,jq,fU,jr,js,fV,cn,co,fW,q int32
var jt,fX,ju,jv,fY,fZ,f0,cp,jw,f1,f2,f3,jx,f4,f5,f6 int32
var cq,jy,f7,f8,f9,aO,jz,ga,jA,jB,gb,gc,gd,cr,jC,ge int32
var gf,gg,jD,gh,gi,gj,cs,jE,gk,gl,gm,jF,aP,jG,jH,jI int32
var gn,ct,gp,W,gq,gr,gs,gt,cu,cv,jJ,cw,gu,cx,cy,cz int32
var gv,gw,jK,gx,gy,jL,jM,jN,jO,jP,C,cA,X,cB,gz,cC int32
var cD,cE,cF,cG,gA,gB,gC,jQ,jR,gD,jS,jT,gE,gF,gG,cH int32
var jU,gH,gI,gJ,jV,gK,gL,gM,cI,jW,gN,gO,gP int32
var jX,jY,jZ,j0,gQ int64
_,_,_,_,_,_,_=id,ip,is,iN,iY,i6,jJ
D=0
gR=m.G0
b=gR-128
m.G0=b
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1))
if l3==D{goto F
}
r=int32(*_u8(a,uint32(l0)+442))
s=int32(*_u8(a,uint32(l0)+441))
cJ=int32(*_u8(a,uint32(l2)))
if l3<=7{goto G
}
u=b+80
cR=l0+15016
cS=l3<<1
g7=int32(*_i8(a,uint32(cS)+uint32(_consts[32])))
j=cR+g7*36
aa=cJ&255
g8=int32(*_u8(a,uint32(j)+32))
switch g8{case 0:goto H
case 1:goto I
default:}
hd= *_i32(a,uint32(j)+20)
he= *_i32(a,uint32(j)+16)
hf= *_i32(a,uint32(j)+4)
hg= *_i32(a,uint32(j))
cU=2
hh=int32(*_u8(a,uint32(aa)+uint32(_consts[33])))
ab=1
cV=e<<(uint(cU)%32)+int32(uint32(hh)>>(uint(ab)%32))-ab
hi= *_i32(a,uint32(j)+8)
cW=65536
hj=int32(*_u8(a,uint32(aa)+uint32(_consts[34])))
cX=f<<(uint(cU)%32)+int32(uint32(hj)>>(uint(ab)%32))-ab
hk= *_i32(a,uint32(j)+12)
hl=Fn26988(m,s,hg+cV*(hi-cW)+cX*hk)
a=m.M
*_u16(a,uint32(u)+2)=uint16(hl)
hm=Fn26988(m,s,hf+cV*he+(hd-cW)*cX)
a=m.M
*_u16(a,uint32(u))=uint16(hm)
if r==0{goto d
}
J:Fn26989(m,u)
a=m.M
d:cY= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+8)=cY
v=b+12
hn=int32(*_i8(a,uint32(cS)+uint32(_consts[35])))
k=cR+hn*36
ho=int32(*_u8(a,uint32(k)+32))
switch ho{case 0:goto K
case 1:goto L
default:}
ht= *_i32(a,uint32(k)+20)
hu= *_i32(a,uint32(k)+16)
hv= *_i32(a,uint32(k)+4)
hw= *_i32(a,uint32(k))
c0=2
hx=int32(*_u8(a,uint32(aa)+uint32(_consts[33])))
ac=1
c1=e<<(uint(c0)%32)+int32(uint32(hx)>>(uint(ac)%32))-ac
hy= *_i32(a,uint32(k)+8)
c2=65536
hz=int32(*_u8(a,uint32(aa)+uint32(_consts[34])))
c3=f<<(uint(c0)%32)+int32(uint32(hz)>>(uint(ac)%32))-ac
hA= *_i32(a,uint32(k)+12)
hB=Fn26988(m,s,hw+c1*(hy-c2)+c3*hA)
a=m.M
*_u16(a,uint32(v)+2)=uint16(hB)
hC=Fn26988(m,s,hv+c1*hu+(ht-c2)*c3)
a=m.M
*_u16(a,uint32(v))=uint16(hC)
if r==0{goto e
}
M:Fn26989(m,v)
a=m.M
e:E=cY
c:aQ=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
aR=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
if uint32(aR)<uint32(aQ){goto N
}
F=aR
O:if uint32(F)<=16{goto P
}
c9=0
Q:da=0
*_i32(a,uint32(b)+120)=da
*_i32(a,uint32(b)+116)=da
c=l3+l4
if 8<=l3{goto R
}
dc=l3
aZ=255
S:ae=base.B2i32(uint32(aR)<2)&f
dd=1
h=l9+l3<<(uint(dd)%32)
de=0
*_u16(a,uint32(h))=uint16(de)
*_u8(a,uint32(c))=uint8(de)
*_u8(a,uint32(b)+127)=uint8(aZ)
*_u8(a,uint32(b)+126)=uint8(dc)
hM=int32(*_u8(a,uint32(l1)+4052))
if hM==dd{goto T
}
l=D
U:ag=base.B2i32(uint32(aQ)<2)&e
hQ=int32(*_u8(a,uint32(l1)+4053))
if hQ==1{goto V
}
n=D
W:g=l3<<4+l6
d=l3<<6+l5
a0=0
*_u8(a,uint32(b)+115)=uint8(a0)
*_u8(a,uint32(b)+114)=uint8(a0)
*_u8(a,uint32(b)+113)=uint8(a0)
if l!=0{goto X
}
Y:dF=31
dG=l>>(uint(dF)%32)
dH=n>>(uint(dF)%32)
if n!=0{goto Z
}
aa:if c9!=0{goto ab
}
ac:h5=int32(*_u8(a,uint32(b)+115))
h6=int32(*_u8(a,uint32(b)+114))
ap=int32(*_u8(a,uint32(c)))
be=ap
aq=g
ad:if be!=0{goto ae
}
ar=0
dW=255
h9=int32(*_u8(a,uint32(l0)+446))
if h9==ar{goto f
}
x=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
dX=2
y=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
if uint32(y)<=uint32(dX){goto af
}
bf=y
ag: *_i32(a,uint32(b)+100)=bf
*_i32(a,uint32(b)+92)=bf
dY=2
if uint32(x)<=uint32(dY){goto ah
}
as=x
ai: *_i32(a,uint32(b)+88)=as
*_i32(a,uint32(b)+80)=as
*_i32(a,uint32(b)+84)= -2
dZ=2
*_i32(a,uint32(b)+96)=as-dZ
if 15<uint32(y){goto aj
}
d0=dZ
ak:if 15<uint32(x){goto al
}
d1=2
am:d2=16
if uint32(d2)<=uint32(y){goto an
}
d3=y
ao:d4=16
if uint32(d4)<=uint32(x){goto ap
}
d5=x
aq:d6=0
H=d6
bg=d6
ar:if uint32(H)<uint32(d5){goto as
}
d8=2
d9=255
ea=14
if bg==0{goto at
}
au:if base.B2i32(uint32((x-d8)&d9)<uint32(ea))&base.B2i32(uint32((y-d8)&d9)<uint32(ea))==0{goto f
}
eb=15
at=0
av:if at==24{goto f
}
ec=b+80+at
ed= *_i32(a,uint32(ec))
if 15<uint32(ed+f&eb){goto n
}
ee= *_i32(a,uint32(ec+4))
if 15<uint32(ee+e&eb){goto n
}
id=Fn26984(m,l0,l1,f,e,l3,ed,ee,b+8,c,d,g,l9)
a=m.M
n:at=at+8
goto av
F: *_i64(a,uint32(b)+8)=0
if l8==0{E=D
goto c
}
*_i32(a,uint32(l8))= -2147450880
E=D
goto c
G:t=b+80
i=l0+l3*36
cK=cJ&255
gS=int32(*_u8(a,uint32(i)+uint32(_consts[38])))
switch gS{case 0:goto aw
case 1:goto ax
default:}
gX= *_i32(a,uint32(i)+uint32(_consts[39]))
gY= *_i32(a,uint32(i)+uint32(_consts[40]))
gZ= *_i32(a,uint32(i)+uint32(_consts[41]))
g0= *_i32(a,uint32(i)+uint32(_consts[42]))
cM=2
g1=int32(*_u8(a,uint32(cK)+uint32(_consts[33])))
Y=1
cN=e<<(uint(cM)%32)+int32(uint32(g1)>>(uint(Y)%32))-Y
g2= *_i32(a,uint32(i)+uint32(_consts[43]))
cO=65536
g3=int32(*_u8(a,uint32(cK)+uint32(_consts[34])))
cP=f<<(uint(cM)%32)+int32(uint32(g3)>>(uint(Y)%32))-Y
g4= *_i32(a,uint32(i)+uint32(_consts[44]))
g5=Fn26988(m,s,g0+cN*(g2-cO)+cP*g4)
a=m.M
*_u16(a,uint32(t)+2)=uint16(g5)
g6=Fn26988(m,s,gZ+cN*gY+(gX-cO)*cP)
a=m.M
*_u16(a,uint32(t))=uint16(g6)
if r==0{goto g
}
ay:Fn26989(m,t)
a=m.M
g:Z= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+8)=Z
cQ=0
*_i32(a,uint32(b)+12)=cQ
if l8==cQ{E=Z
goto c
}
*_i32(a,uint32(l8+l3<<2))=Z
E=Z
goto c
ax:gT= *_i32(a,uint32(i)+uint32(_consts[42]))
cL=13
gU=int32(uint32(gT)>>(uint(cL)%32))
*_u16(a,uint32(t))=uint16(gU)
gV= *_i32(a,uint32(i)+uint32(_consts[41]))
gW=int32(uint32(gV)>>(uint(cL)%32))
*_u16(a,uint32(t)+2)=uint16(gW)
if r!=0{goto ay
}
goto g
aw: *_i32(a,uint32(t))=0
goto g
I:g9= *_i32(a,uint32(j))
cT=13
ha=int32(uint32(g9)>>(uint(cT)%32))
*_u16(a,uint32(u))=uint16(ha)
hb= *_i32(a,uint32(j)+4)
hc=int32(uint32(hb)>>(uint(cT)%32))
*_u16(a,uint32(u)+2)=uint16(hc)
if r!=0{goto J
}
goto d
H: *_i32(a,uint32(u))=0
goto d
L:hp= *_i32(a,uint32(k))
cZ=13
hq=int32(uint32(hp)>>(uint(cZ)%32))
*_u16(a,uint32(v))=uint16(hq)
hr= *_i32(a,uint32(k)+4)
hs=int32(uint32(hr)>>(uint(cZ)%32))
*_u16(a,uint32(v)+2)=uint16(hs)
if r!=0{goto M
}
goto e
K: *_i32(a,uint32(v))=0
goto e
N:F=aQ
goto O
P:hD= *_i32(a,uint32(l0)+uint32(_consts[45]))
hE=int32(*_u8(a,uint32(hD)+28))
c4=int32(*_u8(a,uint32(hE)+uint32(_consts[46])))
c5=c4-1
aS=c5&f
c6=0
aT=e&c5
w=F
o:if c4<=w{goto p
}
if aT&w==0{goto p
}
ad=w<<1
c7=0
if aT&ad==c7{w=ad
goto o
}
if ad&aS==0{w=ad
goto o
}
aU=c7
az:aV=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
aW=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
if uint32(aV)<uint32(aW){goto aA
}
aX=aU
aB:if uint32(aW)<uint32(aV){goto aC
}
aY=aX
aD:hH= *_i32(a,uint32(l1)+4048)
hI= *_i32(a,uint32(hH))
hJ=int32(*_u8(a,uint32(hI)+1))
if hJ==6{goto aE
}
c8=aY
aF:c9=c8&1
goto Q
aG:aU=base.B2i32(aS&F==c6)|base.B2i32(aT&F==c6)
goto az
p:goto aG
aA:hF=int32(*_u8(a,uint32(l1)+uint32(_consts[47])))
aX=hF^1|aU
goto aB
aC:hG=int32(*_u8(a,uint32(l1)+uint32(_consts[48])))
aY=hG&aX
goto aD
aE:c8=(base.B2i32(w&aS==0)|base.B2i32(aW!=aV))&aY
goto aF
R:db=l3<<1
hK=int32(*_u8(a,uint32(db)+uint32(_consts[35])))
hL=int32(*_u8(a,uint32(db)+uint32(_consts[32])))
dc=hL
aZ=hK
goto S
T:hN= *_i32(a,uint32(l1)+4024)
df=hN-f
if ae!=0{goto aH
}
dg= -4
aI:if ae!=0{goto aJ
}
dh= -6
aK:hO=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
if uint32(hO)<2{goto aL
}
af=dh
aM:hP= *_i32(a,uint32(l1)+4028)
di=hP+(f^ -1)
if af<di{goto aN
}
dj=di
aO:if af<df{goto aP
}
dk=dj
aQ:l=dk
goto U
aH:dg= -3
goto aI
aJ:dh= -5
goto aK
aL:af=dg
goto aM
aN:dj=af
goto aO
aP:dk=df
goto aQ
V:hR= *_i32(a,uint32(l1)+4032)
dl=hR-e
if ag!=0{goto aR
}
dm= -4
aS:if ag!=0{goto aT
}
dn= -6
aU:hS=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
if uint32(hS)<2{goto aV
}
ah=dn
aW:hT= *_i32(a,uint32(l1)+4036)
do=hT+(e^ -1)
if ah<do{goto aX
}
dp=do
aY:if ah<dl{goto aZ
}
dq=dp
a0:n=dq
goto W
aR:dm= -3
goto aS
aT:dn= -5
goto aU
aV:ah=dm
goto aW
aX:dp=ah
goto aY
aZ:dq=dl
goto a0
X:dr= -1
hU= *_i32(a,uint32(l0)+484)
ds=hU-e
a1=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
if ds<a1{goto a1
}
a2=a1
a2:dt=16
if a2<dt{goto a3
}
du=dt
a4:hV= *_i32(a,uint32(l1)+4048)
hW= *_i32(a,uint32(l1)+8)
dv=0
dw=dr-l+1
ai=0
a5:if ai<du{goto a6
}
goto Y
a1:a2=ds
goto a2
a3:du=a2
goto a4
a6:aj=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
dx= *_i32(a,uint32(hV+hW*dr<<2+dv+ai<<2))
dy=int32(*_u8(a,uint32(dx)))
a3=int32(*_u8(a,uint32(dy)+uint32(_consts[46])))
if uint32(aj)<uint32(a3){goto a7
}
ak=a3
a8:if uint32(a1)<16{goto a9
}
dz=4
if uint32(ak)<=uint32(dz){goto ba
}
dA=ak
bb:a4=dA
bc:a5=2
if uint32(aj)<uint32(a5){a7=a5
goto q
}
if uint32(a3)<uint32(aj){a7=a5
goto q
}
dB=int32(*_u8(a,uint32(dy)+uint32(_consts[49])))
if dw<dB{goto bd
}
dC=dB
be:a6=dC&65535
*_i32(a,uint32(b+120))=a6+dv
dD=2
if uint32(a6)<=uint32(dD){goto bf
}
dE=a6
bg:a7=dE
q:Fn27004(m,dx,b+126,c,b+114,b+113,d,g,b+8,l0+15016,a4*a7&65535)
a=m.M
ai=a4+ai
goto a5
a7:ak=aj
goto a8
a9:a4=ak
goto bc
ba:dA=dz
goto bb
bd:dC=dw
goto be
bf:dE=dD
goto bg
Z:hX= *_i32(a,uint32(l0)+480)
dI=hX-f
a8=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
if dI<a8{goto bh
}
a9=a8
bi:dJ=0
if a9<16{goto bj
}
dK=16
bk:dL= -1-n+1
al=dJ
bl:if al<dK{goto bm
}
goto aa
bh:a9=dI
goto bi
bj:dK=a9
goto bk
bm:am=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
hY= *_i32(a,uint32(l1)+4048)
hZ= *_i32(a,uint32(l1)+8)
dM= *_i32(a,uint32(hY+hZ*(al+dJ)<<2+-4))
dN=int32(*_u8(a,uint32(dM)))
ba=int32(*_u8(a,uint32(dN)+uint32(_consts[49])))
if uint32(am)<uint32(ba){goto bn
}
an=ba
bo:if uint32(a8)<16{goto bp
}
dO=4
if uint32(an)<=uint32(dO){goto bq
}
dP=an
br:bb=dP
bs:bc=2
if uint32(am)<uint32(bc){bd=bc
goto r
}
if uint32(ba)<uint32(am){bd=bc
goto r
}
dQ=int32(*_u8(a,uint32(dN)+uint32(_consts[46])))
if dL<dQ{goto bt
}
ao=dQ
bu: *_i32(a,uint32(b+116))=ao+0
dR=2
if ao<=dR{goto bv
}
dS=ao
bw:bd=dS
r:Fn27004(m,dM,b+126,c,b+115,b+113,d,g,b+8,l0+15016,bb*bd)
a=m.M
al=bb+al
goto bl
bn:an=am
goto bo
bp:bb=an
goto bs
bq:dP=dO
goto br
bt:ao=dL
goto bu
bv:dS=dR
goto bw
ab:dT=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
dU=8
h0=m.G0
G=h0-16
m.G0=G
*_i32(a,uint32(G)+12)=dT
*_i32(a,uint32(G)+8)= -1
h1=Fn27000(m,l1+4024,e,f,G+dU)
a=m.M
if h1!=0{goto bx
}
by:m.G0=G+16
goto ac
bx:h2= *_i32(a,uint32(l1)+4048)
h3= *_i32(a,uint32(l1)+8)
dV=2
h4= *_i32(a,uint32(h2-h3<<(uint(dV)%32)+dT<<(uint(dV)%32)))
Fn27004(m,h4,b+126,c,b+114,b+113,d,g,b+dU,l0+15016,4)
a=m.M
goto by
h:m.G0=b+128
return
i:if n==0{goto j
}
aP=0
bz:if Q<=aP{goto j
}
jG=int32(*_u8(a,uint32(c)))
if 1<uint32(jG){goto j
}
jH= *_i32(a,uint32(l1)+4048)
jI= *_i32(a,uint32(l1)+8)
gn=2
ct= *_i32(a,uint32(jH+jI*aP<<(uint(gn)%32)-4))
gp=l0+15984
W=0
bA:if base.B2i32(W==2)==0{goto bB
}
jO=int32(*_u8(a,uint32(ct)))
jP=int32(*_u8(a,uint32(jO)+uint32(_consts[49])))
aP=aP+jP
goto bz
bC:bP=int32(*_u8(a,uint32(c)))
if 1<uint32(bP){cn=bP
goto k
}
gQ=0
*_i64(a,uint32(b)+40)=gQ
*_i64(a,uint32(b)+32)=gQ
if l==0{goto s
}
aG=0
bD:if Q<=aG{goto s
}
iU= *_i32(a,uint32(l1)+4048)
iV= *_i32(a,uint32(l1)+8)
bQ= *_i32(a,uint32(iU+(aG-iV)<<2))
fm=l0+15984
S=0
bE:if S!=2{goto bF
}
i0=int32(*_u8(a,uint32(bQ)))
i1=int32(*_u8(a,uint32(i0)+uint32(_consts[46])))
aG=aG+i1
goto bD
ae:h7=int32(*_u16(a,uint32(aq)))
h8=h7+640
*_u16(a,uint32(aq))=uint16(h8)
be=be-1
aq=aq+2
goto ad
f:ie=0
*_u8(a,uint32(b)+79)=uint8(ie)
ef= -1
eg=8
ig=m.G0
J=ig-16
m.G0=J
*_i32(a,uint32(J)+12)=ef
*_i32(a,uint32(J)+8)=ef
ih=Fn27000(m,l1+4024,e,f,J+eg)
a=m.M
if ih!=0{goto bG
}
bH:m.G0=J+16
au=3
o=ag-au
p=ae-au
K=ar
bI:if K==4{goto bJ
}
eh=K+(ae^au)
if uint32(dG^l-dG)<uint32(eh){goto t
}
il= *_i32(a,uint32(b)+120)
if eh<=il{goto t
}
im= *_i32(a,uint32(l0)+484)
ei=im-e
aw=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
if ei<aw{goto bK
}
bi=aw
bL:ej=16
if bi<ej{goto bM
}
ek=ej
bN:in= *_i32(a,uint32(l1)+4048)
io= *_i32(a,uint32(l1)+8)
ip=base.B2i32(p== -1)
if p== -1{bj=0
goto u
}
el=1
if e&el==0{bj=el
goto u
}
bj=base.B2i32(1<uint32(aw))
u:em=p-l+1
ax=0
bO:if ax<ek{goto bP
}
t:ey=ag^au+K
if uint32(dH^n-dH)<uint32(ey){goto v
}
iq= *_i32(a,uint32(b)+116)
if ey<=iq{goto v
}
ir= *_i32(a,uint32(l0)+480)
ez=ir-f
az=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
if ez<az{goto bQ
}
bp=az
bR:eA=0
is=base.B2i32(o== -1)
if o== -1{bq=eA
goto w
}
eB=1
if f&eB==0{bq=eB
goto w
}
bq=base.B2i32(1<uint32(az))
w:if bp<16{goto bS
}
eC=16
bT:eD=o-n+1
aA=eA
bU:if aA<eC{goto bV
}
v:bv=2
o=o-bv
p=p-bv
K=K+bv
goto bI
af:bf=dX
goto ag
ah:as=dY
goto ai
aj:d0=4
goto ak
al:d1=4
goto am
an:d3=d2
goto ao
ap:d5=d4
goto aq
as:bh=bg
I=0
bW:if uint32(d3)<=uint32(I){goto bX
}
ia=Fn26984(m,l0,l1,f,e,l3,H,I,b+8,c,d,g,l9)
a=m.M
if H|I!=0{goto bY
}
d7=ia
bZ:bh=d7
I=I+d0
goto bW
bX:H=H+d1
bg=bh
goto ar
bY:d7=bh
goto bZ
at:ib=int32(*_u16(a,uint32(h)))
ic=ib|8
*_u16(a,uint32(h))=uint16(ic)
goto au
bG:ii= *_i32(a,uint32(l1)+4048)
ij= *_i32(a,uint32(l1)+8)
ik= *_i32(a,uint32(ii-ij<<2+-4))
Fn27004(m,ik,b+126,c,b+114,b+79,d,g,b+eg,l0+15016,4)
a=m.M
goto bH
a:bx=ap
b0:if 0<bx{goto b1
}
iF=int32(*_u8(a,uint32(c)))
bz=iF
b2:if ap<bz{goto b3
}
iI= *_i32(a,uint32(l0)+484)
e5=iI-e
e6=16
e7=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
if uint32(e6)<=uint32(e7){goto b4
}
bE=e7
b5:if e5<bE{goto b6
}
bF=bE
b7:iJ= *_i32(a,uint32(l0)+480)
e8=iJ-f
e9=16
fa=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
if uint32(e9)<=uint32(fa){goto b8
}
bG=fa
b9:if e8<bG{goto ca
}
bH=bG
cb:if bF<bH{goto cc
}
Q=bH
cd:if 0<=base.I32_extend8_s(aZ){goto bC
}
if l==0{goto i
}
aF=0
ce:if Q<=aF{goto i
}
iK=int32(*_u8(a,uint32(c)))
if 2<=uint32(iK){goto i
}
iL= *_i32(a,uint32(l1)+4048)
iM= *_i32(a,uint32(l1)+8)
fb=2
bI= *_i32(a,uint32(iL+(aF-iM)<<(uint(fb)%32)))
fc=l0+15984
R=0
cf:if base.B2i32(R==2)==0{goto cg
}
iS=int32(*_u8(a,uint32(bI)))
iT=int32(*_u8(a,uint32(iS)+uint32(_consts[46])))
aF=aF+iT
goto ce
b: *_u16(a,uint32(h))=uint16(N)
goto a
ch:iB=int32(*_u16(a,uint32(h)))
iC=int32(*_u8(a,uint32(b)+113))
if iC!=0{goto ci
}
eV=5
cj:N=iB|eV|80
goto b
ck:iz=int32(*_u16(a,uint32(h)))
iA=int32(*_u8(a,uint32(b)+113))
if iA!=0{goto cl
}
eR=3
cm:bw=iz|eR
*_u16(a,uint32(h))=uint16(bw)
eS=255
eT=av&eS
eU=0
if base.B2i32(eT!=eU)!=base.B2i32(L&eS!=eU){N=bw|48
goto b
}
if eT==0{goto a
}
if L&255==0{goto a
}
N=bw|64
goto b
cn:if(av|L)&255!=0{goto co
}
cp:eP=255
eQ=0
if base.B2i32(av&eP!=eQ)!=base.B2i32(L&eP!=eQ){goto cq
}
if av&255==0{goto a
}
if L&255==0{goto a
}
iy=int32(*_u16(a,uint32(h)))
N=iy|32
goto b
bJ:L=int32(*_u8(a,uint32(b)+115))
av=int32(*_u8(a,uint32(b)+114))
switch base.B2i32(h6&dW!=ar)+base.B2i32(h5&dW!=ar){case 0:goto cn
case 1:goto ck
default:goto ch
}
bK:bi=ei
goto bL
bM:ek=bi
goto bN
bP:ay=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
en= *_i32(a,uint32(in+io*p<<2+bj<<2+ax<<2))
eo=int32(*_u8(a,uint32(en)))
bk=int32(*_u8(a,uint32(eo)+uint32(_consts[46])))
if uint32(ay)<uint32(bk){goto cr
}
z=bk
cs:if uint32(aw)<16{goto ct
}
es=4
if uint32(z)<=uint32(es){goto cu
}
et=z
cv:bl=et
cw:bm=2
if uint32(ay)<uint32(bm){bo=bm
goto x
}
if uint32(bk)<uint32(ay){bo=bm
goto x
}
eu=int32(*_u8(a,uint32(eo)+uint32(_consts[49])))
if em<eu{goto cx
}
ev=eu
cy:bn=ev&65535
*_i32(a,uint32(b+120))=bn+(p^ -1)
ew=2
if uint32(bn)<=uint32(ew){goto cz
}
ex=bn
cA:bo=ex
x:Fn27004(m,en,b+126,c,b+114,b+79,d,g,b+8,l0+15016,bl*bo&65535)
a=m.M
ax=bl+ax
goto bO
cr:z=ay
goto cs
ct:ep=2
if uint32(z)<=uint32(ep){goto cB
}
eq=z
cC:if p== -1{goto cD
}
er=eq
cE:bl=er
goto cw
cB:eq=ep
goto cC
cD:er=z
goto cE
cu:et=es
goto cv
cx:ev=em
goto cy
cz:ex=ew
goto cA
bQ:bp=ez
goto bR
bS:eC=bp
goto bT
bV:aB=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
it= *_i32(a,uint32(l1)+4048)
iu= *_i32(a,uint32(l1)+8)
eE=2
eF= *_i32(a,uint32(it+iu*(aA+bq)<<(uint(eE)%32)+o<<(uint(eE)%32)))
eG=int32(*_u8(a,uint32(eF)))
br=int32(*_u8(a,uint32(eG)+uint32(_consts[49])))
if uint32(aB)<uint32(br){goto cF
}
A=br
cG:if uint32(az)<16{goto cH
}
eK=4
if uint32(A)<=uint32(eK){goto cI
}
eL=A
cJ:bs=eL
cK:bt=2
if uint32(aB)<uint32(bt){bu=bt
goto y
}
if uint32(br)<uint32(aB){bu=bt
goto y
}
eM=int32(*_u8(a,uint32(eG)+uint32(_consts[46])))
if eD<eM{goto cL
}
aC=eM
cM: *_i32(a,uint32(b+116))=aC+(o^ -1)
eN=2
if aC<=eN{goto cN
}
eO=aC
cO:bu=eO
y:Fn27004(m,eF,b+126,c,b+115,b+79,d,g,b+8,l0+15016,bs*bu)
a=m.M
aA=bs+aA
goto bU
cF:A=aB
goto cG
cH:eH=2
if uint32(A)<=uint32(eH){goto cP
}
eI=A
cQ:if o== -1{goto cR
}
eJ=eI
cS:bs=eJ
goto cK
cP:eI=eH
goto cQ
cR:eJ=A
goto cS
cI:eL=eK
goto cJ
cL:aC=eD
goto cM
cN:eO=eN
goto cO
co:iv=int32(*_u16(a,uint32(h)))
iw=iv|1
*_u16(a,uint32(h))=uint16(iw)
goto cp
cq:ix=int32(*_u16(a,uint32(h)))
N=ix|16
goto b
cl:eR=2
goto cm
ci:eV=4
goto cj
b1:aD=1
O=d
P=g
by=0
cT:if aD==bx{goto cU
}
eW=int32(*_u16(a,uint32(P)))
eX=P+2
iD=int32(*_u16(a,uint32(eX)))
if uint32(eW)<uint32(iD){goto cV
}
e0=by
cW:aD=aD+1
O=O+8
P=eX
by=e0
goto cT
cU:bx=by
goto b0
cV:eY=O+8
jX= *_i64(a,uint32(eY))
jY= *_i64(a,uint32(O))
*_i64(a,uint32(eY))=jY
*_i64(a,uint32(O))=jX
eZ=P+2
iE=int32(*_u16(a,uint32(eZ)))
*_u16(a,uint32(eZ))=uint16(eW)
*_u16(a,uint32(P))=uint16(iE)
e0=aD
goto cW
b3:B=ap
cX:bA=l3<<6+l5-8+B<<3
e1=0
aE=l3<<4+l6+2+B<<1
cY:bB=aE+2
bC=bA+8
bD=e1-1
if B+(0-bz)==bD{bz=B
goto b2
}
iG=int32(*_u16(a,uint32(aE)))
e2=int32(*_u16(a,uint32(aE-2)))
if uint32(iG)<=uint32(e2){bA=bC
e1=bD
aE=bB
goto cY
}
e3=bA+16
jZ= *_i64(a,uint32(e3))
j0= *_i64(a,uint32(bC))
*_i64(a,uint32(e3))=j0
*_i64(a,uint32(bC))=jZ
e4=bB-2
iH=int32(*_u16(a,uint32(e4)))
*_u16(a,uint32(e4))=uint16(e2)
*_u16(a,uint32(bB-4))=uint16(iH)
B=B-bD
goto cX
b4:bE=e6
goto b5
b6:bF=e5
goto b7
b8:bG=e9
goto b9
ca:bH=e8
goto cb
cc:Q=bF
goto cd
cg:fd=int32(*_i8(a,uint32(R+(bI+16))))
if fd<=0{goto z
}
fe=2
ff=bI+8+R<<(uint(fe)%32)
fg=int32(*_u16(a,uint32(ff)+2))
bJ= *_i32(a,uint32(fc+fd<<(uint(fe)%32)))
bK= *_i32(a,uint32(fc+l3<<(uint(fb)%32)))
iN=base.B2i32(bJ==bK)
if bJ==bK{goto cZ
}
bL=0-fg
c0:fh=int32(*_u16(a,uint32(ff)))
if bJ==bK{goto c1
}
bM=0-fh
c2:bN=int32(*_u8(a,uint32(c)))
bO=d
fi=bN+1
c3:fj=fi-1
if fj!=0{goto c4
}
fk=d+bN<<3
*_u16(a,uint32(fk)+2)=uint16(bL)
*_u16(a,uint32(fk))=uint16(bM)
fl=1
iP=2
*_u16(a,uint32(g+bN<<(uint(fl)%32)))=uint16(iP)
iQ=int32(*_u8(a,uint32(c)))
iR=iQ+fl
*_u8(a,uint32(c))=uint8(iR)
z:R=R+1
goto cf
cZ:bL=fg
goto c0
c1:bM=fh
goto c2
c4:iO= *_i32(a,uint32(bO))
if iO!=bL<<16|bM&65535{bO=bO+8
fi=fj
goto c3
}
goto z
k:co=0
fW=cn
q=d
c5:if uint32(fW&255)<=uint32(co){goto h
}
jt=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
fX=2
ju=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
jv= *_i32(a,uint32(l1)+4080)
fY=jt<<(uint(fX)%32)<<3
fZ=128
f0=jv-fY-fZ
cp=int32(*_i16(a,uint32(q)+2))
jw= *_i32(a,uint32(l1)+4084)
f1=fY+jw+fZ
if cp<f1{goto c6
}
f2=f1
c7:if cp<f0{goto c8
}
f3=f2
c9: *_u16(a,uint32(q)+2)=uint16(f3)
jx= *_i32(a,uint32(l1)+4088)
f4=ju<<(uint(fX)%32)<<3
f5=128
f6=jx-f4-f5
cq=int32(*_i16(a,uint32(q)))
jy= *_i32(a,uint32(l1)+4092)
f7=f4+jy+f5
if cq<f7{goto da
}
f8=f7
db:if cq<f6{goto dc
}
f9=f8
dd: *_u16(a,uint32(q))=uint16(f9)
aO=q+4
jz=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
ga=2
jA=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
jB= *_i32(a,uint32(l1)+4080)
gb=jz<<(uint(ga)%32)<<3
gc=128
gd=jB-gb-gc
cr=int32(*_i16(a,uint32(aO)+2))
jC= *_i32(a,uint32(l1)+4084)
ge=gb+jC+gc
if cr<ge{goto de
}
gf=ge
df:if cr<gd{goto dg
}
gg=gf
dh: *_u16(a,uint32(aO)+2)=uint16(gg)
jD= *_i32(a,uint32(l1)+4088)
gh=jA<<(uint(ga)%32)<<3
gi=128
gj=jD-gh-gi
cs=int32(*_i16(a,uint32(aO)))
jE= *_i32(a,uint32(l1)+4092)
gk=gh+jE+gi
if cs<gk{goto di
}
gl=gk
dj:if cs<gj{goto dk
}
gm=gl
dl: *_u16(a,uint32(aO))=uint16(gm)
jF=int32(*_u8(a,uint32(c)))
co=co+1
fW=jF
q=q+8
goto c5
s:if n==0{goto A
}
aH=0
dm:if Q<=aH{goto A
}
i2= *_i32(a,uint32(l1)+4048)
i3= *_i32(a,uint32(l1)+8)
b1= *_i32(a,uint32(i2+i3*aH<<2-4))
fx=l0+15984
U=0
dn:if U!=2{goto do
}
i8=int32(*_u8(a,uint32(b1)))
i9=int32(*_u8(a,uint32(i8)+uint32(_consts[49])))
aH=aH+i9
goto dm
bF:fn=2
bR=bQ+8+S<<(uint(fn)%32)
bS=int32(*_i8(a,uint32(S+(bQ+16))))
T=0
bT=b+126
bU=b+48
bV=b+80
dp:if T==8{goto dq
}
fo=int32(*_u8(a,uint32(bT)))
if bS&255!=fo{goto B
}
bW=T+(b+40)
fp= *_i32(a,uint32(bW))
if 1<fp{goto B
}
iW= *_i32(a,uint32(bR))
*_i32(a,uint32(bV+fp<<2))=iW
iX= *_i32(a,uint32(bW))
*_i32(a,uint32(bW))=iX+1
l:fw=8
T=T+4
bT=bT+1
bU=bU+fw
bV=bV+fw
goto dp
dq:S=S+1
goto bE
B:if bS<=0{goto l
}
bX=T+(b+32)
fq= *_i32(a,uint32(bX))
if 1<fq{goto l
}
fr=int32(*_u16(a,uint32(bR)))
bY=2
fs=bU+fq<<(uint(bY)%32)
ft=int32(*_u16(a,uint32(bR)+2))
bZ= *_i32(a,uint32(fm+bS<<(uint(fn)%32)))
b0= *_i32(a,uint32(fm+base.I32_extend8_s(fo)<<(uint(bY)%32)))
iY=base.B2i32(bZ==b0)
if bZ==b0{goto dr
}
fu=0-ft
ds: *_u16(a,uint32(fs+bY))=uint16(fu)
if bZ==b0{goto dt
}
fv=0-fr
du: *_u16(a,uint32(fs))=uint16(fv)
iZ= *_i32(a,uint32(bX))
*_i32(a,uint32(bX))=iZ+1
goto l
dr:fu=ft
goto ds
dt:fv=fr
goto du
A:aI=0
cc=b+48
aJ=b+16
cd=b+80
dv:if aI!=2{goto dw
}
if bP!=0{goto dx
}
fL=0
aL=fL
cg=fL
dy:if aL==16{cn=cg
goto k
}
fM=3
fN=b+16+aL
ja= *_i32(a,uint32(fN))
*_i32(a,uint32(d+cg&255<<(uint(fM)%32)))=ja
jb=int32(*_u8(a,uint32(c)))
jc= *_i32(a,uint32(fN+4))
*_i32(a,uint32(d+jb<<(uint(fM)%32))+4)=jc
jd=int32(*_u8(a,uint32(c)))
fO=1
je=2
*_u16(a,uint32(g+jd<<(uint(fO)%32)))=uint16(je)
jf=int32(*_u8(a,uint32(c)))
fP=jf+fO
*_u8(a,uint32(c))=uint8(fP)
aL=aL+8
cg=fP
goto dy
do:fy=2
b2=b1+8+U<<(uint(fy)%32)
b3=int32(*_i8(a,uint32(U+(b1+16))))
V=0
b4=b+126
b5=b+48
b6=b+80
dz:if V==8{goto dA
}
fz=int32(*_u8(a,uint32(b4)))
if b3&255!=fz{goto C
}
b7=V+(b+40)
fA= *_i32(a,uint32(b7))
if 1<fA{goto C
}
i4= *_i32(a,uint32(b2))
*_i32(a,uint32(b6+fA<<2))=i4
i5= *_i32(a,uint32(b7))
*_i32(a,uint32(b7))=i5+1
m:fH=8
V=V+4
b4=b4+1
b5=b5+fH
b6=b6+fH
goto dz
dA:U=U+1
goto dn
C:if b3<=0{goto m
}
b8=V+(b+32)
fB= *_i32(a,uint32(b8))
if 1<fB{goto m
}
fC=int32(*_u16(a,uint32(b2)))
b9=2
fD=b5+fB<<(uint(b9)%32)
fE=int32(*_u16(a,uint32(b2)+2))
ca= *_i32(a,uint32(fx+b3<<(uint(fy)%32)))
cb= *_i32(a,uint32(fx+base.I32_extend8_s(fz)<<(uint(b9)%32)))
i6=base.B2i32(ca==cb)
if ca==cb{goto dB
}
fF=0-fE
dC: *_u16(a,uint32(fD+b9))=uint16(fF)
if ca==cb{goto dD
}
fG=0-fC
dE: *_u16(a,uint32(fD))=uint16(fG)
i7= *_i32(a,uint32(b8))
*_i32(a,uint32(b8))=i7+1
goto m
dB:fF=fE
goto dC
dD:fG=fC
goto dE
dx:fS= *_i32(a,uint32(b)+20)
fT= *_i32(a,uint32(b)+16)
jk= *_i32(a,uint32(d))
if fT!=jk{goto D
}
jl= *_i32(a,uint32(d)+4)
if fS!=jl{goto D
}
jm= *_i32(a,uint32(b)+24)
*_i32(a,uint32(d)+8)=jm
jn=int32(*_u8(a,uint32(c)))
jo= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d+jn<<3)+4)=jo
dF:jq=int32(*_u8(a,uint32(c)))
fU=1
jr=2
*_u16(a,uint32(g+jq<<(uint(fU)%32)))=uint16(jr)
js=int32(*_u8(a,uint32(c)))
fV=js+fU
*_u8(a,uint32(c))=uint8(fV)
cn=fV
goto k
dG:ch=cd
ci=aJ
cj=aK
dH:if cj!=0{goto dI
}
jh= *_i32(a,uint32(b+32+ce))
aM=0
aN=aJ+aK<<3
ck=cc
dJ:fQ=aM+aK
if base.B2i32(aM<jh)&base.B2i32(uint32(fQ)<2)!=0{goto dK
}
cl=fQ
cm=aN
dL:if base.B2i32(1<uint32(cl))==0{goto dM
}
fR=8
aI=aI+1
cc=cc+fR
aJ=aJ+4
cd=cd+fR
goto dv
dw:fI=2
ce=aI<<(uint(fI)%32)
fJ= *_i32(a,uint32(ce+(b+40)))
fK=0
if fK<fJ{goto dN
}
cf=fK
dO:if 2<=cf{goto dP
}
aK=cf
dQ:goto dG
dN:cf=fJ
goto dO
dP:aK=fI
goto dQ
dI:jg= *_i32(a,uint32(ch))
*_i32(a,uint32(ci))=jg
ch=ch+4
ci=ci+8
cj=cj-1
goto dH
dK:ji= *_i32(a,uint32(ck))
*_i32(a,uint32(aN))=ji
aM=aM+1
aN=aN+8
ck=ck+4
goto dJ
dM:jj= *_i32(a,uint32(b+8+ce))
*_i32(a,uint32(cm))=jj
cl=cl+1
cm=cm+8
goto dL
D: *_i32(a,uint32(d)+8)=fT
jp=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(d+jp<<3)+4)=fS
goto dF
c6:f2=cp
goto c7
c8:f3=f0
goto c9
da:f8=cq
goto db
dc:f9=f6
goto dd
de:gf=cr
goto df
dg:gg=gd
goto dh
di:gl=cs
goto dj
dk:gm=gj
goto dl
j:C=d
cA=0
dR:X=int32(*_u8(a,uint32(c)))
if uint32(X)<=uint32(cA){goto dS
}
jR=int32(*_u8(a,uint32(l1)+uint32(_consts[36])))
gD=2
jS=int32(*_u8(a,uint32(l1)+uint32(_consts[37])))
jT= *_i32(a,uint32(l1)+4080)
gE=jR<<(uint(gD)%32)<<3
gF=128
gG=jT-gE-gF
cH=int32(*_i16(a,uint32(C)+2))
jU= *_i32(a,uint32(l1)+4084)
gH=gE+jU+gF
if cH<gH{goto dT
}
gI=gH
dU:if cH<gG{goto dV
}
gJ=gI
dW: *_u16(a,uint32(C)+2)=uint16(gJ)
jV= *_i32(a,uint32(l1)+4088)
gK=jS<<(uint(gD)%32)<<3
gL=128
gM=jV-gK-gL
cI=int32(*_i16(a,uint32(C)))
jW= *_i32(a,uint32(l1)+4092)
gN=gK+jW+gL
if cI<gN{goto dX
}
gO=gN
dY:if cI<gM{goto dZ
}
gP=gO
d0: *_u16(a,uint32(C))=uint16(gP)
C=C+8
cA=cA+1
goto dR
bB:gq=int32(*_i8(a,uint32(W+(ct+16))))
if gq<=0{goto E
}
gr=2
gs=ct+8+W<<(uint(gr)%32)
gt=int32(*_u16(a,uint32(gs)+2))
cu= *_i32(a,uint32(gp+gq<<(uint(gr)%32)))
cv= *_i32(a,uint32(gp+l3<<(uint(gn)%32)))
jJ=base.B2i32(cu==cv)
if cu==cv{goto d1
}
cw=0-gt
d2:gu=int32(*_u16(a,uint32(gs)))
if cu==cv{goto d3
}
cx=0-gu
d4:cy=int32(*_u8(a,uint32(c)))
cz=d
gv=cy+1
d5:gw=gv-1
if gw!=0{goto d6
}
gx=d+cy<<3
*_u16(a,uint32(gx)+2)=uint16(cw)
*_u16(a,uint32(gx))=uint16(cx)
gy=1
jL=2
*_u16(a,uint32(g+cy<<(uint(gy)%32)))=uint16(jL)
jM=int32(*_u8(a,uint32(c)))
jN=jM+gy
*_u8(a,uint32(c))=uint8(jN)
E:W=W+1
goto bA
d1:cw=gt
goto d2
d3:cx=gu
goto d4
d6:jK= *_i32(a,uint32(cz))
if jK!=cw<<16|cx&65535{cz=cz+8
gv=gw
goto d5
}
goto E
dS:if l7==0{goto h
}
cB=2
if uint32(X)<=uint32(cB){goto d7
}
gz=X
d8:cC=l7+l3<<3+X<<(uint(cB)%32)
cD=gz-X
d9:if cD!=0{goto ea
}
cE=0
cF=d
cG=l3<<3+l7
eb:gA=2
gB=int32(*_u8(a,uint32(c)))
if uint32(gA)<=uint32(gB){goto ec
}
gC=gB
ed:if uint32(gC)<=uint32(cE){goto h
}
jQ= *_i32(a,uint32(cF))
*_i32(a,uint32(cG))=jQ
cE=cE+1
cF=cF+8
cG=cG+4
goto eb
d7:gz=cB
goto d8
ea: *_i32(a,uint32(cC))=E
cC=cC+4
cD=cD-1
goto d9
ec:gC=gA
goto ed
dT:gI=cH
goto dU
dV:gJ=gG
goto dW
dX:gO=cI
goto dY
dZ:gP=gM
goto d0
}
func Fn29520(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var eu,m6,e,f,aR,ev,aS,ew,aT,ex,ey,ez,eA,g,eB,aU int32
var eC,eD,eE,m7,eF,m8,h,aV,eG,aW,eH,aX,eI,eJ,eK,eL int32
var i,eM,aY,eN,eO,eP,m9,eQ,j,aZ,a0,a1,a2,k,a3,eR int32
var a4,eS,a5,eT,eU,eV,eW,l,eX,a6,eY,eZ,e0,na,e1,n int32
var a7,a8,a9,ba,o,bb,e2,bc,e3,bd,e4,e5,e6,e7,p,e8 int32
var be,e9,fa,fb,nb,fc,fd,bf,fe,bg,ff,fg,fh,fi,q,fj int32
var bh,fk,fl,fm,nc,fn,r,bi,bj,nd,ne,fo,fp,bk,fq,bl int32
var fr,fs,ft,fu,s,fv,bm,fw,fx,fy,nf,fz,t,bn,fA,bo int32
var fB,bp,fC,fD,fE,fF,u,fG,bq,fH,fI,fJ,ng,fK,br,c int32
var bs,bt,fL,fM,bu,fN,bv,fO,fP,fQ,fR,v,fS,bw,fT,fU int32
var fV,nh,fW,fX,bx,fY,by,fZ,f0,f1,f2,w,f3,bz,f4,f5 int32
var f6,ni,f7,x,bA,f8,bB,f9,bC,ga,gb,gc,gd,y,ge,bD int32
var gf,gg,gh,nj,gi,z,bE,gj,bF,gk,bG,gl,gm,gn,gp,A int32
var gq,bH,gr,gs,gt,nk,gu,bI,bJ,bK,B,C,gv,gw,bL,gx int32
var bM,gy,gz,gA,gB,D,gC,bN,gD,gE,gF,nl,gG,gH,bO,gI int32
var bP,gJ,gK,gL,gM,E,gN,bQ,gO,gP,gQ,nm,gR,gS,bR,gT int32
var bS,gU,gV,gW,gX,F,gY,bT,gZ,g0,g1,nn,g2,g3,b,bU int32
var bV,bW,bX,g4,bY,g5,bZ,g6,g7,g8,g9,G,ha,b0,hb,hc int32
var hd,no,he,hf,hg,hh,b1,hi,b2,hj,hk,hl,hm,H,hn,b3 int32
var ho,hp,hq,np,hr,nq,I,hs,nr,b4,b5,b6,J,b7,ht,b8 int32
var hu,b9,hv,hw,hx,hy,K,hz,ca,hA,hB,hC,ns,hD,L,cb int32
var N,cc,cd,ce,cf,cg,O,ch,ci,cj,nt,nu,hE,hF,ck,hG int32
var cl,cm,hH,hI,hJ,hK,P,hL,cn,hM,hN,hO,nv,nw,hP,hQ int32
var co,d,cp,nx,ny,hR,Q,cq,hS,cr,hT,cs,ct,hU,hV,hW int32
var hX,R,hY,cu,hZ,h0,h1,nz,nA,h2,h3,h4,cv,h5,cw,h6 int32
var h7,h8,h9,S,ia,cx,ib,ic,id,nB,ie,T,cy,ig,cz,ih int32
var cA,ii,ij,ik,il,U,im,cB,in,io,ip,nC,iq,ir,cC,is int32
var cD,it,iu,iv,iw,V,ix,cE,iy,iz,iA,nD,iB,W,cF,X int32
var cG,iC,cH,iD,cI,iE,iF,iG,iH,Y,iI,cJ,iJ,iK,iL,nE int32
var iM,nF,Z,cK,cL,cM,cN,aa,cO,iN,cP,iO,cQ,iP,iQ,iR int32
var iS,ab,iT,cR,iU,iV,iW,nG,iX,ac,cS,cT,cU,cV,ad,cW int32
var iY,cX,iZ,cY,i0,i1,i2,i3,ae,i4,cZ,i5,i6,i7,nH,i8 int32
var c0,c1,c2,af,c3,i9,c4,ja,c5,jb,jc,jd,je,ag,jf,c6 int32
var jg,jh,ji,nI,jj,c7,c8,c9,ah,da,jk,db,jl,dc,jm,jn int32
var jo,jp,ai,jq,dd,jr,js,jt,nJ,ju,aj,de,ak,df,al,dg int32
var am,dh,an,di,ao,dj,ap,dk,aq,dl,dm,nK,jv,dn,jw,do int32
var jx,jy,jz,jA,ar,jB,dp,jC,jD,jE,nL,jF,as,dq,dr,ds int32
var jG,dt,jH,du,jI,jJ,jK,jL,at,jM,dv,jN,jO,jP,nM,jQ int32
var jR,dw,jS,dx,jT,jU,jV,jW,au,jX,dy,jY,jZ,j0,nN,j1 int32
var av,dz,aw,dA,ax,dB,ay,dC,az,dD,j2,dE,j3,dF,j4,j5 int32
var j6,j7,aA,j8,dG,j9,ka,kb,nO,kc,kd,dH,ke,dI,kf,kg int32
var kh,ki,aB,kj,dJ,kk,kl,km,nP,kn,ko,dK,kp,dL,kq,kr int32
var ks,kt,aC,ku,dM,kv,kw,kx,nQ,ky,kz,dN,kA,dO,kB,kC int32
var kD,kE,aD,kF,dP,kG,kH,kI,nR,kJ,kK,dQ,kL,dR,kM,kN int32
var kO,kP,aE,kQ,dS,kR,kS,kT,nS,kU,kV,dT,kW,dU,kX,kY int32
var kZ,k0,aF,k1,dV,k2,k3,k4,nT,k5,k6,dW,k7,dX,k8,k9 int32
var la,lb,aG,lc,dY,ld,le,lf,nU,lg,lh,dZ,li,d0,lj,lk int32
var ll,lm,aH,ln,d1,lo,lp,lq,nV,lr,ls,d2,lt,d3,lu,lv int32
var lw,lx,aI,ly,d4,lz,lA,lB,nW,lC,lD,d5,lE,d6,lF,lG int32
var lH,lI,aJ,lJ,d7,lK,lL,lM,nX,lN,lO,d8,lP,d9,lQ,lR int32
var lS,lT,aK,lU,ea,lV,lW,lX,nY,lY,lZ,eb,l3,ec,l4,l5 int32
var l6,l7,aL,l8,ed,l9,ma,mb,nZ,mc,md,ee,me,ef,mf,mg int32
var mh,mi,aM,mj,eg,mk,ml,mm,n0,mn,mo,eh,mp,ei,mq,mr int32
var ms,mt,aN,mu,ej,mv,mw,mx,n1,my,mz,ek,mA,el,mB,mC int32
var mD,mE,aO,mF,em,mG,mH,mI,n2,mJ,mK,en,mL,eo,mM,mN int32
var mO,mP,aP,mQ,ep,mR,mS,mT,n3,mU,mV,eq,mW,er,mX,mY int32
var mZ,m0,aQ,m1,es,m2,m3,m4,n4,m5 int32
var et int64
eu=0
m6=m.G0
e=m6-32
m.G0=e
f=eu
aR=l1
for{if f!=440{ev=0
aS=f+(l2+13618)
ew=ev
aT=ev
for{ex=4
ey=int32(*_u16(a,uint32(aS)))
ez= -32768-ey
eA=(ez-ew)&65535
if uint32(eA)<=uint32(ex){g=ex
}else{g=eA
}
if 32767<=uint32(g){eB=32767
}else{eB=g
}
if g!=0{aU=eB
}else{aU=1
}
eC=14-(base.I32_clz(aU)^31)
eD=255
eE=int32(uint32(aU<<(uint(eC)%32)<<8+16384)>>15)
m7=int32(*_u16(a,uint32((int32(uint32(eD-eE)>>23)|eE)&eD<<1)+uint32(_consts[50])))
eF=2
*_i32(a,uint32(aR+aT<<(uint(eF)%32)))=eC<<9+m7
if ey!=0{aS=aS+eF
ew=ez
aT=aT+1
continue
}
break
break
}
f=f+22
aR=aR+40
continue
}
break
break
}
m8= *_i32(a,uint32(l0)+24)
if m8!=0{h=0
aV=l1+15520
for{if h==18{break
}
eG=0
aW=h+(l2+11852)
eH=eG
aX=eG
for{eI=4
eJ=int32(*_u16(a,uint32(aW)))
eK= -32768-eJ
eL=(eK-eH)&65535
if uint32(eL)<=uint32(eI){i=eI
}else{i=eL
}
if 32767<=uint32(i){eM=32767
}else{eM=i
}
if i!=0{aY=eM
}else{aY=1
}
eN=14-(base.I32_clz(aY)^31)
eO=255
eP=int32(uint32(aY<<(uint(eN)%32)<<8+16384)>>15)
m9=int32(*_u16(a,uint32((int32(uint32(eO-eP)>>23)|eP)&eO<<1)+uint32(_consts[50])))
eQ=2
*_i32(a,uint32(aV+aX<<(uint(eQ)%32)))=eN<<9+m9
if eJ!=0{aW=aW+eQ
eH=eK
aX=aX+1
continue
}
break
break
}
h=h+6
aV=aV+8
continue
break
}
}else{et=0
*_i64(a,uint32(l1)+uint32(_consts[51]))=et
*_i64(a,uint32(l1)+uint32(_consts[52]))=et
*_i64(a,uint32(l1)+uint32(_consts[53]))=et
}
j=0
aZ=l1+19024
for{if j==18{break
}
mV=0
eq=j+(l2+11870)
mW=mV
er=mV
for{mX=4
mY=int32(*_u16(a,uint32(eq)))
mZ= -32768-mY
m0=(mZ-mW)&65535
if uint32(m0)<=uint32(mX){aQ=mX
}else{aQ=m0
}
if 32767<=uint32(aQ){m1=32767
}else{m1=aQ
}
if aQ!=0{es=m1
}else{es=1
}
m2=14-(base.I32_clz(es)^31)
m3=255
m4=int32(uint32(es<<(uint(m2)%32)<<8+16384)>>15)
n4=int32(*_u16(a,uint32((int32(uint32(m3-m4)>>23)|m4)&m3<<1)+uint32(_consts[50])))
m5=2
*_i32(a,uint32(aZ+er<<(uint(m5)%32)))=m2<<9+n4
if mY!=0{eq=eq+m5
mW=mZ
er=er+1
continue
}
break
break
}
j=j+6
aZ=aZ+8
continue
break
}
a0=l2+14186
a1=eu
a2=l1+1008
for{if a1!=5{k=0
a3=a2
for{if k!=140{eR=0
a4=k+a0
eS=eR
a5=eR
for{eT=4
eU=int32(*_u16(a,uint32(a4)))
eV= -32768-eU
eW=(eV-eS)&65535
if uint32(eW)<=uint32(eT){l=eT
}else{l=eW
}
if 32767<=uint32(l){eX=32767
}else{eX=l
}
if l!=0{a6=eX
}else{a6=1
}
eY=14-(base.I32_clz(a6)^31)
eZ=255
e0=int32(uint32(a6<<(uint(eY)%32)<<8+16384)>>15)
na=int32(*_u16(a,uint32((int32(uint32(eZ-e0)>>23)|e0)&eZ<<1)+uint32(_consts[50])))
e1=2
*_i32(a,uint32(a3+a5<<(uint(e1)%32)))=eY<<9+na
if eU!=0{a4=a4+e1
eS=eV
a5=a5+1
continue
}
break
break
}
k=k+28
a3=a3+52
continue
}
break
break
}
a0=a0+140
a1=a1+1
a2=a2+676
continue
}
break
break
}
n=0
a7=l1+800
for{if n==112{break
}
mK=0
en=n+(l2+12726)
mL=mK
eo=mK
for{mM=4
mN=int32(*_u16(a,uint32(en)))
mO= -32768-mN
mP=(mO-mL)&65535
if uint32(mP)<=uint32(mM){aP=mM
}else{aP=mP
}
if 32767<=uint32(aP){mQ=32767
}else{mQ=aP
}
if aP!=0{ep=mQ
}else{ep=1
}
mR=14-(base.I32_clz(ep)^31)
mS=255
mT=int32(uint32(ep<<(uint(mR)%32)<<8+16384)>>15)
n3=int32(*_u16(a,uint32((int32(uint32(mS-mT)>>23)|mT)&mS<<1)+uint32(_consts[50])))
mU=2
*_i32(a,uint32(a7+eo<<(uint(mU)%32)))=mR<<9+n3
if mN!=0{en=en+mU
mL=mO
eo=eo+1
continue
}
break
break
}
n=n+28
a7=a7+52
continue
break
}
a8=l2+12838
a9=0
ba=l1+9796
for{if a9!=2{o=0
bb=ba
for{if o!=390{e2=0
bc=o+a8
e3=e2
bd=e2
for{e4=4
e5=int32(*_u16(a,uint32(bc)))
e6= -32768-e5
e7=(e6-e3)&65535
if uint32(e7)<=uint32(e4){p=e4
}else{p=e7
}
if 32767<=uint32(p){e8=32767
}else{e8=p
}
if p!=0{be=e8
}else{be=1
}
e9=14-(base.I32_clz(be)^31)
fa=255
fb=int32(uint32(be<<(uint(e9)%32)<<8+16384)>>15)
nb=int32(*_u16(a,uint32((int32(uint32(fa-fb)>>23)|fb)&fa<<1)+uint32(_consts[50])))
fc=2
*_i32(a,uint32(bb+bd<<(uint(fc)%32)))=e9<<9+nb
if e5!=0{bc=bc+fc
e3=e6
bd=bd+1
continue
}
break
break
}
o=o+30
bb=bb+56
continue
}
break
break
}
a8=a8+390
a9=a9+1
ba=ba+728
continue
}
break
break
}
fd=0
bf=l2+12694
fe=fd
bg=fd
for{ff=4
fg=int32(*_u16(a,uint32(bf)))
fh= -32768-fg
fi=(fh-fe)&65535
if uint32(fi)<=uint32(ff){q=ff
}else{q=fi
}
if 32767<=uint32(q){fj=32767
}else{fj=q
}
if q!=0{bh=fj
}else{bh=1
}
fk=14-(base.I32_clz(bh)^31)
fl=255
fm=int32(uint32(bh<<(uint(fk)%32)<<8+16384)>>15)
nc=int32(*_u16(a,uint32((int32(uint32(fl-fm)>>23)|fm)&fl<<1)+uint32(_consts[50])))
fn=2
*_i32(a,uint32(l1+11428+bg<<(uint(fn)%32)))=fk<<9+nc
if fg!=0{bf=bf+fn
fe=fh
bg=bg+1
continue
}
break
break
}
r=0
bi=l2+12562
bj=l1+11252
for{if r==22{break
}
nd= *_i32(a,uint32(l0)+uint32(_consts[45]))
ne=int32(*_u8(a,uint32(nd)+60))
if ne==0{}else{fo=int32(1)<<(uint(r)%32)
if fo&2033663==0{}else{if fo&3083263==0{}else{fp=0
bk=bi
fq=fp
bl=fp
for{fr=4
fs=int32(*_u16(a,uint32(bk)))
ft= -32768-fs
fu=(ft-fq)&65535
if uint32(fu)<=uint32(fr){s=fr
}else{s=fu
}
if 32767<=uint32(s){fv=32767
}else{fv=s
}
if s!=0{bm=fv
}else{bm=1
}
fw=14-(base.I32_clz(bm)^31)
fx=255
fy=int32(uint32(bm<<(uint(fw)%32)<<8+16384)>>15)
nf=int32(*_u16(a,uint32((int32(uint32(fx-fy)>>23)|fy)&fx<<1)+uint32(_consts[50])))
fz=2
*_i32(a,uint32(bj+bl<<(uint(fz)%32)))=fw<<9+nf
if fs!=0{bk=bk+fz
fq=ft
bl=bl+1
continue
}
break
break
}
}
}
}
r=r+1
bi=bi+6
bj=bj+8
continue
break
}
t=0
bn=l1+18832
for{if t!=128{fA=0
bo=t+(l2+14058)
fB=fA
bp=fA
for{fC=4
fD=int32(*_u16(a,uint32(bo)))
fE= -32768-fD
fF=(fE-fB)&65535
if uint32(fF)<=uint32(fC){u=fC
}else{u=fF
}
if 32767<=uint32(u){fG=32767
}else{fG=u
}
if u!=0{bq=fG
}else{bq=1
}
fH=14-(base.I32_clz(bq)^31)
fI=255
fJ=int32(uint32(bq<<(uint(fH)%32)<<8+16384)>>15)
ng=int32(*_u16(a,uint32((int32(uint32(fI-fJ)>>23)|fJ)&fI<<1)+uint32(_consts[50])))
fK=2
*_i32(a,uint32(bn+bp<<(uint(fK)%32)))=fH<<9+ng
if fD!=0{bo=bo+fK
fB=fE
bp=bp+1
continue
}
break
break
}
t=t+8
bn=bn+12
continue
}
break
break
}
br=l2+11204
c=0
bs=l1+15336
for{if c==7{break
}
bt=0
fL=c*28
fM=c<<4
bu=l2+9720+fM
fN=bt
bv=bt
for{fO=4
fP=int32(*_u16(a,uint32(bu)))
fQ= -32768-fP
fR=(fQ-fN)&65535
if uint32(fR)<=uint32(fO){v=fO
}else{v=fR
}
if 32767<=uint32(v){fS=32767
}else{fS=v
}
if v!=0{bw=fS
}else{bw=1
}
fT=14-(base.I32_clz(bw)^31)
fU=255
fV=int32(uint32(bw<<(uint(fT)%32)<<8+16384)>>15)
nh=int32(*_u16(a,uint32((int32(uint32(fU-fV)>>23)|fV)&fU<<1)+uint32(_consts[50])))
fW=2
*_i32(a,uint32(l1+12704+fL+bv<<(uint(fW)%32)))=fT<<9+nh
if fP!=0{bu=bu+fW
fN=fQ
bv=bv+1
continue
}
break
break
}
fX=0
bx=fM+(l2+9832)
fY=fX
by=fX
for{fZ=4
f0=int32(*_u16(a,uint32(bx)))
f1= -32768-f0
f2=(f1-fY)&65535
if uint32(f2)<=uint32(fZ){w=fZ
}else{w=f2
}
if 32767<=uint32(w){f3=32767
}else{f3=w
}
if w!=0{bz=f3
}else{bz=1
}
f4=14-(base.I32_clz(bz)^31)
f5=255
f6=int32(uint32(bz<<(uint(f4)%32)<<8+16384)>>15)
ni=int32(*_u16(a,uint32((int32(uint32(f5-f6)>>23)|f6)&f5<<1)+uint32(_consts[50])))
f7=2
*_i32(a,uint32(fL+(l1+12900)+by<<(uint(f7)%32)))=f4<<9+ni
if f0!=0{bx=bx+f7
fY=f1
by=by+1
continue
}
break
break
}
x=bt
bA=bs
for{if x!=18{f8=0
bB=x+br
f9=f8
bC=f8
for{ga=4
gb=int32(*_u16(a,uint32(bB)))
gc= -32768-gb
gd=(gc-f9)&65535
if uint32(gd)<=uint32(ga){y=ga
}else{y=gd
}
if 32767<=uint32(y){ge=32767
}else{ge=y
}
if y!=0{bD=ge
}else{bD=1
}
gf=14-(base.I32_clz(bD)^31)
gg=255
gh=int32(uint32(bD<<(uint(gf)%32)<<8+16384)>>15)
nj=int32(*_u16(a,uint32((int32(uint32(gg-gh)>>23)|gh)&gg<<1)+uint32(_consts[50])))
gi=2
*_i32(a,uint32(bA+bC<<(uint(gi)%32)))=gf<<9+nj
if gb!=0{bB=bB+gi
f9=gc
bC=bC+1
continue
}
break
break
}
x=x+6
bA=bA+8
continue
}
break
break
}
br=br+18
c=c+1
bs=bs+24
continue
break
}
z=0
bE=l1+15504
for{if z!=12{gj=0
bF=z+(l2+11330)
gk=gj
bG=gj
for{gl=4
gm=int32(*_u16(a,uint32(bF)))
gn= -32768-gm
gp=(gn-gk)&65535
if uint32(gp)<=uint32(gl){A=gl
}else{A=gp
}
if 32767<=uint32(A){gq=32767
}else{gq=A
}
if A!=0{bH=gq
}else{bH=1
}
gr=14-(base.I32_clz(bH)^31)
gs=255
gt=int32(uint32(bH<<(uint(gr)%32)<<8+16384)>>15)
nk=int32(*_u16(a,uint32((int32(uint32(gs-gt)>>23)|gt)&gs<<1)+uint32(_consts[50])))
gu=2
*_i32(a,uint32(bE+bG<<(uint(gu)%32)))=gr<<9+nk
if gm!=0{bF=bF+gu
gk=gn
bG=bG+1
continue
}
break
break
}
z=z+6
bE=bE+8
continue
}
break
break
}
bI=l1
bJ=0
bK=l2+9944
for{if bJ!=7{B=0
C=bK
for{if B!=160{gv=B+bI
gw=0
bL=C
gx=gw
bM=gw
for{gy=4
gz=int32(*_u16(a,uint32(bL)))
gA= -32768-gz
gB=(gA-gx)&65535
if uint32(gB)<=uint32(gy){D=gy
}else{D=gB
}
if 32767<=uint32(D){gC=32767
}else{gC=D
}
if D!=0{bN=gC
}else{bN=1
}
gD=14-(base.I32_clz(bN)^31)
gE=255
gF=int32(uint32(bN<<(uint(gD)%32)<<8+16384)>>15)
nl=int32(*_u16(a,uint32((int32(uint32(gE-gF)>>23)|gF)&gE<<1)+uint32(_consts[50])))
gG=2
*_i32(a,uint32(gv+13096+bM<<(uint(gG)%32)))=gD<<9+nl
if gz!=0{bL=bL+gG
gx=gA
bM=bM+1
continue
}
break
break
}
gH=0
bO=C+630
gI=gH
bP=gH
for{gJ=4
gK=int32(*_u16(a,uint32(bO)))
gL= -32768-gK
gM=(gL-gI)&65535
if uint32(gM)<=uint32(gJ){E=gJ
}else{E=gM
}
if 32767<=uint32(E){gN=32767
}else{gN=E
}
if E!=0{bQ=gN
}else{bQ=1
}
gO=14-(base.I32_clz(bQ)^31)
gP=255
gQ=int32(uint32(bQ<<(uint(gO)%32)<<8+16384)>>15)
nm=int32(*_u16(a,uint32((int32(uint32(gP-gQ)>>23)|gQ)&gP<<1)+uint32(_consts[50])))
gR=2
*_i32(a,uint32(gv+14216+bP<<(uint(gR)%32)))=gO<<9+nm
if gK!=0{bO=bO+gR
gI=gL
bP=bP+1
continue
}
break
break
}
B=B+32
C=C+18
continue
}
break
break
}
bI=bI+160
bJ=bJ+1
bK=bK+90
continue
}
break
break
}
gS=0
bR=l2+21018
gT=gS
bS=gS
for{gU=4
gV=int32(*_u16(a,uint32(bR)))
gW= -32768-gV
gX=(gW-gT)&65535
if uint32(gX)<=uint32(gU){F=gU
}else{F=gX
}
if 32767<=uint32(F){gY=32767
}else{gY=F
}
if F!=0{bT=gY
}else{bT=1
}
gZ=14-(base.I32_clz(bT)^31)
g0=255
g1=int32(uint32(bT<<(uint(gZ)%32)<<8+16384)>>15)
nn=int32(*_u16(a,uint32((int32(uint32(g0-g1)>>23)|g1)&g0<<1)+uint32(_consts[50])))
g2=2
*_i32(a,uint32(e+bS<<(uint(g2)%32)))=gZ<<9+nn
if gV!=0{bR=bR+g2
gT=gW
bS=bS+1
continue
}
break
break
}
g3=l1+11672
b=0
bU=g3
for{if b==8{break
}
bV=g3+b<<7
bW=b+1
bX=int32(uint32(bW*11)>>5)
if bX==0{base.MemoryFill(m,bV,int32(0),int32(64))
}else{g4=0
bY=l2+20968+b*34
g5=g4
bZ=g4
for{g6=4
g7=int32(*_u16(a,uint32(bY)))
g8= -32768-g7
g9=(g8-g5)&65535
if uint32(g9)<=uint32(g6){G=g6
}else{G=g9
}
if 32767<=uint32(G){ha=32767
}else{ha=G
}
if G!=0{b0=ha
}else{b0=1
}
hb=14-(base.I32_clz(b0)^31)
hc=255
hd=int32(uint32(b0<<(uint(hb)%32)<<8+16384)>>15)
no=int32(*_u16(a,uint32((int32(uint32(hc-hd)>>23)|hd)&hc<<1)+uint32(_consts[50])))
he=2
*_i32(a,uint32(bV+bZ<<(uint(he)%32)))=hb<<9+no
if g7!=0{bY=bY+he
g5=g8
bZ=bZ+1
continue
}
break
break
}
}
hf=bV- -64
hg=bX*-3+bW
if hg==0{base.MemoryFill(m,hf,int32(0),int32(64))
}else{hh=0
b1=l2+20934+hg*102+bX*34
hi=hh
b2=hh
for{hj=4
hk=int32(*_u16(a,uint32(b1)))
hl= -32768-hk
hm=(hl-hi)&65535
if uint32(hm)<=uint32(hj){H=hj
}else{H=hm
}
if 32767<=uint32(H){hn=32767
}else{hn=H
}
if H!=0{b3=hn
}else{b3=1
}
ho=14-(base.I32_clz(b3)^31)
hp=255
hq=int32(uint32(b3<<(uint(ho)%32)<<8+16384)>>15)
np=int32(*_u16(a,uint32((int32(uint32(hp-hq)>>23)|hq)&hp<<1)+uint32(_consts[50])))
hr=2
*_i32(a,uint32(hf+b2<<(uint(hr)%32)))=ho<<9+np
if hk!=0{b1=b1+hr
hi=hl
b2=b2+1
continue
}
break
break
}
}
nq= *_i32(a,uint32(e+b<<2))
I=0
for{if I==64{break
}
hs=I+bU
nr= *_i32(a,uint32(hs))
*_i32(a,uint32(hs))=nr+nq
I=I+4
continue
break
}
b=bW
bU=bU+128
continue
break
}
b4=l2+15014
b5=0
b6=l1+19048
for{if b5!=4{J=0
b7=b6
for{if J==24{break
}
ht=0
b8=J+b4
hu=ht
b9=ht
for{hv=4
hw=int32(*_u16(a,uint32(b8)))
hx= -32768-hw
hy=(hx-hu)&65535
if uint32(hy)<=uint32(hv){K=hv
}else{K=hy
}
if 32767<=uint32(K){hz=32767
}else{hz=K
}
if K!=0{ca=hz
}else{ca=1
}
hA=14-(base.I32_clz(ca)^31)
hB=255
hC=int32(uint32(ca<<(uint(hA)%32)<<8+16384)>>15)
ns=int32(*_u16(a,uint32((int32(uint32(hB-hC)>>23)|hC)&hB<<1)+uint32(_consts[50])))
hD=2
*_i32(a,uint32(b7+b9<<(uint(hD)%32)))=hA<<9+ns
if hw!=0{b8=b8+hD
hu=hx
b9=b9+1
continue
}
break
break
}
J=J+8
b7=b7+20
continue
break
}
b4=b4+24
b5=b5+1
b6=b6+60
continue
}
break
break
}
L=0
cb=l1+19288
for{if L==126{break
}
h4=0
cv=L+(l2+11654)
h5=h4
cw=h4
for{h6=4
h7=int32(*_u16(a,uint32(cv)))
h8= -32768-h7
h9=(h8-h5)&65535
if uint32(h9)<=uint32(h6){S=h6
}else{S=h9
}
if 32767<=uint32(S){ia=32767
}else{ia=S
}
if S!=0{cx=ia
}else{cx=1
}
ib=14-(base.I32_clz(cx)^31)
ic=255
id=int32(uint32(cx<<(uint(ib)%32)<<8+16384)>>15)
nB=int32(*_u16(a,uint32((int32(uint32(ic-id)>>23)|id)&ic<<1)+uint32(_consts[50])))
ie=2
*_i32(a,uint32(cb+cw<<(uint(ie)%32)))=ib<<9+nB
if h7!=0{cv=cv+ie
h5=h8
cw=cw+1
continue
}
break
break
}
L=L+6
cb=cb+8
continue
break
}
N=0
cc=l2+16938
cd=l1+23808
ce=l2+20610
cf=l1+19712
cg=25558880
for{if N==4{break
}
O=20
ch=cg
ci=ce
cj=cf
for{if O==32{break
}
nt= *_i32(a,uint32(ch))
if nt!=0{nu= *_i32(a,uint32(O)+uint32(_consts[54]))
hE=nu<<6+25562784
hF=0
ck=ci
hG=hF
cl=hE
cm=hF
for{hH=4
hI=int32(*_u16(a,uint32(ck)))
hJ= -32768-hI
hK=(hJ-hG)&65535
if uint32(hK)<=uint32(hH){P=hH
}else{P=hK
}
if 32767<=uint32(P){hL=32767
}else{hL=P
}
if P!=0{cn=hL
}else{cn=1
}
hM=14-(base.I32_clz(cn)^31)
hN=255
hO=int32(uint32(cn<<(uint(hM)%32)<<8+16384)>>15)
nv=int32(*_u16(a,uint32((int32(uint32(hN-hO)>>23)|hO)&hN<<1)+uint32(_consts[50])))
if hE!=0{nw= *_i32(a,uint32(cl))
hP=nw
}else{hP=cm
}
hQ=2
*_i32(a,uint32(cj+hP<<(uint(hQ)%32)))=hM<<9+nv
if hI!=0{ck=ck+hQ
hG=hJ
cl=cl+4
cm=cm+1
continue
}
break
break
}
}else{}
O=O+4
ch=ch+16
ci=ci+136
cj=cj+256
continue
break
}
co=cc
d=1
cp=cd
for{if d!=3{nx= *_i32(a,uint32(N<<2+25558960+d<<4))
if nx==0{}else{ny= *_i32(a,uint32(d<<2)+uint32(_consts[54]))
hR=ny<<6+25562784
Q=0
cq=cp
for{if Q==442{break
}
hS=0
cr=Q+co
hT=hS
cs=hR
ct=hS
for{hU=4
hV=int32(*_u16(a,uint32(cr)))
hW= -32768-hV
hX=(hW-hT)&65535
if uint32(hX)<=uint32(hU){R=hU
}else{R=hX
}
if 32767<=uint32(R){hY=32767
}else{hY=R
}
if R!=0{cu=hY
}else{cu=1
}
hZ=14-(base.I32_clz(cu)^31)
h0=255
h1=int32(uint32(cu<<(uint(hZ)%32)<<8+16384)>>15)
nz=int32(*_u16(a,uint32((int32(uint32(h0-h1)>>23)|h1)&h0<<1)+uint32(_consts[50])))
if hR!=0{nA= *_i32(a,uint32(cs))
h2=nA
}else{h2=ct
}
h3=2
*_i32(a,uint32(cq+h2<<(uint(h3)%32)))=hZ<<9+nz
if hV!=0{cr=cr+h3
hT=hW
cs=cs+4
ct=ct+1
continue
}
break
break
}
Q=Q+34
cq=cq- -64
continue
break
}
}
co=co+1768
d=d+1
cp=cp+3328
continue
}
break
break
}
N=N+1
cc=cc+442
cd=cd+832
ce=ce+34
cf=cf- -64
cg=cg+4
continue
break
}
T=0
cy=l1+11448
for{if T!=128{ig=0
cz=T+(l2+14886)
ih=ig
cA=ig
for{ii=4
ij=int32(*_u16(a,uint32(cz)))
ik= -32768-ij
il=(ik-ih)&65535
if uint32(il)<=uint32(ii){U=ii
}else{U=il
}
if 32767<=uint32(U){im=32767
}else{im=U
}
if U!=0{cB=im
}else{cB=1
}
in=14-(base.I32_clz(cB)^31)
io=255
ip=int32(uint32(cB<<(uint(in)%32)<<8+16384)>>15)
nC=int32(*_u16(a,uint32((int32(uint32(io-ip)>>23)|ip)&io<<1)+uint32(_consts[50])))
iq=2
*_i32(a,uint32(cy+cA<<(uint(iq)%32)))=in<<9+nC
if ij!=0{cz=cz+iq
ih=ik
cA=cA+1
continue
}
break
break
}
T=T+16
cy=cy+28
continue
}
break
break
}
ir=0
cC=l2+12484
is=ir
cD=ir
for{it=4
iu=int32(*_u16(a,uint32(cC)))
iv= -32768-iu
iw=(iv-is)&65535
if uint32(iw)<=uint32(it){V=it
}else{V=iw
}
if 32767<=uint32(V){ix=32767
}else{ix=V
}
if V!=0{cE=ix
}else{cE=1
}
iy=14-(base.I32_clz(cE)^31)
iz=255
iA=int32(uint32(cE<<(uint(iy)%32)<<8+16384)>>15)
nD=int32(*_u16(a,uint32((int32(uint32(iz-iA)>>23)|iA)&iz<<1)+uint32(_consts[50])))
iB=2
*_i32(a,uint32(l1+12696+cD<<(uint(iB)%32)))=iy<<9+nD
if iu!=0{cC=cC+iB
is=iv
cD=cD+1
continue
}
break
break
}
W=0
cF=l1+30516
for{if W==54{break
}
mz=0
ek=W+(l2+12508)
mA=mz
el=mz
for{mB=4
mC=int32(*_u16(a,uint32(ek)))
mD= -32768-mC
mE=(mD-mA)&65535
if uint32(mE)<=uint32(mB){aO=mB
}else{aO=mE
}
if 32767<=uint32(aO){mF=32767
}else{mF=aO
}
if aO!=0{em=mF
}else{em=1
}
mG=14-(base.I32_clz(em)^31)
mH=255
mI=int32(uint32(em<<(uint(mG)%32)<<8+16384)>>15)
n2=int32(*_u16(a,uint32((int32(uint32(mH-mI)>>23)|mI)&mH<<1)+uint32(_consts[50])))
mJ=2
*_i32(a,uint32(cF+el<<(uint(mJ)%32)))=mG<<9+n2
if mC!=0{ek=ek+mJ
mA=mD
el=el+1
continue
}
break
break
}
W=W+18
cF=cF+32
continue
break
}
X=0
cG=l1+30492
for{if X!=18{iC=0
cH=X+(l2+12490)
iD=iC
cI=iC
for{iE=4
iF=int32(*_u16(a,uint32(cH)))
iG= -32768-iF
iH=(iG-iD)&65535
if uint32(iH)<=uint32(iE){Y=iE
}else{Y=iH
}
if 32767<=uint32(Y){iI=32767
}else{iI=Y
}
if Y!=0{cJ=iI
}else{cJ=1
}
iJ=14-(base.I32_clz(cJ)^31)
iK=255
iL=int32(uint32(cJ<<(uint(iJ)%32)<<8+16384)>>15)
nE=int32(*_u16(a,uint32((int32(uint32(iK-iL)>>23)|iL)&iK<<1)+uint32(_consts[50])))
iM=2
*_i32(a,uint32(cG+cI<<(uint(iM)%32)))=iJ<<9+nE
if iF!=0{cH=cH+iM
iD=iG
cI=cI+1
continue
}
break
break
}
X=X+6
cG=cG+8
continue
}
break
break
}
nF=int32(*_u8(a,uint32(l0)))
if nF&253==0{}else{Z=0
cK=l1+15824
for{if Z==30{break
}
mo=0
eh=Z+(l2+11342)
mp=mo
ei=mo
for{mq=4
mr=int32(*_u16(a,uint32(eh)))
ms= -32768-mr
mt=(ms-mp)&65535
if uint32(mt)<=uint32(mq){aN=mq
}else{aN=mt
}
if 32767<=uint32(aN){mu=32767
}else{mu=aN
}
if aN!=0{ej=mu
}else{ej=1
}
mv=14-(base.I32_clz(ej)^31)
mw=255
mx=int32(uint32(ej<<(uint(mv)%32)<<8+16384)>>15)
n1=int32(*_u16(a,uint32((int32(uint32(mw-mx)>>23)|mx)&mw<<1)+uint32(_consts[50])))
my=2
*_i32(a,uint32(cK+ei<<(uint(my)%32)))=mv<<9+n1
if mr!=0{eh=eh+my
mp=ms
ei=ei+1
continue
}
break
break
}
Z=Z+6
cK=cK+8
continue
break
}
cL=l2+11372
cM=0
cN=l1+15680
for{if cM!=3{aa=0
cO=cN
for{if aa!=36{iN=0
cP=aa+cL
iO=iN
cQ=iN
for{iP=4
iQ=int32(*_u16(a,uint32(cP)))
iR= -32768-iQ
iS=(iR-iO)&65535
if uint32(iS)<=uint32(iP){ab=iP
}else{ab=iS
}
if 32767<=uint32(ab){iT=32767
}else{iT=ab
}
if ab!=0{cR=iT
}else{cR=1
}
iU=14-(base.I32_clz(cR)^31)
iV=255
iW=int32(uint32(cR<<(uint(iU)%32)<<8+16384)>>15)
nG=int32(*_u16(a,uint32((int32(uint32(iV-iW)>>23)|iW)&iV<<1)+uint32(_consts[50])))
iX=2
*_i32(a,uint32(cO+cQ<<(uint(iX)%32)))=iU<<9+nG
if iQ!=0{cP=cP+iX
iO=iR
cQ=cQ+1
continue
}
break
break
}
aa=aa+6
cO=cO+8
continue
}
break
break
}
cL=cL+36
cM=cM+1
cN=cN+48
continue
}
break
break
}
ac=0
cS=l1+15864
for{if ac==30{break
}
md=0
ee=ac+(l2+11480)
me=md
ef=md
for{mf=4
mg=int32(*_u16(a,uint32(ee)))
mh= -32768-mg
mi=(mh-me)&65535
if uint32(mi)<=uint32(mf){aM=mf
}else{aM=mi
}
if 32767<=uint32(aM){mj=32767
}else{mj=aM
}
if aM!=0{eg=mj
}else{eg=1
}
mk=14-(base.I32_clz(eg)^31)
ml=255
mm=int32(uint32(eg<<(uint(mk)%32)<<8+16384)>>15)
n0=int32(*_u16(a,uint32((int32(uint32(ml-mm)>>23)|mm)&ml<<1)+uint32(_consts[50])))
mn=2
*_i32(a,uint32(cS+ef<<(uint(mn)%32)))=mk<<9+n0
if mg!=0{ee=ee+mn
me=mh
ef=ef+1
continue
}
break
break
}
ac=ac+6
cS=cS+12
continue
break
}
cT=l2+11510
cU=0
cV=l1+15924
for{if cU!=3{ad=0
cW=cV
for{if ad!=18{iY=0
cX=ad+cT
iZ=iY
cY=iY
for{i0=4
i1=int32(*_u16(a,uint32(cX)))
i2= -32768-i1
i3=(i2-iZ)&65535
if uint32(i3)<=uint32(i0){ae=i0
}else{ae=i3
}
if 32767<=uint32(ae){i4=32767
}else{i4=ae
}
if ae!=0{cZ=i4
}else{cZ=1
}
i5=14-(base.I32_clz(cZ)^31)
i6=255
i7=int32(uint32(cZ<<(uint(i5)%32)<<8+16384)>>15)
nH=int32(*_u16(a,uint32((int32(uint32(i6-i7)>>23)|i7)&i6<<1)+uint32(_consts[50])))
i8=2
*_i32(a,uint32(cW+cY<<(uint(i8)%32)))=i5<<9+nH
if i1!=0{cX=cX+i8
iZ=i2
cY=cY+1
continue
}
break
break
}
ad=ad+6
cW=cW+12
continue
}
break
break
}
cT=cT+18
cU=cU+1
cV=cV+36
continue
}
break
break
}
c0=l2+11564
c1=0
c2=l1+16032
for{if c1!=3{af=0
c3=c2
for{if af!=18{i9=0
c4=af+c0
ja=i9
c5=i9
for{jb=4
jc=int32(*_u16(a,uint32(c4)))
jd= -32768-jc
je=(jd-ja)&65535
if uint32(je)<=uint32(jb){ag=jb
}else{ag=je
}
if 32767<=uint32(ag){jf=32767
}else{jf=ag
}
if ag!=0{c6=jf
}else{c6=1
}
jg=14-(base.I32_clz(c6)^31)
jh=255
ji=int32(uint32(c6<<(uint(jg)%32)<<8+16384)>>15)
nI=int32(*_u16(a,uint32((int32(uint32(jh-ji)>>23)|ji)&jh<<1)+uint32(_consts[50])))
jj=2
*_i32(a,uint32(c3+c5<<(uint(jj)%32)))=jg<<9+nI
if jc!=0{c4=c4+jj
ja=jd
c5=c5+1
continue
}
break
break
}
af=af+6
c3=c3+8
continue
}
break
break
}
c0=c0+18
c1=c1+1
c2=c2+24
continue
}
break
break
}
c7=l2+11618
c8=0
c9=l1+16104
for{if c8!=3{ah=0
da=c9
for{if ah!=12{jk=0
db=ah+c7
jl=jk
dc=jk
for{jm=4
jn=int32(*_u16(a,uint32(db)))
jo= -32768-jn
jp=(jo-jl)&65535
if uint32(jp)<=uint32(jm){ai=jm
}else{ai=jp
}
if 32767<=uint32(ai){jq=32767
}else{jq=ai
}
if ai!=0{dd=jq
}else{dd=1
}
jr=14-(base.I32_clz(dd)^31)
js=255
jt=int32(uint32(dd<<(uint(jr)%32)<<8+16384)>>15)
nJ=int32(*_u16(a,uint32((int32(uint32(js-jt)>>23)|jt)&js<<1)+uint32(_consts[50])))
ju=2
*_i32(a,uint32(da+dc<<(uint(ju)%32)))=jr<<9+nJ
if jn!=0{db=db+ju
jl=jo
dc=dc+1
continue
}
break
break
}
ah=ah+6
da=da+8
continue
}
break
break
}
c7=c7+12
c8=c8+1
c9=c9+16
continue
}
break
break
}
aj=0
de=l1+16152
for{if aj==24{break
}
lZ=0
eb=aj+(l2+11888)
l3=lZ
ec=lZ
for{l4=4
l5=int32(*_u16(a,uint32(eb)))
l6= -32768-l5
l7=(l6-l3)&65535
if uint32(l7)<=uint32(l4){aL=l4
}else{aL=l7
}
if 32767<=uint32(aL){l8=32767
}else{l8=aL
}
if aL!=0{ed=l8
}else{ed=1
}
l9=14-(base.I32_clz(ed)^31)
ma=255
mb=int32(uint32(ed<<(uint(l9)%32)<<8+16384)>>15)
nZ=int32(*_u16(a,uint32((int32(uint32(ma-mb)>>23)|mb)&ma<<1)+uint32(_consts[50])))
mc=2
*_i32(a,uint32(de+ec<<(uint(mc)%32)))=l9<<9+nZ
if l5!=0{eb=eb+mc
l3=l6
ec=ec+1
continue
}
break
break
}
aj=aj+6
de=de+8
continue
break
}
ak=0
df=l1+15544
for{if ak==36{break
}
lO=0
d8=ak+(l2+8090)
lP=lO
d9=lO
for{lQ=4
lR=int32(*_u16(a,uint32(d8)))
lS= -32768-lR
lT=(lS-lP)&65535
if uint32(lT)<=uint32(lQ){aK=lQ
}else{aK=lT
}
if 32767<=uint32(aK){lU=32767
}else{lU=aK
}
if aK!=0{ea=lU
}else{ea=1
}
lV=14-(base.I32_clz(ea)^31)
lW=255
lX=int32(uint32(ea<<(uint(lV)%32)<<8+16384)>>15)
nY=int32(*_u16(a,uint32((int32(uint32(lW-lX)>>23)|lX)&lW<<1)+uint32(_consts[50])))
lY=2
*_i32(a,uint32(df+d9<<(uint(lY)%32)))=lV<<9+nY
if lR!=0{d8=d8+lY
lP=lS
d9=d9+1
continue
}
break
break
}
ak=ak+6
df=df+8
continue
break
}
al=0
dg=l1+15592
for{if al==12{break
}
lD=0
d5=al+(l2+8126)
lE=lD
d6=lD
for{lF=4
lG=int32(*_u16(a,uint32(d5)))
lH= -32768-lG
lI=(lH-lE)&65535
if uint32(lI)<=uint32(lF){aJ=lF
}else{aJ=lI
}
if 32767<=uint32(aJ){lJ=32767
}else{lJ=aJ
}
if aJ!=0{d7=lJ
}else{d7=1
}
lK=14-(base.I32_clz(d7)^31)
lL=255
lM=int32(uint32(d7<<(uint(lK)%32)<<8+16384)>>15)
nX=int32(*_u16(a,uint32((int32(uint32(lL-lM)>>23)|lM)&lL<<1)+uint32(_consts[50])))
lN=2
*_i32(a,uint32(dg+d6<<(uint(lN)%32)))=lK<<9+nX
if lG!=0{d5=d5+lN
lE=lH
d6=d6+1
continue
}
break
break
}
al=al+6
dg=dg+8
continue
break
}
am=0
dh=l1+15608
for{if am==36{break
}
ls=0
d2=am+(l2+8138)
lt=ls
d3=ls
for{lu=4
lv=int32(*_u16(a,uint32(d2)))
lw= -32768-lv
lx=(lw-lt)&65535
if uint32(lx)<=uint32(lu){aI=lu
}else{aI=lx
}
if 32767<=uint32(aI){ly=32767
}else{ly=aI
}
if aI!=0{d4=ly
}else{d4=1
}
lz=14-(base.I32_clz(d4)^31)
lA=255
lB=int32(uint32(d4<<(uint(lz)%32)<<8+16384)>>15)
nW=int32(*_u16(a,uint32((int32(uint32(lA-lB)>>23)|lB)&lA<<1)+uint32(_consts[50])))
lC=2
*_i32(a,uint32(dh+d3<<(uint(lC)%32)))=lz<<9+nW
if lv!=0{d2=d2+lC
lt=lw
d3=d3+1
continue
}
break
break
}
am=am+6
dh=dh+8
continue
break
}
an=0
di=l1+15656
for{if an==18{break
}
lh=0
dZ=an+(l2+8174)
li=lh
d0=lh
for{lj=4
lk=int32(*_u16(a,uint32(dZ)))
ll= -32768-lk
lm=(ll-li)&65535
if uint32(lm)<=uint32(lj){aH=lj
}else{aH=lm
}
if 32767<=uint32(aH){ln=32767
}else{ln=aH
}
if aH!=0{d1=ln
}else{d1=1
}
lo=14-(base.I32_clz(d1)^31)
lp=255
lq=int32(uint32(d1<<(uint(lo)%32)<<8+16384)>>15)
nV=int32(*_u16(a,uint32((int32(uint32(lp-lq)>>23)|lq)&lp<<1)+uint32(_consts[50])))
lr=2
*_i32(a,uint32(di+d0<<(uint(lr)%32)))=lo<<9+nV
if lk!=0{dZ=dZ+lr
li=ll
d0=d0+1
continue
}
break
break
}
an=an+6
di=di+8
continue
break
}
ao=0
dj=l1+16184
for{if ao==144{break
}
k6=0
dW=ao+(l2- -8192)
k7=k6
dX=k6
for{k8=4
k9=int32(*_u16(a,uint32(dW)))
la= -32768-k9
lb=(la-k7)&65535
if uint32(lb)<=uint32(k8){aG=k8
}else{aG=lb
}
if 32767<=uint32(aG){lc=32767
}else{lc=aG
}
if aG!=0{dY=lc
}else{dY=1
}
ld=14-(base.I32_clz(dY)^31)
le=255
lf=int32(uint32(dY<<(uint(ld)%32)<<8+16384)>>15)
nU=int32(*_u16(a,uint32((int32(uint32(le-lf)>>23)|lf)&le<<1)+uint32(_consts[50])))
lg=2
*_i32(a,uint32(dj+dX<<(uint(lg)%32)))=ld<<9+nU
if k9!=0{dW=dW+lg
k7=la
dX=dX+1
continue
}
break
break
}
ao=ao+18
dj=dj+32
continue
break
}
ap=0
dk=l1+16440
for{if ap==132{break
}
kV=0
dT=ap+(l2+8336)
kW=kV
dU=kV
for{kX=4
kY=int32(*_u16(a,uint32(dT)))
kZ= -32768-kY
k0=(kZ-kW)&65535
if uint32(k0)<=uint32(kX){aF=kX
}else{aF=k0
}
if 32767<=uint32(aF){k1=32767
}else{k1=aF
}
if aF!=0{dV=k1
}else{dV=1
}
k2=14-(base.I32_clz(dV)^31)
k3=255
k4=int32(uint32(dV<<(uint(k2)%32)<<8+16384)>>15)
nT=int32(*_u16(a,uint32((int32(uint32(k3-k4)>>23)|k4)&k3<<1)+uint32(_consts[50])))
k5=2
*_i32(a,uint32(dk+dU<<(uint(k5)%32)))=k2<<9+nT
if kY!=0{dT=dT+k5
kW=kZ
dU=dU+1
continue
}
break
break
}
ap=ap+6
dk=dk+8
continue
break
}
aq= -352
dl=l2+8468
dm=l1+16616
for{if aq==0{break
}
nK= *_i32(a,uint32(aq)+uint32(_consts[55]))
if 0<nK{jv=0
dn=dl
jw=jv
do=jv
for{jx=4
jy=int32(*_u16(a,uint32(dn)))
jz= -32768-jy
jA=(jz-jw)&65535
if uint32(jA)<=uint32(jx){ar=jx
}else{ar=jA
}
if 32767<=uint32(ar){jB=32767
}else{jB=ar
}
if ar!=0{dp=jB
}else{dp=1
}
jC=14-(base.I32_clz(dp)^31)
jD=255
jE=int32(uint32(dp<<(uint(jC)%32)<<8+16384)>>15)
nL=int32(*_u16(a,uint32((int32(uint32(jD-jE)>>23)|jE)&jD<<1)+uint32(_consts[50])))
jF=2
*_i32(a,uint32(dm+do<<(uint(jF)%32)))=jC<<9+nL
if jy!=0{dn=dn+jF
jw=jz
do=do+1
continue
}
break
break
}
}else{}
aq=aq+16
dl=dl+34
dm=dm- -64
continue
break
}
as=0
dq=l2+9372
dr=l1+18232
ds=l1+18024
for{if as!=24{jG=0
dt=as+(l2+9216)
jH=jG
du=jG
for{jI=4
jJ=int32(*_u16(a,uint32(dt)))
jK= -32768-jJ
jL=(jK-jH)&65535
if uint32(jL)<=uint32(jI){at=jI
}else{at=jL
}
if 32767<=uint32(at){jM=32767
}else{jM=at
}
if at!=0{dv=jM
}else{dv=1
}
jN=14-(base.I32_clz(dv)^31)
jO=255
jP=int32(uint32(dv<<(uint(jN)%32)<<8+16384)>>15)
nM=int32(*_u16(a,uint32((int32(uint32(jO-jP)>>23)|jP)&jO<<1)+uint32(_consts[50])))
jQ=2
*_i32(a,uint32(ds+du<<(uint(jQ)%32)))=jN<<9+nM
if jJ!=0{dt=dt+jQ
jH=jK
du=du+1
continue
}
break
break
}
jR=0
dw=dq
jS=jR
dx=jR
for{jT=4
jU=int32(*_u16(a,uint32(dw)))
jV= -32768-jU
jW=(jV-jS)&65535
if uint32(jW)<=uint32(jT){au=jT
}else{au=jW
}
if 32767<=uint32(au){jX=32767
}else{jX=au
}
if au!=0{dy=jX
}else{dy=1
}
jY=14-(base.I32_clz(dy)^31)
jZ=255
j0=int32(uint32(dy<<(uint(jY)%32)<<8+16384)>>15)
nN=int32(*_u16(a,uint32((int32(uint32(jZ-j0)>>23)|j0)&jZ<<1)+uint32(_consts[50])))
j1=2
*_i32(a,uint32(dr+dx<<(uint(j1)%32)))=jY<<9+nN
if jU!=0{dw=dw+j1
jS=jV
dx=dx+1
continue
}
break
break
}
as=as+6
dq=dq+10
dr=dr+16
ds=ds+8
continue
}
break
break
}
av=0
dz=l1+18056
for{if av==132{break
}
kK=0
dQ=av+(l2+9240)
kL=kK
dR=kK
for{kM=4
kN=int32(*_u16(a,uint32(dQ)))
kO= -32768-kN
kP=(kO-kL)&65535
if uint32(kP)<=uint32(kM){aE=kM
}else{aE=kP
}
if 32767<=uint32(aE){kQ=32767
}else{kQ=aE
}
if aE!=0{dS=kQ
}else{dS=1
}
kR=14-(base.I32_clz(dS)^31)
kS=255
kT=int32(uint32(dS<<(uint(kR)%32)<<8+16384)>>15)
nS=int32(*_u16(a,uint32((int32(uint32(kS-kT)>>23)|kT)&kS<<1)+uint32(_consts[50])))
kU=2
*_i32(a,uint32(dz+dR<<(uint(kU)%32)))=kR<<9+nS
if kN!=0{dQ=dQ+kU
kL=kO
dR=dR+1
continue
}
break
break
}
av=av+6
dz=dz+8
continue
break
}
aw=0
dA=l1+18428
for{if aw==152{break
}
kz=0
dN=aw+(l2+9436)
kA=kz
dO=kz
for{kB=4
kC=int32(*_u16(a,uint32(dN)))
kD= -32768-kC
kE=(kD-kA)&65535
if uint32(kE)<=uint32(kB){aD=kB
}else{aD=kE
}
if 32767<=uint32(aD){kF=32767
}else{kF=aD
}
if aD!=0{dP=kF
}else{dP=1
}
kG=14-(base.I32_clz(dP)^31)
kH=255
kI=int32(uint32(dP<<(uint(kG)%32)<<8+16384)>>15)
nR=int32(*_u16(a,uint32((int32(uint32(kH-kI)>>23)|kI)&kH<<1)+uint32(_consts[50])))
kJ=2
*_i32(a,uint32(dA+dO<<(uint(kJ)%32)))=kG<<9+nR
if kC!=0{dN=dN+kJ
kA=kD
dO=dO+1
continue
}
break
break
}
aw=aw+8
dA=dA+12
continue
break
}
ax=0
dB=l1+18680
for{if ax==114{break
}
ko=0
dK=ax+(l2+9606)
kp=ko
dL=ko
for{kq=4
kr=int32(*_u16(a,uint32(dK)))
ks= -32768-kr
kt=(ks-kp)&65535
if uint32(kt)<=uint32(kq){aC=kq
}else{aC=kt
}
if 32767<=uint32(aC){ku=32767
}else{ku=aC
}
if aC!=0{dM=ku
}else{dM=1
}
kv=14-(base.I32_clz(dM)^31)
kw=255
kx=int32(uint32(dM<<(uint(kv)%32)<<8+16384)>>15)
nQ=int32(*_u16(a,uint32((int32(uint32(kw-kx)>>23)|kx)&kw<<1)+uint32(_consts[50])))
ky=2
*_i32(a,uint32(dB+dL<<(uint(ky)%32)))=kv<<9+nQ
if kr!=0{dK=dK+ky
kp=ks
dL=dL+1
continue
}
break
break
}
ax=ax+6
dB=dB+8
continue
break
}
ay=0
dC=l1+18296
for{if ay==36{break
}
kd=0
dH=ay+(l2+11780)
ke=kd
dI=kd
for{kf=4
kg=int32(*_u16(a,uint32(dH)))
kh= -32768-kg
ki=(kh-ke)&65535
if uint32(ki)<=uint32(kf){aB=kf
}else{aB=ki
}
if 32767<=uint32(aB){kj=32767
}else{kj=aB
}
if aB!=0{dJ=kj
}else{dJ=1
}
kk=14-(base.I32_clz(dJ)^31)
kl=255
km=int32(uint32(dJ<<(uint(kk)%32)<<8+16384)>>15)
nP=int32(*_u16(a,uint32((int32(uint32(kl-km)>>23)|km)&kl<<1)+uint32(_consts[50])))
kn=2
*_i32(a,uint32(dC+dI<<(uint(kn)%32)))=kk<<9+nP
if kg!=0{dH=dH+kn
ke=kh
dI=dI+1
continue
}
break
break
}
ay=ay+6
dC=dC+8
continue
break
}
az=0
dD=l1+18344
for{if az==36{break
}
j2=0
dE=az+(l2+11816)
j3=j2
dF=j2
for{j4=4
j5=int32(*_u16(a,uint32(dE)))
j6= -32768-j5
j7=(j6-j3)&65535
if uint32(j7)<=uint32(j4){aA=j4
}else{aA=j7
}
if 32767<=uint32(aA){j8=32767
}else{j8=aA
}
if aA!=0{dG=j8
}else{dG=1
}
j9=14-(base.I32_clz(dG)^31)
ka=255
kb=int32(uint32(dG<<(uint(j9)%32)<<8+16384)>>15)
nO=int32(*_u16(a,uint32((int32(uint32(ka-kb)>>23)|kb)&ka<<1)+uint32(_consts[50])))
kc=2
*_i32(a,uint32(dD+dF<<(uint(kc)%32)))=j9<<9+nO
if j5!=0{dE=dE+kc
j3=j6
dF=dF+1
continue
}
break
break
}
az=az+6
dD=dD+8
continue
break
}
}
m.G0=e+32
return
}
func Fn30054(m*base.Module,l0 int32,l1 int32){a:=m.M
var a5,dJ,d,dK,r,i,f,a6,ag,c,a7,dL,A,h,e,dM int32
var a8,dN,dO,dP,ah,s,ai,j,a9,dQ,k,ba,aj,bb,bc,bd int32
var dR,be,bf,dS,bg,bh,bi,bj,B,bk,bl,dT,bm,ak,bn,al int32
var t,bo,am,bp,bq,br,bs,bt,bu,g,bv,bw,bx,by,an,b int32
var u,v,bz,bA,l,bB,dU,w,ao,bC,bD,bE,bF,bG,dV,bH int32
var bI,dW,bJ,bK,bL,bM,C,bN,bO,dX,bP,ap,bQ,aq,D,bR int32
var bS,bT,bU,bV,bW,n,bX,bY,bZ,dY,b0,dZ,b1,ar,o,b2 int32
var d0,p,as,b3,b4,b5,b6,d1,b7,b8,d2,b9,ca,cb,cc,E int32
var cd,ce,d3,cf,at,cg,au,F,ch,ci,cj,ck,cl,cm,q,cn int32
var co,cp,d4,d5,G,d6,cq,d7,cr,d8,d9,cs,ea,eb,ct,av int32
var ec,ed,cu,ee,aw,ef,eg,eh,ei,ej,ek,cv,cw,el,H,x int32
var cx,cy,cz,ax,ay,I,em,cA,en,cB,eo,cC,ep,cD,az,cE int32
var cF,aA,aB,cG,eq,cH,cI,aC,cJ,er,J,y,cK,cL,cM,cN int32
var cO,aD,aE,K,es,cP,et,cQ,eu,cR,ev,cS,aF,cT,cU,aG int32
var aH,cV,ew,cW,cX,ex,aI,cY,ey,cZ,L,c0,c1,c2,c3,z int32
var c4,aJ,aK,N,ez,c5,eA,c6,eB,c7,eC,c8,aL,c9,da,aM int32
var aN,db,eD,dc,dd,aO,aP,de,eE,df,dg,eF,aQ,dh,O,P int32
var Q,eG,di,eH,dj,eI,dk,eJ,R,dl,dm,aR,aS,dn,eK,aT int32
var do,aU,dp,eL,dq,dr,eM,aV,ds,S,T,U,eN,eO,eP,eQ int32
var V,dt,du,aW,aX,dv,eR,aY,dw,aZ,dx,eS,dy,dz,dA,dB int32
var eT,a0,dC,W,X,Y,eU,eV,eW,eX,Z,dD,dE,a1,a2,dF int32
var eY,a3,dG,a4,dH,dI,eZ int32
var e0,e1,aa,ab,e2,ac,e3,ad,ae,af int64
_,_,_=dQ,dU,d0
a5=16
dJ= *_i32(a,uint32(l0)+24)
d= *_i32(a,uint32(dJ)+4)
dK= *_i32(a,uint32(d)+12)
r= *_i32(a,uint32(l0)+4)
i=dK-r<<4
if a5<=i{goto s
}
f=i
t:a6=1
ag=f+a6
c=ag>>(uint(a6)%32)
a7=16
dL= *_i32(a,uint32(d)+8)
A= *_i32(a,uint32(l0))
h=dL-A<<4
if a7<=h{goto u
}
e=h
v:dM= *_i32(a,uint32(d)+32)
a8=(dM*r+A)<<3
dN= *_i32(a,uint32(d)+24)
dO= *_i32(a,uint32(d)+20)
dP= *_i32(a,uint32(d)+16)
ah= *_i32(a,uint32(d)+28)
s=dP+(ah*r+A)<<4
ai= *_i32(a,uint32(l0)+8)
if 0<i{goto w
}
ak=ai
x:bn=0
al=(bn-f)&3
if al==bn{goto y
}
t=ak
bo=al<<5
z:am=32
bp=t-am
e0= *_i64(a,uint32(bp)+8)
*_i64(a,uint32(t)+8)=e0
e1= *_i64(a,uint32(bp))
*_i64(a,uint32(t))=e1
bq=t+am
br=bo-am
if br!=0{t=bq
bo=br
goto z
}
bs=bq
bt=al+f
A:bu=1
if uint32(f-13)<3{an=bu
goto c
}
g=bs
bv=bt-16
B:bw=32
bx=g-bw
aa= *_i64(a,uint32(bx)+8)
*_i64(a,uint32(g)+8)=aa
ab= *_i64(a,uint32(bx))
*_i64(a,uint32(g))=ab
*_i64(a,uint32(g+bw))=ab
*_i64(a,uint32(g+40))=aa
*_i64(a,uint32(g- -64))=ab
*_i64(a,uint32(g+72))=aa
*_i64(a,uint32(g+96))=ab
*_i64(a,uint32(g+104))=aa
by=bv+4
if by!=0{g=g+128
bv=by
goto B
}
an=bu
c:b=(e+1)>>1
u=dN+a8
v=a8+dO
bz= *_i32(a,uint32(l0)+8)
bA=bz+16
if 0<c{goto C
}
ap=bA
D:bQ=0
aq=(bQ-c)&3
if aq==bQ{goto E
}
D=ap
bR=aq
F:bS=32
e2= *_i64(a,uint32(D-bS))
*_i64(a,uint32(D))=e2
bT=D+bS
bU=bR-1
if bU!=0{D=bT
bR=bU
goto F
}
bV=bT
bW=aq+c
G:if 3<=uint32(c-5){goto H
}
I:dY= *_i32(a,uint32(l0)+8)
b0=dY+24
if 0<c{b1=1
ar=b0
goto d
}
at=b0
J:cg=0
au=(cg-c)&3
if au==cg{goto K
}
F=at
ch=au
L:ci=32
e3= *_i64(a,uint32(F-ci))
*_i64(a,uint32(F))=e3
cj=F+ci
ck=ch-1
if ck!=0{F=cj
ch=ck
goto L
}
cl=cj
cm=au+c
M:if uint32(c-5)<3{goto e
}
q=cl-32
cn=cm-8
N:co=q+128
ad= *_i64(a,uint32(q))
*_i64(a,uint32(co))=ad
*_i64(a,uint32(q+96))=ad
*_i64(a,uint32(q- -64))=ad
*_i64(a,uint32(q+32))=ad
cp=cn+4
if cp!=0{q=co
cn=cp
goto N
}
e:if l1==0{goto b
}
if A==0{goto O
}
if r==0{goto P
}
ed= *_i32(a,uint32(l0)+308)
cu=1
ee= *_i32(a,uint32(d)+28)
aw= -1
ef=int32(*_u8(a,uint32(s+(ee^aw))))
*_u8(a,uint32(ed-cu))=uint8(ef)
eg= *_i32(a,uint32(l0)+312)
eh= *_i32(a,uint32(d)+32)
ei=int32(*_u8(a,uint32(v+(eh^aw))))
*_u8(a,uint32(eg-cu))=uint8(ei)
ej= *_i32(a,uint32(d)+32)
ek=int32(*_u8(a,uint32(u+(ej^aw))))
cv=316
cw=ek
Q:el= *_i32(a,uint32(l0+cv))
*_u8(a,uint32(el-1))=uint8(cw)
H= *_i32(a,uint32(l0)+308)
if i<=0{goto R
}
x= *_i32(a,uint32(d)+28)
cx=f&3
cy=s-1
cz=0
if 4<=i{goto S
}
cE=cy
cF=cz
T:aA=cE
aB=cF+H
cG=cx
U:eq=int32(*_u8(a,uint32(aA)))
*_u8(a,uint32(aB))=uint8(eq)
cH=1
cI=cG-cH
if cI!=0{aA=aA+x
aB=aB+cH
cG=cI
goto U
}
V:if an==0{goto f
}
aC=f
W:cJ=16-aC
if cJ==0{goto f
}
er=int32(*_u8(a,uint32(H+f-1)))
base.MemoryFill(m,aC+H,er,cJ)
f:J= *_i32(a,uint32(l0)+312)
if c<=0{goto X
}
y= *_i32(a,uint32(d)+32)
cK=3
cL=c&cK
cM=1
cN=v-cM
cO=0
if uint32(cK)<=uint32(c-cM){goto Y
}
cT=cN
cU=cO
Z:aG=cT
aH=cU+J
cV=cL
aa:ew=int32(*_u8(a,uint32(aG)))
*_u8(a,uint32(aH))=uint8(ew)
cW=1
cX=cV-cW
if cX!=0{aG=aG+y
aH=aH+cW
cV=cX
goto aa
}
ab:if uint32(c)<8{aI=c
goto g
}
ex= *_i32(a,uint32(l0)+316)
L=ex
ac:c0=3
c1=c&c0
c2=1
c3=u-c2
z= *_i32(a,uint32(d)+32)
c4=0
if uint32(c0)<=uint32(c-c2){goto ad
}
c9=c3
da=c4
ae:aM=c9
aN=da+L
db=c1
af:eD=int32(*_u8(a,uint32(aM)))
*_u8(a,uint32(aN))=uint8(eD)
dc=1
dd=db-dc
if dd!=0{aM=aM+z
aN=aN+dc
db=dd
goto af
}
ag:if 7<uint32(c){goto a
}
aO=c
aP=L
ah:de=8-aO
if de==0{goto a
}
eE=int32(*_u8(a,uint32(aP+c-1)))
base.MemoryFill(m,aO+aP,eE,de)
a: *_i32(a,uint32(l0)+320)=l1
df=l1+16
*_i32(a,uint32(l0)+324)=df
if r==0{goto ai
}
if h<=0{goto aj
}
dg=e&3
eF= *_i32(a,uint32(d)+28)
aQ=s-eF
dh=0
if 4<=h{goto ak
}
dl=aQ
dm=dh
al:aR=dl
aS=l1+dm
dn=dg
am:eK=int32(*_u8(a,uint32(aR)))
*_u8(a,uint32(aS))=uint8(eK)
aT=1
do=dn-aT
if do!=0{aR=aR+aT
aS=aS+aT
dn=do
goto am
}
an:if 15<uint32(h){goto h
}
aU=e
ao:dp=16-aU
if dp==0{goto h
}
eL=int32(*_u8(a,uint32(l1+e-1)))
base.MemoryFill(m,l1+aU,eL,dp)
h:if b<=0{goto ap
}
dq=3
dr=b&dq
eM= *_i32(a,uint32(d)+32)
aV=v-eM
ds=0
if uint32(dq)<=uint32(b-1){goto aq
}
dt=aV
du=ds
ar:aW=dt
aX=l1+du+16
dv=dr
as:eR=int32(*_u8(a,uint32(aW)))
*_u8(a,uint32(aX))=uint8(eR)
aY=1
dw=dv-aY
if dw!=0{aW=aW+aY
aX=aX+aY
dv=dw
goto as
}
at:if uint32(b)<8{aZ=b
goto i
}
dz=l1+24
au:dA=3
dB=b&dA
eT= *_i32(a,uint32(d)+32)
a0=u-eT
dC=0
if uint32(dA)<=uint32(b-1){goto av
}
dD=a0
dE=dC
aw:a1=dD
a2=l1+dE+24
dF=dB
ax:eY=int32(*_u8(a,uint32(a1)))
*_u8(a,uint32(a2))=uint8(eY)
a3=1
dG=dF-a3
if dG!=0{a1=a1+a3
a2=a2+a3
dF=dG
goto ax
}
ay:if 7<uint32(b){goto b
}
a4=b
dH=dz
az:dI=8-a4
if dI==0{goto b
}
eZ=int32(*_u8(a,uint32(b+dH-1)))
base.MemoryFill(m,l1+a4+24,eZ,dI)
b:return
s:f=a5
goto t
u:e=a7
goto v
w:j=16-e
if i==1{goto aA
}
a9=1
dQ=base.B2i32(15<h)
k=ai-a9
ba=f&30
aj=s
aB:bb=0
bc=base.B2i32(e==bb)
if bc==bb{goto aC
}
aD:if 15<h{goto j
}
if j==0{goto j
}
bd=k+e
dR=int32(*_u8(a,uint32(bd)))
base.MemoryFill(m,bd+1,dR,j)
j:be=ah+aj
if bc==0{goto aE
}
aF:if 15<h{goto k
}
if j==0{goto k
}
bf=k+e
dS=int32(*_u8(a,uint32(bf+32)))
base.MemoryFill(m,bf+33,dS,j)
k:bg=k- -64
bh=ah+be
bi=ba-2
if bi!=0{k=bg
ba=bi
aj=bh
goto aB
}
bj=bg+1
if f&a9==0{bm=bj
goto aG
}
B=bj
bk=bh
aH:if e!=0{goto aI
}
aJ:if 15<h{goto l
}
if j==0{goto l
}
bl=B+e
dT=int32(*_u8(a,uint32(bl-1)))
base.MemoryFill(m,bl,dT,j)
l:bm=B+32
aG:if 15<i{an=0
goto c
}
ak=bm
goto x
aA:B=ai
bk=s
goto aH
aC:base.MemoryCopy(m,k+1,aj,e)
goto aD
aE:base.MemoryCopy(m,k+33,be,e)
goto aF
aI:base.MemoryCopy(m,B,bk,e)
goto aJ
y:bs=ak
bt=f
goto A
d:o=8-b
if c==1{goto aK
}
b2= *_i32(a,uint32(d)+32)
d0=base.B2i32(7<b)
p=ar-1
as=u
b3=c& -2
aL:b4=0
b5=base.B2i32(b==b4)
if b5==b4{goto aM
}
aN:if 7<b{goto m
}
if o==0{goto m
}
b6=p+b
d1=int32(*_u8(a,uint32(b6)))
base.MemoryFill(m,b6+1,d1,o)
m:b7=as+b2
if b5==0{goto aO
}
aP:if 7<b{goto n
}
if o==0{goto n
}
b8=p+b
d2=int32(*_u8(a,uint32(b8+32)))
base.MemoryFill(m,b8+33,d2,o)
n:b9=p- -64
ca=b7+b2
cb=b3-2
if cb!=0{p=b9
as=ca
b3=cb
goto aL
}
cc=b9+1
if ag&2==0{cf=cc
goto aQ
}
E=cc
cd=ca
aR:if b!=0{goto aS
}
aT:if 7<b{goto o
}
if o==0{goto o
}
ce=E+b
d3=int32(*_u8(a,uint32(ce-1)))
base.MemoryFill(m,ce,d3,o)
o:cf=E+32
aQ:if b1==0{goto e
}
at=cf
goto J
aU:dZ= *_i32(a,uint32(l0)+8)
b1=0
ar=dZ+24
goto d
C:l=8-b
if c!=1{goto aV
}
C=bA
bN=v
aW:if b!=0{goto aX
}
aY:if 7<b{goto p
}
if l==0{goto p
}
bO=C+b
dX=int32(*_u8(a,uint32(bO-1)))
base.MemoryFill(m,bO,dX,l)
p:bP=C+32
aZ:if 7<c{goto aU
}
ap=bP
goto D
aV:bB= *_i32(a,uint32(d)+32)
dU=base.B2i32(7<b)
w=bz+48
ao=v
bC=c&2147483646
a0:bD=w-32
bE=0
bF=base.B2i32(b==bE)
if bF==bE{goto a1
}
a2:if 7<b{goto q
}
if l==0{goto q
}
bG=w+b
dV=int32(*_u8(a,uint32(bG-33)))
base.MemoryFill(m,bG-32,dV,l)
q:bH=ao+bB
if bF==0{goto a3
}
a4:if 7<b{goto r
}
if l==0{goto r
}
bI=w+b
dW=int32(*_u8(a,uint32(bI-1)))
base.MemoryFill(m,bI,dW,l)
r:bJ=w- -64
bK=bH+bB
bL=bC-2
if bL!=0{w=bJ
ao=bK
bC=bL
goto a0
}
bM=bJ-32
if ag&2==0{bP=bM
goto aZ
}
C=bM
bN=bK
goto aW
a1:base.MemoryCopy(m,bD,ao,b)
goto a2
a3:base.MemoryCopy(m,bD+32,bH,b)
goto a4
aX:base.MemoryCopy(m,C,bN,b)
goto aY
E:bV=ap
bW=c
goto G
H:n=bV-32
bX=bW-8
a5:bY=n+128
ac= *_i64(a,uint32(n))
*_i64(a,uint32(bY))=ac
*_i64(a,uint32(n+96))=ac
*_i64(a,uint32(n- -64))=ac
*_i64(a,uint32(n+32))=ac
bZ=bX+4
if bZ!=0{n=bY
bX=bZ
goto a5
}
goto I
aK:E=ar
cd=u
goto aR
aM:base.MemoryCopy(m,p+1,as,b)
goto aN
aO:base.MemoryCopy(m,p+33,b7,b)
goto aP
aS:base.MemoryCopy(m,E,cd,b)
goto aT
K:cl=at
cm=c
goto M
O:d4= *_i32(a,uint32(l0)+316)
d5= *_i32(a,uint32(l0)+4)
if 0<d5{goto a6
}
G=127
a7: *_u8(a,uint32(d4-1))=uint8(G)
d6= *_i32(a,uint32(l0)+312)
cq=1
*_u8(a,uint32(d6-cq))=uint8(G)
d7= *_i32(a,uint32(l0)+308)
*_u8(a,uint32(d7-cq))=uint8(G)
cr= *_i32(a,uint32(l0)+308)
ae= -9114861777597660799
*_i64(a,uint32(cr)+8)=ae
*_i64(a,uint32(cr))=ae
d8= *_i32(a,uint32(l0)+312)
*_i64(a,uint32(d8))=ae
d9= *_i32(a,uint32(l0)+316)
*_i64(a,uint32(d9))=ae
cs=0
*_i32(a,uint32(l0)+160)=cs
ea= *_i32(a,uint32(l0)+304)
if ea==cs{goto a
}
*_i32(a,uint32(l0)+300)=0
goto a
a6:G= -127
goto a7
P:eb= *_i32(a,uint32(l0)+316)
ct=1
av=127
*_u8(a,uint32(eb-ct))=uint8(av)
ec= *_i32(a,uint32(l0)+312)
*_u8(a,uint32(ec-ct))=uint8(av)
cv=308
cw=av
goto Q
R:aC=0
goto W
S:ax=cy
ay=cz
a8:I=ay+H
em=int32(*_u8(a,uint32(ax)))
*_u8(a,uint32(I))=uint8(em)
cA=ax+x
en=int32(*_u8(a,uint32(cA)))
*_u8(a,uint32(I+1))=uint8(en)
cB=cA+x
eo=int32(*_u8(a,uint32(cB)))
*_u8(a,uint32(I+2))=uint8(eo)
cC=cB+x
ep=int32(*_u8(a,uint32(cC)))
*_u8(a,uint32(I+3))=uint8(ep)
cD=cC+x
az=ay+4
if f&28!=az{ax=cD
ay=az
goto a8
}
if cx==0{goto V
}
cE=cD
cF=az
goto T
g:cY=8-aI
if cY!=0{goto a9
}
ba:cZ= *_i32(a,uint32(l0)+316)
if 0<c{L=cZ
goto ac
}
aO=0
aP=cZ
goto ah
X:aI=0
goto g
Y:aD=cN
aE=cO
bb:K=aE+J
es=int32(*_u8(a,uint32(aD)))
*_u8(a,uint32(K))=uint8(es)
cP=aD+y
et=int32(*_u8(a,uint32(cP)))
*_u8(a,uint32(K+1))=uint8(et)
cQ=cP+y
eu=int32(*_u8(a,uint32(cQ)))
*_u8(a,uint32(K+2))=uint8(eu)
cR=cQ+y
ev=int32(*_u8(a,uint32(cR)))
*_u8(a,uint32(K+3))=uint8(ev)
cS=cR+y
aF=aE+4
if c&2147483644!=aF{aD=cS
aE=aF
goto bb
}
if cL==0{goto ab
}
cT=cS
cU=aF
goto Z
a9:ey=int32(*_u8(a,uint32(J+c-1)))
base.MemoryFill(m,aI+J,ey,cY)
goto ba
ad:aJ=c3
aK=c4
bc:N=aK+L
ez=int32(*_u8(a,uint32(aJ)))
*_u8(a,uint32(N))=uint8(ez)
c5=aJ+z
eA=int32(*_u8(a,uint32(c5)))
*_u8(a,uint32(N+1))=uint8(eA)
c6=c5+z
eB=int32(*_u8(a,uint32(c6)))
*_u8(a,uint32(N+2))=uint8(eB)
c7=c6+z
eC=int32(*_u8(a,uint32(c7)))
*_u8(a,uint32(N+3))=uint8(eC)
c8=c7+z
aL=aK+4
if c&-4!=aL{aJ=c8
aK=aL
goto bc
}
if c1==0{goto ag
}
c9=c8
da=aL
goto ae
ai:af=9187201950435737471
*_i64(a,uint32(l1)+24)=af
*_i64(a,uint32(l1)+16)=af
*_i64(a,uint32(l1)+8)=af
*_i64(a,uint32(l1))=af
return
aj:aU=0
goto ao
ak:O=dh
bd:P=l1+O
Q=aQ+O
eG=int32(*_u8(a,uint32(Q)))
*_u8(a,uint32(P))=uint8(eG)
di=1
eH=int32(*_u8(a,uint32(Q+di)))
*_u8(a,uint32(P+di))=uint8(eH)
dj=2
eI=int32(*_u8(a,uint32(Q+dj)))
*_u8(a,uint32(P+dj))=uint8(eI)
dk=3
eJ=int32(*_u8(a,uint32(Q+dk)))
*_u8(a,uint32(P+dk))=uint8(eJ)
R=O+4
if e&28!=R{O=R
goto bd
}
if dg==0{goto an
}
dl=aQ+R
dm=R
goto al
i:dx=8-aZ
if dx!=0{goto be
}
bf:dy=l1+24
if 0<b{dz=dy
goto au
}
a4=0
dH=dy
goto az
ap:aZ=0
goto i
aq:S=ds
bg:T=l1+S
U=aV+S
eN=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(T+16))=uint8(eN)
eO=int32(*_u8(a,uint32(U+1)))
*_u8(a,uint32(T+17))=uint8(eO)
eP=int32(*_u8(a,uint32(U+2)))
*_u8(a,uint32(T+18))=uint8(eP)
eQ=int32(*_u8(a,uint32(U+3)))
*_u8(a,uint32(T+19))=uint8(eQ)
V=S+4
if b&2147483644!=V{S=V
goto bg
}
if dr==0{goto at
}
dt=aV+V
du=V
goto ar
be:eS=int32(*_u8(a,uint32(b+df-1)))
base.MemoryFill(m,l1+aZ+16,eS,dx)
goto bf
av:W=dC
bh:X=l1+W
Y=a0+W
eU=int32(*_u8(a,uint32(Y)))
*_u8(a,uint32(X+24))=uint8(eU)
eV=int32(*_u8(a,uint32(Y+1)))
*_u8(a,uint32(X+25))=uint8(eV)
eW=int32(*_u8(a,uint32(Y+2)))
*_u8(a,uint32(X+26))=uint8(eW)
eX=int32(*_u8(a,uint32(Y+3)))
*_u8(a,uint32(X+27))=uint8(eX)
Z=W+4
if b&-4!=Z{W=Z
goto bh
}
if dB==0{goto ay
}
dD=a0+Z
dE=Z
goto aw
}
func Fn35089(m*base.Module,l0 int32,l1 int32){a:=m.M
var aL,b,bD,al,i,P,bE,c,aM,aN,x,d,aO,bF,aP,aQ int32
var aR,Q,aS,aT,e,R,aU,bG,aV,aW,aX,S,am,aY,aZ,a0 int32
var bH,an,a1,a2,bI,ao,a3,bJ,ap,bK,bL,a4,bM,a5,a6,a7 int32
var a8,a9,ba,T,U,V,y,W,X,Y,Z,z,A,B,w,C int32
var D,o,bb,aa,ab,aq,ac,p,f,g,E,j,F,bc,bd,q int32
var be,bf,bN,bg,bO,ar,bh,bi,as,at,au,bj,r,h,G,H int32
var bk,bl,s,bm,bn,bP,bQ,bo,bp,av,aw,bq,ad,I,J,K int32
var L,ae,ax,af,ay,az,aA,aB,t,u,k,v,l,N,aC,aD int32
var br,bR,bs,bS,bT,bt,bu,aE,bU,bV,aF,aG,aH,aI,aJ,aK int32
var bv,bw,bx,by,bz,bA,bB,ag,ah,n,ai,O,aj,bW,bX,bC int32
var bY,ak int32
aL=0
b= *_i32(a,uint32(l0)+4)
bD= *_i32(a,uint32(b)+48)
if bD<=7{goto k
}
al= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+8)
P=al-i
if P==0{goto l
}
m:c= *_i32(a,uint32(l0)+16)
aM= *_i32(a,uint32(l0)+20)
if uint32(aM)<=uint32(c){goto n
}
aN=1
x=(aM-c)>>(uint(aN)%32)
d= *_i32(a,uint32(l0)+24)
aO= *_i32(a,uint32(b)+44)
if aO!=0{goto o
}
aP=int32(*_u8(a,uint32(b)+36))
if aP!=0{aQ=aP
goto h
}
Z=0
z=c
A=d
B=i
w=P
C=aL
D=x
o=aL
p:if Z&65535!=0{goto q
}
bb=D<<1
if uint32(w)<uint32(bb){goto r
}
aa=bb
s:if aa==0{goto t
}
ab=w-aa
aq=int32(uint32(aa)>>1)
ac=D-aq
if A!=0{goto u
}
r=aq
h=z
G=B
v:H=G+2
bk=int32(*_u16(a,uint32(G)))
bl=8
s=bk<<(uint(bl)%32)|int32(uint32(bk)>>(uint(bl)%32))
if s&63488!=55296{goto w
}
bm=0
if s&1024!=0{ad=s
I=r
J=h
K=bm
L=H
ae=o
goto a
}
if uint32(r)<2{ad=s
I=r
J=h
K=bm
L=H
ae=o
goto a
}
bn=int32(*_u8(a,uint32(H)))
if bn&252!=220{goto x
}
bP=int32(*_u8(a,uint32(G)+3))
*_u16(a,uint32(h))=uint16(s)
bQ=bP|bn<<8
*_u16(a,uint32(h)+2)=uint16(bQ)
bo=4
bp=r-1
av=h+bo
aw=G+bo
y:bq=bp-1
if bq!=0{r=bq
h=av
G=aw
goto v
}
ag=0
ah=av
n=aw
ai=ab
O=C
aj=ac
b:if ai==0{ak=n
goto c
}
bW= *_i32(a,uint32(l1))
if 0<bW{ak=n
goto c
}
if aj==0{goto z
}
bX=int32(*_u8(a,uint32(n)))
bC=1
bY=O+bC
*_u8(a,uint32(b)+36)=uint8(bY)
*_u8(a,uint32(b+base.I32_extend8_s(O)+37))=uint8(bX)
ak=n+bC
c: *_i32(a,uint32(l0)+24)=ag
*_i32(a,uint32(l0)+16)=ah
*_i32(a,uint32(l0)+8)=ak
A:return
k:Fn35090(m,l0,l1)
a=m.M
return
l:bE= *_i32(a,uint32(b)+44)
if bE==0{goto A
}
goto m
n: *_i32(a,uint32(l1))=15
return
h:aR=4
Q=base.I32_extend8_s(aQ)
aS=aR-Q
aT=al+Q-i-aR
e=0
R=i^ -1+al
B:aU=e+i
bG=int32(*_u8(a,uint32(aU)))
*_u8(a,uint32(Q+b+37+e))=uint8(bG)
aV=e+Q
switch aV-1{case 0:goto C
default:case 2:goto D
}
E:a5=1
a6=e+a5
if P!=a6{e=a6
R=R-a5
goto B
}
a7=0
a8=a7
a9=a7
ba=P
F:T=a8
U=c
V=a9
y=aV+1
W=x
X=ba
Y=d
d: *_u8(a,uint32(b)+36)=uint8(y)
Z=T
z=U
A=Y
B=e+i+1
w=V
C=y
D=W
o=X
goto p
o: *_i32(a,uint32(b)+44)=0
bF=1
*_u8(a,uint32(b)+36)=uint8(bF)
*_u8(a,uint32(b)+37)=uint8(aO)
aQ=aN
goto h
G:a8=S
a9=R
ba=e+1
goto F
H:if S&1024!=0{goto G
}
goto E
D:a0=int32(*_u8(a,uint32(b)+39))
if a0&252==220{goto I
}
*_i32(a,uint32(l1))=12
bK= *_i32(a,uint32(l0)+8)
if 2<=bK-i+(e^-1){goto J
}
bL=int32(*_u8(a,uint32(b)+39))
*_i32(a,uint32(b)+44)=bL|256
a4=aU
K: *_i32(a,uint32(l0)+24)=d
*_i32(a,uint32(l0)+16)=c
*_i32(a,uint32(l0)+8)=a4
bM=2
*_u8(a,uint32(b)+36)=uint8(bM)
return
C:aW=int32(*_u16(a,uint32(b)+37))
aX=8
S=aW<<(uint(aX)%32)|int32(uint32(aW)>>(uint(aX)%32))
if S&63488==55296{goto H
}
*_u16(a,uint32(c))=uint16(S)
am=0
aY=1
if d!=0{goto L
}
aZ=am
M:T=am
U=c+2
V=R
y=am
W=x-aY
X=e+aY
Y=aZ
goto d
L: *_i32(a,uint32(d))= -1
aZ=d+4
goto M
I:bH=int32(*_u8(a,uint32(b)+40))
an=8
a1=bH|a0<<(uint(an)%32)
a2=int32(*_u16(a,uint32(b)+37))
bI=a2<<(uint(an)%32)|int32(uint32(a2)>>(uint(an)%32))
*_u16(a,uint32(c))=uint16(bI)
if!(2<=uint32(x)){bJ=1
*_u8(a,uint32(b)+65)=uint8(bJ)
*_u16(a,uint32(b)+116)=uint16(a1)
*_i32(a,uint32(l1))=15
ap=0
T=ap
U=c+2
V=aT
y=ap
W=ap
X=aS
Y=d
goto d
}
*_u16(a,uint32(c)+2)=uint16(a1)
ao=0
if d!=0{goto N
}
a3=ao
O:T=ao
U=c+4
V=aT
y=ao
W=x-2
X=aS
Y=a3
goto d
N: *_i64(a,uint32(d))= -1
a3=d+8
goto O
J:a4=e+i-1
goto K
i: *_i32(a,uint32(l1))=bA
ag=bw
ah=bx
n=bB
ai=by
O=bz
aj=N
goto b
j:bw=k
bx=u
by=bv
bz=aD
bA=12
bB=l
goto i
e:ag=aG
ah=aF
n=aI
ai=aH
O=aJ
aj=aK
goto b
f:if t&65535==0{aF=u
aG=k
aH=v
aI=l
aJ=C
aK=N
goto e
}
aD=2
*_u8(a,uint32(b)+36)=uint8(aD)
br=8
bR=t<<(uint(br)%32)|int32(uint32(t&65280)>>(uint(br)%32))
*_u16(a,uint32(b)+37)=uint16(bR)
if t&1024!=0{bv=v
goto j
}
if uint32(v)<2{aF=u
aG=k
aH=v
aI=l
aJ=aD
aK=N
goto e
}
bs=int32(*_u8(a,uint32(l)))
if bs&252!=220{goto P
}
bS=int32(*_u8(a,uint32(l)+1))
bT=bS|bs<<8
*_u16(a,uint32(u))=uint16(t)
bt=0
if k!=0{goto Q
}
bu=bt
R:aE=2
bU=1
*_u8(a,uint32(b)+65)=uint8(bU)
*_u16(a,uint32(b)+116)=uint16(bT)
bV=0
*_u8(a,uint32(b)+36)=uint8(bV)
bw=bu
bx=u+aE
by=v-aE
bz=bt
bA=15
bB=l+aE
goto i
q:t=Z
u=z
k=A
v=w
l=B
N=D
aC=o
goto f
r:aa=w& -2
goto s
t:t=Z
u=z
k=A
v=w
l=B
N=D
aC=o
goto f
g:t=ax
u=ay
k=az
v=ab+af<<1-2
l=aA
N=af+ac
aC=aB
goto f
a:if I==0{aF=J
aG=K
aH=ab
aI=L
aJ=C
aK=ac
goto e
}
ax=ad
af=I
ay=J
az=K
aA=L
aB=ae
goto g
u:p=aq
f=z
g=A
E=B
j=o
S:F=E+2
bc=int32(*_u16(a,uint32(E)))
bd=8
q=bc<<(uint(bd)%32)|int32(uint32(bc)>>(uint(bd)%32))
if q&63488!=55296{goto T
}
if q&1024!=0{ad=q
I=p
J=f
K=g
L=F
ae=j
goto a
}
if uint32(p)<2{ad=q
I=p
J=f
K=g
L=F
ae=j
goto a
}
bf=int32(*_u8(a,uint32(F)))
if bf&252!=220{ax=q
af=p
ay=f
az=g
aA=F
aB=j
goto g
}
bN=int32(*_u8(a,uint32(E)+3))
*_u16(a,uint32(f))=uint16(q)
*_i32(a,uint32(g)+4)=j
*_i32(a,uint32(g))=j
bg=8
bO=bN|bf<<(uint(bg)%32)
*_u16(a,uint32(f)+2)=uint16(bO)
ar=4
bh=ar
bi=p-1
as=f+ar
at=E+ar
au=g+bg
U:bj=bi-1
if bj!=0{p=bj
f=as
g=au
E=at
j=bh+j
goto S
}
ag=au
ah=as
n=at
ai=ab
O=C
aj=ac
goto b
T: *_i32(a,uint32(g))=j
*_u16(a,uint32(f))=uint16(q)
be=2
bh=be
bi=p
as=f+be
at=F
au=g+4
goto U
w: *_u16(a,uint32(h))=uint16(s)
bp=r
av=h+2
aw=H
goto y
x:ax=s
af=r
ay=h
az=0
aA=H
aB=o
goto g
P:bv=1
goto j
Q: *_i32(a,uint32(k))=aC
bu=k+4
goto R
z: *_i32(a,uint32(l1))=15
ak=n
goto c
}
func Fn35090(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,L,N,b,z,s,k,t,i,c,l,O,P,u,v,A int32
var B,Q,n,C,R,D,S,E,T,F,U,G,H,o,p,w int32
var V,W,j,e,f,g,q,I,r,X,J,d,h,Y,x,y int32
var Z,aa int32
K=m.G0
L=m.G4
if K-L<65536{goto j
}
N=m.G0
m.G0=N-32
b= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(b)+48)
s= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+12)
if uint32(k)<=uint32(s){d=z
h=s
goto a
}
t= *_i32(a,uint32(l0)+24)
i=z
c=s
l=0
e:O= *_i32(a,uint32(l1))
if 0<O{f=i
g=c
q=l
goto f
}
switch i{case 0:goto k
case 1:goto l
default:j=i
e=c
case 8:goto m
case 9:goto n
}
b:if uint32(e)<uint32(k){i=j
c=e
goto e
}
f=j
g=e
q=l
f:if t==0{d=f
h=g
goto a
}
if q==0{d=f
h=g
goto a
}
I= *_i32(a,uint32(l0)+24)
if uint32(I)<=uint32(t){d=f
h=g
goto a
}
r=t
o:X= *_i32(a,uint32(r))
*_i32(a,uint32(r))=X+q
J=r+4
if uint32(J)<uint32(I){r=J
goto o
}
d=f
h=g
a: *_i32(a,uint32(l0)+8)=h
if h!=k{goto c
}
Y=int32(*_u8(a,uint32(l0)+2))
if Y==0{goto c
}
switch d-8{case 0:goto p
case 1:goto q
default:}
c: *_i32(a,uint32(b)+48)=d
g:aa=m.G0
m.G0=aa+32
return
j:base.Wasm_trap_unreachable()
for{}
d: *_u8(a,uint32(b)+38)=uint8(x)
Z=2
*_u8(a,uint32(b)+36)=uint8(Z)
*_i32(a,uint32(b)+48)=y
*_i32(a,uint32(l0)+8)=c+1
*_i32(a,uint32(l1))=18
goto g
r:x=254
y=8
goto d
n: *_i32(a,uint32(l0)+8)=c
Fn35094(m,l0,l1)
a=m.M
W= *_i32(a,uint32(l0)+8)
j=9
e=W
goto b
m: *_i32(a,uint32(l0)+8)=c
Fn35089(m,l0,l1)
a=m.M
V= *_i32(a,uint32(l0)+8)
j=8
e=V
goto b
l:v=int32(*_u8(a,uint32(c)))
A=int32(*_u8(a,uint32(b)+37))
if A!=254{goto h
}
B=255
if v&B!=B{goto h
}
Q= *_i32(a,uint32(b)+24)
if Q==26235196{goto s
}
D=8
t:S=0
*_u8(a,uint32(b)+36)=uint8(S)
E=c+1
T= *_i32(a,uint32(l0)+8)
o=D
p=E
w=E-T
u: *_i32(a,uint32(b)+48)=o
if uint32(p)<uint32(k){i=o
c=p
l=w
goto e
}
f=o
g=p
q=w
goto f
k:P=int32(*_u8(a,uint32(c)))
u=1
*_u8(a,uint32(b)+36)=uint8(u)
*_u8(a,uint32(b)+37)=uint8(P)
j=u
e=c+u
goto b
s:x=255
y=9
goto d
i:F= *_i32(a,uint32(l0)+8)
if F!=c{goto v
}
G=c
w:if n==26235196{goto x
}
H=8
y:o=H
p=G
w=l
goto u
h:n= *_i32(a,uint32(b)+24)
C=255
if base.B2i32(A==C)&base.B2i32(v&C==254)==0{goto z
}
if n==26234796{goto r
}
D=9
goto t
z:if base.B2i32(n!=26235596)&base.B2i32(n!=26235996)!=0{goto i
}
R= *_i32(a,uint32(b)+28)
if R&15!=1{goto i
}
x=v
y=8
goto d
v:U=0
*_u8(a,uint32(b)+36)=uint8(U)
G=F
goto w
x:H=9
goto y
q:Fn35094(m,l0,l1)
a=m.M
goto c
p:Fn35089(m,l0,l1)
a=m.M
*_i32(a,uint32(b)+48)=d
goto g
}
func Fn35094(m*base.Module,l0 int32,l1 int32){a:=m.M
var aK,b,bu,al,i,N,bv,c,aL,aM,z,d,aN,bw,aO,aP int32
var aQ,O,aR,aS,e,P,aT,bx,aU,Q,am,aV,aW,aX,by,aY int32
var bz,an,aZ,bA,ao,bB,bC,a0,bD,a1,a2,a3,a4,a5,a6,R int32
var S,T,A,U,V,W,X,B,C,D,v,E,F,o,a7,Y int32
var Z,ap,aa,p,w,f,g,j,ab,q,a8,a9,bE,ba,bF,aq int32
var bb,bc,ar,as,at,bd,r,x,h,ac,s,be,bf,bG,bH,bg int32
var bh,au,av,bi,G,ad,H,I,J,ae,af,aw,ax,ay,az,aA int32
var y,t,k,u,l,K,aB,aC,bj,bI,bJ,bk,bl,aD,bK,bL int32
var aE,aF,aG,aH,aI,aJ,bm,bn,bo,bp,bq,br,bs,ag,n,ah int32
var ai,L,aj,bM,bN,bt,bO,ak int32
aK=0
b= *_i32(a,uint32(l0)+4)
bu= *_i32(a,uint32(b)+48)
if bu<=7{goto k
}
al= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(l0)+8)
N=al-i
if N==0{goto l
}
m:c= *_i32(a,uint32(l0)+16)
aL= *_i32(a,uint32(l0)+20)
if uint32(aL)<=uint32(c){goto n
}
aM=1
z=(aL-c)>>(uint(aM)%32)
d= *_i32(a,uint32(l0)+24)
aN= *_i32(a,uint32(b)+44)
if aN!=0{goto o
}
aO=int32(*_u8(a,uint32(b)+36))
if aO!=0{aP=aO
goto h
}
X=0
B=i
C=c
D=d
v=N
E=aK
F=z
o=aK
p:if X!=0{goto q
}
a7=F<<1
if uint32(v)<uint32(a7){goto r
}
Y=a7
s:if Y==0{goto t
}
Z=v-Y
ap=int32(uint32(Y)>>1)
aa=F-ap
if D!=0{goto u
}
r=ap
x=B
h=C
v:ac=x+2
s=int32(*_u16(a,uint32(x)))
if s&63488!=55296{goto w
}
be=0
if s&1024!=0{G=r
ad=s
H=h
I=be
J=ac
ae=o
goto a
}
if uint32(r)<2{G=r
ad=s
H=h
I=be
J=ac
ae=o
goto a
}
bf=int32(*_u8(a,uint32(x)+3))
if bf&252!=220{goto x
}
bG=int32(*_u8(a,uint32(x)+2))
*_u16(a,uint32(h))=uint16(s)
bH=bG|bf<<8
*_u16(a,uint32(h)+2)=uint16(bH)
bg=4
bh=r-1
au=h+bg
av=x+bg
y:bi=bh-1
if bi!=0{r=bi
x=av
h=au
goto v
}
ag=0
n=av
ah=au
ai=Z
L=E
aj=aa
b:if ai==0{ak=n
goto c
}
bM= *_i32(a,uint32(l1))
if 0<bM{ak=n
goto c
}
if aj==0{goto z
}
bN=int32(*_u8(a,uint32(n)))
bt=1
bO=L+bt
*_u8(a,uint32(b)+36)=uint8(bO)
*_u8(a,uint32(b+base.I32_extend8_s(L)+37))=uint8(bN)
ak=n+bt
c: *_i32(a,uint32(l0)+24)=ag
*_i32(a,uint32(l0)+16)=ah
*_i32(a,uint32(l0)+8)=ak
A:return
k:Fn35090(m,l0,l1)
a=m.M
return
l:bv= *_i32(a,uint32(b)+44)
if bv==0{goto A
}
goto m
n: *_i32(a,uint32(l1))=15
return
h:aQ=4
O=base.I32_extend8_s(aP)
aR=aQ-O
aS=al+O-i-aQ
e=0
P=i^ -1+al
B:aT=e+i
bx=int32(*_u8(a,uint32(aT)))
*_u8(a,uint32(O+b+37+e))=uint8(bx)
aU=e+O
switch aU-1{case 0:goto C
default:case 2:goto D
}
E:a1=1
a2=e+a1
if N!=a2{e=a2
P=P-a1
goto B
}
a3=0
a4=a3
a5=a3
a6=N
F:R=a4
S=c
T=a5
A=aU+1
U=z
V=a6
W=d
d: *_u8(a,uint32(b)+36)=uint8(A)
X=R
B=e+i+1
C=S
D=W
v=T
E=A
F=U
o=V
goto p
o: *_i32(a,uint32(b)+44)=0
bw=1
*_u8(a,uint32(b)+36)=uint8(bw)
*_u8(a,uint32(b)+37)=uint8(aN)
aP=aM
goto h
G:a4=Q
a5=P
a6=e+1
goto F
H:if Q&1024!=0{goto G
}
goto E
D:aX=int32(*_u8(a,uint32(b)+40))
if aX&252==220{goto I
}
*_i32(a,uint32(l1))=12
bB= *_i32(a,uint32(l0)+8)
if 2<=bB-i+(e^-1){goto J
}
bC=int32(*_u8(a,uint32(b)+39))
*_i32(a,uint32(b)+44)=bC|256
a0=aT
K: *_i32(a,uint32(l0)+24)=d
*_i32(a,uint32(l0)+16)=c
*_i32(a,uint32(l0)+8)=a0
bD=2
*_u8(a,uint32(b)+36)=uint8(bD)
return
C:Q=int32(*_u16(a,uint32(b)+37))
if Q&63488==55296{goto H
}
*_u16(a,uint32(c))=uint16(Q)
am=0
aV=1
if d!=0{goto L
}
aW=am
M:R=am
S=c+2
T=P
A=am
U=z-aV
V=e+aV
W=aW
goto d
L: *_i32(a,uint32(d))= -1
aW=d+4
goto M
I:by=int32(*_u8(a,uint32(b)+39))
aY=by|aX<<8
bz=int32(*_u16(a,uint32(b)+37))
*_u16(a,uint32(c))=uint16(bz)
if!(2<=uint32(z)){bA=1
*_u8(a,uint32(b)+65)=uint8(bA)
*_u16(a,uint32(b)+116)=uint16(aY)
*_i32(a,uint32(l1))=15
ao=0
R=ao
S=c+2
T=aS
A=ao
U=ao
V=aR
W=d
goto d
}
*_u16(a,uint32(c)+2)=uint16(aY)
an=0
if d!=0{goto N
}
aZ=an
O:R=an
S=c+4
T=aS
A=an
U=z-2
V=aR
W=aZ
goto d
N: *_i64(a,uint32(d))= -1
aZ=d+8
goto O
J:a0=e+i-1
goto K
i: *_i32(a,uint32(l1))=br
ag=bn
n=bs
ah=bo
ai=bp
L=bq
aj=K
goto b
j:bn=k
bo=t
bp=bm
bq=aC
br=12
bs=l
goto i
e:ag=aF
n=aH
ah=aE
ai=aG
L=aI
aj=aJ
goto b
f:if y==0{aE=t
aF=k
aG=u
aH=l
aI=E
aJ=K
goto e
}
aC=2
*_u8(a,uint32(b)+36)=uint8(aC)
*_u16(a,uint32(b)+37)=uint16(y)
if y&1024!=0{bm=u
goto j
}
if uint32(u)<2{aE=t
aF=k
aG=u
aH=l
aI=aC
aJ=K
goto e
}
bj=int32(*_u8(a,uint32(l)+1))
if bj&252!=220{goto P
}
bI=int32(*_u8(a,uint32(l)))
bJ=bI|bj<<8
*_u16(a,uint32(t))=uint16(y)
bk=0
if k!=0{goto Q
}
bl=bk
R:aD=2
bK=1
*_u8(a,uint32(b)+65)=uint8(bK)
*_u16(a,uint32(b)+116)=uint16(bJ)
bL=0
*_u8(a,uint32(b)+36)=uint8(bL)
bn=bl
bo=t+aD
bp=u-aD
bq=bk
br=15
bs=l+aD
goto i
q:y=X
t=C
k=D
u=v
l=B
K=F
aB=o
goto f
r:Y=v& -2
goto s
t:y=X
t=C
k=D
u=v
l=B
K=F
aB=o
goto f
g:y=aw
t=ax
k=ay
u=Z+af<<1-2
l=az
K=af+aa
aB=aA
goto f
a:if G==0{aE=H
aF=I
aG=Z
aH=J
aI=E
aJ=aa
goto e
}
af=G
aw=ad
ax=H
ay=I
az=J
aA=ae
goto g
u:p=ap
w=B
f=C
g=D
j=o
S:ab=w+2
q=int32(*_u16(a,uint32(w)))
if q&63488!=55296{goto T
}
if q&1024!=0{G=p
ad=q
H=f
I=g
J=ab
ae=j
goto a
}
if uint32(p)<2{G=p
ad=q
H=f
I=g
J=ab
ae=j
goto a
}
a9=int32(*_u8(a,uint32(w)+3))
if a9&252!=220{af=p
aw=q
ax=f
ay=g
az=ab
aA=j
goto g
}
bE=int32(*_u8(a,uint32(w)+2))
*_u16(a,uint32(f))=uint16(q)
*_i32(a,uint32(g)+4)=j
*_i32(a,uint32(g))=j
ba=8
bF=bE|a9<<(uint(ba)%32)
*_u16(a,uint32(f)+2)=uint16(bF)
aq=4
bb=p-1
bc=aq
ar=w+aq
as=f+aq
at=g+ba
U:bd=bb-1
if bd!=0{p=bd
w=ar
f=as
g=at
j=bc+j
goto S
}
ag=at
n=ar
ah=as
ai=Z
L=E
aj=aa
goto b
T: *_i32(a,uint32(g))=j
*_u16(a,uint32(f))=uint16(q)
a8=2
bb=p
bc=a8
ar=ab
as=f+a8
at=g+4
goto U
w: *_u16(a,uint32(h))=uint16(s)
bh=r
au=h+2
av=ac
goto y
x:af=r
aw=s
ax=h
ay=0
az=ac
aA=o
goto g
P:bm=1
goto j
Q: *_i32(a,uint32(k))=aB
bl=k+4
goto R
z: *_i32(a,uint32(l1))=15
ak=n
goto c
}
func Fn37213(m*base.Module,l0 int32,l1 int32){a:=m.M
var ab,tz,tA,tB,j,bC,jB,tC,B,tD,C,ec,jC,tE,tF,bD int32
var bE,jD,jE,jF,tG,jG,jH,tH,ac,tI,tJ,ad,tK,jI,tL,jJ int32
var tM,tN,jK,tO,tP,tQ,bF,aA,tR,jL,aB,ed,ee,ef,jM,tS int32
var jN,aC,eg,eh,ei,jO,tT,jP,aD,jQ,jR,ej,jS,jT,bG,tU int32
var ek,bH,tV,el,tW,c,em,jU,tX,tY,bI,bJ,jV,jW,jX,tZ int32
var jY,jZ,t0,aE,j0,t1,t2,bK,bL,j1,j2,j3,t3,j4,j5,t4 int32
var aF,t5,g,P,en,t6,b,j6,j7,j8,j9,bM,t7,ka,kb,kc int32
var t8,t9,eo,o,bN,ua,ae,D,kd,ub,ke,uc,kf,ep,kg,kh int32
var ud,ue,ki,kj,eq,kk,uf,kl,km,kn,er,ko,ug,kp,kq,kr int32
var es,ks,uh,kt,ku,kv,et,kw,ui,kx,ky,uj,kz,eu,kA,uk int32
var kB,kC,ul,kD,um,un,ev,uo,kE,h,kF,kG,kH,kI,aG,kJ int32
var kK,kL,kM,kN,ew,up,d,af,bO,bP,aH,p,q,u,ex,kO int32
var ey,bQ,bR,ez,eA,bS,uq,kP,kQ,aI,kR,kS,kT,kU,kV,bT int32
var eB,eC,eD,ur,kW,kX,eE,kY,eF,eG,kZ,eH,bU,bV,eI,eJ int32
var bW,us,k0,k1,aJ,k2,k3,k4,k5,k6,bX,eK,eL,eM,ut,k7 int32
var k8,eN,k9,eO,E,ag,eP,la,eQ,bY,bZ,eR,eS,b0,uu,lb int32
var lc,aK,ld,le,lf,lg,lh,b1,eT,eU,eV,uv,li,lj,eW,lk int32
var eX,eY,ll,eZ,b2,b3,e0,e1,b4,uw,lm,ln,aL,lo,lp,lq int32
var lr,ls,b5,e2,e3,e4,ux,lt,lu,e5,lv,e6,e7,e8,e9,fa int32
var uy,lw,lx,fb,ly,fc,lz,fd,lA,fe,b6,b7,ff,fg,b8,uz int32
var lB,lC,aM,lD,lE,lF,lG,lH,b9,fh,fi,fj,uA,lI,lJ,fk int32
var lK,fl,fm,ca,fn,cb,cc,fo,fp,cd,uB,lL,lM,aN,lN,lO int32
var lP,lQ,lR,ce,fq,fr,fs,uC,lS,lT,ft,lU,fu,aO,aP,aQ int32
var cf,lV,fv,cg,ch,fw,fx,ci,uD,lW,lX,aR,lY,lZ,l2,l3 int32
var l4,aS,cj,ck,cl,Q,F,G,uE,fy,l5,fz,cm,cn,fA,fB int32
var co,uF,l6,l7,aT,l8,l9,ma,mb,mc,cp,fC,fD,fE,uG,md int32
var me,fF,mf,fG,mg,mh,fH,cq,cr,fI,fJ,cs,uH,mi,mj,aU int32
var mk,ml,mm,mn,mo,aV,mp,fK,fL,mq,fM,fN,fO,fP,uI,fQ int32
var mr,fR,fS,ms,mt,mu,mv,R,ah,ai,aj,ak,mw,mx,uJ,e int32
var al,v,aW,fT,S,T,fU,my,fV,ct,cu,fW,fX,cv,uK,mz int32
var mA,aX,mB,mC,mD,mE,mF,cw,fY,fZ,f0,uL,mG,mH,f1,mI int32
var f2,f3,mJ,f4,cx,cy,f5,f6,cz,uM,mK,mL,aY,mM,mN,mO int32
var mP,mQ,cA,f7,f8,f9,uN,mR,mS,ga,mT,gb,gc,mU,gd,cB int32
var cC,ge,gf,cD,uO,mV,mW,aZ,mX,mY,mZ,m0,m1,cE,gg,gh int32
var gi,uP,m2,m3,gj,m4,gk,m5,gl,cF,cG,gm,gn,cH,uQ,m6 int32
var m7,a0,m8,m9,na,nb,nc,a1,gp,nd,gq,cI,cJ,gr,gs,cK int32
var uR,ne,nf,a2,ng,nh,ni,nj,nk,cL,gt,gu,gv,uS,nl,nm int32
var gw,nn,gx,no,gy,cM,cN,gz,gA,cO,uT,np,nq,a3,nr,ns int32
var nt,nu,nv,a4,gB,nw,gC,cP,cQ,gD,gE,cR,uU,nx,ny,a5 int32
var nz,nA,nB,nC,nD,cS,gF,gG,gH,uV,nE,nF,gI,nG,gJ,gK int32
var gL,nH,gM,cT,cU,gN,gO,cV,uW,nI,nJ,a6,nK,nL,nM,nN int32
var nO,a7,nP,nQ,nR,nS,nT,cW,gP,gQ,gR,gS,gT,gU,uX,am int32
var cX,cY,cZ,a8,c0,c1,nU,i,r,c2,uY,an,H,nV,uZ,nW int32
var u0,nX,gV,nY,nZ,u1,u2,n0,n1,gW,n2,u3,n3,n4,n5,gX int32
var n6,u4,n7,n8,n9,gY,oa,u5,ob,oc,od,gZ,oe,u6,of,og int32
var u7,oh,g0,oi,u8,oj,ok,u9,ol,va,vb,g1,vc,om,k,U int32
var vd,g2,on,g3,c3,c4,g4,g5,c5,ve,oo,op,a9,oq,or,os int32
var ot,ou,c6,g6,g7,g8,vf,ov,ow,g9,ox,ha,hb,V,hc,c7 int32
var hd,c8,he,vg,oy,oz,ba,oA,hf,oB,oC,c9,da,db,hg,hh int32
var hi,oD,vh,hj,oE,oF,oG,oH,oI,dc,hk,oJ,vi,hl,oK,ao int32
var hm,hn,ho,oL,hp,dd,oM,oN,hq,de,oO,vj,hr,oP,hs,x int32
var vk,oQ,s,df,vl,ap,I,oR,vm,oS,vn,oT,ht,oU,oV,vo int32
var vp,oW,oX,hu,oY,vq,oZ,o0,o1,hv,o2,vr,o3,o4,o5,hw int32
var o6,vs,o7,o8,o9,hx,pa,vt,pb,pc,vu,pd,hy,pe,vv,pf int32
var pg,vw,ph,vx,vy,hz,vz,pi,y,pj,vA,vB,f,z,pk,pl int32
var hA,pm,hB,dg,dh,hC,hD,di,vC,pn,po,bb,pp,pq,pr,ps int32
var pt,dj,hE,hF,hG,vD,pu,pv,hH,pw,hI,hJ,px,hK,dk,dl int32
var hL,hM,dm,vE,py,pz,bc,pA,pB,pC,pD,pE,dn,hN,hO,hP int32
var vF,pF,pG,hQ,pH,hR,pI,hS,pJ,hT,do,dp,hU,hV,dq,vG int32
var pK,pL,bd,pM,pN,pO,pP,pQ,dr,hW,hX,hY,vH,pR,pS,hZ int32
var pT,h0,be,pU,pV,pW,vI,h1,pX,pY,pZ,vJ,h2,p0,p1,p2 int32
var vK,h3,p3,p4,p5,vL,h4,J,W,p6,h5,ds,dt,h6,h7,du int32
var vM,p7,p8,bf,p9,qa,qb,qc,qd,aq,qe,h8,vN,dv,qf,qg int32
var qh,vO,qi,h9,vP,qj,t,dw,vQ,ar,K,qk,vR,ql,vS,qm int32
var ia,qn,qo,vT,vU,qp,qq,ib,qr,vV,qs,qt,qu,ic,qv,vW int32
var qw,qx,qy,id,qz,vX,qA,qB,qC,ie,qD,vY,qE,qF,vZ,qG int32
var ig,qH,v0,qI,qJ,v1,qK,v2,v3,ih,v4,qL,L,v5,v6,as int32
var dx,ii,ij,ik,v7,qM,qN,il,qO,im,qP,in,io,ip,v8,qQ int32
var qR,iq,qS,ir,bg,w,is,v9,wa,qT,at,au,X,av,Y,wb int32
var qU,qV,qW,qX,qY,wc,qZ,it,q0,q1,wd,we,wf,wg,n,wh int32
var dy,q2,iu,dz,dA,iv,iw,dB,wi,q3,q4,bh,q5,q6,q7,q8 int32
var q9,ra,wj,wk,rb,ix,wl,bi,rc,iy,dC,dD,iz,iA,dE,wm int32
var rd,re,bj,rf,rg,rh,ri,rj,bk,wn,wo,rk,rl,bl,rm,rn int32
var ro,iB,bm,bn,rp,rq,iC,rr,rs,rt,ru,iD,dF,rv,rw,rx int32
var iE,dG,ry,rz,iF,rA,rB,dH,dI,wp,rC,rD,rE,rF,l,N int32
var dJ,rG,dK,wq,rH,wr,rI,ws,wt,iG,wu,wv,ww,wx,rJ,wy int32
var wz,wA,wB,bo,wC,wD,rK,wE,wF,wG,wH,wI,rL,wJ,wK,iH int32
var wL,rM,rN,rO,Z,aw,dL,rP,iI,dM,dN,iJ,iK,dO,wM,rQ int32
var rR,bp,rS,rT,rU,rV,rW,rX,wN,wO,wP,dP,rY,iL,dQ,dR int32
var iM,iN,dS,wQ,rZ,r0,bq,r1,r2,r3,r4,r5,r6,wR,wS,dT int32
var r7,iO,dU,dV,iP,iQ,dW,wT,r8,r9,br,sa,sb,sc,sd,se int32
var sf,wU,wV,sg,iR,sh,si,sj,sk,iS,dX,sl,sm,sn,iT,dY int32
var so,sp,iU,sq,sr,dZ,iV,ss,st,iW,su,sv,sw,sx,iX,d0 int32
var sy,sz,sA,iY,d1,sB,sC,iZ,sD,sE,d2,i0,wW,wX,i1,wY int32
var i2,sF,wZ,bs,sG,i3,d3,d4,i4,i5,d5,w0,sH,sI,bt,sJ int32
var sK,sL,sM,sN,i6,w1,w2,sO,sP,w3,sQ,w4,w5,w6,sR,w7 int32
var w8,w9,xa,xb,xc,xd,xe,xf,xg,xh int32
var bu,i7,i8,aa,d6,sS,sT,bv,d7,sU,sV,A,d8,sW,sX,bw float64
var sY,bx,O,sZ,s0,by,i9 float64
var s1,bz,ja,ax,s2,s3,s4,s5,jb,s6,s7,s8,jc,jd,je,s9 int64
var ta,jf,jg,d9,jh,tb,ji,tc,bA,jj,ay,td,te,tf,tg,jk int64
var th,ti,tj,jl,jm,jn,tk,tl,jo,jp,ea,jq,tm,jr,tn,bB int64
var js,az,to,tp,tq,tr,jt,ts,tt,tu,ju,jv,jw,tv,tw,jx int64
var jy,eb,jz,tx,jA,ty int64
_,_,_,_,_,_=wj,wn,wN,wR,wU,w1
ab=0
tz=m.G0
tA=m.G4
if tz-tA<65536{goto b1
}
tB=m.G0
j=tB-32
m.G0=j
bC=0
*_i32(a,uint32(j)+24)=bC
if l0==bC{B=bC
goto aK
}
jB= *_i32(a,uint32(l0)+12)
if jB==0{B=bC
goto aK
}
tC= *_i32(a,uint32(jB)+100)
B=tC
aK:if B==0{goto m
}
tD= *_i32(a,uint32(B)+100)
if tD==0{goto m
}
C= *_i32(a,uint32(B))
if C==0{goto m
}
ec= *_i32(a,uint32(C)+116)
switch l1-2{case 0:c=ec
em=ab
goto B
case 1:goto b2
default:}
Fn16139(m,l0,12)
a=m.M
xh=m.ExcPending
if xh!=0{goto a
}
m:m.G0=j+32
return
b1:base.Wasm_trap_unreachable()
for{}
B:jU= *_i32(a,uint32(l0)+16)
if jU==0{goto aL
}
tX= *_i32(a,uint32(jU))
if tX==4{goto aL
}
Fn16215(m,l0,1)
a=m.M
tY=m.ExcPending
if tY!=0{goto a
}
aL:bI=0
if l0==bI{aE=bI
goto aM
}
bJ= *_i32(a,uint32(l0)+20)
if bJ<=0{aE=bI
goto aM
}
jV=1
jW=bJ-jV
*_i32(a,uint32(l0)+20)=jW
jX= *_i32(a,uint32(l0)+28)
if bJ!=jV{goto b3
}
jY=bI
b4: *_i32(a,uint32(l0)+16)=jY
jZ=jX+jW<<2
t0= *_i32(a,uint32(jZ))
*_i32(a,uint32(jZ))=0
aE=t0
aM:j0= *_i32(a,uint32(l0)+16)
if j0==0{goto aN
}
t1= *_i32(a,uint32(j0))
if t1==3{goto aN
}
Fn16188(m,l0,1)
a=m.M
t2=m.ExcPending
if t2!=0{goto a
}
aN:bK=0
if l0==bK{aF=bK
goto aO
}
bL= *_i32(a,uint32(l0)+20)
if bL<=0{aF=bK
goto aO
}
j1=1
j2=bL-j1
*_i32(a,uint32(l0)+20)=j2
j3= *_i32(a,uint32(l0)+28)
if bL!=j1{goto b5
}
j4=bK
b6: *_i32(a,uint32(l0)+16)=j4
j5=j3+j2<<2
t4= *_i32(a,uint32(j5))
*_i32(a,uint32(j5))=0
aF=t4
aO:t5= *_i32(a,uint32(l0)+8)
if t5!=0{goto i
}
if c==0{goto i
}
if aE==0{goto i
}
if aF==0{goto i
}
g= *_i32(a,uint32(aE)+24)
bu= *_f64(a,uint32(aF)+16)
P=j+28
en=0
t6=m.G0
b=t6-48
m.G0=b
*_i32(a,uint32(b)+40)=en
if g==en{goto b7
}
j6=Fn37997(m,g)
a=m.M
j7=0
if j7<j6{goto b8
}
j8=j7
b9:j9=j8
ca:if j9<=0{goto cb
}
cc: *_i32(a,uint32(P))=0
if base.F64_ne(bu,bu)!=0{goto cd
}
s1=0
*_i64(a,uint32(b)+16)=s1
*_i64(a,uint32(b)+8)=s1
eo=0
*_u8(a,uint32(b)+34)=uint8(eo)
*_u16(a,uint32(b)+32)=uint16(eo)
*_i64(a,uint32(b)+24)=8589934591
*_i32(a,uint32(b)+44)=g
o=b+44
bN=b+8
ua= *_i32(a,uint32(o))
ae=ua
D=eo
ce:kd=int32(*_u8(a,uint32(ae)))
if kd!=39{goto cf
}
*_i32(a,uint32(o))=ae+1
ud=int32(*_u8(a,uint32(ae)+1))
if ud!=0{goto n
}
C:h= -1
d:if h<0{w=ab
goto b
}
kF= *_i32(a,uint32(c)+32)
if kF==0{goto cg
}
kG=Fn37997(m,kF)
a=m.M
kH=0
if kH<kG{goto ch
}
kI=kH
ci:aG=kI
cj:kJ= *_i32(a,uint32(b)+24)
kK= *_i32(a,uint32(b)+8)
kL= *_i32(a,uint32(b)+12)
kM=int32(*_u8(a,uint32(b)+33))
kN= *_i32(a,uint32(b)+28)
ew= *_i32(a,uint32(b)+44)
up=int32(*_u8(a,uint32(ew)))
if up!=0{goto ck
}
fQ=ew
mr=ab
fR=kM
fS=kN
ms=ab
mt=kJ
mu=kL
mv=kK
cl: *_u8(a,uint32(b)+33)=uint8(fR)
*_i32(a,uint32(b)+28)=fS
*_i32(a,uint32(b)+44)=fQ
*_i32(a,uint32(b)+12)=mu
*_i32(a,uint32(b)+24)=mt
*_i32(a,uint32(b)+8)=mv
R=fQ
ah=mr
ai=fR
aj=fS
ak=ms
o:mw= *_i32(a,uint32(b)+16)
mx= *_i32(a,uint32(b)+20)
uJ=int32(*_u8(a,uint32(R)))
if uJ==0{am=R
cX=ah
cY=ai
cZ=aj
a8=ak
c0=mx
c1=mw
goto D
}
e=R
al=ah
v=ai
aW=aj
fT=ak
S=mx
T=mw
cm:fU= *_i32(a,uint32(c)+44)
my=0
if e==my{cw=my
goto cn
}
fV=1
ct=e
co:cu=int32(*_u8(a,uint32(ct)))
if cu==0{mC=ct
goto cp
}
fW=ct+1
if 0<=base.I32_extend8_s(cu){aX=fW
goto E
}
if cu&64==0{aX=fW
goto E
}
fX=cu
cv=fW
cq:uK=int32(*_u8(a,uint32(cv)))
if uK==0{aX=cv
goto E
}
mz=1
mA=cv+mz
if fX&32!=0{fX=fX<<(uint(mz)%32)
cv=mA
goto cq
}
aX=mA
E:mB=1
if mB<fV{fV=fV-mB
ct=aX
goto co
}
mC=aX
cp:mD=mC-e
mE=0
if mE<mD{goto cr
}
mF=mE
cs:cw=mF
cn:if cw<=0{goto aP
}
if e==fU{goto F
}
if cw<=0{goto F
}
if e==0{goto ct
}
if fU==0{goto cu
}
fY=e
fZ=fU
f0=cw-1
cv:uL=int32(*_u8(a,uint32(fY)))
mG=int32(*_u8(a,uint32(fZ)))
mH=uL-mG
if mH!=0{mI=mH
goto cw
}
if f0==0{goto F
}
f1=1
if mG!=0{fY=fY+f1
fZ=fZ+f1
f0=f0-f1
goto cv
}
F:mI=0
cw:f2=mI
aQ:if f2!=0{goto aP
}
if S!=0{bg=v
goto j
}
gK=0
gL=T+1
aR:nH=0
if e==nH{a7=nH
goto cx
}
gM=1
cT=e
cy:cU=int32(*_u8(a,uint32(cT)))
if cU==0{nL=cT
goto cz
}
gN=cT+1
if 0<=base.I32_extend8_s(cU){a6=gN
goto G
}
if cU&64==0{a6=gN
goto G
}
gO=cU
cV=gN
cA:uW=int32(*_u8(a,uint32(cV)))
if uW==0{a6=cV
goto G
}
nI=1
nJ=cV+nI
if gO&32!=0{gO=gO<<(uint(nI)%32)
cV=nJ
goto cA
}
a6=nJ
G:nK=1
if nK<gM{gM=gM-nK
cT=a6
goto cy
}
nL=a6
cz:nM=nL-e
nN=0
if nN<nM{goto cB
}
nO=nN
cC:a7=nO
cx: *_i32(a,uint32(b)+40)=a7
if a7<=0{bg=v
goto j
}
if al!=0{goto cD
}
nP=v
cE:if al!=0{goto cF
}
nQ=aW
cG:cW=e+a7
gP=0
gQ=nP
gR=nQ
gS=a7
gT=gK
gU=gL
cH:uX=int32(*_u8(a,uint32(cW)))
if uX!=0{e=cW
al=gP
v=gQ
aW=gR
fT=gS
S=gT
T=gU
goto cm
}
am=cW
cX=gP
cY=gQ
cZ=gR
a8=gS
c0=gT
c1=gU
D: *_i32(a,uint32(b)+20)=c0
*_i32(a,uint32(b)+44)=am
*_u8(a,uint32(b)+33)=uint8(cY)
*_i32(a,uint32(b)+16)=c1
*_i32(a,uint32(b)+28)=cZ
if cX!=0{goto cI
}
i=am
cJ:r=b+44
c2=b+8
uY= *_i32(a,uint32(r))
an=uY
H=0
cK:nV=int32(*_u8(a,uint32(an)))
if nV!=39{goto cL
}
*_i32(a,uint32(r))=an+1
u1=int32(*_u8(a,uint32(an)+1))
if u1!=0{goto p
}
H:k= -1
e:if k<0{w=i
goto b
}
U= *_i32(a,uint32(b)+44)
vd=int32(*_u8(a,uint32(U)))
if vd!=0{goto cM
}
cN:if base.F64_lt(bu,float64(0))==0{goto cO
}
hb=0
V= *_i32(a,uint32(c)+12)
hc= -1
if g==hb{ao=hc
goto f
}
if V==0{ao=hc
goto f
}
c7=int32(*_u8(a,uint32(V)))
if c7==0{ba=V
goto q
}
hd=V+1
if 0<=base.I32_extend8_s(c7){ba=hd
goto q
}
if c7&64==0{ba=hd
goto q
}
c8=hd
he=c7
cP:vg=int32(*_u8(a,uint32(c8)))
if vg==0{ba=c8
goto q
}
oy=1
oz=c8+oy
if he&32!=0{c8=oz
he=he<<(uint(oy)%32)
goto cP
}
ba=oz
q:oA=int32(*_u8(a,uint32(g)))
if oA==0{ao=hc
goto f
}
hf=ba-V
oB=0
if oB<hf{goto cQ
}
oC=oB
cR:c9=g
da=oA
db=hb
cS:if hf<=0{goto I
}
if c9==V{goto I
}
hg=c9
hh=V
hi=oC-1
cT:oD=int32(*_u8(a,uint32(hg)))
vh=int32(*_u8(a,uint32(hh)))
if oD!=vh{goto cU
}
if hi==0{goto I
}
hj=1
if oD!=0{hg=hg+hj
hh=hh+hj
hi=hi-hj
goto cT
}
I:oE=0
if oE<db{goto cV
}
oF=oE
cW:hm=oF
cX:if hm<0{goto cY
}
hn=hm+1
ho=0
if g==ho{hs=ho
goto J
}
if hn<0{hs=ho
goto J
}
if hn==0{goto cZ
}
oL=hn
hp=g
c0:dd=int32(*_u8(a,uint32(hp)))
if dd==0{goto c1
}
oM=hp+1
if 0<=base.I32_extend8_s(dd){hr=oM
goto aS
}
oN=192
if dd&oN!=oN{goto c2
}
hq=dd
de=oM
c3:if hq&64==0{hr=de
goto aS
}
oO=1
vj=int32(*_i8(a,uint32(de)))
if vj< -64{hq=hq<<(uint(oO)%32)
de=de+oO
goto c3
}
x=0
r: *_i32(a,uint32(b)+44)=x
vk=256
*_u16(a,uint32(b)+33)=uint16(vk)
oQ=0
s=b+44
df=b+8
vl= *_i32(a,uint32(s))
ap=vl
I=oQ
c4:oR=int32(*_u8(a,uint32(ap)))
if oR!=39{goto c5
}
*_i32(a,uint32(s))=ap+1
vo=int32(*_u8(a,uint32(ap)+1))
if vo!=0{goto s
}
K:y= -1
g:if y<0{w=i
goto b
}
pj= *_i32(a,uint32(b)+44)
vA=int32(*_u8(a,uint32(pj)))
if vA==0{goto c6
}
vB=int32(*_u8(a,uint32(b)+33))
f=pj
z=vB
pk=a8
pl=0
c7:hA= *_i32(a,uint32(c)+36)
pm=0
if f==pm{dj=pm
goto c8
}
hB=1
dg=f
c9:dh=int32(*_u8(a,uint32(dg)))
if dh==0{pq=dg
goto da
}
hC=dg+1
if 0<=base.I32_extend8_s(dh){bb=hC
goto L
}
if dh&64==0{bb=hC
goto L
}
hD=dh
di=hC
db:vC=int32(*_u8(a,uint32(di)))
if vC==0{bb=di
goto L
}
pn=1
po=di+pn
if hD&32!=0{hD=hD<<(uint(pn)%32)
di=po
goto db
}
bb=po
L:pp=1
if pp<hB{hB=hB-pp
dg=bb
goto c9
}
pq=bb
da:pr=pq-f
ps=0
if ps<pr{goto dc
}
pt=ps
dd:dj=pt
c8:if 0<dj{goto de
}
df:hJ= *_i32(a,uint32(c)+40)
px=0
if f==px{dn=px
goto dg
}
hK=1
dk=f
dh:dl=int32(*_u8(a,uint32(dk)))
if dl==0{pB=dk
goto di
}
hL=dk+1
if 0<=base.I32_extend8_s(dl){bc=hL
goto M
}
if dl&64==0{bc=hL
goto M
}
hM=dl
dm=hL
dj:vE=int32(*_u8(a,uint32(dm)))
if vE==0{bc=dm
goto M
}
py=1
pz=dm+py
if hM&32!=0{hM=hM<<(uint(py)%32)
dm=pz
goto dj
}
bc=pz
M:pA=1
if pA<hK{hK=hK-pA
dk=bc
goto dh
}
pB=bc
di:pC=pB-f
pD=0
if pD<pC{goto dk
}
pE=pD
dl:dn=pE
dg:if dn<=0{goto aT
}
if f==hJ{goto N
}
if dn<=0{goto N
}
if f==0{goto dm
}
if hJ==0{goto dn
}
hN=f
hO=hJ
hP=dn-1
do:vF=int32(*_u8(a,uint32(hN)))
pF=int32(*_u8(a,uint32(hO)))
pG=vF-pF
if pG!=0{pH=pG
goto dp
}
if hP==0{goto N
}
hQ=1
if pF!=0{hN=hN+hQ
hO=hO+hQ
hP=hP-hQ
goto do
}
N:pH=0
dp:hR=pH
aU:if hR!=0{goto aT
}
dq:pI=1
if z&255!=0{qe=z
goto dr
}
J=pI
W=pI
k:p6=0
if f==p6{aq=p6
goto ds
}
h5=1
ds=f
dt:dt=int32(*_u8(a,uint32(ds)))
if dt==0{qa=ds
goto du
}
h6=ds+1
if 0<=base.I32_extend8_s(dt){bf=h6
goto O
}
if dt&64==0{bf=h6
goto O
}
h7=dt
du=h6
dv:vM=int32(*_u8(a,uint32(du)))
if vM==0{bf=du
goto O
}
p7=1
p8=du+p7
if h7&32!=0{h7=h7<<(uint(p7)%32)
du=p8
goto dv
}
bf=p8
O:p9=1
if p9<h5{h5=h5-p9
ds=bf
goto dt
}
qa=bf
du:qb=qa-f
qc=0
if qc<qb{goto dw
}
qd=qc
dx:aq=qd
ds: *_i32(a,uint32(b)+40)=aq
if 0<aq{goto dy
}
qe=J
dr: *_u8(a,uint32(b)+33)=uint8(qe)
*_i32(a,uint32(b)+44)=f
w=i
b: *_i32(a,uint32(b))=g
is=0
Fn37099(m,is,is,is,9727438,b)
a=m.M
v9=m.ExcPending
if v9!=0{goto a
}
*_i64(a,uint32(b)+24)=8589934591
*_i64(a,uint32(b)+16)=17179869185
*_i64(a,uint32(b)+8)=4294967296
wa=1
*_u8(a,uint32(b)+32)=uint8(wa)
qT=0
at=w
au=base.B2i32(base.F64_lt(bu,float64(0))==qT)
X=qT
av=g
Y=en
l:wb= *_i32(a,uint32(b)+28)
i7=base.F64_mul(bu,base.F64_convert_i32_s(wb))
if base.F64_gt(i7,float64(0))!=0{goto dz
}
qU= -1
dA:if base.F64_eq(base.F64_abs(i7),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto dB
}
qV=0
dC:switch qV+1{case 0:goto dD
default:case 2:goto dE
}
n=Fn15087(m)
a=m.M
wh=m.ExcPending
if wh!=0{goto a
}
if n==0{sR=15
goto dF
}
if au==0{goto dG
}
dH:if 0<Y{goto dI
}
dJ:rl= *_i32(a,uint32(b)+20)
bl= *_i32(a,uint32(b)+16)
rm=rl+bl
if 309<=rm{goto dK
}
bm=rl
bn=bl
rp=rm
dL:i8=Fn37887(m,float64(10),base.F64_convert_i32_s(rp))
a=m.M
aa=base.F64_add(base.F64_abs(i7),base.F64_div(float64(0.5),i8))
d6=base.F64_div(float64(1),i8)
bz=base.I64_reinterpret_f64(d6)
ja=bz<<1
if ja==0{goto aV
}
if base.F64_ne(d6,d6)!=0{goto aV
}
ax=base.I64_reinterpret_f64(aa)
rq=2047
iC=base.I32_wrap_i64(int64(uint64(ax)>>52))&rq
if iC!=rq{goto dM
}
aV:sS=base.F64_mul(aa,d6)
bv=base.F64_div(sS,sS)
t:d7=base.F64_sub(aa,bv)
dI= *_i32(a,uint32(c)+32)
if dI==0{goto aW
}
wp=int32(*_u8(a,uint32(dI)))
if wp==0{goto aW
}
if dI==0{goto dN
}
rC=Fn37997(m,dI)
a=m.M
rD=0
if rD<rC{goto dO
}
rE=rD
dP:rF=rE
dQ: *_i32(a,uint32(b)+40)=rF
l= *_i32(a,uint32(c)+32)
N=b+40
if l==0{goto aX
}
if N==0{goto aX
}
dJ= *_i32(a,uint32(N))
if dJ<=0{goto c
}
rG=int32(*_i8(a,uint32(l)))
dK=rG&255
if rG<0{goto dR
}
*_i32(a,uint32(N))=1
bo=dK
u:wC= *_i32(a,uint32(c)+44)
wD=int32(*_u8(a,uint32(wC)))
rK= *_i32(a,uint32(b)+12)
wE= *_i32(a,uint32(b)+24)
wF= *_i32(a,uint32(b)+40)
Fn37205(m,n,base.F64_floor(d7),wD,rK,wE,bo,wF)
a=m.M
wG=m.ExcPending
if wG!=0{goto a
}
iH=rK
dS:wL= *_i32(a,uint32(b)+8)
if wL+iH!=0-bn{Z=bm
aw=bn
goto aY
}
if bm<=0{Z=bm
aw=bn
goto aY
}
rM=1
rN=bm-rM
*_i32(a,uint32(b)+20)=rN
rO=bn+rM
*_i32(a,uint32(b)+16)=rO
Z=rN
aw=rO
aY:sU=base.F64_floor(d7)
if base.F64_ne(sU,float64(0))!=0{goto aZ
}
if iH!=0-aw{goto aZ
}
dL= *_i32(a,uint32(c)+44)
rP=0
if dL==rP{rX=rP
goto dT
}
iI=1
dM=dL
dU:dN=int32(*_u8(a,uint32(dM)))
if dN==0{rT=dM
goto dV
}
iJ=dM+1
if 0<=base.I32_extend8_s(dN){bp=iJ
goto P
}
if dN&64==0{bp=iJ
goto P
}
iK=dN
dO=iJ
dW:wM=int32(*_u8(a,uint32(dO)))
if wM==0{bp=dO
goto P
}
rQ=1
rR=dO+rQ
if iK&32!=0{iK=iK<<(uint(rQ)%32)
dO=rR
goto dW
}
bp=rR
P:rS=1
if rS<iI{iI=iI-rS
dM=bp
goto dU
}
rT=bp
dV:rU=rT-dL
rV=0
if rV<rU{goto dX
}
rW=rV
dY:rX=rW
dT:wN=Fn15091(m,n,dL,rX)
a=m.M
wO=m.ExcPending
if wO!=0{goto a
}
aZ:if 0-Z==aw{goto dZ
}
sV=base.F64_sub(d7,sU)
if base.B2i32(aw==0)&base.F64_eq(sV,float64(0))!=0{goto Q
}
dT= *_i32(a,uint32(c)+28)
r7=0
if dT==r7{sf=r7
goto d0
}
iO=1
dU=dT
d1:dV=int32(*_u8(a,uint32(dU)))
if dV==0{sb=dU
goto d2
}
iP=dU+1
if 0<=base.I32_extend8_s(dV){br=iP
goto R
}
if dV&64==0{br=iP
goto R
}
iQ=dV
dW=iP
d3:wT=int32(*_u8(a,uint32(dW)))
if wT==0{br=dW
goto R
}
r8=1
r9=dW+r8
if iQ&32!=0{iQ=iQ<<(uint(r8)%32)
dW=r9
goto d3
}
br=r9
R:sa=1
if sa<iO{iO=iO-sa
dU=br
goto d1
}
sb=br
d2:sc=sb-dT
sd=0
if sd<sc{goto d4
}
se=sd
d5:sf=se
d0:wU=Fn15091(m,n,dT,sf)
a=m.M
wV=m.ExcPending
if wV!=0{goto a
}
A=base.F64_floor(base.F64_add(base.F64_mul(i8,sV),float64(0.5)))
d8=float64(10)
bA=base.I64_reinterpret_f64(d8)
jj=bA<<1
if jj==0{goto a0
}
if base.F64_ne(d8,d8)!=0{goto a0
}
ay=base.I64_reinterpret_f64(A)
sg=2047
iR=base.I32_wrap_i64(int64(uint64(ay)>>52))&sg
if iR!=sg{goto d6
}
a0:sW=base.F64_mul(A,d8)
bw=base.F64_div(sW,sW)
v:if Z<=0{goto d7
}
if base.F64_ge(bw,float64(1))!=0{goto d8
}
iV=Z
sY=A
d9:ss=iV-1
bx=float64(10)
O=base.F64_div(sY,bx)
bB=base.I64_reinterpret_f64(bx)
js=bB<<1
if js==0{goto a1
}
if base.F64_ne(bx,bx)!=0{goto a1
}
az=base.I64_reinterpret_f64(O)
st=2047
iW=base.I32_wrap_i64(int64(uint64(az)>>52))&st
if iW!=st{goto ea
}
a1:sZ=base.F64_mul(O,bx)
by=base.F64_div(sZ,sZ)
w:if uint32(iV)<2{goto eb
}
if base.F64_ge(by,float64(1))==0{iV=ss
sY=O
goto d9
}
eb:i0=ss
i9=base.F64_floor(O)
a2:wW= *_i32(a,uint32(c)+44)
wX=int32(*_u8(a,uint32(wW)))
i1=0
Fn37205(m,n,i9,wX,i0+aw,i1,i1,i1)
a=m.M
wY=m.ExcPending
if wY!=0{goto a
}
Q:if X!=0{goto ec
}
ed:if n==0{goto ee
}
w3= *_i32(a,uint32(n))
sQ=w3
ef:w4=Fn15578(m,sQ)
a=m.M
w5=m.ExcPending
if w5!=0{goto a
}
*_i32(a,uint32(P))=w4
Fn15092(m,n)
a=m.M
w6=m.ExcPending
if w6!=0{goto a
}
S:sR=0
dF:m.G0=b+48
if sR!=0{goto i
}
w7= *_i32(a,uint32(j)+28)
w8=Fn16175(m,w7)
a=m.M
w9=m.ExcPending
if w9!=0{goto a
}
Fn16145(m,l0,w8)
a=m.M
xa=m.ExcPending
if xa!=0{goto a
}
xb= *_i32(a,uint32(j)+28)
xc= *(*int32)(unsafe.Add(a,_consts[56]))
m.T0[xc].(func(*base.Module,int32))(m,xb)
a=m.M
xd=m.ExcPending
if xd!=0{goto a
}
i:Fn16142(m,aF)
a=m.M
xe=m.ExcPending
if xe!=0{goto a
}
Fn16142(m,aE)
a=m.M
xf=m.ExcPending
if xf!=0{goto a
}
Fn16142(m,em)
a=m.M
xg=m.ExcPending
if xg!=0{goto a
}
goto m
b2:jC= *_i32(a,uint32(l0)+16)
if jC==0{goto a3
}
tE= *_i32(a,uint32(jC))
if tE==4{goto a3
}
Fn16215(m,l0,1)
a=m.M
tF=m.ExcPending
if tF!=0{goto a
}
a3:bD=0
if l0==bD{ac=bD
goto a4
}
bE= *_i32(a,uint32(l0)+20)
if bE<=0{ac=bD
goto a4
}
jD=1
jE=bE-jD
*_i32(a,uint32(l0)+20)=jE
jF= *_i32(a,uint32(l0)+28)
if bE!=jD{goto eg
}
jG=bD
eh: *_i32(a,uint32(l0)+16)=jG
jH=jF+jE<<2
tH= *_i32(a,uint32(jH))
*_i32(a,uint32(jH))=0
ac=tH
a4:tI= *_i32(a,uint32(C)+184)
tJ= *_i32(a,uint32(ac)+24)
ad=Fn37104(m,tI,tJ,j+24)
a=m.M
tK=m.ExcPending
if tK!=0{goto a
}
jI= *_i32(a,uint32(j)+24)
if jI!=0{goto ei
}
bF=0
ej:if ad==0{bH=ec
goto a5
}
if ad!=0{goto ek
}
tU= *_i32(a,uint32(C)+116)
ek=tU
a6:bH=ek
a5:if bH!=0{c=bH
em=ac
goto B
}
tV= *_i32(a,uint32(ac)+24)
*_i32(a,uint32(j))=tV
el=0
Fn37099(m,B,el,el,9826264,j)
a=m.M
tW=m.ExcPending
if tW==0{c=el
em=ac
goto B
}
a:return
eg:tG= *_i32(a,uint32(jF+bE<<2-8))
jG=tG
goto eh
ei:tL= *_i32(a,uint32(B)+100)
jJ=Fn15433(m,tL,jI)
a=m.M
tM=m.ExcPending
if tM!=0{goto a
}
if jJ!=0{tQ= *_i32(a,uint32(jJ)+8)
bF=tQ
goto ej
}
tN= *_i32(a,uint32(j)+24)
*_i32(a,uint32(j)+16)=tN
*_i32(a,uint32(j)+20)=ad
jK=0
Fn37099(m,B,jK,jK,9826074,j+16)
a=m.M
tO=m.ExcPending
if tO!=0{goto a
}
tP= *_i32(a,uint32(C)+148)
*_i32(a,uint32(C)+148)=tP+1
bH=ec
goto a5
ek:if C!=0{goto el
}
em:ek=0
goto a6
el:aA=C
en:tR= *_i32(a,uint32(aA)+116)
jL= *_i32(a,uint32(tR))
if jL!=0{goto eo
}
ep:if aA!=0{goto eq
}
er:bG=0
a7:if bG!=0{aA=bG
goto en
}
goto em
eo:aB=jL
es:ed= *_i32(a,uint32(aB)+48)
if bF==ed{goto et
}
if bF==0{goto eu
}
if ed==0{goto ev
}
ee=bF
ef=ed
ew:jM=int32(*_u8(a,uint32(ee)))
tS=int32(*_u8(a,uint32(ef)))
if jM!=tS{goto ex
}
jN=1
if jM!=0{ee=ee+jN
ef=ef+jN
goto ew
}
aC=1
x:if aC==0{goto ey
}
eg= *_i32(a,uint32(aB)+4)
if ad==eg{goto ez
}
if ad==0{goto eA
}
if eg==0{goto eB
}
eh=ad
ei=eg
eC:jO=int32(*_u8(a,uint32(eh)))
tT=int32(*_u8(a,uint32(ei)))
if jO!=tT{goto eD
}
jP=1
if jO!=0{eh=eh+jP
ei=ei+jP
goto eC
}
aD=1
y:if aD!=0{ek=aB
goto a6
}
ey:jQ= *_i32(a,uint32(aB))
if jQ!=0{aB=jQ
goto es
}
goto ep
et:aC=1
goto x
eu:aC=0
goto x
ev:aC=0
goto x
ex:aC=0
goto x
ez:aD=1
goto y
eA:aD=0
goto y
eB:aD=0
goto y
eD:aD=0
goto y
eq:jR= *_i32(a,uint32(aA)+8)
if jR!=0{bG=jR
goto a7
}
ej=aA
eE:jS= *_i32(a,uint32(ej)+4)
if jS!=0{bG=jS
goto a7
}
jT= *_i32(a,uint32(ej))
if jT!=0{ej=jT
goto eE
}
goto er
b3:tZ= *_i32(a,uint32(jX+bJ<<2-8))
jY=tZ
goto b4
b5:t3= *_i32(a,uint32(j3+bL<<2-8))
j4=t3
goto b6
b7:j9=0
goto ca
b8:j8=j6
goto b9
cb:bM=0
Fn37099(m,bM,bM,bM,9824402,bM)
a=m.M
t7=m.ExcPending
if t7!=0{goto a
}
goto cc
cd:if c!=0{goto eF
}
kc=9242706
eG:t8=Fn15578(m,kc)
a=m.M
t9=m.ExcPending
if t9!=0{goto a
}
*_i32(a,uint32(P))=t8
goto S
eF:ka= *_i32(a,uint32(c)+24)
if ka!=0{goto eH
}
kb=9242706
eI:kc=kb
goto eG
eH:kb=ka
goto eI
n:un= *_i32(a,uint32(o))
ev=Fn15597(m,un,1)
a=m.M
if ev<=0{goto C
}
uo= *_i32(a,uint32(o))
kE=uo+ev
*_i32(a,uint32(o))=kE
ae=kE
D=ev+D
goto ce
a8:kj= *_i32(a,uint32(c)+28)
eq= *_i32(a,uint32(o))
kk=Fn15597(m,eq,1)
a=m.M
if 0<kk{goto eJ
}
eK:kn= *_i32(a,uint32(c)+32)
er= *_i32(a,uint32(o))
ko=Fn15597(m,er,1)
a=m.M
if 0<ko{goto eL
}
eM:kr= *_i32(a,uint32(c)+12)
es= *_i32(a,uint32(o))
ks=Fn15597(m,es,1)
a=m.M
if 0<ks{goto eN
}
eO:kv= *_i32(a,uint32(c)+36)
et= *_i32(a,uint32(o))
kw=Fn15597(m,et,1)
a=m.M
if kw<=0{goto a9
}
if et!=0{goto eP
}
if kv!=0{goto eQ
}
kx=0
eR:ky=kx
eS:if ky!=0{goto a9
}
uj=int32(*_u8(a,uint32(bN)+25))
if uj!=0{goto C
}
kD=100
eT:um=1
*_u8(a,uint32(bN)+25)=uint8(um)
*_i32(a,uint32(bN)+20)=kD
goto n
ba:if ki==0{h=D
goto d
}
goto a8
eU:ue=Fn15583(m,ep,kf,kg)
a=m.M
ki=ue
goto ba
cf:if kd==0{h=D
goto d
}
ub= *_i32(a,uint32(c)+44)
ke=Fn15597(m,ae,1)
a=m.M
if 0<ke{goto eV
}
eW:kf= *_i32(a,uint32(c)+8)
ep= *_i32(a,uint32(o))
kg=Fn15597(m,ep,1)
a=m.M
if kg<=0{goto a8
}
if ep!=0{goto eU
}
if kf!=0{goto eX
}
kh=0
eY:ki=kh
goto ba
eV:uc=Fn15583(m,ae,ub,ke)
a=m.M
if uc==0{h=D
goto d
}
goto eW
eX:kh= -1
goto eY
eJ:if eq!=0{goto eZ
}
if kj!=0{goto e0
}
kl=0
e1:km=kl
e2:if km==0{h=D
goto d
}
goto eK
eZ:uf=Fn15583(m,eq,kj,kk)
a=m.M
km=uf
goto e2
e0:kl= -1
goto e1
eL:if er!=0{goto e3
}
if kn!=0{goto e4
}
kp=0
e5:kq=kp
e6:if kq==0{h=D
goto d
}
goto eM
e3:ug=Fn15583(m,er,kn,ko)
a=m.M
kq=ug
goto e6
e4:kp= -1
goto e5
eN:if es!=0{goto e7
}
if kr!=0{goto e8
}
kt=0
e9:ku=kt
fa:if ku==0{h=D
goto d
}
goto eO
e7:uh=Fn15583(m,es,kr,ks)
a=m.M
ku=uh
goto fa
e8:kt= -1
goto e9
a9:kz= *_i32(a,uint32(c)+40)
eu= *_i32(a,uint32(o))
kA=Fn15597(m,eu,1)
a=m.M
if kA<=0{goto n
}
if eu!=0{goto fb
}
if kz!=0{goto fc
}
kB=0
fd:kC=kB
fe:if kC!=0{goto n
}
ul=int32(*_u8(a,uint32(bN)+25))
if ul!=0{goto C
}
kD=1000
goto eT
eP:ui=Fn15583(m,et,kv,kw)
a=m.M
ky=ui
goto eS
eQ:kx= -1
goto eR
fb:uk=Fn15583(m,eu,kz,kA)
a=m.M
kC=uk
goto fe
fc:kB= -1
goto fd
cg:aG=0
goto cj
ch:kI=kG
goto ci
ck:d=ew
af=ab
bO=kM
bP=kN
aH=ab
p=kJ
q=kL
u=kK
ff:ex= *_i32(a,uint32(c)+28)
kO=0
if d==kO{bT=kO
goto fg
}
ey=1
bQ=d
fh:bR=int32(*_u8(a,uint32(bQ)))
if bR==0{kS=bQ
goto fi
}
ez=bQ+1
if 0<=base.I32_extend8_s(bR){aI=ez
goto T
}
if bR&64==0{aI=ez
goto T
}
eA=bR
bS=ez
fj:uq=int32(*_u8(a,uint32(bS)))
if uq==0{aI=bS
goto T
}
kP=1
kQ=bS+kP
if eA&32!=0{eA=eA<<(uint(kP)%32)
bS=kQ
goto fj
}
aI=kQ
T:kR=1
if kR<ey{ey=ey-kR
bQ=aI
goto fh
}
kS=aI
fi:kT=kS-d
kU=0
if kU<kT{goto fk
}
kV=kU
fl:bT=kV
fg:if 0<bT{goto fm
}
fn:eG= *_i32(a,uint32(c)+12)
kZ=0
if d==kZ{bX=kZ
goto fo
}
eH=1
bU=d
fp:bV=int32(*_u8(a,uint32(bU)))
if bV==0{k3=bU
goto fq
}
eI=bU+1
if 0<=base.I32_extend8_s(bV){aJ=eI
goto U
}
if bV&64==0{aJ=eI
goto U
}
eJ=bV
bW=eI
fr:us=int32(*_u8(a,uint32(bW)))
if us==0{aJ=bW
goto U
}
k0=1
k1=bW+k0
if eJ&32!=0{eJ=eJ<<(uint(k0)%32)
bW=k1
goto fr
}
aJ=k1
U:k2=1
if k2<eH{eH=eH-k2
bU=aJ
goto fp
}
k3=aJ
fq:k4=k3-d
k5=0
if k5<k4{goto fs
}
k6=k5
ft:bX=k6
fo:if 0<bX{goto fu
}
fv:if af!=0{goto fw
}
E=bO
fx:if af!=0{goto fy
}
ag=bP
fz:eP= *_i32(a,uint32(c)+8)
la=0
if d==la{b1=la
goto fA
}
eQ=1
bY=d
fB:bZ=int32(*_u8(a,uint32(bY)))
if bZ==0{le=bY
goto fC
}
eR=bY+1
if 0<=base.I32_extend8_s(bZ){aK=eR
goto V
}
if bZ&64==0{aK=eR
goto V
}
eS=bZ
b0=eR
fD:uu=int32(*_u8(a,uint32(b0)))
if uu==0{aK=b0
goto V
}
lb=1
lc=b0+lb
if eS&32!=0{eS=eS<<(uint(lb)%32)
b0=lc
goto fD
}
aK=lc
V:ld=1
if ld<eQ{eQ=eQ-ld
bY=aK
goto fB
}
le=aK
fC:lf=le-d
lg=0
if lg<lf{goto fE
}
lh=lg
fF:b1=lh
fA:if b1<=0{goto bb
}
if d==eP{goto W
}
if b1<=0{goto W
}
if d==0{goto fG
}
if eP==0{goto fH
}
eT=d
eU=eP
eV=b1-1
fI:uv=int32(*_u8(a,uint32(eT)))
li=int32(*_u8(a,uint32(eU)))
lj=uv-li
if lj!=0{lk=lj
goto fJ
}
if eV==0{goto W
}
eW=1
if li!=0{eT=eT+eW
eU=eU+eW
eV=eV-eW
goto fI
}
W:lk=0
fJ:eX=lk
bc:if eX!=0{goto bb
}
if 0<q{cj=p
ck=q
cl=u
goto X
}
aO=p+int32(uint32(p^-1)>>31)
aP=q
aQ=u+1
cf=0
Y:lV=0
if d==lV{aS=lV
goto fK
}
fv=1
cg=d
fL:ch=int32(*_u8(a,uint32(cg)))
if ch==0{lZ=cg
goto fM
}
fw=cg+1
if 0<=base.I32_extend8_s(ch){aR=fw
goto Z
}
if ch&64==0{aR=fw
goto Z
}
fx=ch
ci=fw
fN:uD=int32(*_u8(a,uint32(ci)))
if uD==0{aR=ci
goto Z
}
lW=1
lX=ci+lW
if fx&32!=0{fx=fx<<(uint(lW)%32)
ci=lX
goto fN
}
aR=lX
Z:lY=1
if lY<fv{fv=fv-lY
cg=aR
goto fL
}
lZ=aR
fM:l2=lZ-d
l3=0
if l3<l2{goto fO
}
l4=l3
fP:aS=l4
fK: *_i32(a,uint32(b)+40)=aS
if 0<aS{fK=cf
fL=aS
mq=aS
fM=aO
fN=aP
fO=aQ
goto bd
}
cj=aO
ck=aP
cl=aQ
X: *_u8(a,uint32(b)+33)=uint8(E)
*_i32(a,uint32(b)+28)=ag
*_i32(a,uint32(b)+44)=d
*_i32(a,uint32(b)+12)=ck
*_i32(a,uint32(b)+24)=cj
*_i32(a,uint32(b)+8)=cl
fQ:w=0
goto b
fR:fQ=fP
mr=fK
fR=E
fS=ag
ms=fL
mt=fM
mu=fN
mv=fO
goto cl
bd:fP=d+mq
uI=int32(*_u8(a,uint32(fP)))
if uI!=0{d=fP
af=fK
bO=E
bP=ag
aH=fL
p=fM
q=fN
u=fO
goto ff
}
goto fR
z: *_u8(a,uint32(b)+33)=uint8(F)
*_i32(a,uint32(b)+28)=G
*_i32(a,uint32(b)+12)=q
*_i32(a,uint32(b)+24)=p
*_i32(a,uint32(b)+8)=u
*_i32(a,uint32(b)+44)=d
uE=int32(*_u8(a,uint32(d)))
if uE==0{R=d
ah=Q
ai=F
aj=G
ak=aH
goto o
}
fy= *_i32(a,uint32(c)+28)
l5=0
if d==l5{cp=l5
goto fS
}
fz=1
cm=d
fT:cn=int32(*_u8(a,uint32(cm)))
if cn==0{l9=cm
goto fU
}
fA=cm+1
if 0<=base.I32_extend8_s(cn){aT=fA
goto aa
}
if cn&64==0{aT=fA
goto aa
}
fB=cn
co=fA
fV:uF=int32(*_u8(a,uint32(co)))
if uF==0{aT=co
goto aa
}
l6=1
l7=co+l6
if fB&32!=0{fB=fB<<(uint(l6)%32)
co=l7
goto fV
}
aT=l7
aa:l8=1
if l8<fz{fz=fz-l8
cm=aT
goto fT
}
l9=aT
fU:ma=l9-d
mb=0
if mb<ma{goto fW
}
mc=mb
fX:cp=mc
fS:if cp<=0{R=d
ah=Q
ai=F
aj=G
ak=aH
goto o
}
if d==fy{goto ab
}
if cp<=0{goto ab
}
if d==0{goto fY
}
if fy==0{goto fZ
}
fC=d
fD=fy
fE=cp-1
f0:uG=int32(*_u8(a,uint32(fC)))
md=int32(*_u8(a,uint32(fD)))
me=uG-md
if me!=0{mf=me
goto f1
}
if fE==0{goto ab
}
fF=1
if md!=0{fC=fC+fF
fD=fD+fF
fE=fE-fF
goto f0
}
ab:mf=0
f1:fG=mf
be:if fG!=0{R=d
ah=Q
ai=F
aj=G
ak=aH
goto o
}
mg=1
*_u8(a,uint32(b)+32)=uint8(mg)
mh=0
if d==mh{aV=mh
goto f2
}
fH=mg
cq=d
f3:cr=int32(*_u8(a,uint32(cq)))
if cr==0{ml=cq
goto f4
}
fI=cq+1
if 0<=base.I32_extend8_s(cr){aU=fI
goto ac
}
if cr&64==0{aU=fI
goto ac
}
fJ=cr
cs=fI
f5:uH=int32(*_u8(a,uint32(cs)))
if uH==0{aU=cs
goto ac
}
mi=1
mj=cs+mi
if fJ&32!=0{fJ=fJ<<(uint(mi)%32)
cs=mj
goto f5
}
aU=mj
ac:mk=1
if mk<fH{fH=fH-mk
cq=aU
goto f3
}
ml=aU
f4:mm=ml-d
mn=0
if mn<mm{goto f6
}
mo=mn
f7:aV=mo
f2: *_i32(a,uint32(b)+40)=aV
if aV<=0{goto fQ
}
mp=d+aV
*_i32(a,uint32(b)+44)=mp
R=mp
ah=Q
ai=F
aj=G
ak=aV
goto o
fk:kV=kT
goto fl
fm:if d==ex{goto ad
}
if bT<=0{goto ad
}
if d==0{goto f8
}
if ex==0{goto f9
}
eB=d
eC=ex
eD=bT-1
ga:ur=int32(*_u8(a,uint32(eB)))
kW=int32(*_u8(a,uint32(eC)))
kX=ur-kW
if kX!=0{kY=kX
goto gb
}
if eD==0{goto ad
}
eE=1
if kW!=0{eB=eB+eE
eC=eC+eE
eD=eD-eE
goto ga
}
ad:kY=0
gb:eF=kY
bf:if eF==0{Q=af
F=bO
G=bP
goto z
}
goto fn
f8:eF= -1
goto bf
f9:eF=1
goto bf
fs:k6=k4
goto ft
fu:if d==eG{goto ae
}
if bX<=0{goto ae
}
if d==0{goto gc
}
if eG==0{goto gd
}
eK=d
eL=eG
eM=bX-1
ge:ut=int32(*_u8(a,uint32(eK)))
k7=int32(*_u8(a,uint32(eL)))
k8=ut-k7
if k8!=0{k9=k8
goto gf
}
if eM==0{goto ae
}
eN=1
if k7!=0{eK=eK+eN
eL=eL+eN
eM=eM-eN
goto ge
}
ae:k9=0
gf:eO=k9
bg:if eO==0{Q=af
F=bO
G=bP
goto z
}
goto fv
gc:eO= -1
goto bg
gd:eO=1
goto bg
fw:E=1
goto fx
fy:ag=af
goto fz
bb:eY= *_i32(a,uint32(c)+44)
ll=0
if d==ll{b5=ll
goto gg
}
eZ=1
b2=d
gh:b3=int32(*_u8(a,uint32(b2)))
if b3==0{lp=b2
goto gi
}
e0=b2+1
if 0<=base.I32_extend8_s(b3){aL=e0
goto af
}
if b3&64==0{aL=e0
goto af
}
e1=b3
b4=e0
gj:uw=int32(*_u8(a,uint32(b4)))
if uw==0{aL=b4
goto af
}
lm=1
ln=b4+lm
if e1&32!=0{e1=e1<<(uint(lm)%32)
b4=ln
goto gj
}
aL=ln
af:lo=1
if lo<eZ{eZ=eZ-lo
b2=aL
goto gh
}
lp=aL
gi:lq=lp-d
lr=0
if lr<lq{goto gk
}
ls=lr
gl:b5=ls
gg:if b5<=0{goto bh
}
if d==eY{goto ag
}
if b5<=0{goto ag
}
if d==0{goto gm
}
if eY==0{goto gn
}
e2=d
e3=eY
e4=b5-1
gp:ux=int32(*_u8(a,uint32(e2)))
lt=int32(*_u8(a,uint32(e3)))
lu=ux-lt
if lu!=0{lv=lu
goto gq
}
if e4==0{goto ag
}
e5=1
if lt!=0{e2=e2+e5
e3=e3+e5
e4=e4-e5
goto gp
}
ag:lv=0
gq:e6=lv
bi:if e6!=0{goto bh
}
aO=p+int32(uint32(p^-1)>>31)
aP=q+1
aQ=u
cf=0
goto Y
fE:lh=lf
goto fF
fG:eX= -1
goto bc
fH:eX=1
goto bc
bh:if aG<=0{goto bj
}
e7= *_i32(a,uint32(c)+32)
if d==e7{goto ah
}
if aG<=0{goto ah
}
if d==0{goto gr
}
if e7==0{goto gs
}
e8=d
e9=e7
fa=aG-1
gt:uy=int32(*_u8(a,uint32(e8)))
lw=int32(*_u8(a,uint32(e9)))
lx=uy-lw
if lx!=0{ly=lx
goto gu
}
if fa==0{goto ah
}
fb=1
if lw!=0{e8=e8+fb
e9=e9+fb
fa=fa-fb
goto gt
}
ah:ly=0
gu:fc=ly
bk:if fc!=0{goto bj
}
lz=0
fK=lz
fL=aH
mq=aG
fM=lz
fN=q
fO=u
goto bd
gk:ls=lq
goto gl
gm:e6= -1
goto bi
gn:e6=1
goto bi
bj:fd= *_i32(a,uint32(c)+36)
lA=0
if d==lA{b9=lA
goto gv
}
fe=1
b6=d
gw:b7=int32(*_u8(a,uint32(b6)))
if b7==0{lE=b6
goto gx
}
ff=b6+1
if 0<=base.I32_extend8_s(b7){aM=ff
goto ai
}
if b7&64==0{aM=ff
goto ai
}
fg=b7
b8=ff
gy:uz=int32(*_u8(a,uint32(b8)))
if uz==0{aM=b8
goto ai
}
lB=1
lC=b8+lB
if fg&32!=0{fg=fg<<(uint(lB)%32)
b8=lC
goto gy
}
aM=lC
ai:lD=1
if lD<fe{fe=fe-lD
b6=aM
goto gw
}
lE=aM
gx:lF=lE-d
lG=0
if lG<lF{goto gz
}
lH=lG
gA:b9=lH
gv:if b9<=0{goto bl
}
if d==fd{goto aj
}
if b9<=0{goto aj
}
if d==0{goto gB
}
if fd==0{goto gC
}
fh=d
fi=fd
fj=b9-1
gD:uA=int32(*_u8(a,uint32(fh)))
lI=int32(*_u8(a,uint32(fi)))
lJ=uA-lI
if lJ!=0{lK=lJ
goto gE
}
if fj==0{goto aj
}
fk=1
if lI!=0{fh=fh+fk
fi=fi+fk
fj=fj-fk
goto gD
}
aj:lK=0
gE:fl=lK
bm:if fl!=0{goto bl
}
if E&255!=0{cj=p
ck=q
cl=u
goto X
}
aO=p
aP=q
aQ=u
cf=100
goto Y
gr:fc= -1
goto bk
gs:fc=1
goto bk
bl:fm= *_i32(a,uint32(c)+40)
ca=0
if d==ca{ce=ca
goto gF
}
fn=1
cb=d
gG:cc=int32(*_u8(a,uint32(cb)))
if cc==0{lO=cb
goto gH
}
fo=cb+1
if 0<=base.I32_extend8_s(cc){aN=fo
goto ak
}
if cc&64==0{aN=fo
goto ak
}
fp=cc
cd=fo
gI:uB=int32(*_u8(a,uint32(cd)))
if uB==0{aN=cd
goto ak
}
lL=1
lM=cd+lL
if fp&32!=0{fp=fp<<(uint(lL)%32)
cd=lM
goto gI
}
aN=lM
ak:lN=1
if lN<fn{fn=fn-lN
cb=aN
goto gG
}
lO=aN
gH:lP=lO-d
lQ=0
if lQ<lP{goto gJ
}
lR=lQ
gK:ce=lR
gF:if ce<=0{Q=ca
F=E
G=ag
goto z
}
if d==fm{goto al
}
if ce<=0{goto al
}
if d==0{goto gL
}
if fm==0{goto gM
}
fq=d
fr=fm
fs=ce-1
gN:uC=int32(*_u8(a,uint32(fq)))
lS=int32(*_u8(a,uint32(fr)))
lT=uC-lS
if lT!=0{lU=lT
goto gO
}
if fs==0{goto al
}
ft=1
if lS!=0{fq=fq+ft
fr=fr+ft
fs=fs-ft
goto gN
}
al:lU=0
gO:fu=lU
bn:if fu!=0{Q=ca
F=E
G=ag
goto z
}
if E&255!=0{cj=p
ck=q
cl=u
goto X
}
aO=p
aP=q
aQ=u
cf=1000
goto Y
gz:lH=lF
goto gA
gB:fl= -1
goto bm
gC:fl=1
goto bm
gJ:lR=lP
goto gK
gL:fu= -1
goto bn
gM:fu=1
goto bn
fO:l4=l2
goto fP
fW:mc=ma
goto fX
fY:fG= -1
goto be
fZ:fG=1
goto be
f6:mo=mm
goto f7
j: *_u8(a,uint32(b)+33)=uint8(bg)
*_i32(a,uint32(b)+44)=e
w=0
goto b
bo:bg=0
goto j
bp:cW=nR
gP=nS
gQ=0
gR=aW
gS=nT
gT=S
gU=T
goto cH
aP:f3= *_i32(a,uint32(c)+8)
mJ=0
if e==mJ{cA=mJ
goto gP
}
f4=1
cx=e
gQ:cy=int32(*_u8(a,uint32(cx)))
if cy==0{mN=cx
goto gR
}
f5=cx+1
if 0<=base.I32_extend8_s(cy){aY=f5
goto am
}
if cy&64==0{aY=f5
goto am
}
f6=cy
cz=f5
gS:uM=int32(*_u8(a,uint32(cz)))
if uM==0{aY=cz
goto am
}
mK=1
mL=cz+mK
if f6&32!=0{f6=f6<<(uint(mK)%32)
cz=mL
goto gS
}
aY=mL
am:mM=1
if mM<f4{f4=f4-mM
cx=aY
goto gQ
}
mN=aY
gR:mO=mN-e
mP=0
if mP<mO{goto gT
}
mQ=mP
gU:cA=mQ
gP:if cA<=0{goto bq
}
if e==f3{goto an
}
if cA<=0{goto an
}
if e==0{goto gV
}
if f3==0{goto gW
}
f7=e
f8=f3
f9=cA-1
gX:uN=int32(*_u8(a,uint32(f7)))
mR=int32(*_u8(a,uint32(f8)))
mS=uN-mR
if mS!=0{mT=mS
goto gY
}
if f9==0{goto an
}
ga=1
if mR!=0{f7=f7+ga
f8=f8+ga
f9=f9-ga
goto gX
}
an:mT=0
gY:gb=mT
br:if gb!=0{goto bq
}
gK=S+1
gL=T
goto aR
cr:mF=mD
goto cs
ct:f2= -1
goto aQ
cu:f2=1
goto aQ
bq:gc= *_i32(a,uint32(c)+36)
mU=0
if e==mU{cE=mU
goto gZ
}
gd=1
cB=e
g0:cC=int32(*_u8(a,uint32(cB)))
if cC==0{mY=cB
goto g1
}
ge=cB+1
if 0<=base.I32_extend8_s(cC){aZ=ge
goto ao
}
if cC&64==0{aZ=ge
goto ao
}
gf=cC
cD=ge
g2:uO=int32(*_u8(a,uint32(cD)))
if uO==0{aZ=cD
goto ao
}
mV=1
mW=cD+mV
if gf&32!=0{gf=gf<<(uint(mV)%32)
cD=mW
goto g2
}
aZ=mW
ao:mX=1
if mX<gd{gd=gd-mX
cB=aZ
goto g0
}
mY=aZ
g1:mZ=mY-e
m0=0
if m0<mZ{goto g3
}
m1=m0
g4:cE=m1
gZ:if cE<=0{goto bs
}
if e==gc{goto ap
}
if cE<=0{goto ap
}
if e==0{goto g5
}
if gc==0{goto g6
}
gg=e
gh=gc
gi=cE-1
g7:uP=int32(*_u8(a,uint32(gg)))
m2=int32(*_u8(a,uint32(gh)))
m3=uP-m2
if m3!=0{m4=m3
goto g8
}
if gi==0{goto ap
}
gj=1
if m2!=0{gg=gg+gj
gh=gh+gj
gi=gi-gj
goto g7
}
ap:m4=0
g8:gk=m4
bt:if gk!=0{goto bs
}
if v&255!=0{bg=v
goto j
}
m5=0
if e==m5{a1=m5
goto g9
}
gl=1
cF=e
ha:cG=int32(*_u8(a,uint32(cF)))
if cG==0{m9=cF
goto hb
}
gm=cF+1
if 0<=base.I32_extend8_s(cG){a0=gm
goto aq
}
if cG&64==0{a0=gm
goto aq
}
gn=cG
cH=gm
hc:uQ=int32(*_u8(a,uint32(cH)))
if uQ==0{a0=cH
goto aq
}
m6=1
m7=cH+m6
if gn&32!=0{gn=gn<<(uint(m6)%32)
cH=m7
goto hc
}
a0=m7
aq:m8=1
if m8<gl{gl=gl-m8
cF=a0
goto ha
}
m9=a0
hb:na=m9-e
nb=0
if nb<na{goto hd
}
nc=nb
he:a1=nc
g9: *_i32(a,uint32(b)+40)=a1
if a1<=0{goto bo
}
nR=e+a1
nS=100
nT=a1
goto bp
gT:mQ=mO
goto gU
gV:gb= -1
goto br
gW:gb=1
goto br
bs:gp= *_i32(a,uint32(c)+40)
nd=0
if e==nd{cL=nd
goto hf
}
gq=1
cI=e
hg:cJ=int32(*_u8(a,uint32(cI)))
if cJ==0{nh=cI
goto hh
}
gr=cI+1
if 0<=base.I32_extend8_s(cJ){a2=gr
goto ar
}
if cJ&64==0{a2=gr
goto ar
}
gs=cJ
cK=gr
hi:uR=int32(*_u8(a,uint32(cK)))
if uR==0{a2=cK
goto ar
}
ne=1
nf=cK+ne
if gs&32!=0{gs=gs<<(uint(ne)%32)
cK=nf
goto hi
}
a2=nf
ar:ng=1
if ng<gq{gq=gq-ng
cI=a2
goto hg
}
nh=a2
hh:ni=nh-e
nj=0
if nj<ni{goto hj
}
nk=nj
hk:cL=nk
hf:if cL<=0{goto bu
}
if e==gp{goto as
}
if cL<=0{goto as
}
if e==0{goto hl
}
if gp==0{goto hm
}
gt=e
gu=gp
gv=cL-1
hn:uS=int32(*_u8(a,uint32(gt)))
nl=int32(*_u8(a,uint32(gu)))
nm=uS-nl
if nm!=0{nn=nm
goto ho
}
if gv==0{goto as
}
gw=1
if nl!=0{gt=gt+gw
gu=gu+gw
gv=gv-gw
goto hn
}
as:nn=0
ho:gx=nn
bv:if gx!=0{goto bu
}
if v&255!=0{bg=v
goto j
}
no=0
if e==no{a4=no
goto hp
}
gy=1
cM=e
hq:cN=int32(*_u8(a,uint32(cM)))
if cN==0{ns=cM
goto hr
}
gz=cM+1
if 0<=base.I32_extend8_s(cN){a3=gz
goto at
}
if cN&64==0{a3=gz
goto at
}
gA=cN
cO=gz
hs:uT=int32(*_u8(a,uint32(cO)))
if uT==0{a3=cO
goto at
}
np=1
nq=cO+np
if gA&32!=0{gA=gA<<(uint(np)%32)
cO=nq
goto hs
}
a3=nq
at:nr=1
if nr<gy{gy=gy-nr
cM=a3
goto hq
}
ns=a3
hr:nt=ns-e
nu=0
if nu<nt{goto ht
}
nv=nu
hu:a4=nv
hp: *_i32(a,uint32(b)+40)=a4
if a4<=0{goto bo
}
nR=e+a4
nS=1000
nT=a4
goto bp
g3:m1=mZ
goto g4
g5:gk= -1
goto bt
g6:gk=1
goto bt
hd:nc=na
goto he
bu:gB= *_i32(a,uint32(c)+32)
nw=0
if e==nw{cS=nw
goto hv
}
gC=1
cP=e
hw:cQ=int32(*_u8(a,uint32(cP)))
if cQ==0{nA=cP
goto hx
}
gD=cP+1
if 0<=base.I32_extend8_s(cQ){a5=gD
goto au
}
if cQ&64==0{a5=gD
goto au
}
gE=cQ
cR=gD
hy:uU=int32(*_u8(a,uint32(cR)))
if uU==0{a5=cR
goto au
}
nx=1
ny=cR+nx
if gE&32!=0{gE=gE<<(uint(nx)%32)
cR=ny
goto hy
}
a5=ny
au:nz=1
if nz<gC{gC=gC-nz
cP=a5
goto hw
}
nA=a5
hx:nB=nA-e
nC=0
if nC<nB{goto hz
}
nD=nC
hA:cS=nD
hv:if cS<=0{am=e
cX=al
cY=v
cZ=aW
a8=fT
c0=S
c1=T
goto D
}
if e==gB{goto av
}
if cS<=0{goto av
}
if e==0{goto hB
}
if gB==0{goto hC
}
gF=e
gG=gB
gH=cS-1
hD:uV=int32(*_u8(a,uint32(gF)))
nE=int32(*_u8(a,uint32(gG)))
nF=uV-nE
if nF!=0{nG=nF
goto hE
}
if gH==0{goto av
}
gI=1
if nE!=0{gF=gF+gI
gG=gG+gI
gH=gH-gI
goto hD
}
av:nG=0
hE:gJ=nG
bw:if gJ!=0{am=e
cX=al
cY=v
cZ=aW
a8=fT
c0=S
c1=T
goto D
}
gK=S
gL=T
goto aR
hj:nk=ni
goto hk
hl:gx= -1
goto bv
hm:gx=1
goto bv
ht:nv=nt
goto hu
hz:nD=nB
goto hA
hB:gJ= -1
goto bw
hC:gJ=1
goto bw
cB:nO=nM
goto cC
cD:nP=1
goto cE
cF:nQ=al
goto cG
cI:nU=am-a8
*_i32(a,uint32(b)+44)=nU
i=nU
goto cJ
p:vb= *_i32(a,uint32(r))
g1=Fn15597(m,vb,1)
a=m.M
if g1<=0{goto H
}
vc= *_i32(a,uint32(r))
om=vc+g1
*_i32(a,uint32(r))=om
an=om
H=g1+H
goto cK
bx:n1= *_i32(a,uint32(c)+28)
gW= *_i32(a,uint32(r))
n2=Fn15597(m,gW,1)
a=m.M
if 0<n2{goto hF
}
hG:n5= *_i32(a,uint32(c)+32)
gX= *_i32(a,uint32(r))
n6=Fn15597(m,gX,1)
a=m.M
if 0<n6{goto hH
}
hI:n9= *_i32(a,uint32(c)+12)
gY= *_i32(a,uint32(r))
oa=Fn15597(m,gY,1)
a=m.M
if 0<oa{goto hJ
}
hK:od= *_i32(a,uint32(c)+36)
gZ= *_i32(a,uint32(r))
oe=Fn15597(m,gZ,1)
a=m.M
if oe<=0{goto by
}
if gZ!=0{goto hL
}
if od!=0{goto hM
}
of=0
hN:og=of
hO:if og!=0{goto by
}
u7=int32(*_u8(a,uint32(c2)+25))
if u7!=0{goto H
}
ol=100
hP:va=1
*_u8(a,uint32(c2)+25)=uint8(va)
*_i32(a,uint32(c2)+20)=ol
goto p
bz:if n0==0{k=H
goto e
}
goto bx
hQ:u2=Fn15583(m,gV,nX,nY)
a=m.M
n0=u2
goto bz
cL:if nV==0{k=H
goto e
}
uZ= *_i32(a,uint32(c)+44)
nW=Fn15597(m,an,1)
a=m.M
if 0<nW{goto hR
}
hS:nX= *_i32(a,uint32(c)+8)
gV= *_i32(a,uint32(r))
nY=Fn15597(m,gV,1)
a=m.M
if nY<=0{goto bx
}
if gV!=0{goto hQ
}
if nX!=0{goto hT
}
nZ=0
hU:n0=nZ
goto bz
hR:u0=Fn15583(m,an,uZ,nW)
a=m.M
if u0==0{k=H
goto e
}
goto hS
hT:nZ= -1
goto hU
hF:if gW!=0{goto hV
}
if n1!=0{goto hW
}
n3=0
hX:n4=n3
hY:if n4==0{k=H
goto e
}
goto hG
hV:u3=Fn15583(m,gW,n1,n2)
a=m.M
n4=u3
goto hY
hW:n3= -1
goto hX
hH:if gX!=0{goto hZ
}
if n5!=0{goto h0
}
n7=0
h1:n8=n7
h2:if n8==0{k=H
goto e
}
goto hI
hZ:u4=Fn15583(m,gX,n5,n6)
a=m.M
n8=u4
goto h2
h0:n7= -1
goto h1
hJ:if gY!=0{goto h3
}
if n9!=0{goto h4
}
ob=0
h5:oc=ob
h6:if oc==0{k=H
goto e
}
goto hK
h3:u5=Fn15583(m,gY,n9,oa)
a=m.M
oc=u5
goto h6
h4:ob= -1
goto h5
by:oh= *_i32(a,uint32(c)+40)
g0= *_i32(a,uint32(r))
oi=Fn15597(m,g0,1)
a=m.M
if oi<=0{goto p
}
if g0!=0{goto h7
}
if oh!=0{goto h8
}
oj=0
h9:ok=oj
ia:if ok!=0{goto p
}
u9=int32(*_u8(a,uint32(c2)+25))
if u9!=0{goto H
}
ol=1000
goto hP
hL:u6=Fn15583(m,gZ,od,oe)
a=m.M
og=u6
goto hO
hM:of= -1
goto hN
h7:u8=Fn15583(m,g0,oh,oi)
a=m.M
ok=u8
goto ia
h8:oj= -1
goto h9
cM:g2= *_i32(a,uint32(c)+12)
on=0
if U==on{c6=on
goto ib
}
g3=1
c3=U
ic:c4=int32(*_u8(a,uint32(c3)))
if c4==0{or=c3
goto id
}
g4=c3+1
if 0<=base.I32_extend8_s(c4){a9=g4
goto aw
}
if c4&64==0{a9=g4
goto aw
}
g5=c4
c5=g4
ie:ve=int32(*_u8(a,uint32(c5)))
if ve==0{a9=c5
goto aw
}
oo=1
op=c5+oo
if g5&32!=0{g5=g5<<(uint(oo)%32)
c5=op
goto ie
}
a9=op
aw:oq=1
if oq<g3{g3=g3-oq
c3=a9
goto ic
}
or=a9
id:os=or-U
ot=0
if ot<os{goto ig
}
ou=ot
ih:c6=ou
ib:if c6<=0{w=i
goto b
}
if U==g2{goto ax
}
if c6<=0{goto ax
}
if U==0{goto ii
}
if g2==0{goto ij
}
g6=U
g7=g2
g8=c6-1
ik:vf=int32(*_u8(a,uint32(g6)))
ov=int32(*_u8(a,uint32(g7)))
ow=vf-ov
if ow!=0{ox=ow
goto il
}
if g8==0{goto ax
}
g9=1
if ov!=0{g6=g6+g9
g7=g7+g9
g8=g8-g9
goto ik
}
ax:ox=0
il:ha=ox
bA:if ha!=0{w=i
goto b
}
goto cN
ig:ou=os
goto ih
ii:ha= -1
goto bA
ij:ha=1
goto bA
cO:at=i
au=1
X=k
av=g
Y=h
goto l
f:hm=ao
goto cX
cQ:oC=hf
goto cR
im:ao= -1
goto f
cU:oG=c9+1
if 0<=base.I32_extend8_s(da){hl=oG
goto bB
}
oH= -1
oI=192
if da&oI!=oI{ao=oH
goto f
}
dc=oG
hk=da
in:if hk&64==0{hl=dc
goto bB
}
oJ=1
vi=int32(*_i8(a,uint32(dc)))
if vi< -64{dc=dc+oJ
hk=hk<<(uint(oJ)%32)
goto in
}
ao=oH
goto f
cV:oF=db
goto cW
bB:oK=int32(*_u8(a,uint32(hl)))
if oK!=0{c9=hl
da=oK
db=db+1
goto cS
}
goto im
cY:at=i
au=hb
X=k
av=g
Y=h
goto l
J:x=hs
goto r
cZ:x=g
goto r
io:hs=hr
goto J
c1:x=0
goto r
aS:oP=oL-1
if oP!=0{oL=oP
hp=hr
goto c0
}
goto io
c2:x=0
goto r
s:vy= *_i32(a,uint32(s))
hz=Fn15597(m,vy,1)
a=m.M
if hz<=0{goto K
}
vz= *_i32(a,uint32(s))
pi=vz+hz
*_i32(a,uint32(s))=pi
ap=pi
I=hz+I
goto c4
bC:oX= *_i32(a,uint32(c)+28)
hu= *_i32(a,uint32(s))
oY=Fn15597(m,hu,1)
a=m.M
if 0<oY{goto ip
}
iq:o1= *_i32(a,uint32(c)+32)
hv= *_i32(a,uint32(s))
o2=Fn15597(m,hv,1)
a=m.M
if 0<o2{goto ir
}
is:o5= *_i32(a,uint32(c)+12)
hw= *_i32(a,uint32(s))
o6=Fn15597(m,hw,1)
a=m.M
if 0<o6{goto it
}
iu:o9= *_i32(a,uint32(c)+36)
hx= *_i32(a,uint32(s))
pa=Fn15597(m,hx,1)
a=m.M
if pa<=0{goto bD
}
if hx!=0{goto iv
}
if o9!=0{goto iw
}
pb=0
ix:pc=pb
iy:if pc!=0{goto bD
}
vu=int32(*_u8(a,uint32(df)+25))
if vu!=0{goto K
}
ph=100
iz:vx=1
*_u8(a,uint32(df)+25)=uint8(vx)
*_i32(a,uint32(df)+20)=ph
goto s
bE:if oW==0{y=I
goto g
}
goto bC
iA:vp=Fn15583(m,ht,oT,oU)
a=m.M
oW=vp
goto bE
c5:if oR==0{y=I
goto g
}
vm= *_i32(a,uint32(c)+44)
oS=Fn15597(m,ap,1)
a=m.M
if 0<oS{goto iB
}
iC:oT= *_i32(a,uint32(c)+8)
ht= *_i32(a,uint32(s))
oU=Fn15597(m,ht,1)
a=m.M
if oU<=0{goto bC
}
if ht!=0{goto iA
}
if oT!=0{goto iD
}
oV=0
iE:oW=oV
goto bE
iB:vn=Fn15583(m,ap,vm,oS)
a=m.M
if vn==0{y=I
goto g
}
goto iC
iD:oV= -1
goto iE
ip:if hu!=0{goto iF
}
if oX!=0{goto iG
}
oZ=0
iH:o0=oZ
iI:if o0==0{y=I
goto g
}
goto iq
iF:vq=Fn15583(m,hu,oX,oY)
a=m.M
o0=vq
goto iI
iG:oZ= -1
goto iH
ir:if hv!=0{goto iJ
}
if o1!=0{goto iK
}
o3=0
iL:o4=o3
iM:if o4==0{y=I
goto g
}
goto is
iJ:vr=Fn15583(m,hv,o1,o2)
a=m.M
o4=vr
goto iM
iK:o3= -1
goto iL
it:if hw!=0{goto iN
}
if o5!=0{goto iO
}
o7=0
iP:o8=o7
iQ:if o8==0{y=I
goto g
}
goto iu
iN:vs=Fn15583(m,hw,o5,o6)
a=m.M
o8=vs
goto iQ
iO:o7= -1
goto iP
bD:pd= *_i32(a,uint32(c)+40)
hy= *_i32(a,uint32(s))
pe=Fn15597(m,hy,1)
a=m.M
if pe<=0{goto s
}
if hy!=0{goto iR
}
if pd!=0{goto iS
}
pf=0
iT:pg=pf
iU:if pg!=0{goto s
}
vw=int32(*_u8(a,uint32(df)+25))
if vw!=0{goto K
}
ph=1000
goto iz
iv:vt=Fn15583(m,hx,o9,pa)
a=m.M
pc=vt
goto iy
iw:pb= -1
goto ix
iR:vv=Fn15583(m,hy,pd,pe)
a=m.M
pg=vv
goto iU
iS:pf= -1
goto iT
ay:if y!=h{goto az
}
if dx!=k{goto az
}
if h!=0{goto iV
}
iW:qP=1
if k==0{goto iX
}
if as==i{goto aA
}
if k<=0{goto aA
}
if as==0{goto iY
}
if i==0{goto iZ
}
in=as
io=i
ip=k-1
i0:v8=int32(*_u8(a,uint32(in)))
qQ=int32(*_u8(a,uint32(io)))
qR=v8-qQ
if qR!=0{qS=qR
goto i1
}
if ip==0{goto aA
}
iq=1
if qQ!=0{in=in+iq
io=io+iq
ip=ip-iq
goto i0
}
aA:qS=0
i1:ir=qS
bF:if ir==0{at=i
au=qP
X=k
av=g
Y=h
goto l
}
az:at=as
au=1
X=dx
av=x
Y=y
goto l
c6:as=0
dx=oQ
goto ay
i2: *_u8(a,uint32(b)+33)=uint8(qf)
*_i32(a,uint32(b)+44)=dv
if qh!=0{goto i3
}
h9=dv
i4:vP=int32(*_u8(a,uint32(h9)))
if vP==0{goto i5
}
t=b+44
dw=b+8
vQ= *_i32(a,uint32(t))
ar=vQ
K=0
i6:qk=int32(*_u8(a,uint32(ar)))
if qk!=39{goto i7
}
*_i32(a,uint32(t))=ar+1
vT=int32(*_u8(a,uint32(ar)+1))
if vT!=0{goto A
}
aB:L= -1
h:if L<0{w=i
goto b
}
v5= *_i32(a,uint32(b)+44)
v6=int32(*_u8(a,uint32(v5)))
if v6!=0{w=i
goto b
}
as=h9
dx=L
goto ay
bG:goto i2
dy:h8=f+aq
vN=int32(*_u8(a,uint32(h8)))
if vN!=0{f=h8
z=J
pk=aq
pl=W
goto c7
}
dv=h8
qf=J
qg=aq
qh=W
goto bG
aT:hS= *_i32(a,uint32(c)+44)
pJ=0
if f==pJ{dr=pJ
goto i8
}
hT=1
do=f
i9:dp=int32(*_u8(a,uint32(do)))
if dp==0{pN=do
goto ja
}
hU=do+1
if 0<=base.I32_extend8_s(dp){bd=hU
goto aC
}
if dp&64==0{bd=hU
goto aC
}
hV=dp
dq=hU
jb:vG=int32(*_u8(a,uint32(dq)))
if vG==0{bd=dq
goto aC
}
pK=1
pL=dq+pK
if hV&32!=0{hV=hV<<(uint(pK)%32)
dq=pL
goto jb
}
bd=pL
aC:pM=1
if pM<hT{hT=hT-pM
do=bd
goto i9
}
pN=bd
ja:pO=pN-f
pP=0
if pP<pO{goto jc
}
pQ=pP
jd:dr=pQ
i8:if dr<=0{goto bH
}
if f==hS{goto aD
}
if dr<=0{goto aD
}
if f==0{goto je
}
if hS==0{goto jf
}
hW=f
hX=hS
hY=dr-1
jg:vH=int32(*_u8(a,uint32(hW)))
pR=int32(*_u8(a,uint32(hX)))
pS=vH-pR
if pS!=0{pT=pS
goto jh
}
if hY==0{goto aD
}
hZ=1
if pR!=0{hW=hW+hZ
hX=hX+hZ
hY=hY-hZ
goto jg
}
aD:pT=0
jh:h0=pT
bI:if h0!=0{goto bH
}
J=z
W=0
goto k
dc:pt=pr
goto dd
de:if f==hA{goto aE
}
if dj<=0{goto aE
}
if f==0{goto ji
}
if hA==0{goto jj
}
hE=f
hF=hA
hG=dj-1
jk:vD=int32(*_u8(a,uint32(hE)))
pu=int32(*_u8(a,uint32(hF)))
pv=vD-pu
if pv!=0{pw=pv
goto jl
}
if hG==0{goto aE
}
hH=1
if pu!=0{hE=hE+hH
hF=hF+hH
hG=hG-hH
goto jk
}
aE:pw=0
jl:hI=pw
bJ:if hI==0{goto dq
}
goto df
ji:hI= -1
goto bJ
jj:hI=1
goto bJ
dk:pE=pC
goto dl
dm:hR= -1
goto aU
dn:hR=1
goto aU
bH:be=0
pU= *_i32(a,uint32(c)+8)
pV=Fn15597(m,f,1)
a=m.M
if pV<=be{goto jm
}
if f==0{goto jn
}
vI=Fn15583(m,f,pU,pV)
a=m.M
h1=vI
bK:if h1==0{goto jo
}
pX= *_i32(a,uint32(c)+28)
pY=Fn15597(m,f,1)
a=m.M
if pY<=0{goto jp
}
if f==0{goto jq
}
vJ=Fn15583(m,f,pX,pY)
a=m.M
h2=vJ
bL:if h2==0{goto jr
}
p0= *_i32(a,uint32(c)+32)
p1=Fn15597(m,f,1)
a=m.M
if p1<=0{goto js
}
if f==0{goto jt
}
vK=Fn15583(m,f,p0,p1)
a=m.M
h3=vK
bM:if h3==0{goto ju
}
p3= *_i32(a,uint32(c)+12)
p4=Fn15597(m,f,1)
a=m.M
if p4<=0{goto jv
}
if f==0{goto jw
}
vL=Fn15583(m,f,p3,p4)
a=m.M
h4=vL
bN:if h4==0{J=z
W=be
goto k
}
dv=f
qf=z
qg=pk
qh=pl
goto bG
jc:pQ=pO
goto jd
je:h0= -1
goto bI
jf:h0=1
goto bI
jm:h1= -1
goto bK
jn:if pU!=0{goto jx
}
pW=0
jy:h1=pW
goto bK
jx:pW= -1
goto jy
jo:J=z
W=be
goto k
jp:h2= -1
goto bL
jq:if pX!=0{goto jz
}
pZ=0
jA:h2=pZ
goto bL
jz:pZ= -1
goto jA
jr:J=z
W=be
goto k
js:h3= -1
goto bM
jt:if p0!=0{goto jB
}
p2=0
jC:h3=p2
goto bM
jB:p2= -1
goto jC
ju:J=z
W=be
goto k
jv:h4= -1
goto bN
jw:if p3!=0{goto jD
}
p5=0
jE:h4=p5
goto bN
jD:p5= -1
goto jE
dw:qd=qb
goto dx
i3:vO=0
*_u8(a,uint32(b)+33)=uint8(vO)
qi=dv-qg
*_i32(a,uint32(b)+44)=qi
h9=qi
goto i4
i5:qj=0
as=qj
dx=qj
goto ay
A:v3= *_i32(a,uint32(t))
ih=Fn15597(m,v3,1)
a=m.M
if ih<=0{goto aB
}
v4= *_i32(a,uint32(t))
qL=v4+ih
*_i32(a,uint32(t))=qL
ar=qL
K=ih+K
goto i6
bO:qq= *_i32(a,uint32(c)+28)
ib= *_i32(a,uint32(t))
qr=Fn15597(m,ib,1)
a=m.M
if 0<qr{goto jF
}
jG:qu= *_i32(a,uint32(c)+32)
ic= *_i32(a,uint32(t))
qv=Fn15597(m,ic,1)
a=m.M
if 0<qv{goto jH
}
jI:qy= *_i32(a,uint32(c)+12)
id= *_i32(a,uint32(t))
qz=Fn15597(m,id,1)
a=m.M
if 0<qz{goto jJ
}
jK:qC= *_i32(a,uint32(c)+36)
ie= *_i32(a,uint32(t))
qD=Fn15597(m,ie,1)
a=m.M
if qD<=0{goto bP
}
if ie!=0{goto jL
}
if qC!=0{goto jM
}
qE=0
jN:qF=qE
jO:if qF!=0{goto bP
}
vZ=int32(*_u8(a,uint32(dw)+25))
if vZ!=0{goto aB
}
qK=100
jP:v2=1
*_u8(a,uint32(dw)+25)=uint8(v2)
*_i32(a,uint32(dw)+20)=qK
goto A
bQ:if qp==0{L=K
goto h
}
goto bO
jQ:vU=Fn15583(m,ia,qm,qn)
a=m.M
qp=vU
goto bQ
i7:if qk==0{L=K
goto h
}
vR= *_i32(a,uint32(c)+44)
ql=Fn15597(m,ar,1)
a=m.M
if 0<ql{goto jR
}
jS:qm= *_i32(a,uint32(c)+8)
ia= *_i32(a,uint32(t))
qn=Fn15597(m,ia,1)
a=m.M
if qn<=0{goto bO
}
if ia!=0{goto jQ
}
if qm!=0{goto jT
}
qo=0
jU:qp=qo
goto bQ
jR:vS=Fn15583(m,ar,vR,ql)
a=m.M
if vS==0{L=K
goto h
}
goto jS
jT:qo= -1
goto jU
jF:if ib!=0{goto jV
}
if qq!=0{goto jW
}
qs=0
jX:qt=qs
jY:if qt==0{L=K
goto h
}
goto jG
jV:vV=Fn15583(m,ib,qq,qr)
a=m.M
qt=vV
goto jY
jW:qs= -1
goto jX
jH:if ic!=0{goto jZ
}
if qu!=0{goto j0
}
qw=0
j1:qx=qw
j2:if qx==0{L=K
goto h
}
goto jI
jZ:vW=Fn15583(m,ic,qu,qv)
a=m.M
qx=vW
goto j2
j0:qw= -1
goto j1
jJ:if id!=0{goto j3
}
if qy!=0{goto j4
}
qA=0
j5:qB=qA
j6:if qB==0{L=K
goto h
}
goto jK
j3:vX=Fn15583(m,id,qy,qz)
a=m.M
qB=vX
goto j6
j4:qA= -1
goto j5
bP:qG= *_i32(a,uint32(c)+40)
ig= *_i32(a,uint32(t))
qH=Fn15597(m,ig,1)
a=m.M
if qH<=0{goto A
}
if ig!=0{goto j7
}
if qG!=0{goto j8
}
qI=0
j9:qJ=qI
ka:if qJ!=0{goto A
}
v1=int32(*_u8(a,uint32(dw)+25))
if v1!=0{goto aB
}
qK=1000
goto jP
jL:vY=Fn15583(m,ie,qC,qD)
a=m.M
qF=vY
goto jO
jM:qE= -1
goto jN
j7:v0=Fn15583(m,ig,qG,qH)
a=m.M
qJ=v0
goto ka
j8:qI= -1
goto j9
iV:if x==g{goto aF
}
if h<=0{goto aF
}
if x==0{goto kb
}
if g==0{goto kc
}
ii=x
ij=g
ik=h-1
kd:v7=int32(*_u8(a,uint32(ii)))
qM=int32(*_u8(a,uint32(ij)))
qN=v7-qM
if qN!=0{qO=qN
goto ke
}
if ik==0{goto aF
}
il=1
if qM!=0{ii=ii+il
ij=ij+il
ik=ik-il
goto kd
}
aF:qO=0
ke:im=qO
bR:if im!=0{goto az
}
goto iW
kb:im= -1
goto bR
kc:im=1
goto bR
iX:at=i
au=qP
X=0
av=g
Y=h
goto l
iY:ir= -1
goto bF
iZ:ir=1
goto bF
kf:wf=Fn15592(m,it,q0)
a=m.M
wg=m.ExcPending
if wg!=0{goto a
}
*_i32(a,uint32(P))=wf
goto S
bS:wd=Fn15592(m,q1,8397116)
a=m.M
we=m.ExcPending
if we!=0{goto a
}
*_i32(a,uint32(P))=wd
goto S
bT:q0= *_i32(a,uint32(c)+20)
if q0!=0{goto kf
}
q1=it
goto bS
dE:qZ= *_i32(a,uint32(P))
if c==0{q1=qZ
goto bS
}
it=qZ
goto bT
dD:qW= *_i32(a,uint32(c)+16)
if qW!=0{goto kg
}
qX=9510599
kh:qY=Fn15578(m,qX)
a=m.M
wc=m.ExcPending
if wc!=0{goto a
}
*_i32(a,uint32(P))=qY
it=qY
goto bT
dz:qU=1
goto dA
dB:qV=qU
goto dC
kg:qX=qW
goto kh
dG:dy= *_i32(a,uint32(c)+16)
q2=0
if dy==q2{ra=q2
goto ki
}
iu=1
dz=dy
kj:dA=int32(*_u8(a,uint32(dz)))
if dA==0{q6=dz
goto kk
}
iv=dz+1
if 0<=base.I32_extend8_s(dA){bh=iv
goto aG
}
if dA&64==0{bh=iv
goto aG
}
iw=dA
dB=iv
kl:wi=int32(*_u8(a,uint32(dB)))
if wi==0{bh=dB
goto aG
}
q3=1
q4=dB+q3
if iw&32!=0{iw=iw<<(uint(q3)%32)
dB=q4
goto kl
}
bh=q4
aG:q5=1
if q5<iu{iu=iu-q5
dz=bh
goto kj
}
q6=bh
kk:q7=q6-dy
q8=0
if q8<q7{goto km
}
q9=q8
kn:ra=q9
ki:wj=Fn15091(m,n,dy,ra)
a=m.M
wk=m.ExcPending
if wk!=0{goto a
}
goto dH
km:q9=q7
goto kn
dI:rb=0
ix=av
ko:wl=int32(*_u8(a,uint32(ix)))
bi=ix+base.B2i32(wl==39)
rc=0
if bi==rc{bk=rc
goto kp
}
iy=1
dC=bi
kq:dD=int32(*_u8(a,uint32(dC)))
if dD==0{rg=dC
goto kr
}
iz=dC+1
if 0<=base.I32_extend8_s(dD){bj=iz
goto aH
}
if dD&64==0{bj=iz
goto aH
}
iA=dD
dE=iz
ks:wm=int32(*_u8(a,uint32(dE)))
if wm==0{bj=dE
goto aH
}
rd=1
re=dE+rd
if iA&32!=0{iA=iA<<(uint(rd)%32)
dE=re
goto ks
}
bj=re
aH:rf=1
if rf<iy{iy=iy-rf
dC=bj
goto kq
}
rg=bj
kr:rh=rg-bi
ri=0
if ri<rh{goto kt
}
rj=ri
ku:bk=rj
kp: *_i32(a,uint32(b)+40)=bk
wn=Fn15091(m,n,bi,bk)
a=m.M
wo=m.ExcPending
if wo!=0{goto a
}
rk=bk+rb
if rk<Y{rb=rk
ix=bk+bi
goto ko
}
goto dJ
kt:rj=rh
goto ku
dK:if 309<=bl{goto kv
}
ro=bl
iB=308-bl
kw: *_i32(a,uint32(b)+20)=iB
bm=iB
bn=ro
rp=308
goto dL
kv:rn=308
*_i32(a,uint32(b)+16)=rn
ro=rn
iB=0
goto kw
dM:s2=ax<<1
if uint64(s2)<=uint64(ja){goto kx
}
rr=base.I32_wrap_i64(int64(uint64(bz)>>52))&2047
if iC==0{goto ky
}
dF=iC
jb=ax&4503599627370495|4503599627370496
kz:if rr==0{goto kA
}
dG=rr
jc=bz&4503599627370495|4503599627370496
kB:if dG<dF{goto kC
}
jf=jb
iF=dF
kD:jg=jf-jc
if jg<0{d9=jf
goto bU
}
if jg!=0{d9=jg
goto bU
}
bv=base.F64_mul(aa,float64(0))
goto t
kx:if ja==s2{goto kE
}
sT=aa
kF:bv=sT
goto t
kE:sT=base.F64_mul(aa,float64(0))
goto kF
ky:rs=0
s3=ax<<12
if 0<=s3{goto kG
}
iD=rs
kH:dF=iD
jb=ax<<(uint(base.I64_extend_i32_u(1-iD))%64)
goto kz
kG:s4=s3
rt=rs
kI:ru=rt-1
s5=s4<<1
if 0<=s5{s4=s5
rt=ru
goto kI
}
iD=ru
goto kH
kA:rv=0
s6=bz<<12
if 0<=s6{goto kJ
}
iE=rv
kK:dG=iE
jc=bz<<(uint(base.I64_extend_i32_u(1-iE))%64)
goto kB
kJ:s7=s6
rw=rv
kL:rx=rw-1
s8=s7<<1
if 0<=s8{s7=s8
rw=rx
goto kL
}
iE=rx
goto kK
kC:jd=jb
ry=dF
kM:je=jd-jc
if je<0{s9=jd
goto bV
}
if je!=0{s9=je
goto bV
}
bv=base.F64_mul(aa,float64(0))
goto t
kN:jf=ta
iF=dG
goto kD
bV:ta=s9<<1
rz=ry-1
if dG<rz{jd=ta
ry=rz
goto kM
}
goto kN
bU:if uint64(d9)<=4503599627370495{goto kO
}
ji=d9
dH=iF
kP:if 0<dH{goto kQ
}
tc=int64(uint64(ji)>>(uint(base.I64_extend_i32_u(1-dH))%64))
kR:bv=base.F64_reinterpret_i64(tc|ax&int64(-9223372036854775807-1))
goto t
kO:jh=d9
rA=iF
kS:rB=rA-1
tb=jh<<1
if uint64(jh)<2251799813685248{jh=tb
rA=rB
goto kS
}
ji=tb
dH=rB
goto kP
kQ:tc=ji-4503599627370496|base.I64_extend_i32_u(dH)<<52
goto kR
aW:wH= *_i32(a,uint32(c)+44)
wI=int32(*_u8(a,uint32(wH)))
rL= *_i32(a,uint32(b)+12)
wJ= *_i32(a,uint32(b)+24)
Fn37205(m,n,base.F64_floor(d7),wI,rL,wJ,44,1)
a=m.M
wK=m.ExcPending
if wK!=0{goto a
}
iH=rL
goto dS
dN:rF=0
goto dQ
dO:rE=rC
goto dP
bW:bo= -1
goto u
c: *_i32(a,uint32(N))=0
goto bW
aX:if N==0{goto bW
}
goto c
dR:if dJ==1{goto c
}
wq=int32(*_i8(a,uint32(l)+1))
if-65<wq{goto c
}
rH=224
if dK&rH!=rH{*_i32(a,uint32(N))=2
wA=int32(*_u8(a,uint32(l)+1))
wB=int32(*_u8(a,uint32(l)))
bo=wA&63|wB&31<<6
goto u
}
if uint32(dJ)<3{goto c
}
wr=int32(*_i8(a,uint32(l)+2))
if-65<wr{goto c
}
rI=240
if dK&rI!=rI{*_i32(a,uint32(N))=3
wx=int32(*_u8(a,uint32(l)+2))
rJ=63
wy=int32(*_u8(a,uint32(l)+1))
wz=int32(*_u8(a,uint32(l)))
bo=wx&rJ|(wy&rJ<<6|wz&15<<12)
goto u
}
if dJ==3{goto c
}
if dK&248!=240{goto c
}
ws=int32(*_i8(a,uint32(l)+3))
if-65<ws{goto c
}
*_i32(a,uint32(N))=4
wt=int32(*_u8(a,uint32(l)+3))
iG=63
wu=int32(*_u8(a,uint32(l)+1))
wv=int32(*_u8(a,uint32(l)))
ww=int32(*_u8(a,uint32(l)+2))
bo=wt&iG|(wu&iG<<12|wv&7<<18|ww&iG<<6)
goto u
dX:rW=rU
goto dY
dZ:wP=int32(*_u8(a,uint32(b)+32))
if wP==0{goto Q
}
dP= *_i32(a,uint32(c)+28)
rY=0
if dP==rY{r6=rY
goto kT
}
iL=1
dQ=dP
kU:dR=int32(*_u8(a,uint32(dQ)))
if dR==0{r2=dQ
goto kV
}
iM=dQ+1
if 0<=base.I32_extend8_s(dR){bq=iM
goto aI
}
if dR&64==0{bq=iM
goto aI
}
iN=dR
dS=iM
kW:wQ=int32(*_u8(a,uint32(dS)))
if wQ==0{bq=dS
goto aI
}
rZ=1
r0=dS+rZ
if iN&32!=0{iN=iN<<(uint(rZ)%32)
dS=r0
goto kW
}
bq=r0
aI:r1=1
if r1<iL{iL=iL-r1
dQ=bq
goto kU
}
r2=bq
kV:r3=r2-dP
r4=0
if r4<r3{goto kX
}
r5=r4
kY:r6=r5
kT:wR=Fn15091(m,n,dP,r6)
a=m.M
wS=m.ExcPending
if wS!=0{goto a
}
goto Q
kX:r5=r3
goto kY
d4:se=sc
goto d5
d6:td=ay<<1
if uint64(td)<=uint64(jj){goto kZ
}
sh=base.I32_wrap_i64(int64(uint64(bA)>>52))&2047
if iR==0{goto k0
}
dX=iR
jk=ay&4503599627370495|4503599627370496
k1:if sh==0{goto k2
}
dY=sh
jl=bA&4503599627370495|4503599627370496
k3:if dY<dX{goto k4
}
jo=jk
iU=dX
k5:jp=jo-jl
if jp<0{ea=jo
goto bX
}
if jp!=0{ea=jp
goto bX
}
bw=base.F64_mul(A,float64(0))
goto v
kZ:if jj==td{goto k6
}
sX=A
k7:bw=sX
goto v
k6:sX=base.F64_mul(A,float64(0))
goto k7
k0:si=0
te=ay<<12
if 0<=te{goto k8
}
iS=si
k9:dX=iS
jk=ay<<(uint(base.I64_extend_i32_u(1-iS))%64)
goto k1
k8:tf=te
sj=si
la:sk=sj-1
tg=tf<<1
if 0<=tg{tf=tg
sj=sk
goto la
}
iS=sk
goto k9
k2:sl=0
th=bA<<12
if 0<=th{goto lb
}
iT=sl
lc:dY=iT
jl=bA<<(uint(base.I64_extend_i32_u(1-iT))%64)
goto k3
lb:ti=th
sm=sl
ld:sn=sm-1
tj=ti<<1
if 0<=tj{ti=tj
sm=sn
goto ld
}
iT=sn
goto lc
k4:jm=jk
so=dX
le:jn=jm-jl
if jn<0{tk=jm
goto bY
}
if jn!=0{tk=jn
goto bY
}
bw=base.F64_mul(A,float64(0))
goto v
lf:jo=tl
iU=dY
goto k5
bY:tl=tk<<1
sp=so-1
if dY<sp{jm=tl
so=sp
goto le
}
goto lf
bX:if uint64(ea)<=4503599627370495{goto lg
}
jr=ea
dZ=iU
lh:if 0<dZ{goto li
}
tn=int64(uint64(jr)>>(uint(base.I64_extend_i32_u(1-dZ))%64))
lj:bw=base.F64_reinterpret_i64(tn|ay&int64(-9223372036854775807-1))
goto v
lg:jq=ea
sq=iU
lk:sr=sq-1
tm=jq<<1
if uint64(jq)<2251799813685248{jq=tm
sq=sr
goto lk
}
jr=tm
dZ=sr
goto lh
li:tn=jr-4503599627370496|base.I64_extend_i32_u(dZ)<<52
goto lj
d7:i0=Z
i9=A
goto a2
d8:i0=Z
i9=A
goto a2
ea:to=az<<1
if uint64(to)<=uint64(js){goto ll
}
su=base.I32_wrap_i64(int64(uint64(bB)>>52))&2047
if iW==0{goto lm
}
d0=iW
jt=az&4503599627370495|4503599627370496
ln:if su==0{goto lo
}
d1=su
ju=bB&4503599627370495|4503599627370496
lp:if d1<d0{goto lq
}
jx=jt
iZ=d0
lr:jy=jx-ju
if jy<0{eb=jx
goto bZ
}
if jy!=0{eb=jy
goto bZ
}
by=base.F64_mul(O,float64(0))
goto w
ll:if js==to{goto ls
}
s0=O
lt:by=s0
goto w
ls:s0=base.F64_mul(O,float64(0))
goto lt
lm:sv=0
tp=az<<12
if 0<=tp{goto lu
}
iX=sv
lv:d0=iX
jt=az<<(uint(base.I64_extend_i32_u(1-iX))%64)
goto ln
lu:tq=tp
sw=sv
lw:sx=sw-1
tr=tq<<1
if 0<=tr{tq=tr
sw=sx
goto lw
}
iX=sx
goto lv
lo:sy=0
ts=bB<<12
if 0<=ts{goto lx
}
iY=sy
ly:d1=iY
ju=bB<<(uint(base.I64_extend_i32_u(1-iY))%64)
goto lp
lx:tt=ts
sz=sy
lz:sA=sz-1
tu=tt<<1
if 0<=tu{tt=tu
sz=sA
goto lz
}
iY=sA
goto ly
lq:jv=jt
sB=d0
lA:jw=jv-ju
if jw<0{tv=jv
goto b0
}
if jw!=0{tv=jw
goto b0
}
by=base.F64_mul(O,float64(0))
goto w
lB:jx=tw
iZ=d1
goto lr
b0:tw=tv<<1
sC=sB-1
if d1<sC{jv=tw
sB=sC
goto lA
}
goto lB
bZ:if uint64(eb)<=4503599627370495{goto lC
}
jA=eb
d2=iZ
lD:if 0<d2{goto lE
}
ty=int64(uint64(jA)>>(uint(base.I64_extend_i32_u(1-d2))%64))
lF:by=base.F64_reinterpret_i64(ty|az&int64(-9223372036854775807-1))
goto w
lC:jz=eb
sD=iZ
lG:sE=sD-1
tx=jz<<1
if uint64(jz)<2251799813685248{jz=tx
sD=sE
goto lG
}
jA=tx
d2=sE
goto lD
lE:ty=jA-4503599627370496|base.I64_extend_i32_u(d2)<<52
goto lF
ec:i2=at
sF=0
lH:wZ=int32(*_u8(a,uint32(i2)))
bs=i2+base.B2i32(wZ==39)
sG=0
if bs==sG{i6=sG
goto lI
}
i3=1
d3=bs
lJ:d4=int32(*_u8(a,uint32(d3)))
if d4==0{sK=d3
goto lK
}
i4=d3+1
if 0<=base.I32_extend8_s(d4){bt=i4
goto aJ
}
if d4&64==0{bt=i4
goto aJ
}
i5=d4
d5=i4
lL:w0=int32(*_u8(a,uint32(d5)))
if w0==0{bt=d5
goto aJ
}
sH=1
sI=d5+sH
if i5&32!=0{i5=i5<<(uint(sH)%32)
d5=sI
goto lL
}
bt=sI
aJ:sJ=1
if sJ<i3{i3=i3-sJ
d3=bt
goto lJ
}
sK=bt
lK:sL=sK-bs
sM=0
if sM<sL{goto lM
}
sN=sM
lN:i6=sN
lI: *_i32(a,uint32(b)+40)=i6
w1=Fn15091(m,n,bs,i6)
a=m.M
w2=m.ExcPending
if w2!=0{goto a
}
sO= *_i32(a,uint32(b)+40)
sP=sO+sF
if sP<X{i2=bs+sO
sF=sP
goto lH
}
goto ed
lM:sN=sL
goto lN
ee:sQ=0
goto ef
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
