//go:build !arm64 && !amd64

package p62
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p61"
"math"
"unsafe"
)
func Fn1286(m*base.Module,l0 int32){return
}
func Fn2577(m*base.Module,l0 int32)int32{a:=m.M
var G,gg,gh,gi,e,d,gj,gk,gl,a6,gm,gn,gp,gq,gr,gs int32
var a7,gt,gu,gv,gw,gx,b,gy,gz,au,gA,gB,L,a8,ch,gC int32
var gD,ci,gE,gF,cj,gG,gH,gI,gJ,gK,av,ck,gL,cl,cm,gM int32
var cn,co,gN,gO,a9,gP,gQ,cp,gR,gS,cq,gT,gU,gV,gW,gX int32
var gY,gZ,g0,g1,g2,cr,g3,g4,cs,g5,g6,ba,ct,cu,g7,g8 int32
var g9,w,aw,ha,hb,hc,hd,he,hf,hg,hh,hi,hj,hk,hl,aj int32
var cv,cw,cx,hm,hn,cy,cz,cA,cB,ho,hp,hq,hr,bb,hs,ht int32
var cC,hu,hv,cD,hw,hx,bc,hy,cE,cF,cG,hz,hA,hB,hC,hD int32
var hE,hF,hG,hH,hI,hJ,hK,hL,hM,bd,cH,cI,hN,cJ,cK,cL int32
var hO,hP,be,bf,bg,cM,hQ,hR,cN,hS,hT,hU,hV,hW,ax,ay int32
var hX,hY,cO,cP,bh,cQ,cR,hZ,h0,cS,h1,cT,h2,h3,az,cU int32
var bi,cV,ak,h4,bj,h5,cW,cX,h6,h7,h8,h9,ia,ib,ic,c int32
var id,ie,cY,ig,bk,ih,H,S,ii,bl,cZ,c0,ij,ik,il,im int32
var in,io,c1,ip,iq,c2,c3,ir,is,bm,it,iu,c4,c5,c6,aA int32
var iv,iw,c7,bn,c8,ix,iy,aB,iz,aC,c9,da,iA,db,iB,dc int32
var iC,dd,de,df,iD,iE,dg,dh,di,v,bo,iF,n,T,iG,bp int32
var dj,dk,iH,iI,iJ,iK,iL,iM,dl,iN,iO,dm,dn,iP,iQ,bq int32
var iR,iS,do,aD,dp,dq,aE,iT,iU,al,I,am,iV,iW,dr,ds int32
var iX,aF,iY,dt,iZ,du,dv,i0,aG,i1,dw,i2,dx,dy,i3,aH int32
var i4,dz,i5,dA,i6,aI,i7,dB,i8,i9,an,dC,ja,jb,dD,dE int32
var dF,o,br,jc,x,J,jd,bs,dG,dH,je,jf,jg,jh,ji,jj int32
var dI,jk,jl,dJ,dK,jm,jn,bt,jo,jp,jq,dL,dM,dN,aJ,dO int32
var jr,js,bu,aK,bv,jt,ju,jv,aL,jw,dP,jx,dQ,jy,jz,aM int32
var jA,dR,jB,dS,jC,dT,jD,jE,dU,dV,dW,jF,jG,q,jH,U int32
var y,jI,dX,bw,dY,ao,jJ,jK,dZ,aN,aO,d0,bx,d1,jL,jM int32
var jN,jO,jP,d2,jQ,jR,d3,d4,jS,jT,by,jU,jV,jW,d5,d6 int32
var d7,d8,aP,jX,jY,d9,bz,bA,jZ,j0,aQ,j1,ea,j2,eb,j3 int32
var ec,j4,j5,ed,ee,ef,j6,j7,p,j8,f,ap,bB,aq,V,W int32
var X,K,j9,ka,kb,kc,kd,ke,kf,kg,kh,ki,F,kj,kk,kl int32
var km,kn,ko,kp,kq,kr,ks,kt,ku,kv,bC,bD,l,eg,aR,aS int32
var aT,kw,kx,eh,ky,kz,ei,ej,ek,kA,kB,bE,kC,kD,el,em int32
var en,aU,kE,kF,eo,bF,kG,kH,kI,N,aV,Y,ep,bG,eq,er int32
var es,bH,et,eu,ev,ew,ex,ey,bI,ez,eA,aW,eB,eC,kJ,z int32
var Z,eD,bJ,eE,eF,eG,bK,eH,eI,eJ,eK,eL,eM,bL,eN,eO int32
var aX,eP,eQ,kK,A,ar,aa,eR,bM,eS,eT,eU,bN,eV,eW,eX int32
var eY,eZ,e0,bO,e1,e2,aY,e3,e4,kL,B,ab,e5,e6,bP,e7 int32
var e8,e9,bQ,fa,fb,fc,fd,fe,bR,ff,bS,fg,fh,aZ,bT,fi int32
var fj,fk,bU,kM,bV,kN,kO,kP,kQ,kR,kS,kT,kU,kV,kW,kX int32
var as,a0,ac,fl,bW,fm,fn,fo,bX,fp,fq,fr,fs,bY,ft,bZ int32
var fu,fv,a1,fw,b0,kY,kZ,C,ad,fx,b1,fy,fz,fA,b2,fB int32
var fC,fD,fE,b3,fF,b4,fG,fH,a2,fI,b5,k0,k1,D,a3,ae int32
var fJ,b6,fK,fL,fM,b7,fN,fO,fP,fQ,b8,fR,b9,fS,fT,a4 int32
var fU,ca,k2,k3,E,af,fV,fW,cb,fX,fY,fZ,cc,f0,f1,f2 int32
var f3,cd,f4,f5,ce,f6,f7,a5,f8,cf,k4,k5,at,cg,k6,r int32
var s,t,u,f9,k7,ga,k8,k9,gb,gc,gd,g,h,i,j,k int32
var ag,ah,O,ai,P,la,lb,lc,ge,Q,R int32
var gf int64
_=g8
G=0
gg=m.G0
gh=m.G4
if gg-gh<65536{goto Q
}
gi=m.G0
e=gi-32
m.G0=e
d=Fn11475(m,1,16)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
if d==0{Q=G
R=e
goto j
}
gk=Fn2651(m,d,l0)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
if gk==0{goto m
}
a6=d+4
gm=Fn2653(m,a6,l0)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
if gm==0{goto m
}
gp=Fn2651(m,d+8,l0)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
if gp==0{goto m
}
gr=Fn2651(m,d+10,l0)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
if gr==0{goto m
}
a7=d+12
gt=Fn2653(m,a7,l0)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if gt!=0{goto R
}
m:Fn11415(m,d)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
Q=G
R=e
j:m.G0=R+32
return Q
Q:base.Wasm_trap_unreachable()
for{}
a:return 0
R:gw=int32(*_u16(a,uint32(d)))
if gw!=19778{goto S
}
b=Fn11475(m,1,64)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
if b==0{goto T
}
au=b+4
gA=Fn2653(m,au,l0)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if gA==0{goto b
}
L= *_i32(a,uint32(au))
a8=base.I32_rotl(L-12,int32(30))
if 28<uint32(a8){goto b
}
ch=int32(1)<<(uint(a8)%32)
if ch&285215872==0{goto U
}
co=b+8
gN=Fn2653(m,co,l0)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
if gN==0{goto b
}
a9=b+12
gP=Fn2653(m,a9,l0)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
if gP==0{goto b
}
cp=b+18
gR=Fn2651(m,cp,l0)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
if gR==0{goto b
}
cq=b+20
gT=Fn2651(m,cq,l0)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
if gT==0{goto b
}
gV=Fn2653(m,b+24,l0)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
if gV==0{goto b
}
gX=Fn2653(m,b+28,l0)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
if gX==0{goto b
}
gZ=Fn2653(m,b+32,l0)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
if gZ==0{goto b
}
g1=Fn2653(m,b+36,l0)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
if g1==0{goto b
}
cr=b+40
g3=Fn2653(m,cr,l0)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
if g3==0{goto b
}
cs=b+44
g5=Fn2653(m,cs,l0)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
if g5==0{goto b
}
ba= *_i32(a,uint32(a9))
ct= -2147483648
if ba|ct==ct{goto b
}
if ba<0{goto V
}
cu=G
W:g7=2
*_u16(a,uint32(b))=uint16(g7)
*_u8(a,uint32(b)+16)=uint8(cu)
if L<41{goto E
}
if uint32(L)<52{goto b
}
g8=base.B2i32(55<uint32(L))
g9=m.G0
w=g9-16
m.G0=w
aw=1
ha=Fn2653(m,w+12,l0)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if ha==0{aj=aw
goto n
}
hc=Fn2653(m,w+8,l0)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if hc==0{aj=aw
goto n
}
he=Fn2653(m,w+4,l0)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
if he==0{aj=aw
goto n
}
hg= *_i32(a,uint32(w)+12)
*_i32(a,uint32(b)+48)=hg
hh= *_i32(a,uint32(w)+8)
*_i32(a,uint32(b)+52)=hh
hi= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+56)=hi
if 55<uint32(L){goto X
}
Y:aj=0
n:m.G0=w+16
if aj!=0{goto b
}
if 55<uint32(L){goto Z
}
cv= -12
aa:cw=L-40+cv
if cw<=0{goto E
}
cx=cw
ab:hm=Fn2649(m,e,l0)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
if hm==0{goto b
}
cy=cx-1
if cy!=0{cx=cy
goto ab
}
E:cz= *_i32(a,uint32(co))
if cz<=0{goto b
}
cA=int32(*_i16(a,uint32(cp)))
if cA<=0{goto b
}
cB=int32(*_i16(a,uint32(cq)))
if cB<=0{goto b
}
ho= *_i32(a,uint32(cr))
if ho<0{goto b
}
hp= *_i32(a,uint32(cs))
if 0<=hp{be=cA
bf=cB
bg=cz
goto t
}
b:Fn11415(m,d)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
Fn11415(m,b)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
Q=G
R=e
goto j
S:Fn11415(m,d)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
Q=G
R=e
goto j
T:Fn11415(m,d)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
Q=G
R=e
goto j
F:Q=0
R=ge
goto j
G:if c==0{goto ac
}
cY=1
ig=int32(*_u16(a,uint32(b)+20))
switch ig-cY{case 0:goto ad
case 1:goto ae
default:ag=b
ah=cY
O=c
ai=d
P=e
case 3:goto af
case 7:goto ag
case 15,23,31:goto ah
}
l:Fn11415(m,ai)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
Fn11415(m,ag)
a=m.M
lb=m.ExcPending
if lb!=0{goto a
}
if ah==0{Q=O
R=P
goto j
}
Fn2713(m,O)
a=m.M
lc=m.ExcPending
if lc!=0{goto a
}
ge=P
goto F
ai:ib=Fn2711(m,cX,cW)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
c=ib
goto G
t:cM= *_i32(a,uint32(a7))
hQ= *_i32(a,uint32(au))
if cM<hQ+14{goto b
}
hR= *_i32(a,uint32(a6))
if hR|cM<0{goto b
}
if be!=1{goto b
}
cN=bf&65535-1
if 31<uint32(cN){goto b
}
if int32(1)<<(uint(cN)%32)&-2139062133==0{goto b
}
hS=int32(*_u8(a,uint32(b)+16))
if hS!=0{goto aj
}
ak:hU= *_i32(a,uint32(b)+12)
hV=Fn2686(m,bg,hU)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
if hV!=0{goto b
}
ax= *_i32(a,uint32(b)+32)
if ax<0{goto b
}
ay= *_i32(a,uint32(b)+36)
if ay<0{goto b
}
if ax==0{goto H
}
if ay==0{goto H
}
hX=base.I32_div_u_s(ax,ay)
if 1000<uint32(hX){goto b
}
hY=base.I32_div_u_s(ay,ax)
if 1000<uint32(hY){goto b
}
H:cO= *_i32(a,uint32(b)+24)
if 6<uint32(cO){goto o
}
if int32(1)<<(uint(cO)%32)&73==0{goto o
}
cP= *_i32(a,uint32(b)+12)
bh=1
cQ= *_i32(a,uint32(b)+8)
cR=int32(*_i16(a,uint32(b)+20))
hZ=Fn2686(m,cQ,cR)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
if hZ!=0{az=bh
goto u
}
cS=cR*cQ
if 2147483616<cS{az=bh
goto u
}
h1=base.I32_div_s(cS+31,int32(32))
cT=h1<<2
h2=Fn2686(m,cT,cP)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
if h2!=0{az=bh
goto u
}
*_i32(a,uint32(e))=cT*cP
az=0
u:if az!=0{goto b
}
cU= *_i32(a,uint32(b)+28)
bi= *_i32(a,uint32(e))
if cU!=bi{goto al
}
cV=0
am:if cV!=0{goto b
}
ak= *_i32(a,uint32(a6))
if ak==0{goto o
}
if bi<0{goto b
}
h4= *_i32(a,uint32(a7))
bj=h4+bi
if ak<bj{goto an
}
ao:if ak<=bj{goto o
}
if 1048577<=ak-bj{goto b
}
o:cW= *_i32(a,uint32(b)+12)
cX= *_i32(a,uint32(b)+8)
h6=int32(*_i16(a,uint32(b)+20))
if h6<16{goto ai
}
h7=Fn2712(m,cX,cW)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
c=h7
goto G
ap:hq=Fn2653(m,b+8,l0)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
if hq==0{goto b
}
bb=b+12
hs=Fn2653(m,bb,l0)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
if hs==0{goto b
}
cC=b+18
hu=Fn2651(m,cC,l0)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
if hu==0{goto b
}
cD=b+20
hw=Fn2651(m,cD,l0)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if hw==0{goto b
}
bc=b+24
hy= *_i32(a,uint32(b)+4)
if hy==16{goto aq
}
hz=Fn2653(m,bc,l0)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
if hz==0{goto b
}
hB=Fn2653(m,b+28,l0)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
if hB==0{goto b
}
hD=Fn2653(m,b+32,l0)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
if hD==0{goto b
}
hF=Fn2653(m,b+36,l0)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
if hF==0{goto b
}
hH=Fn2653(m,b+40,l0)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
if hH==0{goto b
}
hJ=Fn2653(m,b+44,l0)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
if hJ==0{goto b
}
hL=Fn2655(m,e,24,l0)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
if hL==0{goto b
}
ar:bd= *_i32(a,uint32(bb))
cH= -2147483648
if bd|cH==cH{goto b
}
if bd<0{goto as
}
cI=G
at:hN=2
*_u16(a,uint32(b))=uint16(hN)
*_u8(a,uint32(b)+16)=uint8(cI)
cJ= *_i32(a,uint32(b)+8)
if cJ<=0{goto b
}
cK=int32(*_i16(a,uint32(cC)))
if cK<=0{goto b
}
cL=int32(*_i16(a,uint32(cD)))
if cL<=0{goto b
}
hO= *_i32(a,uint32(b)+40)
if hO<0{goto b
}
hP= *_i32(a,uint32(b)+44)
if hP<0{goto b
}
be=cK
bf=cL
bg=cJ
goto t
U:if ch&8194!=0{goto ap
}
if a8!=0{goto b
}
gC=Fn2651(m,b+8,l0)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
if gC==0{goto b
}
ci=b+12
gE=Fn2651(m,ci,l0)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
if gE==0{goto b
}
cj=b+18
gG=Fn2651(m,cj,l0)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
if gG==0{goto b
}
gI=Fn2651(m,b+20,l0)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
if gI==0{goto b
}
gK=0
*_u8(a,uint32(b)+16)=uint8(gK)
av=int32(*_u16(a,uint32(b)+20))
if 24<uint32(av){goto b
}
ck=int32(1)<<(uint(av)%32)
if ck&16843026==0{goto b
}
gL=1
*_u16(a,uint32(b))=uint16(gL)
if uint32(av)<9{goto au
}
cl=0
av: *_i32(a,uint32(b)+40)=cl
cm= *_i32(a,uint32(b)+8)
if cm<=0{goto b
}
gM= *_i32(a,uint32(ci))
if gM<=0{goto b
}
cn=int32(*_i16(a,uint32(cj)))
if cn<=0{goto b
}
be=cn
bf=av
bg=cm
goto t
au:cl=ck
goto av
V: *_i32(a,uint32(a9))=0-ba
cu=1
goto W
X:hj=Fn2653(m,w,l0)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
if hj==0{aj=aw
goto n
}
hl= *_i32(a,uint32(w))
*_i32(a,uint32(b)+60)=hl
goto Y
Z:cv= -16
goto aa
aq:gf=0
*_i64(a,uint32(bc)+8)=gf
*_i64(a,uint32(bc))=gf
cE=0
*_i32(a,uint32(b)+44)=cE
cF=int32(*_i16(a,uint32(b)+20))
if cF<9{goto aw
}
cG=cE
ax: *_i32(a,uint32(b)+40)=cG
goto ar
aw:cG=int32(1)<<(uint(cF)%32)
goto ax
as: *_i32(a,uint32(bb))=0-bd
cI=1
goto at
aj:hT= *_i32(a,uint32(b)+24)
if uint32(hT-1)<2{goto b
}
goto ak
al:cV=cU
goto am
an:h5= *_i32(a,uint32(au))
if ak!=h5+14{goto b
}
goto ao
ac:Fn11415(m,d)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
Fn11415(m,b)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
ge=e
goto F
ah:j8=m.G0
f=j8-48
m.G0=f
ap=0
*_i32(a,uint32(f)+28)=ap
*_i32(a,uint32(f)+24)=ap
*_i32(a,uint32(f)+20)=ap
*_u16(a,uint32(f)+18)=uint16(ap)
*_i32(a,uint32(f)+12)=ap
bB= *_i32(a,uint32(b)+24)
aq=int32(*_u16(a,uint32(b)+20))
switch aq-16{case 0:goto ay
default:case 16:goto az
}
X=1
switch bB{case 0:l=X
goto i
case 1:bC=X
goto v
case 2:bD=X
goto w
case 3:K=X
goto x
default:g=X
h=b
i=c
j=d
k=e
case 6:F=X
goto y
}
c:m.G0=f+48
ag=h
ah=g
O=i
ai=j
P=k
goto l
ag:jH=m.G0
U=jH-16
m.G0=U
*_i32(a,uint32(U)+12)=0
y=1
jI= *_i32(a,uint32(b)+24)
if uint32(y)<uint32(jI){p=y
goto d
}
dX=int32(*_u16(a,uint32(b)))
bw= *_i32(a,uint32(b)+40)
if bw==0{goto aA
}
if 1024<uint32(bw){p=y
goto d
}
ao=bw
aB:jJ= *_i32(a,uint32(d)+12)
jK= *_i32(a,uint32(b)+4)
if dX==2{goto aC
}
dZ=3
aD:aN=base.I32_div_s(jJ-jK-14,dZ)
if aN<=0{p=y
goto d
}
if uint32(ao)<uint32(aN){goto aE
}
aO=aN
aF:if base.B2i32(uint32(aO)<257)&base.B2i32(uint32(ao)<=uint32(aN))==0{goto aG
}
d1=ao
aH:jL=Fn2578(m,c,l0,d1,base.B2i32(dX==2))
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
if jL!=0{p=y
goto d
}
jN= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+12)=jN
jO=Fn2657(m,l0)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
d2= *_i32(a,uint32(d)+12)
if jO!=d2{goto aI
}
aJ:d3= *_i32(a,uint32(b)+8)
d4=int32(*_i16(a,uint32(b)+20))
jS=Fn2686(m,d3,d4)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
if jS!=0{p=y
goto d
}
by=d4*d3
if 2147483616<by{p=y
goto d
}
jU=base.I32_div_s(by+7,int32(-8))
jV=base.I32_div_s(by+31,int32(32))
jW= *_i32(a,uint32(b)+24)
switch jW{case 0:goto aK
case 1:goto aL
default:p=y
}
d:m.G0=U+16
ag=b
ah=p
O=c
ai=d
P=e
goto l
af:br=0
jc=m.G0
x=jc-16
m.G0=x
*_i32(a,uint32(x)+12)=br
*_i32(a,uint32(x)+8)=br
J=1
jd= *_i32(a,uint32(b)+24)
switch jd{case 0,2:goto aM
default:q=J
}
f:m.G0=x+16
ag=b
ah=q
O=c
ai=d
P=e
goto l
ae:bo=0
iF=m.G0
n=iF-16
m.G0=n
*_i32(a,uint32(n)+12)=bo
*_i32(a,uint32(n)+8)=bo
T=1
iG= *_i32(a,uint32(b)+24)
if iG!=0{o=T
goto e
}
bp= *_i32(a,uint32(b)+40)
if bp==0{goto aN
}
if 4<uint32(bp){o=T
goto e
}
dk=bp
aO:iH=int32(*_u16(a,uint32(b)))
iI=Fn2578(m,c,l0,dk,base.B2i32(iH==2))
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
if iI!=0{o=T
goto e
}
iK= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+12)=iK
iL=Fn2657(m,l0)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
dl= *_i32(a,uint32(d)+12)
if iL!=dl{goto aP
}
aQ:dm= *_i32(a,uint32(b)+8)
dn=int32(*_i16(a,uint32(b)+20))
iP=Fn2686(m,dm,dn)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
if iP!=0{o=T
goto e
}
bq=dm*dn
if 2147483616<bq{o=T
goto e
}
iR=base.I32_div_s(bq+7,int32(-8))
iS=base.I32_div_s(bq+31,int32(32))
do= *_i32(a,uint32(b)+12)
if do<=0{goto aR
}
aD=c+3088
dp=iS<<2+iR
dq=do
aE=bo
aS:iT= *_i32(a,uint32(b)+8)
if 0<iT{goto aT
}
aU:if dp<=0{goto I
}
dC=dp+1
aV:ja=Fn2649(m,n+12,l0)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
if ja!=0{goto aW
}
o=1
e:m.G0=n+16
ag=b
ah=o
O=c
ai=d
P=e
goto l
ad:bk=0
ih=m.G0
H=ih-16
m.G0=H
*_i32(a,uint32(H)+12)=bk
*_i32(a,uint32(H)+8)=bk
S=1
ii= *_i32(a,uint32(b)+24)
if ii!=0{v=S
goto h
}
bl= *_i32(a,uint32(b)+40)
if bl==0{goto aX
}
if 2<uint32(bl){v=S
goto h
}
c0=bl
aY:ij=int32(*_u16(a,uint32(b)))
ik=Fn2578(m,c,l0,c0,base.B2i32(ij==2))
a=m.M
il=m.ExcPending
if il!=0{goto a
}
if ik!=0{v=S
goto h
}
im= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+12)=im
in=Fn2657(m,l0)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
c1= *_i32(a,uint32(d)+12)
if in!=c1{goto aZ
}
a0:c2= *_i32(a,uint32(b)+8)
c3=int32(*_i16(a,uint32(b)+20))
ir=Fn2686(m,c2,c3)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
if ir!=0{v=S
goto h
}
bm=c2*c3
if 2147483616<bm{v=S
goto h
}
it=base.I32_div_s(bm+7,int32(-8))
iu=base.I32_div_s(bm+31,int32(32))
c4= *_i32(a,uint32(b)+12)
if c4<=0{goto a1
}
c5=iu<<2+it
c6=c4
aA=bk
a2:iv= *_i32(a,uint32(b)+8)
if 0<iv{goto a3
}
a4:if c5<=0{goto J
}
df=c5+1
a5:iD=Fn2649(m,H+12,l0)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
if iD!=0{goto a6
}
v=1
h:m.G0=H+16
ag=b
ah=v
O=c
ai=d
P=e
goto l
aX:cZ=2
*_i32(a,uint32(b)+40)=cZ
c0=cZ
goto aY
aZ:ip=Fn2656(m,l0,c1)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
if ip==0{v=S
goto h
}
goto a0
a1:v=0
goto h
a7:v=0
goto h
a3:iw=int32(*_u8(a,uint32(b)+16))
if iw!=0{goto a8
}
c7=c6+(aA^ -1)
a9:bn=0
ba:c8=1
ix=Fn2649(m,H+8,l0)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
if ix==0{v=c8
goto h
}
aB=0
bb:iz= *_i32(a,uint32(H)+8)
aC=int32(uint32(iz<<(uint(aB)%32)&128)>>7)
*_i32(a,uint32(H)+12)=aC
c9=aB+bn
da= *_i32(a,uint32(b)+8)
if da<=c9{dd=da
goto bc
}
iA= *_i32(a,uint32(c)+12)
if iA<=aC{v=c8
goto h
}
db=c+3088+aC<<2
iB= *_i32(a,uint32(db))
if iB!=0{goto bd
}
be:Fn2721(m,c,c9,c7,aC)
a=m.M
dc=aB+1
if dc!=8{aB=dc
goto bb
}
iC= *_i32(a,uint32(b)+8)
dd=iC
bc:de=bn+8
if de<dd{bn=de
goto ba
}
goto a4
a8:c7=aA
goto a9
bd: *_i32(a,uint32(db))=0
goto be
J:dh=aA+1
di= *_i32(a,uint32(b)+12)
if dh<di{c6=di
aA=dh
goto a2
}
goto a7
a6:dg=df-1
if 2<=dg{df=dg
goto a5
}
goto J
aN:dj=4
*_i32(a,uint32(b)+40)=dj
dk=dj
goto aO
aP:iN=Fn2656(m,l0,dl)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
if iN==0{o=T
goto e
}
goto aQ
aR:o=0
goto e
bf:o=0
goto e
aT:iU=int32(*_u8(a,uint32(b)+16))
if iU!=0{goto bg
}
al=dq+(aE^ -1)
bh:I=3
bi:am=1
iV=Fn2649(m,n+8,l0)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
if iV==0{o=am
goto e
}
dr=I-3
ds= *_i32(a,uint32(b)+8)
if ds<=dr{an=ds
goto p
}
iX= *_i32(a,uint32(n)+8)
aF=int32(uint32(iX)>>6)&3
*_i32(a,uint32(n)+12)=aF
iY= *_i32(a,uint32(c)+12)
if iY<=aF{o=am
goto e
}
dt=aD+aF<<2
iZ= *_i32(a,uint32(dt))
if iZ!=0{goto bj
}
bk:Fn2721(m,c,dr,al,aF)
a=m.M
du=I-2
dv= *_i32(a,uint32(b)+8)
if dv<=du{an=dv
goto p
}
i0= *_i32(a,uint32(n)+8)
aG=int32(uint32(i0)>>4)&3
*_i32(a,uint32(n)+12)=aG
i1= *_i32(a,uint32(c)+12)
if i1<=aG{o=am
goto e
}
dw=aD+aG<<2
i2= *_i32(a,uint32(dw))
if i2!=0{goto bl
}
bm:Fn2721(m,c,du,al,aG)
a=m.M
dx=I-1
dy= *_i32(a,uint32(b)+8)
if dy<=dx{an=dy
goto p
}
i3= *_i32(a,uint32(n)+8)
aH=int32(uint32(i3)>>2)&3
*_i32(a,uint32(n)+12)=aH
i4= *_i32(a,uint32(c)+12)
if i4<=aH{o=am
goto e
}
dz=aD+aH<<2
i5= *_i32(a,uint32(dz))
if i5!=0{goto bn
}
bo:Fn2721(m,c,dx,al,aH)
a=m.M
dA= *_i32(a,uint32(b)+8)
if dA<=I{an=dA
goto p
}
i6= *_i32(a,uint32(n)+8)
aI=i6&3
*_i32(a,uint32(n)+12)=aI
i7= *_i32(a,uint32(c)+12)
if i7<=aI{o=am
goto e
}
dB=aD+aI<<2
i8= *_i32(a,uint32(dB))
if i8!=0{goto bp
}
bq:Fn2721(m,c,I,al,aI)
a=m.M
i9= *_i32(a,uint32(b)+8)
an=i9
p:if I+1<an{I=I+4
goto bi
}
goto aU
bg:al=aE
goto bh
bj: *_i32(a,uint32(dt))=0
goto bk
bl: *_i32(a,uint32(dw))=0
goto bm
bn: *_i32(a,uint32(dz))=0
goto bo
bp: *_i32(a,uint32(dB))=0
goto bq
I:dE=aE+1
dF= *_i32(a,uint32(b)+12)
if dE<dF{dq=dF
aE=dE
goto aS
}
goto bf
aW:dD=dC-1
if 2<=dD{dC=dD
goto aV
}
goto I
aM:bs= *_i32(a,uint32(b)+40)
if bs==0{goto br
}
if 16<uint32(bs){q=J
goto f
}
dH=bs
bs:je=int32(*_u16(a,uint32(b)))
jf=Fn2578(m,c,l0,dH,base.B2i32(je==2))
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
if jf!=0{q=J
goto f
}
jh= *_i32(a,uint32(b)+40)
*_i32(a,uint32(c)+12)=jh
ji=Fn2657(m,l0)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
dI= *_i32(a,uint32(d)+12)
if ji!=dI{goto bt
}
bu:dJ= *_i32(a,uint32(b)+8)
dK=int32(*_i16(a,uint32(b)+20))
jm=Fn2686(m,dJ,dK)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
if jm!=0{q=J
goto f
}
bt=dJ*dK
if 2147483616<bt{q=J
goto f
}
jo=base.I32_div_s(bt+7,int32(-8))
jp=base.I32_div_s(bt+31,int32(32))
jq= *_i32(a,uint32(b)+24)
switch jq{case 0:goto bv
default:q=J
goto f
case 2:goto bw
}
br:dG=16
*_i32(a,uint32(b)+40)=dG
dH=dG
goto bs
bt:jk=Fn2656(m,l0,dI)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
if jk==0{q=J
goto f
}
goto bu
z:q=0
goto f
bw:jF=Fn2579(m,c,l0,b)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
if jF!=0{q=J
goto f
}
goto z
bv:dL= *_i32(a,uint32(b)+12)
if dL<=0{goto z
}
dM=c+3088
dN=jp<<2+jo
aJ=br
dO=dL
bx:jr= *_i32(a,uint32(b)+8)
if jr<=0{goto K
}
js=int32(*_u8(a,uint32(b)+16))
if js!=0{goto by
}
bu=dO+(aJ^ -1)
bz:aK=0
bA:bv=1
jt=Fn2649(m,x+8,l0)
a=m.M
ju=m.ExcPending
if ju!=0{goto a
}
if jt==0{q=bv
goto f
}
jv= *_i32(a,uint32(x)+8)
aL=int32(uint32(jv)>>4)&15
*_i32(a,uint32(x)+12)=aL
jw= *_i32(a,uint32(c)+12)
if jw<=aL{q=bv
goto f
}
dP=dM+aL<<2
jx= *_i32(a,uint32(dP))
if jx!=0{goto bB
}
bC:Fn2721(m,c,aK,bu,aL)
a=m.M
dQ=aK+1
jy= *_i32(a,uint32(b)+8)
if jy<=dQ{goto K
}
jz= *_i32(a,uint32(x)+8)
aM=jz&15
*_i32(a,uint32(x)+12)=aM
jA= *_i32(a,uint32(c)+12)
if jA<=aM{q=bv
goto f
}
dR=dM+aM<<2
jB= *_i32(a,uint32(dR))
if jB!=0{goto bD
}
bE:Fn2721(m,c,dQ,bu,aM)
a=m.M
dS=aK+2
jC= *_i32(a,uint32(b)+8)
if dS<jC{aK=dS
goto bA
}
K:if dN<=0{goto L
}
dT=dN+1
bF:jD=Fn2649(m,x+12,l0)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
if jD!=0{goto bG
}
q=1
goto f
by:bu=aJ
goto bz
bB: *_i32(a,uint32(dP))=0
goto bC
bD: *_i32(a,uint32(dR))=0
goto bE
L:dV=aJ+1
dW= *_i32(a,uint32(b)+12)
if dV<dW{aJ=dV
dO=dW
goto bx
}
goto z
bG:dU=dT-1
if 2<=dU{dT=dU
goto bF
}
goto L
aA:dY=256
*_i32(a,uint32(b)+40)=dY
ao=dY
goto aB
aC:dZ=4
goto aD
aE:aO=ao
goto aF
aG:d0=256
if uint32(d0)<=uint32(aO){goto bH
}
bx=aO
bI: *_i32(a,uint32(b)+40)=bx
d1=bx
goto aH
bH:bx=d0
goto bI
aI:jQ=Fn2656(m,l0,d2)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
if jQ==0{p=y
goto d
}
goto aJ
A:p=0
goto d
aL:j6=Fn2579(m,c,l0,b)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
if j6!=0{p=y
goto d
}
goto A
aK:d5= *_i32(a,uint32(b)+12)
if d5<=0{goto A
}
d6=jV<<2+jU
d7=0
d8=d5
aP=d7
bJ:jX= *_i32(a,uint32(b)+8)
if 0<jX{goto bK
}
bL:if d6<=d7{goto M
}
ec=d6+1
bM:j4=Fn2649(m,U+12,l0)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
if j4!=0{goto bN
}
p=1
goto d
bK:jY=int32(*_u8(a,uint32(b)+16))
if jY!=0{goto bO
}
d9=d8+(aP^ -1)
bP:bz=0
bQ:bA=1
jZ=Fn2649(m,U+12,l0)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
if jZ==0{p=bA
goto d
}
aQ= *_i32(a,uint32(U)+12)
if aQ<0{p=bA
goto d
}
j1= *_i32(a,uint32(c)+12)
if j1<=aQ{p=bA
goto d
}
ea=c+3088+aQ<<2
j2= *_i32(a,uint32(ea))
if j2!=0{goto bR
}
bS:Fn2721(m,c,bz,d9,aQ)
a=m.M
eb=bz+1
j3= *_i32(a,uint32(b)+8)
if eb<j3{bz=eb
goto bQ
}
goto bL
bO:d9=aP
goto bP
bR: *_i32(a,uint32(ea))=0
goto bS
M:ee=aP+1
ef= *_i32(a,uint32(b)+12)
if ee<ef{d8=ef
aP=ee
goto bJ
}
goto A
bN:ed=ec-1
if 2<=ed{ec=ed
goto bM
}
goto M
k:g=1
h=b
i=c
j=d
k=e
goto c
i:eg=int32(*_u16(a,uint32(b)+20))
switch eg-16{case 0,16:goto bT
default:}
N:kw=Fn2657(m,l0)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
eh= *_i32(a,uint32(d)+12)
if kw!=eh{goto bU
}
bV:ei=1
ej= *_i32(a,uint32(b)+8)
ek=int32(*_i16(a,uint32(b)+20))
kA=Fn2686(m,ej,ek)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
if kA!=0{g=ei
h=b
i=c
j=d
k=e
goto c
}
bE=ej*ek
if 2147483616<bE{g=ei
h=b
i=c
j=d
k=e
goto c
}
kC=base.I32_div_s(bE+7,int32(-8))
kD=base.I32_div_s(bE+31,int32(32))
el= *_i32(a,uint32(b)+12)
if el<=0{goto bW
}
em=kD<<2+kC
en=el
aU=G
bX:kE= *_i32(a,uint32(b)+8)
if 0<kE{goto bY
}
bZ:if base.B2i32(em<=0)==0{goto b0
}
O:gc=aU+1
gd= *_i32(a,uint32(b)+12)
if gc<gd{en=gd
aU=gc
goto bX
}
g=0
h=b
i=c
j=d
k=e
goto c
b1: *_i32(a,uint32(b)+56)=31
*_i64(a,uint32(b)+48)=4260607589376
l=V
goto i
w:if aq==4{l=bD
goto i
}
goto k
v:if aq==8{l=bC
goto i
}
goto k
y:switch aq-16{case 0,16:goto b2
default:g=F
h=b
i=c
j=d
k=e
goto c
}
x:if aq==24{g=K
h=b
i=c
j=d
k=e
goto c
}
j9= *_i32(a,uint32(b)+4)
if j9!=40{l=K
goto i
}
ka=Fn2653(m,f+44,l0)
a=m.M
kb=m.ExcPending
if kb!=0{goto a
}
if ka==0{g=K
h=b
i=c
j=d
k=e
goto c
}
kc=Fn2653(m,f+40,l0)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
if kc==0{g=K
h=b
i=c
j=d
k=e
goto c
}
ke=Fn2653(m,f+36,l0)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
if ke==0{g=K
h=b
i=c
j=d
k=e
goto c
}
kg= *_i32(a,uint32(f)+44)
*_i32(a,uint32(b)+48)=kg
kh= *_i32(a,uint32(f)+40)
*_i32(a,uint32(b)+52)=kh
ki= *_i32(a,uint32(f)+36)
*_i32(a,uint32(b)+56)=ki
l=K
goto i
az:W=1
switch bB{case 0:goto b3
case 1:bC=W
goto v
case 2:bD=W
goto w
case 3:K=W
goto x
default:g=W
h=b
i=c
j=d
k=e
goto c
case 6:F=W
goto y
}
ay:V=1
switch bB{case 0:goto b1
case 1:bC=V
goto v
case 2:bD=V
goto w
case 3:K=V
goto x
default:g=V
h=b
i=c
j=d
k=e
goto c
case 6:F=V
goto y
}
b3: *_i32(a,uint32(b)+56)=255
*_i64(a,uint32(b)+48)=280375481794560
l=W
goto i
b2:kj= *_i32(a,uint32(b)+4)
if kj!=40{l=F
goto i
}
kk=Fn2653(m,f+44,l0)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
if kk==0{g=F
h=b
i=c
j=d
k=e
goto c
}
km=Fn2653(m,f+40,l0)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
if km==0{g=F
h=b
i=c
j=d
k=e
goto c
}
ko=Fn2653(m,f+36,l0)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
if ko==0{g=F
h=b
i=c
j=d
k=e
goto c
}
kq= *_i32(a,uint32(f)+44)
*_i32(a,uint32(b)+48)=kq
kr= *_i32(a,uint32(f)+40)
*_i32(a,uint32(b)+52)=kr
ks= *_i32(a,uint32(f)+36)
*_i32(a,uint32(b)+56)=ks
kt=Fn2653(m,f+32,l0)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
if kt==0{g=F
h=b
i=c
j=d
k=e
goto c
}
kv= *_i32(a,uint32(f)+32)
*_i32(a,uint32(b)+60)=kv
l=F
goto i
bT:aR= *_i32(a,uint32(b)+48)
if aR==0{g=l
h=b
i=c
j=d
k=e
goto c
}
aS= *_i32(a,uint32(b)+52)
if aS==0{g=l
h=b
i=c
j=d
k=e
goto c
}
aT= *_i32(a,uint32(b)+56)
if aT==0{g=l
h=b
i=c
j=d
k=e
goto c
}
if aR&aS!=0{g=l
h=b
i=c
j=d
k=e
goto c
}
if aR&aT!=0{g=l
h=b
i=c
j=d
k=e
goto c
}
if aS&aT!=0{g=l
h=b
i=c
j=d
k=e
goto c
}
if eg!=16{goto N
}
if 65535<uint32(aR|aS|aT){g=l
h=b
i=c
j=d
k=e
goto c
}
goto N
bU:ky=Fn2656(m,l0,eh)
a=m.M
kz=m.ExcPending
if kz!=0{goto a
}
if ky==0{goto k
}
goto bV
bW:g=0
h=b
i=c
j=d
k=e
goto c
bY:kF=int32(*_u8(a,uint32(b)+16))
if kF!=0{goto b4
}
eo=en+(aU^ -1)
b5:bF=0
b6:kG=int32(*_u16(a,uint32(b)+20))
switch kG-16{case 0:goto b7
default:case 8:goto b8
}
kW=Fn2653(m,f+12,l0)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
if kW==0{goto k
}
as=0
a0= *_i32(a,uint32(f)+12)
ac= *_i32(a,uint32(b)+48)
if ac==as{C=as
goto q
}
fl=ac&a0
if ac&1!=0{goto b9
}
bW=ac
fm=0
ca:fn=1
fo=fm+fn
if bW&2==0{bW=int32(uint32(bW)>>(uint(fn)%32))
fm=fo
goto ca
}
bX=ac
fp=0
cb:fq=1
fr=fp+fq
if bX&2==0{bX=int32(uint32(bX)>>(uint(fq)%32))
fp=fr
goto cb
}
fs=fr
bY=int32(uint32(fl)>>(uint(fo)%32))
cc:ft=int32(uint32(ac)>>(uint(fs)%32))
if ft&1==0{C=as
goto q
}
bZ=ft
fu= -1
cd:fv=1
a1=fu+fv
if bZ&2!=0{bZ=int32(uint32(bZ)>>(uint(fv)%32))
fu=a1
goto cd
}
if 31<=uint32(a1){goto ce
}
fw=bY*255
b0=int32(int64(int32(-2)<<(uint(a1)%32))^int64(int32(-1)))
if 7<=uint32(a1){goto cf
}
kZ=base.I32_div_u_s(int32(uint32(b0)>>1)+fw,b0)
C=kZ
q: *_i32(a,uint32(f)+28)=C
ad= *_i32(a,uint32(b)+52)
if ad==0{D=as
goto r
}
fx=ad&a0
if ad&1!=0{goto cg
}
b1=ad
fy=0
ch:fz=1
fA=fy+fz
if b1&2==0{b1=int32(uint32(b1)>>(uint(fz)%32))
fy=fA
goto ch
}
b2=ad
fB=0
ci:fC=1
fD=fB+fC
if b2&2==0{b2=int32(uint32(b2)>>(uint(fC)%32))
fB=fD
goto ci
}
fE=fD
b3=int32(uint32(fx)>>(uint(fA)%32))
cj:fF=int32(uint32(ad)>>(uint(fE)%32))
if fF&1==0{D=as
goto r
}
b4=fF
fG= -1
ck:fH=1
a2=fG+fH
if b4&2!=0{b4=int32(uint32(b4)>>(uint(fH)%32))
fG=a2
goto ck
}
if 31<=uint32(a2){goto cl
}
fI=b3*255
b5=int32(int64(int32(-2)<<(uint(a2)%32))^int64(int32(-1)))
if 7<=uint32(a2){goto cm
}
k1=base.I32_div_u_s(int32(uint32(b5)>>1)+fI,b5)
D=k1
r: *_i32(a,uint32(f)+24)=D
a3=0
ae= *_i32(a,uint32(b)+56)
if ae==a3{E=a3
goto s
}
fJ=ae&a0
if ae&1!=0{goto cn
}
b6=ae
fK=0
co:fL=1
fM=fK+fL
if b6&2==0{b6=int32(uint32(b6)>>(uint(fL)%32))
fK=fM
goto co
}
b7=ae
fN=0
cp:fO=1
fP=fN+fO
if b7&2==0{b7=int32(uint32(b7)>>(uint(fO)%32))
fN=fP
goto cp
}
fQ=fP
b8=int32(uint32(fJ)>>(uint(fM)%32))
cq:fR=int32(uint32(ae)>>(uint(fQ)%32))
if fR&1==0{E=a3
goto s
}
b9=fR
fS= -1
cr:fT=1
a4=fS+fT
if b9&2!=0{b9=int32(uint32(b9)>>(uint(fT)%32))
fS=a4
goto cr
}
if 31<=uint32(a4){goto cs
}
fU=b8*255
ca=int32(int64(int32(-2)<<(uint(a4)%32))^int64(int32(-1)))
if 7<=uint32(a4){goto ct
}
k3=base.I32_div_u_s(int32(uint32(ca)>>1)+fU,ca)
E=k3
s: *_i32(a,uint32(f)+20)=E
af= *_i32(a,uint32(b)+60)
if af==0{r=E
s=a3
t=D
u=C
goto g
}
fV=af&a0
fW=0
if af&1==fW{goto cu
}
f3=fW
cd=fV
cv:f4=127
f5=int32(uint32(af)>>(uint(f3)%32))
if f5&1==0{r=E
s=f4
t=D
u=C
goto g
}
ce=f5
f6= -1
cw:f7=1
a5=f6+f7
if ce&2!=0{ce=int32(uint32(ce)>>(uint(f7)%32))
f6=a5
goto cw
}
if 31<=uint32(a5){at=int32(uint32(cd)>>24)
goto P
}
f8=cd*255
cf=int32(int64(int32(-2)<<(uint(a5)%32))^int64(int32(-1)))
if 7<=uint32(a5){goto cx
}
k5=base.I32_div_u_s(int32(uint32(cf)>>1)+f8,cf)
at=k5
P:if at<=0{r=E
s=f4
t=D
u=C
goto g
}
if 254<uint32(at){goto cy
}
cg=127
k6=base.I32_div_u_s((at*cg+cg)&65535,int32(255))
r=E
s=k6^cg
t=D
u=C
g:Fn2721(m,c,bF,eo,u<<16+s<<24+t<<8+r)
a=m.M
f9=bF+1
k7= *_i32(a,uint32(b)+8)
if f9<k7{bF=f9
goto b6
}
goto bZ
b4:eo=aU
goto b5
b8:bV=1
kN=Fn2649(m,f+20,l0)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
if kN==0{g=bV
h=b
i=c
j=d
k=e
goto c
}
kP=Fn2649(m,f+24,l0)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
if kP==0{g=bV
h=b
i=c
j=d
k=e
goto c
}
kR=Fn2649(m,f+28,l0)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
if kR==0{g=bV
h=b
i=c
j=d
k=e
goto c
}
kT= *_i32(a,uint32(f)+20)
kU= *_i32(a,uint32(f)+24)
kV= *_i32(a,uint32(f)+28)
r=kT
s=0
t=kU
u=kV
goto g
b7:kH=Fn2651(m,f+18,l0)
a=m.M
kI=m.ExcPending
if kI!=0{goto a
}
if kH==0{goto k
}
N=0
aV=int32(*_u16(a,uint32(f)+18))
Y= *_i32(a,uint32(b)+48)
if Y==N{z=N
goto B
}
ep=Y&aV
if Y&1!=0{goto cz
}
bG=Y
eq=0
cA:er=1
es=eq+er
if bG&2==0{bG=int32(uint32(bG)>>(uint(er)%32))
eq=es
goto cA
}
bH=Y
et=0
cB:eu=1
ev=et+eu
if bH&2==0{bH=int32(uint32(bH)>>(uint(eu)%32))
et=ev
goto cB
}
ew=ev
ex=int32(uint32(ep)>>(uint(es)%32))
cC:ey=int32(uint32(Y)>>(uint(ew)%32))
if ey&1==0{z=N
goto B
}
bI=ey
ez= -1
cD:eA=1
aW=ez+eA
if bI&2!=0{bI=int32(uint32(bI)>>(uint(eA)%32))
ez=aW
goto cD
}
if 30<uint32(aW){z=N
goto B
}
eB=int32(int64(int32(-2)<<(uint(aW)%32))^int64(int32(-1)))
if uint32(aW)<=6{goto cE
}
eC=0
cF:kJ=base.I32_div_u_s(ex*255+eC,eB)
z=kJ
B: *_i32(a,uint32(f)+28)=z
Z= *_i32(a,uint32(b)+52)
if Z==0{A=N
goto C
}
eD=Z&aV
if Z&1!=0{goto cG
}
bJ=Z
eE=0
cH:eF=1
eG=eE+eF
if bJ&2==0{bJ=int32(uint32(bJ)>>(uint(eF)%32))
eE=eG
goto cH
}
bK=Z
eH=0
cI:eI=1
eJ=eH+eI
if bK&2==0{bK=int32(uint32(bK)>>(uint(eI)%32))
eH=eJ
goto cI
}
eK=eJ
eL=int32(uint32(eD)>>(uint(eG)%32))
cJ:eM=int32(uint32(Z)>>(uint(eK)%32))
if eM&1==0{A=N
goto C
}
bL=eM
eN= -1
cK:eO=1
aX=eN+eO
if bL&2!=0{bL=int32(uint32(bL)>>(uint(eO)%32))
eN=aX
goto cK
}
if 30<uint32(aX){A=N
goto C
}
eP=int32(int64(int32(-2)<<(uint(aX)%32))^int64(int32(-1)))
if uint32(aX)<=6{goto cL
}
eQ=0
cM:kK=base.I32_div_u_s(eL*255+eQ,eP)
A=kK
C: *_i32(a,uint32(f)+24)=A
ar=0
aa= *_i32(a,uint32(b)+56)
if aa==ar{B=ar
goto D
}
eR=aa&aV
if aa&1!=0{goto cN
}
bM=aa
eS=0
cO:eT=1
eU=eS+eT
if bM&2==0{bM=int32(uint32(bM)>>(uint(eT)%32))
eS=eU
goto cO
}
bN=aa
eV=0
cP:eW=1
eX=eV+eW
if bN&2==0{bN=int32(uint32(bN)>>(uint(eW)%32))
eV=eX
goto cP
}
eY=eX
eZ=int32(uint32(eR)>>(uint(eU)%32))
cQ:e0=int32(uint32(aa)>>(uint(eY)%32))
if e0&1==0{B=ar
goto D
}
bO=e0
e1= -1
cR:e2=1
aY=e1+e2
if bO&2!=0{bO=int32(uint32(bO)>>(uint(e2)%32))
e1=aY
goto cR
}
if 30<uint32(aY){B=ar
goto D
}
e3=int32(int64(int32(-2)<<(uint(aY)%32))^int64(int32(-1)))
if uint32(aY)<=6{goto cS
}
e4=0
cT:kL=base.I32_div_u_s(eZ*255+e4,e3)
B=kL
D: *_i32(a,uint32(f)+20)=B
ab= *_i32(a,uint32(b)+60)
if ab==0{r=B
s=ar
t=A
u=z
goto g
}
e5=ab&aV
e6=0
if ab&1==e6{goto cU
}
fd=e6
fe=e5
cV:bR=127
ff=int32(uint32(ab)>>(uint(fd)%32))
if ff&1==0{r=B
s=bR
t=A
u=z
goto g
}
bS=ff
fg= -1
cW:fh=1
aZ=fg+fh
if bS&2!=0{bS=int32(uint32(bS)>>(uint(fh)%32))
fg=aZ
goto cW
}
if 30<uint32(aZ){r=B
s=bR
t=A
u=z
goto g
}
bT=int32(int64(int32(-2)<<(uint(aZ)%32))^int64(int32(-1)))
if uint32(aZ)<=6{goto cX
}
fi=0
cY:fj=fe*255+fi
fk=base.I32_div_u_s(fj,bT)
if uint32(fj)<uint32(bT){r=B
s=bR
t=A
u=z
goto g
}
if 254<uint32(fk){goto cZ
}
bU=127
kM=base.I32_div_u_s((fk*bU+bU)&65535,int32(255))
r=B
s=kM^bU
t=A
u=z
goto g
cz:ew=0
ex=ep
goto cC
cE:eC=int32(uint32(eB)>>1)
goto cF
cG:eK=0
eL=eD
goto cJ
cL:eQ=int32(uint32(eP)>>1)
goto cM
cN:eY=0
eZ=eR
goto cQ
cS:e4=int32(uint32(e3)>>1)
goto cT
cU:bP=ab
e7=0
c0:e8=1
e9=e7+e8
if bP&2==0{bP=int32(uint32(bP)>>(uint(e8)%32))
e7=e9
goto c0
}
bQ=ab
fa=0
c1:fb=1
fc=fa+fb
if bQ&2==0{bQ=int32(uint32(bQ)>>(uint(fb)%32))
fa=fc
goto c1
}
fd=fc
fe=int32(uint32(e5)>>(uint(e9)%32))
goto cV
cX:fi=int32(uint32(bT)>>1)
goto cY
cZ:r=B
s=0
t=A
u=z
goto g
b9:fs=0
bY=fl
goto cc
ce:C=int32(uint32(bY)>>24)
goto q
cf:kY=base.I32_div_u_s(fw,b0)
C=kY
goto q
cg:fE=0
b3=fx
goto cj
cl:D=int32(uint32(b3)>>24)
goto r
cm:k0=base.I32_div_u_s(fI,b5)
D=k0
goto r
cn:fQ=0
b8=fJ
goto cq
cs:E=int32(uint32(b8)>>24)
goto s
ct:k2=base.I32_div_u_s(fU,ca)
E=k2
goto s
cu:cb=af
fX=0
c2:fY=1
fZ=fX+fY
if cb&2==0{cb=int32(uint32(cb)>>(uint(fY)%32))
fX=fZ
goto c2
}
cc=af
f0=0
c3:f1=1
f2=f0+f1
if cc&2==0{cc=int32(uint32(cc)>>(uint(f1)%32))
f0=f2
goto c3
}
f3=f2
cd=int32(uint32(fV)>>(uint(fZ)%32))
goto cv
cx:k4=base.I32_div_u_s(f8,cf)
at=k4
goto P
cy:r=E
s=0
t=D
u=C
goto g
b0:ga=em+1
c4:k8=Fn2649(m,f+28,l0)
a=m.M
k9=m.ExcPending
if k9!=0{goto a
}
if k8==0{goto k
}
gb=ga-1
if 2<=gb{ga=gb
goto c4
}
goto O
goto O
}
func Fn2915(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ch,fr,z,aa,bb,bc,bd,be,bf,bg,bh,bi,ab,R,S,w int32
var A,B,C,T,G,ac,ci,ad,fs,ft,fu,fv,fw,cj,ck,cl int32
var cm,cn,co,cp,cq,cr,ae,cs,ct,cu,af,ag,ah,ai,cv,aj int32
var ak,al,am,an,ao,ap,aq,ar,as,cw,c,d,b,g,h,r int32
var e,t,f,x,u,v,bj,bk,I,bl,bm,cx,cy,cz,cA,at int32
var bn,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,bo int32
var bp,bq,J,br,cP,cQ,cR,cS,cT,cU,cV,cW,cX,au,bs,cY int32
var cZ,c0,c1,c2,c3,c4,c5,c6,c7,bt,U,av,bu,bv,K,c8 int32
var bw,c9,da,db,dc,dd,de,aw,bx,by,df,dg,dh,di,dj,dk int32
var dl,dm,dn,do,dp,dq,dr,ds,dt,bz,du,ax,ay,bA,bB,L int32
var bC,dv,bD,dw,dx,dy,dz,dA,dB,dC,az,dD,dE,bE,dF,dG int32
var dH,dI,dJ,dK,dL,dM,dN,dO,bF,dP,bG,aA,aB,V,aC,aD int32
var bH,aE,bI,aF,bJ,bK,N,bL,bM,bN,dQ,dR,dS,dT,aG,bO int32
var dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,bP,d7,aH int32
var aI,bQ,bR,O,bS,bT,d8,bU,d9,ea,eb,ec,ed,ee,aJ,ef int32
var eg,eh,ei,bV,ej,ek,el,em,bW,en,eo,ep,eq,er,bX,aK int32
var aL,W,aM,aN,aO,aP,bY,aQ,bZ,b0,P,b1,b2,b3,b4,es int32
var et,eu,ev,aR,b5,ew,ex,ey,ez,eA,eB,eC,eD,eE,eF,eG int32
var eH,b6,eI,aS,aT,b7,b8,Q,b9,ca,cb,cc,eJ,eK,eL,eM int32
var eN,aU,cd,eO,eP,eQ,eR,ce,eS,eT,eU,eV,eW,eX,eY,eZ int32
var e0,e1,cf,i,j,s,k,l,n,o,p,q,e2,X,Y,y int32
var D,E,F,Z,H,aV,e3,aW,fx,fy,fz,fA,fB,e4,e5,e6 int32
var e7,e8,e9,fa,fb,fc,aX,fd,fe,ff,aY,aZ,a0,a1,fg,a2 int32
var a3,cg,a4,a5,a6,a7,a8,a9,ba,fh,fi,fj,fk,fl,fm,fn int32
var fo,fp,fq int32
ch=0
fr= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=fr+l2
z=l0+16
aa= *_i32(a,uint32(z)+12)
bb=aa&15
bc= *_i32(a,uint32(z)+8)
bd= *_i32(a,uint32(z)+4)
be= *_i32(a,uint32(z))
bf= *_i32(a,uint32(l0)+12)
bg= *_i32(a,uint32(l0)+8)
bh= *_i32(a,uint32(l0)+4)
bi= *_i32(a,uint32(l0))
ab=(ch-l1)&3
if ab==ch{c=bf
d=bg
b=l1
g=be
h=bd
r=bc
e=bh
t=aa
f=bi
x=bb
u=l2
goto f
}
if l2<ab{c=bf
d=bg
b=l1
g=be
h=bd
r=bc
e=bh
t=aa
f=bi
x=bb
u=l2
goto f
}
R=bf
S=bg
w=l1
A=be
B=bd
C=bc
T=bh
G=aa
ac=bi
ci=ab
ad=bb
i:switch ad{case 0,1,2,3:goto j
case 4,5,6,7:goto k
case 8,9,10,11:goto l
case 12,13,14:goto m
case 15:goto n
default:aj=R
ak=S
al=w
am=A
an=B
ao=C
ap=T
aq=G
ar=ac
as=ad
}
g:cw=ci-1
if cw!=0{R=aj
S=ak
w=al
A=am
B=an
C=ao
T=ap
G=aq
ac=ar
ci=cw
ad=as
goto i
}
c=aj
d=ak
b=al
g=am
h=an
r=ao
e=ap
t=aq
f=ar
x=as
u=l2-ab
f:v=b+u&-16
switch x{case 0:goto o
case 1,2,3:goto p
case 4:goto q
case 5,6,7:goto r
case 8:aA=c
aB=d
V=b
aC=g
aD=h
bH=r
aE=e
bI=t
aF=f
goto d
case 9,10,11:goto s
case 12:aK=c
aL=d
W=b
aM=g
aN=h
aO=r
aP=e
bY=t
aQ=f
goto e
default:}
if u<16{i=c
j=d
s=b
k=g
l=h
n=r
o=e
p=t
q=f
goto a
}
eI=x<<3
aS=128-eI
aT=eI-96
b7=c
b8=d
Q=b
b9=g
ca=h
cb=r
cc=e
eJ=t
eK=f
t:eL=597399067
eM=17
eN= -1425107063
aU=5
cd=(base.I32_rotl(eK^(b9*-888307712|int32(uint32(b9*eL)>>(uint(eM)%32)))*eN,int32(19))+cc)*aU+1444728091
eO= *_i32(a,uint32(Q))
eP=int32(int64(eO<<(uint(aT)%32))|int64(int32(uint32(eJ)>>(uint(aS)%32))))
eQ= -1578923117
eR=(cd+base.I32_rotl(b7^(int32(uint32(eP*eQ)>>14)|eP*776732672)*eL,int32(13)))*aU+850148119
ce= *_i32(a,uint32(Q+12))
eS= *_i32(a,uint32(Q+8))
eT=int32(int64(ce<<(uint(aT)%32))|int64(int32(uint32(eS)>>(uint(aS)%32))))
eU= *_i32(a,uint32(Q+4))
eV=int32(int64(eS<<(uint(aT)%32))|int64(int32(uint32(eU)>>(uint(aS)%32))))
eW=int32(int64(eU<<(uint(aT)%32))|int64(int32(uint32(eO)>>(uint(aS)%32))))
eX=951274213
eY=15
eZ=(b7+base.I32_rotl(b8^(cb*-1781923840|int32(uint32(cb*eX)>>(uint(eY)%32)))*eQ,eY))*aU-1764942795
e0=16
e1=(b8+base.I32_rotl(cc^(ca*-1752629248|int32(uint32(ca*eN)>>(uint(e0)%32)))*eX,eM))*aU+197830471
cf=Q+e0
if uint32(cf)<uint32(v){b7=eR
b8=eZ
Q=cf
b9=eW
ca=eV
cb=eT
cc=e1
eJ=ce
eK=cd
goto t
}
i=eR
j=eZ
s=cf
k=eW
l=eV
n=eT
o=e1
p=ce
q=cd
a:e2=u&15
if e2!=0{goto u
}
fi=i
fj=j
fk=k
fl=l
fm=n
fn=o
fo=p
fp=q
fq=x
v: *_i32(a,uint32(l0)+12)=fi
*_i32(a,uint32(l0)+8)=fj
*_i32(a,uint32(l0)+4)=fn
*_i32(a,uint32(l0))=fp
*_i32(a,uint32(z)+8)=fm
*_i32(a,uint32(z)+4)=fl
*_i32(a,uint32(z))=fk
*_i32(a,uint32(z)+12)=fo&-256|fq
return
b:cv=1
aj=R
ak=S
al=w+cv
am=af
an=ag
ao=ah
ap=T
aq=ai
ar=ac
as=ad+cv
goto g
n:fw=int32(*_u8(a,uint32(w)))
cj=597399067
ck=17
cl= -1425107063
cm=(A*-888307712|int32(uint32(A*cj)>>(uint(ck)%32)))*cl
cn=951274213
co=15
cp= -1578923117
cq=(C*-1781923840|int32(uint32(C*cn)>>(uint(co)%32)))*cp
cr=(B*-1752629248|int32(uint32(B*cl)>>16))*cn
ae=5
cs=(base.I32_rotl(ac^cm,int32(19))+T)*ae+1444728091
ct=fw<<24|int32(uint32(G)>>8)
cu=(int32(uint32(ct*cp)>>14)|ct*776732672)*cj
aj=(cs+base.I32_rotl(cu^R,int32(13)))*ae+850148119
ak=(base.I32_rotl(S^cq,co)+R)*ae-1764942795
al=w+1
am=cm
an=cr
ao=cq
ap=(base.I32_rotl(T^cr,ck)+S)*ae+197830471
aq=cu
ar=cs
as=0
goto g
m:fv=int32(*_u8(a,uint32(w)))
af=A
ag=B
ah=C
ai=fv<<24|int32(uint32(G)>>8)
goto b
l:fu=int32(*_u8(a,uint32(w)))
af=A
ag=B
ah=fu<<24|int32(uint32(C)>>8)
ai=G
goto b
k:ft=int32(*_u8(a,uint32(w)))
af=A
ag=ft<<24|int32(uint32(B)>>8)
ah=C
ai=G
goto b
j:fs=int32(*_u8(a,uint32(w)))
af=fs<<24|int32(uint32(A)>>8)
ag=B
ah=C
ai=G
goto b
e:if uint32(v)<=uint32(W){i=aK
j=aL
s=W
k=aM
l=aN
n=aO
o=aP
p=bY
q=aQ
goto a
}
bZ=aK
b0=aL
P=W
b1=aM
b2=aN
b3=aO
b4=aP
es=aQ
w:et=597399067
eu=17
ev= -1425107063
aR=5
b5=(base.I32_rotl(es^(b1*-888307712|int32(uint32(b1*et)>>(uint(eu)%32)))*ev,int32(19))+b4)*aR+1444728091
ew= *_i32(a,uint32(P))
ex= -1578923117
ey=(int32(uint32(ew*ex)>>14)|ew*776732672)*et
ez=(b5+base.I32_rotl(ey^bZ,int32(13)))*aR+850148119
eA=951274213
eB=15
eC=(bZ+base.I32_rotl(b0^(b3*-1781923840|int32(uint32(b3*eA)>>(uint(eB)%32)))*ex,eB))*aR-1764942795
eD=16
eE=(b0+base.I32_rotl(b4^(b2*-1752629248|int32(uint32(b2*ev)>>(uint(eD)%32)))*eA,eu))*aR+197830471
eF= *_i32(a,uint32(P+12))
eG= *_i32(a,uint32(P+8))
eH= *_i32(a,uint32(P+4))
b6=P+eD
if uint32(b6)<uint32(v){bZ=ez
b0=eC
P=b6
b1=eH
b2=eG
b3=eF
b4=eE
es=b5
goto w
}
i=ez
j=eC
s=b6
k=eH
l=eG
n=eF
o=eE
p=ey
q=b5
goto a
s:if u<16{aK=c
aL=d
W=b
aM=g
aN=h
aO=r
aP=e
bY=t
aQ=f
goto e
}
d7=x<<3
aH=96-d7
aI=d7+ -64
bQ=c
bR=d
O=b
bS=g
bT=h
d8=r
bU=e
d9=f
x:ea= *_i32(a,uint32(O))
eb=int32(int64(ea<<(uint(aI)%32))|int64(int32(uint32(d8)>>(uint(aH)%32))))
ec=951274213
ed=15
ee= -1578923117
aJ=5
ef=(base.I32_rotl(bR^(int32(uint32(eb*ec)>>(uint(ed)%32))|eb*-1781923840)*ee,ed)+bQ)*aJ-1764942795
eg=597399067
eh=17
ei= -1425107063
bV=(base.I32_rotl(d9^(bS*-888307712|int32(uint32(bS*eg)>>(uint(eh)%32)))*ei,int32(19))+bU)*aJ+1444728091
ej= *_i32(a,uint32(O+4))
ek=int32(int64(ej<<(uint(aI)%32))|int64(int32(uint32(ea)>>(uint(aH)%32))))
el=(int32(uint32(ek*ee)>>14)|ek*776732672)*eg
em=(bV+base.I32_rotl(el^bQ,int32(13)))*aJ+850148119
bW= *_i32(a,uint32(O+12))
en= *_i32(a,uint32(O+8))
eo=int32(int64(bW<<(uint(aI)%32))|int64(int32(uint32(en)>>(uint(aH)%32))))
ep=int32(int64(en<<(uint(aI)%32))|int64(int32(uint32(ej)>>(uint(aH)%32))))
eq=16
er=(bR+base.I32_rotl(bU^(bT*-1752629248|int32(uint32(bT*ei)>>(uint(eq)%32)))*ec,eh))*aJ+197830471
bX=O+eq
if uint32(bX)<uint32(v){bQ=em
bR=ef
O=bX
bS=ep
bT=eo
d8=bW
bU=er
d9=bV
goto x
}
aK=em
aL=ef
W=bX
aM=ep
aN=eo
aO=bW
aP=er
bY=el
aQ=bV
goto e
d:if uint32(v)<=uint32(V){i=aA
j=aB
s=V
k=aC
l=aD
n=bH
o=aE
p=bI
q=aF
goto a
}
bJ=aA
bK=aB
N=V
bL=aC
bM=aD
bN=aE
dQ=aF
y:dR=597399067
dS=17
dT= -1425107063
aG=5
bO=(base.I32_rotl(dQ^(bL*-888307712|int32(uint32(bL*dR)>>(uint(dS)%32)))*dT,int32(19))+bN)*aG+1444728091
dU= *_i32(a,uint32(N+4))
dV= -1578923117
dW=(int32(uint32(dU*dV)>>14)|dU*776732672)*dR
dX=(bO+base.I32_rotl(dW^bJ,int32(13)))*aG+850148119
dY=16
dZ=951274213
d0=(base.I32_rotl(bN^(bM*-1752629248|int32(uint32(bM*dT)>>(uint(dY)%32)))*dZ,dS)+bK)*aG+197830471
d1= *_i32(a,uint32(N))
d2=15
d3=(int32(uint32(d1*dZ)>>(uint(d2)%32))|d1*-1781923840)*dV
d4=(bJ+base.I32_rotl(d3^bK,d2))*aG-1764942795
d5= *_i32(a,uint32(N+12))
d6= *_i32(a,uint32(N+8))
bP=N+dY
if uint32(bP)<uint32(v){bJ=dX
bK=d4
N=bP
bL=d6
bM=d5
bN=d0
dQ=bO
goto y
}
i=dX
j=d4
s=bP
k=d6
l=d5
n=d3
o=d0
p=dW
q=bO
goto a
r:if u<16{aA=c
aB=d
V=b
aC=g
aD=h
bH=r
aE=e
bI=t
aF=f
goto d
}
du=x<<3
ax=64-du
ay=du-32
bA=c
bB=d
L=b
bC=g
dv=h
bD=e
dw=f
z:dx= *_i32(a,uint32(L))
dy=int32(int64(dx<<(uint(ay)%32))|int64(int32(uint32(dv)>>(uint(ax)%32))))
dz= -1425107063
dA=16
dB=951274213
dC=17
az=5
dD=(base.I32_rotl((int32(uint32(dy*dz)>>(uint(dA)%32))|dy*-1752629248)*dB^bD,dC)+bB)*az+197830471
dE=597399067
bE=(bD+base.I32_rotl(dw^(bC*-888307712|int32(uint32(bC*dE)>>(uint(dC)%32)))*dz,int32(19)))*az+1444728091
dF= *_i32(a,uint32(L+8))
dG= *_i32(a,uint32(L+4))
dH=int32(int64(dF<<(uint(ay)%32))|int64(int32(uint32(dG)>>(uint(ax)%32))))
dI= -1578923117
dJ=(int32(uint32(dH*dI)>>14)|dH*776732672)*dE
dK=(bE+base.I32_rotl(dJ^bA,int32(13)))*az+850148119
dL=int32(int64(dG<<(uint(ay)%32))|int64(int32(uint32(dx)>>(uint(ax)%32))))
dM=15
dN=(int32(uint32(dL*dB)>>(uint(dM)%32))|dL*-1781923840)*dI
dO=(bA+base.I32_rotl(dN^bB,dM))*az-1764942795
bF= *_i32(a,uint32(L+12))
dP=int32(int64(bF<<(uint(ay)%32))|int64(int32(uint32(dF)>>(uint(ax)%32))))
bG=L+dA
if uint32(bG)<uint32(v){bA=dK
bB=dO
L=bG
bC=dP
dv=bF
bD=dD
dw=bE
goto z
}
aA=dK
aB=dO
V=bG
aC=dP
aD=bF
bH=dN
aE=dD
bI=dJ
aF=bE
goto d
p:if u<16{i=c
j=d
s=b
k=g
l=h
n=r
o=e
p=t
q=f
goto a
}
U=x<<3
av=32-U
bu=c
bv=d
K=b
c8=g
bw=e
c9=f
A:da= *_i32(a,uint32(K))
db=int32(int64(da<<(uint(U)%32))|int64(int32(uint32(c8)>>(uint(av)%32))))
dc=597399067
dd=17
de= -1425107063
aw=5
bx=(base.I32_rotl((int32(uint32(db*dc)>>(uint(dd)%32))|db*-888307712)*de^c9,int32(19))+bw)*aw+1444728091
by= *_i32(a,uint32(K+12))
df= *_i32(a,uint32(K+8))
dg=int32(int64(by<<(uint(U)%32))|int64(int32(uint32(df)>>(uint(av)%32))))
dh= -1578923117
di=(int32(uint32(dg*dh)>>14)|dg*776732672)*dc
dj=(bx+base.I32_rotl(di^bu,int32(13)))*aw+850148119
dk= *_i32(a,uint32(K+4))
dl=int32(int64(df<<(uint(U)%32))|int64(int32(uint32(dk)>>(uint(av)%32))))
dm=951274213
dn=15
do=(int32(uint32(dl*dm)>>(uint(dn)%32))|dl*-1781923840)*dh
dp=(bu+base.I32_rotl(do^bv,dn))*aw-1764942795
dq=int32(int64(dk<<(uint(U)%32))|int64(int32(uint32(da)>>(uint(av)%32))))
dr=16
ds=(int32(uint32(dq*de)>>(uint(dr)%32))|dq*-1752629248)*dm
dt=(bv+base.I32_rotl(ds^bw,dd))*aw+197830471
bz=K+dr
if uint32(bz)<uint32(v){bu=dj
bv=dp
K=bz
c8=by
bw=dt
c9=bx
goto A
}
i=dj
j=dp
s=bz
k=by
l=ds
n=do
o=dt
p=di
q=bx
goto a
o:if u<16{i=c
j=d
s=b
k=g
l=h
n=r
o=e
p=t
q=f
goto a
}
bp=c
bq=d
J=b
br=e
cP=f
B:cQ= *_i32(a,uint32(J+12))
cR= -1578923117
cS=597399067
cT=(int32(uint32(cQ*cR)>>14)|cQ*776732672)*cS
cU= *_i32(a,uint32(J))
cV=17
cW= -1425107063
cX=(int32(uint32(cU*cS)>>(uint(cV)%32))|cU*-888307712)*cW
au=5
bs=(base.I32_rotl(cX^cP,int32(19))+br)*au+1444728091
cY=(base.I32_rotl(cT^bp,int32(13))+bs)*au+850148119
cZ= *_i32(a,uint32(J+8))
c0=951274213
c1=15
c2=(int32(uint32(cZ*c0)>>(uint(c1)%32))|cZ*-1781923840)*cR
c3=(bp+base.I32_rotl(c2^bq,c1))*au-1764942795
c4= *_i32(a,uint32(J+4))
c5=16
c6=(int32(uint32(c4*cW)>>(uint(c5)%32))|c4*-1752629248)*c0
c7=(bq+base.I32_rotl(c6^br,cV))*au+197830471
bt=J+c5
if uint32(bt)<uint32(v){bp=cY
bq=c3
J=bt
br=c7
cP=bs
goto B
}
i=cY
j=c3
s=bt
k=cX
l=c6
n=c2
o=c7
p=cT
q=bs
goto a
q:if u<16{i=c
j=d
s=b
k=g
l=h
n=r
o=e
p=t
q=f
goto a
}
bj=c
bk=d
I=b
bl=g
bm=e
cx=f
C:cy=597399067
cz=17
cA= -1425107063
at=5
bn=(base.I32_rotl(cx^(bl*-888307712|int32(uint32(bl*cy)>>(uint(cz)%32)))*cA,int32(19))+bm)*at+1444728091
cB= *_i32(a,uint32(I+8))
cC= -1578923117
cD=(int32(uint32(cB*cC)>>14)|cB*776732672)*cy
cE=(bn+base.I32_rotl(cD^bj,int32(13)))*at+850148119
cF= *_i32(a,uint32(I))
cG=16
cH=951274213
cI=(int32(uint32(cF*cA)>>(uint(cG)%32))|cF*-1752629248)*cH
cJ=(base.I32_rotl(cI^bm,cz)+bk)*at+197830471
cK= *_i32(a,uint32(I+4))
cL=15
cM=(int32(uint32(cK*cH)>>(uint(cL)%32))|cK*-1781923840)*cC
cN=(bj+base.I32_rotl(cM^bk,cL))*at-1764942795
cO= *_i32(a,uint32(I+12))
bo=I+cG
if uint32(bo)<uint32(v){bj=cE
bk=cN
I=bo
bl=cO
bm=cJ
cx=bn
goto C
}
i=cE
j=cN
s=bo
k=cO
l=cI
n=cM
o=cJ
p=cD
q=bn
goto a
u:X=i
Y=j
y=s
D=k
E=l
F=n
Z=o
H=p
aV=q
e3=e2
aW=x
D:switch aW{case 0,1,2,3:goto E
case 4,5,6,7:goto F
case 8,9,10,11:goto G
case 12,13,14:goto H
case 15:goto I
default:a2=X
a3=Y
cg=y
a4=D
a5=E
a6=F
a7=Z
a8=H
a9=aV
ba=aW
}
h:fh=e3-1
if fh!=0{X=a2
Y=a3
y=cg
D=a4
E=a5
F=a6
Z=a7
H=a8
aV=a9
e3=fh
aW=ba
goto D
}
fi=a2
fj=a3
fk=a4
fl=a5
fm=a6
fn=a7
fo=a8
fp=a9
fq=ba
goto v
c:fg=1
a2=X
a3=Y
cg=y+fg
a4=aY
a5=aZ
a6=a0
a7=Z
a8=a1
a9=aV
ba=aW+fg
goto h
I:fB=int32(*_u8(a,uint32(y)))
e4=597399067
e5=17
e6= -1425107063
e7=(D*-888307712|int32(uint32(D*e4)>>(uint(e5)%32)))*e6
e8=951274213
e9=15
fa= -1578923117
fb=(F*-1781923840|int32(uint32(F*e8)>>(uint(e9)%32)))*fa
fc=(E*-1752629248|int32(uint32(E*e6)>>16))*e8
aX=5
fd=(base.I32_rotl(aV^e7,int32(19))+Z)*aX+1444728091
fe=fB<<24|int32(uint32(H)>>8)
ff=(int32(uint32(fe*fa)>>14)|fe*776732672)*e4
a2=(fd+base.I32_rotl(ff^X,int32(13)))*aX+850148119
a3=(base.I32_rotl(Y^fb,e9)+X)*aX-1764942795
cg=y+1
a4=e7
a5=fc
a6=fb
a7=(base.I32_rotl(Z^fc,e5)+Y)*aX+197830471
a8=ff
a9=fd
ba=0
goto h
H:fA=int32(*_u8(a,uint32(y)))
aY=D
aZ=E
a0=F
a1=fA<<24|int32(uint32(H)>>8)
goto c
G:fz=int32(*_u8(a,uint32(y)))
aY=D
aZ=E
a0=fz<<24|int32(uint32(F)>>8)
a1=H
goto c
F:fy=int32(*_u8(a,uint32(y)))
aY=D
aZ=fy<<24|int32(uint32(E)>>8)
a0=F
a1=H
goto c
E:fx=int32(*_u8(a,uint32(y)))
aY=fx<<24|int32(uint32(D)>>8)
aZ=E
a0=F
a1=H
goto c
}
func Fn4891(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bs,G,ag,bt,bu,H,bv,bw,I,bx,by,bz,r,eG,k,bA int64
var bB,bC,bD,bE,bF,bG,eH,eI,eJ,bH,eK,eL,ah,eM,bI,eN int64
var eO,ai,eP,bJ,eQ,eR,aj,eS,bK,eT,eU,ak,eV int64
var eW,eX,eY,b,eZ,e0,d,e1,bL,bM,e2,J,bN,bO,bP,e3 int32
var e4,bQ,bR,al,e5,am,e6,an,e7,ao,e8,e9,bS,ap,fa,y int32
var aq,bT,bU,fb,fc,fd,fe,ff,fg,ar,bV,as,fh,at,fi,fj int32
var bW,fk,bX,bY,s,fl,bZ,K,fm,fn,fo,b0,fp,b1,b2,fq int32
var b3,L,fr,fs,ft,b4,fu,b5,b6,fv,b7,au,fw,fx,fy,b8 int32
var fz,b9,ca,fA,fB,fC,av,cb,aw,fD,ax,fE,fF,cc,fG,cd int32
var ce,t,fH,cf,N,fI,fJ,fK,cg,fL,ch,ci,fM,cj,O,fN int32
var fO,fP,ck,fQ,cl,cm,fR,cn,ay,fS,fT,fU,co,fV,cp,cq int32
var fW,fX,fY,az,cr,aA,fZ,aB,f0,f1,cs,f2,ct,cu,u,f3 int32
var cv,P,f4,f5,f6,cw,f7,cx,cy,f8,cz,Q,f9,ga,gb,cA int32
var gc,cB,cC,gd,cD,aC,ge,gf,gg,cE,gh,cF,cG,gi,gj,gk int32
var gl,gm,gn,aD,cH,gp,z,cI,aE,cJ,aF,gq,aG,gr,gs,cK int32
var gt,cL,cM,cN,gu,gv,aH,cO,aI,gw,aJ,gx,gy,cP,gz,cQ int32
var cR,cS,gA,gB,aK,cT,aL,gC,aM,gD,gE,cU,gF,cV,cW,cX int32
var gG,gH,gI,gJ,aN,cY,aO,gK,aP,gL,gM,cZ,gN,c0,c1,c2 int32
var c3,gO,aQ,c4,gP,aR,c5,aS,gQ,aT,gR,gS,c6,gT,c7,c8 int32
var c9,da,gU,gV,db,gW,gX,R,gY,gZ,i,dc,S,aU,T,dd int32
var aV,g0,A,g1,g2,v,l,g3,g4,B,g5,g6,c,w,h,de int32
var g7,g8,g9,ha,hb,hc,df,aW,dg,aX,hd,aY,he,hf,dh,hg int32
var di,dj,C,hh,dk,U,hi,hj,hk,dl,hl,dm,dn,hm,do,aZ int32
var hn,ho,hp,dp,hq,dq,dr,hr,hs,ds,ht,hu,dt,hv,hw,hx int32
var hy,du,dv,hz,dw,hA,V,hB,hC,hD,hE,hF,dx,hG,hH,hI int32
var hJ,hK,hL,hM,hN,hO,hP,hQ,hR,dy,hS,dz,hT,hU,hV,hW int32
var hX,hY,dA,hZ,h0,h1,h2,h3,W,a0,dB,a1,h4,a2,h5,h6 int32
var dC,h7,dD,dE,dF,h8,h9,dG,ia,ib,ic,dH,id,e,ie,ig int32
var ih,ii,ij,dI,a3,ik,dJ,a4,dK,X,Y,dL,il,im,dM,a5 int32
var dN,a6,a7,dO,in,io,ip,iq,ir,is,it,dP,iu,iv,iw,j int32
var dQ,a8,ix,iy,iz,iA,iB,D,dR,dS,iC,a9,dT,ba,iD,bb int32
var iE,iF,dU,iG,dV,dW,dX,iH,iI,iJ,dY,iK,p,dZ,iL,d0 int32
var bc,iM,d1,iN,d2,d3,iO,iP,n,d4,iQ,iR,d5,iS,q,bd int32
var iT,d6,be,d7,Z,aa,d8,iU,iV,d9,bf,ea,bg,ab,eb,iW int32
var iX,iY,iZ,o,ec,ed,i0,ee,i1,i2,f,i3,ef,i4,i5,eg int32
var i6,bh,i7,eh,bi,ei,ac,ad,ej,i8,i9,ek,bj,el,bk,E int32
var ja,jb,jc,jd,je,jf,em,en,jg,jh,g,ji,eo,jj,jk,ep int32
var jl,bl,jm,eq,bm,er,ae,af,es,jn,jo,et,bn,eu,bo,F int32
var jp,jq,jr,js,jt,ju,jv,jw,jx,ev,jy,jz,ew,jA,jB,x int32
var jC,ex,jD,jE,jF,jG,jH,jI,jJ,ey,jK,jL,jM,jN,jO,ez int32
var jP,eA,jQ,jR,bp,eB,bq,jS,br,jT,jU,eC,jV,eD,eE,eF int32
var jW,jX int32
var jY float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=eK,eN,eQ,eT,fc,fi,fn,fs,fx,fE,fJ,fO,fT,f0,f5,ga
_,_,_,_,_,_,_,_,_,_,_,_,_,_=gf,gm,gr,gx,gD,gL,gR,g9,he,hj,ho,h5,iE,jT
bs=0
eW=m.G0
eX=m.G4
if eW-eX<65536{goto C
}
eY=m.G0
b=eY-112
m.G0=b
eZ=int32(*_u8(a,uint32(l1)+8))
if eZ==12{goto D
}
d=l1
E:if l2==0{goto e
}
e1=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if e1&1==0{goto e
}
bL=int32(*_u8(a,uint32(d)+8))
if bL==10{goto F
}
J=d
bN=bL
G:switch bN&255-7{case 0:goto H
case 1:goto I
default:r=bs
}
i:fe=int32(*_u8(a,uint32(d)+8))
switch fe-8{case 0:goto J
default:case 2:goto K
}
e:aD=int32(*_u8(a,uint32(d)+8))
if aD==10{goto L
}
z=d
cI=aD
M:switch cI&255{case 0,1:goto N
case 2:goto O
case 3:goto P
case 4:goto Q
case 5:goto R
case 6:goto S
case 7:goto T
case 8:goto U
default:}
eA=1
jQ=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if jQ==eA{goto V
}
W:bp= *_i32(a,uint32(l0))
if bp!=0{goto X
}
br=eA
Y:jT=Fn13743(m,l0,br,0)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
eC= *_i32(a,uint32(l0))
jV= *_i32(a,uint32(eC)+16)
eD=jV
eE=eC
eF=br
Z:jW=192
*_u8(a,uint32(eD+eE)+20)=uint8(jW)
jX= *_i32(a,uint32(l0))
*_i32(a,uint32(jX)+16)=eF
b:m.G0=b+112
return
C:base.Wasm_trap_unreachable()
for{}
D:e0= *_i32(a,uint32(l1))
d=e0
goto E
aa: *_i32(a,uint32(b)+104)=4
gl= *_i32(a,uint32(l2)+24)
*_i64(a,uint32(b)+96)=base.I64_extend_i32_u(gl+1)
gm=Fn13291(m,l2,y,bT,b+96)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
goto e
j:bT=aq-y
bU=Fn13251(m,l2,y,bT)
a=m.M
if bU==0{goto aa
}
bz= *_i64(a,uint32(bU))
fb=int32(*_u8(a,uint32(d)+8))
if fb==10{r=bz
goto i
}
*_i32(a,uint32(b)+104)=4
*_i64(a,uint32(b)+96)= -1
fc=Fn13301(m,l2,b+96)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
r=bz
goto i
H:bu=base.I64_extend_i32_s(J)
am=b+95
if J<0{goto ab
}
e9=0
*_u8(a,uint32(b)+95)=uint8(e9)
bS=am
I=bu
ac:ap=bS-1
bx=10
by=base.I64_div_u_s(I,bx)
fa=base.I32_wrap_i64(I-by*bx)|48
*_u8(a,uint32(ap))=uint8(fa)
if 9<uint64(I){bS=ap
I=by
goto ac
}
y=ap
aq=am
goto j
I:bO= *_i32(a,uint32(J))
bP= *_i32(a,uint32(bO)+16)
if bP==0{r=bs
goto i
}
e3= *_i32(a,uint32(bO)+8)
e4=0
*_u8(a,uint32(b)+95)=uint8(e4)
bQ=b+95
bR=bQ
G=base.I64_extend_i32_u(e3+base.I32_rotl(bP,int32(5)))
ad:al=bR-1
ag=10
bt=base.I64_div_u_s(G,ag)
e5=base.I32_wrap_i64(G-bt*ag)|48
*_u8(a,uint32(al))=uint8(e5)
if base.B2i32(uint64(G)<uint64(ag))==0{bR=al
G=bt
goto ad
}
y=al
aq=bQ
goto j
F:bM= *_i32(a,uint32(d))
e2=int32(*_u8(a,uint32(bM)+16))
J=bM+8
bN=e2
goto G
ab:e6=0
*_u8(a,uint32(b)+95)=uint8(e6)
an=b+94
H=0-bu
ae:bv=10
bw=base.I64_div_u_s(H,bv)
e7=base.I32_wrap_i64(H-bw*bv)|48
*_u8(a,uint32(an))=uint8(e7)
ao=an-1
if 9<uint64(H){an=ao
H=bw
goto ae
}
e8=45
*_u8(a,uint32(ao))=uint8(e8)
y=ao
aq=am
goto j
a:return
J:az= *_i32(a,uint32(l0))
if az==0{goto af
}
cr= *_i32(a,uint32(az)+16)
aA=cr+1
fZ= *_i32(a,uint32(l0)+4)
if uint32(aA)<uint32(fZ){ct=cr
cu=az
u=aA
goto ag
}
aB=aA
ah:f0=Fn13743(m,l0,aB,0)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
cs= *_i32(a,uint32(l0))
f2= *_i32(a,uint32(cs)+16)
ct=f2
cu=cs
u=aB
ag:f3=130
*_u8(a,uint32(ct+cu)+20)=uint8(f3)
cv= *_i32(a,uint32(l0))
*_i32(a,uint32(cv)+16)=u
P=u+1
f4= *_i32(a,uint32(l0)+4)
if uint32(f4)<=uint32(P){goto ai
}
cx=cv
cy=u
aj:f8=192
*_u8(a,uint32(cx+cy)+20)=uint8(f8)
cz= *_i32(a,uint32(l0))
*_i32(a,uint32(cz)+16)=P
Q=u+2
f9= *_i32(a,uint32(l0)+4)
if uint32(f9)<=uint32(Q){goto ak
}
cB=cz
cC=P
al:gd=4
*_u8(a,uint32(cB+cC)+20)=uint8(gd)
cD= *_i32(a,uint32(l0))
*_i32(a,uint32(cD)+16)=Q
aC=u+3
ge= *_i32(a,uint32(l0)+4)
if uint32(ge)<=uint32(aC){goto am
}
cF=cD
cG=Q
an:gi=0
*_u8(a,uint32(cG+cF)+20)=uint8(gi)
gj= *_i32(a,uint32(l0))
*_i32(a,uint32(gj)+16)=aC
Fn4892(m,l0,r)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
goto b
K:ff= *_i32(a,uint32(d))
fg=int32(*_u8(a,uint32(ff)+16))
switch fg-7{case 0:goto ao
case 1:default:goto e
}
av= *_i32(a,uint32(l0))
if av==0{goto ap
}
cb= *_i32(a,uint32(av)+16)
aw=cb+1
fD= *_i32(a,uint32(l0)+4)
if uint32(aw)<uint32(fD){cd=cb
ce=av
t=aw
goto aq
}
ax=aw
ar:fE=Fn13743(m,l0,ax,0)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
cc= *_i32(a,uint32(l0))
fG= *_i32(a,uint32(cc)+16)
cd=fG
ce=cc
t=ax
aq:fH=130
*_u8(a,uint32(cd+ce)+20)=uint8(fH)
cf= *_i32(a,uint32(l0))
*_i32(a,uint32(cf)+16)=t
N=t+1
fI= *_i32(a,uint32(l0)+4)
if uint32(fI)<=uint32(N){goto as
}
ch=cf
ci=t
at:fM=192
*_u8(a,uint32(ch+ci)+20)=uint8(fM)
cj= *_i32(a,uint32(l0))
*_i32(a,uint32(cj)+16)=N
O=t+2
fN= *_i32(a,uint32(l0)+4)
if uint32(fN)<=uint32(O){goto au
}
cl=cj
cm=N
av:fR=5
*_u8(a,uint32(cl+cm)+20)=uint8(fR)
cn= *_i32(a,uint32(l0))
*_i32(a,uint32(cn)+16)=O
ay=t+3
fS= *_i32(a,uint32(l0)+4)
if uint32(fS)<=uint32(ay){goto aw
}
cp=cn
cq=O
ax:fW=0
*_u8(a,uint32(cq+cp)+20)=uint8(fW)
fX= *_i32(a,uint32(l0))
*_i32(a,uint32(fX)+16)=ay
Fn4892(m,l0,r)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
goto b
ao:ar= *_i32(a,uint32(l0))
if ar==0{goto ay
}
bV= *_i32(a,uint32(ar)+16)
as=bV+1
fh= *_i32(a,uint32(l0)+4)
if uint32(as)<uint32(fh){bX=bV
bY=ar
s=as
goto az
}
at=as
aA:fi=Fn13743(m,l0,at,0)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
bW= *_i32(a,uint32(l0))
fk= *_i32(a,uint32(bW)+16)
bX=fk
bY=bW
s=at
az:fl=130
*_u8(a,uint32(bX+bY)+20)=uint8(fl)
bZ= *_i32(a,uint32(l0))
*_i32(a,uint32(bZ)+16)=s
K=s+1
fm= *_i32(a,uint32(l0)+4)
if uint32(fm)<=uint32(K){goto aB
}
b1=bZ
b2=s
aC:fq=192
*_u8(a,uint32(b1+b2)+20)=uint8(fq)
b3= *_i32(a,uint32(l0))
*_i32(a,uint32(b3)+16)=K
L=s+2
fr= *_i32(a,uint32(l0)+4)
if uint32(fr)<=uint32(L){goto aD
}
b5=b3
b6=K
aE:fv=2
*_u8(a,uint32(b5+b6)+20)=uint8(fv)
b7= *_i32(a,uint32(l0))
*_i32(a,uint32(b7)+16)=L
au=s+3
fw= *_i32(a,uint32(l0)+4)
if uint32(fw)<=uint32(au){goto aF
}
b9=b7
ca=L
aG:fA=0
*_u8(a,uint32(ca+b9)+20)=uint8(fA)
fB= *_i32(a,uint32(l0))
*_i32(a,uint32(fB)+16)=au
Fn4892(m,l0,r)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
goto b
ay:at=1
goto aA
aB:fn=Fn13743(m,l0,K,0)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
b0= *_i32(a,uint32(l0))
fp= *_i32(a,uint32(b0)+16)
b1=b0
b2=fp
goto aC
aD:fs=Fn13743(m,l0,L,0)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
b4= *_i32(a,uint32(l0))
fu= *_i32(a,uint32(b4)+16)
b5=b4
b6=fu
goto aE
aF:fx=Fn13743(m,l0,au,0)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
b8= *_i32(a,uint32(l0))
fz= *_i32(a,uint32(b8)+16)
b9=b8
ca=fz
goto aG
ap:ax=1
goto ar
as:fJ=Fn13743(m,l0,N,0)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
cg= *_i32(a,uint32(l0))
fL= *_i32(a,uint32(cg)+16)
ch=cg
ci=fL
goto at
au:fO=Fn13743(m,l0,O,0)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
ck= *_i32(a,uint32(l0))
fQ= *_i32(a,uint32(ck)+16)
cl=ck
cm=fQ
goto av
aw:fT=Fn13743(m,l0,ay,0)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
co= *_i32(a,uint32(l0))
fV= *_i32(a,uint32(co)+16)
cp=co
cq=fV
goto ax
af:aB=1
goto ah
ai:f5=Fn13743(m,l0,P,0)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
cw= *_i32(a,uint32(l0))
f7= *_i32(a,uint32(cw)+16)
cx=cw
cy=f7
goto aj
ak:ga=Fn13743(m,l0,Q,0)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
cA= *_i32(a,uint32(l0))
gc= *_i32(a,uint32(cA)+16)
cB=cA
cC=gc
goto al
am:gf=Fn13743(m,l0,aC,0)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
cE= *_i32(a,uint32(l0))
gh= *_i32(a,uint32(cE)+16)
cF=cE
cG=gh
goto an
U:if aD==10{goto aH
}
i=d
aI:dc= *_i32(a,uint32(i))
S= *_i32(a,uint32(dc)+16)
aU= *(*int32)(unsafe.Add(a,_consts[2]))
if S==aU{goto aJ
}
B= *_i32(a,uint32(S)+4)
g5=int32(*_u8(a,uint32(B)+4))
if g5&64!=0{c=B
goto k
}
g6= *_i32(a,uint32(B))
*_i32(a,uint32(B))=g6+1
c=B
k:w= *_i32(a,uint32(i))
h= *_i32(a,uint32(w)+16)
if h==0{goto q
}
de= *_i32(a,uint32(h)+16)
if de&536870912!=0{goto aK
}
if de&268435456!=0{goto aL
}
dv= *_i32(a,uint32(h)+272)
if dv!=0{goto aM
}
dz= *_i32(a,uint32(h)+304)
if dz==0{goto q
}
*_i32(a,uint32(b)+64)=0
hT=m.T0[dz].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,b- -64,b+96,l2)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
if hT!=0{goto r
}
hV= *(*int32)(unsafe.Add(a,_consts[3]))
if hV!=0{goto r
}
Fn4896(m,l0,2)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
Fn4895(m,l0)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
Fn4892(m,l0,3)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
dA= *_i32(a,uint32(h)+4)
hZ= *_i32(a,uint32(dA)+16)
Fn4893(m,l0,dA+20,hZ)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
h1= *_i32(a,uint32(b)+96)
Fn4897(m,l0,h1)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
h3= *_i32(a,uint32(b)+64)
W= *_i32(a,uint32(b)+96)
a0= *_i32(a,uint32(l0))
if a0!=0{goto aN
}
a2=W
aO:h5=Fn13743(m,l0,a2,0)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
dC= *_i32(a,uint32(l0))
h7= *_i32(a,uint32(dC)+16)
dD=h7
dE=a2
dF=dC
aP:if W!=0{goto aQ
}
aR:h8= *_i32(a,uint32(l0))
*_i32(a,uint32(h8)+16)=dE
aS:dG= *_i32(a,uint32(b)+64)
if dG!=0{goto aT
}
aU:ib=int32(*_u8(a,uint32(c)+4))
if ib&64!=0{goto b
}
ic= *_i32(a,uint32(c))
dH=ic-1
*_i32(a,uint32(c))=dH
if dH!=0{goto b
}
Fn11415(m,c)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
goto b
T:R=0
Fn4894(m,l0,d,l2,R,R,R,R)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
goto b
S:db= *_i32(a,uint32(z))
gW= *_i32(a,uint32(db)+16)
Fn4893(m,l0,db+20,gW)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
goto b
R:gJ=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if gJ==1{goto aV
}
k= *_i64(a,uint32(z))
aR= *_i32(a,uint32(l0))
if aR==0{goto aW
}
c5= *_i32(a,uint32(aR)+16)
aS=c5+9
gQ= *_i32(a,uint32(l0)+4)
if uint32(aS)<uint32(gQ){c7=c5
c8=aS
c9=aR
goto aX
}
aT=aS
aY:gR=Fn13743(m,l0,aT,0)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
c6= *_i32(a,uint32(l0))
gT= *_i32(a,uint32(c6)+16)
c7=gT
c8=aT
c9=c6
aX:da=c7+c9
gU=203
*_u8(a,uint32(da)+20)=uint8(gU)
bA=56
bB=65280
bC=40
bD=16711680
bE=24
bF=4278190080
bG=8
*_i64(a,uint32(da)+21)=k<<(uint(bA)%64)|k&bB<<(uint(bC)%64)|(k&bD<<(uint(bE)%64)|k&bF<<(uint(bG)%64))|(int64(uint64(k)>>(uint(bG)%64))&bF|int64(uint64(k)>>(uint(bE)%64))&bD|(int64(uint64(k)>>(uint(bC)%64))&bB|int64(uint64(k)>>(uint(bA)%64))))
gV= *_i32(a,uint32(l0))
*_i32(a,uint32(gV)+16)=c8
goto b
Q:eG= *_i64(a,uint32(z))
Fn4892(m,l0,eG)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
goto b
O:aK= *_i32(a,uint32(l0))
if aK==0{goto aZ
}
cT= *_i32(a,uint32(aK)+16)
aL=cT+1
gC= *_i32(a,uint32(l0)+4)
if uint32(aL)<uint32(gC){cV=cT
cW=aL
cX=aK
goto a0
}
aM=aL
a1:gD=Fn13743(m,l0,aM,0)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
cU= *_i32(a,uint32(l0))
gF= *_i32(a,uint32(cU)+16)
cV=gF
cW=aM
cX=cU
a0:gG=194
*_u8(a,uint32(cV+cX)+20)=uint8(gG)
gH= *_i32(a,uint32(l0))
*_i32(a,uint32(gH)+16)=cW
goto b
P:aH= *_i32(a,uint32(l0))
if aH==0{goto a2
}
cO= *_i32(a,uint32(aH)+16)
aI=cO+1
gw= *_i32(a,uint32(l0)+4)
if uint32(aI)<uint32(gw){cQ=cO
cR=aI
cS=aH
goto a3
}
aJ=aI
a4:gx=Fn13743(m,l0,aJ,0)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
cP= *_i32(a,uint32(l0))
gz= *_i32(a,uint32(cP)+16)
cQ=gz
cR=aJ
cS=cP
a3:gA=195
*_u8(a,uint32(cQ+cS)+20)=uint8(gA)
gB= *_i32(a,uint32(l0))
*_i32(a,uint32(gB)+16)=cR
goto b
N:aE= *_i32(a,uint32(l0))
if aE==0{goto a5
}
cJ= *_i32(a,uint32(aE)+16)
aF=cJ+1
gq= *_i32(a,uint32(l0)+4)
if uint32(aF)<uint32(gq){cL=cJ
cM=aF
cN=aE
goto a6
}
aG=aF
a7:gr=Fn13743(m,l0,aG,0)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
cK= *_i32(a,uint32(l0))
gt= *_i32(a,uint32(cK)+16)
cL=gt
cM=aG
cN=cK
a6:gu=192
*_u8(a,uint32(cL+cN)+20)=uint8(gu)
gv= *_i32(a,uint32(l0))
*_i32(a,uint32(gv)+16)=cM
goto b
L:cH= *_i32(a,uint32(d))
gp=int32(*_u8(a,uint32(cH)+16))
z=cH+8
cI=gp
goto M
a5:aG=1
goto a7
a2:aJ=1
goto a4
aZ:aM=1
goto a1
aV:jY= *_f64(a,uint32(z))
aN= *_i32(a,uint32(l0))
if aN!=0{goto a8
}
aP=5
a9:gL=Fn13743(m,l0,aP,0)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
cZ= *_i32(a,uint32(l0))
gN= *_i32(a,uint32(cZ)+16)
c0=gN
c1=cZ
c2=aP
ba:c3=c0+c1
gO=202
*_u8(a,uint32(c3)+20)=uint8(gO)
aQ=base.I32_reinterpret_f32(base.F32_demote_f64(jY))
c4=8
*_i32(a,uint32(c3)+21)=int32(uint32((aQ^base.I32_rotr(aQ,int32(16)))&-16711936)>>(uint(c4)%32))^base.I32_rotr(aQ,c4)
gP= *_i32(a,uint32(l0))
*_i32(a,uint32(gP)+16)=c2
goto b
a8:cY= *_i32(a,uint32(aN)+16)
aO=cY+5
gK= *_i32(a,uint32(l0)+4)
if uint32(aO)<uint32(gK){c0=cY
c1=aN
c2=aO
goto ba
}
aP=aO
goto a9
aW:aT=9
goto aY
aH:gZ= *_i32(a,uint32(d))
i=gZ+8
goto aI
aJ:T=0
dd= *_i32(a,uint32(dc)+24)
if dd==T{v=T
goto f
}
aV=Fn13251(m,dd,8940735,27)
a=m.M
if aV==0{v=T
goto f
}
g0=int32(*_u8(a,uint32(aV)+8))
if g0!=6{v=T
goto f
}
A= *_i32(a,uint32(aV))
g1=int32(*_u8(a,uint32(A)+4))
if g1&64!=0{v=A
goto f
}
g2= *_i32(a,uint32(A))
*_i32(a,uint32(A))=g2+1
v=A
f:if v!=0{c=v
goto k
}
l=Fn11439(m)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
*_i32(a,uint32(l)+16)=22
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
g4=0
*_u8(a,uint32(l)+42)=uint8(g4)
eH= *(*int64)(unsafe.Add(a,_consts[5]))
*_i64(a,uint32(l)+20)=eH
eI= *(*int64)(unsafe.Add(a,_consts[6]))
*_i64(a,uint32(l)+28)=eI
eJ= *(*int64)(unsafe.Add(a,_consts[7]))
*_i64(a,uint32(l)+34)=eJ
c=l
goto k
c:Fn11415(m,c)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
goto b
q:e=Fn11437(m)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
*_i32(a,uint32(e)+16)=7
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
ig=0
*_u8(a,uint32(e)+27)=uint8(ig)
ih= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(e)+20)=ih
ii= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(e)+23)=ii
*_i32(a,uint32(b)+104)=262
*_i32(a,uint32(b)+96)=e
ij=base.B2i32(S==aU)
if S==aU{goto g
}
if h==0{goto g
}
dI=h+48
bH= *_i64(a,uint32(e)+8)
if bH==0{goto bb
}
ah=bH
bc:a3= *_i32(a,uint32(dI)+16)
ik= *_i32(a,uint32(dI)+12)
dJ= *_i32(a,uint32(a3+(ik|base.I32_wrap_i64(ah))<<2))
if dJ== -1{goto bd
}
a4=dJ+a3
dK= *_i32(a,uint32(a4)+24)
if dK==e{a6=a4
goto s
}
X=a4
Y=dK
be:eM= *_i64(a,uint32(X)+16)
if eM!=ah{goto l
}
if Y==0{goto l
}
dL= *_i32(a,uint32(Y)+16)
il= *_i32(a,uint32(e)+16)
if dL!=il{goto l
}
im=Fn37983(m,Y+20,e+20,dL)
a=m.M
if im==0{a6=X
goto s
}
l:dM= *_i32(a,uint32(X)+12)
if dM== -1{goto bf
}
a5=dM+a3
dN= *_i32(a,uint32(a5)+24)
if dN!=e{X=a5
Y=dN
goto be
}
a6=a5
s:a7=a6
t:if a7==0{goto g
}
dO=0
in=Fn12020(m,i,b+96,b- -64,dO,dO)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
if in!=0{goto g
}
ip= *(*int32)(unsafe.Add(a,_consts[3]))
if ip!=0{goto bg
}
iu=int32(*_u8(a,uint32(b)+72))
if iu==7{goto bh
}
jD=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if jD==1{goto bi
}
bj:Fn4895(m,l0)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
bk:Fn13803(m,b- -64)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
Fn13803(m,b+96)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
jI=int32(*_u8(a,uint32(c)+4))
if jI&64!=0{goto b
}
jJ= *_i32(a,uint32(c))
ey=jJ-1
*_i32(a,uint32(c))=ey
if ey==0{goto c
}
goto b
aK:Fn4895(m,l0)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
g8= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b)+48)=g8+20
g9=Fn11991(m,0,0,9024310,b+48)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
hb=int32(*_u8(a,uint32(c)+4))
if hb&64!=0{goto b
}
hc= *_i32(a,uint32(c))
df=hc-1
*_i32(a,uint32(c))=df
if df==0{goto c
}
goto b
aL:aW= *_i32(a,uint32(l0))
if aW==0{goto bl
}
dg= *_i32(a,uint32(aW)+16)
aX=dg+1
hd= *_i32(a,uint32(l0)+4)
if uint32(aX)<uint32(hd){di=aW
dj=dg
C=aX
goto bm
}
aY=aX
bn:he=Fn13743(m,l0,aY,0)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
dh= *_i32(a,uint32(l0))
hg= *_i32(a,uint32(dh)+16)
di=dh
dj=hg
C=aY
bm:hh=130
*_u8(a,uint32(di+dj)+20)=uint8(hh)
dk= *_i32(a,uint32(l0))
*_i32(a,uint32(dk)+16)=C
U=C+1
hi= *_i32(a,uint32(l0)+4)
if uint32(hi)<=uint32(U){goto bo
}
dm=dk
dn=C
bp:hm=192
*_u8(a,uint32(dm+dn)+20)=uint8(hm)
do= *_i32(a,uint32(l0))
*_i32(a,uint32(do)+16)=U
aZ=C+2
hn= *_i32(a,uint32(l0)+4)
if uint32(hn)<=uint32(aZ){goto bq
}
dq=do
dr=U
br:hr=6
*_u8(a,uint32(dr+dq)+20)=uint8(hr)
hs= *_i32(a,uint32(l0))
*_i32(a,uint32(hs)+16)=aZ
ds= *_i32(a,uint32(h)+4)
ht= *_i32(a,uint32(ds)+16)
Fn4893(m,l0,ds+20,ht)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
dt= *_i32(a,uint32(w)+32)
hv= *_i32(a,uint32(dt)+16)
Fn4893(m,l0,dt+20,hv)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
hx=int32(*_u8(a,uint32(c)+4))
if hx&64!=0{goto b
}
hy= *_i32(a,uint32(c))
du=hy-1
*_i32(a,uint32(c))=du
if du==0{goto c
}
goto b
bl:aY=1
goto bn
bo:hj=Fn13743(m,l0,U,0)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
dl= *_i32(a,uint32(l0))
hl= *_i32(a,uint32(dl)+16)
dm=dl
dn=hl
goto bp
bq:ho=Fn13743(m,l0,aZ,0)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
dp= *_i32(a,uint32(l0))
hq= *_i32(a,uint32(dp)+16)
dq=dp
dr=hq
goto br
aM: *_i32(a,uint32(b)+96)=w
hz= *_i32(a,uint32(i)+4)
dw= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+104)=dw
*_i32(a,uint32(b)+100)=hz
if dw&65280!=0{goto bs
}
bt:V=0
Fn12023(m,dv,w,h,b- -64,V,V,V,V)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
hC= *(*int32)(unsafe.Add(a,_consts[3]))
if hC==0{goto bu
}
Fn4895(m,l0)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
u:Fn13803(m,b+96)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
Fn13803(m,b- -64)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
hQ=int32(*_u8(a,uint32(c)+4))
if hQ&64!=0{goto b
}
hR= *_i32(a,uint32(c))
dy=hR-1
*_i32(a,uint32(c))=dy
if dy!=0{goto b
}
Fn11415(m,c)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
goto b
bs:hA= *_i32(a,uint32(w))
*_i32(a,uint32(w))=hA+1
goto bt
bu:hD=int32(*_u8(a,uint32(b)+72))
if hD==7{goto bv
}
Fn4895(m,l0)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
hL= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b)+32)=hL+20
Fn13878(m,8423107,b+32)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
goto u
bv:Fn4896(m,l0,2)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
Fn4895(m,l0)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
dx= *_i32(a,uint32(h)+4)
hG= *_i32(a,uint32(dx)+16)
Fn4893(m,l0,dx+20,hG)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
Fn4895(m,l0)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
Fn4891(m,l0,b- -64,l2)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
goto u
r:Fn4895(m,l0)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
goto aS
aN:dB= *_i32(a,uint32(a0)+16)
a1=dB+W
h4= *_i32(a,uint32(l0)+4)
if uint32(a1)<uint32(h4){dD=dB
dE=a1
dF=a0
goto aP
}
a2=a1
goto aO
aQ:base.MemoryCopy(m,dD+dF+20,h3,W)
goto aR
aT:Fn11415(m,dG)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
goto aU
g:Fn13803(m,b+96)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
jL= *_i32(a,uint32(c)+16)
Fn4894(m,l0,d,l2,1,c+20,jL,ij)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
jN=int32(*_u8(a,uint32(c)+4))
if jN&64!=0{goto b
}
jO= *_i32(a,uint32(c))
ez=jO-1
*_i32(a,uint32(c))=ez
if ez!=0{goto b
}
goto c
bb:eK=Fn13772(m,e)
a=m.M
eL= *_i64(a,uint32(e)+8)
ah=eL
goto bc
bd:a7=0
goto t
bf:a7=0
goto t
bg:Fn13803(m,b- -64)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
Fn13803(m,b+96)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
is=int32(*_u8(a,uint32(c)+4))
if is&64!=0{goto b
}
it= *_i32(a,uint32(c))
dP=it-1
*_i32(a,uint32(c))=dP
if dP==0{goto c
}
goto b
bh:iv= *_i32(a,uint32(c)+16)
iw=m.G0
j=iw-48
m.G0=j
dQ=b- -64
a8= *_i32(a,uint32(dQ))
ix=int32(*_u8(a,uint32(dQ)+8))
if ix!=7{goto bw
}
D=a8
bx:dR= *_i32(a,uint32(D)+24)
if dR==0{goto m
}
dS=1
Fn4896(m,l0,dR+dS)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
a9= *_i32(a,uint32(l0))
if a9!=0{goto by
}
bb=dS
bz:iE=Fn13743(m,l0,bb,0)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
dU= *_i32(a,uint32(l0))
iG= *_i32(a,uint32(dU)+16)
dV=bb
dW=dU
dX=iG
bA:iH=192
*_u8(a,uint32(dW+dX)+20)=uint8(iH)
iI= *_i32(a,uint32(l0))
*_i32(a,uint32(iI)+16)=dV
Fn4893(m,l0,c+20,iv)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
dY= *_i32(a,uint32(D)+20)
if dY==0{goto m
}
iK= *_i32(a,uint32(D)+16)
p=iK
dZ=dY
bB:iL=int32(*_u8(a,uint32(D)+8))
if iL&4!=0{goto bC
}
d0=p+32
bD:bc=int32(*_u8(a,uint32(p)+8))
if bc==0{goto h
}
iM= *(*int32)(unsafe.Add(a,_consts[3]))
if iM!=0{goto m
}
switch bc-6{case 0:n=p
goto v
default:d2=p
d3=bc
case 4:goto bE
}
bF:if d3&255==6{n=d2
goto v
}
iO=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if iO!=1{goto h
}
*_i32(a,uint32(j)+16)=8547747
Fn13870(m,8,8872675,j+16)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
h:ex=dZ-1
if ex!=0{p=d0
dZ=ex
goto bB
}
m:m.G0=j+48
goto bk
bw:iy= *_i32(a,uint32(a8)+20)
iz= *_i32(a,uint32(iy)+56)
iA=m.T0[iz].(func(*base.Module,int32)int32)(m,a8)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
D=iA
goto bx
by:dT= *_i32(a,uint32(a9)+16)
ba=dT+1
iD= *_i32(a,uint32(l0)+4)
if uint32(ba)<uint32(iD){dV=ba
dW=a9
dX=dT
goto bA
}
bb=ba
goto bz
bC:d0=p+16
goto bD
v:d4= *_i32(a,uint32(i))
iQ= *_i32(a,uint32(d4)+20)
iR= *_i32(a,uint32(iQ)+56)
d5=m.T0[iR].(func(*base.Module,int32)int32)(m,d4)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
q= *_i32(a,uint32(n))
bI= *_i64(a,uint32(q)+8)
if bI==0{goto bG
}
ai=bI
bH:bd= *_i32(a,uint32(d5)+16)
iT= *_i32(a,uint32(d5)+12)
d6= *_i32(a,uint32(bd+(iT|base.I32_wrap_i64(ai))<<2))
if d6== -1{goto bI
}
be=d6+bd
d7= *_i32(a,uint32(be)+24)
if d7==q{bg=be
goto w
}
Z=be
aa=d7
bJ:eP= *_i64(a,uint32(Z)+16)
if eP!=ai{goto n
}
if aa==0{goto n
}
d8= *_i32(a,uint32(aa)+16)
iU= *_i32(a,uint32(q)+16)
if d8!=iU{goto n
}
iV=Fn37983(m,aa+20,q+20,d8)
a=m.M
if iV==0{bg=Z
goto w
}
n:d9= *_i32(a,uint32(Z)+12)
if d9== -1{goto bK
}
bf=d9+bd
ea= *_i32(a,uint32(bf)+24)
if ea!=q{Z=bf
aa=ea
goto bJ
}
bg=bf
w:ab=bg
x:if ab!=0{goto bL
}
*_i32(a,uint32(j)+40)=1
iZ= *_i32(a,uint32(i))
o= *_i32(a,uint32(iZ)+16)
if o!=0{goto bM
}
ew= *_i32(a,uint32(n))
jA= *_i32(a,uint32(ew)+16)
Fn4893(m,l0,ew+20,jA)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
x=j+32
d:Fn4891(m,l0,x,l2)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
goto h
bE:d1= *_i32(a,uint32(p))
iN=int32(*_u8(a,uint32(d1)+16))
d2=d1+8
d3=iN
goto bF
bG:eN=Fn13772(m,q)
a=m.M
eO= *_i64(a,uint32(q)+8)
ai=eO
goto bH
bI:ab=0
goto x
bK:ab=0
goto x
bL:eb= *_i32(a,uint32(n))
iW= *_i32(a,uint32(eb)+16)
Fn4893(m,l0,eb+20,iW)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
Fn4891(m,l0,ab,l2)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
goto h
bM:ec= *_i32(a,uint32(o)+4)
ed=20
i0= *_i32(a,uint32(ec)+16)
ee= *_i32(a,uint32(n))
i1= *_i32(a,uint32(ee)+16)
i2=int32(*_u8(a,uint32(o)))
f=Fn11836(m,ec+ed,i0,ee+ed,i1,i2&1)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
ef= *_i32(a,uint32(i))
i4= *_i32(a,uint32(ef)+20)
i5= *_i32(a,uint32(i4)+56)
eg=m.T0[i5].(func(*base.Module,int32)int32)(m,ef)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
bJ= *_i64(a,uint32(f)+8)
if bJ==0{goto bN
}
aj=bJ
bO:bh= *_i32(a,uint32(eg)+16)
i7= *_i32(a,uint32(eg)+12)
eh= *_i32(a,uint32(bh+(i7|base.I32_wrap_i64(aj))<<2))
if eh== -1{goto bP
}
bi=eh+bh
ei= *_i32(a,uint32(bi)+24)
if ei==f{bk=bi
goto y
}
ac=bi
ad=ei
bQ:eS= *_i64(a,uint32(ac)+16)
if eS!=aj{goto o
}
if ad==0{goto o
}
ej= *_i32(a,uint32(ad)+16)
i8= *_i32(a,uint32(f)+16)
if ej!=i8{goto o
}
i9=Fn37983(m,ad+20,f+20,ej)
a=m.M
if i9==0{bk=ac
goto y
}
o:ek= *_i32(a,uint32(ac)+12)
if ek== -1{goto bR
}
bj=ek+bh
el= *_i32(a,uint32(bj)+24)
if el!=f{ac=bj
ad=el
goto bQ
}
bk=bj
y:E=bk
z:if E!=0{goto bS
}
je=int32(*_u8(a,uint32(o)))
if je&1!=0{goto bT
}
Fn11415(m,f)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
bU:em=1
en= *_i32(a,uint32(n))
jg= *_i32(a,uint32(en)+16)
jh=int32(*_u8(a,uint32(o)))
g=Fn11836(m,9511338,em,en+20,jg,jh&em)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
eo= *_i32(a,uint32(i))
jj= *_i32(a,uint32(eo)+20)
jk= *_i32(a,uint32(jj)+56)
ep=m.T0[jk].(func(*base.Module,int32)int32)(m,eo)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
bK= *_i64(a,uint32(g)+8)
if bK==0{goto bV
}
ak=bK
bW:bl= *_i32(a,uint32(ep)+16)
jm= *_i32(a,uint32(ep)+12)
eq= *_i32(a,uint32(bl+(jm|base.I32_wrap_i64(ak))<<2))
if eq== -1{goto bX
}
bm=eq+bl
er= *_i32(a,uint32(bm)+24)
if er==g{bo=bm
goto A
}
ae=bm
af=er
bY:eV= *_i64(a,uint32(ae)+16)
if eV!=ak{goto p
}
if af==0{goto p
}
es= *_i32(a,uint32(af)+16)
jn= *_i32(a,uint32(g)+16)
if es!=jn{goto p
}
jo=Fn37983(m,af+20,g+20,es)
a=m.M
if jo==0{bo=ae
goto A
}
p:et= *_i32(a,uint32(ae)+12)
if et== -1{goto bZ
}
bn=et+bl
eu= *_i32(a,uint32(bn)+24)
if eu!=g{ae=bn
af=eu
goto bY
}
bo=bn
A:F=bo
B:if F!=0{goto b0
}
jt=int32(*_u8(a,uint32(o)))
if jt&1!=0{goto b1
}
Fn11415(m,g)
a=m.M
ju=m.ExcPending
if ju!=0{goto a
}
b2:jv=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if jv==1{goto b3
}
b4:ev= *_i32(a,uint32(n))
jy= *_i32(a,uint32(ev)+16)
Fn4893(m,l0,ev+20,jy)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
x=j+32
goto d
bN:eQ=Fn13772(m,f)
a=m.M
eR= *_i64(a,uint32(f)+8)
aj=eR
goto bO
bP:E=0
goto z
bR:E=0
goto z
bS:ja= *_i32(a,uint32(f)+16)
Fn4893(m,l0,f+20,ja)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
jc=int32(*_u8(a,uint32(o)))
if jc&1!=0{goto b5
}
Fn11415(m,f)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
x=E
goto d
b5:Fn38023(m,f)
a=m.M
x=E
goto d
bT:Fn38023(m,f)
a=m.M
goto bU
bV:eT=Fn13772(m,g)
a=m.M
eU= *_i64(a,uint32(g)+8)
ak=eU
goto bW
bX:F=0
goto B
bZ:F=0
goto B
b0:jp= *_i32(a,uint32(g)+16)
Fn4893(m,l0,g+20,jp)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
jr=int32(*_u8(a,uint32(o)))
if jr&1!=0{goto b6
}
Fn11415(m,g)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
x=F
goto d
b6:Fn38023(m,g)
a=m.M
x=F
goto d
b1:Fn38023(m,g)
a=m.M
goto b2
b3:jw= *_i32(a,uint32(n))
*_i32(a,uint32(j))=8547747
*_i32(a,uint32(j)+4)=jw+20
Fn13870(m,8,8456226,j)
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
goto b4
bi: *_i32(a,uint32(b)+16)=8520237
Fn13870(m,8,8872675,b+16)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
goto bj
V: *_i32(a,uint32(b))=8800455
Fn13870(m,2,8793567,b)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
goto W
X:eB= *_i32(a,uint32(bp)+16)
bq=eB+1
jS= *_i32(a,uint32(l0)+4)
if uint32(bq)<uint32(jS){eD=eB
eE=bp
eF=bq
goto Z
}
br=bq
goto Y
}
func Fn4894(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var x,ck,l,y,cl,z,p,ax,ay,az,cm,cn,co,cp,cq,aA int32
var aB,b,aC,aD,A,cr,aE,cs,ct,aF,B,C,c,aG,cu,cv int32
var cw,D,aH,E,cx,F,cy,cz,aI,cA,aJ,q,aK,cB,aL,r int32
var cC,cD,cE,aM,cF,aN,aO,cG,aP,aQ,cH,G,cI,H,aR,I int32
var cJ,J,cK,cL,aS,cM,aT,aU,aV,cN,cO,cP,K,aW,L,cQ int32
var N,cR,cS,aX,cT,aY,aZ,a0,cU,cV,cW,a1,cX,O,a2,P int32
var cY,Q,cZ,c0,a3,c1,a4,s,a5,c2,a6,a7,R,c3,c4,c5 int32
var a8,c6,a9,ba,c7,c8,h,bb,c9,S,da,T,bc,db,bd,be int32
var bf,dc,n,bg,dd,de,bh,bi,df,U,bj,V,dg,W,dh,di int32
var bk,dj,bl,bm,bn,bo,dk,X,bp,Y,dl,Z,dm,dn,bq,do int32
var br,bs,bt,bu,dp,bv,aa,bw,ab,dq,ac,dr,ds,bx,dt,by int32
var bz,bA,bB,du,ad,dv,dw,t,ae,bC,dx,dy,bD,dz,bE,dA int32
var bF,bG,u,dB,bH,af,e,dC,dD,ag,bI,ah,dE,ai,dF,dG int32
var bJ,dH,bK,bL,bM,dI,dJ,dK,bN,bO,dL,i,bP,bQ,bR,dM int32
var dN,aj,bS,ak,dO,al,dP,dQ,bT,dR,bU,bV,bW,dS,dT,dU int32
var dV,dW,dX,bX,dY,am,bY,dZ,an,bZ,b0,d,o,d0,b1,b2 int32
var d1,d2,f,g,ao,ap,d3,d4,d5,b3,d6,d7,d8,b4,b5,d9 int32
var j,b6,b7,b8,ea,eb,aq,b9,ar,ec,as,ed,ee,ca,ef,cb int32
var cc,cd,eg,eh,ei,ej,ek,el,ce,em,cf,at,en int32
var au,av,v,cg,w,eo,ch,k,ep,eq,ci,cj,aw int64
_,_,_,_,_,_,_,_,_,_,_,_=cy,cD,cK,cR,cZ,c4,dh,dm,dr,dF,dP,ed
x=0
au=0
ck=m.G0
l=ck-16
m.G0=l
y=int32(*_u8(a,uint32(l1)+8))
if y==10{goto t
}
z=l1
u:p= *_i32(a,uint32(z))
if l3!=0{goto v
}
b=p
aC=x
w:if b!=0{goto x
}
C=x
y:c=C-l6&base.B2i32(C!=0)
if l3!=0{goto z
}
if c==0{goto A
}
if y!=10{goto i
}
cW=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if cW&1==0{goto i
}
a1=1
Fn4896(m,l0,c+a1)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
O= *_i32(a,uint32(l0))
if O!=0{goto B
}
Q=a1
C:cZ=Fn13743(m,l0,Q,0)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
a3= *_i32(a,uint32(l0))
c1= *_i32(a,uint32(a3)+16)
a4=c1
s=Q
a5=a3
D:c2=192
*_u8(a,uint32(a4+a5)+20)=uint8(c2)
a6= *_i32(a,uint32(l0))
*_i32(a,uint32(a6)+16)=s
a7=1
R=s+a7
c3= *_i32(a,uint32(l0)+4)
if uint32(c3)<=uint32(R){goto E
}
a9=a6
ba=s
F:c7=1
*_u8(a,uint32(ba+a9)+20)=uint8(c7)
c8= *_i32(a,uint32(l0))
*_i32(a,uint32(c8)+16)=R
am=a7
G:bY= *_i32(a,uint32(b)+20)
if bY==0{goto c
}
dZ= *_i32(a,uint32(b)+16)
an=0
bZ=an
b0=bY
d=dZ
o=an
H:d0=int32(*_u8(a,uint32(b)+8))
if d0&4!=0{goto I
}
b1=d+32
b2= *_i32(a,uint32(d)+24)
cj= *_i64(a,uint32(d)+16)
d1=int32(*_u8(a,uint32(d)+8))
if d1!=12{f=b2
g=d
ao=b1
ap=o
aw=cj
goto j
}
d2= *_i32(a,uint32(d))
f=b2
g=d2
ao=b1
ap=o
aw=cj
j:d3=int32(*_u8(a,uint32(g)+8))
if d3==0{goto d
}
if l6==0{goto k
}
if f==0{goto k
}
d4=Fn37990(m,f+20,8940735)
a=m.M
if d4==0{goto d
}
k:d5= *(*int32)(unsafe.Add(a,_consts[3]))
if d5!=0{goto c
}
b3=0
if base.B2i32(am==an)|base.B2i32(f==b3)==b3{goto J
}
if am==0{goto l
}
Fn4892(m,l0,aw)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
l:b4=int32(*_u8(a,uint32(g)+8))
if b4==10{goto K
}
j=g
b6=b4
L:if b6&255!=7{goto m
}
b7= *_i32(a,uint32(j))
b8= *_i32(a,uint32(b7)+4)
if b8&32!=0{goto M
}
ei=int32(*_u8(a,uint32(j)+9))
if ei==0{goto m
}
*_i32(a,uint32(b7)+4)=b8|32
m:Fn4891(m,l0,g,l2)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=int32(*_u8(a,uint32(j)+8))
if ek!=7{goto d
}
el=int32(*_u8(a,uint32(j)+9))
if el==0{goto d
}
ce= *_i32(a,uint32(j))
em= *_i32(a,uint32(ce)+4)
*_i32(a,uint32(ce)+4)=em& -33
d:cf=b0-1
if cf!=0{bZ=f
b0=cf
d=ao
o=ap
goto H
}
c:at=0
if base.B2i32(aC==at)|base.B2i32(b==at)==at{goto N
}
n:m.G0=l+16
return
t:cl= *_i32(a,uint32(l1))
z=cl+8
goto u
v:ax= *_i32(a,uint32(p)+20)
ay= *_i32(a,uint32(ax)+100)
if ay!=0{goto O
}
co= *_i32(a,uint32(ax)+56)
cp=m.T0[co].(func(*base.Module,int32)int32)(m,p)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
aA=x
aB=cp
P:b=aB
aC=aA
goto w
O:az=1
cm=m.T0[ay].(func(*base.Module,int32,int32)int32)(m,p,az)
a=m.M
cn=m.ExcPending
if cn==0{aA=az
aB=cm
goto P
}
a:return
x:aD= *_i32(a,uint32(b)+8)
if aD&32!=0{goto Q
}
aE=28089216
if aE==b{goto R
}
ct= *_i32(a,uint32(b)+24)
aF=ct
S:B=aF
o:C=B
goto y
Q:A=Fn13273(m,b)
a=m.M
cr= *_i32(a,uint32(b)+24)
if A!=cr{aF=A
goto S
}
*_i32(a,uint32(b)+8)=aD& -33
B=A
goto o
R:cs=Fn13273(m,aE)
a=m.M
B=cs
goto o
g:if c==0{goto c
}
if l3|t!=0{am=t
goto G
}
ae=0
k=0
T:bC=0
dx=int32(*_u8(a,uint32(b)+8))
if dx&4!=0{goto U
}
bE= *_i32(a,uint32(b)+16)
dA= *_i32(a,uint32(b)+12)
bF= *_i32(a,uint32(bE+(dA|base.I32_wrap_i64(k))<<2))
if bF== -1{af=bC
goto h
}
bG=bF
V:u=bG+bE
eq= *_i64(a,uint32(u)+16)
if eq!=k{goto p
}
dB= *_i32(a,uint32(u)+24)
if dB!=0{goto p
}
e=u
q:if e==0{goto W
}
dK= *(*int32)(unsafe.Add(a,_consts[3]))
if dK!=0{goto c
}
bN=int32(*_u8(a,uint32(e)+8))
if bN==10{goto X
}
i=e
bP=bN
Y:if bP&255!=7{goto r
}
bQ= *_i32(a,uint32(i))
bR= *_i32(a,uint32(bQ)+4)
if bR&32!=0{goto Z
}
dU=int32(*_u8(a,uint32(i)+9))
if dU==0{goto r
}
*_i32(a,uint32(bQ)+4)=bR|32
r:Fn4891(m,l0,e,l2)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW=int32(*_u8(a,uint32(i)+8))
if dW!=7{goto e
}
dX=int32(*_u8(a,uint32(i)+9))
if dX==0{goto e
}
bX= *_i32(a,uint32(i))
dY= *_i32(a,uint32(bX)+4)
*_i32(a,uint32(bX)+4)=dY& -33
e:ci=k+1
if base.I64_extend_i32_u(c)!=ci{ae=ae+1
k=ci
goto T
}
goto c
f:Fn4896(m,l0,c)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
t=1
goto g
b:if uint32(c)<=15{goto aa
}
if uint32(c)<=65535{goto ab
}
bv=8
aa= *_i32(a,uint32(l0))
if aa==0{goto ac
}
bw= *_i32(a,uint32(aa)+16)
ab=bw+5
dq= *_i32(a,uint32(l0)+4)
if uint32(ab)<uint32(dq){by=ab
bz=aa
bA=bw
goto ad
}
ac=ab
ae:dr=Fn13743(m,l0,ac,0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
bx= *_i32(a,uint32(l0))
dt= *_i32(a,uint32(bx)+16)
by=ac
bz=bx
bA=dt
ad:bB=bz+bA
*_i32(a,uint32(bB)+21)=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(bv)%32))^base.I32_rotr(c,bv)
du=221
*_u8(a,uint32(bB)+20)=uint8(du)
ad=by
s:dv= *_i32(a,uint32(l0))
*_i32(a,uint32(dv)+16)=ad
t=0
goto g
z:aG=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
cu=int32(*(*uint8)(unsafe.Add(a,_consts[10])))
if cu==0{goto af
}
if aG&1==0{goto b
}
ag:if y==10{goto ah
}
aQ=1
Fn4896(m,l0,c+aQ)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
G= *_i32(a,uint32(l0))
if G==0{J=aQ
goto ai
}
cI= *_i32(a,uint32(G)+16)
H=cI
aR=G
aj:I=H+1
cJ= *_i32(a,uint32(l0)+4)
if uint32(I)<uint32(cJ){aT=H
aU=aR
aV=I
goto ak
}
J=I
ai:cK=Fn13743(m,l0,J,0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
aS= *_i32(a,uint32(l0))
cM= *_i32(a,uint32(aS)+16)
aT=cM
aU=aS
aV=J
ak:cN=192
*_u8(a,uint32(aT+aU)+20)=uint8(cN)
cO= *_i32(a,uint32(l0))
*_i32(a,uint32(cO)+16)=aV
Fn4893(m,l0,l4,l5)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
t=1
goto g
af:if aG&1==0{goto f
}
cv=Fn37990(m,l4,8549396)
a=m.M
if cv!=0{goto ag
}
goto f
ah:Fn4896(m,l0,c+2)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
D= *_i32(a,uint32(l0))
if D==0{goto al
}
aH= *_i32(a,uint32(D)+16)
E=aH+1
cx= *_i32(a,uint32(l0)+4)
if uint32(E)<uint32(cx){aJ=D
q=E
aK=aH
goto am
}
F=E
an:cy=Fn13743(m,l0,F,0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
aI= *_i32(a,uint32(l0))
cA= *_i32(a,uint32(aI)+16)
aJ=aI
q=F
aK=cA
am:cB=192
*_u8(a,uint32(aJ+aK)+20)=uint8(cB)
aL= *_i32(a,uint32(l0))
*_i32(a,uint32(aL)+16)=q
r=q+1
cC= *_i32(a,uint32(l0)+4)
if uint32(cC)<=uint32(r){goto ao
}
aN=aL
aO=q
ap:cG=1
*_u8(a,uint32(aO+aN)+20)=uint8(cG)
aP= *_i32(a,uint32(l0))
*_i32(a,uint32(aP)+16)=r
H=r
aR=aP
goto aj
al:F=1
goto an
ao:cD=Fn13743(m,l0,r,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
aM= *_i32(a,uint32(l0))
cF= *_i32(a,uint32(aM)+16)
aN=aM
aO=cF
goto ap
A:K= *_i32(a,uint32(l0))
if K==0{goto aq
}
aW= *_i32(a,uint32(K)+16)
L=aW+1
cQ= *_i32(a,uint32(l0)+4)
if uint32(L)<uint32(cQ){aY=aW
aZ=L
a0=K
goto ar
}
N=L
as:cR=Fn13743(m,l0,N,0)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
aX= *_i32(a,uint32(l0))
cT= *_i32(a,uint32(aX)+16)
aY=cT
aZ=N
a0=aX
ar:cU=144
*_u8(a,uint32(aY+a0)+20)=uint8(cU)
cV= *_i32(a,uint32(l0))
*_i32(a,uint32(cV)+16)=aZ
goto c
aq:N=1
goto as
i:h= *_i32(a,uint32(z))
bb= *_i32(a,uint32(h)+24)
if bb==0{goto b
}
c9=int32(*_u8(a,uint32(h)+8))
if c9&4!=0{goto at
}
bf= *_i32(a,uint32(h)+20)
if bf==0{goto b
}
dc= *_i32(a,uint32(h)+16)
n=dc+24
bg=bf<<5
w=au
au:dd=int32(*_u8(a,uint32(n-16)))
if dd!=0{goto av
}
ch=w
aw:bh=32
bi=bg-bh
if bi!=0{n=n+bh
bg=bi
w=ch
goto au
}
goto b
B:a2= *_i32(a,uint32(O)+16)
P=a2+1
cY= *_i32(a,uint32(l0)+4)
if uint32(P)<uint32(cY){a4=a2
s=P
a5=O
goto D
}
Q=P
goto C
E:c4=Fn13743(m,l0,R,0)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
a8= *_i32(a,uint32(l0))
c6= *_i32(a,uint32(a8)+16)
a9=a8
ba=c6
goto F
at:S= *_i32(a,uint32(h)+20)
if S==bb{goto b
}
if S==0{goto b
}
da= *_i32(a,uint32(h)+16)
T=da+8
bc=S<<4
av=au
v=au
ax:db=int32(*_u8(a,uint32(T)))
if db!=0{goto ay
}
cg=v
az:bd=16
be=bc-bd
if be!=0{T=T+bd
bc=be
av=av+1
v=cg
goto ax
}
goto b
ay:if av!=v{goto f
}
cg=v+1
goto az
av:de= *_i32(a,uint32(n))
if de!=0{goto f
}
eo= *_i64(a,uint32(n-8))
if eo!=w{goto f
}
ch=w+1
goto aw
aa:df=c| -112
U= *_i32(a,uint32(l0))
if U==0{goto aA
}
bj= *_i32(a,uint32(U)+16)
V=bj+1
dg= *_i32(a,uint32(l0)+4)
if uint32(V)<uint32(dg){bl=V
bm=U
bn=bj
goto aB
}
W=V
aC:dh=Fn13743(m,l0,W,0)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
bk= *_i32(a,uint32(l0))
dj= *_i32(a,uint32(bk)+16)
bl=W
bm=bk
bn=dj
aB: *_u8(a,uint32(bm+bn)+20)=uint8(df)
ad=bl
goto s
aA:W=1
goto aC
ab:bo=8
dk=c<<(uint(bo)%32)|int32(uint32(c)>>(uint(bo)%32))
X= *_i32(a,uint32(l0))
if X==0{goto aD
}
bp= *_i32(a,uint32(X)+16)
Y=bp+3
dl= *_i32(a,uint32(l0)+4)
if uint32(Y)<uint32(dl){br=Y
bs=X
bt=bp
goto aE
}
Z=Y
aF:dm=Fn13743(m,l0,Z,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
bq= *_i32(a,uint32(l0))
do= *_i32(a,uint32(bq)+16)
br=Z
bs=bq
bt=do
aE:bu=bs+bt
*_u16(a,uint32(bu)+21)=uint16(dk)
dp=220
*_u8(a,uint32(bu)+20)=uint8(dp)
ad=br
goto s
aD:Z=3
goto aF
ac:ac=5
goto ae
h:e=af
goto q
U:ep=int64(*_u32(a,uint32(b)+20))
if uint64(k)<uint64(ep){goto aG
}
aH:e=0
goto q
aG:dy= *_i32(a,uint32(b)+16)
bD=dy+base.I32_wrap_i64(k)<<4
dz=int32(*_u8(a,uint32(bD)+8))
if dz!=0{af=bD
goto h
}
goto aH
aI:af=bC
goto h
p:bH= *_i32(a,uint32(u)+12)
if bH!= -1{bG=bH
goto V
}
goto aI
W:dC=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
if dC==1{goto aJ
}
aK:ag= *_i32(a,uint32(l0))
if ag==0{goto aL
}
bI= *_i32(a,uint32(ag)+16)
ah=bI+1
dE= *_i32(a,uint32(l0)+4)
if uint32(ah)<uint32(dE){bK=ah
bL=ag
bM=bI
goto aM
}
ai=ah
aN:dF=Fn13743(m,l0,ai,0)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
bJ= *_i32(a,uint32(l0))
dH= *_i32(a,uint32(bJ)+16)
bK=ai
bL=bJ
bM=dH
aM:dI=192
*_u8(a,uint32(bL+bM)+20)=uint8(dI)
dJ= *_i32(a,uint32(l0))
*_i32(a,uint32(dJ)+16)=bK
goto e
aJ: *_i32(a,uint32(l)+4)=ae
*_i32(a,uint32(l))=8422005
Fn13870(m,2,8508692,l)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
goto aK
aL:ai=1
goto aN
X:bO= *_i32(a,uint32(e))
dL=int32(*_u8(a,uint32(bO)+16))
i=bO+8
bP=dL
goto Y
Z:dM=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if dM==1{goto aO
}
aj= *_i32(a,uint32(l0))
if aj==0{goto aP
}
bS= *_i32(a,uint32(aj)+16)
ak=bS+1
dO= *_i32(a,uint32(l0)+4)
if uint32(ak)<uint32(dO){bU=ak
bV=aj
bW=bS
goto aQ
}
al=ak
aR:dP=Fn13743(m,l0,al,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
bT= *_i32(a,uint32(l0))
dR= *_i32(a,uint32(bT)+16)
bU=al
bV=bT
bW=dR
aQ:dS=192
*_u8(a,uint32(bV+bW)+20)=uint8(dS)
dT= *_i32(a,uint32(l0))
*_i32(a,uint32(dT)+16)=bU
goto e
aO:Fn4891(m,l0,e,l2)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto e
aP:al=1
goto aR
I:f=bZ
g=d
ao=d+16
ap=o+1
aw=base.I64_extend_i32_u(o)
goto j
J:d6= *_i32(a,uint32(f)+16)
Fn4893(m,l0,f+20,d6)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
goto l
K:b5= *_i32(a,uint32(g))
d9=int32(*_u8(a,uint32(b5)+16))
j=b5+8
b6=d9
goto L
M:ea=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if ea==1{goto aS
}
aq= *_i32(a,uint32(l0))
if aq==0{goto aT
}
b9= *_i32(a,uint32(aq)+16)
ar=b9+1
ec= *_i32(a,uint32(l0)+4)
if uint32(ar)<uint32(ec){cb=ar
cc=b9
cd=aq
goto aU
}
as=ar
aV:ed=Fn13743(m,l0,as,0)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
ca= *_i32(a,uint32(l0))
ef= *_i32(a,uint32(ca)+16)
cb=as
cc=ef
cd=ca
aU:eg=192
*_u8(a,uint32(cc+cd)+20)=uint8(eg)
eh= *_i32(a,uint32(l0))
*_i32(a,uint32(eh)+16)=cb
goto d
aS:Fn4891(m,l0,g,l2)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
goto d
aT:as=1
goto aV
N:Fn13315(m,b)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto n
goto n
}
func Fn11786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var cv,hr,hs,ht,b,hu,hv,at,Q,hw,hx,cw,bi,cx,bj,bk int32
var hy,cy,hz,j,cz,cA,au,bl,hA,cB,av,hB,hC,hD,hE,hF int32
var cC,hG,hH,bm,R,bn,hI,cD,bo,bp,bq,cE,cF,cG,br,cH int32
var bs,cI,g,hJ,hK,hL,hM,hN,hO,cJ,cK,bt,cL,aw,hP,hQ int32
var cM,cN,cO,hR,u,hS,cP,cQ,hT,hU,hV,cR,hW,hX,cS,cT int32
var hY,S,hZ,cU,h0,h1,h2,h3,cV,T,h4,h5,h6,cW,bu,cX int32
var cY,cZ,h7,c0,h8,v,h9,c1,ia,ib,ic,id,ie,ig,ih,c2 int32
var c3,c4,c5,bv,U,k,ax,bw,ay,p,c6,ii,ij,ik,az,il int32
var im,c7,c8,c9,bx,by,da,bz,bA,bB,bC,bD,in,db,dc,dd int32
var de,df,aA,d,dg,l,io,ip,aB,iq,ir,dh,di,dj,bE,bF int32
var dk,bG,bH,bI,bJ,bK,is,dl,dm,dn,do,dp,aC,i,it,iu int32
var h,V,aD,iv,dq,dr,ds,iw,ix,bL,dt,iy,du,dv,dw,iz int32
var iA,bM,dx,iB,dy,dz,dA,iC,iD,bN,dB,iE,dC,bO,bP,iF int32
var iG,dD,iH,e,iI,iJ,W,iK,dE,iL,dF,iM,dG,dH,dI,dJ int32
var iN,dK,iO,dL,iP,w,iQ,dM,iR,iS,iT,iU,aE,iV,X,dN int32
var iW,dO,bQ,dP,iX,iY,iZ,bR,dQ,dR,aF,i0,i1,dS,i2,dT int32
var dU,i3,x,i4,dV,dW,i5,i6,i7,dX,i8,i9,dY,dZ,ja,Y int32
var jb,d0,jc,jd,je,jf,jg,jh,ji,jj,jk,jl,jm,jn,y,jo int32
var jp,d1,d2,d3,jq,jr,bS,aG,js,d4,jt,ju,jv,d5,d6,d7 int32
var jw,jx,bT,aH,jy,d8,jz,jA,jB,d9,ea,eb,jC,jD,bU,aI int32
var jE,ec,jF,jG,jH,ed,ee,ef,jI,eg,jJ,eh,jK,z,jL,ei int32
var jM,jN,jO,jP,jQ,jR,jS,c,jT,jU,Z,aJ,jV,A,ej,jW int32
var ek,bV,el,jX,em,jY,en,jZ,eo,ep,eq,aK,j0,j1,er,j2 int32
var es,et,j3,B,j4,eu,ev,j5,j6,j7,ew,j8,j9,ex,ey,ka int32
var aa,kb,ez,kc,kd,ke,kf,aL,bW,kg,kh,ab,bX,ki,ac,kj int32
var eA,kk,eB,kl,eC,eD,eE,aM,km,kn,eF,ko,eG,eH,kp,C int32
var kq,eI,eJ,kr,ks,kt,ku,eK,kv,eL,kw,eM,eN,kx,ad,ky int32
var eO,kz,kA,kB,kC,D,aN,E,kD,eP,kE,eQ,kF,eR,eS,eT int32
var eU,kG,eV,kH,eW,kI,F,kJ,eX,kK,kL,kM,kN,kO,q,eY int32
var aO,kP,kQ,kR,eZ,kS,aP,kT,kU,e0,kV,kW,e1,G,e2,e3 int32
var kX,e4,e5,kY,ae,kZ,e6,k0,k1,k2,k3,e7,k4,e8,af,e9 int32
var fa,k5,k6,k7,bY,bZ,b0,aQ,fb,fc,k8,fd,k9,fe,la,H int32
var lb,ff,lc,ld,le,lf,fg,fh,fi,fj,fk,fl,fm,lg,fn,lh int32
var I,li,fo,lj,lk,ll,lm,ln,o,fp,f,lo,fq,lp,lq,lr int32
var fr,ls,n,r,fs,b1,lt,lu,aR,s,lv,ft,aS,b2,t,fu int32
var lw,lx,ag,b3,ly,fv,b4,fw,aT,aU,fx,lz,lA,fy,b5,fz int32
var b6,J,lB,fA,lC,fB,K,lD,b7,fC,fD,lE,aV,fE,lF,b8 int32
var lG,fF,lH,lI,fG,fH,b9,lJ,lK,aW,aX,lL,ca,lM,lN,lO int32
var lP,lQ,lR,lS,lT,lU,lV,lW,cb,lX,fI,lY,fJ,fK,lZ,fL int32
var fM,ah,fN,l4,fO,l5,l6,L,fP,l7,fQ,l8,aY,fR,fS,fT int32
var l9,ma,mb,fU,mc,md,fV,fW,me,mf,fX,fY,mg,ai,mh,fZ int32
var mi,mj,mk,ml,mm,aj,aZ,f0,f1,f2,f3,mn,f4,mo,N,mp int32
var f5,mq,mr,ms,mt,mu,f6,a0,a1,ak,mv,cc,f7,f8,mw,a2 int32
var f9,mx,cd,my,ga,mz,mA,gb,gc,ce,gd,cf,ge,gf,mB,a3 int32
var cg,a4,mC,mD,mE,mF,mG,mH,mI,mJ,mK,mL,mM,mN,ch,mO int32
var gg,mP,gh,gi,mQ,gj,gk,a5,a6,a7,gl,mR,gm,mS,al,am int32
var ci,an,gn,O,ao,a8,ap,cj,a9,mT,mU,ck,gp,gq,gr,mV int32
var ba,gs,mW,cl,mX,gt,mY,mZ,gu,gv,cm,gw,gx,m0,cn,gy int32
var gz,gA,m1,bb,co,bc,m2,m3,m4,m5,bd,be,m6,m7,m8,m9 int32
var na,nb,nc,nd,ne,gB,nf,gC,ng,gD,gE,bf,nh,ni,nj,nk int32
var cp,nl,cq,gF,nm,gG,nn,bg,gH,no,cr,np,gI,nq,nr,gJ int32
var gK,gL,aq,ns,nt,nu,nv,nw,gM,gN,nx,P,gO,gP,ny,ar int32
var gQ,nz,nA,nB,nC,nD,nE,nF,nG,nH,gR,nI,nJ,nK,nL,gS int32
var gT,gU,gV,gW,nM,gX,gY,nN,as,nO,nP,gZ,nQ,nR,nS,nT int32
var nU,nV,nW,g0,g1,nX,nY,g2,nZ,n0,n1,cs,g3,g4,g5,n2 int32
var ct,n3 int32
var g6,g7,cu,bh,g8,g9,ha,hb,hc,hd,he,hf,hg,hh,hi,hj int64
var n4,hk,hl,hm,hn,n5,n6,ho,hp,n7,n8,n9,hq int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=hw,hx,hP,ig,i0,ji,jm,ju,jA,jG,jR,j0,km,lP,mc,me
_,_,_=mG,m8,nA
cv=0
hr=m.G0
hs=m.G4
if hr-hs<65536{goto ag
}
ht=m.G0
b=ht-48
m.G0=b
hu=Fn13254(m)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=hu
at= *(*int32)(unsafe.Add(a,_consts[11]))
if at==0{goto b
}
Q= *(*int32)(unsafe.Add(a,_consts[12]))
if Q!=0{goto ah
}
ai:if l1==0{goto aj
}
c2= *_i32(a,uint32(at)+32)
if c2==0{goto b
}
c3=c2
c4=at
ak:c5=l2&2
bv=0
U=bv
k=c3
ax=bv
bw=bv
ay=c4
p=cv
al:if l3<=ax{goto am
}
c6=0
an:if c6!=0{goto b
}
ii= *_i32(a,uint32(k)+12)
if ii!=0{goto ao
}
ij= *_i32(a,uint32(k)+12)
if ij!=0{aA=k
goto k
}
ik=int32(*_u8(a,uint32(k)+24))
if ik!=8{aA=k
goto k
}
az= *_i32(a,uint32(k)+16)
il= *_i32(a,uint32(az)+16)
im= *(*int32)(unsafe.Add(a,_consts[13]))
if il!=im{aA=k
goto k
}
c7= *_i32(a,uint32(k)+32)
c8= *_i32(a,uint32(az)+136)
c9= *_i32(a,uint32(c8)+136)
if c9!=0{goto ap
}
dd=az
de=c7
aq:df= *_i32(a,uint32(dd)+48)
*_i32(a,uint32(df)+32)=de
aA=df
k:d=aA
ar:dg= *_i32(a,uint32(d)+24)
l= *_i32(a,uint32(d)+32)
if l==0{goto as
}
if dg&16777216==0{i=l
goto A
}
io= *_i32(a,uint32(l)+12)
if io!=0{aC=l
goto l
}
ip=int32(*_u8(a,uint32(l)+24))
if ip!=8{aC=l
goto l
}
aB= *_i32(a,uint32(l)+16)
iq= *_i32(a,uint32(aB)+16)
ir= *(*int32)(unsafe.Add(a,_consts[13]))
if iq!=ir{aC=l
goto l
}
dh= *_i32(a,uint32(l)+32)
di= *_i32(a,uint32(aB)+136)
dj= *_i32(a,uint32(di)+136)
if dj!=0{goto at
}
dn=aB
do=dh
au:dp= *_i32(a,uint32(dn)+48)
*_i32(a,uint32(dp)+32)=do
aC=dp
l:i=aC
A:it= *_i32(a,uint32(d)+12)
iu=int32(*_u8(a,uint32(it)))
if iu==1{goto c
}
h= *_i32(a,uint32(d))
V=int32(*_u8(a,uint32(h)+24))
if V&252!=204{goto c
}
aD=0
iv=base.B2i32(V==204)
if V==204{bO=aD
bP=aD
goto B
}
dq=int32(*_u8(a,uint32(h)+25))
dr=h+4
ds=0
if base.I32_popcnt(dq)!=1{bL=ds
goto C
}
switch base.I32_ctz(dq){case 0:goto av
case 1,2,3:goto aw
default:bL=ds
}
C:dt=bL
ax:iy=int32(*_u8(a,uint32(dt)+8))
if iy==0{goto c
}
if uint32(V)<206{bO=aD
bP=0
goto B
}
du=int32(*_u8(a,uint32(h)+26))
dv=h+8
dw=0
if base.I32_popcnt(du)!=1{bM=dw
goto D
}
switch base.I32_ctz(du){case 0:goto ay
case 1,2,3:goto az
default:bM=dw
}
D:dx=bM
aA:iB=int32(*_u8(a,uint32(dx)+8))
if iB==0{goto c
}
if V==207{goto aB
}
dC=aD
aC:bO=dC
bP=1
B:iF= *(*int32)(unsafe.Add(a,_consts[14]))
iG= *_i32(a,uint32(h)+16)
dD= *_i32(a,uint32(iF+iG<<2))
if ay!=0{goto aD
}
aE:e=Fn13254(m)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
Fn13265(m,e)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
W= *_i32(a,uint32(dD)+8)
*_i32(a,uint32(b))=W
iK=int32(*_u8(a,uint32(W)+4))
if iK&64!=0{goto aF
}
iL= *_i32(a,uint32(W))
*_i32(a,uint32(W))=iL+1
dF=262
*_i32(a,uint32(b)+8)=dF
iM= *_i32(a,uint32(b))
dG=iM
dH=dF
aG:dI= *_i32(a,uint32(e)+20)
dJ=1
*_i32(a,uint32(e)+20)=dI+dJ
iN= *(*int32)(unsafe.Add(a,_consts[15]))
dK= *_i32(a,uint32(iN)+8)
iO= *_i32(a,uint32(b)+4)
dL=dI<<5
iP= *_i32(a,uint32(e)+16)
w=dL+iP
*_i32(a,uint32(w)+8)=dH
*_i32(a,uint32(w)+4)=iO
*_i32(a,uint32(w))=dG
*_i32(a,uint32(w)+24)=dK
hb= *_i64(a,uint32(dK)+8)
*_i64(a,uint32(w)+16)=hb
iQ= *_i32(a,uint32(e)+12)
dM=(iQ|base.I32_wrap_i64(hb))<<2
iR= *_i32(a,uint32(e)+16)
iS= *_i32(a,uint32(dM+iR))
*_i32(a,uint32(w)+12)=iS
iT= *_i32(a,uint32(e)+16)
*_i32(a,uint32(iT+dM))=dL
iU= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=iU+dJ
aE= *_i32(a,uint32(d)+12)
if aE==0{goto m
}
iV=int32(*_u8(a,uint32(aE)))
if iV==1{goto m
}
X= *_i32(a,uint32(aE)+104)
dN= *_i32(a,uint32(d))
iW=int32(*_u8(a,uint32(dN)+24))
if iW==149{goto aH
}
bQ=dN+20
E: *_i32(a,uint32(b))=X
dP= *_i32(a,uint32(bQ))
iX=int32(*_u8(a,uint32(X)+4))
if iX&64==0{goto aI
}
bR=6
dQ=X
aJ:dR= *_i32(a,uint32(e)+20)
aF=1
*_i32(a,uint32(e)+20)=dR+aF
*_i32(a,uint32(b)+8)=bR
i0=28094520
i1= *(*int32)(unsafe.Add(a,_consts[15]))
dS= *_i32(a,uint32(i1))
i2= *_i32(a,uint32(b)+4)
dT=5
dU=dR<<(uint(dT)%32)
i3= *_i32(a,uint32(e)+16)
x=dU+i3
*_i32(a,uint32(x)+8)=bR
*_i32(a,uint32(x)+4)=i2
*_i32(a,uint32(x))=dQ
*_i32(a,uint32(x)+24)=dS
hc= *_i64(a,uint32(dS)+8)
*_i64(a,uint32(x)+16)=hc
i4= *_i32(a,uint32(e)+12)
dV=2
dW=(i4|base.I32_wrap_i64(hc))<<(uint(dV)%32)
i5= *_i32(a,uint32(e)+16)
i6= *_i32(a,uint32(dW+i5))
*_i32(a,uint32(x)+12)=i6
i7= *_i32(a,uint32(e)+16)
*_i32(a,uint32(i7+dW))=dU
dX= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=dX+aF
i8= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=i8+aF
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=base.I64_extend_i32_u(dP)
i9= *(*int32)(unsafe.Add(a,_consts[15]))
dY= *_i32(a,uint32(i9)+4)
dZ=dX<<(uint(dT)%32)
ja= *_i32(a,uint32(e)+16)
Y=dZ+ja
*_i64(a,uint32(Y)+4)=17179869184
*_i32(a,uint32(Y))=dP
*_i32(a,uint32(Y)+24)=dY
hd= *_i64(a,uint32(dY)+8)
*_i64(a,uint32(Y)+16)=hd
jb= *_i32(a,uint32(e)+12)
d0=(jb|base.I32_wrap_i64(hd))<<(uint(dV)%32)
jc= *_i32(a,uint32(e)+16)
jd= *_i32(a,uint32(d0+jc))
*_i32(a,uint32(Y)+12)=jd
je= *_i32(a,uint32(e)+16)
*_i32(a,uint32(je+d0))=dZ
jf= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=jf+aF
if U==0{goto m
}
jg= *(*int32)(unsafe.Add(a,_consts[15]))
jh= *_i32(a,uint32(jg))
ji=Fn13309(m,U,jh)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
jk= *(*int32)(unsafe.Add(a,_consts[15]))
jl= *_i32(a,uint32(jk)+4)
jm=Fn13309(m,U,jl)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
m:if c5==0{goto aK
}
aL: *_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=e
jQ= *_i32(a,uint32(l0))
jR=Fn13302(m,jQ,b)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
c:c=Fn13254(m)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
Fn13265(m,c)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
Z=0
if i==Z{D=Z
goto e
}
aJ= *_i32(a,uint32(i)+12)
if aJ==0{goto F
}
jV=int32(*_u8(a,uint32(aJ)))
if jV==1{goto F
}
A= *_i32(a,uint32(aJ)+104)
ej= *_i32(a,uint32(i))
jW=int32(*_u8(a,uint32(ej)+24))
if jW==149{goto aM
}
bV=ej+20
G: *_i32(a,uint32(b))=A
el= *_i32(a,uint32(bV))
jX=int32(*_u8(a,uint32(A)+4))
if jX&64!=0{goto aN
}
jY= *_i32(a,uint32(A))
*_i32(a,uint32(A))=jY+1
en=262
*_i32(a,uint32(b)+8)=en
jZ= *_i32(a,uint32(b))
eo=jZ
ep=en
aO:eq= *_i32(a,uint32(c)+20)
aK=1
*_i32(a,uint32(c)+20)=eq+aK
j0=28094520
j1= *(*int32)(unsafe.Add(a,_consts[15]))
er= *_i32(a,uint32(j1))
j2= *_i32(a,uint32(b)+4)
es=5
et=eq<<(uint(es)%32)
j3= *_i32(a,uint32(c)+16)
B=et+j3
*_i32(a,uint32(B)+8)=ep
*_i32(a,uint32(B)+4)=j2
*_i32(a,uint32(B))=eo
*_i32(a,uint32(B)+24)=er
hf= *_i64(a,uint32(er)+8)
*_i64(a,uint32(B)+16)=hf
j4= *_i32(a,uint32(c)+12)
eu=2
ev=(j4|base.I32_wrap_i64(hf))<<(uint(eu)%32)
j5= *_i32(a,uint32(c)+16)
j6= *_i32(a,uint32(ev+j5))
*_i32(a,uint32(B)+12)=j6
j7= *_i32(a,uint32(c)+16)
*_i32(a,uint32(j7+ev))=et
ew= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=ew+aK
j8= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=j8+aK
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=base.I64_extend_i32_u(el)
j9= *(*int32)(unsafe.Add(a,_consts[15]))
ex= *_i32(a,uint32(j9)+4)
ey=ew<<(uint(es)%32)
ka= *_i32(a,uint32(c)+16)
aa=ey+ka
*_i64(a,uint32(aa)+4)=17179869184
*_i32(a,uint32(aa))=el
*_i32(a,uint32(aa)+24)=ex
hg= *_i64(a,uint32(ex)+8)
*_i64(a,uint32(aa)+16)=hg
kb= *_i32(a,uint32(c)+12)
ez=(kb|base.I32_wrap_i64(hg))<<(uint(eu)%32)
kc= *_i32(a,uint32(c)+16)
kd= *_i32(a,uint32(ez+kc))
*_i32(a,uint32(aa)+12)=kd
ke= *_i32(a,uint32(c)+16)
*_i32(a,uint32(ke+ez))=ey
kf= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=kf+aK
D=A
e:if bw&1!=0{goto H
}
aN= *_i32(a,uint32(d)+12)
E= *_i32(a,uint32(aN)+8)
if E==0{goto H
}
*_i32(a,uint32(b))=E
kD=int32(*_u8(a,uint32(E)+4))
if kD&64!=0{goto aP
}
kE= *_i32(a,uint32(E))
*_i32(a,uint32(E))=kE+1
eQ=262
*_i32(a,uint32(b)+8)=eQ
kF= *_i32(a,uint32(b))
eR=kF
eS=eQ
aQ:eT= *_i32(a,uint32(c)+20)
eU=1
*_i32(a,uint32(c)+20)=eT+eU
kG= *(*int32)(unsafe.Add(a,_consts[15]))
eV= *_i32(a,uint32(kG)+8)
kH= *_i32(a,uint32(b)+4)
eW=eT<<5
kI= *_i32(a,uint32(c)+16)
F=eW+kI
*_i32(a,uint32(F)+8)=eS
*_i32(a,uint32(F)+4)=kH
*_i32(a,uint32(F))=eR
*_i32(a,uint32(F)+24)=eV
hj= *_i64(a,uint32(eV)+8)
*_i64(a,uint32(F)+16)=hj
kJ= *_i32(a,uint32(c)+12)
eX=(kJ|base.I32_wrap_i64(hj))<<2
kK= *_i32(a,uint32(c)+16)
kL= *_i32(a,uint32(eX+kK))
*_i32(a,uint32(F)+12)=kL
kM= *_i32(a,uint32(c)+16)
*_i32(a,uint32(kM+eX))=eW
kN= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=kN+eU
kO=int32(*_u8(a,uint32(d)+24))
if kO==8{goto aR
}
e8= *_i32(a,uint32(aN)+12)
if e8==0{goto aS
}
af= *_i32(a,uint32(e8)+4)
*_i32(a,uint32(b))=af
e9=28
fa=12
k5=int32(*_u8(a,uint32(af)+4))
if k5&64!=0{bY=af
bZ=fa
b0=e9
aQ=6
goto I
}
k6= *_i32(a,uint32(af))
*_i32(a,uint32(af))=k6+1
k7= *_i32(a,uint32(b))
bY=k7
bZ=fa
b0=e9
aQ=262
I:fb= *_i32(a,uint32(c)+20)
fc=1
*_i32(a,uint32(c)+20)=fb+fc
*_i32(a,uint32(b)+8)=aQ
k8= *(*int32)(unsafe.Add(a,_consts[15]))
fd= *_i32(a,uint32(k8+bZ))
k9= *_i32(a,uint32(b)+4)
fe=fb<<5
la= *_i32(a,uint32(c)+16)
H=fe+la
*_i32(a,uint32(H)+8)=aQ
*_i32(a,uint32(H)+4)=k9
*_i32(a,uint32(H))=bY
*_i32(a,uint32(H)+24)=fd
hl= *_i64(a,uint32(fd)+8)
*_i64(a,uint32(H)+16)=hl
lb= *_i32(a,uint32(c)+12)
ff=(lb|base.I32_wrap_i64(hl))<<2
lc= *_i32(a,uint32(c)+16)
ld= *_i32(a,uint32(ff+lc))
*_i32(a,uint32(H)+12)=ld
le= *_i32(a,uint32(c)+16)
*_i32(a,uint32(le+ff))=fe
lf= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=lf+fc
fg=b0
aT:fh= *_i32(a,uint32(c)+20)
fi=1
*_i32(a,uint32(c)+20)=fh+fi
fj= *(*int32)(unsafe.Add(a,_consts[15]))
fk= *_i32(a,uint32(fj+fg))
fl=6
*_i32(a,uint32(b)+8)=fl
*_i32(a,uint32(b))=fk
fm= *_i32(a,uint32(fj)+20)
lg= *_i32(a,uint32(b)+4)
fn=fh<<5
lh= *_i32(a,uint32(c)+16)
I=fn+lh
*_i32(a,uint32(I)+8)=fl
*_i32(a,uint32(I)+4)=lg
*_i32(a,uint32(I))=fk
*_i32(a,uint32(I)+24)=fm
hm= *_i64(a,uint32(fm)+8)
*_i64(a,uint32(I)+16)=hm
li= *_i32(a,uint32(c)+12)
fo=(li|base.I32_wrap_i64(hm))<<2
lj= *_i32(a,uint32(c)+16)
lk= *_i32(a,uint32(fo+lj))
*_i32(a,uint32(I)+12)=lk
ll= *_i32(a,uint32(c)+16)
*_i32(a,uint32(ll+fo))=fn
lm= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=lm+fi
aS:if c5!=0{goto n
}
ln=int32(*_u8(a,uint32(aN)))
if ln==4{goto n
}
o= *_i32(a,uint32(d)+28)
if o==0{goto aU
}
fp=1
f=Fn13258(m,o)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
if f==0{ct=fp
goto o
}
fq=1
lp=Fn13262(m,f,fq,fq)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
if lp== -1{goto aV
}
fr=d+48
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=f
ls= *_i32(a,uint32(f)+16)
n= *_i32(a,uint32(f)+20)
r=ls+n<<4
fs=0
b1= *_i32(a,uint32(d)+12)
lt=int32(*_u8(a,uint32(b1)))
if lt!=2{al=fs
am=fr
ci=r
an=n
goto J
}
lu=int32(*_u8(a,uint32(b1)+6))
if lu&4!=0{al=fs
am=fr
ci=r
an=n
goto J
}
aR= *_i32(a,uint32(b1)+20)
if uint32(o)<uint32(aR){goto aW
}
s=aR
aX:lv=int32(*_u8(a,uint32(d)+26))
if lv&16!=0{goto aY
}
if aR!=0{goto aZ
}
a5=0
a6=r
a7=n
p:gl= *_i32(a,uint32(d)+12)
mR= *_i32(a,uint32(gl)+60)
gm=4
mS= *_i32(a,uint32(gl)+44)
al=a5
am=d+mR<<(uint(gm)%32)+mS<<(uint(gm)%32)+48
ci=a6
an=a7
J:if uint32(al)<uint32(o){goto a0
}
bf=an
a1:nh= *_i32(a,uint32(f)+24)
ni= *_i32(a,uint32(f)+20)
*_i32(a,uint32(f)+24)=nh+(bf-ni)
*_i32(a,uint32(f)+32)=0
*_i64(a,uint32(f)+40)=base.I64_extend_i32_u(bf)
*_i32(a,uint32(f)+20)=bf
nj= *_i32(a,uint32(b))
*_i32(a,uint32(nj)+24)=o
a2:nk=int32(*_u8(a,uint32(d)+27))
if nk&8==0{goto q
}
cp= *_i32(a,uint32(d)+12)
nl=int32(*_u8(a,uint32(cp)+5))
if nl&64==0{goto q
}
cq= *_i32(a,uint32(cp)+32)
gF=18
nm= *_i32(a,uint32(cp)+20)
if cq==0{goto K
}
gG= *_i32(a,uint32(cq)+20)
if gG==0{goto K
}
nn= *_i32(a,uint32(cq)+16)
bg=nn
gH=gG<<4
a3:no=int32(*_u8(a,uint32(bg+8)))
if no==0{goto r
}
cr= *_i32(a,uint32(bg))
np= *_i32(a,uint32(cr)+20)
if np!=nm+1{goto r
}
gI= *_i32(a,uint32(cr)+4)
nq= *_i32(a,uint32(gI)+16)
if nq!=gF{goto r
}
nr=Fn37983(m,gI+20,8659101,gF)
a=m.M
if nr==0{gL=cr
goto a4
}
r:gJ=16
gK=gH-gJ
if gK!=0{bg=bg+gJ
gH=gK
goto a3
}
K:gL=0
a4:aq= *_i32(a,uint32(b))
ns= *_i32(a,uint32(aq))
if uint32(ns)<2{goto L
}
nt=Fn13279(m,aq)
a=m.M
nu=m.ExcPending
if nu!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=nt
nv=int32(*_u8(a,uint32(aq)+4))
if nv&64!=0{goto L
}
nw= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=nw-1
L:gM= *_i32(a,uint32(d)+44)
gN= *_i32(a,uint32(gM)+20)
if gN==0{goto q
}
nx= *_i32(a,uint32(gM)+16)
P=nx
gO=gN<<5
a5:gP=int32(*_u8(a,uint32(P+8)))
if gP!=0{goto a6
}
a7:gT=32
gU=gO-gT
if gU!=0{P=P+gT
gO=gU
goto a5
}
q:gV= *_i32(a,uint32(c)+20)
gW=1
*_i32(a,uint32(c)+20)=gV+gW
nM= *(*int32)(unsafe.Add(a,_consts[15]))
gX= *_i32(a,uint32(nM)+32)
n9= *_i64(a,uint32(b))
gY=gV<<5
nN= *_i32(a,uint32(c)+16)
as=gY+nN
nO= *_i32(a,uint32(b)+8)
*_i32(a,uint32(as)+8)=nO
*_i64(a,uint32(as))=n9
*_i32(a,uint32(as)+24)=gX
hq= *_i64(a,uint32(gX)+8)
*_i64(a,uint32(as)+16)=hq
nP= *_i32(a,uint32(c)+12)
gZ=(nP|base.I32_wrap_i64(hq))<<2
nQ= *_i32(a,uint32(c)+16)
nR= *_i32(a,uint32(gZ+nQ))
*_i32(a,uint32(as)+12)=nR
nS= *_i32(a,uint32(c)+16)
*_i32(a,uint32(nS+gZ))=gY
nT= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=nT+gW
n: *_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=c
nU= *_i32(a,uint32(l0))
nV=Fn13304(m,nU,b)
a=m.M
nW=m.ExcPending
if nW!=0{goto a
}
if nV== -1{goto M
}
g0=c
g1=ax+1
a8:nX= *(*int32)(unsafe.Add(a,_consts[16]))
if nX!=0{goto b
}
nY= *_i32(a,uint32(d)+24)
if nY&196608!=131072{goto d
}
if(bw|base.B2i32(i==0))&1!=0{goto d
}
g2= *_i32(a,uint32(i)+12)
if g2==0{goto d
}
nZ=int32(*_u8(a,uint32(g2)))
if nZ==1{goto d
}
n0= *_i32(a,uint32(i))
n1=int32(*_u8(a,uint32(n0)+24))
if n1!=73{goto d
}
cs=d
g3=1
g4=ay
g5=p
a9:if cs!=0{U=g0
k=cs
ax=g1
bw=g3
ay=g4
p=g5
goto al
}
b:m.G0=b+48
return
ag:base.Wasm_trap_unreachable()
for{}
a:return
ah:hw=28090436
*(*int32)(unsafe.Add(a,_consts[12]))=0
hx=28090440
g6= *(*int64)(unsafe.Add(a,_consts[17]))
*(*int64)(unsafe.Add(a,_consts[17]))= -1
cw= *(*int32)(unsafe.Add(a,_consts[12]))
if cw!=0{j=cw
goto s
}
bi=0
cx= *(*int32)(unsafe.Add(a,_consts[11]))
if cx==bi{j=bi
goto s
}
bj=cx
ba:bk= *_i32(a,uint32(bj)+12)
if bk!=0{goto bb
}
bc:cy= *_i32(a,uint32(bj)+32)
if cy!=0{bj=cy
goto ba
}
j=bi
s:cz=0
g7= *(*int64)(unsafe.Add(a,_consts[17]))
if g7== -1{goto bd
}
R=base.I32_wrap_i64(g7)
t:if j==0{goto N
}
if j==Q{goto be
}
bn= *_i32(a,uint32(j)+16)
hI= *_i32(a,uint32(Q)+16)
if bn!=hI{goto bf
}
cD=20
bo=0
if bn==bo{bs=bo
goto O
}
bp=j+cD
bq=Q+cD
cE=bn
bg:cF=int32(*_u8(a,uint32(bp)))
cG=int32(*_u8(a,uint32(bq)))
if cF==cG{goto bh
}
bs=cF-cG
O:cI=base.B2i32(bs==0)
bi:cu=base.I64_extend_i32_u(R)
if cI==0{bh=cu
goto P
}
if g6==cu{goto N
}
bh=cu
P:g=Fn13254(m)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
Fn13265(m,g)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
*_i32(a,uint32(b))=j
hL=int32(*_u8(a,uint32(j)+4))
if hL&64!=0{goto bj
}
hM= *_i32(a,uint32(j))
*_i32(a,uint32(j))=hM+1
hN= *_i32(a,uint32(b)+4)
hO= *_i32(a,uint32(b))
cJ=hO
cK=hN
bt=262
bk:cL= *_i32(a,uint32(g)+20)
aw=1
*_i32(a,uint32(g)+20)=cL+aw
*_i32(a,uint32(b)+8)=bt
hP=28094520
hQ= *(*int32)(unsafe.Add(a,_consts[15]))
cM= *_i32(a,uint32(hQ))
cN=5
cO=cL<<(uint(cN)%32)
hR= *_i32(a,uint32(g)+16)
u=cO+hR
*_i32(a,uint32(u)+8)=bt
*_i32(a,uint32(u)+4)=cK
*_i32(a,uint32(u))=cJ
*_i32(a,uint32(u)+24)=cM
g8= *_i64(a,uint32(cM)+8)
*_i64(a,uint32(u)+16)=g8
hS= *_i32(a,uint32(g)+12)
cP=2
cQ=(hS|base.I32_wrap_i64(g8))<<(uint(cP)%32)
hT= *_i32(a,uint32(g)+16)
hU= *_i32(a,uint32(cQ+hT))
*_i32(a,uint32(u)+12)=hU
hV= *_i32(a,uint32(g)+16)
*_i32(a,uint32(hV+cQ))=cO
cR= *_i32(a,uint32(g)+20)
*_i32(a,uint32(g)+20)=cR+aw
hW= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+24)=hW+aw
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=bh
hX= *(*int32)(unsafe.Add(a,_consts[15]))
cS= *_i32(a,uint32(hX)+4)
cT=cR<<(uint(cN)%32)
hY= *_i32(a,uint32(g)+16)
S=cT+hY
*_i64(a,uint32(S)+4)=17179869184
*_u32(a,uint32(S))=uint32(bh)
*_i32(a,uint32(S)+24)=cS
g9= *_i64(a,uint32(cS)+8)
*_i64(a,uint32(S)+16)=g9
hZ= *_i32(a,uint32(g)+12)
cU=(hZ|base.I32_wrap_i64(g9))<<(uint(cP)%32)
h0= *_i32(a,uint32(g)+16)
h1= *_i32(a,uint32(cU+h0))
*_i32(a,uint32(S)+12)=h1
h2= *_i32(a,uint32(g)+16)
*_i32(a,uint32(h2+cU))=cT
h3= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+24)=h3+aw
cV= *(*int32)(unsafe.Add(a,_consts[15]))
T= *_i32(a,uint32(cV)+332)
*_i32(a,uint32(b))=T
h4=int32(*_u8(a,uint32(T)+4))
if h4&64==0{goto bl
}
cW=T
bu=6
bm:cX= *_i32(a,uint32(g)+20)
cY=1
*_i32(a,uint32(g)+20)=cX+cY
*_i32(a,uint32(b)+8)=bu
cZ= *_i32(a,uint32(cV)+8)
h7= *_i32(a,uint32(b)+4)
c0=cX<<5
h8= *_i32(a,uint32(g)+16)
v=c0+h8
*_i32(a,uint32(v)+8)=bu
*_i32(a,uint32(v)+4)=h7
*_i32(a,uint32(v))=cW
*_i32(a,uint32(v)+24)=cZ
ha= *_i64(a,uint32(cZ)+8)
*_i64(a,uint32(v)+16)=ha
h9= *_i32(a,uint32(g)+12)
c1=(h9|base.I32_wrap_i64(ha))<<2
ia= *_i32(a,uint32(g)+16)
ib= *_i32(a,uint32(c1+ia))
*_i32(a,uint32(v)+12)=ib
ic= *_i32(a,uint32(g)+16)
*_i32(a,uint32(ic+c1))=c0
id= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+24)=id+cY
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=g
ie= *_i32(a,uint32(l0))
ig=Fn13302(m,ie,b)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
N: *(*int64)(unsafe.Add(a,_consts[17]))=g6
*(*int32)(unsafe.Add(a,_consts[12]))=Q
goto ai
bn:hz= *_i32(a,uint32(bk)+104)
j=hz
goto s
bb:hy=int32(*_u8(a,uint32(bk)))
if hy!=1{goto bn
}
goto bc
bd:cA= *(*int32)(unsafe.Add(a,_consts[11]))
if cA==0{bm=cz
goto Q
}
au=cA
bo:bl= *_i32(a,uint32(au)+12)
if bl!=0{goto bp
}
bq:cB= *_i32(a,uint32(au)+32)
if cB!=0{au=cB
goto bo
}
bm=cz
Q:R=bm
goto t
br:av= *_i32(a,uint32(au))
if av==0{goto bs
}
hD= *(*int32)(unsafe.Add(a,_consts[3]))
if hD==0{goto f
}
hE=int32(*_u8(a,uint32(av)+24))
if hE!=149{goto f
}
hF= *_i32(a,uint32(av)+20)
if hF!=0{goto f
}
cC= *(*int32)(unsafe.Add(a,_consts[18]))
if cC==0{goto f
}
hG= *_i32(a,uint32(cC)+20)
R=hG
goto t
bp:hA=int32(*_u8(a,uint32(bl)))
if hA!=1{goto br
}
goto bq
bs:hB= *_i32(a,uint32(bl)+68)
hC= *_i32(a,uint32(hB)+20)
R=hC
goto t
f:hH= *_i32(a,uint32(av)+20)
bm=hH
goto Q
be:cI=1
goto bi
bf:bh=base.I64_extend_i32_u(R)
goto P
bh:br=1
cH=cE-br
if cH!=0{bp=bp+br
bq=bq+br
cE=cH
goto bg
}
bs=bo
goto O
bj:cJ=j
cK=cv
bt=6
goto bk
bl:h5= *_i32(a,uint32(T))
*_i32(a,uint32(T))=h5+1
h6= *_i32(a,uint32(b))
cW=h6
bu=262
goto bm
aj:c3=at
c4=0
goto ak
M:Fn13315(m,c)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
goto b
o: *_i32(a,uint32(b)+8)=ct
goto M
bt:Fn13803(m,b)
a=m.M
n2=m.ExcPending
if n2!=0{goto a
}
*_i32(a,uint32(b))=23707240
ct=7
goto o
am:c6=l3
goto an
ao:d=k
goto ar
ap:by=az
bz=c7
bB=c8
bD=c9
bx=by
da=bz
bA=bB
bC=bD
bu:in= *_i32(a,uint32(bx)+48)
*_i32(a,uint32(in)+32)=da
db= *_i32(a,uint32(bx)+48)
dc= *_i32(a,uint32(bC)+136)
if dc!=0{by=bA
bz=db
bB=bC
bD=dc
bx=by
da=bz
bA=bB
bC=bD
goto bu
}
dd=bA
de=db
goto aq
as:if dg&131072==0{goto b
}
i=0
goto A
at:bF=aB
bG=dh
bI=di
bK=dj
bE=bF
dk=bG
bH=bI
bJ=bK
bv:is= *_i32(a,uint32(bE)+48)
*_i32(a,uint32(is)+32)=dk
dl= *_i32(a,uint32(bE)+48)
dm= *_i32(a,uint32(bJ)+136)
if dm!=0{bF=bH
bG=dl
bI=bJ
bK=dm
bE=bF
dk=bG
bH=bI
bJ=bK
goto bv
}
dn=bH
do=dl
goto au
aw:ix= *_i32(a,uint32(dr))
bL=d+ix
goto C
av:iw= *_i32(a,uint32(dr))
dt=iw
goto ax
az:iA= *_i32(a,uint32(dv))
bM=d+iA
goto D
ay:iz= *_i32(a,uint32(dv))
dx=iz
goto aA
aB:dy=int32(*_u8(a,uint32(h)+53))
dz=h+32
dA=0
if base.I32_popcnt(dy)!=1{bN=dA
goto R
}
switch base.I32_ctz(dy){case 0:goto bw
case 1,2,3:goto bx
default:bN=dA
}
R:dB=bN
by:iE=int32(*_u8(a,uint32(dB)+8))
if iE==0{goto c
}
dC=1
goto aC
bx:iD= *_i32(a,uint32(dz))
bN=d+iD
goto R
bw:iC= *_i32(a,uint32(dz))
dB=iC
goto by
aD:iH= *_i32(a,uint32(ay)+12)
if iH==dD{goto c
}
goto aE
aF:dE=6
*_i32(a,uint32(b)+8)=dE
dG=W
dH=dE
goto aG
aH:dO= *(*int32)(unsafe.Add(a,_consts[18]))
if dO==0{bQ=aE+112
goto E
}
bQ=dO+20
goto E
aI:iY= *_i32(a,uint32(X))
*_i32(a,uint32(X))=iY+1
iZ= *_i32(a,uint32(b))
bR=262
dQ=iZ
goto aJ
aK:y=Fn13254(m)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
Fn13265(m,y)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
if iv==0{goto bz
}
bA:if bP!=0{goto bB
}
bC:if bO!=0{goto bD
}
bE:ed= *_i32(a,uint32(e)+20)
ee=1
*_i32(a,uint32(e)+20)=ed+ee
ef=775
*_i32(a,uint32(b)+8)=ef
*_i32(a,uint32(b))=y
jI= *(*int32)(unsafe.Add(a,_consts[15]))
eg= *_i32(a,uint32(jI)+32)
jJ= *_i32(a,uint32(b)+4)
eh=ed<<5
jK= *_i32(a,uint32(e)+16)
z=eh+jK
*_i32(a,uint32(z)+8)=ef
*_i32(a,uint32(z)+4)=jJ
*_i32(a,uint32(z))=y
*_i32(a,uint32(z)+24)=eg
he= *_i64(a,uint32(eg)+8)
*_i64(a,uint32(z)+16)=he
jL= *_i32(a,uint32(e)+12)
ei=(jL|base.I32_wrap_i64(he))<<2
jM= *_i32(a,uint32(e)+16)
jN= *_i32(a,uint32(ei+jM))
*_i32(a,uint32(z)+12)=jN
jO= *_i32(a,uint32(e)+16)
*_i32(a,uint32(jO+ei))=eh
jP= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=jP+ee
goto aL
bz:d1=int32(*_u8(a,uint32(h)+25))
d2=h+4
d3=0
if base.I32_popcnt(d1)!=1{bS=d3
goto S
}
switch base.I32_ctz(d1){case 0:goto bF
case 1,2,3:goto bG
default:bS=d3
}
S:aG=bS
bH:js=int32(*_u8(a,uint32(aG)+9))
if js!=0{goto bI
}
bJ:ju=Fn13302(m,y,aG)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
goto bA
bG:jr= *_i32(a,uint32(d2))
bS=d+jr
goto S
bF:jq= *_i32(a,uint32(d2))
aG=jq
goto bH
bI:d4= *_i32(a,uint32(aG))
jt= *_i32(a,uint32(d4))
*_i32(a,uint32(d4))=jt+1
goto bJ
bB:d5=int32(*_u8(a,uint32(h)+26))
d6=h+8
d7=0
if base.I32_popcnt(d5)!=1{bT=d7
goto T
}
switch base.I32_ctz(d5){case 0:goto bK
case 1,2,3:goto bL
default:bT=d7
}
T:aH=bT
bM:jy=int32(*_u8(a,uint32(aH)+9))
if jy!=0{goto bN
}
bO:jA=Fn13302(m,y,aH)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
goto bC
bL:jx= *_i32(a,uint32(d6))
bT=d+jx
goto T
bK:jw= *_i32(a,uint32(d6))
aH=jw
goto bM
bN:d8= *_i32(a,uint32(aH))
jz= *_i32(a,uint32(d8))
*_i32(a,uint32(d8))=jz+1
goto bO
bD:d9=int32(*_u8(a,uint32(h)+53))
ea=h+32
eb=0
if base.I32_popcnt(d9)!=1{bU=eb
goto U
}
switch base.I32_ctz(d9){case 0:goto bP
case 1,2,3:goto bQ
default:bU=eb
}
U:aI=bU
bR:jE=int32(*_u8(a,uint32(aI)+9))
if jE!=0{goto bS
}
bT:jG=Fn13302(m,y,aI)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
goto bE
bQ:jD= *_i32(a,uint32(ea))
bU=d+jD
goto U
bP:jC= *_i32(a,uint32(ea))
aI=jC
goto bR
bS:ec= *_i32(a,uint32(aI))
jF= *_i32(a,uint32(ec))
*_i32(a,uint32(ec))=jF+1
goto bT
F:aL=i
V:bW= *_i32(a,uint32(aL)+12)
if bW==0{goto W
}
kg=int32(*_u8(a,uint32(bW)))
if kg!=1{goto W
}
kh=int32(*_u8(a,uint32(bW)+6))
if kh&4==0{D=Z
goto e
}
W:ab= *_i32(a,uint32(aL)+32)
if ab==0{D=Z
goto e
}
bX= *_i32(a,uint32(ab)+12)
if bX==0{aL=ab
goto V
}
ki=int32(*_u8(a,uint32(bX)))
if ki==1{aL=ab
goto V
}
ac= *_i32(a,uint32(bX)+104)
*_i32(a,uint32(b))=ac
kj=int32(*_u8(a,uint32(ac)+4))
if kj&64!=0{goto bU
}
kk= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=kk+1
eB=262
*_i32(a,uint32(b)+8)=eB
kl= *_i32(a,uint32(b))
eC=kl
eD=eB
bV:eE= *_i32(a,uint32(c)+20)
aM=1
*_i32(a,uint32(c)+20)=eE+aM
km=28094520
kn= *(*int32)(unsafe.Add(a,_consts[15]))
eF= *_i32(a,uint32(kn))
ko= *_i32(a,uint32(b)+4)
eG=5
eH=eE<<(uint(eG)%32)
kp= *_i32(a,uint32(c)+16)
C=eH+kp
*_i32(a,uint32(C)+8)=eD
*_i32(a,uint32(C)+4)=ko
*_i32(a,uint32(C))=eC
*_i32(a,uint32(C)+24)=eF
hh= *_i64(a,uint32(eF)+8)
*_i64(a,uint32(C)+16)=hh
kq= *_i32(a,uint32(c)+12)
eI=2
eJ=(kq|base.I32_wrap_i64(hh))<<(uint(eI)%32)
kr= *_i32(a,uint32(c)+16)
ks= *_i32(a,uint32(eJ+kr))
*_i32(a,uint32(C)+12)=ks
kt= *_i32(a,uint32(c)+16)
*_i32(a,uint32(kt+eJ))=eH
ku= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=ku+aM
eK= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=eK+aM
kv= *_i32(a,uint32(ab))
*_i32(a,uint32(b)+8)=4
eL= *_i32(a,uint32(kv)+20)
*_i64(a,uint32(b))=base.I64_extend_i32_u(eL)
kw= *(*int32)(unsafe.Add(a,_consts[15]))
eM= *_i32(a,uint32(kw)+4)
eN=eK<<(uint(eG)%32)
kx= *_i32(a,uint32(c)+16)
ad=eN+kx
*_i64(a,uint32(ad)+4)=17179869184
*_i32(a,uint32(ad))=eL
*_i32(a,uint32(ad)+24)=eM
hi= *_i64(a,uint32(eM)+8)
*_i64(a,uint32(ad)+16)=hi
ky= *_i32(a,uint32(c)+12)
eO=(ky|base.I32_wrap_i64(hi))<<(uint(eI)%32)
kz= *_i32(a,uint32(c)+16)
kA= *_i32(a,uint32(eO+kz))
*_i32(a,uint32(ad)+12)=kA
kB= *_i32(a,uint32(c)+16)
*_i32(a,uint32(kB+eO))=eN
kC= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=kC+aM
D=Z
goto e
aM:ek= *(*int32)(unsafe.Add(a,_consts[18]))
if ek==0{bV=aJ+112
goto G
}
bV=ek+20
goto G
aN:em=6
*_i32(a,uint32(b)+8)=em
eo=A
ep=em
goto aO
bU:eA=6
*_i32(a,uint32(b)+8)=eA
eC=ac
eD=eA
goto bV
g:goto bt
aZ:f6=0
a0=f6
a1=f6
bW:ak=a0+r
mv= *_i32(a,uint32(d)+12)
cc= *_i32(a,uint32(mv)+32)
f7=18
if cc==0{goto X
}
f8= *_i32(a,uint32(cc)+20)
if f8==0{goto X
}
mw= *_i32(a,uint32(cc)+16)
a2=mw
f9=f8<<4
bX:mx=int32(*_u8(a,uint32(a2+8)))
if mx==0{goto u
}
cd= *_i32(a,uint32(a2))
my= *_i32(a,uint32(cd)+20)
if my!=a1+1{goto u
}
ga= *_i32(a,uint32(cd)+4)
mz= *_i32(a,uint32(ga)+16)
if mz!=f7{goto u
}
mA=Fn37983(m,ga+20,8659101,f7)
a=m.M
if mA==0{ce=cd
goto bY
}
u:gb=16
gc=f9-gb
if gc!=0{a2=a2+gb
f9=gc
goto bX
}
X:ce=0
bY:gd=d+a0
cf= *_i32(a,uint32(gd+56))
if cf!=0{goto bZ
}
*_i32(a,uint32(b)+40)=1
if ce!=0{goto Y
}
gg=1
b0:mP= *_i32(a,uint32(b)+32)
gh=gg
gi=mP
b1:mQ= *_i32(a,uint32(b)+36)
*_i32(a,uint32(ak))=gi
*_i32(a,uint32(ak+8))=gh
*_i32(a,uint32(ak+4))=mQ
b2:gj=a0+16
gk=a1+1
if s!=gk{a0=gj
a1=gk
goto bW
}
a5=s
a6=gj+r
a7=s+n
goto p
aU: *_i32(a,uint32(b)+8)=7
*_i32(a,uint32(b))=23707240
goto a2
H:ah=0
if i==ah{L=ah
goto h
}
fN= *_i32(a,uint32(i)+12)
if fN==0{L=ah
goto h
}
l4=int32(*_u8(a,uint32(fN)))
if l4==1{L=ah
goto h
}
fO= *_i32(a,uint32(i))
l5=int32(*_u8(a,uint32(fO)+24))
if l5!=73{L=ah
goto h
}
l6= *_i32(a,uint32(fO)+16)
L=l6
h:if base.I32_popcnt(L)!=1{goto b3
}
switch base.I32_ctz(L){case 0:goto b4
case 1:aY=60
goto i
case 2:goto b5
case 3:goto b6
case 4:goto b7
default:}
b3:if D==0{goto b8
}
fQ= *(*int32)(unsafe.Add(a,_consts[15]))
l8= *_i32(a,uint32(fQ)+40)
aj=l8
aZ=fQ
v:f0= *_i32(a,uint32(c)+20)
f1=1
*_i32(a,uint32(c)+20)=f0+f1
f2=6
*_i32(a,uint32(b)+8)=f2
*_i32(a,uint32(b))=aj
f3= *_i32(a,uint32(aZ)+8)
mn= *_i32(a,uint32(b)+4)
f4=f0<<5
mo= *_i32(a,uint32(c)+16)
N=f4+mo
*_i32(a,uint32(N)+8)=f2
*_i32(a,uint32(N)+4)=mn
*_i32(a,uint32(N))=aj
*_i32(a,uint32(N)+24)=f3
hp= *_i64(a,uint32(f3)+8)
*_i64(a,uint32(N)+16)=hp
mp= *_i32(a,uint32(c)+12)
f5=(mp|base.I32_wrap_i64(hp))<<2
mq= *_i32(a,uint32(c)+16)
mr= *_i32(a,uint32(f5+mq))
*_i32(a,uint32(N)+12)=mr
ms= *_i32(a,uint32(c)+16)
*_i32(a,uint32(ms+f5))=f4
mt= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=mt+f1
goto n
aP:eP=6
*_i32(a,uint32(b)+8)=eP
eR=E
eS=eP
goto aQ
aR:q= *_i32(a,uint32(d)+16)
eY= *_i32(a,uint32(aN)+12)
if eY!=0{goto b9
}
kR= *_i32(a,uint32(q)+20)
eZ= *_i32(a,uint32(kR)+68)
if eZ==8673{goto ca
}
e0=m.T0[eZ].(func(*base.Module,int32)int32)(m,q)
a=m.M
kV=m.ExcPending
if kV!=0{goto a
}
*_i32(a,uint32(b))=e0
kW=int32(*_u8(a,uint32(e0)+4))
if kW&64!=0{goto cb
}
e1=262
cc:G=e1
j:e2= *_i32(a,uint32(c)+20)
e3=1
*_i32(a,uint32(c)+20)=e2+e3
*_i32(a,uint32(b)+8)=G
kX= *(*int32)(unsafe.Add(a,_consts[15]))
e4= *_i32(a,uint32(kX)+12)
n4= *_i64(a,uint32(b))
e5=e2<<5
kY= *_i32(a,uint32(c)+16)
ae=e5+kY
*_i32(a,uint32(ae)+8)=G
*_i64(a,uint32(ae))=n4
*_i32(a,uint32(ae)+24)=e4
hk= *_i64(a,uint32(e4)+8)
*_i64(a,uint32(ae)+16)=hk
kZ= *_i32(a,uint32(c)+12)
e6=(kZ|base.I32_wrap_i64(hk))<<2
k0= *_i32(a,uint32(c)+16)
k1= *_i32(a,uint32(e6+k0))
*_i32(a,uint32(ae)+12)=k1
k2= *_i32(a,uint32(c)+16)
*_i32(a,uint32(k2+e6))=e5
k3= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=k3+e3
e7=24
if l2&1==0{fg=e7
goto aT
}
k4= *_i32(a,uint32(q))
*_i32(a,uint32(q))=k4+1
*_i32(a,uint32(b))=q
bY=q
bZ=16
b0=e7
aQ=776
goto I
b9:aO= *_i32(a,uint32(eY)+4)
*_i32(a,uint32(b))=aO
kP=int32(*_u8(a,uint32(aO)+4))
if kP&64!=0{G=6
goto j
}
kQ= *_i32(a,uint32(aO))
*_i32(a,uint32(aO))=kQ+1
G=262
goto j
ca:kS= *_i32(a,uint32(q)+16)
aP= *_i32(a,uint32(kS)+4)
*_i32(a,uint32(b))=aP
kT=int32(*_u8(a,uint32(aP)+4))
if kT&64!=0{G=6
goto j
}
kU= *_i32(a,uint32(aP))
*_i32(a,uint32(aP))=kU+1
G=262
goto j
cb:e1=6
goto cc
aV:Fn11415(m,f)
a=m.M
lr=m.ExcPending
if lr!=0{goto a
}
ct=fp
goto o
aW:s=o
goto aX
cd:ft=0
aS=ft
b2=ft
t=r
ce:fu= *_i32(a,uint32(d)+36)
lw= *_i32(a,uint32(d)+12)
lx= *_i32(a,uint32(lw)+80)
ag= *_i32(a,uint32(lx+b2))
b3= *_i32(a,uint32(fu)+16)
ly= *_i32(a,uint32(fu)+12)
hn= *_i64(a,uint32(ag)+8)
fv= *_i32(a,uint32(b3+(ly|base.I32_wrap_i64(hn))<<2))
if fv== -1{goto cf
}
b4=fv+b3
fw= *_i32(a,uint32(b4)+24)
if fw==ag{b6=b4
goto Z
}
aT=b4
aU=fw
cg:n5= *_i64(a,uint32(aT)+16)
if n5!=hn{goto w
}
if aU==0{goto w
}
fx= *_i32(a,uint32(aU)+16)
lz= *_i32(a,uint32(ag)+16)
if fx!=lz{goto w
}
lA=Fn37983(m,aU+20,ag+20,fx)
a=m.M
if lA==0{b6=aT
goto Z
}
w:fy= *_i32(a,uint32(aT)+12)
if fy== -1{goto ch
}
b5=fy+b3
fz= *_i32(a,uint32(b5)+24)
if fz!=ag{aT=b5
aU=fz
goto cg
}
b6=b5
Z:J=b6
aa:if J==0{K=0
goto ab
}
lB=int32(*_u8(a,uint32(J)+8))
if lB!=12{goto ci
}
fA= *_i32(a,uint32(J))
lC=int32(*_u8(a,uint32(fA)+8))
if lC!=0{goto cj
}
fB=0
ck:K=fB
ab:lD= *_i32(a,uint32(d)+12)
b7= *_i32(a,uint32(lD)+32)
fC=18
if b7==0{goto ac
}
fD= *_i32(a,uint32(b7)+20)
if fD==0{goto ac
}
lE= *_i32(a,uint32(b7)+16)
aV=lE
fE=fD<<4
cl:lF=int32(*_u8(a,uint32(aV+8)))
if lF==0{goto x
}
b8= *_i32(a,uint32(aV))
lG= *_i32(a,uint32(b8)+20)
if lG!=aS+1{goto x
}
fF= *_i32(a,uint32(b8)+4)
lH= *_i32(a,uint32(fF)+16)
if lH!=fC{goto x
}
lI=Fn37983(m,fF+20,8659101,fC)
a=m.M
if lI==0{b9=b8
goto cm
}
x:fG=16
fH=fE-fG
if fH!=0{aV=aV+fG
fE=fH
goto cl
}
ac:b9=0
cm:if K!=0{goto cn
}
*_i32(a,uint32(b)+40)=1
if b9!=0{goto ad
}
fI=1
co:lY= *_i32(a,uint32(b)+32)
fJ=fI
fK=lY
cp:lZ= *_i32(a,uint32(b)+36)
*_i32(a,uint32(t))=fK
*_i32(a,uint32(t+8))=fJ
*_i32(a,uint32(t+4))=lZ
cq:fL=t+16
fM=aS+1
if s!=fM{aS=fM
b2=b2+4
t=fL
goto ce
}
a5=s
a6=fL
a7=s+n
goto p
aY:if aR!=0{goto cd
}
a5=0
a6=r
a7=n
goto p
cf:J=0
goto aa
ch:J=0
goto aa
ci:K=J
goto ab
cj:fB=fA
goto ck
ad:lO= *(*int32)(unsafe.Add(a,_consts[19]))
lP=Fn11547(m,b+16,lO)
a=m.M
lQ=m.ExcPending
if lQ!=0{goto a
}
lR= *_i32(a,uint32(b)+16)
Fn11697(m,lR,b+32)
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
n6= *_i64(a,uint32(b)+16)
lT= *_i32(a,uint32(b)+24)
*_i32(a,uint32(t+8))=lT
*_i64(a,uint32(t))=n6
lU= *(*int32)(unsafe.Add(a,_consts[16]))
if lU==0{goto cq
}
Fn13803(m,b+16)
a=m.M
lV=m.ExcPending
if lV!=0{goto a
}
*_i32(a,uint32(f)+32)=0
lW= *_i32(a,uint32(f)+20)
cb=aS+n
*_i32(a,uint32(f)+20)=cb
*_i64(a,uint32(f)+40)=base.I64_extend_i32_u(cb)
lX= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=cb+(lX-lW)
goto g
cn:lJ=int32(*_u8(a,uint32(K)+8))
if lJ==10{goto cr
}
aW=K
cs:aX= *_i32(a,uint32(aW))
lL= *_i32(a,uint32(aW)+4)
ca= *_i32(a,uint32(aW)+8)
*_i32(a,uint32(b)+40)=ca
*_i32(a,uint32(b)+36)=lL
*_i32(a,uint32(b)+32)=aX
if b9!=0{goto ad
}
if ca&65280==0{fJ=ca
fK=aX
goto cp
}
lM= *_i32(a,uint32(aX))
*_i32(a,uint32(aX))=lM+1
lN= *_i32(a,uint32(b)+40)
fI=lN
goto co
cr:lK= *_i32(a,uint32(K))
aW=lK+8
goto cs
b8:Fn13315(m,c)
a=m.M
mu=m.ExcPending
if mu!=0{goto a
}
g0=U
g1=ax
goto a8
i:fR= *(*int32)(unsafe.Add(a,_consts[15]))
fS= *_i32(a,uint32(fR+aY))
if p==0{aj=fS
aZ=fR
goto v
}
fT=Fn13254(m)
a=m.M
l9=m.ExcPending
if l9!=0{goto a
}
*_i32(a,uint32(b))=p
ma=int32(*_u8(a,uint32(p)+4))
if ma&64!=0{goto ct
}
mb= *_i32(a,uint32(p))
*_i32(a,uint32(p))=mb+1
fU=262
cu: *_i32(a,uint32(b)+8)=fU
mc=Fn13302(m,fT,b)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
fV= *_i32(a,uint32(c)+20)
fW=1
*_i32(a,uint32(c)+20)=fV+fW
me=28094520
mf= *(*int32)(unsafe.Add(a,_consts[15]))
fX= *_i32(a,uint32(mf)+32)
fY=fV<<5
mg= *_i32(a,uint32(c)+16)
ai=fY+mg
*_i32(a,uint32(ai)+8)=775
*_i32(a,uint32(ai))=fT
*_i32(a,uint32(ai)+24)=fX
ho= *_i64(a,uint32(fX)+8)
*_i64(a,uint32(ai)+16)=ho
mh= *_i32(a,uint32(c)+12)
fZ=(mh|base.I32_wrap_i64(ho))<<2
mi= *_i32(a,uint32(c)+16)
mj= *_i32(a,uint32(fZ+mi))
*_i32(a,uint32(ai)+12)=mj
mk= *_i32(a,uint32(c)+16)
*_i32(a,uint32(mk+fZ))=fY
ml= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=ml+fW
mm= *(*int32)(unsafe.Add(a,_consts[15]))
aj=fS
aZ=mm
goto v
b6:aY=64
goto i
b7:aY=72
goto i
b5:aY=68
goto i
b4:fP= *(*int32)(unsafe.Add(a,_consts[15]))
l7= *_i32(a,uint32(fP)+56)
aj=l7
aZ=fP
goto v
ct:fU=6
goto cu
Y:mF= *(*int32)(unsafe.Add(a,_consts[19]))
mG=Fn11547(m,b+16,mF)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
mI= *_i32(a,uint32(b)+16)
Fn11697(m,mI,b+32)
a=m.M
mJ=m.ExcPending
if mJ!=0{goto a
}
mK= *_i32(a,uint32(b)+16)
n7= *_i64(a,uint32(b)+20)
*_i64(a,uint32(ak+4))=n7
*_i32(a,uint32(ak))=mK
mL= *(*int32)(unsafe.Add(a,_consts[16]))
if mL==0{goto b2
}
Fn13803(m,b+16)
a=m.M
mM=m.ExcPending
if mM!=0{goto a
}
*_i32(a,uint32(f)+32)=0
mN= *_i32(a,uint32(f)+20)
ch=a1+n
*_i32(a,uint32(f)+20)=ch
*_i64(a,uint32(f)+40)=base.I64_extend_i32_u(ch)
mO= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=ch+(mO-mN)
goto g
bZ:ge=gd+48
if cf&255==10{goto cv
}
a3=cf
cg=ge
cw:a4= *_i32(a,uint32(cg))
mC= *_i32(a,uint32(cg)+4)
*_i32(a,uint32(b)+40)=a3
*_i32(a,uint32(b)+36)=mC
*_i32(a,uint32(b)+32)=a4
if ce!=0{goto Y
}
if a3&65280==0{gh=a3
gi=a4
goto b1
}
mD= *_i32(a,uint32(a4))
*_i32(a,uint32(a4))=mD+1
mE= *_i32(a,uint32(b)+40)
gg=mE
goto b0
cv:gf= *_i32(a,uint32(ge))
mB= *_i32(a,uint32(gf)+16)
a3=mB
cg=gf+8
goto cw
a0:gn=0
O=gn
ao=al
a8=gn-an
cx:ap=O+ci
cj= *_i32(a,uint32(d)+12)
a9= *_i32(a,uint32(cj)+20)
mT=base.B2i32(uint32(ao)<uint32(a9))
if mT==0{goto cy
}
cz:ck= *_i32(a,uint32(cj)+32)
gp=18
if uint32(ao)<uint32(a9){goto cA
}
gq=a9
cB:if ck==0{goto ae
}
gr= *_i32(a,uint32(ck)+20)
if gr==0{goto ae
}
mV= *_i32(a,uint32(ck)+16)
ba=mV
gs=gr<<4
cC:mW=int32(*_u8(a,uint32(ba+8)))
if mW==0{goto y
}
cl= *_i32(a,uint32(ba))
mX= *_i32(a,uint32(cl)+20)
if mX!=gq+1{goto y
}
gt= *_i32(a,uint32(cl)+4)
mY= *_i32(a,uint32(gt)+16)
if mY!=gp{goto y
}
mZ=Fn37983(m,gt+20,8659101,gp)
a=m.M
if mZ==0{cm=cl
goto cD
}
y:gu=16
gv=gs-gu
if gv!=0{ba=ba+gu
gs=gv
goto cC
}
ae:cm=0
cD:gw= *_i32(a,uint32(O+am+8))
if gw==0{goto cE
}
cn=gw
gy=base.B2i32(cm!=0)
cF:gz=O+am
if cn&255==10{goto cG
}
bb=cn
co=gz
cH:bc= *_i32(a,uint32(co))
m2= *_i32(a,uint32(co)+4)
*_i32(a,uint32(b)+40)=bb
*_i32(a,uint32(b)+36)=m2
*_i32(a,uint32(b)+32)=bc
if gy!=0{goto af
}
if bb&65280==0{bd=bb
be=bc
goto z
}
m3= *_i32(a,uint32(bc))
*_i32(a,uint32(bc))=m3+1
m4= *_i32(a,uint32(b)+40)
m5= *_i32(a,uint32(b)+32)
bd=m4
be=m5
z:m6= *_i32(a,uint32(b)+36)
*_i32(a,uint32(ap))=be
*_i32(a,uint32(ap+8))=bd
*_i32(a,uint32(ap+4))=m6
cI:gD=1
gE=ao+gD
if o!=gE{O=O+16
ao=gE
a8=a8-gD
goto cx
}
bf=an+o-al
goto a1
af:m7= *(*int32)(unsafe.Add(a,_consts[19]))
m8=Fn11547(m,b+16,m7)
a=m.M
m9=m.ExcPending
if m9!=0{goto a
}
na= *_i32(a,uint32(b)+16)
Fn11697(m,na,b+32)
a=m.M
nb=m.ExcPending
if nb!=0{goto a
}
nc= *_i32(a,uint32(b)+16)
n8= *_i64(a,uint32(b)+20)
*_i64(a,uint32(ap+4))=n8
*_i32(a,uint32(ap))=nc
nd= *(*int32)(unsafe.Add(a,_consts[16]))
if nd==0{goto cI
}
Fn13803(m,b+16)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
gB=0
*_i32(a,uint32(f)+32)=gB
nf= *_i32(a,uint32(f)+20)
gC=gB-a8
*_i32(a,uint32(f)+20)=gC
*_i64(a,uint32(f)+40)=base.I64_extend_i32_u(gC)
ng= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=ng-nf-a8
goto g
cE: *_i32(a,uint32(b)+40)=1
if cm!=0{goto af
}
m0= *_i32(a,uint32(b)+32)
bd=1
be=m0
goto z
cJ:gx= *_i32(a,uint32(O+am+8))
if gx!=0{cn=gx
gy=0
goto cF
}
bd=1
be=a9
goto z
cy:mU=int32(*_u8(a,uint32(cj)+5))
if mU&64==0{goto cJ
}
goto cz
cA:gq=ao
goto cB
cG:gA= *_i32(a,uint32(gz))
m1= *_i32(a,uint32(gA)+16)
bb=m1
co=gA+8
goto cH
a6:if gP==10{goto cK
}
ar=P
cL:gQ= *_i32(a,uint32(P+24))
if gL!=0{goto cM
}
nH=int32(*_u8(a,uint32(ar)+9))
if nH!=0{goto cN
}
cO:nJ= *_i32(a,uint32(b))
nK=Fn13289(m,nJ,gQ,ar)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
gS=nK
cP:if gS== -1{goto g
}
goto a7
cK:ny= *_i32(a,uint32(P))
ar=ny+8
goto cL
cM:nz= *(*int32)(unsafe.Add(a,_consts[19]))
nA=Fn11547(m,b+32,nz)
a=m.M
nB=m.ExcPending
if nB!=0{goto a
}
nC= *_i32(a,uint32(b)+32)
Fn11697(m,nC,ar)
a=m.M
nD=m.ExcPending
if nD!=0{goto a
}
nE= *_i32(a,uint32(b))
nF=Fn13289(m,nE,gQ,b+32)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
gS=nF
goto cP
cN:gR= *_i32(a,uint32(ar))
nI= *_i32(a,uint32(gR))
*_i32(a,uint32(gR))=nI+1
goto cO
d:cs=i
g3=0
g4=d
g5=D
goto a9
}
func Fn14998(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e0,un,uo,up,bl,uq,ur,b,us,bU,ut,hC,uu,uv,uw,ux int32
var hD,uy,hE,hF,hG,uz,uA,hH,uB,uC,hI,hJ,uD,uE,uF,uG int32
var hK,e1,e2,ak,uH,uI,uJ,uK,uL,uM,e3,hL,hM,uN,e4,e5 int32
var uO,hN,hO,uP,cs,cQ,uQ,uR,uS,uT,hP,uU,e6,hQ,dI,uV int32
var hR,uW,dJ,uX,hS,uY,hT,uZ,u0,u1,hU,dK,u2,hV,u3,hW int32
var u4,u5,hX,u6,hY,u7,hZ,u8,aS,h0,h1,al,u9,va,vb,vc int32
var vd,ve,h2,vf,vg,vh,e7,h3,e8,vi,vj,h4,vk,vl,h5,vm int32
var vn,ct,h6,cR,vo,cS,h7,vp,h8,vq,h9,vr,ia,vs,ib,ic int32
var vt,id,ie,ig,ih,ii,vu,ij,vv,vw,aT,ik,il,am,vx,vy int32
var vz,vA,vB,vC,im,vD,vE,in,io,vF,vG,ip,vH,iq,vI,ir int32
var vJ,is,vK,it,vL,iu,dL,vM,vN,vO,iv,vP,vQ,vR,vS,iw int32
var vT,vU,vV,ix,vW,vX,vY,iy,iz,vZ,iA,iB,iC,iD,iE,v0 int32
var iF,v1,v2,v3,e9,v4,iG,iH,v5,v6,iI,v7,v8,v9,wa,wb int32
var iJ,wc,wd,Z,bV,aU,dM,we,wf,fa,iK,iL,iM,wg,fb,wh int32
var fc,iN,iO,wi,wj,fd,iP,iQ,iR,wk,wl,iS,bW,cu,cv,fe int32
var iT,iU,bX,iV,iW,iX,iY,iZ,wm,dN,cT,Q,wn,cU,wo,cV int32
var wp,cW,cX,wq,i0,wr,dO,ws,wt,wu,wv,i1,ww,dP,wx,wy int32
var wz,wA,i2,wB,dQ,wC,wD,wE,wF,i3,wG,dR,wH,wI,wJ,wK int32
var i4,i5,i6,bY,i7,i8,i9,ja,jb,wL,wM,wN,wO,wP,jc,p int32
var q,r,wQ,jd,wR,je,wS,jf,wT,jg,wU,jh,wV,ji,wW,jj int32
var wX,jk,wY,jl,wZ,jm,w0,jn,w1,jo,w2,jp,w3,jq,w4,jr int32
var w5,js,w6,jt,w7,ju,w8,jv,w9,ff,dS,fg,an,jw,fh,xa int32
var bm,aV,xb,ao,jx,xc,xd,jy,xe,xf,jz,xg,xh,jA,xi,xj int32
var jB,xk,xl,jC,xm,xn,jD,jE,xo,xp,jF,jG,fi,bn,bo,dT int32
var xq,xr,fj,xs,jH,xt,fk,xu,xv,fl,xw,xx,fm,xy,xz,fn int32
var xA,xB,fo,xC,xD,bp,jI,xE,jJ,jK,jL,bZ,xF,jM,fp,jN int32
var dU,xG,xH,xI,xJ,fq,xK,xL,xM,xN,aa,b0,aW,dV,xO,xP int32
var fr,jO,jP,jQ,xQ,fs,xR,ft,jR,jS,xS,xT,fu,jT,jU,jV int32
var xU,xV,jW,b1,cw,cx,fv,jX,jY,b2,jZ,j0,j1,j2,j3,xW int32
var dW,cY,R,xX,cZ,xY,c0,xZ,c1,c2,x0,j4,x1,dX,x2,x3 int32
var x4,x5,j5,x6,dY,x7,x8,x9,ya,j6,yb,dZ,yc,yd,ye,yf int32
var j7,yg,d0,yh,yi,yj,yk,j8,j9,ka,b3,kb,kc,kd,ke,kf int32
var yl,ym,yn,yo,yp,kg,s,t,u,yq,kh,yr,ki,ys,kj,yt int32
var kk,yu,kl,yv,km,yw,kn,yx,ko,yy,kp,yz,kq,yA,kr,yB int32
var ks,yC,kt,yD,ku,yE,kv,yF,kw,yG,kx,yH,ky,yI,kz,yJ int32
var fw,d1,fx,ap,kA,fy,yK,bq,aX,yL,aq,kB,yM,yN,kC,yO int32
var yP,kD,yQ,yR,kE,yS,yT,kF,yU,yV,kG,yW,yX,kH,kI,yY int32
var yZ,kJ,kK,fz,br,bs,d2,y0,y1,fA,y2,kL,y3,fB,y4,y5 int32
var fC,y6,y7,fD,y8,y9,fE,za,zb,fF,zc,zd,bt,kM,ze,e int32
var kN,kO,kP,zf,zg,kQ,zh,zi,kR,kS,zj,zk,zl,zm,kT,kU int32
var kV,ar,zn,zo,zp,zq,zr,zs,kW,zt,zu,fG,kX,c3,kY,zv int32
var zw,zx,zy,aY,zz,zA,zB,ab,aZ,d3,zC,zD,fH,kZ,k0,k1 int32
var zE,fI,zF,fJ,k2,k3,zG,zH,fK,k4,k5,k6,zI,zJ,k7,b4 int32
var cy,cz,fL,k8,k9,b5,la,lb,lc,ld,le,zK,d4,c4,S,zL int32
var c5,zM,c6,zN,c7,c8,zO,lf,zP,d5,zQ,zR,zS,zT,lg,zU int32
var d6,zV,zW,zX,zY,lh,zZ,d7,z0,z1,z2,z3,li,z4,d8,z5 int32
var z6,z7,z8,lj,lk,ll,b6,lm,ln,lo,lp,lq,z9,Aa,Ab,Ac int32
var Ad,lr,v,w,x,Ae,ls,Af,lt,Ag,lu,Ah,lv,Ai,lw,Aj int32
var lx,Ak,ly,Al,lz,Am,lA,An,lB,Ao,lC,Ap,lD,Aq,lE,Ar int32
var lF,As,lG,At,lH,Au,lI,Av,lJ,Aw,lK,Ax,fM,d9,fN,as int32
var lL,fO,Ay,bu,a0,Az,at,lM,AA,AB,lN,AC,AD,lO,AE,AF int32
var lP,AG,AH,lQ,AI,AJ,lR,AK,AL,lS,lT,AM,AN,lU,lV,fP int32
var bv,bw,ea,AO,AP,fQ,AQ,lW,AR,fR,AS,AT,fS,AU,AV,fT int32
var AW,AX,fU,AY,AZ,fV,A0,A1,bx,lX,A2,f,lY,lZ,l2,A3 int32
var A4,l3,A5,A6,l4,l5,A7,A8,A9,Ba,l6,l7,l8,au,Bb,Bc int32
var Bd,Be,Bf,Bg,l9,Bh,Bi,fW,ma,mb,Bj,Bk,Bl,c9,mc,eb int32
var md,Bm,Bn,fX,Bo,Bp,Bq,Br,ac,b7,a1,ec,Bs,Bt,fY,me int32
var mf,mg,Bu,fZ,Bv,f0,mh,mi,Bw,Bx,f1,mj,mk,ml,By,Bz int32
var mm,b8,cA,cB,f2,mn,mo,b9,mp,mq,mr,ms,mt,BA,ed,da int32
var T,BB,db,BC,dc,BD,dd,de,BE,mu,BF,ee,BG,BH,BI,BJ int32
var mv,BK,ef,BL,BM,BN,BO,mw,BP,eg,BQ,BR,BS,BT,mx,BU int32
var eh,BV,BW,BX,BY,my,mz,mA,ca,mB,mC,mD,mE,mF,BZ,B0 int32
var B1,B2,B3,mG,y,z,A,B4,mH,B5,mI,B6,mJ,B7,mK,B8 int32
var mL,B9,mM,Ca,mN,Cb,mO,Cc,mP,Cd,mQ,Ce,mR,Cf,mS,Cg int32
var mT,Ch,mU,Ci,mV,Cj,mW,Ck,mX,Cl,mY,Cm,mZ,Cn,f3,ei int32
var f4,av,m0,f5,Co,by,a2,Cp,aw,m1,Cq,Cr,m2,Cs,Ct,m3 int32
var Cu,Cv,m4,Cw,Cx,m5,Cy,Cz,m6,CA,CB,m7,m8,CC,CD,m9 int32
var na,f6,bz,bA,ej,CE,CF,f7,CG,nb,CH,f8,CI,CJ,f9,CK int32
var CL,ga,CM,CN,gb,CO,CP,gc,CQ,CR,bB,nc,CS,CT,CU,df int32
var nd,ek,CV,CW,CX,CY,ad,cb,a3,el,CZ,C0,gd,ne,nf,ng int32
var C1,ge,C2,gf,nh,ni,C3,C4,gg,nj,nk,nl,C5,C6,nm,cc int32
var cC,cD,gh,nn,no,cd,np,nq,nr,ns,nt,C7,em,dg,U,C8 int32
var dh,C9,di,Da,dj,dk,Db,nu,Dc,en,Dd,De,Df,Dg,nv,Dh int32
var eo,Di,Dj,Dk,Dl,nw,Dm,ep,Dn,Do,Dp,Dq,nx,Dr,eq,Ds int32
var Dt,Du,Dv,ny,nz,nA,ce,nB,nC,nD,nE,nF,Dw,Dx,Dy,Dz int32
var DA,nG,B,C,D,DB,nH,DC,nI,DD,nJ,DE,nK,DF,nL,DG int32
var nM,DH,nN,DI,nO,DJ,nP,DK,nQ,DL,nR,DM,nS,DN,nT,DO int32
var nU,DP,nV,DQ,nW,DR,nX,DS,nY,DT,nZ,DU,gi,er,gj,ax int32
var n0,gk,DV,bC,a4,DW,ay,n1,DX,DY,n2,DZ,D0,n3,D1,D2 int32
var n4,D3,D4,n5,D5,D6,n6,D7,D8,n7,n8,D9,Ea,n9,oa,gl int32
var bD,bE,es,Eb,Ec,gm,Ed,ob,Ee,gn,Ef,Eg,gp,Eh,Ei,gq int32
var Ej,Ek,gr,El,Em,gs,En,Eo,bF,oc,g,od,oe,of,Ep,Eq int32
var og,Er,Es,oh,oi,Et,Eu,Ev,Ew,oj,ok,ol,az,Ex,Ey,Ez int32
var EA,EB,EC,om,ED,EE,EF,on,gt,oo,dl,op,oq,EG,or,EH int32
var EI,EJ,os,EK,EL,ae,cf,a5,et,EM,EN,gu,ot,ou,ov,EO int32
var gv,EP,gw,ow,ox,EQ,ER,gx,oy,oz,oA,ES,ET,oB,cg,cE int32
var cF,gy,oC,oD,ch,oE,oF,oG,oH,oI,EU,eu,dm,V,EV,dn int32
var EW,do,EX,dp,dq,EY,oJ,EZ,ev,E0,E1,E2,E3,oK,E4,ew int32
var E5,E6,E7,E8,oL,E9,ex,Fa,Fb,Fc,Fd,oM,Fe,ey,Ff,Fg int32
var Fh,Fi,oN,oO,oP,ci,oQ,oR,oS,oT,oU,Fj,Fk,Fl,Fm,Fn int32
var oV,E,F,G,Fo,oW,Fp,oX,Fq,oY,Fr,oZ,Fs,o0,Ft,o1 int32
var Fu,o2,Fv,o3,Fw,o4,Fx,o5,Fy,o6,Fz,o7,FA,o8,FB,o9 int32
var FC,pa,FD,pb,FE,pc,FF,pd,FG,pe,FH,gz,ez,gA,aA,pf int32
var gB,FI,bG,a6,FJ,aB,pg,FK,FL,ph,FM,FN,pi,FO,FP,pj int32
var FQ,FR,pk,FS,FT,pl,FU,FV,pm,pn,FW,FX,po,pp,gC,bH int32
var bI,eA,FY,FZ,gD,F0,pq,F1,gE,F2,F3,gF,F4,F5,gG,F6 int32
var F7,gH,F8,F9,gI,Ga,Gb,bJ,pr,Gc,Gd,Ge,dr,ps,eB,Gf int32
var Gg,Gh,Gi,af,cj,a7,eC,Gj,Gk,gJ,pt,pu,pv,Gl,gK,Gm int32
var gL,pw,px,Gn,Go,gM,py,pz,pA,Gp,Gq,pB,ck,cG,cH,gN int32
var pC,pD,cl,pE,pF,pG,pH,pI,Gr,eD,ds,W,Gs,dt,Gt,du int32
var Gu,dv,dw,Gv,pJ,Gw,eE,Gx,Gy,Gz,GA,pK,GB,eF,GC,GD int32
var GE,GF,pL,GG,eG,GH,GI,GJ,GK,pM,GL,eH,GM,GN,GO,GP int32
var pN,pO,pP,cm,pQ,pR,pS,pT,pU,GQ,GR,GS,GT,GU,pV,H int32
var I,J,GV,pW,GW,pX,GX,pY,GY,pZ,GZ,p0,G1,p1,G2,p2 int32
var G3,p3,G5,p4,G6,p5,G7,p6,G8,p7,G9,p8,Ha,p9,Hb,qa int32
var Hc,qb,Hd,qc,He,qd,Hf,qe,Hg,gO,eI,gP,aC,qf,gQ,Hh int32
var bK,a8,Hi,aD,qg,Hj,Hk,qh,Hl,Hm,qi,Hn,Ho,qj,Hp,Hq int32
var qk,Hr,Hs,ql,Ht,Hu,qm,qn,Hv,Hw,qo,qp,gR,bL,bM,eJ int32
var Hx,Hy,gS,Hz,qq,HA,gT,HB,HC,gU,HD,HE,gV,HF,HG,gW int32
var HH,HI,gX,HJ,HK,bN,qr,h,qs,qt,qu,HL,HM,qv,HN,HO int32
var qw,qx,HP,HQ,HR,HS,qy,qz,qA,aE,HT,HU,HV,HW,HX,HY int32
var qB,HZ,H0,H1,qC,gY,qD,dx,qE,qF,H2,qG,H3,H4,H5,qH int32
var H6,H7,ag,cn,a9,eK,H8,H9,gZ,qI,qJ,qK,Ia,g0,Ib,g1 int32
var qL,qM,Ic,Id,g2,qN,qO,qP,Ie,If,qQ,co,cI,cJ,g3,qR int32
var qS,cp,qT,qU,qV,qW,qX,Ig,eL,dy,X,Ih,dz,Ii,dA,Ij int32
var dB,dC,Ik,qY,Il,eM,Im,In,Io,Ip,qZ,Iq,eN,Ir,Is,It int32
var Iu,q0,Iv,eO,Iw,Ix,Iy,Iz,q1,IA,eP,IB,IC,ID,IE,q2 int32
var q3,q4,cq,q5,q6,q7,q8,q9,IF,IG,IH,II,IJ,ra,K,L int32
var N,IK,rb,IL,rc,IM,rd,IN,re,IO,rf,IP,rg,IQ,rh,IR int32
var ri,IS,rj,IT,rk,IU,rl,IV,rm,IW,rn,IX,ro,IY,rp,IZ int32
var rq,I0,rr,I1,rs,I2,rt,I3,g4,eQ,g5,aF,ru,g6,I4,bO int32
var ba,I5,aG,rv,I6,I7,rw,I8,I9,rx,Ja,Jb,ry,Jc,Jd,rz int32
var Je,Jf,rA,Jg,Jh,rB,rC,Ji,Jj,rD,rE,g7,bP,bQ,eR,Jk int32
var Jl,g8,Jm,rF,Jn,g9,Jo,Jp,ha,Jq,Jr,hb,Js,Jt,hc,Ju int32
var Jv,hd,Jw,Jx,bR,rG,Jy,Jz,JA,rH,bb,rI,rJ,aH,JB,JC int32
var JD,JE,JF,JG,rK,JH,JI,he,rL,JJ,JK,rM,JL,JM,JN,bc int32
var rN,rO,aI,JO,JP,JQ,JR,JS,JT,rP,JU,JV,JW,eS,dD,cK int32
var JX,JY,Y,ah,c,rQ,JZ,J0,J1,J2,hf,J3,J4,rR,rS,cL int32
var J5,rT,J6,rU,J7,rV,J8,J9,Ka,Kb,rW,Kc,Kd,hg,Ke,rX int32
var Kf,bd,i,rY,rZ,r0,Kg,Kh,r1,Ki,Kj,r2,r3,Kk,Kl,Km int32
var Kn,r4,r5,r6,aJ,Ko,Kp,Kq,Kr,Ks,Kt,r7,Ku,Kv,Kw,hh int32
var Kx,r8,Ky,Kz,be,j,r9,sa,sb,KA,KB,sc,KC,KD,sd,se int32
var KE,KF,KG,KH,sf,sg,sh,aK,KI,KJ,KK,KL,KM,KN,si,KO int32
var KP,KQ,sj,KR,hi,KS,sk,KT,KU,bf,k,sl,sm,sn,KV,KW int32
var so,KX,KY,sp,sq,KZ,K0,K1,K2,sr,ss,st,aL,K3,K4,K5 int32
var K6,K7,K8,su,K9,La,Lb,dE,sv,Lc,eT,sw,hj,aM,sx,dF int32
var ai,Ld,Le,Lf,hk,hl,bS,sy,Lg,sz,Lh,sA,Li,sB,Lj,sC int32
var Lk,sD,Ll,sE,Lm,sF,Ln,bT,sG,eU,hm,cM,Lo,sH,Lp,sI int32
var sJ,Lq,sK,sL,Lr,sM,sN,Ls,Lt,Lu,sO,Lv,Lw,Lx,Ly,sP int32
var Lz,LA,dG,LB,sQ,hn,LC,sR,cN,LD,sS,sT,LE,sU,LF,sV int32
var LG,LH,LI,LJ,sW,LK,LL,sX,ho,LM,sY,LN,bg,l,sZ,s0 int32
var s1,LO,LP,s2,LQ,LR,s3,s4,LS,LT,LU,LV,s5,s6,s7,aN int32
var LW,LX,LY,LZ,L0,L2,s8,L3,L6,L7,hp,L8,s9,L9,Ma,bh int32
var n,ta,tb,tc,Mb,Mc,td,Md,Me,te,tf,Mf,Mg,Mh,Mi,tg int32
var th,ti,aO,Mj,Mk,Ml,Mm,Mn,Mo,tj,Mp,Mq,Mr,tk,Ms,hq int32
var Mt,tl,Mu,Mv,bi,o,tm,tn,to,Mw,Mx,tp,My,Mz,tq,tr int32
var MA,MB,MC,MD,ts,tt,tu,aP,ME,MF,MG,MH,MI,MJ,tv,MK int32
var ML,MM,dH,MN,MO,MP,cO,MQ,MR,hr,hs,tw,tx,MS,ty,MT int32
var MU,tz,tA,ht,eV,tB,tC,MV,tD,MW,MX,tE,MY,hu,eW,tF int32
var tG,MZ,tH,M0,M1,tI,tJ,M2,M3,M4,tK,eX,eY,M5,tL,tM int32
var tN,M6,tO,M7,M8,tP,tQ,M9,tR,hv,eZ,tS,tT,Na,tU,Nb int32
var Nc,tV,Nd,hw,Ne,tW,cP,Nf,tX,Ng,tY,Nh,Ni,tZ,Nj,Nk int32
var Nl,Nm,hx,t0,Nn,No,hy,bj,t1,t2,aQ,Np,Nq,Nr,Ns,Nt int32
var Nu,t3,Nv,Nw,O,hz,d,t4,hA,t5,cr,Nx,t6,Ny,Nz,t7 int32
var NA,t8,NB,NC,t9,ND,NE,ua,NF,NG,ub,NH,NI,NJ,uc,NK int32
var NL,NM,ud,hB,NN,NO,ue,NP,NQ,uf,NR,ug,NS,uh,ui,NT int32
var bk,uj,uk,aR,NU,NV,NW,NX,NY,NZ,ul,N0,um,N1,aj,P int32
var N2 int32
e0=0
un=m.G0
uo=m.G4
if un-uo<65536{goto aR
}
up=m.G0
m.G0=up-32
bl= -2
if l0==0{aj=bl
goto b
}
uq= *_i32(a,uint32(l0)+32)
if uq==0{aj=bl
goto b
}
ur= *_i32(a,uint32(l0)+36)
if ur==0{aj=bl
goto b
}
b= *_i32(a,uint32(l0)+28)
if b==0{aj=bl
goto b
}
us= *_i32(a,uint32(b))
if us!=l0{aj=bl
goto b
}
bU= *_i32(a,uint32(b)+4)
switch bU-57{case 0,12,16,34,46,56:goto E
case 1,2,3,4,5,6,7,8,9,10,11,13,14,15,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,35,36,37,38,39,40,41,42,43,44,45,47,48,49,50,51,52,53,54,55:aj=bl
goto b
default:}
if bU==666{goto E
}
if bU!=42{aj=bl
goto b
}
E:if 5<uint32(l1){aj=bl
goto b
}
ut= *_i32(a,uint32(l0)+12)
if ut==0{goto F
}
hC= *_i32(a,uint32(l0)+4)
if hC!=0{goto aS
}
aT:if l1==4{goto G
}
if bU!=666{goto G
}
F:uv= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(l0)+24)=uv
P= -2
a:N2=m.G0
m.G0=N2+32
return P
aR:base.Wasm_trap_unreachable()
for{}
b:P=aj
goto a
G:uw= *_i32(a,uint32(l0)+16)
if uw==0{goto aU
}
hD= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=l1
uy= *_i32(a,uint32(b)+20)
if uy!=0{goto aV
}
if hC!=0{cs=bU
cQ=e0
goto m
}
if l1==4{cs=bU
cQ=e0
goto m
}
if l1==5{goto aW
}
hN=0
aX:if 4<hD{goto aY
}
hO=0
aZ:if hD<<1+hO<l1<<1+hN{cs=bU
cQ=e0
goto m
}
uP= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(l0)+24)=uP
P= -5
goto a
aS:uu= *_i32(a,uint32(l0))
if uu==0{goto F
}
goto aT
aU:ux= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(l0)+24)=ux
P= -5
goto a
m:if cs!=42{goto a0
}
uS= *_i32(a,uint32(b)+24)
if uS==0{goto a1
}
uT= *_i32(a,uint32(b)+48)
hP=0
uU= *_i32(a,uint32(b)+136)
if 1<uU{dI=hP
goto z
}
e6= *_i32(a,uint32(b)+132)
if e6<2{dI=hP
goto z
}
if uint32(e6)<6{dI=64
goto z
}
if e6==6{goto a2
}
hQ=192
a3:dI=hQ
z: *_i32(a,uint32(b)+20)=cQ+1
uV= *_i32(a,uint32(b)+8)
hR=dI|(uT<<12-30720)
uW= *_i32(a,uint32(b)+108)
if uW!=0{goto a4
}
dJ=hR
a5:uX=int32(uint32(dJ)>>8)
*_u8(a,uint32(uV+cQ))=uint8(uX)
hS= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=hS+1
uY= *_i32(a,uint32(b)+8)
hT=31
uZ=base.I32_rem_u_s(dJ,hT)
u0=uZ|dJ^hT
*_u8(a,uint32(hS+uY))=uint8(u0)
u1= *_i32(a,uint32(b)+108)
if u1!=0{goto a6
}
a7: *_i32(a,uint32(b)+4)=113
*_i32(a,uint32(l0)+48)=1
aS= *_i32(a,uint32(l0)+28)
Fn15015(m,aS)
a=m.M
h0= *_i32(a,uint32(aS)+20)
h1= *_i32(a,uint32(l0)+16)
if uint32(h0)<uint32(h1){goto a8
}
al=h1
a9:if al==0{goto H
}
if al!=0{goto ba
}
bb:vb= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=vb+al
vc= *_i32(a,uint32(aS)+16)
*_i32(a,uint32(aS)+16)=vc+al
vd= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=vd+al
ve= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=ve-al
h2= *_i32(a,uint32(aS)+20)
*_i32(a,uint32(aS)+20)=h2-al
if h2!=al{goto H
}
vf= *_i32(a,uint32(aS)+8)
*_i32(a,uint32(aS)+16)=vf
H:vg= *_i32(a,uint32(b)+20)
if vg!=0{goto bc
}
vh= *_i32(a,uint32(b)+4)
e7=vh
bd:if e7==57{goto be
}
jJ=e7
bf:switch jJ-69{case 0:goto I
default:case 4:goto J
case 22:goto K
case 34:goto L
}
M:JW= *_i32(a,uint32(l0)+4)
if JW!=0{Y=l0
ah=l1
c=b
goto N
}
eS=l0
dD=l1
cK=b
bg:JX= *_i32(a,uint32(cK)+116)
if JX!=0{Y=eS
ah=dD
c=cK
goto N
}
if dD==0{goto bh
}
JY= *_i32(a,uint32(cK)+4)
if JY==666{O=eS
hz=dD
d=cK
goto A
}
Y=eS
ah=dD
c=cK
N:rQ= *_i32(a,uint32(c)+132)
if rQ==0{goto bi
}
J0= *_i32(a,uint32(c)+136)
switch J0-2{case 0:goto B
case 1:goto n
default:}
MN= *_i32(a,uint32(rQ*12)+uint32(_consts[22]))
MO=m.T0[MN].(func(*base.Module,int32,int32)int32)(m,c,ah)
a=m.M
MP=m.ExcPending
if MP!=0{goto bj
}
cO=MO
C:if cO&-2==2{goto bk
}
bl:if cO&-3==0{goto bm
}
if cO!=1{O=Y
hz=ah
d=c
goto A
}
switch ah-1{case 0:goto bn
default:case 4:goto o
}
eX=0
eY= *_i32(a,uint32(c)+uint32(_consts[23]))
if 14<=eY{goto bo
}
M9=int32(*_u16(a,uint32(c)+uint32(_consts[24])))
tR=int32(int64(M9)|int64(eX<<(uint(eY)%32)))
*_u16(a,uint32(c)+uint32(_consts[24]))=uint16(tR)
hv=tR
eZ=eY+3
bp: *_i32(a,uint32(c)+uint32(_consts[23]))=eZ
if 9<=eZ{goto bq
}
if eZ<=0{goto O
}
tV= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=tV+1
Nd= *_i32(a,uint32(c)+8)
*_u8(a,uint32(tV+Nd))=uint8(hv)
O:hw=0
*_u16(a,uint32(c)+uint32(_consts[24]))=uint16(hw)
Ne= *_i32(a,uint32(c)+uint32(_consts[23]))
*_i32(a,uint32(c)+uint32(_consts[23]))=hw
tW= *_i32(a,uint32(c)+20)
cP=1
*_i32(a,uint32(c)+20)=tW+cP
*_i32(a,uint32(c)+uint32(_consts[25]))=(Ne-cP)&7+cP
Nf= *_i32(a,uint32(c)+8)
*_u8(a,uint32(tW+Nf))=uint8(eX)
tX= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=tX+cP
Ng= *_i32(a,uint32(c)+8)
*_u8(a,uint32(tX+Ng))=uint8(hw)
tY= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=tY+cP
Nh= *_i32(a,uint32(c)+8)
Ni=65535
*_u8(a,uint32(tY+Nh))=uint8(Ni)
tZ= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=tZ+cP
Nj= *_i32(a,uint32(c)+8)
Nk=255
*_u8(a,uint32(tZ+Nj))=uint8(Nk)
Nl= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=Nl+eX
if ah!=3{goto o
}
Nm= *_i32(a,uint32(c)+76)
hx=Nm<<1-2
t0= *_i32(a,uint32(c)+68)
Nn=0
*_u16(a,uint32(hx+t0))=uint16(Nn)
if hx!=0{goto br
}
bs: *_i32(a,uint32(c)+uint32(_consts[26]))=0
No= *_i32(a,uint32(c)+116)
if No!=0{goto o
}
hy=0
*_i32(a,uint32(c)+uint32(_consts[27]))=hy
*_i32(a,uint32(c)+92)=hy
*_i32(a,uint32(c)+108)=hy
o:bj= *_i32(a,uint32(Y)+28)
Fn15015(m,bj)
a=m.M
t1= *_i32(a,uint32(bj)+20)
t2= *_i32(a,uint32(Y)+16)
if uint32(t1)<uint32(t2){goto bt
}
aQ=t2
bu:if aQ==0{goto P
}
if aQ!=0{goto bv
}
bw:Nr= *_i32(a,uint32(Y)+12)
*_i32(a,uint32(Y)+12)=Nr+aQ
Ns= *_i32(a,uint32(bj)+16)
*_i32(a,uint32(bj)+16)=Ns+aQ
Nt= *_i32(a,uint32(Y)+20)
*_i32(a,uint32(Y)+20)=Nt+aQ
Nu= *_i32(a,uint32(Y)+16)
*_i32(a,uint32(Y)+16)=Nu-aQ
t3= *_i32(a,uint32(bj)+20)
*_i32(a,uint32(bj)+20)=t3-aQ
if t3!=aQ{goto P
}
Nv= *_i32(a,uint32(bj)+8)
*_i32(a,uint32(bj)+16)=Nv
P:Nw= *_i32(a,uint32(Y)+16)
if Nw!=0{O=Y
hz=ah
d=c
goto A
}
*_i32(a,uint32(c)+40)= -1
P=0
goto a
aV:hE= *_i32(a,uint32(b)+uint32(_consts[23]))
if hE==16{goto bx
}
if hE<8{goto by
}
hJ= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=hJ+1
uD= *_i32(a,uint32(b)+8)
uE=int32(*_u8(a,uint32(b)+uint32(_consts[24])))
*_u8(a,uint32(hJ+uD))=uint8(uE)
uF=int32(*_u8(a,uint32(b)+uint32(_consts[28])))
*_u16(a,uint32(b)+uint32(_consts[24]))=uint16(uF)
uG= *_i32(a,uint32(b)+uint32(_consts[23]))
hK=uG-8
bz: *_i32(a,uint32(b)+uint32(_consts[23]))=hK
by:e1= *_i32(a,uint32(b)+20)
e2= *_i32(a,uint32(l0)+16)
if uint32(e1)<uint32(e2){goto bA
}
ak=e2
bB:if ak==0{e4=e2
e5=e1
goto Q
}
if ak!=0{goto bC
}
bD:uJ= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=uJ+ak
uK= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=uK+ak
uL= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=uL+ak
uM= *_i32(a,uint32(l0)+16)
e3=uM-ak
*_i32(a,uint32(l0)+16)=e3
hL= *_i32(a,uint32(b)+20)
hM=hL-ak
*_i32(a,uint32(b)+20)=hM
if ak!=hL{e4=e3
e5=hM
goto Q
}
uN= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+16)=uN
e4=e3
e5=0
Q:if e4!=0{goto bE
}
*_i32(a,uint32(b)+40)= -1
P=0
goto a
bx:hF= *_i32(a,uint32(b)+20)
hG=1
*_i32(a,uint32(b)+20)=hF+hG
uz= *_i32(a,uint32(b)+8)
uA=int32(*_u8(a,uint32(b)+uint32(_consts[24])))
*_u8(a,uint32(hF+uz))=uint8(uA)
hH= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=hH+hG
uB= *_i32(a,uint32(b)+8)
uC=int32(*_u8(a,uint32(b)+uint32(_consts[28])))
*_u8(a,uint32(hH+uB))=uint8(uC)
hI=0
*_u16(a,uint32(b)+uint32(_consts[24]))=uint16(hI)
hK=hI
goto bz
bA:ak=e1
goto bB
bC:uH= *_i32(a,uint32(l0)+12)
uI= *_i32(a,uint32(b)+16)
base.MemoryCopy(m,uH,uI,ak)
goto bD
bE:uO= *_i32(a,uint32(b)+4)
cs=uO
cQ=e5
goto m
aW:hN= -9
goto aX
aY:hO= -9
goto aZ
A:if hz!=4{goto bF
}
t4= *_i32(a,uint32(d)+24)
if t4<=0{aj=1
goto b
}
hA= *_i32(a,uint32(O)+48)
if t4==2{goto bG
}
ud= *_i32(a,uint32(d)+20)
hB=1
*_i32(a,uint32(d)+20)=ud+hB
NN= *_i32(a,uint32(d)+8)
NO=int32(uint32(hA)>>24)
*_u8(a,uint32(ud+NN))=uint8(NO)
ue= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=ue+hB
NP= *_i32(a,uint32(d)+8)
NQ=int32(uint32(hA)>>16)
*_u8(a,uint32(ue+NP))=uint8(NQ)
uf= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=uf+hB
NR= *_i32(a,uint32(d)+8)
ug= *_i32(a,uint32(O)+48)
NS=int32(uint32(ug)>>8)
*_u8(a,uint32(uf+NR))=uint8(NS)
uh=ug
bH:ui= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=ui+1
NT= *_i32(a,uint32(d)+8)
*_u8(a,uint32(ui+NT))=uint8(uh)
bk= *_i32(a,uint32(O)+28)
Fn15015(m,bk)
a=m.M
uj= *_i32(a,uint32(bk)+20)
uk= *_i32(a,uint32(O)+16)
if uint32(uj)<uint32(uk){goto bI
}
aR=uk
bJ:if aR==0{goto R
}
if aR!=0{goto bK
}
bL:NW= *_i32(a,uint32(O)+12)
*_i32(a,uint32(O)+12)=NW+aR
NX= *_i32(a,uint32(bk)+16)
*_i32(a,uint32(bk)+16)=NX+aR
NY= *_i32(a,uint32(O)+20)
*_i32(a,uint32(O)+20)=NY+aR
NZ= *_i32(a,uint32(O)+16)
*_i32(a,uint32(O)+16)=NZ-aR
ul= *_i32(a,uint32(bk)+20)
*_i32(a,uint32(bk)+20)=ul-aR
if ul!=aR{goto R
}
N0= *_i32(a,uint32(bk)+8)
*_i32(a,uint32(bk)+16)=N0
R:um= *_i32(a,uint32(d)+24)
if 0<um{goto bM
}
bN:N1= *_i32(a,uint32(d)+20)
aj=base.B2i32(N1==0)
goto b
S: *_i32(a,uint32(b)+40)= -1
P=0
goto a
bO: *_i32(a,uint32(b)+40)= -1
P=0
goto a
bP: *_i32(a,uint32(b)+40)= -1
P=0
goto a
bQ: *_i32(a,uint32(b)+40)= -1
P=0
goto a
L:Jy= *_i32(a,uint32(b)+28)
Jz= *_i32(a,uint32(Jy)+44)
if Jz!=0{goto bR
}
bS: *_i32(a,uint32(b)+4)=113
bc= *_i32(a,uint32(l0)+28)
Fn15015(m,bc)
a=m.M
rN= *_i32(a,uint32(bc)+20)
rO= *_i32(a,uint32(l0)+16)
if uint32(rN)<uint32(rO){goto bT
}
aI=rO
bU:if aI==0{goto T
}
if aI!=0{goto bV
}
bW:JQ= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=JQ+aI
JR= *_i32(a,uint32(bc)+16)
*_i32(a,uint32(bc)+16)=JR+aI
JS= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=JS+aI
JT= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=JT-aI
rP= *_i32(a,uint32(bc)+20)
*_i32(a,uint32(bc)+20)=rP-aI
if rP!=aI{goto T
}
JU= *_i32(a,uint32(bc)+8)
*_i32(a,uint32(bc)+16)=JU
T:JV= *_i32(a,uint32(b)+20)
if JV==0{goto M
}
*_i32(a,uint32(b)+40)= -1
P=0
goto a
K:Gc= *_i32(a,uint32(b)+28)
Gd= *_i32(a,uint32(Gc)+36)
if Gd==0{goto D
}
Ge= *_i32(a,uint32(b)+20)
dr=Ge
bX:ps= *_i32(a,uint32(b)+28)
eB= *_i32(a,uint32(b)+20)
Gf= *_i32(a,uint32(b)+12)
if eB==Gf{goto bY
}
gY=eB
qD=ps
dx=dr
bZ:qE= *_i32(a,uint32(b)+32)
qF=1
*_i32(a,uint32(b)+32)=qE+qF
H2= *_i32(a,uint32(qD)+36)
qG=int32(*_u8(a,uint32(qE+H2)))
*_i32(a,uint32(b)+20)=gY+qF
H3= *_i32(a,uint32(b)+8)
*_u8(a,uint32(H3+gY))=uint8(qG)
if qG!=0{dr=dx
goto bX
}
H4= *_i32(a,uint32(b)+28)
H5= *_i32(a,uint32(H4)+44)
if H5==0{goto D
}
qH= *_i32(a,uint32(b)+20)
if uint32(qH)<=uint32(dx){goto D
}
H6= *_i32(a,uint32(l0)+48)
H7= *_i32(a,uint32(b)+8)
ag=H7+dx
cn=qH-dx
a9=0
if ag==a9{goto b0
}
eK=H6^ -1
if 23<=uint32(cn){goto b1
}
g4=ag
eQ=cn
g5=eK
b2:if 8<=uint32(eQ){goto b3
}
bP=g4
bQ=eQ
eR=g5
b4:if bQ==0{bR=eR
goto c
}
Jk=int32(*_u8(a,uint32(bP)))
Jl= *_i32(a,uint32((Jk^eR)&255<<2)+uint32(_consts[29]))
g8=Jl^int32(uint32(eR)>>8)
if bQ==1{bR=g8
goto c
}
Jm=int32(*_u8(a,uint32(bP)+1))
rF=2
Jn= *_i32(a,uint32((Jm^g8)&255<<(uint(rF)%32))+uint32(_consts[29]))
g9=Jn^int32(uint32(g8)>>8)
if bQ==rF{bR=g9
goto c
}
Jo=int32(*_u8(a,uint32(bP)+2))
Jp= *_i32(a,uint32((Jo^g9)&255<<2)+uint32(_consts[29]))
ha=Jp^int32(uint32(g9)>>8)
if bQ==3{bR=ha
goto c
}
Jq=int32(*_u8(a,uint32(bP)+3))
Jr= *_i32(a,uint32((Jq^ha)&255<<2)+uint32(_consts[29]))
hb=Jr^int32(uint32(ha)>>8)
if bQ==4{bR=hb
goto c
}
Js=int32(*_u8(a,uint32(bP)+4))
Jt= *_i32(a,uint32((Js^hb)&255<<2)+uint32(_consts[29]))
hc=Jt^int32(uint32(hb)>>8)
if bQ==5{bR=hc
goto c
}
Ju=int32(*_u8(a,uint32(bP)+5))
Jv= *_i32(a,uint32((Ju^hc)&255<<2)+uint32(_consts[29]))
hd=Jv^int32(uint32(hc)>>8)
if bQ==6{bR=hd
goto c
}
Jw=int32(*_u8(a,uint32(bP)+6))
Jx= *_i32(a,uint32((Jw^hd)&255<<2)+uint32(_consts[29]))
bR=Jx^int32(uint32(hd)>>8)
c:rG=bR^ -1
b5: *_i32(a,uint32(l0)+48)=rG
D: *_i32(a,uint32(b)+4)=103
goto L
J:CS= *_i32(a,uint32(b)+28)
CT= *_i32(a,uint32(CS)+28)
if CT!=0{goto b6
}
b7: *_i32(a,uint32(b)+4)=91
goto K
I:jK= *_i32(a,uint32(b)+28)
jL= *_i32(a,uint32(jK)+16)
if jL!=0{goto b8
}
b9: *_i32(a,uint32(b)+4)=73
goto J
bc: *_i32(a,uint32(b)+40)= -1
P=0
goto a
a0:if cs!=666{e7=cs
goto bd
}
uQ= *_i32(a,uint32(l0)+4)
if uQ==0{eS=l0
dD=l1
cK=b
goto bg
}
uR= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(l0)+24)=uR
P= -5
goto a
a1: *_i32(a,uint32(b)+4)=113
goto M
a2:hQ=128
goto a3
a4:dJ=hR|32
goto a5
a6:hU= *_i32(a,uint32(b)+20)
dK=1
*_i32(a,uint32(b)+20)=hU+dK
u2= *_i32(a,uint32(b)+8)
hV= *_i32(a,uint32(l0)+48)
u3=int32(uint32(hV)>>24)
*_u8(a,uint32(hU+u2))=uint8(u3)
hW= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=hW+dK
u4= *_i32(a,uint32(b)+8)
u5=int32(uint32(hV)>>16)
*_u8(a,uint32(hW+u4))=uint8(u5)
hX= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=hX+dK
u6= *_i32(a,uint32(b)+8)
hY= *_i32(a,uint32(l0)+48)
u7=int32(uint32(hY)>>8)
*_u8(a,uint32(hX+u6))=uint8(u7)
hZ= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=hZ+dK
u8= *_i32(a,uint32(b)+8)
*_u8(a,uint32(hZ+u8))=uint8(hY)
goto a7
a8:al=h0
goto a9
ba:u9= *_i32(a,uint32(l0)+12)
va= *_i32(a,uint32(aS)+16)
base.MemoryCopy(m,u9,va,al)
goto bb
be: *_i32(a,uint32(l0)+48)=0
h3= *_i32(a,uint32(b)+20)
e8=1
*_i32(a,uint32(b)+20)=h3+e8
vi= *_i32(a,uint32(b)+8)
vj=31
*_u8(a,uint32(h3+vi))=uint8(vj)
h4= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=h4+e8
vk= *_i32(a,uint32(b)+8)
vl=139
*_u8(a,uint32(h4+vk))=uint8(vl)
h5= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=h5+e8
vm= *_i32(a,uint32(b)+8)
vn=8
*_u8(a,uint32(h5+vm))=uint8(vn)
ct= *_i32(a,uint32(b)+28)
if ct==0{goto ca
}
in= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=in+1
io=2
vF= *_i32(a,uint32(b)+8)
vG= *_i32(a,uint32(ct))
ip=0
vH= *_i32(a,uint32(ct)+44)
if vH!=0{goto cb
}
iq=ip
cc:vI= *_i32(a,uint32(ct)+16)
if vI!=0{goto cd
}
ir=0
ce:vJ= *_i32(a,uint32(ct)+28)
if vJ!=0{goto cf
}
is=0
cg:vK= *_i32(a,uint32(ct)+36)
if vK!=0{goto ch
}
it=0
ci:vL=base.B2i32(vG!=ip)|iq|ir|is|it
*_u8(a,uint32(in+vF))=uint8(vL)
iu= *_i32(a,uint32(b)+20)
dL=1
*_i32(a,uint32(b)+20)=iu+dL
vM= *_i32(a,uint32(b)+8)
vN= *_i32(a,uint32(b)+28)
vO= *_i32(a,uint32(vN)+4)
*_u8(a,uint32(iu+vM))=uint8(vO)
iv= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=iv+dL
vP= *_i32(a,uint32(b)+8)
vQ= *_i32(a,uint32(b)+28)
vR= *_i32(a,uint32(vQ)+4)
vS=int32(uint32(vR)>>8)
*_u8(a,uint32(iv+vP))=uint8(vS)
iw= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=iw+dL
vT= *_i32(a,uint32(b)+8)
vU= *_i32(a,uint32(b)+28)
vV=int32(*_u16(a,uint32(vU)+6))
*_u8(a,uint32(iw+vT))=uint8(vV)
ix= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ix+dL
vW= *_i32(a,uint32(b)+8)
vX= *_i32(a,uint32(b)+28)
vY=int32(*_u8(a,uint32(vX)+7))
*_u8(a,uint32(ix+vW))=uint8(vY)
iy= *_i32(a,uint32(b)+132)
if iy!=9{goto cj
}
iC=io
ck:iD= *_i32(a,uint32(b)+20)
iE=1
*_i32(a,uint32(b)+20)=iD+iE
v0= *_i32(a,uint32(b)+8)
*_u8(a,uint32(iD+v0))=uint8(iC)
iF= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=iF+iE
v1= *_i32(a,uint32(b)+8)
v2= *_i32(a,uint32(b)+28)
v3= *_i32(a,uint32(v2)+12)
*_u8(a,uint32(iF+v1))=uint8(v3)
e9= *_i32(a,uint32(b)+28)
v4= *_i32(a,uint32(e9)+16)
if v4!=0{goto cl
}
iJ=e9
cm:wc= *_i32(a,uint32(iJ)+44)
if wc!=0{goto cn
}
co: *_i32(a,uint32(b)+4)=69
*_i32(a,uint32(b)+32)=0
goto I
cp:xE= *_i32(a,uint32(b)+4)
jJ=xE
goto bf
ca:h6= *_i32(a,uint32(b)+20)
cR=1
*_i32(a,uint32(b)+20)=h6+cR
vo= *_i32(a,uint32(b)+8)
cS=0
*_u8(a,uint32(h6+vo))=uint8(cS)
h7= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=h7+cR
vp= *_i32(a,uint32(b)+8)
*_u8(a,uint32(h7+vp))=uint8(cS)
h8= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=h8+cR
vq= *_i32(a,uint32(b)+8)
*_u8(a,uint32(h8+vq))=uint8(cS)
h9= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=h9+cR
vr= *_i32(a,uint32(b)+8)
*_u8(a,uint32(h9+vr))=uint8(cS)
ia= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ia+cR
vs= *_i32(a,uint32(b)+8)
*_u8(a,uint32(ia+vs))=uint8(cS)
ib= *_i32(a,uint32(b)+132)
if ib!=9{goto cq
}
ig=2
cr:ih= *_i32(a,uint32(b)+20)
ii=1
*_i32(a,uint32(b)+20)=ih+ii
vu= *_i32(a,uint32(b)+8)
*_u8(a,uint32(ih+vu))=uint8(ig)
ij= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ij+ii
vv= *_i32(a,uint32(b)+8)
vw=3
*_u8(a,uint32(ij+vv))=uint8(vw)
*_i32(a,uint32(b)+4)=113
aT= *_i32(a,uint32(l0)+28)
Fn15015(m,aT)
a=m.M
ik= *_i32(a,uint32(aT)+20)
il= *_i32(a,uint32(l0)+16)
if uint32(ik)<uint32(il){goto cs
}
am=il
ct:if am==0{goto U
}
if am!=0{goto cu
}
cv:vz= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=vz+am
vA= *_i32(a,uint32(aT)+16)
*_i32(a,uint32(aT)+16)=vA+am
vB= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=vB+am
vC= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=vC-am
im= *_i32(a,uint32(aT)+20)
*_i32(a,uint32(aT)+20)=im-am
if im!=am{goto U
}
vD= *_i32(a,uint32(aT)+8)
*_i32(a,uint32(aT)+16)=vD
U:vE= *_i32(a,uint32(b)+20)
if vE==0{goto cp
}
*_i32(a,uint32(b)+40)= -1
P=0
goto a
cq:ic=4
vt= *_i32(a,uint32(b)+136)
if 1<vt{goto cw
}
id=0
cx:if ib<2{goto cy
}
ie=id
cz:ig=ie
goto cr
cw:id=ic
goto cx
cy:ie=ic
goto cz
cs:am=ik
goto ct
cu:vx= *_i32(a,uint32(l0)+12)
vy= *_i32(a,uint32(aT)+16)
base.MemoryCopy(m,vx,vy,am)
goto cv
cb:iq=io
goto cc
cd:ir=4
goto ce
cf:is=8
goto cg
ch:it=16
goto ci
cj:iz=4
vZ= *_i32(a,uint32(b)+136)
if 1<vZ{goto cA
}
iA=0
cB:if iy<2{goto cC
}
iB=iA
cD:iC=iB
goto ck
cA:iA=iz
goto cB
cC:iB=iz
goto cD
cl:iG= *_i32(a,uint32(b)+20)
iH=1
*_i32(a,uint32(b)+20)=iG+iH
v5= *_i32(a,uint32(b)+8)
v6= *_i32(a,uint32(e9)+20)
*_u8(a,uint32(iG+v5))=uint8(v6)
iI= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=iI+iH
v7= *_i32(a,uint32(b)+8)
v8= *_i32(a,uint32(b)+28)
v9= *_i32(a,uint32(v8)+20)
wa=int32(uint32(v9)>>8)
*_u8(a,uint32(iI+v7))=uint8(wa)
wb= *_i32(a,uint32(b)+28)
iJ=wb
goto cm
cn:wd= *_i32(a,uint32(l0)+48)
Z= *_i32(a,uint32(b)+8)
bV= *_i32(a,uint32(b)+20)
aU=0
if Z==aU{goto cE
}
dM=wd^ -1
if 23<=uint32(bV){goto cF
}
ff=Z
dS=bV
fg=dM
cG:if 8<=uint32(dS){goto cH
}
bn=ff
bo=dS
dT=fg
cI:if bo==0{bp=dT
goto d
}
xq=int32(*_u8(a,uint32(bn)))
xr= *_i32(a,uint32((xq^dT)&255<<2)+uint32(_consts[29]))
fj=xr^int32(uint32(dT)>>8)
if bo==1{bp=fj
goto d
}
xs=int32(*_u8(a,uint32(bn)+1))
jH=2
xt= *_i32(a,uint32((xs^fj)&255<<(uint(jH)%32))+uint32(_consts[29]))
fk=xt^int32(uint32(fj)>>8)
if bo==jH{bp=fk
goto d
}
xu=int32(*_u8(a,uint32(bn)+2))
xv= *_i32(a,uint32((xu^fk)&255<<2)+uint32(_consts[29]))
fl=xv^int32(uint32(fk)>>8)
if bo==3{bp=fl
goto d
}
xw=int32(*_u8(a,uint32(bn)+3))
xx= *_i32(a,uint32((xw^fl)&255<<2)+uint32(_consts[29]))
fm=xx^int32(uint32(fl)>>8)
if bo==4{bp=fm
goto d
}
xy=int32(*_u8(a,uint32(bn)+4))
xz= *_i32(a,uint32((xy^fm)&255<<2)+uint32(_consts[29]))
fn=xz^int32(uint32(fm)>>8)
if bo==5{bp=fn
goto d
}
xA=int32(*_u8(a,uint32(bn)+5))
xB= *_i32(a,uint32((xA^fn)&255<<2)+uint32(_consts[29]))
fo=xB^int32(uint32(fn)>>8)
if bo==6{bp=fo
goto d
}
xC=int32(*_u8(a,uint32(bn)+6))
xD= *_i32(a,uint32((xC^fo)&255<<2)+uint32(_consts[29]))
bp=xD^int32(uint32(fo)>>8)
d:jI=bp^ -1
cJ: *_i32(a,uint32(l0)+48)=jI
goto co
cE:jI=0
goto cJ
cF:if Z&3==0{bW=Z
cu=bV
cv=dM
goto p
}
we=int32(*_u8(a,uint32(Z)))
wf= *_i32(a,uint32((we^dM)&255<<2)+uint32(_consts[29]))
fa=wf^int32(uint32(dM)>>8)
iK=1
iL=Z+iK
iM=bV-iK
if iM==0{goto V
}
if iL&3==0{goto V
}
wg=int32(*_u8(a,uint32(Z)+1))
fb=2
wh= *_i32(a,uint32((wg^fa)&255<<(uint(fb)%32))+uint32(_consts[29]))
fc=wh^int32(uint32(fa)>>8)
iN=Z+fb
iO=bV-fb
if iO==0{goto W
}
if iN&3==0{goto W
}
wi=int32(*_u8(a,uint32(Z)+2))
wj= *_i32(a,uint32((wi^fc)&255<<2)+uint32(_consts[29]))
fd=wj^int32(uint32(fc)>>8)
iP=3
iQ=Z+iP
iR=bV-iP
if iR==0{goto X
}
if iQ&3==0{goto X
}
wk=int32(*_u8(a,uint32(Z)+3))
wl= *_i32(a,uint32((wk^fd)&255<<2)+uint32(_consts[29]))
iS=4
bW=Z+iS
cu=bV-iS
cv=wl^int32(uint32(fd)>>8)
p:fe=base.I32_div_u_s(cu,int32(20))
iT=fe-1
if iT==0{goto cK
}
iU=cv
bX=bW
iV=aU
iW=aU
iX=aU
iY=aU
iZ=iT
cL:wm= *_i32(a,uint32(bX))
dN=wm^iU
cT=22
Q=1020
wn= *_i32(a,uint32(int32(uint32(dN)>>(uint(cT)%32))&Q)+uint32(_consts[30]))
cU=14
wo= *_i32(a,uint32(int32(uint32(dN)>>(uint(cU)%32))&Q)+uint32(_consts[31]))
cV=6
wp= *_i32(a,uint32(int32(uint32(dN)>>(uint(cV)%32))&Q)+uint32(_consts[32]))
cW=255
cX=2
wq= *_i32(a,uint32(dN&cW<<(uint(cX)%32))+uint32(_consts[33]))
i0=wn^(wo^(wp^wq))
wr= *_i32(a,uint32(bX+16))
dO=wr^iY
ws= *_i32(a,uint32(int32(uint32(dO)>>(uint(cT)%32))&Q)+uint32(_consts[30]))
wt= *_i32(a,uint32(int32(uint32(dO)>>(uint(cU)%32))&Q)+uint32(_consts[31]))
wu= *_i32(a,uint32(int32(uint32(dO)>>(uint(cV)%32))&Q)+uint32(_consts[32]))
wv= *_i32(a,uint32(dO&cW<<(uint(cX)%32))+uint32(_consts[33]))
i1=ws^(wt^(wu^wv))
ww= *_i32(a,uint32(bX+12))
dP=ww^iX
wx= *_i32(a,uint32(int32(uint32(dP)>>(uint(cT)%32))&Q)+uint32(_consts[30]))
wy= *_i32(a,uint32(int32(uint32(dP)>>(uint(cU)%32))&Q)+uint32(_consts[31]))
wz= *_i32(a,uint32(int32(uint32(dP)>>(uint(cV)%32))&Q)+uint32(_consts[32]))
wA= *_i32(a,uint32(dP&cW<<(uint(cX)%32))+uint32(_consts[33]))
i2=wx^(wy^(wz^wA))
wB= *_i32(a,uint32(bX+8))
dQ=wB^iV
wC= *_i32(a,uint32(int32(uint32(dQ)>>(uint(cT)%32))&Q)+uint32(_consts[30]))
wD= *_i32(a,uint32(int32(uint32(dQ)>>(uint(cU)%32))&Q)+uint32(_consts[31]))
wE= *_i32(a,uint32(int32(uint32(dQ)>>(uint(cV)%32))&Q)+uint32(_consts[32]))
wF= *_i32(a,uint32(dQ&cW<<(uint(cX)%32))+uint32(_consts[33]))
i3=wC^(wD^(wE^wF))
wG= *_i32(a,uint32(bX+4))
dR=wG^iW
wH= *_i32(a,uint32(int32(uint32(dR)>>(uint(cT)%32))&Q)+uint32(_consts[30]))
wI= *_i32(a,uint32(int32(uint32(dR)>>(uint(cU)%32))&Q)+uint32(_consts[31]))
wJ= *_i32(a,uint32(int32(uint32(dR)>>(uint(cV)%32))&Q)+uint32(_consts[32]))
wK= *_i32(a,uint32(dR&cW<<(uint(cX)%32))+uint32(_consts[33]))
i4=wH^(wI^(wJ^wK))
i5=iZ-1
if i5!=0{iU=i0
bX=bX+20
iV=i3
iW=i4
iX=i2
iY=i1
iZ=i5
goto cL
}
i6=20
bY=bW+fe*i6-i6
i7=i0
i8=i3
i9=i4
ja=i2
jb=i1
cM:wL= *_i32(a,uint32(bY)+16)
wM= *_i32(a,uint32(bY)+12)
wN= *_i32(a,uint32(bY)+8)
wO= *_i32(a,uint32(bY)+4)
wP= *_i32(a,uint32(bY))
jc=wP^i7
p=8
q=255
r=2
wQ= *_i32(a,uint32(jc&q<<(uint(r)%32))+uint32(_consts[29]))
jd=int32(uint32(jc)>>(uint(p)%32))^wQ
wR= *_i32(a,uint32(jd&q<<(uint(r)%32))+uint32(_consts[29]))
je=int32(uint32(jd)>>(uint(p)%32))^wR
wS= *_i32(a,uint32(je&q<<(uint(r)%32))+uint32(_consts[29]))
jf=int32(uint32(je)>>(uint(p)%32))^wS
wT= *_i32(a,uint32(jf&q<<(uint(r)%32))+uint32(_consts[29]))
jg=wO^(wT^i9)^int32(uint32(jf)>>(uint(p)%32))
wU= *_i32(a,uint32(jg&q<<(uint(r)%32))+uint32(_consts[29]))
jh=int32(uint32(jg)>>(uint(p)%32))^wU
wV= *_i32(a,uint32(jh&q<<(uint(r)%32))+uint32(_consts[29]))
ji=int32(uint32(jh)>>(uint(p)%32))^wV
wW= *_i32(a,uint32(ji&q<<(uint(r)%32))+uint32(_consts[29]))
jj=int32(uint32(ji)>>(uint(p)%32))^wW
wX= *_i32(a,uint32(jj&q<<(uint(r)%32))+uint32(_consts[29]))
jk=wN^(wX^i8)^int32(uint32(jj)>>(uint(p)%32))
wY= *_i32(a,uint32(jk&q<<(uint(r)%32))+uint32(_consts[29]))
jl=int32(uint32(jk)>>(uint(p)%32))^wY
wZ= *_i32(a,uint32(jl&q<<(uint(r)%32))+uint32(_consts[29]))
jm=int32(uint32(jl)>>(uint(p)%32))^wZ
w0= *_i32(a,uint32(jm&q<<(uint(r)%32))+uint32(_consts[29]))
jn=int32(uint32(jm)>>(uint(p)%32))^w0
w1= *_i32(a,uint32(jn&q<<(uint(r)%32))+uint32(_consts[29]))
jo=wM^(w1^ja)^int32(uint32(jn)>>(uint(p)%32))
w2= *_i32(a,uint32(jo&q<<(uint(r)%32))+uint32(_consts[29]))
jp=int32(uint32(jo)>>(uint(p)%32))^w2
w3= *_i32(a,uint32(jp&q<<(uint(r)%32))+uint32(_consts[29]))
jq=int32(uint32(jp)>>(uint(p)%32))^w3
w4= *_i32(a,uint32(jq&q<<(uint(r)%32))+uint32(_consts[29]))
jr=int32(uint32(jq)>>(uint(p)%32))^w4
w5= *_i32(a,uint32(jr&q<<(uint(r)%32))+uint32(_consts[29]))
js=wL^(w5^jb)^int32(uint32(jr)>>(uint(p)%32))
w6= *_i32(a,uint32(js&q<<(uint(r)%32))+uint32(_consts[29]))
jt=int32(uint32(js)>>(uint(p)%32))^w6
w7= *_i32(a,uint32(jt&q<<(uint(r)%32))+uint32(_consts[29]))
ju=int32(uint32(jt)>>(uint(p)%32))^w7
w8= *_i32(a,uint32(ju&q<<(uint(r)%32))+uint32(_consts[29]))
jv=int32(uint32(ju)>>(uint(p)%32))^w8
w9= *_i32(a,uint32(jv&q<<(uint(r)%32))+uint32(_consts[29]))
ff=bY+20
dS=cu+fe*-20
fg=int32(uint32(jv)>>(uint(p)%32))^w9
goto cG
V:bW=iL
cu=iM
cv=fa
goto p
W:bW=iN
cu=iO
cv=fc
goto p
X:bW=iQ
cu=iR
cv=fd
goto p
cK:bY=bW
i7=cv
i8=aU
i9=aU
ja=aU
jb=aU
goto cM
cH:an=ff
jw=dS
fh=fg
cN:xa=int32(*_u8(a,uint32(an)))
bm=255
aV=2
xb= *_i32(a,uint32((xa^fh)&bm<<(uint(aV)%32))+uint32(_consts[29]))
ao=8
jx=xb^int32(uint32(fh)>>(uint(ao)%32))
xc=int32(*_u8(a,uint32(an+1)))
xd= *_i32(a,uint32((xc^jx)&bm<<(uint(aV)%32))+uint32(_consts[29]))
jy=int32(uint32(jx)>>(uint(ao)%32))^xd
xe=int32(*_u8(a,uint32(an+aV)))
xf= *_i32(a,uint32((xe^jy)&bm<<(uint(aV)%32))+uint32(_consts[29]))
jz=int32(uint32(jy)>>(uint(ao)%32))^xf
xg=int32(*_u8(a,uint32(an+3)))
xh= *_i32(a,uint32((xg^jz)&bm<<(uint(aV)%32))+uint32(_consts[29]))
jA=int32(uint32(jz)>>(uint(ao)%32))^xh
xi=int32(*_u8(a,uint32(an+4)))
xj= *_i32(a,uint32((xi^jA)&bm<<(uint(aV)%32))+uint32(_consts[29]))
jB=int32(uint32(jA)>>(uint(ao)%32))^xj
xk=int32(*_u8(a,uint32(an+5)))
xl= *_i32(a,uint32((xk^jB)&bm<<(uint(aV)%32))+uint32(_consts[29]))
jC=int32(uint32(jB)>>(uint(ao)%32))^xl
xm=int32(*_u8(a,uint32(an+6)))
xn= *_i32(a,uint32((xm^jC)&bm<<(uint(aV)%32))+uint32(_consts[29]))
jD=int32(uint32(jC)>>(uint(ao)%32))^xn
jE=7
xo=int32(*_u8(a,uint32(an+jE)))
xp= *_i32(a,uint32((xo^jD)&bm<<(uint(aV)%32))+uint32(_consts[29]))
jF=int32(uint32(jD)>>(uint(ao)%32))^xp
jG=an+ao
fi=jw-ao
if uint32(jE)<uint32(fi){an=jG
jw=fi
fh=jF
goto cN
}
bn=jG
bo=fi
dT=jF
goto cI
b8:bZ= *_i32(a,uint32(b)+20)
xF=int32(*_u16(a,uint32(jK)+20))
jM= *_i32(a,uint32(b)+32)
fp=xF-jM
jN= *_i32(a,uint32(b)+12)
if uint32(jN)<uint32(bZ+fp){goto cO
}
c9=bZ
mc=jL
eb=fp
md=jM
cP:if eb!=0{goto cQ
}
cR:Bn= *_i32(a,uint32(b)+20)
fX=Bn+eb
*_i32(a,uint32(b)+20)=fX
Bo= *_i32(a,uint32(b)+28)
Bp= *_i32(a,uint32(Bo)+44)
if Bp==0{goto Y
}
if uint32(fX)<=uint32(c9){goto Y
}
Bq= *_i32(a,uint32(l0)+48)
Br= *_i32(a,uint32(b)+8)
ac=Br+c9
b7=fX-c9
a1=0
if ac==a1{goto cS
}
ec=Bq^ -1
if 23<=uint32(b7){goto cT
}
f3=ac
ei=b7
f4=ec
cU:if 8<=uint32(ei){goto cV
}
bz=f3
bA=ei
ej=f4
cW:if bA==0{bB=ej
goto e
}
CE=int32(*_u8(a,uint32(bz)))
CF= *_i32(a,uint32((CE^ej)&255<<2)+uint32(_consts[29]))
f7=CF^int32(uint32(ej)>>8)
if bA==1{bB=f7
goto e
}
CG=int32(*_u8(a,uint32(bz)+1))
nb=2
CH= *_i32(a,uint32((CG^f7)&255<<(uint(nb)%32))+uint32(_consts[29]))
f8=CH^int32(uint32(f7)>>8)
if bA==nb{bB=f8
goto e
}
CI=int32(*_u8(a,uint32(bz)+2))
CJ= *_i32(a,uint32((CI^f8)&255<<2)+uint32(_consts[29]))
f9=CJ^int32(uint32(f8)>>8)
if bA==3{bB=f9
goto e
}
CK=int32(*_u8(a,uint32(bz)+3))
CL= *_i32(a,uint32((CK^f9)&255<<2)+uint32(_consts[29]))
ga=CL^int32(uint32(f9)>>8)
if bA==4{bB=ga
goto e
}
CM=int32(*_u8(a,uint32(bz)+4))
CN= *_i32(a,uint32((CM^ga)&255<<2)+uint32(_consts[29]))
gb=CN^int32(uint32(ga)>>8)
if bA==5{bB=gb
goto e
}
CO=int32(*_u8(a,uint32(bz)+5))
CP= *_i32(a,uint32((CO^gb)&255<<2)+uint32(_consts[29]))
gc=CP^int32(uint32(gb)>>8)
if bA==6{bB=gc
goto e
}
CQ=int32(*_u8(a,uint32(bz)+6))
CR= *_i32(a,uint32((CQ^gc)&255<<2)+uint32(_consts[29]))
bB=CR^int32(uint32(gc)>>8)
e:nc=bB^ -1
cX: *_i32(a,uint32(l0)+48)=nc
Y: *_i32(a,uint32(b)+32)=0
goto b9
cO:dU=jN-bZ
if dU!=0{goto cY
}
cZ:fq= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+20)=fq
xK= *_i32(a,uint32(b)+28)
xL= *_i32(a,uint32(xK)+44)
if xL==0{goto Z
}
if uint32(fq)<=uint32(bZ){goto Z
}
xM= *_i32(a,uint32(l0)+48)
xN= *_i32(a,uint32(b)+8)
aa=xN+bZ
b0=fq-bZ
aW=0
if aa==aW{goto c0
}
dV=xM^ -1
if 23<=uint32(b0){goto c1
}
fw=aa
d1=b0
fx=dV
c2:if 8<=uint32(d1){goto c3
}
br=fw
bs=d1
d2=fx
c4:if bs==0{bt=d2
goto f
}
y0=int32(*_u8(a,uint32(br)))
y1= *_i32(a,uint32((y0^d2)&255<<2)+uint32(_consts[29]))
fA=y1^int32(uint32(d2)>>8)
if bs==1{bt=fA
goto f
}
y2=int32(*_u8(a,uint32(br)+1))
kL=2
y3= *_i32(a,uint32((y2^fA)&255<<(uint(kL)%32))+uint32(_consts[29]))
fB=y3^int32(uint32(fA)>>8)
if bs==kL{bt=fB
goto f
}
y4=int32(*_u8(a,uint32(br)+2))
y5= *_i32(a,uint32((y4^fB)&255<<2)+uint32(_consts[29]))
fC=y5^int32(uint32(fB)>>8)
if bs==3{bt=fC
goto f
}
y6=int32(*_u8(a,uint32(br)+3))
y7= *_i32(a,uint32((y6^fC)&255<<2)+uint32(_consts[29]))
fD=y7^int32(uint32(fC)>>8)
if bs==4{bt=fD
goto f
}
y8=int32(*_u8(a,uint32(br)+4))
y9= *_i32(a,uint32((y8^fD)&255<<2)+uint32(_consts[29]))
fE=y9^int32(uint32(fD)>>8)
if bs==5{bt=fE
goto f
}
za=int32(*_u8(a,uint32(br)+5))
zb= *_i32(a,uint32((za^fE)&255<<2)+uint32(_consts[29]))
fF=zb^int32(uint32(fE)>>8)
if bs==6{bt=fF
goto f
}
zc=int32(*_u8(a,uint32(br)+6))
zd= *_i32(a,uint32((zc^fF)&255<<2)+uint32(_consts[29]))
bt=zd^int32(uint32(fF)>>8)
f:kM=bt^ -1
c5: *_i32(a,uint32(l0)+48)=kM
Z:ze= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=ze+dU
e= *_i32(a,uint32(l0)+28)
kN= *_i32(a,uint32(e)+uint32(_consts[23]))
if kN==16{goto c6
}
if kN<8{goto c7
}
kS= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=kS+1
zj= *_i32(a,uint32(e)+8)
zk=int32(*_u8(a,uint32(e)+uint32(_consts[24])))
*_u8(a,uint32(kS+zj))=uint8(zk)
zl=int32(*_u8(a,uint32(e)+uint32(_consts[28])))
*_u16(a,uint32(e)+uint32(_consts[24]))=uint16(zl)
zm= *_i32(a,uint32(e)+uint32(_consts[23]))
kT=zm-8
c8: *_i32(a,uint32(e)+uint32(_consts[23]))=kT
c7:kU= *_i32(a,uint32(e)+20)
kV= *_i32(a,uint32(l0)+16)
if uint32(kU)<uint32(kV){goto c9
}
ar=kV
da:if ar==0{goto aa
}
if ar!=0{goto db
}
dc:zp= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=zp+ar
zq= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=zq+ar
zr= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=zr+ar
zs= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=zs-ar
kW= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=kW-ar
if ar!=kW{goto aa
}
zt= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+16)=zt
aa:zu= *_i32(a,uint32(b)+20)
if zu!=0{goto S
}
fG=fp-dU
kX= *_i32(a,uint32(b)+12)
if uint32(kX)<uint32(fG){goto dd
}
mb=fG
de:Bj= *_i32(a,uint32(b)+32)
Bk= *_i32(a,uint32(b)+28)
Bl= *_i32(a,uint32(Bk)+16)
c9=0
mc=Bl
eb=mb
md=Bj
goto cP
cY:xG= *_i32(a,uint32(b)+8)
xH= *_i32(a,uint32(b)+28)
xI= *_i32(a,uint32(xH)+16)
xJ= *_i32(a,uint32(b)+32)
base.MemoryCopy(m,xG+bZ,xI+xJ,dU)
goto cZ
c0:kM=0
goto c5
c1:if aa&3==0{b1=aa
cw=b0
cx=dV
goto q
}
xO=int32(*_u8(a,uint32(aa)))
xP= *_i32(a,uint32((xO^dV)&255<<2)+uint32(_consts[29]))
fr=xP^int32(uint32(dV)>>8)
jO=1
jP=aa+jO
jQ=b0-jO
if jQ==0{goto ab
}
if jP&3==0{goto ab
}
xQ=int32(*_u8(a,uint32(aa)+1))
fs=2
xR= *_i32(a,uint32((xQ^fr)&255<<(uint(fs)%32))+uint32(_consts[29]))
ft=xR^int32(uint32(fr)>>8)
jR=aa+fs
jS=b0-fs
if jS==0{goto ac
}
if jR&3==0{goto ac
}
xS=int32(*_u8(a,uint32(aa)+2))
xT= *_i32(a,uint32((xS^ft)&255<<2)+uint32(_consts[29]))
fu=xT^int32(uint32(ft)>>8)
jT=3
jU=aa+jT
jV=b0-jT
if jV==0{goto ad
}
if jU&3==0{goto ad
}
xU=int32(*_u8(a,uint32(aa)+3))
xV= *_i32(a,uint32((xU^fu)&255<<2)+uint32(_consts[29]))
jW=4
b1=aa+jW
cw=b0-jW
cx=xV^int32(uint32(fu)>>8)
q:fv=base.I32_div_u_s(cw,int32(20))
jX=fv-1
if jX==0{goto df
}
jY=cx
b2=b1
jZ=aW
j0=aW
j1=aW
j2=aW
j3=jX
dg:xW= *_i32(a,uint32(b2))
dW=xW^jY
cY=22
R=1020
xX= *_i32(a,uint32(int32(uint32(dW)>>(uint(cY)%32))&R)+uint32(_consts[30]))
cZ=14
xY= *_i32(a,uint32(int32(uint32(dW)>>(uint(cZ)%32))&R)+uint32(_consts[31]))
c0=6
xZ= *_i32(a,uint32(int32(uint32(dW)>>(uint(c0)%32))&R)+uint32(_consts[32]))
c1=255
c2=2
x0= *_i32(a,uint32(dW&c1<<(uint(c2)%32))+uint32(_consts[33]))
j4=xX^(xY^(xZ^x0))
x1= *_i32(a,uint32(b2+16))
dX=x1^j2
x2= *_i32(a,uint32(int32(uint32(dX)>>(uint(cY)%32))&R)+uint32(_consts[30]))
x3= *_i32(a,uint32(int32(uint32(dX)>>(uint(cZ)%32))&R)+uint32(_consts[31]))
x4= *_i32(a,uint32(int32(uint32(dX)>>(uint(c0)%32))&R)+uint32(_consts[32]))
x5= *_i32(a,uint32(dX&c1<<(uint(c2)%32))+uint32(_consts[33]))
j5=x2^(x3^(x4^x5))
x6= *_i32(a,uint32(b2+12))
dY=x6^j1
x7= *_i32(a,uint32(int32(uint32(dY)>>(uint(cY)%32))&R)+uint32(_consts[30]))
x8= *_i32(a,uint32(int32(uint32(dY)>>(uint(cZ)%32))&R)+uint32(_consts[31]))
x9= *_i32(a,uint32(int32(uint32(dY)>>(uint(c0)%32))&R)+uint32(_consts[32]))
ya= *_i32(a,uint32(dY&c1<<(uint(c2)%32))+uint32(_consts[33]))
j6=x7^(x8^(x9^ya))
yb= *_i32(a,uint32(b2+8))
dZ=yb^jZ
yc= *_i32(a,uint32(int32(uint32(dZ)>>(uint(cY)%32))&R)+uint32(_consts[30]))
yd= *_i32(a,uint32(int32(uint32(dZ)>>(uint(cZ)%32))&R)+uint32(_consts[31]))
ye= *_i32(a,uint32(int32(uint32(dZ)>>(uint(c0)%32))&R)+uint32(_consts[32]))
yf= *_i32(a,uint32(dZ&c1<<(uint(c2)%32))+uint32(_consts[33]))
j7=yc^(yd^(ye^yf))
yg= *_i32(a,uint32(b2+4))
d0=yg^j0
yh= *_i32(a,uint32(int32(uint32(d0)>>(uint(cY)%32))&R)+uint32(_consts[30]))
yi= *_i32(a,uint32(int32(uint32(d0)>>(uint(cZ)%32))&R)+uint32(_consts[31]))
yj= *_i32(a,uint32(int32(uint32(d0)>>(uint(c0)%32))&R)+uint32(_consts[32]))
yk= *_i32(a,uint32(d0&c1<<(uint(c2)%32))+uint32(_consts[33]))
j8=yh^(yi^(yj^yk))
j9=j3-1
if j9!=0{jY=j4
b2=b2+20
jZ=j7
j0=j8
j1=j6
j2=j5
j3=j9
goto dg
}
ka=20
b3=b1+fv*ka-ka
kb=j4
kc=j7
kd=j8
ke=j6
kf=j5
dh:yl= *_i32(a,uint32(b3)+16)
ym= *_i32(a,uint32(b3)+12)
yn= *_i32(a,uint32(b3)+8)
yo= *_i32(a,uint32(b3)+4)
yp= *_i32(a,uint32(b3))
kg=yp^kb
s=8
t=255
u=2
yq= *_i32(a,uint32(kg&t<<(uint(u)%32))+uint32(_consts[29]))
kh=int32(uint32(kg)>>(uint(s)%32))^yq
yr= *_i32(a,uint32(kh&t<<(uint(u)%32))+uint32(_consts[29]))
ki=int32(uint32(kh)>>(uint(s)%32))^yr
ys= *_i32(a,uint32(ki&t<<(uint(u)%32))+uint32(_consts[29]))
kj=int32(uint32(ki)>>(uint(s)%32))^ys
yt= *_i32(a,uint32(kj&t<<(uint(u)%32))+uint32(_consts[29]))
kk=yo^(yt^kd)^int32(uint32(kj)>>(uint(s)%32))
yu= *_i32(a,uint32(kk&t<<(uint(u)%32))+uint32(_consts[29]))
kl=int32(uint32(kk)>>(uint(s)%32))^yu
yv= *_i32(a,uint32(kl&t<<(uint(u)%32))+uint32(_consts[29]))
km=int32(uint32(kl)>>(uint(s)%32))^yv
yw= *_i32(a,uint32(km&t<<(uint(u)%32))+uint32(_consts[29]))
kn=int32(uint32(km)>>(uint(s)%32))^yw
yx= *_i32(a,uint32(kn&t<<(uint(u)%32))+uint32(_consts[29]))
ko=yn^(yx^kc)^int32(uint32(kn)>>(uint(s)%32))
yy= *_i32(a,uint32(ko&t<<(uint(u)%32))+uint32(_consts[29]))
kp=int32(uint32(ko)>>(uint(s)%32))^yy
yz= *_i32(a,uint32(kp&t<<(uint(u)%32))+uint32(_consts[29]))
kq=int32(uint32(kp)>>(uint(s)%32))^yz
yA= *_i32(a,uint32(kq&t<<(uint(u)%32))+uint32(_consts[29]))
kr=int32(uint32(kq)>>(uint(s)%32))^yA
yB= *_i32(a,uint32(kr&t<<(uint(u)%32))+uint32(_consts[29]))
ks=ym^(yB^ke)^int32(uint32(kr)>>(uint(s)%32))
yC= *_i32(a,uint32(ks&t<<(uint(u)%32))+uint32(_consts[29]))
kt=int32(uint32(ks)>>(uint(s)%32))^yC
yD= *_i32(a,uint32(kt&t<<(uint(u)%32))+uint32(_consts[29]))
ku=int32(uint32(kt)>>(uint(s)%32))^yD
yE= *_i32(a,uint32(ku&t<<(uint(u)%32))+uint32(_consts[29]))
kv=int32(uint32(ku)>>(uint(s)%32))^yE
yF= *_i32(a,uint32(kv&t<<(uint(u)%32))+uint32(_consts[29]))
kw=yl^(yF^kf)^int32(uint32(kv)>>(uint(s)%32))
yG= *_i32(a,uint32(kw&t<<(uint(u)%32))+uint32(_consts[29]))
kx=int32(uint32(kw)>>(uint(s)%32))^yG
yH= *_i32(a,uint32(kx&t<<(uint(u)%32))+uint32(_consts[29]))
ky=int32(uint32(kx)>>(uint(s)%32))^yH
yI= *_i32(a,uint32(ky&t<<(uint(u)%32))+uint32(_consts[29]))
kz=int32(uint32(ky)>>(uint(s)%32))^yI
yJ= *_i32(a,uint32(kz&t<<(uint(u)%32))+uint32(_consts[29]))
fw=b3+20
d1=cw+fv*-20
fx=int32(uint32(kz)>>(uint(s)%32))^yJ
goto c2
ab:b1=jP
cw=jQ
cx=fr
goto q
ac:b1=jR
cw=jS
cx=ft
goto q
ad:b1=jU
cw=jV
cx=fu
goto q
df:b3=b1
kb=cx
kc=aW
kd=aW
ke=aW
kf=aW
goto dh
c3:ap=fw
kA=d1
fy=fx
di:yK=int32(*_u8(a,uint32(ap)))
bq=255
aX=2
yL= *_i32(a,uint32((yK^fy)&bq<<(uint(aX)%32))+uint32(_consts[29]))
aq=8
kB=yL^int32(uint32(fy)>>(uint(aq)%32))
yM=int32(*_u8(a,uint32(ap+1)))
yN= *_i32(a,uint32((yM^kB)&bq<<(uint(aX)%32))+uint32(_consts[29]))
kC=int32(uint32(kB)>>(uint(aq)%32))^yN
yO=int32(*_u8(a,uint32(ap+aX)))
yP= *_i32(a,uint32((yO^kC)&bq<<(uint(aX)%32))+uint32(_consts[29]))
kD=int32(uint32(kC)>>(uint(aq)%32))^yP
yQ=int32(*_u8(a,uint32(ap+3)))
yR= *_i32(a,uint32((yQ^kD)&bq<<(uint(aX)%32))+uint32(_consts[29]))
kE=int32(uint32(kD)>>(uint(aq)%32))^yR
yS=int32(*_u8(a,uint32(ap+4)))
yT= *_i32(a,uint32((yS^kE)&bq<<(uint(aX)%32))+uint32(_consts[29]))
kF=int32(uint32(kE)>>(uint(aq)%32))^yT
yU=int32(*_u8(a,uint32(ap+5)))
yV= *_i32(a,uint32((yU^kF)&bq<<(uint(aX)%32))+uint32(_consts[29]))
kG=int32(uint32(kF)>>(uint(aq)%32))^yV
yW=int32(*_u8(a,uint32(ap+6)))
yX= *_i32(a,uint32((yW^kG)&bq<<(uint(aX)%32))+uint32(_consts[29]))
kH=int32(uint32(kG)>>(uint(aq)%32))^yX
kI=7
yY=int32(*_u8(a,uint32(ap+kI)))
yZ= *_i32(a,uint32((yY^kH)&bq<<(uint(aX)%32))+uint32(_consts[29]))
kJ=int32(uint32(kH)>>(uint(aq)%32))^yZ
kK=ap+aq
fz=kA-aq
if uint32(kI)<uint32(fz){ap=kK
kA=fz
fy=kJ
goto di
}
br=kK
bs=fz
d2=kJ
goto c4
c6:kO= *_i32(a,uint32(e)+20)
kP=1
*_i32(a,uint32(e)+20)=kO+kP
zf= *_i32(a,uint32(e)+8)
zg=int32(*_u8(a,uint32(e)+uint32(_consts[24])))
*_u8(a,uint32(kO+zf))=uint8(zg)
kQ= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=kQ+kP
zh= *_i32(a,uint32(e)+8)
zi=int32(*_u8(a,uint32(e)+uint32(_consts[28])))
*_u8(a,uint32(kQ+zh))=uint8(zi)
kR=0
*_u16(a,uint32(e)+uint32(_consts[24]))=uint16(kR)
kT=kR
goto c8
c9:ar=kU
goto da
db:zn= *_i32(a,uint32(l0)+12)
zo= *_i32(a,uint32(e)+16)
base.MemoryCopy(m,zn,zo,ar)
goto dc
dd:c3=kX
kY=fG
dj:if c3!=0{goto dk
}
dl:aY= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+20)=aY
zz= *_i32(a,uint32(b)+28)
zA= *_i32(a,uint32(zz)+44)
if zA==0{goto ae
}
if aY==0{goto ae
}
zB= *_i32(a,uint32(l0)+48)
ab= *_i32(a,uint32(b)+8)
aZ=0
if ab==aZ{goto dm
}
d3=zB^ -1
if 23<=uint32(aY){goto dn
}
fM=ab
d9=aY
fN=d3
do:if 8<=uint32(d9){goto dp
}
bv=fM
bw=d9
ea=fN
dq:if bw==0{bx=ea
goto g
}
AO=int32(*_u8(a,uint32(bv)))
AP= *_i32(a,uint32((AO^ea)&255<<2)+uint32(_consts[29]))
fQ=AP^int32(uint32(ea)>>8)
if bw==1{bx=fQ
goto g
}
AQ=int32(*_u8(a,uint32(bv)+1))
lW=2
AR= *_i32(a,uint32((AQ^fQ)&255<<(uint(lW)%32))+uint32(_consts[29]))
fR=AR^int32(uint32(fQ)>>8)
if bw==lW{bx=fR
goto g
}
AS=int32(*_u8(a,uint32(bv)+2))
AT= *_i32(a,uint32((AS^fR)&255<<2)+uint32(_consts[29]))
fS=AT^int32(uint32(fR)>>8)
if bw==3{bx=fS
goto g
}
AU=int32(*_u8(a,uint32(bv)+3))
AV= *_i32(a,uint32((AU^fS)&255<<2)+uint32(_consts[29]))
fT=AV^int32(uint32(fS)>>8)
if bw==4{bx=fT
goto g
}
AW=int32(*_u8(a,uint32(bv)+4))
AX= *_i32(a,uint32((AW^fT)&255<<2)+uint32(_consts[29]))
fU=AX^int32(uint32(fT)>>8)
if bw==5{bx=fU
goto g
}
AY=int32(*_u8(a,uint32(bv)+5))
AZ= *_i32(a,uint32((AY^fU)&255<<2)+uint32(_consts[29]))
fV=AZ^int32(uint32(fU)>>8)
if bw==6{bx=fV
goto g
}
A0=int32(*_u8(a,uint32(bv)+6))
A1= *_i32(a,uint32((A0^fV)&255<<2)+uint32(_consts[29]))
bx=A1^int32(uint32(fV)>>8)
g:lX=bx^ -1
dr: *_i32(a,uint32(l0)+48)=lX
ae:A2= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=A2+c3
f= *_i32(a,uint32(l0)+28)
lY= *_i32(a,uint32(f)+uint32(_consts[23]))
if lY==16{goto ds
}
if lY<8{goto dt
}
l5= *_i32(a,uint32(f)+20)
*_i32(a,uint32(f)+20)=l5+1
A7= *_i32(a,uint32(f)+8)
A8=int32(*_u8(a,uint32(f)+uint32(_consts[24])))
*_u8(a,uint32(l5+A7))=uint8(A8)
A9=int32(*_u8(a,uint32(f)+uint32(_consts[28])))
*_u16(a,uint32(f)+uint32(_consts[24]))=uint16(A9)
Ba= *_i32(a,uint32(f)+uint32(_consts[23]))
l6=Ba-8
du: *_i32(a,uint32(f)+uint32(_consts[23]))=l6
dt:l7= *_i32(a,uint32(f)+20)
l8= *_i32(a,uint32(l0)+16)
if uint32(l7)<uint32(l8){goto dv
}
au=l8
dw:if au==0{goto af
}
if au!=0{goto dx
}
dy:Bd= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=Bd+au
Be= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=Be+au
Bf= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=Bf+au
Bg= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=Bg-au
l9= *_i32(a,uint32(f)+20)
*_i32(a,uint32(f)+20)=l9-au
if au!=l9{goto af
}
Bh= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+16)=Bh
af:Bi= *_i32(a,uint32(b)+20)
if Bi!=0{goto S
}
fW=kY-c3
ma= *_i32(a,uint32(b)+12)
if uint32(ma)<uint32(fW){c3=ma
kY=fW
goto dj
}
mb=fW
goto de
dk:zv= *_i32(a,uint32(b)+8)
zw= *_i32(a,uint32(b)+28)
zx= *_i32(a,uint32(zw)+16)
zy= *_i32(a,uint32(b)+32)
base.MemoryCopy(m,zv,zx+zy,c3)
goto dl
dm:lX=0
goto dr
dn:if ab&3==0{b4=ab
cy=aY
cz=d3
goto r
}
zC=int32(*_u8(a,uint32(ab)))
zD= *_i32(a,uint32((zC^d3)&255<<2)+uint32(_consts[29]))
fH=zD^int32(uint32(d3)>>8)
kZ=1
k0=ab+kZ
k1=aY-kZ
if k1==0{goto ag
}
if k0&3==0{goto ag
}
zE=int32(*_u8(a,uint32(ab)+1))
fI=2
zF= *_i32(a,uint32((zE^fH)&255<<(uint(fI)%32))+uint32(_consts[29]))
fJ=zF^int32(uint32(fH)>>8)
k2=ab+fI
k3=aY-fI
if k3==0{goto ah
}
if k2&3==0{goto ah
}
zG=int32(*_u8(a,uint32(ab)+2))
zH= *_i32(a,uint32((zG^fJ)&255<<2)+uint32(_consts[29]))
fK=zH^int32(uint32(fJ)>>8)
k4=3
k5=ab+k4
k6=aY-k4
if k6==0{goto ai
}
if k5&3==0{goto ai
}
zI=int32(*_u8(a,uint32(ab)+3))
zJ= *_i32(a,uint32((zI^fK)&255<<2)+uint32(_consts[29]))
k7=4
b4=ab+k7
cy=aY-k7
cz=zJ^int32(uint32(fK)>>8)
r:fL=base.I32_div_u_s(cy,int32(20))
k8=fL-1
if k8==0{goto dz
}
k9=cz
b5=b4
la=aZ
lb=aZ
lc=aZ
ld=aZ
le=k8
dA:zK= *_i32(a,uint32(b5))
d4=zK^k9
c4=22
S=1020
zL= *_i32(a,uint32(int32(uint32(d4)>>(uint(c4)%32))&S)+uint32(_consts[30]))
c5=14
zM= *_i32(a,uint32(int32(uint32(d4)>>(uint(c5)%32))&S)+uint32(_consts[31]))
c6=6
zN= *_i32(a,uint32(int32(uint32(d4)>>(uint(c6)%32))&S)+uint32(_consts[32]))
c7=255
c8=2
zO= *_i32(a,uint32(d4&c7<<(uint(c8)%32))+uint32(_consts[33]))
lf=zL^(zM^(zN^zO))
zP= *_i32(a,uint32(b5+16))
d5=zP^ld
zQ= *_i32(a,uint32(int32(uint32(d5)>>(uint(c4)%32))&S)+uint32(_consts[30]))
zR= *_i32(a,uint32(int32(uint32(d5)>>(uint(c5)%32))&S)+uint32(_consts[31]))
zS= *_i32(a,uint32(int32(uint32(d5)>>(uint(c6)%32))&S)+uint32(_consts[32]))
zT= *_i32(a,uint32(d5&c7<<(uint(c8)%32))+uint32(_consts[33]))
lg=zQ^(zR^(zS^zT))
zU= *_i32(a,uint32(b5+12))
d6=zU^lc
zV= *_i32(a,uint32(int32(uint32(d6)>>(uint(c4)%32))&S)+uint32(_consts[30]))
zW= *_i32(a,uint32(int32(uint32(d6)>>(uint(c5)%32))&S)+uint32(_consts[31]))
zX= *_i32(a,uint32(int32(uint32(d6)>>(uint(c6)%32))&S)+uint32(_consts[32]))
zY= *_i32(a,uint32(d6&c7<<(uint(c8)%32))+uint32(_consts[33]))
lh=zV^(zW^(zX^zY))
zZ= *_i32(a,uint32(b5+8))
d7=zZ^la
z0= *_i32(a,uint32(int32(uint32(d7)>>(uint(c4)%32))&S)+uint32(_consts[30]))
z1= *_i32(a,uint32(int32(uint32(d7)>>(uint(c5)%32))&S)+uint32(_consts[31]))
z2= *_i32(a,uint32(int32(uint32(d7)>>(uint(c6)%32))&S)+uint32(_consts[32]))
z3= *_i32(a,uint32(d7&c7<<(uint(c8)%32))+uint32(_consts[33]))
li=z0^(z1^(z2^z3))
z4= *_i32(a,uint32(b5+4))
d8=z4^lb
z5= *_i32(a,uint32(int32(uint32(d8)>>(uint(c4)%32))&S)+uint32(_consts[30]))
z6= *_i32(a,uint32(int32(uint32(d8)>>(uint(c5)%32))&S)+uint32(_consts[31]))
z7= *_i32(a,uint32(int32(uint32(d8)>>(uint(c6)%32))&S)+uint32(_consts[32]))
z8= *_i32(a,uint32(d8&c7<<(uint(c8)%32))+uint32(_consts[33]))
lj=z5^(z6^(z7^z8))
lk=le-1
if lk!=0{k9=lf
b5=b5+20
la=li
lb=lj
lc=lh
ld=lg
le=lk
goto dA
}
ll=20
b6=b4+fL*ll-ll
lm=lf
ln=li
lo=lj
lp=lh
lq=lg
dB:z9= *_i32(a,uint32(b6)+16)
Aa= *_i32(a,uint32(b6)+12)
Ab= *_i32(a,uint32(b6)+8)
Ac= *_i32(a,uint32(b6)+4)
Ad= *_i32(a,uint32(b6))
lr=Ad^lm
v=8
w=255
x=2
Ae= *_i32(a,uint32(lr&w<<(uint(x)%32))+uint32(_consts[29]))
ls=int32(uint32(lr)>>(uint(v)%32))^Ae
Af= *_i32(a,uint32(ls&w<<(uint(x)%32))+uint32(_consts[29]))
lt=int32(uint32(ls)>>(uint(v)%32))^Af
Ag= *_i32(a,uint32(lt&w<<(uint(x)%32))+uint32(_consts[29]))
lu=int32(uint32(lt)>>(uint(v)%32))^Ag
Ah= *_i32(a,uint32(lu&w<<(uint(x)%32))+uint32(_consts[29]))
lv=Ac^(Ah^lo)^int32(uint32(lu)>>(uint(v)%32))
Ai= *_i32(a,uint32(lv&w<<(uint(x)%32))+uint32(_consts[29]))
lw=int32(uint32(lv)>>(uint(v)%32))^Ai
Aj= *_i32(a,uint32(lw&w<<(uint(x)%32))+uint32(_consts[29]))
lx=int32(uint32(lw)>>(uint(v)%32))^Aj
Ak= *_i32(a,uint32(lx&w<<(uint(x)%32))+uint32(_consts[29]))
ly=int32(uint32(lx)>>(uint(v)%32))^Ak
Al= *_i32(a,uint32(ly&w<<(uint(x)%32))+uint32(_consts[29]))
lz=Ab^(Al^ln)^int32(uint32(ly)>>(uint(v)%32))
Am= *_i32(a,uint32(lz&w<<(uint(x)%32))+uint32(_consts[29]))
lA=int32(uint32(lz)>>(uint(v)%32))^Am
An= *_i32(a,uint32(lA&w<<(uint(x)%32))+uint32(_consts[29]))
lB=int32(uint32(lA)>>(uint(v)%32))^An
Ao= *_i32(a,uint32(lB&w<<(uint(x)%32))+uint32(_consts[29]))
lC=int32(uint32(lB)>>(uint(v)%32))^Ao
Ap= *_i32(a,uint32(lC&w<<(uint(x)%32))+uint32(_consts[29]))
lD=Aa^(Ap^lp)^int32(uint32(lC)>>(uint(v)%32))
Aq= *_i32(a,uint32(lD&w<<(uint(x)%32))+uint32(_consts[29]))
lE=int32(uint32(lD)>>(uint(v)%32))^Aq
Ar= *_i32(a,uint32(lE&w<<(uint(x)%32))+uint32(_consts[29]))
lF=int32(uint32(lE)>>(uint(v)%32))^Ar
As= *_i32(a,uint32(lF&w<<(uint(x)%32))+uint32(_consts[29]))
lG=int32(uint32(lF)>>(uint(v)%32))^As
At= *_i32(a,uint32(lG&w<<(uint(x)%32))+uint32(_consts[29]))
lH=z9^(At^lq)^int32(uint32(lG)>>(uint(v)%32))
Au= *_i32(a,uint32(lH&w<<(uint(x)%32))+uint32(_consts[29]))
lI=int32(uint32(lH)>>(uint(v)%32))^Au
Av= *_i32(a,uint32(lI&w<<(uint(x)%32))+uint32(_consts[29]))
lJ=int32(uint32(lI)>>(uint(v)%32))^Av
Aw= *_i32(a,uint32(lJ&w<<(uint(x)%32))+uint32(_consts[29]))
lK=int32(uint32(lJ)>>(uint(v)%32))^Aw
Ax= *_i32(a,uint32(lK&w<<(uint(x)%32))+uint32(_consts[29]))
fM=b6+20
d9=cy+fL*-20
fN=int32(uint32(lK)>>(uint(v)%32))^Ax
goto do
ag:b4=k0
cy=k1
cz=fH
goto r
ah:b4=k2
cy=k3
cz=fJ
goto r
ai:b4=k5
cy=k6
cz=fK
goto r
dz:b6=b4
lm=cz
ln=aZ
lo=aZ
lp=aZ
lq=aZ
goto dB
dp:as=fM
lL=d9
fO=fN
dC:Ay=int32(*_u8(a,uint32(as)))
bu=255
a0=2
Az= *_i32(a,uint32((Ay^fO)&bu<<(uint(a0)%32))+uint32(_consts[29]))
at=8
lM=Az^int32(uint32(fO)>>(uint(at)%32))
AA=int32(*_u8(a,uint32(as+1)))
AB= *_i32(a,uint32((AA^lM)&bu<<(uint(a0)%32))+uint32(_consts[29]))
lN=int32(uint32(lM)>>(uint(at)%32))^AB
AC=int32(*_u8(a,uint32(as+a0)))
AD= *_i32(a,uint32((AC^lN)&bu<<(uint(a0)%32))+uint32(_consts[29]))
lO=int32(uint32(lN)>>(uint(at)%32))^AD
AE=int32(*_u8(a,uint32(as+3)))
AF= *_i32(a,uint32((AE^lO)&bu<<(uint(a0)%32))+uint32(_consts[29]))
lP=int32(uint32(lO)>>(uint(at)%32))^AF
AG=int32(*_u8(a,uint32(as+4)))
AH= *_i32(a,uint32((AG^lP)&bu<<(uint(a0)%32))+uint32(_consts[29]))
lQ=int32(uint32(lP)>>(uint(at)%32))^AH
AI=int32(*_u8(a,uint32(as+5)))
AJ= *_i32(a,uint32((AI^lQ)&bu<<(uint(a0)%32))+uint32(_consts[29]))
lR=int32(uint32(lQ)>>(uint(at)%32))^AJ
AK=int32(*_u8(a,uint32(as+6)))
AL= *_i32(a,uint32((AK^lR)&bu<<(uint(a0)%32))+uint32(_consts[29]))
lS=int32(uint32(lR)>>(uint(at)%32))^AL
lT=7
AM=int32(*_u8(a,uint32(as+lT)))
AN= *_i32(a,uint32((AM^lS)&bu<<(uint(a0)%32))+uint32(_consts[29]))
lU=int32(uint32(lS)>>(uint(at)%32))^AN
lV=as+at
fP=lL-at
if uint32(lT)<uint32(fP){as=lV
lL=fP
fO=lU
goto dC
}
bv=lV
bw=fP
ea=lU
goto dq
ds:lZ= *_i32(a,uint32(f)+20)
l2=1
*_i32(a,uint32(f)+20)=lZ+l2
A3= *_i32(a,uint32(f)+8)
A4=int32(*_u8(a,uint32(f)+uint32(_consts[24])))
*_u8(a,uint32(lZ+A3))=uint8(A4)
l3= *_i32(a,uint32(f)+20)
*_i32(a,uint32(f)+20)=l3+l2
A5= *_i32(a,uint32(f)+8)
A6=int32(*_u8(a,uint32(f)+uint32(_consts[28])))
*_u8(a,uint32(l3+A5))=uint8(A6)
l4=0
*_u16(a,uint32(f)+uint32(_consts[24]))=uint16(l4)
l6=l4
goto du
dv:au=l7
goto dw
dx:Bb= *_i32(a,uint32(l0)+12)
Bc= *_i32(a,uint32(f)+16)
base.MemoryCopy(m,Bb,Bc,au)
goto dy
cQ:Bm= *_i32(a,uint32(b)+8)
base.MemoryCopy(m,Bm+c9,mc+md,eb)
goto cR
cS:nc=0
goto cX
cT:if ac&3==0{b8=ac
cA=b7
cB=ec
goto s
}
Bs=int32(*_u8(a,uint32(ac)))
Bt= *_i32(a,uint32((Bs^ec)&255<<2)+uint32(_consts[29]))
fY=Bt^int32(uint32(ec)>>8)
me=1
mf=ac+me
mg=b7-me
if mg==0{goto aj
}
if mf&3==0{goto aj
}
Bu=int32(*_u8(a,uint32(ac)+1))
fZ=2
Bv= *_i32(a,uint32((Bu^fY)&255<<(uint(fZ)%32))+uint32(_consts[29]))
f0=Bv^int32(uint32(fY)>>8)
mh=ac+fZ
mi=b7-fZ
if mi==0{goto ak
}
if mh&3==0{goto ak
}
Bw=int32(*_u8(a,uint32(ac)+2))
Bx= *_i32(a,uint32((Bw^f0)&255<<2)+uint32(_consts[29]))
f1=Bx^int32(uint32(f0)>>8)
mj=3
mk=ac+mj
ml=b7-mj
if ml==0{goto al
}
if mk&3==0{goto al
}
By=int32(*_u8(a,uint32(ac)+3))
Bz= *_i32(a,uint32((By^f1)&255<<2)+uint32(_consts[29]))
mm=4
b8=ac+mm
cA=b7-mm
cB=Bz^int32(uint32(f1)>>8)
s:f2=base.I32_div_u_s(cA,int32(20))
mn=f2-1
if mn==0{goto dD
}
mo=cB
b9=b8
mp=a1
mq=a1
mr=a1
ms=a1
mt=mn
dE:BA= *_i32(a,uint32(b9))
ed=BA^mo
da=22
T=1020
BB= *_i32(a,uint32(int32(uint32(ed)>>(uint(da)%32))&T)+uint32(_consts[30]))
db=14
BC= *_i32(a,uint32(int32(uint32(ed)>>(uint(db)%32))&T)+uint32(_consts[31]))
dc=6
BD= *_i32(a,uint32(int32(uint32(ed)>>(uint(dc)%32))&T)+uint32(_consts[32]))
dd=255
de=2
BE= *_i32(a,uint32(ed&dd<<(uint(de)%32))+uint32(_consts[33]))
mu=BB^(BC^(BD^BE))
BF= *_i32(a,uint32(b9+16))
ee=BF^ms
BG= *_i32(a,uint32(int32(uint32(ee)>>(uint(da)%32))&T)+uint32(_consts[30]))
BH= *_i32(a,uint32(int32(uint32(ee)>>(uint(db)%32))&T)+uint32(_consts[31]))
BI= *_i32(a,uint32(int32(uint32(ee)>>(uint(dc)%32))&T)+uint32(_consts[32]))
BJ= *_i32(a,uint32(ee&dd<<(uint(de)%32))+uint32(_consts[33]))
mv=BG^(BH^(BI^BJ))
BK= *_i32(a,uint32(b9+12))
ef=BK^mr
BL= *_i32(a,uint32(int32(uint32(ef)>>(uint(da)%32))&T)+uint32(_consts[30]))
BM= *_i32(a,uint32(int32(uint32(ef)>>(uint(db)%32))&T)+uint32(_consts[31]))
BN= *_i32(a,uint32(int32(uint32(ef)>>(uint(dc)%32))&T)+uint32(_consts[32]))
BO= *_i32(a,uint32(ef&dd<<(uint(de)%32))+uint32(_consts[33]))
mw=BL^(BM^(BN^BO))
BP= *_i32(a,uint32(b9+8))
eg=BP^mp
BQ= *_i32(a,uint32(int32(uint32(eg)>>(uint(da)%32))&T)+uint32(_consts[30]))
BR= *_i32(a,uint32(int32(uint32(eg)>>(uint(db)%32))&T)+uint32(_consts[31]))
BS= *_i32(a,uint32(int32(uint32(eg)>>(uint(dc)%32))&T)+uint32(_consts[32]))
BT= *_i32(a,uint32(eg&dd<<(uint(de)%32))+uint32(_consts[33]))
mx=BQ^(BR^(BS^BT))
BU= *_i32(a,uint32(b9+4))
eh=BU^mq
BV= *_i32(a,uint32(int32(uint32(eh)>>(uint(da)%32))&T)+uint32(_consts[30]))
BW= *_i32(a,uint32(int32(uint32(eh)>>(uint(db)%32))&T)+uint32(_consts[31]))
BX= *_i32(a,uint32(int32(uint32(eh)>>(uint(dc)%32))&T)+uint32(_consts[32]))
BY= *_i32(a,uint32(eh&dd<<(uint(de)%32))+uint32(_consts[33]))
my=BV^(BW^(BX^BY))
mz=mt-1
if mz!=0{mo=mu
b9=b9+20
mp=mx
mq=my
mr=mw
ms=mv
mt=mz
goto dE
}
mA=20
ca=b8+f2*mA-mA
mB=mu
mC=mx
mD=my
mE=mw
mF=mv
dF:BZ= *_i32(a,uint32(ca)+16)
B0= *_i32(a,uint32(ca)+12)
B1= *_i32(a,uint32(ca)+8)
B2= *_i32(a,uint32(ca)+4)
B3= *_i32(a,uint32(ca))
mG=B3^mB
y=8
z=255
A=2
B4= *_i32(a,uint32(mG&z<<(uint(A)%32))+uint32(_consts[29]))
mH=int32(uint32(mG)>>(uint(y)%32))^B4
B5= *_i32(a,uint32(mH&z<<(uint(A)%32))+uint32(_consts[29]))
mI=int32(uint32(mH)>>(uint(y)%32))^B5
B6= *_i32(a,uint32(mI&z<<(uint(A)%32))+uint32(_consts[29]))
mJ=int32(uint32(mI)>>(uint(y)%32))^B6
B7= *_i32(a,uint32(mJ&z<<(uint(A)%32))+uint32(_consts[29]))
mK=B2^(B7^mD)^int32(uint32(mJ)>>(uint(y)%32))
B8= *_i32(a,uint32(mK&z<<(uint(A)%32))+uint32(_consts[29]))
mL=int32(uint32(mK)>>(uint(y)%32))^B8
B9= *_i32(a,uint32(mL&z<<(uint(A)%32))+uint32(_consts[29]))
mM=int32(uint32(mL)>>(uint(y)%32))^B9
Ca= *_i32(a,uint32(mM&z<<(uint(A)%32))+uint32(_consts[29]))
mN=int32(uint32(mM)>>(uint(y)%32))^Ca
Cb= *_i32(a,uint32(mN&z<<(uint(A)%32))+uint32(_consts[29]))
mO=B1^(Cb^mC)^int32(uint32(mN)>>(uint(y)%32))
Cc= *_i32(a,uint32(mO&z<<(uint(A)%32))+uint32(_consts[29]))
mP=int32(uint32(mO)>>(uint(y)%32))^Cc
Cd= *_i32(a,uint32(mP&z<<(uint(A)%32))+uint32(_consts[29]))
mQ=int32(uint32(mP)>>(uint(y)%32))^Cd
Ce= *_i32(a,uint32(mQ&z<<(uint(A)%32))+uint32(_consts[29]))
mR=int32(uint32(mQ)>>(uint(y)%32))^Ce
Cf= *_i32(a,uint32(mR&z<<(uint(A)%32))+uint32(_consts[29]))
mS=B0^(Cf^mE)^int32(uint32(mR)>>(uint(y)%32))
Cg= *_i32(a,uint32(mS&z<<(uint(A)%32))+uint32(_consts[29]))
mT=int32(uint32(mS)>>(uint(y)%32))^Cg
Ch= *_i32(a,uint32(mT&z<<(uint(A)%32))+uint32(_consts[29]))
mU=int32(uint32(mT)>>(uint(y)%32))^Ch
Ci= *_i32(a,uint32(mU&z<<(uint(A)%32))+uint32(_consts[29]))
mV=int32(uint32(mU)>>(uint(y)%32))^Ci
Cj= *_i32(a,uint32(mV&z<<(uint(A)%32))+uint32(_consts[29]))
mW=BZ^(Cj^mF)^int32(uint32(mV)>>(uint(y)%32))
Ck= *_i32(a,uint32(mW&z<<(uint(A)%32))+uint32(_consts[29]))
mX=int32(uint32(mW)>>(uint(y)%32))^Ck
Cl= *_i32(a,uint32(mX&z<<(uint(A)%32))+uint32(_consts[29]))
mY=int32(uint32(mX)>>(uint(y)%32))^Cl
Cm= *_i32(a,uint32(mY&z<<(uint(A)%32))+uint32(_consts[29]))
mZ=int32(uint32(mY)>>(uint(y)%32))^Cm
Cn= *_i32(a,uint32(mZ&z<<(uint(A)%32))+uint32(_consts[29]))
f3=ca+20
ei=cA+f2*-20
f4=int32(uint32(mZ)>>(uint(y)%32))^Cn
goto cU
aj:b8=mf
cA=mg
cB=fY
goto s
ak:b8=mh
cA=mi
cB=f0
goto s
al:b8=mk
cA=ml
cB=f1
goto s
dD:ca=b8
mB=cB
mC=a1
mD=a1
mE=a1
mF=a1
goto dF
cV:av=f3
m0=ei
f5=f4
dG:Co=int32(*_u8(a,uint32(av)))
by=255
a2=2
Cp= *_i32(a,uint32((Co^f5)&by<<(uint(a2)%32))+uint32(_consts[29]))
aw=8
m1=Cp^int32(uint32(f5)>>(uint(aw)%32))
Cq=int32(*_u8(a,uint32(av+1)))
Cr= *_i32(a,uint32((Cq^m1)&by<<(uint(a2)%32))+uint32(_consts[29]))
m2=int32(uint32(m1)>>(uint(aw)%32))^Cr
Cs=int32(*_u8(a,uint32(av+a2)))
Ct= *_i32(a,uint32((Cs^m2)&by<<(uint(a2)%32))+uint32(_consts[29]))
m3=int32(uint32(m2)>>(uint(aw)%32))^Ct
Cu=int32(*_u8(a,uint32(av+3)))
Cv= *_i32(a,uint32((Cu^m3)&by<<(uint(a2)%32))+uint32(_consts[29]))
m4=int32(uint32(m3)>>(uint(aw)%32))^Cv
Cw=int32(*_u8(a,uint32(av+4)))
Cx= *_i32(a,uint32((Cw^m4)&by<<(uint(a2)%32))+uint32(_consts[29]))
m5=int32(uint32(m4)>>(uint(aw)%32))^Cx
Cy=int32(*_u8(a,uint32(av+5)))
Cz= *_i32(a,uint32((Cy^m5)&by<<(uint(a2)%32))+uint32(_consts[29]))
m6=int32(uint32(m5)>>(uint(aw)%32))^Cz
CA=int32(*_u8(a,uint32(av+6)))
CB= *_i32(a,uint32((CA^m6)&by<<(uint(a2)%32))+uint32(_consts[29]))
m7=int32(uint32(m6)>>(uint(aw)%32))^CB
m8=7
CC=int32(*_u8(a,uint32(av+m8)))
CD= *_i32(a,uint32((CC^m7)&by<<(uint(a2)%32))+uint32(_consts[29]))
m9=int32(uint32(m7)>>(uint(aw)%32))^CD
na=av+aw
f6=m0-aw
if uint32(m8)<uint32(f6){av=na
m0=f6
f5=m9
goto dG
}
bz=na
bA=f6
ej=m9
goto cW
b6:CU= *_i32(a,uint32(b)+20)
df=CU
dH:nd= *_i32(a,uint32(b)+28)
ek= *_i32(a,uint32(b)+20)
CV= *_i32(a,uint32(b)+12)
if ek==CV{goto dI
}
gt=ek
oo=nd
dl=df
dJ:op= *_i32(a,uint32(b)+32)
oq=1
*_i32(a,uint32(b)+32)=op+oq
EG= *_i32(a,uint32(oo)+28)
or=int32(*_u8(a,uint32(op+EG)))
*_i32(a,uint32(b)+20)=gt+oq
EH= *_i32(a,uint32(b)+8)
*_u8(a,uint32(EH+gt))=uint8(or)
if or!=0{df=dl
goto dH
}
EI= *_i32(a,uint32(b)+28)
EJ= *_i32(a,uint32(EI)+44)
if EJ==0{goto am
}
os= *_i32(a,uint32(b)+20)
if uint32(os)<=uint32(dl){goto am
}
EK= *_i32(a,uint32(l0)+48)
EL= *_i32(a,uint32(b)+8)
ae=EL+dl
cf=os-dl
a5=0
if ae==a5{goto dK
}
et=EK^ -1
if 23<=uint32(cf){goto dL
}
gz=ae
ez=cf
gA=et
dM:if 8<=uint32(ez){goto dN
}
bH=gz
bI=ez
eA=gA
dO:if bI==0{bJ=eA
goto h
}
FY=int32(*_u8(a,uint32(bH)))
FZ= *_i32(a,uint32((FY^eA)&255<<2)+uint32(_consts[29]))
gD=FZ^int32(uint32(eA)>>8)
if bI==1{bJ=gD
goto h
}
F0=int32(*_u8(a,uint32(bH)+1))
pq=2
F1= *_i32(a,uint32((F0^gD)&255<<(uint(pq)%32))+uint32(_consts[29]))
gE=F1^int32(uint32(gD)>>8)
if bI==pq{bJ=gE
goto h
}
F2=int32(*_u8(a,uint32(bH)+2))
F3= *_i32(a,uint32((F2^gE)&255<<2)+uint32(_consts[29]))
gF=F3^int32(uint32(gE)>>8)
if bI==3{bJ=gF
goto h
}
F4=int32(*_u8(a,uint32(bH)+3))
F5= *_i32(a,uint32((F4^gF)&255<<2)+uint32(_consts[29]))
gG=F5^int32(uint32(gF)>>8)
if bI==4{bJ=gG
goto h
}
F6=int32(*_u8(a,uint32(bH)+4))
F7= *_i32(a,uint32((F6^gG)&255<<2)+uint32(_consts[29]))
gH=F7^int32(uint32(gG)>>8)
if bI==5{bJ=gH
goto h
}
F8=int32(*_u8(a,uint32(bH)+5))
F9= *_i32(a,uint32((F8^gH)&255<<2)+uint32(_consts[29]))
gI=F9^int32(uint32(gH)>>8)
if bI==6{bJ=gI
goto h
}
Ga=int32(*_u8(a,uint32(bH)+6))
Gb= *_i32(a,uint32((Ga^gI)&255<<2)+uint32(_consts[29]))
bJ=Gb^int32(uint32(gI)>>8)
h:pr=bJ^ -1
dP: *_i32(a,uint32(l0)+48)=pr
am: *_i32(a,uint32(b)+32)=0
goto b7
dI:CW= *_i32(a,uint32(nd)+44)
if CW==0{goto an
}
if uint32(ek)<=uint32(df){goto an
}
CX= *_i32(a,uint32(l0)+48)
CY= *_i32(a,uint32(b)+8)
ad=CY+df
cb=ek-df
a3=0
if ad==a3{goto dQ
}
el=CX^ -1
if 23<=uint32(cb){goto dR
}
gi=ad
er=cb
gj=el
dS:if 8<=uint32(er){goto dT
}
bD=gi
bE=er
es=gj
dU:if bE==0{bF=es
goto i
}
Eb=int32(*_u8(a,uint32(bD)))
Ec= *_i32(a,uint32((Eb^es)&255<<2)+uint32(_consts[29]))
gm=Ec^int32(uint32(es)>>8)
if bE==1{bF=gm
goto i
}
Ed=int32(*_u8(a,uint32(bD)+1))
ob=2
Ee= *_i32(a,uint32((Ed^gm)&255<<(uint(ob)%32))+uint32(_consts[29]))
gn=Ee^int32(uint32(gm)>>8)
if bE==ob{bF=gn
goto i
}
Ef=int32(*_u8(a,uint32(bD)+2))
Eg= *_i32(a,uint32((Ef^gn)&255<<2)+uint32(_consts[29]))
gp=Eg^int32(uint32(gn)>>8)
if bE==3{bF=gp
goto i
}
Eh=int32(*_u8(a,uint32(bD)+3))
Ei= *_i32(a,uint32((Eh^gp)&255<<2)+uint32(_consts[29]))
gq=Ei^int32(uint32(gp)>>8)
if bE==4{bF=gq
goto i
}
Ej=int32(*_u8(a,uint32(bD)+4))
Ek= *_i32(a,uint32((Ej^gq)&255<<2)+uint32(_consts[29]))
gr=Ek^int32(uint32(gq)>>8)
if bE==5{bF=gr
goto i
}
El=int32(*_u8(a,uint32(bD)+5))
Em= *_i32(a,uint32((El^gr)&255<<2)+uint32(_consts[29]))
gs=Em^int32(uint32(gr)>>8)
if bE==6{bF=gs
goto i
}
En=int32(*_u8(a,uint32(bD)+6))
Eo= *_i32(a,uint32((En^gs)&255<<2)+uint32(_consts[29]))
bF=Eo^int32(uint32(gs)>>8)
i:oc=bF^ -1
dV: *_i32(a,uint32(l0)+48)=oc
an:g= *_i32(a,uint32(l0)+28)
od= *_i32(a,uint32(g)+uint32(_consts[23]))
if od==16{goto dW
}
if od<8{goto dX
}
oi= *_i32(a,uint32(g)+20)
*_i32(a,uint32(g)+20)=oi+1
Et= *_i32(a,uint32(g)+8)
Eu=int32(*_u8(a,uint32(g)+uint32(_consts[24])))
*_u8(a,uint32(oi+Et))=uint8(Eu)
Ev=int32(*_u8(a,uint32(g)+uint32(_consts[28])))
*_u16(a,uint32(g)+uint32(_consts[24]))=uint16(Ev)
Ew= *_i32(a,uint32(g)+uint32(_consts[23]))
oj=Ew-8
dY: *_i32(a,uint32(g)+uint32(_consts[23]))=oj
dX:ok= *_i32(a,uint32(g)+20)
ol= *_i32(a,uint32(l0)+16)
if uint32(ok)<uint32(ol){goto dZ
}
az=ol
d0:if az==0{goto ao
}
if az!=0{goto d1
}
d2:Ez= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=Ez+az
EA= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=EA+az
EB= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=EB+az
EC= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=EC-az
om= *_i32(a,uint32(g)+20)
*_i32(a,uint32(g)+20)=om-az
if az!=om{goto ao
}
ED= *_i32(a,uint32(g)+8)
*_i32(a,uint32(g)+16)=ED
ao:EE= *_i32(a,uint32(b)+20)
if EE!=0{goto bQ
}
EF= *_i32(a,uint32(b)+28)
on=0
gt=on
oo=EF
dl=on
goto dJ
dQ:oc=0
goto dV
dR:if ad&3==0{cc=ad
cC=cb
cD=el
goto t
}
CZ=int32(*_u8(a,uint32(ad)))
C0= *_i32(a,uint32((CZ^el)&255<<2)+uint32(_consts[29]))
gd=C0^int32(uint32(el)>>8)
ne=1
nf=ad+ne
ng=cb-ne
if ng==0{goto ap
}
if nf&3==0{goto ap
}
C1=int32(*_u8(a,uint32(ad)+1))
ge=2
C2= *_i32(a,uint32((C1^gd)&255<<(uint(ge)%32))+uint32(_consts[29]))
gf=C2^int32(uint32(gd)>>8)
nh=ad+ge
ni=cb-ge
if ni==0{goto aq
}
if nh&3==0{goto aq
}
C3=int32(*_u8(a,uint32(ad)+2))
C4= *_i32(a,uint32((C3^gf)&255<<2)+uint32(_consts[29]))
gg=C4^int32(uint32(gf)>>8)
nj=3
nk=ad+nj
nl=cb-nj
if nl==0{goto ar
}
if nk&3==0{goto ar
}
C5=int32(*_u8(a,uint32(ad)+3))
C6= *_i32(a,uint32((C5^gg)&255<<2)+uint32(_consts[29]))
nm=4
cc=ad+nm
cC=cb-nm
cD=C6^int32(uint32(gg)>>8)
t:gh=base.I32_div_u_s(cC,int32(20))
nn=gh-1
if nn==0{goto d3
}
no=cD
cd=cc
np=a3
nq=a3
nr=a3
ns=a3
nt=nn
d4:C7= *_i32(a,uint32(cd))
em=C7^no
dg=22
U=1020
C8= *_i32(a,uint32(int32(uint32(em)>>(uint(dg)%32))&U)+uint32(_consts[30]))
dh=14
C9= *_i32(a,uint32(int32(uint32(em)>>(uint(dh)%32))&U)+uint32(_consts[31]))
di=6
Da= *_i32(a,uint32(int32(uint32(em)>>(uint(di)%32))&U)+uint32(_consts[32]))
dj=255
dk=2
Db= *_i32(a,uint32(em&dj<<(uint(dk)%32))+uint32(_consts[33]))
nu=C8^(C9^(Da^Db))
Dc= *_i32(a,uint32(cd+16))
en=Dc^ns
Dd= *_i32(a,uint32(int32(uint32(en)>>(uint(dg)%32))&U)+uint32(_consts[30]))
De= *_i32(a,uint32(int32(uint32(en)>>(uint(dh)%32))&U)+uint32(_consts[31]))
Df= *_i32(a,uint32(int32(uint32(en)>>(uint(di)%32))&U)+uint32(_consts[32]))
Dg= *_i32(a,uint32(en&dj<<(uint(dk)%32))+uint32(_consts[33]))
nv=Dd^(De^(Df^Dg))
Dh= *_i32(a,uint32(cd+12))
eo=Dh^nr
Di= *_i32(a,uint32(int32(uint32(eo)>>(uint(dg)%32))&U)+uint32(_consts[30]))
Dj= *_i32(a,uint32(int32(uint32(eo)>>(uint(dh)%32))&U)+uint32(_consts[31]))
Dk= *_i32(a,uint32(int32(uint32(eo)>>(uint(di)%32))&U)+uint32(_consts[32]))
Dl= *_i32(a,uint32(eo&dj<<(uint(dk)%32))+uint32(_consts[33]))
nw=Di^(Dj^(Dk^Dl))
Dm= *_i32(a,uint32(cd+8))
ep=Dm^np
Dn= *_i32(a,uint32(int32(uint32(ep)>>(uint(dg)%32))&U)+uint32(_consts[30]))
Do= *_i32(a,uint32(int32(uint32(ep)>>(uint(dh)%32))&U)+uint32(_consts[31]))
Dp= *_i32(a,uint32(int32(uint32(ep)>>(uint(di)%32))&U)+uint32(_consts[32]))
Dq= *_i32(a,uint32(ep&dj<<(uint(dk)%32))+uint32(_consts[33]))
nx=Dn^(Do^(Dp^Dq))
Dr= *_i32(a,uint32(cd+4))
eq=Dr^nq
Ds= *_i32(a,uint32(int32(uint32(eq)>>(uint(dg)%32))&U)+uint32(_consts[30]))
Dt= *_i32(a,uint32(int32(uint32(eq)>>(uint(dh)%32))&U)+uint32(_consts[31]))
Du= *_i32(a,uint32(int32(uint32(eq)>>(uint(di)%32))&U)+uint32(_consts[32]))
Dv= *_i32(a,uint32(eq&dj<<(uint(dk)%32))+uint32(_consts[33]))
ny=Ds^(Dt^(Du^Dv))
nz=nt-1
if nz!=0{no=nu
cd=cd+20
np=nx
nq=ny
nr=nw
ns=nv
nt=nz
goto d4
}
nA=20
ce=cc+gh*nA-nA
nB=nu
nC=nx
nD=ny
nE=nw
nF=nv
d5:Dw= *_i32(a,uint32(ce)+16)
Dx= *_i32(a,uint32(ce)+12)
Dy= *_i32(a,uint32(ce)+8)
Dz= *_i32(a,uint32(ce)+4)
DA= *_i32(a,uint32(ce))
nG=DA^nB
B=8
C=255
D=2
DB= *_i32(a,uint32(nG&C<<(uint(D)%32))+uint32(_consts[29]))
nH=int32(uint32(nG)>>(uint(B)%32))^DB
DC= *_i32(a,uint32(nH&C<<(uint(D)%32))+uint32(_consts[29]))
nI=int32(uint32(nH)>>(uint(B)%32))^DC
DD= *_i32(a,uint32(nI&C<<(uint(D)%32))+uint32(_consts[29]))
nJ=int32(uint32(nI)>>(uint(B)%32))^DD
DE= *_i32(a,uint32(nJ&C<<(uint(D)%32))+uint32(_consts[29]))
nK=Dz^(DE^nD)^int32(uint32(nJ)>>(uint(B)%32))
DF= *_i32(a,uint32(nK&C<<(uint(D)%32))+uint32(_consts[29]))
nL=int32(uint32(nK)>>(uint(B)%32))^DF
DG= *_i32(a,uint32(nL&C<<(uint(D)%32))+uint32(_consts[29]))
nM=int32(uint32(nL)>>(uint(B)%32))^DG
DH= *_i32(a,uint32(nM&C<<(uint(D)%32))+uint32(_consts[29]))
nN=int32(uint32(nM)>>(uint(B)%32))^DH
DI= *_i32(a,uint32(nN&C<<(uint(D)%32))+uint32(_consts[29]))
nO=Dy^(DI^nC)^int32(uint32(nN)>>(uint(B)%32))
DJ= *_i32(a,uint32(nO&C<<(uint(D)%32))+uint32(_consts[29]))
nP=int32(uint32(nO)>>(uint(B)%32))^DJ
DK= *_i32(a,uint32(nP&C<<(uint(D)%32))+uint32(_consts[29]))
nQ=int32(uint32(nP)>>(uint(B)%32))^DK
DL= *_i32(a,uint32(nQ&C<<(uint(D)%32))+uint32(_consts[29]))
nR=int32(uint32(nQ)>>(uint(B)%32))^DL
DM= *_i32(a,uint32(nR&C<<(uint(D)%32))+uint32(_consts[29]))
nS=Dx^(DM^nE)^int32(uint32(nR)>>(uint(B)%32))
DN= *_i32(a,uint32(nS&C<<(uint(D)%32))+uint32(_consts[29]))
nT=int32(uint32(nS)>>(uint(B)%32))^DN
DO= *_i32(a,uint32(nT&C<<(uint(D)%32))+uint32(_consts[29]))
nU=int32(uint32(nT)>>(uint(B)%32))^DO
DP= *_i32(a,uint32(nU&C<<(uint(D)%32))+uint32(_consts[29]))
nV=int32(uint32(nU)>>(uint(B)%32))^DP
DQ= *_i32(a,uint32(nV&C<<(uint(D)%32))+uint32(_consts[29]))
nW=Dw^(DQ^nF)^int32(uint32(nV)>>(uint(B)%32))
DR= *_i32(a,uint32(nW&C<<(uint(D)%32))+uint32(_consts[29]))
nX=int32(uint32(nW)>>(uint(B)%32))^DR
DS= *_i32(a,uint32(nX&C<<(uint(D)%32))+uint32(_consts[29]))
nY=int32(uint32(nX)>>(uint(B)%32))^DS
DT= *_i32(a,uint32(nY&C<<(uint(D)%32))+uint32(_consts[29]))
nZ=int32(uint32(nY)>>(uint(B)%32))^DT
DU= *_i32(a,uint32(nZ&C<<(uint(D)%32))+uint32(_consts[29]))
gi=ce+20
er=cC+gh*-20
gj=int32(uint32(nZ)>>(uint(B)%32))^DU
goto dS
ap:cc=nf
cC=ng
cD=gd
goto t
aq:cc=nh
cC=ni
cD=gf
goto t
ar:cc=nk
cC=nl
cD=gg
goto t
d3:ce=cc
nB=cD
nC=a3
nD=a3
nE=a3
nF=a3
goto d5
dT:ax=gi
n0=er
gk=gj
d6:DV=int32(*_u8(a,uint32(ax)))
bC=255
a4=2
DW= *_i32(a,uint32((DV^gk)&bC<<(uint(a4)%32))+uint32(_consts[29]))
ay=8
n1=DW^int32(uint32(gk)>>(uint(ay)%32))
DX=int32(*_u8(a,uint32(ax+1)))
DY= *_i32(a,uint32((DX^n1)&bC<<(uint(a4)%32))+uint32(_consts[29]))
n2=int32(uint32(n1)>>(uint(ay)%32))^DY
DZ=int32(*_u8(a,uint32(ax+a4)))
D0= *_i32(a,uint32((DZ^n2)&bC<<(uint(a4)%32))+uint32(_consts[29]))
n3=int32(uint32(n2)>>(uint(ay)%32))^D0
D1=int32(*_u8(a,uint32(ax+3)))
D2= *_i32(a,uint32((D1^n3)&bC<<(uint(a4)%32))+uint32(_consts[29]))
n4=int32(uint32(n3)>>(uint(ay)%32))^D2
D3=int32(*_u8(a,uint32(ax+4)))
D4= *_i32(a,uint32((D3^n4)&bC<<(uint(a4)%32))+uint32(_consts[29]))
n5=int32(uint32(n4)>>(uint(ay)%32))^D4
D5=int32(*_u8(a,uint32(ax+5)))
D6= *_i32(a,uint32((D5^n5)&bC<<(uint(a4)%32))+uint32(_consts[29]))
n6=int32(uint32(n5)>>(uint(ay)%32))^D6
D7=int32(*_u8(a,uint32(ax+6)))
D8= *_i32(a,uint32((D7^n6)&bC<<(uint(a4)%32))+uint32(_consts[29]))
n7=int32(uint32(n6)>>(uint(ay)%32))^D8
n8=7
D9=int32(*_u8(a,uint32(ax+n8)))
Ea= *_i32(a,uint32((D9^n7)&bC<<(uint(a4)%32))+uint32(_consts[29]))
n9=int32(uint32(n7)>>(uint(ay)%32))^Ea
oa=ax+ay
gl=n0-ay
if uint32(n8)<uint32(gl){ax=oa
n0=gl
gk=n9
goto d6
}
bD=oa
bE=gl
es=n9
goto dU
dW:oe= *_i32(a,uint32(g)+20)
of=1
*_i32(a,uint32(g)+20)=oe+of
Ep= *_i32(a,uint32(g)+8)
Eq=int32(*_u8(a,uint32(g)+uint32(_consts[24])))
*_u8(a,uint32(oe+Ep))=uint8(Eq)
og= *_i32(a,uint32(g)+20)
*_i32(a,uint32(g)+20)=og+of
Er= *_i32(a,uint32(g)+8)
Es=int32(*_u8(a,uint32(g)+uint32(_consts[28])))
*_u8(a,uint32(og+Er))=uint8(Es)
oh=0
*_u16(a,uint32(g)+uint32(_consts[24]))=uint16(oh)
oj=oh
goto dY
dZ:az=ok
goto d0
d1:Ex= *_i32(a,uint32(l0)+12)
Ey= *_i32(a,uint32(g)+16)
base.MemoryCopy(m,Ex,Ey,az)
goto d2
dK:pr=0
goto dP
dL:if ae&3==0{cg=ae
cE=cf
cF=et
goto u
}
EM=int32(*_u8(a,uint32(ae)))
EN= *_i32(a,uint32((EM^et)&255<<2)+uint32(_consts[29]))
gu=EN^int32(uint32(et)>>8)
ot=1
ou=ae+ot
ov=cf-ot
if ov==0{goto as
}
if ou&3==0{goto as
}
EO=int32(*_u8(a,uint32(ae)+1))
gv=2
EP= *_i32(a,uint32((EO^gu)&255<<(uint(gv)%32))+uint32(_consts[29]))
gw=EP^int32(uint32(gu)>>8)
ow=ae+gv
ox=cf-gv
if ox==0{goto at
}
if ow&3==0{goto at
}
EQ=int32(*_u8(a,uint32(ae)+2))
ER= *_i32(a,uint32((EQ^gw)&255<<2)+uint32(_consts[29]))
gx=ER^int32(uint32(gw)>>8)
oy=3
oz=ae+oy
oA=cf-oy
if oA==0{goto au
}
if oz&3==0{goto au
}
ES=int32(*_u8(a,uint32(ae)+3))
ET= *_i32(a,uint32((ES^gx)&255<<2)+uint32(_consts[29]))
oB=4
cg=ae+oB
cE=cf-oB
cF=ET^int32(uint32(gx)>>8)
u:gy=base.I32_div_u_s(cE,int32(20))
oC=gy-1
if oC==0{goto d7
}
oD=cF
ch=cg
oE=a5
oF=a5
oG=a5
oH=a5
oI=oC
d8:EU= *_i32(a,uint32(ch))
eu=EU^oD
dm=22
V=1020
EV= *_i32(a,uint32(int32(uint32(eu)>>(uint(dm)%32))&V)+uint32(_consts[30]))
dn=14
EW= *_i32(a,uint32(int32(uint32(eu)>>(uint(dn)%32))&V)+uint32(_consts[31]))
do=6
EX= *_i32(a,uint32(int32(uint32(eu)>>(uint(do)%32))&V)+uint32(_consts[32]))
dp=255
dq=2
EY= *_i32(a,uint32(eu&dp<<(uint(dq)%32))+uint32(_consts[33]))
oJ=EV^(EW^(EX^EY))
EZ= *_i32(a,uint32(ch+16))
ev=EZ^oH
E0= *_i32(a,uint32(int32(uint32(ev)>>(uint(dm)%32))&V)+uint32(_consts[30]))
E1= *_i32(a,uint32(int32(uint32(ev)>>(uint(dn)%32))&V)+uint32(_consts[31]))
E2= *_i32(a,uint32(int32(uint32(ev)>>(uint(do)%32))&V)+uint32(_consts[32]))
E3= *_i32(a,uint32(ev&dp<<(uint(dq)%32))+uint32(_consts[33]))
oK=E0^(E1^(E2^E3))
E4= *_i32(a,uint32(ch+12))
ew=E4^oG
E5= *_i32(a,uint32(int32(uint32(ew)>>(uint(dm)%32))&V)+uint32(_consts[30]))
E6= *_i32(a,uint32(int32(uint32(ew)>>(uint(dn)%32))&V)+uint32(_consts[31]))
E7= *_i32(a,uint32(int32(uint32(ew)>>(uint(do)%32))&V)+uint32(_consts[32]))
E8= *_i32(a,uint32(ew&dp<<(uint(dq)%32))+uint32(_consts[33]))
oL=E5^(E6^(E7^E8))
E9= *_i32(a,uint32(ch+8))
ex=E9^oE
Fa= *_i32(a,uint32(int32(uint32(ex)>>(uint(dm)%32))&V)+uint32(_consts[30]))
Fb= *_i32(a,uint32(int32(uint32(ex)>>(uint(dn)%32))&V)+uint32(_consts[31]))
Fc= *_i32(a,uint32(int32(uint32(ex)>>(uint(do)%32))&V)+uint32(_consts[32]))
Fd= *_i32(a,uint32(ex&dp<<(uint(dq)%32))+uint32(_consts[33]))
oM=Fa^(Fb^(Fc^Fd))
Fe= *_i32(a,uint32(ch+4))
ey=Fe^oF
Ff= *_i32(a,uint32(int32(uint32(ey)>>(uint(dm)%32))&V)+uint32(_consts[30]))
Fg= *_i32(a,uint32(int32(uint32(ey)>>(uint(dn)%32))&V)+uint32(_consts[31]))
Fh= *_i32(a,uint32(int32(uint32(ey)>>(uint(do)%32))&V)+uint32(_consts[32]))
Fi= *_i32(a,uint32(ey&dp<<(uint(dq)%32))+uint32(_consts[33]))
oN=Ff^(Fg^(Fh^Fi))
oO=oI-1
if oO!=0{oD=oJ
ch=ch+20
oE=oM
oF=oN
oG=oL
oH=oK
oI=oO
goto d8
}
oP=20
ci=cg+gy*oP-oP
oQ=oJ
oR=oM
oS=oN
oT=oL
oU=oK
d9:Fj= *_i32(a,uint32(ci)+16)
Fk= *_i32(a,uint32(ci)+12)
Fl= *_i32(a,uint32(ci)+8)
Fm= *_i32(a,uint32(ci)+4)
Fn= *_i32(a,uint32(ci))
oV=Fn^oQ
E=8
F=255
G=2
Fo= *_i32(a,uint32(oV&F<<(uint(G)%32))+uint32(_consts[29]))
oW=int32(uint32(oV)>>(uint(E)%32))^Fo
Fp= *_i32(a,uint32(oW&F<<(uint(G)%32))+uint32(_consts[29]))
oX=int32(uint32(oW)>>(uint(E)%32))^Fp
Fq= *_i32(a,uint32(oX&F<<(uint(G)%32))+uint32(_consts[29]))
oY=int32(uint32(oX)>>(uint(E)%32))^Fq
Fr= *_i32(a,uint32(oY&F<<(uint(G)%32))+uint32(_consts[29]))
oZ=Fm^(Fr^oS)^int32(uint32(oY)>>(uint(E)%32))
Fs= *_i32(a,uint32(oZ&F<<(uint(G)%32))+uint32(_consts[29]))
o0=int32(uint32(oZ)>>(uint(E)%32))^Fs
Ft= *_i32(a,uint32(o0&F<<(uint(G)%32))+uint32(_consts[29]))
o1=int32(uint32(o0)>>(uint(E)%32))^Ft
Fu= *_i32(a,uint32(o1&F<<(uint(G)%32))+uint32(_consts[29]))
o2=int32(uint32(o1)>>(uint(E)%32))^Fu
Fv= *_i32(a,uint32(o2&F<<(uint(G)%32))+uint32(_consts[29]))
o3=Fl^(Fv^oR)^int32(uint32(o2)>>(uint(E)%32))
Fw= *_i32(a,uint32(o3&F<<(uint(G)%32))+uint32(_consts[29]))
o4=int32(uint32(o3)>>(uint(E)%32))^Fw
Fx= *_i32(a,uint32(o4&F<<(uint(G)%32))+uint32(_consts[29]))
o5=int32(uint32(o4)>>(uint(E)%32))^Fx
Fy= *_i32(a,uint32(o5&F<<(uint(G)%32))+uint32(_consts[29]))
o6=int32(uint32(o5)>>(uint(E)%32))^Fy
Fz= *_i32(a,uint32(o6&F<<(uint(G)%32))+uint32(_consts[29]))
o7=Fk^(Fz^oT)^int32(uint32(o6)>>(uint(E)%32))
FA= *_i32(a,uint32(o7&F<<(uint(G)%32))+uint32(_consts[29]))
o8=int32(uint32(o7)>>(uint(E)%32))^FA
FB= *_i32(a,uint32(o8&F<<(uint(G)%32))+uint32(_consts[29]))
o9=int32(uint32(o8)>>(uint(E)%32))^FB
FC= *_i32(a,uint32(o9&F<<(uint(G)%32))+uint32(_consts[29]))
pa=int32(uint32(o9)>>(uint(E)%32))^FC
FD= *_i32(a,uint32(pa&F<<(uint(G)%32))+uint32(_consts[29]))
pb=Fj^(FD^oU)^int32(uint32(pa)>>(uint(E)%32))
FE= *_i32(a,uint32(pb&F<<(uint(G)%32))+uint32(_consts[29]))
pc=int32(uint32(pb)>>(uint(E)%32))^FE
FF= *_i32(a,uint32(pc&F<<(uint(G)%32))+uint32(_consts[29]))
pd=int32(uint32(pc)>>(uint(E)%32))^FF
FG= *_i32(a,uint32(pd&F<<(uint(G)%32))+uint32(_consts[29]))
pe=int32(uint32(pd)>>(uint(E)%32))^FG
FH= *_i32(a,uint32(pe&F<<(uint(G)%32))+uint32(_consts[29]))
gz=ci+20
ez=cE+gy*-20
gA=int32(uint32(pe)>>(uint(E)%32))^FH
goto dM
as:cg=ou
cE=ov
cF=gu
goto u
at:cg=ow
cE=ox
cF=gw
goto u
au:cg=oz
cE=oA
cF=gx
goto u
d7:ci=cg
oQ=cF
oR=a5
oS=a5
oT=a5
oU=a5
goto d9
dN:aA=gz
pf=ez
gB=gA
ea:FI=int32(*_u8(a,uint32(aA)))
bG=255
a6=2
FJ= *_i32(a,uint32((FI^gB)&bG<<(uint(a6)%32))+uint32(_consts[29]))
aB=8
pg=FJ^int32(uint32(gB)>>(uint(aB)%32))
FK=int32(*_u8(a,uint32(aA+1)))
FL= *_i32(a,uint32((FK^pg)&bG<<(uint(a6)%32))+uint32(_consts[29]))
ph=int32(uint32(pg)>>(uint(aB)%32))^FL
FM=int32(*_u8(a,uint32(aA+a6)))
FN= *_i32(a,uint32((FM^ph)&bG<<(uint(a6)%32))+uint32(_consts[29]))
pi=int32(uint32(ph)>>(uint(aB)%32))^FN
FO=int32(*_u8(a,uint32(aA+3)))
FP= *_i32(a,uint32((FO^pi)&bG<<(uint(a6)%32))+uint32(_consts[29]))
pj=int32(uint32(pi)>>(uint(aB)%32))^FP
FQ=int32(*_u8(a,uint32(aA+4)))
FR= *_i32(a,uint32((FQ^pj)&bG<<(uint(a6)%32))+uint32(_consts[29]))
pk=int32(uint32(pj)>>(uint(aB)%32))^FR
FS=int32(*_u8(a,uint32(aA+5)))
FT= *_i32(a,uint32((FS^pk)&bG<<(uint(a6)%32))+uint32(_consts[29]))
pl=int32(uint32(pk)>>(uint(aB)%32))^FT
FU=int32(*_u8(a,uint32(aA+6)))
FV= *_i32(a,uint32((FU^pl)&bG<<(uint(a6)%32))+uint32(_consts[29]))
pm=int32(uint32(pl)>>(uint(aB)%32))^FV
pn=7
FW=int32(*_u8(a,uint32(aA+pn)))
FX= *_i32(a,uint32((FW^pm)&bG<<(uint(a6)%32))+uint32(_consts[29]))
po=int32(uint32(pm)>>(uint(aB)%32))^FX
pp=aA+aB
gC=pf-aB
if uint32(pn)<uint32(gC){aA=pp
pf=gC
gB=po
goto ea
}
bH=pp
bI=gC
eA=po
goto dO
bY:Gg= *_i32(a,uint32(ps)+44)
if Gg==0{goto av
}
if uint32(eB)<=uint32(dr){goto av
}
Gh= *_i32(a,uint32(l0)+48)
Gi= *_i32(a,uint32(b)+8)
af=Gi+dr
cj=eB-dr
a7=0
if af==a7{goto eb
}
eC=Gh^ -1
if 23<=uint32(cj){goto ec
}
gO=af
eI=cj
gP=eC
ed:if 8<=uint32(eI){goto ee
}
bL=gO
bM=eI
eJ=gP
ef:if bM==0{bN=eJ
goto j
}
Hx=int32(*_u8(a,uint32(bL)))
Hy= *_i32(a,uint32((Hx^eJ)&255<<2)+uint32(_consts[29]))
gS=Hy^int32(uint32(eJ)>>8)
if bM==1{bN=gS
goto j
}
Hz=int32(*_u8(a,uint32(bL)+1))
qq=2
HA= *_i32(a,uint32((Hz^gS)&255<<(uint(qq)%32))+uint32(_consts[29]))
gT=HA^int32(uint32(gS)>>8)
if bM==qq{bN=gT
goto j
}
HB=int32(*_u8(a,uint32(bL)+2))
HC= *_i32(a,uint32((HB^gT)&255<<2)+uint32(_consts[29]))
gU=HC^int32(uint32(gT)>>8)
if bM==3{bN=gU
goto j
}
HD=int32(*_u8(a,uint32(bL)+3))
HE= *_i32(a,uint32((HD^gU)&255<<2)+uint32(_consts[29]))
gV=HE^int32(uint32(gU)>>8)
if bM==4{bN=gV
goto j
}
HF=int32(*_u8(a,uint32(bL)+4))
HG= *_i32(a,uint32((HF^gV)&255<<2)+uint32(_consts[29]))
gW=HG^int32(uint32(gV)>>8)
if bM==5{bN=gW
goto j
}
HH=int32(*_u8(a,uint32(bL)+5))
HI= *_i32(a,uint32((HH^gW)&255<<2)+uint32(_consts[29]))
gX=HI^int32(uint32(gW)>>8)
if bM==6{bN=gX
goto j
}
HJ=int32(*_u8(a,uint32(bL)+6))
HK= *_i32(a,uint32((HJ^gX)&255<<2)+uint32(_consts[29]))
bN=HK^int32(uint32(gX)>>8)
j:qr=bN^ -1
eg: *_i32(a,uint32(l0)+48)=qr
av:h= *_i32(a,uint32(l0)+28)
qs= *_i32(a,uint32(h)+uint32(_consts[23]))
if qs==16{goto eh
}
if qs<8{goto ei
}
qx= *_i32(a,uint32(h)+20)
*_i32(a,uint32(h)+20)=qx+1
HP= *_i32(a,uint32(h)+8)
HQ=int32(*_u8(a,uint32(h)+uint32(_consts[24])))
*_u8(a,uint32(qx+HP))=uint8(HQ)
HR=int32(*_u8(a,uint32(h)+uint32(_consts[28])))
*_u16(a,uint32(h)+uint32(_consts[24]))=uint16(HR)
HS= *_i32(a,uint32(h)+uint32(_consts[23]))
qy=HS-8
ej: *_i32(a,uint32(h)+uint32(_consts[23]))=qy
ei:qz= *_i32(a,uint32(h)+20)
qA= *_i32(a,uint32(l0)+16)
if uint32(qz)<uint32(qA){goto ek
}
aE=qA
el:if aE==0{goto aw
}
if aE!=0{goto em
}
en:HV= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=HV+aE
HW= *_i32(a,uint32(h)+16)
*_i32(a,uint32(h)+16)=HW+aE
HX= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=HX+aE
HY= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=HY-aE
qB= *_i32(a,uint32(h)+20)
*_i32(a,uint32(h)+20)=qB-aE
if aE!=qB{goto aw
}
HZ= *_i32(a,uint32(h)+8)
*_i32(a,uint32(h)+16)=HZ
aw:H0= *_i32(a,uint32(b)+20)
if H0!=0{goto bP
}
H1= *_i32(a,uint32(b)+28)
qC=0
gY=qC
qD=H1
dx=qC
goto bZ
eb:qr=0
goto eg
ec:if af&3==0{ck=af
cG=cj
cH=eC
goto v
}
Gj=int32(*_u8(a,uint32(af)))
Gk= *_i32(a,uint32((Gj^eC)&255<<2)+uint32(_consts[29]))
gJ=Gk^int32(uint32(eC)>>8)
pt=1
pu=af+pt
pv=cj-pt
if pv==0{goto ax
}
if pu&3==0{goto ax
}
Gl=int32(*_u8(a,uint32(af)+1))
gK=2
Gm= *_i32(a,uint32((Gl^gJ)&255<<(uint(gK)%32))+uint32(_consts[29]))
gL=Gm^int32(uint32(gJ)>>8)
pw=af+gK
px=cj-gK
if px==0{goto ay
}
if pw&3==0{goto ay
}
Gn=int32(*_u8(a,uint32(af)+2))
Go= *_i32(a,uint32((Gn^gL)&255<<2)+uint32(_consts[29]))
gM=Go^int32(uint32(gL)>>8)
py=3
pz=af+py
pA=cj-py
if pA==0{goto az
}
if pz&3==0{goto az
}
Gp=int32(*_u8(a,uint32(af)+3))
Gq= *_i32(a,uint32((Gp^gM)&255<<2)+uint32(_consts[29]))
pB=4
ck=af+pB
cG=cj-pB
cH=Gq^int32(uint32(gM)>>8)
v:gN=base.I32_div_u_s(cG,int32(20))
pC=gN-1
if pC==0{goto eo
}
pD=cH
cl=ck
pE=a7
pF=a7
pG=a7
pH=a7
pI=pC
ep:Gr= *_i32(a,uint32(cl))
eD=Gr^pD
ds=22
W=1020
Gs= *_i32(a,uint32(int32(uint32(eD)>>(uint(ds)%32))&W)+uint32(_consts[30]))
dt=14
Gt= *_i32(a,uint32(int32(uint32(eD)>>(uint(dt)%32))&W)+uint32(_consts[31]))
du=6
Gu= *_i32(a,uint32(int32(uint32(eD)>>(uint(du)%32))&W)+uint32(_consts[32]))
dv=255
dw=2
Gv= *_i32(a,uint32(eD&dv<<(uint(dw)%32))+uint32(_consts[33]))
pJ=Gs^(Gt^(Gu^Gv))
Gw= *_i32(a,uint32(cl+16))
eE=Gw^pH
Gx= *_i32(a,uint32(int32(uint32(eE)>>(uint(ds)%32))&W)+uint32(_consts[30]))
Gy= *_i32(a,uint32(int32(uint32(eE)>>(uint(dt)%32))&W)+uint32(_consts[31]))
Gz= *_i32(a,uint32(int32(uint32(eE)>>(uint(du)%32))&W)+uint32(_consts[32]))
GA= *_i32(a,uint32(eE&dv<<(uint(dw)%32))+uint32(_consts[33]))
pK=Gx^(Gy^(Gz^GA))
GB= *_i32(a,uint32(cl+12))
eF=GB^pG
GC= *_i32(a,uint32(int32(uint32(eF)>>(uint(ds)%32))&W)+uint32(_consts[30]))
GD= *_i32(a,uint32(int32(uint32(eF)>>(uint(dt)%32))&W)+uint32(_consts[31]))
GE= *_i32(a,uint32(int32(uint32(eF)>>(uint(du)%32))&W)+uint32(_consts[32]))
GF= *_i32(a,uint32(eF&dv<<(uint(dw)%32))+uint32(_consts[33]))
pL=GC^(GD^(GE^GF))
GG= *_i32(a,uint32(cl+8))
eG=GG^pE
GH= *_i32(a,uint32(int32(uint32(eG)>>(uint(ds)%32))&W)+uint32(_consts[30]))
GI= *_i32(a,uint32(int32(uint32(eG)>>(uint(dt)%32))&W)+uint32(_consts[31]))
GJ= *_i32(a,uint32(int32(uint32(eG)>>(uint(du)%32))&W)+uint32(_consts[32]))
GK= *_i32(a,uint32(eG&dv<<(uint(dw)%32))+uint32(_consts[33]))
pM=GH^(GI^(GJ^GK))
GL= *_i32(a,uint32(cl+4))
eH=GL^pF
GM= *_i32(a,uint32(int32(uint32(eH)>>(uint(ds)%32))&W)+uint32(_consts[30]))
GN= *_i32(a,uint32(int32(uint32(eH)>>(uint(dt)%32))&W)+uint32(_consts[31]))
GO= *_i32(a,uint32(int32(uint32(eH)>>(uint(du)%32))&W)+uint32(_consts[32]))
GP= *_i32(a,uint32(eH&dv<<(uint(dw)%32))+uint32(_consts[33]))
pN=GM^(GN^(GO^GP))
pO=pI-1
if pO!=0{pD=pJ
cl=cl+20
pE=pM
pF=pN
pG=pL
pH=pK
pI=pO
goto ep
}
pP=20
cm=ck+gN*pP-pP
pQ=pJ
pR=pM
pS=pN
pT=pL
pU=pK
eq:GQ= *_i32(a,uint32(cm)+16)
GR= *_i32(a,uint32(cm)+12)
GS= *_i32(a,uint32(cm)+8)
GT= *_i32(a,uint32(cm)+4)
GU= *_i32(a,uint32(cm))
pV=GU^pQ
H=8
I=255
J=2
GV= *_i32(a,uint32(pV&I<<(uint(J)%32))+uint32(_consts[29]))
pW=int32(uint32(pV)>>(uint(H)%32))^GV
GW= *_i32(a,uint32(pW&I<<(uint(J)%32))+uint32(_consts[29]))
pX=int32(uint32(pW)>>(uint(H)%32))^GW
GX= *_i32(a,uint32(pX&I<<(uint(J)%32))+uint32(_consts[29]))
pY=int32(uint32(pX)>>(uint(H)%32))^GX
GY= *_i32(a,uint32(pY&I<<(uint(J)%32))+uint32(_consts[29]))
pZ=GT^(GY^pS)^int32(uint32(pY)>>(uint(H)%32))
GZ= *_i32(a,uint32(pZ&I<<(uint(J)%32))+uint32(_consts[29]))
p0=int32(uint32(pZ)>>(uint(H)%32))^GZ
G1= *_i32(a,uint32(p0&I<<(uint(J)%32))+uint32(_consts[29]))
p1=int32(uint32(p0)>>(uint(H)%32))^G1
G2= *_i32(a,uint32(p1&I<<(uint(J)%32))+uint32(_consts[29]))
p2=int32(uint32(p1)>>(uint(H)%32))^G2
G3= *_i32(a,uint32(p2&I<<(uint(J)%32))+uint32(_consts[29]))
p3=GS^(G3^pR)^int32(uint32(p2)>>(uint(H)%32))
G5= *_i32(a,uint32(p3&I<<(uint(J)%32))+uint32(_consts[29]))
p4=int32(uint32(p3)>>(uint(H)%32))^G5
G6= *_i32(a,uint32(p4&I<<(uint(J)%32))+uint32(_consts[29]))
p5=int32(uint32(p4)>>(uint(H)%32))^G6
G7= *_i32(a,uint32(p5&I<<(uint(J)%32))+uint32(_consts[29]))
p6=int32(uint32(p5)>>(uint(H)%32))^G7
G8= *_i32(a,uint32(p6&I<<(uint(J)%32))+uint32(_consts[29]))
p7=GR^(G8^pT)^int32(uint32(p6)>>(uint(H)%32))
G9= *_i32(a,uint32(p7&I<<(uint(J)%32))+uint32(_consts[29]))
p8=int32(uint32(p7)>>(uint(H)%32))^G9
Ha= *_i32(a,uint32(p8&I<<(uint(J)%32))+uint32(_consts[29]))
p9=int32(uint32(p8)>>(uint(H)%32))^Ha
Hb= *_i32(a,uint32(p9&I<<(uint(J)%32))+uint32(_consts[29]))
qa=int32(uint32(p9)>>(uint(H)%32))^Hb
Hc= *_i32(a,uint32(qa&I<<(uint(J)%32))+uint32(_consts[29]))
qb=GQ^(Hc^pU)^int32(uint32(qa)>>(uint(H)%32))
Hd= *_i32(a,uint32(qb&I<<(uint(J)%32))+uint32(_consts[29]))
qc=int32(uint32(qb)>>(uint(H)%32))^Hd
He= *_i32(a,uint32(qc&I<<(uint(J)%32))+uint32(_consts[29]))
qd=int32(uint32(qc)>>(uint(H)%32))^He
Hf= *_i32(a,uint32(qd&I<<(uint(J)%32))+uint32(_consts[29]))
qe=int32(uint32(qd)>>(uint(H)%32))^Hf
Hg= *_i32(a,uint32(qe&I<<(uint(J)%32))+uint32(_consts[29]))
gO=cm+20
eI=cG+gN*-20
gP=int32(uint32(qe)>>(uint(H)%32))^Hg
goto ed
ax:ck=pu
cG=pv
cH=gJ
goto v
ay:ck=pw
cG=px
cH=gL
goto v
az:ck=pz
cG=pA
cH=gM
goto v
eo:cm=ck
pQ=cH
pR=a7
pS=a7
pT=a7
pU=a7
goto eq
ee:aC=gO
qf=eI
gQ=gP
er:Hh=int32(*_u8(a,uint32(aC)))
bK=255
a8=2
Hi= *_i32(a,uint32((Hh^gQ)&bK<<(uint(a8)%32))+uint32(_consts[29]))
aD=8
qg=Hi^int32(uint32(gQ)>>(uint(aD)%32))
Hj=int32(*_u8(a,uint32(aC+1)))
Hk= *_i32(a,uint32((Hj^qg)&bK<<(uint(a8)%32))+uint32(_consts[29]))
qh=int32(uint32(qg)>>(uint(aD)%32))^Hk
Hl=int32(*_u8(a,uint32(aC+a8)))
Hm= *_i32(a,uint32((Hl^qh)&bK<<(uint(a8)%32))+uint32(_consts[29]))
qi=int32(uint32(qh)>>(uint(aD)%32))^Hm
Hn=int32(*_u8(a,uint32(aC+3)))
Ho= *_i32(a,uint32((Hn^qi)&bK<<(uint(a8)%32))+uint32(_consts[29]))
qj=int32(uint32(qi)>>(uint(aD)%32))^Ho
Hp=int32(*_u8(a,uint32(aC+4)))
Hq= *_i32(a,uint32((Hp^qj)&bK<<(uint(a8)%32))+uint32(_consts[29]))
qk=int32(uint32(qj)>>(uint(aD)%32))^Hq
Hr=int32(*_u8(a,uint32(aC+5)))
Hs= *_i32(a,uint32((Hr^qk)&bK<<(uint(a8)%32))+uint32(_consts[29]))
ql=int32(uint32(qk)>>(uint(aD)%32))^Hs
Ht=int32(*_u8(a,uint32(aC+6)))
Hu= *_i32(a,uint32((Ht^ql)&bK<<(uint(a8)%32))+uint32(_consts[29]))
qm=int32(uint32(ql)>>(uint(aD)%32))^Hu
qn=7
Hv=int32(*_u8(a,uint32(aC+qn)))
Hw= *_i32(a,uint32((Hv^qm)&bK<<(uint(a8)%32))+uint32(_consts[29]))
qo=int32(uint32(qm)>>(uint(aD)%32))^Hw
qp=aC+aD
gR=qf-aD
if uint32(qn)<uint32(gR){aC=qp
qf=gR
gQ=qo
goto er
}
bL=qp
bM=gR
eJ=qo
goto ef
eh:qt= *_i32(a,uint32(h)+20)
qu=1
*_i32(a,uint32(h)+20)=qt+qu
HL= *_i32(a,uint32(h)+8)
HM=int32(*_u8(a,uint32(h)+uint32(_consts[24])))
*_u8(a,uint32(qt+HL))=uint8(HM)
qv= *_i32(a,uint32(h)+20)
*_i32(a,uint32(h)+20)=qv+qu
HN= *_i32(a,uint32(h)+8)
HO=int32(*_u8(a,uint32(h)+uint32(_consts[28])))
*_u8(a,uint32(qv+HN))=uint8(HO)
qw=0
*_u16(a,uint32(h)+uint32(_consts[24]))=uint16(qw)
qy=qw
goto ej
ek:aE=qz
goto el
em:HT= *_i32(a,uint32(l0)+12)
HU= *_i32(a,uint32(h)+16)
base.MemoryCopy(m,HT,HU,aE)
goto en
b0:rG=0
goto b5
b1:if ag&3==0{co=ag
cI=cn
cJ=eK
goto w
}
H8=int32(*_u8(a,uint32(ag)))
H9= *_i32(a,uint32((H8^eK)&255<<2)+uint32(_consts[29]))
gZ=H9^int32(uint32(eK)>>8)
qI=1
qJ=ag+qI
qK=cn-qI
if qK==0{goto aA
}
if qJ&3==0{goto aA
}
Ia=int32(*_u8(a,uint32(ag)+1))
g0=2
Ib= *_i32(a,uint32((Ia^gZ)&255<<(uint(g0)%32))+uint32(_consts[29]))
g1=Ib^int32(uint32(gZ)>>8)
qL=ag+g0
qM=cn-g0
if qM==0{goto aB
}
if qL&3==0{goto aB
}
Ic=int32(*_u8(a,uint32(ag)+2))
Id= *_i32(a,uint32((Ic^g1)&255<<2)+uint32(_consts[29]))
g2=Id^int32(uint32(g1)>>8)
qN=3
qO=ag+qN
qP=cn-qN
if qP==0{goto aC
}
if qO&3==0{goto aC
}
Ie=int32(*_u8(a,uint32(ag)+3))
If= *_i32(a,uint32((Ie^g2)&255<<2)+uint32(_consts[29]))
qQ=4
co=ag+qQ
cI=cn-qQ
cJ=If^int32(uint32(g2)>>8)
w:g3=base.I32_div_u_s(cI,int32(20))
qR=g3-1
if qR==0{goto es
}
qS=cJ
cp=co
qT=a9
qU=a9
qV=a9
qW=a9
qX=qR
et:Ig= *_i32(a,uint32(cp))
eL=Ig^qS
dy=22
X=1020
Ih= *_i32(a,uint32(int32(uint32(eL)>>(uint(dy)%32))&X)+uint32(_consts[30]))
dz=14
Ii= *_i32(a,uint32(int32(uint32(eL)>>(uint(dz)%32))&X)+uint32(_consts[31]))
dA=6
Ij= *_i32(a,uint32(int32(uint32(eL)>>(uint(dA)%32))&X)+uint32(_consts[32]))
dB=255
dC=2
Ik= *_i32(a,uint32(eL&dB<<(uint(dC)%32))+uint32(_consts[33]))
qY=Ih^(Ii^(Ij^Ik))
Il= *_i32(a,uint32(cp+16))
eM=Il^qW
Im= *_i32(a,uint32(int32(uint32(eM)>>(uint(dy)%32))&X)+uint32(_consts[30]))
In= *_i32(a,uint32(int32(uint32(eM)>>(uint(dz)%32))&X)+uint32(_consts[31]))
Io= *_i32(a,uint32(int32(uint32(eM)>>(uint(dA)%32))&X)+uint32(_consts[32]))
Ip= *_i32(a,uint32(eM&dB<<(uint(dC)%32))+uint32(_consts[33]))
qZ=Im^(In^(Io^Ip))
Iq= *_i32(a,uint32(cp+12))
eN=Iq^qV
Ir= *_i32(a,uint32(int32(uint32(eN)>>(uint(dy)%32))&X)+uint32(_consts[30]))
Is= *_i32(a,uint32(int32(uint32(eN)>>(uint(dz)%32))&X)+uint32(_consts[31]))
It= *_i32(a,uint32(int32(uint32(eN)>>(uint(dA)%32))&X)+uint32(_consts[32]))
Iu= *_i32(a,uint32(eN&dB<<(uint(dC)%32))+uint32(_consts[33]))
q0=Ir^(Is^(It^Iu))
Iv= *_i32(a,uint32(cp+8))
eO=Iv^qT
Iw= *_i32(a,uint32(int32(uint32(eO)>>(uint(dy)%32))&X)+uint32(_consts[30]))
Ix= *_i32(a,uint32(int32(uint32(eO)>>(uint(dz)%32))&X)+uint32(_consts[31]))
Iy= *_i32(a,uint32(int32(uint32(eO)>>(uint(dA)%32))&X)+uint32(_consts[32]))
Iz= *_i32(a,uint32(eO&dB<<(uint(dC)%32))+uint32(_consts[33]))
q1=Iw^(Ix^(Iy^Iz))
IA= *_i32(a,uint32(cp+4))
eP=IA^qU
IB= *_i32(a,uint32(int32(uint32(eP)>>(uint(dy)%32))&X)+uint32(_consts[30]))
IC= *_i32(a,uint32(int32(uint32(eP)>>(uint(dz)%32))&X)+uint32(_consts[31]))
ID= *_i32(a,uint32(int32(uint32(eP)>>(uint(dA)%32))&X)+uint32(_consts[32]))
IE= *_i32(a,uint32(eP&dB<<(uint(dC)%32))+uint32(_consts[33]))
q2=IB^(IC^(ID^IE))
q3=qX-1
if q3!=0{qS=qY
cp=cp+20
qT=q1
qU=q2
qV=q0
qW=qZ
qX=q3
goto et
}
q4=20
cq=co+g3*q4-q4
q5=qY
q6=q1
q7=q2
q8=q0
q9=qZ
eu:IF= *_i32(a,uint32(cq)+16)
IG= *_i32(a,uint32(cq)+12)
IH= *_i32(a,uint32(cq)+8)
II= *_i32(a,uint32(cq)+4)
IJ= *_i32(a,uint32(cq))
ra=IJ^q5
K=8
L=255
N=2
IK= *_i32(a,uint32(ra&L<<(uint(N)%32))+uint32(_consts[29]))
rb=int32(uint32(ra)>>(uint(K)%32))^IK
IL= *_i32(a,uint32(rb&L<<(uint(N)%32))+uint32(_consts[29]))
rc=int32(uint32(rb)>>(uint(K)%32))^IL
IM= *_i32(a,uint32(rc&L<<(uint(N)%32))+uint32(_consts[29]))
rd=int32(uint32(rc)>>(uint(K)%32))^IM
IN= *_i32(a,uint32(rd&L<<(uint(N)%32))+uint32(_consts[29]))
re=II^(IN^q7)^int32(uint32(rd)>>(uint(K)%32))
IO= *_i32(a,uint32(re&L<<(uint(N)%32))+uint32(_consts[29]))
rf=int32(uint32(re)>>(uint(K)%32))^IO
IP= *_i32(a,uint32(rf&L<<(uint(N)%32))+uint32(_consts[29]))
rg=int32(uint32(rf)>>(uint(K)%32))^IP
IQ= *_i32(a,uint32(rg&L<<(uint(N)%32))+uint32(_consts[29]))
rh=int32(uint32(rg)>>(uint(K)%32))^IQ
IR= *_i32(a,uint32(rh&L<<(uint(N)%32))+uint32(_consts[29]))
ri=IH^(IR^q6)^int32(uint32(rh)>>(uint(K)%32))
IS= *_i32(a,uint32(ri&L<<(uint(N)%32))+uint32(_consts[29]))
rj=int32(uint32(ri)>>(uint(K)%32))^IS
IT= *_i32(a,uint32(rj&L<<(uint(N)%32))+uint32(_consts[29]))
rk=int32(uint32(rj)>>(uint(K)%32))^IT
IU= *_i32(a,uint32(rk&L<<(uint(N)%32))+uint32(_consts[29]))
rl=int32(uint32(rk)>>(uint(K)%32))^IU
IV= *_i32(a,uint32(rl&L<<(uint(N)%32))+uint32(_consts[29]))
rm=IG^(IV^q8)^int32(uint32(rl)>>(uint(K)%32))
IW= *_i32(a,uint32(rm&L<<(uint(N)%32))+uint32(_consts[29]))
rn=int32(uint32(rm)>>(uint(K)%32))^IW
IX= *_i32(a,uint32(rn&L<<(uint(N)%32))+uint32(_consts[29]))
ro=int32(uint32(rn)>>(uint(K)%32))^IX
IY= *_i32(a,uint32(ro&L<<(uint(N)%32))+uint32(_consts[29]))
rp=int32(uint32(ro)>>(uint(K)%32))^IY
IZ= *_i32(a,uint32(rp&L<<(uint(N)%32))+uint32(_consts[29]))
rq=IF^(IZ^q9)^int32(uint32(rp)>>(uint(K)%32))
I0= *_i32(a,uint32(rq&L<<(uint(N)%32))+uint32(_consts[29]))
rr=int32(uint32(rq)>>(uint(K)%32))^I0
I1= *_i32(a,uint32(rr&L<<(uint(N)%32))+uint32(_consts[29]))
rs=int32(uint32(rr)>>(uint(K)%32))^I1
I2= *_i32(a,uint32(rs&L<<(uint(N)%32))+uint32(_consts[29]))
rt=int32(uint32(rs)>>(uint(K)%32))^I2
I3= *_i32(a,uint32(rt&L<<(uint(N)%32))+uint32(_consts[29]))
g4=cq+20
eQ=cI+g3*-20
g5=int32(uint32(rt)>>(uint(K)%32))^I3
goto b2
aA:co=qJ
cI=qK
cJ=gZ
goto w
aB:co=qL
cI=qM
cJ=g1
goto w
aC:co=qO
cI=qP
cJ=g2
goto w
es:cq=co
q5=cJ
q6=a9
q7=a9
q8=a9
q9=a9
goto eu
b3:aF=g4
ru=eQ
g6=g5
ev:I4=int32(*_u8(a,uint32(aF)))
bO=255
ba=2
I5= *_i32(a,uint32((I4^g6)&bO<<(uint(ba)%32))+uint32(_consts[29]))
aG=8
rv=I5^int32(uint32(g6)>>(uint(aG)%32))
I6=int32(*_u8(a,uint32(aF+1)))
I7= *_i32(a,uint32((I6^rv)&bO<<(uint(ba)%32))+uint32(_consts[29]))
rw=int32(uint32(rv)>>(uint(aG)%32))^I7
I8=int32(*_u8(a,uint32(aF+ba)))
I9= *_i32(a,uint32((I8^rw)&bO<<(uint(ba)%32))+uint32(_consts[29]))
rx=int32(uint32(rw)>>(uint(aG)%32))^I9
Ja=int32(*_u8(a,uint32(aF+3)))
Jb= *_i32(a,uint32((Ja^rx)&bO<<(uint(ba)%32))+uint32(_consts[29]))
ry=int32(uint32(rx)>>(uint(aG)%32))^Jb
Jc=int32(*_u8(a,uint32(aF+4)))
Jd= *_i32(a,uint32((Jc^ry)&bO<<(uint(ba)%32))+uint32(_consts[29]))
rz=int32(uint32(ry)>>(uint(aG)%32))^Jd
Je=int32(*_u8(a,uint32(aF+5)))
Jf= *_i32(a,uint32((Je^rz)&bO<<(uint(ba)%32))+uint32(_consts[29]))
rA=int32(uint32(rz)>>(uint(aG)%32))^Jf
Jg=int32(*_u8(a,uint32(aF+6)))
Jh= *_i32(a,uint32((Jg^rA)&bO<<(uint(ba)%32))+uint32(_consts[29]))
rB=int32(uint32(rA)>>(uint(aG)%32))^Jh
rC=7
Ji=int32(*_u8(a,uint32(aF+rC)))
Jj= *_i32(a,uint32((Ji^rB)&bO<<(uint(ba)%32))+uint32(_consts[29]))
rD=int32(uint32(rB)>>(uint(aG)%32))^Jj
rE=aF+aG
g7=ru-aG
if uint32(rC)<uint32(g7){aF=rE
ru=g7
g6=rD
goto ev
}
bP=rE
bQ=g7
eR=rD
goto b4
bR:JA= *_i32(a,uint32(b)+12)
rH= *_i32(a,uint32(b)+20)
if uint32(JA)<uint32(rH+2){goto ew
}
he=rH
ex:rL=1
*_i32(a,uint32(b)+20)=he+rL
JJ= *_i32(a,uint32(b)+8)
JK= *_i32(a,uint32(l0)+48)
*_u8(a,uint32(JJ+he))=uint8(JK)
rM= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=rM+rL
JL= *_i32(a,uint32(b)+8)
JM= *_i32(a,uint32(l0)+48)
JN=int32(uint32(JM)>>8)
*_u8(a,uint32(rM+JL))=uint8(JN)
*_i32(a,uint32(l0)+48)=0
goto bS
ew:bb= *_i32(a,uint32(l0)+28)
Fn15015(m,bb)
a=m.M
rI= *_i32(a,uint32(bb)+20)
rJ= *_i32(a,uint32(l0)+16)
if uint32(rI)<uint32(rJ){goto ey
}
aH=rJ
ez:if aH==0{goto aD
}
if aH!=0{goto eA
}
eB:JD= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=JD+aH
JE= *_i32(a,uint32(bb)+16)
*_i32(a,uint32(bb)+16)=JE+aH
JF= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=JF+aH
JG= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=JG-aH
rK= *_i32(a,uint32(bb)+20)
*_i32(a,uint32(bb)+20)=rK-aH
if rK!=aH{goto aD
}
JH= *_i32(a,uint32(bb)+8)
*_i32(a,uint32(bb)+16)=JH
aD:JI= *_i32(a,uint32(b)+20)
if JI!=0{goto bO
}
he=0
goto ex
ey:aH=rI
goto ez
eA:JB= *_i32(a,uint32(l0)+12)
JC= *_i32(a,uint32(bb)+16)
base.MemoryCopy(m,JB,JC,aH)
goto eB
bT:aI=rN
goto bU
bV:JO= *_i32(a,uint32(l0)+12)
JP= *_i32(a,uint32(bc)+16)
base.MemoryCopy(m,JO,JP,aI)
goto bW
bh:P=0
goto a
bi:JZ=Fn15000(m,c,ah)
a=m.M
cO=JZ
goto C
n:sv= *_i32(a,uint32(c)+116)
if 259<=uint32(sv){goto eC
}
Fn14997(m,c)
a=m.M
eT= *_i32(a,uint32(c)+116)
if ah!=0{goto aE
}
if 259<=uint32(eT){goto aE
}
dH=0
x:cO=dH
goto C
B:J1= *_i32(a,uint32(c)+116)
if J1!=0{goto aF
}
Fn14997(m,c)
a=m.M
J2= *_i32(a,uint32(c)+116)
if J2!=0{goto aF
}
if ah!=0{goto eD
}
dE=0
y:cO=dE
goto C
eD: *_i32(a,uint32(c)+uint32(_consts[27]))=0
if ah==4{goto eE
}
KR= *_i32(a,uint32(c)+uint32(_consts[34]))
if KR==0{goto aG
}
hi= *_i32(a,uint32(c)+92)
if 0<=hi{goto eF
}
sk=0
eG:KT= *_i32(a,uint32(c)+108)
Fn15016(m,c,sk,KT-hi,0)
a=m.M
KU= *_i32(a,uint32(c)+108)
*_i32(a,uint32(c)+92)=KU
bf= *_i32(a,uint32(c))
k= *_i32(a,uint32(bf)+28)
sl= *_i32(a,uint32(k)+uint32(_consts[23]))
if sl==16{goto eH
}
if sl<8{goto eI
}
sq= *_i32(a,uint32(k)+20)
*_i32(a,uint32(k)+20)=sq+1
KZ= *_i32(a,uint32(k)+8)
K0=int32(*_u8(a,uint32(k)+uint32(_consts[24])))
*_u8(a,uint32(sq+KZ))=uint8(K0)
K1=int32(*_u8(a,uint32(k)+uint32(_consts[28])))
*_u16(a,uint32(k)+uint32(_consts[24]))=uint16(K1)
K2= *_i32(a,uint32(k)+uint32(_consts[23]))
sr=K2-8
eJ: *_i32(a,uint32(k)+uint32(_consts[23]))=sr
eI:ss= *_i32(a,uint32(k)+20)
st= *_i32(a,uint32(bf)+16)
if uint32(ss)<uint32(st){goto eK
}
aL=st
eL:if aL==0{goto aH
}
if aL!=0{goto eM
}
eN:K5= *_i32(a,uint32(bf)+12)
*_i32(a,uint32(bf)+12)=K5+aL
K6= *_i32(a,uint32(k)+16)
*_i32(a,uint32(k)+16)=K6+aL
K7= *_i32(a,uint32(bf)+20)
*_i32(a,uint32(bf)+20)=K7+aL
K8= *_i32(a,uint32(bf)+16)
*_i32(a,uint32(bf)+16)=K8-aL
su= *_i32(a,uint32(k)+20)
*_i32(a,uint32(k)+20)=su-aL
if aL!=su{goto aH
}
K9= *_i32(a,uint32(k)+8)
*_i32(a,uint32(k)+16)=K9
aH:La= *_i32(a,uint32(c))
Lb= *_i32(a,uint32(La)+16)
if Lb!=0{goto aG
}
dE=0
goto y
eO:dE=0
goto y
aF:hf=0
*_i32(a,uint32(c)+96)=hf
J3= *_i32(a,uint32(c)+56)
J4= *_i32(a,uint32(c)+108)
rR=int32(*_u8(a,uint32(J3+J4)))
rS= *_i32(a,uint32(c)+uint32(_consts[34]))
cL=1
*_i32(a,uint32(c)+uint32(_consts[34]))=rS+cL
J5= *_i32(a,uint32(c)+uint32(_consts[35]))
*_u8(a,uint32(rS+J5))=uint8(hf)
rT= *_i32(a,uint32(c)+uint32(_consts[34]))
*_i32(a,uint32(c)+uint32(_consts[34]))=rT+cL
J6= *_i32(a,uint32(c)+uint32(_consts[35]))
*_u8(a,uint32(rT+J6))=uint8(hf)
rU= *_i32(a,uint32(c)+uint32(_consts[34]))
*_i32(a,uint32(c)+uint32(_consts[34]))=rU+cL
J7= *_i32(a,uint32(c)+uint32(_consts[35]))
*_u8(a,uint32(rU+J7))=uint8(rR)
rV=c+148+rR<<2
J8=int32(*_u16(a,uint32(rV)))
J9=J8+cL
*_u16(a,uint32(rV))=uint16(J9)
Ka= *_i32(a,uint32(c)+116)
*_i32(a,uint32(c)+116)=Ka-cL
Kb= *_i32(a,uint32(c)+108)
rW=Kb+cL
*_i32(a,uint32(c)+108)=rW
Kc= *_i32(a,uint32(c)+uint32(_consts[34]))
Kd= *_i32(a,uint32(c)+uint32(_consts[36]))
if Kc!=Kd{goto B
}
hg= *_i32(a,uint32(c)+92)
if 0<=hg{goto eP
}
rX=0
eQ:Fn15016(m,c,rX,rW-hg,0)
a=m.M
Kf= *_i32(a,uint32(c)+108)
*_i32(a,uint32(c)+92)=Kf
bd= *_i32(a,uint32(c))
i= *_i32(a,uint32(bd)+28)
rY= *_i32(a,uint32(i)+uint32(_consts[23]))
if rY==16{goto eR
}
if rY<8{goto eS
}
r3= *_i32(a,uint32(i)+20)
*_i32(a,uint32(i)+20)=r3+1
Kk= *_i32(a,uint32(i)+8)
Kl=int32(*_u8(a,uint32(i)+uint32(_consts[24])))
*_u8(a,uint32(r3+Kk))=uint8(Kl)
Km=int32(*_u8(a,uint32(i)+uint32(_consts[28])))
*_u16(a,uint32(i)+uint32(_consts[24]))=uint16(Km)
Kn= *_i32(a,uint32(i)+uint32(_consts[23]))
r4=Kn-8
eT: *_i32(a,uint32(i)+uint32(_consts[23]))=r4
eS:r5= *_i32(a,uint32(i)+20)
r6= *_i32(a,uint32(bd)+16)
if uint32(r5)<uint32(r6){goto eU
}
aJ=r6
eV:if aJ==0{goto aI
}
if aJ!=0{goto eW
}
eX:Kq= *_i32(a,uint32(bd)+12)
*_i32(a,uint32(bd)+12)=Kq+aJ
Kr= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=Kr+aJ
Ks= *_i32(a,uint32(bd)+20)
*_i32(a,uint32(bd)+20)=Ks+aJ
Kt= *_i32(a,uint32(bd)+16)
*_i32(a,uint32(bd)+16)=Kt-aJ
r7= *_i32(a,uint32(i)+20)
*_i32(a,uint32(i)+20)=r7-aJ
if aJ!=r7{goto aI
}
Ku= *_i32(a,uint32(i)+8)
*_i32(a,uint32(i)+16)=Ku
aI:Kv= *_i32(a,uint32(c))
Kw= *_i32(a,uint32(Kv)+16)
if Kw!=0{goto B
}
goto eO
eP:Ke= *_i32(a,uint32(c)+56)
rX=Ke+hg
goto eQ
eR:rZ= *_i32(a,uint32(i)+20)
r0=1
*_i32(a,uint32(i)+20)=rZ+r0
Kg= *_i32(a,uint32(i)+8)
Kh=int32(*_u8(a,uint32(i)+uint32(_consts[24])))
*_u8(a,uint32(rZ+Kg))=uint8(Kh)
r1= *_i32(a,uint32(i)+20)
*_i32(a,uint32(i)+20)=r1+r0
Ki= *_i32(a,uint32(i)+8)
Kj=int32(*_u8(a,uint32(i)+uint32(_consts[28])))
*_u8(a,uint32(r1+Ki))=uint8(Kj)
r2=0
*_u16(a,uint32(i)+uint32(_consts[24]))=uint16(r2)
r4=r2
goto eT
eU:aJ=r5
goto eV
eW:Ko= *_i32(a,uint32(bd)+12)
Kp= *_i32(a,uint32(i)+16)
base.MemoryCopy(m,Ko,Kp,aJ)
goto eX
eE:hh= *_i32(a,uint32(c)+92)
if 0<=hh{goto eY
}
r8=0
eZ:Ky= *_i32(a,uint32(c)+108)
Fn15016(m,c,r8,Ky-hh,1)
a=m.M
Kz= *_i32(a,uint32(c)+108)
*_i32(a,uint32(c)+92)=Kz
be= *_i32(a,uint32(c))
j= *_i32(a,uint32(be)+28)
r9= *_i32(a,uint32(j)+uint32(_consts[23]))
if r9==16{goto e0
}
if r9<8{goto e1
}
se= *_i32(a,uint32(j)+20)
*_i32(a,uint32(j)+20)=se+1
KE= *_i32(a,uint32(j)+8)
KF=int32(*_u8(a,uint32(j)+uint32(_consts[24])))
*_u8(a,uint32(se+KE))=uint8(KF)
KG=int32(*_u8(a,uint32(j)+uint32(_consts[28])))
*_u16(a,uint32(j)+uint32(_consts[24]))=uint16(KG)
KH= *_i32(a,uint32(j)+uint32(_consts[23]))
sf=KH-8
e2: *_i32(a,uint32(j)+uint32(_consts[23]))=sf
e1:sg= *_i32(a,uint32(j)+20)
sh= *_i32(a,uint32(be)+16)
if uint32(sg)<uint32(sh){goto e3
}
aK=sh
e4:if aK==0{goto aJ
}
if aK!=0{goto e5
}
e6:KK= *_i32(a,uint32(be)+12)
*_i32(a,uint32(be)+12)=KK+aK
KL= *_i32(a,uint32(j)+16)
*_i32(a,uint32(j)+16)=KL+aK
KM= *_i32(a,uint32(be)+20)
*_i32(a,uint32(be)+20)=KM+aK
KN= *_i32(a,uint32(be)+16)
*_i32(a,uint32(be)+16)=KN-aK
si= *_i32(a,uint32(j)+20)
*_i32(a,uint32(j)+20)=si-aK
if aK!=si{goto aJ
}
KO= *_i32(a,uint32(j)+8)
*_i32(a,uint32(j)+16)=KO
aJ:KP= *_i32(a,uint32(c))
KQ= *_i32(a,uint32(KP)+16)
if KQ!=0{goto e7
}
sj=2
e8:dE=sj
goto y
eY:Kx= *_i32(a,uint32(c)+56)
r8=Kx+hh
goto eZ
e0:sa= *_i32(a,uint32(j)+20)
sb=1
*_i32(a,uint32(j)+20)=sa+sb
KA= *_i32(a,uint32(j)+8)
KB=int32(*_u8(a,uint32(j)+uint32(_consts[24])))
*_u8(a,uint32(sa+KA))=uint8(KB)
sc= *_i32(a,uint32(j)+20)
*_i32(a,uint32(j)+20)=sc+sb
KC= *_i32(a,uint32(j)+8)
KD=int32(*_u8(a,uint32(j)+uint32(_consts[28])))
*_u8(a,uint32(sc+KC))=uint8(KD)
sd=0
*_u16(a,uint32(j)+uint32(_consts[24]))=uint16(sd)
sf=sd
goto e2
e3:aK=sg
goto e4
e5:KI= *_i32(a,uint32(be)+12)
KJ= *_i32(a,uint32(j)+16)
base.MemoryCopy(m,KI,KJ,aK)
goto e6
e7:sj=3
goto e8
aG:dE=1
goto y
eF:KS= *_i32(a,uint32(c)+56)
sk=KS+hi
goto eG
eH:sm= *_i32(a,uint32(k)+20)
sn=1
*_i32(a,uint32(k)+20)=sm+sn
KV= *_i32(a,uint32(k)+8)
KW=int32(*_u8(a,uint32(k)+uint32(_consts[24])))
*_u8(a,uint32(sm+KV))=uint8(KW)
so= *_i32(a,uint32(k)+20)
*_i32(a,uint32(k)+20)=so+sn
KX= *_i32(a,uint32(k)+8)
KY=int32(*_u8(a,uint32(k)+uint32(_consts[28])))
*_u8(a,uint32(so+KX))=uint8(KY)
sp=0
*_u16(a,uint32(k)+uint32(_consts[24]))=uint16(sp)
sr=sp
goto eJ
eK:aL=ss
goto eL
eM:K3= *_i32(a,uint32(bf)+12)
K4= *_i32(a,uint32(k)+16)
base.MemoryCopy(m,K3,K4,aL)
goto eN
e9: *_i32(a,uint32(c)+uint32(_consts[27]))=0
if ah==4{goto fa
}
Ms= *_i32(a,uint32(c)+uint32(_consts[34]))
if Ms==0{goto aK
}
hq= *_i32(a,uint32(c)+92)
if 0<=hq{goto fb
}
tl=0
fc:Mu= *_i32(a,uint32(c)+108)
Fn15016(m,c,tl,Mu-hq,0)
a=m.M
Mv= *_i32(a,uint32(c)+108)
*_i32(a,uint32(c)+92)=Mv
bi= *_i32(a,uint32(c))
o= *_i32(a,uint32(bi)+28)
tm= *_i32(a,uint32(o)+uint32(_consts[23]))
if tm==16{goto fd
}
if tm<8{goto fe
}
tr= *_i32(a,uint32(o)+20)
*_i32(a,uint32(o)+20)=tr+1
MA= *_i32(a,uint32(o)+8)
MB=int32(*_u8(a,uint32(o)+uint32(_consts[24])))
*_u8(a,uint32(tr+MA))=uint8(MB)
MC=int32(*_u8(a,uint32(o)+uint32(_consts[28])))
*_u16(a,uint32(o)+uint32(_consts[24]))=uint16(MC)
MD= *_i32(a,uint32(o)+uint32(_consts[23]))
ts=MD-8
ff: *_i32(a,uint32(o)+uint32(_consts[23]))=ts
fe:tt= *_i32(a,uint32(o)+20)
tu= *_i32(a,uint32(bi)+16)
if uint32(tt)<uint32(tu){goto fg
}
aP=tu
fh:if aP==0{goto aL
}
if aP!=0{goto fi
}
fj:MG= *_i32(a,uint32(bi)+12)
*_i32(a,uint32(bi)+12)=MG+aP
MH= *_i32(a,uint32(o)+16)
*_i32(a,uint32(o)+16)=MH+aP
MI= *_i32(a,uint32(bi)+20)
*_i32(a,uint32(bi)+20)=MI+aP
MJ= *_i32(a,uint32(bi)+16)
*_i32(a,uint32(bi)+16)=MJ-aP
tv= *_i32(a,uint32(o)+20)
*_i32(a,uint32(o)+20)=tv-aP
if aP!=tv{goto aL
}
MK= *_i32(a,uint32(o)+8)
*_i32(a,uint32(o)+16)=MK
aL:ML= *_i32(a,uint32(c))
MM= *_i32(a,uint32(ML)+16)
if MM!=0{goto aK
}
dH=0
goto x
fk:dH=0
goto x
aM:ho= *_i32(a,uint32(c)+92)
if 0<=ho{goto fl
}
sY=0
fm:Fn15016(m,c,sY,sX-ho,0)
a=m.M
LN= *_i32(a,uint32(c)+108)
*_i32(a,uint32(c)+92)=LN
bg= *_i32(a,uint32(c))
l= *_i32(a,uint32(bg)+28)
sZ= *_i32(a,uint32(l)+uint32(_consts[23]))
if sZ==16{goto fn
}
if sZ<8{goto fo
}
s4= *_i32(a,uint32(l)+20)
*_i32(a,uint32(l)+20)=s4+1
LS= *_i32(a,uint32(l)+8)
LT=int32(*_u8(a,uint32(l)+uint32(_consts[24])))
*_u8(a,uint32(s4+LS))=uint8(LT)
LU=int32(*_u8(a,uint32(l)+uint32(_consts[28])))
*_u16(a,uint32(l)+uint32(_consts[24]))=uint16(LU)
LV= *_i32(a,uint32(l)+uint32(_consts[23]))
s5=LV-8
fp: *_i32(a,uint32(l)+uint32(_consts[23]))=s5
fo:s6= *_i32(a,uint32(l)+20)
s7= *_i32(a,uint32(bg)+16)
if uint32(s6)<uint32(s7){goto fq
}
aN=s7
fr:if aN==0{goto aN
}
if aN!=0{goto fs
}
ft:LY= *_i32(a,uint32(bg)+12)
*_i32(a,uint32(bg)+12)=LY+aN
LZ= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l)+16)=LZ+aN
L0= *_i32(a,uint32(bg)+20)
*_i32(a,uint32(bg)+20)=L0+aN
L2= *_i32(a,uint32(bg)+16)
*_i32(a,uint32(bg)+16)=L2-aN
s8= *_i32(a,uint32(l)+20)
*_i32(a,uint32(l)+20)=s8-aN
if aN!=s8{goto aN
}
L3= *_i32(a,uint32(l)+8)
*_i32(a,uint32(l)+16)=L3
aN:L6= *_i32(a,uint32(c))
L7= *_i32(a,uint32(L6)+16)
if L7!=0{goto n
}
goto fk
aO:LC= *_i32(a,uint32(c)+56)
sR=int32(*_u8(a,uint32(LC+sQ)))
cN=1
*_i32(a,uint32(c)+uint32(_consts[34]))=hn+cN
LD= *_i32(a,uint32(c)+uint32(_consts[35]))
sS=0
*_u8(a,uint32(LD+hn))=uint8(sS)
sT= *_i32(a,uint32(c)+uint32(_consts[34]))
*_i32(a,uint32(c)+uint32(_consts[34]))=sT+cN
LE= *_i32(a,uint32(c)+uint32(_consts[35]))
*_u8(a,uint32(sT+LE))=uint8(sS)
sU= *_i32(a,uint32(c)+uint32(_consts[34]))
*_i32(a,uint32(c)+uint32(_consts[34]))=sU+cN
LF= *_i32(a,uint32(c)+uint32(_consts[35]))
*_u8(a,uint32(sU+LF))=uint8(sR)
sV=c+148+sR<<2
LG=int32(*_u16(a,uint32(sV)))
LH=LG+cN
*_u16(a,uint32(sV))=uint16(LH)
LI= *_i32(a,uint32(c)+116)
*_i32(a,uint32(c)+116)=LI-cN
LJ= *_i32(a,uint32(c)+108)
sW=LJ+cN
*_i32(a,uint32(c)+108)=sW
LK= *_i32(a,uint32(c)+uint32(_consts[34]))
LL= *_i32(a,uint32(c)+uint32(_consts[36]))
if LK!=LL{goto n
}
sX=sW
goto aM
l:LB= *_i32(a,uint32(c)+uint32(_consts[34]))
sQ=dG
hn=LB
goto aO
aP:if aM==0{dG=aM
goto l
}
sx= *_i32(a,uint32(c)+56)
dF=sx+aM
ai=int32(*_u8(a,uint32(dF-1)))
Ld=int32(*_u8(a,uint32(dF)))
if ai!=Ld{dG=aM
goto l
}
Le=int32(*_u8(a,uint32(dF)+1))
if ai!=Le{dG=aM
goto l
}
Lf=int32(*_u8(a,uint32(dF)+2))
if ai!=Lf{dG=aM
goto l
}
hk=sx
hl=2
fu:bS=aM+hk
sy=bS+3
Lg=int32(*_u8(a,uint32(sy)))
if ai!=Lg{bT=sy
goto k
}
sz=bS+4
Lh=int32(*_u8(a,uint32(sz)))
if ai!=Lh{bT=sz
goto k
}
sA=bS+5
Li=int32(*_u8(a,uint32(sA)))
if ai!=Li{bT=sA
goto k
}
sB=bS+6
Lj=int32(*_u8(a,uint32(sB)))
if ai!=Lj{bT=sB
goto k
}
sC=bS+7
Lk=int32(*_u8(a,uint32(sC)))
if ai!=Lk{bT=sC
goto k
}
sD=bS+8
Ll=int32(*_u8(a,uint32(sD)))
if ai!=Ll{bT=sD
goto k
}
sE=bS+9
Lm=int32(*_u8(a,uint32(sE)))
if ai!=Lm{bT=sE
goto k
}
sF=hk+8
Ln=int32(*_u8(a,uint32(bS+10)))
if Ln==ai{goto fv
}
fw:bT=aM+sF+2
k:sG=bT-(dF+258)+258
if uint32(sG)<uint32(hj){goto fx
}
eU=hj
fy: *_i32(a,uint32(c)+96)=eU
hm= *_i32(a,uint32(c)+uint32(_consts[34]))
if uint32(eU)<3{sQ=aM
hn=hm
goto aO
}
cM=1
*_i32(a,uint32(c)+uint32(_consts[34]))=hm+cM
Lo= *_i32(a,uint32(c)+uint32(_consts[35]))
*_u8(a,uint32(Lo+hm))=uint8(cM)
sH= *_i32(a,uint32(c)+uint32(_consts[34]))
*_i32(a,uint32(c)+uint32(_consts[34]))=sH+cM
Lp= *_i32(a,uint32(c)+uint32(_consts[35]))
sI=0
*_u8(a,uint32(sH+Lp))=uint8(sI)
sJ= *_i32(a,uint32(c)+uint32(_consts[34]))
*_i32(a,uint32(c)+uint32(_consts[34]))=sJ+cM
Lq= *_i32(a,uint32(c)+uint32(_consts[35]))
sK=eU-3
*_u8(a,uint32(sJ+Lq))=uint8(sK)
sL= *_i32(a,uint32(c)+96)
*_i32(a,uint32(c)+96)=sI
Lr=int32(*_u8(a,uint32(sK&255)+uint32(_consts[37])))
sM=2
sN=c+1176+Lr<<(uint(sM)%32)
Ls=int32(*_u16(a,uint32(sN)))
Lt=Ls+cM
*_u16(a,uint32(sN))=uint16(Lt)
Lu=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
sO=c+2440+Lu<<(uint(sM)%32)
Lv=int32(*_u16(a,uint32(sO)))
Lw=Lv+cM
*_u16(a,uint32(sO))=uint16(Lw)
Lx= *_i32(a,uint32(c)+116)
*_i32(a,uint32(c)+116)=Lx-sL
Ly= *_i32(a,uint32(c)+108)
sP=sL+Ly
*_i32(a,uint32(c)+108)=sP
Lz= *_i32(a,uint32(c)+uint32(_consts[34]))
LA= *_i32(a,uint32(c)+uint32(_consts[36]))
if Lz!=LA{goto n
}
sX=sP
goto aM
eC: *_i32(a,uint32(c)+96)=0
Lc= *_i32(a,uint32(c)+108)
hj=sv
aM=Lc
goto aP
aE:if eT==0{goto e9
}
*_i32(a,uint32(c)+96)=0
sw= *_i32(a,uint32(c)+108)
if uint32(eT)<3{dG=sw
goto l
}
hj=eT
aM=sw
goto aP
fv:if uint32(hl)<250{hk=sF
hl=hl+8
goto fu
}
goto fw
fx:eU=sG
goto fy
fl:LM= *_i32(a,uint32(c)+56)
sY=LM+ho
goto fm
fn:s0= *_i32(a,uint32(l)+20)
s1=1
*_i32(a,uint32(l)+20)=s0+s1
LO= *_i32(a,uint32(l)+8)
LP=int32(*_u8(a,uint32(l)+uint32(_consts[24])))
*_u8(a,uint32(s0+LO))=uint8(LP)
s2= *_i32(a,uint32(l)+20)
*_i32(a,uint32(l)+20)=s2+s1
LQ= *_i32(a,uint32(l)+8)
LR=int32(*_u8(a,uint32(l)+uint32(_consts[28])))
*_u8(a,uint32(s2+LQ))=uint8(LR)
s3=0
*_u16(a,uint32(l)+uint32(_consts[24]))=uint16(s3)
s5=s3
goto fp
fq:aN=s6
goto fr
fs:LW= *_i32(a,uint32(bg)+12)
LX= *_i32(a,uint32(l)+16)
base.MemoryCopy(m,LW,LX,aN)
goto ft
fa:hp= *_i32(a,uint32(c)+92)
if 0<=hp{goto fz
}
s9=0
fA:L9= *_i32(a,uint32(c)+108)
Fn15016(m,c,s9,L9-hp,1)
a=m.M
Ma= *_i32(a,uint32(c)+108)
*_i32(a,uint32(c)+92)=Ma
bh= *_i32(a,uint32(c))
n= *_i32(a,uint32(bh)+28)
ta= *_i32(a,uint32(n)+uint32(_consts[23]))
if ta==16{goto fB
}
if ta<8{goto fC
}
tf= *_i32(a,uint32(n)+20)
*_i32(a,uint32(n)+20)=tf+1
Mf= *_i32(a,uint32(n)+8)
Mg=int32(*_u8(a,uint32(n)+uint32(_consts[24])))
*_u8(a,uint32(tf+Mf))=uint8(Mg)
Mh=int32(*_u8(a,uint32(n)+uint32(_consts[28])))
*_u16(a,uint32(n)+uint32(_consts[24]))=uint16(Mh)
Mi= *_i32(a,uint32(n)+uint32(_consts[23]))
tg=Mi-8
fD: *_i32(a,uint32(n)+uint32(_consts[23]))=tg
fC:th= *_i32(a,uint32(n)+20)
ti= *_i32(a,uint32(bh)+16)
if uint32(th)<uint32(ti){goto fE
}
aO=ti
fF:if aO==0{goto aQ
}
if aO!=0{goto fG
}
fH:Ml= *_i32(a,uint32(bh)+12)
*_i32(a,uint32(bh)+12)=Ml+aO
Mm= *_i32(a,uint32(n)+16)
*_i32(a,uint32(n)+16)=Mm+aO
Mn= *_i32(a,uint32(bh)+20)
*_i32(a,uint32(bh)+20)=Mn+aO
Mo= *_i32(a,uint32(bh)+16)
*_i32(a,uint32(bh)+16)=Mo-aO
tj= *_i32(a,uint32(n)+20)
*_i32(a,uint32(n)+20)=tj-aO
if aO!=tj{goto aQ
}
Mp= *_i32(a,uint32(n)+8)
*_i32(a,uint32(n)+16)=Mp
aQ:Mq= *_i32(a,uint32(c))
Mr= *_i32(a,uint32(Mq)+16)
if Mr!=0{goto fI
}
tk=2
fJ:dH=tk
goto x
fz:L8= *_i32(a,uint32(c)+56)
s9=L8+hp
goto fA
fB:tb= *_i32(a,uint32(n)+20)
tc=1
*_i32(a,uint32(n)+20)=tb+tc
Mb= *_i32(a,uint32(n)+8)
Mc=int32(*_u8(a,uint32(n)+uint32(_consts[24])))
*_u8(a,uint32(tb+Mb))=uint8(Mc)
td= *_i32(a,uint32(n)+20)
*_i32(a,uint32(n)+20)=td+tc
Md= *_i32(a,uint32(n)+8)
Me=int32(*_u8(a,uint32(n)+uint32(_consts[28])))
*_u8(a,uint32(td+Md))=uint8(Me)
te=0
*_u16(a,uint32(n)+uint32(_consts[24]))=uint16(te)
tg=te
goto fD
fE:aO=th
goto fF
fG:Mj= *_i32(a,uint32(bh)+12)
Mk= *_i32(a,uint32(n)+16)
base.MemoryCopy(m,Mj,Mk,aO)
goto fH
fI:tk=3
goto fJ
aK:dH=1
goto x
fb:Mt= *_i32(a,uint32(c)+56)
tl=Mt+hq
goto fc
fd:tn= *_i32(a,uint32(o)+20)
to=1
*_i32(a,uint32(o)+20)=tn+to
Mw= *_i32(a,uint32(o)+8)
Mx=int32(*_u8(a,uint32(o)+uint32(_consts[24])))
*_u8(a,uint32(tn+Mw))=uint8(Mx)
tp= *_i32(a,uint32(o)+20)
*_i32(a,uint32(o)+20)=tp+to
My= *_i32(a,uint32(o)+8)
Mz=int32(*_u8(a,uint32(o)+uint32(_consts[28])))
*_u8(a,uint32(tp+My))=uint8(Mz)
tq=0
*_u16(a,uint32(o)+uint32(_consts[24]))=uint16(tq)
ts=tq
goto ff
fg:aP=tt
goto fh
fi:ME= *_i32(a,uint32(bi)+12)
MF= *_i32(a,uint32(o)+16)
base.MemoryCopy(m,ME,MF,aP)
goto fj
bj:return 0
bk: *_i32(a,uint32(c)+4)=666
goto bl
bm:MQ= *_i32(a,uint32(Y)+16)
if MQ!=0{aj=0
goto b
}
*_i32(a,uint32(c)+40)= -1
P=0
goto a
bn:MR=int32(*_u16(a,uint32(c)+uint32(_consts[24])))
hr= *_i32(a,uint32(c)+uint32(_consts[23]))
hs=int32(int64(MR)|int64(int32(2)<<(uint(hr)%32)))
*_u16(a,uint32(c)+uint32(_consts[24]))=uint16(hs)
if 14<=hr{goto fK
}
ht=hs
eV=hr+3
fL: *_i32(a,uint32(c)+uint32(_consts[23]))=eV
if 10<=eV{goto fM
}
hu=ht
eW=eV+7
fN: *_i32(a,uint32(c)+uint32(_consts[23]))=eW
if eW==16{goto fO
}
if eW<8{goto fP
}
tJ= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=tJ+1
M2= *_i32(a,uint32(c)+8)
*_u8(a,uint32(tJ+M2))=uint8(hu)
M3=int32(*_u8(a,uint32(c)+uint32(_consts[28])))
*_u16(a,uint32(c)+uint32(_consts[24]))=uint16(M3)
M4= *_i32(a,uint32(c)+uint32(_consts[23]))
tK=M4-8
fQ: *_i32(a,uint32(c)+uint32(_consts[23]))=tK
fP:goto o
fK:tw= *_i32(a,uint32(c)+20)
tx=1
*_i32(a,uint32(c)+20)=tw+tx
MS= *_i32(a,uint32(c)+8)
*_u8(a,uint32(tw+MS))=uint8(hs)
ty= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=ty+tx
MT= *_i32(a,uint32(c)+8)
MU=int32(*_u8(a,uint32(c)+uint32(_consts[28])))
*_u8(a,uint32(ty+MT))=uint8(MU)
tz= *_i32(a,uint32(c)+uint32(_consts[23]))
tA=int32(base.Ui32(int32(2))>>(uint(16-tz)%32))
*_u16(a,uint32(c)+uint32(_consts[24]))=uint16(tA)
ht=tA
eV=tz-13
goto fL
fM:tB= *_i32(a,uint32(c)+20)
tC=1
*_i32(a,uint32(c)+20)=tB+tC
MV= *_i32(a,uint32(c)+8)
*_u8(a,uint32(tB+MV))=uint8(ht)
tD= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=tD+tC
MW= *_i32(a,uint32(c)+8)
MX=int32(*_u8(a,uint32(c)+uint32(_consts[28])))
*_u8(a,uint32(tD+MW))=uint8(MX)
tE=0
*_u16(a,uint32(c)+uint32(_consts[24]))=uint16(tE)
MY= *_i32(a,uint32(c)+uint32(_consts[23]))
hu=tE
eW=MY-9
goto fN
fO:tF= *_i32(a,uint32(c)+20)
tG=1
*_i32(a,uint32(c)+20)=tF+tG
MZ= *_i32(a,uint32(c)+8)
*_u8(a,uint32(tF+MZ))=uint8(hu)
tH= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=tH+tG
M0= *_i32(a,uint32(c)+8)
M1=int32(*_u8(a,uint32(c)+uint32(_consts[28])))
*_u8(a,uint32(tH+M0))=uint8(M1)
tI=0
*_u16(a,uint32(c)+uint32(_consts[24]))=uint16(tI)
tK=tI
goto fQ
bo:M5=int32(*_u16(a,uint32(c)+uint32(_consts[24])))
tL=int32(int64(M5)|int64(eX<<(uint(eY)%32)))
*_u16(a,uint32(c)+uint32(_consts[24]))=uint16(tL)
tM= *_i32(a,uint32(c)+20)
tN=1
*_i32(a,uint32(c)+20)=tM+tN
M6= *_i32(a,uint32(c)+8)
*_u8(a,uint32(tM+M6))=uint8(tL)
tO= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=tO+tN
M7= *_i32(a,uint32(c)+8)
M8=int32(*_u8(a,uint32(c)+uint32(_consts[28])))
*_u8(a,uint32(tO+M7))=uint8(M8)
tP= *_i32(a,uint32(c)+uint32(_consts[23]))
tQ=int32(base.Ui32(int32(0))>>(uint(16-tP)%32))
*_u16(a,uint32(c)+uint32(_consts[24]))=uint16(tQ)
hv=tQ
eZ=tP-13
goto bp
bq:tS= *_i32(a,uint32(c)+20)
tT=1
*_i32(a,uint32(c)+20)=tS+tT
Na= *_i32(a,uint32(c)+8)
*_u8(a,uint32(tS+Na))=uint8(hv)
tU= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=tU+tT
Nb= *_i32(a,uint32(c)+8)
Nc=int32(*_u8(a,uint32(c)+uint32(_consts[28])))
*_u8(a,uint32(tU+Nb))=uint8(Nc)
goto O
br:base.MemoryFill(m,t0,int32(0),hx)
goto bs
bt:aQ=t1
goto bu
bv:Np= *_i32(a,uint32(Y)+12)
Nq= *_i32(a,uint32(bj)+16)
base.MemoryCopy(m,Np,Nq,aQ)
goto bw
bF:P=0
goto a
bG:t5= *_i32(a,uint32(d)+20)
cr=1
*_i32(a,uint32(d)+20)=t5+cr
Nx= *_i32(a,uint32(d)+8)
*_u8(a,uint32(t5+Nx))=uint8(hA)
t6= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=t6+cr
Ny= *_i32(a,uint32(d)+8)
Nz= *_i32(a,uint32(O)+48)
t7=8
NA=int32(uint32(Nz)>>(uint(t7)%32))
*_u8(a,uint32(t6+Ny))=uint8(NA)
t8= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=t8+cr
NB= *_i32(a,uint32(d)+8)
NC=int32(*_u16(a,uint32(O)+50))
*_u8(a,uint32(t8+NB))=uint8(NC)
t9= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=t9+cr
ND= *_i32(a,uint32(d)+8)
NE=int32(*_u8(a,uint32(O)+51))
*_u8(a,uint32(t9+ND))=uint8(NE)
ua= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=ua+cr
NF= *_i32(a,uint32(d)+8)
NG= *_i32(a,uint32(O)+8)
*_u8(a,uint32(ua+NF))=uint8(NG)
ub= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=ub+cr
NH= *_i32(a,uint32(d)+8)
NI= *_i32(a,uint32(O)+8)
NJ=int32(uint32(NI)>>(uint(t7)%32))
*_u8(a,uint32(ub+NH))=uint8(NJ)
uc= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=uc+cr
NK= *_i32(a,uint32(d)+8)
NL=int32(*_u16(a,uint32(O)+10))
*_u8(a,uint32(uc+NK))=uint8(NL)
NM=int32(*_u8(a,uint32(O)+11))
uh=NM
goto bH
bI:aR=uj
goto bJ
bK:NU= *_i32(a,uint32(O)+12)
NV= *_i32(a,uint32(bk)+16)
base.MemoryCopy(m,NU,NV,aR)
goto bL
bM: *_i32(a,uint32(d)+24)=0-um
goto bN
}
func Fn15908(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b3,kk,c,d,ez,kl,e,eA,o,ae,aC,b4,aP,bk,km,kn int32
var ko,b5,eB,kp,b6,eC,A,kq,kr,ks,kt,ku,kv,kw,eD,eE int32
var kx,b7,b8,ky,eF,eG,kz,l,kA,eH,b9,eI,eJ,af,kB,bl int32
var ca,kC,eK,eL,n,eM,bm,eN,eO,kD,kE,kF,kG,eP,kH,kI int32
var kJ,kK,eQ,eR,eS,eT,eU,kL,kM,kN,kO,cb,kP,kQ,eV,aQ int32
var kR,kS,kT,eW,kU,cc,eX,eY,ag,kV,bn,kW,kX,kY,kZ,eZ int32
var k0,e0,k1,bo,k2,e1,k3,k4,e2,k5,k6,e3,k7,k8,cd,ce int32
var e4,k9,la,e5,lb,e6,lc,cf,ld,e7,le,lf,lg,lh,e8,li int32
var lj,e9,fa,v,B,cg,b,ch,lk,ll,lm,ln,lo,lp,fb,lq int32
var lr,fc,ls,fd,fe,ah,bp,lt,ff,fg,fh,bq,lu,lv,lw,lx int32
var ly,ci,lz,lA,lB,cj,ck,fi,fj,cl,cm,lC,aD,lD,lE,lF int32
var lG,lH,lI,fk,fl,lJ,fm,lK,lL,br,lM,lN,lO,fn,lP,lQ int32
var lR,lS,bs,lT,J,lU,fo,aE,lV,bt,bu,lW,lX,lY,fp,lZ int32
var l2,l3,fq,fr,l4,l5,l6,l7,bv,aF,cn,fs,ft,ai,l8,co int32
var l9,ma,mb,mc,cp,bw,md,me,fu,fv,aj,mf,cq,aR,mg,fw int32
var mh,fx,mi,mj,bx,mk,ml,mm,mn,mo,mp,mq,mr,ms,mt,aG int32
var mu,aS,cr,cs,mv,mw,mx,fy,my,mz,mA,fz,fA,mB,mC,mD int32
var ct,aT,mE,mF,mG,mH,mI,mJ,mK,aU,w,aV,cu,cv,cw,fB int32
var mL,fC,aW,aX,ak,fD,fE,fF,fG,fH,fI,cx,fJ,fK,cy,fL int32
var fM,cz,fN,fO,fP,fQ,cA,cB,cC,cD,fR,fS,cE,fT,fU,fV int32
var K,fW,cF,fX,mM,mN,mO,mP,mQ,mR,fY,cG,cH,fZ,mS,L int32
var f0,mT,f1,aY,aH,al,f2,f3,f4,f5,f6,f7,cI,f8,f9,cJ int32
var ga,gb,cK,gc,gd,ge,gf,cL,cM,cN,cO,gg,gh,cP,gi,gj int32
var gk,N,gl,cQ,gm,mU,mV,mW,mX,mY,mZ,gn,cR,cS,gp,m0 int32
var O,m1,aZ,am,gq,gr,gs,gt,gu,gv,cT,gw,gx,cU,gy,gz int32
var cV,gA,gB,gC,gD,cW,cX,cY,cZ,gE,gF,c0,gG,gH,gI,P int32
var gJ,c1,gK,m2,m3,m4,m5,m6,m7,gL,c2,c3,gM,m8,Q,gN int32
var m9,na,nb,nc,nd,gO,ne,gP,D,R,nf,gQ,aI,ng,by,bz int32
var nh,ni,nj,gR,nk,nl,nm,gS,gT,nn,no,np,nq,bA,S,c4 int32
var gU,an,nr,c5,ns,nt,nu,nv,nw,gV,nx,gW,gX,ao,ny,bB int32
var nz,nA,gY,nB,gZ,nC,a0,nD,g0,nE,nF,g1,nG,g2,x,a1 int32
var a2,c6,c7,c8,g3,nH,g4,a3,a4,ap,g5,g6,g7,g8,g9,ha int32
var c9,hb,hc,da,hd,he,db,hf,hg,hh,hi,dc,dd,de,df,hj int32
var hk,dg,hl,hm,hn,T,ho,dh,hp,nI,nJ,nK,nL,nM,nN,hq int32
var di,dj,hr,nO,E,nP,hs,nQ,ht,a5,aJ,aq,hu,hv,hw,hx int32
var hy,hz,dk,hA,hB,dl,hC,hD,dm,hE,hF,hG,hH,dn,do,dp int32
var dq,hI,hJ,dr,hK,hL,hM,U,hN,ds,hO,nR,nS,nT,nU,nV int32
var nW,hP,dt,du,hQ,nX,V,hR,nY,a6,ar,hS,hT,hU,hV,hW int32
var hX,dv,hY,hZ,dw,h0,h1,dx,h2,h3,h4,h5,dy,dz,dA,dB int32
var h6,h7,dC,h8,h9,ia,W,ib,dD,ic,nZ,n0,n1,n2,n3,n4 int32
var id,dE,dF,ie,n5,F,ig,dG,n6,n7,n8,n9,a7,dH,dI,oa int32
var ob,oc,ih,od,oe,of,ii,ij,og,oh,oi,dJ,bC,ik,oj,ok int32
var ol,om,on,oo,op,oq,or,a8,os,a9,ot,ou,ov,ow,bD,il int32
var im,bE,ox,oy,oz,oA,oB,in,oC,oD,oE,io,oF,oG,bF,dK int32
var oH,oI,oJ,oK,oL,ip,oM,y,dL,iq,u,oN,ir,oO,oP,oQ int32
var oR,is,it,oS,oT,oU,bG,G,oV,iu,iv,iw,oW,ix,oX,oY int32
var iy,iz,dM,ba,oZ,iA,iB,as,o0,bH,bI,iC,dN,o1,o2,o3 int32
var o4,o5,iD,o6,o7,o8,bb,o9,iE,pa,pb,pc,iF,pd,dO,at int32
var X,iG,bJ,pe,pf,au,dP,iH,iI,iJ,pg,ph,pi,Y,av,iK int32
var aK,pj,bK,iL,aw,pk,dQ,pl,pm,iM,pn,iN,po,pp,pq,pr int32
var iO,ps,pt,bL,dR,pu,pv,pw,px,py,iP,dS,iQ,pz,iR,bM int32
var dT,pA,pB,iS,iT,dU,iU,aL,pC,iV,iW,pD,pE,pF,iX,pG int32
var iY,dV,dW,pH,pI,pJ,pK,pL,iZ,pM,i0,dX,bN,pN,i1,pO int32
var pP,pQ,pR,i2,pS,i3,dY,dZ,pT,pU,pV,pW,pX,i4,pY,i5 int32
var d0,ax,pZ,d1,i6,bO,i7,d2,i8,p0,i9,ja,p1,p2,p3,p4 int32
var p5,d3,p6,p7,jb,bc,p8,p9,qa,bd,qb,be,qc,qd,jc,qe int32
var jd,d4,t,qf,qg,je,ay,qh,qi,qj,qk,bP,ql,jf,qm,d5 int32
var bQ,jg,d6,jh,qn,ji,jj,qo,qp,bR,jk,qq,qr,qs,qt,d7 int32
var qu,qv,qw,qx,bf,qy,bg,qz,qA,jl,qB,jm,d8,az,qC,jn int32
var qD,d9,qE,Z,k,aa,jo,ab,bS,bh,bi,bT,ea,ac,jp,jq int32
var jr,aM,bU,js,qF,jt,eb,qG,ju,qH,qI,qJ,qK,qL,qM,ec int32
var qN,jv,qO,qP,qQ,aA,jw,jx,ed,qR,jy,jz,qS,ee,ef,jA int32
var jB,aN,qT,jC,eg,qU,qV,jD,jE,qW,qX,jF,jG,qY,qZ,jH int32
var jI,q0,jJ,eh,jK,q1,jL,bV,jM,ei,jN,q2,q3,q4,ej,q5 int32
var jO,q6,q7,jP,ad,q8,q9,jQ,jR,ek,ra,jS,jT,rb,el,em int32
var jU,aO,rc,jV,en,rd,re,jW,jX,rf,rg,jY,jZ,rh,ri,j0 int32
var j1,rj,j2,aB,bW,j3,rk,j4,rl,rm,f,bX,H,z,I,rn int32
var ro,rp,j5,bY,bj,bZ,rq,rr,rs,rt,ru,rv,rw,j6,rx,eo int32
var j7,ry,rz,ep,rA,rB,rC,rD,rE,j8,rF,eq,j9,er,ka,kb int32
var es,et,rG,rH,rI,rJ,kc,rK,kd,eu,C,rL,rM,rN,rO,b0 int32
var rP,rQ,rR,rS,rT,rU,rV,ke,rW,rX,rY,rZ,kf,r0,ev,r1 int32
var r2,ew,r3,r4,r5,r6,ex,r7,r8,r9,kg,sa,p,q,r,s int32
var sb,h,i,g,j,sc,kh,sd,ki,ey,kj,se,sf,b1,b2 int32
_,_,_,_,_,_,_,_=li,oO,pD,pJ,pP,pV,rC,rX
b3=0
kk=m.G0
c=kk-16
m.G0=c
d= *_i32(a,uint32(l0)+28)
ez= *_i32(a,uint32(d)+20)
if ez==b3{b1=b3
b2=c
goto O
}
kl= *_i32(a,uint32(ez)+4)
if kl==0{b1=b3
b2=c
goto O
}
e= *_i32(a,uint32(d)+16)
if e==0{goto bm
}
bn:eA= *_i32(a,uint32(d)+28)
if eA==0{goto P
}
o=eA
bo:ae= *_i32(a,uint32(o)+24)
aC= *_i32(a,uint32(o)+4)
b4= *_i32(a,uint32(aC))
aP= *_i32(a,uint32(o)+16)
bk= *_i32(a,uint32(o)+20)
km=m.G0
kn=m.G4
if km-kn<65536{goto bp
}
ko=m.G0
m.G0=ko-32
if ae==0{goto F
}
if aP==0{goto F
}
b5= *_i32(a,uint32(ae)+44)
if b5==0{goto Q
}
eB= *_i32(a,uint32(b5)+4)
if eB<=0{goto Q
}
kp= *_i32(a,uint32(b5))
b6=kp
eC=eB
bq:A= *_i32(a,uint32(b6))
kq= *_i32(a,uint32(A))
if kq!=b4{goto j
}
switch b4-4{case 0,1:goto br
default:l=0
case 12:goto bs
case 13:goto bt
}
D:kA=m.G0
m.G0=kA+32
if l==0{goto bu
}
kK= *_i32(a,uint32(aC))
switch kK-4{case 0,1:goto bv
default:case 12:goto bw
case 13:goto bx
}
kL=Fn15578(m,9716496)
a=m.M
kM=m.ExcPending
if kM!=0{goto a
}
kN=Fn15592(m,kL,8918356)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
cb=Fn15592(m,kN,9822789)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
kQ= *_i32(a,uint32(l0))
switch kQ-1{case 0:goto by
case 1:eV=1818
goto aB
default:}
bz:if cb==0{goto P
}
kS= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[kS].(func(*base.Module,int32))(m,cb)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
P:li=Fn15936(m,l0,l1)
a=m.M
lj=m.ExcPending
if lj!=0{goto a
}
e9=0
*_i32(a,uint32(l0)+84)=e9
fa= *_i32(a,uint32(d)+20)
v= *_i32(a,uint32(fa)+4)
if e9<v{goto bA
}
rm= *_i32(a,uint32(l0)+20)
if rm!=0{p=l0
q=c
r=d
s=e
goto e
}
f=l0
bX=l0+20
H=c
z=d
I=e
bB:rn= *_i32(a,uint32(f)+28)
ro= *_i32(a,uint32(rn)+28)
if ro!=0{goto bC
}
bD:if 0<v{goto bE
}
bF:eq=0
j9= *_i32(a,uint32(z)+20)
er= *_i32(a,uint32(j9)+4)
if er<=eq{h=eq
i=H
g=z
j=I
goto b
}
ka= *_i32(a,uint32(j9))
kb=er
es=ka
bG:et= *_i32(a,uint32(es))
rG= *_i32(a,uint32(et))
if rG!=14{goto R
}
rH=int32(*_u8(a,uint32(et)+50))
if rH&4!=0{goto R
}
Fn15951(m,et,f)
a=m.M
rI=m.ExcPending
if rI!=0{goto a
}
rJ= *_i32(a,uint32(f)+16)
if rJ!=3069{goto R
}
h= -1
i=H
g=z
j=I
b: *_i32(a,uint32(g)+16)=j
sc= *_i32(a,uint32(g)+20)
*_i32(a,uint32(sc)+4)=0
kh= *_i32(a,uint32(g)+24)
if kh!=0{goto bH
}
bI:ki= *_i32(a,uint32(g)+28)
if ki==0{b1=h
b2=i
goto O
}
ey=ki
bJ:kj= *_i32(a,uint32(ey))
se= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[se].(func(*base.Module,int32))(m,ey)
a=m.M
sf=m.ExcPending
if sf!=0{goto a
}
if kj!=0{ey=kj
goto bJ
}
*_i32(a,uint32(g)+28)=0
b1=h
b2=i
O:m.G0=b2+16
return b1
bm: *_i32(a,uint32(d)+16)=l1
goto bn
h:e8= *_i32(a,uint32(o))
if e8!=0{o=e8
goto bo
}
goto P
aC: *_i32(a,uint32(c)+12)=0
Fn15903(m,c+12,l0,bl)
a=m.M
k9=m.ExcPending
if k9!=0{goto a
}
la= *_i32(a,uint32(c)+12)
e5=Fn15592(m,la,9151745)
a=m.M
lb=m.ExcPending
if lb!=0{goto a
}
*_i32(a,uint32(c)+12)=e5
e6=Fn15592(m,e5,9822789)
a=m.M
lc=m.ExcPending
if lc!=0{goto a
}
*_i32(a,uint32(c)+12)=e6
cf=0
Fn15894(m,l0,2,3081,bl,cf,e6,eM,e4,cf,cf)
a=m.M
ld=m.ExcPending
if ld!=0{goto a
}
e7= *_i32(a,uint32(c)+12)
if e7!=0{goto bK
}
bL:if ce==0{goto h
}
lg= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[lg].(func(*base.Module,int32))(m,ce)
a=m.M
lh=m.ExcPending
if lh!=0{goto a
}
goto h
aD:ce=cd
e4=cd
goto aC
aE:k7=Fn15592(m,e3,9542285)
a=m.M
k8=m.ExcPending
if k8!=0{goto a
}
cd=k7
goto aD
bp:base.Wasm_trap_unreachable()
for{}
F:l=0
goto D
Q:eE= *_i32(a,uint32(ae)+24)
if eE==0{goto F
}
kx= *_i32(a,uint32(ae)+4)
*_i32(a,uint32(ae)+4)=kx|1
b7=eE
bM:b8= *_i32(a,uint32(b7)+12)
if b8==0{goto aF
}
ky=int32(*_u8(a,uint32(b8)+4))
if ky&1!=0{goto aF
}
eF=Fn15933(m,b8,b4,aP,bk)
a=m.M
if eF!=0{l=eF
goto D
}
aF:eG= *_i32(a,uint32(b7))
if eG!=0{b7=eG
goto bM
}
kz= *_i32(a,uint32(ae)+4)
*_i32(a,uint32(ae)+4)=kz^1
goto F
j:eD=eC-1
if eD!=0{b6=b6+4
eC=eD
goto bq
}
goto Q
bs:kv= *_i32(a,uint32(A)+8)
if kv!=aP{goto j
}
kw= *_i32(a,uint32(A)+52)
if kw==bk{l=A
goto D
}
goto j
bt:kt= *_i32(a,uint32(A)+16)
if kt!=aP{goto j
}
ku= *_i32(a,uint32(A)+20)
if ku!=bk{goto j
}
l=A
goto D
br:kr= *_i32(a,uint32(A)+8)
if kr!=aP{goto j
}
ks= *_i32(a,uint32(A)+112)
if ks!=bk{goto j
}
l=A
goto D
bu:eH= *_i32(a,uint32(o)+8)
if eH!=0{goto bN
}
b9=aC
bO:eI=0
eJ= *_i32(a,uint32(b9))
switch eJ-2{case 0,19,20,21,22:goto bP
case 1,7,8,9,10,11,16,17,18:bl=eI
goto aG
case 2,3,12:af=36
goto k
case 4,5,6:goto bQ
case 13:goto bR
case 14:goto bS
case 15,23:goto bT
case 24:goto bU
default:}
if eJ!=2000{bl=eI
goto aG
}
bU:af=20
k:kB= *_i32(a,uint32(b9+af))
bl=kB
aG:ca= *_i32(a,uint32(aC))
if ca==1{goto bV
}
switch ca-1{case 0,3:eL=8718872
goto bW
case 1:goto bX
case 2,8,9,10,11,12,18,19,20:goto bY
case 4:goto bZ
case 5:goto b0
case 6:goto b1
case 7:goto b2
case 13:goto b3
case 14:goto b4
case 15:goto b5
case 16:goto b6
case 17:goto b7
case 21:goto b8
case 22:goto b9
case 23:goto ca
case 24:goto cb
case 25:goto cc
default:}
switch ca-2000{case 0:goto cd
case 1:goto ce
default:}
bY:eL=8486425
bW:n=eL
d:eM=n
cf:bm= *_i32(a,uint32(o)+16)
eN= *_i32(a,uint32(o)+20)
if eN==0{goto cg
}
kD=Fn15578(m,8391101)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
kF=Fn15592(m,kD,eN)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
eP=Fn15592(m,kF,8390771)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
if bm==0{e3=eP
goto aE
}
kI=Fn15592(m,eP,bm)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
cd=kI
goto aD
bN:b9=eH
goto bO
bS:af=32
goto k
bQ:af=16
goto k
bT:af=24
goto k
bP:af=12
goto k
bR:af=52
goto k
bV:kC= *_i32(a,uint32(aC)+88)
if kC==45{goto ch
}
eK=8718872
ci:eM=eK
goto cf
ch:eK=8718586
goto ci
ce:n=8719903
goto d
cd:n=8990488
goto d
bX:n=9512072
goto d
ca:n=8480609
goto d
b9:n=8480585
goto d
b8:n=8480636
goto d
cb:n=8949671
goto d
b2:n=9526375
goto d
b1:n=9530713
goto d
b0:n=9530657
goto d
b7:n=8731458
goto d
b5:n=8718477
goto d
b6:n=8718454
goto d
b4:n=8731494
goto d
cc:n=8901933
goto d
b3:n=8731438
goto d
bZ:n=8718586
goto d
cg:eO=0
if bm!=0{ce=eO
e4=bm
goto aC
}
e3=eO
goto aE
a:return 0
S: *_i32(a,uint32(c)+8)=0
eW= *_i32(a,uint32(o)+8)
if eW!=0{goto cj
}
kU= *_i32(a,uint32(o)+4)
cc=kU
ck:eX=0
eY= *_i32(a,uint32(cc))
switch eY-2{case 0,19,20,21,22:goto cl
case 1,7,8,9,10,11,16,17,18:bn=eX
goto aH
case 2,3,12:ag=36
goto l
case 4,5,6:goto cm
case 13:goto cn
case 14:goto co
case 15,23:goto cp
case 24:goto cq
default:}
if eY!=2000{bn=eX
goto aH
}
cq:ag=20
l:kV= *_i32(a,uint32(cc+ag))
bn=kV
aH:kW=Fn15935(m,c+8,l)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
*_i32(a,uint32(c)+12)=0
Fn15903(m,c+12,l0,bn)
a=m.M
kY=m.ExcPending
if kY!=0{goto a
}
kZ= *_i32(a,uint32(c)+12)
eZ=Fn15592(m,kZ,9029418)
a=m.M
k0=m.ExcPending
if k0!=0{goto a
}
*_i32(a,uint32(c)+12)=eZ
e0=Fn15592(m,eZ,9822789)
a=m.M
k1=m.ExcPending
if k1!=0{goto a
}
*_i32(a,uint32(c)+12)=e0
bo=0
Fn15894(m,l0,2,3081,bn,bo,e0,kW,bo,bo,bo)
a=m.M
k2=m.ExcPending
if k2!=0{goto a
}
e1= *_i32(a,uint32(c)+12)
if e1!=0{goto cr
}
cs:e2= *_i32(a,uint32(c)+8)
if e2==0{goto h
}
k5= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[k5].(func(*base.Module,int32))(m,e2)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
goto h
bw:eT= *_i32(a,uint32(l)+36)
if eT&8!=0{goto S
}
*_i32(a,uint32(l)+36)=eT|8
eU= *_i32(a,uint32(o)+8)
if eU!=0{goto ct
}
*_i32(a,uint32(o)+12)=l
goto h
bx:eR= *_i32(a,uint32(l)+28)
if eR&2!=0{goto S
}
*_i32(a,uint32(l)+28)=eR|2
eS= *_i32(a,uint32(o)+8)
if eS!=0{goto cu
}
cv: *_i32(a,uint32(o)+12)=l
goto h
bv:eQ= *_i32(a,uint32(l)+48)
if eQ&1073741824!=0{goto S
}
*_i32(a,uint32(aC)+64)=l
*_i32(a,uint32(l)+48)=eQ|1073741824
goto h
cu: *_i32(a,uint32(eS)+12)=l
goto cv
ct: *_i32(a,uint32(o)+12)=0
*_i32(a,uint32(eU)+4)=l
goto h
aB:aQ=0
Fn15894(m,l0,2,eV,aQ,aQ,cb,8598138,aQ,aQ,aQ)
a=m.M
kR=m.ExcPending
if kR!=0{goto a
}
goto bz
by:eV=3069
goto aB
cj:cc=eW
goto ck
co:ag=32
goto l
cm:ag=16
goto l
cp:ag=24
goto l
cl:ag=12
goto l
cn:ag=52
goto l
cr:k3= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[k3].(func(*base.Module,int32))(m,e1)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
goto cs
bK:le= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[le].(func(*base.Module,int32))(m,e7)
a=m.M
lf=m.ExcPending
if lf!=0{goto a
}
goto bL
e:sb= *_i32(a,uint32(p)+16)
h=sb
i=q
g=r
j=s
goto b
bA:B= *_i32(a,uint32(fa))
cg=0
cw:b= *_i32(a,uint32(B+cg<<2))
ch= *_i32(a,uint32(b))
switch ch-4{case 0,1:goto cx
case 2,3,4:goto cy
case 5,6,7,8,9,12,13,14,15,16,17,21:goto g
case 10:goto cz
case 11:goto cA
case 18,19:goto i
case 20:goto cB
case 22:goto cC
default:}
switch ch-2000{case 0:goto cD
case 1:goto cE
default:}
g:ip=cg+1
if ip!=v{cg=ip
goto cw
}
oM= *_i32(a,uint32(l0)+20)
if oM!=0{p=l0
q=c
r=d
s=e
goto e
}
y=l0+20
dL=B
iq=v
cF:u= *_i32(a,uint32(dL))
oN= *_i32(a,uint32(u))
switch oN-4{case 0,1:goto cG
default:case 12:goto cH
case 13:goto cI
}
T:iP=iq-1
if iP!=0{dL=dL+4
iq=iP
goto cF
}
dS=0
cJ:iQ= *_i32(a,uint32(B+dS<<2))
pz= *_i32(a,uint32(iQ))
if pz&-2!=6{goto aI
}
iR= *_i32(a,uint32(iQ)+12)
if iR==0{goto aI
}
bM=iR
cK:dT= *_i32(a,uint32(bM)+12)
if dT==0{goto aJ
}
pA= *_i32(a,uint32(dT))
if pA!=17{goto aJ
}
pB= *_i32(a,uint32(dT)+12)
*_i32(a,uint32(bM)+12)=pB
aJ:iS= *_i32(a,uint32(bM)+8)
if iS!=0{bM=iS
goto cK
}
aI:iT=dS+1
if iT!=v{dS=iT
goto cJ
}
dU=B
iU=v
cL:aL= *_i32(a,uint32(dU))
pC= *_i32(a,uint32(aL))
if pC!=16{goto U
}
iV= *_i32(a,uint32(aL)+36)
if iV&17!=16{goto U
}
iW= *_i32(a,uint32(aL)+56)
if iW!=0{goto cM
}
cN:pF= *_i32(a,uint32(l0)+16)
if pF!=3069{goto U
}
h= -1
i=c
g=d
j=e
goto b
c:oL= *_i32(a,uint32(l0)+16)
if oL!=3069{goto g
}
h= -1
i=c
g=d
j=e
goto b
i:oK= *_i32(a,uint32(l0)+16)
if oK!=3069{goto g
}
h= -1
i=c
g=d
j=e
goto b
aK:os= *_i32(a,uint32(a8))
if os==24{goto cO
}
ov= *_i32(a,uint32(b)+32)
ow= *_i32(a,uint32(a8)+32)
if ov==ow{goto i
}
bD= *_i32(a,uint32(a8)+16)
il=0
im= *_i32(a,uint32(a8)+20)
if im==il{goto cP
}
oy=Fn15578(m,8391101)
a=m.M
oz=m.ExcPending
if oz!=0{goto a
}
oA=Fn15592(m,oy,im)
a=m.M
oB=m.ExcPending
if oB!=0{goto a
}
in=Fn15592(m,oA,8390771)
a=m.M
oC=m.ExcPending
if oC!=0{goto a
}
if bD==0{io=in
goto aL
}
oD=Fn15592(m,in,bD)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
bF=oD
cQ:dK=0
Fn15893(m,l0,3080,il,b,9567650,bF,dK,dK,dK)
a=m.M
oH=m.ExcPending
if oH!=0{goto a
}
if bF==0{goto i
}
oI= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[oI].(func(*base.Module,int32))(m,bF)
a=m.M
oJ=m.ExcPending
if oJ!=0{goto a
}
goto i
cR:oo= *_i32(a,uint32(b)+36)
op= *_i32(a,uint32(b)+56)
oq= *_i32(a,uint32(b)+60)
Fn15939(m,l0,b,oo,8908005,op,oq,4,0)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
goto c
cE:a7= *_i32(a,uint32(l0)+36)
dH= *_i32(a,uint32(b)+8)
dI= *_i32(a,uint32(b)+12)
if a7==0{goto cS
}
if dH==0{goto cT
}
oa= *_i32(a,uint32(a7)+4)
ob=Fn15581(m,dI,oa)
a=m.M
if ob!=0{goto cU
}
cV:od= *_i32(a,uint32(a7)+48)
oe=Fn15184(m,od)
a=m.M
if oe<2{goto cW
}
of= *_i32(a,uint32(a7)+48)
if dI!=0{goto cX
}
ii=9582942
cY:ij=Fn15177(m,of,ii)
a=m.M
if ij==0{dJ=0
goto aM
}
og= *_i32(a,uint32(ij)+52)
oh= *_i32(a,uint32(og)+32)
oi=Fn15177(m,oh,dH)
a=m.M
dJ=oi
aM:bC=dJ
V:if bC==0{goto cZ
}
c0:on= *_i32(a,uint32(l0)+16)
if on!=3069{goto g
}
h= -1
i=c
g=d
j=e
goto b
cB:g2= *_i32(a,uint32(b)+36)
x= *_i32(a,uint32(g2)+12)
if x==0{goto i
}
a1= *_i32(a,uint32(l0)+36)
if a1==0{goto W
}
a2= *_i32(a,uint32(g2)+16)
c6= *_i32(a,uint32(a1)+4)
if a2==c6{goto c1
}
if a2==0{goto c2
}
if c6==0{goto c3
}
c7=a2
c8=c6
c4:g3=int32(*_u8(a,uint32(c7)))
nH=int32(*_u8(a,uint32(c8)))
if g3!=nH{goto c5
}
g4=1
if g3!=0{c7=c7+g4
c8=c8+g4
goto c4
}
a3=1
G:if a3==0{goto aN
}
a4= *_i32(a,uint32(a1)+76)
ap=0
if a4==ap{E=ap
goto m
}
if x==0{E=ap
goto m
}
g5= *_i32(a,uint32(a4)+4)
if g5==0{E=ap
goto m
}
g6= *_i32(a,uint32(a4)+16)
g7=base.I32_rotl(g6,int32(15))
g8=g6^15104
g9=int32(*_u8(a,uint32(x)))
if g9!=0{goto c6
}
db=g8
hf=g7
c7:hg= *_i32(a,uint32(a4))
hh=db*81
hi=7
dc=5
dd=base.I32_rotl(hh+base.I32_rotl(hf+db*9,hi)*dc,hi)*dc
de=dd^hh+base.I32_rotl(dd,int32(14))
df=de^dd+base.I32_rotl(de,int32(26))
hj=df^de+base.I32_rotl(df,dc)
hk=hj^df+base.I32_rotl(hj,int32(24))
dg=g5-1
hl=hk&dg
hm=hg+hl*20
hn= *_i32(a,uint32(hm))
if hn==0{E=ap
goto m
}
T=hm
ho=hn
dh=0
c8:if ho!=hk|-2147483648{goto X
}
hp= *_i32(a,uint32(T)+4)
nI= *_i32(a,uint32(a4)+12)
if nI==0{goto Y
}
if x!=hp{goto Y
}
nJ= *_i32(a,uint32(T)+8)
if nJ!=0{goto Y
}
nK= *_i32(a,uint32(T)+12)
if nK==0{goto aO
}
Y:nL=Fn37990(m,hp,x)
a=m.M
if nL!=0{goto X
}
nM= *_i32(a,uint32(T)+8)
if nM!=0{goto X
}
nN= *_i32(a,uint32(T)+12)
if nN==0{goto aO
}
X:hq=dh+(hl+1)
if hq&dg!=0{goto c9
}
di=hg
da:dj= *_i32(a,uint32(di))
if dj==0{E=ap
goto m
}
hr=dh+1
if uint32(hr)<=uint32((hq-dj)&dg){T=di
ho=dj
dh=hr
goto c8
}
E=ap
m:if E==0{goto aN
}
nP= *_i32(a,uint32(b)+36)
*_i32(a,uint32(nP)+4)=E
a8=E
goto aK
cy:gP= *_i32(a,uint32(b)+12)
if gP!=0{goto db
}
dc:nG= *_i32(a,uint32(l0)+16)
if nG!=3069{goto g
}
h= -1
i=c
g=d
j=e
goto b
cD:mJ= *_i32(a,uint32(b)+8)
if mJ!=16{goto Z
}
mK= *_i32(a,uint32(b)+4)
if mK!=0{goto Z
}
aU= *_i32(a,uint32(l0)+36)
if aU==0{goto H
}
w= *_i32(a,uint32(b)+12)
if w==0{goto H
}
aV= *_i32(a,uint32(b)+16)
cu= *_i32(a,uint32(aU)+4)
if aV==cu{goto dd
}
if aV==0{goto de
}
if cu==0{goto df
}
cv=aV
cw=cu
dg:fB=int32(*_u8(a,uint32(cv)))
mL=int32(*_u8(a,uint32(cw)))
if fB!=mL{goto dh
}
fC=1
if fB!=0{cv=cv+fC
cw=cw+fC
goto dg
}
aW=1
I:if aW!=0{goto di
}
dj:f0= *_i32(a,uint32(aU)+48)
if f0==0{goto dk
}
mT= *_i32(a,uint32(f0)+8)
f1=mT
dl:if f1<2{goto H
}
aY= *_i32(a,uint32(aU)+48)
if aV!=0{goto dm
}
aH=9582942
dn:al=0
if aY==al{O=al
goto n
}
if aH==0{O=al
goto n
}
f2= *_i32(a,uint32(aY)+4)
if f2==0{O=al
goto n
}
f3= *_i32(a,uint32(aY)+16)
f4=base.I32_rotl(f3,int32(15))
f5=f3^15104
f6=int32(*_u8(a,uint32(aH)))
if f6!=0{goto do
}
cK=f5
gc=f4
dp:gd= *_i32(a,uint32(aY))
ge=cK*81
gf=7
cL=5
cM=base.I32_rotl(ge+base.I32_rotl(gc+cK*9,gf)*cL,gf)*cL
cN=cM^ge+base.I32_rotl(cM,int32(14))
cO=cN^cM+base.I32_rotl(cN,int32(26))
gg=cO^cN+base.I32_rotl(cO,cL)
gh=gg^cO+base.I32_rotl(gg,int32(24))
cP=f2-1
gi=gh&cP
gj=gd+gi*20
gk= *_i32(a,uint32(gj))
if gk==0{O=al
goto n
}
N=gj
gl=gk
cQ=0
dq:if gl!=gh|-2147483648{goto aa
}
gm= *_i32(a,uint32(N)+4)
mU= *_i32(a,uint32(aY)+12)
if mU==0{goto ab
}
if aH!=gm{goto ab
}
mV= *_i32(a,uint32(N)+8)
if mV!=0{goto ab
}
mW= *_i32(a,uint32(N)+12)
if mW==0{goto aP
}
ab:mX=Fn37990(m,gm,aH)
a=m.M
if mX!=0{goto aa
}
mY= *_i32(a,uint32(N)+8)
if mY!=0{goto aa
}
mZ= *_i32(a,uint32(N)+12)
if mZ==0{goto aP
}
aa:gn=cQ+(gi+1)
if gn&cP!=0{goto dr
}
cR=gd
ds:cS= *_i32(a,uint32(cR))
if cS==0{O=al
goto n
}
gp=cQ+1
if uint32(gp)<=uint32((gn-cS)&cP){N=cR
gl=cS
cQ=gp
goto dq
}
O=al
n:if O==0{goto H
}
m1= *_i32(a,uint32(O)+52)
aZ= *_i32(a,uint32(m1)+36)
am=0
if aZ==am{Q=am
goto o
}
if w==0{Q=am
goto o
}
gq= *_i32(a,uint32(aZ)+4)
if gq==0{Q=am
goto o
}
gr= *_i32(a,uint32(aZ)+16)
gs=base.I32_rotl(gr,int32(15))
gt=gr^15104
gu=int32(*_u8(a,uint32(w)))
if gu!=0{goto dt
}
cV=gt
gA=gs
du:gB= *_i32(a,uint32(aZ))
gC=cV*81
gD=7
cW=5
cX=base.I32_rotl(gC+base.I32_rotl(gA+cV*9,gD)*cW,gD)*cW
cY=cX^gC+base.I32_rotl(cX,int32(14))
cZ=cY^cX+base.I32_rotl(cY,int32(26))
gE=cZ^cY+base.I32_rotl(cZ,cW)
gF=gE^cZ+base.I32_rotl(gE,int32(24))
c0=gq-1
gG=gF&c0
gH=gB+gG*20
gI= *_i32(a,uint32(gH))
if gI==0{Q=am
goto o
}
P=gH
gJ=gI
c1=0
dv:if gJ!=gF|-2147483648{goto ac
}
gK= *_i32(a,uint32(P)+4)
m2= *_i32(a,uint32(aZ)+12)
if m2==0{goto ad
}
if w!=gK{goto ad
}
m3= *_i32(a,uint32(P)+8)
if m3!=0{goto ad
}
m4= *_i32(a,uint32(P)+12)
if m4==0{goto aQ
}
ad:m5=Fn37990(m,gK,w)
a=m.M
if m5!=0{goto ac
}
m6= *_i32(a,uint32(P)+8)
if m6!=0{goto ac
}
m7= *_i32(a,uint32(P)+12)
if m7==0{goto aQ
}
ac:gL=c1+(gG+1)
if gL&c0!=0{goto dw
}
c2=gB
dx:c3= *_i32(a,uint32(c2))
if c3==0{Q=am
goto o
}
gM=c1+1
if uint32(gM)<=uint32((gL-c3)&c0){P=c2
gJ=c3
c1=gM
goto dv
}
Q=am
o:if Q!=0{gO=Q
goto aR
}
H:gN=0
m9= *_i32(a,uint32(b)+20)
na= *_i32(a,uint32(b)+12)
nb= *_i32(a,uint32(b)+16)
nc= *_i32(a,uint32(b)+8)
Fn15939(m,l0,gN,m9,8867817,na,nb,nc,gN)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
Z:ne= *_i32(a,uint32(l0)+16)
if ne!=3069{goto g
}
h= -1
i=c
g=d
j=e
goto b
cC:aG= *_i32(a,uint32(b)+12)
if aG==0{goto ae
}
mu= *_i32(a,uint32(aG))
if mu!=2000{goto ae
}
aS= *_i32(a,uint32(l0)+36)
cr= *_i32(a,uint32(aG)+12)
cs= *_i32(a,uint32(aG)+16)
if aS==0{goto dy
}
if cr==0{goto dz
}
mv= *_i32(a,uint32(aS)+4)
mw=Fn15581(m,cs,mv)
a=m.M
if mw!=0{goto dA
}
dB:my= *_i32(a,uint32(aS)+48)
mz=Fn15184(m,my)
a=m.M
if mz<2{goto dC
}
mA= *_i32(a,uint32(aS)+48)
if cs!=0{goto dD
}
fz=9582942
dE:fA=Fn15177(m,mA,fz)
a=m.M
if fA==0{ct=0
goto aS
}
mB= *_i32(a,uint32(fA)+52)
mC= *_i32(a,uint32(mB)+32)
mD=Fn15177(m,mC,cr)
a=m.M
ct=mD
aS:aT=ct
af: *_i32(a,uint32(b)+12)=aT
if aT!=0{goto ae
}
mE= *_i32(a,uint32(b)+20)
mF= *_i32(a,uint32(aG)+12)
mG= *_i32(a,uint32(aG)+16)
Fn15939(m,l0,b,mE,8867817,mF,mG,15,0)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
ae:mI= *_i32(a,uint32(l0)+16)
if mI!=3069{goto g
}
h= -1
i=c
g=d
j=e
goto b
cA:fw= *_i32(a,uint32(b)+60)
if fw&256!=0{goto J
}
*_i32(a,uint32(b)+60)=fw|256
mh= *_i32(a,uint32(b)+48)
if mh!=0{goto J
}
fx= *_i32(a,uint32(b)+24)
if fx!=0{goto dF
}
mr=Fn16054(m,46)
a=m.M
ms=m.ExcPending
if ms!=0{goto a
}
*_i32(a,uint32(b)+48)=mr
J:mt= *_i32(a,uint32(l0)+16)
if mt!=3069{goto g
}
h= -1
i=c
g=d
j=e
goto b
cx:lm= *_i32(a,uint32(b)+64)
if lm!=0{goto dG
}
ln= *_i32(a,uint32(l0)+36)
lo= *_i32(a,uint32(b)+56)
lp= *_i32(a,uint32(b)+60)
fb=Fn15938(m,ln,lo,lp)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
*_i32(a,uint32(b)+64)=fb
if fb==0{goto cR
}
lr= *_i32(a,uint32(b))
fc=lr
dH:switch fc-1{case 0:goto dI
default:case 3:goto aT
}
dJ:bs= *_i32(a,uint32(b)+28)
if bs==0{goto c
}
lT= *_i32(a,uint32(bs))
if lT!=25{goto c
}
J= *_i32(a,uint32(bs)+12)
if J==0{goto c
}
lU= *_i32(a,uint32(J))
if lU!=2000{goto c
}
fo=0
*_i32(a,uint32(bs)+12)=fo
aE= *_i32(a,uint32(l0)+36)
lV= *_i32(a,uint32(J)+8)
bt= *_i32(a,uint32(J)+12)
bu= *_i32(a,uint32(J)+16)
switch lV-14{case 0:goto dK
default:bv=fo
case 3:goto dL
}
ag:aF=bv
K:if aF==0{goto dM
}
cp= *_i32(a,uint32(aF)+12)
if cp==0{goto dN
}
bw= *_i32(a,uint32(b)+28)
*_i32(a,uint32(bw)+12)=cp
md= *_i32(a,uint32(cp))
if md!=8{goto c
}
me= *_i32(a,uint32(bw)+20)
if me==1{goto c
}
fu=0
fv= *_i32(a,uint32(bw))
switch fv-2{case 0,19,20,21,22:goto dO
case 1,7,8,9,10,11,16,17,18:cq=fu
goto aU
case 2,3,12:aj=36
goto p
case 4,5,6:goto dP
case 13:goto dQ
case 14:goto dR
case 15,23:goto dS
case 24:goto dT
default:}
if fv!=2000{cq=fu
goto aU
}
dT:aj=20
p:mf= *_i32(a,uint32(bw+aj))
cq=mf
aU:aR=0
Fn15893(m,l0,3091,cq,aR,8687589,aR,aR,aR,aR)
a=m.M
mg=m.ExcPending
if mg!=0{goto a
}
goto c
cz:Fn15937(m,b,l0)
a=m.M
lk=m.ExcPending
if lk!=0{goto a
}
ll= *_i32(a,uint32(l0)+16)
if ll!=3069{goto g
}
h= -1
i=c
g=d
j=e
goto b
aT:fd= *_i32(a,uint32(b)+48)
if fd&128!=0{goto dU
}
if fd&64==0{goto c
}
lJ= *_i32(a,uint32(b)+28)
if lJ!=0{goto c
}
fm= *_i32(a,uint32(b)+56)
if fm==0{goto c
}
lK= *_i32(a,uint32(l0)+36)
lL= *_i32(a,uint32(b)+60)
br=Fn15938(m,lK,fm,lL)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
*_i32(a,uint32(b)+28)=br
if br==0{goto aV
}
lN= *_i32(a,uint32(br))
switch lN-1{case 0:goto dV
default:case 3:goto c
}
aV:fn=0
*_i32(a,uint32(b)+28)=fn
lP= *_i32(a,uint32(b)+36)
lQ= *_i32(a,uint32(b)+56)
lR= *_i32(a,uint32(b)+60)
Fn15939(m,l0,b,lP,8923672,lQ,lR,4,fn)
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
goto c
dI:ls= *_i32(a,uint32(b)+88)
if ls==45{goto dJ
}
goto aT
dG:fc=ch
goto dH
dU:fe= *_i32(a,uint32(b)+92)
if fe==0{goto dW
}
ah=fe
bp=0
dX:lt= *_i32(a,uint32(l0)+36)
ff= *_i32(a,uint32(ah)+4)
fg= *_i32(a,uint32(ff)+12)
fh= *_i32(a,uint32(ff)+16)
bq=Fn15938(m,lt,fg,fh)
a=m.M
lu=m.ExcPending
if lu!=0{goto a
}
if bq==0{goto aW
}
lv= *_i32(a,uint32(bq))
switch lv-1{case 0:goto dY
default:case 3:goto aX
}
aW:lx= *_i32(a,uint32(b)+36)
Fn15939(m,l0,b,lx,8588593,fg,fh,4,0)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
ci= *_i32(a,uint32(ah))
if bp==0{goto dZ
}
*_i32(a,uint32(bp))=ci
d0:lz= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[lz].(func(*base.Module,int32))(m,ah)
a=m.M
lA=m.ExcPending
if lA!=0{goto a
}
cj=bp
ck=ci
d1:if ck!=0{ah=ck
bp=cj
goto dX
}
fi=cj
d2:fj= *_i32(a,uint32(b)+28)
if fj==0{goto c
}
cl=fi
cm=fj
d3:lC= *(*int32)(unsafe.Add(a,_consts[40]))
aD=m.T0[lC].(func(*base.Module,int32)int32)(m,8)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
if aD==0{goto d4
}
fk=0
*_i32(a,uint32(aD))=fk
*_i32(a,uint32(aD)+4)=cm
if cl==fk{goto d5
}
*_i32(a,uint32(cl))=aD
d6:fl= *_i32(a,uint32(cm)+4)
if fl!=0{cl=aD
cm=fl
goto d3
}
goto c
dW:fi=0
goto d2
aX: *_i32(a,uint32(ah)+4)=bq
lB= *_i32(a,uint32(ah))
cj=ah
ck=lB
goto d1
dY:lw= *_i32(a,uint32(bq)+88)
if lw!=45{goto aX
}
goto aW
dZ: *_i32(a,uint32(b)+92)=ci
goto d0
d4: *_i32(a,uint32(l0)+16)=2
lE= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=lE+1
lF= *_i32(a,uint32(l0)+24)
lG= *_i32(a,uint32(l0)+8)
lH= *_i32(a,uint32(l0)+4)
Fn15147(m,lF,lG,lH,16,0)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
goto c
d5: *_i32(a,uint32(b)+92)=aD
goto d6
dV:lO= *_i32(a,uint32(br)+88)
if lO!=45{goto c
}
goto aV
dK:l7=Fn16019(m,aE,bt,bu)
a=m.M
bv=l7
goto ag
dL:if aE==0{goto d7
}
if bt==0{goto d8
}
lW= *_i32(a,uint32(aE)+4)
lX=Fn15581(m,bu,lW)
a=m.M
if lX!=0{goto d9
}
ea:lZ= *_i32(a,uint32(aE)+48)
l2=Fn15184(m,lZ)
a=m.M
if l2<2{goto eb
}
l3= *_i32(a,uint32(aE)+48)
if bu!=0{goto ec
}
fq=9582942
ed:fr=Fn15177(m,l3,fq)
a=m.M
if fr==0{bv=0
goto ag
}
l4= *_i32(a,uint32(fr)+52)
l5= *_i32(a,uint32(l4)+56)
l6=Fn15177(m,l5,bt)
a=m.M
aF=l6
goto K
d7:aF=0
goto K
d8:aF=0
goto K
d9:lY= *_i32(a,uint32(aE)+56)
fp=Fn15177(m,lY,bt)
a=m.M
if fp!=0{bv=fp
goto ag
}
goto ea
eb:aF=0
goto K
ec:fq=bu
goto ed
dM:cn=0
fs= *_i32(a,uint32(b)+28)
ft= *_i32(a,uint32(fs))
switch ft-2{case 0,19,20,21,22:goto ee
case 1,7,8,9,10,11,16,17,18:co=cn
goto aY
case 2,3,12:ai=36
goto q
case 4,5,6:goto ef
case 13:goto eg
case 14:goto eh
case 15,23:goto ei
case 24:goto ej
default:}
if ft!=2000{co=cn
goto aY
}
ej:ai=20
q:l8= *_i32(a,uint32(fs+ai))
co=l8
aY:l9= *_i32(a,uint32(J)+12)
ma= *_i32(a,uint32(J)+16)
mb= *_i32(a,uint32(J)+8)
Fn15939(m,l0,cn,co,8867817,l9,ma,mb,0)
a=m.M
mc=m.ExcPending
if mc!=0{goto a
}
*_i32(a,uint32(b)+28)=0
goto c
eh:ai=32
goto q
ef:ai=16
goto q
ei:ai=24
goto q
ee:ai=12
goto q
eg:ai=52
goto q
dN: *_i32(a,uint32(b)+28)=0
goto c
dR:aj=32
goto p
dP:aj=16
goto p
dS:aj=24
goto p
dO:aj=12
goto p
dQ:aj=52
goto p
dF:mi= *_i32(a,uint32(l0)+36)
mj= *_i32(a,uint32(b)+28)
bx=Fn15938(m,mi,fx,mj)
a=m.M
mk=m.ExcPending
if mk!=0{goto a
}
if bx==0{goto aZ
}
ml= *_i32(a,uint32(bx))
switch ml-1{case 0:goto ek
default:case 3:goto a0
}
aZ:mn= *_i32(a,uint32(b)+52)
mo= *_i32(a,uint32(b)+24)
mp= *_i32(a,uint32(b)+28)
Fn15939(m,l0,b,mn,8922776,mo,mp,4,0)
a=m.M
mq=m.ExcPending
if mq!=0{goto a
}
goto J
a0: *_i32(a,uint32(b)+48)=bx
goto J
ek:mm= *_i32(a,uint32(bx)+88)
if mm==45{goto aZ
}
goto a0
dy:aT=0
goto af
dz:aT=0
goto af
dA:mx= *_i32(a,uint32(aS)+32)
fy=Fn15177(m,mx,cr)
a=m.M
if fy!=0{ct=fy
goto aS
}
goto dB
dC:aT=0
goto af
dD:fz=cs
goto dE
aR: *_i32(a,uint32(b)+4)=gO
goto Z
dd:aW=1
goto I
de:aW=0
goto I
df:aW=0
goto I
dh:aW=0
goto I
di:aX= *_i32(a,uint32(aU)+36)
ak=0
if aX==ak{L=ak
goto r
}
if w==0{L=ak
goto r
}
fD= *_i32(a,uint32(aX)+4)
if fD==0{L=ak
goto r
}
fE= *_i32(a,uint32(aX)+16)
fF=base.I32_rotl(fE,int32(15))
fG=fE^15104
fH=int32(*_u8(a,uint32(w)))
if fH!=0{goto el
}
cz=fG
fN=fF
em:fO= *_i32(a,uint32(aX))
fP=cz*81
fQ=7
cA=5
cB=base.I32_rotl(fP+base.I32_rotl(fN+cz*9,fQ)*cA,fQ)*cA
cC=cB^fP+base.I32_rotl(cB,int32(14))
cD=cC^cB+base.I32_rotl(cC,int32(26))
fR=cD^cC+base.I32_rotl(cD,cA)
fS=fR^cD+base.I32_rotl(fR,int32(24))
cE=fD-1
fT=fS&cE
fU=fO+fT*20
fV= *_i32(a,uint32(fU))
if fV==0{L=ak
goto r
}
K=fU
fW=fV
cF=0
en:if fW!=fS|-2147483648{goto ah
}
fX= *_i32(a,uint32(K)+4)
mM= *_i32(a,uint32(aX)+12)
if mM==0{goto ai
}
if w!=fX{goto ai
}
mN= *_i32(a,uint32(K)+8)
if mN!=0{goto ai
}
mO= *_i32(a,uint32(K)+12)
if mO==0{goto a1
}
ai:mP=Fn37990(m,fX,w)
a=m.M
if mP!=0{goto ah
}
mQ= *_i32(a,uint32(K)+8)
if mQ!=0{goto ah
}
mR= *_i32(a,uint32(K)+12)
if mR==0{goto a1
}
ah:fY=cF+(fT+1)
if fY&cE!=0{goto eo
}
cG=fO
ep:cH= *_i32(a,uint32(cG))
if cH==0{L=ak
goto r
}
fZ=cF+1
if uint32(fZ)<=uint32((fY-cH)&cE){K=cG
fW=cH
cF=fZ
goto en
}
L=ak
r:if L!=0{gO=L
goto aR
}
goto dj
el:fI=fH
cx=w+1
fJ=fG
fK=fF
eq:cy=(fJ+fI&255)*9
fL=base.I32_rotl(cy+fK,int32(7))*5
fM=int32(*_u8(a,uint32(cx)))
if fM!=0{fI=fM
cx=cx+1
fJ=cy
fK=fL
goto eq
}
cz=cy
fN=fL
goto em
er:mS= *_i32(a,uint32(K)+16)
L=mS
goto r
a1:goto er
eo:cG=K+20
goto ep
dk:f1= -1
goto dl
dm:aH=aV
goto dn
do:f7=f6
cI=aH+1
f8=f5
f9=f4
es:cJ=(f8+f7&255)*9
ga=base.I32_rotl(cJ+f9,int32(7))*5
gb=int32(*_u8(a,uint32(cI)))
if gb!=0{f7=gb
cI=cI+1
f8=cJ
f9=ga
goto es
}
cK=cJ
gc=ga
goto dp
et:m0= *_i32(a,uint32(N)+16)
O=m0
goto n
aP:goto et
dr:cR=N+20
goto ds
dt:gv=gu
cT=w+1
gw=gt
gx=gs
eu:cU=(gw+gv&255)*9
gy=base.I32_rotl(cU+gx,int32(7))*5
gz=int32(*_u8(a,uint32(cT)))
if gz!=0{gv=gz
cT=cT+1
gw=cU
gx=gy
goto eu
}
cV=cU
gA=gy
goto du
ev:m8= *_i32(a,uint32(P)+16)
Q=m8
goto o
aQ:goto ev
dw:c2=P+20
goto dx
db:D=gP
ew:R= *_i32(a,uint32(D)+12)
if R==0{goto s
}
nf= *_i32(a,uint32(R))
if nf!=2000{goto s
}
gQ=0
*_i32(a,uint32(D)+12)=gQ
aI= *_i32(a,uint32(l0)+36)
ng= *_i32(a,uint32(R)+8)
by= *_i32(a,uint32(R)+12)
bz= *_i32(a,uint32(R)+16)
switch ng-14{case 0:goto ex
default:bA=gQ
case 3:goto ey
}
aj:S=bA
L:if S==0{goto ez
}
nw= *_i32(a,uint32(S))
if nw!=17{goto a2
}
gV= *_i32(a,uint32(S)+12)
if gV==0{goto s
}
nx= *_i32(a,uint32(gV))
if nx!=8{goto a2
}
gW=0
gX= *_i32(a,uint32(D))
switch gX-2{case 0,19,20,21,22:goto eA
case 1,7,8,9,10,11,16,17,18:bB=gW
goto a3
case 2,3,12:ao=36
goto t
case 4,5,6:goto eB
case 13:goto eC
case 14:goto eD
case 15,23:goto eE
case 24:goto eF
default:}
if gX!=2000{bB=gW
goto a3
}
eF:ao=20
t:ny= *_i32(a,uint32(D+ao))
bB=ny
a3: *_i32(a,uint32(c)+12)=0
Fn15903(m,c+12,l0,bB)
a=m.M
nz=m.ExcPending
if nz!=0{goto a
}
nA= *_i32(a,uint32(c)+12)
gY=Fn15592(m,nA,8558630)
a=m.M
nB=m.ExcPending
if nB!=0{goto a
}
*_i32(a,uint32(c)+12)=gY
gZ=Fn15592(m,gY,9822789)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
*_i32(a,uint32(c)+12)=gZ
a0=0
Fn15894(m,l0,2,3091,bB,a0,gZ,a0,a0,a0,a0)
a=m.M
nD=m.ExcPending
if nD!=0{goto a
}
g0= *_i32(a,uint32(c)+12)
if g0==0{goto s
}
nE= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[nE].(func(*base.Module,int32))(m,g0)
a=m.M
nF=m.ExcPending
if nF!=0{goto a
}
s:g1= *_i32(a,uint32(D)+8)
if g1!=0{D=g1
goto ew
}
goto dc
ex:nq=Fn16019(m,aI,by,bz)
a=m.M
bA=nq
goto aj
ey:if aI==0{goto eG
}
if by==0{goto eH
}
nh= *_i32(a,uint32(aI)+4)
ni=Fn15581(m,bz,nh)
a=m.M
if ni!=0{goto eI
}
eJ:nk= *_i32(a,uint32(aI)+48)
nl=Fn15184(m,nk)
a=m.M
if nl<2{goto eK
}
nm= *_i32(a,uint32(aI)+48)
if bz!=0{goto eL
}
gS=9582942
eM:gT=Fn15177(m,nm,gS)
a=m.M
if gT==0{bA=0
goto aj
}
nn= *_i32(a,uint32(gT)+52)
no= *_i32(a,uint32(nn)+56)
np=Fn15177(m,no,by)
a=m.M
S=np
goto L
eG:S=0
goto L
eH:S=0
goto L
eI:nj= *_i32(a,uint32(aI)+56)
gR=Fn15177(m,nj,by)
a=m.M
if gR!=0{bA=gR
goto aj
}
goto eJ
eK:S=0
goto L
eL:gS=bz
goto eM
ez:c4=0
gU= *_i32(a,uint32(D))
switch gU-2{case 0,19,20,21,22:goto eN
case 1,7,8,9,10,11,16,17,18:c5=c4
goto a4
case 2,3,12:an=36
goto u
case 4,5,6:goto eO
case 13:goto eP
case 14:goto eQ
case 15,23:goto eR
case 24:goto eS
default:}
if gU!=2000{c5=c4
goto a4
}
eS:an=20
u:nr= *_i32(a,uint32(D+an))
c5=nr
a4:ns= *_i32(a,uint32(R)+12)
nt= *_i32(a,uint32(R)+16)
nu= *_i32(a,uint32(R)+8)
Fn15939(m,l0,c4,c5,8867817,ns,nt,nu,0)
a=m.M
nv=m.ExcPending
if nv!=0{goto a
}
goto s
eQ:an=32
goto u
eO:an=16
goto u
eR:an=24
goto u
eN:an=12
goto u
eP:an=52
goto u
a2: *_i32(a,uint32(D)+12)=S
goto s
eD:ao=32
goto t
eB:ao=16
goto t
eE:ao=24
goto t
eA:ao=12
goto t
eC:ao=52
goto t
a5:n6= *_i32(a,uint32(b)+12)
n7= *_i32(a,uint32(dG)+12)
n8= *_i32(a,uint32(dG)+16)
Fn15939(m,l0,b,n6,8671198,n7,n8,23,0)
a=m.M
n9=m.ExcPending
if n9!=0{goto a
}
goto i
eT:nY= *_i32(a,uint32(V)+52)
a6= *_i32(a,uint32(nY)+76)
ar=0
if a6==ar{F=ar
goto v
}
if x==0{F=ar
goto v
}
hS= *_i32(a,uint32(a6)+4)
if hS==0{F=ar
goto v
}
hT= *_i32(a,uint32(a6)+16)
hU=base.I32_rotl(hT,int32(15))
hV=hT^15104
hW=int32(*_u8(a,uint32(x)))
if hW!=0{goto eU
}
dx=hV
h2=hU
eV:h3= *_i32(a,uint32(a6))
h4=dx*81
h5=7
dy=5
dz=base.I32_rotl(h4+base.I32_rotl(h2+dx*9,h5)*dy,h5)*dy
dA=dz^h4+base.I32_rotl(dz,int32(14))
dB=dA^dz+base.I32_rotl(dA,int32(26))
h6=dB^dA+base.I32_rotl(dB,dy)
h7=h6^dB+base.I32_rotl(h6,int32(24))
dC=hS-1
h8=h7&dC
h9=h3+h8*20
ia= *_i32(a,uint32(h9))
if ia==0{F=ar
goto v
}
W=h9
ib=ia
dD=0
eW:if ib!=h7|-2147483648{goto ak
}
ic= *_i32(a,uint32(W)+4)
nZ= *_i32(a,uint32(a6)+12)
if nZ==0{goto al
}
if x!=ic{goto al
}
n0= *_i32(a,uint32(W)+8)
if n0!=0{goto al
}
n1= *_i32(a,uint32(W)+12)
if n1==0{goto a6
}
al:n2=Fn37990(m,ic,x)
a=m.M
if n2!=0{goto ak
}
n3= *_i32(a,uint32(W)+8)
if n3!=0{goto ak
}
n4= *_i32(a,uint32(W)+12)
if n4==0{goto a6
}
ak:id=dD+(h8+1)
if id&dC!=0{goto eX
}
dE=h3
eY:dF= *_i32(a,uint32(dE))
if dF==0{F=ar
goto v
}
ie=dD+1
if uint32(ie)<=uint32((id-dF)&dC){W=dE
ib=dF
dD=ie
goto eW
}
F=ar
v:ig= *_i32(a,uint32(b)+36)
*_i32(a,uint32(ig)+4)=F
if F!=0{a8=F
goto aK
}
dG=ig
goto a5
W:hR= *_i32(a,uint32(b)+36)
*_i32(a,uint32(hR)+4)=0
dG=hR
goto a5
aN:hs= *_i32(a,uint32(a1)+48)
if hs==0{goto eZ
}
nQ= *_i32(a,uint32(hs)+8)
ht=nQ
e0:if ht<2{goto W
}
a5= *_i32(a,uint32(a1)+48)
if a2!=0{goto e1
}
aJ=9582942
e2:aq=0
if a5==aq{V=aq
goto w
}
if aJ==0{V=aq
goto w
}
hu= *_i32(a,uint32(a5)+4)
if hu==0{V=aq
goto w
}
hv= *_i32(a,uint32(a5)+16)
hw=base.I32_rotl(hv,int32(15))
hx=hv^15104
hy=int32(*_u8(a,uint32(aJ)))
if hy!=0{goto e3
}
dm=hx
hE=hw
e4:hF= *_i32(a,uint32(a5))
hG=dm*81
hH=7
dn=5
do=base.I32_rotl(hG+base.I32_rotl(hE+dm*9,hH)*dn,hH)*dn
dp=do^hG+base.I32_rotl(do,int32(14))
dq=dp^do+base.I32_rotl(dp,int32(26))
hI=dq^dp+base.I32_rotl(dq,dn)
hJ=hI^dq+base.I32_rotl(hI,int32(24))
dr=hu-1
hK=hJ&dr
hL=hF+hK*20
hM= *_i32(a,uint32(hL))
if hM==0{V=aq
goto w
}
U=hL
hN=hM
ds=0
e5:if hN!=hJ|-2147483648{goto am
}
hO= *_i32(a,uint32(U)+4)
nR= *_i32(a,uint32(a5)+12)
if nR==0{goto an
}
if aJ!=hO{goto an
}
nS= *_i32(a,uint32(U)+8)
if nS!=0{goto an
}
nT= *_i32(a,uint32(U)+12)
if nT==0{goto a7
}
an:nU=Fn37990(m,hO,aJ)
a=m.M
if nU!=0{goto am
}
nV= *_i32(a,uint32(U)+8)
if nV!=0{goto am
}
nW= *_i32(a,uint32(U)+12)
if nW==0{goto a7
}
am:hP=ds+(hK+1)
if hP&dr!=0{goto e6
}
dt=hF
e7:du= *_i32(a,uint32(dt))
if du==0{V=aq
goto w
}
hQ=ds+1
if uint32(hQ)<=uint32((hP-du)&dr){U=dt
hN=du
ds=hQ
goto e5
}
V=aq
w:if V!=0{goto eT
}
goto W
c1:a3=1
goto G
c2:a3=0
goto G
c3:a3=0
goto G
c5:a3=0
goto G
c6:ha=g9
c9=x+1
hb=g8
hc=g7
e8:da=(hb+ha&255)*9
hd=base.I32_rotl(da+hc,int32(7))*5
he=int32(*_u8(a,uint32(c9)))
if he!=0{ha=he
c9=c9+1
hb=da
hc=hd
goto e8
}
db=da
hf=hd
goto c7
e9:nO= *_i32(a,uint32(T)+16)
E=nO
goto m
aO:goto e9
c9:di=T+20
goto da
eZ:ht= -1
goto e0
e1:aJ=a2
goto e2
e3:hz=hy
dk=aJ+1
hA=hx
hB=hw
fa:dl=(hA+hz&255)*9
hC=base.I32_rotl(dl+hB,int32(7))*5
hD=int32(*_u8(a,uint32(dk)))
if hD!=0{hz=hD
dk=dk+1
hA=dl
hB=hC
goto fa
}
dm=dl
hE=hC
goto e4
fb:nX= *_i32(a,uint32(U)+16)
V=nX
goto w
a7:goto fb
e6:dt=U+20
goto e7
eU:hX=hW
dv=x+1
hY=hV
hZ=hU
fc:dw=(hY+hX&255)*9
h0=base.I32_rotl(dw+hZ,int32(7))*5
h1=int32(*_u8(a,uint32(dv)))
if h1!=0{hX=h1
dv=dv+1
hY=dw
hZ=h0
goto fc
}
dx=dw
h2=h0
goto eV
fd:n5= *_i32(a,uint32(W)+16)
F=n5
goto v
a6:goto fd
eX:dE=W+20
goto eY
cS:bC=0
goto V
cT:bC=0
goto V
cU:oc= *_i32(a,uint32(a7)+32)
ih=Fn15177(m,oc,dH)
a=m.M
if ih!=0{dJ=ih
goto aM
}
goto cV
cW:bC=0
goto V
cX:ii=dI
goto cY
cZ:ik=0
oj= *_i32(a,uint32(b)+4)
ok= *_i32(a,uint32(b)+8)
ol= *_i32(a,uint32(b)+12)
Fn15939(m,l0,ik,oj,8867817,ok,ol,15,ik)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
goto c0
cO:a9=0
Fn15893(m,l0,3080,a9,b,8867609,a9,a9,a9,a9)
a=m.M
ot=m.ExcPending
if ot!=0{goto a
}
ou= *_i32(a,uint32(b)+36)
*_i32(a,uint32(ou)+4)=0
goto i
aL:oF=Fn15592(m,io,9542285)
a=m.M
oG=m.ExcPending
if oG!=0{goto a
}
bF=oF
goto cQ
cP:if bD==0{goto fe
}
bE=0
Fn15893(m,l0,3080,bE,b,9567650,bD,bE,bE,bE)
a=m.M
ox=m.ExcPending
if ox!=0{goto a
}
goto i
fe:io=0
goto aL
ao:px= *_i32(a,uint32(l0)+16)
if px==3069{goto ff
}
py= *_i32(a,uint32(y))
if py!=0{p=l0
q=c
r=d
s=e
goto e
}
goto T
ap: *_i32(a,uint32(ba)+12)=0
goto ao
a8:dR=0
Fn15919(m,l0,3075,dR,bH,9056388,bL,dR,dR)
a=m.M
pu=m.ExcPending
if pu!=0{goto a
}
if bL==0{goto ap
}
pv= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[pv].(func(*base.Module,int32))(m,bL)
a=m.M
pw=m.ExcPending
if pw!=0{goto a
}
goto ap
a9:ps=Fn15592(m,iO,9542285)
a=m.M
pt=m.ExcPending
if pt!=0{goto a
}
bL=ps
goto a8
cH:bb= *_i32(a,uint32(u)+56)
if bb==0{goto aq
}
o9=int32(*_u8(a,uint32(u)+36))
if o9&16==0{goto aq
}
iE=0
pa=m.G0
pb=m.G4
if pa-pb<65536{goto fg
}
pc=m.G0
m.G0=pc-32
iF= *_i32(a,uint32(bb)+4)
if 0<iF{goto fh
}
fi:aK=0
ba:pj=m.G0
m.G0=pj+32
if aK==0{goto aq
}
bK=0
*_i32(a,uint32(c)+12)=bK
iL= *_i32(a,uint32(aK))
switch iL-2{case 0,19,20,21,22:goto fj
case 1,7,8,9,10,11,16,17,18:dQ=bK
goto bb
case 2,3,12:aw=36
goto x
case 4,5,6:goto fk
case 13:goto fl
case 14:goto fm
case 15,23:goto fn
case 24:goto fo
default:}
if iL!=2000{dQ=bK
goto bb
}
fo:aw=20
x:pk= *_i32(a,uint32(aK+aw))
dQ=pk
bb:pl=Fn15945(m,c+12,u)
a=m.M
pm=m.ExcPending
if pm!=0{goto a
}
iM=0
Fn15919(m,l0,3073,bK,dQ,9056333,pl,iM,iM)
a=m.M
pn=m.ExcPending
if pn!=0{goto a
}
iN= *_i32(a,uint32(c)+12)
if iN!=0{goto fp
}
fq: *_i32(a,uint32(aK)+4)=0
aq:pq= *_i32(a,uint32(l0)+16)
if pq==3069{goto fr
}
pr= *_i32(a,uint32(y))
if pr!=0{p=l0
q=c
r=d
s=e
goto e
}
goto T
cI:is= *_i32(a,uint32(u)+12)
if is==0{goto ao
}
it= *_i32(a,uint32(is)+12)
oS=m.G0
oT=m.G4
if oS-oT<65536{goto fs
}
oU=m.G0
m.G0=oU-32
if it!=0{goto ft
}
fu:dM=0
bc:ba=dM
fv:oZ=m.G0
m.G0=oZ+32
if ba==0{goto ao
}
iA=0
iB= *_i32(a,uint32(ba))
switch iB-2{case 0,19,20,21,22:goto fw
case 1,7,8,9,10,11,16,17,18:bH=iA
goto bd
case 2,3,12:as=36
goto y
case 4,5,6:goto fx
case 13:goto fy
case 14:goto fz
case 15,23:goto fA
case 24:goto fB
default:}
if iB!=2000{bH=iA
goto bd
}
fB:as=20
y:o0= *_i32(a,uint32(ba+as))
bH=o0
bd:bI= *_i32(a,uint32(u)+16)
iC= *_i32(a,uint32(u)+20)
if iC==0{goto fC
}
o2=Fn15578(m,8391101)
a=m.M
o3=m.ExcPending
if o3!=0{goto a
}
o4=Fn15592(m,o2,iC)
a=m.M
o5=m.ExcPending
if o5!=0{goto a
}
iD=Fn15592(m,o4,8390771)
a=m.M
o6=m.ExcPending
if o6!=0{goto a
}
if bI==0{iO=iD
goto a9
}
o7=Fn15592(m,iD,bI)
a=m.M
o8=m.ExcPending
if o8!=0{goto a
}
bL=o7
goto a8
cG:ir= *_i32(a,uint32(u)+64)
if ir!=0{goto fD
}
fE:oQ= *_i32(a,uint32(l0)+16)
if oQ==3069{goto fF
}
oR= *_i32(a,uint32(y))
if oR==0{goto T
}
p=l0
q=c
r=d
s=e
goto e
fD:oO=Fn15942(m,l0,u,ir)
a=m.M
oP=m.ExcPending
if oP!=0{goto a
}
goto fE
fF:h= -1
i=c
g=d
j=e
goto b
fs:base.Wasm_trap_unreachable()
for{}
ft:bG=it
fG:G= *_i32(a,uint32(bG)+12)
if G==0{goto E
}
oV= *_i32(a,uint32(G))
switch oV-6{case 0,1,2:goto fH
default:case 11:goto fI
}
E:iz= *_i32(a,uint32(bG)+8)
if iz!=0{bG=iz
goto fG
}
goto fu
fH:oY= *_i32(a,uint32(G)+12)
iy=Fn15943(m,u,oY)
a=m.M
if iy!=0{dM=iy
goto bc
}
goto E
fI:if u==G{goto fJ
}
iu= *_i32(a,uint32(G)+28)
if iu&1!=0{goto E
}
iv= *_i32(a,uint32(G)+12)
if iv==0{goto E
}
iw=1
*_i32(a,uint32(G)+28)=iu|iw
oW= *_i32(a,uint32(iv)+12)
ix=Fn15943(m,u,oW)
a=m.M
oX= *_i32(a,uint32(G)+28)
*_i32(a,uint32(G)+28)=oX^iw
if ix==0{goto E
}
dM=ix
goto bc
fJ:ba=bG
goto fv
fz:as=32
goto y
fx:as=16
goto y
fA:as=24
goto y
fw:as=12
goto y
fy:as=52
goto y
fC:if bI==0{goto fK
}
dN=0
Fn15919(m,l0,3075,dN,bH,9056388,bI,dN,dN)
a=m.M
o1=m.ExcPending
if o1!=0{goto a
}
goto ap
fK:iO=0
goto a9
fg:base.Wasm_trap_unreachable()
for{}
fh:pd= *_i32(a,uint32(bb))
dO=iE
at=iF
X=pd
iG=iE
fL:bJ= *_i32(a,uint32(dO+X))
pe= *_i32(a,uint32(bJ))
if pe!=2000{Y=at
av=X
goto z
}
pf= *_i32(a,uint32(bJ)+8)
if pf!=16{Y=at
av=X
goto z
}
au= *_i32(a,uint32(bJ)+4)
if au==0{Y=at
av=X
goto z
}
if u==au{aK=bJ
goto ba
}
dP= *_i32(a,uint32(au)+36)
if dP&4!=0{Y=at
av=X
goto z
}
if dP&16==0{Y=at
av=X
goto z
}
iH= *_i32(a,uint32(au)+56)
if iH==0{Y=at
av=X
goto z
}
iI=4
*_i32(a,uint32(au)+36)=dP|iI
iJ=Fn15944(m,u,iH)
a=m.M
pg= *_i32(a,uint32(au)+36)
*_i32(a,uint32(au)+36)=pg^iI
if iJ!=0{aK=iJ
goto ba
}
ph= *_i32(a,uint32(bb)+4)
pi= *_i32(a,uint32(bb))
Y=ph
av=pi
z:iK=iG+1
if iK<Y{dO=dO+4
at=Y
X=av
iG=iK
goto fL
}
goto fi
fm:aw=32
goto x
fk:aw=16
goto x
fn:aw=24
goto x
fj:aw=12
goto x
fl:aw=52
goto x
fp:po= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[po].(func(*base.Module,int32))(m,iN)
a=m.M
pp=m.ExcPending
if pp!=0{goto a
}
goto fq
fr:h= -1
i=c
g=d
j=e
goto b
ff:h= -1
i=c
g=d
j=e
goto b
fM:pG= *_i32(a,uint32(y))
if pG!=0{p=l0
q=c
r=d
s=e
goto e
}
iY=v
dV=B
fN:dW= *_i32(a,uint32(dV))
pH= *_i32(a,uint32(dW))
if pH!=4{goto ar
}
pI=int32(*_u8(a,uint32(dW)+51))
if pI&32!=0{goto ar
}
pJ=Fn15947(m,l0,dW)
a=m.M
pK=m.ExcPending
if pK!=0{goto a
}
pL= *_i32(a,uint32(l0)+16)
if pL!=3069{goto ar
}
h= -1
i=c
g=d
j=e
goto b
U:iX=iU-1
if iX!=0{dU=dU+4
iU=iX
goto cL
}
goto fM
cM: *_i32(a,uint32(aL)+36)=iV|1
pD=Fn15946(m,l0,aL,aL+40,iW,0)
a=m.M
pE=m.ExcPending
if pE!=0{goto a
}
goto cN
fO:pM= *_i32(a,uint32(y))
if pM!=0{p=l0
q=c
r=d
s=e
goto e
}
i0=v
dX=B
fP:bN= *_i32(a,uint32(dX))
pN= *_i32(a,uint32(bN))
if pN!=4{goto as
}
i1= *_i32(a,uint32(bN)+92)
if i1==0{goto as
}
pO=int32(*_u8(a,uint32(bN)+48))
if pO&128!=0{goto fQ
}
fR:pR= *_i32(a,uint32(l0)+16)
if pR!=3069{goto as
}
h= -1
i=c
g=d
j=e
goto b
ar:iZ=iY-1
if iZ!=0{iY=iZ
dV=dV+4
goto fN
}
goto fO
fS:pS= *_i32(a,uint32(y))
if pS!=0{p=l0
q=c
r=d
s=e
goto e
}
i3=v
dY=B
fT:dZ= *_i32(a,uint32(dY))
pT= *_i32(a,uint32(dZ))
if pT!=4{goto at
}
pU=int32(*_u8(a,uint32(dZ)+50))
if pU&64!=0{goto at
}
pV=Fn15949(m,l0,dZ)
a=m.M
pW=m.ExcPending
if pW!=0{goto a
}
pX= *_i32(a,uint32(l0)+16)
if pX!=3069{goto at
}
h= -1
i=c
g=d
j=e
goto b
as:i2=i0-1
if i2!=0{i0=i2
dX=dX+4
goto fP
}
goto fS
fQ:pP=Fn15948(m,l0,bN,i1)
a=m.M
pQ=m.ExcPending
if pQ!=0{goto a
}
goto fR
fU:pY= *_i32(a,uint32(y))
if pY!=0{p=l0
q=c
r=d
s=e
goto e
}
i5=v
d0=B
fV:ax= *_i32(a,uint32(d0))
pZ= *_i32(a,uint32(ax))
if pZ!=15{goto be
}
d1= *_i32(a,uint32(ax)+48)
if d1==0{goto A
}
i6= *_i32(a,uint32(ax)+44)
if i6==0{goto A
}
bO=d1
fW:i7= *_i32(a,uint32(bO))
if i7==5{goto au
}
d2= *_i32(a,uint32(bO)+88)
if d2==45{goto au
}
if i7==1{goto fX
}
fY:i8= *_i32(a,uint32(bO)+28)
if i8!=0{bO=i8
goto fW
}
au:p0= *_i32(a,uint32(ax)+52)
i9=1
ja=Fn15892(m,l0,p0,d1,i6,ax+68,i9,i9,0)
a=m.M
p1=m.ExcPending
if p1!=0{goto a
}
if ja==0{goto A
}
if ja<0{goto fZ
}
bd=0
Fn15893(m,l0,3079,bd,ax,9019002,bd,bd,bd,bd)
a=m.M
qb=m.ExcPending
if qb!=0{goto a
}
A:qd= *_i32(a,uint32(l0)+16)
if qd!=3069{goto be
}
h= -1
i=c
g=d
j=e
goto b
at:i4=i3-1
if i4!=0{i3=i4
dY=dY+4
goto fT
}
goto fU
f0:qe= *_i32(a,uint32(y))
if qe!=0{p=l0
q=c
r=d
s=e
goto e
}
jd=v
d4=B
f1:t= *_i32(a,uint32(d4))
qf= *_i32(a,uint32(t))
if qf!=26{goto av
}
qg= *_i32(a,uint32(t)+28)
if qg==0{goto av
}
if t==0{goto f
}
je= *_i32(a,uint32(t)+28)
if je==0{goto f
}
ay= *_i32(a,uint32(t)+12)
if ay==0{goto f
}
qh= *_i32(a,uint32(ay))
if qh!=15{goto f
}
qi= *_i32(a,uint32(ay)+44)
if qi==0{goto aw
}
qj=int32(*_u8(a,uint32(ay)+61))
if qj&2==0{goto aw
}
qk=int32(*_u8(a,uint32(t)+16))
if qk&1!=0{goto aw
}
bP=0
Fn15919(m,l0,3078,t,bP,8480894,bP,bP,bP)
a=m.M
ql=m.ExcPending
if ql!=0{goto a
}
f:qA= *_i32(a,uint32(l0)+16)
if qA!=3069{goto av
}
h= -1
i=c
g=d
j=e
goto b
be:jc=i5-1
if jc!=0{i5=jc
d0=d0+4
goto fV
}
goto f0
f2:be=0
Fn15893(m,l0,3090,be,ax,9313791,be,be,be,be)
a=m.M
qc=m.ExcPending
if qc!=0{goto a
}
goto A
fX:if d2==23{goto f2
}
if d2==46{goto au
}
goto fY
fZ:p2=Fn15578(m,9716496)
a=m.M
p3=m.ExcPending
if p3!=0{goto a
}
p4=Fn15592(m,p2,9556232)
a=m.M
p5=m.ExcPending
if p5!=0{goto a
}
d3=Fn15592(m,p4,9822789)
a=m.M
p6=m.ExcPending
if p6!=0{goto a
}
p7= *_i32(a,uint32(l0))
switch p7-1{case 0:goto f3
case 1:jb=1818
goto bf
default:}
f4:if d3==0{goto A
}
p9= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[p9].(func(*base.Module,int32))(m,d3)
a=m.M
qa=m.ExcPending
if qa!=0{goto a
}
goto A
bf:bc=0
Fn15894(m,l0,2,jb,bc,bc,d3,8518518,bc,bc,bc)
a=m.M
p8=m.ExcPending
if p8!=0{goto a
}
goto f4
f3:jb=3069
goto bf
f5:qB= *_i32(a,uint32(y))
if qB!=0{p=l0
q=c
r=d
s=e
goto e
}
jm=v
d8=B
f6:az= *_i32(a,uint32(d8))
qC= *_i32(a,uint32(az))
if qC!=16{goto M
}
jn= *_i32(a,uint32(az)+56)
if jn==0{goto M
}
qD= *_i32(a,uint32(jn)+4)
if qD<2{goto M
}
d9=0
qE=m.G0
Z=qE-16
m.G0=Z
k= *_i32(a,uint32(az)+56)
if k==d9{goto B
}
aa= *_i32(a,uint32(k)+4)
if aa<2{goto B
}
jo=aa<<2
ab=aa
bS=jo
bh=aa-1
bi=d9
bT=0-aa
ea=jo-8
ac=d9
f7:jp=bi-aa
jq= *_i32(a,uint32(k))
jr=1
aM=ab-jr
bU= *_i32(a,uint32(jq+aM<<2))
if ab!=jr{goto f8
}
f9:q1= *_i32(a,uint32(bU)+12)
jL= *_i32(a,uint32(q1)+48)
if jL==0{aB=ac
goto C
}
bV=jL
ga:jM= *_i32(a,uint32(bV))
if jM==5{aB=ac
goto C
}
ei= *_i32(a,uint32(bV)+88)
if ei==45{aB=ac
goto C
}
if jM==1{goto gb
}
gc:jN= *_i32(a,uint32(bV)+28)
if jN!=0{bV=jN
goto ga
}
aB=ac
C:bW=1
j3=4
if bW<ab{ab=aM
bS=bS-j3
bh=bh-bW
bi=bi+bW
bT=bT+bW
ea=ea-j3
ac=aB
goto f7
}
B:m.G0=Z+16
rk= *_i32(a,uint32(l0)+16)
if rk!=3069{goto M
}
h= -1
i=c
g=d
j=e
goto b
av:jl=jd-1
if jl!=0{jd=jl
d4=d4+4
goto f1
}
goto f5
aw:jf=t+32
qm= *_i32(a,uint32(t)+32)
if qm==0{bR=ay
goto bg
}
d5= *_i32(a,uint32(ay)+48)
if d5==0{bR=ay
goto bg
}
bQ=d5
gd:jg= *_i32(a,uint32(bQ))
if jg==5{goto ax
}
d6= *_i32(a,uint32(bQ)+88)
if d6==45{goto ax
}
if jg==1{goto ge
}
gf:jh= *_i32(a,uint32(bQ)+28)
if jh!=0{bQ=jh
goto gd
}
ax:qn= *_i32(a,uint32(t)+20)
ji=1
jj=Fn15892(m,l0,qn,d5,je,jf,ji,ji,0)
a=m.M
qo=m.ExcPending
if qo!=0{goto a
}
if jj!=0{goto gg
}
qp= *_i32(a,uint32(t)+12)
bR=qp
bg:jk= *_i32(a,uint32(bR)+68)
if jk==0{goto f
}
qq=int32(*_u8(a,uint32(bR)+60))
if qq&1!=0{goto f
}
qr= *_i32(a,uint32(jf))
qs=Fn16023(m,qr,jk)
a=m.M
qt=m.ExcPending
if qt!=0{goto a
}
if qs!=0{goto f
}
d7=0
qu= *_i32(a,uint32(t)+12)
qv= *_i32(a,uint32(qu)+44)
Fn15919(m,l0,3078,t,d7,9564178,qv,d7,d7)
a=m.M
qw=m.ExcPending
if qw!=0{goto a
}
goto f
gh:bg=0
Fn15893(m,l0,3089,bg,t,9313791,bg,bg,bg,bg)
a=m.M
qz=m.ExcPending
if qz!=0{goto a
}
goto f
gg:if jj<0{goto gi
}
bf=0
Fn15893(m,l0,3089,bf,t,9019002,bf,bf,bf,bf)
a=m.M
qy=m.ExcPending
if qy!=0{goto a
}
goto f
ge:if d6==23{goto gh
}
if d6==46{goto ax
}
goto gf
gi:Fn15891(m,l0,8518549,9556232)
a=m.M
qx=m.ExcPending
if qx!=0{goto a
}
goto f
gj:rl= *_i32(a,uint32(y))
if rl!=0{p=l0
q=c
r=d
s=e
goto e
}
f=l0
bX=y
H=c
z=d
I=e
goto bB
M:j4=jm-1
if j4!=0{jm=j4
d8=d8+4
goto f6
}
goto gj
f8:js= *_i32(a,uint32(bU)+12)
qF= *_i32(a,uint32(js)+8)
jt=bh
eb=jq+ea
gk:qG= *_i32(a,uint32(eb))
ju= *_i32(a,uint32(qG)+12)
qH= *_i32(a,uint32(ju)+8)
if qF!=qH{goto bh
}
qI= *_i32(a,uint32(js)+56)
qJ= *_i32(a,uint32(ju)+56)
if qI!=qJ{goto bh
}
*_i32(a,uint32(Z)+12)=0
qK= *_i32(a,uint32(az)+32)
qL=Fn15935(m,Z+12,bU)
a=m.M
qM=m.ExcPending
if qM!=0{goto a
}
ec=0
Fn15893(m,l0,3087,qK,az,8617319,qL,ec,ec,ec)
a=m.M
qN=m.ExcPending
if qN!=0{goto a
}
jv= *_i32(a,uint32(Z)+12)
if jv!=0{goto gl
}
gm:qQ= *_i32(a,uint32(k))
if qQ==0{goto B
}
aA= *_i32(a,uint32(k)+4)
if aA<ab{goto B
}
if aA==ab{eh=aM
goto bi
}
if(aA+jp)&3!=0{goto gn
}
ef=aM
gp:jA=aA-1
if 4294967292<uint32(aa-(aA+bi)){eh=jA
goto bi
}
jB=ef^ -1+aA
aN=ef<<2
gq:qT= *_i32(a,uint32(k))
jC=qT+aN
eg=4
qU= *_i32(a,uint32(jC+eg))
*_i32(a,uint32(jC))=qU
qV= *_i32(a,uint32(k))
jD=qV+aN
jE=8
qW= *_i32(a,uint32(jD+jE))
*_i32(a,uint32(jD+eg))=qW
qX= *_i32(a,uint32(k))
jF=qX+aN
jG=12
qY= *_i32(a,uint32(jF+jG))
*_i32(a,uint32(jF+jE))=qY
qZ= *_i32(a,uint32(k))
jH=qZ+aN
jI=16
q0= *_i32(a,uint32(jH+jI))
*_i32(a,uint32(jH+jG))=q0
jJ=jB-eg
if jJ!=0{jB=jJ
aN=aN+jI
goto gq
}
eh=jA
bi: *_i32(a,uint32(k)+4)=eh
aB=ac
goto C
bh:jK=jt-1
if 0<jK{jt=jK
eb=eb-4
goto gk
}
goto f9
gl:qO= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[qO].(func(*base.Module,int32))(m,jv)
a=m.M
qP=m.ExcPending
if qP!=0{goto a
}
goto gm
gn:jw=0
jx=jw
ed=bS
gr:qR= *_i32(a,uint32(k))
jy=qR+ed
jz=4
qS= *_i32(a,uint32(jy))
*_i32(a,uint32(jy-jz))=qS
ee=jx-1
if jw-(aA+bT)&3!=ee{jx=ee
ed=ed+jz
goto gr
}
ef=bh-ee
goto gp
gs:if ac==0{goto ay
}
*_i32(a,uint32(Z)+8)=0
q2= *_i32(a,uint32(az)+32)
q3=Fn15935(m,Z+8,bU)
a=m.M
q4=m.ExcPending
if q4!=0{goto a
}
ej=0
Fn15893(m,l0,3087,q2,az,8480663,q3,ej,ej,ej)
a=m.M
q5=m.ExcPending
if q5!=0{goto a
}
jO= *_i32(a,uint32(Z)+8)
if jO!=0{goto gt
}
gu:jP= *_i32(a,uint32(k))
if jP==0{goto B
}
ad= *_i32(a,uint32(k)+4)
if ad<ab{goto B
}
if ad==1{goto gv
}
if ad!=ab{goto gw
}
*_i32(a,uint32(k)+4)=aM
ay:aB=1
goto C
gb:if ei==23{goto gs
}
if ei==46{aB=ac
goto C
}
goto gc
gt:q6= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[q6].(func(*base.Module,int32))(m,jO)
a=m.M
q7=m.ExcPending
if q7!=0{goto a
}
goto gu
gv:q8= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[q8].(func(*base.Module,int32))(m,jP)
a=m.M
q9=m.ExcPending
if q9!=0{goto a
}
*_i32(a,uint32(k)+8)=0
*_i64(a,uint32(k))=0
goto ay
gw:if(ad+jp)&3!=0{goto gx
}
em=aM
gy:if uint32(aa-(ad+bi))<=4294967292{goto gz
}
gA: *_i32(a,uint32(k)+4)=ad-1
goto ay
gx:jQ=0
jR=jQ
ek=bS
gB:ra= *_i32(a,uint32(k))
jS=ra+ek
jT=4
rb= *_i32(a,uint32(jS))
*_i32(a,uint32(jS-jT))=rb
el=jR-1
if jQ-(ad+bT)&3!=el{jR=el
ek=ek+jT
goto gB
}
em=bh-el
goto gy
gz:jU=em^ -1+ad
aO=em<<2
gC:rc= *_i32(a,uint32(k))
jV=rc+aO
en=4
rd= *_i32(a,uint32(jV+en))
*_i32(a,uint32(jV))=rd
re= *_i32(a,uint32(k))
jW=re+aO
jX=8
rf= *_i32(a,uint32(jW+jX))
*_i32(a,uint32(jW+en))=rf
rg= *_i32(a,uint32(k))
jY=rg+aO
jZ=12
rh= *_i32(a,uint32(jY+jZ))
*_i32(a,uint32(jY+jX))=rh
ri= *_i32(a,uint32(k))
j0=ri+aO
j1=16
rj= *_i32(a,uint32(j0+j1))
*_i32(a,uint32(j0+jZ))=rj
j2=jU-en
if j2!=0{jU=j2
aO=aO+j1
goto gC
}
goto gA
bC:rp= *_i32(a,uint32(f)+28)
j5= *_i32(a,uint32(rp)+28)
if j5==0{goto bj
}
bY=j5
gD:bj= *_i32(a,uint32(bY)+12)
if bj==0{goto az
}
bZ= *_i32(a,uint32(bY)+4)
rq= *_i32(a,uint32(bZ))
switch rq-4{case 0,1:goto gE
default:case 12:goto gF
}
az:j6= *_i32(a,uint32(bY))
if j6!=0{bY=j6
goto gD
}
bj:rx= *_i32(a,uint32(f)+20)
if rx!=0{p=f
q=H
r=z
s=I
goto e
}
goto bD
gF:rr= *_i32(a,uint32(bZ)+56)
rs= *_i32(a,uint32(bj)+56)
rt= *_i32(a,uint32(bZ)+40)
ru= *_i32(a,uint32(bj)+40)
rv=Fn16024(m,f,1,bZ,bj,rr,rs,rt,ru)
a=m.M
rw=m.ExcPending
if rw!=0{goto a
}
if rv== -1{goto bj
}
goto az
gE: *_i32(a,uint32(bj)+8)=0
goto az
bE:eo=0
j7=v
gG:ry= *_i32(a,uint32(z)+20)
rz= *_i32(a,uint32(ry))
ep= *_i32(a,uint32(rz+eo))
rA= *_i32(a,uint32(ep))
if rA!=5{goto aA
}
rB=int32(*_u8(a,uint32(ep)+50))
if rB&64!=0{goto aA
}
rC=Fn15950(m,f,ep)
a=m.M
rD=m.ExcPending
if rD!=0{goto a
}
rE= *_i32(a,uint32(f)+16)
if rE!=3069{goto aA
}
h= -1
i=H
g=z
j=I
goto b
gH:rF= *_i32(a,uint32(bX))
if rF!=0{p=f
q=H
r=z
s=I
goto e
}
goto bF
aA:j8=j7-1
if j8!=0{eo=eo+4
j7=j8
goto gG
}
goto gH
gI:rK= *_i32(a,uint32(bX))
if rK!=0{p=f
q=H
r=z
s=I
goto e
}
kd=er
eu=ka
gJ:C= *_i32(a,uint32(eu))
rL= *_i32(a,uint32(C))
if rL==5{goto gK
}
gL:kg=kd-1
if kg!=0{kd=kg
eu=eu+4
goto gJ
}
sa= *_i32(a,uint32(bX))
if sa==0{h=eq
i=H
g=z
j=I
goto b
}
p=f
q=H
r=z
s=I
goto e
R:kc=kb-1
if kc!=0{kb=kc
es=es+4
goto bG
}
goto gI
gK:rM= *_i32(a,uint32(C))
if rM!=5{goto N
}
rN= *_i32(a,uint32(C)+108)
if rN!=0{goto N
}
rO= *_i32(a,uint32(C)+52)
if rO&-2!=2{goto N
}
*_i32(a,uint32(f)+64)=0
b0=Fn15761(m)
a=m.M
rP=m.ExcPending
if rP!=0{goto a
}
*_i32(a,uint32(f)+64)=b0
if b0==0{goto gM
}
if b0==0{goto gN
}
rV= *_i32(a,uint32(b0)+20)
ke=rV
gO: *_i32(a,uint32(f)+76)=ke
rW= *_i32(a,uint32(C)+28)
rX=Fn16028(m,f,rW)
a=m.M
rY=m.ExcPending
if rY!=0{goto a
}
rZ= *_i32(a,uint32(f)+64)
kf= *_i32(a,uint32(f)+76)
if rZ==0{goto bk
}
if kf==0{goto bk
}
*_i32(a,uint32(kf))=2
bk:r0= *_i32(a,uint32(f)+64)
ev=Fn15779(m,r0)
a=m.M
r1=m.ExcPending
if r1!=0{goto a
}
*_i32(a,uint32(C)+108)=ev
if ev==0{goto gP
}
r4=Fn15756(m,ev)
a=m.M
r5=m.ExcPending
if r5!=0{goto a
}
if r4==1{goto bl
}
r6= *_i32(a,uint32(C)+36)
ex=0
Fn15919(m,f,3070,C,r6,8457854,ex,ex,ex)
a=m.M
r7=m.ExcPending
if r7!=0{goto a
}
bl: *_i32(a,uint32(f)+76)=0
r8= *_i32(a,uint32(f)+64)
Fn15765(m,r8)
a=m.M
r9=m.ExcPending
if r9!=0{goto a
}
*_i32(a,uint32(f)+64)=0
N:goto gL
gM: *_i32(a,uint32(f)+16)=2
rQ= *_i32(a,uint32(f)+20)
*_i32(a,uint32(f)+20)=rQ+1
rR= *_i32(a,uint32(f)+24)
rS= *_i32(a,uint32(f)+8)
rT= *_i32(a,uint32(f)+4)
Fn15147(m,rR,rS,rT,16,0)
a=m.M
rU=m.ExcPending
if rU!=0{goto a
}
goto N
gN:ke=0
goto gO
gP:r2= *_i32(a,uint32(C)+36)
ew=0
Fn15919(m,f,3069,C,r2,8799433,ew,ew,ew)
a=m.M
r3=m.ExcPending
if r3!=0{goto a
}
goto bl
bH:Fn15165(m,kh,10420)
a=m.M
sd=m.ExcPending
if sd!=0{goto a
}
*_i32(a,uint32(g)+24)=0
goto bI
}
func Fn16112(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var az,aA,b,bR,aB,E,aC,F,G,aD,bS,aE,q,bT,H,aF int32
var I,J,aG,bU,aH,r,bV,K,aI,L,N,aJ,bW,aK,s,bX int32
var O,aL,P,Q,aM,bY,aN,t,aO,e,h,bZ,aP,R,aQ,S int32
var T,aR,b0,aS,u,b1,U,aT,V,W,aU,b2,aV,v,X,aW int32
var Y,Z,aX,b3,aY,w,b4,aa,aZ,ab,ac,a0,b5,a1,x,i int32
var a2,b6,ad,a3,ae,af,a4,b7,a5,y,ag,b8,a6,ah,a7,ai int32
var aj,a8,b9,a9,z,ca,cb,ak,ba,al,am,bb,cc,bc,A,cd int32
var an,bd,ao,ap,be,ce,bf,B,cf,bg,cg,bh,ch,j,bi,bj int32
var C,bk,ci,d,aq,ar,bl,as,g,cj,c,ck,f,bm,bn,cl int32
var at,bo,cm,bp,bq,br,cn,co,k,bs,cp,cq,cr,cs,ct,cu int32
var bt,D,bu,cv,cw,cx,cy,cz,l,cA,cB,cC,n,bv,cD,cE int32
var bw,au,cF,bx,by,cG,bz,cH,cI,bA,cJ,cK,bB,cL,bC,cM int32
var bD,cN,bE,cO,av,bF,bG,bH,bI,o,aw,bJ,cP,bK,ax,bL int32
var bM,cQ,p,bN,cR,cS,bO,cT,cU,bP,cV,cW,cX,cY,cZ,ay int32
var bQ int32
az=0
aA= *_i32(a,uint32(l0)+4)
b=l1
z:if b==0{goto b
}
bR= *_i32(a,uint32(b)+4)
if bR!=1{goto b
}
aB= *_i32(a,uint32(b)+36)
if aB==0{goto b
}
E= *_i32(a,uint32(aB)+8)
aC=8968125
if E==aC{goto A
}
if E==0{goto B
}
F=E
G=aC
C:aD=int32(*_u8(a,uint32(F)))
bS=int32(*_u8(a,uint32(G)))
if aD!=bS{goto D
}
aE=1
if aD!=0{F=F+aE
G=G+aE
goto C
}
q=1
e:if q==0{goto E
}
F:bV= *_i32(a,uint32(b)+36)
K= *_i32(a,uint32(bV)+8)
aI=8968157
if K==aI{goto G
}
if K==0{goto H
}
L=K
N=aI
I:aJ=int32(*_u8(a,uint32(L)))
bW=int32(*_u8(a,uint32(N)))
if aJ!=bW{goto J
}
aK=1
if aJ!=0{L=L+aK
N=N+aK
goto I
}
s=1
f:if s==0{goto u
}
bX= *_i32(a,uint32(l0)+52)
if bX!=0{goto u
}
*_i32(a,uint32(l0)+52)=1
u:O= *_i32(a,uint32(b)+8)
aL=8968106
if O==aL{goto K
}
if O==0{goto L
}
P=O
Q=aL
M:aM=int32(*_u8(a,uint32(P)))
bY=int32(*_u8(a,uint32(Q)))
if aM!=bY{goto N
}
aN=1
if aM!=0{P=P+aN
Q=Q+aN
goto M
}
t=1
g:if t!=0{goto O
}
ad= *_i32(a,uint32(b)+8)
a3=8811349
if ad==a3{goto P
}
if ad==0{goto Q
}
ae=ad
af=a3
R:a4=int32(*_u8(a,uint32(ae)))
b7=int32(*_u8(a,uint32(af)))
if a4!=b7{goto S
}
a5=1
if a4!=0{ae=ae+a5
af=af+a5
goto R
}
y=1
h:if y==0{goto b
}
ag= *_i32(a,uint32(b)+20)
if ag==0{goto c
}
b8= *_i32(a,uint32(ag)+4)
if b8!=1{goto c
}
a6= *_i32(a,uint32(ag)+36)
if a6==0{goto c
}
ah= *_i32(a,uint32(a6)+8)
a7=8968125
if ah==a7{goto T
}
if ah==0{goto U
}
ai=ah
aj=a7
V:a8=int32(*_u8(a,uint32(ai)))
b9=int32(*_u8(a,uint32(aj)))
if a8!=b9{goto W
}
a9=1
if a8!=0{ai=ai+a9
aj=aj+a9
goto V
}
z=1
i:if z==0{goto X
}
Y:cd= *_i32(a,uint32(b)+20)
an= *_i32(a,uint32(cd)+8)
bd=8968106
if an==bd{goto Z
}
if an==0{goto aa
}
ao=an
ap=bd
ab:be=int32(*_u8(a,uint32(ao)))
ce=int32(*_u8(a,uint32(ap)))
if be!=ce{goto ac
}
bf=1
if be!=0{ao=ao+bf
ap=ap+bf
goto ab
}
B=1
j:if B!=0{goto b
}
c:Fn16114(m,l0,b,1616,9828133,8811349)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
b:bh= *_i32(a,uint32(b)+12)
if bh==0{goto k
}
ch= *_i32(a,uint32(b)+4)
switch ch-1{case 0,8:C=bh
goto l
default:}
k:j=b
ad:if l1==j{goto ae
}
bi= *_i32(a,uint32(j)+24)
if bi!=0{C=bi
goto l
}
bj= *_i32(a,uint32(j)+20)
if bj!=0{j=bj
goto ad
}
af:bk= *_i32(a,uint32(l0)+4)
if aA<bk{goto ag
}
o=l0
aw=bk
bJ=az
ah:cP= *_i32(a,uint32(o)+68)
if cP!=0{goto ai
}
aj:return bJ
l:if l1!=C{b=C
goto z
}
goto af
A:q=1
goto e
B:q=0
goto e
D:q=0
goto e
E:bT= *_i32(a,uint32(b)+36)
H= *_i32(a,uint32(bT)+8)
aF=8968157
if H==aF{goto ak
}
if H==0{goto al
}
I=H
J=aF
am:aG=int32(*_u8(a,uint32(I)))
bU=int32(*_u8(a,uint32(J)))
if aG!=bU{goto an
}
aH=1
if aG!=0{I=I+aH
J=J+aH
goto am
}
r=1
m:if r==0{goto b
}
goto F
ak:r=1
goto m
al:r=0
goto m
an:r=0
goto m
G:s=1
goto f
H:s=0
goto f
J:s=0
goto f
v:bg=Fn16115(m,l0,b)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if bg==0{goto k
}
*_i32(a,uint32(bg)+32)=1
goto k
K:t=1
goto g
L:t=0
goto g
N:t=0
goto g
O:aO= *_i32(a,uint32(b)+12)
if aO==0{goto v
}
e=aO
h=0
ao:bZ= *_i32(a,uint32(e)+4)
if bZ!=1{i=h
goto n
}
aP= *_i32(a,uint32(e)+36)
if aP==0{i=h
goto n
}
R= *_i32(a,uint32(aP)+8)
aQ=8968125
if R==aQ{goto ap
}
if R==0{goto aq
}
S=R
T=aQ
ar:aR=int32(*_u8(a,uint32(S)))
b0=int32(*_u8(a,uint32(T)))
if aR!=b0{goto as
}
aS=1
if aR!=0{S=S+aS
T=T+aS
goto ar
}
u=1
o:if u==0{goto at
}
au:X= *_i32(a,uint32(e)+8)
aW=8968106
if X==aW{goto av
}
if X==0{goto aw
}
Y=X
Z=aW
ax:aX=int32(*_u8(a,uint32(Y)))
b3=int32(*_u8(a,uint32(Z)))
if aX!=b3{goto ay
}
aY=1
if aX!=0{Y=Y+aY
Z=Z+aY
goto ax
}
w=1
p:if w!=0{goto az
}
aa= *_i32(a,uint32(e)+8)
aZ=8811349
if aa==aZ{goto aA
}
if aa==0{goto aB
}
ab=aa
ac=aZ
aC:a0=int32(*_u8(a,uint32(ab)))
b5=int32(*_u8(a,uint32(ac)))
if a0!=b5{goto aD
}
a1=1
if a0!=0{ab=ab+a1
ac=ac+a1
goto aC
}
x=1
q:i=h+base.B2i32(x!=0)
n:a2= *_i32(a,uint32(e)+24)
if a2!=0{e=a2
h=i
goto ao
}
if i<2{goto v
}
Fn16114(m,l0,b,1615,9745807,8968106)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto b
ap:u=1
goto o
aq:u=0
goto o
as:u=0
goto o
at:b1= *_i32(a,uint32(e)+36)
U= *_i32(a,uint32(b1)+8)
aT=8968157
if U==aT{goto aE
}
if U==0{goto aF
}
V=U
W=aT
aG:aU=int32(*_u8(a,uint32(V)))
b2=int32(*_u8(a,uint32(W)))
if aU!=b2{goto aH
}
aV=1
if aU!=0{V=V+aV
W=W+aV
goto aG
}
v=1
r:if v==0{i=h
goto n
}
goto au
aE:v=1
goto r
aF:v=0
goto r
aH:v=0
goto r
av:w=1
goto p
aw:w=0
goto p
ay:w=0
goto p
az:Fn16114(m,l0,b,1614,9763878,8968106)
a=m.M
b4=m.ExcPending
if b4==0{goto b
}
a:return 0
aA:x=1
goto q
aB:x=0
goto q
aD:x=0
goto q
P:y=1
goto h
Q:y=0
goto h
S:y=0
goto h
T:z=1
goto i
U:z=0
goto i
W:z=0
goto i
X:ca= *_i32(a,uint32(b)+20)
cb= *_i32(a,uint32(ca)+36)
ak= *_i32(a,uint32(cb)+8)
ba=8968157
if ak==ba{goto aI
}
if ak==0{goto aJ
}
al=ak
am=ba
aK:bb=int32(*_u8(a,uint32(al)))
cc=int32(*_u8(a,uint32(am)))
if bb!=cc{goto aL
}
bc=1
if bb!=0{al=al+bc
am=am+bc
goto aK
}
A=1
s:if A==0{goto c
}
goto Y
aI:A=1
goto s
aJ:A=0
goto s
aL:A=0
goto s
Z:B=1
goto j
aa:B=0
goto j
ac:B=0
goto j
ae:C=j
goto l
ag:ci= *_i32(a,uint32(l0)+12)
d=l0
aq=ci
ar=aA
bl=az
aM:as=ar<<2
g= *_i32(a,uint32(aq+as))
cj= *_i32(a,uint32(g)+32)
if cj!=0{goto aN
}
bD= *_i32(a,uint32(g)+16)
if bD==0{av=aq
goto w
}
Fn15364(m,bD)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
bE= *_i32(a,uint32(d)+12)
cO= *_i32(a,uint32(bE+as))
*_i32(a,uint32(cO)+16)=0
av=bE
w:bF=1
bG=bl+bF
bH=ar+bF
bI= *_i32(a,uint32(d)+4)
if bH<bI{aq=av
ar=bH
bl=bG
goto aM
}
o=d
aw=bI
bJ=bG
goto ah
aN:c= *_i32(a,uint32(g)+12)
if c==0{goto d
}
ck= *_i32(a,uint32(c)+4)
if ck==18{goto d
}
f= *_i32(a,uint32(g)+16)
bm=0
*_i32(a,uint32(g)+16)=bm
bn= *_i32(a,uint32(c)+20)
if bn==bm{goto t
}
cl= *_i32(a,uint32(bn)+4)
if cl==1{goto t
}
if f==0{goto x
}
at=f
bo=0
aO:cm= *_i32(a,uint32(at)+4)
bp=bo+base.B2i32(cm==1)
bq= *_i32(a,uint32(at)+24)
if bq!=0{at=bq
bo=bp
goto aO
}
switch bp{case 0:goto x
case 1:goto t
default:br=9731723
}
aP:Fn16114(m,d,c,1611,br,0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
bB=f
aQ:Fn15364(m,bB)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
d:bC= *_i32(a,uint32(d)+12)
cM= *_i32(a,uint32(bC+as))
*_i32(a,uint32(cM)+32)=0
av=bC
goto w
t:co=int32(*_u8(a,uint32(d)+57))
if co&128!=0{goto aR
}
ct= *_i32(a,uint32(g)+24)
if ct!=0{goto aS
}
aT: *_i32(a,uint32(c)+4)=19
bt= *_i32(a,uint32(c)+12)
if bt!=0{goto aU
}
aV:cx= *_i32(a,uint32(c)+32)
cy= *_i32(a,uint32(c)+36)
cz= *_i32(a,uint32(c)+8)
l=Fn15378(m,cx,cy,cz,0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
if l==0{bz=f
goto aW
}
*_i32(a,uint32(l)+4)=20
cB=Fn15394(m,c,l)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB==0{goto aX
}
n=f
aY:if n==0{goto d
}
bv= *_i32(a,uint32(n)+24)
cD=Fn15397(m,l,n)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD!=0{n=bv
goto aY
}
bw=bv
au=n
aZ:Fn15401(m,au)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
bx=bw
by=au
a0:Fn15359(m,by)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
bz=bx
aW: *_i64(a,uint32(d)+44)=8589934593
cH= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=cH+1
cI= *_i32(a,uint32(d)+76)
bA=0
cJ= *_i32(a,uint32(d)+80)
Fn15147(m,cI,bA,cJ,11,bA)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
bB=bz
goto aQ
x:br=9762476
goto aP
aR:k=f
a1:if k!=0{goto a2
}
Fn15401(m,c)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn15359(m,c)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto d
a2:bs= *_i32(a,uint32(k)+24)
cp=Fn15397(m,c,k)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp!=0{k=bs
goto a1
}
bw=bs
au=k
goto aZ
aS:Fn15441(m,c,8867711)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto aT
aU:D=bt
a3:bu= *_i32(a,uint32(D)+24)
Fn15401(m,D)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn15359(m,D)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if bu!=0{D=bu
goto a3
}
goto aV
aX:bx=f
by=l
goto a0
ai:if 0<aw{goto a4
}
a5: *_i32(a,uint32(o)+4)=0
goto aj
a4:bK=0
ax=bK
bL=aw
bM=bK
a6:cQ= *_i32(a,uint32(o)+12)
p= *_i32(a,uint32(cQ+ax))
if p!=0{goto a7
}
ay=bL
a8:bQ=bM+1
if bQ<ay{ax=ax+4
bL=ay
bM=bQ
goto a6
}
goto a5
a7:bN= *_i32(a,uint32(p))
if bN!=0{goto a9
}
ba:bO= *_i32(a,uint32(p)+4)
if bO!=0{goto bb
}
bc:bP= *_i32(a,uint32(p)+8)
if bP!=0{goto bd
}
y:cX= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[cX].(func(*base.Module,int32))(m,p)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ= *_i32(a,uint32(o)+4)
ay=cZ
goto a8
a9:cR= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[cR].(func(*base.Module,int32))(m,bN)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto ba
bb:cT= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[cT].(func(*base.Module,int32))(m,bO)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto bc
bd:cV= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[cV].(func(*base.Module,int32))(m,bP)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
goto y
goto y
}
func Fn16115(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,eX,eY,eZ,e,e0,e1,cm,e2,e3,a4,cn,a5,e4,co,e5 int32
var cp,e6,ay,r,e7,ae,e8,cq,e9,cr,fa,fb,a6,fc,fd,fe int32
var cs,ct,cu,cv,cw,ff,s,f,fg,cx,a7,a8,cy,fh,cz,az int32
var cA,a9,ba,cB,fi,cC,aA,fj,af,fk,fl,aB,fm,bb,fn,fo int32
var fp,fq,bc,fr,fs,ft,fu,fv,cD,bd,w,cE,cF,fw,fx,be int32
var fy,fz,fA,bf,fB,fC,z,fD,fE,fF,fG,fH,cG,fI,fJ,fK int32
var fL,fM,fN,fO,fP,fQ,fR,ag,fS,bg,bh,bi,cH,fT,cI,ah int32
var cJ,aC,fU,fV,aD,fW,g,fX,bj,fY,cK,fZ,cL,cM,f0,cN int32
var ai,f1,cO,bk,f2,f3,bl,f4,f5,bm,cP,f6,cQ,f7,f8,cR int32
var f9,ga,cS,gb,gc,gd,ge,aE,aF,aG,cT,gf,k,b,l,n int32
var gg,gh,gi,gj,gk,gl,gm,gn,gp,gq,gr,cU,gs,bn,gt,A int32
var j,cV,cW,bo,bp,bq,cX,gu,cY,aj,gv,gw,cZ,c0,aH,gx int32
var br,bs,bt,c1,gy,c2,ak,gz,c3,gA,gB,gC,c4,c5,gD,c6 int32
var gE,c,gF,gG,bu,gH,gI,gJ,c7,gK,c8,gL,gM,c9,da,db int32
var gN,gO,gP,al,gQ,gR,B,gS,J,dc,gT,dd,de,bv,bw,gU int32
var gV,gW,gX,gY,gZ,bx,g0,g1,df,aI,g2,g3,g4,dg,dh,g5 int32
var g6,g7,i,di,am,g8,dj,by,g9,ha,bz,hb,hc,hd,he,dk int32
var dl,aJ,dm,hf,hg,hh,dn,hi,hj,hk,do,dp,aK,bA,bB,dq int32
var hl,dr,ds,V,dt,du,aL,hm,dv,bC,hn,dw,bD,ho,hp,hq int32
var dx,hr,hs,dy,dz,bE,dA,ht,aM,an,hu,bF,bG,bH,bI,dB int32
var hv,dC,ao,bJ,bK,bL,bM,dD,hw,dE,ap,hx,hy,hz,hA,bN int32
var hB,hC,hD,dF,aN,hE,dG,dH,hF,hG,dI,hH,dJ,bO,dK,hI int32
var hJ,hK,dL,hL,hM,dM,hN,hO,hP,K,dN,aO,hQ,dO,aP,hR int32
var hS,hT,bP,hU,hV,hW,dP,hX,hY,dQ,hZ,h0,h1,h2,h3,bQ int32
var W,h4,h5,h6,dR,h7,h8,dS,h9,ia,bR,t,ib,ic,id,ie int32
var ig,dT,ih,ii,ij,ik,dU,il,im,in,bS,dV,io,dW,bT,dX int32
var aQ,ip,iq,ir,is,it,iu,dY,iv,aq,iw,ar,ix,X,Y,bU int32
var dZ,iy,Z,d0,d1,d2,aR,iz,d3,bV,iA,iB,iC,d4,aa,iD int32
var aS,d5,iE,iF,as,ab,d6,iG,aT,d7,iH,L,iI,u,N,iJ int32
var iK,aU,d8,iL,bW,bX,bY,d9,iM,ea,at,eb,iN,iO,iP,ec int32
var iQ,iR,iS,ed,iT,iU,ee,iV,ef,ac,iW,eg,bZ,iX,iY,iZ int32
var i0,i1,eh,i2,i3,h,d,i4,i5,b0,i6,i7,i8,ei,i9,ej int32
var ja,C,jb,O,ek,jc,el,em,aV,x,jd,au,av,aW,en,je int32
var eo,P,ep,jf,jg,eq,jh,y,ji,er,jj,es,et,jk,b1,b2 int32
var jl,jm,aX,b3,b4,jn,jo,ad,aY,o,D,aw,aZ,a0,jp,jq int32
var jr,eu,js,b5,jt,ev,ju,jv,ew,jw,ex,jx,b6,p,jy,jz int32
var jA,ey,jB,jC,jD,ax,jE,ez,b7,jF,jG,eA,jH,jI,eB,jJ int32
var jK,jL,jM,eC,eD,jN,jO,eE,jP,jQ,jR,jS,jT,jU,b8,b9 int32
var ca,cb,eF,eG,jV,jW,jX,jY,jZ,j0,Q,R,S,T,E,F int32
var G,H,I,j1,j2,j3,j4,j5,j6,j7,eH,v,j8,j9,cc,eI int32
var cd,ce,eJ,ka,eK,a1,kb,cf,eL,cg,ch,eM,kc,eN,a2,kd int32
var ci,eO,cj,ck,eP,ke,eQ,a3,kf,kg,eR,kh,ki,kj,kk,kl int32
var eS,eT,eU,eV,eW,km,kn,ko,kp,kq,kr,U int32
var cl int64
_,_=gY,hF
q=0
eX=m.G0
eY=m.G4
if eX-eY<65536{goto aq
}
eZ=m.G0
e=eZ-16
m.G0=e
e0= *_i32(a,uint32(l0)+44)
if e0!=0{U=q
goto h
}
e1= *_i32(a,uint32(l0)+64)
if e1<=39{goto ar
}
Fn16114(m,l0,l1,1600,9769457,0)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
*_i32(a,uint32(l0)+44)=1
U=q
h:m.G0=e+16
return U
aq:base.Wasm_trap_unreachable()
for{}
P:ay=0
*_i32(a,uint32(e)+8)=ay
*_i32(a,uint32(e)+4)=ay
if l1==ay{U=ay
goto h
}
r=Fn16116(m,l0,l1,8657226)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
ae=Fn16116(m,l0,l1,8867711)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if ae==0{goto as
}
if ae==0{goto at
}
cs=Fn37997(m,ae)
a=m.M
ct=0
if ct<cs{goto au
}
cu=ct
av:cv=cu
aw:if cv<2001{s=ae
goto Q
}
cw=0
Fn16114(m,l0,l1,1605,9755832,cw)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
k=ae
b=cw
l=r
n=q
d:gg= *_i32(a,uint32(e)+8)
Fn15450(m,gg)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
gi= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gi].(func(*base.Module,int32))(m,k)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
gk= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gk].(func(*base.Module,int32))(m,n)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
gm= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gm].(func(*base.Module,int32))(m,l)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
gp= *_i32(a,uint32(e)+4)
gq= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gq].(func(*base.Module,int32))(m,gp)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if b==0{U=0
goto h
}
cU=1
*_i32(a,uint32(b)+28)=cU
gs= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=gs+cU
bn= *_i32(a,uint32(b)+12)
if bn==0{goto e
}
gt= *_i32(a,uint32(b)+20)
if gt!=0{goto ax
}
L=0
iI=m.G0
u=iI-16
m.G0=u
N= *_i32(a,uint32(b))
*_i32(a,uint32(u)+12)=L
iJ=int32(*_u8(a,uint32(N)))
if iJ!=0{goto ay
}
jW= *_i32(a,uint32(b)+12)
Fn16114(m,l0,jW,1607,9762005,0)
a=m.M
jX=m.ExcPending
if jX!=0{goto a
}
Q=L
R= -1
S=q
T=q
i:E=0
F=Q
G=R
H=S
I=T
f:Fn15359(m,E)
a=m.M
j1=m.ExcPending
if j1!=0{goto a
}
Fn15292(m,I)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
Fn15304(m,H)
a=m.M
j3=m.ExcPending
if j3!=0{goto a
}
j4= *_i32(a,uint32(u)+12)
Fn15129(m,j4)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
j6= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[j6].(func(*base.Module,int32))(m,F)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
m.G0=u+16
if 0<=G{goto e
}
b:eH= *_i32(a,uint32(bn)+12)
if eH==0{goto x
}
v=eH
az:j8= *_i32(a,uint32(v)+4)
if j8!=1{goto k
}
j9= *_i32(a,uint32(v)+36)
if j9==0{goto k
}
cc= *_i32(a,uint32(v)+8)
eI=8811349
if cc==eI{goto aA
}
if cc==0{goto aB
}
cd=cc
ce=eI
aC:eJ=int32(*_u8(a,uint32(cd)))
ka=int32(*_u8(a,uint32(ce)))
if eJ!=ka{goto aD
}
eK=1
if eJ!=0{cd=cd+eK
ce=ce+eK
goto aC
}
a1=1
y:if a1==0{goto k
}
kb= *_i32(a,uint32(v)+36)
cf= *_i32(a,uint32(kb)+8)
eL=8968125
if cf==eL{goto aE
}
if cf==0{goto aF
}
cg=cf
ch=eL
aG:eM=int32(*_u8(a,uint32(cg)))
kc=int32(*_u8(a,uint32(ch)))
if eM!=kc{goto aH
}
eN=1
if eM!=0{cg=cg+eN
ch=ch+eN
goto aG
}
a2=1
z:if a2==0{goto aI
}
aJ:kf= *_i32(a,uint32(v)+4)
if kf!=18{goto aK
}
eV= -1
aL:if eV<0{goto x
}
e: *_i32(a,uint32(b)+28)=0
kr= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=kr-1
U=b
goto h
aM:a4=e2
cn=cm
aN:a5= *_i32(a,uint32(a4))
e4= *_i32(a,uint32(a5)+12)
if l1!=e4{goto aO
}
e5= *_i32(a,uint32(a5)+28)
if e5==0{U=a5
goto h
}
cp=0
Fn16114(m,l0,l1,1600,9765073,cp)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
U=cp
goto h
ar:cm= *_i32(a,uint32(l0)+4)
if cm<=0{goto P
}
e2= *_i32(a,uint32(l0)+12)
goto aM
a:return 0
aO:co=cn-1
if co!=0{a4=a4+4
cn=co
goto aN
}
goto P
R:Fn16117(m,l0)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
k=cT
b=0
l=w
n=f
goto d
l:k=0
b=aE
l=aF
n=aG
goto d
Q:f=Fn16116(m,l0,l1,8902203)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if f==0{goto aP
}
cx=8792038
if f==cx{goto aQ
}
if f==0{goto aR
}
a7=f
a8=cx
aS:cy=int32(*_u8(a,uint32(a7)))
fh=int32(*_u8(a,uint32(a8)))
if cy!=fh{goto aT
}
cz=1
if cy!=0{a7=a7+cz
a8=a8+cz
goto aS
}
az=1
A:if az!=0{af=1
goto B
}
cA=8451051
if f==cA{goto aU
}
if f==0{goto aV
}
a9=f
ba=cA
aW:cB=int32(*_u8(a,uint32(a9)))
fi=int32(*_u8(a,uint32(ba)))
if cB!=fi{goto aX
}
cC=1
if cB!=0{a9=a9+cC
ba=ba+cC
goto aW
}
aA=1
C:if aA!=0{af=0
goto B
}
Fn16114(m,l0,l1,1601,9828062,f)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
k=s
b=0
l=r
n=f
goto d
as:if r==0{goto aY
}
cr=Fn15578(m,9844351)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
if cr!=0{s=cr
goto Q
}
*_i64(a,uint32(l0)+44)=8589934593
fb= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=fb+1
a6=0
fc= *_i32(a,uint32(l0)+76)
fd= *_i32(a,uint32(l0)+80)
Fn15147(m,fc,a6,fd,11,a6)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
aE=a6
aF=r
aG=q
goto l
aY:cq=0
Fn16114(m,l0,l1,1603,9726161,cq)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
aE=cq
aF=0
aG=q
goto l
at:cv=0
goto aw
au:cu=cs
goto av
B:fk=Fn15448(m,s,e+8)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
aB= *_i32(a,uint32(e)+8)
if aB==0{goto aZ
}
bc= *_i32(a,uint32(aB)+32)
if bc!=0{goto a0
}
w=r
cE=aB
a1:cF=Fn15463(m,cE)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
*_i32(a,uint32(e))=cF
if cF==0{goto a2
}
bf=0
fB= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[fB].(func(*base.Module,int32))(m,s)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
z= *_i32(a,uint32(e))
fD= *_i32(a,uint32(l0))
fE=Fn15425(m,fD,l1,e+4)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
if fE<0{goto a3
}
fK=int32(*_u8(a,uint32(z)))
if fK!=0{goto a4
}
if af==0{aD=z
goto D
}
aC=z
a5:if w!=0{goto a6
}
a7:Fn16114(m,l0,l1,1600,9736994,aC)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
k=aC
b=bf
l=w
n=f
goto d
aP:af=1
goto B
aQ:az=1
goto A
aR:az=0
goto A
aT:az=0
goto A
aU:aA=1
goto C
aV:aA=0
goto C
aX:aA=0
goto C
aZ:if fk<0{goto a8
}
Fn16114(m,l0,l1,1605,9737703,s)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
k=s
b=0
l=r
n=f
goto d
a8: *_i64(a,uint32(l0)+44)=8589934593
fm= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=fm+1
bb=0
fn= *_i32(a,uint32(l0)+76)
fo= *_i32(a,uint32(l0)+80)
Fn15147(m,fn,bb,fo,11,bb)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
k=s
b=bb
l=r
n=f
goto d
a0:fr= *_i32(a,uint32(l0)+52)
if fr!=0{goto a9
}
Fn16114(m,l0,l1,1618,9758877,s)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
k=s
b=0
l=r
n=f
goto d
S: *_i32(a,uint32(bd)+32)=0
w=cD
cE=bd
goto a1
ba:ft= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[ft].(func(*base.Module,int32))(m,bc)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
fv= *_i32(a,uint32(e)+8)
cD=r
bd=fv
goto S
a9:if r!=0{goto ba
}
cD=bc
bd=aB
goto S
a2: *_i64(a,uint32(l0)+44)=8589934593
fx= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=fx+1
be=0
fy= *_i32(a,uint32(l0)+76)
fz= *_i32(a,uint32(l0)+80)
Fn15147(m,fy,be,fz,11,be)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
k=s
b=be
l=w
n=f
goto d
a3: *_i64(a,uint32(l0)+44)=8589934593
fG= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=fG+1
fH= *_i32(a,uint32(l0)+76)
cG=0
fI= *_i32(a,uint32(l0)+80)
Fn15147(m,fH,cG,fI,11,cG)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
k=z
b=bf
l=w
n=f
goto d
D:fW= *(*int32)(unsafe.Add(a,_consts[40]))
g=m.T0[fW].(func(*base.Module,int32)int32)(m,36)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
if g==0{cT=aD
goto R
}
cl=0
*_i64(a,uint32(g)+16)=cl
*_i64(a,uint32(g)+8)=cl
*_i32(a,uint32(g)+32)=0
*_i64(a,uint32(g)+24)=cl
*_i32(a,uint32(g)+4)=w
*_i32(a,uint32(g))=aD
*_i32(a,uint32(g)+20)=af
*_i32(a,uint32(g)+12)=l1
bj=g+8
fY=int32(*_u8(a,uint32(l0)+58))
if fY&4!=0{goto m
}
cK= *_i32(a,uint32(l1)+32)
if cK==0{goto m
}
fZ=int32(*_u8(a,uint32(cK)+90))
if fZ&4!=0{goto m
}
cL= *_i32(a,uint32(e)+4)
if cL!=0{goto bb
}
cM=Fn15578(m,9844351)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
*_i32(a,uint32(bj))=cM
if cM==0{goto E
}
m:cN= *_i32(a,uint32(l0)+4)
ai= *_i32(a,uint32(l0)+8)
if cN<ai{goto bc
}
if ai<=0{goto bd
}
if 536870911<uint32(ai){goto E
}
cO=1
bk=int32(uint32(ai+cO)>>(uint(cO)%32))+ai
be:f2= *_i32(a,uint32(l0)+12)
f3= *(*int32)(unsafe.Add(a,_consts[41]))
bl=m.T0[f3].(func(*base.Module,int32,int32)int32)(m,f2,bk<<2)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
if bl==0{goto E
}
*_i32(a,uint32(l0)+8)=bk
*_i32(a,uint32(l0)+12)=bl
f5= *_i32(a,uint32(l0)+4)
bm=f5
cP=bl
bf: *_i32(a,uint32(l0)+4)=bm+1
*_i32(a,uint32(cP+bm<<2))=g
aE=g
aF=0
aG=f
goto l
bg:fQ= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[fQ].(func(*base.Module,int32))(m,z)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
ag= *_i32(a,uint32(e))
fS= *_i32(a,uint32(l0))
bg= *_i32(a,uint32(fS)+72)
if ag==bg{goto bh
}
if ag==0{goto bi
}
if bg==0{goto bj
}
bh=ag
bi=bg
bk:cH=int32(*_u8(a,uint32(bh)))
fT=int32(*_u8(a,uint32(bi)))
if cH!=fT{goto bl
}
cI=1
if cH!=0{bh=bh+cI
bi=bi+cI
goto bk
}
ah=1
n:cJ=0
if af&base.B2i32(ah!=cJ)==cJ{aD=ag
goto D
}
aC=ag
goto a5
a4:fL= *_i32(a,uint32(e)+4)
fM=Fn15467(m,z,fL,e)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
if fM<0{cT=z
goto R
}
fO= *_i32(a,uint32(e))
if fO!=0{goto bg
}
Fn16114(m,l0,l1,1605,9775193,0)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
k=z
b=bf
l=w
n=f
goto d
bh:ah=1
goto n
bi:ah=0
goto n
bj:ah=0
goto n
bl:ah=0
goto n
a6:fU=int32(*_u8(a,uint32(w)))
if fU!=0{aD=aC
goto D
}
goto a7
E:Fn16117(m,l0)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
cQ= *_i32(a,uint32(g))
if cQ!=0{goto bm
}
bn:cR= *_i32(a,uint32(g)+4)
if cR!=0{goto bo
}
bp:cS= *_i32(a,uint32(bj))
if cS!=0{goto bq
}
br:gd= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gd].(func(*base.Module,int32))(m,g)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
aE=0
aF=0
aG=f
goto l
bb: *_i32(a,uint32(bj))=cL
*_i32(a,uint32(e)+4)=0
goto m
bc:f1= *_i32(a,uint32(l0)+12)
bm=cN
cP=f1
goto bf
bd:bk=4
goto be
bm:f7= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[f7].(func(*base.Module,int32))(m,cQ)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
goto bn
bo:f9= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[f9].(func(*base.Module,int32))(m,cR)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
goto bp
bq:gb= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[gb].(func(*base.Module,int32))(m,cS)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
goto br
bs:ko= *_i32(a,uint32(b)+12)
Fn16114(m,l0,ko,1613,9733809,A)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
Fn16142(m,t)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
goto e
ax:A= *_i32(a,uint32(b)+4)
j= *_i32(a,uint32(b))
cV=int32(*_u8(a,uint32(j)))
if cV==0{goto T
}
if cV==35{goto T
}
cW= *_i32(a,uint32(l0))
if cW==0{goto U
}
bo= *_i32(a,uint32(cW)+72)
if j==bo{goto bt
}
if j==0{goto bu
}
if bo==0{goto bv
}
bp=j
bq=bo
bw:cX=int32(*_u8(a,uint32(bp)))
gu=int32(*_u8(a,uint32(bq)))
if cX!=gu{goto bx
}
cY=1
if cX!=0{bp=bp+cY
bq=bq+cY
goto bw
}
aj=1
o:if aj==0{goto U
}
T:gv= *_i32(a,uint32(l0))
K=gv
V:if A==0{goto by
}
h0= *_i32(a,uint32(l0)+68)
if h0==0{goto W
}
h1= *_i32(a,uint32(l0))
if K!=h1{goto W
}
h2= *_i32(a,uint32(b)+12)
Fn16114(m,l0,h2,1612,9762571,0)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
goto b
U:gw= *_i32(a,uint32(l0)+28)
if 0<gw{goto bz
}
bA:c6= *_i32(a,uint32(l0)+56)
if A!=0{goto bB
}
bC:Fn15344(m)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
c=Fn15305(m)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
if c==0{goto bD
}
c7= *_i32(a,uint32(l0)+76)
if c7!=0{goto bE
}
bF:c8= *_i32(a,uint32(l0)+84)
if c8!=0{goto bG
}
bH:gM= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(c)+272)=gM
c9= *_i32(a,uint32(l0))
if c9==0{goto F
}
da= *_i32(a,uint32(c9)+80)
if da==0{goto F
}
db= *_i32(a,uint32(c)+296)
if db!=0{goto bI
}
al=da
bJ: *_i32(a,uint32(c)+296)=al
if al==0{goto F
}
gQ= *_i32(a,uint32(al))
*_i32(a,uint32(al))=gQ+1
F:gR= *_i32(a,uint32(l0)+56)
B=gR|4
if c==0{goto X
}
gS= *_i32(a,uint32(c)+32)
if gS!=0{goto bK
}
J=1
*_i32(a,uint32(c)+288)=B&J
dc=int32(uint32(B)>>(uint(J)%32))
*_i32(a,uint32(c)+16)=dc&J
*_i32(a,uint32(c)+268)=int32(uint32(B)>>7)&J
*_i32(a,uint32(c)+104)=int32(uint32(B)>>4)&J
gT= *_i32(a,uint32(c)+360)
*_i32(a,uint32(c)+360)=gT&8087648|B&133921791
dd=8
*_i32(a,uint32(c)+276)=dc&6|int32(uint32(B)>>24)&dd
de=B^ -1
*_i32(a,uint32(c)+364)=int32(uint32(de)>>12)&J
*_i32(a,uint32(c)+208)=int32(uint32(de)>>(uint(dd)%32))&J
X:bv=0
bw=Fn15294(m,c,j,bv,5)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
if bw==0{aI=bv
goto G
}
gV=Fn15192(m,c,bw)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
if gV<0{goto bL
}
gY=Fn15249(m,c)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
bx= *_i32(a,uint32(c)+8)
g0= *_i32(a,uint32(c)+12)
if g0!=0{aI=bx
goto G
}
if bx!=0{goto bM
}
bN:df=0
*_i32(a,uint32(c)+8)=df
aI=df
G:if c==0{goto bO
}
g2= *_i32(a,uint32(c)+396)
g3= *_i32(a,uint32(c)+388)
g4=Fn15142(m,g2,g3)
a=m.M
dg=g4
bP:if dg!=0{goto bQ
}
bR:Fn15304(m,c)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
i=aI
bS: *_i32(a,uint32(l0)+56)=c6
di= *_i32(a,uint32(l0)+28)
am= *_i32(a,uint32(l0)+32)
if di<am{goto bT
}
if am<=0{goto bU
}
if 178956970<uint32(am){goto bV
}
dj=1
by=int32(uint32(am+dj)>>(uint(dj)%32))+am
bW:g9= *_i32(a,uint32(l0)+36)
ha= *(*int32)(unsafe.Add(a,_consts[41]))
bz=m.T0[ha].(func(*base.Module,int32,int32)int32)(m,g9,by*12)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if bz!=0{goto bX
}
bV:Fn16117(m,l0)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
Fn15366(m,i)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
goto b
bt:aj=1
goto o
bu:aj=0
goto o
bv:aj=0
goto o
bx:aj=0
goto o
bz:cZ=0
c0=cZ
aH=cZ
bY:gx= *_i32(a,uint32(l0)+36)
br= *_i32(a,uint32(gx+aH+4))
if j==br{goto bZ
}
if j==0{goto b0
}
if br==0{goto b1
}
bs=j
bt=br
b2:c1=int32(*_u8(a,uint32(bs)))
gy=int32(*_u8(a,uint32(bt)))
if c1!=gy{goto b3
}
c2=1
if c1!=0{bs=bs+c2
bt=bt+c2
goto b2
}
ak=1
p:if ak!=0{goto b4
}
c5=c0+1
gD= *_i32(a,uint32(l0)+28)
if c5<gD{c0=c5
aH=aH+12
goto bY
}
goto bA
bZ:ak=1
goto p
b0:ak=0
goto p
b1:ak=0
goto p
b3:ak=0
goto p
b4:gz= *_i32(a,uint32(l0)+36)
c3=gz+aH
gA= *_i32(a,uint32(c3+8))
if gA!=0{goto b5
}
c4= *_i32(a,uint32(c3))
if c4!=0{K=c4
goto V
}
goto b
b5:gB= *_i32(a,uint32(b)+12)
Fn16114(m,l0,gB,1600,9765073,0)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
goto b
bB: *_i32(a,uint32(l0)+56)=c6|2
goto bC
bD: *_i64(a,uint32(l0)+44)=8589934593
gG= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=gG+1
bu=0
gH= *_i32(a,uint32(l0)+76)
gI= *_i32(a,uint32(l0)+80)
Fn15147(m,gH,bu,gI,11,bu)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
i=bu
goto bS
bE:gK= *_i32(a,uint32(l0)+80)
if c!=0{goto b6
}
b7:goto bF
b6: *_i32(a,uint32(c)+500)=gK
*_i32(a,uint32(c)+496)=c7
goto b7
bG:gL= *_i32(a,uint32(l0)+88)
if c!=0{goto b8
}
b9:goto bH
b8: *_i32(a,uint32(c)+508)=gL
*_i32(a,uint32(c)+504)=c8
goto b9
bI:Fn15097(m,db)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
gO= *_i32(a,uint32(l0))
gP= *_i32(a,uint32(gO)+80)
al=gP
goto bJ
bK:Fn15649(m,c,B)
a=m.M
goto X
bL:Fn15292(m,bw)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
aI=bv
goto G
bM:Fn15366(m,bx)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
goto bN
bO:dg=1
goto bP
bQ:dh=0
g5= *_i32(a,uint32(c)+84)
Fn16114(m,l0,dh,g5,8645673,dh)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
goto bR
Y:aJ=dk+dl*12
*_i32(a,uint32(aJ))=i
dm=Fn15578(m,j)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
*_i32(a,uint32(aJ)+4)=dm
if dm==0{goto ca
}
do=0
*_i32(a,uint32(aJ)+8)=do
dp= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=dp+1
if i==do{goto b
}
aK= *_i32(a,uint32(i)+72)
if aK!=0{goto cb
}
cc:ds= *_i32(a,uint32(i)+44)
if ds==0{goto g
}
V= *_i32(a,uint32(l0))
dt= *_i32(a,uint32(V)+44)
if dt==0{goto cd
}
dz=ds
bE=dt
ce:dA= *_i32(a,uint32(dz)+48)
if dA==0{aM=bE
goto Z
}
*_i32(a,uint32(e)+8)=V
*_i32(a,uint32(e)+12)=l0
Fn15180(m,dA,10462,e+8)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
aM=bE
Z:an= *_i32(a,uint32(i)+48)
if an==0{goto g
}
hu= *_i32(a,uint32(an)+48)
if hu==0{goto g
}
*_i32(a,uint32(e)+8)=V
*_i32(a,uint32(e)+12)=l0
bF= *_i32(a,uint32(aM)+52)
bG= *_i32(a,uint32(an)+52)
if bF==bG{goto cf
}
if bF==0{goto cg
}
if bG==0{goto ch
}
bH=bF
bI=bG
ci:dB=int32(*_u8(a,uint32(bH)))
hv=int32(*_u8(a,uint32(bI)))
if dB!=hv{goto cj
}
dC=1
if dB!=0{bH=bH+dC
bI=bI+dC
goto ci
}
ao=1
q:if ao!=0{goto g
}
bJ= *_i32(a,uint32(aM)+56)
bK= *_i32(a,uint32(an)+56)
if bJ==bK{goto ck
}
if bJ==0{goto cl
}
if bK==0{goto cm
}
bL=bJ
bM=bK
cn:dD=int32(*_u8(a,uint32(bL)))
hw=int32(*_u8(a,uint32(bM)))
if dD!=hw{goto co
}
dE=1
if dD!=0{bL=bL+dE
bM=bM+dE
goto cn
}
ap=1
r:if ap!=0{goto g
}
hx= *_i32(a,uint32(an)+48)
Fn15180(m,hx,10462,e+8)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
g: *_i32(a,uint32(aJ)+8)=1
hz= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=i
hA= *_i32(a,uint32(l0)+12)
bN=0
*_i32(a,uint32(l0)+12)=bN
hB= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+68)=bN
hC= *_i32(a,uint32(l0)+8)
hD= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(l0)+4)=0
if i==bN{goto aa
}
dF= *_i32(a,uint32(i)+12)
if dF==0{goto aa
}
aN=dF
cp:hE= *_i32(a,uint32(aN)+4)
if hE==1{goto cq
}
dG= *_i32(a,uint32(aN)+24)
if dG!=0{aN=dG
goto cp
}
aa:dH=0
cr:hF=Fn16112(m,l0,dH)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
dI= *_i32(a,uint32(l0)+12)
if dI!=0{goto cs
}
ct: *_i32(a,uint32(l0)+8)=hC
*_i32(a,uint32(l0))=hz
*_i32(a,uint32(l0)+68)=hB
*_i32(a,uint32(l0)+12)=hA
*_i32(a,uint32(l0)+4)=hD
hP= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(hP+dp*12)+8)=0
K=i
goto V
bT:g8= *_i32(a,uint32(l0)+36)
dk=g8
dl=di
goto Y
bX: *_i32(a,uint32(l0)+36)=bz
*_i32(a,uint32(l0)+32)=by
he= *_i32(a,uint32(l0)+28)
dk=bz
dl=he
goto Y
bU:by=8
goto bW
ca: *_i64(a,uint32(l0)+44)=8589934593
hg= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=hg+1
hh= *_i32(a,uint32(l0)+76)
dn=0
hi= *_i32(a,uint32(l0)+80)
Fn15147(m,hh,dn,hi,11,dn)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
Fn15366(m,i)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
goto b
cb:if j==aK{goto s
}
if j==0{goto s
}
if aK==0{goto s
}
bA=j
bB=aK
cu:dq=int32(*_u8(a,uint32(bA)))
hl=int32(*_u8(a,uint32(bB)))
if dq!=hl{goto s
}
dr=1
if dq!=0{bA=bA+dr
bB=bB+dr
goto cu
}
s:goto cc
cd:if V==0{goto ab
}
du= *_i32(a,uint32(V)+12)
if du==0{goto ab
}
aL=du
cv:hm= *_i32(a,uint32(aL)+4)
if hm==1{goto cw
}
dv= *_i32(a,uint32(aL)+24)
if dv!=0{aL=dv
goto cv
}
ab:bC=0
cx:if bC==0{goto g
}
hn= *_i32(a,uint32(bC)+8)
dw=0
bD=Fn15361(m,V,hn,dw,dw)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if bD==0{goto cy
}
dy= *_i32(a,uint32(i)+44)
if dy==0{aM=bD
goto Z
}
dz=dy
bE=bD
goto ce
cw:bC=aL
goto cx
cy: *_i64(a,uint32(l0)+44)=8589934593
hp= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=hp+1
hq= *_i32(a,uint32(l0)+76)
dx=0
hr= *_i32(a,uint32(l0)+80)
Fn15147(m,hq,dx,hr,11,dx)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
goto g
cf:ao=1
goto q
cg:ao=0
goto q
ch:ao=0
goto q
cj:ao=0
goto q
ck:ap=1
goto r
cl:ap=0
goto r
cm:ap=0
goto r
co:ap=0
goto r
cq:dH=aN
goto cr
cs:hH= *_i32(a,uint32(l0)+4)
if 0<hH{goto cz
}
dM=dI
cA:hN= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[hN].(func(*base.Module,int32))(m,dM)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
goto ct
cz:dJ=0
bO=dJ
dK=dJ
cB:hI= *_i32(a,uint32(l0)+12)
hJ= *_i32(a,uint32(hI+bO))
Fn15499(m,hJ)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
dL=dK+1
hL= *_i32(a,uint32(l0)+4)
if dL<hL{bO=bO+4
dK=dL
goto cB
}
hM= *_i32(a,uint32(l0)+12)
dM=hM
goto cA
by:if K==0{goto ac
}
dN= *_i32(a,uint32(K)+12)
if dN==0{goto ac
}
aO=dN
cC:hQ= *_i32(a,uint32(aO)+4)
if hQ==1{goto cD
}
dO= *_i32(a,uint32(aO)+24)
if dO!=0{aO=dO
goto cC
}
ac:aP=0
cE:if aP==0{goto cF
}
hT= *_i32(a,uint32(l0))
bP=Fn15415(m,aP,hT,1)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
*_i32(a,uint32(b)+16)=bP
if bP==0{goto cG
}
dQ= *_i32(a,uint32(b)+8)
if dQ==0{goto e
}
Fn16119(m,l0,aP,bP,dQ)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
goto e
cD:aP=aO
goto cE
cF:hR= *_i32(a,uint32(b)+12)
Fn16114(m,l0,hR,1,9725582,0)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
goto b
cG: *_i64(a,uint32(l0)+44)=8589934593
hV= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=hV+1
hW= *_i32(a,uint32(l0)+76)
dP=0
hX= *_i32(a,uint32(l0)+80)
Fn15147(m,hW,dP,hX,11,dP)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
goto b
W:bQ= *_i32(a,uint32(l0)+72)
if bQ==0{goto cH
}
*_i32(a,uint32(bQ))=K
bR=bQ
ad:t=Fn16273(m,A,bR)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
ic= *_i32(a,uint32(l0)+72)
id= *_i32(a,uint32(ic)+140)
switch id{case 0:goto cI
default:case 2:goto cJ
}
ij= *_i32(a,uint32(b)+12)
Fn16114(m,l0,ij,1612,9733910,A)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
goto b
cH:W=Fn16179(m,K)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
*_i32(a,uint32(l0)+72)=W
if W==0{goto cK
}
dS= *_i32(a,uint32(l0)+76)
if dS==0{bR=W
goto ad
}
h9= *_i32(a,uint32(l0)+80)
if W!=0{goto cL
}
cM:ia= *_i32(a,uint32(l0)+72)
bR=ia
goto ad
cK: *_i64(a,uint32(l0)+44)=8589934593
h5= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=h5+1
h6= *_i32(a,uint32(l0)+76)
dR=0
h7= *_i32(a,uint32(l0)+80)
Fn15147(m,h6,dR,h7,11,dR)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
goto b
cL: *_i32(a,uint32(W)+128)=h9
*_i32(a,uint32(W)+132)=dS
goto cM
cI:if t==0{goto e
}
dU= *_i32(a,uint32(t))
if 9<uint32(dU){goto ae
}
if int32(1)<<(uint(dU)%32)&797==0{goto ae
}
il= *_i32(a,uint32(b)+12)
Fn16114(m,l0,il,1613,9733845,A)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
Fn16142(m,t)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
goto b
cJ: *_i64(a,uint32(l0)+44)=8589934593
ie= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=ie+1
ig= *_i32(a,uint32(l0)+76)
dT=0
ih= *_i32(a,uint32(l0)+80)
Fn15147(m,ig,dT,ih,11,dT)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
goto b
ae:bS= *_i32(a,uint32(t)+4)
if bS==0{goto H
}
dV= *_i32(a,uint32(bS))
if dV<=0{goto H
}
io= *_i32(a,uint32(bS)+8)
dW=dV
bT=io
cN:dX= *_i32(a,uint32(bT))
if dX==0{goto I
}
aQ= *_i32(a,uint32(dX)+4)
if 20<uint32(aQ){goto I
}
if int32(1)<<(uint(aQ)%32)&1825792==0{goto cO
}
is= *_i32(a,uint32(b)+12)
Fn16114(m,l0,is,1613,9733769,A)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
Fn16142(m,t)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
goto e
H:iv= *_i32(a,uint32(b)+8)
aq=0
iw= *_i32(a,uint32(t))
if iw!=1{aT=aq
goto J
}
ar= *_i32(a,uint32(t)+4)
if ar==0{aT=aq
goto J
}
ix= *_i32(a,uint32(ar))
if ix<=0{aT=aq
goto J
}
X=0
Y=aq
bU=aq
cP:dZ=bU<<2
iy= *_i32(a,uint32(ar)+8)
Z= *_i32(a,uint32(dZ+iy))
if Z==0{as=X
ab=Y
goto t
}
d0= *_i32(a,uint32(Z)+4)
if 13<uint32(d0){goto af
}
d1=int32(1)<<(uint(d0)%32)
if d1&410!=0{d4=Z
goto ag
}
if d1&8704==0{goto af
}
if Z==0{goto ah
}
d2= *_i32(a,uint32(Z)+12)
if d2==0{goto ah
}
aR=d2
cQ:iz= *_i32(a,uint32(aR)+4)
if iz==1{goto cR
}
d3= *_i32(a,uint32(aR)+24)
if d3!=0{aR=d3
goto cQ
}
ah:bV=0
cS:if bV!=0{d4=bV
goto ag
}
iA= *_i32(a,uint32(ar)+8)
iB= *_i32(a,uint32(iA+dZ))
Fn16114(m,l0,iB,1,9725582,0)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
as=X
ab=Y
t:d6=bU+1
iG= *_i32(a,uint32(ar))
if d6<iG{X=as
Y=ab
bU=d6
goto cP
}
aT=ab
J:d7=aT
cT: *_i32(a,uint32(b)+16)=d7
Fn16142(m,t)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
goto e
I:dY=dW-1
if dY!=0{dW=dY
bT=bT+4
goto cN
}
goto H
cO:if aQ==2{goto bs
}
if aQ!=18{goto I
}
ip= *_i32(a,uint32(b)+12)
Fn16114(m,l0,ip,1613,9733875,A)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
Fn16142(m,t)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
goto e
af:Fn16114(m,l0,Z,1613,9727404,0)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
as=X
ab=Y
goto t
ag:aa=Fn16120(m,l0,d4,0,iv)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
if aa!=0{goto cU
}
Fn15364(m,Y)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
d7=0
goto cT
cR:bV=aR
goto cS
cU:if X==0{goto cV
}
aS=X
cW:d5= *_i32(a,uint32(aS)+24)
if d5!=0{aS=d5
goto cW
}
*_i32(a,uint32(aS)+24)=aa
*_i32(a,uint32(aa)+28)=aS
as=aa
ab=Y
goto t
cV:as=aa
ab=aa
goto t
ai:Q=ac
R= -1
S=0
T=eg
goto i
cX:jZ= *_i32(a,uint32(b)+12)
Fn16114(m,l0,jZ,1610,9764808,ac)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
goto ai
u:Fn16117(m,l0)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
E=y
F=h
G= -1
H=d
I=x
goto f
ay:iK= *_i32(a,uint32(l0)+16)
if 0<iK{goto cY
}
cZ:ef= *_i32(a,uint32(b)+12)
if ef==0{h=L
goto v
}
ac=Fn16116(m,l0,ef,8857443)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
if ac==0{h=L
goto v
}
eg=0
bZ=Fn15123(m,ac,eg,u+12)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
switch bZ{case 0:h=ac
goto v
case 1:goto c0
case 2:goto c1
default:}
if bZ==32{goto cX
}
c0:iY= *_i32(a,uint32(b)+12)
Fn16114(m,l0,iY,bZ,9774582,0)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
goto ai
aj:Fn16117(m,l0)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
Q=h
R=eF
S=d
T=eG
goto i
K: *_i32(a,uint32(b)+16)=b8
Q=b9
R=0
S=ca
T=cb
goto i
cY:aU=L
d8=q
c2:iL= *_i32(a,uint32(l0)+24)
bW= *_i32(a,uint32(iL+aU+4))
if N==bW{goto c3
}
if N==0{goto c4
}
if bW==0{goto c5
}
bX=N
bY=bW
c6:d9=int32(*_u8(a,uint32(bX)))
iM=int32(*_u8(a,uint32(bY)))
if d9!=iM{goto c7
}
ea=1
if d9!=0{bX=bX+ea
bY=bY+ea
goto c6
}
at=1
w:if at!=0{goto c8
}
ee=d8+1
iV= *_i32(a,uint32(l0)+16)
if ee<iV{aU=aU+8
d8=ee
goto c2
}
goto cZ
c3:at=1
goto w
c4:at=0
goto w
c5:at=0
goto w
c7:at=0
goto w
c8:eb=0
iN= *_i32(a,uint32(l0))
iO= *_i32(a,uint32(l0)+24)
iP= *_i32(a,uint32(iO+aU))
ec=Fn15368(m,iN,iP)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
if ec!=0{b8=ec
b9=L
ca=q
cb=eb
goto K
}
*_i64(a,uint32(l0)+44)=8589934593
iR= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=iR+1
iS= *_i32(a,uint32(l0)+76)
ed=0
iT= *_i32(a,uint32(l0)+80)
Fn15147(m,iS,ed,iT,11,ed)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
b8=0
b9=L
ca=q
cb=eb
goto K
v:d=Fn15305(m)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
if d==0{goto c9
}
ei= *_i32(a,uint32(l0)+76)
if ei!=0{goto da
}
db:ej= *_i32(a,uint32(l0)+84)
if ej!=0{goto dc
}
dd:C= *_i32(a,uint32(l0)+56)
if d==0{goto ak
}
jb= *_i32(a,uint32(d)+32)
if jb!=0{goto de
}
O=1
*_i32(a,uint32(d)+288)=C&O
ek=int32(uint32(C)>>(uint(O)%32))
*_i32(a,uint32(d)+16)=ek&O
*_i32(a,uint32(d)+268)=int32(uint32(C)>>7)&O
*_i32(a,uint32(d)+104)=int32(uint32(C)>>4)&O
jc= *_i32(a,uint32(d)+360)
*_i32(a,uint32(d)+360)=jc&8087648|C&133921791
el=8
*_i32(a,uint32(d)+276)=ek&6|int32(uint32(C)>>24)&el
em=C^ -1
*_i32(a,uint32(d)+364)=int32(uint32(em)>>12)&O
*_i32(a,uint32(d)+208)=int32(uint32(em)>>(uint(el)%32))&O
ak:aV=0
x=Fn15294(m,d,N,aV,6)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
if x==0{goto df
}
eo= -1
P= *_i32(a,uint32(x))
if P==0{E=aV
F=h
G=eo
H=d
I=x
goto f
}
ep= *_i32(a,uint32(P)+12)
if ep!=0{goto dg
}
dh:jg= *_i32(a,uint32(u)+12)
*_i32(a,uint32(P)+12)=jg
eq=0
*_i32(a,uint32(u)+12)=eq
jh= *_i32(a,uint32(l0))
y=Fn15368(m,jh,eq)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
if y==0{eF=eo
eG=x
goto aj
}
di:er=Fn15571(m,P,4096)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
if 0<er{goto di
}
if er<0{goto dj
}
b1= *_i32(a,uint32(P)+16)
b2=0
if b1==b2{aX=b2
goto al
}
jl=int32(*_u8(a,uint32(b1)+20))
if jl&3!=0{aX=b2
goto al
}
jm= *_i32(a,uint32(b1))
aX=jm
al:b3= *_i32(a,uint32(P)+16)
b4=0
if b3==b4{ad=b4
goto am
}
jn=int32(*_u8(a,uint32(b3)+20))
if jn&3!=0{ad=b4
goto am
}
jo= *_i32(a,uint32(b3)+8)
ad=jo
am:if 0<ad{goto dk
}
dl:jB=Fn15429(m,y,aX,ad)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
if jB<0{goto dm
}
dn:ax= *_i32(a,uint32(l0)+20)
jE= *_i32(a,uint32(l0)+16)
if ax<=jE{goto do
}
dp:jI= *_i32(a,uint32(y)+40)
eB=Fn15578(m,jI)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
jK= *_i32(a,uint32(l0)+24)
jL= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(jK+jL<<3))=eB
jM= *_i32(a,uint32(y)+40)
if eB!=0{goto dq
}
eC=jM
dr:if eC!=0{goto u
}
eD=Fn15578(m,N)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
jO= *_i32(a,uint32(l0)+24)
eE= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(jO+eE<<3)+4)=eD
if eD==0{goto ds
}
*_i32(a,uint32(l0)+16)=eE+1
b8=y
b9=h
ca=d
cb=x
goto K
c1: *_i64(a,uint32(l0)+44)=8589934593
i0= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=i0+1
i1= *_i32(a,uint32(l0)+76)
eh=0
i2= *_i32(a,uint32(l0)+80)
Fn15147(m,i1,eh,i2,11,eh)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
h=ac
goto v
c9: *_i64(a,uint32(l0)+44)=8589934593
i5= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=i5+1
b0=0
i6= *_i32(a,uint32(l0)+76)
i7= *_i32(a,uint32(l0)+80)
Fn15147(m,i6,b0,i7,11,b0)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
Q=h
R= -1
S=0
T=b0
goto i
da:i9= *_i32(a,uint32(l0)+80)
if d!=0{goto dt
}
du:goto db
dt: *_i32(a,uint32(d)+500)=i9
*_i32(a,uint32(d)+496)=ei
goto du
dc:ja= *_i32(a,uint32(l0)+88)
if d!=0{goto dv
}
dw:goto dd
dv: *_i32(a,uint32(d)+508)=ja
*_i32(a,uint32(d)+504)=ej
goto dw
de:Fn15649(m,d,C)
a=m.M
goto ak
df:au= -1
av=0
aW= *_i32(a,uint32(d)+84)
switch aW{case 0:E=aV
F=h
G=au
H=d
I=av
goto f
case 1:goto an
case 2:eF=au
eG=av
goto aj
default:}
switch aW-1524{case 0,19:E=aV
F=h
G=au
H=d
I=av
goto f
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto an
default:}
if aW==1500{Q=h
R=au
S=d
T=av
goto i
}
an:en=0
Fn16114(m,l0,en,aW,8649055,en)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
Q=h
R=au
S=d
T=av
goto i
dg:Fn15129(m,ep)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
goto dh
dj:es= *_i32(a,uint32(P)+28)
if es==2{goto u
}
et=0
Fn16114(m,l0,et,es,8649077,et)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
E=y
F=h
G= -1
H=d
I=x
goto f
dk:aY=0
dx: *_i32(a,uint32(u)+8)=ad-aY
o=aY+aX
D=u+8
if o==0{goto ao
}
if D==0{goto ao
}
aw=int32(*_i8(a,uint32(o)))
aZ=aw&255
a0= *_i32(a,uint32(D))
if 0<=aw{goto dy
}
if a0<2{goto c
}
jp=int32(*_i8(a,uint32(o)+1))
if-65<jp{goto c
}
if uint32(aw)<=4294967263{goto dz
}
if a0==2{goto c
}
jr=int32(*_i8(a,uint32(o)+2))
if-65<jr{goto c
}
if uint32(aw)<=4294967279{goto dA
}
if uint32(a0)<4{goto c
}
ju=int32(*_i8(a,uint32(o)+3))
if-65<ju{goto c
}
*_i32(a,uint32(D))=4
jv=int32(*_u8(a,uint32(o)+1))
ew=aZ<<18&1835008|jv&63<<12
if uint32(ew-1114112)<4293918720{goto c
}
jw=int32(*_u8(a,uint32(o)+3))
ex=63
jx=int32(*_u8(a,uint32(o)+2))
p=jw&ex|jx&ex<<6|ew
L:if p<0{goto M
}
if uint32(p)<=255{goto dB
}
if uint32(p)<55296{goto j
}
if uint32(p-57344)<8190{goto j
}
if uint32(p-65536)<1048576{goto j
}
M:jy= *_i32(a,uint32(b)+12)
Fn16114(m,l0,jy,1608,9743584,N)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
E=y
F=h
G= -1
H=d
I=x
goto f
j:jA= *_i32(a,uint32(u)+8)
ey=jA+aY
if ey<ad{aY=ey
goto dx
}
goto dl
N:p=b6
goto L
ap:b6= -1
goto N
c: *_i32(a,uint32(D))=0
goto ap
ao:if D==0{goto ap
}
goto c
dy:if a0<=0{goto c
}
*_i32(a,uint32(D))=1
p=aZ
goto L
dz:if uint32(aw)<4294967234{goto c
}
*_i32(a,uint32(D))=2
jq=int32(*_u8(a,uint32(o)+1))
p=aZ<<6&1984|jq&63
goto L
dA: *_i32(a,uint32(D))=3
eu=aZ<<12&61440
js=int32(*_u8(a,uint32(o)+1))
b5=eu|js&63<<6
if uint32(b5)<2048{goto c
}
jt=int32(*_u8(a,uint32(o)+2))
ev=b5|jt&63
if uint32(b5)<55296{b6=ev
goto N
}
if uint32(eu)<57344{goto c
}
b6=ev
goto N
dB:if 31<uint32(p){goto j
}
if 13<uint32(p){goto M
}
if int32(1)<<(uint(p)%32)&9728==0{goto M
}
goto j
dm:Fn16117(m,l0)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
goto dn
do:if ax<=0{goto dC
}
if 268435455<uint32(ax){goto u
}
ez=1
b7=int32(uint32(ax+ez)>>(uint(ez)%32))+ax
dD:jF= *_i32(a,uint32(l0)+24)
jG= *(*int32)(unsafe.Add(a,_consts[41]))
eA=m.T0[jG].(func(*base.Module,int32,int32)int32)(m,jF,b7<<3)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
if eA==0{goto u
}
*_i32(a,uint32(l0)+24)=eA
*_i32(a,uint32(l0)+20)=b7
goto dp
dC:b7=8
goto dD
dq:eC=0
goto dr
ds:Fn16117(m,l0)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
jQ= *_i32(a,uint32(l0)+24)
jR= *_i32(a,uint32(l0)+16)
jS= *_i32(a,uint32(jQ+jR<<3))
jT= *(*int32)(unsafe.Add(a,_consts[39]))
m.T0[jT].(func(*base.Module,int32))(m,jS)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
E=y
F=h
G= -1
H=d
I=x
goto f
x:km= *_i32(a,uint32(b))
Fn16114(m,l0,bn,1604,9763254,km)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
goto e
k:eW= *_i32(a,uint32(v)+24)
if eW!=0{v=eW
goto az
}
goto x
aA:a1=1
goto y
aB:a1=0
goto y
aD:a1=0
goto y
aE:a2=1
goto z
aF:a2=0
goto z
aH:a2=0
goto z
aI:kd= *_i32(a,uint32(v)+36)
ci= *_i32(a,uint32(kd)+8)
eO=8968157
if ci==eO{goto dE
}
if ci==0{goto dF
}
cj=ci
ck=eO
dG:eP=int32(*_u8(a,uint32(cj)))
ke=int32(*_u8(a,uint32(ck)))
if eP!=ke{goto dH
}
eQ=1
if eP!=0{cj=cj+eQ
ck=ck+eQ
goto dG
}
a3=1
O:if a3==0{goto k
}
goto aJ
dE:a3=1
goto O
dF:a3=0
goto O
dH:a3=0
goto O
aK:kg= *_i32(a,uint32(v)+12)
if kg==0{goto dI
}
kh= *_i32(a,uint32(l0)+40)
ki= *_i32(a,uint32(b)+8)
kj=Fn16120(m,l0,v,1,ki)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
kl= *_i32(a,uint32(l0)+40)
if kh<kl{goto dJ
}
eS=0
dK:eT=kj
eU=eS
dL: *_i32(a,uint32(b)+24)=1
*_i32(a,uint32(b)+16)=eT
eV=eU
goto aL
dI:eR=0
eT=eR
eU=eR
goto dL
dJ:eS= -1
goto dK
}
func Fn16120(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,O,P,t,u,v,c,j,Q,R,g,b,d,ap,aq,w int32
var S,x,y,T,ar,U,l,as,z,V,A,B,W,at,X,n int32
var au,C,Y,D,E,Z,av,aa,o,ab,aw,ac,p,q,r,ax int32
var e,ay,az,F,ad,aA,f,aB,aC,G,aD,ae,k,h,af,ag int32
var H,ah,I,i,J,ai,K,L,aj,ak,al,am,aE,aF,an,aG int32
var aH,ao,aI,N int32
s=0
if l2!=0{goto n
}
P=l1
o:t=0
u=P
v=s
c=s
j=s
h:Q=0
R=base.B2i32(j==Q)&base.B2i32(l3!=Q)
g=t
b=u
d=v
p:ap= *_i32(a,uint32(b)+4)
switch ap-1{case 0:goto q
default:case 8,13:k=g
h=d
goto b
}
c:aA= *_i32(a,uint32(l0))
f=Fn15409(m,b,aA,c,2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if f==0{am=d
goto i
}
if g!=0{goto r
}
if c==0{goto j
}
*_i32(a,uint32(c)+12)=f
j:if R!=0{goto s
}
t:if d!=0{goto u
}
G=f
v:aD= *_i32(a,uint32(b)+4)
if aD!=5{goto w
}
x:k=f
h=G
b:if l1==b{N=h
goto d
}
af= *_i32(a,uint32(b)+24)
if af!=0{g=k
b=af
d=h
goto p
}
H=k
I=b
J=c
K=j
ag=H
ah=I
i=J
ai=K
y:if i!=0{goto z
}
A:L= *_i32(a,uint32(ah)+20)
if L==l1{N=h
goto d
}
aj=ai-1
ak= *_i32(a,uint32(i)+20)
al= *_i32(a,uint32(L)+24)
if al==0{H=i
I=L
J=ak
K=aj
ag=H
ah=I
i=J
ai=K
goto y
}
t=i
u=al
v=h
c=ak
j=aj
goto h
d:return N
k:N=0
goto d
n:O= *_i32(a,uint32(l1)+12)
if O==0{goto k
}
P=O
goto o
B:t=0
u=ae
v=G
c=f
j=j+1
goto h
l:Fn15364(m,ao)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto k
i: *_i64(a,uint32(l0)+44)=8589934593
aE= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=aE+1
aF= *_i32(a,uint32(l0)+76)
an=0
aG= *_i32(a,uint32(l0)+80)
Fn15147(m,aF,an,aG,11,an)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
ao=am
goto l
q:aq= *_i32(a,uint32(b)+36)
if aq==0{goto c
}
w= *_i32(a,uint32(b)+8)
S=8968106
if w==S{goto C
}
if w==0{goto D
}
x=w
y=S
E:T=int32(*_u8(a,uint32(x)))
ar=int32(*_u8(a,uint32(y)))
if T!=ar{goto F
}
U=1
if T!=0{x=x+U
y=y+U
goto E
}
l=1
e:if l==0{goto c
}
as= *_i32(a,uint32(b)+36)
z= *_i32(a,uint32(as)+8)
V=8968125
if z==V{goto G
}
if z==0{goto H
}
A=z
B=V
I:W=int32(*_u8(a,uint32(A)))
at=int32(*_u8(a,uint32(B)))
if W!=at{goto J
}
X=1
if W!=0{A=A+X
B=B+X
goto I
}
n=1
f:if n==0{goto K
}
L:ab=Fn16115(m,l0,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if ab==0{ao=d
goto l
}
ac= *_i32(a,uint32(ab)+16)
if ac==0{k=g
h=d
goto b
}
p=g
q=ac
r=d
M:ax= *_i32(a,uint32(l0))
e=Fn15409(m,q,ax,c,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if e==0{am=r
goto i
}
if p!=0{goto N
}
if c==0{goto m
}
*_i32(a,uint32(c)+12)=e
m:if R!=0{goto O
}
P:if r!=0{goto Q
}
F=e
R:ad= *_i32(a,uint32(q)+24)
if ad!=0{p=e
q=ad
r=F
goto M
}
k=e
h=F
goto b
C:l=1
goto e
D:l=0
goto e
F:l=0
goto e
G:n=1
goto f
H:n=0
goto f
J:n=0
goto f
K:au= *_i32(a,uint32(b)+36)
C= *_i32(a,uint32(au)+8)
Y=8968157
if C==Y{goto S
}
if C==0{goto T
}
D=C
E=Y
U:Z=int32(*_u8(a,uint32(D)))
av=int32(*_u8(a,uint32(E)))
if Z!=av{goto V
}
aa=1
if Z!=0{D=D+aa
E=E+aa
goto U
}
o=1
g:if o==0{goto c
}
goto L
S:o=1
goto g
T:o=0
goto g
V:o=0
goto g
a:return 0
N: *_i32(a,uint32(e)+28)=p
*_i32(a,uint32(p)+24)=e
goto m
O:Fn16119(m,l0,q,e,l3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto P
Q:F=r
goto R
r: *_i32(a,uint32(f)+28)=g
*_i32(a,uint32(g)+24)=f
goto j
s:Fn16119(m,l0,b,f,l3)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto t
u:G=d
goto v
w:ae= *_i32(a,uint32(b)+12)
if ae!=0{goto B
}
goto x
z: *_i32(a,uint32(i)+16)=ag
goto A
}
func Fn17510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,ef,eg,eh,ei,ej,b5,b6,ek,d,el,em,en,eo,aX,aY int32
var ep,eq,aD,er,es,et,eu,an,aZ,ev,ew,ex,ey,ez,eA,aa int32
var eB,eC,eD,b7,b8,eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO int32
var eP,eQ,b9,eR,eS,eT,eU,ca,eV,eW,eX,eY,eZ,ao,e0,e1 int32
var a0,a1,e2,e3,a2,a3,e4,e5,cb,e6,cc,e7,e8,ap,a4,e9 int32
var fa,fb,cd,fc,ce,a5,fd,aq,fe,ff,fg,fh,fi,fj,fk,K int32
var aE,fl,fm,fn,fo,ab,fp,fq,fr,fs,cf,ft,fu,fv,fw,fx int32
var fy,fz,fA,fB,fC,fD,a6,fE,fF,fG,fH,fI,a7,fJ,fK,fL int32
var a8,a9,fM,ba,fN,fO,fP,fQ,ac,ad,fR,fS,fT,bb,fU,cg int32
var fV,ch,fW,u,fX,fY,L,fZ,f0,f1,f2,N,f3,c,f4,f5 int32
var bc,bd,f6,f7,q,f8,aF,f9,ga,be,bf,bg,ci,gb,bh,gc int32
var gd,ge,gf,gg,gh,aG,gi,gj,cj,ck,bi,H,gk,aH,gl,O int32
var gm,P,gn,gp,cl,ae,gq,gr,gs,gt,gu,gv,gw,gx,gy,gz int32
var gA,h,gB,gC,cm,bj,cn,co,gD,bk,gE,gF,gG,gH,gI,gJ int32
var gK,cp,gL,gM,gN,gO,gP,gQ,cq,gR,gS,I,gT,gU,gV,gW int32
var ar,gX,gY,gZ,g0,g1,Q,g2,g3,cr,cs,g4,g5,g6,g7,g8 int32
var g9,ha,hb,hc,hd,he,hf,hg,hh,hi,ct,hj,hk,cu,cv,hl int32
var v,w,hm,hn,ho,af,hp,hq,bl,bm,hr,hs,x,ht,hu,hv int32
var cw,hw,hx,hy,hz,hA,hB,hC,hD,bn,hE,hF,hG,cx,hH,hI int32
var hJ,hK,hL,cy,hM,hN,hO,hP,hQ,hR,cz,hS,hT,hU,cA,hV int32
var hW,cB,cC,hX,hY,hZ,h0,h1,h2,h3,h4,as,h5,cD,cE,h6 int32
var h7,h8,h9,ia,ib,ic,y,id,ie,ig,bo,ih,ii,ij,cF,bp int32
var ik,bq,il,im,in,io,cG,cH,cI,ip,iq,cJ,cK,ir,cL,br int32
var is,it,bs,cM,iu,aI,iv,iw,ix,iy,iz,iA,cN,iB,iC,cO int32
var iD,iE,bt,iF,at,cP,R,S,T,iG,iH,iI,iJ,bu,cQ,cR int32
var iK,iL,iM,bv,iN,cS,iO,iP,iQ,bw,iR,bx,by,U,V,W int32
var X,iS,iT,iU,iV,iW,iX,cT,iY,z,iZ,i0,i1,b,i2,i3 int32
var bz,bA,i4,i5,g,i6,i7,i8,bB,bC,cU,bD,cV,i9,bE,ja int32
var jb,aJ,jc,jd,je,cW,cX,aK,jf,jg,jh,bF,cY,cZ,ji,jj int32
var aL,jk,jl,jm,jn,jo,c0,jp,ag,jq,jr,js,jt,ju,jv,jw int32
var jx,jy,c1,jz,jA,jB,c2,c3,jC,jD,jE,jF,jG,jH,jI,jJ int32
var c4,jK,jL,jM,c5,au,c6,c7,jN,jO,ah,jP,jQ,jR,jS,jT int32
var jU,c8,jV,aM,jW,jX,c9,bG,da,db,jY,bH,jZ,j0,j1,dc int32
var j2,j3,j4,j5,bI,j6,o,j7,j8,j9,dd,ka,kb,kc,aN,bJ int32
var kd,de,ke,kf,kg,df,kh,aO,ki,kj,kk,kl,km,dg,kn,ko int32
var kp,kq,kr,dh,ks,kt,di,ku,aP,kv,av,kw,E,kx,ky,kz int32
var aw,kA,kB,kC,kD,kE,ax,kF,kG,dj,dk,kH,kI,kJ,kK,kL int32
var dl,kM,kN,kO,kP,dm,kQ,kR,kS,kT,dn,do,kU,kV,bK,bL int32
var kW,kX,k,kY,kZ,k0,dp,k1,k2,k3,k4,k5,dq,k6,k7,k8 int32
var k9,dr,la,lb,lc,ld,le,lf,ds,lg,lh,li,lj,p,lk,ll int32
var lm,dt,ln,lo,lp,aQ,bM,lq,lr,ls,lt,lu,du,lv,dv,dw int32
var J,lw,lx,ly,dx,lz,lA,lB,lC,lD,lE,dy,dz,lF,lG,lH int32
var lI,lJ,ay,lK,dA,lL,lM,dB,lN,i,lO,lP,lQ,bN,lR,F int32
var lS,lT,dC,bO,lU,bP,lV,lW,lX,lY,lZ,dD,l2,l3,l4,l5 int32
var dE,l6,aR,l7,l8,l9,ma,mb,mc,md,dF,me,mf,mg,mh,dG int32
var mi,dH,l,n,mj,mk,ml,Y,aS,aT,mm,mn,mo,mp,mq,mr int32
var bQ,ms,A,mt,mu,mv,f,aU,mw,mx,bR,bS,my,mz,G,dI int32
var mA,mB,mC,mD,dJ,mE,mF,mG,dK,mH,mI,mJ,r,mK,dL,mL int32
var bT,mM,mN,mO,mP,dM,mQ,mR,B,mS,mT,bU,bV,mU,mV,C int32
var mW,mX,mY,mZ,m0,m1,m2,m3,m4,m5,m6,m7,m8,m9,dN,na int32
var nb,nc,s,nd,ne,nf,dO,ng,dP,nh,ni,az,bW,nj,nk,nl int32
var dQ,ai,D,nm,nn,no,np,nq,nr,ns,aA,nt,nu,nv,nw,dR int32
var nx,ny,nz,nA,nB,nC,nD,nE,nF,dS,nG,nH,bX,nI,aj,ak int32
var al,nJ,nK,nL,nM,dT,bY,dU,nN,nO,dV,nP,bZ,dW,dX,b0 int32
var dY,nQ,b1,nR,nS,nT,nU,nV,nW,nX,dZ,nY,nZ,n0,n1,n2 int32
var d0,n3,n4,d1,n5,n6,b2,aV,n7,n8,n9,oa,ob,oc,od,aB int32
var oe,of,t,og,oh,oi,d2,oj,ok,ol,aC,d3,b3,om,d4,on int32
var oo,aW,op,oq,or,j,b4,d5,d6,d7,os,ot,ou,d8,ov,ow int32
var ox,d9,oy,Z,am,oz int32
var ea,oA,oB,eb,oC,oD,ec,oE,oF,ed,oG,oH,ee,oI,oJ int64
_,_,_,_=ex,hQ,kB,le
e=0
ef=m.G0
eg=m.G4
if ef-eg<65536{goto ar
}
eh=m.G0
m.G0=eh-32
ei= *_i32(a,uint32(l0)+8)
switch ei{case 0:goto as
case 1:goto at
default:Z=e
case 5:goto au
}
l:am=Z
r:oz=m.G0
m.G0=oz+32
return am
ar:base.Wasm_trap_unreachable()
for{}
Y:fZ=Fn18588(m,L,9174540)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if fZ==0{goto av
}
aw:N=0
f3=m.G0
c=f3-80
m.G0=c
switch l1{case 0:goto ax
case 1:goto ay
default:}
Fn17928(m)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
Fn17929(m,9129355,346,8924602)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
bt=0
Fn17930(m,46,125,bt,bt)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
z=bt
d:m.G0=c+80
am=z
goto r
as:fX= *_i32(a,uint32(l0)+4)
fY= *_i32(a,uint32(fX)+20)
L=fY
goto Y
au:ek=m.G0
d=ek-352
m.G0=d
switch l1{case 0:goto az
case 1:goto aA
default:}
Fn17928(m)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
Fn17929(m,9126415,164,8924557)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
bb=0
Fn17930(m,46,125,bb,bb)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
u=bb
e:m.G0=d+352
am=u
goto r
at:ej= *_i32(a,uint32(l0)+4)
b5= *_i32(a,uint32(ej)+20)
if b5==0{Z=e
goto l
}
b6= *_i32(a,uint32(b5)+64)
if b6!=0{L=b6
goto Y
}
Z=e
goto l
D:ch=0
Fn18028(m,ch)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
u=ch
goto e
s:cg=0
Fn17140(m,cg)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
u=cg
goto e
az: *_i32(a,uint32(d)+340)=0
eT=Fn17499(m,l0,d+348,d+344)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
if eT==0{goto aB
}
eW= *_i32(a,uint32(l0)+8)
if eW==5{goto aC
}
ao=0
aD:if ao==0{goto s
}
e0= *_i32(a,uint32(l0)+8)
switch e0{case 0:a0=l0
a1=24
goto E
case 1:goto aE
default:a2=0
case 5:goto aF
}
aG:if a2==0{goto s
}
a3= *_i32(a,uint32(a2)+64)
if a3==0{goto s
}
e4=Fn18558(m,a3)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if e4==0{goto s
}
cb=d+340
if cb!=0{goto aH
}
aI:cc= *_i32(a,uint32(d)+340)
if cc!=0{goto aJ
}
aK:ap=d+32
*_i32(a,uint32(ap)+16)= -1
*_i32(a,uint32(ap)+12)=256
*_i32(a,uint32(ap)+8)=d+80
*_i32(a,uint32(ap)+4)=5
*_i32(a,uint32(ap))=8860050
a4=d+12
*_i32(a,uint32(a4)+16)=0
ea=0
*_i64(a,uint32(a4)+8)=ea
*_i64(a,uint32(a4))=ea
e9= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+68)=e9
oA= *_i64(a,uint32(d)+20)
*_i64(a,uint32(d)+60)=oA
oB= *_i64(a,uint32(d)+12)
*_i64(a,uint32(d)+52)=oB
fa=Fn18593(m,a3,d+32)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if fa==0{goto s
}
cd=d+32
if cd==0{goto aL
}
fc= *_i32(a,uint32(cd)+16)
ce=base.B2i32(fc!= -1)
aM:if ce!=0{goto aN
}
fh=Fn19055(m,1496)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
fj=Fn17141(m,ao,fh,-1,0)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
if fj==0{u=0
goto e
}
K=e
Z:aE=0
fl= *_i32(a,uint32(l0)+8)
if fl==5{goto aO
}
ab=aE
aP:if ab==0{ac=aE
ad=K
goto t
}
fp=Fn18078(m,ab)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
fr= *_i32(a,uint32(d)+348)
*_i32(a,uint32(fr))=fp
if ab==0{goto aQ
}
fs= *_i32(a,uint32(ab))
cf=fs
aR:ft=Fn18073(m,cf)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
fv= *_i32(a,uint32(d)+344)
fw= *_i32(a,uint32(fv))
Fn17014(m,fw)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
fy= *_i32(a,uint32(d)+344)
fz= *_i32(a,uint32(fy)+4)
Fn17124(m,fz)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
fB=Fn19055(m,ft)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
fD= *_i32(a,uint32(d)+344)
*_i32(a,uint32(fD))=fB
a6=Fn17099(m,24126376)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
fF= *_i32(a,uint32(d)+344)
*_i32(a,uint32(fF)+4)=a6
if a6==0{ac=aE
ad=K
goto t
}
fG=Fn18066(m,ab,a6)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
fI= *_i32(a,uint32(d)+344)
a7= *_i32(a,uint32(fI)+4)
if fG<=0{goto aS
}
a8=1
a9= *_i32(a,uint32(a7))
switch a9-a8{case 0,4:ba=a9
goto aa
default:}
fM= *_i32(a,uint32(a7)+4)
if fM!=0{ba=a9
goto aa
}
ba=0
aa:if ba!=0{ac=a8
ad=K
goto t
}
fN= *_i32(a,uint32(d)+344)
fO= *_i32(a,uint32(fN)+4)
Fn17124(m,fO)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
fQ= *_i32(a,uint32(d)+344)
*_i32(a,uint32(fQ)+4)=0
ac=a8
ad=K
t:Fn17140(m,ad)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
u=ac
goto e
aA:el=Fn17499(m,l0,d+32,d+12)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
if el==0{goto D
}
en= *_i32(a,uint32(l0)+8)
switch en{case 0:aX=l0
aY=24
goto F
case 1:goto aT
default:aD=0
case 5:goto aU
}
aV:if aD==0{goto D
}
er= *_i32(a,uint32(l0)+8)
if er==5{goto aW
}
an=0
aX:if an==0{goto D
}
aZ=0
ev= *_i32(a,uint32(d)+12)
ew= *_i32(a,uint32(ev))
ex=Fn19064(m,d+80,50,ew,aZ)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
ez= *_i32(a,uint32(aD)+4)
eA= *_i32(a,uint32(aD)+8)
aa=Fn18049(m,ez,d+80,eA)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if aa==0{goto aY
}
if aa==0{goto aZ
}
eD= *_i32(a,uint32(aa)+16)
b7=eD&983047
a0:if b7!=65538{goto G
}
b8=0
eE=Fn18041(m,an,aa,b8,b8)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if eE==0{goto G
}
eG= *_i32(a,uint32(d)+12)
eH= *_i32(a,uint32(eG)+4)
eI=Fn18068(m,an,eH)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if eI<=0{goto G
}
eK=Fn18078(m,an)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
eM= *_i32(a,uint32(d)+32)
eN= *_i32(a,uint32(eM))
if eK==eN{goto a1
}
Fn17928(m)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
Fn17929(m,9126415,54,8473452)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
b9=0
Fn17930(m,46,118,b9,b9)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
G:Fn18028(m,aa)
a=m.M
eS=m.ExcPending
if eS==0{u=aZ
goto e
}
a:return 0
F:ep= *_i32(a,uint32(aX)+4)
eq= *_i32(a,uint32(ep+aY))
aD=eq
goto aV
aU:eo= *_i32(a,uint32(l0)+4)
aX=eo
aY=36
goto F
aT:aX=l0
aY=20
goto F
aW:es= *_i32(a,uint32(l0)+4)
et= *_i32(a,uint32(es)+4)
eu= *_i32(a,uint32(et)+40)
an=eu
goto aX
aY:Fn18028(m,0)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
u=aZ
goto e
aZ:b7=0
goto a0
a1:Fn18028(m,aa)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
u=1
goto e
aB:ca=0
Fn17140(m,ca)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
u=ca
goto e
aC:eX= *_i32(a,uint32(l0)+4)
eY= *_i32(a,uint32(eX)+4)
eZ= *_i32(a,uint32(eY)+16)
ao=eZ
goto aD
E:e2= *_i32(a,uint32(a0)+4)
e3= *_i32(a,uint32(e2+a1))
a2=e3
goto aG
aF:e1= *_i32(a,uint32(l0)+4)
a0=e1
a1=36
goto E
aE:a0=l0
a1=20
goto E
aH:e6= *_i32(a,uint32(ao))
*_i32(a,uint32(cb))=e6
goto aI
aJ:e7=Fn19065(m,cc)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if e7!=0{K=e
goto Z
}
goto aK
aL:ce=0
goto aM
aN: *_i32(a,uint32(d)+12)=d+80
a5=0
fd= *_i32(a,uint32(d)+48)
aq=Fn17138(m,a5,d+12,fd)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
if aq==0{ac=a5
ad=aq
goto t
}
ff=Fn17146(m,ao,aq)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if ff!=0{K=aq
goto Z
}
ac=a5
ad=aq
goto t
aO:fm= *_i32(a,uint32(l0)+4)
fn= *_i32(a,uint32(fm)+4)
fo= *_i32(a,uint32(fn)+40)
ab=fo
goto aP
aQ:cf=0
goto aR
aS:Fn17124(m,a7)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
fK= *_i32(a,uint32(d)+344)
*_i32(a,uint32(fK)+4)=0
Fn17140(m,K)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
u=aE
goto e
a2:iZ=Fn18588(m,L,9323131)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
if iZ!=0{goto a3
}
mt=Fn18588(m,L,9328761)
a=m.M
mu=m.ExcPending
if mu!=0{goto a
}
if mt!=0{goto a4
}
b4=1
d5= *_i32(a,uint32(L)+8)
if d5==0{Z=b4
goto l
}
d6= *_i32(a,uint32(d5)+92)
if d6==0{Z=b4
goto l
}
d7=m.T0[d6].(func(*base.Module,int32,int32,int32,int32)int32)(m,L,7,l1,l0)
a=m.M
os=m.ExcPending
if os!=0{goto a
}
if d7== -2{goto a5
}
if 0<d7{Z=b4
goto l
}
Fn17928(m)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
Fn17929(m,9120591,156,8785797)
a=m.M
ox=m.ExcPending
if ox!=0{goto a
}
d9=0
Fn17930(m,46,111,d9,d9)
a=m.M
oy=m.ExcPending
if oy!=0{goto a
}
Z=0
goto l
av:f1=Fn18588(m,L,9276512)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
if f1==0{goto a2
}
goto aw
ab:Fn17928(m)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
Fn17929(m,9129355,184,8473490)
a=m.M
iX=m.ExcPending
if iX!=0{goto a
}
cT=0
Fn17930(m,46,188,cT,cT)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
z=aF
goto d
h:Fn17052(m,U)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
Fn17307(m,W)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
Fn18829(m,X,9129355,76)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
Fn18570(m,V)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
goto ab
H:U=bx
V=e
W=by
X=0
goto h
x:bx=e
by=0
goto H
ac:U=H
V=ae
W=O
X=P
goto h
ad:Fn17928(m)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
Fn17929(m,9129355,190,8473490)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
bw=0
Fn17930(m,46,189,bw,bw)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
z=bw
goto d
ae:cR=Fn17979(m,q,bu,cQ)
a=m.M
iK=m.ExcPending
if iK!=0{goto a
}
Fn17140(m,I)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
Fn18028(m,Q)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
bv=0
iN=base.B2i32(cR<=bv)
if cR<=bv{goto a6
}
cS=bv
a7:Fn18829(m,cS,9129355,163)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
if iN==0{z=1
goto d
}
goto ad
i:iG= *_i32(a,uint32(c)+64)
Fn18829(m,iG,9129355,330)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
Fn17140(m,T)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
Fn18829(m,S,9129355,332)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
z=R
goto d
u:cP=0
R=cP
S=at
T=cP
goto i
m:at=0
goto u
ax:af=0
*_i32(a,uint32(c)+64)=af
hp= *_i32(a,uint32(l0)+8)
switch hp{case 0:bl=l0
bm=24
goto I
case 1:goto a8
default:x=af
case 5:goto a9
}
ba:if x==0{z=af
goto d
}
ht= *_i32(a,uint32(x)+64)
hu=Fn17504(m,l0,c,c+72)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
if hu==0{at=N
goto u
}
cw=c+76
hw= *_i32(a,uint32(c))
if cw!=0{goto bb
}
bc:hy= *_i32(a,uint32(c)+76)
hz=Fn19055(m,0)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
if hy==hz{goto bd
}
be:cz=Fn18636(m,x,920,2048,4102,-2,0)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
if cz<=0{goto bf
}
hT=Fn18636(m,x,920,2048,4104,0,c+60)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
if hT<=0{goto m
}
cA=0
switch cz-1{case 0:goto bg
case 1:goto af
default:R=af
S=N
T=cA
goto i
}
ay:f4= *_i32(a,uint32(l0)+8)
switch f4{case 0:bc=l0
bd=24
goto J
case 1:goto bh
default:q=0
case 5:goto bi
}
bj:if q==0{goto bk
}
f8= *_i32(a,uint32(q)+68)
if f8==0{goto bl
}
bm:h=0
*_i32(a,uint32(c)+60)=h
*_i32(a,uint32(c)+56)=h
gB=Fn17503(m,l0,c+76,c+72)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
if gB==0{v=h
w=h
goto f
}
cm=c- -64
bj=c+56
cn=c+60
co= *_i32(a,uint32(c)+76)
if cm!=0{goto bn
}
bo:if bj==0{goto K
}
bk= *_i32(a,uint32(co)+4)
if bk==0{goto bp
}
gE= *_i32(a,uint32(bk))
*_i32(a,uint32(bj))=gE
if cn==0{goto K
}
gF= *_i32(a,uint32(bk)+4)
*_i32(a,uint32(cn))=gF
K:gG= *_i32(a,uint32(c)+64)
gH=Fn19065(m,gG)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
if gH!=245{goto bq
}
gM=Fn17975(m,q)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
if gM<=0{v=h
w=h
goto f
}
gO=Fn17977(m,q,24236220)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
if gO<=0{v=h
w=h
goto f
}
gQ= *_i32(a,uint32(c)+56)
if gQ!=16{v=h
w=h
goto f
}
cq= *_i32(a,uint32(c)+60)
gR= *_i32(a,uint32(cq)+8)
*_i32(a,uint32(c)+68)=gR
gS= *_i32(a,uint32(cq))
I=Fn17138(m,0,c+68,gS)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
if I==0{goto br
}
gU= *_i32(a,uint32(l0)+8)
if gU==1{goto bs
}
ar=0
bt:if ar==0{v=I
w=h
goto f
}
gX= *_i32(a,uint32(I))
gY=Fn19064(m,c,50,gX,0)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
if gY<=0{v=I
w=h
goto f
}
g0= *_i32(a,uint32(q)+4)
g1= *_i32(a,uint32(q)+8)
Q=Fn18049(m,g0,c,g1)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
if Q==0{v=I
w=h
goto f
}
if Q==0{goto bu
}
g3= *_i32(a,uint32(Q)+16)
cr=g3&983047
bv:if cr!=65538{goto v
}
cs=0
g4=Fn18041(m,ar,Q,cs,cs)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
if g4==0{goto v
}
g6= *_i32(a,uint32(I)+4)
g7=Fn18068(m,ar,g6)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
if g7<=0{goto v
}
g9=Fn18078(m,ar)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
hb=Fn17978(m,q,g9)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
if hb<=0{goto v
}
hd=Fn18073(m,Q)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
hf=Fn19055(m,hd)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
hh=Fn17976(m,q,hf)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
if hh<=0{goto v
}
ct= *_i32(a,uint32(c)+72)
if ct==0{goto bw
}
hj= *_i32(a,uint32(c)+72)
hk= *_i32(a,uint32(hj)+8)
cu= *_i32(a,uint32(ct))
cv=Fn18843(m,hk,cu,9129355,150)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
if cv!=0{bu=cv
cQ=cu
goto ae
}
v:v=I
w=Q
f:Fn17140(m,v)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
Fn18028(m,w)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
Fn18829(m,0,9129355,163)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
goto ad
J:f6= *_i32(a,uint32(bc)+4)
f7= *_i32(a,uint32(f6+bd))
q=f7
goto bj
bi:f5= *_i32(a,uint32(l0)+4)
bc=f5
bd=36
goto J
bh:bc=l0
bd=20
goto J
bk:z=0
goto d
bl:aF=0
f9=Fn17504(m,l0,c- -64,c+60)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
if f9==0{z=aF
goto d
}
be= *_i32(a,uint32(c)+64)
if be==0{z=aF
goto d
}
bf= *_i32(a,uint32(c)+60)
if bf==0{z=aF
goto d
}
bg=c+76
ci=c+72
if c!=0{goto bx
}
by:if bg==0{goto L
}
bh= *_i32(a,uint32(be)+4)
if bh==0{goto bz
}
gc= *_i32(a,uint32(bh))
*_i32(a,uint32(bg))=gc
if ci==0{goto L
}
gd= *_i32(a,uint32(bh)+4)
*_i32(a,uint32(ci))=gd
L:ge= *_i32(a,uint32(c))
gf=Fn19065(m,ge)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if gf!=920{goto x
}
gh= *_i32(a,uint32(c)+76)
switch gh+1{case 0,6:goto bA
default:U=e
V=e
W=0
X=e
goto h
}
bx:gb= *_i32(a,uint32(be))
*_i32(a,uint32(c))=gb
goto by
bz: *_i32(a,uint32(bg))= -1
goto L
bA:aG= *_i32(a,uint32(q)+64)
if aG==0{goto x
}
gi=Fn18588(m,aG,9174540)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
if gi==0{goto x
}
cj= *_i32(a,uint32(bf))
ck= *_i32(a,uint32(bf)+8)
*_i32(a,uint32(c)+68)=ck
if ck==0{goto x
}
bi=0
if cj==bi{U=e
V=e
W=bi
X=e
goto h
}
H=Fn17110(m,c+68,cj)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
if H==0{U=e
V=e
W=bi
X=e
goto h
}
aH=Fn18600(m,aG)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
O=Fn17003(m,H,0)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
if O==0{goto bB
}
P=Fn18826(m,aH,9129355,60)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
if P==0{goto bC
}
if aH<0{goto bD
}
gp=Fn17320(m,O,P,aH,0,1)
a=m.M
cl=gp
bE:if cl<0{goto bF
}
ae=Fn18566(m)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
if ae==0{goto bG
}
gr=Fn18559(m,ae,aG)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
if gr==0{goto ac
}
gt=Fn18595(m,ae,P,aH)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if gt<=0{goto ac
}
gv=Fn18399(m,q,ae)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
Fn17052(m,H)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
Fn17307(m,O)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
Fn18829(m,P,9129355,76)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
Fn18570(m,ae)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
if gv<=0{goto ab
}
goto bm
bB:bx=H
by=0
goto H
bC:bx=H
by=O
goto H
bD:cl= -1
goto bE
bF:U=H
V=e
W=O
X=P
goto h
bG:U=H
V=e
W=O
X=P
goto h
bn:gD= *_i32(a,uint32(co))
*_i32(a,uint32(cm))=gD
goto bo
bp: *_i32(a,uint32(bj))= -1
goto K
bq:Fn17928(m)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
Fn17929(m,9129355,107,8702440)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
cp=0
Fn17930(m,46,186,cp,cp)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
v=h
w=h
goto f
br:v=0
w=h
goto f
bs:gV= *_i32(a,uint32(l0)+4)
gW= *_i32(a,uint32(gV)+24)
ar=gW
goto bt
bu:cr=0
goto bv
bw:bu=0
cQ=h
goto ae
I:hr= *_i32(a,uint32(bl)+4)
hs= *_i32(a,uint32(hr+bm))
x=hs
goto ba
a9:hq= *_i32(a,uint32(l0)+4)
bl=hq
bm=36
goto I
a8:bl=l0
bm=20
goto I
bb:hx= *_i32(a,uint32(hw))
*_i32(a,uint32(cw))=hx
goto bc
bd: *_i32(a,uint32(c)+68)=0
hB=Fn18601(m,ht,9137268,c+68)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
if hB==0{at=N
goto u
}
hD= *_i32(a,uint32(c)+68)
bn=Fn17002(m,hD,0)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
hF= *_i32(a,uint32(c)+68)
Fn17307(m,hF)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
if bn==0{at=N
goto u
}
cx=Fn17111(m,bn,c- -64)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
Fn17052(m,bn)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
if cx<=0{at=N
goto u
}
hJ= *_i32(a,uint32(c)+72)
hK= *_i32(a,uint32(c)+64)
Fn17053(m,hJ,hK,cx)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
cy= *_i32(a,uint32(c)+72)
hM= *_i32(a,uint32(cy)+12)
*_i32(a,uint32(cy)+12)=0|hM&-16|8
*_i32(a,uint32(c)+64)=0
hN= *_i32(a,uint32(c))
hO=Fn19055(m,920)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
hQ=Fn17141(m,hN,hO,-1,0)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
goto be
bf:R=af
S=N
T=0
goto i
af:cB= *_i32(a,uint32(c)+60)
if cB==0{goto bH
}
hZ= *_i32(a,uint32(cB))
if hZ!=64{R=af
S=N
T=cA
goto i
}
bI:h0=Fn17503(m,l0,c,c+68)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
if h0==0{goto m
}
h2= *_i32(a,uint32(l0)+8)
if h2==1{goto bJ
}
as=0
bK:if as==0{goto bL
}
h5= *_i32(a,uint32(as))
cD=h5
bM:cE=Fn18073(m,cD)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
h7=Fn19055(m,cE)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
h9=Fn17976(m,x,h7)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
if h9<=0{goto m
}
ib=Fn18078(m,as)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
y=Fn17099(m,24126696)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
if y==0{goto m
}
ie=Fn19055(m,cE)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
*_i32(a,uint32(y))=ie
bo=Fn17099(m,24126376)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
*_i32(a,uint32(y)+4)=bo
if bo==0{goto w
}
ii=Fn18066(m,as,bo)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
if ii<=0{goto w
}
cF= *_i32(a,uint32(y)+4)
bp= *_i32(a,uint32(cF))
switch bp-1{case 0,4:bq=bp
goto ag
default:}
ik= *_i32(a,uint32(cF)+4)
if ik!=0{bq=bp
goto ag
}
bq=0
ag:if bq==0{goto bN
}
bO:in=Fn17978(m,x,ib)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
if in<=0{goto w
}
cG=0
cH= *_i32(a,uint32(c)+68)
if cH==cG{goto bP
}
ip= *_i32(a,uint32(c)+68)
iq= *_i32(a,uint32(ip)+8)
cJ= *_i32(a,uint32(cH))
cK=Fn18843(m,iq,cJ,9129355,302)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
if cK==0{goto w
}
cL=cJ
br=cK
bQ:is=Fn17979(m,x,br,cL)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
if is<=0{R=cG
S=br
T=y
goto i
}
bs=0
*_i32(a,uint32(c)+64)=bs
cM=Fn17139(m,y,c- -64)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
if cM<=0{cO=bs
goto bR
}
aI=Fn17051(m)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
if aI==0{goto w
}
iw= *_i32(a,uint32(c)+64)
Fn17053(m,aI,iw,cM)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
*_i32(a,uint32(c)+64)=0
iy= *_i32(a,uint32(c))
iz=Fn19055(m,245)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
cN=Fn17141(m,iy,iz,16,aI)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
if cN!=0{R=cN
S=bs
T=y
goto i
}
Fn17052(m,aI)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
w:cO=0
bR:R=0
S=cO
T=y
goto i
bg:hV=Fn17975(m,x)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
if hV<=0{goto m
}
goto af
bH:cC=24236220
*_i32(a,uint32(c)+60)=cC
hX=Fn17977(m,x,cC)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
if hX<=0{goto m
}
goto bI
bJ:h3= *_i32(a,uint32(l0)+4)
h4= *_i32(a,uint32(h3)+24)
as=h4
goto bK
bL:cD=0
goto bM
bN:il= *_i32(a,uint32(y)+4)
Fn17124(m,il)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
*_i32(a,uint32(y)+4)=0
goto bO
bP:cI=0
cL=cI
br=cI
goto bQ
a6:cS=bu
goto a7
a3:i1=m.G0
b=i1-96
m.G0=b
switch l1{case 0:goto bS
case 1:goto bT
default:}
Fn17928(m)
a=m.M
mg=m.ExcPending
if mg!=0{goto a
}
Fn17929(m,9133366,398,8924579)
a=m.M
mh=m.ExcPending
if mh!=0{goto a
}
dG=0
Fn17930(m,46,125,dG,dG)
a=m.M
mi=m.ExcPending
if mi!=0{goto a
}
A=e
g:m.G0=b+96
am=A
goto r
y:Fn17928(m)
a=m.M
mq=m.ExcPending
if mq!=0{goto a
}
Fn17929(m,9133366,250,8473488)
a=m.M
mr=m.ExcPending
if mr!=0{goto a
}
bQ=0
Fn17930(m,46,189,bQ,bQ)
a=m.M
ms=m.ExcPending
if ms!=0{goto a
}
A=bQ
goto g
z:Fn18028(m,aT)
a=m.M
mm=m.ExcPending
if mm!=0{goto a
}
Fn17140(m,av)
a=m.M
mn=m.ExcPending
if mn!=0{goto a
}
mo= *_i32(a,uint32(b)+72)
Fn18829(m,mo,9133366,222)
a=m.M
mp=m.ExcPending
if mp!=0{goto a
}
if aS==0{A=1
goto g
}
goto y
j:aS=Y
aT=ax
goto z
c:mj= *_i32(a,uint32(b)+80)
Fn18829(m,mj,9133366,383)
a=m.M
mk=m.ExcPending
if mk!=0{goto a
}
Fn17140(m,l)
a=m.M
ml=m.ExcPending
if ml!=0{goto a
}
A=n
goto g
k:dH=0
l=dH
n=dH
goto c
bS:do=0
*_i32(a,uint32(b)+80)=do
kU= *_i32(a,uint32(l0)+8)
switch kU{case 0:bK=l0
bL=24
goto M
case 1:goto bU
default:k=do
case 5:goto bV
}
bW:if k==0{A=e
goto g
}
kY= *_i32(a,uint32(k)+64)
kZ=Fn17504(m,l0,b,b+88)
a=m.M
k0=m.ExcPending
if k0!=0{goto a
}
if kZ==0{goto bX
}
dp=b+92
k1= *_i32(a,uint32(b))
if dp!=0{goto bY
}
bZ:k3= *_i32(a,uint32(b)+92)
k4=Fn19055(m,0)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
if k3==k4{goto b0
}
b1:ds=Fn18636(m,k,408,2048,4100,-2,0)
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
if ds<=0{goto b2
}
lh=Fn18636(m,k,408,2048,4102,0,b+72)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
if lh<=0{goto k
}
lj=m.G0
p=lj-80
m.G0=p
if k!=0{goto b3
}
b4:Fn17928(m)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
Fn17929(m,9127468,26,8572996)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
dt=0
Fn17930(m,6,147,dt,dt)
a=m.M
ln=m.ExcPending
if ln!=0{goto a
}
J= -2
A:m.G0=p+80
if J<0{goto b5
}
if ds!=1{l=0
n=e
goto c
}
lw=Fn18010(m,k)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
if lw<=0{goto k
}
ly= *_i32(a,uint32(b)+72)
if ly==0{goto b6
}
b7:lB=Fn17503(m,l0,b,b+84)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
if lB==0{goto k
}
lD= *_i32(a,uint32(b)+72)
lE= *_i32(a,uint32(lD))
if J==1{goto b8
}
dy=J
b9:if J!=0{goto ca
}
dz=946
cb:lF=Fn19077(m,b+76,lE,dz)
a=m.M
lG=m.ExcPending
if lG!=0{goto a
}
if lF==0{goto k
}
lH= *_i32(a,uint32(l0)+8)
if lH==1{goto cc
}
ay=0
cd:if ay==0{goto ce
}
lK= *_i32(a,uint32(ay))
dA=lK
cf:lL=Fn18073(m,dA)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
dB=Fn18078(m,ay)
a=m.M
lN=m.ExcPending
if lN!=0{goto a
}
i=Fn17099(m,24126696)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
if i==0{goto k
}
lP=Fn19055(m,lL)
a=m.M
lQ=m.ExcPending
if lQ!=0{goto a
}
*_i32(a,uint32(i))=lP
bN=Fn17099(m,24126376)
a=m.M
lR=m.ExcPending
if lR!=0{goto a
}
*_i32(a,uint32(i)+4)=bN
F=0
if bN==F{l=i
n=F
goto c
}
lS=Fn18066(m,ay,bN)
a=m.M
lT=m.ExcPending
if lT!=0{goto a
}
if lS<=0{l=i
n=F
goto c
}
dC= *_i32(a,uint32(i)+4)
bO= *_i32(a,uint32(dC))
switch bO-1{case 0,4:bP=bO
goto ah
default:}
lU= *_i32(a,uint32(dC)+4)
if lU!=0{bP=bO
goto ah
}
bP=0
ah:if bP==0{goto cg
}
ch:lX=Fn18012(m,k,dB)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
if lX<=0{l=i
n=F
goto c
}
lZ= *_i32(a,uint32(b)+84)
dD=Fn17427(m,b+80,i,lZ,dB)
a=m.M
l2=m.ExcPending
if l2!=0{goto a
}
if dD<=0{l=i
n=F
goto c
}
l3= *_i32(a,uint32(b)+80)
l4=Fn18013(m,k,l3,dD)
a=m.M
l5=m.ExcPending
if l5!=0{goto a
}
if l4<=0{l=i
n=F
goto c
}
*_i32(a,uint32(b)+80)=0
dE=Fn17139(m,i,b+80)
a=m.M
l6=m.ExcPending
if l6!=0{goto a
}
if dE<=0{l=i
n=F
goto c
}
aR=Fn17051(m)
a=m.M
l7=m.ExcPending
if l7!=0{goto a
}
if aR==0{l=i
n=F
goto c
}
l8= *_i32(a,uint32(b)+80)
Fn17053(m,aR,l8,dE)
a=m.M
l9=m.ExcPending
if l9!=0{goto a
}
*_i32(a,uint32(b)+80)=0
ma= *_i32(a,uint32(b))
mb= *_i32(a,uint32(b)+76)
mc=Fn19055(m,mb)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
dF=Fn17141(m,ma,mc,16,aR)
a=m.M
me=m.ExcPending
if me!=0{goto a
}
if dF!=0{goto ci
}
Fn17052(m,aR)
a=m.M
mf=m.ExcPending
if mf!=0{goto a
}
l=i
n=F
goto c
bT:i2= *_i32(a,uint32(l0)+8)
switch i2{case 0:bz=l0
bA=24
goto N
case 1:goto cj
default:g=0
case 5:goto ck
}
cl:if g==0{goto cm
}
i6= *_i32(a,uint32(g)+68)
if i6!=0{goto ai
}
i7=Fn17504(m,l0,b+72,b+68)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
if i7==0{A=e
goto g
}
bB= *_i32(a,uint32(b)+72)
if bB==0{A=e
goto g
}
bC= *_i32(a,uint32(b)+68)
if bC==0{A=e
goto g
}
cU=b+84
bD=b+80
cV=b+76
if cU!=0{goto cn
}
co:if bD==0{goto O
}
bE= *_i32(a,uint32(bB)+4)
if bE==0{goto cp
}
ja= *_i32(a,uint32(bE))
*_i32(a,uint32(bD))=ja
if cV==0{goto O
}
jb= *_i32(a,uint32(bE)+4)
*_i32(a,uint32(cV))=jb
O:aJ=0
jc= *_i32(a,uint32(b)+84)
jd=Fn19065(m,jc)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
if jd!=408{ah=aJ
goto n
}
cW= *_i32(a,uint32(b)+80)
switch cW+1{case 0,6:goto cq
default:}
bF= *_i32(a,uint32(b)+76)
cY= *_i32(a,uint32(g)+4)
cZ= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+92)=0
switch cW-6{case 0:goto cr
default:case 10:goto cs
}
Fn17928(m)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
Fn17929(m,9133366,63,8781018)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
c4=0
Fn17930(m,46,187,c4,c4)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
Fn18570(m,0)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
P:Fn17928(m)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
Fn17929(m,9133366,244,8473488)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
c8=0
Fn17930(m,46,188,c8,c8)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
A=e
goto g
N:i4= *_i32(a,uint32(bz)+4)
i5= *_i32(a,uint32(i4+bA))
g=i5
goto cl
ck:i3= *_i32(a,uint32(l0)+4)
bz=i3
bA=36
goto N
cj:bz=l0
bA=20
goto N
cm:A=e
goto g
ai:aM=0
*_i32(a,uint32(b)+72)=aM
*_i32(a,uint32(b)+68)=aM
*_i32(a,uint32(b)+64)=aM
*_i32(a,uint32(b)+60)=aM
jW=Fn17503(m,l0,b+84,b+80)
a=m.M
jX=m.ExcPending
if jX!=0{goto a
}
if jW==0{goto y
}
c9=b+68
bG=b- -64
da=b+60
db= *_i32(a,uint32(b)+84)
if c9!=0{goto ct
}
cu:if bG==0{goto Q
}
bH= *_i32(a,uint32(db)+4)
if bH==0{goto cv
}
jZ= *_i32(a,uint32(bH))
*_i32(a,uint32(bG))=jZ
if da==0{goto Q
}
j0= *_i32(a,uint32(bH)+4)
*_i32(a,uint32(da))=j0
Q:j1= *_i32(a,uint32(b)+68)
dc=Fn19065(m,j1)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
if dc==0{goto o
}
j3=Fn19074(m,dc,b+88,b+92)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
if j3==0{goto o
}
j5= *_i32(a,uint32(b)+92)
switch j5-946{case 0:bI=0
goto aj
case 1:goto cw
default:}
o:Fn17928(m)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
Fn17929(m,9133366,181,8702438)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
dh=0
Fn17930(m,46,186,dh,dh)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
goto y
cn:i9= *_i32(a,uint32(bB))
*_i32(a,uint32(cU))=i9
goto co
cp: *_i32(a,uint32(bD))= -1
goto O
cx:jQ=Fn18399(m,g,au)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
Fn18570(m,au)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
if 0<jQ{goto ai
}
goto P
n:Fn18570(m,ah)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
goto P
ak:c6= *_i32(a,uint32(bC))
c7= *_i32(a,uint32(bC)+8)
if c7==0{goto al
}
if c6==0{goto al
}
jN=Fn18595(m,au,c7,c6)
a=m.M
jO=m.ExcPending
if jO!=0{goto a
}
if 0<jN{goto cx
}
al:ah=au
goto n
cq:cX= *_i32(a,uint32(g)+64)
if cX==0{ah=aJ
goto n
}
aK=Fn18566(m)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
if aK==0{ah=aJ
goto n
}
jg=Fn18559(m,aK,cX)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
if jg!=0{au=aK
goto ak
}
ah=aK
goto n
am:c5= *_i32(a,uint32(b)+92)
if c5==0{ah=aJ
goto n
}
au=c5
goto ak
cy:Fn17890(m,aL)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
goto am
cz:Fn18622(m,ag)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
goto am
an:jC= *_i32(a,uint32(b)+92)
Fn18570(m,jC)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
Fn18622(m,c3)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
Fn17890(m,c2)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
Fn18570(m,0)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
goto P
cr:ag=Fn18620(m,cY,9323131,cZ)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
if ag==0{goto R
}
jr=Fn18609(m,ag)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
if jr<=0{goto R
}
jt=Fn19064(m,b,50,bF,0)
a=m.M
ju=m.ExcPending
if ju!=0{goto a
}
if 0<jt{goto cA
}
cB:Fn17928(m)
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
Fn17929(m,9133366,54,8781018)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
c1=0
Fn17930(m,46,187,c1,c1)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
R:c2=0
c3=ag
goto an
cs:ji= *_i32(a,uint32(bF)+8)
*_i32(a,uint32(b))=ji
jj= *_i32(a,uint32(bF))
*_i32(a,uint32(b)+88)=jj
aL=Fn17903(m,b+92,9234060,0,9323131,132,cY,cZ)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
if aL!=0{goto cC
}
cD:c2=aL
c3=0
goto an
cC:jl=Fn17866(m,aL,b,b+88)
a=m.M
jm=m.ExcPending
if jm!=0{goto a
}
if jl!=0{goto cy
}
Fn17928(m)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
Fn17929(m,9133366,39,8781018)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
c0=0
Fn17930(m,46,187,c0,c0)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
goto cD
cE:jA=Fn18614(m,ag,b+92)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
if 0<jA{goto cz
}
goto R
cA:jv=Fn18089(m,ag,b)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
if 0<jv{goto cE
}
goto cB
ct:jY= *_i32(a,uint32(db))
*_i32(a,uint32(c9))=jY
goto cu
cv: *_i32(a,uint32(bG))= -1
goto Q
cF:kt= *_i32(a,uint32(b)+64)
if kt!=16{goto y
}
di= *_i32(a,uint32(b)+60)
ku= *_i32(a,uint32(di)+8)
*_i32(a,uint32(b)+76)=ku
aP=0
kv= *_i32(a,uint32(di))
av=Fn17138(m,aP,b+76,kv)
a=m.M
kw=m.ExcPending
if kw!=0{goto a
}
if av==0{goto cG
}
E=1
kx= *_i32(a,uint32(l0)+8)
if kx==E{goto cH
}
aw=0
cI:if aw==0{aS=E
aT=aP
goto z
}
kA= *_i32(a,uint32(av))
kB=Fn19064(m,b,50,kA,0)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
kD= *_i32(a,uint32(g)+4)
kE= *_i32(a,uint32(g)+8)
ax=Fn18049(m,kD,b,kE)
a=m.M
kF=m.ExcPending
if kF!=0{goto a
}
if ax==0{aS=E
aT=aP
goto z
}
if ax==0{goto cJ
}
kG= *_i32(a,uint32(ax)+16)
dj=kG&983047
cK:if dj!=65538{Y=E
goto j
}
dk=0
kH=Fn18041(m,aw,ax,dk,dk)
a=m.M
kI=m.ExcPending
if kI!=0{goto a
}
if kH==0{Y=E
goto j
}
kJ= *_i32(a,uint32(av)+4)
kK=Fn18068(m,aw,kJ)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
if kK<=0{Y=E
goto j
}
dl=Fn18078(m,aw)
a=m.M
kM=m.ExcPending
if kM!=0{goto a
}
kN=Fn18012(m,g,dl)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
if kN<=0{Y=E
goto j
}
kP= *_i32(a,uint32(b)+80)
dm=Fn17427(m,b+72,av,kP,dl)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
if dm<=0{Y=E
goto j
}
kR= *_i32(a,uint32(b)+72)
kS=Fn18013(m,g,kR,dm)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
if kS<=0{Y=E
goto j
}
dn=0
*_i32(a,uint32(b)+72)=dn
Y=dn
goto j
aj:j6=m.G0
o=j6-80
m.G0=o
*_i32(a,uint32(o)+76)=bI
if g!=0{goto cL
}
cM:Fn17928(m)
a=m.M
j8=m.ExcPending
if j8!=0{goto a
}
Fn17929(m,9127468,26,8572996)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
dd=0
Fn17930(m,6,147,dd,dd)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
cN:aO= -2
S:m.G0=o+80
if aO<=0{goto o
}
ki=Fn18010(m,g)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
if ki<=0{goto o
}
kk= *_i32(a,uint32(b)+88)
kl=Fn19057(m,kk)
a=m.M
km=m.ExcPending
if km!=0{goto a
}
dg=Fn18477(m,kl)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
if dg==0{goto o
}
ko=Fn18011(m,g,dg)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
if 0<ko{goto cF
}
goto o
cw:bI=1
goto aj
cO:kb= *_i32(a,uint32(g)+16)
if kb==0{goto cP
}
cQ:if uint32(bI-2)<4294967293{aO= -2
goto S
}
aN=o+32
*_i64(a,uint32(aN)+12)= -4294967292
*_i32(a,uint32(aN)+8)=o+76
*_i32(a,uint32(aN)+4)=1
*_i32(a,uint32(aN))=8969802
bJ=o+12
*_i32(a,uint32(bJ)+16)=0
eb=0
*_i64(a,uint32(bJ)+8)=eb
*_i64(a,uint32(bJ))=eb
kd= *_i32(a,uint32(o)+28)
*_i32(a,uint32(o)+68)=kd
oC= *_i64(a,uint32(o)+20)
*_i64(a,uint32(o)+60)=oC
oD= *_i64(a,uint32(o)+12)
*_i64(a,uint32(o)+52)=oD
de=Fn18632(m,g,o+32)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
if de!= -2{aO=de
goto S
}
Fn17928(m)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
Fn17929(m,9127468,65,8969208)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
df=0
Fn17930(m,6,147,df,df)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
goto cN
cL:j7=int32(*_u8(a,uint32(g)+1))
if j7&8!=0{goto cO
}
goto cM
cP:kc= *_i32(a,uint32(g)+60)
if kc!=408{aO= -1
goto S
}
goto cQ
cG:aS=1
aT=aP
goto z
cH:ky= *_i32(a,uint32(l0)+4)
kz= *_i32(a,uint32(ky)+24)
aw=kz
goto cI
cJ:dj=0
goto cK
M:kW= *_i32(a,uint32(bK)+4)
kX= *_i32(a,uint32(kW+bL))
k=kX
goto bW
bV:kV= *_i32(a,uint32(l0)+4)
bK=kV
bL=36
goto M
bU:bK=l0
bL=20
goto M
bX:l=0
n=e
goto c
bY:k2= *_i32(a,uint32(k1))
*_i32(a,uint32(dp))=k2
goto bZ
b0:dq=Fn18596(m,kY,b+80)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
if dq<=0{goto k
}
k7= *_i32(a,uint32(b)+88)
k8= *_i32(a,uint32(b)+80)
Fn17053(m,k7,k8,dq)
a=m.M
k9=m.ExcPending
if k9!=0{goto a
}
dr= *_i32(a,uint32(b)+88)
la= *_i32(a,uint32(dr)+12)
*_i32(a,uint32(dr)+12)=0|la&-16|8
*_i32(a,uint32(b)+80)=0
lb= *_i32(a,uint32(b))
lc=Fn19055(m,408)
a=m.M
ld=m.ExcPending
if ld!=0{goto a
}
le=Fn17141(m,lb,lc,-1,0)
a=m.M
lf=m.ExcPending
if lf!=0{goto a
}
goto b1
b2:l=0
n=e
goto c
cR:lo= *_i32(a,uint32(k)+16)
if lo!=0{goto ao
}
lp= *_i32(a,uint32(k)+60)
if lp==408{goto ao
}
J= -1
goto A
b3:lk=int32(*_u8(a,uint32(k)+1))
if lk&8!=0{goto cR
}
goto b4
ao:aQ=p+32
*_i64(a,uint32(aQ)+12)= -4294967292
*_i32(a,uint32(aQ)+8)=p+76
*_i32(a,uint32(aQ)+4)=1
*_i32(a,uint32(aQ))=8969802
bM=p+12
*_i32(a,uint32(bM)+16)=0
ec=0
*_i64(a,uint32(bM)+8)=ec
*_i64(a,uint32(bM))=ec
lq= *_i32(a,uint32(p)+28)
*_i32(a,uint32(p)+68)=lq
oE= *_i64(a,uint32(p)+20)
*_i64(a,uint32(p)+60)=oE
oF= *_i64(a,uint32(p)+12)
*_i64(a,uint32(p)+52)=oF
lr=Fn18633(m,k,p+32)
a=m.M
ls=m.ExcPending
if ls!=0{goto a
}
switch lr+2{case 0:goto cS
default:J= -1
goto A
case 3:}
dv= *_i32(a,uint32(p)+76)
if 1<uint32(dv){goto cT
}
dw=dv
cU:J=dw
goto A
cS:Fn17928(m)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
Fn17929(m,9127468,86,8969244)
a=m.M
lu=m.ExcPending
if lu!=0{goto a
}
du=0
Fn17930(m,6,147,du,du)
a=m.M
lv=m.ExcPending
if lv!=0{goto a
}
J= -2
goto A
cT:dw= -1
goto cU
b5:l=0
n=e
goto c
b6:dx=24236220
*_i32(a,uint32(b)+72)=dx
lz=Fn18011(m,k,dx)
a=m.M
lA=m.ExcPending
if lA!=0{goto a
}
if lz<=0{goto k
}
goto b7
b8:dy=947
goto b9
ca:dz=dy
goto cb
cc:lI= *_i32(a,uint32(l0)+4)
lJ= *_i32(a,uint32(lI)+24)
ay=lJ
goto cd
ce:dA=0
goto cf
cg:lV= *_i32(a,uint32(i)+4)
Fn17124(m,lV)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
*_i32(a,uint32(i)+4)=0
goto ch
ci:l=i
n=dF
goto c
a4:mv=m.G0
f=mv-32
m.G0=f
switch l1{case 0:goto cV
case 1:goto cW
default:}
Fn17928(m)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
Fn17929(m,9134415,198,8924623)
a=m.M
nH=m.ExcPending
if nH!=0{goto a
}
bX=0
Fn17930(m,46,125,bX,bX)
a=m.M
nI=m.ExcPending
if nI!=0{goto a
}
j=bX
b:m.G0=f+32
am=j
goto r
ap:bY= -1
dU=Fn17148(m,dT)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
if dU==0{goto p
}
nO= *_i32(a,uint32(r))
dV=Fn17148(m,nO)
a=m.M
nP=m.ExcPending
if nP!=0{goto a
}
if dV==0{goto p
}
bZ= *_i32(a,uint32(r)+8)
if bZ==0{goto cX
}
dX=f+24
b0=f+16
dY=f+20
if dX!=0{goto cY
}
cZ:if b0==0{goto T
}
b1= *_i32(a,uint32(bZ)+4)
if b1==0{goto c0
}
nR= *_i32(a,uint32(b1))
*_i32(a,uint32(b0))=nR
if dY==0{goto T
}
nS= *_i32(a,uint32(b1)+4)
*_i32(a,uint32(dY))=nS
T:nT= *_i32(a,uint32(f)+24)
nU=Fn19065(m,nT)
a=m.M
nV=m.ExcPending
if nV!=0{goto a
}
if nU!=935{goto c1
}
n0= *_i32(a,uint32(f)+16)
if n0!=4{goto c2
}
d1= *_i32(a,uint32(f)+20)
n5= *_i32(a,uint32(d1)+8)
n6= *_i32(a,uint32(d1))
b2=n5
aV=n6
c3:n7=Fn19386(m,G,4)
a=m.M
n8=m.ExcPending
if n8!=0{goto a
}
if n7<=0{goto p
}
n9=Fn19388(m,G,dV)
a=m.M
oa=m.ExcPending
if oa!=0{goto a
}
if n9<=0{goto p
}
ob=Fn19389(m,G,dU)
a=m.M
oc=m.ExcPending
if oc!=0{goto a
}
if ob<=0{goto p
}
if b2==0{goto c4
}
aB=Fn18843(m,b2,aV,9134415,103)
a=m.M
oe=m.ExcPending
if oe!=0{goto a
}
if aB==0{goto p
}
of=m.G0
t=of-80
m.G0=t
if G!=0{goto c5
}
c6:Fn17928(m)
a=m.M
oh=m.ExcPending
if oh!=0{goto a
}
Fn17929(m,9134176,1156,8799859)
a=m.M
oi=m.ExcPending
if oi!=0{goto a
}
d2=0
Fn17930(m,6,147,d2,d2)
a=m.M
oj=m.ExcPending
if oj!=0{goto a
}
aW= -2
U:m.G0=t+80
if 0<aW{goto c7
}
Fn18829(m,aB,9134415,109)
a=m.M
oq=m.ExcPending
if oq!=0{goto a
}
p:Fn19338(m,r)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
j=bY
goto b
q:Fn19338(m,aj)
a=m.M
nJ=m.ExcPending
if nJ!=0{goto a
}
nK= *_i32(a,uint32(f)+20)
Fn17052(m,nK)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
Fn17052(m,al)
a=m.M
nM=m.ExcPending
if nM!=0{goto a
}
j=ak
goto b
B:aj=0
ak=B
al=e
goto q
C:aj=D
ak=B
al=0
goto q
cV:B=0
*_i32(a,uint32(f)+20)=B
mS= *_i32(a,uint32(l0)+8)
switch mS{case 0:bU=l0
bV=24
goto V
case 1:goto c8
default:C=B
case 5:goto c9
}
da: *_i32(a,uint32(f)+12)=1
mW=Fn17514(m,l0,f+16)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
if mW<=0{j=B
goto b
}
if C==0{goto aq
}
mY=Fn19387(m,C,f+12)
a=m.M
mZ=m.ExcPending
if mZ!=0{goto a
}
if mY<=0{j=B
goto b
}
m0= *_i32(a,uint32(f)+12)
switch m0-1{case 0:goto aq
default:j=B
goto b
case 3:goto db
}
cW:aU=0
*_i32(a,uint32(f)+20)=aU
*_i32(a,uint32(f)+16)=aU
mw= *_i32(a,uint32(l0)+8)
switch mw{case 0:bR=l0
bS=24
goto W
case 1:goto dc
default:G=aU
case 5:goto dd
}
de:if G==0{j=aU
goto b
}
dI= -1
mA=Fn17514(m,l0,f+28)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
if mA==0{j=dI
goto b
}
mC= *_i32(a,uint32(f)+28)
mD= *_i32(a,uint32(mC))
dJ=Fn19065(m,mD)
a=m.M
mE=m.ExcPending
if mE!=0{goto a
}
if dJ==6{goto df
}
if dJ!=919{goto dg
}
mI= *_i32(a,uint32(f)+28)
mJ= *_i32(a,uint32(mI)+4)
r=Fn17040(m,24342748,mJ)
a=m.M
mK=m.ExcPending
if mK!=0{goto a
}
if r!=0{goto dh
}
di:Fn17928(m)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
Fn17929(m,9134415,69,8473505)
a=m.M
mP=m.ExcPending
if mP!=0{goto a
}
dM=0
Fn17930(m,46,191,dM,dM)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
Fn19338(m,0)
a=m.M
mR=m.ExcPending
if mR!=0{goto a
}
j= -1
goto b
W:my= *_i32(a,uint32(bR)+4)
mz= *_i32(a,uint32(my+bS))
G=mz
goto de
dd:mx= *_i32(a,uint32(l0)+4)
bR=mx
bS=36
goto W
dc:bR=l0
bS=20
goto W
df:j=1
goto b
dg:Fn17928(m)
a=m.M
mF=m.ExcPending
if mF!=0{goto a
}
Fn17929(m,9134415,62,8473505)
a=m.M
mG=m.ExcPending
if mG!=0{goto a
}
dK=0
Fn17930(m,46,192,dK,dK)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
j=dI
goto b
dh:dL= *_i32(a,uint32(r)+4)
if dL==0{goto dj
}
bT=Fn17149(m,dL)
a=m.M
mM=m.ExcPending
if mM!=0{goto a
}
*_i32(a,uint32(r)+12)=bT
if bT!=0{dT=bT
goto ap
}
Fn19338(m,r)
a=m.M
mN=m.ExcPending
if mN!=0{goto a
}
goto di
dj:mL= *_i32(a,uint32(r)+12)
dT=mL
goto ap
V:mU= *_i32(a,uint32(bU)+4)
mV= *_i32(a,uint32(mU+bV))
C=mV
goto da
c9:mT= *_i32(a,uint32(l0)+4)
bU=mT
bV=36
goto V
c8:bU=l0
bV=20
goto V
db:m6=Fn18628(m,C,9328761)
a=m.M
m7=m.ExcPending
if m7!=0{goto a
}
if m6==0{dN= -1
goto dk
}
m8=Fn18636(m,C,6,1536,4107,0,f+28)
a=m.M
m9=m.ExcPending
if m9!=0{goto a
}
dN=m8
dk:if dN<=0{goto B
}
na=Fn19390(m,C,f+24)
a=m.M
nb=m.ExcPending
if nb!=0{goto a
}
if na<=0{goto B
}
nc=m.G0
s=nc-80
m.G0=s
if C!=0{goto dl
}
dm:Fn17928(m)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
Fn17929(m,9134176,1189,8799892)
a=m.M
nf=m.ExcPending
if nf!=0{goto a
}
dO=0
Fn17930(m,6,147,dO,dO)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
ai= -2
X:m.G0=s+80
if ai<0{goto B
}
D=Fn17099(m,24342748)
a=m.M
nm=m.ExcPending
if nm!=0{goto a
}
if D==0{goto B
}
nn= *_i32(a,uint32(f)+28)
no=Fn17147(m,D,nn)
a=m.M
np=m.ExcPending
if np!=0{goto a
}
if no==0{goto C
}
nq= *_i32(a,uint32(f)+24)
nr=Fn17150(m,D+4,nq)
a=m.M
ns=m.ExcPending
if ns!=0{goto a
}
if nr==0{goto C
}
if ai!=0{goto dn
}
do:ny=Fn17060(m,D,24342748,f+20)
a=m.M
nz=m.ExcPending
if nz!=0{goto a
}
if ny==0{goto C
}
nA= *_i32(a,uint32(f)+16)
nB=Fn19055(m,919)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
nD= *_i32(a,uint32(f)+20)
nE=Fn17141(m,nA,nB,16,nD)
a=m.M
nF=m.ExcPending
if nF!=0{goto a
}
if nE==0{goto C
}
dS=0
*_i32(a,uint32(f)+20)=dS
aj=D
ak=1
al=dS
goto q
aq:m1= *_i32(a,uint32(f)+16)
m2=Fn19055(m,6)
a=m.M
m3=m.ExcPending
if m3!=0{goto a
}
m4=Fn17141(m,m1,m2,5,0)
a=m.M
m5=m.ExcPending
if m5!=0{goto a
}
j=m4
goto b
dp:dP= -1
nh=Fn18628(m,C,9328761)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
if nh==0{ai=dP
goto X
}
az=s+32
*_i32(a,uint32(az)+16)= -1
*_i32(a,uint32(az)+12)=0
*_i32(a,uint32(az)+8)=f+8
*_i32(a,uint32(az)+4)=7
*_i32(a,uint32(az))=8799925
bW=s+12
*_i32(a,uint32(bW)+16)=0
ed=0
*_i64(a,uint32(bW)+8)=ed
*_i64(a,uint32(bW))=ed
nj= *_i32(a,uint32(s)+28)
*_i32(a,uint32(s)+68)=nj
oG= *_i64(a,uint32(s)+20)
*_i64(a,uint32(s)+60)=oG
oH= *_i64(a,uint32(s)+12)
*_i64(a,uint32(s)+52)=oH
nk=Fn18630(m,C,s+32)
a=m.M
nl=m.ExcPending
if nl!=0{goto a
}
if nk==0{ai=dP
goto X
}
dQ= *_i32(a,uint32(s)+48)
ai=dQ|dQ>>31
goto X
dl:nd=int32(*_u8(a,uint32(C)+1))
if nd&6!=0{goto dp
}
goto dm
dn:aA=Fn17054(m,4)
a=m.M
nt=m.ExcPending
if nt!=0{goto a
}
if aA==0{goto dq
}
nu= *_i32(a,uint32(f)+8)
nv=Fn17049(m,aA,nu,ai)
a=m.M
nw=m.ExcPending
if nw!=0{goto a
}
if nv==0{aj=D
ak=B
al=aA
goto q
}
dR=Fn17142(m,935,4,aA)
a=m.M
nx=m.ExcPending
if nx!=0{goto a
}
*_i32(a,uint32(D)+8)=dR
if dR==0{aj=D
ak=B
al=aA
goto q
}
goto do
dq:aj=D
ak=B
al=0
goto q
cX:dW=0
b2=dW
aV=dW
goto c3
cY:nQ= *_i32(a,uint32(bZ))
*_i32(a,uint32(dX))=nQ
goto cZ
c0: *_i32(a,uint32(b0))= -1
goto T
c1:Fn17928(m)
a=m.M
nW=m.ExcPending
if nW!=0{goto a
}
Fn17929(m,9134415,84,8473505)
a=m.M
nX=m.ExcPending
if nX!=0{goto a
}
dZ=0
Fn17930(m,46,193,dZ,dZ)
a=m.M
nY=m.ExcPending
if nY!=0{goto a
}
Fn19338(m,r)
a=m.M
nZ=m.ExcPending
if nZ!=0{goto a
}
j=bY
goto b
c2:Fn17928(m)
a=m.M
n1=m.ExcPending
if n1!=0{goto a
}
Fn17929(m,9134415,88,8473505)
a=m.M
n2=m.ExcPending
if n2!=0{goto a
}
d0=0
Fn17930(m,46,190,d0,d0)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
Fn19338(m,r)
a=m.M
n4=m.ExcPending
if n4!=0{goto a
}
j=bY
goto b
c4:Fn19338(m,r)
a=m.M
od=m.ExcPending
if od!=0{goto a
}
j=1
goto b
dr:ok=Fn18628(m,G,9328761)
a=m.M
ol=m.ExcPending
if ol!=0{goto a
}
if ok==0{goto ds
}
aC=t+32
if aB|aV!=0{goto dt
}
d3=9844351
du: *_i32(a,uint32(aC)+16)= -1
*_i32(a,uint32(aC)+12)=aV
*_i32(a,uint32(aC)+8)=d3
*_i32(a,uint32(aC)+4)=5
*_i32(a,uint32(aC))=8799925
b3=t+12
*_i32(a,uint32(b3)+16)=0
ee=0
*_i64(a,uint32(b3)+8)=ee
*_i64(a,uint32(b3))=ee
om= *_i32(a,uint32(t)+28)
*_i32(a,uint32(t)+68)=om
oI= *_i64(a,uint32(t)+20)
*_i64(a,uint32(t)+60)=oI
oJ= *_i64(a,uint32(t)+12)
*_i64(a,uint32(t)+52)=oJ
d4=Fn18632(m,G,t+32)
a=m.M
on=m.ExcPending
if on!=0{goto a
}
if d4<=0{aW=d4
goto U
}
Fn18829(m,aB,9134176,1179)
a=m.M
oo=m.ExcPending
if oo!=0{goto a
}
aW=1
goto U
c5:og=int32(*_u8(a,uint32(G)+1))
if og&6!=0{goto dr
}
goto c6
ds:aW= -1
goto U
dt:d3=aB
goto du
c7:Fn19338(m,r)
a=m.M
op=m.ExcPending
if op!=0{goto a
}
j=1
goto b
a5:Fn17928(m)
a=m.M
ot=m.ExcPending
if ot!=0{goto a
}
Fn17929(m,9120591,152,8785797)
a=m.M
ou=m.ExcPending
if ou!=0{goto a
}
d8=0
Fn17930(m,46,125,d8,d8)
a=m.M
ov=m.ExcPending
if ov!=0{goto a
}
am=0
goto r
}
func Fn29686(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var dt,i1,bJ,i2,i3,du,dv,dw,i4,dx,dy,dz,dA,dB,dC,dD int32
var ay,i5,i6,i7,i8,i9,ja,jb,jc,jd,je,jf,T,dE,dF,az int32
var U,E,dG,dH,dI,dJ,dK,dL,bK,bL,bM,dM,dN,dO,dP,dQ int32
var aA,aB,bN,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3 int32
var d4,d5,d6,d7,d8,d9,jg,ea,jh,bO,ji,jj,jk,jl,eb,bP int32
var bQ,bR,bS,aC,aD,aE,aF,jm,ec,ed,aG,aH,ee,ef,bT,c int32
var d,v,b,e,w,q,r,s,x,aI,V,F,W,aJ,aK,aL int32
var bU,aM,eg,eh,X,bV,Y,jn,jo,jp,ei,aN,ej,ek,el,em int32
var en,eo,bW,ep,eq,er,es,et,eu,ev,bX,ew,ex,ey,ez,bY int32
var jq,eA,G,aO,eB,aP,eC,eD,eE,jr,bZ,js,Z,b0,eF,aQ int32
var b1,b2,b3,aR,b4,H,b5,b6,n,aS,jt,eG,ju,jv,eH,jw int32
var eI,jx,jy,eJ,eK,eL,eM,eN,eO,jz,jA,eP,eQ,jB,eR,jC int32
var jD,jE,jF,jG,eS,I,eT,eU,eV,aT,eW,eX,eY,eZ,jH,h int32
var jI,jJ,jK,e0,e1,b7,e2,e3,e4,aU,e5,aV,jL,e6,e7,e8 int32
var e9,aW,jM,fa,jN,jO,aX,jP,aa,jQ,jR,jS,jT,J,fb,jU int32
var jV,jW,fc,aY,jX,jY,fd,jZ,j0,j1,j2,fe,ff,fg,fh,fi int32
var fj,j3,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft,fu,fv,j4,fw int32
var fx,fy,fz,fA,fB,j5,fC,j6,j7,fD,j8,j9,ka,b8,kb,kc int32
var fE,kd,ke,kf,fF,fG,kg,kh,ki,fH,fI,kj,fJ,kk,kl,km int32
var kn,ko,fK,kp,kq,fL,b9,kr,ca,ks,kt,ku,kv,kw,kx,fM int32
var ky,aZ,kz,fN,fO,fP,ab,fQ,ac,ad,fR,fS,fT,fU,a0,kA int32
var fV,kB,kC,kD,fW,fX,fY,fZ,f0,a1,kE,f1,kF,cb,kG,kH int32
var f2,a2,a3,a4,kI,kJ,cc,cd,f3,f4,f5,ce,kK,kL,ae,af int32
var a5,a6,cf,a7,ag,ah,ai,f6,f7,a8,a9,ba,aj,f8,f9,ga int32
var gb,cg,ak,kM,gc,al,gd,kN,ch,ci,cj,bb,bc,ge,gf,gg int32
var kO,am,gh,gi,kP,bd,y,kQ,kR,gj,be,K,ck,bf,gk,gl int32
var gm,gn,kS,cl,kT,an,gp,bg,bh,cm,cn,co,bi,bj,bk,cp int32
var cq,kU,kV,kW,gq,gr,kX,kY,gs,gt,gu,ao,gv,kZ,gw,gx int32
var gy,z,cr,gz,k0,bl,cs,k1,k2,k3,gA,L,gB,N,ct,cu int32
var gC,gD,gE,bm,gF,gG,gH,bn,cv,ap,cw,bo,cx,cy,k4,gI int32
var k5,bp,gJ,gK,gL,f,k6,o,k7,gM,k8,k9,gN,gO,la,lb int32
var lc,gP,ld,le,bq,lf,gQ,gR,gS,gT,gU,gV,cz,gW,gX,br int32
var gY,cA,gZ,g0,bs,lg,cB,g1,g2,lh,g3,li,j,g4,g5,lj int32
var g6,g7,g8,cC,cD,cE,cF,g9,ha,bt,bu,A,hb,hc,cG,hd int32
var i,lk,ll,he,hf,hg,hh,cH,hi,t,lm,ln,lo,hj,hk,p int32
var aq,hl,hm,hn,u,ho,g,hp,lp,bv,lq,cI,hq,hr,hs,cJ int32
var ht,hu,hv,hw,hx,hy,ar,as,hz,hA,cK,cL,cM,cN,lr,ls int32
var lt,lu,cO,cP,cQ,bw,cR,cS,hB,bx,hC,hD,hE,hF,hG,hH int32
var by,cT,bz,cU,cV,cW,lv,lw,lx,ly,hI,hJ,hK,hL,hM,hN int32
var hO,cX,B,hP,bA,C,bB,cY,hQ,hR,hS,bC,cZ,hT,hU,hV int32
var hW,hX,hY,hZ,lz,h0,lA,h1,h2,h3,lB,at,h4,h5,c0,bD int32
var h6,lC,lD,lE,h7,c1,h8,lF,lG,lH,lI,h9,c2,c3,c4 int32
var k,c5,bE,ia,ib,ic,O,id,ie,c6,ig,c7,P,ih,bF,l float64
var c8,bG,ii,ij,ik,Q,il,im,c9,in,da,R,io,bH,lJ,ip float64
var iq,db,ir,is,it,iu,iv,iw,dc,ix,iy,iz,iA,iB,iC,lK float64
var lL,iD,iE,dd,bI,lM,lN,lO,iF,iG,iH,lP,lQ,au,de,lR float64
var lS,lT,lU,lV,df,iI,dg,iJ,av,iK,iL,iM,iN,iO,D,iP float64
var iQ,iR,iS,iT,iU,lW float64
var aw,iV,ax,iW,lX,lY,lZ,l3,dh,l4,l5,l6,l7,l8,l9,di int64
var ma,mb,iX,mc,md,me,mf,mg,S,dj,iY,dk,dl,iZ,dm,i0 int64
var mh,dn,do,dp,mi,mj,dq,dr,mk,ds int64
_,_,_=jF,jU,kh
dt=0
i1=m.G0
bJ=i1-33344
m.G0=bJ
i2= *_i32(a,uint32(l0)+uint32(_consts[42]))
i3=int32(*_u8(a,uint32(i2)+77))
if i3!=0{goto v
}
du=3
w:dv=l0+261392
dw= *_i32(a,uint32(l0)+uint32(_consts[43]))
i4= *_i32(a,uint32(dv+dw<<2))
dx= *_i32(a,uint32(l0)+uint32(_consts[44]))
dy=0
if dy<dx{goto x
}
dz=dy
y:dA=224
dB= *_i32(a,uint32(l0)+uint32(_consts[45]))
dC=1
dD=2
ay=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
i5= *(*int32)(unsafe.Add(a,_consts[47]))
i6= *_i32(a,uint32(l0)+uint32(_consts[48]))
i7= *_i32(a,uint32(l1)+uint32(_consts[49]))
i8= *_i32(a,uint32(l1)+uint32(_consts[50]))
i9= *_i32(a,uint32(l1)+uint32(_consts[51]))
ja= *_i32(a,uint32(l0)+uint32(_consts[52]))
jb= *_i32(a,uint32(l0)+uint32(_consts[53]))
jc= *_i32(a,uint32(l0)+uint32(_consts[54]))
jd= *_i32(a,uint32(l0))
je=int32(*_u8(a,uint32(l0)+uint32(_consts[55])))
jf=int32(*_u8(a,uint32(jd+je)+uint32(_consts[56])))
T=l0
dE=l1
dF=l2
az=bJ
U=i4
E=dt
dG=l1+24
dH=l1+dA
dI=i6
dJ=l1+272
dK=du
dL=i7
bK=i8
bL=i9
bM=l2<<6
dM=l1+240
dN=ay
dO=l1+130096
dP=l0+244212
dQ=l2<<4
aA=dB<<(uint(dC)%32)
aB=dB<<(uint(dD)%32)
bN=dt
dR=dv
dS=dw
dT=dz
dU=l0+385604
dV=l0+404660
dW=l1+133288
dX=l1+130112
dY=l0+243744
dZ=l0+261616
d0=l0+261600
d1=ay<<(uint(dD)%32)+24791040
d2=int32(uint32(bJ+dA)>>(uint(dC)%32))
d3=i5
d4=ja
d5=jb
d6=jc
d7=jf
d8=ay+25580320
d9=ay+25580288
z:jg= *_i32(a,uint32(T)+uint32(_consts[57]))
if E<jg{goto A
}
m.G0=az+33344
return
v:du=1
goto w
x:dz=dx
goto y
A:if aB!=0{goto B
}
C:if aA!=0{goto D
}
E:ea=0
*_i32(a,uint32(az)+168)=ea
jh= *_i32(a,uint32(T)+uint32(_consts[58]))
if jh==ea{goto F
}
bO= *_i32(a,uint32(U)+32)
ji= *_i32(a,uint32(U)+140)
jj= *_i32(a,uint32(U)+40)
jk= *_i32(a,uint32(T))
jl= *_i32(a,uint32(jk)+uint32(_consts[59]))
eb=0
bP=2147483647
bQ=eb
bR=jj+(bN+bO*bM)
bS=eb
G:if uint32(bS)<=63{goto H
}
k=base.F64_mul(base.F64_convert_i32_s(bP),float64(0.0625))
c5=float64(0)
aw=base.I64_reinterpret_f64(k)
if aw<=4601133429810003967{goto I
}
if uint64(aw)<=9218868437227405311{goto j
}
bF=k
d:l=base.F64_mul(base.F64_convert_i32_u(bQ),float64(0.0625))
c8=float64(0)
ax=base.I64_reinterpret_f64(l)
if ax<=4601133429810003967{goto J
}
if uint64(ax)<=9218868437227405311{goto k
}
bH=l
e:ee=E<<6
ef=base.B2i32(base.F64_le(base.F64_sub(bH,bF),float64(4))==0)
K:bT=0
c=T
d=dE
v=dF
b=az
e=U
w=E
q=dG
r=dH
s=dI
x=dJ
aI=bT
V=bT
F=dK
W=dL
aJ=bK
aK=bL
aL=bT
bU=bM
aM=dM
eg=dN
eh=ee
X=dO
bV=dP
Y=dQ
jn=aA
jo=aB
jp=bN
ei=ef
aN=E<<4
ej=dR
ek=dS
el=dT
em=dU
en=dV
eo=dW
bW=dX
ep=dY
eq=dZ
er=d0
es=d1
et=d2
eu=d3
ev=d4
bX=d5
ew=d6
ex=d7
ey=d8
ez=d9
L:if V==el{goto M
}
eS=ej+V<<2
I= *_i32(a,uint32(eS))
if I==0{c2=s
c3=aI
c4=aL
goto f
}
eT=0
eU=64
base.MemoryFill(m,b+96,eT,eU)
base.MemoryCopy(m,b+32,int32(25580352),eU)
eV=base.B2i32(V!=ek)
if eV==eT{goto N
}
eY= *_i32(a,uint32(c)+uint32(_consts[60]))
eZ= *_i32(a,uint32(c)+uint32(_consts[61]))
jH= *_i32(a,uint32(I))
h= *_i32(a,uint32(e)+32)
jI= *_i32(a,uint32(e))
jJ= *_i32(a,uint32(q)+16)
*_i32(a,uint32(b)+uint32(_consts[62]))=jJ
l6= *_i64(a,uint32(q)+8)
*_i64(a,uint32(b)+uint32(_consts[63]))=l6
l7= *_i64(a,uint32(q))
*_i64(a,uint32(b)+uint32(_consts[64]))=l7
jK= *_i32(a,uint32(x)+16)
*_i32(a,uint32(b)+uint32(_consts[65]))=jK
l8= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+uint32(_consts[66]))=l8
l9= *_i64(a,uint32(x))
*_i64(a,uint32(b)+uint32(_consts[67]))=l9
e0= *_i32(a,uint32(e)+16)
e1= *_i32(a,uint32(e)+24)
if e1<e0{goto O
}
b7=e1
P:e2=16
if b7<=e2{goto Q
}
e3=b7
R:e4= -1
S:aU=e4+1
if e3<<(uint(aU)%32)<1023{e4=aU
goto S
}
e5=9
if uint32(e5)<=uint32(aU){goto T
}
aV=aU
U:jL=int32(*_u8(a,uint32(c)+uint32(_consts[68])))
e6=b+168
e7=int32(*_i16(a,uint32(e6)))
e8= -1
e9=31
aW=3
jM=int32(uint32(e7+int32(uint32(e7^e8)>>(uint(e9)%32))+aW)>>(uint(aW)%32))
*_u16(a,uint32(b)+uint32(_consts[69]))=uint16(jM)
fa=int32(*_i16(a,uint32(e6)+2))
jN=int32(uint32(fa+int32(uint32(fa^e8)>>(uint(e9)%32))+aW)>>(uint(aW)%32))
*_u16(a,uint32(b)+uint32(_consts[70]))=uint16(jN)
jO= *_i32(a,uint32(e)+40)
*_i32(a,uint32(d)+32)=jI
*_i32(a,uint32(d)+40)=h
aX=h*bU+eh
*_i32(a,uint32(d)+24)=jO+aX
jP= *_i32(a,uint32(I)+40)
*_i32(a,uint32(d)+224)=Y
*_i32(a,uint32(d)+228)=aN
*_i32(a,uint32(d)+280)=jH
*_i32(a,uint32(d)+288)=h
*_i32(a,uint32(d)+272)=jP+aX
*_i32(a,uint32(b)+uint32(_consts[71]))=0
if eZ<eY{goto V
}
aa=eY
W:jQ= *_i32(a,uint32(c)+uint32(_consts[72]))
if h==jQ{J=em
goto g
}
jR= *_i32(a,uint32(c)+uint32(_consts[73]))
if h==jR{J=en
goto g
}
jS= *_i32(a,uint32(d)+uint32(_consts[74]))
if h==jS{J=bW
goto g
}
m.T0[eu].(func(*base.Module,int32,int32,int32))(m,eo,h,0)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
J=bW
g:if 479<aa{goto X
}
fb=1
Y:jU=base.B2i32(719<aa)
jV= *_i32(a,uint32(d)+uint32(_consts[75]))
jW= *_i32(a,uint32(jV)+140)
fc=jW&8
if fc!=0{goto Z
}
base.MemoryFill(m,b+224,int32(0),int32(16384))
aa:if 719<aa{goto ab
}
aY=fb
ac:jX= *_i32(a,uint32(c)+uint32(_consts[76]))
if jX!=0{goto ad
}
di=2147483647
ae:ma= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(b)+200)=ma
mb= *(*int64)(unsafe.Add(a,_consts[78]))
*_i64(a,uint32(b)+192)=mb
iX=0
*_i64(a,uint32(b)+184)=iX
*_i64(a,uint32(b)+176)=iX
fe=16
ff= *_i32(a,uint32(c)+uint32(_consts[79]))
fg=2
fh=8-(Y<<(uint(fg)%32)+ff)
fi= -8-(Y+fe)<<(uint(fg)%32)
if fi<fh{goto af
}
fj=fi
ag: *_i32(a,uint32(X)+8)=fj
j3= *_i32(a,uint32(bV)+12)
fk=j3-Y
fl=2
fm=8
fn=ff+(fk-fe)<<(uint(fl)%32)-fm
fo=fk<<(uint(fl)%32)+fm
if fn<fo{goto ah
}
fp=fo
ai: *_i32(a,uint32(X)+12)=fp
fq=16
fr= *_i32(a,uint32(c)+uint32(_consts[79]))
fs=2
ft=8-(aN<<(uint(fs)%32)+fr)
fu= -8-(aN+fq)<<(uint(fs)%32)
if fu<ft{goto aj
}
fv=fu
ak: *_i32(a,uint32(X))=fv
j4= *_i32(a,uint32(bV)+16)
fw=j4-aN
fx=2
fy=8
fz=fr+(fw-fq)<<(uint(fx)%32)-fy
fA=fw<<(uint(fx)%32)+fy
if fz<fA{goto al
}
fB=fA
am: *_i32(a,uint32(X)+4)=fB
j5= *_i32(a,uint32(c)+uint32(_consts[80]))
if j5==3{goto an
}
fC= *_i32(a,uint32(c))
j6=int32(*_u8(a,uint32(c)+uint32(_consts[55])))
j7=int32(*_u8(a,uint32(fC+j6)+uint32(_consts[56])))
fD=fC+j7<<2+45132
ao:j8= *_i32(a,uint32(fD))
j9= *_i32(a,uint32(c)+uint32(_consts[42]))
ka= *_i32(a,uint32(j9)+72)
lJ=Fn29485(m,j8,ka)
a=m.M
b8=base.I32_trunc_sat_f64_s(lJ)
kb= *_i32(a,uint32(b)+uint32(_consts[69]))
*_i32(a,uint32(b)+28)=kb
Fn29256(m,b+33152,c,d,12,b+33032,b+28,J,1,0)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
*_u8(a,uint32(b)+uint32(_consts[81]))=uint8(aY)
fE=1
*_i32(a,uint32(b)+uint32(_consts[82]))=fE
kd= *_i32(a,uint32(c)+uint32(_consts[83]))
if kd==fE{goto ap
}
aq:ke=int32(*_u8(a,uint32(c)+uint32(_consts[84])))
if ke!=0{goto ar
}
fG=0
as:kg= *_i32(a,uint32(b)+uint32(_consts[69]))
*_i32(a,uint32(b)+24)=kg
kh=Fn29272(m,b+24,b+33152,aV,fG,b+220,b+208,0)
a=m.M
ki=m.ExcPending
if ki!=0{goto a
}
if jL&1!=0{goto at
}
fL=b+33040
Fn29261(m,fL,c,d,12,b+33032,b+32992)
a=m.M
b9=0
*_u8(a,uint32(b)+uint32(_consts[85]))=uint8(b9)
kr=4
*_u8(a,uint32(b)+uint32(_consts[86]))=uint8(kr)
*_i32(a,uint32(b)+208)=b9
ca=3
*_u8(a,uint32(b)+uint32(_consts[87]))=uint8(ca)
ks=int32(*_u16(a,uint32(b)+220))
kt=ks<<(uint(ca)%32)
*_u16(a,uint32(b)+172)=uint16(kt)
ku=int32(*_u16(a,uint32(b)+222))
kv=ku<<(uint(ca)%32)
*_u16(a,uint32(b)+174)=uint16(kv)
kw= *_i32(a,uint32(c)+uint32(_consts[88]))
kx= *_i32(a,uint32(b)+172)
*_i32(a,uint32(b)+20)=kx
fM=m.T0[kw].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,r,ep,fL,b+20,b+208,b+220,b+33024,b+33028,b9)
a=m.M
ky=m.ExcPending
if ky!=0{goto a
}
aZ= *_i32(a,uint32(b)+220)
*_i32(a,uint32(b)+168)=aZ
kz= *_i32(a,uint32(b)+uint32(_consts[89]))
mc=int64(*_i32(a,uint32(b)+uint32(_consts[90])))
if ei==0{goto l
}
fN=int32(*_u8(a,uint32(ey)))
fO=int32(*_u8(a,uint32(ez)))
fP=0
ab=fP
fQ=fP
au:if 63<uint32(ab){goto l
}
ac=0
ad=fQ
av:if 64<=uint32(ac){goto aw
}
fR=b+168
fS=int32(*_i16(a,uint32(fR)))
fT= -1
fU=31
a0=3
kA=int32(uint32(fS+int32(uint32(fS^fT)>>(uint(fU)%32))+a0)>>(uint(a0)%32))
*_u16(a,uint32(b)+uint32(_consts[69]))=uint16(kA)
fV=int32(*_i16(a,uint32(fR)+2))
kB=int32(uint32(fV+int32(uint32(fV^fT)>>(uint(fU)%32))+a0)>>(uint(a0)%32))
*_u16(a,uint32(b)+uint32(_consts[70]))=uint16(kB)
kC= *_i32(a,uint32(b)+uint32(_consts[69]))
*_i32(a,uint32(b)+16)=kC
Fn29690(m,c,d,e,I,v,w,eg,ad,ab,ac,b+33152,b+33040,b+33032,b+16,J,aY,aV,b+176,b+192,b+208,b8)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
fW=ad<<2
fX=fW+(b+176)
fY=int32(*_i16(a,uint32(fX)))
fZ= -1
f0=31
a1=3
kE=int32(uint32(fY+int32(uint32(fY^fZ)>>(uint(f0)%32))+a1)>>(uint(a1)%32))
*_u16(a,uint32(b)+uint32(_consts[69]))=uint16(kE)
f1=int32(*_i16(a,uint32(fX)+2))
kF=int32(uint32(f1+int32(uint32(f1^fZ)>>(uint(f0)%32))+a1)>>(uint(a1)%32))
*_u16(a,uint32(b)+uint32(_consts[70]))=uint16(kF)
cb=int32(*_u8(a,uint32(es)+3))
kG=int32(*_u8(a,uint32(cb)+uint32(_consts[91])))
kH=int32(*_u8(a,uint32(cb)+uint32(_consts[92])))
f2=fW
a2=0
ax:if uint32(a2)<uint32(fO){goto ay
}
ac=fN+ac
ad=ad+1
goto av
B:base.MemoryFill(m,bL,int32(0),aB)
goto C
D:base.MemoryFill(m,bK,int32(0),aA)
goto E
F:ee=E<<6
ef=1
goto K
H:aC=0
aD=bP
aE=bQ
az:if 64<=uint32(aC){goto aA
}
aF=Fn29770(m,jl,aC+bR,bO,int32(uint32(ji)>>3)&1)
a=m.M
jm=m.ExcPending
if jm!=0{goto a
}
if aF<aE{goto aB
}
ec=aF
aC:if aD<aF{goto aD
}
ed=aF
aE:aC=aC+4
aD=ed
aE=ec
goto az
aA:bP=aD
bQ=aE
bR=bR+bO<<2
bS=bS+4
goto G
a:return
aB:ec=aE
goto aC
aD:ed=aD
goto aE
m:bF=ih
goto d
n:c6=base.F64_div(O,base.F64_add(O,float64(2)))
ig=base.F64_mul(O,base.F64_mul(O,float64(0.5)))
c7=base.F64_mul(c6,c6)
P=base.F64_mul(c7,c7)
ih=base.F64_add(base.F64_mul(id,float64(0.6931471803691238)),base.F64_add(O,base.F64_sub(base.F64_add(base.F64_mul(c6,base.F64_add(ig,base.F64_add(base.F64_mul(P,base.F64_add(base.F64_mul(P,base.F64_add(base.F64_mul(P,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(c7,base.F64_add(base.F64_mul(P,base.F64_add(base.F64_mul(P,base.F64_add(base.F64_mul(P,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),ie),ig)))
goto m
j:bE=base.F64_add(k,float64(1))
iV=base.I64_reinterpret_f64(bE)
aG=base.I32_wrap_i64(int64(uint64(iV)>>32))+614242
if uint32(aG)<=1129316351{goto aF
}
ib=c5
aG:ic=base.F64_convert_i32_s(int32(uint32(aG)>>20)-1023)
O=base.F64_add(base.F64_reinterpret_i64(iV&4294967295|base.I64_extend_i32_u(aG&1048575+1072079006)<<32),float64(-1))
id=ic
ie=base.F64_add(base.F64_mul(ic,float64(1.9082149292705877e-10)),ib)
goto n
I:if 13830554455654793216<=uint64(aw){goto aH
}
if uint32(base.I32_wrap_i64(int64(uint64(aw)>>31)))<2034237440{goto aI
}
if 13822319959671308288<=uint64(aw){goto j
}
O=k
id=c5
ie=c5
goto n
aH:if base.F64_eq(k,float64(-1))!=0{ih=math.Float64frombits(uint64(0xfff0000000000000))
goto m
}
bF=base.F64_div(base.F64_sub(k,k),float64(0))
goto d
aI:bF=k
goto d
aF:if 1074790399<uint32(aG){goto aJ
}
ia=base.F64_sub(k,base.F64_add(bE,float64(-1)))
aK:ib=base.F64_div(ia,bE)
goto aG
aJ:ia=base.F64_add(base.F64_sub(k,bE),float64(1))
goto aK
o:bH=io
goto e
p:c9=base.F64_div(Q,base.F64_add(Q,float64(2)))
in=base.F64_mul(Q,base.F64_mul(Q,float64(0.5)))
da=base.F64_mul(c9,c9)
R=base.F64_mul(da,da)
io=base.F64_add(base.F64_mul(il,float64(0.6931471803691238)),base.F64_add(Q,base.F64_sub(base.F64_add(base.F64_mul(c9,base.F64_add(in,base.F64_add(base.F64_mul(R,base.F64_add(base.F64_mul(R,base.F64_add(base.F64_mul(R,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(da,base.F64_add(base.F64_mul(R,base.F64_add(base.F64_mul(R,base.F64_add(base.F64_mul(R,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),im),in)))
goto o
k:bG=base.F64_add(l,float64(1))
iW=base.I64_reinterpret_f64(bG)
aH=base.I32_wrap_i64(int64(uint64(iW)>>32))+614242
if uint32(aH)<=1129316351{goto aL
}
ij=c8
aM:ik=base.F64_convert_i32_s(int32(uint32(aH)>>20)-1023)
Q=base.F64_add(base.F64_reinterpret_i64(iW&4294967295|base.I64_extend_i32_u(aH&1048575+1072079006)<<32),float64(-1))
il=ik
im=base.F64_add(base.F64_mul(ik,float64(1.9082149292705877e-10)),ij)
goto p
J:if 13830554455654793216<=uint64(ax){goto aN
}
if uint32(base.I32_wrap_i64(int64(uint64(ax)>>31)))<2034237440{goto aO
}
if 13822319959671308288<=uint64(ax){goto k
}
Q=l
il=c8
im=c8
goto p
aN:if base.F64_eq(l,float64(-1))!=0{io=math.Float64frombits(uint64(0xfff0000000000000))
goto o
}
bH=base.F64_div(base.F64_sub(l,l),float64(0))
goto e
aO:bH=l
goto e
aL:if 1074790399<uint32(aH){goto aP
}
ii=base.F64_sub(l,base.F64_add(bG,float64(-1)))
aQ:ij=base.F64_div(ii,bG)
goto aM
aP:ii=base.F64_add(base.F64_sub(l,bG),float64(1))
goto aQ
M:bY= *_i32(a,uint32(c)+uint32(_consts[93]))
jq= *_i32(a,uint32(bY)+140)
eA=0
G=eA
aO=eA
aR:if G!=F{goto aS
}
if ew!=0{goto aT
}
aU:T=c
dE=d
dF=v
az=b
U=e
E=w+1
dG=q
dH=r
dI=s
dJ=x
dK=F
dL=W
bK=aJ
bL=aK
bM=bU
dM=aM
dN=eg
dO=X
dP=bV
dQ=Y
aA=jn
aB=jo
bN=jp- -64
dR=ej
dS=ek
dT=el
dU=em
dV=en
dW=eo
dX=bW
dY=ep
dZ=eq
d0=er
d1=es
d2=et
d3=eu
d4=ev
d5=bX
d6=ew
d7=ex
d8=ey
d9=ez
goto z
aV:G=G+1
aO=bZ*Z+aO
goto aR
aS:eB=0
aP=2
eC= *_i32(a,uint32(bY+32+base.B2i32(G!=eB)<<(uint(aP)%32)))
eD=64
eE=aM+G*1336
jr= *_i32(a,uint32(eE)+8)
bZ=int32(uint32(eD)>>(uint(jr)%32))
js= *_i32(a,uint32(eE)+4)
Z=int32(uint32(eD)>>(uint(js)%32))
b0=1
eF= *_i32(a,uint32(bY+40+G<<(uint(aP)%32)))
aQ=eC*(bZ*v)+Z*w
b1=eB
b2=aK+aO<<(uint(aP)%32)
b3=aJ+aO<<(uint(b0)%32)
aW:if b1==bZ{goto aV
}
aR=Z
b4=b3
H=b2
b5=aQ+eF
b6=eF<<(uint(b0)%32)+aQ<<1
aX:if aR==0{aQ=aQ+eC-aR
b1=b1+1
b2=b2+Z<<(uint(aP)%32)
b3=b3+Z<<(uint(b0)%32)
goto aW
}
n=int32(*_u16(a,uint32(b4)))
aS=int32(uint32(n)>>1)
if jq&8!=0{goto aY
}
if uint32(n)<=1023{goto aZ
}
jx= *_i32(a,uint32(H))
jy=base.I32_div_u_s(jx+aS,n)
eJ=jy
a0: *_u8(a,uint32(b5))=uint8(eJ)
a1:eK=2
eL=1
aR=aR-eL
b4=b4+eK
H=H+4
b5=b5+eL
b6=b6+eK
goto aX
aY:if uint32(n)<=1023{goto a2
}
ju= *_i32(a,uint32(H))
jv=base.I32_div_u_s(ju+aS,n)
eH=jv
a3: *_u16(a,uint32(b6))=uint16(eH)
goto a1
a2:jt= *_i32(a,uint32(H))
eG=n<<3+27924240
lX=int64(*_u32(a,uint32(eG-8)))
lY=int64(*_u32(a,uint32(eG-4)))
eH=int32(uint32(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(jt+aS)*lX+lY)>>32)))>>(uint(base.I32_clz(n)^31)%32))
goto a3
aZ:jw= *_i32(a,uint32(H))
eI=n<<3+27924240
lZ=int64(*_u32(a,uint32(eI-8)))
l3=int64(*_u32(a,uint32(eI-4)))
eJ=int32(uint32(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(jw+aS)*lZ+l3)>>32)))>>(uint(base.I32_clz(n)^31)%32))
goto a0
aT:eM= *_i32(a,uint32(e)+32)
eN= *_i32(a,uint32(c)+uint32(_consts[93]))
eO= *_i32(a,uint32(eN)+32)
jz= *_i32(a,uint32(d)+248)
jA= *_i32(a,uint32(d)+244)
*_i32(a,uint32(b)+224)=0
eP=64
eQ=int32(uint32(eP)>>(uint(jA)%32))*w
jB= *_i32(a,uint32(e)+40)
eR=int32(uint32(eP)>>(uint(jz)%32))*v
jC= *_i32(a,uint32(eN)+40)
jD= *_i32(a,uint32(c))
jE= *_i32(a,uint32(jD)+uint32(_consts[94]))
jF=m.T0[jE].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,eQ+(jB+eM*eR),eM,jC+eO*eR+eQ,eO,b+224)
a=m.M
jG=m.ExcPending
if jG!=0{goto a
}
dh=int64(*_u32(a,uint32(b)+224))
l4= *_i64(a,uint32(d)+uint32(_consts[95]))
*_i64(a,uint32(d)+uint32(_consts[95]))=dh+l4
l5= *_i64(a,uint32(d)+uint32(_consts[96]))
*_i64(a,uint32(d)+uint32(_consts[96]))=l5+dh*dh
goto aU
f:s=c2
aI=c3
V=V+1
aL=c4
goto L
h:if 0<s{goto a4
}
ge=s
a5:if ci&1!=0{goto a6
}
gf=s
a7:if ex!=0{goto a8
}
gg=gf
a9:kO= *_i32(a,uint32(c)+uint32(_consts[97]))
if kO==1{goto ba
}
am=s
bb:if 3<=am{goto bc
}
gh=am
bd:if cj&1!=0{goto be
}
gi=am
bf:kP= *_i32(a,uint32(c)+uint32(_consts[76]))
if kP==3{goto bg
}
bd=am
bh:y= *_i32(a,uint32(eS))
if eV==0{goto bi
}
gu=11
ao= *_i32(a,uint32(d)+uint32(_consts[98]))
if ao<gu{goto bj
}
gv=21-ao
bk:kZ= *_i32(a,uint32(y)+140)
gw=10
if ao<=gw{goto bl
}
gx=ao
bm:gy=0
z=gy
cr=gy
bn:if z!=F{goto bo
}
g3=0
li=m.G0
j=li-160
m.G0=j
g4= *_i32(a,uint32(e)+16)
g5= *_i32(a,uint32(e)+24)
lj= *_i32(a,uint32(e)+140)
dn=0
*_i64(a,uint32(j)+144)=dn
*_i64(a,uint32(j)+136)=dn
*_i64(a,uint32(j)+128)=dn
ip=float64(1)
iq=base.F64_mul(base.F64_convert_i32_s(bd),float64(0.25))
db=base.F64_mul(iq,iq)
if base.F64_gt(db,ip)!=0{goto bp
}
ir=db
bq:if base.F64_lt(db,float64(1e-05))!=0{goto br
}
is=ir
bs:it=base.F64_convert_i32_s(bX)
iu=base.F64_mul(it,float64(0.015625))
iv=float64(1)
iw=base.F64_div(it,float64(20))
dc=base.F64_mul(iw,iw)
if base.F64_gt(dc,iv)!=0{goto bt
}
ix=dc
bu:if base.F64_lt(dc,float64(1e-05))!=0{goto bv
}
iy=ix
bw:if 127<bX{goto bx
}
iz=iy
by:g6=int32(*(*uint8)(unsafe.Add(a,_consts[99])))
g7=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
g8=0
if g8<F{goto bz
}
cC=g8
bA:cD=cC
cE=eq
cF=j+128
bB:if cD==0{goto bC
}
iU= *_f64(a,uint32(cE))
lW=Fn37880(m,base.F64_add(base.F64_add(iU,iU),float64(5)))
a=m.M
*_f64(a,uint32(cF))=base.F64_div(float64(1),base.F64_mul(is,base.F64_mul(iz,base.F64_add(lW,float64(0.5)))))
h9=8
cD=cD-1
cE=cE+h9
cF=cF+h9
goto bB
N:aT=0
eW=aT-aL
*_u16(a,uint32(b)+170)=uint16(eW)
eX=aT-aI
*_u16(a,uint32(b)+168)=uint16(eX)
ci=aT
cj=aT
bb=eX
bc=eW
goto h
O:b7=e0
goto P
Q:e3=e2
goto R
T:aV=e5
goto U
V:aa=eZ
goto W
X:fb=2
goto Y
Z:base.MemoryFill(m,b+224,int32(0),int32(32768))
goto aa
ab:aY=3
goto ac
ad:jY= *_i32(a,uint32(q))
if fc!=0{goto bD
}
fd=b+224
bE:jZ= *_i32(a,uint32(c))
j0= *_i32(a,uint32(jZ)+uint32(_consts[94]))
j1=m.T0[j0].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,jY,h,fd,64,b+33028)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
di=base.I64_extend_i32_u(j1)
goto ae
bD:fd=et
goto bE
af:fj=fh
goto ag
ah:fp=fn
goto ai
aj:fv=ft
goto ak
al:fB=fz
goto am
an:fD=c+259968
goto ao
ap: *_i32(a,uint32(b)+uint32(_consts[101]))=2
*_i32(a,uint32(b)+uint32(_consts[102]))=base.B2i32(20<b8)
goto aq
ar:kf= *_i32(a,uint32(c)+uint32(_consts[103]))
if kf!=0{goto bF
}
fF=0
bG:fG=fF
goto as
bF:fF=b+32992
goto bG
q:kK= *_i32(a,uint32(b)+uint32(_consts[62]))
*_i32(a,uint32(q)+16)=kK
md= *_i64(a,uint32(b)+uint32(_consts[63]))
*_i64(a,uint32(q)+8)=md
me= *_i64(a,uint32(b)+uint32(_consts[64]))
*_i64(a,uint32(q))=me
mf= *_i64(a,uint32(b)+uint32(_consts[67]))
*_i64(a,uint32(x))=mf
mg= *_i64(a,uint32(b)+uint32(_consts[66]))
*_i64(a,uint32(x)+8)=mg
kL= *_i32(a,uint32(b)+uint32(_consts[65]))
*_i32(a,uint32(x)+16)=kL
ae=int32(uint32(f3+2048)>>12)
if ei==0{goto bH
}
a5=0
a6=b+32
cf=b+96
bI:if a5==4{goto bJ
}
a8=0
a9=2147483647
ba= -2147483648
dj=0
bK:if a8!=16{goto bL
}
ga=ba-a9
iY=dj<<2
gb=a5<<2
cg= *_i32(a,uint32(gb+(b+192)))
if base.B2i32(ga<48)&base.B2i32(base.I64_extend_i32_s(cg*15)<=iY)==0{goto bM
}
bN:ak=0
bO:if ak==16{goto i
}
kM= *_i32(a,uint32(b+176+gb))
*_i32(a,uint32(ak+cf))=kM
*_i32(a,uint32(ak+a6))=cg
ak=ak+4
goto bO
at:fH=int32(*_i16(a,uint32(b)+222))
fI=3
kj=fH<<(uint(fI)%32)
*_u16(a,uint32(b)+222)=uint16(kj)
fJ=int32(*_i16(a,uint32(b)+220))
kk=fJ<<(uint(fI)%32)
*_u16(a,uint32(b)+220)=uint16(kk)
kl= *_i32(a,uint32(I)+40)
km= *_i32(a,uint32(e)+40)
kn= *_i32(a,uint32(c))
ko= *_i32(a,uint32(kn)+uint32(_consts[94]))
fK=m.T0[ko].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,fH+(kl+aX+h*fJ),h,km+aX,h,b+33028)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
kq= *_i32(a,uint32(b)+220)
cc=0
cd=base.B2i32(uint64(di)<=uint64(base.I64_extend_i32_u(fK)<<1))
f3=fK
f4=aI
f5=aL
ce=kq
goto q
l:cc=base.B2i32(uint32(fM*50)<uint32(kz))
cd=base.B2i32(di<=mc<<1)
f3=fM
f4=aZ
f5=int32(uint32(aZ)>>16)
ce=aZ
goto q
aw:ab=ab+fO
fQ=ad
goto au
ay:a3=0
a4=f2
bP:if uint32(fN)<=uint32(a3){goto bQ
}
kI= *_i32(a,uint32(b)+uint32(_consts[69]))
*_i32(a,uint32(b)+12)=kI
Fn29690(m,c,d,e,I,v,w,cb,a4,ab+a2,a3+ac,b+33152,b+33040,b+33032,b+12,J,aY,aV,b+96,b+32,b+208,b8)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
a3=a3+kG
a4=a4+1
goto bP
bQ:f2=a4
a2=a2+kH
goto ax
c:if 719<aa{goto bR
}
gd=3
bS:kN= *_i32(a,uint32(d)+uint32(_consts[98]))
if ae<=gd<<(uint(kN-8)%32){ci=cc
cj=cd
bb=f4
bc=f5
goto h
}
ch=0
*_i32(a,uint32(b)+168)=ch
ci=cc
cj=cd
bb=ch
bc=ch
goto h
bH:af=0
bT:if af==64{goto c
}
*_i32(a,uint32(b+32+af))=ae
*_i32(a,uint32(b+96+af))=ce
af=af+4
goto bT
bU:if base.I64_extend_i32_u(ae*15)<=S{goto bV
}
bW:if S<base.I64_extend_i32_u(ae*14){goto c
}
if S<=base.I64_extend_i32_s((ah-ag)<<3){goto c
}
bX:al=0
bY:if al==64{goto c
}
*_i32(a,uint32(b+32+al))=ae
*_i32(a,uint32(b+96+al))=ce
al=al+4
goto bY
bJ:a7=0
ag=2147483647
ah= -2147483648
S=0
bZ:if a7==64{goto bU
}
ai= *_i32(a,uint32(b+32+a7))
if ai<ah{goto b0
}
f6=ai
b1:if ag<ai{goto b2
}
f7=ai
b3:a7=a7+4
ag=f7
ah=f6
S=S+base.I64_extend_i32_s(ai)
goto bZ
b0:f6=ah
goto b1
b2:f7=ag
goto b3
bL:aj= *_i32(a,uint32(a8+a6))
if aj<ba{goto b4
}
f8=aj
b5:if a9<aj{goto b6
}
f9=aj
b7:a8=a8+4
a9=f9
ba=f8
dj=dj+base.I64_extend_i32_s(aj)
goto bK
b4:f8=ba
goto b5
b6:f9=a9
goto b7
i:gc=16
a5=a5+1
a6=a6+gc
cf=cf+gc
goto bI
bM:if iY<base.I64_extend_i32_s(cg*14){goto i
}
if 23<ga{goto i
}
goto bN
bV:if base.I64_extend_i32_s((ah-ag)<<4)<S*3{goto bX
}
goto bW
bR:gd=12
goto bS
a4:ge=1
goto a5
a6:gf=ge
goto a7
a8:gg=s
goto a9
ba:am=gg
goto bb
bc:gh=3
goto bd
be:gi=gh
goto bf
bg:bd=gi
goto bh
bi:kQ= *_i32(a,uint32(d)+uint32(_consts[75]))
kR= *_i32(a,uint32(kQ)+140)
gj=0
be=gj
K=gj
b8:if K==F{c2=bd
c3=bb
c4=bc
goto f
}
ck=0
bf=2
gk= *_i32(a,uint32(y+40+K<<(uint(bf)%32)))
gl= *_i32(a,uint32(y+32+base.B2i32(K!=ck)<<(uint(bf)%32)))
gm=64
gn=aM+K*1336
kS= *_i32(a,uint32(gn)+8)
cl=int32(uint32(gm)>>(uint(kS)%32))
kT= *_i32(a,uint32(gn)+4)
an=int32(uint32(gm)>>(uint(kT)%32))
gp=gl*(cl*v)+w*an
bg=1
bh=ck
cm=ck
cn=aK+be<<(uint(bf)%32)
co=aJ+be<<(uint(bg)%32)
b9:if cm==cl{be=an*cl+be
K=K+1
goto b8
}
bi=cn
bj=co
bk=an
cp=bh+(gk+gp)
cq=gk<<(uint(bg)%32)+gp<<(uint(bg)%32)+bh<<1
ca:if bk==0{bh=bh+gl-bk
cm=cm+1
cn=cn+an<<(uint(bf)%32)
co=co+an<<(uint(bg)%32)
goto b9
}
kU= *_i32(a,uint32(bi))
if kR&8!=0{goto cb
}
kW=int32(*_u8(a,uint32(cp)))
gq=kW
cc:gr=1000
*_i32(a,uint32(bi))=kU+gq*gr
kX=int32(*_u16(a,uint32(bj)))
kY=kX+gr
*_u16(a,uint32(bj))=uint16(kY)
gs=2
gt=1
bi=bi+4
bj=bj+gs
bk=bk-gt
cp=cp+gt
cq=cq+gs
goto ca
cb:kV=int32(*_u16(a,uint32(cq)))
gq=kV
goto cc
bj:gv=gu
goto bk
bl:gx=gw
goto bm
bo:gz=2
k0= *_i32(a,uint32(y+40+z<<(uint(gz)%32)))
bl=0
cs=base.B2i32(z!=bl)<<(uint(gz)%32)
k1= *_i32(a,uint32(y+32+cs))
k2= *_i32(a,uint32(cs+(y+8)))
k3= *_i32(a,uint32(cs+y))
gA=aM+z*1336
L= *_i32(a,uint32(gA)+4)
gB=32
N= *_i32(a,uint32(gA)+8)
ct=int32(uint32(gB)>>(uint(N)%32))
*_i32(a,uint32(b)+uint32(_consts[104]))=ct
*_i32(a,uint32(b)+uint32(_consts[105]))=ct
*_i64(a,uint32(b)+uint32(_consts[106]))=0
cu=int32(uint32(gB)>>(uint(L)%32))
*_i32(a,uint32(b)+uint32(_consts[107]))=cu
*_i32(a,uint32(b)+uint32(_consts[85]))=bl
*_i32(a,uint32(b)+uint32(_consts[108]))=cu
*_i32(a,uint32(b)+uint32(_consts[109]))=bl
gC=16
gD=int32(uint32(gC)>>(uint(L)%32))
gE=int32(uint32(gC)>>(uint(N)%32))
bm=int32(base.Ui32(int32(64))>>(uint(L)%32))
gF=4096
gG=288
gH=10
bn=bl
cd:if bn==4{goto ce
}
cv=bn<<2
ap=0
cw=cv
cf:if uint32(ap)<uint32(ct){goto cg
}
bn=bn+1
goto cd
ce:z=z+1
cr=bm*int32(base.Ui32(int32(64))>>(uint(N)%32))+cr
goto bn
cg:bo=0
cx=b+96+cw<<2
cy=cw
ch:if uint32(cu)<=uint32(bo){goto ci
}
k4= *_i32(a,uint32(cx))
*_i32(a,uint32(b)+uint32(_consts[64]))=k4
gI= *_i32(a,uint32(b+33152+cv))
k5= *_i32(a,uint32(cv+(b+33040)))
bp=0
*_i32(a,uint32(b)+384)=bp
*_i32(a,uint32(b)+368)=int32(uint32(kZ)>>3)&1
*_i32(a,uint32(b)+364)=ao
*_i32(a,uint32(b)+356)=N
*_i32(a,uint32(b)+352)=L
gJ=bo+k5
*_i32(a,uint32(b)+328)=gJ+int32(uint32(eh)>>(uint(L)%32))
*_i32(a,uint32(b)+324)=gI+(ap+bU>>(uint(N)%32))
*_i32(a,uint32(b)+320)=gE
*_i32(a,uint32(b)+392)=gF-int32(uint32(gG)>>(uint(L)%32))<<(uint(gH)%32)
*_i32(a,uint32(b)+388)=gF-int32(uint32(gG)>>(uint(N)%32))<<(uint(gH)%32)
dk=0
*_i64(a,uint32(b)+224)=dk
*_i32(a,uint32(b)+360)=er
gK=25581984
*_i32(a,uint32(b)+312)=gK
*_i32(a,uint32(b)+308)=gK
*_i32(a,uint32(b)+348)=k1
*_i32(a,uint32(b)+344)=k2
*_i32(a,uint32(b)+340)=k3
*_i32(a,uint32(b)+336)=k0
*_i32(a,uint32(b)+332)=bp
*_i32(a,uint32(b)+316)=gD
*_i64(a,uint32(b)+292)=dk
*_i32(a,uint32(b)+288)=z
*_i32(a,uint32(b)+284)=gv
*_i32(a,uint32(b)+280)=gx-7
*_i32(a,uint32(b)+276)=bp
*_i64(a,uint32(b)+268)=dk
gL=cr+W+(gJ+bm*(ap+gI))
f=b+224
k6=m.G0
o=k6-32
m.G0=o
k7=int32(*_i16(a,uint32(b)+uint32(_consts[110])))
gM=1
k8= *_i32(a,uint32(f)+128)
k9= *_i32(a,uint32(f)+104)
gN=4
gO=int32(int64(k7<<(uint(gM-k8)%32))+int64(k9<<(uint(gN)%32)))
la=int32(*_i16(a,uint32(b)+uint32(_consts[64])))
lb= *_i32(a,uint32(f)+132)
lc= *_i32(a,uint32(f)+100)
gP=int32(int64(la<<(uint(gM-lb)%32))+int64(lc<<(uint(gN)%32)))
ld= *_i32(a,uint32(f)+120)
le= *_i32(a,uint32(f)+116)
bq= *_i32(a,uint32(f)+136)
lf=Fn26782(m,bq)
a=m.M
if lf==bp{goto cj
}
gR= *_i32(a,uint32(bq)+4)
dl=base.I64_extend_i32_s(gR)*base.I64_extend_i32_s(gP)+base.I64_extend_i32_s(gR<<3-131072)
if dl<0{goto ck
}
iZ=int64(uint64(dl+128)>>8)
cl:gS= *_i32(a,uint32(bq))
dm=base.I64_extend_i32_s(gS)*base.I64_extend_i32_s(gO)+base.I64_extend_i32_s(gS<<3-131072)
if dm<0{goto cm
}
i0=int64(uint64(dm+128)>>8)
cn:gT=base.I32_wrap_i64(i0)
gU=base.I32_wrap_i64(iZ)
co:mh= *_i64(a,uint32(bq)+8)
*_i64(a,uint32(o)+8)=mh
gV= *_i32(a,uint32(f)+164)
cz=gU+32
gW=ld<<10+4096
if cz<gW{goto cp
}
gX=gW
cq:if cz<gV{goto cr
}
br=gX
cs: *_i32(a,uint32(o)+28)=br
*_i32(a,uint32(o)+20)=br&1023
gY= *_i32(a,uint32(f)+168)
cA=gT+32
gZ=le<<10+4096
if cA<gZ{goto ct
}
g0=gZ
cu:if cA<gY{goto cv
}
bs=g0
cw: *_i32(a,uint32(o)+24)=bs
*_i32(a,uint32(o)+16)=bs&1023
lg= *_i32(a,uint32(f)+112)
cB= *_i32(a,uint32(f)+124)
g1=10
g2=lg+cB*(br>>(uint(g1)%32))+bs>>(uint(g1)%32)
lh= *_i32(a,uint32(f)+4)
if uint32(lh)<=1{goto cx
}
Fn26788(m,g2,cB,gL,bm,f,o+8)
a=m.M
cy:m.G0=o+32
bo=bo+gD
cx=cx+4
cy=cy+1
goto ch
ci:ap=ap+gE
cw=cy
goto cf
cj:gQ=6
gT=gO<<(uint(gQ)%32)
gU=gP<<(uint(gQ)%32)
goto co
ck:iZ=0-int64(uint64(128-dl)>>8)
goto cl
cm:i0=0-int64(uint64(128-dm)>>8)
goto cn
cp:gX=cz
goto cq
cr:br=gV
goto cs
ct:g0=cA
goto cu
cv:bs=gY
goto cw
cx:Fn26783(m,g2,cB,gL,bm,f,o+8)
a=m.M
goto cy
bp:ir=ip
goto bq
br:is=float64(1e-05)
goto bs
bt:ix=iv
goto bu
bv:iy=float64(1e-05)
goto bw
bx:iz=base.F64_mul(base.F64_mul(iu,iu),float64(0.5))
goto by
bz:cC=F
goto bA
cz:c2=bd
c3=bb
c4=bc
goto f
bC:g9=0
base.MemoryFill(m,j,g9,int32(128))
if g5<g4{goto cA
}
ha=g4
cB:iA=base.F64_mul(base.F64_convert_i32_s(ha),float64(0.1))
iB=float64(1)
if base.F64_gt(iA,iB)!=0{goto cC
}
iC=iB
cD:bt=g9
bu=b+96
cE:if bt==128{goto cF
}
lH=int32(*_i16(a,uint32(bu)))
iP=base.F64_convert_i32_s(lH)
lI=int32(*_i16(a,uint32(bu+2)))
iQ=base.F64_convert_i32_s(lI)
iR=base.F64_div(base.F64_sqrt(base.F64_add(base.F64_mul(iP,iP),base.F64_mul(iQ,iQ))),iC)
iS=float64(1)
if base.F64_gt(iR,iS)!=0{goto cG
}
iT=iS
cH: *_f64(a,uint32(bt+j))=iT
bt=bt+8
bu=bu+4
goto cE
cA:ha=g5
goto cB
cC:iC=iA
goto cD
cF:A=g6*g7<<2
hb=0
hc=19
if uint64(2147418112-base.I64_extend_i32_u(hc))<uint64(base.I64_extend_i32_u(A)){i=hb
goto r
}
cG=Fn38022(m,A+hc)
a=m.M
if cG==0{i=hb
goto r
}
hd=(cG+19)& -16
*_i32(a,uint32(hd-4))=cG
i=hd
r:if i==0{goto cI
}
cJ:he=0
hf=base.B2i32(A==he)
if hf==he{goto cK
}
cL:hg=0
hh=35
if uint64(2147418112-base.I64_extend_i32_u(hh))<uint64(base.I64_extend_i32_u(A)){t=hg
goto s
}
cH=Fn38022(m,A+hh)
a=m.M
if cH==0{t=hg
goto s
}
hi=(cH+35)& -32
*_i32(a,uint32(hi-4))=cH
t=hi
s:if t==0{goto cM
}
cN:if hf==0{goto cO
}
cP:hj=W<<1
hk=lj&8
p=g3
aq=g3
cQ:if p!=cC{goto cR
}
if i!=0{goto cS
}
cT:if t!=0{goto cU
}
cV:m.G0=j+160
goto cz
cI:lk= *_i32(a,uint32(r)+uint32(_consts[111]))
Fn26098(m,lk,2,9145360,0)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
goto cJ
cK:base.MemoryFill(m,i,int32(0),A)
goto cL
cM:if i!=0{goto cW
}
cX:ln= *_i32(a,uint32(r)+uint32(_consts[111]))
Fn26098(m,ln,2,9145360,0)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
goto cN
cW:lm= *_i32(a,uint32(i-4))
Fn38023(m,lm)
a=m.M
goto cX
cO:base.MemoryFill(m,t,int32(0),A)
goto cP
t:cO=1
cP=0
cQ=cP
bw=cP
cR=i
cS=cP
cY:if cS==u{goto cZ
}
hH=1
by=g
cT=cR
bz=cQ
cU=hj+aq<<(uint(cO)%32)+cQ<<(uint(hH)%32)
cV=hs<<(uint(cO)%32)+hp<<(uint(cO)%32)+bw<<(uint(hH)%32)
cW=bw+(hp+hs)
c0:if by!=0{goto c1
}
cQ=bz
bw=bw+hl-by
cR=cR+g<<2
cS=cS+1
goto cY
cR:hl= *_i32(a,uint32(e+32+base.B2i32(p!=0)<<2))
hm=r+16+p*1336
hn= *_i32(a,uint32(hm)+8)
u=int32(uint32(g7)>>(uint(hn)%32))
ho= *_i32(a,uint32(hm)+4)
g=int32(uint32(g6)>>(uint(ho)%32))
hp=hl*(u*v)+g*w
lp= *_i32(a,uint32(r)+20)
bv=ho-lp
lq= *_i32(a,uint32(r)+24)
cI=hn-lq
hq=25
if p!=0{goto c2
}
hr=hq
c3:hs= *_i32(a,uint32(e+40+p<<2))
if p!=1{goto t
}
cJ=0
ht=int32(1)<<(uint(cI)%32)
if cJ<ht{goto c4
}
hu=cJ
c5:hv=int32(1)<<(uint(bv)%32)
hw=0
if hw<hv{goto c6
}
hx=hw
c7:hy=g<<(uint(bv)%32)<<2
ar=cJ
c8:if ar==u{goto t
}
as=0
c9:if g!=as{goto da
}
ar=ar+1
goto c8
c2:hr=int32(int64(int32(1)<<(uint(bv+cI)%32))+int64(hq))
goto c3
c4:hu=ht
goto c5
c6:hx=hv
goto c7
da:hz=2
hA=t+g*ar<<2+as<<(uint(hz)%32)
cK=0
cL=i+hy*(ar<<(uint(cI)%32))+as<<(uint(bv)%32)<<(uint(hz)%32)
db:if hu==cK{goto dc
}
cM=hx
cN=cL
dd:if cM!=0{goto de
}
cK=cK+1
cL=hy+cL
goto db
dc:as=as+1
goto c9
de:lr= *_i32(a,uint32(hA))
ls= *_i32(a,uint32(cN))
*_i32(a,uint32(hA))=lr+ls
cM=cM-1
cN=cN+4
goto dd
cS:lt= *_i32(a,uint32(i-4))
Fn38023(m,lt)
a=m.M
goto cT
cU:lu= *_i32(a,uint32(t-4))
Fn38023(m,lu)
a=m.M
goto cV
df:B=hG
hP=hG
dg:if B!=u{goto dh
}
p=p+1
aq=g*u+aq
goto cQ
cZ:hB=2
bx=1
hC=int32(uint32(g)>>(uint(bx)%32))
hD=int32(uint32(u)>>(uint(bx)%32))
hE=g-bx
hF=u-bx
hG=0
goto df
c1:if hk!=0{goto di
}
lx=int32(*_u8(a,uint32(cW)))
ly=int32(*_u8(a,uint32(bz+(aq+W))))
hI=lx
hJ=ly
dj:hK=65535
hL=hI&hK-hJ&hK
hM=hL>>31
hN=hL^hM-hM
*_i32(a,uint32(cT))=hN*hN
hO=2
cX=1
by=by-cX
cT=cT+4
bz=bz+cX
cU=cU+hO
cV=cV+hO
cW=cW+cX
goto c0
di:lv=int32(*_u16(a,uint32(cV)))
lw=int32(*_u16(a,uint32(cU)))
hI=lv
hJ=lw
goto dj
dk:B=B+1
hP=bA
goto dg
dh:bA=hP
C=0
dl:if g==C{goto dk
}
bB= -2
do=0
dm:if bB!=3{goto dn
}
lK= *_f64(a,uint32(j+128+p<<3))
hW=base.I32_div_u_s(C,hC)
hX=2
hY=base.I32_div_u_s(B,hD)
hZ=3
lz=base.I32_div_u_s(B-hY*hD,int32(uint32(u)>>(uint(hB)%32)))
h0=1
lA=base.I32_div_u_s(C-hW*hC,int32(uint32(g)>>(uint(hB)%32)))
h1=hW<<(uint(hX)%32)+hY<<(uint(hZ)%32)+lz<<(uint(h0)%32)+lA
lL= *_f64(a,uint32(j+h1<<(uint(hZ)%32)))
mj=int64(*_u32(a,uint32(t+g*B<<2+C<<(uint(hX)%32))))
h2= *_i32(a,uint32(r)+uint32(_consts[112]))
if 8<h2{goto do
}
h3=0
dp:lB= *_i32(a,uint32(b+32+h1<<2))
iD=base.F64_mul(lK,base.F64_mul(lL,base.F64_add(base.F64_mul(base.F64_mul(base.F64_div(float64(1),base.F64_convert_i32_s(hr)),base.F64_convert_i64_u(int64(uint64(do+mj)>>(uint(base.I64_extend_i32_u(h3))%64)))),float64(0.041666666666666664)),base.F64_mul(base.F64_convert_i32_s(lB),float64(0.008333333333333333)))))
iE=float64(7)
if base.F64_lt(iD,iE)!=0{goto dq
}
dd=iE
dr:if ev!=0{goto ds
}
bI=base.F64_neg(dd)
dq=base.I64_reinterpret_f64(bI)
at=base.I32_wrap_i64(int64(uint64(dq)>>52))&2047
if uint32(at-969)<63{goto dt
}
if uint32(at)<969{goto du
}
if uint32(at)<1033{h4=0
goto u
}
if dq== -4503599627370496{goto dv
}
if at==2047{goto dw
}
if dq<0{goto dx
}
lN=Fn37871(m,0)
a=m.M
D=lN
b:c0=base.I32_trunc_sat_f64_s(base.F64_mul(D,float64(1000)))
dy:bD=bA+aq
h6=aK+bD<<2
lC= *_i32(a,uint32(h6))
if hk!=0{goto dz
}
lE=int32(*_u8(a,uint32(bD+W)))
h7=lE
dA: *_i32(a,uint32(h6))=lC+h7*c0
c1=1
h8=aJ+bD<<(uint(c1)%32)
lF=int32(*_u16(a,uint32(h8)))
lG=lF+c0
*_u16(a,uint32(h8))=uint16(lG)
bA=bA+c1
C=C+c1
goto dl
dn:cY=B+bB
if cY<hF{goto dB
}
hQ=hF
dC:hR=0
if hR<=cY{goto dD
}
hS=hR
dE:bC= -2
dp=do
dF:if bC==3{goto dG
}
cZ=bC+C
if cZ<hE{goto dH
}
hT=hE
dI:hU=0
if hU<=cZ{goto dJ
}
hV=hU
dK:mi=int64(*_u32(a,uint32(i+hS*g<<2+hV<<2)))
bC=bC+1
dp=dp+mi
goto dF
dB:hQ=cY
goto dC
dD:hS=hQ
goto dE
dG:bB=bB+1
do=dp
goto dm
dH:hT=cZ
goto dI
dJ:hV=hT
goto dK
do:h3=h2<<(uint(h0)%32)-16
goto dp
dq:dd=iD
goto dr
ds:c0=base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(base.F32_reinterpret_i32(base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_demote_f64(dd),float32(-1.2102203e+07)))+1065292415),float32(1000)),float32(0.5)))
goto dy
u:lO= *(*float64)(unsafe.Add(a,_consts[113]))
iF= *(*float64)(unsafe.Add(a,_consts[114]))
iG=base.F64_add(base.F64_mul(bI,lO),iF)
iH=base.F64_sub(iG,iF)
lP= *(*float64)(unsafe.Add(a,_consts[115]))
lQ= *(*float64)(unsafe.Add(a,_consts[116]))
au=base.F64_add(base.F64_mul(iH,lP),base.F64_add(base.F64_mul(iH,lQ),bI))
de=base.F64_mul(au,au)
lR= *(*float64)(unsafe.Add(a,_consts[117]))
lS= *(*float64)(unsafe.Add(a,_consts[118]))
lT= *(*float64)(unsafe.Add(a,_consts[119]))
lU= *(*float64)(unsafe.Add(a,_consts[120]))
dr=base.I64_reinterpret_f64(iG)
h5=base.I32_wrap_i64(dr)<<4&2032
lV= *_f64(a,uint32(h5)+uint32(_consts[121]))
df=base.F64_add(base.F64_mul(base.F64_mul(de,de),base.F64_add(base.F64_mul(au,lR),lS)),base.F64_add(base.F64_mul(de,base.F64_add(base.F64_mul(au,lT),lU)),base.F64_add(lV,au)))
mk= *_i64(a,uint32(h5)+uint32(_consts[122]))
ds=mk+dr<<45
if h4==0{goto dL
}
iO=base.F64_reinterpret_i64(ds)
D=base.F64_add(base.F64_mul(iO,df),iO)
goto b
dt:h4=at
goto u
du:D=float64(1)
goto b
dv:D=float64(0)
goto b
dw:D=base.F64_add(bI,float64(1))
goto b
dx:lM=Fn37870(m,0)
a=m.M
D=lM
goto b
dL:if dr&2147483648==0{goto dM
}
dg=base.F64_reinterpret_i64(ds+4602678819172646912)
iJ=base.F64_mul(dg,df)
av=base.F64_add(iJ,dg)
if base.F64_lt(av,float64(1))!=0{goto dN
}
iM=av
dO:iN=base.F64_mul(iM,float64(2.2250738585072014e-308))
dP:D=iN
goto b
dM:iI=base.F64_reinterpret_i64(ds-4544132024016830464)
iN=base.F64_mul(base.F64_add(base.F64_mul(iI,df),iI),float64(5.486124068793689e+303))
goto dP
dN:iK=float64(1)
iL=base.F64_add(av,iK)
iM=base.F64_add(base.F64_add(iL,base.F64_add(base.F64_add(iJ,base.F64_sub(dg,av)),base.F64_add(av,base.F64_sub(iK,iL)))),float64(-1))
goto dO
dz:lD=int32(*_u16(a,uint32(hj+bD<<1)))
h7=lD
goto dA
cG:iT=iR
goto cH
}
func Fn30404(m*base.Module,l0 int32)int32{a:=m.M
var e7,e8,e9,I,bw,N,V,fa,W,fb,fc,v,bx,fd,fe,ff int32
var fg,by,bz,bA,bB,fh,fi,fj,fk,fl,bC,X,bD,O,bE,fm int32
var fn,fo,fp,fq,fr,fs,y,bF,ft,fu,bG,fv,bH,fw,fx,fy int32
var bI,P,fz,Y,fA,fB,Z,fC,fD,aa,fE,fF,bJ,bK,fG,fH int32
var bL,bM,fI,fJ,bN,fK,fL,fM,e,bO,fN,fO,fP,bP,fQ,fR int32
var fS,fT,fU,fV,fW,bQ,ab,fX,bR,fY,fZ,f0,f1,f2,bS,ac int32
var f3,bT,f4,f5,f6,f7,f8,ad,Q,bU,z,f9,ga,gb,bV,bW int32
var gc,gd,bX,bY,bZ,b0,b1,b2,ae,af,b3,A,ge,gf,gg,gh int32
var gi,b4,ag,w,b5,gj,gk,gl,gm,gn,b6,ah,B,b7,F,gp int32
var gq,b8,b9,J,ca,gr,gs,cb,gt,gu,cc,gv,gw,G,cd,gx int32
var gy,gz,j,K,gA,gB,gC,gD,ce,R,cf,gE,cg,gF,gG,gH int32
var gI,ch,gJ,gK,gL,ai,ci,gM,cj,gN,gO,gP,aj,ck,cl,cm int32
var ak,cn,gQ,gR,gS,gT,gU,co,al,gV,cp,gW,gX,gY,gZ,g0 int32
var cq,am,g1,cr,g2,g3,g4,g5,g6,cs,an,ct,H,g7,g8,g9 int32
var ha,cu,hb,hc,ao,cv,hd,he,cw,hf,hg,h,cx,hh,hi,hj int32
var hk,cy,cz,hl,cA,hm,hn,ho,hp,hq,cB,ap,cC,cD,cE,hr int32
var aq,cF,ar,cG,hs,ht,hu,hv,hw,as,cH,C,cI,hx,hy,hz int32
var hA,hB,cJ,at,L,cK,hC,hD,hE,hF,cL,hG,hH,hI,cM,cN int32
var cO,hJ,hK,hL,cP,cQ,cR,cS,au,cT,cU,cV,cW,hM,hN,c int32
var cX,hO,hP,hQ,hR,cY,cZ,hS,c0,hT,hU,hV,hW,hX,c1,av int32
var c2,c3,c4,hY,c5,c6,aw,c7,c8,hZ,h0,h1,h2,h3,c9,ax int32
var da,D,h4,h5,h6,db,h7,h8,h9,ia,ib,dc,ay,az,dd,ic int32
var id,ie,ig,ih,de,aA,aB,df,ii,ij,ik,il,im,dg,aC,aD int32
var dh,in,io,ip,iq,ir,di,aE,aF,dj,is,it,iu,iv,iw,dk int32
var aG,aH,dl,ix,iy,iz,iA,iB,dm,aI,aJ,dn,iC,iD,iE,iF int32
var iG,do,aK,aL,dp,iH,iI,iJ,iK,iL,dq,aM,aN,dr,iM,iN int32
var iO,iP,iQ,ds,aO,aP,dt,iR,iS,iT,iU,iV,du,aQ,aR,dv int32
var iW,iX,iY,iZ,i0,dw,aS,aT,dx,i1,i2,i3,i4,i5,dy,aU int32
var aV,dz,i6,i7,i8,i9,ja,dA,aW,aX,dB,jb,jc,jd,je,jf int32
var dC,aY,aZ,dD,jg,jh,ji,jj,jk,dE,a0,a1,dF,jl,jm,jn int32
var jo,jp,dG,a2,a3,l,jq,jr,n,js,jt,dH,dI,dJ,dK,E int32
var dL,ju,jv,a4,a5,dM,jw,jx,jy,jz,jA,dN,a6,jB,a7,dO int32
var dP,dQ,a8,a9,dR,dS,dT,jC,jD,jE,dU,jF,jG,jH,S,ba int32
var dV,dW,jI,g,jJ,jK,dX,dY,dZ,d0,jL,jM,f,d1,jN,jO int32
var jP,jQ,d2,d3,jR,d4,jS,jT,jU,jV,jW,d5,bb,d6,d7,d8 int32
var jX,d9,ea,bc,eb,ec,jY,jZ,j0,j1,j2,ed,bd,ee,ef,T int32
var j3,be,j4,j5,j6,eg,j7,j8,j9,eh,ei,ej,ka,b,ek,el int32
var em,bf,en,bg,kb,kc,kd,ke,kf,eo,bh,kg,ep,kh,ki,kj int32
var kk,kl,eq,bi,km,bj,kn,ko,er,es,et,bk,eu,bl,kp,kq int32
var kr,ks,kt,ev,bm,ku,bn,kv,ew,ex,ey,bo,bp,k,kw,kx int32
var ky,kz,kA,kB,kC,kD,kE,kF,kG,o,kH,kI,kJ,kK,kL,kM int32
var kN,kO,kP,kQ,p,kR,kS,kT,kU,kV,kW,kX,kY,kZ,k0,q int32
var k1,k2,k3,k4,k5,k6,k7,k8,k9,la,r,lb,lc,ld,le,lf int32
var lg,lh,li,lj,lk,s,ll,lm,ln,lo,lp,lq,lr,ls,lt,lu int32
var t,lv,lw,lx,ly,lz,lA,lB,lC,lD,lE,u,lF,lG,lH,lI int32
var lJ,lK,lL,lM,lN,lO,ez,bq,eA,eB,eC,eD,lP,lQ,U,lR int32
var lS,eE,lT,lU,lV,x,eF,lW,lX,lY,lZ,eG,eH,l1,eI,l2 int32
var l3,l4,l5,l6,eJ,br,l7,eK,l8,l9,eL,eM,ma,mb,mc,eN int32
var md,me,mf,eO,mg,mh,mi,mj,mk,ml,mm,mn,mo,mp,mq,i int32
var eP,mr,ms,mt,mu,eQ,eR,mv,eS,mw,mx,my,mz,mA,eT,bs int32
var eU,mB,eV,mC,mD,mE,mF,mG,mH,mI,eW,bt,mJ,eX,mK,mL int32
var mM,mN,mO,eY,bu,eZ,mP,e0,mQ,mR,mS,e1,e2,d int32
var bv,e3,e4,e5,e6 int64
e7=m.G0
e8=m.G4
if e7-e8<65536{goto l
}
e9=m.G0
I=e9-256
m.G0=I
bw=l0+260
N=l0+244
V=l0+228
fa= *_i32(a,uint32(l0)+416)
W=fa
m:if W!=0{y=W
goto h
}
fb= *_i32(a,uint32(l0)+440)
fc= *_i32(a,uint32(fb)+12)
if fc==0{goto n
}
fq=Fn30401(m,l0)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
if fq==0{goto o
}
fs= *_i32(a,uint32(l0)+416)
y=fs
h:switch y-1{case 0,207,208,209,210,211,212,213,214:goto p
default:case 191,192:goto q
case 193:goto r
case 194:goto s
case 195:goto t
case 196,197,198,199,204,205,206:goto u
case 200:goto v
case 201:goto w
case 202:goto x
case 203:goto y
case 215:goto z
case 216:goto A
case 217:goto B
case 218:goto C
case 219:goto D
case 220:goto E
case 223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238:goto F
case 253:goto G
}
eE= *_i32(a,uint32(l0))
*_i32(a,uint32(eE)+24)=y
*_i32(a,uint32(eE)+20)=68
lT= *_i32(a,uint32(l0))
lU= *_i32(a,uint32(lT))
m.T0[lU].(func(*base.Module,int32))(m,l0)
a=m.M
lV=m.ExcPending
if lV!=0{goto a
}
d:e2=0
*_i32(a,uint32(l0)+416)=e2
W=e2
goto m
l:base.Wasm_trap_unreachable()
for{}
H:m.G0=I+256
return d
b:goto H
n:v= *_i32(a,uint32(l0)+24)
bx= *_i32(a,uint32(v)+4)
if bx==0{goto I
}
by=bx
J:bz= *_i32(a,uint32(v))
bA=int32(*_u8(a,uint32(bz)))
bB=by-1
if bB!=0{goto K
}
fh= *_i32(a,uint32(v)+12)
fi=m.T0[fh].(func(*base.Module,int32)int32)(m,l0)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if fi==0{goto L
}
fk= *_i32(a,uint32(v)+4)
fl= *_i32(a,uint32(v))
bC=fk
X=fl
M:bD=1
O=int32(*_u8(a,uint32(X)))
if base.B2i32(bA==255)&base.B2i32(O==216)==0{goto N
}
O: *_i32(a,uint32(v)+4)=bC-bD
*_i32(a,uint32(v))=X+bD
*_i32(a,uint32(l0)+416)=O
y=O
goto h
I:fd= *_i32(a,uint32(v)+12)
fe=m.T0[fd].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe==0{goto P
}
fg= *_i32(a,uint32(v)+4)
by=fg
goto J
a:return 0
P:d=0
goto b
K:bC=bB
X=bz+1
goto M
L:d=0
goto b
N:bE= *_i32(a,uint32(l0))
*_i32(a,uint32(bE)+24)=bA
*_i32(a,uint32(bE)+20)=53
fm= *_i32(a,uint32(l0))
*_i32(a,uint32(fm)+28)=O
fn= *_i32(a,uint32(l0))
fo= *_i32(a,uint32(fn))
m.T0[fo].(func(*base.Module,int32))(m,l0)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
goto O
o:d=0
goto b
E:i= *_i32(a,uint32(l0)+24)
eP= *_i32(a,uint32(i)+4)
if eP==0{goto Q
}
eQ=eP
R:eR= *_i32(a,uint32(i))
mv=int32(*_u8(a,uint32(eR)))
eS=eQ-1
if eS!=0{goto S
}
mw= *_i32(a,uint32(i)+12)
mx=m.T0[mw].(func(*base.Module,int32)int32)(m,l0)
a=m.M
my=m.ExcPending
if my!=0{goto a
}
if mx==0{goto T
}
mz= *_i32(a,uint32(i)+4)
mA= *_i32(a,uint32(i))
eT=mz
bs=mA
U:eU=eT-1
mB=int32(*_u8(a,uint32(bs)))
if mB|mv<<8!=4{goto V
}
W:if eU!=0{goto X
}
mE= *_i32(a,uint32(i)+12)
mF=m.T0[mE].(func(*base.Module,int32)int32)(m,l0)
a=m.M
mG=m.ExcPending
if mG!=0{goto a
}
if mF==0{goto Y
}
mH= *_i32(a,uint32(i)+4)
mI= *_i32(a,uint32(i))
eW=mH
bt=mI
Z:mJ=int32(*_u8(a,uint32(bt)))
eX=eW-1
if eX!=0{goto aa
}
mK= *_i32(a,uint32(i)+12)
mL=m.T0[mK].(func(*base.Module,int32)int32)(m,l0)
a=m.M
mM=m.ExcPending
if mM!=0{goto a
}
if mL==0{goto ab
}
mN= *_i32(a,uint32(i)+4)
mO= *_i32(a,uint32(i))
eY=mN
bu=mO
ac:eZ= *_i32(a,uint32(l0))
mP=int32(*_u8(a,uint32(bu)))
e0=mP|mJ<<8
*_i32(a,uint32(eZ)+24)=e0
*_i32(a,uint32(eZ)+20)=82
mQ= *_i32(a,uint32(l0))
mR= *_i32(a,uint32(mQ)+4)
m.T0[mR].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
e1=1
*_i32(a,uint32(i)+4)=eY-e1
*_i32(a,uint32(i))=bu+e1
*_i32(a,uint32(l0)+276)=e0
goto d
F:mn= *_i32(a,uint32(l0)+440)
mo= *_i32(a,uint32(mn+y<<2-864))
mp=m.T0[mo].(func(*base.Module,int32)int32)(m,l0)
a=m.M
mq=m.ExcPending
if mq!=0{goto a
}
if mp!=0{goto d
}
d=0
goto b
G:mj= *_i32(a,uint32(l0)+440)
mk= *_i32(a,uint32(mj)+28)
ml=m.T0[mk].(func(*base.Module,int32)int32)(m,l0)
a=m.M
mm=m.ExcPending
if mm!=0{goto a
}
if ml!=0{goto d
}
d=0
goto b
p:eO= *_i32(a,uint32(l0))
*_i32(a,uint32(eO)+24)=y
*_i32(a,uint32(eO)+20)=92
mg= *_i32(a,uint32(l0))
mh= *_i32(a,uint32(mg)+4)
m.T0[mh].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
mi=m.ExcPending
if mi!=0{goto a
}
goto d
D:x= *_i32(a,uint32(l0)+24)
eF= *_i32(a,uint32(x)+4)
if eF==0{goto ad
}
eG=eF
ae:eH= *_i32(a,uint32(x))
l1=int32(*_u8(a,uint32(eH)))
eI=eG-1
if eI!=0{goto af
}
l2= *_i32(a,uint32(x)+12)
l3=m.T0[l2].(func(*base.Module,int32)int32)(m,l0)
a=m.M
l4=m.ExcPending
if l4!=0{goto a
}
if l3==0{goto ag
}
l5= *_i32(a,uint32(x)+4)
l6= *_i32(a,uint32(x))
eJ=l5
br=l6
ah:l7=int32(*_u8(a,uint32(br)))
eK= *_i32(a,uint32(l0))
l8= *_i32(a,uint32(l0)+416)
*_i32(a,uint32(eK)+24)=l8
*_i32(a,uint32(eK)+20)=91
l9= *_i32(a,uint32(l0))
eL=l7|l1<<8
eM=eL-2
*_i32(a,uint32(l9)+28)=eM
ma= *_i32(a,uint32(l0))
mb= *_i32(a,uint32(ma)+4)
m.T0[mb].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
mc=m.ExcPending
if mc!=0{goto a
}
eN=1
*_i32(a,uint32(x)+4)=eJ-eN
*_i32(a,uint32(x))=br+eN
if uint32(eL)<3{goto d
}
md= *_i32(a,uint32(l0)+24)
me= *_i32(a,uint32(md)+16)
m.T0[me].(func(*base.Module,int32,int32))(m,l0,eM)
a=m.M
mf=m.ExcPending
if mf!=0{goto a
}
goto d
q:U=0
lR=Fn30407(m,l0,U,U,U)
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
if lR!=0{goto d
}
d=U
goto b
c:d=0
goto b
C:f= *_i32(a,uint32(l0)+24)
d1= *_i32(a,uint32(f)+4)
if d1==0{goto ai
}
d2=d1
aj:d3= *_i32(a,uint32(f))
jR=int32(*_u8(a,uint32(d3)))
d4=d2-1
if d4!=0{goto ak
}
jS= *_i32(a,uint32(f)+12)
jT=m.T0[jS].(func(*base.Module,int32)int32)(m,l0)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
if jT==0{goto al
}
jV= *_i32(a,uint32(f)+4)
jW= *_i32(a,uint32(f))
d5=jV
bb=jW
am:d6=1
d7=bb+d6
d8=d5-d6
jX=int32(*_u8(a,uint32(bb)))
d9=jX|jR<<8
ea=d9-2
if 3<=uint32(d9){goto an
}
eA=d8
eB=d7
eC=ea
ao:if eC!=0{goto ap
}
aq: *_i32(a,uint32(f)+4)=eA
*_i32(a,uint32(f))=eB
goto d
t:c= *_i32(a,uint32(l0)+24)
cX= *_i32(a,uint32(c)+4)
if cX==0{goto ar
}
cY=cX
as:cZ= *_i32(a,uint32(c))
hS=int32(*_u8(a,uint32(cZ)))
c0=cY-1
if c0!=0{goto at
}
hT= *_i32(a,uint32(c)+12)
hU=m.T0[hT].(func(*base.Module,int32)int32)(m,l0)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
if hU==0{goto c
}
hW= *_i32(a,uint32(c)+4)
hX= *_i32(a,uint32(c))
c1=hW
av=hX
au:c2=1
c3=av+c2
c4=c1-c2
hY=int32(*_u8(a,uint32(av)))
c5=hY|hS<<8
c6=c5-2
if 19<=uint32(c5){goto av
}
dX=c4
dY=c3
dZ=c6
aw:if dZ!=0{goto ax
}
ay: *_i32(a,uint32(c)+4)=dX
*_i32(a,uint32(c))=dY
goto d
y:h= *_i32(a,uint32(l0)+24)
cx= *_i32(a,uint32(h)+4)
if cx==0{goto az
}
cy=cx
aA:cz= *_i32(a,uint32(h))
hl=int32(*_u8(a,uint32(cz)))
cA=cy-1
if cA!=0{goto aB
}
hm= *_i32(a,uint32(h)+12)
hn=m.T0[hm].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if hn==0{goto aC
}
hp= *_i32(a,uint32(h)+4)
hq= *_i32(a,uint32(h))
cB=hp
ap=hq
aD:cC=1
cD=ap+cC
cE=cB-cC
hr=int32(*_u8(a,uint32(ap)))
aq=hr|hl<<8
if 3<=uint32(aq){goto aE
}
cT=cD
cU=cE
cV=aq
aF:if cV!=2{goto aG
}
aH: *_i32(a,uint32(h)+4)=cU
*_i32(a,uint32(h))=cT
goto d
A:cw= *_i32(a,uint32(l0))
*_i32(a,uint32(cw)+20)=85
hf= *_i32(a,uint32(cw)+4)
m.T0[hf].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
*_i32(a,uint32(l0)+416)=0
d=2
goto b
B:e= *_i32(a,uint32(l0)+24)
bO= *_i32(a,uint32(e)+4)
fN= *_i32(a,uint32(e))
fO= *_i32(a,uint32(l0)+440)
fP= *_i32(a,uint32(fO)+16)
if fP==0{goto aI
}
aJ:if bO==0{goto aK
}
bQ=bO
ab=fN
aL:fX=int32(*_u8(a,uint32(ab)))
bR=bQ-1
if bR!=0{goto aM
}
fY= *_i32(a,uint32(e)+12)
fZ=m.T0[fY].(func(*base.Module,int32)int32)(m,l0)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
if fZ==0{goto aN
}
f1= *_i32(a,uint32(e)+4)
f2= *_i32(a,uint32(e))
bS=f1
ac=f2
aO:f3=int32(*_u8(a,uint32(ac)))
bT=bS-1
if bT!=0{goto aP
}
f4= *_i32(a,uint32(e)+12)
f5=m.T0[f4].(func(*base.Module,int32)int32)(m,l0)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
if f5==0{goto aQ
}
f7= *_i32(a,uint32(e)+4)
f8= *_i32(a,uint32(e))
ad=f7
Q=f8
aR:bU= *_i32(a,uint32(l0))
z=int32(*_u8(a,uint32(Q)))
*_i32(a,uint32(bU)+24)=z
*_i32(a,uint32(bU)+20)=103
f9= *_i32(a,uint32(l0))
ga= *_i32(a,uint32(f9)+4)
m.T0[ga].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
if z<<1+6!=fX<<8|f3{goto i
}
if uint32((z-5)&255)<252{goto i
}
e5=0
*_i64(a,uint32(l0)+332)=e5
*_i32(a,uint32(l0)+328)=z
*_i64(a,uint32(l0)+340)=e5
bV=1
b0=ad-bV
b1=Q+bV
aS:b2=l0+336
ae=l0+332
af=b0
b3=b1
A=0
aT:if af==0{goto aU
}
b4=af
ag=b3
aV:w=int32(*_u8(a,uint32(ag)))
b5=b4-1
if b5!=0{goto aW
}
gj= *_i32(a,uint32(e)+12)
gk=m.T0[gj].(func(*base.Module,int32)int32)(m,l0)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
if gk==0{goto aX
}
gm= *_i32(a,uint32(e)+4)
gn= *_i32(a,uint32(e))
b6=gm
ah=gn
aY:B= *_i32(a,uint32(l0)+216)
b7=int32(*_u8(a,uint32(ah)))
F= *_i32(a,uint32(l0)+36)
if F<=0{goto aZ
}
gp= *_i32(a,uint32(B))
if gp!=w{goto j
}
gq= *_i32(a,uint32(ae))
if gq!=0{goto j
}
j=B
f: *_i32(a,uint32(j)+24)=b7&15
*_i32(a,uint32(j)+20)=int32(uint32(b7)>>4)
K= *_i32(a,uint32(l0))
*_i32(a,uint32(K)+24)=w
gA= *_i32(a,uint32(j)+20)
*_i32(a,uint32(K)+28)=gA
*_i32(a,uint32(ae+A<<2))=j
*_i32(a,uint32(K)+20)=104
gB= *_i32(a,uint32(j)+24)
*_i32(a,uint32(K)+32)=gB
gC= *_i32(a,uint32(K)+4)
m.T0[gC].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
if A==0{goto g
}
ce=0
if A!=1{goto a0
}
ci=ce
a1:gM= *_i32(a,uint32(ae+ci<<2))
if gM!=j{goto g
}
cj= *_i32(a,uint32(l0))
*_i32(a,uint32(cj)+24)=w
*_i32(a,uint32(cj)+20)=5
gN= *_i32(a,uint32(l0))
gO= *_i32(a,uint32(gN))
m.T0[gO].(func(*base.Module,int32))(m,l0)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
g:aj=1
ck=ah+aj
cl=b6-aj
cm=A+aj
if cm!=z{af=cl
b3=ck
A=cm
goto aT
}
ak=cl
cn=ck
a2:if ak==0{goto a3
}
co=ak
al=cn
a4:gV=int32(*_u8(a,uint32(al)))
*_i32(a,uint32(l0)+400)=gV
cp=co-1
if cp!=0{goto a5
}
gW= *_i32(a,uint32(e)+12)
gX=m.T0[gW].(func(*base.Module,int32)int32)(m,l0)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
if gX==0{goto a6
}
gZ= *_i32(a,uint32(e)+4)
g0= *_i32(a,uint32(e))
cq=gZ
am=g0
a7:g1=int32(*_u8(a,uint32(am)))
*_i32(a,uint32(l0)+404)=g1
cr=cq-1
if cr!=0{goto a8
}
g2= *_i32(a,uint32(e)+12)
g3=m.T0[g2].(func(*base.Module,int32)int32)(m,l0)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
if g3==0{goto a9
}
g5= *_i32(a,uint32(e)+4)
g6= *_i32(a,uint32(e))
cs=g5
an=g6
ba:ct=int32(*_u8(a,uint32(an)))
*_i32(a,uint32(l0)+412)=ct&15
*_i32(a,uint32(l0)+408)=int32(uint32(ct)>>4)
H= *_i32(a,uint32(l0))
g7= *_i32(a,uint32(l0)+400)
*_i32(a,uint32(H)+24)=g7
g8= *_i32(a,uint32(l0)+404)
*_i32(a,uint32(H)+28)=g8
g9= *_i32(a,uint32(l0)+408)
*_i32(a,uint32(H)+32)=g9
*_i32(a,uint32(H)+20)=105
ha= *_i32(a,uint32(l0)+412)
*_i32(a,uint32(H)+36)=ha
cu=1
hb= *_i32(a,uint32(H)+4)
m.T0[hb].(func(*base.Module,int32,int32))(m,l0,cu)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
ao=1
*_i32(a,uint32(e)+4)=cs-ao
*_i32(a,uint32(e))=an+ao
cv=0
*_i32(a,uint32(l0)+416)=cv
hd= *_i32(a,uint32(l0)+440)
*_i32(a,uint32(hd)+20)=cv
he= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=he+ao
d=cu
goto b
u:bN= *_i32(a,uint32(l0))
*_i32(a,uint32(bN)+24)=y
*_i32(a,uint32(bN)+20)=60
fK= *_i32(a,uint32(l0))
fL= *_i32(a,uint32(fK))
m.T0[fL].(func(*base.Module,int32))(m,l0)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
goto d
x:bL=0
bM=1
fI=Fn30407(m,l0,bL,bM,bM)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
if fI!=0{goto d
}
d=bL
goto b
w:bJ=0
bK=1
fG=Fn30407(m,l0,bK,bJ,bK)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
if fG!=0{goto d
}
d=bJ
goto b
v:aa=0
fE=Fn30407(m,l0,aa,aa,1)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
if fE!=0{goto d
}
d=aa
goto b
s:Z=0
fC=Fn30407(m,l0,Z,1,Z)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
if fC!=0{goto d
}
d=Z
goto b
r:Y=0
fA=Fn30407(m,l0,1,Y,Y)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA!=0{goto d
}
d=Y
goto b
z:bF= *_i32(a,uint32(l0))
*_i32(a,uint32(bF)+20)=102
ft= *_i32(a,uint32(bF)+4)
m.T0[ft].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
bG= *_i32(a,uint32(l0)+440)
fv= *_i32(a,uint32(bG)+12)
if fv!=0{goto bb
}
bI=bG
bc:bv=0
*_i64(a,uint32(V)+8)=bv
*_i64(a,uint32(V))=bv
e3=72340172838076673
*_i64(a,uint32(N))=e3
*_i64(a,uint32(N)+8)=e3
e4=361700864190383365
*_i64(a,uint32(bw))=e4
*_i64(a,uint32(bw)+8)=e4
P=0
*_i32(a,uint32(l0)+300)=P
*_i32(a,uint32(l0)+40)=P
*_u8(a,uint32(l0)+296)=uint8(P)
*_i64(a,uint32(l0)+288)=65537
*_u8(a,uint32(l0)+286)=uint8(P)
fz=257
*_u16(a,uint32(l0)+284)=uint16(fz)
*_i64(a,uint32(l0)+276)=bv
*_i32(a,uint32(bI)+12)=1
goto d
bb:bH= *_i32(a,uint32(l0))
*_i32(a,uint32(bH)+20)=61
fw= *_i32(a,uint32(bH))
m.T0[fw].(func(*base.Module,int32))(m,l0)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
fy= *_i32(a,uint32(l0)+440)
bI=fy
goto bc
aI:bP= *_i32(a,uint32(l0))
*_i32(a,uint32(bP)+20)=62
fQ= *_i32(a,uint32(bP))
m.T0[fQ].(func(*base.Module,int32))(m,l0)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
goto aJ
aK:fS= *_i32(a,uint32(e)+12)
fT=m.T0[fS].(func(*base.Module,int32)int32)(m,l0)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
if fT!=0{fV= *_i32(a,uint32(e))
fW= *_i32(a,uint32(e)+4)
bQ=fW
ab=fV
goto aL
}
d=0
goto b
aM:bS=bR
ac=ab+1
goto aO
aN:d=0
goto b
aP:ad=bT
Q=ac+1
goto aR
aQ:d=0
goto b
i:bW= *_i32(a,uint32(l0))
*_i32(a,uint32(bW)+20)=11
gc= *_i32(a,uint32(bW))
m.T0[gc].(func(*base.Module,int32))(m,l0)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
e6=0
*_i64(a,uint32(l0)+332)=e6
*_i32(a,uint32(l0)+328)=z
*_i64(a,uint32(l0)+340)=e6
bX=1
bY=Q+bX
bZ=ad-bX
if z==0{ak=bZ
cn=bY
goto a2
}
b0=bZ
b1=bY
goto aS
aU:ge= *_i32(a,uint32(e)+12)
gf=m.T0[ge].(func(*base.Module,int32)int32)(m,l0)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if gf!=0{gh= *_i32(a,uint32(e))
gi= *_i32(a,uint32(e)+4)
b4=gi
ag=gh
goto aV
}
d=0
goto b
aW:b6=b5
ah=ag+1
goto aY
aX:d=0
goto b
e:cd= *_i32(a,uint32(l0))
*_i32(a,uint32(cd)+24)=w
*_i32(a,uint32(cd)+20)=5
gx= *_i32(a,uint32(l0))
gy= *_i32(a,uint32(gx))
m.T0[gy].(func(*base.Module,int32))(m,l0)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
j=G
goto f
aZ:G=B
goto e
j:b8=4
if b8<=F{goto bd
}
b9=F
be:J=B+b9*84
if F==1{G=J
goto e
}
ca=B+84
gr= *_i32(a,uint32(ca))
if w==gr{goto bf
}
bg:if F==2{G=J
goto e
}
cb=B+168
gt= *_i32(a,uint32(cb))
if w==gt{goto bh
}
bi:if F==3{G=J
goto e
}
cc=B+252
gv= *_i32(a,uint32(cc))
if gv!=w{G=J
goto e
}
gw= *_i32(a,uint32(l0)+344)
if gw==0{j=cc
goto f
}
G=J
goto e
bd:b9=b8
goto be
bf:gs= *_i32(a,uint32(b2))
if gs==0{j=ca
goto f
}
goto bg
bh:gu= *_i32(a,uint32(l0)+340)
if gu==0{j=cb
goto f
}
goto bi
a0:R=b2
cf=ce
bj:gE= *_i32(a,uint32(R-4))
if j==gE{goto bk
}
bl:gI= *_i32(a,uint32(R))
if j==gI{goto bm
}
bn:ai=cf+2
if A&-2!=ai{R=R+8
cf=ai
goto bj
}
if A&1==0{goto g
}
ci=ai
goto a1
bk:cg= *_i32(a,uint32(l0))
*_i32(a,uint32(cg)+24)=w
*_i32(a,uint32(cg)+20)=5
gF= *_i32(a,uint32(l0))
gG= *_i32(a,uint32(gF))
m.T0[gG].(func(*base.Module,int32))(m,l0)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
goto bl
bm:ch= *_i32(a,uint32(l0))
*_i32(a,uint32(ch)+24)=w
*_i32(a,uint32(ch)+20)=5
gJ= *_i32(a,uint32(l0))
gK= *_i32(a,uint32(gJ))
m.T0[gK].(func(*base.Module,int32))(m,l0)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
goto bn
a3:gQ= *_i32(a,uint32(e)+12)
gR=m.T0[gQ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
if gR!=0{gT= *_i32(a,uint32(e))
gU= *_i32(a,uint32(e)+4)
co=gU
al=gT
goto a4
}
d=0
goto b
a5:cq=cp
am=al+1
goto a7
a6:d=0
goto b
a8:cs=cr
an=am+1
goto ba
a9:d=0
goto b
az:hh= *_i32(a,uint32(h)+12)
hi=m.T0[hh].(func(*base.Module,int32)int32)(m,l0)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
if hi!=0{hk= *_i32(a,uint32(h)+4)
cy=hk
goto aA
}
d=0
goto b
aB:cB=cA
ap=cz+1
goto aD
aC:d=0
goto b
aE:cF=cD
ar=cE
cG=aq
bo:if ar==0{goto bp
}
as=cF
cH=ar
bq:C=int32(*_u8(a,uint32(as)))
cI=cH-1
if cI!=0{goto br
}
hx= *_i32(a,uint32(h)+12)
hy=m.T0[hx].(func(*base.Module,int32)int32)(m,l0)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
if hy==0{goto bs
}
hA= *_i32(a,uint32(h)+4)
hB= *_i32(a,uint32(h))
cJ=hA
at=hB
bt:L=int32(*_u8(a,uint32(at)))
cK= *_i32(a,uint32(l0))
*_i32(a,uint32(cK)+24)=C
*_i32(a,uint32(cK)+20)=79
hC= *_i32(a,uint32(l0))
*_i32(a,uint32(hC)+28)=L
hD= *_i32(a,uint32(l0))
hE= *_i32(a,uint32(hD)+4)
m.T0[hE].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
if 32<=uint32(C){goto bu
}
if uint32(C)<16{goto bv
}
bw: *_u8(a,uint32(C+N))=uint8(L)
k:cP=1
cQ=at+cP
cR=cJ-cP
cS=2
au=cG-cS
if uint32(cS)<uint32(au){cF=cQ
ar=cR
cG=au
goto bo
}
cT=cQ
cU=cR
cV=au
goto aF
bp:hs= *_i32(a,uint32(h)+12)
ht=m.T0[hs].(func(*base.Module,int32)int32)(m,l0)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
if ht!=0{hv= *_i32(a,uint32(h))
hw= *_i32(a,uint32(h)+4)
as=hv
cH=hw
goto bq
}
d=0
goto b
br:cJ=cI
at=as+1
goto bt
bs:d=0
goto b
bv:cM=int32(uint32(L)>>4)
*_u8(a,uint32(C+N))=uint8(cM)
cN=L&15
*_u8(a,uint32(C+V))=uint8(cN)
if uint32(cN)<=uint32(cM){goto k
}
cO= *_i32(a,uint32(l0))
*_i32(a,uint32(cO)+24)=L
*_i32(a,uint32(cO)+20)=29
hJ= *_i32(a,uint32(l0))
hK= *_i32(a,uint32(hJ))
m.T0[hK].(func(*base.Module,int32))(m,l0)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
goto k
bu:cL= *_i32(a,uint32(l0))
*_i32(a,uint32(cL)+24)=C
*_i32(a,uint32(cL)+20)=28
hG= *_i32(a,uint32(l0))
hH= *_i32(a,uint32(hG))
m.T0[hH].(func(*base.Module,int32))(m,l0)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
goto bw
aG:cW= *_i32(a,uint32(l0))
*_i32(a,uint32(cW)+20)=11
hM= *_i32(a,uint32(cW))
m.T0[hM].(func(*base.Module,int32))(m,l0)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
goto aH
ar:hO= *_i32(a,uint32(c)+12)
hP=m.T0[hO].(func(*base.Module,int32)int32)(m,l0)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
if hP==0{goto c
}
hR= *_i32(a,uint32(c)+4)
cY=hR
goto as
at:c1=c0
av=cZ+1
goto au
av:aw=c4
c7=c3
c8=c6
bx:if aw==0{goto by
}
c9=aw
ax=c7
bz:da= *_i32(a,uint32(l0))
D=int32(*_u8(a,uint32(ax)))
*_i32(a,uint32(da)+24)=D
*_i32(a,uint32(da)+20)=80
h4= *_i32(a,uint32(l0))
h5= *_i32(a,uint32(h4)+4)
m.T0[h5].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
db=c9-1
if db!=0{goto bA
}
h7= *_i32(a,uint32(c)+12)
h8=m.T0[h7].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
if h8==0{goto c
}
ia= *_i32(a,uint32(c)+4)
ib= *_i32(a,uint32(c))
dc=ia
ay=ib
bB:az=int32(*_u8(a,uint32(ay)))
dd=dc-1
if dd!=0{goto bC
}
ic= *_i32(a,uint32(c)+12)
id=m.T0[ic].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
if id==0{goto c
}
ig= *_i32(a,uint32(c)+4)
ih= *_i32(a,uint32(c))
de=ig
aA=ih
bD:aB=int32(*_u8(a,uint32(aA)))
df=de-1
if df!=0{goto bE
}
ii= *_i32(a,uint32(c)+12)
ij=m.T0[ii].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
if ij==0{goto c
}
il= *_i32(a,uint32(c)+4)
im= *_i32(a,uint32(c))
dg=il
aC=im
bF:aD=int32(*_u8(a,uint32(aC)))
dh=dg-1
if dh!=0{goto bG
}
in= *_i32(a,uint32(c)+12)
io=m.T0[in].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
if io==0{goto c
}
iq= *_i32(a,uint32(c)+4)
ir= *_i32(a,uint32(c))
di=iq
aE=ir
bH:aF=int32(*_u8(a,uint32(aE)))
dj=di-1
if dj!=0{goto bI
}
is= *_i32(a,uint32(c)+12)
it=m.T0[is].(func(*base.Module,int32)int32)(m,l0)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
if it==0{goto c
}
iv= *_i32(a,uint32(c)+4)
iw= *_i32(a,uint32(c))
dk=iv
aG=iw
bJ:aH=int32(*_u8(a,uint32(aG)))
dl=dk-1
if dl!=0{goto bK
}
ix= *_i32(a,uint32(c)+12)
iy=m.T0[ix].(func(*base.Module,int32)int32)(m,l0)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
if iy==0{goto c
}
iA= *_i32(a,uint32(c)+4)
iB= *_i32(a,uint32(c))
dm=iA
aI=iB
bL:aJ=int32(*_u8(a,uint32(aI)))
dn=dm-1
if dn!=0{goto bM
}
iC= *_i32(a,uint32(c)+12)
iD=m.T0[iC].(func(*base.Module,int32)int32)(m,l0)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
if iD==0{goto c
}
iF= *_i32(a,uint32(c)+4)
iG= *_i32(a,uint32(c))
do=iF
aK=iG
bN:aL=int32(*_u8(a,uint32(aK)))
dp=do-1
if dp!=0{goto bO
}
iH= *_i32(a,uint32(c)+12)
iI=m.T0[iH].(func(*base.Module,int32)int32)(m,l0)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
if iI==0{goto c
}
iK= *_i32(a,uint32(c)+4)
iL= *_i32(a,uint32(c))
dq=iK
aM=iL
bP:aN=int32(*_u8(a,uint32(aM)))
dr=dq-1
if dr!=0{goto bQ
}
iM= *_i32(a,uint32(c)+12)
iN=m.T0[iM].(func(*base.Module,int32)int32)(m,l0)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
if iN==0{goto c
}
iP= *_i32(a,uint32(c)+4)
iQ= *_i32(a,uint32(c))
ds=iP
aO=iQ
bR:aP=int32(*_u8(a,uint32(aO)))
dt=ds-1
if dt!=0{goto bS
}
iR= *_i32(a,uint32(c)+12)
iS=m.T0[iR].(func(*base.Module,int32)int32)(m,l0)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
if iS==0{goto c
}
iU= *_i32(a,uint32(c)+4)
iV= *_i32(a,uint32(c))
du=iU
aQ=iV
bT:aR=int32(*_u8(a,uint32(aQ)))
dv=du-1
if dv!=0{goto bU
}
iW= *_i32(a,uint32(c)+12)
iX=m.T0[iW].(func(*base.Module,int32)int32)(m,l0)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
if iX==0{goto c
}
iZ= *_i32(a,uint32(c)+4)
i0= *_i32(a,uint32(c))
dw=iZ
aS=i0
bV:aT=int32(*_u8(a,uint32(aS)))
dx=dw-1
if dx!=0{goto bW
}
i1= *_i32(a,uint32(c)+12)
i2=m.T0[i1].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
if i2==0{goto c
}
i4= *_i32(a,uint32(c)+4)
i5= *_i32(a,uint32(c))
dy=i4
aU=i5
bX:aV=int32(*_u8(a,uint32(aU)))
dz=dy-1
if dz!=0{goto bY
}
i6= *_i32(a,uint32(c)+12)
i7=m.T0[i6].(func(*base.Module,int32)int32)(m,l0)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
if i7==0{goto c
}
i9= *_i32(a,uint32(c)+4)
ja= *_i32(a,uint32(c))
dA=i9
aW=ja
bZ:aX=int32(*_u8(a,uint32(aW)))
dB=dA-1
if dB!=0{goto b0
}
jb= *_i32(a,uint32(c)+12)
jc=m.T0[jb].(func(*base.Module,int32)int32)(m,l0)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
if jc==0{goto c
}
je= *_i32(a,uint32(c)+4)
jf= *_i32(a,uint32(c))
dC=je
aY=jf
b1:aZ=int32(*_u8(a,uint32(aY)))
dD=dC-1
if dD!=0{goto b2
}
jg= *_i32(a,uint32(c)+12)
jh=m.T0[jg].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
if jh==0{goto c
}
jj= *_i32(a,uint32(c)+4)
jk= *_i32(a,uint32(c))
dE=jj
a0=jk
b3:a1=int32(*_u8(a,uint32(a0)))
dF=dE-1
if dF!=0{goto b4
}
jl= *_i32(a,uint32(c)+12)
jm=m.T0[jl].(func(*base.Module,int32)int32)(m,l0)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
if jm==0{goto c
}
jo= *_i32(a,uint32(c)+4)
jp= *_i32(a,uint32(c))
dG=jo
a2=jp
b5:a3=int32(*_u8(a,uint32(a2)))
l= *_i32(a,uint32(l0))
*_i32(a,uint32(l)+52)=aN
*_i32(a,uint32(l)+48)=aL
*_i32(a,uint32(l)+44)=aJ
*_i32(a,uint32(l)+40)=aH
*_i32(a,uint32(l)+36)=aF
*_i32(a,uint32(l)+32)=aD
*_i32(a,uint32(l)+28)=aB
*_i32(a,uint32(l)+24)=az
*_i32(a,uint32(l)+20)=86
jq= *_i32(a,uint32(l)+4)
m.T0[jq].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
n= *_i32(a,uint32(l0))
*_i32(a,uint32(n)+52)=a3
*_i32(a,uint32(n)+48)=a1
*_i32(a,uint32(n)+44)=aZ
*_i32(a,uint32(n)+40)=aX
*_i32(a,uint32(n)+36)=aV
*_i32(a,uint32(n)+32)=aT
*_i32(a,uint32(n)+28)=aR
*_i32(a,uint32(n)+24)=aP
*_i32(a,uint32(n)+20)=86
js= *_i32(a,uint32(n)+4)
m.T0[js].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
dH=c8-17
dI=1
dJ=a2+dI
dK=dG-dI
E=a3+(az+aB+aD+aF+aH+aJ+aL+aN+aP+aR+aT+aV+aX+aZ+a1)
if base.B2i32(uint32(E)<=256)&base.B2i32(uint32(E)<=uint32(dH))==0{goto b6
}
if E==0{a8=dK
a9=dJ
goto b7
}
b8:a4=dK
a5=0
dM=dJ
b9:if a4==0{goto ca
}
dN=a4
a6=dM
cb:jB=int32(*_u8(a,uint32(a6)))
*_u8(a,uint32(a5+I))=uint8(jB)
a7=1
dO=a6+a7
dP=dN-a7
dQ=a5+a7
if uint32(dQ)<uint32(E){a4=dP
a5=dQ
dM=dO
goto b9
}
a8=dP
a9=dO
b7:dR=256-E
if dR!=0{goto cc
}
cd:if D&16!=0{goto ce
}
if 4<=uint32(D){goto cf
}
cg:S=l0+180+D<<2
ch:ba=dH-E
dV= *_i32(a,uint32(S))
if dV==0{goto ci
}
g=dV
cj: *_u8(a,uint32(g)+16)=uint8(a3)
*_u8(a,uint32(g)+15)=uint8(a1)
*_u8(a,uint32(g)+14)=uint8(aZ)
*_u8(a,uint32(g)+13)=uint8(aX)
*_u8(a,uint32(g)+12)=uint8(aV)
*_u8(a,uint32(g)+11)=uint8(aT)
*_u8(a,uint32(g)+10)=uint8(aR)
*_u8(a,uint32(g)+9)=uint8(aP)
*_u8(a,uint32(g)+8)=uint8(aN)
*_u8(a,uint32(g)+7)=uint8(aL)
*_u8(a,uint32(g)+6)=uint8(aJ)
*_u8(a,uint32(g)+5)=uint8(aH)
*_u8(a,uint32(g)+4)=uint8(aF)
*_u8(a,uint32(g)+3)=uint8(aD)
*_u8(a,uint32(g)+2)=uint8(aB)
*_u8(a,uint32(g)+1)=uint8(az)
jJ=0
*_u8(a,uint32(g))=uint8(jJ)
jK= *_i32(a,uint32(S))
base.MemoryCopy(m,jK+17,I,int32(256))
if 16<ba{aw=a8
c7=a9
c8=ba
goto bx
}
dX=a8
dY=a9
dZ=ba
goto aw
by:hZ= *_i32(a,uint32(c)+12)
h0=m.T0[hZ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
if h0==0{goto c
}
h2= *_i32(a,uint32(c))
h3= *_i32(a,uint32(c)+4)
c9=h3
ax=h2
goto bz
bA:dc=db
ay=ax+1
goto bB
bC:de=dd
aA=ay+1
goto bD
bE:dg=df
aC=aA+1
goto bF
bG:di=dh
aE=aC+1
goto bH
bI:dk=dj
aG=aE+1
goto bJ
bK:dm=dl
aI=aG+1
goto bL
bM:do=dn
aK=aI+1
goto bN
bO:dq=dp
aM=aK+1
goto bP
bQ:ds=dr
aO=aM+1
goto bR
bS:du=dt
aQ=aO+1
goto bT
bU:dw=dv
aS=aQ+1
goto bV
bW:dy=dx
aU=aS+1
goto bX
bY:dA=dz
aW=aU+1
goto bZ
b0:dC=dB
aY=aW+1
goto b1
b2:dE=dD
a0=aY+1
goto b3
b4:dG=dF
a2=a0+1
goto b5
b6:dL= *_i32(a,uint32(l0))
*_i32(a,uint32(dL)+20)=8
ju= *_i32(a,uint32(dL))
m.T0[ju].(func(*base.Module,int32))(m,l0)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
goto b8
ca:jw= *_i32(a,uint32(c)+12)
jx=m.T0[jw].(func(*base.Module,int32)int32)(m,l0)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
if jx==0{goto c
}
jz= *_i32(a,uint32(c))
jA= *_i32(a,uint32(c)+4)
dN=jA
a6=jz
goto cb
cc:base.MemoryFill(m,E+I,int32(0),dR)
goto cd
ce:dS=D-16
if 20<=uint32(D){goto ck
}
cl:S=l0+196+dS<<2
goto ch
ck:dT= *_i32(a,uint32(l0))
*_i32(a,uint32(dT)+24)=dS
*_i32(a,uint32(dT)+20)=30
jC= *_i32(a,uint32(l0))
jD= *_i32(a,uint32(jC))
m.T0[jD].(func(*base.Module,int32))(m,l0)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
goto cl
cf:dU= *_i32(a,uint32(l0))
*_i32(a,uint32(dU)+24)=D
*_i32(a,uint32(dU)+20)=30
jF= *_i32(a,uint32(l0))
jG= *_i32(a,uint32(jF))
m.T0[jG].(func(*base.Module,int32))(m,l0)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
goto cg
ci:dW=Fn30354(m,l0)
a=m.M
jI=m.ExcPending
if jI!=0{goto a
}
*_i32(a,uint32(S))=dW
g=dW
goto cj
ax:d0= *_i32(a,uint32(l0))
*_i32(a,uint32(d0)+20)=11
jL= *_i32(a,uint32(d0))
m.T0[jL].(func(*base.Module,int32))(m,l0)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
goto ay
ai:jN= *_i32(a,uint32(f)+12)
jO=m.T0[jN].(func(*base.Module,int32)int32)(m,l0)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
if jO!=0{jQ= *_i32(a,uint32(f)+4)
d2=jQ
goto aj
}
d=0
goto b
ak:d5=d4
bb=d3+1
goto am
al:d=0
goto b
an:bc=d8
eb=d7
ec=ea
cm:if bc==0{goto cn
}
ed=bc
bd=eb
co:ee= *_i32(a,uint32(l0))
ef=int32(*_u8(a,uint32(bd)))
T=ef&15
*_i32(a,uint32(ee)+24)=T
*_i32(a,uint32(ee)+20)=81
j3= *_i32(a,uint32(l0))
be=int32(uint32(ef)>>4)
*_i32(a,uint32(j3)+28)=be
j4= *_i32(a,uint32(l0))
j5= *_i32(a,uint32(j4)+4)
m.T0[j5].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
j6=m.ExcPending
if j6!=0{goto a
}
if 4<=uint32(T){goto cp
}
cq:eh=l0+164+T<<2
ei= *_i32(a,uint32(eh))
if ei==0{goto cr
}
b=ei
cs:ek=1
el=bd+ek
em=ed-ek
if be!=0{goto ct
}
bk=em
eu=el
bl= -256
cu:if bk==0{goto cv
}
ev=bk
bm=eu
cw:ku= *_i32(a,uint32(bl)+uint32(_consts[123]))
bn=1
kv=int32(*_u8(a,uint32(bm)))
*_u16(a,uint32(b+ku<<(uint(bn)%32)))=uint16(kv)
ew=bm+bn
ex=ev-bn
ey=bl+4
if ey!=0{bk=ex
eu=ew
bl=ey
goto cu
}
bo=ex
bp=ew
cx:k= *_i32(a,uint32(l0))
kw= *_i32(a,uint32(k)+104)
if 2<=kw{goto cy
}
cz:if be!=0{goto cA
}
ez= -65
cB:bq=ez+ec
if 0<bq{bc=bo
eb=bp
ec=bq
goto cm
}
eA=bo
eB=bp
eC=bq
goto ao
cn:jY= *_i32(a,uint32(f)+12)
jZ=m.T0[jY].(func(*base.Module,int32)int32)(m,l0)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
if jZ!=0{j1= *_i32(a,uint32(f))
j2= *_i32(a,uint32(f)+4)
ed=j2
bd=j1
goto co
}
d=0
goto b
cp:eg= *_i32(a,uint32(l0))
*_i32(a,uint32(eg)+24)=T
*_i32(a,uint32(eg)+20)=31
j7= *_i32(a,uint32(l0))
j8= *_i32(a,uint32(j7))
m.T0[j8].(func(*base.Module,int32))(m,l0)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
goto cq
cr:ej=Fn30353(m,l0)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
*_i32(a,uint32(eh))=ej
b=ej
goto cs
ct:bf=em
en=el
bg= -256
cC:if bf==0{goto cD
}
eo=bf
bh=en
cE:kg=int32(*_u8(a,uint32(bh)))
ep=eo-1
if ep!=0{goto cF
}
kh= *_i32(a,uint32(f)+12)
ki=m.T0[kh].(func(*base.Module,int32)int32)(m,l0)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
if ki==0{goto cG
}
kk= *_i32(a,uint32(f)+4)
kl= *_i32(a,uint32(f))
eq=kk
bi=kl
cH:km= *_i32(a,uint32(bg)+uint32(_consts[123]))
bj=1
kn=int32(*_u8(a,uint32(bi)))
ko=kn|kg<<8
*_u16(a,uint32(b+km<<(uint(bj)%32)))=uint16(ko)
er=bi+bj
es=eq-bj
et=bg+4
if et!=0{bf=es
en=er
bg=et
goto cC
}
bo=es
bp=er
goto cx
cD:kb= *_i32(a,uint32(f)+12)
kc=m.T0[kb].(func(*base.Module,int32)int32)(m,l0)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
if kc!=0{ke= *_i32(a,uint32(f))
kf= *_i32(a,uint32(f)+4)
eo=kf
bh=ke
goto cE
}
d=0
goto b
cF:eq=ep
bi=bh+1
goto cH
cG:d=0
goto b
cv:kp= *_i32(a,uint32(f)+12)
kq=m.T0[kp].(func(*base.Module,int32)int32)(m,l0)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
if kq!=0{ks= *_i32(a,uint32(f))
kt= *_i32(a,uint32(f)+4)
ev=kt
bm=ks
goto cw
}
d=0
goto b
cy: *_i32(a,uint32(k)+20)=93
kx=int32(*_u16(a,uint32(b)))
*_i32(a,uint32(k)+24)=kx
ky=int32(*_u16(a,uint32(b)+2))
*_i32(a,uint32(k)+28)=ky
kz=int32(*_u16(a,uint32(b)+4))
*_i32(a,uint32(k)+32)=kz
kA=int32(*_u16(a,uint32(b)+6))
*_i32(a,uint32(k)+36)=kA
kB=int32(*_u16(a,uint32(b)+8))
*_i32(a,uint32(k)+40)=kB
kC=int32(*_u16(a,uint32(b)+10))
*_i32(a,uint32(k)+44)=kC
kD=int32(*_u16(a,uint32(b)+12))
*_i32(a,uint32(k)+48)=kD
kE=int32(*_u16(a,uint32(b)+14))
*_i32(a,uint32(k)+52)=kE
kF= *_i32(a,uint32(k)+4)
m.T0[kF].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
o= *_i32(a,uint32(l0))
kH=int32(*_u16(a,uint32(b)+16))
*_i32(a,uint32(o)+24)=kH
kI=int32(*_u16(a,uint32(b)+18))
*_i32(a,uint32(o)+28)=kI
kJ=int32(*_u16(a,uint32(b)+20))
*_i32(a,uint32(o)+32)=kJ
kK=int32(*_u16(a,uint32(b)+22))
*_i32(a,uint32(o)+36)=kK
kL=int32(*_u16(a,uint32(b)+24))
*_i32(a,uint32(o)+40)=kL
kM=int32(*_u16(a,uint32(b)+26))
*_i32(a,uint32(o)+44)=kM
kN=int32(*_u16(a,uint32(b)+28))
*_i32(a,uint32(o)+48)=kN
kO=int32(*_u16(a,uint32(b)+30))
*_i32(a,uint32(o)+52)=kO
*_i32(a,uint32(o)+20)=93
kP= *_i32(a,uint32(o)+4)
m.T0[kP].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
p= *_i32(a,uint32(l0))
kR=int32(*_u16(a,uint32(b)+32))
*_i32(a,uint32(p)+24)=kR
kS=int32(*_u16(a,uint32(b)+34))
*_i32(a,uint32(p)+28)=kS
kT=int32(*_u16(a,uint32(b)+36))
*_i32(a,uint32(p)+32)=kT
kU=int32(*_u16(a,uint32(b)+38))
*_i32(a,uint32(p)+36)=kU
kV=int32(*_u16(a,uint32(b)+40))
*_i32(a,uint32(p)+40)=kV
kW=int32(*_u16(a,uint32(b)+42))
*_i32(a,uint32(p)+44)=kW
kX=int32(*_u16(a,uint32(b)+44))
*_i32(a,uint32(p)+48)=kX
kY=int32(*_u16(a,uint32(b)+46))
*_i32(a,uint32(p)+52)=kY
*_i32(a,uint32(p)+20)=93
kZ= *_i32(a,uint32(p)+4)
m.T0[kZ].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
k0=m.ExcPending
if k0!=0{goto a
}
q= *_i32(a,uint32(l0))
k1=int32(*_u16(a,uint32(b)+48))
*_i32(a,uint32(q)+24)=k1
k2=int32(*_u16(a,uint32(b)+50))
*_i32(a,uint32(q)+28)=k2
k3=int32(*_u16(a,uint32(b)+52))
*_i32(a,uint32(q)+32)=k3
k4=int32(*_u16(a,uint32(b)+54))
*_i32(a,uint32(q)+36)=k4
k5=int32(*_u16(a,uint32(b)+56))
*_i32(a,uint32(q)+40)=k5
k6=int32(*_u16(a,uint32(b)+58))
*_i32(a,uint32(q)+44)=k6
k7=int32(*_u16(a,uint32(b)+60))
*_i32(a,uint32(q)+48)=k7
k8=int32(*_u16(a,uint32(b)+62))
*_i32(a,uint32(q)+52)=k8
*_i32(a,uint32(q)+20)=93
k9= *_i32(a,uint32(q)+4)
m.T0[k9].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
r= *_i32(a,uint32(l0))
lb=int32(*_u16(a,uint32(b)+64))
*_i32(a,uint32(r)+24)=lb
lc=int32(*_u16(a,uint32(b)+66))
*_i32(a,uint32(r)+28)=lc
ld=int32(*_u16(a,uint32(b)+68))
*_i32(a,uint32(r)+32)=ld
le=int32(*_u16(a,uint32(b)+70))
*_i32(a,uint32(r)+36)=le
lf=int32(*_u16(a,uint32(b)+72))
*_i32(a,uint32(r)+40)=lf
lg=int32(*_u16(a,uint32(b)+74))
*_i32(a,uint32(r)+44)=lg
lh=int32(*_u16(a,uint32(b)+76))
*_i32(a,uint32(r)+48)=lh
li=int32(*_u16(a,uint32(b)+78))
*_i32(a,uint32(r)+52)=li
*_i32(a,uint32(r)+20)=93
lj= *_i32(a,uint32(r)+4)
m.T0[lj].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
lk=m.ExcPending
if lk!=0{goto a
}
s= *_i32(a,uint32(l0))
ll=int32(*_u16(a,uint32(b)+80))
*_i32(a,uint32(s)+24)=ll
lm=int32(*_u16(a,uint32(b)+82))
*_i32(a,uint32(s)+28)=lm
ln=int32(*_u16(a,uint32(b)+84))
*_i32(a,uint32(s)+32)=ln
lo=int32(*_u16(a,uint32(b)+86))
*_i32(a,uint32(s)+36)=lo
lp=int32(*_u16(a,uint32(b)+88))
*_i32(a,uint32(s)+40)=lp
lq=int32(*_u16(a,uint32(b)+90))
*_i32(a,uint32(s)+44)=lq
lr=int32(*_u16(a,uint32(b)+92))
*_i32(a,uint32(s)+48)=lr
ls=int32(*_u16(a,uint32(b)+94))
*_i32(a,uint32(s)+52)=ls
*_i32(a,uint32(s)+20)=93
lt= *_i32(a,uint32(s)+4)
m.T0[lt].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
lu=m.ExcPending
if lu!=0{goto a
}
t= *_i32(a,uint32(l0))
lv=int32(*_u16(a,uint32(b)+96))
*_i32(a,uint32(t)+24)=lv
lw=int32(*_u16(a,uint32(b)+98))
*_i32(a,uint32(t)+28)=lw
lx=int32(*_u16(a,uint32(b)+100))
*_i32(a,uint32(t)+32)=lx
ly=int32(*_u16(a,uint32(b)+102))
*_i32(a,uint32(t)+36)=ly
lz=int32(*_u16(a,uint32(b)+104))
*_i32(a,uint32(t)+40)=lz
lA=int32(*_u16(a,uint32(b)+106))
*_i32(a,uint32(t)+44)=lA
lB=int32(*_u16(a,uint32(b)+108))
*_i32(a,uint32(t)+48)=lB
lC=int32(*_u16(a,uint32(b)+110))
*_i32(a,uint32(t)+52)=lC
*_i32(a,uint32(t)+20)=93
lD= *_i32(a,uint32(t)+4)
m.T0[lD].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
lE=m.ExcPending
if lE!=0{goto a
}
u= *_i32(a,uint32(l0))
lF=int32(*_u16(a,uint32(b)+112))
*_i32(a,uint32(u)+24)=lF
lG=int32(*_u16(a,uint32(b)+114))
*_i32(a,uint32(u)+28)=lG
lH=int32(*_u16(a,uint32(b)+116))
*_i32(a,uint32(u)+32)=lH
lI=int32(*_u16(a,uint32(b)+118))
*_i32(a,uint32(u)+36)=lI
lJ=int32(*_u16(a,uint32(b)+120))
*_i32(a,uint32(u)+40)=lJ
lK=int32(*_u16(a,uint32(b)+122))
*_i32(a,uint32(u)+44)=lK
lL=int32(*_u16(a,uint32(b)+124))
*_i32(a,uint32(u)+48)=lL
lM=int32(*_u16(a,uint32(b)+126))
*_i32(a,uint32(u)+52)=lM
*_i32(a,uint32(u)+20)=93
lN= *_i32(a,uint32(u)+4)
m.T0[lN].(func(*base.Module,int32,int32))(m,l0,2)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
goto cz
cA:ez= -129
goto cB
ap:eD= *_i32(a,uint32(l0))
*_i32(a,uint32(eD)+20)=11
lP= *_i32(a,uint32(eD))
m.T0[lP].(func(*base.Module,int32))(m,l0)
a=m.M
lQ=m.ExcPending
if lQ!=0{goto a
}
goto aq
ad:lW= *_i32(a,uint32(x)+12)
lX=m.T0[lW].(func(*base.Module,int32)int32)(m,l0)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
if lX!=0{lZ= *_i32(a,uint32(x)+4)
eG=lZ
goto ae
}
d=0
goto b
af:eJ=eI
br=eH+1
goto ah
ag:d=0
goto b
Q:mr= *_i32(a,uint32(i)+12)
ms=m.T0[mr].(func(*base.Module,int32)int32)(m,l0)
a=m.M
mt=m.ExcPending
if mt!=0{goto a
}
if ms!=0{mu= *_i32(a,uint32(i)+4)
eQ=mu
goto R
}
d=0
goto b
S:eT=eS
bs=eR+1
goto U
T:d=0
goto b
V:eV= *_i32(a,uint32(l0))
*_i32(a,uint32(eV)+20)=11
mC= *_i32(a,uint32(eV))
m.T0[mC].(func(*base.Module,int32))(m,l0)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
goto W
X:eW=eU
bt=bs+1
goto Z
Y:d=0
goto b
aa:eY=eX
bu=bt+1
goto ac
ab:d=0
goto b
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
