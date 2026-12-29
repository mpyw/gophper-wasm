//go:build !arm64 && !amd64

package p79
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p78"
"math"
"unsafe"
)
func Fn167(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var gp,x,cG,cH,gq,gr,gs,cI,gt,cJ,gu,gv,g,h,cK,aU int32
var aV,gw,aa,aW,aX,aY,aZ,a0,a1,cL,gx,cM,gy,cN,a2,cO int32
var ab,a3,a4,gz,gA,gB,b,gC,gD,gE,e,gF,gG,cP,gH,gI int32
var gJ,gK,a5,ac,gL,gM,cQ,gN,ad,ae,af,ag,a6,a7,y,z int32
var i,cR,cS,a8,cT,cU,cV,cW,cX,cY,f,gO,cZ,gP,gQ,gR int32
var gS,gT,a9,ba,bb,ah,bc,bd,A,B,j,c0,c1,be,c2,G int32
var gU,c3,bf,bg,ai,bh,bi,bj,gV,bk,c4,gW,c5,bl,c6,c7 int32
var H,gX,c8,bm,bn,bo,gY,I,J,bp,c9,gZ,bq,g0,br,g1 int32
var g2,bs,g3,bt,aj,K,g4,da,bu,db,bv,g5,ak,L,bw,al int32
var bx,dc,g6,am,an,g7,by,dd,g8,bz,ao,de,g9,ha,ap,aq int32
var hb,bA,df,hc,bB,ar,dg,hd,he,dh,di,bC,bD,as,hf,bE int32
var hg,dj,hh,dk,hi,dl,q,hj,d,c,hk,dm,N,dn,do,hl int32
var hm,dp,at,hn,dq,dr,ho,hp,O,l,au,ds,dt,hq,bF,P int32
var av,du,dv,bG,aw,ax,dw,dx,dy,dz,dA,dB,bH,dC,o,dD int32
var bI,dE,dF,bJ,dG,dH,bK,dI,bL,ay,dJ,bM,dK,dL,dM,dN int32
var dO,dP,dQ,dR,bN,bO,dS,dT,r,bP,dU,dV,bQ,dW,dX,bR int32
var dY,bS,bT,dZ,bU,d0,d1,d2,d3,d4,d5,d6,d7,bV,d8,d9 int32
var ea,bW,hr,eb,hs,ec,ht,ed,hu,hv,s,hw,ee,Q,ef,eg int32
var eh,hx,hy,ei,az,hz,bX,ej,hA,hB,aA,R,bY,hC,aB,n int32
var aC,ek,el,hD,bZ,S,aD,em,en,b0,aE,aF,eo,ep,eq,er int32
var es,et,b1,eu,p,ev,b2,ew,ex,b3,ey,ez,b4,eA,b5,aG int32
var eB,b6,eC,eD,eE,eF,eG,eH,eI,eJ,b7,b8,eK,eL,t,b9 int32
var eM,eN,ca,eO,eP,cb,eQ,cc,cd,eR,ce,eS,eT,eU,eV,eW int32
var eX,eY,eZ,cf,e0,e1,e2,cg,e3,hE,ch,ci,e4,hF,e5,e6 int32
var hG,e7,hH,e8,hI,hJ,e9,hK,fa,fb,hL,fc,hM,fd,hN,hO int32
var fe,hP,ff,hQ,fg,hR,hS,hT,hU,fh,cj,hV,fi,hW,fj,hX int32
var fk,hY,hZ,fl,h0,fm,h1,fn,h2,h3,k,fo,aH,aI,fp,T int32
var aJ,h4,h5,aK,h6,h7,h8,fq,fr,h9,ck,fs,ft,fu,ia,fv int32
var ib,ic,id,fw,ie,fx,U,fy,V,aL,ig,ih,ii,ij,fz,fA int32
var ik,cl,fB,fC,fD,il,fE,im,in,io,fF,ip,fG,aM,fH,aN int32
var aO,cm,cn,co,cp,cq,C,W,cr,iq,fI,ir,fJ,is,it,fK int32
var iu,fL,iv,D,u,iw,ix,iy,iz,cs,ct int32
var cu,v,fM,fN,fO,fP,fQ,fR,fS,fT,iA,fU,fV,fW,iB,iC int64
var w,fX,fY,fZ,f0,f1,f2,f3,f4,cv,f5,cw,E,f6,f7,f8 int64
var aP,cx,f9,aQ,ga,cy,cz,cA,X,aR,F,gb,gc,gd,aS,cB int64
var ge,aT,gf,cC,cD,cE,Y,cF,Z,gg,gh,gi,gj,gk,gl,gm int64
var gn float64
_=iy
gp=m.G0
x=gp-32
m.G0=x
cG= *(*int32)(unsafe.Add(a,_consts[0]))
if cG!=0{goto H
}
cH=Fn11440(m)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=cH
Fn13253(m,cH,4,36,0)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
gs= *(*int32)(unsafe.Add(a,_consts[0]))
cI=gs
I:gt=Fn37997(m,l0)
a=m.M
cJ=Fn13251(m,cI,l0,gt)
a=m.M
if cJ!=0{goto J
}
gv=m.G0
g=gv-16
m.G0=g
h=x+12
*_i32(a,uint32(h))=0
cK= *_i32(a,uint32(l1)+4)
if cK!=0{goto K
}
L: *_i32(a,uint32(h))=6
D=0
u=x
h:m.G0=g+16
if D==0{goto M
}
iw= *(*int32)(unsafe.Add(a,_consts[0]))
ix=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(u)+24)=13
*_i32(a,uint32(u)+16)=D
iy=Fn13291(m,iw,l0,ix,u+16)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
cs=D
ct=u
n:m.G0=ct+32
return cs
H:cI=cG
goto I
a:return 0
J:gu= *_i32(a,uint32(cJ))
cs=gu
ct=x
goto n
N:gz= *_i32(a,uint32(l1)+8)
gA= *_i32(a,uint32(gz+aa<<3)+4)
gB= *_i32(a,uint32(l1)+12)
b=Fn11470(m,1,144)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
gD=Fn11471(m,l0)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
*_i32(a,uint32(b))=gD
e=gB+gA
gF=int32(*_u16(a,uint32(e)))
gG=int32(*_u8(a,uint32(e+2)))
cP=gF^18512|(gG^80)
if cP==0{goto O
}
gK= *_i32(a,uint32(e))
if gK!=1718180436{goto o
}
a5=int32(*_u8(a,uint32(e)+4))
switch a5-50{case 0:goto P
case 1:goto Q
case 2:goto R
default:}
if a5==0{ac=a5
goto e
}
o: *_i32(a,uint32(h))=5
b:Fn357(m,b)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
D=0
u=x
goto h
K:aU=cK-1
aV=0
S:gw= *_i32(a,uint32(l1)+8)
aa=int32(uint32(aU+aV)>>1)
aW= *_i32(a,uint32(gw+aa<<3))
aX=Fn37997(m,l0)
a=m.M
aY=Fn37997(m,aW)
a=m.M
if l0==aW{goto T
}
if uint32(aX)<uint32(aY){goto U
}
aZ=aY
V:if aZ==0{goto p
}
a0=l0
a1=aW
cL=aZ
W:gx=int32(*_u8(a,uint32(a0)))
cM=int32(*_u8(a,uint32(gx)+uint32(_consts[1])))
gy=int32(*_u8(a,uint32(a1)))
cN=int32(*_u8(a,uint32(gy)+uint32(_consts[1])))
if cM==cN{goto X
}
ab=cM-cN
q:if ab<0{goto Y
}
if ab==0{goto N
}
a3=aU
a4=aa+1
Z:if a4<=a3{aU=a3
aV=a4
goto S
}
goto L
T:ab=0
goto q
p:ab=aX-aY
goto q
U:aZ=aX
goto V
X:a2=1
cO=cL-a2
if cO!=0{a0=a0+a2
a1=a1+a2
cL=cO
goto W
}
goto p
Y:a3=aa-1
a4=aV
goto Z
aa:ad= *_i32(a,uint32(e)+20)
ae= *_i32(a,uint32(e)+24)
af= *_i32(a,uint32(e)+28)
ag= *_i32(a,uint32(e)+32)
a6= *_i32(a,uint32(e)+36)
a7= *_i32(a,uint32(e)+40)
y=16
z= -16711936
i=8
cR=int32(uint32((a7^base.I32_rotr(a7,y))&z)>>(uint(i)%32))^base.I32_rotr(a7,i)
*_i32(a,uint32(b)+24)=cR
cS=int32(uint32((a6^base.I32_rotr(a6,y))&z)>>(uint(i)%32))^base.I32_rotr(a6,i)
*_i32(a,uint32(b)+20)=cS
a8=int32(uint32((ag^base.I32_rotr(ag,y))&z)>>(uint(i)%32))^base.I32_rotr(ag,i)
*_i32(a,uint32(b)+16)=a8
cT=int32(uint32((af^base.I32_rotr(af,y))&z)>>(uint(i)%32))^base.I32_rotr(af,i)
*_i32(a,uint32(b)+12)=cT
cU=int32(uint32((ae^base.I32_rotr(ae,y))&z)>>(uint(i)%32))^base.I32_rotr(ae,i)
*_i32(a,uint32(b)+8)=cU
cV=int32(uint32((ad^base.I32_rotr(ad,y))&z)>>(uint(i)%32))^base.I32_rotr(ad,i)
*_i32(a,uint32(b)+4)=cV
cW=e+44
if ag!=0{goto ab
}
cX=cW
ac:cY=cS*6+cX+cR
if af|(ad|ae)!=0{goto ad
}
f=cY
ae:gO= *_i32(a,uint32(f))
cZ=f+4
gP=int32(*_u8(a,uint32(cZ)))
if gO^1718180436|(gP^50)==0{goto i
}
gQ= *_i32(a,uint32(f))
gR=int32(*_u8(a,uint32(cZ)))
if gQ^1718180436|(gR^51)==0{goto i
}
gS= *_i32(a,uint32(f))
gT=int32(*_u8(a,uint32(f+4)))
if gS^1718180436|(gT^52)==0{goto i
}
*_i32(a,uint32(h))=3
goto b
r:gN=0
*_u8(a,uint32(b)+106)=uint8(gN)
if 4294967292<uint32(cQ-5){goto aa
}
goto o
O:gH=int32(*_u8(a,uint32(e)+3))
gI=int32(*_u8(a,uint32(e)+4))
*_u8(a,uint32(b)+100)=uint8(base.B2i32(gI==1))
gJ=int32(*_u16(a,uint32(e)+5))
*_u16(a,uint32(b)+104)=uint16(gJ)
*_i32(a,uint32(g)+12)=e+4
cQ=gH-48
goto r
e:gL=16191
*_u16(a,uint32(b)+104)=uint16(gL)
gM=0
*_u8(a,uint32(b)+100)=uint8(gM)
cQ=ac
goto r
R:ac=4
goto e
Q:ac=3
goto e
P:ac=2
goto e
i:a9= *_i32(a,uint32(f)+20)
ba= *_i32(a,uint32(f)+24)
bb= *_i32(a,uint32(f)+28)
ah= *_i32(a,uint32(f)+32)
bc= *_i32(a,uint32(f)+36)
bd= *_i32(a,uint32(f)+40)
A=16
B= -16711936
j=8
*_i64(a,uint32(b)+72)=base.I64_extend_i32_u(int32(uint32((bd^base.I32_rotr(bd,A))&B)>>(uint(j)%32))^base.I32_rotr(bd,j))
c0=int32(uint32((bc^base.I32_rotr(bc,A))&B)>>(uint(j)%32))^base.I32_rotr(bc,j)
*_i64(a,uint32(b)+64)=base.I64_extend_i32_u(c0)
c1=int32(uint32((ah^base.I32_rotr(ah,A))&B)>>(uint(j)%32))^base.I32_rotr(ah,j)
*_i64(a,uint32(b)+56)=base.I64_extend_i32_u(c1)
*_i64(a,uint32(b)+48)=base.I64_extend_i32_u(int32(uint32((bb^base.I32_rotr(bb,A))&B)>>(uint(j)%32))^base.I32_rotr(bb,j))
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(int32(uint32((ba^base.I32_rotr(ba,A))&B)>>(uint(j)%32))^base.I32_rotr(ba,j))
*_i64(a,uint32(b)+32)=base.I64_extend_i32_u(int32(uint32((a9^base.I32_rotr(a9,A))&B)>>(uint(j)%32))^base.I32_rotr(a9,j))
*_i32(a,uint32(g)+12)=f+20
be=f+44
if ah==0{goto af
}
G=Fn11462(m,c1<<3)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
if G==0{goto ag
}
cu= *_i64(a,uint32(b)+56)
c3=base.I32_wrap_i64(cu)
bf=c3<<3
if bf!=0{goto ah
}
ai:bg=bf+be
*_i32(a,uint32(g)+12)=bg
if cu!=0{goto aj
}
ak:bj=Fn11462(m,c3)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
if bj==0{goto al
}
bk= *_i32(a,uint32(b)+56)
if bk!=0{goto am
}
an:c4=bk+bg
*_i32(a,uint32(g)+12)=c4
gW= *_i32(a,uint32(b)+64)
c5=bj
bl=c4
c6=G
c7=gW
ao: *_i32(a,uint32(b)+84)=c5
*_i32(a,uint32(b)+80)=c6
H=Fn11462(m,c7*6)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
if H==0{goto ap
}
c8= *_i32(a,uint32(b)+64)
bm=c8*6
if bm!=0{goto aq
}
ar:bn=bm+bl
*_i32(a,uint32(g)+12)=bn
bo=Fn11470(m,1,c8*20+40)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
*_i32(a,uint32(b)+88)=bo
if bo==0{dk=H
goto s
}
fU= *_i64(a,uint32(b)+64)
if fU!=0{goto as
}
at:Fn11415(m,H)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2= *_i32(a,uint32(b)+72)
bs=Fn11462(m,g2)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
*_i32(a,uint32(b)+92)=bs
if bs==0{goto au
}
bt= *_i32(a,uint32(b)+72)
if bt!=0{goto av
}
aw:aj=bt+bn
*_i32(a,uint32(g)+12)=aj
fV= *_i64(a,uint32(b)+48)
if fV!=0{goto ax
}
am=aj
ay:f4= *_i64(a,uint32(b)+40)
if f4!=0{goto az
}
ap=am
aA:f5= *_i64(a,uint32(b)+32)
if f5!=0{goto aB
}
dh=ap
aC:di=0
bC=dh+1
bD=di
aD:as=bD+1
hf=int32(*_u8(a,uint32(bD+bC)))
if hf!=10{bD=as
goto aD
}
bE=Fn11470(m,1,as)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
*_i32(a,uint32(b)+136)=bE
dj=as-1
if dj!=0{goto aE
}
aF: *_i32(a,uint32(g)+12)=bC+as
hh=int32(*_u8(a,uint32(bE)))
if hh!=0{goto aG
}
*_i32(a,uint32(h))=9
aH:if base.B2i32(cP!=di)==0{goto aI
}
gm=0
*_i64(a,uint32(b)+120)=gm
*_i64(a,uint32(b)+112)=gm
fJ=Fn11434(m)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
it=63
*_u16(a,uint32(fJ))=uint16(it)
*_i32(a,uint32(b)+128)=fJ
D=b
u=x
goto h
ab:cX=cW+a8<<2+a8
goto ac
ad:f=cY+cT<<3+cU+cV
goto ae
t: *_i32(a,uint32(h))=fL
goto b
u:Fn11415(m,G)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
fL=fK
goto t
af:c2=0
c5=c2
bl=be
c6=c2
c7=c0
goto ao
ag:fL=1
goto t
ah:base.MemoryCopy(m,G,be,bf)
goto ai
aj:ai=1
bh=G-8
aJ:bi=bh+8
v= *_i64(a,uint32(bi))
fM=56
fN=65280
fO=40
fP=16711680
fQ=24
fR=4278190080
fS=8
fT=v<<(uint(fM)%64)|v&fN<<(uint(fO)%64)|(v&fP<<(uint(fQ)%64)|v&fR<<(uint(fS)%64))|(int64(uint64(v)>>(uint(fS)%64))&fR|int64(uint64(v)>>(uint(fQ)%64))&fP|(int64(uint64(v)>>(uint(fO)%64))&fN|int64(uint64(v)>>(uint(fM)%64))))
*_i64(a,uint32(bi))=fT
if ai==1{goto aK
}
iA= *_i64(a,uint32(bh))
if!(iA<fT){fK=2
goto u
}
aK:if uint64(base.I64_extend_i32_u(ai))<uint64(cu){ai=ai+1
bh=bi
goto aJ
}
goto ak
al:fK=1
goto u
am:base.MemoryCopy(m,bj,bg,bk)
goto an
ap: *_i32(a,uint32(h))=1
goto b
aq:base.MemoryCopy(m,H,bl,bm)
goto ar
aG:dl=0
q= *_i32(a,uint32(b)+136)
hj=m.G0
d=hj-16
m.G0=d
c=Fn11470(m,1,48)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
*_i32(a,uint32(d)+12)=q
dm=int32(*_u8(a,uint32(q)))
if dm==60{goto aL
}
if uint32((dm&223-65)&255)<=25{goto aM
}
dq=q
aN:dr=dq-q
if dr<=0{goto j
}
ho=Fn11472(m,q,dr)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
O=ho
aO: *_i32(a,uint32(c))=O
if O==0{goto v
}
l=d+12
E=0
f6=4294967296
au= *_i32(a,uint32(l))
ds=int32(*_u8(a,uint32(au)))
switch ds-43{case 0:f7=f6
goto w
default:bF=ds
P=au
f8=f6
case 2:goto aP
}
aQ:if bF&255==48{goto aR
}
bG=P
aw=bF
aS:aP= -9999999
if uint32((aw-48)&255)<=9{goto aT
}
o=bG
dD=aw
cx=E
aU:if o==P{X=aP
goto f
}
if cx== -9999999{X=aP
goto f
}
if dD&255!=58{goto aV
}
bI=1
dE=o+bI
*_i32(a,uint32(l))=dE
dF=int32(*_u8(a,uint32(o)+1))
if dF==48{goto aW
}
bL=bI
ay=dF
dJ=dE
aX:if 9<uint32((ay-48)&255){goto aY
}
bM=bL
dK=ay
dL=0
aZ:dM=1
dN=o+bM+dM
*_i32(a,uint32(l))=dN
dO=10
dP=48
dQ=255
dR=dL*dO+(dK-dP)&dQ
bN=bM+dM
bO=int32(*_u8(a,uint32(dN)))
if uint32((bO-dP)&dQ)<uint32(dO){bM=bN
dK=bO
dL=dR
goto aZ
}
dS=bN
dT=bO
f9=base.I64_extend_i32_s(dR)
r=o+bN
a0:if dS==1{goto a1
}
aQ=f9
a2:if aQ== -9999999{X=aP
goto f
}
if dT&255!=58{goto a3
}
bP=1
dU=r+bP
*_i32(a,uint32(l))=dU
dV=int32(*_u8(a,uint32(r)+1))
if dV==48{goto a4
}
bS=bP
bT=dV
dZ=dU
a5:if 9<uint32((bT-48)&255){goto a6
}
bU=bS
d0=bT
d1=0
a7:d2=1
d3=r+bU+d2
*_i32(a,uint32(l))=d3
d4=10
d5=48
d6=255
d7=d1*d4+(d0-d5)&d6
bV=bU+d2
d8=int32(*_u8(a,uint32(d3)))
if uint32((d8-d5)&d6)<uint32(d4){bU=bV
d0=d8
d1=d7
goto a7
}
d9=bV
ga=base.I64_extend_i32_s(d7)
ea=r+bV
a8:if d9==1{goto a9
}
cy=ga
ba:if cy== -9999999{X=aP
goto f
}
bW=ea
cz=cy
cA=aQ
x:if bW==P{goto bb
}
X=f8*(cA*4294967236+cx*4294963696-cz)>>32
f:aR=X
bc: *_i64(a,uint32(c)+8)=aR
if aR== -9999999{goto bd
}
s= *_i32(a,uint32(d)+12)
hw=int32(*_u8(a,uint32(s)))
if hw==0{k=c
goto y
}
*_i64(a,uint32(c)+24)=aR+3600
ee=int32(*_u8(a,uint32(s)))
if ee==60{goto be
}
if uint32((ee&223-65)&255)<=25{goto bf
}
bX=s
bg:ej=bX-s
if ej<=0{goto k
}
hA=Fn11472(m,s,ej)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
aA=bX
R=hA
bh: *_i32(a,uint32(c)+16)=R
bY=c+16
if R==0{goto bi
}
aB=int32(*_u8(a,uint32(aA)))
if aB==0{ch=aA
ci=aB
goto z
}
if aB==44{ch=aA
ci=aB
goto z
}
n=d+12
F=0
gb=4294967296
aC= *_i32(a,uint32(n))
ek=int32(*_u8(a,uint32(aC)))
switch ek-43{case 0:gc=gb
goto A
default:bZ=ek
S=aC
gd=gb
case 2:goto bj
}
bk:if bZ&255==48{goto bl
}
b0=S
aE=bZ
bm:aS= -9999999
if uint32((aE-48)&255)<=9{goto bn
}
p=b0
ev=aE
cB=F
bo:if p==S{Y=aS
goto g
}
if cB== -9999999{Y=aS
goto g
}
if ev&255!=58{goto bp
}
b2=1
ew=p+b2
*_i32(a,uint32(n))=ew
ex=int32(*_u8(a,uint32(p)+1))
if ex==48{goto bq
}
b5=b2
aG=ex
eB=ew
br:if 9<uint32((aG-48)&255){goto bs
}
b6=b5
eC=aG
eD=0
bt:eE=1
eF=p+b6+eE
*_i32(a,uint32(n))=eF
eG=10
eH=48
eI=255
eJ=eD*eG+(eC-eH)&eI
b7=b6+eE
b8=int32(*_u8(a,uint32(eF)))
if uint32((b8-eH)&eI)<uint32(eG){b6=b7
eC=b8
eD=eJ
goto bt
}
eK=b7
eL=b8
ge=base.I64_extend_i32_s(eJ)
t=p+b7
bu:if eK==1{goto bv
}
aT=ge
bw:if aT== -9999999{Y=aS
goto g
}
if eL&255!=58{goto bx
}
b9=1
eM=t+b9
*_i32(a,uint32(n))=eM
eN=int32(*_u8(a,uint32(t)+1))
if eN==48{goto by
}
cc=b9
cd=eN
eR=eM
bz:if 9<uint32((cd-48)&255){goto bA
}
ce=cc
eS=cd
eT=0
bB:eU=1
eV=t+ce+eU
*_i32(a,uint32(n))=eV
eW=10
eX=48
eY=255
eZ=eT*eW+(eS-eX)&eY
cf=ce+eU
e0=int32(*_u8(a,uint32(eV)))
if uint32((e0-eX)&eY)<uint32(eW){ce=cf
eS=e0
eT=eZ
goto bB
}
e1=cf
gf=base.I64_extend_i32_s(eZ)
e2=t+cf
bC:if e1==1{goto bD
}
cC=gf
bE:if cC== -9999999{Y=aS
goto g
}
cg=e2
cD=cC
cE=aT
B:if cg==S{goto bF
}
Y=gd*(cE*4294967236+cB*4294963696-cD)>>32
g:cF=Y
bG: *_i64(a,uint32(c)+24)=cF
if cF== -9999999{goto bH
}
e3= *_i32(a,uint32(d)+12)
hE=int32(*_u8(a,uint32(e3)))
ch=e3
ci=hE
z:if ci&255==44{goto bI
}
e4= *_i32(a,uint32(c))
if e4!=0{goto bJ
}
e6=R
bK:Fn11415(m,e6)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
bL:e7= *_i32(a,uint32(c)+32)
if e7!=0{goto bM
}
bN:e8= *_i32(a,uint32(c)+36)
if e8==0{goto c
}
Fn11415(m,e8)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
Fn11415(m,c)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
d:k=0
y:m.G0=d+16
*_i32(a,uint32(b)+140)=k
fo=0
if k==fo{aM=fo
goto l
}
aH= *_i32(a,uint32(b)+88)
aI= *_i32(a,uint32(k))
fp= *_i32(a,uint32(k)+8)
Z= *_i64(a,uint32(b)+64)
if Z!=0{goto bO
}
bP: *_i32(a,uint32(k)+40)= -9999999
h8= *_i32(a,uint32(b)+92)
fq=h8
bQ:fr=aH+base.I32_wrap_i64(Z)*20
*_i32(a,uint32(fr)+4)=0
*_i32(a,uint32(fr))=fp
h9=Fn37997(m,aI)
a=m.M
ck= *_i32(a,uint32(b)+72)
fs=h9+ck
ft=fs+1
fu=Fn11463(m,fq,ft)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
*_i32(a,uint32(b)+92)=fu
fv=Fn37997(m,aI)
a=m.M
if fv!=0{goto bR
}
bS: *_i64(a,uint32(b)+72)=base.I64_extend_i32_u(ft)
ib= *_i32(a,uint32(b)+92)
ic=0
*_u8(a,uint32(ib+fs))=uint8(ic)
gi= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+64)=gi+1
id= *_i32(a,uint32(b)+140)
fw=base.I32_wrap_i64(gi)
*_i32(a,uint32(id)+40)=fw
ie= *_i32(a,uint32(b)+88)
fx=ie+fw*20
*_i64(a,uint32(fx)+12)=0
*_i32(a,uint32(fx)+8)=ck
aM=1
l:if aM!=0{goto aH
}
*_i32(a,uint32(h))=8
goto b
s:Fn11415(m,dk)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
*_i32(a,uint32(h))=1
goto b
as:I=H
J=bo
bp=1
bT:c9=4
gZ=int32(*_u8(a,uint32(I+c9)))
*_i32(a,uint32(J+c9))=gZ
bq=8
g0=int32(*_u8(a,uint32(I+5)))
*_i32(a,uint32(J+bq))=g0
br= *_i32(a,uint32(I))
*_i32(a,uint32(J))=int32(uint32((br^base.I32_rotr(br,int32(16)))&-16711936)>>(uint(bq)%32))^base.I32_rotr(br,bq)
if uint64(base.I64_extend_i32_u(bp))<uint64(fU){I=I+6
J=J+20
bp=bp+1
goto bT
}
goto at
au: *_i32(a,uint32(h))=4
goto b
av:base.MemoryCopy(m,bs,bn,bt)
goto aw
ax:K=Fn11462(m,base.I32_wrap_i64(fV)*12)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
if K==0{goto bU
}
da= *_i32(a,uint32(b)+48)
bu=da*12
if bu!=0{goto bV
}
bW:db=bu+aj
*_i32(a,uint32(g)+12)=db
bv=Fn11462(m,da<<4)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
*_i32(a,uint32(b)+96)=bv
if bv==0{dk=K
goto s
}
fW= *_i64(a,uint32(b)+48)
if fW!=0{goto bX
}
bY:Fn11415(m,K)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
am=db
goto ay
bU: *_i32(a,uint32(h))=1
goto b
bV:base.MemoryCopy(m,K,aj,bu)
goto bW
bX:ak=bv
L=K
bw=1
bZ:al=8
bx= *_i32(a,uint32(L+al))
dc=16
*_i32(a,uint32(ak+al))=int32(uint32((bx^base.I32_rotr(bx,dc))&-16711936)>>(uint(al)%32))^base.I32_rotr(bx,al)
iB=int64(*_i32(a,uint32(L)))
iC=int64(*_u32(a,uint32(L+4)))
w=iB+iC<<32
fX=56
fY=65280
fZ=40
f0=16711680
f1=24
f2=4278190080
f3=8
*_i64(a,uint32(ak))=w<<(uint(fX)%64)|w&fY<<(uint(fZ)%64)|(w&f0<<(uint(f1)%64)|w&f2<<(uint(f3)%64))|(int64(uint64(w)>>(uint(f3)%64))&f2|int64(uint64(w)>>(uint(f1)%64))&f0|(int64(uint64(w)>>(uint(fZ)%64))&fY|int64(uint64(w)>>(uint(fX)%64))))
if uint64(base.I64_extend_i32_u(bw))<uint64(fW){ak=ak+dc
L=L+12
bw=bw+1
goto bZ
}
goto bY
az:an=Fn11462(m,base.I32_wrap_i64(f4))
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if an==0{goto b0
}
cv= *_i64(a,uint32(b)+40)
by=base.I32_wrap_i64(cv)
if by!=0{goto b1
}
b2:dd=by+am
*_i32(a,uint32(g)+12)=dd
if cv!=0{goto b3
}
b4:Fn11415(m,an)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
ap=dd
goto aA
b0: *_i32(a,uint32(h))=1
goto b
b1:base.MemoryCopy(m,an,am,by)
goto b2
b3:g8= *_i32(a,uint32(b)+88)
bz=g8+12
ao=1
b5:de=1
g9=int32(*_u8(a,uint32(ao+an-de)))
*_i32(a,uint32(bz))=g9
if uint64(base.I64_extend_i32_u(ao))<uint64(cv){bz=bz+20
ao=ao+de
goto b5
}
goto b4
aB:aq=Fn11462(m,base.I32_wrap_i64(f5))
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if aq==0{goto b6
}
cw= *_i64(a,uint32(b)+32)
bA=base.I32_wrap_i64(cw)
if bA!=0{goto b7
}
b8:df=bA+ap
*_i32(a,uint32(g)+12)=df
if cw!=0{goto b9
}
ca:Fn11415(m,aq)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
dh=df
goto aC
b6: *_i32(a,uint32(h))=1
goto b
b7:base.MemoryCopy(m,aq,ap,bA)
goto b8
b9:hc= *_i32(a,uint32(b)+88)
bB=hc+16
ar=1
cb:dg=1
hd=int32(*_u8(a,uint32(ar+aq-dg)))
*_i32(a,uint32(bB))=hd
if uint64(base.I64_extend_i32_u(ar))<uint64(cw){bB=bB+20
ar=ar+dg
goto cb
}
goto ca
aE:base.MemoryCopy(m,bE,bC,dj)
goto aF
c:Fn11415(m,c)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
goto d
v:fl= *_i32(a,uint32(c)+16)
if fl!=0{goto cc
}
cd:fm= *_i32(a,uint32(c)+32)
if fm!=0{goto ce
}
cf:fn= *_i32(a,uint32(c)+36)
if fn==0{goto c
}
Fn11415(m,fn)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
goto c
C:if cj==0{goto D
}
Fn11415(m,cj)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
fi= *_i32(a,uint32(fh))
if fi==0{goto D
}
Fn11415(m,fi)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
D:fj= *_i32(a,uint32(c)+32)
if fj!=0{goto cg
}
ch:fk= *_i32(a,uint32(c)+36)
if fk==0{goto c
}
Fn11415(m,fk)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
Fn11415(m,c)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
goto d
k: *_i32(a,uint32(c)+16)=0
fh=c+16
cj=O
goto C
j: *_i32(a,uint32(c))=0
goto v
aL:N=dl
ci:dn=q+N
do=int32(*_u8(a,uint32(dn+1)))
if do==0{goto j
}
if do!=62{goto cj
}
*_i32(a,uint32(d)+12)=dn+2
if N<=0{goto j
}
hl=Fn11472(m,q+1,N)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
O=hl
goto aO
cj:N=N+1
goto ci
aM:dp=q
ck:at=dp+1
hn=int32(*_u8(a,uint32(at)))
if uint32((hn&223-65)&255)<26{dp=at
goto ck
}
*_i32(a,uint32(d)+12)=at
dq=at
goto aN
w:dt=au+1
*_i32(a,uint32(l))=dt
hq=int32(*_u8(a,uint32(au)+1))
bF=hq
P=dt
f8=f7
goto aQ
aP:f7= -4294967296
goto w
aR:av=P+1
cl: *_i32(a,uint32(l))=av
du=int32(*_u8(a,uint32(av)))
dv=av+1
if du==48{av=dv
goto cl
}
bG=dv-1
aw=du
goto aS
aT:ax=bG+1
dw=aw
dx=0
cm: *_i32(a,uint32(l))=ax
dy=10
dz=48
dA=255
dB=dx*dy+(dw-dz)&dA
bH=int32(*_u8(a,uint32(ax)))
dC=ax+1
if uint32((bH-dz)&dA)<uint32(dy){ax=dC
dw=bH
dx=dB
goto cm
}
o=dC-1
dD=bH
cx=base.I64_extend_i32_s(dB)
goto aU
aV:bW=o
cz=E
cA=E
goto x
aW:bJ=bI
cn:dG=1
dH=o+bJ+dG
*_i32(a,uint32(l))=dH
bK=bJ+dG
dI=int32(*_u8(a,uint32(dH)))
if dI==48{bJ=bK
goto cn
}
bL=bK
ay=dI
dJ=o+bK
goto aX
aY:dS=bL
dT=ay
f9=E
r=dJ
goto a0
a1:aQ= -9999999
goto a2
a3:bW=r
cz=E
cA=aQ
goto x
a4:bQ=bP
co:dW=1
dX=r+bQ+dW
*_i32(a,uint32(l))=dX
bR=bQ+dW
dY=int32(*_u8(a,uint32(dX)))
if dY==48{bQ=bR
goto co
}
bS=bR
bT=dY
dZ=r+bR
goto a5
a6:d9=bS
ga=E
ea=dZ
goto a8
a9:cy= -9999999
goto ba
bb:aR= -9999999
goto bc
bd:Fn11415(m,O)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
eb= *_i32(a,uint32(c)+16)
if eb!=0{goto cp
}
cq:ec= *_i32(a,uint32(c)+32)
if ec!=0{goto cr
}
cs:ed= *_i32(a,uint32(c)+36)
if ed==0{goto c
}
Fn11415(m,ed)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
Fn11415(m,c)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
goto d
cp:Fn11415(m,eb)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
goto cq
cr:Fn11415(m,ec)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
goto cs
be:Q=0
ct:ef=Q+s
eg=int32(*_u8(a,uint32(ef+1)))
if eg==0{goto k
}
if eg!=62{goto cu
}
eh=ef+2
*_i32(a,uint32(d)+12)=eh
if Q<=0{goto k
}
hx=Fn11472(m,s+1,Q)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
aA=eh
R=hx
goto bh
cu:Q=Q+1
goto ct
bf:ei=s
cv:az=ei+1
hz=int32(*_u8(a,uint32(az)))
if uint32((hz&223-65)&255)<26{ei=az
goto cv
}
*_i32(a,uint32(d)+12)=az
bX=az
goto bg
bi:hC= *_i32(a,uint32(c))
fh=bY
cj=hC
goto C
bI: *_i32(a,uint32(d)+12)=ch+1
fe=Fn363(m,d+12)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
*_i32(a,uint32(c)+32)=fe
if fe==0{goto m
}
ff= *_i32(a,uint32(d)+12)
hQ=int32(*_u8(a,uint32(ff)))
if hQ!=44{goto m
}
*_i32(a,uint32(d)+12)=ff+1
fg=Fn363(m,d+12)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
*_i32(a,uint32(c)+36)=fg
if fg==0{goto m
}
hS= *_i32(a,uint32(d)+12)
hT=int32(*_u8(a,uint32(hS)))
if hT==0{k=c
goto y
}
m:Fn361(m,c)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
goto d
bH:e9= *_i32(a,uint32(c))
if e9!=0{goto cw
}
fb=R
cx:Fn11415(m,fb)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
cy:fc= *_i32(a,uint32(c)+32)
if fc!=0{goto cz
}
cA:fd= *_i32(a,uint32(c)+36)
if fd==0{goto c
}
Fn11415(m,fd)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
Fn11415(m,c)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
goto d
A:el=aC+1
*_i32(a,uint32(n))=el
hD=int32(*_u8(a,uint32(aC)+1))
bZ=hD
S=el
gd=gc
goto bk
bj:gc= -4294967296
goto A
bl:aD=S+1
cB: *_i32(a,uint32(n))=aD
em=int32(*_u8(a,uint32(aD)))
en=aD+1
if em==48{aD=en
goto cB
}
b0=en-1
aE=em
goto bm
bn:aF=b0+1
eo=aE
ep=0
cC: *_i32(a,uint32(n))=aF
eq=10
er=48
es=255
et=ep*eq+(eo-er)&es
b1=int32(*_u8(a,uint32(aF)))
eu=aF+1
if uint32((b1-er)&es)<uint32(eq){aF=eu
eo=b1
ep=et
goto cC
}
p=eu-1
ev=b1
cB=base.I64_extend_i32_s(et)
goto bo
bp:cg=p
cD=F
cE=F
goto B
bq:b3=b2
cD:ey=1
ez=p+b3+ey
*_i32(a,uint32(n))=ez
b4=b3+ey
eA=int32(*_u8(a,uint32(ez)))
if eA==48{b3=b4
goto cD
}
b5=b4
aG=eA
eB=p+b4
goto br
bs:eK=b5
eL=aG
ge=F
t=eB
goto bu
bv:aT= -9999999
goto bw
bx:cg=t
cD=F
cE=aT
goto B
by:ca=b9
cE:eO=1
eP=t+ca+eO
*_i32(a,uint32(n))=eP
cb=ca+eO
eQ=int32(*_u8(a,uint32(eP)))
if eQ==48{ca=cb
goto cE
}
cc=cb
cd=eQ
eR=t+cb
goto bz
bA:e1=cc
gf=F
e2=eR
goto bC
bD:cC= -9999999
goto bE
bF:cF= -9999999
goto bG
bJ:Fn11415(m,e4)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
e5= *_i32(a,uint32(bY))
if e5==0{goto bL
}
e6=e5
goto bK
bM:Fn11415(m,e7)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
goto bN
cw:Fn11415(m,e9)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
fa= *_i32(a,uint32(bY))
if fa==0{goto cy
}
fb=fa
goto cx
cz:Fn11415(m,fc)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
goto cA
cg:Fn11415(m,fj)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
goto ch
cc:Fn11415(m,fl)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
goto cd
ce:Fn11415(m,fm)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
goto cf
cF:U= *_i32(a,uint32(k)+16)
if U!=0{goto cG
}
cH:aM=1
goto l
cI: *_i32(a,uint32(k)+40)=0-aJ
if aJ!=9999999{goto cF
}
fq=aK
goto bQ
bO:T=aH
gg=Z
aJ=dl
cJ:h4= *_i32(a,uint32(T))
if h4!=fp{goto E
}
h5= *_i32(a,uint32(T+4))
if h5!=0{goto E
}
aK= *_i32(a,uint32(b)+92)
h6= *_i32(a,uint32(T+8))
h7=Fn37990(m,aI,aK+h6)
a=m.M
if h7==0{goto cI
}
E:gh=gg-1
if gh!=0{T=T+20
gg=gh
aJ=aJ-1
goto cJ
}
goto bP
bR:base.MemoryCopy(m,ck+fu,aI,fv)
goto bS
F:fz=aH+base.I32_wrap_i64(Z)*20
fA=1
*_i32(a,uint32(fz)+4)=fA
*_i32(a,uint32(fz))=fy
ik=Fn37997(m,U)
a=m.M
cl= *_i32(a,uint32(b)+72)
fB=ik+cl
fC=fB+fA
fD=Fn11463(m,aK,fC)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
*_i32(a,uint32(b)+92)=fD
fE=Fn37997(m,U)
a=m.M
if fE!=0{goto cK
}
cL: *_i64(a,uint32(b)+72)=base.I64_extend_i32_u(fC)
im= *_i32(a,uint32(b)+92)
in=0
*_u8(a,uint32(im+fB))=uint8(in)
gl= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+64)=gl+1
io= *_i32(a,uint32(b)+140)
fF=base.I32_wrap_i64(gl)
*_i32(a,uint32(io)+44)=fF
ip= *_i32(a,uint32(b)+88)
fG=ip+fF*20
*_i64(a,uint32(fG)+12)=0
*_i32(a,uint32(fG)+8)=cl
aM=1
goto l
cG:fy= *_i32(a,uint32(k)+24)
V=aH
gj=Z
aL=0
cM:ig= *_i32(a,uint32(V))
if ig!=fy{goto G
}
ih= *_i32(a,uint32(V+4))
if ih!=1{goto G
}
ii= *_i32(a,uint32(V+8))
ij=Fn37990(m,U,aK+ii)
a=m.M
if ij==0{goto cN
}
G:gk=gj-1
if gk!=0{V=V+20
gj=gk
aL=aL-1
goto cM
}
*_i32(a,uint32(k)+44)= -9999999
goto F
cN: *_i32(a,uint32(k)+44)=0-aL
if aL==9999999{goto F
}
goto cH
cK:base.MemoryCopy(m,cl+fD,U,fE)
goto cL
aI:fH=12
aN=g+fH
aO= *_i32(a,uint32(aN))
cm= *_i32(a,uint32(aO)+8)
cn= *_i32(a,uint32(aO))
co= *_i32(a,uint32(aO)+4)
*_i32(a,uint32(aN))=aO+fH
cp=16
cq= -16711936
C=8
gn=float64(100000)
*_f64(a,uint32(b)+120)=base.F64_add(base.F64_div(base.F64_convert_i32_u(int32(uint32((co^base.I32_rotr(co,cp))&cq)>>(uint(C)%32))^base.I32_rotr(co,C)),gn),float64(-180))
*_f64(a,uint32(b)+112)=base.F64_add(base.F64_div(base.F64_convert_i32_u(int32(uint32((cn^base.I32_rotr(cn,cp))&cq)>>(uint(C)%32))^base.I32_rotr(cn,C)),gn),float64(-90))
W=int32(uint32((cm^base.I32_rotr(cm,cp))&cq)>>(uint(C)%32))^base.I32_rotr(cm,C)
cr=Fn11462(m,W+1)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
*_i32(a,uint32(b)+128)=cr
fI= *_i32(a,uint32(aN))
if W!=0{goto cO
}
cP: *_i32(a,uint32(aN))=fI+W
ir=0
*_u8(a,uint32(cr+W))=uint8(ir)
D=b
u=x
goto h
cO:base.MemoryCopy(m,cr,fI,W)
goto cP
M:cs=0
ct=u
goto n
}
func Fn394(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var cA,i,aT,cB,aU,ap,bx,by,bz,aq,bA,bB,aV,bC,aW,cC int32
var bD,cD,ar,G,cE,aX,bE,v,cF,bF,w,cG,bG,y,cH,as int32
var cI,cJ,cK,cL,cM,cN,aY,j,k,l,n,o,b,at,bH,ae int32
var bI,R,S,T,aZ,c,u,B,x,bJ,bK,bL,e,cO,cP,cQ int32
var au,a0,cR,g,a1,cS,av,H,aw,I,ax,J,ay,bM,U,a2 int32
var cT,bN,bO,a3,cU,cV,cW,cX,cY,cZ,a4,c0,bP,a5,a6,a7 int32
var bQ,a8,a9,az,aA,c1,c2,ba,c3,c4,c5,bb,c6,c7,c8,c9 int32
var da,db,dc,dd,bR,bS,af,de,df,dg,bT,dh,di,dj,dk,dl int32
var dm,dn,do,dp,dq,dr,ds,dt,du,dv,aB,dw,dx,dy,dz,bc int32
var dA,dB,dC,dD,V,C,bd,bU,bV,W,bW,K,bX,bY,L,X int32
var be,bZ,b0,ag,b1,bf,b2,b3,D,Y,bg,b4,b5,aC,b6,bh int32
var b7,b8,E,b9,dE,F,Z,dF,aD,ca,aE,bi,cb,aF,cc,N int32
var bj,cd,ah,dG,ce,ai,bk,cf,cg,aG,aH,dH,ch,aI,bl,ci int32
var bm,d,cj,aj,dI,ck,dJ,dK,z,bn,bo,cl,dL,bp,cm,dM int32
var dN,bq,dO,dP,cn,dQ,co,cp,dR,dS,aJ,dT,dU,dV,dW,br int32
var dX,dY,dZ,d0,d1,d2,bs,aK,d3,d4,d5,cq,cr,bt,bu,bv int32
var d6,cs,O,d7,d8,d9,ea,eb,ec,ed,aa,ak,al,am,an,ao int32
var A,aL,aM,aN,aO,aP,aQ,ct,cu,f,ee,ab,aR,bw,q,r int32
var s,t,p,h,ef,eg,cv,eh,cw,ei,ej,cx,ek,el,cy,em int32
var en,eo,ep,aS int32
var cz,ac,ad,P,eq,er,es,et,eu,ev,ew,ex,ey,Q,ez,eA int64
var eB,eC,eD,eE,eF,eG int64
cA=m.G0
i=cA-80
m.G0=i
base.MemoryFill(m,i,int32(0),int32(76))
aT=Fn11435(m)
a=m.M
cB=m.ExcPending
if cB!=0{goto c
}
cz=0
*_i64(a,uint32(aT))=cz
*_i64(a,uint32(aT)+8)=cz
*_i32(a,uint32(i)+36)=aT
aU=l0+l1-1
if l1!=0{goto z
}
aV=l0
bC=aU
A:aW=bC-aV
if aW<0{goto B
}
ar=aW+21
G=Fn11462(m,ar)
a=m.M
cE=m.ExcPending
if cE!=0{goto c
}
*_i32(a,uint32(i)+8)=G
if ar!=0{goto C
}
D:aX=aW+1
if aX!=0{goto E
}
F: *_i32(a,uint32(i)+16)=G
bE=G+ar
*_i32(a,uint32(i)+4)=bE
v=Fn368(m)
a=m.M
cF=m.ExcPending
if cF!=0{goto c
}
ac= -9999999
*_i64(a,uint32(v)+16)=ac
*_i64(a,uint32(v))=ac
*_i64(a,uint32(v)+212)=4294967296
bF=0
*_i32(a,uint32(v)+68)=bF
*_i32(a,uint32(v)+56)=bF
*_i64(a,uint32(v)+48)=0
*_i64(a,uint32(v)+40)=ac
*_i64(a,uint32(v)+32)=ac
*_i64(a,uint32(v)+24)=ac
*_i64(a,uint32(v)+8)=ac
*_i32(a,uint32(i)+40)=v
w=Fn368(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto c
}
ad= -9999999
*_i64(a,uint32(w)+16)=ad
*_i64(a,uint32(w))=ad
*_i64(a,uint32(w)+212)=4294967296
bG=0
*_i32(a,uint32(w)+68)=bG
*_i32(a,uint32(w)+56)=bG
*_i64(a,uint32(w)+48)=0
*_i64(a,uint32(w)+40)=ad
*_i64(a,uint32(w)+32)=ad
*_i64(a,uint32(w)+24)=ad
*_i64(a,uint32(w)+8)=ad
*_i32(a,uint32(i)+44)=w
y=Fn372(m)
a=m.M
cH=m.ExcPending
if cH!=0{goto c
}
*_i32(a,uint32(i)+48)=y
P=0
*_i64(a,uint32(y))=P
*_i64(a,uint32(y)+8)=P
*_i64(a,uint32(y)+16)=P
*_i64(a,uint32(y)+24)=P
*_i64(a,uint32(y)+32)=P
*_i64(a,uint32(y)+40)=P
as=0
*_i32(a,uint32(y)+64)=as
*_i64(a,uint32(y)+56)=P
*_i64(a,uint32(y)+72)= -9999999
*_i32(a,uint32(i)+52)=1
*_i32(a,uint32(i)+32)=as
*_i32(a,uint32(i)+20)=G
*_i32(a,uint32(i)+76)=as
if aX<as{q=l2
r=l3
s=l4
t=l5
p=l6
h=i
goto d
}
cI= *_i32(a,uint32(i)+64)
cJ= *_i32(a,uint32(i)+56)
cK= *_i32(a,uint32(i)+28)
cL= *_i32(a,uint32(i)+44)
cM= *_i32(a,uint32(i)+40)
cN= *_i32(a,uint32(i)+4)
aY=G
j=l2
k=l3
l=l4
n=l5
o=l6
b=i
at=cJ
bH=bE
ae=cI
bI=cK
R=cL
S=cM
T=cN
G:aZ=aY
c=aY
u=bH
B=bI
H:x=int32(*_u8(a,uint32(c)))
if uint32(x)<=44{goto I
}
if uint32(x)<=79{goto J
}
switch x-80{case 0:goto K
default:case 2:goto L
}
h:f=c+1
b:Fn395(m,b,8661049)
a=m.M
ee=m.ExcPending
if ee!=0{goto c
}
ab=f
aR=T
bw=B
r: *_i32(a,uint32(b)+32)=0
*_i32(a,uint32(b)+20)=ab
if 20<=aR-ab{aZ=ab
c=ab
u=aR
B=bw
goto H
}
q=j
r=k
s=l
t=n
p=o
h=b
d:ef= *_i32(a,uint32(h)+8)
Fn11415(m,ef)
a=m.M
eg=m.ExcPending
if eg!=0{goto c
}
cv= *_i32(a,uint32(h)+36)
if p!=0{goto M
}
Fn378(m,cv)
a=m.M
eh=m.ExcPending
if eh!=0{goto c
}
N:cw= *_i32(a,uint32(h)+40)
ei= *_i32(a,uint32(h)+68)
if ei!=0{goto O
}
Fn369(m,cw)
a=m.M
ej=m.ExcPending
if ej!=0{goto c
}
P:cx= *_i32(a,uint32(h)+44)
ek= *_i32(a,uint32(h)+72)
if ek!=0{goto Q
}
Fn369(m,cx)
a=m.M
el=m.ExcPending
if el!=0{goto c
}
R:cy= *_i32(a,uint32(h)+48)
em= *_i32(a,uint32(h)+56)
if em!=0{goto S
}
Fn373(m,cy)
a=m.M
en=m.ExcPending
if en!=0{goto c
}
T:eo= *_i32(a,uint32(h)+60)
if eo==0{aS=h
goto m
}
ep= *_i32(a,uint32(h)+52)
*_i32(a,uint32(t))=ep
aS=h
m:m.G0=aS+80
return
c:return
z:ap=l0
U:bx=ap+1
by=int32(*_u8(a,uint32(ap)))
if base.B2i32(by!=32)&base.B2i32(4<uint32((by-9)&255))!=0{goto V
}
if uint32(ap)<uint32(aU){ap=bx
goto U
}
V:bz=bx-1
aq=aU
W:bA=aq-1
if uint32(aq)<=uint32(bz){goto X
}
bB=int32(*_u8(a,uint32(aq)))
if base.B2i32(bB==32)|base.B2i32(uint32((bB-9)&255)<5)!=0{aq=bA
goto W
}
X:aV=bz
bC=bA+1
goto A
B:Fn395(m,i,8847847)
a=m.M
cC=m.ExcPending
if cC!=0{goto c
}
bD= *_i32(a,uint32(i)+36)
if l6!=0{goto Y
}
Fn378(m,bD)
a=m.M
cD=m.ExcPending
if cD!=0{goto c
}
aS=i
goto m
Y: *_i32(a,uint32(l6))=bD
aS=i
goto m
C:base.MemoryFill(m,G,int32(0),ar)
goto D
E:base.MemoryCopy(m,G,aV,aX)
goto F
k:ct=0
*_i32(a,uint32(A)+32)=ct
*_i32(a,uint32(A)+20)=aa
*_i32(a,uint32(A)+76)=ct
cu= *_i32(a,uint32(A)+4)
if 19<cu-aa{aY=aa
j=ak
k=al
l=am
n=an
o=ao
b=A
at=aL
bH=cu
ae=aM
bI=aN
R=aO
S=aP
T=aQ
goto G
}
q=ak
r=al
s=am
t=an
p=ao
h=A
goto d
s:aK=c+bs
d3=int32(*_u8(a,uint32(aK)+1))
if 6<=uint32((d3-48)&255){f=e
goto b
}
d4=int32(*_u8(a,uint32(aK)+2))
if 10<=uint32((d4-48)&255){f=e
goto b
}
d5=int32(*_u8(a,uint32(aK)+3))
if d5!=90{f=e
goto b
}
cq=at|ae
if cq!=0{goto Z
}
cr=68
aa:bt=1
*_i32(a,uint32(b+cr))=bt
bu=aK+4
*_i32(a,uint32(b)+16)=bu
bv=Fn11470(m,bt,bu-c+bt)
a=m.M
d6=m.ExcPending
if d6!=0{goto c
}
cs=bs+4
if cs!=0{goto ab
}
ac: *_i32(a,uint32(b)+76)=bv
if cq!=0{goto ad
}
O=S
ae:eB=Fn397(m,b+76,4)
a=m.M
d7=m.ExcPending
if d7!=0{goto c
}
*_i64(a,uint32(O))=eB
eC=Fn397(m,b+76,2)
a=m.M
d8=m.ExcPending
if d8!=0{goto c
}
*_i64(a,uint32(O)+8)=eC
eD=Fn397(m,b+76,2)
a=m.M
d9=m.ExcPending
if d9!=0{goto c
}
*_i64(a,uint32(O)+16)=eD
eE=Fn397(m,b+76,2)
a=m.M
ea=m.ExcPending
if ea!=0{goto c
}
*_i64(a,uint32(O)+24)=eE
eF=Fn397(m,b+76,2)
a=m.M
eb=m.ExcPending
if eb!=0{goto c
}
*_i64(a,uint32(O)+32)=eF
eG=Fn397(m,b+76,2)
a=m.M
ec=m.ExcPending
if ec!=0{goto c
}
*_i64(a,uint32(O)+40)=eG
*_i32(a,uint32(b)+64)=1
Fn11415(m,bv)
a=m.M
ed=m.ExcPending
if ed!=0{goto c
}
aa=bu
ak=j
al=k
am=l
an=n
ao=o
A=b
aL=at
aM=1
aN=B
aO=R
aP=S
aQ=T
goto k
t:dS=int32(*_u8(a,uint32(c)+7))
if dS!=45{f=e
goto b
}
aJ=int32(*_u8(a,uint32(c)+8))
if uint32(aJ)<48{f=e
goto b
}
if aJ!=48{goto af
}
dU=int32(*_u8(a,uint32(c)+9))
if uint32((dU-49)&255)<9{goto n
}
f=e
goto b
a: *_i32(a,uint32(b)+16)=d
cj=1
aj=Fn11470(m,cj,d-aZ+cj)
a=m.M
dI=m.ExcPending
if dI!=0{goto c
}
ck=d-c
if ck!=0{goto ag
}
ah: *_i32(a,uint32(b)+76)=aj+1
dJ=int32(*_u8(a,uint32(aj)+1))
dK= *_i32(a,uint32(b)+36)
z= *_i32(a,uint32(b)+48)
bn=dJ
bo=aj
cl=0
ai:if bn&255==84{goto aj
}
bp=cl
cm=bn
ak:if cm&255==0{goto al
}
Q=Fn396(m,b+76,12)
a=m.M
dN=m.ExcPending
if dN!=0{goto c
}
bq= *_i32(a,uint32(b)+76)
dO=int32(*_u8(a,uint32(bq)))
switch dO-68{case 0:goto am
default:case 4:goto an
case 9:goto ao
case 15:goto ap
case 19:goto aq
case 21:goto ar
}
Fn395(m,b,8666732)
a=m.M
dP=m.ExcPending
if dP!=0{goto c
}
e:cn=bq+1
*_i32(a,uint32(b)+76)=cn
dQ= *_i32(a,uint32(dK)+8)
if dQ!=0{goto u
}
co=int32(*_u8(a,uint32(cn)))
if co!=0{bn=co
bo=bq
cl=bp
goto ai
}
u:cp=1
*_i32(a,uint32(b)+56)=cp
Fn11415(m,aj)
a=m.M
dR=m.ExcPending
if dR!=0{goto c
}
aa=d
ak=j
al=k
am=l
an=n
ao=o
A=b
aL=cp
aM=ae
aN=B
aO=R
aP=S
aQ=T
goto k
i:Z=F+1
*_i32(a,uint32(b)+12)=Z
dF=int32(*_u8(a,uint32(F)+1))
if 9<uint32((dF-48)&255){goto as
}
aD=u-F
ca=2
if aD-ca<ca{q=j
r=k
s=l
t=n
p=o
h=b
goto d
}
aE=0
bi=aD-4
cb= -2
at:aF=F+aE
cc=aF+2
N=int32(*_u8(a,uint32(cc)))
if 72<uint32(N){goto au
}
if uint32(N)<48{goto av
}
if uint32(N)<58{goto aw
}
if N!=72{d=Z
goto a
}
ah=aF+3
*_i32(a,uint32(b)+12)=ah
dG=int32(*_u8(a,uint32(ah)))
if 9<uint32((dG-48)&255){d=ah
goto a
}
if aD-aE-4<2{q=j
r=k
s=l
t=n
p=o
h=b
goto d
}
ce=bi
ai=aF+4
ax:bk=int32(*_u8(a,uint32(ai)))
if uint32(bk)<=76{goto ay
}
switch bk-77{case 0:goto az
default:d=ah
goto a
case 6:bm=ai
goto o
}
aA:if be!=84{d=X
goto a
}
F=X
goto i
f:b9=E+1
dE=int32(*_u8(a,uint32(E)+1))
if dE!=84{d=b9
goto a
}
F=b9
goto i
g:Y=D+1
*_i32(a,uint32(b)+12)=Y
bg=int32(*_u8(a,uint32(D)+1))
if uint32(bg)<48{d=Y
goto a
}
if uint32(bg)<=57{goto aB
}
if bg!=84{d=Y
goto a
}
F=Y
goto i
j:X=L+1
*_i32(a,uint32(b)+12)=X
be=int32(*_u8(a,uint32(L)+1))
if uint32(be)<48{d=X
goto a
}
if 57<uint32(be){goto aA
}
bZ=L+2
b0=u-bZ
if b0<3{q=j
r=k
s=l
t=n
p=o
h=b
goto d
}
ag=bZ
b1=b0
aC:bf=int32(*_u8(a,uint32(ag)))
if uint32(bf)<=67{goto aD
}
switch bf-68{case 0:E=ag
goto f
default:d=X
goto a
case 19:D=ag
goto g
}
l:C=V+1
*_i32(a,uint32(b)+12)=C
bd=int32(*_u8(a,uint32(V)+1))
if uint32(bd)<48{d=C
goto a
}
if uint32(bd)<=57{goto aE
}
if bd!=84{d=C
goto a
}
F=C
goto i
v:aB=int32(*_u8(a,uint32(c)+6))
if uint32(aB)<48{f=e
goto b
}
if aB!=48{goto aF
}
dx=int32(*_u8(a,uint32(c)+7))
if uint32((dx-49)&255)<9{goto p
}
f=e
goto b
w:c2=int32(*_u8(a,uint32(c)+8))
if c2!=45{d=g
goto a
}
ba=int32(*_u8(a,uint32(c)+9))
if uint32(ba)<48{d=g
goto a
}
if 51<=uint32(ba){goto aG
}
c4=int32(*_u8(a,uint32(c)+10))
if 10<=uint32((c4-48)&255){d=g
goto a
}
aH:c5=int32(*_u8(a,uint32(c)+11))
if c5!=84{d=g
goto a
}
bb=int32(*_u8(a,uint32(c)+12))
if uint32(bb)<48{d=g
goto a
}
if 50<=uint32(bb){goto aI
}
c7=int32(*_u8(a,uint32(c)+13))
if 10<=uint32((c7-48)&255){d=g
goto a
}
aJ:c8=int32(*_u8(a,uint32(c)+14))
if c8!=58{d=g
goto a
}
c9=int32(*_u8(a,uint32(c)+15))
if 6<=uint32((c9-48)&255){d=g
goto a
}
da=int32(*_u8(a,uint32(c)+16))
if uint32((da-58)&255)<246{d=g
goto a
}
db=int32(*_u8(a,uint32(c)+17))
if db!=58{d=g
goto a
}
dc=int32(*_u8(a,uint32(c)+18))
if uint32((dc-54)&255)<250{d=g
goto a
}
dd=int32(*_u8(a,uint32(c)+19))
if uint32((dd-58)&255)<246{d=g
goto a
}
bR=c+20
*_i32(a,uint32(b)+16)=bR
bS=1
af=Fn11470(m,bS,21)
a=m.M
de=m.ExcPending
if de!=0{goto c
}
df= *_i32(a,uint32(c)+16)
*_i32(a,uint32(af)+16)=df
er= *_i64(a,uint32(c)+8)
*_i64(a,uint32(af)+8)=er
es= *_i64(a,uint32(c))
*_i64(a,uint32(af))=es
*_i32(a,uint32(b)+76)=af
et=Fn396(m,b+76,4)
a=m.M
dg=m.ExcPending
if dg!=0{goto c
}
bT= *_i32(a,uint32(b)+48)
*_i64(a,uint32(bT))=et
dh= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=dh+1
eu=Fn396(m,b+76,2)
a=m.M
di=m.ExcPending
if di!=0{goto c
}
*_i64(a,uint32(bT)+8)=eu
dj= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=dj+1
ev=Fn396(m,b+76,2)
a=m.M
dk=m.ExcPending
if dk!=0{goto c
}
dl= *_i32(a,uint32(b)+48)
*_i64(a,uint32(dl)+16)=ev
dm= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=dm+1
ew=Fn396(m,b+76,2)
a=m.M
dn=m.ExcPending
if dn!=0{goto c
}
do= *_i32(a,uint32(b)+48)
*_i64(a,uint32(do)+24)=ew
dp= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=dp+1
ex=Fn396(m,b+76,2)
a=m.M
dq=m.ExcPending
if dq!=0{goto c
}
dr= *_i32(a,uint32(b)+48)
*_i64(a,uint32(dr)+32)=ex
ds= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=ds+1
ey=Fn396(m,b+76,2)
a=m.M
dt=m.ExcPending
if dt!=0{goto c
}
du= *_i32(a,uint32(b)+48)
*_i64(a,uint32(du)+40)=ey
*_i32(a,uint32(b)+56)=1
Fn11415(m,af)
a=m.M
dv=m.ExcPending
if dv!=0{goto c
}
aa=bR
ak=j
al=k
am=l
an=n
ao=o
A=b
aL=bS
aM=ae
aN=B
aO=R
aP=S
aQ=T
goto k
q:ab=c+1
aR=u
bw=B
goto r
I:if uint32(x)<=10{goto aK
}
switch x-32{case 0,12:goto q
default:goto h
}
aK:if x!=0{goto aL
}
aM:bJ=1
bK=B+bJ
*_i32(a,uint32(b)+28)=bK
bL=c+bJ
*_i32(a,uint32(b)+24)=bL
ab=bL
aR=u
bw=bK
goto r
aL:if uint32(x)<9{goto h
}
if x!=10{goto q
}
goto aM
aN:c1=int32(*_u8(a,uint32(c)+7))
if 10<=uint32((c1-48)&255){d=g
goto a
}
goto w
x:if uint32(az)<=87{goto aO
}
if az!=89{d=g
goto a
}
V=aA
goto l
aP:bP=ay
a5=bM
a6=u-c-6
aQ:a7=bP&255
if uint32(a7)<=57{goto aR
}
if a7!=68{d=g
goto a
}
E=a5
goto f
aS:a4=int32(*_u8(a,uint32(c)+6))
if uint32(a4)<48{d=g
goto a
}
if a4==48{goto aN
}
if 50<=uint32(a4){d=g
goto a
}
c0=int32(*_u8(a,uint32(c)+7))
if 3<=uint32((c0-48)&255){d=g
goto a
}
goto w
aT:cZ=int32(*_u8(a,uint32(c)+6))
if uint32((cZ-49)&255)<9{goto t
}
f=e
goto b
aU:cY=int32(*_u8(a,uint32(c)+5))
if uint32((cY-49)&255)<9{goto v
}
f=e
goto b
aV:if uint32(J)<=87{goto aW
}
if J!=89{d=g
goto a
}
V=ax
goto l
aX:if J!=68{d=g
goto a
}
E=ax
goto f
aY:if au==48{goto aU
}
if 50<=uint32(au){f=e
goto b
}
cX=int32(*_u8(a,uint32(c)+5))
if 3<=uint32((cX-48)&255){f=e
goto b
}
goto v
aZ:if H!=89{d=g
goto a
}
V=av
goto l
a0:if H!=68{d=g
goto a
}
E=av
goto f
a1:if uint32(I)<=87{goto a2
}
if I!=89{d=g
goto a
}
V=aw
goto l
a3:if I!=68{d=g
goto a
}
E=aw
goto f
a4:U=2
a5:a2=c+U
cT=int32(*_u8(a,uint32(a2)))
if 245<uint32((cT-58)&255){goto a6
}
*_i32(a,uint32(b)+16)=a2
bO=1
a3=Fn11470(m,bO,c-aZ+U+bO)
a=m.M
cU=m.ExcPending
if cU!=0{goto c
}
if U!=0{goto a7
}
a8: *_i32(a,uint32(b)+76)=a3+1
eq=Fn396(m,b+76,9)
a=m.M
cV=m.ExcPending
if cV!=0{goto c
}
*_u32(a,uint32(b)+52)=uint32(eq)
Fn11415(m,a3)
a=m.M
cW=m.ExcPending
if cW!=0{goto c
}
*_i32(a,uint32(b)+60)=1
aa=a2
ak=j
al=k
am=l
an=n
ao=o
A=b
aL=at
aM=ae
aN=B
aO=R
aP=S
aQ=T
goto k
a9:av=c+2
H=int32(*_u8(a,uint32(c)+2))
if uint32(H)<=76{goto ba
}
if 87<uint32(H){goto aZ
}
switch H-77{case 0:L=av
goto j
default:d=g
goto a
case 10:D=av
goto g
}
L:cS=int32(*_u8(a,uint32(c)+1))
if uint32((cS-58)&255)<246{goto h
}
if uint32(u)<=uint32(c+2){q=j
r=k
s=l
t=n
p=o
h=b
goto d
}
goto a4
K:g=c+1
*_i32(a,uint32(b)+12)=g
a1=int32(*_u8(a,uint32(c)+1))
if uint32(a1)<48{d=g
goto a
}
if uint32(a1)<58{goto a9
}
if a1==84{F=g
goto i
}
d=g
goto a
bb:e=c+1
*_i32(a,uint32(b)+12)=e
cO=int32(*_u8(a,uint32(c)+1))
if 10<=uint32((cO-48)&255){f=e
goto b
}
cP=int32(*_u8(a,uint32(c)+2))
if 10<=uint32((cP-48)&255){f=e
goto b
}
cQ=int32(*_u8(a,uint32(c)+3))
if 10<=uint32((cQ-48)&255){f=e
goto b
}
au=int32(*_u8(a,uint32(c)+4))
if 47<uint32(au){goto aY
}
if au!=45{f=e
goto b
}
a0=int32(*_u8(a,uint32(c)+5))
if uint32(a0)<48{f=e
goto b
}
if a0==48{goto aT
}
if 50<=uint32(a0){f=e
goto b
}
cR=int32(*_u8(a,uint32(c)+6))
if 3<=uint32((cR-48)&255){f=e
goto b
}
goto t
J:if x==45{goto h
}
if uint32(x)<48{goto q
}
if uint32(x)<58{goto bb
}
goto h
ba:if 57<uint32(H){goto a0
}
if uint32(H)<48{d=g
goto a
}
aw=c+3
I=int32(*_u8(a,uint32(c)+3))
if 76<uint32(I){goto a1
}
if 57<uint32(I){goto a3
}
if uint32(I)<48{d=g
goto a
}
ax=c+4
J=int32(*_u8(a,uint32(c)+4))
if 76<uint32(J){goto aV
}
if 57<uint32(J){goto aX
}
if uint32(J)<48{d=g
goto a
}
ay=int32(*_u8(a,uint32(c)+5))
if ay==45{goto aS
}
bM=c+5
if 76<uint32(ay){az=ay
aA=bM
goto x
}
goto aP
a6:bN=U+1
if uint32(c+bN)<uint32(u){U=bN
goto a5
}
q=j
r=k
s=l
t=n
p=o
h=b
goto d
a7:base.MemoryCopy(m,a3,c,U)
goto a8
a2:switch I-77{case 0:L=aw
goto j
default:d=g
goto a
case 10:D=aw
goto g
}
aW:switch J-77{case 0:L=ax
goto j
default:d=g
goto a
case 10:D=ax
goto g
}
aR:if uint32(a7)<48{d=g
goto a
}
if a6<3{q=j
r=k
s=l
t=n
p=o
h=b
goto d
}
bQ=1
a8=a5+bQ
a9=int32(*_u8(a,uint32(a8)))
if uint32(a9)<=76{bP=a9
a5=a8
a6=a6-bQ
goto aQ
}
az=a9
aA=a8
goto x
aO:switch az-77{case 0:L=aA
goto j
default:d=g
goto a
case 10:D=aA
goto g
}
aG:if ba!=51{d=g
goto a
}
c3=int32(*_u8(a,uint32(c)+10))
if c3&254!=48{d=g
goto a
}
goto aH
aI:if bb!=50{d=g
goto a
}
c6=int32(*_u8(a,uint32(c)+13))
if 5<=uint32((c6-48)&255){d=g
goto a
}
goto aJ
p:dz=int32(*_u8(a,uint32(c)+8))
if dz!=84{f=e
goto b
}
bc=int32(*_u8(a,uint32(c)+9))
if uint32(bc)<48{f=e
goto b
}
if 50<=uint32(bc){goto bc
}
dB=int32(*_u8(a,uint32(c)+10))
if 10<=uint32((dB-48)&255){f=e
goto b
}
bd:dC=int32(*_u8(a,uint32(c)+11))
if 6<=uint32((dC-48)&255){f=e
goto b
}
dD=int32(*_u8(a,uint32(c)+12))
if 10<=uint32((dD-48)&255){f=e
goto b
}
bs=12
goto s
be:dy=int32(*_u8(a,uint32(c)+7))
if 10<=uint32((dy-48)&255){f=e
goto b
}
goto p
aF:if uint32(aB)<51{goto be
}
if aB!=51{f=e
goto b
}
dw=int32(*_u8(a,uint32(c)+7))
if dw&254!=48{f=e
goto b
}
goto p
bc:if bc!=50{f=e
goto b
}
dA=int32(*_u8(a,uint32(c)+10))
if 5<=uint32((dA-48)&255){f=e
goto b
}
goto bd
bf:W=bU
bW=bV
bg:K=int32(*_u8(a,uint32(W)))
if 68<uint32(K){goto bh
}
if uint32(K)<48{d=C
goto a
}
if uint32(K)<58{goto bi
}
if K!=68{d=C
goto a
}
E=W
goto f
aE:bU=V+2
bV=u-bU
if 3<=bV{goto bf
}
q=j
r=k
s=l
t=n
p=o
h=b
goto d
bh:if uint32(K)<=77{goto bj
}
if K!=87{d=C
goto a
}
D=W
goto g
bi:bX=1
bY=bW-bX
if bY<3{q=j
r=k
s=l
t=n
p=o
h=b
goto d
}
W=W+bX
bW=bY
goto bg
bj:if K!=77{d=C
goto a
}
L=W
goto j
aD:if 10<=uint32((bf-48)&255){d=X
goto a
}
b2=1
b3=b1-b2
if 3<=b3{ag=ag+b2
b1=b3
goto aC
}
q=j
r=k
s=l
t=n
p=o
h=b
goto d
bk:aC=b4
b6=b5
bl:bh=int32(*_u8(a,uint32(aC)))
if uint32(bh)<48{d=Y
goto a
}
if uint32(bh)<58{goto bm
}
if bh!=68{d=Y
goto a
}
E=aC
goto f
aB:b4=D+2
b5=u-b4
if 3<=b5{goto bk
}
q=j
r=k
s=l
t=n
p=o
h=b
goto d
bm:b7=1
b8=b6-b7
if b8<3{q=j
r=k
s=l
t=n
p=o
h=b
goto d
}
aC=aC+b7
b6=b8
goto bl
as:d=Z
goto a
o:d=bm+1
goto a
y:aH=aG+2
*_i32(a,uint32(b)+12)=aH
dH=int32(*_u8(a,uint32(aG)+2))
if 9<uint32((dH-48)&255){d=aH
goto a
}
ch=aG+3
if uint32(u)<=uint32(ch){q=j
r=k
s=l
t=n
p=o
h=b
goto d
}
aI=ch
bn:bl=int32(*_u8(a,uint32(aI)))
if uint32(bl)<48{d=aH
goto a
}
if uint32(bl)<58{goto bo
}
if bl!=83{d=aH
goto a
}
bm=aI
goto o
au:if uint32(N)<=77{goto bp
}
if N!=83{d=Z
goto a
}
bm=cc
goto o
av:d=Z
goto a
aw:bj=1
cd=cb-bj
if aD+cd<2{q=j
r=k
s=l
t=n
p=o
h=b
goto d
}
aE=aE+bj
bi=bi-bj
cb=cd
goto at
bp:if N!=77{d=Z
goto a
}
aG=aF+1
goto y
ay:if 10<=uint32((bk-48)&255){d=ah
goto a
}
cf=1
cg=ce-cf
if 2<=cg{ce=cg
ai=ai+cf
goto ax
}
q=j
r=k
s=l
t=n
p=o
h=b
goto d
az:aG=ai-1
goto y
bo:ci=aI+1
if uint32(u)<=uint32(ci){q=j
r=k
s=l
t=n
p=o
h=b
goto d
}
aI=ci
goto bn
ag:base.MemoryCopy(m,aj,c,ck)
goto ah
aj: *_i32(a,uint32(b)+76)=bo+2
dL=int32(*_u8(a,uint32(bo)+2))
bp=1
cm=dL
goto ak
al:Fn395(m,b,8472026)
a=m.M
dM=m.ExcPending
if dM!=0{goto c
}
goto u
ao:if bp!=0{goto bq
}
*_i64(a,uint32(z)+8)=Q
goto e
ap: *_i64(a,uint32(z)+40)=Q
goto e
an: *_i64(a,uint32(z)+24)=Q
goto e
am:eA= *_i64(a,uint32(z)+16)
*_i64(a,uint32(z)+16)=eA+Q
goto e
aq:ez= *_i64(a,uint32(z)+16)
*_i64(a,uint32(z)+16)=ez+Q*7
goto e
ar: *_i64(a,uint32(z))=Q
goto e
bq: *_i64(a,uint32(z)+32)=Q
goto e
n:dW=int32(*_u8(a,uint32(c)+10))
if dW!=84{f=e
goto b
}
br=int32(*_u8(a,uint32(c)+11))
if uint32(br)<48{f=e
goto b
}
if 50<=uint32(br){goto br
}
dY=int32(*_u8(a,uint32(c)+12))
if 10<=uint32((dY-48)&255){f=e
goto b
}
bs:dZ=int32(*_u8(a,uint32(c)+13))
if dZ!=58{f=e
goto b
}
d0=int32(*_u8(a,uint32(c)+14))
if 6<=uint32((d0-48)&255){f=e
goto b
}
d1=int32(*_u8(a,uint32(c)+15))
if 10<=uint32((d1-48)&255){f=e
goto b
}
d2=int32(*_u8(a,uint32(c)+16))
if d2!=58{f=e
goto b
}
bs=16
goto s
bt:dV=int32(*_u8(a,uint32(c)+9))
if 10<=uint32((dV-48)&255){f=e
goto b
}
goto n
af:if uint32(aJ)<51{goto bt
}
if aJ!=51{f=e
goto b
}
dT=int32(*_u8(a,uint32(c)+9))
if dT&254!=48{f=e
goto b
}
goto n
br:if br!=50{f=e
goto b
}
dX=int32(*_u8(a,uint32(c)+12))
if 5<=uint32((dX-48)&255){f=e
goto b
}
goto bs
Z:cr=72
goto aa
ab:base.MemoryCopy(m,bv,c,cs)
goto ac
ad:O=R
goto ae
M: *_i32(a,uint32(p))=cv
goto N
O: *_i32(a,uint32(q))=cw
goto P
Q: *_i32(a,uint32(r))=cx
goto R
S: *_i32(a,uint32(s))=cy
goto T
}
func Fn11090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aY,fd,ay,b,R,w,E,c,az,aA,u,g,aB,cp,aC,al int32
var fe,cq,ff,fg,fh,cr,aZ,cs,fi,a0,fj,a1,fk,fl,fm,ct int32
var a2,fn,a3,cu,cv,a4,a5,S,a6,x,y,z,T,A,cw,aD int32
var aE,aF,aG,cx,cy,cz,cA,cB,fo,cC,aH,a7,a8,cD,a9,ba int32
var cE,cF,fp,bb,cG,cH,cI,aI,bc,bd,be,bf,fq,U,L,cJ int32
var V,W,X,cK,cL,aJ,bg,cM,cN,bh,bi,cO,cP,fr,cQ,cR int32
var am,h,d,D,F,G,N,e,t,s,i,O,cS,bj,fs,cT int32
var cU,cV,bk,cW,ft,fu,cX,P,Y,fv,f,an,Q,cY,bl,fw int32
var fx,cZ,fy,c0,bm,bn,c1,c2,c3,c4,c5,c6,bo,H,ao,c7 int32
var c8,bp,bq,fz,fA,c9,da,br,fB,fC,db,ap,fD,fE,dc,dd int32
var de,aq,df,bs,bt,fF,fG,dg,dh,bu,fH,fI,di,aK,bv,fJ int32
var dj,dk,fK,fL,dl,dm,ar,dn,do,bw,bx,fM,fN,dp,dq,by int32
var fO,fP,dr,aL,ds,fQ,dt,du,fR,fS,bz,bA,Z,fT,dv,dw int32
var dx,bB,dy,aa,dz,fU,fV,fW,bC,as,dA,dB,dC,fX,fY,dD int32
var bD,fZ,f0,dE,bE,dF,aM,dG,dH,dI,dJ,dK,f1,f2,f3,bF int32
var bG,bH,dL,dM,f4,f5,bI,dN,dO,f6,dP,bJ,f7,aN,bK,dQ int32
var dR,dS,dT,dU,f8,dV,f9,ga,gb,dW,dX,gc,gd,dY,ge,gf int32
var aO,aP,dZ,d0,d1,d2,bL,d3,d4,bM,bN,d5,d6,d7,bO,bP int32
var gg,d8,d9,ea,gh,gi,gj,gk,gl,eb,gm,aQ,aR,aS,aT,aU int32
var ec,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,ed,gn,j,k int32
var l,n,o,p,q,r,ee,ef,eg,eh,ei,ej,ek,el,em,ab int32
var ac,v,ad,B,ae,C,af,ag,at,en,gp,eo,gq,gr,gs,ep int32
var b1,gt,b2,gu,b3,gv,gw,gx,eq,b4,gy,gz,b5,er,es,b6 int32
var I,ah,au,gA,et,gB,gC,gD,gE,b7,eu,ev,gF,ew,gG,ex int32
var ey,gH,ez,gI,gJ,gK,eA,gL,b8,eB,eC,b9,gM,eD,ca,ai int32
var eE,cb,eF,gN,eG,gO,gP,gQ,eH,cc,aV,cd,ce,cf,eI,cg int32
var gR,eJ,eK,ch,eL,gS,gT,eM,gU,ci,eN,eO,eP,eQ,eR,gV int32
var J,eS,eT,aj,av,gW,eU,gX,gY,gZ,g0,eV,cj,eW,g1,g2 int32
var eX,eY,g3,eZ,g4,g5,g6,e0,g7,e1,ck,e2,e3,g8,g9,ha int32
var hb,e4,hc int32
var hd,he,hf,hg,hh,hi,hj,cl,K,e5,e6,e7,aW,e8,hk,hl int64
var hm,hn,aX,cm,e9,ho,hp,hq,hr,aw,cn,fa,hs,ht,hu,hv int64
var fb,co,fc int64
var hw,hx,ax,hy,hz,ak float64
_,_,_,_,_,_=fk,fs,gv,gI,gS,g4
aY=0
fd=m.G0
ay=fd-1120
m.G0=ay
b=l0
R=l1
w=l2
E=l3
c=ay
az=aY
aA=aY
u=l0+4
g=aY
aB=ay+1109
cp=ay+32|1
h:aC=int32(*_u8(a,uint32(w)))
if aC!=37{goto F
}
a3=1
cu=0
cv=32
a4=int32(*_i8(a,uint32(w)+1))
if a4<cu{goto r
}
if uint32((a4-97)&255)<26{goto r
}
a5=0
S=w+2
a6=a4
x=a5
y=a5
z=a5
T=a3
A=cv
G:cw=a6&255
switch cw-32{case 0:goto H
default:case 3:goto I
case 11:goto J
case 13:cx=0
cy=x
cz=y
cA=z
cB=A
goto s
case 16:goto K
}
cC=(a6-48)&255
if uint32(cC)<=9{goto L
}
if cw!=42{goto M
}
bb= *_i32(a,uint32(E))
cG=bb>>31
cH=0
if cH<=bb{goto N
}
cI=cH
O:aI=S
bc=E+4
bd=bb^cG-cG
be=cI
bf=1
t:fq=int32(*_u8(a,uint32(aI)))
U=aI
L=bc
cJ=fq
V=bd
W=be
X=bf
P:if cJ&255!=46{goto Q
}
cK=int32(*_u8(a,uint32(U)+1))
cL=cK-48
if uint32(cL&255)<=9{goto R
}
cQ=1
if cK!=42{goto S
}
cR= *_i32(a,uint32(L))
h=U+2
d=L+4
D=x
F=y
G=z
N=W
e=cR|cR>>31
t=V
s=cQ
i=A
O=X
e:cS=int32(*_u8(a,uint32(h)))
switch cS-76{case 0:goto T
default:f=h
an=cS
Q=cu
case 28:goto U
case 30:goto V
case 32:goto W
case 36:goto X
case 40:goto Y
case 46:goto Z
}
aa:cY=an&255
switch cY{case 0:goto u
default:case 37:goto ab
case 69,70,101,102:goto ac
case 71,72,103,107:goto ad
case 83:d1=f
goto v
case 88,120:goto ae
case 90:goto af
case 99:goto ag
case 100,105:goto ah
case 110:goto ai
case 111:goto aj
case 112:goto ak
case 115:goto al
case 117:goto am
}
an:gk=37
*_u8(a,uint32(c)+30)=uint8(gk)
gl=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(c)+31)=uint8(gl)
j=f
k=d
l=2
n=c+30
o=0
p=e
q=32
r=g
b:ee=j
ef=k
eg=l
eh=n
ei=o
ej=0
ek=p
el=q
em=r
ao: *_i32(a,uint32(c)+1116)=eg
ab=ee
ac=ef
v=eh
ad=ei
B=ej
ae=ek
C=el
af=em
f:ag= *_i32(a,uint32(c)+1116)
if O&base.B2i32(N==1)==0{goto w
}
if uint32(t)<=uint32(ag){goto w
}
if ad^1|base.B2i32(C!=48)==0{goto ap
}
es=ag
b6=v
I=t
aq:ah=I-es
au= *_i32(a,uint32(b))
if R!=0{goto ar
}
if au==0{goto as
}
ex= *_i32(a,uint32(au)+16)
ey=ex+ah
gH= *_i32(a,uint32(u))
if uint32(ey)<uint32(gH){b8=ah
eB=au
eC=ex
goto at
}
ez=ey
au:gI=Fn13743(m,b,ez,0)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
gK= *_i32(a,uint32(c)+1116)
eA= *_i32(a,uint32(b))
gL= *_i32(a,uint32(eA)+16)
b8=I-gK
eB=eA
eC=gL
at:if b8!=0{goto av
}
aw:b9= *_i32(a,uint32(b))
gM= *_i32(a,uint32(b9)+16)
eD= *_i32(a,uint32(c)+1116)
*_i32(a,uint32(b9)+16)=gM+(I-eD)
aV=eD
cd=b6
ce=b9
cf=I
ax:eI= *_i32(a,uint32(ce)+16)
cg=eI+aV
gR= *_i32(a,uint32(u))
if uint32(cg)<uint32(gR){ci=aV
eN=cd
eO=ce
eP=cg
eQ=eI
eR=cf
goto ay
}
eJ=aV
eK=cd
ch=cg
eL=cf
az:gS=Fn13743(m,b,ch,0)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
eM= *_i32(a,uint32(b))
gU= *_i32(a,uint32(eM)+16)
ci=eJ
eN=eK
eO=eM
eP=ch
eQ=gU
eR=eL
ay:if ci!=0{goto aA
}
aB:gV= *_i32(a,uint32(b))
*_i32(a,uint32(gV)+16)=eP
J=eR
aC:eS=0
if O&base.B2i32(N==eS)==eS{goto j
}
eT= *_i32(a,uint32(c)+1116)
if uint32(J)<=uint32(eT){goto j
}
aj=J-eT
av= *_i32(a,uint32(b))
if R!=0{goto aD
}
if av==0{goto aE
}
eX= *_i32(a,uint32(av)+16)
eY=eX+aj
g3= *_i32(a,uint32(u))
if uint32(eY)<uint32(g3){e1=av
ck=aj
e2=eX
goto aF
}
eZ=eY
aG:g4=Fn13743(m,b,eZ,0)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
g6= *_i32(a,uint32(c)+1116)
e0= *_i32(a,uint32(b))
g7= *_i32(a,uint32(e0)+16)
e1=e0
ck=J-g6
e2=g7
aF:if ck!=0{goto aH
}
aI:e3= *_i32(a,uint32(b))
g8= *_i32(a,uint32(e3)+16)
g9= *_i32(a,uint32(c)+1116)
*_i32(a,uint32(e3)+16)=g8+(J-g9)
j:if B==0{goto k
}
ha=int32(*_u8(a,uint32(B)+4))
if ha&64!=0{goto k
}
hb= *_i32(a,uint32(B))
e4=hb-1
*_i32(a,uint32(B))=e4
if e4!=0{goto k
}
Fn11415(m,B)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
k:w=ab+1
E=ac
az=ae
aA=J
g=af
goto h
l:b0=1
ed=bX-b0
*_u8(a,uint32(ed))=uint8(bW)
gn= *_i32(a,uint32(c)+1116)
j=f
k=bV
l=gn+b0
n=ed
o=b0
p=bY
q=i
r=bZ
goto b
m:bV=bS
bW=bQ
bX=bR
bY=bT
bZ=bU
goto l
n:if aQ!=0{bQ=aQ
bR=aR
bS=aS
bT=aT
bU=aU
goto m
}
ec=0
ab=f
ac=aS
v=aR
ad=ec
B=ec
ae=aT
C=i
af=aU
goto f
x:ab=f
ac=aq
v=aK
ad=bv
B=0
ae=e
C=i
af=g
goto f
aJ: *_i32(a,uint32(c)+16)=bM
eb=16
Fn13872(m,eb,9595266,c+eb)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:m.G0=c+1120
return
F:if aC==0{goto u
}
al= *_i32(a,uint32(b))
if R!=0{goto aK
}
if al==0{goto aL
}
fi= *_i32(a,uint32(al)+16)
a0=fi+1
fj= *_i32(a,uint32(u))
if uint32(a0)<uint32(fj){ct=al
a2=a0
goto aM
}
a1=a0
aN:fk=Fn13743(m,b,a1,0)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
fm= *_i32(a,uint32(b))
ct=fm
a2=a1
aM: *_u8(a,uint32(ct+a2+19))=uint8(aC)
fn= *_i32(a,uint32(b))
*_i32(a,uint32(fn)+16)=a2
w=w+1
goto h
aK:if al!=0{goto aO
}
aP:Fn13748(m,b,1)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
fg= *_i32(a,uint32(b))
fh= *_i32(a,uint32(b)+4)
cr=fg
aZ=fh
aQ:cs=1
*_i32(a,uint32(u))=aZ+cs
*_u8(a,uint32(cr+aZ))=uint8(aC)
w=w+cs
goto h
aO:fe= *_i32(a,uint32(b)+8)
cq= *_i32(a,uint32(b)+4)
if 1<uint32(fe-cq){cr=al
aZ=cq
goto aQ
}
goto aP
a:return
aL:a1=1
goto aN
r:am=0
h=w+a3
d=E
D=am
F=am
G=am
N=a3
e=az
t=aA
s=am
i=cv
O=am
goto e
s:fo=int32(*_u8(a,uint32(S)))
S=S+1
a6=fo
x=cy
y=cz
z=cA
T=cx
A=cB
goto G
i:cx=T
cy=aD
cz=aE
cA=aF
cB=aG
goto s
K:aD=x
aE=y
aF=z
aG=48
goto i
H:aD=x
aE=y
aF=1
aG=A
goto i
I:aD=1
aE=y
aF=z
aG=A
goto i
J:aD=x
aE=1
aF=z
aG=A
goto i
L:aH=S
a7=cC
aR:a8=int32(*_u8(a,uint32(aH)))
if 9<uint32((a8-48)&255){goto aS
}
cD=aH+1
a9=a7*10+a8-48
if a9<214748364{aH=cD
a7=a9
goto aR
}
ba=cD
aT:cE=1
cF=ba+cE
fp=int32(*_u8(a,uint32(ba)))
if uint32((fp-48)&255)<10{ba=cF
goto aT
}
aI=cF
bc=E
bd=a9
be=T
bf=cE
goto t
aS:U=aH
L=E
cJ=a8
V=a7
W=T
X=1
goto P
M:aI=S-1
bc=E
bd=aA
be=T
bf=0
goto t
N:cI=T
goto O
Q:h=U
d=L
D=x
F=y
G=z
N=W
e=az
t=V
s=0
i=A
O=X
goto e
R:aJ=U+2
bg=cL
aU:cM=int32(*_u8(a,uint32(aJ)))
if 9<uint32((cM-48)&255){goto aV
}
cN=aJ+1
bh=bg*10+cM-48
if bh<214748364{aJ=cN
bg=bh
goto aU
}
bi=cN
aW:cO=1
cP=bi+cO
fr=int32(*_u8(a,uint32(bi)))
if uint32((fr-48)&255)<10{bi=cP
goto aW
}
h=cP
d=L
D=x
F=y
G=z
N=W
e=bh
t=V
s=cO
i=A
O=X
goto e
aV:h=aJ
d=L
D=x
F=y
G=z
N=W
e=bg
t=V
s=1
i=A
O=X
goto e
S:h=U+1
d=L
D=x
F=y
G=z
N=W
e=0
t=V
s=cQ
i=A
O=X
goto e
aX:bQ=43
bR=ap
bS=H
bT=e
bU=g
goto m
c: *_i32(a,uint32(c))=cY
Fn13870(m,1,8796251,c)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
goto an
aY:if d0!=112{goto aZ
}
bN=dZ
a0:d5=4
d6=d+d5
fb=int64(*_u32(a,uint32(d)))
co=fb
d7=0
a1:bO=d7-1
bP=bO+aB
gg=int32(*_u8(a,uint32(base.I32_wrap_i64(co)&15)+uint32(_consts[2])))
*_u8(a,uint32(bP))=uint8(gg)
fc=int64(uint64(co)>>(uint(base.I64_extend_i32_u(d5))%64))
if fc!=0{co=fc
d7=bO
goto a1
}
*_i32(a,uint32(c+1116))=0-bO
if fb==0{goto a2
}
d9=2
ea=bP-d9
gh=30768
*_u16(a,uint32(ea))=uint16(gh)
gi= *_i32(a,uint32(c)+1116)
j=bN
k=d6
l=gi+d9
n=ea
o=0
p=e
q=32
r=g
goto b
v:d2= *_i32(a,uint32(d))
bL= *_i32(a,uint32(d2)+16)
if uint32(e)<uint32(bL){goto a3
}
d3=bL
a4:if s!=0{goto a5
}
d4=bL
a6:j=d1
k=d+4
l=d4
n=d2+20
o=0
p=e
q=i
r=g
goto b
o:dZ=aO+1
d0=aP&255
if d0!=83{goto aY
}
d1=dZ
goto v
d:fv=int32(*_u8(a,uint32(P)))
f=P
an=fv
Q=Y
goto aa
U:fu=int32(*_u8(a,uint32(h)+1))
if fu==104{goto a7
}
cX=h+1
a8:P=cX
Y=0
goto d
X:bk=int32(*_u8(a,uint32(h)+1))
cW=bk-100
if 20<uint32(cW){aO=h
aP=bk
goto o
}
if int32(1)<<(uint(cW)%32)&1181697==0{aO=h
aP=bk
goto o
}
Fn13872(m,16,9190830,0)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Y:P=h+1
Y=2
goto d
V:cV=1
P=h+cV
Y=cV
goto d
Z:P=h+1
Y=4
goto d
W:bj=int32(*_u8(a,uint32(h)+1))
fs=base.B2i32(bj==108)
if bj==108{goto a9
}
cT=h+1
ba:if bj==108{goto bb
}
cU=5
bc:P=cT
Y=cU
goto d
T:P=h+1
Y=6
goto d
a9:cT=h+2
goto ba
bb:cU=3
goto bc
a7:cX=h+2
goto a8
ak:gf=int32(*_u8(a,uint32(f)+1))
aO=f
aP=gf
goto o
ai:gc= *_i32(a,uint32(d))
if R!=0{goto bd
}
gd= *_i32(a,uint32(b))
dY=gd+16
be:ge= *_i32(a,uint32(dY))
*_i32(a,uint32(gc))=ge
w=f+1
E=d+4
az=e
aA=t
goto h
y:j=f
k=dW
l=1
n=dX
o=0
p=e
q=32
r=g
goto b
ab:gb=37
*_u8(a,uint32(c)+30)=uint8(gb)
dW=d
dX=c+30
goto y
ag:ga= *_i32(a,uint32(d))
*_u8(a,uint32(c)+30)=uint8(ga)
dW=d+4
dX=c+30
goto y
ad:switch Q{case 0:goto bf
default:goto c
case 6:goto bg
}
ac:switch Q{case 0:goto bh
default:goto c
case 6:goto bi
}
al:bz=d+4
bA=32
Z= *_i32(a,uint32(d))
if Z==0{goto bj
}
if s==0{goto bk
}
dv=0
dw=Fn37982(m,Z,dv,e)
a=m.M
if dw!=0{goto bl
}
dx=e
bm:j=f
k=bz
l=dx
n=Z
o=dv
p=e
q=bA
r=g
goto b
ae:switch Q-1{case 0:goto bn
case 1:goto bo
case 2:goto bp
default:case 5:goto c
}
ho=int64(*_u32(a,uint32(d)))
ar=d+4
aw=ho
p:if base.I32_extend8_s(an)==88{goto bq
}
dn=23672544
br:cn=aw
do=0
bs:bw=do-1
bx=bw+aB
fM=int32(*_u8(a,uint32(dn+base.I32_wrap_i64(cn)&15)))
*_u8(a,uint32(bx))=uint8(fM)
fa=int64(uint64(cn)>>(uint(base.I64_extend_i32_u(int32(4)))%64))
if fa!=0{cn=fa
do=bw
goto bs
}
*_i32(a,uint32(c+1116))=0-bw
fN= *_i32(a,uint32(c)+1116)
if base.B2i32(uint32(fN)<uint32(e))&s!=0{goto bt
}
aL=bx
bu:ds=0
if(base.B2i32(aw==0)|(D^-1))&1!=0{goto bv
}
fQ=int32(*_u8(a,uint32(f)))
dt=2
du=aL-dt
fR=48
*_u8(a,uint32(du))=uint8(fR)
*_u8(a,uint32(aL-1))=uint8(fQ)
fS= *_i32(a,uint32(c)+1116)
j=f
k=ar
l=fS+dt
n=du
o=ds
p=e
q=i
r=g
goto b
aj:switch Q-1{case 0:goto bw
case 1:goto bx
case 2:goto by
default:case 5:goto c
}
hk=int64(*_u32(a,uint32(d)))
aq=d+4
aX=hk
q:cm=aX
df=0
bz:bs=df-1
bt=bs+aB
fF=int32(*_u8(a,uint32(base.I32_wrap_i64(cm)&7)+uint32(_consts[2])))
*_u8(a,uint32(bt))=uint8(fF)
e9=int64(uint64(cm)>>(uint(base.I64_extend_i32_u(int32(3)))%64))
if e9!=0{cm=e9
df=bs
goto bz
}
*_i32(a,uint32(c+1116))=0-bs
fG= *_i32(a,uint32(c)+1116)
if base.B2i32(uint32(fG)<uint32(e))&s!=0{goto bA
}
aK=bt
bB:bv=0
if D&1==bv{goto x
}
fJ=int32(*_u8(a,uint32(aK)))
if fJ==48{goto x
}
dj=1
dk=aK-dj
fK=48
*_u8(a,uint32(dk))=uint8(fK)
fL= *_i32(a,uint32(c)+1116)
j=f
k=aq
l=fL+dj
n=dk
o=bv
p=e
q=i
r=g
goto b
g:if ao!=0{goto bC
}
e5=63
e6=K>>(uint(e5)%64)
e7=K^e6-e6
c7=base.I32_wrap_i64(int64(uint64(K)>>(uint(e5)%64)))
bD: *_u8(a,uint32(c+29))=uint8(c7)
c8=0
aW=e7
bE:bp=c8-1
bq=bp+aB
e8=base.I64_div_u_s(aW,int64(10))
fz=base.I32_wrap_i64(e8*246+aW)+48
*_u8(a,uint32(bq))=uint8(fz)
if 9<uint64(aW){c8=bp
aW=e8
goto bE
}
*_i32(a,uint32(c+1116))=0-bp
fA= *_i32(a,uint32(c)+1116)
if base.B2i32(uint32(fA)<uint32(e))&s!=0{goto bF
}
ap=bq
bG:fD=int32(*_u8(a,uint32(f)))
if fD==117{goto bH
}
fE=int32(*_u8(a,uint32(c)+29))
if fE!=0{goto bI
}
if F&1!=0{goto aX
}
if G&1!=0{goto bJ
}
dc=0
bK:aQ=dc
aR=ap
aS=H
aT=e
aU=g
goto n
ah:switch Q-1{case 0:goto bL
default:case 2:goto bM
case 5:goto c
}
hj=int64(*_i32(a,uint32(d)))
bo=d+4
cl=hj
z:H=bo
K=cl
ao=0
goto g
am:switch Q-1{case 0:goto bN
case 1:goto bO
case 2:goto bP
default:case 5:goto c
}
hd=int64(*_u32(a,uint32(d)))
H=d+4
K=hd
ao=1
goto g
af:bl= *_i32(a,uint32(d))
fw=int32(*_u8(a,uint32(bl)+8))
if fw==6{goto bQ
}
cZ=Fn13655(m,bl)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
c0=cZ
bm=cZ
bR:bn= *_i32(a,uint32(bm)+16)
if uint32(e)<uint32(bn){goto bS
}
c1=bn
bT:if s!=0{goto bU
}
c2=bn
bV:ee=f
ef=d+4
eg=c2
eh=bm+20
ei=0
ej=c0
ek=e
el=i
em=g
goto ao
bQ:fx= *_i32(a,uint32(bl))
c0=0
bm=fx
goto bR
bS:c1=e
goto bT
bU:c2=c1
goto bV
bO:hg=int64(*_i32(a,uint32(d)))
H=d+4
K=hg
ao=1
goto g
bN:c4=(d+7)& -8
hf= *_i64(a,uint32(c4))
H=c4+8
K=hf
ao=1
goto g
bP:c3=(d+7)& -8
he= *_i64(a,uint32(c3))
H=c3+8
K=he
ao=1
goto g
bL:c6=(d+7)& -8
hi= *_i64(a,uint32(c6))
bo=c6+8
cl=hi
goto z
bM:c5=(d+7)& -8
hh= *_i64(a,uint32(c5))
bo=c5+8
cl=hh
goto z
bC:e7=K
c7=0
goto bD
bF:c9=bq
bW:da=1
br=c9-da
fB=48
*_u8(a,uint32(br))=uint8(fB)
fC= *_i32(a,uint32(c)+1116)
db=fC+da
*_i32(a,uint32(c)+1116)=db
if uint32(db)<uint32(e){c9=br
goto bW
}
ap=br
goto bG
bH:ab=f
ac=H
v=ap
ad=0
B=0
ae=e
C=i
af=g
goto f
bI:bQ=45
bR=ap
bS=H
bT=e
bU=g
goto m
bJ:dc=32
goto bK
bx:hn=int64(*_i32(a,uint32(d)))
aq=d+4
aX=hn
goto q
bw:de=(d+7)& -8
hm= *_i64(a,uint32(de))
aq=de+8
aX=hm
goto q
by:dd=(d+7)& -8
hl= *_i64(a,uint32(dd))
aq=dd+8
aX=hl
goto q
bA:dg=bt
bX:dh=1
bu=dg-dh
fH=48
*_u8(a,uint32(bu))=uint8(fH)
fI= *_i32(a,uint32(c)+1116)
di=fI+dh
*_i32(a,uint32(c)+1116)=di
if uint32(di)<uint32(e){dg=bu
goto bX
}
aK=bu
goto bB
bo:hr=int64(*_i32(a,uint32(d)))
ar=d+4
aw=hr
goto p
bn:dm=(d+7)& -8
hq= *_i64(a,uint32(dm))
ar=dm+8
aw=hq
goto p
bp:dl=(d+7)& -8
hp= *_i64(a,uint32(dl))
ar=dl+8
aw=hp
goto p
bq:dn=23672576
goto br
bt:dp=bx
bY:dq=1
by=dp-dq
fO=48
*_u8(a,uint32(by))=uint8(fO)
fP= *_i32(a,uint32(c)+1116)
dr=fP+dq
*_i32(a,uint32(c)+1116)=dr
if uint32(dr)<uint32(e){dp=by
goto bY
}
aL=by
goto bu
bv:ab=f
ac=ar
v=aL
ad=ds
B=0
ae=e
C=i
af=g
goto f
bj:j=f
k=bz
l=6
n=9526282
o=0
p=e
q=bA
r=g
goto b
bk:fT=Fn37997(m,Z)
a=m.M
j=f
k=bz
l=fT
n=Z
o=0
p=e
q=bA
r=g
goto b
bl:dx=dw-Z
goto bm
A:dz=3
if base.F64_ne(ax,ax)!=0{goto bZ
}
if base.F64_eq(base.F64_abs(ax),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto b0
}
if g==0{goto b1
}
bC=an
as=g
b2:if s!=0{goto b3
}
dA=6
b4:dB=bC&255
if dB==102{goto b5
}
dC=bC
b6:if dB==102{goto b7
}
dD=46
b8:bD=Fn11083(m,base.I32_extend8_s(dC),ax,D&1,dA,base.I32_extend8_s(dD),c+29,cp,c+1116)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
f0=int32(*_u8(a,uint32(c)+29))
if f0!=0{goto b9
}
if F&1==0{goto ca
}
bV=aa
bW=43
bX=bD
bY=e
bZ=as
goto l
bh:dy=(d+7)& -8
hx= *_f64(a,uint32(dy))
aa=dy+8
ax=hx
goto A
bi:bB=(d+15)& -16
hs= *_i64(a,uint32(bB))
ht= *_i64(a,uint32(bB)+8)
hw=Fn38030(m,hs,ht)
a=m.M
aa=bB+16
ax=hw
goto A
bZ:j=f
k=aa
l=dz
n=8766110
o=0
p=e
q=i
r=g
goto b
b0:j=f
k=aa
l=dz
n=8865299
o=0
p=e
q=i
r=g
goto b
b1:fU=Fn14214(m)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
fW=int32(*_u8(a,uint32(f)))
bC=fW
as=fU
goto b2
b3:dA=e
goto b4
b5:dC=70
goto b6
b7:fX= *_i32(a,uint32(as))
fY=int32(*_u8(a,uint32(fX)))
dD=fY
goto b8
b9:bV=aa
bW=45
bX=bD
bY=e
bZ=as
goto l
ca:if G&1!=0{goto cb
}
dE=0
cc:aQ=dE
aR=bD
aS=aa
aT=e
aU=as
goto n
cb:dE=32
goto cc
B:if base.F64_ne(ak,ak)!=0{goto cd
}
if base.F64_eq(base.F64_abs(ak),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto ce
}
dJ=1
if uint32(e)<=uint32(dJ){goto cf
}
dK=e
cg:if g==0{goto ch
}
bF=an
bG=g
ci:if s!=0{goto cj
}
bH=6
ck:dL=46
dM=bF&255
if dM==72{bI=dL
goto C
}
if dM==107{bI=dL
goto C
}
f4= *_i32(a,uint32(bG))
f5=int32(*_u8(a,uint32(f4)))
bI=f5
C:if uint32((bF-71)&255)<2{goto cl
}
dN=101
cm:dO=Fn13800(m,ak,bH,base.I32_extend8_s(bI),dN,cp)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
dP=int32(*_u8(a,uint32(dO)))
bJ=45
f7=base.B2i32(dP==bJ)
aN=dO+f7
bK=Fn37997(m,aN)
a=m.M
*_i32(a,uint32(c)+1116)=bK
if G&1!=0{goto cn
}
dQ=0
co:if F&1!=0{goto cp
}
dR=dQ
cq:if dP==bJ{goto cr
}
dS=dR
cs:if D&1==0{goto D
}
dT=46
dU=Fn37989(m,aN,dT)
a=m.M
f8=int32(*_u8(a,uint32(dU)))
if f8==dT{goto ct
}
dV=0
cu:if dV!=0{goto D
}
*_i32(a,uint32(c)+1116)=bK+1
f9=46
*_u8(a,uint32(aN+bK))=uint8(f9)
D:aQ=dS
aR=aN
aS=aM
aT=bH
aU=bG
goto n
bf:dF=(d+7)& -8
hz= *_f64(a,uint32(dF))
aM=dF+8
ak=hz
goto B
bg:bE=(d+15)& -16
hu= *_i64(a,uint32(bE))
hv= *_i64(a,uint32(bE)+8)
hy=Fn38030(m,hu,hv)
a=m.M
aM=bE+16
ak=hy
goto B
cd:j=f
k=aM
l=3
n=9251903
o=0
p=e
q=i
r=g
goto b
ce:dG=base.F64_gt(ak,float64(0))
if dG!=0{goto cv
}
dH=9285247
cw:if dG!=0{goto cx
}
dI=4
cy:j=f
k=aM
l=dI
n=dH
o=0
p=e
q=i
r=g
goto b
cv:dH=9285248
goto cw
cx:dI=3
goto cy
cf:dK=dJ
goto cg
ch:f1=Fn14214(m)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
f3=int32(*_u8(a,uint32(f)))
bF=f3
bG=f1
goto ci
cj:bH=dK
goto ck
cl:dN=69
goto cm
cn:dQ=32
goto co
cp:dR=43
goto cq
cr:dS=bJ
goto cs
ct:dV=dU
goto cu
bd:dY=u
goto be
a3:d3=e
goto a4
a5:d4=d3
goto a6
aZ:bM=base.I32_extend8_s(aP)
if base.B2i32(uint32(bM-48)<10)|base.B2i32(uint32(bM|32-97)<26)!=0{goto aJ
}
bN=aO
goto a0
a2:d8=0
ab=bN
ac=d6
v=bP
ad=d8
B=d8
ae=e
C=32
af=g
goto f
cz:if ca==0{eJ=ag
eK=v
ch=ag
eL=t
goto az
}
aV=ag
cd=v
ce=ca
cf=t
goto ax
E:if cb!=0{goto cA
}
cB:Fn13748(m,b,ai)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
gP= *_i32(a,uint32(b))
gQ= *_i32(a,uint32(b)+4)
eH=gP
cc=gQ
cC:if ai!=0{goto cD
}
cE: *_i32(a,uint32(u))=ai+cc
J=eF
goto aC
w:ca= *_i32(a,uint32(b))
if R==0{goto cz
}
ai=ag
eE=v
cb=ca
eF=t
goto E
ap:at= *_i32(a,uint32(b))
en=int32(*_u8(a,uint32(v)))
if R!=0{goto cF
}
if at==0{goto cG
}
gt= *_i32(a,uint32(at)+16)
b2=gt+1
gu= *_i32(a,uint32(u))
if uint32(b2)<uint32(gu){eq=at
b4=b2
goto cH
}
b3=b2
cI:gv=Fn13743(m,b,b3,0)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
gx= *_i32(a,uint32(b))
eq=gx
b4=b3
cH: *_u8(a,uint32(eq+b4+19))=uint8(en)
gy= *_i32(a,uint32(b))
*_i32(a,uint32(gy)+16)=b4
cJ:gz= *_i32(a,uint32(c)+1116)
b5=1
er=gz-b5
*_i32(a,uint32(c)+1116)=er
es=er
b6=v+b5
I=t-b5
goto aq
cF:if at!=0{goto cK
}
cL:Fn13748(m,b,1)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
gr= *_i32(a,uint32(b))
gs= *_i32(a,uint32(b)+4)
ep=gr
b1=gs
cM: *_i32(a,uint32(u))=b1+1
*_u8(a,uint32(ep+b1))=uint8(en)
goto cJ
cK:gp= *_i32(a,uint32(b)+8)
eo= *_i32(a,uint32(b)+4)
if 1<uint32(gp-eo){ep=at
b1=eo
goto cM
}
goto cL
cG:b3=1
goto cI
ar:if au!=0{goto cN
}
cO:Fn13748(m,b,ah)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
gC= *_i32(a,uint32(c)+1116)
gD= *_i32(a,uint32(b))
gE= *_i32(a,uint32(b)+4)
b7=I-gC
eu=gD
ev=gE
cP:if b7!=0{goto cQ
}
cR:gF= *_i32(a,uint32(b)+4)
ew= *_i32(a,uint32(c)+1116)
*_i32(a,uint32(b)+4)=gF+(I-ew)
gG= *_i32(a,uint32(b))
ai=ew
eE=b6
cb=gG
eF=I
goto E
cN:gA= *_i32(a,uint32(b)+8)
et= *_i32(a,uint32(b)+4)
if uint32(ah)<uint32(gA-et){b7=ah
eu=au
ev=et
goto cP
}
goto cO
cQ:base.MemoryFill(m,eu+ev,C,b7)
goto cR
as:ez=ah
goto au
av:base.MemoryFill(m,eB+eC+20,C,b8)
goto aw
cA:gN= *_i32(a,uint32(b)+8)
eG= *_i32(a,uint32(b)+4)
if uint32(ai)<uint32(gN-eG){eH=cb
cc=eG
goto cC
}
goto cB
cD:base.MemoryCopy(m,eH+cc,eE,ai)
goto cE
aA:base.MemoryCopy(m,eO+eQ+20,eN,ci)
goto aB
aD:if av!=0{goto cS
}
cT:Fn13748(m,b,aj)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
gY= *_i32(a,uint32(c)+1116)
gZ= *_i32(a,uint32(b))
g0= *_i32(a,uint32(b)+4)
eV=gZ
cj=J-gY
eW=g0
cU:if cj!=0{goto cV
}
cW:g1= *_i32(a,uint32(u))
g2= *_i32(a,uint32(c)+1116)
*_i32(a,uint32(u))=g1+(J-g2)
goto j
cS:gW= *_i32(a,uint32(b)+8)
eU= *_i32(a,uint32(b)+4)
if uint32(aj)<uint32(gW-eU){eV=av
cj=aj
eW=eU
goto cU
}
goto cT
cV:base.MemoryFill(m,eV+eW,C,cj)
goto cW
aE:eZ=aj
goto aG
aH:base.MemoryFill(m,e1+e2+20,C,ck)
goto aI
}
func Fn14941(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c3,c4,n,ha,hb,c5,aE,hc,aF,hd,c6,c7,c8,c9,da,aG int32
var he,aH,hf,bx,f,O,s,aI,by,bz,ab,db,aJ,dc,aK,aL int32
var aM,hg,hh,dd,de,hi,hj,df,dg,dh,di,dj,dk,dl,aN,aO int32
var aP,hk,hl,dm,dn,do,aQ,aR,aS,hm,hn,dp,dq,dr,ds,dt int32
var du,bA,c,P,q,A,b,t,d,o,e,r,p,Q,R,B int32
var C,H,D,al,S,I,J,ho,hp,u,T,am,aT,aU,aV,hq int32
var dv,hr,aW,aX,aY,hs,ht,dw,dx,an,hu,bB,hv,bC,aZ,hw int32
var bD,hx,hy,hz,bE,U,dy,hA,hB,hC,hD,hE,hF,bF,hG,hH int32
var hI,bG,hJ,dz,dA,hK,bH,bI,bJ,dB,dC,ac,bK,dD,dE,bL int32
var ao,dF,hL,K,a0,bM,dG,hM,hN,hO,bN,dH,dI,hP,hQ,bO int32
var hR,hS,a1,bP,hT,hU,hV,dJ,hW,hX,hY,dK,dL,dM,dN,a2 int32
var dO,bQ,ad,v,bR,bS,ae,dP,j,V,af,ap,bT,dQ,hZ,h0 int32
var dR,h1,h2,dS,dT,dU,dV,dW,bU,dX,dY,h3,dZ,bV,h4,bW int32
var h5,a3,h6,bX,h7,d0,d1,d2,h8,d3,d4,d5,bY,h9,ia,d6 int32
var d7,d8,bZ,b0,b1,b2,d9,ib,ic,b3,b4,id,b5,ie,b6,ig int32
var b7,ea,ih,ii,eb,ec,ed,ij,ee,ik,il,ef,im,in,io,ip int32
var eg,iq,ir,w,W,aq,a4,a5,a6,is,eh,it,a7,a8,a9,iu int32
var iv,ei,ej,ar,iw,b8,ix,b9,ba,iy,ca,iz,iA,iB,cb,ek int32
var as,el,cc,bb,cd,at,iC,ce,em,au,en,iD,x,ag,bc,cf int32
var iE,iF,iG,iH,iI,cg,iJ,ch,iK,iL,eo,ep,bd,eq,er,be int32
var es,et,eu,ci,L,ev,bf,ew,bg,cj,iM,bh,bi,ex,ey,av int32
var ez,eA,ah,ck,eB,bj,X,iN,cl,bk,eC,eD,cm,eE,iO,iP int32
var eF,eG,eH,eI,eJ,eK,eL,cn,co,eM,eN,eO,eP,eQ,eR,eS int32
var eT,eU,eV,eW,eX,eY,eZ,e0,iQ,e1,e2,bl,e3,e4,aw,e5 int32
var k,e6,cp,cq,e7,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi int32
var fj,fk,fl,iR,cr,fm,iS,iT,fn,fo,fp,iU,fq,iV,y,g int32
var fr,fs,ft,fu,E,fv,cs,ax,bm,fw,fx,fy,fz,ai,l,fA int32
var fB,fC,fD,ct,cu,fE,fF,fG,z,fH,iW,fI,iX,bn,fJ,Y int32
var fK,cv,cw,fL,fM,iY,fN,fO,ay,fP,iZ,fQ,fR,cx,cy,h int32
var cz,i,bo,fS,fT,i0,fU,az,cA,bp,i1,N,fV,i2,i3,fW int32
var i4,i5,fX,i6,i7,fY,i8,cB,fZ,cC,f0,i9,f1,f2,ja,f3 int32
var f4,jb,jc,jd,f5,f6,f7,je,bq,jf,jg,f8,jh,ji,jj,cD int32
var jk,f9,ga,jl,gb,jm,Z,aA,br,aj,aB,gc,gd,ge,gf,gg int32
var gh,ak,aC,gi,gj,gk,gl,cE,aD,gm,gn,cF,gp,cG,jn,cH int32
var gq,gr,gs,gt,gu,F,G,jo,gv,jp,gw,jq,gx,jr,gy,js int32
var gz,jt,gA,ju,gB,jv,gC,gD,jw,cI,jx,jy,jz,aa,gE,jA int32
var gF,cJ,gG,gH,gI,gJ,jB,jC,cK,jD,cL,cM,jE,jF,gK,gL int32
var gM,gN,gO,gP,gQ,gR,gS,gT,gU,gV,gW,gX,gY,gZ,g0,g1 int32
var g2,g3,g4,cN,cO,cP,cQ,bs,bt,cR,bu,cS,bv,cT,cU,cV int32
var cW,cX,bw,cY,cZ,c0,c1,c2,g5,g6,g7 int32
var jG,jH,g8,jI,jJ,jK,jL,jM,jN,jO,jP,jQ,jR,jS,jT,jU int64
var jV,jW,g9,jX,jY,jZ,j0,j1,j2,j3,j4,j5,j6,j7,j8,j9 int64
var ka,kb,kc,kd int64
c3=0
c4=m.G0
n=c4+ -64
m.G0=n
ha= *_i32(a,uint32(l0)+12)
hb= *_i32(a,uint32(l0)+4)
c5= *_i32(a,uint32(l0)+204)
aE= *_i32(a,uint32(l0)+200)
hc= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(n)+60)=hc
aF= *_i32(a,uint32(l0)+132)
hd= *_i32(a,uint32(l0)+128)
*_i64(a,uint32(n)+48)=0
*_i32(a,uint32(n)+56)=c3
c6=6
if uint32(c6)<=uint32(aE){goto z
}
c7=aE
A:c8=3
if uint32(c8)<=uint32(aE){goto B
}
c9=0
C:da=l0+112
aG= *_i32(a,uint32(l0)+212)
if aG!=0{goto D
}
*_i32(a,uint32(n)+32)=0
g8=0
*_i64(a,uint32(n)+24)=g8
*_i64(a,uint32(n)+16)=g8
E:aH=l3+l4
hf= *_i32(a,uint32(l5<<4+27895088+c9<<2))
*_i64(a,uint32(n)+36)=0
bx=0
*_i32(a,uint32(n)+44)=bx
f=c4+ -48
O= *_i32(a,uint32(f)+12)
if O!=0{goto F
}
G: *_i64(a,uint32(f)+20)= -1
c:Fn14943(m,da,l3,l4,0)
a=m.M
dr=base.B2i32(l3==hb+ha)
if dr<l4-8{goto H
}
g5=l3
g6=n
g7=aH
I:m.G0=g6- -64
return g7-g5
z:c7=c6
goto A
B:c9=c7-c8
goto C
D:he= *_i32(a,uint32(aG)+16)
*_i32(a,uint32(n)+32)=he
jG= *_i64(a,uint32(aG)+8)
*_i64(a,uint32(n)+24)=jG
jH= *_i64(a,uint32(aG))
*_i64(a,uint32(n)+16)=jH
goto E
J:aI= *_i32(a,uint32(f))
by=aI+s*12
bz= *_i32(a,uint32(by)+4)
ab= *_i32(a,uint32(f)+8)
db=bz-ab
if uint32(db)<=uint32(bz){goto K
}
aJ=0
L:if uint32(l4)<=uint32(aJ){goto M
}
hi= *_i32(a,uint32(by)+8)
hj= *_i32(a,uint32(by))
*_i32(a,uint32(f)+28)=hj
df=bx+aJ
*_i32(a,uint32(f)+20)=df
dg=ab-bz
if uint32(dg)<=uint32(ab){goto N
}
dh=0
O:di=hi-dh
dj=df+di
*_i32(a,uint32(f)+24)=dj
dk=bx+l4
if uint32(dk)<uint32(dj){goto P
}
do=ab+aJ+di
if do==0{goto f
}
if s==O{goto f
}
aQ=s+1
aR=s*12+aI+8
aS=do
Q:hm= *_i32(a,uint32(aR))
hn= *_i32(a,uint32(aR-4))
dp=hm+hn
if uint32(aS)<uint32(dp){goto R
}
*_i32(a,uint32(f)+4)=aQ
dq=aS-dp
if dq==0{goto f
}
if base.B2i32(aQ==O)==0{aQ=aQ+1
aR=aR+12
aS=dq
goto Q
}
f: *_i32(a,uint32(f)+8)=0
goto c
F:s= *_i32(a,uint32(f)+4)
if uint32(s)<uint32(O){goto J
}
goto G
R: *_i32(a,uint32(f)+8)=aS
goto c
S: *_i32(a,uint32(f)+8)=aP
goto c
T: *_i32(a,uint32(f)+8)=aM
goto c
K:aJ=db
goto L
M: *_i64(a,uint32(f)+20)= -1
dc=l4+ab
if dc==0{goto g
}
if s==O{goto g
}
aK=s+1
aL=s*12+aI+8
aM=dc
U:hg= *_i32(a,uint32(aL))
hh= *_i32(a,uint32(aL-4))
dd=hg+hh
if uint32(aM)<uint32(dd){goto T
}
*_i32(a,uint32(f)+4)=aK
de=aM-dd
if de==0{goto g
}
if base.B2i32(aK==O)==0{aK=aK+1
aL=aL+12
aM=de
goto U
}
g: *_i32(a,uint32(f)+8)=0
goto c
N:dh=dg
goto O
P: *_i32(a,uint32(f)+24)=dk
dl=l4+ab
if dl==0{goto h
}
if s==O{goto h
}
aN=s+1
aO=s*12+aI+8
aP=dl
V:hk= *_i32(a,uint32(aO))
hl= *_i32(a,uint32(aO-4))
dm=hk+hl
if uint32(aP)<uint32(dm){goto S
}
*_i32(a,uint32(f)+4)=aN
dn=aP-dm
if dn==0{goto h
}
if base.B2i32(aN==O)==0{aN=aN+1
aO=aO+12
aP=dn
goto V
}
h: *_i32(a,uint32(f)+8)=0
goto c
H:ds=4095
if uint32(ds)<=uint32(c5){goto W
}
dt=c5
X:du=3
if aE==du{goto Y
}
bA=4
Z:c=l0
P=l1
q=l2
A=l3
b=n
t=l3
d=aF
o=l3+dr
e=hd
r=aH
p=bA
Q=aH-32
R=da
B=hf
C=dt
H=aH-8
D=aF+16
al=c3
S=aF+28
I=aF+40
J=(bA-1)&3*28
aa:ho=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,e,c,b+60,o,r,q,base.B2i32(t==o),p)
a=m.M
hp=m.ExcPending
if hp!=0{goto l
}
*_i32(a,uint32(b))=ho
u=b+16
T=o-A
am=0
aT= *_i32(a,uint32(u)+12)
if aT==am{goto a
}
aU= *_i32(a,uint32(u)+4)
if uint32(aT)<=uint32(aU){goto a
}
aV= *_i32(a,uint32(u)+24)
if uint32(aV)<=uint32(T){goto ab
}
bB=aV
ac:hv= *_i32(a,uint32(u)+20)
if uint32(T)<uint32(hv){goto a
}
if uint32(bB)<=uint32(T){goto a
}
bC=bB-T
if uint32(bC)<uint32(p){goto a
}
aZ= *_i32(a,uint32(b))
if aZ!=0{goto ad
}
ae:bD=3
*_i32(a,uint32(e+aZ<<(uint(bD)%32))+4)=bC
hx= *_i32(a,uint32(b))
hy= *_i32(a,uint32(u)+28)
*_i32(a,uint32(e+hx<<(uint(bD)%32)))=hy+bD
hz= *_i32(a,uint32(b))
*_i32(a,uint32(b))=hz+1
a:bE= *_i32(a,uint32(b))
if bE==0{goto af
}
U=o-t
*_i32(a,uint32(d)+12)=U
*_i32(a,uint32(d)+8)=0
dy=1
hA= *_i32(a,uint32(c)+168)
if hA==dy{bG=7936-base.I32_clz(U+dy)<<8
goto m
}
if U==131072{goto ag
}
hE= *_i32(a,uint32(c)+156)
if 64<=uint32(U){goto ah
}
hF=int32(*_u8(a,uint32(U)+uint32(_consts[3])))
bF=hF
ai:hG=int32(*_u8(a,uint32(bF)+uint32(_consts[4])))
hH= *_i32(a,uint32(c)+116)
hI= *_i32(a,uint32(hH+bF<<2))
bG=hE+(hG+base.I32_clz(hI+1))<<8-7936
m: *_i32(a,uint32(d))=bG
hJ= *_i32(a,uint32(q)+8)
*_i32(a,uint32(D)+8)=hJ
jI= *_i64(a,uint32(q))
*_i64(a,uint32(D))=jI
dz=e+bE<<3
dA= *_i32(a,uint32(dz-4))
if uint32(C)<uint32(dA){goto aj
}
bH=o-t+1
bI=0
ak:bJ=bI+d
*_i32(a,uint32(bJ+40))=bH
*_i32(a,uint32(bJ+36))=0
dB=28
*_i32(a,uint32(bJ+dB))=1073741824
dC=bI+dB
if J!=dC{bH=bH+1
bI=dC
goto ak
}
ac=p
bK=0
al:dD=e+bK<<3
dE= *_i32(a,uint32(dD)+4)
if uint32(ac)<=uint32(dE){goto am
}
a2=ac
an:dO=bK+1
if dO!=bE{ac=a2
bK=dO
goto al
}
*_i32(a,uint32(d+a2*28))=1073741824
bQ=1
ad=a2-bQ
v=bQ
bR=0
bS=bQ
ao:ae=v+o
dP=28
j=d+v*dP
V= *_i32(a,uint32(j-16))
af=V+1
ap=j-dP
bT= *_i32(a,uint32(ap))
dQ= *_i32(a,uint32(c)+168)
hZ= *_i32(a,uint32(c)+176)
if hZ!=2{goto ap
}
dW=bT+2048
if dQ==1{d6=dW
goto n
}
bU=dW
aq:if af==131072{goto ar
}
dZ= *_i32(a,uint32(c)+156)
bV=dZ-7936
if 64<=uint32(af){goto as
}
h4=int32(*_u8(a,uint32(V)+uint32(_consts[5])))
bW=h4
at:h5=int32(*_u8(a,uint32(bW)+uint32(_consts[4])))
a3= *_i32(a,uint32(c)+116)
h6= *_i32(a,uint32(a3+bW<<2))
bX=bV+(h5+base.I32_clz(h6+1))<<8
if V==131072{goto au
}
if uint32(V)<64{goto av
}
d0=a3
d1=bX
d2=bV
aw:d3=d0
d4=d1
d5=d2
bY=50-base.I32_clz(V)
ax:h9=int32(*_u8(a,uint32(bY)+uint32(_consts[4])))
ia= *_i32(a,uint32(d3+bY<<2))
bZ=bU
b0=d4
b1=(h9+base.I32_clz(ia+1))<<8+d5
o:b2=bZ+(b0-b1)
d9= *_i32(a,uint32(j))
if d9<b2{goto ay
}
jJ= *_i64(a,uint32(ap)+8)
*_i64(a,uint32(j)+8)=jJ
jK= *_i64(a,uint32(ap))
*_i64(a,uint32(j))=jK
ic= *_i32(a,uint32(ap)+24)
*_i32(a,uint32(j)+24)=ic
jL= *_i64(a,uint32(ap)+16)
*_i64(a,uint32(j)+16)=jL
*_i32(a,uint32(j)+12)=af
*_i32(a,uint32(j))=b2
b3=af
b4=b2
az:if b3==0{goto aA
}
aB:if uint32(H)<uint32(ae){ah=ad
goto i
}
if ad==v{goto aC
}
il= *_i32(a,uint32(j+28))
if il<=b4+128{ah=ad
goto i
}
ef=0
im= *_i32(a,uint32(c)+168)
if im!=1{goto aD
}
eg=ef
aE:iq=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,e,c,b+60,ae,r,j+16,base.B2i32(b3==ef),p)
a=m.M
ir=m.ExcPending
if ir!=0{goto l
}
*_i32(a,uint32(b))=iq
w=b+16
W=ae-A
aq=0
a4= *_i32(a,uint32(w)+12)
if a4==aq{goto b
}
a5= *_i32(a,uint32(w)+4)
if uint32(a4)<=uint32(a5){goto b
}
a6= *_i32(a,uint32(w)+24)
if uint32(a6)<=uint32(W){goto aF
}
b8=a6
aG:ix= *_i32(a,uint32(w)+20)
if uint32(W)<uint32(ix){goto b
}
if uint32(b8)<=uint32(W){goto b
}
b9=b8-W
if uint32(b9)<uint32(p){goto b
}
ba= *_i32(a,uint32(b))
if ba!=0{goto aH
}
aI:ca=3
*_i32(a,uint32(e+ba<<(uint(ca)%32))+4)=b9
iz= *_i32(a,uint32(b))
iA= *_i32(a,uint32(w)+28)
*_i32(a,uint32(e+iz<<(uint(ca)%32)))=iA+ca
iB= *_i32(a,uint32(b))
*_i32(a,uint32(b))=iB+1
b:cb= *_i32(a,uint32(b))
if cb==0{ah=ad
goto i
}
ek=e+cb<<3
as= *_i32(a,uint32(ek-4))
el=as+v
if uint32(C)<uint32(as){goto j
}
if 4095<uint32(el){goto j
}
if uint32(r)<=uint32(as+ae){goto j
}
cc=ad
bb=0
aJ:cd=e+bb<<3
at= *_i32(a,uint32(cd)+4)
if bb!=0{goto aK
}
ce=p
aL:if uint32(at)<uint32(ce){av=cc
goto p
}
em= *_i32(a,uint32(cd))
au=31-base.I32_clz(em)
if uint32(au)<=19{goto aM
}
en=au<<9-25549
aN:iD= *_i32(a,uint32(c)+168)
x=cc
ag=at
bc=at+bS
cf=0
aO:if iD!=1{goto aP
}
eo=(au-base.I32_clz(ag-2))<<8+12032
aQ:ep=eo+(eg+b4)
bd=ag+v
if uint32(x)<uint32(bd){goto aR
}
iM= *_i32(a,uint32(d+bd*28))
if iM<=ep{av=x
goto p
}
bh=x
q:bi=d+bd*28
*_i32(a,uint32(bi)+12)=0
*_i32(a,uint32(bi)+4)=em
*_i32(a,uint32(bi)+8)=ag
*_i32(a,uint32(bi))=ep
ex=1
ey=ag-ex
if uint32(ce)<=uint32(ey){x=bh
ag=ey
bc=bc+3
cf=cf+ex
goto aO
}
av=bh
p:ez=bb+1
if ez!=cb{cc=av
bb=ez
goto aJ
}
eA=28
*_i32(a,uint32(d+av*eA+eA))=1073741824
ah=av
i:ck=1
eB=v+ck
if uint32(eB)<=uint32(ah){ad=ah
v=eB
bR=bR+ck
bS=bS+ck
goto ao
}
bj=ah
aS:X=d+bj*28
jP= *_i64(a,uint32(X)+16)
*_i64(a,uint32(b)+48)=jP
iN= *_i32(a,uint32(X)+24)
*_i32(a,uint32(b)+56)=iN
cl= *_i32(a,uint32(X))
bk= *_i32(a,uint32(X)+8)
if bk==0{goto aT
}
eC=bj-bk
eD= *_i32(a,uint32(X)+4)
cm= *_i32(a,uint32(X)+12)
if cm==0{eF=c
eG=P
eH=q
eI=A
eJ=bk
eK=b
eL=t
cn=d
co=eC
eM=o
eN=e
eO=r
eP=p
eQ=Q
eR=R
eS=B
eT=C
eU=H
eV=D
eW=cl
eX=S
eY=I
eZ=J
e0=eD
goto r
}
eE=X+16
jQ= *_i64(a,uint32(eE))
iO= *_i32(a,uint32(eE)+8)
*_i32(a,uint32(q)+8)=iO
*_i64(a,uint32(q))=jQ
y=c
g=P
fr=q
fs=A
ft=eD
fu=bk
E=b
fv=cm
cs=t
ax=d
bm=eC-cm
fw=o
fx=e
fy=r
fz=p
ai=Q
l=R
fA=B
fB=C
fC=H
fD=D
ct=cl
cu=S
fE=I
fF=J
aU:fG=bm*28
z=ax+fG
fH=z+68
*_i32(a,uint32(fH))=fv
*_i32(a,uint32(z- -64))=fu
*_i32(a,uint32(z+60))=ft
*_i32(a,uint32(z+56))=ct
jU= *_i64(a,uint32(E)+48)
*_i64(a,uint32(z+72))=jU
iW= *_i32(a,uint32(E)+56)
*_i32(a,uint32(z+80))=iW
fI= *_i32(a,uint32(z)+12)
*_i32(a,uint32(fH))=fI
jV= *_i64(a,uint32(z)+16)
*_i64(a,uint32(E))=jV
iX= *_i32(a,uint32(z)+24)
*_i32(a,uint32(E)+8)=iX
bn=bm+2
fJ= *_i32(a,uint32(z)+8)
if fJ!=0{goto aV
}
cx=bn
aW:if uint32(cx)<=uint32(bn){goto aX
}
gI=cs
gJ=fw
aY:jB= *_i32(a,uint32(y)+176)
if jB!=2{goto aZ
}
a0:cK=7936
jD= *_i32(a,uint32(y)+148)
cL=1
cM=8
*_i32(a,uint32(y)+164)=cK-base.I32_clz(jD+cL)<<(uint(cM)%32)
jE= *_i32(a,uint32(y)+144)
*_i32(a,uint32(y)+160)=cK-base.I32_clz(jE+cL)<<(uint(cM)%32)
jF= *_i32(a,uint32(y)+140)
*_i32(a,uint32(y)+156)=cK-base.I32_clz(jF+cL)<<(uint(cM)%32)
cN=y
cO=g
cP=fr
cQ=fs
bs=E
bt=gI
cR=ax
bu=gJ
cS=fx
bv=fy
cT=fz
cU=ai
cV=l
cW=fA
cX=fB
bw=fC
cY=fD
cZ=ct
c0=cu
c1=fE
c2=fF
s:if uint32(bu)<uint32(bw){c=cN
P=cO
q=cP
A=cQ
b=bs
t=bt
d=cR
o=bu
e=cS
r=bv
p=cT
Q=cU
R=cV
B=cW
C=cX
H=bw
D=cY
al=cZ
S=c0
I=c1
J=c2
goto aa
}
g5=bt
g6=bs
g7=bv
goto I
W:dt=ds
goto X
Y:bA=du
goto Z
l:return 0
ab:if uint32(aV)<uint32(T){goto a1
}
a2:Fn14942(m,u,T,r-o)
a=m.M
hu= *_i32(a,uint32(u)+24)
bB=hu
goto ac
a1:hq= *_i32(a,uint32(u)+8)
dv=hq+(T-aV)
if dv==0{an=am
goto d
}
if aU==aT{an=am
goto d
}
hr= *_i32(a,uint32(u))
aW=hr+aU*12+8
aX=aU+1
aY=dv
a3:hs= *_i32(a,uint32(aW))
ht= *_i32(a,uint32(aW-4))
dw=hs+ht
if uint32(aY)<uint32(dw){goto a4
}
*_i32(a,uint32(u)+4)=aX
dx=aY-dw
if dx==0{an=am
goto d
}
if aX!=aT{aW=aW+12
aX=aX+1
aY=dx
goto a3
}
an=am
d: *_i32(a,uint32(u)+8)=an
goto a2
a4:an=aY
goto d
ad:if 4095<uint32(aZ){goto a
}
hw= *_i32(a,uint32(e+aZ<<3-4))
if uint32(bC)<=uint32(hw){goto a
}
goto ae
af:cN=c
cO=P
cP=q
cQ=A
bs=b
bt=t
cR=d
bu=o+1
cS=e
bv=r
cT=p
cU=Q
cV=R
cW=B
cX=C
bw=H
cY=D
cZ=al
c0=S
c1=I
c2=J
goto s
ag:hB= *_i32(a,uint32(c)+156)
hC= *_i32(a,uint32(c)+116)
hD= *_i32(a,uint32(hC)+140)
bG=hB+base.I32_clz(hD+1)<<8-3584
goto m
ah:bF=50-base.I32_clz(U)
goto ai
t:cN=gK
cO=gL
cP=gM
cQ=gN
bs=gP
bt=gQ
cR=gR
bu=gO+o
cS=gS
bv=gT
cT=gU
cU=gV
cV=gW
cW=gX
cX=gY
bw=gZ
cY=g0
cZ=g1
c0=g2
c1=g3
c2=g4
goto s
u:fl=cp+cq*28
iR= *_i32(a,uint32(fl)+24)
*_i32(a,uint32(k)+8)=iR
jR= *_i64(a,uint32(fl)+16)
*_i64(a,uint32(k))=jR
if 4<=uint32(aw){goto a5
}
cr=aw+base.B2i32(e4==0)-1
switch cr{case 0:goto a6
default:case 3:goto a7
}
iS= *_i32(a,uint32(k))
iT= *_i32(a,uint32(k+cr<<2))
fn=iS
fo=iT
a8:if cr==1{goto a9
}
fp=k|4
ba:iU= *_i32(a,uint32(fp))
*_i32(a,uint32(k)+8)=iU
*_i32(a,uint32(k)+4)=fn
fq=fo
bb: *_i32(a,uint32(k))=fq
a6:iV= *_i32(a,uint32(k)+8)
*_i32(a,uint32(bl)+8)=iV
jT= *_i64(a,uint32(k))
*_i64(a,uint32(bl))=jT
y=e1
g=e2
fr=bl
fs=e3
ft=aw
fu=e5
E=k
fv=0
cs=e6
ax=cp
bm=cq
fw=e7
fx=e8
fy=e9
fz=fa
ai=fb
l=fc
fA=fd
fB=fe
fC=ff
fD=fg
ct=fh
cu=fi
fE=fj
fF=fk
goto aU
aj:hK= *_i32(a,uint32(dz-8))
e1=c
e2=P
bl=q
e3=A
e4=U
aw=hK
e5=dA
k=b
e6=t
cp=d
cq=0
e7=o
e8=e
e9=r
fa=p
fb=Q
fc=R
fd=B
fe=C
ff=H
fg=D
fh=al
fi=S
fj=I
fk=J
goto u
am:bL= *_i32(a,uint32(dD))
ao=31-base.I32_clz(bL)
if uint32(ao)<=19{goto bc
}
dF=ao<<9-25549
bd:hL= *_i32(a,uint32(c)+168)
K=ac-3
a0=ac*28
bM=ac
be:dG=K+3
if base.B2i32(hL==1)==0{goto bf
}
bN=a0+d
dH=8
*_i32(a,uint32(bN+dH))=dG
dI=0
*_i32(a,uint32(bN+12))=dI
*_i32(a,uint32(bN+4))=bL
hP= *_i32(a,uint32(d))
dK=d+bM*28
dL=dI
dM=hP+(ao-base.I32_clz(K+1))<<(uint(dH)%32)+12032
bg: *_i32(a,uint32(dK))=dL+dM
dN=1
if uint32(K+4)<=uint32(dE){K=K+dN
a0=a0+28
bM=bM+dN
goto be
}
a2=K+4
goto an
bc:dF= -15821
goto bd
v:hR= *_i32(a,uint32(c)+120)
hS= *_i32(a,uint32(hR+bO<<2))
a1=a0+d
bP=8
*_i32(a,uint32(a1+bP))=dG
*_i32(a,uint32(a1+12))=0
*_i32(a,uint32(a1+4))=bL
hT= *_i32(a,uint32(c)+156)
hU= *_i32(a,uint32(c)+116)
hV= *_i32(a,uint32(hU))
dJ=1
hW= *_i32(a,uint32(d))
hX= *_i32(a,uint32(c)+160)
hY=int32(*_u8(a,uint32(bO)+uint32(_consts[6])))
dK=a1
dL=hT+base.I32_clz(hV+dJ)<<(uint(bP)%32)-7936
dM=hW+(hX+(hO+dF))+(base.I32_clz(hS+dJ)+(hY+(ao+base.I32_clz(hN+1))))<<(uint(bP)%32)
goto bg
bh:hQ=int32(*_u8(a,uint32(K)+uint32(_consts[7])))
bO=hQ
goto v
bf:hM= *_i32(a,uint32(c)+124)
hN= *_i32(a,uint32(hM+ao<<2))
hO= *_i32(a,uint32(c)+164)
if uint32(K)<128{goto bh
}
bO=67-base.I32_clz(K)
goto v
r:iQ= *_i32(a,uint32(cn+co*28)+12)
e1=eF
e2=eG
bl=eH
e3=eI
e4=iQ
aw=e0
e5=eJ
k=eK
e6=eL
cp=cn
cq=co
e7=eM
e8=eN
e9=eO
fa=eP
fb=eQ
fc=eR
fd=eS
fe=eT
ff=eU
fg=eV
fh=eW
fi=eX
fj=eY
fk=eZ
goto u
j:if as==0{gK=c
gL=P
gM=q
gN=A
gO=el
gP=b
gQ=t
gR=d
gS=e
gT=r
gU=p
gV=Q
gW=R
gX=B
gY=C
gZ=H
g0=D
g1=al
g2=S
g3=I
g4=J
goto t
}
iP= *_i32(a,uint32(ek-8))
eF=c
eG=P
eH=q
eI=A
eJ=as
eK=b
eL=t
cn=d
co=v
eM=o
eN=e
eO=r
eP=p
eQ=Q
eR=R
eS=B
eT=C
eU=H
eV=D
eW=al
eX=S
eY=I
eZ=J
e0=iP
goto r
n:d7=7936
d8=8
bZ=d6
b0=d7-base.I32_clz(V+2)<<(uint(d8)%32)
b1=d7-base.I32_clz(af)<<(uint(d8)%32)
goto o
ap:if dQ==1{goto bi
}
h0= *_i32(a,uint32(c)+112)
dR=1
h1=int32(*_u8(a,uint32(ae-dR)))
h2= *_i32(a,uint32(h0+h1<<2))
dS=7936-base.I32_clz(h2+dR)<<8
dT= *_i32(a,uint32(c)+152)
dU=dT-256
if uint32(dU)<uint32(dS){goto bj
}
dV=dS
bk:bU=dT-dV+bT
goto aq
bi:d6=bT+1536
goto n
bj:dV=dU
goto bk
av:h8=int32(*_u8(a,uint32(V)+uint32(_consts[3])))
d3=a3
d4=bX
d5=bV
bY=h8
goto ax
ar:dX= *_i32(a,uint32(c)+156)
dY= *_i32(a,uint32(c)+116)
h3= *_i32(a,uint32(dY)+140)
d0=dY
d1=dX+base.I32_clz(h3+1)<<8-3584
d2=dX-7936
goto aw
as:bW=50-base.I32_clz(af)
goto at
au:h7= *_i32(a,uint32(a3)+140)
bZ=bU
b0=bX
b1=dZ+base.I32_clz(h7+1)<<8-3584
goto o
ay:ib= *_i32(a,uint32(j)+12)
b3=ib
b4=d9
goto az
aA:id= *_i32(a,uint32(j)+8)
b5=d+(v-id)*28
jM= *_i64(a,uint32(b5)+16)
*_i64(a,uint32(b))=jM
ie= *_i32(a,uint32(b5)+24)
*_i32(a,uint32(b)+8)=ie
b6= *_i32(a,uint32(j)+4)
if 4<=uint32(b6){goto bl
}
ig= *_i32(a,uint32(b5)+12)
b7=b6+base.B2i32(ig==0)-1
switch b7{case 0:goto bm
default:case 3:goto bn
}
ih= *_i32(a,uint32(b))
ii= *_i32(a,uint32(b+b7<<2))
eb=ih
ec=ii
bo:if b7==1{goto bp
}
ed=b|4
bq:ij= *_i32(a,uint32(ed))
*_i32(a,uint32(b)+8)=ij
*_i32(a,uint32(b)+4)=eb
ee=ec
br: *_i32(a,uint32(b))=ee
bm:ik= *_i32(a,uint32(b)+8)
*_i32(a,uint32(j)+24)=ik
jO= *_i64(a,uint32(b))
*_i64(a,uint32(j)+16)=jO
goto aB
bl:jN= *_i64(a,uint32(b))
*_i64(a,uint32(b)+4)=jN
ee=b6-3
goto br
bn:ea= *_i32(a,uint32(b))
eb=ea
ec=ea-1
goto bo
bp:ed=b+8
goto bq
aC:bj=v
goto aS
aD:in= *_i32(a,uint32(c)+156)
io= *_i32(a,uint32(c)+116)
ip= *_i32(a,uint32(io))
eg=in+base.I32_clz(ip+1)<<8-7936
goto aE
aF:if uint32(a6)<uint32(W){goto bs
}
bt:Fn14942(m,w,W,r-ae)
a=m.M
iw= *_i32(a,uint32(w)+24)
b8=iw
goto aG
bs:is= *_i32(a,uint32(w)+8)
eh=is+(W-a6)
if eh==0{ar=aq
goto e
}
if a5==a4{ar=aq
goto e
}
it= *_i32(a,uint32(w))
a7=it+a5*12+8
a8=a5+1
a9=eh
bu:iu= *_i32(a,uint32(a7))
iv= *_i32(a,uint32(a7-4))
ei=iu+iv
if uint32(a9)<uint32(ei){goto bv
}
*_i32(a,uint32(w)+4)=a8
ej=a9-ei
if ej==0{ar=aq
goto e
}
if a8!=a4{a7=a7+12
a8=a8+1
a9=ej
goto bu
}
ar=aq
e: *_i32(a,uint32(w)+8)=ar
goto bt
bv:ar=a9
goto e
aH:if 4095<uint32(ba){goto b
}
iy= *_i32(a,uint32(e+ba<<3-4))
if uint32(b9)<=uint32(iy){goto b
}
goto aI
aK:iC= *_i32(a,uint32(cd-4))
ce=iC+1
goto aL
aM:en= -15821
goto aN
aP:iE= *_i32(a,uint32(c)+124)
iF= *_i32(a,uint32(iE+au<<2))
iG= *_i32(a,uint32(c)+160)
iH= *_i32(a,uint32(c)+164)
iI= *_i32(a,uint32(c)+120)
cg=ag-3
if 128<=uint32(cg){goto bw
}
iJ=int32(*_u8(a,uint32(cg)+uint32(_consts[7])))
ch=iJ
bx:iK= *_i32(a,uint32(iI+ch<<2))
iL=int32(*_u8(a,uint32(ch)+uint32(_consts[6])))
eo=iG+(en+iH)+(base.I32_clz(iK+1)+(iL+(base.I32_clz(iF+1)+au)))<<8
goto aQ
bw:ch=67-base.I32_clz(cg)
goto bx
aR:eq=x+cf
er=(at+v-eq)&3
if er!=0{goto by
}
ci=x
bz:if uint32(at+bR-eq)<3{bh=ci
goto q
}
L=d+(x+(bc-x)&3)*28
ev=ci
bA:bf=1
*_i32(a,uint32(L+124))=bf
ew=L+112
bg=1073741824
*_i32(a,uint32(ew))=bg
*_i32(a,uint32(L+96))=bf
*_i32(a,uint32(L+84))=bg
*_i32(a,uint32(L+68))=bf
*_i32(a,uint32(L+56))=bg
*_i32(a,uint32(L+40))=bf
*_i32(a,uint32(L+28))=bg
cj=ev+4
if uint32(cj)<uint32(bd){L=ew
ev=cj
goto bA
}
bh=cj
goto q
by:be=I+x*28
es=(bc-x)&3
bB:et=1
*_i32(a,uint32(be))=et
*_i32(a,uint32(be-12))=1073741824
eu=es-et
if eu!=0{be=be+28
es=eu
goto bB
}
ci=er+x
goto bz
aT:gK=c
gL=P
gM=q
gN=A
gO=bj
gP=b
gQ=t
gR=d
gS=e
gT=r
gU=p
gV=Q
gW=R
gX=B
gY=C
gZ=H
g0=D
g1=cl
g2=S
g3=I
g4=J
goto t
a5:jS= *_i64(a,uint32(k))
*_i64(a,uint32(k)+4)=jS
fq=aw-3
goto bb
a7:fm= *_i32(a,uint32(k))
fn=fm
fo=fm-1
goto a8
a9:fp=k+8
goto ba
aV:jW= *_i64(a,uint32(z))
Y=fG+cu
fK=bn
cv=fI
cw=fJ
fL=bm
g9=jW
bC: *_i64(a,uint32(Y))=g9
fM=Y+12
*_i32(a,uint32(fM))=cv
*_i32(a,uint32(Y+8))=cw
jX= *_i64(a,uint32(E))
*_i64(a,uint32(Y+16))=jX
iY= *_i32(a,uint32(E)+8)
*_i32(a,uint32(Y+24))=iY
fN=fL-(cv+cw)
fO=28
ay=ax+fN*fO
fP= *_i32(a,uint32(ay)+8)
jY= *_i64(a,uint32(ay))
iZ= *_i32(a,uint32(ay)+24)
jZ= *_i64(a,uint32(ay)+16)
fQ= *_i32(a,uint32(ay)+12)
*_i32(a,uint32(fM))=fQ
*_i64(a,uint32(E))=jZ
*_i32(a,uint32(E)+8)=iZ
fR=fK-1
if fP!=0{Y=Y-fO
fK=fR
cv=fQ
cw=fP
fL=fN
g9=jY
goto bC
}
cx=fR
goto aW
aX:cy=cx
h=cs
bD:cz=ax+cy*28
i= *_i32(a,uint32(cz)+12)
bo= *_i32(a,uint32(cz)+8)
if bo!=0{goto bE
}
cJ=h
gG=i+h
bF:gH=cy+1
if uint32(gH)<=uint32(bn){cy=gH
h=cJ
goto bD
}
gI=cJ
gJ=gG
goto aY
bE:fS= *_i32(a,uint32(cz)+4)
fT=0
i0= *_i32(a,uint32(l)+64)
if i0!=2{goto bG
}
bH:jc= *_i32(a,uint32(l)+4)
if 64<=uint32(i){goto bI
}
jd=int32(*_u8(a,uint32(i)+uint32(_consts[3])))
f5=jd
bJ:f6=2
f7=jc+f5<<(uint(f6)%32)
je= *_i32(a,uint32(f7))
bq=1
*_i32(a,uint32(f7))=je+bq
jf= *_i32(a,uint32(l)+28)
*_i32(a,uint32(l)+28)=jf+bq
jg= *_i32(a,uint32(l)+12)
f8=jg+(31-base.I32_clz(fS))<<(uint(f6)%32)
jh= *_i32(a,uint32(f8))
*_i32(a,uint32(f8))=jh+bq
ji= *_i32(a,uint32(l)+36)
*_i32(a,uint32(l)+36)=ji+bq
jj= *_i32(a,uint32(l)+8)
cD=bo-3
if 128<=uint32(cD){goto bK
}
jk=int32(*_u8(a,uint32(cD)+uint32(_consts[7])))
f9=jk
bL:ga=jj+f9<<2
jl= *_i32(a,uint32(ga))
gb=1
*_i32(a,uint32(ga))=jl+gb
jm= *_i32(a,uint32(l)+32)
*_i32(a,uint32(l)+32)=jm+gb
Z= *_i32(a,uint32(g)+12)
aA=i+h
if uint32(aA)<=uint32(ai){goto bM
}
if uint32(h)<=uint32(ai){goto bN
}
cE=Z
aD=h
bO:if uint32(aA)<=uint32(aD){goto k
}
gm=aA-aD
gn=gm&7
if gn!=0{goto bP
}
gt=cE
gu=aD
bQ:if uint32(gm-1)<7{goto k
}
F=gt
G=gu
bR:jo=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(F))=uint8(jo)
gv=1
jp=int32(*_u8(a,uint32(G+gv)))
*_u8(a,uint32(F+gv))=uint8(jp)
gw=2
jq=int32(*_u8(a,uint32(G+gw)))
*_u8(a,uint32(F+gw))=uint8(jq)
gx=3
jr=int32(*_u8(a,uint32(G+gx)))
*_u8(a,uint32(F+gx))=uint8(jr)
gy=4
js=int32(*_u8(a,uint32(G+gy)))
*_u8(a,uint32(F+gy))=uint8(js)
gz=5
jt=int32(*_u8(a,uint32(G+gz)))
*_u8(a,uint32(F+gz))=uint8(jt)
gA=6
ju=int32(*_u8(a,uint32(G+gA)))
*_u8(a,uint32(F+gA))=uint8(ju)
gB=7
jv=int32(*_u8(a,uint32(G+gB)))
*_u8(a,uint32(F+gB))=uint8(jv)
gC=8
gD=G+gC
if gD!=aA{F=F+gC
G=gD
goto bR
}
k:jw= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=jw+i
cI= *_i32(a,uint32(g)+4)
if uint32(i)<65536{aa=cI
goto w
}
*_i32(a,uint32(g)+36)=1
jx= *_i32(a,uint32(g))
*_i32(a,uint32(g)+40)=(cI-jx)>>3
aa=cI
w: *_i32(a,uint32(aa))=fS
*_u16(a,uint32(aa)+4)=uint16(i)
gE=bo-3
if 65536<=uint32(gE){goto bS
}
bT: *_u16(a,uint32(aa)+6)=uint16(gE)
*_i32(a,uint32(g)+4)=aa+8
gF=aA+bo
cJ=gF
gG=gF
goto bF
bG:if i==0{goto x
}
fU=i&3
az= *_i32(a,uint32(l))
if 4<=uint32(i){goto bU
}
fZ=fT
bV:cC=h+fZ
f0=fU
bW:i9=int32(*_u8(a,uint32(cC)))
f1=2
f2=az+i9<<(uint(f1)%32)
ja= *_i32(a,uint32(f2))
*_i32(a,uint32(f2))=ja+f1
f3=1
f4=f0-f3
if f4!=0{cC=cC+f3
f0=f4
goto bW
}
x:jb= *_i32(a,uint32(l)+24)
*_i32(a,uint32(l)+24)=jb+i<<1
goto bH
bU:cA=fT
bX:bp=h+cA
i1=int32(*_u8(a,uint32(bp)))
N=2
fV=az+i1<<(uint(N)%32)
i2= *_i32(a,uint32(fV))
*_i32(a,uint32(fV))=i2+N
i3=int32(*_u8(a,uint32(bp+1)))
fW=az+i3<<(uint(N)%32)
i4= *_i32(a,uint32(fW))
*_i32(a,uint32(fW))=i4+N
i5=int32(*_u8(a,uint32(bp+N)))
fX=az+i5<<(uint(N)%32)
i6= *_i32(a,uint32(fX))
*_i32(a,uint32(fX))=i6+N
i7=int32(*_u8(a,uint32(bp+3)))
fY=az+i7<<(uint(N)%32)
i8= *_i32(a,uint32(fY))
*_i32(a,uint32(fY))=i8+N
cB=cA+4
if i&-4!=cB{cA=cB
goto bX
}
if fU==0{goto x
}
fZ=cB
goto bV
bI:f5=50-base.I32_clz(i)
goto bJ
bK:f9=67-base.I32_clz(cD)
goto bL
y:jy= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=jy+i
jz= *_i32(a,uint32(g)+4)
aa=jz
goto w
bM:j0= *_i64(a,uint32(h))
j1= *_i64(a,uint32(h)+8)
*_i64(a,uint32(Z)+8)=j1
*_i64(a,uint32(Z))=j0
if uint32(i)<17{goto y
}
j2= *_i64(a,uint32(h)+16)
br= *_i32(a,uint32(g)+12)
j3= *_i64(a,uint32(h)+24)
*_i64(a,uint32(br)+24)=j3
*_i64(a,uint32(br)+16)=j2
if uint32(i)<33{goto y
}
aj=br+32
aB=h+48
bY:gc=16
gd=aB-gc
j4= *_i64(a,uint32(gd))
j5= *_i64(a,uint32(gd)+8)
*_i64(a,uint32(aj)+8)=j5
*_i64(a,uint32(aj))=j4
j6= *_i64(a,uint32(aB))
j7= *_i64(a,uint32(aB)+8)
*_i64(a,uint32(aj+24))=j7
*_i64(a,uint32(aj+gc))=j6
ge=32
gf=aj+ge
if uint32(gf)<uint32(br+i){aj=gf
aB=aB+ge
goto bY
}
goto k
bN:j8= *_i64(a,uint32(h))
j9= *_i64(a,uint32(h)+8)
*_i64(a,uint32(Z)+8)=j9
*_i64(a,uint32(Z))=j8
gg=ai-h
gh=Z+gg
if 17<=uint32(gg){goto bZ
}
b0:cE=gh
aD=ai
goto bO
bZ:ak=Z+16
aC=h+32
b1:gi=16
gj=aC-gi
ka= *_i64(a,uint32(gj))
kb= *_i64(a,uint32(gj)+8)
*_i64(a,uint32(ak)+8)=kb
*_i64(a,uint32(ak))=ka
kc= *_i64(a,uint32(aC))
kd= *_i64(a,uint32(aC)+8)
*_i64(a,uint32(ak+24))=kd
*_i64(a,uint32(ak+gi))=kc
gk=32
gl=ak+gk
if uint32(gl)<uint32(gh){ak=gl
aC=aC+gk
goto b1
}
goto b0
bP:cF=cE
gp=gn
cG=aD
b2:jn=int32(*_u8(a,uint32(cG)))
*_u8(a,uint32(cF))=uint8(jn)
cH=1
gq=cF+cH
gr=cG+cH
gs=gp-cH
if gs!=0{cF=gq
gp=gs
cG=gr
goto b2
}
gt=gq
gu=gr
goto bQ
bS: *_i32(a,uint32(g)+36)=2
jA= *_i32(a,uint32(g))
*_i32(a,uint32(g)+40)=(aa-jA)>>3
goto bT
aZ:jC= *_i32(a,uint32(y)+136)
*_i32(a,uint32(y)+152)=7936-base.I32_clz(jC+1)<<8
goto a0
}
func Fn16398(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ak,en,b,bN,bO,bP,cL,eo,ep,eq,er,cM,b9,es,cN,ca int32
var cO,bQ,cP,et,eu,ev,ew,cQ,cb,ex,cR,cc,bR,cS,ey,ez int32
var eA,eB,cT,cd,eC,cU,ce,bS,cV,eD,eE,eF,eG,cW,cf,eH int32
var cX,cg,bw,bT,eI,eJ,cY,bU,cZ,eK,eL,eM,eN,ch,eO,A int32
var c0,ci,c1,c2,eP,bV,eQ,c,eR,cj,y,eS,B,eT,eU,eV int32
var eW,eX,eY,eZ,e0,e1,e2,ck,d,c3,c4,cl,c5,e,cm,c6 int32
var c7,c8,c9,da,db,dc,al,dd,de,df,dg,dh,di,bx,f,G int32
var D,am,dj,e3,e4,e5,cn,dk,dl,dm,an,ao,ap,aq,H,g int32
var ar,as,e6,e7,e8,co,dn,do,dp,by,bz,dq,cp,at,au,I int32
var h,av,aw,e9,fa,fb,cq,dr,ds,dt,bA,bB,J,K,i,ax int32
var L,ay,fc,fd,fe,cr,du,dv,dw,bC,bD,az,aA,aB,j,N int32
var aC,ff,fg,fh,cs,dx,dy,dz,bE,bF,aD,aE,k,aF,O,aG int32
var fi,fj,fk,ct,dA,dB,dC,bG,bH,P,Q,bI,l,aH,aI,fl int32
var cu,dD,dE,dF,bW,bX,aJ,aK,n,aL,R,aM,fm,fn,fo,cv int32
var dG,aN,aO,aP,aQ,aR,o,S,aS,fp,fq,fr,cw,dH,aT,aU int32
var T,U,p,aV,V,aW,fs,ft,fu,cx,dI,aX,aY,aZ,a0,a1 int32
var q,W,a2,fv,fw,fx,cy,dJ,a3,a4,X,Y,r,Z,a5,a6 int32
var fy,fz,fA,cz,dK,bJ,bK,bY,bZ,z,fB,fC,fD,b0,b1,s int32
var a7,aa,a8,fE,fF,fG,cA,dL,a9,ba,bb,bc,bd,t,ab,be int32
var fH,fI,fJ,cB,dM,bf,bg,ac,ad,u,bh,ae,bi,fK,fL,fM int32
var cC,dN,bj,bk,bl,bm,af,v,E,bn,dO,fN,fO,fP,cD,dP int32
var ag,ah,bo,bp,w,bq,bL,br,fQ,cE,dQ,dR,dS,b2,b3,bM int32
var cF,F,fR,fS,cG,cH,fT,dT,dU,dV,b4,ai,aj,dW,dX,dY int32
var dZ,d0,d1,d2,d3,bs,d4,d5,b5,d6,fU,fV,fW,fX,d7,cI int32
var fY,d8,cJ,fZ,f0,f1,d9,cK,f2,f3,f4,f5,f6,f7,f8,C int32
var f9,ga,ea,x,b6,gb,gc,gd,bt,ge,gf,gg,gh,b7,gi,eb int32
var ec,ed,ee,ef,gj,gk,gl,gm,eg,eh,gn,ei,ej,b8,gp,gq int32
var gr,gs,ek,gt,bu,gu,gv,gw,el,gx,gy,gz,gA,em,gB,gC int32
var gD,gE,gF,bv int32
ak=0
en=m.G0
b=en-16
m.G0=b
if l3==ak{bv=ak
goto c
}
if l2==0{bv=ak
goto c
}
if l4==0{bv=ak
goto c
}
bN= *_i32(a,uint32(l0)+4)
bO=9391874
bP=0
ao:cL=l4+bP
eo=int32(*_i8(a,uint32(cL)))
ep=Fn18778(m,eo)
a=m.M
eq=int32(*_i8(a,uint32(bP)+uint32(_consts[8])))
er=Fn18778(m,eq)
a=m.M
cM=ep-er
if cM!=0{ca=cM
goto v
}
b9=0
es=int32(*_u8(a,uint32(cL)))
if es==b9{ca=b9
goto v
}
cN=bP+1
if uint32(cN)<13{bP=cN
goto ao
}
ca=b9
v:if ca==0{goto ap
}
cO=196608
bQ=0
aq:cP=l4+bQ
et=int32(*_i8(a,uint32(cP)))
eu=Fn18778(m,et)
a=m.M
ev=int32(*_i8(a,uint32(bQ)+uint32(_consts[9])))
ew=Fn18778(m,ev)
a=m.M
cQ=eu-ew
if cQ!=0{cc=cQ
goto w
}
cb=0
ex=int32(*_u8(a,uint32(cP)))
if ex==cb{cc=cb
goto w
}
cR=bQ+1
if uint32(cR)<11{bQ=cR
goto aq
}
cc=cb
w:if cc==0{goto ar
}
bR=0
as:cS=l4+bR
ey=int32(*_i8(a,uint32(cS)))
ez=Fn18778(m,ey)
a=m.M
eA=int32(*_i8(a,uint32(bR)+uint32(_consts[10])))
eB=Fn18778(m,eA)
a=m.M
cT=ez-eB
if cT!=0{ce=cT
goto x
}
cd=0
eC=int32(*_u8(a,uint32(cS)))
if eC==cd{ce=cd
goto x
}
cU=bR+1
if uint32(cU)<9{bR=cU
goto as
}
ce=cd
x:if ce==0{bw=cO
bT=bO
goto h
}
bS=0
at:cV=l4+bS
eD=int32(*_i8(a,uint32(cV)))
eE=Fn18778(m,eD)
a=m.M
eF=int32(*_i8(a,uint32(bS)+uint32(_consts[11])))
eG=Fn18778(m,eF)
a=m.M
cW=eE-eG
if cW!=0{cg=cW
goto y
}
cf=0
eH=int32(*_u8(a,uint32(cV)))
if eH==cf{cg=cf
goto y
}
cX=bS+1
if uint32(cX)<9{bS=cX
goto at
}
cg=cf
y:if cg!=0{goto au
}
bw=131072
bT=bO
h:eI= *_i32(a,uint32(l5)+16)
*_i32(a,uint32(l5)+16)=eI&-196609|bw
bU=bw
cZ=bT
av:eK= *_i32(a,uint32(bN)+116)
eL=int32(*_u8(a,uint32(eK)+40))
if eL&16!=0{goto aw
}
Fn17928(m)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
Fn17929(m,9129340,1209,8459146)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
ch=0
Fn17930(m,20,158,ch,ch)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
bv=ch
c:m.G0=b+16
return bv
d:c0= *_i32(a,uint32(l0)+1004)
ci= *_i32(a,uint32(l0)+1000)
c1= *_i32(a,uint32(l0)+1012)
c2= *_i32(a,uint32(l0)+1008)
eP= *_i32(a,uint32(bN)+104)
bV=m.T0[eP].(func(*base.Module)int32)(m)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if bV<=0{dq=ak
goto z
}
c=Fn18720(m,bV,20,9129340,1427)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if c==0{goto e
}
cj=0
y=ak
ax:eS= *_i32(a,uint32(bN)+108)
B=m.T0[eS].(func(*base.Module,int32)int32)(m,cj)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
if B==0{d=y
goto b
}
eU= *_i32(a,uint32(B))
if eU==0{d=y
goto b
}
eV= *_i32(a,uint32(B)+16)
if eV&c2!=0{d=y
goto b
}
eW= *_i32(a,uint32(B)+20)
if eW&c1!=0{d=y
goto b
}
eX= *_i32(a,uint32(B)+24)
if eX&ci!=0{d=y
goto b
}
eY= *_i32(a,uint32(B)+28)
if eY&c0!=0{d=y
goto b
}
eZ= *_i32(a,uint32(bN)+116)
e0=int32(*_u8(a,uint32(eZ)+40))
if e0&8==0{goto ay
}
e2= *_i32(a,uint32(B)+40)
if e2==0{d=y
goto b
}
az:ck=c+y*20
*_i64(a,uint32(ck)+12)=0
*_i32(a,uint32(ck))=B
*_i32(a,uint32(ck)+4)=0
d=y+1
b:c3=cj+1
if bV!=c3{cj=c3
y=d
goto ax
}
if d<=0{dq=c
goto z
}
*_i32(a,uint32(c)+16)=0
if d!=1{goto aA
}
aB: *_i32(a,uint32(b)+12)=c
dg=20
dh=c+d*dg
di=0
*_i32(a,uint32(dh-8))=di
bx=dh-dg
*_i32(a,uint32(b)+8)=bx
if bx==di{goto aC
}
f=c
G=c
D=bx
aD:am= *_i32(a,uint32(f)+12)
dj= *_i32(a,uint32(f))
e3=int32(*_u8(a,uint32(dj)+16))
if e3&4==0{an=G
ao=D
goto i
}
e4=int32(*_u8(a,uint32(dj)+20))
if e4&8==0{an=G
ao=D
goto i
}
e5= *_i32(a,uint32(f)+4)
if e5!=0{an=G
ao=D
goto i
}
if f!=D{goto aE
}
dl=G
dm=D
aF: *_i32(a,uint32(f)+4)=1
an=dl
ao=dm
i:if f==bx{ap=an
aq=ao
goto A
}
if am!=0{f=am
G=an
D=ao
goto aD
}
ap=an
aq=ao
A:if aq==0{goto B
}
if ap==0{goto B
}
H=aq
g=ap
ar=ap
aG:as= *_i32(a,uint32(g)+12)
e6= *_i32(a,uint32(g))
e7=int32(*_u8(a,uint32(e6)+16))
if e7&4==0{by=H
bz=ar
goto C
}
e8= *_i32(a,uint32(g)+4)
if e8!=0{by=H
bz=ar
goto C
}
if H!=g{goto aH
}
do=H
dp=ar
aI: *_i32(a,uint32(g)+4)=1
by=do
bz=dp
C:if g==aq{at=by
au=bz
goto D
}
if as!=0{H=by
g=as
ar=bz
goto aG
}
at=by
au=bz
D:if au==0{goto E
}
if at==0{goto E
}
I=au
h=at
av=at
aJ:aw= *_i32(a,uint32(h)+16)
e9= *_i32(a,uint32(h))
fa=int32(*_u8(a,uint32(e9)+16))
if fa&4==0{bA=I
bB=av
goto F
}
fb= *_i32(a,uint32(h)+4)
if fb==0{bA=I
bB=av
goto F
}
if I!=h{goto aK
}
ds=I
dt=av
aL: *_i32(a,uint32(h)+4)=0
bA=ds
bB=dt
F:if h==au{J=bA
K=bB
goto G
}
if aw!=0{I=bA
h=aw
av=bB
goto aJ
}
J=bA
K=bB
G: *_i32(a,uint32(b)+8)=K
*_i32(a,uint32(b)+12)=J
if K==0{goto H
}
if J==0{goto H
}
i=J
ax=J
L=K
aM:ay= *_i32(a,uint32(i)+12)
fc= *_i32(a,uint32(i))
fd=int32(*_u8(a,uint32(fc)+25))
if fd&48==0{bC=ax
bD=L
goto I
}
fe= *_i32(a,uint32(i)+4)
if fe!=0{bC=ax
bD=L
goto I
}
if i!=L{goto aN
}
dv=ax
dw=L
aO: *_i32(a,uint32(i)+4)=1
bC=dv
bD=dw
I:if i==K{az=bC
aA=bD
goto J
}
if ay!=0{i=ay
ax=bC
L=bD
goto aM
}
az=bC
aA=bD
J:if aA==0{goto K
}
if az==0{goto K
}
aB=az
j=az
N=aA
aP:aC= *_i32(a,uint32(j)+12)
ff= *_i32(a,uint32(j))
fg=int32(*_u8(a,uint32(ff)+26))
if fg&8==0{bE=aB
bF=N
goto L
}
fh= *_i32(a,uint32(j)+4)
if fh!=0{bE=aB
bF=N
goto L
}
if j!=N{goto aQ
}
dy=aB
dz=N
aR: *_i32(a,uint32(j)+4)=1
bE=dy
bF=dz
L:if j==aA{aD=bE
aE=bF
goto M
}
if aC!=0{aB=bE
j=aC
N=bF
goto aP
}
aD=bE
aE=bF
M:if aE==0{goto N
}
if aD==0{goto N
}
k=aD
aF=aD
O=aE
aS:aG= *_i32(a,uint32(k)+12)
fi= *_i32(a,uint32(k))
fj= *_i32(a,uint32(fi)+24)
if fj&245952==0{bG=aF
bH=O
goto O
}
fk= *_i32(a,uint32(k)+4)
if fk!=0{bG=aF
bH=O
goto O
}
if k!=O{goto aT
}
dB=aF
dC=O
aU: *_i32(a,uint32(k)+4)=1
bG=dB
bH=dC
O:if k==aE{P=bG
Q=bH
goto P
}
if aG!=0{k=aG
aF=bG
O=bH
goto aS
}
P=bG
Q=bH
P: *_i32(a,uint32(b)+8)=Q
*_i32(a,uint32(b)+12)=P
if Q==0{goto Q
}
if P==0{goto Q
}
bI=P
l=P
aH=Q
aV:aI= *_i32(a,uint32(l)+12)
fl= *_i32(a,uint32(l)+4)
if fl==0{goto aW
}
bW=bI
bX=aH
aX:if l==Q{aJ=bW
aK=bX
goto R
}
if aI!=0{bI=bW
l=aI
aH=bX
goto aV
}
aJ=bW
aK=bX
R:if aK==0{goto S
}
if aJ==0{goto S
}
n=aJ
aL=aJ
R=aK
aY:aM= *_i32(a,uint32(n)+12)
fm= *_i32(a,uint32(n))
fn=int32(*_u8(a,uint32(fm)+28))
if fn&1==0{aN=aL
aO=R
goto j
}
fo= *_i32(a,uint32(n)+4)
if fo==0{aN=aL
aO=R
goto j
}
if n==R{aN=aL
aO=R
goto j
}
cv= *_i32(a,uint32(n)+16)
if cv!=0{goto aZ
}
a0:if aM!=0{goto a1
}
a2:if n==aL{goto a3
}
dG=aL
a4: *_i32(a,uint32(R)+12)=n
*_i32(a,uint32(n)+16)=R
*_i32(a,uint32(n)+12)=0
aN=dG
aO=n
j:if n==aK{aP=aN
aQ=aO
goto T
}
if aM!=0{n=aM
aL=aN
R=aO
goto aY
}
aP=aN
aQ=aO
T:if aQ==0{goto U
}
if aP==0{goto U
}
aR=aP
o=aP
S=aQ
a5:aS= *_i32(a,uint32(o)+12)
fp= *_i32(a,uint32(o))
fq=int32(*_u8(a,uint32(fp)+20))
if fq&4==0{aT=aR
aU=S
goto k
}
fr= *_i32(a,uint32(o)+4)
if fr==0{aT=aR
aU=S
goto k
}
if o==S{aT=aR
aU=S
goto k
}
cw= *_i32(a,uint32(o)+16)
if cw!=0{goto a6
}
a7:if aS!=0{goto a8
}
a9:if aR==o{goto ba
}
dH=aR
bb: *_i32(a,uint32(S)+12)=o
*_i32(a,uint32(o)+16)=S
*_i32(a,uint32(o)+12)=0
aT=dH
aU=o
k:if o==aQ{T=aT
U=aU
goto V
}
if aS!=0{aR=aT
o=aS
S=aU
goto a5
}
T=aT
U=aU
V: *_i32(a,uint32(b)+8)=U
*_i32(a,uint32(b)+12)=T
if U==0{goto W
}
if T==0{goto W
}
p=T
aV=T
V=U
bc:aW= *_i32(a,uint32(p)+12)
fs= *_i32(a,uint32(p))
ft=int32(*_u8(a,uint32(fs)+16))
if ft&1==0{aX=aV
aY=V
goto l
}
fu= *_i32(a,uint32(p)+4)
if fu==0{aX=aV
aY=V
goto l
}
if p==V{aX=aV
aY=V
goto l
}
cx= *_i32(a,uint32(p)+16)
if cx!=0{goto bd
}
be:if aW!=0{goto bf
}
bg:if p==aV{goto bh
}
dI=aV
bi: *_i32(a,uint32(V)+12)=p
*_i32(a,uint32(p)+16)=V
*_i32(a,uint32(p)+12)=0
aX=dI
aY=p
l:if p==U{aZ=aX
a0=aY
goto X
}
if aW!=0{p=aW
aV=aX
V=aY
goto bc
}
aZ=aX
a0=aY
X:if a0==0{goto Y
}
if aZ==0{goto Y
}
a1=aZ
q=aZ
W=a0
bj:a2= *_i32(a,uint32(q)+12)
fv= *_i32(a,uint32(q))
fw=int32(*_u8(a,uint32(fv)+16))
if fw&8==0{a3=a1
a4=W
goto m
}
fx= *_i32(a,uint32(q)+4)
if fx==0{a3=a1
a4=W
goto m
}
if q==W{a3=a1
a4=W
goto m
}
cy= *_i32(a,uint32(q)+16)
if cy!=0{goto bk
}
bl:if a2!=0{goto bm
}
bn:if a1==q{goto bo
}
dJ=a1
bp: *_i32(a,uint32(W)+12)=q
*_i32(a,uint32(q)+16)=W
*_i32(a,uint32(q)+12)=0
a3=dJ
a4=q
m:if q==a0{X=a3
Y=a4
goto Z
}
if a2!=0{a1=a3
q=a2
W=a4
goto bj
}
X=a3
Y=a4
Z:if Y==0{bY=X
bZ=Y
z=c
goto n
}
if X==0{bY=X
bZ=Y
z=c
goto n
}
r=X
Z=Y
a5=X
bq:a6= *_i32(a,uint32(r)+12)
fy= *_i32(a,uint32(r))
fz=int32(*_u8(a,uint32(fy)+24))
if fz&4==0{bJ=Z
bK=a5
goto o
}
fA= *_i32(a,uint32(r)+4)
if fA==0{bJ=Z
bK=a5
goto o
}
if r==Z{bJ=Z
bK=a5
goto o
}
cz= *_i32(a,uint32(r)+16)
if cz!=0{goto br
}
bs:if a6!=0{goto bt
}
bu:if r==a5{goto bv
}
dK=a5
bw: *_i32(a,uint32(Z)+12)=r
*_i32(a,uint32(r)+16)=Z
*_i32(a,uint32(r)+12)=0
bJ=r
bK=dK
o:if r!=Y{goto bx
}
by:bY=bK
bZ=bJ
z=c
n: *_i32(a,uint32(b)+8)=bZ
*_i32(a,uint32(b)+12)=bY
fB=Fn16399(m,b+12,b+8)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
if fB==0{goto bz
}
b0= *_i32(a,uint32(b)+8)
b1= *_i32(a,uint32(b)+12)
if b1==0{goto aa
}
if b0==0{goto aa
}
s=b0
a7=b0
aa=b1
bA:a8= *_i32(a,uint32(s)+16)
fE= *_i32(a,uint32(s))
fF= *_i32(a,uint32(fE)+32)
if fF!=771{a9=a7
ba=aa
goto p
}
fG= *_i32(a,uint32(s)+4)
if fG==0{a9=a7
ba=aa
goto p
}
if s==aa{a9=a7
ba=aa
goto p
}
cA= *_i32(a,uint32(s)+12)
if cA!=0{goto bB
}
bC:if a8!=0{goto bD
}
bE:if s==a7{goto bF
}
dL=a7
bG: *_i32(a,uint32(aa)+16)=s
*_i32(a,uint32(s)+12)=aa
*_i32(a,uint32(s)+16)=0
a9=dL
ba=s
p:if s==b1{bb=a9
bc=ba
goto ab
}
if a8!=0{s=a8
a7=a9
aa=ba
goto bA
}
bb=a9
bc=ba
ab:if bc==0{goto ac
}
if bb==0{goto ac
}
bd=bb
t=bb
ab=bc
bH:be= *_i32(a,uint32(t)+16)
fH= *_i32(a,uint32(t))
fI=int32(*_u8(a,uint32(fH)+28))
if fI&64==0{bf=bd
bg=ab
goto q
}
fJ= *_i32(a,uint32(t)+4)
if fJ==0{bf=bd
bg=ab
goto q
}
if t==ab{bf=bd
bg=ab
goto q
}
cB= *_i32(a,uint32(t)+12)
if cB!=0{goto bI
}
bJ:if be!=0{goto bK
}
bL:if bd==t{goto bM
}
dM=bd
bN: *_i32(a,uint32(ab)+16)=t
*_i32(a,uint32(t)+12)=ab
*_i32(a,uint32(t)+16)=0
bf=dM
bg=t
q:if t==bc{ac=bf
ad=bg
goto ad
}
if be!=0{bd=bf
t=be
ab=bg
goto bH
}
ac=bf
ad=bg
ad: *_i32(a,uint32(b)+8)=ac
*_i32(a,uint32(b)+12)=ad
if ad==0{goto ae
}
if ac==0{goto ae
}
u=ac
bh=ac
ae=ad
bO:bi= *_i32(a,uint32(u)+16)
fK= *_i32(a,uint32(u))
fL=int32(*_u8(a,uint32(fK)+16))
if fL&6==0{bj=bh
bk=ae
goto r
}
fM= *_i32(a,uint32(u)+4)
if fM==0{bj=bh
bk=ae
goto r
}
if u==ae{bj=bh
bk=ae
goto r
}
cC= *_i32(a,uint32(u)+12)
if cC!=0{goto bP
}
bQ:if bi!=0{goto bR
}
bS:if u==bh{goto bT
}
dN=bh
bU: *_i32(a,uint32(ae)+16)=u
*_i32(a,uint32(u)+12)=ae
*_i32(a,uint32(u)+16)=0
bj=dN
bk=u
r:if u==ad{bl=bj
bm=bk
goto af
}
if bi!=0{u=bi
bh=bj
ae=bk
goto bO
}
bl=bj
bm=bk
af:if bm==0{goto ag
}
if bl==0{goto ag
}
af=bl
v=bl
E=bm
bV:bn= *_i32(a,uint32(v)+16)
dO= *_i32(a,uint32(v))
fN=int32(*_u8(a,uint32(dO)+16))
if fN&6==0{ag=af
ah=E
goto f
}
fO=int32(*_u8(a,uint32(dO)+28))
if fO&64==0{ag=af
ah=E
goto f
}
fP= *_i32(a,uint32(v)+4)
if fP==0{ag=af
ah=E
goto f
}
if v==E{ag=af
ah=E
goto f
}
cD= *_i32(a,uint32(v)+12)
if cD!=0{goto bW
}
bX:if bn!=0{goto bY
}
bZ:if af==v{goto b0
}
dP=af
b1: *_i32(a,uint32(E)+16)=v
*_i32(a,uint32(v)+12)=E
*_i32(a,uint32(v)+16)=0
ag=dP
ah=v
f:if v==bm{bo=ag
bp=ah
goto ah
}
if bn!=0{af=ag
v=bn
E=ah
goto bV
}
bo=ag
bp=ah
ah:if bp==0{goto ai
}
if bo==0{goto ai
}
w=bo
bq=bp
bL=bo
b2:br= *_i32(a,uint32(w)+16)
fQ= *_i32(a,uint32(w)+4)
if fQ!=0{goto b3
}
b2=bq
b3=bL
b4:if w==bp{bM=b2
cF=b3
goto aj
}
if br!=0{w=br
bq=b2
bL=b3
goto b2
}
bM=b2
cF=b3
aj: *_i32(a,uint32(b)+8)=cF
*_i32(a,uint32(b)+12)=bM
F=Fn18720(m,bV+78,4,9129340,1538)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
if F==0{goto b5
}
if bM!=0{goto b6
}
dV=F
b7:b4= -1
ai=0
aj=dV
b8:dW= *_i32(a,uint32(ai)+uint32(_consts[12]))
dX= *_i32(a,uint32(ai)+uint32(_consts[13]))
dY= *_i32(a,uint32(ai)+uint32(_consts[14]))
if dY&(c2^b4)!=0{goto b9
}
dZ=dY
ca:if dZ!=0{bs=aj
goto g
}
d0= *_i32(a,uint32(ai)+uint32(_consts[15]))
if d0&(c1^b4)!=0{goto cb
}
d1=d0
cc:if d1!=0{bs=aj
goto g
}
if dX&(ci^b4)!=0{goto cd
}
d2=dX
ce:if d2!=0{bs=aj
goto g
}
if dW&(c0^b4)!=0{goto cf
}
d3=dW
cg:if d3!=0{bs=aj
goto g
}
*_i32(a,uint32(aj))=ai+24111312
bs=aj+4
g:d4=ai- -64
if d4!=4928{ai=d4
aj=bs
goto b8
}
d5=0
*_i32(a,uint32(bs))=d5
b5=d5
ch:d6=A+b5
fU=int32(*_i8(a,uint32(d6)))
fV=Fn18778(m,fU)
a=m.M
fW=int32(*_i8(a,uint32(b5)+uint32(_consts[16])))
fX=Fn18778(m,fW)
a=m.M
d7=fV-fX
if d7!=0{cJ=d7
goto ak
}
cI=0
fY=int32(*_u8(a,uint32(d6)))
if fY==cI{cJ=cI
goto ak
}
d8=b5+1
if uint32(d8)<7{b5=d8
goto ch
}
cJ=cI
ak:if cJ==0{goto ci
}
cK=A
cj:f2=int32(*_u8(a,uint32(cK)))
if f2==0{goto ck
}
f3=Fn16400(m,cK,b+12,b+8,F,l5)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
Fn18829(m,F,9129340,1564)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if f3==0{goto al
}
cl:C=Fn19435(m)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
if C!=0{goto cm
}
cn:if C!=0{goto co
}
Fn18829(m,z,9129340,1576)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
e:bv=0
goto c
au:eJ= *_i32(a,uint32(l5)+16)
cY=eJ&196608
if cY==0{A=l4
goto d
}
bU=cY
cZ=bO
goto av
ap:bw=65536
bT=bO
goto h
ar:bw=cO
bT=9391904
goto h
cp:A=9379383
goto d
aw:if bU==65536{goto cp
}
if bU==131072{A=9391904
goto d
}
if bU!=196608{A=l4
goto d
}
A=cZ
goto d
a:return 0
B:at=aq
au=ap
goto D
z:cp=0
*_i32(a,uint32(b)+12)=cp
*_i32(a,uint32(b)+8)=cp
bY=0
bZ=cp
z=dq
goto n
ay:e1= *_i32(a,uint32(B)+32)
if e1!=0{goto az
}
d=y
goto b
aA: *_i32(a,uint32(c)+12)=c+20
if uint32(d)<3{goto am
}
c4=d-2
cl=3
c5=c4&cl
if uint32(cl)<=uint32(d-cl){goto cq
}
db=1
cr:dc=20
al=db*dc+c+dc
dd=c5
cs: *_i32(a,uint32(al-8))=al
*_i32(a,uint32(al-4))=al-40
de=dd-1
if de!=0{al=al+20
dd=de
goto cs
}
am:df=c+d*20
*_i32(a,uint32(df-4))=df-40
goto aB
cq:e=c+100
cm=0
ct:c6=80
*_i32(a,uint32(e-44))=e-c6
c7=e-60
*_i32(a,uint32(e-68))=c7
*_i32(a,uint32(e+-64))=e-100
*_i32(a,uint32(e-24))=c7
c8=e-40
*_i32(a,uint32(e-48))=c8
c9=4
*_i32(a,uint32(e-c9))=c8
*_i32(a,uint32(e-28))=e-20
*_i32(a,uint32(e-8))=e
da=cm+c9
if c4&-4!=da{e=e+c6
cm=da
goto ct
}
if c5==0{goto am
}
db=cm+5
goto cr
aC:ap=c
aq=bx
goto A
aE:cn= *_i32(a,uint32(f)+16)
if cn!=0{goto cu
}
cv:if am!=0{goto cw
}
cx:if f==G{goto cy
}
dk=G
cz: *_i32(a,uint32(D)+12)=f
*_i32(a,uint32(f)+16)=D
*_i32(a,uint32(f)+12)=0
dl=dk
dm=f
goto aF
cu: *_i32(a,uint32(cn)+12)=am
goto cv
cw: *_i32(a,uint32(am)+16)=cn
goto cx
cy:dk=am
goto cz
aH:co= *_i32(a,uint32(g)+16)
if co!=0{goto cA
}
cB:if as!=0{goto cC
}
cD:if g==ar{goto cE
}
dn=ar
cF: *_i32(a,uint32(H)+12)=g
*_i32(a,uint32(g)+16)=H
*_i32(a,uint32(g)+12)=0
do=g
dp=dn
goto aI
cA: *_i32(a,uint32(co)+12)=as
goto cB
cC: *_i32(a,uint32(as)+16)=co
goto cD
cE:dn=as
goto cF
E:J=au
K=at
goto G
aK:cq= *_i32(a,uint32(h)+12)
if cq!=0{goto cG
}
cH:if aw!=0{goto cI
}
cJ:if h==av{goto cK
}
dr=av
cL: *_i32(a,uint32(I)+16)=h
*_i32(a,uint32(h)+12)=I
*_i32(a,uint32(h)+16)=0
ds=h
dt=dr
goto aL
cG: *_i32(a,uint32(cq)+16)=aw
goto cH
cI: *_i32(a,uint32(aw)+12)=cq
goto cJ
cK:dr=aw
goto cL
H:az=J
aA=K
goto J
aN:cr= *_i32(a,uint32(i)+16)
if cr!=0{goto cM
}
cN:if ay!=0{goto cO
}
cP: *_i32(a,uint32(L)+12)=i
*_i32(a,uint32(i)+16)=L
*_i32(a,uint32(i)+12)=0
if i==ax{goto cQ
}
du=ax
cR:dv=du
dw=i
goto aO
cM: *_i32(a,uint32(cr)+12)=ay
goto cN
cO: *_i32(a,uint32(ay)+16)=cr
goto cP
cQ:du=ay
goto cR
K:aD=az
aE=aA
goto M
aQ:cs= *_i32(a,uint32(j)+16)
if cs!=0{goto cS
}
cT:if aC!=0{goto cU
}
cV: *_i32(a,uint32(N)+12)=j
*_i32(a,uint32(j)+16)=N
*_i32(a,uint32(j)+12)=0
if aB==j{goto cW
}
dx=aB
cX:dy=dx
dz=j
goto aR
cS: *_i32(a,uint32(cs)+12)=aC
goto cT
cU: *_i32(a,uint32(aC)+16)=cs
goto cV
cW:dx=aC
goto cX
N:P=aD
Q=aE
goto P
aT:ct= *_i32(a,uint32(k)+16)
if ct!=0{goto cY
}
cZ:if aG!=0{goto c0
}
c1: *_i32(a,uint32(O)+12)=k
*_i32(a,uint32(k)+16)=O
*_i32(a,uint32(k)+12)=0
if k==aF{goto c2
}
dA=aF
c3:dB=dA
dC=k
goto aU
cY: *_i32(a,uint32(ct)+12)=aG
goto cZ
c0: *_i32(a,uint32(aG)+16)=ct
goto c1
c2:dA=aG
goto c3
Q:aJ=P
aK=Q
goto R
aW:if l!=aH{goto c4
}
dE=bI
dF=aH
c5: *_i32(a,uint32(l)+4)=1
bW=dE
bX=dF
goto aX
c4:cu= *_i32(a,uint32(l)+16)
if cu!=0{goto c6
}
c7:if aI!=0{goto c8
}
c9: *_i32(a,uint32(aH)+12)=l
*_i32(a,uint32(l)+16)=aH
*_i32(a,uint32(l)+12)=0
if bI==l{goto da
}
dD=bI
db:dE=dD
dF=l
goto c5
c6: *_i32(a,uint32(cu)+12)=aI
goto c7
c8: *_i32(a,uint32(aI)+16)=cu
goto c9
da:dD=aI
goto db
S:aP=aJ
aQ=aK
goto T
aZ: *_i32(a,uint32(cv)+12)=aM
goto a0
a1: *_i32(a,uint32(aM)+16)=cv
goto a2
a3:dG=aM
goto a4
U:T=aP
U=aQ
goto V
a6: *_i32(a,uint32(cw)+12)=aS
goto a7
a8: *_i32(a,uint32(aS)+16)=cw
goto a9
ba:dH=aS
goto bb
W:aZ=T
a0=U
goto X
bd: *_i32(a,uint32(cx)+12)=aW
goto be
bf: *_i32(a,uint32(aW)+16)=cx
goto bg
bh:dI=aW
goto bi
Y:X=aZ
Y=a0
goto Z
bk: *_i32(a,uint32(cy)+12)=a2
goto bl
bm: *_i32(a,uint32(a2)+16)=cy
goto bn
bo:dJ=a2
goto bp
br: *_i32(a,uint32(cz)+12)=a6
goto bs
bt: *_i32(a,uint32(a6)+16)=cz
goto bu
bv:dK=a6
goto bw
bx:if a6!=0{r=a6
Z=bJ
a5=bK
goto bq
}
goto by
bz:Fn18829(m,z,9129340,1495)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
goto e
aa:bb=b0
bc=b1
goto ab
bB: *_i32(a,uint32(cA)+16)=a8
goto bC
bD: *_i32(a,uint32(a8)+12)=cA
goto bE
bF:dL=a8
goto bG
ac:ac=bb
ad=bc
goto ad
bI: *_i32(a,uint32(cB)+16)=be
goto bJ
bK: *_i32(a,uint32(be)+12)=cB
goto bL
bM:dM=be
goto bN
ae:bl=ac
bm=ad
goto af
bP: *_i32(a,uint32(cC)+16)=bi
goto bQ
bR: *_i32(a,uint32(bi)+12)=cC
goto bS
bT:dN=bi
goto bU
ag:bo=bl
bp=bm
goto ah
bW: *_i32(a,uint32(cD)+16)=bn
goto bX
bY: *_i32(a,uint32(bn)+12)=cD
goto bZ
b0:dP=bn
goto b1
ai:bM=bp
cF=bo
goto aj
b3:if w!=bq{goto dc
}
dR=bq
dS=bL
dd: *_i32(a,uint32(w)+4)=0
b2=dR
b3=dS
goto b4
dc:cE= *_i32(a,uint32(w)+12)
if cE!=0{goto de
}
df:if br!=0{goto dg
}
dh:if w==bL{goto di
}
dQ=bL
dj: *_i32(a,uint32(bq)+16)=w
*_i32(a,uint32(w)+12)=bq
*_i32(a,uint32(w)+16)=0
dR=w
dS=dQ
goto dd
de: *_i32(a,uint32(cE)+16)=br
goto df
dg: *_i32(a,uint32(br)+12)=cE
goto dh
di:dQ=br
goto dj
b5:Fn18829(m,z,9129340,1540)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
goto e
b6:cG=bM
cH=F
dk:fT= *_i32(a,uint32(cG))
*_i32(a,uint32(cH))=fT
dT=cH+4
dU= *_i32(a,uint32(cG)+12)
if dU!=0{cG=dU
cH=dT
goto dk
}
dV=dT
goto b7
b9:dZ=0
goto ca
cb:d1=0
goto cc
cd:d2=0
goto ce
cf:d3=0
goto cg
ck:Fn18829(m,F,9129340,1564)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
goto cl
al:Fn18829(m,z,9129340,1567)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
goto e
dl:Fn18829(m,F,9129340,1564)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
goto al
ci:fZ=Fn16400(m,9259211,b+12,b+8,F,l5)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if fZ==0{goto dl
}
f1=int32(*_u8(a,uint32(A)+7))
if f1==58{goto dm
}
d9=A+7
dn:cK=d9
goto cj
dm:d9=A+8
goto dn
cm: *_i32(a,uint32(C)+24)=10581
goto cn
co:if l1==0{goto do
}
ga= *_i32(a,uint32(l1))
ea=ga
dp:if 0<ea{goto dq
}
dr:ej= *_i32(a,uint32(b)+12)
if ej!=0{goto ds
}
dt:Fn18829(m,z,9129340,1623)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
bu=Fn19434(m,C)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if bu!=0{goto du
}
em=0
dv:if em==0{goto s
}
gB= *_i32(a,uint32(l2))
Fn19439(m,gB)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
*_i32(a,uint32(l2))=C
bv=C
goto c
s:Fn19439(m,C)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
goto e
do:ea= -1
goto dp
dq:x=0
dw:b6=0
if l1==b6{bt=b6
goto t
}
if x<0{bt=b6
goto t
}
gb= *_i32(a,uint32(l1))
if gb<=x{bt=b6
goto t
}
gc= *_i32(a,uint32(l1)+4)
gd= *_i32(a,uint32(gc+x<<2))
bt=gd
t:ge= *_i32(a,uint32(bt)+24)
if ge&ci==0{goto dx
}
dy:if l1==0{goto u
}
if x<0{goto u
}
b7= *_i32(a,uint32(l1))
if b7<=x{goto u
}
gi= *_i32(a,uint32(l1)+4)
eb=gi+x<<2
if b7-1!=x{goto dz
}
ee=b7
ef=x
dA: *_i32(a,uint32(l1))=ef
gj= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=base.B2i32(gj!=0)|base.B2i32(ee<3)
u:eg=x-1
dB:eh=eg+1
if l1==0{goto dC
}
gn= *_i32(a,uint32(l1))
ei=gn
dD:if eh<ei{x=eh
goto dw
}
goto dr
dE:gk=Fn19448(m,C,bt)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
if gk!=0{eg=x
goto dB
}
Fn18829(m,z,9129340,1597)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
goto s
dx:gf= *_i32(a,uint32(l0)+1004)
gg=int32(*_u8(a,uint32(bt)+52))
gh= *_i32(a,uint32(gg<<3)+uint32(_consts[17]))
if gf&gh==0{goto dE
}
goto dy
dz:ec=(b7+(x^ -1))<<2
if ec!=0{goto dF
}
dG:ed= *_i32(a,uint32(l1))
ee=ed
ef=ed-1
goto dA
dF:base.MemoryCopy(m,eb,eb+4,ec)
goto dG
dC:ei= -1
goto dD
dH:Fn18829(m,z,9129340,1614)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
goto s
ds:b8=ej
dI:gp= *_i32(a,uint32(b8)+4)
if gp!=0{goto dJ
}
dK:ek= *_i32(a,uint32(b8)+12)
if ek!=0{b8=ek
goto dI
}
goto dt
dJ:gq= *_i32(a,uint32(b8))
gr=Fn19448(m,C,gq)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
if gr==0{goto dH
}
goto dK
du:gv= *_i32(a,uint32(l3))
Fn19439(m,gv)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
*_i32(a,uint32(l3))=bu
el=10583
gx= *_i32(a,uint32(bu)+16)
if gx==el{goto an
}
gy= *_i32(a,uint32(bu))
if gy<2{goto an
}
*_i32(a,uint32(bu)+8)=0
an: *_i32(a,uint32(bu)+16)=el
gz= *_i32(a,uint32(l3))
Fn19455(m,gz)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
em=1
goto dv
}
func Fn23375(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,eE,eF,eG,O,d,b,e,P,eH,n,aS,eI,eJ,r,eK int32
var eL,eM,eN,eO,eP,eQ,eR,aj,eS,eT,ce,cf,Q,eU,ak,al int32
var eV,eW,eX,aT,f,j,cg,eY,eZ,am,ch,ci,e0,e1,e2,e3 int32
var e4,e5,cj,ck,cl,e6,e7,e8,e9,R,aU,an,fa,cm,cn,co int32
var ao,aV,cp,fb,S,T,fc,fd,fe,ff,fg,fh,fi,fj,fk,D int32
var fl,cq,cr,U,aW,aX,ap,E,aq,cs,fm,aY,h,k,ct,fn int32
var fo,ar,cu,cv,fp,fq,fr,fs,ft,fu,cw,cx,cy,fv,fw,fx int32
var fy,V,aZ,as,fz,cz,cA,cB,fA,fB,fC,fD,fE,fF,fG,cC int32
var fH,fI,fJ,fK,W,cD,cE,fL,fM,fN,a0,cF,fO,a1,a2,cG int32
var fP,a3,a4,fQ,fR,at,B,fS,a5,cH,a6,fT,X,fU,fV,F int32
var a7,fW,a8,a9,cI,fX,cJ,cK,cL,ba,bb,fY,bc,cM,bd,be int32
var cN,fZ,bf,au,cO,bg,cP,f0,f1,bh,f2,f3,f4,f5,cQ,f6 int32
var f7,cR,cS,bi,G,bj,Y,cT,bk,cU,cV,av,aw,cW,cX,f8 int32
var cY,f9,ga,ax,ay,gb,gc,cZ,gd,az,bl,c0,c1,c2,ge,c3 int32
var aA,c4,gf,gg,c5,c6,c7,gh,gi,gj,gk,gl,c8,gm,g,l int32
var c9,gn,gp,aB,da,db,gq,gr,gs,gt,gu,gv,dc,dd,de,gw int32
var gx,gy,gz,Z,bm,aC,gA,df,dg,dh,gB,aa,gC,gD,H,bn int32
var gE,bo,bp,di,gF,dj,dk,dl,bq,br,gG,bs,dm,bt,bu,dn int32
var gH,bv,gI,gJ,gK,bw,do,bx,u,gL,gM,dp,by,dq,dr,gN int32
var gO,ds,gP,bz,bA,bB,bC,bD,gQ,bE,bF,gR,gS,gT,gU,gV int32
var gW,dt,du,bG,aD,dv,dw,dx,gX,gY,aE,dy,dz,gZ,g0,bH int32
var dA,dB,g1,g2,dC,bI,dD,dE,g3,g4,w,dF,ab,x,bJ,bK int32
var ac,aF,aG,g5,dG,dH,dI,g6,bL,dJ,bM,dK,s,bN,dL,aH int32
var g7,g8,I,dM,dN,dO,bO,dP,g9,dQ,ad,aI,ha,dR,hb,dS int32
var dT,bP,J,bQ,ae,dU,bR,dV,dW,aJ,aK,dX,dY,hc,dZ,hd int32
var he,hf,d0,d1,bS,K,bT,af,d2,bU,d3,d4,aL,aM,d5,d6 int32
var hg,d7,hh,hi,hj,hk,hl,d8,d9,C,y,ea,hm,ag,bV,eb int32
var hn,ec,ho,ed,ee,hp,o,z,v,bW,ef,hq,hr,hs,ht,hu int32
var hv,hw,hx,eg,hy,hz,hA,hB,hC,eh,hD,hE,ei,hF,ej,ek int32
var hG,hH,hI,hJ,hK,p,bX,hL,hM,hN,t,hO,hP,hQ,hR,hS int32
var hT,hU,hV,aN,hW,el,bY,hX,hY,em,en,bZ,hZ,L,eo,b0 int32
var h0,ah,h1,h2,N,b1,h3,b2,b3,ep,h4,eq,er,es,b4,b5 int32
var h5,b6,et,b7,b8,eu,h6,b9,aO,ev,ca,ew,h7,h8,h9,cb int32
var ex,cc,ia,cd,ey,i,ez,ib,ic,ai,id,ie,ig,ih,eA,ii int32
var q,c,eB int32
var ij,eC,aP,aQ,ik,eD,aR int64
_,_,_,_,_=fU,f3,gC,h1,ie
A=0
eE=m.G0
eF=m.G4
if eE-eF<65536{goto ad
}
eG=m.G0
O=eG-16
m.G0=O
d= *_i32(a,uint32(l0)+12)
b=l1
F:e=b+d
P=int32(*_u8(a,uint32(e)))
switch P{case 0:goto ae
default:case 9,10,13,32:goto af
case 11,12,47,194,225,226,227,239:goto ag
case 34:d8=P
goto G
case 39:goto ah
case 43:goto ai
case 44:goto aj
case 45,48,49,50,51,52,53,54,55,56,57:bw=P
goto H
case 46:goto ak
case 58:goto al
case 91:goto am
case 93:goto an
case 102:goto ao
case 110:goto ap
case 116:goto aq
case 123:goto ar
case 125:goto as
}
I:ax=A
at:ay=ax<<4
gb=int32(*_u8(a,uint32(ay)+uint32(_consts[18])))
if gb!=P{goto au
}
av:cZ=int32(*_i8(a,uint32(ay)+uint32(_consts[19])))
gd= *_i32(a,uint32(ay)+uint32(_consts[20]))
az=gd
bl=e
c0=cZ+1
aw:c1=int32(*_u8(a,uint32(bl)))
if c1!=0{goto ax
}
gf=int32(*_u8(a,uint32(az)))
gg=int32(*_u8(a,uint32(gf)+uint32(_consts[21])))
c5=0
c6=gg
ay:if c5!=c6&255{goto s
}
az:c7=b+cZ
gh=int32(*_u8(a,uint32(d+c7)))
gi=int32(*_u8(a,uint32(gh)+uint32(_consts[22])))
if gi&6!=0{goto s
}
if uint32(ax)<=1{goto aA
}
Fn23399(m,l0,0)
a=m.M
gk=m.ExcPending
if gk!=0{goto b
}
aB:gl=1
*_u8(a,uint32(l0)+37)=uint8(gl)
c=c7
a:m.G0=O+16
return c
ad:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l0)+28)=q
c= -1
goto a
m:id= *_i32(a,uint32(l0)+4)
ie=Fn23398(m,l0,bX,id-bY)
a=m.M
ig=m.ExcPending
if ig!=0{goto b
}
ih=int32(*_u16(a,uint32(l0)+32))
eA=1
ii=ih-eA
*_u16(a,uint32(l0)+32)=uint16(ii)
c=ai+eA
goto a
aC:ez= *_i32(a,uint32(l0)+28)
ib= *_i32(a,uint32(l0)+4)
if ib==bY{ai=ez
goto m
}
ic=1
*_u8(a,uint32(l0)+37)=uint8(ic)
ai=ez
goto m
aD: *_i32(a,uint32(l0)+28)=ey
c= -1
goto a
f: *_i32(a,uint32(l0)+28)=i
c= -1
goto a
am:ik=int64(*_u32(a,uint32(l0)+8))
hK= *_i32(a,uint32(l0)+20)
p=hK-b
eD=base.I64_extend_i32_u(p)
bX= *_i32(a,uint32(l0)+4)
if uint64(ik)<uint64(eD+base.I64_extend_i32_u(bX)+9){goto aE
}
hN= *_i32(a,uint32(l0))
t=hN+bX
if uint32(p)<=11{goto aF
}
if uint32(p)<=255{goto aG
}
if uint32(p)<=65535{goto aH
}
*_u8(a,uint32(t)+4)=uint8(p)
hS=235
*_u8(a,uint32(t))=uint8(hS)
hT=int32(uint32(p)>>8)
*_u8(a,uint32(t)+3)=uint8(hT)
hU=int32(uint32(p)>>16)
*_u8(a,uint32(t)+2)=uint8(hU)
hV=int32(uint32(p)>>24)
*_u8(a,uint32(t)+1)=uint8(hV)
aN=5
t:hW= *_i32(a,uint32(l0)+4)
el=aN+hW
*_i32(a,uint32(l0)+4)=el
bY=el
aI:hX=int32(*_u8(a,uint32(l0)+35))
if hX!=0{c= -1
goto a
}
hY=int32(*_u16(a,uint32(l0)+32))
em=hY+1
*_u16(a,uint32(l0)+32)=uint16(em)
if 1000<uint32(em&65535){q=b
goto g
}
en=b+1
bZ=Fn23375(m,l0,en)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto b
}
if 0<bZ{goto aJ
}
cd=bZ
ey=en
aK:switch cd+3{case 0:goto aC
default:goto aD
case 2:c=cd
goto a
}
G:d9=b+1
C=d9
y=7
p:ea=int32(*_u8(a,uint32(C+d)))
hm=int32(*_u8(a,uint32(ea)+uint32(_consts[23])))
if hm==0{o=C
z=ea
goto u
}
ag=C+1
aL:bV=ag+d
eb=int32(*_u8(a,uint32(bV)))
hn=int32(*_u8(a,uint32(eb)+uint32(_consts[23])))
if hn==0{o=ag
z=eb
goto u
}
ec=int32(*_u8(a,uint32(bV+1)))
ho=int32(*_u8(a,uint32(ec)+uint32(_consts[23])))
if ho==0{goto aM
}
ed=ag+3
ee=int32(*_u8(a,uint32(bV+2)))
hp=int32(*_u8(a,uint32(ee)+uint32(_consts[23])))
if hp!=0{ag=ed
goto aL
}
o=ed-1
z=ee
u:if z!=d8&255{goto aN
}
Fn23391(m,l0,y&255,base.I64_extend_i32_u(o+(b^-1)),d+d9)
a=m.M
hG=m.ExcPending
if hG!=0{goto b
}
c=o+1
goto a
ah:hk=1
*_u8(a,uint32(l0)+37)=uint8(hk)
hl=int32(*_u8(a,uint32(e)))
d8=hl
goto G
aq:d0=8879606
d1=int32(*_u8(a,uint32(e)))
if d1==0{goto aO
}
bS=e+1
K=d0
bT=3
af=d1
aP:d2=int32(*_u8(a,uint32(K)))
if af!=d2{aL=K
aM=af
goto v
}
if d2==0{aL=K
aM=af
goto v
}
if bT==0{aL=K
aM=af
goto v
}
bU=1
d3=K+bU
d4=int32(*_u8(a,uint32(bS)))
if d4!=0{bS=bS+bU
K=d3
bT=bT-bU
af=d4
goto aP
}
aL=d3
aM=0
v:d5=aL
d6=aM
aQ:hg=int32(*_u8(a,uint32(d5)))
if d6-hg!=0{q=b
goto g
}
d7=b+4
hh=int32(*_u8(a,uint32(d+d7)))
hi=int32(*_u8(a,uint32(hh)+uint32(_consts[22])))
if hi&6!=0{q=b
goto g
}
Fn23399(m,l0,1)
a=m.M
hj=m.ExcPending
if hj!=0{goto b
}
c=d7
goto a
ao:dS=8905609
dT=int32(*_u8(a,uint32(e)))
if dT==0{goto aR
}
bP=e+1
J=dS
bQ=4
ae=dT
aS:dU=int32(*_u8(a,uint32(J)))
if ae!=dU{aJ=J
aK=ae
goto w
}
if dU==0{aJ=J
aK=ae
goto w
}
if bQ==0{aJ=J
aK=ae
goto w
}
bR=1
dV=J+bR
dW=int32(*_u8(a,uint32(bP)))
if dW!=0{bP=bP+bR
J=dV
bQ=bQ-bR
ae=dW
goto aS
}
aJ=dV
aK=0
w:dX=aJ
dY=aK
aT:hc=int32(*_u8(a,uint32(dX)))
if dY-hc!=0{q=b
goto g
}
dZ=b+5
hd=int32(*_u8(a,uint32(d+dZ)))
he=int32(*_u8(a,uint32(hd)+uint32(_consts[22])))
if he&6!=0{q=b
goto g
}
Fn23399(m,l0,2)
a=m.M
hf=m.ExcPending
if hf!=0{goto b
}
c=dZ
goto a
J: *_i32(a,uint32(l0)+28)=do
c= -1
goto a
q:ha=int32(*_u8(a,uint32(e)))
dR=b+base.B2i32(ha==43)
Fn23391(m,l0,(aI+3)&255,base.I64_extend_i32_u(ad-dR),dR+d)
a=m.M
hb=m.ExcPending
if hb!=0{goto b
}
c=ad
goto a
l:dF=b
ab=w
aU:x=dF-2
aV:bJ=x+1
bK=int32(*_u8(a,uint32(x+d+3)))
if 245<uint32((bK-58)&255){x=bJ
goto aV
}
if bK&255!=46{goto aW
}
if ab&2==0{dF=x+3
ab=w|2
goto aU
}
i=x+3
goto f
aX:if u!=48{w=A
goto l
}
dB=int32(*_u8(a,uint32(e+2)))
if 246<=uint32((dB-58)&255){goto J
}
if dB|32!=120{w=A
goto l
}
g1=int32(*_u8(a,uint32(e+3)))
g2=int32(*_u8(a,uint32(g1)+uint32(_consts[22])))
if g2&8==0{w=A
goto l
}
dC=1
*_u8(a,uint32(l0)+37)=uint8(dC)
bI=b+3
aY:dD=1
dE=bI+dD
g3=int32(*_u8(a,uint32(bI+d+dD)))
g4=int32(*_u8(a,uint32(g3)+uint32(_consts[22])))
if g4&8!=0{bI=dE
goto aY
}
ad=dE
aI=dC
goto q
aZ:if base.B2i32(u!=105)&base.B2i32(u!=73)!=0{q=b
goto g
}
if u&223!=73{goto a0
}
bz=0
bA=int32(*_u8(a,uint32(bx)+1))
if bA==bz{goto a1
}
if bA&223!=78{goto a2
}
bB=int32(*_u8(a,uint32(bx)+2))
if bB==0{goto a3
}
if bB&223==70{goto a4
}
bC=bB+24560192
bD=8865301
K:gQ=int32(*_u8(a,uint32(bC)))
bE=gQ
bF=bD
L:gR=int32(*_u8(a,uint32(bF)))
gS=int32(*_u8(a,uint32(gR)+uint32(_consts[21])))
if bE!=gS{q=b
goto g
}
a4:gT=1
*_u8(a,uint32(l0)+37)=uint8(gT)
gU=int32(*_u8(a,uint32(e)))
if gU==45{goto a5
}
Fn23391(m,l0,5,5,9362842)
a=m.M
gW=m.ExcPending
if gW!=0{goto b
}
a6:dt=4
du=e+dt
if du==0{goto a7
}
bG=du
aD=8397141
dv=6
a8:dw=int32(*_u8(a,uint32(bG)))
if dw==0{goto a9
}
dx=int32(*_u8(a,uint32(dw)+uint32(_consts[21])))
gX=int32(*_u8(a,uint32(aD)))
gY=int32(*_u8(a,uint32(gX)+uint32(_consts[21])))
if dx!=gY{dz=dx
goto M
}
aE=1
dy=dv-aE
if uint32(aE)<uint32(dy){bG=bG+aE
aD=aD+aE
dv=dy
goto a8
}
bH=0
N:if bH!=0{goto ba
}
dA=9
bb:c=dA+b
goto a
O:gP=1
*_u8(a,uint32(l0)+37)=uint8(gP)
w=ds
goto l
H:if 48<base.I32_extend8_s(bw){w=A
goto l
}
do=b+1
bx=d+do
u=int32(*_u8(a,uint32(bx)))
if bw&255==48{goto bc
}
if 245<uint32((u-58)&255){goto aX
}
if u!=46{goto aZ
}
ds=1
goto O
ai:gJ=1
*_u8(a,uint32(l0)+37)=uint8(gJ)
gK=int32(*_u8(a,uint32(e)))
bw=gK
goto H
ak:gI=int32(*_u8(a,uint32(e+1)))
if uint32((gI-58)&255)<=245{q=b
goto g
}
ds=3
goto O
as: *_i32(a,uint32(l0)+28)=b
c= -2
goto a
an: *_i32(a,uint32(l0)+28)=b
c= -3
goto a
aj: *_i32(a,uint32(l0)+28)=b
c= -4
goto a
al: *_i32(a,uint32(l0)+28)=b
c= -5
goto a
af:aa=e+1
gC=24566848
gD=m.G0
H=gD-32
aQ=0
*_i64(a,uint32(H)+24)=aQ
*_i64(a,uint32(H)+16)=aQ
*_i64(a,uint32(H)+8)=aQ
*_i64(a,uint32(H))=aQ
bn=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if bn==0{goto bd
}
gE=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if gE!=0{goto be
}
bu=0
bf:dn=bu+1
gH=int32(*_u8(a,uint32(aa+bu)))
if gH==bn{bu=dn
goto bf
}
bv=dn-1
P:b=bv+b+1
goto F
ag:g=0
i:l=e+g
c9=int32(*_u8(a,uint32(l)))
switch c9-9{case 0,1,2,3,4,23:goto bg
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto c
case 38:goto bh
default:}
switch c9-194{case 0:goto bi
default:case 31:goto bj
case 32:goto bk
case 33:goto bl
case 45:goto bm
}
c:if g==0{q=b
goto g
}
gB=1
*_u8(a,uint32(l0)+37)=uint8(gB)
b=b+g
goto F
bn:Fn23399(m,l0,0)
a=m.M
gm=m.ExcPending
if gm!=0{goto b
}
c=cY
goto a
ap:cR=8793884
cS=int32(*_u8(a,uint32(e)))
if cS==0{goto bo
}
bi=e+1
G=cR
bj=3
Y=cS
bp:cT=int32(*_u8(a,uint32(G)))
if Y!=cT{av=G
aw=Y
goto x
}
if cT==0{av=G
aw=Y
goto x
}
if bj==0{av=G
aw=Y
goto x
}
bk=1
cU=G+bk
cV=int32(*_u8(a,uint32(bi)))
if cV!=0{bi=bi+bk
G=cU
bj=bj-bk
Y=cV
goto bp
}
av=cU
aw=0
x:cW=av
cX=aw
bq:f8=int32(*_u8(a,uint32(cW)))
if cX-f8!=0{goto I
}
cY=b+4
f9=int32(*_u8(a,uint32(d+cY)))
ga=int32(*_u8(a,uint32(f9)+uint32(_consts[22])))
if ga&6==0{goto bn
}
goto I
ae:c=0
goto a
ar:ij=int64(*_u32(a,uint32(l0)+8))
eH= *_i32(a,uint32(l0)+20)
n=eH-b
eC=base.I64_extend_i32_u(n)
aS= *_i32(a,uint32(l0)+4)
if uint64(ij)<uint64(eC+base.I64_extend_i32_u(aS)+9){goto br
}
eJ= *_i32(a,uint32(l0))
r=eJ+aS
if uint32(n)<=11{goto bs
}
if uint32(n)<=255{goto bt
}
if uint32(n)<=65535{goto bu
}
*_u8(a,uint32(r)+4)=uint8(n)
eO=236
*_u8(a,uint32(r))=uint8(eO)
eP=int32(uint32(n)>>8)
*_u8(a,uint32(r)+3)=uint8(eP)
eQ=int32(uint32(n)>>16)
*_u8(a,uint32(r)+2)=uint8(eQ)
eR=int32(uint32(n)>>24)
*_u8(a,uint32(r)+1)=uint8(eR)
aj=5
y:eS= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aj+eS
bv:eT=int32(*_u16(a,uint32(l0)+32))
ce=eT+1
*_u16(a,uint32(l0)+32)=uint16(ce)
if 1001<=uint32(ce&65535){q=b
goto g
}
cf= *_i32(a,uint32(l0)+4)
Q=b
z:eU= *_i32(a,uint32(l0)+4)
ak=Q+1
al=Fn23375(m,l0,ak)
a=m.M
eV=m.ExcPending
if eV!=0{goto b
}
if al<=0{goto bw
}
W=al
cD=ak
bx:cE= -1
fL=int32(*_u8(a,uint32(l0)+35))
if fL!=0{c=cE
goto a
}
fM= *_i32(a,uint32(l0))
fN=int32(*_u8(a,uint32(fM+eU)))
if 4294967291<uint32(fN&15-11){goto by
}
*_i32(a,uint32(l0)+28)=cD
c=cE
goto a
br:Fn23397(m,l0,12,eC,0)
a=m.M
eI=m.ExcPending
if eI==0{goto bv
}
b:return 0
bs:eK=n<<4|12
*_u8(a,uint32(r))=uint8(eK)
aj=1
goto y
bt: *_u8(a,uint32(r)+1)=uint8(n)
eL=204
*_u8(a,uint32(r))=uint8(eL)
aj=2
goto y
bu: *_u8(a,uint32(r)+2)=uint8(n)
eM=220
*_u8(a,uint32(r))=uint8(eM)
eN=int32(uint32(n)>>8)
*_u8(a,uint32(r)+1)=uint8(eN)
aj=3
goto y
bz:f7= *_i32(a,uint32(l0)+28)
Q=f7
goto z
A:f2= *_i32(a,uint32(l0)+4)
f3=Fn23398(m,l0,aS,f2-cf)
a=m.M
f4=m.ExcPending
if f4!=0{goto b
}
f5=int32(*_u16(a,uint32(l0)+32))
cQ=1
f6=f5-cQ
*_u16(a,uint32(l0)+32)=uint16(f6)
c=bh+cQ
goto a
B:f1= *_i32(a,uint32(l0)+28)
bh=f1
goto A
by:cF=int32(*_u8(a,uint32(W+d)))
if cF==58{goto bA
}
fO=int32(*_u8(a,uint32(cF)+uint32(_consts[26])))
if fO!=0{goto bB
}
a3=W
bC:a4=Fn23375(m,l0,a3)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto b
}
if a4!= -5{goto bD
}
fR= *_i32(a,uint32(l0)+28)
at=fR+1
Q:B=Fn23375(m,l0,at)
a=m.M
fS=m.ExcPending
if fS!=0{goto b
}
if B<=0{goto bE
}
cH=B+d
a6=int32(*_u8(a,uint32(cH)))
if a6==44{Q=B
goto z
}
if a6==125{bh=B
goto A
}
fT=int32(*_u8(a,uint32(a6)+uint32(_consts[26])))
if fT!=0{goto bF
}
bg=B
bG:cP=Fn23375(m,l0,bg)
a=m.M
f0=m.ExcPending
if f0!=0{goto b
}
if cP== -4{goto bz
}
if cP!= -2{q=bg
goto g
}
goto B
R:a0= -1
if al==a0{c=a0
goto a
}
*_i32(a,uint32(l0)+28)=ao
c=a0
goto a
bw:if al== -2{goto bH
}
aT=d+ak
f=0
j:j=aT+f
cg=int32(*_u8(a,uint32(j)))
switch cg-9{case 0,1,2,3,4,23:goto bI
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto d
case 38:goto bJ
default:}
switch cg-194{case 0:goto bK
default:case 31:goto bL
case 32:goto bM
case 33:goto bN
case 45:goto bO
}
d: *_i32(a,uint32(O)+12)=7
ao=f+ak
aV=d+ao
cp=int32(*_u8(a,uint32(aV)))
fb=int32(*_u8(a,uint32(cp)+uint32(_consts[22])))
if fb&66==0{goto bP
}
cq=7
bQ:cr=cq
U=ao
bR:aW=0-(Q+f)
aX=d
ap=1
bS:E=aX+U
aq=E+1
cs=int32(*_u8(a,uint32(aq)))
fm=int32(*_u8(a,uint32(cs)+uint32(_consts[22])))
if fm&70==0{goto bT
}
aY=1
h=0
k:k=aq+h
ct=int32(*_u8(a,uint32(k)))
switch ct-9{case 0,1,2,3,4,23:goto bU
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto e
case 38:goto bV
default:}
switch ct-194{case 0:goto bW
default:case 31:goto bX
case 32:goto bY
case 33:goto bZ
case 45:goto b0
}
e:if h==0{aW=aW+aY
aX=aX+aY
ap=ap+aY
goto bS
}
bT:if cs!=92{goto n
}
fA=int32(*_u8(a,uint32(E+2)))
if fA!=117{goto n
}
fB=int32(*_u8(a,uint32(E+3)))
fC=int32(*_u8(a,uint32(fB)+uint32(_consts[22])))
if fC&8==0{goto n
}
fD=int32(*_u8(a,uint32(E+4)))
fE=int32(*_u8(a,uint32(fD)+uint32(_consts[22])))
if fE&8==0{goto n
}
fF=int32(*_u8(a,uint32(E+5)))
fG=int32(*_u8(a,uint32(fF)+uint32(_consts[22])))
if fG&8==0{goto n
}
cC=8
fH=int32(*_u8(a,uint32(E+6)))
fI=int32(*_u8(a,uint32(fH)+uint32(_consts[22])))
if fI&cC!=0{cr=cC
U=ap+U
goto bR
}
n:Fn23391(m,l0,cr&255,base.I64_extend_i32_u(aW+U),aV)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto b
}
fK=1
*_u8(a,uint32(l0)+37)=uint8(fK)
W=ap+U
cD=ao
goto bx
bH:eW= *_i32(a,uint32(l0)+4)
if eW==cf{goto B
}
eX=1
*_u8(a,uint32(l0)+37)=uint8(eX)
goto B
b1:R=f+2
b2:aU=aT+R
an=int32(*_u8(a,uint32(aU)))
if an!=226{goto b3
}
fa=int32(*_u8(a,uint32(aU+1)))
if fa!=128{goto C
}
cm=int32(*_u8(a,uint32(aU+2)))
if cm&254==168{goto b4
}
C:R=R+1
goto b2
bK:e9=int32(*_u8(a,uint32(j+1)))
if e9!=160{goto d
}
f=f+2
goto j
bL:e7=int32(*_u8(a,uint32(j+1)))
if e7!=154{goto d
}
e8=int32(*_u8(a,uint32(j+2)))
if e8!=128{goto d
}
f=f+3
goto j
bM:e5=int32(*_u8(a,uint32(j+1)))
switch e5-128{case 0:goto b5
case 1:goto b6
default:goto d
}
bN:e3=int32(*_u8(a,uint32(j+1)))
if e3!=128{goto d
}
e4=int32(*_u8(a,uint32(j+2)))
if e4!=128{goto d
}
f=f+3
goto j
bO:e1=int32(*_u8(a,uint32(j+1)))
if e1!=187{goto d
}
e2=int32(*_u8(a,uint32(j+2)))
if e2!=191{goto d
}
f=f+3
goto j
bJ:eY=int32(*_u8(a,uint32(j+1)))
switch eY-42{case 0:goto b7
default:goto d
case 5:goto b1
}
bI:f=f+1
goto j
b7:eZ=int32(*_u8(a,uint32(j+2)))
if eZ==0{goto d
}
am=f+4
b8:ch=aT+am
ci=int32(*_u8(a,uint32(ch-1)))
if ci!=47{goto b9
}
e0=int32(*_u8(a,uint32(ch-2)))
if e0==42{f=am
goto j
}
ca:am=am+1
goto b8
b9:if ci==0{goto d
}
goto ca
b6:e6=int32(*_u8(a,uint32(j+2)))
if e6!=159{goto d
}
f=f+3
goto j
b5:cj=int32(*_u8(a,uint32(j+2)))
if 0<=base.I32_extend8_s(cj){goto d
}
ck=cj&255
if 139<=uint32(ck){goto cb
}
cc:f=f+3
goto j
cb:cl=ck-168
if 7<uint32(cl){goto d
}
if int32(1)<<(uint(cl)%32)&131==0{goto d
}
goto cc
S:f=cn+base.B2i32(co!=0)
goto j
b4:cn=R+2
co=cm
goto S
b3:if 13<uint32(an){goto C
}
if int32(1)<<(uint(an)%32)&9217==0{goto C
}
cn=R
co=an
goto S
bP:if cp!=92{goto R
}
S=0
T=aV+1
fc=int32(*_u8(a,uint32(T)))
if fc!=117{D=S
goto o
}
fd=int32(*_u8(a,uint32(T)+1))
fe=int32(*_u8(a,uint32(fd)+uint32(_consts[22])))
if fe&8==0{D=S
goto o
}
ff=int32(*_u8(a,uint32(T)+2))
fg=int32(*_u8(a,uint32(ff)+uint32(_consts[22])))
if fg&8==0{D=S
goto o
}
fh=int32(*_u8(a,uint32(T)+3))
fi=int32(*_u8(a,uint32(fh)+uint32(_consts[22])))
if fi&8==0{D=S
goto o
}
fj=int32(*_u8(a,uint32(T)+4))
fk=int32(*_u8(a,uint32(fj)+uint32(_consts[22])))
if fk&8==0{D=S
goto o
}
*_i32(a,uint32(O+12))=8
D=1
o:if D==0{goto R
}
fl= *_i32(a,uint32(O)+12)
cq=fl
goto bQ
cd:V=h+2
ce:aZ=aq+V
as=int32(*_u8(a,uint32(aZ)))
if as!=226{goto cf
}
fz=int32(*_u8(a,uint32(aZ+1)))
if fz!=128{goto D
}
cz=int32(*_u8(a,uint32(aZ+2)))
if cz&254==168{goto cg
}
D:V=V+1
goto ce
bW:fy=int32(*_u8(a,uint32(k+1)))
if fy!=160{goto e
}
h=h+2
goto k
bX:fw=int32(*_u8(a,uint32(k+1)))
if fw!=154{goto e
}
fx=int32(*_u8(a,uint32(k+2)))
if fx!=128{goto e
}
h=h+3
goto k
bY:fu=int32(*_u8(a,uint32(k+1)))
switch fu-128{case 0:goto ch
case 1:goto ci
default:goto e
}
bZ:fs=int32(*_u8(a,uint32(k+1)))
if fs!=128{goto e
}
ft=int32(*_u8(a,uint32(k+2)))
if ft!=128{goto e
}
h=h+3
goto k
b0:fq=int32(*_u8(a,uint32(k+1)))
if fq!=187{goto e
}
fr=int32(*_u8(a,uint32(k+2)))
if fr!=191{goto e
}
h=h+3
goto k
bV:fn=int32(*_u8(a,uint32(k+1)))
switch fn-42{case 0:goto cj
default:goto e
case 5:goto cd
}
bU:h=h+1
goto k
cj:fo=int32(*_u8(a,uint32(k+2)))
if fo==0{goto e
}
ar=h+4
ck:cu=aq+ar
cv=int32(*_u8(a,uint32(cu-1)))
if cv!=47{goto cl
}
fp=int32(*_u8(a,uint32(cu-2)))
if fp==42{h=ar
goto k
}
cm:ar=ar+1
goto ck
cl:if cv==0{goto e
}
goto cm
ci:fv=int32(*_u8(a,uint32(k+2)))
if fv!=159{goto e
}
h=h+3
goto k
ch:cw=int32(*_u8(a,uint32(k+2)))
if 0<=base.I32_extend8_s(cw){goto e
}
cx=cw&255
if 139<=uint32(cx){goto cn
}
co:h=h+3
goto k
cn:cy=cx-168
if 7<uint32(cy){goto e
}
if int32(1)<<(uint(cy)%32)&131==0{goto e
}
goto co
T:h=cA+base.B2i32(cB!=0)
goto k
cg:cA=V+2
cB=cz
goto T
cf:if 13<uint32(as){goto D
}
if int32(1)<<(uint(as)%32)&9217==0{goto D
}
cA=V
cB=as
goto T
bA:at=W+1
goto Q
bB:a1=W+1
cp:a2=a1+1
cG=int32(*_u8(a,uint32(a1+d)))
fP=int32(*_u8(a,uint32(cG)+uint32(_consts[26])))
if fP!=0{a1=a2
goto cp
}
if cG==58{at=a2
goto Q
}
a3=a2-1
goto bC
bD:if a4== -1{c=a4
goto a
}
*_i32(a,uint32(l0)+28)=a3
c= -1
goto a
bE:a5= -1
if B==a5{c=a5
goto a
}
*_i32(a,uint32(l0)+28)=at
c=a5
goto a
bF:X=cH+1
fU=24566848
fV=m.G0
F=fV-32
aP=0
*_i64(a,uint32(F)+24)=aP
*_i64(a,uint32(F)+16)=aP
*_i64(a,uint32(F)+8)=aP
*_i64(a,uint32(F))=aP
a7=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if a7==0{goto cq
}
fW=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if fW!=0{goto cr
}
be=0
cs:cN=be+1
fZ=int32(*_u8(a,uint32(X+be)))
if fZ==a7{be=cN
goto cs
}
bf=cN-1
U:au=bf+B+1
cO=int32(*_u8(a,uint32(d+au)))
if cO==44{Q=au
goto z
}
if cO==125{bh=au
goto A
}
bg=au
goto bG
cq:bf=0
goto U
cr:a8=24566849
a9=a7
ct:cI=F+int32(uint32(a9)>>3)&28
fX= *_i32(a,uint32(cI))
cJ=1
*_i32(a,uint32(cI))=int32(int64(fX)|int64(cJ<<(uint(a9)%32)))
cK=int32(*_u8(a,uint32(a8)))
if cK!=0{a8=a8+cJ
a9=cK
goto ct
}
cL=int32(*_u8(a,uint32(X)))
if cL==0{bd=X
goto V
}
ba=X
bb=cL
cu:fY= *_i32(a,uint32(F+int32(uint32(bb)>>3)&28))
if int32(uint32(fY)>>(uint(bb)%32))&1==0{bd=ba
goto V
}
bc=ba+1
cM=int32(*_u8(a,uint32(bc)))
if cM!=0{ba=bc
bb=cM
goto cu
}
bd=bc
V:bf=bd-X
goto U
bo:cW=cR
cX=0
goto bq
cv:q=b
goto g
s:c8=ax+1
if c8!=5{ax=c8
goto at
}
goto cv
au:gc=int32(*_u8(a,uint32(ay)+uint32(_consts[27])))
if P!=gc{goto s
}
goto av
ax:c2=int32(*_u8(a,uint32(c1)+uint32(_consts[21])))
ge=int32(*_u8(a,uint32(az)))
c3=int32(*_u8(a,uint32(ge)+uint32(_consts[21])))
if c2!=c3{c5=c2
c6=c3
goto ay
}
aA=1
c4=c0-aA
if uint32(aA)<uint32(c4){az=az+aA
bl=bl+aA
c0=c4
goto aw
}
goto az
aA:Fn23391(m,l0,5,5,9362842)
a=m.M
gj=m.ExcPending
if gj!=0{goto b
}
goto aB
cw:Z=g+2
cx:bm=e+Z
aC=int32(*_u8(a,uint32(bm)))
if aC!=226{goto cy
}
gA=int32(*_u8(a,uint32(bm+1)))
if gA!=128{goto E
}
df=int32(*_u8(a,uint32(bm+2)))
if df&254==168{goto cz
}
E:Z=Z+1
goto cx
bi:gz=int32(*_u8(a,uint32(l+1)))
if gz!=160{goto c
}
g=g+2
goto i
bj:gx=int32(*_u8(a,uint32(l+1)))
if gx!=154{goto c
}
gy=int32(*_u8(a,uint32(l+2)))
if gy!=128{goto c
}
g=g+3
goto i
bk:gv=int32(*_u8(a,uint32(l+1)))
switch gv-128{case 0:goto cA
case 1:goto cB
default:goto c
}
bl:gt=int32(*_u8(a,uint32(l+1)))
if gt!=128{goto c
}
gu=int32(*_u8(a,uint32(l+2)))
if gu!=128{goto c
}
g=g+3
goto i
bm:gr=int32(*_u8(a,uint32(l+1)))
if gr!=187{goto c
}
gs=int32(*_u8(a,uint32(l+2)))
if gs!=191{goto c
}
g=g+3
goto i
bh:gn=int32(*_u8(a,uint32(l+1)))
switch gn-42{case 0:goto cC
default:goto c
case 5:goto cw
}
bg:g=g+1
goto i
cC:gp=int32(*_u8(a,uint32(l+2)))
if gp==0{goto c
}
aB=g+4
cD:da=e+aB
db=int32(*_u8(a,uint32(da-1)))
if db!=47{goto cE
}
gq=int32(*_u8(a,uint32(da-2)))
if gq==42{g=aB
goto i
}
cF:aB=aB+1
goto cD
cE:if db==0{goto c
}
goto cF
cB:gw=int32(*_u8(a,uint32(l+2)))
if gw!=159{goto c
}
g=g+3
goto i
cA:dc=int32(*_u8(a,uint32(l+2)))
if 0<=base.I32_extend8_s(dc){goto c
}
dd=dc&255
if 139<=uint32(dd){goto cG
}
cH:g=g+3
goto i
cG:de=dd-168
if 7<uint32(de){goto c
}
if int32(1)<<(uint(de)%32)&131==0{goto c
}
goto cH
W:g=dg+base.B2i32(dh!=0)
goto i
cz:dg=Z+2
dh=df
goto W
cy:if 13<uint32(aC){goto E
}
if int32(1)<<(uint(aC)%32)&9217==0{goto E
}
dg=Z
dh=aC
goto W
bd:bv=0
goto P
be:bo=24566849
bp=bn
cI:di=H+int32(uint32(bp)>>3)&28
gF= *_i32(a,uint32(di))
dj=1
*_i32(a,uint32(di))=int32(int64(gF)|int64(dj<<(uint(bp)%32)))
dk=int32(*_u8(a,uint32(bo)))
if dk!=0{bo=bo+dj
bp=dk
goto cI
}
dl=int32(*_u8(a,uint32(aa)))
if dl==0{bt=aa
goto X
}
bq=aa
br=dl
cJ:gG= *_i32(a,uint32(H+int32(uint32(br)>>3)&28))
if int32(uint32(gG)>>(uint(br)%32))&1==0{bt=bq
goto X
}
bs=bq+1
dm=int32(*_u8(a,uint32(bs)))
if dm!=0{bq=bs
br=dm
goto cJ
}
bt=bs
X:bv=bt-aa
goto P
bc:if u|32==120{goto cK
}
if uint32((u-58)&255)<246{w=A
goto l
}
goto J
cK:gL=int32(*_u8(a,uint32(e+2)))
gM=int32(*_u8(a,uint32(gL)+uint32(_consts[22])))
if gM&8==0{w=A
goto l
}
dp=1
*_u8(a,uint32(l0)+37)=uint8(dp)
by=b+2
cL:dq=1
dr=by+dq
gN=int32(*_u8(a,uint32(by+d+dq)))
gO=int32(*_u8(a,uint32(gN)+uint32(_consts[22])))
if gO&8!=0{by=dr
goto cL
}
ad=dr
aI=dp
goto q
a0:bC=u+24560192
bD=8865299
goto K
a1:bE=bz
bF=8865300
goto L
a2:bC=bA+24560192
bD=8865300
goto K
a3:bE=bz
bF=8865301
goto L
a5:Fn23391(m,l0,5,6,9362841)
a=m.M
gV=m.ExcPending
if gV!=0{goto b
}
goto a6
a7:bH= -1
goto N
M:gZ=int32(*_u8(a,uint32(aD)))
g0=int32(*_u8(a,uint32(gZ)+uint32(_consts[21])))
bH=dz-g0
goto N
a9:dz=0
goto M
ba:dA=dt
goto bb
aW:ac=x+3
aF=bJ+d
aG=int32(*_i8(a,uint32(aF+1)))
if bK&223!=69{goto cM
}
if aG<=47{goto cN
}
dH=ab
cO:dI=int32(*_u8(a,uint32(aF+3)))
switch dI-43{case 0,2:goto cP
default:bL=ac
dJ=dI
}
cQ:if uint32((dJ-58)&255)<246{i=bL
goto f
}
bM=bL
cR:dK=1
s=bM+dK
bN=int32(*_u8(a,uint32(bM+d+dK)))
if 245<uint32((bN-58)&255){bM=s
goto cR
}
if bN&255==46{i=s
goto f
}
dL=s+d
aH=int32(*_i8(a,uint32(dL-1)))
if bN&223!=69{goto cS
}
if 47<aH{i=s
goto f
}
if aH!=46{i=s
goto f
}
if uint32(s-2)<uint32(b){i=s
goto f
}
g7=int32(*_u8(a,uint32(dL-2)))
if uint32((g7-58)&255)<246{i=s
goto f
}
g8=1
*_u8(a,uint32(l0)+37)=uint8(g8)
i=s
goto f
Y:if dM==0{ad=I
aI=bO
goto q
}
if dO!=46{i=I
goto f
}
dP=dN-1
if uint32(dP)<uint32(b){i=I
goto f
}
g9=int32(*_u8(a,uint32(dP+d)))
if uint32((g9-58)&255)<246{i=I
goto f
}
dQ=1
*_u8(a,uint32(l0)+37)=uint8(dQ)
ad=I
aI=bO|dQ
goto q
cM:I=ac
dM=base.B2i32(aG<48)
dN=x+2
dO=aG
bO=ab
goto Y
cN:if aG!=46{i=ac
goto f
}
if uint32(bJ)<uint32(b){i=ac
goto f
}
g5=int32(*_u8(a,uint32(aF)))
if uint32((g5-58)&255)<246{i=ac
goto f
}
dG=1
*_u8(a,uint32(l0)+37)=uint8(dG)
dH=ab|dG
goto cO
cP:eB=4
g6=int32(*_u8(a,uint32(aF+eB)))
bL=x+eB
dJ=g6
goto cQ
cS:I=s
dM=base.B2i32(aH<48)
dN=s-1
dO=aH
bO=dH|2
goto Y
aR:dX=dS
dY=0
goto aT
aO:d5=d0
d6=0
goto aQ
cT: *_i32(a,uint32(l0)+28)=bW
c= -1
goto a
aM:o=ag+1
z=ec
goto u
h:goto cT
r:hJ=1
*_u8(a,uint32(l0)+37)=uint8(hJ)
C=o+2
y=9
goto p
cU:hH=int32(*_u8(a,uint32(v+2)))
if hH!=128{goto h
}
hI=int32(*_u8(a,uint32(v+3)))
if hI&254!=168{goto h
}
goto r
aN:if z==92{goto cV
}
if base.I32_extend8_s(z)<=31{goto cW
}
if z==34{goto cX
}
ej=y
cY:ek=ej
cZ:C=o+1
y=ek
goto p
cV:v=o+d
bW=o+1
ef=int32(*_u8(a,uint32(d+bW)))
switch ef-10{case 0,29,108:goto r
case 1,2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,25,26,27,28,30,31,32,33,34,35,36,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,83,84,85,86,87,89,90,91,93,94,95,96,97,98,99,101,102,103,105,109:goto h
case 3:goto c0
case 24,37,82,88,92,100,104,106:goto Z
case 38:goto c1
case 107:goto c2
case 110:goto c3
default:}
if ef==226{goto cU
}
goto h
c0:eh=o+2
hD=int32(*_u8(a,uint32(d+eh)))
hE=1
*_u8(a,uint32(l0)+37)=uint8(hE)
if hD==10{goto c4
}
ei=bW
c5:C=ei+1
y=9
goto p
c3:hz=int32(*_u8(a,uint32(v+2)))
hA=int32(*_u8(a,uint32(hz)+uint32(_consts[22])))
if hA&8==0{goto h
}
hB=int32(*_u8(a,uint32(v+3)))
hC=int32(*_u8(a,uint32(hB)+uint32(_consts[22])))
if hC&8==0{goto h
}
goto r
c1:hy=int32(*_u8(a,uint32(v+2)))
if uint32((hy-58)&255)<246{goto r
}
goto h
Z:if y&255==7{goto c6
}
eg=y
c7:C=o+2
y=eg
goto p
c2:hq=int32(*_u8(a,uint32(v+2)))
hr=int32(*_u8(a,uint32(hq)+uint32(_consts[22])))
if hr&8==0{goto h
}
hs=int32(*_u8(a,uint32(v+3)))
ht=int32(*_u8(a,uint32(hs)+uint32(_consts[22])))
if ht&8==0{goto h
}
hu=int32(*_u8(a,uint32(v+4)))
hv=int32(*_u8(a,uint32(hu)+uint32(_consts[22])))
if hv&8==0{goto h
}
hw=int32(*_u8(a,uint32(v+5)))
hx=int32(*_u8(a,uint32(hw)+uint32(_consts[22])))
if hx&8==0{goto h
}
goto Z
c6:eg=8
goto c7
c4:ei=eh
goto c5
cW:if z!=0{hF=1
*_u8(a,uint32(l0)+37)=uint8(hF)
ek=9
goto cZ
}
*_i32(a,uint32(l0)+28)=o
c= -1
goto a
cX:ej=9
goto cY
aE:Fn23397(m,l0,11,eD,0)
a=m.M
hL=m.ExcPending
if hL!=0{goto b
}
hM= *_i32(a,uint32(l0)+4)
bY=hM
goto aI
aF:hO=p<<4|11
*_u8(a,uint32(t))=uint8(hO)
aN=1
goto t
aG: *_u8(a,uint32(t)+1)=uint8(p)
hP=203
*_u8(a,uint32(t))=uint8(hP)
aN=2
goto t
aH: *_u8(a,uint32(t)+2)=uint8(p)
hQ=219
*_u8(a,uint32(t))=uint8(hQ)
hR=int32(uint32(p)>>8)
*_u8(a,uint32(t)+1)=uint8(hR)
aN=3
goto t
aJ:L=bZ
c8:eo=L+d
b0=int32(*_u8(a,uint32(eo)))
if b0==44{cb=L
goto aa
}
if b0==93{ai=L
goto m
}
h0=int32(*_u8(a,uint32(b0)+uint32(_consts[26])))
if h0!=0{goto c9
}
ca=L
da:ew=Fn23375(m,l0,ca)
a=m.M
h7=m.ExcPending
if h7!=0{goto b
}
if ew!= -4{goto db
}
h9= *_i32(a,uint32(l0)+28)
cb=h9
aa:ex=cb+1
cc=Fn23375(m,l0,ex)
a=m.M
ia=m.ExcPending
if ia!=0{goto b
}
if 0<cc{L=cc
goto c8
}
cd=cc
ey=ex
goto aK
c9:ah=eo+1
h1=24566848
h2=m.G0
N=h2-32
aR=0
*_i64(a,uint32(N)+24)=aR
*_i64(a,uint32(N)+16)=aR
*_i64(a,uint32(N)+8)=aR
*_i64(a,uint32(N))=aR
b1=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if b1==0{goto dc
}
h3=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if h3!=0{goto dd
}
b8=0
de:eu=b8+1
h6=int32(*_u8(a,uint32(ah+b8)))
if h6==b1{b8=eu
goto de
}
b9=eu-1
ab:aO=b9+L+1
ev=int32(*_u8(a,uint32(d+aO)))
if ev==44{cb=aO
goto aa
}
if ev==93{ai=aO
goto m
}
ca=aO
goto da
dc:b9=0
goto ab
dd:b2=24566849
b3=b1
df:ep=N+int32(uint32(b3)>>3)&28
h4= *_i32(a,uint32(ep))
eq=1
*_i32(a,uint32(ep))=int32(int64(h4)|int64(eq<<(uint(b3)%32)))
er=int32(*_u8(a,uint32(b2)))
if er!=0{b2=b2+eq
b3=er
goto df
}
es=int32(*_u8(a,uint32(ah)))
if es==0{b7=ah
goto ac
}
b4=ah
b5=es
dg:h5= *_i32(a,uint32(N+int32(uint32(b5)>>3)&28))
if int32(uint32(h5)>>(uint(b5)%32))&1==0{b7=b4
goto ac
}
b6=b4+1
et=int32(*_u8(a,uint32(b6)))
if et!=0{b4=b6
b5=et
goto dg
}
b7=b6
ac:b9=b7-ah
goto ab
db:if ew!= -3{i=ca
goto f
}
h8= *_i32(a,uint32(l0)+28)
ai=h8
goto m
}
func Fn23649(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var cv,cw,cx,g,aT,f,cy,cz,cA,h,cB,F,aU,cC,aV,aW int32
var cD,aX,cE,cF,c,ae,aY,cG,cH,cI,cJ,d,aZ,cK,b,a0 int32
var a1,a2,cL,cM,cN,af,cO,a3,a4,cP,a5,cQ,G,cR,cS,cT int32
var cU,a6,ag,ah,ai,a7,cV,cW,cX,a8,a9,e,cY,cZ,ba,bb int32
var H,c0,bc,c1,bd,c2,be,bf,c3,u,aj,c4,c5,c6,c7,v int32
var i,c8,I,bg,c9,q,da,bh,r,ak,db,bi,bj,dc,al,am int32
var bk,dd,de,an,df,dg,dh,di,w,bl,ao,dj,dk,bm,dl,dm int32
var bn,dn,bo,do,dp,bp,dq,bq,br,dr,ds,bs,dt,ap,du,dv int32
var dw,dx,x,bt,aq,dy,bu,dz,dA,dB,J,bv,bw,bx,K,dC int32
var dD,dE,dF,dG,ar,dH,as,dI,dJ,L,at,dK,by,bz,bA,dL int32
var bB,bC,dM,bD,bE,bF,au,N,O,av,bG,dN,bH,aw,dO,dP int32
var dQ,dR,y,bI,bJ,bK,bL,ax,dS,k,dT,ay,az,aA,P,n int32
var aB,dU,bM,bN,dV,bO,dW,dX,dY,dZ,bP,d0,d1,aC,d2,p int32
var aD,d3,bQ,bR,d4,aE,aF,bS,d5,d6,d7,bT,aG,d8,d9,ea int32
var eb,z,bU,bV,ec,Q,aH,ed,ee,ef,eg,A,R,eh,aI,ei int32
var ej,ek,S,el,em,en,eo,ep,eq,bW,bX,er,es,et,eu,ev int32
var bY,ew,ex,o,aJ,aK,aL,ey,ez,eA,eB,B,bZ,aM,eC,b0 int32
var eD,eE,eF,T,b1,b2,U,eG,eH,eI,eJ,eK,V,eL,eM,eN int32
var eO,C,b3,b4,eP,b5,aN,b6,W,X,b7,b8,eQ,b9,ca,eR int32
var s,aO,eS,cb,cc,eT,cd,eU,eV,eW,eX,ce,eY,eZ,t,e0 int32
var e1,e2,e3,Y,e4,cf,e5,Z,e6,e7,cg,ch,aP,e8,e9,fa int32
var fb,D,fc,fd,fe,aQ,ff,ci,cj,aR,fg,ck,fh,fi,fj,aa int32
var cl,cm,ab,fk,fl,fm,fn,fo,cn,ac,co,fp,fq,fr,fs,E int32
var cp,aS,ft,cq,fu,fv,fw,ad,cr,fx,fy,fz,fA,cs,fB,j int32
var fC,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO,fP,fQ,fR int32
var fS,l,fT,fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6 int32
var f7,f8,f9 int32
var ct,cu int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=c5,dg,dl,do,dv,dz,dI,dP,d9,ee,er,eu,ez,eD,e9,fd
_,_,_,_,_,_,_=fh,fq,fu,fN,fP,f4,f6
cv=m.G0
cw=m.G4
if cv-cw<65536{goto G
}
cx=m.G0
g=cx-16
m.G0=g
aT=0
*_i32(a,uint32(g)+12)=aT
*_i32(a,uint32(g)+4)=aT
f= *_i32(a,uint32(l1)+12)
cy=int32(*_u16(a,uint32(l0)+27))
cz=Fn23656(m,l0,l1)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if cz!=0{goto d
}
h=Fn23657(m,l0,l1)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
F= *_i32(a,uint32(l1)+12)
aU=int32(*_u8(a,uint32(F)))
if aU==176{goto H
}
aV=aU
I:aW=aV&255
if aW!=177{goto J
}
aX=F
K:cE= *_i32(a,uint32(aX)+20)
cF= *_i32(a,uint32(cE))
c=cF
L:ae=c<<2
ct=base.I64_extend_i32_u(ae)
aY= *_i32(a,uint32(l0))
if aY!=0{goto M
}
cI=Fn22859(m,ct)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
d=cI
N:if d==0{goto m
}
if ae==0{goto m
}
base.MemoryFill(m,d,int32(0),ae)
m:aZ= *_i32(a,uint32(l0))
cK=int32(*_u8(a,uint32(aZ)+87))
if cK==0{goto O
}
j=aZ
P:if d==0{goto g
}
if j==0{goto n
}
fC= *_i32(a,uint32(j)+356)
if uint32(fC)<=uint32(d){goto o
}
fD= *_i32(a,uint32(j)+348)
if uint32(fD)<=uint32(d){goto Q
}
fF= *_i32(a,uint32(j)+352)
if uint32(d)<uint32(fF){goto o
}
fG= *_i32(a,uint32(j)+336)
*_i32(a,uint32(d))=fG
*_i32(a,uint32(j)+336)=d
g:if h==0{goto d
}
l= *_i32(a,uint32(l0))
if l==0{goto p
}
fT= *_i32(a,uint32(l)+356)
if uint32(fT)<=uint32(h){goto q
}
fU= *_i32(a,uint32(l)+348)
if uint32(fU)<=uint32(h){goto R
}
fW= *_i32(a,uint32(l)+352)
if uint32(h)<uint32(fW){goto q
}
fX= *_i32(a,uint32(l)+336)
*_i32(a,uint32(h))=fX
*_i32(a,uint32(l)+336)=h
d:m.G0=g+16
return
G:base.Wasm_trap_unreachable()
for{}
a:return
H:cC=int32(*_u8(a,uint32(F)+2))
aV=cC
goto I
J:if aW!=139{c=1
goto L
}
cD= *_i32(a,uint32(F)+20)
aX=cD
goto K
M:cG=Fn22872(m,aY,ct)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
d=cG
goto N
O:b= *_i32(a,uint32(l0)+8)
a0=base.B2i32(l2!=l3)
if l2!=l3{goto S
}
a1=0
T:a2=Fn23658(m,l0,l1,3,a1,d,g+4)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM=int32(*_u16(a,uint32(l0)+27))
cN=cM&65407
*_u16(a,uint32(l0)+27)=uint16(cN)
af=int32(*_u8(a,uint32(f)))
if af==176{goto U
}
a3=af
V:a4=a3&255
if a4!=177{goto W
}
a5=f
X:cQ= *_i32(a,uint32(a5)+20)
G= *_i32(a,uint32(cQ))
if G!=1{goto Y
}
Z:cR=Fn23644(m,l0,f,g+8)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
e=cR
i:cY=int32(*_u16(a,uint32(l0)+27))
cZ=cY&65407|cy&128
*_u16(a,uint32(l0)+27)=uint16(cZ)
switch a2-1{case 0:k=e
goto j
default:case 4:goto aa
}
as=0
dI=Fn23478(m,b,98,e,c,as,h,c)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if c<=0{bz=as
goto r
}
L=as
at=d
ab:dK= *_i32(a,uint32(at))
if L!=dK{bz=L
goto r
}
by=L+1
if c!=by{L=by
at=at+4
goto ab
}
k=e
j:if l2!=l3{goto ac
}
az=l2
aA=0
ad:if 0<c{goto ae
}
af:if a2==1{goto ag
}
if a0==0{goto ah
}
bY= *_i32(a,uint32(g)+4)
ew=Fn23056(m,b,29,bY,0,k,c)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
o=bY
aJ=ew
s:if c!=1{goto k
}
aK= *_i32(a,uint32(g)+12)
if aK==0{goto k
}
aL= *_i32(a,uint32(b)+108)
ey= *_i32(a,uint32(b)+112)
if ey<=aL{goto ai
}
*_i32(a,uint32(b)+108)=aL+1
eB= *_i32(a,uint32(b)+104)
B=eB+aL*20
bZ=0
*_i32(a,uint32(B)+16)=bZ
*_i32(a,uint32(B)+12)=bZ
*_i32(a,uint32(B)+8)=l2
*_i32(a,uint32(B)+4)=aK
*_i32(a,uint32(B))=52
k:if l2!=l3{goto t
}
aM= *_i32(a,uint32(b)+108)
eC= *_i32(a,uint32(b)+112)
if eC<=aM{goto aj
}
*_i32(a,uint32(b)+108)=aM+1
eF= *_i32(a,uint32(b)+104)
T=eF+aM*20
b1=0
*_i32(a,uint32(T)+16)=b1
*_i32(a,uint32(T)+12)=b1
*_i32(a,uint32(T)+8)=l2
*_i64(a,uint32(T))=9
t:if aA==0{goto u
}
b2=aA^ -1
U= *_i32(a,uint32(b)+12)
eG= *_i32(a,uint32(U)+64)
eH= *_i32(a,uint32(U)+68)
if eG+eH<0{goto ak
}
eJ= *_i32(a,uint32(U)+72)
eK= *_i32(a,uint32(b)+108)
*_i32(a,uint32(eJ+b2<<2))=eK
u:V= *_i32(a,uint32(b)+108)
eL= *_i32(a,uint32(b)+112)
if eL<=V{goto al
}
*_i32(a,uint32(b)+108)=V+1
eO= *_i32(a,uint32(b)+104)
C=eO+V*20
b3=0
*_i32(a,uint32(C)+16)=b3
*_i32(a,uint32(C)+12)=b3
*_i32(a,uint32(C)+8)=l2
*_i32(a,uint32(C)+4)=o
*_i32(a,uint32(C))=36
b4=V
am:if 2<=c{goto an
}
if c<=0{cj=l2
goto ao
}
aN=l2
ap:b6=l0+136
W=d
X=8
b7=c
aq:b8=int32(*_u8(a,uint32(l0)+19))
if b8==0{goto ar
}
ca=b8-1
*_u8(a,uint32(l0)+19)=uint8(ca)
eR= *_i32(a,uint32(b6+ca&255<<2))
s=eR
as:aO=int32(*_u8(a,uint32(f)))
if aO==176{goto at
}
cb=aO
au:cc=cb&255
if cc!=177{goto av
}
cd=f
aw:eU= *_i32(a,uint32(cd)+20)
eV= *_i32(a,uint32(eU))
if eV<2{t=f
goto v
}
if aO!=139{goto ax
}
ay:eX= *_i32(a,uint32(f)+20)
ce=eX
az:eY= *_i32(a,uint32(ce)+20)
eZ= *_i32(a,uint32(eY+X))
t=eZ
v:e0=int32(*_u8(a,uint32(l1)+5))
if e0&16==0{goto aA
}
e1=int32(*_u8(a,uint32(t)+5))
if e1&2!=0{goto aB
}
e2= *_i32(a,uint32(l1)+20)
e3= *_i32(a,uint32(e2)+20)
Y= *_i32(a,uint32(e3+X))
if Y!=0{goto aC
}
aD:cf=Fn23081(m,l0,t)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if cf!=0{cg=cf
goto aE
}
Z=Y
l:e6=Fn23081(m,l0,Z)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
cg=e6
aE:ch= *_i32(a,uint32(W))
aP= *_i32(a,uint32(b)+108)
e8= *_i32(a,uint32(b)+112)
if e8<=aP{goto aF
}
*_i32(a,uint32(b)+108)=aP+1
fb= *_i32(a,uint32(b)+104)
D=fb+aP*20
*_i32(a,uint32(D)+16)=0
*_i32(a,uint32(D)+12)=s
*_i32(a,uint32(D)+8)=ch
*_i32(a,uint32(D)+4)=o
*_i32(a,uint32(D))=96
aG:fc= *_i32(a,uint32(W))
fd=Fn23478(m,b,53,fc+k,aN,s,cg,-2)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
if s==0{goto w
}
aQ=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(aQ){goto w
}
ff=aQ+1
*_u8(a,uint32(l0)+19)=uint8(ff)
*_i32(a,uint32(b6+aQ<<2))=s
w:ci=b7-1
if ci!=0{W=W+4
X=X+16
b7=ci
goto aq
}
cj=aN
ao:aR= *_i32(a,uint32(b)+108)
fg= *_i32(a,uint32(b)+112)
if fg<=aR{goto aH
}
*_i32(a,uint32(b)+108)=aR+1
fj= *_i32(a,uint32(b)+104)
aa=fj+aR*20
cl=0
*_i32(a,uint32(aa)+16)=cl
*_i32(a,uint32(aa)+12)=cl
*_i32(a,uint32(aa)+8)=l3
*_i64(a,uint32(aa))=9
aI:if c<2{goto x
}
cm=cj^ -1
ab= *_i32(a,uint32(b)+12)
fk= *_i32(a,uint32(ab)+64)
fl= *_i32(a,uint32(ab)+68)
if fk+fl<0{goto aJ
}
fo= *_i32(a,uint32(ab)+72)
cn= *_i32(a,uint32(b)+108)
*_i32(a,uint32(fo+cm<<2))=cn
ac=cn
aK:co=b4+1
fp= *_i32(a,uint32(b)+112)
if fp<=ac{goto aL
}
*_i32(a,uint32(b)+108)=ac+1
fs= *_i32(a,uint32(b)+104)
E=fs+ac*20
cp=0
*_i32(a,uint32(E)+16)=cp
*_i32(a,uint32(E)+12)=cp
*_i32(a,uint32(E)+8)=co
*_i32(a,uint32(E)+4)=o
*_i32(a,uint32(E))=40
aM:aS= *_i32(a,uint32(b)+108)
ft= *_i32(a,uint32(b)+112)
if ft<=aS{goto aN
}
*_i32(a,uint32(b)+108)=aS+1
fw= *_i32(a,uint32(b)+104)
ad=fw+aS*20
cr=0
*_i32(a,uint32(ad)+16)=cr
*_i32(a,uint32(ad)+12)=cr
*_i32(a,uint32(ad)+8)=l2
*_i64(a,uint32(ad))=9
x:fx= *_i32(a,uint32(b)+108)
fy= *_i32(a,uint32(b))
fz=int32(*_u8(a,uint32(fy)+87))
if fz!=0{goto aO
}
fA= *_i32(a,uint32(b)+104)
cs=fA+aJ*20
aP: *_i32(a,uint32(cs)+8)=fx
e:fB= *_i32(a,uint32(l0))
j=fB
goto P
S:a1=g+12
goto T
Y: *_i32(a,uint32(g)+8)=0
if af==139{goto aQ
}
a6= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=a6+G
ag=a6+1
if G<=0{e=ag
goto i
}
ah=8
ai=ag
a7=G
aR:cV= *_i32(a,uint32(f)+20)
cW= *_i32(a,uint32(cV+ah))
Fn23600(m,l0,cW,ai)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
a8=1
a9=a7-a8
if a9!=0{ah=ah+16
ai=ai+a8
a7=a9
goto aR
}
e=ag
goto i
U:cO=int32(*_u8(a,uint32(f)+2))
a3=cO
goto V
W:if a4!=139{goto Z
}
cP= *_i32(a,uint32(f)+20)
a5=cP
goto X
aQ:cT=Fn23643(m,l0,f)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
e=cT
goto i
aa:ba= *_i32(a,uint32(l0)+64)
bb=ba-1
*_i32(a,uint32(l0)+64)=bb
H= *_i32(a,uint32(l1)+20)
c0= *_i32(a,uint32(l1)+12)
bc=Fn23081(m,l0,c0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if l2==l3{i=0
goto y
}
bd=int32(*_u8(a,uint32(l0)+19))
if bd==0{goto aS
}
bf=bd-1
*_u8(a,uint32(l0)+19)=uint8(bf)
c3= *_i32(a,uint32(l0+bf&255<<2)+136)
u=c3
aT:aj= *_i32(a,uint32(b)+108)
c4= *_i32(a,uint32(b)+112)
if c4<=aj{goto aU
}
*_i32(a,uint32(b)+108)=aj+1
c7= *_i32(a,uint32(b)+104)
v=c7+aj*20
*_i32(a,uint32(v)+16)=0
*_i32(a,uint32(v)+12)=u
*_i32(a,uint32(v)+8)=e
*_i32(a,uint32(v)+4)=e
*_i32(a,uint32(v))=103
i=u
y:c8= *_i32(a,uint32(H))
if 0<c8{goto aV
}
aW:if i==0{goto z
}
ap= *_i32(a,uint32(b)+108)
du= *_i32(a,uint32(b)+112)
if du<=ap{goto aX
}
*_i32(a,uint32(b)+108)=ap+1
dx= *_i32(a,uint32(b)+104)
x=dx+ap*20
bt=0
*_i32(a,uint32(x)+16)=bt
*_i32(a,uint32(x)+12)=bt
*_i32(a,uint32(x)+8)=l3
*_i32(a,uint32(x)+4)=i
*_i32(a,uint32(x))=51
aY:aq= *_i32(a,uint32(b)+108)
dy= *_i32(a,uint32(b)+112)
if dy<=aq{goto aZ
}
*_i32(a,uint32(b)+108)=aq+1
dB= *_i32(a,uint32(b)+104)
J=dB+aq*20
bv=0
*_i32(a,uint32(J)+16)=bv
*_i32(a,uint32(J)+12)=bv
*_i32(a,uint32(J)+8)=l2
*_i64(a,uint32(J))=9
z:bw=0
bx=bw-ba
K= *_i32(a,uint32(b)+12)
dC= *_i32(a,uint32(K)+64)
dD= *_i32(a,uint32(K)+68)
if dC+dD<bw{goto a0
}
dF= *_i32(a,uint32(K)+72)
dG= *_i32(a,uint32(b)+108)
*_i32(a,uint32(dF+bx<<2))=dG
a1:if i==0{goto e
}
ar=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(ar){goto e
}
dH=ar+1
*_u8(a,uint32(l0)+19)=uint8(dH)
*_i32(a,uint32(l0+ar<<2)+136)=i
goto e
aS:c2= *_i32(a,uint32(l0)+48)
be=c2+1
*_i32(a,uint32(l0)+48)=be
u=be
goto aT
aU:c5=Fn23055(m,b,103,e,e,u)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
i=u
goto y
aV:I=0
a2:bg=H+8+I<<4
c9= *_i32(a,uint32(bg))
q=Fn23644(m,l0,c9,g)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if i==0{goto b
}
bh=bg
a3:r= *_i32(a,uint32(bh))
ak=int32(*_u8(a,uint32(r)))
if 2<=uint32(ak-173){goto a4
}
bh=r+12
goto a3
b:bl= *_i32(a,uint32(g))
if bl==0{goto A
}
ao=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(ao){goto A
}
dj=ao+1
*_u8(a,uint32(l0)+19)=uint8(dj)
*_i32(a,uint32(l0+136+ao<<2))=bl
A:if a0==0{goto a5
}
a6:if q==e{goto a7
}
bm=54
a8:dl=Fn23478(m,b,bm,e,bb,q,bc,-2)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
bn= *_i32(a,uint32(b)+108)
if bn<=0{goto B
}
dn=int32(*_u8(a,uint32(h)))
bq=bn
br=dn
a9:dr= *_i32(a,uint32(b)+104)
ds=base.I32_extend8_s(br)
*_u16(a,uint32(dr+bq*20-18))=uint16(ds)
B:bs=I+1
dt= *_i32(a,uint32(H))
if bs<dt{I=bs
goto a2
}
goto aW
a4:if ak==176{goto ba
}
bi=ak
bb:bj=bi&255
switch bj-154{case 0,1,2:goto b
case 3,4,5,6,7,8,9,10,11,12,13:goto h
case 14:goto bc
default:}
if bj==118{goto b
}
h:an= *_i32(a,uint32(b)+108)
df= *_i32(a,uint32(b)+112)
if df<=an{goto bd
}
*_i32(a,uint32(b)+108)=an+1
di= *_i32(a,uint32(b)+104)
w=di+an*20
*_i32(a,uint32(w)+16)=0
*_i32(a,uint32(w)+12)=i
*_i32(a,uint32(w)+8)=q
*_i32(a,uint32(w)+4)=i
*_i32(a,uint32(w))=103
goto b
bc:dc=int32(*_u8(a,uint32(r)+6))
if dc&32!=0{goto h
}
al= *_i32(a,uint32(r)+44)
if al==0{goto h
}
am=int32(*_i16(a,uint32(r)+32))
if am<0{goto b
}
bk= *_i32(a,uint32(al)+4)
if bk==0{goto b
}
dd=int32(*_i16(a,uint32(al)+34))
if dd<=am{goto b
}
de=int32(*_u8(a,uint32(bk+am*12)+4))
if de&15!=0{goto b
}
goto h
ba:db=int32(*_u8(a,uint32(r)+2))
bi=db
goto bb
bd:dg=Fn23055(m,b,103,i,q,i)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
goto b
be:if q==e{goto bf
}
bo=53
bg:do=Fn23478(m,b,bo,e,l2,q,bc,-2)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
bp= *_i32(a,uint32(b)+108)
if bp<=0{goto B
}
dq=int32(*_u8(a,uint32(h)))
bq=bp
br=dq|16
goto a9
a5:dk= *_i32(a,uint32(H))
if dk-1<=I{goto be
}
goto a6
a7:bm=52
goto a8
bf:bo=51
goto bg
aX:dv=Fn23055(m,b,51,i,l3,0)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto aY
aZ:bu=0
dz=Fn23055(m,b,9,bu,l2,bu)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
goto z
a0:Fn23618(m,K,b,bx)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
goto a1
r:if bz==c{k=e
goto j
}
if c==1{goto bh
}
bD= *_i32(a,uint32(l0)+32)
if c<=bD{goto bi
}
bF= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=bF+c
au=bF+1
bj:if c<=0{bL=au
goto bk
}
N=au
C:O=e
av=d
bG=c
bl:dN= *_i32(a,uint32(av))
bH=dN+N
aw= *_i32(a,uint32(b)+108)
dO= *_i32(a,uint32(b)+112)
if dO<=aw{goto bm
}
*_i32(a,uint32(b)+108)=aw+1
dR= *_i32(a,uint32(b)+104)
y=dR+aw*20
bI=0
*_i32(a,uint32(y)+16)=bI
*_i32(a,uint32(y)+12)=bI
*_i32(a,uint32(y)+8)=bH
*_i32(a,uint32(y)+4)=O
*_i32(a,uint32(y))=82
bn:bJ=1
bK=bG-bJ
if bK!=0{O=O+bJ
av=av+4
bG=bK
goto bl
}
bL=N
bk:if e==0{goto D
}
ax=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(ax){goto D
}
dS=ax+1
*_u8(a,uint32(l0)+19)=uint8(dS)
*_i32(a,uint32(l0+ax<<2)+136)=e
D:k=bL
goto j
bh:bA=int32(*_u8(a,uint32(l0)+19))
if bA!=0{bC=bA-1
*_u8(a,uint32(l0)+19)=uint8(bC)
dM= *_i32(a,uint32(l0+bC&255<<2)+136)
N=dM
goto C
}
dL= *_i32(a,uint32(l0)+48)
bB=dL+1
*_i32(a,uint32(l0)+48)=bB
N=bB
goto C
bi: *_i32(a,uint32(l0)+32)=bD-c
bE= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bE+c
au=bE
goto bj
bm:dP=Fn23055(m,b,82,O,bH,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
goto bn
ac:dT= *_i32(a,uint32(l0)+64)
ay=dT-1
*_i32(a,uint32(l0)+64)=ay
az=ay
aA=ay
goto ad
ae:P=0
bo:n= *_i32(a,uint32(l1)+12)
aB=int32(*_u8(a,uint32(n)))
if aB==176{goto bp
}
bM=aB
bq:bN=bM&255
if bN!=177{goto br
}
bO=n
bs:dW= *_i32(a,uint32(bO)+20)
dX= *_i32(a,uint32(dW))
if dX<2{aC=n
goto E
}
if aB!=139{goto bt
}
bu:dZ= *_i32(a,uint32(n)+20)
bP=dZ
bv:d0= *_i32(a,uint32(bP)+20)
d1= *_i32(a,uint32(d0+P<<4)+8)
aC=d1
E:d2= *_i32(a,uint32(l0)+40)
if d2!=0{goto e
}
p=aC
bw:aD=int32(*_u8(a,uint32(p)))
if 2<=uint32(aD-173){goto bx
}
ec= *_i32(a,uint32(p)+12)
p=ec
goto bw
bp:dU=int32(*_u8(a,uint32(n)+2))
bM=dU
goto bq
br:if bN!=139{aC=n
goto E
}
dV= *_i32(a,uint32(n)+20)
bO=dV
goto bs
bt:dY=int32(*_u8(a,uint32(n)+2))
if dY!=139{bP=n
goto bv
}
goto bu
bx:if aD==176{goto by
}
bQ=aD
bz:bR=bQ&255
switch bR-154{case 0,1,2:goto c
case 3,4,5,6,7,8,9,10,11,12,13:goto f
case 14:goto bA
default:}
if bR!=118{goto f
}
c:bV=P+1
if bV!=c{P=bV
goto bo
}
goto af
f:d7= *_i32(a,uint32(d+P<<2))
bT=d7+k
aG= *_i32(a,uint32(b)+108)
d8= *_i32(a,uint32(b)+112)
if d8<=aG{goto bB
}
*_i32(a,uint32(b)+108)=aG+1
eb= *_i32(a,uint32(b)+104)
z=eb+aG*20
bU=0
*_i32(a,uint32(z)+16)=bU
*_i32(a,uint32(z)+12)=bU
*_i32(a,uint32(z)+8)=az
*_i32(a,uint32(z)+4)=bT
*_i32(a,uint32(z))=51
goto c
bA:d4=int32(*_u8(a,uint32(p)+6))
if d4&32!=0{goto f
}
aE= *_i32(a,uint32(p)+44)
if aE==0{goto f
}
aF=int32(*_i16(a,uint32(p)+32))
if aF<0{goto c
}
bS= *_i32(a,uint32(aE)+4)
if bS==0{goto c
}
d5=int32(*_i16(a,uint32(aE)+34))
if d5<=aF{goto c
}
d6=int32(*_u8(a,uint32(bS+aF*12)+4))
if d6&15!=0{goto c
}
goto f
by:d3=int32(*_u8(a,uint32(p)+2))
bQ=d3
goto bz
bB:d9=Fn23055(m,b,51,bT,az,0)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
goto c
ag:Q= *_i32(a,uint32(g)+4)
aH= *_i32(a,uint32(b)+108)
ed= *_i32(a,uint32(b)+112)
if ed<=aH{goto bC
}
*_i32(a,uint32(b)+108)=aH+1
eg= *_i32(a,uint32(b)+104)
A=eg+aH*20
*_i32(a,uint32(A)+16)=0
*_i32(a,uint32(A)+12)=k
*_i32(a,uint32(A)+8)=l2
*_i32(a,uint32(A)+4)=Q
*_i32(a,uint32(A))=30
bD:R= *_i32(a,uint32(b)+108)
eh= *_i32(a,uint32(b)+112)
if eh<=R{goto bE
}
*_i32(a,uint32(b)+108)=R+1
ek= *_i32(a,uint32(b)+104)
S=ek+R*20
cu=0
*_i64(a,uint32(S)+1)=cu
el=9
*_u8(a,uint32(S))=uint8(el)
*_i64(a,uint32(S)+9)=cu
*_i32(a,uint32(S)+16)=0
o=Q
aJ=R
goto s
bC:ee=Fn23055(m,b,30,Q,l2,k)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
goto bD
bE:aI=0
ei=Fn23055(m,b,9,aI,aI,aI)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
o=Q
aJ=ei
goto s
ah:em=int32(*_u8(a,uint32(l1)+7))
if em&2==0{goto F
}
en= *_i32(a,uint32(b))
eo=int32(*_u8(a,uint32(en)+87))
if eo!=0{goto bF
}
ep= *_i32(a,uint32(b)+104)
eq= *_i32(a,uint32(l1)+44)
bW=ep+eq*20
bG:bX= *_i32(a,uint32(bW)+12)
if bX<=0{goto F
}
er=Fn23056(m,b,66,bX,l2,k,c)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
F:et= *_i32(a,uint32(g)+4)
eu=Fn23056(m,b,28,et,l2,k,c)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
goto e
bF:bW=28167352
goto bG
ai:ez=Fn23055(m,b,52,aK,l2,0)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto k
aj:b0=0
eD=Fn23055(m,b,9,b0,l2,b0)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
goto t
ak:Fn23618(m,U,b,b2)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
goto u
al:eM=Fn23055(m,b,36,o,l2,0)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
b4=eM
goto am
an:eP= *_i32(a,uint32(l0)+64)
b5=eP-1
*_i32(a,uint32(l0)+64)=b5
aN=b5
goto ap
ar:eQ= *_i32(a,uint32(l0)+48)
b9=eQ+1
*_i32(a,uint32(l0)+48)=b9
s=b9
goto as
at:eS=int32(*_u8(a,uint32(f)+2))
cb=eS
goto au
av:if cc!=139{t=f
goto v
}
eT= *_i32(a,uint32(f)+20)
cd=eT
goto aw
ax:eW=int32(*_u8(a,uint32(f)+2))
if eW!=139{ce=f
goto az
}
goto ay
aA:Z=t
goto l
aB:Z=t
goto l
aC:e4=int32(*_u8(a,uint32(Y)+5))
if e4&2!=0{Z=Y
goto l
}
goto aD
aF:e9=Fn23055(m,b,96,o,ch,s)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
goto aG
aH:ck=0
fh=Fn23055(m,b,9,ck,l3,ck)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
goto aI
aJ:Fn23618(m,ab,b,cm)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
fn= *_i32(a,uint32(b)+108)
ac=fn
goto aK
aL:fq=Fn23055(m,b,40,o,co,0)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
goto aM
aN:cq=0
fu=Fn23055(m,b,9,cq,l2,cq)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
goto x
aO:cs=28167352
goto aP
n:fJ= *(*int32)(unsafe.Add(a,_consts[28]))
if fJ!=0{goto bH
}
bI:fR= *(*int32)(unsafe.Add(a,_consts[29]))
m.T0[fR].(func(*base.Module,int32))(m,d)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
goto g
o:fH= *_i32(a,uint32(j)+528)
if fH==0{goto n
}
Fn22852(m,j,d)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
goto g
Q:fE= *_i32(a,uint32(j)+344)
*_i32(a,uint32(d))=fE
*_i32(a,uint32(j)+344)=d
goto g
bH:fK= *(*int32)(unsafe.Add(a,_consts[30]))
fL=m.T0[fK].(func(*base.Module,int32)int32)(m,d)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
fN=28166848
fO= *(*int32)(unsafe.Add(a,_consts[31]))
*(*int32)(unsafe.Add(a,_consts[31]))=fO-fL
fP=28166884
fQ= *(*int32)(unsafe.Add(a,_consts[32]))
*(*int32)(unsafe.Add(a,_consts[32]))=fQ-1
goto bI
p:f0= *(*int32)(unsafe.Add(a,_consts[28]))
if f0!=0{goto bJ
}
bK:f8= *(*int32)(unsafe.Add(a,_consts[29]))
m.T0[f8].(func(*base.Module,int32))(m,h)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
goto d
q:fY= *_i32(a,uint32(l)+528)
if fY==0{goto p
}
Fn22852(m,l,h)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
goto d
R:fV= *_i32(a,uint32(l)+344)
*_i32(a,uint32(h))=fV
*_i32(a,uint32(l)+344)=h
goto d
bJ:f1= *(*int32)(unsafe.Add(a,_consts[30]))
f2=m.T0[f1].(func(*base.Module,int32)int32)(m,h)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
f4=28166848
f5= *(*int32)(unsafe.Add(a,_consts[31]))
*(*int32)(unsafe.Add(a,_consts[31]))=f5-f2
f6=28166884
f7= *(*int32)(unsafe.Add(a,_consts[32]))
*(*int32)(unsafe.Add(a,_consts[32]))=f7-1
goto bK
}
func Fn24368(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cW,cX,cY,b,cZ,c0,k,c1,c2,c3,c4,c5,am,aW,P,c6 int32
var Q,c7,c8,c9,an,da,aX,aY,ao,R,db,dc,dd,l,de,aZ int32
var df,a0,a1,a2,a3,dg,a4,dh,di,dj,dk,c,dl,j,o,a5 int32
var n,a6,ap,f,aq,ar,as,at,dm,a7,au,dn,av,do,dp,dq int32
var dr,ds,dt,a8,du,dv,dw,E,dx,dy,a9,dz,dA,dB,dC,dD int32
var ba,bb,q,dE,dF,dG,dH,dI,dJ,dK,dL,bc,dM,S,r,bd int32
var be,dN,dO,bf,dP,dQ,dR,dS,s,bg,dT,dU,dV,dW,dX,dY int32
var bh,dZ,d0,d1,d2,d3,d4,d5,d6,d7,F,d8,bi,d9,ea,eb int32
var ec,bj,y,z,i,ed,bk,ee,ef,eg,eh,ei,bl,ej,ek,el int32
var em,en,eo,aw,bm,ep,eq,er,es,bn,et,eu,G,ev,ew,bo int32
var ex,ey,ez,bp,eA,bq,eB,eC,ax,br,eD,eE,eF,eG,bs,eH int32
var eI,H,eJ,eK,bt,eL,eM,eN,bu,eO,bv,eP,eQ,T,U,bw int32
var ay,bx,V,az,eR,eS,W,by,A,h,X,eT,eU,eV,eW,eX int32
var eY,eZ,e0,e1,e2,Y,e3,bz,e4,e5,e6,e7,v,w,bA,Z int32
var aa,e8,aA,bB,bC,bD,bE,bF,ab,e9,aB,bG,bH,fa,fb,fc int32
var fd,fe,e,ff,bI,fg,bJ,fh,bK,fi,bL,bM,fj,fk,fl,fm int32
var fn,bN,fo,aC,aD,fp,fq,ac,bO,fr,fs,ft,fu,fv,fw,B int32
var ad,fx,bP,fy,fz,fA,fB,bQ,bR,fC,aE,bS,fD,fE,fF,fG int32
var bT,bU,fH,fI,fJ,fK,bV,bW,d,bX,fL,fM,I,J,fN,fO int32
var fP,fQ,bY,fR,fS,fT,fU,fV,fW,fX,ae,fY,bZ,fZ,f0,af int32
var b0,f1,b1,aF,f2,aG,f3,b2,f4,f5,f6,f7,f8,f9,ga,gb int32
var C,gc,b3,gd,ge,gf,gg,b4,gh,gi,gj,gk,b5,gl,gm,gn int32
var gp,b6,ag,b7,gq,b8,gr,gs,gt,gu,gv,b9,ah,ca,D,K int32
var gw,gx,gy,gz,cb,cc,gA,t,gB,cd,ce,cf,cg,ch,gC,g int32
var ci,L,cj,gD,u,ai,gE,gF,gG,aj,ck,aH,gH,gI,gJ,ak int32
var cl,cm,gK,gL,gM,cn,gN,gO,gP,gQ,gR,gS,co,gT,gU,gV int32
var gW,gX,gY,gZ,g0,g1,g2,cp,cq,g3,g4,g5,g6,cr,g7,g8 int32
var g9,ha,hb,hc,hd,he,cs,ct,cu,hf,hg,hh,cv,cw,cx,cy int32
var hi,cz,hj,hk,cA,hl,hm,hn,ho,hp,cB,hq,hr,hs,ht,hu int32
var hv,cC,hw,hx,hy,hz,hA,hB,hC,cD,hD,hE,hF,hG,hH,hI int32
var hJ,hK,hL,cE,hM,hN,p int32
var hO,hP,hQ,aI,aJ,hR,hS,hT,hU,hV,aK,aL,hW,aM,hX,hY int64
var aN,cF,aO,cG,cH,cI,cJ,cK,aP,cL,aQ,cM,cN,aR,cO,cP int64
var N,O,cQ,cR,aS,x,hZ,h0,h1,cS,h2,h3,aT,aU,h4,aV int64
var cT,cU,al,h5,h6,h7,cV,h8 int64
_,_=gL,hd
cW=m.G0
cX=m.G4
if cW-cX<65536{goto W
}
cY=m.G0
b=cY-432
m.G0=b
if l1==0{goto X
}
cZ=int32(*_u8(a,uint32(l0)+17))
if cZ&1!=0{goto Y
}
k= *_i32(a,uint32(l0)+8)
c1=0
*_u8(a,uint32(l2))=uint8(c1)
c2=int32(*_u8(a,uint32(k)+104))
if c2&1!=0{goto I
}
c3= *_i32(a,uint32(l0)+12)
c4=int32(*_i8(a,uint32(l0)+16))
c5= *_i32(a,uint32(k)+52)
am=2
aW= *_i32(a,uint32(c3+c4<<(uint(am)%32)+192))
if aW==0{ao=am
goto p
}
P=aW
Z:c6= *_i32(a,uint32(P))
if c6!=27921624{goto q
}
Q= *_i32(a,uint32(P)+8)
c7= *_i32(a,uint32(Q)+4)
c8=Fn24799(m,c7,c5)
a=m.M
if c8==0{goto q
}
c9=int32(*_u8(a,uint32(Q)+28))
if c9&3==0{goto q
}
an= *_i32(a,uint32(Q)+8)
da= *_i32(a,uint32(Q))
if da!=0{ao=an
goto p
}
if an!=0{goto aa
}
aX=81
ab:R=aX
ac:if R==81{goto I
}
if R!=0{p=R
goto b
}
db=int32(*_u8(a,uint32(k)+104))
dc=db|1
*_u8(a,uint32(k)+104)=uint8(dc)
I:dd= *_i32(a,uint32(k)+4)
switch dd{case 0:goto ad
case 1:goto J
case 2:goto ae
default:p=0
}
b:m.G0=b+432
return p
W:base.Wasm_trap_unreachable()
for{}
X:p=2
goto b
r:p=0
goto b
Y:c0=1
*_u8(a,uint32(l2))=uint8(c0)
goto r
p:R=ao
goto ac
af:ao=am
goto p
q:aY= *_i32(a,uint32(P)+4)
if aY!=0{P=aY
goto Z
}
goto af
aa:aX=an
goto ab
e:hn=int32(*_u8(a,uint32(l2)))
if hn!=1{p=0
goto b
}
*_i32(a,uint32(k)+4)=2
ho=int32(*_u8(a,uint32(l0)+17))
hp=ho|1
*_u8(a,uint32(l0)+17)=uint8(hp)
cB= *_i32(a,uint32(k)+12)
hq= *_i32(a,uint32(cB)+160)
*_i32(a,uint32(l0)+4)=hq
*_i32(a,uint32(cB)+160)=0
hr= *_i32(a,uint32(l0)+12)
hs= *_i32(a,uint32(hr)+36)
ht=int32(*_u8(a,uint32(hs)+8))
if ht&48!=0{goto ag
}
ah:hv=int32(*_u8(a,uint32(l1)+1075))
if hv&64==0{goto c
}
cC= *_i32(a,uint32(l1)+2064)
if cC!=0{goto ai
}
aj:hx= *_i32(a,uint32(l0))
hy= *_i32(a,uint32(hx)+8)
if hy<=0{goto c
}
hz= *_i32(a,uint32(l0)+4)
hA=Fn24322(m,hz,l1,b+271,b+272)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
if hA!=0{goto c
}
hC=int32(*_u8(a,uint32(l1)+1075))
if hC&64==0{goto c
}
cD= *_i32(a,uint32(l1)+2064)
if cD!=0{goto ak
}
al:hE= *_i32(a,uint32(l0))
hF= *_i32(a,uint32(hE)+8)
if hF<=0{goto c
}
hG= *_i32(a,uint32(k)+52)
hH= *_i32(a,uint32(hG)+4)
*_i32(a,uint32(b)+96)=hH
hI=int32(*_u16(a,uint32(b)+364))
*_i32(a,uint32(b)+104)=hI
*_i32(a,uint32(b)+100)=b+272
Fn24491(m,l1,l0,8444927,b+96)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
c:Fn24367(m,k,l1)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
Fn24767(m,l1,3)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
cE= *_i32(a,uint32(l1)+288)
if cE!=0{goto am
}
an:hN= *_i32(a,uint32(l1)+2164)
*_i32(a,uint32(l1)+2164)=hN& -17
h8= *_i64(a,uint32(l1)+2304)
*_i64(a,uint32(l1)+2304)=h8+1
goto r
ae:hm=1
*_u8(a,uint32(l2))=uint8(hm)
goto r
ao:Fn24486(m,l1,8453795,0)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
p=28
goto b
J:c= *_i32(a,uint32(l0)+8)
dl= *_i32(a,uint32(c)+12)
if dl!=0{goto e
}
j=c+8
o= *_i32(a,uint32(l0)+12)
a5=int32(*_u8(a,uint32(c)+104))
n=c- -64
f:a6= *_i32(a,uint32(j))
if a6!=0{goto ap
}
bj=l1+1096
Fn25425(m,bj)
a=m.M
y=a5
z=0
i=bj
h:ed=int32(*_u8(a,uint32(l1)+1075))
if ed&64==0{goto s
}
bk= *_i32(a,uint32(l1)+2064)
if bk!=0{goto aq
}
ar:ef= *_i32(a,uint32(l0))
eg= *_i32(a,uint32(ef)+8)
if eg<=0{goto s
}
Fn24491(m,l1,l0,8912899,0)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
s:ei= *_i32(a,uint32(c)+88)
if ei==1{goto K
}
bl= *_i32(a,uint32(c)+16)
if bl==0{goto K
}
ej= *_i32(a,uint32(c)+20)
ek=int32(*_i8(a,uint32(bl)+16))
el= *_i32(a,uint32(c)+24)
em= *_i32(a,uint32(c)+28)
en=Fn25242(m,l1,ej,ek,el,em)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if en!=0{goto L
}
K:aw=0
bm= *_i32(a,uint32(c)+32)
if bm==aw{G=aw
goto M
}
ep= *_i32(a,uint32(c)+36)
eq=int32(*_i8(a,uint32(bm)+16))
er= *_i32(a,uint32(c)+40)
es= *_i32(a,uint32(c)+44)
bn=Fn25242(m,l1,ep,eq,er,es)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if bn==0{G=aw
goto M
}
eu= *_i32(a,uint32(c)+44)
*_i32(a,uint32(c)+44)=eu+1
G=bn
M:ev= *_i32(a,uint32(c)+40)
ew=int32(*_u8(a,uint32(l1)+1075))
if ew&64==0{goto t
}
bo= *_i32(a,uint32(l1)+2064)
if bo!=0{goto as
}
at:ey= *_i32(a,uint32(l0))
ez= *_i32(a,uint32(ey)+8)
if ez<=0{goto t
}
if G!=0{goto au
}
bp=8926596
av: *_i32(a,uint32(b)+208)=bp
Fn24491(m,l1,l0,8622396,b+208)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
t:if G==0{goto L
}
bq= *_i32(a,uint32(l1)+288)
if bq!=0{goto aw
}
ax:eC= *_i32(a,uint32(l1)+2164)
*_i32(a,uint32(l1)+2164)=eC& -17
T=G
U=ev
ay:bw= *_i32(a,uint32(c)+92)
if bw==0{goto k
}
ay= *_i32(a,uint32(j))
if ay==0{goto k
}
bx=bw-1
V=ay
az=0
az:eR= *_i32(a,uint32(V)+168)
if eR==0{goto aA
}
W=az
aB:by= *_i32(a,uint32(V))
if by!=0{V=by
az=W
goto az
}
if uint32(W)<=uint32(bx){goto k
}
A=j
h=ay
X=W
aC:eT= *_i32(a,uint32(h)+168)
if eT!=0{goto aD
}
eU=int32(*_u8(a,uint32(h)+184))
if eU&1!=0{goto aE
}
eV= *_i32(a,uint32(h))
*_i32(a,uint32(A))=eV
*_i32(a,uint32(h))=0
eW= *_i32(a,uint32(h)+160)
if eW!=0{goto aF
}
aG:Fn24796(m,h+4)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
Fn24796(m,h+8)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
Fn24796(m,h+12)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
e1= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[e1].(func(*base.Module,int32))(m,h)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
Y=X-1
e3=int32(*_u8(a,uint32(l1)+1075))
if e3&64==0{v=A
w=Y
goto i
}
bz= *_i32(a,uint32(l1)+2064)
if bz!=0{goto aH
}
aI:e5= *_i32(a,uint32(l0))
e6= *_i32(a,uint32(e5)+8)
if e6<=0{v=A
w=Y
goto i
}
Fn24491(m,l1,l0,8500879,0)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
v=A
w=Y
i:bA= *_i32(a,uint32(v))
if bA==0{goto k
}
if uint32(bx)<uint32(w){A=v
h=bA
X=w
goto aC
}
k:Z=int32(*_u8(a,uint32(c)+96))
aa=b+272
e8= *_i32(a,uint32(T)+4)
*_i32(a,uint32(aa))=e8
aA=6
if Z==aA{goto aJ
}
bB=5
aK:if Z==3{goto aL
}
bC=bB
aM: *_i32(a,uint32(aa)+4)=bC
bD=6
if Z!=bD{goto aN
}
bE=0
aO:if Z==3{goto aP
}
bF=bE
aQ: *_i32(a,uint32(aa)+8)=bF
ab= *_i32(a,uint32(T)+16)
*_i32(a,uint32(aa)+12)=ab
if uint32(ab)<=128{goto aR
}
aB=100
aS:if aB!=0{t=aB
goto g
}
bG= *_i32(a,uint32(c)+60)
bH=int32(*_u8(a,uint32(c)+97))
fa= *_i32(a,uint32(c)+56)
fb=int32(*_u8(a,uint32(c)+96))
fc= *_i32(a,uint32(c)+52)
fd= *_i32(a,uint32(c)+48)
fe= *(*int32)(unsafe.Add(a,_consts[34]))
e=m.T0[fe].(func(*base.Module,int32,int32)int32)(m,1,192)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if e==0{goto aT
}
bI=e+4
Fn24797(m,bI,fd)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
bJ=e+8
Fn24797(m,bJ,fc)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
*_u8(a,uint32(e)+176)=uint8(fb)
bK=e+12
Fn24797(m,bK,fa)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
*_u8(a,uint32(e)+177)=uint8(bH)
bL=e+16
base.MemoryCopy(m,bL,b+272,int32(144))
*_i32(a,uint32(e)+168)=0
*_i32(a,uint32(e)+172)=U
*_i32(a,uint32(e)+164)=bG
bM=e+160
fj= *_i32(a,uint32(e)+4)
fk= *_i32(a,uint32(e)+8)
fl=int32(*_u8(a,uint32(e)+176))
fm= *_i32(a,uint32(l0)+12)
fn= *_i32(a,uint32(e)+12)
bN=m.T0[bG].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,bM,l1,fj,fk,fl,fm,bL,fn,bH&255)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
aC= *_i32(a,uint32(e)+160)
if bN==0{goto aU
}
if aC!=0{goto aV
}
aW:Fn24796(m,bI)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
Fn24796(m,bJ)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
Fn24796(m,bK)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
fv= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[fv].(func(*base.Module,int32))(m,e)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
B=bN
ad=0
u:fx=int32(*_u8(a,uint32(l1)+1075))
if fx&64==0{goto v
}
bP= *_i32(a,uint32(l1)+2064)
if bP!=0{goto aX
}
aY:fz= *_i32(a,uint32(l0))
fA= *_i32(a,uint32(fz)+8)
if fA<=0{goto v
}
fB= *_i32(a,uint32(j))
*_i32(a,uint32(b)+184)=B
if U==1{goto aZ
}
bQ=9384564
a0: *_i32(a,uint32(b)+180)=bQ
if fB!=0{goto a1
}
bR=8454669
a2: *_i32(a,uint32(b)+176)=bR
Fn24491(m,l1,l0,9102974,b+176)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
v:if B!=0{t=B
goto g
}
aE=j
a3:bS= *_i32(a,uint32(aE))
if bS!=0{aE=bS
goto a3
}
*_i32(a,uint32(aE))=ad
hS= *_i64(a,uint32(i)+8)
*_i64(a,uint32(n)+8)=hS
hT= *_i64(a,uint32(i))
*_i64(a,uint32(n))=hT
*_i32(a,uint32(c)+88)=U
goto f
ad:l= *_i32(a,uint32(l0)+8)
de=Fn24802(m,l1)
a=m.M
hO=Fn24396(m,l1,de)
a=m.M
if hO<0{goto ao
}
aZ=int32(*_u8(a,uint32(l)+96))
if aZ==6{goto a4
}
*_i64(a,uint32(l)+40)=2
*_i32(a,uint32(l)+32)=l0
a0= *_i32(a,uint32(l)+52)
*_i32(a,uint32(l)+36)=a0
a1=a0
a2=1
a5:a3=0
*_i32(a,uint32(l)+28)=a3
*_i32(a,uint32(l)+24)=a2
*_i32(a,uint32(l)+20)=a1
*_i32(a,uint32(l)+16)=l0
dg=int32(*_u8(a,uint32(l1)+1075))
if dg&64==a3{goto w
}
a4= *_i32(a,uint32(l1)+2064)
if a4!=0{goto a6
}
a7:di= *_i32(a,uint32(l0))
dj= *_i32(a,uint32(di)+8)
if dj<=0{goto w
}
*_i32(a,uint32(b)+256)=aZ
Fn24491(m,l1,l0,8444894,b+256)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
w: *_i32(a,uint32(k)+4)=1
goto J
a4:df= *_i32(a,uint32(l)+52)
a1=df
a2=3
goto a5
a6:dh= *_i32(a,uint32(a4)+4)
if dh<=0{goto w
}
goto a7
a:return 0
l:cs=9844351
if u!=0{goto a8
}
ct=cs
a9:cu= *_i32(a,uint32(o)+12)
hf=int32(*_u16(a,uint32(cu)+20))
hg= *_i32(a,uint32(cu)+4)
if u!=0{goto ba
}
cv=9844351
cw=cs
bb:cx=l1+1096
Fn25425(m,cx)
a=m.M
switch int32(1){case 0:cy=1360
goto N
case 1:goto bc
default:cV=0
}
bd:if uint32(t)<=101{goto be
}
cz=8646096
bf: *_i32(a,uint32(b+32))=cz
*_i64(a,uint32(b+24))=cV
*_i32(a,uint32(b+20))=cw
*_i32(a,uint32(b+16))=cv
*_i32(a,uint32(b)+12)=ct
*_i32(a,uint32(b)+4)=hf
*_i32(a,uint32(b))=hg
*_i32(a,uint32(b)+8)=b+272
Fn24486(m,l1,8622579,b)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
hk= *_i32(a,uint32(l1)+1620)
if hk==73{goto bg
}
cA=t
bh:p=cA
goto b
bi:hc=int32(*_u16(a,uint32(g)+20))
*_i32(a,uint32(b)+52)=hc
*_i32(a,uint32(b)+48)=cm
hd=Fn24725(m,b+272,160,8444568,b+48)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
goto l
bj:if cp==0{goto x
}
cr= *_i32(a,uint32(l1)+2064)
if cr!=0{goto bk
}
bl:g8= *_i32(a,uint32(l0))
g9= *_i32(a,uint32(g8)+8)
if g9<=0{goto x
}
*_i64(a,uint32(b)+112)=al
Fn24491(m,l1,l0,8567232,b+112)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
x:Fn24764(m,l1,3,al,D)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
goto e
bm:cn= *_i32(a,uint32(c)+16)
if cn!=0{goto bn
}
bo:co= *_i32(a,uint32(c)+32)
if co==0{goto e
}
gT= *_i32(a,uint32(c)+36)
gU=int32(*_i8(a,uint32(co)+16))
gV= *_i32(a,uint32(c)+40)
gW= *_i32(a,uint32(c)+44)
gX=Fn25242(m,l1,gT,gU,gV,gW)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
if gX==0{goto e
}
bp:h2= *_i64(a,uint32(D))
h3= *_i64(a,uint32(n))
aT=h2-h3
if 9223372036854774<aT{goto bq
}
if aT< -9223372036854774{goto br
}
gZ= *_i32(a,uint32(D)+8)
g0= *_i32(a,uint32(n)+8)
g1=base.I32_div_s(gZ-g0,int32(1000))
aU=base.I64_extend_i32_s(g1)+aT*1000
O:g2= *_i32(a,uint32(l1)+1072)
cp=g2&1073741824
h4= *_i64(a,uint32(c)+80)
aV=h4-aU
if x<aV{goto bs
}
cT=aV
bt:cU=0
if cU<aV{goto bu
}
al=cU
bv:if al<=0{goto bw
}
goto bj
g:gB=int32(*_i8(a,uint32(l0)+16))
cd= *_i32(a,uint32(o)+168)
if cd!=0{g=cd
goto m
}
ce= *_i32(a,uint32(o)+180)
if ce!=0{g=ce
goto m
}
if gB==1{goto bx
}
cg= *_i32(a,uint32(o)+16)
if cg!=0{g=cg
goto m
}
ch=12
by:gC= *_i32(a,uint32(ch+o))
g=gC
m:ci=2
L= *_i32(a,uint32(o)+12)
if L==0{p=ci
goto b
}
if g==0{p=ci
goto b
}
cj= *_i32(a,uint32(o)+168)
if cj==0{goto bz
}
u=cj
bA:ai=0
*_u8(a,uint32(b)+272)=uint8(ai)
if g==L{goto bB
}
if g==0{aj=ai
goto y
}
if L==0{aj=ai
goto y
}
gE= *_i32(a,uint32(g))
gF= *_i32(a,uint32(L))
if gE!=gF{aj=ai
goto y
}
gG=Fn24799(m,g,L)
a=m.M
aj=gG
y:ck=aj
bC:if ck!=0{goto l
}
aH=0
if g==u{goto bD
}
if g==0{ak=aH
goto z
}
if u==0{ak=aH
goto z
}
gH= *_i32(a,uint32(g))
gI= *_i32(a,uint32(u))
if gH!=gI{ak=aH
goto z
}
gJ=Fn24799(m,g,u)
a=m.M
ak=gJ
z:cl=ak
bE:if cl!=0{goto l
}
cm= *_i32(a,uint32(g)+4)
gK=int32(*_u8(a,uint32(g)+22))
if gK&1==0{goto bi
}
*_i32(a,uint32(b)+64)=cm
gL=Fn24725(m,b+272,160,8609676,b- -64)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
goto l
d:D=l1+1096
Fn25425(m,D)
a=m.M
aN=0
K= *_i32(a,uint32(l1)+16)
if K==0{goto P
}
cF= *_i64(a,uint32(K)+224)
if 0<cF{goto Q
}
gw= *_i32(a,uint32(K)+232)
if gw<=0{goto P
}
if cF!=0{goto Q
}
x=0
n:if 0<=x{goto bm
}
cb=l1+1096
Fn25425(m,cb)
a=m.M
switch int32(1){case 0:cc=1360
goto R
case 1:goto bF
default:cS=0
}
bG: *_i64(a,uint32(b)+80)=cS
Fn24486(m,l1,8570382,b+80)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
t=28
goto g
ap:ap=0
f=a6
aq=j
ar=ap
as=ap
at=ap
bH:dm=int32(*_u8(a,uint32(f)+184))
a7=dm&1
*_u8(a,uint32(l2))=uint8(a7)
au= *_i32(a,uint32(f)+168)
if au!=0{E=au
goto A
}
if a7!=0{E=au
goto A
}
dn= *_i32(a,uint32(f)+160)
av=Fn24311(m,dn,l1,l2)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
*_i32(a,uint32(f)+168)=av
switch av{case 0:goto bI
default:case 8:goto bJ
}
bK:a8=f+160
du= *_i32(a,uint32(a8))
if du==0{E=av
goto A
}
Fn24299(m,a8,l1)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw= *_i32(a,uint32(f)+168)
E=dw
A: *_i32(a,uint32(f)+168)=E
if E!=0{goto bL
}
bM:dx=int32(*_u8(a,uint32(l2)))
if dx==1{goto bN
}
S=as+1
r=at
bO:bd= *_i32(a,uint32(aq))
be= *_i32(a,uint32(bd))
if be!=0{f=be
aq=bd
ar=ar+1
as=S
at=r
goto bH
}
dN= *_i32(a,uint32(j))
if dN==0{goto o
}
dO=int32(*_u8(a,uint32(l1)+1075))
if dO&64==0{goto o
}
bf= *_i32(a,uint32(l1)+2064)
if bf!=0{goto bP
}
bQ:dQ= *_i32(a,uint32(l0))
dR= *_i32(a,uint32(dQ)+8)
if dR<=0{goto o
}
*_i32(a,uint32(b)+244)=r
*_i32(a,uint32(b)+240)=S
Fn24491(m,l1,l0,8877232,b+240)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
o:s=l1+1096
Fn25425(m,s)
a=m.M
if S==0{goto bR
}
bg= *_i32(a,uint32(c)+16)
if bg!=0{goto bS
}
bT:bh= *_i32(a,uint32(c)+32)
if bh==0{goto d
}
dZ= *_i32(a,uint32(c)+36)
d0=int32(*_i8(a,uint32(bh)+16))
d1= *_i32(a,uint32(c)+40)
d2= *_i32(a,uint32(c)+44)
d3=Fn25242(m,l1,dZ,d0,d1,d2)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d3==0{goto d
}
bU:hP= *_i64(a,uint32(s))
hQ= *_i64(a,uint32(n))
aI=hP-hQ
if 9223372036854774<aI{goto bV
}
if aI< -9223372036854774{goto bW
}
d5= *_i32(a,uint32(s)+8)
d6= *_i32(a,uint32(n)+8)
d7=base.I32_div_s(d5-d6,int32(1000))
aJ=base.I64_extend_i32_s(d7)+aI*1000
S:hR= *_i64(a,uint32(c)+80)
if aJ<hR{goto d
}
F=0
d8=int32(*_u8(a,uint32(l1)+1075))
if d8&64==F{y=F
z=r
i=s
goto h
}
bi= *_i32(a,uint32(l1)+2064)
if bi!=0{goto bX
}
bY:ea= *_i32(a,uint32(l0))
eb= *_i32(a,uint32(ea)+8)
if eb<=0{y=F
z=r
i=s
goto h
}
Fn24491(m,l1,l0,8474640,0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
y=F
z=r
i=s
goto h
bL:dM=int32(*_u8(a,uint32(f)+184))
S=as
r=at+int32(uint32(dM)>>2)&1
goto bO
bJ:ds=int32(*_u8(a,uint32(f)+184))
dt=ds|4
*_u8(a,uint32(f)+184)=uint8(dt)
goto bK
bI:dp=int32(*_u8(a,uint32(l2)))
if dp==1{goto bZ
}
b0: *_i32(a,uint32(f)+168)=0
goto bM
bZ:dq=int32(*_u8(a,uint32(f)+184))
dr=dq|1
*_u8(a,uint32(f)+184)=uint8(dr)
goto b0
bN:dy=int32(*_u8(a,uint32(l1)+1075))
if dy&64==0{goto B
}
a9= *_i32(a,uint32(l1)+2064)
if a9!=0{goto b1
}
b2:dA= *_i32(a,uint32(l0))
dB= *_i32(a,uint32(dA)+8)
if dB<=0{goto B
}
*_i32(a,uint32(b)+224)=ar
Fn24491(m,l1,l0,8784742,b+224)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
B: *_i32(a,uint32(c)+12)=f
dD= *_i32(a,uint32(f))
*_i32(a,uint32(aq))=dD
ba=0
*_i32(a,uint32(f))=ba
bb= *_i32(a,uint32(c)+8)
if bb==ba{goto e
}
q=bb
b3:dE= *_i32(a,uint32(q))
*_i32(a,uint32(j))=dE
dF= *_i32(a,uint32(q)+160)
if dF!=0{goto b4
}
b5:Fn24796(m,q+4)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn24796(m,q+8)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
Fn24796(m,q+12)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[dK].(func(*base.Module,int32))(m,q)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bc= *_i32(a,uint32(j))
if bc!=0{q=bc
goto b3
}
goto e
b1:dz= *_i32(a,uint32(a9)+4)
if dz<=0{goto B
}
goto b2
b4:Fn24299(m,q+160,l1)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto b5
bP:dP= *_i32(a,uint32(bf)+4)
if dP<=0{goto o
}
goto bQ
bR:y=a5
z=r
i=s
goto h
bS:dT= *_i32(a,uint32(c)+20)
dU=int32(*_i8(a,uint32(bg)+16))
dV= *_i32(a,uint32(c)+24)
dW= *_i32(a,uint32(c)+28)
dX=Fn25242(m,l1,dT,dU,dV,dW)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if dX!=0{goto bU
}
goto bT
bV:aJ=9223372036854775807
goto S
bW:aJ=int64(-9223372036854775807-1)
goto S
bX:d9= *_i32(a,uint32(bi)+4)
if d9<=0{y=F
z=r
i=s
goto h
}
goto bY
aq:ee= *_i32(a,uint32(bk)+4)
if ee<=0{goto s
}
goto ar
b6:if z!=0{goto b7
}
if y&1==0{goto d
}
gk=int32(*_u8(a,uint32(l1)+1075))
if gk&64==0{goto C
}
b5= *_i32(a,uint32(l1)+2064)
if b5!=0{goto b8
}
b9:gm= *_i32(a,uint32(l0))
gn= *_i32(a,uint32(gm)+8)
if gn<=0{goto C
}
Fn24491(m,l1,l0,8399834,0)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
C:b6= *_i32(a,uint32(j))
if b6==0{goto ca
}
ag=b6
b7=7
cb:gq=int32(*_u8(a,uint32(l1)+1075))
if gq&64==0{goto D
}
b8= *_i32(a,uint32(l1)+2064)
if b8!=0{goto cc
}
cd:gs= *_i32(a,uint32(l0))
gt= *_i32(a,uint32(gs)+8)
if gt<=0{goto D
}
gu= *_i32(a,uint32(ag)+168)
*_i32(a,uint32(b)+132)=gu
*_i32(a,uint32(b)+128)=0
Fn24491(m,l1,l0,9092213,b+128)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
D:b9= *_i32(a,uint32(ag)+168)
if b9!=0{goto ce
}
ah=b7
cf:ca= *_i32(a,uint32(ag))
if ca!=0{ag=ca
b7=ah
goto cb
}
if ah!=0{t=ah
goto g
}
goto d
L:ax=0
br= *_i32(a,uint32(c)+16)
if br==ax{H=ax
goto T
}
eD= *_i32(a,uint32(c)+20)
eE=int32(*_i8(a,uint32(br)+16))
eF= *_i32(a,uint32(c)+24)
eG= *_i32(a,uint32(c)+28)
bs=Fn25242(m,l1,eD,eE,eF,eG)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if bs==0{H=ax
goto T
}
eI= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=eI+1
H=bs
T:eJ= *_i32(a,uint32(c)+24)
eK=int32(*_u8(a,uint32(l1)+1075))
if eK&64==0{goto E
}
bt= *_i32(a,uint32(l1)+2064)
if bt!=0{goto cg
}
ch:eM= *_i32(a,uint32(l0))
eN= *_i32(a,uint32(eM)+8)
if eN<=0{goto E
}
if H!=0{goto ci
}
bu=8926596
cj: *_i32(a,uint32(b)+192)=bu
Fn24491(m,l1,l0,8622428,b+192)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
E:bv= *_i32(a,uint32(l1)+288)
if bv!=0{goto ck
}
cl:eQ= *_i32(a,uint32(l1)+2164)
*_i32(a,uint32(l1)+2164)=eQ& -17
if H==0{goto b6
}
T=H
U=eJ
goto ay
as:ex= *_i32(a,uint32(bo)+4)
if ex<=0{goto t
}
goto at
au:bp=9005561
goto av
aw:eB=0
*_u8(a,uint32(bq))=uint8(eB)
goto ax
cg:eL= *_i32(a,uint32(bt)+4)
if eL<=0{goto E
}
goto ch
ci:bu=9005561
goto cj
ck:eP=0
*_u8(a,uint32(bv))=uint8(eP)
goto cl
aA:eS=int32(*_u8(a,uint32(V)+184))
W=az+(eS^-1)&1
goto aB
aD:v=h
w=X
goto i
aE:v=h
w=X
goto i
aF:Fn24299(m,h+160,l1)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
goto aG
aH:e4= *_i32(a,uint32(bz)+4)
if e4<=0{v=A
w=Y
goto i
}
goto aI
aJ:bB=aA
goto aK
aL:bC=aA
goto aM
aN:bE=17
goto aO
aP:bF=bD
goto aQ
aR:if ab!=0{goto cm
}
cn:aB=0
goto aS
cm:e9= *_i32(a,uint32(T)+24)
base.MemoryCopy(m,b+288,e9,ab)
goto cn
aT:B=27
ad=0
goto u
aU:aD=0
if aC==aD{goto co
}
fp=int32(*_u8(a,uint32(l0)+16))
fq= *_i32(a,uint32(l0)+12)
ac=aC
cp: *_u8(a,uint32(ac)+16)=uint8(fp)
*_i32(a,uint32(ac)+12)=fq
bO= *_i32(a,uint32(ac)+4)
if bO!=0{ac=bO
goto cp
}
B=aD
ad=e
goto u
co:B=aD
ad=e
goto u
aV:Fn24299(m,bM,l1)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
goto aW
aX:fy= *_i32(a,uint32(bP)+4)
if fy<=0{goto v
}
goto aY
aZ:bQ=9396730
goto a0
a1:bR=8451282
goto a2
b7:hU= *_i64(a,uint32(i))
hV= *_i64(a,uint32(n))
aK=hU-hV
if 9223372036854774<aK{goto cq
}
if aK< -9223372036854774{goto cr
}
fD= *_i32(a,uint32(i)+8)
fE= *_i32(a,uint32(n)+8)
fF=base.I32_div_s(fD-fE,int32(1000))
aL=base.I64_extend_i32_s(fF)+aK*1000
U:fG= *_i32(a,uint32(l1)+1072)
bT=fG&1073741824
hW= *_i64(a,uint32(c)+80)
aM=hW-aL
if aM<=0{goto cs
}
if bT==0{goto V
}
b4= *_i32(a,uint32(l1)+2064)
if b4!=0{goto ct
}
cu: *_i64(a,uint32(b)+160)=aM
Fn24489(m,l1,8567270,b+160)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
V:Fn24764(m,l1,3,aM,i)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
goto d
cq:aL=9223372036854775807
goto U
cr:aL=int64(-9223372036854775807-1)
goto U
cs:if bT==0{goto F
}
bU= *_i32(a,uint32(l1)+2064)
if bU!=0{goto cv
}
cw:fI= *_i32(a,uint32(l0))
fJ= *_i32(a,uint32(fI)+8)
if fJ<=0{goto F
}
Fn24491(m,l1,l0,8927409,0)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
F:bV=j
bW= -1
cx:d= *_i32(a,uint32(bV))
if d==0{goto d
}
bX=bW+1
fL=int32(*_u8(a,uint32(d)+184))
if fL&4==0{bV=d
bW=bX
goto cx
}
fM=m.G0
I=fM-16
m.G0=I
J=d+160
fN= *_i32(a,uint32(d)+160)
if fN!=0{goto cy
}
cz:fP=int32(*_u8(a,uint32(d)+184))
fQ=fP&250
*_u8(a,uint32(d)+184)=uint8(fQ)
bY=0
*_i32(a,uint32(d)+168)=bY
*_i32(a,uint32(d)+160)=bY
fR= *_i32(a,uint32(d)+4)
fS= *_i32(a,uint32(d)+8)
fT=int32(*_u8(a,uint32(d)+176))
fU= *_i32(a,uint32(l0)+12)
fV= *_i32(a,uint32(d)+12)
fW=int32(*_u8(a,uint32(d)+177))
fX= *_i32(a,uint32(d)+164)
ae=m.T0[fX].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,J,l1,fR,fS,fT,fU,d+16,fV,fW)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if ae==0{goto cA
}
cB:m.G0=I+16
gc=int32(*_u8(a,uint32(l1)+1075))
if gc&64==0{goto G
}
b3= *_i32(a,uint32(l1)+2064)
if b3!=0{goto cC
}
cD:ge= *_i32(a,uint32(l0))
gf= *_i32(a,uint32(ge)+8)
if gf<=0{goto G
}
*_i32(a,uint32(b)+148)=ae
*_i32(a,uint32(b)+144)=bX
Fn24491(m,l1,l0,9103718,b+144)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
G:if ae!=0{t=ae
goto g
}
hX= *_i64(a,uint32(i)+8)
*_i64(a,uint32(n)+8)=hX
hY= *_i64(a,uint32(i))
*_i64(a,uint32(n))=hY
goto f
cv:fH= *_i32(a,uint32(bU)+4)
if fH<=0{goto F
}
goto cw
cy:Fn24299(m,J,l1)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
goto cz
cA:bZ= *_i32(a,uint32(J))
if bZ!=0{goto cE
}
cF:f1=int32(*_u8(a,uint32(d)+184))
b1=f1&1
*_u8(a,uint32(I)+15)=uint8(b1)
aF= *_i32(a,uint32(d)+168)
if aF!=0{C=aF
goto j
}
if b1!=0{C=aF
goto j
}
f2= *_i32(a,uint32(d)+160)
aG=Fn24311(m,f2,l1,I+15)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
*_i32(a,uint32(d)+168)=aG
switch aG{case 0:goto cG
default:case 8:goto cH
}
cI:f9= *_i32(a,uint32(J))
if f9==0{C=aG
goto j
}
Fn24299(m,J,l1)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
gb= *_i32(a,uint32(d)+168)
C=gb
j: *_i32(a,uint32(d)+168)=C
goto cB
cE:fZ=int32(*_u8(a,uint32(l0)+16))
f0= *_i32(a,uint32(l0)+12)
af=bZ
cJ: *_u8(a,uint32(af)+16)=uint8(fZ)
*_i32(a,uint32(af)+12)=f0
b0= *_i32(a,uint32(af)+4)
if b0!=0{af=b0
goto cJ
}
goto cF
cH:f7=int32(*_u8(a,uint32(d)+184))
f8=f7|4
*_u8(a,uint32(d)+184)=uint8(f8)
goto cI
cG:b2=0
f4=int32(*_u8(a,uint32(I)+15))
if f4!=1{C=b2
goto j
}
f5=int32(*_u8(a,uint32(d)+184))
f6=f5|1
*_u8(a,uint32(d)+184)=uint8(f6)
C=b2
goto j
cC:gd= *_i32(a,uint32(b3)+4)
if gd<=0{goto G
}
goto cD
ct:gh= *_i32(a,uint32(b4)+4)
if gh<=0{goto V
}
goto cu
b8:gl= *_i32(a,uint32(b5)+4)
if gl<=0{goto C
}
goto b9
ca:t=7
goto g
cc:gr= *_i32(a,uint32(b8)+4)
if gr<=0{goto D
}
goto cd
ce:ah=b9
goto cf
H:x=aS
goto n
P:gy= *_i32(a,uint32(l1)+8)
if 7<=uint32(gy){goto cK
}
cJ=0
cK= *_i64(a,uint32(l1)+960)
if cK<=cJ{goto cL
}
aP=cK
cM:cL=Fn24820(m,l1,D,2)
a=m.M
if aP==cL{goto cN
}
aQ=aP-cL
cO:cM= *_i64(a,uint32(l1)+952)
if cM==0{N=cJ
O=aQ
goto cP
}
cN=aQ
aR=cM
cQ:cO=Fn24820(m,l1,D,1)
a=m.M
if cO==aR{goto cR
}
cP=aR-cO
cS:N=cP
O=cN
cP:if O==0{goto cT
}
if O<N{goto cU
}
cQ=N
cV:if N==0{goto cW
}
cR=cQ
cX:aS=cR
goto H
Q:aO= *_i64(a,uint32(K)+256)
if aO<=0{aS=aN
goto H
}
gx=Fn24802(m,l1)
a=m.M
cG=Fn25426(m,gx,K+224)
a=m.M
if aO==cG{goto cY
}
cH=aO-cG
cZ:x=cH
goto n
cY:cH= -1
goto cZ
cK:cI= *_i64(a,uint32(l1)+952)
if cI==0{goto c0
}
gz=int32(*_u8(a,uint32(l1)+1072))
if gz&1==0{cN=aN
aR=cI
goto cQ
}
aS=aN
goto H
c0:x=0
goto n
cL:aP=300000
goto cM
cN:aQ= -1
goto cO
cR:cP= -1
goto cS
cT:x=N
goto n
cU:cQ=O
goto cV
cW:cR=O
goto cX
R:hZ=Fn25427(m,cb,l1+1112)
a=m.M
h0= *_i64(a,uint32(l1+cc))
h1=base.I64_div_s(hZ-h0,int64(1000))
cS=h1
goto bG
bF:cc=1368
goto R
bx:cf= *_i32(a,uint32(o)+24)
if cf!=0{g=cf
goto m
}
ch=20
goto by
bz:gD= *_i32(a,uint32(o)+180)
u=gD
goto bA
bB:ck=1
goto bC
bD:cl=1
goto bE
bn:gN= *_i32(a,uint32(c)+20)
gO=int32(*_i8(a,uint32(cn)+16))
gP= *_i32(a,uint32(c)+24)
gQ= *_i32(a,uint32(c)+28)
gR=Fn25242(m,l1,gN,gO,gP,gQ)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
if gR!=0{goto bp
}
goto bo
bq:aU=9223372036854775807
goto O
br:aU=int64(-9223372036854775807-1)
goto O
bs:cT=x
goto bt
bu:al=cT
goto bv
bw:if cp==0{goto f
}
cq= *_i32(a,uint32(l1)+2064)
if cq!=0{goto c1
}
c2:g4= *_i32(a,uint32(l0))
g5= *_i32(a,uint32(g4)+8)
if g5<=0{goto f
}
Fn24491(m,l1,l0,8891437,0)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
goto f
c1:g3= *_i32(a,uint32(cq)+4)
if g3<=0{goto f
}
goto c2
bk:g7= *_i32(a,uint32(cr)+4)
if g7<=0{goto x
}
goto bl
a8:ct=9603540
goto a9
ba:hh= *_i32(a,uint32(u)+4)
cv=hh
cw=9718121
goto bb
N:h5=Fn25427(m,cx,l1+1112)
a=m.M
h6= *_i64(a,uint32(l1+cy))
h7=base.I64_div_s(h5-h6,int64(1000))
cV=h7
goto bd
bc:cy=1368
goto N
be:hi= *_i32(a,uint32(t<<2)+uint32(_consts[35]))
cz=hi
goto bf
bg:cA=28
goto bh
ag:Fn24812(m,l1,6)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
goto ah
ai:hw= *_i32(a,uint32(cC)+4)
if hw<=0{goto c
}
goto aj
ak:hD= *_i32(a,uint32(cD)+4)
if hD<=0{goto c
}
goto al
am:hM=0
*_u8(a,uint32(cE))=uint8(hM)
goto an
}
func Fn24432(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var C,iV,b,iW,ej,ek,iX,el,s,f,t,A,B,u,v,w int32
var x,em,aU,cm,aV,en,Y,eo,iY,aW,cn,ep,eq,er,es,iZ int32
var aX,et,eu,ev,i0,co,ew,cp,ex,ey,ez,eA,i1,eB,eC,aY int32
var cq,aZ,eD,Z,eE,i2,a0,cr,eF,eG,eH,eI,i3,a1,eJ,eK int32
var eL,au,cs,eM,ct,eN,eO,a2,i4,eP,i5,i6,i7,eQ,i8,i9 int32
var ja,eR,jb,jc,av,eS,cu,aa,cv,aw,eT,cw,eU,eV,a3,a4 int32
var eW,eX,jd,eY,cx,ab,cy,ax,eZ,cz,e0,e1,a5,a6,e2,e3 int32
var je,e4,jf,jg,e5,e6,e7,jh,ji,jj,e8,jk,jl,jm,jn,e9 int32
var jo,jp,fa,fb,fc,jq,jr,js,fd,jt,ju,fe,ff,fg,jv,jw int32
var jx,fh,jy,jz,fi,fj,fk,jA,jB,jC,fl,fm,fn,jD,a7,fo int32
var fp,jE,jF,jG,V,a8,cA,fq,cB,cC,cD,cE,fr,jH,jI,jJ int32
var fs,cF,cG,a9,ft,cH,cI,cJ,jK,jL,jM,ba,fu,fv,F,jN int32
var bb,fw,jO,jP,fx,cK,bc,fy,fz,cL,ac,cM,ay,fA,cN,fB int32
var fC,bd,be,fD,fE,jQ,fF,jR,cO,K,bf,ad,bg,cP,cQ,cR int32
var fG,jS,jT,jU,fH,cS,cT,bh,fI,bi,bj,bk,jV,jW,jX,fJ int32
var bl,jY,jZ,j0,fK,fL,j1,bm,fM,j2,j3,fN,fO,fP,fQ,fR int32
var fS,j4,j5,j6,fT,j7,cU,j8,fU,fV,fW,fX,fY,fZ,bn,f0 int32
var f1,cV,f2,j9,az,ka,f3,f4,f5,kb,kc,kd,f6,aA,ke,f7 int32
var kf,kg,kh,ki,aB,kj,f8,f9,ga,kk,kl,km,gb,kn,ko,kp int32
var g,h,i,j,n,o,k,p,q,gc,gd,kq,ge,gf,kr,aC int32
var ae,gg,ks,kt,gh,ku,cW,gi,gj,cX,af,cY,aD,gk,cZ,gl int32
var gm,bo,bp,gn,gp,kv,kw,c0,kx,gq,c,c1,ky,kz,L,c2 int32
var kA,kB,c3,c4,gr,kC,gs,gt,gu,c5,c6,kD,c7,gv,bq,d int32
var gw,kE,kF,gx,gy,gz,gA,gB,kG,gC,gD,c8,ag,c9,aE,gE int32
var da,gF,gG,br,bs,gH,gI,kH,gJ,gK,db,ah,dc,aF,gL,dd int32
var gM,gN,bt,bu,gO,gP,kI,gQ,gR,gS,de,kJ,gT,gU,kK,df int32
var gV,bv,kL,kM,kN,kO,gW,kP,kQ,dg,kR,gX,kS,kT,aG,kU int32
var kV,bw,bx,dh,di,dj,gY,kW,kX,kY,gZ,dk,dl,by,g0,bz int32
var bA,bB,kZ,k0,k1,g1,bC,k2,k3,g2,g3,g4,g5,g6,g7,bD int32
var g8,g9,dm,ha,ai,k4,hb,dn,aj,do,aH,hc,dp,hd,he,bE int32
var bF,hf,hg,k5,k6,hh,dq,ak,dr,aI,hi,ds,hj,hk,bG,bH int32
var hl,hm,k7,k8,hn,k9,bI,bJ,dt,du,dv,ho,la,lb,lc,hp int32
var dw,dx,bK,hq,bL,bM,bN,ld,le,lf,hr,bO,lg,bP,bQ,N int32
var hs,ht,G,lh,hu,li,hv,hw,dy,hx,dz,hy,hz,hA,hB,dA int32
var hC,dB,dC,hD,bR,aJ,hE,hF,dD,lj,hG,hH,lk,hI,dE,bS int32
var ll,lm,ln,lo,hJ,lp,lq,dF,hK,lr,ls,hL,lt,lu,hM,lv int32
var lw,hN,e,l,al,aK,dG,lx,ly,hO,lz,hP,hQ,lA,lB,O int32
var aL,lC,bT,hR,hS,hT,bU,bV,dH,dI,hU,lD,lE,hV,hW,lF int32
var dJ,hX,hY,hZ,aM,dK,am,I,lG,lH,lI,bW,an,P,dL,ao int32
var bX,dM,dN,dO,h0,lJ,lK,lL,h1,dP,dQ,bY,h2,bZ,b0,b1 int32
var lM,lN,lO,h3,b2,lP,aN,Q,h4,dR,ap,b3,dS,dT,dU,h5 int32
var lQ,lR,lS,h6,dV,dW,b4,h7,b5,b6,b7,lT,lU,lV,h8,b8 int32
var lW,W,dX,lX,lY,lZ,h9,ia,l6,dY,l7,dZ,ib,ic,d0,aq int32
var d1,aO,id,d2,ie,ig,b9,ca,ih,ii,l8,ij,aP,l9,ik,ma int32
var mb,mc,md,me,mf,mg,ar,aQ,il,d3,d4,im,mh,mi,mj,in int32
var io,ip,iq,mk,d5,ml,mm,ir,aR,aS,as,cb,cc,d6,d7,mn int32
var is,it,mo,mp,E,H,iu,at,mq,mr,ms,mt,mu,mv,mw,mx int32
var my,mz,mA,mB,mC,mD,mE,mF,cd,r,mG,R,aT,mH,ce,iv int32
var iw,ix,cf,cg,d8,d9,iy,mI,mJ,iz,iA,mK,ea,iB,J,iC int32
var ch,eb,iD,mL,iE,mM,mN,mO,iF,mP,iG,mQ,mR,ec,mS,mT int32
var D,mU,mV,mW,mX,mY,mZ,m0,m1,m2,m3,m4,m5,ci int32
var S,y,iH,ed,iI,m6,iJ,iK,m7,m8,X,ee,ef,iL,T,iM int64
var m9,cj,na,iN,iO,iP,ck,iQ,nb,nc,nd,eg,U,iR,ne,z int64
var cl,iS,eh,iT,nf,iU,ng,nh,ni,nj,ei,nk int64
_,_,_=ka,kj,ky
C=0
iV=m.G0
b=iV-272
m.G0=b
iW=int32(*_u8(a,uint32(l0)+276))
if 49<uint32(iW){ci=C
goto n
}
S=0
*_i64(a,uint32(b)+136)=S
*_i64(a,uint32(b)+128)=S
*_i64(a,uint32(b)+120)=S
*_i64(a,uint32(b)+112)=S
*_i64(a,uint32(b)+104)=S
*_i64(a,uint32(b)+96)=S
*_i64(a,uint32(b)+88)=S
*_i64(a,uint32(b)+80)=S
ej=l5&4
ek=l5&1
if ek!=0{goto aE
}
gi=9155305
gj=int32(*_u8(a,uint32(l2)))
if gj==0{goto aF
}
cX=l2+1
af=gi
cY=9
aD=gj
aG:gk=int32(*_u8(a,uint32(af)))
if aD!=gk{bo=af
bp=aD
goto o
}
if gk==0{bo=af
bp=aD
goto o
}
if cY==0{bo=af
bp=aD
goto o
}
cZ=1
gl=af+cZ
gm=int32(*_u8(a,uint32(cX)))
if gm!=0{cX=cX+cZ
af=gl
cY=cY-cZ
aD=gm
goto aG
}
bo=gl
bp=0
o:gn=bo
gp=bp
aH:kv=int32(*_u8(a,uint32(gn)))
if gp-kv==0{goto aI
}
c0=l2
aJ:kx=int32(*_u8(a,uint32(c0)))
if kx==35{e=C
l=C
goto c
}
gq=b+128
c=c0
c1=C
aK: *_i32(a,uint32(b)+176)=c
ky=9836295
kz=m.G0
L=kz-32
m.G0=L
c2=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
if c2!=0{goto aL
}
aM:kB=Fn37989(m,c,base.I32_extend8_s(c2))
a=m.M
bq=kB
p:m.G0=L+32
d=bq-c
gw=c+d
kE=int32(*_u8(a,uint32(gw)))
switch c1{case 0:goto aN
case 1:goto aO
case 2:goto aP
case 3:aG=c
goto R
case 4:goto aQ
case 5:goto aR
case 6:goto aS
default:N=c1
}
h:hs=N+1
if kE&255==9{goto aT
}
aU:G=0
switch hs-6{case 0:goto aV
case 1:goto S
default:e=G
l=G
}
c:if l==0{D=e
goto e
}
if e!=0{D=e
goto e
}
al=0
aK=int32(*_u8(a,uint32(b)+140))
if aK&18==16{D=al
goto e
}
if aK&32!=0{goto aW
}
aX:hO=int32(*_u8(a,uint32(l1)+1024))
if hO&3==2{goto aY
}
aZ:lz= *_i32(a,uint32(l1)+1020)
hP=lz+1
*_i32(a,uint32(l1)+1020)=hP
*_i32(a,uint32(b)+136)=hP
hQ=2
lA=hO<<(uint(hQ)%32)&4|aK&251
*_u8(a,uint32(b)+140)=uint8(lA)
if l5&hQ==0{goto a0
}
a1:O= *_i32(a,uint32(b)+124)
aL=0
if O==aL{dJ=aL
goto T
}
lC=Fn25265(m,O)
a=m.M
if lC!=0{dJ=aL
goto T
}
bT=Fn37997(m,O)
a=m.M
hR=Fn24429(m,O,46,bT)
a=m.M
if hR==0{bU=bT
bV=aL
goto U
}
hS=Fn24429(m,O,46,hR-O)
a=m.M
if hS==0{bU=bT
bV=aL
goto U
}
hT=hS+1
bU=O+bT-hT
bV=hT
U:if bU==0{goto a2
}
if bV!=0{goto a3
}
dH=O
a4:dI=dH
hU=5381
a5:lD=int32(*_u8(a,uint32(dI)))
lE=int32(*_i8(a,uint32(lD)+uint32(_consts[37])))
hV=lE^hU*33
hW=dI+1
if uint32(hW)<uint32(dH+bU){dI=hW
hU=hV
goto a5
}
lF=base.I32_rem_u_s(hV,int32(63))
dJ=lF
T:hX=dJ
a6:hY= *_i32(a,uint32(l1+hX<<4))
if hY==0{goto a7
}
hZ=0
aM=hY
dK=hZ
am=hZ
a8:I= *_i32(a,uint32(aM)+4)
lG= *_i32(a,uint32(I)+32)
lH= *_i32(a,uint32(b)+112)
lI=Fn37990(m,lG,lH)
a=m.M
if lI!=0{goto f
}
bW= *_i32(a,uint32(b)+124)
an= *_i32(a,uint32(I)+44)
if an!=0{goto a9
}
if bW!=0{goto f
}
j:W= *_i32(a,uint32(I)+40)
if W==0{goto f
}
dX= *_i32(a,uint32(b)+120)
if dX==0{goto f
}
lX=int32(*_u8(a,uint32(I)+60))
if lX&2==0{goto f
}
if l5&4!=0{goto f
}
lY=int32(*_u8(a,uint32(b)+140))
if lY&2!=0{goto f
}
lZ=int32(*_u8(a,uint32(W)))
if lZ==0{goto V
}
h9=47
ia=Fn37989(m,W+1,h9)
a=m.M
l6=int32(*_u8(a,uint32(ia)))
if l6==h9{goto ba
}
dY=0
bb:if dY==0{goto V
}
dZ=dY-W
bc:if dZ==0{goto bd
}
ib=int32(*_u8(a,uint32(W)))
if ib==0{goto be
}
ic=1
d0=W+ic
aq=dX
d1=dZ-ic
aO=ib
bf:id=int32(*_u8(a,uint32(aq)))
if aO!=id{b9=aq
ca=aO
goto q
}
if id==0{b9=aq
ca=aO
goto q
}
if d1==0{b9=aq
ca=aO
goto q
}
d2=1
ie=aq+d2
ig=int32(*_u8(a,uint32(d0)))
if ig!=0{d0=d0+d2
aq=ie
d1=d1-d2
aO=ig
goto bf
}
b9=ie
ca=0
q:ih=b9
ii=ca
bg:l8=int32(*_u8(a,uint32(ih)))
ij=ii-l8
bh:if ij!=0{goto f
}
aP=0
if l0==aP{D=aP
goto e
}
l9=int32(*_u8(a,uint32(l0)+1075))
if l9&64==0{D=aP
goto e
}
ik= *_i32(a,uint32(l0)+2064)
if ik!=0{goto bi
}
bj:mb= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+32)=mb
mc= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+36)=mc
Fn24489(m,l0,8957554,b+32)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
D=aP
e:mU= *_i32(a,uint32(b)+124)
mV= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[mV].(func(*base.Module,int32))(m,mU)
a=m.M
mW=m.ExcPending
if mW!=0{goto a
}
mX= *_i32(a,uint32(b)+120)
mY= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[mY].(func(*base.Module,int32))(m,mX)
a=m.M
mZ=m.ExcPending
if mZ!=0{goto a
}
m0= *_i32(a,uint32(b)+112)
m1= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[m1].(func(*base.Module,int32))(m,m0)
a=m.M
m2=m.ExcPending
if m2!=0{goto a
}
m3= *_i32(a,uint32(b)+116)
m4= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[m4].(func(*base.Module,int32))(m,m3)
a=m.M
m5=m.ExcPending
if m5!=0{goto a
}
ci=D
n:m.G0=b+272
return ci
b:hN=0
e=hN
l=hN
goto c
W:if l0==0{goto b
}
lu=int32(*_u8(a,uint32(l0)+1075))
if lu&64==0{goto b
}
hM= *_i32(a,uint32(l0)+2064)
if hM!=0{goto bk
}
bl:Fn24489(m,l0,9053447,0)
a=m.M
lw=m.ExcPending
if lw!=0{goto a
}
goto b
r:if j!=0{goto bm
}
if g==0{goto X
}
ls= *(*int32)(unsafe.Add(a,_consts[38]))
hL=m.T0[ls].(func(*base.Module,int32)int32)(m,g)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
*_i32(a,uint32(b)+124)=hL
if hL==0{e=aC
l=ae
goto c
}
X:e=0
l=1
goto c
Y: *_i32(a,uint32(b)+120)=dF
if dF==0{e=aC
l=ae
goto c
}
goto r
bn:if bS!=1{goto bo
}
hJ=1
bp:lp=Fn25405(m,dE,hJ)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
dF=lp
goto Y
k:ll= *(*int32)(unsafe.Add(a,_consts[38]))
lm=m.T0[ll].(func(*base.Module,int32)int32)(m,9440401)
a=m.M
ln=m.ExcPending
if ln!=0{goto a
}
dF=lm
goto Y
Z:hE=int32(*_u8(a,uint32(bR)))
if hE!=34{goto bq
}
hF=aJ-1
if hF==0{goto k
}
dD=bR+1
lj=int32(*_u8(a,uint32(dD+aJ-2)))
if lj==34{goto br
}
hH=hF
bs:lk=int32(*_u8(a,uint32(dD)))
hI=lk
dE=dD
bS=hH
bt:if hI&255==47{goto bn
}
goto k
aE: *_i32(a,uint32(b)+164)=l2
iX=Fn37997(m,l2)
a=m.M
if 5000<uint32(iX){e=C
l=C
goto c
}
el=b+128
s=l3
y=0
f=C
t=C
A=C
B=C
u=C
v=C
w=C
x=C
bu:em=b+164
aU=b+156
cm= *_i32(a,uint32(em))
aV=Fn37992(m,cm,9359017)
a=m.M
if aV!=0{goto bv
}
*_i32(a,uint32(aU))=0
*_i32(a,uint32(aU)+4)=aV
en=2
bw:if en!=0{g=s
z=y
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
}
Y=b+156
eo= *_i32(a,uint32(Y)+4)
if eo==0{goto s
}
iY= *_i32(a,uint32(Y))
aW=eo-1
cn=iY
bx:ep=int32(*_u8(a,uint32(cn)))
if base.B2i32(ep!=32)&base.B2i32(ep!=9)==0{goto by
}
iZ= *_i32(a,uint32(Y))
aX=aW
bz:et=int32(*_u8(a,uint32(aX+iZ)))
if base.B2i32(et!=32)&base.B2i32(et!=9)!=0{goto s
}
*_i32(a,uint32(Y)+4)=aX
eu=aX-1
if eu!= -1{aX=eu
goto bz
}
s:ev= *_i32(a,uint32(b)+160)
if ev==0{goto aa
}
i0= *_i32(a,uint32(b)+156)
co=i0
ew=ev
bA:cp=int32(*_u8(a,uint32(co)))
if cp==0{goto aa
}
if uint32(cp)<32{goto ab
}
if cp==127{goto ab
}
ex=1
ey=ew-ex
if ey!=0{co=co+ex
ew=ey
goto bA
}
aa:ez=b+164
eA= *_i32(a,uint32(ez))
i1=int32(*_u8(a,uint32(eA)))
if i1==61{goto bB
}
eB=5
bC:if eB!=0{goto bD
}
eC=b+164
aY=b+148
cq= *_i32(a,uint32(eC))
aZ=Fn37992(m,cq,9835945)
a=m.M
if aZ!=0{goto bE
}
*_i32(a,uint32(aY))=0
*_i32(a,uint32(aY)+4)=aZ
eD=2
bF:if eD==0{goto bG
}
bH:eL= *_i32(a,uint32(b)+148)
au= *_i32(a,uint32(b)+152)
if au==0{goto ac
}
cs=eL
eM=au
bI:ct=int32(*_u8(a,uint32(cs)))
if ct==0{goto ac
}
if uint32(ct)<32{goto ad
}
if ct==127{goto ad
}
eN=1
eO=eM-eN
if eO!=0{cs=cs+eN
eM=eO
goto bI
}
ac:if f!=0{goto bJ
}
a2= *_i32(a,uint32(b)+160)
if a2!=0{goto bK
}
goto W
bL:if h==0{goto b
}
gf=Fn25405(m,o,h)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
*_i32(a,uint32(b)+112)=gf
aC=27
ae=0
if gf==ae{e=aC
l=ae
goto c
}
gg=Fn25405(m,p,q)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
*_i32(a,uint32(b)+116)=gg
if gg==0{e=aC
l=ae
goto c
}
if i==0{goto bM
}
if k!=0{bR=k
aJ=i
goto Z
}
goto r
d:gc=b+164
gd= *_i32(a,uint32(gc))
kq=int32(*_u8(a,uint32(gd)))
if kq==59{goto bN
}
ge=5
bO:if ge==0{s=g
y=z
f=h
t=i
A=j
B=n
u=o
v=k
w=p
x=q
goto bu
}
goto bL
bv: *_i32(a,uint32(aU))=cm
*_i32(a,uint32(em))=aV+cm
*_i32(a,uint32(aU)+4)=aV
en=0
goto bw
by: *_i32(a,uint32(Y)+4)=aW
eq=1
er=cn+eq
*_i32(a,uint32(Y))=er
es=aW-eq
if es!= -1{aW=es
cn=er
goto bx
}
goto s
ae:g=s
z=y
h=a2
i=t
j=A
n=B
o=av
k=v
p=eL
q=au
goto d
bJ:fe=b+156
ff=8827907
fg=Fn37997(m,ff)
a=m.M
jv= *_i32(a,uint32(fe)+4)
if fg==jv{goto bP
}
fh=0
bQ:if fh!=0{goto bR
}
fi=b+156
fj=8749076
fk=Fn37997(m,fj)
a=m.M
jA= *_i32(a,uint32(fi)+4)
if fk==jA{goto bS
}
fl=0
bT:if fl==0{goto af
}
fm= *_i32(a,uint32(b)+152)
if fm==0{goto af
}
fn= *_i32(a,uint32(b)+148)
jD=int32(*_u8(a,uint32(fn)))
if jD==46{goto bU
}
V=fn
a8=fm
bV:if a8==9{goto bW
}
bX:fu=9362624
fv=Fn37982(m,V,46,a8)
a=m.M
if fv==0{F=fu
goto ag
}
if uint32(V+a8-fv)<2{F=fu
goto ag
}
bY:if s==0{goto bZ
}
F=s
ag:jN=m.G0
bb=jN-32
m.G0=bb
fw=1
jO=Fn25401(m,fw,F,bb+28)
a=m.M
if jO<=0{goto b0
}
fx=fw
b1:m.G0=bb+32
if fx!=0{goto b2
}
cO=Fn37997(m,F)
a=m.M
K= *_i32(a,uint32(b)+152)
if uint32(cO)<uint32(K){goto i
}
bf= *_i32(a,uint32(b)+148)
ad=F+cO-K
if bf==0{goto ah
}
if ad==0{goto ah
}
bg=int32(*_u8(a,uint32(bf)))
if K==0{goto b3
}
if bg==0{goto b4
}
cP=bf+1
cQ=ad
cR=K
fG=bg
b5:jS=int32(*_u8(a,uint32(fG)+uint32(_consts[37])))
jT=int32(*_u8(a,uint32(cQ)))
jU=int32(*_u8(a,uint32(jT)+uint32(_consts[37])))
if jS!=jU{goto b6
}
fH=1
cS=cQ+fH
cT=cR-fH
bh=int32(*_u8(a,uint32(cP)))
if bh==0{bi=cS
bj=bh
bk=cT
goto t
}
fI=1
if cR!=fI{cP=cP+fI
cQ=cS
cR=cT
fG=bh
goto b5
}
bi=cS
bj=bh
bk=cT
t:if bk==0{goto b7
}
jV=int32(*_u8(a,uint32(bj)+uint32(_consts[37])))
jW=int32(*_u8(a,uint32(bi)))
jX=int32(*_u8(a,uint32(jW)+uint32(_consts[37])))
bl=base.B2i32(jV==jX)
u:if bl==0{goto i
}
if cO!=K{goto b8
}
b9:jZ= *_i32(a,uint32(b)+148)
j0= *_i32(a,uint32(b)+152)
f8=F
f9=j0
ga=jZ
ca:kk=int32(*_u8(a,uint32(b)+140))
kl=kk|1
*_u8(a,uint32(b)+140)=uint8(kl)
g=f8
z=y
h=f
i=t
j=f9
n=ga
o=u
k=v
p=w
q=x
goto d
bD: *_i64(a,uint32(b+148))=0
if f==0{goto W
}
e5=b+156
e6=8912103
e7=Fn37997(m,e6)
a=m.M
jh= *_i32(a,uint32(e5)+4)
if e7==jh{goto cb
}
e8=0
cc:if e8!=0{goto cd
}
fa=b+156
fb=8407086
fc=Fn37997(m,fb)
a=m.M
jq= *_i32(a,uint32(fa)+4)
if fc==jq{goto ce
}
fd=0
cf:if fd==0{g=s
z=y
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
}
jt=int32(*_u8(a,uint32(b)+140))
ju=jt|8
*_u8(a,uint32(b)+140)=uint8(ju)
g=s
z=y
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
bK:if 4097<=uint32(a2+au){goto cg
}
av= *_i32(a,uint32(b)+156)
eS=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if eS==0{goto ch
}
cu=9510202
aa=av
cv=8
aw=eS
ci:eT=int32(*_u8(a,uint32(aa)))
if aw!=eT{a3=aa
a4=aw
goto v
}
if eT==0{a3=aa
a4=aw
goto v
}
if cv==0{a3=aa
a4=aw
goto v
}
cw=1
eU=aa+cw
eV=int32(*_u8(a,uint32(cu)))
if eV!=0{cu=cu+cw
aa=eU
cv=cv-cw
aw=eV
goto ci
}
a3=eU
a4=0
v:eW=a3
eX=a4
cj:jd=int32(*_u8(a,uint32(eW)))
if eX-jd!=0{goto ck
}
e4=16
cl:jf=int32(*_u8(a,uint32(b)+140))
jg=e4|jf
*_u8(a,uint32(b)+140)=uint8(jg)
goto ae
ad:if l0==0{goto b
}
i7=int32(*_u8(a,uint32(l0)+1075))
if i7&64==0{goto b
}
eQ= *_i32(a,uint32(l0)+2064)
if eQ!=0{goto cm
}
cn:Fn24489(m,l0,9053267,0)
a=m.M
i9=m.ExcPending
if i9!=0{goto a
}
goto b
ab:if l0==0{goto b
}
i4=int32(*_u8(a,uint32(l0)+1075))
if i4&64==0{goto b
}
eP= *_i32(a,uint32(l0)+2064)
if eP!=0{goto co
}
cp:Fn24489(m,l0,9053307,0)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
goto b
bB: *_i32(a,uint32(ez))=eA+1
eB=0
goto bC
bE: *_i32(a,uint32(aY))=cq
*_i32(a,uint32(eC))=aZ+cq
*_i32(a,uint32(aY)+4)=aZ
eD=0
goto bF
bG:Z=b+148
eE= *_i32(a,uint32(Z)+4)
if eE==0{goto w
}
i2= *_i32(a,uint32(Z))
a0=eE-1
cr=i2
cq:eF=int32(*_u8(a,uint32(cr)))
if base.B2i32(eF!=32)&base.B2i32(eF!=9)==0{goto cr
}
i3= *_i32(a,uint32(Z))
a1=a0
cs:eJ=int32(*_u8(a,uint32(a1+i3)))
if base.B2i32(eJ!=32)&base.B2i32(eJ!=9)!=0{goto w
}
*_i32(a,uint32(Z)+4)=a1
eK=a1-1
if eK!= -1{a1=eK
goto cs
}
w:goto bH
cr: *_i32(a,uint32(Z)+4)=a0
eG=1
eH=cr+eG
*_i32(a,uint32(Z))=eH
eI=a0-eG
if eI!= -1{a0=eI
cr=eH
goto cq
}
goto w
co:i5= *_i32(a,uint32(eP)+4)
if i5<=0{goto b
}
goto cp
a:return 0
cm:i8= *_i32(a,uint32(eQ)+4)
if i8<=0{goto b
}
goto cn
cg:if l0==0{goto b
}
ja=int32(*_u8(a,uint32(l0)+1075))
if ja&64==0{goto b
}
eR= *_i32(a,uint32(l0)+2064)
if eR!=0{goto ct
}
cu: *_i32(a,uint32(b)+52)=au
*_i32(a,uint32(b)+48)=a2
Fn24489(m,l0,8581727,b+48)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
goto b
ct:jb= *_i32(a,uint32(eR)+4)
if jb<=0{goto b
}
goto cu
ch:eW=av
eX=0
goto cj
ck:eY=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if eY==0{goto cv
}
cx=9510109
ab=av
cy=6
ax=eY
cw:eZ=int32(*_u8(a,uint32(ab)))
if ax!=eZ{a5=ab
a6=ax
goto x
}
if eZ==0{a5=ab
a6=ax
goto x
}
if cy==0{a5=ab
a6=ax
goto x
}
cz=1
e0=ab+cz
e1=int32(*_u8(a,uint32(cx)))
if e1!=0{cx=cx+cz
ab=e0
cy=cy-cz
ax=e1
goto cw
}
a5=e0
a6=0
x:e2=a5
e3=a6
cx:je=int32(*_u8(a,uint32(e2)))
if e3-je!=0{goto ae
}
e4=32
goto cl
cv:e2=av
e3=0
goto cx
cb:ji= *_i32(a,uint32(e5))
jj=Fn25110(m,ji,e6,e7)
a=m.M
e8=base.B2i32(jj!=0)
goto cc
cd:if ej==0{goto cy
}
cz:jl=int32(*_u8(a,uint32(b)+140))
jm=jl|2
*_u8(a,uint32(b)+140)=uint8(jm)
g=s
z=y
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
cA:if l0==0{goto b
}
jn=int32(*_u8(a,uint32(l0)+1075))
if jn&64==0{goto b
}
e9= *_i32(a,uint32(l0)+2064)
if e9!=0{goto cB
}
cC:Fn24489(m,l0,9573330,0)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
goto b
cy:jk=int32(*_u8(a,uint32(l1)+1024))
if jk&1!=0{goto cA
}
goto cz
cB:jo= *_i32(a,uint32(e9)+4)
if jo<=0{goto b
}
goto cC
ce:jr= *_i32(a,uint32(fa))
js=Fn25110(m,jr,fb,fc)
a=m.M
fd=base.B2i32(js!=0)
goto cf
bP:jw= *_i32(a,uint32(fe))
jx=Fn25110(m,jw,ff,fg)
a=m.M
fh=base.B2i32(jx!=0)
goto bQ
bR:jy= *_i32(a,uint32(b)+148)
jz= *_i32(a,uint32(b)+152)
g=s
z=y
h=f
i=jz
j=A
n=B
o=u
k=jy
p=w
q=x
goto d
i:if l0==0{goto b
}
km=int32(*_u8(a,uint32(l0)+1075))
if km&64==0{goto b
}
gb= *_i32(a,uint32(l0)+2064)
if gb!=0{goto cD
}
cE:ko= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+64)=ko
Fn24489(m,l0,8625500,b- -64)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
goto b
af:fQ=b+156
fR=8967051
fS=Fn37997(m,fR)
a=m.M
j4= *_i32(a,uint32(fQ)+4)
if fS==j4{goto cF
}
fT=0
cG:if fT==0{goto ai
}
j7= *_i32(a,uint32(b)+152)
if j7==0{goto ai
}
cU= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+176)=cU
j8=int32(*_u8(a,uint32(cU)))
if j8==34{goto cH
}
cI:fU=b+176
iH=0
*_i64(a,uint32(el))=iH
fV=8
fW= *_i32(a,uint32(fU))
fX=int32(*_u8(a,uint32(fW)))
if uint32((fX-58)&255)<246{cV=fV
goto aj
}
fY=int32(*_u8(a,uint32(fX)+uint32(_consts[41])))
if fY==0{cV=fV
goto aj
}
fZ=fY
bn=fW+1
ed=iH
cJ:iI=base.I64_extend_i32_u(fZ)&15
m6=base.I64_div_s(9223372036854775807-iI,int64(10))
if m6<ed{goto cK
}
iJ=ed*10+iI
f0=int32(*_u8(a,uint32(bn)))
if uint32((f0-58)&255)<246{goto cL
}
f1=int32(*_u8(a,uint32(f0)+uint32(_consts[41])))
if f1!=0{fZ=f1
bn=bn+1
ed=iJ
goto cJ
}
cL: *_i32(a,uint32(fU))=bn
*_i64(a,uint32(el))=iJ
cV=0
aj:f2=cV
cM:if y==0{goto cN
}
X=y
cO:switch f2{case 0:goto cP
default:case 7:T=9223372036854775807
goto y
}
T=1
y:if 9223372036820215776<X{cj=T
goto z
}
if T==0{cj=T
goto z
}
if T<=X+34560000{cj=T
goto z
}
iM=X+34560030
m9=base.I64_rem_s(iM,int64(60))
cj=iM-m9
z: *_i64(a,uint32(b)+128)=cj
g=s
z=X
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
bS:jB= *_i32(a,uint32(fi))
jC=Fn25110(m,jB,fj,fk)
a=m.M
fl=base.B2i32(jC!=0)
goto bT
bU:a7=b+148
fo= *_i32(a,uint32(a7)+4)
if fo!=0{goto cQ
}
cR:jF= *_i32(a,uint32(b)+152)
jG= *_i32(a,uint32(b)+148)
V=jG
a8=jF
goto bV
cQ:fp=1
*_i32(a,uint32(a7)+4)=fo-fp
jE= *_i32(a,uint32(a7))
*_i32(a,uint32(a7))=jE+fp
goto cR
bZ:fK=0
fL= *_i32(a,uint32(b)+148)
j1=m.G0
bm=j1-32
m.G0=bm
fM=1
j2=Fn25401(m,fM,fL,bm+28)
a=m.M
if j2<=fK{goto cS
}
fN=fM
cT:m.G0=bm+32
fO= *_i32(a,uint32(b)+148)
fP= *_i32(a,uint32(b)+152)
if fN==0{f8=fK
f9=fP
ga=fO
goto ca
}
g=0
z=y
h=f
i=t
j=fP
n=fO
o=u
k=v
p=w
q=x
goto d
bW:cA=8454998
fq=9
if V==0{goto cU
}
cB=int32(*_u8(a,uint32(V)))
if cB==0{goto cV
}
cC=V+1
cD=cA
cE=fq
fr=cB
cW:jH=int32(*_u8(a,uint32(fr)+uint32(_consts[37])))
jI=int32(*_u8(a,uint32(cD)))
jJ=int32(*_u8(a,uint32(jI)+uint32(_consts[37])))
if jH!=jJ{goto cX
}
fs=1
cF=cD+fs
cG=cE-fs
a9=int32(*_u8(a,uint32(cC)))
if a9==0{cH=cF
cI=a9
cJ=cG
goto ak
}
ft=1
if cE!=ft{cC=cC+ft
cD=cF
cE=cG
fr=a9
goto cW
}
cH=cF
cI=a9
cJ=cG
ak:if cJ==0{goto cY
}
jK=int32(*_u8(a,uint32(cI)+uint32(_consts[37])))
jL=int32(*_u8(a,uint32(cH)))
jM=int32(*_u8(a,uint32(jL)+uint32(_consts[37])))
ba=base.B2i32(jK==jM)
A:if ba!=0{goto bY
}
goto bX
cU:ba=base.B2i32(V|cA==0)&1
goto A
cV:cH=cA
cI=cB
cJ=fq
goto ak
cX:ba=0
goto A
cY:ba=1
goto A
b0:jP=Fn25401(m,2,F,bb+12)
a=m.M
fx=base.B2i32(0<jP)
goto b1
b2:cK= *_i32(a,uint32(b)+148)
bc= *_i32(a,uint32(b)+152)
if bc==0{goto cZ
}
fy=int32(*_u8(a,uint32(cK)))
if fy==0{goto c0
}
fz=1
cL=cK+fz
ac=F
cM=bc-fz
ay=fy
c1:fA=int32(*_u8(a,uint32(ac)))
if ay!=fA{bd=ac
be=ay
goto B
}
if fA==0{bd=ac
be=ay
goto B
}
if cM==0{bd=ac
be=ay
goto B
}
cN=1
fB=ac+cN
fC=int32(*_u8(a,uint32(cL)))
if fC!=0{cL=cL+cN
ac=fB
cM=cM-cN
ay=fC
goto c1
}
bd=fB
be=0
B:fD=bd
fE=be
c2:jQ=int32(*_u8(a,uint32(fD)))
fF=fE-jQ
c3:if fF!=0{goto i
}
jR=Fn37997(m,F)
a=m.M
if jR==bc{g=F
z=y
h=f
i=t
j=bc
n=cK
o=u
k=v
p=w
q=x
goto d
}
goto i
cZ:fF=0
goto c3
c0:fD=F
fE=0
goto c2
ah:fJ=0
bl=base.B2i32(bf|ad==fJ)&base.B2i32(K!=fJ)
goto u
b3:bi=ad
bj=bg
bk=K
goto t
b4:bi=ad
bj=bg
bk=K
goto t
b6:bl=0
goto u
b7:bl=1
goto u
b8:jY=int32(*_u8(a,uint32(ad-1)))
if jY!=46{goto i
}
goto b9
cS:j3=Fn25401(m,2,fL,bm+12)
a=m.M
fN=base.B2i32(0<j3)
goto cT
ai:f3=b+156
f4=8587883
f5=Fn37997(m,f4)
a=m.M
kb= *_i32(a,uint32(f3)+4)
if f5==kb{goto c4
}
f6=0
c5:if f6==0{g=s
z=y
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
}
aA= *_i32(a,uint32(b)+152)
if aA==0{g=s
z=y
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
}
na= *_i64(a,uint32(b)+128)
if na!=0{g=s
z=y
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
}
if 79<uint32(aA){g=s
z=y
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
}
iN=0
*_i64(a,uint32(b)+168)=iN
if aA!=0{goto c6
}
c7:f7=b+176
kf=0
*_u8(a,uint32(f7+aA))=uint8(kf)
kg=Fn24792(m,f7,b+168)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
if kg!=0{ck=iN
goto al
}
iO= *_i64(a,uint32(b)+168)
if iO!=0{ck=iO
goto al
}
iP=1
*_i64(a,uint32(b)+168)=iP
ck=iP
al: *_i64(a,uint32(b)+128)=ck
if y==0{goto c8
}
eg=ck
U=y
c9:if 9223372036820215776<U{g=s
z=U
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
}
if eg==0{g=s
z=U
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
}
if eg<=U+34560000{g=s
z=U
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
}
iR=U+34560030
ne=base.I64_rem_s(iR,int64(60))
*_i64(a,uint32(b)+128)=iR-ne
g=s
z=U
h=f
i=t
j=A
n=B
o=u
k=v
p=w
q=x
goto d
cF:j5= *_i32(a,uint32(fQ))
j6=Fn25110(m,j5,fR,fS)
a=m.M
fT=base.B2i32(j6!=0)
goto cG
cH: *_i32(a,uint32(b)+176)=cU+1
goto cI
cK:f2=7
goto cM
cN:j9=m.G0
az=j9-16
m.G0=az
*_i64(a,uint32(az)+8)=0
iK=1000000000
ka=Fn37745(m,0,iK,az+8)
a=m.M
m7= *_i64(a,uint32(az)+8)
m8=base.I64_div_u_s(m7,iK)
m.G0=az+16
X=m8
goto cO
cP:ee= *_i64(a,uint32(b)+128)
if ee==0{goto da
}
ef=ee+X
if base.B2i32(ee<0)^base.B2i32(ef<X)!=0{goto db
}
iL=ef
dc:T=iL
goto y
da:T=1
goto y
db:iL=ef>>63^int64(-9223372036854775807-1)
goto dc
c4:kc= *_i32(a,uint32(f3))
kd=Fn25110(m,kc,f4,f5)
a=m.M
f6=base.B2i32(kd!=0)
goto c5
c6:ke= *_i32(a,uint32(b)+148)
base.MemoryCopy(m,b+176,ke,aA)
goto c7
c8:ki=m.G0
aB=ki-16
m.G0=aB
*_i64(a,uint32(aB)+8)=0
iQ=1000000000
kj=Fn37745(m,0,iQ,aB+8)
a=m.M
nb= *_i64(a,uint32(aB)+8)
nc=base.I64_div_u_s(nb,iQ)
m.G0=aB+16
nd= *_i64(a,uint32(b)+128)
eg=nd
U=nc
goto c9
cD:kn= *_i32(a,uint32(gb)+4)
if kn<=0{goto b
}
goto cE
bN: *_i32(a,uint32(gc))=gd+1
ge=0
goto bO
bM:if l4==0{goto r
}
kt=Fn37997(m,l4)
a=m.M
gh=Fn37984(m,l4,47,kt+1)
a=m.M
if gh!=0{goto dd
}
ku=Fn37997(m,l4)
a=m.M
cW=ku
de:if cW==0{goto k
}
bR=l4
aJ=cW
goto Z
dd:cW=gh-l4+1
goto de
aF:gn=gi
gp=0
goto aH
aI:kw=8
*_u8(a,uint32(b)+140)=uint8(kw)
c0=l2+10
goto aJ
df:cl=0
*_i64(a,uint32(L)+24)=cl
*_i64(a,uint32(L)+16)=cl
*_i64(a,uint32(L)+8)=cl
*_i64(a,uint32(L))=cl
c3=9836296
c4=c2
dg:gr=L+int32(uint32(c4)>>3)&28
kC= *_i32(a,uint32(gr))
gs=1
*_i32(a,uint32(gr))=int32(int64(kC)|int64(gs<<(uint(c4)%32)))
gt=int32(*_u8(a,uint32(c3)))
if gt!=0{c3=c3+gs
c4=gt
goto dg
}
gu=int32(*_u8(a,uint32(c)))
if gu==0{bq=c
goto p
}
c5=c
c6=gu
dh:kD= *_i32(a,uint32(L+int32(uint32(c6)>>3)&28))
if int32(uint32(kD)>>(uint(c6)%32))&1!=0{bq=c5
goto p
}
c7=c5+1
gv=int32(*_u8(a,uint32(c7)))
if gv!=0{c5=c7
c6=gv
goto dh
}
bq=c7
goto p
aL:kA=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if kA!=0{goto df
}
goto aM
l: *_u8(a,uint32(b)+140)=uint8(bQ)
N=bP
goto h
aO:bI=9289887
if c==0{goto di
}
bJ=int32(*_u8(a,uint32(c)))
if d==0{goto dj
}
if bJ==0{goto dk
}
dt=c+1
du=bI
dv=d
ho=bJ
dl:la=int32(*_u8(a,uint32(ho)+uint32(_consts[37])))
lb=int32(*_u8(a,uint32(du)))
lc=int32(*_u8(a,uint32(lb)+uint32(_consts[37])))
if la!=lc{goto dm
}
hp=1
dw=du+hp
dx=dv-hp
bK=int32(*_u8(a,uint32(dt)))
if bK==0{bL=dw
bM=bK
bN=dx
goto C
}
hq=1
if dv!=hq{dt=dt+hq
du=dw
dv=dx
ho=bK
goto dl
}
bL=dw
bM=bK
bN=dx
C:if bN==0{goto dn
}
ld=int32(*_u8(a,uint32(bM)+uint32(_consts[37])))
le=int32(*_u8(a,uint32(bL)))
lf=int32(*_u8(a,uint32(le)+uint32(_consts[37])))
bO=base.B2i32(ld==lf)
D:lg=int32(*_u8(a,uint32(b)+140))
bP=1
bQ=lg&-2|base.B2i32(bO!=0)
goto l
E:e=27
l=0
goto c
aS:hn=Fn25405(m,c,d)
a=m.M
k9=m.ExcPending
if k9!=0{goto a
}
*_i32(a,uint32(b)+116)=hn
if hn==0{goto E
}
N=6
goto h
aR:ai=Fn25405(m,c,d)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
*_i32(a,uint32(b)+112)=ai
if ai==0{goto E
}
hb=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if hb==0{goto do
}
dn=9510202
aj=ai
do=8
aH=hb
dp:hc=int32(*_u8(a,uint32(aj)))
if aH!=hc{bE=aj
bF=aH
goto F
}
if hc==0{bE=aj
bF=aH
goto F
}
if do==0{bE=aj
bF=aH
goto F
}
dp=1
hd=aj+dp
he=int32(*_u8(a,uint32(dn)))
if he!=0{dn=dn+dp
aj=hd
do=do-dp
aH=he
goto dp
}
bE=hd
bF=0
F:hf=bE
hg=bF
dq:k5=int32(*_u8(a,uint32(hf)))
if hg-k5==0{goto dr
}
hh=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if hh==0{goto ds
}
dq=9510109
ak=ai
dr=6
aI=hh
dt:hi=int32(*_u8(a,uint32(ak)))
if aI!=hi{bG=ak
bH=aI
goto G
}
if hi==0{bG=ak
bH=aI
goto G
}
if dr==0{bG=ak
bH=aI
goto G
}
ds=1
hj=ak+ds
hk=int32(*_u8(a,uint32(dq)))
if hk!=0{dq=dq+ds
ak=hj
dr=dr-ds
aI=hk
goto dt
}
bG=hj
bH=0
G:hl=bG
hm=bH
du:k7=int32(*_u8(a,uint32(hl)))
if hm-k7!=0{goto dv
}
k8=int32(*_u8(a,uint32(b)+140))
bP=5
bQ=k8|32
goto l
aQ:g2=b+176
iS=0
*_i64(a,uint32(gq))=iS
g3=8
g4= *_i32(a,uint32(g2))
g5=int32(*_u8(a,uint32(g4)))
if uint32((g5-58)&255)<246{dm=g3
goto am
}
g6=int32(*_u8(a,uint32(g5)+uint32(_consts[41])))
if g6==0{dm=g3
goto am
}
g7=g6
bD=g4+1
eh=iS
dw:iT=base.I64_extend_i32_u(g7)&15
nf=base.I64_div_s(9223372036854775807-iT,int64(10))
if nf<eh{goto dx
}
iU=eh*10+iT
g8=int32(*_u8(a,uint32(bD)))
if uint32((g8-58)&255)<246{goto dy
}
g9=int32(*_u8(a,uint32(g8)+uint32(_consts[41])))
if g9!=0{g7=g9
bD=bD+1
eh=iU
goto dw
}
dy: *_i32(a,uint32(g2))=bD
*_i64(a,uint32(gq))=iU
dm=0
am:ha=dm
dz:if ha!=0{goto b
}
N=4
goto h
R:kU=int32(*_u8(a,uint32(b)+140))
kV=kU&253
*_u8(a,uint32(b)+140)=uint8(kV)
bw=9289887
if aG==0{goto dA
}
bx=int32(*_u8(a,uint32(aG)))
if d==0{goto dB
}
if bx==0{goto dC
}
dh=aG+1
di=bw
dj=d
gY=bx
dD:kW=int32(*_u8(a,uint32(gY)+uint32(_consts[37])))
kX=int32(*_u8(a,uint32(di)))
kY=int32(*_u8(a,uint32(kX)+uint32(_consts[37])))
if kW!=kY{goto dE
}
gZ=1
dk=di+gZ
dl=dj-gZ
by=int32(*_u8(a,uint32(dh)))
if by==0{bz=dk
bA=by
bB=dl
goto H
}
g0=1
if dj!=g0{dh=dh+g0
di=dk
dj=dl
gY=by
goto dD
}
bz=dk
bA=by
bB=dl
H:if bB==0{goto dF
}
kZ=int32(*_u8(a,uint32(bA)+uint32(_consts[37])))
k0=int32(*_u8(a,uint32(bz)))
k1=int32(*_u8(a,uint32(k0)+uint32(_consts[37])))
bC=base.B2i32(kZ==k1)
I:if bC==0{goto dG
}
if ej==0{goto dH
}
dI:k3=int32(*_u8(a,uint32(b)+140))
bP=3
bQ=k3|2
goto l
aP:if d==0{goto dJ
}
gD=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if gD==0{goto dK
}
c8=9289888
ag=c
c9=d-1
aE=gD
dL:gE=int32(*_u8(a,uint32(ag)))
if aE!=gE{br=ag
bs=aE
goto J
}
if gE==0{br=ag
bs=aE
goto J
}
if c9==0{br=ag
bs=aE
goto J
}
da=1
gF=ag+da
gG=int32(*_u8(a,uint32(c8)))
if gG!=0{c8=c8+da
ag=gF
c9=c9-da
aE=gG
goto dL
}
br=gF
bs=0
J:gH=br
gI=bs
dM:kH=int32(*_u8(a,uint32(gH)))
gJ=gI-kH
dN:if gJ==0{goto an
}
if d==0{goto dO
}
gK=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if gK==0{goto dP
}
db=9294063
ah=c
dc=d-1
aF=gK
dQ:gL=int32(*_u8(a,uint32(ah)))
if aF!=gL{bt=ah
bu=aF
goto K
}
if gL==0{bt=ah
bu=aF
goto K
}
if dc==0{bt=ah
bu=aF
goto K
}
dd=1
gM=ah+dd
gN=int32(*_u8(a,uint32(db)))
if gN!=0{db=db+dd
ah=gM
dc=dc-dd
aF=gN
goto dQ
}
bt=gM
bu=0
K:gO=bt
gP=bu
dR:kI=int32(*_u8(a,uint32(gO)))
gQ=gP-kI
dS:if gQ==0{goto an
}
if d==0{goto L
}
gR=int32(*_u8(a,uint32(c)))
if gR!=34{goto dT
}
gS=d-1
if gS==0{goto L
}
de=c+1
kJ=int32(*_u8(a,uint32(de+d-2)))
if kJ==34{goto dU
}
gU=gS
dV:kK=int32(*_u8(a,uint32(de)))
df=de
gV=kK
bv=gU
dW:if gV&255==47{goto dX
}
L:kL= *(*int32)(unsafe.Add(a,_consts[38]))
kM=m.T0[kL].(func(*base.Module,int32)int32)(m,9440401)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
dg=kM
dY: *_i32(a,uint32(b)+120)=dg
if dg==0{goto E
}
N=2
goto h
aN:kF=int32(*_u8(a,uint32(c)))
if kF==46{goto dZ
}
gz=c
gA=d
d0:gB=Fn25405(m,gz,gA)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
*_i32(a,uint32(b)+124)=gB
gC=0
if gB!=0{N=gC
goto h
}
e=27
l=gC
goto c
dZ:gx=1
gy=c+gx
*_i32(a,uint32(b)+176)=gy
gz=gy
gA=d-gx
goto d0
an:kR= *(*int32)(unsafe.Add(a,_consts[38]))
gX=m.T0[kR].(func(*base.Module,int32)int32)(m,9440401)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
*_i32(a,uint32(b)+120)=gX
if gX==0{goto d1
}
kT= *_i32(a,uint32(b)+176)
aG=kT
goto R
dJ:gJ=0
goto dN
dK:gH=c
gI=0
goto dM
dO:gQ=0
goto dS
dP:gO=c
gP=0
goto dR
dX:if bv!=1{goto d2
}
gW=1
d3:kP=Fn25405(m,df,gW)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
dg=kP
goto dY
dT:df=c
gV=gR
bv=d
goto dW
dU:gT=d-2
if gT==0{goto L
}
gU=gT
goto dV
d2:kO=int32(*_u8(a,uint32(df+bv-1)))
gW=bv-base.B2i32(kO==47)
goto d3
d1:e=27
l=0
goto c
dA:g1=0
bC=base.B2i32(aG|bw==g1)&base.B2i32(d!=g1)
goto I
dB:bz=bw
bA=bx
bB=d
goto H
dC:bz=bw
bA=bx
bB=d
goto H
dE:bC=0
goto I
dF:bC=1
goto I
dG:N=3
goto h
dH:k2=int32(*_u8(a,uint32(l1)+1024))
if k2&1==0{goto b
}
goto dI
dx:ha=7
goto dz
do:hf=ai
hg=0
goto dq
dr:k6=int32(*_u8(a,uint32(b)+140))
bP=5
bQ=k6|16
goto l
ds:hl=ai
hm=0
goto du
dv:N=5
goto h
di:hr=0
bO=base.B2i32(c|bI==hr)&base.B2i32(d!=hr)
goto D
dj:bL=bI
bM=bJ
bN=d
goto C
dk:bL=bI
bM=bJ
bN=d
goto C
dm:bO=0
goto D
dn:bO=1
goto D
aT:ht=gw+1
if ht!=0{c=ht
c1=hs
goto aK
}
goto aU
S:hv= *_i32(a,uint32(b)+112)
hw=Fn37997(m,hv)
a=m.M
if hw==0{goto ao
}
dy=hv
hx=hw
d4:dz=int32(*_u8(a,uint32(dy)))
if dz==0{goto ao
}
if uint32(dz)<32{e=G
l=G
goto c
}
if dz==127{e=G
l=G
goto c
}
hy=1
hz=hx-hy
if hz!=0{dy=dy+hy
hx=hz
goto d4
}
ao:hA= *_i32(a,uint32(b)+116)
hB=Fn37997(m,hA)
a=m.M
if hB==0{goto ap
}
dA=hA
hC=hB
d5:dB=int32(*_u8(a,uint32(dA)))
if dB==0{goto ap
}
if uint32(dB)<32{goto d6
}
if dB==127{goto d7
}
dC=1
hD=hC-dC
if hD!=0{dA=dA+dC
hC=hD
goto d5
}
e=G
l=dC
goto c
aV:lh= *(*int32)(unsafe.Add(a,_consts[38]))
hu=m.T0[lh].(func(*base.Module,int32)int32)(m,9844351)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
*_i32(a,uint32(b)+116)=hu
if hu!=0{goto S
}
e=27
l=G
goto c
ap:e=G
l=1
goto c
d6:e=G
l=0
goto c
d7:e=G
l=0
goto c
bq:hI=hE
dE=bR
bS=aJ
goto bt
br:hG=aJ-2
if hG==0{goto k
}
hH=hG
goto bs
bo:lo=int32(*_u8(a,uint32(dE+bS-1)))
hJ=bS-base.B2i32(lo==47)
goto bp
bm:hK=Fn25405(m,n,j)
a=m.M
lr=m.ExcPending
if lr!=0{goto a
}
*_i32(a,uint32(b)+124)=hK
if hK!=0{goto X
}
e=aC
l=ae
goto c
bk:lv= *_i32(a,uint32(hM)+4)
if lv<=0{goto b
}
goto bl
aW:if aK&2==0{D=al
goto e
}
dG= *_i32(a,uint32(b)+120)
if dG==0{D=al
goto e
}
lx=int32(*_u8(a,uint32(dG)))
if lx!=47{D=al
goto e
}
ly=int32(*_u8(a,uint32(dG)+1))
if ly|aK&1!=0{D=al
goto e
}
goto aX
aY:ng= *_i64(a,uint32(b)+128)
if ng==0{D=al
goto e
}
goto aZ
a0:Fn24433(m,l1)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
goto a1
M:r=Fn25404(m,b+80,64)
a=m.M
mG=m.ExcPending
if mG!=0{goto a
}
if r==0{goto d8
}
R= *_i32(a,uint32(r)+44)
aT=0
if R==aT{ea=aT
goto aq
}
mH=Fn25265(m,R)
a=m.M
if mH!=0{ea=aT
goto aq
}
ce=Fn37997(m,R)
a=m.M
iv=Fn24429(m,R,46,ce)
a=m.M
if iv==0{cf=ce
cg=aT
goto ar
}
iw=Fn24429(m,R,46,iv-R)
a=m.M
if iw==0{cf=ce
cg=aT
goto ar
}
ix=iw+1
cf=R+ce-ix
cg=ix
ar:if cf==0{goto d9
}
if cg!=0{goto ea
}
d8=R
eb:d9=d8
iy=5381
ec:mI=int32(*_u8(a,uint32(d9)))
mJ=int32(*_i8(a,uint32(mI)+uint32(_consts[37])))
iz=mJ^iy*33
iA=d9+1
if uint32(iA)<uint32(d8+cf){d9=iA
iy=iz
goto ec
}
mK=base.I32_rem_u_s(iz,int32(63))
ea=mK
aq:iB=ea
ed:J=l1+iB<<4
*_i32(a,uint32(r)+4)=r
*_i32(a,uint32(r))=J
iC= *_i32(a,uint32(J)+12)
if iC==0{goto ee
}
ch= *_i32(a,uint32(J)+4)
eb=ch+12
if ch!=0{goto ef
}
iD=J
eg:mL= *_i32(a,uint32(iD))
*_i32(a,uint32(r)+8)=ch
*_i32(a,uint32(r)+12)=mL
if ch!=0{goto eh
}
mM= *_i32(a,uint32(J))
*_i32(a,uint32(mM)+8)=r
*_i32(a,uint32(J))=r
as: *_i32(a,uint32(J)+12)=iC+1
if l0==0{goto m
}
mN=int32(*_u8(a,uint32(l1)+1024))
if mN&1==0{goto m
}
mO=int32(*_u8(a,uint32(l0)+1075))
if mO&64==0{goto m
}
iF= *_i32(a,uint32(l0)+2064)
if iF!=0{goto ei
}
ej:nh= *_i64(a,uint32(r)+40)
ni= *_i64(a,uint32(r)+32)
nj= *_i64(a,uint32(r)+48)
*_i64(a,uint32(b+24))=nj
*_i64(a,uint32(b)+4)=ni
*_i64(a,uint32(b)+12)=base.I64_rotl(nh,int64(32))
if cd&1!=0{goto ek
}
iG=9075435
el: *_i32(a,uint32(b))=iG
Fn24489(m,l0,9012314,b)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
m:if cd&1==0{goto em
}
en:ei= *_i64(a,uint32(r)+48)
if ei==0{goto at
}
nk= *_i64(a,uint32(l1)+1008)
if nk<=ei{goto at
}
*_i64(a,uint32(l1)+1008)=ei
at:ec=0
if ek==ec{ci=ec
goto n
}
mS=int32(*_u8(a,uint32(l0)+276))
mT=mS+1
*_u8(a,uint32(l0)+276)=uint8(mT)
ci=ec
goto n
a2:hX=26
goto a6
a3:dH=bV
goto a4
a7:cd=0
goto M
eo:if E==0{cd=H
goto M
}
at= *_i32(a,uint32(E)+4)
mq= *_i32(a,uint32(at)+56)
*_i32(a,uint32(b)+136)=mq
Fn24677(m,E)
a=m.M
mr=m.ExcPending
if mr!=0{goto a
}
ms= *_i32(a,uint32(at)+44)
mt= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[mt].(func(*base.Module,int32))(m,ms)
a=m.M
mu=m.ExcPending
if mu!=0{goto a
}
mv= *_i32(a,uint32(at)+40)
mw= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[mw].(func(*base.Module,int32))(m,mv)
a=m.M
mx=m.ExcPending
if mx!=0{goto a
}
my= *_i32(a,uint32(at)+32)
mz= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[mz].(func(*base.Module,int32))(m,my)
a=m.M
mA=m.ExcPending
if mA!=0{goto a
}
mB= *_i32(a,uint32(at)+36)
mC= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[mC].(func(*base.Module,int32))(m,mB)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
mE= *(*int32)(unsafe.Add(a,_consts[33]))
m.T0[mE].(func(*base.Module,int32))(m,at)
a=m.M
mF=m.ExcPending
if mF!=0{goto a
}
cd=H
goto M
f:if dK!=0{E=dK
H=am
goto g
}
me= *_i32(a,uint32(I)+32)
mf= *_i32(a,uint32(b)+112)
mg=Fn37990(m,me,mf)
a=m.M
if mg!=0{E=0
H=am
goto g
}
ar= *_i32(a,uint32(b)+124)
aQ= *_i32(a,uint32(I)+44)
if aQ!=0{goto ep
}
as=0
if(base.B2i32(ar==as)|am)&1==as{E=as
H=as
goto g
}
cb=as
cc=as
au:d6= *_i32(a,uint32(b)+120)
d7= *_i32(a,uint32(I)+40)
if d7==0{goto av
}
if d6==0{goto av
}
mn=Fn37990(m,d7,d6)
a=m.M
if mn==0{goto aw
}
E=cb
H=cc
g:iu= *_i32(a,uint32(aM)+12)
if iu!=0{aM=iu
dK=E
am=H
goto a8
}
goto eo
a9:if bW==0{goto f
}
P=Fn37997(m,an)
a=m.M
dL=Fn37997(m,bW)
a=m.M
if uint32(dL)<uint32(P){goto ax
}
ao=bW+dL-P
if an==0{goto ay
}
if ao==0{goto ay
}
bX=int32(*_u8(a,uint32(an)))
if P==0{goto eq
}
if bX==0{goto er
}
dM=an+1
dN=ao
dO=P
h0=bX
es:lJ=int32(*_u8(a,uint32(h0)+uint32(_consts[37])))
lK=int32(*_u8(a,uint32(dN)))
lL=int32(*_u8(a,uint32(lK)+uint32(_consts[37])))
if lJ!=lL{goto et
}
h1=1
dP=dN+h1
dQ=dO-h1
bY=int32(*_u8(a,uint32(dM)))
if bY==0{bZ=dP
b0=bY
b1=dQ
goto N
}
h2=1
if dO!=h2{dM=dM+h2
dN=dP
dO=dQ
h0=bY
goto es
}
bZ=dP
b0=bY
b1=dQ
N:if b1==0{goto eu
}
lM=int32(*_u8(a,uint32(b0)+uint32(_consts[37])))
lN=int32(*_u8(a,uint32(bZ)))
lO=int32(*_u8(a,uint32(lN)+uint32(_consts[37])))
b2=base.B2i32(lM==lO)
O:if b2==0{goto ax
}
if P==dL{goto j
}
lP=int32(*_u8(a,uint32(ao-1)))
if lP==46{goto j
}
ax:aN= *_i32(a,uint32(b)+124)
Q=Fn37997(m,aN)
a=m.M
h4= *_i32(a,uint32(I)+44)
dR=Fn37997(m,h4)
a=m.M
if uint32(dR)<uint32(Q){goto f
}
ap=dR+h4-Q
if aN==0{goto az
}
if ap==0{goto az
}
b3=int32(*_u8(a,uint32(aN)))
if Q==0{goto ev
}
if b3==0{goto ew
}
dS=aN+1
dT=ap
dU=Q
h5=b3
ex:lQ=int32(*_u8(a,uint32(h5)+uint32(_consts[37])))
lR=int32(*_u8(a,uint32(dT)))
lS=int32(*_u8(a,uint32(lR)+uint32(_consts[37])))
if lQ!=lS{goto ey
}
h6=1
dV=dT+h6
dW=dU-h6
b4=int32(*_u8(a,uint32(dS)))
if b4==0{b5=dV
b6=b4
b7=dW
goto P
}
h7=1
if dU!=h7{dS=dS+h7
dT=dV
dU=dW
h5=b4
goto ex
}
b5=dV
b6=b4
b7=dW
P:if b7==0{goto ez
}
lT=int32(*_u8(a,uint32(b6)+uint32(_consts[37])))
lU=int32(*_u8(a,uint32(b5)))
lV=int32(*_u8(a,uint32(lU)+uint32(_consts[37])))
b8=base.B2i32(lT==lV)
Q:if b8==0{goto f
}
if Q==dR{goto j
}
lW=int32(*_u8(a,uint32(ap-1)))
if lW==46{goto j
}
goto f
ay:h3=0
b2=base.B2i32(an|ao==h3)&base.B2i32(P!=h3)
goto O
eq:bZ=ao
b0=bX
b1=P
goto N
er:bZ=ao
b0=bX
b1=P
goto N
et:b2=0
goto O
eu:b2=1
goto O
az:h8=0
b8=base.B2i32(aN|ap==h8)&base.B2i32(Q!=h8)
goto Q
ev:b5=ap
b6=b3
b7=Q
goto P
ew:b5=ap
b6=b3
b7=Q
goto P
ey:b8=0
goto Q
ez:b8=1
goto Q
V:l7=Fn37997(m,W)
a=m.M
dZ=l7
goto bc
ba:dY=ia
goto bb
bd:ij=0
goto bh
be:ih=dX
ii=0
goto bg
bi:ma= *_i32(a,uint32(ik)+4)
if ma<=0{D=aP
goto e
}
goto bj
ep:if ar==0{goto aA
}
if aQ==0{goto aB
}
if ar==0{goto aB
}
il=int32(*_u8(a,uint32(aQ)))
if il!=0{goto eA
}
iq=ar
eB:mk=int32(*_u8(a,uint32(iq)))
d5=base.B2i32(mk==0)
aC:if d5==0{goto aA
}
ml=int32(*_u8(a,uint32(b)+140))
mm=int32(*_u8(a,uint32(I)+60))
ir=1
aR=0
if(base.B2i32((ml^mm)&ir==aR)|am)&ir!=0{cb=aR
cc=aR
goto au
}
E=aR
H=aR
goto g
aA:aS=0
if am&1==aS{E=aS
H=aS
goto g
}
cb=aS
cc=aS
goto au
aB:d5=base.B2i32(aQ|ar==0)
goto aC
eA:d3=aQ+1
d4=ar
im=il
eC:mh=int32(*_u8(a,uint32(im)+uint32(_consts[37])))
mi=int32(*_u8(a,uint32(d4)))
mj=int32(*_u8(a,uint32(mi)+uint32(_consts[37])))
if mh!=mj{goto eD
}
in=1
io=d4+in
ip=int32(*_u8(a,uint32(d3)))
if ip!=0{d3=d3+in
d4=io
im=ip
goto eC
}
iq=io
goto eB
eD:d5=0
goto aC
aw:it=1
mo=int32(*_u8(a,uint32(b)+140))
if mo&4!=0{goto eE
}
mp=int32(*_u8(a,uint32(I)+60))
if mp&4==0{E=aM
H=it
goto g
}
D=0
goto e
av:is=0
if base.B2i32(d7==is)==base.B2i32(d6!=is){E=cb
H=cc
goto g
}
goto aw
eE:E=aM
H=it
goto g
d8:D=27
goto e
d9:iB=26
goto ed
ea:d8=cg
goto eb
ee: *_i64(a,uint32(r)+8)=0
*_i32(a,uint32(J))=r
*_i32(a,uint32(J)+4)=r
goto as
ef:iD=eb
goto eg
aD: *_i32(a,uint32(eb))=r
goto as
eF: *_i32(a,uint32(J)+4)=r
goto aD
eh:iE= *_i32(a,uint32(eb))
if iE==0{goto eF
}
*_i32(a,uint32(iE)+8)=r
goto aD
ei:mP= *_i32(a,uint32(iF)+4)
if mP<=0{goto m
}
goto ej
ek:iG=9076249
goto el
em:mR= *_i32(a,uint32(l1)+1016)
*_i32(a,uint32(l1)+1016)=mR+1
goto en
}
func Fn25550(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,n,o,p,q,r,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,G,H,I,J,K,L,b,N,O,P int32
var Q,R,S,T,c,U,V,W,X,Y,Z,aa,ab,d,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,e,aq,ar,as int32
var at,au,av,f,g,aw,ax,ay,h,i,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int64
var aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int64
var a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm int64
var bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC int64
var bD,bE,bF,bG,bH,bI int64
switch l1-2{case 0:goto b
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
default:case 23:goto t
case 25:goto u
}
a:return-1
u:aA=int32(*_u8(a,uint32(l0)+26))
if aA!=110{goto a
}
bF= *_i64(a,uint32(l0))
bG= *_i64(a,uint32(l0+8))
bH= *_i64(a,uint32(l0+16))
bI=int64(*_u16(a,uint32(l0+24)))
if bF^7146495123166290785|(bG^7002372221548392047)|(bH^7598257762395450476|(bI^26983))!=0{goto a
}
return 19
t:az=int32(*_u8(a,uint32(l0)+24))
if az!=121{goto a
}
bC= *_i64(a,uint32(l0))
bD= *_i64(a,uint32(l0+8))
bE= *_i64(a,uint32(l0+16))
if bC^8371475252671313011|(bD^8390891584508289394)|(bE^8388361629458592557)!=0{goto a
}
return 55
s:ay=int32(*_u8(a,uint32(l0)+18))
switch ay-101{case 0:goto v
default:goto a
case 9:goto w
}
r:ax=int32(*_u8(a,uint32(l0)+17))
if ax!=101{goto a
}
bq= *_i64(a,uint32(l0))
br= *_i64(a,uint32(l0+8))
bs=int64(*_u8(a,uint32(l0+16)))
if bq^8458091574913364592|(br^7017568593162627188)|(bs^116)!=0{goto a
}
return 47
q:aw=int32(*_u8(a,uint32(l0)+16))
switch aw-101{case 0:goto x
default:goto a
case 2:goto y
}
p:av=int32(*_u8(a,uint32(l0)+15))
switch av-101{case 0:goto z
default:goto a
case 2:goto A
case 9:goto B
}
o:au=int32(*_u8(a,uint32(l0)+14))
switch au-101{case 0:goto C
default:goto a
case 2:goto D
}
n:at=int32(*_u8(a,uint32(l0)+13))
switch at-104{case 0:goto E
default:goto a
case 12:goto F
}
m:as=int32(*_u8(a,uint32(l0)+12))
switch as-100{case 0:goto G
case 1:goto H
default:goto a
case 4:goto I
case 8:goto J
case 10:goto K
case 15:goto L
}
l:ar=int32(*_u8(a,uint32(l0)+11))
switch ar-101{case 0:goto M
default:goto a
case 14:goto N
}
k:aq=int32(*_u8(a,uint32(l0)+10))
if aq!=114{goto a
}
aM= *_i64(a,uint32(l0))
aN=int64(*_u16(a,uint32(l0+8)))
if aM^7377227664244106610|(aN^25972)!=0{goto a
}
return 52
j:ap=int32(*_u8(a,uint32(l0)+9))
switch ap-101{case 0:goto O
default:goto a
case 9:goto P
case 15:goto Q
case 20:goto R
}
i:ao=int32(*_u8(a,uint32(l0)+8))
if ao!=108{goto a
}
aB= *_i64(a,uint32(l0))
if aB!=8026381506781016122{goto a
}
return 66
h:af=int32(*_u8(a,uint32(l0)+7))
switch af-101{case 0:goto S
default:goto a
case 3:goto T
case 9:goto U
case 20:goto V
}
g:Q=int32(*_u8(a,uint32(l0)+6))
switch Q-100{case 0:goto W
case 1:goto X
default:goto a
case 4:goto Y
case 14:goto Z
case 15:goto aa
}
f:G=int32(*_u8(a,uint32(l0)+5))
switch G-101{case 0:goto ab
default:goto a
case 13:goto ac
case 15:goto ad
}
e:C=int32(*_u8(a,uint32(l0)+4))
switch C-101{case 0:goto ae
default:goto a
case 3:goto af
case 18:goto ag
}
d:p=int32(*_u8(a,uint32(l0)+3))
switch p-101{case 0:goto ah
default:goto a
case 2:goto ai
case 6:goto aj
case 8:goto ak
case 15:goto al
case 20:goto am
}
c:l=int32(*_u8(a,uint32(l0)+2))
switch l-97{case 0:goto an
default:goto a
case 4:goto ao
}
b:j=int32(*_u8(a,uint32(l0)+1))
if j!=101{goto a
}
k=int32(*_u8(a,uint32(l0)))
if k!=116{goto a
}
return 61
ao:o=int32(*_u16(a,uint32(l0)))
if o!=26465{goto a
}
return 20
an:n=int32(*_u16(a,uint32(l0)))
if n!=26998{goto a
}
return 59
am:A=int32(*_u16(a,uint32(l0)))
B=int32(*_u8(a,uint32(l0+2)))
if A^24950|(B^114)!=0{goto a
}
return 58
al:y=int32(*_u16(a,uint32(l0)))
z=int32(*_u8(a,uint32(l0+2)))
if y^28520|(z^115)!=0{goto a
}
return 37
ak:w=int32(*_u16(a,uint32(l0)))
x=int32(*_u8(a,uint32(l0+2)))
if w^29286|(x^111)!=0{goto a
}
return 36
aj:u=int32(*_u16(a,uint32(l0)))
v=int32(*_u8(a,uint32(l0+2)))
if u^26988|(v^110)!=0{goto a
}
return 44
ai:s=int32(*_u16(a,uint32(l0)))
t=int32(*_u8(a,uint32(l0+2)))
if s^29797|(t^97)!=0{goto a
}
return 33
ah:q=int32(*_u16(a,uint32(l0)))
r=int32(*_u8(a,uint32(l0+2)))
if q^24932|(r^116)!=0{goto a
}
return 32
ag:F= *_i32(a,uint32(l0))
if F!=1869376609{goto a
}
return 21
af:E= *_i32(a,uint32(l0))
if E!=1952542778{goto a
}
return 3
ae:D= *_i32(a,uint32(l0))
if D!=1735287154{goto a
}
return 49
ad:L= *_i32(a,uint32(l0))
b=l0+4
N=int32(*_u8(a,uint32(b)))
if L^1701012321|(N^112)==0{goto ap
}
O= *_i32(a,uint32(l0))
P=int32(*_u8(a,uint32(b)))
if O^1701869669|(P^99)!=0{goto a
}
return 34
ac:J= *_i32(a,uint32(l0))
K=int32(*_u8(a,uint32(l0+4)))
if J^1987208563|(K^101)!=0{goto a
}
return 53
ab:H= *_i32(a,uint32(l0))
I=int32(*_u8(a,uint32(l0+4)))
if H^1802465123|(I^105)!=0{goto a
}
return 31
ap:return 18
aa:ab= *_i32(a,uint32(l0))
d=l0+4
ac=int32(*_u16(a,uint32(d)))
if ab^1635021626|(ac^30068)==0{goto aq
}
ad= *_i32(a,uint32(l0))
ae=int32(*_u16(a,uint32(d)))
if ad^1768978533|(ae^25970)!=0{goto a
}
return 35
Z:Z= *_i32(a,uint32(l0))
aa=int32(*_u16(a,uint32(l0+4)))
if Z^1701209458|(aa^25970)!=0{goto a
}
return 50
Y:X= *_i32(a,uint32(l0))
Y=int32(*_u16(a,uint32(l0+4)))
if X^1919313266|(Y^29541)!=0{goto a
}
return 51
X:T= *_i32(a,uint32(l0))
c=l0+4
U=int32(*_u16(a,uint32(c)))
if T^1751348026|(U^28005)==0{goto ar
}
V= *_i32(a,uint32(l0))
W=int32(*_u16(a,uint32(c)))
if V^1919381621|(W^25697)!=0{goto a
}
return 65
W:R= *_i32(a,uint32(l0))
S=int32(*_u16(a,uint32(l0+4)))
if R^1952804154|(S^28520)!=0{goto a
}
return 1
ar:return 5
aq:return 7
V:am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(l0+3))
if am^1869181552|(an^1953067631)!=0{goto a
}
return 67
U:ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(l0+3))
if ak^1633906540|(al^1869182049)!=0{goto a
}
return 45
T:ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(l0+3))
if ai^1831691881|(aj^1668571501)!=0{goto a
}
return 38
S:ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(l0+3))
if ag^1915577961|(ah^1735287154)!=0{goto a
}
return 41
R:aK= *_i64(a,uint32(l0))
aL=int64(*_u8(a,uint32(l0+8)))
if aK^7598258015748579642|(aL^116)!=0{goto a
}
return 0
Q:aI= *_i64(a,uint32(l0))
aJ=int64(*_u8(a,uint32(l0+8)))
if aI^7306915768252593013|(aJ^110)!=0{goto a
}
return 57
P:aG= *_i64(a,uint32(l0))
aH=int64(*_u8(a,uint32(l0+8)))
if aG^7598807758576447331|(aH^111)!=0{goto a
}
return 62
O:aC= *_i64(a,uint32(l0))
e=l0+8
aD=int64(*_u8(a,uint32(e)))
if aC^7596553519254300011|(aD^118)==0{goto as
}
aE= *_i64(a,uint32(l0))
aF=int64(*_u8(a,uint32(e)))
if aE^7741528756228220275|(aF^105)!=0{goto a
}
return 54
as:return 63
N:aQ= *_i64(a,uint32(l0))
aR= *_i64(a,uint32(l0+3))
if aQ^8607064322498650477|(aR^7237954716786714157)!=0{goto a
}
return 46
M:aO= *_i64(a,uint32(l0))
aP= *_i64(a,uint32(l0+3))
if aO^3275364211029340003|(aP^8104636743005660532)!=0{goto a
}
return 30
L:a2= *_i64(a,uint32(l0))
a3=int64(*_u32(a,uint32(l0+8)))
if a2^8227360120361935713|(a3^1701277281)!=0{goto a
}
return 17
K:a0= *_i64(a,uint32(l0))
a1=int64(*_u32(a,uint32(l0+8)))
if a0^8820707168001226081|(a1^1869182049)!=0{goto a
}
return 22
J:aY= *_i64(a,uint32(l0))
aZ=int64(*_u32(a,uint32(l0+8)))
if aY^8026308874470646115|(aZ^1869771886)!=0{goto a
}
return 23
I:aW= *_i64(a,uint32(l0))
aX=int64(*_u32(a,uint32(l0+8)))
if aW^3271142129223427689|(aX^1668571501)!=0{goto a
}
return 40
H:aU= *_i64(a,uint32(l0))
aV=int64(*_u32(a,uint32(l0+8)))
if aU^3275364211029340003|(aV^1735287154)!=0{goto a
}
return 29
G:aS= *_i64(a,uint32(l0))
aT=int64(*_u32(a,uint32(l0+8)))
if aS^7237123168202350956|(aT^1701406313)!=0{goto a
}
return 43
F:a6= *_i64(a,uint32(l0))
a7= *_i64(a,uint32(l0+5))
if a6^7146496209793016673|(a7^7310312382841171316)!=0{goto a
}
return 14
E:a4= *_i64(a,uint32(l0))
a5= *_i64(a,uint32(l0+5))
if a4^3275364211029340003|(a5^8387794212886508654)!=0{goto a
}
return 27
D:ba= *_i64(a,uint32(l0))
bb= *_i64(a,uint32(l0+6))
if ba^7290611397868872545|(bb^7956000646299018541)!=0{goto a
}
return 15
C:a8= *_i64(a,uint32(l0))
a9= *_i64(a,uint32(l0+6))
if a8^7795014556134368097|(a9^7449364345741470765)!=0{goto a
}
return 16
B:bi= *_i64(a,uint32(l0))
g=l0+7
bj= *_i64(a,uint32(g))
if bi^3275364211029340003|(bj^8028075772393516077)==0{goto at
}
bk= *_i64(a,uint32(l0))
bl= *_i64(a,uint32(g))
if bk^8026308960639218288|(bl^8028075781016940143)!=0{goto a
}
return 64
A:bg= *_i64(a,uint32(l0))
bh= *_i64(a,uint32(l0+7))
if bg^3275364211029340003|(bh^7956000646299018541)!=0{goto a
}
return 25
z:bc= *_i64(a,uint32(l0))
f=l0+7
bd= *_i64(a,uint32(f))
if bc^3275364211029340003|(bd^7449364345741470765)==0{goto au
}
be= *_i64(a,uint32(l0))
bf= *_i64(a,uint32(f))
if be^7526769937478023031|(bf^8386093285716682088)!=0{goto a
}
return 60
au:return 26
at:return 28
y:bo= *_i64(a,uint32(l0))
bp= *_i64(a,uint32(l0+8))
if bo^8243107338930713204|(bp^7956000646299018541)!=0{goto a
}
return 56
x:bm= *_i64(a,uint32(l0))
bn= *_i64(a,uint32(l0+8))
if bm^7379539894159107689|(bn^7164780000596747625)!=0{goto a
}
return 39
w:bw= *_i64(a,uint32(l0))
h=l0+8
bx= *_i64(a,uint32(h))
i=l0+16
by=int64(*_u16(a,uint32(i)))
if bw^3275364211029340003|(bx^8388362703419435364)|(by^28521)==0{goto av
}
bz= *_i64(a,uint32(l0))
bA= *_i64(a,uint32(h))
bB=int64(*_u16(a,uint32(i)))
if bz^8458091574913364592|(bA^8386118574450632820)|(bB^28521)!=0{goto a
}
return 48
v:bt= *_i64(a,uint32(l0))
bu= *_i64(a,uint32(l0+8))
bv=int64(*_u16(a,uint32(l0+16)))
if bt^7237123447387416169|(bu^7598466905525544553)|(bv^25454)!=0{goto a
}
return 42
av:return 24
}
func Fn29167(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var B,ge,c,cL,cM,gf,gg,gh,cN,cO,gi,gj,a2,gk,aw,q int32
var gl,cP,a3,a4,cQ,gm,cR,cS,a5,cT,gn,a6,cU,U,a7,cV int32
var gp,cW,cX,a8,cY,gq,a9,cZ,o,c0,ax,ba,c1,gr,c2,c3 int32
var bb,c4,gs,bc,c5,r,c6,V,c7,gt,gu,gv,j,c8,ay,bd int32
var gw,gx,gy,gz,gA,C,gB,gC,W,be,c9,da,db,dc,dd,gD int32
var de,df,dg,dh,di,dj,dk,dl,bf,dm,dn,az,X,bg,bh,bi int32
var bj,bk,gE,gF,do,Y,dp,dq,dr,ds,gG,bl,dt,du,dv,dw int32
var dx,aA,dy,dz,aB,dA,dB,dC,s,dD,g,dE,bm,dF,b,p int32
var t,D,dG,bn,bo,bp,aC,gH,gI,gJ,Z,E,dH,h,dI,aD int32
var F,bq,dJ,dK,br,dL,dM,dN,gK,dO,dP,dQ,dR,dS,gL,dT int32
var k,f,dU,dV,gM,gN,dW,gO,gP,gQ,dX,gR,dY,gS,gT,gU int32
var gV,gW,dZ,d0,bs,bt,bu,bv,aE,d1,u,bw,d2,v,d3,d4 int32
var d5,aa,bx,aF,d6,by,gX,gY,gZ,d7,g0,g1,d8,g2,g3,g4 int32
var bz,d9,g5,ea,g6,eb,g7,g8,g9,ec,ha,hb,hc,ed,ee,ef int32
var hd,eg,bA,aG,aH,eh,he,ei,ej,ek,hf,el,em,hg,en,hh int32
var hi,hj,bB,hk,eo,hl,ep,eq,er,es,hm,hn,ho,bC,hp,hq int32
var bD,bE,hr,et,eu,ev,bF,ew,bG,bH,bI,bJ,bK,bL,ex,hs int32
var ht,ey,G,aI,ez,eA,hu,H,hv,hw,aJ,bM,hx,bN,hy,ab int32
var bO,hz,bP,hA,hB,bQ,hC,w,eB,eC,eD,aK,aL,eE,aM,hD int32
var l,bR,bS,bT,bU,aN,hE,eF,bV,bW,bX,bY,aO,hF,eG,eH int32
var x,ac,bZ,I,eI,eJ,eK,b0,eL,eM,aP,eN,eO,eP,b1,eQ int32
var eR,aQ,eS,ad,ae,b2,eT,b3,eU,eV,hG,eW,hH,b4,hI,b5 int32
var b6,b7,b8,af,b9,eX,ca,hJ,hK,hL,cb,eY,aR,cc,cd,ce int32
var cf,hM,ag,ah,cg,eZ,aS,e0,hN,e1,e2,hO,e3,hP,e4,ch int32
var ci,cj,ck,ai,cl,e5,cm,hQ,hR,hS,cn,e6,co,cp,cq,hT int32
var e7,cr,cs,aT,aU,ct,aV,e8,e9,fa,e,hU,aW,hV,hW,fb int32
var aX,J,cu,fc,fd,cv,fe,ff,fg,hX,fh,fi,fj,fk,fl,hY int32
var fm,n,fn,fo,fp,fq,fr,fs,ft,fu,hZ,fv,fw,fx,fy,fz int32
var h0,fA,fB,fC,fD,fE,fF,aY,fG,h1,fH,h2,h3,fI,h4,h5 int32
var h6,h7,h8,h9,ia,cw,fJ,ib,d,cx,aZ,aj,ak,ic,id,ie int32
var ig,cy,ih,ii,ij,fK,ik,il,im,in,io,ip,fL,fM,iq,cz int32
var a0,al,am,ir,is,it,iu,cA,iv,iw,ix,fN,iy,iz,iA,iB int32
var iC,iD,an,iE,K,fO,iF,fP,fQ,iG,iH,iI,iJ,iK,iL,fR int32
var ao,fS,y,L,z,iM,iN,fT,iO,fU,iP,iQ,iR,N,iS,cB int32
var iT,iU,ap,aq,iV,iW,fV,cC,iX,iY,iZ,i0,i1,i2,i3,ar int32
var i4,as,i5,i6,fW,fX,i7,fY,i8,i9,fZ,cD,ja,f0,cE,jb int32
var A,O,P,Q,f1,f2,f3,f4,jc,jd,je,jf,jg,at,au,jh int32
var ji,jj,jk,f5,jl int32
var i,cF,a1,f6,f7,f8,R,f9,ga,cG,gb,cH,S,gc,T,jm float64
var jn,jo,jp,jq,jr float64
var av,gd,js,cI,cJ,jt,ju,jv,jw,jx,cK,jy,jz,jA,jB int64
B=0
ge=m.G0
c=ge-48
m.G0=c
cL= *_i32(a,uint32(l0)+uint32(_consts[45]))
cM=int32(*_u8(a,uint32(cL)+77))
gf=int32(*_u8(a,uint32(l4)+uint32(_consts[46])))
gg= *_i32(a,uint32(cL)+72)
gh=Fn29508(m,float64(10),gg,B,255)
a=m.M
cN= *_i32(a,uint32(l2)+8)
cO=int32(*_u8(a,uint32(l4)+uint32(_consts[47])))
gi= *_i32(a,uint32(l2))
gj= *_i32(a,uint32(l0)+uint32(_consts[48]))
a2=int32(*_u8(a,uint32(l4)+uint32(_consts[49])))
gk=base.I32_div_s(gj<<2,a2)
aw=int32(*_u8(a,uint32(l4)+uint32(_consts[50])))
q=int32(*_u8(a,uint32(l4)+uint32(_consts[51])))
gl= *_i32(a,uint32(l2)+12)
cP=int32(*_u8(a,uint32(l4)+uint32(_consts[46])))
a3=int32(int64(gl+(cN^-1))+int64(int32(1)<<(uint(cP)%32)))>>(uint(cP)%32)
a4= *_i32(a,uint32(l0)+uint32(_consts[52]))
cQ= *_i32(a,uint32(l0)+uint32(_consts[53]))
if cQ== -1{cR=0
goto H
}
gm= *_i32(a,uint32(l0+cQ<<2)+uint32(_consts[54]))
cR=gm
H:if cR!=a4{goto I
}
cS=0
J:if a4!=0{goto K
}
a5=0
L:if a5==0{goto M
}
U=a5
N:a7= *_i32(a,uint32(l0)+uint32(_consts[55]))
cV= *_i32(a,uint32(l0)+uint32(_consts[56]))
if cV== -1{cW=0
goto O
}
gp= *_i32(a,uint32(l0+cV<<2)+uint32(_consts[54]))
cW=gp
O:if cW!=a7{goto P
}
cX=0
Q:if a7!=0{goto R
}
a8=0
S:if a8==0{goto T
}
o=a8
U:c0=gi>>(uint(cO)%32)
if cM!=0{goto V
}
ax=3
W:ba= *_i32(a,uint32(l0)+uint32(_consts[57]))
c1= *_i32(a,uint32(l0)+uint32(_consts[58]))
if c1== -1{c2=0
goto X
}
gr= *_i32(a,uint32(l0+c1<<2)+uint32(_consts[54]))
c2=gr
X:if c2!=ba{goto Y
}
c3=0
Z:if ba!=0{goto aa
}
bb=0
ab:if bb==0{goto ac
}
r=bb
ad:c6=l2+23760
V=cN>>(uint(gf)%32)
c7=l3-c0
gt= *_i32(a,uint32(l0)+uint32(_consts[59]))
gu= *_i32(a,uint32(l0)+uint32(_consts[60]))
gv= *_i32(a,uint32(l1)+uint32(_consts[61]))
j= *_i32(a,uint32(l0)+uint32(_consts[62]))
c8=0
ay=c8
bd=c8
ae:if ay==ax<<2{goto af
}
at=l1+bd
au=ay+gv
jh= *_i32(a,uint32(au+252))
*_i32(a,uint32(at+12))=jh
ji= *_i32(a,uint32(au+264))
*_i32(a,uint32(at+8))=ji
jj= *_i32(a,uint32(au+288))
*_i32(a,uint32(at+16))=jj
jk= *_i32(a,uint32(au+300))
*_i32(a,uint32(at+20))=jk
f5=4
jl= *_i32(a,uint32(au+276))
*_i32(a,uint32(at+f5))=jl
ay=ay+f5
bd=bd+72
goto ae
I:cS=a4+1228
goto J
K:a5=cS
goto L
M:cT= *_i32(a,uint32(l0)+uint32(_consts[53]))
if cT!= -1{goto ag
}
a6=B
ah:if a6!=0{goto ai
}
cU=0
aj:U=cU
goto N
ag:gn= *_i32(a,uint32(l0+cT<<2)+uint32(_consts[54]))
a6=gn
goto ah
ai:cU=a6+1228
goto aj
P:cX=a7+1228
goto Q
R:a8=cX
goto S
T:cY= *_i32(a,uint32(l0)+uint32(_consts[56]))
if cY!= -1{goto ak
}
a9=0
al:if a9!=0{goto am
}
cZ=0
an:o=cZ
goto U
ak:gq= *_i32(a,uint32(l0+cY<<2)+uint32(_consts[54]))
a9=gq
goto al
am:cZ=a9+1228
goto an
V:ax=1
goto W
Y:c3=ba+1228
goto Z
aa:bb=c3
goto ab
ac:c4= *_i32(a,uint32(l0)+uint32(_consts[58]))
if c4!= -1{goto ao
}
bc=0
ap:if bc!=0{goto aq
}
c5=0
ar:r=c5
goto ad
ao:gs= *_i32(a,uint32(l0+c4<<2)+uint32(_consts[54]))
bc=gs
goto ap
aq:c5=bc+1228
goto ar
af:gw= *_i32(a,uint32(j)+1232)
gx= *_i32(a,uint32(j)+1228)
gy= *_i32(a,uint32(j)+1240)
gz= *_i32(a,uint32(j)+1236)
gA= *_i32(a,uint32(j)+1264)
C= *_i32(a,uint32(l0)+uint32(_consts[63]))
gB= *_i32(a,uint32(C)+32)
gC= *_i32(a,uint32(j)+1260)
*_u8(a,uint32(l1)+uint32(_consts[64]))=uint8(base.B2i32(l3!=c0))
W=l3<<(uint(cO)%32)
be=2
c9= *_i32(a,uint32(l0)+uint32(_consts[65]))
da=8-(W<<(uint(be)%32)+c9)
db=int32(uint32(aw)>>(uint(be)%32))
dc= -8-int32(int64(W)+int64(db))<<(uint(be)%32)
if dc<da{goto as
}
dd=dc
at: *_i32(a,uint32(l1)+uint32(_consts[66]))=dd
gD= *_i32(a,uint32(l0)+uint32(_consts[67]))
de=gD-W
df=2
dg=8
dh=c9+(de-db)<<(uint(df)%32)-dg
di=de<<(uint(df)%32)+dg
if dh<di{goto au
}
dj=di
av: *_i32(a,uint32(l1)+uint32(_consts[68]))=dj
dk= *_i32(a,uint32(l2)+8)
dl=0
*_i32(a,uint32(l1)+uint32(_consts[69]))=C
if dl<ax{goto aw
}
bf=dl
ax:if 3<=bf{goto ay
}
dm=bf
az:dn=int32(1)<<(uint(l4)%32)
az=0
X=az
bg=az
bh=C+40
aA:if X!=dm*72{goto aB
}
gG= *_i32(a,uint32(l1))
bl=0
base.MemoryFill(m,gG,bl,int32(512))
dt=q*V
du=l3*aw
dv=l3*gk
dw=2
dx=7
aA=int32(uint32(q)>>(uint(base.B2i32(gw<gx))%32))
if bl<a3{goto aC
}
dy=bl
aD:dz=int32(uint32(q)>>2)
aB=l1+272
dA=3
dB=int32(uint32(q)>>(uint(dA)%32))
dC=int32(uint32(aw)>>(uint(dA)%32))
s=l1+24
dD=l1+224
g=l3*a2
dE=1
bm=0
dF=c+29
b=gu+dv<<(uint(dx)%32)+V<<(uint(dx)%32)
p=bm
t=dt+gC*du
D=l3*gA*int32(uint32(aw)>>(uint(base.B2i32(gy<gz))%32))+aA*V
dG=B
bn=du*gB+dt
bo=B
bp=B
aC=B
aE:if p!=dy{goto aF
}
m.G0=c+48
return
as:dd=da
goto at
au:dj=dh
goto av
aw:bf=ax
goto ax
ay:dm=3
goto az
aB:bi=0
bj=2
bk=base.B2i32(X!=bi)<<(uint(bj)%32)
gE= *_i32(a,uint32(C+16+bk))
gF= *_i32(a,uint32(bk+(C+24)))
do= *_i32(a,uint32(bh))
Y=l1+X
dp= *_i32(a,uint32(bk+(C+32)))
*_i32(a,uint32(Y+40))=dp
*_i32(a,uint32(Y+36))=gF
*_i32(a,uint32(Y+32))=gE
*_i32(a,uint32(Y+28))=do
dq=l1+bg
dr= *_i32(a,uint32(dq+248))
ds= *_i32(a,uint32(dq+244))
*_i32(a,uint32(Y+24))=do+dp*((W-base.B2i32(dr!=bi)&W&base.B2i32(dn&131077!=az))<<(uint(bj)%32)>>(uint(dr)%32))+(dk-base.B2i32(ds!=bi)&dk&base.B2i32(dn&65539!=az))<<(uint(bj)%32)>>(uint(ds)%32)
X=X+72
bg=bg+1336
bh=bh+4
goto aA
aC:dy=a3
goto aD
n:jc= *_i32(a,uint32(s))
*_i32(a,uint32(s))=jc+q
if cM==0{goto aG
}
aH:jf= *_i32(a,uint32(l0)+uint32(_consts[70]))
m.T0[jf].(func(*base.Module,int32,int32,int32,int32))(m,c6,c7,p,a3)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
b=b+128
p=p+1
t=t+q
D=D+aA
dG=f1
bn=q+bn
bo=f2
bp=f3
aC=f4
goto aE
b:if p==0{goto aI
}
aJ:jB= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=jB+base.I64_extend_i32_s(O)
f1=A
f2=P
f3=Q
f4=aC+1
goto n
d:f0=base.I32_div_s(fu,int32(2))
if h<f0{goto aK
}
if h<=f0{A=z
O=d
P=N
Q=y
goto b
}
if 0<L{goto o
}
if 0<=L{A=z
O=d
P=N
Q=y
goto b
}
cE= -1
p:jb= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=jb+cE
A=z
O=d
P=N
Q=y
goto b
g:ja= *_i32(a,uint32(b)+76)
*_i32(a,uint32(b)+76)=ja+cD
goto d
q:cD=1
goto g
aF:gH= *_i32(a,uint32(l0)+uint32(_consts[71]))
m.T0[gH].(func(*base.Module,int32,int32,int32))(m,c6,c7,p)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
if p==0{goto aL
}
Z=dG
aM:E= *_i32(a,uint32(l0)+uint32(_consts[45]))
dH=int32(*_u8(a,uint32(E)+77))
h=p+V
dI=int32(*_u8(a,uint32(l4)+uint32(_consts[72])))
aD=1
F=int32(*_u8(a,uint32(l4)+uint32(_consts[49])))
bq= *_i32(a,uint32(l0)+uint32(_consts[73]))
dJ=int32(*_u8(a,uint32(l4)+uint32(_consts[51])))
dK=int32(*_u8(a,uint32(l4)+uint32(_consts[50])))
if uint32(dK)<uint32(dJ){goto aN
}
br=dK
aO:if base.I32_popcnt(br)==1{goto aP
}
dN=0
aQ:gK=base.B2i32(bq<=h*F+int32(uint32(F)>>(uint(aD)%32)))
dO= *_i32(a,uint32(l0)+uint32(_consts[67]))
dP=l3*dI+int32(uint32(dI)>>(uint(aD)%32))
if base.B2i32(gK==0)&base.B2i32(dP<dO)!=0{goto aR
}
if dO<=dP{goto aS
}
dQ=25382572
aT:if bq<=h*F+int32(uint32(F)>>(uint(aD)%32)){goto aU
}
dR=25382572
aV:if bq<=h*F+int32(uint32(F)>>(uint(aD)%32)){goto aW
}
dS=25382566
aX:gL=int32(*_u8(a,uint32(dS+dN)))
dT=gL
aY:k=dT&255
f=h*a2
dU= *_i32(a,uint32(l0)+uint32(_consts[74]))
*_i32(a,uint32(l1)+uint32(_consts[75]))=dU
dV=g*dU+f
gM= *_i32(a,uint32(l0)+uint32(_consts[76]))
*_i32(a,uint32(l1)+uint32(_consts[77]))=dV+gM
gN= *_i32(a,uint32(l0)+uint32(_consts[78]))
dW=gN+dV<<2
*_i32(a,uint32(l1)+uint32(_consts[79]))=dW
gO= *_i32(a,uint32(l0)+uint32(_consts[80]))
gP= *_i32(a,uint32(l0)+uint32(_consts[81]))
gQ=int32(*_u8(a,uint32(l0)+uint32(_consts[82])))
dX=int32(*_u8(a,uint32(gQ)+uint32(_consts[49])))
gR=base.I32_div_s(g,dX)
dY=160
gS=base.I32_div_s(f,dX)
*_i32(a,uint32(dW))=gO+gP*gR*dY+gS*dY
gT= *_i32(a,uint32(j)+1268)
*_i32(a,uint32(l1)+252)=gT+t
if dH==0{goto aZ
}
a0:gW= *_i32(a,uint32(l1)+uint32(_consts[79]))
dZ= *_i32(a,uint32(gW))
d0=0
*_u8(a,uint32(dZ)+16)=uint8(d0)
*_u8(a,uint32(dZ))=uint8(k)
*_i32(a,uint32(l1)+224)=g
*_i32(a,uint32(l1)+228)=f
bs=5
*_i32(a,uint32(l1)+uint32(_consts[83]))=d0-f<<(uint(bs)%32)
*_i32(a,uint32(l1)+uint32(_consts[84]))=bm-g<<5
bt= *_i32(a,uint32(l2)+8)
bu=base.B2i32(bt<f)
*_u8(a,uint32(l1)+uint32(_consts[85]))=uint8(bu)
bv= *_i32(a,uint32(l2))
aE=base.B2i32(bv<g)
*_u8(a,uint32(l1)+uint32(_consts[86]))=uint8(aE)
*_u8(a,uint32(l1)+uint32(_consts[64]))=uint8(aE)
d1= *_i32(a,uint32(l0)+uint32(_consts[73]))
u=int32(*_u8(a,uint32(k)+uint32(_consts[49])))
bw=f+u
*_i32(a,uint32(l1)+uint32(_consts[87]))=(d1-bw)<<(uint(bs)%32)
d2= *_i32(a,uint32(l0)+uint32(_consts[67]))
v=int32(*_u8(a,uint32(k)+uint32(_consts[72])))
d3=g+v
*_i32(a,uint32(l1)+uint32(_consts[88]))=(d2-d3)<<(uint(bs)%32)
d4=1
if int32(base.Ui32(int32(4128764))>>(uint(k)%32))&d4!=0{goto a1
}
d5=base.B2i32(bt<f-d4)
a2:aa= *_i32(a,uint32(l1)+1580)
if aa!=0{goto a3
}
bx=bu
a4: *_u8(a,uint32(l1)+uint32(_consts[89]))=uint8(bx)
aF= *_i32(a,uint32(l1)+1584)
if aF==0{by=aE
goto r
}
if int32(base.Ui32(int32(131077))>>(uint(k)%32))&1==0{by=aE
goto r
}
d6=base.B2i32(bv<g-dE)
*_u8(a,uint32(l1)+uint32(_consts[86]))=uint8(d6)
by=d6
r:if bv<g{goto a5
}
d7=0
a6: *_i32(a,uint32(l1)+uint32(_consts[90]))=d7
if bt<f{goto a7
}
d8=0
a8: *_i32(a,uint32(l1)+uint32(_consts[91]))=d8
if g&dE!=0{goto s
}
if v&1==0{goto s
}
if aF!=0{goto a9
}
s:if u&1==0{goto t
}
if f&1!=0{goto t
}
g2=base.B2i32(aa==0)
*_u8(a,uint32(l1)+236)=uint8(g2)
if aa==0{goto u
}
v:g8=0
*_u8(a,uint32(l1)+uint32(_consts[92]))=uint8(g8)
*_u8(a,uint32(l1)+uint32(_consts[93]))=uint8(u)
*_u8(a,uint32(l1)+uint32(_consts[94]))=uint8(v)
if uint32(v)<=uint32(u){goto w
}
if bw&(v-1)!=0{goto w
}
g9=1
*_u8(a,uint32(l1)+uint32(_consts[92]))=uint8(g9)
w:if dH!=0{goto ba
}
ec=3
bb:ha=0
*_u8(a,uint32(l1)+uint32(_consts[95]))=uint8(ha)
if uint32(u)<=uint32(v){goto x
}
if(u-1)&g!=0{goto x
}
hb=1
*_u8(a,uint32(l1)+uint32(_consts[95]))=uint8(hb)
x:hc= *_i32(a,uint32(l0)+uint32(_consts[96]))
ed=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
if ed!=0{goto bc
}
ee=d1<<2
bd:ef=2
*_i32(a,uint32(l1)+uint32(_consts[98]))=ee-bw<<(uint(ef)%32)
hd= *_i32(a,uint32(l0)+uint32(_consts[99]))
if ed!=0{goto be
}
eg=d2<<(uint(ef)%32)
bf:bA=2
*_i32(a,uint32(l1)+uint32(_consts[100]))=eg-d3<<(uint(bA)%32)
aG=0
bg:if aG!=ec*1336{goto bh
}
hg= *_i32(a,uint32(l1)+uint32(_consts[79]))
en= *_i32(a,uint32(hg))
hh=int32(*_u16(a,uint32(en)+155))
hi=hh&65528
*_u16(a,uint32(en)+155)=uint16(hi)
hj= *_i32(a,uint32(l1)+uint32(_consts[79]))
bB= *_i32(a,uint32(hj))
hk=int32(*_u16(a,uint32(bB)+155))
*_i32(a,uint32(l1+7036+hk&7<<2))=base.B2i32(gh==bm)
eo=0
*_u8(a,uint32(bB)+2)=uint8(eo)
*_u16(a,uint32(bB)+132)=uint16(eo)
hl= *_i32(a,uint32(l0)+uint32(_consts[101]))
if hl!=0{goto bi
}
ex=0
Fn27618(m,l0,l1,k,ex,1,ex)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
y:ht= *_i32(a,uint32(l1))
ey=0
G=ey
aI=ey
bj:if aI!=512{goto bk
}
eA=int32(*_u8(a,uint32(E)+76))
if eA==0{H=G
goto e
}
hu= *_i32(a,uint32(E)+72)
switch hu-8{case 0:H=G
goto e
default:e= -1
case 2:goto bl
case 4:goto bm
}
h:hU=int32(*_u8(a,uint32(l0)+uint32(_consts[102])))
if hU&253!=0{goto bn
}
cK=base.I64_extend_i32_s(e)
jy= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=cK+jy
jz= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=jz+cK
jA= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=jA+cK
f1=Z
f2=bo
f3=bp
f4=aC
goto n
a:return
aL:gJ= *_i32(a,uint32(l2)+uint32(_consts[103]))
Z=gJ
goto aM
aN:br=dJ
goto aO
aP:dL=base.I32_ctz(br)
if uint32(dL-3)<5{goto bo
}
dM=0
bp:dN=dM
goto aQ
bo:dM=dL-2
goto bp
aR:dT=l4
goto aY
aS:dQ=25382578
goto aT
aU:dR=dQ
goto aV
aW:dS=dR
goto aX
aZ:gU= *_i32(a,uint32(j)+1272)
*_i32(a,uint32(l1)+1588)=gU+D
gV= *_i32(a,uint32(j)+1276)
*_i32(a,uint32(l1)+2924)=gV+D
goto a0
a1:d5=bu
goto a2
a3:bx=d5
goto a4
a5:gX= *_i32(a,uint32(l1)+uint32(_consts[79]))
gY= *_i32(a,uint32(l1)+232)
gZ= *_i32(a,uint32(gX-gY<<2))
d7=gZ
goto a6
a7:g0= *_i32(a,uint32(l1)+uint32(_consts[79]))
g1= *_i32(a,uint32(g0-4))
d8=g1
goto a8
a9:g7=0
*_u8(a,uint32(l1)+236)=uint8(g7)
goto v
u:g4= *_i32(a,uint32(l1)+uint32(_consts[79]))
bz= *_i32(a,uint32(l1)+232)
d9=g4-(bz*(g&aF)+aa&f)<<2
if by!=0{goto bq
}
ea=0
br: *_i32(a,uint32(l1)+uint32(_consts[104]))=ea
if bx!=0{goto bs
}
eb=0
bt: *_i32(a,uint32(l1)+uint32(_consts[105]))=eb
goto v
t:g3=1
*_u8(a,uint32(l1)+236)=uint8(g3)
goto u
bq:g5= *_i32(a,uint32(d9+(aa-bz)<<2))
ea=g5
goto br
bs:g6= *_i32(a,uint32(d9+bz*aF<<2-4))
eb=g6
goto bt
ba:ec=1
goto bb
bc:ee=hc
goto bd
be:eg=hd
goto bf
bh:aH=l1+aG
eh=4
he= *_i32(a,uint32(aH+248))
ei=int32(uint32(v<<(uint(bA)%32))>>(uint(he)%32))&255
if uint32(ei)<=uint32(eh){goto bu
}
ej=ei
bv: *_u8(a,uint32(aH+357))=uint8(ej)
ek=4
hf= *_i32(a,uint32(aH+244))
el=int32(uint32(u<<(uint(bA)%32))>>(uint(hf)%32))&255
if uint32(el)<=uint32(ek){goto bw
}
em=el
bx: *_u8(a,uint32(aH+356))=uint8(em)
aG=aG+1336
goto bg
bu:ej=eh
goto bv
bw:em=ek
goto bx
bi:ep= *_i32(a,uint32(l1)+24)
eq= *_i32(a,uint32(l1)+40)
er= *_i32(a,uint32(l1)+252)
es= *_i32(a,uint32(l1)+268)
hm= *_i32(a,uint32(l1)+248)
hn= *_i32(a,uint32(l1)+244)
ho=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
bC=0
*_u16(a,uint32(dF))=uint16(bC)
*_u8(a,uint32(dF)+2)=uint8(bC)
*_u8(a,uint32(c)+28)=uint8(ho)
*_i32(a,uint32(c)+24)=l1
hp=int32(*_u8(a,uint32(hm+(k<<2+24791040+hn<<1))))
*_i32(a,uint32(c)+20)=E
Fn27610(m,dD,hp,bC,18724,c+20)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
bD=int32(*_u8(a,uint32(k)+uint32(_consts[50])))
bE=int32(*_u8(a,uint32(k)+uint32(_consts[51])))
hr=int32(*_u8(a,uint32(E)+76))
if hr!=0{goto by
}
bJ=ep
bK=er
bL=bD
bz:if 0<bL{goto bA
}
goto y
by:et=1
eu=0
if eu<bD{goto bB
}
ev=eu
bC:bF=1
ew=bE<<(uint(bF)%32)
bG=ep<<(uint(et)%32)
bH=er<<(uint(et)%32)
bI=ev
bD:if bI!=0{goto bE
}
goto y
bB:ev=bD
goto bC
bE:if ew!=0{goto bF
}
bG:bG=bG+eq<<(uint(bF)%32)
bH=bH+es<<(uint(bF)%32)
bI=bI-1
goto bD
bF:base.MemoryCopy(m,bH,bG,ew)
goto bG
bA:if bE!=0{goto bH
}
bI:bJ=bJ+eq
bK=bK+es
bL=bL-1
goto bz
bH:base.MemoryCopy(m,bK,bJ,bE)
goto bI
bk:ez=int32(*_i16(a,uint32(ht+aI)))
G=G+ez*ez
aI=aI+2
goto bj
e:if H<=49{goto bJ
}
if h<=0{goto i
}
hw= *_i32(a,uint32(b)+68)
if hw!= -1{goto i
}
*_i32(a,uint32(b)+68)=l3
i:i=base.F64_convert_i32_s(H)
cF=float64(0)
av=base.I64_reinterpret_f64(i)
if av<=4601133429810003967{goto bK
}
if uint64(av)<=9218868437227405311{goto z
}
T=i
j:if base.F64_lt(T,float64(10))!=0{goto bL
}
jn= *_f64(a,uint32(b)+112)
*_f64(a,uint32(b)+112)=base.F64_add(jn,float64(1))
bM:bM= *_i32(a,uint32(s))
if eA==0{goto bN
}
bN=int32(*_u16(a,uint32(bM<<1)))
hy= *_i32(a,uint32(E)+72)
switch hy-8{case 0:ab=bN
goto f
default:e= -1
goto h
case 2:goto bO
case 4:goto bP
}
bm:H=G>>8
goto e
bl:H=G>>4
goto e
bJ:hv= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=hv+1
goto i
A:T=gc
goto j
B:cG=base.F64_div(R,base.F64_add(R,float64(2)))
gb=base.F64_mul(R,base.F64_mul(R,float64(0.5)))
cH=base.F64_mul(cG,cG)
S=base.F64_mul(cH,cH)
gc=base.F64_add(base.F64_mul(f9,float64(0.6931471803691238)),base.F64_add(R,base.F64_sub(base.F64_add(base.F64_mul(cG,base.F64_add(gb,base.F64_add(base.F64_mul(S,base.F64_add(base.F64_mul(S,base.F64_add(base.F64_mul(S,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(cH,base.F64_add(base.F64_mul(S,base.F64_add(base.F64_mul(S,base.F64_add(base.F64_mul(S,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),ga),gb)))
goto A
z:a1=base.F64_add(i,float64(1))
gd=base.I64_reinterpret_f64(a1)
aJ=base.I32_wrap_i64(int64(uint64(gd)>>32))+614242
if uint32(aJ)<=1129316351{goto bQ
}
f7=cF
bR:f8=base.F64_convert_i32_s(int32(uint32(aJ)>>20)-1023)
R=base.F64_add(base.F64_reinterpret_i64(gd&4294967295|base.I64_extend_i32_u(aJ&1048575+1072079006)<<32),float64(-1))
f9=f8
ga=base.F64_add(base.F64_mul(f8,float64(1.9082149292705877e-10)),f7)
goto B
bK:if 13830554455654793216<=uint64(av){goto bS
}
if uint32(base.I32_wrap_i64(int64(uint64(av)>>31)))<2034237440{goto bT
}
if 13822319959671308288<=uint64(av){goto z
}
R=i
f9=cF
ga=cF
goto B
bS:if base.F64_eq(i,float64(-1))!=0{gc=math.Float64frombits(uint64(0xfff0000000000000))
goto A
}
T=base.F64_div(base.F64_sub(i,i),float64(0))
goto j
bT:T=i
goto j
bQ:if 1074790399<uint32(aJ){goto bU
}
f6=base.F64_sub(i,base.F64_add(a1,float64(-1)))
bV:f7=base.F64_div(f6,a1)
goto bR
bU:f6=base.F64_add(base.F64_sub(i,a1),float64(1))
goto bV
bL:jm= *_f64(a,uint32(b)+112)
*_f64(a,uint32(b)+112)=base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(float64(10),T),float64(0.05)),float64(1)),jm)
goto bM
f:if base.F64_lt(T,float64(9))==0{goto C
}
if 63<uint32(ab){goto C
}
jo= *_f64(a,uint32(b)+120)
*_f64(a,uint32(b)+120)=base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(64-ab),float64(0.01)),float64(1)),jo)
bW:js= *_i64(a,uint32(b))
bO=H+1024
*_i64(a,uint32(b))=js+base.I64_extend_i32_s(bO)
hz=int32(*_u8(a,uint32(l0)+uint32(_consts[106])))
if hz==2{goto bX
}
*_i64(a,uint32(b)+8)= -1
e=bO
goto h
bN:hx=int32(*_u8(a,uint32(bM)))
ab=hx
goto f
bP:ab=int32(uint32(bN)>>4)
goto f
bO:ab=int32(uint32(bN)>>2)
goto f
C:jp= *_f64(a,uint32(b)+120)
*_f64(a,uint32(b)+120)=base.F64_add(jp,float64(1))
goto bW
bX:bP= *_i32(a,uint32(l1)+40)
hA= *_i32(a,uint32(l1)+uint32(_consts[69]))
hB= *_i32(a,uint32(hA)+140)
bQ=0
hC=m.G0
w=hC-256
m.G0=w
if bQ<dC{goto bY
}
eB=bQ
bZ:eC=0
if eC<dB{goto b0
}
eD=eC
b1:aK=bQ
cI=0
b2:if aK!=eB{goto b3
}
m.G0=w+256
jt= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=cI+jt
e=bO
goto h
bY:eB=dC
goto bZ
b0:eD=dB
goto b1
b3:aL=0
cJ=cI
b4:if aL==eD{goto b5
}
eE=bM+aK*(bP<<3)+aL<<3
aM=0
hD=m.G0
l=hD-512
m.G0=l
if int32(uint32(hB)>>3)&1==aM{goto b6
}
eF=1
bV=eE<<(uint(eF)%32)
bW=aM
bX=w
b7:if bW==8{goto D
}
bY=bX
aO=0
b8:if aO!=16{goto b9
}
bV=bV+bP<<(uint(eF)%32)
bW=bW+1
bX=bX+32
goto b7
b5:aK=aK+1
cI=cJ
goto b2
D:eH=8
x=eH
ac=eH
bZ=aM
ca:if bZ!=3{goto cb
}
m.G0=l+512
e7=0
cr=w
cs=e7
aT=e7
cc:if aT!=8{goto cd
}
aL=aL+1
cJ=cJ+base.I64_extend_i32_u(cs)
goto b4
b6:bR=eE
bS=aM
bT=w
ce:if bS==8{goto D
}
bU=bT
aN=0
cf:if aN==8{bR=bR+bP
bS=bS+1
bT=bT+32
goto ce
}
hE=int32(*_u8(a,uint32(bR+aN)))
*_i32(a,uint32(bU))=hE<<2
bU=bU+4
aN=aN+1
goto cf
b9:hF=int32(*_u16(a,uint32(bV+aO)))
eG=2
*_i32(a,uint32(bY))=hF<<(uint(eG)%32)
bY=bY+4
aO=aO+eG
goto b8
cg:x=eI
ac=eJ
bZ=bZ+1
goto ca
cb:I=1
eI=(x+I)>>(uint(I)%32)
eJ=(ac+I)>>(uint(I)%32)
eK=2
b0=eJ<<(uint(eK)%32)
eL=ac<<(uint(eK)%32)
eM=int32(uint32(ac)>>(uint(I)%32))
aP=0
ch:if x==aP{goto ci
}
aQ=w+aP<<5
if eL!=0{goto cj
}
ck:eS=aQ+b0
ad=l
ae=aQ
b2=eM-I
cl:eT=ae+b0
b3= *_i32(a,uint32(ad))
eU=b3<<1
if b2!=0{goto cm
}
*_i32(a,uint32(ae))=eU
hI= *_i32(a,uint32(ad+4))
*_i32(a,uint32(eT))=hI-b3
b6=eM
b8=eS
b9=aQ
ca=eS
b5=b6
b7=b8
af=b9
eX=ca
cn:if b5!=0{goto co
}
aP=aP+1
goto ch
cp:aR=w
cc=0
cq:if cc==ac{goto cg
}
cd=eR
ce=aR
cf=x
cr:if cf!=0{goto cs
}
ag=eR
ah=l
cg=eO-eN
ct:eZ=ah+b1
aS= *_i32(a,uint32(ag))
if cg!=0{goto cu
}
*_i32(a,uint32(ah))=aS
hP= *_i32(a,uint32(ag+4))
e4=1
*_i32(a,uint32(eZ))=(hP-aS+e4)>>(uint(e4)%32)
ci=eO
ck=eQ
cl=l
cm=eQ
ch=ci
cj=ck
ai=cl
e5=cm
cv:if ch!=0{goto cw
}
co=l
cp=aR
cq=x
cx:if cq==0{goto cy
}
hT= *_i32(a,uint32(co))
*_i32(a,uint32(cp))=hT
co=co+4
cp=cp+32
cq=cq-1
goto cx
ci:eN=1
eO=int32(uint32(x)>>(uint(eN)%32))
eP=2
b1=eI<<(uint(eP)%32)
eQ=l+b1
eR=l+x<<(uint(eP)%32)
goto cp
cj:base.MemoryCopy(m,l,aQ,eL)
goto ck
cm: *_i32(a,uint32(ae))=eU
eV=4
hG= *_i32(a,uint32(ad+eV))
eW=ad+8
hH= *_i32(a,uint32(eW))
b4=1
*_i32(a,uint32(eT))=hG-(b3+hH+b4)>>(uint(b4)%32)
ad=eW
ae=ae+eV
b2=b2-b4
goto cl
co:hJ= *_i32(a,uint32(af))
hK= *_i32(a,uint32(eX))
hL= *_i32(a,uint32(af+b0))
cb=1
*_i32(a,uint32(af))=hJ+(hK+hL+cb)>>(uint(cb)%32)
eY=4
b6=b5-cb
b8=b7+eY
b9=af+eY
ca=b7
b5=b6
b7=b8
af=b9
eX=ca
goto cn
cy:aR=aR+4
cc=cc+1
goto cq
cs:hM= *_i32(a,uint32(ce))
*_i32(a,uint32(cd))=hM
cd=cd+4
ce=ce+32
cf=cf-1
goto cr
cu: *_i32(a,uint32(ah))=aS
e0=4
hN= *_i32(a,uint32(ag+e0))
e1=1
e2=ag+8
hO= *_i32(a,uint32(e2))
e3=2
*_i32(a,uint32(eZ))=(hN<<(uint(e1)%32)-(aS+hO)+e3)>>(uint(e3)%32)
ag=e2
ah=ah+e0
cg=cg-e1
goto ct
cw:hQ= *_i32(a,uint32(ai))
hR= *_i32(a,uint32(e5))
hS= *_i32(a,uint32(ai+b1))
cn=1
*_i32(a,uint32(ai))=hQ+(hR+hS+cn)>>(uint(cn)%32)
e6=4
ci=ch-cn
ck=cj+e6
cl=ai+e6
cm=cj
ch=ci
cj=ck
ai=cl
e5=cm
goto cv
cd:aU=0
ct=cr
aV=cs
cz:if aU==8{goto cA
}
if base.B2i32(uint32(aU)<4)&base.B2i32(uint32(aT)<=3)==0{goto cB
}
fa=aV
cC:aU=aU+1
ct=ct+4
aV=fa
goto cz
cA:cr=cr+32
cs=aV
aT=aT+1
goto cc
cB:e8= *_i32(a,uint32(ct))
e9=e8>>31
fa=aV+(e8^e9-e9)
goto cC
bn: *_u16(a,uint32(c)+2)=uint16(bo)
*_u16(a,uint32(c))=uint16(bp)
aW= *_i32(a,uint32(l1)+uint32(_consts[107]))
hV= *_i32(a,uint32(l1)+uint32(_consts[69]))
hW= *_i32(a,uint32(hV)+140)
fb=int32(*_u8(a,uint32(l4)+uint32(_consts[72])))
aX=1
J=int32(*_u8(a,uint32(l4)+uint32(_consts[49])))
cu= *_i32(a,uint32(l0)+uint32(_consts[73]))
fc=int32(*_u8(a,uint32(l4)+uint32(_consts[51])))
fd=int32(*_u8(a,uint32(l4)+uint32(_consts[50])))
if uint32(fd)<uint32(fc){goto cD
}
cv=fd
cE:if base.I32_popcnt(cv)==1{goto cF
}
fg=0
cG:hX=base.B2i32(cu<=h*J+int32(uint32(J)>>(uint(aX)%32)))
fh= *_i32(a,uint32(l0)+uint32(_consts[67]))
fi=l3*fb+int32(uint32(fb)>>(uint(aX)%32))
if base.B2i32(hX==0)&base.B2i32(fi<fh)!=0{goto cH
}
if fh<=fi{goto cI
}
fj=25382572
cJ:if cu<=h*J+int32(uint32(J)>>(uint(aX)%32)){goto cK
}
fk=25382572
cL:if cu<=h*J+int32(uint32(J)>>(uint(aX)%32)){goto cM
}
fl=25382566
cN:hY=int32(*_u8(a,uint32(fl+fg)))
fm=hY
cO:n=fm&255
fn= *_i32(a,uint32(l0)+uint32(_consts[108]))
fo=int32(*_u8(a,uint32(l4)+uint32(_consts[47])))
fp=2
if int32(1)<<(uint(l4)%32)&1375872!=0{goto cP
}
fq=fn<<(uint(fp-fo)%32)
cQ:fr= *_i32(a,uint32(l0)+uint32(_consts[48]))
fs=int32(*_u8(a,uint32(l4)+uint32(_consts[46])))
ft=2
if int32(1)<<(uint(l4)%32)&2686720!=0{goto cR
}
fu=fr<<(uint(ft-fs)%32)
cS:hZ= *_i32(a,uint32(U)+40)
*_i32(a,uint32(l1)+272)=hZ+t
fv= *_i32(a,uint32(l0)+uint32(_consts[65]))
fw=2
fx=8-(fv+f<<(uint(fw)%32))
fy= -8-(f+dz)<<(uint(fw)%32)
if fy<fx{goto cT
}
fz=fy
cU: *_i32(a,uint32(l1)+uint32(_consts[109]))=fz
h0= *_i32(a,uint32(l0)+uint32(_consts[73]))
fA=h0-f
fB=2
fC=8
fD=fv+(fA-dz)<<(uint(fB)%32)-fC
fE=fA<<(uint(fB)%32)+fC
if fD<fE{goto cV
}
fF=fE
cW: *_i32(a,uint32(l1)+uint32(_consts[110]))=fF
*_i32(a,uint32(c)+44)=0
aY=int32(uint32(hW)>>3)&1
fG=Fn29174(m,aY,aW,n,s,aB)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
*_i32(a,uint32(c)+40)=fG
fH= *_i32(a,uint32(l0)+uint32(_consts[111]))
h2= *_i32(a,uint32(fH)+32)
*_i32(a,uint32(c)+36)=h2
h3= *_i32(a,uint32(fH)+40)
*_i32(a,uint32(c)+20)=h3+bn
fI=Fn29174(m,aY,aW,n,s,c+20)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
*_i32(a,uint32(gt+dv<<(uint(dw)%32)+V<<(uint(dw)%32)+aC<<2))=fI
h5= *_i32(a,uint32(l0)+uint32(_consts[112]))
if fI<=h5{d=fG
goto k
}
Fn29175(m,l0,l1,c,c+44,c+40)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
h7= *_i32(a,uint32(l0)+uint32(_consts[113]))
if h7==0{goto cX
}
cY:h9= *_i32(a,uint32(c)+40)
d=h9
k:cx= *_i32(a,uint32(l0)+uint32(_consts[114]))
if r==0{cz=cx
goto l
}
if uint32(cx)<3{cz=cx
goto l
}
aZ=0
if r==aZ{goto E
}
aj=0
ak=l1+248
cZ:if aj==4{goto E
}
ic= *_i32(a,uint32(l1)+uint32(_consts[79]))
id= *_i32(a,uint32(ic))
ie=int32(*_u8(a,uint32(id)))
ig= *_i32(a,uint32(aj+(r+40)))
cy=base.B2i32(aj!=0)<<2
ih= *_i32(a,uint32(r+16+cy))
ii= *_i32(a,uint32(cy+(r+24)))
ij= *_i32(a,uint32(cy+(r+32)))
fK=4
ik= *_i32(a,uint32(ak-fK))
il= *_i32(a,uint32(ak))
Fn26793(m,ak+24,ie,ig,ih,ii,ij,aZ,aZ,aZ,ik,il)
a=m.M
aj=aj+fK
ak=ak+1336
goto cZ
cD:cv=fc
goto cE
cF:fe=base.I32_ctz(cv)
if uint32(fe-3)<5{goto c0
}
ff=0
c1:fg=ff
goto cG
c0:ff=fe-2
goto c1
cH:fm=l4
goto cO
cI:fj=25382578
goto cJ
cK:fk=fj
goto cL
cM:fl=fk
goto cN
cP:fq=fn>>(uint(fo-fp)%32)
goto cQ
cR:fu=fr>>(uint(fs-ft)%32)
goto cS
cT:fz=fx
goto cU
cV:fF=fD
goto cW
c2: *_i32(a,uint32(c)+16)=0
*_i32(a,uint32(c)+12)=2147483647
Fn29175(m,l0,l1,25382620,c+16,c+12)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
cw= *_i32(a,uint32(c)+12)
fJ= *_i32(a,uint32(c)+40)
if fJ<=cw{d=fJ
goto k
}
*_i32(a,uint32(c)+40)=cw
ib= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+44)=ib
d=cw
goto k
cX:h8= *_i32(a,uint32(c))
if h8!=0{goto c2
}
goto cY
l:if o==0{K=d
goto c
}
if uint32(cz)<2{K=d
goto c
}
a0=0
if o==a0{goto F
}
al=0
am=l1+248
c3:if al==4{goto F
}
ir= *_i32(a,uint32(l1)+uint32(_consts[79]))
is= *_i32(a,uint32(ir))
it=int32(*_u8(a,uint32(is)))
iu= *_i32(a,uint32(al+(o+40)))
cA=base.B2i32(al!=0)<<2
iv= *_i32(a,uint32(o+16+cA))
iw= *_i32(a,uint32(cA+(o+24)))
ix= *_i32(a,uint32(cA+(o+32)))
fN=4
iy= *_i32(a,uint32(am-fN))
iz= *_i32(a,uint32(am))
Fn26793(m,am+24,it,iu,iv,iw,ix,a0,a0,a0,iy,iz)
a=m.M
al=al+fN
am=am+1336
goto c3
c4:im= *_i32(a,uint32(l1)+272)
*_i32(a,uint32(l1)+272)=im+t
in=Fn29174(m,aY,aW,n,s,aB)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
*_i32(a,uint32(c)+16)=in
Fn29175(m,l0,l1,25382620,c+12,c+16)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
ju= *_i64(a,uint32(b)+32)
fL= *_i32(a,uint32(c)+16)
if fL<e{goto c5
}
fM=e
c6: *_i64(a,uint32(b)+32)=ju+base.I64_extend_i32_s(fM)
iq= *_i32(a,uint32(l0)+uint32(_consts[114]))
cz=iq
goto l
E:goto c4
c5:fM=fL
goto c6
c:jv= *_i64(a,uint32(b)+24)
if K<e{goto c7
}
fO=e
c8:iF= *_i32(a,uint32(l0)+uint32(_consts[114]))
if 1<uint32(iF){goto c9
}
fP=d
da:if o!=0{goto db
}
fQ=d
dc: *_i64(a,uint32(b)+24)=jv+base.I64_extend_i32_s(fQ)
iG= *_i32(a,uint32(U)+40)
*_i32(a,uint32(aB))=iG+t
iH= *_i32(a,uint32(l0)+uint32(_consts[45]))
iI=int32(*_u8(a,uint32(iH)+77))
if iI==0{goto dd
}
de:if e<d{goto df
}
if 2047<e{goto G
}
if d*10<e*9-9216{goto G
}
jq= *_f64(a,uint32(b)+56)
*_f64(a,uint32(b)+56)=base.F64_add(jq,float64(1))
m:iL= *_i32(a,uint32(l1)+uint32(_consts[79]))
fR= *_i32(a,uint32(iL))
ao=int32(*_i16(a,uint32(c)+44))
fS=3
y=ao<<(uint(fS)%32)
L=int32(*_i16(a,uint32(c)+46))
z=y&65528|L<<19
*_i32(a,uint32(fR)+8)=z
iM=16
*_u8(a,uint32(fR)+2)=uint8(iM)
iN= *_i32(a,uint32(l1)+uint32(_consts[79]))
fT= *_i32(a,uint32(iN))
iO=1
*_u8(a,uint32(fT)+16)=uint8(iO)
fU=0
*_u8(a,uint32(fT)+133)=uint8(fU)
iP= *_i32(a,uint32(l1)+uint32(_consts[79]))
iQ= *_i32(a,uint32(iP))
iR=255
*_u8(a,uint32(iQ)+17)=uint8(iR)
N=L<<(uint(fS)%32)
iS= *_i32(a,uint32(l0)+uint32(_consts[101]))
if iS==fU{goto dg
}
dh:i3= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=i3+1
ar=base.I32_extend16_s(y)
i4= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=ar+i4
as=base.I32_extend16_s(N)
i5= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=as+i5
jw= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+96)=jw+base.I64_extend_i32_u(ar*ar)
jx= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+104)=jx+base.I64_extend_i32_u(as*as)
i6= *_i32(a,uint32(b)+88)
fW=31
fX=ar>>(uint(fW)%32)
*_i32(a,uint32(b)+88)=i6+(ar^fX-fX)
i7= *_i32(a,uint32(b)+92)
fY=as>>(uint(fW)%32)
*_i32(a,uint32(b)+92)=i7+(as^fY-fY)
if z==0{goto di
}
i8= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=i8+1
if z!=Z{goto dj
}
dk:fZ=base.I32_div_s(fq,int32(2))
if l3<fZ{goto dl
}
if l3<=fZ{goto d
}
if 0<ao{goto q
}
if 0<=ao{goto d
}
cD= -1
goto g
dm:iA= *_i32(a,uint32(l1)+272)
*_i32(a,uint32(l1)+272)=iA+t
iB=Fn29174(m,aY,aW,n,s,aB)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
*_i32(a,uint32(c)+12)=iB
Fn29175(m,l0,l1,25382620,c+8,c+12)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
an= *_i32(a,uint32(c)+12)
if d<=an{K=an
goto c
}
if e<=an{K=an
goto c
}
iE= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=iE+1
K=an
goto c
F:goto dm
c7:fO=K
goto c8
c9:fP=fO
goto da
db:fQ=fP
goto dc
dd:iJ= *_i32(a,uint32(U)+44)
*_i32(a,uint32(l1)+1608)=iJ+D
iK= *_i32(a,uint32(U)+48)
*_i32(a,uint32(l1)+2944)=iK+D
goto de
df:A=Z
O=e
P=0
Q=0
goto b
G:if e<8193{goto m
}
if d*3<=e{goto m
}
jr= *_f64(a,uint32(b)+56)
*_f64(a,uint32(b)+56)=base.F64_add(base.F64_div(base.F64_convert_i32_s(d),base.F64_add(base.F64_convert_i32_u(e),float64(1e-06))),jr)
goto m
dg:cB=0
Fn29655(m,l0+243744,dD,g,f,cB,n,cB,cB)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
iU=m.G0
ap=iU-16
m.G0=ap
*_i32(a,uint32(ap)+12)=l1
*_i32(a,uint32(ap)+8)=l0
aq=0
iV=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
iW=int32(*_u8(a,uint32(n)+uint32(_consts[115])))
fV=int32(*_u8(a,uint32(n)+uint32(_consts[116])))
cC=l1+aq
iX= *_i32(a,uint32(cC))
iY= *_i32(a,uint32(cC)+24)
iZ= *_i32(a,uint32(cC)+40)
i0= *_i32(a,uint32(l1+252))
i1= *_i32(a,uint32(l1+268))
Fn27598(m,l1,iW,fV,iX,fV,iY,iZ,i0,i1,aq,n,aq,aq,aq,iV)
a=m.M
Fn27610(m,l1+224,n,0,17519,ap+8)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
m.G0=ap+16
goto dh
di:A=Z
O=d
P=N
Q=y
goto b
dj:i9= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=i9+1
goto dk
dl:if 0<ao{goto dn
}
if 0<=ao{goto d
}
goto q
dn:cD= -1
goto g
o:cE=1
goto p
aK:if 0<L{goto do
}
if 0<=L{A=z
O=d
P=N
Q=y
goto b
}
goto o
do:cE= -1
goto p
aI: *_i32(a,uint32(l2)+uint32(_consts[103]))=A
goto aJ
aG:jd= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(l1)+96)=jd+aA
je= *_i32(a,uint32(l1)+168)
*_i32(a,uint32(l1)+168)=je+aA
goto aH
}
func Fn31128(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bu,eM,eN,eO,d,bv,eP,bw,eQ,g,c,eR,H,I,bx,J int32
var by,bz,eS,bA,bB,bC,aJ,bD,bE,eT,aK,bF,aL,aM,bG,bH int32
var eU,aN,eV,bI,eW,bJ,bK,bL,h,K,aO,bM,C,u,bN,bO int32
var bP,an,bQ,bR,bS,bT,D,bU,bV,bW,bX,bY,eX,v,aP,bZ int32
var b0,b1,b2,eY,w,aQ,b3,eZ,e0,b4,e1,x,b5,b6,e2,e3 int32
var b7,e4,b8,b9,ca,e5,e6,cb,e7,cc,e8,e9,aR,cd,ce,cf int32
var cg,ch,ci,fa,fb,cj,fc,ao,aS,L,ck,y,cl,fd,fe,ff int32
var fg,N,cm,cn,co,cp,cq,fh,cr,O,P,i,cs,fi,ct,cu int32
var fj,cv,fk,cw,fl,cx,fm,cy,fn,cz,fo,cA,fp,cB,cC,cD int32
var Q,cE,fq,cF,fr,cG,cH,cI,ap,cJ,fs,ft,aq,cK,fu,aT int32
var ar,cL,fv,as,z,n,at,cM,cN,fw,aU,fx,cO,cP,cQ,cR int32
var cS,aV,aW,cT,aX,au,cU,cV,fy,aY,R,cW,cX,cY,cZ,fz int32
var aZ,a0,c0,c1,av,S,aw,a1,c2,a2,c3,c4,fA,a3,c5,c6 int32
var c7,a4,c8,q,T,U,E,a5,r,c9,da,fB,fC,V,W,db int32
var dc,dd,de,fD,df,dg,dh,di,dj,fE,fF,j,ax,X,Y,A int32
var a6,dk,a7,dl,dm,a8,dn,fG,fH,fI,Z,do,dp,fJ,fK,fL int32
var dq,aa,dr,fM,ds,dt,s,a9,ay,ba,bb,du,fN,dv,dw,dx int32
var dy,dz,fO,fP,k,az,dA,fQ,dB,dC,dD,dE,dF,fR,fS,ab int32
var aA,dG,dH,t,ac,bc,bd,be,dI,dJ,dK,fT,fU,dL,dM,dN int32
var dO,fV,l,aB,dP,dQ,fW,fX,dR,dS,dT,dU,fY,ad,aC,dV int32
var dW,ae,af,ag,e,fZ,bf,ah,aD,f0,f1,aE,dX,dY,dZ,f2 int32
var d0,f3,f4,f5,f6,ai,d1,f7,f8,f9,d2,ga,gb,aF,d3,gc int32
var gd,ge,d4,d5,d6,gf,bg,gg,gh,d7,gi,d8,gj,d9,ea,eb int32
var ec,ed,bh,ee,ef,eg,gk,gl,gm,eh,ei,gn,ej,ek,el,gp int32
var o,em,gq,gr,en,gs,gt,bi,gu,gv,eo,gw,gx,f,gy,bj int32
var aj,aG,gz,gA,aH,ep,eq,er,gB,es,gC,gD,gE,gF,ak,et int32
var gG,gH,gI,gJ,eu,gK,gL,gM,gN,ev,ew,gO,gP,B,ex,gQ int32
var gR,ey,gS,gT,aI,F,gU,gV,ez,gW,gX,gY,p,gZ,eA,g0 int32
var eB,g1,g2,bk,g3,g4,eC,bl,eD,g5,g6,g7,g8,eE,eF,bm int32
var bn,bo,al,am,b,g9,G int32
var ha,hb,eG,eH,eI,eJ,hc,eK,eL,bp,bq,br,bs,bt,hd,he int64
var hf,hg,hh int64
bu=0
eM=m.G0
eN=m.G4
if eM-eN<65536{goto C
}
eO=m.G0
d=eO-48
m.G0=d
bv=Fn30803(m,l1,l2+l3)
a=m.M
eP=m.ExcPending
if eP!=0{goto b
}
if bv!=0{G=bv
goto c
}
bw=Fn30819(m,l1,l4)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto b
}
if bw!=0{G=bw
goto c
}
if l4==0{goto D
}
g= *_i32(a,uint32(l1)+32)
c=g+l4
eR=int32(*_i8(a,uint32(g)))
if eR<0{goto E
}
cI=0
*_i32(a,uint32(d)+44)=cI
ap=8
cJ=int32(*_i8(a,uint32(g)))
if cJ<cI{b=ap
goto a
}
fs= *_i32(a,uint32(l0)+28)
ft= *_i32(a,uint32(fs))
aq=cJ&255
if aq&4!=0{goto F
}
if aq&2!=0{goto G
}
aT=bu
ar=g+1
H:if aq&1==0{goto I
}
cL=ar+1
if uint32(c)<uint32(cL){b=ap
goto a
}
fv=int32(*_u8(a,uint32(ar)))
as=cL
z=fv
n=aT
o:at=z+n
cM= *_i32(a,uint32(l0)+4)
if uint32(cM)<uint32(at){goto J
}
cP= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+12)=cP+n<<2
cQ=l0+12
if at==0{av=as
S=cQ
goto K
}
cR=cP
cS=cQ
L:aV=0
aW=cR
cT=aV
aX=aV
au=as
cU=aV
M:if aX&7!=0{goto N
}
cV=au+1
if uint32(c)<uint32(cV){goto O
}
fy=int32(*_u8(a,uint32(au)))
aY=fy
R=cV
P:if aY&1!=0{goto Q
}
cZ=R+1
if uint32(c)<uint32(cZ){goto R
}
fz=int32(*_u8(a,uint32(R)))
aZ=cZ
a0=cU+fz
S: *_i32(a,uint32(aW))=a0
c0=1
c1=aX+c0
if at!=c1{aW=aW+4
cT=int32(uint32(aY)>>(uint(c0)%32))
aX=c1
au=aZ
cU=a0
goto M
}
av=aZ
S=cS
K:aw=8
if aq&aw==0{goto T
}
a1=av+1
if uint32(c)<uint32(a1){b=aw
goto a
}
c2=int32(*_u8(a,uint32(av)))
if c2!=0{goto U
}
c6=a1
V: *_i32(a,uint32(d)+44)=0
c7=c6
W:a4=0
*_u8(a,uint32(l0)+32)=uint8(a4)
eL=0
*_i64(a,uint32(d)+24)=eL
*_i64(a,uint32(d))=eL
c8=d+16
q=c7
T=a4
U=a4
X:E=q+1
if uint32(c)<uint32(E){goto Y
}
a5=int32(*_u8(a,uint32(q)))
r=a5&15
c9=0
da=int32(uint32(a5)>>4)
switch da{case 0:goto p
case 1,4,5:V=1
W=c9
goto Z
case 2:goto aa
case 3:goto ab
case 6:db=2958
dc=c9
dd=3
goto q
case 7:goto ac
default:}
V=4
W=1
Z:switch a5&3-1{case 0:goto ad
case 1:db=r
dc=W
dd=V
goto q
case 2:j=E
ax=T
X=r
Y=V
A=W
goto g
default:}
di=q+2
if uint32(c)<uint32(di){goto ae
}
dj=int32(*_u8(a,uint32(E)))
if uint32(n)<=uint32(dj){goto af
}
fE= *_i32(a,uint32(l0)+8)
fF= *_i32(a,uint32(fE+dj<<2))
j=di
ax=fF
X=r
Y=V
A=W
g: *_i32(a,uint32(d))=ax
switch int32(uint32(X)>>2)&3-1{case 0:goto ag
case 1:goto ah
case 2:goto ai
default:}
a8=j+1
if uint32(c)<uint32(a8){goto aj
}
dn=int32(*_u8(a,uint32(j)))
if uint32(z)<=uint32(dn){goto ak
}
fG= *_i32(a,uint32(S))
fH= *_i32(a,uint32(fG+dn<<2))
*_i32(a,uint32(d)+4)=fH
if A!=0{aa=a8
goto d
}
Z=a8
h:bp= *_i64(a,uint32(d))
*_i64(a,uint32(d)+24)=bp
do=base.I32_wrap_i64(int64(uint64(bp)>>32))
dp=base.I32_wrap_i64(bp)
if uint32(Y)<=1{goto al
}
s=Z
a9=dp
ay=int32(uint32(X)>>4)
ba=Y
bb=do
am:switch ay&3-1{case 0:goto an
case 1:goto ao
case 2:k=s
az=a9
goto i
default:}
dy=s+1
if uint32(c)<uint32(dy){goto ap
}
dz=int32(*_u8(a,uint32(s)))
if uint32(n)<=uint32(dz){goto aq
}
fO= *_i32(a,uint32(l0)+8)
fP= *_i32(a,uint32(fO+dz<<2))
k=dy
az=fP
i: *_i32(a,uint32(d)+8)=az
switch int32(uint32(ay)>>2)&3-1{case 0:goto ar
case 1:goto as
case 2:ab=k
aA=bb
goto j
default:}
dE=k+1
if uint32(c)<uint32(dE){goto at
}
dF=int32(*_u8(a,uint32(k)))
if uint32(z)<=uint32(dF){goto au
}
fR= *_i32(a,uint32(S))
fS= *_i32(a,uint32(fR+dF<<2))
ab=dE
aA=fS
j: *_i32(a,uint32(d)+12)=aA
bs= *_i64(a,uint32(d)+8)
*_i64(a,uint32(d)+24)=bs
dG=base.I32_wrap_i64(int64(uint64(bs)>>32))
dH=base.I32_wrap_i64(bs)
if uint32(ba)<3{ae=ab
af=dH
ag=dG
goto r
}
t=ab
ac=c8
bc=dH
bd=ay
be=dG
av:dI=int32(uint32(bd)>>4)
switch dI&3-1{case 0:goto aw
case 1:goto ax
case 2:l=t
aB=bc
goto k
default:}
dJ=t+1
if uint32(c)<uint32(dJ){goto ay
}
dK=int32(*_u8(a,uint32(t)))
if uint32(n)<=uint32(dK){goto az
}
fT= *_i32(a,uint32(l0)+8)
fU= *_i32(a,uint32(fT+dK<<2))
l=dJ
aB=fU
k: *_i32(a,uint32(ac))=aB
switch int32(uint32(bd)>>6)&3-1{case 0:goto aA
case 1:goto aB
case 2:ad=l
aC=be
goto l
default:}
dP=l+1
if uint32(c)<uint32(dP){goto aC
}
dQ=int32(*_u8(a,uint32(l)))
if uint32(z)<=uint32(dQ){goto aD
}
fW= *_i32(a,uint32(S))
fX= *_i32(a,uint32(fW+dQ<<2))
ad=dP
aC=fX
l: *_i32(a,uint32(ac+4))=aC
bt= *_i64(a,uint32(ac))
*_i64(a,uint32(d)+24)=bt
dV=base.I32_wrap_i64(int64(uint64(bt)>>32))
dW=base.I32_wrap_i64(bt)
if ba!=3{t=ad
ac=ac+8
bc=dW
bd=dI
be=dV
goto av
}
ae=ad
af=dW
ag=dV
r:switch da{case 0:goto p
case 1,2,3:ej=ae
ek=af
el=ag
goto s
case 4,5:goto aE
default:}
gY=int32(*_u8(a,uint32(l0)+32))
if gY!=0{goto aF
}
eF=8
aG:bm=ae
bn=af
bo=ag
al=eF
t: *_i32(a,uint32(d)+44)=al
if al==0{q=bm
T=bn
U=bo
goto X
}
b=al
a:Fn30821(m,l1)
a=m.M
g9=m.ExcPending
if g9!=0{goto b
}
G=b
c:m.G0=d+48
return G
C:base.Wasm_trap_unreachable()
for{}
b:return 0
D:b=8
goto a
E:H= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(l0)+28)
bx=0
*_i32(a,uint32(d))=bx
J=8
by=int32(*_i8(a,uint32(g)))
if bx<=by{b=J
goto a
}
bz=g+1
eS= *_i32(a,uint32(I))
bA=by&255
if bA&64==0{goto aH
}
if l4==1{b=J
goto a
}
bB=g+2
bC=int32(*_u8(a,uint32(bz)))
if bC==0{aL=bB
goto u
}
aJ=bB
bD=bC
aI:bE=aJ+2
if uint32(c)<uint32(bE){b=J
goto a
}
eT=int32(*_u8(a,uint32(aJ)))
aK=bE+eT
if uint32(c)<uint32(aK){b=J
goto a
}
bF=bD-1
if bF!=0{aJ=aK
bD=bF
goto aI
}
aL=aK
u:aM=bA&63
bG=aM+H
bH= *_i32(a,uint32(l0)+20)
if uint32(bG)<=uint32(bH){goto aJ
}
aN=(bG+3)& -4
if 64<uint32(aN){b=J
goto a
}
eV= *_i32(a,uint32(l0)+24)
bI=Fn30732(m,eS,24,bH,aN,eV,d)
a=m.M
eW=m.ExcPending
if eW!=0{goto b
}
*_i32(a,uint32(l0)+24)=bI
bJ= *_i32(a,uint32(d))
if bJ!=0{b=bJ
goto a
}
*_i32(a,uint32(l0)+20)=aN
bK=bI
aK:if aM!=0{goto aL
}
aM:Fn30821(m,l1)
a=m.M
e7=m.ExcPending
if e7!=0{goto b
}
cc= *_i32(a,uint32(l0)+16)
if cc==H{G=0
goto c
}
e8=int32(*_u16(a,uint32(I)+22))
e9= *_i32(a,uint32(l0)+24)
aR=0
cd=e9
ce=e8
aN:cf=24
cg=aR*cf
ch=H*cf
ci=cg+(cd+ch)
fa= *_i32(a,uint32(ci)+16)
fb= *_i32(a,uint32(ci)+20)
cj=Fn31128(m,l0,l1,l2,fa,fb)
a=m.M
fc=m.ExcPending
if fc!=0{goto b
}
if cj!=0{G=cj
goto c
}
ao=ce&65535
aS=int32(*_u16(a,uint32(I)+22))
L=aS-ao
ck= *_i32(a,uint32(l0)+24)
y=ck+ch+cg
cl= *_i32(a,uint32(y))
if cl==65536{goto aO
}
aP:if L<=0{goto e
}
fe= *_i32(a,uint32(I)+24)
ff= *_i32(a,uint32(y)+12)
ha=int64(*_i32(a,uint32(y)+4))
fg= *_i32(a,uint32(y)+8)
N=fe+ao<<3
cm=L
aQ:hb=int64(*_i32(a,uint32(N)))
eG=hb*base.I64_extend_i32_s(cl)
eH=63
eI=32768
eJ=16
*_i32(a,uint32(N))=fg+base.I32_wrap_i64(int64(uint64(eG+eG>>(uint(eH)%64)+eI)>>(uint(eJ)%64)))
cn=N+4
hc=int64(*_i32(a,uint32(cn)))
eK=ha*hc
*_i32(a,uint32(cn))=ff+base.I32_wrap_i64(int64(uint64(eK+eK>>(uint(eH)%64)+eI)>>(uint(eJ)%64)))
co=cm-1
if co!=0{N=N+8
cm=co
goto aQ
}
e:cH=aR+1
if cH!=cc-H{aR=cH
cd=ck
ce=aS
goto aN
}
G=0
goto c
aH:aL=bz
goto u
aJ:eU= *_i32(a,uint32(l0)+24)
bK=eU
goto aK
aL:bL=24
h=8
K=aL
aO=0
aR:bM=K+1
if uint32(c)<uint32(bM){b=h
goto a
}
C=int32(*_u8(a,uint32(K)))
u=aO+(bK+H*bL)
*_i32(a,uint32(u))=65536
if C&16!=0{goto aS
}
an=bM
aT:bQ=u+4
*_i32(a,uint32(bQ))=65536
if C&32==0{goto aU
}
bR=an+2
if uint32(c)<uint32(bR){b=h
goto a
}
bS=int32(*_u16(a,uint32(an)))
bT=8
*_i32(a,uint32(bQ))=base.I32_extend16_s(bS<<(uint(bT)%32)|int32(uint32(bS)>>(uint(bT)%32)))<<4
D=bR
aV:bU=0
switch C&3-1{case 0:goto aW
case 1:goto aX
default:v=D
aP=bU
}
v:switch int32(uint32(C)>>2)&3-1{case 0:goto aY
case 1:goto aZ
default:w=v
aQ=bU
}
w: *_i32(a,uint32(u+12))=aQ
*_i32(a,uint32(u+8))=aP
if C&64!=0{goto a0
}
b4=w+1
if uint32(c)<uint32(b4){b=h
goto a
}
e1=int32(*_u8(a,uint32(w)))
x=b4
b5=e1
a1: *_i32(a,uint32(u+20))=b5
if base.I32_extend8_s(C)<0{goto a2
}
b7=x+2
if uint32(c)<uint32(b7){b=h
goto a
}
e4=int32(*_u8(a,uint32(x)))
b8=b7
b9=1
ca=e4<<8
a3:e5=int32(*_u8(a,uint32(x+b9)))
e6= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=e6+1
*_i32(a,uint32(u+16))=e5|ca
cb=aO+24
if aM*bL!=cb{K=b8
aO=cb
goto aR
}
goto aM
aS:bN=K+3
if uint32(c)<uint32(bN){b=h
goto a
}
bO=int32(*_u16(a,uint32(K)+1))
bP=8
*_i32(a,uint32(u))=base.I32_extend16_s(bO<<(uint(bP)%32)|int32(uint32(bO)>>(uint(bP)%32)))<<4
an=bN
goto aT
aU:D=an
goto aV
aX:bY=D+1
if uint32(c)<uint32(bY){b=h
goto a
}
eX=int32(*_i8(a,uint32(D)))
v=bY
aP=eX
goto v
aW:bV=D+2
if uint32(c)<uint32(bV){b=h
goto a
}
bW=int32(*_u16(a,uint32(D)))
bX=8
v=bV
aP=base.I32_extend16_s(bW<<(uint(bX)%32)|int32(uint32(bW)>>(uint(bX)%32)))
goto v
aZ:b2=v+1
if uint32(c)<uint32(b2){b=h
goto a
}
eY=int32(*_i8(a,uint32(v)))
w=b2
aQ=eY
goto w
aY:bZ=v+2
if uint32(c)<uint32(bZ){b=h
goto a
}
b0=int32(*_u16(a,uint32(v)))
b1=8
w=bZ
aQ=base.I32_extend16_s(b0<<(uint(b1)%32)|int32(uint32(b0)>>(uint(b1)%32)))
goto w
a0:b3=w+2
if uint32(c)<uint32(b3){b=h
goto a
}
eZ=int32(*_u8(a,uint32(w)+1))
e0=int32(*_u8(a,uint32(w)))
x=b3
b5=eZ|e0<<8
goto a1
a2:b6=x+3
if uint32(c)<uint32(b6){b=h
goto a
}
e2=int32(*_u8(a,uint32(x)+1))
e3=int32(*_u8(a,uint32(x)))
b8=b6
b9=2
ca=e2<<8|e3<<16
goto a3
a4:if L<=0{goto e
}
cp=3
cq=L&cp
fh= *_i32(a,uint32(I)+24)
cr=fh+ao<<(uint(cp)%32)
O= *_i32(a,uint32(y)+12)
P= *_i32(a,uint32(y)+8)
if uint32(ao-aS)<=4294967292{goto a5
}
cD=cr
a6:Q=cD
cE=cq
a7:fq= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=fq+P
cF=Q+4
fr= *_i32(a,uint32(cF))
*_i32(a,uint32(cF))=fr+O
cG=cE-1
if cG!=0{Q=Q+8
cE=cG
goto a7
}
goto e
aO:fd= *_i32(a,uint32(y)+4)
if fd==65536{goto a4
}
goto aP
a5:i=cr
cs=L&2147483644
a8:fi= *_i32(a,uint32(i))
*_i32(a,uint32(i))=fi+P
ct=4
cu=i+ct
fj= *_i32(a,uint32(cu))
*_i32(a,uint32(cu))=fj+O
cv=i+8
fk= *_i32(a,uint32(cv))
*_i32(a,uint32(cv))=fk+P
cw=i+12
fl= *_i32(a,uint32(cw))
*_i32(a,uint32(cw))=fl+O
cx=i+16
fm= *_i32(a,uint32(cx))
*_i32(a,uint32(cx))=fm+P
cy=i+20
fn= *_i32(a,uint32(cy))
*_i32(a,uint32(cy))=fn+O
cz=i+24
fo= *_i32(a,uint32(cz))
*_i32(a,uint32(cz))=fo+P
cA=i+28
fp= *_i32(a,uint32(cA))
*_i32(a,uint32(cA))=fp+O
cB=i+32
cC=cs-ct
if cC!=0{i=cB
cs=cC
goto a8
}
if cq==0{goto e
}
cD=cB
goto a6
F:if l4==1{b=ap
goto a
}
cK=int32(*_u8(a,uint32(g)+1))
as=g+2
z=int32(uint32(cK)>>4)
n=cK&15
goto o
G:if l4==1{b=ap
goto a
}
fu=int32(*_u8(a,uint32(g)+1))
aT=fu
ar=g+2
goto H
I:as=ar
z=bu
n=aT
goto o
J:cN=(at+7)&1016
fw= *_i32(a,uint32(l0)+8)
aU=Fn30732(m,ft,4,cM,cN,fw,d+44)
a=m.M
fx=m.ExcPending
if fx!=0{goto b
}
*_i32(a,uint32(l0)+8)=aU
cO= *_i32(a,uint32(d)+44)
if cO!=0{b=cO
goto a
}
*_i32(a,uint32(l0)+4)=cN
*_i32(a,uint32(l0)+12)=aU+n<<2
cR=aU
cS=l0+12
goto L
N:aY=cT
R=au
goto P
O:b=8
goto a
Q:cW=R+2
if!(uint32(c)<uint32(cW)){cX=int32(*_u16(a,uint32(R)))
cY=8
aZ=cW
a0=base.I32_extend16_s(cX<<(uint(cY)%32)|int32(uint32(cX)>>(uint(cY)%32)))
goto S
}
b=8
goto a
R:b=8
goto a
T:c7=av
goto W
U:a2=a1
c3=c2
a9:c4=a2+2
if uint32(c)<uint32(c4){b=aw
goto a
}
fA=int32(*_u8(a,uint32(a2)))
a3=c4+fA
if uint32(c)<uint32(a3){b=aw
goto a
}
c5=c3-1
if c5!=0{a2=a3
c3=c5
goto a9
}
c6=a3
goto V
f: *_i32(a,uint32(d)+44)=am
b=am
goto a
ba:am=8
goto f
Y:b=8
goto a
x:goto ba
aE:f= *_i32(a,uint32(l0)+28)
gy=int32(*_u8(a,uint32(l0)+32))
if gy==0{goto y
}
bj=int32(*_u16(a,uint32(f)+58))
aj=bj-1
aG=int32(*_u16(a,uint32(f)+56))
if aG!=0{goto bb
}
aH=0
bc:if aj<=aH{ak=aj
goto m
}
ep= *_i32(a,uint32(f)+60)
eq=3
er=ep+aH<<(uint(eq)%32)
gB= *_i32(a,uint32(er))
es=ep+aj<<(uint(eq)%32)
gC= *_i32(a,uint32(es))
if gB!=gC{ak=aj
goto m
}
gD= *_i32(a,uint32(er)+4)
gE= *_i32(a,uint32(es)+4)
if gD!=gE{ak=aj
goto m
}
gF=bj-1
*_u16(a,uint32(f)+58)=uint16(gF)
ak=bj-2
m:if ak<aH{goto y
}
et=1
gG=aG+et
*_u16(a,uint32(f)+56)=uint16(gG)
gH= *_i32(a,uint32(f)+68)
*_u16(a,uint32(gH+aG<<(uint(et)%32)))=uint16(ak)
y:gI=1
*_u8(a,uint32(l0)+32)=uint8(gI)
gJ= *_i32(a,uint32(f)+4)
eu=int32(*_u16(a,uint32(f)+58))
gK=int32(*_u16(a,uint32(f)+22))
if uint32(eu+gK)<uint32(gJ){goto bd
}
be:ev=1
ew=Fn30733(m,f,ev,ev)
a=m.M
gO=m.ExcPending
if gO!=0{goto b
}
if ew!=0{am=ew
goto f
}
gP=int32(*_u8(a,uint32(l0)+32))
if gP==0{goto x
}
B= *_i32(a,uint32(l0)+28)
ex=int32(*_u16(a,uint32(B)+58))
gQ=int32(*_u16(a,uint32(B)+22))
gR= *_i32(a,uint32(B)+4)
if uint32(ex+gQ)<uint32(gR){aI=ex
F=B
goto z
}
ey=Fn30733(m,B,1,0)
a=m.M
gS=m.ExcPending
if gS!=0{goto b
}
if ey!=0{am=ey
goto f
}
gT=int32(*_u16(a,uint32(B)+58))
aI=gT
F=B
z:gU= *_i32(a,uint32(F)+60)
he= *_i64(a,uint32(d))
*_i64(a,uint32(gU+aI<<3))=he
gV= *_i32(a,uint32(F)+64)
ez=1
*_u8(a,uint32(gV+aI))=uint8(ez)
gW=int32(*_u16(a,uint32(F)+58))
gX=gW+ez
*_u16(a,uint32(F)+58)=uint16(gX)
bm=ae
bn=af
bo=ag
al=0
goto t
s:gp=int32(*_u8(a,uint32(l0)+32))
if gp==0{goto x
}
o= *_i32(a,uint32(l0)+28)
em=int32(*_u16(a,uint32(o)+58))
gq=int32(*_u16(a,uint32(o)+22))
gr= *_i32(a,uint32(o)+4)
if uint32(gr)<=uint32(em+gq){goto bf
}
bi=em
bg:gu= *_i32(a,uint32(o)+60)
hd= *_i64(a,uint32(d))
*_i64(a,uint32(gu+bi<<3))=hd
gv= *_i32(a,uint32(o)+64)
eo=1
*_u8(a,uint32(gv+bi))=uint8(eo)
gw=int32(*_u16(a,uint32(o)+58))
gx=gw+eo
*_u16(a,uint32(o)+58)=uint16(gx)
bm=ej
bn=ek
bo=el
al=0
goto t
p:e= *_i32(a,uint32(l0)+28)
fZ=int32(*_u8(a,uint32(l0)+32))
if fZ!=0{goto bh
}
bi:d2=0
if e!=0{goto bj
}
bk:gn= *_i32(a,uint32(d)+44)
b=gn
goto a
A:br= *_i64(a,uint32(d))
*_i64(a,uint32(d)+24)=br
s=ds
a9=base.I32_wrap_i64(br)
ay=dt
ba=3
bb=base.I32_wrap_i64(int64(uint64(br)>>32))
goto am
d:dr=aa+1
if uint32(c)<uint32(dr){goto bl
}
fM=int32(*_u8(a,uint32(aa)))
ds=dr
dt=fM
goto A
B: *_i32(a,uint32(d)+4)=dq
bq= *_i64(a,uint32(d))
*_i64(a,uint32(d)+24)=bq
ej=E
ek=base.I32_wrap_i64(bq)
el=base.I32_wrap_i64(int64(uint64(bq)>>32))
goto s
bm:fK= *_i32(a,uint32(l0)+8)
fL= *_i32(a,uint32(fK+r<<2))
*_i32(a,uint32(d))=fL
dq=U
goto B
bn:fJ=int32(*_i8(a,uint32(E)))
*_i32(a,uint32(d)+4)=U+fJ
ds=dk
dt=226
goto A
bo:fI=int32(*_i8(a,uint32(j)))
*_i32(a,uint32(d)+4)=U+fI
if A!=0{aa=a6
goto d
}
Z=a6
goto h
ai: *_i32(a,uint32(d)+4)=U
if A==0{Z=j
goto h
}
aa=j
goto d
ag:a7=j+2
if uint32(c)<uint32(a7){goto bp
}
dl=int32(*_u16(a,uint32(j)))
dm=8
*_i32(a,uint32(d)+4)=base.I32_extend16_s(dl<<(uint(dm)%32)|int32(uint32(dl)>>(uint(dm)%32)))
if A!=0{aa=a7
goto d
}
Z=a7
goto h
ac: *_i32(a,uint32(d))=T
dk=q+2
if uint32(dk)<=uint32(c){goto bn
}
b=8
goto a
ad:df=q+3
if uint32(c)<uint32(df){goto bq
}
dg=int32(*_u16(a,uint32(q)+1))
dh=8
j=df
ax=base.I32_extend16_s(dg<<(uint(dh)%32)|int32(uint32(dg)>>(uint(dh)%32)))
X=r
Y=V
A=W
goto g
q:de=q+2
if uint32(c)<uint32(de){goto br
}
fD=int32(*_i8(a,uint32(E)))
j=de
ax=T+fD
X=db
Y=dd
A=dc
goto g
ab:if uint32(z)<=uint32(r){goto bs
}
*_i32(a,uint32(d))=T
fB= *_i32(a,uint32(S))
fC= *_i32(a,uint32(fB+r<<2))
dq=fC
goto B
aa:if uint32(r)<uint32(n){goto bm
}
b=8
goto a
bs:b=8
goto a
br:b=8
goto a
bq:b=8
goto a
ae:b=8
goto a
af:b=8
goto a
ah:a6=j+1
if uint32(a6)<=uint32(c){goto bo
}
b=8
goto a
bp:b=8
goto a
aj:b=8
goto a
ak:b=8
goto a
al:ae=Z
af=dp
ag=do
goto r
bl:b=8
goto a
an:dv=s+2
if uint32(c)<uint32(dv){goto bt
}
dw=int32(*_u16(a,uint32(s)))
dx=8
k=dv
az=base.I32_extend16_s(dw<<(uint(dx)%32)|int32(uint32(dw)>>(uint(dx)%32)))
goto i
ao:du=s+1
if!(uint32(c)<uint32(du)){fN=int32(*_i8(a,uint32(s)))
k=du
az=a9+fN
goto i
}
b=8
goto a
bt:b=8
goto a
ap:b=8
goto a
aq:b=8
goto a
ar:dB=k+2
if uint32(c)<uint32(dB){goto bu
}
dC=int32(*_u16(a,uint32(k)))
dD=8
ab=dB
aA=base.I32_extend16_s(dC<<(uint(dD)%32)|int32(uint32(dC)>>(uint(dD)%32)))
goto j
as:dA=k+1
if!(uint32(c)<uint32(dA)){fQ=int32(*_i8(a,uint32(k)))
ab=dA
aA=bb+fQ
goto j
}
b=8
goto a
bu:b=8
goto a
at:b=8
goto a
au:b=8
goto a
ax:dO=t+1
if uint32(c)<uint32(dO){goto bv
}
fV=int32(*_i8(a,uint32(t)))
l=dO
aB=bc+fV
goto k
aw:dL=t+2
if uint32(c)<uint32(dL){goto bw
}
dM=int32(*_u16(a,uint32(t)))
dN=8
l=dL
aB=base.I32_extend16_s(dM<<(uint(dN)%32)|int32(uint32(dM)>>(uint(dN)%32)))
goto k
ay:b=8
goto a
az:b=8
goto a
bw:b=8
goto a
bv:b=8
goto a
aB:dU=l+1
if uint32(c)<uint32(dU){goto bx
}
fY=int32(*_i8(a,uint32(l)))
ad=dU
aC=be+fY
goto l
aA:dR=l+2
if uint32(c)<uint32(dR){goto by
}
dS=int32(*_u16(a,uint32(l)))
dT=8
ad=dR
aC=base.I32_extend16_s(dS<<(uint(dT)%32)|int32(uint32(dS)>>(uint(dT)%32)))
goto l
aC:b=8
goto a
aD:b=8
goto a
by:b=8
goto a
bx:b=8
goto a
bh:bf=int32(*_u16(a,uint32(e)+58))
ah=bf-1
aD=int32(*_u16(a,uint32(e)+56))
if aD!=0{goto bz
}
aE=0
bA:if ah<=aE{ai=ah
goto n
}
dX= *_i32(a,uint32(e)+60)
dY=3
dZ=dX+aE<<(uint(dY)%32)
f2= *_i32(a,uint32(dZ))
d0=dX+ah<<(uint(dY)%32)
f3= *_i32(a,uint32(d0))
if f2!=f3{ai=ah
goto n
}
f4= *_i32(a,uint32(dZ)+4)
f5= *_i32(a,uint32(d0)+4)
if f4!=f5{ai=ah
goto n
}
f6=bf-1
*_u16(a,uint32(e)+58)=uint16(f6)
ai=bf-2
n:if aE<=ai{goto bB
}
bC:f9=0
*_u8(a,uint32(l0)+32)=uint8(f9)
goto bi
bz:f0= *_i32(a,uint32(e)+68)
f1=int32(*_u16(a,uint32(f0+aD<<1-2)))
aE=f1
goto bA
bB:d1=1
f7=aD+d1
*_u16(a,uint32(e)+56)=uint16(f7)
f8= *_i32(a,uint32(e)+68)
*_u16(a,uint32(f8+aD<<(uint(d1)%32)))=uint16(ai)
goto bC
bj:ga=int32(*_u16(a,uint32(e)+56))
if ga!=0{goto bD
}
d6=d2
bE:gf= *_i32(a,uint32(e)+84)
bg=0
*_i32(a,uint32(e)+84)=bg
gg=int32(*_u16(a,uint32(e)+58))
*_i32(a,uint32(e)+56)=bg
gh=int32(*_u16(a,uint32(e)+22))
d7=gg+gh
*_u16(a,uint32(e)+22)=uint16(d7)
gi=int32(*_u16(a,uint32(e)+20))
d8=gi+d6
*_u16(a,uint32(e)+20)=uint16(d8)
gj= *_i32(a,uint32(e)+48)
d9=gf+gj
*_i32(a,uint32(e)+48)=d9
ea= *_i32(a,uint32(e)+28)
eb=d7&65535
if ea!=0{goto bF
}
ec=bg
bG: *_i32(a,uint32(e)+64)=ec
ed= *_i32(a,uint32(e)+24)
bh=eb<<3
if ed!=0{goto bH
}
ee=0
bI: *_i32(a,uint32(e)+60)=ee
ef= *_i32(a,uint32(e)+32)
if ef!=0{goto bJ
}
eg=0
bK: *_i32(a,uint32(e)+68)=eg
gk=int32(*_u8(a,uint32(e)+16))
if gk!=0{goto bL
}
bM:eh= *_i32(a,uint32(e)+52)
if eh!=0{goto bN
}
ei=0
bO: *_i32(a,uint32(e)+88)=ei
goto bk
bD:gb= *_i32(a,uint32(e)+68)
aF=gb
d3=d2
bP:gc=int32(*_u16(a,uint32(aF)))
gd=int32(*_u16(a,uint32(e)+22))
ge=gc+gd
*_u16(a,uint32(aF))=uint16(ge)
d4=d3+1
d5=int32(*_u16(a,uint32(e)+56))
if uint32(d4)<uint32(d5){aF=aF+2
d3=d4
goto bP
}
d6=d5
goto bE
bF:ec=ea+eb
goto bG
bH:ee=ed+bh
goto bI
bJ:eg=ef+d8&65535<<1
goto bK
bL:gl= *_i32(a,uint32(e)+40)
*_i32(a,uint32(e)+76)=gl+bh
gm= *_i32(a,uint32(e)+44)
*_i32(a,uint32(e)+80)=gm+bh
goto bM
bN:ei=eh+d9<<5
goto bO
bf:en=Fn30733(m,o,1,0)
a=m.M
gs=m.ExcPending
if gs!=0{goto b
}
if en!=0{am=en
goto f
}
gt=int32(*_u16(a,uint32(o)+58))
bi=gt
goto bg
bb:gz= *_i32(a,uint32(f)+68)
gA=int32(*_u16(a,uint32(gz+aG<<1-2)))
aH=gA
goto bc
bd:gL= *_i32(a,uint32(f)+8)
gM=int32(*_u16(a,uint32(f)+56))
gN=int32(*_u16(a,uint32(f)+20))
if uint32(gM+gN)<uint32(gL){aI=eu
F=f
goto z
}
goto be
aF:p= *_i32(a,uint32(l0)+28)
gZ=int32(*_u16(a,uint32(p)+22))
eA=int32(*_u16(a,uint32(p)+58))
g0= *_i32(a,uint32(p)+4)
if uint32(g0)<uint32(gZ+eA+3){goto bQ
}
bk=eA
bR:g3= *_i32(a,uint32(p)+64)
g4= *_i32(a,uint32(p)+60)
eC=3
bl=g4+bk<<(uint(eC)%32)
hf= *_i64(a,uint32(d))
*_i64(a,uint32(bl))=hf
hg= *_i64(a,uint32(d|8))
*_i64(a,uint32(bl)+8)=hg
hh= *_i64(a,uint32(c8))
*_i64(a,uint32(bl)+16)=hh
eD=bk+g3
g5=1
*_u8(a,uint32(eD)+2)=uint8(g5)
g6=514
*_u16(a,uint32(eD))=uint16(g6)
g7=int32(*_u16(a,uint32(p)+58))
g8=g7+eC
*_u16(a,uint32(p)+58)=uint16(g8)
eE=0
bS:eF=eE
goto aG
bQ:eB=Fn30733(m,p,3,0)
a=m.M
g1=m.ExcPending
if g1!=0{goto b
}
if eB!=0{eE=eB
goto bS
}
g2=int32(*_u16(a,uint32(p)+58))
bk=g2
goto bR
}
func Fn31854(m*base.Module,l0 int32,l1 int32,l2 int32)float64{base.Wasm_trap_unreachable()
for{}
}
func Fn33163(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b1,h7,eD,b,h8,eE,eF,d,c,b2,b3,c3,h9,eG,J,eH int32
var eI,ia,eJ,ib,ic,eK,aN,Q,c4,c5,id,aO,ie,b4,f,aP int32
var bu,b5,eL,eM,aQ,ig,eN,ih,ii,eO,b6,R,aj,ij,eP,eQ int32
var c6,eR,eS,c7,c8,c9,ik,eT,eU,eV,il,s,ak,da,eW,b7 int32
var D,db,im,eX,K,eY,eZ,in,e0,io,ip,e1,aR,S,dc,iq int32
var aS,ir,b8,g,aT,bv,b9,e2,e3,aU,is,e4,it,iu,e5,ca int32
var T,al,iv,e6,e7,dd,e8,e9,de,df,dg,iw,fa,fb,fc,ix int32
var t,am,dh,fd,cb,U,di,fe,ff,fg,fh,fi,bw,cc,cd,ce int32
var dj,iy,fj,V,iz,fk,iA,iB,fl,aV,dk,fm,an,fn,dl,dm int32
var iC,aW,iD,cf,h,aX,bx,cg,fo,fp,aY,iE,fq,iF,iG,fr int32
var ch,W,ao,iH,fs,ft,dn,fu,fv,do,dp,dq,iI,fw,fx,fy int32
var iJ,u,E,dr,fz,ds,fA,dt,i,du,iK,fB,X,iL,fC,iM int32
var iN,fD,aZ,dv,fE,ap,fF,dw,iO,a0,iP,ci,j,a1,by,cj int32
var fG,fH,a2,iQ,fI,iR,iS,fJ,ck,Y,aq,iT,fK,fL,dx,fM int32
var fN,dy,dz,dA,iU,fO,fP,fQ,iV,v,F,dB,fR,dC,fS,dD int32
var w,dE,fT,fU,fV,fW,fX,cl,cm,cn,co,cp,iW,bz,dF,fY int32
var fZ,ar,iX,iY,f0,bA,a3,dG,dH,iZ,a4,i0,cq,k,a5,bB int32
var cr,f1,f2,a6,i1,f3,i2,i3,f4,cs,Z,as,i4,f5,f6,dI int32
var f7,f8,dJ,dK,dL,i5,f9,ga,gb,i6,x,aa,ct,bC,at,cu int32
var gc,dM,gd,ge,dN,bD,bE,cv,G,au,i7,bF,dO,gf,gg,av int32
var i8,i9,gh,bG,a7,dP,ja,a8,jb,cw,l,a9,bH,cx,gi,gj int32
var ba,jc,gk,jd,je,gl,cy,ab,aw,jf,gm,gn,dQ,gp,gq,dR int32
var dS,dT,jg,gr,gs,gt,jh,y,ac,cz,bI,ax,cA,gu,dU,gv int32
var gw,dV,bJ,bK,cB,ay,ad,dW,gx,dX,dY,gy,gz,gA,bb,ji int32
var dZ,d0,d1,cC,cD,cE,cF,cG,jj,bL,d2,gB,gC,az,jk,jl int32
var gD,bM,bc,d3,d4,jm,bd,jn,cH,n,be,bN,cI,gE,gF,bf int32
var jo,gG,jp,jq,gH,cJ,ae,aA,jr,gI,gJ,d5,gK,gL,d6,d7 int32
var d8,js,gM,gN,gO,jt,z,aB,gP,cK,L,bO,gQ,gR,gS,gT int32
var gU,gV,d9,gW,ea,r,N,ju,bP,eb,gX,gY,aC,jv,jw,gZ int32
var bQ,bg,ec,jx,bh,jy,cL,o,bi,bR,cM,g0,g1,bj,jz,g2 int32
var jA,jB,g3,cN,af,aD,jC,g4,g5,ed,g6,g7,ee,ef,eg,jD int32
var g8,g9,ha,jE,A,aE,hb,cO,O,bS,hc,hd,he,hf,hg,hh int32
var eh,hi,ei,P,H,ej,hj,bT,bU,hk,hl,hm,hn,ho,hp,cP int32
var cQ,cR,cS,cT,jF,bV,ek,hq,hr,aF,jG,jH,hs,bW,bk,el int32
var em,jI,bl,jJ,cU,p,bm,bX,cV,ht,hu,bn,jK,hv,jL,jM int32
var hw,cW,ag,aG,jN,hx,hy,en,hz,hA,eo,ep,eq,jO,hB,hC int32
var hD,jP,B,bo,hE,er,aH,cX,hF,hG,hH,es,hI,et,aI,I int32
var jQ,bY,eu,hJ,hK,aJ,jR,jS,hL,bZ,bp,ev,jT,bq,jU,cY int32
var q,br,b0,cZ,hM,hN,bs,jV,hO,jW,jX,hP,c0,ah,aK,jY int32
var hQ,hR,ew,hS,hT,ex,ey,ez,jZ,hU,hV,hW,j0,C,bt,hX int32
var eA,aL,c1,hY,hZ,h0,eB,h1,eC,ai,aM,c2,h2,h3,h4,h5 int32
var h6,e int32
_=ji
b1=0
h7=m.G0
eD=16
b=h7-eD
m.G0=b
*_i32(a,uint32(b)+8)=l6
*_i32(a,uint32(b)+12)=l4
h8=int32(*_u8(a,uint32(l0)))
*_i32(a,uint32(b)+4)=b1
*_i32(a,uint32(b))=b1
eE=l2&2
eF=l2&65535
d=int32(uint32(l2)>>(uint(eD)%32))
c=l0+h8<<1
b2=b1
b3=b1
Z:if b2!=0{D=b2
goto z
}
bn:c3= *_i32(a,uint32(b)+4)
h9= *_i32(a,uint32(b)+12)
if c3==h9{goto bo
}
eG=1
*_i32(a,uint32(b)+4)=c3+eG
J=int32(*_u16(a,uint32(l3+c3<<(uint(eG)%32))))
if uint32(J)<=383{goto bp
}
eJ=base.B2i32(J&65472!=8192)
if eJ==0{goto bq
}
if eJ==0{goto br
}
if J==65534{Q=3
goto aa
}
if J==65535{goto bs
}
eK=1
bt:aN=eK
H:if uint32(aN)<4096{Q=aN
goto aa
}
D=aN&64512
z:if b3!=0{U=b3
goto A
}
bu:db= *_i32(a,uint32(b))
im= *_i32(a,uint32(b)+8)
if db==im{goto bv
}
eX=1
*_i32(a,uint32(b))=db+eX
K=int32(*_u16(a,uint32(l5+db<<(uint(eX)%32))))
if uint32(K)<=383{goto bw
}
e0=base.B2i32(K&65472!=8192)
if e0==0{goto bx
}
if e0==0{goto by
}
if K==65534{S=3
goto ab
}
if K==65535{goto bz
}
e1=1
bA:aR=e1
I:if uint32(aR)<4096{S=aR
goto ab
}
U=aR&64512
A:if D==U{goto bB
}
fe=65535
ff=D&fe
fg=U&fe
if ff!=fg{goto bC
}
if D==2{goto ac
}
fi=16
b2=int32(uint32(D)>>(uint(fi)%32))
b3=int32(uint32(U)>>(uint(fi)%32))
goto Z
a:m.G0=b+16
return e
bD:bw=l2&61440
if bw==0{goto J
}
cc=0
*_i32(a,uint32(b)+4)=cc
*_i32(a,uint32(b))=cc
cd=cc
ce=cc
ad:if cd!=0{i=cd
goto l
}
ae:dj= *_i32(a,uint32(b)+4)
iy= *_i32(a,uint32(b)+12)
if dj==iy{goto bE
}
fj=1
*_i32(a,uint32(b)+4)=dj+fj
V=int32(*_u16(a,uint32(l3+dj<<(uint(fj)%32))))
if uint32(V)<=383{goto bF
}
fk=base.B2i32(V&65472!=8192)
if fk==0{goto bG
}
if fk==0{goto bH
}
if V==65534{an=3
goto af
}
if V==65535{goto bI
}
fl=1
bJ:aV=fl
K:if uint32(aV)<4096{an=aV
goto af
}
dk=aV&992
if uint32(dk)<384{goto bK
}
fm=dk<<16+2097344
bL:i=fm
l:if ce!=0{w=ce
goto m
}
ag:du= *_i32(a,uint32(b))
iK= *_i32(a,uint32(b)+8)
if du==iK{goto bM
}
fB=1
*_i32(a,uint32(b))=du+fB
X=int32(*_u16(a,uint32(l5+du<<(uint(fB)%32))))
if uint32(X)<=383{goto bN
}
fC=base.B2i32(X&65472!=8192)
if fC==0{goto bO
}
if fC==0{goto bP
}
if X==65534{ap=3
goto ah
}
if X==65535{goto bQ
}
fD=1
bR:aZ=fD
L:if uint32(aZ)<4096{ap=aZ
goto ah
}
dv=aZ&992
if uint32(dv)<384{goto bS
}
fE=dv<<16+2097344
bT:w=fE
m:if i==w{goto bU
}
fT=65535
fU=i&fT
fV=w&fT
if fU!=fV{goto bV
}
if i==2{goto J
}
fW=16
cd=int32(uint32(i)>>(uint(fW)%32))
ce=int32(uint32(w)>>(uint(fW)%32))
goto ad
bW:D=b7
goto z
bo:D=2
goto z
aa:if uint32(d)<uint32(Q){goto bX
}
c4=b+4
c5=b+12
if uint32(Q-3072)<4294965248{s=Q
goto b
}
if 2048<=uint32(Q){goto bY
}
aO= *_i32(a,uint32(c5))
if J!=0{goto ai
}
if 0<=aO{goto ai
}
ie= *_i32(a,uint32(c4))
*_i32(a,uint32(c5))=ie-1
ak=2
aj:if ak==1{goto bZ
}
da=ak&65535
if 4096<=uint32(da){b7=ak& -67044352
goto ak
}
if uint32(d)<uint32(da){b7=ak& -458760
goto ak
}
if uint32(da)<=3071{goto b0
}
eW=0
b1:b7=eW
ak:if b7==0{goto bn
}
goto bW
bp:eH=J<<1
eI=int32(*_u16(a,uint32(l1+eH)))
if eI!=0{D=eI
goto z
}
if eE==0{goto b2
}
if!(uint32((J-58)&65535)<=65525){e= -2
goto a
}
b2:ia=int32(*_u16(a,uint32(c+eH)))
aN=ia
goto H
bq:ib=int32(*_u16(a,uint32(c+J<<1-15616)))
aN=ib
goto H
br:ic=int32(*_u16(a,uint32(c+J<<1-15616)))
aN=ic
goto H
bs:eK=64680
goto bt
bX:D=Q&4088
goto z
b:ak=s
goto aj
bY:id= *_i32(a,uint32(c+Q&1023<<1+896))
ak=id
goto aj
ai:b4=Q&1023+448
f= *_i32(a,uint32(c4))
if f==aO{c7=b4
goto al
}
aP=f+1
if l3!=0{goto b3
}
b5=int32(*_u8(a,uint32(0+f)))
eL=base.I32_extend8_s(b5)
if 0<=eL{b6=b5
goto am
}
if uint32((eL+58)&255)<252{goto M
}
if aP==aO{goto M
}
eM=int32(*_i8(a,uint32(f+1)))
if-65<eM{goto M
}
R=eM&255+b5<<6-12416
aj=f+2
p:ij=int32(*_u16(a,uint32(c+b4<<1)))
eP=b4
eQ=ij
b4:c6=int32(uint32(eQ)>>9)+eP
eR=int32(*_u16(a,uint32(c+c6<<1)))
eS=eR&511
if eS<R{eP=c6
eQ=eR
goto b4
}
if R!=eS{c7=b4
goto al
}
*_i32(a,uint32(c4))=aj
c7=c6
al:c8=1
c9=c+c7<<(uint(c8)%32)
ik=int32(*_u16(a,uint32(c9)))
eT=int32(uint32(ik)>>9)
if eT==c8{s=c8
goto b
}
eU=2
eV=int32(*_u16(a,uint32(c9+eU)))
if eT==eU{s=eV
goto b
}
il=int32(*_u16(a,uint32(c9+4)))
s=il<<16|eV
goto b
am:if b6!=0{goto b5
}
if 0<=aO{goto b6
}
*_i32(a,uint32(c5))=f
R= -1
aj=aP
goto p
b3:bu=int32(*_u16(a,uint32(l3+f<<1)))
if uint32(bu)<384{b6=bu
goto am
}
if bu&65472==8192{goto b7
}
if 65533<uint32(bu){R= -1
aj=aP
goto p
}
s=1
goto b
b7:R=bu-7808
aj=aP
goto p
M:aQ=1
if base.B2i32(aO<=f+2)&base.B2i32(0<=aO)!=0{s=aQ
goto b
}
switch b5-226{case 0:goto b8
default:s=aQ
goto b
case 13:goto b9
}
an:R=eO
aj=f+3
goto p
b9:ih=int32(*_u8(a,uint32(f+1)))
if ih!=191{s=aQ
goto b
}
ii=int32(*_u8(a,uint32(f+2)))
if ii&254!=190{s=aQ
goto b
}
eO= -1
goto an
b8:ig=int32(*_u8(a,uint32(f+1)))
if ig!=128{s=aQ
goto b
}
eN=int32(*_i8(a,uint32(f+2)))
if-65<eN{s=aQ
goto b
}
eO=eN&255|256
goto an
b5:R=b6
aj=aP
goto p
b6:R=b6
aj=aP
goto p
bZ:e= -2
goto a
b0:eW=ak
goto b1
ca:U=cb
goto A
bv:U=2
goto A
ab:if uint32(d)<uint32(S){goto cb
}
dc=b+8
if uint32(S-3072)<4294965248{t=S
goto c
}
if 2048<=uint32(S){goto cc
}
aS= *_i32(a,uint32(dc))
if K!=0{goto ao
}
if 0<=aS{goto ao
}
ir= *_i32(a,uint32(b))
*_i32(a,uint32(dc))=ir-1
am=2
ap:if am==1{goto cd
}
dh=am&65535
if 4096<=uint32(dh){cb=am& -67044352
goto aq
}
if uint32(d)<uint32(dh){cb=am& -458760
goto aq
}
if uint32(dh)<=3071{goto ce
}
fd=0
cf:cb=fd
aq:if cb==0{goto bu
}
goto ca
bw:eY=K<<1
eZ=int32(*_u16(a,uint32(l1+eY)))
if eZ!=0{U=eZ
goto A
}
if eE==0{goto cg
}
if!(uint32((K-58)&65535)<=65525){e= -2
goto a
}
cg:in=int32(*_u16(a,uint32(c+eY)))
aR=in
goto I
bx:io=int32(*_u16(a,uint32(c+K<<1-15616)))
aR=io
goto I
by:ip=int32(*_u16(a,uint32(c+K<<1-15616)))
aR=ip
goto I
bz:e1=64680
goto bA
cb:U=S&4088
goto A
c:am=t
goto ap
cc:iq= *_i32(a,uint32(c+S&1023<<1+896))
am=iq
goto ap
ao:b8=S&1023+448
g= *_i32(a,uint32(b))
if g==aS{de=b8
goto ar
}
aT=g+1
if l5!=0{goto ch
}
b9=int32(*_u8(a,uint32(0+g)))
e2=base.I32_extend8_s(b9)
if 0<=e2{ca=b9
goto as
}
if uint32((e2+58)&255)<252{goto N
}
if aT==aS{goto N
}
e3=int32(*_i8(a,uint32(g+1)))
if-65<e3{goto N
}
T=e3&255+b9<<6-12416
al=g+2
q:iv=int32(*_u16(a,uint32(c+b8<<1)))
e6=b8
e7=iv
ci:dd=int32(uint32(e7)>>9)+e6
e8=int32(*_u16(a,uint32(c+dd<<1)))
e9=e8&511
if e9<T{e6=dd
e7=e8
goto ci
}
if T!=e9{de=b8
goto ar
}
*_i32(a,uint32(b))=al
de=dd
ar:df=1
dg=c+de<<(uint(df)%32)
iw=int32(*_u16(a,uint32(dg)))
fa=int32(uint32(iw)>>9)
if fa==df{t=df
goto c
}
fb=2
fc=int32(*_u16(a,uint32(dg+fb)))
if fa==fb{t=fc
goto c
}
ix=int32(*_u16(a,uint32(dg+4)))
t=ix<<16|fc
goto c
as:if ca!=0{goto cj
}
if 0<=aS{goto ck
}
*_i32(a,uint32(dc))=g
T= -1
al=aT
goto q
ch:bv=int32(*_u16(a,uint32(l5+g<<1)))
if uint32(bv)<384{ca=bv
goto as
}
if bv&65472==8192{goto cl
}
if 65533<uint32(bv){T= -1
al=aT
goto q
}
t=1
goto c
cl:T=bv-7808
al=aT
goto q
N:aU=1
if base.B2i32(aS<=g+2)&base.B2i32(0<=aS)!=0{t=aU
goto c
}
switch b9-226{case 0:goto cm
default:t=aU
goto c
case 13:goto cn
}
at:T=e5
al=g+3
goto q
cn:it=int32(*_u8(a,uint32(g+1)))
if it!=191{t=aU
goto c
}
iu=int32(*_u8(a,uint32(g+2)))
if iu&254!=190{t=aU
goto c
}
e5= -1
goto at
cm:is=int32(*_u8(a,uint32(g+1)))
if is!=128{t=aU
goto c
}
e4=int32(*_i8(a,uint32(g+2)))
if-65<e4{t=aU
goto c
}
e5=e4&255|256
goto at
cj:T=ca
al=aT
goto q
ck:T=ca
al=aT
goto q
cd:e= -2
goto a
ce:fd=am
goto cf
ac:goto bD
bB:di=0
if base.B2i32(D==2)==di{b2=di
b3=di
goto Z
}
goto ac
bC:if uint32(ff)<uint32(fg){goto co
}
fh=1
cp:e=fh
goto a
co:fh= -1
goto cp
J:if l2&1024==0{goto O
}
cl=0
cm=cl
cn=cl
co=cl
cp=cl
au:if cm!=0{G=cm
au=co
goto B
}
iW= *_i32(a,uint32(b)+12)
bz=co
dF=iW
cq:if bz==dF{goto cr
}
fY=1
fZ=bz+fY
*_i32(a,uint32(b)+4)=fZ
ar=int32(*_u16(a,uint32(l3+bz<<(uint(fY)%32))))
if uint32(ar)<=383{goto cs
}
if ar&65472==8192{goto ct
}
if ar==65534{a3=3
goto cu
}
if ar==65535{goto cv
}
f0=1
cw:bA=f0
av:if 3071<uint32(bA){at=bA
cu=fZ
gc=dF
goto cx
}
a3=bA
cu:dG=b+4
dH=b+12
if uint32(a3-3072)<4294965248{x=a3
goto d
}
if 2048<=uint32(a3){goto cy
}
a4= *_i32(a,uint32(dH))
if ar!=0{goto aw
}
if 0<=a4{goto aw
}
i0= *_i32(a,uint32(dG))
*_i32(a,uint32(dH))=i0-1
aa=2
ax:ct= *_i32(a,uint32(b)+12)
bC= *_i32(a,uint32(b)+4)
if 65535<uint32(aa){goto cz
}
at=aa
cu=bC
gc=ct
cx:if 4096<=uint32(at){goto cA
}
if uint32(at)<=uint32(d){goto cB
}
G=8
au=cu
B:if cp!=0{ay=cn
ad=cp
goto C
}
i7= *_i32(a,uint32(b)+8)
bF=cn
dO=i7
cC:if bF==dO{goto cD
}
gf=1
gg=bF+gf
*_i32(a,uint32(b))=gg
av=int32(*_u16(a,uint32(l5+bF<<(uint(gf)%32))))
if uint32(av)<=383{goto cE
}
if av&65472==8192{goto cF
}
if av==65534{a7=3
goto cG
}
if av==65535{goto cH
}
gh=1
cI:bG=gh
ay:if 3071<uint32(bG){ax=bG
cA=gg
gu=dO
goto cJ
}
a7=bG
cG:dP=b+8
if uint32(a7-3072)<4294965248{y=a7
goto e
}
if 2048<=uint32(a7){goto cK
}
a8= *_i32(a,uint32(dP))
if av!=0{goto az
}
if 0<=a8{goto az
}
jb= *_i32(a,uint32(b))
*_i32(a,uint32(dP))=jb-1
ac=2
aA:cz= *_i32(a,uint32(b)+8)
bI= *_i32(a,uint32(b))
if 65535<uint32(ac){goto cL
}
ax=ac
cA=bI
gu=cz
cJ:if 4096<=uint32(ax){goto cM
}
if uint32(ax)<=uint32(d){goto cN
}
ay=cA
ad=8
C:if G==ad{goto cO
}
gx=65535
dX=G&gx
dY=ad&gx
if dX!=dY{goto cP
}
if G==2{goto O
}
gA=16
cm=int32(uint32(G)>>(uint(gA)%32))
cn=ay
co=au
cp=int32(uint32(ad)>>(uint(gA)%32))
goto au
cQ:if uint32(fU)<uint32(fV){goto cR
}
fX=1
cS:e=fX
goto a
cT:i=E&65012704+2097184
goto l
bE:i=2
goto l
af:fn=192
if uint32(d)<uint32(an){i=fn
goto l
}
dl=b+4
dm=b+12
if uint32(an-3072)<4294965248{u=an
goto f
}
if 2048<=uint32(an){goto cU
}
aW= *_i32(a,uint32(dm))
if V!=0{goto aB
}
if 0<=aW{goto aB
}
iD= *_i32(a,uint32(dl))
*_i32(a,uint32(dm))=iD-1
E=2
aC:if uint32(E)<=65535{goto cV
}
fA=E&65535
if uint32(fA)<=4095{goto cW
}
goto cT
bF:iz=int32(*_u16(a,uint32(c+V<<1)))
aV=iz
goto K
bG:iA=int32(*_u16(a,uint32(c+V<<1-15616)))
aV=iA
goto K
bH:iB=int32(*_u16(a,uint32(c+V<<1-15616)))
aV=iB
goto K
bI:fl=64680
goto bJ
bK:fm=dk+32
goto bL
f:E=u
goto aC
cU:iC= *_i32(a,uint32(c+an&1023<<1+896))
E=iC
goto aC
aB:cf=an&1023+448
h= *_i32(a,uint32(dl))
if h==aW{do=cf
goto aD
}
aX=h+1
if l3!=0{goto cX
}
cg=int32(*_u8(a,uint32(0+h)))
fo=base.I32_extend8_s(cg)
if 0<=fo{ch=cg
goto aE
}
if uint32((fo+58)&255)<252{goto P
}
if aX==aW{goto P
}
fp=int32(*_i8(a,uint32(h+1)))
if-65<fp{goto P
}
W=fp&255+cg<<6-12416
ao=h+2
r:iH=int32(*_u16(a,uint32(c+cf<<1)))
fs=cf
ft=iH
cY:dn=int32(uint32(ft)>>9)+fs
fu=int32(*_u16(a,uint32(c+dn<<1)))
fv=fu&511
if fv<W{fs=dn
ft=fu
goto cY
}
if W!=fv{do=cf
goto aD
}
*_i32(a,uint32(dl))=ao
do=dn
aD:dp=1
dq=c+do<<(uint(dp)%32)
iI=int32(*_u16(a,uint32(dq)))
fw=int32(uint32(iI)>>9)
if fw==dp{u=dp
goto f
}
fx=2
fy=int32(*_u16(a,uint32(dq+fx)))
if fw==fx{u=fy
goto f
}
iJ=int32(*_u16(a,uint32(dq+4)))
u=iJ<<16|fy
goto f
aE:if ch!=0{goto cZ
}
if 0<=aW{goto c0
}
*_i32(a,uint32(dm))=h
W= -1
ao=aX
goto r
cX:bx=int32(*_u16(a,uint32(l3+h<<1)))
if uint32(bx)<384{ch=bx
goto aE
}
if bx&65472==8192{goto c1
}
if 65533<uint32(bx){W= -1
ao=aX
goto r
}
u=1
goto f
c1:W=bx-7808
ao=aX
goto r
P:aY=1
if base.B2i32(aW<=h+2)&base.B2i32(0<=aW)!=0{u=aY
goto f
}
switch cg-226{case 0:goto c2
default:u=aY
goto f
case 13:goto c3
}
aF:W=fr
ao=h+3
goto r
c3:iF=int32(*_u8(a,uint32(h+1)))
if iF!=191{u=aY
goto f
}
iG=int32(*_u8(a,uint32(h+2)))
if iG&254!=190{u=aY
goto f
}
fr= -1
goto aF
c2:iE=int32(*_u8(a,uint32(h+1)))
if iE!=128{u=aY
goto f
}
fq=int32(*_i8(a,uint32(h+2)))
if-65<fq{u=aY
goto f
}
fr=fq&255|256
goto aF
cZ:W=ch
ao=aX
goto r
c0:W=ch
ao=aX
goto r
cV:if 4096<=uint32(E){goto c4
}
if uint32(d)<uint32(E){i=fn
goto l
}
if uint32(E)<=3071{goto c5
}
ds=0
c6:if ds==0{goto ae
}
i=ds
goto l
c4:dr=E&992
if uint32(dr)<384{goto c7
}
fz=dr<<16+2097344
c8:i=fz
goto l
c7:fz=dr+32
goto c8
c5:ds=E
goto c6
cW:if uint32(d)<uint32(fA){goto c9
}
dt=0
da:if dt==0{goto ae
}
i=dt
goto l
c9:dt=12583104
goto da
db:w=F&65012704+2097184
goto m
bM:w=2
goto m
ah:fF=192
if uint32(d)<uint32(ap){w=fF
goto m
}
dw=b+8
if uint32(ap-3072)<4294965248{v=ap
goto g
}
if 2048<=uint32(ap){goto dc
}
a0= *_i32(a,uint32(dw))
if X!=0{goto aG
}
if 0<=a0{goto aG
}
iP= *_i32(a,uint32(b))
*_i32(a,uint32(dw))=iP-1
F=2
aH:if uint32(F)<=65535{goto dd
}
fS=F&65535
if uint32(fS)<=4095{goto de
}
goto db
bN:iL=int32(*_u16(a,uint32(c+X<<1)))
aZ=iL
goto L
bO:iM=int32(*_u16(a,uint32(c+X<<1-15616)))
aZ=iM
goto L
bP:iN=int32(*_u16(a,uint32(c+X<<1-15616)))
aZ=iN
goto L
bQ:fD=64680
goto bR
bS:fE=dv+32
goto bT
g:F=v
goto aH
dc:iO= *_i32(a,uint32(c+ap&1023<<1+896))
F=iO
goto aH
aG:ci=ap&1023+448
j= *_i32(a,uint32(b))
if j==a0{dy=ci
goto aI
}
a1=j+1
if l5!=0{goto df
}
cj=int32(*_u8(a,uint32(0+j)))
fG=base.I32_extend8_s(cj)
if 0<=fG{ck=cj
goto aJ
}
if uint32((fG+58)&255)<252{goto Q
}
if a1==a0{goto Q
}
fH=int32(*_i8(a,uint32(j+1)))
if-65<fH{goto Q
}
Y=fH&255+cj<<6-12416
aq=j+2
s:iT=int32(*_u16(a,uint32(c+ci<<1)))
fK=ci
fL=iT
dg:dx=int32(uint32(fL)>>9)+fK
fM=int32(*_u16(a,uint32(c+dx<<1)))
fN=fM&511
if fN<Y{fK=dx
fL=fM
goto dg
}
if Y!=fN{dy=ci
goto aI
}
*_i32(a,uint32(b))=aq
dy=dx
aI:dz=1
dA=c+dy<<(uint(dz)%32)
iU=int32(*_u16(a,uint32(dA)))
fO=int32(uint32(iU)>>9)
if fO==dz{v=dz
goto g
}
fP=2
fQ=int32(*_u16(a,uint32(dA+fP)))
if fO==fP{v=fQ
goto g
}
iV=int32(*_u16(a,uint32(dA+4)))
v=iV<<16|fQ
goto g
aJ:if ck!=0{goto dh
}
if 0<=a0{goto di
}
*_i32(a,uint32(dw))=j
Y= -1
aq=a1
goto s
df:by=int32(*_u16(a,uint32(l5+j<<1)))
if uint32(by)<384{ck=by
goto aJ
}
if by&65472==8192{goto dj
}
if 65533<uint32(by){Y= -1
aq=a1
goto s
}
v=1
goto g
dj:Y=by-7808
aq=a1
goto s
Q:a2=1
if base.B2i32(a0<=j+2)&base.B2i32(0<=a0)!=0{v=a2
goto g
}
switch cj-226{case 0:goto dk
default:v=a2
goto g
case 13:goto dl
}
aK:Y=fJ
aq=j+3
goto s
dl:iR=int32(*_u8(a,uint32(j+1)))
if iR!=191{v=a2
goto g
}
iS=int32(*_u8(a,uint32(j+2)))
if iS&254!=190{v=a2
goto g
}
fJ= -1
goto aK
dk:iQ=int32(*_u8(a,uint32(j+1)))
if iQ!=128{v=a2
goto g
}
fI=int32(*_i8(a,uint32(j+2)))
if-65<fI{v=a2
goto g
}
fJ=fI&255|256
goto aK
dh:Y=ck
aq=a1
goto s
di:Y=ck
aq=a1
goto s
dd:if 4096<=uint32(F){goto dm
}
if uint32(d)<uint32(F){w=fF
goto m
}
if uint32(F)<=3071{goto dn
}
dC=0
do:if dC==0{goto ag
}
w=dC
goto m
dm:dB=F&992
if uint32(dB)<384{goto dp
}
fR=dB<<16+2097344
dq:w=fR
goto m
dp:fR=dB+32
goto dq
dn:dC=F
goto do
de:if uint32(d)<uint32(fS){goto dr
}
dD=0
ds:if dD==0{goto ag
}
w=dD
goto m
dr:dD=12583104
goto ds
bU:dE=0
if base.B2i32(i==2)==dE{cd=dE
ce=dE
goto ad
}
goto J
bV:if l2&2048==0{goto cQ
}
e= -2
goto a
cR:fX= -1
goto cS
O:if uint32(eF)<8192{goto dt
}
bb=l2&1536
ji=base.B2i32(bb==512)
if bb==512{goto du
}
dZ=32
dv:if bb==512{goto dw
}
d0=458759
dx:if bb==512{goto dy
}
d1=2097184
dz:cC=0
cD=cC
cE=cC
cF=cC
cG=cC
aL:if cD!=0{r=cD
N=cF
goto n
}
jj= *_i32(a,uint32(b)+12)
bL=cF
d2=jj
dA:if bL==d2{goto dB
}
gB=1
gC=bL+gB
*_i32(a,uint32(b)+4)=gC
az=int32(*_u16(a,uint32(l3+bL<<(uint(gB)%32))))
if uint32(az)<=383{goto dC
}
if az&65472==8192{goto dD
}
if az==65534{bc=3
goto dE
}
if az==65535{goto dF
}
gD=1
dG:bM=gD
aM:if 3071<uint32(bM){L=bM
bO=gC
gQ=d2
goto dH
}
bc=bM
dE:d3=b+4
d4=b+12
if uint32(bc-3072)<4294965248{z=bc
goto h
}
if 2048<=uint32(bc){goto dI
}
bd= *_i32(a,uint32(d4))
if az!=0{goto aN
}
if 0<=bd{goto aN
}
jn= *_i32(a,uint32(d3))
*_i32(a,uint32(d4))=jn-1
aB=2
aO:gP= *_i32(a,uint32(b)+12)
cK= *_i32(a,uint32(b)+4)
if 65535<uint32(aB){goto dJ
}
L=aB
bO=cK
gQ=gP
dH:if 4096<=uint32(L){goto dK
}
if uint32(L)<=uint32(d){goto dL
}
r=L&7|dZ
N=bO
n:if cG!=0{P=cE
H=cG
goto o
}
ju= *_i32(a,uint32(b)+8)
bP=cE
eb=ju
dM:if bP==eb{goto dN
}
gX=1
gY=bP+gX
*_i32(a,uint32(b))=gY
aC=int32(*_u16(a,uint32(l5+bP<<(uint(gX)%32))))
if uint32(aC)<=383{goto dO
}
if aC&65472==8192{goto dP
}
if aC==65534{bg=3
goto dQ
}
if aC==65535{goto dR
}
gZ=1
dS:bQ=gZ
aP:if 3071<uint32(bQ){O=bQ
bS=gY
hc=eb
goto dT
}
bg=bQ
dQ:ec=b+8
if uint32(bg-3072)<4294965248{A=bg
goto i
}
if 2048<=uint32(bg){goto dU
}
bh= *_i32(a,uint32(ec))
if aC!=0{goto aQ
}
if 0<=bh{goto aQ
}
jy= *_i32(a,uint32(b))
*_i32(a,uint32(ec))=jy-1
aE=2
aR:hb= *_i32(a,uint32(b)+8)
cO= *_i32(a,uint32(b))
if 65535<uint32(aE){goto dV
}
O=aE
bS=cO
hc=hb
dT:if 4096<=uint32(O){goto dW
}
if uint32(O)<=uint32(d){goto dX
}
P=bS
H=O&7|dZ
o:if r==H{goto dY
}
hj=65535
bT=r&hj
bU=H&hj
if bT!=bU{goto dZ
}
if r==2{goto aS
}
hp=16
cD=int32(uint32(r)>>(uint(hp)%32))
cE=P
cF=N
cG=int32(uint32(H)>>(uint(hp)%32))
goto aL
d0:G=bD
au=bE
goto B
cr:G=2
au=bz
goto B
F:if bD==0{bz=bE
dF=cv
goto cq
}
goto d0
R:bD=dN
bE=cu
cv=gc
goto F
cB:if uint32(at)<=3071{goto d1
}
ge=0
d2:dN=ge
goto R
cz:gd=aa&65535
if 4096<=uint32(gd){goto d3
}
if uint32(gd)<=uint32(d){bD=0
bE=bC
cv=ct
goto F
}
G=524296
au=bC
goto B
cs:iX=int32(*_u16(a,uint32(c+ar<<1)))
bA=iX
goto av
ct:iY=int32(*_u16(a,uint32(c+ar<<1-15616)))
bA=iY
goto av
cv:f0=64680
goto cw
d:aa=x
goto ax
cy:iZ= *_i32(a,uint32(c+a3&1023<<1+896))
aa=iZ
goto ax
aw:cq=a3&1023+448
k= *_i32(a,uint32(dG))
if k==a4{dJ=cq
goto aT
}
a5=k+1
if l3!=0{goto d4
}
cr=int32(*_u8(a,uint32(0+k)))
f1=base.I32_extend8_s(cr)
if 0<=f1{cs=cr
goto aU
}
if uint32((f1+58)&255)<252{goto S
}
if a5==a4{goto S
}
f2=int32(*_i8(a,uint32(k+1)))
if-65<f2{goto S
}
Z=f2&255+cr<<6-12416
as=k+2
t:i4=int32(*_u16(a,uint32(c+cq<<1)))
f5=cq
f6=i4
d5:dI=int32(uint32(f6)>>9)+f5
f7=int32(*_u16(a,uint32(c+dI<<1)))
f8=f7&511
if f8<Z{f5=dI
f6=f7
goto d5
}
if Z!=f8{dJ=cq
goto aT
}
*_i32(a,uint32(dG))=as
dJ=dI
aT:dK=1
dL=c+dJ<<(uint(dK)%32)
i5=int32(*_u16(a,uint32(dL)))
f9=int32(uint32(i5)>>9)
if f9==dK{x=dK
goto d
}
ga=2
gb=int32(*_u16(a,uint32(dL+ga)))
if f9==ga{x=gb
goto d
}
i6=int32(*_u16(a,uint32(dL+4)))
x=i6<<16|gb
goto d
aU:if cs!=0{goto d6
}
if 0<=a4{goto d7
}
*_i32(a,uint32(dH))=k
Z= -1
as=a5
goto t
d4:bB=int32(*_u16(a,uint32(l3+k<<1)))
if uint32(bB)<384{cs=bB
goto aU
}
if bB&65472==8192{goto d8
}
if 65533<uint32(bB){Z= -1
as=a5
goto t
}
x=1
goto d
d8:Z=bB-7808
as=a5
goto t
S:a6=1
if base.B2i32(a4<=k+2)&base.B2i32(0<=a4)!=0{x=a6
goto d
}
switch cr-226{case 0:goto d9
default:x=a6
goto d
case 13:goto ea
}
aV:Z=f4
as=k+3
goto t
ea:i2=int32(*_u8(a,uint32(k+1)))
if i2!=191{x=a6
goto d
}
i3=int32(*_u8(a,uint32(k+2)))
if i3&254!=190{x=a6
goto d
}
f4= -1
goto aV
d9:i1=int32(*_u8(a,uint32(k+1)))
if i1!=128{x=a6
goto d
}
f3=int32(*_i8(a,uint32(k+2)))
if-65<f3{x=a6
goto d
}
f4=f3&255|256
goto aV
d6:Z=cs
as=a5
goto t
d7:Z=cs
as=a5
goto t
cA:dM=at&24
if bw==0{dN=dM
goto R
}
if uint32(at&896)<384{dN=dM
goto R
}
G=dM|524288
au=cu
goto B
d3:if bw!=0{goto eb
}
if!(67108863<uint32(aa)){bD=aa&24
bE=bC
cv=ct
goto F
}
eb:bD=aa&1572888
bE=bC
cv=ct
goto F
d1:ge=at
goto d2
ec:ay=bJ
ad=bK
goto C
cD:ay=bF
ad=2
goto C
G:if bK==0{bF=bJ
dO=cB
goto cC
}
goto ec
T:bJ=cA
bK=dV
cB=gu
goto G
cN:if uint32(ax)<=3071{goto ed
}
gw=0
ee:dV=gw
goto T
cL:gv=ac&65535
if 4096<=uint32(gv){goto ef
}
if uint32(gv)<=uint32(d){bJ=bI
bK=0
cB=cz
goto G
}
ay=bI
ad=524296
goto C
cE:i8=int32(*_u16(a,uint32(c+av<<1)))
bG=i8
goto ay
cF:i9=int32(*_u16(a,uint32(c+av<<1-15616)))
bG=i9
goto ay
cH:gh=64680
goto cI
e:ac=y
goto aA
cK:ja= *_i32(a,uint32(c+a7&1023<<1+896))
ac=ja
goto aA
az:cw=a7&1023+448
l= *_i32(a,uint32(b))
if l==a8{dR=cw
goto aW
}
a9=l+1
if l5!=0{goto eg
}
cx=int32(*_u8(a,uint32(0+l)))
gi=base.I32_extend8_s(cx)
if 0<=gi{cy=cx
goto aX
}
if uint32((gi+58)&255)<252{goto U
}
if a9==a8{goto U
}
gj=int32(*_i8(a,uint32(l+1)))
if-65<gj{goto U
}
ab=gj&255+cx<<6-12416
aw=l+2
u:jf=int32(*_u16(a,uint32(c+cw<<1)))
gm=cw
gn=jf
eh:dQ=int32(uint32(gn)>>9)+gm
gp=int32(*_u16(a,uint32(c+dQ<<1)))
gq=gp&511
if gq<ab{gm=dQ
gn=gp
goto eh
}
if ab!=gq{dR=cw
goto aW
}
*_i32(a,uint32(b))=aw
dR=dQ
aW:dS=1
dT=c+dR<<(uint(dS)%32)
jg=int32(*_u16(a,uint32(dT)))
gr=int32(uint32(jg)>>9)
if gr==dS{y=dS
goto e
}
gs=2
gt=int32(*_u16(a,uint32(dT+gs)))
if gr==gs{y=gt
goto e
}
jh=int32(*_u16(a,uint32(dT+4)))
y=jh<<16|gt
goto e
aX:if cy!=0{goto ei
}
if 0<=a8{goto ej
}
*_i32(a,uint32(dP))=l
ab= -1
aw=a9
goto u
eg:bH=int32(*_u16(a,uint32(l5+l<<1)))
if uint32(bH)<384{cy=bH
goto aX
}
if bH&65472==8192{goto ek
}
if 65533<uint32(bH){ab= -1
aw=a9
goto u
}
y=1
goto e
ek:ab=bH-7808
aw=a9
goto u
U:ba=1
if base.B2i32(a8<=l+2)&base.B2i32(0<=a8)!=0{y=ba
goto e
}
switch cx-226{case 0:goto el
default:y=ba
goto e
case 13:goto em
}
aY:ab=gl
aw=l+3
goto u
em:jd=int32(*_u8(a,uint32(l+1)))
if jd!=191{y=ba
goto e
}
je=int32(*_u8(a,uint32(l+2)))
if je&254!=190{y=ba
goto e
}
gl= -1
goto aY
el:jc=int32(*_u8(a,uint32(l+1)))
if jc!=128{y=ba
goto e
}
gk=int32(*_i8(a,uint32(l+2)))
if-65<gk{y=ba
goto e
}
gl=gk&255|256
goto aY
ei:ab=cy
aw=a9
goto u
ej:ab=cy
aw=a9
goto u
cM:dU=ax&24
if bw==0{dV=dU
goto T
}
if uint32(ax&896)<384{dV=dU
goto T
}
ay=cA
ad=dU|524288
goto C
ef:if bw!=0{goto en
}
if!(67108863<uint32(ac)){bJ=bI
bK=ac&24
cB=cz
goto G
}
en:bJ=bI
bK=ac&1572888
cB=cz
goto G
ed:gw=ax
goto ee
cO:dW=0
if base.B2i32(G==2)==dW{cm=dW
cn=ay
co=au
cp=dW
goto au
}
goto O
cP:if l2&256==0{goto eo
}
if uint32(dX)<uint32(dY){goto ep
}
gz= -1
eq:e=gz
goto a
eo:if uint32(dX)<uint32(dY){goto er
}
gy=1
es:e=gy
goto a
er:gy= -1
goto es
ep:gz=1
goto eq
dt:e=0
goto a
du:dZ=40
goto dv
dw:d0=2031647
goto dx
dy:d1=2621480
goto dz
et:if uint32(eF)<12288{goto eu
}
cP=0
cQ=cP
cR=cP
cS=cP
cT=cP
aZ:if cT!=0{aI=cQ
I=cT
goto D
}
jF= *_i32(a,uint32(b)+12)
bV=cQ
ek=jF
ev:if bV==ek{goto ew
}
hq=1
hr=bV+hq
*_i32(a,uint32(b)+4)=hr
aF=int32(*_u16(a,uint32(l3+bV<<(uint(hq)%32))))
if uint32(aF)<=383{goto ex
}
if aF&65472==8192{goto ey
}
if aF==65534{bk=3
goto ez
}
if aF==65535{goto eA
}
hs=1
eB:bW=hs
a0:if 3071<uint32(bW){aH=bW
cX=hr
hF=ek
goto eC
}
bk=bW
ez:el=b+4
em=b+12
if uint32(bk-3072)<4294965248{B=bk
goto j
}
if 2048<=uint32(bk){goto eD
}
bl= *_i32(a,uint32(em))
if aF!=0{goto a1
}
if 0<=bl{goto a1
}
jJ= *_i32(a,uint32(el))
*_i32(a,uint32(em))=jJ-1
bo=2
a2:hE= *_i32(a,uint32(b)+12)
er= *_i32(a,uint32(b)+4)
if 65535<uint32(bo){goto eE
}
aH=bo
cX=er
hF=hE
eC:if 4096<=uint32(aH){goto eF
}
if uint32(aH)<=uint32(d){goto eG
}
aI=cX
I=64512
D:if cR!=0{ai=cR
aM=cS
goto E
}
jQ= *_i32(a,uint32(b)+8)
bY=cS
eu=jQ
eH:if bY==eu{goto eI
}
hJ=1
hK=bY+hJ
*_i32(a,uint32(b))=hK
aJ=int32(*_u16(a,uint32(l5+bY<<(uint(hJ)%32))))
if uint32(aJ)<=383{goto eJ
}
if aJ&65472==8192{goto eK
}
if aJ==65534{bp=3
goto eL
}
if aJ==65535{goto eM
}
hL=1
eN:bZ=hL
a3:if 3071<uint32(bZ){aL=bZ
c1=hK
hY=eu
goto eO
}
bp=bZ
eL:ev=b+8
if uint32(bp-3072)<4294965248{C=bp
goto k
}
if 2048<=uint32(bp){goto eP
}
bq= *_i32(a,uint32(ev))
if aJ!=0{goto a4
}
if 0<=bq{goto a4
}
jU= *_i32(a,uint32(b))
*_i32(a,uint32(ev))=jU-1
bt=2
a5:hX= *_i32(a,uint32(b)+8)
eA= *_i32(a,uint32(b))
if 65535<uint32(bt){goto eQ
}
aL=bt
c1=eA
hY=hX
eO:if 4096<=uint32(aL){goto eR
}
if uint32(aL)<=uint32(d){goto eS
}
ai=64512
aM=c1
E:if ai==I{goto eT
}
h2=65535
h3=I&h2
h4=ai&h2
if h3!=h4{goto eU
}
if I==2{goto a6
}
h6=16
cQ=aI
cR=int32(uint32(ai)>>(uint(h6)%32))
cS=aM
cT=int32(uint32(I)>>(uint(h6)%32))
goto aZ
eV:r=ea
N=d9
goto n
dB:r=2
N=bL
goto n
a7:if ea==0{bL=d9
d2=gW
goto dA
}
goto eV
dL:if uint32(L)<=3071{goto eW
}
gV=0
eX:d9=bO
gW=gQ
ea=gV
goto a7
dJ:gU=aB&65535
if 4096<=uint32(gU){goto eY
}
if uint32(gU)<=uint32(d){d9=cK
gW=gP
ea=0
goto a7
}
r=aB&458759|d1
N=cK
goto n
dC:jk=int32(*_u16(a,uint32(c+az<<1)))
bM=jk
goto aM
dD:jl=int32(*_u16(a,uint32(c+az<<1-15616)))
bM=jl
goto aM
dF:gD=64680
goto dG
h:aB=z
goto aO
dI:jm= *_i32(a,uint32(c+bc&1023<<1+896))
aB=jm
goto aO
aN:cH=bc&1023+448
n= *_i32(a,uint32(d3))
if n==bd{d6=cH
goto a8
}
be=n+1
if l3!=0{goto eZ
}
cI=int32(*_u8(a,uint32(0+n)))
gE=base.I32_extend8_s(cI)
if 0<=gE{cJ=cI
goto a9
}
if uint32((gE+58)&255)<252{goto V
}
if be==bd{goto V
}
gF=int32(*_i8(a,uint32(n+1)))
if-65<gF{goto V
}
ae=gF&255+cI<<6-12416
aA=n+2
v:jr=int32(*_u16(a,uint32(c+cH<<1)))
gI=cH
gJ=jr
e0:d5=int32(uint32(gJ)>>9)+gI
gK=int32(*_u16(a,uint32(c+d5<<1)))
gL=gK&511
if gL<ae{gI=d5
gJ=gK
goto e0
}
if ae!=gL{d6=cH
goto a8
}
*_i32(a,uint32(d3))=aA
d6=d5
a8:d7=1
d8=c+d6<<(uint(d7)%32)
js=int32(*_u16(a,uint32(d8)))
gM=int32(uint32(js)>>9)
if gM==d7{z=d7
goto h
}
gN=2
gO=int32(*_u16(a,uint32(d8+gN)))
if gM==gN{z=gO
goto h
}
jt=int32(*_u16(a,uint32(d8+4)))
z=jt<<16|gO
goto h
a9:if cJ!=0{goto e1
}
if 0<=bd{goto e2
}
*_i32(a,uint32(d4))=n
ae= -1
aA=be
goto v
eZ:bN=int32(*_u16(a,uint32(l3+n<<1)))
if uint32(bN)<384{cJ=bN
goto a9
}
if bN&65472==8192{goto e3
}
if 65533<uint32(bN){ae= -1
aA=be
goto v
}
z=1
goto h
e3:ae=bN-7808
aA=be
goto v
V:bf=1
if base.B2i32(bd<=n+2)&base.B2i32(0<=bd)!=0{z=bf
goto h
}
switch cI-226{case 0:goto e4
default:z=bf
goto h
case 13:goto e5
}
ba:ae=gH
aA=n+3
goto v
e5:jp=int32(*_u8(a,uint32(n+1)))
if jp!=191{z=bf
goto h
}
jq=int32(*_u8(a,uint32(n+2)))
if jq&254!=190{z=bf
goto h
}
gH= -1
goto ba
e4:jo=int32(*_u8(a,uint32(n+1)))
if jo!=128{z=bf
goto h
}
gG=int32(*_i8(a,uint32(n+2)))
if-65<gG{z=bf
goto h
}
gH=gG&255|256
goto ba
e1:ae=cJ
aA=be
goto v
e2:ae=cJ
aA=be
goto v
dK:gR=L&896
if bb==512{goto e6
}
if 383<uint32(gR){goto e7
}
gT=32
e8:r=L&7|gT
N=bO
goto n
e6:if 383<uint32(gR){goto e9
}
gS=32
fa:r=L&31|gS
N=bO
goto n
e9:gS=2621472
goto fa
e7:gT=2097184
goto e8
eY:r=aB&d0|2097184
N=cK
goto n
eW:gV=L
goto eX
fb:P=eh
H=ei
goto o
dN:P=bP
H=2
goto o
bb:if ei==0{bP=eh
eb=hi
goto dM
}
goto fb
dX:if uint32(O)<=3071{goto fc
}
hh=0
fd:eh=bS
hi=hc
ei=hh
goto bb
dV:hg=aE&65535
if 4096<=uint32(hg){goto fe
}
if uint32(hg)<=uint32(d){eh=cO
hi=hb
ei=0
goto bb
}
P=cO
H=aE&458759|d1
goto o
dO:jv=int32(*_u16(a,uint32(c+aC<<1)))
bQ=jv
goto aP
dP:jw=int32(*_u16(a,uint32(c+aC<<1-15616)))
bQ=jw
goto aP
dR:gZ=64680
goto dS
i:aE=A
goto aR
dU:jx= *_i32(a,uint32(c+bg&1023<<1+896))
aE=jx
goto aR
aQ:cL=bg&1023+448
o= *_i32(a,uint32(b))
if o==bh{ee=cL
goto bc
}
bi=o+1
if l5!=0{goto ff
}
cM=int32(*_u8(a,uint32(0+o)))
g0=base.I32_extend8_s(cM)
if 0<=g0{cN=cM
goto bd
}
if uint32((g0+58)&255)<252{goto W
}
if bi==bh{goto W
}
g1=int32(*_i8(a,uint32(o+1)))
if-65<g1{goto W
}
af=g1&255+cM<<6-12416
aD=o+2
w:jC=int32(*_u16(a,uint32(c+cL<<1)))
g4=cL
g5=jC
fg:ed=int32(uint32(g5)>>9)+g4
g6=int32(*_u16(a,uint32(c+ed<<1)))
g7=g6&511
if g7<af{g4=ed
g5=g6
goto fg
}
if af!=g7{ee=cL
goto bc
}
*_i32(a,uint32(b))=aD
ee=ed
bc:ef=1
eg=c+ee<<(uint(ef)%32)
jD=int32(*_u16(a,uint32(eg)))
g8=int32(uint32(jD)>>9)
if g8==ef{A=ef
goto i
}
g9=2
ha=int32(*_u16(a,uint32(eg+g9)))
if g8==g9{A=ha
goto i
}
jE=int32(*_u16(a,uint32(eg+4)))
A=jE<<16|ha
goto i
bd:if cN!=0{goto fh
}
if 0<=bh{goto fi
}
*_i32(a,uint32(ec))=o
af= -1
aD=bi
goto w
ff:bR=int32(*_u16(a,uint32(l5+o<<1)))
if uint32(bR)<384{cN=bR
goto bd
}
if bR&65472==8192{goto fj
}
if 65533<uint32(bR){af= -1
aD=bi
goto w
}
A=1
goto i
fj:af=bR-7808
aD=bi
goto w
W:bj=1
if base.B2i32(bh<=o+2)&base.B2i32(0<=bh)!=0{A=bj
goto i
}
switch cM-226{case 0:goto fk
default:A=bj
goto i
case 13:goto fl
}
be:af=g3
aD=o+3
goto w
fl:jA=int32(*_u8(a,uint32(o+1)))
if jA!=191{A=bj
goto i
}
jB=int32(*_u8(a,uint32(o+2)))
if jB&254!=190{A=bj
goto i
}
g3= -1
goto be
fk:jz=int32(*_u8(a,uint32(o+1)))
if jz!=128{A=bj
goto i
}
g2=int32(*_i8(a,uint32(o+2)))
if-65<g2{A=bj
goto i
}
g3=g2&255|256
goto be
fh:af=cN
aD=bi
goto w
fi:af=cN
aD=bi
goto w
dW:hd=O&896
if bb==512{goto fm
}
if 383<uint32(hd){goto fn
}
hf=32
fo:P=bS
H=O&7|hf
goto o
fm:if 383<uint32(hd){goto fp
}
he=32
fq:P=bS
H=O&31|he
goto o
fp:he=2621472
goto fq
fn:hf=2097184
goto fo
fe:P=cO
H=aE&d0|2097184
goto o
fc:hh=O
goto fd
aS:goto et
dY:ej=0
if base.B2i32(r==2)==ej{cD=ej
cE=P
cF=N
cG=ej
goto aL
}
goto aS
dZ:if l2&1792==768{goto fr
}
hm=bU
hn=bT
fs:if uint32(hn)<uint32(hm){goto ft
}
ho=1
fu:e=ho
goto a
fr:if 3<uint32(bU){goto fv
}
hk=bU
fw:if 3<uint32(bT){goto fx
}
hl=bT
fy:hm=hk
hn=hl
goto fs
fv:hk=bU^24
goto fw
fx:hl=bT^24
goto fy
ft:ho= -1
goto fu
eu:e=0
goto a
a6:e=0
goto a
fz:aI=es
I=et
goto D
ew:aI=bV
I=2
goto D
bf:if et==0{bV=es
ek=hI
goto ev
}
goto fz
eG:if 3071<uint32(aH){goto fA
}
hH=aH
fB:es=cX
hI=hF
et=hH
goto bf
eE:if uint32(bo&65535)<=uint32(d){es=er
hI=hE
et=bo& -458760
goto bf
}
aI=er
I= -67044352
goto D
ex:jG=int32(*_u16(a,uint32(c+aF<<1)))
bW=jG
goto a0
ey:jH=int32(*_u16(a,uint32(c+aF<<1-15616)))
bW=jH
goto a0
eA:hs=64680
goto eB
j:bo=B
goto a2
eD:jI= *_i32(a,uint32(c+bk&1023<<1+896))
bo=jI
goto a2
a1:cU=bk&1023+448
p= *_i32(a,uint32(el))
if p==bl{eo=cU
goto bg
}
bm=p+1
if l3!=0{goto fC
}
cV=int32(*_u8(a,uint32(0+p)))
ht=base.I32_extend8_s(cV)
if 0<=ht{cW=cV
goto bh
}
if uint32((ht+58)&255)<252{goto X
}
if bm==bl{goto X
}
hu=int32(*_i8(a,uint32(p+1)))
if-65<hu{goto X
}
ag=hu&255+cV<<6-12416
aG=p+2
x:jN=int32(*_u16(a,uint32(c+cU<<1)))
hx=cU
hy=jN
fD:en=int32(uint32(hy)>>9)+hx
hz=int32(*_u16(a,uint32(c+en<<1)))
hA=hz&511
if hA<ag{hx=en
hy=hz
goto fD
}
if ag!=hA{eo=cU
goto bg
}
*_i32(a,uint32(el))=aG
eo=en
bg:ep=1
eq=c+eo<<(uint(ep)%32)
jO=int32(*_u16(a,uint32(eq)))
hB=int32(uint32(jO)>>9)
if hB==ep{B=ep
goto j
}
hC=2
hD=int32(*_u16(a,uint32(eq+hC)))
if hB==hC{B=hD
goto j
}
jP=int32(*_u16(a,uint32(eq+4)))
B=jP<<16|hD
goto j
bh:if cW!=0{goto fE
}
if 0<=bl{goto fF
}
*_i32(a,uint32(em))=p
ag= -1
aG=bm
goto x
fC:bX=int32(*_u16(a,uint32(l3+p<<1)))
if uint32(bX)<384{cW=bX
goto bh
}
if bX&65472==8192{goto fG
}
if 65533<uint32(bX){ag= -1
aG=bm
goto x
}
B=1
goto j
fG:ag=bX-7808
aG=bm
goto x
X:bn=1
if base.B2i32(bl<=p+2)&base.B2i32(0<=bl)!=0{B=bn
goto j
}
switch cV-226{case 0:goto fH
default:B=bn
goto j
case 13:goto fI
}
bi:ag=hw
aG=p+3
goto x
fI:jL=int32(*_u8(a,uint32(p+1)))
if jL!=191{B=bn
goto j
}
jM=int32(*_u8(a,uint32(p+2)))
if jM&254!=190{B=bn
goto j
}
hw= -1
goto bi
fH:jK=int32(*_u8(a,uint32(p+1)))
if jK!=128{B=bn
goto j
}
hv=int32(*_i8(a,uint32(p+2)))
if-65<hv{B=bn
goto j
}
hw=hv&255|256
goto bi
fE:ag=cW
aG=bm
goto x
fF:ag=cW
aG=bm
goto x
eF:if 383<uint32(aH&896){goto fJ
}
hG=64512
fK:aI=cX
I=hG
goto D
fJ:hG= -67044352
goto fK
fA:hH=aH&4088
goto fB
fL:ai=eC
aM=eB
goto E
eI:ai=2
aM=bY
goto E
bj:if eC==0{bY=eB
eu=h1
goto eH
}
goto fL
eS:if 3071<uint32(aL){goto fM
}
h0=aL
fN:eB=c1
h1=hY
eC=h0
goto bj
eQ:if uint32(bt&65535)<=uint32(d){eB=eA
h1=hX
eC=bt& -458760
goto bj
}
ai= -67044352
aM=eA
goto E
eJ:jR=int32(*_u16(a,uint32(c+aJ<<1)))
bZ=jR
goto a3
eK:jS=int32(*_u16(a,uint32(c+aJ<<1-15616)))
bZ=jS
goto a3
eM:hL=64680
goto eN
k:bt=C
goto a5
eP:jT= *_i32(a,uint32(c+bp&1023<<1+896))
bt=jT
goto a5
a4:cY=bp&1023+448
q= *_i32(a,uint32(b))
if q==bq{ex=cY
goto bk
}
br=q+1
if l5!=0{goto fO
}
cZ=int32(*_u8(a,uint32(0+q)))
hM=base.I32_extend8_s(cZ)
if 0<=hM{c0=cZ
goto bl
}
if uint32((hM+58)&255)<252{goto Y
}
if br==bq{goto Y
}
hN=int32(*_i8(a,uint32(q+1)))
if-65<hN{goto Y
}
ah=hN&255+cZ<<6-12416
aK=q+2
y:jY=int32(*_u16(a,uint32(c+cY<<1)))
hQ=cY
hR=jY
fP:ew=int32(uint32(hR)>>9)+hQ
hS=int32(*_u16(a,uint32(c+ew<<1)))
hT=hS&511
if hT<ah{hQ=ew
hR=hS
goto fP
}
if ah!=hT{ex=cY
goto bk
}
*_i32(a,uint32(b))=aK
ex=ew
bk:ey=1
ez=c+ex<<(uint(ey)%32)
jZ=int32(*_u16(a,uint32(ez)))
hU=int32(uint32(jZ)>>9)
if hU==ey{C=ey
goto k
}
hV=2
hW=int32(*_u16(a,uint32(ez+hV)))
if hU==hV{C=hW
goto k
}
j0=int32(*_u16(a,uint32(ez+4)))
C=j0<<16|hW
goto k
bl:if c0!=0{goto fQ
}
if 0<=bq{goto fR
}
*_i32(a,uint32(ev))=q
ah= -1
aK=br
goto y
fO:b0=int32(*_u16(a,uint32(l5+q<<1)))
if uint32(b0)<384{c0=b0
goto bl
}
if b0&65472==8192{goto fS
}
if 65533<uint32(b0){ah= -1
aK=br
goto y
}
C=1
goto k
fS:ah=b0-7808
aK=br
goto y
Y:bs=1
if base.B2i32(bq<=q+2)&base.B2i32(0<=bq)!=0{C=bs
goto k
}
switch cZ-226{case 0:goto fT
default:C=bs
goto k
case 13:goto fU
}
bm:ah=hP
aK=q+3
goto y
fU:jW=int32(*_u8(a,uint32(q+1)))
if jW!=191{C=bs
goto k
}
jX=int32(*_u8(a,uint32(q+2)))
if jX&254!=190{C=bs
goto k
}
hP= -1
goto bm
fT:jV=int32(*_u8(a,uint32(q+1)))
if jV!=128{C=bs
goto k
}
hO=int32(*_i8(a,uint32(q+2)))
if-65<hO{C=bs
goto k
}
hP=hO&255|256
goto bm
fQ:ah=c0
aK=br
goto y
fR:ah=c0
aK=br
goto y
eR:if 383<uint32(aL&896){goto fV
}
hZ=64512
fW:ai=hZ
aM=c1
goto E
fV:hZ= -67044352
goto fW
fM:h0=aL&4088
goto fN
eT:c2=0
if base.B2i32(I==2)==c2{cQ=aI
cR=c2
cS=aM
cT=c2
goto aZ
}
e=c2
goto a
eU:if uint32(h3)<uint32(h4){goto fX
}
h5=1
fY:e=h5
goto a
fX:h5= -1
goto fY
goto a6
}
func Fn33497(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var cC,d,aK,aL,aM,V,ak,aN,p,r,cD,cE,cF,cG,aO,aP int32
var aQ,aR,W,cH,cI,aS,al,aT,cJ,cK,aU,aV,aW,q,l,f int32
var aX,cL,cM,cN,cO,cP,cQ,cR,aY,cS,g,aZ,a0,a1,a2,n int32
var a3,H,cT,cU,a4,cV,cW,cX,A,cY,cZ,c0,c1,c2,c3,c4 int32
var c5,c6,X,a5,a6,a7,c7,a8,Y,am,c8,an,a9,ba,c9,bb int32
var da,ao,bc,db,I,bd,be,dc,bf,bg,ap,bh,dd,de,df,dg int32
var dh,di,dj,dk,bi,bj,aq,dl,dm,u,bk,bl,bm,dn,do,dp int32
var dq,s,v,B,dr,ds,dt,bn,du,dv,dw,dx,bo,dy,C,dz int32
var dA,dB,bp,dC,dD,dE,dF,bq,dG,D,dH,dI,dJ,br,dK,dL int32
var dM,dN,bs,dO,dP,dQ,bt,dR,dS,bu,dT,dU,dV,ar,as,dW int32
var dX,dY,dZ,d0,d1,Z,aa,bv,at,d2,d3,bw,d4,d5,d6,bx int32
var au,d7,d8,d9,ea,by,J,K,w,eb,ec,ed,ee,ef,eg,eh int32
var ei,ej,ek,el,em,bz,E,en,ab,eo,ep,x,eq,er,es,et int32
var eu,ev,ew,ex,ey,ez,eA,eB,ac,ad,F,eC,eD,eE,eF,eG int32
var eH,eI,eJ,eK,eL,eM,av,eN,bA,eO,bB,bC,eP,eQ,bD,eR int32
var eS,aw,ax,eT,eU,eV,eW,eX,eY,bE,bF,eZ,e0,j,e1,e2 int32
var bG,bH,e3,bI,e4,e,e5,i,e6,e7,bJ,e8,e9,fa,fb,fc int32
var fd,fe,bK,ff,fg,fh,fi,fj,fk,fl,fm,fn,fo,fp,fq,fr int32
var fs,ft,fu,fv,fw,fx,fy,fz,fA,fB,fC,bL,fD,fE,fF,fG int32
var fH,fI,fJ,fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW int32
var fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc int32
var gd,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp,gq,gr,gs,gt int32
var gu,gv,h,bM,bN,gw,bO,bP,gx,gy,gz,gA,L,N,ae,bQ int32
var gB,gC,gD,bR,gE,gF,gG,bS,gH,gI,gJ,gK,O,P,af,bT int32
var gL,gM,gN,bU,gO,gP,gQ,bV,gR,gS,gT,gU,Q,R,gV,gW int32
var gX,gY,gZ,g0,g1,g2,g3,g4,g5,bW,ay,bX,az,g6,bY,bZ int32
var g7,g8,b0,S,g9,ha,aA,aB,ag,hb,b1,hc,hd,he,aC,hf int32
var hg,hh,aD,hi,hj,T,y,hk,b2,aE,hl,aF,hm,hn,b3,ah int32
var G,b4,aG,ho,b5,b6,hp,hq,b7,hr,b8,b9,ca,cb,b,c int32
var hs,ht,cc,cd,hu,aH,aI,hv,aJ,ce,t,cf,cg,ch,z,o int32
var hw,ci,hx,hy,hz,ai,hA,hB,hC,cj,hD,ck,hE,hF,aj,hG int32
var U,hH,hI,hJ,cl,cm,cn,hK,co,cp,hL,hM,hN,hO,hP,hQ int32
var hR,cq,cr,cs,ct,hS,cu,cv,hT,hU,hV int32
var cw,cx,cy,cz,cA,cB int64
var k float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cE,cH,c8,dU,eP,eR,e8,fc,ff,fh,fl,fp,ft,fx,fB,fF
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=fJ,fN,fR,fV,fZ,f3,f7,gb,gf,gj,gn,gs,gu,gx,gz,g7
_,_,_=hp,hL,hQ
cC=m.G0
d=cC-320
m.G0=d
aK=452
if 5<uint32(l3){goto x
}
aL=460
y:if l3==4{goto z
}
aM=aL
A:if l3<4{goto B
}
V=aM
C:ak=l0+284
aN=l0+80
p=l2
r=l6
d:cD=int32(*(*uint8)(unsafe.Add(a,_consts[117])))
if cD==0{goto D
}
E:cK= *_i32(a,uint32(l9))
if 0<cK{goto e
}
aU=p&65535
if uint32(aU)<=127{goto F
}
q=38
G:if q==38{goto H
}
l= *_i32(a,uint32(l1)+8)
f=int32(*_i16(a,uint32(l1)+4))
aX=q<<2
if uint32(q)<=34{goto I
}
g=0
J:aZ= *_i32(a,uint32(l0)+344)
if aZ!=0{goto K
}
a2=aN
L:n= *_i32(a,uint32(a2))
if n==0{goto M
}
switch q{case 0:goto N
case 1,18:goto O
case 2,26:goto P
default:case 4:goto Q
case 8:goto R
case 9:goto S
case 14:goto T
case 15:goto U
case 17,23,24,29,31,32,33:goto V
case 19:goto W
case 25:goto X
case 27:goto Y
case 28:goto Z
case 30:goto aa
case 35:goto ab
case 36:goto ac
case 37:goto ad
}
Fn33500(m,l0,n,l1,g,l3,10)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
b8=0
if f<b8{goto ae
}
b9=f>>5
af:b=b9
c=b8
b:if l5!=0{goto f
}
hs= *_i32(a,uint32(l0)+356)
if hs==0{goto f
}
ht= *_i32(a,uint32(l1)+8)
cc=int32(*_i16(a,uint32(l1)+4))
if cc<0{goto ag
}
cd=cc>>5
ah:if cd<=b{goto f
}
hu= *_i32(a,uint32(l1)+8)
aH=int32(*_i16(a,uint32(l1)+4))
if aH<0{goto ai
}
aI=aH>>5
aj:if uint32(aI)<=uint32(b){z=65535
goto g
}
hv= *_i32(a,uint32(l1)+16)
if aH&2!=0{goto ak
}
aJ=hv
al:ce=aJ+b<<1
t=int32(*_u16(a,uint32(ce)))
if t&63488!=55296{z=t
goto g
}
if t&1024==0{goto am
}
if b<=0{z=t
goto g
}
ch=int32(*_u16(a,uint32(ce-2)))
if ch&64512!=55296{z=t
goto g
}
z=t+ch<<10-56613888
g:o=z
an:if uint32(o)<=55295{goto ao
}
if uint32(o)<=65535{goto ap
}
if 1114111<uint32(o){ai=4756
goto h
}
hy=int32(*_u16(a,uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[118])))
hz=int32(*_u16(a,uint32(int32(uint32(o)>>4)&126+hy<<1)+uint32(_consts[119])))
ai=o&31+hz<<2
h:hA=int32(*_u16(a,uint32(ai<<1)+uint32(_consts[119])))
if base.B2i32(hA&31==2)==0{goto f
}
switch l4-258{case 0:goto m
case 1:goto aq
case 2:goto ar
default:}
f:cq=r&65535
if uint32(cq)<=127{goto as
}
ct=38
at:hS= *_i32(a,uint32(l1)+8)
cu=int32(*_i16(a,uint32(l1)+4))
if cu<0{goto au
}
cv=cu>>5
av:hT= *_i32(a,uint32(l7))
hU= *_i32(a,uint32(hT)+8)
m.T0[hU].(func(*base.Module,int32,int32,int32,int32))(m,l7,ct,b,cv)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
e:m.G0=d+320
return
x:aL=aK
goto y
z:aM=aK
goto A
B:V=444
goto C
aw:ca=0
if f<ca{goto ax
}
cb=f>>5
ay:b=cb
c=ca
goto b
az:aG=0
ho= *_i32(a,uint32(G)+8)
b5=base.I32_extend16_s(b4)
if b5<aG{goto aA
}
b6=b5>>5
aB:hp=Fn35560(m,l1,G,aG,b6)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if f<0{goto aC
}
b7=f>>5
aD:b=b7
c=aG
goto b
D:cE=Fn32518(m,28248376,25884392)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG=int32(*(*uint8)(unsafe.Add(a,_consts[120])))
if cG!=0{goto n
}
aO= *(*int32)(unsafe.Add(a,_consts[121]))
if aO==0{goto aE
}
aQ=aO
aF:aR= *(*int32)(unsafe.Add(a,_consts[122]))
if aR==32{goto aG
}
aS=aQ
al=aR
aH: *(*int32)(unsafe.Add(a,_consts[122]))=al+1
aT=aS+al<<2
*_i32(a,uint32(aT+132))=0
*_i32(a,uint32(aT+4))=21714
n:cJ=1
*(*uint8)(unsafe.Add(a,_consts[117]))=uint8(cJ)
goto E
a:return
aE:aP=28254756
*(*int32)(unsafe.Add(a,_consts[121]))=aP
aQ=aP
goto aF
aG:W=Fn38024(m,260,1)
a=m.M
if W==0{goto n
}
cH=28254744
cI= *(*int32)(unsafe.Add(a,_consts[121]))
*_i32(a,uint32(W))=cI
*(*int32)(unsafe.Add(a,_consts[121]))=W
aS=W
al=0
goto aH
F:aV=int32(*_u8(a,uint32(aU)+uint32(_consts[123])))
if aV==255{goto aI
}
aW=aV
aJ:q=base.I32_extend8_s(aW)
goto G
aI:aW=38
goto aJ
H:if p&65535==108{goto e
}
*_i32(a,uint32(l9))=3
goto e
I:if q!=34{goto aK
}
cO= *_i32(a,uint32(l8))
cP= *_i32(a,uint32(cO)+220)
cQ=m.T0[cP].(func(*base.Module,int32,int32)int32)(m,l8,l9)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
aY=cQ
aL:cS= *_i32(a,uint32(l9))
if 0<cS{goto e
}
g=aY
goto J
aK:cL= *_i32(a,uint32(aX)+uint32(_consts[124]))
cM=Fn31686(m,l8,cL,l9)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
aY=cM
goto aL
K:a0= *_i32(a,uint32(aX+aZ))
if a0!=0{goto aM
}
a1=aN
aN:a2=a1
goto L
aM:a1=a0+16
goto aN
M: *_i32(a,uint32(l9))=5
goto e
ac:S=Fn33481(m,ak,l9)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
ha= *_i32(a,uint32(l9))
if 0<ha{goto aw
}
aA=66
aB=97
if S==0{p=aB
r=aA
goto d
}
ag=Fn31686(m,l8,11,l9)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
b1=1
hc=int32(*_u8(a,uint32(l0)+336))
if hc!=0{goto aO
}
aC=b1
aP:hf=int32(*_u8(a,uint32(l0)+337))
if hf!=0{goto aQ
}
aD=b1
aR:if ag|(aC^1)!=0{goto o
}
if aD==0{goto o
}
hi=int32(*_u8(a,uint32(S)))
if hi==0{goto i
}
p:hm= *_i32(a,uint32(l0)+320)
hn= *_i32(a,uint32(hm+V))
b3= *_i32(a,uint32(S+ag<<2+4))
ah=b3
G=hn+b3<<6
j:if ah&-2==10{p=aB
r=aA
goto d
}
b4=int32(*_u16(a,uint32(G)+4))
if b4&1!=0{p=aB
r=aA
goto d
}
goto az
ab:Q=98
R=97
gV=Fn31686(m,l8,11,l9)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
if gV!=12{p=R
r=Q
goto d
}
gX=int32(*_u8(a,uint32(l0)+336))
if gX!=0{goto aS
}
aT:g0=int32(*_u8(a,uint32(l0)+337))
if g0!=0{goto aU
}
aV:g3=Fn31686(m,l8,9,l9)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
g5= *_i32(a,uint32(l0)+320)
bW= *_i32(a,uint32(g5+V))
if bW==0{p=R
r=Q
goto d
}
ay=bW+g3<<6
bX=int32(*_u16(a,uint32(ay)+4))
if bX&1!=0{p=R
r=Q
goto d
}
az=0
g6= *_i32(a,uint32(ay)+8)
bY=base.I32_extend16_s(bX)
if bY<az{goto aW
}
bZ=bY>>5
aX:g7=Fn35560(m,l1,ay,az,bZ)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
if f<0{goto aY
}
b0=f>>5
aZ:b=b0
c=az
goto b
Z:O=0
if f<O{goto a0
}
P=f>>5
a1:af=base.I32_div_s(g,int32(3))
if 5<=l3{goto a2
}
switch l3-3{case 0:goto a3
case 1:goto a4
default:}
Fn33500(m,l0,n,l1,af+1,l3,10)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
b=P
c=O
goto b
Y:L=0
if f<L{goto a5
}
N=f>>5
a6:ae=base.I32_div_s(g,int32(3))
if 5<=l3{goto a7
}
switch l3-3{case 0:goto a8
case 1:goto a9
default:}
Fn33500(m,l0,n,l1,ae+1,l3,10)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
b=N
c=L
goto b
V:bE=d- -64
bF=0
*_u16(a,uint32(d)+4)=uint16(bF)
*_i32(a,uint32(d))=26254004
if bE==bF{goto ba
}
e0=0
*_i32(a,uint32(d)+16)=bE
*_u16(a,uint32(d)+4)=uint16(e0)
*_i32(a,uint32(d)+12)=128
bb:j= *_i32(a,uint32(l8)+136)
k=Fn31681(m,l8,l9)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
Fn35368(m,28248444)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
bG= *_i32(a,uint32(l0)+324)
if bG!=0{e=bG
goto q
}
bH=0
e3= *_i32(a,uint32(l9))
if bH<e3{e=bH
goto q
}
bI=Fn33608(m,ak,l9)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
*_i32(a,uint32(l0)+324)=bI
e=bI
q:e5= *(*int32)(unsafe.Add(a,_consts[125]))
Fn37808(m,e5)
a=m.M
i=0
e6= *_i32(a,uint32(l9))
if i<e6{h=i
goto c
}
switch q-17{case 0:goto bc
default:case 6:goto bd
case 7:goto be
case 12:goto bf
case 14:goto bg
case 15:goto bh
case 16:goto bi
}
base.Wasm_trap_unreachable()
for{}
U:aw=0
if f<aw{goto bj
}
ax=f>>5
bk:if g==0{goto bl
}
Fn33500(m,l0,n,l1,g,l3,10)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
b=ax
c=aw
goto b
ad:eL=2
*_u16(a,uint32(d)+68)=uint16(eL)
*_i32(a,uint32(d)+64)=26254004
eM= *_i32(a,uint32(l0)+320)
av=Fn33460(m,eM,d- -64)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
bA=0
eO= *_i32(a,uint32(av)+8)
bB=int32(*_i16(a,uint32(av)+4))
if bB<bA{goto bm
}
bC=bB>>5
bn:eP=Fn35560(m,l1,av,bA,bC)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
if f<0{goto bo
}
bD=f>>5
bp:eR=Fn35521(m,d- -64)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
b=bD
c=0
goto b
T:ac=0
if f<ac{goto bq
}
ad=f>>5
br:F= *_i32(a,uint32(l0)+320)
switch l3-4{case 0:goto bs
case 1:goto bt
default:}
eI= *_i32(a,uint32(F)+140)
eJ= *_i32(a,uint32(F)+144)
Fn33501(m,l1,g,eI,eJ)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
b=ad
c=ac
goto b
X:bz=0
if f<bz{goto bu
}
E=f>>5
bv:if l3<=2{goto bw
}
ab=Fn31686(m,l8,7,l9)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
ep= *_i32(a,uint32(l9))
if 0<ep{goto e
}
x= *_i32(a,uint32(l0)+320)
switch l3-4{case 0:goto bx
case 1:goto by
case 2:goto bz
default:}
ez= *_i32(a,uint32(x)+116)
eA= *_i32(a,uint32(x)+120)
Fn33501(m,l1,ab,ez,eA)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
b=E
c=5
goto b
r:w= *_i32(a,uint32(l0)+320)
switch l3-4{case 0:goto bA
case 1:goto bB
case 2:goto bC
default:}
ek= *_i32(a,uint32(w)+84)
el= *_i32(a,uint32(w)+88)
Fn33501(m,l1,J,ek,el)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
b=K
c=4
goto b
S:if f<0{goto bD
}
by=f>>5
bE:J=g
K=by
goto r
W:bx=0
if f<bx{goto bF
}
au=f>>5
bG:if l3<=2{goto bH
}
d8=Fn31686(m,l8,7,l9)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea= *_i32(a,uint32(l9))
if ea<=0{J=d8
K=au
goto r
}
goto e
R:Z=0
if f<Z{goto bI
}
aa=f>>5
bJ:bv=3
if bv<=l3{goto bK
}
at=l3
bL:switch l3-1{case 0:goto bM
case 1:goto bN
default:}
Fn33500(m,l0,n,l1,g,at,10)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if l3<4{b=aa
c=Z
goto b
}
Fn33500(m,l0,n,l1,0,l3-3,10)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
b=aa
c=Z
goto b
Q:ar=0
if f<ar{goto bO
}
as=f>>5
bP:if g==0{goto bQ
}
Fn33500(m,l0,n,l1,g,l3,10)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
b=as
c=ar
goto b
P:df= *_i32(a,uint32(l8))
dg= *_i32(a,uint32(df-4))
dh= *_i32(a,uint32(dg)+4)
di= *(*int32)(unsafe.Add(a,_consts[126]))
if dh==di{goto bR
}
u=g
bS:bk=0
bl=1
bm= *_i32(a,uint32(l0)+320)
dn= *_i32(a,uint32(bm)+276)
if dn==bk{s=bl
goto s
}
do= *_i32(a,uint32(bm)+280)
if do<7{s=bl
goto s
}
dp=Fn31686(m,l8,22,l9)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
s=base.B2i32(dp==0)
s:if f<bk{goto bT
}
v=f>>5
bU:switch l3-3{case 0:goto bV
case 1:goto bW
case 2:goto bX
default:}
dP=2
*_u16(a,uint32(d)+68)=uint16(dP)
*_i32(a,uint32(d)+64)=26254004
Fn33500(m,l0,n,d- -64,u+1,l3,10)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
bt=0
if s!=0{goto bY
}
dR= *_i32(a,uint32(l0)+320)
dS= *_i32(a,uint32(dR)+276)
bu=dS+384
bZ:Fn33502(m,l1,bt,d- -64,1,bu,l9)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU=Fn35521(m,d- -64)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
b=v
c=bt
goto b
k:am=l0+156
c8=28248376
an=int32(*_i16(a,uint32(am)+4))
a9=int32(*(*uint16)(unsafe.Add(a,_consts[127])))
if a9&1!=0{goto b0
}
ba=0
c9= *_i32(a,uint32(am)+8)
if an<ba{goto b1
}
bb=an>>5
b2:da= *(*int32)(unsafe.Add(a,_consts[128]))
ao=base.I32_extend16_s(a9)
if ao&2!=0{goto b3
}
bc=da
b4:db= *(*int32)(unsafe.Add(a,_consts[129]))
if ao<0{goto b5
}
I=ao>>5
b6:bd=0
if bd<I{goto b7
}
be=bd
b8:dc=Fn35535(m,am,ba,bb,bc,I&(I>>31),be)
a=m.M
bf=dc
b9:if bf!=0{goto ca
}
bg=g-5000
cb:if uint32(g-5001)<999{goto cc
}
ap=g
cd:if l3==2{goto ce
}
Fn33500(m,l0,n,l1,ap,l3,10)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
b=Y
c=0
goto b
O:if f<0{goto cf
}
a8=f>>5
cg:Y=a8
goto k
aa:if f<0{goto ch
}
X=f>>5
ci:a5= *_i32(a,uint32(l0)+320)
a6= *_i32(a,uint32(a5)+284)
if a6==0{Y=X
goto k
}
a7= *_i32(a,uint32(a5)+288)
if a7<g{Y=X
goto k
}
Fn33501(m,l1,g-1,a6,a7)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
b=X
c=0
goto b
N:a3=0
if f<a3{goto cj
}
H=f>>5
ck:cT= *_i32(a,uint32(l8))
cU= *_i32(a,uint32(cT-4))
a4= *_i32(a,uint32(cU)+4)
cV= *(*int32)(unsafe.Add(a,_consts[130]))
if a4!=cV{goto cl
}
cm:Fn33500(m,l0,n,l1,g,1,9)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
b=H
c=a3
goto b
cj:H=l
goto ck
cn:A= *_i32(a,uint32(l0)+320)
switch l3-4{case 0:goto co
case 1:goto cp
default:}
c4= *_i32(a,uint32(A)+4)
c5= *_i32(a,uint32(A)+8)
Fn33501(m,l1,g,c4,c5)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
b=H
c=8
goto b
cl:cW= *(*int32)(unsafe.Add(a,_consts[131]))
if a4!=cW{goto cn
}
goto cm
co:c1= *_i32(a,uint32(A)+12)
c2= *_i32(a,uint32(A)+16)
Fn33501(m,l1,g,c1,c2)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
b=H
c=7
goto b
cp:cY= *_i32(a,uint32(A)+20)
cZ= *_i32(a,uint32(A)+24)
Fn33501(m,l1,g,cY,cZ)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
b=H
c=9
goto b
ch:X=l
goto ci
cf:a8=l
goto cg
b0:bf=(an^ -1)&1
goto b9
b1:bb=c9
goto b2
b3:bc=28248382
goto b4
b5:I=db
goto b6
b7:be=I
goto b8
ca:bg=g
goto cb
cc:ap=bg
goto cd
ce:bh=2
Fn33500(m,l0,n,l1,ap,bh,bh)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
b=Y
c=0
goto b
bR:dj=Fn31686(m,l8,1,l9)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
cw=12
cx=base.I64_rem_s(base.I64_extend_i32_s(dj)*cw+17,int64(19))
if cx<0{goto cq
}
cy=cw
cr:if cy<=cx{goto cs
}
bi=g
ct:if g==6{goto cu
}
bj=g
cv:if 2<l3{goto cw
}
aq=g
cx:dl=Fn31686(m,l8,1,l9)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
cz=12
cA=base.I64_rem_s(base.I64_extend_i32_s(dl)*cz+17,int64(19))
if cA<0{goto cy
}
cB=cz
cz:u=aq-base.B2i32(base.B2i32(cB<=cA)==0)&base.B2i32(5<aq)&base.B2i32(l3<3)
goto bS
cq:cy= -7
goto cr
cs:bi=13
goto ct
cu:bj=bi
goto cv
cw:aq=bj
goto cx
cy:cB= -7
goto cz
bT:v=l
goto bU
bV:D= *_i32(a,uint32(l0)+320)
if q==2{goto cA
}
dL= *_i32(a,uint32(D)+60)
dM= *_i32(a,uint32(D)+64)
if s!=0{goto cB
}
dN= *_i32(a,uint32(D)+276)
bs=dN+256
cC:Fn33502(m,l1,u,dL,dM,bs,l9)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
b=v
c=2
goto b
bW:C= *_i32(a,uint32(l0)+320)
if q==2{goto cD
}
dD= *_i32(a,uint32(C)+52)
dE= *_i32(a,uint32(C)+56)
if s!=0{goto cE
}
dF= *_i32(a,uint32(C)+276)
bq=dF+192
cF:Fn33502(m,l1,u,dD,dE,bq,l9)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
b=v
c=2
goto b
bX:B= *_i32(a,uint32(l0)+320)
if q==2{goto cG
}
dv= *_i32(a,uint32(B)+68)
dw= *_i32(a,uint32(B)+72)
if s!=0{goto cH
}
dx= *_i32(a,uint32(B)+276)
bo=dx+320
cI:Fn33502(m,l1,u,dv,dw,bo,l9)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
b=v
c=3
goto b
cG:dr= *_i32(a,uint32(B)+44)
ds= *_i32(a,uint32(B)+48)
if s!=0{goto cJ
}
dt= *_i32(a,uint32(B)+276)
bn=dt+128
cK:Fn33502(m,l1,u,dr,ds,bn,l9)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
b=v
c=3
goto b
cJ:bn=0
goto cK
cH:bo=0
goto cI
cD:dz= *_i32(a,uint32(C)+28)
dA= *_i32(a,uint32(C)+32)
if s!=0{goto cL
}
dB= *_i32(a,uint32(C)+276)
bp=dB
cM:Fn33502(m,l1,u,dz,dA,bp,l9)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
b=v
c=1
goto b
cL:bp=0
goto cM
cE:bq=0
goto cF
cA:dH= *_i32(a,uint32(D)+36)
dI= *_i32(a,uint32(D)+40)
if s!=0{goto cN
}
dJ= *_i32(a,uint32(D)+276)
br=dJ- -64
cO:Fn33502(m,l1,u,dH,dI,br,l9)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
b=v
c=1
goto b
cN:br=0
goto cO
cB:bs=0
goto cC
bY:bu=0
goto bZ
bO:as=l
goto bP
bQ:dW= *_i32(a,uint32(l8))
dX= *_i32(a,uint32(dW)+64)
dY=m.T0[dX].(func(*base.Module,int32,int32)int32)(m,l8,11)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
Fn33500(m,l0,n,l1,dY+1,l3,10)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
b=as
c=ar
goto b
bI:aa=l
goto bJ
bK:at=bv
goto bL
t:Fn33500(m,l0,n,l1,bw,at,10)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
b=aa
c=Z
goto b
bN:d3=base.I32_div_s(g,int32(10))
bw=d3
goto t
bM:d2=base.I32_div_s(g,int32(100))
bw=d2
goto t
bF:au=l
goto bG
bH:Fn33500(m,l0,n,l1,g,l3,10)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
b=au
c=bx
goto b
bD:by=l
goto bE
bC:eh= *_i32(a,uint32(w)+92)
ei= *_i32(a,uint32(w)+96)
Fn33501(m,l1,J,eh,ei)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
b=K
c=4
goto b
bA:ee= *_i32(a,uint32(w)+76)
ef= *_i32(a,uint32(w)+80)
Fn33501(m,l1,J,ee,ef)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
b=K
c=4
goto b
bB:eb= *_i32(a,uint32(w)+100)
ec= *_i32(a,uint32(w)+104)
Fn33501(m,l1,J,eb,ec)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
b=K
c=6
goto b
bu:E=l
goto bv
bw:Fn33500(m,l0,n,l1,g,1,10)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
b=E
c=bz
goto b
bz:ew= *_i32(a,uint32(x)+124)
ex= *_i32(a,uint32(x)+128)
Fn33501(m,l1,ab,ew,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
b=E
c=5
goto b
bx:et= *_i32(a,uint32(x)+108)
eu= *_i32(a,uint32(x)+112)
Fn33501(m,l1,ab,et,eu)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
b=E
c=5
goto b
by:eq= *_i32(a,uint32(x)+132)
er= *_i32(a,uint32(x)+136)
Fn33501(m,l1,ab,eq,er)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
b=E
c=6
goto b
bq:ad=l
goto br
bt:eF= *_i32(a,uint32(F)+156)
eG= *_i32(a,uint32(F)+160)
Fn33501(m,l1,g,eF,eG)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
b=ad
c=ac
goto b
bs:eC= *_i32(a,uint32(F)+148)
eD= *_i32(a,uint32(F)+152)
Fn33501(m,l1,g,eC,eD)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
b=ad
c=ac
goto b
bm:bC=eO
goto bn
bo:bD=l
goto bp
bj:ax=l
goto bk
bl:eT= *_i32(a,uint32(l8))
eU= *_i32(a,uint32(eT)+80)
eV=m.T0[eU].(func(*base.Module,int32,int32)int32)(m,l8,10)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
Fn33500(m,l0,n,l1,eV+1,l3,10)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
b=ax
c=aw
goto b
ba:eZ=2
*_u16(a,uint32(d)+4)=uint16(eZ)
goto bb
c:if f<0{goto cP
}
bM=f>>5
cQ:bN=0
gw= *_i32(a,uint32(d)+8)
bO=int32(*_i16(a,uint32(d)+4))
if bO<bN{goto cR
}
bP=bO>>5
cS:gx=Fn35560(m,l1,d,bN,bP)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
gz=Fn35521(m,d)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
b=bM
c=h
goto b
u:h=12
goto c
cT:gu=m.T0[bJ].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,3,j,k,d,0)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
goto u
bi:switch l3-1{case 0:goto cU
case 1:goto cV
case 2:goto cW
case 3:goto cX
case 4:goto cY
default:h=i
goto c
}
bh:switch l3-1{case 0:goto cZ
case 1:goto c0
case 2:goto c1
case 3:goto c2
case 4:goto c3
default:h=i
goto c
}
bg:switch l3-1{case 0:goto c4
default:h=i
goto c
case 3:goto c5
}
bf:switch l3-1{case 0:goto c6
case 1:goto c7
case 2:goto c8
case 3:goto c9
default:h=i
goto c
}
be:switch l3-1{case 0:goto da
default:h=i
goto c
case 3:goto db
}
bd:if l3<=3{goto dc
}
fe= *_i32(a,uint32(e))
bK= *_i32(a,uint32(fe)+32)
if l3==5{goto dd
}
fh=m.T0[bK].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,5,j,k,d,0)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
h=i
goto c
bc:e7= *_i32(a,uint32(e))
bJ= *_i32(a,uint32(e7)+32)
if 3<l3{goto cT
}
e8=m.T0[bJ].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,4,j,k,d,0)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
h=13
goto c
dc:fa= *_i32(a,uint32(e))
fb= *_i32(a,uint32(fa)+32)
fc=m.T0[fb].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,12,j,k,d,0)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
h=i
goto c
dd:ff=m.T0[bK].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,15,j,k,d,0)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
h=i
goto c
db:fn= *_i32(a,uint32(e))
fo= *_i32(a,uint32(fn)+32)
fp=m.T0[fo].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,1,j,k,d,0)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
goto u
da:fj= *_i32(a,uint32(e))
fk= *_i32(a,uint32(fj)+32)
fl=m.T0[fk].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,2,j,k,d,0)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
h=13
goto c
c9:bL=0
fD= *_i32(a,uint32(e))
fE= *_i32(a,uint32(fD)+32)
fF=m.T0[fE].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,bL,j,k,d,bL)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
h=10
goto c
c8:fz= *_i32(a,uint32(e))
fA= *_i32(a,uint32(fz)+32)
fB=m.T0[fA].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,19,j,k,d,0)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
h=i
goto c
c7:fv= *_i32(a,uint32(e))
fw= *_i32(a,uint32(fv)+32)
fx=m.T0[fw].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,17,j,k,d,0)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
h=i
goto c
c6:fr= *_i32(a,uint32(e))
fs= *_i32(a,uint32(fr)+32)
ft=m.T0[fs].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,18,j,k,d,0)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
h=i
goto c
c5:fL= *_i32(a,uint32(e))
fM= *_i32(a,uint32(fL)+32)
fN=m.T0[fM].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,5,j,k,d,0)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
h=i
goto c
c4:fH= *_i32(a,uint32(e))
fI= *_i32(a,uint32(fH)+32)
fJ=m.T0[fI].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,6,j,k,d,0)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
h=i
goto c
c3:f5= *_i32(a,uint32(e))
f6= *_i32(a,uint32(f5)+32)
f7=m.T0[f6].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,15,j,k,d,0)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
h=i
goto c
c2:f1= *_i32(a,uint32(e))
f2= *_i32(a,uint32(f1)+32)
f3=m.T0[f2].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,11,j,k,d,0)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
h=i
goto c
c1:fX= *_i32(a,uint32(e))
fY= *_i32(a,uint32(fX)+32)
fZ=m.T0[fY].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,13,j,k,d,0)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
h=i
goto c
c0:fT= *_i32(a,uint32(e))
fU= *_i32(a,uint32(fT)+32)
fV=m.T0[fU].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,9,j,k,d,0)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
h=i
goto c
cZ:fP= *_i32(a,uint32(e))
fQ= *_i32(a,uint32(fP)+32)
fR=m.T0[fQ].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,7,j,k,d,0)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
h=i
goto c
cY:gq= *_i32(a,uint32(e))
gr= *_i32(a,uint32(gq)+32)
gs=m.T0[gr].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,16,j,k,d,0)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
h=i
goto c
cX:gl= *_i32(a,uint32(e))
gm= *_i32(a,uint32(gl)+32)
gn=m.T0[gm].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,12,j,k,d,0)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
h=i
goto c
cW:gh= *_i32(a,uint32(e))
gi= *_i32(a,uint32(gh)+32)
gj=m.T0[gi].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,14,j,k,d,0)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
h=i
goto c
cV:gd= *_i32(a,uint32(e))
ge= *_i32(a,uint32(gd)+32)
gf=m.T0[ge].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,10,j,k,d,0)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
h=i
goto c
cU:f9= *_i32(a,uint32(e))
ga= *_i32(a,uint32(f9)+32)
gb=m.T0[ga].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,e,8,j,k,d,0)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
h=i
goto c
cP:bM=l
goto cQ
cR:bP=gw
goto cS
a5:N=l
goto a6
a7:bQ= *_i32(a,uint32(l0)+320)
gB= *_i32(a,uint32(bQ)+244)
gC= *_i32(a,uint32(bQ)+248)
Fn33501(m,l1,ae,gB,gC)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
b=N
c=L
goto b
a8:bS= *_i32(a,uint32(l0)+320)
gH= *_i32(a,uint32(bS)+236)
gI= *_i32(a,uint32(bS)+240)
Fn33501(m,l1,ae,gH,gI)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
b=N
c=L
goto b
a9:bR= *_i32(a,uint32(l0)+320)
gE= *_i32(a,uint32(bR)+228)
gF= *_i32(a,uint32(bR)+232)
Fn33501(m,l1,ae,gE,gF)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
b=N
c=L
goto b
a0:P=l
goto a1
a2:bT= *_i32(a,uint32(l0)+320)
gL= *_i32(a,uint32(bT)+268)
gM= *_i32(a,uint32(bT)+272)
Fn33501(m,l1,af,gL,gM)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
b=P
c=O
goto b
a3:bV= *_i32(a,uint32(l0)+320)
gR= *_i32(a,uint32(bV)+260)
gS= *_i32(a,uint32(bV)+264)
Fn33501(m,l1,af,gR,gS)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
b=P
c=O
goto b
a4:bU= *_i32(a,uint32(l0)+320)
gO= *_i32(a,uint32(bU)+252)
gP= *_i32(a,uint32(bU)+256)
Fn33501(m,l1,af,gO,gP)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
b=P
c=O
goto b
aS:gY=Fn31686(m,l8,12,l9)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
if gY!=0{p=R
r=Q
goto d
}
goto aT
aU:g1=Fn31686(m,l8,13,l9)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
if g1!=0{p=R
r=Q
goto d
}
goto aV
aW:bZ=g6
goto aX
aY:b0=l
goto aZ
aO:hd=Fn31686(m,l8,12,l9)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
aC=base.B2i32(hd==0)
goto aP
aQ:hg=Fn31686(m,l8,13,l9)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
aD=base.B2i32(hg==0)
goto aR
v:if 1<uint32(aF){ah=aF
G=0
goto j
}
goto p
l:hk= *_i32(a,uint32(l0)+320)
b2= *_i32(a,uint32(hk+V))
if b2==0{aF=y
goto v
}
aE=b2+y<<6
if 1<uint32(y){ah=y
G=aE
goto j
}
hl=int32(*_u16(a,uint32(aE)+4))
if hl&1!=0{goto p
}
ah=y
G=aE
goto j
i:T= *_i32(a,uint32(S+ag<<2+4))
if 11<uint32(T){y=T
goto l
}
if int32(1)<<(uint(T)%32)&3073!=0{aF=T
goto v
}
y=T
goto l
o:if base.B2i32(ag==12)&aC&aD==0{goto i
}
hj=int32(*_u8(a,uint32(S)+1))
if hj!=0{y=1
goto l
}
goto i
aA:b6=ho
goto aB
aC:b7=l
goto aD
ae:b9=l
goto af
ax:cb=l
goto ay
ag:cd=ht
goto ah
ai:aI=hu
goto aj
ak:aJ=l1+6
goto al
am:cf=b+1
if cf==aI{z=t
goto g
}
cg=int32(*_u16(a,uint32(aJ+cf<<1)))
if cg&64512!=56320{z=t
goto g
}
o=t<<10+cg-56613888
goto an
ao:hw=int32(*_u16(a,uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[119])))
ai=o&31+hw<<2
goto h
ap:if uint32(o)<56320{goto de
}
ci=0
df:hx=int32(*_u16(a,uint32(int32(uint32(o)>>4)&268435454+ci)+uint32(_consts[119])))
ai=o&31+hx<<2
goto h
de:ci=640
goto df
m:ck= *_i32(a,uint32(l0)+356)
hE= *_i32(a,uint32(ck))
hF= *_i32(a,uint32(hE)+16)
aj=m.T0[hF].(func(*base.Module,int32)int32)(m,ck)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
U=Fn35517(m,d- -64,l1,b)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
Fn35582(m,U,aj,ak,768)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
hJ= *_i32(a,uint32(l1)+8)
cl=int32(*_i16(a,uint32(l1)+4))
if cl<0{goto dg
}
cm=cl>>5
dh:cn=0
hK= *_i32(a,uint32(U)+8)
co=int32(*_i16(a,uint32(U)+4))
if co<cn{goto di
}
cp=co>>5
dj:hL=Fn35558(m,l1,b,cm-b,U,cn,cp)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
if aj!=0{goto dk
}
dl:hQ=Fn35521(m,U)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
goto f
w:hD=int32(*_u8(a,uint32(cj)))
if hD==0{goto f
}
goto m
ar:hC= *_i32(a,uint32(l0)+320)
cj=hC+c<<1+417
goto w
aq:hB= *_i32(a,uint32(l0)+320)
cj=hB+c<<1+416
goto w
dg:cm=hJ
goto dh
di:cp=hK
goto dj
dk:hN= *_i32(a,uint32(aj))
hO= *_i32(a,uint32(hN)+4)
m.T0[hO].(func(*base.Module,int32))(m,aj)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
goto dl
as:cr=int32(*_u8(a,uint32(cq)+uint32(_consts[123])))
if cr==255{goto dm
}
cs=cr
dn:ct=base.I32_extend8_s(cs)
goto at
dm:cs=38
goto dn
au:cv=hS
goto av
}
func Fn34620(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var q,gp,gq,gr,b,gs,gt,cY,gu,gv,cZ,gw,gx,gy,gz,gA int32
var bD,c0,gB,bE,gC,gD,gE,gF,gG,gH,gI,gJ,gK,gL,gM,gN int32
var gO,bF,c1,gP,c2,c3,at,aR,aS,gQ,gR,gS,gT,c4,gU,gV int32
var bG,c5,gW,c6,c7,gX,L,aT,gY,gZ,g0,g1,c8,g2,g3,c9 int32
var g4,g5,g6,g7,g8,da,g9,ha,k,hb,hc,db,dc,hd,dd,bH int32
var l,de,df,bI,he,bJ,bK,hf,bL,dg,r,dh,di,dj,N,dk int32
var dl,aU,hg,hh,bM,hi,dm,dn,Y,do,dp,dq,hj,aV,C,dr int32
var hk,ds,dt,au,hl,du,aW,dv,dw,n,hm,dx,dy,bN,hn,bO int32
var bP,ho,bQ,dz,s,dA,dB,dC,O,bR,dD,hp,hq,hr,hs,dE int32
var ht,hu,hv,hw,dF,hx,dG,dH,hy,hz,bS,bT,hA,hB,hC,aX int32
var av,hD,dI,dJ,hE,hF,hG,hH,dK,hI,hJ,hK,hL,dL,bU,aw int32
var bV,bW,hM,hN,hO,aY,hP,bX,hQ,hR,hS,hT,hU,hV,hW,hX int32
var hY,hZ,h0,bY,dM,dN,h1,dO,dP,h2,dQ,aZ,bZ,dR,dS,e int32
var h3,dT,dU,dV,b0,h4,h5,h6,h7,h8,dW,t,ax,o,ay,b1 int32
var h9,ia,b2,ib,ic,id,ie,ig,ih,dX,ii,ij,ik,dY,dZ,b3 int32
var il,d0,d1,Z,d2,d3,d4,im,a0,D,d5,in,d6,d7,az,io int32
var d8,a1,d9,ea,b4,b5,d,ip,a2,iq,ir,is,it,eb,iu,iv int32
var ec,a3,iw,ix,iy,iz,ed,iA,iB,ee,f,iC,ef,a4,iD,iE int32
var iF,iG,eg,iH,iI,eh,P,iJ,iK,u,iL,iM,ei,ej,ek,iN int32
var iO,iP,i,h,b6,iQ,iR,iS,iT,el,em,iU,iV,iW,iX,p int32
var iY,iZ,i0,i1,b7,i2,b8,b9,i3,ca,en,v,eo,ep,eq,Q int32
var er,i4,i5,i6,i7,i8,i9,a5,es,a6,a7,et,ja,jb,eu,jc int32
var jd,je,ev,jf,jg,jh,ew,w,ex,ji,jj,jk,jl,jm,jn,ey int32
var cb,jo,cc,cd,jp,ce,ez,x,eA,eB,eC,R,a8,cf,eD,eE int32
var cg,jq,eF,eG,aa,eH,eI,eJ,jr,a9,E,eK,js,eL,eM,aA int32
var jt,eN,ba,eO,eP,bb,ju,eQ,eR,F,aB,ch,jv,ci,cj,jw int32
var ck,eS,y,eT,eU,eV,S,bc,eW,cl,jx,eX,eY,ab,eZ,e0 int32
var e1,jy,bd,G,e2,jz,e3,e4,aC,jA,e5,be,e6,e7,bf,jB int32
var e8,e9,aD,fa,jC,jD,fb,jE,fc,cm,H,fd,jF,jG,jH,jI int32
var jJ,jK,T,cn,jL,fe,ff,ac,fg,fh,fi,jM,bg,I,fj,jN int32
var fk,fl,aE,jO,fm,bh,fn,fo,co,fp,jP,jQ,jR,jS,jT,jU int32
var c,jV,jW,jX,jY,bi,jZ,fq,j0,j1,j2,fr,j3,fs,j4,bj int32
var j5,j6,j7,j8,ft,j9,ka,fu,kb,bk,kc,kd,fv,z,cp,aF int32
var cq,aG,cr,ad,cs,ke,fw,fx,ae,af,kf,ag,J,fy,kg,fz int32
var fA,aH,kh,fB,bl,fC,fD,ct,aI,fE,bm,ki,kj,fF,ah,g int32
var cu,cv,kk,fG,fH,ai,aj,kl,ak,K,fI,km,fJ,fK,aJ,kn int32
var fL,bn,fM,fN,cw,aK,fO,bo,ko,kp,fP,al,U,cx,kq,am int32
var kr,fQ,cy,bp,fR,fS,cz,fT,fU,fV,cA,fW,cB,cC,ks,kt int32
var ku,kv,kw,an,kx,fX,fY,cD,cE,fZ,cF,ky,cG,cH,aL,f0 int32
var bq,kz,kA,f1,ao,ap,kB,cI,cJ,kC,cK,f2,A,f3,f4,f5 int32
var V,br,cL,kD,cM,cN,kE,cO,f6,B,f7,f8,f9,W,bs,kF int32
var kG,kH,kI,bt,kJ,kK,kL,kM,ga,kN,kO,kP,kQ,aq,kR,kS int32
var gb,bu,bv,bw,kT,kU,kV,kW,gc,kX,kY,kZ,k0,gd,j,cP int32
var k1,k2,ge,bx,k3,k4,k5,k6,gf,k7,k8,by,cQ,gg,gh,bz int32
var aM,cR,k9,la,lb,aN,cS,cT,lc,ld,le,X,lf,lg,lh,li int32
var bA,lj,lk,ll,lm,gi,ln,lo,aO,gj,ar,lp,lq,aP,lr,ls int32
var gk,lt,lu,gl,aQ,lv,lw,lx,ly,lz,lA,lB,lC,lD,lE,as int32
var cU,lF,lG,lH,cV,lI,lJ,cW int32
var cX,bB,gm,lK,lL,bC,lM,lN,lO,gn,lP,lQ int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gN,hg,hv,hy,hT,hV,hX,hZ,h5,jS,ks,kF,kH,kP,lv,lx
_,_,_,_=lz,lB,lD,lI
q=0
gp=m.G0
gq=m.G4
if gp-gq<65536{goto ah
}
gr=m.G0
b=gr-400
m.G0=b
if l3<=l2{cW=q
goto r
}
gs= *_i32(a,uint32(l6))
if 0<gs{cW=q
goto r
}
gt=2
*_u16(a,uint32(b)+340)=uint16(gt)
*_i32(a,uint32(b)+336)=26254004
cY=0
*_i32(a,uint32(b)+332)=cY
gu=int32(*_u8(a,uint32(l1)+8))
if gu&4==cY{goto ai
}
cX= *_i64(a,uint32(l1)+32)
bB=base.I64_extend_i32_s(l2)
if bB<cX{bC=bB
goto o
}
gm=base.I64_extend_i32_s(l3)
lK= *_i64(a,uint32(l1)+16)
if lK<gm{bC=bB
goto o
}
lL=int64(*_i32(a,uint32(l1)+28))
if lL<gm-cX{bC=bB
goto o
}
gv= *_i32(a,uint32(l1)+48)
cZ=1
*_i32(a,uint32(b)+328)=gv+l2<<(uint(cZ)%32)-base.I32_wrap_i64(cX)<<(uint(cZ)%32)
Fn35513(m,b+336,0,b+328,l3-l2)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
gx= *_i32(a,uint32(b)+328)
*_i32(a,uint32(b))=gx
z:c9= *_i32(a,uint32(l0)+616)
g4= *_i32(a,uint32(c9))
g5= *_i32(a,uint32(g4)+44)
g6=m.T0[g5].(func(*base.Module,int32,int32,int32)int32)(m,c9,b+336,l6)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if g6==0{goto aj
}
ak:bY=b+336
dM=0
dN=2147483647
h1= *_i32(a,uint32(bY)+16)
dO=int32(*_u16(a,uint32(bY)+4))
if dO&2!=0{goto al
}
dP=h1
am:h2= *_i32(a,uint32(bY)+8)
dQ=base.I32_extend16_s(dO)
if dQ<0{goto an
}
aZ=dQ>>5
ao:if dM<aZ{goto ap
}
bZ=aZ
aq:dR=aZ-bZ
if dN<dR{goto ar
}
dS=dR
as:e=Fn35775(m,dP+bZ<<1,dS)
a=m.M
h3= *_i32(a,uint32(b)+344)
dT=int32(*_i16(a,uint32(b)+340))
if dT<0{goto at
}
dU=dT>>5
au:if e==dU{goto A
}
dV= *_i32(a,uint32(b)+332)
if dV==0{goto av
}
aw:dW=0
t=dW
ax=dW
ax:o= *_i32(a,uint32(b)+332)
ay= *_i32(a,uint32(o)+4)
if dV!=0{goto ay
}
if-1<=ay{goto az
}
aA:ie=Fn35902(m,o,ay+1,l6)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
if ie==0{goto B
}
ih= *_i32(a,uint32(o)+4)
dX=ih
aB:ii= *_i32(a,uint32(o)+16)
*_i32(a,uint32(ii+dX<<2))=l2+t
ij= *_i32(a,uint32(o)+4)
*_i32(a,uint32(o)+4)=ij+1
B:ik= *_i32(a,uint32(b)+344)
dY=int32(*_i16(a,uint32(b)+340))
if dY<0{goto aC
}
dZ=dY>>5
aD:if t==dZ{goto A
}
b3=b+336
il= *_i32(a,uint32(b3)+8)
d0=int32(*_u16(a,uint32(b3)+4))
d1=base.I32_extend16_s(d0)
if d1<0{goto aE
}
Z=d1>>5
aF:if t<Z{goto aG
}
d2=Z
aH:d3=0
if d3<=t{goto aI
}
d4=d3
aJ:im= *_i32(a,uint32(b3)+16)
if d0&2!=0{goto aK
}
a0=im
aL:D=d4
d5=2
aM:if D<Z{goto aN
}
if 0<=Z{b4=D
goto C
}
d6=int32(*_u16(a,uint32(a0+D<<1)))
if d6==0{b4=D
goto C
}
d7=d6
aO:az=D+1
if d7&64512!=55296{a1=az
goto D
}
if az==Z{a1=az
goto D
}
io=int32(*_u16(a,uint32(a0+az<<1)))
if io&64512==56320{goto aP
}
d8=az
aQ:a1=d8
D:d9=1
ea=d5-d9
if d9<ea{D=a1
d5=ea
goto aM
}
b4=a1
C:t=b4
ax=ax+1
goto ax
ah:base.Wasm_trap_unreachable()
for{}
r:m.G0=b+400
return cW
s:lI=Fn35521(m,b+336)
a=m.M
lJ=m.ExcPending
if lJ!=0{goto a
}
cW=cV
goto r
m:cU= *_i32(a,uint32(b)+332)
if cU==0{cV=as
goto s
}
lF= *_i32(a,uint32(cU))
lG= *_i32(a,uint32(lF)+4)
m.T0[lG].(func(*base.Module,int32))(m,cU)
a=m.M
lH=m.ExcPending
if lH!=0{goto a
}
cV=as
goto s
o:Fn35793(m,l1,bC)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
lM=Fn35791(m,l1)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
if lM<base.I64_extend_i32_s(l3){goto aR
}
bD=l3
aS:c0=Fn34278(m,20)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if c0!=0{goto aT
}
gE= *_i32(a,uint32(l6))
if 0<gE{as=q
goto m
}
*_i32(a,uint32(l6))=7
cV=q
goto s
ai:bC=base.I64_extend_i32_s(l2)
goto o
a:return 0
aR:lN=Fn35791(m,l1)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
bD=base.I32_wrap_i64(lN)
goto aS
E:lO=Fn35792(m,l1)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
gn=base.I64_extend_i32_s(bD)
if lO<gn{goto F
}
aU:L= *_i32(a,uint32(b)+332)
aT= *_i32(a,uint32(L)+4)
if-1<=aT{goto aV
}
aW:gZ=Fn35902(m,L,aT+1,l6)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
if gZ==0{goto z
}
g1= *_i32(a,uint32(L)+4)
c8=g1
aX:g2= *_i32(a,uint32(L)+16)
*_i32(a,uint32(g2+c8<<2))=bD
g3= *_i32(a,uint32(L)+4)
*_i32(a,uint32(L)+4)=g3+1
goto z
aY:gF= *_i32(a,uint32(bE))
gG= *_i32(a,uint32(gF)+4)
m.T0[gG].(func(*base.Module,int32))(m,bE)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
gI= *_i32(a,uint32(l6))
if 0<gI{as=q
goto m
}
goto E
aT:bE=Fn35894(m,c0,l6)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
gD= *_i32(a,uint32(l6))
if 0<gD{goto aY
}
*_i32(a,uint32(b)+332)=bE
goto E
F:lP=Fn35792(m,l1)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
gL=Fn35789(m,l1)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
gN=Fn35532(m,b+336,gL)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
bF= *_i32(a,uint32(b)+332)
c1= *_i32(a,uint32(bF)+4)
gP= *_i32(a,uint32(b)+344)
c2=int32(*_i16(a,uint32(b)+340))
if c2<0{goto aZ
}
c3=c2>>5
a0:if c1<c3{goto a1
}
a2:lQ=Fn35792(m,l1)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
if lQ<gn{goto F
}
goto aU
aZ:c3=gP
goto a0
a1:at=c1
aR=bF
aS=bF+4
a3:if-1<=at{goto a4
}
a5:gR=Fn35902(m,aR,at+1,l6)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
if gR==0{goto a6
}
gT= *_i32(a,uint32(aS))
c4=gT
a7:gU= *_i32(a,uint32(aR)+16)
*_i32(a,uint32(gU+c4<<2))=base.I32_wrap_i64(lP)
gV= *_i32(a,uint32(aS))
*_i32(a,uint32(aS))=gV+1
a6:bG= *_i32(a,uint32(b)+332)
c5= *_i32(a,uint32(bG)+4)
gW= *_i32(a,uint32(b)+344)
c6=int32(*_i16(a,uint32(b)+340))
if c6<0{goto a8
}
c7=c6>>5
a9:if c5<c7{at=c5
aR=bG
aS=bG+4
goto a3
}
goto a2
a4:gQ= *_i32(a,uint32(aR)+8)
if at<gQ{c4=at
goto a7
}
goto a5
a8:c7=gW
goto a9
aV:gY= *_i32(a,uint32(L)+8)
if aT<gY{c8=aT
goto aX
}
goto aW
G:Fn35801(m,b+24)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
c=Fn35895(m,b+4,b5,l6)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
if e<0{goto t
}
jW= *_i32(a,uint32(d)+4)
if jW<=e{goto t
}
jX= *_i32(a,uint32(d)+16)
jY= *_i32(a,uint32(jX+e<<2))
if jY!= -1{goto t
}
bi= *_i32(a,uint32(c)+4)
if-1<=bi{goto ba
}
bb:fq=1
j0=Fn35902(m,c,bi+fq,l6)
a=m.M
j1=m.ExcPending
if j1!=0{goto a
}
if j0==0{j=fq
goto b
}
j2= *_i32(a,uint32(c)+4)
fr=j2
bc:j3= *_i32(a,uint32(c)+16)
*_i32(a,uint32(j3+fr<<2))=e
fs=1
j4= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=j4+fs
j=fs
b:cP= *_i32(a,uint32(l4)+4)
if cP!=0{goto bd
}
be:bx= *_i32(a,uint32(c)+4)
if-1<=bx{goto bf
}
bg:k4=Fn35902(m,c,bx+1,l6)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
if k4==0{goto bh
}
k6= *_i32(a,uint32(c)+4)
gf=k6
bi:k7= *_i32(a,uint32(c)+16)
*_i32(a,uint32(k7+gf<<2))=0
k8= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=k8+1
bh:by=j+1
bj:cQ=0
if cQ<by{goto bk
}
ar=cQ
bl:lp=Fn35796(m,l1,base.I64_extend_i32_s(l3))
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
aP= *_i32(a,uint32(l4)+4)
if aP==0{aQ=ar
goto p
}
if aP<=0{goto bm
}
lr= *_i32(a,uint32(l4)+16)
ls= *_i32(a,uint32(lr+aP<<2-4))
gk=ls
bn:if gk!=l3{aQ=ar
goto p
}
if l5!=0{goto bo
}
if 0<aP{goto bp
}
bq:aQ=ar-1
p:lv=Fn35896(m,c)
a=m.M
lw=m.ExcPending
if lw!=0{goto a
}
lx=Fn35896(m,u)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
lz=Fn35896(m,P)
a=m.M
lA=m.ExcPending
if lA!=0{goto a
}
lB=Fn35896(m,f)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
lD=Fn35896(m,d)
a=m.M
lE=m.ExcPending
if lE!=0{goto a
}
as=aQ
goto m
u:jS=Fn35521(m,b+24)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
as=q
goto m
br:jP= *_i32(a,uint32(k))
jQ= *_i32(a,uint32(jP)+4)
m.T0[jQ].(func(*base.Module,int32))(m,k)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
goto u
aj:g8=2
*_u16(a,uint32(b)+28)=uint16(g8)
*_i32(a,uint32(b)+24)=26254004
da=Fn34278(m,20)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
if da==0{goto bs
}
k=Fn35894(m,da,l6)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
hc= *_i32(a,uint32(l6))
if 0<hc{goto br
}
db=2
*_u16(a,uint32(b)+268)=uint16(db)
dc=26254004
*_i32(a,uint32(b)+264)=dc
*_u16(a,uint32(b)+204)=uint16(db)
*_i32(a,uint32(b)+200)=dc
hd= *_i32(a,uint32(b)+344)
dd=int32(*_i16(a,uint32(b)+340))
if dd<0{goto bt
}
bH=dd>>5
bu:if 0<bH{goto bv
}
aw=bH
bw:bV= *_i32(a,uint32(b)+332)
if bV!=0{goto bx
}
aY=l2+aw
v:Fn33044(m,k,aY,l6)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
bX= *_i32(a,uint32(b)+332)
if bX!=0{goto by
}
bz: *_i32(a,uint32(b)+332)=k
hT=Fn35529(m,b+336,b+24)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
hV=Fn35521(m,b+200)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
hX=Fn35521(m,b+264)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
hZ=Fn35521(m,b+24)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
goto ak
bs:ha= *_i32(a,uint32(l6))
if 0<ha{goto u
}
*_i32(a,uint32(l6))=7
goto u
bt:bH=hd
goto bu
bv:l=0
bA:de=int32(*_u16(a,uint32(b)+268))
if de&1!=0{goto bB
}
df=de&30
bC: *_u16(a,uint32(b)+268)=uint16(df)
bI=b+336
he= *_i32(a,uint32(bI)+8)
bJ=int32(*_i16(a,uint32(bI)+4))
if bJ<0{goto bD
}
bK=bJ>>5
bE:if uint32(bK)<=uint32(l){N=65535
goto c
}
hf= *_i32(a,uint32(bI)+16)
if bJ&2!=0{goto bF
}
bL=hf
bG:dg=bL+l<<1
r=int32(*_u16(a,uint32(dg)))
if r&63488!=55296{N=r
goto c
}
if r&1024==0{goto bH
}
if l<=0{N=r
goto c
}
dj=int32(*_u16(a,uint32(dg-2)))
if dj&64512!=55296{N=r
goto c
}
N=r+dj<<10-56613888
c:dk=N
bI:dl=dk
aU=l
bJ:hg=Fn35532(m,b+264,dl)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
bM=b+336
hi= *_i32(a,uint32(bM)+8)
dm=int32(*_u16(a,uint32(bM)+4))
dn=base.I32_extend16_s(dm)
if dn<0{goto bK
}
Y=dn>>5
bL:if aU<Y{goto bM
}
do=Y
bN:dp=0
if dp<=aU{goto bO
}
dq=dp
bP:hj= *_i32(a,uint32(bM)+16)
if dm&2!=0{goto bQ
}
aV=hj
bR:C=dq
dr=2
bS:if C<Y{goto bT
}
if 0<=Y{n=C
goto H
}
ds=int32(*_u16(a,uint32(aV+C<<1)))
if ds==0{n=C
goto H
}
dt=ds
bU:au=C+1
if dt&64512!=55296{aW=au
goto I
}
if au==Y{aW=au
goto I
}
hl=int32(*_u16(a,uint32(aV+au<<1)))
if hl&64512==56320{goto bV
}
du=au
bW:aW=du
I:dv=1
dw=dr-dv
if dv<dw{C=aW
dr=dw
goto bS
}
n=aW
H:hm= *_i32(a,uint32(b)+344)
dx=int32(*_i16(a,uint32(b)+340))
if dx<0{goto bX
}
dy=dx>>5
bY:if n==dy{goto bZ
}
bN=b+336
hn= *_i32(a,uint32(bN)+8)
bO=int32(*_i16(a,uint32(bN)+4))
if bO<0{goto b0
}
bP=bO>>5
b1:if uint32(bP)<=uint32(n){O=65535
goto d
}
ho= *_i32(a,uint32(bN)+16)
if bO&2!=0{goto b2
}
bQ=ho
b3:dz=bQ+n<<1
s=int32(*_u16(a,uint32(dz)))
if s&63488!=55296{O=s
goto d
}
if s&1024==0{goto b4
}
if n<=0{O=s
goto d
}
dC=int32(*_u16(a,uint32(dz-2)))
if dC&64512!=55296{O=s
goto d
}
O=s+dC<<10-56613888
d:bR=O
b5:dD= *_i32(a,uint32(l0)+616)
hp= *_i32(a,uint32(dD))
hq= *_i32(a,uint32(hp)+60)
hr=m.T0[hq].(func(*base.Module,int32,int32)int32)(m,dD,bR)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
if hr==0{dl=bR
aU=n
goto bJ
}
bZ:dE= *_i32(a,uint32(l0)+616)
ht= *_i32(a,uint32(dE))
hu= *_i32(a,uint32(ht)+12)
hv=m.T0[hu].(func(*base.Module,int32,int32,int32,int32)int32)(m,dE,b+264,b+200,l6)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
dF=0
hx= *_i32(a,uint32(b)+208)
dG=int32(*_i16(a,uint32(b)+204))
if dG<dF{goto b6
}
dH=dG>>5
b7:hy=Fn35560(m,b+24,b+200,dF,dH)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
bS= *_i32(a,uint32(b)+332)
if bS!=0{goto b8
}
aX=l2+l
q:av= *_i32(a,uint32(k)+4)
hD= *_i32(a,uint32(b)+32)
dI=int32(*_i16(a,uint32(b)+28))
if dI<0{goto b9
}
dJ=dI>>5
ca:if av<dJ{goto cb
}
cc:hL= *_i32(a,uint32(b)+344)
dL=int32(*_i16(a,uint32(b)+340))
if dL<0{goto cd
}
bU=dL>>5
ce:if n<bU{l=n
goto bA
}
aw=bU
goto bw
bB:df=2
goto bC
bD:bK=he
goto bE
bF:bL=b+342
goto bG
bH:dh=l+1
if dh==bK{N=r
goto c
}
di=int32(*_u16(a,uint32(bL+dh<<1)))
if di&64512!=56320{N=r
goto c
}
dk=r<<10+di-56613888
goto bI
bK:Y=hi
goto bL
bM:do=aU
goto bN
bO:dq=do
goto bP
bQ:aV=b+342
goto bR
bT:hk=int32(*_u16(a,uint32(aV+C<<1)))
dt=hk
goto bU
bV:du=C+2
goto bW
bX:dy=hm
goto bY
b0:bP=hn
goto b1
b2:bQ=b+342
goto b3
b4:dA=n+1
if dA==bP{O=s
goto d
}
dB=int32(*_u16(a,uint32(bQ+dA<<1)))
if dB&64512!=56320{O=s
goto d
}
bR=s<<10+dB-56613888
goto b5
b6:dH=hx
goto b7
b8:bT=0
if l<bT{aX=bT
goto q
}
hA= *_i32(a,uint32(bS)+4)
if hA<=l{aX=bT
goto q
}
hB= *_i32(a,uint32(bS)+16)
hC= *_i32(a,uint32(hB+l<<2))
aX=hC
goto q
b9:dJ=hD
goto ca
cb:if-1<=av{goto cf
}
cg:hF=Fn35902(m,k,av+1,l6)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
if hF==0{goto ch
}
hH= *_i32(a,uint32(k)+4)
dK=hH
ci:hI= *_i32(a,uint32(k)+16)
*_i32(a,uint32(hI+dK<<2))=aX
hJ= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=hJ+1
ch:hK= *_i32(a,uint32(l6))
if hK<=0{goto q
}
goto cc
cf:hE= *_i32(a,uint32(k)+8)
if av<hE{dK=av
goto ci
}
goto cg
cd:bU=hL
goto ce
bx:bW=0
if aw<bW{aY=bW
goto v
}
hM= *_i32(a,uint32(bV)+4)
if hM<=aw{aY=bW
goto v
}
hN= *_i32(a,uint32(bV)+16)
hO= *_i32(a,uint32(hN+aw<<2))
aY=hO
goto v
by:hQ= *_i32(a,uint32(bX))
hR= *_i32(a,uint32(hQ)+4)
m.T0[hR].(func(*base.Module,int32))(m,bX)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
goto bz
A:b5=e+1
d=Fn35895(m,b+200,b5,l6)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
a2= *_i32(a,uint32(d)+4)
if-1<=a2{goto cj
}
ck:ir=Fn35902(m,d,a2+1,l6)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
if ir==0{goto cl
}
it= *_i32(a,uint32(d)+4)
eb=it
cm:iu= *_i32(a,uint32(d)+16)
*_i32(a,uint32(iu+eb<<2))=0
iv= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=iv+1
cl:if 0<e{goto cn
}
co:f=Fn35895(m,b+180,b5,l6)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
if 0<=e{goto cp
}
cq:P=Fn35895(m,b+160,e,l6)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
Fn35898(m,P,e)
a=m.M
iK=m.ExcPending
if iK!=0{goto a
}
u=Fn35895(m,b+140,e,l6)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
Fn35898(m,u,e)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
ei=b+24
ej=112
base.MemoryFill(m,ei,int32(0),ej)
*_i32(a,uint32(b)+36)=ej
*_i32(a,uint32(b)+24)=878368812
ek=Fn35803(m,ei,b+336,l6)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
iO= *_i32(a,uint32(l6))
if iO<=0{goto cr
}
cs:if e<=0{goto G
}
i=0
h=q
b6=q
ct:iQ= *_i32(a,uint32(d)+4)
if i<iQ{goto cu
}
cv:Fn35793(m,b+24,base.I64_extend_i32_s(h))
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
el= *_i32(a,uint32(l0)+612)
em=0
iU= *_i32(a,uint32(u)+16)
iV= *_i32(a,uint32(P)+16)
iW= *_i32(a,uint32(el))
iX= *_i32(a,uint32(iW)+8)
p=m.T0[iX].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,el,b+24,20,e,em,iU,iV,em)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
if p==0{goto J
}
iZ= *_i32(a,uint32(u)+4)
if iZ<=0{goto J
}
i0= *_i32(a,uint32(u)+16)
i1= *_i32(a,uint32(i0))
if i1==1{a5=p
goto K
}
J:b7=b+336
i2= *_i32(a,uint32(b7)+8)
b8=int32(*_i16(a,uint32(b7)+4))
if b8<0{goto cw
}
b9=b8>>5
cx:if uint32(b9)<=uint32(h){Q=65535
goto e
}
i3= *_i32(a,uint32(b7)+16)
if b8&2!=0{goto cy
}
ca=i3
cz:en=ca+h<<1
v=int32(*_u16(a,uint32(en)))
if v&63488!=55296{Q=v
goto e
}
if v&1024==0{goto cA
}
if h<=0{Q=v
goto e
}
eq=int32(*_u16(a,uint32(en-2)))
if eq&64512!=55296{Q=v
goto e
}
Q=v+eq<<10-56613888
e:er=Q
cB:i4=Fn35425(m,l0+156,er)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
if i4!=0{a5=p
goto K
}
if p<0{goto L
}
i6= *_i32(a,uint32(P)+4)
if i6<=p{goto L
}
i7= *_i32(a,uint32(P)+16)
*_i32(a,uint32(i7+p<<2))=255
L:if p<0{goto M
}
i8= *_i32(a,uint32(u)+4)
if i8<=p{goto M
}
i9= *_i32(a,uint32(u)+16)
*_i32(a,uint32(i9+p<<2))=1
M:a5=p+1
K:if 0<a5{goto cC
}
cD:cb=b+336
jo= *_i32(a,uint32(cb)+8)
cc=int32(*_i16(a,uint32(cb)+4))
if cc<0{goto cE
}
cd=cc>>5
cF:if uint32(cd)<=uint32(h){R=65535
goto f
}
jp= *_i32(a,uint32(cb)+16)
if cc&2!=0{goto cG
}
ce=jp
cH:ez=ce+h<<1
x=int32(*_u16(a,uint32(ez)))
if x&63488!=55296{R=x
goto f
}
if x&1024==0{goto cI
}
if h<=0{R=x
goto f
}
eC=int32(*_u16(a,uint32(ez-2)))
if eC&64512!=55296{R=x
goto f
}
R=x+eC<<10-56613888
f:a8=R
cJ:cf=base.B2i32(uint32(a8-65382)<58)|base.B2i32(a8!=12539)&base.B2i32(uint32(a8-12449)<94)
if cf==0{goto cK
}
eD=1
if(b6^eD)&eD==0{T=cf
goto g
}
eE=1
cg=b+336
jq= *_i32(a,uint32(cg)+8)
eF=int32(*_u16(a,uint32(cg)+4))
eG=base.I32_extend16_s(eF)
if eG<0{goto cL
}
aa=eG>>5
cM:if h<aa{goto cN
}
eH=aa
cO:eI=0
if eI<=h{goto cP
}
eJ=eI
cQ:jr= *_i32(a,uint32(cg)+16)
if eF&2!=0{goto cR
}
a9=jr
cS:E=eJ
eK=2
cT:if E<aa{goto cU
}
if 0<=aa{bb=E
goto N
}
eL=int32(*_u16(a,uint32(a9+E<<1)))
if eL==0{bb=E
goto N
}
eM=eL
cV:aA=E+1
if eM&64512!=55296{ba=aA
goto O
}
if aA==aa{ba=aA
goto O
}
jt=int32(*_u16(a,uint32(a9+aA<<1)))
if jt&64512==56320{goto cW
}
eN=aA
cX:ba=eN
O:eO=1
eP=eK-eO
if eO<eP{E=ba
eK=eP
goto cT
}
bb=ba
N:ju= *_i32(a,uint32(b)+344)
eQ=int32(*_i16(a,uint32(b)+340))
if eQ<0{goto cY
}
eR=eQ>>5
cZ:if eR<=bb{aD=eE
goto P
}
F=bb
aB=eE
c0:ch=b+336
jv= *_i32(a,uint32(ch)+8)
ci=int32(*_i16(a,uint32(ch)+4))
if ci<0{goto c1
}
cj=ci>>5
c2:if uint32(cj)<=uint32(F){S=65535
goto h
}
jw= *_i32(a,uint32(ch)+16)
if ci&2!=0{goto c3
}
ck=jw
c4:eS=ck+F<<1
y=int32(*_u16(a,uint32(eS)))
if y&63488!=55296{S=y
goto h
}
if y&1024==0{goto c5
}
if F<=0{S=y
goto h
}
eV=int32(*_u16(a,uint32(eS-2)))
if eV&64512!=55296{S=y
goto h
}
S=y+eV<<10-56613888
h:bc=S
c6:if uint32(bc-65382)<58{goto Q
}
if base.B2i32(bc!=12539)&base.B2i32(uint32(bc-12449)<94)!=0{goto Q
}
aD=aB
P:fa= *_i32(a,uint32(d)+4)
if i<fa{goto c7
}
fb=0
c8:if uint32(aD)<=8{goto c9
}
fc=8192
da:cm=1
H=aD+i
if fa<=H{T=cm
goto g
}
fd=fb+fc
jF= *_i32(a,uint32(d)+16)
jG= *_i32(a,uint32(jF+H<<2))
if uint32(jG)<=uint32(fd){T=cm
goto g
}
if H<0{goto R
}
jH= *_i32(a,uint32(d)+4)
if jH<=H{goto R
}
jI= *_i32(a,uint32(d)+16)
*_i32(a,uint32(jI+H<<2))=fd
R:if H<0{goto S
}
jJ= *_i32(a,uint32(f)+4)
if jJ<=H{goto S
}
jK= *_i32(a,uint32(f)+16)
*_i32(a,uint32(jK+H<<2))=i
S:T=cm
g:cn=b+336
jL= *_i32(a,uint32(cn)+8)
fe=int32(*_u16(a,uint32(cn)+4))
ff=base.I32_extend16_s(fe)
if ff<0{goto db
}
ac=ff>>5
dc:if h<ac{goto dd
}
fg=ac
de:fh=0
if fh<=h{goto df
}
fi=fh
dg:jM= *_i32(a,uint32(cn)+16)
if fe&2!=0{goto dh
}
bg=jM
di:I=fi
fj=2
dj:if I<ac{goto dk
}
if 0<=ac{co=I
goto T
}
fk=int32(*_u16(a,uint32(bg+I<<1)))
if fk==0{co=I
goto T
}
fl=fk
dl:aE=I+1
if fl&64512!=55296{bh=aE
goto U
}
if aE==ac{bh=aE
goto U
}
jO=int32(*_u16(a,uint32(bg+aE<<1)))
if jO&64512==56320{goto dm
}
fm=aE
dn:bh=fm
U:fn=1
fo=fj-fn
if fn<fo{I=bh
fj=fo
goto dj
}
co=bh
T:fp=i+1
if fp!=e{i=fp
h=co
b6=T
goto ct
}
goto G
al:dP=b+342
goto am
an:aZ=h2
goto ao
ap:bZ=dM
goto aq
ar:dS=dN
goto as
at:dU=h3
goto au
av:b0=Fn34278(m,20)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
if b0!=0{goto do
}
dp:Fn31672(m,b+332,b0,l6)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
h8= *_i32(a,uint32(l6))
if 0<h8{as=q
goto m
}
goto aw
do:h5=Fn35894(m,b0,l6)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
goto dp
ay:b1=0
if t<b1{b2=b1
goto V
}
if ay<=t{b2=b1
goto V
}
h9= *_i32(a,uint32(o)+16)
ia= *_i32(a,uint32(h9+t<<2))
b2=ia
V:if ax<0{goto W
}
ib= *_i32(a,uint32(o)+4)
if ib<=ax{goto W
}
ic= *_i32(a,uint32(o)+16)
*_i32(a,uint32(ic+ax<<2))=b2
W:goto B
az:id= *_i32(a,uint32(o)+8)
if ay<id{dX=ay
goto aB
}
goto aA
aC:dZ=ik
goto aD
aE:Z=il
goto aF
aG:d2=t
goto aH
aI:d4=d2
goto aJ
aK:a0=b+342
goto aL
aN:in=int32(*_u16(a,uint32(a0+D<<1)))
d7=in
goto aO
aP:d8=D+2
goto aQ
cj:iq= *_i32(a,uint32(d)+8)
if a2<iq{eb=a2
goto cm
}
goto ck
cn:ec=e
dq:a3= *_i32(a,uint32(d)+4)
if-1<=a3{goto dr
}
ds:ix=Fn35902(m,d,a3+1,l6)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
if ix==0{goto dt
}
iz= *_i32(a,uint32(d)+4)
ed=iz
du:iA= *_i32(a,uint32(d)+16)
*_i32(a,uint32(iA+ed<<2))= -1
iB= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=iB+1
dt:ee=ec-1
if ee!=0{ec=ee
goto dq
}
goto co
dr:iw= *_i32(a,uint32(d)+8)
if a3<iw{ed=a3
goto du
}
goto ds
cp:ef=e+1
dv:a4= *_i32(a,uint32(f)+4)
if-1<=a4{goto dw
}
dx:iE=Fn35902(m,f,a4+1,l6)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
if iE==0{goto dy
}
iG= *_i32(a,uint32(f)+4)
eg=iG
dz:iH= *_i32(a,uint32(f)+16)
*_i32(a,uint32(iH+eg<<2))= -1
iI= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=iI+1
dy:eh=ef-1
if eh!=0{ef=eh
goto dv
}
goto cq
dw:iD= *_i32(a,uint32(f)+8)
if a4<iD{eg=a4
goto dz
}
goto dx
cr:iP= *_i32(a,uint32(ek)+8)
*_i32(a,uint32(ek)+8)=iP|8
goto cs
cu:iR= *_i32(a,uint32(d)+16)
iS= *_i32(a,uint32(iR+i<<2))
if iS== -1{T=b6
goto g
}
goto cv
cw:b9=i2
goto cx
cy:ca=b+342
goto cz
cA:eo=h+1
if eo==b9{Q=v
goto e
}
ep=int32(*_u16(a,uint32(ca+eo<<1)))
if ep&64512!=56320{Q=v
goto e
}
er=v<<10+ep-56613888
goto cB
cC:es=0
a6=es
a7=es
dA:et= *_i32(a,uint32(d)+4)
if i<et{goto dB
}
eu=0
dC:jc= *_i32(a,uint32(P)+4)
if a6<jc{goto dD
}
ev=0
dE:jf= *_i32(a,uint32(u)+4)
if a6<jf{goto dF
}
ew=0
dG:w=ew+i
if w<0{goto n
}
if et<=w{goto n
}
ex=eu+ev
ji= *_i32(a,uint32(d)+16)
jj= *_i32(a,uint32(ji+w<<2))
if uint32(jj)<=uint32(ex){goto n
}
if w<0{goto X
}
jk= *_i32(a,uint32(d)+4)
if jk<=w{goto X
}
jl= *_i32(a,uint32(d)+16)
*_i32(a,uint32(jl+w<<2))=ex
X:if w<0{goto n
}
jm= *_i32(a,uint32(f)+4)
if jm<=w{goto n
}
jn= *_i32(a,uint32(f)+16)
*_i32(a,uint32(jn+w<<2))=i
n:ey=a6+1
if a5!=ey{a6=ey
a7=a7+4
goto dA
}
goto cD
dB:ja= *_i32(a,uint32(d)+16)
jb= *_i32(a,uint32(ja+i<<2))
eu=jb
goto dC
dD:jd= *_i32(a,uint32(P)+16)
je= *_i32(a,uint32(jd+a7))
ev=je
goto dE
dF:jg= *_i32(a,uint32(u)+16)
jh= *_i32(a,uint32(jg+a7))
ew=jh
goto dG
cE:cd=jo
goto cF
cG:ce=b+342
goto cH
cI:eA=h+1
if eA==cd{R=x
goto f
}
eB=int32(*_u16(a,uint32(ce+eA<<1)))
if eB&64512!=56320{R=x
goto f
}
a8=x<<10+eB-56613888
goto cJ
cK:T=cf
goto g
cL:aa=jq
goto cM
cN:eH=h
goto cO
cP:eJ=eH
goto cQ
cR:a9=b+342
goto cS
cU:js=int32(*_u16(a,uint32(a9+E<<1)))
eM=js
goto cV
cW:eN=E+2
goto cX
cY:eR=ju
goto cZ
dH:if 18<uint32(aB){T=1
goto g
}
aD=eW
goto P
Q:eW=aB+1
cl=b+336
jx= *_i32(a,uint32(cl)+8)
eX=int32(*_u16(a,uint32(cl)+4))
eY=base.I32_extend16_s(eX)
if eY<0{goto dI
}
ab=eY>>5
dJ:if F<ab{goto dK
}
eZ=ab
dL:e0=0
if e0<=F{goto dM
}
e1=e0
dN:jy= *_i32(a,uint32(cl)+16)
if eX&2!=0{goto dO
}
bd=jy
dP:G=e1
e2=2
dQ:if G<ab{goto dR
}
if 0<=ab{bf=G
goto Y
}
e3=int32(*_u16(a,uint32(bd+G<<1)))
if e3==0{bf=G
goto Y
}
e4=e3
dS:aC=G+1
if e4&64512!=55296{be=aC
goto Z
}
if aC==ab{be=aC
goto Z
}
jA=int32(*_u16(a,uint32(bd+aC<<1)))
if jA&64512==56320{goto dT
}
e5=aC
dU:be=e5
Z:e6=1
e7=e2-e6
if e6<e7{G=be
e2=e7
goto dQ
}
bf=be
Y:jB= *_i32(a,uint32(b)+344)
e8=int32(*_i16(a,uint32(b)+340))
if e8<0{goto dV
}
e9=e8>>5
dW:if base.B2i32(bf<e9)&base.B2i32(uint32(aB)<19)!=0{F=bf
aB=eW
goto c0
}
goto dH
c1:cj=jv
goto c2
c3:ck=b+342
goto c4
c5:eT=F+1
if eT==cj{S=y
goto h
}
eU=int32(*_u16(a,uint32(ck+eT<<1)))
if eU&64512!=56320{S=y
goto h
}
bc=y<<10+eU-56613888
goto c6
dI:ab=jx
goto dJ
dK:eZ=F
goto dL
dM:e1=eZ
goto dN
dO:bd=b+342
goto dP
dR:jz=int32(*_u16(a,uint32(bd+G<<1)))
e4=jz
goto dS
dT:e5=G+2
goto dU
dV:e9=jB
goto dW
c7:jC= *_i32(a,uint32(d)+16)
jD= *_i32(a,uint32(jC+i<<2))
fb=jD
goto c8
c9:jE= *_i32(a,uint32(aD<<2)+uint32(_consts[132]))
fc=jE
goto da
db:ac=jL
goto dc
dd:fg=h
goto de
df:fi=fg
goto dg
dh:bg=b+342
goto di
dk:jN=int32(*_u16(a,uint32(bg+I<<1)))
fl=jN
goto dl
dm:fm=I+2
goto dn
t:if l5==0{goto dX
}
bj= *_i32(a,uint32(c)+4)
if-1<=bj{goto dY
}
dZ:j6=Fn35902(m,c,bj+1,l6)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
if j6==0{goto d0
}
j8= *_i32(a,uint32(c)+4)
ft=j8
d1:j9= *_i32(a,uint32(c)+16)
*_i32(a,uint32(j9+ft<<2))=e
ka= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=ka+1
d0:fu=0
kb= *_i32(a,uint32(l6))
if fu<kb{j=fu
goto b
}
bk=1
if e<0{j=bk
goto b
}
kc= *_i32(a,uint32(f)+4)
if kc<=e{j=bk
goto b
}
kd= *_i32(a,uint32(f)+16)
fv= *_i32(a,uint32(kd+e<<2))
if fv<=0{j=bk
goto b
}
cp=fv
cq=bk
cr=e
z=cp
aF=cq
aG=cr
d2:ad=b+336
cs=0
ke= *_i32(a,uint32(ad)+8)
fw=int32(*_u16(a,uint32(ad)+4))
fx=base.I32_extend16_s(fw)
if fx<cs{goto d3
}
ae=fx>>5
d4:if cs<ae{goto d5
}
af=ae
d6:kf= *_i32(a,uint32(ad)+16)
if fw&2!=0{goto d7
}
ag=kf
d8:if 0<z{goto d9
}
if z==0{g=af
goto i
}
if af<=0{g=af
goto i
}
ct=0-z
aI=af
ea:fE=1
bm=aI-fE
ki=int32(*_u16(a,uint32(ag+bm<<(uint(fE)%32))))
if ki&64512!=56320{goto eb
}
if uint32(aI)<2{ah=bm
goto aa
}
kj=int32(*_u16(a,uint32(ag+aI<<1-4)))
if kj&64512==55296{goto ec
}
fF=bm
ed:ah=fF
aa:if ct<2{g=ah
goto i
}
if 0<ah{ct=ct-1
aI=ah
goto ea
}
g=ah
i:cu=b+336
cv=0
kk= *_i32(a,uint32(cu)+8)
fG=int32(*_u16(a,uint32(cu)+4))
fH=base.I32_extend16_s(fG)
if fH<cv{goto ee
}
ai=fH>>5
ef:if cv<ai{goto eg
}
aj=ai
eh:kl= *_i32(a,uint32(cu)+16)
if fG&2!=0{goto ei
}
ak=kl
ej:if 0<aG{goto ek
}
if aG==0{U=aj
goto j
}
if aj<=0{U=aj
goto j
}
cw=0-aG
aK=aj
el:fO=1
bo=aK-fO
ko=int32(*_u16(a,uint32(ak+bo<<(uint(fO)%32))))
if ko&64512!=56320{goto em
}
if uint32(aK)<2{al=bo
goto ab
}
kp=int32(*_u16(a,uint32(ak+aK<<1-4)))
if kp&64512==55296{goto en
}
fP=bo
eo:al=fP
ab:if cw<2{U=al
goto j
}
if 0<al{cw=cw-1
aK=al
goto el
}
U=al
j:cx=U-g
kq=m.G0
am=kq-16
m.G0=am
kr= *_i32(a,uint32(ad)+8)
fQ=int32(*_u16(a,uint32(ad)+4))
cy=base.I32_extend16_s(fQ)
if cy<0{goto ep
}
bp=cy>>5
eq:if g<bp{goto er
}
fR=bp
es:fS=0
if fS<=g{goto et
}
cz=fS
eu:if fQ&17==0{goto ev
}
ew:cB= -2
cC=b+342
ac: *_i32(a,uint32(am)+12)=cC+cz<<1
ks=Fn35510(m,b+264,0,am+12,cB)
a=m.M
kt= *_i32(a,uint32(am)+12)
*_i32(a,uint32(am)+8)=kt
m.G0=am+16
ku= *_i32(a,uint32(l0)+628)
kv=Fn35262(m,ku,b+264)
a=m.M
kw=m.ExcPending
if kw!=0{goto a
}
if kv==0{goto ex
}
kP=Fn35521(m,b+264)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
aq=aF
w:kR= *_i32(a,uint32(f)+4)
if kR<=z{j=aq
goto b
}
kS= *_i32(a,uint32(f)+16)
gb= *_i32(a,uint32(kS+z<<2))
if 0<gb{cp=gb
cq=aq
cr=z
z=cp
aF=cq
aG=cr
goto d2
}
j=aq
goto b
ba:jZ= *_i32(a,uint32(c)+8)
if bi<jZ{fr=bi
goto bc
}
goto bb
ey:bu=1
bv=e
ez:bw= *_i32(a,uint32(c)+4)
if-1<=bw{goto eA
}
eB:kU=Fn35902(m,c,bw+1,l6)
a=m.M
kV=m.ExcPending
if kV!=0{goto a
}
if kU==0{goto eC
}
kW= *_i32(a,uint32(c)+4)
gc=kW
eD:kX= *_i32(a,uint32(c)+16)
*_i32(a,uint32(kX+gc<<2))=bv
kY= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=kY+1
eC:kZ= *_i32(a,uint32(f)+4)
if kZ<=bv{j=bu
goto b
}
k0= *_i32(a,uint32(f)+16)
gd= *_i32(a,uint32(k0+bv<<2))
if 0<gd{bu=bu+1
bv=gd
goto ez
}
j=bu
goto b
dX:if 0<e{goto ey
}
j=0
goto b
dY:j5= *_i32(a,uint32(c)+8)
if bj<j5{ft=bj
goto d1
}
goto dZ
d3:ae=ke
goto d4
d5:af=cs
goto d6
d7:ag=b+342
goto d8
d9:J=af
fy=z+1
eE:if J<ae{goto eF
}
if 0<=ae{g=J
goto i
}
fz=int32(*_u16(a,uint32(ag+J<<1)))
if fz==0{g=J
goto i
}
fA=fz
eG:aH=J+1
if fA&64512!=55296{bl=aH
goto ad
}
if aH==ae{bl=aH
goto ad
}
kh=int32(*_u16(a,uint32(ag+aH<<1)))
if kh&64512==56320{goto eH
}
fB=aH
eI:bl=fB
ad:fC=1
fD=fy-fC
if fC<fD{J=bl
fy=fD
goto eE
}
g=bl
goto i
eF:kg=int32(*_u16(a,uint32(ag+J<<1)))
fA=kg
goto eG
eH:fB=J+2
goto eI
eb:ah=bm
goto aa
ec:fF=aI-2
goto ed
ee:ai=kk
goto ef
eg:aj=cv
goto eh
ei:ak=b+342
goto ej
ek:K=aj
fI=aG+1
eJ:if K<ai{goto eK
}
if 0<=ai{U=K
goto j
}
fJ=int32(*_u16(a,uint32(ak+K<<1)))
if fJ==0{U=K
goto j
}
fK=fJ
eL:aJ=K+1
if fK&64512!=55296{bn=aJ
goto ae
}
if aJ==ai{bn=aJ
goto ae
}
kn=int32(*_u16(a,uint32(ak+aJ<<1)))
if kn&64512==56320{goto eM
}
fL=aJ
eN:bn=fL
ae:fM=1
fN=fI-fM
if fM<fN{K=bn
fI=fN
goto eJ
}
U=bn
goto j
eK:km=int32(*_u16(a,uint32(ak+K<<1)))
fK=km
goto eL
eM:fL=K+2
goto eN
em:al=bo
goto ab
en:fP=aK-2
goto eo
ep:bp=kr
goto eq
er:fR=g
goto es
et:cz=fR
goto eu
ev:fT=bp-cz
if cx<fT{goto eO
}
fU=fT
eP:fV=0
if fV<=cx{goto eQ
}
cA=fV
eR:if cy&2!=0{goto eS
}
fW= *_i32(a,uint32(ad)+16)
if fW!=0{cB=cA
cC=fW
goto ac
}
goto ew
eO:fU=cx
goto eP
eQ:cA=fU
goto eR
eS:cB=cA
cC=b+342
goto ac
ex:an=b+336
kx= *_i32(a,uint32(an)+8)
fX=int32(*_u16(a,uint32(an)+4))
fY=base.I32_extend16_s(fX)
if fY<0{goto eT
}
cD=fY>>5
eU:if g<cD{goto eV
}
cE=cD
eW:fZ=0
if fZ<=g{goto eX
}
cF=fZ
eY:ky= *_i32(a,uint32(an)+16)
if fX&2!=0{goto eZ
}
cG=ky
e0:if cF<=0{ap=cF
goto af
}
cH=1
aL=cE
e1:f0=1
bq=aL-f0
kz=int32(*_u16(a,uint32(cG+bq<<(uint(f0)%32))))
if kz&64512!=56320{goto e2
}
if uint32(aL)<2{ao=bq
goto ag
}
kA=int32(*_u16(a,uint32(cG+aL<<1-4)))
if kA&64512==55296{goto e3
}
f1=bq
e4:ao=f1
ag:if cH<2{ap=ao
goto af
}
if 0<ao{cH=cH-1
aL=ao
goto e1
}
ap=ao
af:kB= *_i32(a,uint32(an)+8)
cI=int32(*_i16(a,uint32(an)+4))
if cI<0{goto e5
}
cJ=cI>>5
e6:if uint32(cJ)<=uint32(ap){V=65535
goto k
}
kC= *_i32(a,uint32(an)+16)
if cI&2!=0{goto e7
}
cK=kC
e8:f2=cK+ap<<1
A=int32(*_u16(a,uint32(f2)))
if A&63488!=55296{V=A
goto k
}
if A&1024==0{goto e9
}
if ap<=0{V=A
goto k
}
f5=int32(*_u16(a,uint32(f2-2)))
if f5&64512!=55296{V=A
goto k
}
V=A+f5<<10-56613888
k:br=V
fa:if 58<=uint32(br-65382){goto fb
}
fc:cL=b+336
kD= *_i32(a,uint32(cL)+8)
cM=int32(*_i16(a,uint32(cL)+4))
if cM<0{goto fd
}
cN=cM>>5
fe:if uint32(cN)<=uint32(g){W=65535
goto l
}
kE= *_i32(a,uint32(cL)+16)
if cM&2!=0{goto ff
}
cO=kE
fg:f6=cO+g<<1
B=int32(*_u16(a,uint32(f6)))
if B&63488!=55296{W=B
goto l
}
if B&1024==0{goto fh
}
if g<=0{W=B
goto l
}
f9=int32(*_u16(a,uint32(f6-2)))
if f9&64512!=55296{W=B
goto l
}
W=B+f9<<10-56613888
l:bs=W
fi:kF=Fn35521(m,b+264)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
if uint32(bs-65382)<58{aq=aF
goto w
}
if base.B2i32(bs!=12539)&base.B2i32(uint32(bs-12449)<94)!=0{aq=aF
goto w
}
fj:bt= *_i32(a,uint32(c)+4)
if-1<=bt{goto fk
}
fl:kK=Fn35902(m,c,bt+1,l6)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
if kK==0{goto fm
}
kM= *_i32(a,uint32(c)+4)
ga=kM
fn:kN= *_i32(a,uint32(c)+16)
*_i32(a,uint32(kN+ga<<2))=z
kO= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=kO+1
fm:aq=aF+1
goto w
fo:kH=Fn35521(m,b+264)
a=m.M
kI=m.ExcPending
if kI!=0{goto a
}
goto fj
eT:cD=kx
goto eU
eV:cE=g
goto eW
eX:cF=cE
goto eY
eZ:cG=b+342
goto e0
e2:ao=bq
goto ag
e3:f1=aL-2
goto e4
e5:cJ=kB
goto e6
e7:cK=b+342
goto e8
e9:f3=ap+1
if f3==cJ{V=A
goto k
}
f4=int32(*_u16(a,uint32(cK+f3<<1)))
if f4&64512!=56320{V=A
goto k
}
br=A<<10+f4-56613888
goto fa
fb:if base.B2i32(br!=12539)&base.B2i32(uint32(br-12449)<94)==0{goto fo
}
goto fc
fd:cN=kD
goto fe
ff:cO=b+342
goto fg
fh:f7=g+1
if f7==cN{W=B
goto l
}
f8=int32(*_u16(a,uint32(cO+f7<<1)))
if f8&64512!=56320{W=B
goto l
}
bs=B<<10+f8-56613888
goto fi
fk:kJ= *_i32(a,uint32(c)+8)
if bt<kJ{ga=bt
goto fn
}
goto fl
eA:kT= *_i32(a,uint32(c)+8)
if bw<kT{gc=bw
goto eD
}
goto eB
bd:if cP<=0{goto fp
}
k1= *_i32(a,uint32(l4)+16)
k2= *_i32(a,uint32(k1+cP<<2-4))
ge=k2
fq:if l2<=ge{by=j
goto bj
}
goto be
fp:ge=0
goto fq
bf:k3= *_i32(a,uint32(c)+8)
if bx<k3{gf=bx
goto bi
}
goto bg
bk:gg=0
gh= -1
bz=by
aM=cQ
cR=by<<2-4
fr:k9= *_i32(a,uint32(c)+4)
if bz<=k9{goto fs
}
aN=0
ft:cS= *_i32(a,uint32(b)+332)
if cS!=0{goto fu
}
X=l2+aN
x:if X<=gh{aO=aM
goto y
}
if l2==X{goto fv
}
fw:bA= *_i32(a,uint32(l4)+4)
if-1<=bA{goto fx
}
fy:lk=Fn35902(m,l4,bA+1,l6)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
if lk==0{goto fz
}
lm= *_i32(a,uint32(l4)+4)
gi=lm
fA:ln= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(ln+gi<<2))=X
lo= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=lo+1
fz:aO=aM+1
y:gj=1
if uint32(gj)<uint32(bz){gh=X
bz=bz-gj
aM=aO
cR=cR-4
goto fr
}
ar=aO
goto bl
fs:la= *_i32(a,uint32(c)+16)
lb= *_i32(a,uint32(la+cR))
aN=lb
goto ft
fu:cT=0
if aN<cT{X=cT
goto x
}
lc= *_i32(a,uint32(cS)+4)
if lc<=aN{X=cT
goto x
}
ld= *_i32(a,uint32(cS)+16)
le= *_i32(a,uint32(ld+aN<<2))
X=le
goto x
fv:if base.B2i32(l5!=gg)&base.B2i32(gg<l2)==0{aO=aM
goto y
}
lf=Fn35796(m,l1,base.I64_extend_i32_u(l2-1))
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
lh=Fn35425(m,l0+460,lf)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
if lh==0{aO=aM
goto y
}
goto fw
fx:lj= *_i32(a,uint32(l4)+8)
if bA<lj{gi=bA
goto fA
}
goto fy
bm:gk=0
goto bn
bo:lt=Fn35425(m,l0+308,lp)
a=m.M
lu=m.ExcPending
if lu!=0{goto a
}
if lt!=0{aQ=ar
goto p
}
gl= *_i32(a,uint32(l4)+4)
if 0<gl{goto fB
}
fC:aQ=ar-1
goto p
fB: *_i32(a,uint32(l4)+4)=gl-1
goto fC
bp: *_i32(a,uint32(l4)+4)=aP-1
goto bq
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
