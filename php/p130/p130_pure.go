//go:build !arm64 && !amd64

package p130
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p129"
"unsafe"
)
func Fn387(m*base.Module,l0 int32,l1 int32){a:=m.M
var kr,b,ks,kt,ku,x,y,d1,bc,d2,kv,d3,d4,d5,d6,d7 int32
var d8,b8,kw,d9,ea,b9,eb,ec,ed,ca,S,kx,ee,cb,ky,ef int32
var bd,cc,cd,ce,z,A,eg,be,eh,kz,ei,ej,ek,el,em,en int32
var cf,kA,eo,ep,cg,eq,er,es,ch,T,kB,kC,B,C,et,bf int32
var eu,kD,ev,ew,ex,ey,ez,eA,ci,kE,eB,eC,cj,eD,eE,eF int32
var ck,U,kF,kG,eG,cl,kH,D,E,eH,bg,eI,kI,eJ,eK,eL int32
var eM,eN,eO,cm,kJ,eP,eQ,cn,eR,eS,eT,co,V,kK,kL,kM int32
var kN,kO,g,bh,eU,eV,eW,kP,bi,cp,kQ,kR,eX,eY,eZ,kS int32
var bj,e0,kT,c,kU,kV,e1,kW,e2,kX,bk,e3,kY,W,kZ,k0 int32
var e4,k1,e5,k2,bl,e6,k3,X,k4,k5,e7,e,e8,e9,fa,fb int32
var k6,fc int32
var k7,k8,fd,k9,la,lb,Y,lc,fe,cq,ff,fg,bm,fh,fi,ld int64
var Z,le,fj,cr,fk,fl,aa,fm,fn,lf,fo,lg,ab,fp,fq,cs int64
var fr,fs,ft,bn,ct,fu,fv,fw,ac,lh,fx,cu,fy,fz,bo,fA int64
var fB,li,bp,lj,cv,fC,fD,ad,fE,fF,lk,fG,fH,ll,bq,cw int64
var fI,ae,af,fJ,cx,fK,fL,fM,fN,br,cy,cz,fO,fP,cA,ag int64
var fQ,cB,fR,fS,fT,cC,i,cD,j,lm,ln,cE,lo,lp,fU,lq int64
var ah,fV,t,cF,lr,ls,lt,F,fW,fX,fY,cG,G,bs,fZ,f0 int64
var f1,ai,bt,bu,f2,f3,aj,f4,f5,cH,bv,f6,f7,ak,al,H int64
var am,cI,f8,f9,ga,bw,gb,gc,gd,ge,cJ,gf,gg,an,lu,lv int64
var gh,lw,cK,gi,lx,ly,gj,gk,gl,gm,gn,gp,lz,gq,gr,lA int64
var cL,lB,lC,cM,cN,lD,cO,gs,gt,gu,bx,lE,gv,ao,cP,lF int64
var lG,gw,ap,lH,gx,cQ,gy,gz,by,gA,gB,lI,aq,lJ,gC,cR int64
var gD,gE,ar,gF,gG,lK,gH,lL,as,gI,gJ,cS,gK,gL,gM,bz int64
var cT,gN,gO,gP,at,lM,gQ,cU,gR,gS,bA,gT,gU,lN,bB,lO int64
var cV,gV,gW,au,gX,gY,lP,gZ,g0,lQ,bC,cW,g1,av,aw,g2 int64
var cX,g3,g4,g5,g6,bD,cY,cZ,g7,g8,c0,ax,g9,c1,ha,hb int64
var hc,c2,k,c3,l,lR,lS,c4,lT,lU,hd,lV,ay,he,u,c5 int64
var lW,lX,lY,I,hf,hg,hh,c6,J,bE,hi,hj,hk,az,bF,bG int64
var hl,hm,aA,hn,ho,c7,bH,hp,hq,aB,aC,K,aD,c8,hr,hs int64
var ht,bI,hu,hv,hw,hx,c9,hy,hz,aE,lZ,l2,hA,l3,da,hB int64
var l4,l5,hC,hD,hE,hF,hG,hH,l6,hI,hJ,l7,l8,l9,ma,mb int64
var mc,md,me,mf,mg,mh,mi,mj,mk,ml,mm,aF,mn,hK,db,hL int64
var hM,bJ,hN,hO,mo,aG,mp,hP,dc,hQ,hR,aH,hS,hT,mq,hU int64
var mr,aI,hV,hW,dd,hX,hY,hZ,bK,de,h0,h1,h2,aJ,ms,h3 int64
var df,h4,h5,bL,h6,h7,mt,bM,mu,dg,h8,h9,aK,ia,ib,mv int64
var ic,id,mw,bN,dh,ie,aL,aM,ig,di,ih,ii,ij,ik,bO,dj int64
var dk,il,im,dl,aN,in,dm,io,ip,iq,dn,n,do,o,mx,my int64
var dp,mz,mA,ir,mB,aO,is,v,dq,mC,mD,mE,L,it,iu,iv int64
var dr,N,bP,iw,ix,iy,aP,bQ,bR,iz,iA,aQ,iB,iC,ds,bS int64
var iD,iE,aR,aS,O,aT,dt,iF,iG,iH,bT,iI,iJ,iK,iL,du int64
var iM,iN,aU,mF,mG,iO,mH,dv,iP,mI,mJ,iQ,iR,iS,iT,iU int64
var iV,mK,iW,iX,mL,dw,iY,iZ,aV,dx,mM,mN,dy,dz,mO,dA int64
var i0,i1,i2,s,mP,d,i3,i4,f,aW,mQ,i5,dB,i6,i7,bU int64
var i8,i9,mR,aX,mS,ja,dC,jb,jc,aY,jd,je,mT,jf,mU,aZ int64
var jg,jh,dD,ji,jj,jk,bV,dE,jl,jm,jn,a0,mV,jo,dF,jp int64
var jq,bW,jr,js,mW,bX,mX,dG,jt,ju,a1,jv,jw,mY,jx,jy int64
var mZ,bY,dH,jz,a2,a3,jA,dI,jB,jC,jD,jE,bZ,dJ,dK,jF int64
var jG,dL,a4,jH,dM,jI,jJ,jK,dN,p,dO,q,m0,m1,dP,m2 int64
var m3,jL,m4,a5,jM,w,dQ,m5,m6,m7,P,jN,jO,jP,dR,Q int64
var b0,jQ,jR,jS,a6,b1,b2,jT,jU,a7,jV,jW,dS,b3,jX,jY int64
var a8,a9,R,ba,dT,jZ,j0,j1,b4,j2,j3,j4,j5,dU,j6,j7 int64
var bb,m8,m9,j8,na,dV,j9,nb,nc,ka,kb,kc,kd,ke,kf,nd int64
var kg,kh,ne,ki,nf,ng,nh,ni,dW,kj,nj,nk,b5,kk,kl,dX int64
var nl,nm,b6,km,nn,no,np,nq,r,nr,ns,nt,dY,dZ,kn,nu int64
var nv,b7,d0,ko,h,kp,kq int64
_,_=k0,k5
kr=m.G0
b=kr-48
m.G0=b
ks= *_i32(a,uint32(l0)+172)
if ks==0{goto g
}
kt= *_i32(a,uint32(l0)+152)
switch kt-2{case 0:goto P
case 1:goto Q
default:}
g:ku= *_i32(a,uint32(l0)+136)
switch ku-1{case 0:goto R
case 1:goto S
default:}
v:Y= *_i64(a,uint32(l0)+48)
if Y== -9999999{goto w
}
if Y<0{goto T
}
bm=Y
U:if bm<1000000{goto w
}
fh=1000000
fi=base.I64_div_u_s(bm,fh)
ld= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=fi+ld
*_i64(a,uint32(l0)+48)=bm-fi*fh
w:Z= *_i64(a,uint32(l0)+40)
if Z== -9999999{goto h
}
if Z<0{goto V
}
aa=Z
W:if 60<=aa{goto X
}
if aa== -9999999{goto h
}
lg= *_i64(a,uint32(l0)+32)
ab=lg
Y:fp= *_i64(a,uint32(l0)+24)
if ab<0{goto Z
}
bn=ab
ct=fp
aa:if 60<=bn{goto ab
}
ac=ct
ac:if ac<0{goto ad
}
bo=ac
ae:if bo<24{goto h
}
fA=24
fB=base.I64_div_u_s(bo,fA)
li= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=fB+li
*_i64(a,uint32(l0)+24)=bo-fB*fA
h:bp= *_i64(a,uint32(l0)+8)
if bp<=0{goto af
}
ad=bp
ag:if 13<=ad{goto ah
}
ll= *_i64(a,uint32(l0))
bq=ad
cw=ll
ai:x=l0+8
y=l0+16
fI= *_i64(a,uint32(l0)+16)
if base.B2i32(cw==1970)&base.B2i32(bq==1)==0{goto aj
}
ge=fI-1
cJ=ge+719468
if cJ<0{goto ak
}
gf=cJ
al:gg=base.I64_div_s(gf,int64(146097))
an=gg*-146097+cJ
lu=base.I64_div_u_s(an,int64(36524))
lv=base.I64_div_u_s(an,int64(146096))
gh=1460
lw=base.I64_div_u_s(an,gh)
cK=lu+an-(lv+lw)
gi=base.I64_div_u_s(cK,int64(365))
*_i64(a,uint32(l0))=gi+gg*400
lx=base.I64_div_u_s(cK,gh)
ly=base.I64_div_u_s(cK,int64(36500))
gj=an-lx+ly+gi*-365
gk=5
gl=2
gm=gj*gk+gl
gn=153
gp=base.I64_div_u_s(gm,gn)
lz=base.I64_div_u_s(gp*gn+gl,gk)
*_i64(a,uint32(y))=gj-lz+1
if uint64(gm)<1530{goto am
}
gq= -9
an:gr=gq+gp
*_i64(a,uint32(x))=gr
lA= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=lA+base.I64_extend_i32_u(base.B2i32(gr<3))
ao:kx= *_i32(a,uint32(l0)+168)
if kx==0{goto x
}
cL= *_i64(a,uint32(l0))
lB= *_i64(a,uint32(l0)+8)
lC= *_i64(a,uint32(l0)+16)
cM=base.I64_rem_s(cL,int64(100))
cN=base.I64_rem_s(cL,int64(400))
if cL&3==0{goto ap
}
aq:cb=9854432
y:lD=int64(*_i32(a,uint32(cb+base.I32_wrap_i64(lB)<<2)))
cO=63
gs=cM>>(uint(cO)%64)&100+cM
ky=base.I32_div_u_s(base.I32_wrap_i64(cN>>(uint(cO)%64)&400+cN)&65535,int32(100))
gt=7
gu=base.I64_rem_s(lD+(lC+gs+int64(uint64(gs)>>2)-base.I64_extend_i32_u(ky<<1))+6,gt)
bx=gu>>(uint(cO)%64)&gt+gu
ef= *_i32(a,uint32(l0)+132)
if ef==2{goto ar
}
gv= *_i64(a,uint32(l0)+88)
ce= *_i32(a,uint32(l0)+128)
ao=base.I64_extend_i32_s(ce)-bx
if 0<=gv&ao{goto as
}
at:cP=ao+7
z:if 0<=ce{goto au
}
lG= *_i64(a,uint32(l0)+16)
gw=lG+(base.I64_extend_i32_s(0-ce)-bx)-7
av: *_i32(a,uint32(l0)+168)=0
*_i64(a,uint32(l0)+16)=gw
x:ap= *_i64(a,uint32(l0)+48)
if ap== -9999999{goto A
}
if ap<0{goto aw
}
by=ap
ax:if by<1000000{goto A
}
gA=1000000
gB=base.I64_div_u_s(by,gA)
lI= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=gB+lI
*_i64(a,uint32(l0)+48)=by-gB*gA
A:aq= *_i64(a,uint32(l0)+40)
if aq== -9999999{goto i
}
if aq<0{goto ay
}
ar=aq
az:if 60<=ar{goto aA
}
if ar== -9999999{goto i
}
lL= *_i64(a,uint32(l0)+32)
as=lL
aB:gI= *_i64(a,uint32(l0)+24)
if as<0{goto aC
}
bz=as
cT=gI
aD:if 60<=bz{goto aE
}
at=cT
aF:if at<0{goto aG
}
bA=at
aH:if bA<24{goto i
}
gT=24
gU=base.I64_div_u_s(bA,gT)
lN= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=gU+lN
*_i64(a,uint32(l0)+24)=bA-gU*gT
i:bB= *_i64(a,uint32(l0)+8)
if bB<=0{goto aI
}
au=bB
aJ:if 13<=au{goto aK
}
lQ= *_i64(a,uint32(l0))
bC=au
cW=lQ
aL:z=l0+8
A=l0+16
g1= *_i64(a,uint32(l0)+16)
if base.B2i32(cW==1970)&base.B2i32(bC==1)==0{goto aM
}
hx=g1-1
c9=hx+719468
if c9<0{goto aN
}
hy=c9
aO:hz=base.I64_div_s(hy,int64(146097))
aE=hz*-146097+c9
lZ=base.I64_div_u_s(aE,int64(36524))
l2=base.I64_div_u_s(aE,int64(146096))
hA=1460
l3=base.I64_div_u_s(aE,hA)
da=lZ+aE-(l2+l3)
hB=base.I64_div_u_s(da,int64(365))
*_i64(a,uint32(l0))=hB+hz*400
l4=base.I64_div_u_s(da,hA)
l5=base.I64_div_u_s(da,int64(36500))
hC=aE-l4+l5+hB*-365
hD=5
hE=2
hF=hC*hD+hE
hG=153
hH=base.I64_div_u_s(hF,hG)
l6=base.I64_div_u_s(hH*hG+hE,hD)
*_i64(a,uint32(A))=hC-l6+1
if uint64(hF)<1530{goto aP
}
hI= -9
aQ:hJ=hI+hH
*_i64(a,uint32(z))=hJ
l7= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=l7+base.I64_extend_i32_u(base.B2i32(hJ<3))
aR:kB= *_i32(a,uint32(l0)+196)
if kB!=0{goto aS
}
aT:kC= *_i32(a,uint32(l0)+136)
switch kC-1{case 0:goto aU
case 1:goto aV
default:}
B:aF= *_i64(a,uint32(l0)+48)
if aF== -9999999{goto C
}
if aF<0{goto aW
}
bJ=aF
aX:if bJ<1000000{goto C
}
hN=1000000
hO=base.I64_div_u_s(bJ,hN)
mo= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=hO+mo
*_i64(a,uint32(l0)+48)=bJ-hO*hN
C:aG= *_i64(a,uint32(l0)+40)
if aG== -9999999{goto j
}
if aG<0{goto aY
}
aH=aG
aZ:if 60<=aH{goto a0
}
if aH== -9999999{goto j
}
mr= *_i64(a,uint32(l0)+32)
aI=mr
a1:hV= *_i64(a,uint32(l0)+24)
if aI<0{goto a2
}
bK=aI
de=hV
a3:if 60<=bK{goto a4
}
aJ=de
a5:if aJ<0{goto a6
}
bL=aJ
a7:if bL<24{goto j
}
h6=24
h7=base.I64_div_u_s(bL,h6)
mt= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=h7+mt
*_i64(a,uint32(l0)+24)=bL-h7*h6
j:bM= *_i64(a,uint32(l0)+8)
if bM<=0{goto a8
}
aK=bM
a9:if 13<=aK{goto ba
}
mw= *_i64(a,uint32(l0))
bN=aK
dh=mw
bb:B=l0+8
C=l0+16
ie= *_i64(a,uint32(l0)+16)
if base.B2i32(dh==1970)&base.B2i32(bN==1)==0{goto bc
}
iL=ie-1
du=iL+719468
if du<0{goto bd
}
iM=du
be:iN=base.I64_div_s(iM,int64(146097))
aU=iN*-146097+du
mF=base.I64_div_u_s(aU,int64(36524))
mG=base.I64_div_u_s(aU,int64(146096))
iO=1460
mH=base.I64_div_u_s(aU,iO)
dv=mF+aU-(mG+mH)
iP=base.I64_div_u_s(dv,int64(365))
*_i64(a,uint32(l0))=iP+iN*400
mI=base.I64_div_u_s(dv,iO)
mJ=base.I64_div_u_s(dv,int64(36500))
iQ=aU-mI+mJ+iP*-365
iR=5
iS=2
iT=iQ*iR+iS
iU=153
iV=base.I64_div_u_s(iT,iU)
mK=base.I64_div_u_s(iV*iU+iS,iR)
*_i64(a,uint32(C))=iQ-mK+1
if uint64(iT)<1530{goto bf
}
iW= -9
bg:iX=iW+iV
*_i64(a,uint32(B))=iX
mL= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=mL+base.I64_extend_i32_u(base.B2i32(iX<3))
bh:kF= *_i32(a,uint32(l0)+172)
if kF==0{goto D
}
kG= *_i32(a,uint32(l0)+152)
if kG!=1{goto D
}
dw= *_i64(a,uint32(l0)+160)
iY=5
iZ=base.I64_div_s(dw,iY)
aV=dw-iZ*iY
dx= *_i64(a,uint32(l0))
mM= *_i64(a,uint32(l0)+8)
mN= *_i64(a,uint32(l0)+16)
dy=base.I64_rem_s(dx,int64(100))
dz=base.I64_rem_s(dx,int64(400))
if dx&3==0{goto bi
}
bj:cl=9854432
E:mO=int64(*_i32(a,uint32(cl+base.I32_wrap_i64(mM)<<2)))
dA=63
i0=dy>>(uint(dA)%64)&100+dy
kH=base.I32_div_u_s(base.I32_wrap_i64(dz>>(uint(dA)%64)&400+dz)&65535,int32(100))
i1=7
i2=base.I64_rem_s(mO+(mN+i0+int64(uint64(i0)>>2)-base.I64_extend_i32_u(kH<<1))+6,i1)
s=i2>>(uint(dA)%64)&i1+i2
mP= *_i64(a,uint32(l0)+16)
d=mP+iZ*7
if 0<dw{goto bk
}
if aV==0{goto bl
}
if s==0{goto bm
}
if aV+s<=0{goto bn
}
i4=d
bo:f=i4
a: *_i64(a,uint32(l0)+16)=f+aV
D:aW= *_i64(a,uint32(l0)+48)
if aW== -9999999{goto F
}
if aW<0{goto bp
}
bU=aW
bq:if bU<1000000{goto F
}
i8=1000000
i9=base.I64_div_u_s(bU,i8)
mR= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=i9+mR
*_i64(a,uint32(l0)+48)=bU-i9*i8
F:aX= *_i64(a,uint32(l0)+40)
if aX== -9999999{goto k
}
if aX<0{goto br
}
aY=aX
bs:if 60<=aY{goto bt
}
if aY== -9999999{goto k
}
mU= *_i64(a,uint32(l0)+32)
aZ=mU
bu:jg= *_i64(a,uint32(l0)+24)
if aZ<0{goto bv
}
bV=aZ
dE=jg
bw:if 60<=bV{goto bx
}
a0=dE
by:if a0<0{goto bz
}
bW=a0
bA:if bW<24{goto k
}
jr=24
js=base.I64_div_u_s(bW,jr)
mW= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=js+mW
*_i64(a,uint32(l0)+24)=bW-js*jr
k:bX= *_i64(a,uint32(l0)+8)
if bX<=0{goto bB
}
a1=bX
bC:if 13<=a1{goto bD
}
mZ= *_i64(a,uint32(l0))
bY=a1
dH=mZ
bE:D=l0+8
E=l0+16
jz= *_i64(a,uint32(l0)+16)
if base.B2i32(dH==1970)&base.B2i32(bY==1)==0{goto bF
}
j5=jz-1
dU=j5+719468
if dU<0{goto bG
}
j6=dU
bH:j7=base.I64_div_s(j6,int64(146097))
bb=j7*-146097+dU
m8=base.I64_div_u_s(bb,int64(36524))
m9=base.I64_div_u_s(bb,int64(146096))
j8=1460
na=base.I64_div_u_s(bb,j8)
dV=m8+bb-(m9+na)
j9=base.I64_div_u_s(dV,int64(365))
*_i64(a,uint32(l0))=j9+j7*400
nb=base.I64_div_u_s(dV,j8)
nc=base.I64_div_u_s(dV,int64(36500))
ka=bb-nb+nc+j9*-365
kb=5
kc=2
kd=ka*kb+kc
ke=153
kf=base.I64_div_u_s(kd,ke)
nd=base.I64_div_u_s(kf*ke+kc,kb)
*_i64(a,uint32(E))=ka-nd+1
if uint64(kd)<1530{goto bI
}
kg= -9
bJ:kh=kg+kf
*_i64(a,uint32(D))=kh
ne= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=ne+base.I64_extend_i32_u(base.B2i32(kh<3))
bK:ki=0
*_i64(a,uint32(l0)+160)=ki
*_i64(a,uint32(l0)+152)=ki
nf= *_i64(a,uint32(l0)+24)
ng= *_i64(a,uint32(l0)+32)
nh= *_i64(a,uint32(l0)+40)
ni= *_i64(a,uint32(l0)+16)
dW= *_i64(a,uint32(l0)+8)
if 2<dW{goto bL
}
kj=9
bM:nj=base.I64_div_s((kj+dW)*153+2,int64(5))
nk= *_i64(a,uint32(l0))
b5=nk-base.I64_extend_i32_u(base.B2i32(dW<3))
if b5<0{goto bN
}
kk=b5
bO:kl=base.I64_div_s(kk,int64(400))
dX=kl*-400+b5
nl=base.I64_div_s(dX,int64(4))
nm=base.I64_div_s(dX,int64(-100))
b6=ng*60+nf*3600+nh+(ni+nj+kl*146097+nl+dX*365+nm)*86400-62162121600
*_i64(a,uint32(l0)+176)=b6
kK= *_i32(a,uint32(l0)+216)
switch kK-1{case 0:goto bP
case 1:goto bQ
case 2:goto bR
default:g=l1
}
bS:bh=0
*_i32(a,uint32(b)+44)=bh
km=0
*_i64(a,uint32(b)+32)=km
*_i32(a,uint32(b)+28)=bh
*_i32(a,uint32(b)+24)=bh
*_i64(a,uint32(b)+16)=km
if g==bh{goto l
}
eU=b+44
eV=b+32
eW=b+28
kP=m.G0
bi=kP-16
m.G0=bi
if g==0{goto m
}
cp=Fn358(m,g,b6,bi+8)
a=m.M
if cp==0{goto m
}
if eU!=0{goto bT
}
bU:if eW!=0{goto bV
}
bW:if eV==0{goto m
}
nn= *_i64(a,uint32(bi)+8)
*_i64(a,uint32(eV))=nn
m:m.G0=bi+16
no= *_i64(a,uint32(l0)+176)
np=int64(*_i32(a,uint32(b)+44))
eX=b+24
eY=16
eZ=b+eY
kS=m.G0
bj=kS-eY
m.G0=bj
if g==0{goto n
}
e0=Fn358(m,g,no-np,bj+8)
a=m.M
if e0==0{goto n
}
if eX!=0{goto bX
}
bY:if eZ==0{goto n
}
nq= *_i64(a,uint32(bj)+8)
*_i64(a,uint32(eZ))=nq
n:m.G0=bj+16
r= *_i64(a,uint32(b)+16)
c= *_i32(a,uint32(b)+24)
kU= *_i32(a,uint32(b)+44)
if c!=kU{h=r
e=c
goto b
}
kV= *_i32(a,uint32(l0)+192)
if kV==0{h=r
e=c
goto b
}
e1= *_i32(a,uint32(b)+28)
if c<0{goto o
}
kW= *_i32(a,uint32(l0)+68)
if kW==0{goto o
}
if e1!=0{goto o
}
nr= *_i64(a,uint32(l0)+176)
e2=b+12
kX=m.G0
bk=kX-16
m.G0=bk
if g==0{goto p
}
e3=Fn358(m,g,nr-base.I64_extend_i32_u(c)-7200,bk+8)
a=m.M
if e3==0{goto p
}
if e2!=0{goto bZ
}
b0:if b==0{goto p
}
ns= *_i64(a,uint32(bk)+8)
*_i64(a,uint32(b))=ns
p:m.G0=bk+16
W= *_i32(a,uint32(b)+12)
kZ= *_i32(a,uint32(b)+24)
if W==kZ{h=r
e=c
goto b
}
nt= *_i64(a,uint32(b))
dY= *_i64(a,uint32(b)+16)
dZ= *_i64(a,uint32(l0)+176)
k0=base.B2i32(dZ-base.I64_extend_i32_s(W)<dY)
if dZ-base.I64_extend_i32_s(W)<dY{goto b1
}
kn=r
b2:if dZ-base.I64_extend_i32_s(W)<dY{goto b3
}
e4=c
b4:h=kn
e=e4
b: *_i32(a,uint32(l0)+212)=1
kp= *_i64(a,uint32(l0)+176)
if h!=int64(-9223372036854775807-1){goto b5
}
fb=e
b6: *_i64(a,uint32(l0)+176)=kp+base.I64_extend_i32_s(0-fb)
Fn393(m,l0,g)
a=m.M
k6=m.ExcPending
if k6!=0{goto b7
}
l:fc=0
*_i32(a,uint32(l0)+136)=fc
*_i32(a,uint32(l0)+204)=1
*_i32(a,uint32(l0)+196)=fc
*_i64(a,uint32(l0)+168)=0
m.G0=b+48
return
Q:fd=1
*_i64(a,uint32(l0)+16)=fd
k9= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+80)=0
la= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=k9+la+fd
goto g
P: *_i64(a,uint32(l0)+16)=1
k7= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+80)=0
k8= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=k7+k8
goto g
S: *_i64(a,uint32(l0)+16)=0
lb= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=lb+1
goto v
R: *_i64(a,uint32(l0)+16)=1
goto v
T:lc= *_i64(a,uint32(l0)+40)
fe= -1
cq=1000000
ff=base.I64_div_u_s(Y^fe,cq)
*_i64(a,uint32(l0)+40)=lc+(ff^fe)
fg=Y+ff*cq+cq
*_i64(a,uint32(l0)+48)=fg
bm=fg
goto U
V:le= *_i64(a,uint32(l0)+32)
fj= -1
cr=60
fk=base.I64_div_u_s(Z^fj,cr)
*_i64(a,uint32(l0)+32)=le+(fk^fj)
fl=Z+fk*cr+cr
*_i64(a,uint32(l0)+40)=fl
aa=fl
goto W
X:fm=60
fn=base.I64_div_u_s(aa,fm)
lf= *_i64(a,uint32(l0)+32)
fo=fn+lf
*_i64(a,uint32(l0)+32)=fo
*_i64(a,uint32(l0)+40)=aa-fn*fm
ab=fo
goto Y
Z:fq= -1
cs=60
fr=base.I64_div_u_s(ab^fq,cs)
fs=fp+(fr^fq)
*_i64(a,uint32(l0)+24)=fs
ft=ab+fr*cs+cs
*_i64(a,uint32(l0)+32)=ft
bn=ft
ct=fs
goto aa
ab:fu=60
fv=base.I64_div_u_s(bn,fu)
fw=ct+fv
*_i64(a,uint32(l0)+24)=fw
*_i64(a,uint32(l0)+32)=bn-fv*fu
ac=fw
goto ac
ad:lh= *_i64(a,uint32(l0)+16)
fx= -1
cu=24
fy=base.I64_div_u_s(ac^fx,cu)
*_i64(a,uint32(l0)+16)=lh+(fy^fx)
fz=ac+fy*cu+cu
*_i64(a,uint32(l0)+24)=fz
bo=fz
goto ae
af:lj= *_i64(a,uint32(l0))
cv=12
fC=base.I64_div_s(0-bp,cv)
*_i64(a,uint32(l0))=lj+(fC^ -1)
fD=bp+fC*cv+cv
*_i64(a,uint32(l0)+8)=fD
ad=fD
goto ag
ah:fE=12
fF=base.I64_div_u_s(ad,fE)
lk= *_i64(a,uint32(l0))
fG=fF+lk
*_i64(a,uint32(l0))=fG
fH=ad-fF*fE
*_i64(a,uint32(l0)+8)=fH
bq=fH
cw=fG
goto ai
aj:ae=bq
af=fI
fJ=bq
cx=cw
b8:if uint64(af-146097)<=18446744073709259422{goto b9
}
br=af
cy=cx
ca:if ae<=0{goto cb
}
ag=ae
fQ=fJ
cB=cy
cc:if 13<=ag{goto cd
}
i=ag
cD=fQ
j=cB
ce:if j&3!=0{bc=10237328
goto G
}
lm=base.I64_rem_s(j,int64(100))
if lm!=0{bc=10237264
goto G
}
ln=base.I64_rem_s(j,int64(400))
if ln==0{goto cf
}
d1=10237328
cg:bc=d1
G:if 0<br{goto ch
}
if i<=0{am=cD
goto ci
}
d2=base.I32_wrap_i64(i)
kv=base.B2i32(i==1)
if i==1{goto cj
}
d3=d2-1
ck:cE=j-base.I64_extend_i32_u(kv)
if cE&3==0{goto cl
}
d7=10237328
cm:fU=i-1
*_i64(a,uint32(x))=fU
lq=int64(*_i32(a,uint32(d7+d3<<2)))
ah=br+lq
*_i64(a,uint32(y))=ah
if ah<=0{goto cn
}
fY=ah
cG=fU
co:G=cG
bs=fY
fZ=cG
eb=1
cp:ec=base.I32_wrap_i64(G)
f0=int64(*_i32(a,uint32(bc+ec<<2)))
if bs<=f0{ak=G
al=bs
H=fZ
S=eb
goto c
}
f1=G+1
*_i64(a,uint32(x))=f1
ai=bs-f0
*_i64(a,uint32(y))=ai
ed=1
if ai<=0{cH=ai
bv=f1
goto q
}
if 11<G{f6=ai
goto cq
}
bt=G
bu=ai
ca=bc+ec<<2+4
cr:f2=int64(*_i32(a,uint32(ca)))
if bu<=f2{goto cs
}
f3=bt+2
*_i64(a,uint32(x))=f3
aj=bu-f2
*_i64(a,uint32(y))=aj
if aj<=0{cH=aj
bv=f3
goto q
}
f4=bt+1
if f4<=11{bt=f4
bu=aj
ca=ca+4
goto cr
}
f6=aj
cq:f7=13
ak=f7
al=f6
H=f7
S=ed
c:if S!=0{ae=ak
af=al
fJ=H
cx=j
goto b8
}
am=H
ci:if am<=0{goto ct
}
bw=am
gb=j
cu:if 13<=bw{goto cv
}
cw:goto ao
b9:fK=146097
fL=base.I64_div_s(af,fK)
fM=af-fL*fK
*_i64(a,uint32(l0)+16)=fM
fN=cx+fL*400
*_i64(a,uint32(l0))=fN
br=fM
cy=fN
goto ca
cb:cz=12
fO=base.I64_div_s(0-ae,cz)
fP=cy+(fO^ -1)
*_i64(a,uint32(l0))=fP
cA=ae+fO*cz+cz
*_i64(a,uint32(l0)+8)=cA
ag=cA
fQ=cA
cB=fP
goto cc
cd:fR=12
fS=base.I64_div_u_s(ag,fR)
fT=cB+fS
*_i64(a,uint32(l0))=fT
cC=ag-fS*fR
*_i64(a,uint32(l0)+8)=cC
i=cC
cD=cC
j=fT
goto ce
cf:d1=10237264
goto cg
q:ak=bv
al=cH
H=bv
S=ed
goto c
cs:cH=bu
bv=bt+1
goto q
cx: *_i64(a,uint32(y))=F
*_i64(a,uint32(x))=fX+1
f5=0
ak=f5
al=F
H=f5
S=d8
goto c
ch:G=i
bs=br
fZ=cD
eb=0
goto cp
cj:d3=12
goto ck
cl:d4=10237264
lo=base.I64_rem_s(cE,int64(400))
if lo==0{goto cy
}
d5=10237328
cz:lp=base.I64_rem_s(cE,int64(100))
if lp!=0{goto cA
}
d6=d5
cB:d7=d6
goto cm
cy:d5=d4
goto cz
cA:d6=d4
goto cB
cn:d8=1
if i==1{goto cC
}
fV=ah
t=i-2
b8=d2-2
cD:kw=base.B2i32(t==0)
if t==0{goto cE
}
d9=b8
cF:cF=j-base.I64_extend_i32_u(kw)
if cF&3==0{goto cG
}
cH:b9=10237328
H:lt=int64(*_i32(a,uint32(b9+d9<<2)))
F=fV+lt
if F<=0{goto cI
}
*_i64(a,uint32(x))=t
*_i64(a,uint32(y))=F
fY=F
cG=t
goto co
cC:ak=0
al=ah
H=0
S=d8
goto c
cE:d9=12
goto cF
cG:lr=base.I64_rem_s(cF,int64(400))
ea=10237264
ls=base.I64_rem_s(cF,int64(100))
if ls!=0{b9=ea
goto H
}
if lr==0{b9=ea
goto H
}
goto cH
cI:fW=1
fX=t-fW
if t+fW<2{goto cx
}
fV=F
t=fX
b8=b8-1
goto cD
ct:cI=12
f8=base.I64_div_s(0-am,cI)
f9=j+(f8^ -1)
*_i64(a,uint32(l0))=f9
ga=am+f8*cI+cI
*_i64(a,uint32(l0)+8)=ga
bw=ga
gb=f9
goto cu
cv:gc=12
gd=base.I64_div_u_s(bw,gc)
*_i64(a,uint32(l0))=gb+gd
*_i64(a,uint32(l0)+8)=bw-gd*gc
goto cw
ak:gf=ge+573372
goto al
am:gq=3
goto an
ap:ee=9854368
if cM!=0{cb=ee
goto y
}
if cN==0{cb=ee
goto y
}
goto aq
ar:bd= *_i32(a,uint32(l0)+128)
if bx==0{goto cJ
}
if bd!=0{cd=bd
goto I
}
cc=7
cK: *_i32(a,uint32(l0)+128)=cc
cd=cc
I:lE= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=base.I64_extend_i32_s(cd)+(lE-bx)
goto x
cJ:if bd!=0{cc=bd-7
goto cK
}
cd=0
goto I
as:if gv<0{cP=ao
goto z
}
if base.I64_extend_i32_s(0-ef)<ao{cP=ao
goto z
}
goto at
au:lF= *_i64(a,uint32(l0)+16)
gw=lF+cP
goto av
aw:lH= *_i64(a,uint32(l0)+40)
gx= -1
cQ=1000000
gy=base.I64_div_u_s(ap^gx,cQ)
*_i64(a,uint32(l0)+40)=lH+(gy^gx)
gz=ap+gy*cQ+cQ
*_i64(a,uint32(l0)+48)=gz
by=gz
goto ax
ay:lJ= *_i64(a,uint32(l0)+32)
gC= -1
cR=60
gD=base.I64_div_u_s(aq^gC,cR)
*_i64(a,uint32(l0)+32)=lJ+(gD^gC)
gE=aq+gD*cR+cR
*_i64(a,uint32(l0)+40)=gE
ar=gE
goto az
aA:gF=60
gG=base.I64_div_u_s(ar,gF)
lK= *_i64(a,uint32(l0)+32)
gH=gG+lK
*_i64(a,uint32(l0)+32)=gH
*_i64(a,uint32(l0)+40)=ar-gG*gF
as=gH
goto aB
aC:gJ= -1
cS=60
gK=base.I64_div_u_s(as^gJ,cS)
gL=gI+(gK^gJ)
*_i64(a,uint32(l0)+24)=gL
gM=as+gK*cS+cS
*_i64(a,uint32(l0)+32)=gM
bz=gM
cT=gL
goto aD
aE:gN=60
gO=base.I64_div_u_s(bz,gN)
gP=cT+gO
*_i64(a,uint32(l0)+24)=gP
*_i64(a,uint32(l0)+32)=bz-gO*gN
at=gP
goto aF
aG:lM= *_i64(a,uint32(l0)+16)
gQ= -1
cU=24
gR=base.I64_div_u_s(at^gQ,cU)
*_i64(a,uint32(l0)+16)=lM+(gR^gQ)
gS=at+gR*cU+cU
*_i64(a,uint32(l0)+24)=gS
bA=gS
goto aH
aI:lO= *_i64(a,uint32(l0))
cV=12
gV=base.I64_div_s(0-bB,cV)
*_i64(a,uint32(l0))=lO+(gV^ -1)
gW=bB+gV*cV+cV
*_i64(a,uint32(l0)+8)=gW
au=gW
goto aJ
aK:gX=12
gY=base.I64_div_u_s(au,gX)
lP= *_i64(a,uint32(l0))
gZ=gY+lP
*_i64(a,uint32(l0))=gZ
g0=au-gY*gX
*_i64(a,uint32(l0)+8)=g0
bC=g0
cW=gZ
goto aL
aM:av=bC
aw=g1
g2=bC
cX=cW
cL:if uint64(aw-146097)<=18446744073709259422{goto cM
}
bD=aw
cY=cX
cN:if av<=0{goto cO
}
ax=av
g9=g2
c1=cY
cP:if 13<=ax{goto cQ
}
k=ax
c3=g9
l=c1
cR:if l&3!=0{be=10237328
goto J
}
lR=base.I64_rem_s(l,int64(100))
if lR!=0{be=10237264
goto J
}
lS=base.I64_rem_s(l,int64(400))
if lS==0{goto cS
}
eg=10237328
cT:be=eg
J:if 0<bD{goto cU
}
if k<=0{aD=c3
goto cV
}
eh=base.I32_wrap_i64(k)
kz=base.B2i32(k==1)
if k==1{goto cW
}
ei=eh-1
cX:c4=l-base.I64_extend_i32_u(kz)
if c4&3==0{goto cY
}
em=10237328
cZ:hd=k-1
*_i64(a,uint32(z))=hd
lV=int64(*_i32(a,uint32(em+ei<<2)))
ay=bD+lV
*_i64(a,uint32(A))=ay
if ay<=0{goto c0
}
hh=ay
c6=hd
c1:J=c6
bE=hh
hi=c6
eq=1
c2:er=base.I32_wrap_i64(J)
hj=int64(*_i32(a,uint32(be+er<<2)))
if bE<=hj{aB=J
aC=bE
K=hi
T=eq
goto d
}
hk=J+1
*_i64(a,uint32(z))=hk
az=bE-hj
*_i64(a,uint32(A))=az
es=1
if az<=0{c7=az
bH=hk
goto r
}
if 11<J{hp=az
goto c3
}
bF=J
bG=az
ch=be+er<<2+4
c4:hl=int64(*_i32(a,uint32(ch)))
if bG<=hl{goto c5
}
hm=bF+2
*_i64(a,uint32(z))=hm
aA=bG-hl
*_i64(a,uint32(A))=aA
if aA<=0{c7=aA
bH=hm
goto r
}
hn=bF+1
if hn<=11{bF=hn
bG=aA
ch=ch+4
goto c4
}
hp=aA
c3:hq=13
aB=hq
aC=hp
K=hq
T=es
d:if T!=0{av=aB
aw=aC
g2=K
cX=l
goto cL
}
aD=K
cV:if aD<=0{goto c6
}
bI=aD
hu=l
c7:if 13<=bI{goto c8
}
c9:goto aR
cM:g3=146097
g4=base.I64_div_s(aw,g3)
g5=aw-g4*g3
*_i64(a,uint32(l0)+16)=g5
g6=cX+g4*400
*_i64(a,uint32(l0))=g6
bD=g5
cY=g6
goto cN
cO:cZ=12
g7=base.I64_div_s(0-av,cZ)
g8=cY+(g7^ -1)
*_i64(a,uint32(l0))=g8
c0=av+g7*cZ+cZ
*_i64(a,uint32(l0)+8)=c0
ax=c0
g9=c0
c1=g8
goto cP
cQ:ha=12
hb=base.I64_div_u_s(ax,ha)
hc=c1+hb
*_i64(a,uint32(l0))=hc
c2=ax-hb*ha
*_i64(a,uint32(l0)+8)=c2
k=c2
c3=c2
l=hc
goto cR
cS:eg=10237264
goto cT
r:aB=bH
aC=c7
K=bH
T=es
goto d
c5:c7=bG
bH=bF+1
goto r
da: *_i64(a,uint32(A))=I
*_i64(a,uint32(z))=hg+1
ho=0
aB=ho
aC=I
K=ho
T=en
goto d
cU:J=k
bE=bD
hi=c3
eq=0
goto c2
cW:ei=12
goto cX
cY:ej=10237264
lT=base.I64_rem_s(c4,int64(400))
if lT==0{goto db
}
ek=10237328
dc:lU=base.I64_rem_s(c4,int64(100))
if lU!=0{goto dd
}
el=ek
de:em=el
goto cZ
db:ek=ej
goto dc
dd:el=ej
goto de
c0:en=1
if k==1{goto df
}
he=ay
u=k-2
cf=eh-2
dg:kA=base.B2i32(u==0)
if u==0{goto dh
}
eo=cf
di:c5=l-base.I64_extend_i32_u(kA)
if c5&3==0{goto dj
}
dk:cg=10237328
K:lY=int64(*_i32(a,uint32(cg+eo<<2)))
I=he+lY
if I<=0{goto dl
}
*_i64(a,uint32(z))=u
*_i64(a,uint32(A))=I
hh=I
c6=u
goto c1
df:aB=0
aC=ay
K=0
T=en
goto d
dh:eo=12
goto di
dj:lW=base.I64_rem_s(c5,int64(400))
ep=10237264
lX=base.I64_rem_s(c5,int64(100))
if lX!=0{cg=ep
goto K
}
if lW==0{cg=ep
goto K
}
goto dk
dl:hf=1
hg=u-hf
if u+hf<2{goto da
}
he=I
u=hg
cf=cf-1
goto dg
c6:c8=12
hr=base.I64_div_s(0-aD,c8)
hs=l+(hr^ -1)
*_i64(a,uint32(l0))=hs
ht=aD+hr*c8+c8
*_i64(a,uint32(l0)+8)=ht
bI=ht
hu=hs
goto c7
c8:hv=12
hw=base.I64_div_u_s(bI,hv)
*_i64(a,uint32(l0))=hu+hw
*_i64(a,uint32(l0)+8)=bI-hw*hv
goto c9
aN:hy=hx+573372
goto aO
aP:hI=3
goto aQ
aS:l8= *_i64(a,uint32(l0)+48)
l9= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l0)+48)=l8+l9
ma= *_i64(a,uint32(l0)+40)
mb= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l0)+40)=ma+mb
mc= *_i64(a,uint32(l0)+32)
md= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(l0)+32)=mc+md
me= *_i64(a,uint32(l0)+24)
mf= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(l0)+24)=me+mf
mg= *_i64(a,uint32(l0)+16)
mh= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(l0)+16)=mg+mh
mi= *_i64(a,uint32(l0)+8)
mj= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+8)=mi+mj
mk= *_i64(a,uint32(l0))
ml= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0))=mk+ml
goto aT
aV: *_i64(a,uint32(l0)+16)=0
mm= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=mm+1
goto B
aU: *_i64(a,uint32(l0)+16)=1
goto B
aW:mn= *_i64(a,uint32(l0)+40)
hK= -1
db=1000000
hL=base.I64_div_u_s(aF^hK,db)
*_i64(a,uint32(l0)+40)=mn+(hL^hK)
hM=aF+hL*db+db
*_i64(a,uint32(l0)+48)=hM
bJ=hM
goto aX
aY:mp= *_i64(a,uint32(l0)+32)
hP= -1
dc=60
hQ=base.I64_div_u_s(aG^hP,dc)
*_i64(a,uint32(l0)+32)=mp+(hQ^hP)
hR=aG+hQ*dc+dc
*_i64(a,uint32(l0)+40)=hR
aH=hR
goto aZ
a0:hS=60
hT=base.I64_div_u_s(aH,hS)
mq= *_i64(a,uint32(l0)+32)
hU=hT+mq
*_i64(a,uint32(l0)+32)=hU
*_i64(a,uint32(l0)+40)=aH-hT*hS
aI=hU
goto a1
a2:hW= -1
dd=60
hX=base.I64_div_u_s(aI^hW,dd)
hY=hV+(hX^hW)
*_i64(a,uint32(l0)+24)=hY
hZ=aI+hX*dd+dd
*_i64(a,uint32(l0)+32)=hZ
bK=hZ
de=hY
goto a3
a4:h0=60
h1=base.I64_div_u_s(bK,h0)
h2=de+h1
*_i64(a,uint32(l0)+24)=h2
*_i64(a,uint32(l0)+32)=bK-h1*h0
aJ=h2
goto a5
a6:ms= *_i64(a,uint32(l0)+16)
h3= -1
df=24
h4=base.I64_div_u_s(aJ^h3,df)
*_i64(a,uint32(l0)+16)=ms+(h4^h3)
h5=aJ+h4*df+df
*_i64(a,uint32(l0)+24)=h5
bL=h5
goto a7
a8:mu= *_i64(a,uint32(l0))
dg=12
h8=base.I64_div_s(0-bM,dg)
*_i64(a,uint32(l0))=mu+(h8^ -1)
h9=bM+h8*dg+dg
*_i64(a,uint32(l0)+8)=h9
aK=h9
goto a9
ba:ia=12
ib=base.I64_div_u_s(aK,ia)
mv= *_i64(a,uint32(l0))
ic=ib+mv
*_i64(a,uint32(l0))=ic
id=aK-ib*ia
*_i64(a,uint32(l0)+8)=id
bN=id
dh=ic
goto bb
bc:aL=bN
aM=ie
ig=bN
di=dh
dm:if uint64(aM-146097)<=18446744073709259422{goto dn
}
bO=aM
dj=di
do:if aL<=0{goto dp
}
aN=aL
in=ig
dm=dj
dq:if 13<=aN{goto dr
}
n=aN
do=in
o=dm
ds:if o&3!=0{bf=10237328
goto L
}
mx=base.I64_rem_s(o,int64(100))
if mx!=0{bf=10237264
goto L
}
my=base.I64_rem_s(o,int64(400))
if my==0{goto dt
}
et=10237328
du:bf=et
L:if 0<bO{goto dv
}
if n<=0{aT=do
goto dw
}
eu=base.I32_wrap_i64(n)
kD=base.B2i32(n==1)
if n==1{goto dx
}
ev=eu-1
dy:dp=o-base.I64_extend_i32_u(kD)
if dp&3==0{goto dz
}
ez=10237328
dA:ir=n-1
*_i64(a,uint32(B))=ir
mB=int64(*_i32(a,uint32(ez+ev<<2)))
aO=bO+mB
*_i64(a,uint32(C))=aO
if aO<=0{goto dB
}
iv=aO
dr=ir
dC:N=dr
bP=iv
iw=dr
eD=1
dD:eE=base.I32_wrap_i64(N)
ix=int64(*_i32(a,uint32(bf+eE<<2)))
if bP<=ix{aR=N
aS=bP
O=iw
U=eD
goto e
}
iy=N+1
*_i64(a,uint32(B))=iy
aP=bP-ix
*_i64(a,uint32(C))=aP
eF=1
if aP<=0{ds=aP
bS=iy
goto s
}
if 11<N{iD=aP
goto dE
}
bQ=N
bR=aP
ck=bf+eE<<2+4
dF:iz=int64(*_i32(a,uint32(ck)))
if bR<=iz{goto dG
}
iA=bQ+2
*_i64(a,uint32(B))=iA
aQ=bR-iz
*_i64(a,uint32(C))=aQ
if aQ<=0{ds=aQ
bS=iA
goto s
}
iB=bQ+1
if iB<=11{bQ=iB
bR=aQ
ck=ck+4
goto dF
}
iD=aQ
dE:iE=13
aR=iE
aS=iD
O=iE
U=eF
e:if U!=0{aL=aR
aM=aS
ig=O
di=o
goto dm
}
aT=O
dw:if aT<=0{goto dH
}
bT=aT
iI=o
dI:if 13<=bT{goto dJ
}
dK:goto bh
dn:ih=146097
ii=base.I64_div_s(aM,ih)
ij=aM-ii*ih
*_i64(a,uint32(l0)+16)=ij
ik=di+ii*400
*_i64(a,uint32(l0))=ik
bO=ij
dj=ik
goto do
dp:dk=12
il=base.I64_div_s(0-aL,dk)
im=dj+(il^ -1)
*_i64(a,uint32(l0))=im
dl=aL+il*dk+dk
*_i64(a,uint32(l0)+8)=dl
aN=dl
in=dl
dm=im
goto dq
dr:io=12
ip=base.I64_div_u_s(aN,io)
iq=dm+ip
*_i64(a,uint32(l0))=iq
dn=aN-ip*io
*_i64(a,uint32(l0)+8)=dn
n=dn
do=dn
o=iq
goto ds
dt:et=10237264
goto du
s:aR=bS
aS=ds
O=bS
U=eF
goto e
dG:ds=bR
bS=bQ+1
goto s
dL: *_i64(a,uint32(C))=L
*_i64(a,uint32(B))=iu+1
iC=0
aR=iC
aS=L
O=iC
U=eA
goto e
dv:N=n
bP=bO
iw=do
eD=0
goto dD
dx:ev=12
goto dy
dz:ew=10237264
mz=base.I64_rem_s(dp,int64(400))
if mz==0{goto dM
}
ex=10237328
dN:mA=base.I64_rem_s(dp,int64(100))
if mA!=0{goto dO
}
ey=ex
dP:ez=ey
goto dA
dM:ex=ew
goto dN
dO:ey=ew
goto dP
dB:eA=1
if n==1{goto dQ
}
is=aO
v=n-2
ci=eu-2
dR:kE=base.B2i32(v==0)
if v==0{goto dS
}
eB=ci
dT:dq=o-base.I64_extend_i32_u(kE)
if dq&3==0{goto dU
}
dV:cj=10237328
M:mE=int64(*_i32(a,uint32(cj+eB<<2)))
L=is+mE
if L<=0{goto dW
}
*_i64(a,uint32(B))=v
*_i64(a,uint32(C))=L
iv=L
dr=v
goto dC
dQ:aR=0
aS=aO
O=0
U=eA
goto e
dS:eB=12
goto dT
dU:mC=base.I64_rem_s(dq,int64(400))
eC=10237264
mD=base.I64_rem_s(dq,int64(100))
if mD!=0{cj=eC
goto M
}
if mC==0{cj=eC
goto M
}
goto dV
dW:it=1
iu=v-it
if v+it<2{goto dL
}
is=L
v=iu
ci=ci-1
goto dR
dH:dt=12
iF=base.I64_div_s(0-aT,dt)
iG=o+(iF^ -1)
*_i64(a,uint32(l0))=iG
iH=aT+iF*dt+dt
*_i64(a,uint32(l0)+8)=iH
bT=iH
iI=iG
goto dI
dJ:iJ=12
iK=base.I64_div_u_s(bT,iJ)
*_i64(a,uint32(l0))=iI+iK
*_i64(a,uint32(l0)+8)=bT-iK*iJ
goto dK
bd:iM=iL+573372
goto be
bf:iW=3
goto bg
bi:eG=9854368
if dy!=0{cl=eG
goto E
}
if dz==0{cl=eG
goto E
}
goto bj
bk:if aV==0{goto dX
}
if s==6{goto dY
}
if 5<aV+s{goto dZ
}
i3=d
d0:f=i3
goto a
dX:if 6<uint64(s){f=d
goto a
}
switch base.I32_wrap_i64(s)-1{case 0,1,2,3,4:f=d
goto a
case 5:goto d1
default:}
f=d-2
goto a
d1:f=d-1
goto a
dY:f=d+1
goto a
dZ:i3=d+2
goto d0
bl:if 6<uint64(s){f=d
goto a
}
switch base.I32_wrap_i64(s)-1{case 0,1,2,3,4:f=d
goto a
case 5:goto d2
default:}
f=d+1
goto a
d2:f=d+2
goto a
bm:f=d-1
goto a
bn:i4=d-2
goto bo
bp:mQ= *_i64(a,uint32(l0)+40)
i5= -1
dB=1000000
i6=base.I64_div_u_s(aW^i5,dB)
*_i64(a,uint32(l0)+40)=mQ+(i6^i5)
i7=aW+i6*dB+dB
*_i64(a,uint32(l0)+48)=i7
bU=i7
goto bq
br:mS= *_i64(a,uint32(l0)+32)
ja= -1
dC=60
jb=base.I64_div_u_s(aX^ja,dC)
*_i64(a,uint32(l0)+32)=mS+(jb^ja)
jc=aX+jb*dC+dC
*_i64(a,uint32(l0)+40)=jc
aY=jc
goto bs
bt:jd=60
je=base.I64_div_u_s(aY,jd)
mT= *_i64(a,uint32(l0)+32)
jf=je+mT
*_i64(a,uint32(l0)+32)=jf
*_i64(a,uint32(l0)+40)=aY-je*jd
aZ=jf
goto bu
bv:jh= -1
dD=60
ji=base.I64_div_u_s(aZ^jh,dD)
jj=jg+(ji^jh)
*_i64(a,uint32(l0)+24)=jj
jk=aZ+ji*dD+dD
*_i64(a,uint32(l0)+32)=jk
bV=jk
dE=jj
goto bw
bx:jl=60
jm=base.I64_div_u_s(bV,jl)
jn=dE+jm
*_i64(a,uint32(l0)+24)=jn
*_i64(a,uint32(l0)+32)=bV-jm*jl
a0=jn
goto by
bz:mV= *_i64(a,uint32(l0)+16)
jo= -1
dF=24
jp=base.I64_div_u_s(a0^jo,dF)
*_i64(a,uint32(l0)+16)=mV+(jp^jo)
jq=a0+jp*dF+dF
*_i64(a,uint32(l0)+24)=jq
bW=jq
goto bA
bB:mX= *_i64(a,uint32(l0))
dG=12
jt=base.I64_div_s(0-bX,dG)
*_i64(a,uint32(l0))=mX+(jt^ -1)
ju=bX+jt*dG+dG
*_i64(a,uint32(l0)+8)=ju
a1=ju
goto bC
bD:jv=12
jw=base.I64_div_u_s(a1,jv)
mY= *_i64(a,uint32(l0))
jx=jw+mY
*_i64(a,uint32(l0))=jx
jy=a1-jw*jv
*_i64(a,uint32(l0)+8)=jy
bY=jy
dH=jx
goto bE
bF:a2=bY
a3=jz
jA=bY
dI=dH
d3:if uint64(a3-146097)<=18446744073709259422{goto d4
}
bZ=a3
dJ=dI
d5:if a2<=0{goto d6
}
a4=a2
jH=jA
dM=dJ
d7:if 13<=a4{goto d8
}
p=a4
dO=jH
q=dM
d9:if q&3!=0{bg=10237328
goto N
}
m0=base.I64_rem_s(q,int64(100))
if m0!=0{bg=10237264
goto N
}
m1=base.I64_rem_s(q,int64(400))
if m1==0{goto ea
}
eH=10237328
eb:bg=eH
N:if 0<bZ{goto ec
}
if p<=0{ba=dO
goto ed
}
eI=base.I32_wrap_i64(p)
kI=base.B2i32(p==1)
if p==1{goto ee
}
eJ=eI-1
ef:dP=q-base.I64_extend_i32_u(kI)
if dP&3==0{goto eg
}
eN=10237328
eh:jL=p-1
*_i64(a,uint32(D))=jL
m4=int64(*_i32(a,uint32(eN+eJ<<2)))
a5=bZ+m4
*_i64(a,uint32(E))=a5
if a5<=0{goto ei
}
jP=a5
dR=jL
ej:Q=dR
b0=jP
jQ=dR
eR=1
ek:eS=base.I32_wrap_i64(Q)
jR=int64(*_i32(a,uint32(bg+eS<<2)))
if b0<=jR{a8=Q
a9=b0
R=jQ
V=eR
goto f
}
jS=Q+1
*_i64(a,uint32(D))=jS
a6=b0-jR
*_i64(a,uint32(E))=a6
eT=1
if a6<=0{dS=a6
b3=jS
goto t
}
if 11<Q{jX=a6
goto el
}
b1=Q
b2=a6
co=bg+eS<<2+4
em:jT=int64(*_i32(a,uint32(co)))
if b2<=jT{goto en
}
jU=b1+2
*_i64(a,uint32(D))=jU
a7=b2-jT
*_i64(a,uint32(E))=a7
if a7<=0{dS=a7
b3=jU
goto t
}
jV=b1+1
if jV<=11{b1=jV
b2=a7
co=co+4
goto em
}
jX=a7
el:jY=13
a8=jY
a9=jX
R=jY
V=eT
f:if V!=0{a2=a8
a3=a9
jA=R
dI=q
goto d3
}
ba=R
ed:if ba<=0{goto eo
}
b4=ba
j2=q
ep:if 13<=b4{goto eq
}
er:goto bK
d4:jB=146097
jC=base.I64_div_s(a3,jB)
jD=a3-jC*jB
*_i64(a,uint32(l0)+16)=jD
jE=dI+jC*400
*_i64(a,uint32(l0))=jE
bZ=jD
dJ=jE
goto d5
d6:dK=12
jF=base.I64_div_s(0-a2,dK)
jG=dJ+(jF^ -1)
*_i64(a,uint32(l0))=jG
dL=a2+jF*dK+dK
*_i64(a,uint32(l0)+8)=dL
a4=dL
jH=dL
dM=jG
goto d7
d8:jI=12
jJ=base.I64_div_u_s(a4,jI)
jK=dM+jJ
*_i64(a,uint32(l0))=jK
dN=a4-jJ*jI
*_i64(a,uint32(l0)+8)=dN
p=dN
dO=dN
q=jK
goto d9
ea:eH=10237264
goto eb
t:a8=b3
a9=dS
R=b3
V=eT
goto f
en:dS=b2
b3=b1+1
goto t
es: *_i64(a,uint32(E))=P
*_i64(a,uint32(D))=jO+1
jW=0
a8=jW
a9=P
R=jW
V=eO
goto f
ec:Q=p
b0=bZ
jQ=dO
eR=0
goto ek
ee:eJ=12
goto ef
eg:eK=10237264
m2=base.I64_rem_s(dP,int64(400))
if m2==0{goto et
}
eL=10237328
eu:m3=base.I64_rem_s(dP,int64(100))
if m3!=0{goto ev
}
eM=eL
ew:eN=eM
goto eh
et:eL=eK
goto eu
ev:eM=eK
goto ew
ei:eO=1
if p==1{goto ex
}
jM=a5
w=p-2
cm=eI-2
ey:kJ=base.B2i32(w==0)
if w==0{goto ez
}
eP=cm
eA:dQ=q-base.I64_extend_i32_u(kJ)
if dQ&3==0{goto eB
}
eC:cn=10237328
O:m7=int64(*_i32(a,uint32(cn+eP<<2)))
P=jM+m7
if P<=0{goto eD
}
*_i64(a,uint32(D))=w
*_i64(a,uint32(E))=P
jP=P
dR=w
goto ej
ex:a8=0
a9=a5
R=0
V=eO
goto f
ez:eP=12
goto eA
eB:m5=base.I64_rem_s(dQ,int64(400))
eQ=10237264
m6=base.I64_rem_s(dQ,int64(100))
if m6!=0{cn=eQ
goto O
}
if m5==0{cn=eQ
goto O
}
goto eC
eD:jN=1
jO=w-jN
if w+jN<2{goto es
}
jM=P
w=jO
cm=cm-1
goto ey
eo:dT=12
jZ=base.I64_div_s(0-ba,dT)
j0=q+(jZ^ -1)
*_i64(a,uint32(l0))=j0
j1=ba+jZ*dT+dT
*_i64(a,uint32(l0)+8)=j1
b4=j1
j2=j0
goto ep
eq:j3=12
j4=base.I64_div_u_s(b4,j3)
*_i64(a,uint32(l0))=j2+j4
*_i64(a,uint32(l0)+8)=b4-j4*j3
goto er
bG:j6=j5+573372
goto bH
bI:kg=3
goto bJ
bL:kj= -3
goto bM
bN:kk=b5-399
goto bO
bR:kO= *_i32(a,uint32(l0)+64)
g=kO
goto bS
bQ: *_i32(a,uint32(l0)+212)=1
kM= *_i32(a,uint32(l0)+68)
kN= *_i32(a,uint32(l0)+56)
*_i64(a,uint32(l0)+176)=b6+base.I64_extend_i32_s(kM*-3600-kN)
goto l
bP: *_i32(a,uint32(l0)+212)=1
kL= *_i32(a,uint32(l0)+56)
*_i64(a,uint32(l0)+176)=b6+base.I64_extend_i32_s(0-kL)
goto l
bT:kQ= *_i32(a,uint32(cp))
*_i32(a,uint32(eU))=kQ
goto bU
bV:kR= *_i32(a,uint32(cp)+4)
*_i32(a,uint32(eW))=kR
goto bW
bX:kT= *_i32(a,uint32(e0))
*_i32(a,uint32(eX))=kT
goto bY
o:if 0<c{h=r
e=c
goto b
}
if e1==0{h=r
e=c
goto b
}
k1= *_i32(a,uint32(l0)+68)
if k1!=0{h=r
e=c
goto b
}
nu= *_i64(a,uint32(l0)+176)
e5=b+12
k2=m.G0
bl=k2-16
m.G0=bl
if g==0{goto u
}
e6=Fn358(m,g,nu-base.I64_extend_i32_s(c)+7200,bl+8)
a=m.M
if e6==0{goto u
}
if e5!=0{goto eE
}
eF:if b==0{goto u
}
nv= *_i64(a,uint32(bl)+8)
*_i64(a,uint32(b))=nv
u:m.G0=bl+16
X= *_i32(a,uint32(b)+12)
k4= *_i32(a,uint32(b)+24)
if X==k4{h=r
e=c
goto b
}
b7= *_i64(a,uint32(b))
d0= *_i64(a,uint32(l0)+176)
k5=base.B2i32(d0-base.I64_extend_i32_s(X)<b7)
if d0-base.I64_extend_i32_s(X)<b7{goto eG
}
ko=b7
eH:if d0-base.I64_extend_i32_s(X)<b7{goto eI
}
e7=X
eJ:h=ko
e=e7
goto b
bZ:kY= *_i32(a,uint32(e3))
*_i32(a,uint32(e2))=kY
goto b0
b1:kn=nt
goto b2
b3:e4=W
goto b4
eE:k3= *_i32(a,uint32(e6))
*_i32(a,uint32(e5))=k3
goto eF
eG:ko=r
goto eH
eI:e7=c
goto eJ
b5:e8= *_i32(a,uint32(b)+44)
kq=kp-base.I64_extend_i32_s(e)
if h+base.I64_extend_i32_s(e8-e)<=kq{goto eK
}
e9=e
eL:if kq<h{goto eM
}
fa=e
eN:fb=fa
goto b6
eK:e9=e8
goto eL
eM:fa=e9
goto eN
b7:return
}
func Fn511(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,aq,b,ar,as,at,au,av,A,aw,ax,ay,az,aA,G,aB int32
var H,I,aC,c,J,aD,s,aE,aF,K,aG,aH,aI,aJ,aK,aL int32
var aM,B,L,aN,aO,t,aP,i,aQ,aR,aS,N,aT,u,aU,aV int32
var aW,aX,aY,aZ,O,a0,j,k,a1,P,a2,a3,a4,Q,a5,R int32
var S,a6,d,T,a7,v,a8,a9,U,ba,bb,bc,bd,w,be,bf int32
var C,bg,bh,bi,bj,V,bk,l,n,bl,W,bm,bn,bo,X,bp int32
var Y,Z,bq,e,aa,br,x,bs,bt,ab,bu,bv,bw,ac,bx,y int32
var by,ad,bz,o,bA,f,D,E,ae,bB,bC,bD,p,bE,bF,bG int32
var bH,af,bI,q,r,bJ,ag,bK,bL,bM,ah,bN,bO,bP,bQ,bR int32
var bS,bT,bU,bV,ai,bW,aj,ak,bX,g,al,bY,z,bZ,b0,am int32
var b1,b2,b3,b4,b5,b6,b7,an,b8,ao,b9 int32
var F,ap int64
_,_,_,_,_,_=bb,bv,bL,bN,bQ,b4
h=0
aq=m.G0
b=aq-128
m.G0=b
*_i32(a,uint32(b)+124)=h
*_i32(a,uint32(b)+52)=h
*_i32(a,uint32(b)+48)=h
*_i32(a,uint32(b)+44)=h
*_i32(a,uint32(b)+40)=h
ar= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+60
*_i32(a,uint32(b)+12)=b+68
*_i32(a,uint32(b)+8)=b+124
*_i32(a,uint32(b)+4)=b+56
*_i32(a,uint32(b))=b- -64
as=Fn11538(m,ar,8527545,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as== -1{goto c
}
*_i32(a,uint32(l1)+8)=2
au= *_i32(a,uint32(b)+56)
if au<0{goto n
}
A=Fn17197(m,24127388)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b)+64)
ay= *_i32(a,uint32(b)+56)
az=Fn17210(m,A,ax,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az<=0{goto o
}
aH=Fn19170(m,A,b+52)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto e
}
aJ= *_i32(a,uint32(b)+52)
aK= *_i32(a,uint32(b)+68)
aL=Fn19161(m,aJ,aK,b+48,b+44,b+40)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto e
}
B= *_i32(a,uint32(b)+124)
L=Fn13254(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=int32(*_u8(a,uint32(B)+8))
if aO==10{goto p
}
i=B
q:Fn13804(m,i)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=L
N=i
r: *_i32(a,uint32(b)+124)=N
aT= *_i32(a,uint32(b)+44)
if aT!=0{goto s
}
t:bd= *_i32(a,uint32(b)+48)
if bd!=0{goto u
}
v:ac= *_i32(a,uint32(b)+40)
if ac==0{goto w
}
bx= *_i32(a,uint32(ac))
y=bx
x:by= *_i32(a,uint32(b)+40)
if by==0{goto f
}
if y==0{goto f
}
ad=Fn13254(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(b)+112)=775
*_i32(a,uint32(b)+104)=ad
o=Fn17197(m,24127388)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if o==0{goto b
}
if y<=0{goto g
}
F=0
y:f= *_i32(a,uint32(b)+40)
D=0
if f==D{p=D
goto h
}
E= *_i32(a,uint32(f))
if E==0{p=D
goto h
}
ae=E-1
*_i32(a,uint32(f))=ae
bB= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=base.B2i32(bB!=0)|base.B2i32(E<3)
bC= *_i32(a,uint32(f)+4)
bD= *_i32(a,uint32(bC+ae<<2))
p=bD
h:if p==0{goto g
}
bE=Fn19141(m,o,p)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{goto i
}
bG=Fn17205(m,o,115,0,b+20)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG<=0{goto i
}
af= *_i32(a,uint32(b)+20)
bI= *_i32(a,uint32(af)+4)
q= *_i32(a,uint32(af))
r=Fn11462(m,(q+28)&-8)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(r)+16)=q
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
ag=r+20
if q!=0{goto z
}
A:bK=0
*_u8(a,uint32(q+ag))=uint8(bK)
*_i32(a,uint32(b)+32)=262
*_i32(a,uint32(b)+24)=r
bL=Fn13303(m,ad,F,b+24)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
i:ah=0
bN=Fn17205(m,o,1,ah,ah)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn20024(m,p)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
ap=F+1
if base.I64_extend_i32_u(y)!=ap{F=ap
goto y
}
g:bQ=Fn17198(m,o)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(b)+40)
Fn19439(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(b)+124)
Fn11557(m,bU,8533887,10,b+104)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=3
b:b4=Fn17198(m,A)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6= *_i32(a,uint32(b)+48)
Fn18570(m,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
an= *_i32(a,uint32(b)+44)
if an!=0{goto B
}
j:ao= *_i32(a,uint32(b)+52)
if ao==0{goto c
}
Fn19143(m,ao)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
c:m.G0=b+128
return
a:return
n:Fn11511(m,1,8841712,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
o:G=Fn17917(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if G==0{goto b
}
H= *(*int32)(unsafe.Add(a,_consts[0]))
if H==0{goto C
}
c=H
D:J=G
E:aD= *_i32(a,uint32(c)+64)
s=base.I32_rem_s(aD+1,int32(16))
*_i32(a,uint32(c)+64)=s
aE= *_i32(a,uint32(c)+68)
if aE==s{goto F
}
G: *_i32(a,uint32(c+s<<2))=J
K=Fn17917(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if K!=0{J=K
goto E
}
goto b
C:I=Fn11492(m,1,72)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=I
c=I
goto D
F:aF=base.I32_rem_s(base.I32_extend8_s(s+1),int32(16))
*_i32(a,uint32(c)+68)=aF
goto G
H: *_i32(a,uint32(b)+124)=0
b2= *_i32(a,uint32(b)+40)
Fn19451(m,b2,219)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
e:ai=Fn17917(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if ai==0{goto b
}
aj= *(*int32)(unsafe.Add(a,_consts[0]))
if aj==0{goto I
}
g=aj
J:al=ai
K:bY= *_i32(a,uint32(g)+64)
z=base.I32_rem_s(bY+1,int32(16))
*_i32(a,uint32(g)+64)=z
bZ= *_i32(a,uint32(g)+68)
if bZ==z{goto L
}
M: *_i32(a,uint32(g+z<<2))=al
am=Fn17917(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if am!=0{al=am
goto K
}
goto b
N:aR=Fn11622(m,t,L)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR== -1{goto H
}
N=t+8
goto r
p:t= *_i32(a,uint32(B))
aP= *_i32(a,uint32(t)+24)
if aP!=0{goto N
}
i=t+8
goto q
s:u=Fn17197(m,24127388)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if u==0{goto d
}
aV= *_i32(a,uint32(b)+44)
aW=Fn19141(m,u,aV)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto d
}
aY=Fn17205(m,u,115,0,b+104)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY<=0{goto d
}
O= *_i32(a,uint32(b)+104)
a0= *_i32(a,uint32(O)+4)
j= *_i32(a,uint32(O))
k=Fn11462(m,(j+28)&-8)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
P=k+20
if j!=0{goto O
}
P:a2=0
*_u8(a,uint32(j+P))=uint8(a2)
*_i32(a,uint32(b)+96)=262
*_i32(a,uint32(b)+88)=k
a3= *_i32(a,uint32(b)+124)
Fn11557(m,a3,8471053,4,b+88)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
k:bb=Fn17198(m,u)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto t
d:Q=Fn17917(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if Q==0{goto k
}
R= *(*int32)(unsafe.Add(a,_consts[0]))
if R==0{goto Q
}
d=R
R:T=Q
S:a7= *_i32(a,uint32(d)+64)
v=base.I32_rem_s(a7+1,int32(16))
*_i32(a,uint32(d)+64)=v
a8= *_i32(a,uint32(d)+68)
if a8==v{goto T
}
U: *_i32(a,uint32(d+v<<2))=T
U=Fn17917(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if U!=0{T=U
goto S
}
goto k
O:base.MemoryCopy(m,P,a0,j)
goto P
Q:S=Fn11492(m,1,72)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=S
d=S
goto R
T:a9=base.I32_rem_s(base.I32_extend8_s(v+1),int32(16))
*_i32(a,uint32(d)+68)=a9
goto U
u:w=Fn17197(m,24127388)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if w==0{goto b
}
bf= *_i32(a,uint32(b)+48)
C=0
bg=Fn19138(m,w,bf,C,C,C)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{goto l
}
bi=Fn17205(m,w,115,0,b+104)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi<=0{goto l
}
V= *_i32(a,uint32(b)+104)
bk= *_i32(a,uint32(V)+4)
l= *_i32(a,uint32(V))
n=Fn11462(m,(l+28)&-8)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(n)+16)=l
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
W=n+20
if l!=0{goto V
}
W:bm=0
*_u8(a,uint32(l+W))=uint8(bm)
*_i32(a,uint32(b)+80)=262
*_i32(a,uint32(b)+72)=n
bn= *_i32(a,uint32(b)+124)
Fn11557(m,bn,8412489,4,b+72)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
m:bv=Fn17198(m,w)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto v
l:X=Fn17917(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if X==0{goto m
}
Y= *(*int32)(unsafe.Add(a,_consts[0]))
if Y==0{goto X
}
e=Y
Y:aa=X
Z:br= *_i32(a,uint32(e)+64)
x=base.I32_rem_s(br+1,int32(16))
*_i32(a,uint32(e)+64)=x
bs= *_i32(a,uint32(e)+68)
if bs==x{goto aa
}
ab: *_i32(a,uint32(e+x<<2))=aa
ab=Fn17917(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if ab!=0{aa=ab
goto Z
}
goto m
V:base.MemoryCopy(m,W,bk,l)
goto W
X:Z=Fn11492(m,1,72)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=Z
e=Z
goto Y
aa:bt=base.I32_rem_s(base.I32_extend8_s(x+1),int32(16))
*_i32(a,uint32(e)+68)=bt
goto ab
w:y= -1
goto x
z:base.MemoryCopy(m,ag,bI,q)
goto A
I:ak=Fn11492(m,1,72)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=ak
g=ak
goto J
L:b0=base.I32_rem_s(base.I32_extend8_s(z+1),int32(16))
*_i32(a,uint32(g)+68)=b0
goto M
B:Fn20024(m,an)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto j
goto j
}
func Fn1879(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aX,b,e,aY,aZ,Y,a0,a1,a2,f,c,Z,a3,r,aa,a4 int32
var ab,a5,ac,ad,ae,a6,a7,a8,af,ag,s,a9,ah,y,ba,ai int32
var bb,bc,i,bd,aj,be,ak,al,am,an,bf,bg,bh,bi,bj,t int32
var bk,z,bl,A,ao,ap,bm,bn,B,C,D,E,u,bo,bp,d int32
var bq,br,bs,bt,bu,aq,bv,ar,F,as,j,at,v,bw,bx,by int32
var bz,G,H,I,bA,k,bB,bC,bD,J,au,bE,K,av,bF,g int32
var aw,bG,bH,bI,bJ,bK,ax,ay,bL,L,az,bM,bN,w,aA,bO int32
var aB,aC,N,O,bP,aD,aE,l,bQ,P,Q,aF,bR,R,aG,bS int32
var h,aH,bT,bU,bV,bW,bX,aI,aJ,bY,S,aK,bZ,b0,x,aL int32
var b1,aM,aN,T,U,b2,aO,aP,aQ,b3,b4,b5,V,b6,b7,b8 int32
var aR,aS,b9,ca,cb,cc,cd,aT,aU,n,o,ce,aV,cf,W,p int32
var q,aW,cg,ch,ci,cj,X,ck int32
var cl,cm,cn int64
var co float64
_,_=b6,ch
aX=m.G0
b=aX-128
m.G0=b
*_i32(a,uint32(b)+124)=0
e= *_i32(a,uint32(l0)+16)
aY=int32(*_u8(a,uint32(e-24)))
*_u8(a,uint32(b)+115)=uint8(aY)
aZ= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+32))=b+115
if l3&1!=0{goto r
}
Y=27972584
s:a0= *_i32(a,uint32(Y))
*_i32(a,uint32(b)+28)=a0
*_i32(a,uint32(b)+24)=b+124
*_i32(a,uint32(b)+20)=b+120
*_i32(a,uint32(b)+16)=b+116
a1=Fn11538(m,aZ,9140541,b+16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1== -1{goto b
}
f=e-16
c= *_i32(a,uint32(f))
if c==0{goto t
}
r= *_i32(a,uint32(c))
if r==0{goto u
}
ac= *_i32(a,uint32(b)+124)
if ac!=0{goto v
}
w:if r==0{goto j
}
ag= *_i32(a,uint32(r)+12)
if ag==0{goto j
}
s=ag
x:a9= *_i32(a,uint32(s)+4)
if a9==1{goto y
}
ah= *_i32(a,uint32(s)+24)
if ah!=0{s=ah
goto x
}
j:y=0
z:if y!=0{i=y
goto k
}
ba= *_i32(a,uint32(c)+4)
ai=0
*_i32(a,uint32(c)+4)=ai
bb= *_i32(a,uint32(c)+60)
bc= *_i32(a,uint32(c)+56)
B=bb
C=ba
D=bc
E=ai
l:u=e-28
bo= *_i32(a,uint32(u))
*_i32(a,uint32(u))=bo+1
bp= *_i32(a,uint32(b)+116)
d=Fn16251(m,bp,c)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(c)+60)=B
*_i32(a,uint32(c)+56)=D
*_i32(a,uint32(c)+4)=C
br= *_i32(a,uint32(u))
*_i32(a,uint32(u))=br-1
if E==0{goto m
}
bs=int32(*_u8(a,uint32(b)+115))
if bs&1==0{goto m
}
Fn1585(m,b+96)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
m:if d==0{goto A
}
ar= *_i32(a,uint32(d))
if l2!=0{goto B
}
if ar==1{goto n
}
p=23707240
q=0
c:if l3&1!=0{goto C
}
aW=27973096
D:cg= *_i32(a,uint32(aW))
ch=Fn11547(m,l1,cg)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(l1))
X= *_i32(a,uint32(cj-16))
*_u8(a,uint32(X)+58)=uint8(q)
*_i32(a,uint32(X)+16)=p
*_i32(a,uint32(X)+52)=10399752
d:Fn16142(m,d)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
b:m.G0=b+128
return
r:Y=27972648
goto s
a:return
t:Z=0
Fn13876(m,Z,8450314,Z)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
u:if l3&1!=0{goto E
}
ab=0
Fn10898(m,ab,2,8657741,ab)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
E:aa=0
Fn13876(m,aa,8657741,aa)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
k:bd= *_i32(a,uint32(i)+32)
if bd!=r{goto F
}
ak= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=i
al= *_i32(a,uint32(c)+60)
am= *_i32(a,uint32(c)+56)
an=1
bf=int32(*_u8(a,uint32(b)+115))
if bf!=an{B=al
C=ak
D=am
E=an
goto l
}
if l3&1!=0{goto G
}
t=b+80
bk=0
*_u8(a,uint32(t)+8)=uint8(bk)
z=Fn15432(m,i)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(t)+4)=0
*_i32(a,uint32(t))=z
if z!=0{goto H
}
I:bn= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+104)=bn
cm= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+96)=cm
J:cn= *_i64(a,uint32(b)+96)
*_i64(a,uint32(c)+56)=cn
B=al
C=ak
D=am
E=1
goto l
v:ad= *_i32(a,uint32(ac))
ae= *_i32(a,uint32(ad-16))
if ae==0{goto K
}
af= *_i32(a,uint32(ae))
if af!=0{i=af
goto k
}
goto w
K:a6= *_i32(a,uint32(ad)+16)
a7= *_i32(a,uint32(a6)+4)
*_i32(a,uint32(b))=a7
Fn13876(m,0,9202913,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
y:y=s
goto z
F:aj=0
Fn13876(m,aj,8487921,aj)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
G:bg= *_i32(a,uint32(f)+4)
bh= *_i32(a,uint32(bg)+12)
Fn1584(m,b+80,bh+8,i,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+104)=bj
cl= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+96)=cl
goto J
H:A=z
ao= -1
L:ap=ao+1
bm= *_i32(a,uint32(A))
if bm!=0{A=A+4
ao=ap
goto L
}
*_i32(a,uint32(t)+4)=ap
goto I
A:if l3&1==0{*_i32(a,uint32(l1)+8)=2
goto b
}
bu= *(*int32)(unsafe.Add(a,_consts[1]))
if bu!=0{goto b
}
aq=0
Fn13876(m,aq,8738331,aq)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto b
h:p=W
q=1
goto c
M: *_i32(a,uint32(l1)+8)=1
goto d
N:aU= *_i32(a,uint32(d)+24)
n=Fn37997(m,aU)
a=m.M
o=Fn11462(m,(n+28)&-8)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
aV=o+20
if n!=0{goto O
}
P: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=o
cf=0
*_u8(a,uint32(n+aV))=uint8(cf)
goto d
Q:co= *_f64(a,uint32(d)+16)
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=co
goto d
R:cd= *_i32(a,uint32(d)+8)
if cd!=0{goto S
}
aT=2
T: *_i32(a,uint32(l1)+8)=aT
goto d
n:F=0
as=23707240
j= *_i32(a,uint32(d)+4)
if j==F{p=as
q=F
goto c
}
at= *_i32(a,uint32(j))
if at==0{p=as
q=F
goto c
}
v=Fn13257(m,at)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(b)+88)=775
*_i32(a,uint32(b)+80)=v
bx=Fn13264(m,v)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx!=0{goto o
}
bz= *_i32(a,uint32(j))
if bz<=0{W=v
goto h
}
G=e-40
H=v
I=0
U:bA= *_i32(a,uint32(j)+8)
k= *_i32(a,uint32(bA+I<<2))
bB= *_i32(a,uint32(k)+4)
if bB==18{goto V
}
J= *_i32(a,uint32(k)+32)
au= *_i32(a,uint32(e-12))
if au!=0{goto W
}
X:K= *_i32(a,uint32(e-32))
if K==0{l=f
goto e
}
av= *_i32(a,uint32(K)+20)
if av==0{l=f
goto e
}
bF= *_i32(a,uint32(K)+16)
g=bF
aw=av<<4
Y:bG=int32(*_u8(a,uint32(g+8)))
if bG!=0{goto Z
}
aa:aD=16
aE=aw-aD
if aE!=0{g=g+aD
aw=aE
goto Y
}
l=f
e:Fn1735(m,k,b- -64,l)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
ab:V= *_i32(a,uint32(b)+80)
b6=Fn13301(m,V,b- -64)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[2]))
if b8!=0{goto o
}
aR=1
aS=I+aR
b9= *_i32(a,uint32(j))
if aS<b9{H=V
I=aS
goto U
}
p=V
q=aR
goto c
B:switch ar-1{case 0:goto n
case 1:goto R
case 2:goto Q
case 3:goto N
default:goto M
}
o:Fn13803(m,b+80)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
Fn16142(m,d)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Fn13803(m,l1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
ac:P= *_i32(a,uint32(k))
Q= *_i32(a,uint32(P)+32)
aF= *_i32(a,uint32(G)+28)
if aF!=0{goto ad
}
ae:R= *_i32(a,uint32(G)+8)
if R==0{goto i
}
aG= *_i32(a,uint32(R)+20)
if aG==0{goto i
}
bS= *_i32(a,uint32(R)+16)
h=bS
aH=aG<<4
af:bT=int32(*_u8(a,uint32(h+8)))
if bT!=0{goto ag
}
ah:aO=16
aP=aH-aO
if aP!=0{h=h+aO
aH=aP
goto af
}
i:aQ=G+24
ai:Fn1735(m,P,b+48,aQ)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(b)+48)
Fn1783(m,P,k,b- -64,b4-16)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto ab
V:if l3&1==0{goto ac
}
bC= *(*int32)(unsafe.Add(a,_consts[1]))
if bC!=0{W=H
goto h
}
Fn1427(m,9,9479169,1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
W=H
goto h
W:bE= *_i32(a,uint32(au))
if bE==J{l=f
goto e
}
goto X
Z:bH=m.G0
bI=m.G4
if bH-bI<65536{goto aj
}
bJ=m.G0
m.G0=bJ-32
bK=int32(*_u8(a,uint32(g)+8))
switch bK-7{case 0:goto ak
case 1:goto al
default:N=0
}
p:O=N
am:bP=m.G0
m.G0=bP+32
if O!=0{l=O
goto e
}
goto aa
aj:base.Wasm_trap_unreachable()
for{}
f:N=0
goto p
ak:L= *_i32(a,uint32(g))
az= *_i32(a,uint32(L)+20)
if az==0{goto f
}
bM= *_i32(a,uint32(L)+8)
bN= *_i32(a,uint32(L)+16)
w=bN
aA=az
an:bO=int32(*_u8(a,uint32(w+8)))
if bO!=0{goto ao
}
ap:aC=aA-1
if aC!=0{w=w+(32-bM<<2&16)
aA=aC
goto an
}
goto f
al:ax= *_i32(a,uint32(g))
ay= *_i32(a,uint32(ax-12))
if ay==0{goto f
}
bL= *_i32(a,uint32(ay))
if bL!=J{goto f
}
O=ax-16
goto am
ao:aB=Fn1880(m,w,J)
a=m.M
if aB!=0{N=aB
goto p
}
goto ap
ad:bR= *_i32(a,uint32(aF))
if bR==Q{goto i
}
goto ae
ag:bU=m.G0
bV=m.G4
if bU-bV<65536{goto aq
}
bW=m.G0
m.G0=bW-32
bX=int32(*_u8(a,uint32(h)+8))
switch bX-7{case 0:goto ar
case 1:goto as
default:T=0
}
q:U=T
at:b2=m.G0
m.G0=b2+32
if U!=0{aQ=U
goto ai
}
goto ah
aq:base.Wasm_trap_unreachable()
for{}
g:T=0
goto q
ar:S= *_i32(a,uint32(h))
aK= *_i32(a,uint32(S)+20)
if aK==0{goto g
}
bZ= *_i32(a,uint32(S)+8)
b0= *_i32(a,uint32(S)+16)
x=b0
aL=aK
au:b1=int32(*_u8(a,uint32(x+8)))
if b1!=0{goto av
}
aw:aN=aL-1
if aN!=0{x=x+(32-bZ<<2&16)
aL=aN
goto au
}
goto g
as:aI= *_i32(a,uint32(h))
aJ= *_i32(a,uint32(aI-12))
if aJ==0{goto g
}
bY= *_i32(a,uint32(aJ))
if bY!=Q{goto g
}
U=aI-16
goto at
av:aM=Fn1880(m,x,Q)
a=m.M
if aM!=0{T=aM
goto q
}
goto aw
S:aT=3
goto T
O:base.MemoryCopy(m,aV,aU,n)
goto P
C:aW=27973160
goto D
}
func Fn2492(m*base.Module,l0 int32,l1 int32){a:=m.M
var ah,bg,bh,bi,l,P,bj,v,bk,w,h,bl,bm,x,bn,ai int32
var bo,Q,R,aj,ak,al,y,am,z,an,bp,S,bq,T,br,A int32
var U,ao,ap,bs,bt,bu,bv,bw,B,C,bx,b,c,by,V,bz int32
var q,r,bA,bB,bC,aq,W,D,E,n,bD,bE,bF,ar,bG,bH int32
var F,bI,G,as,at,e,au,i,av,X,aw,Y,ax,ay,az,aA int32
var bJ,d,aB,bK,aC,Z,H,o,aa,p,I,bL,bM,bN,bO,bP int32
var bQ,aD,bR,bS,bT,bU,bV,s,aE,bW,ab,aF,bX,ac,aG,aH int32
var aI,J,bY,bZ,t,aJ,aK,aL,aM,K,aN,L,aO,b0,aP,b1 int32
var u,aQ,aR,aS,aT,N,aU,O,aV,b2,aW,b3,b4,aX,ad,aY int32
var g,f,ae,b5,j,b6,af,b7,aZ,a0,b8,a1,a2,a3,b9,a4 int32
var a5,ca,a6,a7,cb,a8,a9,cc,ba,bb,cd,ce,bc,k,cf,bd int32
var cg,ch,ci,cj,ck int32
var cl,be,cm,ag,bf int64
ah=0
bg=m.G0
bh=m.G4
if bg-bh<65536{goto o
}
bi=m.G0
l=bi-16
m.G0=l
P= *_i32(a,uint32(l0)+28)
if uint32(P-4)<=4294967292{goto p
}
w=l0+48
h= *(*int32)(unsafe.Add(a,_consts[3]))
bl=int32(*_u8(a,uint32(l0)+56))
if bl==8{goto q
}
S=h
r:if S!=0{goto s
}
Fn11503(m,9,1,0,18,w)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
c:m.G0=l+16
return
o:base.Wasm_trap_unreachable()
for{}
p:Fn11502(m,1,3)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
v=0
Fn11503(m,1,v,v,v,v)
a=m.M
bk=m.ExcPending
if bk==0{goto c
}
a:return
d:bx= *_i32(a,uint32(w))
b= *_i32(a,uint32(bx-8))
c=Fn2485(m,C)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if c==0{goto t
}
if B==0{goto u
}
V= *_i32(a,uint32(b)+12)
if V<=0{goto v
}
bz= *_i32(a,uint32(b)+uint32(_consts[4]))
q=0
r=b+2064
w:if bz!=0{goto x
}
bA= *_i32(a,uint32(r-2048))
if bA!=0{goto f
}
bB= *_i32(a,uint32(r-1024))
if bB!=0{goto f
}
bC= *_i32(a,uint32(r))
if bC==0{W=q
goto j
}
f:aq=q+1
if V!=aq{q=aq
r=r+4
goto w
}
W=V
j:ag=base.I64_extend_i32_u(W)
y: *_i64(a,uint32(l)+8)=ag
bf=ag
z:D= *_i32(a,uint32(b)+4)
E= *_i32(a,uint32(b)+8)
n=Fn11474(m,16)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if n!=0{goto A
}
aA=0
B:d=aA
C:if d!=0{goto D
}
Fn2708(m,9774848,0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
E:cj= *_i32(a,uint32(c)+24)
m.T0[cj].(func(*base.Module,int32))(m,c)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto c
s:bv= *_i32(a,uint32(S)+4)
Fn11503(m,3,1,bv+20,0,w)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto c
g:T=1
if P==T{goto F
}
br=int32(*_u8(a,uint32(l0)+72))
if br!=1{goto G
}
A=0
H:if P!=3{B=T
C=A
goto d
}
U=l0+80
ao=int32(*_u8(a,uint32(l0)+88))
if ao!=4{goto I
}
cl= *_i64(a,uint32(U))
be=cl
ap=0
J: *_i64(a,uint32(l)+8)=be
B=ap
C=A
goto d
q:if h==0{goto g
}
bm= *_i32(a,uint32(w))
x= *_i32(a,uint32(bm)+16)
if x==h{goto g
}
bn=int32(*_u8(a,uint32(h)+16))
if bn&1!=0{goto K
}
al=x
L:y= *_i32(a,uint32(al)+8)
am=base.B2i32(y==h)
if y==h{z=am
goto h
}
if y!=0{al=y
goto L
}
z=am
h:an=z
M:if an!=0{goto g
}
bp= *(*int32)(unsafe.Add(a,_consts[3]))
S=bp
goto r
K:ai= *_i32(a,uint32(x)+312)
if ai==0{goto N
}
bo= *_i32(a,uint32(x)+328)
Q=bo
R=ai-1
O:aj= *_i32(a,uint32(Q))
ak=base.B2i32(aj==h)
if aj==h{z=ak
goto h
}
if R!=0{Q=Q+4
R=R-1
goto O
}
z=ak
goto h
N:an=0
goto M
F:B=T
C=0
goto d
G:A=l0- -64
goto H
P:bs=Fn11526(m,U,l+8,3)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{B=0
C=A
goto d
}
Fn11503(m,9,3,0,1,U)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto c
I:if ao!=1{goto P
}
be=0
ap=1
goto J
t: *_i32(a,uint32(l1)+8)=2
goto c
u:cm= *_i64(a,uint32(l)+8)
bf=cm
goto z
v:ag=0
goto y
x:if q&16777215!=0{goto f
}
W=q
goto j
i:Fn11415(m,n)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
d=0
goto C
A:bE=Fn2686(m,4,D)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE!=0{goto i
}
ar=D<<2
bG=Fn2686(m,ar,E)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto i
}
F=Fn11474(m,E*ar)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(n)+12)=F
if F==0{goto i
}
*_i32(a,uint32(n)+8)=E
*_i32(a,uint32(n)+4)=D
G=D*E
if G<=0{goto k
}
as=G&7
at=0
if 8<=uint32(G){goto Q
}
aw=at
R:Y=F+aw<<2
ax=as
S:ay=1
*_i32(a,uint32(Y))=ay
az=ax-ay
if az!=0{Y=Y+4
ax=az
goto S
}
k:aA=n
goto B
Q:e=F
au=at
T:i=1
*_i32(a,uint32(e))=i
*_i32(a,uint32(e+28))=i
*_i32(a,uint32(e+24))=i
*_i32(a,uint32(e+20))=i
*_i32(a,uint32(e+16))=i
*_i32(a,uint32(e+12))=i
av=8
*_i32(a,uint32(e+av))=i
*_i32(a,uint32(e+4))=i
X=au+av
if G&2147483640!=X{e=e+32
au=X
goto T
}
if as==0{goto k
}
aw=X
goto R
D:aB= *_i32(a,uint32(b)+8)
if 0<aB{goto U
}
V:J=0
Fn2699(m,J,c)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn2699(m,0,c)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
t= *_i32(a,uint32(d)+4)
if t==0{goto l
}
aJ= -7
aK=1
aL=J
W:aM=aK+1
K=aJ+7
aN=int32(127)<<(uint(K)%32)&t+aL
if aN!=t{aJ=K
aK=aM
aL=aN
goto W
}
if K==0{goto l
}
L=K
aO=aM
X:Fn2699(m,int32(127)<<(uint(L)%32)&t>>(uint(L)%32)|128,c)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
aP=aO-1
if 2<uint32(aP){L=L-7
aO=aP
goto X
}
l:Fn2699(m,t&127,c)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
u= *_i32(a,uint32(d)+8)
if u==0{goto m
}
aQ= -7
aR=1
aS=0
Y:aT=aR+1
N=aQ+7
aU=int32(127)<<(uint(N)%32)&u+aS
if aU!=u{aQ=N
aR=aT
aS=aU
goto Y
}
if N==0{goto m
}
O=N
aV=aT
Z:Fn2699(m,int32(127)<<(uint(O)%32)&u>>(uint(O)%32)|128,c)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aW=aV-1
if 2<uint32(aW){O=O-7
aV=aW
goto Z
}
m:Fn2699(m,u&127,c)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(d)+8)
if 0<b4{goto aa
}
ab:Fn2759(m,d)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto E
U:bK= *_i32(a,uint32(b)+4)
aC=aB
Z=bK
H=ah
o=ah
ac:if 0<Z{goto ad
}
ac=aC
aG=Z
aH=H
ae:aI=o+1
if aI<ac{aC=ac
Z=aG
H=aH
o=aI
goto ac
}
goto V
ad:aa=H<<2
p=0
af:I=0
bL= *_i32(a,uint32(b)+uint32(_consts[5]))
if o<bL{s=I
goto e
}
bM= *_i32(a,uint32(b)+uint32(_consts[6]))
if bM<o{s=I
goto e
}
bN= *_i32(a,uint32(b)+uint32(_consts[7]))
if p<bN{s=I
goto e
}
bO= *_i32(a,uint32(b)+uint32(_consts[8]))
if bO<p{s=I
goto e
}
bP= *_i32(a,uint32(b)+uint32(_consts[4]))
if bP!=0{goto ag
}
bT= *_i32(a,uint32(b))
bU= *_i32(a,uint32(bT+o<<2))
bV=int32(*_u8(a,uint32(bU+p)))
s=bV
e:aE=s
ah:if aE==base.I32_wrap_i64(bf){goto ai
}
aj:ab=p+1
aF= *_i32(a,uint32(b)+4)
if ab<aF{aa=aa+4
p=ab
goto af
}
bX= *_i32(a,uint32(b)+8)
ac=bX
aG=aF
aH=ab+H
goto ae
ag:bQ= *_i32(a,uint32(b)+uint32(_consts[9]))
aD=2
bR= *_i32(a,uint32(bQ+o<<(uint(aD)%32)))
bS= *_i32(a,uint32(bR+p<<(uint(aD)%32)))
aE=bS
goto ah
ai:bW= *_i32(a,uint32(d)+12)
*_i32(a,uint32(bW+aa))=0
goto aj
aa:aX=J
ad=J
ak:aY= *_i32(a,uint32(d)+4)
if aY<=0{goto n
}
g=aY
f=7
ae=28
al:b5= *_i32(a,uint32(d)+12)
j=b5+g*ad+ae
b6= *_i32(a,uint32(j-28))
if b6==1{goto am
}
af=0
an:if g<=f-6{k=af
goto b
}
b7= *_i32(a,uint32(j-24))
if b7==1{goto ao
}
aZ=0
ap:a0=aZ|af
if g<=f-5{k=a0
goto b
}
b8= *_i32(a,uint32(j-20))
if b8==1{goto aq
}
a1=0
ar:a2=a1|a0
if g<=f-4{k=a2
goto b
}
a3=16
b9= *_i32(a,uint32(j-a3))
if b9==1{goto as
}
a4=0
at:a5=a4|a2
if g<=f-3{k=a5
goto b
}
ca= *_i32(a,uint32(j-12))
if ca==1{goto au
}
a6=0
av:a7=a6|a5
if g<=f-2{k=a7
goto b
}
cb= *_i32(a,uint32(j-8))
if cb==1{goto aw
}
a8=0
ax:a9=a8|a7
if g<=f-1{k=a9
goto b
}
cc= *_i32(a,uint32(j-4))
if cc==1{goto ay
}
ba=0
az:bb=ba|a9
if g<=f{k=bb
goto b
}
cd= *_i32(a,uint32(j))
Fn2699(m,bb|base.B2i32(cd==1),c)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
bc= *_i32(a,uint32(d)+4)
if f+1<bc{g=bc
f=f+8
ae=ae+32
goto al
}
n:bd=aX+1
cg= *_i32(a,uint32(d)+8)
if bd<cg{aX=bd
ad=ad+4
goto ak
}
goto ab
aA:Fn2699(m,k,c)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto n
b:goto aA
am:af=128
goto an
ao:aZ=64
goto ap
aq:a1=32
goto ar
as:a4=a3
goto at
au:a6=8
goto av
aw:a8=4
goto ax
ay:ba=2
goto az
}
func Fn3528(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,aZ,d,a0,T,a1,z,a2,U,V,a3,W,a4,A,X,a5 int32
var J,K,B,a6,Y,Z,a7,aa,a8,C,ab,a9,ac,L,ad,ae int32
var af,ag,ah,ba,D,ai,bb,bc,l,E,bd,be,bf,bg,bh,bi int32
var bj,bk,bl,bm,bn,bo,bp,bq,aj,b,br,bs,bt,c,bu,bv int32
var bw,bx,ak,by,bz,al,bA,e,bB,am,F,an,ao,ap,n,aq int32
var ar,bC,bD,bE,as,bF,at,au,bG,f,bH,av,G,aw,ax,o int32
var ay,az,bI,bJ,bK,aA,bL,bM,bN,aB,bO,bP,aC,bQ,N,bR int32
var bS,aD,bT,O,bU,bV,aE,bW,bX,bY,aF,bZ,P,b0,b1,aG int32
var b2,aH,j,b3,aI,H,aJ,aK,aL,p,aM,aN,b4,aO,Q,k int32
var b5,aP,I,aQ,aR,q,aS,aT,b6,b7,aU,R,S,g,h,i int32
var r,s,aV,aW,b8,t,b9,aX,aY,u,v,w,x,ca int32
_,_=bf,bl
y=0
aZ=m.G0
d=aZ-32
m.G0=d
Fn3096(m,y)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(d)+28)=0
T= *_i32(a,uint32(l0)+28)
if T&-2!=2{goto u
}
z=l0+48
a2=int32(*_u8(a,uint32(l0)+56))
if a2!=6{goto v
}
W= *_i32(a,uint32(z))
if W!=0{A=W
goto i
}
a4= *_i32(a,16)
J=0
K=a4
w:B=l0- -64
a6=int32(*_u8(a,uint32(l0)+72))
if a6!=6{goto x
}
aa= *_i32(a,uint32(B))
if aa!=0{C=aa
goto j
}
a8= *_i32(a,16)
ac=0
L=a8
y:if T==2{D=0
goto f
}
ad=int32(*_u8(a,uint32(l0)+88))
if ad==3{D=1
goto f
}
ae=2
if ad!=ae{goto z
}
D=0
f:if L!=0{goto A
}
ai=Fn3107(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=Fn37997(m,ai)
a=m.M
l=ai
E=bc
B:bd=int32(*_u8(a,uint32(l)))
if bd!=42{goto k
}
be=int32(*_u8(a,uint32(l)+1))
if be!=0{goto k
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=d+32
return
a:return
d:Fn11503(m,x,u,0,w,v)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto c
u:Fn11502(m,2,3)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
u=y
v=y
w=y
x=1
goto d
l:u=aX
v=aY
w=16
x=9
goto d
i:X= *_i32(a,uint32(A)+16)
a5=Fn37997(m,A+20)
a=m.M
if X==a5{J=A
K=X
goto w
}
u=1
v=z
w=16
x=9
goto d
v:U=1
V=Fn11520(m,z,U)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if V!=0{A=V
goto i
}
aX=U
aY=z
goto l
j:ab= *_i32(a,uint32(C)+16)
a9=Fn37997(m,C+20)
a=m.M
if ab==a9{ac=C
L=ab
goto y
}
u=2
v=B
w=16
x=9
goto d
x:Y=2
Z=Fn11520(m,B,Y)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if Z==0{aX=Y
aY=B
goto l
}
C=Z
goto j
C:D=base.B2i32(ah!=0)
goto f
z:af=3
ag=l0+80
ah=Fn11523(m,ag,af)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if ah!=2{goto C
}
u=af
v=ag
w=ae
x=9
goto d
A:l=ac+20
E=L
goto B
k:if 157<=uint32(E){goto D
}
if 157<=uint32(K){goto E
}
aj=J+20
if D!=0{goto F
}
aH=1
j=Fn11470(m,aH,K+aH)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aI=int32(*_u8(a,uint32(aj)))
if aI!=0{goto G
}
*_i32(a,uint32(l1)+8)=2
t=j
g:if t==0{goto c
}
Fn11415(m,t)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto c
D: *_i32(a,uint32(d))=156
bf=Fn13850(m,d+24,0,8553833,d)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(d)+24)
Fn3101(m,1,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(d)+24)
Fn11415(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
E: *_i32(a,uint32(d)+16)=156
bl=Fn13850(m,d+24,0,8553833,d+16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(d)+24)
Fn3101(m,1,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(d)+24)
Fn11415(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
m:Fn11415(m,aV)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
t=aW
goto g
e: *_i32(a,uint32(l1)+8)=2
if r==0{t=s
goto g
}
aV=r
aW=s
goto m
b: *_i32(a,uint32(l1)+8)=g
aV=h
aW=i
goto m
F:b=Fn3508(m,l,8872902,d+28,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(d)+28)
if bs<=0{goto H
}
c=Fn3508(m,aj,8872902,d+28,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(d)+28)
if bv<=0{goto I
}
al=1
bA= *_i32(a,uint32(c)+16)
e=Fn11470(m,al,bA+al)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
am=int32(*_u8(a,uint32(c)+20))
if am!=0{goto J
}
bD=int32(*_u8(a,uint32(c)+4))
if bD&64!=0{goto n
}
bE= *_i32(a,uint32(c))
as=bE-1
*_i32(a,uint32(c))=as
if as!=0{goto n
}
Fn11415(m,c)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
n: *_i32(a,uint32(l1)+8)=2
t=e
goto g
H:Fn3101(m,0,8960191)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
I:bw=int32(*_u8(a,uint32(b)+4))
if bw&64!=0{goto o
}
bx= *_i32(a,uint32(b))
ak=bx-1
*_i32(a,uint32(b))=ak
if ak!=0{goto o
}
Fn11415(m,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
o:Fn3101(m,0,8861889)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
K:at=0
*_u8(a,uint32(ap))=uint8(at)
au=1
bG= *_i32(a,uint32(b)+16)
f=Fn11470(m,au,bG+au)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
av=int32(*_u8(a,uint32(b)+20))
if av!=0{goto L
}
bJ=int32(*_u8(a,uint32(c)+4))
if bJ&64!=0{goto p
}
bK= *_i32(a,uint32(c))
aA=bK-1
*_i32(a,uint32(c))=aA
if aA!=0{goto p
}
Fn11415(m,c)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
p:bM=int32(*_u8(a,uint32(b)+4))
if bM&64!=0{r=f
s=e
goto e
}
bN= *_i32(a,uint32(b))
aB=bN-1
*_i32(a,uint32(b))=aB
if aB!=0{r=f
s=e
goto e
}
Fn11415(m,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
r=f
s=e
goto e
J:F=0
an=am
M:ao=95
ap=F+e
n=an&255
if n!=45{goto N
}
ar=ao
O: *_u8(a,uint32(ap))=uint8(ar)
bC=int32(*_u8(a,uint32(F+c+21)))
F=F+1
an=bC
goto M
N:if n==0{goto K
}
if uint32(n-65)<26{goto P
}
aq=n
Q:ar=aq
goto O
P:aq=n|32
goto Q
R:bP=0
*_u8(a,uint32(ax))=uint8(bP)
aC=Fn38006(m,e,f)
a=m.M
if aC!=e{goto h
}
bQ= *_i32(a,uint32(b)+16)
N=int32(*_u8(a,uint32(aC+bQ)))
switch N-45{case 0,19:goto q
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto h
default:}
if N==95{goto q
}
if N!=0{goto h
}
q:bR=int32(*_u8(a,uint32(c)+4))
if bR&64!=0{goto r
}
bS= *_i32(a,uint32(c))
aD=bS-1
*_i32(a,uint32(c))=aD
if aD!=0{goto r
}
Fn11415(m,c)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
r:O=3
bU=int32(*_u8(a,uint32(b)+4))
if bU&64!=0{g=O
h=f
i=e
goto b
}
bV= *_i32(a,uint32(b))
aE=bV-1
*_i32(a,uint32(b))=aE
if aE!=0{g=O
h=f
i=e
goto b
}
Fn11415(m,b)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
g=O
h=f
i=e
goto b
L:G=at
aw=av
S:ax=G+f
o=aw&255
if o!=45{goto T
}
az=ao
U: *_u8(a,uint32(ax))=uint8(az)
bI=int32(*_u8(a,uint32(G+b+21)))
G=G+1
aw=bI
goto S
T:if o==0{goto R
}
if uint32(o-65)<26{goto V
}
ay=o
W:az=ay
goto U
V:ay=o|32
goto W
h:bX=int32(*_u8(a,uint32(c)+4))
if bX&64!=0{goto s
}
bY= *_i32(a,uint32(c))
aF=bY-1
*_i32(a,uint32(c))=aF
if aF!=0{goto s
}
Fn11415(m,c)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
s:P=2
b0=int32(*_u8(a,uint32(b)+4))
if b0&64!=0{g=P
h=f
i=e
goto b
}
b1= *_i32(a,uint32(b))
aG=b1-1
*_i32(a,uint32(b))=aG
if aG!=0{g=P
h=f
i=e
goto b
}
Fn11415(m,b)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
g=P
h=f
i=e
goto b
X:aO=0
*_u8(a,uint32(aL))=uint8(aO)
Q=1
*_i32(a,uint32(d)+28)=Q
k=Fn11470(m,Q,E+Q)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aP=int32(*_u8(a,uint32(l)))
if aP==0{r=k
s=j
goto e
}
I=aO
aQ=aP
Y:aR=I+k
q=aQ&255
if q!=45{goto Z
}
aT=aK
aa: *_u8(a,uint32(aR))=uint8(aT)
b6=int32(*_u8(a,uint32(I+(l+1))))
I=I+1
aQ=b6
goto Y
G:H=0
aJ=aI
ab:aK=95
aL=H+j
p=aJ&255
if p!=45{goto ac
}
aN=aK
ad: *_u8(a,uint32(aL))=uint8(aN)
b4=int32(*_u8(a,uint32(H+(J+21))))
H=H+1
aJ=b4
goto ab
ac:if p==0{goto X
}
if uint32(p-65)<26{goto ae
}
aM=p
af:aN=aM
goto ad
ae:aM=p|32
goto af
ag:b7=0
*_u8(a,uint32(aR))=uint8(b7)
aU=Fn38006(m,j,k)
a=m.M
if j==aU{goto ah
}
t:g=2
h=k
i=j
goto b
Z:if q==0{goto ag
}
if uint32(q-65)<26{goto ai
}
aS=q
aj:aT=aS
goto aa
ai:aS=q|32
goto aj
ah:R=3
S=int32(*_u8(a,uint32(aU+E)))
if S==0{g=R
h=k
i=j
goto b
}
if S==45{g=R
h=k
i=j
goto b
}
if S==95{g=R
h=k
i=j
goto b
}
goto t
goto t
}
func Fn4535(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,p,q,U,V,W,X,Y,Z,B,bt,bu,aa,ab,C,D int32
var E,ac,b,c,e,d,ad,bv,r,h,ae,bw,af,ag,ah,ai int32
var aj,ak,F,bx,by,al,am,s,an,bz,bA,G,ao,bB,H,t int32
var u,ap,aq,ar,as,at,au,I,bC,bD,av,aw,ax,bE,ay,az int32
var aA,aB,aC,aD,J,bF,bG,aE,aF,v,aG,bH,bI,K,aH,bJ int32
var aI,aJ,aK,aL,aM,aN,L,bK,bL,aO,aP,w,aQ,bM,bN,N int32
var aR,bO,bP,O,aS,aT,aU,aV,aW,aX,P,bQ,bR,aY,aZ,Q int32
var a0,a1,x,a2,a3,bS,bT,i,bU,R,a4,a5,a6,a7,a8,a9 int32
var S,bV,bW,ba,bb,y,bc,bX,bY,bd,z,be,bf,bZ,b0,bg int32
var bh,j,k,bi,l,n,b1,bj,bk,bl,bm,bn,bo,bp,T,b2 int32
var b3,bq,br,A,bs,b4,b5,f,g int32
o=l1<<1
p= *_i32(a,uint32(l2)+4)
q= *_i32(a,uint32(l2))
if uint32(p-q)<uint32(o){goto j
}
C=q
D=p
k:if l1!=0{goto l
}
l=C
n=D
m:if l3==0{f=l
g=n
goto a
}
b1= *_i32(a,uint32(l2)+8)
if b1==0{f=l
g=n
goto a
}
if uint32(n-l)<=2{goto n
}
A=l
bs=n
o:b4=66
*_u8(a,uint32(A)+2)=uint8(b4)
b5=10267
*_u16(a,uint32(A))=uint16(b5)
f=A+3
g=bs
a: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
return
j:U= *_i32(a,uint32(l2)+24)
V=1
W=p-U-20
X=int32(uint32(W)>>(uint(V)%32))
if uint32(o)<uint32(X){goto p
}
Y=o
q:Z=Y+W
B=Fn11479(m,U,V,Z,21)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
if B==0{f=q
g=p
goto a
}
bu= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=B
aa=20
ab=B+aa
C=ab+(q-bu)-aa
D=Z+ab
goto k
p:Y=X
goto q
b:return
l:E=l0
ac=l1
b=C
c=D
e=o+2
r:d= *_i32(a,uint32(E))
if uint32(d)<=1119{goto s
}
if d==8254{ae=126
goto t
}
if uint32(d+-8192)<=4351{r=d<<1+22589024
goto e
}
if uint32(d-19968)<=20991{r=d<<1+22574176
goto e
}
ad= *(*int32)(unsafe.Add(a,_consts[10]))
if uint32(d)<uint32(ad){goto f
}
bv= *(*int32)(unsafe.Add(a,_consts[11]))
if uint32(bv)<=uint32(d){goto f
}
r=(d-ad)<<1+22656096
e:h=int32(*_u16(a,uint32(r)))
if h!=0{goto u
}
f:if 65292<d{goto v
}
if d==0{goto w
}
if d!=165{goto x
}
ae=92
t:bw= *_i32(a,uint32(l2)+8)
if bw!=1{goto y
}
G=b
ao=c
z: *_u8(a,uint32(G))=uint8(ae)
j=G+1
k=ao
d:bi=ac-1
if bi!=0{E=E+4
ac=bi
b=j
c=k
e=e-2
goto r
}
l=j
n=k
goto m
g:j=bg+2
k=bh
goto d
c:bU= *_i32(a,uint32(l2)+8)
if bU!=3{goto A
}
z=b
be=c
B:bf=127
bZ=i&bf
*_u8(a,uint32(z)+1)=uint8(bZ)
b0=int32(uint32(i)>>8)&bf
*_u8(a,uint32(z))=uint8(b0)
bg=z
bh=be
goto g
C:i=8514
goto c
D:if uint32((h-161)&65535)<=62{goto E
}
if uint32(h)<=32895{i=h
goto c
}
bP= *_i32(a,uint32(l2)+8)
if bP!=4{goto F
}
x=b
a2=c
G:a3=127
bS=h&a3
*_u8(a,uint32(x)+1)=uint8(bS)
bT=int32(uint32(h)>>8)&a3
*_u8(a,uint32(x))=uint8(bT)
bg=x
bh=a2
goto g
h:bE= *_i32(a,uint32(l2)+8)
if bE!=0{goto H
}
K=b
aH=c
I: *_u8(a,uint32(K))=uint8(ax)
j=K+1
k=aH
goto d
u:if 127<uint32(h){goto D
}
ax=h
goto h
i: *_i32(a,uint32(l2)+4)=c
*_i32(a,uint32(l2))=b
Fn4757(m,d,3335,l2)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
H=e-4
t= *_i32(a,uint32(l2)+4)
u= *_i32(a,uint32(l2))
if uint32(H)<=uint32(t-u){j=u
k=t
goto d
}
ap= *_i32(a,uint32(l2)+24)
aq=1
ar=t-ap-20
as=int32(uint32(ar)>>(uint(aq)%32))
if uint32(H)<uint32(as){goto J
}
at=H
K:au=at+ar
I=Fn11479(m,ap,aq,au,21)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
if I==0{f=u
g=t
goto a
}
bD= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=I
av=20
aw=I+av
j=aw+(u-bD)-av
k=aw+au
goto d
x:if d==8741{goto C
}
goto i
v:switch d-65504{case 0:goto L
case 1:goto M
case 2:goto N
default:}
if d!=65293{goto O
}
i=8541
goto c
s:r=d<<1+22603168
goto e
w:ax=0
goto h
y:if uint32(c-b)<uint32(e){goto P
}
s=b
an=c
Q:bz=74
*_u8(a,uint32(s)+2)=uint8(bz)
bA=10267
*_u16(a,uint32(s))=uint16(bA)
*_i32(a,uint32(l2)+8)=1
G=s+3
ao=an
goto z
P:af= *_i32(a,uint32(l2)+24)
ag=1
ah=c-af-20
ai=int32(uint32(ah)>>(uint(ag)%32))
if uint32(e)<uint32(ai){goto R
}
aj=e
S:ak=aj+ah
F=Fn11479(m,af,ag,ak,21)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
if F==0{f=b
g=c
goto a
}
by= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=F
al=20
am=F+al
s=am+(b-by)-al
an=am+ak
goto Q
R:aj=ai
goto S
N:i=8780
goto c
M:i=8562
goto c
L:i=8561
goto c
O:if d!=65340{goto i
}
i=8512
goto c
J:at=as
goto K
H:if uint32(c-b)<uint32(e){goto T
}
v=b
aG=c
U:bH=66
*_u8(a,uint32(v)+2)=uint8(bH)
bI=10267
*_u16(a,uint32(v))=uint16(bI)
*_i32(a,uint32(l2)+8)=0
K=v+3
aH=aG
goto I
T:ay= *_i32(a,uint32(l2)+24)
az=1
aA=c-ay-20
aB=int32(uint32(aA)>>(uint(az)%32))
if uint32(e)<uint32(aB){goto V
}
aC=e
W:aD=aC+aA
J=Fn11479(m,ay,az,aD,21)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
if J==0{f=b
g=c
goto a
}
bG= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=J
aE=20
aF=J+aE
v=aF+(b-bG)-aE
aG=aF+aD
goto U
V:aC=aB
goto W
E:bJ= *_i32(a,uint32(l2)+8)
if bJ!=2{goto X
}
N=b
aR=c
Y:bO=h&127
*_u8(a,uint32(N))=uint8(bO)
j=N+1
k=aR
goto d
X:if uint32(c-b)<uint32(e){goto Z
}
w=b
aQ=c
aa:bM=73
*_u8(a,uint32(w)+2)=uint8(bM)
bN=10267
*_u16(a,uint32(w))=uint16(bN)
*_i32(a,uint32(l2)+8)=2
N=w+3
aR=aQ
goto Y
Z:aI= *_i32(a,uint32(l2)+24)
aJ=1
aK=c-aI-20
aL=int32(uint32(aK)>>(uint(aJ)%32))
if uint32(e)<uint32(aL){goto ab
}
aM=e
ac:aN=aM+aK
L=Fn11479(m,aI,aJ,aN,21)
a=m.M
bK=m.ExcPending
if bK!=0{goto b
}
if L==0{f=b
g=c
goto a
}
bL= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=L
aO=20
aP=L+aO
w=aP+(b-bL)-aO
aQ=aP+aN
goto aa
ab:aM=aL
goto ac
F:O=e+2
if uint32(c-b)<uint32(O){goto ad
}
Q=b
a0=c
ae: *_i32(a,uint32(Q))=1143481371
a1=4
*_i32(a,uint32(l2)+8)=a1
x=Q+a1
a2=a0
goto G
ad:aS= *_i32(a,uint32(l2)+24)
aT=1
aU=c-aS-20
aV=int32(uint32(aU)>>(uint(aT)%32))
if uint32(O)<uint32(aV){goto af
}
aW=O
ag:aX=aW+aU
P=Fn11479(m,aS,aT,aX,21)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
if P==0{f=b
g=c
goto a
}
bR= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=P
aY=20
aZ=P+aY
Q=aZ+(b-bR)-aY
a0=aZ+aX
goto ae
af:aW=aV
goto ag
A:R=e+1
if uint32(c-b)<uint32(R){goto ah
}
y=b
bc=c
ai:bX=66
*_u8(a,uint32(y)+2)=uint8(bX)
bY=9243
*_u16(a,uint32(y))=uint16(bY)
bd=3
*_i32(a,uint32(l2)+8)=bd
z=y+bd
be=bc
goto B
ah:a4= *_i32(a,uint32(l2)+24)
a5=1
a6=c-a4-20
a7=int32(uint32(a6)>>(uint(a5)%32))
if uint32(R)<uint32(a7){goto aj
}
a8=R
ak:a9=a8+a6
S=Fn11479(m,a4,a5,a9,21)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
if S==0{f=b
g=c
goto a
}
bW= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=S
ba=20
bb=S+ba
y=bb+(b-bW)-ba
bc=bb+a9
goto ai
aj:a8=a7
goto ak
n:bj= *_i32(a,uint32(l2)+24)
bk=1
bl=3
bm=n-bj-20
bn=int32(uint32(bm)>>(uint(bk)%32))
if uint32(bn)<=uint32(bl){goto al
}
bo=bn
am:bp=bo+bm
T=Fn11479(m,bj,bk,bp,21)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
if T==0{f=l
g=n
goto a
}
b3= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=T
bq=20
br=T+bq
A=br+(l-b3)-bq
bs=bp+br
goto o
al:bo=bl
goto am
}
func Fn5503(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var x,af,b,f,ag,K,y,z,ah,ai,A,L,B,N,q,aj int32
var ak,al,C,O,D,P,r,am,an,ao,E,Q,F,R,s,ap int32
var aq,ar,G,S,H,T,t,as,at,au,I,U,av,aw,V,W int32
var ax,X,g,ay,az,aA,i,aB,aC,h,aD,aE,c,aF,aG,j int32
var aH,aI,aJ,d,aK,aL,aM,e,aN,aO,aP,k,aQ,aR,Y,J int32
var Z,u,aS,aT,aU,v,l,n,aV,aa,aW,aX,aY,o,p,aZ int32
var ab,a0,a1,ac,w int32
var ad,ae,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf int64
var bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv int64
var bw,bx,by,bz,bA,bB,bC,bD int64
_=aX
x=0
af=m.G0
b=af-80
m.G0=b
f= *_i32(a,uint32(l0)+4)
ad=l1-4
if 16<uint64(ad){goto j
}
switch base.I32_wrap_i64(ad)-1{case 0:goto k
case 1:goto l
case 2:goto m
case 3,4,5,6,7,8,9,10,11,12,13,14:w=x
goto c
case 15:goto n
default:}
Y= *_i32(a,uint32(f))
J=0
if Y==J{v=J
goto d
}
Z=Y+740
o:u= *_i32(a,uint32(Z))
if u==0{v=J
goto d
}
aS= *_i32(a,uint32(u)+4)
aT=Fn37990(m,aS,8740420)
a=m.M
if aT!=0{Z=u
goto o
}
aU= *_i32(a,uint32(u)+8)
v=aU
d:l=Fn37997(m,v)
a=m.M
n=Fn11462(m,(l+28)&-8)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
*_i32(a,uint32(n)+16)=l
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
aa=n+20
if l!=0{goto p
}
q: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=n
aW=0
*_u8(a,uint32(l+aa))=uint8(aW)
a:w=1
c:m.G0=b+80
return w
j:ae=l1-1000
if 2<uint64(ae){w=x
goto c
}
switch base.I32_wrap_i64(ae)-1{case 0:w=x
goto c
case 1:goto r
default:}
ag=int32(*_u8(a,uint32(f)+33))
if ag!=0{goto s
}
K=2
t: *_i32(a,uint32(l2)+8)=K
goto a
r:a2= *_i64(a,uint32(f)+56)
*_i32(a,uint32(l2)+8)=4
*_i64(a,uint32(l2))=a2
goto a
s:K=3
goto t
n:a1=int32(*_u8(a,uint32(f)+32))
if a1!=0{goto u
}
ac=2
v: *_i32(a,uint32(l2)+8)=ac
goto a
k: *_i32(a,uint32(b))=18
*_i32(a,uint32(b)+4)=6
aX=Fn11088(m,b- -64,16,9095303,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
o=Fn37997(m,b- -64)
a=m.M
p=Fn11462(m,(o+28)&-8)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
*_i32(a,uint32(p)+16)=o
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
ab=p+20
if o!=0{goto w
}
x: *_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=p
a0=0
*_u8(a,uint32(o+ab))=uint8(a0)
goto a
m:W= *_i32(a,uint32(f))
if W==0{goto y
}
ax= *_i32(a,uint32(W)+256)
X=ax
z:switch X{case 0,3:goto A
default:case 2:goto B
case 4:goto C
case 5:goto D
case 6:goto E
case 7:goto F
case 10:goto G
}
k=Fn11438(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
*_i32(a,uint32(k)+16)=15
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
aR=0
*_u8(a,uint32(k)+35)=uint8(aR)
*_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=k
bC= *(*int64)(unsafe.Add(a,_consts[12]))
*_i64(a,uint32(k)+20)=bC
bD= *(*int64)(unsafe.Add(a,_consts[13]))
*_i64(a,uint32(k)+27)=bD
goto a
l:y= *_i32(a,uint32(f))
z=0
if y==z{A=z
goto e
}
ah= *_i32(a,uint32(y)+256)
if ah!=0{A=z
goto e
}
ai= *_i32(a,uint32(y)+728)
A=ai
e:L= *_i32(a,uint32(f))
B=0
if L==B{C=B
goto f
}
N=L+740
H:q= *_i32(a,uint32(N))
if q==0{C=B
goto f
}
aj= *_i32(a,uint32(q)+4)
ak=Fn37990(m,aj,8855756)
a=m.M
if ak!=0{N=q
goto H
}
al= *_i32(a,uint32(q)+8)
C=al
f:O= *_i32(a,uint32(f))
D=0
if O==D{E=D
goto g
}
P=O+740
I:r= *_i32(a,uint32(P))
if r==0{E=D
goto g
}
am= *_i32(a,uint32(r)+4)
an=Fn37990(m,am,8661357)
a=m.M
if an!=0{P=r
goto I
}
ao= *_i32(a,uint32(r)+8)
E=ao
g:Q= *_i32(a,uint32(f))
F=0
if Q==F{G=F
goto h
}
R=Q+740
J:s= *_i32(a,uint32(R))
if s==0{G=F
goto h
}
ap= *_i32(a,uint32(s)+4)
aq=Fn37990(m,ap,8725706)
a=m.M
if aq!=0{R=s
goto J
}
ar= *_i32(a,uint32(s)+8)
G=ar
h:S= *_i32(a,uint32(f))
H=0
if S==H{I=H
goto i
}
T=S+740
K:t= *_i32(a,uint32(T))
if t==0{I=H
goto i
}
as= *_i32(a,uint32(t)+4)
at=Fn37990(m,as,8941439)
a=m.M
if at!=0{T=t
goto K
}
au= *_i32(a,uint32(t)+8)
I=au
i: *_i32(a,uint32(b+48))=I
*_i32(a,uint32(b)+44)=G
*_i32(a,uint32(b)+40)=E
*_i32(a,uint32(b)+36)=C
*_i32(a,uint32(b)+32)=A
U=Fn13852(m,0,8627281,b+32)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
*_i32(a,uint32(l2))=U
aw= *_i32(a,uint32(U)+4)
if aw&64!=0{goto L
}
V=262
M: *_i32(a,uint32(l2)+8)=V
goto a
b:return 0
L:V=6
goto M
G:e=Fn11441(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
*_i32(a,uint32(e)+16)=41
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
aO=0
*_u8(a,uint32(e)+61)=uint8(aO)
*_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=e
bx= *(*int64)(unsafe.Add(a,_consts[14]))
*_i64(a,uint32(e)+20)=bx
by= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(e)+28)=by
bz= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(e)+36)=bz
bA= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(e)+44)=bA
bB= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(e)+52)=bB
aP=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
*_u8(a,uint32(e)+60)=uint8(aP)
goto a
E:d=Fn11442(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
*_i32(a,uint32(d)+16)=50
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
aL=0
*_u8(a,uint32(d)+70)=uint8(aL)
br= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(d)+20)=br
bs= *(*int64)(unsafe.Add(a,_consts[21]))
*_i64(a,uint32(d)+28)=bs
bt= *(*int64)(unsafe.Add(a,_consts[22]))
*_i64(a,uint32(d)+36)=bt
bu= *(*int64)(unsafe.Add(a,_consts[23]))
*_i64(a,uint32(d)+44)=bu
bv= *(*int64)(unsafe.Add(a,_consts[24]))
*_i64(a,uint32(d)+52)=bv
bw= *(*int64)(unsafe.Add(a,_consts[25]))
*_i64(a,uint32(d)+60)=bw
aM=int32(*(*uint16)(unsafe.Add(a,_consts[26])))
*_u16(a,uint32(d)+68)=uint16(aM)
*_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=d
goto a
F:j=Fn11439(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
*_i32(a,uint32(j)+16)=27
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
aI=0
*_u8(a,uint32(j)+47)=uint8(aI)
*_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=j
bo= *(*int64)(unsafe.Add(a,_consts[27]))
*_i64(a,uint32(j)+20)=bo
bp= *(*int64)(unsafe.Add(a,_consts[28]))
*_i64(a,uint32(j)+28)=bp
bq= *(*int64)(unsafe.Add(a,_consts[29]))
*_i64(a,uint32(j)+36)=bq
aJ= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(j)+43)=aJ
goto a
D:c=Fn11443(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
*_i32(a,uint32(c)+16)=64
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
bg= *(*int64)(unsafe.Add(a,_consts[31]))
*_i64(a,uint32(c)+20)=bg
bh= *(*int64)(unsafe.Add(a,_consts[32]))
*_i64(a,uint32(c)+28)=bh
bi= *(*int64)(unsafe.Add(a,_consts[33]))
*_i64(a,uint32(c)+36)=bi
bj= *(*int64)(unsafe.Add(a,_consts[34]))
*_i64(a,uint32(c)+44)=bj
bk= *(*int64)(unsafe.Add(a,_consts[35]))
*_i64(a,uint32(c)+52)=bk
bl= *(*int64)(unsafe.Add(a,_consts[36]))
*_i64(a,uint32(c)+60)=bl
bm= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(c)+68)=bm
bn= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(c)+76)=bn
*_i32(a,uint32(l2))=c
aG=0
*_u8(a,uint32(c)+84)=uint8(aG)
*_i32(a,uint32(l2)+8)=262
goto a
C:h=Fn11441(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(h)+16)=39
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
aE=0
*_u8(a,uint32(h)+59)=uint8(aE)
*_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=h
bb= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(h)+20)=bb
bc= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(h)+28)=bc
bd= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(h)+36)=bd
be= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(h)+44)=be
bf= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(h)+51)=bf
goto a
A:i=Fn11440(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(i)+16)=31
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
aC=0
*_u8(a,uint32(i)+51)=uint8(aC)
*_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=i
a7= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(i)+20)=a7
a8= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(i)+28)=a8
a9= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(i)+36)=a9
ba= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(i)+43)=ba
goto a
B:g=Fn11440(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
*_i32(a,uint32(g)+16)=34
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
az=0
*_u8(a,uint32(g)+54)=uint8(az)
*_i32(a,uint32(l2)+8)=262
*_i32(a,uint32(l2))=g
a3= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(g)+20)=a3
a4= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(g)+28)=a4
a5= *(*int64)(unsafe.Add(a,_consts[50]))
*_i64(a,uint32(g)+36)=a5
a6= *(*int64)(unsafe.Add(a,_consts[51]))
*_i64(a,uint32(g)+44)=a6
aA=int32(*(*uint16)(unsafe.Add(a,_consts[52])))
*_u16(a,uint32(g)+52)=uint16(aA)
goto a
y:X=1
goto z
p:base.MemoryCopy(m,aa,v,l)
goto q
w:base.MemoryCopy(m,ab,b- -64,o)
goto x
u:ac=3
goto v
}
func Fn5654(m*base.Module,l0 int32,l1 int32){a:=m.M
var aH,aI,aJ,c,A,aK,o,aL,l,e,aM,aN,p,aO,O,aP int32
var B,C,P,Q,R,q,S,r,T,aQ,D,aR,s,aS,U,aT int32
var aU,V,t,aV,aW,aX,aY,aZ,W,u,a0,a1,a2,a3,a4,X int32
var Y,a5,E,a6,a7,Z,a8,aa,a9,ba,ab,v,F,bb,bc,ac int32
var bd,be,ad,G,bf,H,ae,af,bg,ag,bh,bi,bj,b,ah,ai int32
var bk,bl,bm,aj,bn,bo,bp,n,bq,br,bs,bt,ak,bu,bv,al int32
var bw,w,bx,am,by,bz,an,x,bA,bB,bC,bD,bE,I,f,bF int32
var bG,ao,bH,ap,bI,aq,ar,bJ,d,bK,bL,as,at,bM,bN,au int32
var bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,J,g,b1 int32
var b2,av,b3,aw,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int32
var ax,cg,y,ay,ch,az,ci,cj,K,h,ck,cl,z,aA,cm,aB int32
var cn,i,co,aC,cp,cq,cr,cs,L,j,ct,cu,aD,cv,aE,cw int32
var cx,cy,N,k,cz,cA,aF,cB,aG,cC int32
_=bl
aH=m.G0
aI=m.G4
if aH-aI<65536{goto z
}
aJ=m.G0
c=aJ-96
m.G0=c
A= *_i32(a,uint32(l0)+28)
if uint32(A-6)<=4294967292{goto A
}
l=l0+48
e= *(*int32)(unsafe.Add(a,_consts[53]))
aM=int32(*_u8(a,uint32(l0)+56))
if aM==8{goto B
}
D=e
C:if D!=0{goto D
}
Fn11503(m,9,1,0,18,l)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
b:m.G0=c+96
return
z:base.Wasm_trap_unreachable()
for{}
A:Fn11502(m,3,5)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
o=0
Fn11503(m,1,o,o,o,o)
a=m.M
aL=m.ExcPending
if aL==0{goto b
}
a:return
h:u=l0+80
a0=int32(*_u8(a,uint32(u)+8))
switch a0-7{case 0:X=1
goto E
case 1:goto F
default:}
X=0
E:Y=X
G:if Y==0{goto H
}
if A!=3{goto I
}
ba= *_i32(a,uint32(l))
ab= *_i32(a,uint32(ba-16))
if ab!=0{ae=ab
af=9242758
goto i
}
J:ag=0
Fn13876(m,ag,9048978,ag)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
D:aY= *_i32(a,uint32(D)+4)
Fn11503(m,3,1,aY+20,0,l)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
d:s=l0- -64
aS=int32(*_u8(a,uint32(l0)+72))
if aS!=6{goto K
}
V= *_i32(a,uint32(s))
if V!=0{t=V
goto j
}
W=0
goto h
B:if e==0{goto d
}
aN= *_i32(a,uint32(l))
p= *_i32(a,uint32(aN)+16)
if p==e{goto d
}
aO=int32(*_u8(a,uint32(e)+16))
if aO&1!=0{goto L
}
R=p
M:q= *_i32(a,uint32(R)+8)
S=base.B2i32(q==e)
if q==e{r=S
goto e
}
if q!=0{R=q
goto M
}
r=S
e:T=r
N:if T!=0{goto d
}
aQ= *(*int32)(unsafe.Add(a,_consts[53]))
D=aQ
goto C
L:O= *_i32(a,uint32(p)+312)
if O==0{goto O
}
aP= *_i32(a,uint32(p)+328)
B=aP
C=O-1
P:P= *_i32(a,uint32(B))
Q=base.B2i32(P==e)
if P==e{r=Q
goto e
}
if C!=0{B=B+4
C=C-1
goto P
}
r=Q
goto e
O:T=0
goto N
j:aV= *_i32(a,uint32(t)+16)
aW=Fn37997(m,t+20)
a=m.M
if aV==aW{W=t
goto h
}
Fn11503(m,9,2,0,16,s)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
K:U=Fn11520(m,s,2)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if U!=0{t=U
goto j
}
Fn11503(m,9,2,0,16,s)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
F:a1= *_i32(a,uint32(u))
a2= *_i32(a,uint32(a1)+16)
a3= *(*int32)(unsafe.Add(a,_consts[54]))
a4=Fn13699(m,a2,a3)
a=m.M
Y=a4
goto G
H:Fn11503(m,9,3,0,10,u)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
k:bk=int32(*_i8(a,uint32(ah)+20))
*_i32(a,uint32(c)+88)=ai
*_i32(a,uint32(c)+84)=bk
*_i32(a,uint32(c)+80)=W+20
bl=Fn13850(m,c+92,0,9562913,c+80)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Q:aj=Fn36648(m,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if aj!=0{goto R
}
bp= *_i32(a,uint32(c)+92)
n=Fn36649(m,b,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(c)+92)
Fn11415(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if n==0{goto S
}
if n==0{goto T
}
bv= *_i32(a,uint32(n)+28)
al=bv
U:if al!=4{goto l
}
Fn36628(m,n)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
w= *_i32(a,uint32(l0)+80)
bx=int32(*_u8(a,uint32(l0)+88))
if bx==7{goto V
}
ar= *_i32(a,uint32(w)+16)
bJ= *_i32(a,uint32(ar)+296)
d=m.T0[bJ].(func(*base.Module,int32,int32,int32)int32)(m,ar,u,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *(*int32)(unsafe.Add(a,_consts[1]))
if bL!=0{goto b
}
if d==0{goto b
}
as= *_i32(a,uint32(d)+64)
at= *_i32(a,uint32(as)+20)
if at!=0{goto W
}
au=as
X:bO= *_i32(a,uint32(au)+4)
bP=m.T0[bO].(func(*base.Module,int32)int32)(m,d)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP!=0{goto f
}
bR= *(*int32)(unsafe.Add(a,_consts[1]))
if bR!=0{goto f
}
Y:bS= *_i32(a,uint32(d)+64)
bT= *_i32(a,uint32(bS)+8)
bU=m.T0[bT].(func(*base.Module,int32)int32)(m,d)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=Fn5655(m,b,bU)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW== -1{goto Z
}
b5= *_i32(a,uint32(d)+64)
b6= *_i32(a,uint32(b5)+16)
m.T0[b6].(func(*base.Module,int32))(m,d)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(d)+64)
b9= *_i32(a,uint32(b8)+4)
ca=m.T0[b9].(func(*base.Module,int32)int32)(m,d)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca!=0{goto f
}
cc= *(*int32)(unsafe.Add(a,_consts[1]))
if cc==0{goto Y
}
f:Fn13460(m,d)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
m:ce=Fn36651(m,b,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce!=1{goto aa
}
ax=Fn36648(m,b)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if ax==0{goto n
}
y=ax
ay=0
ab:if y==0{goto ac
}
ch= *_i32(a,uint32(y)+28)
az=ch
ad:if az==1{i=ay
goto c
}
if b==0{goto ae
}
ci= *_i32(a,uint32(b)+892)
if ci==0{goto af
}
cj= *_i32(a,uint32(b)+884)
K=cj
o:h=Fn5583(m,K)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(c)+16)=h+20
Fn10898(m,0,2,8629505,c+16)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
z=1
aA= *_i32(a,uint32(h)+4)
if aA&64!=0{i=z
goto c
}
cm= *_i32(a,uint32(h))
aB=cm-1
*_i32(a,uint32(h))=aB
if aB!=0{i=z
goto c
}
if aA&128!=0{goto ag
}
Fn11415(m,h)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
i=z
c:Fn36628(m,y)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
aC=Fn36648(m,b)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if aC!=0{y=aC
ay=i
goto ab
}
if i&1==0{goto n
}
*_i32(a,uint32(l1)+8)=2
goto b
ah:bi= *_i32(a,uint32(v)+16)
if bi==1{b=H
ah=v
ai=G
goto k
}
Fn11511(m,4,8660877,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto b
i:bg= *(*int32)(unsafe.Add(a,_consts[55]))
b=ae
ah=bg
ai=af
goto k
p:if A!=5{goto ai
}
F=l0+112
bb=int32(*_u8(a,uint32(l0)+120))
if bb==6{goto aj
}
ac=Fn11520(m,F,5)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if ac!=0{ad=ac
goto q
}
Fn11503(m,9,5,0,4,F)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
I:E=l0+96
a6=int32(*_u8(a,uint32(l0)+104))
if a6==6{goto ak
}
Z=Fn11520(m,E,4)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if Z!=0{v=Z
goto p
}
aa=4
Fn11503(m,9,aa,0,aa,E)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
ak:a7= *_i32(a,uint32(E))
v=a7
goto p
ai:G=9242758
al:bf= *_i32(a,uint32(l))
H= *_i32(a,uint32(bf-16))
if H==0{goto J
}
if v!=0{goto ah
}
ae=H
af=G
goto i
q:G=ad+20
goto al
aj:bc= *_i32(a,uint32(F))
ad=bc
goto q
R:Fn36628(m,aj)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto Q
aa:if b==0{goto am
}
cx= *_i32(a,uint32(b)+892)
if cx==0{goto an
}
cy= *_i32(a,uint32(b)+884)
N=cy
r:k=Fn5583(m,N)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(c)+32)=k+20
Fn10898(m,0,2,8629483,c+32)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
aF= *_i32(a,uint32(k)+4)
if aF&64!=0{goto s
}
cB= *_i32(a,uint32(k))
aG=cB-1
*_i32(a,uint32(k))=aG
if aG!=0{goto s
}
if aF&128!=0{goto ao
}
Fn11415(m,k)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
s: *_i32(a,uint32(l1)+8)=2
goto b
l:Fn36628(m,n)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if b==0{goto ap
}
cr= *_i32(a,uint32(b)+892)
if cr==0{goto aq
}
cs= *_i32(a,uint32(b)+884)
L=cs
t:j=Fn5583(m,L)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_i32(a,uint32(c))=j+20
Fn10898(m,0,2,8629505,c)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
aD= *_i32(a,uint32(j)+4)
if aD&64!=0{goto g
}
cv= *_i32(a,uint32(j))
aE=cv-1
*_i32(a,uint32(j))=aE
if aE!=0{goto g
}
if aD&128!=0{goto ar
}
Fn11415(m,j)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
g: *_i32(a,uint32(l1)+8)=2
goto b
S:if b==0{goto as
}
bt= *_i32(a,uint32(b)+256)
ak=bt
at:if ak!=4{goto l
}
Fn36628(m,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
as:ak=1
goto at
T:al=7
goto U
V:am= *_i32(a,uint32(w)+20)
if am==0{goto m
}
by= *_i32(a,uint32(w)+8)
bz= *_i32(a,uint32(w)+16)
an=am
x=bz
au:bA=int32(*_u8(a,uint32(x+8)))
if bA==0{goto u
}
bB=Fn5655(m,b,x)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!= -1{goto u
}
if b==0{goto av
}
bD= *_i32(a,uint32(b)+892)
if bD==0{goto aw
}
bE= *_i32(a,uint32(b)+884)
I=bE
v:f=Fn5583(m,I)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(c)+48)=f+20
Fn10898(m,0,2,8629000,c+48)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
ao= *_i32(a,uint32(f)+4)
if ao&64!=0{goto w
}
bH= *_i32(a,uint32(f))
ap=bH-1
*_i32(a,uint32(f))=ap
if ap!=0{goto w
}
if ao&128!=0{goto ax
}
Fn11415(m,f)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
w: *_i32(a,uint32(l1)+8)=2
goto b
u:aq=an-1
if aq!=0{an=aq
x=x+(32-by<<2&16)
goto au
}
goto m
av:I=9775526
goto v
aw:I=9722635
goto v
ax:Fn38023(m,f)
a=m.M
*_i32(a,uint32(l1)+8)=2
goto b
W:m.T0[at].(func(*base.Module,int32))(m,d)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(d)+64)
au=bN
goto X
Z:Fn13460(m,d)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if b==0{goto ay
}
bZ= *_i32(a,uint32(b)+892)
if bZ==0{goto az
}
b0= *_i32(a,uint32(b)+884)
J=b0
x:g=Fn5583(m,J)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(c)+64)=g+20
Fn10898(m,0,2,8629000,c- -64)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
av= *_i32(a,uint32(g)+4)
if av&64!=0{goto y
}
b3= *_i32(a,uint32(g))
aw=b3-1
*_i32(a,uint32(g))=aw
if aw!=0{goto y
}
if av&128!=0{goto aA
}
Fn11415(m,g)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
y: *_i32(a,uint32(l1)+8)=2
goto b
ay:J=9775526
goto x
az:J=9722635
goto x
aA:Fn38023(m,g)
a=m.M
*_i32(a,uint32(l1)+8)=2
goto b
n: *_i32(a,uint32(l1)+8)=3
goto b
ac:az=7
goto ad
ae:K=9775526
goto o
af:K=9722635
goto o
ag:Fn38023(m,h)
a=m.M
i=z
goto c
ap:L=9775526
goto t
aq:L=9722635
goto t
ar:Fn38023(m,j)
a=m.M
goto g
am:N=9775526
goto r
an:N=9722635
goto r
ao:Fn38023(m,k)
a=m.M
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn6391(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,cp,b,cq,cr,cs,aV,t,aW,y,aX,J,aY,ct,aZ,a0 int32
var s,n,o,p,q,cu,cv,l,a1,cw,cx,d,a2,z,a3,K int32
var L,a4,cy,a5,cz,a6,N,a7,O,a8,a9,P,Q,ba,cA,bb int32
var cB,bc,R,bd,S,cC,T,u,be,U,V,bf,cD,bg,cE,bh int32
var W,bi,X,cF,bj,Y,Z,bk,cG,bl,cH,bm,aa,bn,ab,cI int32
var cJ,ac,cK,cL,ad,cM,cN,cO,bo,ae,af,bp,cP,bq,cQ,br int32
var ag,bs,ah,cR,ai,bt,bu,bv,aj,ak,bw,cS,bx,cT,by,al int32
var bz,am,bA,cU,an,ao,bB,bC,ap,aq,bD,cV,bE,cW,bF,ar int32
var bG,as,bH,cX,bI,bJ,bK,bL,at,au,bM,cY,bN,cZ,bO,av int32
var bP,aw,bQ,c0,bR,bS,ax,ay,bT,c1,bU,c2,bV,az,bW,aA int32
var c3,e,f,g,h,bX,bY,c4,bZ,b0,c5,b1,b2,c6,c7,c8 int32
var b3,i,c9,da,aB,db,dc,aC,dd,de,aD,b4,b5,df,b6,b7 int32
var dg,dh,di,b8,j,dj,A,b9,ca,cb,cc,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,B,aO,cd,ce,cf,cg,dk,dl,dm,dn,do int32
var ch,ci,C,D,aP,aQ,aR,aS,x,E,F,G,dp,dq,dr,ds int32
var dt,du,dv,dw,cj,dx,v,ck,dy,dz,dA,dB,cl,dC,dD,dE int32
var dF,dG,dH,dI,dJ,dK,dL,cm,dM,w int32
var cn,r,dN,dO,dP,H,co,k,dQ,dR,dS,I,aT,dT,aU,dU int64
var dV,dW float64
c=0
cn=0
cp=m.G0
b=cp-128
m.G0=b
*_i32(a,uint32(b)+116)=c
*_i32(a,uint32(b)+108)=c
*_i32(a,uint32(b)+104)=c
*_i64(a,uint32(b)+96)=cn
*_i64(a,uint32(b)+88)= -1
cq= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+76)=b+108
*_i32(a,uint32(b)+72)=b+112
*_i32(a,uint32(b)+68)=b+84
*_i32(a,uint32(b)+64)=b+116
cr=Fn11538(m,cq,8391104,b- -64)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
if cr== -1{w= -1
goto e
}
aV=2
t= *_i32(a,uint32(b)+108)
if t==0{goto F
}
y=0
aX=int32(*_u8(a,uint32(t)+8))
switch aX-1{case 0:C=y
D=c
aP=y
aQ=c
aR=c
aS=aV
x=c
E=c
F=c
G=c
goto i
default:case 6:goto G
}
switch aX-4{case 0:goto H
case 1:goto I
case 2:goto J
default:}
j:aD= *_i32(a,uint32(b)+108)
b4=int32(*_u8(a,uint32(aD)+8))
if b4==10{goto K
}
b6=aD
b7=b4
L:switch b7&255-2{case 0,1,16:goto M
case 2:goto N
case 3:goto O
case 4:goto P
case 5:goto Q
case 6:goto R
case 7:goto S
case 8,9,13,15:goto T
case 10:goto U
case 11:goto V
case 12:goto W
case 14:goto X
case 17:goto Y
default:b8=8793884
}
Z:j=b8
b: *_i32(a,uint32(b))=j
Fn10898(m,0,2,9545864,b)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
w= -1
e:m.G0=b+128
return w
a:return 0
aa:cm=0
Fn10898(m,cm,2,8714342,cm)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
w= -1
goto e
q:w=0
goto e
i:Fn6483(m,b+96,C|aS+G+aR+D,9194927,3)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq= *_i32(a,uint32(b)+116)
dr= *_i32(a,uint32(b)+84)
Fn6525(m,b+96,dq,dr,l1,l4)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
dt= *_i32(a,uint32(b)+112)
Fn6523(m,b+96,dt,l1)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if aQ&1!=0{goto ab
}
if C==0{goto f
}
dD=Fn37997(m,F)
a=m.M
Fn6484(m,b+96,F,dD)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
f:if G!=0{goto ac
}
ad:if aP&1!=0{goto ae
}
if D==0{goto k
}
Fn6484(m,b+96,9256135,7)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
k:dK= *_i32(a,uint32(b)+96)
*_i32(a,uint32(l2))=dK
dL= *_i32(a,uint32(b)+100)
*_i32(a,uint32(l3))=dL
goto q
F:aW=0
C=aW
D=c
aP=aW
aQ=c
aR=c
aS=aV
x=c
E=c
F=c
G=c
goto i
r:if aM!=0{goto h
}
if B&1!=0{goto h
}
if aU<=0{goto h
}
if aN!=0{goto h
}
dk= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b+32))=dk
dl= *_i32(a,uint32(b)+116)
*_i32(a,uint32(b)+16)=dl
dm= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+20)=dm
*_i64(a,uint32(b)+24)=aU
dn=Fn6514(m,l1,l4,l2,9174652,8437953,b+16)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
*_i32(a,uint32(l3))=dn
goto q
l:dT= *_i64(a,uint32(b)+88)
aM=aE
aN=aF
B=aG
aO=aH
aU=dT
cd=aI
ce=aJ
cf=aK
cg=aL
goto r
s:A=0
b9=base.B2i32(f!=A)
ca=base.I32_wrap_i64(k)
cb=base.B2i32(e!=A)
cc=base.B2i32(g!=A)
if g==A{aE=cc
aF=ca
aG=b9
aH=cb
aI=e
aJ=f
aK=g
aL=h
goto l
}
if e!=0{goto aa
}
aE=cc
aF=ca
aG=b9
aH=cb
aI=e
aJ=f
aK=g
aL=h
goto l
G:J= *_i32(a,uint32(t))
aY= *_i32(a,uint32(J)+20)
if aY==0{goto af
}
ct= *_i32(a,uint32(J)+16)
aZ=c
a0=aY
s=ct
n=c
o=c
p=c
r=cn
q=c
ag:cu=int32(*_u8(a,uint32(J)+8))
if cu&4!=0{goto ah
}
cv= *_i32(a,uint32(s)+24)
l=cv
a1=s+32
ai:cw=int32(*_u8(a,uint32(s)+8))
switch cw{case 0:e=n
f=o
g=p
k=r
h=q
goto d
default:d=s
case 10:goto aj
}
ak:if l==0{goto g
}
a2= *_i32(a,uint32(l)+16)
if a2!=2{T=a2
goto t
}
z=l+20
a3=9175169
if z==a3{goto al
}
K=z
L=a3
a4=2
am:cy=int32(*_u8(a,uint32(K)))
a5=int32(*_u8(a,uint32(cy)+uint32(_consts[56])))
cz=int32(*_u8(a,uint32(L)))
a6=int32(*_u8(a,uint32(cz)+uint32(_consts[56])))
if a5==a6{goto an
}
O=a5-a6
u:if O==0{goto m
}
a8= *_i32(a,uint32(l)+16)
if a8!=2{T=a8
goto t
}
a9=9174012
if z==a9{goto ao
}
P=z
Q=a9
ba=2
ap:cA=int32(*_u8(a,uint32(P)))
bb=int32(*_u8(a,uint32(cA)+uint32(_consts[56])))
cB=int32(*_u8(a,uint32(Q)))
bc=int32(*_u8(a,uint32(cB)+uint32(_consts[56])))
if bb==bc{goto aq
}
S=bb-bc
v:if S==0{goto m
}
cC= *_i32(a,uint32(l)+16)
T=cC
t:if T!=4{goto g
}
u=l+20
be=9197455
if u==be{goto ar
}
U=u
V=be
bf=4
as:cD=int32(*_u8(a,uint32(U)))
bg=int32(*_u8(a,uint32(cD)+uint32(_consts[56])))
cE=int32(*_u8(a,uint32(V)))
bh=int32(*_u8(a,uint32(cE)+uint32(_consts[56])))
if bg==bh{goto at
}
X=bg-bh
w:if X==0{goto m
}
cF= *_i32(a,uint32(l)+16)
if cF!=4{goto g
}
bj=9197450
if u==bj{goto au
}
Y=u
Z=bj
bk=4
av:cG=int32(*_u8(a,uint32(Y)))
bl=int32(*_u8(a,uint32(cG)+uint32(_consts[56])))
cH=int32(*_u8(a,uint32(Z)))
bm=int32(*_u8(a,uint32(cH)+uint32(_consts[56])))
if bl==bm{goto aw
}
ab=bl-bm
x:if ab!=0{goto ax
}
m:cI=int32(*_u8(a,uint32(d)+8))
switch cI-4{case 0:goto ay
case 1:goto az
case 2:goto aA
default:}
n:bZ=int32(*_u8(a,uint32(d)+8))
if bZ==10{goto aB
}
b1=d
b2=bZ
aC:switch b2&255-2{case 0,1,16:goto aD
case 2:goto aE
case 3:goto aF
case 4:goto aG
case 5:goto aH
case 6:goto aI
case 7:goto aJ
case 8,9,13,15:goto aK
case 10:goto aL
case 11:goto aM
case 12:goto aN
case 14:goto aO
case 17:goto aP
default:b3=8793884
}
aQ:i=b3
c: *_i32(a,uint32(b)+48)=i
Fn10898(m,0,2,9545864,b+48)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
w= -1
goto e
af:aE=y
aF=c
aG=0
aH=c
aI=c
aJ=c
aK=c
aL=c
goto l
aR:if f==0{goto s
}
if k==0{goto s
}
bY=0
Fn10898(m,bY,2,8714386,bY)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
w= -1
goto e
ah:l=aZ
a1=s+16
goto ai
d:bX=a0-1
if bX!=0{aZ=l
a0=bX
s=a1
n=e
o=f
p=g
r=k
q=h
goto ag
}
goto aR
aj:cx= *_i32(a,uint32(s))
d=cx+8
goto ak
g:cR=int32(*_u8(a,uint32(d)+8))
if cR!=6{e=n
f=o
g=p
k=r
h=q
goto d
}
ai= *_i32(a,uint32(d))
bt= *_i32(a,uint32(ai)+16)
if bt==7{goto aS
}
an=bt
ao=ai
aT:if an==3{goto aU
}
bI=ao
bJ=an
aV:if bJ!=2{e=n
f=o
g=p
k=r
h=q
goto d
}
bK=bI+20
bL=9174092
if bK==bL{goto aW
}
at=bK
au=bL
bM=2
aX:cY=int32(*_u8(a,uint32(at)))
bN=int32(*_u8(a,uint32(cY)+uint32(_consts[56])))
cZ=int32(*_u8(a,uint32(au)))
bO=int32(*_u8(a,uint32(cZ)+uint32(_consts[56])))
if bN==bO{goto aY
}
aw=bN-bO
y:if aw!=0{goto aZ
}
a0:c3= *_i32(a,uint32(d))
e=n
f=o
g=c3+20
k=r
h=q
goto d
ax:cO= *_i32(a,uint32(l)+16)
if cO!=4{goto g
}
bo=9236086
if u==bo{goto a1
}
ae=u
af=bo
bp=4
a2:cP=int32(*_u8(a,uint32(ae)))
bq=int32(*_u8(a,uint32(cP)+uint32(_consts[56])))
cQ=int32(*_u8(a,uint32(af)))
br=int32(*_u8(a,uint32(cQ)+uint32(_consts[56])))
if bq==br{goto a3
}
ah=bq-br
z:if ah!=0{goto g
}
e=d
f=o
g=p
k=r
h=q
goto d
al:O=0
goto u
a4:O=0
goto u
an:N=1
a7=a4-N
if a7!=0{K=K+N
L=L+N
a4=a7
goto am
}
goto a4
ao:S=0
goto v
a5:S=0
goto v
aq:R=1
bd=ba-R
if bd!=0{P=P+R
Q=Q+R
ba=bd
goto ap
}
goto a5
ar:X=0
goto w
a6:X=0
goto w
at:W=1
bi=bf-W
if bi!=0{U=U+W
V=V+W
bf=bi
goto as
}
goto a6
au:ab=0
goto x
a7:ab=0
goto x
aw:aa=1
bn=bk-aa
if bn!=0{Y=Y+aa
Z=Z+aa
bk=bn
goto av
}
goto a7
A:if co<=0{goto n
}
e=n
f=l+20
g=p
k=r
h=q
goto d
o: *_i64(a,uint32(b)+88)=H
co=H
goto A
ay:dP= *_i64(a,uint32(d))
H=dP
goto o
aA:ac= *_i32(a,uint32(d))
cK=int32(*_i8(a,uint32(ac)+20))
if 57<cK{goto n
}
cL= *_i32(a,uint32(ac)+16)
ad=0
cM=Fn13637(m,ac+20,cL,b+88,b+120,ad,ad,ad)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
switch cM-4{case 0:goto a8
case 1:goto a9
default:goto n
}
az:dN=Fn13641(m,d,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
H=dN
goto o
a9:dV= *_f64(a,uint32(b)+120)
H=base.I64_trunc_sat_f64_s(dV)
goto o
a8:dO= *_i64(a,uint32(b)+88)
co=dO
goto A
a1:ah=0
goto z
ba:ah=0
goto z
a3:ag=1
bs=bp-ag
if bs!=0{ae=ae+ag
af=af+ag
bp=bs
goto a2
}
goto ba
aS:bu=ai+20
bv=9256135
if bu==bv{goto bb
}
aj=bu
ak=bv
bw=7
bc:cS=int32(*_u8(a,uint32(aj)))
bx=int32(*_u8(a,uint32(cS)+uint32(_consts[56])))
cT=int32(*_u8(a,uint32(ak)))
by=int32(*_u8(a,uint32(cT)+uint32(_consts[56])))
if bx==by{goto bd
}
am=bx-by
B:if am==0{goto be
}
bA= *_i32(a,uint32(d))
cU= *_i32(a,uint32(bA)+16)
an=cU
ao=bA
goto aT
bb:am=0
goto B
bf:am=0
goto B
bd:al=1
bz=bw-al
if bz!=0{aj=aj+al
ak=ak+al
bw=bz
goto bc
}
goto bf
be:e=n
f=o
g=p
k=1
h=q
goto d
aU:bB=ao+20
bC=9196094
if bB==bC{goto bg
}
ap=bB
aq=bC
bD=3
bh:cV=int32(*_u8(a,uint32(ap)))
bE=int32(*_u8(a,uint32(cV)+uint32(_consts[56])))
cW=int32(*_u8(a,uint32(aq)))
bF=int32(*_u8(a,uint32(cW)+uint32(_consts[56])))
if bE==bF{goto bi
}
as=bE-bF
C:if as==0{goto bj
}
bH= *_i32(a,uint32(d))
cX= *_i32(a,uint32(bH)+16)
bI=bH
bJ=cX
goto aV
bg:as=0
goto C
bk:as=0
goto C
bi:ar=1
bG=bD-ar
if bG!=0{ap=ap+ar
aq=aq+ar
bD=bG
goto bh
}
goto bk
bj:e=n
f=o
g=p
k=r
h=1
goto d
aW:aw=0
goto y
bl:aw=0
goto y
aY:av=1
bP=bM-av
if bP!=0{at=at+av
au=au+av
bM=bP
goto aX
}
goto bl
aZ:bQ= *_i32(a,uint32(d))
c0= *_i32(a,uint32(bQ)+16)
if c0!=2{e=n
f=o
g=p
k=r
h=q
goto d
}
bR=bQ+20
bS=9173865
if bR==bS{goto bm
}
ax=bR
ay=bS
bT=2
bn:c1=int32(*_u8(a,uint32(ax)))
bU=int32(*_u8(a,uint32(c1)+uint32(_consts[56])))
c2=int32(*_u8(a,uint32(ay)))
bV=int32(*_u8(a,uint32(c2)+uint32(_consts[56])))
if bU==bV{goto bo
}
aA=bU-bV
D:if aA!=0{e=n
f=o
g=p
k=r
h=q
goto d
}
goto a0
bm:aA=0
goto D
bp:aA=0
goto D
bo:az=1
bW=bT-az
if bW!=0{ax=ax+az
ay=ay+az
bT=bW
goto bn
}
goto bp
aD:b3=8787396
goto aQ
aK:base.Wasm_trap_unreachable()
for{}
aP:i=8524527
goto c
aO:i=9023364
goto c
aN:i=9017202
goto c
aH:i=8423666
goto c
aM:i=8952703
goto c
aL:i=8952984
goto c
aJ:i=8987399
goto c
aG:i=8850815
goto c
aF:i=8524692
goto c
aE:i=8482294
goto c
aI:c6= *_i32(a,uint32(b1))
c7= *_i32(a,uint32(c6)+16)
c8= *_i32(a,uint32(c7)+4)
i=c8+20
goto c
aB:b0= *_i32(a,uint32(d))
c5=int32(*_u8(a,uint32(b0)+16))
b1=b0+8
b2=c5
goto aC
E:if 0<aT{aM=0
aN=c
B=y
aO=c
aU=aT
cd=c
ce=c
cf=c
cg=c
goto r
}
goto j
p: *_i64(a,uint32(b)+88)=I
aT=I
goto E
H:dS= *_i64(a,uint32(t))
I=dS
goto p
J:aB= *_i32(a,uint32(t))
db=int32(*_i8(a,uint32(aB)+20))
if 57<db{goto j
}
dc= *_i32(a,uint32(aB)+16)
aC=0
dd=Fn13637(m,aB+20,dc,b+88,b+120,aC,aC,aC)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
switch dd-4{case 0:goto bq
case 1:goto br
default:goto j
}
I:dQ=Fn13641(m,t,0)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
I=dQ
goto p
br:dW= *_f64(a,uint32(b)+120)
I=base.I64_trunc_sat_f64_s(dW)
goto p
bq:dR= *_i64(a,uint32(b)+88)
aT=dR
goto E
M:b8=8787396
goto Z
T:base.Wasm_trap_unreachable()
for{}
Y:j=8524527
goto b
X:j=9023364
goto b
W:j=9017202
goto b
Q:j=8423666
goto b
V:j=8952703
goto b
U:j=8952984
goto b
S:j=8987399
goto b
P:j=8850815
goto b
O:j=8524692
goto b
N:j=8482294
goto b
R:dg= *_i32(a,uint32(b6))
dh= *_i32(a,uint32(dg)+16)
di= *_i32(a,uint32(dh)+4)
j=di+20
goto b
K:b5= *_i32(a,uint32(aD))
df=int32(*_u8(a,uint32(b5)+16))
b6=b5+8
b7=df
goto L
h:if B&1!=0{goto bs
}
ch=0
bt:if aO&1!=0{goto bu
}
ci=2
bv:C=aM
D=aN
aP=B
aQ=aO
aR=ch
aS=ci
x=cd
E=ce
F=cf
G=cg
goto i
bs:ch=2
goto bt
bu:ci=4
goto bv
ab:dv=int32(*_u8(a,uint32(x)+8))
if dv==6{goto bw
}
cj=Fn13655(m,x)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
v=cj
ck=cj
bx:Fn6484(m,b+96,9236086,4)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
Fn6524(m,b+96,ck)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if v==0{goto f
}
dA=int32(*_u8(a,uint32(v)+4))
if dA&64!=0{goto f
}
dB= *_i32(a,uint32(v))
cl=dB-1
*_i32(a,uint32(v))=cl
if cl!=0{goto f
}
Fn11415(m,v)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto f
bw:dw= *_i32(a,uint32(x))
v=0
ck=dw
goto bx
ac:Fn6484(m,b+96,9196094,3)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
*_i32(a,uint32(l5))= -559038242
goto ad
ae:dG=Fn37997(m,E)
a=m.M
Fn6484(m,b+96,E,dG)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dU= *_i64(a,uint32(b)+88)
Fn6521(m,b+96,dU)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
goto k
goto k
}
func Fn6422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var aL,c6,b,c7,d,c8,c9,aM,da,db,dc,dd,de,df,dg,dh int32
var di,dj,dk,dl,dm,dn,do,n,e,V,x,dp,aN,r,aO,i int32
var dq,aP,aQ,y,aR,W,X,dr,ds,aS,z,aT,dt,Y,aU,aV int32
var aW,aX,Z,du,aY,dv,aZ,A,a0,aa,ab,dw,dx,a1,B,a2 int32
var dy,ac,a3,a4,a5,a6,ad,dz,a7,dA,a8,a9,ae,ba,af,ag int32
var dB,bb,C,bc,bd,ah,dC,dD,ai,be,bf,aj,dE,bg,dF,j int32
var dG,dH,g,bh,bi,ak,dI,bj,dJ,dK,bk,dL,bl,dM,dN,dO int32
var bm,dP,dQ,bn,bo,al,dR,bp,dS,dT,bq,br,D,dU,dV,bs int32
var o,f,am,E,dW,bt,s,bu,k,dX,bv,bw,F,bx,an,ao int32
var dY,dZ,by,G,bz,d0,ap,bA,bB,bC,bD,aq,d1,bE,d2,bF int32
var H,bG,ar,as,d3,d4,bH,I,bI,d5,at,bJ,bK,bL,bM,au int32
var d6,bN,d7,bO,bP,av,bQ,aw,ax,d8,bR,J,bS,bT,ay,d9 int32
var ea,az,bU,bV,aA,eb,bW,ec,l,bX,ed,ee,bY,ef,bZ,eg int32
var eh,ei,b0,ej,ek,b1,b2,K,el,em,b3,en,eo,aB,b4,ep int32
var eq,b5,t,L,er,es,b6,et,eu,N,b7,b8,ev,ew,b9,ex int32
var ca,ey,ez,cb,cc,cd,eA,eB,eC,ce,cf,aC,eD,h,cg,eE int32
var eF,ch,eG,ci,eH,cj,ck,O,eI,cl,aD,p,cm,eJ,eK,cn int32
var eL,co,eM,cp,cq,P,eN,cr,aE,q,eO,eP,cs,eQ,eR,ct int32
var eS,cu,eT,eU,eV,eW,eX,Q,u,aF,cv,cw,cx,eY,cy,cz int32
var cA,cB,aG,cC,eZ,cD,e0,e1,R,v,aH,cE,cF,cG,e2,cH int32
var cI,cJ,cK,aI,cL,e3,cM,e4,e5,S,e6,e7,e8,cN,e9,fa int32
var cO,w,fb,cP,fc,fd,fe,cQ,ff,cR,fg,cS,fh,fi,fj,fk int32
var cT,fl,fm,cU,fn,cV,fo,fp,c int32
var T,fq,fr,U,fs,ft,cW,cX,cY,aJ,cZ,fu,c0,c1,c2,c3 int64
var aK,c4,fv,c5,fw int64
aL=0
c6=m.G0
b=c6-80
m.G0=b
*_i32(a,uint32(b)+76)=aL
*_i32(a,uint32(b)+48)=aL
*_i64(a,uint32(b)+40)=0
c7= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=b+76
*_i32(a,uint32(b)+20)=b+36
*_i32(a,uint32(b)+16)=b+52
d= -1
c8=Fn11538(m,c7,9140591,b+16)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8== -1{c=d
goto b
}
aM= *_i32(a,uint32(b)+76)
if aM!=0{goto D
}
E:dc= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b))=dc
dd= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+4)=dd
de=Fn6514(m,l1,l5,l3,l2,8813435,b)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
*_i32(a,uint32(l4))=de
F:c=0
b:m.G0=b+80
return c
a:return 0
m:cT=0
Fn10898(m,cT,2,8656723,cT)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
fm=int32(*_u8(a,uint32(b)+65))
if fm==0{c=d
goto b
}
cU= *_i32(a,uint32(b)+56)
fn= *_i32(a,uint32(cU))
cV=fn-1
*_i32(a,uint32(cU))=cV
if cV!=0{c=d
goto b
}
fo= *_i32(a,uint32(b)+56)
Fn13802(m,fo)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
c=d
goto b
G:dg=Fn13254(m)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
*_i32(a,uint32(b)+64)=775
*_i32(a,uint32(b)+56)=dg
di=Fn6516(m,l1,b+52,b+36)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *_i32(a,uint32(b)+52)
dl= *_i32(a,uint32(b)+36)
Fn11572(m,b+56,dk,dl)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if di!=0{goto H
}
I:if l5!=0{goto J
}
K:dH= *_i32(a,uint32(b)+76)
g= *_i32(a,uint32(dH))
bh=Fn13251(m,g,8421204,2)
a=m.M
if bh==0{goto L
}
ak=bh
M:dI=int32(*_u8(a,uint32(ak)+8))
if dI!=6{goto n
}
if l5!=0{goto N
}
Fn11572(m,b+56,9172949,2)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
bm= *_i32(a,uint32(ak))
dP= *_i32(a,uint32(bm)+16)
Fn11572(m,b+56,bm+20,dP)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
n:bn=Fn13251(m,g,8465871,4)
a=m.M
if bn==0{goto O
}
al=bn
P:dR=int32(*_u8(a,uint32(al)+8))
if dR!=6{goto o
}
bp= *_i32(a,uint32(al))
dS= *_i32(a,uint32(bp)+16)
Fn11572(m,b+56,bp+20,dS)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
o:bq=Fn13251(m,g,8912636,5)
a=m.M
if bq==0{goto Q
}
D=bq
R:dU=int32(*_u8(a,uint32(D)+8))
if dU!=6{goto h
}
if l5==0{goto p
}
dV=int32(*_i16(a,uint32(l5)))
bs= *_i32(a,uint32(D))
o=bs+20
f= *_i32(a,uint32(bs)+16)
am=0
if f<=am{s=am
goto q
}
E=am
S:dW=int32(*_u8(a,uint32(o+E)))
if dW==123{s=E
goto q
}
bt=E+1
if f!=bt{E=bt
goto S
}
T:if f<=0{goto U
}
bw=0
if f!=1{goto V
}
bD=o
aq=bw
W:d1=int32(*_u8(a,uint32(bD)))
bE=8
d2=int32(*_u16(a,uint32((d1^int32(uint32(aq&65280)>>(uint(bE)%32)))<<1)+uint32(_consts[57])))
l=d2^aq<<(uint(bE)%32)
c:if dV==l&16383{goto p
}
bX=0
Fn10898(m,bX,2,9599907,bX)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee=int32(*_u8(a,uint32(b)+65))
if ee==0{c=d
goto b
}
bY= *_i32(a,uint32(b)+56)
ef= *_i32(a,uint32(bY))
bZ=ef-1
*_i32(a,uint32(bY))=bZ
if bZ!=0{c=d
goto b
}
eg= *_i32(a,uint32(b)+56)
Fn13802(m,eg)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
c=d
goto b
D:da= *_i32(a,uint32(aM))
db= *_i32(a,uint32(da)+24)
if db!=0{goto G
}
goto E
H:dn= *_i32(a,uint32(b)+52)
Fn11415(m,dn)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
goto I
J:n= *_i32(a,uint32(b)+52)
e= *_i32(a,uint32(b)+36)
V=0
if e<=V{r=V
goto r
}
x=V
X:dp=int32(*_u8(a,uint32(n+x)))
if dp==123{r=x
goto r
}
aN=x+1
if e!=aN{x=aN
goto X
}
Y:if e<=0{goto Z
}
aQ=0
if e!=1{goto aa
}
aX=n
Z=aQ
ab:du=int32(*_u8(a,uint32(aX)))
aY=8
dv=int32(*_u16(a,uint32((du^int32(uint32(Z&65280)>>(uint(aY)%32)))<<1)+uint32(_consts[57])))
j=dv^Z<<(uint(aY)%32)
d:dG=j&16383
*_u16(a,uint32(l5))=uint16(dG)
goto K
ac:if i<=0{goto ad
}
a8=n+r
a9=0
if i!=1{goto ae
}
bf=a8
aj=a9
af:dE=int32(*_u8(a,uint32(bf)+1))
bg=8
dF=int32(*_u16(a,uint32((dE^int32(uint32(aj&65280)>>(uint(bg)%32)))<<1)+uint32(_consts[57])))
j=dF^aj<<(uint(bg)%32)
goto d
f:if e<=0{goto ag
}
aZ=0
if e!=1{goto ah
}
a6=n
ad=aZ
ai:dz=int32(*_u8(a,uint32(a6)))
a7=8
dA=int32(*_u16(a,uint32((dz^int32(uint32(ad&65280)>>(uint(a7)%32)))<<1)+uint32(_consts[57])))
j=dA^ad<<(uint(a7)%32)
goto d
aj:if r^-1+e==i{goto f
}
if i!=0{goto ac
}
goto f
r:if e==r{goto Y
}
aO=r+1
if e<=aO{goto f
}
i=0
ak:dq=int32(*_u8(a,uint32(i+(n+aO))))
if dq==125{goto aj
}
aP=i+1
if r^-1+e!=aP{i=aP
goto ak
}
goto f
Z:j=0
goto d
aa:y=n
aR=e&2147483646
W=aQ
al:X=1
dr=int32(*_u8(a,uint32(y+X)))
ds=int32(*_u8(a,uint32(y)))
aS=65280
z=8
aT=int32(*_u16(a,uint32((ds^int32(uint32(W&aS)>>(uint(z)%32)))<<(uint(X)%32))+uint32(_consts[57])))
dt=int32(*_u16(a,uint32((dr^int32(uint32((aT^W<<(uint(z)%32))&aS)>>(uint(z)%32)))<<(uint(X)%32))+uint32(_consts[57])))
Y=dt^aT<<(uint(z)%32)
aU=2
aV=y+aU
aW=aR-aU
if aW!=0{y=aV
aR=aW
W=Y
goto al
}
if e&1==0{j=Y
goto d
}
aX=aV
Z=Y
goto ab
ag:j=0
goto d
ah:A=n
a0=e&2147483646
aa=aZ
am:ab=1
dw=int32(*_u8(a,uint32(A+ab)))
dx=int32(*_u8(a,uint32(A)))
a1=65280
B=8
a2=int32(*_u16(a,uint32((dx^int32(uint32(aa&a1)>>(uint(B)%32)))<<(uint(ab)%32))+uint32(_consts[57])))
dy=int32(*_u16(a,uint32((dw^int32(uint32((a2^aa<<(uint(B)%32))&a1)>>(uint(B)%32)))<<(uint(ab)%32))+uint32(_consts[57])))
ac=dy^a2<<(uint(B)%32)
a3=2
a4=A+a3
a5=a0-a3
if a5!=0{A=a4
a0=a5
aa=ac
goto am
}
if e&1==0{j=ac
goto d
}
a6=a4
ad=ac
goto ai
ad:j=0
goto d
ae:ae=a8
ba=i&2147483646
af=a9
an:ag=1
dB=int32(*_u8(a,uint32(ae+ag)))
bb=65280
C=8
bc=int32(*_u16(a,uint32((dB^int32(uint32(af&bb)>>(uint(C)%32)))<<(uint(ag)%32))+uint32(_consts[57])))
bd=2
ah=ae+bd
dC=int32(*_u8(a,uint32(ah)))
dD=int32(*_u16(a,uint32((int32(uint32((bc^af<<(uint(C)%32))&bb)>>(uint(C)%32))^dC)<<(uint(ag)%32))+uint32(_consts[57])))
ai=dD^bc<<(uint(C)%32)
be=ba-bd
if be!=0{ae=ah
ba=be
af=ai
goto an
}
if i&1==0{j=ai
goto d
}
bf=ah
aj=ai
goto af
L:bi=Fn13251(m,g,9172949,2)
a=m.M
if bi==0{goto n
}
ak=bi
goto M
N:bj=0
Fn10898(m,bj,2,8656676,bj)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK=int32(*_u8(a,uint32(b)+65))
if dK==0{c=d
goto b
}
bk= *_i32(a,uint32(b)+56)
dL= *_i32(a,uint32(bk))
bl=dL-1
*_i32(a,uint32(bk))=bl
if bl!=0{c=d
goto b
}
dM= *_i32(a,uint32(b)+56)
Fn13802(m,dM)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
c=d
goto b
O:bo=Fn13251(m,g,9184345,4)
a=m.M
if bo==0{goto o
}
al=bo
goto P
h:b1=Fn13251(m,g,8515688,3)
a=m.M
if b1==0{goto ao
}
K=b1
ap:el=int32(*_u8(a,uint32(K)+8))
switch el-6{case 0:goto aq
case 1:goto ar
default:}
i:cb=Fn13251(m,g,9153394,5)
a=m.M
if cb==0{goto as
}
cd=cb
at:eA=Fn13668(m,cd)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if eA==0{goto s
}
Fn11572(m,b+56,9331889,5)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
s:ce=Fn13251(m,g,8501101,5)
a=m.M
if ce==0{goto au
}
aC=ce
av:eD=int32(*_u8(a,uint32(aC)+8))
if eD!=7{goto e
}
h= *_i32(a,uint32(aC))
T=0
cg=0
eE=int32(*_u8(a,uint32(h)+8))
if eE&4!=0{goto aw
}
ci= *_i32(a,uint32(h)+16)
eH= *_i32(a,uint32(h)+12)
cj= *_i32(a,uint32(ci+(eH|base.I32_wrap_i64(T))<<2))
if cj== -1{aD=cg
goto j
}
ck=cj
ax:O=ck+ci
fr= *_i64(a,uint32(O)+16)
if fr!=T{goto t
}
eI= *_i32(a,uint32(O)+24)
if eI!=0{goto t
}
p=O
u:if p==0{goto e
}
U=1
cm=0
eJ=int32(*_u8(a,uint32(h)+8))
if eJ&4!=0{goto ay
}
co= *_i32(a,uint32(h)+16)
eM= *_i32(a,uint32(h)+12)
cp= *_i32(a,uint32(co+(eM|base.I32_wrap_i64(U))<<2))
if cp== -1{aE=cm
goto k
}
cq=cp
az:P=cq+co
ft= *_i64(a,uint32(P)+16)
if ft!=U{goto v
}
eN= *_i32(a,uint32(P)+24)
if eN!=0{goto v
}
q=P
w:if q==0{goto e
}
eO=int32(*_u8(a,uint32(p)+8))
switch eO-4{case 0,2:goto aA
default:}
aB:cs=0
Fn10898(m,cs,2,8576102,cs)
a=m.M
eQ=m.ExcPending
if eQ!=0{goto a
}
eR=int32(*_u8(a,uint32(b)+65))
if eR==0{c=d
goto b
}
ct= *_i32(a,uint32(b)+56)
eS= *_i32(a,uint32(ct))
cu=eS-1
*_i32(a,uint32(ct))=cu
if cu!=0{c=d
goto b
}
eT= *_i32(a,uint32(b)+56)
Fn13802(m,eT)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
c=d
goto b
Q:br=Fn13251(m,g,9295379,5)
a=m.M
if br==0{goto h
}
D=br
goto R
p:Fn11572(m,b+56,9295379,5)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
b0= *_i32(a,uint32(D))
ej= *_i32(a,uint32(b0)+16)
Fn11572(m,b+56,b0+20,ej)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
*_i32(a,uint32(l6))= -559038242
goto h
aC:if k<=0{goto aD
}
bO=o+s
bP=0
if k!=1{goto aE
}
bV=bO
aA=bP
aF:eb=int32(*_u8(a,uint32(bV)+1))
bW=8
ec=int32(*_u16(a,uint32((eb^int32(uint32(aA&65280)>>(uint(bW)%32)))<<1)+uint32(_consts[57])))
l=ec^aA<<(uint(bW)%32)
goto c
g:if f<=0{goto aG
}
bF=0
if f!=1{goto aH
}
bM=o
au=bF
aI:d6=int32(*_u8(a,uint32(bM)))
bN=8
d7=int32(*_u16(a,uint32((d6^int32(uint32(au&65280)>>(uint(bN)%32)))<<1)+uint32(_consts[57])))
l=d7^au<<(uint(bN)%32)
goto c
aJ:if s^-1+f==k{goto g
}
if k!=0{goto aC
}
goto g
q:if f==s{goto T
}
bu=s+1
if f<=bu{goto g
}
k=0
aK:dX=int32(*_u8(a,uint32(k+(o+bu))))
if dX==125{goto aJ
}
bv=k+1
if s^-1+f!=bv{k=bv
goto aK
}
goto g
U:l=0
goto c
V:F=o
bx=f&2147483646
an=bw
aL:ao=1
dY=int32(*_u8(a,uint32(F+ao)))
dZ=int32(*_u8(a,uint32(F)))
by=65280
G=8
bz=int32(*_u16(a,uint32((dZ^int32(uint32(an&by)>>(uint(G)%32)))<<(uint(ao)%32))+uint32(_consts[57])))
d0=int32(*_u16(a,uint32((dY^int32(uint32((bz^an<<(uint(G)%32))&by)>>(uint(G)%32)))<<(uint(ao)%32))+uint32(_consts[57])))
ap=d0^bz<<(uint(G)%32)
bA=2
bB=F+bA
bC=bx-bA
if bC!=0{F=bB
bx=bC
an=ap
goto aL
}
if f&1==0{l=ap
goto c
}
bD=bB
aq=ap
goto W
aG:l=0
goto c
aH:H=o
bG=f&2147483646
ar=bF
aM:as=1
d3=int32(*_u8(a,uint32(H+as)))
d4=int32(*_u8(a,uint32(H)))
bH=65280
I=8
bI=int32(*_u16(a,uint32((d4^int32(uint32(ar&bH)>>(uint(I)%32)))<<(uint(as)%32))+uint32(_consts[57])))
d5=int32(*_u16(a,uint32((d3^int32(uint32((bI^ar<<(uint(I)%32))&bH)>>(uint(I)%32)))<<(uint(as)%32))+uint32(_consts[57])))
at=d5^bI<<(uint(I)%32)
bJ=2
bK=H+bJ
bL=bG-bJ
if bL!=0{H=bK
bG=bL
ar=at
goto aM
}
if f&1==0{l=at
goto c
}
bM=bK
au=at
goto aI
aD:l=0
goto c
aE:av=bO
bQ=k&2147483646
aw=bP
aN:ax=1
d8=int32(*_u8(a,uint32(av+ax)))
bR=65280
J=8
bS=int32(*_u16(a,uint32((d8^int32(uint32(aw&bR)>>(uint(J)%32)))<<(uint(ax)%32))+uint32(_consts[57])))
bT=2
ay=av+bT
d9=int32(*_u8(a,uint32(ay)))
ea=int32(*_u16(a,uint32((int32(uint32((bS^aw<<(uint(J)%32))&bR)>>(uint(J)%32))^d9)<<(uint(ax)%32))+uint32(_consts[57])))
az=ea^bS<<(uint(J)%32)
bU=bQ-bT
if bU!=0{av=ay
bQ=bU
aw=az
goto aN
}
if k&1==0{l=az
goto c
}
bV=ay
aA=az
goto aF
ao:b2=Fn13251(m,g,9196094,3)
a=m.M
if b2==0{goto i
}
K=b2
goto ap
aO:aB= *_i32(a,uint32(K))
b4= *_i32(a,uint32(aB)+20)
if b4!=0{goto aP
}
aQ:b8=0
Fn10898(m,b8,2,9019497,b8)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ew=int32(*_u8(a,uint32(b)+65))
if ew==0{c=d
goto b
}
b9= *_i32(a,uint32(b)+56)
ex= *_i32(a,uint32(b9))
ca=ex-1
*_i32(a,uint32(b9))=ca
if ca!=0{c=d
goto b
}
ey= *_i32(a,uint32(b)+56)
Fn13802(m,ey)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
c=d
goto b
aq:if l5!=0{goto m
}
Fn11572(m,b+56,9196094,3)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
b3= *_i32(a,uint32(K))
en= *_i32(a,uint32(b3)+16)
Fn11572(m,b+56,b3+20,en)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
goto i
ar:if l5==0{goto aO
}
goto m
aP:ep= *_i32(a,uint32(aB)+8)
eq= *_i32(a,uint32(aB)+16)
b5=b4
t=eq
L=0
aR:er=int32(*_u8(a,uint32(t+8)))
if er!=6{N=L
goto x
}
if t==0{N=L
goto x
}
Fn11572(m,b+56,9196094,3)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
b6= *_i32(a,uint32(t))
et= *_i32(a,uint32(b6)+16)
Fn11572(m,b+56,b6+20,et)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
N=L+1
x:b7=b5-1
if b7!=0{b5=b7
t=32-ep<<2&16+t
L=N
goto aR
}
if N!=0{goto i
}
goto aQ
as:cc=Fn13251(m,g,9331889,5)
a=m.M
if cc==0{goto s
}
cd=cc
goto at
e:S= *_i32(a,uint32(b)+56)
e6= *_i32(a,uint32(S)+24)
e7=Fn37997(m,l2)
a=m.M
Fn6483(m,b+40,e6,l2,e7)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
cN= *_i32(a,uint32(S)+20)
if cN!=0{goto aS
}
aT:ff=int32(*_u8(a,uint32(b)+65))
if ff==0{goto y
}
cR= *_i32(a,uint32(b)+56)
fg= *_i32(a,uint32(cR))
cS=fg-1
*_i32(a,uint32(cR))=cS
if cS!=0{goto y
}
fh= *_i32(a,uint32(b)+56)
Fn13802(m,fh)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
y:fj= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l4))=fj
fk= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l3))=fk
goto F
au:cf=Fn13251(m,g,9193385,5)
a=m.M
if cf==0{goto e
}
aC=cf
goto av
j:p=aD
goto u
aw:fq=int64(*_u32(a,uint32(h)+20))
if uint64(T)<uint64(fq){goto aU
}
aV:p=0
goto u
aU:eF= *_i32(a,uint32(h)+16)
ch=eF+base.I32_wrap_i64(T)<<4
eG=int32(*_u8(a,uint32(ch)+8))
if eG!=0{aD=ch
goto j
}
goto aV
aW:aD=cg
goto j
t:cl= *_i32(a,uint32(O)+12)
if cl!= -1{ck=cl
goto ax
}
goto aW
k:q=aE
goto w
ay:fs=int64(*_u32(a,uint32(h)+20))
if uint64(U)<uint64(fs){goto aX
}
aY:q=0
goto w
aX:eK= *_i32(a,uint32(h)+16)
cn=eK+base.I32_wrap_i64(U)<<4
eL=int32(*_u8(a,uint32(cn)+8))
if eL!=0{aE=cn
goto k
}
goto aY
aZ:aE=cm
goto k
v:cr= *_i32(a,uint32(P)+12)
if cr!= -1{cq=cr
goto az
}
goto aZ
a0:Fn11572(m,b+56,9193385,5)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW=int32(*_u8(a,uint32(p)+8))
if eW==6{goto a1
}
fu= *_i64(a,uint32(p))
c0=fu
a2:e0=int32(*_u8(a,uint32(q)+8))
if e0==6{goto a3
}
fv= *_i64(a,uint32(q))
c5=fv
a4:Fn11565(m,b+56,c0)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
Fn11565(m,b+56,c5)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
goto e
aA:eP=int32(*_u8(a,uint32(q)+8))
switch eP-4{case 0,2:goto a0
default:goto aB
}
a1:eX= *_i32(a,uint32(p))
cW=0
Q=eX+20
z:u=Q+1
aF=int32(*_i8(a,uint32(Q)))
cv=aF&255
if cv==32{Q=u
goto z
}
if 4294967290<uint32(aF-14){Q=u
goto z
}
cw=1
switch cv-43{case 0:cx=cw
goto A
default:case 2:goto a5
}
cy=u-1
cz=aF
cA=cw
a6:cB=cz-48
if uint32(cB)<=9{goto a7
}
aJ=cW
a8:if cA!=0{goto a9
}
cZ=aJ
ba:c0=cZ
goto a2
A:eY=int32(*_i8(a,uint32(u)))
cy=u
cz=eY
cA=cx
goto a6
a5:cx=0
goto A
a7:aG=cy+1
cC=cB
cX=cW
bb:cY=cX*10-base.I64_extend_i32_u(cC)
eZ=int32(*_i8(a,uint32(aG)))
cD=eZ-48
if uint32(cD)<10{aG=aG+1
cC=cD
cX=cY
goto bb
}
aJ=cY
goto a8
a9:cZ=0-aJ
goto ba
a3:e1= *_i32(a,uint32(q))
c1=0
R=e1+20
B:v=R+1
aH=int32(*_i8(a,uint32(R)))
cE=aH&255
if cE==32{R=v
goto B
}
if 4294967290<uint32(aH-14){R=v
goto B
}
cF=1
switch cE-43{case 0:cG=cF
goto C
default:case 2:goto bc
}
cH=v-1
cI=aH
cJ=cF
bd:cK=cI-48
if uint32(cK)<=9{goto be
}
aK=c1
bf:if cJ!=0{goto bg
}
c4=aK
bh:c5=c4
goto a4
C:e2=int32(*_i8(a,uint32(v)))
cH=v
cI=e2
cJ=cG
goto bd
bc:cG=0
goto C
be:aI=cH+1
cL=cK
c2=c1
bi:c3=c2*10-base.I64_extend_i32_u(cL)
e3=int32(*_i8(a,uint32(aI)))
cM=e3-48
if uint32(cM)<10{aI=aI+1
cL=cM
c2=c3
goto bi
}
aK=c3
goto bf
bg:c4=0-aK
goto bh
aS:e9= *_i32(a,uint32(S)+8)
fa= *_i32(a,uint32(S)+16)
cO=cN
w=fa
bj:fb=int32(*_u8(a,uint32(w+8)))
switch fb{case 0:goto l
default:case 6:goto bk
}
fw= *_i64(a,uint32(w))
Fn6521(m,b+40,fw)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
l:cQ=cO-1
if cQ!=0{cO=cQ
w=32-e9<<2&16+w
goto bj
}
goto aT
bk:cP= *_i32(a,uint32(w))
fc= *_i32(a,uint32(cP)+16)
Fn6484(m,b+40,cP+20,fc)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
goto l
goto l
}
func Fn7515(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var R,bR,d,aN,bS,aO,bT,aP,aQ,bU,o,aR,bV,bW,aS,C int32
var bX,bY,aT,c,p,k,b,aU,aV,S,bZ,T,U,D,aW,aX int32
var aY,V,b0,b1,b2,b3,W,b4,aZ,a0,X,a1,a2,Y,a3,b5 int32
var b6,a4,b7,b8,q,b9,a5,ca,a6,cb,a7,a8,r,f,Z,cc int32
var a9,ba,aa,l,ab,cd,ac,ad,ae,bb,ce,bc,s,af,ag,ah int32
var bd,cf,be,t,E,ai,aj,ak,cg,bf,al,F,am,an,bg,ch int32
var bh,u,ci,cj,ao,ap,bi,ck,bj,cl,cm,cn,bk,bl,bm,aq int32
var co,cp,cq,cr,bn,cs,g,bo,ar,ct,h,cu,G,cv,as,cw int32
var bp,cx,bq,cy,cz,cA,cB,cC,br,H,bs,I,J,bt,cD,cE int32
var cF,cG,cH,cI,cJ,bu,bv,cK,cL,cM,bw,at,v,cN,K,cO int32
var au,cP,bx,av,L,aw,ax,by,cQ,bz,w,ay,az,aA,bA,cR int32
var bB,x,bC,cS,cT,cU,cV,bD,bE,y,n,aB,cW,aC,aD,aE int32
var bF,cX,bG,z,N,cY,aF,cZ,bH,aG,O,aH,aI,bI,c0,bJ int32
var A,bK,c1,c2,c3,P,bL,c4,aJ,c5,bM,c6,i int32
var bN,B,aK,e,j,bO,aL,bP,c7,c8,Q,aM,c9,bQ,da,db int64
R=0
bR=m.G0
d=bR-48
m.G0=d
if l1==R{goto H
}
aP=int32(*_u8(a,uint32(l1)+8))
if aP==10{goto I
}
o=l1
aR=aP
J:switch aR&255-4{case 0:goto K
default:case 2:goto L
}
C=Fn13649(m,o)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
if C==0{goto M
}
*_i32(a,uint32(d)+32)=C
bY= *_i32(a,uint32(C)+4)
if bY&64!=0{goto N
}
aT=262
O: *_i32(a,uint32(d)+40)=aT
c=d+32
p=l2
k=C
m:b=l0-72
aU= *_i32(a,uint32(b))
if aU!=0{goto P
}
Q:S=0
Fn13876(m,S,9022258,S)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto b
}
T=S
R:U=l0-56
D=l0-44
aW= *_i32(a,uint32(D))
switch aW{case 0:q=T
goto t
default:case 2:aZ=p
a0=0
X=T
a1=1
goto u
case 3:goto S
}
a2= *_i32(a,uint32(b))
if a2!=0{goto T
}
U:a3=0
Fn13876(m,a3,9022258,a3)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
V: *_i32(a,uint32(l4)+8)=1
a:if c!=d+32{i=l4
goto c
}
c4=int32(*_u8(a,uint32(d)+41))
if c4==0{i=l4
goto c
}
aJ= *_i32(a,uint32(d)+32)
c5= *_i32(a,uint32(aJ))
bM=c5-1
*_i32(a,uint32(aJ))=bM
if bM!=0{i=l4
goto c
}
Fn11415(m,aJ)
a=m.M
c6=m.ExcPending
if c6!=0{goto b
}
i=l4
c:m.G0=d+48
return i
H:aN=0
bS= *_i32(a,uint32(l0-44))
if bS!=3{c=aN
p=aN
k=R
goto m
}
aO=0
Fn13876(m,aO,8887810,aO)
a=m.M
bT=m.ExcPending
if bT==0{i=28089048
goto c
}
b:return 0
K:bW= *_i32(a,uint32(l0-44))
if bW==3{goto W
}
aS=0
X:c=o
p=aS
k=R
goto m
L:bV= *_i32(a,uint32(o))
c=o
p=l2
k=bV
goto m
I:aQ= *_i32(a,uint32(l1))
bU=int32(*_u8(a,uint32(aQ)+16))
o=aQ+8
aR=bU
goto J
W:aS=l2
goto X
M:i=28089048
goto c
N:aT=6
goto O
P:aV= *_i32(a,uint32(aU))
if aV!=0{T=aV
goto R
}
goto Q
v:if a8==1{goto Y
}
cl= *_i32(a,uint32(b))
if cl==0{goto Z
}
aa:if c!=0{goto ab
}
ac: *_i64(a,uint32(d)+24)=0
bk= *_i32(a,uint32(D))
if bk==2{goto ad
}
g=f
bo=bk
ae:if bo==0{goto af
}
if c==0{goto ag
}
B= *_i64(a,uint32(c))
ar=d+24
aK=0
ct= *_i32(a,uint32(b)+28)
if ct!=0{goto ah
}
if B!=0{I=0
goto n
}
if ar!=0{bs=g
bP=aK
goto w
}
I=g
n:J=I
x:if J!=0{bu=J
goto y
}
if 2<=uint32(l3-1){goto a
}
if c==0{goto o
}
c7= *_i64(a,uint32(c))
c8= *_i64(a,uint32(d)+24)
Q=c7
aM=c8
bt=1
ai:if base.B2i32(Q<=aM)&base.B2i32(0<=Q)==0{goto aj
}
ak:if bt==0{goto a
}
c9= *_i64(a,uint32(c))
if 0<=c9{goto o
}
goto a
al:b9= *_i32(a,uint32(q)+44)
if c!=0{goto p
}
a5= *_i32(a,uint32(q)+20)
if a5==0{goto p
}
ca= *_i32(a,uint32(a5)+4)
if ca!=9{goto p
}
a6=0
Fn13876(m,a6,8887810,a6)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
i=28089048
goto c
t:if q!=0{goto al
}
goto V
u: *_i32(a,uint32(l4)+8)=1
if X!=0{a8=aZ
r=a0
f=X
Z=a1
goto v
}
goto a
S:aX= *_i32(a,uint32(b))
if aX!=0{goto am
}
an:V=0
Fn13876(m,V,9022258,V)
a=m.M
b0=m.ExcPending
if b0!=0{goto b
}
W=V
ao:b4= *_i32(a,uint32(U))
aZ=1
a0=W
X=W
a1=base.B2i32(b4==0)
goto u
ap:b1= *_i32(a,uint32(aY)+44)
b2=Fn7461(m,b,b1,0)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
W=b2
goto ao
am:aY= *_i32(a,uint32(aX))
if aY!=0{goto ap
}
goto an
aq:if aW==1{goto ar
}
a4=Y
as:b7=Fn7461(m,b,a4,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto b
}
q=b7
goto t
T:Y= *_i32(a,uint32(a2))
if Y!=0{goto aq
}
goto U
ar:b6= *_i32(a,uint32(Y)+12)
a4=b6
goto as
p:a7=1
*_i32(a,uint32(l4)+8)=a7
a8=p
r=b9
f=q
Z=a7
goto v
at:cV= *_i32(a,uint32(D))
if cV!=3{goto a
}
if r==0{goto a
}
bD=l0-48
bE=l0-52
y=r
n=0
au:bQ=base.I64_extend_i32_s(n)
da= *_i64(a,uint32(c))
if da<bQ{goto a
}
if Z==0{goto av
}
aw:N= *_i32(a,uint32(y)+36)
cY= *_i32(a,uint32(bD))
aF= *_i32(a,uint32(bE))
if aF==0{goto ax
}
if N==0{P=n
goto q
}
ay:if cY!=0{goto az
}
bH=8
aA:aG= *_i32(a,uint32(N+bH))
if aF!=0{goto aB
}
O=0
aC:if aG==O{goto aD
}
if aG==0{goto aE
}
if O==0{goto aF
}
aH=aG
aI=O
aG:bI=int32(*_u8(a,uint32(aH)))
c0=int32(*_u8(a,uint32(aI)))
if bI!=c0{goto aH
}
bJ=1
if bI!=0{aH=aH+bJ
aI=aI+bJ
goto aG
}
A=1
e:if A==0{P=n
goto q
}
z:db= *_i64(a,uint32(c))
if bQ==db{goto aI
}
P=n+1
q:bL= *_i32(a,uint32(y)+24)
if bL!=0{y=bL
n=P
goto au
}
goto a
Y:cc=int32(*_u8(a,uint32(c)+8))
if cc==4{goto at
}
if r==0{goto a
}
a9=l0-48
ba=l0-52
aa=k+20
l=r
aJ:if Z==0{goto aK
}
aL:af= *_i32(a,uint32(l)+8)
if af==aa{goto aM
}
if af==0{goto aN
}
if aa==0{goto aO
}
ag=af
ah=aa
aP:bd=int32(*_u8(a,uint32(ag)))
cf=int32(*_u8(a,uint32(ah)))
if bd!=cf{goto aQ
}
be=1
if bd!=0{ag=ag+be
ah=ah+be
goto aP
}
t=1
f:if t==0{goto g
}
E= *_i32(a,uint32(l)+36)
ai= *_i32(a,uint32(a9))
aj= *_i32(a,uint32(ba))
if aj==0{goto aR
}
if E==0{goto g
}
aS:if ai!=0{goto aT
}
bf=8
aU:al= *_i32(a,uint32(E+bf))
if aj!=0{goto aV
}
F=0
aW:if al==F{goto aX
}
if al==0{goto aY
}
if F==0{goto aZ
}
am=al
an=F
a0:bg=int32(*_u8(a,uint32(am)))
ch=int32(*_u8(a,uint32(an)))
if bg!=ch{goto a1
}
bh=1
if bg!=0{am=am+bh
an=an+bh
goto a0
}
u=1
h:if u==0{goto g
}
ci= *_i32(a,uint32(a9))
cj= *_i32(a,uint32(ba))
ao=ci
ap=cj
A:bi=0
Fn7466(m,b,l,l4,bi,bi,ap,ao)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
goto a
g:bj= *_i32(a,uint32(l)+24)
if bj!=0{l=bj
goto aJ
}
goto a
aK:ab= *_i32(a,uint32(l)+8)
cd= *_i32(a,uint32(U))
ac=cd+20
if ab==ac{goto a2
}
if ab==0{goto a3
}
if ac==0{goto a4
}
ad=ab
ae=ac
a5:bb=int32(*_u8(a,uint32(ad)))
ce=int32(*_u8(a,uint32(ae)))
if bb!=ce{goto a6
}
bc=1
if bb!=0{ad=ad+bc
ae=ae+bc
goto a5
}
s=1
i:if s==0{goto g
}
goto aL
a2:s=1
goto i
a3:s=0
goto i
a4:s=0
goto i
a6:s=0
goto i
aM:t=1
goto f
aN:t=0
goto f
aO:t=0
goto f
aQ:t=0
goto f
aR:ak=0
if E==ak{ao=ai
ap=ak
goto A
}
cg= *_i32(a,uint32(E)+12)
if cg!=0{goto aS
}
ao=ai
ap=ak
goto A
aT:bf=12
goto aU
aV:F=aj+20
goto aW
aX:u=1
goto h
aY:u=0
goto h
aZ:u=0
goto h
a1:u=0
goto h
Z:Fn443(m,b,f,0)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
goto aa
a7:if l3!=3{goto B
}
bw= *_i32(a,uint32(f)+12)
if bw==0{goto a
}
at=k+20
v=bw
a8:cN= *_i32(a,uint32(v)+4)
if cN!=1{goto r
}
K= *_i32(a,uint32(v)+36)
cO= *_i32(a,uint32(l0-48))
au= *_i32(a,uint32(l0-52))
if au==0{goto a9
}
if K==0{goto r
}
ba:if cO!=0{goto bb
}
bx=8
bc:av= *_i32(a,uint32(K+bx))
if au!=0{goto bd
}
L=0
be:if av==L{goto bf
}
if av==0{goto bg
}
if L==0{goto bh
}
aw=av
ax=L
bi:by=int32(*_u8(a,uint32(aw)))
cQ=int32(*_u8(a,uint32(ax)))
if by!=cQ{goto bj
}
bz=1
if by!=0{aw=aw+bz
ax=ax+bz
goto bi
}
w=1
j:if w==0{goto r
}
C:ay= *_i32(a,uint32(v)+8)
if ay==at{goto bk
}
if ay==0{goto bl
}
if at==0{goto bm
}
az=ay
aA=at
bn:bA=int32(*_u8(a,uint32(az)))
cR=int32(*_u8(a,uint32(aA)))
if bA!=cR{goto bo
}
bB=1
if bA!=0{az=az+bB
aA=aA+bB
goto bn
}
x=1
k:if x!=0{goto B
}
r:bC= *_i32(a,uint32(v)+24)
if bC!=0{v=bC
goto a8
}
goto a
ab:cn=int32(*_u8(a,uint32(c)+8))
if cn!=4{goto a7
}
goto ac
y:bv=0
cK= *_i32(a,uint32(l0-52))
cL= *_i32(a,uint32(l0-48))
Fn7466(m,b,bu,l4,bv,bv,cK,cL)
a=m.M
cM=m.ExcPending
if cM!=0{goto b
}
goto a
o:cF= *_i32(a,uint32(f)+20)
cG= *_i32(a,uint32(f)+36)
cH= *_i32(a,uint32(f)+8)
cI=Fn15383(m,cF,cG,cH,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto b
}
bu=cI
goto y
ag:if 2<=uint32(l3-1){goto a
}
goto o
ad:bl= *_i32(a,uint32(b))
if bl!=0{goto bp
}
bq:aq=0
Fn13876(m,aq,9022258,aq)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
bn=aq
br:cs= *_i32(a,uint32(D))
g=bn
bo=cs
goto ae
bs:cp= *_i32(a,uint32(bm)+12)
cq=Fn7461(m,b,cp,0)
a=m.M
cr=m.ExcPending
if cr!=0{goto b
}
bn=cq
goto br
bp:bm= *_i32(a,uint32(bl))
if bm!=0{goto bs
}
goto bq
af:if c==0{J=g
goto x
}
bN= *_i64(a,uint32(c))
if bN==0{J=g
goto x
}
if 2<=uint32(l3-1){goto a
}
Q=bN
aM=0
bt=0
goto ai
w: *_i64(a,uint32(ar))=bP
I=bs
goto n
s:if ar==0{I=H
goto n
}
bs=H
bP=aL
goto w
D:aL=bO
H=0
goto s
bt:h=g
e=aK
bu:if B<0{goto E
}
if e<=B{goto E
}
aL=e
H=h
goto s
ah:if g!=0{goto bt
}
bO=aK
goto D
bv:bO=j
goto D
E:cu= *_i32(a,uint32(h)+4)
if cu!=1{j=e
goto d
}
G= *_i32(a,uint32(h)+36)
cv= *_i32(a,uint32(b)+24)
as= *_i32(a,uint32(b)+20)
if as==0{goto bw
}
if G==0{j=e
goto d
}
bx:if cv!=0{goto by
}
bp=8
bz:cx= *_i32(a,uint32(G+bp))
if as!=0{goto bA
}
bq=0
bB:cy=Fn15581(m,cx,bq)
a=m.M
if cy==0{j=e
goto d
}
F:cz= *_i32(a,uint32(b)+28)
switch cz-1{case 0:goto bC
case 1:goto G
default:j=e
}
d:br= *_i32(a,uint32(h)+24)
if br!=0{h=br
e=j
goto bu
}
goto bv
bw:if G==0{goto F
}
cw= *_i32(a,uint32(G)+12)
if cw!=0{goto bx
}
goto F
by:bp=12
goto bz
bA:bq=as+20
goto bB
G:if B==e{goto bD
}
j=e+1
goto d
bC:cA= *_i32(a,uint32(h)+8)
cB= *_i32(a,uint32(b)+16)
cC=Fn15581(m,cA,cB+20)
a=m.M
if cC==0{j=e
goto d
}
goto G
bD:aL=B
H=h
goto s
aj:cD= *_i32(a,uint32(f)+8)
*_i64(a,uint32(d+16))=aM
*_i64(a,uint32(d)+8)=Q
*_i32(a,uint32(d))=cD
Fn10898(m,0,2,8457450,d)
a=m.M
cE=m.ExcPending
if cE!=0{goto b
}
goto ak
B:cS= *_i32(a,uint32(l0-52))
cT= *_i32(a,uint32(l0-48))
Fn7466(m,b,f,l4,1,k,cS,cT)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
goto a
a9:if K==0{goto C
}
cP= *_i32(a,uint32(K)+12)
if cP!=0{goto ba
}
goto C
bb:bx=12
goto bc
bd:L=au+20
goto be
bf:w=1
goto j
bg:w=0
goto j
bh:w=0
goto j
bj:w=0
goto j
bk:x=1
goto k
bl:x=0
goto k
bm:x=0
goto k
bo:x=0
goto k
av:aB= *_i32(a,uint32(y)+8)
cW= *_i32(a,uint32(U))
aC=cW+20
if aB==aC{goto bE
}
if aB==0{goto bF
}
if aC==0{goto bG
}
aD=aB
aE=aC
bH:bF=int32(*_u8(a,uint32(aD)))
cX=int32(*_u8(a,uint32(aE)))
if bF!=cX{goto bI
}
bG=1
if bF!=0{aD=aD+bG
aE=aE+bG
goto bH
}
z=1
l:if z==0{P=n
goto q
}
goto aw
bE:z=1
goto l
bF:z=0
goto l
bG:z=0
goto l
bI:z=0
goto l
ax:if N==0{goto z
}
cZ= *_i32(a,uint32(N)+12)
if cZ!=0{goto ay
}
goto z
az:bH=12
goto aA
aB:O=aF+20
goto aC
aD:A=1
goto e
aE:A=0
goto e
aF:A=0
goto e
aH:A=0
goto e
aI:bK=0
c1= *_i32(a,uint32(bE))
c2= *_i32(a,uint32(bD))
Fn7466(m,b,y,l4,bK,bK,c1,c2)
a=m.M
c3=m.ExcPending
if c3!=0{goto b
}
goto a
goto a
}
func Fn8971(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var bU,d,bV,aH,aI,aJ,v,aK,C,S,aL,bW,T,U,aM,aN int32
var aO,D,aP,V,w,bX,E,aQ,W,i,aR,aS,aT,bY,X,bZ int32
var Y,b0,Z,b1,b2,b3,aU,x,aV,b4,aW,aa,b5,b6,b7,aX int32
var b8,aY,aZ,b9,ab,ca,a0,c,f,cb,cc,cd,y,ce,cf,j int32
var cg,a1,a2,a3,a4,ch,ci,ac,a5,cj,b,g,h,z,a6,ad int32
var a7,ck,a8,cl,a9,ba,ae,bb,bc,F,bd,be,bf,e,bg,bh int32
var af,k,ag,l,ah,cm,cn,ai,bi,bj,bk,G,H,co,cp,cq int32
var bl,bm,cr,cs,bn,ct,cu,cv,aj,cw,cx,cy,A,ak,bo,cz int32
var cA,al,cB,cC,cD,bp,am,an,bq,cE,cF,cG,br,bs,ao,n int32
var ap,o,aq,cH,cI,ar,bt,bu,bv,I,J,cJ,cK,cL,cM,K int32
var cN,bw,bx,as,p,at,q,au,cO,cP,av,by,bz,bA,L,N int32
var cQ,cR,cS,cT,cU,bB,cV,bC,cW,aw,cX,bD,bE,ax,r,ay int32
var s,az,cY,cZ,aA,bF,bG,bH,O,P,c0,c1,c2,bI,bJ,aB int32
var t,aC,u,aD,c3,c4,aE,bK,bL,bM,Q,R,c5,c6,c7,bN int32
var bO,c8,c9,bP,da,db,dc,aF,dd,de,bQ,df,bR,dg,bS,dh int32
var di,dj,dk,dl,bT,dm,aG,dn,B int32
var do int64
_,_,_=b1,b6,dj
bU=m.G0
d=bU-32
m.G0=d
if l5==0{goto d
}
bV=int32(*_u8(a,uint32(l5)))
switch bV-10{case 0,3:goto d
default:}
aH= *_i32(a,uint32(l6))
aI=l5+aH
aJ=aI-1
if 0<aH{goto u
}
S=aJ
aL=aI
v:bW=int32(*_u8(a,uint32(S)))
T=S
U=bW
aM=aL
w:aN=U&255
if base.B2i32(aN!=32)&base.B2i32(aN!=9)!=0{w=aM
goto e
}
aO=T-1
if uint32(aO)<uint32(l5){w=T
goto e
}
D=aO
x:aP=int32(*_u8(a,uint32(D)))
if base.B2i32(aP!=32)&base.B2i32(aP!=9)!=0{goto y
}
V=D-1
if uint32(l5)<=uint32(V){D=V
goto x
}
w=V+1
e:bX=0
*_u8(a,uint32(w))=uint8(bX)
E=w-l5
*_i32(a,uint32(l6))=E
aQ=U&255
if base.B2i32(aQ!=32)&base.B2i32(aQ!=9)!=0{goto l
}
if E!=0{goto l
}
B=1
c:m.G0=d+32
return B
d:ab= *_i32(a,uint32(l4))
if ab!=0{goto z
}
cj= *(*int32)(unsafe.Add(a,_consts[58]))
b=cj
m:g=b+20
h= *_i32(a,uint32(b)+16)
z=Fn37982(m,g,58,h)
a=m.M
if z!=0{goto A
}
dl=1
*_u8(a,uint32(l9)+8)=uint8(dl)
bT=0
Fn11194(m,l0,l2,l3,62,9603215,bT)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
aG=bT
n:Fn11415(m,b)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
B=aG
goto c
B:T=v
U=aK
aM=v+1
goto w
u:v=aJ
C:aK=int32(*_u8(a,uint32(v)))
switch aK-10{case 0,3:goto D
default:goto B
}
E:S=C
aL=C+1
goto v
D:C=v-1
if uint32(l5)<=uint32(C){v=C
goto C
}
goto E
y:w=D+1
goto e
l:W=int32(*_u8(a,uint32(l5)))
if base.B2i32(W!=32)&base.B2i32(W!=9)!=0{goto d
}
i=0
aR=W
F:aS=aR&255
if base.B2i32(aS!=32)&base.B2i32(aS!=9)==0{goto G
}
X= *_i32(a,uint32(l4))
if X==0{goto H
}
bZ= *_i32(a,uint32(X)+16)
Y=bZ+1
b0= *_i32(a,uint32(l4)+4)
if uint32(Y)<uint32(b0){aU=X
x=Y
goto I
}
Z=Y
J:b1=Fn13743(m,l4,Z,0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(l4))
aU=b3
x=Z
I:aV=E-i
b4=32
*_u8(a,uint32(aU+x+19))=uint8(b4)
aW= *_i32(a,uint32(l4))
*_i32(a,uint32(aW)+16)=x
aa=x+E-i
b5= *_i32(a,uint32(l4)+4)
if uint32(b5)<=uint32(aa){goto K
}
aY=aW
aZ=x
L:if aV!=0{goto M
}
N:b9= *_i32(a,uint32(l4))
*_i32(a,uint32(b9)+16)=aa
B=1
goto c
G:aT=1
bY=int32(*_u8(a,uint32(l5+i+aT)))
i=i+aT
aR=bY
goto F
H:Z=1
goto J
a:return 0
K:b6=Fn13743(m,l4,aa,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aX= *_i32(a,uint32(l4))
b8= *_i32(a,uint32(aX)+16)
aY=aX
aZ=b8
goto L
M:base.MemoryCopy(m,aY+aZ+20,l5+i,aV)
goto N
z:ca= *_i32(a,uint32(ab)+16)
a0=0
*_u8(a,uint32(ab+ca)+20)=uint8(a0)
c= *_i32(a,uint32(l4))
if c!=0{goto O
}
a5=a0
P: *_i32(a,uint32(l4))=0
b=a5
goto m
O:f= *_i32(a,uint32(c)+16)
cb= *_i32(a,uint32(l4)+4)
if uint32(cb)<=uint32(f){goto Q
}
cc=int32(*_u8(a,uint32(c)+4))
if cc&64!=0{goto o
}
cd= *_i32(a,uint32(c))
if cd!=1{goto o
}
y=Fn11467(m,c,1,f,24)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
*_i64(a,uint32(y)+8)=0
*_i32(a,uint32(y)+16)=f
cf= *_i32(a,uint32(y)+4)
*_i32(a,uint32(y)+4)=cf& -513
ac=y
p: *_i32(a,uint32(l4)+4)=f
a5=ac
goto P
Q: *_i32(a,uint32(l4))=0
b=c
goto m
o:j=Fn11462(m,(f+28)&-8)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(j)+16)=f
*_i64(a,uint32(j))=94489280513
*_i64(a,uint32(j)+8)=0
a1= *_i32(a,uint32(c)+16)
if uint32(f)<uint32(a1){goto R
}
a2=a1
S:a3=a2+1
if a3!=0{goto T
}
U:ch=int32(*_u8(a,uint32(c)+4))
if ch&64!=0{ac=j
goto p
}
ci= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ci-1
ac=j
goto p
R:a2=f
goto S
T:a4=20
base.MemoryCopy(m,j+a4,c+a4,a3)
goto U
A:a6=b+21
if uint32(a6)<uint32(z){goto V
}
W:ba=1
ae=z+ba
if uint32(h+g-ba)<=uint32(ae){e=ae
goto q
}
bb=h+b
bc=bb-z+18
F=ae
X:bd=int32(*_u8(a,uint32(F)))
if base.B2i32(bd!=32)&base.B2i32(bd!=9)!=0{e=F
goto q
}
be=1
bf=bc-be
if bf!=0{bc=bf
F=F+be
goto X
}
e=bb+19
q:if uint32(h)<9{goto b
}
bg=9361371
bh=int32(*_u8(a,uint32(g)))
if bh!=0{goto Y
}
bk=bg
Z:G=bk
H=0
f:co=Fn37838(m,H)
a=m.M
cp=int32(*_u8(a,uint32(G)))
cq=Fn37838(m,cp)
a=m.M
if co-cq==0{goto aa
}
if uint32(h)<13{goto b
}
br=9361748
bs=int32(*_u8(a,uint32(g)))
if bs!=0{goto ab
}
bv=br
ac:I=bv
J=0
g:cJ=Fn37838(m,J)
a=m.M
cK=int32(*_u8(a,uint32(I)))
cL=Fn37838(m,cK)
a=m.M
if cJ-cL==0{goto ad
}
if uint32(h)<15{goto b
}
bw=9361542
bx=int32(*_u8(a,uint32(g)))
if bx!=0{goto ae
}
bA=bw
af:L=bA
N=0
h:cQ=Fn37838(m,N)
a=m.M
cR=int32(*_u8(a,uint32(L)))
cS=Fn37838(m,cR)
a=m.M
if cQ-cS==0{goto ag
}
if uint32(h)<18{goto b
}
bD=9361576
bE=int32(*_u8(a,uint32(g)))
if bE!=0{goto ah
}
bH=bD
ai:O=bH
P=0
i:c0=Fn37838(m,P)
a=m.M
c1=int32(*_u8(a,uint32(O)))
c2=Fn37838(m,c1)
a=m.M
if c0-c2!=0{goto b
}
bI=9067260
bJ=int32(*_u8(a,uint32(e)))
if bJ!=0{goto aj
}
bM=bI
ak:Q=bM
R=0
j:c5=Fn37838(m,R)
a=m.M
c6=int32(*_u8(a,uint32(Q)))
c7=Fn37838(m,c6)
a=m.M
if c5-c7|l3&512!=0{goto b
}
if l2==0{goto r
}
bN=8688729
bO=8983387
c8= *_i32(a,uint32(l2)+8)
c9=Fn37997(m,bN)
a=m.M
bP=Fn13251(m,c8,bN,c9)
a=m.M
if bP==0{goto al
}
da= *_i32(a,uint32(bP))
db=Fn37997(m,bO)
a=m.M
dc=Fn13251(m,da,bO,db)
a=m.M
aF=dc
am:if aF==0{goto r
}
dd=Fn13668(m,aF)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd==0{goto b
}
r:bQ= *_i32(a,uint32(l9))
if bQ!=0{goto an
}
s:bR=0
dg=int32(*_u16(a,uint32(l1)+80))
bS=Fn11126(m,8807162,bR,dg&1)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
*_i32(a,uint32(l9))=bS
if bS!=0{aG=bR
goto n
}
b: *_i32(a,uint32(d)+24)=262
*_i32(a,uint32(d)+16)=b
di= *_i32(a,uint32(l8))
dj=Fn13301(m,di,d+16)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
B=0
goto c
V:ad=a6
ao:a7=int32(*_u8(a,uint32(ad)))
if base.B2i32(a7!=32)&base.B2i32(a7!=9)==0{goto ap
}
a9=ad+1
if a9!=z{ad=a9
goto ao
}
goto W
ap:ck=1
*_u8(a,uint32(l9)+8)=uint8(ck)
a8=0
Fn11194(m,l0,l2,l3,62,9603271,a8)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aG=a8
goto n
Y:af=b+21
k=bg
ag=8
l=bh
aq:ah=int32(*_u8(a,uint32(k)))
if ah==0{G=k
H=l
goto f
}
if ag==0{G=k
H=l
goto f
}
if l!=ah{goto ar
}
as:ai=1
bi=k+ai
bj=int32(*_u8(a,uint32(af)))
if bj!=0{af=af+ai
k=bi
ag=ag-ai
l=bj
goto aq
}
bk=bi
goto Z
ar:cm=Fn37838(m,l)
a=m.M
cn=Fn37838(m,ah)
a=m.M
if cm!=cn{G=k
H=l
goto f
}
goto as
aa:if l2==0{goto t
}
bl=8688729
bm=8734415
cr= *_i32(a,uint32(l2)+8)
cs=Fn37997(m,bl)
a=m.M
bn=Fn13251(m,cr,bl,cs)
a=m.M
if bn==0{goto at
}
ct= *_i32(a,uint32(bn))
cu=Fn37997(m,bm)
a=m.M
cv=Fn13251(m,ct,bm,cu)
a=m.M
aj=cv
au:if aj==0{goto t
}
cw=Fn13668(m,aj)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
*_u8(a,uint32(l9)+9)=uint8(cw)
k:A=Fn37997(m,e)
a=m.M
if uint32(A)<=8182{goto av
}
cE=1
*_u8(a,uint32(l9)+8)=uint8(cE)
*_i32(a,uint32(d))=8182
Fn11194(m,l0,l2,l3,62,8583503,d)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Fn11415(m,b)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
B=0
goto c
t:if l7&-4==300{goto k
}
if uint32(l7-307)<2{goto k
}
cy=0
*_u8(a,uint32(l9)+9)=uint8(cy)
goto k
at:aj=0
goto au
av:ak= *_i32(a,uint32(l9)+12)
if ak==0{goto aw
}
al=A+1
cB= *_i32(a,uint32(l9)+16)
if uint32(A)<uint32(cB){an=al
bq=ak
goto ax
}
cC=Fn11463(m,ak,al)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
bp=al
am=cC
ay: *_i32(a,uint32(l9)+12)=am
an=bp
bq=am
ax: *_i32(a,uint32(l9)+16)=A
if an==0{goto b
}
base.MemoryCopy(m,bq,e,an)
goto b
aw:bo=A+1
cz=Fn11462(m,bo)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
bp=bo
am=cz
goto ay
ab:ao=b+21
n=br
ap=12
o=bs
az:aq=int32(*_u8(a,uint32(n)))
if aq==0{I=n
J=o
goto g
}
if ap==0{I=n
J=o
goto g
}
if o!=aq{goto aA
}
aB:ar=1
bt=n+ar
bu=int32(*_u8(a,uint32(ao)))
if bu!=0{ao=ao+ar
n=bt
ap=ap-ar
o=bu
goto az
}
bv=bt
goto ac
aA:cH=Fn37838(m,o)
a=m.M
cI=Fn37838(m,aq)
a=m.M
if cH!=cI{I=n
J=o
goto g
}
goto aB
ad:if l2==0{goto b
}
cM= *_i32(a,uint32(l2))
if cM==0{goto b
}
K=0
Fn11210(m,l2,4,K,e,K,K,K)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
goto b
ae:as=b+21
p=bw
at=14
q=bx
aC:au=int32(*_u8(a,uint32(p)))
if au==0{L=p
N=q
goto h
}
if at==0{L=p
N=q
goto h
}
if q!=au{goto aD
}
aE:av=1
by=p+av
bz=int32(*_u8(a,uint32(as)))
if bz!=0{as=as+av
p=by
at=at-av
q=bz
goto aC
}
bA=by
goto af
aD:cO=Fn37838(m,q)
a=m.M
cP=Fn37838(m,au)
a=m.M
if cO!=cP{L=p
N=q
goto h
}
goto aE
ag:cT=int32(*_u8(a,uint32(e)))
if 9<uint32((cT-48)&255){goto b
}
*_i32(a,uint32(d)+16)=0
do=Fn37978(m,e,d+16,10)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
bB= *_i32(a,uint32(d)+16)
if bB==0{goto b
}
cV=int32(*_u8(a,uint32(bB)))
if cV!=0{goto b
}
bC=base.I32_wrap_i64(do)
*_i32(a,uint32(l9)+4)=bC
if l2==0{goto b
}
cW= *_i32(a,uint32(l2))
if cW==0{goto b
}
aw=0
Fn11210(m,l2,5,aw,g,aw,aw,bC)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
goto b
ah:ax=b+21
r=bD
ay=17
s=bE
aF:az=int32(*_u8(a,uint32(r)))
if az==0{O=r
P=s
goto i
}
if ay==0{O=r
P=s
goto i
}
if s!=az{goto aG
}
aH:aA=1
bF=r+aA
bG=int32(*_u8(a,uint32(ax)))
if bG!=0{ax=ax+aA
r=bF
ay=ay-aA
s=bG
goto aF
}
bH=bF
goto ai
aG:cY=Fn37838(m,s)
a=m.M
cZ=Fn37838(m,az)
a=m.M
if cY!=cZ{O=r
P=s
goto i
}
goto aH
aj:aB=e+1
t=bI
aC=6
u=bJ
aI:aD=int32(*_u8(a,uint32(t)))
if aD==0{Q=t
R=u
goto j
}
if aC==0{Q=t
R=u
goto j
}
if u!=aD{goto aJ
}
aK:aE=1
bK=t+aE
bL=int32(*_u8(a,uint32(aB)))
if bL!=0{aB=aB+aE
t=bK
aC=aC-aE
u=bL
goto aI
}
bM=bK
goto ak
aJ:c3=Fn37838(m,u)
a=m.M
c4=Fn37838(m,aD)
a=m.M
if c3!=c4{Q=t
R=u
goto j
}
goto aK
al:aF=0
goto am
an:Fn11129(m,bQ)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto s
goto s
}
func Fn10227(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var am,b,an,ao,ap,aq,ar,c,as,at,B,C,n,au,av,D int32
var aw,o,ax,ay,E,az,f,g,aA,F,aB,h,aC,G,aD,aE int32
var H,I,w,p,aF,aG,d,aH,aI,J,K,q,aJ,aK,L,N int32
var aL,aM,O,aN,aO,P,aP,aQ,aR,aS,aT,Q,aU,aV,R,aW int32
var aX,S,aY,aZ,a0,T,a1,r,a2,a3,x,a4,a5,y,a6,a7 int32
var z,a8,a9,U,ba,V,bb,bc,bd,be,bf,W,bg,bh,bi,bj int32
var s,bk,bl,X,bm,i,j,bn,Y,bo,k,bp,bq,br,bs,bt int32
var bu,bv,bw,bx,Z,A,t,by,bz,e,bA,bB,aa,ab,u,bC int32
var bD,ac,ad,bE,bF,ae,bG,bH,af,bI,bJ,bK,bL,bM,ag,bN int32
var bO,ah,bP,bQ,ai,bR,bS,bT,bU,bV,bW,bX,v,bY,l,bZ int32
var b0,b1,b2,b3,b4,aj,b5,b6,b7,b8,ak,b9,ca,cb,al,cc int32
var cd,ce int64
_,_,_=aQ,bJ,bV
am=m.G0
b=am-80
m.G0=b
if l0==0{goto b
}
an= *(*int32)(unsafe.Add(a,_consts[1]))
if an!=0{goto b
}
ao= *(*int32)(unsafe.Add(a,_consts[2]))
if ao!=0{goto b
}
ap= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(l0)+248)=ap+1
aq=Fn37997(m,l1)
a=m.M
ar= *_i32(a,uint32(l0)+4)
c=Fn10228(m,l1,aq,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=int32(*_u8(a,uint32(l0)+280))
if at==1{goto p
}
q:aw= *_i32(a,uint32(l0)+12)
if aw!=0{goto r
}
s:be=int32(*_u8(a,uint32(l0)+224))
if be==0{goto c
}
bf= *(*int32)(unsafe.Add(a,_consts[1]))
if bf!=0{goto c
}
W= *_i32(a,uint32(l0)+248)
if W<=255{goto t
}
if W!=256{goto c
}
ak=0
Fn10898(m,ak,2,9040622,ak)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
c:ca=int32(*_u8(a,uint32(c)+4))
if ca&64!=0{goto b
}
cb= *_i32(a,uint32(c))
al=cb-1
*_i32(a,uint32(c))=al
if al!=0{goto b
}
Fn11415(m,c)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
b:m.G0=b+80
return
a:return
p:B=c+20
C= *_i32(a,uint32(c)+16)
if C!=0{goto u
}
v:goto q
u:n=B
w:au=int32(*_u8(a,uint32(n)))
av=int32(*_u8(a,uint32(au)+uint32(_consts[59])))
*_u8(a,uint32(n))=uint8(av)
D=n+1
if uint32(D)<uint32(B+C){n=D
goto w
}
goto v
r: *_i32(a,uint32(b)+40)=776
*_i32(a,uint32(b)+32)=l0+288
o= *_i32(a,uint32(l0)+252)
if o==0{goto x
}
E= *_i32(a,uint32(c)+16)
if uint32(E)<=uint32(o){goto y
}
f=E-o
g=Fn11462(m,(f+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
F=g+20
if f!=0{goto z
}
A:aB=0
*_u8(a,uint32(f+F))=uint8(aB)
h=g
d: *_i32(a,uint32(b)+48)=h
aC= *_i32(a,uint32(h)+4)
if aC&64!=0{goto B
}
G=262
C: *_i32(a,uint32(b)+56)=G
aD=Fn13254(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+72)=775
*_i32(a,uint32(b)+64)=aD
H=b- -64
if l2==0{goto e
}
I= *_i32(a,uint32(l2))
if I==0{goto e
}
w=I
p=l2+8
D:aF=Fn37997(m,w)
a=m.M
aG= *_i32(a,uint32(l0)+4)
d=Fn10228(m,w,aF,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*_u8(a,uint32(l0)+280))
if aI==1{goto E
}
F:N= *_i32(a,uint32(p-4))
aL=Fn37997(m,N)
a=m.M
aM= *_i32(a,uint32(l0)+4)
O=Fn10228(m,N,aL,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+16)=O
aO= *_i32(a,uint32(O)+4)
if aO&64!=0{goto G
}
P=262
H: *_i32(a,uint32(b)+24)=P
aP= *_i32(a,uint32(b)+64)
aQ=Fn13286(m,aP,d,b+16)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=int32(*_u8(a,uint32(d)+4))
if aS&64!=0{goto g
}
aT= *_i32(a,uint32(d))
Q=aT-1
*_i32(a,uint32(d))=Q
if Q!=0{goto g
}
Fn11415(m,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
g:aV= *(*int32)(unsafe.Add(a,_consts[2]))
if aV==0{goto I
}
aW=int32(*_u8(a,uint32(c)+4))
if aW&64!=0{goto h
}
aX= *_i32(a,uint32(c))
S=aX-1
*_i32(a,uint32(c))=S
if S!=0{goto h
}
Fn11415(m,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
h:Fn13803(m,b+48)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn13803(m,H)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
x:ax=int32(*_u8(a,uint32(c)+4))
if ax&64!=0{h=c
goto d
}
ay= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ay+1
h=c
goto d
y:az= *(*int32)(unsafe.Add(a,_consts[58]))
h=az
goto d
z:base.MemoryCopy(m,F,o+c+20,f)
goto A
B:G=6
goto C
e:T= *_i32(a,uint32(l0)+12)
a1=int32(*_u8(a,uint32(T)+6))
if a1&4==0{y=T
goto i
}
r=Fn11446(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l0)+12)
base.MemoryCopy(m,r,a3,int32(156))
x= *_i32(a,uint32(r)+8)
a4=int32(*_u8(a,uint32(x)+4))
if a4&64!=0{y=r
goto i
}
a5= *_i32(a,uint32(x))
*_i32(a,uint32(x))=a5+1
y=r
i:a6= *_i32(a,uint32(l0)+24)
a7= *_i32(a,uint32(l0)+20)
z=0
Fn12023(m,y,a6,a7,z,3,b+32,z,z)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=int32(*_u8(a,uint32(b)+57))
if a9==0{goto j
}
U= *_i32(a,uint32(b)+48)
ba= *_i32(a,uint32(U))
V=ba-1
*_i32(a,uint32(U))=V
if V!=0{goto j
}
bb= *_i32(a,uint32(b)+48)
Fn11415(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
j:Fn13803(m,H)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto s
E:J=d+20
K= *_i32(a,uint32(d)+16)
if K!=0{goto J
}
K:goto F
J:q=J
L:aJ=int32(*_u8(a,uint32(q)))
aK=int32(*_u8(a,uint32(aJ)+uint32(_consts[59])))
*_u8(a,uint32(q))=uint8(aK)
L=q+1
if uint32(L)<uint32(J+K){q=L
goto L
}
goto K
G:P=6
goto H
I:R= *_i32(a,uint32(p))
if R==0{goto e
}
w=R
p=p+8
goto D
t:bg=Fn13254(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=bg
bi=Fn13254(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=bi
s= *_i32(a,uint32(l0)+252)
if s==0{goto M
}
X= *_i32(a,uint32(c)+16)
if uint32(X)<=uint32(s){goto N
}
i=X-s
j=Fn11462(m,(i+28)&-8)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
Y=j+20
if i!=0{goto O
}
P:bo=0
*_u8(a,uint32(i+Y))=uint8(bo)
k=j
f:Fn10229(m,l0,k)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn11554(m,b+32,8862253,3,k)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn11555(m,b+32,8922776,4,8762152)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
cd=int64(*_i32(a,uint32(l0)+248))
Fn11550(m,b+32,8798479,5,cd)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=int32(*_u8(a,uint32(c)+4))
if bt&64==0{goto Q
}
R:bv=1
*_u8(a,uint32(l0)+276)=uint8(bv)
bw= *_i32(a,uint32(l0)+272)
bx= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(bw+bx<<2-4))=c
if l2==0{goto k
}
Z= *_i32(a,uint32(l2))
if Z==0{goto k
}
A=Z
t=l2+8
S:by=Fn37997(m,A)
a=m.M
bz= *_i32(a,uint32(l0)+4)
e=Fn10228(m,A,by,bz)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=int32(*_u8(a,uint32(l0)+280))
if bB==1{goto T
}
U:ad= *_i32(a,uint32(t-4))
bE=Fn37997(m,ad)
a=m.M
bF= *_i32(a,uint32(l0)+4)
ae=Fn10228(m,ad,bE,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(b))=ae
bH= *_i32(a,uint32(ae)+4)
if bH&64!=0{goto V
}
af=262
W: *_i32(a,uint32(b)+8)=af
bI= *_i32(a,uint32(b)+16)
bJ=Fn13286(m,bI,e,b)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=int32(*_u8(a,uint32(e)+4))
if bL&64!=0{goto l
}
bM= *_i32(a,uint32(e))
ag=bM-1
*_i32(a,uint32(e))=ag
if ag!=0{goto l
}
Fn11415(m,e)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
l:bO= *(*int32)(unsafe.Add(a,_consts[2]))
if bO==0{goto X
}
bP=int32(*_u8(a,uint32(c)+4))
if bP&64!=0{goto m
}
bQ= *_i32(a,uint32(c))
ai=bQ-1
*_i32(a,uint32(c))=ai
if ai!=0{goto m
}
Fn11415(m,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
m:Fn13803(m,b+32)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn13803(m,b+16)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto b
M:bk=int32(*_u8(a,uint32(c)+4))
if bk&64!=0{k=c
goto f
}
bl= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bl+1
k=c
goto f
N:bm= *(*int32)(unsafe.Add(a,_consts[58]))
k=bm
goto f
O:base.MemoryCopy(m,Y,s+c+20,i)
goto P
Q:bu= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bu+1
goto R
n:v= *_i32(a,uint32(l0)+216)
bY=int32(*_u8(a,uint32(v)+16))
if bY==7{goto Y
}
Fn13803(m,b+32)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto c
k:Fn13803(m,b+16)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto n
Z:bU= *_i32(a,uint32(b)+32)
bV=Fn13291(m,bU,8585601,10,b+16)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto n
T:aa=e+20
ab= *_i32(a,uint32(e)+16)
if ab!=0{goto aa
}
ab:goto U
aa:u=aa
ac:bC=int32(*_u8(a,uint32(u)))
bD=int32(*_u8(a,uint32(bC)+uint32(_consts[59])))
*_u8(a,uint32(u))=uint8(bD)
ac=u+1
if uint32(ac)<uint32(aa+ab){u=ac
goto ac
}
goto ab
V:af=6
goto W
X:ah= *_i32(a,uint32(t))
if ah==0{goto Z
}
A=ah
t=t+8
goto S
Y:l= *_i32(a,uint32(v)+8)
bZ= *_i32(a,uint32(l))
if uint32(bZ)<2{goto o
}
b0=Fn13279(m,l)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(v)+16)=775
*_i32(a,uint32(v)+8)=b0
b2=int32(*_u8(a,uint32(l)+4))
if b2&64!=0{goto o
}
b3= *_i32(a,uint32(l))
*_i32(a,uint32(l))=b3-1
o:b4= *_i32(a,uint32(l0)+216)
aj= *_i32(a,uint32(b4)+8)
b5=Fn13301(m,aj,b+32)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5!=0{goto ad
}
Fn13803(m,b+32)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto c
ad:ce= *_i64(a,uint32(aj)+40)
*_i64(a,uint32(l0)+264)=ce-1
goto c
}
func Fn10848(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,aH,aI,aJ,b,aK,aL,U,H,I,J,aM,V,aN,K,W int32
var X,Y,t,u,p,Z,j,aO,aP,aQ,aR,aa,ab,ac,v,ad int32
var k,q,L,aS,ae,w,aT,af,ag,ah,r,ai,aU,l,N,aj int32
var ak,x,al,aV,c,y,aW,am,aX,s,z,an,aY,ao,aZ,A int32
var ap,B,aq,O,ar,P,d,as,at,au,av,a0,a1,a2,a3,a4 int32
var a5,Q,aw,C,ax,ay,az,a6,e,n,aA,a7,D,a8,f,h int32
var a9,ba,bb,bc,bd,be,E,aB,R,g,bf,bg,bh,bi,bj,bk int32
var F,aC,bl,G,aD,aE,i,bm,bn,bo,bp,bq,br,aF,bs,bt int32
var aG,bu,bv,bw,bx,o int32
var S,by,bz int64
T=0
aH=m.G0
aI=m.G4
if aH-aI<65536{goto n
}
aJ=m.G0
b=aJ-5440
m.G0=b
aK= *_i32(a,uint32(l0)+788)
aL= *_i32(a,uint32(l0)+4)
U= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l0)+136)
I=b+32|4
J=int32(*_u8(a,uint32(l1)+42))
if J==0{goto o
}
K=I
p:W=252
X= *_i32(a,uint32(l1)+12)
Y=Fn37997(m,X)
a=m.M
if uint32(W)<=uint32(Y){goto q
}
t=Y
r:if t!=0{goto s
}
t:u=0
p=K+t
*_u8(a,uint32(p))=uint8(u)
Z= *_i32(a,uint32(l1)+16)
if Z!=0{goto u
}
aa=0
*_u8(a,uint32(p)+1)=uint8(aa)
*_i32(a,uint32(l1)+20)=aa
ab=b+32
ac=p+2
if uint32(ac-ab)<=5397{k=ac
q=ab
goto d
}
o=u
b:m.G0=b+5440
return o
n:base.Wasm_trap_unreachable()
for{}
a:bm=int32(*_u8(a,uint32(l1)+42))
if bm==1{goto v
}
bs= *_i32(a,uint32(U)+8)
bt= *_i32(a,uint32(bs)+52)
aG=m.T0[bt].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,U,aL,b+32,i-b-36,aK,H)
a=m.M
bu=m.ExcPending
if bu!=0{goto c
}
if aG!=0{o=aG
goto b
}
bv= *_i32(a,uint32(l0)+704)
bw= *_i32(a,uint32(bv)+4)
m.T0[bw].(func(*base.Module,int32,int32))(m,l0+700,6)
a=m.M
bx=m.ExcPending
if bx!=0{goto c
}
o=0
goto b
o:S=0
*_i64(a,uint32(b)+45)=S
*_i64(a,uint32(b)+53)=S
*_i64(a,uint32(b)+60)=S
by= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+36)=by
aM=int32(*_u8(a,uint32(l1)+40))
*_u8(a,uint32(b)+44)=uint8(aM)
V=b+68
aN=int32(*_u8(a,uint32(l1)+41))
if aN!=1{i=V
goto a
}
K=V
goto p
q:t=W
goto r
s:base.MemoryCopy(m,K,X,t)
goto t
d:L= *_i32(a,uint32(l1)+48)
if L==0{goto w
}
ae=1024
if uint32(ae)<=uint32(L){goto x
}
w=L
y:if w!=0{goto z
}
A:af=k+w
ag=0
*_u8(a,uint32(af))=uint8(ag)
ah=af+1
if J==ag{l=ah
goto e
}
r=ah
B:ai=int32(*_u8(a,uint32(l1)+40))
if ai==0{l=r
goto e
}
aU=0
*_u8(a,uint32(r)+1)=uint8(aU)
*_u8(a,uint32(r))=uint8(ai)
l=r+2
e:N= *_i32(a,uint32(l1)+28)
if N!=0{goto C
}
c=l
D:y= *_i32(a,uint32(l1)+44)
if y==0{i=c
goto a
}
aW= *_i32(a,uint32(y)+24)
if aW==0{i=c
goto a
}
am= *_i32(a,uint32(y)+20)
if am==0{goto E
}
aX= *_i32(a,uint32(y)+16)
s=aX
z=T
an=am<<5
F:aY=int32(*_u8(a,uint32(s+8)))
if aY==0{d=z
goto i
}
ao= *_i32(a,uint32(s+24))
if ao==0{d=z
goto i
}
aZ= *_i32(a,uint32(s))
A= *_i32(a,uint32(aZ)+16)
ap=1
B= *_i32(a,uint32(ao)+16)
if uint32(B)<251{O=ap
goto j
}
if uint32(B)<65536{O=3
goto j
}
if uint32(B)<16777216{goto G
}
aq=9
H:O=aq
j:if uint32(A)<251{P=ap
goto k
}
if uint32(A)<65536{P=3
goto k
}
if uint32(A)<16777216{goto I
}
ar=9
J:P=ar
k:d=A+z+B+O+P
i:as=32
at=an-as
if at!=0{s=s+as
z=d
an=at
goto F
}
if uint32(d)<251{Q=d
goto l
}
if uint32(d)<16777216{goto K
}
au=9
L:if uint32(d)<65536{goto M
}
av=au
N:if 5398<=uint32(c-q+d+av){i=c
goto a
}
if uint32(d)<=65535{goto O
}
if uint32(d)<=16777215{goto P
}
*_i64(a,uint32(c)+1)=base.I64_extend_i32_u(d)
a5=254
*_u8(a,uint32(c))=uint8(a5)
C=9
f:ax=c+C
ay= *_i32(a,uint32(l1)+44)
az= *_i32(a,uint32(ay)+20)
if az==0{i=ax
goto a
}
a6= *_i32(a,uint32(ay)+16)
e=ax
n=a6
aA=az<<5
Q:a7=int32(*_u8(a,uint32(n+8)))
if a7==0{G=e
goto m
}
D= *_i32(a,uint32(n+24))
if D==0{G=e
goto m
}
a8= *_i32(a,uint32(n))
f= *_i32(a,uint32(a8)+16)
h= *_i32(a,uint32(D)+16)
if uint32(h)<=250{goto R
}
if uint32(h)<=65535{goto S
}
if uint32(h)<=16777215{goto T
}
*_i64(a,uint32(e)+1)=base.I64_extend_i32_u(h)
be=254
*_u8(a,uint32(e))=uint8(be)
E=9
g:aB=E+e
R= *_i32(a,uint32(D)+16)
if R!=0{goto U
}
V:g=aB+R
if uint32(f)<=250{goto W
}
if uint32(f)<=65535{goto X
}
if uint32(f)<=16777215{goto Y
}
*_i64(a,uint32(g)+1)=base.I64_extend_i32_u(f)
bk=254
*_u8(a,uint32(g))=uint8(bk)
F=9
h:aC=g+F
if f!=0{goto Z
}
aa:G=aC+f
m:aD=32
aE=aA-aD
if aE!=0{e=G
n=n+aD
aA=aE
goto Q
}
i=G
goto a
ab: *_u8(a,uint32(p)+1)=uint8(j)
v=p+2
if 5397<uint32(v-(b+32)+j){o=u
goto b
}
ad=b+32
if j==0{k=v
q=ad
goto d
}
if j!=0{goto ac
}
ad:k=v+j
q=ad
goto d
u:j= *_i32(a,uint32(l1)+20)
if uint32(j)<256{goto ab
}
aO= *_i32(a,uint32(H)+556)
aP= *_i32(a,uint32(aO)+4)
m.T0[aP].(func(*base.Module,int32,int32,int32,int32))(m,H,2000,9431854,8797453)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto c
}
*_i32(a,uint32(b)+16)=8797453
Fn10898(m,0,2,8635152,b+16)
a=m.M
aR=m.ExcPending
if aR==0{o=u
goto b
}
c:return 0
ac:base.MemoryCopy(m,v,Z,j)
goto ad
w:if J==0{l=k
goto e
}
aS=0
*_u8(a,uint32(k))=uint8(aS)
r=k+1
goto B
x:w=ae
goto y
z:aT= *_i32(a,uint32(l1)+24)
base.MemoryCopy(m,k,aT,w)
goto A
C:aj=Fn37997(m,N)
a=m.M
ak=q-l+5396
if uint32(aj)<uint32(ak){goto ae
}
x=ak
af:if x!=0{goto ag
}
ah:al=l+x
aV=0
*_u8(a,uint32(al))=uint8(aV)
c=al+1
goto D
ae:x=aj
goto af
ag:base.MemoryCopy(m,l,N,x)
goto ah
l:aw=1
if 5397<uint32(c-q+Q+aw){i=c
goto a
}
*_u8(a,uint32(c))=uint8(Q)
C=aw
goto f
E:Q=T
goto l
G:aq=4
goto H
I:ar=4
goto J
K:au=4
goto L
M:av=3
goto N
O: *_u8(a,uint32(c)+1)=uint8(d)
a0=252
*_u8(a,uint32(c))=uint8(a0)
a1=int32(uint32(d)>>8)
*_u8(a,uint32(c)+2)=uint8(a1)
C=3
goto f
P: *_u8(a,uint32(c)+1)=uint8(d)
a2=253
*_u8(a,uint32(c))=uint8(a2)
a3=int32(uint32(d)>>16)
*_u8(a,uint32(c)+3)=uint8(a3)
a4=int32(uint32(d)>>8)
*_u8(a,uint32(c)+2)=uint8(a4)
C=4
goto f
R: *_u8(a,uint32(e))=uint8(h)
E=1
goto g
S: *_u8(a,uint32(e)+1)=uint8(h)
a9=252
*_u8(a,uint32(e))=uint8(a9)
ba=int32(uint32(h)>>8)
*_u8(a,uint32(e)+2)=uint8(ba)
E=3
goto g
T: *_u8(a,uint32(e)+1)=uint8(h)
bb=253
*_u8(a,uint32(e))=uint8(bb)
bc=int32(uint32(h)>>16)
*_u8(a,uint32(e)+3)=uint8(bc)
bd=int32(uint32(h)>>8)
*_u8(a,uint32(e)+2)=uint8(bd)
E=4
goto g
U:base.MemoryCopy(m,aB,D+20,R)
goto V
W: *_u8(a,uint32(g))=uint8(f)
F=1
goto h
X: *_u8(a,uint32(g)+1)=uint8(f)
bf=252
*_u8(a,uint32(g))=uint8(bf)
bg=int32(uint32(f)>>8)
*_u8(a,uint32(g)+2)=uint8(bg)
F=3
goto h
Y: *_u8(a,uint32(g)+1)=uint8(f)
bh=253
*_u8(a,uint32(g))=uint8(bh)
bi=int32(uint32(f)>>16)
*_u8(a,uint32(g)+3)=uint8(bi)
bj=int32(uint32(f)>>8)
*_u8(a,uint32(g)+2)=uint8(bj)
F=4
goto h
Z:bl= *_i32(a,uint32(n))
base.MemoryCopy(m,aC,bl+20,f)
goto aa
v: *_i32(a,uint32(b)+24)=I
*_i32(a,uint32(b)+28)=i-I
bn=int32(*_u8(a,uint32(l1)+43))
bo= *_i32(a,uint32(l0)+860)
bp= *_i32(a,uint32(bo)+36)
bz= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=bz
bq=m.T0[bp].(func(*base.Module,int32,int32,int32)int32)(m,l0,b+8,bn)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
if bq!=0{goto ai
}
aF=i-b-36
aj:o=aF
goto b
ai:aF=0
goto aj
}
func Fn10882(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Q,aG,aH,aI,b,aJ,C,R,D,aa,aK,aL,aM,aN,aO,ab int32
var aP,ac,aQ,aR,aS,e,E,aT,d,ad,f,ae,F,af,ag,aU int32
var l,n,o,aV,aW,aX,aY,h,i,ah,ai,aZ,p,q,aj,a0 int32
var r,ak,a1,s,al,G,a2,a3,am,H,a4,t,u,a5,an,a6 int32
var a7,a8,ao,a9,ba,v,w,bb,ap,bc,bd,j,I,be,aq,S int32
var ar,T,U,bf,as,bg,g,k,at,au,J,V,av,aw,W,ax int32
var ay,az,bh,X,aA,K,Y,L,aB,N,bi,bj,Z,O,bk,bl int32
var x,bm,bn,bo,aC,bp,bq,y,z,br,aD,bs,aE,P,bt,A int32
var B,bu,aF,bv,bw,c int32
_=aT
Q=0
aG=m.G0
aH=m.G4
if aG-aH<65536{goto p
}
aI=m.G0
b=aI-4256
m.G0=b
if l0==0{c=Q
goto a
}
aJ=Fn37997(m,l0)
a=m.M
if aJ!=l1{c=Q
goto a
}
C=Q
q:R=l0+C
D=int32(*_u8(a,uint32(R)))
if base.B2i32(uint32(D-48)<10)|base.B2i32(uint32(D|32-97)<26)==0{goto r
}
s:C=C+1
goto q
p:base.Wasm_trap_unreachable()
for{}
a:m.G0=b+4256
return c
t:if D!=58{goto g
}
if C<2{goto g
}
aK=int32(*_u8(a,uint32(R+1)))
if aK!=47{goto g
}
aL=int32(*_u8(a,uint32(R+2)))
if aL!=47{goto g
}
aM=Fn11236(m,l0,b+156,128)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if aM==27830676{goto u
}
v:c=0
goto a
j:goto t
r:aa=D-43
if 3<uint32(aa){goto j
}
if aa==1{goto j
}
goto s
g:ac=int32(*_u8(a,uint32(l0)))
if ac!=46{goto k
}
aQ=int32(*_u8(a,uint32(l0)+1))
switch aQ-46{case 0:goto w
case 1:goto c
default:}
k:if l2==0{goto c
}
if ac==47{goto c
}
aS=int32(*_u8(a,uint32(l2)))
if aS==0{goto c
}
e=l1+1
E=4094
aT=base.B2i32(uint32(E)<uint32(l1))
d=l2
x:ad=int32(*_u8(a,uint32(d)))
if ad==0{goto d
}
f=0
ae=ad
y:F=ae&255
if base.B2i32(uint32(F-48)<10)|base.B2i32(uint32(F|32-97)<26)==0{goto z
}
A:ag=1
aU=int32(*_u8(a,uint32(d+f+ag)))
f=f+ag
ae=aU
goto y
b:return 0
u:aO= *_i32(a,uint32(b)+156)
ab=Fn10883(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
if ab!=0{c=ab
goto a
}
goto v
c:aE=0
P=Fn13814(m,l0,aE)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
if P==0{c=aE
goto a
}
A=Fn37997(m,P)
a=m.M
B=Fn11462(m,(A+28)&-8)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
*_i32(a,uint32(B)+16)=A
*_i64(a,uint32(B)+8)=0
*_i64(a,uint32(B))=94489280513
aF=B+20
if A!=0{goto B
}
C:bv=0
*_u8(a,uint32(A+aF))=uint8(bv)
Fn11415(m,P)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
c=B
goto a
w:aR=int32(*_u8(a,uint32(l0)+2))
if aR==47{goto c
}
goto k
D:I=0
be= *(*int32)(unsafe.Add(a,_consts[60]))
if base.B2i32(be!=I)==0{c=I
goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[61]))
if aq!=0{g=aq
goto i
}
S=0
ar= *(*int32)(unsafe.Add(a,_consts[60]))
if ar==S{g=S
goto i
}
T=ar
E:U= *_i32(a,uint32(T)+12)
if U!=0{goto F
}
G:as= *_i32(a,uint32(T)+32)
if as!=0{T=as
goto E
}
g=S
i:if g==0{c=I
goto a
}
k= *_i32(a,uint32(g)+16)
if k==0{c=I
goto a
}
at=1
au=k-at
J=0
V=g+19
av= -2-l1
aw=b+160|at
H:W=1
ax=av+W
ay=J+W
az=aw-W
bh=int32(*_u8(a,uint32(V+k)))
if bh==47{goto I
}
if J!=au{J=ay
V=V-1
av=ax
aw=az
goto H
}
I:X=0
if 4093<uint32(l1){c=X
goto a
}
if J==au{c=X
goto a
}
if 4095<uint32(k-ax){c=X
goto a
}
aA=k-ay+1
if aA!=0{goto J
}
K:if e!=0{goto L
}
M: *_i32(a,uint32(b)+156)=b+160
K=0
N:Y=b+160+K
L=int32(*_u8(a,uint32(Y)))
if base.B2i32(uint32(L-48)<10)|base.B2i32(uint32(L|32-97)<26)==0{goto O
}
P:K=K+1
goto N
d:goto D
Q:l=d+f
n=1
if F!=58{h=n
i=l
goto e
}
if f<2{h=n
i=l
goto e
}
o=d+f
aV=int32(*_u8(a,uint32(o+1)))
if aV!=47{h=n
i=l
goto e
}
aW=int32(*_u8(a,uint32(o+2)))
if aW!=47{h=n
i=l
goto e
}
aX=int32(*_u8(a,uint32(o-1)))
if aX!=46{goto l
}
if f!=2{goto l
}
aY=int32(*_u8(a,uint32(o-2)))
if aY==46{h=n
i=l
goto e
}
l:h=0
i=o+3
e:ah=58
ai=Fn37989(m,i,ah)
a=m.M
aZ=int32(*_u8(a,uint32(ai)))
if aZ==ah{goto R
}
p=0
S:if p!=0{goto T
}
r=Fn37997(m,d)
a=m.M
if uint32(E)<uint32(l1){goto d
}
if 4096<uint32(r){goto d
}
if 4094<uint32(r+e){goto d
}
if r!=0{goto U
}
V:ak=b+160+r
a1=47
*_u8(a,uint32(ak))=uint8(a1)
if e!=0{goto W
}
X:s=0
Y:al=b+160
*_i32(a,uint32(b)+156)=al
if h!=0{goto Z
}
G=Fn11236(m,b+160,b+156,128)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
if G==0{j=s
goto f
}
if G!=27830676{goto aa
}
a3= *_i32(a,uint32(b)+156)
am=a3
ab:H=Fn13814(m,am,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if H==0{j=s
goto f
}
t=Fn37997(m,H)
a=m.M
u=Fn11462(m,(t+28)&-8)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
*_i32(a,uint32(u)+16)=t
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
an=u+20
if t!=0{goto ac
}
ad:a6=0
*_u8(a,uint32(t+an))=uint8(a6)
Fn11415(m,H)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
c=u
goto a
m:goto Q
z:af=F-43
if 3<uint32(af){goto m
}
if af==1{goto m
}
goto A
f:if j!=0{d=j
goto x
}
goto d
R:p=ai
goto S
T:if uint32(E)<uint32(l1){goto n
}
q=p-d
if 4096<q{goto n
}
if 4294963199<uint32(q+(l1-E)){goto ae
}
n:j=p+1
goto f
ae:if q!=0{goto af
}
ag:aj=b+160+q
a0=47
*_u8(a,uint32(aj))=uint8(a0)
if e!=0{goto ah
}
ai:s=p+1
goto Y
af:base.MemoryCopy(m,b+160,d,q)
goto ag
ah:base.MemoryCopy(m,aj+1,l0,e)
goto ai
U:base.MemoryCopy(m,b+160,d,r)
goto V
W:base.MemoryCopy(m,ak+1,l0,e)
goto X
aa:a8= *_i32(a,uint32(G))
ao= *_i32(a,uint32(a8)+12)
if ao==0{j=s
goto f
}
a9=m.T0[ao].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,G,b+160,2,b+8,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
if a9==0{goto aj
}
bd= *(*int32)(unsafe.Add(a,_consts[1]))
if bd==0{j=s
goto f
}
c=0
goto a
Z:am=al
goto ab
ac:base.MemoryCopy(m,an,H,t)
goto ad
aj:v=Fn37997(m,b+160)
a=m.M
w=Fn11462(m,(v+28)&-8)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
*_i32(a,uint32(w)+16)=v
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
ap=w+20
if v!=0{goto ak
}
al:bc=0
*_u8(a,uint32(ap+v))=uint8(bc)
c=w
goto a
ak:base.MemoryCopy(m,ap,b+160,v)
goto al
am:bg= *_i32(a,uint32(U)+104)
g=bg
goto i
F:bf=int32(*_u8(a,uint32(U)))
if bf!=1{goto am
}
goto G
J:base.MemoryCopy(m,b+160,g+20,aA)
goto K
L:base.MemoryCopy(m,az+k,l0,e)
goto M
an:N=b+160
if L!=58{x=N
goto h
}
if K<2{x=N
goto h
}
bi=int32(*_u8(a,uint32(Y+1)))
if bi!=47{x=N
goto h
}
bj=int32(*_u8(a,uint32(Y+2)))
if bj!=47{x=N
goto h
}
Z=0
O=Fn11236(m,b+160,b+156,128)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if O==0{c=Z
goto a
}
if O!=27830676{goto ao
}
bl= *_i32(a,uint32(b)+156)
x=bl
h:bm=Fn10883(m,x)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
c=bm
goto a
o:goto an
O:aB=L-43
if 3<uint32(aB){goto o
}
if aB==1{goto o
}
goto P
ao:bo= *_i32(a,uint32(O))
aC= *_i32(a,uint32(bo)+12)
if aC==0{c=Z
goto a
}
bp=m.T0[aC].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,O,b+160,2,b+8,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
if bp!=0{c=Z
goto a
}
y=Fn37997(m,b+160)
a=m.M
z=Fn11462(m,(y+28)&-8)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
*_i32(a,uint32(z)+16)=y
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
aD=z+20
if y!=0{goto ap
}
aq:bs=0
*_u8(a,uint32(aD+y))=uint8(bs)
c=z
goto a
ap:base.MemoryCopy(m,aD,b+160,y)
goto aq
B:base.MemoryCopy(m,aF,P,A)
goto C
}
func Fn12473(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a2,a3,a4,j,b,c,a5,C,a6,D,a7,a8,P,E,a9,ba int32
var q,bb,Q,r,bc,R,bd,be,bf,S,bg,bh,T,bi,bj,bk int32
var U,V,W,k,bl,s,t,i,bm,bn,X,bo,bp,Y,F,Z int32
var bq,aa,ab,ac,ad,f,ae,af,u,ag,ah,ai,aj,G,ak,al int32
var am,an,H,ao,ap,aq,l,ar,as,at,br,au,I,av,aw,J int32
var bs,bt,ax,v,bu,K,bv,w,bw,bx,ay,by,az,bz,aA,bA int32
var bB,L,bC,x,bD,bE,aB,bF,aC,bG,aD,bH,bI,bJ,y,aE int32
var bK,bL,bM,bN,bO,n,N,bP,z,bQ,bR,aF,bS,aG,bT,aH int32
var bU,bV,aI,bW,aJ,bX,bY,bZ,aK,b0,b1,b2,aL,b3,b4,A int32
var aM,o,aN,b5,aO,b6,aP,b7,b8,aQ,b9,ca,cb,cc,cd,g int32
var ce,aR,cf,aS,cg,aT,ch,aU,aV,ci,d,h,cj,p,ck,aW int32
var cl,cm,cn,co,cp,e,aX,cq,aY,aZ,cr,cs,a0,ct,cu,cv int32
var cw,cx,O,cy,a1,B int32
var cz,cA,cB,cC int64
_,_,_,_=b1,cp,cr,cu
a2=m.G0
a3=m.G4
if a2-a3<65536{goto q
}
a4=m.G0
j=a4-16
m.G0=j
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0))=l1
a5= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=a5
C= *_i32(a,uint32(c)+4)
a6=int32(*_u8(a,uint32(l1)+27))
if a6!=0{goto r
}
D=536870912
s:if C&(D|2048)==0{goto k
}
if C&2048!=0{goto t
}
P=C
u:E= *(*int32)(unsafe.Add(a,_consts[1]))
if P&D==0{q=E
goto l
}
if E!=0{q=E
goto l
}
Fn12069(m,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *(*int32)(unsafe.Add(a,_consts[1]))
q=ba
l:if q==0{goto k
}
bb=int32(*_u8(a,uint32(b)+26))
if bb&64==0{goto c
}
Q= *_i32(a,uint32(b)+12)
r=Q-48
bc= *_i32(a,uint32(r))
R=bc-1
*_i32(a,uint32(r))=R
if R==0{goto v
}
be= *_i32(a,uint32(Q-44))
if be&-1008!=0{goto c
}
Fn13207(m,r)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
c:S=int32(*_u8(a,uint32(l1)+27))
if S&6!=0{goto w
}
T=S
x:if T&255!=0{A=q
goto m
}
*_i32(a,uint32(j)+8)=0
A=j
m:aM= *_i32(a,uint32(b)+28)
if aM!=0{goto y
}
z:b9=int32(*_u8(a,uint32(b)+27))
if b9&8!=0{goto A
}
B:cc=int32(*_u8(a,uint32(l1)+27))
if cc!=0{d=l0
h=l1
goto b
}
cd=int32(*_u8(a,uint32(A)+9))
if cd==0{d=l0
h=l1
goto b
}
g= *_i32(a,uint32(A))
ce= *_i32(a,uint32(g))
aR=ce-1
*_i32(a,uint32(g))=aR
if aR==0{goto C
}
aS= *_i32(a,uint32(g)+4)
if aS==26{goto D
}
aU=g
aV=aS
E:if aV&-1008!=0{d=l0
h=l1
goto b
}
Fn13207(m,aU)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
d=l0
h=l1
b:cj=int32(*_u8(a,uint32(b)+26))
if cj&32==0{goto d
}
p= *_i32(a,uint32(b)+16)
ck= *_i32(a,uint32(p))
aW=ck-1
*_i32(a,uint32(p))=aW
if aW==0{goto F
}
cm= *_i32(a,uint32(p)+4)
if cm&-1008!=0{goto d
}
Fn13207(m,p)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
d:co=int32(*_u8(a,uint32(b)+26))
if co&4!=0{goto G
}
*(*int32)(unsafe.Add(a,_consts[62]))=b
e:cx= *(*int32)(unsafe.Add(a,_consts[1]))
if cx!=0{goto H
}
B=h+28
f:m.G0=j+16
return B
q:base.Wasm_trap_unreachable()
for{}
k:bi=int32(*_u8(a,uint32(c)))
if bi==2{goto I
}
*(*int32)(unsafe.Add(a,_consts[60]))=b
*_i32(a,uint32(b)+32)=l0
bN=int32(*_u8(a,uint32(l1)+27))
if bN!=0{goto J
}
n=j
K: *_i32(a,uint32(n)+8)=1
N= *_i32(a,uint32(b)+12)
bP=int32(*_u16(a,uint32(N)+6))
if bP&260!=0{goto g
}
z= *_i32(a,uint32(N)+36)
if z==0{goto g
}
if z&1!=0{goto L
}
aF=z
M:bS=int32(*_u8(a,uint32(N)))
if bS==1{goto N
}
aG=28094504
O:bT= *_i32(a,uint32(aG))
aH=aF+bT<<2
bU= *_i32(a,uint32(aH))
if bU==3{goto g
}
Fn13607(m,b,aH)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
g:aI= *(*int32)(unsafe.Add(a,_consts[63]))
if aI!=0{goto P
}
bW= *_i32(a,uint32(c)+56)
aJ=bW
Q:m.T0[aJ].(func(*base.Module,int32,int32))(m,b,n)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *(*int32)(unsafe.Add(a,_consts[64]))
if bY==b{goto R
}
S:b1=27830836
b2= *(*int32)(unsafe.Add(a,_consts[65]))
aL=b2-1
*(*int32)(unsafe.Add(a,_consts[65]))=aL
if aL==0{goto T
}
U:b3=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if b3==1{goto V
}
W: *(*int32)(unsafe.Add(a,_consts[60]))=l0
A=n
goto m
r:D=0
goto s
t:Fn12067(m,c)
a=m.M
a7=m.ExcPending
if a7==0{a8= *_i32(a,uint32(c)+4)
P=a8
goto u
}
a:return 0
v:Fn13596(m,r)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto c
w:bg= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bg)+8)=0
bh=int32(*_u8(a,uint32(l1)+27))
T=bh
goto x
I:bj=int32(*_u8(a,uint32(l1)+27))
if bj!=0{goto X
}
U=0
Y: *_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+8)=U
*_i32(a,uint32(b)+4)=0
V= *_i32(a,uint32(c)+68)
*_i32(a,uint32(b))=V
W= *_i32(a,uint32(c)+4)
k= *_i32(a,uint32(b)+28)
bl= *_i32(a,uint32(c)+20)
if uint32(bl)<uint32(k){goto Z
}
if W&256!=0{goto h
}
*_i32(a,uint32(b))=V+k*28
h:au= *_i32(a,uint32(c)+60)
if uint32(k)<uint32(au){goto aa
}
ab:J= *_i32(a,uint32(c)+36)
if J&1!=0{goto ac
}
ax=J
ad: *(*int32)(unsafe.Add(a,_consts[60]))=b
*_i32(a,uint32(b)+40)=ax
v= *(*int32)(unsafe.Add(a,_consts[67]))
if v==8755{goto ae
}
L= *_i32(a,uint32(b)+12)
bC=int32(*_u16(a,uint32(L)+6))
if bC&260!=0{y=v
goto i
}
x= *_i32(a,uint32(L)+36)
if x==0{y=v
goto i
}
if x&1!=0{goto af
}
aB=x
ag:bF=int32(*_u8(a,uint32(L)))
if bF==1{goto ah
}
aC=28094504
ai:bG= *_i32(a,uint32(aC))
aD=aB+bG<<2
bH= *_i32(a,uint32(aD))
if bH==3{y=v
goto i
}
Fn13607(m,b,aD)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *(*int32)(unsafe.Add(a,_consts[67]))
y=bJ
i:aE= *_i32(a,uint32(b)+32)
bK= *_i32(a,uint32(aE))
bL= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bL|131072
m.T0[y].(func(*base.Module,int32))(m,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
d=aE
h=bK
goto b
X:bk= *_i32(a,uint32(l1)+12)
U=l0+bk
goto Y
Z:if W&262144!=0{goto h
}
s= *_i32(a,uint32(b)+28)
t= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(t)+20)
bm=int32(*_u8(a,uint32(t)+5))
if bm&1==0{goto aj
}
ak:X=s<<4
bo= *_i32(a,uint32(t)+44)
bp= *_i32(a,uint32(t)+60)
Y=bo+bp
if i==Y{goto al
}
ab=b+X
ac=(Y-i)<<4
if i+1==s{goto am
}
ad=s-i
f=ab
ae=0
af=ad& -2
an:u=f+ac
ag=40
ah=f+ag
ai= *_i32(a,uint32(ah))
*_i32(a,uint32(u+ag))=ai
aj=0
*_i32(a,uint32(ah))=aj
G=32
cz= *_i64(a,uint32(f+G))
*_i64(a,uint32(u+G))=cz
ak=24
al=f+ak
am= *_i32(a,uint32(al))
*_i32(a,uint32(u+ak))=am
an=16
cA= *_i64(a,uint32(f+an))
*_i64(a,uint32(u+an))=cA
*_i32(a,uint32(al))=aj
H=am|(ae|ai)
ao=f-G
ap=af-2
if ap!=0{f=ao
ae=H
af=ap
goto an
}
if ad&1==0{at=H
goto ao
}
aq=H
l=ao+32
ap:ar=ac+l
as= *_i32(a,uint32(l)+8)
*_i32(a,uint32(ar)+8)=as
cB= *_i64(a,uint32(l))
*_i64(a,uint32(ar))=cB
*_i32(a,uint32(l)+8)=0
at=aq|as
ao:if at&65280==0{goto n
}
aq:br= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=br|524288
n:goto h
aj:bn= *_i32(a,uint32(b))
*_i32(a,uint32(b))=bn+i*28
goto ak
al:F=b+X+41
Z=i-s
ar:bq=int32(*_u8(a,uint32(F)))
if bq!=0{goto aq
}
aa=Z+1
if aa!=0{F=F-16
Z=aa
goto ar
}
goto n
am:aq=0
l=ab+32
goto ap
aa:I=k<<4+b+56
av=k-au
as: *_i32(a,uint32(I))=0
aw=av+1
if aw!=0{I=I+16
av=aw
goto as
}
goto ab
ac:bs= *(*int32)(unsafe.Add(a,_consts[68]))
bt= *_i32(a,uint32(bs+J))
ax=bt
goto ad
ae:bu= *_i32(a,uint32(b))
K= *_i32(a,uint32(b)+12)
bv=int32(*_u16(a,uint32(K)+6))
if bv&260!=0{goto j
}
w= *_i32(a,uint32(K)+36)
if w==0{goto j
}
if w&1!=0{goto at
}
ay=w
au:by=int32(*_u8(a,uint32(K)))
if by==1{goto av
}
az=28094504
aw:bz= *_i32(a,uint32(az))
aA=ay+bz<<2
bA= *_i32(a,uint32(aA))
if bA==3{goto j
}
Fn13607(m,b,aA)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
j:B=bu|1
goto f
at:bw= *(*int32)(unsafe.Add(a,_consts[68]))
bx= *_i32(a,uint32(bw+w))
ay=bx
goto au
av:az=28094508
goto aw
af:bD= *(*int32)(unsafe.Add(a,_consts[68]))
bE= *_i32(a,uint32(bD+x))
aB=bE
goto ag
ah:aC=28094508
goto ai
J:bO= *_i32(a,uint32(l1)+12)
n=l0+bO
goto K
L:bQ= *(*int32)(unsafe.Add(a,_consts[68]))
bR= *_i32(a,uint32(bQ+z))
aF=bR
goto M
N:aG=28094508
goto O
P:aJ=aI
goto Q
R:bZ= *(*int32)(unsafe.Add(a,_consts[1]))
if bZ!=0{goto ax
}
aK=n
ay:Fn13609(m,b,aK)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto S
ax:aK=0
goto ay
T: *(*int32)(unsafe.Add(a,_consts[65]))=65536
m.Gophper.Yield(m)
a=m.M
goto U
V:Fn12099(m,b)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto W
y:o=b+48
aN=aM
az:b5=int32(*_u8(a,uint32(o+9)))
if b5==0{goto o
}
aO= *_i32(a,uint32(o))
b6= *_i32(a,uint32(aO))
aP=b6-1
*_i32(a,uint32(aO))=aP
if aP!=0{goto o
}
b7= *_i32(a,uint32(o))
Fn13802(m,b7)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
o:aQ=aN-1
if aQ!=0{o=o+16
aN=aQ
goto az
}
goto z
A:ca= *_i32(a,uint32(b)+44)
Fn12107(m,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto B
C:Fn13802(m,g)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
d=l0
h=l1
goto b
D:cg=int32(*_u8(a,uint32(g)+17))
if cg&2==0{d=l0
h=l1
goto b
}
aT= *_i32(a,uint32(g)+8)
ch= *_i32(a,uint32(aT)+4)
aU=aT
aV=ch
goto E
F:Fn13596(m,p)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto d
G:cp=28089384
e= *(*int32)(unsafe.Add(a,_consts[69]))
aX= *_i32(a,uint32(e)+8)
*(*int32)(unsafe.Add(a,_consts[69]))=aX
cC= *_i64(a,uint32(aX))
*(*int64)(unsafe.Add(a,_consts[62]))=cC
cq= *_i32(a,uint32(e)+4)
aY=cq-e
if aY==16384{goto aA
}
a0= *(*int32)(unsafe.Add(a,_consts[70]))
if 31<uint32(a0){goto p
}
ct= *(*int32)(unsafe.Add(a,_consts[71]))
if aY==ct{cu=28090640
cv= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(e)+8)=cv
*(*int32)(unsafe.Add(a,_consts[70]))=a0+1
*(*int32)(unsafe.Add(a,_consts[72]))=e
goto e
}
p:Fn11415(m,e)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
goto e
aA:aZ= *(*int32)(unsafe.Add(a,_consts[73]))
if 31<uint32(aZ){goto p
}
cr=28090648
cs= *(*int32)(unsafe.Add(a,_consts[74]))
*_i32(a,uint32(e)+8)=cs
*(*int32)(unsafe.Add(a,_consts[73]))=aZ+1
*(*int32)(unsafe.Add(a,_consts[74]))=e
goto e
H:O= *_i32(a,uint32(d))
cy=int32(*_u8(a,uint32(O)+24))
if cy==149{B=O
goto f
}
*(*int32)(unsafe.Add(a,_consts[75]))=O
a1=28089832
*_i32(a,uint32(d))=a1
B=a1
goto f
}
func Fn14264(m*base.Module,l0 int32,l1 int32){a:=m.M
var aR,cM,k,aS,aT,aU,u,cN,aV,i,aW,aX,aY,aZ,cO,ag int32
var ah,a0,ai,cP,a1,a2,cQ,cR,a3,cS,a4,cT,cU,a5,a6,a7 int32
var cV,a8,a9,ba,l,j,aj,R,ak,al,bb,am,S,bc,v,bd int32
var be,D,T,bf,bg,bh,bi,bj,e,bk,n,an,ao,bl,ap,U int32
var bm,w,bn,bo,E,V,bp,bq,br,bs,bt,f,c,bu,bv,bw int32
var bx,cW,by,cX,cY,cZ,bz,bA,x,F,bB,W,bC,X,aq,ar int32
var as,at,bD,au,Y,bE,y,bF,bG,G,Z,bH,bI,bJ,bK,bL int32
var g,q,av,aw,bM,ax,aa,bN,z,bO,bP,H,ab,bQ,bR,bS int32
var bT,bU,h,d,bV,bW,bX,bY,c0,bZ,c1,c2,c3,b0,b1,A int32
var b,I,b2,b3,c4,c5,c6,c7,c8,b4,c9,da,db,dc,dd,ay int32
var az,aA,b5,b6,b7,aB,b8,aC,b9,ca,de,cb,cc,df,dg,dh int32
var di,dj,cd,dk,dl,dm,dn,do,dp,ce,cf,dq,dr,ds,dt,du int32
var cg,dv,dw,dx,dy,aD,ch,dz,J,K,dA,dB,dC,dD,dE,dF int32
var ci,cj,B,aE,dG,o,aF,ck,aG,L,N,cl,cm,cn,p,co int32
var cp,dH,aH,cq,C,ac,cr,aI,cs,ct,O,cu,ad,cv,ae,aJ int32
var aK,dI,r,dJ,cw,dK,s,t,dL,cx,cy,dM,dN,cz,aL,dO int32
var af,cA,cB,dP,cC,cD,cE,aM,cF,P,aN,aO,aP,aQ,cG,cH int32
var cI,Q,cJ,cK,dQ,cL,dR,dS,dT,dU,dV,dW,dX,dY,dZ int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cQ,c5,c7,c9,db,dg,di,dk,dm,dr,dt,dv,dx,dM,dO,dP
_,_=dV,dY
aR=0
cM=m.G0
k=cM-16
m.G0=k
aS= *(*int32)(unsafe.Add(a,_consts[76]))
if aS<aR{goto B
}
aT=aS
C:aU=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if aU!=0{goto D
}
u=1
E:cN=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
if cN&1!=0{goto F
}
aV=u
G:if aU!=0{goto H
}
i=u
I:aW= *(*int32)(unsafe.Add(a,_consts[79]))
switch aW-5{case 0:goto J
case 1:goto K
default:}
de=int32(*_u8(a,uint32(l0)))
if de==0{goto L
}
if i<=0{goto i
}
do=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
dp=base.I32_div_u_s(int32(268435455),l1)
if uint32(dp)<uint32(i){goto M
}
aD=base.B2i32(aW!=4)&do
ch= *(*int32)(unsafe.Add(a,_consts[81]))
if aD|base.B2i32(ch<=0)!=0{goto j
}
dz= *(*int32)(unsafe.Add(a,_consts[82]))
J=dz+ch<<4
if J==16{goto j
}
K= *_i32(a,uint32(J-4))
if K==0{goto j
}
dA= *(*int32)(unsafe.Add(a,_consts[83]))
if K!=dA{goto j
}
dB= *_i32(a,uint32(J-8))
if K-dB<20{B=K
aE=J
goto t
}
dC=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if dC&1==0{B=K
aE=J
goto t
}
j:Fn14256(m)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *(*int32)(unsafe.Add(a,_consts[82]))
dF= *(*int32)(unsafe.Add(a,_consts[81]))
ci=dE+dF<<4
cj= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(ci-8))=cj
B=cj
aE=ci
t:if aD!=0{goto N
}
O:if i!=1{goto P
}
Fn14257(m,l0,l1)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Q:if aD!=0{goto i
}
dT= *(*int32)(unsafe.Add(a,_consts[83]))
*_i32(a,uint32(aE-4))=dT
i: *(*int32)(unsafe.Add(a,_consts[79]))=0
k:m.G0=k+16
return
B:aT=1
goto C
D:u=aT
goto E
F:aV=aR-u
goto G
H:i=aV
goto I
R:dX= *(*int32)(unsafe.Add(a,_consts[85]))
dY=Fn37951(m,9722571,24,1,dX)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
S:dU= *(*int32)(unsafe.Add(a,_consts[85]))
dV=Fn37951(m,9722571,24,1,dU)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
J:a5=0
*(*int32)(unsafe.Add(a,_consts[79]))=a5
a6= *(*int32)(unsafe.Add(a,_consts[83]))
if i==a5{goto T
}
a7=u>>31
cV= *(*int32)(unsafe.Add(a,_consts[86]))
a8=0
a9= *(*int32)(unsafe.Add(a,_consts[87]))
if i<a8{goto U
}
ba=a9
V:l=a6
j=cV
aj=u^a7-a7
l:R= *(*int32)(unsafe.Add(a,_consts[88]))
if base.B2i32(ba<=0)==0{goto W
}
F=l
X:if F<=0{b=F
goto f
}
bB=3
W=F-1
if uint32(bB)<=uint32(W){goto Y
}
bC=W
Z:X=W
aq=0
aa:ar=aq+1
as=X+R
at=aq+(j+1-F)
bD=k+12
if at==0{goto ab
}
au=int32(*_u8(a,uint32(as)))
Y=base.I32_extend8_s(au)
if 0<=Y{goto ac
}
bE=Y+62
if uint32(bE&255)<30{y=2
goto u
}
if Y&-16== -32{y=3
goto u
}
if uint32((Y+11)&255)<251{goto ad
}
y=4
u:if at==1{goto ae
}
bF=int32(*_u8(a,uint32(as)+1))
if bF&192!=128{goto af
}
bG=int32(base.Ui32(int32(127))>>(uint(y)%32))&au
G=bF&63|bG<<6
switch y-3{case 0:goto ag
case 1:goto ah
default:}
m:if 30<=uint32(bE&255){goto ai
}
bL=G
aj: *_i32(a,uint32(bD))=bL
g=y
b:if ar==g{q=X
goto ak
}
if bC+1!=ar{X=X-1
aq=ar
goto aa
}
q=W
ak:av=q+R
aw=j-q
bM=k+12
if aw==0{goto al
}
ax=int32(*_u8(a,uint32(av)))
aa=base.I32_extend8_s(ax)
if 0<=aa{goto am
}
bN=aa+62
if uint32(bN&255)<30{z=2
goto v
}
if aa&-16== -32{z=3
goto v
}
if uint32((aa+11)&255)<251{goto an
}
z=4
v:if aw==1{goto ao
}
bO=int32(*_u8(a,uint32(av)+1))
if bO&192!=128{goto ap
}
bP=int32(base.Ui32(int32(127))>>(uint(z)%32))&ax
H=bO&63|bP<<6
switch z-3{case 0:goto aq
case 1:goto ar
default:}
n:if 30<=uint32(bN&255){goto as
}
bU=H
at: *_i32(a,uint32(bM))=bU
h=z
c:if h<=0{b=q
goto f
}
d= *_i32(a,uint32(k)+12)
if d<128{b=q
goto f
}
if uint32(d)<=254{goto au
}
if uint32(d&-65538)<=65533{goto av
}
b1=65534
if d&b1==b1{goto aw
}
if d&-131072==131072{goto ax
}
A=base.B2i32(uint32(d-917631)<4294967201)&base.B2i32(uint32(d-917999)<4294967057)&base.B2i32(d!=917505)
g:if A==0{F=q
goto X
}
b=q
f:if b!=l{goto ay
}
az:b2= *(*int32)(unsafe.Add(a,_consts[89]))
b3= *(*int32)(unsafe.Add(a,_consts[90]))
if b3!=0{goto aA
}
aB:c7=Fn37926(m,b2)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
b4= *(*int32)(unsafe.Add(a,_consts[85]))
c9=Fn37942(m,7,b4)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
db=Fn37926(m,b4)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
goto k
K:aX= *(*int32)(unsafe.Add(a,_consts[91]))
aY= *(*int32)(unsafe.Add(a,_consts[92]))
aZ=l1+aY+1
cO= *(*int32)(unsafe.Add(a,_consts[93]))
if uint32(cO)<uint32(aZ){goto aC
}
a1=aX
a2=aY
aD:if l1!=0{goto aE
}
aF:cQ=28158564
cR= *(*int32)(unsafe.Add(a,_consts[92]))
a3=cR+l1
*(*int32)(unsafe.Add(a,_consts[92]))=a3
cS= *(*int32)(unsafe.Add(a,_consts[91]))
a4=0
*_u8(a,uint32(cS+a3))=uint8(a4)
cT= *(*int32)(unsafe.Add(a,_consts[94]))
Fn14275(m,cT,a4)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
goto k
aC:ag=1
ah=aZ<<(uint(ag)%32)
*(*int32)(unsafe.Add(a,_consts[93]))=ah
if uint32(ah)<=uint32(ag){goto aG
}
a0=ah
aH:ai=Fn38025(m,aX,a0)
a=m.M
if ai==0{goto S
}
*(*int32)(unsafe.Add(a,_consts[91]))=ai
cP= *(*int32)(unsafe.Add(a,_consts[92]))
a1=ai
a2=cP
goto aD
aG:a0=ag
goto aH
aE:base.MemoryCopy(m,a1+a2,l0,l1)
goto aF
a:return
w: *(*int32)(unsafe.Add(a,_consts[83]))=ca
goto k
T:ca=a6
goto w
U:ba=a8-a9
goto V
aI:ca=b
goto w
W:if j<=l{goto aJ
}
ak=R+l
al=j-l
bb=k+8
if al==0{goto aK
}
am=int32(*_u8(a,uint32(ak)))
S=base.I32_extend8_s(am)
if 0<=S{goto aL
}
bc=S+62
if uint32(bc&255)<30{v=2
goto x
}
if S&-16== -32{v=3
goto x
}
if uint32((S+11)&255)<251{goto aM
}
v=4
x:if al==1{goto aN
}
bd=int32(*_u8(a,uint32(ak)+1))
if bd&192!=128{goto aO
}
be=int32(base.Ui32(int32(127))>>(uint(v)%32))&am
D=bd&63|be<<6
switch v-3{case 0:goto aP
case 1:goto aQ
default:}
o:if 30<=uint32(bc&255){goto aR
}
bj=D
aS: *_i32(a,uint32(bb))=bj
e=v
d:if e<=0{goto aT
}
bk=e
aU:n=bk+l
aV:if j<=n{b=n
goto f
}
an=n+R
ao=j-n
bl=k+8
if ao==0{goto aW
}
ap=int32(*_u8(a,uint32(an)))
U=base.I32_extend8_s(ap)
if 0<=U{goto aX
}
bm=U+62
if uint32(bm&255)<30{w=2
goto y
}
if U&-16== -32{w=3
goto y
}
if uint32((U+11)&255)<251{goto aY
}
w=4
y:if ao==1{goto aZ
}
bn=int32(*_u8(a,uint32(an)+1))
if bn&192!=128{goto a0
}
bo=int32(base.Ui32(int32(127))>>(uint(w)%32))&ap
E=bn&63|bo<<6
switch w-3{case 0:goto a1
case 1:goto a2
default:}
p:if 30<=uint32(bm&255){goto a3
}
bt=E
a4: *_i32(a,uint32(bl))=bt
f=w
e:if f<=0{b=n
goto f
}
c= *_i32(a,uint32(k)+8)
if c<128{b=n
goto f
}
if uint32(c)<=254{goto a5
}
if uint32(c&-65538)<=65533{goto a6
}
bA=65534
if c&bA==bA{goto a7
}
if c&-131072==131072{goto a8
}
x=base.B2i32(uint32(c-917631)<4294967201)&base.B2i32(uint32(c-917999)<4294967057)&base.B2i32(c!=917505)
h:if x==0{n=n+f
goto aV
}
b=n
goto f
aJ:b=j
goto f
aK:e=0
goto d
aL: *_i32(a,uint32(bb))=am
e=1
goto d
aM:e=0
goto d
aN:e= -1
goto d
aO:e=0
goto d
aP:if uint32(D)<32{goto a9
}
if 13<uint32(be){goto o
}
if uint32(D)<=863{goto o
}
e=0
goto d
aQ:if 4294967040<=uint32(D-272){goto o
}
e=0
goto d
a9:e=0
goto d
aR:T=2
bf=D
ba:if al==T{goto bb
}
bg=int32(*_u8(a,uint32(ak+T)))
if bg&192!=128{goto bc
}
bh=bg&63|bf<<6
bi=T+1
if v!=bi{T=bi
bf=bh
goto ba
}
bj=bh
goto aS
bb:e= -1
goto d
bc:e=0
goto d
aT: *_i32(a,uint32(k)+8)= -1
bk=1
goto aU
aW:f=0
goto e
aX: *_i32(a,uint32(bl))=ap
f=1
goto e
aY:f=0
goto e
aZ:f= -1
goto e
a0:f=0
goto e
a1:if uint32(E)<32{goto bd
}
if 13<uint32(bo){goto p
}
if uint32(E)<=863{goto p
}
f=0
goto e
a2:if 4294967040<=uint32(E-272){goto p
}
f=0
goto e
bd:f=0
goto e
a3:V=2
bp=E
be:if ao==V{goto bf
}
bq=int32(*_u8(a,uint32(an+V)))
if bq&192!=128{goto bg
}
br=bq&63|bp<<6
bs=V+1
if w!=bs{V=bs
bp=br
goto be
}
bt=br
goto a4
bf:f= -1
goto e
bg:f=0
goto e
a5:if c!=0{goto bh
}
bu=0
bi:if 32<uint32((c+1)&127){goto bj
}
bv=bu
bk:x=bv
goto h
bh:bu= -1
goto bi
bj:bv=1
goto bk
a6:bw=int32(1)<<(uint(c&7)%32)
bx=c>>8
cW=int32(*_u8(a,uint32(bx)+uint32(_consts[95])))
by=int32(uint32(c)>>3)&31
cX=int32(*_u8(a,uint32(cW<<5|by)+uint32(_consts[95])))
if bw&cX!=0{goto bl
}
cY=int32(*_u8(a,uint32(bx)+uint32(_consts[96])))
cZ=int32(*_u8(a,uint32(cY<<5|by)+uint32(_consts[96])))
if bw&cZ!=0{goto bm
}
bz=1
bn:x=bz
goto h
bl:x=0
goto h
bm:bz=2
goto bn
a7:x= -1
goto h
a8:x=2
goto h
Y:bC=bB
goto Z
ab:g=0
goto b
ac: *_i32(a,uint32(bD))=au
g=1
goto b
ad:g=0
goto b
ae:g= -1
goto b
af:g=0
goto b
ag:if uint32(G)<32{goto bo
}
if 13<uint32(bG){goto m
}
if uint32(G)<=863{goto m
}
g=0
goto b
ah:if 4294967040<=uint32(G-272){goto m
}
g=0
goto b
bo:g=0
goto b
ai:Z=2
bH=G
bp:if at==Z{goto bq
}
bI=int32(*_u8(a,uint32(as+Z)))
if bI&192!=128{goto br
}
bJ=bI&63|bH<<6
bK=Z+1
if y!=bK{Z=bK
bH=bJ
goto bp
}
bL=bJ
goto aj
bq:g= -1
goto b
br:g=0
goto b
al:h=0
goto c
am: *_i32(a,uint32(bM))=ax
h=1
goto c
an:h=0
goto c
ao:h= -1
goto c
ap:h=0
goto c
aq:if uint32(H)<32{goto bs
}
if 13<uint32(bP){goto n
}
if uint32(H)<=863{goto n
}
h=0
goto c
ar:if 4294967040<=uint32(H-272){goto n
}
h=0
goto c
bs:h=0
goto c
as:ab=2
bQ=H
bt:if aw==ab{goto bu
}
bR=int32(*_u8(a,uint32(av+ab)))
if bR&192!=128{goto bv
}
bS=bR&63|bQ<<6
bT=ab+1
if z!=bT{ab=bT
bQ=bS
goto bt
}
bU=bS
goto at
bu:h= -1
goto c
bv:h=0
goto c
au:if d!=0{goto bw
}
bV=0
bx:if 32<uint32((d+1)&127){goto by
}
bW=bV
bz:A=bW
goto g
bw:bV= -1
goto bx
by:bW=1
goto bz
av:bX=int32(1)<<(uint(d&7)%32)
bY=d>>8
c0=int32(*_u8(a,uint32(bY)+uint32(_consts[95])))
bZ=int32(uint32(d)>>3)&31
c1=int32(*_u8(a,uint32(c0<<5|bZ)+uint32(_consts[95])))
if bX&c1!=0{goto bA
}
c2=int32(*_u8(a,uint32(bY)+uint32(_consts[96])))
c3=int32(*_u8(a,uint32(c2<<5|bZ)+uint32(_consts[96])))
if bX&c3!=0{goto bB
}
b0=1
bC:A=b0
goto g
bA:A=0
goto g
bB:b0=2
goto bC
aw:A= -1
goto g
ax:A=2
goto g
bD:if I<l1+b{l=b
j=I
goto l
}
dd= *(*int32)(unsafe.Add(a,_consts[88]))
ay=0
if l1==ay{aC=ay
goto z
}
az=dd+b
aA=l0
b5=l1
bE:b6=int32(*_u8(a,uint32(az)))
b7=int32(*_u8(a,uint32(aA)))
if b6==b7{goto bF
}
aC=b6-b7
z:if aC!=0{l=b
j=I
goto l
}
b9=1
if b9<aj{l=b
j=I
aj=aj-b9
goto l
}
goto aI
ay:I= *(*int32)(unsafe.Add(a,_consts[86]))
if b!=I{goto bD
}
goto az
aA:c4= *(*int32)(unsafe.Add(a,_consts[97]))
c5=Fn37951(m,c4,1,b3,b2)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[90]))=0
goto aB
bF:aB=1
b8=b5-aB
if b8!=0{az=az+aB
aA=aA+aB
b5=b8
goto bE
}
aC=ay
goto z
L:cb= *(*int32)(unsafe.Add(a,_consts[89]))
cc= *(*int32)(unsafe.Add(a,_consts[90]))
if cc!=0{goto bG
}
bH:di=Fn37926(m,cb)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
cd= *(*int32)(unsafe.Add(a,_consts[85]))
dk=Fn37942(m,7,cd)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm=Fn37926(m,cd)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto i
bG:df= *(*int32)(unsafe.Add(a,_consts[97]))
dg=Fn37951(m,df,1,cc,cb)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[90]))=0
goto bH
M:ce= *(*int32)(unsafe.Add(a,_consts[89]))
cf= *(*int32)(unsafe.Add(a,_consts[90]))
if cf!=0{goto bI
}
bJ:dt=Fn37926(m,ce)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
cg= *(*int32)(unsafe.Add(a,_consts[85]))
dv=Fn37942(m,7,cg)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
dx=Fn37926(m,cg)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
goto i
bI:dq= *(*int32)(unsafe.Add(a,_consts[97]))
dr=Fn37951(m,dq,1,cf,ce)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[90]))=0
goto bJ
N:dG=m.G0
o=dG-16
m.G0=o
aF= *(*int32)(unsafe.Add(a,_consts[83]))
if 0<i{goto bK
}
bL:C=aF
ac=i
A:if 0<=ac{t=C
goto q
}
if C<=0{t=C
goto q
}
cr=C
aI=ac
bM:cs= *(*int32)(unsafe.Add(a,_consts[86]))
ct= *(*int32)(unsafe.Add(a,_consts[88]))
O=cr
bN:if O<=0{s=O
goto r
}
cu=3
ad=O-1
if uint32(cu)<=uint32(ad){goto bO
}
cv=ad
bP:ae=ad
aJ=0
bQ:aK=aJ+1
dI=Fn14262(m,ae+ct,aJ+(cs+1-O),o+12)
a=m.M
if aK==dI{r=ae
goto bR
}
if aK!=cv+1{ae=ae-1
aJ=aK
goto bQ
}
r=ad
bR:dJ=Fn14262(m,r+ct,cs-r,o+12)
a=m.M
if dJ<=0{s=r
goto r
}
cw= *_i32(a,uint32(o)+12)
if cw<128{s=r
goto r
}
dK=Fn37843(m,cw)
a=m.M
if dK==0{O=r
goto bN
}
s=r
r:if-2<aI{t=s
goto q
}
if 0<s{cr=s
aI=aI+1
goto bM
}
t=s
q:m.G0=o+16
dL= *(*int32)(unsafe.Add(a,_consts[86]))
cx=dL-t+1
if cx!=0{goto bS
}
bT:dM=28158652
dN= *(*int32)(unsafe.Add(a,_consts[86]))
cz=t-B
aL=dN-cz
*(*int32)(unsafe.Add(a,_consts[86]))=aL
dO=28158648
af= *(*int32)(unsafe.Add(a,_consts[83]))
if af<B{goto bU
}
cA=B
bV:if af<t{goto bW
}
cB=af-cz
bX: *(*int32)(unsafe.Add(a,_consts[83]))=cB
dP=28158656
cC= *(*int32)(unsafe.Add(a,_consts[98]))
if cC<aL{goto bY
}
cD=aL
bZ: *(*int32)(unsafe.Add(a,_consts[98]))=cD
goto O
b0:aG=i
L=aF
N=ck
b1:cl= *(*int32)(unsafe.Add(a,_consts[88]))
cm=Fn14262(m,cl+L,N-L,o+8)
a=m.M
if cm<=0{goto b2
}
cn=cm
b3:p=cn+L
b4:if N<=p{goto s
}
co=Fn14262(m,p+cl,N-p,o+8)
a=m.M
if co<=0{goto s
}
cp= *_i32(a,uint32(o)+8)
if cp<128{goto s
}
dH=Fn37843(m,cp)
a=m.M
if dH==0{p=p+co
goto b4
}
s:aH=aG-1
if aG<2{C=p
ac=aH
goto A
}
cq= *(*int32)(unsafe.Add(a,_consts[86]))
if p<cq{aG=aH
L=p
N=cq
goto b1
}
C=p
ac=aH
goto A
bK:ck= *(*int32)(unsafe.Add(a,_consts[86]))
if aF<ck{goto b0
}
goto bL
b2: *_i32(a,uint32(o)+8)= -1
cn=base.B2i32(L!=N)
goto b3
bO:cv=cu
goto bP
bS:cy= *(*int32)(unsafe.Add(a,_consts[88]))
base.MemoryCopy(m,cy+B,t+cy,cx)
goto bT
bU:cA=af
goto bV
bW:cB=cA
goto bX
bY:cD=cC
goto bZ
P:cE=l1<<1
aM=0
cF=i
P=cE+2
aN=aM
aO=aM
aP=aM
b5:aQ=l1+aN
if uint32(aP)<uint32(aQ+1){goto b6
}
Q=aO
cJ=aP
b7:cK=aN+Q
if l1!=0{goto b8
}
b9:dQ=0
*_u8(a,uint32(l1+cK))=uint8(dQ)
cL=cF-1
if cL!=0{cF=cL
P=P+cE
aN=aQ
aO=Q
aP=cJ
goto b5
}
Fn14257(m,Q,aQ)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
Fn38023(m,Q)
a=m.M
goto Q
b6:cG=1
if uint32(P)<=uint32(cG){goto ca
}
cH=P
cb:cI=Fn38025(m,aO,cH)
a=m.M
if cI==0{goto R
}
Q=cI
cJ=P
goto b7
ca:cH=cG
goto cb
b8:base.MemoryCopy(m,cK,l0,l1)
goto b9
}
func Fn14867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ac,bi,s,d,b,bj,G,bk,ad,H,t,u,bl,v,k,w int32
var ae,af,ag,ah,I,ai,bm,aj,ak,J,al,am,bn,bo,K,L int32
var f,an,ao,ap,aq,ar,as,N,bp,x,at,au,av,y,O,P int32
var bq,br,l,aw,ax,ay,Q,az,bs,aA,aB,R,aC,aD,aE,bt int32
var n,bu,aF,e,z,aG,aH,o,A,bv,aI,c,B,aJ,aK,bw int32
var aL,aM,bx,aN,by,aO,aP,aQ,aR,aS,aT,aU,aV,aW,S,p int32
var aX,aY,aZ,T,C,q,a0,a1,a2,U,a3,a4,V,a5,g,W int32
var X,Y,a6,bz,bA,a7,a8,D,a9,Z,ba,bb,bc,h,r,bB int32
var bC,bd,i,aa,bD,bE,be,j,E,bf,ab int32
var bg,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,F,bh int64
ac=0
bi=m.G0
s=bi-256
m.G0=s
d= *_i32(a,uint32(l0)+4)
b=l1-d
bj= *_i32(a,uint32(l0)+184)
G= *_i32(a,uint32(l0)+16)
bk= *_i32(a,uint32(l0)+24)
ad= *_i32(a,uint32(l0)+196)
bg= *_i64(a,uint32(l0)+80)
H= *_i32(a,uint32(l0)+36)
t= *_i32(a,uint32(l0)+40)
u= *_i32(a,uint32(l0)+92)
bl= *_i32(a,uint32(l0)+220)
if bl==ac{goto h
}
*_i32(a,uint32(l0)+28)=b
bQ= *_i64(a,uint32(l1))
n=base.I32_wrap_i64(int64(uint64(bQ*-3523014627271114752^bg)>>(uint(base.I64_extend_i32_u(56-H))%64)))
i:bu= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=bu+n
aF=int32(uint32(n)>>4)&268435440
e=t+aF
z=int32(*_u8(a,uint32(e)))
aG=u+aF<<2
aH=0
o=16843009
A=n&255*o
bv= *_i32(a,uint32(e)+12)
aI=A^bv
c= -2139062144
B=2113665
aJ=24
aK=240
bw= *_i32(a,uint32(e)+8)
aL=bw^A
aM=28
bx= *_i32(a,uint32(e)+4)
aN=bx^A
by= *_i32(a,uint32(e))
aO=by^A
aP=(int32(uint32((aI|c-o|aI)&c*B)>>(uint(aJ)%32))&aK|int32(uint32((aL|c-o|aL)&c*B)>>(uint(aM)%32)))<<8|int32(uint32((aN|c-o|aN)&c*B)>>(uint(aJ)%32))&aK|int32(uint32((aO|c-o|aO)&c*B)>>(uint(aM)%32))
if aP==65535{q=aH
goto a
}
aQ=int32(1)<<(uint(bj)%32)
if uint32(aQ)<uint32(b-G){goto j
}
aR=G
k:if bk!=0{goto l
}
aS=aR
m:aT=4
if uint32(aT)<=uint32(ad){goto n
}
aU=ad
o:aV=aP^ -1
aW=15
S=int32(1)<<(uint(aU)%32)
p=aH
F=base.I64_extend_i32_u(int32(int64(int32(uint32(aV&65535)>>(uint(z&aW)%32)))|int64(aV<<(uint((0-z)&aW)%32))))&65535
p:aX=(base.I32_wrap_i64(base.I64_ctz(F))+z)&15
if aX!=0{goto q
}
T=S
C=p
r:bh=(F-1)&F
if bh==0{q=C
goto a
}
if T!=0{S=T
p=C
F=bh
goto p
}
q=C
a:a0=15
a1=(z-1)&a0
if a1!=0{goto s
}
a2=a0
t:U=a2+a1
*_u8(a,uint32(e))=uint8(U)
*_u8(a,uint32(U+e))=uint8(n)
a3= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a3+1
*_i32(a,uint32(aG+U<<2))=a3
if q==0{goto u
}
a4=4
V=3
a5=l2-V
g=V
W=0
v:X= *_i32(a,uint32(s+W<<2))
Y=d+X
a6=3
bz= *_i32(a,uint32(Y+g-a6))
bA= *_i32(a,uint32(l1+g-a6))
if bz!=bA{E=g
goto b
}
if uint32(a5)<=uint32(l1){goto w
}
a7= *_i32(a,uint32(Y))
a8= *_i32(a,uint32(l1))
if a7==a8{goto x
}
j=int32(uint32(base.I32_ctz(a8^a7))>>3)
c:if uint32(j)<=uint32(g){E=g
goto b
}
*_i32(a,uint32(l3))=b+V-X
if l1+j==l2{ab=j
goto d
}
E=j
b:bf=W+1
if bf!=q{g=E
W=bf
goto v
}
ab=E
d:m.G0=s+256
return ab
h:v=l0+44
k= *_i32(a,uint32(l0)+28)
if uint32(b-k)<385{goto y
}
if uint32(k)<=4294967199{goto z
}
K=u
L=t
A:f=b-32
an=8
ao=1
ap=l1+ao
aq=f+d
ar=ap-aq+ao
if uint32(an)<=uint32(ar){goto B
}
as=ar
C:if uint32(aq)<=uint32(ap){goto D
}
N=0
E:if uint32(f+N)<=uint32(f){y=f
O=K
P=L
goto e
}
bp= *_i32(a,uint32(l0)+36)
bI= *_i64(a,uint32(l0)+80)
x=f
at=N
F:bJ= *_i64(a,uint32(x+d))
bK=int64(uint64(bJ*-3523014627271114752^bI)>>(uint(base.I64_extend_i32_u(56-bp))%64))
*_u32(a,uint32(v+x&7<<2))=uint32(bK)
au=1
av=at-au
if av!=0{x=x+au
at=av
goto F
}
y=f
O=K
P=L
e:if uint32(y)<uint32(b){goto G
}
H: *_i32(a,uint32(l0)+28)=b
aE=v+b&7<<2
bt= *_i32(a,uint32(aE))
bO= *_i64(a,uint32(b+d)+8)
bP=int64(uint64(bO*-3523014627271114752^bg)>>(uint(base.I64_extend_i32_u(56-H))%64))
*_u32(a,uint32(aE))=uint32(bP)
n=bt
goto i
y:y=k
O=u
P=t
goto e
z:w=ac
I:ae=k+w
af=v+ae&7<<2
ag= *_i32(a,uint32(af))
bF= *_i64(a,uint32(l0)+80)
bG= *_i64(a,uint32(w+(k+d+8)))
bH=int64(uint64(bF^bG*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-H))%64))
*_u32(a,uint32(af))=uint32(bH)
ah=int32(uint32(ag)>>4)&268435440
I=t+ah
ai=15
bm=int32(*_u8(a,uint32(I)))
aj=(bm-1)&ai
if aj!=0{goto J
}
ak=ai
K:J=ak+aj
*_u8(a,uint32(I))=uint8(J)
*_u8(a,uint32(I+J))=uint8(ag)
al=2
*_i32(a,uint32(u+ah<<(uint(al)%32)+J<<(uint(al)%32)))=ae
am=w+1
if am!=96{w=am
goto I
}
bn= *_i32(a,uint32(l0)+40)
bo= *_i32(a,uint32(l0)+92)
K=bo
L=bn
goto A
J:ak=0
goto K
B:as=an
goto C
D:N=as
goto E
G:bq= *_i32(a,uint32(l0)+4)
br= *_i32(a,uint32(l0)+36)
l=y
L:aw=v+l&7<<2
ax= *_i32(a,uint32(aw))
bL= *_i64(a,uint32(l0)+80)
bM= *_i64(a,uint32(l+(bq+8)))
bN=int64(uint64(bL^bM*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-br))%64))
*_u32(a,uint32(aw))=uint32(bN)
ay=int32(uint32(ax)>>4)&268435440
Q=P+ay
az=15
bs=int32(*_u8(a,uint32(Q)))
aA=(bs-1)&az
if aA!=0{goto M
}
aB=az
N:R=aB+aA
*_u8(a,uint32(Q))=uint8(R)
*_u8(a,uint32(R+Q))=uint8(ax)
aC=2
*_i32(a,uint32(O+ay<<(uint(aC)%32)+R<<(uint(aC)%32)))=l
aD=l+1
if uint32(aD)<uint32(b){l=aD
goto L
}
goto H
M:aB=0
goto N
j:aR=b-aQ
goto k
l:aS=G
goto m
n:aU=aT
goto o
q:aY= *_i32(a,uint32(aG+aX<<2))
if uint32(aY)<uint32(aS){q=p
goto a
}
*_i32(a,uint32(s+p<<2))=aY
aZ=1
T=S-aZ
C=p+aZ
goto r
s:a2=0
goto t
u:ab=3
goto d
f:if uint32(l2-1)<=uint32(h){i=h
aa=r
goto g
}
bB=int32(*_u16(a,uint32(r)))
bC=int32(*_u16(a,uint32(h)))
if bB!=bC{i=h
aa=r
goto g
}
bd=2
i=h+bd
aa=r+bd
g:if uint32(i)<uint32(l2){goto O
}
be=i
P:j=be-l1
goto c
w:h=l1
r=Y
goto f
x:D=0
Q:a9=D+(X+(d+a4))
Z=D+(l1+a4)
if uint32(a5)<=uint32(Z){h=Z
r=a9
goto f
}
ba=D+4
bb= *_i32(a,uint32(a9))
bc= *_i32(a,uint32(Z))
if bb==bc{D=ba
goto Q
}
j=int32(uint32(base.I32_ctz(bc^bb))>>3)+ba
goto c
O:bD=int32(*_u8(a,uint32(aa)))
bE=int32(*_u8(a,uint32(i)))
be=i+base.B2i32(bD==bE)
goto P
}
func Fn14870(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ac,bi,s,d,b,bj,G,bk,ad,H,t,u,bl,v,k,w int32
var ae,af,ag,ah,I,ai,bm,aj,ak,J,al,am,bn,bo,K,L int32
var f,an,ao,ap,aq,ar,as,N,bp,x,at,au,av,y,O,P int32
var bq,br,l,aw,ax,ay,Q,az,bs,aA,aB,R,aC,aD,aE,bt int32
var n,bu,aF,e,z,aG,aH,o,A,bv,aI,c,B,aJ,aK,bw int32
var aL,aM,bx,aN,by,aO,aP,aQ,aR,aS,aT,aU,aV,aW,S,p int32
var aX,aY,aZ,T,C,q,a0,a1,a2,U,a3,a4,V,a5,g,W int32
var X,Y,a6,bz,bA,a7,a8,D,a9,Z,ba,bb,bc,h,r,bB int32
var bC,bd,i,aa,bD,bE,be,j,E,bf,ab int32
var bg,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,F,bh int64
ac=0
bi=m.G0
s=bi-256
m.G0=s
d= *_i32(a,uint32(l0)+4)
b=l1-d
bj= *_i32(a,uint32(l0)+184)
G= *_i32(a,uint32(l0)+16)
bk= *_i32(a,uint32(l0)+24)
ad= *_i32(a,uint32(l0)+196)
bg= *_i64(a,uint32(l0)+80)
H= *_i32(a,uint32(l0)+36)
t= *_i32(a,uint32(l0)+40)
u= *_i32(a,uint32(l0)+92)
bl= *_i32(a,uint32(l0)+220)
if bl==ac{goto h
}
*_i32(a,uint32(l0)+28)=b
bQ= *_i64(a,uint32(l1))
n=base.I32_wrap_i64(int64(uint64(bQ*-3523014627193847808^bg)>>(uint(base.I64_extend_i32_u(56-H))%64)))
i:bu= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=bu+n
aF=int32(uint32(n)>>4)&268435440
e=t+aF
z=int32(*_u8(a,uint32(e)))
aG=u+aF<<2
aH=0
o=16843009
A=n&255*o
bv= *_i32(a,uint32(e)+12)
aI=A^bv
c= -2139062144
B=2113665
aJ=24
aK=240
bw= *_i32(a,uint32(e)+8)
aL=bw^A
aM=28
bx= *_i32(a,uint32(e)+4)
aN=bx^A
by= *_i32(a,uint32(e))
aO=by^A
aP=(int32(uint32((aI|c-o|aI)&c*B)>>(uint(aJ)%32))&aK|int32(uint32((aL|c-o|aL)&c*B)>>(uint(aM)%32)))<<8|int32(uint32((aN|c-o|aN)&c*B)>>(uint(aJ)%32))&aK|int32(uint32((aO|c-o|aO)&c*B)>>(uint(aM)%32))
if aP==65535{q=aH
goto a
}
aQ=int32(1)<<(uint(bj)%32)
if uint32(aQ)<uint32(b-G){goto j
}
aR=G
k:if bk!=0{goto l
}
aS=aR
m:aT=4
if uint32(aT)<=uint32(ad){goto n
}
aU=ad
o:aV=aP^ -1
aW=15
S=int32(1)<<(uint(aU)%32)
p=aH
F=base.I64_extend_i32_u(int32(int64(int32(uint32(aV&65535)>>(uint(z&aW)%32)))|int64(aV<<(uint((0-z)&aW)%32))))&65535
p:aX=(base.I32_wrap_i64(base.I64_ctz(F))+z)&15
if aX!=0{goto q
}
T=S
C=p
r:bh=(F-1)&F
if bh==0{q=C
goto a
}
if T!=0{S=T
p=C
F=bh
goto p
}
q=C
a:a0=15
a1=(z-1)&a0
if a1!=0{goto s
}
a2=a0
t:U=a2+a1
*_u8(a,uint32(e))=uint8(U)
*_u8(a,uint32(U+e))=uint8(n)
a3= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a3+1
*_i32(a,uint32(aG+U<<2))=a3
if q==0{goto u
}
a4=4
V=3
a5=l2-V
g=V
W=0
v:X= *_i32(a,uint32(s+W<<2))
Y=d+X
a6=3
bz= *_i32(a,uint32(Y+g-a6))
bA= *_i32(a,uint32(l1+g-a6))
if bz!=bA{E=g
goto b
}
if uint32(a5)<=uint32(l1){goto w
}
a7= *_i32(a,uint32(Y))
a8= *_i32(a,uint32(l1))
if a7==a8{goto x
}
j=int32(uint32(base.I32_ctz(a8^a7))>>3)
c:if uint32(j)<=uint32(g){E=g
goto b
}
*_i32(a,uint32(l3))=b+V-X
if l1+j==l2{ab=j
goto d
}
E=j
b:bf=W+1
if bf!=q{g=E
W=bf
goto v
}
ab=E
d:m.G0=s+256
return ab
h:v=l0+44
k= *_i32(a,uint32(l0)+28)
if uint32(b-k)<385{goto y
}
if uint32(k)<=4294967199{goto z
}
K=u
L=t
A:f=b-32
an=8
ao=1
ap=l1+ao
aq=f+d
ar=ap-aq+ao
if uint32(an)<=uint32(ar){goto B
}
as=ar
C:if uint32(aq)<=uint32(ap){goto D
}
N=0
E:if uint32(f+N)<=uint32(f){y=f
O=K
P=L
goto e
}
bp= *_i32(a,uint32(l0)+36)
bI= *_i64(a,uint32(l0)+80)
x=f
at=N
F:bJ= *_i64(a,uint32(x+d))
bK=int64(uint64(bJ*-3523014627193847808^bI)>>(uint(base.I64_extend_i32_u(56-bp))%64))
*_u32(a,uint32(v+x&7<<2))=uint32(bK)
au=1
av=at-au
if av!=0{x=x+au
at=av
goto F
}
y=f
O=K
P=L
e:if uint32(y)<uint32(b){goto G
}
H: *_i32(a,uint32(l0)+28)=b
aE=v+b&7<<2
bt= *_i32(a,uint32(aE))
bO= *_i64(a,uint32(b+d)+8)
bP=int64(uint64(bO*-3523014627193847808^bg)>>(uint(base.I64_extend_i32_u(56-H))%64))
*_u32(a,uint32(aE))=uint32(bP)
n=bt
goto i
y:y=k
O=u
P=t
goto e
z:w=ac
I:ae=k+w
af=v+ae&7<<2
ag= *_i32(a,uint32(af))
bF= *_i64(a,uint32(l0)+80)
bG= *_i64(a,uint32(w+(k+d+8)))
bH=int64(uint64(bF^bG*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-H))%64))
*_u32(a,uint32(af))=uint32(bH)
ah=int32(uint32(ag)>>4)&268435440
I=t+ah
ai=15
bm=int32(*_u8(a,uint32(I)))
aj=(bm-1)&ai
if aj!=0{goto J
}
ak=ai
K:J=ak+aj
*_u8(a,uint32(I))=uint8(J)
*_u8(a,uint32(I+J))=uint8(ag)
al=2
*_i32(a,uint32(u+ah<<(uint(al)%32)+J<<(uint(al)%32)))=ae
am=w+1
if am!=96{w=am
goto I
}
bn= *_i32(a,uint32(l0)+40)
bo= *_i32(a,uint32(l0)+92)
K=bo
L=bn
goto A
J:ak=0
goto K
B:as=an
goto C
D:N=as
goto E
G:bq= *_i32(a,uint32(l0)+4)
br= *_i32(a,uint32(l0)+36)
l=y
L:aw=v+l&7<<2
ax= *_i32(a,uint32(aw))
bL= *_i64(a,uint32(l0)+80)
bM= *_i64(a,uint32(l+(bq+8)))
bN=int64(uint64(bL^bM*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-br))%64))
*_u32(a,uint32(aw))=uint32(bN)
ay=int32(uint32(ax)>>4)&268435440
Q=P+ay
az=15
bs=int32(*_u8(a,uint32(Q)))
aA=(bs-1)&az
if aA!=0{goto M
}
aB=az
N:R=aB+aA
*_u8(a,uint32(Q))=uint8(R)
*_u8(a,uint32(R+Q))=uint8(ax)
aC=2
*_i32(a,uint32(O+ay<<(uint(aC)%32)+R<<(uint(aC)%32)))=l
aD=l+1
if uint32(aD)<uint32(b){l=aD
goto L
}
goto H
M:aB=0
goto N
j:aR=b-aQ
goto k
l:aS=G
goto m
n:aU=aT
goto o
q:aY= *_i32(a,uint32(aG+aX<<2))
if uint32(aY)<uint32(aS){q=p
goto a
}
*_i32(a,uint32(s+p<<2))=aY
aZ=1
T=S-aZ
C=p+aZ
goto r
s:a2=0
goto t
u:ab=3
goto d
f:if uint32(l2-1)<=uint32(h){i=h
aa=r
goto g
}
bB=int32(*_u16(a,uint32(r)))
bC=int32(*_u16(a,uint32(h)))
if bB!=bC{i=h
aa=r
goto g
}
bd=2
i=h+bd
aa=r+bd
g:if uint32(i)<uint32(l2){goto O
}
be=i
P:j=be-l1
goto c
w:h=l1
r=Y
goto f
x:D=0
Q:a9=D+(X+(d+a4))
Z=D+(l1+a4)
if uint32(a5)<=uint32(Z){h=Z
r=a9
goto f
}
ba=D+4
bb= *_i32(a,uint32(a9))
bc= *_i32(a,uint32(Z))
if bb==bc{D=ba
goto Q
}
j=int32(uint32(base.I32_ctz(bc^bb))>>3)+ba
goto c
O:bD=int32(*_u8(a,uint32(aa)))
bE=int32(*_u8(a,uint32(i)))
be=i+base.B2i32(bD==bE)
goto P
}
func Fn14923(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b0,C,d,b,b1,au,S,av,b2,T,aw,ax,ay,az,U,D int32
var E,b3,F,r,G,aA,aB,aC,aD,aE,V,aF,b4,aG,aH,W int32
var aI,aJ,b5,b6,X,Y,h,aK,aL,aM,aN,aO,aP,Z,b7,aQ int32
var H,aR,aS,I,aa,ab,b8,b9,s,aT,aU,aV,aW,ac,aX,ca int32
var aY,aZ,ad,a0,a1,a2,cb,t,a3,a4,J,cc,a5,a6,K,ae int32
var af,a7,cd,a8,L,a9,ba,ce,bb,bc,bd,be,ag,u,bf,bg int32
var bh,ah,N,v,bi,bj,bk,ai,bl,bm,aj,c,bn,ak,e,w int32
var al,bo,cf,cg,bp,bq,O,br,am,bs,bt,bu,an,ch,ci,x int32
var bv,P,bw,bx,by,i,bz,bA,bB,bC,bD,y,j,cj,ck,bE int32
var ao,k,cl,cm,bF,f,Q,bG,bH,bI,bJ,bK,l,bL,bM,bN int32
var bO,bP,z,n,cn,co,bQ,ap,o,cp,cq,bR,aq,bS,p,A int32
var cr,cs,bT,q,ar,ct,cu,bU,g,B,bV,as,bW int32
var bX,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,bY,at,R int64
var bZ int64
b0=m.G0
C=b0-256
m.G0=C
d= *_i32(a,uint32(l0)+4)
b=l1-d
b1= *_i32(a,uint32(l0)+184)
au=int32(1)<<(uint(b1)%32)
S= *_i32(a,uint32(l0)+16)
if uint32(au)<uint32(b-S){goto m
}
av=S
n:b2= *_i32(a,uint32(l0)+24)
T= *_i32(a,uint32(l0)+12)
aw= *_i32(a,uint32(l0)+8)
ax=6
ay= *_i32(a,uint32(l0)+196)
if uint32(ax)<=uint32(ay){goto o
}
az=ay
p:bX= *_i64(a,uint32(l0)+80)
U= *_i32(a,uint32(l0)+36)
D= *_i32(a,uint32(l0)+40)
E= *_i32(a,uint32(l0)+92)
b3= *_i32(a,uint32(l0)+220)
if b3==0{goto q
}
*_i32(a,uint32(l0)+28)=b
cG= *_i64(a,uint32(l1))
t=base.I32_wrap_i64(int64(uint64(cG*-3523014627271114752^bX)>>(uint(base.I64_extend_i32_u(56-U))%64)))
r:if b2!=0{goto s
}
a3=av
t:a4=T+aw
J=d+T
cc= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=cc+t
a5=t&255*16843009
a6=int32(uint32(t)>>2)&1073741760
K=D+a6
ae=int32(*_u8(a,uint32(K)))
af=72
bY=0
u:a7=af+K
cd= *_i32(a,uint32(a7-12))
a8=cd^a5
L= -2139062144
a9=16843009
ba=2113665
ce= *_i32(a,uint32(a7-16))
bb=ce^a5
at=base.I64_extend_i32_u(int32(uint32((a8|L-a9|a8)&L*ba)>>24)&240)|bY<<8|base.I64_extend_i32_u(int32(uint32((bb|L-a9|bb)&L*ba)>>28))
bc=af-8
if 11<bc{af=bc
bY=at
goto u
}
bd=E+a6<<2
be=0
if at== -1{v=be
goto a
}
ag=int32(1)<<(uint(az)%32)
R=base.I64_rotr(at^-1,base.I64_extend_i32_u(ae))
u=be
v:bf=(base.I32_wrap_i64(base.I64_ctz(R))+ae)&63
if bf!=0{goto w
}
ah=ag
N=u
x:bZ=(R-1)&R
if bZ==0{v=N
goto a
}
if ah!=0{ag=ah
R=bZ
u=N
goto v
}
v=N
a:bi=63
bj=(ae-1)&bi
if bj!=0{goto y
}
bk=bi
z:ai=bk+bj
*_u8(a,uint32(K))=uint8(ai)
*_u8(a,uint32(ai+K))=uint8(t)
bl= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bl+1
*_i32(a,uint32(bd+ai<<2))=bl
if v==0{goto A
}
bm=4
aj=3
c=l1+bm
bn=l2-aj
ak=0
e=aj
B:w= *_i32(a,uint32(C+ak<<2))
if uint32(T)<=uint32(w){goto C
}
an=w+aw
ch= *_i32(a,uint32(an))
ci= *_i32(a,uint32(l1))
if ch!=ci{B=e
goto b
}
x=an+4
bv=c+(a4-x)
if uint32(bv)<uint32(l2){goto D
}
P=l2
E:bw=P-3
if uint32(c)<uint32(bw){goto F
}
y=x
j=c
G:if uint32(P-1)<=uint32(j){ao=y
k=j
goto e
}
cj=int32(*_u16(a,uint32(y)))
ck=int32(*_u16(a,uint32(j)))
if cj!=ck{ao=y
k=j
goto e
}
bE=2
ao=y+bE
k=j+bE
e:if uint32(k)<uint32(P){goto H
}
bF=k
I:f=bF-c
f:if a4==f+x{goto J
}
bS=f
K:g=bS+4
c:if uint32(g)<=uint32(e){B=e
goto b
}
*_i32(a,uint32(l3))=b+aj-w
if l1+g==l2{as=g
goto g
}
B=g
b:bV=ak+1
if bV!=v{ak=bV
e=B
goto B
}
as=B
g:m.G0=C+256
return as
m:av=b-au
goto n
o:az=ax
goto p
q:F=l0+44
r= *_i32(a,uint32(l0)+28)
if uint32(b-r)<385{goto L
}
if uint32(r)<=4294967199{goto M
}
X=D
Y=E
N:h=b-32
aK=8
aL=1
aM=l1+aL
aN=h+d
aO=aM-aN+aL
if uint32(aK)<=uint32(aO){goto O
}
aP=aO
P:if uint32(aN)<=uint32(aM){goto Q
}
Z=0
R:if uint32(h+Z)<=uint32(h){I=h
aa=X
ab=Y
goto h
}
b7= *_i32(a,uint32(l0)+36)
cy= *_i64(a,uint32(l0)+80)
aQ=Z
H=h
S:cz= *_i64(a,uint32(H+d))
cA=int64(uint64(cz*-3523014627271114752^cy)>>(uint(base.I64_extend_i32_u(56-b7))%64))
*_u32(a,uint32(F+H&7<<2))=uint32(cA)
aR=1
aS=aQ-aR
if aS!=0{aQ=aS
H=H+aR
goto S
}
I=h
aa=X
ab=Y
h:if uint32(I)<uint32(b){goto T
}
U: *_i32(a,uint32(l0)+28)=b
a2=F+b&7<<2
cb= *_i32(a,uint32(a2))
cE= *_i64(a,uint32(b+d)+8)
cF=int64(uint64(cE*-3523014627271114752^bX)>>(uint(base.I64_extend_i32_u(56-U))%64))
*_u32(a,uint32(a2))=uint32(cF)
t=cb
goto r
L:I=r
aa=D
ab=E
goto h
M:G=0
V:aA=r+G
aB=2
aC=F+aA&7<<(uint(aB)%32)
aD= *_i32(a,uint32(aC))
cv= *_i64(a,uint32(l0)+80)
cw= *_i64(a,uint32(G+(r+d+8)))
cx=int64(uint64(cv^cw*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-U))%64))
*_u32(a,uint32(aC))=uint32(cx)
aE=int32(uint32(aD)>>(uint(aB)%32))&1073741760
V=D+aE
aF=63
b4=int32(*_u8(a,uint32(V)))
aG=(b4-1)&aF
if aG!=0{goto W
}
aH=aF
X:W=aH+aG
*_u8(a,uint32(V))=uint8(W)
*_u8(a,uint32(V+W))=uint8(aD)
aI=2
*_i32(a,uint32(E+aE<<(uint(aI)%32)+W<<(uint(aI)%32)))=aA
aJ=G+1
if aJ!=96{G=aJ
goto V
}
b5= *_i32(a,uint32(l0)+92)
b6= *_i32(a,uint32(l0)+40)
X=b6
Y=b5
goto N
W:aH=0
goto X
O:aP=aK
goto P
Q:Z=aP
goto R
T:b8= *_i32(a,uint32(l0)+4)
b9= *_i32(a,uint32(l0)+36)
s=I
Y:aT=2
aU=F+s&7<<(uint(aT)%32)
aV= *_i32(a,uint32(aU))
cB= *_i64(a,uint32(l0)+80)
cC= *_i64(a,uint32(s+(b8+8)))
cD=int64(uint64(cB^cC*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-b9))%64))
*_u32(a,uint32(aU))=uint32(cD)
aW=int32(uint32(aV)>>(uint(aT)%32))&1073741760
ac=aa+aW
aX=63
ca=int32(*_u8(a,uint32(ac)))
aY=(ca-1)&aX
if aY!=0{goto Z
}
aZ=aX
aa:ad=aZ+aY
*_u8(a,uint32(ac))=uint8(ad)
*_u8(a,uint32(ac+ad))=uint8(aV)
a0=2
*_i32(a,uint32(ab+aW<<(uint(a0)%32)+ad<<(uint(a0)%32)))=s
a1=s+1
if uint32(a1)<uint32(b){s=a1
goto Y
}
goto U
Z:aZ=0
goto aa
s:a3=S
goto t
w:bg= *_i32(a,uint32(bd+bf<<2))
if uint32(bg)<uint32(a3){v=u
goto a
}
*_i32(a,uint32(C+u<<2))=bg
bh=1
ah=ag-bh
N=u+bh
goto x
y:bk=0
goto z
A:as=3
goto g
i:if uint32(l2-1)<=uint32(p){q=p
ar=A
goto j
}
cr=int32(*_u16(a,uint32(A)))
cs=int32(*_u16(a,uint32(p)))
if cr!=cs{q=p
ar=A
goto j
}
bT=2
q=p+bT
ar=A+bT
j:if uint32(q)<uint32(l2){goto ab
}
bU=q
ac:g=bU-l1
goto c
ad:g=int32(uint32(base.I32_ctz(bp^bq))>>3)
goto c
C:al=w+d
bo=3
cf= *_i32(a,uint32(al+e-bo))
cg= *_i32(a,uint32(l1+e-bo))
if cf!=cg{B=e
goto b
}
if uint32(bn)<=uint32(l1){goto ae
}
bp= *_i32(a,uint32(al))
bq= *_i32(a,uint32(l1))
if bp!=bq{goto ad
}
O=0
af:br=O+(w+(d+bm))
am=c+O
if uint32(bn)<=uint32(am){p=am
A=br
goto i
}
bs=O+4
bt= *_i32(a,uint32(br))
bu= *_i32(a,uint32(am))
if bt==bu{O=bs
goto af
}
g=int32(uint32(base.I32_ctz(bu^bt))>>3)+bs
goto c
ae:p=l1
A=al
goto i
ag:f=int32(uint32(base.I32_ctz(bx^by))>>3)
goto f
D:P=bv
goto E
F:bx= *_i32(a,uint32(x))
by= *_i32(a,uint32(c))
if bx!=by{goto ag
}
bW=8
i=0
ah:bz=i+(l1+bW)
if uint32(bw)<=uint32(bz){goto ai
}
bA=i+4
bB= *_i32(a,uint32(i+(an+bW)))
bC= *_i32(a,uint32(bz))
if bB==bC{i=bA
goto ah
}
f=int32(uint32(base.I32_ctz(bC^bB))>>3)+bA
goto f
ai:bD=4
y=x+i+bD
j=c+i+bD
goto G
H:cl=int32(*_u8(a,uint32(ao)))
cm=int32(*_u8(a,uint32(k)))
bF=k+base.B2i32(cl==cm)
goto I
J:Q=c+f
bG=l2-3
if uint32(bG)<=uint32(Q){goto aj
}
bH= *_i32(a,uint32(J))
bI= *_i32(a,uint32(Q))
if bH!=bI{goto ak
}
bJ=4
bK=c+f
l=0
al:bL=bK+bJ+l
if uint32(bG)<=uint32(bL){goto am
}
bM=l+4
bN= *_i32(a,uint32(l+(J+bJ)))
bO= *_i32(a,uint32(bL))
if bN==bO{l=bM
goto al
}
aq=int32(uint32(base.I32_ctz(bN^bO))>>3)+bM
k:bS=aq+f
goto K
ak:aq=int32(uint32(base.I32_ctz(bH^bI))>>3)
goto k
d:if uint32(o)<uint32(l2){goto an
}
bR=o
ao:aq=bR-Q
goto k
l:if uint32(l2-1)<=uint32(n){ap=z
o=n
goto d
}
cn=int32(*_u16(a,uint32(z)))
co=int32(*_u16(a,uint32(n)))
if cn!=co{ap=z
o=n
goto d
}
bQ=2
ap=z+bQ
o=n+bQ
goto d
aj:z=J
n=Q
goto l
am:bP=4
z=J+l+bP
n=bK+l+bP
goto l
an:cp=int32(*_u8(a,uint32(ap)))
cq=int32(*_u8(a,uint32(o)))
bR=o+base.B2i32(cp==cq)
goto ao
ab:ct=int32(*_u8(a,uint32(ar)))
cu=int32(*_u8(a,uint32(q)))
bU=q+base.B2i32(ct==cu)
goto ac
}
func Fn14926(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b0,C,d,b,b1,au,S,av,b2,T,aw,ax,ay,az,U,D int32
var E,b3,F,r,G,aA,aB,aC,aD,aE,V,aF,b4,aG,aH,W int32
var aI,aJ,b5,b6,X,Y,h,aK,aL,aM,aN,aO,aP,Z,b7,aQ int32
var H,aR,aS,I,aa,ab,b8,b9,s,aT,aU,aV,aW,ac,aX,ca int32
var aY,aZ,ad,a0,a1,a2,cb,t,a3,a4,J,cc,a5,a6,K,ae int32
var af,a7,cd,a8,L,a9,ba,ce,bb,bc,bd,be,ag,u,bf,bg int32
var bh,ah,N,v,bi,bj,bk,ai,bl,bm,aj,c,bn,ak,e,w int32
var al,bo,cf,cg,bp,bq,O,br,am,bs,bt,bu,an,ch,ci,x int32
var bv,P,bw,bx,by,i,bz,bA,bB,bC,bD,y,j,cj,ck,bE int32
var ao,k,cl,cm,bF,f,Q,bG,bH,bI,bJ,bK,l,bL,bM,bN int32
var bO,bP,z,n,cn,co,bQ,ap,o,cp,cq,bR,aq,bS,p,A int32
var cr,cs,bT,q,ar,ct,cu,bU,g,B,bV,as,bW int32
var bX,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,bY,at,R int64
var bZ int64
b0=m.G0
C=b0-256
m.G0=C
d= *_i32(a,uint32(l0)+4)
b=l1-d
b1= *_i32(a,uint32(l0)+184)
au=int32(1)<<(uint(b1)%32)
S= *_i32(a,uint32(l0)+16)
if uint32(au)<uint32(b-S){goto m
}
av=S
n:b2= *_i32(a,uint32(l0)+24)
T= *_i32(a,uint32(l0)+12)
aw= *_i32(a,uint32(l0)+8)
ax=6
ay= *_i32(a,uint32(l0)+196)
if uint32(ax)<=uint32(ay){goto o
}
az=ay
p:bX= *_i64(a,uint32(l0)+80)
U= *_i32(a,uint32(l0)+36)
D= *_i32(a,uint32(l0)+40)
E= *_i32(a,uint32(l0)+92)
b3= *_i32(a,uint32(l0)+220)
if b3==0{goto q
}
*_i32(a,uint32(l0)+28)=b
cG= *_i64(a,uint32(l1))
t=base.I32_wrap_i64(int64(uint64(cG*-3523014627193847808^bX)>>(uint(base.I64_extend_i32_u(56-U))%64)))
r:if b2!=0{goto s
}
a3=av
t:a4=T+aw
J=d+T
cc= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=cc+t
a5=t&255*16843009
a6=int32(uint32(t)>>2)&1073741760
K=D+a6
ae=int32(*_u8(a,uint32(K)))
af=72
bY=0
u:a7=af+K
cd= *_i32(a,uint32(a7-12))
a8=cd^a5
L= -2139062144
a9=16843009
ba=2113665
ce= *_i32(a,uint32(a7-16))
bb=ce^a5
at=base.I64_extend_i32_u(int32(uint32((a8|L-a9|a8)&L*ba)>>24)&240)|bY<<8|base.I64_extend_i32_u(int32(uint32((bb|L-a9|bb)&L*ba)>>28))
bc=af-8
if 11<bc{af=bc
bY=at
goto u
}
bd=E+a6<<2
be=0
if at== -1{v=be
goto a
}
ag=int32(1)<<(uint(az)%32)
R=base.I64_rotr(at^-1,base.I64_extend_i32_u(ae))
u=be
v:bf=(base.I32_wrap_i64(base.I64_ctz(R))+ae)&63
if bf!=0{goto w
}
ah=ag
N=u
x:bZ=(R-1)&R
if bZ==0{v=N
goto a
}
if ah!=0{ag=ah
R=bZ
u=N
goto v
}
v=N
a:bi=63
bj=(ae-1)&bi
if bj!=0{goto y
}
bk=bi
z:ai=bk+bj
*_u8(a,uint32(K))=uint8(ai)
*_u8(a,uint32(ai+K))=uint8(t)
bl= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bl+1
*_i32(a,uint32(bd+ai<<2))=bl
if v==0{goto A
}
bm=4
aj=3
c=l1+bm
bn=l2-aj
ak=0
e=aj
B:w= *_i32(a,uint32(C+ak<<2))
if uint32(T)<=uint32(w){goto C
}
an=w+aw
ch= *_i32(a,uint32(an))
ci= *_i32(a,uint32(l1))
if ch!=ci{B=e
goto b
}
x=an+4
bv=c+(a4-x)
if uint32(bv)<uint32(l2){goto D
}
P=l2
E:bw=P-3
if uint32(c)<uint32(bw){goto F
}
y=x
j=c
G:if uint32(P-1)<=uint32(j){ao=y
k=j
goto e
}
cj=int32(*_u16(a,uint32(y)))
ck=int32(*_u16(a,uint32(j)))
if cj!=ck{ao=y
k=j
goto e
}
bE=2
ao=y+bE
k=j+bE
e:if uint32(k)<uint32(P){goto H
}
bF=k
I:f=bF-c
f:if a4==f+x{goto J
}
bS=f
K:g=bS+4
c:if uint32(g)<=uint32(e){B=e
goto b
}
*_i32(a,uint32(l3))=b+aj-w
if l1+g==l2{as=g
goto g
}
B=g
b:bV=ak+1
if bV!=v{ak=bV
e=B
goto B
}
as=B
g:m.G0=C+256
return as
m:av=b-au
goto n
o:az=ax
goto p
q:F=l0+44
r= *_i32(a,uint32(l0)+28)
if uint32(b-r)<385{goto L
}
if uint32(r)<=4294967199{goto M
}
X=D
Y=E
N:h=b-32
aK=8
aL=1
aM=l1+aL
aN=h+d
aO=aM-aN+aL
if uint32(aK)<=uint32(aO){goto O
}
aP=aO
P:if uint32(aN)<=uint32(aM){goto Q
}
Z=0
R:if uint32(h+Z)<=uint32(h){I=h
aa=X
ab=Y
goto h
}
b7= *_i32(a,uint32(l0)+36)
cy= *_i64(a,uint32(l0)+80)
aQ=Z
H=h
S:cz= *_i64(a,uint32(H+d))
cA=int64(uint64(cz*-3523014627193847808^cy)>>(uint(base.I64_extend_i32_u(56-b7))%64))
*_u32(a,uint32(F+H&7<<2))=uint32(cA)
aR=1
aS=aQ-aR
if aS!=0{aQ=aS
H=H+aR
goto S
}
I=h
aa=X
ab=Y
h:if uint32(I)<uint32(b){goto T
}
U: *_i32(a,uint32(l0)+28)=b
a2=F+b&7<<2
cb= *_i32(a,uint32(a2))
cE= *_i64(a,uint32(b+d)+8)
cF=int64(uint64(cE*-3523014627193847808^bX)>>(uint(base.I64_extend_i32_u(56-U))%64))
*_u32(a,uint32(a2))=uint32(cF)
t=cb
goto r
L:I=r
aa=D
ab=E
goto h
M:G=0
V:aA=r+G
aB=2
aC=F+aA&7<<(uint(aB)%32)
aD= *_i32(a,uint32(aC))
cv= *_i64(a,uint32(l0)+80)
cw= *_i64(a,uint32(G+(r+d+8)))
cx=int64(uint64(cv^cw*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-U))%64))
*_u32(a,uint32(aC))=uint32(cx)
aE=int32(uint32(aD)>>(uint(aB)%32))&1073741760
V=D+aE
aF=63
b4=int32(*_u8(a,uint32(V)))
aG=(b4-1)&aF
if aG!=0{goto W
}
aH=aF
X:W=aH+aG
*_u8(a,uint32(V))=uint8(W)
*_u8(a,uint32(V+W))=uint8(aD)
aI=2
*_i32(a,uint32(E+aE<<(uint(aI)%32)+W<<(uint(aI)%32)))=aA
aJ=G+1
if aJ!=96{G=aJ
goto V
}
b5= *_i32(a,uint32(l0)+92)
b6= *_i32(a,uint32(l0)+40)
X=b6
Y=b5
goto N
W:aH=0
goto X
O:aP=aK
goto P
Q:Z=aP
goto R
T:b8= *_i32(a,uint32(l0)+4)
b9= *_i32(a,uint32(l0)+36)
s=I
Y:aT=2
aU=F+s&7<<(uint(aT)%32)
aV= *_i32(a,uint32(aU))
cB= *_i64(a,uint32(l0)+80)
cC= *_i64(a,uint32(s+(b8+8)))
cD=int64(uint64(cB^cC*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-b9))%64))
*_u32(a,uint32(aU))=uint32(cD)
aW=int32(uint32(aV)>>(uint(aT)%32))&1073741760
ac=aa+aW
aX=63
ca=int32(*_u8(a,uint32(ac)))
aY=(ca-1)&aX
if aY!=0{goto Z
}
aZ=aX
aa:ad=aZ+aY
*_u8(a,uint32(ac))=uint8(ad)
*_u8(a,uint32(ac+ad))=uint8(aV)
a0=2
*_i32(a,uint32(ab+aW<<(uint(a0)%32)+ad<<(uint(a0)%32)))=s
a1=s+1
if uint32(a1)<uint32(b){s=a1
goto Y
}
goto U
Z:aZ=0
goto aa
s:a3=S
goto t
w:bg= *_i32(a,uint32(bd+bf<<2))
if uint32(bg)<uint32(a3){v=u
goto a
}
*_i32(a,uint32(C+u<<2))=bg
bh=1
ah=ag-bh
N=u+bh
goto x
y:bk=0
goto z
A:as=3
goto g
i:if uint32(l2-1)<=uint32(p){q=p
ar=A
goto j
}
cr=int32(*_u16(a,uint32(A)))
cs=int32(*_u16(a,uint32(p)))
if cr!=cs{q=p
ar=A
goto j
}
bT=2
q=p+bT
ar=A+bT
j:if uint32(q)<uint32(l2){goto ab
}
bU=q
ac:g=bU-l1
goto c
ad:g=int32(uint32(base.I32_ctz(bp^bq))>>3)
goto c
C:al=w+d
bo=3
cf= *_i32(a,uint32(al+e-bo))
cg= *_i32(a,uint32(l1+e-bo))
if cf!=cg{B=e
goto b
}
if uint32(bn)<=uint32(l1){goto ae
}
bp= *_i32(a,uint32(al))
bq= *_i32(a,uint32(l1))
if bp!=bq{goto ad
}
O=0
af:br=O+(w+(d+bm))
am=c+O
if uint32(bn)<=uint32(am){p=am
A=br
goto i
}
bs=O+4
bt= *_i32(a,uint32(br))
bu= *_i32(a,uint32(am))
if bt==bu{O=bs
goto af
}
g=int32(uint32(base.I32_ctz(bu^bt))>>3)+bs
goto c
ae:p=l1
A=al
goto i
ag:f=int32(uint32(base.I32_ctz(bx^by))>>3)
goto f
D:P=bv
goto E
F:bx= *_i32(a,uint32(x))
by= *_i32(a,uint32(c))
if bx!=by{goto ag
}
bW=8
i=0
ah:bz=i+(l1+bW)
if uint32(bw)<=uint32(bz){goto ai
}
bA=i+4
bB= *_i32(a,uint32(i+(an+bW)))
bC= *_i32(a,uint32(bz))
if bB==bC{i=bA
goto ah
}
f=int32(uint32(base.I32_ctz(bC^bB))>>3)+bA
goto f
ai:bD=4
y=x+i+bD
j=c+i+bD
goto G
H:cl=int32(*_u8(a,uint32(ao)))
cm=int32(*_u8(a,uint32(k)))
bF=k+base.B2i32(cl==cm)
goto I
J:Q=c+f
bG=l2-3
if uint32(bG)<=uint32(Q){goto aj
}
bH= *_i32(a,uint32(J))
bI= *_i32(a,uint32(Q))
if bH!=bI{goto ak
}
bJ=4
bK=c+f
l=0
al:bL=bK+bJ+l
if uint32(bG)<=uint32(bL){goto am
}
bM=l+4
bN= *_i32(a,uint32(l+(J+bJ)))
bO= *_i32(a,uint32(bL))
if bN==bO{l=bM
goto al
}
aq=int32(uint32(base.I32_ctz(bN^bO))>>3)+bM
k:bS=aq+f
goto K
ak:aq=int32(uint32(base.I32_ctz(bH^bI))>>3)
goto k
d:if uint32(o)<uint32(l2){goto an
}
bR=o
ao:aq=bR-Q
goto k
l:if uint32(l2-1)<=uint32(n){ap=z
o=n
goto d
}
cn=int32(*_u16(a,uint32(z)))
co=int32(*_u16(a,uint32(n)))
if cn!=co{ap=z
o=n
goto d
}
bQ=2
ap=z+bQ
o=n+bQ
goto d
aj:z=J
n=Q
goto l
am:bP=4
z=J+l+bP
n=bK+l+bP
goto l
an:cp=int32(*_u8(a,uint32(ap)))
cq=int32(*_u8(a,uint32(o)))
bR=o+base.B2i32(cp==cq)
goto ao
ab:ct=int32(*_u8(a,uint32(ar)))
cu=int32(*_u8(a,uint32(q)))
bU=q+base.B2i32(ct==cu)
goto ac
}
func Fn16074(m*base.Module,l0 int32,l1 float64)int32{a:=m.M
var o,aO,aP,aQ,w,aR,aS,e,aT,aU,d,aV,aW,aX,c,aY int32
var aZ,a0,b,a1,I,J,a2,a3,a4,x,K,L,a5,N,i,a6 int32
var O,a7,y,a8,z,j,a9,ba,P,bb,bc,bd,Q,R,be,S int32
var T,U,bf,k,bg,V,bh,W,X,Y,Z,aa,p,bi,h,f int32
var l,g,ab,ac,q,bj,ad,ae,bk,af,ag,ah,A,ai,bl,bm int32
var aj,bn,ak,al,am,B,C,an,D,bo,ao,r,E,ap,aq,ar int32
var as,at,au,F,av,aw,ax,bp,ay,bq,G,az,br int32
var s,bs,bt,bu,bv,t,u,v,bw,bx,by,bz int64
var bA,aA,aB,aC,bB,bC,n,aD,H,aE,aF,aG,aH,aI,aJ,aK float64
var aL,aM,aN float64
o=0
aO=m.G0
aP=m.G4
if aO-aP<65536{goto k
}
aQ=m.G0
m.G0=aQ-32
w= *_i32(a,uint32(l0))
if 11<uint32(w){goto i
}
if int32(1)<<(uint(w)%32)&3088==0{goto i
}
aR=int32(*_u16(a,uint32(l0)+24))
if aR&8190!=0{goto l
}
i:aS= *(*int32)(unsafe.Add(a,_consts[99]))
e=m.T0[aS].(func(*base.Module,int32)int32)(m,32)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if e==0{G=o
goto d
}
s=0
*_i64(a,uint32(e))=s
*_i64(a,uint32(e)+24)=s
*_i64(a,uint32(e)+16)=s
*_i64(a,uint32(e)+8)=s
*_i32(a,uint32(e))=w
bs= *_i64(a,uint32(l0))
*_i64(a,uint32(e))=bs
bt= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(e)+8)=bt
bu= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(e)+16)=bu
bv= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(e)+24)=bv
*_i32(a,uint32(e)+4)=0
az=e
m:br=m.G0
m.G0=br+32
return az
k:base.Wasm_trap_unreachable()
for{}
d:az=G
goto m
l:aU= *(*int32)(unsafe.Add(a,_consts[99]))
d=m.T0[aU].(func(*base.Module,int32)int32)(m,32)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if d==0{G=o
goto d
}
t=0
*_i64(a,uint32(d)+16)=t
*_i64(a,uint32(d))=t
*_i64(a,uint32(d)+24)=t
*_i64(a,uint32(d)+8)=t
*_f64(a,uint32(d)+16)=base.F64_sub(float64(0),l1)
*_i32(a,uint32(d))=12
aW= *_i32(a,uint32(l0))
aX= *(*int32)(unsafe.Add(a,_consts[99]))
c=m.T0[aX].(func(*base.Module,int32)int32)(m,32)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if c!=0{goto n
}
ay=o
o:Fn16058(m,d)
a=m.M
bq=m.ExcPending
if bq==0{G=ay
goto d
}
a:return 0
n:u=0
*_i64(a,uint32(c))=u
*_i64(a,uint32(c)+24)=u
*_i64(a,uint32(c)+16)=u
*_i64(a,uint32(c)+8)=u
*_i32(a,uint32(c))=aW
aZ= *_i32(a,uint32(l0))
a0= *(*int32)(unsafe.Add(a,_consts[99]))
b=m.T0[a0].(func(*base.Module,int32)int32)(m,32)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if b==0{goto p
}
v=0
*_i64(a,uint32(b))=v
*_i64(a,uint32(b)+24)=v
*_i64(a,uint32(b)+16)=v
*_i64(a,uint32(b)+8)=v
*_i32(a,uint32(b))=aZ
bw= *_i64(a,uint32(l0))
*_i64(a,uint32(b))=bw
bx= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=bx
by= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=by
bz= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=bz
I=0
*_i32(a,uint32(b)+4)=I
J= *_i32(a,uint32(b)+12)
if J&15==I{goto q
}
r:bA= *_f64(a,uint32(d)+16)
a2=int32(*_u16(a,uint32(b)+24))
*_f64(a,uint32(d)+16)=base.F64_sub(bA,base.F64_convert_i32_s(base.I32_extend16_s(a2<<3)>>4*60))
a3=int32(*_u16(a,uint32(b)+24))
a4=a3&57345
*_u16(a,uint32(b)+24)=uint16(a4)
x= *_i32(a,uint32(b)+12)
if x&496==0{goto s
}
L=x
t:a5= *_i32(a,uint32(d)+8)
N=15
aA=base.F64_convert_i32_s(a5+L&N-1)
aB=float64(12)
aC=base.F64_floor(base.F64_div(aA,aB))
i=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_sub(aA,base.F64_mul(aC,aB)),float64(1)))&N
a6= *_i32(a,uint32(c)+12)
O=i|a6&-16
*_i32(a,uint32(c)+12)=O
a7= *_i32(a,uint32(b)+8)
y=a7+base.I32_trunc_sat_f64_s(aC)
*_i32(a,uint32(c)+8)=y
if y==0{goto u
}
j=y
v:a9=int32(*_u16(a,uint32(c)+24))
ba=int32(*_u16(a,uint32(b)+24))
P=a9&-8191|ba&8190
*_u16(a,uint32(c)+24)=uint16(P)
bb=int32(*_u16(a,uint32(b)+24))
bc=P&65534|bb&1
*_u16(a,uint32(c)+24)=uint16(bc)
bB= *_f64(a,uint32(b)+16)
bC= *_f64(a,uint32(d)+16)
n=base.F64_add(bB,bC)
if base.F64_ne(n,float64(0))!=0{goto w
}
H=n
x: *_f64(a,uint32(c)+16)=H
bd= *_i32(a,uint32(b)+12)
Q=14
aE=base.F64_convert_i32_s(int32(uint32(bd)>>(uint(Q)%32))&63+base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(n)),float64(60)))))
aF=float64(60)
aG=base.F64_floor(base.F64_div(aE,aF))
R=base.I32_trunc_sat_f64_u(base.F64_sub(aE,base.F64_mul(aG,aF)))<<(uint(Q)%32)&1032192|O&-1032193
*_i32(a,uint32(c)+12)=R
be= *_i32(a,uint32(b)+12)
S=9
T=31
aH=base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(aG)+int32(uint32(be)>>(uint(S)%32))&T)
aI=float64(24)
aJ=base.F64_floor(base.F64_div(aH,aI))
U=base.I32_trunc_sat_f64_u(base.F64_sub(aH,base.F64_mul(aJ,aI)))<<(uint(S)%32)&15872|R&-15873
*_i32(a,uint32(c)+12)=U
bf= *_i32(a,uint32(b)+12)
k=int32(uint32(bf)>>4)&T
if 11<uint32(i-1){goto b
}
bg=base.I32_rem_s(j,int32(100))
if bg!=0{goto y
}
V=1
z:if V!=0{goto A
}
X= *_i32(a,uint32(i<<2)+uint32(_consts[100]))
if uint32(k)<=uint32(X){goto b
}
p=X
e:bi= *_i32(a,uint32(d)+12)
h=j
f=bi+(p+base.I32_trunc_sat_f64_s(aJ))
l=U
B:g=l&15
if f<=0{goto C
}
if 11<uint32(g-1){goto f
}
bm=base.I32_rem_s(h,int32(100))
if bm!=0{goto D
}
aj=1
E:if aj!=0{goto F
}
am= *_i32(a,uint32(g<<2)+uint32(_consts[100]))
if am<f{E=am
goto g
}
f: *_i32(a,uint32(c)+12)=f<<4&496|l&-497
B=11
C= *_i32(a,uint32(c))
if C==B{goto c
}
if base.F64_ne(H,float64(0))!=0{r=B
goto h
}
if l&1048064!=0{r=B
goto h
}
an=10
if C==an{goto c
}
D=1
bo=base.B2i32(g==D)
if base.B2i32(bo==0)&base.B2i32(f&31!=D)!=0{r=an
goto h
}
if g==D{goto c
}
ao=9
if C==ao{goto c
}
r=ao
h: *_i32(a,uint32(c))=r
c:aw=c
ax=b
G:Fn16058(m,ax)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
ay=aw
goto o
p:aw=o
ax=c
goto G
q: *_i32(a,uint32(b)+12)=J|1
goto r
s:K=x|16
*_i32(a,uint32(b)+12)=K
L=K
goto t
u:a8= *_i32(a,uint32(b)+8)
if a8<=0{goto H
}
z= -1
I: *_i32(a,uint32(c)+8)=z
j=z
goto v
H:z=1
goto I
w:aD=float64(60)
H=base.F64_sub(n,base.F64_mul(base.F64_floor(base.F64_div(n,aD)),aD))
goto x
b:Z=1
if uint32(k)<=uint32(Z){goto J
}
aa=k
K:p=aa
goto e
L:Y= *_i32(a,uint32(i<<2)+uint32(_consts[101]))
if uint32(Y)<uint32(k){p=Y
goto e
}
goto b
y:V=j&3
goto z
A:bh=base.I32_rem_s(j,int32(400))
if bh!=0{goto L
}
W= *_i32(a,uint32(i<<2)+uint32(_consts[100]))
if uint32(k)<=uint32(W){goto b
}
p=W
goto e
J:aa=Z
goto K
j:ar=g+aq
as=1
aM=base.F64_convert_i32_s(ar-as)
aN=base.F64_floor(base.F64_div(aM,float64(12)))
at=h+base.I32_trunc_sat_f64_s(aN)
if ar<=0{goto M
}
au=as
N:if at!=0{goto O
}
F=au
P: *_i32(a,uint32(c)+8)=F
av=base.I32_trunc_sat_f64_u(base.F64_add(base.F64_sub(aM,base.F64_mul(aN,float64(12))),float64(1)))&15|l&-16
*_i32(a,uint32(c)+12)=av
h=F
f=ap
l=av
goto B
C:ab=24106944
aK=base.F64_convert_i32_s(g-2)
aL=base.F64_floor(base.F64_div(aK,float64(12)))
ac=h+base.I32_trunc_sat_f64_s(aL)
if ac!=0{goto Q
}
q= -1
R:bj=base.I32_rem_s(q,int32(100))
if bj!=0{goto S
}
ad=ab
T:if q&3!=0{goto U
}
ae=ad
V:bk=base.I32_rem_s(q,int32(400))
if bk!=0{goto W
}
af=24106896
X:ag=1
ah=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_sub(aK,base.F64_mul(aL,float64(12))),float64(1)))
if ah<=ag{goto Y
}
A=ah
Z:if 12<=A{goto aa
}
ai=A
ab:bl= *_i32(a,uint32(af+ai<<2-4))
ap=bl+f
aq= -1
goto j
Q:q=ac
goto R
S:ad=24106896
goto T
U:ae=ab
goto V
W:af=ae
goto X
Y:A=ag
goto Z
aa:ai=12
goto ab
g:ap=f-E
aq=1
goto j
D:aj=h&3
goto E
F:bn=base.I32_rem_s(h,int32(400))
if bn==0{goto ac
}
al= *_i32(a,uint32(g<<2)+uint32(_consts[101]))
if f<=al{goto f
}
E=al
goto g
ac:ak= *_i32(a,uint32(g<<2)+uint32(_consts[100]))
if ak<f{E=ak
goto g
}
goto f
M:au= -1
goto N
O:F=at
goto P
}
func Fn17793(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,gK,gL,gM,gN,gO,cR,gP,l,cS,gQ,gR,gS,cT,gT,gU int32
var cU,cV,gV,gW,cW,gX,gY,gZ,cX,g0,g1,ab,g2,g3,g4,g5 int32
var g6,cY,g7,g8,n,ac,ad,ae,g9,cZ,ha,af,A,c0,c1,c2 int32
var ag,c3,c4,ah,ai,c5,c6,aj,ak,c7,al,am,c8,an,ao,c9 int32
var da,db,dc,dd,de,df,dg,hb,ap,dh,di,aq,dj,ar,as,dk int32
var at,au,dl,av,aw,dm,dn,ax,i,ay,B,do,C,hc,hd,az int32
var he,dp,hf,aA,hg,aB,c,hh,h,hi,e,hj,hk,hl,hm,hn int32
var ho,dq,dr,aC,aD,aE,hp,ds,hq,aF,D,dt,du,dv,aG,dw int32
var dx,aH,aI,dy,dz,aJ,aK,dA,aL,aM,dB,aN,aO,dC,dD,dE int32
var dF,dG,dH,dI,dJ,hr,aP,dK,dL,aQ,dM,aR,aS,dN,aT,aU int32
var dO,aV,aW,dP,dQ,aX,dR,o,aY,dS,dT,aZ,p,dU,dV,dW int32
var hs,dX,a0,q,a1,dY,dZ,ht,hu,d0,d1,d2,d3,d4,r,a2 int32
var a3,a4,hv,d5,hw,a5,E,d6,d7,d8,a6,d9,ea,a7,a8,eb int32
var ec,a9,ba,ed,bb,bc,ee,bd,be,ef,eg,eh,ei,ej,ek,el int32
var em,hx,bf,en,eo,bg,ep,bh,bi,eq,bj,bk,er,bl,bm,es int32
var et,bn,eu,F,ev,bo,ew,ex,bp,s,ey,ez,eA,hy,eB,bq int32
var t,br,eC,eD,hz,hA,eE,eF,eG,eH,eI,G,eJ,eK,hB,eL int32
var bs,hC,H,eM,I,bt,bu,eN,eO,hD,hE,bv,bw,bx,eP,hF int32
var hG,by,hH,hI,eQ,eR,eS,hJ,eT,J,hK,hL,eU,hM,eV,hN int32
var eW,bz,hO,K,eX,L,bA,bB,eY,eZ,hP,hQ,bC,bD,bE,e0 int32
var hR,hS,bF,hT,hU,e1,e2,bG,hV,N,e3,hW,hX,bH,hY,hZ int32
var h0,h1,h2,e4,h3,h4,h5,h6,j,bI,O,e5,P,h7,h8,bJ int32
var h9,e6,bK,ia,bL,b,ib,f,ic,g,id,Q,ie,ig,ih,ii int32
var ij,ik,il,im,in,io,ip,e7,iq,ir,bM,bN,bO,is,e8,it int32
var bP,R,e9,fa,fb,bQ,fc,fd,bR,bS,fe,ff,bT,bU,fg,bV int32
var bW,fh,bX,bY,fi,fj,fk,fl,fm,fn,fo,fp,iu,bZ,fq,fr int32
var b0,fs,b1,b2,ft,b3,b4,fu,b5,b6,fv,fw,b7,fx,u,b8 int32
var fy,fz,b9,v,fA,fB,fC,iv,fD,ca,w,cb,fE,fF,iw,ix int32
var fG,fH,fI,fJ,fK,x,cc,cd,ce,iy,fL,iz,cf,S,fM,fN int32
var fO,cg,fP,fQ,ch,ci,fR,fS,cj,ck,fT,cl,cm,fU,cn,co int32
var fV,fW,fX,fY,fZ,f0,f1,f2,iA,cp,f3,f4,cq,f5,cr,cs int32
var f6,ct,cu,f7,cv,cw,f8,f9,cx,ga,T,gb,cy,gc,gd,cz int32
var y,ge,gf,gg,iB,gh,cA,z,cB,gi,gj,iC,iD,gk,gl,gm int32
var gn,gp,U,gq,gr,iE,gs,cC,iF,V,gt,W,cD,cE,gu,gv int32
var iG,iH,cF,cG,cH,gw,iI,iJ,cI,iK,iL,gx,gy,gz,iM,gA int32
var X,iN,iO,gB,iP,gC,iQ,gD,cJ,iR,Y,gE,Z,cK,cL,gF int32
var gG,iS,iT,cM,cN,cO,gH,iU,iV,cP,iW,iX,gI,gJ,cQ,iY int32
var aa,iZ,i0,k,i1 int32
d=l2
gK=m.G0
gL=m.G4
if gK-gL<65536{goto K
}
gM=m.G0
m.G0=gM-32
if l1==0{goto L
}
l= *_i32(a,uint32(l0))
cS= *_i32(a,uint32(l)+76)
if cS!=0{goto q
}
gQ=int32(*_u8(a,uint32(l)))
if gQ&1!=0{goto q
}
Fn17928(m)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
Fn17929(m,9122508,83,8517837)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
cT=0
Fn17930(m,16,786689,cT,cT)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
k=0
b:i1=m.G0
m.G0=i1+32
return k
K:base.Wasm_trap_unreachable()
for{}
L:Fn17928(m)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
Fn17929(m,9122508,78,8517837)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
cR=0
Fn17930(m,16,786690,cR,cR)
a=m.M
gP=m.ExcPending
if gP==0{k=0
goto b
}
a:return 0
q:gU= *_i32(a,uint32(l1))
if gU==l{goto M
}
N:Fn17928(m)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
Fn17929(m,9122508,87,8517837)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
cW=0
Fn17930(m,16,101,cW,cW)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
k=0
goto b
f:gY=int32(*_u8(a,uint32(l)))
if gY&1!=0{goto O
}
iZ=m.T0[cS].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,d,l3,l4,l5)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
k=iZ
goto b
M:cU= *_i32(a,uint32(l0)+16)
if cU==0{goto f
}
cV= *_i32(a,uint32(l1)+4)
if cV==0{goto f
}
if cU==cV{goto f
}
goto N
O:gZ= *_i32(a,uint32(l)+4)
if gZ==406{goto P
}
if int32(1)<<(uint(d)%32)&84!=0{goto Q
}
e3=0
R:if e3==0{goto S
}
hZ=Fn17777(m,l0,l1)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
if hZ!=0{goto T
}
h5=Fn17770(m,l0)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
j=base.I32_div_s(h5+7,int32(8))
bI=1
O=j+bI
e5=j<<(uint(bI)%32)
if d==2{goto U
}
P=e5|bI
V:if l3==0{goto W
}
if uint32(l4)<uint32(P){goto X
}
e6=0
if l5==e6{goto Y
}
bL=e6
b=l5
Z:Fn17286(m,b)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
f=Fn17288(m,b)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
g=Fn17288(m,b)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
Q=Fn17288(m,b)
a=m.M
ie=m.ExcPending
if ie!=0{goto a
}
if Q==0{goto c
}
ig=Fn17776(m,l0,l1,f,g,b)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
if ig==0{goto c
}
*_u8(a,uint32(l3))=uint8(d)
if d==4{goto g
}
ii= *_i32(a,uint32(f)+4)
if ii==0{goto g
}
ij= *_i32(a,uint32(l0))
ik= *_i32(a,uint32(ij)+136)
il=m.T0[ik].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,Q,g,f,b)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
if il==0{goto c
}
in= *_i32(a,uint32(Q)+4)
if in<=0{goto aa
}
io= *_i32(a,uint32(Q))
ip= *_i32(a,uint32(io))
e7=ip&1
ab:if e7==0{goto g
}
iq=int32(*_u8(a,uint32(l3)))
ir=iq+1
*_u8(a,uint32(l3))=uint8(ir)
g:bM=0
bN= *_i32(a,uint32(f)+4)
bO=bN-1
is=int32(*_u8(a,uint32(f)+16))
if is&4!=0{goto ac
}
if bN==0{goto ad
}
iu= *_i32(a,uint32(f))
bZ= *_i32(a,uint32(iu+bO<<2))
fq=0
fr=16
b0=int32(uint32(bZ)>>(uint(fr)%32))
if b0!=0{goto ae
}
fs=fq
af:if b0!=0{goto ag
}
b1=bZ
ah:b2=int32(uint32(b1)>>8)
if b2!=0{goto ai
}
ft=0
aj:if b2!=0{goto ak
}
b3=b1
al:b4=int32(uint32(b3)>>4)
if b4!=0{goto am
}
fu=0
an:if b4!=0{goto ao
}
b5=b3
ap:b6=int32(uint32(b5)>>2)
if b6!=0{goto aq
}
fv=0
ar:if b6!=0{goto as
}
fw=b5
at:b7=bO<<5|base.B2i32(bZ!=fq)|fs|ft|fu|fv+base.B2i32(1<uint32(fw))
r:fx=base.I32_div_s(b7+7,int32(-8))
u=fx+j
if uint32(j)<uint32(u){goto au
}
if u!=0{goto av
}
b8=1
aw:fy=b8+l3
fz=0
b9=Fn17304(m,f)
a=m.M
v=base.I32_div_s(b9+7,int32(8))
fA= *_i32(a,uint32(f)+8)
if fA==fz{goto ax
}
if uint32(b9+14)<15{goto ay
}
fB=1
fC=0
iv= *_i32(a,uint32(f)+4)
fD=2
ca=fC-iv<<(uint(fD)%32)
w=fC
cb=v
fE=fz
az:fF=31
iw= *_i32(a,uint32(f))
ix= *_i32(a,uint32(iw+w&-4))
fG=255
fH=ca>>(uint(fF)%32)&int32(uint32(ix)>>(uint(w<<3)%32))&fG
fI=fH+fE
*_u8(a,uint32(cb+(fy-fB)))=uint8(fI)
fJ=1
fK=cb-fJ
if fK!=0{ca=ca+fJ
w=int32(uint32(w+(fB-fA<<(uint(fD)%32)))>>(uint(fF)%32))+w
cb=fK
fE=base.B2i32(uint32(fI&fG)<uint32(fH))
goto az
}
aA:x=v
h:if O!=b8+x{goto aB
}
if 4<=uint32(d){goto aC
}
gq=O
aD:if gq!=P{goto aE
}
if b!=0{goto aF
}
s:gz=bL
aG:Fn17285(m,gz)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
gA=P
aH:aa=gA
i:k=aa
goto b
P:if int32(1)<<(uint(d)%32)&84!=0{goto aI
}
cX=0
aJ:if cX==0{goto aK
}
g3=Fn17777(m,l0,l1)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
if g3!=0{goto aL
}
n= *_i32(a,uint32(l0)+40)
ac=0
ad= *_i32(a,uint32(n)+4)
ae=ad-1
g9=int32(*_u8(a,uint32(n)+16))
if g9&4!=0{goto aM
}
if ad==0{goto aN
}
hb= *_i32(a,uint32(n))
ap= *_i32(a,uint32(hb+ae<<2))
dh=0
di=16
aq=int32(uint32(ap)>>(uint(di)%32))
if aq!=0{goto aO
}
dj=dh
aP:if aq!=0{goto aQ
}
ar=ap
aR:as=int32(uint32(ar)>>8)
if as!=0{goto aS
}
dk=0
aT:if as!=0{goto aU
}
at=ar
aV:au=int32(uint32(at)>>4)
if au!=0{goto aW
}
dl=0
aX:if au!=0{goto aY
}
av=at
aZ:aw=int32(uint32(av)>>2)
if aw!=0{goto a0
}
dm=0
a1:if aw!=0{goto a2
}
dn=av
a3:ax=ae<<5|base.B2i32(ap!=dh)|dj|dk|dl|dm+base.B2i32(1<uint32(dn))
t:i=base.I32_div_s(ax+7,int32(8))
ay=1
B=i+ay
do=i<<(uint(ay)%32)
if d==2{goto a4
}
C=do|ay
a5:if l3==0{goto a6
}
if uint32(l4)<uint32(C){goto a7
}
dp=0
if l5==dp{goto a8
}
aB=dp
c=l5
a9:Fn17286(m,c)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
h=Fn17288(m,c)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
e=Fn17288(m,c)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
if e==0{goto j
}
hk=Fn17776(m,l0,l1,h,e,c)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
if hk==0{goto j
}
switch d-2{case 0,4:goto ba
default:dr=d
}
bb: *_u8(a,uint32(l3))=uint8(dr)
aC=0
aD= *_i32(a,uint32(h)+4)
aE=aD-1
hp=int32(*_u8(a,uint32(h)+16))
if hp&4!=0{goto bc
}
if aD==0{goto bd
}
hr= *_i32(a,uint32(h))
aP= *_i32(a,uint32(hr+aE<<2))
dK=0
dL=16
aQ=int32(uint32(aP)>>(uint(dL)%32))
if aQ!=0{goto be
}
dM=dK
bf:if aQ!=0{goto bg
}
aR=aP
bh:aS=int32(uint32(aR)>>8)
if aS!=0{goto bi
}
dN=0
bj:if aS!=0{goto bk
}
aT=aR
bl:aU=int32(uint32(aT)>>4)
if aU!=0{goto bm
}
dO=0
bn:if aU!=0{goto bo
}
aV=aT
bp:aW=int32(uint32(aV)>>2)
if aW!=0{goto bq
}
dP=0
br:if aW!=0{goto bs
}
dQ=aV
bt:aX=aE<<5|base.B2i32(aP!=dK)|dM|dN|dO|dP+base.B2i32(1<uint32(dQ))
u:dR=base.I32_div_s(aX+7,int32(-8))
o=dR+i
if uint32(i)<uint32(o){goto bu
}
if o!=0{goto bv
}
aY=1
bw:dS=aY+l3
dT=0
aZ=Fn17304(m,h)
a=m.M
p=base.I32_div_s(aZ+7,int32(8))
dU= *_i32(a,uint32(h)+8)
if dU==dT{goto bx
}
if uint32(aZ+14)<15{goto by
}
dV=1
dW=0
hs= *_i32(a,uint32(h)+4)
dX=2
a0=dW-hs<<(uint(dX)%32)
q=dW
a1=p
dY=dT
bz:dZ=31
ht= *_i32(a,uint32(h))
hu= *_i32(a,uint32(ht+q&-4))
d0=255
d1=a0>>(uint(dZ)%32)&int32(uint32(hu)>>(uint(q<<3)%32))&d0
d2=d1+dY
*_u8(a,uint32(a1+(dS-dV)))=uint8(d2)
d3=1
d4=a1-d3
if d4!=0{a0=a0+d3
q=int32(uint32(q+(dV-dU<<(uint(dX)%32)))>>(uint(dZ)%32))+q
a1=d4
dY=base.B2i32(uint32(d2&d0)<uint32(d1))
goto bz
}
bA:r=p
k:if B!=aY+r{goto bB
}
switch d-4{case 0,2:goto bC
default:eJ=B
}
bD:if eJ!=C{goto bE
}
if c!=0{goto bF
}
v:eS=aB
bG:Fn17285(m,eS)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
eT=C
bH:N=eT
l:k=N
goto b
w:N=0
goto l
m:Fn17285(m,bG)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
goto w
aI:cX=base.B2i32(uint32(d)<=6)
goto aJ
aK:Fn17928(m)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
Fn17929(m,9122488,172,8517778)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
ab=0
Fn17930(m,16,104,ab,ab)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
bG=ab
goto m
j:if c!=0{goto bI
}
x:bG=aB
goto m
d:Fn17928(m)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
Fn17929(m,9122488,J,8517778)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
eU=0
Fn17930(m,16,786691,eU,eU)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
goto j
aL:if l3==0{eT=1
goto bH
}
if l4!=0{g8=0
*_u8(a,uint32(l3))=uint8(g8)
N=1
goto l
}
Fn17928(m)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
Fn17929(m,9122488,180,8517778)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
cY=0
Fn17930(m,16,100,cY,cY)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
N=0
goto l
aM:cZ= *_i32(a,uint32(n)+8)
if 0<cZ{goto bJ
}
df=ac
bK:if ad!=0{goto bL
}
dg=0
bM:ax=dg
goto t
bJ:ha= *_i32(a,uint32(n))
af=ha
A=ae
c0=ac
c1=cZ
c2=ac
bN:if A!=0{goto bO
}
ag= -1
bP:c3=0
c4=16
ah= *_i32(a,uint32(af))
ai=int32(uint32(ah)>>(uint(c4)%32))
if ai!=0{goto bQ
}
c5=c3
bR:c6=0
if ai!=0{goto bS
}
aj=ah
bT:ak=int32(uint32(aj)>>8)
if ak!=0{goto bU
}
c7=c6
bV:if ak!=0{goto bW
}
al=aj
bX:am=int32(uint32(al)>>4)
if am!=0{goto bY
}
c8=0
bZ:if am!=0{goto b0
}
an=al
b1:ao=int32(uint32(an)>>2)
if ao!=0{goto b2
}
c9=0
b3:if ao!=0{goto b4
}
da=an
b5:if A!=0{goto b6
}
db=c5|base.B2i32(ah!=c6)|c7|c8|c9+base.B2i32(1<uint32(da))
b7:dc=(ag^-1)&32+c0+db
dd=1
de=c1-dd
if de!=0{af=af+4
A=A-dd
c0=dc
c1=de
c2=ag
goto bN
}
df=dc
goto bK
bO:ag=c2
goto bP
bQ:c5=c4
goto bR
bS:aj=ai
goto bT
bU:c7=8
goto bV
bW:al=ak
goto bX
bY:c8=4
goto bZ
b0:an=am
goto b1
b2:c9=2
goto b3
b4:da=ao
goto b5
b6:db=c3
goto b7
bL:dg=df
goto bM
aN:ax=0
goto t
aO:dj=di
goto aP
aQ:ar=aq
goto aR
aS:dk=8
goto aT
aU:at=as
goto aV
aW:dl=4
goto aX
aY:av=au
goto aZ
a0:dm=2
goto a1
a2:dn=aw
goto a3
a4:C=B
goto a5
a6:eS=0
goto bG
a7:Fn17928(m)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
Fn17929(m,9122488,195,8517778)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
az=0
Fn17930(m,16,100,az,az)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
bG=az
goto m
a8:hf= *_i32(a,uint32(l0)+104)
aA=Fn17281(m,hf)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
if aA==0{goto w
}
aB=aA
c=aA
goto a9
ba:hm= *_i32(a,uint32(e)+4)
if hm<=0{goto b8
}
hn= *_i32(a,uint32(e))
ho= *_i32(a,uint32(hn))
dq=ho&1
b9:dr=d|base.B2i32(dq!=0)
goto bb
b8:dq=0
goto b9
bc:ds= *_i32(a,uint32(h)+8)
if 0<ds{goto ca
}
dI=aC
cb:if aD!=0{goto cc
}
dJ=0
cd:aX=dJ
goto u
ca:hq= *_i32(a,uint32(h))
aF=hq
D=aE
dt=aC
du=ds
dv=aC
ce:if D!=0{goto cf
}
aG= -1
cg:dw=0
dx=16
aH= *_i32(a,uint32(aF))
aI=int32(uint32(aH)>>(uint(dx)%32))
if aI!=0{goto ch
}
dy=dw
ci:dz=0
if aI!=0{goto cj
}
aJ=aH
ck:aK=int32(uint32(aJ)>>8)
if aK!=0{goto cl
}
dA=dz
cm:if aK!=0{goto cn
}
aL=aJ
co:aM=int32(uint32(aL)>>4)
if aM!=0{goto cp
}
dB=0
cq:if aM!=0{goto cr
}
aN=aL
cs:aO=int32(uint32(aN)>>2)
if aO!=0{goto ct
}
dC=0
cu:if aO!=0{goto cv
}
dD=aN
cw:if D!=0{goto cx
}
dE=dy|base.B2i32(aH!=dz)|dA|dB|dC+base.B2i32(1<uint32(dD))
cy:dF=(aG^-1)&32+dt+dE
dG=1
dH=du-dG
if dH!=0{aF=aF+4
D=D-dG
dt=dF
du=dH
dv=aG
goto ce
}
dI=dF
goto cb
cf:aG=dv
goto cg
ch:dy=dx
goto ci
cj:aJ=aI
goto ck
cl:dA=8
goto cm
cn:aL=aK
goto co
cp:dB=4
goto cq
cr:aN=aM
goto cs
ct:dC=2
goto cu
cv:dD=aO
goto cw
cx:dE=dw
goto cy
cc:dJ=dI
goto cd
bd:aX=0
goto u
be:dM=dL
goto bf
bg:aR=aQ
goto bh
bi:dN=8
goto bj
bk:aT=aS
goto bl
bm:dO=4
goto bn
bo:aV=aU
goto bp
bq:dP=2
goto br
bs:dQ=aW
goto bt
bu:J=226
goto d
bv:if o!=0{goto cz
}
cA:aY=o+1
goto bw
cz:base.MemoryFill(m,l3+1,int32(0),o)
goto cA
bx:if uint32(aZ+14)<15{goto cB
}
if p==0{goto bA
}
base.MemoryFill(m,dS,int32(0),p)
r=p
goto k
cB:r=0
goto k
by:r=0
goto k
bB:J=236
goto d
bC:a2=0
a3= *_i32(a,uint32(e)+4)
a4=a3-1
hv=int32(*_u8(a,uint32(e)+16))
if hv&4!=0{goto cC
}
if a3==0{goto cD
}
hx= *_i32(a,uint32(e))
bf= *_i32(a,uint32(hx+a4<<2))
en=0
eo=16
bg=int32(uint32(bf)>>(uint(eo)%32))
if bg!=0{goto cE
}
ep=en
cF:if bg!=0{goto cG
}
bh=bf
cH:bi=int32(uint32(bh)>>8)
if bi!=0{goto cI
}
eq=0
cJ:if bi!=0{goto cK
}
bj=bh
cL:bk=int32(uint32(bj)>>4)
if bk!=0{goto cM
}
er=0
cN:if bk!=0{goto cO
}
bl=bj
cP:bm=int32(uint32(bl)>>2)
if bm!=0{goto cQ
}
es=0
cR:if bm!=0{goto cS
}
et=bl
cT:bn=a4<<5|base.B2i32(bf!=en)|ep|eq|er|es+base.B2i32(1<uint32(et))
y:eu=base.I32_div_s(bn+7,int32(-8))
F=eu+i
if uint32(i)<uint32(F){goto cU
}
if F!=0{goto cV
}
bo=B
cW:ew=l3+bo
ex=0
bp=Fn17304(m,e)
a=m.M
s=base.I32_div_s(bp+7,int32(8))
ey= *_i32(a,uint32(e)+8)
if ey==ex{goto cX
}
if uint32(bp+14)<15{goto cY
}
ez=1
eA=0
hy= *_i32(a,uint32(e)+4)
eB=2
bq=eA-hy<<(uint(eB)%32)
t=eA
br=s
eC=ex
cZ:eD=31
hz= *_i32(a,uint32(e))
hA= *_i32(a,uint32(hz+t&-4))
eE=255
eF=bq>>(uint(eD)%32)&int32(uint32(hA)>>(uint(t<<3)%32))&eE
eG=eF+eC
*_u8(a,uint32(br+(ew-ez)))=uint8(eG)
eH=1
eI=br-eH
if eI!=0{bq=bq+eH
t=int32(uint32(t+(ez-ey<<(uint(eB)%32)))>>(uint(eD)%32))+t
br=eI
eC=base.B2i32(uint32(eG&eE)<uint32(eF))
goto cZ
}
c0:G=s
n:eJ=G+bo
goto bD
cC:d5= *_i32(a,uint32(e)+8)
if 0<d5{goto c1
}
el=a2
c2:if a3!=0{goto c3
}
em=0
c4:bn=em
goto y
c1:hw= *_i32(a,uint32(e))
a5=hw
E=a4
d6=a2
d7=d5
d8=a2
c5:if E!=0{goto c6
}
a6= -1
c7:d9=0
ea=16
a7= *_i32(a,uint32(a5))
a8=int32(uint32(a7)>>(uint(ea)%32))
if a8!=0{goto c8
}
eb=d9
c9:ec=0
if a8!=0{goto da
}
a9=a7
db:ba=int32(uint32(a9)>>8)
if ba!=0{goto dc
}
ed=ec
dd:if ba!=0{goto de
}
bb=a9
df:bc=int32(uint32(bb)>>4)
if bc!=0{goto dg
}
ee=0
dh:if bc!=0{goto di
}
bd=bb
dj:be=int32(uint32(bd)>>2)
if be!=0{goto dk
}
ef=0
dl:if be!=0{goto dm
}
eg=bd
dn:if E!=0{goto do
}
eh=eb|base.B2i32(a7!=ec)|ed|ee|ef+base.B2i32(1<uint32(eg))
dp:ei=(a6^-1)&32+d6+eh
ej=1
ek=d7-ej
if ek!=0{a5=a5+4
E=E-ej
d6=ei
d7=ek
d8=a6
goto c5
}
el=ei
goto c2
c6:a6=d8
goto c7
c8:eb=ea
goto c9
da:a9=a8
goto db
dc:ed=8
goto dd
de:bb=ba
goto df
dg:ee=4
goto dh
di:bd=bc
goto dj
dk:ef=2
goto dl
dm:eg=be
goto dn
do:eh=d9
goto dp
c3:em=el
goto c4
cD:bn=0
goto y
cE:ep=eo
goto cF
cG:bh=bg
goto cH
cI:eq=8
goto cJ
cK:bj=bi
goto cL
cM:er=4
goto cN
cO:bl=bk
goto cP
cQ:es=2
goto cR
cS:et=bm
goto cT
cU:J=244
goto d
cV:ev=dR+r
if F!=0{goto dq
}
dr:bo=eu+ev+do+1
goto cW
dq:base.MemoryFill(m,ev+l3+i+1,int32(0),F)
goto dr
cX:if uint32(bp+14)<15{goto ds
}
if s==0{goto c0
}
base.MemoryFill(m,ew,int32(0),s)
G=s
goto n
ds:G=0
goto n
cY:G=0
goto n
bE:J=256
goto d
bF:eK= *_i32(a,uint32(c)+36)
if eK!=0{goto dt
}
hB= *_i32(a,uint32(c)+24)
eL=hB-1
*_i32(a,uint32(c)+24)=eL
bs= *_i32(a,uint32(c)+32)
hC= *_i32(a,uint32(c)+20)
H= *_i32(a,uint32(hC+eL<<2))
if uint32(bs)<=uint32(H){goto z
}
eM= *_i32(a,uint32(c)+12)
I=bs-H
*_i32(a,uint32(c)+12)=eM-I
bt=1
bu=(eM-bt)&15
if I&bt==0{bv=I
bw=bu
goto A
}
eN=1
eO=I-eN
if bu!=0{bv=eO
bw=bu-eN
goto A
}
hD= *_i32(a,uint32(c)+4)
hE= *_i32(a,uint32(hD)+320)
*_i32(a,uint32(c)+4)=hE
bv=eO
bw=15
A:if bs==H+bt{goto z
}
bx=bw
eP=bv
du:if bx==0{goto dv
}
by=bx-1
dw:if by!=0{goto dx
}
hH= *_i32(a,uint32(c)+4)
hI= *_i32(a,uint32(hH)+320)
*_i32(a,uint32(c)+4)=hI
eQ=15
dy:eR=eP-2
if eR!=0{bx=eQ
eP=eR
goto du
}
z: *_i32(a,uint32(c)+40)=0
*_i32(a,uint32(c)+32)=H
goto v
dt: *_i32(a,uint32(c)+36)=eK-1
goto v
dv:hF= *_i32(a,uint32(c)+4)
hG= *_i32(a,uint32(hF)+320)
*_i32(a,uint32(c)+4)=hG
by=15
goto dw
dx:eQ=by-1
goto dy
bI:eV= *_i32(a,uint32(c)+36)
if eV!=0{goto dz
}
hN= *_i32(a,uint32(c)+24)
eW=hN-1
*_i32(a,uint32(c)+24)=eW
bz= *_i32(a,uint32(c)+32)
hO= *_i32(a,uint32(c)+20)
K= *_i32(a,uint32(hO+eW<<2))
if uint32(bz)<=uint32(K){goto B
}
eX= *_i32(a,uint32(c)+12)
L=bz-K
*_i32(a,uint32(c)+12)=eX-L
bA=1
bB=(eX-bA)&15
if L&bA==0{bC=L
bD=bB
goto C
}
eY=1
eZ=L-eY
if bB!=0{bC=eZ
bD=bB-eY
goto C
}
hP= *_i32(a,uint32(c)+4)
hQ= *_i32(a,uint32(hP)+320)
*_i32(a,uint32(c)+4)=hQ
bC=eZ
bD=15
C:if bz==K+bA{goto B
}
bE=bD
e0=bC
dA:if bE==0{goto dB
}
bF=bE-1
dC:if bF!=0{goto dD
}
hT= *_i32(a,uint32(c)+4)
hU= *_i32(a,uint32(hT)+320)
*_i32(a,uint32(c)+4)=hU
e1=15
dE:e2=e0-2
if e2!=0{bE=e1
e0=e2
goto dA
}
B: *_i32(a,uint32(c)+40)=0
*_i32(a,uint32(c)+32)=K
goto x
dz: *_i32(a,uint32(c)+36)=eV-1
goto x
dB:hR= *_i32(a,uint32(c)+4)
hS= *_i32(a,uint32(hR)+320)
*_i32(a,uint32(c)+4)=hS
bF=15
goto dC
dD:e1=bF-1
goto dE
D:aa=0
goto i
o:Fn17285(m,cQ)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
goto D
Q:e3=base.B2i32(uint32(d)<=6)
goto R
S:Fn17928(m)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
Fn17929(m,9122527,141,8517807)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
bH=0
Fn17930(m,16,104,bH,bH)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
cQ=bH
goto o
c:if b!=0{goto dF
}
E:cQ=bL
goto o
e:Fn17928(m)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
Fn17929(m,9122527,X,8517807)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
gB=0
Fn17930(m,16,786691,gB,gB)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
goto c
T:if l3==0{gA=1
goto aH
}
if l4!=0{h4=0
*_u8(a,uint32(l3))=uint8(h4)
aa=1
goto i
}
Fn17928(m)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
Fn17929(m,9122527,149,8517807)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
e4=0
Fn17930(m,16,100,e4,e4)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
aa=0
goto i
U:P=O
goto V
W:gz=0
goto aG
X:Fn17928(m)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
Fn17929(m,9122527,164,8517807)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
bJ=0
Fn17930(m,16,100,bJ,bJ)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
cQ=bJ
goto o
Y:bK=Fn17282(m)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
if bK==0{goto D
}
bL=bK
b=bK
goto Z
aa:e7=0
goto ab
ac:e8= *_i32(a,uint32(f)+8)
if 0<e8{goto dG
}
fo=bM
dH:if bN!=0{goto dI
}
fp=0
dJ:b7=fp
goto r
dG:it= *_i32(a,uint32(f))
bP=it
R=bO
e9=bM
fa=e8
fb=bM
dK:if R!=0{goto dL
}
bQ= -1
dM:fc=0
fd=16
bR= *_i32(a,uint32(bP))
bS=int32(uint32(bR)>>(uint(fd)%32))
if bS!=0{goto dN
}
fe=fc
dO:ff=0
if bS!=0{goto dP
}
bT=bR
dQ:bU=int32(uint32(bT)>>8)
if bU!=0{goto dR
}
fg=ff
dS:if bU!=0{goto dT
}
bV=bT
dU:bW=int32(uint32(bV)>>4)
if bW!=0{goto dV
}
fh=0
dW:if bW!=0{goto dX
}
bX=bV
dY:bY=int32(uint32(bX)>>2)
if bY!=0{goto dZ
}
fi=0
d0:if bY!=0{goto d1
}
fj=bX
d2:if R!=0{goto d3
}
fk=fe|base.B2i32(bR!=ff)|fg|fh|fi+base.B2i32(1<uint32(fj))
d4:fl=(bQ^-1)&32+e9+fk
fm=1
fn=fa-fm
if fn!=0{bP=bP+4
R=R-fm
e9=fl
fa=fn
fb=bQ
goto dK
}
fo=fl
goto dH
dL:bQ=fb
goto dM
dN:fe=fd
goto dO
dP:bT=bS
goto dQ
dR:fg=8
goto dS
dT:bV=bU
goto dU
dV:fh=4
goto dW
dX:bX=bW
goto dY
dZ:fi=2
goto d0
d1:fj=bY
goto d2
d3:fk=fc
goto d4
dI:fp=fo
goto dJ
ad:b7=0
goto r
ae:fs=fr
goto af
ag:b1=b0
goto ah
ai:ft=8
goto aj
ak:b3=b2
goto al
am:fu=4
goto an
ao:b5=b4
goto ap
aq:fv=2
goto ar
as:fw=b6
goto at
au:X=199
goto e
av:if u!=0{goto d5
}
d6:b8=u+1
goto aw
d5:base.MemoryFill(m,l3+1,int32(0),u)
goto d6
ax:if uint32(b9+14)<15{goto d7
}
if v==0{goto aA
}
base.MemoryFill(m,fy,int32(0),v)
x=v
goto h
d7:x=0
goto h
ay:x=0
goto h
aB:X=209
goto e
aC:cc=0
cd= *_i32(a,uint32(g)+4)
ce=cd-1
iy=int32(*_u8(a,uint32(g)+16))
if iy&4!=0{goto d8
}
if cd==0{goto d9
}
iA= *_i32(a,uint32(g))
cp= *_i32(a,uint32(iA+ce<<2))
f3=0
f4=16
cq=int32(uint32(cp)>>(uint(f4)%32))
if cq!=0{goto ea
}
f5=f3
eb:if cq!=0{goto ec
}
cr=cp
ed:cs=int32(uint32(cr)>>8)
if cs!=0{goto ee
}
f6=0
ef:if cs!=0{goto eg
}
ct=cr
eh:cu=int32(uint32(ct)>>4)
if cu!=0{goto ei
}
f7=0
ej:if cu!=0{goto ek
}
cv=ct
el:cw=int32(uint32(cv)>>2)
if cw!=0{goto em
}
f8=0
en:if cw!=0{goto eo
}
f9=cv
ep:cx=ce<<5|base.B2i32(cp!=f3)|f5|f6|f7|f8+base.B2i32(1<uint32(f9))
F:ga=base.I32_div_s(cx+7,int32(-8))
T=ga+j
if uint32(j)<uint32(T){goto eq
}
if T!=0{goto er
}
cy=O
es:gc=l3+cy
gd=0
cz=Fn17304(m,g)
a=m.M
y=base.I32_div_s(cz+7,int32(8))
ge= *_i32(a,uint32(g)+8)
if ge==gd{goto et
}
if uint32(cz+14)<15{goto eu
}
gf=1
gg=0
iB= *_i32(a,uint32(g)+4)
gh=2
cA=gg-iB<<(uint(gh)%32)
z=gg
cB=y
gi=gd
ev:gj=31
iC= *_i32(a,uint32(g))
iD= *_i32(a,uint32(iC+z&-4))
gk=255
gl=cA>>(uint(gj)%32)&int32(uint32(iD)>>(uint(z<<3)%32))&gk
gm=gl+gi
*_u8(a,uint32(cB+(gc-gf)))=uint8(gm)
gn=1
gp=cB-gn
if gp!=0{cA=cA+gn
z=int32(uint32(z+(gf-ge<<(uint(gh)%32)))>>(uint(gj)%32))+z
cB=gp
gi=base.B2i32(uint32(gm&gk)<uint32(gl))
goto ev
}
ew:U=y
p:gq=U+cy
goto aD
d8:fL= *_i32(a,uint32(g)+8)
if 0<fL{goto ex
}
f1=cc
ey:if cd!=0{goto ez
}
f2=0
eA:cx=f2
goto F
ex:iz= *_i32(a,uint32(g))
cf=iz
S=ce
fM=cc
fN=fL
fO=cc
eB:if S!=0{goto eC
}
cg= -1
eD:fP=0
fQ=16
ch= *_i32(a,uint32(cf))
ci=int32(uint32(ch)>>(uint(fQ)%32))
if ci!=0{goto eE
}
fR=fP
eF:fS=0
if ci!=0{goto eG
}
cj=ch
eH:ck=int32(uint32(cj)>>8)
if ck!=0{goto eI
}
fT=fS
eJ:if ck!=0{goto eK
}
cl=cj
eL:cm=int32(uint32(cl)>>4)
if cm!=0{goto eM
}
fU=0
eN:if cm!=0{goto eO
}
cn=cl
eP:co=int32(uint32(cn)>>2)
if co!=0{goto eQ
}
fV=0
eR:if co!=0{goto eS
}
fW=cn
eT:if S!=0{goto eU
}
fX=fR|base.B2i32(ch!=fS)|fT|fU|fV+base.B2i32(1<uint32(fW))
eV:fY=(cg^-1)&32+fM+fX
fZ=1
f0=fN-fZ
if f0!=0{cf=cf+4
S=S-fZ
fM=fY
fN=f0
fO=cg
goto eB
}
f1=fY
goto ey
eC:cg=fO
goto eD
eE:fR=fQ
goto eF
eG:cj=ci
goto eH
eI:fT=8
goto eJ
eK:cl=ck
goto eL
eM:fU=4
goto eN
eO:cn=cm
goto eP
eQ:fV=2
goto eR
eS:fW=co
goto eT
eU:fX=fP
goto eV
ez:f2=f1
goto eA
d9:cx=0
goto F
ea:f5=f4
goto eb
ec:cr=cq
goto ed
ee:f6=8
goto ef
eg:ct=cs
goto eh
ei:f7=4
goto ej
ek:cv=cu
goto el
em:f8=2
goto en
eo:f9=cw
goto ep
eq:X=217
goto e
er:gb=fx+x
if T!=0{goto eW
}
eX:cy=ga+gb+e5+1
goto es
eW:base.MemoryFill(m,gb+l3+j+1,int32(0),T)
goto eX
et:if uint32(cz+14)<15{goto eY
}
if y==0{goto ew
}
base.MemoryFill(m,gc,int32(0),y)
U=y
goto p
eY:U=0
goto p
eu:U=0
goto p
aE:X=229
goto e
aF:gr= *_i32(a,uint32(b)+36)
if gr!=0{goto eZ
}
iE= *_i32(a,uint32(b)+24)
gs=iE-1
*_i32(a,uint32(b)+24)=gs
cC= *_i32(a,uint32(b)+32)
iF= *_i32(a,uint32(b)+20)
V= *_i32(a,uint32(iF+gs<<2))
if uint32(cC)<=uint32(V){goto G
}
gt= *_i32(a,uint32(b)+12)
W=cC-V
*_i32(a,uint32(b)+12)=gt-W
cD=1
cE=(gt-cD)&15
if W&cD==0{cF=W
cG=cE
goto H
}
gu=1
gv=W-gu
if cE!=0{cF=gv
cG=cE-gu
goto H
}
iG= *_i32(a,uint32(b)+4)
iH= *_i32(a,uint32(iG)+320)
*_i32(a,uint32(b)+4)=iH
cF=gv
cG=15
H:if cC==V+cD{goto G
}
cH=cG
gw=cF
e0:if cH==0{goto e1
}
cI=cH-1
e2:if cI!=0{goto e3
}
iK= *_i32(a,uint32(b)+4)
iL= *_i32(a,uint32(iK)+320)
*_i32(a,uint32(b)+4)=iL
gx=15
e4:gy=gw-2
if gy!=0{cH=gx
gw=gy
goto e0
}
G: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=V
goto s
eZ: *_i32(a,uint32(b)+36)=gr-1
goto s
e1:iI= *_i32(a,uint32(b)+4)
iJ= *_i32(a,uint32(iI)+320)
*_i32(a,uint32(b)+4)=iJ
cI=15
goto e2
e3:gx=cI-1
goto e4
dF:gC= *_i32(a,uint32(b)+36)
if gC!=0{goto e5
}
iQ= *_i32(a,uint32(b)+24)
gD=iQ-1
*_i32(a,uint32(b)+24)=gD
cJ= *_i32(a,uint32(b)+32)
iR= *_i32(a,uint32(b)+20)
Y= *_i32(a,uint32(iR+gD<<2))
if uint32(cJ)<=uint32(Y){goto I
}
gE= *_i32(a,uint32(b)+12)
Z=cJ-Y
*_i32(a,uint32(b)+12)=gE-Z
cK=1
cL=(gE-cK)&15
if Z&cK==0{cM=Z
cN=cL
goto J
}
gF=1
gG=Z-gF
if cL!=0{cM=gG
cN=cL-gF
goto J
}
iS= *_i32(a,uint32(b)+4)
iT= *_i32(a,uint32(iS)+320)
*_i32(a,uint32(b)+4)=iT
cM=gG
cN=15
J:if cJ==Y+cK{goto I
}
cO=cN
gH=cM
e6:if cO==0{goto e7
}
cP=cO-1
e8:if cP!=0{goto e9
}
iW= *_i32(a,uint32(b)+4)
iX= *_i32(a,uint32(iW)+320)
*_i32(a,uint32(b)+4)=iX
gI=15
fa:gJ=gH-2
if gJ!=0{cO=gI
gH=gJ
goto e6
}
I: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=Y
goto E
e5: *_i32(a,uint32(b)+36)=gC-1
goto E
e7:iU= *_i32(a,uint32(b)+4)
iV= *_i32(a,uint32(iU)+320)
*_i32(a,uint32(b)+4)=iV
cP=15
goto e8
e9:gI=cP-1
goto fa
}
func Fn17794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,fB,fC,fD,C,cg,fE,fF,fG,ch,fH,fI,ci,cj,fJ,fK int32
var ck,fL,fM,fN,fO,fP,cl,fQ,D,fR,fS,cm,fT,t,fU,fV int32
var cn,fW,fX,fY,co,fZ,f0,f1,E,av,aw,ax,f2,cp,f3,ay int32
var P,cq,cr,cs,az,ct,cu,aA,aB,cv,cw,aC,aD,cx,aE,aF int32
var cy,aG,aH,cz,cA,cB,cC,cD,cE,cF,cG,f4,aI,cH,cI,aJ int32
var cJ,aK,aL,cK,aM,aN,cL,aO,aP,cM,cN,aQ,F,aR,cO,f5 int32
var f6,cP,f7,f8,aS,f9,cQ,c,ga,l,gb,g,gc,cR,gd,ge int32
var u,aT,gf,e,cS,cT,Q,R,gg,gh,v,w,h,aU,cU,aV int32
var cV,G,H,cW,cX,aW,cY,cZ,aX,c0,c1,c2,c3,c4,S,gi int32
var c5,aY,c6,aZ,c7,a0,c8,c9,da,db,dc,T,dd,gj,U,de int32
var df,a1,a2,V,dg,dh,gk,W,di,dj,gl,X,dk,dl,dm,dn int32
var I,do,gm,Y,dp,a3,a4,Z,dq,dr,gn,aa,ds,dt,gp,ab int32
var du,dv,dw,r,dx,gq,gr,dy,gs,dz,gt,gu,gv,gw,x,a5 int32
var gx,f,dA,dB,ac,ad,gy,gz,y,z,i,a6,dC,a7,dD,J int32
var K,dE,dF,a8,dG,dH,a9,dI,dJ,dK,dL,dM,ae,gA,dN,ba int32
var dO,bb,dP,bc,dQ,dR,dS,dT,dU,af,dV,gB,ag,dW,dX,bd int32
var be,ah,dY,dZ,gC,ai,d0,d1,gD,aj,d2,d3,d4,d5,L,d6 int32
var gE,ak,d7,bf,bg,al,d8,d9,gF,am,ea,eb,gG,an,ec,ed int32
var ee,s,ef,gH,gI,eg,gJ,gK,gL,gM,eh,gN,gO,ei,gP,gQ int32
var gR,n,ej,gS,ek,bh,gT,ao,el,ap,bi,bj,em,en,gU,gV int32
var bk,bl,bm,eo,gW,gX,bn,gY,gZ,ep,eq,g0,o,g1,g2,er int32
var g3,A,g4,g5,es,g6,B,g7,g8,et,g9,ha,hb,eu,hc,hd int32
var he,bo,hf,N,bp,ev,hg,hh,ew,hi,bq,hj,ex,b,hk,k int32
var hl,p,hm,aq,hn,ey,ho,hp,br,bs,bt,hq,ez,hr,bu,ar int32
var eA,eB,eC,bv,eD,eE,bw,bx,eF,eG,by,bz,eH,bA,bB,eI int32
var bC,bD,eJ,eK,eL,eM,eN,eO,eP,eQ,hs,bE,eR,eS,bF,eT int32
var bG,bH,eU,bI,bJ,eV,bK,bL,eW,eX,bM,ht,hu,eY,hv,eZ int32
var hw,hx,hy,hz,bN,bO,bP,hA,e0,hB,bQ,as,e1,e2,e3,bR int32
var e4,e5,bS,bT,e6,e7,bU,bV,e8,bW,bX,e9,bY,bZ,fa,fb int32
var fc,fd,fe,ff,fg,fh,hC,b0,fi,fj,b1,fk,b2,b3,fl,b4 int32
var b5,fm,b6,b7,fn,fo,b8,hD,hE,fp,hF,hG,hH,hI,fq,hJ int32
var hK,hL,hM,hN,hO,hP,hQ,fr,hR,hS,fs,hT,hU,hV,j,ft int32
var hW,fu,b9,hX,at,fv,au,ca,cb,fw,fx,hY,hZ,cc,cd,ce int32
var fy,h0,h1,cf,h2,h3,fz,fA,h4,q,h5,h6,O,h7 int32
d=0
fB=m.G0
fC=m.G4
if fB-fC<65536{goto F
}
fD=m.G0
m.G0=fD-32
C= *_i32(a,uint32(l0))
cg= *_i32(a,uint32(C)+80)
if cg!=0{goto k
}
fE=int32(*_u8(a,uint32(C)))
if fE&1!=0{goto k
}
Fn17928(m)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
Fn17929(m,9122508,114,8479811)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
ch=0
Fn17930(m,16,786689,ch,ch)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
O=0
h:h7=m.G0
m.G0=h7+32
return O
F:base.Wasm_trap_unreachable()
for{}
k:fI= *_i32(a,uint32(l1))
if fI==C{goto G
}
H:Fn17928(m)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
Fn17929(m,9122508,118,8479811)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
ck=0
Fn17930(m,16,101,ck,ck)
a=m.M
fL=m.ExcPending
if fL==0{O=0
goto h
}
a:return 0
i:fM=int32(*_u8(a,uint32(C)))
if fM&1!=0{goto I
}
h5=m.T0[cg].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
O=h5
goto h
G:ci= *_i32(a,uint32(l0)+16)
if ci==0{goto i
}
cj= *_i32(a,uint32(l1)+4)
if cj==0{goto i
}
if ci==cj{goto i
}
goto H
I:fN= *_i32(a,uint32(C)+4)
if fN==406{goto J
}
if l3==0{goto K
}
A=int32(*_u8(a,uint32(l2)))
if uint32(A)<4{goto l
}
if A&252==4{goto l
}
Fn17928(m)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
Fn17929(m,9122527,289,8479781)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
es=0
Fn17930(m,16,102,es,es)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
q=0
d:O=q
goto h
J:if l3==0{goto L
}
D=int32(*_u8(a,uint32(l2)))
if uint32(D)<4{goto m
}
if D&252==4{goto m
}
Fn17928(m)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
Fn17929(m,9122488,294,8479752)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
cm=0
Fn17930(m,16,102,cm,cm)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
o=0
e:O=o
goto h
L:Fn17928(m)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
Fn17929(m,9122488,285,8479752)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
cl=0
Fn17930(m,16,100,cl,cl)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
o=0
goto e
m:t=D&254
if base.B2i32(t!=0)&base.B2i32(t!=4)!=0{goto n
}
if D&1==0{goto n
}
Fn17928(m)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
Fn17929(m,9122488,298,8479752)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
cn=0
Fn17930(m,16,102,cn,cn)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
o=0
goto e
n:if t==0{goto M
}
E= *_i32(a,uint32(l0)+40)
av=0
aw= *_i32(a,uint32(E)+4)
ax=aw-1
f2=int32(*_u8(a,uint32(E)+16))
if f2&4!=0{goto N
}
if aw==0{goto O
}
f4= *_i32(a,uint32(E))
aI= *_i32(a,uint32(f4+ax<<2))
cH=0
cI=16
aJ=int32(uint32(aI)>>(uint(cI)%32))
if aJ!=0{goto P
}
cJ=cH
Q:if aJ!=0{goto R
}
aK=aI
S:aL=int32(uint32(aK)>>8)
if aL!=0{goto T
}
cK=0
U:if aL!=0{goto V
}
aM=aK
W:aN=int32(uint32(aM)>>4)
if aN!=0{goto X
}
cL=0
Y:if aN!=0{goto Z
}
aO=aM
aa:aP=int32(uint32(aO)>>2)
if aP!=0{goto ab
}
cM=0
ac:if aP!=0{goto ad
}
cN=aO
ae:aQ=ax<<5|base.B2i32(aI!=cH)|cJ|cK|cL|cM+base.B2i32(1<uint32(cN))
o:F=base.I32_div_s(aQ+7,int32(8))
aR=1
if t==2{goto af
}
cO=F<<(uint(aR)%32)|aR
ag:if cO!=l3{goto ah
}
if l4!=0{cQ=0
c=l4
goto p
}
f8= *_i32(a,uint32(l0)+104)
aS=Fn17281(m,f8)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
if aS!=0{cQ=aS
c=aS
goto p
}
o=0
goto e
M:if l3!=1{goto ai
}
f0=Fn17773(m,l0,l1)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
o=f0
goto e
ai:Fn17928(m)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
Fn17929(m,9122488,304,8479752)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
co=0
Fn17930(m,16,102,co,co)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
o=0
goto e
N:cp= *_i32(a,uint32(E)+8)
if 0<cp{goto aj
}
cF=av
ak:if aw!=0{goto al
}
cG=0
am:aQ=cG
goto o
aj:f3= *_i32(a,uint32(E))
ay=f3
P=ax
cq=av
cr=cp
cs=av
an:if P!=0{goto ao
}
az= -1
ap:ct=0
cu=16
aA= *_i32(a,uint32(ay))
aB=int32(uint32(aA)>>(uint(cu)%32))
if aB!=0{goto aq
}
cv=ct
ar:cw=0
if aB!=0{goto as
}
aC=aA
at:aD=int32(uint32(aC)>>8)
if aD!=0{goto au
}
cx=cw
av:if aD!=0{goto aw
}
aE=aC
ax:aF=int32(uint32(aE)>>4)
if aF!=0{goto ay
}
cy=0
az:if aF!=0{goto aA
}
aG=aE
aB:aH=int32(uint32(aG)>>2)
if aH!=0{goto aC
}
cz=0
aD:if aH!=0{goto aE
}
cA=aG
aF:if P!=0{goto aG
}
cB=cv|base.B2i32(aA!=cw)|cx|cy|cz+base.B2i32(1<uint32(cA))
aH:cC=(az^-1)&32+cq+cB
cD=1
cE=cr-cD
if cE!=0{ay=ay+4
P=P-cD
cq=cC
cr=cE
cs=az
goto an
}
cF=cC
goto ak
ao:az=cs
goto ap
aq:cv=cu
goto ar
as:aC=aB
goto at
au:cx=8
goto av
aw:aE=aD
goto ax
ay:cy=4
goto az
aA:aG=aF
goto aB
aC:cz=2
goto aD
aE:cA=aH
goto aF
aG:cB=ct
goto aH
al:cG=cF
goto am
O:aQ=0
goto o
P:cJ=cI
goto Q
R:aK=aJ
goto S
T:cK=8
goto U
V:aM=aL
goto W
X:cL=4
goto Y
Z:aO=aN
goto aa
ab:cM=2
goto ac
ad:cN=aP
goto ae
af:cO=F+aR
goto ag
ah:Fn17928(m)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
Fn17929(m,9122488,315,8479752)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
cP=0
Fn17930(m,16,102,cP,cP)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
o=0
goto e
p:Fn17286(m,c)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
l=Fn17288(m,c)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
g=Fn17288(m,c)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
if g==0{n=d
goto c
}
cR=l2+1
gd=Fn17317(m,cR,F,l)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
if gd==0{n=d
goto c
}
u= *_i32(a,uint32(l0)+40)
aT=0
gf=m.G0
e=gf-16
if u!=0{goto aI
}
cS=aT
aJ:if cS==0{goto aK
}
Q= *_i32(a,uint32(u))
R= *_i32(a,uint32(l))
gg=int32(*_u8(a,uint32(l)+16))
if gg&4==0{goto aL
}
aM:v= *_i32(a,uint32(l)+4)
w= *_i32(a,uint32(u)+4)
if v<w{goto aN
}
h=w
aO:if h<=0{T=aT
goto aP
}
aU=R
cU=aT
aV=Q
cV=h
aQ:G= *_i32(a,uint32(aU))
H= *_i32(a,uint32(aV))
cW=G^H
cX=31
aW=(G-H^H|cW^G)>>(uint(cX)%32)
*_i32(a,uint32(e)+12)=aW
cY= -1
cZ=aW^cY
*_i32(a,uint32(e)+12)=cZ
aX=(H^(G^(H-G)|cW))>>(uint(cX)%32)
*_i32(a,uint32(e)+12)=aX
c0=aX^cY
*_i32(a,uint32(e)+12)=c0
c1=1
c2=c0&(aW|cU&cZ)|aX&c1
c3=4
c4=cV-c1
if c4!=0{aU=aU+c3
cU=c2
aV=aV+c3
cV=c4
goto aQ
}
T=c2
aP:if v<=w{I=T
goto q
}
dd=v-h
if dd&1!=0{goto aR
}
a1=T
a2=h
aS:if dd==1{I=a1
goto q
}
V=R+a2<<2
dg=v-a2
dh=a1
aT:gk= *_i32(a,uint32(V))
if gk!=0{goto aU
}
W= -1
aV: *_i32(a,uint32(e)+12)=W
di= -1
dj=W^di
*_i32(a,uint32(e)+12)=dj
gl= *_i32(a,uint32(V+4))
if gl!=0{goto aW
}
X=di
aX: *_i32(a,uint32(e)+12)=X
dk=X^ -1
*_i32(a,uint32(e)+12)=dk
dl=1
dm=dk&dl|X&(dj&dl|dh&W)
dn=dg-2
if dn!=0{V=V+8
dg=dn
dh=dm
goto aT
}
I=dm
q:if w<=v{r=I
goto f
}
do=w-h
if do&1!=0{goto aY
}
a3=I
a4=h
aZ:if do==1{r=a3
goto f
}
Z=Q+a4<<2
dq=w-a4
dr=a3
a0:gn= *_i32(a,uint32(Z))
if gn!=0{goto a1
}
aa= -1
a2: *_i32(a,uint32(e)+12)=aa
ds= -1
dt=aa^ds
*_i32(a,uint32(e)+12)=dt
gp= *_i32(a,uint32(Z+4))
if gp!=0{goto a3
}
ab=ds
a4: *_i32(a,uint32(e)+12)=ab
du=ab^ -1
*_i32(a,uint32(e)+12)=du
dv=du|ab&(dt|dr&aa)
dw=dq-2
if dw!=0{Z=Z+8
dq=dw
dr=dv
goto a0
}
r=dv
f:dx=r
a5:if 0<=dx{goto a6
}
dz=D&1
if t==2{goto a7
}
gv=Fn17317(m,cR+F,F,g)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
if gv==0{n=d
goto c
}
x= *_i32(a,uint32(l0)+40)
a5=0
gx=m.G0
f=gx-16
if x!=0{goto a8
}
dA=a5
a9:if dA==0{goto ba
}
ac= *_i32(a,uint32(x))
ad= *_i32(a,uint32(g))
gy=int32(*_u8(a,uint32(g)+16))
if gy&4==0{goto bb
}
bc:y= *_i32(a,uint32(g)+4)
z= *_i32(a,uint32(x)+4)
if y<z{goto bd
}
i=z
be:if i<=0{af=a5
goto bf
}
a6=ad
dC=a5
a7=ac
dD=i
bg:J= *_i32(a,uint32(a6))
K= *_i32(a,uint32(a7))
dE=J^K
dF=31
a8=(J-K^K|dE^J)>>(uint(dF)%32)
*_i32(a,uint32(f)+12)=a8
dG= -1
dH=a8^dG
*_i32(a,uint32(f)+12)=dH
a9=(K^(J^(K-J)|dE))>>(uint(dF)%32)
*_i32(a,uint32(f)+12)=a9
dI=a9^dG
*_i32(a,uint32(f)+12)=dI
dJ=1
dK=dI&(a8|dC&dH)|a9&dJ
dL=4
dM=dD-dJ
if dM!=0{a6=a6+dL
dC=dK
a7=a7+dL
dD=dM
goto bg
}
af=dK
bf:if y<=z{L=af
goto r
}
dV=y-i
if dV&1!=0{goto bh
}
bd=af
be=i
bi:if dV==1{L=bd
goto r
}
ah=ad+be<<2
dY=y-be
dZ=bd
bj:gC= *_i32(a,uint32(ah))
if gC!=0{goto bk
}
ai= -1
bl: *_i32(a,uint32(f)+12)=ai
d0= -1
d1=ai^d0
*_i32(a,uint32(f)+12)=d1
gD= *_i32(a,uint32(ah+4))
if gD!=0{goto bm
}
aj=d0
bn: *_i32(a,uint32(f)+12)=aj
d2=aj^ -1
*_i32(a,uint32(f)+12)=d2
d3=1
d4=d2&d3|aj&(d1&d3|dZ&ai)
d5=dY-2
if d5!=0{ah=ah+8
dY=d5
dZ=d4
goto bj
}
L=d4
r:if z<=y{s=L
goto g
}
d6=z-i
if d6&1!=0{goto bo
}
bf=L
bg=i
bp:if d6==1{s=bf
goto g
}
al=ac+bg<<2
d8=z-bg
d9=bf
bq:gF= *_i32(a,uint32(al))
if gF!=0{goto br
}
am= -1
bs: *_i32(a,uint32(f)+12)=am
ea= -1
eb=am^ea
*_i32(a,uint32(f)+12)=eb
gG= *_i32(a,uint32(al+4))
if gG!=0{goto bt
}
an=ea
bu: *_i32(a,uint32(f)+12)=an
ec=an^ -1
*_i32(a,uint32(f)+12)=ec
ed=ec|an&(eb|d9&am)
ee=d8-2
if ee!=0{al=al+8
d8=ee
d9=ed
goto bq
}
s=ed
g:ef=s
bv:if 0<=ef{goto bw
}
if t!=6{goto s
}
gK= *_i32(a,uint32(g)+4)
if gK<=0{goto bx
}
gL= *_i32(a,uint32(g))
gM= *_i32(a,uint32(gL))
eh=gM&1
by:if eh==dz{goto s
}
Fn17928(m)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
Fn17929(m,9122488,350,8479752)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
ei=0
Fn17930(m,16,102,ei,ei)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
n=d
c:if c!=0{goto bz
}
t:Fn17285(m,cQ)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
o=n
goto e
aI:cS=l
goto aJ
aK:cT=0
dx=base.B2i32(u==cT)-base.B2i32(l==cT)
goto a5
bA:S= *_i32(a,uint32(l)+4)
gi= *_i32(a,uint32(u)+4)
c5=S-gi
if c5!=0{r=c5
goto f
}
aY=0
if S<=aY{r=aY
goto f
}
c6=S<<2-4
aZ=c6+Q
c7=S+1
a0=R+c6
bB:c8= *_i32(a,uint32(a0))
c9= *_i32(a,uint32(aZ))
if c8==c9{goto bC
}
if uint32(c9)<uint32(c8){goto bD
}
dc= -1
bE:r=dc
goto f
aL:gh=int32(*_u8(a,uint32(u)+16))
if gh&4==0{goto bA
}
goto aM
aN:h=v
goto aO
bC:da=4
db=c7-1
if 2<=db{aZ=aZ-da
c7=db
a0=a0-da
goto bB
}
r=aY
goto f
bD:dc=1
goto bE
aR:gj= *_i32(a,uint32(R+h<<2))
if gj!=0{goto bF
}
U= -1
bG: *_i32(a,uint32(e)+12)=U
de=U^ -1
*_i32(a,uint32(e)+12)=de
df=1
a1=de&df|U&T
a2=h+df
goto aS
bF:U=0
goto bG
aU:W=0
goto aV
aW:X=0
goto aX
aY:gm= *_i32(a,uint32(Q+h<<2))
if gm!=0{goto bH
}
Y= -1
bI: *_i32(a,uint32(e)+12)=Y
dp=Y^ -1
*_i32(a,uint32(e)+12)=dp
a3=dp|Y&I
a4=h+1
goto aZ
bH:Y=0
goto bI
a1:aa=0
goto a2
a3:ab=0
goto a4
a6:Fn17928(m)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
Fn17929(m,9122488,334,8479752)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
dy=0
Fn17930(m,16,102,dy,dy)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
n=d
goto c
u:n=1
goto c
a7:gt=Fn17792(m,l0,l1,l,dz,c)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if gt!=0{goto u
}
n=d
goto c
a8:dA=g
goto a9
ba:dB=0
ef=base.B2i32(x==dB)-base.B2i32(g==dB)
goto bv
bJ:ae= *_i32(a,uint32(g)+4)
gA= *_i32(a,uint32(x)+4)
dN=ae-gA
if dN!=0{s=dN
goto g
}
ba=0
if ae<=ba{s=ba
goto g
}
dO=ae<<2-4
bb=dO+ac
dP=ae+1
bc=ad+dO
bK:dQ= *_i32(a,uint32(bc))
dR= *_i32(a,uint32(bb))
if dQ==dR{goto bL
}
if uint32(dR)<uint32(dQ){goto bM
}
dU= -1
bN:s=dU
goto g
bb:gz=int32(*_u8(a,uint32(x)+16))
if gz&4==0{goto bJ
}
goto bc
bd:i=y
goto be
bL:dS=4
dT=dP-1
if 2<=dT{bb=bb-dS
dP=dT
bc=bc-dS
goto bK
}
s=ba
goto g
bM:dU=1
goto bN
bh:gB= *_i32(a,uint32(ad+i<<2))
if gB!=0{goto bO
}
ag= -1
bP: *_i32(a,uint32(f)+12)=ag
dW=ag^ -1
*_i32(a,uint32(f)+12)=dW
dX=1
bd=dW&dX|ag&af
be=i+dX
goto bi
bO:ag=0
goto bP
bk:ai=0
goto bl
bm:aj=0
goto bn
bo:gE= *_i32(a,uint32(ac+i<<2))
if gE!=0{goto bQ
}
ak= -1
bR: *_i32(a,uint32(f)+12)=ak
d7=ak^ -1
*_i32(a,uint32(f)+12)=d7
bf=d7|ak&L
bg=i+1
goto bp
bQ:ak=0
goto bR
br:am=0
goto bs
bt:an=0
goto bu
bw:Fn17928(m)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
Fn17929(m,9122488,345,8479752)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
eg=0
Fn17930(m,16,102,eg,eg)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
n=d
goto c
s:gQ=Fn17774(m,l0,l1,l,g,c)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
if gQ!=0{goto u
}
n=d
goto c
bx:eh=0
goto by
bz:ej= *_i32(a,uint32(c)+36)
if ej!=0{goto bS
}
gS= *_i32(a,uint32(c)+24)
ek=gS-1
*_i32(a,uint32(c)+24)=ek
bh= *_i32(a,uint32(c)+32)
gT= *_i32(a,uint32(c)+20)
ao= *_i32(a,uint32(gT+ek<<2))
if uint32(bh)<=uint32(ao){goto v
}
el= *_i32(a,uint32(c)+12)
ap=bh-ao
*_i32(a,uint32(c)+12)=el-ap
bi=1
bj=(el-bi)&15
if ap&bi==0{bk=ap
bl=bj
goto w
}
em=1
en=ap-em
if bj!=0{bk=en
bl=bj-em
goto w
}
gU= *_i32(a,uint32(c)+4)
gV= *_i32(a,uint32(gU)+320)
*_i32(a,uint32(c)+4)=gV
bk=en
bl=15
w:if bh==ao+bi{goto v
}
bm=bl
eo=bk
bT:if bm==0{goto bU
}
bn=bm-1
bV:if bn!=0{goto bW
}
gY= *_i32(a,uint32(c)+4)
gZ= *_i32(a,uint32(gY)+320)
*_i32(a,uint32(c)+4)=gZ
ep=15
bX:eq=eo-2
if eq!=0{bm=ep
eo=eq
goto bT
}
v: *_i32(a,uint32(c)+40)=0
*_i32(a,uint32(c)+32)=ao
goto t
bS: *_i32(a,uint32(c)+36)=ej-1
goto t
bU:gW= *_i32(a,uint32(c)+4)
gX= *_i32(a,uint32(gW)+320)
*_i32(a,uint32(c)+4)=gX
bn=15
goto bV
bW:ep=bn-1
goto bX
K:Fn17928(m)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
Fn17929(m,9122527,268,8479781)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
er=0
Fn17930(m,16,100,er,er)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
q=0
goto d
l:B=A&254
if base.B2i32(B!=0)&base.B2i32(B!=4)!=0{goto x
}
if A&1==0{goto x
}
Fn17928(m)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
Fn17929(m,9122527,293,8479781)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
et=0
Fn17930(m,16,102,et,et)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
q=0
goto d
x:if B==0{goto bY
}
bo=Fn17770(m,l0)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
N=base.I32_div_s(bo+7,int32(8))
bp=1
if B==2{goto bZ
}
ev=N<<(uint(bp)%32)|bp
b0:if ev!=l3{goto b1
}
if l4!=0{ex=0
b=l4
goto y
}
bq=Fn17282(m)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
if bq!=0{ex=bq
b=bq
goto y
}
q=0
goto d
bY:if l3!=1{goto b2
}
hd=Fn17773(m,l0,l1)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
q=hd
goto d
b2:Fn17928(m)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
Fn17929(m,9122527,300,8479781)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
eu=0
Fn17930(m,16,102,eu,eu)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
q=0
goto d
bZ:ev=N+bp
goto b0
b1:Fn17928(m)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
Fn17929(m,9122527,312,8479781)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
ew=0
Fn17930(m,16,102,ew,ew)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
q=0
goto d
y:Fn17286(m,b)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
k=Fn17288(m,b)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
p=Fn17288(m,b)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
aq=Fn17288(m,b)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
if aq==0{j=d
goto b
}
ey=l2+1
ho=Fn17317(m,ey,N,k)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
if ho==0{j=d
goto b
}
br=0
bs= *_i32(a,uint32(k)+4)
bt=bs-1
hq=int32(*_u8(a,uint32(k)+16))
if hq&4!=0{goto b3
}
if bs==0{goto b4
}
hs= *_i32(a,uint32(k))
bE= *_i32(a,uint32(hs+bt<<2))
eR=0
eS=16
bF=int32(uint32(bE)>>(uint(eS)%32))
if bF!=0{goto b5
}
eT=eR
b6:if bF!=0{goto b7
}
bG=bE
b8:bH=int32(uint32(bG)>>8)
if bH!=0{goto b9
}
eU=0
ca:if bH!=0{goto cb
}
bI=bG
cc:bJ=int32(uint32(bI)>>4)
if bJ!=0{goto cd
}
eV=0
ce:if bJ!=0{goto cf
}
bK=bI
cg:bL=int32(uint32(bK)>>2)
if bL!=0{goto ch
}
eW=0
ci:if bL!=0{goto cj
}
eX=bK
ck:bM=bt<<5|base.B2i32(bE!=eR)|eT|eU|eV|eW+base.B2i32(1<uint32(eX))
z:if bo<bM{goto cl
}
eZ=A&1
if B==2{goto cm
}
hy=Fn17317(m,ey+N,N,p)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
if hy==0{j=d
goto b
}
bN=0
bO= *_i32(a,uint32(p)+4)
bP=bO-1
hA=int32(*_u8(a,uint32(p)+16))
if hA&4!=0{goto cn
}
if bO==0{goto co
}
hC= *_i32(a,uint32(p))
b0= *_i32(a,uint32(hC+bP<<2))
fi=0
fj=16
b1=int32(uint32(b0)>>(uint(fj)%32))
if b1!=0{goto cp
}
fk=fi
cq:if b1!=0{goto cr
}
b2=b0
cs:b3=int32(uint32(b2)>>8)
if b3!=0{goto ct
}
fl=0
cu:if b3!=0{goto cv
}
b4=b2
cw:b5=int32(uint32(b4)>>4)
if b5!=0{goto cx
}
fm=0
cy:if b5!=0{goto cz
}
b6=b4
cA:b7=int32(uint32(b6)>>2)
if b7!=0{goto cB
}
fn=0
cC:if b7!=0{goto cD
}
fo=b6
cE:b8=bP<<5|base.B2i32(b0!=fi)|fk|fl|fm|fn+base.B2i32(1<uint32(fo))
A:if bo<b8{goto cF
}
if B!=6{goto j
}
hG= *_i32(a,uint32(k)+4)
if hG==0{goto cG
}
hK= *_i32(a,uint32(l0))
hL= *_i32(a,uint32(hK)+136)
hM=m.T0[hL].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,aq,p,k,b)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
if hM==0{j=d
goto b
}
hO= *_i32(a,uint32(aq)+4)
if hO<=0{goto cH
}
hP= *_i32(a,uint32(aq))
hQ= *_i32(a,uint32(hP))
fr=hQ&1
cI:if fr==eZ{goto j
}
Fn17928(m)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
Fn17929(m,9122527,363,8479781)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
fs=0
Fn17930(m,16,102,fs,fs)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
j=d
b:if b!=0{goto cJ
}
B:Fn17285(m,ex)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
q=j
goto d
b3:ez= *_i32(a,uint32(k)+8)
if 0<ez{goto cK
}
eP=br
cL:if bs!=0{goto cM
}
eQ=0
cN:bM=eQ
goto z
cK:hr= *_i32(a,uint32(k))
bu=hr
ar=bt
eA=br
eB=ez
eC=br
cO:if ar!=0{goto cP
}
bv= -1
cQ:eD=0
eE=16
bw= *_i32(a,uint32(bu))
bx=int32(uint32(bw)>>(uint(eE)%32))
if bx!=0{goto cR
}
eF=eD
cS:eG=0
if bx!=0{goto cT
}
by=bw
cU:bz=int32(uint32(by)>>8)
if bz!=0{goto cV
}
eH=eG
cW:if bz!=0{goto cX
}
bA=by
cY:bB=int32(uint32(bA)>>4)
if bB!=0{goto cZ
}
eI=0
c0:if bB!=0{goto c1
}
bC=bA
c2:bD=int32(uint32(bC)>>2)
if bD!=0{goto c3
}
eJ=0
c4:if bD!=0{goto c5
}
eK=bC
c6:if ar!=0{goto c7
}
eL=eF|base.B2i32(bw!=eG)|eH|eI|eJ+base.B2i32(1<uint32(eK))
c8:eM=(bv^-1)&32+eA+eL
eN=1
eO=eB-eN
if eO!=0{bu=bu+4
ar=ar-eN
eA=eM
eB=eO
eC=bv
goto cO
}
eP=eM
goto cL
cP:bv=eC
goto cQ
cR:eF=eE
goto cS
cT:by=bx
goto cU
cV:eH=8
goto cW
cX:bA=bz
goto cY
cZ:eI=4
goto c0
c1:bC=bB
goto c2
c3:eJ=2
goto c4
c5:eK=bD
goto c6
c7:eL=eD
goto c8
cM:eQ=eP
goto cN
b4:bM=0
goto z
b5:eT=eS
goto b6
b7:bG=bF
goto b8
b9:eU=8
goto ca
cb:bI=bH
goto cc
cd:eV=4
goto ce
cf:bK=bJ
goto cg
ch:eW=2
goto ci
cj:eX=bL
goto ck
cl:Fn17928(m)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
Fn17929(m,9122527,334,8479781)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
eY=0
Fn17930(m,16,102,eY,eY)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
j=d
goto b
C:j=1
goto b
cm:hw=Fn17792(m,l0,l1,k,eZ,b)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if hw!=0{goto C
}
j=d
goto b
cn:e0= *_i32(a,uint32(p)+8)
if 0<e0{goto c9
}
fg=bN
da:if bO!=0{goto db
}
fh=0
dc:b8=fh
goto A
c9:hB= *_i32(a,uint32(p))
bQ=hB
as=bP
e1=bN
e2=e0
e3=bN
dd:if as!=0{goto de
}
bR= -1
df:e4=0
e5=16
bS= *_i32(a,uint32(bQ))
bT=int32(uint32(bS)>>(uint(e5)%32))
if bT!=0{goto dg
}
e6=e4
dh:e7=0
if bT!=0{goto di
}
bU=bS
dj:bV=int32(uint32(bU)>>8)
if bV!=0{goto dk
}
e8=e7
dl:if bV!=0{goto dm
}
bW=bU
dn:bX=int32(uint32(bW)>>4)
if bX!=0{goto do
}
e9=0
dp:if bX!=0{goto dq
}
bY=bW
dr:bZ=int32(uint32(bY)>>2)
if bZ!=0{goto ds
}
fa=0
dt:if bZ!=0{goto du
}
fb=bY
dv:if as!=0{goto dw
}
fc=e6|base.B2i32(bS!=e7)|e8|e9|fa+base.B2i32(1<uint32(fb))
dx:fd=(bR^-1)&32+e1+fc
fe=1
ff=e2-fe
if ff!=0{bQ=bQ+4
as=as-fe
e1=fd
e2=ff
e3=bR
goto dd
}
fg=fd
goto da
de:bR=e3
goto df
dg:e6=e5
goto dh
di:bU=bT
goto dj
dk:e8=8
goto dl
dm:bW=bV
goto dn
do:e9=4
goto dp
dq:bY=bX
goto dr
ds:fa=2
goto dt
du:fb=bZ
goto dv
dw:fc=e4
goto dx
db:fh=fg
goto dc
co:b8=0
goto A
cp:fk=fj
goto cq
cr:b2=b1
goto cs
ct:fl=8
goto cu
cv:b4=b3
goto cw
cx:fm=4
goto cy
cz:b6=b5
goto cA
cB:fn=2
goto cC
cD:fo=b7
goto cE
cF:Fn17928(m)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
Fn17929(m,9122527,345,8479781)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
fp=0
Fn17930(m,16,102,fp,fp)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
j=d
goto b
j:hU=Fn17774(m,l0,l1,k,p,b)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
if hU==0{j=d
goto b
}
goto C
cG:if A&1==0{goto j
}
Fn17928(m)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
Fn17929(m,9122527,356,8479781)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
fq=0
Fn17930(m,16,102,fq,fq)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
j=d
goto b
cH:fr=0
goto cI
cJ:ft= *_i32(a,uint32(b)+36)
if ft!=0{goto dy
}
hW= *_i32(a,uint32(b)+24)
fu=hW-1
*_i32(a,uint32(b)+24)=fu
b9= *_i32(a,uint32(b)+32)
hX= *_i32(a,uint32(b)+20)
at= *_i32(a,uint32(hX+fu<<2))
if uint32(b9)<=uint32(at){goto D
}
fv= *_i32(a,uint32(b)+12)
au=b9-at
*_i32(a,uint32(b)+12)=fv-au
ca=1
cb=(fv-ca)&15
if au&ca==0{cc=au
cd=cb
goto E
}
fw=1
fx=au-fw
if cb!=0{cc=fx
cd=cb-fw
goto E
}
hY= *_i32(a,uint32(b)+4)
hZ= *_i32(a,uint32(hY)+320)
*_i32(a,uint32(b)+4)=hZ
cc=fx
cd=15
E:if b9==at+ca{goto D
}
ce=cd
fy=cc
dz:if ce==0{goto dA
}
cf=ce-1
dB:if cf!=0{goto dC
}
h2= *_i32(a,uint32(b)+4)
h3= *_i32(a,uint32(h2)+320)
*_i32(a,uint32(b)+4)=h3
fz=15
dD:fA=fy-2
if fA!=0{ce=fz
fy=fA
goto dz
}
D: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=at
goto B
dy: *_i32(a,uint32(b)+36)=ft-1
goto B
dA:h0= *_i32(a,uint32(b)+4)
h1= *_i32(a,uint32(h0)+320)
*_i32(a,uint32(b)+4)=h1
cf=15
goto dB
dC:fz=cf-1
goto dD
}
func Fn20563(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,aw,ax,ay,g,U,h,k,b,l,n,r,s,t,o,p int32
var u,v,az,aA,aB,V,aC,W,aD,aE,X,Y,aF,G,aG,aH int32
var aI,Z,aa,aJ,H,C,aK,aL,aM,w,x,y,c,d,e,z int32
var A,i,j,ab,ac,aN,aO,aP,aQ,I,aR,ad,aS,aT,aU,J int32
var aV,aW,aX,aY,aZ,K,a0,L,a1,a2,N,a3,a4,a5,a6,a7 int32
var a8,O,a9,ae,ba,bb,bc,af,D,bd,P,ag,ah,be,bf,bg int32
var bh,Q,bi,ai,aj,B,ak,bj,bk,bl,al,am,an,ao,bm,bn int32
var bo,bp,ap,bq,aq,E,br,bs,R,bt,F,ar,bu,S,as,bv int32
var at,bw,bx,by,bz,bA,bB,T,au,bC,bD,av,bE,f int32
var bF,bG int64
q=0
aw=m.G0
ax=m.G4
if aw-ax<65536{goto n
}
ay=m.G0
g=ay-16
m.G0=g
if l0==0{goto o
}
if l1==0{goto f
}
U= *_i32(a,uint32(l1))
if U==0{goto f
}
h=l1
k=q
b=U
l=q
n=q
r=q
s=q
t=q
o=q
p=q
u=q
v=q
p:az=int32(*_u8(a,uint32(b)))
switch az-105{case 0:goto q
default:w=k
x=l
y=n
c=r
d=s
e=t
z=o
A=p
i=u
j=v
case 11:goto r
}
c:ab=h+20
ac= *_i32(a,uint32(ab))
if ac!=0{h=ab
k=w
b=ac
l=x
n=y
r=c
s=d
t=e
o=z
p=A
u=i
v=j
goto p
}
if j!=0{goto s
}
t:if i==0{goto i
}
aW=Fn18900(m,i,g+12)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto u
}
L= *_i32(a,uint32(g)+12)
if uint32(L-129)<=4294967167{goto v
}
a4= *_i32(a,uint32(l0)+8)
if a4==L{goto i
}
a5= *_i32(a,uint32(l0)+48)
if a5!=0{goto w
}
x: *_i32(a,uint32(l0)+8)=L
i:if c!=0{goto y
}
z:if d==0{goto j
}
bf= *_i32(a,uint32(d)+4)
if bf!=5{goto A
}
ai= *_i32(a,uint32(d)+8)
aj=0
B= *_i32(a,uint32(d)+12)
if B== -1{goto B
}
if uint32(B)<4{E=aj
goto g
}
bl= *_i32(a,uint32(l0)+8)
al=bl-B
if uint32(al)<8{E=aj
goto g
}
am=l0+53
if B!=0{goto C
}
D:an=int32(*_u8(a,uint32(l0)+52))
if an&1!=0{goto E
}
ap=an
F:bq=ap|16
*_u8(a,uint32(l0)+52)=uint8(bq)
G:aq=1
*_i32(a,uint32(l0)+48)=aq
E=aq
g:if E!=0{goto j
}
Fn17928(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn17929(m,9126649,334,8567970)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
R=0
Fn17930(m,57,103,R,R)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
f=R
b:m.G0=g+16
return f
n:base.Wasm_trap_unreachable()
for{}
o:f=0
goto b
h:au=0
*_i32(a,uint32(g)+12)=au
Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9126649,322,8567970)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
av=0
Fn17930(m,57,108,av,av)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
f=au
goto b
f:f=1
goto b
d:w=k
x=l
y=n
c=r
d=s
e=t
z=o
A=p
i=u
j=v
goto c
e:Fn17928(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17929(m,9110789,C,8672866)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(g))=b
Fn17930(m,57,252,9040380,g)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
f=0
goto b
r:aB=int32(*_u8(a,uint32(b)+1))
switch aB-97{case 0:goto H
default:w=k
x=l
y=n
c=r
d=s
e=t
z=o
A=p
i=u
j=v
goto c
case 11:goto I
}
q:aA=Fn37990(m,8762365,b+1)
a=m.M
if aA!=0{goto d
}
if k==0{w=h
x=l
y=n
c=r
d=s
e=t
z=o
A=p
i=h
j=v
goto c
}
C=244
goto e
I:aD=int32(*_u8(a,uint32(b)+2))
if aD!=115{goto d
}
aE=int32(*_u8(a,uint32(b)+3))
switch aE-97{case 0:goto J
default:w=k
x=l
y=n
c=r
d=s
e=t
z=o
A=p
i=u
j=v
goto c
case 8:goto K
}
H:V=int32(*_u8(a,uint32(b)+2))
if V!=103{goto L
}
aC=int32(*_u8(a,uint32(b)+3))
W=aC
M:if W!=0{goto d
}
if n==0{w=k
x=l
y=h
c=r
d=s
e=t
z=o
A=p
i=u
j=h
goto c
}
C=259
goto e
L:W=103-V
goto M
K:aG=int32(*_u8(a,uint32(b)+4))
if aG!=118{goto d
}
aH=int32(*_u8(a,uint32(b)+5))
switch aH-102{case 0:goto N
default:w=k
x=l
y=n
c=r
d=s
e=t
z=o
A=p
i=u
j=v
goto c
case 3:goto O
}
J:X=int32(*_u8(a,uint32(b)+4))
if X!=97{goto P
}
Y=int32(*_u8(a,uint32(b)+5))
if Y!=100{goto Q
}
aF=int32(*_u8(a,uint32(b)+6))
G=aF
k:if G!=0{goto d
}
if p==0{w=k
x=l
y=n
c=h
d=s
e=t
z=o
A=h
i=u
j=v
goto c
}
C=278
goto e
P:G=97-X
goto k
Q:G=100-Y
goto k
O:Z=int32(*_u8(a,uint32(b)+6))
if Z!=110{goto R
}
aa=int32(*_u8(a,uint32(b)+7))
if aa!=118{goto S
}
aJ=int32(*_u8(a,uint32(b)+8))
H=aJ
l:if H!=0{goto d
}
if o==0{w=k
x=l
y=n
c=r
d=s
e=h
z=h
A=p
i=u
j=v
goto c
}
C=308
goto e
N:aI=Fn37990(m,9023393,b+6)
a=m.M
if aI!=0{goto d
}
if l==0{w=k
x=h
y=n
c=r
d=h
e=t
z=o
A=p
i=u
j=v
goto c
}
C=297
goto e
R:H=110-Z
goto l
S:H=118-aa
goto l
a:return 0
s: *_i32(a,uint32(g)+8)=l0+181
aN=Fn18914(m,j,g+8,16,g+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{goto T
}
ad= *_i32(a,uint32(g)+12)
if ad!=0{goto U
}
V:Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn17929(m,9126649,292,8567970)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
J=0
Fn17930(m,57,110,J,J)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
f=J
goto b
T:Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9126649,288,8567970)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
I=0
Fn17930(m,57,103,I,I)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f=I
goto b
W: *_i32(a,uint32(l0)+12)=ad
goto t
U:aS=int32(*_u8(a,uint32(l0)+52))
if aS&1==0{goto W
}
goto V
u:Fn17928(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17929(m,9126649,300,8567970)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
K=0
Fn17930(m,57,103,K,K)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
f=K
goto b
v:Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9126649,304,8567970)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
N=0
Fn17930(m,57,109,N,N)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
f=N
goto b
w: *_i32(a,uint32(l0)+48)=3
goto x
y:a6= *_i32(a,uint32(c)+4)
if a6!=5{goto X
}
ae= *_i32(a,uint32(c)+8)
ba= *_i32(a,uint32(c)+12)
if ba!=13{goto h
}
bF= *_i64(a,uint32(ae)+5)
*_i64(a,uint32(l0)+186)=bF
bG= *_i64(a,uint32(ae))
*_i64(a,uint32(l0)+181)=bG
*_i32(a,uint32(l0)+20)=13
bb=int32(*_u8(a,uint32(l0)+193))
bc=int32(*_u8(a,uint32(l0)+192))
af=8
D=bb|bc<<(uint(af)%32)
if uint32(D)<uint32(af){goto h
}
bd=int32(*_u8(a,uint32(l0)+52))
if bd&1!=0{goto Y
}
if uint32(D)<24{goto h
}
P=D-24
Z:ag=16
*_i32(a,uint32(l0)+16)=ag
ah=8
be=P<<(uint(ah)%32)|int32(uint32(P&65280)>>(uint(ah)%32))
*_u16(a,uint32(l0)+192)=uint16(be)
*_i32(a,uint32(g)+12)=ag
goto z
X:Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17929(m,9126649,317,8567970)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
O=0
Fn17930(m,57,103,O,O)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
f=O
goto b
Y:P=D-8
goto Z
j:if e==0{goto f
}
F=0
ar= *_i32(a,uint32(e)+8)
if ar==F{f=F
goto b
}
bu= *_i32(a,uint32(e)+4)
if bu!=5{f=F
goto b
}
S= *_i32(a,uint32(e)+12)
as=0
bv=int32(*_u8(a,uint32(l0)+52))
if bv&21!=20{T=as
goto m
}
at=l0+53
if S!=0{goto aa
}
ab:bx= *_i32(a,uint32(l0)+8)
by= *_i32(a,uint32(l0)+204)
bz= *_i32(a,uint32(by)+4)
bA=m.T0[bz].(func(*base.Module,int32,int32,int32)int32)(m,l0,at,bx)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{T=as
goto m
}
*_i32(a,uint32(l0)+48)=2
T=1
m:if T==0{f=F
goto b
}
goto f
A:Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9126649,330,8567970)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Q=0
Fn17930(m,57,103,Q,Q)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
f=Q
goto b
B:ak= *_i32(a,uint32(l0)+8)
if ak!=0{goto ac
}
ad:bj=int32(*_u8(a,uint32(l0)+52))
bk=bj&231|16
*_u8(a,uint32(l0)+52)=uint8(bk)
goto G
ac:base.MemoryCopy(m,l0+53,ai,ak)
goto ad
C:base.MemoryCopy(m,am,ai,B)
goto D
E:ao=0
bm= *_i32(a,uint32(l0)+200)
bn=Fn19282(m,bm,B+am,al,ao)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn<=0{E=ao
goto g
}
bp=int32(*_u8(a,uint32(l0)+52))
ap=bp|8
goto F
aa:bw= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,at+bw-S,ar,S)
goto ab
}
func Fn23524(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,p,g,c,h,i,j,q,k,r,l,s,t,n int32
var u,o,v,b int32
d=0
if l0|l1==d{b=d
goto a
}
e=1
if l0==0{b=e
goto a
}
if l1==0{b=e
goto a
}
f= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l1))
if f!=p{b=e
goto a
}
g=0
if f<=g{b=g
goto a
}
c=0
h=d
b:i=l0+c
j=16
q=int32(*_u8(a,uint32(i+j)))
k=l1+c
r=int32(*_u8(a,uint32(k+j)))
if q!=r{goto c
}
l=8
s= *_i32(a,uint32(i+l))
t= *_i32(a,uint32(k+l))
n=Fn23652(m,0,s,t,l2)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if n!=0{b=n
goto a
}
o=h+1
v= *_i32(a,uint32(l0))
if o<v{c=c+16
h=o
goto b
}
b=0
a:return b
c:return 1
d:return 0
}
func Fn23555(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var as,at,au,c,b,o,j,p,q,av,aw,ax,r,ay,s,az int32
var t,I,J,K,L,u,v,aA,aB,N,aC,aD,aE,aF,O,P int32
var Q,R,aG,aH,aI,w,aJ,aK,aL,aM,aN,S,x,T,U,e int32
var aO,aP,V,y,W,z,aQ,A,X,aR,aS,Y,aT,aU,Z,f int32
var aa,g,ab,aV,ac,ad,aW,ae,aX,aY,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,a7,a8,k,af,ag,a9,ba,bb,bc,bd,be,bf,ah,bg int32
var bh,bi,bj,ai,bk,B,bl,bm,bn,bo,bp,bq,aj,h,br,bs int32
var bt,bu,C,bv,bw,bx,by,d,l,bz,bA,bB,D,bC,bD,ak int32
var al,E,bE,am,bF,bG,bH,n,an,ao,ap,bI,F,bJ,bK,bL int32
var bM,i,aq,G,bN,ar,H,bO int32
_,_,_=bw,bF,bK
as=m.G0
at=m.G4
if as-at<65536{goto k
}
au=m.G0
c=au-16
m.G0=c
b= *_i32(a,uint32(l0)+8)
o=0
*_i32(a,uint32(c)+12)=o
*_i32(a,uint32(c)+8)=o
if l1==o{goto c
}
if b==0{goto c
}
j=int32(*_u8(a,uint32(l1)))
p=1
q=j+p^p-p
switch j-19{case 0:goto l
default:ak=l3
case 24,25:goto m
case 26,27:goto n
case 30:goto o
case 31:goto p
case 32,33:goto q
case 34,35,36,37,38,39:f=l3
aa=q
goto f
case 156:goto r
}
s:al= *_i32(a,uint32(l1)+4)
if al&536870913==536870912{goto t
}
if al&268435457==268435456{goto b
}
ao=base.B2i32(ak!=0)
ap=Fn23644(m,l0,l1,c+12)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
F= *_i32(a,uint32(b)+108)
bJ= *_i32(a,uint32(b)+112)
if bJ<=F{goto u
}
*_i32(a,uint32(b)+108)=F+1
bM= *_i32(a,uint32(b)+104)
i=bM+F*20
*_i32(a,uint32(i)+16)=0
*_i32(a,uint32(i)+12)=ao
*_i32(a,uint32(i)+8)=l2
*_i32(a,uint32(i)+4)=ap
*_i32(a,uint32(i))=17
b:aq= *_i32(a,uint32(c)+12)
if aq==0{goto g
}
G=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(G){goto g
}
bN=G+1
*_u8(a,uint32(l0)+19)=uint8(bN)
*_i32(a,uint32(l0+G<<2)+136)=aq
g:ar= *_i32(a,uint32(c)+8)
if ar==0{goto c
}
H=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(H){goto c
}
bO=H+1
*_u8(a,uint32(l0)+19)=uint8(bO)
*_i32(a,uint32(l0+H<<2)+136)=ar
c:m.G0=c+16
return
k:base.Wasm_trap_unreachable()
for{}
p:if l3!=0{goto v
}
bB= *_i32(a,uint32(l0)+64)
D=bB-1
*_i32(a,uint32(l0)+64)=D
Fn23649(m,l0,l1,l2,D)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn23542(m,b,D)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
o:Fn23650(m,l0,l1,l2,15658,l3)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto b
q:bk= *_i32(a,uint32(l1)+12)
B=Fn23644(m,l0,bk,c+12)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(c)+12)
if bm==0{goto d
}
bn= *_i32(a,uint32(b))
bo=int32(*_u8(a,uint32(bn)+87))
if bo==0{goto w
}
h=28167352
x:br= *_i32(a,uint32(h)+12)
if br!=B{goto d
}
bs=int32(*_u8(a,uint32(h)))
if bs!=96{goto d
}
bt=int32(*_u16(a,uint32(h)+2))
bu=bt|128
*_u16(a,uint32(h)+2)=uint16(bu)
d:C= *_i32(a,uint32(b)+108)
bv= *_i32(a,uint32(b)+112)
if bv<=C{goto y
}
*_i32(a,uint32(b)+108)=C+1
by= *_i32(a,uint32(b)+104)
d=by+C*20
l=0
*_i32(a,uint32(d)+16)=l
*_i32(a,uint32(d)+12)=l
*_i32(a,uint32(d)+8)=l2
*_i32(a,uint32(d)+4)=B
*_u16(a,uint32(d)+2)=uint16(l)
*_u8(a,uint32(d))=uint8(q)
*_u8(a,uint32(d)+1)=uint8(l)
goto b
f:g= *_i32(a,uint32(l1)+12)
ab=int32(*_u8(a,uint32(g)))
if ab==176{goto z
}
ac=ab
A:ad=ac&255
if ad!=177{goto B
}
ae=g
C:aX= *_i32(a,uint32(ae)+20)
aY= *_i32(a,uint32(aX))
if 1<aY{ak=f
goto s
}
D:if f==128{goto h
}
aZ= *_i32(a,uint32(l1)+4)
if aZ&4194304==0{goto h
}
a0=Fn23646(m,l0,l1,c+4,c,c+12,c+8)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(c)+4)
a3= *_i32(a,uint32(c))
k=a0
af=a2
ag=a3
E:a9= *_i32(a,uint32(l1)+12)
ba= *_i32(a,uint32(l1)+16)
bb= *_i32(a,uint32(l1)+4)
Fn23645(m,l0,a9,ba,aa,af,ag,l2,f,int32(uint32(bb)>>10)&1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if k==0{goto b
}
if f!=0{goto F
}
bg= *_i32(a,uint32(b)+108)
bh= *_i32(a,uint32(b))
bi=int32(*_u8(a,uint32(bh)+87))
if bi!=0{goto G
}
bj= *_i32(a,uint32(b)+104)
ai=bj+k*20
H: *_i32(a,uint32(ai)+8)=bg
goto b
n:if j==45{goto I
}
Z=54
J:f=128
aa=Z
goto f
r:S=int32(*_u8(a,uint32(l1)+2))
x= *_i32(a,uint32(l1)+16)
T= *_i32(a,uint32(x)+4)
if T&532480==0{z=x
goto i
}
U=T
e=x
K:if U&524288!=0{goto L
}
aP=int32(*_u8(a,uint32(e)))
if aP!=114{z=e
goto i
}
V=e+12
M:y= *_i32(a,uint32(V))
W= *_i32(a,uint32(y)+4)
if W&532480!=0{U=W
e=y
goto K
}
z=y
i:aQ=base.B2i32(S&255==46)
if S&255==46{goto N
}
A=16
O:X= *_i32(a,uint32(l1)+12)
aR= *_i32(a,uint32(z)+8)
aS=int32(*_u8(a,uint32(aR)+4))
Y=0
if aQ^base.B2i32(aS!=Y)==Y{goto P
}
Fn23619(m,l0,X,l2,A)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
l:aM= *_i32(a,uint32(l1)+12)
Fn23619(m,l0,aM,l2,l3)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
m:av=m.G0
aw=m.G4
if av-aw<65536{goto Q
}
ax=m.G0
m.G0=ax-32
r=int32(*_u8(a,uint32(l1)))
if 1<uint32((r-43)&255){u=l1
goto e
}
ay= *_i32(a,uint32(l1)+16)
s=Fn23654(m,ay)
a=m.M
az= *_i32(a,uint32(l1)+12)
t=Fn23654(m,az)
a=m.M
I= *_i32(a,uint32(t)+4)
if I&268435457!=268435456{goto R
}
S:if r==44{goto T
}
K=t
U:v=K
V:aA=m.G0
m.G0=aA+32
if l1!=v{goto W
}
N=l1+12
aC= *_i32(a,uint32(l1)+12)
aD=int32(*_u8(a,uint32(aC)+6))
if aD&64==0{goto j
}
aE= *_i32(a,uint32(l1)+16)
aF=int32(*_u8(a,uint32(aE)+6))
if aF&64!=0{goto j
}
O=l1+16
P=N
X:Q= *_i32(a,uint32(P))
R= *_i32(a,uint32(O))
if j==44{goto Y
}
aI= *_i32(a,uint32(l0)+64)
w=aI-1
*_i32(a,uint32(l0)+64)=w
Fn23619(m,l0,R,w,l3^16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn23555(m,l0,Q,l2,l3)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn23542(m,b,w)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
Q:base.Wasm_trap_unreachable()
for{}
e:v=u
goto V
Z:if base.B2i32(I&536870913!=536870912)&base.B2i32(J&268435457!=268435456)!=0{u=l1
goto e
}
if r==44{goto aa
}
L=s
ab:u=L
goto e
R:J= *_i32(a,uint32(s)+4)
if J&536870913!=536870912{goto Z
}
goto S
T:K=s
goto U
aa:L=t
goto ab
W:Fn23555(m,l0,v,l2,l3)
a=m.M
aB=m.ExcPending
if aB==0{goto b
}
a:return
j:O=N
P=l1+16
goto X
Y:Fn23555(m,l0,R,l2,l3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn23555(m,l0,Q,l2,l3)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
L:aO= *_i32(a,uint32(e)+20)
V=aO+8
goto M
N:A=0
goto O
P:Fn23555(m,l0,X,l2,A)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
I:Z=53
goto J
z:aV=int32(*_u8(a,uint32(g)+2))
ac=aV
goto A
B:if ad!=139{goto D
}
aW= *_i32(a,uint32(g)+20)
ae=aW
goto C
h:a4=Fn23644(m,l0,g,c+12)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l1)+16)
a7=Fn23644(m,l0,a6,c+8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
k=0
af=a4
ag=a7
goto E
F:bd= *_i32(a,uint32(b))
be=int32(*_u8(a,uint32(bd)+87))
if be!=0{goto ac
}
bf= *_i32(a,uint32(b)+104)
ah=bf+k*20
ad: *_i32(a,uint32(ah)+8)=l2
goto b
ac:ah=28167352
goto ad
G:ai=28167352
goto H
w:bp= *_i32(a,uint32(b)+104)
bq= *_i32(a,uint32(b)+108)
aj=20
h=bp+bq*aj-aj
goto x
y:bw=Fn23055(m,b,q,B,l2,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto b
v:Fn23649(m,l0,l1,l2,l2)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto b
t:E= *_i32(a,uint32(b)+108)
bE= *_i32(a,uint32(b)+112)
if!(bE<=E){*_i32(a,uint32(b)+108)=E+1
bH= *_i32(a,uint32(b)+104)
n=bH+E*20
an=0
*_i32(a,uint32(n)+16)=an
*_i32(a,uint32(n)+12)=an
*_i32(a,uint32(n)+8)=l2
*_i64(a,uint32(n))=9
goto b
}
am=0
bF=Fn23055(m,b,9,am,l2,am)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
u:bK=Fn23055(m,b,17,ap,l2,ao)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto b
goto b
}
func Fn23652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ag,ah,ai,F,G,aj,ak,g,al,am,an,H,I,ao,ap,aq int32
var t,J,ar,K,u,L,v,i,w,as,N,O,at,au,c,av int32
var x,aw,ax,y,j,ay,az,aA,aB,aC,e,P,aD,aE,aF,Q int32
var aG,aH,R,k,l,aI,aJ,n,S,T,h,aK,aL,o,U,aM int32
var aN,aO,aP,V,aQ,aR,aS,p,aT,aU,aV,aW,q,r,aX,z int32
var A,B,W,aY,aZ,X,a0,a1,Y,a2,a3,a4,a5,Z,aa,a6 int32
var ab,ac,C,D,E,ad,a7,a8,ae,d,a9,ba,bb,bc,bd,be int32
var bf,bg,bh,bi,bj,bk,bl,bm,s,bn,bo,bp,bq,af,br,b int32
var f,bs int32
var bt,bu int64
_,_,_=ap,aA,aE
ag=m.G0
ah=m.G4
if ag-ah<65536{goto m
}
ai=m.G0
m.G0=ai-32
if l2!=0{goto n
}
F=0
o:if F==0{goto p
}
if l0==0{goto j
}
aj=int32(*_u8(a,uint32(l1)))
if aj!=157{goto j
}
ak=m.G0
g=ak-16
m.G0=g
*_i32(a,uint32(g)+12)=0
al=int32(*_u8(a,uint32(l2)))
if al==157{goto q
}
r:H=2
I= *_i32(a,uint32(l0))
ao=int32(*_u8(a,uint32(I)+34))
if ao&128!=0{n=H
goto g
}
ap=Fn23082(m,I,l2,1,65,g+12)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
t= *_i32(a,uint32(g)+12)
if t==0{n=H
goto g
}
J= *_i32(a,uint32(l0)+8)
ar= *_i32(a,uint32(J)+220)
K=1
u=int32(*_i16(a,uint32(l1)+32))
if 31<u{goto s
}
L=K<<(uint(u-K)%32)
t: *_i32(a,uint32(J)+220)=ar|L
v=2
i=0
w= *_i32(a,uint32(l0)+240)
if w==i{k=i
l=v
goto h
}
as= *_i32(a,uint32(w)+100)
N=as+u*40
O=N-24
at=int32(*_u8(a,uint32(O)))
if at&1!=0{k=i
l=v
goto h
}
au= *_i32(a,uint32(w))
c=Fn22928(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if c==0{k=i
l=v
goto h
}
x=N-40
aw=int32(*_u8(a,uint32(c)+17))
if aw&144!=0{goto u
}
v:y= *_i32(a,uint32(x)+16)
*_i32(a,uint32(c)+16)=y
bt= *_i64(a,uint32(x)+8)
*_i64(a,uint32(c)+8)=bt
bu= *_i64(a,uint32(x))
*_i64(a,uint32(c))=bu
j=y& -4097
*_u16(a,uint32(c)+16)=uint16(j)
if y&18==0{e=j
goto k
}
ay=int32(*_u8(a,uint32(O)+1))
if ay&32!=0{e=j
goto k
}
az=j|16384
*_u16(a,uint32(c)+16)=uint16(az)
aA=Fn22989(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
aC=int32(*_u16(a,uint32(c)+16))
e=aC
k:if int64(1)<<(uint(base.I64_extend_i32_u(e))%64)&1125899907104772==0{goto f
}
P=514
if e&P==P{goto w
}
if e&1!=0{goto f
}
x:aE=Fn22866(m,c,1)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
f:Q=0
aG=Fn23249(m,c,t,Q)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if aG!=0{goto y
}
R=Q
z:k=c
l=R
h:Fn22976(m,t)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
Fn22976(m,k)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
n=l
g:m.G0=g+16
f=n
e:bs=m.G0
m.G0=bs+32
return f
m:base.Wasm_trap_unreachable()
for{}
n:F=l1
goto o
p:if l1!=l2{goto A
}
G=0
B:f=G
goto e
A:G=2
goto B
j:S= *_i32(a,uint32(l2)+4)
T= *_i32(a,uint32(l1)+4)
h=S|T
if h&2048!=0{goto C
}
o=int32(*_u8(a,uint32(l1)))
U=int32(*_u8(a,uint32(l2)))
if base.B2i32(o!=72)&base.B2i32(o==U)==0{goto D
}
q=o
E:r= *_i32(a,uint32(l1)+8)
if r==0{goto d
}
switch q-114{case 0:goto F
case 1,2,3,4,5,6,7:goto G
case 8:b=0
goto a
default:}
switch q-169{case 0,3:goto H
default:}
G:aa= *_i32(a,uint32(l2)+8)
if aa==0{goto d
}
switch q-168{case 0,2:goto d
default:}
a6=Fn37990(m,r,aa)
a=m.M
if a6==0{goto d
}
i:b=2
a:f=b
goto e
q:am=int32(*_u16(a,uint32(l1)+32))
an=int32(*_u16(a,uint32(l2)+32))
if am==an{n=0
goto g
}
goto r
b:return 0
s:L= -2147483648
goto t
u:Fn22918(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
goto v
w:if e&1!=0{goto f
}
aD=int32(*_u8(a,uint32(c)+18))
if aD!=1{goto x
}
goto f
y:R=2
goto z
c:f=0
goto e
d:d=2
a9= *_i32(a,uint32(l2)+4)
ba= *_i32(a,uint32(l1)+4)
if(a9^ba)&1028!=0{b=d
goto a
}
if h&65536!=0{goto c
}
if h&4096!=0{b=d
goto a
}
if h&32==0{goto I
}
J:bf= *_i32(a,uint32(l1)+16)
bg= *_i32(a,uint32(l2)+16)
bh=Fn23652(m,l0,bf,bg,l3)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
if bh!=0{b=d
goto a
}
bj= *_i32(a,uint32(l1)+20)
bk= *_i32(a,uint32(l2)+20)
bl=Fn23524(m,bj,bk,l3)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
if bl!=0{b=d
goto a
}
s=int32(*_u8(a,uint32(l1)))
if s==118{goto c
}
if s==171{goto c
}
if h&16384!=0{goto c
}
bn=int32(*_u16(a,uint32(l1)+32))
bo=int32(*_u16(a,uint32(l2)+32))
if bn!=bo{b=d
goto a
}
if s==175{goto K
}
l:if s==50{goto c
}
af= *_i32(a,uint32(l1)+28)
if af==l3{goto c
}
br= *_i32(a,uint32(l2)+28)
if af!=br{b=d
goto a
}
goto c
F:ab=2
ac= *_i32(a,uint32(l2)+8)
if ac==0{b=ab
goto a
}
C=r
D=ac
L:E=int32(*_u8(a,uint32(C)))
ad=int32(*_u8(a,uint32(D)))
if E==ad{goto M
}
a7=int32(*_u8(a,uint32(E)+uint32(_consts[102])))
a8=int32(*_u8(a,uint32(ad)+uint32(_consts[102])))
if a7!=a8{b=ab
goto a
}
N:ae=1
C=C+ae
D=D+ae
goto L
C:if S&T&2048==0{goto i
}
aK= *_i32(a,uint32(l1)+8)
aL= *_i32(a,uint32(l2)+8)
if aK==aL{goto c
}
goto i
D:if o==114{goto O
}
V=U
P:if V&255!=114{goto Q
}
aQ= *_i32(a,uint32(l2)+12)
aR=Fn23652(m,l0,l1,aQ,l3)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
if!(2<=uint32(aR)){f=1
goto e
}
Q:p=2
aT=int32(*_u8(a,uint32(l1)))
if aT!=170{b=p
goto a
}
aU=int32(*_u8(a,uint32(l2)))
if aU!=168{b=p
goto a
}
aV= *_i32(a,uint32(l2)+28)
if 0<=aV{b=p
goto a
}
aW= *_i32(a,uint32(l1)+28)
if aW!=l3{b=p
goto a
}
q=170
goto E
O:aM= *_i32(a,uint32(l1)+12)
aN=Fn23652(m,l0,aM,l2,l3)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if!(uint32(aN)<2){aP=int32(*_u8(a,uint32(l2)))
V=aP
goto P
}
f=1
goto e
H:aX= *_i32(a,uint32(l2)+8)
z=r
A=aX
R:B=int32(*_u8(a,uint32(z)))
W=int32(*_u8(a,uint32(A)))
if B==W{goto S
}
aY=int32(*_u8(a,uint32(B)+uint32(_consts[102])))
aZ=int32(*_u8(a,uint32(W)+uint32(_consts[102])))
if aY!=aZ{goto i
}
T:Z=1
z=z+Z
A=A+Z
goto R
U:X=2
a0=int32(*_u8(a,uint32(l2)+7))
a1= *_i32(a,uint32(l1)+4)
Y=a1&16777216
if a0&1!=int32(uint32(Y)>>24){b=X
goto a
}
if Y==0{goto d
}
a2= *_i32(a,uint32(l1)+44)
a3= *_i32(a,uint32(l2)+44)
a4=Fn23659(m,l0,a2,a3,1)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
if a4==0{goto d
}
b=X
goto a
S:if B==0{goto U
}
goto T
M:if E!=0{goto N
}
goto d
I:bb= *_i32(a,uint32(l1)+12)
bc= *_i32(a,uint32(l2)+12)
bd=Fn23652(m,l0,bb,bc,l3)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
if bd!=0{b=d
goto a
}
goto J
K:bp=int32(*_u8(a,uint32(l1)+2))
bq=int32(*_u8(a,uint32(l2)+2))
if bp!=bq{b=d
goto a
}
goto l
goto l
}
func Fn23659(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,g,h,i,j,k,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,d,z,A,B,e,C,D,E,f,F,b int32
c=1
if l1==0{b=c
goto a
}
if l2==0{b=c
goto a
}
g=int32(*_u8(a,uint32(l1)+16))
h=int32(*_u8(a,uint32(l2)+16))
if g!=h{b=c
goto a
}
i=int32(*_u8(a,uint32(l1)+17))
j=int32(*_u8(a,uint32(l2)+17))
if i!=j{b=c
goto a
}
k=int32(*_u8(a,uint32(l1)+18))
l=int32(*_u8(a,uint32(l2)+18))
if k!=l{b=c
goto a
}
n=int32(*_u8(a,uint32(l1)+20))
o=int32(*_u8(a,uint32(l2)+20))
if n!=o{b=c
goto a
}
p= *_i32(a,uint32(l1)+24)
q= *_i32(a,uint32(l2)+24)
r=Fn23652(m,l0,p,q,-1)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if r!=0{b=c
goto a
}
t= *_i32(a,uint32(l1)+28)
u= *_i32(a,uint32(l2)+28)
v=Fn23652(m,l0,t,u,-1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v!=0{b=c
goto a
}
x= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(l2)+8)
d=Fn23524(m,x,y,-1)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if d!=0{b=d
goto a
}
A= *_i32(a,uint32(l1)+12)
B= *_i32(a,uint32(l2)+12)
e=Fn23524(m,A,B,-1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if e!=0{b=e
goto a
}
if l3!=0{goto d
}
c:b=0
a:return b
b:return 0
d:D= *_i32(a,uint32(l1)+40)
E= *_i32(a,uint32(l2)+40)
f=Fn23652(m,l0,D,E,-1)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if f!=0{b=f
goto a
}
goto c
goto c
}
func Fn25373(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aN,aO,aP,aQ,u,aR,X,b,aS,e,Y,Z,r,aa,aT,v int32
var aU,h,D,c,aV,E,k,aW,aX,ab,aY,aZ,a0,a1,a2,ac int32
var a3,ad,a4,ae,af,ag,w,J,a5,g,a6,a7,a8,K,o,L int32
var N,a9,ah,ba,ai,aj,bb,x,O,bc,ak,bd,y,p,be,al int32
var bf,am,bg,P,bh,bi,Q,bj,an,bk,R,ao,ap,i,aq,bl int32
var z,bm,ar,bn,bo,as,at,au,f,l,S,bp,bq,br,bs,F int32
var bt,av,bu,bv,bw,bx,by,bz,q,aw,G,H,bA,bB,bC,bD int32
var bE,T,ax,ay,bF,bG,bH,bI,bJ,bK,bL,U,az,s,aA,bM int32
var bN,V,bO,bP,W,A,aB,B,bQ,bR,bS,t,I,bT,bU,bV int32
var bW,bX,bY,bZ,b0,d,b1,b2,aC,b3,aD,b4,j,b5,b6,aE int32
var b7,C,b8 int32
var aF,b9,ca,cb,cc,cd,ce,n,aG,aH,aI,aJ,aK,aL,aM,cf int64
var cg,ch,ci,cj int64
_=aU
aN=m.G0
aO=m.G4
if aN-aO<65536{goto j
}
aP=m.G0
m.G0=aP-32
aQ= *_i32(a,uint32(l0)+16)
u=Fn25192(m,aQ,8746260)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
X=0
*_i32(a,uint32(l4))=X
if u==X{goto k
}
b= *_i32(a,uint32(u)+64)
aS=m.G0
e=aS-16
m.G0=e
if b==0{goto l
}
Y=8388608
Z=l3<<2
if uint32(Y)<=uint32(Z){goto m
}
r=Z
n:aa=16
aT=m.G0
v=aT-aa
m.G0=v
*_i64(a,uint32(v)+8)=0
aF=1000000000
aU=Fn37745(m,0,aF,v+8)
a=m.M
b9= *_i64(a,uint32(v)+8)
ca=base.I64_div_u_s(b9,aF)
m.G0=v+16
o:h= *_i32(a,uint32(b)+12)
D= *_i32(a,uint32(h))
c= *_i32(a,uint32(D)+76)
aV= *_i32(a,uint32(h)+100)
switch aV{case 0:goto p
default:case 3:goto f
case 5:goto c
}
g:bX=Fn25714(m,c,-31,8647418)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
d=bX
b:if d!= -37{j=d
goto d
}
b1= *_i32(a,uint32(b)+12)
b2= *_i32(a,uint32(b1))
aC= *_i32(a,uint32(b2)+76)
b3= *_i32(a,uint32(aC)+96)
if b3==0{goto q
}
aD=Fn25744(m,aC,ca)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if aD==0{goto o
}
j=aD
d:m.G0=e+16
if j== -37{goto r
}
aE=0
*_i32(a,uint32(u)+44)=aE
if j<aE{goto s
}
*_i32(a,uint32(l4))=j
C=0
e:b8=m.G0
m.G0=b8+32
return C
j:base.Wasm_trap_unreachable()
for{}
a:return 0
k:C=2
goto e
l:j= -39
goto d
m:r=Y
goto n
t:bZ=Fn25714(m,c,-31,8903498)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
d=bZ
goto b
c:at=0
*_i32(a,uint32(h)+100)=at
au= *_i32(a,uint32(b)+uint32(_consts[103]))
if au==at{goto g
}
f=au
l=0
S=l2
u: *_i32(a,uint32(e)+4)=0
bp= *_i32(a,uint32(f)+32)
if bp!=0{goto v
}
bs= *_i32(a,uint32(f)+36)
F=Fn25753(m,h,24646222,bs,e+8,e+4,9)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if F== -37{goto w
}
av=0
x:if av!=0{d=l
goto b
}
if F== -38{goto y
}
if F<0{goto z
}
q= *_i32(a,uint32(e)+8)
aw=int32(*_u8(a,uint32(q)))
if aw!=103{goto A
}
cg= *_i64(a,uint32(f)+16)
ch= *_i64(a,uint32(b)+uint32(_consts[104]))
if cg!=ch{goto B
}
U= *_i32(a,uint32(q+5))
az=8
s=int32(uint32((U^base.I32_rotr(U,int32(16)))&-16711936)>>(uint(az)%32))^base.I32_rotr(U,az)
aA= *_i32(a,uint32(e)+4)
if uint32(aA-9)<uint32(s){goto C
}
V= *_i32(a,uint32(f)+24)
if uint32(V)<uint32(s){goto D
}
if s!=V{goto E
}
F:W=l+s
if uint32(W)<=uint32(l3){goto G
}
*_i32(a,uint32(b)+uint32(_consts[105]))=q
*_i32(a,uint32(b)+uint32(_consts[106]))=W-l3
A=l3-l
aB=aA
B=l3
H: *_i32(a,uint32(b)+uint32(_consts[107]))=aB
if A!=0{goto I
}
J:cj= *_i64(a,uint32(b)+uint32(_consts[104]))
*_i64(a,uint32(b)+uint32(_consts[104]))=cj+base.I64_extend_i32_u(A)
bQ= *_i32(a,uint32(b)+uint32(_consts[107]))
if bQ==0{goto K
}
L:t= *_i32(a,uint32(f))
I= *_i32(a,uint32(f)+4)
if I!=0{goto M
}
bT= *_i32(a,uint32(f)+8)
*_i32(a,uint32(bT)+4)=t
N:if t!=0{goto O
}
bU= *_i32(a,uint32(f)+8)
*_i32(a,uint32(bU))=I
P:bV= *_i32(a,uint32(c)+12)
m.T0[bV].(func(*base.Module,int32,int32))(m,f,c)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if uint32(B)<uint32(l3){goto Q
}
R:if B!=0{d=B
goto b
}
goto g
f:ao=0
*_i32(a,uint32(h)+100)=ao
ap= *_i32(a,uint32(b)+uint32(_consts[103]))
if ap==ao{goto c
}
i=ap
h:aq= *_i32(a,uint32(i)+32)
if aq==0{goto i
}
bl= *_i32(a,uint32(i)+28)
z=Fn25601(m,D,i+40+bl,aq)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if z<0{goto S
}
ar= *_i32(a,uint32(i)+32)
*_i32(a,uint32(i)+32)=ar-z
bn= *_i32(a,uint32(i)+28)
*_i32(a,uint32(i)+28)=bn+z
if z==ar{goto i
}
bo= *_i32(a,uint32(b)+uint32(_consts[103]))
if i==bo{goto h
}
goto c
p: *_i32(a,uint32(h)+40)=0
E= *_i32(a,uint32(b)+uint32(_consts[106]))
if E!=0{goto T
}
a1=int32(*_u8(a,uint32(b)+uint32(_consts[108])))
if a1!=0{goto U
}
cc= *_i64(a,uint32(b)+uint32(_consts[104]))
cd= *_i64(a,uint32(b)+uint32(_consts[109]))
if D==0{goto V
}
a2= *_i32(a,uint32(D)+56)
ac=a2
W:if uint32(ac)<uint32(r){goto X
}
Y:ae=base.I32_wrap_i64(cd-cc)
if uint32(r)<=uint32(ae){goto f
}
af=r-ae
if uint32(af)<=uint32(r){goto Z
}
ag=0
aa:w=ag
ab:J= *_i32(a,uint32(b)+uint32(_consts[110]))
a5= *_i32(a,uint32(c)+4)
g=m.T0[a5].(func(*base.Module,int32,int32)int32)(m,J+73,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if g==0{goto ac
}
*_i32(a,uint32(g)+28)=0
*_i32(a,uint32(g)+32)=J+25
ce= *_i64(a,uint32(b)+uint32(_consts[109]))
*_i64(a,uint32(g)+16)=ce
if uint32(l3)<uint32(w){goto ad
}
K=l3
ae:if 30000<=uint32(K){goto af
}
o=K
ag: *_i32(a,uint32(g)+24)=o
*_i32(a,uint32(e)+12)=g+40
L=e+12
N=J+21
a9= *_i32(a,uint32(L))
ah=8
*_i32(a,uint32(a9))=int32(uint32((N^base.I32_rotr(N,int32(16)))&-16711936)>>(uint(ah)%32))^base.I32_rotr(N,ah)
ba= *_i32(a,uint32(L))
*_i32(a,uint32(L))=ba+4
ai= *_i32(a,uint32(e)+12)
aj=1
*_i32(a,uint32(e)+12)=ai+aj
bb=5
*_u8(a,uint32(ai))=uint8(bb)
x= *_i32(a,uint32(h)+4)
*_i32(a,uint32(g)+36)=x
*_i32(a,uint32(h)+4)=x+aj
O=e+12
bc= *_i32(a,uint32(O))
ak=8
*_i32(a,uint32(bc))=int32(uint32((x^base.I32_rotr(x,int32(16)))&-16711936)>>(uint(ak)%32))^base.I32_rotr(x,ak)
bd= *_i32(a,uint32(O))
*_i32(a,uint32(O))=bd+4
y=e+12
p= *_i32(a,uint32(b)+uint32(_consts[110]))
be= *_i32(a,uint32(y))
al=8
*_i32(a,uint32(be))=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(al)%32))^base.I32_rotr(p,al)
bf= *_i32(a,uint32(y))
am=bf+4
*_i32(a,uint32(y))=am
if p!=0{goto ah
}
ai:P=e+12
n= *_i64(a,uint32(b)+uint32(_consts[109]))
bh= *_i32(a,uint32(P))
aG=56
aH=65280
aI=40
aJ=16711680
aK=24
aL=4278190080
aM=8
*_i64(a,uint32(bh))=n<<(uint(aG)%64)|n&aH<<(uint(aI)%64)|(n&aJ<<(uint(aK)%64)|n&aL<<(uint(aM)%64))|(int64(uint64(n)>>(uint(aM)%64))&aL|int64(uint64(n)>>(uint(aK)%64))&aJ|(int64(uint64(n)>>(uint(aI)%64))&aH|int64(uint64(n)>>(uint(aG)%64))))
bi= *_i32(a,uint32(P))
*_i32(a,uint32(P))=bi+8
cf= *_i64(a,uint32(b)+uint32(_consts[109]))
*_i64(a,uint32(b)+uint32(_consts[109]))=cf+base.I64_extend_i32_u(o)
Q=e+12
bj= *_i32(a,uint32(Q))
an=8
*_i32(a,uint32(bj))=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(an)%32))^base.I32_rotr(o,an)
bk= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=bk+4
*_i32(a,uint32(g))=0
*_i32(a,uint32(g)+8)=b+4172
R= *_i32(a,uint32(b)+uint32(_consts[111]))
*_i32(a,uint32(b)+uint32(_consts[111]))=g
*_i32(a,uint32(g)+4)=R
if R!=0{goto aj
}
*_i32(a,uint32(b)+uint32(_consts[103]))=g
ak:if 30000<uint32(w){w=w-o
goto ab
}
goto f
T:if uint32(l3)<uint32(E){goto al
}
k=E
am:if k!=0{goto an
}
ao:ab= *_i32(a,uint32(b)+uint32(_consts[106]))
*_i32(a,uint32(b)+uint32(_consts[106]))=ab-k
cb= *_i64(a,uint32(b)+uint32(_consts[104]))
*_i64(a,uint32(b)+uint32(_consts[104]))=cb+base.I64_extend_i32_u(k)
if ab!=k{d=k
goto b
}
aY= *_i32(a,uint32(b)+uint32(_consts[105]))
aZ= *_i32(a,uint32(c)+12)
m.T0[aZ].(func(*base.Module,int32,int32))(m,aY,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[105]))=0
d=k
goto b
al:k=l3
goto am
an:aW= *_i32(a,uint32(b)+uint32(_consts[105]))
aX= *_i32(a,uint32(b)+uint32(_consts[107]))
base.MemoryCopy(m,l2,aW+(aX-E),k)
goto ao
U:j=0
goto d
V:ac=0
goto W
X:a3= *_i32(a,uint32(h))
ad=Fn25598(m,a3,r<<3,1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if ad!=0{d=ad
goto b
}
goto Y
Z:ag=af
goto aa
ac:a7=Fn25714(m,c,-6,9291531)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
d=a7
goto b
ad:K=w
goto ae
af:o=30000
goto ag
ah:if p!=0{goto ap
}
aq:bg= *_i32(a,uint32(y))
*_i32(a,uint32(y))=bg+p
goto ai
ap:base.MemoryCopy(m,am,b+aa,p)
goto aq
aj: *_i32(a,uint32(R))=g
goto ak
ar:as= *_i32(a,uint32(i))
if as!=0{i=as
goto h
}
goto c
i:goto ar
S: *_i32(a,uint32(h)+100)=3
d=z
goto b
v:if l!=0{d=l
goto b
}
bq=Fn25714(m,c,-31,8647418)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
d=bq
goto b
w:av=l
goto x
y:bu= *_i32(a,uint32(e)+4)
if bu!=0{goto as
}
at:by=Fn25714(m,c,-31,8795721)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
d=by
goto b
as:bv= *_i32(a,uint32(e)+8)
bw= *_i32(a,uint32(c)+12)
m.T0[bw].(func(*base.Module,int32,int32))(m,bv,c)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto at
z: *_i32(a,uint32(h)+100)=5
d=F
goto b
A:if aw!=101{goto t
}
G= *_i32(a,uint32(f))
H= *_i32(a,uint32(f)+4)
if H!=0{goto au
}
bA= *_i32(a,uint32(f)+8)
*_i32(a,uint32(bA)+4)=G
av:if G!=0{goto aw
}
bB= *_i32(a,uint32(f)+8)
*_i32(a,uint32(bB))=H
ax:bC= *_i32(a,uint32(c)+12)
m.T0[bC].(func(*base.Module,int32,int32))(m,f,c)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn25754(m,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
T= *_i32(a,uint32(q+5))
ax=8
ay=int32(uint32((T^base.I32_rotr(T,int32(16)))&-16711936)>>(uint(ax)%32))^base.I32_rotr(T,ax)
bF= *_i32(a,uint32(c)+12)
m.T0[bF].(func(*base.Module,int32,int32))(m,q,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if ay==1{goto ay
}
*_i32(a,uint32(h)+40)=ay
bI=Fn25714(m,c,-31,8649309)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
d=bI
goto b
au: *_i32(a,uint32(H))=G
goto av
aw: *_i32(a,uint32(G)+4)=H
goto ax
ay:bH=1
*_u8(a,uint32(b)+uint32(_consts[108]))=uint8(bH)
d=l
goto b
B:bK=Fn25714(m,c,-31,8507465)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
d=bK
goto b
C:bM=Fn25714(m,c,-31,8546180)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
d=bM
goto b
D:bO=Fn25714(m,c,-31,8861159)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
d=bO
goto b
E:ci= *_i64(a,uint32(b)+uint32(_consts[109]))
*_i64(a,uint32(b)+uint32(_consts[109]))=ci-base.I64_extend_i32_u(V-s)
goto F
G:A=s
aB=0
B=W
goto H
I:base.MemoryCopy(m,S,q+9,A)
goto J
K:bR= *_i32(a,uint32(c)+12)
m.T0[bR].(func(*base.Module,int32,int32))(m,q,c)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto L
M: *_i32(a,uint32(I))=t
goto N
O: *_i32(a,uint32(t)+4)=I
goto P
Q:if t!=0{f=t
l=B
S=A+S
goto u
}
goto R
q:j= -37
goto d
r:b5= *_i32(a,uint32(u)+52)
b6= *_i32(a,uint32(b5)+360)
*_i32(a,uint32(u)+44)=b6&3
C=81
goto e
az:b7=int32(*_u8(a,uint32(j)+uint32(_consts[112])))
C=b7
goto e
s:if 4294967265<uint32(j){goto az
}
C=79
goto e
}
func Fn26190(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var aP,cr,b,y,aQ,aR,z,aS,aT,A,B,C,D,E,F,cs int32
var aU,aV,G,aW,aX,aY,aZ,H,I,J,K,L,N,ct,f,o int32
var O,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be int32
var P,bf,Q,bg,bh,bi,bj,bk,bl,bm,j,R,bn,bo,S,T int32
var U,k,p,V,cu,cv,bp,cw,bq,br,bs,bt,bu,bv,cx,cy int32
var bw,bx,W,by,q,X,bz,r,g,bA,Y,Z,bB,bC,aa,s int32
var t,ab,ac,ad,ae,af,u,h,ag,ah,bD,cz,bE,bF,cA,bG int32
var cB,bH,cC,ai,cD,cE,cF,d,aj,ak,bI,cG,al,bJ,cH,bK int32
var bL,cI,bM,cJ,bN,cK,bO,cL,bP,cM,am,cN,an,cO,cP,cQ int32
var cR,cS,bQ,bR,bS,bT,ao,bU,bV,bW,bX,bY,bZ,b0,ap,b1 int32
var aq,b2,b3,b4,b5,b6,b7,b8,l,ar,b9,ca,as,at,au,n int32
var v,av,cT,cU,cb,cV,cc,cd,ce,cf,cg,ch,cW,cX,ci,w int32
var aw,x,cj,ax,ay,ck,i,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var c,aI,aJ,cl,cY,aK,e,cZ,c0,c1,aL,c2,cm,cn,c3,co int32
var c4,cp,c5,c6,cq,c7,aM,c8,aN,c9,da,db,dc,dd,aO,de int32
var df,dg int32
aP=0
cr=m.G0
b=cr-97200
m.G0=b
if l9==aP{goto c
}
aV=6
G= -3
aW=l1+3
if aW<=G{goto d
}
aX=aW
e:aY= -6
if l2<=aY{goto f
}
aZ=l2
g:H=G
I=b
J=l0<<1-l3*aV-aV
h:if aZ+3==H{goto a
}
K=aX+3
L=I
N=J
i:if K!=0{goto j
}
H=H+1
I=I+(l1<<2+24)
J=J+l3<<1
goto h
a:f=l1+6
o=l1*12+b+84
O=l1+9
a0= -4
a1=O&a0+16
if uint32(a0)<=uint32(l7-14){goto k
}
a7=b+64800
a8=b+32400
a9=o+f*-12-12
ba=6
bb=l1+ba
bc=l2+ba
bd=l7<<4
be=2
P= *_i32(a,uint32(bd)+uint32(_consts[117]))
bf=l1+9
Q=bf&-4+16
Fn26201(m,a9,bb,bc,f,P,0,a8,Q)
a=m.M
Fn26201(m,a9,bb,bc,f,P,1,a7,Q)
a=m.M
bg=2
bh=be*Q<<(uint(bg)%32)
bi=1
bj=P<<(uint(bi)%32)|bi
bk=bj*bj
bl= -2
if l1<=bl{goto l
}
bm=l1
m:j=1
R=l8-8
bn=R<<(uint(j)%32)
bo=bf<<3&-32+136
S= -1
T=a8+bo
U=bo+a7
n:if base.B2i32(l2<S)==0{goto o
}
bx=0
if bx<l2{goto p
}
W=bx
q:by=0
if by<l1{goto r
}
q=by
s:X=2
bz=3
r=int32(uint32(O)>>(uint(X)%32))
g=r<<4- -64
bA=r<<5
Y=b+64800
Z=b+32400
bB=r<<6
bC=r*48
aa=bA+Y
s=l4
t=o
ab=bB+Y
ac=Z+bB
ad=Z+bA
ae=Z+bC
af=bC+Y
u=aP
t:if base.B2i32(u==W)==0{goto u
}
if 4294967293<uint32(l7-16){goto b
}
bQ=q
bR=W
bS=a1*bz|bz
v:bT=0
ao=1
bU=b+64800
bV=b+32400
bW=o+f*-12-12
bX=6
bY=l1+bX
bZ=l2+bX
b0=l7<<4
ap= *_i32(a,uint32(b0)+uint32(_consts[113]))
b1=l1+9
aq=b1&-4+16
Fn26201(m,bW,bY,bZ,f,ap,bT,bV,aq)
a=m.M
Fn26201(m,bW,bY,bZ,f,ap,ao,bU,aq)
a=m.M
b2=2
b3=ao*aq<<(uint(b2)%32)
b4=1
b5=ap<<(uint(b4)%32)|b4
b6=b5*b5
b7= -2
if l1<=b7{goto w
}
b8=l1
x:l=1
ar=l8-8
b9=ar<<(uint(l)%32)
ca=b1<<3&-32+136
as= -1
at=bV+ca
au=ca+bU
y:if base.B2i32(l2<as)==0{goto z
}
w=2
aw=O<<(uint(w)%32)& -16
x=bS<<(uint(w)%32)
cj=aw+x
ax=b+64800
ay=b+32400
ck=x-aw-68
i=aw- -64
az=ay+cj
aA=l5
aB=cj+ax
aC=o
aD=ax+ck
aE=ay+x
aF=ck+ay
aG=bT
aH=ax+x
A:if aG==bR{goto b
}
c=0
aI=bQ
B:if aI!=0{goto C
}
az=az+i
aA=aA+l6<<(uint(w)%32)
aB=aB+i
aC=aC+(l1<<(uint(w)%32)+24)
aD=aD+i
aE=aE+i
aF=aF+i
aG=aG+1
aH=i+aH
goto A
c:y= -3
aQ=l1+3
if aQ<=y{goto D
}
aR=aQ
E:z=3
aS= -6
if l2<=aS{goto F
}
aT=l2
G:A=y
B=b
C=l0-l3*z-z
H:if A==aT+3{goto a
}
D=aR+z
E=B
F=C
I:if D!=0{goto J
}
A=A+1
B=B+(l1<<2+24)
C=l3+C
goto H
D:aR=y
goto E
F:aT=aS
goto G
J:cs=int32(*_u8(a,uint32(F)))
*_i32(a,uint32(E))=cs
aU=1
D=D-aU
E=E+4
F=F+aU
goto I
d:aX=G
goto e
f:aZ=aY
goto g
j:ct=int32(*_u16(a,uint32(N)))
*_i32(a,uint32(L))=ct
K=K-1
L=L+4
N=N+2
goto i
b:m.G0=b+97200
return 0
k:a2=0
if a2<l2{goto K
}
a3=a2
L:a4=0
if a4<l1{goto M
}
a5=a4
N:a6=3
bQ=a5
bR=a3
bS=a1*a6|a6
goto v
K:a3=l2
goto L
M:a5=l1
goto N
l:bm=bl
goto m
o:k=T
p=U
V=bm+2
O:if V==0{S=S+be
T=T+bh
U=U+bh
goto n
}
cu= *_i32(a,uint32(bd)+uint32(_consts[118]))
cv= *_i32(a,uint32(p))
bp=(cv+int32(uint32(j<<(uint(bn)%32))>>(uint(j)%32)))>>(uint(bn)%32)*bk
cw= *_i32(a,uint32(k))
bq=(cw+j<<(uint(R)%32)>>(uint(j)%32))>>(uint(R)%32)
br=bp-bq*bq
if uint32(br)<=uint32(bp){goto P
}
bs=0
Q:bt=int32(uint32(cu*bs+524288)>>20)
if 255<=uint32(bt){goto R
}
bu=bt
S:bv= *_i32(a,uint32(bu<<2)+uint32(_consts[115]))
*_i32(a,uint32(p))=bv
cx= *_i32(a,uint32(bk<<(uint(bg)%32))+uint32(_consts[116]))
cy= *_i32(a,uint32(k))
*_i32(a,uint32(k))=int32(uint32(cx*(cy*(256-bv))+2048)>>12)
bw=4
k=k+bw
p=p+bw
V=V-1
goto O
P:bs=br
goto Q
R:bu=255
goto S
p:W=l2
goto q
r:q=l1
goto s
u:if u&1!=0{goto T
}
d=0
aj=q
U:if aj!=0{ak=d+ac
bI=268
cG= *_i32(a,uint32(ak+bI))
al=d+ad
bJ=140
cH= *_i32(a,uint32(al+bJ))
bK=6
bL=272
cI= *_i32(a,uint32(ak+bL))
bM=144
cJ= *_i32(a,uint32(al+bM))
bN=264
cK= *_i32(a,uint32(ak+bN))
bO=136
cL= *_i32(a,uint32(al+bO))
bP=5
cM= *_i32(a,uint32(d+t))
am=d+ab
cN= *_i32(a,uint32(am+bN))
an=d+aa
cO= *_i32(a,uint32(an+bO))
cP= *_i32(a,uint32(an+bM))
cQ= *_i32(a,uint32(am+bL))
cR= *_i32(a,uint32(am+bI))
cS= *_i32(a,uint32(an+bJ))
*_i32(a,uint32(d+s))=((cG+cH)*bK+(cI+(cJ+(cK+cL)))*bP+cM*((cN+cO+cP+cQ)*bP+(cR+cS)*bK)+256)>>9
d=d+4
aj=aj-1
goto U
}
V:aa=aa+g
s=s+l6<<(uint(X)%32)
t=t+(l1<<(uint(X)%32)+24)
ab=ab+g
ac=ac+g
ad=ad+g
ae=g+ae
af=g+af
u=u+1
goto t
T:h=0
ag=q
W:if ag==0{goto V
}
ah=h+ae
bD=204
cz= *_i32(a,uint32(ah+bD))
bE=6
bF=208
cA= *_i32(a,uint32(ah+bF))
bG=200
cB= *_i32(a,uint32(ah+bG))
bH=5
cC= *_i32(a,uint32(h+t))
ai=h+af
cD= *_i32(a,uint32(ai+bF))
cE= *_i32(a,uint32(ai+bG))
cF= *_i32(a,uint32(ai+bD))
*_i32(a,uint32(h+s))=(cz*bE+(cA+cB)*bH+cC*((cD+cE)*bH+cF*bE)+128)>>8
h=h+4
ag=ag-1
goto W
w:b8=b7
goto x
z:n=at
v=au
av=b8+2
X:if av==0{as=as+ao
at=at+b3
au=au+b3
goto y
}
cT= *_i32(a,uint32(b0)+uint32(_consts[114]))
cU= *_i32(a,uint32(v))
cb=(cU+int32(uint32(l<<(uint(b9)%32))>>(uint(l)%32)))>>(uint(b9)%32)*b6
cV= *_i32(a,uint32(n))
cc=(cV+l<<(uint(ar)%32)>>(uint(l)%32))>>(uint(ar)%32)
cd=cb-cc*cc
if uint32(cd)<=uint32(cb){goto Y
}
ce=0
Z:cf=int32(uint32(cT*ce+524288)>>20)
if 255<=uint32(cf){goto aa
}
cg=cf
ab:ch= *_i32(a,uint32(cg<<2)+uint32(_consts[115]))
*_i32(a,uint32(v))=ch
cW= *_i32(a,uint32(b6<<(uint(b2)%32))+uint32(_consts[116]))
cX= *_i32(a,uint32(n))
*_i32(a,uint32(n))=int32(uint32(cW*(cX*(256-ch))+2048)>>12)
ci=4
n=n+ci
v=v+ci
av=av-1
goto X
Y:ce=cd
goto Z
aa:cg=255
goto ab
C:aJ=c+az
cl= -64
cY= *_i32(a,uint32(aJ-cl))
aK=c+aE
e=4
cZ= *_i32(a,uint32(aK-e))
c0= *_i32(a,uint32(aK))
c1= *_i32(a,uint32(aK+e))
aL=c+aF
c2= *_i32(a,uint32(aL+e))
cm=2
cn=68
c3= *_i32(a,uint32(aJ+cn))
co=8
c4= *_i32(a,uint32(aL+co))
cp=60
c5= *_i32(a,uint32(aJ+cp))
c6= *_i32(a,uint32(aL))
cq=3
c7= *_i32(a,uint32(c+aC))
aM=c+aB
c8= *_i32(a,uint32(aM+cp))
aN=c+aD
c9= *_i32(a,uint32(aN))
da= *_i32(a,uint32(aN+co))
db= *_i32(a,uint32(aM+cn))
dc= *_i32(a,uint32(aM-cl))
dd= *_i32(a,uint32(aN+e))
aO=c+aH
de= *_i32(a,uint32(aO-e))
df= *_i32(a,uint32(aO))
dg= *_i32(a,uint32(aO+e))
*_i32(a,uint32(c+aA))=((cY+(cZ+c0+c1+c2))<<(uint(cm)%32)+(c3+(c4+(c5+c6)))*cq+c7*((c8+c9+da+db)*cq+(dc+(dd+(de+df+dg)))<<(uint(cm)%32))+256)>>9
c=c+e
aI=aI-1
goto B
}
func Fn29530(m*base.Module,l0 int32){a:=m.M
var w,bd,c,x,f,be,bf,bg,bh,y,Q,bi,R,S,T,U int32
var bj,V,bk,bl,W,X,z,bm,bn,bo,bp,k,bq,br,bs,Y int32
var A,Z,aa,ab,ac,o,d,bt,g,p,bu,ad,ae,bv,h,q int32
var bw,af,ag,bx,ah,ai,aj,ak,al,i,B,by,bz,am,bA,an int32
var ao,C,ap,D,bB,bC,aq,ar,as,E,at,F,au,av,G,aw int32
var bD,ax,ay,az,aA,l,bE,aB,bF,n,bG,aC,aD,aE,bH,aF int32
var aG,bI,aH,r,aI,bJ,aJ,H,aK,bK,aL,aM,aN,bL,aO,aP int32
var aQ,bM,bN,s,aR,aS,aT,bO,aU,bP,aV,b,I,J,bQ,K int32
var aW,bR,bS,t,aX,aY,aZ,bT,bU,bV,a0,bW,bX,bY,L,bZ int32
var b0,a1,a2,b1,b2,b3,b4,b5,b6,b7,b8,a3,a4,b9,ca,u int32
var a5,a6,a7,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,N,cl,cm int32
var cn,O,e,co int32
var v,cp,a8,a9,cq,j,ba,bb,bc int64
var P,cr float64
w=0
bd=m.G0
c=bd-16
m.G0=c
x= *_i32(a,uint32(l0)+uint32(_consts[119]))
f= *_i32(a,uint32(l0)+uint32(_consts[120]))
be= *_i32(a,uint32(l0)+uint32(_consts[121]))
bf= *_i32(a,uint32(l0)+uint32(_consts[122]))
bg= *_i32(a,uint32(l0)+uint32(_consts[123]))
bh= *_i32(a,uint32(bg)+72)
y= *_i32(a,uint32(l0))
Q=int32(*_u8(a,uint32(l0)+uint32(_consts[124])))
bi=int32(*_u8(a,uint32(y+Q)+256))
R=6
S= *_i32(a,uint32(y+Q<<2)+1008)
if R<=S{goto p
}
T=S
q:U= *_i32(a,uint32(y)+uint32(_consts[125]))
bj=base.I32_div_s(U,int32(100))
if 1599<U{goto r
}
V=bj
s:bk=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
bl= *_i32(a,uint32(l0)+uint32(_consts[127]))
W=1
X= *_i32(a,uint32(l0)+uint32(_consts[128]))
if uint32(W)<uint32(X){k=W
goto d
}
z=0
if X!=0{k=z
goto d
}
bm=int32(*_u8(a,uint32(l0)+uint32(_consts[129])))
if bm!=0{k=z
goto d
}
bn= *_i32(a,uint32(l0))
bo= *_i32(a,uint32(bn)+uint32(_consts[130]))
if bo==0{k=z
goto d
}
bp=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
k=base.B2i32(bp!=1)
d:bq= *_i32(a,uint32(l0)+uint32(_consts[132]))
br=int32(*_u8(a,uint32(l0)+uint32(_consts[131])))
bs=Fn29522(m,bh,bi,be+bf,bq,br)
a=m.M
v=base.I64_extend_i32_s(bs)
if bk==0{j=v
goto e
}
if bl!=0{j=v
goto e
}
if k==0{j=v
goto e
}
Y=2
cp=int64(*_i32(a,uint32(T<<(uint(Y)%32))+uint32(_consts[133])))
a8=7
a9=cp*v>>(uint(a8)%64)
cq=int64(*_i32(a,uint32(V<<(uint(Y)%32))+uint32(_consts[134])))
j=a9*cq>>(uint(a8)%64)+a9
e:ba=2147483647
if ba<=j{goto t
}
bb=j
u:if j<=0{goto v
}
A=base.I32_wrap_i64(bb)
w: *_i32(a,uint32(l0)+uint32(_consts[135]))=A
Z=1
aa=A>>6
if aa<=Z{goto x
}
ab=aa
y: *_i32(a,uint32(l0)+uint32(_consts[136]))=ab
ac= *_i32(a,uint32(l0)+uint32(_consts[120]))
bc=0
*_i64(a,uint32(c)+8)=bc
*_i64(a,uint32(c))=bc
if ac!=0{goto z
}
ak=169
A:al=l0+253536
i=w
B:if i!=8{goto C
}
aG= *_i32(a,uint32(l0)+uint32(_consts[142]))
bI= *_i32(a,uint32(l0)+uint32(_consts[143]))
aH= *_i32(a,uint32(bI<<2)+uint32(_consts[144]))
if uint32(aG)<uint32(aH){goto D
}
r=aH
E: *_i32(a,uint32(l0)+uint32(_consts[142]))=r
aI= *_i32(a,uint32(l0)+uint32(_consts[145]))
bJ= *_i32(a,uint32(l0)+uint32(_consts[146]))
aJ= *_i32(a,uint32(bJ<<2)+uint32(_consts[144]))
if uint32(aI)<uint32(aJ){goto F
}
H=aJ
G: *_i32(a,uint32(l0)+uint32(_consts[145]))=H
aK= *_i32(a,uint32(l0)+uint32(_consts[147]))
bK= *_i32(a,uint32(l0)+uint32(_consts[148]))
aL= *_i32(a,uint32(bK<<2)+uint32(_consts[144]))
if uint32(aK)<uint32(aL){goto H
}
aM=aL
I: *_i32(a,uint32(l0)+uint32(_consts[147]))=aM
aN= *_i32(a,uint32(l0)+uint32(_consts[149]))
bL= *_i32(a,uint32(l0)+uint32(_consts[150]))
aO= *_i32(a,uint32(bL<<2)+uint32(_consts[144]))
if uint32(aN)<uint32(aO){goto J
}
aP=aO
K: *_i32(a,uint32(l0)+uint32(_consts[149]))=aP
aQ=1
bM=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
if bM&253==0{s=aQ
goto h
}
if f!=0{s=base.B2i32(x<2)
goto h
}
bN= *_i32(a,uint32(l0)+uint32(_consts[151]))
s=base.B2i32(bN&7==1)
h:if f!=0{goto L
}
aR=1
M:if r!=0{goto N
}
aS=s
O:if r==1{goto P
}
aT=aS
Q:if aT!=0{goto R
}
K=H
S:aW=1
bR=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
if bR&253==0{t=aW
goto i
}
if f!=0{t=base.B2i32(x<2)
goto i
}
bS= *_i32(a,uint32(l0)+uint32(_consts[151]))
t=base.B2i32(bS&7==1)
i:if f!=0{goto T
}
aX=1
U:if K!=0{goto V
}
aY=t
W:if K==1{goto X
}
aZ=aY
Y:if aZ!=0{goto Z
}
aa:bW=int32(*_u8(a,uint32(l0)+uint32(_consts[152])))
if bW!=1{goto c
}
bX=int32(*_u8(a,uint32(l0)+uint32(_consts[153])))
switch bX-1{case 0:goto ab
case 1:goto ac
default:}
c:a3= *_i32(a,uint32(l0)+uint32(_consts[147]))
a4=1
b9=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
if b9&253==0{u=a4
goto j
}
if f!=0{u=base.B2i32(x<2)
goto j
}
ca= *_i32(a,uint32(l0)+uint32(_consts[151]))
u=base.B2i32(ca&7==1)
j:if f!=0{goto ad
}
a5=1
ae:if a3!=0{goto af
}
a6=u
ag:if a3==1{goto ah
}
a7=a6
ai:if a7==0{goto aj
}
a:cb= *_i32(a,uint32(l0)+uint32(_consts[154]))
Fn29520(m,l0+243744,l0+98840,cb)
a=m.M
aj:cc= *_i32(a,uint32(l0)+uint32(_consts[120]))
if cc!=0{goto ak
}
al:ce=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
if ce&253!=0{goto b
}
cf=int32(*_u8(a,uint32(l0)+uint32(_consts[155])))
if cf!=1{goto b
}
cg=int32(*_u8(a,uint32(l0)+uint32(_consts[156])))
if cg==0{goto b
}
ch= *_i32(a,uint32(l0)+uint32(_consts[128]))
if ch==1{goto b
}
ci=int32(*_u8(a,uint32(l0)+uint32(_consts[129])))
if ci==1{goto b
}
cj= *_i32(a,uint32(l0)+uint32(_consts[157]))
if cj!=0{goto am
}
N=Fn26111(m,8,262160)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[157]))=N
if N==0{goto an
}
O=N
ao: *_i32(a,uint32(l0)+uint32(_consts[158]))=O
e=O
ap:co= *_i32(a,uint32(l0)+uint32(_consts[154]))
*_i32(a,uint32(e)+uint32(_consts[159]))=e+196616
*_i32(a,uint32(e)+uint32(_consts[160]))=e+65548
Fn27628(m,e,e+262152,co+12198,-1)
a=m.M
b:m.G0=c+16
return
p:T=R
goto q
r:V=15
goto s
t:bb=ba
goto u
v:A=1
goto w
x:ab=Z
goto y
z:o=w
d=w
aq:switch o-3{case 0:goto ar
case 1:goto as
default:}
bt=int32(*_i8(a,uint32(o<<1)+uint32(_consts[140])))
g=0
at:if g==4{goto au
}
p=int32(*_u8(a,uint32(g)+uint32(_consts[141])))
if 13<=uint32(p){goto av
}
if uint32(p)<=9{goto aw
}
ad= -1
ax:ae=ad
ay:bv=int32(*_u8(a,uint32(ae+(bt<<2+25563184))))
*_u8(a,uint32(g+(d+c)))=uint8(bv)
g=g+1
goto at
as:ai=0
if ai<d{goto az
}
aj=ai
aA:ak=aj
goto A
k:o=o+1
d=ah
goto aq
aB:ah=h+d
goto k
au:ah=g+d
goto k
ar:h=0
aC:if h==4{goto aB
}
q=int32(*_u8(a,uint32(h)+uint32(_consts[137])))
if 13<=uint32(q){goto aD
}
if uint32(q)<=9{goto aE
}
af= -1
aF:ag=af
aG:bx=int32(*_u8(a,uint32(ag)+uint32(_consts[139])))
*_u8(a,uint32(h+(d+c)))=uint8(bx)
h=h+1
goto aC
av:ae=p-13
goto ay
aw:bu= *_i32(a,uint32(p<<2)+uint32(_consts[138]))
ad=bu
goto ax
aD:ag=q-13
goto aG
aE:bw= *_i32(a,uint32(q<<2)+uint32(_consts[138]))
af=bw
goto aF
az:aj=d
goto aA
C:B= *_i32(a,uint32(l0)+uint32(_consts[122]))
by=int32(*_u8(a,uint32(l0)+uint32(_consts[161])))
if by==0{D=B
goto l
}
bz=int32(*_u8(a,uint32(al+i&255<<2)+132))
if bz&1==0{D=B
goto l
}
am=4
bA=int32(*_i16(a,uint32(al+i<<(uint(am)%32)+am)))
an=B+bA
ao=0
if ao<an{goto aH
}
C=ao
aI:if 255<=C{goto aJ
}
ap=C
aK:D=ap
l:bB= *_i32(a,uint32(l0)+uint32(_consts[121]))
bC= *_i32(a,uint32(l0)+uint32(_consts[123]))
aq= *_i32(a,uint32(bC)+72)
switch aq-8{case 0:P=float64(0.25)
goto f
default:aA= -1
case 2:goto aL
case 4:goto aM
}
aN:l=0
aO:if base.B2i32(l==22)==0{goto aP
}
i=i+1
goto B
aH:C=an
goto aI
aJ:ap=255
goto aK
f:ar=D+bB
as=0
if as<ar{goto aQ
}
E=as
aR:if 255<=E{goto aS
}
at=E
aT:switch aq-8{case 0:F=25073424
goto g
default:ax=65535
case 2:goto aU
case 4:goto aV
}
aW:cr=Fn37887(m,base.F64_mul(P,base.F64_convert_i32_s(base.I32_extend16_s(ax))),float64(1.25))
a=m.M
ay=base.I32_trunc_sat_f64_s(base.F64_mul(cr,float64(5.12)))
if ay<=8{goto aX
}
az=ay
aY:aA=az
goto aN
aM:P=float64(0.015625)
goto f
aL:P=float64(0.0625)
goto f
aQ:E=ar
goto aR
aS:at=255
goto aT
g:au=at+0
av=0
if av<au{goto aZ
}
G=av
a0:if 255<=G{goto a1
}
aw=G
a2:bD=int32(*_u16(a,uint32(F+aw<<1)))
ax=bD
goto aW
aV:F=25074448
goto g
aU:F=25073936
goto g
aZ:G=au
goto a0
a1:aw=255
goto a2
aX:az=8
goto aY
aP:bE=int32(*_u8(a,uint32(l)+uint32(_consts[162])))
aB=aA*bE
bF=base.I32_div_s(int32(2147483647),aB)
n=0
a3:if base.B2i32(n==ak)!=0{l=l+1
goto aO
}
if ac!=0{goto a4
}
aC=n
a5:aD=aC<<2
aE= *_i32(a,uint32(l0+262296+aD))
if aE<bF{goto a6
}
aF=2147483647
a7: *_i32(a,uint32(aD+(l0+262972+i*14872+l*676)))=aF
n=n+1
goto a3
a4:bG=int32(*_u8(a,uint32(n+c)))
aC=bG
goto a5
a6:bH=base.I32_div_s(aE*aB,int32(4))
aF=bH
goto a7
D:r=aG
goto E
F:H=aI
goto G
H:aM=aK
goto I
J:aP=aN
goto K
L:aR=s
goto M
N:aS=aR
goto O
P:aT=aQ
goto Q
R:bO= *_i32(a,uint32(l0)+uint32(_consts[154]))
aU=bO+11912
bP=int32(*_u8(a,uint32(l0)+uint32(_consts[163])))
aV=int32(*_u8(a,uint32(l0)+uint32(_consts[164])))
b= *_i32(a,uint32(l0)+uint32(_consts[165]))
if b!=0{goto a8
}
m:bQ= *_i32(a,uint32(l0)+uint32(_consts[145]))
K=bQ
goto S
a8: *_i32(a,uint32(b)+uint32(_consts[166]))=b+458752
*_i32(a,uint32(b)+uint32(_consts[167]))=b+327684
*_i32(a,uint32(b)+uint32(_consts[168]))=b+196616
*_i32(a,uint32(b)+uint32(_consts[169]))=b+65548
I=b+524288
if bP!=0{goto a9
}
if aV!=0{goto ba
}
J=I
bb: *_i32(a,uint32(b)+uint32(_consts[170]))=J
Fn27628(m,b,J,aU,base.I32_extend8_s(aV))
a=m.M
goto m
a9: *_i32(a,uint32(b)+uint32(_consts[170]))=I
Fn27628(m,b,I,aU,-1)
a=m.M
goto m
ba:J=b+524296
goto bb
T:aX=t
goto U
V:aY=aX
goto W
X:aZ=aW
goto Y
Z:bT= *_i32(a,uint32(l0)+uint32(_consts[154]))
bU= *_i32(a,uint32(l0)+uint32(_consts[123]))
bV=int32(*_u8(a,uint32(bU)+77))
if bV!=0{goto bc
}
a0=3
bd:Fn29527(m,l0+129460,bT,a0)
a=m.M
goto aa
bc:a0=1
goto bd
ab:L= *_i32(a,uint32(l0)+uint32(_consts[171]))
bZ= *_i32(a,uint32(l0)+uint32(_consts[172]))
if bZ!=1{goto n
}
if L!=1{goto n
}
b0=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
if b0&253==0{goto a
}
a1= *_i32(a,uint32(l0)+uint32(_consts[173]))
if a1==0{goto o
}
a2= *_i32(a,uint32(l0)+uint32(_consts[174]))
if a2==0{goto o
}
b1= *_i32(a,uint32(l0)+uint32(_consts[175]))
if b1!=a1{goto a
}
b2= *_i32(a,uint32(l0)+uint32(_consts[176]))
if b2!=a2{goto a
}
o:b3= *_i32(a,uint32(l0)+uint32(_consts[177]))
if b3!=0{goto a
}
b4= *_i32(a,uint32(l0)+uint32(_consts[119]))
if b4<10{goto a
}
b5= *_i32(a,uint32(l0)+uint32(_consts[178]))
b6= *_i32(a,uint32(b5)+112)
if b6<10{goto a
}
b7=int32(*_u8(a,uint32(l0)+uint32(_consts[151])))
if b7&7!=0{goto c
}
goto a
ac:bY= *_i32(a,uint32(l0)+uint32(_consts[179]))
if bY!=1{goto c
}
goto a
n:if L<2{goto c
}
b8= *_i32(a,uint32(l0)+uint32(_consts[180]))
if b8!=L-1{goto a
}
goto c
ad:a5=u
goto ae
af:a6=a5
goto ag
ah:a7=a4
goto ai
ak:cd= *_i32(a,uint32(l0)+uint32(_consts[181]))
if cd==0{goto b
}
goto al
am:ck= *_i32(a,uint32(l0)+uint32(_consts[158]))
e=ck
goto ap
an:cl= *_i32(a,uint32(l0)+uint32(_consts[182]))
Fn26098(m,cl,2,9108002,0)
a=m.M
cm=m.ExcPending
if cm==0{cn= *_i32(a,uint32(l0)+uint32(_consts[157]))
O=cn
goto ao
}
return
}
func Fn30646(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aX,w,aY,aZ,a0,a1,I,j,c,a2,h,x,d,k,J,a3 int32
var D,a4,K,L,a5,E,a6,N,F,O,a7,y,a8,l,a9,ba int32
var z,A,P,Q,bb,bc,o,bd,be,s,R,S,bf,bg,p,T int32
var U,bh,bi,t,V,W,X,Y,e,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,i,G,bj,f int32
var q,as,u,at,r,au,v,av,aw,ax,ay,az,b,aA,H,aB int32
var n,B,bk,C,aC,aD,g,bl,bm,aE,aF,aG,aH,aI,aJ,bn int32
var bo,aK,aL,aM,bp,bq,aN,aO,aP,aQ,br,bs,aR,aS,aT,bt int32
var bu,aU,aV,bv,bw,bx,aW int32
aX=m.G0
w=aX-416
m.G0=w
aY= *_i32(a,uint32(l0)+324)
aZ= *_i32(a,uint32(l0)+420)
a0= *_i32(a,uint32(aZ)+124)
if a0==8{a1= *_i32(a,uint32(l0)+212)
if a1==12{I=16
}else{I=1
}
j=I
}else{j=1
}
c=aY+4096
a2= *_i32(a,uint32(l1)+80)
h=l2
x=0
for{d=x+w
k=x+a2
J=192
a3= *_i32(a,uint32(k+J))
D=96
a4=int32(*_i16(a,uint32(h+D)))
K=a3*(j*a4)
L=128
a5= *_i32(a,uint32(k+L))
E= -64
a6=int32(*_i16(a,uint32(h-E)))
N=a5*(j*a6)
F=K+N
O=F*9465
a7= *_i32(a,uint32(k-E))
y=32
a8=int32(*_i16(a,uint32(h+y)))
l=a7*(j*a8)
a9= *_i32(a,uint32(k))
ba=int32(*_i16(a,uint32(h)))
z=a9*(j<<13*ba)|2048
A=N-K
P=z+A*793
Q=O+l*11249+P
bb= *_i32(a,uint32(k+D))
bc=int32(*_i16(a,uint32(h+48)))
o=bb*(j*bc)
bd= *_i32(a,uint32(k+y))
be=int32(*_i16(a,uint32(h+16)))
s=bd*(j*be)
R=(o+s)*10832
S=160
bf= *_i32(a,uint32(k+S))
bg=int32(*_i16(a,uint32(h+80)))
p=bf*(j*bg)
T=(p+s)*9534
U=224
bh= *_i32(a,uint32(k+U))
bi=int32(*_i16(a,uint32(h+112)))
t=bh*(j*bi)
V=t+s
W=7682
X=V*W
Y=R+s*-16549+T+X
e=12
*_i32(a,uint32(d+384))=(Q-Y)>>(uint(e)%32)
*_i32(a,uint32(d))=(Q+Y)>>(uint(e)%32)
Z=A*3989+z
aa=F*2592
ab=Z+(l*8672-aa)
ac=(t+o)* -9534
ad=(o+p)* -2773
ae=ac+(R+o*6859+ad)
*_i32(a,uint32(d+352))=(ab-ae)>>(uint(e)%32)
*_i32(a,uint32(d+y))=(ab+ae)>>(uint(e)%32)
af=(t+p)* -5384
ag=ad+p*-12879+T+af
ah=l*4108-O+P
*_i32(a,uint32(d-E))=(ag+ah)>>(uint(e)%32)
*_i32(a,uint32(d+320))=(ah-ag)>>(uint(e)%32)
ai=ac+t*18068+X+af
aj=A*-7678+z
ak=F*3570
al=aj+(l*-1396-ak)
*_i32(a,uint32(d+D))=(ai+al)>>(uint(e)%32)
*_i32(a,uint32(d+288))=(al-ai)>>(uint(e)%32)
am=V*2773+(p-o)*W
an=am+s*2611+o*-3818
ao=ak+l*-6581+aj
*_i32(a,uint32(d+L))=(an+ao)>>(uint(e)%32)
*_i32(a,uint32(d+256))=(ao-an)>>(uint(e)%32)
ap=am+p*3150+t*-14273
aq=aa+l*-10258+Z
*_i32(a,uint32(d+S))=(ap+aq)>>(uint(e)%32)
*_i32(a,uint32(d+U))=(aq-ap)>>(uint(e)%32)
*_i32(a,uint32(d+J))=((A-l)*11585+z)>>(uint(e)%32)
ar=x+4
if ar!=y{h=h+2
x=ar
continue
}
break
break
}
i=w
G=0
for{bj= *_i32(a,uint32(l3+G))
f=bj+l4<<1
q= *_i32(a,uint32(i+12))
as=4
u= *_i32(a,uint32(i+as))
at=(q+u)*10832
r= *_i32(a,uint32(i+20))
au=(r+u)*9534
v= *_i32(a,uint32(i+28))
av=v+u
aw=7682
ax=av*aw
ay=at+u*-16549+au+ax
az= *_i32(a,uint32(i+24))
b=16
aA= *_i32(a,uint32(i+b))
H=az+aA
aB=H*9465
n= *_i32(a,uint32(i+8))
B=aA-az
bk= *_i32(a,uint32(i))
C=bk<<13+65536
aC=B*793+C
aD=aB+n*11249+aC
g=32766
bl=int32(*_u16(a,uint32(c+int32(uint32(ay+aD)>>(uint(b)%32))&g)))
*_u16(a,uint32(f))=uint16(bl)
bm=int32(*_u16(a,uint32(c+int32(uint32(aD-ay)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+24)=uint16(bm)
aE=(q+v)* -9534
aF=(q+r)* -2773
aG=aE+(at+q*6859+aF)
aH=B*3989+C
aI=H*2592
aJ=aH+(n*8672-aI)
bn=int32(*_u16(a,uint32(c+int32(uint32(aG+aJ)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+2)=uint16(bn)
bo=int32(*_u16(a,uint32(c+int32(uint32(aJ-aG)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+22)=uint16(bo)
aK=(r+v)* -5384
aL=aF+r*-12879+au+aK
aM=n*4108-aB+aC
bp=int32(*_u16(a,uint32(c+int32(uint32(aL+aM)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+4)=uint16(bp)
bq=int32(*_u16(a,uint32(c+int32(uint32(aM-aL)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+20)=uint16(bq)
aN=aE+v*18068+ax+aK
aO=B*-7678+C
aP=H*3570
aQ=aO+(n*-1396-aP)
br=int32(*_u16(a,uint32(c+int32(uint32(aN+aQ)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+6)=uint16(br)
bs=int32(*_u16(a,uint32(c+int32(uint32(aQ-aN)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+18)=uint16(bs)
aR=av*2773+(r-q)*aw
aS=aR+u*2611+q*-3818
aT=aP+n*-6581+aO
bt=int32(*_u16(a,uint32(c+int32(uint32(aS+aT)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+8)=uint16(bt)
bu=int32(*_u16(a,uint32(c+int32(uint32(aT-aS)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+16)=uint16(bu)
aU=aR+r*3150+v*-14273
aV=aI+n*-10258+aH
bv=int32(*_u16(a,uint32(c+int32(uint32(aU+aV)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+10)=uint16(bv)
bw=int32(*_u16(a,uint32(c+int32(uint32(aV-aU)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+14)=uint16(bw)
bx=int32(*_u16(a,uint32(c+int32(uint32((B-n)*11585+C)>>(uint(b)%32))&g)))
*_u16(a,uint32(f)+12)=uint16(bx)
aW=G+as
if aW!=52{i=i+32
G=aW
continue
}
break
break
}
m.G0=w+416
return
}
func Fn33653(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 int32){a:=m.M
var aZ,k,a0,i,a1,V,a2,l,a3,G,a4,s,W,X,a5,a6 int32
var a7,a8,a9,b,ba,Y,bb,c,bc,H,bd,t,Z,aa,be,ab int32
var u,bf,bg,bh,bi,bj,f,ac,ad,bk,bl,ae,bm,bn,bo,bp int32
var bq,af,br,bs,bt,bu,bv,bw,bx,d,by,bz,bA,bB,bC,bD int32
var bE,bF,bG,o,bH,bI,bJ,bK,bL,bM,p,bN,bO,bP,bQ,bR int32
var bS,I,bT,bU,ag,bV,bW,ah,bX,bY,bZ,b0,b1,b2,b3,b4 int32
var ai,b5,b6,b7,b8,aj,b9,ca,cb,e,ak,al,cc,cd,am,an int32
var ao,ce,cf,cg,ch,ci,cj,ck,j,ap,aq,cl,cm,ar,cn,co int32
var cp,cq,J,as,at,K,cr,v,cs,L,w,ct,r,au,av,cu int32
var x,aw,cv,N,y,O,ax,ay,az,z,A,cw,aA,aB,P,Q int32
var B,aC,cx,R,C,aD,cy,cz,cA,cB,cC,cD,g,aE,aF,cE int32
var cF,aG,cG,cH,cI,cJ,cK,h,aH,aI,cL,cM,aJ,aK,aL,cN int32
var cO,cP,cQ,cR,aM,aN,cS,aO,cT,aP,S,cU,T,aQ,cV,aR int32
var cW,D,E,cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9 int32
var da,db,q,dc,dd,de,df,dg,aS,dh,di,dj,dk,dl,dm,dn int32
var do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy,aT,dz,n,aU,U int32
var dA,F,aV,aW,dB,dC,dD,dE int32
var aX,aY int64
var dF,dG float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=a6,bh,bo,bT,bV,cg,cj,cp,cz,cB,cI,cP,dm,do,dq,ds
_,_,_=du,dw,dC
aZ= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(aZ))
a0=m.G0
i=a0-80
m.G0=i
Fn35503(m,l4)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
switch l2-1{case 0:goto o
case 1,3:goto p
default:}
b:m.G0=i+80
return
a:return
p:a9=m.G0
b=a9-880
m.G0=b
Fn35503(m,l4)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Y=Fn34197(m,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if Y!=0{goto q
}
r:m.G0=b+880
dy=int32(*_u16(a,uint32(l4)+4))
if 31<uint32(dy){goto b
}
aT=Fn34197(m,l1)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if aT==0{goto b
}
*_i32(a,uint32(i)+8)=aT
n=i+16
aU=8
*_u16(a,uint32(n)+4)=uint16(aU)
*_i32(a,uint32(n))=26254004
U= *_i32(a,uint32(i+aU))
if U==0{goto s
}
F=Fn35766(m,U)
a=m.M
aV=int32(*_u16(a,uint32(n)+4))
if F<=1023{goto t
}
*_i32(a,uint32(n)+8)=F
aW=aV| -32
u: *_i32(a,uint32(n)+16)=U
*_u16(a,uint32(n)+4)=uint16(aW)
*_i32(a,uint32(n)+12)=F+1
v:Fn33644(m,k,n,l4)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
dC=Fn35521(m,n)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *_i32(a,uint32(i)+8)
*_i32(a,uint32(i)+4)=dE
goto b
o:V=Fn34197(m,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if V==0{goto b
}
*_i32(a,uint32(i)+12)=V
l=i+16
a3=8
*_u16(a,uint32(l)+4)=uint16(a3)
*_i32(a,uint32(l))=26254004
G= *_i32(a,uint32(i+12))
if G==0{goto w
}
s=Fn35766(m,G)
a=m.M
W=int32(*_u16(a,uint32(l)+4))
if s<=1023{goto x
}
*_i32(a,uint32(l)+8)=s
X=W| -32
y: *_i32(a,uint32(l)+16)=G
*_u16(a,uint32(l)+4)=uint16(X)
*_i32(a,uint32(l)+12)=s+1
z:Fn33644(m,k,l,l4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=Fn35521(m,l)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(i)+12)
*_i32(a,uint32(i))=a8
goto b
w:a4=2
*_u16(a,uint32(l)+4)=uint16(a4)
goto z
x:X=W&31|s<<5
goto y
q: *_i32(a,uint32(b)+812)=Y
c=b+816
bc=8
*_u16(a,uint32(c)+4)=uint16(bc)
*_i32(a,uint32(c))=26254004
H= *_i32(a,uint32(b+812))
if H==0{goto A
}
t=Fn35766(m,H)
a=m.M
Z=int32(*_u16(a,uint32(c)+4))
if t<=1023{goto B
}
*_i32(a,uint32(c)+8)=t
aa=Z| -32
C: *_i32(a,uint32(c)+16)=H
*_u16(a,uint32(c)+4)=uint16(aa)
*_i32(a,uint32(c)+12)=t+1
D:be= *_i32(a,uint32(b)+812)
*_i32(a,uint32(b)+4)=be
ab= *_i32(a,uint32(k)+40)
if l2==2{goto E
}
u=8
F:bf= *_i32(a,uint32(ab))
bg= *_i32(a,uint32(bf)+40)
bh=m.T0[bg].(func(*base.Module,int32,int32,int32,int32)int32)(m,ab,c,u,l4)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=int32(*_u16(a,uint32(l4)+4))
if uint32(bj)<=31{goto G
}
H:dw=Fn35521(m,c)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
goto r
A:bd=2
*_u16(a,uint32(c)+4)=uint16(bd)
goto D
B:aa=Z&31|t<<5
goto C
E:u=1
goto F
G:f=b+672
ac=b+736
ad=0
*_u16(a,uint32(f)+4)=uint16(ad)
*_i32(a,uint32(f))=26254004
if ac==ad{goto I
}
bl=0
*_i32(a,uint32(f)+16)=ac
*_u16(a,uint32(f)+4)=uint16(bl)
*_i32(a,uint32(f)+12)=32
J:ae= *_i32(a,uint32(k)+40)
bm= *_i32(a,uint32(ae))
bn= *_i32(a,uint32(bm)+28)
bo=m.T0[bn].(func(*base.Module,int32,int32,float64,int32)int32)(m,ae,c,l3,f)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=int32(*_u16(a,uint32(f)+4))
if uint32(bq)<32{goto c
}
af=0
*_i32(a,uint32(b)+668)=af
br= *_i32(a,uint32(l1))
bs= *_i32(a,uint32(br)+24)
m.T0[bs].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,l1,l3,af,b+664,b+660,b+668)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(b)+668)
if 0<bu{goto c
}
bv= *_i32(a,uint32(b)+660)
if bv!=0{goto i
}
bw= *_i32(a,uint32(l1))
bx= *_i32(a,uint32(bw)+48)
d=m.T0[bx].(func(*base.Module,int32)int32)(m,l1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if d==0{goto j
}
bz=Fn15043(m,d,25885348,25866540,0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz!=0{goto e
}
bB=Fn15043(m,d,25885348,25882064,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=0{goto e
}
bD=Fn15043(m,d,25885348,25880176,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{goto e
}
bF=Fn15043(m,d,25885348,25894624,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{goto j
}
e:o=b+400
aX=0
*_i64(a,uint32(o)+8)=aX
*_i64(a,uint32(o)+16)=aX
*_i32(a,uint32(o))=25887940
bH= *_i32(a,uint32(d))
bI= *_i32(a,uint32(bH)+60)
bJ=m.T0[bI].(func(*base.Module,int32,float64,int32,int32)int32)(m,d,l3,1,o)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto k
}
dF= *_f64(a,uint32(o)+8)
if base.F64_lt(base.F64_sub(l3,dF),float64(1.58976e+10))==0{goto k
}
bL= *_i32(a,uint32(o)+16)
bM= *_i32(a,uint32(bL)+72)
if bM!=0{ag=0
goto K
}
k:p=b+80
aY=0
*_i64(a,uint32(p)+8)=aY
*_i64(a,uint32(p)+16)=aY
*_i32(a,uint32(p))=25887940
bN= *_i32(a,uint32(d))
bO= *_i32(a,uint32(bN)+56)
bP=m.T0[bO].(func(*base.Module,int32,float64,int32,int32)int32)(m,d,l3,0,p)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{I=1
goto l
}
dG= *_f64(a,uint32(p)+8)
if base.F64_lt(base.F64_sub(dG,l3),float64(1.58976e+10))==0{I=1
goto l
}
bR= *_i32(a,uint32(p)+20)
bS= *_i32(a,uint32(bR)+72)
I=base.B2i32(bS==0)
l:bT=Fn33785(m,p)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
ag=I
K:bV=Fn33785(m,o)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
aj=ag
L:b9= *_i32(a,uint32(d))
ca= *_i32(a,uint32(b9)+4)
m.T0[ca].(func(*base.Module,int32))(m,d)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if aj==0{goto i
}
e=b+336
ak=b+400
al=0
*_u16(a,uint32(e)+4)=uint16(al)
*_i32(a,uint32(e))=26254004
if ak==al{goto M
}
cd=0
*_i32(a,uint32(e)+16)=ak
*_u16(a,uint32(e)+4)=uint16(cd)
*_i32(a,uint32(e)+12)=128
N:am= *_i32(a,uint32(k)+40)
an=2
if l2==an{goto O
}
ao=16
P:ce= *_i32(a,uint32(am))
cf= *_i32(a,uint32(ce)+48)
cg=m.T0[cf].(func(*base.Module,int32,int32,int32,float64,int32)int32)(m,am,c,ao,l3,e)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci=int32(*_u16(a,uint32(e)+4))
if 32<=uint32(ci){goto Q
}
R:cB=Fn35521(m,e)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
i:cD=int32(*_u16(a,uint32(l4)+4))
if 31<uint32(cD){goto c
}
g=b+80
aE=b+400
aF=0
*_u16(a,uint32(g)+4)=uint16(aF)
*_i32(a,uint32(g))=26254004
if aE==aF{goto S
}
cF=0
*_i32(a,uint32(g)+16)=aE
*_u16(a,uint32(g)+4)=uint16(cF)
*_i32(a,uint32(g)+12)=128
T:aG= *_i32(a,uint32(k)+40)
cG= *_i32(a,uint32(aG))
cH= *_i32(a,uint32(cG)+36)
cI=m.T0[cH].(func(*base.Module,int32,int32,int32,int32)int32)(m,aG,f,u,g)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK=int32(*_u16(a,uint32(g)+4))
if 32<=uint32(cK){goto U
}
V:ds=Fn35521(m,g)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
c:du=Fn35521(m,f)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto H
I:bk=2
*_u16(a,uint32(f)+4)=uint16(bk)
goto J
j:ah=0
bX= *_i32(a,uint32(d))
bY= *_i32(a,uint32(bX)+24)
m.T0[bY].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,d,base.F64_add(l3,float64(-1.58976e+10)),ah,b+664,b+660,b+668)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(b)+660)
if b0==0{goto W
}
ai=ah
X:b5= *_i32(a,uint32(b)+668)
if b5<=0{aj=ai
goto L
}
b6= *_i32(a,uint32(d))
b7= *_i32(a,uint32(b6)+4)
m.T0[b7].(func(*base.Module,int32))(m,d)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto c
W:b1= *_i32(a,uint32(d))
b2= *_i32(a,uint32(b1)+24)
m.T0[b2].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,d,base.F64_add(l3,float64(1.58976e+10)),0,b+664,b+660,b+668)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(b)+660)
ai=base.B2i32(b4==0)
goto X
M:cc=2
*_u16(a,uint32(e)+4)=uint16(cc)
goto N
O:ao=an
goto P
Q:cj=Fn35515(m,l4,e,0)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
j=b+16
ap=b+80
aq=0
*_u16(a,uint32(j)+4)=uint16(aq)
*_i32(a,uint32(j))=26254004
if ap==aq{goto Y
}
cm=0
*_i32(a,uint32(j)+16)=ap
*_u16(a,uint32(j)+4)=uint16(cm)
*_i32(a,uint32(j)+12)=128
Z:ar= *_i32(a,uint32(k)+40)
cn= *_i32(a,uint32(ar))
co= *_i32(a,uint32(cn)+36)
cp=m.T0[co].(func(*base.Module,int32,int32,int32,int32)int32)(m,ar,f,u,j)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
J=int32(*_i16(a,uint32(e)+4))
as=1
at=int32(*_u16(a,uint32(j)+4))
if at&as!=0{aD=(J^ -1)&as
goto aa
}
K=0
cr= *_i32(a,uint32(e)+8)
if J<K{goto ab
}
v=J>>5
ac:cs= *_i32(a,uint32(j)+16)
L=base.I32_extend16_s(at)
if L&2!=0{goto ad
}
w=cs
ae:ct= *_i32(a,uint32(j)+8)
if L<0{goto af
}
r=L>>5
ag:au=0
if au<r{goto ah
}
av=au
ai:cu=m.G0
x=cu-16
m.G0=x
aw=int32(*_u16(a,uint32(e)+4))
if aw&1!=0{C=255
goto f
}
cv= *_i32(a,uint32(e)+8)
N=base.I32_extend16_s(aw)
if N<0{goto aj
}
y=N>>5
ak:if K<y{goto al
}
O=y
am:ax=y-O
if v<ax{goto an
}
ay=ax
ao:az=0
if az<=v{goto ap
}
z=az
aq:if w!=0{goto ar
}
A=0
as:cw= *_i32(a,uint32(e)+16)
if N&2!=0{goto at
}
aA=cw
au:aB=O<<1+aA
if w!=0{goto av
}
P=0
aw:Q=w+P<<1
if aB!=Q{goto ax
}
if A<0{goto ay
}
R=A
az:if z==R{goto m
}
C=int32(uint32(z-R)>>24)|1
f:m.G0=x+16
aD=base.I32_extend8_s(C)
aa:if aD==0{goto aA
}
aB:cz=Fn35521(m,j)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto R
Y:cl=2
*_u16(a,uint32(j)+4)=uint16(cl)
goto Z
ab:v=cr
goto ac
ad:w=b+22
goto ae
af:r=ct
goto ag
ah:av=r
goto ai
aj:y=cv
goto ak
al:O=K
goto am
an:ay=v
goto ao
ap:z=ay
goto aq
ar:A=av
goto as
m:C=0
goto f
at:aA=b+342
goto au
av:P=r&(r>>31)
goto aw
ax:B=0
*_i32(a,uint32(x)+12)=B
aC=Fn35747(m,aB,z,Q,A,65536,B,B,x+12)
a=m.M
if aC==B{goto m
}
C=int32(uint32(aC)>>24)|1
goto f
ay:cx=Fn35766(m,Q+P<<1)
a=m.M
R=cx
goto az
aA:Fn35503(m,l4)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto aB
S:cE=2
*_u16(a,uint32(g)+4)=uint16(cE)
goto T
U:h=b+16
aH=b+336
aI=0
*_u16(a,uint32(h)+4)=uint16(aI)
*_i32(a,uint32(h))=26254004
if aH==aI{goto aC
}
cM=0
*_i32(a,uint32(h)+16)=aH
*_u16(a,uint32(h)+4)=uint16(cM)
*_i32(a,uint32(h)+12)=32
aD:aJ= *_i32(a,uint32(k)+40)
aK= *_i32(a,uint32(k)+236)
if aK!=0{goto aE
}
aL=9844351
aF:cN= *_i32(a,uint32(aJ))
cO= *_i32(a,uint32(cN)+32)
cP=m.T0[cO].(func(*base.Module,int32,int32,int32,int32)int32)(m,aJ,f,aL,h)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=int32(*_u16(a,uint32(h)+4))
if uint32(cR)<32{goto n
}
aM=0
aN=int32(*_u16(a,uint32(h)+4))
if aN&1!=0{goto aG
}
aO=int32(*_u16(a,uint32(c)+4))
if aO&1!=0{D=aM
goto g
}
cT= *_i32(a,uint32(h)+8)
aP=base.I32_extend16_s(aN)
if aP<0{goto aH
}
S=aP>>5
aI:cU= *_i32(a,uint32(c)+8)
T=base.I32_extend16_s(aO)
if T<0{goto aJ
}
aQ=T>>5
aK:if S!=aQ{D=aM
goto g
}
cV= *_i32(a,uint32(c)+16)
if T&2!=0{goto aL
}
aR=cV
aM:cW=Fn35533(m,h,aR,S)
a=m.M
D=base.B2i32(cW!=0)
g:if(D^-1)&1==0{goto n
}
E=Fn33567(m,h)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY= *_i32(a,uint32(b)+664)
cZ= *_i32(a,uint32(b)+660)
c0= *_i32(a,uint32(E))
c1= *_i32(a,uint32(c0)+24)
m.T0[c1].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,E,base.F64_add(base.F64_add(l3,base.F64_convert_i32_s(cY)),base.F64_convert_i32_s(cZ)),1,b+12,b+8,b+668)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c3= *_i32(a,uint32(E))
c4= *_i32(a,uint32(c3)+4)
m.T0[c4].(func(*base.Module,int32))(m,E)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6= *_i32(a,uint32(b)+668)
if 0<c6{goto h
}
c7= *_i32(a,uint32(b)+664)
c8= *_i32(a,uint32(b)+12)
if c7==c8{goto aN
}
aO:db=m.G0
q=db-16
m.G0=q
Fn35503(m,l4)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd=int32(*_u16(a,uint32(c)+4))
if uint32(dd)<32{goto d
}
de=int32(*_u16(a,uint32(f)+4))
if uint32(de)<32{goto d
}
df=int32(*_u16(a,uint32(g)+4))
if uint32(df)<32{goto d
}
Fn35368(m,28248980)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
aS=Fn33643(m,k,c,f,base.B2i32(l2==2),g)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *(*int32)(unsafe.Add(a,_consts[183]))
Fn37808(m,di)
a=m.M
if aS==0{goto aP
}
*_i32(a,uint32(q)+12)=aS
Fn35513(m,l4,1,q+12,-1)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
dl= *_i32(a,uint32(q)+12)
*_i32(a,uint32(q)+8)=dl
d:m.G0=q+16
h:dq=Fn35521(m,h)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto V
aC:cL=2
*_u16(a,uint32(h)+4)=uint16(cL)
goto aD
aE:aL=aK
goto aF
n:do=Fn35515(m,l4,g,0)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto h
aG:cS=int32(*_u16(a,uint32(c)+4))
D=cS
goto g
aH:S=cT
goto aI
aJ:aQ=cU
goto aK
aL:aR=b+822
goto aM
aQ:dm=Fn35515(m,l4,g,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
goto h
aN:c9= *_i32(a,uint32(b)+660)
da= *_i32(a,uint32(b)+8)
if c9==da{goto aQ
}
goto aO
aP:Fn35503(m,l4)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
goto d
s:dA=2
*_u16(a,uint32(n)+4)=uint16(dA)
goto v
t:aW=aV&31|F<<5
goto u
}
func Fn33901(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var am,c7,d,c8,c9,ba,r,bb,bc,an,da,db,ao,dc,bd,dd int32
var de,df,be,bf,bg,dg,ap,aq,dh,bh,ar,bi,di,bj,k,dj int32
var dk,dl,dm,dn,do,dp,dq,dr,l,ds,dt,as,bk,du,dv,bl int32
var bm,dw,dx,bn,bo,dy,dz,bp,dA,dB,dC,dD,dE,dF,dG,bq int32
var dH,dI,br,bs,dJ,dK,bt,bu,dL,dM,bv,J,at,S,dN,bw int32
var dO,au,Y,e,dP,dQ,dR,dS,bx,by,K,dT,av,aw,dU,ax int32
var bz,s,bA,bB,bC,B,b,dV,bD,dW,dX,dY,Z,dZ,d0,bE int32
var d1,d2,d3,aa,t,i,c,u,bF,d4,bG,bH,d5,d6,bI,bJ int32
var d7,bK,bL,L,bM,bN,ay,bO,bP,bQ,o,bR,bS,d8,d9,ea int32
var bT,eb,ec,ed,ee,ef,az,aA,bU,bV,ab,bW,bX,eg,eh,bY int32
var bZ,aB,b0,ei,b1,ej,ek,el,b2,em,aC,ac,aD,en,b3,b4 int32
var C,aE,eo,aF,aG,ep,aH,b5,v,b6,b7,b8,D,p,b9,eq int32
var ca,aI,j,ad,cb,er,es,et,eu,ev,ew,cc,ae,ex,cd,ce int32
var aJ,aK,cf,aL,ey,aM,aN,T,cg,af,ez,eA,ch,N,O,eB int32
var aO,aP,eC,aQ,ci,w,cj,ck,cl,E,P,ag,cm,eD,eE,U int32
var eF,eG,V,cn,co,cp,eH,cq,cr,cs,ct,eI,ah,cu,cv,eJ int32
var cw,cx,F,eK,aR,aS,eL,aT,cy,x,cz,cA,cB,G,aU,cC int32
var eM,eN,eO,A,cD,eP,cE,eQ,eR,eS,eT,cF,eU,f,eV,W int32
var Q,aV,aW,eW,aX,aY,eX,aZ,cG,y,cH,cI,cJ,H,g,cK int32
var ai,eY,cL,eZ,e0,e1,aj,e2,e3,e4,e5,e6,e7,e8,R,a0 int32
var e9,a1,a2,fa,a3,cM,z,cN,cO,cP,I,h,cQ,a4,fb,cR int32
var fc,fd,fe,ak,ff,fg,fh,fi,fj,fk,fl,cS,a5,cT,X,fm int32
var fn,fo,fp,fq,cU,cV,cW,fr,fs,cX int32
var a6,a7,a8,a9 int64
var cY,cZ,c0,c1,c2,c3,c4,c5,c6,n,al,q float64
_,_,_,_,_,_,_,_,_,_,_,_=c8,dQ,d5,ek,eF,eS,e3,e7,fg,fk,fm,fo
am=0
c7=m.G0
d=c7-224
m.G0=d
*_i32(a,uint32(l2)+8)=am
c8=Fn35438(m,l2+12)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(l2)+164)= -1
ba= *_i32(a,uint32(l0)+8)
if ba&16!=0{goto F
}
au=ba
Y=am
G:if au&128!=0{goto H
}
aC=au
ac=Y
I:if aC&256!=0{goto J
}
ah=ac
cu=aC
K:if cu&64==0{A=ah
goto u
}
cv=0
eJ= *_i32(a,uint32(l1)+8)
cw=int32(*_i16(a,uint32(l1)+4))
if cw<cv{goto L
}
cx=cw>>5
M:F=cv
N:if cx<=F{A=ah
goto u
}
eK= *_i32(a,uint32(l1)+8)
aR=int32(*_i16(a,uint32(l1)+4))
if aR<0{goto O
}
aS=aR>>5
P:if uint32(aS)<=uint32(F){G=65535
goto d
}
eL= *_i32(a,uint32(l1)+16)
if aR&2!=0{goto Q
}
aT=eL
R:cy=aT+F<<1
x=int32(*_u16(a,uint32(cy)))
if x&63488!=55296{G=x
goto d
}
if x&1024==0{goto S
}
if F<=0{G=x
goto d
}
cB=int32(*_u16(a,uint32(cy-2)))
if cB&64512!=55296{G=x
goto d
}
G=x+cB<<10-56613888
d:aU=G
T:if uint32(aU)<65536{goto U
}
cC=2
V:eM= *_i32(a,uint32(l0)+16)
eN=Fn35425(m,eM,aU)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if eN!=0{F=cC+F
goto N
}
A=ah|64
u:cD= *_i32(a,uint32(l0)+8)
if cD&32!=0{goto W
}
cU=cD
cV=A
X: *_i32(a,uint32(l2)+8)=cV
if cU&1073741824==0{goto v
}
cW= *_i32(a,uint32(l2)+164)
if cW== -1{goto v
}
fr= *_i32(a,uint32(l2)+8)
cX=fr|cW
Y:m.G0=d+224
return cX
a:return 0
F:r=m.G0
bb=r+ -64
m.G0=bb
bc=int32(*_u16(a,uint32(l1)+4))
an=base.I32_extend16_s(bc)
da= *_i32(a,uint32(l0)+16)
if bc&17!=0{ao=0
goto w
}
if an&2!=0{ao=l1+6
goto w
}
db= *_i32(a,uint32(l1)+16)
ao=db
w:dc= *_i32(a,uint32(l1)+8)
if an<0{goto Z
}
bd=an>>5
aa:dd=Fn35427(m,da,ao,bd,1)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *_i32(a,uint32(l1)+8)
be=int32(*_i16(a,uint32(l1)+4))
if be<0{goto ab
}
bf=be>>5
ac:if dd!=bf{goto ad
}
bg=268435456
dg= *_i32(a,uint32(l1)+8)
ap=int32(*_i16(a,uint32(l1)+4))
if ap<0{goto ae
}
aq=ap>>5
af:if aq<=0{S=bg
goto o
}
dh= *_i32(a,uint32(l1)+16)
if ap&2!=0{goto ag
}
bh=dh
ah:ar=bh
bi=aq
ai:di=int32(*_u16(a,uint32(ar)))
if uint32(di)<128{goto aj
}
k=r+ -28
*_i32(a,uint32(k)+24)=0
a6=0
*_i64(a,uint32(k)+16)=a6
*_i64(a,uint32(k)+8)=a6
*_i64(a,uint32(k))=a6
Fn33913(m,l1,213,k,l3)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *_i32(a,uint32(l3))
if 0<dk{goto ak
}
dl= *_i32(a,uint32(k)+24)
dm= *_i32(a,uint32(k)+20)
dn= *_i32(a,uint32(k)+16)
do= *_i32(a,uint32(k)+12)
dp= *_i32(a,uint32(k)+8)
dq= *_i32(a,uint32(k))
dr= *_i32(a,uint32(k)+4)
if base.B2i32(dl|(dm|(dn|(do|(dp|(dq|dr)))))==0)==0{goto al
}
l=r+ -56
*_i32(a,uint32(l)+24)=0
a7=0
*_i64(a,uint32(l)+16)=a7
*_i64(a,uint32(l)+8)=a7
*_i64(a,uint32(l))=a7
Fn33913(m,l1,25,l,l3)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
dt= *_i32(a,uint32(l3))
if 0<dt{goto am
}
as=805306368
bk=0
du= *_i32(a,uint32(l3))
if du<=bk{goto an
}
bl=bk
ao:if bl!=0{J=as
goto j
}
bm=0
dw= *_i32(a,uint32(l3))
if dw<=bm{goto ap
}
bn=bm
aq:if bn!=0{J=as
goto j
}
bo=0
dy= *_i32(a,uint32(l3))
if dy<=bo{goto ar
}
bp=bo
as:if bp!=0{J=as
goto j
}
dA= *_i32(a,uint32(l)+24)
dB= *_i32(a,uint32(l)+20)
dC= *_i32(a,uint32(l)+16)
dD= *_i32(a,uint32(l)+12)
dE= *_i32(a,uint32(l)+8)
dF= *_i32(a,uint32(l))
dG= *_i32(a,uint32(l)+4)
if dA|(dB|(dC|(dD|(dE|(dF|dG)))))==0{goto k
}
bq=0
dH= *_i32(a,uint32(l3))
if dH<=bq{goto at
}
br=bq
au:if br!=0{goto k
}
bs=0
dJ= *_i32(a,uint32(l3))
if dJ<=bs{goto av
}
bt=bs
aw:if bt!=0{goto k
}
bu=0
dL= *_i32(a,uint32(l3))
if dL<=bu{goto ax
}
bv=bu
ay:if bv!=0{goto k
}
J=1073741824
j:at=J
x:S=at
o:m.G0=bb- -64
*_i32(a,uint32(l2)+164)=S
dN= *_i32(a,uint32(l0)+24)
if dN<S{goto az
}
bw=0
aA:dO= *_i32(a,uint32(l0)+8)
au=dO
Y=bw
goto G
Z:bd=dc
goto aa
ab:bf=df
goto ac
ad:S=1610612736
goto o
ae:aq=dg
goto af
ag:bh=l1+6
goto ah
aj:bj=bi-1
if bj!=0{ar=ar+2
bi=bj
goto ai
}
S=bg
goto o
ak:at=1610612736
goto x
al:at=536870912
goto x
am:J=1610612736
goto j
an:dv= *_i32(a,uint32(r+-36))
bl=int32(uint32(dv)>>12)&1
goto ao
ap:dx= *_i32(a,uint32(r+-44))
bn=int32(uint32(dx)>>9)&1
goto aq
ar:dz= *_i32(a,uint32(r+-44))
bp=int32(uint32(dz)>>23)&1
goto as
k:J=1342177280
goto j
at:dI= *_i32(a,uint32(r+-56))
br=int32(uint32(dI)>>8)&1
goto au
av:dK= *_i32(a,uint32(r+-56))
bt=int32(uint32(dK)>>14)&1
goto aw
ax:dM= *_i32(a,uint32(r+-56))
bv=int32(uint32(dM)>>6)&1
goto ay
az:bw=16
goto aA
H:e=d+72
a8=0
*_i64(a,uint32(e)+24)=a8
dP=0
*_u8(a,uint32(e)+20)=uint8(dP)
*_i64(a,uint32(e)+12)=4294967321
*_i64(a,uint32(e)+32)=a8
*_i64(a,uint32(e)+40)=a8
*_i64(a,uint32(e)+48)=4785074604081152
*_i32(a,uint32(e)+8)=d+124
*_i32(a,uint32(e)+4)=26253776
*_i32(a,uint32(e))=26253720
dQ=Fn35438(m,e)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS= *_i32(a,uint32(l1)+8)
bx=int32(*_i16(a,uint32(l1)+4))
if bx<0{goto aB
}
by=bx>>5
aC:if 0<by{goto aD
}
aE:L=0
bM= *_i32(a,uint32(e)+16)
bN=2
ay=base.I32_div_s(bM,bN)
if bM<bN{aB=L
goto y
}
bO=3
bP=ay&bO
bQ= *_i32(a,uint32(e)+8)
if uint32(bO)<=uint32(ay-1){goto aF
}
bU=L
bV=L
aG:ab=bQ+bV<<3
bW=bU
bX=bP
aH:eg= *_i32(a,uint32(ab+4))
eh= *_i32(a,uint32(ab))
bY=eg+bW-eh
bZ=bX-1
if bZ!=0{ab=ab+8
bW=bY
bX=bZ
goto aH
}
aB=bY
y:b0= *_i32(a,uint32(e)+44)
if b0!=0{goto aI
}
b1=L
aJ:Fn35410(m,l2+12,e)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=Fn35414(m,e)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
if 1<b1+aB{goto aK
}
b2=Y
aL:em= *_i32(a,uint32(l0)+8)
aC=em
ac=b2
goto I
aB:by=dS
goto aC
aD:K=0
aM:dT= *_i32(a,uint32(l1)+8)
av=int32(*_i16(a,uint32(l1)+4))
if av<0{goto aN
}
aw=av>>5
aO:if uint32(aw)<=uint32(K){B=65535
goto e
}
dU= *_i32(a,uint32(l1)+16)
if av&2!=0{goto aP
}
ax=dU
aQ:bz=ax+K<<1
s=int32(*_u16(a,uint32(bz)))
if s&63488!=55296{B=s
goto e
}
if s&1024==0{goto aR
}
if K<=0{B=s
goto e
}
bC=int32(*_u16(a,uint32(bz-2)))
if bC&64512!=55296{B=s
goto e
}
B=s+bC<<10-56613888
e:b=B
aS:if uint32(b)<=55295{goto aT
}
if uint32(b)<=65535{goto aU
}
if 1114111<uint32(b){Z=4756
goto p
}
dX=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[184])))
dY=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+dX<<1)+uint32(_consts[185])))
Z=b&31+dY<<2
p:dZ=int32(*_u16(a,uint32(Z<<1)+uint32(_consts[185])))
if dZ&31==9{goto aV
}
aW:if uint32(b)<65536{goto aX
}
bI=2
aY:bJ=bI+K
d7= *_i32(a,uint32(l1)+8)
bK=int32(*_i16(a,uint32(l1)+4))
if bK<0{goto aZ
}
bL=bK>>5
a0:if bJ<bL{K=bJ
goto aM
}
goto aE
aN:aw=dT
goto aO
aP:ax=l1+6
goto aQ
aR:bA=K+1
if bA==aw{B=s
goto e
}
bB=int32(*_u16(a,uint32(ax+bA<<1)))
if bB&64512!=56320{B=s
goto e
}
b=s<<10+bB-56613888
goto aS
aT:dV=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[185])))
Z=b&31+dV<<2
goto p
aU:if uint32(b)<56320{goto a1
}
bD=0
a2:dW=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+bD)+uint32(_consts[185])))
Z=b&31+dW<<2
goto p
a1:bD=640
goto a2
aV:cY=float64(-1.23456789e+08)
if uint32(b)<=55295{goto a3
}
if uint32(b)<=65535{goto a4
}
if 1114111<uint32(b){aa=4756
goto q
}
d2=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[184])))
d3=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+d2<<1)+uint32(_consts[185])))
aa=b&31+d3<<2
q:t=int32(*_u16(a,uint32(aa<<1)+uint32(_consts[185])))
i=int32(uint32(t)>>6)
if i==0{al=cY
goto r
}
if uint32(t)<=703{goto a5
}
if uint32(t)<=1343{goto a6
}
if uint32(t)<=11263{goto a7
}
if uint32(t)<=30719{goto a8
}
if uint32(t)<=49151{goto a9
}
if uint32(t)<=51455{goto ba
}
if uint32(t)<=52991{goto bb
}
if 54015<uint32(t){al=cY
goto r
}
bH=1
al=base.F64_div(base.F64_convert_i32_u(i<<(uint(bH)%32)&6|bH),base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(i-828)>>2))%32)))
r:q=al
b:d5=Fn35407(m,e,b-base.I32_trunc_sat_f64_s(q))
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
goto aW
a3:d0=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[185])))
aa=b&31+d0<<2
goto q
a4:if uint32(b)<56320{goto bc
}
bE=0
bd:d1=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+bE)+uint32(_consts[185])))
aa=b&31+d1<<2
goto q
bc:bE=640
goto bd
a5:q=base.F64_convert_i32_u(i-1)
goto b
a6:q=base.F64_convert_i32_u(i-11)
goto b
a7:q=base.F64_convert_i32_u(i-21)
goto b
a8:q=base.F64_div(base.F64_convert_i32_s(int32(uint32(i)>>4)-12),base.F64_convert_i32_u(i&15+1))
goto b
a9:cZ=base.F64_convert_i32_u(int32(uint32(i)>>5)-14)
c=i&31
if uint32(c)<2{goto be
}
c0=base.F64_mul(cZ,float64(10000))
if uint32(c)<6{n=c0
u=c-2
goto c
}
c1=base.F64_mul(c0,float64(10000))
if uint32(c)<10{n=c1
u=c-6
goto c
}
c2=base.F64_mul(c1,float64(10000))
if uint32(c)<14{n=c2
u=c-10
goto c
}
c3=base.F64_mul(c2,float64(10000))
if uint32(c)<18{n=c3
u=c-14
goto c
}
c4=base.F64_mul(c3,float64(10000))
if uint32(c)<22{n=c4
u=c-18
goto c
}
c5=base.F64_mul(c4,float64(10000))
if uint32(c)<26{n=c5
u=c-22
goto c
}
c6=base.F64_mul(c5,float64(10000))
if uint32(c)<30{n=c6
u=c-26
goto c
}
n=base.F64_mul(c6,float64(10000))
u=c-30
c:switch u-1{case 0:case 1:goto bf
case 2:goto bg
default:al=n
goto r
}
q=base.F64_mul(n,float64(10))
goto b
bf:q=base.F64_mul(n,float64(100))
goto b
bg:q=base.F64_mul(n,float64(1000))
goto b
be:n=cZ
u=c+2
goto c
ba:bF=2
d4= *_i32(a,uint32(i&3<<(uint(bF)%32))+uint32(_consts[186]))
q=base.F64_convert_i32_u(d4*(int32(uint32(i)>>(uint(bF)%32))-191))
goto b
bb:bG=1
q=base.F64_div(base.F64_convert_i32_u(i<<(uint(bG)%32)&6|bG),base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(i-804)>>2))%32)))
goto b
aX:bI=1
goto aY
aZ:bL=d7
goto a0
aF:o=bQ
bR=L
bS=L
bh:d8= *_i32(a,uint32(o+28))
d9= *_i32(a,uint32(o+20))
ea= *_i32(a,uint32(o+12))
bT=4
eb= *_i32(a,uint32(o+bT))
ec= *_i32(a,uint32(o+24))
ed= *_i32(a,uint32(o+16))
ee= *_i32(a,uint32(o))
ef= *_i32(a,uint32(o+8))
az=d8+(d9+(ea+(eb+bR)))-(ec+(ed+(ee+ef)))
aA=bS+bT
if ay&1073741820!=aA{o=o+32
bR=az
bS=aA
goto bh
}
if bP==0{aB=az
goto y
}
bU=az
bV=aA
goto aG
aI:ei= *_i32(a,uint32(b0)+4)
b1=ei
goto aJ
aK:b2=Y|128
goto aL
J:aD=0
en= *_i32(a,uint32(l1)+8)
b3=int32(*_i16(a,uint32(l1)+4))
if b3<aD{goto bi
}
b4=b3>>5
bj:if 0<b4{goto bk
}
bl:cs= -1
bm:if cs== -1{goto bn
}
ct=ac|256
bo:eI= *_i32(a,uint32(l0)+8)
ah=ct
cu=eI
goto K
bi:b4=en
goto bj
bk:C=aD
aE=aD
bp:eo= *_i32(a,uint32(l1)+8)
aF=int32(*_i16(a,uint32(l1)+4))
if aF<0{goto bq
}
aG=aF>>5
br:if uint32(aG)<=uint32(C){D=65535
goto f
}
ep= *_i32(a,uint32(l1)+16)
if aF&2!=0{goto bs
}
aH=ep
bt:b5=aH+C<<1
v=int32(*_u16(a,uint32(b5)))
if v&63488!=55296{D=v
goto f
}
if v&1024==0{goto bu
}
if C<=0{D=v
goto f
}
b8=int32(*_u16(a,uint32(b5-2)))
if b8&64512!=55296{D=v
goto f
}
D=v+b8<<10-56613888
f:p=D
bv:if aE&1==0{goto z
}
if p!=775{goto z
}
cs=C
goto bm
bq:aG=eo
goto br
bs:aH=l1+6
goto bt
bu:b6=C+1
if b6==aG{D=v
goto f
}
b7=int32(*_u16(a,uint32(aH+b6<<1)))
if b7&64512!=56320{D=v
goto f
}
p=v<<10+b7-56613888
goto bv
z:b9=Fn34501(m,p)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
if b9!=0{goto bw
}
ca=0
bx:if ca==0{goto by
}
cn=aE
bz:if uint32(p)<65536{goto bA
}
co=2
bB:cp=co+C
eH= *_i32(a,uint32(l1)+8)
cq=int32(*_i16(a,uint32(l1)+4))
if cq<0{goto bC
}
cr=cq>>5
bD:if cp<cr{C=cp
aE=cn
goto bp
}
goto bl
bw:ca=base.B2i32(b9!=230)
goto bx
by:aI=m.G0
j=aI+ -64
m.G0=j
ad=1
cb=p-105
if base.B2i32(uint32(cb)<=3)&base.B2i32(cb!=2)!=0{V=ad
goto l
}
if p==305{V=ad
goto l
}
if p==567{V=ad
goto l
}
er=Fn35583(m,p,27)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
if er!=0{V=ad
goto l
}
et=2
*_u16(a,uint32(j)+4)=uint16(et)
*_i32(a,uint32(j))=26254004
eu= *_i32(a,uint32(l0)+12)
Fn33914(m,eu,p,j)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ew= *_i32(a,uint32(j)+8)
cc=int32(*_i16(a,uint32(j)+4))
if cc<0{goto bE
}
ae=cc>>5
bF:ex= *_i32(a,uint32(j)+8)
cd=int32(*_u16(a,uint32(j)+4))
ce=base.I32_extend16_s(cd)
if ce<0{goto bG
}
aJ=ce>>5
bH:if ae<aJ{goto bI
}
aK=aJ
bJ:cf=0
if cf<=ae{goto bK
}
aL=cf
bL:ey= *_i32(a,uint32(j)+16)
if cd&2!=0{goto bM
}
aM=ey
bN:if aL<=0{O=aL
goto A
}
aN=1
T=aK
bO:cg=1
af=T-cg
ez=int32(*_u16(a,uint32(aM+af<<(uint(cg)%32))))
if ez&64512!=56320{goto bP
}
if uint32(T)<2{N=af
goto B
}
eA=int32(*_u16(a,uint32(aM+T<<1-4)))
if eA&64512==55296{goto bQ
}
ch=af
bR:N=ch
B:if aN<2{O=N
goto A
}
if 0<N{aN=aN-1
T=N
goto bO
}
O=N
A:eB= *_i32(a,uint32(j)+8)
aO=int32(*_i16(a,uint32(j)+4))
if aO<0{goto bS
}
aP=aO>>5
bT:if uint32(aP)<=uint32(O){E=65535
goto g
}
eC= *_i32(a,uint32(j)+16)
if aO&2!=0{goto bU
}
aQ=eC
bV:ci=aQ+O<<1
w=int32(*_u16(a,uint32(ci)))
if w&63488!=55296{E=w
goto g
}
if w&1024==0{goto bW
}
if O<=0{E=w
goto g
}
cl=int32(*_u16(a,uint32(ci-2)))
if cl&64512!=55296{E=w
goto g
}
E=w+cl<<10-56613888
g:P=E
bX:if p!=P{goto bY
}
bZ:U=0
m:eF=Fn35521(m,j)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
V=U
l:m.G0=j- -64
cn=V
goto bz
bE:ae=ew
goto bF
bG:aJ=ex
goto bH
bI:aK=ae
goto bJ
bK:aL=aK
goto bL
bM:aM=aI+ -58
goto bN
bP:N=af
goto B
bQ:ch=T-2
goto bR
bS:aP=eB
goto bT
bU:aQ=aI+ -58
goto bV
bW:cj=O+1
if cj==aP{E=w
goto g
}
ck=int32(*_u16(a,uint32(aQ+cj<<1)))
if ck&64512!=56320{E=w
goto g
}
P=w<<10+ck-56613888
goto bX
bY:ag=1
cm=P-105
if base.B2i32(uint32(cm)<=3)&base.B2i32(cm!=2)!=0{U=ag
goto m
}
if P==305{U=ag
goto m
}
if P==567{U=ag
goto m
}
eD=Fn35583(m,P,27)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if eD!=0{U=ag
goto m
}
goto bZ
bA:co=1
goto bB
bC:cr=eH
goto bD
bn:ct=ac
goto bo
L:cx=eJ
goto M
O:aS=eK
goto P
Q:aT=l1+6
goto R
S:cz=F+1
if cz==aS{G=x
goto d
}
cA=int32(*_u16(a,uint32(aT+cz<<1)))
if cA&64512!=56320{G=x
goto d
}
aU=x<<10+cA-56613888
goto T
U:cC=1
goto V
W: *_i32(a,uint32(d)+8)=26254004
eP=2
*_u16(a,uint32(d)+12)=uint16(eP)
cE= *(*int32)(unsafe.Add(a,_consts[187]))
eQ= *_i32(a,uint32(cE))
eR= *_i32(a,uint32(eQ)+12)
eS=m.T0[eR].(func(*base.Module,int32,int32,int32,int32)int32)(m,cE,l1,d+8,l3)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
cF=int32(*_i16(a,uint32(d)+12))
eU= *_i32(a,uint32(d)+16)
f=d+72
a9=0
*_i64(a,uint32(f)+24)=a9
eV=0
*_u8(a,uint32(f)+20)=uint8(eV)
*_i64(a,uint32(f)+12)=4294967321
*_i64(a,uint32(f)+32)=a9
*_i64(a,uint32(f)+40)=a9
*_i64(a,uint32(f)+48)=4785074604081152
*_i32(a,uint32(f)+8)=d+124
*_i32(a,uint32(f)+4)=26253776
*_i32(a,uint32(f))=26253720
if cF<0{goto b0
}
W=cF>>5
b1:if W<=0{X=A
goto n
}
Q=0
aV=am
b2:aW=d+8
eW= *_i32(a,uint32(aW)+8)
aX=int32(*_i16(a,uint32(aW)+4))
if aX<0{goto b3
}
aY=aX>>5
b4:if uint32(aY)<=uint32(Q){H=65535
goto h
}
eX= *_i32(a,uint32(aW)+16)
if aX&2!=0{goto b5
}
aZ=eX
b6:cG=aZ+Q<<1
y=int32(*_u16(a,uint32(cG)))
if y&63488!=55296{H=y
goto h
}
if y&1024==0{goto b7
}
if Q<=0{H=y
goto h
}
cJ=int32(*_u16(a,uint32(cG-2)))
if cJ&64512!=55296{H=y
goto h
}
H=y+cJ<<10-56613888
h:g=H
b8:if uint32(g)<65536{goto b9
}
cK=2
ca:ai=cK+Q
if uint32(g)<=55295{goto cb
}
if uint32(g)<=65535{goto cc
}
if 1114111<uint32(g){aj=4756
goto s
}
e0=int32(*_u16(a,uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[184])))
e1=int32(*_u16(a,uint32(int32(uint32(g)>>4)&126+e0<<1)+uint32(_consts[185])))
aj=g&31+e1<<2
s:e2=int32(*_u16(a,uint32(aj<<1)+uint32(_consts[185])))
if e2&31!=6{cS=ai
goto C
}
if aV==0{a5=ai
cT=g
goto D
}
e3=Fn35407(m,f,aV)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
e5=Fn35425(m,f,g)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if e5!=0{goto E
}
e7=Fn35407(m,f,g)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
if W<=ai{X=A
goto n
}
R=ai
cd:a0=d+8
e9= *_i32(a,uint32(a0)+8)
a1=int32(*_i16(a,uint32(a0)+4))
if a1<0{goto ce
}
a2=a1>>5
cf:if uint32(a2)<=uint32(R){I=65535
goto i
}
fa= *_i32(a,uint32(a0)+16)
if a1&2!=0{goto cg
}
a3=fa
ch:cM=a3+R<<1
z=int32(*_u16(a,uint32(cM)))
if z&63488!=55296{I=z
goto i
}
if z&1024==0{goto ci
}
if R<=0{I=z
goto i
}
cP=int32(*_u16(a,uint32(cM-2)))
if cP&64512!=55296{I=z
goto i
}
I=z+cP<<10-56613888
i:h=I
cj:if uint32(h)<65536{goto ck
}
cQ=2
cl:a4=cQ+R
if uint32(h)<=55295{goto cm
}
if uint32(h)<=65535{goto cn
}
if 1114111<uint32(h){ak=4756
goto t
}
fd=int32(*_u16(a,uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[184])))
fe=int32(*_u16(a,uint32(int32(uint32(h)>>4)&126+fd<<1)+uint32(_consts[185])))
ak=h&31+fe<<2
t:ff=int32(*_u16(a,uint32(ak<<1)+uint32(_consts[185])))
if ff&31!=6{goto co
}
fi=Fn35425(m,f,h)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if fi!=0{goto E
}
fk=Fn35407(m,f,h)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
if a4<W{R=a4
goto cd
}
X=A
n:fm=Fn35414(m,f)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
fo=Fn35521(m,d+8)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq= *_i32(a,uint32(l0)+8)
cU=fq
cV=X
goto X
b0:W=eU
goto b1
cp:X=A
goto n
b3:aY=eW
goto b4
b5:aZ=d+14
goto b6
b7:cH=Q+1
if cH==aY{H=y
goto h
}
cI=int32(*_u16(a,uint32(aZ+cH<<1)))
if cI&64512!=56320{H=y
goto h
}
g=y<<10+cI-56613888
goto b8
b9:cK=1
goto ca
D:if a5<W{Q=a5
aV=cT
goto b2
}
goto cp
C:a5=cS
cT=0
goto D
cb:eY=int32(*_u16(a,uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[185])))
aj=g&31+eY<<2
goto s
cc:if uint32(g)<56320{goto cq
}
cL=0
cr:eZ=int32(*_u16(a,uint32(int32(uint32(g)>>4)&268435454+cL)+uint32(_consts[185])))
aj=g&31+eZ<<2
goto s
cq:cL=640
goto cr
E:X=A|32
goto n
ce:a2=e9
goto cf
cg:a3=d+14
goto ch
ci:cN=R+1
if cN==a2{I=z
goto i
}
cO=int32(*_u16(a,uint32(a3+cN<<1)))
if cO&64512!=56320{I=z
goto i
}
h=z<<10+cO-56613888
goto cj
ck:cQ=1
goto cl
cm:fb=int32(*_u16(a,uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[185])))
ak=h&31+fb<<2
goto t
cn:if uint32(h)<56320{goto cs
}
cR=0
ct:fc=int32(*_u16(a,uint32(int32(uint32(h)>>4)&268435454+cR)+uint32(_consts[185])))
ak=h&31+fc<<2
goto t
cs:cR=640
goto ct
co:fg=Fn35438(m,f)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
cS=a4
goto C
v:fs= *_i32(a,uint32(l2)+8)
cX=fs
goto Y
}
func Fn34874(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var w,a3,b,a4,a5,J,a6,a7,x,K,L,a8,ah,y,ai,aj int32
var a9,ak,ba,N,f,al,bb,am,bc,an,bd,be,ao,ap,j,aq int32
var O,n,ar,c,z,as,bf,at,bg,bh,au,bi,bj,bk,A,bl int32
var P,av,g,aw,Q,bm,B,bn,bo,bp,bq,br,ax,R,S,C int32
var ay,h,e,T,k,i,o,U,az,aA,bs,aB,V,aC,aD,aE int32
var D,W,aF,aG,aH,aI,X,aJ,p,q,r,bt,aK,aL,aM,aN int32
var aO,Y,aP,Z,aa,bu,bv,bw,bx,E,s,aQ,ab,ac,by,ad int32
var aR,l,aS,t,u,aT,d,v,aU,bz,aV,bA,bB,aW,bC,bD int32
var bE,F,bF,ae,af,aX,bG,G,H,ag,aY,aZ,a0,bH,a1,bI int32
var bJ,a2,bK,I,bL,bM,bN int32
w=0
a3=m.G0
b=a3-32
m.G0=b
a4= *_i32(a,uint32(l0)+124)
if a4<=l1{N=w
goto k
}
a5=int32(*_u8(a,uint32(l0)+94))
if a5!=0{goto s
}
t:a7=int32(*_u8(a,uint32(l0)+93))
ak=a7
u:if ak&1==0{N=w
goto k
}
ba= *_i32(a,uint32(l0)+84)
N=base.B2i32(uint32(ba-5)<2)
k:f= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+24)=l1
al= -1
*_i32(a,uint32(b)+16)=al
*_i32(a,uint32(b)+12)=al
bb= *_i32(a,uint32(l0)+76)
am=int32(*_u8(a,uint32(bb+l1)))
*_u8(a,uint32(b)+28)=uint8(am)
bc= *_i32(a,uint32(l0)+112)
an=bc+am&1<<2
bd= *_i32(a,uint32(an))
*_i32(a,uint32(b))=bd
be= *_i32(a,uint32(an)+8)
*_i32(a,uint32(b)+4)=be
if l1!=0{g=l3
goto b
}
ao= *_i32(a,uint32(l0)+100)
if ao<=0{g=l3
goto b
}
ap= *_i32(a,uint32(l0)+96)
j=ao
v:if j<=0{g=l3
goto b
}
aq=1
O=j-aq
n=int32(*_u16(a,uint32(ap+O<<(uint(aq)%32))))
if n&64512!=56320{goto w
}
if j==1{c=n
z=0
goto e
}
ar=int32(*_u16(a,uint32(ap+j<<1-4)))
if ar&64512!=55296{c=n
z=O
goto e
}
c=n+ar<<10-56613888
z=j-2
e:as= *_i32(a,uint32(l0)+352)
if as!=0{goto x
}
y:if uint32(c)<=55295{goto z
}
if uint32(c)<=65535{goto A
}
if 1114111<uint32(c){A=3796
goto f
}
bj=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[188])))
bk=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+bj<<1)+uint32(_consts[189])))
A=c&31+bk<<2
f:bl=int32(*_u16(a,uint32(A<<1)+uint32(_consts[189])))
P=bl&31
B:if 22<P{goto C
}
av=P
D:switch av&255{case 0:goto E
case 1,13:goto F
default:j=z
goto v
case 7:g=l3
goto b
}
G:x= *_i32(a,uint32(l0)+132)
if x<=0{y=w
goto l
}
K=J
L=w
H:a8= *_i32(a,uint32(K))
if l1<a8{y=L
goto l
}
ah=L+1
if x!=ah{K=K+8
L=ah
goto H
}
y=x
l:ai=x-1
if y<ai{goto I
}
aj=ai
J:a9= *_i32(a,uint32(J+aj<<3)+4)
ak=a9
goto u
s:J= *_i32(a,uint32(l0)+136)
a6= *_i32(a,uint32(J))
if a6<=l1{goto G
}
goto t
I:aj=y
goto J
b:aw=int32(*_u8(a,uint32(l1+f)))
if aw!=22{goto m
}
Q= *_i32(a,uint32(l0)+240)
if Q<0{goto m
}
*_i32(a,uint32(l0)+240)=Q-1
bm= *_i32(a,uint32(l0)+244)
B=bm+Q<<4
bn= *_i32(a,uint32(B))
*_i32(a,uint32(b)+8)=bn
bo= *_i32(a,uint32(B)+8)
*_i32(a,uint32(b)+20)=bo
bp=int32(*_u16(a,uint32(B)+12))
bq= *_i32(a,uint32(B)+4)
R=bp
S=bq
K:if l2<l1{ab=R
ac=S
goto g
}
C=l2-1
if l1<C{goto L
}
ay=C
M:h=l1
e=l1
T=R
k= -1
i=S
o=1
N:if l2<=e{goto O
}
V=int32(*_u8(a,uint32(e+f)))
if V==7{goto P
}
Q:if N==0{goto R
}
switch V-2{case 0:goto S
default:case 11:p=1
q=k
r=o
goto c
}
R:p=V
q=k
r=o
c:bt=int32(*_u8(a,uint32(p)+uint32(_consts[190])))
aK=q
aL=r
aM=bt
T:aN=T&65535<<4
aO=int32(*_u8(a,uint32(aN+25990608+aM&255)))
Y=int32(uint32(aO)>>5)
if Y!=0{goto U
}
aP=1
V:if l2==e{goto W
}
Z=Y
X:if Z==0{goto Y
}
aa=int32(*_u8(a,uint32(aN)+uint32(_consts[191])))
switch Z-1{case 0:goto Z
case 1:E=e
s=i
goto d
case 2:goto aa
case 3:goto ab
default:}
base.Wasm_trap_unreachable()
for{}
E:g=0
goto b
F:g=1
goto b
w:c=n
z=O
goto e
x:bf= *_i32(a,uint32(l0)+356)
at=m.T0[as].(func(*base.Module,int32,int32)int32)(m,bf,c)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if at!=23{P=at
goto B
}
goto y
a:return
z:bh=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[189])))
A=c&31+bh<<2
goto f
A:if uint32(c)<56320{goto ac
}
au=0
ad:bi=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+au)+uint32(_consts[189])))
A=c&31+bi<<2
goto f
ac:au=640
goto ad
C:av=10
goto D
m: *_i32(a,uint32(b)+8)= -1
*_i32(a,uint32(b)+20)=0
Fn34878(m,l0,b,g,l1,l1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if aw==17{goto ae
}
ax=0
af:R=ax&255
S=l1
goto K
ae:ax=g+1
goto af
g:by= *_i32(a,uint32(l0)+12)
if l2!=by{G=l4
goto h
}
ad= *_i32(a,uint32(l0)+108)
if ad<=0{G=l4
goto h
}
aR= *_i32(a,uint32(l0)+104)
l=0
n:if ad<=l{G=l4
goto h
}
aS=1
t=l+aS
u=int32(*_u16(a,uint32(aR+l<<(uint(aS)%32))))
if u&64512!=55296{d=u
v=t
goto i
}
if ad==t{d=u
v=t
goto i
}
aT=int32(*_u16(a,uint32(aR+t<<1)))
if aT&64512!=56320{d=u
v=t
goto i
}
d=u<<10+aT-56613888
v=l+2
i:aU= *_i32(a,uint32(l0)+352)
if aU!=0{goto ag
}
ah:if uint32(d)<=55295{goto ai
}
if uint32(d)<=65535{goto aj
}
if 1114111<uint32(d){F=3796
goto j
}
bD=int32(*_u16(a,uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[188])))
bE=int32(*_u16(a,uint32(int32(uint32(d)>>4)&126+bD<<1)+uint32(_consts[189])))
F=d&31+bE<<2
j:bF=int32(*_u16(a,uint32(F<<1)+uint32(_consts[189])))
ae=bF&31
ak:if 22<ae{goto al
}
af=ae
am:aX=af&255
if 13<uint32(aX){l=v
goto n
}
if int32(base.Ui32(int32(8231))>>(uint(aX)%32))&1==0{l=v
goto n
}
bG=int32(*_u8(a,uint32(af&255)+uint32(_consts[192])))
G=bG
h:H=l2-1
if l1<H{goto an
}
ao:if l1<H{goto ap
}
a0=H
aq:bH=int32(*_u8(a,uint32(f+a0)))
a1=bH
ar:if a1&254!=20{goto o
}
bI= *_i32(a,uint32(l0)+12)
if bI<=l2{goto o
}
bJ= *_i32(a,uint32(l0)+240)
a2=bJ+1
*_i32(a,uint32(l0)+240)=a2
bK= *_i32(a,uint32(l0)+244)
I=bK+a2<<4
*_u16(a,uint32(I)+12)=uint16(ab)
bL= *_i32(a,uint32(b)+20)
*_i32(a,uint32(I)+8)=bL
*_i32(a,uint32(I)+4)=ac
bM= *_i32(a,uint32(b)+8)
*_i32(a,uint32(I))=bM
p:m.G0=b+32
return
L:ay=l1
goto M
as:ab=aQ
ac=s
goto g
O:if l1<C{goto at
}
au:bs=int32(*_u8(a,uint32(f+ay)))
aB=bs
av:if aB&254!=20{aK=k
aL=o
aM=l4
goto T
}
ab=T
ac=i
goto g
at:U=C
aw:az=int32(*_u8(a,uint32(U+f)))
if int32(1)<<(uint(az)%32)&382976==0{aB=az
goto av
}
aA=U-1
if l1<aA{U=aA
goto aw
}
goto au
P: *_i32(a,uint32(l0)+240)= -1
goto Q
S:if e<k{aI=k
X=o
goto q
}
aC=1
aD=2
aE=e+aC
if l2<=aE{goto ax
}
D=aE
ay:W=int32(*_u8(a,uint32(f+D)))
if int32(1)<<(uint(W)%32)&8195!=0{goto az
}
aF=0
aA:if aF!=0{aI=D
X=W
goto q
}
aG=1
aH=D+aG
if aH<l2{D=aH
goto ay
}
p=aD
q=l2
r=aG
goto c
q:if X==13{goto aB
}
aJ=2
aC:p=aJ
q=aI
r=X
goto c
ax:p=aD
q=l2
r=aC
goto c
az:aF=base.B2i32(uint32(W)<=13)
goto aA
aB:aJ=5
goto aC
d:aQ=aO&31
if l2!=e{h=E
e=e+1
T=aQ
k=aK
i=s
o=aL
goto N
}
goto as
U:aP=Y
goto V
W:Z=aP
goto X
Y:E=h
s=i
goto d
r:E=h
s=e
goto d
ab:Fn34878(m,l0,b,aa&255,i,h)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
E=e
s=h
goto d
aa:Fn34878(m,l0,b,aa&255,i,h)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn34878(m,l0,b,4,h,e)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto r
Z:Fn34878(m,l0,b,aa&255,i,e)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto r
ag:bz= *_i32(a,uint32(l0)+356)
aV=m.T0[aU].(func(*base.Module,int32,int32)int32)(m,bz,d)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if aV!=23{ae=aV
goto ak
}
goto ah
ai:bB=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[189])))
F=d&31+bB<<2
goto j
aj:if uint32(d)<56320{goto aD
}
aW=0
aE:bC=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454+aW)+uint32(_consts[189])))
F=d&31+bC<<2
goto j
aD:aW=640
goto aE
al:af=10
goto am
an:ag=H
aF:aY=int32(*_u8(a,uint32(ag+f)))
if int32(1)<<(uint(aY)%32)&382976==0{a1=aY
goto ar
}
aZ=ag-1
if l1<aZ{ag=aZ
goto aF
}
goto ao
ap:a0=l1
goto aq
o:Fn34878(m,l0,b,G&255,l2,l2)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto p
goto p
}
func Fn35012(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ay,c,az,aA,b,aB,aC,S,x,e,aD,d,y,T,z,U int32
var A,V,B,W,C,X,q,D,E,Y,g,h,l,o,aE,F int32
var r,s,G,Z,H,aa,ab,I,t,u,J,ac,ad,ae,K,v int32
var L,af,N,ag,ah,O,i,n,aF,f,P,aG,ai,aj,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,ak,al,aR,aS,am,aT,aU,aV int32
var an,aW,ao,aX,aY,aZ,a0,ap,aq,Q,a1,a2,a3,a4,R,a5 int32
var a6,a7,j,a8,a9,ba,ar,bb,w,as,bc,bd,be,at,bf,bg int32
var au,av,aw,bh,bi,bj,bk,bl,bm,bn,bo,ax,bp,bq,br,bs int32
var k,p,bt,bu,bv,bw,bx int32
var by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN int64
var bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX int64
_=a1
ay=m.G0
c=ay-272
m.G0=c
az= *(*int32)(unsafe.Add(a,_consts[193]))
*_i32(a,uint32(c)+267)=az
aA= *(*int32)(unsafe.Add(a,_consts[194]))
*_i32(a,uint32(c)+264)=aA
b=Fn34278(m,104)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l0)+8)=b
if b!=0{goto j
}
*_i32(a,uint32(l2))=7
b:m.G0=c+272
return
a:return
c: *_i32(a,uint32(l2))=2
goto b
j:by= *(*int64)(unsafe.Add(a,_consts[195]))
*_i64(a,uint32(c)+16)=by
aC= *(*int32)(unsafe.Add(a,_consts[196]))
*_i32(a,uint32(c)+32)=aC
bz= *(*int64)(unsafe.Add(a,_consts[197]))
*_i64(a,uint32(c)+24)=bz
bA= *(*int64)(unsafe.Add(a,_consts[198]))
*_i64(a,uint32(c)+8)=bA
S=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(c)+16)=uint8(S)
x=0
base.MemoryFill(m,b,x,int32(104))
*_i32(a,uint32(l0)+52)=x
e= *_i32(a,uint32(l1)+24)
if e==x{goto k
}
d=c+264
y=6
if(d^e)&3!=0{goto l
}
if e&3==0{goto m
}
T=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(d))=uint8(T)
if T==0{goto n
}
z=c+265
U=5
A=e+1
if A&3==0{goto o
}
V=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(z))=uint8(V)
if V==0{i=U
n=z
goto d
}
B=c+266
W=4
C=e+2
if C&3==0{goto p
}
X=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(B))=uint8(X)
if X==0{i=W
n=B
goto d
}
q=3
D=c+267
E=e+q
if E&q==0{goto q
}
Y=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(D))=uint8(Y)
if Y==0{i=q
n=D
goto d
}
g=2
h=c+268
l=e+4
o=1
e:if o==0{O=h
goto g
}
aE=int32(*_u8(a,uint32(l)))
if aE==0{goto r
}
if uint32(g)<4{t=g
u=h
J=l
goto h
}
F=g
r=h
s=l
s:G= *_i32(a,uint32(s))
Z= -2139062144
if(16843008-G|G)&Z!=Z{ac=F
ad=r
ae=s
goto t
}
*_i32(a,uint32(r))=G
H=4
aa=r+H
ab=s+H
I=F-H
if 3<uint32(I){F=I
r=aa
s=ab
goto s
}
t=I
u=aa
J=ab
h:if t==0{O=u
goto g
}
ac=t
ad=u
ae=J
t:K=ac
v=ad
L=ae
u:af=int32(*_u8(a,uint32(L)))
*_u8(a,uint32(v))=uint8(af)
if af==0{goto v
}
N=1
ag=v+N
ah=K-N
if ah!=0{K=ah
v=ag
L=L+N
goto u
}
O=ag
g:i=0
n=O
d:if i!=0{goto w
}
x:aF= *_i32(a,uint32(l1)+12)
f=aF&15
*_i32(a,uint32(b)+64)=f
P=int32(*_u8(a,uint32(d)))
switch P-106{case 0:goto y
case 1:goto z
default:}
au=int32(*_u8(a,uint32(d)+1))
if base.B2i32(P==122)&base.B2i32(au==104)==0{goto A
}
B:av=int32(*_u8(a,uint32(d)+2))
if av!=0{goto C
}
aw=0
D:if aw!=0{goto c
}
if 3<=uint32(f){goto E
}
bh=Fn35033(m,9368040,c+40,c+8,l2)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+4)=bh
if f==0{goto F
}
bn=Fn35033(m,9386269,c+40,c+8,l2)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(b)+8)=bn
ax=26225656
bp=Fn35033(m,9405689,c+40,c+8,l2)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(l0)+24)=26225656
*_i32(a,uint32(b)+12)=bp
br=int32(*(*uint16)(unsafe.Add(a,_consts[199])))
*_u16(a,uint32(b)+99)=uint16(br)
bs=int32(*(*uint8)(unsafe.Add(a,_consts[200])))
*_u8(a,uint32(b)+101)=uint8(bs)
k=b+69
if f==1{goto G
}
*_i32(a,uint32(b)+64)=2
bU= *(*int64)(unsafe.Add(a,_consts[201]))
*_i64(a,uint32(k))=bU
bV= *(*int64)(unsafe.Add(a,_consts[202]))
*_i64(a,uint32(k)+8)=bV
bW= *(*int64)(unsafe.Add(a,_consts[203]))
*_i64(a,uint32(k)+16)=bW
bX= *(*int64)(unsafe.Add(a,_consts[204]))
*_i64(a,uint32(k)+21)=bX
p=ax
f:bt= *_i32(a,uint32(p)+12)
bu=int32(*_u8(a,uint32(bt)+71))
*_u8(a,uint32(l0)+60)=uint8(bu)
bv= *_i32(a,uint32(l2))
if bv<=0{goto H
}
i:Fn35013(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto b
k:aD= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+64)=aD&15
goto c
l:t=y
u=d
J=e
goto h
m:g=y
h=d
l=e
o=1
goto e
n:i=y
n=d
goto d
o:g=U
h=z
l=A
o=1
goto e
p:g=W
h=B
l=C
o=1
goto e
q:g=q
h=D
l=E
o=1
goto e
r:i=g
n=h
goto d
v:i=K
n=v
goto d
w:base.MemoryFill(m,n,int32(0),i)
goto x
z:a0=int32(*_u8(a,uint32(d)+1))
switch a0-111{case 0,3:goto I
default:goto c
}
y:aG=int32(*_u8(a,uint32(d)+1))
switch aG-97{case 0,15:default:goto c
}
ai=int32(*_u8(a,uint32(d)+2))
if ai!=0{goto J
}
aj=0
K:if aj!=0{goto c
}
if 5<=uint32(f){goto L
}
if uint32(f)<=1{goto M
}
aJ=Fn35033(m,9371529,c+40,c+8,l2)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+8)=aJ
aL=Fn35033(m,9214889,c+40,c+8,l2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(b)+16)=aL
aN=Fn35033(m,9410186,c+40,c+8,l2)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b)+20)=aN
aP=Fn35033(m,9368040,c+40,c+8,l2)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(b)+24)=aP
ak=9423743
al=28
N:aR=Fn35033(m,ak,c+40,c+8,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(al+b))=aR
O:am=26225200
*_i32(a,uint32(l0)+24)=am
aT=int32(*(*uint16)(unsafe.Add(a,_consts[205])))
*_u16(a,uint32(b)+99)=uint16(aT)
aU=int32(*(*uint8)(unsafe.Add(a,_consts[206])))
*_u8(a,uint32(b)+101)=uint8(aU)
bB= *(*int64)(unsafe.Add(a,_consts[207]))
*_i64(a,uint32(b)+69)=bB
bC= *(*int64)(unsafe.Add(a,_consts[208]))
*_i64(a,uint32(b)+77)=bC
bD= *(*int64)(unsafe.Add(a,_consts[209]))
*_i64(a,uint32(b)+85)=bD
aV= *(*int32)(unsafe.Add(a,_consts[210]))
*_i32(a,uint32(b)+93)=aV
an=b+69
aW=Fn37997(m,an)
a=m.M
ao=aW+an
aX=0
*_u8(a,uint32(ao+1))=uint8(aX)
aY=int32(*_u8(a,uint32(b)+64))
aZ=aY+48
*_u8(a,uint32(ao))=uint8(aZ)
p=am
goto f
J:aj=base.B2i32(ai!=95)
goto K
L: *_i32(a,uint32(l2))=2
goto b
M:aH=Fn35033(m,9214889,c+40,c+8,l2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+16)=aH
if f==0{goto O
}
ak=9410186
al=20
goto N
I:ap=int32(*_u8(a,uint32(d)+2))
if ap!=0{goto P
}
aq=0
Q:if aq!=0{goto c
}
if 2<=uint32(f){goto R
}
if f!=1{goto S
}
Q=9381360
T:if S&255!=0{goto U
}
R=Fn35000(m,Q,l2)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(b)+40)=R
a6= *_i32(a,uint32(l2))
if 0<a6{goto V
}
j=b+69
if f==1{goto W
}
bI= *(*int64)(unsafe.Add(a,_consts[211]))
*_i64(a,uint32(j)+21)=bI
bJ= *(*int64)(unsafe.Add(a,_consts[212]))
*_i64(a,uint32(j)+16)=bJ
bK= *(*int64)(unsafe.Add(a,_consts[213]))
*_i64(a,uint32(j)+8)=bK
bL= *(*int64)(unsafe.Add(a,_consts[214]))
*_i64(a,uint32(j))=bL
w=R
X:as= *_i32(a,uint32(b)+64)
if as==1{goto Y
}
Z:bd=int32(*_u8(a,uint32(l0)+63))
if bd==0{goto aa
}
ab:if as==1{goto ac
}
ad:at=26225428
*_i32(a,uint32(l0)+24)=at
bf=int32(*(*uint16)(unsafe.Add(a,_consts[215])))
*_u16(a,uint32(b)+99)=uint16(bf)
bg=int32(*(*uint8)(unsafe.Add(a,_consts[216])))
*_u8(a,uint32(b)+101)=uint8(bg)
p=at
goto f
P:aq=base.B2i32(ap!=95)
goto Q
R: *_i32(a,uint32(l2))=2
goto b
S: *_i32(a,uint32(b)+64)=0
Q=9363291
goto T
U:a1=Fn35036(m,Q,l2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(l0)+8)
Fn34280(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
goto b
V:Fn35013(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
W:bE= *(*int64)(unsafe.Add(a,_consts[217]))
*_i64(a,uint32(j)+21)=bE
bF= *(*int64)(unsafe.Add(a,_consts[218]))
*_i64(a,uint32(j)+16)=bF
bG= *(*int64)(unsafe.Add(a,_consts[219]))
*_i64(a,uint32(j)+8)=bG
bH= *(*int64)(unsafe.Add(a,_consts[220]))
*_i64(a,uint32(j))=bH
a8= *_i32(a,uint32(l0)+20)
a9= *_i32(a,uint32(R)+20)
ba= *_i32(a,uint32(a9))
*_i32(a,uint32(a8))=ba
ar= *_i32(a,uint32(b)+40)
bb=int32(*_u8(a,uint32(ar)+61))
*_u8(a,uint32(l0)+61)=uint8(bb)
w=ar
goto X
Y:bc=0
*_u8(a,uint32(w)+36)=uint8(bc)
*_i64(a,uint32(w)+44)=0
goto Z
aa: *_i32(a,uint32(l0)+76)=1126769691
be=4
*_u8(a,uint32(l0)+63)=uint8(be)
goto ab
ac: *_i64(a,uint32(w)+52)=1
goto ad
A:if P!=99{goto c
}
if au&255!=110{goto c
}
goto B
C:aw=base.B2i32(av!=95)
goto D
E: *_i32(a,uint32(l2))=2
goto b
F:bj=Fn35033(m,9405689,c+40,c+8,l2)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l0)+24)=26225656
*_i32(a,uint32(b)+12)=bj
*_i32(a,uint32(b)+64)=0
bl=int32(*(*uint16)(unsafe.Add(a,_consts[199])))
*_u16(a,uint32(b)+99)=uint16(bl)
bm=int32(*(*uint8)(unsafe.Add(a,_consts[200])))
*_u8(a,uint32(b)+101)=uint8(bm)
bM= *(*int64)(unsafe.Add(a,_consts[221]))
*_i64(a,uint32(b)+69)=bM
bN= *(*int64)(unsafe.Add(a,_consts[222]))
*_i64(a,uint32(b)+77)=bN
bO= *(*int64)(unsafe.Add(a,_consts[223]))
*_i64(a,uint32(b)+85)=bO
bP= *(*int64)(unsafe.Add(a,_consts[224]))
*_i64(a,uint32(b)+90)=bP
p=26225656
goto f
G: *_i32(a,uint32(b)+64)=1
bQ= *(*int64)(unsafe.Add(a,_consts[225]))
*_i64(a,uint32(k))=bQ
bR= *(*int64)(unsafe.Add(a,_consts[226]))
*_i64(a,uint32(k)+8)=bR
bS= *(*int64)(unsafe.Add(a,_consts[227]))
*_i64(a,uint32(k)+16)=bS
bT= *(*int64)(unsafe.Add(a,_consts[228]))
*_i64(a,uint32(k)+21)=bT
p=ax
goto f
H:bw=int32(*_u8(a,uint32(l1)+8))
if bw==0{goto b
}
goto i
goto i
}
func Fn35381(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,bx,b,ah,H,by,I,bz,bA,bB,i,ai,l,aj,bC,ak int32
var al,am,an,ao,bD,j,bE,q,u,ap,aq,bF,ar,v,w,x int32
var J,as,K,at,L,au,c,av,aw,ax,bG,ay,bH,bI,bJ,y int32
var bK,az,aA,N,aB,bL,z,bM,bN,aC,r,bO,aD,aE,bP,bQ int32
var d,h,bR,aF,bS,A,O,aG,bT,aH,aI,aJ,P,aK,Q,aL int32
var aM,aN,aO,aP,B,aQ,bU,bV,bW,C,s,D,p,aR,aS,bX int32
var aT,aU,aV,aW,bY,bZ,aX,aY,aZ,a0,R,a1,S,E,b0,b1 int32
var a2,a3,a4,a5,b2,a6,b3,T,a7,a8,U,a9,V,b4,ba,b5 int32
var bb,bc,bd,be,bf,b6,bg,bh,W,X,bi,bj,bk,Y,bl,F int32
var Z,b7,aa,bm,bn,ab,bo,ac,bp,ad,bq,br,b8,t,b9,bs int32
var ae,af,k,ag,bt,ca,cb,bu,bv,bw,e,f,g,n,o int32
_,_,_=bY,b7,ca
G=0
bx=m.G0
b=bx-400
m.G0=b
ah=120
base.MemoryFill(m,b+128,G,ah)
base.MemoryFill(m,b,G,ah)
H=65535
if l2==G{n=b
o=H
goto c
}
by= *_i32(a,uint32(l2))
if 0<by{n=b
o=H
goto c
}
I=1
if 3<l0{e=l2
f=b
g=I
goto a
}
if l1==0{e=l2
f=b
g=I
goto a
}
bz=int32(*_u8(a,uint32(l1)))
if bz==0{e=l2
f=b
g=I
goto a
}
bA=Fn35373(m,l2)
a=m.M
bB=m.ExcPending
if bB!=0{goto f
}
if bA==0{n=b
o=H
goto c
}
i= -3
j:ai=b+128+i
l=int32(*_i8(a,uint32(l1+i+3)))
if l==0{goto k
}
if uint32((l-97)&255)<26{goto l
}
aj=l
m:bC=base.I32_extend8_s(aj)
*_u8(a,uint32(ai+3))=uint8(bC)
if uint32((l-65)&255)<26{goto n
}
ak=l
o: *_u8(a,uint32(i+b+3))=uint8(ak)
al=i+1
if al!=117{i=al
goto j
}
bv=l2
bw=b
p:e=bv
f=bw
g=12
a: *_i32(a,uint32(e))=g
n=f
o=65535
c:m.G0=n+400
return o
f:return 0
k:am=i+b
an=3
ao=0
*_u8(a,uint32(am+an))=uint8(ao)
*_u8(a,uint32(ai+an))=uint8(ao)
bD=int32(*_u8(a,uint32(b)))
if bD==60{goto q
}
r= *(*int32)(unsafe.Add(a,_consts[229]))
bO= *_i32(a,uint32(r)+12)
aD=r+bO
aE= *_i32(a,uint32(aD))
if aE==0{ae=l0
af=l2
k=b
ag=r
goto g
}
if l0&-3!=0{ae=l0
af=l2
k=b
ag=r
goto g
}
bP=l0
bQ=l2
d=b
h=aD+4
bR=r
aF=aE
r:bS=int32(*_u8(a,uint32(h)+8))
switch bS{case 0:goto s
case 1:goto t
default:}
b:b9=int32(*_u16(a,uint32(h)+10))
bs=aF-1
if bs!=0{h=h+b9
aF=bs
goto r
}
ae=bP
af=bQ
k=d
ag=bR
g: *_i32(a,uint32(k)+336)=k+128
*_i32(a,uint32(k)+340)=65535
bt=0
ca=Fn35382(m,ag,bt,1114112,bt,k+336,ae)
a=m.M
cb=m.ExcPending
if cb!=0{goto f
}
bu= *_i32(a,uint32(k)+340)
if bu!=65535{n=k
o=bu
goto c
}
bv=af
bw=k
goto p
l:aj=l-32
goto m
n:ak=l|32
goto o
q:j=12
if l0!=2{e=l2
f=b
g=j
goto a
}
bE=int32(*_u8(a,uint32(am+2)))
if bE!=62{e=l2
f=b
g=j
goto a
}
q=i+2
if 3<=uint32(q){goto u
}
if i!=0{e=l2
f=b
g=j
goto a
}
bF=int32(*_u8(a,uint32(b)+2))
ar=bF
v=2
v:if ar&255!=45{e=l2
f=b
g=j
goto a
}
if 7<uint32(i-v){e=l2
f=b
g=j
goto a
}
w=0
*_u8(a,uint32(v+b))=uint8(w)
x=v+1
if uint32(x)<uint32(q){goto w
}
c=w
x:if c<64976{goto h
}
av=30
if uint32(c)<65008{N=av
goto i
}
if 1114111<uint32(c){goto h
}
aw=65534
if c&aw==aw{N=av
goto i
}
h:if c&-1024==55296{goto y
}
ax=32
z:if uint32(c)<=55295{goto A
}
if uint32(c)<=65535{goto B
}
if 1114111<uint32(c){y=4756
goto e
}
bI=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[184])))
bJ=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+bI<<1)+uint32(_consts[185])))
y=c&31+bJ<<2
e:bK=int32(*_u16(a,uint32(y<<1)+uint32(_consts[185])))
az=bK&31
if az==18{goto C
}
aA=az
D:N=aA
i:if uint32(x)<uint32(q){goto E
}
aB=x
F:bL=0
*_u8(a,uint32(b+aB))=uint8(bL)
z=w
G:bM= *_i32(a,uint32(z)+uint32(_consts[230]))
bN=Fn37990(m,b|1,bM)
a=m.M
if bN==0{goto H
}
aC=z+4
if aC!=132{z=aC
goto G
}
e=l2
f=b
g=j
goto a
u:u=i+1
I:ap=u-1
aq=int32(*_u8(a,uint32(u+b)))
if aq==45{goto J
}
if 2<uint32(u){u=ap
goto I
}
J:ar=aq
v=ap+1
goto v
w:J=x
as=w
K:K=int32(*_i8(a,uint32(J+b)))
if 10<=uint32((K-48)&255){goto L
}
at= -48
M:L=as<<4+at+K
if 1114111<L{e=l2
f=b
g=j
goto a
}
au=J+1
if uint32(au)<uint32(q){J=au
as=L
goto K
}
c=L
goto x
L:if 5<uint32((K-97)&255){e=l2
f=b
g=j
goto a
}
at= -87
goto M
y:ax=31
goto z
A:bG=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[185])))
y=c&31+bG<<2
goto e
B:if uint32(c)<56320{goto N
}
ay=0
O:bH=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+ay)+uint32(_consts[185])))
y=c&31+bH<<2
goto e
N:ay=640
goto O
C:aA=ax
goto D
E:aB=q
goto F
H:if N&255<<2!=z{e=l2
f=b
g=j
goto a
}
n=b
o=c
goto c
d:if t!=65535{n=d
o=t
goto c
}
goto b
t:C=h+12
s=int32(*_u8(a,uint32(h)+9))
D=C+s<<1
p=d+128
P:aR=int32(*_u8(a,uint32(D)))
if aR==0{goto Q
}
aS=1
bX=int32(*_u8(a,uint32(p)))
if bX==aR{D=D+aS
p=p+aS
goto P
}
t=65535
goto d
s:A=0
R:O=d+128+A
aG=int32(*_u8(a,uint32(A+h+12)))
if aG==0{goto S
}
bT=int32(*_u8(a,uint32(O)))
if aG==bT{A=A+1
goto R
}
goto b
S:aH=int32(*_u8(a,uint32(h)+9))
if aH==0{goto T
}
aI=1
aJ=0
P=O
aK=(aH-aI)&65535+aI
U:Q=int32(*_i8(a,uint32(P)))
if 10<=uint32((Q-48)&255){goto V
}
aL= -48
W:aM=1
aN=P+aM
aO=Q+aL|aJ<<4
aP=aK-aM
if aP!=0{aJ=aO
P=aN
aK=aP
goto U
}
B=aO
aQ=aN
X:bU=int32(*_u8(a,uint32(aQ)))
if bU!=0{goto b
}
bV= *_i32(a,uint32(h))
if uint32(B)<uint32(bV){goto b
}
bW= *_i32(a,uint32(h)+4)
if uint32(bW)<uint32(B){goto b
}
t=B
goto d
T:B=0
aQ=O
goto X
V:if 5<uint32((Q-65)&255){goto b
}
aL= -55
goto W
Q:aT= *_i32(a,uint32(h)+4)
aU= *_i32(a,uint32(h))
aV=0
aW=d+336
bY=Fn35379(m,C,s,D+1,aV,d+320,d+288,d+256,aW,64)
a=m.M
bZ=Fn37990(m,p,aW)
a=m.M
if bZ==aV{t=aU
goto d
}
aX=1
aY=aU+aX
if aT+aX<=aY{goto b
}
aZ=1
a0=s-aZ
R=a0&65535
a1=R<<(uint(aZ)%32)
S=d+320+a1
E=aY
Y:b0=int32(*_u16(a,uint32(C+a1)))
b1=int32(*_u16(a,uint32(S)))
a2=b1+1
if uint32(b0)<=uint32(a2&65535){goto Z
}
bb=R
bc=S
bd=a2
aa: *_u16(a,uint32(bc))=uint16(bd)
be=d+256+bb<<2
bf= *_i32(a,uint32(be))
b6=Fn37997(m,bf)
a=m.M
*_i32(a,uint32(be))=b6+bf+1
if s!=0{goto ab
}
br=p
ac:b8=int32(*_u8(a,uint32(br)))
if b8==0{t=E
goto d
}
ad:if base.B2i32(E==aT)==0{E=E+1
goto Y
}
goto b
Z:a3=a0
a4=R
a5=S
ae:b2=0
*_u16(a,uint32(a5))=uint16(b2)
a6=a4<<2
b3= *_i32(a,uint32(d+288+a6))
*_i32(a,uint32(a6+(d+256)))=b3
T=1
a7=a3-T
a8=65535
U=a7&a8
a9=U<<(uint(T)%32)
V=a9+(d+320)
b4=int32(*_u16(a,uint32(V)))
ba=b4+T
b5=int32(*_u16(a,uint32(a9+C)))
if uint32(b5)<=uint32(ba&a8){a3=a7
a4=U
a5=V
goto ae
}
bb=U
bc=V
bd=ba
goto aa
ab:bg=0
bh=bg
W=p
X=bg
af:bi= *_i32(a,uint32(d+256+bh<<2))
bj=int32(*_u8(a,uint32(bi)))
if bj!=0{goto ag
}
ac=W
bp=X
ah:ad=bp+1
bq=ad&65535
if uint32(bq)<uint32(s){bh=bq
W=ac
X=ad
goto af
}
if 98<uint32(ad&65535){goto ad
}
br=ac
goto ac
ag:bk=bi
Y=W
bl=X
F=bj
ai:Z=int32(*_u8(a,uint32(Y)))
b7=base.B2i32(Z==F&255)
if Z==F&255{goto aj
}
aa=99
ak:bm=1
bn=Y+bm
if Z==F&255{goto al
}
ab=9844351
am:bo=int32(*_u8(a,uint32(ab)))
if bo!=0{bk=ab
Y=bn
bl=aa
F=bo
goto ai
}
ac=bn
bp=aa
goto ah
aj:aa=bl
goto ak
al:ab=bk+bm
goto am
}
func Fn36917(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var cE,b,bO,cF,c,cG,bP,u,bF,v,cH,bG,w,bQ,bH,cI int32
var cJ,bR,cK,cL,bS,cM,bT,bU,cN,cO,cP,cQ,cR,cS,cT,cU int32
var cV,cW,cX,cY,cZ,c0,c1,c2,bV,c3,d,c4,bW,bX,x,bI int32
var y,c5,bJ,z,bY,bK,c6,c7,bZ,c8,c9,b0,da,b1,b2,db int32
var dc,dd,de,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr int32
var ds,b3,dt,du,b4,dv,dw,b5,dx,dy,b6,A,dz,f,dA,dB int32
var dC,dD,dE,dF,dG,b7,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ int32
var dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,b8,d5 int32
var e,d6,b9,B,bL,C,d7,bM,D,ca,bN,d8,d9,cb,ea,eb int32
var cc,ec,cd,ce,ed,ee,ef,eg,eh,ei,ej,ek,el,em,en,eo int32
var ep,eq,er,es,cf,cg,et,eu,ch,ev,ew,ci,ex,ey,ez,eA int32
var cj,E,F,G,eB,H,I,g,eC,J,K,eD,L,N,eE,O int32
var P,Q,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS int32
var eT,eU,R,S,T,eV,U,V,h,eW,W,X,eX,Y,Z,eY int32
var aa,ab,ac,eZ,e0,e1,e2,e3,e4,e5,e6,e7,e8,e9,fa,fb int32
var fc,fd,fe,ad,ae,af,ff,ag,ah,i,fg,ai,aj,fh,ak,al int32
var fi,am,an,ao,fj,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft,fu int32
var fv,fw,fx,fy,ap,aq,ar,fz,as,at,j,fA,au,av,fB,aw int32
var ax,fC,ay,az,aA,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM,fN int32
var fO,fP,fQ,fR,fS,aB,aC,aD,fT,aE,aF,k,fU,aG,aH,fV int32
var aI,aJ,fW,aK,aL,aM,fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6 int32
var f7,f8,f9,ga,gb,gc,aN,aO,aP,gd,aQ,aR,l,ge,aS,aT int32
var gf,aU,aV,gg,aW,aX,aY,gh,gi,gj,gk,gl,gm,gn,gp,gq int32
var gr,gs,gt,gu,gv,gw,gx,aZ,a0,a1,gy,a2,a3,n,gz,a4 int32
var a5,gA,a6,a7,gB,a8,a9,ba,gC,gD,gE,gF,gG,gH,gI,gJ int32
var gK,gL,gM,gN,gO,gP,gQ,gR,bb,bc,bd,gS,be,bf,o,gT int32
var bg,bh,gU,bi,bj,gV,bk,bl,bm,gW,gX,gY,gZ,g0,g1,g2 int32
var g3,g4,g5,g6,g7,g8,g9,ha,hb,bn,bo,bp,hc,bq,br,p int32
var hd,bs,bt,he,bu,bv,hf,bw,bx,by,hg,hh,hi,hj,hk,hl int32
var hm,hn,ho,hp,hq,hr,hs,ht,hu,hv,hw,hx,hy,hz,bz,r int32
var bA,hA,bB,s,q,hB,bC,hC,bD,hD,bE,t,hE,hF,hG,hH int32
var hI,hJ,hK,hL,hM,hN,hO,hP,hQ,hR,hS,hT int32
var hU,hV,hW,hX,hY,hZ,h0,h1,h2,h3,h4,h5,h6,h7,h8,h9 int64
var ia,ib,ic,id,ie,ig,ih,ii,ij,ik,il,im,in,io,ip,iq int64
var ir,is,it,iu,iv,iw,ix,iy,iz,iA,iB,iC,iD,iE,iF,iG int64
var iH,iI,iJ,ck,cl,iK,iL,cm,cn,iM,iN,co,cp,iO,iP,cq int64
var cr,iQ,iR,cs,ct,iS,iT,cu,cv,iU,iV,cw,cx,iW,iX,cy int64
var cz,iY,iZ,cA,cB,i0,i1,cC,cD int64
cE=m.G0
b=cE-752
m.G0=b
bO=b+512
cF=m.G0
c=cF-176
m.G0=c
cG= *_i32(a,uint32(l3+16))
*_i32(a,uint32(c))=cG
hU= *_i64(a,uint32(l3+20))
*_i64(a,uint32(c)+4)=hU
bP= *_i32(a,uint32(l3+28))
*_i32(a,uint32(c)+12)=bP
u=c
bF=bP
v=4
for{if v&3!=0{bS=bF
}else{cH=int32(*_u8(a,uint32(int32(uint32(v)>>2))+uint32(_consts[231])))
bG=24
w=base.I32_rotl(bF,bG)
bQ=8
bH=255
cI=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(bQ)%32))&bH)+uint32(_consts[232])))
cJ=int32(*_u8(a,uint32(w&bH)+uint32(_consts[232])))
bR=16
cK=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(bR)%32))&bH)+uint32(_consts[232])))
cL=int32(*_u8(a,uint32(int32(uint32(w)>>(uint(bG)%32)))+uint32(_consts[232])))
bS=cH^(cI<<(uint(bQ)%32)|cJ|cK<<(uint(bR)%32)|cL<<(uint(bG)%32))
}
cM= *_i32(a,uint32(u))
bT=bS^cM
*_i32(a,uint32(u+16))=bT
bU=v+1
if bU!=44{u=u+4
bF=bT
v=bU
continue
}
break
break
}
cN= *_i32(a,uint32(c))
*_i32(a,uint32(bO))=cN
hV= *_i64(a,uint32(c)+4)
*_i64(a,uint32(b+516))=hV
hW= *_i64(a,uint32(c)+12)
*_i64(a,uint32(b+524))=hW
hX= *_i64(a,uint32(c)+20)
*_i64(a,uint32(b+532))=hX
hY= *_i64(a,uint32(c)+28)
*_i64(a,uint32(b+540))=hY
hZ= *_i64(a,uint32(c)+36)
*_i64(a,uint32(b+548))=hZ
h0= *_i64(a,uint32(c)+44)
*_i64(a,uint32(b+556))=h0
h1= *_i64(a,uint32(c)+52)
*_i64(a,uint32(b+564))=h1
cO= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b+572))=cO
cP= *_i32(a,uint32(c)+64)
*_i32(a,uint32(bO- -64))=cP
h2= *_i64(a,uint32(c)+68)
*_i64(a,uint32(b+580))=h2
h3= *_i64(a,uint32(c)+76)
*_i64(a,uint32(b+588))=h3
h4= *_i64(a,uint32(c)+84)
*_i64(a,uint32(b+596))=h4
h5= *_i64(a,uint32(c)+92)
*_i64(a,uint32(b+604))=h5
h6= *_i64(a,uint32(c)+100)
*_i64(a,uint32(b+612))=h6
h7= *_i64(a,uint32(c)+108)
*_i64(a,uint32(b+620))=h7
h8= *_i64(a,uint32(c)+116)
*_i64(a,uint32(b+628))=h8
cQ= *_i32(a,uint32(c)+124)
*_i32(a,uint32(b+636))=cQ
cR= *_i32(a,uint32(c)+128)
*_i32(a,uint32(b+640))=cR
cS= *_i32(a,uint32(c)+132)
*_i32(a,uint32(b+644))=cS
cT= *_i32(a,uint32(c)+136)
*_i32(a,uint32(b+648))=cT
cU= *_i32(a,uint32(c)+140)
*_i32(a,uint32(b+652))=cU
cV= *_i32(a,uint32(c)+144)
*_i32(a,uint32(b+656))=cV
cW= *_i32(a,uint32(c)+148)
*_i32(a,uint32(b+660))=cW
cX= *_i32(a,uint32(c)+152)
*_i32(a,uint32(b+664))=cX
cY= *_i32(a,uint32(c)+156)
*_i32(a,uint32(b+668))=cY
cZ= *_i32(a,uint32(c)+160)
*_i32(a,uint32(b+672))=cZ
c0= *_i32(a,uint32(c)+164)
*_i32(a,uint32(b+676))=c0
c1= *_i32(a,uint32(c)+168)
*_i32(a,uint32(b+680))=c1
c2= *_i32(a,uint32(c)+172)
*_i32(a,uint32(b+684))=c2
m.G0=c+176
bV=b+336
c3=m.G0
d=c3-176
m.G0=d
c4= *_i32(a,uint32(l3))
*_i32(a,uint32(d))=c4
bW=4
h9= *_i64(a,uint32(l3+bW))
*_i64(a,uint32(d)+4)=h9
bX= *_i32(a,uint32(l3+12))
*_i32(a,uint32(d)+12)=bX
x=d
bI=bX
y=bW
for{if y&3!=0{b0=bI
}else{c5=int32(*_u8(a,uint32(int32(uint32(y)>>2))+uint32(_consts[231])))
bJ=24
z=base.I32_rotl(bI,bJ)
bY=8
bK=255
c6=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(bY)%32))&bK)+uint32(_consts[232])))
c7=int32(*_u8(a,uint32(z&bK)+uint32(_consts[232])))
bZ=16
c8=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(bZ)%32))&bK)+uint32(_consts[232])))
c9=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(bJ)%32)))+uint32(_consts[232])))
b0=c5^(c6<<(uint(bY)%32)|c7|c8<<(uint(bZ)%32)|c9<<(uint(bJ)%32))
}
da= *_i32(a,uint32(x))
b1=b0^da
*_i32(a,uint32(x+16))=b1
b2=y+1
if b2!=44{x=x+4
bI=b1
y=b2
continue
}
break
break
}
db= *_i32(a,uint32(d))
*_i32(a,uint32(bV))=db
ia= *_i64(a,uint32(d)+4)
*_i64(a,uint32(b+340))=ia
ib= *_i64(a,uint32(d)+12)
*_i64(a,uint32(b+348))=ib
ic= *_i64(a,uint32(d)+20)
*_i64(a,uint32(b+356))=ic
id= *_i64(a,uint32(d)+28)
*_i64(a,uint32(b+364))=id
ie= *_i64(a,uint32(d)+36)
*_i64(a,uint32(b+372))=ie
ig= *_i64(a,uint32(d)+44)
*_i64(a,uint32(b+380))=ig
ih= *_i64(a,uint32(d)+52)
*_i64(a,uint32(b+388))=ih
dc= *_i32(a,uint32(d)+60)
*_i32(a,uint32(b+396))=dc
dd= *_i32(a,uint32(d)+64)
*_i32(a,uint32(bV- -64))=dd
ii= *_i64(a,uint32(d)+68)
*_i64(a,uint32(b+404))=ii
ij= *_i64(a,uint32(d)+76)
*_i64(a,uint32(b+412))=ij
ik= *_i64(a,uint32(d)+84)
*_i64(a,uint32(b+420))=ik
il= *_i64(a,uint32(d)+92)
*_i64(a,uint32(b+428))=il
im= *_i64(a,uint32(d)+100)
*_i64(a,uint32(b+436))=im
in= *_i64(a,uint32(d)+108)
*_i64(a,uint32(b+444))=in
io= *_i64(a,uint32(d)+116)
*_i64(a,uint32(b+452))=io
de= *_i32(a,uint32(d)+124)
*_i32(a,uint32(b+460))=de
df= *_i32(a,uint32(d)+128)
*_i32(a,uint32(b+464))=df
dg= *_i32(a,uint32(d)+132)
*_i32(a,uint32(b+468))=dg
dh= *_i32(a,uint32(d)+136)
*_i32(a,uint32(b+472))=dh
di= *_i32(a,uint32(d)+140)
*_i32(a,uint32(b+476))=di
dj= *_i32(a,uint32(d)+144)
*_i32(a,uint32(b+480))=dj
dk= *_i32(a,uint32(d)+148)
*_i32(a,uint32(b+484))=dk
dl= *_i32(a,uint32(d)+152)
*_i32(a,uint32(b+488))=dl
dm= *_i32(a,uint32(d)+156)
*_i32(a,uint32(b+492))=dm
dn= *_i32(a,uint32(d)+160)
*_i32(a,uint32(b+496))=dn
do= *_i32(a,uint32(d)+164)
*_i32(a,uint32(b+500))=do
dp= *_i32(a,uint32(d)+168)
*_i32(a,uint32(b+504))=dp
dq= *_i32(a,uint32(d)+172)
*_i32(a,uint32(b+508))=dq
m.G0=d+176
dr= *_i32(a,uint32(b)+592)
ds= *_i32(a,uint32(b)+416)
b3=dr^ds
*_i32(a,uint32(b)+320)=b3
dt= *_i32(a,uint32(b)+596)
du= *_i32(a,uint32(b)+420)
b4=dt^du
*_i32(a,uint32(b)+324)=b4
dv= *_i32(a,uint32(b)+600)
dw= *_i32(a,uint32(b)+424)
b5=dv^dw
*_i32(a,uint32(b)+328)=b5
dx= *_i32(a,uint32(b)+604)
dy= *_i32(a,uint32(b)+428)
b6=dx^dy
*_i32(a,uint32(b)+332)=b6
A=b3|b4|b5|b6
if int32(uint32(A)>>24)|(A|(int32(uint32(A)>>16)|int32(uint32(A)>>8)))&255==0{dz=int32(*_u8(a,uint32(l3)))
f=90
dA=dz^f
*_u8(a,uint32(b)+320)=uint8(dA)
dB=int32(*_u8(a,uint32(l3+1)))
dC=dB^f
*_u8(a,uint32(b)+321)=uint8(dC)
dD=int32(*_u8(a,uint32(l3+2)))
dE=dD^f
*_u8(a,uint32(b)+322)=uint8(dE)
dF=int32(*_u8(a,uint32(l3+3)))
dG=dF^f
*_u8(a,uint32(b)+323)=uint8(dG)
b7=4
dH=int32(*_u8(a,uint32(l3+b7)))
dI=dH^f
*_u8(a,uint32(b)+324)=uint8(dI)
dJ=int32(*_u8(a,uint32(l3+5)))
dK=dJ^f
*_u8(a,uint32(b)+325)=uint8(dK)
dL=int32(*_u8(a,uint32(l3+6)))
dM=dL^f
*_u8(a,uint32(b)+326)=uint8(dM)
dN=int32(*_u8(a,uint32(l3+7)))
dO=dN^f
*_u8(a,uint32(b)+327)=uint8(dO)
dP=int32(*_u8(a,uint32(l3+8)))
dQ=dP^f
*_u8(a,uint32(b)+328)=uint8(dQ)
dR=int32(*_u8(a,uint32(l3+9)))
dS=dR^f
*_u8(a,uint32(b)+329)=uint8(dS)
dT=int32(*_u8(a,uint32(l3+10)))
dU=dT^f
*_u8(a,uint32(b)+330)=uint8(dU)
dV=int32(*_u8(a,uint32(l3+11)))
dW=dV^f
*_u8(a,uint32(b)+331)=uint8(dW)
dX=int32(*_u8(a,uint32(l3+12)))
dY=dX^f
*_u8(a,uint32(b)+332)=uint8(dY)
dZ=int32(*_u8(a,uint32(l3+13)))
d0=dZ^f
*_u8(a,uint32(b)+333)=uint8(d0)
d1=int32(*_u8(a,uint32(l3+14)))
d2=d1^f
*_u8(a,uint32(b)+334)=uint8(d2)
d3=int32(*_u8(a,uint32(l3+15)))
d4=d3^f
*_u8(a,uint32(b)+335)=uint8(d4)
b8=b+336
d5=m.G0
e=d5-176
m.G0=e
d6= *_i32(a,uint32(b+320))
*_i32(a,uint32(e))=d6
ip= *_i64(a,uint32(b+324))
*_i64(a,uint32(e)+4)=ip
b9= *_i32(a,uint32(b+332))
*_i32(a,uint32(e)+12)=b9
B=e
bL=b9
C=b7
for{if C&3!=0{cc=bL
}else{d7=int32(*_u8(a,uint32(int32(uint32(C)>>2))+uint32(_consts[231])))
bM=24
D=base.I32_rotl(bL,bM)
ca=8
bN=255
d8=int32(*_u8(a,uint32(int32(uint32(D)>>(uint(ca)%32))&bN)+uint32(_consts[232])))
d9=int32(*_u8(a,uint32(D&bN)+uint32(_consts[232])))
cb=16
ea=int32(*_u8(a,uint32(int32(uint32(D)>>(uint(cb)%32))&bN)+uint32(_consts[232])))
eb=int32(*_u8(a,uint32(int32(uint32(D)>>(uint(bM)%32)))+uint32(_consts[232])))
cc=d7^(d8<<(uint(ca)%32)|d9|ea<<(uint(cb)%32)|eb<<(uint(bM)%32))
}
ec= *_i32(a,uint32(B))
cd=cc^ec
*_i32(a,uint32(B+16))=cd
ce=C+1
if ce!=44{B=B+4
bL=cd
C=ce
continue
}
break
break
}
ed= *_i32(a,uint32(e))
*_i32(a,uint32(b8))=ed
iq= *_i64(a,uint32(e)+4)
*_i64(a,uint32(b+340))=iq
ir= *_i64(a,uint32(e)+12)
*_i64(a,uint32(b+348))=ir
is= *_i64(a,uint32(e)+20)
*_i64(a,uint32(b+356))=is
it= *_i64(a,uint32(e)+28)
*_i64(a,uint32(b+364))=it
iu= *_i64(a,uint32(e)+36)
*_i64(a,uint32(b+372))=iu
iv= *_i64(a,uint32(e)+44)
*_i64(a,uint32(b+380))=iv
iw= *_i64(a,uint32(e)+52)
*_i64(a,uint32(b+388))=iw
ee= *_i32(a,uint32(e)+60)
*_i32(a,uint32(b+396))=ee
ef= *_i32(a,uint32(e)+64)
*_i32(a,uint32(b8- -64))=ef
ix= *_i64(a,uint32(e)+68)
*_i64(a,uint32(b+404))=ix
iy= *_i64(a,uint32(e)+76)
*_i64(a,uint32(b+412))=iy
iz= *_i64(a,uint32(e)+84)
*_i64(a,uint32(b+420))=iz
iA= *_i64(a,uint32(e)+92)
*_i64(a,uint32(b+428))=iA
iB= *_i64(a,uint32(e)+100)
*_i64(a,uint32(b+436))=iB
iC= *_i64(a,uint32(e)+108)
*_i64(a,uint32(b+444))=iC
iD= *_i64(a,uint32(e)+116)
*_i64(a,uint32(b+452))=iD
eg= *_i32(a,uint32(e)+124)
*_i32(a,uint32(b+460))=eg
eh= *_i32(a,uint32(e)+128)
*_i32(a,uint32(b+464))=eh
ei= *_i32(a,uint32(e)+132)
*_i32(a,uint32(b+468))=ei
ej= *_i32(a,uint32(e)+136)
*_i32(a,uint32(b+472))=ej
ek= *_i32(a,uint32(e)+140)
*_i32(a,uint32(b+476))=ek
el= *_i32(a,uint32(e)+144)
*_i32(a,uint32(b+480))=el
em= *_i32(a,uint32(e)+148)
*_i32(a,uint32(b+484))=em
en= *_i32(a,uint32(e)+152)
*_i32(a,uint32(b+488))=en
eo= *_i32(a,uint32(e)+156)
*_i32(a,uint32(b+492))=eo
ep= *_i32(a,uint32(e)+160)
*_i32(a,uint32(b+496))=ep
eq= *_i32(a,uint32(e)+164)
*_i32(a,uint32(b+500))=eq
er= *_i32(a,uint32(e)+168)
*_i32(a,uint32(b+504))=er
es= *_i32(a,uint32(e)+172)
*_i32(a,uint32(b+508))=es
m.G0=e+176
}else{}
cf=b+416
iE= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(l0)+8)=iE
iF= *_i64(a,uint32(l2))
*_i64(a,uint32(l0))=iF
Fn36918(m,b+736,l2,b+512)
a=m.M
cg= *_i32(a,uint32(b)+740)
et= *_i32(a,uint32(l1+4))
eu= *_i32(a,uint32(b)+340)
*_i32(a,uint32(b)+724)=cg^(et^eu)
ch= *_i32(a,uint32(b)+736)
ev= *_i32(a,uint32(l1))
ew= *_i32(a,uint32(b)+336)
*_i32(a,uint32(b)+720)=ch^(ev^ew)
ci= *_i32(a,uint32(b)+748)
ex= *_i32(a,uint32(l1+12))
ey= *_i32(a,uint32(b)+348)
*_i32(a,uint32(b)+732)=ci^(ex^ey)
ez= *_i32(a,uint32(l1+8))
eA= *_i32(a,uint32(b)+344)
cj= *_i32(a,uint32(b)+744)
*_i32(a,uint32(b)+728)=ez^eA^cj
iG= *_i64(a,uint32(b)+720)
*_i64(a,uint32(b)+304)=iG
iH= *_i64(a,uint32(b)+728)
*_i64(a,uint32(b)+312)=iH
iI= *_i64(a,uint32(b)+360)
*_i64(a,uint32(b)+296)=iI
iJ= *_i64(a,uint32(b)+352)
*_i64(a,uint32(b)+288)=iJ
E=b+704
F=b+304
G=b+288
eB= *_i32(a,uint32(G))
H= *_i32(a,uint32(F)+12)
I=22
g=1020
eC= *_i32(a,uint32(int32(uint32(H)>>(uint(I)%32))&g)+uint32(_consts[233]))
J= *_i32(a,uint32(F)+8)
K=14
eD= *_i32(a,uint32(int32(uint32(J)>>(uint(K)%32))&g)+uint32(_consts[234]))
L= *_i32(a,uint32(F)+4)
N=6
eE= *_i32(a,uint32(int32(uint32(L)>>(uint(N)%32))&g)+uint32(_consts[235]))
O= *_i32(a,uint32(F))
P=255
Q=2
eF= *_i32(a,uint32(O&P<<(uint(Q)%32))+uint32(_consts[236]))
*_i32(a,uint32(E))=eB^(eC^(eD^(eE^eF)))
eG= *_i32(a,uint32(G)+4)
eH= *_i32(a,uint32(int32(uint32(O)>>(uint(I)%32))&g)+uint32(_consts[233]))
eI= *_i32(a,uint32(int32(uint32(H)>>(uint(K)%32))&g)+uint32(_consts[234]))
eJ= *_i32(a,uint32(int32(uint32(J)>>(uint(N)%32))&g)+uint32(_consts[235]))
eK= *_i32(a,uint32(L&P<<(uint(Q)%32))+uint32(_consts[236]))
*_i32(a,uint32(E)+4)=eG^(eH^(eI^(eJ^eK)))
eL= *_i32(a,uint32(G)+8)
eM= *_i32(a,uint32(int32(uint32(L)>>(uint(I)%32))&g)+uint32(_consts[233]))
eN= *_i32(a,uint32(int32(uint32(O)>>(uint(K)%32))&g)+uint32(_consts[234]))
eO= *_i32(a,uint32(int32(uint32(H)>>(uint(N)%32))&g)+uint32(_consts[235]))
eP= *_i32(a,uint32(J&P<<(uint(Q)%32))+uint32(_consts[236]))
*_i32(a,uint32(E)+8)=eL^(eM^(eN^(eO^eP)))
eQ= *_i32(a,uint32(G)+12)
eR= *_i32(a,uint32(int32(uint32(J)>>(uint(I)%32))&g)+uint32(_consts[233]))
eS= *_i32(a,uint32(int32(uint32(L)>>(uint(K)%32))&g)+uint32(_consts[234]))
eT= *_i32(a,uint32(int32(uint32(O)>>(uint(N)%32))&g)+uint32(_consts[235]))
eU= *_i32(a,uint32(H&P<<(uint(Q)%32))+uint32(_consts[236]))
*_i32(a,uint32(E)+12)=eQ^(eR^(eS^(eT^eU)))
ck= *_i64(a,uint32(b)+712)
*_i64(a,uint32(b)+728)=ck
cl= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b)+720)=cl
*_i64(a,uint32(b)+272)=cl
*_i64(a,uint32(b)+280)=ck
iK= *_i64(a,uint32(b)+368)
*_i64(a,uint32(b)+256)=iK
iL= *_i64(a,uint32(b)+376)
*_i64(a,uint32(b)+264)=iL
R=b+704
S=b+272
T=b+256
eV= *_i32(a,uint32(T))
U= *_i32(a,uint32(S)+12)
V=22
h=1020
eW= *_i32(a,uint32(int32(uint32(U)>>(uint(V)%32))&h)+uint32(_consts[233]))
W= *_i32(a,uint32(S)+8)
X=14
eX= *_i32(a,uint32(int32(uint32(W)>>(uint(X)%32))&h)+uint32(_consts[234]))
Y= *_i32(a,uint32(S)+4)
Z=6
eY= *_i32(a,uint32(int32(uint32(Y)>>(uint(Z)%32))&h)+uint32(_consts[235]))
aa= *_i32(a,uint32(S))
ab=255
ac=2
eZ= *_i32(a,uint32(aa&ab<<(uint(ac)%32))+uint32(_consts[236]))
*_i32(a,uint32(R))=eV^(eW^(eX^(eY^eZ)))
e0= *_i32(a,uint32(T)+4)
e1= *_i32(a,uint32(int32(uint32(aa)>>(uint(V)%32))&h)+uint32(_consts[233]))
e2= *_i32(a,uint32(int32(uint32(U)>>(uint(X)%32))&h)+uint32(_consts[234]))
e3= *_i32(a,uint32(int32(uint32(W)>>(uint(Z)%32))&h)+uint32(_consts[235]))
e4= *_i32(a,uint32(Y&ab<<(uint(ac)%32))+uint32(_consts[236]))
*_i32(a,uint32(R)+4)=e0^(e1^(e2^(e3^e4)))
e5= *_i32(a,uint32(T)+8)
e6= *_i32(a,uint32(int32(uint32(Y)>>(uint(V)%32))&h)+uint32(_consts[233]))
e7= *_i32(a,uint32(int32(uint32(aa)>>(uint(X)%32))&h)+uint32(_consts[234]))
e8= *_i32(a,uint32(int32(uint32(U)>>(uint(Z)%32))&h)+uint32(_consts[235]))
e9= *_i32(a,uint32(W&ab<<(uint(ac)%32))+uint32(_consts[236]))
*_i32(a,uint32(R)+8)=e5^(e6^(e7^(e8^e9)))
fa= *_i32(a,uint32(T)+12)
fb= *_i32(a,uint32(int32(uint32(W)>>(uint(V)%32))&h)+uint32(_consts[233]))
fc= *_i32(a,uint32(int32(uint32(Y)>>(uint(X)%32))&h)+uint32(_consts[234]))
fd= *_i32(a,uint32(int32(uint32(aa)>>(uint(Z)%32))&h)+uint32(_consts[235]))
fe= *_i32(a,uint32(U&ab<<(uint(ac)%32))+uint32(_consts[236]))
*_i32(a,uint32(R)+12)=fa^(fb^(fc^(fd^fe)))
cm= *_i64(a,uint32(b)+712)
*_i64(a,uint32(b)+728)=cm
cn= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b)+720)=cn
*_i64(a,uint32(b)+240)=cn
*_i64(a,uint32(b)+248)=cm
iM= *_i64(a,uint32(b)+384)
*_i64(a,uint32(b)+224)=iM
iN= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+232)=iN
ad=b+704
ae=b+240
af=b+224
ff= *_i32(a,uint32(af))
ag= *_i32(a,uint32(ae)+12)
ah=22
i=1020
fg= *_i32(a,uint32(int32(uint32(ag)>>(uint(ah)%32))&i)+uint32(_consts[233]))
ai= *_i32(a,uint32(ae)+8)
aj=14
fh= *_i32(a,uint32(int32(uint32(ai)>>(uint(aj)%32))&i)+uint32(_consts[234]))
ak= *_i32(a,uint32(ae)+4)
al=6
fi= *_i32(a,uint32(int32(uint32(ak)>>(uint(al)%32))&i)+uint32(_consts[235]))
am= *_i32(a,uint32(ae))
an=255
ao=2
fj= *_i32(a,uint32(am&an<<(uint(ao)%32))+uint32(_consts[236]))
*_i32(a,uint32(ad))=ff^(fg^(fh^(fi^fj)))
fk= *_i32(a,uint32(af)+4)
fl= *_i32(a,uint32(int32(uint32(am)>>(uint(ah)%32))&i)+uint32(_consts[233]))
fm= *_i32(a,uint32(int32(uint32(ag)>>(uint(aj)%32))&i)+uint32(_consts[234]))
fn= *_i32(a,uint32(int32(uint32(ai)>>(uint(al)%32))&i)+uint32(_consts[235]))
fo= *_i32(a,uint32(ak&an<<(uint(ao)%32))+uint32(_consts[236]))
*_i32(a,uint32(ad)+4)=fk^(fl^(fm^(fn^fo)))
fp= *_i32(a,uint32(af)+8)
fq= *_i32(a,uint32(int32(uint32(ak)>>(uint(ah)%32))&i)+uint32(_consts[233]))
fr= *_i32(a,uint32(int32(uint32(am)>>(uint(aj)%32))&i)+uint32(_consts[234]))
fs= *_i32(a,uint32(int32(uint32(ag)>>(uint(al)%32))&i)+uint32(_consts[235]))
ft= *_i32(a,uint32(ai&an<<(uint(ao)%32))+uint32(_consts[236]))
*_i32(a,uint32(ad)+8)=fp^(fq^(fr^(fs^ft)))
fu= *_i32(a,uint32(af)+12)
fv= *_i32(a,uint32(int32(uint32(ai)>>(uint(ah)%32))&i)+uint32(_consts[233]))
fw= *_i32(a,uint32(int32(uint32(ak)>>(uint(aj)%32))&i)+uint32(_consts[234]))
fx= *_i32(a,uint32(int32(uint32(am)>>(uint(al)%32))&i)+uint32(_consts[235]))
fy= *_i32(a,uint32(ag&an<<(uint(ao)%32))+uint32(_consts[236]))
*_i32(a,uint32(ad)+12)=fu^(fv^(fw^(fx^fy)))
co= *_i64(a,uint32(b)+712)
*_i64(a,uint32(b)+728)=co
cp= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b)+720)=cp
*_i64(a,uint32(b)+208)=cp
*_i64(a,uint32(b)+216)=co
iO= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+192)=iO
iP= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+200)=iP
ap=b+704
aq=b+208
ar=b+192
fz= *_i32(a,uint32(ar))
as= *_i32(a,uint32(aq)+12)
at=22
j=1020
fA= *_i32(a,uint32(int32(uint32(as)>>(uint(at)%32))&j)+uint32(_consts[233]))
au= *_i32(a,uint32(aq)+8)
av=14
fB= *_i32(a,uint32(int32(uint32(au)>>(uint(av)%32))&j)+uint32(_consts[234]))
aw= *_i32(a,uint32(aq)+4)
ax=6
fC= *_i32(a,uint32(int32(uint32(aw)>>(uint(ax)%32))&j)+uint32(_consts[235]))
ay= *_i32(a,uint32(aq))
az=255
aA=2
fD= *_i32(a,uint32(ay&az<<(uint(aA)%32))+uint32(_consts[236]))
*_i32(a,uint32(ap))=fz^(fA^(fB^(fC^fD)))
fE= *_i32(a,uint32(ar)+4)
fF= *_i32(a,uint32(int32(uint32(ay)>>(uint(at)%32))&j)+uint32(_consts[233]))
fG= *_i32(a,uint32(int32(uint32(as)>>(uint(av)%32))&j)+uint32(_consts[234]))
fH= *_i32(a,uint32(int32(uint32(au)>>(uint(ax)%32))&j)+uint32(_consts[235]))
fI= *_i32(a,uint32(aw&az<<(uint(aA)%32))+uint32(_consts[236]))
*_i32(a,uint32(ap)+4)=fE^(fF^(fG^(fH^fI)))
fJ= *_i32(a,uint32(ar)+8)
fK= *_i32(a,uint32(int32(uint32(aw)>>(uint(at)%32))&j)+uint32(_consts[233]))
fL= *_i32(a,uint32(int32(uint32(ay)>>(uint(av)%32))&j)+uint32(_consts[234]))
fM= *_i32(a,uint32(int32(uint32(as)>>(uint(ax)%32))&j)+uint32(_consts[235]))
fN= *_i32(a,uint32(au&az<<(uint(aA)%32))+uint32(_consts[236]))
*_i32(a,uint32(ap)+8)=fJ^(fK^(fL^(fM^fN)))
fO= *_i32(a,uint32(ar)+12)
fP= *_i32(a,uint32(int32(uint32(au)>>(uint(at)%32))&j)+uint32(_consts[233]))
fQ= *_i32(a,uint32(int32(uint32(aw)>>(uint(av)%32))&j)+uint32(_consts[234]))
fR= *_i32(a,uint32(int32(uint32(ay)>>(uint(ax)%32))&j)+uint32(_consts[235]))
fS= *_i32(a,uint32(as&az<<(uint(aA)%32))+uint32(_consts[236]))
*_i32(a,uint32(ap)+12)=fO^(fP^(fQ^(fR^fS)))
cq= *_i64(a,uint32(b)+712)
*_i64(a,uint32(b)+728)=cq
cr= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b)+720)=cr
*_i64(a,uint32(b)+176)=cr
*_i64(a,uint32(b)+184)=cq
iQ= *_i64(a,uint32(cf))
*_i64(a,uint32(b)+160)=iQ
iR= *_i64(a,uint32(cf)+8)
*_i64(a,uint32(b)+168)=iR
aB=b+704
aC=b+176
aD=b+160
fT= *_i32(a,uint32(aD))
aE= *_i32(a,uint32(aC)+12)
aF=22
k=1020
fU= *_i32(a,uint32(int32(uint32(aE)>>(uint(aF)%32))&k)+uint32(_consts[233]))
aG= *_i32(a,uint32(aC)+8)
aH=14
fV= *_i32(a,uint32(int32(uint32(aG)>>(uint(aH)%32))&k)+uint32(_consts[234]))
aI= *_i32(a,uint32(aC)+4)
aJ=6
fW= *_i32(a,uint32(int32(uint32(aI)>>(uint(aJ)%32))&k)+uint32(_consts[235]))
aK= *_i32(a,uint32(aC))
aL=255
aM=2
fX= *_i32(a,uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[236]))
*_i32(a,uint32(aB))=fT^(fU^(fV^(fW^fX)))
fY= *_i32(a,uint32(aD)+4)
fZ= *_i32(a,uint32(int32(uint32(aK)>>(uint(aF)%32))&k)+uint32(_consts[233]))
f0= *_i32(a,uint32(int32(uint32(aE)>>(uint(aH)%32))&k)+uint32(_consts[234]))
f1= *_i32(a,uint32(int32(uint32(aG)>>(uint(aJ)%32))&k)+uint32(_consts[235]))
f2= *_i32(a,uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[236]))
*_i32(a,uint32(aB)+4)=fY^(fZ^(f0^(f1^f2)))
f3= *_i32(a,uint32(aD)+8)
f4= *_i32(a,uint32(int32(uint32(aI)>>(uint(aF)%32))&k)+uint32(_consts[233]))
f5= *_i32(a,uint32(int32(uint32(aK)>>(uint(aH)%32))&k)+uint32(_consts[234]))
f6= *_i32(a,uint32(int32(uint32(aE)>>(uint(aJ)%32))&k)+uint32(_consts[235]))
f7= *_i32(a,uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[236]))
*_i32(a,uint32(aB)+8)=f3^(f4^(f5^(f6^f7)))
f8= *_i32(a,uint32(aD)+12)
f9= *_i32(a,uint32(int32(uint32(aG)>>(uint(aF)%32))&k)+uint32(_consts[233]))
ga= *_i32(a,uint32(int32(uint32(aI)>>(uint(aH)%32))&k)+uint32(_consts[234]))
gb= *_i32(a,uint32(int32(uint32(aK)>>(uint(aJ)%32))&k)+uint32(_consts[235]))
gc= *_i32(a,uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[236]))
*_i32(a,uint32(aB)+12)=f8^(f9^(ga^(gb^gc)))
cs= *_i64(a,uint32(b)+712)
*_i64(a,uint32(b)+728)=cs
ct= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b)+720)=ct
*_i64(a,uint32(b)+144)=ct
*_i64(a,uint32(b)+152)=cs
iS= *_i64(a,uint32(b)+432)
*_i64(a,uint32(b)+128)=iS
iT= *_i64(a,uint32(b)+440)
*_i64(a,uint32(b)+136)=iT
aN=b+704
aO=b+144
aP=b+128
gd= *_i32(a,uint32(aP))
aQ= *_i32(a,uint32(aO)+12)
aR=22
l=1020
ge= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aR)%32))&l)+uint32(_consts[233]))
aS= *_i32(a,uint32(aO)+8)
aT=14
gf= *_i32(a,uint32(int32(uint32(aS)>>(uint(aT)%32))&l)+uint32(_consts[234]))
aU= *_i32(a,uint32(aO)+4)
aV=6
gg= *_i32(a,uint32(int32(uint32(aU)>>(uint(aV)%32))&l)+uint32(_consts[235]))
aW= *_i32(a,uint32(aO))
aX=255
aY=2
gh= *_i32(a,uint32(aW&aX<<(uint(aY)%32))+uint32(_consts[236]))
*_i32(a,uint32(aN))=gd^(ge^(gf^(gg^gh)))
gi= *_i32(a,uint32(aP)+4)
gj= *_i32(a,uint32(int32(uint32(aW)>>(uint(aR)%32))&l)+uint32(_consts[233]))
gk= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aT)%32))&l)+uint32(_consts[234]))
gl= *_i32(a,uint32(int32(uint32(aS)>>(uint(aV)%32))&l)+uint32(_consts[235]))
gm= *_i32(a,uint32(aU&aX<<(uint(aY)%32))+uint32(_consts[236]))
*_i32(a,uint32(aN)+4)=gi^(gj^(gk^(gl^gm)))
gn= *_i32(a,uint32(aP)+8)
gp= *_i32(a,uint32(int32(uint32(aU)>>(uint(aR)%32))&l)+uint32(_consts[233]))
gq= *_i32(a,uint32(int32(uint32(aW)>>(uint(aT)%32))&l)+uint32(_consts[234]))
gr= *_i32(a,uint32(int32(uint32(aQ)>>(uint(aV)%32))&l)+uint32(_consts[235]))
gs= *_i32(a,uint32(aS&aX<<(uint(aY)%32))+uint32(_consts[236]))
*_i32(a,uint32(aN)+8)=gn^(gp^(gq^(gr^gs)))
gt= *_i32(a,uint32(aP)+12)
gu= *_i32(a,uint32(int32(uint32(aS)>>(uint(aR)%32))&l)+uint32(_consts[233]))
gv= *_i32(a,uint32(int32(uint32(aU)>>(uint(aT)%32))&l)+uint32(_consts[234]))
gw= *_i32(a,uint32(int32(uint32(aW)>>(uint(aV)%32))&l)+uint32(_consts[235]))
gx= *_i32(a,uint32(aQ&aX<<(uint(aY)%32))+uint32(_consts[236]))
*_i32(a,uint32(aN)+12)=gt^(gu^(gv^(gw^gx)))
cu= *_i64(a,uint32(b)+712)
*_i64(a,uint32(b)+728)=cu
cv= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b)+720)=cv
*_i64(a,uint32(b)+112)=cv
*_i64(a,uint32(b)+120)=cu
iU= *_i64(a,uint32(b)+448)
*_i64(a,uint32(b)+96)=iU
iV= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+104)=iV
aZ=b+704
a0=b+112
a1=b+96
gy= *_i32(a,uint32(a1))
a2= *_i32(a,uint32(a0)+12)
a3=22
n=1020
gz= *_i32(a,uint32(int32(uint32(a2)>>(uint(a3)%32))&n)+uint32(_consts[233]))
a4= *_i32(a,uint32(a0)+8)
a5=14
gA= *_i32(a,uint32(int32(uint32(a4)>>(uint(a5)%32))&n)+uint32(_consts[234]))
a6= *_i32(a,uint32(a0)+4)
a7=6
gB= *_i32(a,uint32(int32(uint32(a6)>>(uint(a7)%32))&n)+uint32(_consts[235]))
a8= *_i32(a,uint32(a0))
a9=255
ba=2
gC= *_i32(a,uint32(a8&a9<<(uint(ba)%32))+uint32(_consts[236]))
*_i32(a,uint32(aZ))=gy^(gz^(gA^(gB^gC)))
gD= *_i32(a,uint32(a1)+4)
gE= *_i32(a,uint32(int32(uint32(a8)>>(uint(a3)%32))&n)+uint32(_consts[233]))
gF= *_i32(a,uint32(int32(uint32(a2)>>(uint(a5)%32))&n)+uint32(_consts[234]))
gG= *_i32(a,uint32(int32(uint32(a4)>>(uint(a7)%32))&n)+uint32(_consts[235]))
gH= *_i32(a,uint32(a6&a9<<(uint(ba)%32))+uint32(_consts[236]))
*_i32(a,uint32(aZ)+4)=gD^(gE^(gF^(gG^gH)))
gI= *_i32(a,uint32(a1)+8)
gJ= *_i32(a,uint32(int32(uint32(a6)>>(uint(a3)%32))&n)+uint32(_consts[233]))
gK= *_i32(a,uint32(int32(uint32(a8)>>(uint(a5)%32))&n)+uint32(_consts[234]))
gL= *_i32(a,uint32(int32(uint32(a2)>>(uint(a7)%32))&n)+uint32(_consts[235]))
gM= *_i32(a,uint32(a4&a9<<(uint(ba)%32))+uint32(_consts[236]))
*_i32(a,uint32(aZ)+8)=gI^(gJ^(gK^(gL^gM)))
gN= *_i32(a,uint32(a1)+12)
gO= *_i32(a,uint32(int32(uint32(a4)>>(uint(a3)%32))&n)+uint32(_consts[233]))
gP= *_i32(a,uint32(int32(uint32(a6)>>(uint(a5)%32))&n)+uint32(_consts[234]))
gQ= *_i32(a,uint32(int32(uint32(a8)>>(uint(a7)%32))&n)+uint32(_consts[235]))
gR= *_i32(a,uint32(a2&a9<<(uint(ba)%32))+uint32(_consts[236]))
*_i32(a,uint32(aZ)+12)=gN^(gO^(gP^(gQ^gR)))
cw= *_i64(a,uint32(b)+712)
*_i64(a,uint32(b)+728)=cw
cx= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b)+720)=cx
*_i64(a,uint32(b)+80)=cx
*_i64(a,uint32(b)+88)=cw
iW= *_i64(a,uint32(b)+464)
*_i64(a,uint32(b)+64)=iW
iX= *_i64(a,uint32(b)+472)
*_i64(a,uint32(b)+72)=iX
bb=b+704
bc=b+80
bd=b- -64
gS= *_i32(a,uint32(bd))
be= *_i32(a,uint32(bc)+12)
bf=22
o=1020
gT= *_i32(a,uint32(int32(uint32(be)>>(uint(bf)%32))&o)+uint32(_consts[233]))
bg= *_i32(a,uint32(bc)+8)
bh=14
gU= *_i32(a,uint32(int32(uint32(bg)>>(uint(bh)%32))&o)+uint32(_consts[234]))
bi= *_i32(a,uint32(bc)+4)
bj=6
gV= *_i32(a,uint32(int32(uint32(bi)>>(uint(bj)%32))&o)+uint32(_consts[235]))
bk= *_i32(a,uint32(bc))
bl=255
bm=2
gW= *_i32(a,uint32(bk&bl<<(uint(bm)%32))+uint32(_consts[236]))
*_i32(a,uint32(bb))=gS^(gT^(gU^(gV^gW)))
gX= *_i32(a,uint32(bd)+4)
gY= *_i32(a,uint32(int32(uint32(bk)>>(uint(bf)%32))&o)+uint32(_consts[233]))
gZ= *_i32(a,uint32(int32(uint32(be)>>(uint(bh)%32))&o)+uint32(_consts[234]))
g0= *_i32(a,uint32(int32(uint32(bg)>>(uint(bj)%32))&o)+uint32(_consts[235]))
g1= *_i32(a,uint32(bi&bl<<(uint(bm)%32))+uint32(_consts[236]))
*_i32(a,uint32(bb)+4)=gX^(gY^(gZ^(g0^g1)))
g2= *_i32(a,uint32(bd)+8)
g3= *_i32(a,uint32(int32(uint32(bi)>>(uint(bf)%32))&o)+uint32(_consts[233]))
g4= *_i32(a,uint32(int32(uint32(bk)>>(uint(bh)%32))&o)+uint32(_consts[234]))
g5= *_i32(a,uint32(int32(uint32(be)>>(uint(bj)%32))&o)+uint32(_consts[235]))
g6= *_i32(a,uint32(bg&bl<<(uint(bm)%32))+uint32(_consts[236]))
*_i32(a,uint32(bb)+8)=g2^(g3^(g4^(g5^g6)))
g7= *_i32(a,uint32(bd)+12)
g8= *_i32(a,uint32(int32(uint32(bg)>>(uint(bf)%32))&o)+uint32(_consts[233]))
g9= *_i32(a,uint32(int32(uint32(bi)>>(uint(bh)%32))&o)+uint32(_consts[234]))
ha= *_i32(a,uint32(int32(uint32(bk)>>(uint(bj)%32))&o)+uint32(_consts[235]))
hb= *_i32(a,uint32(be&bl<<(uint(bm)%32))+uint32(_consts[236]))
*_i32(a,uint32(bb)+12)=g7^(g8^(g9^(ha^hb)))
cy= *_i64(a,uint32(b)+712)
*_i64(a,uint32(b)+728)=cy
cz= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b)+720)=cz
*_i64(a,uint32(b)+48)=cz
*_i64(a,uint32(b)+56)=cy
iY= *_i64(a,uint32(b)+480)
*_i64(a,uint32(b)+32)=iY
iZ= *_i64(a,uint32(b)+488)
*_i64(a,uint32(b)+40)=iZ
bn=b+704
bo=b+48
bp=b+32
hc= *_i32(a,uint32(bp))
bq= *_i32(a,uint32(bo)+12)
br=22
p=1020
hd= *_i32(a,uint32(int32(uint32(bq)>>(uint(br)%32))&p)+uint32(_consts[233]))
bs= *_i32(a,uint32(bo)+8)
bt=14
he= *_i32(a,uint32(int32(uint32(bs)>>(uint(bt)%32))&p)+uint32(_consts[234]))
bu= *_i32(a,uint32(bo)+4)
bv=6
hf= *_i32(a,uint32(int32(uint32(bu)>>(uint(bv)%32))&p)+uint32(_consts[235]))
bw= *_i32(a,uint32(bo))
bx=255
by=2
hg= *_i32(a,uint32(bw&bx<<(uint(by)%32))+uint32(_consts[236]))
*_i32(a,uint32(bn))=hc^(hd^(he^(hf^hg)))
hh= *_i32(a,uint32(bp)+4)
hi= *_i32(a,uint32(int32(uint32(bw)>>(uint(br)%32))&p)+uint32(_consts[233]))
hj= *_i32(a,uint32(int32(uint32(bq)>>(uint(bt)%32))&p)+uint32(_consts[234]))
hk= *_i32(a,uint32(int32(uint32(bs)>>(uint(bv)%32))&p)+uint32(_consts[235]))
hl= *_i32(a,uint32(bu&bx<<(uint(by)%32))+uint32(_consts[236]))
*_i32(a,uint32(bn)+4)=hh^(hi^(hj^(hk^hl)))
hm= *_i32(a,uint32(bp)+8)
hn= *_i32(a,uint32(int32(uint32(bu)>>(uint(br)%32))&p)+uint32(_consts[233]))
ho= *_i32(a,uint32(int32(uint32(bw)>>(uint(bt)%32))&p)+uint32(_consts[234]))
hp= *_i32(a,uint32(int32(uint32(bq)>>(uint(bv)%32))&p)+uint32(_consts[235]))
hq= *_i32(a,uint32(bs&bx<<(uint(by)%32))+uint32(_consts[236]))
*_i32(a,uint32(bn)+8)=hm^(hn^(ho^(hp^hq)))
hr= *_i32(a,uint32(bp)+12)
hs= *_i32(a,uint32(int32(uint32(bs)>>(uint(br)%32))&p)+uint32(_consts[233]))
ht= *_i32(a,uint32(int32(uint32(bu)>>(uint(bt)%32))&p)+uint32(_consts[234]))
hu= *_i32(a,uint32(int32(uint32(bw)>>(uint(bv)%32))&p)+uint32(_consts[235]))
hv= *_i32(a,uint32(bq&bx<<(uint(by)%32))+uint32(_consts[236]))
*_i32(a,uint32(bn)+12)=hr^(hs^(ht^(hu^hv)))
hw= *_i32(a,uint32(b)+508)
*_i32(a,uint32(b)+700)=ci^hw
hx= *_i32(a,uint32(b)+504)
*_i32(a,uint32(b)+696)=cj^hx
hy= *_i32(a,uint32(b)+500)
*_i32(a,uint32(b)+692)=cg^hy
hz= *_i32(a,uint32(b)+496)
*_i32(a,uint32(b)+688)=ch^hz
cA= *_i64(a,uint32(b)+712)
*_i64(a,uint32(b)+728)=cA
cB= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b)+720)=cB
*_i64(a,uint32(b)+16)=cB
*_i64(a,uint32(b)+24)=cA
i0= *_i64(a,uint32(b)+696)
*_i64(a,uint32(b)+8)=i0
i1= *_i64(a,uint32(b)+688)
*_i64(a,uint32(b))=i1
bz=b+704
r=16
bA=b+r
hA= *_i32(a,uint32(b))
bB= *_i32(a,uint32(bA)+4)
s=8
q=255
hB=int32(*_u8(a,uint32(int32(uint32(bB)>>(uint(s)%32))&q)+uint32(_consts[232])))
bC= *_i32(a,uint32(bA))
hC=int32(*_u8(a,uint32(bC&q)+uint32(_consts[232])))
bD= *_i32(a,uint32(bA)+8)
hD=int32(*_u8(a,uint32(int32(uint32(bD)>>(uint(r)%32))&q)+uint32(_consts[232])))
bE= *_i32(a,uint32(bA)+12)
t=24
hE=int32(*_u8(a,uint32(int32(uint32(bE)>>(uint(t)%32)))+uint32(_consts[232])))
*_i32(a,uint32(bz))=hA^(hB<<(uint(s)%32)|hC|hD<<(uint(r)%32)|hE<<(uint(t)%32))
hF= *_i32(a,uint32(b)+4)
hG=int32(*_u8(a,uint32(bB&q)+uint32(_consts[232])))
hH=int32(*_u8(a,uint32(int32(uint32(bD)>>(uint(s)%32))&q)+uint32(_consts[232])))
hI=int32(*_u8(a,uint32(int32(uint32(bE)>>(uint(r)%32))&q)+uint32(_consts[232])))
hJ=int32(*_u8(a,uint32(int32(uint32(bC)>>(uint(t)%32)))+uint32(_consts[232])))
*_i32(a,uint32(bz)+4)=hF^(hG|hH<<(uint(s)%32)|hI<<(uint(r)%32)|hJ<<(uint(t)%32))
hK= *_i32(a,uint32(b)+8)
hL=int32(*_u8(a,uint32(bD&q)+uint32(_consts[232])))
hM=int32(*_u8(a,uint32(int32(uint32(bE)>>(uint(s)%32))&q)+uint32(_consts[232])))
hN=int32(*_u8(a,uint32(int32(uint32(bC)>>(uint(r)%32))&q)+uint32(_consts[232])))
hO=int32(*_u8(a,uint32(int32(uint32(bB)>>(uint(t)%32)))+uint32(_consts[232])))
*_i32(a,uint32(bz)+8)=hK^(hL|hM<<(uint(s)%32)|hN<<(uint(r)%32)|hO<<(uint(t)%32))
hP= *_i32(a,uint32(b)+12)
hQ=int32(*_u8(a,uint32(bE&q)+uint32(_consts[232])))
hR=int32(*_u8(a,uint32(int32(uint32(bC)>>(uint(s)%32))&q)+uint32(_consts[232])))
hS=int32(*_u8(a,uint32(int32(uint32(bB)>>(uint(r)%32))&q)+uint32(_consts[232])))
hT=int32(*_u8(a,uint32(int32(uint32(bD)>>(uint(t)%32)))+uint32(_consts[232])))
*_i32(a,uint32(bz)+12)=hP^(hQ|hR<<(uint(s)%32)|hS<<(uint(r)%32)|hT<<(uint(t)%32))
cC= *_i64(a,uint32(b)+712)
*_i64(a,uint32(b)+728)=cC
cD= *_i64(a,uint32(b)+704)
*_i64(a,uint32(b)+720)=cD
*_i64(a,uint32(l0+24))=cC
*_i64(a,uint32(l0+16))=cD
m.G0=b+752
return
}
func Fn36981(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,bi,d,e,f,bj,g,h,i,bk,j,k,l,bl,n,o int32
var p,bm,q,r,s,bn,t,u,v,bo,w,x,y,bp,z,A int32
var B,bq,C,D,b,E,br,F,G,H,bs,I,J,K,bt,L int32
var N,O,bu,P,Q,R,bv,S,T,U,bw,V,W,X,bx,Y int32
var Z,aa,by,ab,ac,ad,bz,ae,af,ag,bA,ah,ai,aj,bB,ak int32
var al,am,bC,an,ao,ap,bD,aq,ar,as,bE,at,au,av,bF,aw int32
var ax,ay,bG,az,aA,aB,bH,aC,aD,aE,bI,aF,aG,aH,bJ,aI int32
var aJ,aK,bK,aL,aM,aN,bL,aO,aP,aQ,bM,aR,aS,aT,bN,aU int32
var aV,aW,bO,aX,aY,aZ,bP,a0,a1,a2,bQ,a3,a4,a5,bR,a6 int32
var a7,a8,bS,a9,ba,bb,bT,bc,bd,be,bU,bf,bg,bh,bV int32
c=4
bi= *_i32(a,uint32(l1+c))
d=l0+c
e= *_i32(a,uint32(d))
f=8
bj= *_i32(a,uint32(l1+f))
g=l0+f
h= *_i32(a,uint32(g))
i=12
bk= *_i32(a,uint32(l1+i))
j=l0+i
k= *_i32(a,uint32(j))
l=16
bl= *_i32(a,uint32(l1+l))
n=l0+l
o= *_i32(a,uint32(n))
p=20
bm= *_i32(a,uint32(l1+p))
q=l0+p
r= *_i32(a,uint32(q))
s=24
bn= *_i32(a,uint32(l1+s))
t=l0+s
u= *_i32(a,uint32(t))
v=28
bo= *_i32(a,uint32(l1+v))
w=l0+v
x= *_i32(a,uint32(w))
y=32
bp= *_i32(a,uint32(l1+y))
z=l0+y
A= *_i32(a,uint32(z))
B=36
bq= *_i32(a,uint32(l1+B))
C=l0+B
D= *_i32(a,uint32(C))
b=0-l2
E= *_i32(a,uint32(l0))
br= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=b&(E^br)^E
*_i32(a,uint32(C))=D^(D^bq)&b
*_i32(a,uint32(z))=A^(A^bp)&b
*_i32(a,uint32(w))=x^(x^bo)&b
*_i32(a,uint32(t))=u^(u^bn)&b
*_i32(a,uint32(q))=r^(r^bm)&b
*_i32(a,uint32(n))=o^(o^bl)&b
*_i32(a,uint32(j))=k^(k^bk)&b
*_i32(a,uint32(g))=h^(h^bj)&b
*_i32(a,uint32(d))=e^(e^bi)&b
F=40
G=l0+F
H= *_i32(a,uint32(G))
bs= *_i32(a,uint32(l1+F))
I=44
J=l0+I
K= *_i32(a,uint32(J))
bt= *_i32(a,uint32(l1+I))
L=48
N=l0+L
O= *_i32(a,uint32(N))
bu= *_i32(a,uint32(l1+L))
P=52
Q=l0+P
R= *_i32(a,uint32(Q))
bv= *_i32(a,uint32(l1+P))
S=56
T=l0+S
U= *_i32(a,uint32(T))
bw= *_i32(a,uint32(l1+S))
V=60
W=l0+V
X= *_i32(a,uint32(W))
bx= *_i32(a,uint32(l1+V))
Y= -64
Z=l0-Y
aa= *_i32(a,uint32(Z))
by= *_i32(a,uint32(l1-Y))
ab=68
ac=l0+ab
ad= *_i32(a,uint32(ac))
bz= *_i32(a,uint32(l1+ab))
ae=72
af=l0+ae
ag= *_i32(a,uint32(af))
bA= *_i32(a,uint32(l1+ae))
ah=76
ai=l0+ah
aj= *_i32(a,uint32(ai))
bB= *_i32(a,uint32(l1+ah))
*_i32(a,uint32(ai))=(aj^bB)&b^aj
*_i32(a,uint32(af))=ag^(ag^bA)&b
*_i32(a,uint32(ac))=ad^(ad^bz)&b
*_i32(a,uint32(Z))=aa^(aa^by)&b
*_i32(a,uint32(W))=X^(X^bx)&b
*_i32(a,uint32(T))=U^(U^bw)&b
*_i32(a,uint32(Q))=R^(R^bv)&b
*_i32(a,uint32(N))=O^(O^bu)&b
*_i32(a,uint32(J))=K^(K^bt)&b
*_i32(a,uint32(G))=H^(H^bs)&b
ak=80
al=l0+ak
am= *_i32(a,uint32(al))
bC= *_i32(a,uint32(l1+ak))
an=84
ao=l0+an
ap= *_i32(a,uint32(ao))
bD= *_i32(a,uint32(l1+an))
aq=88
ar=l0+aq
as= *_i32(a,uint32(ar))
bE= *_i32(a,uint32(l1+aq))
at=92
au=l0+at
av= *_i32(a,uint32(au))
bF= *_i32(a,uint32(l1+at))
aw=96
ax=l0+aw
ay= *_i32(a,uint32(ax))
bG= *_i32(a,uint32(l1+aw))
az=100
aA=l0+az
aB= *_i32(a,uint32(aA))
bH= *_i32(a,uint32(l1+az))
aC=104
aD=l0+aC
aE= *_i32(a,uint32(aD))
bI= *_i32(a,uint32(l1+aC))
aF=108
aG=l0+aF
aH= *_i32(a,uint32(aG))
bJ= *_i32(a,uint32(l1+aF))
aI=112
aJ=l0+aI
aK= *_i32(a,uint32(aJ))
bK= *_i32(a,uint32(l1+aI))
aL=116
aM=l0+aL
aN= *_i32(a,uint32(aM))
bL= *_i32(a,uint32(l1+aL))
*_i32(a,uint32(aM))=(aN^bL)&b^aN
*_i32(a,uint32(aJ))=aK^(aK^bK)&b
*_i32(a,uint32(aG))=aH^(aH^bJ)&b
*_i32(a,uint32(aD))=aE^(aE^bI)&b
*_i32(a,uint32(aA))=aB^(aB^bH)&b
*_i32(a,uint32(ax))=ay^(ay^bG)&b
*_i32(a,uint32(au))=av^(av^bF)&b
*_i32(a,uint32(ar))=as^(as^bE)&b
*_i32(a,uint32(ao))=ap^(ap^bD)&b
*_i32(a,uint32(al))=am^(am^bC)&b
aO=120
aP=l0+aO
aQ= *_i32(a,uint32(aP))
bM= *_i32(a,uint32(l1+aO))
aR=124
aS=l0+aR
aT= *_i32(a,uint32(aS))
bN= *_i32(a,uint32(l1+aR))
aU=128
aV=l0+aU
aW= *_i32(a,uint32(aV))
bO= *_i32(a,uint32(l1+aU))
aX=132
aY=l0+aX
aZ= *_i32(a,uint32(aY))
bP= *_i32(a,uint32(l1+aX))
a0=136
a1=l0+a0
a2= *_i32(a,uint32(a1))
bQ= *_i32(a,uint32(l1+a0))
a3=140
a4=l0+a3
a5= *_i32(a,uint32(a4))
bR= *_i32(a,uint32(l1+a3))
a6=144
a7=l0+a6
a8= *_i32(a,uint32(a7))
bS= *_i32(a,uint32(l1+a6))
a9=148
ba=l0+a9
bb= *_i32(a,uint32(ba))
bT= *_i32(a,uint32(l1+a9))
bc=152
bd=l0+bc
be= *_i32(a,uint32(bd))
bU= *_i32(a,uint32(l1+bc))
bf=156
bg=l0+bf
bh= *_i32(a,uint32(bg))
bV= *_i32(a,uint32(l1+bf))
*_i32(a,uint32(bg))=(bh^bV)&b^bh
*_i32(a,uint32(bd))=be^(be^bU)&b
*_i32(a,uint32(ba))=bb^(bb^bT)&b
*_i32(a,uint32(a7))=a8^(a8^bS)&b
*_i32(a,uint32(a4))=a5^(a5^bR)&b
*_i32(a,uint32(a1))=a2^(a2^bQ)&b
*_i32(a,uint32(aY))=aZ^(aZ^bP)&b
*_i32(a,uint32(aV))=aW^(aW^bO)&b
*_i32(a,uint32(aS))=aT^(aT^bN)&b
*_i32(a,uint32(aP))=aQ^(aQ^bM)&b
return
}
func Fn37594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var aE,bz,c,aF,bA,w,q,h,f,k,i,b,dy,dz,Y,bB int32
var bC,bD,y,aG,Z,J,bE,aH,dA,bF,aI,aa,aJ,z,dB,dC int32
var bG,bH,aK,bI,aL,ab,dD,dE,r,bJ,dF,bK,aM,bL,aN,bM int32
var aO,bN,aP,ac,dG,ad,bO,dH,bP,aQ,bQ,aR,ae,dI,aS,bR int32
var aT,bS,aU,af,dJ,ag,bT,bU,bV,j,g,K,L,dK,dL,dM int32
var dN,N,dO,dP,dQ,bW,aV,aW,bX,bY,bZ,b0,dR,b1,b2,b3 int32
var b4,aX,b5,b6,b7,b8,b9,dS,ca,cb,dT,ah,cc,cd,ce,A int32
var aY,ai,O,cf,aZ,dU,cg,a0,aj,dV,a1,ch,ci,dW,d,l int32
var dX,ak,dY,dZ,a2,cj,d0,ck,d1,a3,cl,d2,d3,a4,cm,d4 int32
var d5,a5,cn,d6,d7,a6,co,d8,d9,a7,cp,ea,eb,a8,cq,cr int32
var ec,ed,a9,s,t,n,cs,ct,al,ee,am,cu,B,ef,cv,cw int32
var eg,cx,eh,cy,ei,an,ej,ek,el,em,cz,ba,cA,cB,ao,C int32
var P,en,eo,cC,cD,bb,cE,ap,bc,cF,ep,eq,cG,aq,er,cH int32
var cI,es,cJ,cK,bd,cL,et,be,bf,ar,eu,bg,bh,bi,as,ev int32
var D,Q,E,F,x,G,R,S,T,cM,at,au,U,bj,bk,cN int32
var e,o,ew,av,ex,ey,bl,cO,ez,cP,eA,bm,cQ,eB,eC,bn int32
var cR,eD,eE,bo,cS,eF,eG,bp,cT,eH,eI,bq,cU,eJ,eK,br int32
var cV,cW,eL,eM,bs,u,v,p,cX,cY,aw,eN,ax,cZ,H,eO int32
var c0,c1,eP,c2,eQ,c3,eR,ay,eS,eT,eU,eV,c4,bt,c5,c6 int32
var az,I,V,eW,eX,c7,c8,bu,c9,aA,bv,da,eY,eZ,db,aB int32
var e0,dc,dd,e1,de,df,bw,aC int32
var dg,W,bx,e2,e3,e4,dh,e5,e6,di,dj,dk,dl,e7,dm,dn int64
var do,e8,e9,dp,dq,fa,dr,fb,fc,fd,fe,aD,by,ff,ds,dt int64
var fg,du,dv,dw,dx,X int64
aE= *_i32(a,uint32(l6))
if uint32(l7)<=uint32(aE){aC=0
goto f
}
bz= *_i32(a,uint32(l0))
c=l0
aF=bz
bA=bz
w=aE
q=aE
h=l5
f=l6
k=l7
i=l0+280
b=l0+8
u:switch bA{case 0:goto v
case 1:goto w
case 2,3:goto x
case 4:goto y
case 5:goto z
case 6:goto k
default:}
aC=11
f:return aC
A: *_i32(a,uint32(f))=bh
*_i32(a,uint32(i))=bg
return 0
g:cN= *_i32(a,uint32(bk))
if cN==U{aC=au
goto f
}
e=U+bj
o=cN-U
ew= *_i32(a,uint32(at)+284)
av=ew^ -1
if 9<=uint32(o){goto B
}
az=e
I=o
V=av
C:if I==0{bw=V
goto l
}
if I&1!=0{goto D
}
c8=az
bu=V
c9=I
E:if I==1{bw=bu
goto l
}
aA=c8
bv=bu
da=c9
F:eY=int32(*_u8(a,uint32(aA+1)))
eZ=int32(*_u8(a,uint32(aA)))
db=255
aB=2
e0= *_i32(a,uint32((eZ^bv&db)<<(uint(aB)%32))+uint32(_consts[237]))
dc=8
dd=e0^int32(uint32(bv)>>(uint(dc)%32))
e1= *_i32(a,uint32((eY^dd&db)<<(uint(aB)%32))+uint32(_consts[237]))
de=e1^int32(uint32(dd)>>(uint(dc)%32))
df=da-aB
if df!=0{aA=aA+aB
bv=de
da=df
goto F
}
bw=de
l: *_i32(a,uint32(at)+284)=bw^ -1
return au
G:at=D
au=0
U=E
bj=F
bk=x
goto g
c:cM= *_i32(a,uint32(x))
if uint32(cM)<uint32(G){c=D
aF=Q
bA=T
w=cM
q=E
h=F
f=x
k=G
i=R
b=S
goto u
}
goto G
v:as=1
*_i32(a,uint32(c))=as
*_i32(a,uint32(f))=w+as
ev=0
*_u8(a,uint32(w+h))=uint8(ev)
D=c
Q=as
E=q
F=h
x=f
G=k
R=i
S=b
T=as
goto c
k:if w==k{aC=0
goto f
}
cL= *_i32(a,uint32(c)+280)
et= *_i32(a,uint32(c)+284)
be=cL
bf=cL<<3
ar=w
H:eu=int32(uint32(et)>>(uint(bf)%32))
*_u8(a,uint32(ar+h))=uint8(eu)
bg=be+1
if 4<=uint32(bg){goto I
}
bh=ar+1
if bh!=k{be=bg
bf=bf+8
ar=bh
goto H
}
goto A
z:ch= *_i32(a,uint32(i))
if ch!=0{goto J
}
d=q+h
l=w-q
dX= *_i32(a,uint32(c)+284)
ak=dX^ -1
if 9<=uint32(l){goto K
}
ao=d
C=l
P=ak
L:if C==0{bd=P
goto m
}
if C&1!=0{goto M
}
cD=ao
bb=P
cE=C
N:if C==1{bd=bb
goto m
}
ap=cD
bc=bb
cF=cE
O:ep=int32(*_u8(a,uint32(ap+1)))
eq=int32(*_u8(a,uint32(ap)))
cG=255
aq=2
er= *_i32(a,uint32((eq^bc&cG)<<(uint(aq)%32))+uint32(_consts[237]))
cH=8
cI=er^int32(uint32(bc)>>(uint(cH)%32))
es= *_i32(a,uint32((ep^cI&cG)<<(uint(aq)%32))+uint32(_consts[237]))
cJ=es^int32(uint32(cI)>>(uint(cH)%32))
cK=cF-aq
if cK!=0{ap=ap+aq
bc=cJ
cF=cK
goto O
}
bd=cJ
m: *_i32(a,uint32(c))=6
*_i32(a,uint32(c)+284)=bd^ -1
goto k
n:dx= *_i64(a,uint32(cb+c))
dT=m.G0
ah=dT-16
*_i32(a,uint32(ah)+12)=0
cc=11
cd= *_i32(a,uint32(f))
if uint32(k)<=uint32(cd){goto P
}
if dx<0{a0=cc
goto h
}
if i!=0{goto Q
}
A=ah+12
R:aY= *_i32(a,uint32(A))
if 8<uint32(aY){a0=cc
goto h
}
X=int64(uint64(dx)>>(uint(base.I64_extend_i32_u(aY*7))%64))
ai=aY+1
O=cd
S:if uint64(X)<128{goto T
}
*_i32(a,uint32(A))=ai
cf=1
aZ=O+cf
*_i32(a,uint32(f))=aZ
dU=base.I32_wrap_i64(X)|128
*_u8(a,uint32(h+O))=uint8(dU)
if aZ!=k{X=int64(uint64(X)>>7)
ai=ai+cf
O=aZ
goto S
}
if A==ah+12{goto U
}
cg=0
V:aj=cg
o:if aj!=1{at=c
au=aj
U=q
bj=h
bk=f
goto g
}
*_i32(a,uint32(c)+280)=0
dV= *_i32(a,uint32(c))
a1=dV+1
*_i32(a,uint32(c))=a1
D=c
Q=a1
E=q
F=h
x=f
G=k
R=i
S=b
T=a1
goto c
p:cb=168
goto n
x:if aF!=2{cb=160
goto n
}
goto p
y:z= *_i32(a,uint32(b)+232)
dB= *_i32(a,uint32(b)+256)
switch dB{case 0:goto W
case 1:goto X
case 2:goto Y
default:r=0
}
d:bJ= *_i32(a,uint32(b)+248)
dF= *_i32(a,uint32(b)+224)
if z==0{goto Z
}
if r==0{goto q
}
dH= *_i32(a,uint32(r)+44)
if uint32(bJ)<uint32(dH){goto aa
}
bP= *_i32(a,uint32(r)+24)
if bP!=0{goto ab
}
aR=r
ac:ae= *_i32(a,uint32(aR)+16)
if ae==0{goto q
}
dI= *_i32(a,uint32(ae)+24)
if dI==aR{aR=ae
goto ac
}
j=ae
g=z
K=0
e: *_i32(a,uint32(b)+248)=K
*_i32(a,uint32(b)+240)=j
*_i32(a,uint32(b)+232)=g
L= *_i32(a,uint32(b)+224)
if j==0{goto ad
}
dK= *_i32(a,uint32(L)+8)
if g==dK{goto ae
}
af: *_i32(a,uint32(b)+256)=0
i:N= *_i32(a,uint32(b)+248)
bx= *_i64(a,uint32(g)+64)
*_i64(a,uint32(b)+24)=bx
e2= *_i64(a,uint32(g)+136)
*_i64(a,uint32(b)+64)=e2
e3= *_i64(a,uint32(g)+8)
e4= *_i64(a,uint32(L)+24)
dh=e3-e4
*_i64(a,uint32(b)+32)=dh
e5= *_i64(a,uint32(g))
e6= *_i64(a,uint32(L)+16)
di=e5-e6
*_i64(a,uint32(b)+40)=di
dO= *_i32(a,uint32(L)+12)
dP= *_i32(a,uint32(g)+32)
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(dO-dP)
dQ= *_i32(a,uint32(g)+80)
if dQ!= -1{goto ag
}
bW=0
ah: *_i32(a,uint32(b))=bW
aV= *_i32(a,uint32(g)+56)
if aV==0{goto ai
}
e7= *_i64(a,uint32(g)+72)
bX=0
if 0<=bx{goto aj
}
b0=bX
ak:do= -4
dR= *_i32(a,uint32(aV)+44)
b1=aV+dR<<4
e8= *_i64(a,uint32(b1)+56)
e9= *_i64(a,uint32(b1)+48)
dp=e9
dq=(e7+base.I64_extend_i32_u(b0+1)+7)&do+(e8+3)&do+24
al: *_i64(a,uint32(b)+56)=dp
*_i64(a,uint32(b)+48)=dq
if j!=0{goto am
}
an:aX=0
r:if aX!=0{goto ao
}
*_i32(a,uint32(c))=2
goto p
w:dy= *_i32(a,uint32(c)+4)
dg= *_i64(a,uint32(dy)+56)
dz=m.G0
Y=dz-16
*_i32(a,uint32(Y)+12)=0
bB=11
bC= *_i32(a,uint32(f))
if uint32(k)<=uint32(bC){goto ap
}
if dg<0{aI=bB
goto j
}
if i!=0{goto aq
}
y=Y+12
ar:aG= *_i32(a,uint32(y))
if 8<uint32(aG){aI=bB
goto j
}
W=int64(uint64(dg)>>(uint(base.I64_extend_i32_u(aG*7))%64))
Z=aG+1
J=bC
as:if uint64(W)<128{goto at
}
*_i32(a,uint32(y))=Z
bE=1
aH=J+bE
*_i32(a,uint32(f))=aH
dA=base.I32_wrap_i64(W)|128
*_u8(a,uint32(h+J))=uint8(dA)
if aH!=k{W=int64(uint64(W)>>7)
Z=Z+bE
J=aH
goto as
}
if y==Y+12{goto au
}
bF=0
av:aa=bF
s:if aa!=1{at=c
au=aa
U=q
bj=h
bk=f
goto g
}
aJ=4
*_i32(a,uint32(c))=aJ
*_i32(a,uint32(c)+280)=0
D=c
Q=aJ
E=q
F=h
x=f
G=k
R=i
S=b
T=aJ
goto c
ap:if i!=0{goto aw
}
bD=11
ax:aa=bD
goto s
aw:bD=10
goto ax
j:aa=aI
goto s
aq:y=i
goto ar
at: *_i32(a,uint32(y))=Z
*_i32(a,uint32(f))=J+1
*_u8(a,uint32(h+J))=uint8(W)
aI=base.B2i32(y!=Y+12)
goto j
au:bF=11
goto av
Y:dE= *_i32(a,uint32(z)+52)
r=dE
goto d
X:bG= *_i32(a,uint32(b)+240)
bH= *_i32(a,uint32(bG)+24)
if bH!=0{goto ay
}
aL=bG
az:ab= *_i32(a,uint32(aL)+16)
if ab!=0{goto aA
}
r=0
goto d
W:dC= *_i32(a,uint32(b)+240)
r=dC
goto d
ay:aK=bH
aB:bI= *_i32(a,uint32(aK)+20)
if bI!=0{aK=bI
goto aB
}
r=aK
goto d
aA:dD= *_i32(a,uint32(ab)+24)
if dD==aL{aL=ab
goto az
}
r=ab
goto d
Z:bK=0
aM= *_i32(a,uint32(dF)+4)
bL= *_i32(a,uint32(aM)+52)
if bL!=0{j=bL
g=aM
K=bK
goto e
}
aN=aM
aC:bM= *_i32(a,uint32(aN)+24)
if bM!=0{goto aD
}
aP=aN
aE:ac= *_i32(a,uint32(aP)+16)
if ac==0{aX=1
goto r
}
dG= *_i32(a,uint32(ac)+24)
if dG==aP{aP=ac
goto aE
}
ad=ac
aF:bO= *_i32(a,uint32(ad)+52)
if bO==0{aN=ad
goto aC
}
j=bO
g=ad
K=bK
goto e
aD:aO=bM
aG:bN= *_i32(a,uint32(aO)+20)
if bN!=0{aO=bN
goto aG
}
ad=aO
goto aF
t:j=bU
g=bV
K=0
goto e
q:aS=z
aH:bR= *_i32(a,uint32(aS)+24)
if bR!=0{goto aI
}
aU=aS
aJ:af= *_i32(a,uint32(aU)+16)
if af==0{aX=1
goto r
}
dJ= *_i32(a,uint32(af)+24)
if dJ==aU{aU=af
goto aJ
}
ag=af
aK:bT= *_i32(a,uint32(ag)+52)
if bT==0{aS=ag
goto aH
}
bU=bT
bV=ag
goto t
aa:j=r
g=z
K=bJ+1
goto e
ab:aQ=bP
aL:bQ= *_i32(a,uint32(aQ)+20)
if bQ!=0{aQ=bQ
goto aL
}
bU=aQ
bV=z
goto t
aI:aT=bR
aM:bS= *_i32(a,uint32(aT)+20)
if bS!=0{aT=bS
goto aM
}
ag=aT
goto aK
ad: *_i32(a,uint32(b)+256)=2
goto i
aN:dM= *_i32(a,uint32(g)+52)
if j!=dM{goto aO
}
*_i32(a,uint32(b)+240)=0
*_i32(a,uint32(b)+256)=2
goto i
ae:dL= *_i32(a,uint32(g)+56)
if dL==j{goto aN
}
goto af
aO: *_i32(a,uint32(b)+256)=1
dN= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+240)=dN
goto i
ag:bW=g+80
goto ah
ai:dj=0
dk=dj
aW=0
aP:dl=int64(uint64(dk)>>7)
if dl!=0{dk=dl
aW=aW+1
goto aP
}
dp=dj
dq=(base.I64_extend_i32_u(aW+2)+7)&8589934588+24
goto al
aj:dm=bx
bY=bX
aQ:bZ=bY+1
dn=int64(uint64(dm)>>7)
if dn!=0{dm=dn
bY=bZ
goto aQ
}
b0=bZ
goto ak
am:fa= *_i64(a,uint32(j)+32)
dr=fa+base.I64_extend_i32_u(N)
*_i64(a,uint32(b)+128)=dr
fb= *_i64(a,uint32(g)+40)
fc= *_i64(a,uint32(L)+32)
*_i64(a,uint32(b)+104)=fb+dr-fc
if N==0{goto aR
}
fe= *_i64(a,uint32(j+N<<4+40))
aD=(fe+3)& -4
aS: *_i64(a,uint32(b)+136)=aD
b2=N<<4
if N!=0{goto aT
}
b3=j
aU:by= *_i64(a,uint32(b3))
*_i64(a,uint32(b)+144)=by
b4=j+b2
ff= *_i64(a,uint32(b4)+56)
ds=ff-aD
*_i64(a,uint32(b)+160)=ds
dt=aD+12
*_i64(a,uint32(b)+136)=dt
*_i64(a,uint32(b)+112)=dt+dh
fg= *_i64(a,uint32(b4)+48)
*_i64(a,uint32(b)+152)=fg-by
*_i64(a,uint32(b)+120)=by+di
*_i64(a,uint32(b)+168)=(ds+3)& -4
goto an
aR:fd= *_i64(a,uint32(j)+8)
aD=fd
goto aS
aT:b3=j+32+b2
goto aU
ao:b5= *_i32(a,uint32(c)+4)
du= *_i64(a,uint32(b5)+56)
b6=0
if 0<=du{goto aV
}
b9=b6
aW:dS= *_i32(a,uint32(b5)+64)
ca=5
*_i32(a,uint32(c))=ca
*_i32(a,uint32(c)+280)=(b9+dS^ -1)&3
D=c
Q=5
E=q
F=h
x=f
G=k
R=i
S=b
T=ca
goto c
aV:dv=du
b7=b6
aX:b8=b7+1
dw=int64(uint64(dv)>>7)
if dw!=0{dv=dw
b7=b8
goto aX
}
b9=b8
goto aW
P:if i!=0{goto aY
}
ce=11
aZ:aj=ce
goto o
aY:ce=10
goto aZ
h:aj=a0
goto o
Q:A=i
goto R
T: *_i32(a,uint32(A))=ai
*_i32(a,uint32(f))=O+1
*_u8(a,uint32(h+O))=uint8(X)
a0=base.B2i32(A!=ah+12)
goto h
U:cg=11
goto V
J:ci=1
*_i32(a,uint32(f))=w+ci
*_i32(a,uint32(i))=ch-ci
dW=0
*_u8(a,uint32(w+h))=uint8(dW)
D=c
Q=aF
E=q
F=h
x=f
G=k
R=i
S=b
T=5
goto c
K:if d&7==0{goto a0
}
dY=int32(*_u8(a,uint32(d)))
dZ= *_i32(a,uint32((dY^ak&255)<<2)+uint32(_consts[237]))
a2=dZ^int32(uint32(ak)>>8)
cj=d+1
if cj&7==0{goto a1
}
d0=int32(*_u8(a,uint32(d)+1))
ck=2
d1= *_i32(a,uint32((d0^a2&255)<<(uint(ck)%32))+uint32(_consts[237]))
a3=d1^int32(uint32(a2)>>8)
cl=d+ck
if cl&7==0{goto a2
}
d2=int32(*_u8(a,uint32(d)+2))
d3= *_i32(a,uint32((d2^a3&255)<<2)+uint32(_consts[237]))
a4=d3^int32(uint32(a3)>>8)
cm=d+3
if cm&7==0{goto a3
}
d4=int32(*_u8(a,uint32(d)+3))
d5= *_i32(a,uint32((d4^a4&255)<<2)+uint32(_consts[237]))
a5=d5^int32(uint32(a4)>>8)
cn=d+4
if cn&7==0{goto a4
}
d6=int32(*_u8(a,uint32(d)+4))
d7= *_i32(a,uint32((d6^a5&255)<<2)+uint32(_consts[237]))
a6=d7^int32(uint32(a5)>>8)
co=d+5
if co&7==0{goto a5
}
d8=int32(*_u8(a,uint32(d)+5))
d9= *_i32(a,uint32((d8^a6&255)<<2)+uint32(_consts[237]))
a7=d9^int32(uint32(a6)>>8)
cp=d+6
if cp&7==0{goto a6
}
ea=int32(*_u8(a,uint32(d)+6))
eb= *_i32(a,uint32((ea^a7&255)<<2)+uint32(_consts[237]))
a8=eb^int32(uint32(a7)>>8)
cq=7
cr=d+cq
if cr&cq==0{goto a7
}
ec=int32(*_u8(a,uint32(d)+7))
ed= *_i32(a,uint32((ec^a8&255)<<2)+uint32(_consts[237]))
a9=8
s=l-a9
t=ed^int32(uint32(a8)>>(uint(a9)%32))
n=d+a9
a:cs=s& -8
if cs!=0{goto a8
}
cA=t
cB=n
a9:ao=cB
C=s&7
P=cA
goto L
a0:s=l
t=ak
n=d
goto a
a1:s=l-1
t=a2
n=cj
goto a
a2:s=l-2
t=a3
n=cl
goto a
a3:s=l-3
t=a4
n=cm
goto a
a4:s=l-4
t=a5
n=cn
goto a
a5:s=l-5
t=a6
n=co
goto a
a6:s=l-6
t=a7
n=cp
goto a
a7:s=l-7
t=a8
n=cr
goto a
a8:ct=t
al=n
ba:ee= *_i32(a,uint32(al))
am=ee^ct
cu=6
B=1020
ef= *_i32(a,uint32(int32(uint32(am)>>(uint(cu)%32))&B)+uint32(_consts[238]))
cv=255
cw=2
eg= *_i32(a,uint32(am&cv<<(uint(cw)%32))+uint32(_consts[239]))
cx=14
eh= *_i32(a,uint32(int32(uint32(am)>>(uint(cx)%32))&B)+uint32(_consts[240]))
cy=22
ei= *_i32(a,uint32(int32(uint32(am)>>(uint(cy)%32))&B)+uint32(_consts[241]))
an= *_i32(a,uint32(al+4))
ej= *_i32(a,uint32(an&cv<<(uint(cw)%32))+uint32(_consts[242]))
ek= *_i32(a,uint32(int32(uint32(an)>>(uint(cu)%32))&B)+uint32(_consts[243]))
el= *_i32(a,uint32(int32(uint32(an)>>(uint(cx)%32))&B)+uint32(_consts[244]))
em= *_i32(a,uint32(int32(uint32(an)>>(uint(cy)%32))&B)+uint32(_consts[237]))
cz=ef^eg^eh^ei^ej^ek^el^em
ba=al+8
if uint32(ba)<uint32(cs+n){ct=cz
al=ba
goto ba
}
cA=cz
cB=ba
goto a9
M:en=int32(*_u8(a,uint32(ao)))
eo= *_i32(a,uint32((en^P&255)<<2)+uint32(_consts[237]))
cC=1
cD=ao+cC
bb=eo^int32(uint32(P)>>8)
cE=C-cC
goto N
I:bi=1
*_i32(a,uint32(f))=ar+bi
*_i32(a,uint32(i))=be+bi
return bi
B:if e&7==0{goto bb
}
ex=int32(*_u8(a,uint32(e)))
ey= *_i32(a,uint32((ex^av&255)<<2)+uint32(_consts[237]))
bl=ey^int32(uint32(av)>>8)
cO=e+1
if cO&7==0{goto bc
}
ez=int32(*_u8(a,uint32(e)+1))
cP=2
eA= *_i32(a,uint32((ez^bl&255)<<(uint(cP)%32))+uint32(_consts[237]))
bm=eA^int32(uint32(bl)>>8)
cQ=e+cP
if cQ&7==0{goto bd
}
eB=int32(*_u8(a,uint32(e)+2))
eC= *_i32(a,uint32((eB^bm&255)<<2)+uint32(_consts[237]))
bn=eC^int32(uint32(bm)>>8)
cR=e+3
if cR&7==0{goto be
}
eD=int32(*_u8(a,uint32(e)+3))
eE= *_i32(a,uint32((eD^bn&255)<<2)+uint32(_consts[237]))
bo=eE^int32(uint32(bn)>>8)
cS=e+4
if cS&7==0{goto bf
}
eF=int32(*_u8(a,uint32(e)+4))
eG= *_i32(a,uint32((eF^bo&255)<<2)+uint32(_consts[237]))
bp=eG^int32(uint32(bo)>>8)
cT=e+5
if cT&7==0{goto bg
}
eH=int32(*_u8(a,uint32(e)+5))
eI= *_i32(a,uint32((eH^bp&255)<<2)+uint32(_consts[237]))
bq=eI^int32(uint32(bp)>>8)
cU=e+6
if cU&7==0{goto bh
}
eJ=int32(*_u8(a,uint32(e)+6))
eK= *_i32(a,uint32((eJ^bq&255)<<2)+uint32(_consts[237]))
br=eK^int32(uint32(bq)>>8)
cV=7
cW=e+cV
if cW&cV==0{goto bi
}
eL=int32(*_u8(a,uint32(e)+7))
eM= *_i32(a,uint32((eL^br&255)<<2)+uint32(_consts[237]))
bs=8
u=o-bs
v=eM^int32(uint32(br)>>(uint(bs)%32))
p=e+bs
b:cX=u& -8
if cX!=0{goto bj
}
c5=v
c6=p
bk:az=c6
I=u&7
V=c5
goto C
bb:u=o
v=av
p=e
goto b
bc:u=o-1
v=bl
p=cO
goto b
bd:u=o-2
v=bm
p=cQ
goto b
be:u=o-3
v=bn
p=cR
goto b
bf:u=o-4
v=bo
p=cS
goto b
bg:u=o-5
v=bp
p=cT
goto b
bh:u=o-6
v=bq
p=cU
goto b
bi:u=o-7
v=br
p=cW
goto b
bj:cY=v
aw=p
bl:eN= *_i32(a,uint32(aw))
ax=eN^cY
cZ=6
H=1020
eO= *_i32(a,uint32(int32(uint32(ax)>>(uint(cZ)%32))&H)+uint32(_consts[238]))
c0=255
c1=2
eP= *_i32(a,uint32(ax&c0<<(uint(c1)%32))+uint32(_consts[239]))
c2=14
eQ= *_i32(a,uint32(int32(uint32(ax)>>(uint(c2)%32))&H)+uint32(_consts[240]))
c3=22
eR= *_i32(a,uint32(int32(uint32(ax)>>(uint(c3)%32))&H)+uint32(_consts[241]))
ay= *_i32(a,uint32(aw+4))
eS= *_i32(a,uint32(ay&c0<<(uint(c1)%32))+uint32(_consts[242]))
eT= *_i32(a,uint32(int32(uint32(ay)>>(uint(cZ)%32))&H)+uint32(_consts[243]))
eU= *_i32(a,uint32(int32(uint32(ay)>>(uint(c2)%32))&H)+uint32(_consts[244]))
eV= *_i32(a,uint32(int32(uint32(ay)>>(uint(c3)%32))&H)+uint32(_consts[237]))
c4=eO^eP^eQ^eR^eS^eT^eU^eV
bt=aw+8
if uint32(bt)<uint32(cX+p){cY=c4
aw=bt
goto bl
}
c5=c4
c6=bt
goto bk
D:eW=int32(*_u8(a,uint32(az)))
eX= *_i32(a,uint32((eW^V&255)<<2)+uint32(_consts[237]))
c7=1
c8=az+c7
bu=eX^int32(uint32(V)>>8)
c9=I-c7
goto E
}
func Fn37913(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aX,cD,b,cE,cF,al,x,S,c,t,aY,E,F,aZ,T,a0 int32
var a1,z,a2,i,am,an,a3,a4,a5,cG,a6,ao,a7,a8,a9,ap int32
var cH,ba,bb,bc,cI,bd,G,u,cJ,v,U,be,cK,V,cL,bf int32
var aq,H,bg,bh,cM,ar,as,cN,bi,I,W,bj,X,A,bk,bl int32
var cO,at,bm,Y,au,cP,bn,Z,cQ,aa,bo,cR,av,B,aw,bp int32
var ab,e,J,bq,cS,K,j,C,cT,k,ax,ay,az,br,bs,bt int32
var cU,bu,aA,bv,bw,bx,aB,cV,by,bz,bA,cW,bB,L,f,cX int32
var bC,cY,bD,cZ,bE,w,bF,c0,ac,c1,c2,bG,c3,bH,bI,aC int32
var aD,D,bJ,bK,c4,bL,bM,d,bN,ad,g,N,bO,c5,l,aE int32
var aF,aG,bP,bQ,bR,c6,bS,aH,bT,bU,bV,aI,c7,bW,bX,bY int32
var c8,bZ,O,n,c9,b0,da,b1,db,b2,aJ,ae,y,b3,dc,af int32
var dd,de,df,ag,b4,b5,dg,b6,aK,dh,ah,ai,b7,di,o,aL int32
var aM,b8,b9,ca,dj,cb,aN,cc,cd,ce,aO,dk,cf,cg,ch,dl int32
var ci,P,p,dm,cj,dn,ck,do,aP,aQ,q,Q,dp,r,aR,aS int32
var cl,cm,cn,dq,co,aT,cp,cq,cr,aU,dr,cs,ct,cu,ds,cv int32
var R,s,dt,cw,du,cx,dv,cy,cz,aV,cA,dw,aj,cB,dx,cC int32
var aW,ak,h int32
_,_,_=cX,dm,dt
aX=0
cD=m.G0
b=cD-16
m.G0=b
if l4&4==aX{goto w
}
cE=int32(*_u8(a,uint32(l2)))
if cE!=46{goto w
}
cF=int32(*_u8(a,uint32(l0)))
if cF!=46{goto l
}
w:al=l4&16
x=l0
S=l1
c=l2
t=l3
aY=aX
H:E=1
F=Fn37912(m,x,S,b+8,l4)
a=m.M
switch F+5{case 0:goto I
default:case 3:h=E
goto a
}
if t==0{goto x
}
a2=int32(*_i8(a,uint32(c)))
if a2<0{goto J
}
v=a2
U=1
K:if 0<v{goto L
}
x:h=base.B2i32(F!=0)
a:m.G0=b+16
return h
M:aD=c
D=T
N:bJ=J-D
bK=Fn37912(m,D,bJ,b+8,l4)
a=m.M
c4= *_i32(a,uint32(b)+8)
bL=D+c4
if bK== -5{aW=aD
ak=bL
goto r
}
bM=bK
d=aD
bN=bL
O:ad=bM
g=d
N=bN
P:bO=1
if g==e{h=bO
goto a
}
c5=int32(*_i8(a,uint32(g)))
if c5<0{goto Q
}
b1=1
*_i32(a,uint32(b)+4)=b1
db=int32(*_i8(a,uint32(g)))
b2=b1
aJ=db
R:if aJ==0{h=bO
goto a
}
ae=b2
y=aJ
S:if al==0{af=y
goto y
}
b3=Fn37841(m,y,1)
a=m.M
if b3!=y{af=b3
goto y
}
dc=Fn37841(m,y,0)
a=m.M
af=dc
y:switch ad+4{case 0:ag=ae
goto s
case 1:goto T
default:}
if ad==y{ag=ae
goto s
}
if ad!=af{goto z
}
ag=ae
s:b4=ag+g
b5=Fn37912(m,N,J-N,b+8,l4)
a=m.M
dg= *_i32(a,uint32(b)+8)
b6=N+dg
if b5== -5{aW=b4
ak=b6
goto r
}
ad=b5
g=b4
N=b6
goto P
l:h=1
goto a
A:bj=Fn37982(m,c,0,t)
a=m.M
if bj!=0{goto U
}
X=t
V:if uint32(X)<uint32(I){h=E
goto a
}
A=c+X
bk=0
bl=base.B2i32(I!=bk)
if X==bk{goto W
}
if I==0{ab=bl
e=A
goto t
}
cO= *(*int32)(unsafe.Add(a,_consts[245]))
at=A
bm=I
Y=cO
X:au=at-1
cP=int32(*_i8(a,uint32(au)))
if 0<=cP{goto Y
}
if Y==0{goto Z
}
Z=Y
aa:cQ= *_i32(a,uint32(Z))
if cQ==0{av=Z
B=au
goto B
}
aa=at-1
ab:bo=aa-1
cR=int32(*_i8(a,uint32(aa)))
if-65<cR{goto ac
}
if uint32(c)<uint32(aa){aa=bo
goto ab
}
ac:av=Z
B=bo+1
B:aw=bm-1
bp=base.B2i32(aw!=0)
if uint32(B)<=uint32(c){ab=bp
e=B
goto t
}
if aw!=0{at=B
bm=aw
Y=av
goto X
}
ab=bp
e=B
t:if ab!=0{h=E
goto a
}
J=x+W
bq=Fn37912(m,J,z-W+1,b+8,l4)
a=m.M
if e!=A{goto ad
}
bI=bq
ae: *_i32(a,uint32(b)+4)=0
aC=bI
C:if aC!=0{goto l
}
if W<2{goto af
}
goto M
ag:aq=1
H=aq
bg=0
bh=aq
ah:cM=Fn37912(m,x+H,z+aq-H,b+8,l4)
a=m.M
switch cM+5{case 0:goto ai
default:case 3:goto l
}
ar=bh
as=bg+1
aj:cN= *_i32(a,uint32(b)+8)
bi=H+cN
if uint32(bi)<=uint32(z){H=bi
bg=as
bh=ar
goto ah
}
I=as
W=ar
goto A
I: *_i32(a,uint32(b)+4)=aY
aZ=1
T=x+aZ
a0=S-aZ
a1=Fn37982(m,T,0,a0)
a=m.M
if a1!=0{goto ak
}
z=a0
al:if z!=0{goto ag
}
I=0
W=1
goto A
ak:z=a1-T
goto al
L:if al==0{V=v
goto D
}
be=Fn37841(m,v,1)
a=m.M
if be!=v{V=be
goto D
}
cK=Fn37841(m,v,0)
a=m.M
V=cK
D:switch F+4{case 0:goto u
case 1:goto am
default:}
if v==F{goto u
}
if F!=V{h=E
goto a
}
u:bf= *_i32(a,uint32(b)+8)
x=x+bf
S=S-bf
c=c+U
t=t-U
aY=U
goto H
J:i=b+12
if c==0{goto an
}
if t==0{goto b
}
am=int32(*_u8(a,uint32(c)))
an=base.I32_extend8_s(am)
if 0<=an{goto ao
}
a3= *(*int32)(unsafe.Add(a,_consts[245]))
if a3!=0{goto ap
}
a4=28255024
*(*int32)(unsafe.Add(a,_consts[245]))=a4
a5=a4
aq:cG= *_i32(a,uint32(a5))
if cG==0{goto ar
}
a6=am-194
if 50<uint32(a6){goto b
}
ao= *_i32(a,uint32(a6<<2)+uint32(_consts[246]))
if uint32(t)<=3{goto as
}
at:a8=int32(*_u8(a,uint32(c)+1))
a9=int32(uint32(a8)>>3)
if 7<uint32(a9-16|(a9+ao>>26)){goto b
}
ap=a8-128|ao<<6
if 0<=ap{goto au
}
cH=int32(*_u8(a,uint32(c)+2))
ba=cH-128
if 63<uint32(ba){goto b
}
bb=ap<<6
bc=ba|bb
if 0<=bb{goto av
}
cI=int32(*_u8(a,uint32(c)+3))
bd=cI-128
if 63<uint32(bd){goto b
}
if i==0{G=4
goto m
}
*_i32(a,uint32(i))=bd|bc<<6
u=4
c:if u<0{goto x
}
cJ= *_i32(a,uint32(b)+12)
v=cJ
U=u
goto K
an:u=0
goto c
m:u=G
goto c
b: *(*int32)(unsafe.Add(a,_consts[247]))=25
G= -1
goto m
ao:if i!=0{goto aw
}
ax:u=base.B2i32(an!=0)
goto c
aw: *_i32(a,uint32(i))=am
goto ax
ap:a5=a3
goto aq
ar:if i==0{G=1
goto m
}
*_i32(a,uint32(i))=an&57343
u=1
goto c
as:a7=6
if ao<<(uint(t*a7-a7)%32)<0{goto b
}
goto at
au:if i==0{G=2
goto m
}
*_i32(a,uint32(i))=ap
u=2
goto c
av:if i==0{G=3
goto m
}
*_i32(a,uint32(i))=bc
u=3
goto c
am:cL=Fn37914(m,x,v,V)
a=m.M
if cL!=0{goto u
}
h=E
goto a
ai:ar=H+1
as=0
goto aj
U:X=bj-c
goto V
W:ab=bl
e=A
goto t
Y:av=Y
B=au
goto B
Z:bn=28255024
*(*int32)(unsafe.Add(a,_consts[245]))=bn
Z=bn
goto aa
ad:cS= *_i32(a,uint32(b)+8)
K=J+cS
j=e
C=bq
ay:cT=int32(*_i8(a,uint32(j)))
if cT<0{goto az
}
bD=1
*_i32(a,uint32(b)+4)=bD
cZ=int32(*_i8(a,uint32(j)))
bE=bD
w=cZ
aA:if w<=0{aC=C
goto C
}
if al==0{ac=w
goto E
}
bF=Fn37841(m,w,1)
a=m.M
if bF!=w{ac=bF
goto E
}
c0=Fn37841(m,w,0)
a=m.M
ac=c0
E:switch C+4{case 0:goto v
case 1:goto aB
default:}
if w==C{goto v
}
if C!=ac{goto l
}
v:bG=Fn37912(m,K,z+T-K,b+8,l4)
a=m.M
c3= *_i32(a,uint32(b)+8)
bH=j+bE
if A!=bH{K=K+c3
j=bH
C=bG
goto ay
}
bI=bG
goto ae
az:k=b+12
ax=A-j
if j==0{goto aC
}
if ax==0{goto d
}
ay=int32(*_u8(a,uint32(j)))
az=base.I32_extend8_s(ay)
if 0<=az{goto aD
}
br= *(*int32)(unsafe.Add(a,_consts[245]))
if br!=0{goto aE
}
bs=28255024
*(*int32)(unsafe.Add(a,_consts[245]))=bs
bt=bs
aF:cU= *_i32(a,uint32(bt))
if cU==0{goto aG
}
bu=ay-194
if 50<uint32(bu){goto d
}
aA= *_i32(a,uint32(bu<<2)+uint32(_consts[246]))
if uint32(ax)<=3{goto aH
}
aI:bw=int32(*_u8(a,uint32(j)+1))
bx=int32(uint32(bw)>>3)
if 7<uint32(bx-16|(bx+aA>>26)){goto d
}
aB=bw-128|aA<<6
if 0<=aB{goto aJ
}
cV=int32(*_u8(a,uint32(j)+2))
by=cV-128
if 63<uint32(by){goto d
}
bz=aB<<6
bA=by|bz
if 0<=bz{goto aK
}
cW=int32(*_u8(a,uint32(j)+3))
bB=cW-128
if 63<uint32(bB){goto d
}
if k==0{L=4
goto n
}
*_i32(a,uint32(k))=bB|bA<<6
f=4
e:cX=base.B2i32(f<0)
if f<0{goto aL
}
bC=f
aM: *_i32(a,uint32(b)+4)=bC
if f<0{aC=C
goto C
}
cY= *_i32(a,uint32(b)+12)
bE=f
w=cY
goto aA
aC:f=0
goto e
n:f=L
goto e
d: *(*int32)(unsafe.Add(a,_consts[247]))=25
L= -1
goto n
aD:if k!=0{goto aN
}
aO:f=base.B2i32(az!=0)
goto e
aN: *_i32(a,uint32(k))=ay
goto aO
aE:bt=br
goto aF
aG:if k==0{L=1
goto n
}
*_i32(a,uint32(k))=az&57343
f=1
goto e
aH:bv=6
if aA<<(uint(ax*bv-bv)%32)<0{goto d
}
goto aI
aJ:if k==0{L=2
goto n
}
*_i32(a,uint32(k))=aB
f=2
goto e
aK:if k==0{L=3
goto n
}
*_i32(a,uint32(k))=bA
f=3
goto e
aL:bC=1
goto aM
aB:c1= *_i32(a,uint32(b)+8)
c2=Fn37914(m,K-c1,w,ac)
a=m.M
if c2!=0{goto v
}
goto l
af:h=0
goto a
aP:h=0
goto a
r:if uint32(ak)<uint32(J){aD=aW
D=ak
goto N
}
goto aP
aQ:aW=aj
ak=cC
goto r
aR:aK=b+4
dh=m.G0
ah=dh-16
m.G0=ah
ai=e-d
if ai==0{goto aS
}
di=int32(*_i8(a,uint32(d)))
if di<0{goto aT
}
*_i32(a,uint32(aK))=1
do=int32(*_i8(a,uint32(d)))
aP=do
F:m.G0=ah+16
if aP<=0{goto aU
}
dw= *_i32(a,uint32(b)+4)
aj=d+dw
G:cB=Fn37912(m,D,bJ,b+8,l4)
a=m.M
dx= *_i32(a,uint32(b)+8)
cC=D+dx
if cB!= -5{bM=cB
d=aj
bN=cC
goto O
}
goto aQ
Q:l=b+12
aE=e-g
if g==0{goto aV
}
if aE==0{goto f
}
aF=int32(*_u8(a,uint32(g)))
aG=base.I32_extend8_s(aF)
if 0<=aG{goto aW
}
bP= *(*int32)(unsafe.Add(a,_consts[245]))
if bP!=0{goto aX
}
bQ=28255024
*(*int32)(unsafe.Add(a,_consts[245]))=bQ
bR=bQ
aY:c6= *_i32(a,uint32(bR))
if c6==0{goto aZ
}
bS=aF-194
if 50<uint32(bS){goto f
}
aH= *_i32(a,uint32(bS<<2)+uint32(_consts[246]))
if uint32(aE)<=3{goto a0
}
a1:bU=int32(*_u8(a,uint32(g)+1))
bV=int32(uint32(bU)>>3)
if 7<uint32(bV-16|(bV+aH>>26)){goto f
}
aI=bU-128|aH<<6
if 0<=aI{goto a2
}
c7=int32(*_u8(a,uint32(g)+2))
bW=c7-128
if 63<uint32(bW){goto f
}
bX=aI<<6
bY=bW|bX
if 0<=bX{goto a3
}
c8=int32(*_u8(a,uint32(g)+3))
bZ=c8-128
if 63<uint32(bZ){goto f
}
if l==0{O=4
goto o
}
*_i32(a,uint32(l))=bZ|bY<<6
n=4
g:c9=base.B2i32(n<0)
if n<0{goto a4
}
b0=n
a5: *_i32(a,uint32(b)+4)=b0
if c9==0{goto a6
}
ae=1
y= -1
goto S
aV:n=0
goto g
o:n=O
goto g
f: *(*int32)(unsafe.Add(a,_consts[247]))=25
O= -1
goto o
aW:if l!=0{goto a7
}
a8:n=base.B2i32(aG!=0)
goto g
a7: *_i32(a,uint32(l))=aF
goto a8
aX:bR=bP
goto aY
aZ:if l==0{O=1
goto o
}
*_i32(a,uint32(l))=aG&57343
n=1
goto g
a0:bT=6
if aH<<(uint(aE*bT-bT)%32)<0{goto f
}
goto a1
a2:if l==0{O=2
goto o
}
*_i32(a,uint32(l))=aI
n=2
goto g
a3:if l==0{O=3
goto o
}
*_i32(a,uint32(l))=bY
n=3
goto g
a4:b0=1
goto a5
a6:da= *_i32(a,uint32(b)+12)
b2=n
aJ=da
goto R
z:goto aR
T:dd= *_i32(a,uint32(b)+8)
de=Fn37914(m,N-dd,y,af)
a=m.M
if de==0{goto z
}
df= *_i32(a,uint32(b)+4)
ag=df
goto s
aS:b7=0
*_i32(a,uint32(aK))=b7
aP=b7
goto F
aT:o=ah+12
if d==0{goto a9
}
if ai==0{goto h
}
aL=int32(*_u8(a,uint32(d)))
aM=base.I32_extend8_s(aL)
if 0<=aM{goto ba
}
b8= *(*int32)(unsafe.Add(a,_consts[245]))
if b8!=0{goto bb
}
b9=28255024
*(*int32)(unsafe.Add(a,_consts[245]))=b9
ca=b9
bc:dj= *_i32(a,uint32(ca))
if dj==0{goto bd
}
cb=aL-194
if 50<uint32(cb){goto h
}
aN= *_i32(a,uint32(cb<<2)+uint32(_consts[246]))
if uint32(ai)<=3{goto be
}
bf:cd=int32(*_u8(a,uint32(d)+1))
ce=int32(uint32(cd)>>3)
if 7<uint32(ce-16|(ce+aN>>26)){goto h
}
aO=cd-128|aN<<6
if 0<=aO{goto bg
}
dk=int32(*_u8(a,uint32(d)+2))
cf=dk-128
if 63<uint32(cf){goto h
}
cg=aO<<6
ch=cf|cg
if 0<=cg{goto bh
}
dl=int32(*_u8(a,uint32(d)+3))
ci=dl-128
if 63<uint32(ci){goto h
}
if o==0{P=4
goto p
}
*_i32(a,uint32(o))=ci|ch<<6
p=4
i:dm=base.B2i32(p<0)
if p<0{goto bi
}
cj=p
bj: *_i32(a,uint32(aK))=cj
dn= *_i32(a,uint32(ah)+12)
if p<0{goto bk
}
ck=dn
bl:aP=ck
goto F
a9:p=0
goto i
p:p=P
goto i
h: *(*int32)(unsafe.Add(a,_consts[247]))=25
P= -1
goto p
ba:if o!=0{goto bm
}
bn:p=base.B2i32(aM!=0)
goto i
bm: *_i32(a,uint32(o))=aL
goto bn
bb:ca=b8
goto bc
bd:if o==0{P=1
goto p
}
*_i32(a,uint32(o))=aM&57343
p=1
goto i
be:cc=6
if aN<<(uint(ai*cc-cc)%32)<0{goto h
}
goto bf
bg:if o==0{P=2
goto p
}
*_i32(a,uint32(o))=aO
p=2
goto i
bh:if o==0{P=3
goto p
}
*_i32(a,uint32(o))=ch
p=3
goto i
bi:cj=1
goto bj
bk:ck= -1
goto bl
aU:aQ=d+1
if aQ!=e{goto bo
}
cA=aQ
bp: *_i32(a,uint32(b)+4)=0
aj=cA
goto G
bo:q=aQ
Q=e-1-d
bq:dp=int32(*_i8(a,uint32(q)))
if dp<0{goto br
}
*_i32(a,uint32(b)+4)=1
dv=int32(*_i8(a,uint32(q)))
cy=dv
bs:if 0<=cy{aj=q
goto G
}
cz=1
aV=q+cz
if aV!=e{q=aV
Q=Q-cz
goto bq
}
cA=aV
goto bp
br:r=b+12
if q==0{goto bt
}
if Q==0{goto j
}
aR=int32(*_u8(a,uint32(q)))
aS=base.I32_extend8_s(aR)
if 0<=aS{goto bu
}
cl= *(*int32)(unsafe.Add(a,_consts[245]))
if cl!=0{goto bv
}
cm=28255024
*(*int32)(unsafe.Add(a,_consts[245]))=cm
cn=cm
bw:dq= *_i32(a,uint32(cn))
if dq==0{goto bx
}
co=aR-194
if 50<uint32(co){goto j
}
aT= *_i32(a,uint32(co<<2)+uint32(_consts[246]))
if uint32(Q)<=3{goto by
}
bz:cq=int32(*_u8(a,uint32(q)+1))
cr=int32(uint32(cq)>>3)
if 7<uint32(cr-16|(cr+aT>>26)){goto j
}
aU=cq-128|aT<<6
if 0<=aU{goto bA
}
dr=int32(*_u8(a,uint32(q)+2))
cs=dr-128
if 63<uint32(cs){goto j
}
ct=aU<<6
cu=cs|ct
if 0<=ct{goto bB
}
ds=int32(*_u8(a,uint32(q)+3))
cv=ds-128
if 63<uint32(cv){goto j
}
if r==0{R=4
goto q
}
*_i32(a,uint32(r))=cv|cu<<6
s=4
k:dt=base.B2i32(s<0)
if s<0{goto bC
}
cw=s
bD: *_i32(a,uint32(b)+4)=cw
du= *_i32(a,uint32(b)+12)
if s<0{goto bE
}
cx=du
bF:cy=cx
goto bs
bt:s=0
goto k
q:s=R
goto k
j: *(*int32)(unsafe.Add(a,_consts[247]))=25
R= -1
goto q
bu:if r!=0{goto bG
}
bH:s=base.B2i32(aS!=0)
goto k
bG: *_i32(a,uint32(r))=aR
goto bH
bv:cn=cl
goto bw
bx:if r==0{R=1
goto q
}
*_i32(a,uint32(r))=aS&57343
s=1
goto k
by:cp=6
if aT<<(uint(Q*cp-cp)%32)<0{goto j
}
goto bz
bA:if r==0{R=2
goto q
}
*_i32(a,uint32(r))=aU
s=2
goto k
bB:if r==0{R=3
goto q
}
*_i32(a,uint32(r))=cu
s=3
goto k
bC:cw=1
goto bD
bE:cx= -1
goto bF
}
func Fn38023(m*base.Module,l0 int32){a:=m.M
var y,B,C,d,z,c,aI,h,aJ,j,D,aK,aL,r,Q,R int32
var S,T,U,k,s,E,t,V,W,X,Y,f,Z,aa,aM,aN int32
var aO,aP,F,G,e,b,p,aQ,aR,aS,ab,aT,ac,ad,aU,aV int32
var A,u,l,H,aW,aX,v,ae,af,ag,ah,ai,n,w,I,x int32
var aj,ak,g,al,am,aY,aZ,a0,a1,J,K,i,L,an,ao,ap int32
var a2,N,aq,ar,q,O,as,at,au,a3,P,o,a4,av,aw,ax int32
var ay,az,aA,aB,aC,aD,aE,aF,a5,a6,aG,aH int32
_,_,_,_,_,_,_=aK,aN,aR,aU,aW,aZ,a5
if l0==0{goto b
}
y=l0-8
B= *_i32(a,uint32(l0-4))
C=B& -8
d=y+C
if B&1!=0{e=C
b=y
goto a
}
if B&2==0{goto b
}
z= *_i32(a,uint32(y))
c=y-z
aI= *(*int32)(unsafe.Add(a,_consts[248]))
if uint32(c)<uint32(aI){goto b
}
h=C+z
aJ= *(*int32)(unsafe.Add(a,_consts[249]))
if aJ!=c{goto h
}
X= *_i32(a,uint32(d)+4)
Y=3
if X&Y!=Y{e=h
b=c
goto a
}
*_i32(a,uint32(d)+4)=X& -2
*(*int32)(unsafe.Add(a,_consts[250]))=h
*_i32(a,uint32(d))=h
*_i32(a,uint32(c)+4)=h|1
return
b:return
a:if uint32(d)<=uint32(b){goto b
}
p= *_i32(a,uint32(d)+4)
if p&1==0{goto b
}
if p&2==0{goto i
}
*_i32(a,uint32(d)+4)=p& -2
*_i32(a,uint32(e+b))=e
*_i32(a,uint32(b)+4)=e|1
i=e
j:if uint32(i)<=255{goto k
}
if uint32(i)<=16777215{goto l
}
q=31
m: *_i32(a,uint32(b)+28)=q
*_i64(a,uint32(b)+16)=0
O=q<<2
as= *(*int32)(unsafe.Add(a,_consts[251]))
at=int32(1)<<(uint(q)%32)
if as&at==0{goto n
}
if q!=31{goto o
}
au=0
p:a3= *_i32(a,uint32(O)+uint32(_consts[252]))
P=i<<(uint(au)%32)
o=a3
q:a4= *_i32(a,uint32(o)+4)
if a4&-8==i{goto r
}
av=o+int32(uint32(P)>>29)&4
aw= *_i32(a,uint32(av)+16)
if aw!=0{P=P<<1
o=aw
goto q
}
*_i32(a,uint32(av+16))=b
ax=24
ay=o
az=8
s:aB=az
aC=ax
aD=b
aE=ay
aF=b
t: *_i32(a,uint32(aC+b))=aE
*_i32(a,uint32(b)+12)=aD
*_i32(a,uint32(aB+b))=aF
a5=28257644
a6= *(*int32)(unsafe.Add(a,_consts[253]))
aG=a6-1
if aG!=0{goto u
}
aH= -1
v: *(*int32)(unsafe.Add(a,_consts[253]))=aH
goto b
d:if r==0{e=h
b=c
goto a
}
Z= *_i32(a,uint32(c)+28)
aa=Z<<2
aM= *_i32(a,uint32(aa)+uint32(_consts[252]))
if aM==c{goto w
}
aP= *_i32(a,uint32(r)+16)
if c==aP{goto x
}
*_i32(a,uint32(r)+20)=f
y:if f==0{e=h
b=c
goto a
}
z: *_i32(a,uint32(f)+24)=r
F= *_i32(a,uint32(c)+16)
if F!=0{goto A
}
B:G= *_i32(a,uint32(c)+20)
if G==0{e=h
b=c
goto a
}
*_i32(a,uint32(f)+20)=G
*_i32(a,uint32(G)+24)=f
e=h
b=c
goto a
C:f=0
goto d
D: *_i32(a,uint32(j)+8)=D
*_i32(a,uint32(D)+12)=j
e=h
b=c
goto a
h:j= *_i32(a,uint32(c)+12)
if uint32(z)<=255{goto E
}
r= *_i32(a,uint32(c)+24)
if j!=c{goto F
}
R= *_i32(a,uint32(c)+20)
if R!=0{goto G
}
S= *_i32(a,uint32(c)+16)
if S==0{goto C
}
T=S
U=c+16
H:s=T
t=U
k=s
E=t
f:V= *_i32(a,uint32(k)+20)
if V!=0{s=V
t=k+20
k=s
E=t
goto f
}
W= *_i32(a,uint32(k)+16)
if W!=0{s=W
t=k+16
k=s
E=t
goto f
}
*_i32(a,uint32(E))=0
f=k
goto d
E:D= *_i32(a,uint32(c)+8)
if j!=D{goto D
}
aK=28257612
aL= *(*int32)(unsafe.Add(a,_consts[254]))
*(*int32)(unsafe.Add(a,_consts[254]))=aL&base.I32_rotl(int32(-2),int32(uint32(z)>>3))
e=h
b=c
goto a
F:Q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(Q)+12)=j
*_i32(a,uint32(j)+8)=Q
f=j
goto d
G:T=R
U=c+20
goto H
w: *_i32(a,uint32(aa)+uint32(_consts[252]))=f
if f!=0{goto z
}
aN=28257616
aO= *(*int32)(unsafe.Add(a,_consts[251]))
*(*int32)(unsafe.Add(a,_consts[251]))=aO&base.I32_rotl(int32(-2),Z)
e=h
b=c
goto a
x: *_i32(a,uint32(r)+16)=f
goto y
A: *_i32(a,uint32(f)+16)=F
*_i32(a,uint32(F)+24)=f
goto B
c: *_i32(a,uint32(u+b))=u
*_i32(a,uint32(b)+4)=u|1
if b!=ad{i=u
goto j
}
*(*int32)(unsafe.Add(a,_consts[250]))=u
return
e:if v==0{goto c
}
al= *_i32(a,uint32(d)+28)
am=al<<2
aY= *_i32(a,uint32(am)+uint32(_consts[252]))
if aY==d{goto I
}
a1= *_i32(a,uint32(v)+16)
if d==a1{goto J
}
*_i32(a,uint32(v)+20)=g
K:if g==0{goto c
}
L: *_i32(a,uint32(g)+24)=v
J= *_i32(a,uint32(d)+16)
if J!=0{goto M
}
N:K= *_i32(a,uint32(d)+20)
if K==0{goto c
}
*_i32(a,uint32(g)+20)=K
*_i32(a,uint32(K)+24)=g
goto c
O:g=0
goto e
i:aQ= *(*int32)(unsafe.Add(a,_consts[255]))
if aQ==d{goto P
}
ad= *(*int32)(unsafe.Add(a,_consts[249]))
if ad==d{goto Q
}
u=p&-8+e
l= *_i32(a,uint32(d)+12)
if uint32(p)<=255{goto R
}
v= *_i32(a,uint32(d)+24)
if l!=d{goto S
}
af= *_i32(a,uint32(d)+20)
if af!=0{goto T
}
ag= *_i32(a,uint32(d)+16)
if ag==0{goto O
}
ah=ag
ai=d+16
U:w=ah
x=ai
n=w
I=x
g:aj= *_i32(a,uint32(n)+20)
if aj!=0{w=aj
x=n+20
n=w
I=x
goto g
}
ak= *_i32(a,uint32(n)+16)
if ak!=0{w=ak
x=n+16
n=w
I=x
goto g
}
*_i32(a,uint32(I))=0
g=n
goto e
P: *(*int32)(unsafe.Add(a,_consts[255]))=b
aR=28257624
aS= *(*int32)(unsafe.Add(a,_consts[256]))
ab=aS+e
*(*int32)(unsafe.Add(a,_consts[256]))=ab
*_i32(a,uint32(b)+4)=ab|1
aT= *(*int32)(unsafe.Add(a,_consts[249]))
if b!=aT{goto b
}
ac=0
*(*int32)(unsafe.Add(a,_consts[250]))=ac
*(*int32)(unsafe.Add(a,_consts[249]))=ac
return
Q: *(*int32)(unsafe.Add(a,_consts[249]))=b
aU=28257620
aV= *(*int32)(unsafe.Add(a,_consts[250]))
A=aV+e
*(*int32)(unsafe.Add(a,_consts[250]))=A
*_i32(a,uint32(b)+4)=A|1
*_i32(a,uint32(A+b))=A
return
R:H= *_i32(a,uint32(d)+8)
if H!=l{*_i32(a,uint32(l)+8)=H
*_i32(a,uint32(H)+12)=l
goto c
}
aW=28257612
aX= *(*int32)(unsafe.Add(a,_consts[254]))
*(*int32)(unsafe.Add(a,_consts[254]))=aX&base.I32_rotl(int32(-2),int32(uint32(p)>>3))
goto c
S:ae= *_i32(a,uint32(d)+8)
*_i32(a,uint32(ae)+12)=l
*_i32(a,uint32(l)+8)=ae
g=l
goto e
T:ah=af
ai=d+20
goto U
I: *_i32(a,uint32(am)+uint32(_consts[252]))=g
if g!=0{goto L
}
aZ=28257616
a0= *(*int32)(unsafe.Add(a,_consts[251]))
*(*int32)(unsafe.Add(a,_consts[251]))=a0&base.I32_rotl(int32(-2),al)
goto c
J: *_i32(a,uint32(v)+16)=g
goto K
M: *_i32(a,uint32(g)+16)=J
*_i32(a,uint32(J)+24)=g
goto N
k:L=i&248
an=L+28257652
ao= *(*int32)(unsafe.Add(a,_consts[254]))
ap=int32(1)<<(uint(int32(uint32(i)>>3))%32)
if ao&ap==0{goto V
}
a2= *_i32(a,uint32(L)+uint32(_consts[257]))
N=a2
W: *_i32(a,uint32(N)+12)=b
*_i32(a,uint32(L)+uint32(_consts[257]))=b
*_i32(a,uint32(b)+12)=an
*_i32(a,uint32(b)+8)=N
return
V: *(*int32)(unsafe.Add(a,_consts[254]))=int32(int64(ap)|int64(ao))
N=an
goto W
l:aq=base.I32_clz(int32(uint32(i)>>8))
ar=1
q=int32(uint32(i)>>(uint(38-aq)%32))&ar|aq<<(uint(ar)%32)^62
goto m
r:aA= *_i32(a,uint32(o)+8)
*_i32(a,uint32(aA)+12)=b
*_i32(a,uint32(o)+8)=b
aB=24
aC=8
aD=o
aE=aA
aF=0
goto t
n: *_i32(a,uint32(O)+uint32(_consts[252]))=b
*(*int32)(unsafe.Add(a,_consts[251]))=int32(int64(as)|int64(at))
ax=24
ay=O+28257916
az=8
goto s
o:au=25-int32(uint32(q)>>1)
goto p
u:aH=aG
goto v
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
