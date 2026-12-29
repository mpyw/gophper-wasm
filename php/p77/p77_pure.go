//go:build !arm64 && !amd64

package p77
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p76"
"math"
"unsafe"
)
func Fn2039(m*base.Module,l0 int32)int32{return l0+48
}
func Fn2212(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c6,b,bc,c7,c8,at,c9,bd,da,db,dc,be,dd,bf,C,de int32
var df,dg,dh,di,dj,bg,dk,au,dl,dm,dn,bh,do,dp,e,dq int32
var dr,ds,dt,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG int32
var dH,bi,bj,dI,dJ,dK,dL,bk,av,dM,bl,bm,dN,bn,dO,dP int32
var dQ,Z,aw,bo,bp,aa,ab,dR,u,dS,dT,dU,bq,ax,D,K int32
var dV,dW,br,ay,dX,dY,dZ,az,d0,d1,v,d2,L,d3,d4,d5 int32
var bs,aA,bt,d6,bu,bv,aB,bw,bx,g,d7,d8,aC,by,w,f int32
var d9,N,aD,ea,aE,E,eb,bz,ec,ed,ee,O,F,ef,eg,eh int32
var bA,aF,bB,ei,aG,bC,bD,bE,ej,ek,el,bF,bG,aH,em,en int32
var eo,ep,eq,er,es,et,eu,ev,bH,ew,aI,ex,bI,x,ey,bJ int32
var aJ,bK,bL,aK,ez,eA,eB,bM,eC,eD,eE,eF,bN,eG,eH,eI int32
var eJ,ac,bO,eK,aL,bP,eL,eM,eN,eO,bQ,eP,bR,ad,eQ,aM int32
var eR,eS,aN,eT,eU,eV,eW,eX,eY,aO,k,eZ,aP,G,l,aQ int32
var bS,bT,e0,bU,e1,e2,e3,e4,ae,bV,e5,aR,af,aS,bW,ag int32
var bX,h,e6,bY,e7,P,bZ,e8,aT,b0,H,b1,b2,aU,Q,b3 int32
var d,R,I,ah,aV,b4,b5,aW,n,b6,e9,fa,aX,o,ai,fb int32
var b7,fc,fd,fe,ff,b8,b9,ca,cb,aY,fg,cc,p,aZ,aj,ak int32
var a0,fh,fi,fj,cd,ce,a1,cf,fk,fl,fm,cg,ch,a2,fn,ci int32
var J,a3,fo,fp,S,a4,cj,ck,a5,cl,al,cm,a6,fq,fr,fs int32
var T,ft,fu,fv,y,fw,fx,fy,fz,fA,cn,fB,co,fC,z,A int32
var fD,cp,fE,j,cq,fF,fG,fH,fI,fJ,fK,fL,cr,B,fM,U int32
var cs,ct,am,cu,an,fN,fO,fP,fQ,ao,cv,cw,fR,a7,i,fS int32
var V,fT,fU,W,a8,fV,a9,ap,fW,fX,cx,aq,fY,fZ,cy,cz int32
var q,cA,f0,cB,f1,ba,f2,c,f3,f4 int32
var cC,f5,f6,f7,f8,f9,cD,ga,gb,gc,gd,bb,r,cE,cF,cG int64
var cH,cI,cJ,cK,X,cL,Y,ge,cM,cN,gf,gg,gh,gi,cO,s int64
var cP,cQ,cR,cS,cT,cU,cV,ar,gj,gk,gl,gm,cW,t,cX,cY int64
var cZ,c0,c1,c2,c3,as,c4,c5 int64
_,_,_,_,_,_=c7,dm,do,dK,dV,f3
c6=m.G0
b=c6-272
m.G0=b
cC= *_i64(a,uint32(l1)+120)
bc=base.B2i32(cC==0)
if bc==0{goto y
}
z:at=0
base.MemoryFill(m,b+112,at,int32(144))
base.MemoryFill(m,l0+8,at,int32(376))
*_i32(a,uint32(l0)+4)=at
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(l0)+92)= -1
c9= *_i32(a,uint32(l1))
if c9==27830688{goto A
}
dm=Fn11225(m,l1,0,2)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
bh= *_i32(a,uint32(l0))
f7= *_i64(a,uint32(bh)+120)
*_u32(a,uint32(l0)+16)=uint32(f7)
do=Fn11225(m,bh,0,0)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
k:e=0
*_i32(a,uint32(l0)+352)=e
*_i32(a,uint32(l0)+348)=l2
*_i32(a,uint32(l0)+152)=e
dq= *(*int32)(unsafe.Add(a,_consts[0]))
dr=Fn11471(m,dq)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*_i32(a,uint32(l0)+108)=dr
dt= *(*int32)(unsafe.Add(a,_consts[1]))
du=Fn11471(m,dt)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(l0)+112)=du
dw= *(*int32)(unsafe.Add(a,_consts[2]))
dx=Fn11471(m,dw)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
*_i32(a,uint32(l0)+116)=dx
dz= *(*int32)(unsafe.Add(a,_consts[3]))
dA=Fn11471(m,dz)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
*_i32(a,uint32(l0)+120)=dA
dC= *(*int32)(unsafe.Add(a,_consts[4]))
dD=Fn11471(m,dC)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
*_i32(a,uint32(l0)+124)=dD
dF= *(*int32)(unsafe.Add(a,_consts[5]))
dG=Fn11471(m,dF)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
bi=0
*_i32(a,uint32(l0)+364)=bi
*_i64(a,uint32(l0)+356)=0
*_i32(a,uint32(l0)+128)=dG
*_i32(a,uint32(l0)+20)=bi
bj= *_i32(a,uint32(l0)+16)
if uint32(bj)<=1{goto B
}
dJ= *_i32(a,uint32(l0))
dK=Fn11225(m,dJ,0,0)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bk= *_i32(a,uint32(l0))
av=Fn11211(m,bk,b+256,2)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if 4294967293<uint32(av-1){c=e
goto b
}
if uint32(av)<=1{goto C
}
bn=av
D:if bn!=2{c=e
goto b
}
dO=int32(*_u8(a,uint32(b)+256))
if dO!=255{goto n
}
dP=int32(*_u8(a,uint32(b)+257))
if dP!=216{goto n
}
*_i32(a,uint32(l0)+20)=2
dQ= *(*int32)(unsafe.Add(a,_consts[6]))
if dQ!=0{goto d
}
Z=1
aw=291
E:if Z!=0{goto F
}
bo=Z
G:if aw==254{goto H
}
bp=Z
I:aa=bp
ab=aw
o:dR= *_i32(a,uint32(l0))
u=Fn11218(m,dR)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if u== -1{goto J
}
dU=base.B2i32(u!=255)
if u!=255{goto K
}
bq=291
L:ax=base.B2i32(ab==254)&base.B2i32(0<aa)
if ax!=0{goto M
}
D=ab
N:K=aa-ax&dU
if ax!=0{aa=K
ab=D
goto o
}
if u==255{aa=K
ab=D
goto o
}
dV=base.B2i32(D!=254)
if D!=254{goto p
}
if K!=0{goto p
}
Fn2213(m,8774019,l0,8,8732059,0)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
q:br= *_i32(a,uint32(l0))
f8= *_i64(a,uint32(br)+120)
ay=Fn11218(m,br)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if ay== -1{goto O
}
dZ= *_i32(a,uint32(l0))
az=Fn11218(m,dZ)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if az== -1{goto P
}
v=az|ay<<8
if uint32(v)<=1{goto Q
}
L= *_i32(a,uint32(l0)+368)
d3= *_i32(a,uint32(l0)+372)
if L!=d3{goto R
}
d5= *_i32(a,uint32(l0)+376)
bs=1
if L!=0{goto S
}
aA=bs
T:bt=Fn11467(m,d5,aA,12,0)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
*_i32(a,uint32(l0)+372)=aA
*_i32(a,uint32(l0)+376)=bt
bu=bt
U:bv=1
*_i32(a,uint32(l0)+368)=L+bv
aB=0
bw=L*12
bx=bu+bw
*_i32(a,uint32(bx)+8)=aB
*_i64(a,uint32(bx))=65535
g=Fn11465(m,v,bv,aB)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8= *_i32(a,uint32(l0)+376)
aC=d8+bw
*_i32(a,uint32(aC)+8)=g
*_i32(a,uint32(aC))=u
*_i32(a,uint32(aC)+4)=v
*_u8(a,uint32(g))=uint8(ay)
*_u8(a,uint32(g)+1)=uint8(az)
by=2
w=g+by
f=v-by
if f==0{E=aB
goto l
}
d9= *_i32(a,uint32(l0))
N=0
V:aD=Fn11211(m,d9,N+w,f-N)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
switch aD+1{case 0:E=aD
goto l
case 1:goto W
default:}
aE=N+aD
if uint32(aE)<uint32(f){N=aE
goto V
}
E=aE
l:if E!=f{goto X
}
switch u-192{case 0,1,2,3,5,6,7,9,10,11,13,14,15:goto Y
default:case 25:goto Z
case 26:goto aa
case 33:goto ab
case 44:goto ac
case 62:goto ad
}
e:eF= *(*int32)(unsafe.Add(a,_consts[6]))
if eF==0{Z=K
aw=u
goto E
}
d:ba=0
Fn2213(m,ba,l0,2,8947302,ba)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
c=ba
b:if bc==0{goto ae
}
r:m.G0=b+272
return c
y:c7=Fn11225(m,l1,0,0)
a=m.M
c8=m.ExcPending
if c8==0{goto z
}
a:return 0
A:bd= *_i32(a,uint32(l1)+112)
if bd==0{goto k
}
da=Fn14104(m,bd,b+112)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
if da<0{goto k
}
dc= *_i32(a,uint32(b)+136)
if dc&61440==32768{goto af
}
au=0
Fn2213(m,au,l0,2,8947062,au)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
*_i32(a,uint32(l0))=0
c=au
goto b
af:be= *_i32(a,uint32(l1)+112)
dd=Fn37997(m,be)
a=m.M
bf=0
C=Fn9274(m,be,dd,bf,bf)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *_i32(a,uint32(C)+16)
dg=Fn11472(m,C+20,df)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
*_i32(a,uint32(l0)+4)=dg
di=int32(*_u8(a,uint32(C)+4))
if di&64!=0{goto s
}
dj= *_i32(a,uint32(C))
bg=dj-1
*_i32(a,uint32(C))=bg
if bg!=0{goto s
}
Fn11415(m,C)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
s:f5= *_i64(a,uint32(b)+200)
*_i64(a,uint32(l0)+8)=f5
f6= *_i64(a,uint32(b)+160)
*_u32(a,uint32(l0)+16)=uint32(f6)
goto k
B: *_i32(a,uint32(b))=bj
Fn2213(m,0,l0,2,9513497,b)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
c=e
goto b
C:bl=1
bm=Fn11211(m,bk,b+256|bl,bl)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if 4294967293<uint32(bm-1){c=e
goto b
}
bn=bm+1
goto D
n:eI= *_i32(a,uint32(l0)+16)
if uint32(eI)<8{c=e
goto b
}
eJ= *_i32(a,uint32(l0))
ac=0
ag:bO=Fn11211(m,eJ,ac+(b+256|2),6-ac)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if 4294967293<uint32(bO-1){c=e
goto b
}
aL=ac+bO
if uint32(aL)<6{ac=aL
goto ag
}
if aL!=6{c=e
goto b
}
bP= *_i32(a,uint32(b)+256)
if bP!=704662861{goto ah
}
bR=1
*_i32(a,uint32(l0)+92)=bR
ad=8
*_i32(a,uint32(l0)+20)=ad
eQ= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l0)+176)=eQ|ad
aM= *_i32(a,uint32(b)+260)
eR=Fn2221(m,l0,int32(uint32((aM^base.I32_rotr(aM,int32(16)))&-16711936)>>(uint(ad)%32))^base.I32_rotr(aM,ad),3)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
if eR!=0{c=bR
goto b
}
aN=0
Fn2213(m,aN,l0,2,8947338,aN)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
c=aN
goto b
Z:bN=0
Fn2213(m,bN,l0,2,9600952,bN)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
eH= *_i32(a,uint32(l0)+176)
if eH&-3==0{goto d
}
c=1
goto b
F:bo=2
goto G
H:bp=bo
goto I
J: *_i32(a,uint32(b)+16)=9034501
Fn2213(m,0,l0,2,8635152,b+16)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto d
K:bq=254
goto L
M:D=bq
goto N
p:if D!=254{goto q
}
if K==0{goto q
}
c=1
goto b
O: *_i32(a,uint32(b)+32)=9034501
Fn2213(m,0,l0,2,8635152,b+32)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto d
P: *_i32(a,uint32(b)+48)=9034501
Fn2213(m,0,l0,2,8635152,b+48)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
goto d
Q: *_i32(a,uint32(b)+64)=9034501
Fn2213(m,0,l0,2,8635152,b- -64)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
goto d
R:d4= *_i32(a,uint32(l0)+376)
bu=d4
goto U
S:aA=L<<(uint(bs)%32)
goto T
W:E=N
goto l
X: *_i32(a,uint32(b)+108)=f
*_i32(a,uint32(b)+104)=f
*_i32(a,uint32(b)+100)=E
*_i32(a,uint32(b)+96)=E
Fn2213(m,0,l0,2,9513245,b+96)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
goto d
Y:if uint32(f)<6{goto d
}
eA=int32(*_u8(a,uint32(g)+6))
eB=int32(*_u8(a,uint32(g)+5))
bM=8
*_i32(a,uint32(l0)+28)=eA|eB<<(uint(bM)%32)
eC=int32(*_u8(a,uint32(g)+4))
eD=int32(*_u8(a,uint32(g)+3))
*_i32(a,uint32(l0)+24)=eC|eD<<(uint(bM)%32)
eE=int32(*_u8(a,uint32(g)+7))
if eE==3{goto ai
}
*_i32(a,uint32(l0)+32)=0
goto e
ac:bI=Fn37982(m,w,0,f)
a=m.M
if bI!=0{goto aj
}
x=f
ak:if x==0{goto e
}
Fn2216(m,l0,11,8406217,-1,2,x,w,x)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if uint32(v)<=uint32(x+3){goto e
}
bJ= -1
aJ=x+w+1
bK=f+(x^bJ)
bL=Fn37982(m,aJ,0,bK)
a=m.M
if bL!=0{goto al
}
aK=bK
am:Fn2216(m,l0,11,8706186,bJ,2,aK,aJ,aK)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto e
ab:et=int32(*_u8(a,uint32(l0)+176))
if et&8!=0{goto e
}
if 9<=uint32(v){goto an
}
ao:bH=0
Fn2213(m,bH,l0,2,8986041,bH)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
goto e
ad:Fn2216(m,l0,5,8489788,-2,2,f,w,f)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
goto e
aa:bz=1
ec= *_i32(a,uint32(l0)+352)
if ec==0{c=bz
goto b
}
ed= *_i32(a,uint32(l0)+16)
ee= *_i32(a,uint32(l0))
f9= *_i64(a,uint32(ee)+120)
O=ed-base.I32_wrap_i64(f9)
F= *_i32(a,uint32(l0)+368)
ef= *_i32(a,uint32(l0)+372)
if F!=ef{goto ap
}
eh= *_i32(a,uint32(l0)+376)
bA=1
if F!=0{goto aq
}
aF=bA
ar:bB=Fn11467(m,eh,aF,12,0)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
*_i32(a,uint32(l0)+372)=aF
*_i32(a,uint32(l0)+376)=bB
aG=bB
as: *_i32(a,uint32(l0)+368)=F+1
bC=0
bD=F*12
bE=aG+bD
*_i32(a,uint32(bE)+8)=bC
*_i64(a,uint32(bE))=65535
if O!=0{goto at
}
bF=bC
bG=aG
au:aH=bG+bD
*_i32(a,uint32(aH)+8)=bF
*_i32(a,uint32(aH))=291
*_i32(a,uint32(aH)+4)=O
em= *_i32(a,uint32(l0))
en= *_i32(a,uint32(l0)+376)
eo= *_i32(a,uint32(en+F*12)+8)
ep=Fn2219(m,em,eo,O)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if ep==O{c=bz
goto b
}
*_i32(a,uint32(b)+80)=9071559
Fn2213(m,0,l0,2,8635152,b+80)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
goto d
ap:eg= *_i32(a,uint32(l0)+376)
aG=eg
goto as
aq:aF=F<<(uint(bA)%32)
goto ar
at:ej=Fn11465(m,O,1,0)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
el= *_i32(a,uint32(l0)+376)
bF=ej
bG=el
goto au
av:aI=8
Fn2220(m,l0,g+aI,v-aI,base.I32_wrap_i64(f8)+aI)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
goto e
an:eu=int32(*_u16(a,uint32(g+6)))
ev= *_i32(a,uint32(w))
if eu|(ev^1718188101)==0{goto av
}
goto ao
aj:x=bI-w
goto ak
al:aK=bL-aJ
goto am
ai: *_i32(a,uint32(l0)+32)=1
goto e
aw:eU= *_i32(a,uint32(l0)+16)
if uint32(eU)<17{goto i
}
eV= *_i32(a,uint32(b)+260)
if eV!=1887007846{goto i
}
eW= *_i32(a,uint32(l0))
eX=Fn2219(m,eW,b+256|8,4)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
if eX!=4{goto i
}
aO= *_i32(a,uint32(b)+264)
if aO==828795245{goto t
}
if aO==2020173160{goto t
}
if aO!=1667851624{goto i
}
t:k=0
eZ=m.G0
aP=16
G=eZ-aP
m.G0=G
l=b+256
aQ= *_i32(a,uint32(l))
bS=8
bT=int32(uint32((aQ^base.I32_rotr(aQ,aP))&-16711936)>>(uint(bS)%32))^base.I32_rotr(aQ,bS)
e0= *_i32(a,uint32(l0)+16)
if uint32(e0-aP)<=uint32(bT){j=k
goto f
}
bU=bT
ax:e1= *_i32(a,uint32(l0))
cD=base.I64_extend_i32_u(bU)
e2=Fn11225(m,e1,cD,0)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if e2<0{j=k
goto f
}
e4= *_i32(a,uint32(l0))
ae=0
ay:bV=Fn11211(m,e4,ae+l,16-ae)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if 4294967293<uint32(bV-1){j=k
goto f
}
aR=ae+bV
if uint32(aR)<16{ae=aR
goto ay
}
if aR!=16{j=k
goto f
}
ga=int64(*_u8(a,uint32(l)+3))
gb=int64(*_u8(a,uint32(l)+1))
gc=int64(*_u8(a,uint32(l)))
gd=int64(*_u8(a,uint32(l)+2))
bb=ga|(gb<<16|gc<<24|gd<<8)
if bb==1{goto az
}
af=8
X=bb
aA:cL=base.I64_extend_i32_u(af)
if uint64(X)<uint64(cL){j=k
goto f
}
aS= *_i32(a,uint32(l)+4)
bW=8
if int32(uint32((aS^base.I32_rotr(aS,int32(16)))&-16711936)>>(uint(bW)%32))^base.I32_rotr(aS,bW)==1835365473{goto aB
}
c5=cD+X
if uint64(c5)<uint64(X){j=k
goto f
}
cp=base.I32_wrap_i64(c5)
fE= *_i32(a,uint32(l0)+16)
if uint32(cp)<uint32(fE-16){bU=cp
goto ax
}
j=k
f:m.G0=G+16
if j!=0{goto aC
}
cq=0
Fn2213(m,cq,l0,2,8947320,cq)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
c=e
goto b
ah:if bP!=2771273{goto aw
}
*_i32(a,uint32(l0)+92)=0
*_i32(a,uint32(l0)+20)=7
eL= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l0)+176)=eL|8
eM= *_i32(a,uint32(b)+260)
eN=Fn2221(m,l0,eM,3)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if eN!=0{goto aD
}
bQ=0
Fn2213(m,bQ,l0,2,8947338,bQ)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
c=e
goto b
aD:c=1
goto b
i:fG= *_i32(a,uint32(l0)+16)
if uint32(fG)<16{goto j
}
fH= *_i32(a,uint32(b)+256)
if fH!=1179011410{goto j
}
fI= *_i32(a,uint32(l0))
fJ=Fn2219(m,fI,b+256|8,4)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
if fJ!=4{goto j
}
fL= *_i32(a,uint32(b)+264)
if fL!=1346520407{goto j
}
cr= *_i32(a,uint32(b)+260)
B=0
fM=m.G0
U=fM-16
m.G0=U
cs= *_i32(a,uint32(l0)+16)
ct=8
if uint32(cs-ct)<uint32(cr){goto aE
}
am=cr+ct
aF:if uint32(am)<20{q=B
goto g
}
cu=12
an=20
aG:fN= *_i32(a,uint32(l0))
fO=Fn11225(m,fN,base.I64_extend_i32_u(cu),0)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
if fO<0{q=B
goto g
}
fQ= *_i32(a,uint32(l0))
ao=0
aH:cv=8
cw=Fn11211(m,fQ,U+cv+ao,cv-ao)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
if 4294967293<uint32(cw-1){q=B
goto g
}
a7=cw+ao
if uint32(a7)<8{ao=a7
goto aH
}
if a7!=8{q=B
goto g
}
i= *_i32(a,uint32(U)+12)
if uint32(am-an)<uint32(i){q=B
goto g
}
fS= *_i32(a,uint32(U)+8)
if fS==1179211845{goto aI
}
cy=i+an+i&1
cz=cy+8
if uint32(cz)<=uint32(am){cu=cy
an=cz
goto aG
}
q=B
g:m.G0=U+16
if q!=0{goto aJ
}
cA=0
Fn2213(m,cA,l0,2,8947073,cA)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
c=e
goto b
az:r= *_i64(a,uint32(l)+8)
cE=56
cF=65280
cG=40
cH=16711680
cI=24
cJ=4278190080
cK=8
af=16
X=r<<(uint(cE)%64)|r&cF<<(uint(cG)%64)|(r&cH<<(uint(cI)%64)|r&cJ<<(uint(cK)%64))|(int64(uint64(r)>>(uint(cK)%64))&cJ|int64(uint64(r)>>(uint(cI)%64))&cH|(int64(uint64(r)>>(uint(cG)%64))&cF|int64(uint64(r)>>(uint(cE)%64))))
goto aA
aB:Y=X-cL
if uint64(Y)<36{j=k
goto f
}
ge=int64(*_u32(a,uint32(l0)+16))
if uint64(ge)<uint64(Y){j=k
goto f
}
ag=16-af
bX=base.I32_wrap_i64(Y)
h=Fn11462(m,bX)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if bb==1{goto u
}
if ag==0{goto u
}
base.MemoryCopy(m,h,af+l,ag)
u: *_i64(a,uint32(G)+8)=0
cM=Y-base.I64_extend_i32_u(ag)
bY=base.I32_wrap_i64(cM)
e7= *_i32(a,uint32(l0))
P=0
aK:bZ=Fn11211(m,e7,P+(ag+h),bY-P)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
switch bZ+1{case 0:goto aL
case 1:b0=P
goto aM
default:}
aT=P+bZ
if uint32(aT)<uint32(bY){P=aT
goto aK
}
b0=aT
aM:cN=base.I64_extend_i32_s(b0)
aN:H=0
if cM!=cN{z=h
A=H
goto h
}
b1=G+8
b2=h+4
aU=h+bX
Q=aU-16
if uint32(Q)<=uint32(b2){goto c
}
b3=aU-20
d=b2
R= -1
aO:gf=int64(*_u8(a,uint32(d)+3))
gg=int64(*_u8(a,uint32(d)+1))
gh=int64(*_u8(a,uint32(d)))
gi=int64(*_u8(a,uint32(d)+2))
cO=gf|(gg<<16|gh<<24|gi<<8)
if cO==1{goto aP
}
I=8
ar=cO
aQ:if uint64(ar)<uint64(base.I64_extend_i32_u(I)){goto c
}
ah=aU-d
aV= *_i32(a,uint32(d)+4)
b4=8
b5=int32(uint32((aV^base.I32_rotr(aV,int32(16)))&-16711936)>>(uint(b4)%32))^base.I32_rotr(aV,b4)
if b5!=1768517222{goto aR
}
aX=I|4
if uint32(ah)<uint32(aX){goto c
}
o=d+aX
ai=ah-aX
fb=int32(*_u8(a,uint32(I+d)))
if uint32(fb)<=1{goto aS
}
if uint32(ai)<4{goto c
}
fd=int32(*_u8(a,uint32(o)+1))
fe=int32(*_u8(a,uint32(o)))
ff=int32(*_u8(a,uint32(o)+2))
b8=4
b9=o+3
ca=ai-b8
cb=fd<<16|fe<<24|ff<<8
aY=o+b8
aT:fg=int32(*_u8(a,uint32(b9)))
cc=cb|fg
if cc<=0{goto m
}
if uint32(b3)<=uint32(aY){goto m
}
p=aY
aZ=1
aj=ca
aU:gj=int64(*_u8(a,uint32(p)+3))
gk=int64(*_u8(a,uint32(p)+1))
gl=int64(*_u8(a,uint32(p)))
gm=int64(*_u8(a,uint32(p)+2))
cW=gj|(gk<<16|gl<<24|gm<<8)
if cW==1{goto aV
}
ak=8
as=cW
aW:if uint64(as)<uint64(base.I64_extend_i32_u(ak)){goto c
}
if uint32(aj)<uint32(ak+12){goto c
}
a0=p+ak
fh= *_i32(a,uint32(a0)+8)
if fh==1718188101{goto aX
}
if uint64(base.I64_extend_i32_u(aj))<uint64(as){goto c
}
if cc<=aZ{goto m
}
cd=base.I32_wrap_i64(as)
ce=p+cd
if uint32(ce)<uint32(b3){p=ce
aZ=aZ+1
aj=aj-cd
goto aU
}
m:if R<0{goto c
}
a1=R
v:if uint64(base.I64_extend_i32_s(Q-d))<=uint64(ar){goto c
}
cf=d+base.I32_wrap_i64(ar)
if uint32(cf)<uint32(Q){d=cf
R=a1
goto aO
}
c:al= *_i32(a,uint32(G)+12)
if uint32(al)<2{z=h
A=H
goto h
}
cm= *_i32(a,uint32(l0)+16)
if uint32(cm)<=uint32(al){z=h
A=H
goto h
}
a6= *_i32(a,uint32(G)+8)
if uint32(cm-al)<uint32(a6){z=h
A=H
goto h
}
fq= *_i32(a,uint32(l0))
fr=Fn11225(m,fq,base.I64_extend_i32_u(a6+2),0)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
if fr<0{z=h
A=H
goto h
}
T=al-2
c4=base.I64_extend_i32_u(T)
if uint64(Y)<uint64(c4){goto aY
}
y=h
aZ:fw= *_i32(a,uint32(l0))
fx=Fn2219(m,fw,y,T)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
if base.I64_extend_i32_s(fx)!=c4{z=y
A=H
goto h
}
if 9<=uint32(T){goto a0
}
a1:cn=0
Fn2213(m,cn,l0,2,8986041,cn)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
a2:z=y
A=1
h:Fn11415(m,z)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
j=A
goto f
aL:cN= -1
goto aN
w:fn=int32(*_u8(a,uint32(ch)))
ci=cg|fn
if ci<=0{goto c
}
if uint32(Q)<=uint32(a2){goto c
}
J=a2
a3=1
a3:fo=int32(*_u8(a,uint32(J+1)))
fp=int32(*_u8(a,uint32(J)))
if R==fo|fp<<8{goto a4
}
if ci<=a3{goto c
}
cl=J+16
if uint32(cl)<uint32(Q){J=cl
a3=a3+1
goto a3
}
goto c
a5:if uint32(b6)<4{goto c
}
fk=int32(*_u8(a,uint32(n)+1))
fl=int32(*_u8(a,uint32(n)))
fm=int32(*_u8(a,uint32(n)+2))
cg=fk<<16|fl<<24|fm<<8
ch=n+3
a2=n+4
goto w
aP:s= *_i64(a,uint32(d)+8)
cP=56
cQ=65280
cR=40
cS=16711680
cT=24
cU=4278190080
cV=8
I=16
ar=s<<(uint(cP)%64)|s&cQ<<(uint(cR)%64)|(s&cS<<(uint(cT)%64)|s&cU<<(uint(cV)%64))|(int64(uint64(s)>>(uint(cV)%64))&cU|int64(uint64(s)>>(uint(cT)%64))&cS|(int64(uint64(s)>>(uint(cR)%64))&cQ|int64(uint64(s)>>(uint(cP)%64))))
goto aQ
aR:if b5!=1768714083{a1=R
goto v
}
aW=I|6
if uint32(ah)<uint32(aW){goto c
}
n=aW+d
b6=ah-aW
e9=int32(*_u8(a,uint32(I+d)))
if 1<uint32(e9){goto a5
}
if uint32(b6)<2{goto c
}
fa=int32(*_u8(a,uint32(n)))
cg=fa<<8
ch=n+1
a2=n+2
goto w
aS:if uint32(ai)<2{goto c
}
b7=2
fc=int32(*_u8(a,uint32(o)))
b9=o+1
ca=ai-b7
cb=fc<<8
aY=o+b7
goto aT
aV:t= *_i64(a,uint32(p)+8)
cX=56
cY=65280
cZ=40
c0=16711680
c1=24
c2=4278190080
c3=8
ak=16
as=t<<(uint(cX)%64)|t&cY<<(uint(cZ)%64)|(t&c0<<(uint(c1)%64)|t&c2<<(uint(c3)%64))|(int64(uint64(t)>>(uint(c3)%64))&c2|int64(uint64(t)>>(uint(c1)%64))&c0|(int64(uint64(t)>>(uint(cZ)%64))&cY|int64(uint64(t)>>(uint(cX)%64))))
goto aW
aX:fi=int32(*_u8(a,uint32(a0)+5))
fj=int32(*_u8(a,uint32(a0)+4))
a1=fi|fj<<8
goto v
a4:S=8
a4= *_i32(a,uint32(J+S))
cj=16
ck= -16711936
*_i32(a,uint32(b1))=int32(uint32((a4^base.I32_rotr(a4,cj))&ck)>>(uint(S)%32))^base.I32_rotr(a4,S)
a5= *_i32(a,uint32(J+12))
*_i32(a,uint32(b1)+4)=int32(uint32((a5^base.I32_rotr(a5,cj))&ck)>>(uint(S)%32))^base.I32_rotr(a5,S)
goto c
aY:Fn11415(m,h)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
fu=Fn11462(m,T)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
y=fu
goto aZ
a6:co=8
Fn2220(m,l0,y+co,T-co,a6+10)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
goto a2
a0:fz=int32(*_u16(a,uint32(y+6)))
fA= *_i32(a,uint32(y)+2)
if fz|(fA^1718188101)==0{goto a6
}
goto a1
aC: *_i32(a,uint32(l0)+20)=20
c=1
goto b
j:cB=0
Fn2213(m,cB,l0,2,9031874,cB)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
c=e
goto b
aE:am=cs
goto aF
aI:if uint32(i)<8{q=B
goto g
}
V=Fn11462(m,i)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
fU= *_i32(a,uint32(l0))
W=0
a7:a8=Fn11211(m,fU,W+V,i-W)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
switch a8+1{case 0:goto a8
case 1:ap=W
goto x
default:}
a9=W+a8
if uint32(a9)<uint32(i){W=a9
goto a7
}
ap=a9
x:if ap==i{goto a9
}
ba:Fn11415(m,V)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
q=base.B2i32(ap==i)
goto g
a8:ap=a8
goto x
a9:if 14<=uint32(i){goto bb
}
aq=0
bc:Fn2220(m,l0,aq+V,i-aq,aq+an)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
goto ba
bb:fW=int32(*_u16(a,uint32(V+4)))
fX= *_i32(a,uint32(V))
if fW|(fX^1718188101)!=0{goto bd
}
cx=6
be:aq=cx
goto bc
bd:cx=0
goto be
aJ: *_i32(a,uint32(l0)+20)=18
c=1
goto b
ae:f3=Fn11225(m,l1,cC,0)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
goto r
goto r
}
func Fn5740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var o,bq,b,am,d,g,e,f,c,an,ao,B,br,ap,bs,bt int32
var t,O,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH int32
var bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,aq,bT,bU,bV,ar int32
var bW,bX,bY,bZ,b0,as,b1,C,at,b2,b3,P,b4,b5,b6,k int32
var b7,h,D,E,b8,au,Q,R,S,av,aw,ax,T,ay,U,b9 int32
var az,u,ca,aA,cb,cc,cd,F,ce,cf,aB,cg,aC,ch,ci,aD int32
var G,H,aE,aF,V,W,X,aG,aH,aI,Y,aJ,Z,cj,aK,v int32
var w,ck,aL,cl,cm,cn,co,I,J,aM,aN,aa,ab,ac,aO,aP int32
var aQ,ad,aR,ae,cp,aS,x,y,cq,aT,cr,cs,ct,cu,K,aU int32
var cv,aV,z,cw,aW,cx,cy,cz,cA,L,cB,cC,aX,cD,aY,cE int32
var cF,cG,aZ,a0,cH,cI,cJ,cK,cL,cM,af,N,cN,a1,p,cO int32
var a2,cP,a3,a4,a5,cQ,a6,a7,cR,ag,ah,ai,q,r,cS,A int32
var cT,cU,cV,cW,cX,cY,a8,a9,ba,cZ,c0,bb,c1,c2,bc,bd int32
var j,i,l,n,be,c3,bf,c4,c5,c6,c7,c8,c9,da,bg,db int32
var dc,dd,de,df,bh,bi,aj,bj,bk,dg,ak,dh,di,dj,dk,dl int32
var dm,s int32
var bl,al,bm,dn,bn,bo,bp,do,dp int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bs,bA,bG,bN,bX,b2,b5,cc,ch,cm,cs,cy,cE,cV,c1
o=0
bq=m.G0
b=bq-8640
m.G0=b
am=28089272
d=o
g=o
e=o
f=o
c=o
an=o
ao= -1
p:if ao!=1{goto q
}
j=d
i=g
l=e
n=f
be=an
r:if be==0{goto s
}
*(*int32)(unsafe.Add(a,_consts[7]))=j
bg= *(*int32)(unsafe.Add(a,_consts[8]))
if bg!=0{goto t
}
u:dc=0
*(*uint8)(unsafe.Add(a,_consts[9]))=uint8(dc)
*_i32(a,uint32(b)+uint32(_consts[10]))=j
*_i32(a,uint32(b)+uint32(_consts[11]))=i
*_i32(a,uint32(b)+uint32(_consts[12]))=l
*_i32(a,uint32(b)+uint32(_consts[13]))=n
*_i32(a,uint32(b)+uint32(_consts[14]))=c
dd= *_i32(a,uint32(b)+uint32(_consts[15]))
Fn11415(m,dd)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
v: *(*int32)(unsafe.Add(a,_consts[7]))=j
g:s=0
b:m.G0=b+8640
return s
a:df=int32(m.ExcTag)
dp=int64(m.ExcVals[0])
m.ExcPending=0
if df==0{goto w
}
m.ExcPending=1
x:return 0
q: *_i32(a,uint32(b)+uint32(_consts[15]))=0
bl=0
*_i64(a,uint32(b)+368)=bl
*_i64(a,uint32(b)+360)=bl
B=1
switch l3{case 0:case 1:goto y
case 2:goto z
default:s=B
goto b
}
if l7==0{goto c
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
k=Fn37997(m,l7)
a=m.M
b7=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if b7==0{goto c
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
h= *(*int32)(unsafe.Add(a,_consts[17]))
D=Fn13251(m,h,9241924,9)
a=m.M
if D==0{goto f
}
E= *_i32(a,uint32(D))
b8= *_i32(a,uint32(E)+16)
if uint32(b8)<=uint32(l5){goto f
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
au=E+20
Q=0
if l5==Q{U=Q
goto h
}
R=au
S=l4
av=l5
A:aw=int32(*_u8(a,uint32(R)))
ax=int32(*_u8(a,uint32(S)))
if aw==ax{goto B
}
U=aw-ax
h:if U!=0{goto f
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
*_i32(a,uint32(b)+uint32(_consts[18]))=E
b9= *_i32(a,uint32(E)+4)
if b9&64!=0{goto C
}
az=262
D: *_i32(a,uint32(b)+uint32(_consts[19]))=az
u=Fn11462(m,(l8+28)&-8)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(u)+16)=l8
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
aA=u+20
if l8!=0{goto E
}
F:cb=0
*_u8(a,uint32(l8+aA))=uint8(cb)
*_i32(a,uint32(D)+8)=262
*_i32(a,uint32(D))=u
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cc=Fn13293(m,h,9241904,14,b+8600)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
f: *_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
F=Fn13251(m,h,9315847,15)
a=m.M
if F!=0{goto G
}
H:aD= *(*int32)(unsafe.Add(a,_consts[20]))
if aD==0{goto c
}
if aD&2==0{goto d
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
G=Fn13251(m,h,9270328,11)
a=m.M
if G==0{goto d
}
H= *_i32(a,uint32(G))
aE= *_i32(a,uint32(H)+16)
if uint32(aE)<=uint32(k){goto d
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
aF=H+20
V=0
if k==V{Z=V
goto i
}
W=aF
X=l7
aG=k
I:aH=int32(*_u8(a,uint32(W)))
aI=int32(*_u8(a,uint32(X)))
if aH==aI{goto J
}
Z=aH-aI
i:if Z!=0{goto d
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
*_i32(a,uint32(b)+uint32(_consts[18]))=H
cj= *_i32(a,uint32(H)+4)
if cj&64!=0{goto K
}
aK=262
L: *_i32(a,uint32(b)+uint32(_consts[19]))=aK
v=aE-k
w=Fn11462(m,(v+28)&-8)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(w)+16)=v
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
aL=w+20
if v!=0{goto M
}
N:cl=0
*_u8(a,uint32(v+aL))=uint8(cl)
*_i32(a,uint32(G)+8)=262
*_i32(a,uint32(G))=w
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cm=Fn13293(m,h,9270323,16,b+8600)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
d:co=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if co&1==0{goto e
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
I=Fn13251(m,h,9285385,8)
a=m.M
if I==0{goto e
}
J= *_i32(a,uint32(I))
aM= *_i32(a,uint32(J)+16)
if uint32(aM)<=uint32(k){goto e
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
aN=J+20
aa=0
if k==aa{ae=aa
goto j
}
ab=aN
ac=l7
aO=k
O:aP=int32(*_u8(a,uint32(ab)))
aQ=int32(*_u8(a,uint32(ac)))
if aP==aQ{goto P
}
ae=aP-aQ
j:if ae!=0{goto e
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
*_i32(a,uint32(b)+uint32(_consts[18]))=J
cp= *_i32(a,uint32(J)+4)
if cp&64!=0{goto Q
}
aS=262
R: *_i32(a,uint32(b)+uint32(_consts[19]))=aS
x=aM-k
y=Fn11462(m,(x+28)&-8)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
*_i32(a,uint32(y)+16)=x
*_i64(a,uint32(y)+8)=0
*_i64(a,uint32(y))=94489280513
aT=y+20
if x!=0{goto S
}
T:cr=0
*_u8(a,uint32(x+aT))=uint8(cr)
*_i32(a,uint32(I)+8)=262
*_i32(a,uint32(I))=y
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cs=Fn13293(m,h,9285380,13,b+8600)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
e:cu=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if cu&4==0{goto k
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
K=Fn13251(m,h,9300243,11)
a=m.M
if K==0{goto k
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
aU= *_i32(a,uint32(K))
*_i32(a,uint32(b)+uint32(_consts[18]))=aU
cv= *_i32(a,uint32(aU)+4)
if cv&64!=0{goto U
}
aV=262
V: *_i32(a,uint32(b)+uint32(_consts[19]))=aV
z=Fn11462(m,(l5+28)&-8)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*_i32(a,uint32(z)+16)=l5
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
aW=z+20
if l5!=0{goto W
}
X:cx=0
*_u8(a,uint32(l5+aW))=uint8(cx)
*_i32(a,uint32(K)+8)=262
*_i32(a,uint32(K))=z
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cy=Fn13293(m,h,9299660,16,b+8600)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
k:cA=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if cA&8==0{goto c
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
L=Fn13251(m,h,9301389,15)
a=m.M
if L==0{goto c
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
*_i32(a,uint32(b)+84)=l4
*_i32(a,uint32(b)+80)=l6
cB=Fn13852(m,4096,8606257,b+80)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
aX= *_i32(a,uint32(L))
cD= *_i32(a,uint32(aX)+4)
if cD&64!=0{goto Y
}
aY=262
Z: *_i32(a,uint32(b)+uint32(_consts[19]))=aY
*_i32(a,uint32(L)+8)=262
*_i32(a,uint32(b)+uint32(_consts[18]))=aX
*_i32(a,uint32(L))=cB
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cE=Fn13293(m,h,9301363,20,b+8600)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
c: *_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cG=int32(*_u8(a,uint32(l4)))
*_i32(a,uint32(b)+68)=l4
*_i32(a,uint32(b)+64)=l6
if cG==47{goto aa
}
aZ=8609608
ab:a0=Fn13850(m,b+8596,4096,aZ,b- -64)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cI= *_i32(a,uint32(b)+uint32(_consts[15]))
Fn13761(m,b+304,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[8]))=0
*_i32(a,uint32(b)+352)=1
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cK= *_i32(a,uint32(b)+uint32(_consts[15]))
cL=Fn13291(m,am,cK,a0,b+344)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL!=0{goto ac
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cX= *_i32(a,uint32(b)+uint32(_consts[15]))
Fn11415(m,cX)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
a8=g
a9=e
ba=f
ad: *_i32(a,uint32(b)+uint32(_consts[11]))=a8
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=a9
*_i32(a,uint32(b)+uint32(_consts[13]))=ba
*_i32(a,uint32(b)+uint32(_consts[14]))=c
Fn13768(m,b+304)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
s=B
goto b
z: *_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
*_i32(a,uint32(b)+48)=l2
bE=Fn13850(m,b+360,0,8627020,b+48)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+364)=bE
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bG=Fn11073(m,0,b+360)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bI= *_i32(a,uint32(b)+360)
Fn11415(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bK= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+32)=bK
bL=Fn13850(m,b+360,0,8447398,b+32)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+364)=bL
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bN=Fn11073(m,0,b+360)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bP= *_i32(a,uint32(b)+360)
Fn11415(m,bP)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bR=Fn11074(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR== -1{goto g
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
aq=Fn5886(m,l1,1)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if aq==0{goto ae
}
C=c
at=aq
af: *_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=C
b2=Fn5888(m,l1,0,1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
al=0
l: *_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=C
bm=8192
dn=int64(*_u32(a,uint32(l1)))
bn=dn-al
if bm<=bn{goto ag
}
bo=bn
ah:P=Fn11211(m,at,b+400,base.I32_wrap_i64(bo))
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if P==0{goto l
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=C
b5=Fn10962(m,b+400,P)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
bp=al+base.I64_extend_i32_u(P)
do=int64(*_u32(a,uint32(l1)))
if bp!=do{al=bp
goto l
}
goto g
y: *_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
br=int32(*_u8(a,uint32(l4)))
*_i32(a,uint32(b)+4)=l4
*_i32(a,uint32(b))=l6
if br==47{goto ai
}
ap=8609608
aj:bs=Fn13850(m,b+8596,4096,ap,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
t=b+380
O=17
bu=Fn13414(m,8489132,O)
a=m.M
*_i32(a,uint32(t)+4)=bu
bv=Fn13414(m,8497028,O)
a=m.M
*_i32(a,uint32(t)+8)=bv
bw=Fn13414(m,8792260,14)
a=m.M
*_i32(a,uint32(t))=bw
bx=Fn13414(m,8997949,O)
a=m.M
*_i32(a,uint32(t)+16)=bx
by=Fn13414(m,8847650,16)
a=m.M
*_i32(a,uint32(t)+12)=by
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bz= *_i32(a,uint32(b)+uint32(_consts[15]))
bA=Fn13482(m,bz,b+380)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bC= *_i32(a,uint32(b)+uint32(_consts[15]))
Fn11415(m,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
s=0
goto b
ai:ap=8606257
goto aj
ae: *_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bU=Fn5904(m,l0,l1,b+284)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU==0{goto ak
}
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
as=Fn5886(m,l1,1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
C=as
at=as
goto af
ak:ar= *_i32(a,uint32(b)+284)
if ar==0{s=B
goto b
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bW= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(b)+16)=ar
bX=Fn11991(m,bW,0,8635152,b+16)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
bZ= *_i32(a,uint32(b)+284)
Fn11415(m,bZ)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
s=B
goto b
ag:bo=bm
goto ah
B:T=1
ay=av-T
if ay!=0{R=R+T
S=S+T
av=ay
goto A
}
U=Q
goto h
C:az=6
goto D
E:base.MemoryCopy(m,aA,l5+au,l8)
goto F
G: *_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
*_i32(a,uint32(b)+100)=l4
*_i32(a,uint32(b)+96)=l6
ce=Fn13852(m,4096,8606257,b+96)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aB= *_i32(a,uint32(F))
cg= *_i32(a,uint32(aB)+4)
if cg&64!=0{goto al
}
aC=262
am: *_i32(a,uint32(b)+uint32(_consts[19]))=aC
*_i32(a,uint32(F)+8)=262
*_i32(a,uint32(b)+uint32(_consts[18]))=aB
*_i32(a,uint32(F))=ce
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
ch=Fn13293(m,h,9315821,20,b+8600)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto H
al:aC=6
goto am
J:Y=1
aJ=aG-Y
if aJ!=0{W=W+Y
X=X+Y
aG=aJ
goto I
}
Z=V
goto i
K:aK=6
goto L
M:base.MemoryCopy(m,aL,k+aF,v)
goto N
P:ad=1
aR=aO-ad
if aR!=0{ab=ab+ad
ac=ac+ad
aO=aR
goto O
}
ae=aa
goto j
Q:aS=6
goto R
S:base.MemoryCopy(m,aT,k+aN,x)
goto T
U:aV=6
goto V
W:base.MemoryCopy(m,aW,l4,l5)
goto X
Y:aY=6
goto Z
aa:aZ=8606257
goto ab
an: *_i32(a,uint32(b)+uint32(_consts[11]))=A
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=q
*_i32(a,uint32(b)+uint32(_consts[13]))=r
*_i32(a,uint32(b)+uint32(_consts[14]))=c
Fn13768(m,b+304)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
bb=0
*_i32(a,uint32(b)+296)=bb
c1=28089328
c2= *(*int32)(unsafe.Add(a,_consts[7]))
*(*int32)(unsafe.Add(a,_consts[7]))=b+112
bc=b+112
bd=b+108
if bd==0{goto ao
}
*_i32(a,uint32(bc)+4)=1
*_i32(a,uint32(bc))=bd
j=c2
i=A
l=q
n=r
be=bb
goto r
ac: *_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
af=0
if l5==af{p=af
goto m
}
N=l5
ap:cN=int32(*_u8(a,uint32(N+(l4-1))))
if 47!=cN{goto aq
}
p=l4+N-1
m:if p!=0{goto ar
}
q=e
r=f
as: *_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=q
*_i32(a,uint32(b)+uint32(_consts[13]))=r
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cS= *(*int32)(unsafe.Add(a,_consts[22]))
A=m.T0[cS].(func(*base.Module,int32,int32)int32)(m,b+304,8)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if A!=0{goto an
}
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=A
*_i32(a,uint32(b)+uint32(_consts[12]))=q
*_i32(a,uint32(b)+uint32(_consts[13]))=r
*_i32(a,uint32(b)+uint32(_consts[14]))=c
cU= *_i32(a,uint32(b)+uint32(_consts[15]))
cV=Fn13311(m,am,cU,a0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
a8=A
a9=q
ba=r
goto ad
aq:a1=N-1
if a1!=0{N=a1
goto ap
}
p=af
goto m
ar:cO=1
*(*uint8)(unsafe.Add(a,_consts[9]))=uint8(cO)
if l4==p{goto at
}
cP=int32(*_u8(a,uint32(l4)))
if cP==47{goto au
}
a6=p-l4
*(*int32)(unsafe.Add(a,_consts[23]))=a6
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
a7=Fn11472(m,l4,a6)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
ag=a7
ah=f
ai=a7
n: *(*int32)(unsafe.Add(a,_consts[8]))=ai
q=ag
r=ah
goto as
at:a2=0
*(*int32)(unsafe.Add(a,_consts[23]))=a2
ag=e
ah=f
ai=a2
goto n
au:a3=l4+1
a4=p-a3
*(*int32)(unsafe.Add(a,_consts[23]))=a4
*_i32(a,uint32(b)+uint32(_consts[10]))=d
*_i32(a,uint32(b)+uint32(_consts[11]))=g
*_i32(a,uint32(b)+uint32(_consts[12]))=e
*_i32(a,uint32(b)+uint32(_consts[13]))=f
*_i32(a,uint32(b)+uint32(_consts[14]))=c
a5=Fn11472(m,a3,a4)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
ag=e
ah=a5
ai=a5
goto n
ao:base.Wasm_trap_unreachable()
for{}
s: *_i32(a,uint32(b)+uint32(_consts[11]))=i
*_i32(a,uint32(b)+uint32(_consts[10]))=j
*_i32(a,uint32(b)+uint32(_consts[12]))=l
*_i32(a,uint32(b)+uint32(_consts[13]))=n
*_i32(a,uint32(b)+uint32(_consts[14]))=c
Fn12113(m,i,b+288)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[8]))
if bf!=0{goto av
}
aw:c5=0
*(*uint8)(unsafe.Add(a,_consts[9]))=uint8(c5)
*_i32(a,uint32(b)+uint32(_consts[10]))=j
*_i32(a,uint32(b)+uint32(_consts[11]))=i
*_i32(a,uint32(b)+uint32(_consts[12]))=l
*_i32(a,uint32(b)+uint32(_consts[13]))=n
*_i32(a,uint32(b)+uint32(_consts[14]))=c
c6= *_i32(a,uint32(b)+uint32(_consts[15]))
Fn11415(m,c6)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[11]))=i
*_i32(a,uint32(b)+uint32(_consts[10]))=j
*_i32(a,uint32(b)+uint32(_consts[12]))=l
*_i32(a,uint32(b)+uint32(_consts[13]))=n
*_i32(a,uint32(b)+uint32(_consts[14]))=c
Fn13619(m,i)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[11]))=i
*_i32(a,uint32(b)+uint32(_consts[10]))=j
*_i32(a,uint32(b)+uint32(_consts[12]))=l
*_i32(a,uint32(b)+uint32(_consts[13]))=n
*_i32(a,uint32(b)+uint32(_consts[14]))=c
Fn11415(m,i)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[11]))=i
*_i32(a,uint32(b)+uint32(_consts[10]))=j
*_i32(a,uint32(b)+uint32(_consts[12]))=l
*_i32(a,uint32(b)+uint32(_consts[13]))=n
*_i32(a,uint32(b)+uint32(_consts[14]))=c
Fn13803(m,b+288)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto v
av: *_i32(a,uint32(b)+uint32(_consts[11]))=i
*_i32(a,uint32(b)+uint32(_consts[10]))=j
*_i32(a,uint32(b)+uint32(_consts[12]))=l
*_i32(a,uint32(b)+uint32(_consts[13]))=n
*_i32(a,uint32(b)+uint32(_consts[14]))=c
Fn11415(m,bf)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[8]))=0
goto aw
t: *_i32(a,uint32(b)+uint32(_consts[11]))=i
*_i32(a,uint32(b)+uint32(_consts[10]))=j
*_i32(a,uint32(b)+uint32(_consts[12]))=l
*_i32(a,uint32(b)+uint32(_consts[13]))=n
*_i32(a,uint32(b)+uint32(_consts[14]))=c
Fn11415(m,bg)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[8]))=0
goto u
w:bh=int32(dp)
m.G0=b
bi= *_i32(a,uint32(bh+4))
aj= *_i32(a,uint32(bh))
bj=b+108
bk= *_i32(a,uint32(aj)+4)
if bk==0{goto o
}
if bj==0{goto o
}
dg= *_i32(a,uint32(aj))
if dg==bj{goto ax
}
ak=0
ay:if ak!=0{goto az
}
Fn14365(m,aj,bi)
a=m.M
dm=m.ExcPending
if dm!=0{goto x
}
base.Wasm_trap_unreachable()
for{}
o:base.Wasm_trap_unreachable()
for{}
ax:ak=bk
goto ay
az:dh= *_i32(a,uint32(b)+uint32(_consts[14]))
di= *_i32(a,uint32(b)+uint32(_consts[13]))
dj= *_i32(a,uint32(b)+uint32(_consts[12]))
dk= *_i32(a,uint32(b)+uint32(_consts[11]))
dl= *_i32(a,uint32(b)+uint32(_consts[10]))
d=dl
g=dk
e=dj
f=di
c=dh
an=bi
ao=ak
goto p
}
func Fn8763(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,gc,gd,ge,s,bI,gf,bJ,c9,da,db,gg,gh,X,dc,dd int32
var de,df,gi,bK,bL,bM,bN,gj,Y,P,gk,gl,dg,gm,gn,gp int32
var Q,gq,gr,gs,gt,gu,gv,dh,di,gw,gx,dj,n,gy,dk,bO int32
var gz,dl,bP,dm,aV,aW,dn,gA,gB,do,bQ,dp,bR,aX,gC,dq int32
var dr,ds,dt,t,e,g,u,i,v,w,x,gD,gE,f,gF,bS int32
var gG,gH,gI,gJ,gK,bT,bU,du,gL,gM,gN,bV,dv,dw,dx,E int32
var bW,gO,gP,gQ,Z,gR,gS,dy,h,dz,aY,dA,aa,dB,bX,bY int32
var gT,gU,dC,dD,gV,ar,gW,y,aZ,dE,c,gX,as,dF,gY,R int32
var gZ,g0,dG,bZ,dH,b0,g1,dI,g2,b1,at,g3,b2,b3,b4,dJ int32
var dK,dL,b5,dM,b6,dN,b7,g4,F,dO,I,b8,J,dP,dQ,dR int32
var ab,b9,a0,g5,ac,dS,g6,g7,dT,g8,dU,ca,cb,cc,cd,dV int32
var g9,ce,dW,cf,S,au,ha,hb,dX,dY,hc,hd,dZ,ad,cg,he int32
var d0,d1,d2,d3,ae,d4,ch,ci,cj,d5,d6,d7,ck,d8,cl,d9 int32
var K,o,ea,av,eb,L,a1,a2,cm,cn,co,a3,hf,cp,N,ec int32
var a4,ed,hg,ee,ef,hh,eg,eh,ei,aw,a5,ej,cq,ek,cr,el int32
var cs,em,a6,a7,hi,en,ct,cu,a8,eo,cv,a9,ep,eq,ba,er int32
var es,et,cw,cx,af,bb,eu,ev,ax,ew,ay,ex,az,ey,bc,ez int32
var eA,bd,hj,aA,aB,aC,aD,aE,aF,aG,be,aH,aI,eB,eC,cy int32
var cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,hk,bf,ag,ah,bg,aJ int32
var ai,bh,aj,ak,bi,eD,bj,bk,aK,bl,bm,eE,cJ,al,cK,cL int32
var eF,hl,eG,hm,hn,ho,eH,hp,eI,hq,eJ,eK,cM,cN,eL,eM int32
var j,aL,p,b,bn,eN,hr,hs,eO,ht,cO,hu,hv,hw,eP,z int32
var hx,aM,am,eQ,eR,bo,cP,bp,eS,aN,eT,aO,eU,aP,eV,aQ int32
var cQ,eW,eX,eY,bq,cR,eZ,br,e0,e1,e2,e3,T,hy,hz,A int32
var e4,d,e5,cS,e6,cT,hA,hB,e7,hC,hD,hE,hF,hG,B,G int32
var cU,e8,e9,cV,fa,hH,hI,hJ,fb,k,hK,hL,hM,hN,hO,hP int32
var hQ,fc,hR,bs,hS,hT,fd,l,hU,hV,hW,hX,hY,hZ,h0,fe int32
var h1,aR,h2,h3,ff,h4,h5,h6,h7,cW,h8,cX,fg,h9,fh,bt int32
var ia,ib,fi,ic,id,ie,fj,ig,q,ih,bu,aS,ii,fk,cY,ij int32
var ik,il,fl,an,im,in,U,io,ip,fm,iq,V,fn,bv,ir,bw int32
var bx,is,fo,it,fp,fq,iu,iv,aT,by,fr,iw,bz,ix,fs,iy int32
var iz,iA,iB,r,iC,iD,aU,iE,iF,iG,iH,iI,iJ,ft,fu,bA int32
var iK,fv,iL,iM,fw,cZ,bB,fx,iN,ao,ap,fy,iO,c0,fz,fA int32
var iP,fB,iQ,fC,fD,fE,bC,fF,bD,fG,fH,fI,fJ,fK,fL,C int32
var D,fM,fN,fO,fP,fQ,fR,fS,fT,iR,iS,fU,iT,iU,iV,iW int32
var fV,fW,iX,O,fX,fY,c1,iY,fZ,c2,f0,bE,bF,f1,iZ,i0 int32
var f2,c3,f3,c4,bG,aq,c5,i1,c6,f4,i2,f5,bH,i3,i4,f6 int32
var i5,i6,i7,f7,i8,f8,f9,W int32
var ga,i9,ja,c7,jb,jc,jd,je,jf,jg,jh,ji,jj,jk,jl,jm int64
var jn,jo,jp,jq,jr,js,gb,jt,ju,c8,jv int64
_,_,_,_,_,_,_=hN,hX,h6,id,i6,i9,jt
H=0
gc=m.G0
gd=m.G4
if gc-gd<65536{goto ac
}
ge=m.G0
s=ge-48
m.G0=s
bI= *_i32(a,uint32(l0)+28)
if 3<=uint32(bI){goto ad
}
if bI==0{Y=H
P=H
goto f
}
bJ=l0+48
c9=int32(*_u8(a,uint32(l0)+56))
if c9!=6{goto ae
}
gh= *_i32(a,uint32(bJ))
X=gh
r:if bI!=2{Y=X
P=H
goto f
}
dc=int32(*_u8(a,uint32(l0)+72))
if dc==3{goto af
}
dd=2
if dc==dd{Y=X
P=H
goto f
}
de=l0- -64
df=Fn11523(m,de,2)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
if df!=2{goto ag
}
bK=de
bL=dd
bM=2
bN=9
s:Fn11503(m,bN,bM,0,bL,bK)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
W=s
c:m.G0=W+48
return
ac:base.Wasm_trap_unreachable()
for{}
f:gk=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if gk!=0{goto ah
}
gp= *(*int32)(unsafe.Add(a,_consts[25]))
if gp==0{goto ai
}
Q=28005680
t:if Y!=0{goto aj
}
gq=int32(*(*uint8)(unsafe.Add(a,_consts[16])))
if gq!=7{goto ak
}
al:gv= *(*int32)(unsafe.Add(a,_consts[17]))
dh=Fn13251(m,gv,9190074,15)
a=m.M
if dh!=0{goto am
}
an:di=0
Fn10898(m,di,2,8937205,di)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
W=s
goto c
ag:Y=X
P=base.B2i32(df!=0)
goto f
ad:Fn11502(m,0,2)
a=m.M
gf=m.ExcPending
if gf==0{bK=H
bL=H
bM=H
bN=1
goto s
}
a:return
ae:da=1
if c9==da{X=H
goto r
}
db=Fn11520(m,bJ,1)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if db!=0{X=db
goto r
}
bK=bJ
bL=5
bM=da
bN=9
goto s
af:Y=X
P=1
goto f
u:hr=int32(*_u8(a,uint32(aL)+4))
if hr&64!=0{goto v
}
hs= *_i32(a,uint32(aL))
eO=hs-1
*_i32(a,uint32(aL))=eO
if eO!=0{goto v
}
Fn11415(m,aL)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
v:cO=2
hu= *_i32(a,uint32(p)+12)
hv= *_i32(a,uint32(p)+8)
hw= *_i32(a,uint32(p)+4)
if hw!=0{goto ao
}
eP=cO
ap:z=Fn13257(m,hu-hv+eP)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
aM= *_i32(a,uint32(p))
am= *_i32(a,uint32(aM)+16)
if am!=0{goto aq
}
e3=32
ar:T=Fn11462(m,e3)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
hz=24190
*_u16(a,uint32(T)+20)=uint16(hz)
*_i64(a,uint32(T))=94489280513
*_i64(a,uint32(T)+8)=0
A=T+20
e4= *_i32(a,uint32(aM)+16)
if e4!=0{goto as
}
cV=cO
at:fa=cV+2
hH=0
*_u8(a,uint32(A+fa))=uint8(hH)
hI=32292
*_u16(a,uint32(cV+A))=uint16(hI)
*_i32(a,uint32(T)+16)=fa
*_i32(a,uint32(b)+16)=T
hJ= *_i32(a,uint32(T)+4)
if hJ&64!=0{goto au
}
fb=262
av: *_i32(a,uint32(b)+24)=fb
k=Fn11438(m)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
*_i32(a,uint32(k)+16)=18
*_i64(a,uint32(k))=94489280513
hL=0
*_u8(a,uint32(k)+38)=uint8(hL)
*_i64(a,uint32(k)+8)= -4609970457933061437
jc= *(*int64)(unsafe.Add(a,_consts[26]))
*_i64(a,uint32(k)+20)=jc
jd= *(*int64)(unsafe.Add(a,_consts[27]))
*_i64(a,uint32(k)+28)=jd
hM=int32(*(*uint16)(unsafe.Add(a,_consts[28])))
*_u16(a,uint32(k)+36)=uint16(hM)
hN=Fn13285(m,z,k,b+16)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
hP=int32(*_u8(a,uint32(k)+4))
if hP&64!=0{goto w
}
hQ= *_i32(a,uint32(k))
fc=hQ-1
*_i32(a,uint32(k))=fc
if fc!=0{goto w
}
Fn11415(m,k)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
w:bs= *_i32(a,uint32(p))
*_i32(a,uint32(b)+16)=bs
hS=int32(*_u8(a,uint32(bs)+4))
if hS&64!=0{goto aw
}
hT= *_i32(a,uint32(bs))
*_i32(a,uint32(bs))=hT+1
fd=262
ax: *_i32(a,uint32(b)+24)=fd
l=Fn11439(m)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
*_i32(a,uint32(l)+16)=20
*_i64(a,uint32(l))=94489280513
hV=0
*_u8(a,uint32(l)+40)=uint8(hV)
*_i64(a,uint32(l)+8)= -2743440642829403642
je= *(*int64)(unsafe.Add(a,_consts[29]))
*_i64(a,uint32(l)+20)=je
jf= *(*int64)(unsafe.Add(a,_consts[30]))
*_i64(a,uint32(l)+28)=jf
hW= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(l)+36)=hW
hX=Fn13285(m,z,l,b+16)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
hZ=int32(*_u8(a,uint32(l)+4))
if hZ&64!=0{goto x
}
h0= *_i32(a,uint32(l))
fe=h0-1
*_i32(a,uint32(l))=fe
if fe!=0{goto x
}
Fn11415(m,l)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
x:aR= *_i32(a,uint32(p)+4)
if aR!=0{goto ay
}
az:cW= *_i32(a,uint32(p)+8)
h8= *_i32(a,uint32(p)+12)
if uint32(cW)<uint32(h8){goto aA
}
aB:if eN!=0{goto aC
}
q= *(*int32)(unsafe.Add(a,_consts[32]))
ih=m.G0
bu=ih-16
m.G0=bu
aS= *_i32(a,uint32(q)+16)
if aS&268435539!=0{goto aD
}
if aS&4096!=0{goto y
}
ik=Fn11543(m,q)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
if ik==0{goto y
}
*_i32(a,uint32(j))=0
*_i32(a,uint32(j)+8)=1
d:m.G0=bu+16
fU= *_i32(a,uint32(j))
iT= *_i32(a,uint32(fU)+20)
iU= *_i32(a,uint32(iT)+56)
iV=m.T0[iU].(func(*base.Module,int32)int32)(m,fU)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
fV=iV
aE:fW= *_i32(a,uint32(p)+4)
if fW==0{W=b
goto c
}
iX= *_i32(a,uint32(b)+12)
O=fW
fX=iX
aF:fY= *_i32(a,uint32(bn))
gb= *_i64(a,uint32(O)+8)
if gb==0{goto aG
}
c8=gb
aH:c1= *_i32(a,uint32(fY)+16)
iY= *_i32(a,uint32(fY)+12)
fZ= *_i32(a,uint32(c1+(iY|base.I32_wrap_i64(c8))<<2))
if fZ== -1{goto aI
}
c2=fZ+c1
f0= *_i32(a,uint32(c2)+24)
if f0==O{c4=c2
goto z
}
bE=c2
bF=f0
aJ:jv= *_i64(a,uint32(bE)+16)
if jv!=c8{goto j
}
if bF==0{goto j
}
f1= *_i32(a,uint32(bF)+16)
iZ= *_i32(a,uint32(O)+16)
if f1!=iZ{goto j
}
i0=Fn37983(m,bF+20,O+20,f1)
a=m.M
if i0==0{c4=bE
goto z
}
j:f2= *_i32(a,uint32(bE)+12)
if f2== -1{goto aK
}
c3=f2+c1
f3= *_i32(a,uint32(c3)+24)
if f3!=O{bE=c3
bF=f3
goto aJ
}
c4=c3
z:bG=c4
A:if bG!=0{goto aL
}
f9=fX
aM: *_i32(a,uint32(b)+12)=f9
W=b
goto c
B: *_i32(a,uint32(cN)+12)=cM
j=eJ
aL=eK
p=cM
b=cN
bn=eL
eN=eM
goto u
ai:eI=0
Fn10898(m,eI,2,8508800,eI)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
W=s
goto c
ah:gl= *(*int32)(unsafe.Add(a,_consts[33]))
if gl!=0{goto aN
}
dg=28001568
gm=Fn8759(m,28001584,dg,0)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
if gm!= -1{Q=dg
goto t
}
*_i32(a,uint32(l1)+8)=2
W=s
goto c
aN:Q=28001568
goto t
aj:dj=Y
aO:n=Fn13712(m,dj,0)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
dk= *_i32(a,uint32(Q))
ga= *_i64(a,uint32(n)+8)
if ga==0{goto aP
}
c7=ga
aQ:bO= *_i32(a,uint32(dk)+16)
gz= *_i32(a,uint32(dk)+12)
dl= *_i32(a,uint32(bO+(gz|base.I32_wrap_i64(c7))<<2))
if dl== -1{goto aR
}
bP=dl+bO
dm= *_i32(a,uint32(bP)+24)
if dm==n{bR=bP
goto C
}
aV=bP
aW=dm
aS:jb= *_i64(a,uint32(aV)+16)
if jb!=c7{goto k
}
if aW==0{goto k
}
dn= *_i32(a,uint32(aW)+16)
gA= *_i32(a,uint32(n)+16)
if dn!=gA{goto k
}
gB=Fn37983(m,aW+20,n+20,dn)
a=m.M
if gB==0{bR=aV
goto C
}
k:do= *_i32(a,uint32(aV)+12)
if do== -1{goto aT
}
bQ=do+bO
dp= *_i32(a,uint32(bQ)+24)
if dp!=n{aV=bQ
aW=dp
goto aS
}
bR=bQ
C:aX=bR
D:if aX!=0{goto aU
}
dq=0
*_i32(a,uint32(s)+12)=dq
*_i32(a,uint32(s)+32)=dq
dr= *_i32(a,uint32(Q))
ds= *_i32(a,uint32(dr)+20)
if ds!=0{goto aV
}
cJ=l1
al=n
cK=s
cL=Q
eF=P
aW:hl= *_i32(a,uint32(cL))
eG=Fn13251(m,hl,8575721,35)
a=m.M
if eG!=0{goto aX
}
hn=int32(*_u8(a,uint32(al)+4))
if hn&64!=0{goto E
}
ho= *_i32(a,uint32(al))
eH=ho-1
*_i32(a,uint32(al))=eH
if eH!=0{goto E
}
Fn11415(m,al)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
E: *_i32(a,uint32(cJ)+8)=2
W=cK
goto c
am:gx= *_i32(a,uint32(dh))
dj=gx
goto aO
ak:gr= *(*int32)(unsafe.Add(a,_consts[34]))
gs= *_i32(a,uint32(gr)+292)
gt=Fn11840(m,gs)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if gt==0{goto an
}
goto al
aP:i9=Fn13772(m,n)
a=m.M
ja= *_i64(a,uint32(n)+8)
c7=ja
goto aQ
aR:aX=0
goto D
aT:aX=0
goto D
aU:gC= *_i32(a,uint32(aX))
eJ=l1
eK=n
cM=gC
cN=s
eL=Q
eM=P
goto B
aV:dt= *_i32(a,uint32(dr)+16)
t=l1
e=n
g=dt
u=dt+ds<<5
i=s
v=n+20
w=Q
x=P
F:gD=int32(*_u8(a,uint32(g)+8))
if gD==0{goto l
}
gE= *_i32(a,uint32(e)+16)
f= *_i32(a,uint32(g))
gF=int32(*_u8(a,uint32(f)+26))
bS=int32(*_u8(a,uint32(f)+31))
gG=int32(*_u8(a,uint32(f)+27))
gH=int32(*_u8(a,uint32(f)+28))
gI=int32(*_u8(a,uint32(f)+29))
gJ=int32(*_u8(a,uint32(f)+30))
if uint32(gE)<uint32(gF+bS+gG+gH+gI+gJ){goto l
}
if bS==0{goto aY
}
gK= *_i32(a,uint32(f))
bT=gK+20
bU=v
du=bS
aZ:gL=int32(*_i8(a,uint32(bU)))
gM=int32(*_u8(a,uint32(bT)))
gN=int32(*_u8(a,uint32(gM)+uint32(_consts[35])))
if gL!=gN{goto l
}
bV=1
dv=du-bV
if dv!=0{bT=bT+bV
bU=bU+bV
du=dv
goto aZ
}
aY:dx=i+32
E=m.G0
bW=i+12
gO= *_i32(a,uint32(bW))
gP= *_i32(a,uint32(f))
gQ= *_i32(a,uint32(gP)+16)
Z=(gQ+28)& -8
if 32769<=uint32(Z){goto a0
}
dy=E-(Z+15)&-16
m.G0=dy
h=dy
a1: *_i64(a,uint32(h))=94489280513
*_i64(a,uint32(h)+8)=0
dz= *_i32(a,uint32(f))
aY= *_i32(a,uint32(dz)+16)
*_i32(a,uint32(h)+16)=aY
dA=20
aa=h+dA
dB=dz+dA
if aY!=0{goto a2
}
a3:gV=0
*_u8(a,uint32(aa+aY))=uint8(gV)
ar=e+20
gW=int32(*_u8(a,uint32(f)+31))
y=ar+gW
aZ=0
a4:dE=aZ+(f+26)
c=int32(*_u8(a,uint32(dE)))
if c!=0{goto a5
}
d2=y
a6:d3=aZ+1
if d3!=5{y=d2
aZ=d3
goto a4
}
if e!=h{goto a7
}
a8: *_i32(a,uint32(bW))=f
d9=1
if 32768<uint32(Z){cy=d9
cz=t
cA=e
cB=g
cC=u
cD=i
cE=v
cF=w
cG=h
cH=x
cI=E
goto m
}
bf=d9
ag=t
ah=e
bg=g
aJ=u
ai=i
bh=v
aj=w
ak=x
bi=E
n:m.G0=bi
if bf!=0{bj=ag
bk=ah
aK=ai
bl=aj
bm=ak
goto G
}
eD=bg+32
if eD!=aJ{t=ag
e=ah
g=eD
u=aJ
i=ai
v=bh
w=aj
x=ak
goto F
}
bj=ag
bk=ah
aK=ai
bl=aj
bm=ak
G:eE= *_i32(a,uint32(aK)+12)
if eE!=0{j=bj
aL=bk
p=eE
b=aK
bn=bl
eN=bm
goto u
}
cJ=bj
al=bk
cK=aK
cL=bl
eF=bm
goto aW
l:dw=g+32
if dw!=u{g=dw
goto F
}
bj=t
bk=e
aK=i
bl=w
bm=x
goto G
a0:gR=Fn11462(m,Z)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
h=gR
goto a1
a2:bX=dB
bY=aa
a9:gT=int32(*_u8(a,uint32(bX)))
gU=int32(*_u8(a,uint32(gT)+uint32(_consts[35])))
*_u8(a,uint32(bY))=uint8(gU)
dC=1
dD=bX+dC
if uint32(dD)<uint32(dB+aY){bX=dD
bY=bY+dC
goto a9
}
goto a3
m:Fn11415(m,cG)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
bf=cy
ag=cz
ah=cA
bg=cB
aJ=cC
ai=cD
bh=cE
aj=cF
ak=cH
bi=cI
goto n
g:eC=0
if uint32(Z)<=32768{bf=eC
ag=t
ah=e
bg=g
aJ=u
ai=i
bh=v
aj=w
ak=x
bi=E
goto n
}
cy=eC
cz=t
cA=e
cB=g
cC=u
cD=i
cE=v
cF=w
cG=h
cH=x
cI=E
goto m
a5:gX= *_i32(a,uint32(e)+16)
as=ar+gX
dF=1
gY=int32(*_u16(a,uint32(f+16+aZ<<(uint(dF)%32))))
R=aa+gY
if c==dF{goto ba
}
dG=as-y
if uint32(dG)<uint32(c){goto g
}
if base.B2i32(1023<uint32(dG))&base.B2i32(9<=uint32(c))==0{goto bb
}
b7=0
g4=m.G0
F=g4-1024
m.G0=F
dO=c-1
if uint32(as-y)<=uint32(dO){goto bc
}
I=c+1
b8= -1024
bd:J=F+b8
*_i32(a,uint32(J+1052))=I
*_i32(a,uint32(J+1048))=I
*_i32(a,uint32(J+1044))=I
*_i32(a,uint32(J+1040))=I
*_i32(a,uint32(J+1036))=I
*_i32(a,uint32(J+1032))=I
*_i32(a,uint32(J+1028))=I
*_i32(a,uint32(J+1024))=I
dP=b8+32
if dP!=0{b8=dP
goto bd
}
dQ=3
dR=c&dQ
if uint32(dQ)<=uint32(dO){goto be
}
cb=b7
bf:cc=c-cb
cd=R+cb
dV=dR
bg:g9=int32(*_u8(a,uint32(cd)))
*_i32(a,uint32(F+g9<<2))=cc
ce=1
dW=dV-ce
if dW!=0{cc=cc-ce
cd=cd+ce
dV=dW
goto bg
}
bh:cf=as-c
if uint32(cf)<uint32(y){goto bi
}
S=y
bj:au=0
bk:ha=int32(*_u8(a,uint32(R+au)))
hb=int32(*_u8(a,uint32(S+au)))
if ha!=hb{goto bl
}
dX=au+1
if c!=dX{au=dX
goto bk
}
ad=S
h:m.G0=F+1024
cg=ad
bm:if cg==0{goto g
}
he=int32(*_u8(a,uint32(dE)))
d0=cg
d1=he
bn:d2=d0+d1
goto a6
ba:gZ=int32(*_i8(a,uint32(R)))
g0=Fn37982(m,y,gZ,as-y)
a=m.M
cg=g0
goto bm
bb:bZ=as-c
if uint32(bZ)<uint32(y){goto g
}
dH=c-2
b0=1
g1=int32(*_i8(a,uint32(R)))
dI=c-b0
g2=int32(*_u8(a,uint32(R+dI)))
b1=y
bo:at=Fn37982(m,b1,g1,bZ+b0-b1)
a=m.M
if at==0{goto g
}
g3=int32(*_u8(a,uint32(at+dI)))
if g3==g2{goto bp
}
bq:dN=at+1
if uint32(dN)<=uint32(bZ){b1=dN
goto bo
}
goto g
bp:b2=0
if dH==b2{b6=b2
goto H
}
b3=R+b0
b4=at+1
dJ=dH
br:dK=int32(*_u8(a,uint32(b3)))
dL=int32(*_u8(a,uint32(b4)))
if dK==dL{goto bs
}
b6=dK-dL
H:if b6==0{d0=at
d1=c
goto bn
}
goto bq
bs:b5=1
dM=dJ-b5
if dM!=0{b3=b3+b5
b4=b4+b5
dJ=dM
goto br
}
b6=b2
goto H
bc:ad=b7
goto h
be:ab=c
b9=b7
bt:a0=R+b9
g5=int32(*_u8(a,uint32(a0)))
ac=2
*_i32(a,uint32(F+g5<<(uint(ac)%32)))=ab
dS=1
g6=int32(*_u8(a,uint32(a0+dS)))
*_i32(a,uint32(F+g6<<(uint(ac)%32)))=ab-dS
g7=int32(*_u8(a,uint32(a0+ac)))
*_i32(a,uint32(F+g7<<(uint(ac)%32)))=ab-ac
dT=3
g8=int32(*_u8(a,uint32(a0+dT)))
*_i32(a,uint32(F+g8<<(uint(ac)%32)))=ab-dT
dU=4
ca=b9+dU
if c&-4!=ca{ab=ab-dU
b9=ca
goto bt
}
if dR==0{goto bh
}
cb=ca
goto bf
bi:ad=0
goto h
bu:ad=dY
goto h
bl:if c==au{goto bv
}
dY=0
if S==cf{ad=dY
goto h
}
hc=int32(*_u8(a,uint32(S+c)))
hd= *_i32(a,uint32(F+hc<<2))
dZ=S+hd
if uint32(dZ)<=uint32(cf){S=dZ
goto bj
}
goto bu
bv:ad=S
goto h
I:K=d4+aa
o=int32(*_u8(a,uint32(f)+31))
ea=aa+o
if uint32(o)<uint32(ae){goto bw
}
a6=ea
bx:if uint32(K)<=uint32(a6){ct=a6
goto J
}
a7=a6
by:hi=int32(*_u8(a,uint32(a7)))
if hi!=42{ct=a7
goto J
}
en=a7+1
if en!=K{a7=en
goto by
}
ct=K
J:if ct!=K{aA=t
aB=e
aC=g
aD=u
aE=i
aF=v
aG=w
be=h
aH=x
aI=E
goto o
}
K:cu= *_i32(a,uint32(f))
a8= *_i32(a,uint32(cu)+16)
if uint32(a8)<=uint32(o){goto bz
}
eo=(a8-o)&3
if eo==0{goto bA
}
cv=o
a9=o
ep=eo
bB:eq=int32(*_u8(a,uint32(cv+(cu+20))))
if eq==42{ba=a9
goto L
}
if eq==63{ba=a9
goto L
}
ba=a9+1
L:er=1
es=cv+er
et=ep-er
if et!=0{cv=es
a9=ba
ep=et
goto bB
}
cw=es
cx=ba
bC:if 4294967292<uint32(o-a8){bd=cx
goto M
}
af=cw+cu+23
bb=cx
eu=a8-cw
bD:ev=int32(*_u8(a,uint32(af-3)))
if ev==42{ax=bb
goto N
}
if ev==63{ax=bb
goto N
}
ax=bb+1
N:ew=int32(*_u8(a,uint32(af-2)))
if ew==42{ay=ax
goto O
}
if ew==63{ay=ax
goto O
}
ay=ax+1
O:ex=int32(*_u8(a,uint32(af-1)))
if ex==42{az=ay
goto P
}
if ex==63{az=ay
goto P
}
az=ay+1
P:ey=int32(*_u8(a,uint32(af)))
if ey==42{bc=az
goto Q
}
if ey==63{bc=az
goto Q
}
bc=az+1
Q:ez=4
eA=eu-ez
if eA!=0{af=af+ez
bb=bc
eu=eA
goto bD
}
bd=bc
M:if gO!=0{goto bE
}
bF: *_i32(a,uint32(dx))=bd
*_i32(a,uint32(bW))=f
aA=t
aB=e
aC=g
aD=u
aE=i
aF=v
aG=w
be=h
aH=x
aI=E
o:eB=0
if uint32(Z)<32769{bf=eB
ag=aA
ah=aB
bg=aC
aJ=aD
ai=aE
bh=aF
aj=aG
ak=aH
bi=aI
goto n
}
cy=eB
cz=aA
cA=aB
cB=aC
cC=aD
cD=aE
cE=aF
cF=aG
cG=be
cH=aH
cI=aI
goto m
a7:ae= *_i32(a,uint32(e)+16)
d4= *_i32(a,uint32(h)+16)
if ae!=d4{goto I
}
ch=0
if ae==ch{cl=ch
goto R
}
ci=ar
cj=aa
d5=ae
bG:d6=int32(*_u8(a,uint32(ci)))
d7=int32(*_u8(a,uint32(cj)))
if d6==d7{goto bH
}
cl=d6-d7
R:if cl!=0{goto I
}
goto a8
bH:ck=1
d8=d5-ck
if d8!=0{ci=ci+ck
cj=cj+ck
d5=d8
goto bG
}
cl=ch
goto R
bw:av=ae+ar
eb=0
L=o+ar
a1=eb
a2=ea
cm=eb
bI:cn=int32(*_u8(a,uint32(a2)))
if cn==42{goto bJ
}
if cn!=63{goto bK
}
bL:eg=1
eh=L+eg
ei=a2+eg
if ei!=K{cr=eh
el=a1
cs=ei
em=cm
goto bM
}
if eh==av{goto K
}
bN:if a1==0{aA=t
aB=e
aC=g
aD=u
aE=i
aF=v
aG=w
be=h
aH=x
aI=E
goto o
}
aw=cm+1
a5=a1
p:ej=aw
cq=a5
ek=aw
bO:cr=ej
el=cq
cs=cq
em=ek
bM:if uint32(cr)<uint32(av){L=cr
a1=el
a2=cs
cm=em
goto bI
}
a6=cs
goto bx
bJ:co=a2+1
if uint32(K)<=uint32(co){N=co
goto S
}
a3=co
bP:hf=int32(*_u8(a,uint32(a3)))
if hf!=42{N=a3
goto S
}
cp=a3+1
if uint32(cp)<uint32(K){a3=cp
goto bP
}
N=cp
S:if N==K{goto K
}
if uint32(av)<=uint32(L){aw=L
a5=N
goto p
}
ec=int32(*_u8(a,uint32(N)))
if ec==63{aw=L
a5=N
goto p
}
a4=L
ed=ae+e+20-L
bQ:hg=int32(*_u8(a,uint32(a4)))
if hg==ec{aw=a4
a5=N
goto p
}
ee=1
ef=ed-ee
if ef!=0{a4=a4+ee
ed=ef
goto bQ
}
ej=av
cq=N
ek=av
goto bO
bK:hh=int32(*_u8(a,uint32(L)))
if cn!=hh{goto bN
}
goto bL
bz:bd=o
goto M
bA:cw=o
cx=o
goto bC
bE:hj= *_i32(a,uint32(dx))
if uint32(bd)<=uint32(hj){aA=t
aB=e
aC=g
aD=u
aE=i
aF=v
aG=w
be=h
aH=x
aI=E
goto o
}
goto bF
aX:hm= *_i32(a,uint32(eG))
eJ=cJ
eK=al
cM=hm
cN=cK
eL=cL
eM=eF
goto B
ao:eP=3
goto ap
aq:eQ=am&3
eR=0
if 4<=uint32(am){goto bR
}
eW=am
eX=eR
bS:eY=eQ
bq=eW
cR=eX+aM+20
bT:eZ=int32(*_u8(a,uint32(cR)))
switch eZ-40{case 0,1,2,3,6,52:goto bU
case 4,5,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51:br=bq
goto T
default:}
if eZ!=126{br=bq
goto T
}
bU:br=bq+1
T:e0=1
e1=eY-e0
if e1!=0{eY=e1
bq=br
cR=cR+e0
goto bT
}
e2=br
bV:e3=e2&-8+32
goto ar
bR:bo=am
cP=eR
bW:bp=cP+aM
eS=int32(*_u8(a,uint32(bp+20)))
switch eS-40{case 0,1,2,3,6,52:goto bX
case 4,5,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51:aN=bo
goto U
default:}
if eS!=126{aN=bo
goto U
}
bX:aN=bo+1
U:eT=int32(*_u8(a,uint32(bp+21)))
switch eT-40{case 0,1,2,3,6,52:goto bY
case 4,5,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51:aO=aN
goto V
default:}
if eT!=126{aO=aN
goto V
}
bY:aO=aN+1
V:eU=int32(*_u8(a,uint32(bp+22)))
switch eU-40{case 0,1,2,3,6,52:goto bZ
case 4,5,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51:aP=aO
goto W
default:}
if eU!=126{aP=aO
goto W
}
bZ:aP=aO+1
W:eV=int32(*_u8(a,uint32(bp+23)))
switch eV-40{case 0,1,2,3,6,52:goto b0
case 4,5,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51:aQ=aP
goto X
default:}
if eV!=126{aQ=aP
goto X
}
b0:aQ=aP+1
X:cQ=cP+4
if am&-4!=cQ{bo=aQ
cP=cQ
goto bW
}
if eQ==0{e2=aQ
goto bV
}
eW=aQ
eX=cQ
goto bS
as:d=cO
e5=e4
cS=aM+20
b1:e6=46
cT=int32(*_u8(a,uint32(cS)))
switch cT-40{case 0:goto b2
case 1:goto b3
case 2:goto b4
case 3:goto b5
case 4,5,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51:goto b6
case 6:goto b7
case 23:B=d
G=e6
goto b
case 52:goto b8
default:}
if cT==126{goto b9
}
b6:hF=int32(*_u8(a,uint32(cT)+uint32(_consts[35])))
B=d
G=hF
b: *_u8(a,uint32(B+A))=uint8(G)
cU=1
e8=B+cU
e9=e5-cU
if e9!=0{d=e8
e5=e9
cS=cS+cU
goto b1
}
cV=e8
goto at
b9:hG=92
*_u8(a,uint32(d+A))=uint8(hG)
B=d+1
G=126
goto b
b5:hE=92
*_u8(a,uint32(d+A))=uint8(hE)
B=d+1
G=43
goto b
b3:hD=92
*_u8(a,uint32(d+A))=uint8(hD)
B=d+1
G=41
goto b
b2:hC=92
*_u8(a,uint32(d+A))=uint8(hC)
B=d+1
G=40
goto b
b8:e7=92
*_u8(a,uint32(d+A))=uint8(e7)
B=d+1
G=e7
goto b
b7:hB=92
*_u8(a,uint32(d+A))=uint8(hB)
B=d+1
G=e6
goto b
b4:hA=46
*_u8(a,uint32(d+A))=uint8(hA)
B=d+1
G=42
goto b
au:fb=6
goto av
aw:fd=6
goto ax
ay: *_i32(a,uint32(b)+16)=aR
h2=int32(*_u8(a,uint32(aR)+4))
if h2&64!=0{goto ca
}
h3= *_i32(a,uint32(aR))
*_i32(a,uint32(aR))=h3+1
ff=262
cb: *_i32(a,uint32(b)+24)=ff
h4= *(*int32)(unsafe.Add(a,_consts[34]))
h5= *_i32(a,uint32(h4)+264)
h6=Fn13285(m,z,h5,b+16)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
goto az
ca:ff=6
goto cb
aA:cX=cW<<3
fg=cW
cc:h9= *_i32(a,uint32(bn)+4)
fh=h9+cX
bt= *_i32(a,uint32(fh+4))
*_i32(a,uint32(b)+32)=bt
ia=int32(*_u8(a,uint32(bt)+4))
if ia&64!=0{goto cd
}
ib= *_i32(a,uint32(bt))
*_i32(a,uint32(bt))=ib+1
fi=262
ce: *_i32(a,uint32(b)+40)=fi
ic= *_i32(a,uint32(fh))
id=Fn13284(m,z,ic,b+32)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
fj=fg+1
ig= *_i32(a,uint32(p)+12)
if uint32(fj)<uint32(ig){cX=cX+8
fg=fj
goto cc
}
goto aB
cd:fi=6
goto ce
aC: *_i32(a,uint32(j)+8)=775
*_i32(a,uint32(j))=z
fV=z
goto aE
aD:ii= *_i32(a,uint32(q)+4)
*_i32(a,uint32(bu))=ii
if aS&1!=0{cY=9204602
goto Y
}
if aS&2!=0{cY=9200894
goto Y
}
if aS&268435456!=0{goto cf
}
fk=9201108
cg:cY=fk
Y:Fn13876(m,0,cY,bu)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
*_i32(a,uint32(j))=0
*_i32(a,uint32(j)+8)=1
goto d
cf:fk=9202714
goto cg
y:fl= *_i32(a,uint32(q)+292)
if fl==0{goto ch
}
iR=m.T0[fl].(func(*base.Module,int32)int32)(m,q)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
*_i32(a,uint32(j)+8)=776
*_i32(a,uint32(j))=iR
ci:goto d
ch:an=Fn13602(m,q)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
*_i32(a,uint32(j)+8)=776
*_i32(a,uint32(j))=an
if z!=0{goto cj
}
bA= *_i32(a,uint32(q)+24)
if bA==0{goto d
}
iK=int32(*_u8(a,uint32(q)+19))
if iK&2==0{goto Z
}
fv= *_i32(a,uint32(q)+216)
if fv==0{goto Z
}
iL= *(*int32)(unsafe.Add(a,_consts[36]))
iM= *_i32(a,uint32(iL+fv))
fw=iM
ck:cZ=an+32
bB= *_i32(a,uint32(fw))
fx=bB+bA<<4
iN=int32(*_u8(a,uint32(q)))
if iN!=1{goto cl
}
fE=bA&3
if fE!=0{goto cm
}
fK=cZ
fL=bB
cn:if uint32((bA-1)&268435455)<3{goto d
}
C=fK
D=fL
co:jl= *_i64(a,uint32(D)+8)
*_i64(a,uint32(C)+8)=jl
jm= *_i64(a,uint32(D))
*_i64(a,uint32(C))=jm
fM=24
jn= *_i64(a,uint32(D+fM))
*_i64(a,uint32(C+fM))=jn
fN=16
jo= *_i64(a,uint32(D+fN))
*_i64(a,uint32(C+fN))=jo
fO=40
jp= *_i64(a,uint32(D+fO))
*_i64(a,uint32(C+fO))=jp
fP=32
jq= *_i64(a,uint32(D+fP))
*_i64(a,uint32(C+fP))=jq
fQ=48
jr= *_i64(a,uint32(D+fQ))
*_i64(a,uint32(C+fQ))=jr
fR=56
js= *_i64(a,uint32(D+fR))
*_i64(a,uint32(C+fR))=js
fS= -64
fT=D-fS
if fT!=fx{C=C-fS
D=fT
goto co
}
goto d
cj:in=m.G0
U=in-16
m.G0=U
*_i32(a,uint32(an)+24)=z
io= *_i32(a,uint32(an)+16)
ip= *_i32(a,uint32(io)+24)
if ip==0{goto aa
}
fm= *_i32(a,uint32(z)+20)
if fm==0{goto aa
}
iq= *_i32(a,uint32(z)+16)
V=iq
fn=fm<<5
cp:bv=V+8
ir=int32(*_u8(a,uint32(bv)))
if ir==0{goto i
}
bw= *_i32(a,uint32(an)+16)
bx= *_i32(a,uint32(V+24))
is=m.G0
fo=is-16
m.G0=fo
it= *_i32(a,uint32(bw)+128)
if it!=0{goto cq
}
cr:fq=0
iu=int32(*_u8(a,uint32(bx)+20))
if iu!=0{r=fq
goto e
}
iv= *_i32(a,uint32(bx)+16)
if iv==0{r=fq
goto e
}
r= -1
e:m.G0=fo+16
if 4294967293<uint32(r-1){goto i
}
iC=int32(*_u8(a,uint32(r)+4))
if iC&16!=0{goto i
}
iD= *_i32(a,uint32(r))
aU=an+iD
iE= *_i32(a,uint32(r)+28)
if iE&33554431!=0{goto cs
}
ji= *_i64(a,uint32(V))
iJ= *_i32(a,uint32(bv))
*_i32(a,uint32(aU)+8)=iJ
*_i64(a,uint32(aU))=ji
ct: *_i32(a,uint32(V))=aU
*_i32(a,uint32(bv))=12
i:ft=32
fu=fn-ft
if fu!=0{V=V+ft
fn=fu
goto cp
}
aa:m.G0=U+16
goto ci
cu:aT= *_i32(a,uint32(fp))
by= *_i32(a,uint32(aT)+4)
if by&14==0{goto q
}
fr= *(*int32)(unsafe.Add(a,_consts[37]))
if fr==0{goto cv
}
bz=fr
cw:ix= *_i32(a,uint32(aT)+20)
if ix==bz{goto q
}
if by&8!=0{goto cx
}
cy:if by&4!=0{goto cz
}
iz= *_i32(a,uint32(aT)+32)
iA= *_i32(a,uint32(iz)+20)
iB=Fn13547(m,iA,bz)
a=m.M
if iB==0{goto ab
}
q:r=aT
goto e
cq:fp=Fn13325(m,bw+104,bx)
a=m.M
if fp!=0{goto cu
}
goto cr
ab:r= -1
goto e
cv:iw=Fn12017(m)
a=m.M
bz=iw
goto cw
cx:fs=Fn13546(m,bz,bw,bx)
a=m.M
if fs!=0{goto cA
}
if by&1!=0{goto q
}
goto cy
cA:r=fs
goto e
cz:iy= *_i32(a,uint32(aT)+20)
if iy!=bw{r=0
goto e
}
goto ab
cs:jg= *_i64(a,uint32(V))
iF= *_i32(a,uint32(bv))
*_i32(a,uint32(U)+8)=iF
*_i64(a,uint32(U))=jg
iG=Fn12057(m,r,U,0)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
if iG==0{goto i
}
iI= *_i32(a,uint32(U)+8)
*_i32(a,uint32(aU)+8)=iI
jh= *_i64(a,uint32(U))
*_i64(a,uint32(aU))=jh
goto ct
Z:fw=q+32
goto ck
cl:ao=cZ
ap=bB
cB:fy=4
iO= *_i32(a,uint32(ap+fy))
c0= *_i32(a,uint32(ap))
fz=8
fA= *_i32(a,uint32(ap+fz))
*_i32(a,uint32(ao+fz))=fA
*_i32(a,uint32(ao+fy))=iO
*_i32(a,uint32(ao))=c0
if fA&65280!=0{goto cC
}
cD:fB=12
iQ= *_i32(a,uint32(ap+fB))
*_i32(a,uint32(ao+fB))=iQ
fC=16
fD=ap+fC
if fD!=fx{ao=ao+fC
ap=fD
goto cB
}
goto d
cC:iP= *_i32(a,uint32(c0))
*_i32(a,uint32(c0))=iP+1
goto cD
cm:bC=cZ
fF=fE
bD=bB
cE:jj= *_i64(a,uint32(bD)+8)
*_i64(a,uint32(bC)+8)=jj
jk= *_i64(a,uint32(bD))
*_i64(a,uint32(bC))=jk
fG=16
fH=bC+fG
fI=bD+fG
fJ=fF-1
if fJ!=0{bC=fH
fF=fJ
bD=fI
goto cE
}
fK=fH
fL=fI
goto cn
aG:jt=Fn13772(m,O)
a=m.M
ju= *_i64(a,uint32(O)+8)
c8=ju
goto aH
aI:bG=0
goto A
aK:bG=0
goto A
aL:aq= *_i32(a,uint32(bG))
c5= *_i32(a,uint32(aq)+8)
i1= *_i32(a,uint32(aq)+12)
if uint32(c5)<uint32(i1){goto cF
}
cG:f8= *_i32(a,uint32(aq)+4)
if f8!=0{O=f8
fX=aq
goto aF
}
f9=aq
goto aM
cF:c6=c5<<3
f4=c5
cH:i2= *_i32(a,uint32(bn)+4)
f5=i2+c6
bH= *_i32(a,uint32(f5+4))
*_i32(a,uint32(b)+32)=bH
i3=int32(*_u8(a,uint32(bH)+4))
if i3&64!=0{goto cI
}
i4= *_i32(a,uint32(bH))
*_i32(a,uint32(bH))=i4+1
f6=262
cJ: *_i32(a,uint32(b)+40)=f6
i5= *_i32(a,uint32(f5))
i6=Fn13284(m,fV,i5,b+32)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
f7=f4+1
i8= *_i32(a,uint32(aq)+12)
if uint32(f7)<uint32(i8){c6=c6+8
f4=f7
goto cH
}
goto cG
cI:f6=6
goto cJ
}
func Fn9984(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var cA,n3,n4,n5,c,bb,gO,X,n6,cB,gP,gQ,cC,n7,gR,cD int32
var cE,gS,gT,n8,o,cF,gU,gV,gW,Y,n9,cG,gX,oa,ob,cH int32
var oc,od,bc,oe,cI,gY,of,og,oh,gZ,g0,Z,oi,cJ,g1,g2 int32
var aa,oj,cK,g3,ok,cL,ol,om,bd,on,cM,g4,oo,op,oq,g5 int32
var ab,or,cN,g6,os,cO,ot,ou,be,ov,cP,g7,ow,ox,oy,g8 int32
var ac,oz,cQ,g9,oA,ha,hb,T,ad,hc,ae,oB,oC,oD,hd,oE int32
var bf,oF,cR,he,oG,oH,hf,af,oI,hg,oJ,bg,oK,cS,hh,oL int32
var oM,hi,oN,oO,oP,cT,oQ,oR,hj,ag,oS,cU,hk,F,hl,ah int32
var oT,cV,hm,oU,hn,ho,ai,oV,cW,hp,oW,oX,cX,oY,oZ,hq int32
var aj,o0,cY,hr,o1,hs,ht,o2,o3,cZ,o4,o5,hu,ak,o6,c0 int32
var hv,o7,c1,o8,o9,hw,al,pa,c2,hx,bh,c3,hy,hz,hA,pb int32
var hB,hC,hD,hE,pc,J,hF,hG,bi,pd,pe,pf,pg,hH,c4,am int32
var hI,hJ,ph,pi,c5,c6,c7,bj,pj,pk,G,a0,H,pl,hK,hL int32
var hM,pm,U,pn,a1,po,K,hN,hO,c8,pp,u,an,pq,c9,da int32
var pr,ps,hP,bk,pt,hQ,hR,db,dc,pu,pv,pw,px,v,bl,dd int32
var de,py,pz,hS,bm,pA,hT,hU,df,dg,pB,pC,pD,pE,w,ao int32
var dh,di,pF,pG,hV,bn,pH,hW,hX,dj,dk,pI,pJ,pK,pL,x int32
var bo,dl,dm,pM,pN,hY,bp,pO,hZ,h0,dn,do,pP,pQ,pR,pS int32
var h1,pT,h2,pU,h3,pV,h4,pW,dp,pX,a2,pY,P,h5,h6,dq int32
var pZ,y,ap,p0,dr,ds,p1,p2,h7,bq,p3,h8,h9,dt,du,p4 int32
var p5,p6,p7,z,p8,dv,dw,ia,p9,qa,ib,br,qb,ic,id,dx int32
var dy,qc,qd,ie,qe,qf,A,aq,qg,dz,dA,qh,qi,ig,bs,qj int32
var ih,ii,dB,dC,qk,ql,qm,qn,B,qo,dD,dE,ij,qp,qq,ik int32
var bt,qr,il,im,dF,dG,qs,qt,in,qu,qv,p,qw,bu,bv,qx int32
var qy,io,qz,dH,ip,qA,iq,ir,is,qB,dI,it,qC,iu,iv,qD int32
var iw,ix,dJ,iy,qE,iz,iA,qF,qG,iB,iC,dK,iD,qH,iE,iF int32
var iG,qI,bw,qJ,iH,dL,dM,iI,qK,iJ,iK,qL,iL,dN,iM,qM int32
var qN,qO,qP,qQ,qR,qS,iN,a3,qT,bx,qU,iO,dO,dP,iP,qV int32
var iQ,iR,qW,iS,dQ,iT,qX,qY,qZ,q0,q1,q2,dR,iU,q3,iV int32
var q4,iW,iX,iY,q5,dS,dT,iZ,i0,i1,ar,q6,dU,i2,q7,q8 int32
var dV,Q,q9,ra,rb,rc,dW,i3,by,rd,re,rf,i4,e,rg,dX int32
var dY,i5,rh,ri,i6,bz,rj,i7,i8,dZ,d0,rk,rl,i9,rm,rn int32
var ja,as,d1,d2,ro,rp,jb,bA,rq,jc,jd,d3,d4,rr,rs,rt int32
var ru,je,at,rv,d5,jf,jg,bB,rw,rx,ry,jh,f,rz,d6,d7 int32
var ji,rA,rB,jj,bC,rC,jk,jl,d8,d9,rD,rE,jm,rF,rG,jn int32
var au,ea,eb,rH,rI,jo,bD,rJ,jp,jq,ec,ed,rK,rL,rM,rN int32
var jr,av,rO,ee,js,jt,aw,rP,ef,ju,s,rQ,rR,bE,jv,rS int32
var jw,rT,rU,bF,jx,rV,eg,rW,rX,rY,ax,jy,eh,rZ,r0,jz int32
var jA,r1,r2,r3,r4,jB,jC,q,r5,jD,jE,r6,L,jF,bG,jG int32
var r7,r8,r9,sa,jH,R,jI,ei,jJ,sb,ej,sc,sd,se,sf,sg int32
var sh,N,si,sj,sk,bH,sl,jK,sm,jL,jM,sn,so,a4,bI,jN int32
var sp,bJ,sq,jO,sr,ss,st,su,S,jP,sv,jQ,sw,jR,bK,sx int32
var sy,ek,D,sz,sA,jS,sB,sC,jT,sD,sE,jU,jV,jW,ay,sF int32
var el,jX,sG,sH,sI,sJ,jY,bL,sK,sL,sM,jZ,g,sN,em,en int32
var j0,sO,sP,j1,bM,sQ,j2,j3,eo,ep,sR,sS,j4,sT,sU,j5 int32
var az,eq,er,sV,sW,j6,bN,sX,j7,j8,es,et,sY,sZ,s0,s1 int32
var j9,aA,s2,eu,ka,s3,s4,bO,aB,s5,kb,s6,ev,ew,kc,kd int32
var ke,bP,kf,bQ,kg,kh,bR,s7,s8,s9,ki,h,ta,ex,ey,kj int32
var tb,tc,kk,bS,td,kl,km,ez,eA,te,tf,kn,tg,th,ko,aC int32
var eB,eC,ti,tj,kp,bT,tk,kq,kr,eD,eE,tl,tm,tn,to,ks int32
var aD,tp,eF,kt,eG,tq,ku,a5,tr,bU,ts,kv,eH,eI,kw,tt int32
var kx,ky,tu,kz,eJ,kA,tv,tw,tx,ty,tz,tA,tB,kB,kC,aE int32
var tC,eK,kD,tD,tE,eL,tF,tG,kE,aF,tH,eM,kF,tI,kG,kH int32
var tJ,tK,eN,tL,tM,kI,aG,tN,eO,kJ,tO,eP,tP,tQ,kK,aH int32
var tR,eQ,kL,bV,eR,kM,kN,kO,tS,kP,kQ,kR,kS,kT,tT,bW int32
var kU,tU,kV,tV,eS,eT,eU,bX,tW,tX,E,l,kW,tY,t,tZ int32
var t0,t1,t2,t3,t4,t5,d,t6,eV,eW,kX,t7,t8,kY,bY,t9 int32
var kZ,k0,eX,eY,ua,ub,k1,uc,ud,k2,aI,eZ,e0,ue,uf,k3 int32
var bZ,ug,k4,k5,e1,e2,uh,ui,uj,uk,ul,e3,e4,k6,um,un int32
var k7,b0,uo,k8,k9,e5,e6,up,uq,la,ur,us,aJ,ut,e7,e8 int32
var uu,uv,lb,b1,uw,lc,ld,e9,fa,ux,uy,uz,uA,le,uB,b int32
var aK,uC,fb,fc,uD,uE,lf,b2,uF,lg,lh,fd,fe,uG,uH,uI int32
var uJ,uK,li,b3,ff,fg,uL,uM,lj,b4,uN,lk,ll,fh,fi,uO int32
var uP,uQ,uR,uS,uT,uU,uV,O,b5,fj,fk,uW,uX,lm,b6,uY int32
var ln,lo,fl,fm,uZ,u0,u1,u2,b7,u3,u4,u5,I,u6,lp,u7 int32
var V,u8,b8,fn,fo,u9,va,lq,b9,vb,lr,ls,fp,fq,vc,vd int32
var ve,vf,aL,fr,fs,vg,vh,lt,ca,vi,lu,lv,ft,fu,vj,vk int32
var vl,vm,cb,fv,fw,vn,vo,lw,cc,vp,lx,ly,fx,fy,vq,vr int32
var vs,vt,lz,vu,lA,vv,lB,vw,lC,vx,vy,fz,fA,lD,vz,vA int32
var lE,cd,vB,lF,lG,fB,fC,vC,vD,lH,vE,vF,lI,aM,fD,fE int32
var vG,vH,lJ,ce,vI,lK,lL,fF,fG,vJ,vK,vL,vM,vN,fH,fI int32
var lM,vO,vP,lN,cf,vQ,lO,lP,fJ,fK,vR,vS,lQ,vT,vU,aN int32
var vV,fL,fM,vW,vX,lR,cg,vY,lS,lT,fN,fO,vZ,v0,v1,v2 int32
var W,v3,lU,lV,v4,lW,fP,v5,v6,a6,C,lX,lY,fQ,v7,v8 int32
var ch,v9,lZ,fR,fS,l5,wa,l6,l7,wb,l8,fT,l9,wc,wd,we int32
var wf,wg,wh,wi,ma,fU,wj,wk,a7,aO,mb,mc,fV,wl,n,r int32
var ci,wm,wn,md,wo,fW,me,wp,mf,mg,mh,wq,fX,mi,wr,mj int32
var mk,ws,ml,mm,fY,mn,wt,mo,mp,wu,wv,mq,mr,fZ,ms,ww int32
var mt,mu,mv,wx,cj,wy,mw,f0,f1,mx,wz,my,mz,wA,mA,f2 int32
var mB,wB,wC,wD,wE,wF,wG,mC,wH,ck,wI,mD,f3,f4,mE,wJ int32
var mF,mG,wK,mH,f5,mI,wL,wM,wN,wO,wP,wQ,wR,mJ,cl,wS int32
var wT,wU,mK,i,wV,f6,f7,mL,wW,wX,mM,cm,wY,mN,mO,f8 int32
var f9,wZ,w0,mP,w1,w2,mQ,aP,ga,gb,w3,w4,mR,cn,w5,mS int32
var mT,gc,gd,w6,w7,w8,w9,mU,aQ,xa,ge,mV,mW,co,xb,xc int32
var xd,mX,j,xe,gf,gg,mY,xf,xg,mZ,cp,xh,m0,m1,gh,gi int32
var xi,xj,m2,xk,xl,m3,aR,gj,gk,xm,xn,m4,cq,xo,m5,m6 int32
var gl,gm,xp,xq,xr,xs,m7,xt,m8,aS,xu,gn,m9,xv,na,cr int32
var xw,xx,xy,nb,k,xz,gp,gq,nc,xA,xB,nd,cs,xC,ne,nf int32
var gr,gs,xD,xE,ng,xF,xG,nh,aT,gt,gu,xH,xI,ni,ct,xJ int32
var nj,nk,gv,gw,xK,xL,xM,xN,nl,aU,xO,gx,nm,nn,gy,no int32
var np,xP,xQ,nq,xR,xS,aV,xT,cu,cv,a8,gz,xU,gA,a9,nr int32
var gB,ns,nt,nu,gC,xV,nv,nw,nx,xW,aW,ny,xX,xY,nz,xZ int32
var nA,x0,nB,nC,cw,x1,nD,gD,gE,x2,nE,x3,x4,x5,nF,nG int32
var x6,nH,nI,nJ,x7,gF,gG,nK,nL,x8,x9,ya,yb,nM,yc,nN int32
var aX,yd,gH,nO,ye,yf,nP,yg,yh,gI,yi,yj,nQ,gJ,yk,yl int32
var ba,cx,ym,nR,yn,nS,aY,yo,gK,nT,nU,nV,aZ,yp,gL,nW int32
var yq,yr,ys,nX,yt,yu,nY,yv,nZ,yw,n0,yx,yy,n1,gM,n2 int64
var gN,cy,cz,yz,yA,yB,yC int64
var yD float64
_,_,_=r3,sd,sD
cA=0
n3=m.G0
n4=m.G4
if n3-n4<65536{goto bh
}
n5=m.G0
c=n5-288
m.G0=c
bb= *_i32(a,uint32(l0))
if bb==0{goto bi
}
gQ=int32(*_u8(a,uint32(bb)+8))
if gQ==12{goto bj
}
gR=l0
cD=bb
cE=gQ
bk:if cE&255==10{goto bl
}
o=gR
cF=cD
gU=cE
bm:switch gU&255{case 0:goto bn
case 1:goto bo
case 2,3:goto bp
case 4:goto bq
case 5:goto br
case 6:goto bs
case 7:goto bt
case 8:goto bu
case 9:goto bv
default:}
nU=4
nV=0
aZ=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aZ)+4)=nU
*_i32(a,uint32(aZ))=8922776
yp=Fn9952(m,8793884,nU)
a=m.M
*_i32(a,uint32(aZ)+16)=nV
*_i32(a,uint32(aZ)+12)=nV
*_i32(a,uint32(aZ)+8)=yp
gL=l2+8
bw:nW= *_i32(a,uint32(gL))
if nW!=0{gL=nW+12
goto bw
}
*_i32(a,uint32(gL))=aZ
b:m.G0=c+288
return
bh:base.Wasm_trap_unreachable()
for{}
bi:gO=0
X=Fn38022(m,20)
a=m.M
*_i32(a,uint32(X)+4)=4
*_i32(a,uint32(X))=8922776
n6=Fn9952(m,9022244,13)
a=m.M
*_i32(a,uint32(X)+16)=gO
*_i32(a,uint32(X)+12)=gO
*_i32(a,uint32(X)+8)=n6
cB=l2+8
bx:gP= *_i32(a,uint32(cB))
if gP!=0{cB=gP+12
goto bx
}
*_i32(a,uint32(cB))=X
goto b
bj:cC= *_i32(a,uint32(bb))
*_i32(a,uint32(c)+252)=cC
n7=int32(*_u8(a,uint32(cC)+8))
gR=c+252
cD=cC
cE=n7
goto bk
bl:gS= *_i32(a,uint32(cD))
gT=gS+8
*_i32(a,uint32(c)+252)=gT
n8=int32(*_u8(a,uint32(gS)+16))
o=c+252
cF=gT
gU=n8
goto bm
bn:nS=0
aY=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aY)+4)=4
*_i32(a,uint32(aY))=8922776
yo=Fn9952(m,9022244,13)
a=m.M
*_i32(a,uint32(aY)+16)=nS
*_i32(a,uint32(aY)+12)=nS
*_i32(a,uint32(aY)+8)=yo
gK=l2+8
by:nT= *_i32(a,uint32(gK))
if nT!=0{gK=nT+12
goto by
}
*_i32(a,uint32(gK))=aY
goto b
bv:nN=0
aX=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aX)+4)=4
*_i32(a,uint32(aX))=8922776
yd=Fn9952(m,8987399,8)
a=m.M
*_i32(a,uint32(aX)+16)=nN
*_i32(a,uint32(aX)+12)=nN
*_i32(a,uint32(aX)+8)=yd
gH=l2+8
bz:nO= *_i32(a,uint32(gH))
if nO!=0{gH=nO+12
goto bz
}
*_i32(a,uint32(gH))=aX
ye= *_i32(a,uint32(o))
yf= *_i32(a,uint32(ye))
yB=int64(*_i32(a,uint32(yf)+16))
nP=Fn13327(m,28094152,yB)
a=m.M
if nP==0{goto bA
}
yg= *_i32(a,uint32(nP))
yh= *_i32(a,uint32(yg)+8)
gI=yh
bB:yi= *_i32(a,uint32(o))
yj= *_i32(a,uint32(yi))
yC= *_i64(a,uint32(yj)+8)
if gI!=0{goto bC
}
nQ=8707961
bD: *_i32(a,uint32(c)+232)=nQ
*_i64(a,uint32(c)+224)=yC
gJ=Fn9949(m,9563184,c+224)
a=m.M
yk=m.ExcPending
if yk!=0{goto a
}
yl=Fn37997(m,gJ)
a=m.M
ba=Fn38022(m,16)
a=m.M
*_i64(a,uint32(ba)+4)=1
cx= *_i32(a,uint32(l2)+4)
if cx!=0{goto bE
}
bF: *_i32(a,uint32(ba)+12)=yl
*_i32(a,uint32(ba))=gJ
*_i32(a,uint32(l2)+4)=ba
yn=Fn38006(m,gJ,9357596)
a=m.M
if yn!=0{goto bG
}
bH:goto b
bu:q7= *_i32(a,uint32(cF))
q8= *_i32(a,uint32(q7)+16)
dV= *_i32(a,uint32(q8)+4)
Q=Fn12035(m,dV,0)
a=m.M
q9=m.ExcPending
if q9!=0{goto a
}
ra=int32(*_u8(a,uint32(Q)))
if ra==1{goto g
}
rb= *_i32(a,uint32(o))
rc= *_i32(a,uint32(rb))
dW= *_i32(a,uint32(rc)+12)
if uint32(dW)<1073741824{goto g
}
if dW&1073741824!=0{goto bI
}
if 0<=dW{goto g
}
je=0
at=Fn38022(m,20)
a=m.M
*_i32(a,uint32(at)+4)=4
*_i32(a,uint32(at))=8922776
rv=Fn9952(m,8522623,6)
a=m.M
*_i32(a,uint32(at)+16)=je
*_i32(a,uint32(at)+12)=je
*_i32(a,uint32(at)+8)=rv
d5=l2+8
bJ:jf= *_i32(a,uint32(d5))
if jf!=0{d5=jf+12
goto bJ
}
*_i32(a,uint32(d5))=at
jg= *_i32(a,uint32(l2)+8)
if jg!=0{goto bK
}
bL:f=0
bM:if f!=0{goto bN
}
jr=0
av=Fn38022(m,20)
a=m.M
*_i32(a,uint32(av)+4)=5
*_i32(a,uint32(av))=8516106
rO=Fn9952(m,8455008,10)
a=m.M
*_i32(a,uint32(av)+16)=jr
*_i32(a,uint32(av)+12)=jr
*_i32(a,uint32(av)+8)=rO
ee=l2+8
bO:js= *_i32(a,uint32(ee))
if js!=0{ee=js+12
goto bO
}
*_i32(a,uint32(ee))=av
goto b
bt:F= *_i32(a,uint32(cF))
hl=0
ah=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ah)+4)=4
*_i32(a,uint32(ah))=8922776
oT=Fn9952(m,8423666,5)
a=m.M
*_i32(a,uint32(ah)+16)=hl
*_i32(a,uint32(ah)+12)=hl
*_i32(a,uint32(ah)+8)=oT
cV=l2+8
bP:hm= *_i32(a,uint32(cV))
if hm!=0{cV=hm+12
goto bP
}
*_i32(a,uint32(cV))=ah
oU= *_i32(a,uint32(F)+24)
if oU!=0{goto bQ
}
hn=9436744
bR:ho=0
ai=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ai)+4)=8
*_i32(a,uint32(ai))=8761207
oV=Fn9952(m,hn,1)
a=m.M
*_i32(a,uint32(ai)+16)=ho
*_i32(a,uint32(ai)+12)=ho
*_i32(a,uint32(ai)+8)=oV
cW=l2+8
bS:hp= *_i32(a,uint32(cW))
if hp!=0{cW=hp+12
goto bS
}
*_i32(a,uint32(cW))=ai
oW=int32(*_u8(a,uint32(F)+4))
if int32(uint32(oW&32)>>5)==0{goto bT
}
i1=0
ar=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ar)+4)=9
*_i32(a,uint32(ar))=8877396
q6=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(ar)+16)=i1
*_i32(a,uint32(ar)+12)=i1
*_i32(a,uint32(ar)+8)=q6
dU=l2+8
bU:i2= *_i32(a,uint32(dU))
if i2!=0{dU=i2+12
goto bU
}
*_i32(a,uint32(dU))=ar
goto b
bs:g8=0
ac=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ac)+4)=4
*_i32(a,uint32(ac))=8922776
oz=Fn9952(m,8850815,6)
a=m.M
*_i32(a,uint32(ac)+16)=g8
*_i32(a,uint32(ac)+12)=g8
*_i32(a,uint32(ac)+8)=oz
cQ=l2+8
bV:g9= *_i32(a,uint32(cQ))
if g9!=0{cQ=g9+12
goto bV
}
*_i32(a,uint32(cQ))=ac
oA= *_i32(a,uint32(o))
ha= *_i32(a,uint32(oA))
hb=ha+20
T= *_i32(a,uint32(l3)+4)
ad= *_i32(a,uint32(ha)+16)
if uint32(T)<uint32(ad){goto bW
}
hc=0
bX:if hc==0{goto bY
}
af=Fn38022(m,T+1)
a=m.M
if af!=0{goto bZ
}
b0:hg= *_i32(a,uint32(l3)+4)
oJ=m.G0
bg=oJ-16
m.G0=bg
oK= *_i32(a,uint32(l3)+20)
if oK!=0{goto b1
}
hi=1
Fn9996(m,l2,af,hg,hi,hi)
a=m.M
b2:m.G0=bg+16
b3:oN= *_i32(a,uint32(o))
oO= *_i32(a,uint32(oN))
oP= *_i32(a,uint32(oO)+16)
*_i32(a,uint32(c)+48)=oP
cT=Fn9949(m,9106399,c+48)
a=m.M
oQ=m.ExcPending
if oQ!=0{goto a
}
oR=Fn37997(m,cT)
a=m.M
hj=0
ag=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ag)+4)=4
*_i32(a,uint32(ag))=8872313
oS=Fn9952(m,cT,oR)
a=m.M
*_i32(a,uint32(ag)+16)=hj
*_i32(a,uint32(ag)+12)=hj
*_i32(a,uint32(ag)+8)=oS
Fn38023(m,cT)
a=m.M
cU=l2+8
b4:hk= *_i32(a,uint32(cU))
if hk!=0{cU=hk+12
goto b4
}
*_i32(a,uint32(cU))=ag
goto b
br:g5=0
ab=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ab)+4)=4
*_i32(a,uint32(ab))=8922776
or=Fn9952(m,8524692,5)
a=m.M
*_i32(a,uint32(ab)+16)=g5
*_i32(a,uint32(ab)+12)=g5
*_i32(a,uint32(ab)+8)=or
cN=l2+8
b5:g6= *_i32(a,uint32(cN))
if g6!=0{cN=g6+12
goto b5
}
*_i32(a,uint32(cN))=ab
os= *_i32(a,uint32(o))
yD= *_f64(a,uint32(os))
yr= *(*int64)(unsafe.Add(a,_consts[38]))
*_u32(a,uint32(c)+32)=uint32(yr)
*_f64(a,uint32(c)+40)=yD
cO=Fn9949(m,9277368,c+32)
a=m.M
ot=m.ExcPending
if ot!=0{goto a
}
ou=m.G0
be=ou-16
m.G0=be
ov= *_i32(a,uint32(l3)+20)
if ov!=0{goto b6
}
Fn9995(m,l2,cO)
a=m.M
b7:m.G0=be+16
goto b
bq:g2=0
aa=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aa)+4)=4
*_i32(a,uint32(aa))=8922776
oj=Fn9952(m,8482294,3)
a=m.M
*_i32(a,uint32(aa)+16)=g2
*_i32(a,uint32(aa)+12)=g2
*_i32(a,uint32(aa)+8)=oj
cK=l2+8
b8:g3= *_i32(a,uint32(cK))
if g3!=0{cK=g3+12
goto b8
}
*_i32(a,uint32(cK))=aa
ok= *_i32(a,uint32(o))
yq= *_i64(a,uint32(ok))
*_i64(a,uint32(c)+16)=yq
cL=Fn9949(m,9012999,c+16)
a=m.M
ol=m.ExcPending
if ol!=0{goto a
}
om=m.G0
bd=om-16
m.G0=bd
on= *_i32(a,uint32(l3)+20)
if on!=0{goto b9
}
Fn9995(m,l2,cL)
a=m.M
ca:m.G0=bd+16
goto b
bo:gZ=4
g0=0
Z=Fn38022(m,20)
a=m.M
*_i32(a,uint32(Z)+4)=gZ
*_i32(a,uint32(Z))=8922776
oi=Fn9952(m,8793884,gZ)
a=m.M
*_i32(a,uint32(Z)+16)=g0
*_i32(a,uint32(Z)+12)=g0
*_i32(a,uint32(Z)+8)=oi
cJ=l2+8
cb:g1= *_i32(a,uint32(cJ))
if g1!=0{cJ=g1+12
goto cb
}
*_i32(a,uint32(cJ))=Z
goto b
bp:gV=4
gW=0
Y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(Y)+4)=gV
*_i32(a,uint32(Y))=8922776
n9=Fn9952(m,8787396,gV)
a=m.M
*_i32(a,uint32(Y)+16)=gW
*_i32(a,uint32(Y)+12)=gW
*_i32(a,uint32(Y)+8)=n9
cG=l2+8
cc:gX= *_i32(a,uint32(cG))
if gX!=0{cG=gX+12
goto cc
}
*_i32(a,uint32(cG))=Y
oa= *_i32(a,uint32(o))
ob=int32(*_u8(a,uint32(oa)+8))
*_i32(a,uint32(c))=base.B2i32(ob==3)
cH=Fn9949(m,9106399,c)
a=m.M
oc=m.ExcPending
if oc!=0{goto a
}
od=m.G0
bc=od-16
m.G0=bc
oe= *_i32(a,uint32(l3)+20)
if oe!=0{goto cd
}
Fn9995(m,l2,cH)
a=m.M
ce:m.G0=bc+16
goto b
a:return
cd:cI=Fn9992(m,8884994)
a=m.M
gY=0
Fn9991(m,cI,8857443,8,9393127,6,gY)
a=m.M
of=Fn37997(m,cH)
a=m.M
og=Fn9871(m,cH,of,bc+12)
a=m.M
oh= *_i32(a,uint32(bc)+12)
Fn9996(m,cI,og,oh,1,gY)
a=m.M
Fn9994(m,l2,cI)
a=m.M
goto ce
b9:cM=Fn9992(m,8884994)
a=m.M
g4=0
Fn9991(m,cM,8857443,8,9393127,6,g4)
a=m.M
oo=Fn37997(m,cL)
a=m.M
op=Fn9871(m,cL,oo,bd+12)
a=m.M
oq= *_i32(a,uint32(bd)+12)
Fn9996(m,cM,op,oq,1,g4)
a=m.M
Fn9994(m,l2,cM)
a=m.M
goto ca
b6:cP=Fn9992(m,8884994)
a=m.M
g7=0
Fn9991(m,cP,8857443,8,9393127,6,g7)
a=m.M
ow=Fn37997(m,cO)
a=m.M
ox=Fn9871(m,cO,ow,be+12)
a=m.M
oy= *_i32(a,uint32(be)+12)
Fn9996(m,cP,ox,oy,1,g7)
a=m.M
Fn9994(m,l2,cP)
a=m.M
goto b7
bW:hc=T
goto bX
bY:ae=Fn38022(m,ad+1)
a=m.M
if ae!=0{goto cf
}
cg:oC= *_i32(a,uint32(o))
oD= *_i32(a,uint32(oC))
hd= *_i32(a,uint32(oD)+16)
oE=m.G0
bf=oE-16
m.G0=bf
oF= *_i32(a,uint32(l3)+20)
if oF!=0{goto ch
}
hf=1
Fn9996(m,l2,ae,hd,hf,hf)
a=m.M
ci:m.G0=bf+16
goto b3
cf:if ad==0{goto al
}
if ad==0{goto al
}
base.MemoryCopy(m,ae,hb,ad)
al:oB=0
*_u8(a,uint32(ad+ae))=uint8(oB)
goto cg
ch:cR=Fn9992(m,8884994)
a=m.M
he=0
Fn9991(m,cR,8857443,8,9393127,6,he)
a=m.M
oG=Fn9871(m,ae,hd,bf+12)
a=m.M
oH= *_i32(a,uint32(bf)+12)
Fn9996(m,cR,oG,oH,1,he)
a=m.M
Fn9994(m,l2,cR)
a=m.M
Fn38023(m,ae)
a=m.M
goto ci
bZ:if T==0{goto am
}
if T==0{goto am
}
base.MemoryCopy(m,af,hb,T)
am:oI=0
*_u8(a,uint32(T+af))=uint8(oI)
goto b0
b1:cS=Fn9992(m,8884994)
a=m.M
hh=0
Fn9991(m,cS,8857443,8,9393127,6,hh)
a=m.M
oL=Fn9871(m,af,hg,bg+12)
a=m.M
oM= *_i32(a,uint32(bg)+12)
Fn9996(m,cS,oL,oM,1,hh)
a=m.M
Fn9994(m,l2,cS)
a=m.M
Fn38023(m,af)
a=m.M
goto b2
bQ:hn=9426750
goto bR
bT:oX= *_i32(a,uint32(F)+24)
*_i32(a,uint32(c)+112)=oX
cX=Fn9949(m,9106399,c+112)
a=m.M
oY=m.ExcPending
if oY!=0{goto a
}
oZ=Fn37997(m,cX)
a=m.M
hq=0
aj=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aj)+4)=11
*_i32(a,uint32(aj))=8761160
o0=Fn9952(m,cX,oZ)
a=m.M
*_i32(a,uint32(aj)+16)=hq
*_i32(a,uint32(aj)+12)=hq
*_i32(a,uint32(aj)+8)=o0
Fn38023(m,cX)
a=m.M
cY=l2+8
cj:hr= *_i32(a,uint32(cY))
if hr!=0{cY=hr+12
goto cj
}
*_i32(a,uint32(cY))=aj
o1= *_i32(a,uint32(l3)+8)
if o1<=l4{goto b
}
hs=4
ht=l4<<(uint(hs)%32)
o2= *_i32(a,uint32(l3)+28)
o3= *_i32(a,uint32(ht+o2))
*_i32(a,uint32(c)+96)=o3
cZ=Fn9949(m,9106399,c+96)
a=m.M
o4=m.ExcPending
if o4!=0{goto a
}
o5=Fn37997(m,cZ)
a=m.M
hu=0
ak=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ak)+4)=hs
*_i32(a,uint32(ak))=8965957
o6=Fn9952(m,cZ,o5)
a=m.M
*_i32(a,uint32(ak)+16)=hu
*_i32(a,uint32(ak)+12)=hu
*_i32(a,uint32(ak)+8)=o6
Fn38023(m,cZ)
a=m.M
c0=l2+8
ck:hv= *_i32(a,uint32(c0))
if hv!=0{c0=hv+12
goto ck
}
*_i32(a,uint32(c0))=ak
o7= *_i32(a,uint32(l3))
*_i32(a,uint32(c)+80)=o7
c1=Fn9949(m,9106399,c+80)
a=m.M
o8=m.ExcPending
if o8!=0{goto a
}
o9=Fn37997(m,c1)
a=m.M
hw=0
al=Fn38022(m,20)
a=m.M
*_i32(a,uint32(al)+4)=8
*_i32(a,uint32(al))=8869618
pa=Fn9952(m,c1,o9)
a=m.M
*_i32(a,uint32(al)+16)=hw
*_i32(a,uint32(al)+12)=hw
*_i32(a,uint32(al)+8)=pa
Fn38023(m,c1)
a=m.M
c2=l2+8
cl:hx= *_i32(a,uint32(c2))
if hx!=0{c2=hx+12
goto cl
}
*_i32(a,uint32(c2))=al
bh= *_i32(a,uint32(l3)+28)
c3=bh+ht
hy=0
*_i32(a,uint32(c3)+4)=hy
if l4==hy{goto cm
}
*_i32(a,uint32(c3)+8)=0
pb= *_i32(a,uint32(l3))
hB=c3
hC=pb
cn: *_i32(a,uint32(hB)+12)=hC
hD= *_i32(a,uint32(F)+4)
if hD&96==0{goto co
}
cp:hE= *_i32(a,uint32(F)+20)
if hE!=0{goto cq
}
cr:i0= *_i32(a,uint32(F)+4)
if i0&96==32{goto cs
}
ct:goto b
cm:hz= *_i32(a,uint32(bh))
hA= *_i32(a,uint32(l3))
*_i32(a,uint32(bh)+8)=hz*hA
hB=bh
hC=hA*(hz+1)
goto cn
co: *_i32(a,uint32(F)+4)=hD|32
goto cp
cq:pc= *_i32(a,uint32(F)+16)
J=pc
hF=cA
hG=hE
bi=cA
cu:pd=int32(*_u8(a,uint32(F)+8))
if pd&4!=0{goto cv
}
pe= *_i32(a,uint32(J)+24)
ys= *_i64(a,uint32(J)+16)
pf=int32(*_u8(a,uint32(J)+8))
if pf!=12{goto cw
}
pg= *_i32(a,uint32(J))
hH=pg
cx:c4=hH
am=pe
hI=bi
nX=ys
hJ=J+32
cy:ph=int32(*_u8(a,uint32(c4)+8))
if ph!=0{goto cz
}
cA:iZ=hG-1
if iZ!=0{J=hJ
hF=am
hG=iZ
bi=hI
goto cu
}
goto cr
cv:c4=J
am=hF
hI=bi+1
nX=base.I64_extend_i32_u(bi)
hJ=J+16
goto cy
cw:hH=J
goto cx
cz: *_i32(a,uint32(c)+284)=c4
pi= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(c)+272)=pi
yt= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(c)+264)=yt
yu= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(c)+256)=yu
c5= *_i32(a,uint32(l3)+28)
c6=l4<<4
c7=c5+c6
bj= *_i32(a,uint32(c7)+4)
pj= *_i32(a,uint32(c7)+8)
if bj<pj{dS=bj
dT=c5
goto an
}
pk= *_i32(a,uint32(c7)+12)
if pk<=bj{dS=bj
dT=c5
goto an
}
G=Fn38022(m,24)
a=m.M
nY=0
*_i64(a,uint32(G)+4)=nY
*_i32(a,uint32(G))=8394058
*_i64(a,uint32(G)+12)=nY
*_i32(a,uint32(G)+20)=0
*_i32(a,uint32(l3)+20)=0
if am!=0{goto cB
}
*_i64(a,uint32(c)+64)=nX
dp=Fn9949(m,9012999,c- -64)
a=m.M
pX=m.ExcPending
if pX!=0{goto a
}
a2=Fn37997(m,dp)
a=m.M
pY=0
P=Fn38022(m,20)
a=m.M
*_u8(a,uint32(P)+16)=uint8(pY)
h5=1
*_i32(a,uint32(P)+12)=h5
h6=a2+h5
*_i32(a,uint32(P)+4)=h6
*_i32(a,uint32(P))=a2
dq=Fn38022(m,h6)
a=m.M
*_i32(a,uint32(P)+8)=dq
if a2!=0{goto cC
}
cD:pZ=0
*_u8(a,uint32(a2+dq))=uint8(pZ)
if l1!=0{goto cE
}
cF:Fn38023(m,dp)
a=m.M
p=P
i:qw= *_i32(a,uint32(c)+256)
if qw!=0{goto cG
}
bu=0
cH:bv= *_i32(a,uint32(c)+284)
qx= *_i32(a,uint32(l3)+16)
if qx==0{goto c
}
qy= *_i32(a,uint32(l3)+20)
if qy!=0{goto c
}
if p==0{goto ao
}
io= *_i32(a,uint32(p))
if io==0{goto ao
}
qz= *_i32(a,uint32(p)+8)
dH=qz
ip=io
cI:qA=int32(*_i8(a,uint32(dH)))
if qA<32{goto j
}
iq=1
ir=ip-iq
if ir!=0{dH=dH+iq
ip=ir
goto cI
}
ao:if bu==0{goto ap
}
is= *_i32(a,uint32(bu))
if is==0{goto ap
}
qB= *_i32(a,uint32(bu)+8)
dI=qB
it=is
cJ:qC=int32(*_i8(a,uint32(dI)))
if qC<32{goto j
}
iu=1
iv=it-iu
if iv!=0{dI=dI+iu
it=iv
goto cJ
}
ap:if bv==0{goto c
}
qD=int32(*_u8(a,uint32(bv)+8))
switch qD-6{case 0:goto cK
default:case 2:goto cL
}
c:iG=8939413
qI=m.G0
bw=qI-16
m.G0=bw
qJ= *_i32(a,uint32(l3)+20)
if qJ==0{goto cM
}
cN:iL=1
*_i32(a,uint32(l3)+20)=iL
dN=Fn9992(m,iG)
a=m.M
iM=0
Fn9991(m,dN,8857443,8,9393127,6,iM)
a=m.M
qM= *_i32(a,uint32(p)+8)
qN= *_i32(a,uint32(p))
qO=Fn9871(m,qM,qN,bw+12)
a=m.M
qP= *_i32(a,uint32(bw)+12)
Fn9996(m,dN,qO,qP,iL,iM)
a=m.M
Fn9994(m,G,dN)
a=m.M
cO:m.G0=bw+16
qS= *_i32(a,uint32(c)+256)
if qS!=0{goto cP
}
cQ:dR=l2+12
cR:iU= *_i32(a,uint32(dR))
if iU!=0{dR=iU+16
goto cR
}
*_i32(a,uint32(dR))=G
Fn9984(m,c+284,c+256,G,l3,l4+1)
a=m.M
q3=m.ExcPending
if q3!=0{goto a
}
iV= *_i32(a,uint32(c+256)+8)
if iV!=0{goto cS
}
cT:q4= *_i32(a,uint32(p)+12)
iW=q4-1
*_i32(a,uint32(p)+12)=iW
if iW==0{goto cU
}
cV:iY= *_i32(a,uint32(l3)+28)
q5= *_i32(a,uint32(iY+c6)+4)
dS=q5
dT=iY
an: *_i32(a,uint32(dT+c6)+4)=dS+1
goto cA
cB:a0= *_i32(a,uint32(am)+16)
H=Fn11462(m,(a0+28)&-8)
a=m.M
pl=m.ExcPending
if pl!=0{goto a
}
*_i32(a,uint32(H)+16)=a0
*_i64(a,uint32(H)+8)=0
*_i64(a,uint32(H))=94489280513
hK=20
hL=am+hK
hM=H+hK
if a0!=0{goto cW
}
cX:pm=0
*_u8(a,uint32(a0+hM))=uint8(pm)
U=Fn9324(m,H)
a=m.M
pn=m.ExcPending
if pn!=0{goto a
}
a1= *_i32(a,uint32(am)+16)
po=0
K=Fn38022(m,20)
a=m.M
*_u8(a,uint32(K)+16)=uint8(po)
hN=1
*_i32(a,uint32(K)+12)=hN
hO=a1+hN
*_i32(a,uint32(K)+4)=hO
*_i32(a,uint32(K))=a1
c8=Fn38022(m,hO)
a=m.M
*_i32(a,uint32(K)+8)=c8
if a1!=0{goto cY
}
cZ:pp=0
*_u8(a,uint32(a1+c8))=uint8(pp)
if l1!=0{goto c0
}
c1:h1= *_i32(a,uint32(U)+4)
if h1&64!=0{goto m
}
pT= *_i32(a,uint32(U))
h2=pT-1
*_i32(a,uint32(U))=h2
if h2!=0{goto m
}
if h1&128!=0{goto c2
}
Fn11415(m,U)
a=m.M
pU=m.ExcPending
if pU!=0{goto a
}
m:h3= *_i32(a,uint32(H)+4)
if h3&64!=0{p=K
goto i
}
pV= *_i32(a,uint32(H))
h4=pV-1
*_i32(a,uint32(H))=h4
if h4!=0{p=K
goto i
}
if h3&128!=0{goto c3
}
Fn11415(m,H)
a=m.M
pW=m.ExcPending
if pW!=0{goto a
}
p=K
goto i
cW:base.MemoryCopy(m,hM,hL,a0)
goto cX
cY:base.MemoryCopy(m,c8,hL,a1)
goto cZ
c0:u=c+256
an= *_i32(a,uint32(l1))
pq= *_i32(a,uint32(l1)+8)
c9= *_i32(a,uint32(u)+4)
if c9==0{goto n
}
da= *_i32(a,uint32(u))
if da==0{goto n
}
if uint32(c9-1)<uint32(da+an){goto n
}
pr= *_i32(a,uint32(u)+8)
db=da
dc=pr
aq:if an!=0{goto c4
}
c5:pu= *_i32(a,uint32(u)+8)
pv= *_i32(a,uint32(u))
pw=0
*_u8(a,uint32(pu+pv+an))=uint8(pw)
px= *_i32(a,uint32(u))
*_i32(a,uint32(u))=px+an
v=c+256
bl=2
dd= *_i32(a,uint32(v)+4)
if dd==0{goto o
}
de= *_i32(a,uint32(v))
if de==0{goto o
}
if uint32(dd-1)<uint32(bl+de){goto o
}
py= *_i32(a,uint32(v)+8)
df=py
dg=de
ar:base.MemoryCopy(m,df+dg,int32(9595562),bl)
pB= *_i32(a,uint32(v)+8)
pC= *_i32(a,uint32(v))
pD=0
*_u8(a,uint32(pB+pC+bl))=uint8(pD)
pE= *_i32(a,uint32(v))
*_i32(a,uint32(v))=pE+bl
w=c+256
ao= *_i32(a,uint32(U)+16)
dh= *_i32(a,uint32(w)+4)
if dh==0{goto p
}
di= *_i32(a,uint32(w))
if di==0{goto p
}
if uint32(dh-1)<uint32(ao+di){goto p
}
pF= *_i32(a,uint32(w)+8)
dj=pF
dk=di
as:if ao!=0{goto c6
}
c7:pI= *_i32(a,uint32(w)+8)
pJ= *_i32(a,uint32(w))
pK=0
*_u8(a,uint32(pI+pJ+ao))=uint8(pK)
pL= *_i32(a,uint32(w))
*_i32(a,uint32(w))=pL+ao
x=c+256
bo=2
dl= *_i32(a,uint32(x)+4)
if dl==0{goto q
}
dm= *_i32(a,uint32(x))
if dm==0{goto q
}
if uint32(dl-1)<uint32(bo+dm){goto q
}
pM= *_i32(a,uint32(x)+8)
dn=pM
do=dm
at:base.MemoryCopy(m,dn+do,int32(9165777),bo)
pP= *_i32(a,uint32(x)+8)
pQ= *_i32(a,uint32(x))
pR=0
*_u8(a,uint32(pP+pQ+bo))=uint8(pR)
pS= *_i32(a,uint32(x))
*_i32(a,uint32(x))=pS+bo
goto c1
n:ps= *_i32(a,uint32(u)+8)
hP=an+1024
bk=Fn38025(m,ps,c9+hP)
a=m.M
*_i32(a,uint32(u)+8)=bk
pt= *_i32(a,uint32(u)+4)
*_i32(a,uint32(u)+4)=pt+hP
hQ= *_i32(a,uint32(u))
if hQ!=0{db=hQ
dc=bk
goto aq
}
hR=0
*_u8(a,uint32(bk))=uint8(hR)
db=hR
dc=bk
goto aq
c4:base.MemoryCopy(m,db+dc,pq,an)
goto c5
o:pz= *_i32(a,uint32(v)+8)
hS=1026
bm=Fn38025(m,pz,dd+hS)
a=m.M
*_i32(a,uint32(v)+8)=bm
pA= *_i32(a,uint32(v)+4)
*_i32(a,uint32(v)+4)=pA+hS
hT= *_i32(a,uint32(v))
if hT!=0{df=bm
dg=hT
goto ar
}
hU=0
*_u8(a,uint32(bm))=uint8(hU)
df=bm
dg=hU
goto ar
p:pG= *_i32(a,uint32(w)+8)
hV=ao+1024
bn=Fn38025(m,pG,dh+hV)
a=m.M
*_i32(a,uint32(w)+8)=bn
pH= *_i32(a,uint32(w)+4)
*_i32(a,uint32(w)+4)=pH+hV
hW= *_i32(a,uint32(w))
if hW!=0{dj=bn
dk=hW
goto as
}
hX=0
*_u8(a,uint32(bn))=uint8(hX)
dj=bn
dk=hX
goto as
c6:base.MemoryCopy(m,dj+dk,U+20,ao)
goto c7
q:pN= *_i32(a,uint32(x)+8)
hY=1026
bp=Fn38025(m,pN,dl+hY)
a=m.M
*_i32(a,uint32(x)+8)=bp
pO= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=pO+hY
hZ= *_i32(a,uint32(x))
if hZ!=0{dn=bp
do=hZ
goto at
}
h0=0
*_u8(a,uint32(bp))=uint8(h0)
dn=bp
do=h0
goto at
c2:Fn38023(m,U)
a=m.M
goto m
c3:Fn38023(m,H)
a=m.M
p=K
goto i
cC:base.MemoryCopy(m,dq,dp,a2)
goto cD
cE:y=c+256
ap= *_i32(a,uint32(l1))
p0= *_i32(a,uint32(l1)+8)
dr= *_i32(a,uint32(y)+4)
if dr==0{goto r
}
ds= *_i32(a,uint32(y))
if ds==0{goto r
}
if uint32(dr-1)<uint32(ds+ap){goto r
}
p1= *_i32(a,uint32(y)+8)
dt=ds
du=p1
au:if ap!=0{goto c8
}
c9:p4= *_i32(a,uint32(y)+8)
p5= *_i32(a,uint32(y))
p6=0
*_u8(a,uint32(p4+p5+ap))=uint8(p6)
p7= *_i32(a,uint32(y))
*_i32(a,uint32(y))=p7+ap
z=c+256
p8=91
dv= *_i32(a,uint32(z)+4)
if dv==0{goto s
}
dw= *_i32(a,uint32(z))
if dw==0{goto s
}
ia=1
if uint32(dv-ia)<uint32(dw+ia){goto s
}
p9= *_i32(a,uint32(z)+8)
dx=p9
dy=dw
av: *_u8(a,uint32(dx+dy))=uint8(p8)
qc= *_i32(a,uint32(z)+8)
qd= *_i32(a,uint32(z))
ie=1
qe=0
*_u8(a,uint32(qc+qd+ie))=uint8(qe)
qf= *_i32(a,uint32(z))
*_i32(a,uint32(z))=qf+ie
A=c+256
aq= *_i32(a,uint32(P))
qg= *_i32(a,uint32(P)+8)
dz= *_i32(a,uint32(A)+4)
if dz==0{goto t
}
dA= *_i32(a,uint32(A))
if dA==0{goto t
}
if uint32(dz-1)<uint32(dA+aq){goto t
}
qh= *_i32(a,uint32(A)+8)
dB=dA
dC=qh
aw:if aq!=0{goto da
}
db:qk= *_i32(a,uint32(A)+8)
ql= *_i32(a,uint32(A))
qm=0
*_u8(a,uint32(qk+ql+aq))=uint8(qm)
qn= *_i32(a,uint32(A))
*_i32(a,uint32(A))=qn+aq
B=c+256
qo=93
dD= *_i32(a,uint32(B)+4)
if dD==0{goto u
}
dE= *_i32(a,uint32(B))
if dE==0{goto u
}
ij=1
if uint32(dD-ij)<uint32(dE+ij){goto u
}
qp= *_i32(a,uint32(B)+8)
dF=qp
dG=dE
ax: *_u8(a,uint32(dF+dG))=uint8(qo)
qs= *_i32(a,uint32(B)+8)
qt= *_i32(a,uint32(B))
in=1
qu=0
*_u8(a,uint32(qs+qt+in))=uint8(qu)
qv= *_i32(a,uint32(B))
*_i32(a,uint32(B))=qv+in
goto cF
r:p2= *_i32(a,uint32(y)+8)
h7=ap+1024
bq=Fn38025(m,p2,dr+h7)
a=m.M
*_i32(a,uint32(y)+8)=bq
p3= *_i32(a,uint32(y)+4)
*_i32(a,uint32(y)+4)=p3+h7
h8= *_i32(a,uint32(y))
if h8!=0{dt=h8
du=bq
goto au
}
h9=0
*_u8(a,uint32(bq))=uint8(h9)
dt=h9
du=bq
goto au
c8:base.MemoryCopy(m,dt+du,p0,ap)
goto c9
s:qa= *_i32(a,uint32(z)+8)
ib=1025
br=Fn38025(m,qa,dv+ib)
a=m.M
*_i32(a,uint32(z)+8)=br
qb= *_i32(a,uint32(z)+4)
*_i32(a,uint32(z)+4)=qb+ib
ic= *_i32(a,uint32(z))
if ic!=0{dx=br
dy=ic
goto av
}
id=0
*_u8(a,uint32(br))=uint8(id)
dx=br
dy=id
goto av
t:qi= *_i32(a,uint32(A)+8)
ig=aq+1024
bs=Fn38025(m,qi,dz+ig)
a=m.M
*_i32(a,uint32(A)+8)=bs
qj= *_i32(a,uint32(A)+4)
*_i32(a,uint32(A)+4)=qj+ig
ih= *_i32(a,uint32(A))
if ih!=0{dB=ih
dC=bs
goto aw
}
ii=0
*_u8(a,uint32(bs))=uint8(ii)
dB=ii
dC=bs
goto aw
da:base.MemoryCopy(m,dB+dC,qg,aq)
goto db
u:qq= *_i32(a,uint32(B)+8)
ik=1025
bt=Fn38025(m,qq,dD+ik)
a=m.M
*_i32(a,uint32(B)+8)=bt
qr= *_i32(a,uint32(B)+4)
*_i32(a,uint32(B)+4)=qr+ik
il= *_i32(a,uint32(B))
if il!=0{dF=bt
dG=il
goto ax
}
im=0
*_u8(a,uint32(bt))=uint8(im)
dF=bt
dG=im
goto ax
cG:bu=c+256
goto cH
j: *_i32(a,uint32(l3)+20)=1
goto c
cL:qF= *_i32(a,uint32(bv))
qG= *_i32(a,uint32(qF)+16)
iB= *_i32(a,uint32(qG)+4)
iC= *_i32(a,uint32(iB)+16)
if iC==0{goto c
}
dK=iB+20
iD=iC
dc:qH=int32(*_i8(a,uint32(dK)))
if qH<=31{goto j
}
iE=1
iF=iD-iE
if iF!=0{dK=dK+iE
iD=iF
goto dc
}
goto c
cK:iw= *_i32(a,uint32(bv))
ix= *_i32(a,uint32(iw)+16)
if ix==0{goto c
}
dJ=iw+20
iy=ix
dd:qE=int32(*_i8(a,uint32(dJ)))
if qE<32{goto j
}
iz=1
iA=iy-iz
if iA!=0{dJ=dJ+iz
iy=iA
goto dd
}
goto c
v:qQ=Fn9988(m,iH,dL)
a=m.M
qR= *_i32(a,uint32(p))
Fn9991(m,G,iG,4,qQ,qR,1)
a=m.M
goto cO
cM:iH= *_i32(a,uint32(p)+8)
dL= *_i32(a,uint32(p))
if dL==0{goto v
}
dM=iH
iI=dL
de:qK=int32(*_i8(a,uint32(dM)))
if 31<qK{goto df
}
qL= *_i32(a,uint32(l3)+16)
if qL==0{goto v
}
goto cN
df:iJ=1
iK=iI-iJ
if iK!=0{dM=dM+iJ
iI=iK
goto de
}
goto v
cP:iN=8934155
a3=c+256
qT=m.G0
bx=qT-16
m.G0=bx
qU= *_i32(a,uint32(l3)+20)
if qU==0{goto dg
}
dh:iS=1
*_i32(a,uint32(l3)+20)=iS
dQ=Fn9992(m,iN)
a=m.M
iT=0
Fn9991(m,dQ,8857443,8,9393127,6,iT)
a=m.M
qX= *_i32(a,uint32(a3)+8)
qY= *_i32(a,uint32(a3))
qZ=Fn9871(m,qX,qY,bx+12)
a=m.M
q0= *_i32(a,uint32(bx)+12)
Fn9996(m,dQ,qZ,q0,iS,iT)
a=m.M
Fn9994(m,G,dQ)
a=m.M
di:m.G0=bx+16
goto cQ
w:q1=Fn9988(m,iO,dO)
a=m.M
q2= *_i32(a,uint32(a3))
Fn9991(m,G,iN,8,q1,q2,1)
a=m.M
goto di
dg:iO= *_i32(a,uint32(a3)+8)
dO= *_i32(a,uint32(a3))
if dO==0{goto w
}
dP=iO
iP=dO
dj:qV=int32(*_i8(a,uint32(dP)))
if 31<qV{goto dk
}
qW= *_i32(a,uint32(l3)+16)
if qW==0{goto w
}
goto dh
dk:iQ=1
iR=iP-iQ
if iR!=0{dP=dP+iQ
iP=iR
goto dj
}
goto w
cS:Fn38023(m,iV)
a=m.M
goto cT
cU:iX= *_i32(a,uint32(p)+8)
if iX!=0{goto dl
}
dm:Fn38023(m,p)
a=m.M
goto cV
dl:Fn38023(m,iX)
a=m.M
goto dm
cs: *_i32(a,uint32(F)+4)=i0& -97
goto ct
g:s=Fn11440(m)
a=m.M
rQ=m.ExcPending
if rQ!=0{goto a
}
Fn13253(m,s,128,7681,0)
a=m.M
rR=m.ExcPending
if rR!=0{goto a
}
bE=Q+104
jv= *_i32(a,uint32(bE)+4)
if jv&96==0{goto dn
}
do:Fn13581(m,Q)
a=m.M
rS=m.ExcPending
if rS!=0{goto a
}
jw= *_i32(a,uint32(Q)+124)
if jw!=0{goto dp
}
dq:jC= *_i32(a,uint32(bE)+4)
if jC&96==32{goto dr
}
ds:q=Fn9962(m,o,0)
a=m.M
r5=m.ExcPending
if r5!=0{goto a
}
if q!=0{goto dt
}
du:jW=0
ay=Fn38022(m,20)
a=m.M
*_i32(a,uint32(ay)+4)=4
*_i32(a,uint32(ay))=8922776
sF=Fn9952(m,8522623,6)
a=m.M
*_i32(a,uint32(ay)+16)=jW
*_i32(a,uint32(ay)+12)=jW
*_i32(a,uint32(ay)+8)=sF
el=l2+8
dv:jX= *_i32(a,uint32(el))
if jX!=0{el=jX+12
goto dv
}
*_i32(a,uint32(el))=ay
sG= *_i32(a,uint32(o))
sH= *_i32(a,uint32(sG))
sI= *_i32(a,uint32(sH)+16)
sJ=int32(*_u8(a,uint32(sI)+19))
if sJ&16==0{goto ay
}
jY= *_i32(a,uint32(l2)+8)
if jY!=0{goto dw
}
dx:g=0
dy:if g!=0{goto dz
}
j9=0
aA=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aA)+4)=5
*_i32(a,uint32(aA))=8516106
s2=Fn9952(m,8769402,4)
a=m.M
*_i32(a,uint32(aA)+16)=j9
*_i32(a,uint32(aA)+12)=j9
*_i32(a,uint32(aA)+8)=s2
eu=l2+8
dA:ka= *_i32(a,uint32(eu))
if ka!=0{eu=ka+12
goto dA
}
*_i32(a,uint32(eu))=aA
ay:s3= *_i32(a,uint32(o))
s4= *_i32(a,uint32(s3))
bO= *_i32(a,uint32(s4)+16)
aB= *(*int32)(unsafe.Add(a,_consts[42]))
if bO!=aB{goto dB
}
dC:kh= *_i32(a,uint32(l2)+8)
if kh!=0{goto dD
}
dE:h=0
dF:if h!=0{goto dG
}
ks=0
aD=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aD)+4)=5
*_i32(a,uint32(aD))=8516106
tp=Fn9952(m,8910294,7)
a=m.M
*_i32(a,uint32(aD)+16)=ks
*_i32(a,uint32(aD)+12)=ks
*_i32(a,uint32(aD)+8)=tp
eF=l2+8
dH:kt= *_i32(a,uint32(eF))
if kt!=0{eF=kt+12
goto dH
}
*_i32(a,uint32(eF))=aD
az:eG=dV+20
*_i32(a,uint32(c)+264)=eG
tq= *_i32(a,uint32(dV)+16)
*_i32(a,uint32(c)+256)=tq
ku=8933788
a5=c+256
tr=m.G0
bU=tr-16
m.G0=bU
ts= *_i32(a,uint32(l3)+20)
if ts==0{goto dI
}
dJ:kz=1
*_i32(a,uint32(l3)+20)=kz
eJ=Fn9992(m,ku)
a=m.M
kA=0
Fn9991(m,eJ,8857443,8,9393127,6,kA)
a=m.M
tv= *_i32(a,uint32(a5)+8)
tw= *_i32(a,uint32(a5))
tx=Fn9871(m,tv,tw,bU+12)
a=m.M
ty= *_i32(a,uint32(bU)+12)
Fn9996(m,eJ,tx,ty,kz,kA)
a=m.M
Fn9994(m,l2,eJ)
a=m.M
dK:m.G0=bU+16
tB= *_i32(a,uint32(s)+24)
if tB!=0{goto dL
}
kB=9436744
dM:kC=0
aE=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aE)+4)=8
*_i32(a,uint32(aE))=8761207
tC=Fn9952(m,kB,1)
a=m.M
*_i32(a,uint32(aE)+16)=kC
*_i32(a,uint32(aE)+12)=kC
*_i32(a,uint32(aE)+8)=tC
eK=l2+8
dN:kD= *_i32(a,uint32(eK))
if kD!=0{eK=kD+12
goto dN
}
*_i32(a,uint32(eK))=aE
if q!=0{goto dO
}
dP:tE= *_i32(a,uint32(s)+24)
*_i32(a,uint32(c)+192)=tE
eL=Fn9949(m,9106399,c+192)
a=m.M
tF=m.ExcPending
if tF!=0{goto a
}
tG=Fn37997(m,eL)
a=m.M
kE=0
aF=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aF)+4)=11
*_i32(a,uint32(aF))=8761160
tH=Fn9952(m,eL,tG)
a=m.M
*_i32(a,uint32(aF)+16)=kE
*_i32(a,uint32(aF)+12)=kE
*_i32(a,uint32(aF)+8)=tH
Fn38023(m,eL)
a=m.M
eM=l2+8
dQ:kF= *_i32(a,uint32(eM))
if kF!=0{eM=kF+12
goto dQ
}
*_i32(a,uint32(eM))=aF
tI= *_i32(a,uint32(l3)+8)
if tI<=l4{goto x
}
kG=4
kH=l4<<(uint(kG)%32)
tJ= *_i32(a,uint32(l3)+28)
tK= *_i32(a,uint32(kH+tJ))
*_i32(a,uint32(c)+176)=tK
eN=Fn9949(m,9106399,c+176)
a=m.M
tL=m.ExcPending
if tL!=0{goto a
}
tM=Fn37997(m,eN)
a=m.M
kI=0
aG=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aG)+4)=kG
*_i32(a,uint32(aG))=8965957
tN=Fn9952(m,eN,tM)
a=m.M
*_i32(a,uint32(aG)+16)=kI
*_i32(a,uint32(aG)+12)=kI
*_i32(a,uint32(aG)+8)=tN
Fn38023(m,eN)
a=m.M
eO=l2+8
dR:kJ= *_i32(a,uint32(eO))
if kJ!=0{eO=kJ+12
goto dR
}
*_i32(a,uint32(eO))=aG
tO= *_i32(a,uint32(l3))
*_i32(a,uint32(c)+160)=tO
eP=Fn9949(m,9106399,c+160)
a=m.M
tP=m.ExcPending
if tP!=0{goto a
}
tQ=Fn37997(m,eP)
a=m.M
kK=0
aH=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aH)+4)=8
*_i32(a,uint32(aH))=8869618
tR=Fn9952(m,eP,tQ)
a=m.M
*_i32(a,uint32(aH)+16)=kK
*_i32(a,uint32(aH)+12)=kK
*_i32(a,uint32(aH)+8)=tR
Fn38023(m,eP)
a=m.M
eQ=l2+8
dS:kL= *_i32(a,uint32(eQ))
if kL!=0{eQ=kL+12
goto dS
}
*_i32(a,uint32(eQ))=aH
bV= *_i32(a,uint32(l3)+28)
eR=bV+kH
kM=0
*_i32(a,uint32(eR)+4)=kM
if l4==kM{goto dT
}
*_i32(a,uint32(eR)+8)=0
tS= *_i32(a,uint32(l3))
kP=eR
kQ=tS
dU: *_i32(a,uint32(kP)+12)=kQ
kR= *_i32(a,uint32(s)+4)
if kR&96==0{goto dV
}
dW:kS= *_i32(a,uint32(s)+20)
if kS!=0{goto dX
}
dY:nL= *_i32(a,uint32(s)+4)
if nL&96==32{goto dZ
}
x:Fn13313(m,s)
a=m.M
x8=m.ExcPending
if x8!=0{goto a
}
Fn11459(m,s)
a=m.M
x9=m.ExcPending
if x9!=0{goto a
}
if q==0{goto b
}
ya=int32(*_u8(a,uint32(q)+4))
if ya&64!=0{goto b
}
yb= *_i32(a,uint32(q))
nM=yb-1
*_i32(a,uint32(q))=nM
if nM!=0{goto b
}
Fn13315(m,q)
a=m.M
yc=m.ExcPending
if yc!=0{goto a
}
goto b
d0:jt=0
aw=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aw)+4)=5
*_i32(a,uint32(aw))=8516106
rP=Fn9952(m,8392096,10)
a=m.M
*_i32(a,uint32(aw)+16)=jt
*_i32(a,uint32(aw)+12)=jt
*_i32(a,uint32(aw)+8)=rP
ef=l2+8
d1:ju= *_i32(a,uint32(ef))
if ju!=0{ef=ju+12
goto d1
}
*_i32(a,uint32(ef))=aw
goto g
bI:i3= *_i32(a,uint32(l2)+8)
if i3!=0{goto d2
}
d3:e=0
d4:if e==0{goto d0
}
rg=32
dX= *_i32(a,uint32(e)+4)
if dX==0{goto y
}
dY= *_i32(a,uint32(e))
if dY==0{goto y
}
i5=1
if uint32(dX-i5)<uint32(dY+i5){goto y
}
rh= *_i32(a,uint32(e)+8)
dZ=rh
d0=dY
aA: *_u8(a,uint32(dZ+d0))=uint8(rg)
rk= *_i32(a,uint32(e)+8)
rl= *_i32(a,uint32(e))
i9=1
rm=0
*_u8(a,uint32(rk+rl+i9))=uint8(rm)
rn= *_i32(a,uint32(e))
*_i32(a,uint32(e))=rn+i9
ja=8392096
as=Fn37997(m,ja)
a=m.M
d1= *_i32(a,uint32(e)+4)
if d1==0{goto z
}
d2= *_i32(a,uint32(e))
if d2==0{goto z
}
if uint32(d1-1)<uint32(as+d2){goto z
}
ro= *_i32(a,uint32(e)+8)
d3=ro
d4=d2
aB:if as!=0{goto d5
}
d6:rr= *_i32(a,uint32(e)+8)
rs= *_i32(a,uint32(e))
rt=0
*_u8(a,uint32(rr+rs+as))=uint8(rt)
ru= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ru+as
goto g
d2:by=i3
d7:rd= *_i32(a,uint32(by))
re=Fn37990(m,rd,8516106)
a=m.M
if re==0{goto d8
}
i4= *_i32(a,uint32(by)+12)
if i4!=0{by=i4
goto d7
}
goto d3
d8:rf= *_i32(a,uint32(by)+8)
e=rf
goto d4
y:ri= *_i32(a,uint32(e)+8)
i6=1025
bz=Fn38025(m,ri,dX+i6)
a=m.M
*_i32(a,uint32(e)+8)=bz
rj= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=rj+i6
i7= *_i32(a,uint32(e))
if i7!=0{dZ=bz
d0=i7
goto aA
}
i8=0
*_u8(a,uint32(bz))=uint8(i8)
dZ=bz
d0=i8
goto aA
z:rp= *_i32(a,uint32(e)+8)
jb=as+1024
bA=Fn38025(m,rp,d1+jb)
a=m.M
*_i32(a,uint32(e)+8)=bA
rq= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=rq+jb
jc= *_i32(a,uint32(e))
if jc!=0{d3=bA
d4=jc
goto aB
}
jd=0
*_u8(a,uint32(bA))=uint8(jd)
d3=bA
d4=jd
goto aB
d5:base.MemoryCopy(m,d3+d4,ja,as)
goto d6
bK:bB=jg
d9:rw= *_i32(a,uint32(bB))
rx=Fn37990(m,rw,8516106)
a=m.M
if rx==0{goto ea
}
jh= *_i32(a,uint32(bB)+12)
if jh!=0{bB=jh
goto d9
}
goto bL
ea:ry= *_i32(a,uint32(bB)+8)
f=ry
goto bM
bN:rz=32
d6= *_i32(a,uint32(f)+4)
if d6==0{goto A
}
d7= *_i32(a,uint32(f))
if d7==0{goto A
}
ji=1
if uint32(d6-ji)<uint32(d7+ji){goto A
}
rA= *_i32(a,uint32(f)+8)
d8=rA
d9=d7
aC: *_u8(a,uint32(d8+d9))=uint8(rz)
rD= *_i32(a,uint32(f)+8)
rE= *_i32(a,uint32(f))
jm=1
rF=0
*_u8(a,uint32(rD+rE+jm))=uint8(rF)
rG= *_i32(a,uint32(f))
*_i32(a,uint32(f))=rG+jm
jn=8455008
au=Fn37997(m,jn)
a=m.M
ea= *_i32(a,uint32(f)+4)
if ea==0{goto B
}
eb= *_i32(a,uint32(f))
if eb==0{goto B
}
if uint32(ea-1)<uint32(au+eb){goto B
}
rH= *_i32(a,uint32(f)+8)
ec=rH
ed=eb
aD:if au!=0{goto eb
}
ec:rK= *_i32(a,uint32(f)+8)
rL= *_i32(a,uint32(f))
rM=0
*_u8(a,uint32(rK+rL+au))=uint8(rM)
rN= *_i32(a,uint32(f))
*_i32(a,uint32(f))=rN+au
goto b
A:rB= *_i32(a,uint32(f)+8)
jj=1025
bC=Fn38025(m,rB,d6+jj)
a=m.M
*_i32(a,uint32(f)+8)=bC
rC= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=rC+jj
jk= *_i32(a,uint32(f))
if jk!=0{d8=bC
d9=jk
goto aC
}
jl=0
*_u8(a,uint32(bC))=uint8(jl)
d8=bC
d9=jl
goto aC
B:rI= *_i32(a,uint32(f)+8)
jo=au+1024
bD=Fn38025(m,rI,ea+jo)
a=m.M
*_i32(a,uint32(f)+8)=bD
rJ= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=rJ+jo
jp= *_i32(a,uint32(f))
if jp!=0{ec=bD
ed=jp
goto aD
}
jq=0
*_u8(a,uint32(bD))=uint8(jq)
ec=bD
ed=jq
goto aD
eb:base.MemoryCopy(m,ec+ed,jn,au)
goto ec
dn: *_i32(a,uint32(bE)+4)=jv|32
goto do
dp:rT= *_i32(a,uint32(Q)+112)
rU= *_i32(a,uint32(Q)+120)
bF=rU
jx=jw
ed:rV=int32(*_u8(a,uint32(bF+8)))
if rV==0{goto aE
}
eg= *_i32(a,uint32(bF))
rW=int32(*_u8(a,uint32(eg)+4))
if rW&16==0{goto aE
}
rX= *_i32(a,uint32(o))
rY= *_i32(a,uint32(rX))
ax=Fn38022(m,32)
a=m.M
jy=1
*_u8(a,uint32(ax))=uint8(jy)
eh= *_i32(a,uint32(Q)+40)
if eh&jy!=0{goto ee
}
jz=eh
ef: *_i32(a,uint32(ax)+28)=rY
jA= *_i32(a,uint32(eg)+8)
*_i32(a,uint32(ax)+4)=jA+20
r1= *_i32(a,uint32(jA)+16)
*_i32(a,uint32(ax)+8)=r1
r2= *_i32(a,uint32(eg))
*_i32(a,uint32(ax)+24)=jz+r2<<4
*_i32(a,uint32(c)+264)=13
*_i32(a,uint32(c)+256)=ax
r3=Fn13301(m,s,c+256)
a=m.M
r4=m.ExcPending
if r4!=0{goto a
}
aE:jB=jx-1
if jB!=0{bF=bF+(32-rT<<2&16)
jx=jB
goto ed
}
goto dq
ee:rZ= *(*int32)(unsafe.Add(a,_consts[36]))
r0= *_i32(a,uint32(rZ+eh))
jz=r0
goto ef
dr: *_i32(a,uint32(bE)+4)=jC& -97
goto ds
dt:jD= *_i32(a,uint32(q)+4)
if jD&96==0{goto eg
}
eh:jE= *_i32(a,uint32(q)+20)
if jE!=0{goto ei
}
ej:jV= *_i32(a,uint32(q)+4)
if jV&96==32{goto ek
}
el:goto du
eg: *_i32(a,uint32(q)+4)=jD|32
goto eh
ei:r6= *_i32(a,uint32(q)+16)
L=r6
jF=0
bG=cA
jG=jE
em:r7=int32(*_u8(a,uint32(q)+8))
if r7&4!=0{goto en
}
r8= *_i32(a,uint32(L)+24)
yv= *_i64(a,uint32(L)+16)
r9=int32(*_u8(a,uint32(L)+8))
if r9!=12{goto eo
}
sa= *_i32(a,uint32(L))
jH=sa
ep:R=r8
jI=bG
ei=jH
nZ=yv
jJ=L+32
eq:sb=int32(*_u8(a,uint32(ei)+8))
if sb==0{goto aF
}
ej=0
sc=int32(*_u8(a,uint32(Q)))
if sc==1{bK=ej
goto C
}
if R==0{bK=ej
goto C
}
sd=Fn11837(m,R,c+256,c+284,c+280)
a=m.M
se=m.ExcPending
if se!=0{goto a
}
sf= *_i32(a,uint32(c)+284)
sg= *_i32(a,uint32(c)+280)
sh= *(*int32)(unsafe.Add(a,_consts[43]))
N=m.T0[sh].(func(*base.Module,int32,int32,int32)int32)(m,sf,sg,0)
a=m.M
si=m.ExcPending
if si!=0{goto a
}
sj= *_i32(a,uint32(o))
sk= *_i32(a,uint32(sj))
bH= *_i32(a,uint32(sk)+16)
sl=m.G0
jK=sl-16
m.G0=jK
sm= *_i32(a,uint32(bH)+128)
if sm!=0{goto er
}
es:jM=0
sn=int32(*_u8(a,uint32(N)+20))
if sn!=0{S=jM
goto e
}
so= *_i32(a,uint32(N)+16)
if so==0{S=jM
goto e
}
S= -1
e:m.G0=jK+16
jP= *_i32(a,uint32(N)+4)
if jP&64!=0{goto D
}
sv= *_i32(a,uint32(N))
jQ=sv-1
*_i32(a,uint32(N))=jQ
if jQ!=0{goto D
}
if jP&128!=0{goto et
}
Fn11415(m,N)
a=m.M
sw=m.ExcPending
if sw!=0{goto a
}
D:if 4294967294<=uint32(S-1){bK=ej
goto C
}
jR= *_i32(a,uint32(S)+4)
if jR&512!=0{goto aF
}
bK=int32(uint32(jR)>>6)&2
C:sx= *_i32(a,uint32(o))
sy= *_i32(a,uint32(sx))
ek=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(32)))
D=Fn38022(m,ek)
a=m.M
if D==0{goto E
}
sz=int32(*_u8(a,uint32(D-4)))
if sz&3==0{goto E
}
if ek==0{goto E
}
base.MemoryFill(m,D,int32(0),ek)
E: *_i32(a,uint32(D)+28)=sy
*_i32(a,uint32(D)+24)=ei
*_u8(a,uint32(D))=uint8(bK)
if R!=0{goto eu
}
*_i64(a,uint32(c)+208)=nZ
jS=Fn9949(m,9012999,c+208)
a=m.M
sB=m.ExcPending
if sB!=0{goto a
}
*_i32(a,uint32(D)+4)=jS
sC=Fn37997(m,jS)
a=m.M
jT=sC
ev: *_i32(a,uint32(D)+8)=jT
*_i32(a,uint32(c)+264)=13
*_i32(a,uint32(c)+256)=D
sD=Fn13301(m,s,c+256)
a=m.M
sE=m.ExcPending
if sE!=0{goto a
}
aF:jU=jG-1
if jU!=0{L=jJ
jF=R
bG=jI
jG=jU
goto em
}
goto ej
en:R=jF
jI=bG+1
ei=L
nZ=base.I64_extend_i32_u(bG)
jJ=L+16
goto eq
eo:jH=L
goto ep
ew:a4= *_i32(a,uint32(jL))
bI= *_i32(a,uint32(a4)+4)
if bI&14==0{goto F
}
jN= *(*int32)(unsafe.Add(a,_consts[37]))
if jN==0{goto ex
}
bJ=jN
ey:sq= *_i32(a,uint32(a4)+20)
if sq==bJ{goto F
}
if bI&8!=0{goto ez
}
eA:if bI&4!=0{goto eB
}
ss= *_i32(a,uint32(a4)+32)
st= *_i32(a,uint32(ss)+20)
su=Fn13547(m,st,bJ)
a=m.M
if su==0{goto aG
}
F:S=a4
goto e
er:jL=Fn13325(m,bH+104,N)
a=m.M
if jL!=0{goto ew
}
goto es
aG:S= -1
goto e
ex:sp=Fn12017(m)
a=m.M
bJ=sp
goto ey
ez:jO=Fn13546(m,bJ,bH,N)
a=m.M
if jO!=0{goto eC
}
if bI&1!=0{goto F
}
goto eA
eC:S=jO
goto e
eB:sr= *_i32(a,uint32(a4)+20)
if sr!=bH{S=0
goto e
}
goto aG
et:Fn38023(m,N)
a=m.M
goto D
eu: *_i32(a,uint32(D)+4)=R+20
yw= *_i64(a,uint32(R)+8)
*_i64(a,uint32(D)+16)=yw
sA= *_i32(a,uint32(R)+16)
jT=sA
goto ev
ek: *_i32(a,uint32(q)+4)=jV& -97
goto el
dw:bL=jY
eD:sK= *_i32(a,uint32(bL))
sL=Fn37990(m,sK,8516106)
a=m.M
if sL==0{goto eE
}
jZ= *_i32(a,uint32(bL)+12)
if jZ!=0{bL=jZ
goto eD
}
goto dx
eE:sM= *_i32(a,uint32(bL)+8)
g=sM
goto dy
dz:sN=32
em= *_i32(a,uint32(g)+4)
if em==0{goto G
}
en= *_i32(a,uint32(g))
if en==0{goto G
}
j0=1
if uint32(em-j0)<uint32(en+j0){goto G
}
sO= *_i32(a,uint32(g)+8)
eo=sO
ep=en
aH: *_u8(a,uint32(eo+ep))=uint8(sN)
sR= *_i32(a,uint32(g)+8)
sS= *_i32(a,uint32(g))
j4=1
sT=0
*_u8(a,uint32(sR+sS+j4))=uint8(sT)
sU= *_i32(a,uint32(g))
*_i32(a,uint32(g))=sU+j4
j5=8769402
az=Fn37997(m,j5)
a=m.M
eq= *_i32(a,uint32(g)+4)
if eq==0{goto H
}
er= *_i32(a,uint32(g))
if er==0{goto H
}
if uint32(eq-1)<uint32(az+er){goto H
}
sV= *_i32(a,uint32(g)+8)
es=sV
et=er
aI:if az!=0{goto eF
}
eG:sY= *_i32(a,uint32(g)+8)
sZ= *_i32(a,uint32(g))
s0=0
*_u8(a,uint32(sY+sZ+az))=uint8(s0)
s1= *_i32(a,uint32(g))
*_i32(a,uint32(g))=s1+az
goto ay
G:sP= *_i32(a,uint32(g)+8)
j1=1025
bM=Fn38025(m,sP,em+j1)
a=m.M
*_i32(a,uint32(g)+8)=bM
sQ= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=sQ+j1
j2= *_i32(a,uint32(g))
if j2!=0{eo=bM
ep=j2
goto aH
}
j3=0
*_u8(a,uint32(bM))=uint8(j3)
eo=bM
ep=j3
goto aH
H:sW= *_i32(a,uint32(g)+8)
j6=az+1024
bN=Fn38025(m,sW,eq+j6)
a=m.M
*_i32(a,uint32(g)+8)=bN
sX= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=sX+j6
j7= *_i32(a,uint32(g))
if j7!=0{es=bN
et=j7
goto aI
}
j8=0
*_u8(a,uint32(bN))=uint8(j8)
es=bN
et=j8
goto aI
eF:base.MemoryCopy(m,es+et,j5,az)
goto eG
dB:s5=int32(*_u8(a,uint32(aB)+16))
if s5&1!=0{goto eH
}
ke=bO
eI:bP= *_i32(a,uint32(ke)+8)
kf=base.B2i32(bP==aB)
if bP==aB{bQ=kf
goto I
}
if bP!=0{ke=bP
goto eI
}
bQ=kf
I:kg=bQ
eJ:if kg==0{goto az
}
goto dC
eH:kb= *_i32(a,uint32(bO)+312)
if kb==0{goto eK
}
s6= *_i32(a,uint32(bO)+328)
ev=s6
ew=kb-1
eL:kc= *_i32(a,uint32(ev))
kd=base.B2i32(kc==aB)
if kc==aB{bQ=kd
goto I
}
if ew!=0{ev=ev+4
ew=ew-1
goto eL
}
bQ=kd
goto I
eK:kg=0
goto eJ
dD:bR=kh
eM:s7= *_i32(a,uint32(bR))
s8=Fn37990(m,s7,8516106)
a=m.M
if s8==0{goto eN
}
ki= *_i32(a,uint32(bR)+12)
if ki!=0{bR=ki
goto eM
}
goto dE
eN:s9= *_i32(a,uint32(bR)+8)
h=s9
goto dF
dG:ta=32
ex= *_i32(a,uint32(h)+4)
if ex==0{goto J
}
ey= *_i32(a,uint32(h))
if ey==0{goto J
}
kj=1
if uint32(ex-kj)<uint32(ey+kj){goto J
}
tb= *_i32(a,uint32(h)+8)
ez=tb
eA=ey
aJ: *_u8(a,uint32(ez+eA))=uint8(ta)
te= *_i32(a,uint32(h)+8)
tf= *_i32(a,uint32(h))
kn=1
tg=0
*_u8(a,uint32(te+tf+kn))=uint8(tg)
th= *_i32(a,uint32(h))
*_i32(a,uint32(h))=th+kn
ko=8910294
aC=Fn37997(m,ko)
a=m.M
eB= *_i32(a,uint32(h)+4)
if eB==0{goto K
}
eC= *_i32(a,uint32(h))
if eC==0{goto K
}
if uint32(eB-1)<uint32(aC+eC){goto K
}
ti= *_i32(a,uint32(h)+8)
eD=ti
eE=eC
aK:if aC!=0{goto eO
}
eP:tl= *_i32(a,uint32(h)+8)
tm= *_i32(a,uint32(h))
tn=0
*_u8(a,uint32(tl+tm+aC))=uint8(tn)
to= *_i32(a,uint32(h))
*_i32(a,uint32(h))=to+aC
goto az
J:tc= *_i32(a,uint32(h)+8)
kk=1025
bS=Fn38025(m,tc,ex+kk)
a=m.M
*_i32(a,uint32(h)+8)=bS
td= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=td+kk
kl= *_i32(a,uint32(h))
if kl!=0{ez=bS
eA=kl
goto aJ
}
km=0
*_u8(a,uint32(bS))=uint8(km)
ez=bS
eA=km
goto aJ
K:tj= *_i32(a,uint32(h)+8)
kp=aC+1024
bT=Fn38025(m,tj,eB+kp)
a=m.M
*_i32(a,uint32(h)+8)=bT
tk= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=tk+kp
kq= *_i32(a,uint32(h))
if kq!=0{eD=bT
eE=kq
goto aK
}
kr=0
*_u8(a,uint32(bT))=uint8(kr)
eD=bT
eE=kr
goto aK
eO:base.MemoryCopy(m,eD+eE,ko,aC)
goto eP
L:tz=Fn9988(m,kv,eH)
a=m.M
tA= *_i32(a,uint32(a5))
Fn9991(m,l2,ku,9,tz,tA,1)
a=m.M
goto dK
dI:kv= *_i32(a,uint32(a5)+8)
eH= *_i32(a,uint32(a5))
if eH==0{goto L
}
eI=kv
kw=eH
eQ:tt=int32(*_i8(a,uint32(eI)))
if 31<tt{goto eR
}
tu= *_i32(a,uint32(l3)+16)
if tu==0{goto L
}
goto dJ
eR:kx=1
ky=kw-kx
if ky!=0{eI=eI+kx
kw=ky
goto eQ
}
goto L
dL:kB=9426750
goto dM
dO:tD=int32(*_u8(a,uint32(q)+4))
if int32(uint32(tD&32)>>5)!=0{goto x
}
goto dP
dT:kN= *_i32(a,uint32(bV))
kO= *_i32(a,uint32(l3))
*_i32(a,uint32(bV)+8)=kN*kO
kP=bV
kQ=kO*(kN+1)
goto dU
dV: *_i32(a,uint32(s)+4)=kR|32
goto dW
dX:kT=l4+1
tT= *_i32(a,uint32(s)+16)
bW=tT
kU=kS
eS:tU=int32(*_u8(a,uint32(s)+8))
if tU&4!=0{goto eT
}
kV=32
eU:tV=int32(*_u8(a,uint32(bW)+8))
if tV!=0{goto eV
}
eW:nK=kU-1
if nK!=0{bW=bW+kV
kU=nK
goto eS
}
goto dY
eT:kV=16
goto eU
eV:eS= *_i32(a,uint32(l3)+28)
eT=l4<<4
eU=eS+eT
bX= *_i32(a,uint32(eU)+4)
tW= *_i32(a,uint32(eU)+8)
if bX<tW{gF=bX
gG=eS
goto aL
}
tX= *_i32(a,uint32(eU)+12)
if tX<=bX{gF=bX
gG=eS
goto aL
}
E= *_i32(a,uint32(bW))
l=Fn38022(m,24)
a=m.M
n0=0
*_i64(a,uint32(l)+4)=n0
*_i32(a,uint32(l))=8394058
*_i64(a,uint32(l)+12)=n0
*_i32(a,uint32(l)+20)=0
*_i32(a,uint32(l3)+20)=0
kW= *_i32(a,uint32(E)+4)
if kW!=0{goto eX
}
*_i32(a,uint32(c)+284)=9114399
yx= *_i64(a,uint32(E)+16)
*_i64(a,uint32(c)+144)=yx
lW=8939413
fP=Fn9949(m,9012999,c+144)
a=m.M
v5=m.ExcPending
if v5!=0{goto a
}
v6=0
a6=Fn37997(m,fP)
a=m.M
C=Fn38022(m,20)
a=m.M
*_u8(a,uint32(C)+16)=uint8(v6)
lX=1
*_i32(a,uint32(C)+12)=lX
lY=a6+lX
*_i32(a,uint32(C)+4)=lY
*_i32(a,uint32(C))=a6
fQ=Fn38022(m,lY)
a=m.M
*_i32(a,uint32(C)+8)=fQ
if a6!=0{goto eY
}
eZ:v7=0
*_u8(a,uint32(a6+fQ))=uint8(v7)
v8=m.G0
ch=v8-16
m.G0=ch
v9= *_i32(a,uint32(l3)+20)
if v9==0{goto e0
}
e1:l8=1
*_i32(a,uint32(l3)+20)=l8
fT=Fn9992(m,lW)
a=m.M
l9=0
Fn9991(m,fT,8857443,8,9393127,6,l9)
a=m.M
wc= *_i32(a,uint32(C)+8)
wd= *_i32(a,uint32(C))
we=Fn9871(m,wc,wd,ch+12)
a=m.M
wf= *_i32(a,uint32(ch)+12)
Fn9996(m,fT,we,wf,l8,l9)
a=m.M
Fn9994(m,l,fT)
a=m.M
e2:m.G0=ch+16
Fn38023(m,fP)
a=m.M
if l1==0{goto e3
}
wi=int32(*_u8(a,uint32(E)))
yy= *_i64(a,uint32(E)+16)
*_i64(a,uint32(c)+136)=yy
*_i32(a,uint32(c)+128)=l1
if wi&1!=0{goto e4
}
ma=9357935
e5: *_i32(a,uint32(c)+132)=ma
fU=Fn9949(m,9010592,c+128)
a=m.M
wj=m.ExcPending
if wj!=0{goto a
}
wk=0
a7=Fn37997(m,fU)
a=m.M
aO=Fn38022(m,20)
a=m.M
*_u8(a,uint32(aO)+16)=uint8(wk)
mb=1
*_i32(a,uint32(aO)+12)=mb
mc=a7+mb
*_i32(a,uint32(aO)+4)=mc
*_i32(a,uint32(aO))=a7
fV=Fn38022(m,mc)
a=m.M
*_i32(a,uint32(aO)+8)=fV
if a7!=0{goto e6
}
e7:wl=0
*_u8(a,uint32(a7+fV))=uint8(wl)
Fn38023(m,fU)
a=m.M
n=aO
r=C
aM:ci= *_i32(a,uint32(E)+24)
wm= *_i32(a,uint32(l3)+16)
if wm==0{goto d
}
wn= *_i32(a,uint32(l3)+20)
if wn!=0{goto d
}
if r==0{goto aN
}
md= *_i32(a,uint32(r))
if md==0{goto aN
}
wo= *_i32(a,uint32(r)+8)
fW=wo
me=md
e8:wp=int32(*_i8(a,uint32(fW)))
if wp<32{goto k
}
mf=1
mg=me-mf
if mg!=0{fW=fW+mf
me=mg
goto e8
}
aN:if n==0{goto aO
}
mh= *_i32(a,uint32(n))
if mh==0{goto aO
}
wq= *_i32(a,uint32(n)+8)
fX=wq
mi=mh
e9:wr=int32(*_i8(a,uint32(fX)))
if wr<32{goto k
}
mj=1
mk=mi-mj
if mk!=0{fX=fX+mj
mi=mk
goto e9
}
aO:if ci==0{goto d
}
ws=int32(*_u8(a,uint32(ci)+8))
switch ws-6{case 0:goto fa
default:case 2:goto fb
}
d:mv=8939413
wx=m.G0
cj=wx-16
m.G0=cj
wy= *_i32(a,uint32(l3)+20)
if wy==0{goto fc
}
fd:mA=1
*_i32(a,uint32(l3)+20)=mA
f2=Fn9992(m,mv)
a=m.M
mB=0
Fn9991(m,f2,8857443,8,9393127,6,mB)
a=m.M
wB= *_i32(a,uint32(r)+8)
wC= *_i32(a,uint32(r))
wD=Fn9871(m,wB,wC,cj+12)
a=m.M
wE= *_i32(a,uint32(cj)+12)
Fn9996(m,f2,wD,wE,mA,mB)
a=m.M
Fn9994(m,l,f2)
a=m.M
fe:m.G0=cj+16
if n!=0{goto ff
}
fg:wR=int32(*_u8(a,uint32(E)))
if wR&1==0{goto aP
}
mJ= *_i32(a,uint32(l)+8)
if mJ!=0{goto fh
}
fi:i=0
fj:if i!=0{goto fk
}
mU=0
aQ=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aQ)+4)=5
*_i32(a,uint32(aQ))=8516106
xa=Fn9952(m,9113645,6)
a=m.M
*_i32(a,uint32(aQ)+16)=mU
*_i32(a,uint32(aQ)+12)=mU
*_i32(a,uint32(aQ)+8)=xa
ge=l+8
fl:mV= *_i32(a,uint32(ge))
if mV!=0{ge=mV+12
goto fl
}
*_i32(a,uint32(ge))=aQ
aP:mW= *_i32(a,uint32(l)+8)
if mW!=0{goto fm
}
fn:j=0
fo:if j!=0{goto fp
}
m7= *_i32(a,uint32(c)+284)
xt=Fn37997(m,m7)
a=m.M
m8=0
aS=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aS)+4)=5
*_i32(a,uint32(aS))=8516106
xu=Fn9952(m,m7,xt)
a=m.M
*_i32(a,uint32(aS)+16)=m8
*_i32(a,uint32(aS)+12)=m8
*_i32(a,uint32(aS)+8)=xu
gn=l+8
fq:m9= *_i32(a,uint32(gn))
if m9!=0{gn=m9+12
goto fq
}
*_i32(a,uint32(gn))=aS
fr:xv=int32(*_u8(a,uint32(E)))
if xv&2==0{goto aQ
}
na= *_i32(a,uint32(l)+8)
if na!=0{goto fs
}
ft:k=0
fu:if k!=0{goto fv
}
nl=0
aU=Fn38022(m,20)
a=m.M
*_i32(a,uint32(aU)+4)=5
*_i32(a,uint32(aU))=8516106
xO=Fn9952(m,8407486,8)
a=m.M
*_i32(a,uint32(aU)+16)=nl
*_i32(a,uint32(aU)+12)=nl
*_i32(a,uint32(aU)+8)=xO
gx=l+8
fw:nm= *_i32(a,uint32(gx))
if nm!=0{gx=nm+12
goto fw
}
*_i32(a,uint32(gx))=aU
aQ:nn=E+24
gy=l2+12
fx:no= *_i32(a,uint32(gy))
if no!=0{gy=no+16
goto fx
}
*_i32(a,uint32(gy))=l
np= *_i32(a,uint32(E)+28)
xP= *_i32(a,uint32(np)+16)
xQ=int32(*_u8(a,uint32(xP)))
if xQ!=2{goto aR
}
nq= *_i32(a,uint32(nn))
xR=int32(*_u8(a,uint32(nq)+8))
if xR!=13{goto aR
}
xS= *_i32(a,uint32(nq))
aV=Fn13541(m,np)
a=m.M
xT=m.ExcPending
if xT!=0{goto a
}
cu= *_i32(a,uint32(xS)+8)
cv=cu+20
a8= *_i32(a,uint32(cu)+16)
gz=int32(*_i8(a,uint32(cu)+20))
if 57<gz{goto l
}
if gz<=47{goto fy
}
fz:gA=c+256
a9=0
nr=int32(*_u8(a,uint32(cv)))
gB=base.B2i32(nr==45)
ns=cv+gB
n1=int64(*_i8(a,uint32(ns)))
if base.B2i32(1<uint32(a8))&base.B2i32(n1==48)!=0{aW=a9
goto h
}
if 19<a8-gB{aW=a9
goto h
}
gM=n1-48
*_i64(a,uint32(gA))=gM
if nr==45{goto fA
}
nt=1
fB:if a8!=nt{goto fC
}
cy=gM
fD:xW=int32(*_u8(a,uint32(cv)))
if xW==45{goto fE
}
if cy<0{aW=a9
goto h
}
fF:aW=1
h:if aW==0{goto l
}
cz= *_i64(a,uint32(c)+256)
ny=0
xX=int32(*_u8(a,uint32(aV)+8))
if xX&4!=0{goto fG
}
nA= *_i32(a,uint32(aV)+16)
x0= *_i32(a,uint32(aV)+12)
nB= *_i32(a,uint32(nA+(x0|base.I32_wrap_i64(cz))<<2))
if nB== -1{gD=ny
goto M
}
nC=nB
fH:cw=nC+nA
yA= *_i64(a,uint32(cw)+16)
if yA!=cz{goto aS
}
x1= *_i32(a,uint32(cw)+24)
if x1!=0{goto aS
}
gE=cw
aT:nE=gE
fI: *_i32(a,uint32(c)+280)=nE
Fn9984(m,c+280,n,l,l3,kT)
a=m.M
x3=m.ExcPending
if x3!=0{goto a
}
fJ:if r!=0{goto fK
}
fL:if n!=0{goto fM
}
fN:nJ= *_i32(a,uint32(l3)+28)
x7= *_i32(a,uint32(nJ+eT)+4)
gF=x7
gG=nJ
aL: *_i32(a,uint32(gG+eT)+4)=gF+1
goto eW
eX:tY= *_i32(a,uint32(E)+8)
t=Fn9969(m,kW,tY+1,c+284,c+256)
a=m.M
tZ=m.ExcPending
if tZ!=0{goto a
}
t0= *_i32(a,uint32(c)+284)
t1=Fn37990(m,t0,8891405)
a=m.M
if t1==0{goto fO
}
fP:t4= *_i32(a,uint32(t)+12)
*_i32(a,uint32(t)+12)=t4+1
le=t
fQ:if l1==0{goto fR
}
uB=0
b=Fn38022(m,20)
a=m.M
*_u8(a,uint32(b)+16)=uint8(uB)
*_i64(a,uint32(b)+8)=4294967296
*_i64(a,uint32(b))=0
aK= *_i32(a,uint32(l1))
uC= *_i32(a,uint32(l1)+8)
fb= *_i32(a,uint32(b)+4)
if fb==0{goto N
}
fc= *_i32(a,uint32(b))
if fc==0{goto N
}
if uint32(fb-1)<uint32(fc+aK){goto N
}
uD= *_i32(a,uint32(b)+8)
fd=fc
fe=uD
aU:if aK!=0{goto fS
}
fT:uG= *_i32(a,uint32(b)+8)
uH= *_i32(a,uint32(b))
uI=0
*_u8(a,uint32(uG+uH+aK))=uint8(uI)
uJ= *_i32(a,uint32(b))
*_i32(a,uint32(b))=uJ+aK
uK=int32(*_u8(a,uint32(E)))
if uK&1!=0{goto fU
}
li=9357935
fV:b3=2
ff= *_i32(a,uint32(b)+4)
if ff==0{goto O
}
fg= *_i32(a,uint32(b))
if fg==0{goto O
}
if uint32(ff-1)<uint32(b3+fg){goto O
}
uL= *_i32(a,uint32(b)+8)
fh=uL
fi=fg
aV:base.MemoryCopy(m,fh+fi,li,b3)
uO= *_i32(a,uint32(b)+8)
uP= *_i32(a,uint32(b))
uQ=0
*_u8(a,uint32(uO+uP+b3))=uint8(uQ)
uR= *_i32(a,uint32(b))
*_i32(a,uint32(b))=uR+b3
uS= *_i32(a,uint32(c)+284)
uT=Fn37990(m,uS,8891405)
a=m.M
if uT==0{goto fW
}
fX:O= *_i32(a,uint32(t))
if O==0{goto fY
}
b7= *_i32(a,uint32(t)+8)
u3=Fn37982(m,b7,45,O)
a=m.M
if u3!=0{goto aW
}
u4=Fn37982(m,b7,91,O)
a=m.M
if u4!=0{goto aW
}
u5=Fn37982(m,b7,123,O)
a=m.M
if u5==0{goto aX
}
aW:I=Fn11462(m,(O+28)&-8)
a=m.M
u6=m.ExcPending
if u6!=0{goto a
}
*_i32(a,uint32(I)+16)=O
*_i64(a,uint32(I)+8)=0
*_i64(a,uint32(I))=94489280513
lp=I+20
if O!=0{goto fZ
}
f0:u7=0
*_u8(a,uint32(O+lp))=uint8(u7)
V=Fn9324(m,I)
a=m.M
u8=m.ExcPending
if u8!=0{goto a
}
b8=2
fn= *_i32(a,uint32(b)+4)
if fn==0{goto P
}
fo= *_i32(a,uint32(b))
if fo==0{goto P
}
if uint32(fn-1)<uint32(b8+fo){goto P
}
u9= *_i32(a,uint32(b)+8)
fp=u9
fq=fo
aY:base.MemoryCopy(m,fp+fq,int32(9582963),b8)
vc= *_i32(a,uint32(b)+8)
vd= *_i32(a,uint32(b))
ve=0
*_u8(a,uint32(vc+vd+b8))=uint8(ve)
vf= *_i32(a,uint32(b))
*_i32(a,uint32(b))=vf+b8
aL= *_i32(a,uint32(V)+16)
fr= *_i32(a,uint32(b)+4)
if fr==0{goto Q
}
fs= *_i32(a,uint32(b))
if fs==0{goto Q
}
if uint32(fr-1)<uint32(aL+fs){goto Q
}
vg= *_i32(a,uint32(b)+8)
ft=vg
fu=fs
aZ:if aL!=0{goto f1
}
f2:vj= *_i32(a,uint32(b)+8)
vk= *_i32(a,uint32(b))
vl=0
*_u8(a,uint32(vj+vk+aL))=uint8(vl)
vm= *_i32(a,uint32(b))
*_i32(a,uint32(b))=vm+aL
cb=2
fv= *_i32(a,uint32(b)+4)
if fv==0{goto R
}
fw= *_i32(a,uint32(b))
if fw==0{goto R
}
if uint32(fv-1)<uint32(cb+fw){goto R
}
vn= *_i32(a,uint32(b)+8)
fx=vn
fy=fw
a0:base.MemoryCopy(m,fx+fy,int32(8390743),cb)
vq= *_i32(a,uint32(b)+8)
vr= *_i32(a,uint32(b))
vs=0
*_u8(a,uint32(vq+vr+cb))=uint8(vs)
vt= *_i32(a,uint32(b))
*_i32(a,uint32(b))=vt+cb
lz= *_i32(a,uint32(V)+4)
if lz&64!=0{goto S
}
vu= *_i32(a,uint32(V))
lA=vu-1
*_i32(a,uint32(V))=lA
if lA!=0{goto S
}
if lz&128!=0{goto f3
}
Fn11415(m,V)
a=m.M
vv=m.ExcPending
if vv!=0{goto a
}
S:lB= *_i32(a,uint32(I)+4)
if lB&64!=0{W=b
goto f
}
vw= *_i32(a,uint32(I))
lC=vw-1
*_i32(a,uint32(I))=lC
if lC!=0{W=b
goto f
}
if lB&128!=0{goto f4
}
Fn11415(m,I)
a=m.M
vx=m.ExcPending
if vx!=0{goto a
}
W=b
f:v3= *_i32(a,uint32(t)+12)
lU=v3-1
*_i32(a,uint32(t)+12)=lU
if lU==0{goto f5
}
f6:v4= *_i32(a,uint32(c)+256)
Fn38023(m,v4)
a=m.M
n=W
r=le
goto aM
f7:t5=0
d=Fn38022(m,20)
a=m.M
*_u8(a,uint32(d)+16)=uint8(t5)
*_i64(a,uint32(d)+8)=4294967296
*_i64(a,uint32(d))=0
t6=42
eV= *_i32(a,uint32(d)+4)
if eV==0{goto T
}
eW= *_i32(a,uint32(d))
if eW==0{goto T
}
kX=1
if uint32(eV-kX)<uint32(eW+kX){goto T
}
t7= *_i32(a,uint32(d)+8)
eX=t7
eY=eW
a1: *_u8(a,uint32(eX+eY))=uint8(t6)
ua= *_i32(a,uint32(d)+8)
ub= *_i32(a,uint32(d))
k1=1
uc=0
*_u8(a,uint32(ua+ub+k1))=uint8(uc)
ud= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ud+k1
k2= *_i32(a,uint32(c)+256)
aI=Fn37997(m,k2)
a=m.M
eZ= *_i32(a,uint32(d)+4)
if eZ==0{goto U
}
e0= *_i32(a,uint32(d))
if e0==0{goto U
}
if uint32(eZ-1)<uint32(aI+e0){goto U
}
ue= *_i32(a,uint32(d)+8)
e1=ue
e2=e0
a2:if aI!=0{goto f8
}
f9:uh= *_i32(a,uint32(d)+8)
ui= *_i32(a,uint32(d))
uj=0
*_u8(a,uint32(uh+ui+aI))=uint8(uj)
uk= *_i32(a,uint32(d))
*_i32(a,uint32(d))=uk+aI
ul=42
e3= *_i32(a,uint32(d)+4)
if e3==0{goto V
}
e4= *_i32(a,uint32(d))
if e4==0{goto V
}
k6=1
if uint32(e3-k6)<uint32(e4+k6){goto V
}
um= *_i32(a,uint32(d)+8)
e5=um
e6=e4
a3: *_u8(a,uint32(e5+e6))=uint8(ul)
up= *_i32(a,uint32(d)+8)
uq= *_i32(a,uint32(d))
la=1
ur=0
*_u8(a,uint32(up+uq+la))=uint8(ur)
us= *_i32(a,uint32(d))
*_i32(a,uint32(d))=us+la
aJ= *_i32(a,uint32(t))
ut= *_i32(a,uint32(t)+8)
e7= *_i32(a,uint32(d)+4)
if e7==0{goto W
}
e8= *_i32(a,uint32(d))
if e8==0{goto W
}
if uint32(e7-1)<uint32(e8+aJ){goto W
}
uu= *_i32(a,uint32(d)+8)
e9=e8
fa=uu
a4:if aJ!=0{goto ga
}
gb:ux= *_i32(a,uint32(d)+8)
uy= *_i32(a,uint32(d))
uz=0
*_u8(a,uint32(ux+uy+aJ))=uint8(uz)
uA= *_i32(a,uint32(d))
*_i32(a,uint32(d))=uA+aJ
le=d
goto fQ
fO:t2= *_i32(a,uint32(c)+256)
t3=Fn37990(m,eG,t2)
a=m.M
if t3!=0{goto f7
}
goto fP
T:t8= *_i32(a,uint32(d)+8)
kY=1025
bY=Fn38025(m,t8,eV+kY)
a=m.M
*_i32(a,uint32(d)+8)=bY
t9= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=t9+kY
kZ= *_i32(a,uint32(d))
if kZ!=0{eX=bY
eY=kZ
goto a1
}
k0=0
*_u8(a,uint32(bY))=uint8(k0)
eX=bY
eY=k0
goto a1
U:uf= *_i32(a,uint32(d)+8)
k3=aI+1024
bZ=Fn38025(m,uf,eZ+k3)
a=m.M
*_i32(a,uint32(d)+8)=bZ
ug= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=ug+k3
k4= *_i32(a,uint32(d))
if k4!=0{e1=bZ
e2=k4
goto a2
}
k5=0
*_u8(a,uint32(bZ))=uint8(k5)
e1=bZ
e2=k5
goto a2
f8:base.MemoryCopy(m,e1+e2,k2,aI)
goto f9
V:un= *_i32(a,uint32(d)+8)
k7=1025
b0=Fn38025(m,un,e3+k7)
a=m.M
*_i32(a,uint32(d)+8)=b0
uo= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=uo+k7
k8= *_i32(a,uint32(d))
if k8!=0{e5=b0
e6=k8
goto a3
}
k9=0
*_u8(a,uint32(b0))=uint8(k9)
e5=b0
e6=k9
goto a3
W:uv= *_i32(a,uint32(d)+8)
lb=aJ+1024
b1=Fn38025(m,uv,e7+lb)
a=m.M
*_i32(a,uint32(d)+8)=b1
uw= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=uw+lb
lc= *_i32(a,uint32(d))
if lc!=0{e9=lc
fa=b1
goto a4
}
ld=0
*_u8(a,uint32(b1))=uint8(ld)
e9=ld
fa=b1
goto a4
ga:base.MemoryCopy(m,e9+fa,ut,aJ)
goto gb
fR:W=0
goto f
N:uE= *_i32(a,uint32(b)+8)
lf=aK+1024
b2=Fn38025(m,uE,fb+lf)
a=m.M
*_i32(a,uint32(b)+8)=b2
uF= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=uF+lf
lg= *_i32(a,uint32(b))
if lg!=0{fd=lg
fe=b2
goto aU
}
lh=0
*_u8(a,uint32(b2))=uint8(lh)
fd=lh
fe=b2
goto aU
fS:base.MemoryCopy(m,fd+fe,uC,aK)
goto fT
fU:li=9362338
goto fV
O:uM= *_i32(a,uint32(b)+8)
lj=1026
b4=Fn38025(m,uM,ff+lj)
a=m.M
*_i32(a,uint32(b)+8)=b4
uN= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=uN+lj
lk= *_i32(a,uint32(b))
if lk!=0{fh=b4
fi=lk
goto aV
}
ll=0
*_u8(a,uint32(b4))=uint8(ll)
fh=b4
fi=ll
goto aV
aX:aN= *_i32(a,uint32(t))
vV= *_i32(a,uint32(t)+8)
fL= *_i32(a,uint32(b)+4)
if fL==0{goto X
}
fM= *_i32(a,uint32(b))
if fM==0{goto X
}
if uint32(fL-1)<uint32(fM+aN){goto X
}
vW= *_i32(a,uint32(b)+8)
fN=fM
fO=vW
a5:if aN!=0{goto gc
}
gd:vZ= *_i32(a,uint32(b)+8)
v0= *_i32(a,uint32(b))
v1=0
*_u8(a,uint32(vZ+v0+aN))=uint8(v1)
v2= *_i32(a,uint32(b))
*_i32(a,uint32(b))=v2+aN
W=b
goto f
ge:vy=42
fz= *_i32(a,uint32(b)+4)
if fz==0{goto Y
}
fA= *_i32(a,uint32(b))
if fA==0{goto Y
}
lD=1
if uint32(fz-lD)<uint32(fA+lD){goto Y
}
vz= *_i32(a,uint32(b)+8)
fB=vz
fC=fA
a6: *_u8(a,uint32(fB+fC))=uint8(vy)
vC= *_i32(a,uint32(b)+8)
vD= *_i32(a,uint32(b))
lH=1
vE=0
*_u8(a,uint32(vC+vD+lH))=uint8(vE)
vF= *_i32(a,uint32(b))
*_i32(a,uint32(b))=vF+lH
lI= *_i32(a,uint32(c)+256)
aM=Fn37997(m,lI)
a=m.M
fD= *_i32(a,uint32(b)+4)
if fD==0{goto Z
}
fE= *_i32(a,uint32(b))
if fE==0{goto Z
}
if uint32(fD-1)<uint32(aM+fE){goto Z
}
vG= *_i32(a,uint32(b)+8)
fF=vG
fG=fE
a7:if aM!=0{goto gf
}
gg:vJ= *_i32(a,uint32(b)+8)
vK= *_i32(a,uint32(b))
vL=0
*_u8(a,uint32(vJ+vK+aM))=uint8(vL)
vM= *_i32(a,uint32(b))
*_i32(a,uint32(b))=vM+aM
vN=42
fH= *_i32(a,uint32(b)+4)
if fH==0{goto aa
}
fI= *_i32(a,uint32(b))
if fI==0{goto aa
}
lM=1
if uint32(fH-lM)<uint32(fI+lM){goto aa
}
vO= *_i32(a,uint32(b)+8)
fJ=vO
fK=fI
a8: *_u8(a,uint32(fJ+fK))=uint8(vN)
vR= *_i32(a,uint32(b)+8)
vS= *_i32(a,uint32(b))
lQ=1
vT=0
*_u8(a,uint32(vR+vS+lQ))=uint8(vT)
vU= *_i32(a,uint32(b))
*_i32(a,uint32(b))=vU+lQ
goto aX
fW:uU= *_i32(a,uint32(c)+256)
uV=Fn37990(m,eG,uU)
a=m.M
if uV!=0{goto ge
}
goto fX
fY:b5=4
fj= *_i32(a,uint32(b)+4)
if fj==0{goto ab
}
fk= *_i32(a,uint32(b))
if fk==0{goto ab
}
if uint32(fj-1)<uint32(b5+fk){goto ab
}
uW= *_i32(a,uint32(b)+8)
fl=uW
fm=fk
a9:base.MemoryCopy(m,fl+fm,int32(8390741),b5)
uZ= *_i32(a,uint32(b)+8)
u0= *_i32(a,uint32(b))
u1=0
*_u8(a,uint32(uZ+u0+b5))=uint8(u1)
u2= *_i32(a,uint32(b))
*_i32(a,uint32(b))=u2+b5
W=b
goto f
ab:uX= *_i32(a,uint32(b)+8)
lm=1028
b6=Fn38025(m,uX,fj+lm)
a=m.M
*_i32(a,uint32(b)+8)=b6
uY= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=uY+lm
ln= *_i32(a,uint32(b))
if ln!=0{fl=b6
fm=ln
goto a9
}
lo=0
*_u8(a,uint32(b6))=uint8(lo)
fl=b6
fm=lo
goto a9
fZ:base.MemoryCopy(m,lp,b7,O)
goto f0
P:va= *_i32(a,uint32(b)+8)
lq=1026
b9=Fn38025(m,va,fn+lq)
a=m.M
*_i32(a,uint32(b)+8)=b9
vb= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=vb+lq
lr= *_i32(a,uint32(b))
if lr!=0{fp=b9
fq=lr
goto aY
}
ls=0
*_u8(a,uint32(b9))=uint8(ls)
fp=b9
fq=ls
goto aY
Q:vh= *_i32(a,uint32(b)+8)
lt=aL+1024
ca=Fn38025(m,vh,fr+lt)
a=m.M
*_i32(a,uint32(b)+8)=ca
vi= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=vi+lt
lu= *_i32(a,uint32(b))
if lu!=0{ft=ca
fu=lu
goto aZ
}
lv=0
*_u8(a,uint32(ca))=uint8(lv)
ft=ca
fu=lv
goto aZ
f1:base.MemoryCopy(m,ft+fu,V+20,aL)
goto f2
R:vo= *_i32(a,uint32(b)+8)
lw=1026
cc=Fn38025(m,vo,fv+lw)
a=m.M
*_i32(a,uint32(b)+8)=cc
vp= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=vp+lw
lx= *_i32(a,uint32(b))
if lx!=0{fx=cc
fy=lx
goto a0
}
ly=0
*_u8(a,uint32(cc))=uint8(ly)
fx=cc
fy=ly
goto a0
f3:Fn38023(m,V)
a=m.M
goto S
f4:Fn38023(m,I)
a=m.M
W=b
goto f
Y:vA= *_i32(a,uint32(b)+8)
lE=1025
cd=Fn38025(m,vA,fz+lE)
a=m.M
*_i32(a,uint32(b)+8)=cd
vB= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=vB+lE
lF= *_i32(a,uint32(b))
if lF!=0{fB=cd
fC=lF
goto a6
}
lG=0
*_u8(a,uint32(cd))=uint8(lG)
fB=cd
fC=lG
goto a6
Z:vH= *_i32(a,uint32(b)+8)
lJ=aM+1024
ce=Fn38025(m,vH,fD+lJ)
a=m.M
*_i32(a,uint32(b)+8)=ce
vI= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=vI+lJ
lK= *_i32(a,uint32(b))
if lK!=0{fF=ce
fG=lK
goto a7
}
lL=0
*_u8(a,uint32(ce))=uint8(lL)
fF=ce
fG=lL
goto a7
gf:base.MemoryCopy(m,fF+fG,lI,aM)
goto gg
aa:vP= *_i32(a,uint32(b)+8)
lN=1025
cf=Fn38025(m,vP,fH+lN)
a=m.M
*_i32(a,uint32(b)+8)=cf
vQ= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=vQ+lN
lO= *_i32(a,uint32(b))
if lO!=0{fJ=cf
fK=lO
goto a8
}
lP=0
*_u8(a,uint32(cf))=uint8(lP)
fJ=cf
fK=lP
goto a8
X:vX= *_i32(a,uint32(b)+8)
lR=aN+1024
cg=Fn38025(m,vX,fL+lR)
a=m.M
*_i32(a,uint32(b)+8)=cg
vY= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=vY+lR
lS= *_i32(a,uint32(b))
if lS!=0{fN=lS
fO=cg
goto a5
}
lT=0
*_u8(a,uint32(cg))=uint8(lT)
fN=lT
fO=cg
goto a5
gc:base.MemoryCopy(m,fN+fO,vV,aN)
goto gd
f5:lV= *_i32(a,uint32(t)+8)
if lV!=0{goto gh
}
gi:Fn38023(m,t)
a=m.M
goto f6
gh:Fn38023(m,lV)
a=m.M
goto gi
eY:base.MemoryCopy(m,fQ,fP,a6)
goto eZ
ac:wg=Fn9988(m,lZ,fR)
a=m.M
wh= *_i32(a,uint32(C))
Fn9991(m,l,lW,4,wg,wh,1)
a=m.M
goto e2
e0:lZ= *_i32(a,uint32(C)+8)
fR= *_i32(a,uint32(C))
if fR==0{goto ac
}
fS=lZ
l5=fR
gj:wa=int32(*_i8(a,uint32(fS)))
if 31<wa{goto gk
}
wb= *_i32(a,uint32(l3)+16)
if wb==0{goto ac
}
goto e1
gk:l6=1
l7=l5-l6
if l7!=0{fS=fS+l6
l5=l7
goto gj
}
goto ac
e3:n=0
r=C
goto aM
e4:ma=9362338
goto e5
e6:base.MemoryCopy(m,fV,fU,a7)
goto e7
k: *_i32(a,uint32(l3)+20)=1
goto d
fb:wu= *_i32(a,uint32(ci))
wv= *_i32(a,uint32(wu)+16)
mq= *_i32(a,uint32(wv)+4)
mr= *_i32(a,uint32(mq)+16)
if mr==0{goto d
}
fZ=mq+20
ms=mr
gl:ww=int32(*_i8(a,uint32(fZ)))
if ww<=31{goto k
}
mt=1
mu=ms-mt
if mu!=0{fZ=fZ+mt
ms=mu
goto gl
}
goto d
fa:ml= *_i32(a,uint32(ci))
mm= *_i32(a,uint32(ml)+16)
if mm==0{goto d
}
fY=ml+20
mn=mm
gm:wt=int32(*_i8(a,uint32(fY)))
if wt<32{goto k
}
mo=1
mp=mn-mo
if mp!=0{fY=fY+mo
mn=mp
goto gm
}
goto d
ad:wF=Fn9988(m,mw,f0)
a=m.M
wG= *_i32(a,uint32(r))
Fn9991(m,l,mv,4,wF,wG,1)
a=m.M
goto fe
fc:mw= *_i32(a,uint32(r)+8)
f0= *_i32(a,uint32(r))
if f0==0{goto ad
}
f1=mw
mx=f0
gn:wz=int32(*_i8(a,uint32(f1)))
if 31<wz{goto gp
}
wA= *_i32(a,uint32(l3)+16)
if wA==0{goto ad
}
goto fd
gp:my=1
mz=mx-my
if mz!=0{f1=f1+my
mx=mz
goto gn
}
goto ad
ff:mC=8934155
wH=m.G0
ck=wH-16
m.G0=ck
wI= *_i32(a,uint32(l3)+20)
if wI==0{goto gq
}
gr:mH=1
*_i32(a,uint32(l3)+20)=mH
f5=Fn9992(m,mC)
a=m.M
mI=0
Fn9991(m,f5,8857443,8,9393127,6,mI)
a=m.M
wL= *_i32(a,uint32(n)+8)
wM= *_i32(a,uint32(n))
wN=Fn9871(m,wL,wM,ck+12)
a=m.M
wO= *_i32(a,uint32(ck)+12)
Fn9996(m,f5,wN,wO,mH,mI)
a=m.M
Fn9994(m,l,f5)
a=m.M
gs:m.G0=ck+16
goto fg
ae:wP=Fn9988(m,mD,f3)
a=m.M
wQ= *_i32(a,uint32(n))
Fn9991(m,l,mC,8,wP,wQ,1)
a=m.M
goto gs
gq:mD= *_i32(a,uint32(n)+8)
f3= *_i32(a,uint32(n))
if f3==0{goto ae
}
f4=mD
mE=f3
gt:wJ=int32(*_i8(a,uint32(f4)))
if 31<wJ{goto gu
}
wK= *_i32(a,uint32(l3)+16)
if wK==0{goto ae
}
goto gr
gu:mF=1
mG=mE-mF
if mG!=0{f4=f4+mF
mE=mG
goto gt
}
goto ae
fh:cl=mJ
gv:wS= *_i32(a,uint32(cl))
wT=Fn37990(m,wS,8516106)
a=m.M
if wT==0{goto gw
}
mK= *_i32(a,uint32(cl)+12)
if mK!=0{cl=mK
goto gv
}
goto fi
gw:wU= *_i32(a,uint32(cl)+8)
i=wU
goto fj
fk:wV=32
f6= *_i32(a,uint32(i)+4)
if f6==0{goto af
}
f7= *_i32(a,uint32(i))
if f7==0{goto af
}
mL=1
if uint32(f6-mL)<uint32(f7+mL){goto af
}
wW= *_i32(a,uint32(i)+8)
f8=wW
f9=f7
ba: *_u8(a,uint32(f8+f9))=uint8(wV)
wZ= *_i32(a,uint32(i)+8)
w0= *_i32(a,uint32(i))
mP=1
w1=0
*_u8(a,uint32(wZ+w0+mP))=uint8(w1)
w2= *_i32(a,uint32(i))
*_i32(a,uint32(i))=w2+mP
mQ=9113645
aP=Fn37997(m,mQ)
a=m.M
ga= *_i32(a,uint32(i)+4)
if ga==0{goto ag
}
gb= *_i32(a,uint32(i))
if gb==0{goto ag
}
if uint32(ga-1)<uint32(aP+gb){goto ag
}
w3= *_i32(a,uint32(i)+8)
gc=w3
gd=gb
bb:if aP!=0{goto gx
}
gy:w6= *_i32(a,uint32(i)+8)
w7= *_i32(a,uint32(i))
w8=0
*_u8(a,uint32(w6+w7+aP))=uint8(w8)
w9= *_i32(a,uint32(i))
*_i32(a,uint32(i))=w9+aP
goto aP
af:wX= *_i32(a,uint32(i)+8)
mM=1025
cm=Fn38025(m,wX,f6+mM)
a=m.M
*_i32(a,uint32(i)+8)=cm
wY= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=wY+mM
mN= *_i32(a,uint32(i))
if mN!=0{f8=cm
f9=mN
goto ba
}
mO=0
*_u8(a,uint32(cm))=uint8(mO)
f8=cm
f9=mO
goto ba
ag:w4= *_i32(a,uint32(i)+8)
mR=aP+1024
cn=Fn38025(m,w4,ga+mR)
a=m.M
*_i32(a,uint32(i)+8)=cn
w5= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=w5+mR
mS= *_i32(a,uint32(i))
if mS!=0{gc=cn
gd=mS
goto bb
}
mT=0
*_u8(a,uint32(cn))=uint8(mT)
gc=cn
gd=mT
goto bb
gx:base.MemoryCopy(m,gc+gd,mQ,aP)
goto gy
fm:co=mW
gz:xb= *_i32(a,uint32(co))
xc=Fn37990(m,xb,8516106)
a=m.M
if xc==0{goto gA
}
mX= *_i32(a,uint32(co)+12)
if mX!=0{co=mX
goto gz
}
goto fn
gA:xd= *_i32(a,uint32(co)+8)
j=xd
goto fo
fp:xe=32
gf= *_i32(a,uint32(j)+4)
if gf==0{goto ah
}
gg= *_i32(a,uint32(j))
if gg==0{goto ah
}
mY=1
if uint32(gf-mY)<uint32(gg+mY){goto ah
}
xf= *_i32(a,uint32(j)+8)
gh=xf
gi=gg
bc: *_u8(a,uint32(gh+gi))=uint8(xe)
xi= *_i32(a,uint32(j)+8)
xj= *_i32(a,uint32(j))
m2=1
xk=0
*_u8(a,uint32(xi+xj+m2))=uint8(xk)
xl= *_i32(a,uint32(j))
*_i32(a,uint32(j))=xl+m2
m3= *_i32(a,uint32(c)+284)
aR=Fn37997(m,m3)
a=m.M
gj= *_i32(a,uint32(j)+4)
if gj==0{goto ai
}
gk= *_i32(a,uint32(j))
if gk==0{goto ai
}
if uint32(gj-1)<uint32(aR+gk){goto ai
}
xm= *_i32(a,uint32(j)+8)
gl=xm
gm=gk
bd:if aR!=0{goto gB
}
gC:xp= *_i32(a,uint32(j)+8)
xq= *_i32(a,uint32(j))
xr=0
*_u8(a,uint32(xp+xq+aR))=uint8(xr)
xs= *_i32(a,uint32(j))
*_i32(a,uint32(j))=xs+aR
goto fr
ah:xg= *_i32(a,uint32(j)+8)
mZ=1025
cp=Fn38025(m,xg,gf+mZ)
a=m.M
*_i32(a,uint32(j)+8)=cp
xh= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=xh+mZ
m0= *_i32(a,uint32(j))
if m0!=0{gh=cp
gi=m0
goto bc
}
m1=0
*_u8(a,uint32(cp))=uint8(m1)
gh=cp
gi=m1
goto bc
ai:xn= *_i32(a,uint32(j)+8)
m4=aR+1024
cq=Fn38025(m,xn,gj+m4)
a=m.M
*_i32(a,uint32(j)+8)=cq
xo= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=xo+m4
m5= *_i32(a,uint32(j))
if m5!=0{gl=cq
gm=m5
goto bd
}
m6=0
*_u8(a,uint32(cq))=uint8(m6)
gl=cq
gm=m6
goto bd
gB:base.MemoryCopy(m,gl+gm,m3,aR)
goto gC
fs:cr=na
gD:xw= *_i32(a,uint32(cr))
xx=Fn37990(m,xw,8516106)
a=m.M
if xx==0{goto gE
}
nb= *_i32(a,uint32(cr)+12)
if nb!=0{cr=nb
goto gD
}
goto ft
gE:xy= *_i32(a,uint32(cr)+8)
k=xy
goto fu
fv:xz=32
gp= *_i32(a,uint32(k)+4)
if gp==0{goto aj
}
gq= *_i32(a,uint32(k))
if gq==0{goto aj
}
nc=1
if uint32(gp-nc)<uint32(gq+nc){goto aj
}
xA= *_i32(a,uint32(k)+8)
gr=xA
gs=gq
be: *_u8(a,uint32(gr+gs))=uint8(xz)
xD= *_i32(a,uint32(k)+8)
xE= *_i32(a,uint32(k))
ng=1
xF=0
*_u8(a,uint32(xD+xE+ng))=uint8(xF)
xG= *_i32(a,uint32(k))
*_i32(a,uint32(k))=xG+ng
nh=8407486
aT=Fn37997(m,nh)
a=m.M
gt= *_i32(a,uint32(k)+4)
if gt==0{goto ak
}
gu= *_i32(a,uint32(k))
if gu==0{goto ak
}
if uint32(gt-1)<uint32(aT+gu){goto ak
}
xH= *_i32(a,uint32(k)+8)
gv=xH
gw=gu
bf:if aT!=0{goto gF
}
gG:xK= *_i32(a,uint32(k)+8)
xL= *_i32(a,uint32(k))
xM=0
*_u8(a,uint32(xK+xL+aT))=uint8(xM)
xN= *_i32(a,uint32(k))
*_i32(a,uint32(k))=xN+aT
goto aQ
aj:xB= *_i32(a,uint32(k)+8)
nd=1025
cs=Fn38025(m,xB,gp+nd)
a=m.M
*_i32(a,uint32(k)+8)=cs
xC= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=xC+nd
ne= *_i32(a,uint32(k))
if ne!=0{gr=cs
gs=ne
goto be
}
nf=0
*_u8(a,uint32(cs))=uint8(nf)
gr=cs
gs=nf
goto be
ak:xI= *_i32(a,uint32(k)+8)
ni=aT+1024
ct=Fn38025(m,xI,gt+ni)
a=m.M
*_i32(a,uint32(k)+8)=ct
xJ= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=xJ+ni
nj= *_i32(a,uint32(k))
if nj!=0{gv=ct
gw=nj
goto bf
}
nk=0
*_u8(a,uint32(ct))=uint8(nk)
gv=ct
gw=nk
goto bf
gF:base.MemoryCopy(m,gv+gw,nh,aT)
goto gG
aR:Fn9984(m,nn,n,l,l3,kT)
a=m.M
x4=m.ExcPending
if x4!=0{goto a
}
goto fJ
l:x2=Fn13251(m,aV,cv,a8)
a=m.M
nE=x2
goto fI
fy:if gz!=45{goto l
}
xU=int32(*_u8(a,uint32(cu)+21))
if uint32((xU-58)&255)<246{goto l
}
goto fz
fA:nt=2
goto fB
fC:nu=gB^ -1+a8
n2=gM
gC=ns+1
gH:xV=int32(*_u8(a,uint32(gC)))
nv=xV-48
if 9<uint32(nv&255){aW=a9
goto h
}
gN=n2*10+base.I64_extend_i32_u(nv)&255
*_i64(a,uint32(gA))=gN
nw=1
nx=nu-nw
if nx!=0{nu=nx
n2=gN
gC=gC+nw
goto gH
}
cy=gN
goto fD
fE:if cy-1<0{aW=a9
goto h
}
*_i64(a,uint32(gA))=0-cy
goto fF
M:gE=gD
goto aT
fG:yz=int64(*_u32(a,uint32(aV)+20))
if uint64(cz)<uint64(yz){goto gI
}
gJ:gE=0
goto aT
gI:xY= *_i32(a,uint32(aV)+16)
nz=xY+base.I32_wrap_i64(cz)<<4
xZ=int32(*_u8(a,uint32(nz)+8))
if xZ!=0{gD=nz
goto M
}
goto gJ
gK:gD=ny
goto M
aS:nD= *_i32(a,uint32(cw)+12)
if nD!= -1{nC=nD
goto fH
}
goto gK
fK:x5= *_i32(a,uint32(r)+12)
nF=x5-1
*_i32(a,uint32(r)+12)=nF
if nF==0{goto gL
}
gM:goto fL
gL:nG= *_i32(a,uint32(r)+8)
if nG!=0{goto gN
}
gO:Fn38023(m,r)
a=m.M
goto gM
gN:Fn38023(m,nG)
a=m.M
goto gO
fM:x6= *_i32(a,uint32(n)+12)
nH=x6-1
*_i32(a,uint32(n)+12)=nH
if nH==0{goto gP
}
gQ:goto fN
gP:nI= *_i32(a,uint32(n)+8)
if nI!=0{goto gR
}
gS:Fn38023(m,n)
a=m.M
goto gQ
gR:Fn38023(m,nI)
a=m.M
goto gS
dZ: *_i32(a,uint32(s)+4)=nL& -97
goto x
bA:gI=0
goto bB
bC:nQ=gI
goto bD
bE:ym= *_i32(a,uint32(cx)+4)
if ym==0{goto bg
}
nR= *_i32(a,uint32(cx))
if nR==0{goto bg
}
Fn38023(m,nR)
a=m.M
bg:Fn38023(m,cx)
a=m.M
goto bF
bG: *_i32(a,uint32(ba)+8)=1
goto bH
}
func Fn11087(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aT,fx,b,cS,x,bv,cT,K,L,g,aU,aV,C,f,bw,cU int32
var cV,bx,by,cW,aW,cX,N,aX,D,E,F,G,ad,cY,aY,aZ int32
var a0,a1,cZ,c0,c1,c2,c3,fy,bz,bA,c4,c5,c6,c7,c8,c9 int32
var da,db,bB,bC,bD,dc,dd,de,fz,df,dg,dh,di,ae,H,U int32
var a2,af,ag,bE,bF,dj,bG,dk,dl,dm,dn,do,dp,dq,dr,bH int32
var bI,ds,dt,du,dv,dw,dx,fA,a3,e,d,ah,c,V,O,W int32
var z,y,h,ai,aj,fB,dy,fC,fD,j,bJ,a4,A,bK,fE,dz int32
var fF,dA,i,au,bL,l,bM,n,bN,o,k,bO,X,bP,fG,fH int32
var dB,fI,dC,bQ,bR,dD,bS,bT,dE,dF,dG,dH,a5,bU,bV,I int32
var P,ak,dI,bW,fJ,av,aw,dJ,dK,dL,dM,bX,ax,dN,fK,dO int32
var bY,dP,dQ,ay,az,dR,bZ,fL,aA,aB,dS,dT,dU,dV,b0,a6 int32
var dW,b1,fM,dX,dY,fN,fO,dZ,b2,b3,d0,d1,al,a7,aC,d2 int32
var d3,b4,fP,aD,aE,d4,d5,d6,d7,b5,a8,d8,d9,fQ,ea,eb int32
var fR,fS,ec,Y,b6,b7,ed,b8,ee,ef,eg,b9,eh,Z,am,ei int32
var fT,fU,fV,ca,aF,ej,ek,el,fW,fX,em,cb,fY,fZ,en,cc int32
var eo,an,aG,ep,eq,er,es,f0,f1,f2,cd,ce,cf,et,eu,f3 int32
var f4,cg,ev,ew,f5,ex,ch,f6,a9,ci,ey,ez,eA,eB,eC,f7 int32
var eD,f8,aa,eE,f9,ab,eF,ga,ac,gb,B,eG,cj,gc,ba,bb int32
var eH,eI,eJ,eK,eL,gd,eM,ao,ap,ge,J,gf,gg,eN,gh,ck int32
var cl,cm,cn,eO,eP,eQ,eR,eS,eT,bc,bd,be,bf,bg,bh,gi int32
var co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,eU,gj,eV int32
var p,q,r,s,t,u,v,w,Q,bi,bj,R,bk,bl,S,aq int32
var bm,gk,gl,eW,eX,bn,eY,eZ,e0,e1,e2,e3,e4,aH,e5,e6 int32
var e7,gm,bo,cB,cC,bp,T,aI,ar,bq,e8,cD,e9,aJ,fa,gn int32
var cE,cF,fb,fc,fd,fe,ff,cG,as,fg,aK,gp,aL,fh,gq,aM int32
var gr,aN,gs,cH,fi,fj,fk,gt,br,bs,cI,fl,fm,aO,fn,fo int32
var fp,gu,cJ,cK,cL,cM,cN,cO,gv,gw,fq,gx int32
var gy,gz,gA,gB,gC,gD,gE,aP,fr,fs,aQ,bt,ft,gF,gG,gH int64
var gI,bu,cP,fu,gJ,gK,gL,gM,aR,cQ,fv,gN,gO,gP,gQ,cR int64
var fw int64
var gR,gS,aS,gT,gU,at float64
_=fE
aT=0
fx=m.G0
b=fx-2080
m.G0=b
if l1!=0{goto P
}
cS= -1
Q:if l1!=0{goto R
}
x= -1
S:bv=b+2064
cT=b+16|1
K=l2
L=l3
g=cS
aU=aT
aV=aT
C=aT
f=aT
r:bw=int32(*_u8(a,uint32(K)))
if bw!=37{goto T
}
bx=1
by=0
cW=32
aW=int32(*_i8(a,uint32(K)+1))
if aW<by{goto B
}
if uint32((aW-97)&255)<26{goto B
}
cX=0
N=K+2
aX=aW
D=cX
E=by
F=cX
G=cW
ad=bx
U:cY=aX&255
switch cY-32{case 0:goto V
default:case 3:goto W
case 11:goto X
case 13:cZ=0
c0=D
c1=E
c2=F
c3=G
goto C
case 16:goto Y
}
bz=(aX-48)&255
if uint32(bz)<=9{goto Z
}
if cY!=42{goto aa
}
bD= *_i32(a,uint32(L))
dc=bD>>31
dd=0
if dd<=bD{goto ab
}
de=dd
ac:fz=int32(*_u8(a,uint32(N)))
df=bD^dc-dc
dg=L+4
dh=fz
di=de
ad:ae=df
H=N
U=dg
a2=dh
af=di
ag=1
D:if a2&255!=46{goto ae
}
bE=int32(*_u8(a,uint32(H)+1))
bF=bE-48
if uint32(bF&255)<=9{goto af
}
dw=1
if bE!=42{goto ag
}
dx= *_i32(a,uint32(U))
fA=int32(*_u8(a,uint32(H)+2))
e=H+2
d=U+4
ah=fA
c=dx|dx>>31
V=D
O=E
W=F
z=ae
y=dw
h=G
ai=af
aj=ag
m:switch ah&255-76{case 0:goto ah
default:i=e
au=ah
case 28:goto ai
case 30:goto aj
case 32:goto ak
case 36:goto al
case 40:goto am
case 46:goto an
}
ao:switch au&255{case 0:goto c
default:J=i
case 37:ab=i
goto e
case 69,70,101,102:goto ap
case 71,72,103,107:goto aq
case 88,120:b2=i
b3=au
goto s
case 90:X=i
goto f
case 99:aa=i
goto g
case 100,105:a5=i
goto n
case 110:ac=i
goto h
case 111:bY=i
goto t
case 112:B=i
goto b
case 115:Y=i
goto i
case 117:bT=i
goto u
}
j:gf=37
*_u8(a,uint32(b)+14)=uint8(gf)
gg=int32(*_u8(a,uint32(J)))
eN=2
*_i32(a,uint32(b)+2076)=eN
*_u8(a,uint32(b)+15)=uint8(gg)
ck=b+14
cl=J
cm=d
cn=eN
E:p=ck
q=cl
r=cm
s=cn
t=c
u=0
v=32
w=f
a:Q=p
bi=q
bj=r
R=s
bk=t
bl=u
S=0
aq=v
bm=w
v:if aj&base.B2i32(ai==1)==0{bp=Q
T=R
aI=g
ar=z
bq=C
goto F
}
if uint32(z)<=uint32(R){bp=Q
T=R
aI=g
ar=z
bq=C
goto F
}
if bl^1|base.B2i32(aq!=48)==0{goto ar
}
eZ=Q
e0=R
e1=g
e2=z
e3=C
as:e4=e0
aH=e1
e5=e2
e6=e3
at:e7=e6+1
if uint32(aH)<uint32(x){goto au
}
bo=e4
cB=aH
av:cC=e5-1
if uint32(bo)<uint32(cC){e4=bo
aH=cB
e5=cC
e6=e7
goto at
}
bp=eZ
T=bo
aI=cB
ar=cC
bq=e7
F:if T!=0{goto aw
}
br=aI
bs=bq
cI=0
ax:fl=0
if aj&base.B2i32(ai==fl)==fl{cM=br
cN=ar
cO=bs
goto G
}
if uint32(ar)<=uint32(cI){cM=br
cN=ar
cO=bs
goto G
}
fm=cI
aO=br
fn=ar
fo=bs
ay:fp=fo+1
if uint32(aO)<uint32(x){goto az
}
cJ=fm
cK=aO
aA:cL=fn-1
if uint32(cJ)<uint32(cL){fm=cJ
aO=cK
fn=cL
fo=fp
goto ay
}
cM=cK
cN=cL
cO=fp
G:if S==0{goto w
}
gv=int32(*_u8(a,uint32(S)+4))
if gv&64!=0{goto w
}
gw= *_i32(a,uint32(S))
fq=gw-1
*_i32(a,uint32(S))=fq
if fq!=0{goto w
}
Fn11415(m,S)
a=m.M
gx=m.ExcPending
if gx!=0{goto d
}
w:K=bi+1
L=bj
g=cM
aU=bk
aV=cN
C=cO
f=bm
goto r
P:cS=l0
goto Q
R:x=l0+l1-1
goto S
x:cA=1
eU=cu-cA
*_u8(a,uint32(eU))=uint8(cx)
gj= *_i32(a,uint32(b)+2076)
eV=gj+cA
*_i32(a,uint32(b)+2076)=eV
p=eU
q=cv
r=cw
s=eV
t=cy
u=cA
v=h
w=cz
goto a
y:cu=co
cv=cp
cw=cs
cx=cq
cy=cr
cz=ct
goto x
z:if be!=0{co=bc
cp=bd
cq=be
cr=bf
cs=bg
ct=bh
goto y
}
gi= *_i32(a,uint32(b)+2076)
p=bc
q=bd
r=bg
s=gi
t=bf
u=0
v=h
w=bh
goto a
H:p=a6
q=ay
r=az
s=dW
t=c
u=b1
v=h
w=f
goto a
I:eT=3
*_i32(a,uint32(b)+2076)=eT
p=9251903
q=eR
r=eS
s=eT
t=c
u=0
v=h
w=f
goto a
J:eQ=3
*_i32(a,uint32(b)+2076)=eQ
p=9285248
q=eO
r=eP
s=eQ
t=c
u=0
v=h
w=f
goto a
c:if l1==0{goto K
}
if uint32(x)<uint32(g){goto K
}
gh=0
*_u8(a,uint32(g))=uint8(gh)
K:m.G0=b+2080
return C
T:if bw==0{goto c
}
if uint32(g)<uint32(x){goto aB
}
cU=g
aC:cV=1
K=K+cV
g=cU
C=C+cV
goto r
aB: *_u8(a,uint32(g))=uint8(bw)
cU=g+1
goto aC
B:a3=0
e=K+bx
d=L
ah=aW
c=aU
V=a3
O=by
W=a3
z=aV
y=a3
h=cW
ai=bx
aj=a3
goto m
C:fy=int32(*_u8(a,uint32(N)))
N=N+1
aX=fy
D=c0
E=c1
F=c2
G=c3
ad=cZ
goto U
o:cZ=ad
c0=aY
c1=aZ
c2=a0
c3=a1
goto C
Y:aY=D
aZ=E
a0=F
a1=48
goto o
V:aY=D
aZ=E
a0=1
a1=G
goto o
W:aY=D
aZ=1
a0=F
a1=G
goto o
X:aY=1
aZ=E
a0=F
a1=G
goto o
Z:bA=int32(*_u8(a,uint32(N)))
if 9<uint32((bA-48)&255){df=bz
dg=L
dh=bA
di=ad
goto ad
}
c4=bz
c5=N
c6=bA
aD:c7=10
c8=255
c9=48
da=c4*c7+c6&c8-c9
db=1
bB=c5+db
bC=int32(*_u8(a,uint32(bB)))
if uint32((bC-c9)&c8)<uint32(c7){c4=da
c5=bB
c6=bC
goto aD
}
ae=da
H=bB
U=L
a2=bC
af=ad
ag=db
goto D
aa:ae=aV
H=N-1
U=L
a2=aX
af=ad
ag=0
goto D
ab:de=ad
goto ac
ae:e=H
d=U
ah=a2
c=aU
V=D
O=E
W=F
z=ae
y=0
h=G
ai=af
aj=ag
goto m
af:dj=H+2
bG=int32(*_u8(a,uint32(H)+2))
if 9<uint32((bG-48)&255){goto aE
}
dk=bG
dl=dj
dm=bF
aF:dn=10
do=255
dp=48
dq=dm*dn+dk&do-dp
dr=1
bH=dl+dr
bI=int32(*_u8(a,uint32(bH)))
if uint32((bI-dp)&do)<uint32(dn){dk=bI
dl=bH
dm=dq
goto aF
}
ds=bI
dt=bH
du=dq
dv=dr
aG:e=dt
d=U
ah=ds
c=du
V=D
O=E
W=F
z=ae
y=dv
h=G
ai=af
aj=ag
goto m
aE:ds=bG
dt=dj
du=bF
dv=1
goto aG
ag:e=H+1
d=U
ah=bE
c=0
V=D
O=E
W=F
z=ae
y=dw
h=G
ai=af
aj=ag
goto m
aH:co=ax
cp=I
cq=43
cr=c
cs=P
ct=f
goto y
k: *_i32(a,uint32(b))=ap
Fn13870(m,1,8796251,b)
a=m.M
ge=m.ExcPending
if ge!=0{goto d
}
J=ao
goto j
b:eG= *_i32(a,uint32(d))
cj=0
cR=base.I64_extend_i32_u(eG)
aI:gc=int32(*_u8(a,uint32(base.I32_wrap_i64(cR)&15)+uint32(_consts[44])))
*_u8(a,uint32(cj+b+2063))=uint8(gc)
ba=cj-1
fw=int64(uint64(cR)>>4)
if fw!=0{cj=ba
cR=fw
goto aI
}
bb=0
eH=bb-ba
*_i32(a,uint32(b)+2076)=eH
eI=d+4
eJ=b+16+ba
eK=32
if eG==bb{goto aJ
}
eL=eJ+2046
gd=30768
*_u16(a,uint32(eL))=uint16(gd)
eM=2-ba
*_i32(a,uint32(b)+2076)=eM
p=eL
q=B
r=eI
s=eM
t=c
u=bb
v=eK
w=f
goto a
h:gb= *_i32(a,uint32(d))
*_i32(a,uint32(gb))=C
K=ac+1
L=d+4
aU=c
aV=z
goto r
e:eF=1
*_i32(a,uint32(b)+2076)=eF
ga=37
*_u8(a,uint32(b)+14)=uint8(ga)
ck=b+14
cl=ab
cm=d
cn=eF
goto E
g:eE=1
*_i32(a,uint32(b)+2076)=eE
f9= *_i32(a,uint32(d))
*_u8(a,uint32(b)+14)=uint8(f9)
ck=b+14
cl=aa
cm=d+4
cn=eE
goto E
L:if base.F64_ne(at,at)!=0{eR=an
eS=aG
goto I
}
if base.F64_eq(base.F64_abs(at),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto aK
}
er=1
if uint32(c)<=uint32(er){goto aL
}
es=c
aM:if f==0{goto aN
}
cd=ep
ce=f
aO:if y!=0{goto aP
}
cf=6
aQ:et=46
eu=cd&255
if eu==72{cg=et
goto M
}
if eu==107{cg=et
goto M
}
f3= *_i32(a,uint32(ce))
f4=int32(*_u8(a,uint32(f3)))
cg=f4
M:if uint32((cd-71)&255)<2{goto aR
}
ev=101
aS:ew=Fn13800(m,at,cf,base.I32_extend8_s(cg),ev,cT)
a=m.M
f5=m.ExcPending
if f5!=0{goto d
}
ex=int32(*_u8(a,uint32(ew)))
ch=45
f6=base.B2i32(ex==ch)
a9=ew+f6
ci=Fn37997(m,a9)
a=m.M
*_i32(a,uint32(b)+2076)=ci
if W&1!=0{goto aT
}
ey=0
aU:if V&1!=0{goto aV
}
ez=ey
aW:if ex==ch{goto aX
}
eA=ez
aY:if O&1==0{goto N
}
eB=46
eC=Fn37989(m,a9,eB)
a=m.M
f7=int32(*_u8(a,uint32(eC)))
if f7==eB{goto aZ
}
eD=0
a0:if eD!=0{goto N
}
f8=46
*_u8(a,uint32(a9+ci))=uint8(f8)
*_i32(a,uint32(b)+2076)=ci+1
N:bc=a9
bd=an
be=eA
bf=cf
bg=aG
bh=ce
goto z
aq:eo=(d+7)& -8
gU= *_f64(a,uint32(eo))
an=i
aG=eo+8
ep=au
at=gU
goto L
a1:cc=(d+15)& -16
gP= *_i64(a,uint32(cc))
gQ= *_i64(a,uint32(cc)+8)
gT=Fn38030(m,gP,gQ)
a=m.M
an=A
aG=cc+16
ep=a4
at=gT
goto L
O:if base.F64_ne(aS,aS)!=0{eR=Z
eS=am
goto I
}
if base.F64_eq(base.F64_abs(aS),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{eO=Z
eP=am
goto J
}
if f==0{goto a2
}
ca=ei
aF=f
a3:if y!=0{goto a4
}
ej=6
a5:ek=ca&255
if ek==102{goto a6
}
el=ca
a7:if ek==102{goto a8
}
em=46
a9:cb=Fn11083(m,base.I32_extend8_s(el),aS,O&1,ej,base.I32_extend8_s(em),b+13,cT,b+2076)
a=m.M
fY=m.ExcPending
if fY!=0{goto d
}
fZ=int32(*_u8(a,uint32(b)+13))
if fZ!=0{goto ba
}
if V&1==0{goto bb
}
cu=cb
cv=Z
cw=am
cx=43
cy=c
cz=aF
goto x
ap:eh=(d+7)& -8
gS= *_f64(a,uint32(eh))
Z=i
am=eh+8
ei=au
aS=gS
goto O
bc:b9=(d+15)& -16
gN= *_i64(a,uint32(b9))
gO= *_i64(a,uint32(b9)+8)
gR=Fn38030(m,gN,gO)
a=m.M
Z=A
am=b9+16
ei=a4
aS=gR
goto O
i:b6= *_i32(a,uint32(d))
if b6!=0{goto bd
}
ee=6
*_i32(a,uint32(b)+2076)=ee
ef=9526282
eg=ee
be:p=ef
q=Y
r=d+4
s=eg
t=c
u=0
v=32
w=f
goto a
p:if a7&255==88{goto bf
}
d2=23672544
bg:d3=0
b4=d3
cQ=aR
bh:fP=int32(*_u8(a,uint32(d2+base.I32_wrap_i64(cQ)&15)))
*_u8(a,uint32(b4+b+2063))=uint8(fP)
aD=b4-1
fv=int64(uint64(cQ)>>4)
if fv!=0{b4=aD
cQ=fv
goto bh
}
aE=0-aD
*_i32(a,uint32(b)+2076)=aE
d4=aD+b+2064
if y!=0{goto bi
}
a8=d4
d8=aE
bj:d9=0
if(base.B2i32(aR==0)|(O^-1))&1!=0{goto bk
}
fQ=int32(*_u8(a,uint32(al)))
ea=2
eb=a8-ea
fR=48
*_u8(a,uint32(eb))=uint8(fR)
*_u8(a,uint32(a8-1))=uint8(fQ)
fS= *_i32(a,uint32(b)+2076)
ec=fS+ea
*_i32(a,uint32(b)+2076)=ec
p=eb
q=al
r=aC
s=ec
t=c
u=d9
v=h
w=f
goto a
bl:gM=int64(*_i32(a,uint32(d)))
al=o
a7=bN
aC=d+4
aR=gM
goto p
bm:d1=(d+7)& -8
gL= *_i64(a,uint32(d1))
al=n
a7=bM
aC=d1+8
aR=gL
goto p
bn:d0=(d+7)& -8
gK= *_i64(a,uint32(d0))
al=k
a7=bO
aC=d0+8
aR=gK
goto p
s:gJ=int64(*_u32(a,uint32(d)))
al=b2
a7=b3
aC=d+4
aR=gJ
goto p
q:dR=0
bZ=dR
cP=bu
bo:fL=int32(*_u8(a,uint32(base.I32_wrap_i64(cP)&7)+uint32(_consts[44])))
*_u8(a,uint32(bZ+b+2063))=uint8(fL)
aA=bZ-1
fu=int64(uint64(cP)>>3)
if fu!=0{bZ=aA
cP=fu
goto bo
}
aB=0-aA
*_i32(a,uint32(b)+2076)=aB
dS=aA+b+2064
if y!=0{goto bp
}
a6=dS
dW=aB
bq:b1=0
if O&1==b1{goto H
}
fM=int32(*_u8(a,uint32(a6)))
if fM==48{goto H
}
dX=1
dY=a6-dX
fN=48
*_u8(a,uint32(dY))=uint8(fN)
fO= *_i32(a,uint32(b)+2076)
dZ=fO+dX
*_i32(a,uint32(b)+2076)=dZ
p=dY
q=ay
r=az
s=dZ
t=c
u=b1
v=h
w=f
goto a
br:gI=int64(*_i32(a,uint32(d)))
ay=o
az=d+4
bu=gI
goto q
bs:dQ=(d+7)& -8
gH= *_i64(a,uint32(dQ))
ay=n
az=dQ+8
bu=gH
goto q
bt:dP=(d+7)& -8
gG= *_i64(a,uint32(dP))
ay=k
az=dP+8
bu=gG
goto q
t:gF=int64(*_u32(a,uint32(d)))
ay=bY
az=d+4
bu=gF
goto q
l: *_u8(a,uint32(b)+13)=uint8(ak)
dI=0
bW=dI
bt=aQ
bu:ft=base.I64_div_u_s(bt,int64(10))
fJ=base.I32_wrap_i64(ft*246+bt)+48
*_u8(a,uint32(bW+b+2063))=uint8(fJ)
av=bW-1
if 9<uint64(bt){bW=av
bt=ft
goto bu
}
aw=0-av
*_i32(a,uint32(b)+2076)=aw
dJ=av+b+2064
if y!=0{goto bv
}
ax=dJ
dN=aw
bw:fK=int32(*_u8(a,uint32(I)))
if fK==117{goto bx
}
if ak!=0{goto by
}
if V&1!=0{goto aH
}
if W&1!=0{goto bz
}
dO=0
bA:bc=ax
bd=I
be=dO
bf=c
bg=P
bh=f
goto z
A:fr=63
fs=aP>>(uint(fr)%64)
I=bU
P=bV
aQ=fs^aP-fs
ak=base.I32_wrap_i64(int64(uint64(aP)>>(uint(fr)%64)))
goto l
n:gE=int64(*_i32(a,uint32(d)))
bU=a5
bV=d+4
aP=gE
goto A
bB:dH=(d+7)& -8
gD= *_i64(a,uint32(dH))
bU=n
bV=dH+8
aP=gD
goto A
bC:dG=(d+7)& -8
gC= *_i64(a,uint32(dG))
bU=k
bV=dG+8
aP=gC
goto A
bD:gB=int64(*_i32(a,uint32(d)))
I=o
P=d+4
aQ=gB
ak=0
goto l
bE:dF=(d+7)& -8
gA= *_i64(a,uint32(dF))
I=n
P=dF+8
aQ=gA
ak=0
goto l
bF:dE=(d+7)& -8
gz= *_i64(a,uint32(dE))
I=k
P=dE+8
aQ=gz
ak=0
goto l
u:gy=int64(*_u32(a,uint32(d)))
I=bT
P=d+4
aQ=gy
ak=0
goto l
f:bP= *_i32(a,uint32(d))
fG=int32(*_u8(a,uint32(bP)+8))
if fG==6{goto bG
}
dB=Fn13655(m,bP)
a=m.M
fI=m.ExcPending
if fI!=0{goto d
}
dC=dB
bQ=dB
bH:bR= *_i32(a,uint32(bQ)+16)
if uint32(c)<uint32(bR){goto bI
}
dD=bR
bJ:if y!=0{goto bK
}
bS=bR
bL: *_i32(a,uint32(b)+2076)=bS
Q=bQ+20
bi=X
bj=d+4
R=bS
bk=c
bl=0
S=dC
aq=h
bm=f
goto v
bM:k=e+2
bO=int32(*_u8(a,uint32(k)))
switch bO{case 0:goto c
default:J=k
goto j
case 37:ab=k
goto e
case 69,70,71,72,101,102,103,107:ao=k
ap=bO
goto k
case 88,120:goto bn
case 90:X=k
goto f
case 99:aa=k
goto g
case 100,105:goto bC
case 110:ac=k
goto h
case 111:goto bt
case 112:B=k
goto b
case 115:Y=k
goto i
case 117:goto bF
}
am:bN=int32(*_u8(a,uint32(e)+1))
o=e+1
switch bN{case 0:goto c
default:J=o
goto j
case 37:ab=o
goto e
case 69,70,71,72,101,102,103,107:ao=o
ap=bN
goto k
case 88,120:goto bl
case 90:X=o
goto f
case 99:aa=o
goto g
case 100,105:a5=o
goto n
case 110:ac=o
goto h
case 111:goto br
case 112:B=o
goto b
case 115:Y=o
goto i
case 117:goto bD
}
aj:bM=int32(*_u8(a,uint32(e)+1))
n=e+1
switch bM{case 0:goto c
default:J=n
goto j
case 37:ab=n
goto e
case 69,70,71,72,101,102,103,107:ao=n
ap=bM
goto k
case 88,120:goto bm
case 90:X=n
goto f
case 99:aa=n
goto g
case 100,105:goto bB
case 110:ac=n
goto h
case 111:goto bs
case 112:B=n
goto b
case 115:Y=n
goto i
case 117:goto bE
}
an:bL=int32(*_u8(a,uint32(e)+1))
l=e+1
switch bL{case 0:goto c
default:J=l
goto j
case 37:ab=l
goto e
case 69,70,71,72,101,102,103,107:ao=l
ap=bL
goto k
case 88,120:b2=l
b3=bL
goto s
case 90:X=l
goto f
case 99:aa=l
goto g
case 100,105:a5=l
goto n
case 110:ac=l
goto h
case 111:bY=l
goto t
case 112:B=l
goto b
case 115:Y=l
goto i
case 117:bT=l
goto u
}
ai:bK=int32(*_u8(a,uint32(e)+1))
fE=base.B2i32(bK==104)
if bK==104{goto bN
}
dz=1
bO:fF=int32(*_u8(a,uint32(e+dz)))
if bK==104{goto bP
}
dA=e+1
bQ:i=dA
au=fF
goto ao
ah:a4=int32(*_u8(a,uint32(e)+1))
A=e+1
switch a4{case 0:goto c
default:J=A
goto j
case 37:ab=A
goto e
case 69,70,101,102:goto bc
case 71,72,103,107:goto a1
case 88,100,105,111,117,120:ao=A
ap=a4
goto k
case 90:X=A
goto f
case 99:aa=A
goto g
case 110:ac=A
goto h
case 112:B=A
goto b
case 115:Y=A
goto i
}
ak:fD=int32(*_u8(a,uint32(e)+1))
if fD==108{goto bM
}
j=e+1
bJ=int32(*_u8(a,uint32(j)))
switch bJ{case 0:goto c
default:J=j
goto j
case 37:ab=j
goto e
case 69,70,71,72,101,102,103,107:ao=j
ap=bJ
goto k
case 88,120:b2=j
b3=bJ
goto s
case 90:X=j
goto f
case 99:aa=j
goto g
case 100,105:a5=j
goto n
case 110:ac=j
goto h
case 111:bY=j
goto t
case 112:B=j
goto b
case 115:Y=j
goto i
case 117:bT=j
goto u
}
al:fB=int32(*_u8(a,uint32(e)+1))
dy=fB-100
if 20<uint32(dy){B=e
goto b
}
if int32(1)<<(uint(dy)%32)&1181697==0{B=e
goto b
}
Fn13872(m,16,9190830,0)
a=m.M
fC=m.ExcPending
if fC!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
d:return 0
bN:dz=2
goto bO
bP:dA=e+2
goto bQ
bG:fH= *_i32(a,uint32(bP))
dC=0
bQ=fH
goto bH
bI:dD=c
goto bJ
bK:bS=dD
goto bL
bv:if uint32(aw)<uint32(c){goto bR
}
dM=dJ
bX=aw
bS: *_i32(a,uint32(b)+2076)=bX
ax=dM
dN=bX
goto bw
bR:dK=dI-c+bv+av+aw
dL=av+c
if dL!=0{goto bT
}
bU:dM=dK
bX=c
goto bS
bT:base.MemoryFill(m,dK,int32(48),dL)
goto bU
bx:Q=ax
bi=I
bj=P
R=dN
bk=c
bl=0
S=0
aq=h
bm=f
goto v
by:co=ax
cp=I
cq=45
cr=c
cs=P
ct=f
goto y
bz:dO=32
goto bA
bp:if uint32(aB)<uint32(c){goto bV
}
dV=dS
b0=aB
bW: *_i32(a,uint32(b)+2076)=b0
a6=dV
dW=b0
goto bq
bV:dT=dR-c+bv+aA+aB
dU=aA+c
if dU!=0{goto bX
}
bY:dV=dT
b0=c
goto bW
bX:base.MemoryFill(m,dT,int32(48),dU)
goto bY
bf:d2=23672576
goto bg
bi:if uint32(aE)<uint32(c){goto bZ
}
d7=d4
b5=aE
b0: *_i32(a,uint32(b)+2076)=b5
a8=d7
d8=b5
goto bj
bZ:d5=d3-c+bv+aD+aE
d6=aD+c
if d6!=0{goto b1
}
b2:d7=d5
b5=c
goto b0
b1:base.MemoryFill(m,d5,int32(48),d6)
goto b2
bk:Q=a8
bi=al
bj=aC
R=d8
bk=c
bl=d9
S=0
aq=h
bm=f
goto v
bd:b7=Fn37997(m,b6)
a=m.M
if uint32(c)<uint32(b7){goto b3
}
ed=b7
b4:if y!=0{goto b5
}
b8=b7
b6: *_i32(a,uint32(b)+2076)=b8
ef=b6
eg=b8
goto be
b3:ed=c
goto b4
b5:b8=ed
goto b6
a2:fT=Fn14214(m)
a=m.M
fU=m.ExcPending
if fU!=0{goto d
}
fV=int32(*_u8(a,uint32(Z)))
ca=fV
aF=fT
goto a3
a4:ej=c
goto a5
a6:el=70
goto a7
a8:fW= *_i32(a,uint32(aF))
fX=int32(*_u8(a,uint32(fW)))
em=fX
goto a9
ba:cu=cb
cv=Z
cw=am
cx=45
cy=c
cz=aF
goto x
bb:if W&1!=0{goto b7
}
en=0
b8:bc=cb
bd=Z
be=en
bf=c
bg=am
bh=aF
goto z
b7:en=32
goto b8
aK:if base.F64_gt(at,float64(0))!=0{eO=an
eP=aG
goto J
}
eq=4
*_i32(a,uint32(b)+2076)=eq
p=9285247
q=an
r=aG
s=eq
t=c
u=0
v=h
w=f
goto a
aL:es=er
goto aM
aN:f0=Fn14214(m)
a=m.M
f1=m.ExcPending
if f1!=0{goto d
}
f2=int32(*_u8(a,uint32(an)))
cd=f2
ce=f0
goto aO
aP:cf=es
goto aQ
aR:ev=69
goto aS
aT:ey=32
goto aU
aV:ez=43
goto aW
aX:eA=ch
goto aY
aZ:eD=eC
goto a0
aJ:p=eJ+2048
q=B
r=eI
s=eH
t=c
u=bb
v=eK
w=f
goto a
ar:if uint32(g)<uint32(x){goto b9
}
eW=g
eX=R
ca:bn=1
eY=eX-bn
*_i32(a,uint32(b)+2076)=eY
eZ=Q+bn
e0=eY
e1=eW
e2=z-bn
e3=C+bn
goto as
b9:gk=int32(*_u8(a,uint32(Q)))
*_u8(a,uint32(g))=uint8(gk)
gl= *_i32(a,uint32(b)+2076)
eW=g+1
eX=gl
goto ca
au: *_u8(a,uint32(aH))=uint8(aq)
gm= *_i32(a,uint32(b)+2076)
bo=gm
cB=aH+1
goto av
aw:e8=T&3
if e8==0{goto cb
}
cD=bp
e9=T
aJ=aI
fa=e8
cc:if uint32(aJ)<uint32(x){goto cd
}
cE=aJ
ce:cF=1
fb=e9-cF
fc=cD+cF
fd=fa-cF
if fd!=0{cD=fc
e9=fb
aJ=cE
fa=fd
goto cc
}
fe=fc
ff=fb
cG=cE
cf:if 4<=uint32(T){goto cg
}
fk=cG
ch:gt= *_i32(a,uint32(b)+2076)
br=fk
bs=T+bq
cI=gt
goto ax
cb:fe=bp
ff=T
cG=aI
goto cf
cd:gn=int32(*_u8(a,uint32(cD)))
*_u8(a,uint32(aJ))=uint8(gn)
cE=aJ+1
goto ce
cg:as=fe
fg=ff
aK=cG
ci:if uint32(aK)<uint32(x){goto cj
}
aL=aK
ck:if uint32(aL)<uint32(x){goto cl
}
aM=aL
cm:if uint32(aM)<uint32(x){goto cn
}
aN=aM
co:if uint32(aN)<uint32(x){goto cp
}
cH=aN
cq:fi=4
fj=fg-fi
if fj!=0{as=as+fi
fg=fj
aK=cH
goto ci
}
fk=cH
goto ch
cj:gp=int32(*_u8(a,uint32(as)))
*_u8(a,uint32(aK))=uint8(gp)
aL=aK+1
goto ck
cl:fh=1
gq=int32(*_u8(a,uint32(as+fh)))
*_u8(a,uint32(aL))=uint8(gq)
aM=aL+fh
goto cm
cn:gr=int32(*_u8(a,uint32(as+2)))
*_u8(a,uint32(aM))=uint8(gr)
aN=aM+1
goto co
cp:gs=int32(*_u8(a,uint32(as+3)))
*_u8(a,uint32(aN))=uint8(gs)
cH=aN+1
goto cq
az: *_u8(a,uint32(aO))=uint8(aq)
gu= *_i32(a,uint32(b)+2076)
cJ=gu
cK=aO+1
goto aA
}
func Fn23721(m*base.Module,l0 int32){a:=m.M
var U,c,b,h,cE,a8,cF,e,p,am,v,an,cG,a9,ba,bb int32
var bc,bd,cH,be,bf,ao,cI,V,j,l,cJ,bg,ap,bh,bi,bj int32
var bk,bl,bm,cK,bn,bo,bp,cL,bq,aq,ar,br,bs,n,k,bt int32
var as,cM,cN,cO,cP,w,bu,s,cQ,cR,at,bv,au,cS,bw,cT int32
var cU,cV,W,bx,by,bz,av,cW,cX,cY,cZ,x,t,c0,c1,c2 int32
var c3,y,bA,bB,aw,c4,c5,c6,c7,z,bC,ax,c8,c9,da,db int32
var A,ay,dc,az,X,dd,Y,aA,aB,de,bD,df,dg,dh,bE,di int32
var dj,bF,dk,g,bG,Z,dl,dm,dn,do,B,bH,aa,dp,aC,dq int32
var dr,ds,dt,C,bI,du,dv,dw,bJ,o,dx,dy,dz,dA,dB,dC int32
var dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,bK,dQ,aD int32
var D,dR,dS,dT,dU,E,aE,dV,bL,dW,dX,dY,ab,bM,dZ,d0 int32
var d1,d2,bN,d3,d4,bO,bP,ac,d5,d6,d7,d8,d9,bQ,ad,ea int32
var eb,ec,ed,F,bR,aF,ee,ef,eg,bS,bT,bU,aG,eh,aH,ei int32
var aI,ej,aJ,ek,el,em,G,d,aK,ae,bV,aL,af,bW,en,bX int32
var bY,eo,f,bZ,aM,ep,b0,eq,er,es,ag,b1,et,eu,b2,b3 int32
var aN,ev,ew,ex,ey,ez,H,eA,aO,eB,eC,eD,eE,ah,b4,b5 int32
var aP,eF,eG,eH,eI,I,eJ,b6,aQ,eK,eL,eM,eN,J,aR,eO int32
var eP,eQ,eR,K,b7,b8,b9,aS,eS,eT,eU,eV,L,ca,cb,ai int32
var eW,eX,eY,eZ,e0,cc,e1,e2,cd,ce,aT,aj,cf,e3,cg,ch int32
var e4,i,u,ci,aU,e5,cj,e6,e7,e8,ak,ck,e9,cl,cm,aV int32
var fa,fb,fc,fd,N,aW,fe,ff,fg,fh,O,cn,co,aX,aY,fi int32
var fj,fk,fl,P,cp,cq,fm,cr,cs,fn,q,fo,ct,aZ,fp,fq int32
var fr,fs,Q,a0,a1,ft,fu,fv,fw,r,a2,a3,fx,a4,fy,fz int32
var fA,fB,R,cu,cv,a5,fC,fD,fE,fF,S,cw,cx,al,fG,fH int32
var fI,fJ,fK,cy,a6,cz,fL,cA,cB,cC,a7,fM,fN,fO,fP,T int32
var cD int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cN,cT,cX,c1,c5,c9,dr,dI,dK,dS,dW,eb,eq,ew,eC,eG
_,_,_,_,_,_,_,_,_,_,_,_=eL,eP,eT,e6,fb,ff,fj,fq,fu,fz,fD,fN
U=0
c= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0)+4)
cE= *_i32(a,uint32(h)+88)
if cE!=0{goto q
}
G=c+136
d=h
r:aK= *_i32(a,uint32(d)+44)
ae= *_i32(a,uint32(aK)+32)
if base.B2i32(ae!=24582400)&base.B2i32(ae!=24582410)==0{goto s
}
if base.B2i32(ae!=24582177)&base.B2i32(ae!=24582182)!=0{goto c
}
e1= *_i32(a,uint32(d)+72)
e2= *_i32(a,uint32(e1)+20)
cd= *_i32(a,uint32(e2))
ce= *_i32(a,uint32(c)+64)
aT=ce-1
*_i32(a,uint32(c)+64)=aT
aj= *_i32(a,uint32(d)+60)
cf=int32(*_u8(a,uint32(c)+19))
if cf==0{goto t
}
ch=cf-1
*_u8(a,uint32(c)+19)=uint8(ch)
e4= *_i32(a,uint32(G+ch&255<<2))
i=e4
u:u= *_i32(a,uint32(h)+48)
if cd<=2{goto v
}
e9= *_i32(a,uint32(d)+80)
cl=e9+2
cm= *_i32(a,uint32(d)+56)
aV= *_i32(a,uint32(b)+108)
fa= *_i32(a,uint32(b)+112)
if fa<=aV{goto w
}
*_i32(a,uint32(b)+108)=aV+1
fd= *_i32(a,uint32(b)+104)
N=fd+aV*20
*_i32(a,uint32(N)+16)=0
*_i32(a,uint32(N)+12)=cm
*_i32(a,uint32(N)+8)=cl
*_i32(a,uint32(N)+4)=u
*_i32(a,uint32(N))=96
h:aW= *_i32(a,uint32(b)+108)
fe= *_i32(a,uint32(b)+112)
if fe<=aW{goto x
}
*_i32(a,uint32(b)+108)=aW+1
fh= *_i32(a,uint32(b)+104)
O=fh+aW*20
cn=0
*_i32(a,uint32(O)+16)=cn
*_i32(a,uint32(O)+12)=cn
*_i32(a,uint32(O)+8)=i
*_i32(a,uint32(O)+4)=u
*_i32(a,uint32(O))=137
y:co= *_i32(a,uint32(aK)+32)
if cd<=1{goto z
}
cq=int32(*_u8(a,uint32(c)+19))
if cq==0{goto A
}
cs=cq-1
*_u8(a,uint32(c)+19)=uint8(cs)
fn= *_i32(a,uint32(G+cs&255<<2))
q=fn
B:fo= *_i32(a,uint32(d)+80)
ct=fo+1
aZ= *_i32(a,uint32(b)+108)
fp= *_i32(a,uint32(b)+112)
if fp<=aZ{goto C
}
*_i32(a,uint32(b)+108)=aZ+1
fs= *_i32(a,uint32(b)+104)
Q=fs+aZ*20
*_i32(a,uint32(Q)+16)=0
*_i32(a,uint32(Q)+12)=q
*_i32(a,uint32(Q)+8)=ct
*_i32(a,uint32(Q)+4)=u
*_i32(a,uint32(Q))=96
D:if co==24582177{goto E
}
a0=108
F:a1= *_i32(a,uint32(b)+108)
ft= *_i32(a,uint32(b)+112)
if ft<=a1{goto G
}
*_i32(a,uint32(b)+108)=a1+1
fw= *_i32(a,uint32(b)+104)
r=fw+a1*20
a2=0
*_i32(a,uint32(r)+16)=a2
*_i32(a,uint32(r)+12)=i
*_i32(a,uint32(r)+8)=i
*_i32(a,uint32(r)+4)=q
*_u16(a,uint32(r)+2)=uint16(a2)
*_u8(a,uint32(r))=uint8(a0)
*_u8(a,uint32(r)+1)=uint8(a2)
H:if q==0{goto e
}
a3=int32(*_u8(a,uint32(c)+19))
if 7<uint32(a3){goto e
}
fx=a3+1
*_u8(a,uint32(c)+19)=uint8(fx)
*_i32(a,uint32(G+a3<<2))=q
e:a4= *_i32(a,uint32(b)+108)
fy= *_i32(a,uint32(b)+112)
if fy<=a4{goto I
}
*_i32(a,uint32(b)+108)=a4+1
fB= *_i32(a,uint32(b)+104)
R=fB+a4*20
*_i32(a,uint32(R)+16)=0
*_i32(a,uint32(R)+12)=i
*_i32(a,uint32(R)+8)=aT
*_i32(a,uint32(R)+4)=aj
*_i32(a,uint32(R))=30
J:cu= *_i32(a,uint32(d)+56)
cv= *_i32(a,uint32(d)+80)
a5= *_i32(a,uint32(b)+108)
fC= *_i32(a,uint32(b)+112)
if fC<=a5{goto K
}
*_i32(a,uint32(b)+108)=a5+1
fF= *_i32(a,uint32(b)+104)
S=fF+a5*20
*_i32(a,uint32(S)+16)=0
*_i32(a,uint32(S)+12)=cu
*_i32(a,uint32(S)+8)=cv
*_i32(a,uint32(S)+4)=aj
*_i32(a,uint32(S))=96
L:cw=0
cx=cw-ce
al= *_i32(a,uint32(b)+12)
fG= *_i32(a,uint32(al)+64)
fH= *_i32(a,uint32(al)+68)
if fG+fH<cw{goto M
}
fJ= *_i32(a,uint32(al)+72)
fK= *_i32(a,uint32(b)+108)
*_i32(a,uint32(fJ+cx<<2))=fK
N:if i==0{goto c
}
cy=int32(*_u8(a,uint32(c)+19))
if 7<uint32(cy){goto c
}
a6=cy
cz=i
O:fL=a6+1
*_u8(a,uint32(c)+19)=uint8(fL)
*_i32(a,uint32(G+a6<<2))=cz
c:cA= *_i32(a,uint32(d)+36)
if cA!=0{d=cA
goto r
}
P:cB= *_i32(a,uint32(l0)+12)
cC= *_i32(a,uint32(l0)+16)
a7= *_i32(a,uint32(b)+108)
fM= *_i32(a,uint32(b)+112)
if fM<=a7{goto Q
}
*_i32(a,uint32(b)+108)=a7+1
fP= *_i32(a,uint32(b)+104)
T=fP+a7*20
cD=0
*_i32(a,uint32(T)+16)=cD
*_i32(a,uint32(T)+12)=cD
*_i32(a,uint32(T)+8)=cB
*_i32(a,uint32(T)+4)=cC
*_i32(a,uint32(T))=10
return
q:a8= *_i32(a,uint32(h)+12)
if a8!=0{goto R
}
e=0
S:p= *_i32(a,uint32(h)+60)
am= *_i32(a,uint32(c)+64)
v=am-2
*_i32(a,uint32(c)+64)=v
an=int32(*_u8(a,uint32(c)+19))
if an==0{goto T
}
ba=an-1
*_u8(a,uint32(c)+19)=uint8(ba)
bb=ba&255
bc= *_i32(a,uint32(c+bb<<2)+136)
if bb!=0{goto U
}
bd=bc
V:cH= *_i32(a,uint32(c)+48)
be=cH+1
*_i32(a,uint32(c)+48)=be
V=0
j=be
l=bd
W:if e==0{goto X
}
if e==1{goto Y
}
ap= *_i32(a,uint32(c)+32)
if ap<e{goto Z
}
bh=ap-e
*_i32(a,uint32(c)+32)=bh
bi= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=bi+e
aq=bh
ar=bi
aa:if e<=aq{goto ab
}
bs= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+48)=bs+e
n=ar
k=bs+1
f:bt= *_i32(a,uint32(h)+48)
as= *_i32(a,uint32(b)+108)
cM= *_i32(a,uint32(b)+112)
if cM<=as{goto ac
}
*_i32(a,uint32(b)+108)=as+1
cP= *_i32(a,uint32(b)+104)
w=cP+as*20
bu=0
*_i32(a,uint32(w)+16)=bu
*_i32(a,uint32(w)+12)=bu
*_i32(a,uint32(w)+8)=l
*_i32(a,uint32(w)+4)=bt
*_i32(a,uint32(w))=137
ad:s=am-1
cQ= *_i32(a,uint32(h)+48)
Fn23767(m,l0,cQ,n)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
at=h
ae:bv= *_i32(a,uint32(at)+52)
au= *_i32(a,uint32(b)+108)
cS= *_i32(a,uint32(b)+112)
if cS<=au{goto af
}
*_i32(a,uint32(b)+108)=au+1
cV= *_i32(a,uint32(b)+104)
W=cV+au*20
bx=0
*_i32(a,uint32(W)+16)=bx
*_i32(a,uint32(W)+12)=bx
*_i32(a,uint32(W)+8)=bv
*_i64(a,uint32(W))=77
ag:by= *_i32(a,uint32(at)+36)
if by!=0{at=by
goto ae
}
bz= *_i32(a,uint32(h)+88)
av= *_i32(a,uint32(b)+108)
cW= *_i32(a,uint32(b)+112)
if cW<=av{goto ah
}
*_i32(a,uint32(b)+108)=av+1
cZ= *_i32(a,uint32(b)+104)
x=cZ+av*20
*_i32(a,uint32(x)+16)=0
*_i32(a,uint32(x)+12)=bz
*_i32(a,uint32(x)+8)=v
*_i32(a,uint32(x)+4)=p
*_i32(a,uint32(x))=23
ai:t= *_i32(a,uint32(b)+108)
c0= *_i32(a,uint32(b)+112)
if c0<=t{goto aj
}
*_i32(a,uint32(b)+108)=t+1
c3= *_i32(a,uint32(b)+104)
y=c3+t*20
bA=0
*_i32(a,uint32(y)+16)=bA
*_i32(a,uint32(y)+12)=bA
*_i32(a,uint32(y)+8)=j
*_i32(a,uint32(y)+4)=p
*_i32(a,uint32(y))=137
ak:bB= *_i32(a,uint32(h)+92)
aw= *_i32(a,uint32(b)+108)
c4= *_i32(a,uint32(b)+112)
if c4<=aw{goto al
}
*_i32(a,uint32(b)+108)=aw+1
c7= *_i32(a,uint32(b)+104)
z=c7+aw*20
*_i32(a,uint32(z)+16)=0
*_i32(a,uint32(z)+12)=j
*_i32(a,uint32(z)+8)=v
*_i32(a,uint32(z)+4)=bB
*_i32(a,uint32(z))=55
am:bC=int32(*_u8(a,uint32(h)+20))
switch bC-67{case 0:goto g
default:case 19:goto an
}
ay= *_i32(a,uint32(h)+12)
if ay!=0{goto ao
}
g=U
bG=bC
ap:if bG&255!=95{aa=U
goto k
}
Z= *_i32(a,uint32(b)+108)
dl= *_i32(a,uint32(b)+112)
if dl<=Z{goto aq
}
*_i32(a,uint32(b)+108)=Z+1
do= *_i32(a,uint32(b)+104)
B=do+Z*20
bH=0
*_i32(a,uint32(B)+16)=bH
*_i32(a,uint32(B)+12)=j
*_i32(a,uint32(B)+8)=bH
*_i32(a,uint32(B)+4)=l
*_i32(a,uint32(B))=54
aa=Z
k:if g!=0{goto ar
}
aE= *_i32(a,uint32(b)+108)
dV= *_i32(a,uint32(b)+112)
if dV<=aE{goto as
}
*_i32(a,uint32(b)+108)=aE+1
dY= *_i32(a,uint32(b)+104)
ab=dY+aE*20
bM=0
*_i32(a,uint32(ab)+16)=bM
*_i32(a,uint32(ab)+12)=bM
*_i32(a,uint32(ab)+8)=s
*_i64(a,uint32(ab))=9
i:if aa==0{goto g
}
dZ= *_i32(a,uint32(b)+108)
d0= *_i32(a,uint32(b))
d1=int32(*_u8(a,uint32(d0)+87))
if d1!=0{goto at
}
d2= *_i32(a,uint32(b)+104)
bN=d2+aa*20
au: *_i32(a,uint32(bN)+8)=dZ
g:d3= *_i32(a,uint32(l0)+20)
Fn23768(m,l0,h,p,0,d3)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
bO=0
bP=bO-am
ac= *_i32(a,uint32(b)+12)
d5= *_i32(a,uint32(ac)+64)
d6= *_i32(a,uint32(ac)+68)
if d5+d6<bO{goto av
}
d9= *_i32(a,uint32(ac)+72)
bQ= *_i32(a,uint32(b)+108)
*_i32(a,uint32(d9+bP<<2))=bQ
ad=bQ
aw:ea= *_i32(a,uint32(b)+112)
if ea<=ad{goto ax
}
*_i32(a,uint32(b)+108)=ad+1
ed= *_i32(a,uint32(b)+104)
F=ed+ad*20
bR=0
*_i32(a,uint32(F)+16)=bR
*_i32(a,uint32(F)+12)=bR
*_i32(a,uint32(F)+8)=t
*_i32(a,uint32(F)+4)=p
*_i32(a,uint32(F))=40
ay:aF= *_i32(a,uint32(b)+108)
ee= *_i32(a,uint32(b))
ef=int32(*_u8(a,uint32(ee)+87))
if ef!=0{goto az
}
eg= *_i32(a,uint32(b)+104)
bS=20
bT=eg+t*bS
*_i32(a,uint32(bT-12))=aF
bU=bT+bS
aA: *_i32(a,uint32(bU)+8)=aF
if j==0{goto l
}
aG=int32(*_u8(a,uint32(c)+19))
if 7<uint32(aG){goto l
}
eh=aG+1
*_u8(a,uint32(c)+19)=uint8(eh)
*_i32(a,uint32(c+aG<<2)+136)=j
l:if l==0{goto m
}
aH=int32(*_u8(a,uint32(c)+19))
if 7<uint32(aH){goto m
}
ei=aH+1
*_u8(a,uint32(c)+19)=uint8(ei)
*_i32(a,uint32(c+aH<<2)+136)=l
m:if e==0{goto d
}
if e==1{goto aB
}
el= *_i32(a,uint32(c)+32)
if e<=el{goto d
}
*_i32(a,uint32(c)+36)=k
*_i32(a,uint32(c)+32)=e
d:Fn23720(m,l0,1)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
goto P
R:cF= *_i32(a,uint32(a8))
e=cF
goto S
U:bf=2
ao=an-bf
*_u8(a,uint32(c)+19)=uint8(ao)
cI= *_i32(a,uint32(c+ao&255<<(uint(bf)%32))+136)
V=ao
j=cI
l=bc
goto W
T:cG= *_i32(a,uint32(c)+48)
a9=cG+1
*_i32(a,uint32(c)+48)=a9
bd=a9
goto V
X:n=U
k=U
goto f
Z:bq= *_i32(a,uint32(c)+48)
*_i32(a,uint32(c)+48)=bq+e
aq=ap
ar=bq+1
goto aa
aC:bo=2
bp=V-bo
*_u8(a,uint32(c)+19)=uint8(bp)
cL= *_i32(a,uint32(c+bp&255<<(uint(bo)%32))+136)
n=bl
k=cL
goto f
n:cK= *_i32(a,uint32(c)+48)
bn=cK+1
*_i32(a,uint32(c)+48)=bn
n=bm
k=bn
goto f
aD:bj=V-1
*_u8(a,uint32(c)+19)=uint8(bj)
bk=bj&255
bl= *_i32(a,uint32(c+bk<<2)+136)
if bk!=0{goto aC
}
bm=bl
goto n
Y:if V&255!=0{goto aD
}
cJ= *_i32(a,uint32(c)+48)
bg=cJ+1
*_i32(a,uint32(c)+48)=bg
bm=bg
goto n
ab: *_i32(a,uint32(c)+32)=aq-e
br= *_i32(a,uint32(c)+36)
*_i32(a,uint32(c)+36)=br+e
n=ar
k=br
goto f
ac:cN=Fn23055(m,b,137,bt,l,0)
a=m.M
cO=m.ExcPending
if cO==0{goto ad
}
a:return
af:bw=0
cT=Fn23055(m,b,77,bw,bv,bw)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto ag
ah:cX=Fn23055(m,b,23,p,v,bz)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
goto ai
aj:c1=Fn23055(m,b,137,p,j,0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
goto ak
al:c5=Fn23055(m,b,55,bB,v,j)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
goto am
an:ax= *_i32(a,uint32(b)+108)
c8= *_i32(a,uint32(b)+112)
if!(c8<=ax){*_i32(a,uint32(b)+108)=ax+1
db= *_i32(a,uint32(b)+104)
A=db+ax*20
*_i32(a,uint32(A)+16)=0
*_i32(a,uint32(A)+12)=j
*_i32(a,uint32(A)+8)=s
*_i32(a,uint32(A)+4)=l
*_i32(a,uint32(A))=54
goto g
}
c9=Fn23055(m,b,54,l,s,j)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto g
ao:dc= *_i32(a,uint32(c))
az= *_i32(a,uint32(ay))
X=Fn23568(m,dc,az,1)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if az<=0{goto o
}
if X==0{goto o
}
Y=ay+8
aA=0
aB=X+20
aE:de= *_i32(a,uint32(Y))
bD=Fn23081(m,c,de)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if bD!=0{goto aF
}
dg= *_i32(a,uint32(c))
dh= *_i32(a,uint32(dg)+8)
bE=dh
aG: *_i32(a,uint32(aB))=bE
di= *_i32(a,uint32(X)+16)
dj=int32(*_u8(a,uint32(Y+8)))
*_u8(a,uint32(di+aA))=uint8(dj)
bF=aA+1
if az!=bF{Y=Y+16
aA=bF
aB=aB+4
goto aE
}
o:dk=int32(*_u8(a,uint32(h)+20))
g=X
bG=dk
goto ap
aF:bE=bD
goto aG
aq:dm=Fn23055(m,b,54,l,0,j)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
aa=dm
goto k
ar:Fn23767(m,l0,p,k)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
aC= *_i32(a,uint32(b)+108)
dq= *_i32(a,uint32(b)+112)
if dq<=aC{goto aH
}
*_i32(a,uint32(b)+108)=aC+1
dt= *_i32(a,uint32(b)+104)
C=dt+aC*20
*_i32(a,uint32(C)+16)=0
*_i32(a,uint32(C)+12)=e
*_i32(a,uint32(C)+8)=n
*_i32(a,uint32(C)+4)=k
*_i32(a,uint32(C))=92
aI:bI= *_i32(a,uint32(b))
du=int32(*_u8(a,uint32(bI)+87))
if du!=0{goto aJ
}
dO= *_i32(a,uint32(b)+104)
dP= *_i32(a,uint32(b)+108)
bK=dO+dP*20
*_i32(a,uint32(bK-4))=g
dQ=247
*_u8(a,uint32(bK-19))=uint8(dQ)
b:aD= *_i32(a,uint32(b)+108)
D=aD+1
dR= *_i32(a,uint32(b)+112)
if dR<=aD{goto aK
}
*_i32(a,uint32(b)+108)=D
dU= *_i32(a,uint32(b)+104)
E=dU+aD*20
*_i32(a,uint32(E)+16)=0
*_i32(a,uint32(E)+12)=D
*_i32(a,uint32(E)+8)=s
*_i32(a,uint32(E)+4)=D
*_i32(a,uint32(E))=14
goto i
aH:dr=Fn23055(m,b,92,k,n,e)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
goto aI
aJ:dv= *_i32(a,uint32(bI)+528)
if dv!=0{goto b
}
dw= *_i32(a,uint32(g))
bJ=dw-1
*_i32(a,uint32(g))=bJ
if bJ!=0{goto b
}
o= *_i32(a,uint32(g)+12)
dx= *_i32(a,uint32(o)+356)
if uint32(dx)<=uint32(g){goto aL
}
dy= *_i32(a,uint32(o)+348)
if uint32(dy)<=uint32(g){goto aM
}
dA= *_i32(a,uint32(o)+352)
if!(uint32(g)<uint32(dA)){dB= *_i32(a,uint32(o)+336)
*_i32(a,uint32(g))=dB
*_i32(a,uint32(o)+336)=g
goto b
}
aL:dC= *_i32(a,uint32(o)+528)
if dC!=0{goto aN
}
dE= *(*int32)(unsafe.Add(a,_consts[45]))
if dE!=0{goto aO
}
aP:dM= *(*int32)(unsafe.Add(a,_consts[46]))
m.T0[dM].(func(*base.Module,int32))(m,g)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto b
aM:dz= *_i32(a,uint32(o)+344)
*_i32(a,uint32(g))=dz
*_i32(a,uint32(o)+344)=g
goto b
aN:Fn22852(m,o,g)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto b
aO:dF= *(*int32)(unsafe.Add(a,_consts[47]))
dG=m.T0[dF].(func(*base.Module,int32)int32)(m,g)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI=28166848
dJ= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[48]))=dJ-dG
dK=28166884
dL= *(*int32)(unsafe.Add(a,_consts[49]))
*(*int32)(unsafe.Add(a,_consts[49]))=dL-1
goto aP
aK:dS=Fn23055(m,b,14,D,s,D)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto i
as:bL=0
dW=Fn23055(m,b,9,bL,s,bL)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
goto i
at:bN=28167352
goto au
av:Fn23618(m,ac,b,bP)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8= *_i32(a,uint32(b)+108)
ad=d8
goto aw
ax:eb=Fn23055(m,b,40,p,t,0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto ay
az: *(*int32)(unsafe.Add(a,_consts[50]))=aF
bU=28167352
goto aA
aB:if k==0{goto p
}
aI=int32(*_u8(a,uint32(c)+19))
if 7<uint32(aI){goto p
}
ej=aI+1
*_u8(a,uint32(c)+19)=uint8(ej)
*_i32(a,uint32(c+aI<<2)+136)=k
p:if n==0{goto d
}
aJ=int32(*_u8(a,uint32(c)+19))
if 7<uint32(aJ){goto d
}
ek=aJ+1
*_u8(a,uint32(c)+19)=uint8(ek)
*_i32(a,uint32(c+aJ<<2)+136)=n
goto d
s:bV= *_i32(a,uint32(c)+64)
aL=bV-1
*_i32(a,uint32(c)+64)=aL
af= *_i32(a,uint32(d)+60)
bW=int32(*_u8(a,uint32(c)+19))
if bW==0{goto aQ
}
bY=bW-1
*_u8(a,uint32(c)+19)=uint8(bY)
eo= *_i32(a,uint32(G+bY&255<<2))
f=eo
aR:bZ= *_i32(a,uint32(d)+56)
aM= *_i32(a,uint32(b)+108)
ep= *_i32(a,uint32(b)+112)
if ep<=aM{goto aS
}
*_i32(a,uint32(b)+108)=aM+1
es= *_i32(a,uint32(b)+104)
ag=es+aM*20
b1=0
*_i32(a,uint32(ag)+16)=b1
*_i32(a,uint32(ag)+12)=b1
*_i32(a,uint32(ag)+8)=bZ
*_i64(a,uint32(ag))=77
aT:et= *_i32(a,uint32(aK)+32)
if et==24582400{goto aU
}
aO= *_i32(a,uint32(b)+108)
eB= *_i32(a,uint32(b)+112)
if eB<=aO{goto aV
}
*_i32(a,uint32(b)+108)=aO+1
eE= *_i32(a,uint32(b)+104)
ah=eE+aO*20
b4=0
*_i32(a,uint32(ah)+16)=b4
*_i32(a,uint32(ah)+12)=b4
*_i32(a,uint32(ah)+8)=f
*_i64(a,uint32(ah))=4294967369
j:b5= *_i32(a,uint32(d)+64)
aP= *_i32(a,uint32(b)+108)
eF= *_i32(a,uint32(b)+112)
if eF<=aP{goto aW
}
*_i32(a,uint32(b)+108)=aP+1
eI= *_i32(a,uint32(b)+104)
I=eI+aP*20
*_i32(a,uint32(I)+16)=0
*_i32(a,uint32(I)+12)=f
*_i32(a,uint32(I)+8)=b5
*_i32(a,uint32(I)+4)=f
*_i32(a,uint32(I))=107
aX:eJ= *_i32(a,uint32(d)+64)
b6=eJ+1
aQ= *_i32(a,uint32(b)+108)
eK= *_i32(a,uint32(b)+112)
if eK<=aQ{goto aY
}
*_i32(a,uint32(b)+108)=aQ+1
eN= *_i32(a,uint32(b)+104)
J=eN+aQ*20
*_i32(a,uint32(J)+16)=0
*_i32(a,uint32(J)+12)=f
*_i32(a,uint32(J)+8)=aL
*_i32(a,uint32(J)+4)=b6
*_i32(a,uint32(J))=55
aZ:aR= *_i32(a,uint32(b)+108)
eO= *_i32(a,uint32(b)+112)
if eO<=aR{goto a0
}
*_i32(a,uint32(b)+108)=aR+1
eR= *_i32(a,uint32(b)+104)
K=eR+aR*20
b7=0
*_i32(a,uint32(K)+16)=b7
*_i32(a,uint32(K)+12)=f
*_i32(a,uint32(K)+8)=b7
*_i32(a,uint32(K)+4)=af
*_i32(a,uint32(K))=30
a1:b8= *_i32(a,uint32(d)+56)
b9= *_i32(a,uint32(d)+80)
aS= *_i32(a,uint32(b)+108)
eS= *_i32(a,uint32(b)+112)
if eS<=aS{goto a2
}
*_i32(a,uint32(b)+108)=aS+1
eV= *_i32(a,uint32(b)+104)
L=eV+aS*20
*_i32(a,uint32(L)+16)=0
*_i32(a,uint32(L)+12)=b8
*_i32(a,uint32(L)+8)=b9
*_i32(a,uint32(L)+4)=af
*_i32(a,uint32(L))=96
a3:ca=0
cb=ca-bV
ai= *_i32(a,uint32(b)+12)
eW= *_i32(a,uint32(ai)+64)
eX= *_i32(a,uint32(ai)+68)
if eW+eX<ca{goto a4
}
eZ= *_i32(a,uint32(ai)+72)
e0= *_i32(a,uint32(b)+108)
*_i32(a,uint32(eZ+cb<<2))=e0
a5:if f==0{goto c
}
cc=int32(*_u8(a,uint32(c)+19))
if uint32(cc)<8{a6=cc
cz=f
goto O
}
goto c
aQ:en= *_i32(a,uint32(c)+48)
bX=en+1
*_i32(a,uint32(c)+48)=bX
f=bX
goto aR
aS:b0=0
eq=Fn23055(m,b,77,b0,bZ,b0)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
goto aT
aU:eu= *_i32(a,uint32(d)+80)
b2=eu+1
b3= *_i32(a,uint32(h)+48)
aN= *_i32(a,uint32(b)+108)
ev= *_i32(a,uint32(b)+112)
if ev<=aN{goto a6
}
*_i32(a,uint32(b)+108)=aN+1
ez= *_i32(a,uint32(b)+104)
H=ez+aN*20
*_i32(a,uint32(H)+16)=0
*_i32(a,uint32(H)+12)=f
*_i32(a,uint32(H)+8)=b2
*_i32(a,uint32(H)+4)=b3
*_i32(a,uint32(H))=96
Fn23719(m,c,f,2)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto j
a6:ew=Fn23055(m,b,96,b3,b2,f)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
Fn23719(m,c,f,2)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
goto j
aV:eC=Fn23055(m,b,73,1,f,0)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
goto j
aW:eG=Fn23055(m,b,107,f,b5,f)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
goto aX
aY:eL=Fn23055(m,b,55,b6,aL,f)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
goto aZ
a0:eP=Fn23055(m,b,30,af,0,f)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
goto a1
a2:eT=Fn23055(m,b,96,af,b9,b8)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
goto a3
a4:Fn23618(m,ai,b,cb)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
goto a5
t:e3= *_i32(a,uint32(c)+48)
cg=e3+1
*_i32(a,uint32(c)+48)=cg
i=cg
goto u
v:ci= *_i32(a,uint32(d)+56)
aU= *_i32(a,uint32(b)+108)
e5= *_i32(a,uint32(b)+112)
if!(e5<=aU){*_i32(a,uint32(b)+108)=aU+1
e8= *_i32(a,uint32(b)+104)
ak=e8+aU*20
ck=0
*_i32(a,uint32(ak)+16)=ck
*_i32(a,uint32(ak)+12)=ck
*_i32(a,uint32(ak)+8)=ci
*_i64(a,uint32(ak))=77
goto h
}
cj=0
e6=Fn23055(m,b,77,cj,ci,cj)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
goto h
w:fb=Fn23055(m,b,96,u,cl,cm)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
goto h
x:ff=Fn23055(m,b,137,u,i,0)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
goto y
z:if co==24582177{goto a7
}
aX= -1
a8:aY= *_i32(a,uint32(b)+108)
fi= *_i32(a,uint32(b)+112)
if fi<=aY{goto a9
}
*_i32(a,uint32(b)+108)=aY+1
fl= *_i32(a,uint32(b)+104)
P=fl+aY*20
cp=0
*_i32(a,uint32(P)+16)=cp
*_i32(a,uint32(P)+12)=cp
*_i32(a,uint32(P)+8)=aX
*_i32(a,uint32(P)+4)=i
*_i32(a,uint32(P))=88
goto e
a7:aX=1
goto a8
a9:fj=Fn23055(m,b,88,i,aX,0)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
goto e
A:fm= *_i32(a,uint32(c)+48)
cr=fm+1
*_i32(a,uint32(c)+48)=cr
q=cr
goto B
C:fq=Fn23055(m,b,96,u,ct,q)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
goto D
E:a0=107
goto F
G:fu=Fn23055(m,b,a0,q,i,i)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
goto H
I:fz=Fn23055(m,b,30,aj,aT,i)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
goto J
K:fD=Fn23055(m,b,96,aj,cv,cu)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
goto L
M:Fn23618(m,al,b,cx)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
goto N
Q:fN=Fn23055(m,b,10,cC,cB,0)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
return
}
func Fn24887(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c6,c7,c8,d,q,c9,aN,aO,da,db,aP,aQ,aR,dc,l,aS int32
var dd,aT,de,aU,df,aV,dg,aW,dh,aX,di,aY,dj,ah,dk,c int32
var aZ,dl,dm,a0,ai,a1,dn,n,do,dp,dq,dr,ds,dt,du,dv int32
var J,a2,dw,dx,S,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI int32
var dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY int32
var dZ,aj,d0,d1,d2,ak,a3,d3,T,d4,a4,d5,b,a5,a6,d6 int32
var a7,d7,d8,a8,al,U,d9,ea,eb,z,V,ec,a9,ba,A,ed int32
var f,bb,ee,ef,bc,eg,bd,eh,W,be,bf,K,am,bg,bh,ei int32
var an,ej,bi,bj,bk,bl,ek,el,bm,em,r,bn,B,en,g,bo int32
var eo,ep,bp,eq,bq,er,X,br,bs,L,ao,bt,bu,es,ap,et int32
var bv,bw,bx,by,eu,ev,bz,ew,s,ex,bA,bB,C,ey,h,bC int32
var ez,eA,bD,eB,bE,eC,Y,bF,bG,N,aq,bH,bI,eD,ar,eE int32
var bJ,bK,bL,bM,eF,eG,bN,eH,t,bO,bP,D,eI,i,bQ,eJ int32
var eK,bR,eL,bS,eM,Z,bT,bU,O,as,bV,bW,eN,at,eO,bX int32
var bY,bZ,b0,eP,eQ,b1,eR,u,aa,au,av,eS,P,b2,b3,b4 int32
var b5,eT,b6,b7,b8,b9,ca,eU,eV,eW,cb,cc,cd,ce,eX,eY int32
var eZ,cf,cg,ch,ci,e0,e1,e2,cj,aw,ax,ck,cl,e3,cm,cn int32
var co,e4,e,ay,ab,cp,e5,cq,E,cr,cs,ct,az,cu,cv,e6 int32
var aA,aB,cw,cx,cy,cz,aC,cA,cB,F,cC,e7,ac,cD,e8,cE int32
var e9,cF,fa,cG,cH,cI,cJ,cK,cL,ad,aD,ae,aE,fb,fc,fd int32
var fe,aF,cM,cN,aG,ff,aH,G,v,fg,fh,fi,fj,cO,fk,fl int32
var fm,fn,fo,fp,w,fq,fr,fs,cP,ft,fu,fv,cQ,fw,fx,fy int32
var fz,fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO int32
var fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4 int32
var f5,f6,f7,f8,f9,ga,gb,gc,gd,ge,gf,gg,gh,gi,gj,gk int32
var gl,cR,gm,Q,gn,gp,p,R,gq,gr,gs,cS,gt,gu,gv,gw int32
var gx,gy,gz,gA,gB,gC,gD,gE,gF,gG,gH,gI,gJ,gK,gL,gM int32
var gN,gO,gP,gQ,gR,gS,gT,gU,gV,gW,gX,gY,gZ,g0,g1,g2 int32
var g3,g4,g5,g6,g7,g8,g9,ha,hb,hc,hd,he,hf,hg,hh,hi int32
var hj,hk,k,hl,hm,hn,ho,hp,cT,hq,hr,hs,cU,ht,hu,hv int32
var cV,hw,hx,hy,cW,hz,hA,hB,hC,hD,hE,hF,hG,hH,hI,hJ int32
var hK,hL,hM,hN,hO,hP,hQ,hR,hS,hT,hU,hV,hW,hX,hY,hZ int32
var h0,h1,h2,h3,h4,h5,h6,h7,h8,h9,ia,ib,ic,id,ie,ig int32
var ih,ii,ij,ik,il,im,in,io,ip,iq,aI,ir,aJ,is,aK,it int32
var cX,cY,cZ,iu,iv,H,iw,ix,iy,iz,iA,iB,iC,iD,iE,iF int32
var j,iG,iH,c0,c1,iI,iJ,iK,iL,iM,iN,iO,iP,aL,iQ,c2 int32
var iR,iS,I,iT,c3,iU,iV,iW,iX,iY,iZ,i0,i1,i2,o,x int32
var i3,i4,i5,i6,i7,i8,i9,ja,c4,aM,c5,jb,jc,jd,je,jf int32
var jg,af,ag,jh,y int32
var ji,jj,jk,jl,jm int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=fA,fD,fG,fJ,fM,fP,fS,fV,fY,f1,f4,f7,ga,gd,gg,gj
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gA,gD,gG,gJ,gM,gP,gS,gV,gY,g1,g4,g7,ha,hd,hg,hj
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=hF,hI,hL,hO,hR,hU,hX,h0,h3,h6,h9,ic,ig,ij,im,ip
c6=m.G0
c7=m.G4
if c6-c7<65536{goto r
}
c8=m.G0
d=c8-32
m.G0=d
q= *_i32(a,uint32(l1)+16)
Fn24333(m,l1,d+16,d+12)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
aN=d+20
*_i32(a,uint32(aN)+8)=0
*_i64(a,uint32(aN))=0
*_i32(a,uint32(l3))=1
aO= *_i32(a,uint32(l0)+4)
switch aO-14{case 0:goto s
default:case 2:goto t
case 3:goto u
}
aR= *_i32(a,uint32(l0))
dc= *_i32(a,uint32(aR)+24)
if dc!=l2{goto v
}
l=17
switch aO{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
case 5:goto B
case 6:goto C
case 7:I=l
goto d
default:case 13:goto D
case 14:aL=aR
goto l
}
Fn24486(m,l1,8772368,0)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
Fn24512(m,d)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
c4=1
E: *_i32(a,uint32(l3))=2
af=c4
ag=0
j:Fn24512(m,d+20)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
*_i32(a,uint32(l0)+4)=ag
y=af
e:m.G0=d+32
return y
r:base.Wasm_trap_unreachable()
for{}
a:return 0
m:c5=Fn24886(m,l0,d+20)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
if c5!=0{af=c5
ag=aM
goto j
}
jc= *_i32(a,uint32(l0)+8)
jd= *_i32(a,uint32(l0))
je= *_i32(a,uint32(jd)+8)
jf=m.T0[je].(func(*base.Module,int32,int32,int32)int32)(m,l1,jc,d+20)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
af=jf
ag=aM
goto j
c:Fn24512(m,d)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
if o==0{aM=x
goto m
}
if o!=61{c4=o
goto E
}
i4= *_i32(a,uint32(l0)+8)
i5= *_i32(a,uint32(l0))
i6= *_i32(a,uint32(i5)+12)
i7=m.T0[i6].(func(*base.Module,int32,int32)int32)(m,l1,i4)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
af=i7
ag=16
goto j
x:i0= *_i32(a,uint32(q)+28)
i1=Fn25221(m,i0,d+20)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
o=i1
x=l
goto c
t:c3=0
*_i32(a,uint32(l0)+8)=c3
iU=int32(*_u16(a,uint32(l0)+16))
*_u16(a,uint32(l0)+16)=uint16(c3)
iV=int32(*_u16(a,uint32(l0)+12))
iW=iV&(iU^ -1)
*_u16(a,uint32(l0)+12)=uint16(iW)
iX=int32(*_u8(a,uint32(l0)+18))
iY=Fn24885(m,l0,l1,int32(uint32(iX&4)>>2),l3)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
y=iY
goto e
F: *_i32(a,uint32(l3))=2
*_i32(a,uint32(l0)+4)=0
y=67
goto e
d:Fn24512(m,d)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
aM=I
goto m
l:iQ= *_i32(a,uint32(aL)+28)
if iQ==l2{goto G
}
iR= *_i32(a,uint32(aL)+24)
if l2!=iR{goto F
}
Fn24513(m,d+20,9844350,1,0)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
I=17
goto d
s:iP= *_i32(a,uint32(l0))
aL=iP
goto l
u:da= *_i32(a,uint32(l0))
db= *_i32(a,uint32(da)+28)
*_i32(a,uint32(l3))=2
aP=0
*_i32(a,uint32(l0)+4)=aP
if db!=l2{goto H
}
aQ=aP
I:y=aQ
goto e
H:aQ=67
goto I
v: *_i32(a,uint32(l3))=2
*_i32(a,uint32(l0)+4)=0
y=67
goto e
D:c1= *_i32(a,uint32(q)+28)
iI=int32(*_u16(a,uint32(l0)+16))
if iI==256{goto J
}
iN=Fn25231(m,c1,d+20)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
o=iN
x=l
goto c
C:a3=Fn24888(m,l0,l1,d)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if a3!=0{o=a3
x=l
goto c
}
T= *_i32(a,uint32(q)+28)
d4= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(d4))
d5=m.G0
b=d5-1360
m.G0=b
if T==0{goto K
}
a6= *_i32(a,uint32(T)+16)
d6=int32(*_u8(a,uint32(a6)))
if d6!=0{goto L
}
a7=a4
M:d7= *_i32(a,uint32(T)+4)
d8= *_i32(a,uint32(T))
a8=a7
al=d7
U=d8
N:d9=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
*_u8(a,uint32(b)+824)=uint8(d9)
ji= *(*int64)(unsafe.Add(a,_consts[52]))
*_i64(a,uint32(b)+816)=ji
jj= *(*int64)(unsafe.Add(a,_consts[53]))
*_i64(a,uint32(b)+805)=jj
jk= *(*int64)(unsafe.Add(a,_consts[54]))
*_i64(a,uint32(b)+800)=jk
ea=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
*_u8(a,uint32(b)+796)=uint8(ea)
eb= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(b)+792)=eb
z=61
V= *_i32(a,uint32(d)+4)
ec= *_i32(a,uint32(d)+8)
if ec==0{j=z
goto b
}
a9=b+1136
ba=64
A=0
ed=m.G0
f=ed-32
m.G0=f
*_i32(a,uint32(f)+28)=V
bb=f+28
Fn25419(m,bb)
a=m.M
ee=Fn25409(m,bb,f+12,ba,61)
a=m.M
if ee!=0{r=A
goto f
}
O:ef=Fn25413(m,f+28,61)
a=m.M
if ef!=0{r=A
goto f
}
bc=Fn25412(m,f+28,f+20,256)
a=m.M
if bc==3{goto P
}
bd=bc
Q:if bd!=0{r=A
goto f
}
eh=Fn25422(m,f+12,8988014)
a=m.M
if eh!=0{goto R
}
el=Fn25413(m,f+28,44)
a=m.M
if el!=0{r=A
goto f
}
bm=f+28
Fn25419(m,bm)
a=m.M
em=Fn25409(m,bm,f+12,64,61)
a=m.M
if em==0{goto O
}
r=A
f:m.G0=f+32
if r==0{j=z
goto b
}
bn=b+1008
B=0
en=m.G0
g=en-32
m.G0=g
*_i32(a,uint32(g)+28)=V
bo=g+28
Fn25419(m,bo)
a=m.M
eo=Fn25409(m,bo,g+12,64,61)
a=m.M
if eo!=0{s=B
goto g
}
S:ep=Fn25413(m,g+28,61)
a=m.M
if ep!=0{s=B
goto g
}
bp=Fn25412(m,g+28,g+20,256)
a=m.M
if bp==3{goto T
}
bq=bp
U:if bq!=0{s=B
goto g
}
er=Fn25422(m,g+12,8774911)
a=m.M
if er!=0{goto V
}
ev=Fn25413(m,g+28,44)
a=m.M
if ev!=0{s=B
goto g
}
bz=g+28
Fn25419(m,bz)
a=m.M
ew=Fn25409(m,bz,g+12,64,61)
a=m.M
if ew==0{goto S
}
s=B
g:m.G0=g+32
if s==0{goto W
}
X:bA=b+944
bB=64
C=0
ey=m.G0
h=ey-32
m.G0=h
*_i32(a,uint32(h)+28)=V
bC=h+28
Fn25419(m,bC)
a=m.M
ez=Fn25409(m,bC,h+12,bB,61)
a=m.M
if ez!=0{t=C
goto h
}
Y:eA=Fn25413(m,h+28,61)
a=m.M
if eA!=0{t=C
goto h
}
bD=Fn25412(m,h+28,h+20,256)
a=m.M
if bD==3{goto Z
}
bE=bD
aa:if bE!=0{t=C
goto h
}
eC=Fn25422(m,h+12,8777123)
a=m.M
if eC!=0{goto ab
}
eG=Fn25413(m,h+28,44)
a=m.M
if eG!=0{t=C
goto h
}
bN=h+28
Fn25419(m,bN)
a=m.M
eH=Fn25409(m,bN,h+12,64,61)
a=m.M
if eH==0{goto Y
}
t=C
h:m.G0=h+32
if t==0{j=z
goto b
}
bO=b+880
bP=64
D=0
eI=m.G0
i=eI-32
m.G0=i
*_i32(a,uint32(i)+28)=V
bQ=i+28
Fn25419(m,bQ)
a=m.M
eJ=Fn25409(m,bQ,i+12,bP,61)
a=m.M
if eJ!=0{u=D
goto i
}
ac:eK=Fn25413(m,i+28,61)
a=m.M
if eK!=0{u=D
goto i
}
bR=Fn25412(m,i+28,i+20,256)
a=m.M
if bR==3{goto ad
}
bS=bR
ae:if bS!=0{u=D
goto i
}
eM=Fn25422(m,i+12,8689895)
a=m.M
if eM!=0{goto af
}
eQ=Fn25413(m,i+28,44)
a=m.M
if eQ!=0{u=D
goto i
}
b1=i+28
Fn25419(m,b1)
a=m.M
eR=Fn25409(m,b1,i+12,64,61)
a=m.M
if eR==0{goto ac
}
u=D
i:m.G0=i+32
if u==0{j=z
goto b
}
jl=int64(*_u8(a,uint32(b)+952))
jm= *_i64(a,uint32(b)+944)
if jl|(jm^8319104482037556333)!=0{j=z
goto b
}
*_i32(a,uint32(b)+1248)=b+880
aa=0
ag:au=b+1248
av=b+1296
eS= *_i32(a,uint32(au))
*_i64(a,uint32(av))=0
P=0
ah:b2=P+eS
b3=int32(*_u8(a,uint32(b2)))
if b3==0{goto n
}
if b3==44{goto n
}
b4=1
b5=P+b4
if uint32(b5)<=32{P=b5
goto ah
}
b6=b4
ai:b7=b6
aj:if b7==0{goto ak
}
cn=aa
al:if cn&1==0{j=z
goto b
}
co=b+832
e4=m.G0
e=e4-144
m.G0=e
ay=e
ab=16
am:cp=Fn25310(m,l1,e+140)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if cp!=0{aH=cp
goto an
}
cq=4
if uint32(cq)<=uint32(ab){goto ao
}
E=ab
ap:cr= *_i32(a,uint32(e)+140)
cs=E&3
if cs==0{goto aq
}
ct=E
az=ay
cu=cr
cv=cs
ar: *_u8(a,uint32(az))=uint8(cu)
e6= *_i32(a,uint32(e)+140)
aA=int32(uint32(e6)>>8)
*_i32(a,uint32(e)+140)=aA
aB=1
cw=ct-aB
cx=az+aB
cy=cv-aB
if cy!=0{ct=cw
az=cx
cu=aA
cv=cy
goto ar
}
cz=cw
aC=cx
cA=aA
as:if 3<=uint32(E-1){goto at
}
cK=aC
au:cL=ab-E
if cL!=0{ay=cK
ab=cL
goto am
}
if e==0{goto av
}
ad=e
aD=15
ae=co
aE=31
aw:fb=int32(*_u8(a,uint32(ad)))
fc=int32(*_u8(a,uint32(int32(uint32(fb)>>4))+uint32(_consts[57])))
*_u8(a,uint32(ae))=uint8(fc)
fd=int32(*_u8(a,uint32(ad)))
fe=int32(*_u8(a,uint32(fd&15)+uint32(_consts[57])))
*_u8(a,uint32(ae+1))=uint8(fe)
aF=ae+2
if aD==0{aG=aF
goto o
}
cM=1
cN=2
if uint32(cN)<uint32(aE){ad=ad+cM
aD=aD-cM
ae=aF
aE=aE-cN
goto aw
}
aG=aF
o:ff=0
*_u8(a,uint32(aG))=uint8(ff)
aH=0
an:m.G0=e+144
if aH!=0{j=aH
goto b
}
G=27
v=Fn24927(m)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if v==0{j=G
goto b
}
fh=Fn37997(m,U)
a=m.M
Fn24928(m,v,U,fh)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
Fn24928(m,v,9362624,1)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
cO=b+1008
fk=Fn37997(m,cO)
a=m.M
Fn24928(m,v,cO,fk)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
Fn24928(m,v,9362624,1)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
fn=Fn37997(m,al)
a=m.M
Fn24928(m,v,al,fn)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
Fn24929(m,v,b+1344)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
w=Fn24927(m)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if w==0{j=G
goto b
}
Fn24928(m,w,b+1344,16)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
Fn24928(m,w,9362624,1)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
cP=b+1136
ft=Fn37997(m,cP)
a=m.M
Fn24928(m,w,cP,ft)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
Fn24928(m,w,9362624,1)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
cQ=b+832
fw=Fn37997(m,cQ)
a=m.M
Fn24928(m,w,cQ,fw)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
Fn24929(m,w,b+1344)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
fz=int32(*_u8(a,uint32(b)+1344))
*_i32(a,uint32(b)+784)=fz
fA=Fn24725(m,b+1296,3,8432604,b+784)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
fC=int32(*_u8(a,uint32(b)+1345))
*_i32(a,uint32(b)+768)=fC
fD=Fn24725(m,b+1296|2,3,8432604,b+768)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
fF=int32(*_u8(a,uint32(b)+1346))
*_i32(a,uint32(b)+752)=fF
fG=Fn24725(m,b+1296|4,3,8432604,b+752)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
fI=int32(*_u8(a,uint32(b)+1347))
*_i32(a,uint32(b)+736)=fI
fJ=Fn24725(m,b+1296|6,3,8432604,b+736)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
fL=int32(*_u8(a,uint32(b)+1348))
*_i32(a,uint32(b)+720)=fL
fM=Fn24725(m,b+1296|8,3,8432604,b+720)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
fO=int32(*_u8(a,uint32(b)+1349))
*_i32(a,uint32(b)+704)=fO
fP=Fn24725(m,b+1296|10,3,8432604,b+704)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
fR=int32(*_u8(a,uint32(b)+1350))
*_i32(a,uint32(b)+688)=fR
fS=Fn24725(m,b+1296|12,3,8432604,b+688)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
fU=int32(*_u8(a,uint32(b)+1351))
*_i32(a,uint32(b)+672)=fU
fV=Fn24725(m,b+1296|14,3,8432604,b+672)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
fX=int32(*_u8(a,uint32(b)+1352))
*_i32(a,uint32(b)+656)=fX
fY=Fn24725(m,b+1312,3,8432604,b+656)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
f0=int32(*_u8(a,uint32(b)+1353))
*_i32(a,uint32(b)+640)=f0
f1=Fn24725(m,b+1314,3,8432604,b+640)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
f3=int32(*_u8(a,uint32(b)+1354))
*_i32(a,uint32(b)+624)=f3
f4=Fn24725(m,b+1316,3,8432604,b+624)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
f6=int32(*_u8(a,uint32(b)+1355))
*_i32(a,uint32(b)+608)=f6
f7=Fn24725(m,b+1318,3,8432604,b+608)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
f9=int32(*_u8(a,uint32(b)+1356))
*_i32(a,uint32(b)+592)=f9
ga=Fn24725(m,b+1320,3,8432604,b+592)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc=int32(*_u8(a,uint32(b)+1357))
*_i32(a,uint32(b)+576)=gc
gd=Fn24725(m,b+1322,3,8432604,b+576)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
gf=int32(*_u8(a,uint32(b)+1358))
*_i32(a,uint32(b)+560)=gf
gg=Fn24725(m,b+1324,3,8432604,b+560)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
gi=int32(*_u8(a,uint32(b)+1359))
*_i32(a,uint32(b)+544)=gi
gj=Fn24725(m,b+1326,3,8432604,b+544)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
gl= *_i32(a,uint32(l1)+1580)
cR= *_i32(a,uint32(gl)+4)
gm=m.G0
Q=gm-48
m.G0=Q
if cR!=0{goto ax
}
p=0
ay:m.G0=Q+48
if p==0{j=G
goto b
}
R=Fn24927(m)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
if R==0{goto az
}
cS=b+800
gt=Fn37997(m,cS)
a=m.M
Fn24928(m,R,cS,gt)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
Fn24928(m,R,9362624,1)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
gw=Fn37997(m,p)
a=m.M
Fn24928(m,R,p,gw)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
Fn24929(m,R,b+1344)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
gz=int32(*_u8(a,uint32(b)+1344))
*_i32(a,uint32(b)+528)=gz
gA=Fn24725(m,b+1248,3,8432604,b+528)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
gC=int32(*_u8(a,uint32(b)+1345))
*_i32(a,uint32(b)+512)=gC
gD=Fn24725(m,b+1248|2,3,8432604,b+512)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
gF=int32(*_u8(a,uint32(b)+1346))
*_i32(a,uint32(b)+496)=gF
gG=Fn24725(m,b+1248|4,3,8432604,b+496)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
gI=int32(*_u8(a,uint32(b)+1347))
*_i32(a,uint32(b)+480)=gI
gJ=Fn24725(m,b+1248|6,3,8432604,b+480)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
gL=int32(*_u8(a,uint32(b)+1348))
*_i32(a,uint32(b)+464)=gL
gM=Fn24725(m,b+1248|8,3,8432604,b+464)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
gO=int32(*_u8(a,uint32(b)+1349))
*_i32(a,uint32(b)+448)=gO
gP=Fn24725(m,b+1248|10,3,8432604,b+448)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
gR=int32(*_u8(a,uint32(b)+1350))
*_i32(a,uint32(b)+432)=gR
gS=Fn24725(m,b+1248|12,3,8432604,b+432)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
gU=int32(*_u8(a,uint32(b)+1351))
*_i32(a,uint32(b)+416)=gU
gV=Fn24725(m,b+1248|14,3,8432604,b+416)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
gX=int32(*_u8(a,uint32(b)+1352))
*_i32(a,uint32(b)+400)=gX
gY=Fn24725(m,b+1264,3,8432604,b+400)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
g0=int32(*_u8(a,uint32(b)+1353))
*_i32(a,uint32(b)+384)=g0
g1=Fn24725(m,b+1266,3,8432604,b+384)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
g3=int32(*_u8(a,uint32(b)+1354))
*_i32(a,uint32(b)+368)=g3
g4=Fn24725(m,b+1268,3,8432604,b+368)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
g6=int32(*_u8(a,uint32(b)+1355))
*_i32(a,uint32(b)+352)=g6
g7=Fn24725(m,b+1270,3,8432604,b+352)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
g9=int32(*_u8(a,uint32(b)+1356))
*_i32(a,uint32(b)+336)=g9
ha=Fn24725(m,b+1272,3,8432604,b+336)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
hc=int32(*_u8(a,uint32(b)+1357))
*_i32(a,uint32(b)+320)=hc
hd=Fn24725(m,b+1274,3,8432604,b+320)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
hf=int32(*_u8(a,uint32(b)+1358))
*_i32(a,uint32(b)+304)=hf
hg=Fn24725(m,b+1276,3,8432604,b+304)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
hi=int32(*_u8(a,uint32(b)+1359))
*_i32(a,uint32(b)+288)=hi
hj=Fn24725(m,b+1278,3,8432604,b+288)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
k=Fn24927(m)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
if k==0{goto aA
}
Fn24928(m,k,b+1296,32)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
Fn24928(m,k,9362624,1)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
cT=b+1136
hq=Fn37997(m,cT)
a=m.M
Fn24928(m,k,cT,hq)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
Fn24928(m,k,9362624,1)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
cU=b+816
ht=Fn37997(m,cU)
a=m.M
Fn24928(m,k,cU,ht)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
Fn24928(m,k,9362624,1)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
cV=b+832
hw=Fn37997(m,cV)
a=m.M
Fn24928(m,k,cV,hw)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
Fn24928(m,k,9362624,1)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
cW=b+792
hz=Fn37997(m,cW)
a=m.M
Fn24928(m,k,cW,hz)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
Fn24928(m,k,9362624,1)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
Fn24928(m,k,b+1248,32)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
Fn24929(m,k,b+1344)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
hE=int32(*_u8(a,uint32(b)+1344))
*_i32(a,uint32(b)+272)=hE
hF=Fn24725(m,b+1200,3,8432604,b+272)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
hH=int32(*_u8(a,uint32(b)+1345))
*_i32(a,uint32(b)+256)=hH
hI=Fn24725(m,b+1200|2,3,8432604,b+256)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
hK=int32(*_u8(a,uint32(b)+1346))
*_i32(a,uint32(b)+240)=hK
hL=Fn24725(m,b+1200|4,3,8432604,b+240)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
hN=int32(*_u8(a,uint32(b)+1347))
*_i32(a,uint32(b)+224)=hN
hO=Fn24725(m,b+1200|6,3,8432604,b+224)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
hQ=int32(*_u8(a,uint32(b)+1348))
*_i32(a,uint32(b)+208)=hQ
hR=Fn24725(m,b+1200|8,3,8432604,b+208)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
hT=int32(*_u8(a,uint32(b)+1349))
*_i32(a,uint32(b)+192)=hT
hU=Fn24725(m,b+1200|10,3,8432604,b+192)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
hW=int32(*_u8(a,uint32(b)+1350))
*_i32(a,uint32(b)+176)=hW
hX=Fn24725(m,b+1200|12,3,8432604,b+176)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
hZ=int32(*_u8(a,uint32(b)+1351))
*_i32(a,uint32(b)+160)=hZ
h0=Fn24725(m,b+1200|14,3,8432604,b+160)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
h2=int32(*_u8(a,uint32(b)+1352))
*_i32(a,uint32(b)+144)=h2
h3=Fn24725(m,b+1216,3,8432604,b+144)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
h5=int32(*_u8(a,uint32(b)+1353))
*_i32(a,uint32(b)+128)=h5
h6=Fn24725(m,b+1218,3,8432604,b+128)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
h8=int32(*_u8(a,uint32(b)+1354))
*_i32(a,uint32(b)+112)=h8
h9=Fn24725(m,b+1220,3,8432604,b+112)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
ib=int32(*_u8(a,uint32(b)+1355))
*_i32(a,uint32(b)+96)=ib
ic=Fn24725(m,b+1222,3,8432604,b+96)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
ie=int32(*_u8(a,uint32(b)+1356))
*_i32(a,uint32(b)+80)=ie
ig=Fn24725(m,b+1224,3,8432604,b+80)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
ii=int32(*_u8(a,uint32(b)+1357))
*_i32(a,uint32(b)+64)=ii
ij=Fn24725(m,b+1226,3,8432604,b- -64)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
il=int32(*_u8(a,uint32(b)+1358))
*_i32(a,uint32(b)+48)=il
im=Fn24725(m,b+1228,3,8432604,b+48)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
io=int32(*_u8(a,uint32(b)+1359))
*_i32(a,uint32(b)+32)=io
ip=Fn24725(m,b+1230,3,8432604,b+32)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
aI=Fn25225(m,b+1008)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
aJ=Fn25225(m,b+1136)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
aK=Fn25225(m,U)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
cX=0
if aI==cX{H=cX
goto k
}
cY=0
if aJ==cY{H=cY
goto k
}
cZ=0
if aK==cZ{H=cZ
goto k
}
*_i32(a,uint32(b+20))=p
*_i32(a,uint32(b)+8)=aJ
*_i32(a,uint32(b)+4)=aI
*_i32(a,uint32(b))=aK
*_i32(a,uint32(b+28))=b+792
*_i32(a,uint32(b+24))=b+1200
*_i32(a,uint32(b+16))=b+816
*_i32(a,uint32(b)+12)=b+832
iu=Fn24729(m,8607509,b)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
H=iu
k:iw= *(*int32)(unsafe.Add(a,_consts[58]))
m.T0[iw].(func(*base.Module,int32))(m,aI)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
iy= *(*int32)(unsafe.Add(a,_consts[58]))
m.T0[iy].(func(*base.Module,int32))(m,aJ)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
iA= *(*int32)(unsafe.Add(a,_consts[58]))
m.T0[iA].(func(*base.Module,int32))(m,aK)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
iC= *(*int32)(unsafe.Add(a,_consts[58]))
m.T0[iC].(func(*base.Module,int32))(m,p)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
if H==0{j=G
goto b
}
iE=Fn37997(m,H)
a=m.M
Fn24513(m,d+20,H,iE,16188)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
j=0
b:m.G0=b+1360
if j!=0{o=j
x=l
goto c
}
iG= *_i32(a,uint32(l0))
iH=int32(*_u8(a,uint32(iG)+34))
if iH&1!=0{goto aB
}
c0=17
aC:I=c0
goto d
B:aY=Fn24888(m,l0,l1,d)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if aY!=0{o=aY
x=l
goto c
}
ah= *_i32(a,uint32(q)+28)
dk=m.G0
c=dk-96
m.G0=c
if ah==0{goto aD
}
dl= *_i32(a,uint32(ah))
dm= *_i32(a,uint32(ah)+4)
a0=dl
ai=dm
aE:a1=27
dn=Fn37997(m,ai)
a=m.M
n=Fn24648(m,24603344,ai,dn)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if n==0{ak=a1
goto p
}
dp= *_i32(a,uint32(d)+8)
if dp!=0{goto aF
}
aG:J= *_i32(a,uint32(n))
a2=c+80
if a2==0{goto aH
}
S=a2
aI:dy= *_i32(a,uint32(n)+4)
dz= *_i32(a,uint32(J)+8)
m.T0[dz].(func(*base.Module,int32,int32))(m,S,dy)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB= *_i32(a,uint32(n)+8)
dC= *_i32(a,uint32(J)+20)
dD= *_i32(a,uint32(J)+4)
m.T0[dD].(func(*base.Module,int32,int32,int32))(m,dB,S,dC)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
dF= *_i32(a,uint32(n)+8)
dG= *_i32(a,uint32(J)+8)
m.T0[dG].(func(*base.Module,int32,int32))(m,S,dF)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI= *(*int32)(unsafe.Add(a,_consts[58]))
m.T0[dI].(func(*base.Module,int32))(m,n)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK=int32(*_u8(a,uint32(c)+83))
*_i32(a,uint32(c+16))=dK
dL=int32(*_u8(a,uint32(c)+84))
*_i32(a,uint32(c+20))=dL
dM=int32(*_u8(a,uint32(c)+85))
*_i32(a,uint32(c+24))=dM
dN=int32(*_u8(a,uint32(c)+86))
*_i32(a,uint32(c+28))=dN
dO=int32(*_u8(a,uint32(c)+87))
*_i32(a,uint32(c+32))=dO
dP=int32(*_u8(a,uint32(c)+88))
*_i32(a,uint32(c+36))=dP
dQ=int32(*_u8(a,uint32(c)+89))
*_i32(a,uint32(c+40))=dQ
dR=int32(*_u8(a,uint32(c)+90))
*_i32(a,uint32(c+44))=dR
dS=int32(*_u8(a,uint32(c)+91))
*_i32(a,uint32(c+48))=dS
dT=int32(*_u8(a,uint32(c)+92))
*_i32(a,uint32(c+52))=dT
dU=int32(*_u8(a,uint32(c)+93))
*_i32(a,uint32(c+56))=dU
dV=int32(*_u8(a,uint32(c)+94))
*_i32(a,uint32(c+60))=dV
dW=int32(*_u8(a,uint32(c)+95))
*_i32(a,uint32(c- -64))=dW
*_i32(a,uint32(c))=a0
dX=int32(*_u8(a,uint32(c)+80))
*_i32(a,uint32(c)+4)=dX
dY=int32(*_u8(a,uint32(c)+81))
*_i32(a,uint32(c)+8)=dY
dZ=int32(*_u8(a,uint32(c)+82))
*_i32(a,uint32(c)+12)=dZ
aj=Fn24729(m,8432150,c)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if aj==0{ak=a1
goto p
}
d1=Fn37997(m,aj)
a=m.M
Fn24513(m,d+20,aj,d1,16188)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
ak=0
p:m.G0=c+96
o=ak
x=l
goto c
A:aW= *_i32(a,uint32(q)+28)
if aW!=0{goto aJ
}
aX=9844351
aK:Fn25222(m,aX,d+20)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
I=l
goto d
z:aU= *_i32(a,uint32(q)+28)
if aU!=0{goto aL
}
aV=9844351
aM:Fn25222(m,aV,d+20)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
I=l
goto d
y:aS= *_i32(a,uint32(q)+28)
if aS!=0{goto aN
}
aT=9844351
aO:Fn25222(m,aT,d+20)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
I=3
goto d
w: *_i32(a,uint32(l3))=2
y=0
goto e
aN:dd= *_i32(a,uint32(aS))
aT=dd
goto aO
aL:df= *_i32(a,uint32(aU)+4)
aV=df
goto aM
aJ:dh= *_i32(a,uint32(aW))
aX=dh
goto aK
aD:aZ=9844351
a0=aZ
ai=aZ
goto aE
aF:dq= *_i32(a,uint32(n)+4)
dr= *_i32(a,uint32(d)+4)
ds= *_i32(a,uint32(d)+8)
dt= *_i32(a,uint32(n))
du= *_i32(a,uint32(dt)+4)
m.T0[du].(func(*base.Module,int32,int32,int32))(m,dq,dr,ds)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto aG
aH:dw= *_i32(a,uint32(n)+8)
dx= *_i32(a,uint32(J)+12)
S=dw+dx
goto aI
K:a5=9844351
a8=a4
al=a5
U=a5
goto N
L:a7=a6
goto M
P:eg=Fn25409(m,f+28,f+20,256,44)
a=m.M
bd=eg
goto Q
R:W= *_i32(a,uint32(f)+24)
if uint32(ba)<=uint32(W){r=A
goto f
}
be=0
if W!=0{goto aP
}
bl=be
aQ:ek=0
*_u8(a,uint32(bl+a9))=uint8(ek)
r=1
goto f
aP:bf= *_i32(a,uint32(f)+20)
K=0
am=be
aR:bg=K+1
if uint32(bg)<uint32(W){goto aS
}
bh=K
aT:ei=int32(*_u8(a,uint32(K+bf)))
if ei==92{goto aU
}
an=K
aV:ej=int32(*_u8(a,uint32(bf+an)))
*_u8(a,uint32(am+a9))=uint8(ej)
bi=1
bj=am+bi
bk=an+bi
if uint32(bk)<uint32(W){K=bk
am=bj
goto aR
}
bl=bj
goto aQ
aS:bh=bg
goto aT
aU:an=bh
goto aV
T:eq=Fn25409(m,g+28,g+20,256,44)
a=m.M
bq=eq
goto U
V:X= *_i32(a,uint32(g)+24)
if 128<=uint32(X){s=B
goto g
}
br=0
if X!=0{goto aW
}
by=br
aX:eu=0
*_u8(a,uint32(by+bn))=uint8(eu)
s=1
goto g
aW:bs= *_i32(a,uint32(g)+20)
L=0
ao=br
aY:bt=L+1
if uint32(bt)<uint32(X){goto aZ
}
bu=L
a0:es=int32(*_u8(a,uint32(L+bs)))
if es==92{goto a1
}
ap=L
a2:et=int32(*_u8(a,uint32(bs+ap)))
*_u8(a,uint32(ao+bn))=uint8(et)
bv=1
bw=ao+bv
bx=ap+bv
if uint32(bx)<uint32(X){L=bx
ao=bw
goto aY
}
by=bw
goto aX
aZ:bu=bt
goto a0
a1:ap=bu
goto a2
W:ex=0
*_u8(a,uint32(b)+1008)=uint8(ex)
goto X
Z:eB=Fn25409(m,h+28,h+20,256,44)
a=m.M
bE=eB
goto aa
ab:Y= *_i32(a,uint32(h)+24)
if uint32(bB)<=uint32(Y){t=C
goto h
}
bF=0
if Y!=0{goto a3
}
bM=bF
a4:eF=0
*_u8(a,uint32(bM+bA))=uint8(eF)
t=1
goto h
a3:bG= *_i32(a,uint32(h)+20)
N=0
aq=bF
a5:bH=N+1
if uint32(bH)<uint32(Y){goto a6
}
bI=N
a7:eD=int32(*_u8(a,uint32(N+bG)))
if eD==92{goto a8
}
ar=N
a9:eE=int32(*_u8(a,uint32(bG+ar)))
*_u8(a,uint32(aq+bA))=uint8(eE)
bJ=1
bK=aq+bJ
bL=ar+bJ
if uint32(bL)<uint32(Y){N=bL
aq=bK
goto a5
}
bM=bK
goto a4
a6:bI=bH
goto a7
a8:ar=bI
goto a9
ad:eL=Fn25409(m,i+28,i+20,256,44)
a=m.M
bS=eL
goto ae
af:Z= *_i32(a,uint32(i)+24)
if uint32(bP)<=uint32(Z){u=D
goto i
}
bT=0
if Z!=0{goto ba
}
b0=bT
bb:eP=0
*_u8(a,uint32(b0+bO))=uint8(eP)
u=1
goto i
ba:bU= *_i32(a,uint32(i)+20)
O=0
as=bT
bc:bV=O+1
if uint32(bV)<uint32(Z){goto bd
}
bW=O
be:eN=int32(*_u8(a,uint32(O+bU)))
if eN==92{goto bf
}
at=O
bg:eO=int32(*_u8(a,uint32(bU+at)))
*_u8(a,uint32(as+bO))=uint8(eO)
bX=1
bY=as+bX
bZ=at+bX
if uint32(bZ)<uint32(Z){O=bZ
as=bY
goto bc
}
b0=bY
goto bb
bd:bW=bV
goto be
bf:at=bW
goto bg
bh:if P==0{goto bi
}
eT= *_i32(a,uint32(au))
*_i32(a,uint32(av))=eT
*_i32(a,uint32(av)+4)=P
*_i32(a,uint32(au))=b2
b6=0
goto ai
n:goto bh
bi:b7=2
goto aj
ak:b8=b+1296
b9=8822008
ca=Fn37997(m,b9)
a=m.M
eU= *_i32(a,uint32(b8)+4)
if ca==eU{goto bj
}
cb=0
bk:if cb!=0{aw=1
goto q
}
cc=b+1296
cd=8481839
ce=Fn37997(m,cd)
a=m.M
eX= *_i32(a,uint32(cc)+4)
if ce==eX{goto bl
}
cf=0
bm:if cf!=0{aw=2
goto q
}
cg=b+1296
ch=8865226
ci=Fn37997(m,ch)
a=m.M
e0= *_i32(a,uint32(cg)+4)
if ci==e0{goto bn
}
cj=0
bo:if cj==0{ax=aa
goto bp
}
aw=4
q:ax=aw|aa
bp:ck=b+1248
cl= *_i32(a,uint32(ck))
e3=int32(*_u8(a,uint32(cl)))
if e3==44{goto bq
}
cm=5
br:if cm==0{aa=ax
goto ag
}
cn=ax
goto al
bj:eV= *_i32(a,uint32(b8))
eW=Fn25110(m,eV,b9,ca)
a=m.M
cb=base.B2i32(eW!=0)
goto bk
bl:eY= *_i32(a,uint32(cc))
eZ=Fn25110(m,eY,cd,ce)
a=m.M
cf=base.B2i32(eZ!=0)
goto bm
bn:e1= *_i32(a,uint32(cg))
e2=Fn25110(m,e1,ch,ci)
a=m.M
cj=base.B2i32(e2!=0)
goto bo
bq: *_i32(a,uint32(ck))=cl+1
cm=0
goto br
ao:E=cq
goto ap
aq:cz=E
aC=ay
cA=cr
goto as
at:cB=cz
F=aC
cC=cA
bs: *_u8(a,uint32(F))=uint8(cC)
e7= *_i32(a,uint32(e)+140)
ac=8
cD=int32(uint32(e7)>>(uint(ac)%32))
*_i32(a,uint32(e)+140)=cD
*_u8(a,uint32(F+1))=uint8(cD)
e8= *_i32(a,uint32(e)+140)
cE=int32(uint32(e8)>>(uint(ac)%32))
*_i32(a,uint32(e)+140)=cE
*_u8(a,uint32(F+2))=uint8(cE)
e9= *_i32(a,uint32(e)+140)
cF=int32(uint32(e9)>>(uint(ac)%32))
*_i32(a,uint32(e)+140)=cF
*_u8(a,uint32(F+3))=uint8(cF)
fa= *_i32(a,uint32(e)+140)
cG=int32(uint32(fa)>>(uint(ac)%32))
*_i32(a,uint32(e)+140)=cG
cH=4
cI=F+cH
cJ=cB-cH
if cJ!=0{cB=cJ
F=cI
cC=cG
goto bs
}
cK=cI
goto au
av:aG=co
goto o
ax: *_i32(a,uint32(Q)+20)=cR
*_i32(a,uint32(Q)+16)=a8
gn=Fn24729(m,8609615,Q+16)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
p=gn
goto ay
az:gr= *(*int32)(unsafe.Add(a,_consts[58]))
m.T0[gr].(func(*base.Module,int32))(m,p)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
j=G
goto b
aA:hm= *(*int32)(unsafe.Add(a,_consts[58]))
m.T0[hm].(func(*base.Module,int32))(m,p)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
j=G
goto b
aB:c0=7
goto aC
J:iJ= *_i32(a,uint32(d)+16)
iK= *_i32(a,uint32(d)+12)
iL=Fn25230(m,c1,iJ,iK,d+20)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
o=iL
x=14
goto c
G: *_i32(a,uint32(l3))=2
c2=0
*_i32(a,uint32(l0)+4)=c2
y=c2
goto e
}
func Fn26780(m*base.Module){a:=m.M
var b int32
b= *(*int32)(unsafe.Add(a,_consts[59]))
if b==0{*(*int32)(unsafe.Add(a,_consts[60]))=16848
*(*int32)(unsafe.Add(a,_consts[61]))=16849
*(*int32)(unsafe.Add(a,_consts[62]))=16850
*(*int32)(unsafe.Add(a,_consts[63]))=16851
*(*int32)(unsafe.Add(a,_consts[64]))=16852
*(*int32)(unsafe.Add(a,_consts[65]))=16853
*(*int32)(unsafe.Add(a,_consts[66]))=16854
*(*int32)(unsafe.Add(a,_consts[67]))=16855
*(*int32)(unsafe.Add(a,_consts[68]))=16856
*(*int32)(unsafe.Add(a,_consts[69]))=16857
*(*int32)(unsafe.Add(a,_consts[70]))=16858
*(*int32)(unsafe.Add(a,_consts[71]))=16859
*(*int32)(unsafe.Add(a,_consts[72]))=16860
*(*int32)(unsafe.Add(a,_consts[73]))=16861
*(*int32)(unsafe.Add(a,_consts[74]))=16862
*(*int32)(unsafe.Add(a,_consts[75]))=16863
*(*int32)(unsafe.Add(a,_consts[76]))=16864
*(*int32)(unsafe.Add(a,_consts[77]))=16865
*(*int32)(unsafe.Add(a,_consts[78]))=16866
*(*int32)(unsafe.Add(a,_consts[79]))=16867
*(*int32)(unsafe.Add(a,_consts[80]))=16868
*(*int32)(unsafe.Add(a,_consts[81]))=16869
*(*int32)(unsafe.Add(a,_consts[82]))=16870
*(*int32)(unsafe.Add(a,_consts[83]))=16871
*(*int32)(unsafe.Add(a,_consts[84]))=16872
*(*int32)(unsafe.Add(a,_consts[85]))=16873
*(*int32)(unsafe.Add(a,_consts[86]))=16874
*(*int32)(unsafe.Add(a,_consts[87]))=16875
*(*int32)(unsafe.Add(a,_consts[88]))=16876
*(*int32)(unsafe.Add(a,_consts[89]))=16877
*(*int32)(unsafe.Add(a,_consts[90]))=16878
*(*int32)(unsafe.Add(a,_consts[91]))=16879
*(*int32)(unsafe.Add(a,_consts[92]))=16880
*(*int32)(unsafe.Add(a,_consts[93]))=16881
*(*int32)(unsafe.Add(a,_consts[94]))=16882
*(*int32)(unsafe.Add(a,_consts[95]))=16883
*(*int32)(unsafe.Add(a,_consts[96]))=16884
*(*int32)(unsafe.Add(a,_consts[97]))=16885
*(*int32)(unsafe.Add(a,_consts[98]))=16886
*(*int32)(unsafe.Add(a,_consts[99]))=16887
*(*int32)(unsafe.Add(a,_consts[100]))=16888
*(*int32)(unsafe.Add(a,_consts[101]))=16889
*(*int32)(unsafe.Add(a,_consts[102]))=16890
*(*int32)(unsafe.Add(a,_consts[103]))=16891
*(*int32)(unsafe.Add(a,_consts[104]))=16892
*(*int32)(unsafe.Add(a,_consts[105]))=16893
*(*int32)(unsafe.Add(a,_consts[106]))=16894
*(*int32)(unsafe.Add(a,_consts[107]))=16895
*(*int32)(unsafe.Add(a,_consts[108]))=16896
*(*int32)(unsafe.Add(a,_consts[109]))=16897
*(*int32)(unsafe.Add(a,_consts[110]))=16898
*(*int32)(unsafe.Add(a,_consts[111]))=16899
*(*int32)(unsafe.Add(a,_consts[112]))=16900
*(*int32)(unsafe.Add(a,_consts[113]))=16901
*(*int32)(unsafe.Add(a,_consts[114]))=16902
*(*int32)(unsafe.Add(a,_consts[115]))=16903
*(*int32)(unsafe.Add(a,_consts[116]))=16904
*(*int32)(unsafe.Add(a,_consts[117]))=16905
*(*int32)(unsafe.Add(a,_consts[118]))=16906
*(*int32)(unsafe.Add(a,_consts[119]))=16907
*(*int32)(unsafe.Add(a,_consts[120]))=16908
*(*int32)(unsafe.Add(a,_consts[121]))=16909
*(*int32)(unsafe.Add(a,_consts[122]))=16910
*(*int32)(unsafe.Add(a,_consts[123]))=16911
*(*int32)(unsafe.Add(a,_consts[124]))=16912
*(*int32)(unsafe.Add(a,_consts[125]))=16913
*(*int32)(unsafe.Add(a,_consts[126]))=16914
*(*int32)(unsafe.Add(a,_consts[127]))=16915
*(*int32)(unsafe.Add(a,_consts[128]))=16916
*(*int32)(unsafe.Add(a,_consts[129]))=16917
*(*int32)(unsafe.Add(a,_consts[130]))=16918
*(*int32)(unsafe.Add(a,_consts[131]))=16919
*(*int32)(unsafe.Add(a,_consts[132]))=16920
*(*int32)(unsafe.Add(a,_consts[133]))=16921
*(*int32)(unsafe.Add(a,_consts[134]))=16922
*(*int32)(unsafe.Add(a,_consts[135]))=16923
*(*int32)(unsafe.Add(a,_consts[136]))=16924
*(*int32)(unsafe.Add(a,_consts[137]))=16925
*(*int32)(unsafe.Add(a,_consts[138]))=16926
*(*int32)(unsafe.Add(a,_consts[139]))=16927
*(*int32)(unsafe.Add(a,_consts[140]))=16928
*(*int32)(unsafe.Add(a,_consts[141]))=16929
*(*int32)(unsafe.Add(a,_consts[142]))=16930
*(*int32)(unsafe.Add(a,_consts[143]))=16931
*(*int32)(unsafe.Add(a,_consts[144]))=16932
*(*int32)(unsafe.Add(a,_consts[145]))=16933
*(*int32)(unsafe.Add(a,_consts[146]))=16934
*(*int32)(unsafe.Add(a,_consts[147]))=16935
*(*int32)(unsafe.Add(a,_consts[148]))=16936
*(*int32)(unsafe.Add(a,_consts[149]))=16937
*(*int32)(unsafe.Add(a,_consts[150]))=16938
*(*int32)(unsafe.Add(a,_consts[151]))=16939
*(*int32)(unsafe.Add(a,_consts[152]))=16940
*(*int32)(unsafe.Add(a,_consts[153]))=16941
*(*int32)(unsafe.Add(a,_consts[154]))=16942
*(*int32)(unsafe.Add(a,_consts[155]))=16943
*(*int32)(unsafe.Add(a,_consts[156]))=16944
*(*int32)(unsafe.Add(a,_consts[157]))=16945
*(*int32)(unsafe.Add(a,_consts[158]))=16946
*(*int32)(unsafe.Add(a,_consts[159]))=16947
*(*int32)(unsafe.Add(a,_consts[160]))=16948
*(*int32)(unsafe.Add(a,_consts[161]))=16949
*(*int32)(unsafe.Add(a,_consts[162]))=16950
*(*int32)(unsafe.Add(a,_consts[163]))=16951
*(*int32)(unsafe.Add(a,_consts[164]))=16952
*(*int32)(unsafe.Add(a,_consts[165]))=16953
*(*int32)(unsafe.Add(a,_consts[166]))=16954
*(*int32)(unsafe.Add(a,_consts[167]))=16955
*(*int32)(unsafe.Add(a,_consts[168]))=16956
*(*int32)(unsafe.Add(a,_consts[169]))=16957
*(*int32)(unsafe.Add(a,_consts[170]))=16958
*(*int32)(unsafe.Add(a,_consts[171]))=16959
*(*int32)(unsafe.Add(a,_consts[172]))=16960
*(*int32)(unsafe.Add(a,_consts[173]))=16961
*(*int32)(unsafe.Add(a,_consts[174]))=16962
*(*int32)(unsafe.Add(a,_consts[175]))=16963
*(*int32)(unsafe.Add(a,_consts[176]))=16964
*(*int32)(unsafe.Add(a,_consts[177]))=16965
*(*int32)(unsafe.Add(a,_consts[178]))=16966
*(*int32)(unsafe.Add(a,_consts[179]))=16967
*(*int32)(unsafe.Add(a,_consts[180]))=16968
*(*int32)(unsafe.Add(a,_consts[181]))=16969
*(*int32)(unsafe.Add(a,_consts[182]))=16970
*(*int32)(unsafe.Add(a,_consts[183]))=16971
*(*int32)(unsafe.Add(a,_consts[184]))=16972
*(*int32)(unsafe.Add(a,_consts[185]))=16973
*(*int32)(unsafe.Add(a,_consts[186]))=16974
*(*int32)(unsafe.Add(a,_consts[187]))=16975
*(*int32)(unsafe.Add(a,_consts[188]))=16976
*(*int32)(unsafe.Add(a,_consts[189]))=16977
*(*int32)(unsafe.Add(a,_consts[190]))=16978
*(*int32)(unsafe.Add(a,_consts[191]))=16979
*(*int32)(unsafe.Add(a,_consts[192]))=16980
*(*int32)(unsafe.Add(a,_consts[193]))=16981
*(*int32)(unsafe.Add(a,_consts[194]))=16982
*(*int32)(unsafe.Add(a,_consts[195]))=16983
*(*int32)(unsafe.Add(a,_consts[196]))=16984
*(*int32)(unsafe.Add(a,_consts[197]))=16985
*(*int32)(unsafe.Add(a,_consts[198]))=16986
*(*int32)(unsafe.Add(a,_consts[199]))=16987
*(*int32)(unsafe.Add(a,_consts[200]))=16988
*(*int32)(unsafe.Add(a,_consts[201]))=16989
*(*int32)(unsafe.Add(a,_consts[202]))=16990
*(*int32)(unsafe.Add(a,_consts[203]))=16991
*(*int32)(unsafe.Add(a,_consts[204]))=16992
*(*int32)(unsafe.Add(a,_consts[205]))=16993
*(*int32)(unsafe.Add(a,_consts[206]))=16994
*(*int32)(unsafe.Add(a,_consts[207]))=16995
*(*int32)(unsafe.Add(a,_consts[208]))=16996
*(*int32)(unsafe.Add(a,_consts[209]))=16997
*(*int32)(unsafe.Add(a,_consts[210]))=16998
*(*int32)(unsafe.Add(a,_consts[211]))=16999
*(*int32)(unsafe.Add(a,_consts[212]))=17000
*(*int32)(unsafe.Add(a,_consts[213]))=17001
*(*int32)(unsafe.Add(a,_consts[214]))=17002
*(*int32)(unsafe.Add(a,_consts[215]))=17003
*(*int32)(unsafe.Add(a,_consts[216]))=17004
*(*int32)(unsafe.Add(a,_consts[217]))=17005
*(*int32)(unsafe.Add(a,_consts[218]))=17006
*(*int32)(unsafe.Add(a,_consts[219]))=17007
*(*int32)(unsafe.Add(a,_consts[220]))=17008
*(*int32)(unsafe.Add(a,_consts[221]))=17009
*(*int32)(unsafe.Add(a,_consts[222]))=17010
*(*int32)(unsafe.Add(a,_consts[223]))=17011
*(*int32)(unsafe.Add(a,_consts[224]))=17012
*(*int32)(unsafe.Add(a,_consts[225]))=17013
*(*int32)(unsafe.Add(a,_consts[226]))=17014
*(*int32)(unsafe.Add(a,_consts[227]))=17015
*(*int32)(unsafe.Add(a,_consts[228]))=17016
*(*int32)(unsafe.Add(a,_consts[229]))=17017
*(*int32)(unsafe.Add(a,_consts[230]))=17018
*(*int32)(unsafe.Add(a,_consts[231]))=17019
*(*int32)(unsafe.Add(a,_consts[232]))=17020
*(*int32)(unsafe.Add(a,_consts[233]))=17021
*(*int32)(unsafe.Add(a,_consts[234]))=17022
*(*int32)(unsafe.Add(a,_consts[235]))=17023
*(*int32)(unsafe.Add(a,_consts[236]))=17024
*(*int32)(unsafe.Add(a,_consts[237]))=17025
*(*int32)(unsafe.Add(a,_consts[238]))=17026
*(*int32)(unsafe.Add(a,_consts[239]))=17027
*(*int32)(unsafe.Add(a,_consts[240]))=17028
*(*int32)(unsafe.Add(a,_consts[241]))=17029
*(*int32)(unsafe.Add(a,_consts[242]))=17030
*(*int32)(unsafe.Add(a,_consts[243]))=17031
*(*int32)(unsafe.Add(a,_consts[244]))=17032
*(*int32)(unsafe.Add(a,_consts[245]))=17033
*(*int32)(unsafe.Add(a,_consts[246]))=17034
*(*int32)(unsafe.Add(a,_consts[247]))=17035
*(*int32)(unsafe.Add(a,_consts[248]))=17036
*(*int32)(unsafe.Add(a,_consts[249]))=17037
*(*int32)(unsafe.Add(a,_consts[250]))=17038
*(*int32)(unsafe.Add(a,_consts[251]))=17039
*(*int32)(unsafe.Add(a,_consts[252]))=17040
*(*int32)(unsafe.Add(a,_consts[253]))=17041
*(*int32)(unsafe.Add(a,_consts[254]))=17042
*(*int32)(unsafe.Add(a,_consts[255]))=17043
*(*int32)(unsafe.Add(a,_consts[256]))=17044
*(*int32)(unsafe.Add(a,_consts[257]))=17045
*(*int32)(unsafe.Add(a,_consts[258]))=17046
*(*int32)(unsafe.Add(a,_consts[259]))=17047
*(*int32)(unsafe.Add(a,_consts[260]))=17048
*(*int32)(unsafe.Add(a,_consts[261]))=17049
*(*int32)(unsafe.Add(a,_consts[262]))=17050
*(*int32)(unsafe.Add(a,_consts[263]))=17051
*(*int32)(unsafe.Add(a,_consts[264]))=17052
*(*int32)(unsafe.Add(a,_consts[265]))=17053
*(*int32)(unsafe.Add(a,_consts[266]))=17054
*(*int32)(unsafe.Add(a,_consts[267]))=17055
*(*int32)(unsafe.Add(a,_consts[268]))=17056
*(*int32)(unsafe.Add(a,_consts[269]))=17057
*(*int32)(unsafe.Add(a,_consts[270]))=17058
*(*int32)(unsafe.Add(a,_consts[271]))=17059
*(*int32)(unsafe.Add(a,_consts[272]))=17060
*(*int32)(unsafe.Add(a,_consts[273]))=17061
*(*int32)(unsafe.Add(a,_consts[274]))=17062
*(*int32)(unsafe.Add(a,_consts[275]))=17063
*(*int32)(unsafe.Add(a,_consts[276]))=17064
*(*int32)(unsafe.Add(a,_consts[277]))=17065
*(*int32)(unsafe.Add(a,_consts[278]))=17066
*(*int32)(unsafe.Add(a,_consts[279]))=17067
*(*int32)(unsafe.Add(a,_consts[280]))=17068
*(*int32)(unsafe.Add(a,_consts[281]))=17069
*(*int32)(unsafe.Add(a,_consts[282]))=17070
*(*int32)(unsafe.Add(a,_consts[283]))=17071
*(*int32)(unsafe.Add(a,_consts[284]))=17072
*(*int32)(unsafe.Add(a,_consts[285]))=17073
*(*int32)(unsafe.Add(a,_consts[286]))=17074
*(*int32)(unsafe.Add(a,_consts[287]))=17075
*(*int32)(unsafe.Add(a,_consts[288]))=17076
*(*int32)(unsafe.Add(a,_consts[289]))=17077
*(*int32)(unsafe.Add(a,_consts[290]))=17078
*(*int32)(unsafe.Add(a,_consts[291]))=17079
*(*int32)(unsafe.Add(a,_consts[292]))=17080
*(*int32)(unsafe.Add(a,_consts[293]))=17081
*(*int32)(unsafe.Add(a,_consts[294]))=17082
*(*int32)(unsafe.Add(a,_consts[295]))=17083
*(*int32)(unsafe.Add(a,_consts[296]))=17084
*(*int32)(unsafe.Add(a,_consts[297]))=17085
*(*int32)(unsafe.Add(a,_consts[298]))=17086
*(*int32)(unsafe.Add(a,_consts[299]))=17087
*(*int32)(unsafe.Add(a,_consts[300]))=17088
*(*int32)(unsafe.Add(a,_consts[301]))=17089
*(*int32)(unsafe.Add(a,_consts[302]))=17090
*(*int32)(unsafe.Add(a,_consts[303]))=17091
*(*int32)(unsafe.Add(a,_consts[304]))=17092
*(*int32)(unsafe.Add(a,_consts[305]))=17093
*(*int32)(unsafe.Add(a,_consts[306]))=17094
*(*int32)(unsafe.Add(a,_consts[307]))=17095
*(*int32)(unsafe.Add(a,_consts[308]))=17096
*(*int32)(unsafe.Add(a,_consts[309]))=17097
*(*int32)(unsafe.Add(a,_consts[310]))=17098
*(*int32)(unsafe.Add(a,_consts[311]))=17099
*(*int32)(unsafe.Add(a,_consts[312]))=17100
*(*int32)(unsafe.Add(a,_consts[313]))=17101
*(*int32)(unsafe.Add(a,_consts[314]))=17102
*(*int32)(unsafe.Add(a,_consts[315]))=17103
*(*int32)(unsafe.Add(a,_consts[316]))=17104
*(*int32)(unsafe.Add(a,_consts[317]))=17105
*(*int32)(unsafe.Add(a,_consts[318]))=17106
*(*int32)(unsafe.Add(a,_consts[319]))=17107
*(*int32)(unsafe.Add(a,_consts[320]))=17108
*(*int32)(unsafe.Add(a,_consts[321]))=17109
*(*int32)(unsafe.Add(a,_consts[322]))=17110
*(*int32)(unsafe.Add(a,_consts[323]))=17111
*(*int32)(unsafe.Add(a,_consts[324]))=17112
*(*int32)(unsafe.Add(a,_consts[325]))=17113
*(*int32)(unsafe.Add(a,_consts[326]))=17114
*(*int32)(unsafe.Add(a,_consts[327]))=17115
*(*int32)(unsafe.Add(a,_consts[328]))=17116
*(*int32)(unsafe.Add(a,_consts[329]))=17117
*(*int32)(unsafe.Add(a,_consts[330]))=17118
*(*int32)(unsafe.Add(a,_consts[331]))=17119
*(*int32)(unsafe.Add(a,_consts[332]))=17120
*(*int32)(unsafe.Add(a,_consts[333]))=17121
*(*int32)(unsafe.Add(a,_consts[334]))=17122
*(*int32)(unsafe.Add(a,_consts[335]))=17123
*(*int32)(unsafe.Add(a,_consts[336]))=17124
*(*int32)(unsafe.Add(a,_consts[337]))=17125
*(*int32)(unsafe.Add(a,_consts[338]))=17126
*(*int32)(unsafe.Add(a,_consts[339]))=17127
*(*int32)(unsafe.Add(a,_consts[340]))=17128
*(*int32)(unsafe.Add(a,_consts[341]))=17129
*(*int32)(unsafe.Add(a,_consts[342]))=17130
*(*int32)(unsafe.Add(a,_consts[343]))=17131
*(*int32)(unsafe.Add(a,_consts[344]))=17132
*(*int32)(unsafe.Add(a,_consts[345]))=17133
*(*int32)(unsafe.Add(a,_consts[346]))=17134
*(*int32)(unsafe.Add(a,_consts[347]))=17135
*(*int32)(unsafe.Add(a,_consts[348]))=17136
*(*int32)(unsafe.Add(a,_consts[349]))=17137
*(*int32)(unsafe.Add(a,_consts[350]))=17138
*(*int32)(unsafe.Add(a,_consts[351]))=17139
*(*int32)(unsafe.Add(a,_consts[352]))=17140
*(*int32)(unsafe.Add(a,_consts[353]))=17141
*(*int32)(unsafe.Add(a,_consts[354]))=17142
*(*int32)(unsafe.Add(a,_consts[355]))=17143
*(*int32)(unsafe.Add(a,_consts[356]))=17144
*(*int32)(unsafe.Add(a,_consts[357]))=17145
*(*int32)(unsafe.Add(a,_consts[358]))=17146
*(*int32)(unsafe.Add(a,_consts[359]))=17147
*(*int32)(unsafe.Add(a,_consts[360]))=17148
*(*int32)(unsafe.Add(a,_consts[361]))=17149
*(*int32)(unsafe.Add(a,_consts[362]))=17150
*(*int32)(unsafe.Add(a,_consts[363]))=17151
*(*int32)(unsafe.Add(a,_consts[364]))=17152
*(*int32)(unsafe.Add(a,_consts[365]))=17153
*(*int32)(unsafe.Add(a,_consts[366]))=17154
*(*int32)(unsafe.Add(a,_consts[367]))=17155
*(*int32)(unsafe.Add(a,_consts[368]))=17156
*(*int32)(unsafe.Add(a,_consts[369]))=17157
*(*int32)(unsafe.Add(a,_consts[370]))=17158
*(*int32)(unsafe.Add(a,_consts[371]))=17159
*(*int32)(unsafe.Add(a,_consts[372]))=17160
*(*int32)(unsafe.Add(a,_consts[373]))=17161
*(*int32)(unsafe.Add(a,_consts[374]))=17162
*(*int32)(unsafe.Add(a,_consts[375]))=17163
*(*int32)(unsafe.Add(a,_consts[376]))=17164
*(*int32)(unsafe.Add(a,_consts[377]))=17165
*(*int32)(unsafe.Add(a,_consts[378]))=17166
*(*int32)(unsafe.Add(a,_consts[379]))=17167
*(*int32)(unsafe.Add(a,_consts[380]))=17168
*(*int32)(unsafe.Add(a,_consts[381]))=17169
*(*int32)(unsafe.Add(a,_consts[382]))=17170
*(*int32)(unsafe.Add(a,_consts[383]))=17171
*(*int32)(unsafe.Add(a,_consts[384]))=17172
*(*int32)(unsafe.Add(a,_consts[385]))=17173
*(*int32)(unsafe.Add(a,_consts[386]))=17174
*(*int32)(unsafe.Add(a,_consts[387]))=17175
*(*int32)(unsafe.Add(a,_consts[388]))=17176
*(*int32)(unsafe.Add(a,_consts[389]))=17177
*(*int32)(unsafe.Add(a,_consts[390]))=17178
*(*int32)(unsafe.Add(a,_consts[391]))=17179
*(*int32)(unsafe.Add(a,_consts[392]))=17180
*(*int32)(unsafe.Add(a,_consts[393]))=17181
*(*int32)(unsafe.Add(a,_consts[394]))=17182
*(*int32)(unsafe.Add(a,_consts[395]))=17183
*(*int32)(unsafe.Add(a,_consts[396]))=17184
*(*int32)(unsafe.Add(a,_consts[397]))=17185
*(*int32)(unsafe.Add(a,_consts[398]))=17186
*(*int32)(unsafe.Add(a,_consts[399]))=17187
*(*int32)(unsafe.Add(a,_consts[400]))=17188
*(*int32)(unsafe.Add(a,_consts[401]))=17189
*(*int32)(unsafe.Add(a,_consts[402]))=17190
*(*int32)(unsafe.Add(a,_consts[403]))=17191
*(*int32)(unsafe.Add(a,_consts[404]))=17192
*(*int32)(unsafe.Add(a,_consts[405]))=17193
*(*int32)(unsafe.Add(a,_consts[406]))=17194
*(*int32)(unsafe.Add(a,_consts[407]))=17195
*(*int32)(unsafe.Add(a,_consts[408]))=17196
*(*int32)(unsafe.Add(a,_consts[409]))=17197
*(*int32)(unsafe.Add(a,_consts[410]))=17198
*(*int32)(unsafe.Add(a,_consts[411]))=17199
*(*int32)(unsafe.Add(a,_consts[412]))=17200
*(*int32)(unsafe.Add(a,_consts[413]))=17201
*(*int32)(unsafe.Add(a,_consts[414]))=17202
*(*int32)(unsafe.Add(a,_consts[415]))=17203
*(*int32)(unsafe.Add(a,_consts[416]))=17204
*(*int32)(unsafe.Add(a,_consts[417]))=17205
*(*int32)(unsafe.Add(a,_consts[418]))=17206
*(*int32)(unsafe.Add(a,_consts[419]))=17207
*(*int32)(unsafe.Add(a,_consts[420]))=17208
*(*int32)(unsafe.Add(a,_consts[421]))=17209
*(*int32)(unsafe.Add(a,_consts[422]))=17210
*(*int32)(unsafe.Add(a,_consts[423]))=17211
*(*int32)(unsafe.Add(a,_consts[424]))=17212
*(*int32)(unsafe.Add(a,_consts[425]))=17213
*(*int32)(unsafe.Add(a,_consts[426]))=17214
*(*int32)(unsafe.Add(a,_consts[427]))=17215
*(*int32)(unsafe.Add(a,_consts[428]))=17216
*(*int32)(unsafe.Add(a,_consts[429]))=17217
*(*int32)(unsafe.Add(a,_consts[430]))=17218
*(*int32)(unsafe.Add(a,_consts[431]))=17219
*(*int32)(unsafe.Add(a,_consts[432]))=17220
*(*int32)(unsafe.Add(a,_consts[433]))=17221
*(*int32)(unsafe.Add(a,_consts[434]))=17222
*(*int32)(unsafe.Add(a,_consts[435]))=17223
*(*int32)(unsafe.Add(a,_consts[436]))=17224
*(*int32)(unsafe.Add(a,_consts[437]))=17225
*(*int32)(unsafe.Add(a,_consts[438]))=17226
*(*int32)(unsafe.Add(a,_consts[439]))=17227
*(*int32)(unsafe.Add(a,_consts[59]))=1
}else{}
return
}
func Fn31098(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var am,fP,fQ,fR,b,fS,fT,aV,an,cr,cs,aW,fU,ct,fV,fW int32
var cu,fX,N,fY,fZ,aX,ao,cv,cw,aY,f0,cx,f1,f2,cy,f3 int32
var ap,cz,f4,aq,aZ,e,f5,cA,f6,f7,f8,ar,f9,ga,cB,cC int32
var cD,a0,v,a1,O,cE,a2,cF,cG,as,at,cH,cI,gb,gc,gd int32
var ge,a3,a4,au,a5,cJ,cK,cL,cM,P,cN,gf,a6,gg,cO,n int32
var cP,a7,a8,gh,cQ,cR,a9,w,ba,Q,cS,bb,cT,cU,av,aw int32
var cV,cW,gi,gj,cX,cY,bc,x,bd,R,cZ,be,c0,c1,ax,ay int32
var c2,c3,gk,c4,gl,az,bf,c5,aA,c6,c7,gm,S,c8,gn,bg int32
var bh,c9,gp,aB,gq,gr,gs,gt,gu,gv,gw,gx,gy,da,db,dc int32
var i,bi,bj,bk,dd,bl,de,gz,df,dg,bm,y,bn,T,dh,bo int32
var di,dj,aC,aD,dk,dl,gA,gB,gC,gD,bp,gE,gF,gG,dm,gH int32
var dn,do,gI,dp,gJ,dq,dr,bq,z,br,U,ds,bs,dt,du,aE int32
var aF,dv,dw,gK,gL,gM,gN,gO,dx,gP,bt,gQ,dy,gR,bu,dz int32
var gS,dA,bv,dB,A,k,gT,gU,B,bw,gV,V,W,gW,dC,dD int32
var bx,C,by,X,dE,bz,dF,dG,aG,aH,dH,dI,gX,gY,dJ,aI int32
var dK,gZ,g0,o,g1,g2,bA,aJ,dL,p,g3,bB,bC,bD,dM,dN int32
var dO,bE,dP,bF,dQ,g4,g5,g6,g7,dR,g8,dS,g9,Y,dT,ha int32
var hb,hc,dU,hd,he,hf,Z,hg,dV,dW,hh,dX,D,hi,hj,E int32
var bG,hk,hl,bH,dY,F,hm,hn,dZ,ho,hp,s,aa,d0,hq,q int32
var d1,d2,bI,bJ,bK,bL,d3,d4,d5,d6,d7,hr,hs,aK,bM,G int32
var d8,d9,ab,aL,ht,ea,aM,eb,ec,ac,H,ad,hu,hv,ed,hw int32
var bN,bO,ee,hx,hy,aN,ef,eg,eh,hz,t,ei,ej,hA,ek,hB int32
var bP,el,bQ,em,en,I,hC,f,bR,u,r,hD,eo,hE,hF,ep int32
var eq,ae,j,J,bS,bT,hG,af,h,hH,bU,bV,er,hI,hJ,d int32
var es,hK,hL,et,hM,hN,eu,hO,ag,ev,hP,bW,aO,bX,ew,bY int32
var ex,bZ,ey,ez,eA,eB,b0,eC,eD,hQ,eE,eF,eG,b1,eH,hR int32
var b2,eI,b3,hS,eJ,hT,eK,eL,eM,hU,hV,b4,eN,eO,hW,hX int32
var hY,hZ,h0,h1,h2,h3,h4,eP,h5,h6,h7,eQ,h8,eR,eS,b5 int32
var eT,eU,eV,eW,aP,b6,aQ,b7,aR,eX,eY,eZ,e0,e1,e2,e3 int32
var e4,b8,b9,ca,e5,e6,e7,e8,e9,fa,fb,cb,cc,fc,fd,fe int32
var ff,fg,fh,ah,fi,h9,ia,cd,fj,ib,ic,id,ie,ig,ih,ii int32
var ij,ik,il,ce,fk,fl,im,in,fm,io,ip,iq,ir,is,cf,cg int32
var fn,fo,fp,aS,aT,l,ch,it,ai,fq,fr,fs,iu,iv,iw,ft int32
var fu,ix,ci,fv,iy,fw,iz,aj,iA,iB,c,g,iC,iD,iE,iF int32
var iG,cj,fx,iH,ck,iI,iJ,fy,cl,fz,ak,fA,al,fB,cm,fC int32
var aU,cn,fD,fE,iK,fF,fG,co,iL,iM,iN,cp,iO,fH,fI,iP int32
var cq,fJ,fK,fL,iQ,fM,fN,fO,K,L int32
var iR,iS,iT,iU,iV,iW int64
am=0
fP=m.G0
fQ=m.G4
if fP-fQ<65536{goto K
}
fR=m.G0
b=fR-384
m.G0=b
*_i32(a,uint32(l1))=1
fS= *_i32(a,uint32(l1)+136)
if fS==0{goto L
}
M:fY= *_i32(a,uint32(l1)+320)
if fY==0{goto N
}
O:cz=Fn30803(m,l0,0)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
if cz!=0{K=cz
L=b
goto e
}
aq=0
*_i32(a,uint32(b)+108)=aq
aZ= *_i32(a,uint32(l1)+100)
e= *_i32(a,uint32(l1)+104)
f5= *_i32(a,uint32(l1)+136)
cA=b+8
base.MemoryFill(m,cA,aq,int32(100))
f6= *_i32(a,uint32(f5)+4)
f7= *_i32(a,uint32(f6))
m.T0[f7].(func(*base.Module,int32,int32,int32,int32))(m,cA,aq,aq,aZ)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
*_i32(a,uint32(b)+80)=e
ar= *_i32(a,uint32(e)+8)
f9=Fn30819(m,e,31)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
if f9!=0{goto P
}
cB= *_i32(a,uint32(e)+32)
cC=8478942
cD=int32(*_u8(a,uint32(cB)))
if cD==0{goto Q
}
a0=cB+1
v=cC
a1=30
O=cD
R:cE=int32(*_u8(a,uint32(v)))
if O!=cE{as=v
at=O
goto m
}
if cE==0{as=v
at=O
goto m
}
if a1==0{as=v
at=O
goto m
}
a2=1
cF=v+a2
cG=int32(*_u8(a,uint32(a0)))
if cG!=0{a0=a0+a2
v=cF
a1=a1-a2
O=cG
goto R
}
as=cF
at=0
m:cH=as
cI=at
S:gb=int32(*_u8(a,uint32(cH)))
Fn30821(m,e)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
if cI-gb!=0{goto T
}
gd= *_i32(a,uint32(e)+20)
if gd==0{goto U
}
a3=b+112
a4=265
au=a3
a5=am
cJ=am
V:cK= *_i32(a,uint32(e)+4)
cL= *_i32(a,uint32(e)+8)
cM=cK-cL
if uint32(a4)<uint32(cM){goto W
}
P=cM
X:if cK!=cL{goto Y
}
Z:a6=P+au
gg=0
*_u8(a,uint32(a6))=uint8(gg)
cO=P+cJ
if uint32(b+112)<uint32(a6-6){goto aa
}
aA=a5
ab:if uint32(cO)<=9{goto ac
}
c6=9
c7=a6-c6
iR= *_i64(a,uint32(c7))
gm=int32(*_u8(a,uint32(c7)+8))
*_u8(a,uint32(b)+120)=uint8(gm)
*_i64(a,uint32(b)+112)=iR
a4=256
au=a3|9
a5=aA
cJ=c6
goto V
K:base.Wasm_trap_unreachable()
for{}
e:m.G0=L+384
return K
L:fT= *_i32(a,uint32(l1)+96)
aV= *_i32(a,uint32(fT)+4)
an=0
if aV==an{N=an
goto n
}
cr= *_i32(a,uint32(aV)+16)
if cr==0{N=an
goto n
}
cs=aV+20
aW=cs
ad:fU= *_i32(a,uint32(aW))
ct= *_i32(a,uint32(fU))
fV= *_i32(a,uint32(ct)+8)
fW=Fn37990(m,fV,8424998)
a=m.M
if fW!=0{goto ae
}
fX= *_i32(a,uint32(ct)+20)
N=fX
n:if N==0{goto af
}
*_i32(a,uint32(l1)+136)=N
goto M
ae:cu=aW+4
if uint32(cu)<uint32(cs+cr<<2){aW=cu
goto ad
}
N=an
goto n
af:K=11
L=b
goto e
N:fZ= *_i32(a,uint32(l1)+96)
aX= *_i32(a,uint32(fZ)+4)
ao=0
if aX==ao{ap=ao
goto o
}
cv= *_i32(a,uint32(aX)+16)
if cv==0{ap=ao
goto o
}
cw=aX+20
aY=cw
ag:f0= *_i32(a,uint32(aY))
cx= *_i32(a,uint32(f0))
f1= *_i32(a,uint32(cx)+8)
f2=Fn37990(m,f1,8657792)
a=m.M
if f2!=0{goto ah
}
f3= *_i32(a,uint32(cx)+20)
ap=f3
o: *_i32(a,uint32(l1)+320)=ap
goto O
ah:cy=aY+4
if uint32(cy)<uint32(cw+cv<<2){aY=cy
goto ag
}
ap=ao
goto o
a:return 0
f:iC= *_i32(a,uint32(g)+84)
if iC!=0{goto ai
}
aj:iF= *_i32(a,uint32(g)+32)
m.T0[iF].(func(*base.Module,int32))(m,g+8)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
cj= *_i32(a,uint32(g)+4)
if l2<0{K=cj
L=g
goto e
}
if cj!=0{K=cj
L=g
goto e
}
if l2&65535!=0{goto ak
}
fx=0
*_i32(a,uint32(l1)+36)=fx
*_i32(a,uint32(l1)+4)=fx
*_i32(a,uint32(l1)+24)=8682731
iH= *_i32(a,uint32(l1)+296)
*_i32(a,uint32(l1)+16)=iH
ck= *_i32(a,uint32(l1)+176)
*_i32(a,uint32(l1)+20)=ck
iI= *_i32(a,uint32(l1)+8)
iJ=int32(*_u8(a,uint32(l1)+188))
if iJ!=0{goto al
}
fy=2065
am: *_i32(a,uint32(l1)+8)=iI|fy|4096
if ck!=0{goto an
}
fE= *_i32(a,uint32(l1)+140)
if fE==0{goto d
}
*_i32(a,uint32(l1)+20)=fE
d:iK= *_i32(a,uint32(l1)+184)
fF=0
fG=base.B2i32(iK!=fF)
*_i32(a,uint32(l1)+12)=fG
co= *_i32(a,uint32(l1)+180)
if co==fF{goto y
}
iL=Fn37990(m,co,9010400)
a=m.M
if iL!=0{goto ao
}
ap: *_i32(a,uint32(l1)+12)=fG|2
y: *_i64(a,uint32(l1)+28)=0
iN=int32(*_i16(a,uint32(l1)+198))
*_i32(a,uint32(l1)+52)=iN
cp=int32(*_i16(a,uint32(l1)+202))
*_i32(a,uint32(l1)+56)=cp
iO= *_i32(a,uint32(l1)+204)
fH=65535
fI=16
*_i32(a,uint32(l1)+60)=(iO+fH)>>(uint(fI)%32)
iP= *_i32(a,uint32(l1)+208)
cq=(iP+fH)>>(uint(fI)%32)
*_i32(a,uint32(l1)+64)=cq
fJ=int32(*_u16(a,uint32(l1)+68))
if fJ==0{goto aq
}
fL=fJ
ar: *_u16(a,uint32(l1)+72)=uint16(cp)
*_u16(a,uint32(l1)+70)=uint16(cq)
iQ= *_i32(a,uint32(l1)+190)
*_i32(a,uint32(l1)+80)=iQ
fM=cq-cp
fN=base.I32_div_u_s(fL*12,int32(10))
if base.I32_extend16_s(fN)<fM{goto as
}
fO=fN
at: *_u16(a,uint32(l1)+74)=uint16(fO)
K=0
L=g
goto e
b: *_i32(a,uint32(b)+4)=c
g=b
goto f
P:c=2
goto b
Q:cH=cC
cI=0
goto S
T:c=2
goto b
z:c8=Fn30803(m,e,ar)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
if c8!=0{c=c8
goto b
}
bg=S-ar
bh=b+84
c9=Fn30818(m,e,bg,bh)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
if c9!=0{c=c9
goto b
}
*_i32(a,uint32(b)+92)=S
aB= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+12)=aB
*_i32(a,uint32(b)+104)= -1
*_i32(a,uint32(b)+8)=aB
*_i32(a,uint32(b)+88)=bg
*_i32(a,uint32(b)+16)=bg+aB
gq= *_i32(a,uint32(b)+40)
m.T0[gq].(func(*base.Module,int32))(m,b+8)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
gs= *_i32(a,uint32(b)+36)
m.T0[gs].(func(*base.Module,int32))(m,b+8)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
gu= *_i32(a,uint32(b)+8)
gv= *_i32(a,uint32(b)+40)
m.T0[gv].(func(*base.Module,int32))(m,b+8)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
gx= *_i32(a,uint32(b)+36)
m.T0[gx].(func(*base.Module,int32))(m,b+8)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
da= *_i32(a,uint32(b)+8)
db= *_i32(a,uint32(b)+16)
dc=db-6
if uint32(dc)<uint32(da){goto au
}
bi=da
bk=gu
bl=aB
i=bi
bj=bk
dd=bl
av:de= *_i32(a,uint32(b)+20)
if de!=0{c=de
goto b
}
gz=int32(*_u8(a,uint32(i)))
if gz!=83{goto p
}
if uint32(db-9)<uint32(i){goto p
}
df=9147840
dg=int32(*_u8(a,uint32(i)))
if dg==0{goto aw
}
bm=i+1
y=df
bn=8
T=dg
ax:dh=int32(*_u8(a,uint32(y)))
if T!=dh{aC=y
aD=T
goto q
}
if dh==0{aC=y
aD=T
goto q
}
if bn==0{aC=y
aD=T
goto q
}
bo=1
di=y+bo
dj=int32(*_u8(a,uint32(bm)))
if dj!=0{bm=bm+bo
y=di
bn=bn-bo
T=dj
goto ax
}
aC=di
aD=0
q:dk=aC
dl=aD
ay:gA=int32(*_u8(a,uint32(dk)))
if dl-gA!=0{goto p
}
*_i32(a,uint32(b)+8)=dd
gB= *_i32(a,uint32(b)+64)
m.T0[gB].(func(*base.Module,int32,int32))(m,b+8,b+112)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
gD= *_i32(a,uint32(b)+116)
bp= *_i32(a,uint32(b)+112)
if gD-bp!=5{goto A
}
gE= *_i32(a,uint32(bp))
gF=int32(*_u8(a,uint32(bp+4)))
if gE^2019903528|(gF^41)!=0{goto A
}
*_i32(a,uint32(b)+8)=bj
gG= *_i32(a,uint32(b)+44)
dm=m.T0[gG].(func(*base.Module,int32)int32)(m,b+8)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
if dm<0{goto az
}
*_i32(a,uint32(b)+96)=dm
A:dn= *_i32(a,uint32(b)+84)
do=i-dn+10
if do==S{goto aA
}
bt=do
aB:Fn30820(m,e,bh)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
dy=Fn30803(m,e,ar)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
if dy!=0{c=dy
goto b
}
bu=bt-ar
dz=Fn30818(m,e,bu,bh)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
if dz!=0{c=dz
goto b
}
*_i32(a,uint32(b)+88)=bu
*_i32(a,uint32(b)+92)=bt
dA= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+12)=dA
*_i32(a,uint32(b)+4)=0
bv=dA
dB=bu
aC: *_i32(a,uint32(b)+20)=0
A=bv+dB
*_i32(a,uint32(b)+16)=A
k=bv
g: *_i32(a,uint32(b)+8)=k
gT= *_i32(a,uint32(b)+36)
m.T0[gT].(func(*base.Module,int32))(m,b+8)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
B= *_i32(a,uint32(b)+8)
if uint32(B)<uint32(A){goto aD
}
bw=A-18
aE:if uint32(k)<uint32(bw){goto aF
}
aG:if uint32(A)<=uint32(B){goto r
}
gZ= *_i32(a,uint32(b)+40)
m.T0[gZ].(func(*base.Module,int32))(m,b+8)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
o= *_i32(a,uint32(b)+8)
if uint32(A)<=uint32(o){goto r
}
g1= *_i32(a,uint32(b)+20)
if g1!=0{goto r
}
g2=int32(*_u8(a,uint32(B)))
if g2!=47{k=o
goto g
}
if uint32(A)<=uint32(B+2){k=o
goto g
}
bA=B+1
if o==bA{k=o
goto g
}
aJ=o-bA
if 21<uint32(aJ){k=o
goto g
}
dL=11
p=25733200
aH:if dL!=aJ{goto B
}
g3= *_i32(a,uint32(p+4))
bB=0
if aJ==bB{bF=bB
goto C
}
bC=bA
bD=g3
dM=aJ
aI:dN=int32(*_u8(a,uint32(bC)))
dO=int32(*_u8(a,uint32(bD)))
if dN==dO{goto aJ
}
bF=dN-dO
C:if bF!=0{goto B
}
dQ= *_i32(a,uint32(p+12))
if dQ==11{goto aK
}
g7= *_i32(a,uint32(p+8))
switch g7-1{case 0:Y=l1+140
goto h
default:case 2:goto aL
case 3:goto aM
case 5:goto aN
}
dR= *_i32(a,uint32(b)+104)
g8= *_i32(a,uint32(l1)+300)
if uint32(g8)<=uint32(dR){goto aO
}
g9= *_i32(a,uint32(l1)+304)
Y=g9+dR*252
h: *_i32(a,uint32(b)+112)=Y
if uint32(dQ-9)<=1{goto aP
}
dU=0
hd= *_i32(a,uint32(b)+72)
he=m.T0[hd].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+8,p,b+112,dU,dU)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
Z=he
D: *_i32(a,uint32(b)+20)=Z
if Z!=0{c=Z
goto b
}
hg= *_i32(a,uint32(b)+8)
k=hg
goto g
U:ge= *_i32(a,uint32(e)+4)
S=ge
goto z
W:P=a4
goto X
Y:cN=Fn30801(m,e,au,P)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
if cN!=0{c=cN
goto b
}
goto Z
aa:n=b+112
cP=au+(a3^ -6)+P
a7=0-cO
a8=a5
aQ:gh=int32(*_u8(a,uint32(n)))
if gh!=83{goto E
}
cQ=9147840
cR=int32(*_u8(a,uint32(n)))
if cR==0{goto aR
}
a9=n+1
w=cQ
ba=8
Q=cR
aS:cS=int32(*_u8(a,uint32(w)))
if Q!=cS{av=w
aw=Q
goto s
}
if cS==0{av=w
aw=Q
goto s
}
if ba==0{av=w
aw=Q
goto s
}
bb=1
cT=w+bb
cU=int32(*_u8(a,uint32(a9)))
if cU!=0{a9=a9+bb
w=cT
ba=ba-bb
Q=cU
goto aS
}
av=cT
aw=0
s:cV=av
cW=aw
aT:gi=int32(*_u8(a,uint32(cV)))
if cW-gi!=0{goto E
}
c4=10
aU:gl= *_i32(a,uint32(e)+8)
az=a7+(c4+gl)
F:bf=1
c5=cP-bf
if c5!=0{n=n+bf
cP=c5
a7=a7+bf
a8=az
goto aQ
}
aA=az
goto ab
E:gj=int32(*_u8(a,uint32(n+1)))
if gj!=115{az=a8
goto F
}
cX=8535667
cY=int32(*_u8(a,uint32(n)))
if cY==0{goto aV
}
bc=n+1
x=cX
bd=5
R=cY
aW:cZ=int32(*_u8(a,uint32(x)))
if R!=cZ{ax=x
ay=R
goto t
}
if cZ==0{ax=x
ay=R
goto t
}
if bd==0{ax=x
ay=R
goto t
}
be=1
c0=x+be
c1=int32(*_u8(a,uint32(bc)))
if c1!=0{bc=bc+be
x=c0
bd=bd-be
R=c1
goto aW
}
ax=c0
ay=0
t:c2=ax
c3=ay
aX:gk=int32(*_u8(a,uint32(c2)))
if c3-gk!=0{az=a8
goto F
}
c4=7
goto aU
aR:cV=cQ
cW=0
goto aT
aV:c2=cX
c3=0
goto aX
ac:if aA!=0{S=aA
goto z
}
c=3
goto b
au:c=3
goto b
aA: *_i32(a,uint32(b)+4)=0
gP= *_i32(a,uint32(b)+88)
bv=dn
dB=gP
goto aC
aY:c=3
goto b
p:gJ=int32(*_u8(a,uint32(i)+1))
if gJ!=115{goto G
}
dq=8535667
dr=int32(*_u8(a,uint32(i)))
if dr==0{goto aZ
}
bq=i+1
z=dq
br=5
U=dr
a0:ds=int32(*_u8(a,uint32(z)))
if U!=ds{aE=z
aF=U
goto u
}
if ds==0{aE=z
aF=U
goto u
}
if br==0{aE=z
aF=U
goto u
}
bs=1
dt=z+bs
du=int32(*_u8(a,uint32(bq)))
if du!=0{bq=bq+bs
z=dt
br=br-bs
U=du
goto a0
}
aE=dt
aF=0
u:dv=aE
dw=aF
a1:gK=int32(*_u8(a,uint32(dv)))
if dw-gK!=0{goto G
}
c=2
goto b
aw:dk=df
dl=0
goto ay
az:gI= *_i32(a,uint32(b)+84)
dp=i-gI+10
if dp!=S{bt=dp
goto aB
}
c=3
goto b
G:gL= *_i32(a,uint32(b)+40)
m.T0[gL].(func(*base.Module,int32))(m,b+8)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
gN= *_i32(a,uint32(b)+36)
m.T0[gN].(func(*base.Module,int32))(m,b+8)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
dx= *_i32(a,uint32(b)+8)
if uint32(dx)<=uint32(dc){bi=dx
bk=i
bl=bj
i=bi
bj=bk
dd=bl
goto av
}
goto aY
aZ:dv=dq
dw=0
goto a1
a2:hh= *_i32(a,uint32(l1)+300)
if hh==0{goto a3
}
dX= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+4)=dX
if l2<0{g=b
goto f
}
if dX!=0{g=b
goto f
}
D=Fn30728(m,aZ,40,b+4)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
*_i32(a,uint32(l1)+328)=D
hj= *_i32(a,uint32(b)+4)
if hj!=0{g=b
goto f
}
E= *_i32(a,uint32(l1)+104)
bG= *_i32(a,uint32(b)+96)
if bG!=0{goto a4
}
iS= *_i64(a,uint32(E)+32)
*_i64(a,uint32(D)+32)=iS
iT= *_i64(a,uint32(E)+24)
*_i64(a,uint32(D)+24)=iT
iU= *_i64(a,uint32(E)+16)
*_i64(a,uint32(D)+16)=iU
iV= *_i64(a,uint32(E)+8)
*_i64(a,uint32(D)+8)=iV
iW= *_i64(a,uint32(E))
*_i64(a,uint32(D))=iW
hw= *_i32(a,uint32(b)+92)
bN=hw
a5: *_i32(a,uint32(l1)+308)=bN
bO= *_i32(a,uint32(l1)+292)
if bO==0{goto a6
}
if 4<uint32(bO){goto a7
}
ee= *_i32(a,uint32(l1)+288)
if 4<uint32(ee){goto a8
}
hx= *_i32(a,uint32(l1)+328)
hy= *_i32(a,uint32(hx)+4)
aN=hy-bN
ef= *_i32(a,uint32(l1)+284)
if uint32(aN)<uint32(ef){goto a9
}
eg= *_i32(a,uint32(l1)+296)
if 536870911<uint32(eg){goto ba
}
if uint32(aN-ef)<uint32(eg*(bO+ee)){goto bb
}
eh= *_i32(a,uint32(l1)+300)
if eh==0{goto H
}
hz= *_i32(a,uint32(l1)+304)
t=hz+248
ei=eh
bc:ej=t-136
hA= *_i32(a,uint32(ej))
if 1001<=uint32(hA){goto bd
}
be:ek=t-132
hB= *_i32(a,uint32(ek))
if 1001<=uint32(hB){goto bf
}
bg:bP= *_i32(a,uint32(t))
el=0
bQ= *_i32(a,uint32(t-8))
if base.B2i32(bP==el)&base.B2i32(bQ!=el)!=0{goto bh
}
if 4<uint32(bP){goto bi
}
if 1073741823<uint32(bQ){goto bj
}
em= *_i32(a,uint32(t-4))
if uint32(aN)<uint32(em){goto bk
}
if uint32(bP*bQ)<=uint32(aN-em){goto bl
}
c=3
goto b
aD:bw=B-17
goto aE
aF:gV= *_i32(a,uint32(b)+104)
V=k
W=gV
bm:gW=int32(*_u8(a,uint32(V)))
if gW!=37{aI=W
goto v
}
dC=8518201
dD=int32(*_u8(a,uint32(V)))
if dD==0{goto bn
}
bx=V+1
C=dC
by=16
X=dD
bo:dE=int32(*_u8(a,uint32(C)))
if X!=dE{aG=C
aH=X
goto w
}
if dE==0{aG=C
aH=X
goto w
}
if by==0{aG=C
aH=X
goto w
}
bz=1
dF=C+bz
dG=int32(*_u8(a,uint32(bx)))
if dG!=0{bx=bx+bz
C=dF
by=by-bz
X=dG
goto bo
}
aG=dF
aH=0
w:dH=aG
dI=aH
bp:gX=int32(*_u8(a,uint32(dH)))
if dI-gX!=0{aI=W
goto v
}
gY= *_i32(a,uint32(l1)+300)
if gY==0{aI=W
goto v
}
dJ=W+1
*_i32(a,uint32(b)+104)=dJ
aI=dJ
v:dK=V+1
if dK!=bw{V=dK
W=aI
goto bm
}
goto aG
bn:dH=dC
dI=0
goto bp
r:goto a2
bq:k=o
goto g
B:dV=p+40
dW= *_i32(a,uint32(dV))
if dW!=0{dL=dW
p=dV
goto aH
}
goto bq
aJ:bE=1
dP=dM-bE
if dP!=0{bC=bC+bE
bD=bD+bE
dM=dP
goto aI
}
bF=bB
goto C
aK:g4= *_i32(a,uint32(p+16))
m.T0[g4].(func(*base.Module,int32,int32))(m,l1,b+8)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
g6= *_i32(a,uint32(b)+20)
Z=g6
goto D
aN:Y=l1+196
goto h
aL:Y=l1+312
goto h
aM:Y=l1+164
goto h
aO:dS=160
*_i32(a,uint32(b)+20)=dS
c=dS
goto b
aP:dT=0
ha= *_i32(a,uint32(b)+76)
hb=m.T0[ha].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+8,p,b+112,dT,dT)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
Z=hb
goto D
a3:c=3
goto b
a4:hk= *_i32(a,uint32(E)+4)
hl= *_i32(a,uint32(b)+92)
bH=hk-hl
if uint32(bH)<uint32(bG){goto br
}
dY=bG
bs:F=Fn30775(m,aZ,dY,b+4)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
*_i32(a,uint32(l1)+324)=F
hn= *_i32(a,uint32(b)+4)
if hn!=0{g=b
goto f
}
dZ= *_i32(a,uint32(b)+96)
ho= *_i32(a,uint32(b)+92)
hp=m.G0
s=hp-256
m.G0=s
aa= *_i32(a,uint32(l1)+104)
d0=Fn30803(m,aa,ho)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if d0!=0{ac=F
H=d0
goto i
}
if dZ!=0{goto bt
}
ec=F
bu:ac=ec
H=0
i: *_i32(a,uint32(b+112))=ac-F
m.G0=s+256
*_i32(a,uint32(b)+4)=H
if H!=0{g=b
goto f
}
ad= *_i32(a,uint32(l1)+328)
hu= *_i32(a,uint32(l1)+324)
hv= *_i32(a,uint32(b)+112)
ed=0
*_i32(a,uint32(ad)+32)=ed
*_i32(a,uint32(ad)+8)=ed
*_i32(a,uint32(ad)+4)=hv
*_i32(a,uint32(ad))=hu
*_i64(a,uint32(ad)+20)=0
bN=0
goto a5
br: *_i32(a,uint32(b)+96)=bH
dY=bH
goto bs
bt:q=F
d1=s
d2=s
bI=1
bv:bJ=d1
bK=d2
bw:if uint32(bK)<=uint32(bJ){goto bx
}
aK=bJ
bM=bK
by:G=int32(*_u8(a,uint32(aK)))
d8=G-48
if uint32(d8)<=9{ab=d8
aL=1
goto j
}
if uint32((G-97)&255)<=5{goto bz
}
if uint32((G-65)&255)<=5{goto bA
}
switch G{case 0,9,10,12,13,32:goto bB
default:ac=q
H=160
goto i
case 62:goto bC
}
bD:ec=aM
goto bu
j:if bI&255!=0{goto bE
}
ht=int32(*_u8(a,uint32(q)))
ea=ht+ab
aM=q+1
bF: *_u8(a,uint32(q))=uint8(ea)
eb=1
if aL&base.B2i32(uint32(aM)<uint32(F+dZ))!=0{q=aM
d1=aK+eb
d2=bM
bI=bI^eb
goto bv
}
goto bD
bC:d9=0
ab=d9
aL=d9
goto j
bx:bL= *_i32(a,uint32(aa)+8)
d3= *_i32(a,uint32(aa)+4)
if bL==d3{goto bG
}
d4=256
d5=d3-bL
if uint32(d4)<=uint32(d5){goto bH
}
d6=d5
bI:d7=Fn30801(m,aa,s,d6)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
if d7!=0{ac=q
H=d7
goto i
}
hs= *_i32(a,uint32(aa)+8)
aK=s
bM=s+hs-bL
goto by
bG:ac=q
H=160
goto i
bH:d6=d4
goto bI
bz:ab=G-87
aL=1
goto j
bA:ab=G-55
aL=1
goto j
bB:bJ=aK+1
bK=bM
goto bw
bE:ea=ab<<4
aM=q
goto bF
a6:c=3
goto b
a7:c=3
goto b
a8:c=3
goto b
a9:c=3
goto b
ba:c=3
goto b
bb:c=3
goto b
H:I=0
hC=m.G0
f=hC-16
m.G0=f
bR= *_i32(a,uint32(l1)+136)
u= *_i32(a,uint32(l1)+328)
r= *_i32(a,uint32(l1)+100)
hD= *_i32(a,uint32(l1)+300)
eo=Fn30732(m,r,8,I,hD,I,f+12)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
*_i32(a,uint32(l1)+316)=eo
hF= *_i32(a,uint32(f)+12)
if hF!=0{aj=I
goto k
}
ep= *_i32(a,uint32(l1)+300)
if ep==0{aj=I
goto k
}
eq=ep
ae=I
j=eo
J=I
bS=am
bT=am
bJ:hG= *_i32(a,uint32(l1)+304)
af=hG+bS*252
h= *_i32(a,uint32(af)+240)
if h!=0{goto bK
}
cf=eq
cg=ae
fn=J
fo=bT
bL:fp=bS+1
if uint32(fp)<uint32(cf){eq=cf
ae=cg
j=j+8
J=fn
bS=fp
bT=fo
goto bJ
}
aj=cg
k:Fn30730(m,r,aj)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
iB= *_i32(a,uint32(f)+12)
m.G0=f+16
c=iB
goto b
bd: *_i32(a,uint32(ej))=7
goto be
bf: *_i32(a,uint32(ek))=1
goto bg
bh:c=3
goto b
bi:c=3
goto b
bj:c=3
goto b
bk:c=3
goto b
bl:en=ei-1
if en==0{goto H
}
t=t+252
ei=en
goto bc
c:ch= *_i32(a,uint32(l1)+316)
if ch==0{aj=l
goto k
}
it= *_i32(a,uint32(l1)+300)
if it!=0{goto bM
}
fw=ch
bN:Fn30730(m,r,fw)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
*_i32(a,uint32(l1)+316)=0
aj=l
goto k
bO: *_i32(a,uint32(f)+12)=aS
l=aT
goto c
l:goto bO
bK:hH= *_i32(a,uint32(af)+4)
bU=h+1
if uint32(J)<uint32(bU){goto bP
}
d=ae
es=J
bQ:hK= *_i32(a,uint32(af)+244)
hL= *_i32(a,uint32(l1)+308)
et=Fn30803(m,u,hK+hL)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
*_i32(a,uint32(f)+12)=et
if et!=0{l=d
goto c
}
hN= *_i32(a,uint32(af)+248)
eu=Fn30819(m,u,hN*bU)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
*_i32(a,uint32(f)+12)=eu
if eu!=0{l=d
goto c
}
ag= *_i32(a,uint32(af)+248)
ev=ag&3
hP= *_i32(a,uint32(u)+32)
bW=0
aO=hP
bR:bX=0
if ag==bX{b1=bX
goto I
}
if 4<=uint32(ag){goto bS
}
eA=aO
eB=bX
bT:b0=eA
eC=eB
eD=ev
bU:hQ=int32(*_u8(a,uint32(b0)))
eE=hQ|eC<<8
eF=1
eG=eD-eF
if eG!=0{b0=b0+eF
eC=eE
eD=eG
goto bU
}
b1=eE
I: *_i32(a,uint32(d+bW<<2))=b1
eH=bW+1
if uint32(eH)<=uint32(h){bW=eH
aO=aO+ag
goto bR
}
Fn30821(m,u)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
b2=d
eI=1
bV:b3=3
hS= *_i32(a,uint32(b2))
eJ=b2+4
hT= *_i32(a,uint32(eJ))
if uint32(hT)<uint32(hS){aS=b3
aT=d
goto l
}
eK=eI+1
if uint32(eK)<=uint32(h){b2=eJ
eI=eK
goto bV
}
eL= *_i32(a,uint32(d+h<<2))
eM= *_i32(a,uint32(u)+4)
hU= *_i32(a,uint32(l1)+308)
if uint32(eM-hU)<uint32(eL){aS=b3
aT=d
goto l
}
hV= *_i32(a,uint32(d))
b4=eL-hV
eN=b4+bT
if uint32(eM)<uint32(int32(uint32(eN)>>2)){aS=b3
aT=d
goto l
}
eO=0
hW=Fn30786(m,r,4,eO,bU,eO,f+12)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
*_i32(a,uint32(j)+4)=hW
hY= *_i32(a,uint32(f)+12)
if hY!=0{l=d
goto c
}
hZ=Fn30775(m,r,b4,f+12)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
h1= *_i32(a,uint32(j)+4)
*_i32(a,uint32(h1))=hZ
h2= *_i32(a,uint32(f)+12)
if h2!=0{l=d
goto c
}
h3= *_i32(a,uint32(d))
h4= *_i32(a,uint32(l1)+308)
eP=Fn30803(m,u,h3+h4)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
*_i32(a,uint32(f)+12)=eP
if eP!=0{l=d
goto c
}
h6= *_i32(a,uint32(j)+4)
h7= *_i32(a,uint32(h6))
eQ=Fn30801(m,u,h7,b4)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
*_i32(a,uint32(f)+12)=eQ
if eQ!=0{l=d
goto c
}
eR=h&3
eS= *_i32(a,uint32(d))
b5= *_i32(a,uint32(j)+4)
eT= *_i32(a,uint32(b5))
if 4<=uint32(h){goto bW
}
e6=eS
e7=eT
e8=1
bX:e9=e8<<2
fa=e6
fb=e7
cb=d+e9
cc=e9+b5
fc=eR
bY:fd= *_i32(a,uint32(cb))
fe=fb+(fd-fa)
*_i32(a,uint32(cc))=fe
ff=4
fg=fc-1
if fg!=0{fa=fd
fb=fe
cb=cb+ff
cc=cc+ff
fc=fg
goto bY
}
bZ:if hH<0{goto J
}
fh=0
if h!=1{goto b0
}
fk=fh
b1:fl=fk<<2
im= *_i32(a,uint32(j)+4)
in= *_i32(a,uint32(fl+im))
fm=fl+d
io= *_i32(a,uint32(fm)+4)
ip= *_i32(a,uint32(fm))
iq= *_i32(a,uint32(bR)+16)
m.T0[iq].(func(*base.Module,int32,int32,int32))(m,in,io-ip,4330)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
J: *_i32(a,uint32(j))=h
is= *_i32(a,uint32(l1)+300)
cf=is
cg=d
fn=es
fo=eN
goto bL
bP:bV=h&-4+4
if uint32(bV)<=uint32(J){goto b2
}
er=Fn30786(m,r,4,J,bV,ae,f+12)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
hJ= *_i32(a,uint32(f)+12)
if hJ!=0{l=er
goto c
}
d=er
es=bV
goto bQ
b2:aS=160
aT=ae
goto l
bS:ew=0
b3:bY=ew+4
if ag&-4!=bY{ew=bY
goto b3
}
ex=bY+aO
bZ= *_i32(a,uint32(ex-4))
ey=8
ez=int32(uint32((bZ^base.I32_rotr(bZ,int32(16)))&-16711936)>>(uint(ey)%32))^base.I32_rotr(bZ,ey)
if ev==0{b1=ez
goto I
}
eA=ex
eB=ez
goto bT
bW:eU=0
eV=eS
eW=eT
aP=eU
b6=eU
b4:aQ=aP+b5
b7=4
aR=aP+d
eX= *_i32(a,uint32(aR+b7))
eY=eW+(eX-eV)
*_i32(a,uint32(aQ+b7))=eY
eZ=8
e0= *_i32(a,uint32(aR+eZ))
e1=eY+(e0-eX)
*_i32(a,uint32(aQ+eZ))=e1
e2=12
e3= *_i32(a,uint32(aR+e2))
e4=e1+(e3-e0)
*_i32(a,uint32(aQ+e2))=e4
b8=16
b9= *_i32(a,uint32(aR+b8))
ca=e4+(b9-e3)
*_i32(a,uint32(aQ+b8))=ca
e5=b6+b7
if h&-4!=e5{eV=b9
eW=ca
aP=aP+b8
b6=e5
goto b4
}
if eR==0{goto bZ
}
e6=b9
e7=ca
e8=b6+5
goto bX
b0:ah=0
fi=fh
b5:h9= *_i32(a,uint32(j)+4)
ia= *_i32(a,uint32(h9+ah))
cd=ah+d
fj=cd+4
ib= *_i32(a,uint32(fj))
ic= *_i32(a,uint32(cd))
id= *_i32(a,uint32(bR)+16)
m.T0[id].(func(*base.Module,int32,int32,int32))(m,ia,ib-ic,4330)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
ig= *_i32(a,uint32(j)+4)
ih= *_i32(a,uint32(ig+ah+4))
ii= *_i32(a,uint32(cd+8))
ij= *_i32(a,uint32(fj))
ik= *_i32(a,uint32(bR)+16)
m.T0[ik].(func(*base.Module,int32,int32,int32))(m,ih,ii-ij,4330)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
ce=fi+2
if h&-2!=ce{ah=ah+8
fi=ce
goto b5
}
if h&1==0{goto J
}
fk=ce
goto b1
bM:ai=4
fq=ch
fr=0
b6:fs= *_i32(a,uint32(ai+fq))
if fs!=0{goto b7
}
fu=0
b8:Fn30730(m,r,fu)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
ci= *_i32(a,uint32(l1)+316)
*_i32(a,uint32(ci+ai))=0
fv=fr+1
iy= *_i32(a,uint32(l1)+300)
if uint32(fv)<uint32(iy){ai=ai+8
fq=ci
fr=fv
goto b6
}
fw=ci
goto bN
b7:iu= *_i32(a,uint32(fs))
Fn30730(m,r,iu)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
iw= *_i32(a,uint32(l1)+316)
ft= *_i32(a,uint32(iw+ai))
*_i32(a,uint32(ft))=0
fu=ft
goto b8
ai:iD= *_i32(a,uint32(g)+80)
Fn30820(m,iD,g+84)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
goto aj
ak:K=6
L=g
goto e
al:fy=2069
goto am
an:cl= *_i32(a,uint32(l1)+172)
if cl==0{goto d
}
fz=int32(*_u8(a,uint32(cl)))
if fz==0{goto d
}
ak=cl
fA=fz
al=ck
b9:fB=fA&255
cm=int32(*_u8(a,uint32(al)))
if fB==cm{goto ca
}
switch fB-32{case 0,13:goto cb
default:}
switch cm-32{case 0,13:goto cc
case 1,2,3,4,5,6,7,8,9,10,11,12:goto d
default:}
if cm!=0{goto d
}
*_i32(a,uint32(l1)+24)=ak
goto d
x:fD=int32(*_u8(a,uint32(aU)))
if fD!=0{ak=aU
fA=fD
al=cn
goto b9
}
goto d
ca:fC=1
aU=ak+fC
cn=al+fC
goto x
cb:aU=ak+1
cn=al
goto x
cc:aU=ak
cn=al+1
goto x
ao:iM=Fn37990(m,co,8811280)
a=m.M
if iM!=0{goto y
}
goto ap
aq:fK=1000
*_u16(a,uint32(l1)+68)=uint16(fK)
fL=fK
goto ar
as:fO=fM
goto at
}
func Fn31278(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,d2,d3,d4,b,c,bA,bB,t,bC,bD,x,y,bE,bF,R int32
var S,bG,z,A,bH,T,U,bI,B,C,bJ,bK,V,W,bL,D int32
var E,bM,X,Y,Z,aa,ab,aC,bN,bO,bP,bQ,bR,aD,bS,F int32
var G,bT,ac,ad,aE,aF,aG,bU,bV,bW,bX,aH,bY,aI,H,aJ int32
var ae,af,d5,d6,bZ,ag,d7,d8,b0,aK,ah,d9,ea,b1,ai,eb int32
var ec,b2,aj,ed,ee,b3,n,ef,b4,eg,eh,ei,ej,ek,el,em int32
var en,eo,ep,eq,er,es,aL,b5,b6,et,eu,b7,b8,aM,ev,b9 int32
var ew,ca,ex,cb,aN,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI int32
var eJ,eK,aO,eL,eM,aP,eN,eO,cc,eP,eQ,eR,eS,cd,eT,eU int32
var ce,ak,eV,aQ,eW,eX,aR,eY,eZ,cf,e0,e1,e2,e3,al,cg int32
var am,e4,e5,ch,e6,e7,e8,e9,fa,ci,fb,fc,fd,cj,fe,ff int32
var fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,j,k,fq,fr,ck,fs int32
var ft,cl,fu,cm,fv,fw,cn,fx,co,fy,aS,cp,fz,fA,aT,cq int32
var fB,cr,fC,aU,cs,fD,fE,aV,ct,fF,fG,fH,fI,fJ,fK,cu int32
var fL,fM,fN,an,ao,cv,fO,cw,aW,fP,fQ,aX,fR,aY,fS,cx int32
var fT,cy,cz,cA,cB,fU,fV,fW,fX,fY,cC,fZ,f0,f1,cD,f2 int32
var cE,aZ,a0,ap,aq,f3,f4,f5,f6,cF,f7,o,cG,cH,f8,cI int32
var a1,a2,ar,as,f9,ga,gb,gc,cJ,gd,p,cK,cL,ge,l,a3 int32
var a4,I,a5,gf,a6,g,cM,gg,cN,gh,a7,at,cO,gi,cP,gj int32
var cQ,cR,a8,u,cS,gk,cT,gl,gm,gn,gp,gq,cU,a9,J,cV int32
var gr,cW,gs,gt,cX,au,cY,cZ,ba,d,c0,gu,c1,gv,gw,gx int32
var gy,gz,gA,gB,c2,bb,K,c3,gC,c4,gD,gE,c5,v,av,gF int32
var c6,h,aw,bc,gG,w,c7,gH,c8,gI,gJ,c9,bd,be,da,gK int32
var db,gL,gM,gN,dc,gO,ax,dd,de,bf,e,df,gP,dg,gQ,gR int32
var gS,gT,gU,gV,gW,dh,bg,L,di,gX,dj,gY,gZ,dk,N,bh int32
var g0,bi,g1,dl,g2,g3,bj,g4,dm,ay,g5,dn,i,q,do,g6 int32
var dp,bk,dq,dr,g7,ds,g8,dt,g9,du,bl,O,dv,ha,dw,hb int32
var hc,dx,hd,dy,he,hf,dz,hg,dA,az,hh,dB,dC,bm,dD,hi int32
var bn,dE,aA,bo,hj,dF,dG,hk,dH,bp,hl,dI,P,bq,dJ,hm int32
var hn,dK,br,dL,dM,ho,hp,hq,dN,dO,hr,hs,dP,aB,r,ht int32
var hu,dQ,hv,Q,hw,bs,hx,bt,dR,dS,hy,s,dT,hz,hA,hB int32
var bu,dU,dV,hC,hD,hE,hF,hG,bv,hH,hI,dW,dX,hJ,hK,bw int32
var bx,hL,hM,by,bz,hN,hO,dY,dZ,hP,hQ,hR,hS,d0,hT,d1 int32
var hU,hV,hW,hX int32
_,_,_,_,_,_,_,_,_,_,_,_=ez,eC,eF,e6,e9,fc,fe,fh,fk,fn,f0,hH
f=0
d2=m.G0
d3=m.G4
if d2-d3<65536{goto ad
}
d4=m.G0
b=d4-32
m.G0=b
c= *_i32(a,uint32(l1)+580)
if 0<l3{goto ae
}
aH=f
bY=1
aI=f
af:H= *_i32(a,uint32(l1)+156)
aJ=int32(*_u16(a,uint32(l1)+152))
ae=H+aJ<<4
if aJ==0{ag=f
goto x
}
af=H
ag:d5= *_i32(a,uint32(af))
if d5!=1196185926{goto y
}
d6= *_i32(a,uint32(af+12))
if d6==0{goto y
}
ag=1
x: *_u8(a,uint32(l1)+304)=uint8(ag)
d7= *_i32(a,uint32(l1)+128)
d8= *_i32(a,uint32(d7)+52)
b0=0
aK=ag|base.B2i32(d8!=b0)
if aJ==b0{n=aK
goto h
}
if aK!=0{n=aK
goto h
}
ah=H
ah:d9= *_i32(a,uint32(ah))
if d9!=1735162214{goto z
}
ea= *_i32(a,uint32(ah+12))
if ea==0{goto z
}
n=1
h:ef= *_i32(a,uint32(l1)+556)
b4=m.T0[ef].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,1128418371,l0,0)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
eh= *_i32(a,uint32(l1)+556)
ei=m.T0[eh].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,1128416340,l0,0)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek= *_i32(a,uint32(l1)+556)
el=m.T0[ek].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,1161972803,l0,0)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
en= *_i32(a,uint32(l1)+556)
eo=m.T0[en].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,1651273571,l0,0)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq= *_i32(a,uint32(l1)+556)
er=m.T0[eq].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,1935829368,l0,0)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
aL=bY&base.B2i32(er==0)
b5=1
if n!=0{aM=b5
goto A
}
b6= *_i32(a,uint32(c)+72)
if b6==0{aM=b5
goto A
}
et=m.T0[b6].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
b7=0
b8=base.B2i32(et!=b7)
if(b8|aL)&1==b7{ca=0
goto ai
}
aM=b8
A:ev= *_i32(a,uint32(c)+24)
b9=m.T0[ev].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
*_i32(a,uint32(b)+28)=b9
if b9!=0{goto b
}
ca=aM
ai:ex=int32(*_u16(a,uint32(l1)+178))
if uint32((ex-16385)&65535)<=49166{goto aj
}
cb=0
aN=base.B2i32(b4!=cb)&base.B2i32(ei!=cb)&n
ey= *_i32(a,uint32(c)+36)
ez=m.T0[ey].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
eB= *_i32(a,uint32(c)+32)
eC=m.T0[eB].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE= *_i32(a,uint32(c)+48)
eF=m.T0[eE].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
eH= *_i32(a,uint32(c)+44)
eI=m.T0[eH].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if ca==0{goto ak
}
eK= *_i32(a,uint32(c)+28)
aO=m.T0[eK].(func(*base.Module,int32,int32,int32)int32)(m,l1,l0,0)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
*_i32(a,uint32(b)+28)=aO
if aO==0{goto al
}
if aO&255!=142{goto b
}
eR= *_i32(a,uint32(l1)+148)
if eR==1953658213{ak=0
goto B
}
*_i32(a,uint32(b)+28)=143
eS= *_i32(a,uint32(l1)+128)
cd= *_i32(a,uint32(eS)+52)
if cd==0{goto b
}
eT= *_i32(a,uint32(cd))
eU= *_i32(a,uint32(eT)+8)
if eU==0{goto b
}
am:ce=0
*_i32(a,uint32(l1)+260)=ce
*_u16(a,uint32(l1)+250)=uint16(ce)
ak=aN
B:eV= *_i32(a,uint32(c)+28)
aQ=m.T0[eV].(func(*base.Module,int32,int32,int32)int32)(m,l1,l0,1)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
*_i32(a,uint32(b)+28)=aQ
if aQ!=0{cf=aQ
goto C
}
eX= *_i32(a,uint32(c)+100)
aR=m.T0[eX].(func(*base.Module,int32,int32,int32)int32)(m,l1,l0,1)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
*_i32(a,uint32(b)+28)=aR
if aR!=0{cf=aR
goto C
}
eZ=1
*_u8(a,uint32(l1)+305)=uint8(eZ)
an:e0= *_i32(a,uint32(c)+40)
e1=m.T0[e0].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if e1==0{al=ak
goto D
}
e3=65535
*_u16(a,uint32(l1)+388)=uint16(e3)
al=ak
D:cg= *_i32(a,uint32(c)+104)
if cg==0{goto E
}
am=0
if(base.B2i32(eo==am)|(base.B2i32(b4==am)|base.B2i32(el==am))|aL)&1==am{goto E
}
e4=m.T0[cg].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
*_i32(a,uint32(b)+28)=e4
E:ch= *_i32(a,uint32(c)+120)
if ch!=0{goto ao
}
ap:ci= *_i32(a,uint32(l1)+604)
if ci!=0{goto aq
}
ar:cj= *_i32(a,uint32(c)+180)
if cj!=0{goto as
}
at:fg= *_i32(a,uint32(c)+68)
fh=m.T0[fg].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
fj= *_i32(a,uint32(c)+64)
fk=m.T0[fj].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
fm= *_i32(a,uint32(c)+56)
fn=m.T0[fm].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
*_i64(a,uint32(l1)+20)=0
fp= *_i32(a,uint32(l1)+300)
*_i32(a,uint32(l1)+16)=fp
j=l1+24
k=l1+20
fq=int32(*_u16(a,uint32(l1)+388))
if fq==65535{goto F
}
fr=int32(*_u8(a,uint32(l1)+453))
if fr&1==0{goto F
}
if aH&255==0{goto au
}
av:cl=Fn31279(m,l1,1,k)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
*_i32(a,uint32(b)+28)=cl
if cl!=0{goto b
}
aw:if aI&255==0{goto ax
}
ay:fw= *_i32(a,uint32(j))
if fw!=0{goto j
}
cn=Fn31279(m,l1,2,j)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
*_i32(a,uint32(b)+28)=cn
if cn==0{goto j
}
b:hX= *_i32(a,uint32(b)+28)
m.G0=b+32
return hX
ad:base.Wasm_trap_unreachable()
for{}
ae:bA=l3&3
bB=0
if 4<=uint32(l3){goto az
}
bN=f
bO=bB
bP=f
bQ=f
aA:bR=bN
aD=l4+bO<<3
bS=bA
F=bP
G=bQ
aB:bT= *_i32(a,uint32(aD))
switch bT-1768386662{case 0:aE=1
aF=F
aG=G
goto aC
case 1,2,3,4,5,6,7,8,9,10,11,12:ac=F
ad=G
goto m
case 13:goto aD
default:}
if bT!=1769169528{ac=F
ad=G
goto m
}
ac=F
ad=1
m:aE=bR
aF=ac
aG=ad
aC:bU=bS-1
if bU!=0{bR=aE
aD=aD+8
bS=bU
F=aF
G=aG
goto aB
}
bV=aE
bW=aF
bX=aG
aE:aH=bV
bY=base.B2i32(bX&255==0)
aI=bW
goto af
az:t=l4
bC=f
bD=bB
x=f
y=f
aF:bE=1
bF= *_i32(a,uint32(t))
switch bF-1768386662{case 0:bG=bE
z=x
A=y
goto aG
case 1,2,3,4,5,6,7,8,9,10,11,12:R=x
S=y
goto n
case 13:goto aH
default:}
if bF!=1769169528{R=x
S=y
goto n
}
R=x
S=1
n:bG=bC
z=R
A=S
aG:bH= *_i32(a,uint32(t+8))
switch bH-1768386662{case 0:bI=bE
B=z
C=A
goto aI
case 1,2,3,4,5,6,7,8,9,10,11,12:T=z
U=A
goto o
case 13:goto aJ
default:}
if bH!=1769169528{T=z
U=A
goto o
}
T=z
U=1
o:bI=bG
B=T
C=U
aI:bJ=1
bK= *_i32(a,uint32(t+16))
switch bK-1768386662{case 0:bL=bJ
D=B
E=C
goto aK
case 1,2,3,4,5,6,7,8,9,10,11,12:V=B
W=C
goto p
case 13:goto aL
default:}
if bK!=1769169528{V=B
W=C
goto p
}
V=B
W=1
p:bL=bI
D=V
E=W
aK:bM= *_i32(a,uint32(t+24))
switch bM-1768386662{case 0:Z=bJ
aa=D
ab=E
goto aM
case 1,2,3,4,5,6,7,8,9,10,11,12:X=D
Y=E
goto q
case 13:goto aN
default:}
if bM!=1769169528{X=D
Y=E
goto q
}
X=D
Y=1
q:Z=bL
aa=X
ab=Y
aM:aC=bD+4
if l3&2147483644!=aC{t=t+32
bC=Z
bD=aC
x=aa
y=ab
goto aF
}
if bA==0{bV=Z
bW=aa
bX=ab
goto aE
}
bN=Z
bO=aC
bP=aa
bQ=ab
goto aA
aH:R=1
S=y
goto n
aJ:T=1
U=A
goto o
aL:V=1
W=C
goto p
aN:X=1
Y=E
goto q
aD:ac=1
ad=G
goto m
aO:ag=f
goto x
y:bZ=af+16
if uint32(bZ)<uint32(ae){af=bZ
goto ag
}
goto aO
aP:ai=H
aQ:eb= *_i32(a,uint32(ai))
if eb!=1128678944{goto G
}
ec= *_i32(a,uint32(ai+12))
if ec==0{goto G
}
n=1
goto h
z:b1=ah+16
if uint32(b1)<uint32(ae){ah=b1
goto ah
}
goto aP
aR:aj=H
aS:ed= *_i32(a,uint32(aj))
if ed!=1128678962{goto H
}
ee= *_i32(a,uint32(aj+12))
if ee==0{goto H
}
n=1
goto h
G:b2=ai+16
if uint32(b2)<uint32(ae){ai=b2
goto aQ
}
goto aR
aT:n=0
goto h
H:b3=aj+16
if uint32(b3)<uint32(ae){aj=b3
goto aS
}
goto aT
a:return 0
aj: *_i32(a,uint32(b)+28)=8
goto b
ak:al=aN
goto D
aU:if aP!=0{goto b
}
ak=aN
goto B
al:eM= *_i32(a,uint32(c)+100)
aP=m.T0[eM].(func(*base.Module,int32,int32,int32)int32)(m,l1,l0,0)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
*_i32(a,uint32(b)+28)=aP
if aP&255!=142{goto aU
}
*_i32(a,uint32(b)+28)=147
eO= *_i32(a,uint32(l1)+128)
cc= *_i32(a,uint32(eO)+52)
if cc==0{goto b
}
eP= *_i32(a,uint32(cc))
eQ= *_i32(a,uint32(eP)+8)
if eQ!=0{goto am
}
goto b
C:if cf&255!=142{goto b
}
goto an
ao:e6=m.T0[ch].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8= *_i32(a,uint32(c)+124)
e9=m.T0[e8].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
goto ap
aq:fb= *_i32(a,uint32(ci)+4)
fc=m.T0[fb].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
goto ar
as:fe=m.T0[cj].(func(*base.Module,int32,int32)int32)(m,l1,l0)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
goto at
j:fG= *_i32(a,uint32(l1)+100)
fH= *_i32(a,uint32(l1)+24)
fI=Fn30840(m,fG,fH,b+28)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
*_i32(a,uint32(l1)+804)=fI
fK= *_i32(a,uint32(b)+28)
if fK!=0{goto b
}
cu= *_i32(a,uint32(l1)+8)
fL= *_i32(a,uint32(l1)+852)
if fL&-2==2{goto I
}
fM= *_i32(a,uint32(l1)+928)
if fM!=0{goto I
}
fN= *_i32(a,uint32(l1)+932)
if fN==0{an=cu
goto aV
}
I:an=cu|16384
aV:if al==0{ao=an
goto J
}
if aL!=0{goto aW
}
ao=an|1
J:cv=ao|24
if eI==0{goto aX
}
aW=cv
aY:fP= *_i32(a,uint32(l1)+788)
fQ= *_i32(a,uint32(l1)+504)
if fQ!=0{goto aZ
}
aX=aW
a0:fR=int32(*_u8(a,uint32(l1)+305))
if fR!=0{goto a1
}
aY=aX
a2:fS= *_i32(a,uint32(l1)+876)
if fS!=0{goto a3
}
cx=aY
a4: *_i32(a,uint32(l1)+8)=fP<<8&256|cx
if al==0{goto K
}
fT=int32(*_u16(a,uint32(l1)+388))
if fT==65535{goto K
}
cy=int32(*_u16(a,uint32(l1)+452))
cB=int32(uint32(cy)>>4)&2|base.B2i32(cy&513!=0)
a5:fU= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=cB|fU
fV= *_i32(a,uint32(l1)+524)
fW= *_i32(a,uint32(l1)+528)
fX=Fn31330(m,l1,fV,fW,0)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if fX!=0{goto L
}
cC= *_i32(a,uint32(l1)+532)
if cC==0{goto L
}
fZ= *_i32(a,uint32(l1)+536)
f0=Fn31330(m,l1,cC,fZ,1)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
L:cD= *_i32(a,uint32(l1)+36)
if 0<cD{goto a6
}
a7:cH= *_i32(a,uint32(l1)+544)
if cH!=0{goto a8
}
a9:cL=0
ge=m.G0
l=ge-16
m.G0=l
a3= *_i32(a,uint32(l1)+544)
if a3==cL{goto c
}
a4= *_i32(a,uint32(l1)+36)
if a4<=0{goto M
}
I= *_i32(a,uint32(l1)+540)
if I==0{goto M
}
a5=I+a3<<2-4
gf= *_i32(a,uint32(l1)+40)
a6=cL
ba:g= *_i32(a,uint32(gf+a6<<2))
cM= *_i32(a,uint32(g)+24)
if cM!=0{goto bb
}
gg= *_i32(a,uint32(g)+12)
cN=gg
bc:gh= *_i32(a,uint32(cN)+40)
if gh&-2==14{goto bd
}
cR= *_i32(a,uint32(g)+4)
if cR!=1970170211{goto be
}
au= *_i32(a,uint32(l1)+540)
if au==0{goto N
}
cY= *_i32(a,uint32(l1)+544)
if cY==0{goto N
}
cZ=au+cY<<2-4
ba=cZ
bf:d= *_i32(a,uint32(ba))
if d==0{goto d
}
c0= *_i32(a,uint32(d)+24)
if c0!=0{goto bg
}
gu= *_i32(a,uint32(d)+12)
c1=gu
bh:gv= *_i32(a,uint32(c1)+40)
if gv&-2==14{goto d
}
gw= *_i32(a,uint32(d)+4)
if gw!=1970170211{goto d
}
gx=int32(*_u16(a,uint32(d)+8))
switch gx{case 0:goto bi
default:case 3:goto bj
}
d:c2=ba-4
if uint32(au)<=uint32(c2){ba=c2
goto bf
}
bb=cZ
bk:K= *_i32(a,uint32(bb))
if K==0{goto O
}
c3= *_i32(a,uint32(K)+24)
if c3!=0{goto bl
}
gC= *_i32(a,uint32(K)+12)
c4=gC
bm:gD= *_i32(a,uint32(c4)+40)
if gD&-2==14{goto O
}
gE= *_i32(a,uint32(K)+4)
if gE==1970170211{v=K
goto k
}
O:c5=bb-4
if uint32(au)<=uint32(c5){bb=c5
goto bk
}
N:v=0
k:if v==0{goto r
}
av=v
s: *_i32(a,uint32(g)+28)=av
gF= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+24)=gF
*_i32(a,uint32(g)+12)=25740440
r:c6=a6+1
if c6!=a4{a6=c6
goto ba
}
M:h=a4
aw=a3
bc=0
bn:gG= *_i32(a,uint32(l1)+540)
w= *_i32(a,uint32(gG+bc<<2))
if w==0{i=h
q=aw
goto t
}
c7= *_i32(a,uint32(w)+24)
if c7!=0{goto bo
}
gH= *_i32(a,uint32(w)+12)
c8=gH
bp:gI= *_i32(a,uint32(c8)+40)
if gI&-2==14{i=h
q=aw
goto t
}
if 0<h{goto bq
}
br:gO= *_i32(a,uint32(w)+4)
if gO==1970170211{goto bs
}
bh=w
bt:g0= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l)+8)=0
bi=h+1
g1= *_i32(a,uint32(l1)+40)
dl=Fn30786(m,g0,4,h,bi,g1,l+8)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
*_i32(a,uint32(l1)+40)=dl
g3= *_i32(a,uint32(l)+8)
if g3!=0{goto c
}
*_i32(a,uint32(l1)+36)=bi
*_i32(a,uint32(dl+h<<2))=bh
bj= *_i32(a,uint32(l1)+544)
if bj==0{goto P
}
g4= *_i32(a,uint32(l1)+540)
dm=bj
ay=g4
bu:g5= *_i32(a,uint32(ay))
if bh!=g5{goto bv
}
*_i32(a,uint32(ay))=0
P:i=bi
q=bj
t:do=bc+1
if uint32(do)<uint32(q){h=i
aw=q
bc=do
goto bn
}
if 0<i{goto bw
}
bx:if q==0{goto c
}
g9= *_i32(a,uint32(l1)+540)
du=q
bl=g9
by:O= *_i32(a,uint32(bl))
if O==0{goto Q
}
dv= *_i32(a,uint32(O)+24)
if dv!=0{goto bz
}
ha= *_i32(a,uint32(O)+12)
dw=ha
bA:hb= *_i32(a,uint32(dw)+40)
if hb&-2!=14{goto Q
}
hc= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l)+12)=0
dx=i+1
hd= *_i32(a,uint32(l1)+40)
dy=Fn30786(m,hc,4,i,dx,hd,l+12)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
*_i32(a,uint32(l1)+40)=dy
hf= *_i32(a,uint32(l)+12)
if hf!=0{goto c
}
*_i32(a,uint32(l1)+36)=dx
*_i32(a,uint32(dy+i<<2))=O
dz= *_i32(a,uint32(l1)+544)
if dz==0{goto c
}
hg= *_i32(a,uint32(l1)+540)
dA=dz
az=hg
bB:hh= *_i32(a,uint32(az))
if O!=hh{goto bC
}
*_i32(a,uint32(az))=0
c:m.G0=l+16
bm= *_i32(a,uint32(l1)+36)
if bm<=0{goto bD
}
dD=1
hi= *_i32(a,uint32(l1)+40)
bn=0
dE=dD
bE:aA=bn
bo=hi+bn<<2
bF:hj= *_i32(a,uint32(bo))
dF= *_i32(a,uint32(hj)+4)
if dF==1937337698{goto R
}
if dF==1970170211{goto R
}
dG=aA+1
if bm!=dG{aA=dG
bo=bo+4
goto bF
}
if dE&1==0{goto u
}
bD:hk=int32(*_u8(a,uint32(l1)+9))
if hk&2==0{goto u
}
*_i32(a,uint32(b))=l1
*_i64(a,uint32(b)+4)=281489831782755
dH=0
bp=Fn30787(m,25740388,dH,b,dH)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
*_i32(a,uint32(b)+28)=bp
if bp==0{goto S
}
dI=bp&255
if dI==163{goto S
}
if dI!=7{goto b
}
S: *_i32(a,uint32(b)+28)=0
u:P= *_i32(a,uint32(l1)+856)
if P==0{goto T
}
bq= *_i32(a,uint32(l1)+100)
dJ=int32(*_u16(a,uint32(l1)+178))
if dJ==0{goto U
}
hm=int32(*_u16(a,uint32(l1)+388))
if hm==65535{goto U
}
hn=int32(*_u16(a,uint32(l1)+390))
br=dJ
dL=hn
bG:dM=0
ho=Fn30732(m,bq,16,dM,P,dM,b+28)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
*_i32(a,uint32(l1)+32)=ho
hq= *_i32(a,uint32(b)+28)
if hq!=0{goto b
}
dN=0
dO=Fn30786(m,bq,4,dN,P,dN,b+28)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
hs= *_i32(a,uint32(b)+28)
if hs!=0{goto b
}
dP=0
aB=dP
r=dP
bH:ht= *_i32(a,uint32(l1)+32)
hu= *_i32(a,uint32(c)+116)
dQ=m.T0[hu].(func(*base.Module,int32,int32,int32)int32)(m,l1,aB,b)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
*_i32(a,uint32(b)+28)=dQ
if dQ!=0{s=r
goto v
}
Q=ht+r<<4
hw= *_i32(a,uint32(b)+20)
bs=6
hx=int32(uint32(hw)>>(uint(bs)%32))
*_u16(a,uint32(Q))=uint16(hx)
bt=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(Q)+8)=bt<<(uint(bs)%32)
dR=int32(*_u16(a,uint32(b)+2))
dS=dR<<(uint(bs)%32)
*_i32(a,uint32(Q)+12)=dS
*_i32(a,uint32(Q)+4)=dS
hy=base.I32_div_s(base.I32_extend16_s(dL)*bt+int32(uint32(br)>>1),br)
*_u16(a,uint32(Q)+2)=uint16(hy)
if bt==0{s=r
goto v
}
if dR==0{s=r
goto v
}
*_i32(a,uint32(dO+r<<2))=aB
s=r+1
v:dT=aB+1
if P!=dT{aB=dT
r=s
goto bH
}
hz=Fn30786(m,bq,4,P,s,dO,b+28)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
if s==0{goto T
}
*_i32(a,uint32(l1)+860)=hz
*_i32(a,uint32(l1)+28)=s
hB= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=hB|2
T:bu= *_i32(a,uint32(l1)+8)
if bu&3==0{goto bI
}
dV=bu
bJ:if dV&131073==0{goto b
}
hC=int32(*_i16(a,uint32(l1)+196))
*_i32(a,uint32(l1)+52)=hC
hD=int32(*_i16(a,uint32(l1)+198))
*_i32(a,uint32(l1)+56)=hD
hE=int32(*_i16(a,uint32(l1)+200))
*_i32(a,uint32(l1)+60)=hE
hF=int32(*_i16(a,uint32(l1)+202))
*_i32(a,uint32(l1)+64)=hF
hG=int32(*_u16(a,uint32(l1)+178))
*_u16(a,uint32(l1)+68)=uint16(hG)
bv=int32(*_u16(a,uint32(l1)+388))
hH=base.B2i32(bv==65535)
if bv==65535{goto V
}
hI=int32(*_u8(a,uint32(l1)+452))
if hI&128==0{goto V
}
dW=int32(*_u16(a,uint32(l1)+458))
*_u16(a,uint32(l1)+70)=uint16(dW)
dX=int32(*_u16(a,uint32(l1)+460))
*_u16(a,uint32(l1)+72)=uint16(dX)
hJ=int32(*_u16(a,uint32(l1)+462))
hK=hJ+(dW-dX)
*_u16(a,uint32(l1)+74)=uint16(hK)
i:hR=int32(*_u16(a,uint32(l1)+226))
*_u16(a,uint32(l1)+76)=uint16(hR)
hS=int32(*_u8(a,uint32(l1)+305))
if hS!=0{goto bK
}
d0=74
bL:hT=int32(*_u16(a,uint32(l1+d0)))
*_u16(a,uint32(l1)+78)=uint16(hT)
d1=int32(*_i16(a,uint32(l1)+502))
*_u16(a,uint32(l1)+82)=uint16(d1)
hU=int32(*_u16(a,uint32(l1)+500))
hV=base.I32_div_s(d1,int32(-2))
hW=hU+hV
*_u16(a,uint32(l1)+80)=uint16(hW)
goto b
F:co=Fn31279(m,l1,21,k)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
*_i32(a,uint32(b)+28)=co
if co!=0{goto b
}
aS= *_i32(a,uint32(k))
if aS!=0{aT=aS
goto W
}
if aH&255!=0{aT=aS
goto W
}
cp=Fn31279(m,l1,16,k)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
*_i32(a,uint32(b)+28)=cp
if cp!=0{goto b
}
fA= *_i32(a,uint32(k))
aT=fA
W:if aT==0{goto bM
}
bN:cr=Fn31279(m,l1,22,j)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
*_i32(a,uint32(b)+28)=cr
if cr!=0{goto b
}
aU= *_i32(a,uint32(j))
if aU!=0{aV=aU
goto X
}
if aI&255!=0{aV=aU
goto X
}
cs=Fn31279(m,l1,17,j)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
*_i32(a,uint32(b)+28)=cs
if cs!=0{goto b
}
fE= *_i32(a,uint32(j))
aV=fE
X:if aV!=0{goto j
}
ct=Fn31279(m,l1,2,j)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
*_i32(a,uint32(b)+28)=ct
if ct!=0{goto b
}
goto j
au:ck=Fn31279(m,l1,16,k)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
*_i32(a,uint32(b)+28)=ck
if ck!=0{goto b
}
ft= *_i32(a,uint32(k))
if ft!=0{goto aw
}
goto av
ax:cm=Fn31279(m,l1,17,j)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
*_i32(a,uint32(b)+28)=cm
if cm!=0{goto b
}
goto ay
bM:cq=Fn31279(m,l1,1,k)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
*_i32(a,uint32(b)+28)=cq
if cq!=0{goto b
}
goto bN
aW:ao=an|131072
goto J
aX:fO= *_i32(a,uint32(l1)+492)
if fO==196608{goto bO
}
cw=ao|536
bP:aW=cw
goto aY
bO:cw=cv
goto bP
aZ:aX=aW|4
goto a0
a1:aY=aX|32
goto a2
a3:cx=aY|64
goto a4
K:cz=int32(*_u16(a,uint32(l1)+204))
cA=1
cB=(cz<<(uint(cA)%32)|int32(uint32(cz&2)>>(uint(cA)%32)))&3
goto a5
a6:f2= *_i32(a,uint32(l1)+40)
cE=cD
aZ=f2
bQ:a0= *_i32(a,uint32(aZ))
ap=int32(*_u16(a,uint32(a0)+10))
aq=0
f3=int32(*_u16(a,uint32(a0)+8))
switch f3{case 0:goto bR
case 1:goto bS
case 2:cF=25740944
goto Y
case 3:goto bT
default:o=aq
}
e: *_i32(a,uint32(a0)+4)=o
cG=cE-1
if cG!=0{cE=cG
aZ=aZ+4
goto bQ
}
goto a7
Y:f7= *_i32(a,uint32(cF)+8)
o=f7
goto e
bT:if 10<uint32(ap){o=aq
goto e
}
if int32(base.Ui32(int32(1151))>>(uint(ap)%32))&1==0{o=aq
goto e
}
f6= *_i32(a,uint32(ap<<2)+uint32(_consts[440]))
cF=f6
goto Y
bS:if ap!=0{o=aq
goto e
}
f5= *(*int32)(unsafe.Add(a,_consts[441]))
o=f5
goto e
bR:f4= *(*int32)(unsafe.Add(a,_consts[442]))
o=f4
goto e
a8:f8= *_i32(a,uint32(l1)+540)
cI=cH
a1=f8
bU:a2= *_i32(a,uint32(a1))
ar=int32(*_u16(a,uint32(a2)+10))
as=0
f9=int32(*_u16(a,uint32(a2)+8))
switch f9{case 0:goto bV
case 1:goto bW
case 2:cJ=25740944
goto Z
case 3:goto bX
default:p=as
}
f: *_i32(a,uint32(a2)+4)=p
cK=cI-1
if cK!=0{cI=cK
a1=a1+4
goto bU
}
goto a9
Z:gd= *_i32(a,uint32(cJ)+8)
p=gd
goto f
bX:if 10<uint32(ar){p=as
goto f
}
if int32(base.Ui32(int32(1151))>>(uint(ar)%32))&1==0{p=as
goto f
}
gc= *_i32(a,uint32(ar<<2)+uint32(_consts[440]))
cJ=gc
goto Z
bW:if ar!=0{p=as
goto f
}
gb= *(*int32)(unsafe.Add(a,_consts[441]))
p=gb
goto f
bV:ga= *(*int32)(unsafe.Add(a,_consts[442]))
p=ga
goto f
bb:cN=cM
goto bc
bd:a7=a5
bY:at= *_i32(a,uint32(a7))
if at!=0{goto bZ
}
b0:cQ=a7-4
if uint32(I)<=uint32(cQ){a7=cQ
goto bY
}
goto r
bZ:cO= *_i32(a,uint32(at)+24)
if cO!=0{goto b1
}
gi= *_i32(a,uint32(at)+12)
cP=gi
b2:gj= *_i32(a,uint32(cP)+40)
if gj&-2==14{av=at
goto s
}
goto b0
b1:cP=cO
goto b2
be:a8=a5
b3:u= *_i32(a,uint32(a8))
if u==0{goto w
}
cS= *_i32(a,uint32(u)+24)
if cS!=0{goto b4
}
gk= *_i32(a,uint32(u)+12)
cT=gk
b5:gl= *_i32(a,uint32(cT)+40)
if gl&-2==14{goto w
}
gm=int32(*_u16(a,uint32(u)+8))
gn=int32(*_u16(a,uint32(g)+8))
if gm!=gn{goto w
}
gp=int32(*_u16(a,uint32(u)+10))
gq=int32(*_u16(a,uint32(g)+10))
if gp==gq{av=u
goto s
}
w:cU=a8-4
if uint32(I)<=uint32(cU){a8=cU
goto b3
}
a9=a5
b6:J= *_i32(a,uint32(a9))
if J==0{goto aa
}
cV= *_i32(a,uint32(J)+24)
if cV!=0{goto b7
}
gr= *_i32(a,uint32(J)+12)
cW=gr
b8:gs= *_i32(a,uint32(cW)+40)
if gs&-2==14{goto aa
}
gt= *_i32(a,uint32(J)+4)
if gt==cR{av=J
goto s
}
aa:cX=a9-4
if uint32(I)<=uint32(cX){a9=cX
goto b6
}
goto r
b4:cT=cS
goto b5
b7:cW=cV
goto b8
bg:c1=c0
goto bh
bi:gz=int32(*_u16(a,uint32(d)+10))
switch gz-4{case 0:v=d
goto k
default:goto d
case 2:goto b9
}
bj:gy=int32(*_u16(a,uint32(d)+10))
if gy!=10{goto d
}
v=d
goto k
b9:gA= *_i32(a,uint32(d)+12)
gB= *_i32(a,uint32(gA)+40)
if gB==13{v=d
goto k
}
goto d
bl:c4=c3
goto bm
bo:c8=c7
goto bp
bq:gJ= *_i32(a,uint32(l1)+40)
c9=h
bd=gJ
ca:be= *_i32(a,uint32(bd))
da= *_i32(a,uint32(be)+24)
if da!=0{goto cb
}
gK= *_i32(a,uint32(be)+12)
db=gK
cc:gL= *_i32(a,uint32(db)+40)
if gL&-2!=14{goto cd
}
ce:dc=c9-1
if dc!=0{c9=dc
bd=bd+4
goto ca
}
goto br
cb:db=da
goto cc
cd:gM= *_i32(a,uint32(be)+4)
gN= *_i32(a,uint32(w)+4)
if gM==gN{i=h
q=aw
goto t
}
goto ce
bs:ax= *_i32(a,uint32(l1)+540)
if ax==0{goto ab
}
dd= *_i32(a,uint32(l1)+544)
if dd==0{goto ab
}
de=ax+dd<<2-4
bf=de
cf:e= *_i32(a,uint32(bf))
if e==0{goto g
}
df= *_i32(a,uint32(e)+24)
if df!=0{goto cg
}
gP= *_i32(a,uint32(e)+12)
dg=gP
ch:gQ= *_i32(a,uint32(dg)+40)
if gQ&-2==14{goto g
}
gR= *_i32(a,uint32(e)+4)
if gR!=1970170211{goto g
}
gS=int32(*_u16(a,uint32(e)+8))
switch gS{case 0:goto ci
default:case 3:goto cj
}
g:dh=bf-4
if uint32(ax)<=uint32(dh){bf=dh
goto cf
}
bg=de
ck:L= *_i32(a,uint32(bg))
if L==0{goto ac
}
di= *_i32(a,uint32(L)+24)
if di!=0{goto cl
}
gX= *_i32(a,uint32(L)+12)
dj=gX
cm:gY= *_i32(a,uint32(dj)+40)
if gY&-2==14{goto ac
}
gZ= *_i32(a,uint32(L)+4)
if gZ==1970170211{N=L
goto l
}
ac:dk=bg-4
if uint32(ax)<=uint32(dk){bg=dk
goto ck
}
ab:N=0
l:bh=N
goto bt
cg:dg=df
goto ch
ci:gU=int32(*_u16(a,uint32(e)+10))
switch gU-4{case 0:N=e
goto l
default:goto g
case 2:goto cn
}
cj:gT=int32(*_u16(a,uint32(e)+10))
if gT!=10{goto g
}
N=e
goto l
cn:gV= *_i32(a,uint32(e)+12)
gW= *_i32(a,uint32(gV)+40)
if gW==13{N=e
goto l
}
goto g
cl:dj=di
goto cm
bv:dn=dm-1
if dn!=0{dm=dn
ay=ay+4
goto bu
}
goto P
bw:g6= *_i32(a,uint32(l1)+40)
dp=i
bk=g6
co:dq= *_i32(a,uint32(bk))
dr= *_i32(a,uint32(dq)+24)
if dr!=0{goto cp
}
g7= *_i32(a,uint32(dq)+12)
ds=g7
cq:g8= *_i32(a,uint32(ds)+40)
if g8&-2==14{goto c
}
dt=dp-1
if dt!=0{dp=dt
bk=bk+4
goto co
}
goto bx
cp:ds=dr
goto cq
Q:dC=du-1
if dC!=0{du=dC
bl=bl+4
goto by
}
goto c
bz:dw=dv
goto bA
bC:dB=dA-1
if dB!=0{dA=dB
az=az+4
goto bB
}
goto c
R:if aA!=bm-dD{bn=aA+1
dE=0
goto bE
}
goto u
U:dK=1
br=dK
dL=dK
goto bG
bI:dU=bu|1
*_i32(a,uint32(l1)+8)=dU
dV=dU
goto bJ
V:bw=int32(*_u16(a,uint32(l1)+220))
*_u16(a,uint32(l1)+70)=uint16(bw)
bx=int32(*_u16(a,uint32(l1)+222))
*_u16(a,uint32(l1)+72)=uint16(bx)
hL=int32(*_u16(a,uint32(l1)+224))
hM=hL+(bw-bx)
*_u16(a,uint32(l1)+74)=uint16(hM)
if bv==65535{goto i
}
if bw&65535!=0{goto i
}
if bx&65535!=0{goto i
}
by=int32(*_u16(a,uint32(l1)+458))
bz=int32(*_u16(a,uint32(l1)+460))
if by|bz==0{dY=int32(*_u16(a,uint32(l1)+464))
*_u16(a,uint32(l1)+70)=uint16(dY)
dZ=int32(*_u16(a,uint32(l1)+466))
hP=dY+dZ
*_u16(a,uint32(l1)+74)=uint16(hP)
hQ=0-dZ
*_u16(a,uint32(l1)+72)=uint16(hQ)
goto i
}
*_u16(a,uint32(l1)+72)=uint16(bz)
*_u16(a,uint32(l1)+70)=uint16(by)
hN=int32(*_u16(a,uint32(l1)+462))
hO=hN+(by-bz)
*_u16(a,uint32(l1)+74)=uint16(hO)
goto i
bK:d0=318
goto bL
}
func Fn31318(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,dl,c,b,dm,aT,dn,aU,do,aV,dp,aW,aX,aY,dq,aZ int32
var u,dr,ds,dt,du,dv,a0,a1,a2,a3,a4,dw,dx,a5,dy,dz int32
var a6,g,a7,dA,dB,ah,a8,X,P,a9,ai,aj,ba,bb,dC,bc int32
var Y,dD,bd,dE,be,dF,dG,dH,ak,bf,dI,dJ,dK,dL,dM,dN int32
var bg,Q,v,dO,dP,dQ,bh,dR,dS,dT,bi,al,dU,w,f,bj int32
var x,R,am,dV,dW,dX,bk,dY,dZ,Z,i,d0,d1,d2,bl,y int32
var z,A,bm,bn,bo,bp,bq,br,d3,d4,d5,an,bs,d6,d7,d8 int32
var B,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,bt,C,S,ao,ej int32
var ek,el,bu,em,en,aa,j,eo,ep,eq,bv,ap,aq,ar,bw,bx int32
var by,bz,bA,bB,as,at,au,bC,bD,bE,bF,bG,bH,er,es,et int32
var av,bI,eu,ev,ew,D,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG int32
var bJ,E,T,aw,eH,eI,eJ,bK,eK,eL,ab,l,eM,eN,eO,bL int32
var bM,r,bN,bO,bP,bQ,bR,bS,eP,eQ,eR,ax,bT,eS,eT,eU int32
var bU,eV,eW,eX,eY,bV,eZ,e0,U,e1,e2,e3,bW,e4,e5,bX int32
var bY,e6,bZ,F,e7,b0,G,e8,e9,fa,b1,fb,fc,fd,b2,ay int32
var fe,H,k,ff,fg,fh,az,I,J,h,aA,aB,aC,aD,aE,fi int32
var b3,fj,fk,fl,aF,b4,fm,fn,fo,fp,fq,fr,fs,ft,fu,fv int32
var fw,fx,fy,fz,fA,K,fB,fC,fD,b5,b6,b7,b8,b9,ca,fE int32
var fF,fG,aG,cb,fH,fI,fJ,cc,fK,fL,fM,fN,L,fO,fP,fQ int32
var cd,ce,cf,cg,aH,fR,fS,fT,ch,ci,s,cj,fU,fV,fW,ck int32
var cl,cm,cn,co,cp,cq,V,fX,fY,fZ,aI,cr,ac,f0,f1,f2 int32
var cs,f3,f4,f5,aJ,f6,f7,f8,ct,f9,ga,gb,gc,cu,gd,ge int32
var gf,aK,gg,gh,cv,gi,gj,gk,cw,gl,gm,cx,gn,gp,gq,gr int32
var cy,gs,gt,gu,gv,t,gw,gx,gy,cz,cA,cB,aL,gz,gA,gB int32
var cC,cD,cE,cF,cG,cH,ad,cI,gC,gD,gE,cJ,aM,aN,cK,gF int32
var gG,gH,gI,gJ,cL,gK,gL,gM,gN,n,gO,gP,gQ,cM,ae,cN int32
var cO,aO,gR,gS,gT,cP,cQ,aP,cR,cS,cT,af,cU,gU,gV,gW int32
var aQ,cV,cW,gX,gY,gZ,cX,g0,g1,g2,cY,g3,g4,g5,cZ,g6 int32
var g7,g8,g9,c0,ha,hb,hc,hd,ag,he,hf,hg,c1,c2,W,N int32
var hh,hi,hj,c3,hk,hl,hm,c4,aR,hn,O,ho,hp,e int32
var c5,c6,c7,o,p,q,c8,c9,da,db,dc,dd,de,df,dg,dh int64
var di,dj,dk,aS int64
d=0
dl=m.G0
c=dl-32
m.G0=c
b= *_i32(a,uint32(l0)+928)
if b==d{e=d
goto a
}
dm= *_i32(a,uint32(b)+20)
if dm==0{e=d
goto a
}
aT= *_i32(a,uint32(b)+80)
if aT==0{e=d
goto a
}
dn=int32(*_u8(a,uint32(l1)+4))
if dn!=0{goto p
}
g= *_i32(a,uint32(l1))
a7=0
*_i32(a,uint32(c)+24)=a7
aS=0
*_i64(a,uint32(c)+16)=aS
*_i64(a,uint32(c)+8)=aS
*_i64(a,uint32(c))=aS
if g==a7{e=d
goto a
}
dA= *_i32(a,uint32(b)+36)
if uint32(g)<uint32(dA){e=d
goto a
}
dB= *_i32(a,uint32(b)+84)
ah=aT+dB
a8=ah-2
if uint32(a8)<uint32(g){e=d
goto a
}
X=int32(*_u8(a,uint32(g)))
*_i32(a,uint32(l2))=X
P=g+1
*_i32(a,uint32(c)+28)=P
if 33<uint32(X){e=d
goto a
}
switch X-1{case 0:goto q
case 1,2:goto r
default:case 10:goto s
}
bg=c+28
Q=0
v= *_i32(a,uint32(bg))
dO= *_i32(a,uint32(b)+36)
if uint32(v)<uint32(dO){w=Q
goto d
}
dP= *_i32(a,uint32(b)+80)
dQ= *_i32(a,uint32(b)+84)
bh=dP+dQ
if uint32(bh-4)<uint32(v){w=Q
goto d
}
*_i32(a,uint32(bg))=v+3
dR=int32(*_u8(a,uint32(v)+2))
dS=int32(*_u8(a,uint32(v)+1))
dT=int32(*_u8(a,uint32(v)))
bi=dR|(dS<<8|dT<<16)
if bi==0{w=Q
goto d
}
al=g+bi
if uint32(bh)<=uint32(al){w=Q
goto d
}
dU= *_i32(a,uint32(b)+36)
if uint32(al)<uint32(dU){w=Q
goto d
}
*_i32(a,uint32(c+24))=al
w=1
d:if w==0{e=d
goto a
}
f= *_i32(a,uint32(l2))
if f!=4{goto t
}
bj=0
u:x= *_i32(a,uint32(c)+24)
R=l2+4
am=0
dV= *_i32(a,uint32(b)+36)
if uint32(x)<uint32(dV){Z=am
goto g
}
dW= *_i32(a,uint32(b)+80)
dX= *_i32(a,uint32(b)+84)
if uint32(dW+dX-3)<uint32(x){Z=am
goto g
}
bk=int32(*_u8(a,uint32(x)))
if 2<uint32(bk){Z=am
goto g
}
*_i32(a,uint32(R))=bk
dY=int32(*_u8(a,uint32(x)+2))
dZ=int32(*_u8(a,uint32(x)+1))
*_i32(a,uint32(R)+12)=x+3
*_u8(a,uint32(R)+16)=uint8(bj)
*_i32(a,uint32(R)+8)=0
*_i32(a,uint32(R)+4)=dY|dZ<<8
Z=1
g:if Z==0{e=d
goto a
}
i= *_i32(a,uint32(c)+28)
d0= *_i32(a,uint32(b)+36)
if uint32(i)<uint32(d0){e=d
goto a
}
d1= *_i32(a,uint32(b)+80)
d2= *_i32(a,uint32(b)+84)
if uint32(d1+d2-12)<uint32(i){e=d
goto a
}
bl=int32(*_u16(a,uint32(i)))
y=24
z=8
A=16711680
*_i32(a,uint32(l2)+24)=bl<<(uint(y)%32)|bl<<(uint(z)%32)&A
bm=int32(*_u16(a,uint32(i)+2))
*_i32(a,uint32(l2)+28)=bm<<(uint(y)%32)|bm<<(uint(z)%32)&A
bn=int32(*_u16(a,uint32(i)+4))
*_i32(a,uint32(l2)+32)=bn<<(uint(y)%32)|bn<<(uint(z)%32)&A
bo=int32(*_u16(a,uint32(i)+6))
*_i32(a,uint32(l2)+36)=bo<<(uint(y)%32)|bo<<(uint(z)%32)&A
bp=int32(*_u16(a,uint32(i)+8))
*_i32(a,uint32(l2)+40)=bp<<(uint(y)%32)|bp<<(uint(z)%32)&A
bq=int32(*_u16(a,uint32(i)+10))
*_i32(a,uint32(l2)+44)=bq<<(uint(y)%32)|bq<<(uint(z)%32)&A
if f!=4{goto v
}
w: *_i32(a,uint32(l2))=4
b:e=1
a:m.G0=c+32
return e
p:aU=0
*_u8(a,uint32(l2)+8)=uint8(aU)
*_i32(a,uint32(l2))=12
do= *_i32(a,uint32(l1))
*_i32(a,uint32(l2)+4)=do
*_i64(a,uint32(c)+4)=0
aV= *_i32(a,uint32(l0)+88)
dp= *_i32(a,uint32(aV)+16)
aW=32
aX=6
aY=(dp+aW)>>(uint(aX)%32)
*_i32(a,uint32(c))=aY
dq= *_i32(a,uint32(aV)+20)
aZ=(dq+aW)>>(uint(aX)%32)
*_i32(a,uint32(c)+12)=aZ
u= *_i32(a,uint32(l0)+128)
dr=int32(*_u8(a,uint32(u)+24))
if dr&1!=0{goto x
}
a0=aU
a1=aY
a2=d
a3=aZ
y: *_i32(a,uint32(l2)+28)=a3
*_i32(a,uint32(l2)+24)=a2
*_i32(a,uint32(l2)+16)=a0
*_i32(a,uint32(l2)+12)=a1
a4= *_i32(a,uint32(l0)+128)
dw=int32(*_u8(a,uint32(a4)+24))
if dw&2!=0{goto z
}
a6=0
*_i32(a,uint32(l2)+32)=a6
*_i32(a,uint32(l2)+20)=a6
goto b
x:if u==0{goto l
}
if c==0{goto l
}
c5=int64(*_i32(a,uint32(u)+12))
c6=int64(*_i32(a,uint32(c)+12))
c7=c5*c6
o=63
p=32768
q=16
c8=int64(*_i32(a,uint32(u)+8))
c9=int64(*_i32(a,uint32(c)+4))
da=c8*c9
*_i32(a,uint32(c)+12)=base.I32_wrap_i64(int64(uint64(c7+c7>>(uint(o)%64)+p)>>(uint(q)%64)))+base.I32_wrap_i64(int64(uint64(da+da>>(uint(o)%64)+p)>>(uint(q)%64)))
db=int64(*_i32(a,uint32(c)+8))
dc=c5*db
dd=int64(*_i32(a,uint32(c)))
de=c8*dd
*_i32(a,uint32(c)+8)=base.I32_wrap_i64(int64(uint64(dc+dc>>(uint(o)%64)+p)>>(uint(q)%64)))+base.I32_wrap_i64(int64(uint64(de+de>>(uint(o)%64)+p)>>(uint(q)%64)))
df=int64(*_i32(a,uint32(u)+4))
dg=c6*df
dh=int64(*_i32(a,uint32(u)))
di=c9*dh
*_i32(a,uint32(c)+4)=base.I32_wrap_i64(int64(uint64(dg+dg>>(uint(o)%64)+p)>>(uint(q)%64)))+base.I32_wrap_i64(int64(uint64(di+di>>(uint(o)%64)+p)>>(uint(q)%64)))
dj=df*db
dk=dd*dh
*_i32(a,uint32(c))=base.I32_wrap_i64(int64(uint64(dj+dj>>(uint(o)%64)+p)>>(uint(q)%64)))+base.I32_wrap_i64(int64(uint64(dk+dk>>(uint(o)%64)+p)>>(uint(q)%64)))
l:ds= *_i32(a,uint32(c)+8)
dt= *_i32(a,uint32(c)+4)
du= *_i32(a,uint32(c))
dv= *_i32(a,uint32(c)+12)
a0=dt
a1=du
a2=ds
a3=dv
goto y
z:dx= *_i32(a,uint32(a4)+16)
a5=10
*_i32(a,uint32(l2)+20)=dx<<(uint(a5)%32)
dy= *_i32(a,uint32(l0)+128)
dz= *_i32(a,uint32(dy)+20)
*_i32(a,uint32(l2)+32)=dz<<(uint(a5)%32)
goto b
s:if uint32(a8)<uint32(P){e=d
goto a
}
dM=int32(*_u8(a,uint32(g)+2))
dN=int32(*_u8(a,uint32(g)+1))
*_i32(a,uint32(l2)+4)=dM|dN<<8
goto b
r:if uint32(ah-4)<uint32(P){e=d
goto a
}
bc=int32(*_u16(a,uint32(g)+1))
Y=8
dD=bc<<(uint(Y)%32)|int32(uint32(bc)>>(uint(Y)%32))
*_u16(a,uint32(l2)+4)=uint16(dD)
bd=int32(*_u16(a,uint32(g)+3))
dE=bd<<(uint(Y)%32)|int32(uint32(bd)>>(uint(Y)%32))
*_u16(a,uint32(l2)+6)=uint16(dE)
if X==3{goto A
}
B: *_i32(a,uint32(l2))=2
goto b
q:if uint32(ah-5)<uint32(P){e=d
goto a
}
a9= *_i32(a,uint32(b)+24)
ai=int32(*_u8(a,uint32(P)))
if uint32(a9)<uint32(ai){e=d
goto a
}
aj= *_i32(a,uint32(g)+2)
ba=8
bb=int32(uint32((aj^base.I32_rotr(aj,int32(16)))&-16711936)>>(uint(ba)%32))^base.I32_rotr(aj,ba)
if uint32(a9)<uint32(bb+ai){e=d
goto a
}
*_i32(a,uint32(l2)+8)=0
*_i32(a,uint32(l2)+4)=ai
dC= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l2)+12)=dC+bb<<2+4
goto b
A:be=g+5
dF= *_i32(a,uint32(b)+36)
if uint32(be)<uint32(dF){e=d
goto a
}
dG= *_i32(a,uint32(b)+80)
dH= *_i32(a,uint32(b)+84)
if uint32(dG+dH-4)<uint32(be){e=d
goto a
}
ak= *_i32(a,uint32(g)+5)
bf=8
Fn31315(m,l0,b,int32(uint32((ak^base.I32_rotr(ak,int32(16)))&-16711936)>>(uint(bf)%32))^base.I32_rotr(ak,bf),1,c)
a=m.M
dI=m.ExcPending
if dI==0{dJ=int32(*_u16(a,uint32(l2)+6))
dK=int32(*_u16(a,uint32(c)))
dL=dJ+dK
*_u16(a,uint32(l2)+6)=uint16(dL)
goto B
}
c:return 0
C:if f!=6{goto D
}
bt=0
E:C= *_i32(a,uint32(c)+24)
S=l2+4
ao=0
ej= *_i32(a,uint32(b)+36)
if uint32(C)<uint32(ej){aa=ao
goto h
}
ek= *_i32(a,uint32(b)+80)
el= *_i32(a,uint32(b)+84)
if uint32(ek+el-3)<uint32(C){aa=ao
goto h
}
bu=int32(*_u8(a,uint32(C)))
if 2<uint32(bu){aa=ao
goto h
}
*_i32(a,uint32(S))=bu
em=int32(*_u8(a,uint32(C)+2))
en=int32(*_u8(a,uint32(C)+1))
*_i32(a,uint32(S)+12)=C+3
*_u8(a,uint32(S)+16)=uint8(bt)
*_i32(a,uint32(S)+8)=0
*_i32(a,uint32(S)+4)=em|en<<8
aa=1
h:if aa==0{e=d
goto a
}
j= *_i32(a,uint32(c)+28)
eo= *_i32(a,uint32(b)+36)
if uint32(j)<uint32(eo){e=d
goto a
}
ep= *_i32(a,uint32(b)+80)
eq= *_i32(a,uint32(b)+84)
if uint32(ep+eq-12)<uint32(j){e=d
goto a
}
bv=int32(*_u16(a,uint32(j)))
ap=24
aq=8
ar=16711680
*_i32(a,uint32(l2)+24)=bv<<(uint(ap)%32)|bv<<(uint(aq)%32)&ar
bw=int32(*_u16(a,uint32(j)+2))
*_i32(a,uint32(l2)+28)=bw<<(uint(ap)%32)|bw<<(uint(aq)%32)&ar
bx=2147483647
by=int32(*_u16(a,uint32(j)+4))
bz=by<<(uint(ap)%32)|by<<(uint(aq)%32)&ar
if uint32(bx)<=uint32(bz){goto F
}
bA=bz
G: *_i32(a,uint32(l2)+32)=bA
bB=int32(*_u16(a,uint32(j)+6))
as=24
at=8
au=16711680
*_i32(a,uint32(l2)+36)=bB<<(uint(as)%32)|bB<<(uint(at)%32)&au
bC=int32(*_u16(a,uint32(j)+8))
*_i32(a,uint32(l2)+40)=bC<<(uint(as)%32)|bC<<(uint(at)%32)&au
bD=2147483647
bE=int32(*_u16(a,uint32(j)+10))
bF=bE<<(uint(as)%32)|bE<<(uint(at)%32)&au
if uint32(bD)<=uint32(bF){goto H
}
bG=bF
I: *_i32(a,uint32(l2)+44)=bG
if f!=6{goto J
}
K: *_i32(a,uint32(l2))=6
goto b
t:if f!=5{goto C
}
bj=1
goto u
v:br=i+12
d3= *_i32(a,uint32(b)+36)
if uint32(br)<uint32(d3){e=d
goto a
}
d4= *_i32(a,uint32(b)+80)
d5= *_i32(a,uint32(b)+84)
if uint32(d4+d5-4)<uint32(br){e=d
goto a
}
an= *_i32(a,uint32(i)+12)
bs=8
Fn31315(m,l0,b,int32(uint32((an^base.I32_rotr(an,int32(16)))&-16711936)>>(uint(bs)%32))^base.I32_rotr(an,bs),6,c)
a=m.M
d6=m.ExcPending
if d6!=0{goto c
}
d7= *_i32(a,uint32(l2)+24)
d8= *_i32(a,uint32(c))
B=16
*_i32(a,uint32(l2)+24)=d7+d8<<(uint(B)%32)
d9= *_i32(a,uint32(l2)+28)
ea= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l2)+28)=d9+ea<<(uint(B)%32)
eb= *_i32(a,uint32(l2)+32)
ec= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+32)=eb+ec<<(uint(B)%32)
ed= *_i32(a,uint32(l2)+36)
ee= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2)+36)=ed+ee<<(uint(B)%32)
ef= *_i32(a,uint32(l2)+40)
eg= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l2)+40)=ef+eg<<(uint(B)%32)
eh= *_i32(a,uint32(l2)+44)
ei= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l2)+44)=eh+ei<<(uint(B)%32)
goto w
L:if f==8{bJ=0
goto m
}
switch f-9{case 0:bJ=1
goto m
case 1,24:goto M
default:case 3,4:goto N
case 5,6:goto O
}
if f&-8==16{goto P
}
switch f-24{case 0,1,2,3:goto Q
case 4,5,6,7:goto R
case 8:goto S
default:e=d
goto a
}
D:if f!=7{goto L
}
bt=1
goto E
F:bA=bx
goto G
H:bG=bD
goto I
J:bH=j+12
er= *_i32(a,uint32(b)+36)
if uint32(bH)<uint32(er){e=d
goto a
}
es= *_i32(a,uint32(b)+80)
et= *_i32(a,uint32(b)+84)
if uint32(es+et-4)<uint32(bH){e=d
goto a
}
av= *_i32(a,uint32(j)+12)
bI=8
Fn31315(m,l0,b,int32(uint32((av^base.I32_rotr(av,int32(16)))&-16711936)>>(uint(bI)%32))^base.I32_rotr(av,bI),6,c)
a=m.M
eu=m.ExcPending
if eu!=0{goto c
}
ev= *_i32(a,uint32(l2)+24)
ew= *_i32(a,uint32(c))
D=16
*_i32(a,uint32(l2)+24)=ev+ew<<(uint(D)%32)
ex= *_i32(a,uint32(l2)+28)
ey= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l2)+28)=ex+ey<<(uint(D)%32)
ez= *_i32(a,uint32(l2)+32)
eA= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+32)=ez+eA<<(uint(D)%32)
eB= *_i32(a,uint32(l2)+36)
eC= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2)+36)=eB+eC<<(uint(D)%32)
eD= *_i32(a,uint32(l2)+40)
eE= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l2)+40)=eD+eE<<(uint(D)%32)
eF= *_i32(a,uint32(l2)+44)
eG= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l2)+44)=eF+eG<<(uint(D)%32)
goto K
O:fz=0
*_u8(a,uint32(l2)+8)=uint8(fz)
fA= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l2)+4)=fA
K= *_i32(a,uint32(c)+28)
fB= *_i32(a,uint32(b)+36)
if uint32(K)<uint32(fB){e=d
goto a
}
fC= *_i32(a,uint32(b)+80)
fD= *_i32(a,uint32(b)+84)
if uint32(fC+fD-4)<uint32(K){e=d
goto a
}
b5=int32(*_u16(a,uint32(K)))
b6=24
b7=8
b8=16711680
*_i32(a,uint32(l2)+12)=b5<<(uint(b6)%32)|b5<<(uint(b7)%32)&b8
b9=int32(*_u16(a,uint32(K)+2))
*_i32(a,uint32(l2)+16)=b9<<(uint(b6)%32)|b9<<(uint(b7)%32)&b8
if f==15{goto T
}
U: *_i32(a,uint32(l2))=14
goto b
N:F=0
*_u8(a,uint32(l2)+8)=uint8(F)
e7= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l2)+4)=e7
b0=c+28
G= *_i32(a,uint32(b0))
e8= *_i32(a,uint32(b)+36)
if uint32(G)<uint32(e8){H=F
goto e
}
e9= *_i32(a,uint32(b)+80)
fa= *_i32(a,uint32(b)+84)
b1=e9+fa
if uint32(b1-4)<uint32(G){H=F
goto e
}
*_i32(a,uint32(b0))=G+3
fb=int32(*_u8(a,uint32(G)+2))
fc=int32(*_u8(a,uint32(G)+1))
fd=int32(*_u8(a,uint32(G)))
b2=fb|(fc<<8|fd<<16)
if b2==0{H=F
goto e
}
ay=g+b2
if uint32(b1)<=uint32(ay){H=F
goto e
}
fe= *_i32(a,uint32(b)+36)
if uint32(ay)<uint32(fe){H=F
goto e
}
*_i32(a,uint32(c+24))=ay
H=1
e:if H==0{e=d
goto a
}
k= *_i32(a,uint32(c)+24)
ff= *_i32(a,uint32(b)+36)
if uint32(k)<uint32(ff){e=d
goto a
}
fg= *_i32(a,uint32(b)+80)
fh= *_i32(a,uint32(b)+84)
if uint32(fg+fh-24)<uint32(k){e=d
goto a
}
az= *_i32(a,uint32(k))
I=16
J= -16711936
h=8
*_i32(a,uint32(l2)+12)=int32(uint32((az^base.I32_rotr(az,I))&J)>>(uint(h)%32))^base.I32_rotr(az,h)
aA= *_i32(a,uint32(k)+4)
*_i32(a,uint32(l2)+24)=int32(uint32((aA^base.I32_rotr(aA,I))&J)>>(uint(h)%32))^base.I32_rotr(aA,h)
aB= *_i32(a,uint32(k)+8)
*_i32(a,uint32(l2)+16)=int32(uint32((aB^base.I32_rotr(aB,I))&J)>>(uint(h)%32))^base.I32_rotr(aB,h)
aC= *_i32(a,uint32(k)+12)
*_i32(a,uint32(l2)+28)=int32(uint32((aC^base.I32_rotr(aC,I))&J)>>(uint(h)%32))^base.I32_rotr(aC,h)
aD= *_i32(a,uint32(k)+16)
*_i32(a,uint32(l2)+20)=int32(uint32((aD^base.I32_rotr(aD,I))&J)>>(uint(h)%32))^base.I32_rotr(aD,h)
aE= *_i32(a,uint32(k)+20)
*_i32(a,uint32(l2)+32)=int32(uint32((aE^base.I32_rotr(aE,I))&J)>>(uint(h)%32))^base.I32_rotr(aE,h)
fi= *_i32(a,uint32(l2))
if fi==13{goto V
}
W: *_i32(a,uint32(l2))=12
goto b
M:U= *_i32(a,uint32(c)+28)
e1= *_i32(a,uint32(b)+36)
if uint32(U)<uint32(e1){e=d
goto a
}
e2= *_i32(a,uint32(b)+80)
e3= *_i32(a,uint32(b)+84)
if f==33{goto X
}
bW= -2
Y:if uint32(e2+e3+bW)<uint32(U){e=d
goto a
}
e4=0
*_u8(a,uint32(l2)+8)=uint8(e4)
e5= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l2)+4)=e5
bX=int32(*_u8(a,uint32(U)+1))
bY=int32(*_u8(a,uint32(U)))
if f==33{goto Z
}
bZ=bY<<8|bX
aa: *_i32(a,uint32(l2))=10
*_i32(a,uint32(l2)+12)=bZ
goto b
m:E= *_i32(a,uint32(c)+24)
T=l2+4
aw=0
eH= *_i32(a,uint32(b)+36)
if uint32(E)<uint32(eH){ab=aw
goto i
}
eI= *_i32(a,uint32(b)+80)
eJ= *_i32(a,uint32(b)+84)
if uint32(eI+eJ-3)<uint32(E){ab=aw
goto i
}
bK=int32(*_u8(a,uint32(E)))
if 2<uint32(bK){ab=aw
goto i
}
*_i32(a,uint32(T))=bK
eK=int32(*_u8(a,uint32(E)+2))
eL=int32(*_u8(a,uint32(E)+1))
*_i32(a,uint32(T)+12)=E+3
*_u8(a,uint32(T)+16)=uint8(bJ)
*_i32(a,uint32(T)+8)=0
*_i32(a,uint32(T)+4)=eK|eL<<8
ab=1
i:if ab==0{e=d
goto a
}
l= *_i32(a,uint32(c)+28)
eM= *_i32(a,uint32(b)+36)
if uint32(l)<uint32(eM){e=d
goto a
}
eN= *_i32(a,uint32(b)+80)
eO= *_i32(a,uint32(b)+84)
if uint32(eN+eO-8)<uint32(l){e=d
goto a
}
bL=int32(*_u16(a,uint32(l)))
bM=24
r=8
bN=16711680
*_i32(a,uint32(l2)+24)=bL<<(uint(bM)%32)|bL<<(uint(r)%32)&bN
bO=int32(*_u16(a,uint32(l)+2))
*_i32(a,uint32(l2)+28)=bO<<(uint(bM)%32)|bO<<(uint(r)%32)&bN
bP=int32(*_u16(a,uint32(l)+4))
bQ=2
*_i32(a,uint32(l2)+32)=base.I32_extend16_s(bP<<(uint(r)%32)|int32(uint32(bP)>>(uint(r)%32)))<<(uint(bQ)%32)
bR=int32(*_u16(a,uint32(l)+6))
*_i32(a,uint32(l2)+36)=base.I32_extend16_s(bR<<(uint(r)%32)|int32(uint32(bR)>>(uint(r)%32)))<<(uint(bQ)%32)
if f!=r{goto ab
}
ac: *_i32(a,uint32(l2))=8
goto b
ab:bS=l+8
eP= *_i32(a,uint32(b)+36)
if uint32(bS)<uint32(eP){e=d
goto a
}
eQ= *_i32(a,uint32(b)+80)
eR= *_i32(a,uint32(b)+84)
if uint32(eQ+eR-4)<uint32(bS){e=d
goto a
}
ax= *_i32(a,uint32(l)+8)
bT=8
Fn31315(m,l0,b,int32(uint32((ax^base.I32_rotr(ax,int32(16)))&-16711936)>>(uint(bT)%32))^base.I32_rotr(ax,bT),4,c)
a=m.M
eS=m.ExcPending
if eS!=0{goto c
}
eT= *_i32(a,uint32(l2)+24)
eU= *_i32(a,uint32(c))
bU=16
*_i32(a,uint32(l2)+24)=eT+eU<<(uint(bU)%32)
eV= *_i32(a,uint32(l2)+28)
eW= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l2)+28)=eV+eW<<(uint(bU)%32)
eX= *_i32(a,uint32(l2)+32)
eY= *_i32(a,uint32(c)+8)
bV=2
*_i32(a,uint32(l2)+32)=eX+eY<<(uint(bV)%32)
eZ= *_i32(a,uint32(l2)+36)
e0= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2)+36)=eZ+e0<<(uint(bV)%32)
goto ac
X:bW= -3
goto Y
Z:e6=int32(*_u8(a,uint32(U)+2))
bZ=e6|(bX<<8|bY<<16)
goto aa
V:b3=k+24
fj= *_i32(a,uint32(b)+36)
if uint32(b3)<uint32(fj){e=d
goto a
}
fk= *_i32(a,uint32(b)+80)
fl= *_i32(a,uint32(b)+84)
if uint32(fk+fl-4)<uint32(b3){e=d
goto a
}
aF= *_i32(a,uint32(k)+24)
b4=8
Fn31315(m,l0,b,int32(uint32((aF^base.I32_rotr(aF,int32(16)))&-16711936)>>(uint(b4)%32))^base.I32_rotr(aF,b4),6,c)
a=m.M
fm=m.ExcPending
if fm!=0{goto c
}
fn= *_i32(a,uint32(l2)+12)
fo= *_i32(a,uint32(c))
*_i32(a,uint32(l2)+12)=fn+fo
fp= *_i32(a,uint32(l2)+24)
fq= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l2)+24)=fp+fq
fr= *_i32(a,uint32(l2)+16)
fs= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+16)=fr+fs
ft= *_i32(a,uint32(l2)+28)
fu= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2)+28)=ft+fu
fv= *_i32(a,uint32(l2)+20)
fw= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l2)+20)=fv+fw
fx= *_i32(a,uint32(l2)+32)
fy= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l2)+32)=fx+fy
goto W
T:ca=K+4
fE= *_i32(a,uint32(b)+36)
if uint32(ca)<uint32(fE){e=d
goto a
}
fF= *_i32(a,uint32(b)+80)
fG= *_i32(a,uint32(b)+84)
if uint32(fF+fG-4)<uint32(ca){e=d
goto a
}
aG= *_i32(a,uint32(K)+4)
cb=8
Fn31315(m,l0,b,int32(uint32((aG^base.I32_rotr(aG,int32(16)))&-16711936)>>(uint(cb)%32))^base.I32_rotr(aG,cb),2,c)
a=m.M
fH=m.ExcPending
if fH!=0{goto c
}
fI= *_i32(a,uint32(l2)+12)
fJ= *_i32(a,uint32(c))
cc=16
*_i32(a,uint32(l2)+12)=fI+fJ<<(uint(cc)%32)
fK= *_i32(a,uint32(l2)+16)
fL= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l2)+16)=fK+fL<<(uint(cc)%32)
goto U
P:fM=0
*_u8(a,uint32(l2)+8)=uint8(fM)
fN= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l2)+4)=fN
L= *_i32(a,uint32(c)+28)
fO= *_i32(a,uint32(b)+36)
if uint32(L)<uint32(fO){e=d
goto a
}
fP= *_i32(a,uint32(b)+80)
fQ= *_i32(a,uint32(b)+84)
if uint32(fP+fQ-2)<uint32(L){e=d
goto a
}
cd=int32(*_u16(a,uint32(L)))
ce=8
cf=2
cg=base.I32_extend16_s(cd<<(uint(ce)%32)|int32(uint32(cd)>>(uint(ce)%32)))<<(uint(cf)%32)
*_i32(a,uint32(l2)+12)=cg
aH=L+cf
if uint32(f)<=19{goto ad
}
s=aH
cj=cg
ae: *_i32(a,uint32(l2)+16)=cj
if 23<uint32(f){goto n
}
if int32(1)<<(uint(f)%32)&13369344==0{goto n
}
fU= *_i32(a,uint32(b)+36)
if uint32(s)<uint32(fU){e=d
goto a
}
fV= *_i32(a,uint32(b)+80)
fW= *_i32(a,uint32(b)+84)
if uint32(fV+fW-4)<uint32(s){e=d
goto a
}
ck=int32(*_u16(a,uint32(s)))
cl=24
cm=8
cn=16711680
*_i32(a,uint32(l2)+20)=ck<<(uint(cl)%32)|ck<<(uint(cm)%32)&cn
co=int32(*_u16(a,uint32(s)+2))
cq=co<<(uint(cl)%32)|co<<(uint(cm)%32)&cn
V=s+4
af: *_i32(a,uint32(l2)+24)=cq
if 23<uint32(f){goto j
}
if int32(1)<<(uint(f)%32)&11141120==0{goto j
}
fX= *_i32(a,uint32(b)+36)
if uint32(V)<uint32(fX){e=d
goto a
}
fY= *_i32(a,uint32(b)+80)
fZ= *_i32(a,uint32(b)+84)
if uint32(fY+fZ-4)<uint32(V){e=d
goto a
}
*_i32(a,uint32(c)+28)=V+4
aI= *_i32(a,uint32(V))
cr=8
ac=int32(uint32((aI^base.I32_rotr(aI,int32(16)))&-16711936)>>(uint(cr)%32))^base.I32_rotr(aI,cr)
if f==17{goto ag
}
aJ=f
ah:if aJ==19{goto ai
}
aK=aJ
aj:if aK==21{goto ak
}
cw=aK
al:if cw!=23{goto j
}
Fn31315(m,l0,b,ac,3,c)
a=m.M
gl=m.ExcPending
if gl!=0{goto c
}
gm= *_i32(a,uint32(c))
cx=gm<<2
gn= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=cx+gn
gp= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=gp+cx
gq= *_i32(a,uint32(l2)+20)
gr= *_i32(a,uint32(c)+4)
cy=16
*_i32(a,uint32(l2)+20)=gq+gr<<(uint(cy)%32)
gs= *_i32(a,uint32(l2)+24)
gt= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+24)=gs+gt<<(uint(cy)%32)
j: *_i32(a,uint32(l2))=16
goto b
ad:fR= *_i32(a,uint32(b)+36)
if uint32(aH)<uint32(fR){e=d
goto a
}
fS= *_i32(a,uint32(b)+80)
fT= *_i32(a,uint32(b)+84)
if uint32(fS+fT-2)<uint32(aH){e=d
goto a
}
ch=int32(*_u16(a,uint32(L)+2))
ci=8
s=L+4
cj=base.I32_extend16_s(ch<<(uint(ci)%32)|int32(uint32(ch)>>(uint(ci)%32)))<<2
goto ae
n:cp=0
*_i32(a,uint32(l2)+20)=cp
cq=cp
V=s
goto af
ag:Fn31315(m,l0,b,ac,2,c)
a=m.M
f0=m.ExcPending
if f0!=0{goto c
}
f1= *_i32(a,uint32(l2)+12)
f2= *_i32(a,uint32(c))
cs=2
*_i32(a,uint32(l2)+12)=f1+f2<<(uint(cs)%32)
f3= *_i32(a,uint32(l2)+16)
f4= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l2)+16)=f3+f4<<(uint(cs)%32)
f5= *_i32(a,uint32(l2))
aJ=f5
goto ah
ai:Fn31315(m,l0,b,ac,4,c)
a=m.M
f6=m.ExcPending
if f6!=0{goto c
}
f7= *_i32(a,uint32(l2)+12)
f8= *_i32(a,uint32(c))
ct=2
*_i32(a,uint32(l2)+12)=f7+f8<<(uint(ct)%32)
f9= *_i32(a,uint32(l2)+16)
ga= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l2)+16)=f9+ga<<(uint(ct)%32)
gb= *_i32(a,uint32(l2)+20)
gc= *_i32(a,uint32(c)+8)
cu=16
*_i32(a,uint32(l2)+20)=gb+gc<<(uint(cu)%32)
gd= *_i32(a,uint32(l2)+24)
ge= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2)+24)=gd+ge<<(uint(cu)%32)
gf= *_i32(a,uint32(l2))
aK=gf
goto aj
ak:Fn31315(m,l0,b,ac,1,c)
a=m.M
gg=m.ExcPending
if gg!=0{goto c
}
gh= *_i32(a,uint32(c))
cv=gh<<2
gi= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=cv+gi
gj= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l2)+16)=gj+cv
gk= *_i32(a,uint32(l2))
cw=gk
goto al
S:hc=0
*_u8(a,uint32(l2)+8)=uint8(hc)
hd= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l2)+4)=hd
ag= *_i32(a,uint32(c)+28)
he= *_i32(a,uint32(b)+36)
if uint32(ag)<uint32(he){e=d
goto a
}
hf= *_i32(a,uint32(b)+80)
hg= *_i32(a,uint32(b)+84)
if uint32(hf+hg-1)<uint32(ag){e=d
goto a
}
*_i32(a,uint32(c)+28)=ag+1
c1=int32(*_u8(a,uint32(ag)))
if 27<uint32(c1){e=d
goto a
}
*_i32(a,uint32(l2)+12)=c1
c2=c+28
W=0
N= *_i32(a,uint32(c2))
hh= *_i32(a,uint32(b)+36)
if uint32(N)<uint32(hh){O=W
goto f
}
hi= *_i32(a,uint32(b)+80)
hj= *_i32(a,uint32(b)+84)
c3=hi+hj
if uint32(c3-4)<uint32(N){O=W
goto f
}
*_i32(a,uint32(c2))=N+3
hk=int32(*_u8(a,uint32(N)+2))
hl=int32(*_u8(a,uint32(N)+1))
hm=int32(*_u8(a,uint32(N)))
c4=hk|(hl<<8|hm<<16)
if c4==0{O=W
goto f
}
aR=g+c4
if uint32(c3)<=uint32(aR){O=W
goto f
}
hn= *_i32(a,uint32(b)+36)
if uint32(aR)<uint32(hn){O=W
goto f
}
*_i32(a,uint32(c+24))=aR
O=1
f:if O==0{e=d
goto a
}
ho=0
*_u8(a,uint32(l2)+20)=uint8(ho)
hp= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l2)+16)=hp
goto b
R:gM=0
*_u8(a,uint32(l2)+8)=uint8(gM)
gN= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l2)+4)=gN
n= *_i32(a,uint32(c)+28)
gO= *_i32(a,uint32(b)+36)
if uint32(n)<uint32(gO){e=d
goto a
}
gP= *_i32(a,uint32(b)+80)
gQ= *_i32(a,uint32(b)+84)
if uint32(gP+gQ-4)<uint32(n){e=d
goto a
}
cM=int32(*_u16(a,uint32(n)))
ae=8
cN=2
*_i32(a,uint32(l2)+12)=base.I32_extend16_s(cM<<(uint(ae)%32)|int32(uint32(cM)>>(uint(ae)%32)))<<(uint(cN)%32)
cO=int32(*_u16(a,uint32(n)+2))
*_i32(a,uint32(l2)+16)=base.I32_extend16_s(cO<<(uint(ae)%32)|int32(uint32(cO)>>(uint(ae)%32)))<<(uint(cN)%32)
aO=n+4
if f&-2==30{goto am
}
cT=0
*_i32(a,uint32(l2)+20)=cT
af=aO
cU=cT
an: *_i32(a,uint32(l2)+24)=cU
switch f-29{case 0,2:goto ao
default:}
o: *_i32(a,uint32(l2))=28
goto b
Q:gu=0
*_u8(a,uint32(l2)+8)=uint8(gu)
gv= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l2)+4)=gv
t= *_i32(a,uint32(c)+28)
gw= *_i32(a,uint32(b)+36)
if uint32(t)<uint32(gw){e=d
goto a
}
gx= *_i32(a,uint32(b)+80)
gy= *_i32(a,uint32(b)+84)
if uint32(gx+gy-2)<uint32(t){e=d
goto a
}
cz=int32(*_u16(a,uint32(t)))
cA=8
cB=2
*_i32(a,uint32(l2)+12)=base.I32_extend16_s(cz<<(uint(cA)%32)|int32(uint32(cz)>>(uint(cA)%32)))<<(uint(cB)%32)
aL=t+cB
if f&-2==26{goto ap
}
cH=0
*_i32(a,uint32(l2)+16)=cH
ad=aL
cI=cH
aq: *_i32(a,uint32(l2)+20)=cI
switch f-25{case 0,2:goto ar
default:}
k: *_i32(a,uint32(l2))=24
goto b
ap:gz= *_i32(a,uint32(b)+36)
if uint32(aL)<uint32(gz){e=d
goto a
}
gA= *_i32(a,uint32(b)+80)
gB= *_i32(a,uint32(b)+84)
if uint32(gA+gB-4)<uint32(aL){e=d
goto a
}
cC=int32(*_u16(a,uint32(t)+2))
cD=24
cE=8
cF=16711680
*_i32(a,uint32(l2)+16)=cC<<(uint(cD)%32)|cC<<(uint(cE)%32)&cF
cG=int32(*_u16(a,uint32(t)+4))
ad=t+6
cI=cG<<(uint(cD)%32)|cG<<(uint(cE)%32)&cF
goto aq
ar:gC= *_i32(a,uint32(b)+36)
if uint32(ad)<uint32(gC){e=d
goto a
}
gD= *_i32(a,uint32(b)+80)
gE= *_i32(a,uint32(b)+84)
if uint32(gD+gE-4)<uint32(ad){e=d
goto a
}
if f==27{goto as
}
cJ=0
at:if f==25{goto au
}
aM=cJ
av:if aM==0{goto k
}
aN= *_i32(a,uint32(ad))
cK=8
Fn31315(m,l0,b,int32(uint32((aN^base.I32_rotr(aN,int32(16)))&-16711936)>>(uint(cK)%32))^base.I32_rotr(aN,cK),aM,c)
a=m.M
gF=m.ExcPending
if gF!=0{goto c
}
gG= *_i32(a,uint32(l2)+12)
gH= *_i32(a,uint32(c))
*_i32(a,uint32(l2)+12)=gG+gH<<2
if f!=27{goto k
}
gI= *_i32(a,uint32(l2)+16)
gJ= *_i32(a,uint32(c)+4)
cL=16
*_i32(a,uint32(l2)+16)=gI+gJ<<(uint(cL)%32)
gK= *_i32(a,uint32(l2)+20)
gL= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l2)+20)=gK+gL<<(uint(cL)%32)
goto k
as:cJ=3
goto at
au:aM=1
goto av
am:gR= *_i32(a,uint32(b)+36)
if uint32(aO)<uint32(gR){e=d
goto a
}
gS= *_i32(a,uint32(b)+80)
gT= *_i32(a,uint32(b)+84)
if uint32(gS+gT-4)<uint32(aO){e=d
goto a
}
cP=int32(*_u16(a,uint32(n)+4))
cQ=24
aP=8
cR=16711680
*_i32(a,uint32(l2)+20)=cP<<(uint(cQ)%32)|cP<<(uint(aP)%32)&cR
cS=int32(*_u16(a,uint32(n)+6))
af=n+aP
cU=cS<<(uint(cQ)%32)|cS<<(uint(aP)%32)&cR
goto an
ao:gU= *_i32(a,uint32(b)+36)
if uint32(af)<uint32(gU){e=d
goto a
}
gV= *_i32(a,uint32(b)+80)
gW= *_i32(a,uint32(b)+84)
if uint32(gV+gW-4)<uint32(af){e=d
goto a
}
aQ= *_i32(a,uint32(af))
cV=8
cW=int32(uint32((aQ^base.I32_rotr(aQ,int32(16)))&-16711936)>>(uint(cV)%32))^base.I32_rotr(aQ,cV)
if f==29{goto aw
}
cY=f
ax:if cY!=31{goto o
}
Fn31315(m,l0,b,cW,4,c)
a=m.M
g3=m.ExcPending
if g3!=0{goto c
}
g4= *_i32(a,uint32(l2)+12)
g5= *_i32(a,uint32(c))
cZ=2
*_i32(a,uint32(l2)+12)=g4+g5<<(uint(cZ)%32)
g6= *_i32(a,uint32(l2)+16)
g7= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l2)+16)=g6+g7<<(uint(cZ)%32)
g8= *_i32(a,uint32(l2)+20)
g9= *_i32(a,uint32(c)+8)
c0=16
*_i32(a,uint32(l2)+20)=g8+g9<<(uint(c0)%32)
ha= *_i32(a,uint32(l2)+24)
hb= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l2)+24)=ha+hb<<(uint(c0)%32)
goto o
aw:Fn31315(m,l0,b,cW,2,c)
a=m.M
gX=m.ExcPending
if gX!=0{goto c
}
gY= *_i32(a,uint32(l2)+12)
gZ= *_i32(a,uint32(c))
cX=2
*_i32(a,uint32(l2)+12)=gY+gZ<<(uint(cX)%32)
g0= *_i32(a,uint32(l2)+16)
g1= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l2)+16)=g0+g1<<(uint(cX)%32)
g2= *_i32(a,uint32(l2))
cY=g2
goto ax
}
func Fn31403(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var at,k9,b,dV,la,ce,au,lb,lc,dW,dX,ld,dY,le,dZ,d0 int32
var cf,av,lf,l,aw,cg,z,d1,ch,ci,ax,d2,d3,cj,d4,a9 int32
var d5,d6,d7,ck,cl,d8,h,d9,cm,ea,cn,co,ba,eb,cp,ec int32
var cq,I,bb,cr,ed,bc,ee,lg,lh,ef,eg,eh,li,ei,lj,ej int32
var lk,ll,ek,lm,ab,el,em,en,eo,ln,ac,ep,eq,er,es,ay int32
var et,lo,ad,eu,ev,ew,lp,ae,ex,ey,ez,eA,bd,eB,eC,be int32
var eD,bf,eE,eF,eG,eH,eI,bg,eJ,bh,eK,eL,eM,eN,eO,eP int32
var bi,eQ,eR,bj,eS,eT,eU,eV,lq,eW,eX,eY,lr,eZ,cs,ls int32
var e0,lt,e1,k,af,ct,lu,J,ag,bk,lv,cu,cv,e2,cw,e3 int32
var A,c,lw,bl,ah,lx,ly,e4,e5,e6,az,e7,e8,e9,cx,fa int32
var lz,lA,fb,fc,fd,aA,fe,ff,fg,cy,fh,lB,bm,lC,cz,fi int32
var fj,fk,fl,cA,aB,fm,v,fn,fo,fp,fq,fr,fs,ft,aC,lD int32
var aD,fu,lE,fv,fw,fx,fy,fz,fA,fB,aE,lF,aF,fC,lG,fD int32
var fE,fF,fG,bn,lH,fH,fI,lI,lJ,ai,aG,aH,lK,bo,aj,cB int32
var fJ,fK,lL,fL,lM,fM,fN,fO,n,K,fP,bp,fQ,lN,fR,lO int32
var bq,fS,lP,fT,lQ,fU,fV,lR,cC,fW,fX,lS,cD,fY,lT,L int32
var cE,cF,cG,fZ,cH,aI,aJ,lU,lV,f0,f1,f2,f3,f4,f5,e int32
var f6,lW,cI,f7,f8,lX,f9,ga,gb,cJ,br,cK,cL,lY,cM,cN int32
var f,cO,w,bs,lZ,gc,gd,bt,bu,bv,ge,gf,bw,l4,gg,gh int32
var gi,l5,ak,gj,gk,bx,gl,gm,l6,gn,gp,gq,gr,o,gs,by int32
var gt,l7,bz,gu,l8,gv,l9,gw,ma,gx,gy,cP,cQ,gz,N,gA int32
var bA,mb,cR,cS,gB,mc,cT,gC,md,O,gD,gE,gF,cU,aK,gG int32
var me,aL,gH,gI,mf,gJ,gK,gL,gM,p,aM,mg,gN,gO,i,gP int32
var P,al,mh,mi,gQ,cV,gR,gS,mj,gT,gU,gV,cW,gW,cX,mk int32
var ml,gX,gY,gZ,cY,g0,g1,mm,g2,g3,g4,cZ,g5,c0,mn,mo int32
var g6,g7,g8,g9,ha,mp,c1,hb,c2,hc,mq,hd,he,mr,c3,hf int32
var hg,ms,c4,mt,mu,hh,hi,hj,mv,am,hk,hl,bB,hm,hn,mw int32
var ho,hp,hq,hr,q,hs,bC,ht,mx,bD,hu,my,hv,mz,hw,mA int32
var hx,hy,c5,c6,hz,Q,hA,bE,mB,c7,c8,hB,mC,c9,hC,mD int32
var R,hD,hE,hF,da,aN,hG,mE,aO,hH,hI,mF,hJ,hK,hL,r int32
var aP,mG,hM,hN,j,hO,S,an,mH,mI,hP,db,hQ,hR,mJ,hS int32
var hT,hU,dc,hV,dd,mK,mL,hW,hX,hY,de,hZ,h0,mM,h1,h2 int32
var h3,df,h4,dg,mN,mO,h5,h6,h7,h8,h9,mP,dh,ia,di,ib int32
var mQ,ic,id,B,T,mR,ie,ig,ih,U,ii,mS,ij,ik,mT,il int32
var im,V,W,in,s,io,mU,mV,dj,bF,ip,iq,aQ,ir,aR,mW int32
var is,mX,mY,mZ,m0,it,bG,iu,dk,dl,iv,aS,iw,bH,m1,ix int32
var m2,m3,m4,m5,iy,dm,iz,iA,iB,m6,t,iC,x,dn,ao,m7 int32
var m8,m9,na,nb,X,nc,bI,iD,ap,bJ,nd,do,dp,iE,dq,iF int32
var iG,ne,aT,iH,nf,ng,aq,bK,dr,nh,iI,ds,iJ,ni,bL,iK int32
var iL,nj,nk,nl,u,aU,aV,nm,iM,nn,bM,bN,iN,no,dt,C int32
var iO,iP,g,ar,iQ,iR,np,Y,du,bO,nq,nr,iS,iT,ns,nt int32
var iU,dv,dw,dx,nu,nv,iV,dy,iW,nw,nx,dz,ny,dA,iX,nz int32
var dB,nA,iY,dC,bP,bQ,nB,dD,dE,iZ,dF,i0,i1,nC,aW,i2 int32
var nD,i3,nE,i4,nF,nG,aX,bR,i5,i6,dG,i7,i8,bS,i9,bT int32
var ja,nH,jb,D,dH,jc,nI,dI,aY,jd,Z,aZ,nJ,je,E,nK int32
var bU,bV,jf,aa,jg,jh,ji,jj,dJ,dK,nL,dL,jk,nM,jl,bW int32
var nN,a0,jm,jn,bX,jo,jp,jq,nO,nP,jr,nQ,bY,bZ,dM,js int32
var jt,nR,ju,nS,nT,nU,b0,jv,jw,d,as,nV,nW,jx,jy,jz int32
var a1,jA,jB,jC,dN,jD,nX,nY,jE,jF,jG,a2,jH,jI,jJ,dO int32
var jK,nZ,b1,n0,dP,jL,jM,jN,jO,dQ,a3,jP,y,jQ,jR,jS int32
var jT,jU,jV,jW,a4,n1,a5,jX,n2,jY,jZ,j0,j1,j2,j3,j4 int32
var a6,n3,a7,j5,n4,j6,j7,j8,j9,n5,ka,kb,kc,a8,F,n6 int32
var n7,n8,n9,oa,ob,kd,oc,od,oe,of,og,oh,ke,oi,oj,ok int32
var ol,dR int32
var om,kf,kg,b2,kh,ki,kj,kk,on,kl,oo,km,op,kn,ko,oq int64
var kp,or,kq,dS,kr,G,os,ks,b3,b4,b5,ot,ou,kt,ov,ku int64
var ow,kv,kw,ox,oy,kx,oz,oA,ky,b6,oB,kz,kA,kB,kC,b7 int64
var kD,kE,kF,kG,oC,kH,kI,kJ,kK,b8,kL,kM,kN,kO,oD,b9 int64
var oE,kP,oF,kQ,kR,ca,kS,kT,oG,kU,kV,dT,kW,oH,kX,oI int64
var kY,kZ,oJ,k0,oK,k1,dU,k2,H,oL,k3,cb,cc,cd,oM,oN int64
var k4,oO,k5,oP,k6,k7,oQ,oR,k8,oS,oT int64
_,_,_,_,_=lv,mg,mG,nd,nB
at=0
k9=m.G0
b=k9-192
m.G0=b
dV=int32(*_u16(a,uint32(l1)+2))
if dV==at{dR=at
goto x
}
la=int32(*_u16(a,uint32(l1)))
if la==0{dR=at
goto x
}
ce=0
base.MemoryFill(m,b+8,ce,int32(116))
au= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+24)=au
lb=Fn30786(m,au,44,ce,dV,ce,b+128)
a=m.M
lc=m.ExcPending
if lc!=0{goto a
}
*_i32(a,uint32(b)+16)=lb
dW= *_i32(a,uint32(b)+128)
if dW!=0{a8=dW
goto d
}
dX=0
ld=int32(*_u16(a,uint32(l1)))
dY=Fn30786(m,au,8,dX,ld,dX,b+128)
a=m.M
le=m.ExcPending
if le!=0{goto a
}
*_i32(a,uint32(b)+20)=dY
dZ= *_i32(a,uint32(b)+128)
if dZ!=0{a8=dZ
goto d
}
d0=int32(*_u16(a,uint32(l1)+2))
*_i32(a,uint32(b)+8)=d0
cf=int32(*_u16(a,uint32(l1)))
*_i32(a,uint32(b)+12)=cf
av= *_i32(a,uint32(b)+16)
if cf!=0{goto ab
}
ac:if d0!=0{goto ad
}
ae: *_i32(a,uint32(b)+32)=l2
*_i32(a,uint32(b)+28)=l1
eZ=b+36
cs=Fn31397(m,eZ,l0+16,l0+28,au)
a=m.M
ls=m.ExcPending
if ls!=0{goto a
}
*_i32(a,uint32(b)+128)=cs
if cs!=0{a8=cs
goto d
}
e0=Fn31397(m,b+76,l0+52,l0- -64,au)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
if e0!=0{a8=e0
goto d
}
e1= *_i32(a,uint32(b)+32)
k= *_i32(a,uint32(e1)+404)
af= *_i32(a,uint32(e1)+200)
ct=1
lu= *_i32(a,uint32(l2)+412)
if lu==0{bn=ct
goto l
}
om=int64(*_i32(a,uint32(l2)+416))
kf=om*base.I64_extend_i32_s(k)
J=base.I32_wrap_i64(int64(uint64(kf+kf>>63+32768)>>16))
ag=(J+32)& -64
if ag==0{bn=ct
goto l
}
if J==ag{bn=ct
goto l
}
bk=0
kg=base.I64_extend_i32_s(J)
lv=base.B2i32(J<bk)
if J<bk{goto af
}
b2=kg
ag:if b2==0{goto ah
}
kh=base.I64_extend_i32_s(ag)
if ag<0{goto ai
}
ki=kh
aj:kj=base.I64_extend_i32_s(k)
if k<0{goto ak
}
kk=kj
al:on=base.I64_div_u_s(ki*kk+int64(uint64(b2)>>1),b2)
cu=base.I32_wrap_i64(on)
am:cv=0
e2=k>>31|1
if ag<cv{goto an
}
cw=e2
ao:if J<bk{goto ap
}
e3=cw
aq:if e3<0{goto ar
}
A=cu
as:c= *_i32(a,uint32(b)+32)
if ag<J{goto at
}
bl=af
au:ah=0
lx= *_i32(a,uint32(c)+200)
if lx==bl{goto av
}
aw: *_i32(a,uint32(c)+204)=ah
*_i32(a,uint32(c)+200)=bl
e4= *_i32(a,uint32(c)+4)
if e4==0{goto m
}
kl=base.I64_extend_i32_s(bl)
oo=int64(*_i32(a,uint32(c)+8))
km=kl*oo
e5=base.I32_wrap_i64(int64(uint64(km+km>>63+32768)>>16))
*_i32(a,uint32(c)+12)=e5
*_i32(a,uint32(c)+16)=(e5+32)& -64
e6=e4-1
if e6==0{goto m
}
az=c+20
e7=e6
ax:e8= *_i32(a,uint32(c)+12)
op=int64(*_i32(a,uint32(az)))
kn=op*kl
e9=base.I32_wrap_i64(int64(uint64(kn+kn>>63+32768)>>16))
if uint32(e9-e8+127)<255{goto ay
}
cx=e9
az: *_i32(a,uint32(az+4))=cx
*_i32(a,uint32(az+8))=(cx+32)& -64
fa=e7-1
if fa!=0{az=az+12
e7=fa
goto ax
}
m:lz= *_i32(a,uint32(c)+404)
if lz==A{goto aA
}
aB: *_i32(a,uint32(c)+408)=ah
*_i32(a,uint32(c)+404)=A
fb= *_i32(a,uint32(c)+208)
if fb==0{goto y
}
ko=base.I64_extend_i32_s(A)
oq=int64(*_i32(a,uint32(c)+212))
kp=ko*oq
fc=base.I32_wrap_i64(int64(uint64(kp+kp>>63+32768)>>16))
*_i32(a,uint32(c)+216)=fc
*_i32(a,uint32(c)+220)=(fc+32)& -64
fd=fb-1
if fd==0{goto y
}
aA=c+224
fe=fd
aC:ff= *_i32(a,uint32(c)+216)
or=int64(*_i32(a,uint32(aA)))
kq=or*ko
fg=base.I32_wrap_i64(int64(uint64(kq+kq>>63+32768)>>16))
if uint32(fg-ff+127)<255{goto aD
}
cy=fg
aE: *_i32(a,uint32(aA+4))=cy
*_i32(a,uint32(aA+8))=(cy+32)& -64
fh=fe-1
if fh!=0{aA=aA+12
fe=fh
goto aC
}
y:lB= *_i32(a,uint32(c)+2476)
*_u8(a,uint32(c)+2492)=uint8(base.B2i32(A<lB))
bm= *_i32(a,uint32(c)+2480)
if bm<=0{goto aF
}
dS=base.I64_extend_i32_s(A)
kr=dS*base.I64_extend_i32_u(bm)
if base.I32_wrap_i64(int64(uint64(kr+kr>>63+32768)>>16))<33{cz=bm
G=dS
goto z
}
lC=base.I32_div_s(int32(2097152),A)
cz=lC
G=dS
z:fi=c+412
*_i32(a,uint32(c)+2484)=cz
fj=c+1960
fk=c+928
fl=c+1444
cA=0
aG:switch cA{case 0:aB=fi
goto n
case 1:goto aH
case 2:goto aI
default:}
aB=fj
n:fm= *_i32(a,uint32(aB))
if fm!=0{goto aJ
}
aK:fq=cA+1
if fq!=4{cA=fq
goto aG
}
fr= *_i32(a,uint32(fi))
if fr==0{goto A
}
fs= *_i32(a,uint32(fl))
if fs==0{goto A
}
ft=fr
aC=c+416
aL:lD= *_i32(a,uint32(aC))
aD=c+1476
fu=fs
aM:lE= *_i32(a,uint32(aD-28))
fv=lD-lE
fw=fv>>31
kw=G*base.I64_extend_i32_u(fv^fw-fw)
if base.I32_wrap_i64(int64(uint64(kw+kw>>63+32768)>>16))<=63{goto aN
}
fx=fu-1
if fx!=0{aD=aD+32
fu=fx
goto aM
}
aO:fy=ft-1
if fy!=0{ft=fy
aC=aC+32
goto aL
}
A:fz= *_i32(a,uint32(fk))
if fz==0{goto o
}
fA= *_i32(a,uint32(fj))
if fA==0{goto o
}
fB=fz
aE=c+932
aP:lF= *_i32(a,uint32(aE))
aF=c+1992
fC=fA
aQ:lG= *_i32(a,uint32(aF-28))
fD=lF-lG
fE=fD>>31
kx=G*base.I64_extend_i32_u(fD^fE-fE)
if 64<=base.I32_wrap_i64(int64(uint64(kx+kx>>63+32768)>>16)){goto aR
}
oz= *_i64(a,uint32(aF-4))
*_i64(a,uint32(aE)+24)=oz
oA= *_i64(a,uint32(aF-12))
*_i64(a,uint32(aE)+16)=oA
aS:fG=fB-1
if fG!=0{fB=fG
aE=aE+32
goto aP
}
o:bn=0
l:lH=257
*_u16(a,uint32(b)+116)=uint16(lH)
fH=1
*_u8(a,uint32(b)+120)=uint8(base.B2i32(l3!=fH))
fI=2
lI=base.B2i32(l3==fI)|base.B2i32(l3==4)
*_u8(a,uint32(b)+119)=uint8(lI)
*_u8(a,uint32(b)+118)=uint8(base.B2i32(l3&-2==fI))
lJ= *_i32(a,uint32(b)+8)
ai=lJ
aG=0
aH=fH
aT:if ai==0{goto B
}
lK= *_i32(a,uint32(b)+28)
bo= *_i32(a,uint32(lK)+4)
aj= *_i32(a,uint32(b)+16)
if ai&1!=0{goto aU
}
fM=aj
fN=bo
fO=ai
aV:if ai==1{goto B
}
n=fM
K=fN
fP=fO
aW:bp=aH&1
if bp!=0{goto aX
}
fQ=K+4
aY:lN= *_i32(a,uint32(fQ))
if bp!=0{goto aZ
}
fR=0
a0:lO= *_i32(a,uint32(K+fR))
*_i32(a,uint32(n+36))=lO
*_i32(a,uint32(n+32))=lN
bq=0
*_i32(a,uint32(n+28))=bq
*_i32(a,uint32(n+16))=bq
*_i32(a,uint32(n+72))=bq
*_i32(a,uint32(n+60))=bq
if bp!=0{goto a1
}
fS=8
a2:lP= *_i32(a,uint32(K+fS))
if bp!=0{goto a3
}
fT=12
a4:lQ= *_i32(a,uint32(K+fT))
*_i32(a,uint32(n+76))=lQ
*_i32(a,uint32(n+80))=lP
fU=fP-2
if fU!=0{n=n+88
K=K+16
fP=fU
goto aW
}
B:fV= *_i32(a,uint32(b)+12)
if fV!=0{goto a5
}
a6:f5= *_i32(a,uint32(b)+32)
e=eZ+aG*40
f6= *_i32(a,uint32(e))
if f6!=0{goto a7
}
f9=f5
a8:ga= *_i32(a,uint32(e)+32)
gb= *_i32(a,uint32(ga)+8)
cJ= *_i32(a,uint32(ga))
br=aG*204
cK= *_i32(a,uint32(f9+br)+200)
cL=0
ky=base.I64_extend_i32_s(cK)
lY=base.B2i32(cK<cL)
if cK<cL{goto a9
}
b6=ky
ba:if b6==0{goto bb
}
oB=base.I64_div_u_s(base.I64_extend_i32_s(int32(32))<<16+int64(uint64(b6)>>1),b6)
cM=base.I32_wrap_i64(oB)
bc:if 0^lY!=0{goto bd
}
cN=cM
be:if 12<=cN{goto bf
}
f=cN
bg:cO=aH&1
if cO!=0{goto bh
}
w=12
bi:if 2<=uint32(cJ){goto bj
}
if cJ!=1{goto C
}
ms= *_i32(a,uint32(b)+8)
c4=ms
bk:mt= *_i32(a,uint32(b)+16)
mu= *_i32(a,uint32(e)+32)
hh= *_i32(a,uint32(mu)+8)
hi=0
hj= *_i32(a,uint32(hh))
mv= *_i32(a,uint32(hh)+8)
am= *_i32(a,uint32(e))
if am==hi{goto D
}
hk= *_i32(a,uint32(e)+8)
hl=am&3
if hl==0{goto bl
}
bB=hk
hm=hl
bm: *_i32(a,uint32(bB+24))= -1
hn=bB+16
mw= *_i32(a,uint32(hn))
*_i32(a,uint32(hn))=mw& -5
ho=bB+28
hp=hm-1
if hp!=0{bB=ho
hm=hp
goto bm
}
hq=ho
hr=am& -4
bn:if uint32(am)<4{goto D
}
q=hq
hs=hr
bo:bC= -1
*_i32(a,uint32(q+24))=bC
*_i32(a,uint32(q+52))=bC
*_i32(a,uint32(q+80))=bC
*_i32(a,uint32(q+108))=bC
ht=q+16
mx= *_i32(a,uint32(ht))
bD= -5
*_i32(a,uint32(ht))=mx&bD
hu=q+44
my= *_i32(a,uint32(hu))
*_i32(a,uint32(hu))=my&bD
hv=q+72
mz= *_i32(a,uint32(hv))
*_i32(a,uint32(hv))=mz&bD
hw=q+100
mA= *_i32(a,uint32(hw))
*_i32(a,uint32(hw))=mA&bD
hx=hs-4
if hx!=0{q=q+112
hs=hx
goto bo
}
D:if hj==0{goto bp
}
hy=0
c5=hy
c6=16
hz=hy
Q=hi
hA=hj
bE=mv
bq:if c5==0{goto br
}
c7=c5
c8=hz
hB=bE
bs:if c7&c8==0{R=Q
goto p
}
mC= *_i32(a,uint32(e)+8)
c9=mC+c6
hC= *_i32(a,uint32(c9))
if hC&4!=0{R=Q
goto p
}
*_i32(a,uint32(c9))=hC|4
if uint32(am)<=uint32(Q){R=Q
goto p
}
mD= *_i32(a,uint32(e)+12)
*_i32(a,uint32(mD+Q<<2))=c9-16
R=Q+1
p:hD=1
hE=hA-hD
if hE!=0{c5=int32(uint32(c7)>>(uint(hD)%32))
c6=c6+28
hz=c8
Q=R
hA=hE
bE=hB
goto bq
}
*_i32(a,uint32(e)+4)=R
if 2<=uint32(R){goto bt
}
E:if c4!=0{goto bu
}
C:B= *_i32(a,uint32(b)+16)
T= *_i32(a,uint32(b)+8)
if T==0{goto bv
}
if T&1!=0{goto bw
}
ig=B
ih=T
bx:if T==1{V=B
W=T
goto q
}
U=ig+60
ii=ih
by:mS= *_i32(a,uint32(U-32))
if mS==0{goto F
}
ij=U-44
ik= *_i32(a,uint32(ij))
if ik&16!=0{goto F
}
*_i32(a,uint32(ij))=ik|16
F:mT= *_i32(a,uint32(U+12))
if mT==0{goto G
}
il= *_i32(a,uint32(U))
if il&16!=0{goto G
}
*_i32(a,uint32(U))=il|16
G:im=ii-2
if im!=0{U=U+88
ii=im
goto by
}
V=B
W=T
q:if aG&1!=0{goto bz
}
bA:iB=0
if W==iB{aq=V
bK=iB
goto H
}
m6= *_i32(a,uint32(b)+32)
kz=int64(*_i32(a,uint32(m6+br)+200))
t=V+40
iC=W
bB:x= *_i32(a,uint32(t-12))
if x!=0{goto bC
}
bD:iH=iC-1
if iH!=0{t=t+44
iC=iH
goto bB
}
nf= *_i32(a,uint32(b)+16)
ng= *_i32(a,uint32(b)+8)
aq=nf
bK=ng
H:if bK==0{goto e
}
dr=aq+bK*44
nh= *_i32(a,uint32(b)+32)
kH=int64(*_i32(a,uint32(nh+br)+200))
iI= *_i32(a,uint32(b)+24)
ds=aq
iJ=0
bE:ni= *_i32(a,uint32(ds+16))
bL=int32(uint32(ni)>>4)&1+iJ
iK=ds+44
if uint32(iK)<uint32(dr){ds=iK
iJ=bL
goto bE
}
if bL==0{goto e
}
if 17<=uint32(bL){goto bF
}
u=b+128
bG:aU=0
aV=aq
bH:nm=int32(*_u8(a,uint32(aV)+16))
if nm&16!=0{goto bI
}
C=aU
bJ:iO=aV+44
if uint32(iO)<uint32(dr){aU=C
aV=iO
goto bH
}
iP=u+C<<2-4
g=aq
bK:ar= *_i32(a,uint32(g)+16)
if ar&16!=0{goto f
}
iQ= *_i32(a,uint32(g)+12)
if iQ&2!=0{goto bL
}
bM:Y= *_i32(a,uint32(g)+32)
if C!=0{goto bN
}
bO:iT= *_i32(a,uint32(u))
ns= *_i32(a,uint32(iT)+40)
nt= *_i32(a,uint32(iT)+32)
kI=base.I64_extend_i32_s(Y-nt)*kH
*_i32(a,uint32(g)+40)=ns+base.I32_wrap_i64(int64(uint64(kI+kI>>63+32768)>>16))
aW=ar
g: *_i32(a,uint32(g)+16)=aW|32
f:i2=g+44
if uint32(i2)<uint32(dr){g=i2
goto bK
}
if u==b+128{goto e
}
Fn30730(m,iI,u)
a=m.M
nD=m.ExcPending
if nD!=0{goto a
}
e:i3= *_i32(a,uint32(b)+12)
if i3!=0{goto bP
}
bQ:jp= *_i32(a,uint32(b)+8)
if jp==0{goto bR
}
jq= *_i32(a,uint32(b)+28)
nO= *_i32(a,uint32(jq)+8)
nP= *_i32(a,uint32(jq)+4)
if cO!=0{goto bS
}
jr=64
bT:nQ= *_i32(a,uint32(b)+16)
bY=nQ+40
bZ=nP
dM=0
js=jp
bU:jt= *_i32(a,uint32(bY))
if cO!=0{goto bV
}
*_i32(a,uint32(bZ+4))=jt
bW:nR=int32(*_u8(a,uint32(bY-24)))
if nR&16!=0{goto bX
}
b0=js
bY:jv=dM+1
if uint32(jv)<uint32(b0){bY=bY+44
bZ=bZ+8
dM=jv
js=b0
goto bU
}
jw=b0
bZ:if bn==0{goto b0
}
ka=jw
b1:kb=1
kc=0
if aH&kb!=0{ai=ka
aG=kb
aH=kc
goto aT
}
a8=kc
d:F= *_i32(a,uint32(b)+24)
n6= *_i32(a,uint32(b)+100)
Fn30730(m,F,n6)
a=m.M
n7=m.ExcPending
if n7!=0{goto a
}
*_i32(a,uint32(b)+104)=0
*_i64(a,uint32(b)+96)=0
n8= *_i32(a,uint32(b)+88)
Fn30730(m,F,n8)
a=m.M
n9=m.ExcPending
if n9!=0{goto a
}
*_i32(a,uint32(b)+88)=0
oa= *_i32(a,uint32(b)+84)
Fn30730(m,F,oa)
a=m.M
ob=m.ExcPending
if ob!=0{goto a
}
kd=0
*_i32(a,uint32(b)+84)=kd
*_i32(a,uint32(b)+92)=kd
*_i64(a,uint32(b)+76)=0
oc= *_i32(a,uint32(b)+60)
Fn30730(m,F,oc)
a=m.M
od=m.ExcPending
if od!=0{goto a
}
*_i32(a,uint32(b)+64)=0
*_i64(a,uint32(b)+56)=0
oe= *_i32(a,uint32(b)+48)
Fn30730(m,F,oe)
a=m.M
of=m.ExcPending
if of!=0{goto a
}
*_i32(a,uint32(b)+48)=0
og= *_i32(a,uint32(b)+44)
Fn30730(m,F,og)
a=m.M
oh=m.ExcPending
if oh!=0{goto a
}
ke=0
*_i32(a,uint32(b)+44)=ke
*_i32(a,uint32(b)+52)=ke
*_i64(a,uint32(b)+36)=0
oi= *_i32(a,uint32(b)+16)
Fn30730(m,F,oi)
a=m.M
oj=m.ExcPending
if oj!=0{goto a
}
*_i32(a,uint32(b)+16)=0
ok= *_i32(a,uint32(b)+20)
Fn30730(m,F,ok)
a=m.M
ol=m.ExcPending
if ol!=0{goto a
}
dR=a8
x:m.G0=b+192
return dR
a:return 0
ab:lf= *_i32(a,uint32(l1)+12)
l=dY
aw=at
cg=at
b2:z=av+aw*44
*_i32(a,uint32(l))=z
d1=1
ch=int32(*_u16(a,uint32(lf+cg<<(uint(d1)%32))))
ci=ch+d1
ax=ci-aw
*_i32(a,uint32(l)+4)=ax
if ax!=0{goto b3
}
b4:ec=cg+1
if ec!=cf{l=l+8
aw=ci
cg=ec
goto b2
}
goto ac
b3: *_i32(a,uint32(z)+8)=l
d2=44
*_i32(a,uint32(z))=av+ci*d2-d2
if ax==1{cp=z
goto I
}
d3=(ch-aw)&3
if d3!=0{goto b5
}
cl=z
d8=ax
b6:if 4294967292<uint32(aw-ch){cp=cl
goto I
}
h=cl
d9=d8
b7: *_i32(a,uint32(h+52))=l
cm=h+44
*_i32(a,uint32(cm))=h
ea=4
*_i32(a,uint32(h+ea))=cm
*_i32(a,uint32(h+96))=l
cn=h+88
*_i32(a,uint32(cn))=cm
*_i32(a,uint32(h+48))=cn
*_i32(a,uint32(h+140))=l
co=h+132
*_i32(a,uint32(co))=cn
*_i32(a,uint32(h+92))=co
*_i32(a,uint32(h+184))=l
ba=h+176
*_i32(a,uint32(ba))=co
*_i32(a,uint32(h+136))=ba
eb=d9-ea
if 1<uint32(eb){h=ba
d9=eb
goto b7
}
cp=ba
I: *_i32(a,uint32(cp)+4)=z
goto b4
b5:cj=0
d4=ax
b8:a9=cj+z
*_i32(a,uint32(a9+52))=l
d5=44
d6=a9+d5
*_i32(a,uint32(d6))=a9
*_i32(a,uint32(a9+4))=d6
d7=d4-1
ck=cj+d5
if d3*44!=ck{cj=ck
d4=d7
goto b8
}
cl=ck+z
d8=d7
goto b6
ad:cq= *_i32(a,uint32(l1)+4)
I=av
bb=cq
cr=0
b9:ed=12
bc=I+ed
ee=0
*_i32(a,uint32(bc))=ee
lg= *_i32(a,uint32(l1)+8)
lh=int32(*_u8(a,uint32(lg+cr)))
ef=lh&1
eg=base.B2i32(ef==ee)
*_i32(a,uint32(bc))=eg
eh=4
li= *_i32(a,uint32(I+eh))
ei=44
lj=base.I32_div_s(li-av,ei)
ej= *_i32(a,uint32(bb+eh))
lk= *_i32(a,uint32(I))
ll=base.I32_div_s(lk-av,ei)
ek=cq+ll<<3
lm= *_i32(a,uint32(ek)+4)
ab=ej-lm
el=31
em=ab>>(uint(el)%32)
en=ab^em-em
eo= *_i32(a,uint32(bb))
ln= *_i32(a,uint32(ek))
ac=eo-ln
ep=ac>>(uint(el)%32)
eq=ac^ep-ep
if uint32(en*ed)<uint32(eq){goto ca
}
if uint32(en)<=uint32(eq*12){ay=0
goto J
}
if 0<=ab{goto cb
}
es=2
cc:ay=es
J: *_i32(a,uint32(I+20))=ay
et=cq+lj<<3
lo= *_i32(a,uint32(et)+4)
ad=lo-ej
eu=31
ev=ad>>(uint(eu)%32)
ew=ad^ev-ev
lp= *_i32(a,uint32(et))
ae=lp-eo
ex=ae>>(uint(eu)%32)
ey=ae^ex-ex
if uint32(ew*12)<uint32(ey){goto cd
}
if uint32(ew)<=uint32(ey*12){bd=0
goto K
}
if 0<=ad{goto ce
}
eA=2
cf:bd=eA
K: *_i32(a,uint32(I+24))=bd
if ef!=0{goto cg
}
eX=3
ch: *_i32(a,uint32(bc))=eX
L:eY=cr+1
lr= *_i32(a,uint32(b)+8)
if uint32(eY)<uint32(lr){I=I+44
bb=bb+8
cr=eY
goto b9
}
goto ae
ca:if 0<=ac{goto ci
}
er=4
cj:ay=er
goto J
ci:er=8
goto cj
cb:es=1
goto cc
cd:if 0<=ae{goto ck
}
ez=4
cl:bd=ez
goto K
ck:ez=8
goto cl
ce:eA=1
goto cf
cg:if ay!=bd{goto L
}
if ay!=0{goto cm
}
eB=31
eC=ae>>(uint(eB)%32)
be=ae^eC-eC
eD=ad>>(uint(eB)%32)
bf=ad^eD-eD
if uint32(be)<uint32(bf){goto cn
}
eE=bf
co:eF=3
if uint32(bf)<uint32(be){goto cp
}
eG=bf
cq:eH=31
eI=ac>>(uint(eH)%32)
bg=ac^eI-eI
eJ=ab>>(uint(eH)%32)
bh=ab^eJ-eJ
if uint32(bg)<uint32(bh){goto cr
}
eK=bh
cs:eL=3
if uint32(bh)<uint32(bg){goto ct
}
eM=bh
cu:eN=ac+ae
eO=31
eP=eN>>(uint(eO)%32)
bi=eN^eP-eP
eQ=ab+ad
eR=eQ>>(uint(eO)%32)
bj=eQ^eR-eR
if uint32(bi)<uint32(bj){goto cv
}
eS=bj
cw:eT=3
if uint32(bj)<uint32(bi){goto cx
}
eU=bj
cy:eV=int32(uint32(eS*eT)>>(uint(eT)%32))+eU
if base.B2i32(int32(uint32(eE*eF)>>(uint(eF)%32))+eG+(int32(uint32(eK*eL)>>(uint(eL)%32))+eM)-eV<int32(uint32(eV)>>4))==0{goto L
}
lq= *_i32(a,uint32(bc))
eW=lq
cz:eX=eW|2
goto ch
cm:eW=eg
goto cz
cn:eE=be
goto co
cp:eG=be
goto cq
cr:eK=bg
goto cs
ct:eM=bg
goto cu
cv:eS=bi
goto cw
cx:eU=bi
goto cy
af:b2=0-kg
goto ag
ah:cu=2147483647
goto am
ai:ki=0-kh
goto aj
ak:kk=0-kj
goto al
an:cw=cv-e2
goto ao
ap:e3=cv-cw
goto aq
ar:A=bk-cu
goto as
at:lw=base.I32_div_s(af,int32(-50))
bl=lw+af
goto au
av:ly= *_i32(a,uint32(c)+204)
if ah==ly{goto m
}
goto aw
ay:cx=e8
goto az
aA:lA= *_i32(a,uint32(c)+408)
if ah==lA{goto o
}
goto aB
aD:cy=ff
goto aE
aF:cz=bm
G=base.I64_extend_i32_s(A)
goto z
aI:aB=fl
goto n
aH:aB=fk
goto n
aJ:v=aB
fn=fm
cA:os=int64(*_i32(a,uint32(v+8)))
ks=G*os
b3=63
b4=32768
b5=16
ot=int64(uint64(ks+ks>>(uint(b3)%64)+b4)>>(uint(b5)%64))
*_u32(a,uint32(v+24))=uint32(ot)
fo=v+32
ou=int64(*_i32(a,uint32(v+12)))
kt=G*ou
*_i32(a,uint32(fo))=ah+base.I32_wrap_i64(int64(uint64(kt+kt>>(uint(b3)%64)+b4)>>(uint(b5)%64)))
ov=int64(*_i32(a,uint32(v+16)))
ku=G*ov
*_i32(a,uint32(v+28))=ah+base.I32_wrap_i64(int64(uint64(ku+ku>>(uint(b3)%64)+b4)>>(uint(b5)%64)))
ow=int64(*_i32(a,uint32(v+4)))
kv=G*ow
*_i32(a,uint32(v+20))=(32+base.I32_wrap_i64(int64(uint64(kv+kv>>(uint(b3)%64)+b4)>>(uint(b5)%64))))& -64
fp=fn-1
if fp!=0{v=fo
fn=fp
goto cA
}
goto aK
aN:ox= *_i64(a,uint32(aD-4))
*_i64(a,uint32(aC)+24)=ox
oy= *_i64(a,uint32(aD-12))
*_i64(a,uint32(aC)+16)=oy
goto aO
aR:fF=fC-1
if fF!=0{aF=aF+32
fC=fF
goto aQ
}
goto aS
aU:cB=0
*_i32(a,uint32(aj)+28)=cB
*_i32(a,uint32(aj)+16)=cB
fJ=aH&1
if fJ!=0{goto cB
}
fK=4
cC:lL= *_i32(a,uint32(bo+fK))
if fJ!=0{goto cD
}
fL=0
cE:lM= *_i32(a,uint32(bo+fL))
*_i32(a,uint32(aj)+36)=lM
*_i32(a,uint32(aj)+32)=lL
fM=aj+44
fN=bo+8
fO=ai-1
goto aV
cB:fK=cB
goto cC
cD:fL=4
goto cE
aX:fQ=K
goto aY
aZ:fR=4
goto a0
a1:fS=12
goto a2
a3:fT=8
goto a4
a5:lR= *_i32(a,uint32(b)+20)
cC=0
cF:fW=3
fX=lR+cC<<(uint(fW)%32)
lS= *_i32(a,uint32(fX)+4)
if uint32(fW)<=uint32(lS){goto cG
}
cH:f4=cC+1
if f4!=fV{cC=f4
goto cF
}
goto a6
cG:cD= *_i32(a,uint32(fX))
fY= *_i32(a,uint32(cD))
lT= *_i32(a,uint32(fY)+32)
cE=cD
cG=lT
cH=fY
L=cE
cF=cG
fZ=cH
cI:aI= *_i32(a,uint32(L)+4)
aJ= *_i32(a,uint32(L)+32)
if cF<aJ{goto cJ
}
cK:if aJ<cF{goto cL
}
cM:f0= *_i32(a,uint32(L)+16)
*_i32(a,uint32(L)+16)=f0|64
f1= *_i32(a,uint32(fZ)+36)
f2= *_i32(a,uint32(aI)+36)
if f1<f2{goto cN
}
if f1<=f2{goto r
}
f3=320
cO: *_i32(a,uint32(L)+16)=f3|f0
r:if aI!=cD{cE=aI
cG=aJ
cH=L
L=cE
cF=cG
fZ=cH
goto cI
}
goto cH
cJ:lU= *_i32(a,uint32(aI)+32)
if aJ<lU{goto r
}
goto cK
cL:lV= *_i32(a,uint32(aI)+32)
if lV<aJ{goto r
}
goto cM
cN:f3=192
goto cO
a7:lW= *_i32(a,uint32(e)+8)
cI=lW
f7=f6
cP:Fn31399(m,cI,f5,aG,b+8)
a=m.M
f8=f7-1
if f8!=0{cI=cI+28
f7=f8
goto cP
}
lX= *_i32(a,uint32(b)+32)
f9=lX
goto a8
a9:b6=0-ky
goto ba
bb:cM=2147483647
goto bc
bd:cN=cL-cM
goto be
bf:f=12
goto bg
bh:w=3
goto bi
bj:bs= *_i32(a,uint32(b)+8)
if bs==0{goto cQ
}
gc= *_i32(a,uint32(gb)+12)
if uint32(gc)<uint32(bs){goto cR
}
gd=bs
cS:bt=gb+28
bu=gd
bv=bs
ge=cJ
cT:gf= *_i32(a,uint32(bt))
if uint32(gf)<uint32(bv){goto cU
}
bw=bv
cV:if uint32(bu)<uint32(bw){goto cW
}
c3=bv
cX:hf=1
hg=ge-hf
if uint32(hf)<uint32(hg){bt=bt+16
bu=bw
bv=c3
ge=hg
goto cT
}
c4=c3
goto bk
cQ:lZ= *_i32(a,uint32(b)+16)
V=lZ
W=0
goto q
cR:gd=gc
goto cS
cU:bw=gf
goto cV
cW:l4= *_i32(a,uint32(b)+16)
gg=bt-12
gh=0
gi= *_i32(a,uint32(gg))
l5= *_i32(a,uint32(gg)+8)
ak= *_i32(a,uint32(e))
if ak==gh{goto M
}
gj= *_i32(a,uint32(e)+8)
gk=ak&3
if gk==0{goto cY
}
bx=gj
gl=gk
cZ: *_i32(a,uint32(bx+24))= -1
gm=bx+16
l6= *_i32(a,uint32(gm))
*_i32(a,uint32(gm))=l6& -5
gn=bx+28
gp=gl-1
if gp!=0{bx=gn
gl=gp
goto cZ
}
gq=gn
gr=ak& -4
c0:if uint32(ak)<4{goto M
}
o=gq
gs=gr
c1:by= -1
*_i32(a,uint32(o+24))=by
*_i32(a,uint32(o+52))=by
*_i32(a,uint32(o+80))=by
*_i32(a,uint32(o+108))=by
gt=o+16
l7= *_i32(a,uint32(gt))
bz= -5
*_i32(a,uint32(gt))=l7&bz
gu=o+44
l8= *_i32(a,uint32(gu))
*_i32(a,uint32(gu))=l8&bz
gv=o+72
l9= *_i32(a,uint32(gv))
*_i32(a,uint32(gv))=l9&bz
gw=o+100
ma= *_i32(a,uint32(gw))
*_i32(a,uint32(gw))=ma&bz
gx=gs-4
if gx!=0{o=o+112
gs=gx
goto c1
}
M:if gi==0{goto c2
}
gy=0
cP=gy
cQ=16
gz=gy
N=gh
gA=gi
bA=l5
c3:if cP==0{goto c4
}
cR=cP
cS=gz
gB=bA
c5:if cR&cS==0{O=N
goto s
}
mc= *_i32(a,uint32(e)+8)
cT=mc+cQ
gC= *_i32(a,uint32(cT))
if gC&4!=0{O=N
goto s
}
*_i32(a,uint32(cT))=gC|4
if uint32(ak)<=uint32(N){O=N
goto s
}
md= *_i32(a,uint32(e)+12)
*_i32(a,uint32(md+N<<2))=cT-16
O=N+1
s:gD=1
gE=gA-gD
if gE!=0{cP=int32(uint32(cR)>>(uint(gD)%32))
cQ=cQ+28
gz=cS
N=O
gA=gE
bA=gB
goto c3
}
*_i32(a,uint32(e)+4)=O
if 2<=uint32(O){goto c6
}
N:gM=bw-bu
if gM!=0{goto c7
}
c8:mr= *_i32(a,uint32(b)+8)
c3=mr
goto cX
cY:gq=gj
gr=ak
goto c0
c2: *_i32(a,uint32(e)+4)=0
goto N
c4:mb=int32(*_u8(a,uint32(bA)))
cR=128
cS=mb
gB=bA+1
goto c5
c6:gF= *_i32(a,uint32(e)+12)
cU=gF
aK=1
c9:gG= *_i32(a,uint32(gF+aK<<2))
me= *_i32(a,uint32(gG))
aL=cU
gH=aK-1
da:gI= *_i32(a,uint32(aL))
mf= *_i32(a,uint32(gI))
if me<=mf{goto db
}
dc:gL=aK+1
if gL!=O{cU=cU+4
aK=gL
goto c9
}
goto N
db: *_i32(a,uint32(aL))=gG
gJ=4
*_i32(a,uint32(aL+gJ))=gI
gK=gH-1
if uint32(gK)<uint32(aK){aL=aL-gJ
gH=gK
goto da
}
goto dc
c7:p= *_i32(a,uint32(e)+4)
aM= *_i32(a,uint32(e)+12)
mg=base.B2i32(w==12)
if w==12{goto dd
}
gN=128
de:if w==12{goto df
}
gO=256
dg:i=l4+bu*44
gP=gM
dh:P= *_i32(a,uint32(i)+16)
if P&16!=0{goto b
}
al= *_i32(a,uint32(i)+32)
mh= *_i32(a,uint32(i)+24)
mi= *_i32(a,uint32(i)+20)
gQ=(mh|mi)&w
if gQ&10!=0{goto di
}
if gQ!=0{goto dj
}
if P&64==0{goto b
}
if P&gO!=0{goto dk
}
if P&gN==0{goto h
}
if p==0{goto h
}
cZ=aM
g5=p
dl:c0= *_i32(a,uint32(cZ))
mn= *_i32(a,uint32(c0))
mo= *_i32(a,uint32(c0)+4)
g6=al-(mn+mo)
g7=0
if base.B2i32(g6<f)&base.B2i32(g7-g6<f)==g7{goto dm
}
g9=c0
ha=1040
dn: *_i32(a,uint32(i)+28)=g9
*_i32(a,uint32(i)+16)=ha|P
h:mp= *_i32(a,uint32(i)+28)
if mp!=0{goto b
}
if p==0{goto b
}
c1=aM
hb=p
do:c2= *_i32(a,uint32(c1))
hc= *_i32(a,uint32(c2))
if al<hc{goto O
}
mq= *_i32(a,uint32(c2)+4)
if mq+hc<al{goto O
}
*_i32(a,uint32(i)+28)=c2
b:he=gP-1
if he!=0{i=i+44
gP=he
goto dh
}
goto c8
dd:gN=256
goto de
df:gO=128
goto dg
di:if p==0{goto b
}
cV=aM
gR=p
dp:gS= *_i32(a,uint32(cV))
mj= *_i32(a,uint32(gS))
gT=al-mj
gU=0
if base.B2i32(gT<f)&base.B2i32(gU-gT<f)!=gU{*_i32(a,uint32(i)+28)=gS
*_i32(a,uint32(i)+16)=P|528
goto b
}
gV=gR-1
if gV!=0{cV=cV+4
gR=gV
goto dp
}
goto b
dj:if p==0{goto b
}
cW=aM
gW=p
dq:cX= *_i32(a,uint32(cW))
mk= *_i32(a,uint32(cX))
ml= *_i32(a,uint32(cX)+4)
gX=al-(mk+ml)
gY=0
if base.B2i32(gX<f)&base.B2i32(gY-gX<f)!=gY{*_i32(a,uint32(i)+28)=cX
*_i32(a,uint32(i)+16)=P|1040
goto b
}
gZ=gW-1
if gZ!=0{cW=cW+4
gW=gZ
goto dq
}
goto b
dk:if p==0{goto b
}
cY=aM
g0=p
dr:g1= *_i32(a,uint32(cY))
mm= *_i32(a,uint32(g1))
g2=al-mm
g3=0
if base.B2i32(g2<f)&base.B2i32(g3-g2<f)!=g3{g9=g1
ha=528
goto dn
}
g4=g0-1
if g4!=0{cY=cY+4
g0=g4
goto dr
}
goto h
dm:g8=g5-1
if g8!=0{cZ=cZ+4
g5=g8
goto dl
}
goto h
O:hd=hb-1
if hd!=0{c1=c1+4
hb=hd
goto do
}
goto b
bl:hq=hk
hr=am
goto bn
bp: *_i32(a,uint32(e)+4)=0
goto E
br:mB=int32(*_u8(a,uint32(bE)))
c7=128
c8=mB
hB=bE+1
goto bs
bt:hF= *_i32(a,uint32(e)+12)
da=hF
aN=1
ds:hG= *_i32(a,uint32(hF+aN<<2))
mE= *_i32(a,uint32(hG))
aO=da
hH=aN-1
dt:hI= *_i32(a,uint32(aO))
mF= *_i32(a,uint32(hI))
if mE<=mF{goto du
}
dv:hL=aN+1
if hL!=R{da=da+4
aN=hL
goto ds
}
goto E
du: *_i32(a,uint32(aO))=hG
hJ=4
*_i32(a,uint32(aO+hJ))=hI
hK=hH-1
if uint32(hK)<uint32(aN){aO=aO-hJ
hH=hK
goto dt
}
goto dv
bu:r= *_i32(a,uint32(e)+4)
aP= *_i32(a,uint32(e)+12)
mG=base.B2i32(w==12)
if w==12{goto dw
}
hM=128
dx:if w==12{goto dy
}
hN=256
dz:j=mt
hO=c4
dA:S= *_i32(a,uint32(j)+16)
if S&16!=0{goto c
}
an= *_i32(a,uint32(j)+32)
mH= *_i32(a,uint32(j)+24)
mI= *_i32(a,uint32(j)+20)
hP=(mH|mI)&w
if hP&10!=0{goto dB
}
if hP!=0{goto dC
}
if S&64==0{goto c
}
if S&hN!=0{goto dD
}
if S&hM==0{goto i
}
if r==0{goto i
}
df=aP
h4=r
dE:dg= *_i32(a,uint32(df))
mN= *_i32(a,uint32(dg))
mO= *_i32(a,uint32(dg)+4)
h5=an-(mN+mO)
h6=0
if base.B2i32(h5<f)&base.B2i32(h6-h5<f)==h6{goto dF
}
h8=dg
h9=1040
dG: *_i32(a,uint32(j)+28)=h8
*_i32(a,uint32(j)+16)=h9|S
i:mP= *_i32(a,uint32(j)+28)
if mP!=0{goto c
}
if r==0{goto c
}
dh=aP
ia=r
dH:di= *_i32(a,uint32(dh))
ib= *_i32(a,uint32(di))
if an<ib{goto P
}
mQ= *_i32(a,uint32(di)+4)
if mQ+ib<an{goto P
}
*_i32(a,uint32(j)+28)=di
c:id=hO-1
if id!=0{j=j+44
hO=id
goto dA
}
goto C
dw:hM=256
goto dx
dy:hN=128
goto dz
dB:if r==0{goto c
}
db=aP
hQ=r
dI:hR= *_i32(a,uint32(db))
mJ= *_i32(a,uint32(hR))
hS=an-mJ
hT=0
if base.B2i32(hS<f)&base.B2i32(hT-hS<f)!=hT{*_i32(a,uint32(j)+28)=hR
*_i32(a,uint32(j)+16)=S|528
goto c
}
hU=hQ-1
if hU!=0{db=db+4
hQ=hU
goto dI
}
goto c
dC:if r==0{goto c
}
dc=aP
hV=r
dJ:dd= *_i32(a,uint32(dc))
mK= *_i32(a,uint32(dd))
mL= *_i32(a,uint32(dd)+4)
hW=an-(mK+mL)
hX=0
if base.B2i32(hW<f)&base.B2i32(hX-hW<f)!=hX{*_i32(a,uint32(j)+28)=dd
*_i32(a,uint32(j)+16)=S|1040
goto c
}
hY=hV-1
if hY!=0{dc=dc+4
hV=hY
goto dJ
}
goto c
dD:if r==0{goto c
}
de=aP
hZ=r
dK:h0= *_i32(a,uint32(de))
mM= *_i32(a,uint32(h0))
h1=an-mM
h2=0
if base.B2i32(h1<f)&base.B2i32(h2-h1<f)!=h2{h8=h0
h9=528
goto dG
}
h3=hZ-1
if h3!=0{de=de+4
hZ=h3
goto dK
}
goto i
dF:h7=h4-1
if h7!=0{df=df+4
h4=h7
goto dE
}
goto i
P:ic=ia-1
if ic!=0{dh=dh+4
ia=ic
goto dH
}
goto c
bv:V=B
W=0
goto q
bw:mR= *_i32(a,uint32(B)+28)
if mR==0{goto Q
}
ie= *_i32(a,uint32(B)+16)
if ie&16!=0{goto Q
}
*_i32(a,uint32(B)+16)=ie|16
Q:ig=B+44
ih=T-1
goto bx
bz:in=0
if W==in{aq=V
bK=in
goto H
}
s=V
io=W
dL:mU=int32(*_u8(a,uint32(s)+20))
if mU&12==0{goto dM
}
dN:dj= *_i32(a,uint32(s)+16)
if dj&16!=0{goto j
}
bF= *_i32(a,uint32(s)+32)
ip= *_i32(a,uint32(l2)+412)
if ip==0{dk=dj
goto R
}
iq= *_i32(a,uint32(l2)+2488)
aQ=l2+440
ir=ip
aR=dj
dO:mW= *_i32(a,uint32(aQ-12))
is=bF-mW
if is<0-iq{dk=aR
goto R
}
mX= *_i32(a,uint32(aQ-16))
if mX+iq<bF{bG=aR
goto S
}
mY=int32(*_u8(a,uint32(l2)+2492))
if mY==0{goto dP
}
dQ:m0= *_i32(a,uint32(aQ))
*_i32(a,uint32(s)+40)=m0
it=aR|48
*_i32(a,uint32(s)+16)=it
bG=it
S:iu=ir-1
if iu!=0{aQ=aQ+32
ir=iu
aR=bG
goto dO
}
dk=bG
R:dl= *_i32(a,uint32(l2)+928)
if dl==0{goto j
}
iv= *_i32(a,uint32(l2)+2488)
aS=l2+928+dl<<5
iw=dl
bH=dk
dR:m1= *_i32(a,uint32(aS-20))
ix=m1-bF
if ix<0-iv{goto j
}
m2= *_i32(a,uint32(aS-16))
if bF<m2-iv{dm=bH
goto T
}
m3=int32(*_u8(a,uint32(l2)+2492))
if m3==0{goto dS
}
dT:m5= *_i32(a,uint32(aS))
*_i32(a,uint32(s)+40)=m5
iy=bH|48
*_i32(a,uint32(s)+16)=iy
dm=iy
T:iz=iw-1
if iz!=0{aS=aS-32
iw=iz
bH=dm
goto dR
}
j:iA=io-1
if iA!=0{s=s+44
io=iA
goto dL
}
goto bA
dM:mV=int32(*_u8(a,uint32(s)+24))
if mV&12==0{goto j
}
goto dN
dP:mZ= *_i32(a,uint32(l2)+2484)
if mZ<is{bG=aR
goto S
}
goto dQ
dS:m4= *_i32(a,uint32(l2)+2484)
if m4<=ix{dm=bH
goto T
}
goto dT
bC:dn=t-24
ao= *_i32(a,uint32(dn))
if ao&512!=0{goto dU
}
if ao&1024!=0{goto dV
}
na= *_i32(a,uint32(t-8))
nb= *_i32(a,uint32(x))
X=na-nb
if X<=0{goto dW
}
bI= *_i32(a,uint32(x)+12)
iD= *_i32(a,uint32(x)+8)
ap= *_i32(a,uint32(x)+4)
if ap<=X{goto dX
}
bJ=0
kC=base.I64_extend_i32_s(ap)
nd=base.B2i32(ap<bJ)
if ap<bJ{goto dY
}
b7=kC
dZ:if b7==0{goto d0
}
kD=base.I64_extend_i32_s(bI)
if bI<0{goto d1
}
kE=kD
d2:kF=base.I64_extend_i32_s(X)
if X<0{goto d3
}
kG=kF
d4:oC=base.I64_div_u_s(kE*kG+int64(uint64(b7)>>1),b7)
do=base.I32_wrap_i64(oC)
d5:dp=0
iE=X>>31|1
if bI<dp{goto d6
}
dq=iE
d7:if ap<bJ{goto d8
}
iF=dq
d9:if iF<0{goto ea
}
iG=do
eb: *_i32(a,uint32(t))=iG+iD
ne= *_i32(a,uint32(dn))
aT=ne
k: *_i32(a,uint32(dn))=aT|32
goto bD
dU:m7= *_i32(a,uint32(x)+8)
*_i32(a,uint32(t))=m7
aT=ao
goto k
dV:m8= *_i32(a,uint32(x)+12)
m9= *_i32(a,uint32(x)+8)
*_i32(a,uint32(t))=m8+m9
aT=ao
goto k
dW:nc= *_i32(a,uint32(x)+8)
kA=base.I64_extend_i32_s(X)*kz
*_i32(a,uint32(t))=nc+base.I32_wrap_i64(int64(uint64(kA+kA>>63+32768)>>16))
aT=ao
goto k
dX:kB=base.I64_extend_i32_u(X-ap)*kz
*_i32(a,uint32(t))=base.I32_wrap_i64(int64(uint64(kB+kB>>63+32768)>>16))+(iD+bI)
aT=ao
goto k
dY:b7=0-kC
goto dZ
d0:do=2147483647
goto d5
d1:kE=0-kD
goto d2
d3:kG=0-kF
goto d4
d6:dq=dp-iE
goto d7
d8:iF=dp-dq
goto d9
ea:iG=bJ-do
goto eb
bF:iL=0
nj=Fn30786(m,iI,4,iL,bL,iL,b+124)
a=m.M
nk=m.ExcPending
if nk!=0{goto a
}
nl= *_i32(a,uint32(b)+124)
if nl!=0{goto e
}
u=nj
goto bG
bI:iM=u+aU<<2
if aU==0{goto ec
}
nn= *_i32(a,uint32(aV)+32)
bM=iM
ed:bN=bM-4
iN= *_i32(a,uint32(bN))
no= *_i32(a,uint32(iN)+32)
if no<=nn{goto ee
}
*_i32(a,uint32(bM))=iN
if uint32(u)<uint32(bN){bM=bN
goto ed
}
dt=bN
U: *_i32(a,uint32(dt))=aV
C=aU+1
goto bJ
ec:dt=iM
goto U
ee:dt=bM
goto U
bL:iR= *_i32(a,uint32(g)+20)
if iR==0{goto f
}
if ar&64==0{goto f
}
np= *_i32(a,uint32(g)+24)
if iR!=np{goto f
}
*_i32(a,uint32(g)+12)=iQ& -3
goto bM
V:dv= *_i32(a,uint32(u+iU<<2-4))
dw=iP
dx=C
ef:nu= *_i32(a,uint32(dw))
nv= *_i32(a,uint32(nu)+32)
if nv<Y{dy=dx
goto eg
}
iV=dx-1
if iV!=0{dw=dw-4
dx=iV
goto ef
}
dy=0
eg:if dy==C{goto eh
}
dz= *_i32(a,uint32(dv)+32)
if dz==Y{goto ei
}
dA= *_i32(a,uint32(u+dy<<2))
iX= *_i32(a,uint32(dA)+32)
if iX==Y{goto ej
}
dB=Y-dz
nA= *_i32(a,uint32(dA)+40)
iY= *_i32(a,uint32(dv)+40)
dC=nA-iY
bP=iX-dz
bQ=0
kK=base.I64_extend_i32_s(bP)
nB=base.B2i32(bP<bQ)
if bP<bQ{goto ek
}
b8=kK
el:if b8==0{goto em
}
kL=base.I64_extend_i32_s(dC)
if dC<0{goto en
}
kM=kL
eo:kN=base.I64_extend_i32_s(dB)
if dB<0{goto ep
}
kO=kN
eq:oD=base.I64_div_u_s(kM*kO+int64(uint64(b8)>>1),b8)
dD=base.I32_wrap_i64(oD)
er:dE=0
iZ=dB>>31|1
if dC<dE{goto es
}
dF=iZ
et:if bP<bQ{goto eu
}
i0=dF
ev:if i0<0{goto ew
}
i1=dD
ex: *_i32(a,uint32(g)+40)=i1+iY
nC= *_i32(a,uint32(g)+16)
aW=nC
goto g
bN:du=u
bO=0
ey:nq= *_i32(a,uint32(du))
nr= *_i32(a,uint32(nq)+32)
if Y<nr{goto ez
}
iS=bO+1
if C!=iS{du=du+4
bO=iS
goto ey
}
iU=C
goto V
ez:if bO!=0{iU=bO
goto V
}
goto bO
eh:iW= *_i32(a,uint32(iP))
nw= *_i32(a,uint32(iW)+40)
nx= *_i32(a,uint32(iW)+32)
kJ=base.I64_extend_i32_s(Y-nx)*kH
*_i32(a,uint32(g)+40)=nw+base.I32_wrap_i64(int64(uint64(kJ+kJ>>63+32768)>>16))
aW=ar
goto g
ei:ny= *_i32(a,uint32(dv)+40)
*_i32(a,uint32(g)+40)=ny
aW=ar
goto g
ej:nz= *_i32(a,uint32(dA)+40)
*_i32(a,uint32(g)+40)=nz
aW=ar
goto g
ek:b8=0-kK
goto el
em:dD=2147483647
goto er
en:kM=0-kL
goto eo
ep:kO=0-kN
goto eq
es:dF=dE-iZ
goto et
eu:i0=dE-dF
goto ev
ew:i1=bQ-dD
goto ex
bP:nE= *_i32(a,uint32(b)+32)
i4=nE+br
b9=int64(*_i32(a,uint32(i4)+200))
nF= *_i32(a,uint32(i4)+204)
nG= *_i32(a,uint32(b)+20)
aX=nF
bR=nG
i5=i3
eA:i6= *_i32(a,uint32(bR)+4)
if i6==0{bX=aX
goto t
}
dG= *_i32(a,uint32(bR))
i7=dG+i6*44
i8=0
bS=dG
i9=i8
bT=i8
eB:if bT!=0{goto eC
}
ja=bS
eD:nH= *_i32(a,uint32(bS+16))
jb=nH&32
if jb!=0{goto eE
}
D=bT
eF:dH=int32(uint32(jb)>>5)+i9
jc=bS+44
if uint32(jc)<uint32(i7){bS=jc
i9=dH
bT=D
goto eB
}
if uint32(dH)<2{goto eG
}
Z=D
W:aZ= *_i32(a,uint32(Z)+4)
if aZ==D{bX=aX
goto t
}
nJ=int32(*_u8(a,uint32(aZ)+16))
if nJ&32!=0{Z=aZ
goto W
}
je=aZ
eH:E= *_i32(a,uint32(je)+4)
nK=int32(*_u8(a,uint32(E)+16))
if nK&32==0{je=E
goto eH
}
bU= *_i32(a,uint32(Z)+32)
bV= *_i32(a,uint32(E)+32)
if bU<=bV{goto eI
}
jf=bV
aa=bU-bV
jg=E
jh=Z
eJ:ji= *_i32(a,uint32(jh)+40)
jj= *_i32(a,uint32(jg)+40)
if aa==0{goto eK
}
dJ=ji-jj
dK=0
kR=base.I64_extend_i32_s(aa)
nL=base.B2i32(aa<dK)
if aa<dK{goto eL
}
ca=kR
eM:if ca==0{goto eN
}
kS=base.I64_extend_i32_s(dJ)
if dJ<0{goto eO
}
kT=kS
eP:oG=base.I64_div_u_s(kT<<16+int64(uint64(ca)>>1),ca)
dL=base.I32_wrap_i64(oG)
eQ:if base.B2i32(dJ<0)^nL!=0{goto eR
}
jk=dL
eS:nM= *_i32(a,uint32(Z)+4)
jl=nM
kU=base.I64_extend_i32_s(jk)
eT:bW=jl
eU:nN= *_i32(a,uint32(bW)+32)
a0=nN-jf
if a0<=0{goto eV
}
if aa<=a0{goto eW
}
kV=kU*base.I64_extend_i32_u(a0)
eX:dT=kV
jm=jj
eY: *_i32(a,uint32(bW)+40)=jm+base.I32_wrap_i64(int64(uint64(dT+dT>>63+32768)>>16))
jn= *_i32(a,uint32(bW)+4)
if jn!=E{bW=jn
goto eU
}
if D!=E{Z=E
goto W
}
bX=aX
t:jo=i5-1
if jo!=0{aX=bX
bR=bR+8
i5=jo
goto eA
}
goto bQ
eC:ja=bT
goto eD
eE:D=ja
goto eF
eG:if dH==1{goto eZ
}
dI=aX
e0:aY=dG
e1:if aY!=D{goto e2
}
e3:jd=aY+44
if uint32(jd)<uint32(i7){aY=jd
goto e1
}
bX=dI
goto t
eZ:nI= *_i32(a,uint32(D)+40)
oE=int64(*_i32(a,uint32(D)+32))
kP=oE*b9
dI=nI-base.I32_wrap_i64(int64(uint64(kP+kP>>63+32768)>>16))
goto e0
e2:oF=int64(*_i32(a,uint32(aY+32)))
kQ=oF*b9
*_i32(a,uint32(aY+40))=dI+base.I32_wrap_i64(int64(uint64(kQ+kQ>>63+32768)>>16))
goto e3
eI:jf=bU
aa=bV-bU
jg=Z
jh=E
goto eJ
eK:jl=aZ
kU=65536
goto eT
eL:ca=0-kR
goto eM
eN:dL=2147483647
goto eQ
eO:kT=0-kS
goto eP
eR:jk=dK-dL
goto eS
eV:kV=base.I64_extend_i32_s(a0)*b9
goto eX
eW:dT=base.I64_extend_i32_u(a0-aa)*b9
jm=ji
goto eY
bR:jw=0
goto bZ
bS:jr=32
goto bT
bV: *_i32(a,uint32(bZ))=jt
goto bW
bX:ju=dM+nO
nS=int32(*_u8(a,uint32(ju)))
nT=nS|jr
*_u8(a,uint32(ju))=uint8(nT)
nU= *_i32(a,uint32(b)+8)
b0=nU
goto bY
b0:d= *_i32(a,uint32(b)+32)
as=0
nV= *_i32(a,uint32(d)+200)
if nV==af{goto e4
}
e5: *_i32(a,uint32(d)+204)=as
*_i32(a,uint32(d)+200)=af
jx= *_i32(a,uint32(d)+4)
if jx==0{goto u
}
kW=base.I64_extend_i32_s(af)
oH=int64(*_i32(a,uint32(d)+8))
kX=kW*oH
jy=base.I32_wrap_i64(int64(uint64(kX+kX>>63+32768)>>16))
*_i32(a,uint32(d)+12)=jy
*_i32(a,uint32(d)+16)=(jy+32)& -64
jz=jx-1
if jz==0{goto u
}
a1=d+20
jA=jz
e6:jB= *_i32(a,uint32(d)+12)
oI=int64(*_i32(a,uint32(a1)))
kY=oI*kW
jC=base.I32_wrap_i64(int64(uint64(kY+kY>>63+32768)>>16))
if uint32(jC-jB+127)<255{goto e7
}
dN=jC
e8: *_i32(a,uint32(a1+4))=dN
*_i32(a,uint32(a1+8))=(dN+32)& -64
jD=jA-1
if jD!=0{a1=a1+12
jA=jD
goto e6
}
u:nX= *_i32(a,uint32(d)+404)
if nX==k{goto e9
}
fa: *_i32(a,uint32(d)+408)=as
*_i32(a,uint32(d)+404)=k
jE= *_i32(a,uint32(d)+208)
if jE==0{goto X
}
kZ=base.I64_extend_i32_s(k)
oJ=int64(*_i32(a,uint32(d)+212))
k0=kZ*oJ
jF=base.I32_wrap_i64(int64(uint64(k0+k0>>63+32768)>>16))
*_i32(a,uint32(d)+216)=jF
*_i32(a,uint32(d)+220)=(jF+32)& -64
jG=jE-1
if jG==0{goto X
}
a2=d+224
jH=jG
fb:jI= *_i32(a,uint32(d)+216)
oK=int64(*_i32(a,uint32(a2)))
k1=oK*kZ
jJ=base.I32_wrap_i64(int64(uint64(k1+k1>>63+32768)>>16))
if uint32(jJ-jI+127)<255{goto fc
}
dO=jJ
fd: *_i32(a,uint32(a2+4))=dO
*_i32(a,uint32(a2+8))=(dO+32)& -64
jK=jH-1
if jK!=0{a2=a2+12
jH=jK
goto fb
}
X:nZ= *_i32(a,uint32(d)+2476)
*_u8(a,uint32(d)+2492)=uint8(base.B2i32(k<nZ))
b1= *_i32(a,uint32(d)+2480)
if b1<=0{goto fe
}
dU=base.I64_extend_i32_s(k)
k2=dU*base.I64_extend_i32_u(b1)
if base.I32_wrap_i64(int64(uint64(k2+k2>>63+32768)>>16))<33{dP=b1
H=dU
goto Y
}
n0=base.I32_div_s(int32(2097152),k)
dP=n0
H=dU
Y:jL=d+412
*_i32(a,uint32(d)+2484)=dP
jM=d+1960
jN=d+928
jO=d+1444
dQ=0
ff:switch dQ{case 0:a3=jL
goto v
case 1:goto fg
case 2:goto fh
default:}
a3=jM
v:jP= *_i32(a,uint32(a3))
if jP!=0{goto fi
}
fj:jT=dQ+1
if jT!=4{dQ=jT
goto ff
}
jU= *_i32(a,uint32(jL))
if jU==0{goto Z
}
jV= *_i32(a,uint32(jO))
if jV==0{goto Z
}
jW=jU
a4=d+416
fk:n1= *_i32(a,uint32(a4))
a5=d+1476
jX=jV
fl:n2= *_i32(a,uint32(a5-28))
jY=n1-n2
jZ=jY>>31
k7=H*base.I64_extend_i32_u(jY^jZ-jZ)
if base.I32_wrap_i64(int64(uint64(k7+k7>>63+32768)>>16))<=63{goto fm
}
j0=jX-1
if j0!=0{a5=a5+32
jX=j0
goto fl
}
fn:j1=jW-1
if j1!=0{jW=j1
a4=a4+32
goto fk
}
Z:j2= *_i32(a,uint32(jN))
if j2==0{goto w
}
j3= *_i32(a,uint32(jM))
if j3==0{goto w
}
j4=j2
a6=d+932
fo:n3= *_i32(a,uint32(a6))
a7=d+1992
j5=j3
fp:n4= *_i32(a,uint32(a7-28))
j6=n3-n4
j7=j6>>31
k8=H*base.I64_extend_i32_u(j6^j7-j7)
if 64<=base.I32_wrap_i64(int64(uint64(k8+k8>>63+32768)>>16)){goto fq
}
oS= *_i64(a,uint32(a7-4))
*_i64(a,uint32(a6)+24)=oS
oT= *_i64(a,uint32(a7-12))
*_i64(a,uint32(a6)+16)=oT
aa:j9=j4-1
if j9!=0{j4=j9
a6=a6+32
goto fo
}
w:n5= *_i32(a,uint32(b)+8)
ka=n5
goto b1
e4:nW= *_i32(a,uint32(d)+204)
if as==nW{goto u
}
goto e5
e7:dN=jB
goto e8
e9:nY= *_i32(a,uint32(d)+408)
if as==nY{goto w
}
goto fa
fc:dO=jI
goto fd
fe:dP=b1
H=base.I64_extend_i32_s(k)
goto Y
fh:a3=jO
goto v
fg:a3=jN
goto v
fi:y=a3
jQ=jP
fr:oL=int64(*_i32(a,uint32(y+8)))
k3=H*oL
cb=63
cc=32768
cd=16
oM=int64(uint64(k3+k3>>(uint(cb)%64)+cc)>>(uint(cd)%64))
*_u32(a,uint32(y+24))=uint32(oM)
jR=y+32
oN=int64(*_i32(a,uint32(y+12)))
k4=H*oN
*_i32(a,uint32(jR))=as+base.I32_wrap_i64(int64(uint64(k4+k4>>(uint(cb)%64)+cc)>>(uint(cd)%64)))
oO=int64(*_i32(a,uint32(y+16)))
k5=H*oO
*_i32(a,uint32(y+28))=as+base.I32_wrap_i64(int64(uint64(k5+k5>>(uint(cb)%64)+cc)>>(uint(cd)%64)))
oP=int64(*_i32(a,uint32(y+4)))
k6=H*oP
*_i32(a,uint32(y+20))=(32+base.I32_wrap_i64(int64(uint64(k6+k6>>(uint(cb)%64)+cc)>>(uint(cd)%64))))& -64
jS=jQ-1
if jS!=0{y=jR
jQ=jS
goto fr
}
goto fj
fm:oQ= *_i64(a,uint32(a5-4))
*_i64(a,uint32(a4)+24)=oQ
oR= *_i64(a,uint32(a5-12))
*_i64(a,uint32(a4)+16)=oR
goto fn
fq:j8=j5-1
if j8!=0{a7=a7+32
j5=j8
goto fp
}
goto aa
goto aa
}
func Fn33302(m*base.Module,l0 int32)int32{a:=m.M
var aN,ig,ih,ii,h,ij,bT,ik,o,il,im,d5,in,io,n,ip int32
var bU,d6,iq,d7,d8,ir,is,k,it,e,bV,iu,iv,bW,iw,i int32
var ix,iy,iz,iA,iB,iC,iD,d9,iE,iF,iG,bX,iH,l,iI,iJ int32
var iK,iL,iM,iN,ea,bY,iO,iP,iQ,eb,iR,C,ec,iS,iT,iU int32
var iV,iW,iX,iY,ed,iZ,i0,i1,ee,p,aO,i2,A,i3,i4,i5 int32
var bZ,i6,i7,i8,D,i9,ja,jb,s,jc,jd,je,jf,ef,jg,jh int32
var ji,jj,am,jk,jl,eg,jm,jn,jo,jp,jq,jr,Q,js,F,G int32
var H,jt,ju,aP,R,an,aQ,t,aR,u,aS,q,aT,aU,aV,I int32
var v,aW,aX,aY,aZ,a0,b0,a1,jv,jw,a2,eh,jx,jy,ei,ej int32
var a3,b1,ek,S,ao,el,a4,b2,em,en,b3,b4,eo,ep,eq,b5 int32
var b6,er,es,a5,ap,jz,a6,b7,a7,J,et,eu,b8,b9,ca,ev int32
var x,V,cb,W,y,T,ew,ex,ey,K,ez,aq,eA,eB,eC,cc int32
var eD,cd,eE,ce,jA,jB,jC,ar,jD,eF,eG,eH,jE,eI,cf,eJ int32
var eK,eL,eM,jF,eN,cg,eO,ch,eP,ci,cj,eQ,eR,ck,eS,jG int32
var jH,eT,cl,cm,jI,jJ,cn,jK,eU,eV,jL,eW,co,as,a8,cp int32
var cq,eX,eY,jM,a9,ba,cr,cs,eZ,e0,jN,e1,e2,e3,jO,ct int32
var cu,e4,cv,e5,e6,e7,e8,e9,fa,fb,fc,at,fd,fe,cw,ff int32
var cx,fg,cy,jP,jQ,jR,au,fh,jS,jT,fi,cz,fj,fk,fl,fm int32
var fn,fo,cA,fp,fq,fr,fs,jU,jV,bb,bc,jW,jX,cB,cC,jY int32
var jZ,ft,bd,fu,fv,cD,fw,fx,fy,j0,j1,be,j2,fz,cE,cF int32
var fA,bf,fB,fC,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM,cG,fN int32
var fO,fP,fQ,fR,fS,fT,fU,cH,fV,fW,fX,fY,j3,j4,cI,j5 int32
var fZ,f0,j6,f1,cJ,av,bg,cK,cL,f2,f3,j7,bh,bi,cM,cN int32
var f4,f5,j8,f6,f7,f8,j9,cO,cP,f9,cQ,ga,gb,gc,gd,ge int32
var gf,gg,gh,cR,ka,gi,gj,kb,gk,cS,aw,bj,cT,cU,gl,gm int32
var kc,bk,bl,cV,cW,gn,gp,kd,gq,gr,gs,ke,cX,cY,gt,cZ int32
var gu,gv,gw,gx,gy,gz,gA,gB,c0,gC,gD,gE,gF,gG,ax,ay int32
var az,bm,bn,aA,bo,c1,bp,c2,c3,gH,c4,gI,c5,gJ,c6,c7 int32
var c8,gK,gL,c9,da,db,dc,dd,de,gM,kf,bq,X,f,g,Y int32
var E,Z,aa,ab,ac,br,bs,bt,bu,ad,ae,kg,kh,j,B,ki int32
var df,kj,bv,gN,gO,aB,kk,kl,km,kn,ko,kp,gP,gQ,c,gR int32
var kq,kr,ks,gS,kt,ku,gT,kv,kw,kx,gU,bw,ky,gV,kz,gW int32
var dg,kA,kB,kC,kD,dh,di,kE,kF,kG,kH,dj,gX,dk,gY,kI int32
var kJ,kK,kL,kM,kN,gZ,kO,g0,kP,kQ,bx,kR,kS,kT,g1,dl int32
var dm,g2,g3,g4,kU,kV,kW,kX,kY,kZ,by,k0,g5,k1,g6,dn int32
var k2,k3,k4,k5,do,dp,k6,k7,k8,k9,dq,g7,la,lb,lc,ld int32
var le,lf,lg,lh,li,aC,lj,g8,lk,ll,lm,L,ln,lo,lp,lq int32
var lr,dr,ls,N,lt,g9,lu,lv,lw,lx,ly,lz,lA,lB,lC,ds int32
var lD,lE,lF,lG,lH,lI,lJ,O,lK,lL,lM,lN,lO,aD,lP,b int32
var lQ,lR,ha,lS,dt,hb,lT,lU,lV,hc,lW,lX,hd,lY,lZ,l1 int32
var he,bz,l2,hf,l3,hg,du,l4,l5,l6,l7,dv,dw,l8,l9,ma int32
var mb,dx,hh,d,w,mc,aE,md,hi,me,mf,mg,mh,mi,mj,aF int32
var mk,hj,ml,mm,mn,hk,mo,mp,mq,hl,mr,ms,aG,mt,mu,af int32
var mv,mw,mx,my,mz,mA,hm,dy,mB,mC,aH,dz,ag,mD,mE,mF int32
var mG,hn,mH,mI,mJ,ho,mK,mL,aI,bA,hp,mM,mN,mO,mP,hq int32
var dA,mQ,mR,mS,mT,bB,mU,hr,mV,hs,dB,mW,mX,mY,mZ,dC int32
var dD,m0,m1,m2,m3,dE,ht,m4,m5,m6,m7,m8,m9,dF,na,nb int32
var nc,nd,ne,nf,ng,hu,nh,ni,hv,hw,hx,P,hy,hz,hA,hB int32
var aJ,bC,hC,hD,hE,nj,nk,hF,nl,nm,nn,no,np,hG,nq,nr int32
var hH,ns,nt,nu,hI,hJ,hK,nv,bD,bE,bF,bG,bH,bI,bJ,bK int32
var bL,hL,hM,hN,hO,hP,hQ,hR,hS,hT,hU,dG,bM,dH,dI,dJ int32
var dK,dL,dM,dN,dO,nw,nx,ny,bN,ah,r,z,bO,bP,aK,bQ int32
var bR,nz,nA,nB,nC,nD,nE,nF,U,nG,nH,hV,nI,nJ,nK,nL int32
var dP,nM,hW,nN,nO,nP,nQ,nR,dQ,dR,bS,dS,hX,hY,nS,nT int32
var nU,dT,dU,dV,hZ,nV,dW,dX,dY,nW,nX,nY,nZ,n0,h0,dZ int32
var h1,n1,h2,h3,h4,h5,n2,n3,d0,d1,n4,aL,aM int32
var h6,n5,d2,d3,ai,aj,ak,h7,d4,al,h8,h9,ia,ib,ic,id int64
var n6,n7,ie int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ir,iu,iP,iS,iW,jz,kl,kL,la,lc,le,lg,lK,lM,m5,m7
_,_,_,_,_,_=nl,nn,nI,nQ,nS,nW
aN=0
ig=m.G0
ih=m.G4
if ig-ih<65536{goto S
}
ii=m.G0
h=ii-80
m.G0=h
ij= *_i32(a,uint32(l0)+112)
if ij==0{aL=aN
aM=h
goto c
}
bT= *_i32(a,uint32(l0)+164)
if bT!=0{aL=bT
aM=h
goto c
}
ik=int32(*_u8(a,uint32(l0)+184))
if ik==0{aL=bT
aM=h
goto c
}
*_i32(a,uint32(h)+76)=0
o=Fn33173(m,l0+128,h+76)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
im= *_i32(a,uint32(h)+76)
if 0<im{goto T
}
if o==0{d0=l0
d1=h
goto r
}
d5= *_i32(a,uint32(o))
if d5!=25880872{goto U
}
in= *_i32(a,uint32(l0)+188)
if in==0{goto V
}
io= *_i32(a,uint32(o)+12)
n=Fn35514(m,h+12,io+24)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
bU= *_i32(a,uint32(l0)+188)
d6=0
iq= *_i32(a,uint32(bU)+8)
d7=int32(*_i16(a,uint32(bU)+4))
if d7<d6{goto W
}
d8=d7>>5
X:ir=Fn35560(m,n,bU,d6,d8)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
k=Fn34278(m,64)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
if k==0{goto Y
}
e=h+76
*_i32(a,uint32(k))=25877792
h6=0
*_i64(a,uint32(k)+4)=h6
*_i32(a,uint32(k))=25880872
*_i64(a,uint32(k)+12)=h6
bV=0
iu=Fn34401(m,k+20,9844351,bV,bV,bV)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
bW=0
*_u8(a,uint32(k)+60)=uint8(bW)
*_i32(a,uint32(k)+56)=bW
iw=m.G0
i=iw-576
m.G0=i
ix= *_i32(a,uint32(e))
if bW<ix{goto m
}
iy= *(*int32)(unsafe.Add(a,_consts[443]))
if iy==2{goto s
}
iz=Fn35370(m,28248180)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
if iz==0{goto s
}
Fn33169(m,e)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
iC= *_i32(a,uint32(e))
*(*int32)(unsafe.Add(a,_consts[444]))=iC
Fn35371(m,28248180)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
Z:iE= *_i32(a,uint32(e))
if 0<iE{goto m
}
iF= *(*int32)(unsafe.Add(a,_consts[445]))
iG= *_i32(a,uint32(iF)+52)
bX=iG
aa:iH= *_i32(a,uint32(e))
if iH<=0{goto ab
}
dQ=l0
dR=k
bS=h
dS=o
hX=i
hY=n
ac:m.G0=hX+576
nS=Fn35521(m,hY)
a=m.M
nT=m.ExcPending
if nT!=0{goto a
}
nU= *_i32(a,uint32(bS)+76)
if 0<nU{goto ad
}
dT=dQ
dU=dR
dV=bS
hZ=dS
ae:Fn33377(m,dU,4,17,dV+76)
a=m.M
nV=m.ExcPending
if nV!=0{goto a
}
*_i32(a,uint32(dT)+164)=dU
dW=dT
dX=hZ
dY=dV
af:if dX==0{d0=dW
d1=dY
goto r
}
h0=dW
dZ=dX
h1=dY
ag:n1= *_i32(a,uint32(dZ))
h2=h0
h3=dZ
h4=n1
h5=h1
ah:n2= *_i32(a,uint32(h4)+4)
m.T0[n2].(func(*base.Module,int32))(m,h3)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
d0=h2
d1=h5
r:n4= *_i32(a,uint32(d0)+164)
aL=n4
aM=d1
c:m.G0=aM+80
return aL
S:base.Wasm_trap_unreachable()
for{}
a:return 0
ad:nY=Fn33366(m,dR)
a=m.M
nZ=m.ExcPending
if nZ!=0{goto a
}
Fn33742(m,nY)
a=m.M
n0=m.ExcPending
if n0!=0{goto a
}
h0=dQ
dZ=dS
h1=bS
goto ag
Y:nW=Fn35521(m,n)
a=m.M
nX=m.ExcPending
if nX!=0{goto a
}
aL=0
aM=h
goto c
T:dW=l0
dX=o
dY=h
goto af
U:h2=l0
h3=o
h4=d5
h5=h
goto ah
V:dT=l0
dU=o
dV=h
hZ=0
goto ae
W:d8=iq
goto X
m:bX=0
goto aa
s:d9= *(*int32)(unsafe.Add(a,_consts[444]))
if d9<=0{goto Z
}
*_i32(a,uint32(e))=d9
goto m
ab:l=i+80
*_i32(a,uint32(l))=25879396
iI=Fn34497(m,e)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
*_i32(a,uint32(l)+4)=iI
iK=Fn34498(m,e)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
*_i32(a,uint32(l)+8)=iK
iM=Fn34499(m,e)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
*_i32(a,uint32(l)+16)=bX
*_i32(a,uint32(l)+12)=iM
ea= *_i32(a,uint32(bX)+16)
*_i32(a,uint32(l)+20)=ea
*_i32(a,uint32(l)+32)=0
n5= *_i64(a,uint32(ea)+76)
*_i64(a,uint32(l)+24)=n5
bY=Fn34278(m,620)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
if bY!=0{goto ai
}
aj:eb=0
*_u8(a,uint32(l)+41)=uint8(eb)
iR=1
*_u8(a,uint32(l)+40)=uint8(iR)
*_i32(a,uint32(l)+36)=bY
C=i+124
d2=0
*_i64(a,uint32(C)+24)=d2
*_u8(a,uint32(C)+20)=uint8(eb)
*_i64(a,uint32(C)+12)=4294967321
*_i64(a,uint32(C)+32)=d2
*_i64(a,uint32(C)+40)=d2
*_i64(a,uint32(C)+48)=4785074604081152
*_i32(a,uint32(C)+8)=i+176
*_i32(a,uint32(C)+4)=26253776
*_i32(a,uint32(C))=26253720
ec=0
*_i32(a,uint32(l)+448)=ec
*_i32(a,uint32(l)+196)=ec
iS=Fn35894(m,i+532,e)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
Fn35904(m,i+552,e)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
iV= *_i32(a,uint32(l)+12)
iW=Fn34558(m,iV,e)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
iY= *_i32(a,uint32(e))
if 0<iY{goto ak
}
ed= *_i32(a,uint32(l)+36)
if ed==0{goto al
}
iZ= *_i32(a,uint32(l)+20)
Fn33228(m,ed,iZ,e)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
i1= *_i32(a,uint32(e))
if 0<i1{goto am
}
n:ee=0
*_i32(a,uint32(i)+76)=ee
*_i32(a,uint32(i)+72)=25879564
p=i+80
aO=i+76
i2=m.G0
A=i2-48
m.G0=A
i3= *_i32(a,uint32(e))
if ee<i3{bN=l0
ah=e
r=aN
z=k
bO=h
bP=o
aK=i
bQ=n
bR=A
goto o
}
i4= *_i32(a,uint32(p)+20)
i5= *_i32(a,uint32(i4)+76)
if i5==0{goto an
}
bZ=Fn34278(m,164)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
if bZ!=0{goto ao
}
ap: *_i32(a,uint32(e))=7
dG=l0
bM=bZ
dH=e
dI=0
dJ=k
dK=h
dL=o
dM=i
dN=n
dO=A
aq:if bM==0{bN=dG
ah=dH
r=dI
z=dJ
bO=dK
bP=dL
aK=dM
bQ=dN
bR=dO
goto o
}
nw= *_i32(a,uint32(bM))
nx= *_i32(a,uint32(nw)+4)
m.T0[nx].(func(*base.Module,int32))(m,bM)
a=m.M
ny=m.ExcPending
if ny!=0{goto a
}
bN=dG
ah=dH
r=dI
z=dJ
bO=dK
bP=dL
aK=dM
bQ=dN
bR=dO
o:m.G0=bR+48
nz= *_i32(a,uint32(ah))
if 0<nz{goto ar
}
Fn34409(m,r+88)
a=m.M
nD=m.ExcPending
if nD!=0{goto a
}
nE= *_i32(a,uint32(ah))
if 0<nE{goto as
}
U=Fn34278(m,56)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
if U==0{goto at
}
*_i32(a,uint32(U)+12)=0
*_i64(a,uint32(U)+4)=0
*_i32(a,uint32(U))=25875200
hV=r+88
nI=Fn34402(m,U+16,hV)
a=m.M
nJ=m.ExcPending
if nJ!=0{goto a
}
*_i32(a,uint32(U)+52)=r
nK= *_i32(a,uint32(r)+8)
*_i32(a,uint32(r)+8)=nK+1
*_i32(a,uint32(z)+16)=U
nL= *_i32(a,uint32(r)+16)
*_i32(a,uint32(z)+4)=nL
dP= *_i32(a,uint32(r)+20)
*_i32(a,uint32(z)+8)=dP
nM= *_i32(a,uint32(dP)+8)
*_i32(a,uint32(dP)+8)=nM+1
*_i32(a,uint32(z)+12)=r
hW= *_i32(a,uint32(z)+16)
nN= *_i32(a,uint32(hW)+8)
*_i32(a,uint32(hW)+8)=nN+1
Fn34404(m,z+20,hV)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
nP=0
*_u8(a,uint32(z)+60)=uint8(nP)
b:nQ=Fn33252(m,aK+80)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
dQ=bN
dR=z
bS=bO
dS=bP
hX=aK
hY=bQ
goto ac
ai:iP=Fn33225(m,bY,0,e)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
goto aj
ak: *_i32(a,uint32(l)+196)=9060357
goto n
al: *_i32(a,uint32(e))=7
goto n
am: *_i32(a,uint32(l)+196)=9060403
goto n
an: *_i32(a,uint32(p)+196)=9031429
*_i32(a,uint32(e))=2
bN=l0
ah=e
r=aN
z=k
bO=h
bP=o
aK=i
bQ=n
bR=A
goto o
au:jb= *_i32(a,uint32(p)+20)
s=A+8
jc=Fn34497(m,e)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
*_i32(a,uint32(s))=jc
je=Fn34496(m,e)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
d3=0
*_i64(a,uint32(s)+16)=d3
*_i32(a,uint32(s)+12)=jb
ef=0
*_i32(a,uint32(s)+8)=ef
*_i32(a,uint32(s)+4)=je
*_i64(a,uint32(s)+24)=d3
*_i64(a,uint32(s)+32)=d3
jg= *_i32(a,uint32(e))
if ef<jg{bD=l0
bE=e
bF=D
bG=k
bH=h
bI=o
bJ=i
bK=n
bL=A
goto d
}
*_i32(a,uint32(s)+32)=i+72
*_i32(a,uint32(s)+28)=p
jh= *_i32(a,uint32(p)+16)
ji= *_i32(a,uint32(jh)+20)
jj= *_i32(a,uint32(ji)+20)
*_i32(a,uint32(p)+32)=jj
am=Fn33168(m,D+20)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
jl= *_i32(a,uint32(e))
if jl<=0{goto av
}
aw:jn= *_i32(a,uint32(s)+24)
*_i32(a,uint32(p)+196)=jn
jo= *_i32(a,uint32(e))
if 0<jo{bD=l0
bE=e
bF=D
bG=k
bH=h
bI=o
bJ=i
bK=n
bL=A
goto d
}
jp= *_i32(a,uint32(p)+36)
jq=int32(*_u8(a,uint32(jp)+608))
if jq!=0{goto ax
}
ni= *_i32(a,uint32(p)+20)
*_i32(a,uint32(D)+16)=ni
hv=l0
hw=p
hx=e
P=D
hy=k
hz=h
hA=o
hB=i
aJ=aO
bC=am
hC=n
hD=n
hE=A
ay:nj= *_i32(a,uint32(P)+16)
nk=Fn33162(m,nj,bC,bC+56)
a=m.M
*_i32(a,uint32(bC)+52)=nk
hF=P+24
nl=Fn35527(m,hF,hC)
a=m.M
nm=m.ExcPending
if nm!=0{goto a
}
nn=Fn35554(m,hF)
a=m.M
no=m.ExcPending
if no!=0{goto a
}
np= *_i32(a,uint32(hw)+16)
hG=np+124
nq=9
*_u8(a,uint32(P)+124)=uint8(nq)
nr=int32(*_u8(a,uint32(hG)+1))
*_u8(a,uint32(P)+125)=uint8(nr)
hH=int32(*_u8(a,uint32(aJ)))
ns=int32(*_u8(a,uint32(hG)+2))
nt=(int32(uint32(hH)>>6)+hH)&63|ns&192
*_u8(a,uint32(P)+126)=uint8(nt)
nu=int32(*_u8(a,uint32(aJ)+2))
hI=int32(*_u8(a,uint32(aJ)+1))
hJ=int32(*_u8(a,uint32(aJ)+3))
hK=4
nv=nu+(hI<<3|int32(uint32(hI)>>5))+hJ<<(uint(hK)%32)+int32(uint32(hJ)>>(uint(hK)%32))
*_u8(a,uint32(P)+127)=uint8(nv)
hL=hv
hM=0
hN=hx
hO=P
hP=hy
hQ=hz
hR=hA
hS=hB
hT=hD
hU=hE
az:dG=hL
bM=hM
dH=hN
dI=hO
dJ=hP
dK=hQ
dL=hR
dM=hS
dN=hT
dO=hU
goto aq
ao:i7= *_i32(a,uint32(p)+16)
i8= *_i32(a,uint32(i7)+20)
D=Fn33155(m,bZ,i8)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
ja= *_i32(a,uint32(D)+20)
if ja!=0{goto au
}
goto ap
d:hL=bD
hM=bF
hN=bE
hO=0
hP=bG
hQ=bH
hR=bI
hS=bJ
hT=bK
hU=bL
goto az
av:eg=0
*_i32(a,uint32(s)+20)=eg
*_i32(a,uint32(s)+16)=am
*_i32(a,uint32(s)+24)=eg
Fn33195(m,s,n,e)
a=m.M
jm=m.ExcPending
if jm!=0{goto a
}
goto aw
ax:jr=m.G0
Q=jr-496
m.G0=Q
js= *_i32(a,uint32(e))
if 0<js{X=l0
f=p
g=e
Y=e
E=D
Z=k
aa=h
ab=o
ac=i
br=aO
bs=am
bt=n
bu=Q
ad=n
ae=A
goto p
}
F=Q+332
ai=0
*_i64(a,uint32(F))=ai
*_i64(a,uint32(F)+156)=ai
*_i64(a,uint32(F)+8)=ai
*_i64(a,uint32(F)+16)=ai
*_i64(a,uint32(F)+24)=ai
*_i64(a,uint32(F)+32)=ai
*_i32(a,uint32(F)+40)=0
G=Q+168
aj=0
*_i64(a,uint32(G))=aj
*_i64(a,uint32(G)+156)=aj
*_i64(a,uint32(G)+8)=aj
*_i64(a,uint32(G)+16)=aj
*_i64(a,uint32(G)+24)=aj
*_i64(a,uint32(G)+32)=aj
*_i32(a,uint32(G)+40)=0
H=Q+4
ak=0
*_i64(a,uint32(H))=ak
*_i64(a,uint32(H)+156)=ak
*_i64(a,uint32(H)+8)=ak
*_i64(a,uint32(H)+16)=ak
*_i64(a,uint32(H)+24)=ak
*_i64(a,uint32(H)+32)=ak
*_i32(a,uint32(H)+40)=0
jt= *_i32(a,uint32(p)+456)
if jt<=0{X=l0
f=p
g=e
Y=e
E=D
Z=k
aa=h
ab=o
ac=i
br=aO
bs=am
bt=n
bu=Q
ad=n
ae=A
goto p
}
ju= *_i32(a,uint32(p)+488)
aP=l0
R=p
an=e
aQ=e
t=i+104
aR=D
u=H
aS=k
q=F
aT=h
aU=o
aV=i
I=ju
v=G
aW=aO
aX=am
aY=n
aZ=Q
a0=n
b0=aN
a1=A
aA:jv= *_i32(a,uint32(R)+468)
jw= *_i32(a,uint32(jv+b0<<2))
h7= *_i64(a,uint32(I+jw<<3))
d4=int64(uint64(h7)>>32)
a2=base.I32_wrap_i64(d4)
eh=0
jx=base.B2i32(d4==0)
if jx==eh{goto aB
}
J=eh
aC:et=int32(uint32(base.I32_wrap_i64(h7))>>8)&1048575
if et!=0{goto aD
}
c1=aP
bp=R
c2=an
c3=aQ
gH=t
c4=aR
gI=u
c5=aS
gJ=q
c6=aT
c7=aU
c8=aV
gK=I
gL=v
c9=aW
da=aX
db=aY
dc=aZ
dd=a0
de=a1
aE:gM=b0+1
kf= *_i32(a,uint32(bp)+456)
if gM<kf{aP=c1
R=bp
an=c2
aQ=c3
t=gH
aR=c4
u=gI
aS=c5
q=gJ
aT=c6
aU=c7
aV=c8
I=gK
v=gL
aW=c9
aX=da
aY=db
aZ=dc
a0=dd
b0=gM
a1=de
goto aA
}
X=c1
f=bp
g=c2
Y=c3
E=c4
Z=c5
aa=c6
ab=c7
ac=c8
br=c9
bs=da
bt=db
bu=dc
ad=dd
ae=de
p:m.G0=bu+496
kg=int32(*_u8(a,uint32(f)+41))
if kg==0{goto aF
}
aG:li=m.G0
aC=li-16
m.G0=aC
lj= *_i32(a,uint32(g))
if 0<lj{goto e
}
g8=Fn34278(m,620)
a=m.M
lk=m.ExcPending
if lk!=0{goto a
}
if g8==0{goto aH
}
lm=int32(*_i8(a,uint32(f)+41))
L=Fn33225(m,g8,lm,g)
a=m.M
ln=m.ExcPending
if ln!=0{goto a
}
lo= *_i32(a,uint32(g))
if lo<=0{goto aI
}
aJ:lG= *_i32(a,uint32(L))
lH= *_i32(a,uint32(lG)+4)
m.T0[lH].(func(*base.Module,int32))(m,L)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
e:m.G0=aC+16
lJ=int32(*_u8(a,uint32(f)+41))
if lJ==0{goto aK
}
aL:m7=Fn33158(m,E,g)
a=m.M
m8=m.ExcPending
if m8!=0{goto a
}
m9= *_i32(a,uint32(g))
if 0<m9{bD=X
bE=Y
bF=E
bG=Z
bH=aa
bI=ab
bJ=ac
bK=ad
bL=ae
goto d
}
dF= *_i32(a,uint32(f)+36)
na=int32(*_u8(a,uint32(f)+40))
if na!=0{goto aM
}
aN:nc= *_i32(a,uint32(E)+128)
nd= *_i32(a,uint32(dF))
ne= *_i32(a,uint32(nd)+20)
m.T0[ne].(func(*base.Module,int32,int32,int32))(m,dF,nc,g)
a=m.M
nf=m.ExcPending
if nf!=0{goto a
}
ng= *_i32(a,uint32(f)+36)
*_i32(a,uint32(E)+132)=ng
hu=0
*_i32(a,uint32(f)+36)=hu
nh= *_i32(a,uint32(g))
if hu<nh{bD=X
bE=Y
bF=E
bG=Z
bH=aa
bI=ab
bJ=ac
bK=ad
bL=ae
goto d
}
hv=X
hw=f
hx=Y
P=E
hy=Z
hz=aa
hA=ab
hB=ac
aJ=br
bC=bs
hC=bt
hD=ad
hE=ae
goto ay
aO: *_i32(a,uint32(R)+196)=bq
*_i32(a,uint32(an))=15
X=aP
f=R
g=an
Y=aQ
E=aR
Z=aS
aa=aT
ab=aU
ac=aV
br=aW
bs=aX
bt=aY
bu=aZ
ad=a0
ae=a1
goto p
aB:jy= *_i32(a,uint32(t)+4)
ei=1
ej=jy-ei
a3= *_i32(a,uint32(t))
b1= *_i32(a,uint32(a3)+8)
if ej<=b1+ei{a7=b1
goto q
}
ek=4
S=b1
ao=ej
aP:el=2
a4=base.I32_div_s(S+ao,el)
b2=a4<<(uint(el)%32)
em= *_i32(a,uint32(a3+b2))
if em&128==0{a5=a4
ap=em
goto t
}
en=a4+1
if en==ao{goto u
}
b3=b2+(a3+ek)
b4=en
aQ:eo= *_i32(a,uint32(b3))
if eo&128!=0{goto aR
}
a5=b4
ap=eo
t:jz=base.B2i32(uint32(a2)<uint32(ap&-256))
if uint32(a2)<uint32(ap&-256){goto aS
}
a6=a5
aT:if uint32(a2)<uint32(ap&-256){goto aU
}
b7=ao
aV:if a6+1<b7{S=a6
ao=b7
goto aP
}
a7=a6
q:J=a7
goto aC
u:eq=a4-1
if eq==S{a7=S
goto q
}
b5=b2+(a3-ek)
b6=eq
aW:er= *_i32(a,uint32(b5))
if er&128==0{a5=b6
ap=er
goto t
}
es=b6-1
if es!=S{b5=b5-4
b6=es
goto aW
}
a7=S
goto q
aR:ep=b4+1
if ep!=ao{b3=b3+4
b4=ep
goto aQ
}
goto u
aS:a6=S
goto aT
aU:b7=a5
goto aV
f:goto aO
aD:eu=0
if d4==0{goto aX
}
b8=1280
aY:b9=0
ca=eu
ev=et
x=b8
V=b8
cb=b9
W=b9
y=a2
T=b9
aZ:ew=3
ex=I+ev<<(uint(ew)%32)
al= *_i64(a,uint32(ex))
ey=base.I32_wrap_i64(al)
K=int32(uint32(ey)>>8)&1048575
switch ey&ew-1{case 0:goto a0
case 1:goto a1
case 2:goto a2
default:}
if T!=0{goto v
}
if K!=0{goto a3
}
fy=1
a4:j0= *_i32(a,uint32(R)+20)
j1= *_i32(a,uint32(j0)+44)
be=int32(*_i8(a,uint32(j1+int32(uint32(y)>>24))))
j2= *_i32(a,uint32(t))
fz=j2+J<<2
cE= *_i32(a,uint32(fz+4))
if cE&128!=0{goto a5
}
bf=cE&127
if bf==0{cH=cE
goto w
}
if y&65535==0{goto a6
}
fK=255
fL=int32(uint32(y)>>16)&fK
fM=int32(uint32(y)>>8)&fK+bf-2
cG=base.I32_div_s(fM,int32(254))
if be!=0{goto a7
}
fQ=fL+cG-2
fR=254
fS=base.I32_div_s(fQ,fR)
fT=fS
fU=(fQ-fS*fR)<<16+131072
a8:cH=y&-16777216+fT<<24|(fU|((fM-cG*254)<<8+512))
w:fV=cH
a9:fW=255
*_i32(a,uint32(q)+28)=fW
*_i32(a,uint32(q)+8)=3
*_i32(a,uint32(q))=1
*_i64(a,uint32(q)+36)=1095216660735
*_i64(a,uint32(q)+16)=8589934594
if be!=0{goto ba
}
fX=fW
bb: *_i32(a,uint32(q)+32)=fX
if be!=0{goto bc
}
fY=2
bd: *_i32(a,uint32(q)+12)=fY
j3=Fn33247(m,q,y,fV,fy)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
if j3!=0{goto v
}
bq=8795482
goto f
aX:b8=eu
goto aY
be:c1=aP
bp=R
c2=an
c3=aQ
gH=t
c4=aR
gI=u
c5=aS
gJ=q
c6=aT
c7=aU
c8=aV
gK=I
gL=v
c9=aW
da=aX
db=aY
dc=aZ
dd=a0
de=a1
goto aE
g:if al&8!=0{goto bf
}
bg:if K!=0{ca=ax
ev=K
x=ay
V=az
cb=bm
W=bn
y=aA
T=bo
goto aZ
}
goto be
x:ax=gG
ay=gD
az=gE
bm=0
bn=gF
aA=y
bo=T
goto g
y:if c0!=0{goto bh
}
gC=0
bi:gD=c0
gE=gC
gF=gB
gG=0
goto x
z:cR= *_i32(a,uint32(v)+156)
ka= *_i32(a,uint32(v)+160)
if cR<ka{goto bj
}
gz= -1
bk:gA=gz
bl:gB=1
c0=gA
goto y
a0:if al&8!=0{goto bm
}
gB=0
c0=base.I32_wrap_i64(int64(uint64(al)>>48))
goto y
a1:if al&8!=0{goto bn
}
gD=x
gE=base.I32_wrap_i64(int64(uint64(al)>>48))
gF=W
gG=0
goto x
a2:if ca!=3{ax=ca+1
ay=x
az=V
bm=cb
bn=W
aA=y
bo=T
goto g
}
bq=8795447
goto f
bn:if cb&255!=0{goto bo
}
if K!=0{goto bp
}
eE=1
bq:if V==0{goto br
}
if W|T==0{goto bs
}
eS=256
if V==eS{cl=eS
cm=1280
goto A
}
jG= *_i32(a,uint32(t))
jH= *_i32(a,uint32(jG)+16)
eT=jH<<8&65280
bt:cl=V
cm=eT
A: *_i32(a,uint32(u))=3
h9=0
*_i64(a,uint32(u)+28)=h9
*_i64(a,uint32(u)+8)=h9
*_i64(a,uint32(u)+36)=270582939711
*_i64(a,uint32(u)+16)=8589934594
jI=Fn33247(m,u,cl,cm,eE)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
if jI==0{bq=8795514
goto f
}
bo:cn= *_i32(a,uint32(u)+156)
jK= *_i32(a,uint32(u)+160)
if cn<jK{goto bu
}
fa= -1
bv:fb=fa
bw:ax=0
ay=x
az=fb
bm=1
bn=W
aA=y
bo=T
goto g
bp:ez=K
aq=0
bx:eA=3
h8= *_i64(a,uint32(I+ez<<(uint(eA)%32)))
eB=base.I32_wrap_i64(h8)
eC=eB&eA
if uint32(eC)<2{cd=aq
goto B
}
if eC==2{goto by
}
cc=aq
bz:eD=int32(uint32(eB)>>8)&1048575
if eD!=0{ez=eD
aq=cc
goto bx
}
cd=cc
B:eE=cd+1
goto bq
by:if h8&8==0{cd=aq
goto B
}
cc=aq+1
goto bz
br:ce= *_i32(a,uint32(t))
jA= *_i32(a,uint32(ce)+16)
jB= *_i32(a,uint32(ce))
jC= *_i32(a,uint32(ce+jB<<2))
cl=jA<<8&65280-256
cm=jC&16191
goto A
bs:if J==0{goto bA
}
eI=83887360
cf= *_i32(a,uint32(t))
eJ= *_i32(a,uint32(cf+J<<2+4))
eK=eJ& -129
if uint32(eI)<=uint32(eK){goto bB
}
eL=eK
bC:if eJ&128!=0{goto bD
}
eM=83887360
bE:jF= *_i32(a,uint32(cf)+16)
eN=J
cg=eM
eO=cf
ch=jF<<8&65280
bF:eP=x<<16|V
if uint32(cg)<=uint32(eP){goto bG
}
eR=cg
bH:ck=eR&65535
C:eT=ck
goto bt
bA:ar= *_i32(a,uint32(t))
if x==0{goto bI
}
jD= *_i32(a,uint32(ar)+16)
eF=jD<<8&65280
eG=ar+4
bJ:eH= *_i32(a,uint32(eG))
jE= *_i32(a,uint32(ar+eH<<2))
eN=eH
cg=jE& -129
eO=ar
ch=eF
goto bF
bI:eF=16384
eG=ar
goto bJ
bB:eL=eI
goto bC
bD:eM=eL
goto bE
bG:ci=eN<<2+eO+4
bK:cj= *_i32(a,uint32(ci))
if cj&128==0{ck=ch
goto C
}
if uint32(x)<uint32(int32(uint32(cj)>>16)){ck=ch
goto C
}
eQ=cj& -129
if uint32(eQ)<=uint32(eP){ci=ci+4
goto bK
}
eR=eQ
goto bH
bu:eU=u+cn<<4
eV=eU+56
jL= *_i32(a,uint32(eV))
eW=jL-1
*_i32(a,uint32(eV))=eW
co=eU+44
as= *_i32(a,uint32(co))
if eW==0{goto bL
}
a8= *_i32(a,uint32(co)+8)
cp=a8<<3
cq=32-cp
eX=int32(uint32(as)>>(uint(cq)%32))&255
eY=u+a8<<2
jM= *_i32(a,uint32(eY+24))
if uint32(eX)<uint32(jM){goto bM
}
a9=eY+20
ba=cq
cr=cp
cs=a8
eZ=as
bN:e0=4
jN= *_i32(a,uint32(a9))
e1=cr-8
e2=cs-1
if cs<e0{goto bO
}
e3=0
bP:jO= *_i32(a,uint32(a9-16))
ct=int32(int64(int32(int64(int32(-256)<<(uint(ba)%32))|int64(e3))&eZ)|int64(jO<<(uint(ba)%32)))
cu=ba+8
e4=int32(uint32(ct)>>(uint(cu)%32))&255
if uint32(jN)<=uint32(e4){a9=a9-e0
ba=cu
cr=e1
cs=e2
eZ=ct
goto bN
}
cv=cu
e5=e1
e6=e2
e7=e4
e8=ct
bQ:if e6<4{goto bR
}
e9=0
bS: *_i32(a,uint32(co))=int32(int64(int32(int64(int32(-256)<<(uint(cv)%32))|int64(e9))&e8)|int64((e7+1)<<(uint(cv)%32)))
fa=as
goto bv
bL: *_i32(a,uint32(u)+156)=cn+1
fb=as
goto bw
bM:cv=cq
e5=cp
e6=a8
e7=eX
e8=as
goto bQ
bO:e3=int32(base.Ui32(int32(-1))>>(uint(cr)%32))
goto bP
bR:e9=int32(base.Ui32(int32(-1))>>(uint(e5)%32))
goto bS
bm:if W!=0{goto z
}
if K!=0{goto bT
}
fg=1
bU:if x==0{goto bV
}
if T==0{goto bW
}
fs=256
if x==fs{cB=1280
cC=fs
goto D
}
jU= *_i32(a,uint32(t))
jV=int32(*_u8(a,uint32(jU)+18))
bb=x
bc=jV<<8
E:if bb!=1280{cB=bc
cC=bb
goto D
}
jW= *_i32(a,uint32(t))
jX=int32(*_u8(a,uint32(jW)+19))
cB=bc
cC=jX<<8
D: *_i32(a,uint32(v))=3
ib=0
*_i64(a,uint32(v)+28)=ib
*_i64(a,uint32(v)+8)=ib
*_i64(a,uint32(v)+36)=1095216660735
*_i64(a,uint32(v)+16)=8589934594
jY=Fn33247(m,v,cC,cB,fg)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto a
}
if jY!=0{goto z
}
bq=8795547
goto f
bT:fc=K
at=0
bX:fd=3
ia= *_i64(a,uint32(I+fc<<(uint(fd)%32)))
fe=base.I32_wrap_i64(ia)
switch fe&fd{case 0:cx=at
goto F
case 1:goto bY
default:cw=at
}
bZ:ff=int32(uint32(fe)>>8)&1048575
if ff!=0{fc=ff
at=cw
goto bX
}
cx=cw
F:fg=cx+1
goto bU
bY:if ia&8==0{cx=at
goto F
}
cw=at+1
goto bZ
bV:cy= *_i32(a,uint32(t))
jP=int32(*_u8(a,uint32(cy)+18))
jQ= *_i32(a,uint32(cy)+4)
jR=int32(*_u16(a,uint32(cy+jQ<<2)+2))
bb=jP<<8-256
bc=jR
goto E
bW:au= *_i32(a,uint32(t))
if J==0{goto b0
}
jT=int32(*_u8(a,uint32(au)+18))
fi=83887360
cz= *_i32(a,uint32(au+J<<2+4))
if uint32(fi)<=uint32(cz){goto b1
}
fj=cz
b2:if cz&128!=0{goto b3
}
fk=83887360
b4:fl=jT<<8
fm=J
fn=fk
b5:fo=fn
cA=fm<<2+au+4
b6:fp=int32(uint32(fo)>>16)
if uint32(x)<uint32(fp){fr=fp
goto b7
}
fq= *_i32(a,uint32(cA))
if fq&128!=0{fo=fq
cA=cA+4
goto b6
}
fr=fl
b7:bb=x
bc=fr
goto E
b0:fh= *_i32(a,uint32(au)+4)
jS= *_i32(a,uint32(au+fh<<2))
fl=65536
fm=fh
fn=jS
goto b5
b1:fj=fi
goto b2
b3:fk=fj
goto b4
v:cI= *_i32(a,uint32(q)+156)
j5= *_i32(a,uint32(q)+160)
if cI<j5{goto b8
}
gf= -1
b9:gg=gf
ca:gh=0
ax=0
ay=1280
az=1280
bm=gh
bn=gh
aA=gg
bo=1
goto g
a3:ft=K
bd=0
cb:fu=3
ic= *_i64(a,uint32(I+ft<<(uint(fu)%32)))
fv=base.I32_wrap_i64(ic)
if fv&fu==0{goto cc
}
cD=bd
cd:fw=int32(uint32(fv)>>8)&1048575
if fw!=0{ft=fw
bd=cD
goto cb
}
fx=cD
ce:fy=fx+1
goto a4
cc:if ic&8==0{fx=bd
goto ce
}
cD=bd+1
goto cd
a5:cF=fz+8
cf:fA= *_i32(a,uint32(cF))
if fA&128!=0{cF=cF+4
goto cf
}
cH=fA
goto w
a6:fB=int32(uint32(y)>>16)&255
if be!=0{goto cg
}
fF=fB+bf-2
fG=254
fH=base.I32_div_s(fF,fG)
fI=fH
fJ=(fF-fH*fG)<<16+131072
ch:fV=fJ|(y&-16777216+fI<<24)
goto a9
cg:fC=fB+bf-4
fD=251
fE=base.I32_div_s(fC,fD)
fI=fE
fJ=(fC-fE*fD)<<16+262144
goto ch
a7:fN=fL+cG-4
fO=251
fP=base.I32_div_s(fN,fO)
fT=fP
fU=(fN-fP*fO)<<16+262144
goto a8
ba:fX=254
goto bb
bc:fY=4
goto bd
b8:fZ=q+cI<<4
f0=fZ+56
j6= *_i32(a,uint32(f0))
f1=j6-1
*_i32(a,uint32(f0))=f1
cJ=fZ+44
av= *_i32(a,uint32(cJ))
if f1==0{goto ci
}
bg= *_i32(a,uint32(cJ)+8)
cK=bg<<3
cL=32-cK
f2=int32(uint32(av)>>(uint(cL)%32))&255
f3=q+bg<<2
j7= *_i32(a,uint32(f3+24))
if uint32(f2)<uint32(j7){goto cj
}
bh=f3+20
bi=cL
cM=cK
cN=bg
f4=av
ck:f5=4
j8= *_i32(a,uint32(bh))
f6=cM-8
f7=cN-1
if cN<f5{goto cl
}
f8=0
cm:j9= *_i32(a,uint32(bh-16))
cO=int32(int64(int32(int64(int32(-256)<<(uint(bi)%32))|int64(f8))&f4)|int64(j9<<(uint(bi)%32)))
cP=bi+8
f9=int32(uint32(cO)>>(uint(cP)%32))&255
if uint32(j8)<=uint32(f9){bh=bh-f5
bi=cP
cM=f6
cN=f7
f4=cO
goto ck
}
cQ=cP
ga=f6
gb=f7
gc=f9
gd=cO
cn:if gb<4{goto co
}
ge=0
cp: *_i32(a,uint32(cJ))=int32(int64(int32(int64(int32(-256)<<(uint(cQ)%32))|int64(ge))&gd)|int64((gc+1)<<(uint(cQ)%32)))
gf=av
goto b9
ci: *_i32(a,uint32(q)+156)=cI+1
gg=av
goto ca
cj:cQ=cL
ga=cK
gb=bg
gc=f2
gd=av
goto cn
cl:f8=int32(base.Ui32(int32(-1))>>(uint(cM)%32))
goto cm
co:ge=int32(base.Ui32(int32(-1))>>(uint(ga)%32))
goto cp
bj:gi=v+cR<<4
gj=gi+56
kb= *_i32(a,uint32(gj))
gk=kb-1
*_i32(a,uint32(gj))=gk
cS=gi+44
aw= *_i32(a,uint32(cS))
if gk==0{goto cq
}
bj= *_i32(a,uint32(cS)+8)
cT=bj<<3
cU=32-cT
gl=int32(uint32(aw)>>(uint(cU)%32))&255
gm=v+bj<<2
kc= *_i32(a,uint32(gm+24))
if uint32(gl)<uint32(kc){goto cr
}
bk=gm+20
bl=cU
cV=cT
cW=bj
gn=aw
cs:gp=4
kd= *_i32(a,uint32(bk))
gq=cV-8
gr=cW-1
if cW<gp{goto ct
}
gs=0
cu:ke= *_i32(a,uint32(bk-16))
cX=int32(int64(int32(int64(int32(-256)<<(uint(bl)%32))|int64(gs))&gn)|int64(ke<<(uint(bl)%32)))
cY=bl+8
gt=int32(uint32(cX)>>(uint(cY)%32))&255
if uint32(kd)<=uint32(gt){bk=bk-gp
bl=cY
cV=gq
cW=gr
gn=cX
goto cs
}
cZ=cY
gu=gq
gv=gr
gw=gt
gx=cX
cv:if gv<4{goto cw
}
gy=0
cx: *_i32(a,uint32(cS))=int32(int64(int32(int64(int32(-256)<<(uint(cZ)%32))|int64(gy))&gx)|int64((gw+1)<<(uint(cZ)%32)))
gz=aw
goto bk
cq: *_i32(a,uint32(v)+156)=cR+1
gA=aw
goto bl
cr:cZ=cU
gu=cT
gv=bj
gw=gl
gx=aw
goto cv
ct:gs=int32(base.Ui32(int32(-1))>>(uint(cV)%32))
goto cu
cw:gy=int32(base.Ui32(int32(-1))>>(uint(gu)%32))
goto cx
bh:gC=1280
goto bi
bf: *_i64(a,uint32(ex))=base.I64_extend_i32_u(az|ax<<6)|(base.I64_extend_i32_u(ay<<16)|base.I64_extend_i32_u(aA)<<32)
goto bg
aF:kh=m.G0
j=kh-592
m.G0=j
*_i32(a,uint32(j)+180)=25879424
B=j+336
ki=8
*_u16(a,uint32(B)+4)=uint16(ki)
*_i32(a,uint32(B))=26254004
df= *_i32(a,uint32(j+180))
if df==0{goto cy
}
bv=Fn35766(m,df)
a=m.M
gN=int32(*_u16(a,uint32(B)+4))
if bv<=1023{goto cz
}
*_i32(a,uint32(B)+8)=bv
gO=gN| -32
cA: *_i32(a,uint32(B)+16)=df
*_u16(a,uint32(B)+4)=uint16(gO)
*_i32(a,uint32(B)+12)=bv+1
cB:aB=Fn35481(m,j+184,B,g)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
kl=Fn35521(m,B)
a=m.M
km=m.ExcPending
if km!=0{goto a
}
kn= *_i32(a,uint32(j)+180)
*_i32(a,uint32(j))=kn
ko= *_i32(a,uint32(g))
if ko<=0{goto cC
}
cD:lg=Fn35414(m,aB)
a=m.M
lh=m.ExcPending
if lh!=0{goto a
}
m.G0=j+592
goto aG
cy:kj=2
*_u16(a,uint32(B)+4)=uint16(kj)
goto cB
cz:gO=gN&31|bv<<5
goto cA
cC:Fn35446(m,aB,44032,55203)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
gP=2
*_u16(a,uint32(j)+120)=uint16(gP)
gQ=26254004
*_i32(a,uint32(j)+116)=gQ
*_u16(a,uint32(j)+56)=uint16(gP)
*_i32(a,uint32(j)+52)=gQ
c=j+4
gR=0
*_i32(a,uint32(c)+44)=gR
*_i32(a,uint32(c)+16)=aB
*_i32(a,uint32(c))=26273368
if aB==gR{goto cE
}
kq=Fn35421(m,aB)
a=m.M
*_i32(a,uint32(c)+20)=kq-1
kr= *_i32(a,uint32(c)+16)
ks=Fn35401(m,kr)
a=m.M
*_i32(a,uint32(c)+40)=ks
gS=0
*_i32(a,uint32(c)+32)=gS
*_i64(a,uint32(c)+24)= -4294967296
kt= *_i32(a,uint32(c)+20)
if kt<gS{goto G
}
ku= *_i32(a,uint32(c)+16)
gT=0
kv=Fn35423(m,ku,gT)
a=m.M
*_i32(a,uint32(c)+32)=kv
kw= *_i32(a,uint32(c)+16)
kx=Fn35422(m,kw,gT)
a=m.M
*_i32(a,uint32(c)+28)=kx
G:gU=0
*_i32(a,uint32(c)+12)=gU
*_i32(a,uint32(c)+36)=gU
bw= *_i32(a,uint32(c)+32)
ky= *_i32(a,uint32(c)+28)
if bw<=ky{goto cF
}
gV= *_i32(a,uint32(c)+24)
kz= *_i32(a,uint32(c)+20)
if gV<kz{goto cG
}
di= *_i32(a,uint32(c)+36)
kE= *_i32(a,uint32(c)+40)
if kE<=di{gX=0
goto cH
}
*_i32(a,uint32(c)+4)= -1
*_i32(a,uint32(c)+36)=di+1
kF= *_i32(a,uint32(c)+16)
kG= *_i32(a,uint32(kF)+44)
kH=Fn35883(m,kG,di)
a=m.M
dj=kH
H: *_i32(a,uint32(c)+12)=dj
gX=1
cH:if gX!=0{goto cI
}
cJ:la=Fn35724(m,c)
a=m.M
lb=m.ExcPending
if lb!=0{goto a
}
lc=Fn35521(m,j+52)
a=m.M
ld=m.ExcPending
if ld!=0{goto a
}
le=Fn35521(m,j+116)
a=m.M
lf=m.ExcPending
if lf!=0{goto a
}
goto cD
cE: *_i32(a,uint32(c)+40)=0
id=4294967295
*_i64(a,uint32(c)+20)=id
*_i64(a,uint32(c)+28)=id
goto G
cF: *_i32(a,uint32(c)+8)=bw
*_i32(a,uint32(c)+4)=bw
*_i32(a,uint32(c)+32)=bw+1
dj=0
goto H
cG:gW=1
dg=gV+gW
*_i32(a,uint32(c)+24)=dg
kA= *_i32(a,uint32(c)+16)
kB=Fn35423(m,kA,dg)
a=m.M
*_i32(a,uint32(c)+32)=kB
kC= *_i32(a,uint32(c)+16)
kD=Fn35422(m,kC,dg)
a=m.M
*_i32(a,uint32(c)+28)=kD
dh= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+8)=dh
*_i32(a,uint32(c)+4)=dh
*_i32(a,uint32(c)+32)=dh+gW
dj=0
goto H
cI:dk=f+200
cK:gY= *_i32(a,uint32(f)+4)
kI= *_i32(a,uint32(c)+4)
kJ= *_i32(a,uint32(gY))
kK= *_i32(a,uint32(kJ)+28)
kL=m.T0[kK].(func(*base.Module,int32,int32,int32)int32)(m,gY,kI,j+52)
a=m.M
kM=m.ExcPending
if kM!=0{goto a
}
kN= *_i32(a,uint32(f)+36)
gZ=Fn33242(m,kN,j+52,dk,0)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
*_i32(a,uint32(f)+448)=gZ
if 31<gZ{goto h
}
g0=Fn35727(m,c)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
kQ= *_i32(a,uint32(g))
if 0<kQ{goto h
}
bx= *_i32(a,uint32(f)+448)
kR= *_i32(a,uint32(f)+36)
kS=Fn33244(m,kR,j+116,g0,j+336)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
if bx!=kS{goto I
}
if bx<=0{goto h
}
g1=bx
dl=dk
dm=j+336
cL:n6= *_i64(a,uint32(dl))
n7= *_i64(a,uint32(dm))
if n6!=n7{goto I
}
g2=8
g3=g1-1
if g3!=0{g1=g3
dl=dl+g2
dm=dm+g2
goto cL
}
h:by= *_i32(a,uint32(c)+32)
k0= *_i32(a,uint32(c)+28)
if by<=k0{goto cM
}
g5= *_i32(a,uint32(c)+24)
k1= *_i32(a,uint32(c)+20)
if g5<k1{goto cN
}
dp= *_i32(a,uint32(c)+36)
k6= *_i32(a,uint32(c)+40)
if k6<=dp{g7=0
goto cO
}
*_i32(a,uint32(c)+4)= -1
*_i32(a,uint32(c)+36)=dp+1
k7= *_i32(a,uint32(c)+16)
k8= *_i32(a,uint32(k7)+44)
k9=Fn35883(m,k8,dp)
a=m.M
dq=k9
J: *_i32(a,uint32(c)+12)=dq
g7=1
cO:if g7!=0{goto cK
}
goto cJ
I:g4= *_i32(a,uint32(f)+36)
kU= *_i32(a,uint32(g4))
kV= *_i32(a,uint32(kU)+16)
kW=m.T0[kV].(func(*base.Module,int32,int32,int32,int32)int32)(m,g4,dk,bx,g)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
kY= *_i32(a,uint32(f)+36)
Fn33231(m,kY,j+116,g0,kW,g)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto a
}
goto h
cM: *_i32(a,uint32(c)+8)=by
*_i32(a,uint32(c)+4)=by
*_i32(a,uint32(c)+32)=by+1
dq=0
goto J
cN:g6=1
dn=g5+g6
*_i32(a,uint32(c)+24)=dn
k2= *_i32(a,uint32(c)+16)
k3=Fn35423(m,k2,dn)
a=m.M
*_i32(a,uint32(c)+32)=k3
k4= *_i32(a,uint32(c)+16)
k5=Fn35422(m,k4,dn)
a=m.M
*_i32(a,uint32(c)+28)=k5
do= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+8)=do
*_i32(a,uint32(c)+4)=do
*_i32(a,uint32(c)+32)=do+g6
dq=0
goto J
aH:ll= *_i32(a,uint32(g))
if 0<ll{goto e
}
*_i32(a,uint32(g))=7
goto e
aI:lp= *_i32(a,uint32(f)+20)
Fn33228(m,L,lp,g)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
*_i32(a,uint32(aC)+8)=25879500
lr= *_i32(a,uint32(f)+488)
*_i32(a,uint32(aC)+12)=lr
dr= *_i32(a,uint32(f)+36)
ls=m.G0
N=ls-272
m.G0=N
lt= *_i32(a,uint32(g))
if 0<lt{goto K
}
g9= *_i32(a,uint32(L)+16)
if g9!=0{goto cP
}
cQ: *_i32(a,uint32(g))=27
K:m.G0=N+272
lC= *_i32(a,uint32(g))
if lC<=0{goto cR
}
goto aJ
cS: *_i32(a,uint32(N)+8)=aC+8
*_i32(a,uint32(N)+4)=L
lv= *_i32(a,uint32(g))
*_i32(a,uint32(N)+264)=lv
*_i32(a,uint32(N))=dr
lw= *_i32(a,uint32(dr)+16)
Fn35848(m,lw,0,21502,N)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
ly= *_i32(a,uint32(N)+264)
*_i32(a,uint32(g))=ly
lz=int32(*_u8(a,uint32(L)+608))
lA=int32(*_u8(a,uint32(dr)+608))
lB=lz|lA
*_u8(a,uint32(L)+608)=uint8(lB)
goto K
cP:lu= *_i32(a,uint32(g9)+52)
if base.B2i32(lu==0)==0{goto cS
}
goto cQ
cR:ds= *_i32(a,uint32(f)+36)
if ds!=0{goto cT
}
cU: *_i32(a,uint32(f)+36)=L
goto e
cT:lD= *_i32(a,uint32(ds))
lE= *_i32(a,uint32(lD)+4)
m.T0[lE].(func(*base.Module,int32))(m,ds)
a=m.M
lF=m.ExcPending
if lF!=0{goto a
}
goto cU
aK:O=f+44
lK=Fn35404(m,O,0,127)
a=m.M
lL=m.ExcPending
if lL!=0{goto a
}
lM=Fn35404(m,O,192,255)
a=m.M
lN=m.ExcPending
if lN!=0{goto a
}
Fn35446(m,O,44032,55203)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
aD= *_i32(a,uint32(f)+36)
lP=m.G0
b=lP-48
m.G0=b
lQ= *_i32(a,uint32(g))
if 0<lQ{goto L
}
lR= *_i32(a,uint32(O)+16)
if lR!=1{dt=0
goto M
}
ha= *_i32(a,uint32(O)+44)
if ha==0{dt=1
goto M
}
lS= *_i32(a,uint32(ha)+4)
dt=base.B2i32(lS==0)
M:if dt!=0{goto L
}
hb=0
*_i32(a,uint32(b)+44)=hb
*_i32(a,uint32(b)+16)=O
*_i32(a,uint32(b))=26273368
if O==hb{goto cV
}
lT=Fn35421(m,O)
a=m.M
*_i32(a,uint32(b)+20)=lT-1
lU= *_i32(a,uint32(b)+16)
lV=Fn35401(m,lU)
a=m.M
*_i32(a,uint32(b)+40)=lV
hc=0
*_i32(a,uint32(b)+32)=hc
*_i64(a,uint32(b)+24)= -4294967296
lW= *_i32(a,uint32(b)+20)
if lW<hc{goto N
}
lX= *_i32(a,uint32(b)+16)
hd=0
lY=Fn35423(m,lX,hd)
a=m.M
*_i32(a,uint32(b)+32)=lY
lZ= *_i32(a,uint32(b)+16)
l1=Fn35422(m,lZ,hd)
a=m.M
*_i32(a,uint32(b)+28)=l1
N:he=0
*_i32(a,uint32(b)+12)=he
*_i32(a,uint32(b)+36)=he
bz= *_i32(a,uint32(b)+32)
l2= *_i32(a,uint32(b)+28)
if bz<=l2{goto cW
}
hf= *_i32(a,uint32(b)+24)
l3= *_i32(a,uint32(b)+20)
if hf<l3{goto cX
}
dw= *_i32(a,uint32(b)+36)
l8= *_i32(a,uint32(b)+40)
if l8<=dw{hh=0
goto cY
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=dw+1
l9= *_i32(a,uint32(b)+16)
ma= *_i32(a,uint32(l9)+44)
mb=Fn35883(m,ma,dw)
a=m.M
dx=mb
O: *_i32(a,uint32(b)+12)=dx
hh=1
cY:if hh==0{goto P
}
cZ:d= *_i32(a,uint32(b)+4)
if d<0{goto P
}
w= *_i32(a,uint32(aD)+16)
mc= *_i32(a,uint32(w)+4)
if mc!=0{goto c0
}
hj= *_i32(a,uint32(w)+8)
if hj!=0{goto c1
}
if 1114112<=uint32(d){goto c2
}
af= *_i32(a,uint32(w)+52)
mv= *_i32(a,uint32(af)+uint32(_consts[446]))
if mv<=d{goto c3
}
mz= *_i32(a,uint32(af)+uint32(_consts[447]))
if d&2096128==55296{goto c4
}
mA= *_i32(a,uint32(af+int32(uint32(d)>>9)&8388604))
hm=mA+int32(uint32(d)>>5)&63
c5:dy=2
mB= *_i32(a,uint32(af+hm<<(uint(dy)%32)+2176))
mC= *_i32(a,uint32(mz+mB<<(uint(dy)%32)+d&31<<(uint(dy)%32)))
aH=mC
i:if aH==192{goto c6
}
c7:bB= *_i32(a,uint32(b)+32)
mU= *_i32(a,uint32(b)+28)
if bB<=mU{goto c8
}
hr= *_i32(a,uint32(b)+24)
mV= *_i32(a,uint32(b)+20)
if hr<mV{goto c9
}
dD= *_i32(a,uint32(b)+36)
m0= *_i32(a,uint32(b)+40)
if m0<=dD{ht=0
goto da
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=dD+1
m1= *_i32(a,uint32(b)+16)
m2= *_i32(a,uint32(m1)+44)
m3=Fn35883(m,m2,dD)
a=m.M
dE=m3
Q: *_i32(a,uint32(b)+12)=dE
ht=1
da:if ht!=0{goto cZ
}
P:m4=1
*_u8(a,uint32(aD)+608)=uint8(m4)
m5=Fn35724(m,b)
a=m.M
m6=m.ExcPending
if m6!=0{goto a
}
L:m.G0=b+48
goto aL
cV: *_i32(a,uint32(b)+40)=0
ie=4294967295
*_i64(a,uint32(b)+20)=ie
*_i64(a,uint32(b)+28)=ie
goto N
cW: *_i32(a,uint32(b)+8)=bz
*_i32(a,uint32(b)+4)=bz
*_i32(a,uint32(b)+32)=bz+1
dx=0
goto O
cX:hg=1
du=hf+hg
*_i32(a,uint32(b)+24)=du
l4= *_i32(a,uint32(b)+16)
l5=Fn35423(m,l4,du)
a=m.M
*_i32(a,uint32(b)+32)=l5
l6= *_i32(a,uint32(b)+16)
l7=Fn35422(m,l6,du)
a=m.M
*_i32(a,uint32(b)+28)=l7
dv= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=dv
*_i32(a,uint32(b)+4)=dv
*_i32(a,uint32(b)+32)=dv+hg
dx=0
goto O
c0:aE= *_i32(a,uint32(w))
if uint32(d)<=55295{goto db
}
if uint32(d)<=65535{goto dc
}
if 1114112<=uint32(d){goto dd
}
mg= *_i32(a,uint32(w)+32)
if mg<=d{goto de
}
mi=int32(*_u16(a,uint32(aE+int32(uint32(d)>>10)&4194302)+uint32(_consts[448])))
mj=int32(*_u16(a,uint32(aE+int32(uint32(d)>>4)&126+mi<<1)))
aF=d&31+mj<<2
j:mk=int32(*_u16(a,uint32(aE+aF<<1)))
aH=mk
goto i
db:md=int32(*_u16(a,uint32(aE+int32(uint32(d)>>4)&268435454)))
aF=d&31+md<<2
goto j
dc:if uint32(d)<56320{goto df
}
hi=0
dg:me=int32(*_u16(a,uint32(aE+hi+int32(uint32(d)>>4)&268435454)))
aF=d&31+me<<2
goto j
df:hi=640
goto dg
dd:mf= *_i32(a,uint32(w)+12)
aF=mf+128
goto j
de:mh= *_i32(a,uint32(w)+36)
aF=mh
goto j
c1:if uint32(d)<=55295{goto dh
}
if uint32(d)<=65535{goto di
}
if 1114111<uint32(d){aG=128
goto k
}
mp= *_i32(a,uint32(w)+32)
if mp<=d{goto dj
}
hl= *_i32(a,uint32(w))
mr=int32(*_u16(a,uint32(hl+int32(uint32(d)>>10)&4194302)+uint32(_consts[448])))
ms=int32(*_u16(a,uint32(hl+int32(uint32(d)>>4)&126+mr<<1)))
aG=d&31+ms<<2
k:mt= *_i32(a,uint32(hj+aG<<2))
aH=mt
goto i
dh:ml= *_i32(a,uint32(w))
mm=int32(*_u16(a,uint32(ml+int32(uint32(d)>>4)&268435454)))
aG=d&31+mm<<2
goto k
di:mn= *_i32(a,uint32(w))
if uint32(d)<56320{goto dk
}
hk=0
dl:mo=int32(*_u16(a,uint32(mn+hk+int32(uint32(d)>>4)&268435454)))
aG=d&31+mo<<2
goto k
dk:hk=640
goto dl
dj:mq= *_i32(a,uint32(w)+36)
aG=mq
goto k
c2:mu= *_i32(a,uint32(w)+28)
aH=mu
goto i
c3:mw= *_i32(a,uint32(af)+uint32(_consts[447]))
mx= *_i32(a,uint32(af)+uint32(_consts[449]))
my= *_i32(a,uint32(mw+mx<<2-16))
aH=my
goto i
c4:hm=int32(uint32(d)>>5)+320
goto c5
c6:dz= *_i32(a,uint32(aD)+8)
ag= *_i32(a,uint32(dz))
mD= *_i32(a,uint32(ag)+8)
if uint32(d)<=55295{goto dm
}
if uint32(d)<=65535{goto dn
}
if 1114111<uint32(d){aI=128
goto l
}
mI= *_i32(a,uint32(ag)+32)
if mI<=d{goto do
}
ho= *_i32(a,uint32(ag))
mK=int32(*_u16(a,uint32(ho+int32(uint32(d)>>10)&4194302)+uint32(_consts[448])))
mL=int32(*_u16(a,uint32(ho+int32(uint32(d)>>4)&126+mK<<1)))
aI=d&31+mL<<2
l:bA= *_i32(a,uint32(mD+aI<<2))
hp=192
if bA&hp!=hp{goto dp
}
switch bA&15-10{case 0:goto dq
case 1:goto dr
default:case 3:hq= -1
goto ds
}
dp:hq=bA
ds:dA=hq
R:mQ=Fn33232(m,aD,d,dA,1,g)
a=m.M
mR=m.ExcPending
if mR!=0{goto a
}
mS= *_i32(a,uint32(aD)+16)
Fn35851(m,mS,d,mQ,g)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
goto c7
dm:mE= *_i32(a,uint32(ag))
mF=int32(*_u16(a,uint32(mE+int32(uint32(d)>>4)&268435454)))
aI=d&31+mF<<2
goto l
dn:mG= *_i32(a,uint32(ag))
if uint32(d)<56320{goto dt
}
hn=0
du:mH=int32(*_u16(a,uint32(mG+hn+int32(uint32(d)>>4)&268435454)))
aI=d&31+mH<<2
goto l
dt:hn=640
goto du
do:mJ= *_i32(a,uint32(ag)+36)
aI=mJ
goto l
dr:mO= *_i32(a,uint32(dz)+4)
mP= *_i32(a,uint32(mO))
dA=mP
goto R
dq:mM= *_i32(a,uint32(dz)+4)
mN= *_i32(a,uint32(mM+int32(uint32(bA)>>11)&2097148))
dA=mN
goto R
c8: *_i32(a,uint32(b)+8)=bB
*_i32(a,uint32(b)+4)=bB
*_i32(a,uint32(b)+32)=bB+1
dE=0
goto Q
c9:hs=1
dB=hr+hs
*_i32(a,uint32(b)+24)=dB
mW= *_i32(a,uint32(b)+16)
mX=Fn35423(m,mW,dB)
a=m.M
*_i32(a,uint32(b)+32)=mX
mY= *_i32(a,uint32(b)+16)
mZ=Fn35422(m,mY,dB)
a=m.M
*_i32(a,uint32(b)+28)=mZ
dC= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=dC
*_i32(a,uint32(b)+4)=dC
*_i32(a,uint32(b)+32)=dC+hs
dE=0
goto Q
aM:nb=1
*_u8(a,uint32(dF)+610)=uint8(nb)
goto aN
ar:if r==0{goto b
}
nA= *_i32(a,uint32(r))
nB= *_i32(a,uint32(nA)+4)
m.T0[nB].(func(*base.Module,int32))(m,r)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
goto b
as:Fn34826(m,r)
a=m.M
nF=m.ExcPending
if nF!=0{goto a
}
goto b
at: *_i32(a,uint32(ah))=7
*_i32(a,uint32(z)+16)=0
Fn34826(m,r)
a=m.M
nH=m.ExcPending
if nH!=0{goto a
}
goto b
goto b
}
func Fn36277(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,fQ,fR,fS,b,fT,e,fU,o,fV,c,fW,dg,fX,v,bo int32
var fY,bp,ad,fZ,f0,f1,f2,f3,dh,f4,bq,f5,f6,i,f7,f8 int32
var f9,br,di,ae,ga,n,gb,gc,dj,gd,dk,ge,w,bs,gf,bt int32
var af,gg,gh,gi,gj,gk,dl,gl,bu,gm,gn,x,gp,gq,gr,bv int32
var l,bw,gs,y,gt,gu,gv,gw,dm,gx,z,bx,gy,by,ag,gz int32
var gA,gB,gC,gD,dn,gE,bz,gF,gG,A,gH,gI,gJ,bA,ah,do int32
var bB,dp,gK,dq,gL,dr,bC,ds,gM,dt,gN,bD,bE,du,gO,gP int32
var dv,dw,bF,bG,dx,gQ,gR,dy,dz,dA,dB,B,p,ai,C,dC int32
var dD,g,q,dE,bH,aj,gS,dF,gT,gU,gV,bI,bJ,dG,D,bK int32
var dH,dI,dJ,gW,dK,bL,gX,ak,gY,bM,al,gZ,g0,g1,g2,g3 int32
var dL,bN,g4,am,dM,bO,dN,bP,g5,r,E,g6,bQ,g7,g8,g9 int32
var ha,hb,dO,bR,hc,an,dP,bS,dQ,bT,hd,F,he,bU,ao,hf int32
var hg,hh,hi,hj,dR,bV,hk,ap,dS,bW,dT,bX,bY,bZ,b0,b1 int32
var dU,dV,aq,ar,dW,hl,G,hm,b2,dX,b3,dY,b4,dZ,b5,d0 int32
var b6,d1,hn,d2,ho,b7,b8,d3,hp,hq,d4,d5,d6,b9,ca,d7 int32
var hr,hs,d8,d9,ea,eb,H,cb,I,ec,ed,h,s,ee,cc,as int32
var ht,ef,hu,hv,hw,cd,ce,eg,J,cf,eh,ei,ej,hx,ek,cg int32
var hy,at,hz,ch,au,hA,hB,hC,hD,hE,el,ci,hF,av,em,cj int32
var en,ck,hG,K,hH,cl,aw,hI,hJ,hK,hL,hM,eo,cm,hN,ax int32
var ep,cn,eq,L,ay,co,N,er,az,aA,es,et,eu,ev,aB,aC int32
var ew,ex,aD,aE,cp,aF,ey,ez,aG,O,eA,eB,aH,hO,eC,hP int32
var aI,eD,aJ,eE,aK,eF,P,eG,cq,cr,eH,t,cs,ct,eI,Q int32
var cu,eJ,R,cv,eK,cw,eL,aL,cx,aM,eM,aN,eN,aO,eO,cy int32
var eP,aP,eQ,cz,eR,aQ,cA,eS,aR,eT,cB,eU,S,hQ,aS,hR int32
var cC,aT,hS,hT,hU,hV,hW,eV,cD,hX,aU,eW,cE,eX,cF,hY int32
var eY,hZ,T,h0,cG,aV,h1,h2,h3,h4,h5,eZ,cH,h6,aW,e0 int32
var cI,e1,U,e2,V,cJ,cK,k,e3,aX,e4,e5,cL,h7,h8,aY int32
var e6,e7,cM,aZ,e8,h9,a0,e9,cN,a1,fa,a2,fb,a3,fc,cO int32
var fd,a4,fe,cP,ff,a5,cQ,fg,a6,fh,cR,fi,W,ia,a7,ib int32
var cS,a8,ic,id,ie,ig,ih,fj,cT,ii,a9,fk,cU,fl,cV,ij int32
var fm,ik,u,X,il,cW,im,in,io,ip,iq,fn,cX,ir,ba,fo int32
var cY,fp,cZ,is,fq,it,Y,iu,c0,bb,iv,iw,ix,iy,iz,fr int32
var c1,iA,bc,fs,c2,ft,Z,c3,c4,aa,c5,c6,c7,j,fu,bd int32
var fv,fw,fx,iB,iC,be,fy,fz,c8,ab,iD,bf,fA,c9,fB,bg int32
var iE,da,bh,iF,iG,iH,iI,iJ,fC,db,iK,ac,fD,bi,fE,bj int32
var fF,bk,fG,fH,dc,fI,bl,fJ,fK,dd,fL,bm,de,fM,bn,fN int32
var fO,df,fP,d int32
f=0
fQ=m.G0
fR=m.G4
if fQ-fR<65536{goto M
}
fS=m.G0
b=fS-80
m.G0=b
fT= *_i32(a,uint32(l0)+20)
e=m.T0[fT].(func(*base.Module,int32,int32)int32)(m,l2,l3)
a=m.M
fU=m.ExcPending
if fU!=0{goto b
}
o=l1&1
if o&base.B2i32(127<uint32(e))!=0{d=f
goto a
}
fV= *_i32(a,uint32(l0))
c=m.T0[fV].(func(*base.Module,int32)int32)(m,l2)
a=m.M
fW=m.ExcPending
if fW!=0{goto b
}
*_i32(a,uint32(b)+8)=e
dg=0
fX=m.G0
v=fX-16
m.G0=v
*_i32(a,uint32(v)+12)=e
bo=v+12
fY=Fn36264(m,bo,2)
a=m.M
bp=255
ad=1
fZ=int32(*_u16(a,uint32(fY&bp<<(uint(ad)%32))+uint32(_consts[450])))
f0=Fn36264(m,bo,ad)
a=m.M
f1=int32(*_u16(a,uint32(f0&bp<<(uint(ad)%32))+uint32(_consts[451])))
f2=Fn36264(m,bo,dg)
a=m.M
f3=int32(*_u16(a,uint32(f2&bp<<(uint(ad)%32))+uint32(_consts[452])))
dh=fZ+f1+f3
if 2248<uint32(dh){i=dg
goto g
}
f4= *_i32(a,uint32(v)+12)
bq=dh<<3
f5= *_i32(a,uint32(bq)+uint32(_consts[453]))
if f4==f5{goto N
}
O:i=0
g:m.G0=v+16
if i==0{br=e
goto h
}
f7=int32(*_u16(a,uint32(i)+6))
if f7!=1{br=e
goto h
}
f8=int32(*_i16(a,uint32(i)+4))
f9= *_i32(a,uint32(f8<<2)+uint32(_consts[454]))
br=f9
h: *_i32(a,uint32(b)+20)=br
di=l1&1073741824
if di==0{goto c
}
ae=l2+c
if uint32(l3)<=uint32(ae){goto c
}
ga= *_i32(a,uint32(l0)+20)
n=m.T0[ga].(func(*base.Module,int32,int32)int32)(m,ae,l3)
a=m.M
gb=m.ExcPending
if gb!=0{goto b
}
*_i32(a,uint32(b)+12)=n
gc= *_i32(a,uint32(l0))
dj=m.T0[gc].(func(*base.Module,int32)int32)(m,ae)
a=m.M
gd=m.ExcPending
if gd!=0{goto b
}
dk=0
ge=m.G0
w=ge-16
m.G0=w
*_i32(a,uint32(w)+12)=n
bs=w+12
gf=Fn36264(m,bs,2)
a=m.M
bt=255
af=1
gg=int32(*_u16(a,uint32(gf&bt<<(uint(af)%32))+uint32(_consts[450])))
gh=Fn36264(m,bs,af)
a=m.M
gi=int32(*_u16(a,uint32(gh&bt<<(uint(af)%32))+uint32(_consts[451])))
gj=Fn36264(m,bs,dk)
a=m.M
gk=int32(*_u16(a,uint32(gj&bt<<(uint(af)%32))+uint32(_consts[452])))
dl=gg+gi+gk
if 2248<uint32(dl){x=dk
goto i
}
gl= *_i32(a,uint32(w)+12)
bu=dl<<3
gm= *_i32(a,uint32(bu)+uint32(_consts[453]))
if gl==gm{goto P
}
Q:x=0
i:m.G0=w+16
if x==0{bv=n
goto j
}
gp=int32(*_u16(a,uint32(x)+6))
if gp!=1{bv=n
goto j
}
gq=int32(*_i16(a,uint32(x)+4))
gr= *_i32(a,uint32(gq<<2)+uint32(_consts[454]))
bv=gr
j:l=dj+c
*_i32(a,uint32(b)+24)=bv
bw=dj+ae
if uint32(l3)<=uint32(bw){goto k
}
gs= *_i32(a,uint32(l0)+20)
y=m.T0[gs].(func(*base.Module,int32,int32)int32)(m,bw,l3)
a=m.M
gt=m.ExcPending
if gt!=0{goto b
}
*_i32(a,uint32(b)+16)=y
gu= *_i32(a,uint32(l0))
gv=m.T0[gu].(func(*base.Module,int32)int32)(m,bw)
a=m.M
gw=m.ExcPending
if gw!=0{goto b
}
dm=0
gx=m.G0
z=gx-16
m.G0=z
*_i32(a,uint32(z)+12)=y
bx=z+12
gy=Fn36264(m,bx,2)
a=m.M
by=255
ag=1
gz=int32(*_u16(a,uint32(gy&by<<(uint(ag)%32))+uint32(_consts[450])))
gA=Fn36264(m,bx,ag)
a=m.M
gB=int32(*_u16(a,uint32(gA&by<<(uint(ag)%32))+uint32(_consts[451])))
gC=Fn36264(m,bx,dm)
a=m.M
gD=int32(*_u16(a,uint32(gC&by<<(uint(ag)%32))+uint32(_consts[452])))
dn=gz+gB+gD
if 2248<uint32(dn){A=dm
goto l
}
gE= *_i32(a,uint32(z)+12)
bz=dn<<3
gF= *_i32(a,uint32(bz)+uint32(_consts[453]))
if gE==gF{goto R
}
S:A=0
l:m.G0=z+16
if A==0{bA=y
goto m
}
gH=int32(*_u16(a,uint32(A)+6))
if gH!=1{bA=y
goto m
}
gI=int32(*_i16(a,uint32(A)+4))
gJ= *_i32(a,uint32(gI<<2)+uint32(_consts[454]))
bA=gJ
m: *_i32(a,uint32(b)+28)=bA
ah=b+20
do=8
bB=3
dp=base.I32_div_s(do,bB)
gK= *_i32(a,uint32(ah+dp<<2))
dq=255
gL=int32(*_u8(a,uint32(int32(uint32(gK)>>(uint(16-(do-dp*bB)<<(uint(bB)%32))%32))&255&dq)+uint32(_consts[455])))
dr=5
bC=3
ds=base.I32_div_s(dr,bC)
gM= *_i32(a,uint32(ah+ds<<2))
dt=255
gN=int32(*_u8(a,uint32(int32(uint32(gM)>>(uint(16-(dr-ds*bC)<<(uint(bC)%32))%32))&dq&dt)+uint32(_consts[455])))
bD=2
bE=3
du=base.I32_div_s(bD,bE)
gO= *_i32(a,uint32(ah+du<<(uint(bD)%32)))
gP=int32(*_u8(a,uint32(int32(uint32(gO)>>(uint(16-(bD-du*bE)<<(uint(bE)%32))%32))&dt&255)+uint32(_consts[455])))
dv=gL+gN+gP
if uint32(dv)<=13{goto T
}
B= -1
U:if B<0{goto k
}
p=gv+l
ai=B<<2
C= *_i32(a,uint32(ai)+uint32(_consts[456]))
if 0<C{goto V
}
bL=0
W:gX= *_i32(a,uint32(ai)+uint32(_consts[457]))
*_i32(a,uint32(b)+32)=gX
ak=b+32
gY=Fn36264(m,ak,2)
a=m.M
bM=255
al=1
gZ=int32(*_u16(a,uint32(gY&bM<<(uint(al)%32))+uint32(_consts[458])))
g0=Fn36264(m,ak,al)
a=m.M
g1=int32(*_u16(a,uint32(g0&bM<<(uint(al)%32))+uint32(_consts[459])))
g2=Fn36264(m,ak,0)
a=m.M
g3=int32(*_u16(a,uint32(g2&bM<<(uint(al)%32))+uint32(_consts[459])))
dL=gZ+g1+g3
if 1846<uint32(dL){am= -1
goto n
}
bN=int32(*_i16(a,uint32(dL<<1)+uint32(_consts[460])))
if 0<=bN{goto X
}
Y:am= -1
n:if 0<=am{goto Z
}
bP=1
aa:g5= *_i32(a,uint32(ai)+uint32(_consts[461]))
*_i32(a,uint32(b)+48)=g5
r=1
E=b+48
g6=Fn36264(m,E,2)
a=m.M
bQ=255
g7=int32(*_u16(a,uint32(g6&bQ<<(uint(r)%32))+uint32(_consts[458])))
g8=Fn36264(m,E,r)
a=m.M
g9=int32(*_u16(a,uint32(g8&bQ<<(uint(r)%32))+uint32(_consts[459])))
ha=Fn36264(m,E,0)
a=m.M
hb=int32(*_u16(a,uint32(ha&bQ<<(uint(r)%32))+uint32(_consts[459])))
dO=g7+g9+hb
if 1846<uint32(dO){an= -1
goto o
}
bR=int32(*_i16(a,uint32(dO<<1)+uint32(_consts[460])))
if 0<=bR{goto ab
}
ac:an= -1
o:if 0<=an{goto ad
}
bT=r
ae:hd= *_i32(a,uint32(ai)+uint32(_consts[462]))
*_i32(a,uint32(b)+64)=hd
F=b- -64
he=Fn36264(m,F,2)
a=m.M
bU=255
ao=1
hf=int32(*_u16(a,uint32(he&bU<<(uint(ao)%32))+uint32(_consts[458])))
hg=Fn36264(m,F,ao)
a=m.M
hh=int32(*_u16(a,uint32(hg&bU<<(uint(ao)%32))+uint32(_consts[459])))
hi=Fn36264(m,F,0)
a=m.M
hj=int32(*_u16(a,uint32(hi&bU<<(uint(ao)%32))+uint32(_consts[459])))
dR=hf+hh+hj
if 1846<uint32(dR){ap= -1
goto p
}
bV=int32(*_i16(a,uint32(dR<<1)+uint32(_consts[460])))
if 0<=bV{goto af
}
ag:ap= -1
p:if 0<=ap{goto ah
}
bX=r
ai:if bP<=0{goto aj
}
bY=bL
bZ=f
ak:if base.B2i32(bT<=0)==0{goto al
}
b4=bY
am:dZ=bZ+1
if dZ!=bP{bY=b4
bZ=dZ
goto ak
}
d=b4
a:m.G0=b+80
return d
M:base.Wasm_trap_unreachable()
for{}
b:return 0
N:f6=int32(*_i16(a,uint32(bq)+uint32(_consts[463])))
if 0<=f6{i=bq+26554112
goto g
}
goto O
c:if i!=0{goto an
}
bg=b+8
iE=Fn36264(m,bg,2)
a=m.M
da=255
bh=1
iF=int32(*_u16(a,uint32(iE&da<<(uint(bh)%32))+uint32(_consts[458])))
iG=Fn36264(m,bg,bh)
a=m.M
iH=int32(*_u16(a,uint32(iG&da<<(uint(bh)%32))+uint32(_consts[459])))
iI=Fn36264(m,bg,0)
a=m.M
iJ=int32(*_u16(a,uint32(iI&da<<(uint(bh)%32))+uint32(_consts[459])))
fC=iF+iH+iJ
if 1846<uint32(fC){ac= -1
goto q
}
db=int32(*_i16(a,uint32(fC<<1)+uint32(_consts[460])))
if 0<=db{goto ao
}
ap:ac= -1
q:if ac<0{d=f
goto a
}
fD=ac<<2
bi= *_i32(a,uint32(fD)+uint32(_consts[464]))
if bi<=0{d=f
goto a
}
fE=0
if bi!=1{goto aq
}
fM=fE
bn=f
ar:fN= *_i32(a,uint32(fD+27934120+fM<<2))
if 127<uint32(fN){goto as
}
fO=0
at:if fO!=0{d=bn
goto a
}
df=l4+bn*20
*_i32(a,uint32(df)+8)=fN
fP=1
*_i32(a,uint32(df)+4)=fP
*_i32(a,uint32(df))=c
d=bn+fP
goto a
P:gn=int32(*_i16(a,uint32(bu)+uint32(_consts[463])))
if 0<=gn{x=bu+26554112
goto i
}
goto Q
k:b5=b+20
d0=5
b6=3
d1=base.I32_div_s(d0,b6)
hn= *_i32(a,uint32(b5+d1<<2))
d2=255
ho=int32(*_u8(a,uint32(int32(uint32(hn)>>(uint(16-(d0-d1*b6)<<(uint(b6)%32))%32))&255&d2)+uint32(_consts[465])))
b7=2
b8=3
d3=base.I32_div_s(b7,b8)
hp= *_i32(a,uint32(b5+d3<<(uint(b7)%32)))
hq=int32(*_u8(a,uint32(int32(uint32(hp)>>(uint(16-(b7-d3*b8)<<(uint(b8)%32))%32))&d2&255)+uint32(_consts[465])))
d4=ho+hq
if uint32(d4)<=58{goto au
}
H= -1
av:if H<0{goto c
}
cb=H<<2
I= *_i32(a,uint32(cb)+uint32(_consts[466]))
if 0<I{goto aw
}
cg=0
ax:hy= *_i32(a,uint32(cb)+uint32(_consts[467]))
*_i32(a,uint32(b)+32)=hy
at=b+32
hz=Fn36264(m,at,2)
a=m.M
ch=255
au=1
hA=int32(*_u16(a,uint32(hz&ch<<(uint(au)%32))+uint32(_consts[458])))
hB=Fn36264(m,at,au)
a=m.M
hC=int32(*_u16(a,uint32(hB&ch<<(uint(au)%32))+uint32(_consts[459])))
hD=Fn36264(m,at,0)
a=m.M
hE=int32(*_u16(a,uint32(hD&ch<<(uint(au)%32))+uint32(_consts[459])))
el=hA+hC+hE
if 1846<uint32(el){av= -1
goto r
}
ci=int32(*_i16(a,uint32(el<<1)+uint32(_consts[460])))
if 0<=ci{goto ay
}
az:av= -1
r:if 0<=av{goto aA
}
ck=1
aB:hG= *_i32(a,uint32(cb)+uint32(_consts[468]))
*_i32(a,uint32(b)+48)=hG
K=b+48
hH=Fn36264(m,K,2)
a=m.M
cl=255
aw=1
hI=int32(*_u16(a,uint32(hH&cl<<(uint(aw)%32))+uint32(_consts[458])))
hJ=Fn36264(m,K,aw)
a=m.M
hK=int32(*_u16(a,uint32(hJ&cl<<(uint(aw)%32))+uint32(_consts[459])))
hL=Fn36264(m,K,0)
a=m.M
hM=int32(*_u16(a,uint32(hL&cl<<(uint(aw)%32))+uint32(_consts[459])))
eo=hI+hK+hM
if 1846<uint32(eo){ax= -1
goto s
}
cm=int32(*_i16(a,uint32(eo<<1)+uint32(_consts[460])))
if 0<=cm{goto aC
}
aD:ax= -1
s:if ax<0{goto aE
}
ep=ax<<2
cn= *_i32(a,uint32(ep)+uint32(_consts[464]))
if cn<=0{goto t
}
eq=cn<<2
if eq==0{goto t
}
base.MemoryCopy(m,b+52,ep+27934120,eq)
t:L=cn+1
aF:if ck<=0{goto aG
}
ay=cg
co=0
aH:if L<=0{O=ay
goto d
}
N= *_i32(a,uint32(b+32+co<<2))
er=0
if L!=1{goto aI
}
aF=ay
ey=er
aJ:ez= *_i32(a,uint32(K+ey<<2))
if base.B2i32(N==e)&base.B2i32(n==ez)!=0{O=aF
goto d
}
aG=l4+aF*20
*_i32(a,uint32(aG)+12)=ez
*_i32(a,uint32(aG)+8)=N
*_i32(a,uint32(aG)+4)=2
*_i32(a,uint32(aG))=l
O=aF+1
d:eA=co+1
if eA!=ck{ay=O
co=eA
goto aH
}
d=O
goto a
R:gG=int32(*_i16(a,uint32(bz)+uint32(_consts[463])))
if 0<=gG{A=bz+26554112
goto l
}
goto S
T:dw=int32(*_i16(a,uint32(dv<<1)+uint32(_consts[469])))
bF=ah
bG=dw<<2+27952384
dx=3
aK:gQ= *_i32(a,uint32(bF))
gR= *_i32(a,uint32(bG))
if gQ==gR{goto aL
}
dA= -1
aM:if dA!=0{goto aN
}
dB=dw
aO:B=dB
goto U
aL:dy=4
dz=dx-1
if dz!=0{bF=bF+dy
bG=bG+dy
dx=dz
goto aK
}
dA=0
goto aM
aN:dB= -1
goto aO
V:dC=C&3
dD=0
if 4<=uint32(C){goto aP
}
bJ=dD
aQ:dG=2
D=l4+bJ*20
bK=B<<(uint(dG)%32)+bJ<<(uint(dG)%32)+27952400
dH=dC
aR: *_i32(a,uint32(D))=p
dI=4
dJ=1
*_i32(a,uint32(D+dI))=dJ
gW= *_i32(a,uint32(bK))
*_i32(a,uint32(D+8))=gW
dK=dH-dJ
if dK!=0{D=D+20
bK=bK+dI
dH=dK
goto aR
}
aS:bL=C
goto W
aP:g=l4
q=B<<2+27952412
dE=dD
aT: *_i32(a,uint32(g))=p
bH=4
aj=1
*_i32(a,uint32(g+bH))=aj
gS= *_i32(a,uint32(q-12))
*_i32(a,uint32(g+24))=aj
*_i32(a,uint32(g+20))=p
dF=8
*_i32(a,uint32(g+dF))=gS
gT= *_i32(a,uint32(q-dF))
*_i32(a,uint32(g+44))=aj
*_i32(a,uint32(g+40))=p
*_i32(a,uint32(g+28))=gT
gU= *_i32(a,uint32(q-bH))
*_i32(a,uint32(g- -64))=aj
*_i32(a,uint32(g+60))=p
*_i32(a,uint32(g+48))=gU
gV= *_i32(a,uint32(q))
*_i32(a,uint32(g+68))=gV
bI=dE+bH
if C&2147483644!=bI{g=g+80
q=q+16
dE=bI
goto aT
}
if dC==0{goto aS
}
bJ=bI
goto aQ
X:g4=Fn36263(m,ak,bN<<2+27934112,1)
a=m.M
if g4==0{am=bN
goto n
}
goto Y
Z:dM=am<<2
bO= *_i32(a,uint32(dM)+uint32(_consts[464]))
if bO<=0{goto u
}
dN=bO<<2
if dN==0{goto u
}
base.MemoryCopy(m,b+32|4,dM+27934120,dN)
u:bP=bO+1
goto aa
ab:hc=Fn36263(m,E,bR<<2+27934112,1)
a=m.M
if hc==0{an=bR
goto o
}
goto ac
ad:dP=an<<2
bS= *_i32(a,uint32(dP)+uint32(_consts[464]))
if bS<=0{goto v
}
dQ=bS<<2
if dQ==0{goto v
}
base.MemoryCopy(m,b+52,dP+27934120,dQ)
v:bT=bS+1
goto ae
af:hk=Fn36263(m,F,bV<<2+27934112,1)
a=m.M
if hk==0{ap=bV
goto p
}
goto ag
ah:dS=ap<<2
bW= *_i32(a,uint32(dS)+uint32(_consts[464]))
if bW<=0{goto w
}
dT=bW<<2
if dT==0{goto w
}
base.MemoryCopy(m,b+68,dS+27934120,dT)
w:bX=bW+1
goto ai
aj:d=bL
goto a
al:b0=bY
b1=0
aU:if 0<bX{goto aV
}
b3=b0
aW:dY=b1+1
if dY!=bT{b0=b3
b1=dY
goto aU
}
b4=b3
goto am
aV:dU= *_i32(a,uint32(b+32+bZ<<2))
dV= *_i32(a,uint32(E+b1<<2))
aq=F
ar=b0
dW=bX
aX:if base.B2i32(dU!=e)|base.B2i32(dV!=n)==0{goto aY
}
aZ:G=l4+ar*20
*_i32(a,uint32(G)+12)=dV
*_i32(a,uint32(G)+8)=dU
*_i32(a,uint32(G)+4)=3
*_i32(a,uint32(G))=p
hm= *_i32(a,uint32(aq))
*_i32(a,uint32(G)+16)=hm
b2=ar+1
a0:dX=dW-1
if dX!=0{aq=aq+4
ar=b2
dW=dX
goto aX
}
b3=b2
goto aW
aY:hl= *_i32(a,uint32(aq))
if hl==y{b2=ar
goto a0
}
goto aZ
au:d5=int32(*_i16(a,uint32(d4<<1)+uint32(_consts[470])))
d6=2
b9=b5
ca=d5<<(uint(d6)%32)+27951312
d7=d6
a1:hr= *_i32(a,uint32(b9))
hs= *_i32(a,uint32(ca))
if hr==hs{goto a2
}
ea= -1
a3:if ea!=0{goto a4
}
eb=d5
a5:H=eb
goto av
a2:d8=4
d9=d7-1
if d9!=0{b9=b9+d8
ca=ca+d8
d7=d9
goto a1
}
ea=0
goto a3
a4:eb= -1
goto a5
aw:ec=I&3
ed=0
if 4<=uint32(I){goto a6
}
ce=ed
a7:eg=2
J=l4+ce*20
cf=H<<(uint(eg)%32)+ce<<(uint(eg)%32)+27951324
eh=ec
a8: *_i32(a,uint32(J))=l
ei=4
ej=1
*_i32(a,uint32(J+ei))=ej
hx= *_i32(a,uint32(cf))
*_i32(a,uint32(J+8))=hx
ek=eh-ej
if ek!=0{J=J+20
cf=cf+ei
eh=ek
goto a8
}
a9:cg=I
goto ax
a6:h=l4
s=H<<2+27951336
ee=ed
ba: *_i32(a,uint32(h))=l
cc=4
as=1
*_i32(a,uint32(h+cc))=as
ht= *_i32(a,uint32(s-12))
*_i32(a,uint32(h+24))=as
*_i32(a,uint32(h+20))=l
ef=8
*_i32(a,uint32(h+ef))=ht
hu= *_i32(a,uint32(s-ef))
*_i32(a,uint32(h+44))=as
*_i32(a,uint32(h+40))=l
*_i32(a,uint32(h+28))=hu
hv= *_i32(a,uint32(s-cc))
*_i32(a,uint32(h- -64))=as
*_i32(a,uint32(h+60))=l
*_i32(a,uint32(h+48))=hv
hw= *_i32(a,uint32(s))
*_i32(a,uint32(h+68))=hw
cd=ee+cc
if I&2147483644!=cd{h=h+80
s=s+16
ee=cd
goto ba
}
if ec==0{goto a9
}
ce=cd
goto a7
ay:hF=Fn36263(m,at,ci<<2+27934112,1)
a=m.M
if hF==0{av=ci
goto r
}
goto az
aA:em=av<<2
cj= *_i32(a,uint32(em)+uint32(_consts[464]))
if cj<=0{goto x
}
en=cj<<2
if en==0{goto x
}
base.MemoryCopy(m,b+32|4,em+27934120,en)
x:ck=cj+1
goto aB
aC:hN=Fn36263(m,K,cm<<2+27934112,1)
a=m.M
if hN==0{ax=cm
goto s
}
goto aD
aE:L=1
goto aF
aG:d=cg
goto a
aI:az=b+52
aA=ay
es=er
bb:et=base.B2i32(N!=e)
eu=0
ev= *_i32(a,uint32(az-4))
if base.B2i32(et==eu)&base.B2i32(n==ev)==eu{goto bc
}
aC=aA
bd:ew=0
ex= *_i32(a,uint32(az))
if base.B2i32(et==ew)&base.B2i32(n==ex)==ew{goto be
}
aE=aC
bf:cp=es+2
if L&2147483646!=cp{az=az+8
aA=aE
es=cp
goto bb
}
if L&1==0{O=aE
goto d
}
aF=aE
ey=cp
goto aJ
bc:aB=l4+aA*20
*_i32(a,uint32(aB)+12)=ev
*_i32(a,uint32(aB)+8)=N
*_i32(a,uint32(aB)+4)=2
*_i32(a,uint32(aB))=l
aC=aA+1
goto bd
be:aD=l4+aC*20
*_i32(a,uint32(aD)+12)=ex
*_i32(a,uint32(aD)+8)=N
*_i32(a,uint32(aD)+4)=2
*_i32(a,uint32(aD))=l
aE=aC+1
goto bf
an:eB=int32(*_u16(a,uint32(i)+6))
if eB==1{goto bg
}
if di==0{d=f
goto a
}
aL=int32(*_i16(a,uint32(i)+4))
if eB==2{goto bh
}
cN=aL<<2
a1= *_i32(a,uint32(cN)+uint32(_consts[456]))
if a1<=0{W=f
goto e
}
fa=0
if a1!=1{goto bi
}
fg=fa
a6=f
bj:fh= *_i32(a,uint32(cN+27952400+fg<<2))
if fh==e{W=a6
goto e
}
cR=l4+a6*20
*_i32(a,uint32(cR)+8)=fh
fi=1
*_i32(a,uint32(cR)+4)=fi
*_i32(a,uint32(cR))=c
W=a6+fi
e:ia= *_i32(a,uint32(cN)+uint32(_consts[457]))
*_i32(a,uint32(b)+32)=ia
a7=b+32
ib=Fn36264(m,a7,2)
a=m.M
cS=255
a8=1
ic=int32(*_u16(a,uint32(ib&cS<<(uint(a8)%32))+uint32(_consts[458])))
id=Fn36264(m,a7,a8)
a=m.M
ie=int32(*_u16(a,uint32(id&cS<<(uint(a8)%32))+uint32(_consts[459])))
ig=Fn36264(m,a7,0)
a=m.M
ih=int32(*_u16(a,uint32(ig&cS<<(uint(a8)%32))+uint32(_consts[459])))
fj=ic+ie+ih
if 1846<uint32(fj){a9= -1
goto y
}
cT=int32(*_i16(a,uint32(fj<<1)+uint32(_consts[460])))
if 0<=cT{goto bk
}
bl:a9= -1
y:if 0<=a9{goto bm
}
cV=1
bn:ij=int32(*_i16(a,uint32(i)+4))
fm=2
ik= *_i32(a,uint32(ij<<(uint(fm)%32))+uint32(_consts[461]))
*_i32(a,uint32(b)+48)=ik
u=1
X=b+48
il=Fn36264(m,X,fm)
a=m.M
cW=255
im=int32(*_u16(a,uint32(il&cW<<(uint(u)%32))+uint32(_consts[458])))
in=Fn36264(m,X,u)
a=m.M
io=int32(*_u16(a,uint32(in&cW<<(uint(u)%32))+uint32(_consts[459])))
ip=Fn36264(m,X,0)
a=m.M
iq=int32(*_u16(a,uint32(ip&cW<<(uint(u)%32))+uint32(_consts[459])))
fn=im+io+iq
if 1846<uint32(fn){ba= -1
goto z
}
cX=int32(*_i16(a,uint32(fn<<1)+uint32(_consts[460])))
if 0<=cX{goto bo
}
bp:ba= -1
z:if 0<=ba{goto bq
}
cZ=u
br:is=int32(*_i16(a,uint32(i)+4))
fq=2
it= *_i32(a,uint32(is<<(uint(fq)%32))+uint32(_consts[462]))
*_i32(a,uint32(b)+64)=it
Y=b- -64
iu=Fn36264(m,Y,fq)
a=m.M
c0=255
bb=1
iv=int32(*_u16(a,uint32(iu&c0<<(uint(bb)%32))+uint32(_consts[458])))
iw=Fn36264(m,Y,bb)
a=m.M
ix=int32(*_u16(a,uint32(iw&c0<<(uint(bb)%32))+uint32(_consts[459])))
iy=Fn36264(m,Y,0)
a=m.M
iz=int32(*_u16(a,uint32(iy&c0<<(uint(bb)%32))+uint32(_consts[459])))
fr=iv+ix+iz
if 1846<uint32(fr){bc= -1
goto A
}
c1=int32(*_i16(a,uint32(fr<<1)+uint32(_consts[460])))
if 0<=c1{goto bs
}
bt:bc= -1
A:if 0<=bc{goto bu
}
Z=u
bv:if cV<=0{d=W
goto a
}
c3=W
c4=f
bw:if 0<cZ{goto bx
}
c9=c3
by:fB=c4+1
if fB!=cV{c3=c9
c4=fB
goto bw
}
d=c9
goto a
bg:aH=int32(*_i16(a,uint32(i)+4))
if o!=0{goto bz
}
bA:eC=1
*_i32(a,uint32(l4)+4)=eC
*_i32(a,uint32(l4))=c
hP= *_i32(a,uint32(aH<<2)+uint32(_consts[454]))
*_i32(a,uint32(l4)+8)=hP
aI=eC
bB:eD=aH<<2
aJ= *_i32(a,uint32(eD)+uint32(_consts[464]))
if aJ<=0{d=aI
goto a
}
eE=0
if aJ!=1{goto bC
}
eJ=eE
R=aI
bD:cv= *_i32(a,uint32(eD+27934120+eJ<<2))
if cv==e{d=R
goto a
}
eK=0
if base.B2i32(o==eK)|base.B2i32(uint32(cv)<128)==eK{d=R
goto a
}
cw=l4+R*20
*_i32(a,uint32(cw)+8)=cv
eL=1
*_i32(a,uint32(cw)+4)=eL
*_i32(a,uint32(cw))=c
d=R+eL
goto a
bz:hO= *_i32(a,uint32(aH<<2)+uint32(_consts[454]))
if 127<uint32(hO){aI=0
goto bB
}
goto bA
bC:aK=aH<<2+27934124
eF=eE
P=aI
bE:eG=base.B2i32(o==0)
cq= *_i32(a,uint32(aK-4))
if cq==e{t=P
goto B
}
if eG|base.B2i32(uint32(cq)<128)==0{t=P
goto B
}
cr=l4+P*20
*_i32(a,uint32(cr)+8)=cq
eH=1
*_i32(a,uint32(cr)+4)=eH
*_i32(a,uint32(cr))=c
t=P+eH
B:cs= *_i32(a,uint32(aK))
if cs==e{Q=t
goto C
}
if eG|base.B2i32(uint32(cs)<128)==0{Q=t
goto C
}
ct=l4+t*20
*_i32(a,uint32(ct)+8)=cs
eI=1
*_i32(a,uint32(ct)+4)=eI
*_i32(a,uint32(ct))=c
Q=t+eI
C:cu=eF+2
if aJ&2147483646!=cu{aK=aK+8
eF=cu
P=Q
goto bE
}
if aJ&1==0{d=Q
goto a
}
eJ=cu
R=Q
goto bD
bh:cx=aL<<2
aM= *_i32(a,uint32(cx)+uint32(_consts[466]))
if aM<=0{S=f
goto f
}
eM=0
if aM!=1{goto bF
}
eS=eM
aR=f
bG:eT= *_i32(a,uint32(cx+27951324+eS<<2))
if eT==e{S=aR
goto f
}
cB=l4+aR*20
*_i32(a,uint32(cB)+8)=eT
eU=1
*_i32(a,uint32(cB)+4)=eU
*_i32(a,uint32(cB))=c
S=aR+eU
f:hQ= *_i32(a,uint32(cx)+uint32(_consts[467]))
*_i32(a,uint32(b)+32)=hQ
aS=b+32
hR=Fn36264(m,aS,2)
a=m.M
cC=255
aT=1
hS=int32(*_u16(a,uint32(hR&cC<<(uint(aT)%32))+uint32(_consts[458])))
hT=Fn36264(m,aS,aT)
a=m.M
hU=int32(*_u16(a,uint32(hT&cC<<(uint(aT)%32))+uint32(_consts[459])))
hV=Fn36264(m,aS,0)
a=m.M
hW=int32(*_u16(a,uint32(hV&cC<<(uint(aT)%32))+uint32(_consts[459])))
eV=hS+hU+hW
if 1846<uint32(eV){aU= -1
goto D
}
cD=int32(*_i16(a,uint32(eV<<1)+uint32(_consts[460])))
if 0<=cD{goto bH
}
bI:aU= -1
D:if 0<=aU{goto bJ
}
cF=1
bK:hY=int32(*_i16(a,uint32(i)+4))
eY=2
hZ= *_i32(a,uint32(hY<<(uint(eY)%32))+uint32(_consts[468]))
*_i32(a,uint32(b)+48)=hZ
T=b+48
h0=Fn36264(m,T,eY)
a=m.M
cG=255
aV=1
h1=int32(*_u16(a,uint32(h0&cG<<(uint(aV)%32))+uint32(_consts[458])))
h2=Fn36264(m,T,aV)
a=m.M
h3=int32(*_u16(a,uint32(h2&cG<<(uint(aV)%32))+uint32(_consts[459])))
h4=Fn36264(m,T,0)
a=m.M
h5=int32(*_u16(a,uint32(h4&cG<<(uint(aV)%32))+uint32(_consts[459])))
eZ=h1+h3+h5
if 1846<uint32(eZ){aW= -1
goto E
}
cH=int32(*_i16(a,uint32(eZ<<1)+uint32(_consts[460])))
if 0<=cH{goto bL
}
bM:aW= -1
E:if aW<0{goto bN
}
e0=aW<<2
cI= *_i32(a,uint32(e0)+uint32(_consts[464]))
if cI<=0{goto F
}
e1=cI<<2
if e1==0{goto F
}
base.MemoryCopy(m,b+52,e0+27934120,e1)
F:U=cI+1
bO:if cF<=0{d=S
goto a
}
e2=0
V=S
cJ=e2
bP:if U<=0{a0=V
goto G
}
cK= *_i32(a,uint32(b+32+cJ<<2))
if U!=1{goto bQ
}
e7=0
cM=V
bR:aZ=l4+cM*20
*_i32(a,uint32(aZ)+8)=cK
e8=2
*_i32(a,uint32(aZ)+4)=e8
*_i32(a,uint32(aZ))=c
h9= *_i32(a,uint32(T+e7<<(uint(e8)%32)))
*_i32(a,uint32(aZ)+12)=h9
a0=cM+1
G:e9=cJ+1
if e9!=cF{V=a0
cJ=e9
goto bP
}
d=a0
goto a
bF:aN=aL<<2+27951328
eN=eM
aO=f
bS:eO= *_i32(a,uint32(aN-4))
if e!=eO{goto bT
}
aP=aO
bU:eQ= *_i32(a,uint32(aN))
if e!=eQ{goto bV
}
aQ=aP
bW:cA=eN+2
if aM&2147483646!=cA{aN=aN+8
eN=cA
aO=aQ
goto bS
}
if aM&1==0{S=aQ
goto f
}
eS=cA
aR=aQ
goto bG
bT:cy=l4+aO*20
*_i32(a,uint32(cy)+8)=eO
eP=1
*_i32(a,uint32(cy)+4)=eP
*_i32(a,uint32(cy))=c
aP=aO+eP
goto bU
bV:cz=l4+aP*20
*_i32(a,uint32(cz)+8)=eQ
eR=1
*_i32(a,uint32(cz)+4)=eR
*_i32(a,uint32(cz))=c
aQ=aP+eR
goto bW
bH:hX=Fn36263(m,aS,cD<<2+27934112,1)
a=m.M
if hX==0{aU=cD
goto D
}
goto bI
bJ:eW=aU<<2
cE= *_i32(a,uint32(eW)+uint32(_consts[464]))
if cE<=0{goto H
}
eX=cE<<2
if eX==0{goto H
}
base.MemoryCopy(m,b+32|4,eW+27934120,eX)
H:cF=cE+1
goto bK
bL:h6=Fn36263(m,T,cH<<2+27934112,1)
a=m.M
if h6==0{aW=cH
goto E
}
goto bM
bN:U=1
goto bO
bQ:k=l4+V*20
e3=0
aX=b+52
bX: *_i32(a,uint32(k))=c
e4=8
*_i32(a,uint32(k+e4))=cK
e5=4
cL=2
*_i32(a,uint32(k+e5))=cL
*_i32(a,uint32(k+28))=cK
*_i32(a,uint32(k+24))=cL
*_i32(a,uint32(k+20))=c
h7= *_i32(a,uint32(aX))
*_i32(a,uint32(k+32))=h7
h8= *_i32(a,uint32(aX-e5))
*_i32(a,uint32(k+12))=h8
aY=e3-cL
if e2-U&2147483646!=aY{k=k+40
e3=aY
aX=aX+e4
goto bX
}
e6=V-aY
if U&1==0{a0=e6
goto G
}
e7=0-aY
cM=e6
goto bR
bi:a2=aL<<2+27952404
fb=fa
a3=f
bY:fc= *_i32(a,uint32(a2-4))
if e!=fc{goto bZ
}
a4=a3
b0:fe= *_i32(a,uint32(a2))
if e!=fe{goto b1
}
a5=a4
b2:cQ=fb+2
if a1&2147483646!=cQ{a2=a2+8
fb=cQ
a3=a5
goto bY
}
if a1&1==0{W=a5
goto e
}
fg=cQ
a6=a5
goto bj
bZ:cO=l4+a3*20
*_i32(a,uint32(cO)+8)=fc
fd=1
*_i32(a,uint32(cO)+4)=fd
*_i32(a,uint32(cO))=c
a4=a3+fd
goto b0
b1:cP=l4+a4*20
*_i32(a,uint32(cP)+8)=fe
ff=1
*_i32(a,uint32(cP)+4)=ff
*_i32(a,uint32(cP))=c
a5=a4+ff
goto b2
bk:ii=Fn36263(m,a7,cT<<2+27934112,1)
a=m.M
if ii==0{a9=cT
goto y
}
goto bl
bm:fk=a9<<2
cU= *_i32(a,uint32(fk)+uint32(_consts[464]))
if cU<=0{goto I
}
fl=cU<<2
if fl==0{goto I
}
base.MemoryCopy(m,b+32|4,fk+27934120,fl)
I:cV=cU+1
goto bn
bo:ir=Fn36263(m,X,cX<<2+27934112,1)
a=m.M
if ir==0{ba=cX
goto z
}
goto bp
bq:fo=ba<<2
cY= *_i32(a,uint32(fo)+uint32(_consts[464]))
if cY<=0{goto J
}
fp=cY<<2
if fp==0{goto J
}
base.MemoryCopy(m,b+52,fo+27934120,fp)
J:cZ=cY+1
goto br
bs:iA=Fn36263(m,Y,c1<<2+27934112,1)
a=m.M
if iA==0{bc=c1
goto A
}
goto bt
bu:fs=bc<<2
c2= *_i32(a,uint32(fs)+uint32(_consts[464]))
if c2<=0{goto K
}
ft=c2<<2
if ft==0{goto K
}
base.MemoryCopy(m,b+68,fs+27934120,ft)
K:Z=c2+1
goto bv
bx:aa=c3
c5=0
b3:if Z<=0{bf=aa
goto L
}
c6= *_i32(a,uint32(X+c5<<2))
c7= *_i32(a,uint32(b+32+c4<<2))
if Z!=1{goto b4
}
fz=0
c8=aa
b5:ab=l4+c8*20
*_i32(a,uint32(ab)+12)=c6
*_i32(a,uint32(ab)+8)=c7
*_i32(a,uint32(ab)+4)=3
*_i32(a,uint32(ab))=c
iD= *_i32(a,uint32(Y+fz<<2))
*_i32(a,uint32(ab)+16)=iD
bf=c8+1
L:fA=c5+1
if fA!=cZ{aa=bf
c5=fA
goto b3
}
c9=bf
goto by
b4:j=l4+aa*20
fu=0
bd=b+68
b6: *_i32(a,uint32(j))=c
*_i32(a,uint32(j+12))=c6
fv=8
*_i32(a,uint32(j+fv))=c7
fw=4
fx=3
*_i32(a,uint32(j+fw))=fx
*_i32(a,uint32(j+32))=c6
*_i32(a,uint32(j+28))=c7
*_i32(a,uint32(j+24))=fx
*_i32(a,uint32(j+20))=c
iB= *_i32(a,uint32(bd))
*_i32(a,uint32(j+36))=iB
iC= *_i32(a,uint32(bd-fw))
*_i32(a,uint32(j+16))=iC
be=fu-2
if 0-Z&2147483646!=be{j=j+40
fu=be
bd=bd+fv
goto b6
}
fy=aa-be
if Z&1==0{bf=fy
goto L
}
fz=0-be
c8=fy
goto b5
ao:iK=Fn36263(m,bg,db<<2+27934112,1)
a=m.M
if iK==0{ac=db
goto q
}
goto ap
aq:bj=ac<<2+27934124
fF=fE
bk=f
b7:fG= *_i32(a,uint32(bj-4))
if 127<uint32(fG){goto b8
}
fH=0
b9:if fH==0{goto ca
}
bl=bk
cb:fJ= *_i32(a,uint32(bj))
if 127<uint32(fJ){goto cc
}
fK=0
cd:if fK==0{goto ce
}
bm=bl
cf:de=fF+2
if bi&2147483646!=de{bj=bj+8
fF=de
bk=bm
goto b7
}
if bi&1==0{d=bm
goto a
}
fM=de
bn=bm
goto ar
b8:fH=o
goto b9
ca:dc=l4+bk*20
*_i32(a,uint32(dc)+8)=fG
fI=1
*_i32(a,uint32(dc)+4)=fI
*_i32(a,uint32(dc))=c
bl=bk+fI
goto cb
cc:fK=o
goto cd
ce:dd=l4+bl*20
*_i32(a,uint32(dd)+8)=fJ
fL=1
*_i32(a,uint32(dd)+4)=fL
*_i32(a,uint32(dd))=c
bm=bl+fL
goto cf
as:fO=o
goto at
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
