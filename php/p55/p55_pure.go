//go:build !arm64 && !amd64

package p55
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p54"
"math"
"unsafe"
)
func Fn352(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var dR,n,c,E,jm,ab,jn,b,jo,aE,dS,dT,aF,aG,dU,bS int32
var bT,g,h,e,bU,dV,p,bV,bW,aH,o,aI,jp,jq,dW,d int32
var f,aJ,bX,aK,dX,dY,dZ,jr,d0,js,jt,bY,ju,jv,d1,jw int32
var aL,bZ,aM,d2,d3,d4,F,d5,jx,d6,d7,d8,b0,b1,jy,jz int32
var jA,jB,b2,aN,aO,b3,b4,b5,b6,d9,jC,ea,jD,eb,b7,ec int32
var ed,ee,ef,eg,b8,b9,aP,aQ,ca,cb,cc,cd,eh,jE,ei,jF int32
var ej,ce,ek,el,em,en,eo,cf,cg,aR,aS,ch,ci,cj,ck,ep int32
var jG,eq,jH,er,cl,es,et,eu,ev,ew,cm,cn,aT,aU,co,cp int32
var cq,cr,ex,jI,ey,jJ,ez,cs,eA,eB,eC,eD,eE,ct,jK,jL int32
var aV,eF,aW,eG,eH,w,eI,jM,eJ,jN,eK,cu,eL,cv,cw,jO int32
var jP,jQ,G,H,eM,aX,eN,jR,eO,eP,eQ,eR,eS,eT,cx,jS int32
var eU,eV,cy,eW,eX,eY,cz,ac,eZ,jT,jU,jV,ad,e0,aY,e1 int32
var e2,e3,I,e4,jW,e5,e6,e7,cA,cB,jX,jY,jZ,j0,aZ,j1 int32
var e8,e9,cC,ae,j2,a0,a1,cD,cE,cF,cG,cH,fa,j3,fb,j4 int32
var fc,cI,fd,cJ,fe,j5,j6,j7,j8,af,ff,a2,fg,fh,fi,J int32
var fj,j9,fk,fl,fm,a3,cK,ka,kb,kc,kd,ke,kf,ag,fn,a4 int32
var fo,fp,fq,s,fr,kg,fs,kh,ft,ki,fu,a5,fv,cL,cM,kj int32
var kk,kl,km,kn,ko,kp,kq,fw,a6,fx,fy,fz,kr,fA,a7,fB int32
var fC,fD,ks,fE,x,cN,kt,fF,fG,a8,cO,fH,ku,kv,kw,cP int32
var fI,kx,fJ,a9,fK,fL,fM,K,fN,ky,fO,fP,fQ,ba,cQ,kz int32
var kA,kB,kC,kD,fR,bb,fS,fT,fU,L,fV,kE,fW,fX,fY,bc int32
var cR,kF,kG,kH,kI,kJ,fZ,bd,f0,f1,f2,q,f3,kK,f4,kL int32
var f5,kM,f6,kN,f7,kO,f8,z,f9,cS,cT,kP,kQ,kR,ga,kS int32
var kT,gb,be,gc,gd,ge,y,gf,kU,gg,kV,gh,bf,gi,cU,cV int32
var kW,kX,kY,gj,kZ,N,ah,gk,k0,k1,k2,bg,gl,k3,k4,gm int32
var bh,gn,gp,k5,k6,k7,gq,k8,gr,k9,ai,gs,bi,gt,gu,gv int32
var t,gw,la,gx,lb,gy,lc,gz,bj,gA,cW,cX,ld,le,lf,gB int32
var lg,bk,gC,gD,gE,O,gF,lh,gG,gH,gI,cY,cZ,li,lj,lk int32
var bl,ll,lm,bm,gJ,gK,gL,c0,gM,c1,ln,lo,lp,lq,bn,lr int32
var ls,lt,lu,lv,bo,lw,lx,gN,gO,ly,lz,P,gP,lA,gQ,gR int32
var gS,c2,c3,lB,lC,lD,lE,Q,gT,lF,gU,gV,gW,c4,c5,lG int32
var lH,lI,lJ,lK,lL,lM,gX,i,j,k,l,c6,c7,c8,c9,da int32
var gY,gZ,lN,db,g0,dc,g1,bp,bq,g2,br,bs,bt,lO,lP,aj int32
var lQ,g3,g4,g5,g6,g7,lR,ak,R,S,T,g8,bu,lS,dd,g9 int32
var ha,bv,hb,hc,lT,hd,lU,A,B,U,lV,lW,lX,lY,he,hf int32
var hg,de,lZ,l4,df,dg,l5,dh,hh,hi,di,hj,l6,l7,l8,l9 int32
var hk,hl,dj,dk,ma,mb,mc int32
var bw,hm,C,r,hn,md,ho,me,hp,al,mf,hq,dl,hr,hs,bx int64
var ht,hu,mg,am,mh,hv,dm,hw,hx,an,hy,hz,mi,hA,mj,ao int64
var hB,hC,dn,hD,hE,hF,by,do,hG,hH,hI,ap,mk,hJ,dp,hK int64
var hL,bz,hM,hN,ml,bA,mm,dq,hO,hP,aq,hQ,hR,mn,hS,hT int64
var mo,bB,dr,hU,ar,as,hV,ds,hW,hX,hY,hZ,bC,dt,du,h0 int64
var h1,dv,at,h2,dw,h3,h4,h5,dx,u,dy,v,mp,mq,dz,mr int64
var ms,h6,mt,au,h7,D,dA,mu,mv,mw,V,h8,h9,ia,dB,W int64
var bD,ib,ic,id,av,bE,bF,ie,ig,aw,ih,ii,dC,bG,ij,ik int64
var ax,ay,X,az,dD,il,im,in,bH,io,ip,iq,ir,dE,is,it int64
var aA,mx,my,iu,mz,dF,iv,mA,mB,iw,ix,iy,iz,iA,iB,mC int64
var iC,iD,mD,iE,iF,mE,bI,Y,iG,iH,iI,mF,aB,iJ,iK,iL int64
var iM,iN,iO,iP,iQ,mG,iR,bJ,mH,mI,mJ,mK,mL,mM,mN,iS int64
var mO,mP,mQ,mR,iT,dG,mS,mT,mU,mV,mW,mX,mY,iU,bK,iV int64
var mZ,m0,m1,m2,m3,m4,m5,m6,m7,Z,bL,bM,iW,aC,m8,dH int64
var iX,iY,dI,iZ,dJ,bN,i0,i1,aa,m9,i2,i3,dK,dL,bO,i4 int64
var dM,i5,i6,i7,aD,na,i8,i9,bP,dN,bQ,ja,jb,jc,jd,je int64
var dO,jf,jg,jh,ji,jj,jk,jl,bR,dP,dQ,nb,nc,nd int64
var ne,nf float64
dR=0
bw=0
n=m.G0
c=n+ -64
m.G0=c
*_i32(a,uint32(c)+60)=l1
*_i64(a,uint32(c)+8)=bw
*_i64(a,uint32(c)+16)=bw
*_i64(a,uint32(c)+24)=bw
*_i64(a,uint32(c)+32)=bw
*_i32(a,uint32(c)+40)=dR
E= *(*int32)(unsafe.Add(a,_consts[0]))
jm=int32(*(*uint8)(unsafe.Add(a,_consts[1])))
ab=Fn11435(m)
a=m.M
jn=m.ExcPending
if jn!=0{goto a
}
hm=0
*_i64(a,uint32(ab))=hm
*_i64(a,uint32(ab)+8)=hm
*_i32(a,uint32(c)+44)=ab
b=Fn368(m)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
*_i64(a,uint32(b)+212)=0
C= -9999999
*_i64(a,uint32(b)+16)=C
*_i64(a,uint32(b))=C
aE= -9999999
*_i32(a,uint32(b)+68)=aE
*_i32(a,uint32(b)+56)=aE
*_i64(a,uint32(b)+48)=C
*_i64(a,uint32(b)+40)=C
*_i64(a,uint32(b)+32)=C
*_i64(a,uint32(b)+24)=C
*_i64(a,uint32(b)+8)=C
*_i32(a,uint32(c)+48)=b
*_i32(a,uint32(c)+52)=l3
dS=int32(*_u8(a,uint32(l0)))
if dS!=0{goto ak
}
aj= -9999999
lQ=int32(*_u8(a,uint32(l1)))
if lQ==0{A=aj
B=aj
U=aE
goto i
}
g3=l0
g4=l1
g5=aj
g6=aj
g7=aj
al:Fn353(m,n+-56,538,9146152,l1,g4)
a=m.M
lR=m.ExcPending
if lR!=0{goto a
}
ak=g3
R=g5
S=g7
T=g6
j:g8=int32(*_u8(a,uint32(ak)))
if g8==0{A=R
B=S
U=T
goto i
}
bu=b+24
lS= *_i32(a,uint32(c)+60)
dd=ak
g9=g8
am:if E==0{goto k
}
ha=int32(*_u8(a,uint32(E)))
if ha==0{goto k
}
bv=E+4
hb=ha
an:if g9&255!=hb&255{goto ao
}
lT= *_i32(a,uint32(bv))
switch lT{case 0:goto d
default:case 23:goto ap
case 24:goto aq
}
k:Fn353(m,c+8,539,8525125,l1,lS)
a=m.M
lU=m.ExcPending
if lU!=0{goto a
}
A=R
B=S
U=T
i:iV= *_i64(a,uint32(b)+32)
mZ= *_i64(a,uint32(b)+24)
if mZ== -9999999{goto ar
}
as:if iV== -9999999{goto at
}
au:m2= *_i64(a,uint32(b)+40)
if m2== -9999999{goto av
}
aw:m3= *_i64(a,uint32(b)+48)
if m3!= -9999999{goto t
}
*_i64(a,uint32(b)+48)=0
t:m4= *_i64(a,uint32(b))
if m4!= -9999999{goto ax
}
ay:if U== -9999999{goto u
}
m5= *_i64(a,uint32(b))
if m5!= -9999999{goto v
}
m6= *_i64(a,uint32(b)+8)
if m6!= -9999999{goto v
}
m7= *_i64(a,uint32(b)+16)
if m7== -9999999{goto az
}
v:lX= *_i32(a,uint32(c)+60)
Fn353(m,c+8,549,9023987,l1,lX)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
az:if A== -9999999{goto aA
}
he=A
aB:if B== -9999999{goto aC
}
hf=B
aD:Z=base.I64_extend_i32_s(U)
bL=base.I64_rem_s(Z,int64(100))
bM=base.I64_rem_s(Z,int64(400))
iW=Z&3
if iW==0{goto aE
}
aF:de=9854432
w: *_i64(a,uint32(b))=Z
aC=7
m8=int64(*_i32(a,uint32(de)+4))
dH=63
iX=bL>>(uint(dH)%64)&100+bL
lZ=base.I32_div_u_s(base.I32_wrap_i64(bM>>(uint(dH)%64)&400+bM)&65535,int32(100))
iY=base.I64_rem_s(m8+(iX+int64(uint64(iX)>>2)-base.I64_extend_i32_u(lZ<<1))+aC,aC)
dI=iY>>(uint(dH)%64)&aC+iY
if 4<dI{goto aG
}
iZ=dI
aH:dJ=base.I64_extend_i32_s(he)*aC+base.I64_extend_i32_s(hf)-iZ-6
bN=0
if dJ<=bN{goto aI
}
dg=base.B2i32(iW==bN)&(base.B2i32(bM==bN)|base.B2i32(bL!=bN))
bO=dJ
i4=Z
aJ:if dg!=0{goto aK
}
dM=365
aL:if uint64(dM)<uint64(bO){goto aM
}
hh=dg
bQ=bO
aN:ja=1
if 32<=bQ{goto aO
}
jg=ja
jh=bQ
aP: *_i64(a,uint32(b+8))=jg
*_i64(a,uint32(b+16))=jh
x:ji= *_i64(a,uint32(b)+24)
if ji== -9999999{goto e
}
jj= *_i64(a,uint32(b)+32)
if jj== -9999999{goto e
}
jk= *_i64(a,uint32(b)+40)
if jk== -9999999{goto e
}
jl=60
if base.B2i32(uint64(ji)<24)&base.B2i32(uint64(jj)<uint64(jl))&base.B2i32(uint64(jk)<uint64(jl))!=0{goto e
}
l8= *_i32(a,uint32(c)+60)
Fn354(m,c+8,258,9018518,l1,l8)
a=m.M
l9=m.ExcPending
if l9!=0{goto a
}
e:bR= *_i64(a,uint32(b))
if bR== -9999999{goto f
}
dP= *_i64(a,uint32(b)+8)
if dP== -9999999{goto f
}
dQ= *_i64(a,uint32(b)+16)
if dQ== -9999999{goto f
}
hk=0
if uint64(dP-13)<18446744073709551604{dk=hk
goto y
}
if dQ<=0{dk=hk
goto y
}
if bR&3==0{goto aQ
}
aR:dj=9854304
z:nd=int64(*_i32(a,uint32(dj+base.I32_wrap_i64(dP)<<2)))
dk=base.B2i32(dQ<=nd)
y:if dk!=0{goto f
}
ma= *_i32(a,uint32(c)+60)
Fn354(m,c+8,259,9018490,l1,ma)
a=m.M
mb=m.ExcPending
if mb!=0{goto a
}
f:if l2!=0{goto aS
}
Fn378(m,ab)
a=m.M
mc=m.ExcPending
if mc!=0{goto a
}
aT:m.G0=c- -64
return b
a:return 0
ak:dT=E+4
aF=b+24
aG=jm&255
dU= -9999999
bS=l0
bT=dR
g=dU
h=dU
e=aE
bU=dS
aU:dV= *_i32(a,uint32(c)+60)
p=dV
bV=0
bW=bU
aH=bS
aV:o=int32(*_u8(a,uint32(p)))
if o==0{goto aW
}
if aG==0{goto aX
}
aI=bW&255
jp=base.B2i32(aI==aG)
if(bV|jp)&1!=0{goto aY
}
aZ:if o!=aI{goto a0
}
a1:dW=p+1
*_i32(a,uint32(c)+60)=dW
db=dW
g0=0
a2:dc=aH+1
g1=int32(*_u8(a,uint32(dc)))
if g1!=0{p=db
bV=g0
bW=g1
aH=dc
goto aV
}
bp=dc
bq=db
g2=bT
br=g
bs=h
bt=e
a3:lO=int32(*_u8(a,uint32(bq)))
if lO==0{ak=bp
R=br
S=bs
T=bt
goto j
}
if g2&1==0{goto a4
}
Fn354(m,n+-56,282,9146152,l1,bq)
a=m.M
lP=m.ExcPending
if lP!=0{goto a
}
ak=bp
R=br
S=bs
T=bt
goto j
aW:ak=aH
R=g
S=h
T=e
goto j
A:if E==0{goto l
}
bX=int32(*_u8(a,uint32(E)))
if bX==0{goto l
}
r=base.I64_extend_i32_u(o)
aK=dT
dX=bX
a5:dY=255
if dX&dY!=aJ&dY{goto a6
}
jr= *_i32(a,uint32(aK))
switch jr{case 0:c6=1
c7=f
c8=g
c9=h
da=e
goto a7
case 1:goto a8
case 2,3:goto a9
case 4:goto ba
default:case 6:goto bb
case 7:goto bc
case 9:goto bd
case 10:goto be
case 11,12:goto bf
case 13,14:goto bg
case 16:goto bh
case 17:goto bi
case 18:goto bj
case 19:goto bk
case 20,21:goto bl
case 22:goto bm
case 23:goto bn
case 24:goto bo
case 25:goto bp
case 26:goto bq
case 27:goto br
case 28,29:goto bs
case 30,31:goto bt
case 32:goto bu
case 33:goto bv
case 34:goto bw
case 36:goto bx
case 37:goto by
case 38:goto bz
case 39:goto bA
case 40:goto bB
}
l:if o!=aJ&255{goto bC
}
gX=p
bD: *_i32(a,uint32(c)+60)=gX+1
i=f
j=g
k=h
l=e
b:c6=bT
c7=i
c8=j
c9=k
da=l
a7:gY=c7+1
gZ=int32(*_u8(a,uint32(c7)+1))
if gZ!=0{bS=gY
bT=c6
g=c8
h=c9
e=da
bU=gZ
goto aU
}
lN= *_i32(a,uint32(c)+60)
bp=gY
bq=lN
g2=c6
br=c8
bs=c9
bt=da
goto a3
aX:d=dV
f=bS
aJ=bU
goto A
B:d=p
f=aH
aJ=bW
goto A
bE:if aI==aG{db=p
g0=1
goto a2
}
goto B
aY:if bV&1==0{goto bE
}
if aI!=aG{goto B
}
goto aZ
a0:Fn353(m,n+-56,548,9002330,l1,p)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
goto a1
a6:dZ=int32(*_u8(a,uint32(aK+4)))
if dZ!=0{aK=aK+8
dX=dZ
goto a5
}
goto l
bF: *_i32(a,uint32(b)+184)=1
i=f
j=g
k=h
l=e
goto b
C:Fn353(m,n+-56,527,9004364,l1,d)
a=m.M
lK=m.ExcPending
if lK!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
D:gT=Q+1
*_i32(a,uint32(c)+60)=gT
lF=int32(*_u8(a,uint32(Q)+1))
if uint32((lF-48)&255)<10{goto bG
}
gV=gT
bH:gW=1
c4=gV-Q
c5=Fn11470(m,gW,c4+gW)
a=m.M
lG=m.ExcPending
if lG!=0{goto a
}
if c4!=0{goto bI
}
bJ:dG=Fn37979(m,c5,0,10)
a=m.M
lH=m.ExcPending
if lH!=0{goto a
}
Fn11415(m,c5)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
*_i64(a,uint32(b)+24)=dG
if dG== -9999999{goto C
}
if dG<13{goto bF
}
Fn353(m,n+-56,528,9411113,l1,d)
a=m.M
lJ=m.ExcPending
if lJ!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bK:Q=fz-1
goto D
E:Fn353(m,n+-56,527,9004364,l1,d)
a=m.M
lE=m.ExcPending
if lE!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
F:gP=P+1
*_i32(a,uint32(c)+60)=gP
lA=int32(*_u8(a,uint32(P)+1))
if uint32((lA-48)&255)<10{goto bL
}
gR=gP
bM:gS=1
c2=gR-P
c3=Fn11470(m,gS,c2+gS)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
if c2!=0{goto bN
}
bO:iT=Fn37979(m,c3,0,10)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
Fn11415(m,c3)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
*_i64(a,uint32(b)+24)=iT
if iT== -9999999{goto E
}
*_i32(a,uint32(b)+184)=1
i=f
j=g
k=h
l=e
goto b
bP:P=fD-1
goto F
bv:switch o-43{case 0,2:goto bQ
default:}
bR: *_i32(a,uint32(b)+56)= -9999999
Fn353(m,n+-56,547,8583976,l1,d)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bu:mR=Fn335(m,n+-4,b+68,b,n+-60,l3)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
*_u32(a,uint32(b)+56)=uint32(mR)
lu= *_i32(a,uint32(c)+4)
if lu!=0{goto bS
}
*_i32(a,uint32(b)+192)=1
i=f
j=g
k=h
l=e
goto b
ba:if uint32((o-58)&255)<=245{goto bT
}
c0=d
bU:gM=1
*_i32(a,uint32(c)+60)=c0+gM
c1=Fn11470(m,gM,2)
a=m.M
ln=m.ExcPending
if ln!=0{goto a
}
lo=int32(*_u8(a,uint32(c0)))
*_u8(a,uint32(c1))=uint8(lo)
mQ=Fn37979(m,c1,0,10)
a=m.M
lp=m.ExcPending
if lp!=0{goto a
}
Fn11415(m,c1)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
bn=base.I32_wrap_i64(mQ)
if bn!= -9999999{goto bV
}
bW:Fn353(m,n+-56,544,9004713,l1,d)
a=m.M
lr=m.ExcPending
if lr!=0{goto a
}
i=f
j=g
k= -9999999
l=e
goto b
bw:if uint32((o-58)&255)<=245{goto bX
}
O=d
bY:gF=O+1
*_i32(a,uint32(c)+60)=gF
lh=int32(*_u8(a,uint32(O)+1))
if uint32((lh-48)&255)<10{goto bZ
}
gH=gF
b0:gI=1
cY=gH-O
cZ=Fn11470(m,gI,cY+gI)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
if cY!=0{goto b1
}
b2:mP=Fn37979(m,cZ,0,10)
a=m.M
lj=m.ExcPending
if lj!=0{goto a
}
Fn11415(m,cZ)
a=m.M
lk=m.ExcPending
if lk!=0{goto a
}
bl=base.I32_wrap_i64(mP)
if bl!= -9999999{goto b3
}
b4:Fn353(m,n+-56,542,9004759,l1,d)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
i=f
j= -9999999
k=h
l=e
goto b
bB:if uint32((o-58)&255)<=245{goto b5
}
t=d
b6:gw=t+1
*_i32(a,uint32(c)+60)=gw
la=int32(*_u8(a,uint32(t)+1))
if 9<uint32((la-48)&255){bj=gw
goto m
}
gx=t+2
*_i32(a,uint32(c)+60)=gx
lb=int32(*_u8(a,uint32(t)+2))
if 9<uint32((lb-48)&255){bj=gx
goto m
}
gy=t+3
*_i32(a,uint32(c)+60)=gy
lc=int32(*_u8(a,uint32(t)+3))
if 9<uint32((lc-48)&255){bj=gy
goto m
}
gz=t+4
*_i32(a,uint32(c)+60)=gz
bj=gz
m:gA=1
cW=bj-t
cX=Fn11470(m,gA,cW+gA)
a=m.M
ld=m.ExcPending
if ld!=0{goto a
}
if cW!=0{goto b7
}
b8:mO=Fn37979(m,cX,0,10)
a=m.M
le=m.ExcPending
if le!=0{goto a
}
Fn11415(m,cX)
a=m.M
lf=m.ExcPending
if lf!=0{goto a
}
gB=base.I32_wrap_i64(mO)
if gB!= -9999999{goto b9
}
ca:Fn353(m,n+-56,541,9004601,l1,d)
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
i=f
j=g
k=h
l= -9999999
goto b
br:ai=d+1
G: *_i32(a,uint32(c)+60)=ai
gs=ai+1
iS=int64(*_u8(a,uint32(ai)))
if 63<uint64(iS){ai=gs
goto G
}
if int64(1)<<(uint(iS)%64)&1152903916715770369==0{ai=gs
goto G
}
i=f
j=g
k=h
l=e
goto b
be:gq=int32(*_u8(a,uint32(f)+1))
if gq==0{goto cb
}
gr=f+1
if gq!=o{goto cc
}
*_i32(a,uint32(c)+60)=d+1
i=gr
j=g
k=h
l=e
goto b
bm: *_i32(a,uint32(c)+60)=d+1
i=f
j=g
k=h
l=e
goto b
bo:mH= *_i64(a,uint32(b))
if mH== -9999999{goto cd
}
ce:mI= *_i64(a,uint32(b)+8)
if mI== -9999999{goto cf
}
cg:mJ= *_i64(a,uint32(b)+16)
if mJ== -9999999{goto ch
}
ci:mK= *_i64(a,uint32(b)+24)
if mK== -9999999{goto cj
}
ck:mL= *_i64(a,uint32(b)+32)
if mL== -9999999{goto cl
}
cm:mM= *_i64(a,uint32(b)+40)
if mM== -9999999{goto cn
}
co:mN= *_i64(a,uint32(b)+48)
if mN!= -9999999{i=f
j=g
k=h
l=e
goto b
}
*_i64(a,uint32(b)+48)=0
i=f
j=g
k=h
l=e
goto b
bn: *_i32(a,uint32(b)+64)=0
iR=1
*_i64(a,uint32(b)+16)=iR
*_i64(a,uint32(b)+8)=iR
*_i64(a,uint32(b))=1970
bJ=0
*_i64(a,uint32(aF))=bJ
*_i64(a,uint32(aF)+8)=bJ
*_i64(a,uint32(aF)+16)=bJ
*_i64(a,uint32(aF)+24)=bJ
i=f
j=g
k=h
l=e
goto b
bq:if aJ&255!=o{goto cp
}
*_i32(a,uint32(c)+60)=d+1
i=f
j=g
k=h
l=e
goto b
a8:bh=dT
gn=bX
cq:if o!=gn&255{goto cr
}
k5= *_i32(a,uint32(bh))
if k5==26{goto cs
}
ct:Fn353(m,n+-56,534,9005090,l1,d)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bd:if uint32(o)<=63{goto cu
}
cv:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
k3=m.ExcPending
if k3!=0{goto a
}
cw:mG=Fn340(m,n+-56,n+-4,24)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
*_i64(a,uint32(b)+212)=4294967297
*_i64(a,uint32(b)+176)=mG
*_i32(a,uint32(b)+192)=1
gm=0
*_i32(a,uint32(b)+68)=gm
*_i32(a,uint32(b)+56)=gm
Fn390(m,b)
a=m.M
i=f
j=g
k=h
l=e
goto b
bx:N=d
cx:ah=int32(*_u8(a,uint32(N)))
if uint32(ah)<=193{goto cy
}
if ah!=194{goto cz
}
k2=int32(*_u8(a,uint32(N)+1))
if k2!=160{i=f
j=g
k=h
l=e
goto b
}
bg=2
n:gl=bg+N
*_i32(a,uint32(c)+60)=gl
N=gl
goto cx
bj:if uint32(o)<=63{goto cA
}
cB:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
cC:gb=int32(*_u8(a,uint32(d)))
if uint32((gb-58)&255)<=245{goto cD
}
y=d
cE:gf=y+1
*_i32(a,uint32(c)+60)=gf
kU=int32(*_u8(a,uint32(y)+1))
if 9<uint32((kU-48)&255){bf=gf
goto H
}
gg=y+2
*_i32(a,uint32(c)+60)=gg
kV=int32(*_u8(a,uint32(y)+2))
if 9<uint32((kV-48)&255){bf=gg
goto H
}
gh=y+3
*_i32(a,uint32(c)+60)=gh
bf=gh
H:gi=1
cU=bf-y
cV=Fn11470(m,gi,cU+gi)
a=m.M
kW=m.ExcPending
if kW!=0{goto a
}
if cU!=0{goto cF
}
cG:iQ=Fn37979(m,cV,0,10)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
Fn11415(m,cV)
a=m.M
kY=m.ExcPending
if kY!=0{goto a
}
if iQ== -9999999{goto I
}
gj=bf-d
if 0<gj{goto cH
}
I:Fn353(m,n+-56,540,9005007,l1,d)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bi:if uint32(o)<=63{goto cI
}
cJ:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
cK:fZ=int32(*_u8(a,uint32(d)))
if uint32((fZ-58)&255)<=245{goto cL
}
q=d
cM:f3=q+1
*_i32(a,uint32(c)+60)=f3
kK=int32(*_u8(a,uint32(q)+1))
if 9<uint32((kK-48)&255){z=f3
goto c
}
f4=q+2
*_i32(a,uint32(c)+60)=f4
kL=int32(*_u8(a,uint32(q)+2))
if 9<uint32((kL-48)&255){z=f4
goto c
}
f5=q+3
*_i32(a,uint32(c)+60)=f5
kM=int32(*_u8(a,uint32(q)+3))
if 9<uint32((kM-48)&255){z=f5
goto c
}
f6=q+4
*_i32(a,uint32(c)+60)=f6
kN=int32(*_u8(a,uint32(q)+4))
if 9<uint32((kN-48)&255){z=f6
goto c
}
f7=q+5
*_i32(a,uint32(c)+60)=f7
kO=int32(*_u8(a,uint32(q)+5))
if 9<uint32((kO-48)&255){z=f7
goto c
}
f8=q+6
*_i32(a,uint32(c)+60)=f8
z=f8
c:f9=1
cS=z-q
cT=Fn11470(m,f9,cS+f9)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
if cS!=0{goto cN
}
cO:iP=Fn37979(m,cT,0,10)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
Fn11415(m,cT)
a=m.M
kR=m.ExcPending
if kR!=0{goto a
}
if iP== -9999999{goto J
}
ga=z-d
if 0<ga{goto cP
}
J:Fn353(m,n+-56,533,9004964,l1,d)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bp:if uint32(o)<=63{goto cQ
}
cR:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
cS:fR=int32(*_u8(a,uint32(d)))
if uint32((fR-58)&255)<=245{goto cT
}
L=d
cU:fV=L+1
*_i32(a,uint32(c)+60)=fV
kE=int32(*_u8(a,uint32(L)+1))
if uint32((kE-48)&255)<10{goto cV
}
fX=fV
cW:fY=1
bc=fX-L
cR=Fn11470(m,fY,bc+fY)
a=m.M
kF=m.ExcPending
if kF!=0{goto a
}
if bc!=0{goto cX
}
cY:iO=Fn37979(m,cR,0,10)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
Fn11415(m,cR)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
if bc!=2{goto K
}
if iO!= -9999999{goto cZ
}
K:Fn353(m,n+-56,532,9005052,l1,d)
a=m.M
kI=m.ExcPending
if kI!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bk:if uint32(o)<=63{goto c0
}
c1:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
c2:fJ=int32(*_u8(a,uint32(d)))
if uint32((fJ-58)&255)<=245{goto c3
}
K=d
c4:fN=K+1
*_i32(a,uint32(c)+60)=fN
ky=int32(*_u8(a,uint32(K)+1))
if uint32((ky-48)&255)<10{goto c5
}
fP=fN
c6:fQ=1
ba=fP-K
cQ=Fn11470(m,fQ,ba+fQ)
a=m.M
kz=m.ExcPending
if kz!=0{goto a
}
if ba!=0{goto c7
}
c8:iN=Fn37979(m,cQ,0,10)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
Fn11415(m,cQ)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
if ba!=2{goto L
}
if iN!= -9999999{goto c9
}
L:Fn353(m,n+-56,531,9004871,l1,d)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bh:iI= *_i64(a,uint32(b)+24)
if iI== -9999999{goto da
}
aB=iI
db:fE=int32(*_u8(a,uint32(d)))
if fE==0{goto g
}
x=d+3
cN=fE
dc:kt=Fn37982(m,8696290,base.I32_extend8_s(cN),5)
a=m.M
if kt==0{goto dd
}
if(cN|32)&255==97{goto de
}
iK=12
if aB!=iK{goto df
}
iL=0
dg:iM=iL
dh:a8=x-2
*_i32(a,uint32(c)+60)=a8
cO=int32(*_u8(a,uint32(a8)))
if cO==109{cP=a8
goto o
}
if cO==77{cP=a8
goto o
}
if cO!=46{goto g
}
fH=x-1
*_i32(a,uint32(c)+60)=fH
ku=int32(*_u8(a,uint32(fH)))
if ku|32!=109{goto g
}
*_i32(a,uint32(c)+60)=x
kv=int32(*_u8(a,uint32(x)))
if kv==46{cP=x
goto o
}
g:Fn353(m,n+-56,530,9004642,l1,d)
a=m.M
kw=m.ExcPending
if kw!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bg:if uint32(o)<=63{goto di
}
dj:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
dk:fA=int32(*_u8(a,uint32(d)))
if 245<uint32((fA-58)&255){P=d
goto F
}
a7=d+1
fB=fA
dl:if fB&255!=0{goto dm
}
*_i64(a,uint32(b)+24)= -9999999
goto E
bf:if uint32(o)<=63{goto dn
}
do:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
dp:fw=int32(*_u8(a,uint32(d)))
if 245<uint32((fw-58)&255){Q=d
goto D
}
a6=d+1
fx=fw
dq:if fx&255!=0{goto dr
}
*_i64(a,uint32(b)+24)= -9999999
goto C
bA:if uint32(o)<=63{goto ds
}
dt:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
du:iH=Fn340(m,n+-56,n+-4,19)
a=m.M
ko=m.ExcPending
if ko!=0{goto a
}
*_i64(a,uint32(b))=iH
if iH== -9999999{goto dv
}
*_i32(a,uint32(b)+188)=1
i=f
j=g
k=h
l=e
goto b
bz:if uint32(o)<=63{goto dw
}
dx:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
kf= *_i32(a,uint32(c)+60)
ag=kf
dy:fn=int32(*_u8(a,uint32(ag)))
if 245<uint32((fn-58)&255){s=ag
goto M
}
if fn&255!=0{goto dz
}
fq=ag
dA: *_i64(a,uint32(b))= -9999999
*_i32(a,uint32(c)+60)=fq
dB:Fn353(m,n+-56,526,9004486,l1,d)
a=m.M
km=m.ExcPending
if km!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
by:if uint32(o)<=63{goto dC
}
dD:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
j8= *_i32(a,uint32(c)+60)
af=j8
dE:ff=int32(*_u8(a,uint32(af)))
if 245<uint32((ff-58)&255){J=af
goto N
}
if ff&255!=0{goto dF
}
fi=af
dG: *_i64(a,uint32(b))= -9999999
*_i32(a,uint32(c)+60)=fi
dH:Fn353(m,n+-56,525,9004523,l1,d)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bt:if uint32((o&223-65)&255)<=25{goto dI
}
e9=d
dJ:cC=e9-d
ae=Fn11470(m,1,cC+1)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
if cC!=0{goto dK
}
dL:a0=9874120
a1=8766317
iF=0
dM:cD=Fn37997(m,ae)
a=m.M
cE=Fn37997(m,a1)
a=m.M
if ae==a1{goto dN
}
if uint32(cD)<uint32(cE){goto dO
}
cF=cE
dP:if cF==0{goto O
}
cG=ae
cH=a1
fa=cF
dQ:j3=int32(*_u8(a,uint32(cG)))
fb=int32(*_u8(a,uint32(j3)+uint32(_consts[2])))
j4=int32(*_u8(a,uint32(cH)))
fc=int32(*_u8(a,uint32(j4)+uint32(_consts[2])))
if fb==fc{goto dR
}
cJ=fb-fc
P:if cJ==0{goto dS
}
bI=iF
dT:fe= *_i32(a,uint32(a0+4))
if fe!=0{a0=a0+12
a1=fe
iF=bI
goto dM
}
Fn11415(m,ae)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
if bI==0{goto dU
}
*_i64(a,uint32(b)+8)=bI
*_i32(a,uint32(b)+188)=1
i=f
j=g
k=h
l=e
goto b
bl:if uint32(o)<=63{goto dV
}
dW:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
jV= *_i32(a,uint32(c)+60)
ad=jV
dX:e0=int32(*_u8(a,uint32(ad)))
if 245<uint32((e0-58)&255){I=ad
goto Q
}
if e0&255!=0{goto dY
}
e3=ad
dZ: *_i64(a,uint32(b)+8)= -9999999
*_i32(a,uint32(c)+60)=e3
d0:Fn353(m,n+-56,523,9004799,l1,d)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bb:if uint32(o)<=63{goto d1
}
d2:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
d3:md= *_i64(a,uint32(b))
if md== -9999999{goto d4
}
d5:aV= *_i32(a,uint32(c)+60)
eF=int32(*_u8(a,uint32(aV)))
if 245<uint32((eF-58)&255){w=aV
goto R
}
if eF&255==0{eZ=aV
goto d6
}
aW=aV+1
d7:eG=int32(*_u8(a,uint32(aW)))
if 246<=uint32((eG-58)&255){w=aW
goto R
}
eH=aW+1
if eG&255!=0{aW=eH
goto d7
}
eZ=eH-1
d6: *_i32(a,uint32(c)+60)=eZ
d8:Fn353(m,n+-56,522,9004441,l1,d)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bc:if uint32(o-9)<5{i=f
j=g
k=h
l=e
goto b
}
if o==32{i=f
j=g
k=h
l=e
goto b
}
b2=9008724
aN=Fn37997(m,d)
a=m.M
aO=Fn37997(m,b2)
a=m.M
if d==b2{goto d9
}
if uint32(aN)<uint32(aO){goto ea
}
b3=aO
eb:if 2<uint32(b3){goto ec
}
b4=b3
ed:if b4==0{goto S
}
b5=d
b6=b2
d9=b4
ee:jC=int32(*_u8(a,uint32(b5)))
ea=int32(*_u8(a,uint32(jC)+uint32(_consts[2])))
jD=int32(*_u8(a,uint32(b6)))
eb=int32(*_u8(a,uint32(jD)+uint32(_consts[2])))
if ea==eb{goto ef
}
b8=ea-eb
T:if b8==0{goto p
}
b9=9000166
aP=Fn37997(m,p)
a=m.M
aQ=Fn37997(m,b9)
a=m.M
if p==b9{goto eg
}
if uint32(aP)<uint32(aQ){goto eh
}
ca=aQ
ei:if 2<uint32(ca){goto ej
}
cb=ca
ek:if cb==0{goto U
}
cc=p
cd=b9
eh=cb
el:jE=int32(*_u8(a,uint32(cc)))
ei=int32(*_u8(a,uint32(jE)+uint32(_consts[2])))
jF=int32(*_u8(a,uint32(cd)))
ej=int32(*_u8(a,uint32(jF)+uint32(_consts[2])))
if ei==ej{goto em
}
cf=ei-ej
V:if cf==0{goto p
}
cg=8465723
aR=Fn37997(m,p)
a=m.M
aS=Fn37997(m,cg)
a=m.M
if p==cg{goto en
}
if uint32(aR)<uint32(aS){goto eo
}
ch=aS
ep:if 2<uint32(ch){goto eq
}
ci=ch
er:if ci==0{goto W
}
cj=p
ck=cg
ep=ci
es:jG=int32(*_u8(a,uint32(cj)))
eq=int32(*_u8(a,uint32(jG)+uint32(_consts[2])))
jH=int32(*_u8(a,uint32(ck)))
er=int32(*_u8(a,uint32(jH)+uint32(_consts[2])))
if eq==er{goto et
}
cm=eq-er
X:if cm==0{goto p
}
cn=8828291
aT=Fn37997(m,p)
a=m.M
aU=Fn37997(m,cn)
a=m.M
if p==cn{goto eu
}
if uint32(aT)<uint32(aU){goto ev
}
co=aU
ew:if 2<uint32(co){goto ex
}
cp=co
ey:if cp==0{goto Y
}
cq=p
cr=cn
ex=cp
ez:jI=int32(*_u8(a,uint32(cq)))
ey=int32(*_u8(a,uint32(jI)+uint32(_consts[2])))
jJ=int32(*_u8(a,uint32(cr)))
ez=int32(*_u8(a,uint32(jJ)+uint32(_consts[2])))
if ey==ez{goto eA
}
ct=ey-ez
Z:if ct!=0{i=f
j=g
k=h
l=e
goto b
}
p: *_i32(a,uint32(c)+60)=p+2
i=f
j=g
k=h
l=e
goto b
a9:if uint32(o)<=63{goto eB
}
eC:Fn353(m,n+-56,519,9475937,l1,d)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
d1= *_i32(a,uint32(c)+60)
jw=int32(*_u8(a,uint32(d1)))
aL=d1
bZ=jw
eD:if 245<uint32((bZ-58)&255){F=aL
goto aa
}
if bZ&255!=0{goto eE
}
d4=aL
eF: *_i64(a,uint32(b)+16)= -9999999
*_i32(a,uint32(c)+60)=d4
eG:Fn353(m,n+-56,521,9004239,l1,d)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
bs:d0=Fn351(m,n+-4)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
if d0!=0{bY=1
*_i32(a,uint32(b)+168)=bY
*_i32(a,uint32(b)+196)=bY
*_i32(a,uint32(b)+132)=bY
ju= *_i32(a,uint32(d0)+8)
*_i32(a,uint32(b)+128)=ju
i=f
j=g
k=h
l=e
goto b
}
Fn353(m,n+-56,520,9004274,l1,d)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
eB:if int64(1)<<(uint(r)%64)&287948901175001089!=0{aL=p
bZ=o
goto eD
}
goto eC
eH: *_i32(a,uint32(b)+188)=1
i=f
j=g
k=h
l=e
goto b
aa:d5=F+1
*_i32(a,uint32(c)+60)=d5
jx=int32(*_u8(a,uint32(F)+1))
if uint32((jx-48)&255)<10{goto eI
}
d7=d5
eJ:d8=1
b0=d7-F
b1=Fn11470(m,d8,b0+d8)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
if b0!=0{goto eK
}
eL:hn=Fn37979(m,b1,0,10)
a=m.M
jz=m.ExcPending
if jz!=0{goto a
}
Fn11415(m,b1)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
*_i64(a,uint32(b)+16)=hn
if hn!= -9999999{goto eH
}
goto eG
eE:aM=aL+1
eM:d2=int32(*_u8(a,uint32(aM)))
if 246<=uint32((d2-58)&255){F=aM
goto aa
}
d3=aM+1
if d2&255!=0{aM=d3
goto eM
}
d4=d3-1
goto eF
eI:d6=F+2
*_i32(a,uint32(c)+60)=d6
d7=d6
goto eJ
eK:base.MemoryCopy(m,b1,F,b0)
goto eL
d9:b8=0
goto T
S:ed=2
if uint32(ed)<uint32(aN){goto eN
}
ee=aN
eO:ef=2
if uint32(ef)<uint32(aO){goto eP
}
eg=aO
eQ:b8=ee-eg
goto T
ea:b3=aN
goto eb
ec:b4=2
goto ed
ef:b7=1
ec=d9-b7
if ec!=0{b5=b5+b7
b6=b6+b7
d9=ec
goto ee
}
goto S
eN:ee=ed
goto eO
eP:eg=ef
goto eQ
eg:cf=0
goto V
U:el=2
if uint32(el)<uint32(aP){goto eR
}
em=aP
eS:en=2
if uint32(en)<uint32(aQ){goto eT
}
eo=aQ
eU:cf=em-eo
goto V
eh:ca=aP
goto ei
ej:cb=2
goto ek
em:ce=1
ek=eh-ce
if ek!=0{cc=cc+ce
cd=cd+ce
eh=ek
goto el
}
goto U
eR:em=el
goto eS
eT:eo=en
goto eU
en:cm=0
goto X
W:et=2
if uint32(et)<uint32(aR){goto eV
}
eu=aR
eW:ev=2
if uint32(ev)<uint32(aS){goto eX
}
ew=aS
eY:cm=eu-ew
goto X
eo:ch=aR
goto ep
eq:ci=2
goto er
et:cl=1
es=ep-cl
if es!=0{cj=cj+cl
ck=ck+cl
ep=es
goto es
}
goto W
eV:eu=et
goto eW
eX:ew=ev
goto eY
eu:ct=0
goto Z
Y:eB=2
if uint32(eB)<uint32(aT){goto eZ
}
eC=aT
e0:eD=2
if uint32(eD)<uint32(aU){goto e1
}
eE=aU
e2:ct=eC-eE
goto Z
ev:co=aT
goto ew
ex:cp=2
goto ey
eA:cs=1
eA=ex-cs
if eA!=0{cq=cq+cs
cr=cr+cs
ex=eA
goto ez
}
goto Y
eZ:eC=eB
goto e0
e1:eE=eD
goto e2
d1:if int64(1)<<(uint(r)%64)&287948901175001089!=0{goto d3
}
goto d2
d4:Fn353(m,n+-56,529,9003728,l1,d)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
goto d5
R:eI=w+1
*_i32(a,uint32(c)+60)=eI
jM=int32(*_u8(a,uint32(w)+1))
if 9<uint32((jM-48)&255){cu=eI
goto ab
}
eJ=w+2
*_i32(a,uint32(c)+60)=eJ
jN=int32(*_u8(a,uint32(w)+2))
if 9<uint32((jN-48)&255){cu=eJ
goto ab
}
eK=w+3
*_i32(a,uint32(c)+60)=eK
cu=eK
ab:eL=1
cv=cu-w
cw=Fn11470(m,eL,cv+eL)
a=m.M
jO=m.ExcPending
if jO!=0{goto a
}
if cv!=0{goto e3
}
e4:ho=Fn37979(m,cw,0,10)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
Fn11415(m,cw)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
if ho== -9999999{goto d8
}
me= *_i64(a,uint32(b))
if me== -9999999{i=f
j=g
k=h
l=e
goto b
}
hp=1
*_i64(a,uint32(b)+8)=hp
*_i32(a,uint32(b)+188)=1
*_i64(a,uint32(b)+16)=ho+hp
al= *_i64(a,uint32(b)+48)
if al== -9999999{goto ac
}
if al<0{goto e5
}
bx=al
e6:if bx<1000000{goto ac
}
ht=1000000
hu=base.I64_div_u_s(bx,ht)
mg= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+40)=hu+mg
*_i64(a,uint32(b)+48)=bx-hu*ht
ac:am= *_i64(a,uint32(b)+40)
if am== -9999999{goto q
}
if am<0{goto e7
}
an=am
e8:if 60<=an{goto e9
}
if an== -9999999{goto q
}
mj= *_i64(a,uint32(b)+32)
ao=mj
fa:hB= *_i64(a,uint32(b)+24)
if ao<0{goto fb
}
by=ao
do=hB
fc:if 60<=by{goto fd
}
ap=do
fe:if ap<0{goto ff
}
bz=ap
fg:if bz<24{goto q
}
hM=24
hN=base.I64_div_u_s(bz,hM)
ml= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=hN+ml
*_i64(a,uint32(b)+24)=bz-hN*hM
q:bA= *_i64(a,uint32(b)+8)
if bA<=0{goto fh
}
aq=bA
fi:if 13<=aq{goto fj
}
mo= *_i64(a,uint32(b))
bB=aq
dr=mo
fk:G=b+8
H=b+16
hU= *_i64(a,uint32(b)+16)
if base.B2i32(dr==1970)&base.B2i32(bB==1)==0{goto fl
}
ir=hU-1
dE=ir+719468
if dE<0{goto fm
}
is=dE
fn:it=base.I64_div_s(is,int64(146097))
aA=it*-146097+dE
mx=base.I64_div_u_s(aA,int64(36524))
my=base.I64_div_u_s(aA,int64(146096))
iu=1460
mz=base.I64_div_u_s(aA,iu)
dF=mx+aA-(my+mz)
iv=base.I64_div_u_s(dF,int64(365))
*_i64(a,uint32(b))=iv+it*400
mA=base.I64_div_u_s(dF,iu)
mB=base.I64_div_u_s(dF,int64(36500))
iw=aA-mA+mB+iv*-365
ix=5
iy=2
iz=iw*ix+iy
iA=153
iB=base.I64_div_u_s(iz,iA)
mC=base.I64_div_u_s(iB*iA+iy,ix)
*_i64(a,uint32(H))=iw-mC+1
if uint64(iz)<1530{goto fo
}
iC= -9
fp:iD=iC+iB
*_i64(a,uint32(G))=iD
mD= *_i64(a,uint32(b))
*_i64(a,uint32(b))=mD+base.I64_extend_i32_u(base.B2i32(iD<3))
fq:i=f
j=g
k=h
l=e
goto b
e3:base.MemoryCopy(m,cw,w,cv)
goto e4
e5:mf= *_i64(a,uint32(b)+40)
hq= -1
dl=1000000
hr=base.I64_div_u_s(al^hq,dl)
*_i64(a,uint32(b)+40)=mf+(hr^hq)
hs=al+hr*dl+dl
*_i64(a,uint32(b)+48)=hs
bx=hs
goto e6
e7:mh= *_i64(a,uint32(b)+32)
hv= -1
dm=60
hw=base.I64_div_u_s(am^hv,dm)
*_i64(a,uint32(b)+32)=mh+(hw^hv)
hx=am+hw*dm+dm
*_i64(a,uint32(b)+40)=hx
an=hx
goto e8
e9:hy=60
hz=base.I64_div_u_s(an,hy)
mi= *_i64(a,uint32(b)+32)
hA=hz+mi
*_i64(a,uint32(b)+32)=hA
*_i64(a,uint32(b)+40)=an-hz*hy
ao=hA
goto fa
fb:hC= -1
dn=60
hD=base.I64_div_u_s(ao^hC,dn)
hE=hB+(hD^hC)
*_i64(a,uint32(b)+24)=hE
hF=ao+hD*dn+dn
*_i64(a,uint32(b)+32)=hF
by=hF
do=hE
goto fc
fd:hG=60
hH=base.I64_div_u_s(by,hG)
hI=do+hH
*_i64(a,uint32(b)+24)=hI
*_i64(a,uint32(b)+32)=by-hH*hG
ap=hI
goto fe
ff:mk= *_i64(a,uint32(b)+16)
hJ= -1
dp=24
hK=base.I64_div_u_s(ap^hJ,dp)
*_i64(a,uint32(b)+16)=mk+(hK^hJ)
hL=ap+hK*dp+dp
*_i64(a,uint32(b)+24)=hL
bz=hL
goto fg
fh:mm= *_i64(a,uint32(b))
dq=12
hO=base.I64_div_s(0-bA,dq)
*_i64(a,uint32(b))=mm+(hO^ -1)
hP=bA+hO*dq+dq
*_i64(a,uint32(b)+8)=hP
aq=hP
goto fi
fj:hQ=12
hR=base.I64_div_u_s(aq,hQ)
mn= *_i64(a,uint32(b))
hS=hR+mn
*_i64(a,uint32(b))=hS
hT=aq-hR*hQ
*_i64(a,uint32(b)+8)=hT
bB=hT
dr=hS
goto fk
fl:ar=bB
as=hU
hV=bB
ds=dr
fr:if uint64(as-146097)<=18446744073709259422{goto fs
}
bC=as
dt=ds
ft:if ar<=0{goto fu
}
at=ar
h2=hV
dw=dt
fv:if 13<=at{goto fw
}
u=at
dy=h2
v=dw
fx:if v&3!=0{aX=10237328
goto ad
}
mp=base.I64_rem_s(v,int64(100))
if mp!=0{aX=10237264
goto ad
}
mq=base.I64_rem_s(v,int64(400))
if mq==0{goto fy
}
eM=10237328
fz:aX=eM
ad:if 0<bC{goto fA
}
if u<=0{az=dy
goto fB
}
eN=base.I32_wrap_i64(u)
jR=base.B2i32(u==1)
if u==1{goto fC
}
eO=eN-1
fD:dz=v-base.I64_extend_i32_u(jR)
if dz&3==0{goto fE
}
eS=10237328
fF:h6=u-1
*_i64(a,uint32(G))=h6
mt=int64(*_i32(a,uint32(eS+eO<<2)))
au=bC+mt
*_i64(a,uint32(H))=au
if au<=0{goto fG
}
ia=au
dB=h6
fH:W=dB
bD=ia
ib=dB
eW=1
fI:eX=base.I32_wrap_i64(W)
ic=int64(*_i32(a,uint32(aX+eX<<2)))
if bD<=ic{ax=W
ay=bD
X=ib
ac=eW
goto h
}
id=W+1
*_i64(a,uint32(G))=id
av=bD-ic
*_i64(a,uint32(H))=av
eY=1
if av<=0{dC=av
bG=id
goto r
}
if 11<W{ij=av
goto fJ
}
bE=W
bF=av
cz=aX+eX<<2+4
fK:ie=int64(*_i32(a,uint32(cz)))
if bF<=ie{goto fL
}
ig=bE+2
*_i64(a,uint32(G))=ig
aw=bF-ie
*_i64(a,uint32(H))=aw
if aw<=0{dC=aw
bG=ig
goto r
}
ih=bE+1
if ih<=11{bE=ih
bF=aw
cz=cz+4
goto fK
}
ij=aw
fJ:ik=13
ax=ik
ay=ij
X=ik
ac=eY
h:if ac!=0{ar=ax
as=ay
hV=X
ds=v
goto fr
}
az=X
fB:if az<=0{goto fM
}
bH=az
io=v
fN:if 13<=bH{goto fO
}
fP:goto fq
fs:hW=146097
hX=base.I64_div_s(as,hW)
hY=as-hX*hW
*_i64(a,uint32(b)+16)=hY
hZ=ds+hX*400
*_i64(a,uint32(b))=hZ
bC=hY
dt=hZ
goto ft
fu:du=12
h0=base.I64_div_s(0-ar,du)
h1=dt+(h0^ -1)
*_i64(a,uint32(b))=h1
dv=ar+h0*du+du
*_i64(a,uint32(b)+8)=dv
at=dv
h2=dv
dw=h1
goto fv
fw:h3=12
h4=base.I64_div_u_s(at,h3)
h5=dw+h4
*_i64(a,uint32(b))=h5
dx=at-h4*h3
*_i64(a,uint32(b)+8)=dx
u=dx
dy=dx
v=h5
goto fx
fy:eM=10237264
goto fz
r:ax=bG
ay=dC
X=bG
ac=eY
goto h
fL:dC=bF
bG=bE+1
goto r
fQ: *_i64(a,uint32(H))=V
*_i64(a,uint32(G))=h9+1
ii=0
ax=ii
ay=V
X=ii
ac=eT
goto h
fA:W=u
bD=bC
ib=dy
eW=0
goto fI
fC:eO=12
goto fD
fE:eP=10237264
mr=base.I64_rem_s(dz,int64(400))
if mr==0{goto fR
}
eQ=10237328
fS:ms=base.I64_rem_s(dz,int64(100))
if ms!=0{goto fT
}
eR=eQ
fU:eS=eR
goto fF
fR:eQ=eP
goto fS
fT:eR=eP
goto fU
fG:eT=1
if u==1{goto fV
}
h7=au
D=u-2
cx=eN-2
fW:jS=base.B2i32(D==0)
if D==0{goto fX
}
eU=cx
fY:dA=v-base.I64_extend_i32_u(jS)
if dA&3==0{goto fZ
}
f0:cy=10237328
ae:mw=int64(*_i32(a,uint32(cy+eU<<2)))
V=h7+mw
if V<=0{goto f1
}
*_i64(a,uint32(G))=D
*_i64(a,uint32(H))=V
ia=V
dB=D
goto fH
fV:ax=0
ay=au
X=0
ac=eT
goto h
fX:eU=12
goto fY
fZ:mu=base.I64_rem_s(dA,int64(400))
eV=10237264
mv=base.I64_rem_s(dA,int64(100))
if mv!=0{cy=eV
goto ae
}
if mu==0{cy=eV
goto ae
}
goto f0
f1:h8=1
h9=D-h8
if D+h8<2{goto fQ
}
h7=V
D=h9
cx=cx-1
goto fW
fM:dD=12
il=base.I64_div_s(0-az,dD)
im=v+(il^ -1)
*_i64(a,uint32(b))=im
in=az+il*dD+dD
*_i64(a,uint32(b)+8)=in
bH=in
io=im
goto fN
fO:ip=12
iq=base.I64_div_u_s(bH,ip)
*_i64(a,uint32(b))=io+iq
*_i64(a,uint32(b)+8)=bH-iq*ip
goto fP
fm:is=ir+573372
goto fn
fo:iC=3
goto fp
dV:if int64(1)<<(uint(r)%64)&287948901175001089!=0{ad=p
goto dX
}
goto dW
f2: *_i32(a,uint32(b)+188)=1
i=f
j=g
k=h
l=e
goto b
Q:e4=I+1
*_i32(a,uint32(c)+60)=e4
jW=int32(*_u8(a,uint32(I)+1))
if uint32((jW-48)&255)<10{goto f3
}
e6=e4
f4:e7=1
cA=e6-I
cB=Fn11470(m,e7,cA+e7)
a=m.M
jX=m.ExcPending
if jX!=0{goto a
}
if cA!=0{goto f5
}
f6:iE=Fn37979(m,cB,0,10)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
Fn11415(m,cB)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto a
}
*_i64(a,uint32(b)+8)=iE
if iE!= -9999999{goto f2
}
goto d0
dY:aY=ad+1
f7:e1=int32(*_u8(a,uint32(aY)))
if 246<=uint32((e1-58)&255){I=aY
goto Q
}
e2=aY+1
if e1&255!=0{aY=e2
goto f7
}
e3=e2-1
goto dZ
f3:e5=I+2
*_i32(a,uint32(c)+60)=e5
e6=e5
goto f4
f5:base.MemoryCopy(m,cB,I,cA)
goto f6
dI:aZ=d+1
f8: *_i32(a,uint32(c)+60)=aZ
j1=int32(*_u8(a,uint32(aZ)))
e8=aZ+1
if uint32((j1&223-65)&255)<26{aZ=e8
goto f8
}
e9=e8-1
goto dJ
dK:base.MemoryCopy(m,ae,d,cC)
goto dL
dN:cJ=0
goto P
O:cJ=cD-cE
goto P
dO:cF=cD
goto dP
dR:cI=1
fd=fa-cI
if fd!=0{cG=cG+cI
cH=cH+cI
fa=fd
goto dQ
}
goto O
dS:mE=int64(*_i32(a,uint32(a0)))
bI=mE
goto dT
dU:Fn353(m,n+-56,524,9004836,l1,d)
a=m.M
j6=m.ExcPending
if j6!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
dC:if int64(1)<<(uint(r)%64)&287948901175001089!=0{af=p
goto dE
}
goto dD
f9: *_i32(a,uint32(b)+188)=1
if 3<a3{i=f
j=g
k=h
l=e
goto b
}
if 99<Y{i=f
j=g
k=h
l=e
goto b
}
if Y<=69{goto ga
}
*_i64(a,uint32(b))=Y+1900
i=f
j=g
k=h
l=e
goto b
N:fj=J+1
*_i32(a,uint32(c)+60)=fj
j9=int32(*_u8(a,uint32(J)+1))
if uint32((j9-48)&255)<10{goto gb
}
fl=fj
gc:fm=1
a3=fl-J
cK=Fn11470(m,fm,a3+fm)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
if a3!=0{goto gd
}
ge:Y=Fn37979(m,cK,0,10)
a=m.M
kb=m.ExcPending
if kb!=0{goto a
}
Fn11415(m,cK)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
*_i64(a,uint32(b))=Y
if Y!= -9999999{goto f9
}
goto dH
dF:a2=af+1
gf:fg=int32(*_u8(a,uint32(a2)))
if 246<=uint32((fg-58)&255){J=a2
goto N
}
fh=a2+1
if fg&255!=0{a2=fh
goto gf
}
fi=fh-1
goto dG
gb:fk=J+2
*_i32(a,uint32(c)+60)=fk
fl=fk
goto gc
gd:base.MemoryCopy(m,cK,J,a3)
goto ge
ga: *_i64(a,uint32(b))=Y+2000
i=f
j=g
k=h
l=e
goto b
dw:if int64(1)<<(uint(r)%64)&287948901175001089!=0{ag=p
goto dy
}
goto dx
gg: *_i32(a,uint32(b)+188)=1
i=f
j=g
k=h
l=e
goto b
M:fr=s+1
*_i32(a,uint32(c)+60)=fr
kg=int32(*_u8(a,uint32(s)+1))
if 9<uint32((kg-48)&255){a5=fr
goto s
}
fs=s+2
*_i32(a,uint32(c)+60)=fs
kh=int32(*_u8(a,uint32(s)+2))
if 9<uint32((kh-48)&255){a5=fs
goto s
}
ft=s+3
*_i32(a,uint32(c)+60)=ft
ki=int32(*_u8(a,uint32(s)+3))
if 9<uint32((ki-48)&255){a5=ft
goto s
}
fu=s+4
*_i32(a,uint32(c)+60)=fu
a5=fu
s:fv=1
cL=a5-s
cM=Fn11470(m,fv,cL+fv)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
if cL!=0{goto gh
}
gi:iG=Fn37979(m,cM,0,10)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
Fn11415(m,cM)
a=m.M
kl=m.ExcPending
if kl!=0{goto a
}
*_i64(a,uint32(b))=iG
if iG!= -9999999{goto gg
}
goto dB
dz:a4=ag+1
gj:fo=int32(*_u8(a,uint32(a4)))
if 246<=uint32((fo-58)&255){s=a4
goto M
}
fp=a4+1
if fo&255!=0{a4=fp
goto gj
}
fq=fp-1
goto dA
gh:base.MemoryCopy(m,cM,s,cL)
goto gi
ds:if int64(1)<<(uint(r)%64)&287992881640112129!=0{goto du
}
goto dt
dv:Fn353(m,n+-56,526,9004559,l1,d)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
dn:if int64(1)<<(uint(r)%64)&287948901175001089!=0{goto dp
}
goto do
dr: *_i32(a,uint32(c)+60)=a6
fy=int32(*_u8(a,uint32(a6)))
fz=a6+1
if uint32((fy-58)&255)<246{a6=fz
fx=fy
goto dq
}
goto bK
di:if int64(1)<<(uint(r)%64)&287948901175001089!=0{goto dk
}
goto dj
dm: *_i32(a,uint32(c)+60)=a7
fC=int32(*_u8(a,uint32(a7)))
fD=a7+1
if uint32((fC-58)&255)<246{a7=fD
fB=fC
goto dl
}
goto bP
da:Fn353(m,n+-56,529,9003676,l1,d)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
mF= *_i64(a,uint32(b)+24)
aB=mF
goto db
o:fI=1
*_i32(a,uint32(b)+184)=fI
*_i32(a,uint32(c)+60)=cP+fI
if aB== -9999999{i=f
j=g
k=h
l=e
goto b
}
*_i64(a,uint32(b)+24)=aB+iM
i=f
j=g
k=h
l=e
goto b
dd:fF=x-2
*_i32(a,uint32(c)+60)=fF
fG=int32(*_u8(a,uint32(fF)))
if fG!=0{x=x+1
cN=fG
goto dc
}
goto g
de:if aB==12{goto gk
}
iJ=0
gl:iM=iJ
goto dh
gk:iJ= -12
goto gl
df:iL=iK
goto dg
c0:if int64(1)<<(uint(r)%64)&287948901175001089!=0{goto c2
}
goto c1
c9: *_i64(a,uint32(b)+32)=iN
*_i32(a,uint32(b)+184)=1
i=f
j=g
k=h
l=e
goto b
c3:a9=d+1
fK=fJ
gm:if fK&255==0{goto L
}
*_i32(a,uint32(c)+60)=a9
fL=int32(*_u8(a,uint32(a9)))
fM=a9+1
if uint32((fL-58)&255)<246{a9=fM
fK=fL
goto gm
}
K=fM-1
goto c4
c5:fO=K+2
*_i32(a,uint32(c)+60)=fO
fP=fO
goto c6
c7:base.MemoryCopy(m,cQ,K,ba)
goto c8
cQ:if int64(1)<<(uint(r)%64)&287948901175001089!=0{goto cS
}
goto cR
cZ: *_i64(a,uint32(b)+40)=iO
*_i32(a,uint32(b)+184)=1
i=f
j=g
k=h
l=e
goto b
cT:bb=d+1
fS=fR
gn:if fS&255==0{goto K
}
*_i32(a,uint32(c)+60)=bb
fT=int32(*_u8(a,uint32(bb)))
fU=bb+1
if uint32((fT-58)&255)<246{bb=fU
fS=fT
goto gn
}
L=fU-1
goto cU
cV:fW=L+2
*_i32(a,uint32(c)+60)=fW
fX=fW
goto cW
cX:base.MemoryCopy(m,cR,L,bc)
goto cY
cI:if int64(1)<<(uint(r)%64)&287948901175001089!=0{goto cK
}
goto cJ
cP:ne=Fn37887(m,float64(10),base.F64_convert_i32_s(6-ga))
a=m.M
*_i64(a,uint32(b)+48)=base.I64_trunc_sat_f64_s(base.F64_mul(ne,base.F64_convert_i64_s(iP)))
i=f
j=g
k=h
l=e
goto b
cL:bd=d+1
f0=fZ
gp:if f0&255==0{goto J
}
*_i32(a,uint32(c)+60)=bd
f1=int32(*_u8(a,uint32(bd)))
f2=bd+1
if uint32((f1-58)&255)<246{bd=f2
f0=f1
goto gp
}
q=f2-1
goto cM
cN:base.MemoryCopy(m,cT,q,cS)
goto cO
cA:if int64(1)<<(uint(r)%64)&287948901175001089!=0{goto cC
}
goto cB
cH:nf=Fn37887(m,float64(10),base.F64_convert_i32_s(3-gj))
a=m.M
*_i64(a,uint32(b)+48)=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(nf,base.F64_convert_i64_s(iQ)),float64(1000)))
i=f
j=g
k=h
l=e
goto b
cD:be=d+1
gc=gb
gq:if gc&255==0{goto I
}
*_i32(a,uint32(c)+60)=be
gd=int32(*_u8(a,uint32(be)))
ge=be+1
if uint32((gd-58)&255)<246{be=ge
gc=gd
goto gq
}
y=ge-1
goto cE
cF:base.MemoryCopy(m,cV,y,cU)
goto cG
cy:gk=1
if ah==9{bg=gk
goto n
}
if ah==32{bg=gk
goto n
}
i=f
j=g
k=h
l=e
goto b
cz:if ah!=226{i=f
j=g
k=h
l=e
goto b
}
k0=int32(*_u8(a,uint32(N)+1))
if k0!=128{i=f
j=g
k=h
l=e
goto b
}
k1=int32(*_u8(a,uint32(N)+2))
if k1!=175{i=f
j=g
k=h
l=e
goto b
}
bg=3
goto n
cu:if int64(1)<<(uint(r)%64)&287992881640112129!=0{goto cw
}
goto cv
cs: *_i32(a,uint32(c)+60)=d+1
i=f
j=g
k=h
l=e
goto b
cr:gp=int32(*_u8(a,uint32(bh+4)))
if gp!=0{bh=bh+8
gn=gp
goto cq
}
goto ct
cp:Fn353(m,n+-56,534,9004672,l1,d)
a=m.M
k7=m.ExcPending
if k7!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
cd: *_i64(a,uint32(b))=1970
goto ce
cf: *_i64(a,uint32(b)+8)=1
goto cg
ch: *_i64(a,uint32(b)+16)=1
goto ci
cj: *_i64(a,uint32(b)+24)=0
goto ck
cl: *_i64(a,uint32(b)+32)=0
goto cm
cn: *_i64(a,uint32(b)+40)=0
goto co
cb:Fn353(m,n+-56,535,9037935,l1,d)
a=m.M
k8=m.ExcPending
if k8!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
cc:Fn353(m,n+-56,536,9004400,l1,d)
a=m.M
k9=m.ExcPending
if k9!=0{goto a
}
i=gr
j=g
k=h
l=e
goto b
b9: *_i32(a,uint32(b)+188)=1
i=f
j=g
k=h
l=gB
goto b
b5:bi=d+1
gt=o
gr:if gt&255==0{goto ca
}
*_i32(a,uint32(c)+60)=bi
gu=int32(*_u8(a,uint32(bi)))
gv=bi+1
if uint32((gu-58)&255)<246{bi=gv
gt=gu
goto gr
}
t=gv-1
goto b6
b7:base.MemoryCopy(m,cX,t,cW)
goto b8
b3:if uint32(bl-54)<=4294967242{goto gs
}
*_i32(a,uint32(b)+188)=1
i=f
j=bl
k=h
l=e
goto b
bX:bk=d+1
gC=o
gt:if gC&255==0{goto b4
}
*_i32(a,uint32(c)+60)=bk
gD=int32(*_u8(a,uint32(bk)))
gE=bk+1
if uint32((gD-58)&255)<246{bk=gE
gC=gD
goto gt
}
O=gE-1
goto bY
bZ:gG=O+2
*_i32(a,uint32(c)+60)=gG
gH=gG
goto b0
b1:base.MemoryCopy(m,cZ,O,cY)
goto b2
gs:Fn353(m,n+-56,543,9400400,l1,d)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
i=f
j=bl
k=h
l=e
goto b
bV:if uint32(bn-8)<=4294967288{goto gu
}
*_i32(a,uint32(b)+188)=1
i=f
j=g
k=bn
l=e
goto b
bT:bm=d+1
gJ=o
gv:if gJ&255==0{goto bW
}
*_i32(a,uint32(c)+60)=bm
gK=int32(*_u8(a,uint32(bm)))
gL=bm+1
if uint32((gK-58)&255)<246{bm=gL
gJ=gK
goto gv
}
c0=gL-1
goto bU
gu:Fn353(m,n+-56,545,9374113,l1,d)
a=m.M
ls=m.ExcPending
if ls!=0{goto a
}
i=f
j=g
k=bn
l=e
goto b
bS:Fn353(m,n+-56,514,8907576,l1,d)
a=m.M
lv=m.ExcPending
if lv!=0{goto a
}
i=f
j=g
k=h
l=e
goto b
af:gO=0
*_i32(a,uint32(b)+68)=gO
*_i64(a,uint32(b)+212)=4294967297
ly=Fn37981(m,d+1,gO,10)
a=m.M
lz=m.ExcPending
if lz!=0{goto a
}
*_i32(a,uint32(b)+192)=1
*_i32(a,uint32(b)+56)=gN*ly
i=f
j=g
k=h
l=e
goto b
gw:gN= -60
goto af
bQ:bo=d+1
gx: *_i32(a,uint32(c)+60)=bo
lw=int32(*_u8(a,uint32(bo)))
if uint32((lw-48)&255)<10{bo=bo+1
goto gx
}
switch o-43{case 0:gN=60
goto af
default:goto bR
case 2:goto gw
}
bL:gQ=P+2
*_i32(a,uint32(c)+60)=gQ
gR=gQ
goto bM
bN:base.MemoryCopy(m,c3,P,c2)
goto bO
bG:gU=Q+2
*_i32(a,uint32(c)+60)=gU
gV=gU
goto bH
bI:base.MemoryCopy(m,c5,Q,c4)
goto bJ
bC:Fn353(m,n+-56,537,8832927,l1,d)
a=m.M
lL=m.ExcPending
if lL!=0{goto a
}
lM= *_i32(a,uint32(c)+60)
gX=lM
goto bD
a4:g3=bp
g4=bq
g5=br
g6=bt
g7=bs
goto al
ao:hc=int32(*_u8(a,uint32(bv+4)))
if hc!=0{bv=bv+8
hb=hc
goto an
}
goto k
d:hd=int32(*_u8(a,uint32(dd)+1))
if hd!=0{dd=dd+1
g9=hd
goto am
}
A=R
B=S
U=T
goto i
ap: *_i32(a,uint32(b)+64)=0
iU=1
*_i64(a,uint32(b)+16)=iU
*_i64(a,uint32(b)+8)=iU
*_i64(a,uint32(b))=1970
bK=0
*_i64(a,uint32(bu))=bK
*_i64(a,uint32(bu)+8)=bK
*_i64(a,uint32(bu)+16)=bK
*_i64(a,uint32(bu)+24)=bK
goto d
aq:mS= *_i64(a,uint32(b))
if mS== -9999999{goto gy
}
gz:mT= *_i64(a,uint32(b)+8)
if mT== -9999999{goto gA
}
gB:mU= *_i64(a,uint32(b)+16)
if mU== -9999999{goto gC
}
gD:mV= *_i64(a,uint32(b)+24)
if mV== -9999999{goto gE
}
gF:mW= *_i64(a,uint32(b)+32)
if mW== -9999999{goto gG
}
gH:mX= *_i64(a,uint32(b)+40)
if mX== -9999999{goto gI
}
gJ:mY= *_i64(a,uint32(b)+48)
if mY!= -9999999{goto d
}
*_i64(a,uint32(b)+48)=0
goto d
gy: *_i64(a,uint32(b))=1970
goto gz
gA: *_i64(a,uint32(b)+8)=1
goto gB
gC: *_i64(a,uint32(b)+16)=1
goto gD
gE: *_i64(a,uint32(b)+24)=0
goto gF
gG: *_i64(a,uint32(b)+32)=0
goto gH
gI: *_i64(a,uint32(b)+40)=0
goto gJ
ar:if iV!= -9999999{goto ag
}
m0= *_i64(a,uint32(b)+40)
if m0!= -9999999{goto ag
}
m1= *_i64(a,uint32(b)+48)
if m1== -9999999{goto t
}
ag: *_i64(a,uint32(b)+24)=0
goto as
at: *_i64(a,uint32(b)+32)=0
goto au
av: *_i64(a,uint32(b)+40)=0
goto aw
u:hj= -9999999
if base.B2i32(A==hj)&base.B2i32(B==hj)!=0{goto x
}
l6= *_i32(a,uint32(c)+60)
Fn354(m,c+8,259,9018490,l1,l6)
a=m.M
l7=m.ExcPending
if l7!=0{goto a
}
goto x
ax:if A!= -9999999{goto ah
}
if U!= -9999999{goto ah
}
if B== -9999999{goto u
}
ah:lV= *_i32(a,uint32(c)+60)
Fn353(m,c+8,549,9023987,l1,lV)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
goto ay
aA:he=1
goto aB
aC:hf=1
goto aD
aE:hg=9854368
if bL!=0{de=hg
goto w
}
if bM==0{de=hg
goto w
}
goto aF
aG:iZ=dI-aC
goto aH
aI:i0=dJ
i1=Z
gK:aa=i1-1
if aa&3!=0{goto gL
}
m9=base.I64_rem_s(aa,int64(100))
if m9!=0{goto gM
}
i2=base.I64_rem_s(aa,int64(400))
l4=base.B2i32(i2==0)
if i2==0{goto gN
}
i3=365
gO:df=l4
dK=i3
ai:dL=dK+i0
if dL<=0{i0=dL
i1=aa
goto gK
}
*_i64(a,uint32(b))=aa
dg=df
bO=dL
i4=aa
goto aJ
gL:df=0
dK=365
goto ai
gM:df=1
dK=366
goto ai
gN:i3=366
goto gO
aK:dM=366
goto aL
aM:i5=dM
i6=bO
i7=i4
gP:aD=i7+1
if aD&3!=0{goto gQ
}
na=base.I64_rem_s(aD,int64(100))
if na!=0{goto gR
}
i8=base.I64_rem_s(aD,int64(400))
l5=base.B2i32(i8==0)
if i8==0{goto gS
}
i9=365
gT:dh=l5
bP=i9
aj:dN=i6-i5
if bP<dN{i5=bP
i6=dN
i7=aD
goto gP
}
*_i64(a,uint32(b))=aD
hh=dh
bQ=dN
goto aN
gQ:dh=0
bP=365
goto aj
gR:dh=1
bP=366
goto aj
gS:i9=366
goto gT
aO:if hh!=0{goto gU
}
hi=9854312
gV:di=hi
jb=ja
jc=bQ
jd=31
gW:je=jb+1
dO=jc-jd
jf=int64(*_i32(a,uint32(di)))
if jf<dO{di=di+4
jb=je
jc=dO
jd=jf
goto gW
}
jg=je
jh=dO
goto aP
gU:hi=9854248
goto gV
aQ:hl=9854240
nb=base.I64_rem_s(bR,int64(100))
if nb!=0{dj=hl
goto z
}
nc=base.I64_rem_s(bR,int64(400))
if nc==0{dj=hl
goto z
}
goto aR
aS: *_i32(a,uint32(l2))=ab
goto aT
}
func Fn13279(m*base.Module,l0 int32)int32{a:=m.M
var b,jn,cG,aU,jo,ew,jp,cH,ex,ey,jq,jr,js,ez,jt,ju int32
var eA,eB,jv,eC,jw,jx,jy,eD,jz,jA,eE,eF,jB,jC,eG,jD int32
var jE,jF,bK,eH,cI,eI,eJ,jG,jH,bL,cJ,ab,cK,bM,jI,cL int32
var jJ,jK,jL,aV,eK,jM,aW,jN,jO,jP,eL,eM,jQ,jR,eN,eO int32
var eP,jS,eQ,eR,jT,jU,eS,aX,eT,e,f,bN,bO,eU,jV,jW int32
var eV,g,h,K,cM,eW,eX,eY,cN,ac,bP,jX,cO,jY,jZ,j0 int32
var aY,eZ,j1,bQ,j2,e0,e1,j3,j4,j5,e2,e3,j6,e4,e5,e6 int32
var e7,j7,cP,ad,x,cQ,bR,e8,e9,fa,fb,ae,cR,bS,j8,cS int32
var j9,ka,kb,aZ,fc,kc,bT,kd,ke,kf,fd,kg,kh,ki,fe,cT int32
var ff,fg,y,cU,cV,af,fh,fi,kj,kk,cW,fj,fk,fl,cX,fm int32
var a0,ag,kl,cY,fn,fo,a1,km,cZ,fp,fq,c0,fr,c1,a2,p int32
var L,z,a3,fs,ft,fu,ah,c2,bU,kn,c3,ko,kp,kq,a4,fv int32
var kr,bV,ks,kt,ku,fw,kv,kw,kx,fx,q,bW,bX,c4,fy,fz int32
var c5,ky,fA,a5,kz,kA,kB,bY,ai,kC,fB,kD,kE,fC,kF,fD int32
var aj,c6,kG,c7,fE,fF,fG,c8,fH,ak,a6,kH,c9,fI,fJ,a7 int32
var kI,da,fK,fL,db,fM,kJ,al,fN,fO,dc,fP,fQ,kK,kL,fR int32
var N,bZ,O,dd,fS,fT,fU,kM,kN,kO,fV,am,kP,fW,kQ,kR int32
var fX,kS,fY,kT,fZ,i,j,P,de,f0,f1,f2,df,an,b0,kU int32
var dg,kV,kW,kX,a8,f3,kY,b1,kZ,f4,f5,f6,a9,k0,k1,k2 int32
var k3,f7,k4,f8,f9,ga,gb,k5,dh,ao,A,di,b2,gc,gd,ge int32
var gf,ap,dj,b3,k6,dk,k7,k8,k9,ba,gg,la,b4,lb,bb,lc int32
var ld,le,gh,lf,lg,lh,gi,dl,gj,gk,B,dm,dn,aq,gl,gm int32
var li,lj,do,gn,gp,gq,dp,gr,bc,ar,lk,dq,gs,gt,bd,ll int32
var dr,gu,gv,ds,gw,dt,be,r,Q,C,bf,gx,gy,gz,as,du int32
var b5,lm,dv,ln,lo,lp,bg,gA,lq,b6,lr,bh,ls,lt,lu,gB int32
var lv,lw,lx,gC,s,b7,b8,dw,gD,gE,dx,ly,gF,bi,lz,lA int32
var lB,b9,at,lC,gG,lD,lE,gH,lF,gI,au,dy,lG,dz,gJ,gK int32
var gL,dA,gM,av,bj,lH,dB,gN,gO,bk,lI,dC,gP,gQ,dD,gR int32
var lJ,aw,gS,gT,dE,gU,gV,lK,lL,gW,R,ca,S,dF,gX,gY int32
var gZ,lM,lN,lO,g0,ax,lP,g1,lQ,lR,g2,lS,g3,lT,g4,k int32
var l,T,dG,g5,g6,lU,cb,ay,cc,lV,dH,lW,lX,lY,bl,g7 int32
var lZ,cd,l1,g8,g9,ha,bm,l2,l3,l4,l5,hb,l6,hc,hd,he int32
var hf,l7,dI,az,D,dJ,ce,hg,hh,hi,l8,cf,aA,cg,l9,dK int32
var ma,mb,mc,bn,hj,md,ch,me,bo,mf,mg,mh,hk,mi,mj,mk int32
var hl,dL,hm,hn,E,dM,dN,aB,ho,hp,ml,mm,dO,hq,hr,hs int32
var dP,ht,bp,aC,mn,dQ,hu,hv,bq,mo,dR,hw,hx,dS,hy,dT int32
var br,t,U,F,bs,hz,hA,mp,aD,ci,cj,mq,dU,mr,ms,mt int32
var bt,hB,mu,ck,mv,bu,mw,mx,my,hC,mz,mA,mB,hD,u,cl int32
var cm,dV,hE,hF,dW,mC,hG,bv,mD,mE,mF,cn,aE,mG,hH,mH int32
var mI,hI,mJ,hJ,aF,dX,mK,dY,hK,hL,hM,dZ,hN,aG,bw,mL int32
var d0,hO,hP,bx,mM,d1,hQ,hR,d2,hS,mN,aH,hT,hU,d3,hV int32
var hW,mO,mP,hX,V,co,W,d4,hY,hZ,h0,mQ,mR,mS,h1,aI int32
var mT,h2,mU,mV,h3,mW,h4,mX,h5,n,o,X,d5,h6,h7,mY int32
var cp,aJ,cq,mZ,d6,m0,m1,m2,by,h8,m3,cr,m4,h9,ia,m5 int32
var m6,m7,ib,ic,m8,id,ie,ig,ih,m9,d7,aK,G,d8,cs,ii int32
var ij,ik,na,ct,aL,cu,nb,d9,nc,nd,ne,bz,il,nf,cv,ng int32
var nh,ni,im,nj,nk,nl,in,ea,io,ip,H,eb,ec,aM,iq,ir int32
var nm,nn,ed,is,it,iu,ee,iv,bA,aN,no,ef,iw,ix,bB,np int32
var eg,iy,iz,eh,iA,ei,bC,v,Y,I,bD,iB,iC,nq,aO,cw int32
var cx,nr,ej,ns,nt,nu,bE,iD,nv,cy,nw,nx,ny,iE,nz,nA int32
var nB,iF,w,cz,cA,ek,iG,iH,el,nC,iI,bF,nD,nE,nF,cB int32
var aP,nG,iJ,nH,nI,iK,nJ,iL,aQ,em,nK,en,iM,iN,iO,eo int32
var iP,aR,bG,nL,ep,iQ,iR,bH,nM,eq,iS,iT,er,iU,nN,aS int32
var iV,iW,es,iX,iY,nO,nP,iZ,Z,cC,aa,et,i0,i1,i2,nQ int32
var nR,nS,i3,aT,nT,i4,nU,nV,i5,nW,i6,c,d,J,cD,i7 int32
var i8,cE,nX,eu,nY,nZ,n0,bI,i9,n1,cF,n2,ev,ja,n3,n4 int32
var bJ int32
var n5,n6,n7,n8,n9,jb,oa,jc,ob,jd,oc,je,od,jf,oe,jg int64
var of,jh,og,ji,oh,jj,oi,jk,oj,jl,ok,jm,ol int64
b=Fn11440(m)
a=m.M
jn=m.ExcPending
if jn!=0{goto b
}
*_i32(a,uint32(b)+48)=501
*_i64(a,uint32(b))=30064771073
cG= *_i32(a,uint32(l0)+24)
if cG==0{goto aE
}
aU= *_i32(a,uint32(l0)+8)
jo=int32(*_u8(a,uint32(l0)+4))
if jo&64!=0{goto aF
}
if aU&4!=0{goto aG
}
*_i32(a,uint32(b)+8)=aU&219
eN= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=eN
n8= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=n8
eO= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=eO
eP= *_i32(a,uint32(l0)+32)
jS= *_i32(a,uint32(l0)+20)
if uint32(eP)<uint32(jS){goto aH
}
eQ=0
aI: *_i32(a,uint32(b)+32)=eQ
eR=Fn11462(m,eO<<5-eN<<2)
a=m.M
jT=m.ExcPending
if jT!=0{goto b
}
jU= *_i32(a,uint32(b)+12)
eS=jU<<2
aX=eR-eS
*_i32(a,uint32(b)+16)=aX
eT=0-eS
if eT!=0{goto aJ
}
aK:e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+20)
bN=e+f<<5
bO=int32(*_u8(a,uint32(l0)+10))
eU= *_i32(a,uint32(l0)+24)
jV=int32(*_u8(a,uint32(b)+8))
if jV&20!=0{goto aL
}
if eU==f{goto aM
}
if bO&255!=0{goto aN
}
aO:g4=0
k=g4
l=g4
aP:T=k+aX
dG=k+e
g5= *_i32(a,uint32(dG+8))
if g5==12{goto aQ
}
cb=g5
ay=dG
aR:if cb!=0{goto aS
}
he=l+1
hf=f<<5-32
l7=int32(*_u8(a,uint32(b)+10))
if l7==0{goto aT
}
E= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+20)=E
dM= *(*int32)(unsafe.Add(a,_consts[3]))
dN=dM*12
aB= *(*int32)(unsafe.Add(a,_consts[4]))
if dM==0{dT=E
goto z
}
ho=12
hp=dN-ho
ml=base.I32_div_u_s(hp,ho)
if ml&1==0{goto aU
}
dP=E
ht=aB
aV:if uint32(hp)<12{dT=dP
goto z
}
bp=dP
aC=ht
aW:mn= *_i32(a,uint32(aC))
if b==mn{goto aX
}
bq=bp
aY:mo= *_i32(a,uint32(aC+12))
if b==mo{goto aZ
}
dS=bq
a0:hy=aC+24
if hy!=aB+dN{bp=dS
aC=hy
goto aW
}
dT=dS
z:if k!=hf{goto a1
}
V=l
co=E
W=aB
d4=dN
hY=dM
a2:if hY==0{c=b
d=V
goto a
}
hZ=12
h0=d4-hZ
mQ=base.I32_div_u_s(h0,hZ)
if mQ&1==0{goto a3
}
h1=W
a4:if uint32(h0)<12{c=b
d=V
goto a
}
aI=h1
a5:mT= *_i32(a,uint32(aI))
if mT!=b{goto A
}
h2=aI+4
mU= *_i32(a,uint32(h2))
if mU!=co{goto A
}
*_i32(a,uint32(h2))=V
A:mV= *_i32(a,uint32(aI+12))
if mV!=b{goto B
}
h3=aI+16
mW= *_i32(a,uint32(h3))
if mW!=co{goto B
}
*_i32(a,uint32(h3))=V
B:h4=aI+24
if h4!=W+d4{aI=h4
goto a5
}
c=b
d=V
a: *_i32(a,uint32(c)+24)=d
*_i32(a,uint32(c)+20)=d
bJ=c
c:return bJ
b:return 0
aE: *_i64(a,uint32(b)+20)=0
*_i64(a,uint32(b)+8)= -8589934584
*_i64(a,uint32(b)+28)=8
*_i32(a,uint32(b)+16)=23707240
n5= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=n5
return b
aF: *_i32(a,uint32(b)+24)=cG
*_i32(a,uint32(b)+8)=aU&223
ew= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+12)=ew
jp= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+20)=jp
n6= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=n6
cH= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=cH
ex=ew<<2
if aU&4!=0{goto a6
}
eC=Fn11462(m,cH<<5-ex)
a=m.M
jw=m.ExcPending
if jw!=0{goto b
}
jx= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=jx
jy= *_i32(a,uint32(b)+12)
eD=2
*_i32(a,uint32(b)+16)=eC-jy<<(uint(eD)%32)
jz= *_i32(a,uint32(l0)+20)
jA= *_i32(a,uint32(l0)+12)
eE=jA<<(uint(eD)%32)
eF=jz<<5-eE
if eF==0{bJ=b
goto c
}
jB= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,eC,jB+eE,eF)
return b
a6:ey=Fn11462(m,cH<<4-ex)
a=m.M
jq=m.ExcPending
if jq!=0{goto b
}
jr= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=jr
js= *_i32(a,uint32(b)+12)
ez=2
*_i32(a,uint32(b)+16)=ey-js<<(uint(ez)%32)
jt= *_i32(a,uint32(l0)+20)
ju= *_i32(a,uint32(l0)+12)
eA=ju<<(uint(ez)%32)
eB=jt<<4-eA
if eB==0{bJ=b
goto c
}
jv= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,ey,jv+eA,eB)
return b
a7:J=eJ
cD=bK
i7=cI<<4
a8:i8= *_i32(a,uint32(J+8))
if i8&65280==0{cF=J
goto C
}
if i8&255!=10{bI=J
goto d
}
cE= *_i32(a,uint32(J))
nX= *_i32(a,uint32(cE))
if nX!=1{bI=J
goto d
}
eu=cE+8
nY=int32(*_u8(a,uint32(cE)+16))
if nY==7{goto a9
}
D:n0=int32(*_u8(a,uint32(cE)+17))
if n0==0{cF=eu
goto C
}
bI=eu
d:i9= *_i32(a,uint32(bI))
n1= *_i32(a,uint32(i9))
*_i32(a,uint32(i9))=n1+1
cF=bI
C:ol= *_i64(a,uint32(cF))
n2= *_i32(a,uint32(cF)+8)
*_i32(a,uint32(cD+8))=n2
*_i64(a,uint32(cD))=ol
ev=16
ja=i7-ev
if ja!=0{J=J+ev
cD=cD+ev
i7=ja
goto a8
}
n3=int32(*_u8(a,uint32(l0)+10))
if n3==0{bJ=b
goto c
}
Fn13280(m,l0,b)
a=m.M
n4=m.ExcPending
if n4!=0{goto b
}
return b
aG: *_i32(a,uint32(b)+12)= -2
*_i32(a,uint32(b)+24)=cG
*_i32(a,uint32(b)+8)=aU&223
jC= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+20)=jC
n7= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=n7
eG= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+28)=eG
jD=Fn11462(m,eG<<4|8)
a=m.M
jE=m.ExcPending
if jE!=0{goto b
}
jF= *_i32(a,uint32(b)+12)
bK=jD-jF<<2
*_i32(a,uint32(b)+16)=bK
eH= *_i32(a,uint32(l0)+32)
cI= *_i32(a,uint32(l0)+20)
if uint32(eH)<uint32(cI){goto ba
}
eI=0
bb: *_i32(a,uint32(b)+32)=eI
*_i64(a,uint32(bK-8))= -1
eJ= *_i32(a,uint32(l0)+16)
jG= *_i32(a,uint32(b)+20)
jH= *_i32(a,uint32(b)+24)
if jG==jH{goto a7
}
bL=0
bc:cJ=bK+bL
ab=eJ+bL
cK= *_i32(a,uint32(ab+8))
if cK==0{goto bd
}
if cK&65280==0{aW=ab
goto E
}
if cK&255!=10{aV=ab
goto e
}
bM= *_i32(a,uint32(ab))
jI= *_i32(a,uint32(bM))
if jI!=1{aV=ab
goto e
}
cL=bM+8
jJ=int32(*_u8(a,uint32(bM)+16))
if jJ==7{goto be
}
bf:jL=int32(*_u8(a,uint32(bM)+17))
if jL==0{aW=cL
goto E
}
aV=cL
e:eK= *_i32(a,uint32(aV))
jM= *_i32(a,uint32(eK))
*_i32(a,uint32(eK))=jM+1
aW=aV
E:jN= *_i32(a,uint32(aW)+8)
jO= *_i32(a,uint32(aW)+4)
jP= *_i32(a,uint32(aW))
*_i32(a,uint32(cJ))=jP
*_i32(a,uint32(cJ+4))=jO
eL=jN
bg: *_i32(a,uint32(cJ+8))=eL
eM=bL+16
if cI<<4!=eM{bL=eM
goto bc
}
jQ=int32(*_u8(a,uint32(l0)+10))
if jQ==0{bJ=b
goto c
}
Fn13280(m,l0,b)
a=m.M
jR=m.ExcPending
if jR!=0{goto b
}
return b
ba:eI=eH
goto bb
bd:eL=0
goto bg
be:jK= *_i32(a,uint32(cL))
if jK==l0{aV=ab
goto e
}
goto bf
aH:eQ=eP
goto aI
aJ:base.MemoryFill(m,eR,int32(255),eT)
goto aK
bh:if bO&255!=0{goto bi
}
bj:h5=0
n=h5
o=h5
bk:X=n+aX
d5=n+e
h6= *_i32(a,uint32(d5+8))
if h6==12{goto bl
}
cp=h6
aJ=d5
bm:if cp!=0{goto bn
}
ig=o+1
ih=f<<5-32
m9=int32(*_u8(a,uint32(b)+10))
if m9==0{goto bo
}
H= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+20)=H
eb= *(*int32)(unsafe.Add(a,_consts[3]))
ec=eb*12
aM= *(*int32)(unsafe.Add(a,_consts[4]))
if eb==0{ei=H
goto F
}
iq=12
ir=ec-iq
nm=base.I32_div_u_s(ir,iq)
if nm&1==0{goto bp
}
ee=H
iv=aM
bq:if uint32(ir)<12{ei=ee
goto F
}
bA=ee
aN=iv
br:no= *_i32(a,uint32(aN))
if b==no{goto bs
}
bB=bA
bt:np= *_i32(a,uint32(aN+12))
if b==np{goto bu
}
eh=bB
bv:iA=aN+24
if iA!=aM+ec{bA=eh
aN=iA
goto br
}
ei=eh
F:if n!=ih{goto bw
}
Z=o
cC=H
aa=aM
et=ec
i0=eb
bx:if i0==0{c=b
d=Z
goto a
}
i1=12
i2=et-i1
nQ=base.I32_div_u_s(i2,i1)
if nQ&1==0{goto by
}
i3=aa
bz:if uint32(i2)<12{c=b
d=Z
goto a
}
aT=i3
bA:nT= *_i32(a,uint32(aT))
if nT!=b{goto G
}
i4=aT+4
nU= *_i32(a,uint32(i4))
if nU!=cC{goto G
}
*_i32(a,uint32(i4))=Z
G:nV= *_i32(a,uint32(aT+12))
if nV!=b{goto H
}
i5=aT+16
nW= *_i32(a,uint32(i5))
if nW!=cC{goto H
}
*_i32(a,uint32(i5))=Z
H:i6=aT+24
if i6!=aa+et{aT=i6
goto bA
}
c=b
d=Z
goto a
aL:if eU!=f{goto bh
}
if bO&255!=0{goto bB
}
bC:eV=0
g=eV
h=eV
bD:K=g+aX
cM=g+e
eW= *_i32(a,uint32(cM+8))
if eW==12{goto bE
}
cN=eW
ac=cM
bF:if cN&65280==0{bQ=ac
goto I
}
if cN&255!=10{aY=ac
goto f
}
bP= *_i32(a,uint32(ac))
jX= *_i32(a,uint32(bP))
if jX!=1{aY=ac
goto f
}
cO=bP+8
jY=int32(*_u8(a,uint32(bP)+16))
if jY==7{goto bG
}
bH:j0=int32(*_u8(a,uint32(bP)+17))
if j0==0{bQ=cO
goto I
}
aY=cO
f:eZ= *_i32(a,uint32(aY))
j1= *_i32(a,uint32(eZ))
*_i32(a,uint32(eZ))=j1+1
bQ=aY
I:n9= *_i64(a,uint32(bQ)+4)
j2= *_i32(a,uint32(bQ))
*_i32(a,uint32(K))=j2
*_i64(a,uint32(K+4))=n9
e0=g+e
e1=24
j3= *_i32(a,uint32(e0+e1))
j4= *_i32(a,uint32(b)+16)
j5= *_i32(a,uint32(b)+12)
e2=16
jb= *_i64(a,uint32(e0+e2))
e3=j4+(j5|base.I32_wrap_i64(jb))<<2
j6= *_i32(a,uint32(e3))
*_i32(a,uint32(K+12))=j6
*_i64(a,uint32(K+e2))=jb
*_i32(a,uint32(K+e1))=j3
*_i32(a,uint32(e3))=g
e4=h+1
e5=g+32
if f<<5!=e5{g=e5
h=e4
goto bD
}
c=b
d=e4
goto a
bB:Fn13280(m,l0,b)
a=m.M
jW=m.ExcPending
if jW!=0{goto b
}
goto bC
bI:e6=h+1
e7=f<<5-32
j7=int32(*_u8(a,uint32(b)+10))
if j7==0{goto bJ
}
y= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+20)=y
cU= *(*int32)(unsafe.Add(a,_consts[3]))
cV=cU*12
af= *(*int32)(unsafe.Add(a,_consts[4]))
if cU==0{c1=y
goto J
}
fh=12
fi=cV-fh
kj=base.I32_div_u_s(fi,fh)
if kj&1==0{goto bK
}
cX=y
fm=af
bL:if uint32(fi)<12{c1=cX
goto J
}
a0=cX
ag=fm
bM:kl= *_i32(a,uint32(ag))
if b==kl{goto bN
}
a1=a0
bO:km= *_i32(a,uint32(ag+12))
if b==km{goto bP
}
c0=a1
bQ:fr=ag+24
if fr!=af+cV{a0=c0
ag=fr
goto bM
}
c1=c0
J:if g!=e7{goto bR
}
N=h
bZ=y
O=af
dd=cV
fS=cU
bS:if fS==0{c=b
d=N
goto a
}
fT=12
fU=dd-fT
kM=base.I32_div_u_s(fU,fT)
if kM&1==0{goto bT
}
fV=O
bU:if uint32(fU)<12{c=b
d=N
goto a
}
am=fV
bV:kP= *_i32(a,uint32(am))
if kP!=b{goto K
}
fW=am+4
kQ= *_i32(a,uint32(fW))
if kQ!=bZ{goto K
}
*_i32(a,uint32(fW))=N
K:kR= *_i32(a,uint32(am+12))
if kR!=b{goto L
}
fX=am+16
kS= *_i32(a,uint32(fX))
if kS!=bZ{goto L
}
*_i32(a,uint32(fX))=N
L:fY=am+24
if fY!=O+dd{am=fY
goto bV
}
c=b
d=N
goto a
bE:eX= *_i32(a,uint32(cM))
eY= *_i32(a,uint32(eX)+8)
if eY==0{goto bI
}
cN=eY
ac=eX
goto bF
bG:jZ= *_i32(a,uint32(cO))
if jZ==l0{aY=ac
goto f
}
goto bH
bJ:if g==e7{c=b
d=h
goto a
}
cP=g
ad=h
x=K
cQ=e6
bW:bR=cP+e
e8=bR+32
e9= *_i32(a,uint32(bR+40))
if e9==12{goto bX
}
ae=e8
cR=e9
bY:if cR&65280==0{bT=ae
goto M
}
if cR&255!=10{aZ=ae
goto g
}
bS= *_i32(a,uint32(ae))
j8= *_i32(a,uint32(bS))
if j8!=1{aZ=ae
goto g
}
cS=bS+8
j9=int32(*_u8(a,uint32(bS)+16))
if j9==7{goto bZ
}
b0:kb=int32(*_u8(a,uint32(bS)+17))
if kb==0{bT=cS
goto M
}
aZ=cS
g:fc= *_i32(a,uint32(aZ))
kc= *_i32(a,uint32(fc))
*_i32(a,uint32(fc))=kc+1
bT=aZ
M:oa= *_i64(a,uint32(bT))
kd= *_i32(a,uint32(bT)+8)
*_i32(a,uint32(x)+8)=kd
*_i64(a,uint32(x))=oa
jc= *_i64(a,uint32(bR+48))
*_i64(a,uint32(x)+16)=jc
ke= *_i32(a,uint32(bR+56))
*_i32(a,uint32(x)+24)=ke
kf= *_i32(a,uint32(b)+12)
fd=(kf|base.I32_wrap_i64(jc))<<2
kg= *_i32(a,uint32(b)+16)
kh= *_i32(a,uint32(fd+kg))
*_i32(a,uint32(x)+12)=kh
ki= *_i32(a,uint32(b)+16)
*_i32(a,uint32(ki+fd))=ad<<5
fe= *_i32(a,uint32(b)+32)
if uint32(fe)<=uint32(ad){goto N
}
if uint32(cQ)<uint32(fe){goto N
}
*_i32(a,uint32(b)+32)=ad
N:cT=ad+1
ff=x+32
b1:fg=cP+32
if f<<5-32!=fg{cP=fg
ad=cT
x=ff
cQ=cQ+1
goto bW
}
c=b
d=cT
goto a
bX:fa= *_i32(a,uint32(e8))
fb= *_i32(a,uint32(fa)+8)
if fb==0{cT=ad
ff=x
goto b1
}
ae=fa
cR=fb
goto bY
bZ:ka= *_i32(a,uint32(cS))
if ka==l0{aZ=ae
goto g
}
goto b0
bK:kk= *_i32(a,uint32(af))
if b==kk{goto b2
}
fl=y
b3:cX=fl
fm=af+12
goto bL
b2:cW= *_i32(a,uint32(af)+4)
if uint32(cW)<uint32(y){goto b4
}
fj=y
b5:if uint32(h)<uint32(cW){goto b6
}
fk=y
b7:fl=fk
goto b3
b4:fj=cW
goto b5
b6:fk=fj
goto b7
bN:cY= *_i32(a,uint32(ag+4))
if uint32(cY)<uint32(a0){goto b8
}
fn=a0
b9:if uint32(h)<uint32(cY){goto ca
}
fo=a0
cb:a1=fo
goto bO
b8:fn=cY
goto b9
ca:fo=fn
goto cb
bP:cZ= *_i32(a,uint32(ag+16))
if uint32(cZ)<uint32(a1){goto cc
}
fp=a1
cd:if uint32(h)<uint32(cZ){goto ce
}
fq=a1
cf:c0=fq
goto bQ
cc:fp=cZ
goto cd
ce:fq=fp
goto cf
bR:a2=c1
p=h
L=g+e+32
z=K
a3=e6
cg:fs= *_i32(a,uint32(L)+8)
if fs==12{goto ch
}
ah=L
c2=fs
ci:if c2&65280==0{bV=ah
goto O
}
if c2&255!=10{a4=ah
goto h
}
bU= *_i32(a,uint32(ah))
kn= *_i32(a,uint32(bU))
if kn!=1{a4=ah
goto h
}
c3=bU+8
ko=int32(*_u8(a,uint32(bU)+16))
if ko==7{goto cj
}
ck:kq=int32(*_u8(a,uint32(bU)+17))
if kq==0{bV=c3
goto O
}
a4=c3
h:fv= *_i32(a,uint32(a4))
kr= *_i32(a,uint32(fv))
*_i32(a,uint32(fv))=kr+1
bV=a4
O:ob= *_i64(a,uint32(bV))
ks= *_i32(a,uint32(bV)+8)
*_i32(a,uint32(z)+8)=ks
*_i64(a,uint32(z))=ob
jd= *_i64(a,uint32(L)+16)
*_i64(a,uint32(z)+16)=jd
kt= *_i32(a,uint32(L)+24)
*_i32(a,uint32(z)+24)=kt
ku= *_i32(a,uint32(b)+12)
fw=(ku|base.I32_wrap_i64(jd))<<2
kv= *_i32(a,uint32(b)+16)
kw= *_i32(a,uint32(fw+kv))
*_i32(a,uint32(z)+12)=kw
kx= *_i32(a,uint32(b)+16)
*_i32(a,uint32(kx+fw))=p<<5
fx= *_i32(a,uint32(b)+32)
if uint32(fx)<=uint32(p){goto P
}
if uint32(a3)<uint32(fx){goto P
}
*_i32(a,uint32(b)+32)=p
P:if uint32(a2)<=uint32(a3){goto cl
}
fN=a2
cm:fO=fN
dc=p+1
fP=z+32
cn:fQ=L+32
if fQ!=bN{a2=fO
p=dc
L=fQ
z=fP
a3=a3+1
goto cg
}
kK= *(*int32)(unsafe.Add(a,_consts[4]))
kL= *_i32(a,uint32(l0)+20)
fR= *(*int32)(unsafe.Add(a,_consts[3]))
N=dc
bZ=kL
O=kK
dd=fR*12
fS=fR
goto bS
ch:ft= *_i32(a,uint32(L))
fu= *_i32(a,uint32(ft)+8)
if fu==0{fO=a2
dc=p
fP=z
goto cn
}
ah=ft
c2=fu
goto ci
cj:kp= *_i32(a,uint32(c3))
if kp==l0{a4=ah
goto h
}
goto ck
cl:q= *(*int32)(unsafe.Add(a,_consts[4]))
bW=12
bX=q+bW
c4= *(*int32)(unsafe.Add(a,_consts[3]))
fy=c4*bW
fz=q+fy
c5=fy-bW
ky=base.I32_div_u_s(c5,bW)
fA=ky&1
a5=a2
co:kz=int32(*_u8(a,uint32(b)+10))
if kz==0{goto Q
}
if c4==0{goto cp
}
if fA!=0{bY=q
goto i
}
kA= *_i32(a,uint32(q))
if kA!=b{bY=bX
goto i
}
kB= *_i32(a,uint32(q)+4)
if kB!=a5{bY=bX
goto i
}
*_i32(a,uint32(q)+4)=p
bY=bX
i:if uint32(c5)<12{goto Q
}
ai=bY
cq:kC= *_i32(a,uint32(ai))
if kC!=b{goto R
}
fB=ai+4
kD= *_i32(a,uint32(fB))
if kD!=a5{goto R
}
*_i32(a,uint32(fB))=p
R:kE= *_i32(a,uint32(ai+12))
if kE!=b{goto S
}
fC=ai+16
kF= *_i32(a,uint32(fC))
if kF!=a5{goto S
}
*_i32(a,uint32(fC))=p
S:fD=ai+24
if fD!=fz{ai=fD
goto cq
}
Q:aj= *_i32(a,uint32(b)+20)
if c4==0{goto cr
}
c6=a5+1
if fA!=0{goto cs
}
kG= *_i32(a,uint32(q))
if b!=kG{goto ct
}
c7= *_i32(a,uint32(q)+4)
if uint32(c7)<uint32(aj){goto cu
}
fE=aj
cv:if uint32(c7)<uint32(c6){goto cw
}
fF=fE
cx:fG=fF
cy:c8=fG
fH=bX
cz:if uint32(c5)<12{al=c8
goto j
}
ak=fH
a6=c8
cA:kH= *_i32(a,uint32(ak))
if b==kH{goto cB
}
a7=a6
cC:kI= *_i32(a,uint32(ak+12))
if b==kI{goto cD
}
db=a7
cE:fM=ak+24
if fM!=fz{ak=fM
a6=db
goto cA
}
al=db
j:if uint32(al)<=uint32(a3){a5=al
goto co
}
fN=al
goto cm
cp:kJ= *_i32(a,uint32(b)+20)
al=kJ
goto j
cr:al=aj
goto j
cs:c8=aj
fH=q
goto cz
ct:fG=aj
goto cy
cu:fE=c7
goto cv
cw:fF=aj
goto cx
cB:c9= *_i32(a,uint32(ak+4))
if uint32(c9)<uint32(a6){goto cF
}
fI=a6
cG:if uint32(c9)<uint32(c6){goto cH
}
fJ=fI
cI:a7=fJ
goto cC
cF:fI=c9
goto cG
cH:fJ=a6
goto cI
cD:da= *_i32(a,uint32(ak+16))
if uint32(da)<uint32(a7){goto cJ
}
fK=a7
cK:if uint32(da)<uint32(c6){goto cL
}
fL=fK
cM:db=fL
goto cE
cJ:fK=da
goto cK
cL:fL=a7
goto cM
bT:kN= *_i32(a,uint32(O))
if kN!=b{goto T
}
kO= *_i32(a,uint32(O)+4)
if kO!=bZ{goto T
}
*_i32(a,uint32(O)+4)=N
T:fV=O+12
goto bU
aM:if bO&255!=0{goto cN
}
cO:fZ=0
i=fZ
j=fZ
cP:P=i+aX
de=i+e
f0= *_i32(a,uint32(de+8))
if f0==12{goto cQ
}
df=f0
an=de
cR:if df&65280==0{b1=an
goto U
}
if df&255!=10{a8=an
goto k
}
b0= *_i32(a,uint32(an))
kU= *_i32(a,uint32(b0))
if kU!=1{a8=an
goto k
}
dg=b0+8
kV=int32(*_u8(a,uint32(b0)+16))
if kV==7{goto cS
}
cT:kX=int32(*_u8(a,uint32(b0)+17))
if kX==0{b1=dg
goto U
}
a8=dg
k:f3= *_i32(a,uint32(a8))
kY= *_i32(a,uint32(f3))
*_i32(a,uint32(f3))=kY+1
b1=a8
U:oc= *_i64(a,uint32(b1)+4)
kZ= *_i32(a,uint32(b1))
*_i32(a,uint32(P))=kZ
*_i64(a,uint32(P+4))=oc
f4=16
f5=i+e
je= *_i64(a,uint32(f5+f4))
*_i64(a,uint32(P+f4))=je
f6=24
a9= *_i32(a,uint32(f5+f6))
*_i32(a,uint32(P+f6))=a9
if a9==0{goto V
}
k0=int32(*_u8(a,uint32(a9)+4))
if k0&64!=0{goto V
}
k1= *_i32(a,uint32(a9))
*_i32(a,uint32(a9))=k1+1
V:k2= *_i32(a,uint32(b)+16)
k3= *_i32(a,uint32(b)+12)
f7=k2+(k3|base.I32_wrap_i64(je))<<2
k4= *_i32(a,uint32(f7))
*_i32(a,uint32(P+12))=k4
*_i32(a,uint32(f7))=i
f8=j+1
f9=i+32
if f<<5!=f9{i=f9
j=f8
goto cP
}
c=b
d=f8
goto a
cN:Fn13280(m,l0,b)
a=m.M
kT=m.ExcPending
if kT!=0{goto b
}
goto cO
cU:ga=j+1
gb=f<<5-32
k5=int32(*_u8(a,uint32(b)+10))
if k5==0{goto cV
}
B= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+20)=B
dm= *(*int32)(unsafe.Add(a,_consts[3]))
dn=dm*12
aq= *(*int32)(unsafe.Add(a,_consts[4]))
if dm==0{dt=B
goto W
}
gl=12
gm=dn-gl
li=base.I32_div_u_s(gm,gl)
if li&1==0{goto cW
}
dp=B
gr=aq
cX:if uint32(gm)<12{dt=dp
goto W
}
bc=dp
ar=gr
cY:lk= *_i32(a,uint32(ar))
if b==lk{goto cZ
}
bd=bc
c0:ll= *_i32(a,uint32(ar+12))
if b==ll{goto c1
}
ds=bd
c2:gw=ar+24
if gw!=aq+dn{bc=ds
ar=gw
goto cY
}
dt=ds
W:if i!=gb{goto c3
}
R=j
ca=B
S=aq
dF=dn
gX=dm
c4:if gX==0{c=b
d=R
goto a
}
gY=12
gZ=dF-gY
lM=base.I32_div_u_s(gZ,gY)
if lM&1==0{goto c5
}
g0=S
c6:if uint32(gZ)<12{c=b
d=R
goto a
}
ax=g0
c7:lP= *_i32(a,uint32(ax))
if lP!=b{goto X
}
g1=ax+4
lQ= *_i32(a,uint32(g1))
if lQ!=ca{goto X
}
*_i32(a,uint32(g1))=R
X:lR= *_i32(a,uint32(ax+12))
if lR!=b{goto Y
}
g2=ax+16
lS= *_i32(a,uint32(g2))
if lS!=ca{goto Y
}
*_i32(a,uint32(g2))=R
Y:g3=ax+24
if g3!=S+dF{ax=g3
goto c7
}
c=b
d=R
goto a
cQ:f1= *_i32(a,uint32(de))
f2= *_i32(a,uint32(f1)+8)
if f2==0{goto cU
}
df=f2
an=f1
goto cR
cS:kW= *_i32(a,uint32(dg))
if kW==l0{a8=an
goto k
}
goto cT
cV:if i==gb{c=b
d=j
goto a
}
dh=i
ao=j
A=P
di=ga
c8:b2=dh+e
gc=b2+32
gd= *_i32(a,uint32(b2+40))
if gd==12{goto c9
}
ap=gc
dj=gd
da:if dj&65280==0{b4=ap
goto Z
}
if dj&255!=10{ba=ap
goto l
}
b3= *_i32(a,uint32(ap))
k6= *_i32(a,uint32(b3))
if k6!=1{ba=ap
goto l
}
dk=b3+8
k7=int32(*_u8(a,uint32(b3)+16))
if k7==7{goto db
}
dc:k9=int32(*_u8(a,uint32(b3)+17))
if k9==0{b4=dk
goto Z
}
ba=dk
l:gg= *_i32(a,uint32(ba))
la= *_i32(a,uint32(gg))
*_i32(a,uint32(gg))=la+1
b4=ba
Z:od= *_i64(a,uint32(b4))
lb= *_i32(a,uint32(b4)+8)
*_i32(a,uint32(A)+8)=lb
*_i64(a,uint32(A))=od
jf= *_i64(a,uint32(b2+48))
*_i64(a,uint32(A)+16)=jf
bb= *_i32(a,uint32(b2+56))
*_i32(a,uint32(A)+24)=bb
if bb==0{goto aa
}
lc=int32(*_u8(a,uint32(bb)+4))
if lc&64!=0{goto aa
}
ld= *_i32(a,uint32(bb))
*_i32(a,uint32(bb))=ld+1
aa:le= *_i32(a,uint32(b)+12)
gh=(le|base.I32_wrap_i64(jf))<<2
lf= *_i32(a,uint32(b)+16)
lg= *_i32(a,uint32(gh+lf))
*_i32(a,uint32(A)+12)=lg
lh= *_i32(a,uint32(b)+16)
*_i32(a,uint32(lh+gh))=ao<<5
gi= *_i32(a,uint32(b)+32)
if uint32(gi)<=uint32(ao){goto ab
}
if uint32(di)<uint32(gi){goto ab
}
*_i32(a,uint32(b)+32)=ao
ab:dl=ao+1
gj=A+32
dd:gk=dh+32
if f<<5-32!=gk{dh=gk
ao=dl
A=gj
di=di+1
goto c8
}
c=b
d=dl
goto a
c9:ge= *_i32(a,uint32(gc))
gf= *_i32(a,uint32(ge)+8)
if gf==0{dl=ao
gj=A
goto dd
}
ap=ge
dj=gf
goto da
db:k8= *_i32(a,uint32(dk))
if k8==l0{ba=ap
goto l
}
goto dc
cW:lj= *_i32(a,uint32(aq))
if b==lj{goto de
}
gq=B
df:dp=gq
gr=aq+12
goto cX
de:do= *_i32(a,uint32(aq)+4)
if uint32(do)<uint32(B){goto dg
}
gn=B
dh:if uint32(j)<uint32(do){goto di
}
gp=B
dj:gq=gp
goto df
dg:gn=do
goto dh
di:gp=gn
goto dj
cZ:dq= *_i32(a,uint32(ar+4))
if uint32(dq)<uint32(bc){goto dk
}
gs=bc
dl:if uint32(j)<uint32(dq){goto dm
}
gt=bc
dn:bd=gt
goto c0
dk:gs=dq
goto dl
dm:gt=gs
goto dn
c1:dr= *_i32(a,uint32(ar+16))
if uint32(dr)<uint32(bd){goto do
}
gu=bd
dp:if uint32(j)<uint32(dr){goto dq
}
gv=bd
dr:ds=gv
goto c2
do:gu=dr
goto dp
dq:gv=gu
goto dr
c3:be=dt
r=j
Q=i+e+32
C=P
bf=ga
ds:gx= *_i32(a,uint32(Q)+8)
if gx==12{goto dt
}
as=Q
du=gx
du:if du&65280==0{b6=as
goto ac
}
if du&255!=10{bg=as
goto m
}
b5= *_i32(a,uint32(as))
lm= *_i32(a,uint32(b5))
if lm!=1{bg=as
goto m
}
dv=b5+8
ln=int32(*_u8(a,uint32(b5)+16))
if ln==7{goto dv
}
dw:lp=int32(*_u8(a,uint32(b5)+17))
if lp==0{b6=dv
goto ac
}
bg=dv
m:gA= *_i32(a,uint32(bg))
lq= *_i32(a,uint32(gA))
*_i32(a,uint32(gA))=lq+1
b6=bg
ac:oe= *_i64(a,uint32(b6))
lr= *_i32(a,uint32(b6)+8)
*_i32(a,uint32(C)+8)=lr
*_i64(a,uint32(C))=oe
jg= *_i64(a,uint32(Q)+16)
*_i64(a,uint32(C)+16)=jg
bh= *_i32(a,uint32(Q)+24)
*_i32(a,uint32(C)+24)=bh
if bh==0{goto ad
}
ls=int32(*_u8(a,uint32(bh)+4))
if ls&64!=0{goto ad
}
lt= *_i32(a,uint32(bh))
*_i32(a,uint32(bh))=lt+1
ad:lu= *_i32(a,uint32(b)+12)
gB=(lu|base.I32_wrap_i64(jg))<<2
lv= *_i32(a,uint32(b)+16)
lw= *_i32(a,uint32(gB+lv))
*_i32(a,uint32(C)+12)=lw
lx= *_i32(a,uint32(b)+16)
*_i32(a,uint32(lx+gB))=r<<5
gC= *_i32(a,uint32(b)+32)
if uint32(gC)<=uint32(r){goto ae
}
if uint32(bf)<uint32(gC){goto ae
}
*_i32(a,uint32(b)+32)=r
ae:if uint32(be)<=uint32(bf){goto dx
}
gS=be
dy:gT=gS
dE=r+1
gU=C+32
dz:gV=Q+32
if gV!=bN{be=gT
r=dE
Q=gV
C=gU
bf=bf+1
goto ds
}
lK= *(*int32)(unsafe.Add(a,_consts[4]))
lL= *_i32(a,uint32(l0)+20)
gW= *(*int32)(unsafe.Add(a,_consts[3]))
R=dE
ca=lL
S=lK
dF=gW*12
gX=gW
goto c4
dt:gy= *_i32(a,uint32(Q))
gz= *_i32(a,uint32(gy)+8)
if gz==0{gT=be
dE=r
gU=C
goto dz
}
as=gy
du=gz
goto du
dv:lo= *_i32(a,uint32(dv))
if lo==l0{bg=as
goto m
}
goto dw
dx:s= *(*int32)(unsafe.Add(a,_consts[4]))
b7=12
b8=s+b7
dw= *(*int32)(unsafe.Add(a,_consts[3]))
gD=dw*b7
gE=s+gD
dx=gD-b7
ly=base.I32_div_u_s(dx,b7)
gF=ly&1
bi=be
dA:lz=int32(*_u8(a,uint32(b)+10))
if lz==0{goto af
}
if dw==0{goto dB
}
if gF!=0{b9=s
goto n
}
lA= *_i32(a,uint32(s))
if lA!=b{b9=b8
goto n
}
lB= *_i32(a,uint32(s)+4)
if lB!=bi{b9=b8
goto n
}
*_i32(a,uint32(s)+4)=r
b9=b8
n:if uint32(dx)<12{goto af
}
at=b9
dC:lC= *_i32(a,uint32(at))
if lC!=b{goto ag
}
gG=at+4
lD= *_i32(a,uint32(gG))
if lD!=bi{goto ag
}
*_i32(a,uint32(gG))=r
ag:lE= *_i32(a,uint32(at+12))
if lE!=b{goto ah
}
gH=at+16
lF= *_i32(a,uint32(gH))
if lF!=bi{goto ah
}
*_i32(a,uint32(gH))=r
ah:gI=at+24
if gI!=gE{at=gI
goto dC
}
af:au= *_i32(a,uint32(b)+20)
if dw==0{goto dD
}
dy=bi+1
if gF!=0{goto dE
}
lG= *_i32(a,uint32(s))
if b!=lG{goto dF
}
dz= *_i32(a,uint32(s)+4)
if uint32(dz)<uint32(au){goto dG
}
gJ=au
dH:if uint32(dz)<uint32(dy){goto dI
}
gK=gJ
dJ:gL=gK
dK:dA=gL
gM=b8
dL:if uint32(dx)<12{aw=dA
goto o
}
av=gM
bj=dA
dM:lH= *_i32(a,uint32(av))
if b==lH{goto dN
}
bk=bj
dO:lI= *_i32(a,uint32(av+12))
if b==lI{goto dP
}
dD=bk
dQ:gR=av+24
if gR!=gE{av=gR
bj=dD
goto dM
}
aw=dD
o:if uint32(aw)<=uint32(bf){bi=aw
goto dA
}
gS=aw
goto dy
dB:lJ= *_i32(a,uint32(b)+20)
aw=lJ
goto o
dD:aw=au
goto o
dE:dA=au
gM=s
goto dL
dF:gL=au
goto dK
dG:gJ=dz
goto dH
dI:gK=au
goto dJ
dN:dB= *_i32(a,uint32(av+4))
if uint32(dB)<uint32(bj){goto dR
}
gN=bj
dS:if uint32(dB)<uint32(dy){goto dT
}
gO=gN
dU:bk=gO
goto dO
dR:gN=dB
goto dS
dT:gO=bj
goto dU
dP:dC= *_i32(a,uint32(av+16))
if uint32(dC)<uint32(bk){goto dV
}
gP=bk
dW:if uint32(dC)<uint32(dy){goto dX
}
gQ=gP
dY:dD=gQ
goto dQ
dV:gP=dC
goto dW
dX:gQ=bk
goto dY
c5:lN= *_i32(a,uint32(S))
if lN!=b{goto ai
}
lO= *_i32(a,uint32(S)+4)
if lO!=ca{goto ai
}
*_i32(a,uint32(S)+4)=R
ai:g0=S+12
goto c6
aN:Fn13280(m,l0,b)
a=m.M
lT=m.ExcPending
if lT!=0{goto b
}
goto aO
aQ:g6= *_i32(a,uint32(dG))
lU= *_i32(a,uint32(g6)+8)
cb=lU
ay=g6
goto aR
aS:if cb&65280==0{cd=ay
goto aj
}
if cb&255!=10{bl=ay
goto p
}
cc= *_i32(a,uint32(ay))
lV= *_i32(a,uint32(cc))
if lV!=1{bl=ay
goto p
}
dH=cc+8
lW=int32(*_u8(a,uint32(cc)+16))
if lW==7{goto dZ
}
d0:lY=int32(*_u8(a,uint32(cc)+17))
if lY==0{cd=dH
goto aj
}
bl=dH
p:g7= *_i32(a,uint32(bl))
lZ= *_i32(a,uint32(g7))
*_i32(a,uint32(g7))=lZ+1
cd=bl
aj:of= *_i64(a,uint32(cd)+4)
l1= *_i32(a,uint32(cd))
*_i32(a,uint32(T))=l1
*_i64(a,uint32(T+4))=of
g8=16
g9=k+e
jh= *_i64(a,uint32(g9+g8))
*_i64(a,uint32(T+g8))=jh
ha=24
bm= *_i32(a,uint32(g9+ha))
*_i32(a,uint32(T+ha))=bm
if bm==0{goto ak
}
l2=int32(*_u8(a,uint32(bm)+4))
if l2&64!=0{goto ak
}
l3= *_i32(a,uint32(bm))
*_i32(a,uint32(bm))=l3+1
ak:l4= *_i32(a,uint32(b)+16)
l5= *_i32(a,uint32(b)+12)
hb=l4+(l5|base.I32_wrap_i64(jh))<<2
l6= *_i32(a,uint32(hb))
*_i32(a,uint32(T+12))=l6
*_i32(a,uint32(hb))=k
hc=l+1
hd=k+32
if f<<5!=hd{k=hd
l=hc
goto aP
}
c=b
d=hc
goto a
dZ:lX= *_i32(a,uint32(dH))
if lX==l0{bl=ay
goto p
}
goto d0
aT:if k==hf{c=b
d=l
goto a
}
dI=k
az=l
D=T
dJ=he
d1:ce=dI+e
hg=ce+32
hh= *_i32(a,uint32(ce+40))
if hh==12{goto d2
}
cf=hh
aA=hg
d3:if cf!=0{goto d4
}
dL=az
hm=D
d5:hn=dI+32
if f<<5-32!=hn{dI=hn
az=dL
D=hm
dJ=dJ+1
goto d1
}
c=b
d=dL
goto a
d2:hi= *_i32(a,uint32(hg))
l8= *_i32(a,uint32(hi)+8)
cf=l8
aA=hi
goto d3
d4:if cf&65280==0{ch=aA
goto al
}
if cf&255!=10{bn=aA
goto q
}
cg= *_i32(a,uint32(aA))
l9= *_i32(a,uint32(cg))
if l9!=1{bn=aA
goto q
}
dK=cg+8
ma=int32(*_u8(a,uint32(cg)+16))
if ma==7{goto d6
}
d7:mc=int32(*_u8(a,uint32(cg)+17))
if mc==0{ch=dK
goto al
}
bn=dK
q:hj= *_i32(a,uint32(bn))
md= *_i32(a,uint32(hj))
*_i32(a,uint32(hj))=md+1
ch=bn
al:og= *_i64(a,uint32(ch))
me= *_i32(a,uint32(ch)+8)
*_i32(a,uint32(D)+8)=me
*_i64(a,uint32(D))=og
ji= *_i64(a,uint32(ce+48))
*_i64(a,uint32(D)+16)=ji
bo= *_i32(a,uint32(ce+56))
*_i32(a,uint32(D)+24)=bo
if bo==0{goto am
}
mf=int32(*_u8(a,uint32(bo)+4))
if mf&64!=0{goto am
}
mg= *_i32(a,uint32(bo))
*_i32(a,uint32(bo))=mg+1
am:mh= *_i32(a,uint32(b)+12)
hk=(mh|base.I32_wrap_i64(ji))<<2
mi= *_i32(a,uint32(b)+16)
mj= *_i32(a,uint32(hk+mi))
*_i32(a,uint32(D)+12)=mj
mk= *_i32(a,uint32(b)+16)
*_i32(a,uint32(mk+hk))=az<<5
hl= *_i32(a,uint32(b)+32)
if uint32(hl)<=uint32(az){goto an
}
if uint32(dJ)<uint32(hl){goto an
}
*_i32(a,uint32(b)+32)=az
an:dL=az+1
hm=D+32
goto d5
d6:mb= *_i32(a,uint32(dK))
if mb==l0{bn=aA
goto q
}
goto d7
aU:mm= *_i32(a,uint32(aB))
if b==mm{goto d8
}
hs=E
d9:dP=hs
ht=aB+12
goto aV
d8:dO= *_i32(a,uint32(aB)+4)
if uint32(dO)<uint32(E){goto ea
}
hq=E
eb:if uint32(l)<uint32(dO){goto ec
}
hr=E
ed:hs=hr
goto d9
ea:hq=dO
goto eb
ec:hr=hq
goto ed
aX:dQ= *_i32(a,uint32(aC+4))
if uint32(dQ)<uint32(bp){goto ee
}
hu=bp
ef:if uint32(l)<uint32(dQ){goto eg
}
hv=bp
eh:bq=hv
goto aY
ee:hu=dQ
goto ef
eg:hv=hu
goto eh
aZ:dR= *_i32(a,uint32(aC+16))
if uint32(dR)<uint32(bq){goto ei
}
hw=bq
ej:if uint32(l)<uint32(dR){goto ek
}
hx=bq
el:dS=hx
goto a0
ei:hw=dR
goto ej
ek:hx=hw
goto el
a1:br=dT
t=l
U=k+e+32
F=T
bs=he
em:hz= *_i32(a,uint32(U)+8)
if hz==12{goto en
}
aD=U
ci=hz
eo:if ci!=0{goto ep
}
hU=br
d3=t
hV=F
eq:hW=U+32
if hW!=bN{br=hU
t=d3
U=hW
F=hV
bs=bs+1
goto em
}
mO= *(*int32)(unsafe.Add(a,_consts[4]))
mP= *_i32(a,uint32(l0)+20)
hX= *(*int32)(unsafe.Add(a,_consts[3]))
V=d3
co=mP
W=mO
d4=hX*12
hY=hX
goto a2
en:hA= *_i32(a,uint32(U))
mp= *_i32(a,uint32(hA)+8)
aD=hA
ci=mp
goto eo
ep:if ci&65280==0{ck=aD
goto ao
}
if ci&255!=10{bt=aD
goto r
}
cj= *_i32(a,uint32(aD))
mq= *_i32(a,uint32(cj))
if mq!=1{bt=aD
goto r
}
dU=cj+8
mr=int32(*_u8(a,uint32(cj)+16))
if mr==7{goto er
}
es:mt=int32(*_u8(a,uint32(cj)+17))
if mt==0{ck=dU
goto ao
}
bt=dU
r:hB= *_i32(a,uint32(bt))
mu= *_i32(a,uint32(hB))
*_i32(a,uint32(hB))=mu+1
ck=bt
ao:oh= *_i64(a,uint32(ck))
mv= *_i32(a,uint32(ck)+8)
*_i32(a,uint32(F)+8)=mv
*_i64(a,uint32(F))=oh
jj= *_i64(a,uint32(U)+16)
*_i64(a,uint32(F)+16)=jj
bu= *_i32(a,uint32(U)+24)
*_i32(a,uint32(F)+24)=bu
if bu==0{goto ap
}
mw=int32(*_u8(a,uint32(bu)+4))
if mw&64!=0{goto ap
}
mx= *_i32(a,uint32(bu))
*_i32(a,uint32(bu))=mx+1
ap:my= *_i32(a,uint32(b)+12)
hC=(my|base.I32_wrap_i64(jj))<<2
mz= *_i32(a,uint32(b)+16)
mA= *_i32(a,uint32(hC+mz))
*_i32(a,uint32(F)+12)=mA
mB= *_i32(a,uint32(b)+16)
*_i32(a,uint32(mB+hC))=t<<5
hD= *_i32(a,uint32(b)+32)
if uint32(hD)<=uint32(t){goto aq
}
if uint32(bs)<uint32(hD){goto aq
}
*_i32(a,uint32(b)+32)=t
aq:if uint32(br)<=uint32(bs){goto et
}
hT=br
eu:hU=hT
d3=t+1
hV=F+32
goto eq
er:ms= *_i32(a,uint32(dU))
if ms==l0{bt=aD
goto r
}
goto es
et:u= *(*int32)(unsafe.Add(a,_consts[4]))
cl=12
cm=u+cl
dV= *(*int32)(unsafe.Add(a,_consts[3]))
hE=dV*cl
hF=u+hE
dW=hE-cl
mC=base.I32_div_u_s(dW,cl)
hG=mC&1
bv=br
ev:mD=int32(*_u8(a,uint32(b)+10))
if mD==0{goto ar
}
if dV==0{goto ew
}
if hG!=0{cn=u
goto s
}
mE= *_i32(a,uint32(u))
if mE!=b{cn=cm
goto s
}
mF= *_i32(a,uint32(u)+4)
if mF!=bv{cn=cm
goto s
}
*_i32(a,uint32(u)+4)=t
cn=cm
s:if uint32(dW)<12{goto ar
}
aE=cn
ex:mG= *_i32(a,uint32(aE))
if mG!=b{goto as
}
hH=aE+4
mH= *_i32(a,uint32(hH))
if mH!=bv{goto as
}
*_i32(a,uint32(hH))=t
as:mI= *_i32(a,uint32(aE+12))
if mI!=b{goto at
}
hI=aE+16
mJ= *_i32(a,uint32(hI))
if mJ!=bv{goto at
}
*_i32(a,uint32(hI))=t
at:hJ=aE+24
if hJ!=hF{aE=hJ
goto ex
}
ar:aF= *_i32(a,uint32(b)+20)
if dV==0{goto ey
}
dX=bv+1
if hG!=0{goto ez
}
mK= *_i32(a,uint32(u))
if b!=mK{goto eA
}
dY= *_i32(a,uint32(u)+4)
if uint32(dY)<uint32(aF){goto eB
}
hK=aF
eC:if uint32(dY)<uint32(dX){goto eD
}
hL=hK
eE:hM=hL
eF:dZ=hM
hN=cm
eG:if uint32(dW)<12{aH=dZ
goto t
}
aG=hN
bw=dZ
eH:mL= *_i32(a,uint32(aG))
if b==mL{goto eI
}
bx=bw
eJ:mM= *_i32(a,uint32(aG+12))
if b==mM{goto eK
}
d2=bx
eL:hS=aG+24
if hS!=hF{aG=hS
bw=d2
goto eH
}
aH=d2
t:if uint32(aH)<=uint32(bs){bv=aH
goto ev
}
hT=aH
goto eu
ew:mN= *_i32(a,uint32(b)+20)
aH=mN
goto t
ey:aH=aF
goto t
ez:dZ=aF
hN=u
goto eG
eA:hM=aF
goto eF
eB:hK=dY
goto eC
eD:hL=aF
goto eE
eI:d0= *_i32(a,uint32(aG+4))
if uint32(d0)<uint32(bw){goto eM
}
hO=bw
eN:if uint32(d0)<uint32(dX){goto eO
}
hP=hO
eP:bx=hP
goto eJ
eM:hO=d0
goto eN
eO:hP=bw
goto eP
eK:d1= *_i32(a,uint32(aG+16))
if uint32(d1)<uint32(bx){goto eQ
}
hQ=bx
eR:if uint32(d1)<uint32(dX){goto eS
}
hR=hQ
eT:d2=hR
goto eL
eQ:hQ=d1
goto eR
eS:hR=bx
goto eT
a3:mR= *_i32(a,uint32(W))
if mR!=b{goto au
}
mS= *_i32(a,uint32(W)+4)
if mS!=co{goto au
}
*_i32(a,uint32(W)+4)=V
au:h1=W+12
goto a4
bi:Fn13280(m,l0,b)
a=m.M
mX=m.ExcPending
if mX!=0{goto b
}
goto bj
bl:h7= *_i32(a,uint32(d5))
mY= *_i32(a,uint32(h7)+8)
cp=mY
aJ=h7
goto bm
bn:if cp&65280==0{cr=aJ
goto av
}
if cp&255!=10{by=aJ
goto u
}
cq= *_i32(a,uint32(aJ))
mZ= *_i32(a,uint32(cq))
if mZ!=1{by=aJ
goto u
}
d6=cq+8
m0=int32(*_u8(a,uint32(cq)+16))
if m0==7{goto eU
}
eV:m2=int32(*_u8(a,uint32(cq)+17))
if m2==0{cr=d6
goto av
}
by=d6
u:h8= *_i32(a,uint32(by))
m3= *_i32(a,uint32(h8))
*_i32(a,uint32(h8))=m3+1
cr=by
av:oi= *_i64(a,uint32(cr)+4)
m4= *_i32(a,uint32(cr))
*_i32(a,uint32(X))=m4
*_i64(a,uint32(X+4))=oi
h9=n+e
ia=24
m5= *_i32(a,uint32(h9+ia))
m6= *_i32(a,uint32(b)+16)
m7= *_i32(a,uint32(b)+12)
ib=16
jk= *_i64(a,uint32(h9+ib))
ic=m6+(m7|base.I32_wrap_i64(jk))<<2
m8= *_i32(a,uint32(ic))
*_i32(a,uint32(X+12))=m8
*_i64(a,uint32(X+ib))=jk
*_i32(a,uint32(X+ia))=m5
*_i32(a,uint32(ic))=n
id=o+1
ie=n+32
if f<<5!=ie{n=ie
o=id
goto bk
}
c=b
d=id
goto a
eU:m1= *_i32(a,uint32(d6))
if m1==l0{by=aJ
goto u
}
goto eV
bo:if n==ih{c=b
d=o
goto a
}
d7=n
aK=o
G=X
d8=ig
eW:cs=d7+e
ii=cs+32
ij= *_i32(a,uint32(cs+40))
if ij==12{goto eX
}
ct=ij
aL=ii
eY:if ct!=0{goto eZ
}
ea=aK
io=G
e0:ip=d7+32
if f<<5-32!=ip{d7=ip
aK=ea
G=io
d8=d8+1
goto eW
}
c=b
d=ea
goto a
eX:ik= *_i32(a,uint32(ii))
na= *_i32(a,uint32(ik)+8)
ct=na
aL=ik
goto eY
eZ:if ct&65280==0{cv=aL
goto aw
}
if ct&255!=10{bz=aL
goto v
}
cu= *_i32(a,uint32(aL))
nb= *_i32(a,uint32(cu))
if nb!=1{bz=aL
goto v
}
d9=cu+8
nc=int32(*_u8(a,uint32(cu)+16))
if nc==7{goto e1
}
e2:ne=int32(*_u8(a,uint32(cu)+17))
if ne==0{cv=d9
goto aw
}
bz=d9
v:il= *_i32(a,uint32(bz))
nf= *_i32(a,uint32(il))
*_i32(a,uint32(il))=nf+1
cv=bz
aw:oj= *_i64(a,uint32(cv))
ng= *_i32(a,uint32(cv)+8)
*_i32(a,uint32(G)+8)=ng
*_i64(a,uint32(G))=oj
jl= *_i64(a,uint32(cs+48))
*_i64(a,uint32(G)+16)=jl
nh= *_i32(a,uint32(cs+56))
*_i32(a,uint32(G)+24)=nh
ni= *_i32(a,uint32(b)+12)
im=(ni|base.I32_wrap_i64(jl))<<2
nj= *_i32(a,uint32(b)+16)
nk= *_i32(a,uint32(im+nj))
*_i32(a,uint32(G)+12)=nk
nl= *_i32(a,uint32(b)+16)
*_i32(a,uint32(nl+im))=aK<<5
in= *_i32(a,uint32(b)+32)
if uint32(in)<=uint32(aK){goto ax
}
if uint32(d8)<uint32(in){goto ax
}
*_i32(a,uint32(b)+32)=aK
ax:ea=aK+1
io=G+32
goto e0
e1:nd= *_i32(a,uint32(d9))
if nd==l0{bz=aL
goto v
}
goto e2
bp:nn= *_i32(a,uint32(aM))
if b==nn{goto e3
}
iu=H
e4:ee=iu
iv=aM+12
goto bq
e3:ed= *_i32(a,uint32(aM)+4)
if uint32(ed)<uint32(H){goto e5
}
is=H
e6:if uint32(o)<uint32(ed){goto e7
}
it=H
e8:iu=it
goto e4
e5:is=ed
goto e6
e7:it=is
goto e8
bs:ef= *_i32(a,uint32(aN+4))
if uint32(ef)<uint32(bA){goto e9
}
iw=bA
fa:if uint32(o)<uint32(ef){goto fb
}
ix=bA
fc:bB=ix
goto bt
e9:iw=ef
goto fa
fb:ix=iw
goto fc
bu:eg= *_i32(a,uint32(aN+16))
if uint32(eg)<uint32(bB){goto fd
}
iy=bB
fe:if uint32(o)<uint32(eg){goto ff
}
iz=bB
fg:eh=iz
goto bv
fd:iy=eg
goto fe
ff:iz=iy
goto fg
bw:bC=ei
v=o
Y=n+e+32
I=X
bD=ig
fh:iB= *_i32(a,uint32(Y)+8)
if iB==12{goto fi
}
aO=Y
cw=iB
fj:if cw!=0{goto fk
}
iW=bC
es=v
iX=I
fl:iY=Y+32
if iY!=bN{bC=iW
v=es
Y=iY
I=iX
bD=bD+1
goto fh
}
nO= *(*int32)(unsafe.Add(a,_consts[4]))
nP= *_i32(a,uint32(l0)+20)
iZ= *(*int32)(unsafe.Add(a,_consts[3]))
Z=es
cC=nP
aa=nO
et=iZ*12
i0=iZ
goto bx
fi:iC= *_i32(a,uint32(Y))
nq= *_i32(a,uint32(iC)+8)
aO=iC
cw=nq
goto fj
fk:if cw&65280==0{cy=aO
goto ay
}
if cw&255!=10{bE=aO
goto w
}
cx= *_i32(a,uint32(aO))
nr= *_i32(a,uint32(cx))
if nr!=1{bE=aO
goto w
}
ej=cx+8
ns=int32(*_u8(a,uint32(cx)+16))
if ns==7{goto fm
}
fn:nu=int32(*_u8(a,uint32(cx)+17))
if nu==0{cy=ej
goto ay
}
bE=ej
w:iD= *_i32(a,uint32(bE))
nv= *_i32(a,uint32(iD))
*_i32(a,uint32(iD))=nv+1
cy=bE
ay:ok= *_i64(a,uint32(cy))
nw= *_i32(a,uint32(cy)+8)
*_i32(a,uint32(I)+8)=nw
*_i64(a,uint32(I))=ok
jm= *_i64(a,uint32(Y)+16)
*_i64(a,uint32(I)+16)=jm
nx= *_i32(a,uint32(Y)+24)
*_i32(a,uint32(I)+24)=nx
ny= *_i32(a,uint32(b)+12)
iE=(ny|base.I32_wrap_i64(jm))<<2
nz= *_i32(a,uint32(b)+16)
nA= *_i32(a,uint32(iE+nz))
*_i32(a,uint32(I)+12)=nA
nB= *_i32(a,uint32(b)+16)
*_i32(a,uint32(nB+iE))=v<<5
iF= *_i32(a,uint32(b)+32)
if uint32(iF)<=uint32(v){goto az
}
if uint32(bD)<uint32(iF){goto az
}
*_i32(a,uint32(b)+32)=v
az:if uint32(bC)<=uint32(bD){goto fo
}
iV=bC
fp:iW=iV
es=v+1
iX=I+32
goto fl
fm:nt= *_i32(a,uint32(ej))
if nt==l0{bE=aO
goto w
}
goto fn
fo:w= *(*int32)(unsafe.Add(a,_consts[4]))
cz=12
cA=w+cz
ek= *(*int32)(unsafe.Add(a,_consts[3]))
iG=ek*cz
iH=w+iG
el=iG-cz
nC=base.I32_div_u_s(el,cz)
iI=nC&1
bF=bC
fq:nD=int32(*_u8(a,uint32(b)+10))
if nD==0{goto aA
}
if ek==0{goto fr
}
if iI!=0{cB=w
goto x
}
nE= *_i32(a,uint32(w))
if nE!=b{cB=cA
goto x
}
nF= *_i32(a,uint32(w)+4)
if nF!=bF{cB=cA
goto x
}
*_i32(a,uint32(w)+4)=v
cB=cA
x:if uint32(el)<12{goto aA
}
aP=cB
fs:nG= *_i32(a,uint32(aP))
if nG!=b{goto aB
}
iJ=aP+4
nH= *_i32(a,uint32(iJ))
if nH!=bF{goto aB
}
*_i32(a,uint32(iJ))=v
aB:nI= *_i32(a,uint32(aP+12))
if nI!=b{goto aC
}
iK=aP+16
nJ= *_i32(a,uint32(iK))
if nJ!=bF{goto aC
}
*_i32(a,uint32(iK))=v
aC:iL=aP+24
if iL!=iH{aP=iL
goto fs
}
aA:aQ= *_i32(a,uint32(b)+20)
if ek==0{goto ft
}
em=bF+1
if iI!=0{goto fu
}
nK= *_i32(a,uint32(w))
if b!=nK{goto fv
}
en= *_i32(a,uint32(w)+4)
if uint32(en)<uint32(aQ){goto fw
}
iM=aQ
fx:if uint32(en)<uint32(em){goto fy
}
iN=iM
fz:iO=iN
fA:eo=iO
iP=cA
fB:if uint32(el)<12{aS=eo
goto y
}
aR=iP
bG=eo
fC:nL= *_i32(a,uint32(aR))
if b==nL{goto fD
}
bH=bG
fE:nM= *_i32(a,uint32(aR+12))
if b==nM{goto fF
}
er=bH
fG:iU=aR+24
if iU!=iH{aR=iU
bG=er
goto fC
}
aS=er
y:if uint32(aS)<=uint32(bD){bF=aS
goto fq
}
iV=aS
goto fp
fr:nN= *_i32(a,uint32(b)+20)
aS=nN
goto y
ft:aS=aQ
goto y
fu:eo=aQ
iP=w
goto fB
fv:iO=aQ
goto fA
fw:iM=en
goto fx
fy:iN=aQ
goto fz
fD:ep= *_i32(a,uint32(aR+4))
if uint32(ep)<uint32(bG){goto fH
}
iQ=bG
fI:if uint32(ep)<uint32(em){goto fJ
}
iR=iQ
fK:bH=iR
goto fE
fH:iQ=ep
goto fI
fJ:iR=bG
goto fK
fF:eq= *_i32(a,uint32(aR+16))
if uint32(eq)<uint32(bH){goto fL
}
iS=bH
fM:if uint32(eq)<uint32(em){goto fN
}
iT=iS
fO:er=iT
goto fG
fL:iS=eq
goto fM
fN:iT=bH
goto fO
by:nR= *_i32(a,uint32(aa))
if nR!=b{goto aD
}
nS= *_i32(a,uint32(aa)+4)
if nS!=cC{goto aD
}
*_i32(a,uint32(aa)+4)=Z
aD:i3=aa+12
goto bz
a9:nZ= *_i32(a,uint32(eu))
if nZ==l0{bI=J
goto d
}
goto D
goto D
}
func Fn14357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ag,b1,b2,b3,b,b4,aJ,aK,b5,b6,J,aL,b7,b8,aM,aN int32
var b9,ca,K,aO,L,cb,cc,cd,N,ah,ce,aP,aQ,p,cf,ai int32
var cg,aj,O,ch,ci,cj,ck,ak,al,cl,aR,w,cm,am,aS,P int32
var Q,aT,c,aU,cn,an,ao,d,aV,aW,aX,aY,aZ,ap,co,a0 int32
var a1,a2,aq,a3,ar,a4,a5,cp,R,k,x,cq,cr,q,cs,as int32
var a6,at,ct,cu,a7,a8,S,a9,ba,bb,bc,cv,cw,cx,cy,bd int32
var be,bf,bg,cz,cA,cB,cC,bh,bi,cD,cE,cF,cG,bj,bk,bl int32
var T,cH,au,cI,cJ,bm,bn,h,l,i,U,av,aw,ax,bo,cK int32
var V,bp,cL,cM,r,e,cN,cO,cP,cQ,cR,bq,y,br,bs,ay int32
var bt,az,cS,cT,bu,bv,cU,cV,cW,cX,cY,cZ,aA,aB,c0,j int32
var z,c1,f,bw,c2,c3,c4,c5,c6,c7,bx,by,c8,W,n,c9 int32
var s,da,aC,db,X,dc,bz,bA,dd,bB,de,df,A,dg,bC,B int32
var Y,bD,C,D,bE,t,E,bF,bG,dh,Z,di,dj,dk,aa,bH int32
var ab,F,bI,dl,dm,dn,aD,ac,ad,bJ,bK,G,bL,do,bM,o int32
var u,dp,dq,dr,ds,bN,bO,bP,aE,bQ,bR,bS,bT,H,v,bU int32
var aF,dt,bV,du,dv,aG,dw,dx,bW,bX,bY,ae,aH,bZ,b0,dy int32
var aI,af,I,g int32
var dz,dA int64
_,_=cq,de
ag=0
b1=m.G0
b2=m.G4
if b1-b2<65536{goto E
}
b3=m.G0
b=b3-1040
m.G0=b
if l1==0{goto r
}
b4= *_i32(a,uint32(l1))
if b4==0{goto r
}
aJ= *_i32(a,uint32(l2))
if aJ!=0{goto F
}
g=ag
b:m.G0=b+1040
return g
E:base.Wasm_trap_unreachable()
for{}
F:K=l0+62
aO=aJ
L=ag
G:cb= *_i32(a,uint32(l0)+8)
if cb== -1{goto g
}
cc= *_i32(a,uint32(l0)+48)
if cc!=0{goto g
}
cd= *_i32(a,uint32(l4))
N=cd
ah=aO
H:if N==0{goto g
}
ce= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+512)=ce
aP= *_i32(a,uint32(l3))
*_i32(a,uint32(b))=aP
aQ=4096
if uint32(aQ)<=uint32(ah){goto I
}
p=ah
J: *_i32(a,uint32(b)+1024)=p
*_i32(a,uint32(b)+1036)=N
cf= *_i32(a,uint32(l0)+8)
ai=Fn37847(m,cf,b+512,b+1024,b,b+1036)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aj= *_i32(a,uint32(b)+1024)
O=p-aj
if ai!= -1{ak=ai
goto s
}
if p==aj{ak=ai
goto s
}
*_i32(a,uint32(b))=aP
*_i32(a,uint32(b)+1024)=O
*_i32(a,uint32(b)+1036)=N
ch= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+512)=ch
ci= *_i32(a,uint32(l0)+8)
cj=Fn37847(m,ci,b+512,b+1024,b,b+1036)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
ak=cj
s:al= *_i32(a,uint32(l2))
if ak!=0{am=al
goto j
}
if p==aj{am=al
goto j
}
cl= *_i32(a,uint32(b))
*_i32(a,uint32(l3))=cl
aR= *_i32(a,uint32(b)+1036)
*_i32(a,uint32(l4))=aR
w=al-O
*_i32(a,uint32(l2))=w
cm= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=cm+O
if base.B2i32(uint32(w)<4097)&base.B2i32(uint32(O)<uint32(p))!=0{am=w
goto j
}
if w!=0{N=aR
ah=w
goto H
}
g=L
goto b
r:aK=0
*_i32(a,uint32(l0)+48)=aK
b5=int32(*_u16(a,uint32(l0)+62))
b6=int32(*_u8(a,uint32(l0- -64)))
if b5^10267|(b6^66)==aK{g=ag
goto b
}
if l3==0{goto t
}
J= *_i32(a,uint32(l3))
if J==0{goto t
}
aL= *_i32(a,uint32(l4))
if uint32(aL)<=2{goto K
}
b7=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
*_u8(a,uint32(J)+2)=uint8(b7)
b8=int32(*(*uint16)(unsafe.Add(a,_consts[6])))
*_u16(a,uint32(J))=uint16(b8)
aM=3
*_i32(a,uint32(l3))=J+aM
*_i32(a,uint32(l4))=aL-aM
t:aN=l0+62
b9=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
*_u8(a,uint32(aN)+2)=uint8(b9)
ca=int32(*(*uint16)(unsafe.Add(a,_consts[6])))
*_u16(a,uint32(aN))=uint16(ca)
g=0
goto b
K: *(*int32)(unsafe.Add(a,_consts[7]))=1
g= -1
goto b
L:g=I
goto b
g:aS=0
P=aS
Q=L
aT=aS
M:c= *_i32(a,uint32(l2))
if c==0{aI=P
af=c
I=Q
goto k
}
if P&1!=0{aI=P
af=c
I=Q
goto k
}
aU= *_i32(a,uint32(l0)+48)
if aU<=0{goto N
}
an= *_i32(a,uint32(l1))
ao= *_i32(a,uint32(l0)+52)
if uint32(c)<uint32(ao){d=an
goto u
}
*_i32(a,uint32(l1))=ao+an
dz= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+1024)=dz
*_i32(a,uint32(l2))=c-ao
h=c
l=an
i=aU
d:U=0
*_i32(a,uint32(l0)+48)=U
av=U
aw=U
ax=U
O:bo=b+1024+aw<<2
cK= *_i32(a,uint32(bo))
V=b+512+av
bp=Fn14358(m,l0,cK,V)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if bp==0{goto P
}
bH=bp
ab=ax
Q:F=bH+av
bI=aw+1
if bI!=i{av=F
aw=bI
ax=ab
goto O
}
dl=int32(*_u8(a,uint32(K)+2))
*_u8(a,uint32(b)+1038)=uint8(dl)
dm=int32(*_u16(a,uint32(K)))
*_u16(a,uint32(b)+1036)=uint16(dm)
dn=int32(*_u8(a,uint32(l0)+61))
if dn!=1{goto R
}
aD=0
if F==aD{H=aD
goto S
}
ac=aD
ad=0
T:bJ=1
bK=9327091
G=b+512+ad
bL=int32(*_u8(a,uint32(G)))
if bL!=27{o=bK
u=bJ
goto v
}
if uint32(F)<=uint32(ad+3){o=bK
u=bJ
goto v
}
do=int32(*_u8(a,uint32(G)+1))
if do==36{goto U
}
bM=1
V:o=G
u=bM
v:dp=int32(*_u16(a,uint32(b)+1036))
dq=int32(*_u16(a,uint32(o)))
dr=int32(*_u8(a,uint32(b+1038)))
ds=int32(*_u8(a,uint32(o+2)))
if dp^dq|(dr^ds)!=0{goto W
}
aE=ac
X:bQ=b+aE
bR=aE+u
if o==G{goto Y
}
*_u8(a,uint32(bQ))=uint8(bL)
bS=1
Z:bT=bS+ad
if uint32(bT)<uint32(F){ac=bR
ad=bT
goto T
}
H=bR
S:if H==0{v=H
goto w
}
base.MemoryCopy(m,b+512,b,H)
v=H
w:bU= *_i32(a,uint32(l4))
aF=int32(*_u8(a,uint32(l0)+60))
if uint32(v+aF)<=uint32(bU){goto aa
}
*_i32(a,uint32(l0)+48)=i
dA= *_i64(a,uint32(b)+1024)
*_i64(a,uint32(l0)+40)=dA
dt= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+52)=h-dt
bV=1
ab: *_i32(a,uint32(l2))=h
*_i32(a,uint32(l1))=l
*(*int32)(unsafe.Add(a,_consts[7]))=bV
g= -1
goto b
j:if am!=0{goto g
}
g=L
goto b
I:p=aQ
goto J
a:return 0
k:if af==0{goto ac
}
if aI&1==0{aO=af
L=I
goto G
}
goto L
ad:dy= *_i32(a,uint32(l2))
aI=ae
af=dy
I=bZ
goto k
l:bZ=aH+Q
b0=aT+1
if b0!=64{P=ae
Q=bZ
aT=b0
goto M
}
goto ad
u:aV= *_i32(a,uint32(l0)+12)
if aV!=0{goto ae
}
if c==1{goto h
}
co=int32(*_u8(a,uint32(l0)+34))
if co&1==0{goto h
}
a0=int32(*_u8(a,uint32(d)))
if uint32((a0+1)&255)<130{goto h
}
a1=int32(*_u8(a,uint32(d)+1))
if 9<uint32((a1-48)&255){goto h
}
if uint32(c)<=3{goto af
}
a2=int32(*_u8(a,uint32(d)+2))
aq=10
a3=int32(*_u8(a,uint32(d)+3))
ar=a2*aq+(a0*aq+a1)*1260+a3
a4=255
a5=base.B2i32(uint32((a2+127)&a4)<126)&base.B2i32(uint32((a3-48)&a4)<uint32(aq))
if a5&base.B2i32(uint32(ar-1876218)<1048576)!=0{goto ag
}
if a5==0{goto c
}
cp= *_i32(a,uint32(l0)+24)
R=cp+258
k=129
x=ar-1687218
ah:cq=base.B2i32(4294963353<uint32(k-59239))
if 4294963353<uint32(k-59239){q=x
goto x
}
cr=int32(*_u16(a,uint32(R-2)))
if cr!=0{q=x
goto x
}
if x==0{goto ai
}
q=x-1
x:if 4294963353<uint32(k-59239){as=q
goto y
}
cs=int32(*_u16(a,uint32(R)))
if cs!=0{as=q
goto y
}
if q==0{at=k
goto z
}
as=q-1
y:a6=k+2
if a6!=65537{R=R+4
k=a6
x=as
goto ah
}
c: *_i32(a,uint32(l0)+48)=0
*(*int32)(unsafe.Add(a,_consts[7]))=25
aj:cH=int32(*_u8(a,uint32(l0)+32))
if cH!=1{goto m
}
au=1
cI= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=cI+au
cJ= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=cJ-au
ae=0
aH=au
goto l
N:cn= *_i32(a,uint32(l1))
d=cn
goto u
m:g= -1
goto b
A:bn=4
*_i32(a,uint32(l1))=d+bn
*_i32(a,uint32(b)+1024)=bm
*_i32(a,uint32(l2))=c-bn
h=c
l=d
i=1
goto d
i: *_i32(a,uint32(l0)+48)=0
if T!=25{goto m
}
goto aj
ag:bm=ar-1810682
goto A
n:bl=0
*_i32(a,uint32(l0)+48)=bl
ae=1
aH=bl
goto l
ae:aW=int32(*_i8(a,uint32(d)))
aX=aW&255
if aW<0{goto ak
}
aZ=aX
al:ap=1
*_i32(a,uint32(l1))=d+ap
*_i32(a,uint32(b)+1024)=aZ
*_i32(a,uint32(l2))=c-ap
h=c
l=d
i=ap
goto d
ak:aY=int32(*_u16(a,uint32(aV+aX<<1-256)))
if aY==0{goto c
}
aZ=aY
goto al
h:ct=int32(*_u8(a,uint32(l0)+35))
if ct!=1{goto B
}
cu=int32(*_u8(a,uint32(d)))
if cu!=143{goto B
}
if uint32(c)<=2{goto am
}
a9=int32(*_u8(a,uint32(d)+1))
if uint32((a9+1)&255)<162{goto c
}
ba=int32(*_u8(a,uint32(d)+2))
if 93<uint32((ba+95)&255){goto c
}
bb=int32(*_u16(a,uint32(a9*188+ba<<1)+uint32(_consts[8])))
*_i32(a,uint32(b)+1024)=bb
if bb==0{goto c
}
bc=3
*_i32(a,uint32(l1))=d+bc
*_i32(a,uint32(l2))=c-bc
h=c
l=d
i=1
goto d
af: *_i32(a,uint32(l0)+48)=0
*(*int32)(unsafe.Add(a,_consts[7]))=28
goto m
z:if at==65536{goto c
}
bm=at
goto A
ai:at=k-1
goto z
B: *_i32(a,uint32(b))=b+1024
*_i32(a,uint32(b)+1036)=0
cv= *_i32(a,uint32(l0))
cw=Fn37847(m,cv,l1,l2,b,b+1036)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *_i32(a,uint32(b)+1036)
bd=int32(uint32(0-cy)>>2)
if bd!=0{h=c
l=d
i=bd
goto d
}
if cw!= -1{goto n
}
be= *(*int32)(unsafe.Add(a,_consts[7]))
if be!=1{T=be
goto i
}
bf= *_i32(a,uint32(l2))
bg= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=b+1024
*_i32(a,uint32(b)+1036)=4
cz= *_i32(a,uint32(l0))
cA=Fn37847(m,cz,l1,l2,b,b+1036)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC= *_i32(a,uint32(b)+1036)
bh=int32(uint32(4-cC)>>2)
if bh!=0{h=bf
l=bg
i=bh
goto d
}
if cA!= -1{goto n
}
bi= *(*int32)(unsafe.Add(a,_consts[7]))
if bi!=1{T=bi
goto i
}
*_i32(a,uint32(b))=b+1024
*_i32(a,uint32(b)+1036)=8
cD= *_i32(a,uint32(l0))
cE=Fn37847(m,cD,l1,l2,b,b+1036)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *_i32(a,uint32(b)+1036)
bj=int32(uint32(8-cG)>>2)
if bj!=0{h=bf
l=bg
i=bj
goto d
}
if cE!= -1{goto n
}
bk= *(*int32)(unsafe.Add(a,_consts[7]))
if bk!=1{T=bk
goto i
}
goto c
am:if c!=2{S=28
goto C
}
a7=int32(*_u8(a,uint32(d)+1))
if uint32(a7)<161{S=25
goto C
}
if a7==255{goto an
}
a8=28
ao:S=a8
C: *(*int32)(unsafe.Add(a,_consts[7]))=S
T=S
goto i
an:a8=25
goto ao
aa:du=int32(*_u8(a,uint32(b)+1038))
*_u8(a,uint32(K)+2)=uint8(du)
dv=int32(*_u16(a,uint32(b)+1036))
*_u16(a,uint32(K))=uint16(dv)
aG= *_i32(a,uint32(l3))
if aF!=0{goto ap
}
aq:if v!=0{goto ar
}
as:dx=int32(*_u8(a,uint32(l0)+60))
bW=0
*_u8(a,uint32(l0)+60)=uint8(bW)
bX=v+dx
*_i32(a,uint32(l3))=bX+aG
*_i32(a,uint32(l4))=bU-bX
bY= -1
if ab==bY{g=bY
goto b
}
ae=bW
aH=ab
goto l
at:bV=25
goto ab
P:cM=int32(*_u8(a,uint32(l0)+33))
if cM==1{goto au
}
dk=int32(*_u8(a,uint32(l0)+32))
if dk==0{goto at
}
av:aa=0
o:bH=aa
ab=ax+1
goto Q
au:r= *_i32(a,uint32(bo))
e= -640
aw:cN=int32(*_u16(a,uint32(e)+uint32(_consts[9])))
if r==cN{y=e+23815600
goto e
}
cO=int32(*_u16(a,uint32(e)+uint32(_consts[10])))
if r==cO{y=e+23815608
goto e
}
cP=int32(*_u16(a,uint32(e)+uint32(_consts[11])))
if r==cP{y=e+23815616
goto e
}
cQ=int32(*_u16(a,uint32(e)+uint32(_consts[12])))
if r==cQ{y=e+23815624
goto e
}
cR=int32(*_u16(a,uint32(e)+uint32(_consts[13])))
if r==cR{y=e+23815632
goto e
}
bq=e+40
if bq!=0{e=bq
goto aw
}
*_i32(a,uint32(b)+1036)=0
cU=Fn34341(m,b+1036)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(b)+1036)
if 0<cW{goto ax
}
aA=cU
ay:aB=0
c0=m.G0
j=c0-80
m.G0=j
z=b+1036
c1= *_i32(a,uint32(z))
if aB<c1{A=aB
goto D
}
if b==0{goto az
}
f=j+16
bw=0
*_u16(a,uint32(f)+4)=uint16(bw)
*_i32(a,uint32(f))=26254004
if b==bw{goto aA
}
c3=0
*_i32(a,uint32(f)+16)=b
*_u16(a,uint32(f)+4)=uint16(c3)
*_i32(a,uint32(f)+12)=32
aB:c4= *_i32(a,uint32(aA))
c5= *_i32(a,uint32(c4)+28)
c6=m.T0[c5].(func(*base.Module,int32,int32,int32)int32)(m,aA,r,f)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if c6==0{goto aC
}
*_i32(a,uint32(j)+12)=b
bx=j+12
by=32
c8= *_i32(a,uint32(f)+8)
W=int32(*_i16(a,uint32(f)+4))
if W<0{goto aD
}
n=W>>5
aE:c9= *_i32(a,uint32(z))
if c9<=0{goto aF
}
bz=n
aG:bA=bz
aH:dd= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+8)=dd
bB=bA
aI:de=Fn35521(m,f)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
A=bB
D:m.G0=j+80
dg= *_i32(a,uint32(b)+1036)
if 0<dg{goto f
}
if A<=0{goto f
}
bC=0
B=bC
Y=bC
aJ:bD=1
C=Y+bD
D=int32(*_u16(a,uint32(b+Y<<(uint(bD)%32))))
if D&64512!=55296{t=D
E=C
goto p
}
if C==A{t=D
E=C
goto p
}
bE=int32(*_u16(a,uint32(b+C<<1)))
if bE&64512!=56320{t=D
E=C
goto p
}
t=D<<10+bE-56613888
E=Y+2
p:if 112<=uint32(t-768){goto aK
}
Z=B
aL:if E<A{B=Z
Y=E
goto aJ
}
if Z!=0{aa=Z
goto o
}
f:di=Fn14358(m,l0,63,V)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
aa=di
goto o
aM:br= *_i32(a,uint32(y)+4)
bs=int32(*_u8(a,uint32(br)))
if bs==0{goto av
}
ay=0
bt=bs
az=br+1
aN:cS=Fn14358(m,l0,base.I32_extend8_s(bt),ay+V)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
bu=cS+ay
bv=int32(*_u8(a,uint32(az)))
if bv!=0{ay=bu
bt=bv
az=az+1
goto aN
}
aa=bu
goto o
e:goto aM
ax: *_i32(a,uint32(b)+1036)=0
cX=Fn34497(m,b+1036)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
cZ= *_i32(a,uint32(b)+1036)
if 0<cZ{goto f
}
aA=cX
goto ay
az: *_i32(a,uint32(z))=1
A=aB
goto D
aA:c2=2
*_u16(a,uint32(f)+4)=uint16(c2)
goto aB
aC:bB= -1
goto aI
aD:n=c8
goto aE
aF:if W&1!=0{goto aO
}
s= *_i32(a,uint32(bx))
if s!=0{goto aP
}
aO: *_i32(a,uint32(z))=1
bA=n
goto aH
aP:if n<=0{X=s
goto q
}
if by<n{X=s
goto q
}
da= *_i32(a,uint32(f)+16)
if W&2!=0{goto aQ
}
aC=da
aR:if aC==s{X=s
goto q
}
Fn35776(m,s,aC,n)
a=m.M
db= *_i32(a,uint32(bx))
X=db
q:dc=Fn35780(m,X,by,n,z)
a=m.M
bz=dc
goto aG
aQ:aC=j+22
goto aR
aK:if 448<uint32(B+16){goto f
}
if t==8260{goto aS
}
bF=t
aT:bG=Fn14358(m,l0,bF,B+V)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if bG==0{goto f
}
Z=B+bG
goto aL
aS:bF=47
goto aT
R:v=F
goto w
U:bM=2
goto V
W:bN=b+ac
bO=int32(*_u16(a,uint32(o)))
*_u16(a,uint32(bN))=uint16(bO)
bP=int32(*_u8(a,uint32(o)+2))
*_u8(a,uint32(bN)+2)=uint8(bP)
*_u8(a,uint32(b)+1038)=uint8(bP)
*_u16(a,uint32(b)+1036)=uint16(bO)
aE=ac+3
goto X
Y:if u!=0{goto aU
}
aV:bS=u+6
goto Z
aU:base.MemoryCopy(m,bQ,G+3,u)
goto aV
ap:base.MemoryCopy(m,aG,l0+56,aF)
goto aq
ar:dw=int32(*_u8(a,uint32(l0)+60))
base.MemoryCopy(m,aG+dw,b+512,v)
goto as
ac:g=I
goto b
}
func Fn14358(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,O,c,p,w,P,Q,R,S,l,g,h,T,U,V int32
var W,x,X,i,j,Y,Z,aa,ab,y,n,ac,z,ad,A,ae int32
var af,ag,q,B,o,r,C,D,E,ah,F,ai,s,t,u,G int32
var aj,f,ak,H,al,v,I,am,an,ao,ap,J,aq,ar,as,k int32
var at,K,L,N,au,av,d int32
b=l1
e=0
O=m.G0
c=O-32
m.G0=c
*_i32(a,uint32(c)+28)=b
p= *_i32(a,uint32(l0)+28)
if 127<uint32(b){goto e
}
if p==0{goto e
}
*_u8(a,uint32(l2))=uint8(b)
d=1
a:m.G0=c+32
return d
e:switch p{case 0:goto g
case 1:goto h
case 2,3:goto i
default:d=e
goto a
}
b:at=143
*_u8(a,uint32(l2))=uint8(at)
K=94
L=base.I32_div_u_s(k&65535,K)
N=95
au=L-N
*_u8(a,uint32(l2)+1)=uint8(au)
av=k-L*K-N
*_u8(a,uint32(l2)+2)=uint8(av)
d=3
goto a
j:k=h-2
goto b
k:k=h-1
goto b
l:as= *_i32(a,uint32(c)+12)
d=16-as
goto a
i:if 65535<uint32(b){goto f
}
z=b<<1
ad= *_i32(a,uint32(l0)+20)
A=int32(*_u16(a,uint32(z+ad)))
if A==0{goto f
}
ae=int32(uint32(A)>>8)
*_u8(a,uint32(l2))=uint8(ae)
af= *_i32(a,uint32(l0)+20)
ag=int32(*_u8(a,uint32(af+z)))
*_u8(a,uint32(l2)+1)=uint8(ag)
d=2
goto a
h:X= *_i32(a,uint32(l0)+16)
i=X
j=3
m:Y=int32(*_u16(a,uint32(i)))
if Y!=b{goto n
}
n=j-3
c:ac=n|128
*_u8(a,uint32(l2))=uint8(ac)
d=1
goto a
g: *_i32(a,uint32(c)+24)=c+28
*_i32(a,uint32(c)+20)=l2
*_i32(a,uint32(c)+16)=4
w=16
*_i32(a,uint32(c)+12)=w
P= *_i32(a,uint32(l0)+4)
Q=Fn37847(m,P,c+24,c+w,c+20,c+12)
a=m.M
R=m.ExcPending
if R!=0{goto o
}
if Q==0{goto l
}
S=int32(*_u8(a,uint32(l0)+36))
if S!=1{d=e
goto a
}
l= *_i32(a,uint32(c)+28)
g=23797280
h=3
p:T=int32(*_u16(a,uint32(g)))
if T==l{goto q
}
U=int32(*_u16(a,uint32(g+2)))
if l==U{goto j
}
V=int32(*_u16(a,uint32(g+4)))
if l==V{goto k
}
W=int32(*_u16(a,uint32(g+6)))
if l==W{k=h
goto b
}
x=h+4
if x!=8839{g=g+8
h=x
goto p
}
d=e
goto a
o:return 0
q:k=h-3
goto b
r:n=j-1
goto c
s:n=j-2
goto c
n:Z=int32(*_u16(a,uint32(i+2)))
if b==Z{goto s
}
aa=int32(*_u16(a,uint32(i+4)))
if b==aa{goto r
}
ab=int32(*_u16(a,uint32(i+6)))
if b==ab{n=j
goto c
}
y=j+4
if y!=131{i=i+8
j=y
goto m
}
d=e
goto a
f:if p!=3{d=e
goto a
}
if 1114111<uint32(b){d=e
goto a
}
if uint32(b-55296)<3942{d=e
goto a
}
if 65535<uint32(b){goto t
}
q=0
if uint32(b)<129{f=q
goto d
}
B= *_i32(a,uint32(l0)+20)
if b==129{goto u
}
o=B+258
r=128
C=q
v:D=base.B2i32(uint32(r-59238)<4294963354)
E=2
ah=int32(*_u16(a,uint32(o-E)))
F=0
ai=int32(*_u16(a,uint32(o)))
s=C+D&base.B2i32(ah==F)+D&base.B2i32(ai==F)
t=r+E
if b&65534!=t{o=o+4
r=t
C=s
goto v
}
if b&1==0{f=s
goto d
}
u=t
G=s
w:aj=int32(*_u16(a,uint32(B+u<<1)))
f=G+base.B2i32(aj==0)&base.B2i32(uint32(u-59238)<4294963354)
d:ak=base.I32_div_u_s(f,int32(12600))
H=127
al=ak-H
*_u8(a,uint32(l2))=uint8(al)
v=10
I=base.I32_div_u_s(f,v)
am=base.I32_rem_u_s(I,int32(126))
an=am-H
*_u8(a,uint32(l2)+2)=uint8(an)
ao=base.I32_div_u_s(f,int32(1260))
ap=base.I32_rem_u_s(ao,v)
J=48
aq=ap|J
*_u8(a,uint32(l2)+1)=uint8(aq)
ar=f-I*v|J
*_u8(a,uint32(l2)+3)=uint8(ar)
d=4
goto a
t:f=b+123464
goto d
u:u=128
G=q
goto w
}
func Fn14419(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var dP,it,b,iu,iv,iw,dQ,ix,iy,iz,iA,iB,P,dR,iC,iD int32
var dS,iE,dT,iF,dU,iG,az,Q,dV,R,dW,S,dX,T,iH,aA int32
var B,iI,dY,dZ,d0,bz,d1,aB,c,d,bA,aC,am,aD,r,h int32
var U,aE,an,V,d2,d3,iJ,iK,n,bB,iL,iM,iN,iO,iP,bC int32
var iQ,iR,iS,iT,iU,iV,iW,i,C,iX,iY,iZ,bD,i0,i1,d4 int32
var aF,bE,i2,bF,d5,bG,i3,i4,W,i5,d6,bH,i6,i7,i8,d7 int32
var d8,i9,bI,X,ja,d9,ea,eb,ec,ed,bJ,ee,aG,bK,bL,ef int32
var eg,bM,eh,aH,bN,ei,jb,jc,aI,bO,jd,bP,ej,bQ,je,jf int32
var Y,jg,ek,bR,jh,ji,jj,el,em,en,jk,Z,ao,eo,jl,ep int32
var jm,bS,eq,jn,er,jo,bT,es,jp,et,jq,bU,eu,jr,ev,js int32
var bV,jt,ju,ew,aJ,jv,jw,jx,jy,jz,aK,bW,jA,bX,ex,bY int32
var jB,jC,aa,jD,ey,bZ,jE,jF,jG,ez,eA,jH,jI,eB,ap,ab int32
var eC,eD,eE,eF,eG,jJ,eH,eI,jK,eJ,eK,jL,eL,eM,jM,eN int32
var eO,jN,eP,eQ,jO,eR,eS,jP,eT,eU,jQ,eV,eW,jR,eX,eY int32
var jS,eZ,e0,jT,e1,e2,jU,b0,e3,jV,e4,jW,b1,e5,jX,e6 int32
var jY,aL,e7,jZ,e8,j0,e9,j1,aM,fa,j2,fb,j3,fc,j4,j5 int32
var j6,f,fd,fe,ff,o,aN,aq,ar,as,fg,b2,fh,fi,fj,fk int32
var b3,fl,aO,b4,b5,b6,fm,b7,fn,aP,j7,j8,fo,s,aQ,b8 int32
var fp,fq,fr,aR,b9,fs,ft,aS,ca,aT,cb,fu,fv,fw,aU,cc int32
var aV,cd,fx,aW,ce,aX,cf,aY,e,j9,fy,ka,cg,kb,fz,fA int32
var kc,kd,fB,fC,ch,fD,ke,fE,kf,at,fF,p,au,fG,t,u int32
var fH,fI,aZ,fJ,a0,ci,cj,fK,fL,ck,fM,a1,cl,cm,fN,fO int32
var cn,fP,a2,co,cp,fQ,fR,cq,fS,a3,cr,cs,fT,fU,ct,fV int32
var a4,cu,cv,fW,cw,fX,a5,cx,cy,fY,fZ,cz,f0,a6,cA,cB int32
var f1,f2,cC,f3,a7,v,kg,kh,ki,f4,kj,kk,kl,km,cD,a8 int32
var j,ac,cE,kn,f5,cF,f6,a9,g,cG,ko,kp,kq,f7,f8,f9 int32
var kr,ks,ga,gb,gc,kt,gd,ge,cH,gf,ba,gg,w,x,y,ku int32
var kv,kw,bb,kx,ky,kz,kA,av,D,cI,kB,kC,kD,kE,kF,kG int32
var kH,kI,gh,bc,cJ,kJ,cK,gi,cL,kK,kL,ad,kM,gj,cM,kN int32
var kO,kP,gk,gl,kQ,cN,kR,kS,kT,bd,cO,kU,cP,gm,cQ,kV int32
var kW,ae,kX,gn,cR,kY,kZ,k0,gp,gq,af,gr,cS,gs,k1,gt int32
var k2,cT,gu,k3,gv,k4,cU,gw,k5,gx,k6,be,gy,k7,gz,k8 int32
var cV,k9,la,gA,lb,bf,lc,ld,gB,cW,gC,bg,bh,cX,cY,gD int32
var gE,gF,gG,le,bi,gH,cZ,gI,c0,lf,lg,E,lh,gJ,c1,li int32
var lj,lk,ll,gK,gL,gM,gN,gO,c2,gP,lm,ln,lo,gQ,c3,lp int32
var gR,gS,lq,bj,c4,c5,gT,gU,gV,gW,lr,bk,gX,c6,gY,c7 int32
var ls,lt,F,lu,gZ,c8,lv,lw,lx,ly,g0,g1,g2,g3,g4,c9 int32
var g5,lz,lA,lB,g6,lC,bl,da,db,g7,g8,g9,ha,lD,bm,hb int32
var dc,hc,dd,lE,lF,G,lG,hd,de,lH,lI,lJ,lK,he,hf,hg int32
var hh,hi,df,hj,lL,lM,lN,hk,dg,lO,hl,hm,lP,bn,dh,di int32
var hn,ho,hp,hq,lQ,bo,hr,dj,hs,dk,lR,lS,H,lT,ht,dl int32
var lU,lV,lW,lX,hu,hv,hw,hx,hy,dm,hz,lY,lZ,l2,hA,hB int32
var l3,bp,dn,hC,l4,l5,l6,l7,do,l8,hD,l9,ma,bq,dp,mb int32
var dq,hE,dr,mc,md,ag,me,hF,ds,mf,mg,mh,hG,hH,I,dt int32
var mi,mj,k,mk,hI,hJ,ml,hK,hL,mm,hM,mn,mo,mp,du,mq int32
var dv,mr,ms,dw,mt,mu,mv,mw,dx,ah,mx,my,mz,mA,mB,mC int32
var hN,aw,mD,mE,mF,mG,mH,mI,mJ,br,dy,mK,dz,hO,dA,mL int32
var mM,ai,mN,hP,dB,mO,mP,mQ,hQ,hR,J,dC,mR,mS,l,mT int32
var hS,hT,mU,hU,hV,mV,hW,mW,mX,mY,dD,mZ,dE,m0,m1,dF int32
var m2,m3,m4,m5,dG,aj,m6,m7,m8,m9,na,nb,hX,ax,nc,nd int32
var ne,nf,ng,q,z,nh,dH,bs,ni,nj,nk,bt,nl,nm,hY,dI int32
var hZ,bu,h0,nn,h1,no,h2,h3,h4,A,h5,np,K,ak,bv,dJ int32
var bw,al,nq,dK,h6,dL,nr,ns,L,nt,nu,nv,nw,nx,ny,nz int32
var nA,N,bx,dM,dN,h7,nB,nC,nD,h8,h9,ia,nE,ib,nF,O int32
var nG,ic,id,ie,ig,ih,nH,ii,ij,ik,il,im,dO int32
var in,nI,nJ,by,io,ip,iq,ir,is,nK,nL,nM,nN,nO,nP,nQ int64
var nR,nS,nT,ay,nU int64
dP=0
it=m.G0
b=it-96
m.G0=b
iu= *_i32(a,uint32(l0)+132)
if iu==dP{goto an
}
dQ=dP
ao:ix= *_i32(a,uint32(l0)+176)
if ix!=0{goto ap
}
aq:az=0
*_i32(a,uint32(l0)+176)=az
by=0
*_i64(a,uint32(b)+88)=by
*_i32(a,uint32(b)+80)=az
*_i64(a,uint32(b)+72)=by
*_i32(a,uint32(b)+64)=az
*_i64(a,uint32(b)+56)=by
*_i32(a,uint32(b)+48)=az
*_i64(a,uint32(b)+40)=by
Q=Fn38022(m,16)
a=m.M
*_i32(a,uint32(b)+84)=Q
if Q!=0{goto ar
}
*_i32(a,uint32(l0))=1
a:ii= *_i32(a,uint32(b)+84)
if ii!=0{goto as
}
at:ij=0
*_i32(a,uint32(b)+92)=ij
*_i64(a,uint32(b)+84)=0
ik= *_i32(a,uint32(b)+72)
if ik!=0{goto au
}
av: *_i32(a,uint32(b)+80)=0
*_i64(a,uint32(b)+72)=0
il= *_i32(a,uint32(b)+56)
if il!=0{goto aw
}
ax: *_i32(a,uint32(b)+64)=0
*_i64(a,uint32(b)+56)=0
im= *_i32(a,uint32(b)+40)
if im!=0{goto ay
}
az:dO=ij
Q:m.G0=b+96
return dO
an:iv= *_i32(a,uint32(l0)+172)
iw= *_i32(a,uint32(l0)+120)
dQ=base.B2i32(iv==iw)
goto ao
R: *_i32(a,uint32(l0)+28)=8682943
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=8782581
nU= *_i64(a,uint32(h))
*_i64(a,uint32(l0)+16)=nU
nH= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+24)=nH
*_i32(a,uint32(l0)+40)=B
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_u(V)|base.I64_extend_i32_u(U)<<32
goto a
S:dO=0
goto Q
ap:in= *_i64(a,uint32(l0)+112)
iy= *_i32(a,uint32(l0)+120)
iz= *_i32(a,uint32(l0)+144)
iA= *_i32(a,uint32(l0)+148)
iB= *_i32(a,uint32(l0)+152)
P= *_i32(a,uint32(l0)+188)
dR=P-24
iC= *_i32(a,uint32(dR))
if iC==0{goto aA
}
iD= *_i32(a,uint32(P-20))
if iD!=0{dS=P-12
nI= *_i64(a,uint32(dS))
iE= *_i32(a,uint32(dS)+8)
*_i32(a,uint32(l0)+40)=iE
*_i64(a,uint32(l0)+32)=nI
*_i32(a,uint32(l0)+28)=8415992
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=9577262
dT=l0+112
nJ= *_i64(a,uint32(dT))
*_i64(a,uint32(l0)+16)=nJ
iF= *_i32(a,uint32(dT)+8)
*_i32(a,uint32(l0)+24)=iF
goto S
}
aA: *_i32(a,uint32(dR))=1
*_i32(a,uint32(P-20))=dQ
dU=P-12
*_i32(a,uint32(dU)+8)=iy
iG=base.I32_div_s(iA-iz,int32(40))
*_i32(a,uint32(P-16))=iG+iB
*_i64(a,uint32(dU))=base.I64_extend_i32_u(base.I32_wrap_i64(in))|in&-4294967296
goto aq
aB:nk= *_i32(a,uint32(l0)+112)
bt=1
*_i32(a,uint32(l0)+112)=nk+bt
nl= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=nl+bt
nm= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=nm-bt
hY=int32(*_i8(a,uint32(bb)))
if 0<=hY{bu=bt
goto p
}
dI=hY&255
if dI&224==192{bu=2
goto p
}
if dI&240==224{bu=3
goto p
}
if dI&248==240{goto aC
}
hZ=0
aD:bu=hZ
p: *_i32(a,uint32(l0)+76)=bu+bb
*_i32(a,uint32(b))=21
h0= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+4)=h0
nO= *_i64(a,uint32(h))
*_i64(a,uint32(b)+28)=nO
nn= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+36)=nn
if l1!=0{goto aE
}
h1=3
aF: *_i32(a,uint32(b)+12)=h1
no= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+8)=no-h0
*_i32(a,uint32(b)+24)=B
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(V)|base.I64_extend_i32_u(U)<<32
h2= *_i32(a,uint32(b)+72)
if h2!=0{goto aG
}
aH: *_i32(a,uint32(b)+80)=0
*_i64(a,uint32(b)+72)=0
h3= *_i32(a,uint32(b)+56)
if h3!=0{goto aI
}
aJ: *_i32(a,uint32(b)+64)=0
*_i64(a,uint32(b)+56)=0
h4= *_i32(a,uint32(b)+40)
if h4!=0{goto aK
}
aL:A=l0+148
h5= *_i32(a,uint32(l0)+148)
np= *_i32(a,uint32(l0)+140)
if h5==np{goto aM
}
O=h5
aN: *_i32(a,uint32(A))=O+40
nP= *_i64(a,uint32(b)+32)
*_i64(a,uint32(O)+32)=nP
nQ= *_i64(a,uint32(b)+24)
*_i64(a,uint32(O)+24)=nQ
nR= *_i64(a,uint32(b)+16)
*_i64(a,uint32(O)+16)=nR
nS= *_i64(a,uint32(b)+8)
*_i64(a,uint32(O)+8)=nS
nT= *_i64(a,uint32(b))
*_i64(a,uint32(O))=nT
dO=1
goto Q
ar:io=0
*_i64(a,uint32(Q)+8)=io
*_i32(a,uint32(b)+92)=Q
dV=16
*_i32(a,uint32(b)+88)=Q+dV
*_i64(a,uint32(Q))=io
R=Fn38022(m,dV)
a=m.M
*_i32(a,uint32(b)+72)=R
if R==0{*_i32(a,uint32(l0))=1
goto a
}
ip=0
*_i64(a,uint32(R)+8)=ip
*_i32(a,uint32(b)+80)=R
dW=16
*_i32(a,uint32(b)+76)=R+dW
*_i64(a,uint32(R))=ip
S=Fn38022(m,dW)
a=m.M
*_i32(a,uint32(b)+56)=S
if S==0{*_i32(a,uint32(l0))=1
goto a
}
iq=0
*_i64(a,uint32(S)+8)=iq
*_i32(a,uint32(b)+64)=S
dX=16
*_i32(a,uint32(b)+60)=S+dX
*_i64(a,uint32(S))=iq
T=Fn38022(m,dX)
a=m.M
*_i32(a,uint32(b)+40)=T
if T==0{*_i32(a,uint32(l0))=1
goto a
}
ir=0
*_i64(a,uint32(T)+8)=ir
*_i32(a,uint32(b)+48)=T
*_i32(a,uint32(b)+44)=T+16
*_i64(a,uint32(T))=ir
is= *_i64(a,uint32(l0)+112)
iH= *_i32(a,uint32(l0)+112)
aA=1
*_i32(a,uint32(l0)+112)=iH+aA
B= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=B+aA
iI= *_i32(a,uint32(l0)+84)
dY=iI-aA
*_i32(a,uint32(l0)+84)=dY
dZ= *_i32(a,uint32(l0)+76)
d0=int32(*_i8(a,uint32(dZ)))
if 0<=d0{aB=aA
goto q
}
bz=d0&255
if bz&224==192{aB=2
goto q
}
if bz&240==224{aB=3
goto q
}
if bz&248==240{goto aO
}
d1=0
aP:aB=d1
q:c=b+88
d=b+92
bA=4
aC=b+72|bA
am=b+80
aD=b+56|bA
r=b- -64
h=l0+112
U=base.I32_wrap_i64(int64(uint64(is)>>32))
aE=b+40|bA
an=b+48
V=base.I32_wrap_i64(is)
*_i32(a,uint32(l0)+76)=aB+dZ
if l1!=0{goto aQ
}
d2=34
aR:d3=dY
aS:if uint32(d3)<=3{goto aT
}
aU:n= *_i32(a,uint32(l0)+76)
bB=int32(*_u8(a,uint32(n)))
iL= *_i32(a,uint32(l0)+120)
if iL==0{goto aV
}
if bB!=0{goto d
}
goto R
aO:d1=4
goto aP
aQ:d2=39
goto aR
aT:iJ=Fn14412(m,l0,4)
a=m.M
iK=m.ExcPending
if iK!=0{goto e
}
if iJ==0{goto a
}
goto aU
e:return 0
d:iU= *_i32(a,uint32(l0)+84)
if uint32(iU)<=1{goto aW
}
r:i= *_i32(a,uint32(l0)+76)
C=int32(*_u8(a,uint32(i)))
if C!=194{goto aX
}
iZ=int32(*_u8(a,uint32(i)+1))
if iZ==133{goto j
}
s:if l1==0{goto aY
}
bD=39
if C!=bD{bN=bD
goto t
}
i0=int32(*_u8(a,uint32(i)+1))
if i0!=39{bN=bD
goto t
}
i1= *_i32(a,uint32(b)+88)
d4= *_i32(a,uint32(b)+92)
if uint32(i1)<=uint32(d4+5){goto aZ
}
bI=d4
a0:X=1
*_i32(a,uint32(b)+92)=bI+X
ja=39
*_u8(a,uint32(bI))=uint8(ja)
d9= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=d9+X
ea= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=ea+X
eb= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=eb-X
ec= *_i32(a,uint32(l0)+76)
ed=int32(*_i8(a,uint32(ec)))
if 0<=ed{aG=X
goto u
}
bJ=ed&255
if bJ&224==192{aG=2
goto u
}
if bJ&240==224{aG=3
goto u
}
if bJ&248==240{goto a1
}
ee=0
a2:aG=ee
u:bK=2
*_i32(a,uint32(l0)+120)=ea+bK
*_i32(a,uint32(l0)+112)=d9+bK
bL=aG+ec
*_i32(a,uint32(l0)+76)=bL
ef=eb-bK
*_i32(a,uint32(l0)+84)=ef
eg=int32(*_i8(a,uint32(bL)))
if 0<=eg{aH=X
goto v
}
bM=eg&255
if bM&224==192{goto a3
}
if bM&240==224{goto a4
}
if bM&248==240{goto a5
}
eh=0
a6:aH=eh
v: *_i32(a,uint32(l0)+76)=bL+aH
v=ef
i:if 1<uint32(v){goto r
}
kg=Fn14412(m,l0,2)
a=m.M
kh=m.ExcPending
if kh!=0{goto e
}
if kg!=0{goto r
}
goto a
a7:if bB==0{goto R
}
goto d
aV:switch bB-45{case 0:goto a8
case 1:goto a9
default:goto a7
}
T:bC=int32(*_u8(a,uint32(n)+3))
if bC!=194{goto ba
}
iQ=int32(*_u8(a,uint32(n)+4))
if iQ==133{goto w
}
goto d
a9:iO=int32(*_u8(a,uint32(n)+1))
if iO!=46{goto d
}
iP=int32(*_u8(a,uint32(n)+2))
if iP!=46{goto d
}
goto T
a8:iM=int32(*_u8(a,uint32(n)+1))
if iM!=45{goto d
}
iN=int32(*_u8(a,uint32(n)+2))
if iN==45{goto T
}
goto d
w: *_i32(a,uint32(l0)+28)=8682943
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=8643659
nK= *_i64(a,uint32(h))
*_i64(a,uint32(l0)+16)=nK
iT= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+24)=iT
*_i32(a,uint32(l0)+40)=B
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_u(V)|base.I64_extend_i32_u(U)<<32
goto a
bb:iR=int32(*_u8(a,uint32(n)+4))
if iR!=128{goto d
}
iS=int32(*_u8(a,uint32(n)+5))
if iS&254!=168{goto d
}
goto w
ba:if bC==226{goto bb
}
switch bC{case 0,9,10,13,32:goto w
default:goto d
}
aW:iV=Fn14412(m,l0,2)
a=m.M
iW=m.ExcPending
if iW!=0{goto e
}
if iV==0{goto a
}
goto r
f:if y==0{goto bc
}
bb=w
bd:kx=int32(*_u8(a,uint32(bb)))
if d2==kx{goto aB
}
ky= *_i32(a,uint32(l0)+84)
if ky==0{goto be
}
bf:av=x
U:D= *_i32(a,uint32(l0)+76)
cI=int32(*_u8(a,uint32(D)))
switch cI-9{case 0,23:goto bg
case 1,4:goto x
case 2,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22:goto k
default:}
if cI!=226{goto bh
}
kC=int32(*_u8(a,uint32(D)+1))
if kC!=128{goto k
}
kD=int32(*_u8(a,uint32(D)+2))
if kD&254==168{goto x
}
k:if av==0{goto bi
}
kE= *_i32(a,uint32(b)+72)
kF=int32(*_u8(a,uint32(kE)))
if kF!=10{goto bj
}
kG= *_i32(a,uint32(b)+56)
kH=int32(*_u8(a,uint32(kG)))
if kH!=0{goto bk
}
kI= *_i32(a,uint32(b)+88)
gh= *_i32(a,uint32(b)+92)
if uint32(kI)<=uint32(gh+5){goto bl
}
cN=gh
bm: *_i32(a,uint32(b)+92)=cN+1
kR=32
*_u8(a,uint32(cN))=uint8(kR)
V:gS= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+80)=gS
lq= *_i32(a,uint32(b)+76)
bp=gS
dn=lq
W:hC=dn-bp
if hC!=0{goto bn
}
bo:l4= *_i32(a,uint32(l0)+84)
d3=l4
goto aS
y:f4= *_i32(a,uint32(l0)+84)
if uint32(f4)<=2{goto bp
}
cD=i
a8=f4
bq:j=1
ac=a8-j
*_i32(a,uint32(l0)+84)=ac
cE= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=cE+j
kn= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=kn+j
f5=int32(*_i8(a,uint32(cD)))
if 0<=f5{a9=j
goto z
}
cF=f5&255
if cF&224==192{a9=2
goto z
}
if cF&240==224{a9=3
goto z
}
if cF&248==240{goto br
}
f6=0
bs:a9=f6
z:g=a9+cD
*_i32(a,uint32(l0)+76)=g
cG=int32(*_u8(a,uint32(g)))
switch cG-10{case 0:goto l
case 1,2:w=g
x=j
y=ac
goto f
case 3:goto bt
default:}
if cG==194{goto bu
}
if cG!=226{w=g
x=j
y=ac
goto f
}
ko=int32(*_u8(a,uint32(g)+1))
if ko!=128{w=g
x=j
y=ac
goto f
}
kp=int32(*_u8(a,uint32(g)+2))
if kp&254==168{goto l
}
w=g
x=j
y=ac
goto f
bv: *_i32(a,uint32(l0)+28)=8682913
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=8679553
nN= *_i64(a,uint32(h))
*_i64(a,uint32(l0)+16)=nN
ki= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+24)=ki
*_i32(a,uint32(l0)+40)=B
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_u(V)|base.I64_extend_i32_u(U)<<32
goto a
g:goto bv
m:fg= *_i32(a,uint32(l0)+112)
b2=1
*_i32(a,uint32(l0)+112)=fg+b2
fh= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=fh+b2
fi= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=fi-b2
fj= *_i32(a,uint32(l0)+76)
fk=int32(*_i8(a,uint32(fj)))
if 0<=fk{aO=ap
goto A
}
b3=fk&255
if b3&224==192{goto bw
}
if b3&240==224{goto bx
}
if b3&248==240{goto by
}
fl=0
bz:aO=fl
A:b4=2
*_i32(a,uint32(l0)+120)=fh+b4
*_i32(a,uint32(l0)+112)=fg+b4
b5=aO+fj
*_i32(a,uint32(l0)+76)=b5
b6=fi-b4
*_i32(a,uint32(l0)+84)=b6
fm=int32(*_i8(a,uint32(b5)))
if 0<=fm{aP=1
goto B
}
b7=fm&255
if b7&224==192{aP=2
goto B
}
if b7&240==224{aP=3
goto B
}
if b7&248==240{goto bA
}
fn=0
bB:aP=fn
B: *_i32(a,uint32(l0)+76)=aP+b5
if aN!=0{v=b6
goto i
}
if uint32(b6)<uint32(o){goto bC
}
bD:fo=0
if ar==fo{at=fo
goto n
}
s= *_i32(a,uint32(l0)+76)
aQ=int32(*_u8(a,uint32(s)))
if uint32((aQ-48)&255)<10{b8= -48
goto X
}
if uint32((aQ-65)&255)<6{b8= -55
goto X
}
if 6<=uint32((aQ-97)&255){goto g
}
b8= -87
X:fp=b8+aQ
fq=1
if uint32(o)<=uint32(fq){goto bE
}
fr=o
bF:if fr==1{e=fp
goto C
}
aR=int32(*_u8(a,uint32(s)+1))
if uint32((aR-48)&255)<10{b9= -48
goto Y
}
if uint32((aR-65)&255)<6{b9= -55
goto Y
}
if 5<uint32((aR-97)&255){goto g
}
b9= -87
Y:fs=b9+(fp<<4+aR)
if aq!=0{e=fs
goto C
}
ft= -48
aS=int32(*_u8(a,uint32(s)+2))
if uint32((aS-48)&255)<10{ca=ft
goto Z
}
if uint32((aS-65)&255)<6{ca= -55
goto Z
}
if 5<uint32((aS-97)&255){goto g
}
ca= -87
Z:aT=int32(*_u8(a,uint32(s)+3))
if uint32((aT-48)&255)<10{cb=ft
goto aa
}
if uint32((aT-65)&255)<6{goto bG
}
if 5<uint32((aT-97)&255){goto g
}
cb= -87
aa:fu=4
fv=(fs<<(uint(fu)%32)+aS+ca)<<(uint(fu)%32)+aT+cb
if as!=0{e=fv
goto C
}
fw= -48
aU=int32(*_u8(a,uint32(s)+4))
if uint32((aU-48)&255)<10{cc=fw
goto ab
}
if uint32((aU-65)&255)<6{cc= -55
goto ab
}
if 5<uint32((aU-97)&255){goto g
}
cc= -87
ab:aV=int32(*_u8(a,uint32(s)+5))
if uint32((aV-48)&255)<10{cd=fw
goto ac
}
if uint32((aV-65)&255)<6{goto bH
}
if 5<uint32((aV-97)&255){goto g
}
cd= -87
ac:fx= -48
aW=int32(*_u8(a,uint32(s)+6))
if uint32((aW-48)&255)<10{ce=fx
goto ad
}
if uint32((aW-65)&255)<6{ce= -55
goto ad
}
if 5<uint32((aW-97)&255){goto g
}
ce= -87
ad:aX=int32(*_u8(a,uint32(s)+7))
if uint32((aX-48)&255)<10{cf=fx
goto ae
}
if uint32((aX-65)&255)<6{goto bI
}
if 5<uint32((aX-97)&255){goto g
}
cf= -87
ae:aY=4
e=(((fv<<(uint(aY)%32)+aU+cc)<<(uint(aY)%32)+aV+cd)<<(uint(aY)%32)+aW+ce)<<(uint(aY)%32)+aX+cf
C:if base.B2i32(uint32(e)<=1114111)&base.B2i32(e&-2048!=55296)==0{goto bJ
}
if uint32(e)<=127{at=e
goto n
}
if uint32(e)<=2047{goto bK
}
cg= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=cg+1
if uint32(e)<=65535{goto bL
}
kd=int32(uint32(e)>>18)|240
*_u8(a,uint32(cg))=uint8(kd)
fB= *_i32(a,uint32(b)+92)
fC=1
*_i32(a,uint32(b)+92)=fB+fC
ch=63
fD=128
ke=int32(uint32(e)>>12)&ch|fD
*_u8(a,uint32(fB))=uint8(ke)
fE= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=fE+fC
kf=int32(uint32(e)>>6)&ch|fD
*_u8(a,uint32(fE))=uint8(kf)
at=e&ch| -128
n:fF= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=fF+1
*_u8(a,uint32(fF))=uint8(at)
p= *_i32(a,uint32(l0)+84)
if ar==0{goto bM
}
au=1
fG=p-au
*_i32(a,uint32(l0)+84)=fG
t= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=t+au
u= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=u+au
if uint32(o)<=uint32(au){goto bN
}
fH=o
bO:fI= *_i32(a,uint32(l0)+76)
aZ=int32(*_u8(a,uint32(fI)))
if 0<=base.I32_extend8_s(aZ){a0=1
goto D
}
if aZ&224==192{a0=2
goto D
}
if aZ&240==224{a0=3
goto D
}
if aZ&248==240{goto bP
}
fJ=0
bQ:a0=fJ
D:ci=a0+fI
*_i32(a,uint32(l0)+76)=ci
if fH==1{v=fG
goto i
}
cj=2
*_i32(a,uint32(l0)+120)=t+cj
*_i32(a,uint32(l0)+112)=u+cj
fK=p-cj
*_i32(a,uint32(l0)+84)=fK
fL=int32(*_i8(a,uint32(ci)))
if 0<=fL{a1=1
goto E
}
ck=fL&255
if ck&224==192{a1=2
goto E
}
if ck&240==224{a1=3
goto E
}
if ck&248==240{goto bR
}
fM=0
bS:a1=fM
E:cl=a1+ci
*_i32(a,uint32(l0)+76)=cl
if aq!=0{v=fK
goto i
}
cm=3
*_i32(a,uint32(l0)+120)=t+cm
*_i32(a,uint32(l0)+112)=u+cm
*_i32(a,uint32(l0)+84)=p-cm
fN=1
fO=int32(*_i8(a,uint32(cl)))
if 0<=fO{a2=fN
goto F
}
cn=fO&255
if cn&224==192{a2=2
goto F
}
if cn&240==224{a2=3
goto F
}
if cn&248==240{goto bT
}
fP=0
bU:a2=fP
F:co=4
*_i32(a,uint32(l0)+120)=t+co
*_i32(a,uint32(l0)+112)=u+co
cp=a2+cl
*_i32(a,uint32(l0)+76)=cp
fQ=p-co
*_i32(a,uint32(l0)+84)=fQ
fR=int32(*_i8(a,uint32(cp)))
if 0<=fR{a3=fN
goto G
}
cq=fR&255
if cq&224==192{goto bV
}
if cq&240==224{goto bW
}
if cq&248==240{goto bX
}
fS=0
bY:a3=fS
G:cr=cp+a3
*_i32(a,uint32(l0)+76)=cr
if as!=0{v=fQ
goto i
}
cs=5
*_i32(a,uint32(l0)+120)=t+cs
*_i32(a,uint32(l0)+112)=u+cs
*_i32(a,uint32(l0)+84)=p-cs
fT=1
fU=int32(*_i8(a,uint32(cr)))
if 0<=fU{a4=fT
goto H
}
ct=fU&255
if ct&224==192{a4=2
goto H
}
if ct&240==224{a4=3
goto H
}
if ct&248==240{goto bZ
}
fV=0
b0:a4=fV
H:cu=6
*_i32(a,uint32(l0)+120)=t+cu
*_i32(a,uint32(l0)+112)=u+cu
cv=a4+cr
*_i32(a,uint32(l0)+76)=cv
*_i32(a,uint32(l0)+84)=p-cu
fW=int32(*_i8(a,uint32(cv)))
if 0<=fW{a5=fT
goto I
}
cw=fW&255
if cw&224==192{goto b1
}
if cw&240==224{goto b2
}
if cw&248==240{goto b3
}
fX=0
b4:a5=fX
I:cx=7
*_i32(a,uint32(l0)+120)=t+cx
*_i32(a,uint32(l0)+112)=u+cx
cy=cv+a5
*_i32(a,uint32(l0)+76)=cy
*_i32(a,uint32(l0)+84)=p-cx
fY=1
fZ=int32(*_i8(a,uint32(cy)))
if 0<=fZ{a6=fY
goto J
}
cz=fZ&255
if cz&224==192{a6=2
goto J
}
if cz&240==224{a6=3
goto J
}
if cz&248==240{goto b5
}
f0=0
b6:a6=f0
J:cA=8
*_i32(a,uint32(l0)+120)=t+cA
*_i32(a,uint32(l0)+112)=u+cA
cB=cy+a6
*_i32(a,uint32(l0)+76)=cB
f1=p-cA
*_i32(a,uint32(l0)+84)=f1
f2=int32(*_i8(a,uint32(cB)))
if 0<=f2{a7=fY
goto K
}
cC=f2&255
if cC&224==192{goto b7
}
if cC&240==224{goto b8
}
if cC&248==240{goto b9
}
f3=0
ca:a7=f3
K: *_i32(a,uint32(l0)+76)=cB+a7
v=f1
goto i
af:ff=0
o=ff
aN=fd
aq=ff
ar=fe
as=ab
goto m
b:fd=f
fe=0
goto af
cb: *_i32(a,uint32(l0))=1
goto a
cc: *_i32(a,uint32(l0))=1
goto a
j:j6= *_i32(a,uint32(l0)+84)
w=i
x=0
y=j6
goto f
aX:if C!=226{goto cd
}
iX=int32(*_u8(a,uint32(i)+1))
if iX!=128{goto s
}
iY=int32(*_u8(a,uint32(i)+2))
if iY&254==168{goto j
}
goto s
cd:switch C{case 0,9,10,13,32:goto j
default:goto s
}
t:if C==bN{goto j
}
ei=0
if base.B2i32(l1==ei)&base.B2i32(C==92)==ei{goto ce
}
aJ=int32(*_u8(a,uint32(i)+1))
if aJ!=194{goto cf
}
jx=int32(*_u8(a,uint32(i)+2))
if jx==133{goto y
}
L:jy= *_i32(a,uint32(b)+88)
jz= *_i32(a,uint32(b)+92)
if uint32(jy)<=uint32(jz+5){goto cg
}
eB=aJ
ch:ap=1
ab=0
switch eB&255-9{case 0,107:goto ci
default:case 23:goto cj
case 25:goto ck
case 38:goto cl
case 39:goto cm
case 67:goto cn
case 69:goto co
case 71:goto cp
case 76:goto cq
case 83:goto cr
case 86:goto cs
case 88:goto ct
case 89:goto cu
case 92:goto cv
case 93:goto cw
case 101:goto cx
case 105:goto cy
case 108:goto cz
case 109:goto cA
case 111:o=2
aN=ab
aq=ap
ar=ap
as=ab
goto m
}
*_i32(a,uint32(l0)+28)=8682913
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=8660789
nL= *_i64(a,uint32(h))
*_i64(a,uint32(l0)+16)=nL
j5= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+24)=j5
*_i32(a,uint32(l0)+40)=B
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_u(V)|base.I64_extend_i32_u(U)<<32
goto a
aY:bN=34
goto t
cB: *_i32(a,uint32(l0))=1
goto a
aZ:aF=b+84
bE=1
i2= *_i32(a,uint32(c))
bF= *_i32(a,uint32(aF))
d5=(i2-bF)<<(uint(bE)%32)
if uint32(d5)<=uint32(bE){goto cC
}
bG=d5
cD:if bF!=0{goto cE
}
i4=Fn38022(m,bG)
a=m.M
W=i4
cF:if W==0{goto cG
}
i5= *_i32(a,uint32(c))
d6= *_i32(a,uint32(aF))
bH=i5-d6
if bH!=0{goto cH
}
cI:i6= *_i32(a,uint32(d))
*_i32(a,uint32(d))=W+(i6-d6)
i7= *_i32(a,uint32(c))
i8= *_i32(a,uint32(aF))
d7=1
*_i32(a,uint32(c))=W+(i7-i8)<<(uint(d7)%32)
*_i32(a,uint32(aF))=W
d8=d7
cJ:if d8==0{goto cB
}
i9= *_i32(a,uint32(b)+92)
bI=i9
goto a0
cC:bG=bE
goto cD
cE:i3=Fn38025(m,bF,bG)
a=m.M
W=i3
goto cF
cG:d8=0
goto cJ
cH:base.MemoryFill(m,W+bH,int32(0),bH)
goto cI
a1:ee=4
goto a2
a3:aH=2
goto v
a4:aH=3
goto v
a5:eh=4
goto a6
ce:jb= *_i32(a,uint32(b)+88)
jc= *_i32(a,uint32(b)+92)
if uint32(jb)<=uint32(jc+5){goto cK
}
Z=i
ao=C
cL:if base.I32_extend8_s(ao)<0{goto cM
}
bU=Z
cN:eu=1
*_i32(a,uint32(l0)+76)=bU+eu
jr=int32(*_u8(a,uint32(bU)))
ev= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=ev+eu
*_u8(a,uint32(ev))=uint8(jr)
cO:js= *_i32(a,uint32(l0)+112)
bV=1
*_i32(a,uint32(l0)+112)=js+bV
jt= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=jt+bV
ju= *_i32(a,uint32(l0)+84)
ew=ju-bV
*_i32(a,uint32(l0)+84)=ew
v=ew
goto i
cK:aI=b+84
bO=1
jd= *_i32(a,uint32(c))
bP= *_i32(a,uint32(aI))
ej=(jd-bP)<<(uint(bO)%32)
if uint32(ej)<=uint32(bO){goto cP
}
bQ=ej
cQ:if bP!=0{goto cR
}
jf=Fn38022(m,bQ)
a=m.M
Y=jf
cS:if Y==0{goto cT
}
jg= *_i32(a,uint32(c))
ek= *_i32(a,uint32(aI))
bR=jg-ek
if bR!=0{goto cU
}
cV:jh= *_i32(a,uint32(d))
*_i32(a,uint32(d))=Y+(jh-ek)
ji= *_i32(a,uint32(c))
jj= *_i32(a,uint32(aI))
el=1
*_i32(a,uint32(c))=Y+(ji-jj)<<(uint(el)%32)
*_i32(a,uint32(aI))=Y
em=el
cW:if em==0{goto cb
}
en= *_i32(a,uint32(l0)+76)
jk=int32(*_u8(a,uint32(en)))
Z=en
ao=jk
goto cL
cP:bQ=bO
goto cQ
cR:je=Fn38025(m,bP,bQ)
a=m.M
Y=je
goto cS
cT:em=0
goto cW
cU:base.MemoryFill(m,Y+bR,int32(0),bR)
goto cV
cM:if ao&224!=192{goto cX
}
bT=Z
cY:es=1
*_i32(a,uint32(l0)+76)=bT+es
jp=int32(*_u8(a,uint32(bT)))
et= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=et+es
*_u8(a,uint32(et))=uint8(jp)
jq= *_i32(a,uint32(l0)+76)
bU=jq
goto cN
cX:if ao&240!=224{goto cZ
}
bS=Z
c0:eq=1
*_i32(a,uint32(l0)+76)=bS+eq
jn=int32(*_u8(a,uint32(bS)))
er= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=er+eq
*_u8(a,uint32(er))=uint8(jn)
jo= *_i32(a,uint32(l0)+76)
bT=jo
goto cY
cZ:if ao&248!=240{goto cO
}
eo=1
*_i32(a,uint32(l0)+76)=Z+eo
jl=int32(*_u8(a,uint32(Z)))
ep= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=ep+eo
*_u8(a,uint32(ep))=uint8(jl)
jm= *_i32(a,uint32(l0)+76)
bS=jm
goto c0
cf:if aJ!=226{goto c1
}
jv=int32(*_u8(a,uint32(i)+2))
if jv!=128{goto L
}
jw=int32(*_u8(a,uint32(i)+3))
if jw&254!=168{goto L
}
goto y
c1:switch aJ-10{case 0,3:goto y
default:goto L
}
cg:aK=b+84
bW=1
jA= *_i32(a,uint32(c))
bX= *_i32(a,uint32(aK))
ex=(jA-bX)<<(uint(bW)%32)
if uint32(ex)<=uint32(bW){goto c2
}
bY=ex
c3:if bX!=0{goto c4
}
jC=Fn38022(m,bY)
a=m.M
aa=jC
c5:if aa==0{goto c6
}
jD= *_i32(a,uint32(c))
ey= *_i32(a,uint32(aK))
bZ=jD-ey
if bZ!=0{goto c7
}
c8:jE= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aa+(jE-ey)
jF= *_i32(a,uint32(c))
jG= *_i32(a,uint32(aK))
ez=1
*_i32(a,uint32(c))=aa+(jF-jG)<<(uint(ez)%32)
*_i32(a,uint32(aK))=aa
eA=ez
c9:if eA==0{goto cc
}
jH= *_i32(a,uint32(l0)+76)
jI=int32(*_u8(a,uint32(jH)+1))
eB=jI
goto ch
c2:bY=bW
goto c3
c4:jB=Fn38025(m,bX,bY)
a=m.M
aa=jB
goto c5
c6:eA=0
goto c9
c7:base.MemoryFill(m,aa+bZ,int32(0),bZ)
goto c8
cz:o=4
aN=ab
aq=0
ar=ap
as=1
goto m
cq:o=8
aN=ab
aq=0
ar=ap
as=ab
goto m
cp:aM=1
fa= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=fa+aM
j2=226
*_u8(a,uint32(fa))=uint8(j2)
fb= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=fb+aM
j3=128
*_u8(a,uint32(fb))=uint8(j3)
fc= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=fc+aM
j4=169
*_u8(a,uint32(fc))=uint8(j4)
f=aM
goto b
cn:aL=1
e7= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=e7+aL
jZ=226
*_u8(a,uint32(e7))=uint8(jZ)
e8= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=e8+aL
j0=128
*_u8(a,uint32(e8))=uint8(j0)
e9= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=e9+aL
j1=168
*_u8(a,uint32(e9))=uint8(j1)
f=aL
goto b
cs:b1=1
e5= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=e5+b1
jX=194
*_u8(a,uint32(e5))=uint8(jX)
e6= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=e6+b1
jY=160
*_u8(a,uint32(e6))=uint8(jY)
f=b1
goto b
co:b0=1
e3= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=e3+b0
jV=194
*_u8(a,uint32(e3))=uint8(jV)
e4= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=e4+b0
jW=133
*_u8(a,uint32(e4))=uint8(jW)
f=b0
goto b
cr:e1=1
e2= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=e2+e1
jU=92
*_u8(a,uint32(e2))=uint8(jU)
f=e1
goto b
cl:eZ=1
e0= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=e0+eZ
jT=47
*_u8(a,uint32(e0))=uint8(jT)
f=eZ
goto b
ck:eX=1
eY= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eY+eX
jS=34
*_u8(a,uint32(eY))=uint8(jS)
f=eX
goto b
cj:eV=1
eW= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eW+eV
jR=32
*_u8(a,uint32(eW))=uint8(jR)
f=eV
goto b
cv:eT=1
eU= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eU+eT
jQ=27
*_u8(a,uint32(eU))=uint8(jQ)
f=eT
goto b
cy:eR=1
eS= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eS+eR
jP=13
*_u8(a,uint32(eS))=uint8(jP)
f=eR
goto b
cw:eP=1
eQ= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eQ+eP
jO=12
*_u8(a,uint32(eQ))=uint8(jO)
f=eP
goto b
cA:eN=1
eO= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eO+eN
jN=11
*_u8(a,uint32(eO))=uint8(jN)
f=eN
goto b
cx:eL=1
eM= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eM+eL
jM=10
*_u8(a,uint32(eM))=uint8(jM)
f=eL
goto b
ci:eJ=1
eK= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eK+eJ
jL=9
*_u8(a,uint32(eK))=uint8(jL)
f=eJ
goto b
cu:eH=1
eI= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eI+eH
jK=8
*_u8(a,uint32(eI))=uint8(jK)
f=eH
goto b
ct:eF=1
eG= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eG+eF
jJ=7
*_u8(a,uint32(eG))=uint8(jJ)
f=eF
goto b
cm:eC=1
eD= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=eD+eC
eE=0
*_u8(a,uint32(eD))=uint8(eE)
fd=eC
fe=eE
goto af
bw:aO=2
goto A
bx:aO=3
goto A
by:fl=4
goto bz
bA:fn=4
goto bB
bC:j7=Fn14412(m,l0,o)
a=m.M
j8=m.ExcPending
if j8!=0{goto e
}
if j7==0{goto a
}
goto bD
bE:fr=fq
goto bF
bG:cb= -55
goto aa
bH:cd= -55
goto ac
bI:cf= -55
goto ae
bJ: *_i32(a,uint32(l0)+28)=8682913
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=8984638
nM= *_i64(a,uint32(h))
*_i64(a,uint32(l0)+16)=nM
j9= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+24)=j9
*_i32(a,uint32(l0)+40)=B
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_u(V)|base.I64_extend_i32_u(U)<<32
goto a
bK:fy= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=fy+1
ka=int32(uint32(e)>>6)|192
*_u8(a,uint32(fy))=uint8(ka)
at=e&63| -128
goto n
bL:kb=int32(uint32(e)>>12)|224
*_u8(a,uint32(cg))=uint8(kb)
fz= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+92)=fz+1
fA=63
kc=int32(uint32(e)>>6)&fA|128
*_u8(a,uint32(fz))=uint8(kc)
at=e&fA| -128
goto n
bM:v=p
goto i
bN:fH=au
goto bO
bP:fJ=4
goto bQ
bR:fM=4
goto bS
bT:fP=4
goto bU
bV:a3=2
goto G
bW:a3=3
goto G
bX:fS=4
goto bY
bZ:fV=4
goto b0
b1:a5=2
goto I
b2:a5=3
goto I
b3:fX=4
goto b4
b5:f0=4
goto b6
b7:a7=2
goto K
b8:a7=3
goto K
b9:f3=4
goto ca
bp:kj=Fn14412(m,l0,3)
a=m.M
kk=m.ExcPending
if kk!=0{goto e
}
if kj==0{goto a
}
kl= *_i32(a,uint32(l0)+84)
km= *_i32(a,uint32(l0)+76)
cD=km
a8=kl
goto bq
br:f6=4
goto bs
l:ga=0
*_i32(a,uint32(l0)+120)=ga
gb=2
*_i32(a,uint32(l0)+112)=cE+gb
gc=a8-gb
*_i32(a,uint32(l0)+84)=gc
kt= *_i32(a,uint32(l0)+116)
gd=1
*_i32(a,uint32(l0)+116)=kt+gd
ge=int32(*_i8(a,uint32(g)))
if ga<=ge{ba=gd
goto M
}
cH=ge&255
if cH&224==192{ba=2
goto M
}
if cH&240==224{ba=3
goto M
}
if cH&248==240{goto da
}
gf=0
db:ba=gf
M:gg=ba+g
*_i32(a,uint32(l0)+76)=gg
w=gg
x=j
y=gc
goto f
bu:ks=int32(*_u8(a,uint32(g)+1))
if ks!=133{w=g
x=j
y=ac
goto f
}
goto l
bt:kq=int32(*_u8(a,uint32(g)+1))
if kq!=10{goto l
}
*_i32(a,uint32(l0)+120)=0
f7=3
*_i32(a,uint32(l0)+112)=cE+f7
f8=a8-f7
*_i32(a,uint32(l0)+84)=f8
f9=g+2
*_i32(a,uint32(l0)+76)=f9
kr= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=kr+1
w=f9
x=j
y=f8
goto f
da:gf=4
goto db
bc:ku=Fn14412(m,l0,1)
a=m.M
kv=m.ExcPending
if kv!=0{goto e
}
if ku==0{goto a
}
kw= *_i32(a,uint32(l0)+76)
bb=kw
goto bd
be:kz=Fn14412(m,l0,1)
a=m.M
kA=m.ExcPending
if kA!=0{goto e
}
if kz==0{goto a
}
goto bf
N:if dH!=0{av=bs
goto U
}
ni=Fn14412(m,l0,1)
a=m.M
nj=m.ExcPending
if nj!=0{goto e
}
if ni!=0{av=bs
goto U
}
goto a
c:nh= *_i32(a,uint32(l0)+84)
dH=nh
bs=1
goto N
x:l5= *_i32(a,uint32(l0)+84)
if uint32(l5)<=1{goto dc
}
dd:if av==0{goto de
}
mI= *_i32(a,uint32(b)+60)
mJ= *_i32(a,uint32(b)+64)
if uint32(mJ+5)<uint32(mI){goto ag
}
br=b+56
dy=1
mK= *_i32(a,uint32(aD))
dz= *_i32(a,uint32(br))
hO=(mK-dz)<<(uint(dy)%32)
if uint32(hO)<=uint32(dy){goto df
}
dA=hO
dg:if dz!=0{goto dh
}
mM=Fn38022(m,dA)
a=m.M
ai=mM
di:if ai==0{goto dj
}
mN= *_i32(a,uint32(aD))
hP= *_i32(a,uint32(br))
dB=mN-hP
if dB!=0{goto dk
}
dl:mO= *_i32(a,uint32(r))
*_i32(a,uint32(r))=ai+(mO-hP)
mP= *_i32(a,uint32(aD))
mQ= *_i32(a,uint32(br))
hQ=1
*_i32(a,uint32(aD))=ai+(mP-mQ)<<(uint(hQ)%32)
*_i32(a,uint32(br))=ai
hR=hQ
dm:if hR!=0{goto ag
}
*_i32(a,uint32(l0))=1
goto a
dn: *_i32(a,uint32(l0))=1
goto a
do: *_i32(a,uint32(l0))=1
goto a
dp: *_i32(a,uint32(l0))=1
goto a
dq: *_i32(a,uint32(l0))=1
goto a
bi:bn=b+84
dh=b+40
di= *_i32(a,uint32(dh))
hn= *_i32(a,uint32(an))
if di!=hn{goto dr
}
ds:hA=1
dt:if hA==0{goto dn
}
hB= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+48)=hB
l3= *_i32(a,uint32(b)+44)
bp=hB
dn=l3
goto W
bj:bj=b+84
c4=b+72
c5= *_i32(a,uint32(c4))
gT= *_i32(a,uint32(am))
if c5!=gT{goto du
}
dv:g6=1
dw:if g6==0{goto do
}
lC= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+80)=lC
bl=b+84
da=b+56
db= *_i32(a,uint32(da))
g7= *_i32(a,uint32(r))
if db!=g7{goto dx
}
dy:hk=1
dz:if hk!=0{goto dA
}
*_i32(a,uint32(l0))=1
goto a
bk:bh=b+84
cX=b+56
cY= *_i32(a,uint32(cX))
gD= *_i32(a,uint32(r))
if cY!=gD{goto dB
}
dC:gQ=1
dD:if gQ==0{goto dp
}
c3= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+64)=c3
lp= *_i32(a,uint32(b)+60)
gR=lp-c3
if gR==0{goto V
}
base.MemoryFill(m,c3,int32(0),gR)
goto V
bg:if av==0{goto dE
}
lb= *_i32(a,uint32(l0)+112)
bf=1
*_i32(a,uint32(l0)+112)=lb+bf
lc= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=lc+bf
ld= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=ld-bf
gB=int32(*_i8(a,uint32(D)))
if 0<=gB{bg=bf
goto O
}
cW=gB&255
if cW&224==192{bg=2
goto O
}
if cW&240==224{bg=3
goto O
}
if cW&248==240{goto dF
}
gC=0
dG:bg=gC
O: *_i32(a,uint32(l0)+76)=bg+D
goto c
bh:if cI!=194{goto k
}
kB=int32(*_u8(a,uint32(D)+1))
if kB!=133{goto k
}
goto x
bl:bc=b+84
cJ=1
kJ= *_i32(a,uint32(c))
cK= *_i32(a,uint32(bc))
gi=(kJ-cK)<<(uint(cJ)%32)
if uint32(gi)<=uint32(cJ){goto dH
}
cL=gi
dI:if cK!=0{goto dJ
}
kL=Fn38022(m,cL)
a=m.M
ad=kL
dK:if ad==0{goto dL
}
kM= *_i32(a,uint32(c))
gj= *_i32(a,uint32(bc))
cM=kM-gj
if cM!=0{goto dM
}
dN:kN= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ad+(kN-gj)
kO= *_i32(a,uint32(c))
kP= *_i32(a,uint32(bc))
gk=1
*_i32(a,uint32(c))=ad+(kO-kP)<<(uint(gk)%32)
*_i32(a,uint32(bc))=ad
gl=gk
dO:if gl==0{goto dq
}
kQ= *_i32(a,uint32(b)+92)
cN=kQ
goto bm
dH:cL=cJ
goto dI
dJ:kK=Fn38025(m,cK,cL)
a=m.M
ad=kK
goto dK
dL:gl=0
goto dO
dM:base.MemoryFill(m,ad+cM,int32(0),cM)
goto dN
dE:kS= *_i32(a,uint32(b)+44)
kT= *_i32(a,uint32(b)+48)
if uint32(kT+5)<uint32(kS){be=D
goto ah
}
bd=b+40
cO=1
kU= *_i32(a,uint32(aE))
cP= *_i32(a,uint32(bd))
gm=(kU-cP)<<(uint(cO)%32)
if uint32(gm)<=uint32(cO){goto dP
}
cQ=gm
dQ:if cP!=0{goto dR
}
kW=Fn38022(m,cQ)
a=m.M
ae=kW
dS:if ae==0{goto dT
}
kX= *_i32(a,uint32(aE))
gn= *_i32(a,uint32(bd))
cR=kX-gn
if cR!=0{goto dU
}
dV:kY= *_i32(a,uint32(an))
*_i32(a,uint32(an))=ae+(kY-gn)
kZ= *_i32(a,uint32(aE))
k0= *_i32(a,uint32(bd))
gp=1
*_i32(a,uint32(aE))=ae+(kZ-k0)<<(uint(gp)%32)
*_i32(a,uint32(bd))=ae
gq=gp
dW:if gq==0{goto dX
}
af= *_i32(a,uint32(l0)+76)
gr=int32(*_i8(a,uint32(af)))
if 0<=gr{be=af
goto ah
}
cS=gr&255
if cS&224!=192{goto dY
}
cU=af
dZ:gw=1
*_i32(a,uint32(l0)+76)=cU+gw
k5=int32(*_u8(a,uint32(cU)))
gx= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=gx+gw
*_u8(a,uint32(gx))=uint8(k5)
k6= *_i32(a,uint32(l0)+76)
be=k6
ah:gy=1
*_i32(a,uint32(l0)+76)=be+gy
k7=int32(*_u8(a,uint32(be)))
gz= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=gz+gy
*_u8(a,uint32(gz))=uint8(k7)
d0:k8= *_i32(a,uint32(l0)+112)
cV=1
*_i32(a,uint32(l0)+112)=k8+cV
k9= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=k9+cV
la= *_i32(a,uint32(l0)+84)
gA=la-cV
*_i32(a,uint32(l0)+84)=gA
dH=gA
bs=0
goto N
dP:cQ=cO
goto dQ
dR:kV=Fn38025(m,cP,cQ)
a=m.M
ae=kV
goto dS
dT:gq=0
goto dW
dU:base.MemoryFill(m,ae+cR,int32(0),cR)
goto dV
dX: *_i32(a,uint32(l0))=1
goto a
dY:if cS&240!=224{goto d1
}
cT=af
d2:gu=1
*_i32(a,uint32(l0)+76)=cT+gu
k3=int32(*_u8(a,uint32(cT)))
gv= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=gv+gu
*_u8(a,uint32(gv))=uint8(k3)
k4= *_i32(a,uint32(l0)+76)
cU=k4
goto dZ
d1:if cS&248!=240{goto d0
}
gs=1
*_i32(a,uint32(l0)+76)=af+gs
k1=int32(*_u8(a,uint32(af)))
gt= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=gt+gs
*_u8(a,uint32(gt))=uint8(k1)
k2= *_i32(a,uint32(l0)+76)
cT=k2
goto d2
dF:gC=4
goto dG
dB:gE=gD-cY
gF= *_i32(a,uint32(c))
gG= *_i32(a,uint32(d))
if gF-gG<=gE{goto d3
}
gO=cY
c2=gE
gP=gG
d4:if c2!=0{goto d5
}
d6:lm= *_i32(a,uint32(d))
ln= *_i32(a,uint32(r))
lo= *_i32(a,uint32(cX))
*_i32(a,uint32(d))=lm+(ln-lo)
goto dC
d3:le= *_i32(a,uint32(bh))
bi=le
gH=gF
d7:cZ=1
gI=(gH-bi)<<(uint(cZ)%32)
if uint32(gI)<=uint32(cZ){goto d8
}
c0=gI
d9:if bi!=0{goto ea
}
lg=Fn38022(m,c0)
a=m.M
E=lg
eb:if E==0{goto ec
}
lh= *_i32(a,uint32(c))
gJ= *_i32(a,uint32(bh))
c1=lh-gJ
if c1!=0{goto ed
}
ee:li= *_i32(a,uint32(d))
*_i32(a,uint32(d))=E+(li-gJ)
lj= *_i32(a,uint32(c))
lk= *_i32(a,uint32(bh))
*_i32(a,uint32(c))=E+(lj-lk)<<1
*_i32(a,uint32(bh))=E
ll= *_i32(a,uint32(r))
gK= *_i32(a,uint32(cX))
gL=ll-gK
gM= *_i32(a,uint32(c))
gN= *_i32(a,uint32(d))
if gM-gN<=gL{bi=E
gH=gM
goto d7
}
gO=gK
c2=gL
gP=gN
goto d4
d8:c0=cZ
goto d9
ea:lf=Fn38025(m,bi,c0)
a=m.M
E=lf
goto eb
ec:gQ=0
goto dD
ed:base.MemoryFill(m,E+c1,int32(0),c1)
goto ee
d5:base.MemoryCopy(m,gP,gO,c2)
goto d6
du:gU=gT-c5
gV= *_i32(a,uint32(c))
gW= *_i32(a,uint32(d))
if gV-gW<=gU{goto ef
}
g4=c5
c9=gU
g5=gW
eg:if c9!=0{goto eh
}
ei:lz= *_i32(a,uint32(d))
lA= *_i32(a,uint32(am))
lB= *_i32(a,uint32(c4))
*_i32(a,uint32(d))=lz+(lA-lB)
goto dv
ef:lr= *_i32(a,uint32(bj))
bk=lr
gX=gV
ej:c6=1
gY=(gX-bk)<<(uint(c6)%32)
if uint32(gY)<=uint32(c6){goto ek
}
c7=gY
el:if bk!=0{goto em
}
lt=Fn38022(m,c7)
a=m.M
F=lt
en:if F==0{goto eo
}
lu= *_i32(a,uint32(c))
gZ= *_i32(a,uint32(bj))
c8=lu-gZ
if c8!=0{goto ep
}
eq:lv= *_i32(a,uint32(d))
*_i32(a,uint32(d))=F+(lv-gZ)
lw= *_i32(a,uint32(c))
lx= *_i32(a,uint32(bj))
*_i32(a,uint32(c))=F+(lw-lx)<<1
*_i32(a,uint32(bj))=F
ly= *_i32(a,uint32(am))
g0= *_i32(a,uint32(c4))
g1=ly-g0
g2= *_i32(a,uint32(c))
g3= *_i32(a,uint32(d))
if g2-g3<=g1{bk=F
gX=g2
goto ej
}
g4=g0
c9=g1
g5=g3
goto eg
ek:c7=c6
goto el
em:ls=Fn38025(m,bk,c7)
a=m.M
F=ls
goto en
eo:g6=0
goto dw
ep:base.MemoryFill(m,F+c8,int32(0),c8)
goto eq
eh:base.MemoryCopy(m,g5,g4,c9)
goto ei
dx:g8=g7-db
g9= *_i32(a,uint32(c))
ha= *_i32(a,uint32(d))
if g9-ha<=g8{goto er
}
hi=db
df=g8
hj=ha
es:if df!=0{goto et
}
eu:lL= *_i32(a,uint32(d))
lM= *_i32(a,uint32(r))
lN= *_i32(a,uint32(da))
*_i32(a,uint32(d))=lL+(lM-lN)
goto dy
er:lD= *_i32(a,uint32(bl))
bm=lD
hb=g9
ev:dc=1
hc=(hb-bm)<<(uint(dc)%32)
if uint32(hc)<=uint32(dc){goto ew
}
dd=hc
ex:if bm!=0{goto ey
}
lF=Fn38022(m,dd)
a=m.M
G=lF
ez:if G==0{goto eA
}
lG= *_i32(a,uint32(c))
hd= *_i32(a,uint32(bl))
de=lG-hd
if de!=0{goto eB
}
eC:lH= *_i32(a,uint32(d))
*_i32(a,uint32(d))=G+(lH-hd)
lI= *_i32(a,uint32(c))
lJ= *_i32(a,uint32(bl))
*_i32(a,uint32(c))=G+(lI-lJ)<<1
*_i32(a,uint32(bl))=G
lK= *_i32(a,uint32(r))
he= *_i32(a,uint32(da))
hf=lK-he
hg= *_i32(a,uint32(c))
hh= *_i32(a,uint32(d))
if hg-hh<=hf{bm=G
hb=hg
goto ev
}
hi=he
df=hf
hj=hh
goto es
ew:dd=dc
goto ex
ey:lE=Fn38025(m,bm,dd)
a=m.M
G=lE
goto ez
eA:hk=0
goto dz
eB:base.MemoryFill(m,G+de,int32(0),de)
goto eC
et:base.MemoryCopy(m,hj,hi,df)
goto eu
dA:dg= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+80)=dg
lO= *_i32(a,uint32(b)+76)
hl=lO-dg
if hl!=0{goto eD
}
eE:hm= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+64)=hm
lP= *_i32(a,uint32(b)+60)
bp=hm
dn=lP
goto W
eD:base.MemoryFill(m,dg,int32(0),hl)
goto eE
dr:ho=hn-di
hp= *_i32(a,uint32(c))
hq= *_i32(a,uint32(d))
if hp-hq<=ho{goto eF
}
hy=di
dm=ho
hz=hq
eG:if dm!=0{goto eH
}
eI:lY= *_i32(a,uint32(d))
lZ= *_i32(a,uint32(an))
l2= *_i32(a,uint32(dh))
*_i32(a,uint32(d))=lY+(lZ-l2)
goto ds
eF:lQ= *_i32(a,uint32(bn))
bo=lQ
hr=hp
eJ:dj=1
hs=(hr-bo)<<(uint(dj)%32)
if uint32(hs)<=uint32(dj){goto eK
}
dk=hs
eL:if bo!=0{goto eM
}
lS=Fn38022(m,dk)
a=m.M
H=lS
eN:if H==0{goto eO
}
lT= *_i32(a,uint32(c))
ht= *_i32(a,uint32(bn))
dl=lT-ht
if dl!=0{goto eP
}
eQ:lU= *_i32(a,uint32(d))
*_i32(a,uint32(d))=H+(lU-ht)
lV= *_i32(a,uint32(c))
lW= *_i32(a,uint32(bn))
*_i32(a,uint32(c))=H+(lV-lW)<<1
*_i32(a,uint32(bn))=H
lX= *_i32(a,uint32(an))
hu= *_i32(a,uint32(dh))
hv=lX-hu
hw= *_i32(a,uint32(c))
hx= *_i32(a,uint32(d))
if hw-hx<=hv{bo=H
hr=hw
goto eJ
}
hy=hu
dm=hv
hz=hx
goto eG
eK:dk=dj
goto eL
eM:lR=Fn38025(m,bo,dk)
a=m.M
H=lR
goto eN
eO:hA=0
goto dt
eP:base.MemoryFill(m,H+dl,int32(0),dl)
goto eQ
eH:base.MemoryCopy(m,hz,hy,dm)
goto eI
bn:base.MemoryFill(m,bp,int32(0),hC)
goto bo
dc:l6=Fn14412(m,l0,2)
a=m.M
l7=m.ExcPending
if l7!=0{goto e
}
if l6==0{goto a
}
goto dd
h: *_i32(a,uint32(l0)+84)=q
dH=q
bs=z
goto N
de:do= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+48)=do
l8= *_i32(a,uint32(b)+44)
hD=l8-do
if hD!=0{goto eR
}
eS:l9= *_i32(a,uint32(b)+76)
ma= *_i32(a,uint32(b)+80)
if uint32(ma+5)<uint32(l9){goto ai
}
bq=b+72
dp=1
mb= *_i32(a,uint32(aC))
dq= *_i32(a,uint32(bq))
hE=(mb-dq)<<(uint(dp)%32)
if uint32(hE)<=uint32(dp){goto eT
}
dr=hE
eU:if dq!=0{goto eV
}
md=Fn38022(m,dr)
a=m.M
ag=md
eW:if ag==0{goto eX
}
me= *_i32(a,uint32(aC))
hF= *_i32(a,uint32(bq))
ds=me-hF
if ds!=0{goto eY
}
eZ:mf= *_i32(a,uint32(am))
*_i32(a,uint32(am))=ag+(mf-hF)
mg= *_i32(a,uint32(aC))
mh= *_i32(a,uint32(bq))
hG=1
*_i32(a,uint32(aC))=ag+(mg-mh)<<(uint(hG)%32)
*_i32(a,uint32(bq))=ag
hH=hG
e0:if hH!=0{goto ai
}
*_i32(a,uint32(l0))=1
goto a
eR:base.MemoryFill(m,do,int32(0),hD)
goto eS
ai:I= *_i32(a,uint32(l0)+76)
dt=int32(*_u8(a,uint32(I)))
switch dt-10{case 0:goto e1
case 1,2:goto c
case 3:goto e2
default:}
if dt==194{goto e3
}
if dt!=226{goto c
}
mi=int32(*_u8(a,uint32(I)+1))
if mi!=128{goto c
}
mj=int32(*_u8(a,uint32(I)+2))
if mj&254!=168{goto c
}
k=1
*_i32(a,uint32(l0)+76)=I+k
mk=int32(*_u8(a,uint32(I)))
hI= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=hI+k
*_u8(a,uint32(hI))=uint8(mk)
hJ= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=hJ+k
ml=int32(*_u8(a,uint32(hJ)))
hK= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=hK+k
*_u8(a,uint32(hK))=uint8(ml)
hL= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=hL+k
mm=int32(*_u8(a,uint32(hL)))
hM= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+80)=hM+k
*_u8(a,uint32(hM))=uint8(mm)
*_i32(a,uint32(l0)+120)=0
mn= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=mn+k
mo= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=mo+k
mp= *_i32(a,uint32(l0)+84)
q=mp-k
z=k
goto h
eT:dr=dp
goto eU
eV:mc=Fn38025(m,dq,dr)
a=m.M
ag=mc
goto eW
eX:hH=0
goto e0
eY:base.MemoryFill(m,ag+ds,int32(0),ds)
goto eZ
e3:mC=int32(*_u8(a,uint32(I)+1))
if mC!=133{goto c
}
hN= *_i32(a,uint32(b)+80)
aw=1
*_i32(a,uint32(b)+80)=hN+aw
mD=10
*_u8(a,uint32(hN))=uint8(mD)
*_i32(a,uint32(l0)+120)=0
mE= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=mE+2
mF= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=mF+aw
mG= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=mG+aw
mH= *_i32(a,uint32(l0)+84)
q=mH-aw
z=aw
goto h
aj:ah=1
*_i32(a,uint32(b)+80)=dx+ah
mx=10
*_u8(a,uint32(dx))=uint8(mx)
*_i32(a,uint32(l0)+120)=0
my= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=my+ah
mz= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=mz+ah
mA= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=mA+ah
mB= *_i32(a,uint32(l0)+84)
q=mB-ah
z=ah
goto h
e1:mw= *_i32(a,uint32(b)+80)
dx=mw
goto aj
e2:du= *_i32(a,uint32(b)+80)
mq=int32(*_u8(a,uint32(I)+1))
if mq!=10{dx=du
goto aj
}
dv=1
*_i32(a,uint32(b)+80)=du+dv
mr=10
*_u8(a,uint32(du))=uint8(mr)
*_i32(a,uint32(l0)+120)=0
ms= *_i32(a,uint32(l0)+76)
dw=2
*_i32(a,uint32(l0)+76)=ms+dw
mt= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=mt+dw
mu= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=mu+dv
mv= *_i32(a,uint32(l0)+84)
q=mv-dw
z=dv
goto h
ag:J= *_i32(a,uint32(l0)+76)
dC=int32(*_u8(a,uint32(J)))
switch dC-10{case 0:goto e4
case 1,2:goto c
case 3:goto e5
default:}
if dC==194{goto e6
}
if dC!=226{goto c
}
mR=int32(*_u8(a,uint32(J)+1))
if mR!=128{goto c
}
mS=int32(*_u8(a,uint32(J)+2))
if mS&254!=168{goto c
}
l=1
*_i32(a,uint32(l0)+76)=J+l
mT=int32(*_u8(a,uint32(J)))
hS= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=hS+l
*_u8(a,uint32(hS))=uint8(mT)
hT= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=hT+l
mU=int32(*_u8(a,uint32(hT)))
hU= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=hU+l
*_u8(a,uint32(hU))=uint8(mU)
hV= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=hV+l
mV=int32(*_u8(a,uint32(hV)))
hW= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=hW+l
*_u8(a,uint32(hW))=uint8(mV)
*_i32(a,uint32(l0)+120)=0
mW= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=mW+l
mX= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=mX+l
mY= *_i32(a,uint32(l0)+84)
q=mY-l
z=l
goto h
df:dA=dy
goto dg
dh:mL=Fn38025(m,dz,dA)
a=m.M
ai=mL
goto di
dj:hR=0
goto dm
dk:base.MemoryFill(m,ai+dB,int32(0),dB)
goto dl
e6:nb=int32(*_u8(a,uint32(J)+1))
if nb!=133{goto c
}
hX= *_i32(a,uint32(b)+64)
ax=1
*_i32(a,uint32(b)+64)=hX+ax
nc=10
*_u8(a,uint32(hX))=uint8(nc)
*_i32(a,uint32(l0)+120)=0
nd= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=nd+2
ne= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=ne+ax
nf= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=nf+ax
ng= *_i32(a,uint32(l0)+84)
q=ng-ax
z=ax
goto h
ak:aj=1
*_i32(a,uint32(b)+64)=dG+aj
m6=10
*_u8(a,uint32(dG))=uint8(m6)
*_i32(a,uint32(l0)+120)=0
m7= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=m7+aj
m8= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=m8+aj
m9= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=m9+aj
na= *_i32(a,uint32(l0)+84)
q=na-aj
z=aj
goto h
e4:m5= *_i32(a,uint32(b)+64)
dG=m5
goto ak
e5:dD= *_i32(a,uint32(b)+64)
mZ=int32(*_u8(a,uint32(J)+1))
if mZ!=10{dG=dD
goto ak
}
dE=1
*_i32(a,uint32(b)+64)=dD+dE
m0=10
*_u8(a,uint32(dD))=uint8(m0)
*_i32(a,uint32(l0)+120)=0
m1= *_i32(a,uint32(l0)+76)
dF=2
*_i32(a,uint32(l0)+76)=m1+dF
m2= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=m2+dF
m3= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=m3+dE
m4= *_i32(a,uint32(l0)+84)
q=m4-dF
z=dE
goto h
aC:hZ=4
goto aD
aE:h1=2
goto aF
aG:Fn38023(m,h2)
a=m.M
goto aH
aI:Fn38023(m,h3)
a=m.M
goto aJ
aK:Fn38023(m,h4)
a=m.M
goto aL
e7: *_i32(a,uint32(l0))=1
nG= *_i32(a,uint32(b))
switch nG-4{case 0:goto e8
default:case 14,15,17:goto e9
case 16:goto fa
}
P:ay=0
*_i64(a,uint32(b)+32)=ay
*_i64(a,uint32(b)+24)=ay
*_i64(a,uint32(b)+16)=ay
*_i64(a,uint32(b)+8)=ay
*_i64(a,uint32(b))=ay
goto S
aM:K=l0+136
ak=l0+144
bv=l0+140
dJ= *_i32(a,uint32(bv))
bw= *_i32(a,uint32(A))
al= *_i32(a,uint32(K))
nq= *_i32(a,uint32(ak))
if al!=nq{N=dJ
bx=al
dM=bw
goto al
}
if dJ!=bw{N=dJ
bx=al
dM=bw
goto al
}
dK=1
h6=(bw-al)<<(uint(dK)%32)
if uint32(h6)<=uint32(dK){goto fb
}
dL=h6
fc:if al!=0{goto fd
}
ns=Fn38022(m,dL)
a=m.M
L=ns
fe:if L==0{goto ff
}
nt= *_i32(a,uint32(ak))
nu= *_i32(a,uint32(K))
*_i32(a,uint32(ak))=L+(nt-nu)
nv= *_i32(a,uint32(A))
nw= *_i32(a,uint32(K))
*_i32(a,uint32(A))=L+(nv-nw)
nx= *_i32(a,uint32(bv))
ny= *_i32(a,uint32(K))
*_i32(a,uint32(bv))=L+(nx-ny)<<1
*_i32(a,uint32(K))=L
nz= *_i32(a,uint32(bv))
nA= *_i32(a,uint32(A))
N=nz
bx=L
dM=nA
al:if N==dM{goto fg
}
fh:ib=1
fi:if ib==0{goto e7
}
nF= *_i32(a,uint32(A))
O=nF
goto aN
fb:dL=dK
goto fc
fd:nr=Fn38025(m,al,dL)
a=m.M
L=nr
goto fe
ff:ib=0
goto fi
fg:dN= *_i32(a,uint32(ak))
if N==dN{goto fj
}
h7=N-dN
if h7!=0{goto fk
}
fl:nB= *_i32(a,uint32(K))
nC= *_i32(a,uint32(ak))
nD= *_i32(a,uint32(A))
h8=nC
h9=nB
ia=nD
fm: *_i32(a,uint32(A))=ia-h8+h9
nE= *_i32(a,uint32(K))
*_i32(a,uint32(ak))=nE
goto fh
fj:h8=N
h9=bx
ia=N
goto fm
fk:base.MemoryCopy(m,bx,dN,h7)
goto fl
am:Fn38023(m,ih)
a=m.M
goto P
o:ig= *_i32(a,uint32(b)+8)
if ig==0{goto P
}
ih=ig
goto am
e9:ie= *_i32(a,uint32(b)+4)
if ie==0{goto P
}
ih=ie
goto am
fa:id= *_i32(a,uint32(b)+4)
if id==0{goto o
}
Fn38023(m,id)
a=m.M
goto o
e8:ic= *_i32(a,uint32(b)+4)
if ic==0{goto o
}
Fn38023(m,ic)
a=m.M
goto o
as:Fn38023(m,ii)
a=m.M
goto at
au:Fn38023(m,ik)
a=m.M
goto av
aw:Fn38023(m,il)
a=m.M
goto ax
ay:Fn38023(m,im)
a=m.M
goto az
}
func Fn15244(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,kV,b,bo,cR,kW,kX,kY,fr,kZ,k0,k1,k2,fs,ft,k3 int32
var k4,c,aI,k5,h,fu,s,fv,bp,cS,bq,br,fw,k6,k7,k8 int32
var k9,la,lb,am,lc,ld,le,lf,lg,aJ,e,q,t,f,g,y int32
var cT,cU,bs,lh,li,lj,lk,ll,lm,ln,bt,lo,d,fx,I,an int32
var fy,fz,cV,cW,fA,fB,fC,cX,fD,cY,fE,fF,fG,fH,fI,cZ int32
var c0,fJ,fK,fL,c1,fM,c2,fN,fO,fP,fQ,bu,c3,fR,fS,fT int32
var c4,fU,c5,fV,fW,fX,fY,fZ,bv,bw,f0,f1,f2,c6,f3,c7 int32
var f4,f5,c8,c9,lp,f6,f7,da,db,dc,f8,f9,dd,ga,gb,gc int32
var de,ao,gd,aK,aL,df,dg,ge,lq,dh,lr,gf,aM,di,gg,ls int32
var gh,gi,lt,bx,gj,lu,gk,ap,aq,aN,aO,dj,dk,gl,lv,dl int32
var lw,gm,aP,dm,gn,lx,gp,gq,ly,by,gr,lz,gs,ar,as,lA int32
var gt,lB,gu,lC,dn,do,gv,gw,dp,gx,u,gy,bz,dq,bA,bB int32
var gz,lD,lE,lF,lG,lH,lI,bC,lJ,lK,bD,lL,lM,gA,E,gB int32
var bE,dr,bF,bG,gC,lN,lO,lP,lQ,lR,ds,gD,aQ,lS,gE,lT int32
var lU,dt,lV,gF,lW,du,lX,gG,dv,dw,gH,lY,gI,bH,lZ,o int32
var l4,gJ,l5,l6,l7,l8,dx,gK,dy,aR,bI,dz,aS,bJ,dA,gL int32
var dB,gM,T,at,gN,gO,l9,dC,gP,aT,bK,gQ,aU,dD,ma,dE int32
var gR,bL,dF,au,mb,mc,md,bM,aV,dG,gS,gT,aW,av,bN,bO int32
var gU,me,aX,gV,dH,dI,gW,mf,gX,bP,mg,z,mh,gY,dJ,dK int32
var gZ,mi,g0,bQ,mj,g1,dL,dM,g2,mk,g3,bR,ml,bS,g4,mm int32
var bT,mn,mo,mp,bU,mq,mr,ms,g5,dN,g6,dO,mt,mu,mv,r int32
var F,dP,g7,g8,g9,ha,dQ,aY,hb,mw,mx,my,G,mz,mA,mB int32
var mC,dR,bV,mD,mE,dS,mF,mG,hc,mH,mI,mJ,aw,mK,hd,dT int32
var dU,he,mL,hf,bW,ax,mM,hg,mN,mO,mP,mQ,mR,B,hh,mS int32
var ay,mT,az,mU,mV,aA,mW,hi,dV,dW,hj,mX,hk,bX,aB,mY int32
var mZ,bY,m0,m1,m2,m3,bZ,b0,m4,m5,m6,dX,m7,m8,dY,m9 int32
var na,nb,hl,nc,dZ,hm,d0,hn,ho,hp,hq,b1,nd,ne,hr,nf int32
var ng,nh,d1,ni,nj,hs,nk,ht,aZ,hu,hv,a0,nl,hw,nm,hx int32
var nn,no,np,hy,nq,nr,ns,k,l,n,nt,nu,J,K,L,N int32
var O,P,a1,nv,nw,nx,ny,nz,nA,b2,d2,hz,nB,hA,v,d3 int32
var hB,d4,d5,a2,d6,d7,hC,nC,nD,nE,nF,nG,nH,b3,nI,aC int32
var nJ,nK,nL,nM,nN,nO,hD,d8,hE,d9,hF,nP,nQ,hG,hH,nR int32
var nS,hI,ea,hJ,eb,nT,nU,nV,p,w,i,C,U,V,a3,b4 int32
var nW,b5,nX,hK,hL,hM,hN,ec,hO,hP,hQ,ed,hR,hS,hT,hU int32
var b6,ee,hV,ef,hW,hX,hY,eg,hZ,h0,eh,ei,ej,h1,h2,ek int32
var el,em,h3,nY,nZ,n0,W,n1,h4,h5,Q,aD,a4,h6,h7,n2 int32
var n3,b7,b8,n4,n5,h8,en,h9,ia,ib,eo,ic,a5,id,n6,ie int32
var n7,n8,ig,ep,ih,ii,b9,n9,oa,ob,oc,ca,cb,od,oe,ij int32
var eq,ik,il,im,er,in,a6,io,of,ip,og,oh,iq,es,ir,is int32
var cc,oi,oj,ok,cd,ce,it,ol,om,a7,X,iu,et,eu,cf,aE int32
var on,iv,cg,ev,a8,iw,ix,iy,ch,iz,ci,oo,op,cj,oq,iA int32
var iB,or,iC,os,iD,ew,ck,iE,iF,iG,ex,x,iH,ot,ou,ov int32
var iI,ow,ey,ox,ez,iJ,iK,iL,eA,cl,ac,ad,iM,eB,a9,ae int32
var oy,oz,eC,oA,oB,oC,oD,oE,oF,af,ba,iN,iO,eD,iP,oG int32
var iQ,eE,iR,iS,iT,oH,iU,oI,oJ,oK,oL,eF,oM,iV,oN,cm int32
var oO,cn,oP,iW,co,iX,iY,ag,ah,iZ,D,eG,bb,cp,oQ,cq int32
var oR,i0,i1,i2,i3,eH,i4,i5,i6,eI,i7,i8,i9,ja,cr,eJ int32
var jb,eK,jc,jd,je,eL,jf,jg,eM,eN,eO,jh,ji,eP,eQ,eR int32
var jj,oS,oT,oU,Y,oV,ai,aj,eS,aF,bc,Z,R,jk,S,jl int32
var jm,oW,oX,cs,bd,jn,jo,jp,ct,jq,jr,be,oY,js,oZ,cu int32
var o0,jt,ju,o1,eT,o2,o3,o4,o5,aa,cv,aG,o6,jv,jw,eU int32
var jx,o7,jy,eV,jz,jA,jB,o8,jC,o9,pa,pb,pc,cw,pd,cx int32
var pe,jD,cy,jE,jF,pf,cz,cA,pg,ph,jG,eW,jH,jI,jJ,eX int32
var jK,bf,jL,pi,jM,pj,pk,jN,eY,jO,jP,cB,pl,jQ,jR,eZ int32
var jS,e0,jT,jU,jV,jW,cC,pm,pn,jX,po,pp,pq,jY,pr,ps int32
var jZ,pt,e1,j0,bg,pu,pv,pw,px,py,e2,pz,bh,bi,cD,bj int32
var j1,pA,A,ak,bk,j2,pB,j3,cE,e3,j4,bl,e4,pC,pD,pE int32
var j5,e5,e6,cF,j6,j7,cG,e7,j8,j9,bm,e8,e9,fa,ka,fb int32
var kb,kc,fc,kd,pF,ke,fd,kf,kg,pG,pH,cH,pI,kh,cI,ki int32
var kj,kk,pJ,kl,km,pK,kn,fe,ff,aH,ko,kp,pL,pM,pN,fg int32
var pO,pP,kq,kr,pQ,pR,pS,pT,ks,fh,pU,pV,cJ,cK,bn,kt int32
var ku,kv,kw,kx,ky,kz,fi,fj,pW,pX,cL,pY,kA,fk,kB,kC int32
var fl,pZ,p0,kD,p1,kE,H,cM,p2,kF,fm,p3,kG,p4,p5,p6 int32
var p7,kH,p8,p9,qa,qb,qc,al,ab,fn,kI,kJ,kK,cN,kL,cO int32
var qd,qe,qf,qg,qh,qi,qj,qk,ql,qm,fo,kM,kN,qn,qo,qp int32
var qq,qr,qs,kO,fp,kP,fq,qt,qu,qv,cP int32
var cQ,kQ,kR,kS,kT,kU int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=k1,k9,lf,ll,lG,lQ,mu,ny,nF,nM,nP,nU,oq,oP,o0,pe
_,_,_=pI,pY,qu
j=0
kV=m.G0
b=kV-528
m.G0=b
bo= *_i32(a,uint32(l0)+36)
cR= *_i32(a,uint32(bo)+16)
kW=int32(*_u8(a,uint32(cR)))
if kW!=60{cP=j
goto p
}
kX= *_i32(a,uint32(l0)+304)
kY= *_i32(a,uint32(l0)+300)
fr=1
*_i32(a,uint32(bo)+16)=cR+fr
kZ= *_i32(a,uint32(bo)+32)
*_i32(a,uint32(bo)+32)=kZ+fr
k0=int32(*_u8(a,uint32(cR)+1))
if k0==0{goto aM
}
aN:fs= *_i32(a,uint32(l0)+484)
ft= *_i32(a,uint32(fs)+16)
if ft== -1{goto aO
}
*_i32(a,uint32(fs)+16)=ft+1
Fn15270(m,b+520,l0,b+512)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
c= *_i32(a,uint32(b)+524)
if c==0{goto aP
}
h= *_i32(a,uint32(b)+516)
fu=0
aQ:s= *_i32(a,uint32(l0)+36)
fv= *_i32(a,uint32(s)+16)
bp=fu
cS=fv
bq=fv
aR:br=int32(*_u8(a,uint32(bq)))
if br==32{goto F
}
if 2<=uint32((br-9)&255){goto aS
}
if br!=10{goto F
}
fw=1
*_i32(a,uint32(s)+32)=fw
k6= *_i32(a,uint32(s)+28)
*_i32(a,uint32(s)+28)=k6+fw
aT:kO=bp+1
if kO<bp{goto aU
}
fp=kO
aV:kP=1
fq=bq+kP
qt=int32(*_u8(a,uint32(fq)))
if qt!=0{bp=fp
cS=cS+kP
bq=fq
goto aR
}
*_i32(a,uint32(s)+16)=fq
qu=Fn15280(m,l0)
a=m.M
qv=m.ExcPending
if qv!=0{goto a
}
fu=fp
goto aQ
p:m.G0=b+528
return cP
aM:k1=Fn15280(m,l0)
a=m.M
k2=m.ExcPending
if k2==0{goto aN
}
a:return 0
aO:Fn15273(m,l0)
a=m.M
k3=m.ExcPending
if k3!=0{goto a
}
cP=j
goto p
aP: *_i32(a,uint32(b))=9760916
aI=0
Fn15275(m,l0,1,68,3,aI,aI,aI,aI,8635152,b)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
cP=aI
goto p
F:qs= *_i32(a,uint32(s)+32)
*_i32(a,uint32(s)+32)=qs+1
goto aT
aW: *_i32(a,uint32(s)+16)=bq
if bp<5{am=s
goto G
}
k7=int32(*_u8(a,uint32(s)+52))
if k7&64!=0{am=s
goto G
}
k8= *_i32(a,uint32(s)+20)
if 249<k8-cS{am=s
goto G
}
k9=Fn15280(m,l0)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
lb= *_i32(a,uint32(l0)+36)
am=lb
G:lc=int32(*_u8(a,uint32(am)+52))
if lc&64!=0{goto am
}
ld= *_i32(a,uint32(am)+20)
le= *_i32(a,uint32(am)+16)
if 249<ld-le{goto am
}
lf=Fn15280(m,l0)
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
am:aJ=j
e=kY
q=j
t=j
f=j
g=kX
y=j
H:cT= *_i32(a,uint32(l0)+36)
cU= *_i32(a,uint32(cT)+16)
bs=int32(*_u8(a,uint32(cU)))
switch bs-47{case 0:goto aX
default:case 15:p=e
w=q
i=t
C=f
U=g
V=y
goto d
}
if uint32((bs-9)&255)<2{goto I
}
if bs==13{goto I
}
if uint32(bs)<32{p=e
w=q
i=t
C=f
U=g
V=y
goto d
}
I:li= *_i32(a,uint32(l0)+212)
if 1<li{p=e
w=q
i=t
C=f
U=g
V=y
goto d
}
*_i32(a,uint32(b)+492)= -1
lj=int32(*_u8(a,uint32(cT)+52))
if lj&64!=0{goto an
}
lk= *_i32(a,uint32(cT)+20)
if 249<lk-cU{goto an
}
ll=Fn15280(m,l0)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
an:Fn15270(m,b+520,l0,b+496)
a=m.M
ln=m.ExcPending
if ln!=0{goto a
}
cQ= *_i64(a,uint32(b)+520)
kQ=int64(uint64(cQ)>>32)
if kQ==0{goto aY
}
d=base.I32_wrap_i64(kQ)
fx=0
I= *_i32(a,uint32(b)+500)
an= *_i32(a,uint32(l0)+352)
if an!=0{goto aZ
}
dp=fx
a0:gx=fx
a1:u= *_i32(a,uint32(l0)+36)
gy= *_i32(a,uint32(u)+16)
bz=gx
dq=gy
bA=gy
a2:bB=int32(*_u8(a,uint32(bA)))
if bB==32{goto J
}
if 2<=uint32((bB-9)&255){goto a3
}
if bB!=10{goto J
}
gz=1
*_i32(a,uint32(u)+32)=gz
lD= *_i32(a,uint32(u)+28)
*_i32(a,uint32(u)+28)=lD+gz
a4:hI=bz+1
if hI<bz{goto a5
}
ea=hI
a6:hJ=1
eb=bA+hJ
nT=int32(*_u8(a,uint32(eb)))
if nT!=0{bz=ea
dq=dq+hJ
bA=eb
goto a2
}
*_i32(a,uint32(u)+16)=eb
nU=Fn15280(m,l0)
a=m.M
nV=m.ExcPending
if nV!=0{goto a
}
gx=ea
goto a1
aS:if br!=13{goto aW
}
goto F
a7:a3= *_i32(a,uint32(l0)+348)
if a3==0{a7=j
X=C
goto q
}
b4=0
nW=m.G0
b5=nW-16
m.G0=b5
if a3==b4{W=b4
goto r
}
if c==0{W=b4
goto r
}
nX= *_i32(a,uint32(a3)+4)
if nX==0{W=b4
goto r
}
hK= *_i32(a,uint32(a3)+16)
hL=base.I32_rotl(hK,int32(15))
hM=hK^15104
hN=int32(*_u8(a,uint32(c)))
if hN!=0{goto a8
}
hT=hL
hU=hM
a9:b6=hU*9
ee=base.I32_rotl(hT+b6,int32(7))*5
if h==0{eh=ee
ei=b6
goto ao
}
hV=int32(*_u8(a,uint32(h)))
if hV==0{eh=ee
ei=b6
goto ao
}
ef=h+1
hW=hV
hX=ee
hY=b6
ba:eg=(hY+hW&255)*9
hZ=base.I32_rotl(eg+hX,int32(7))*5
h0=int32(*_u8(a,uint32(ef)))
if h0!=0{ef=ef+1
hW=h0
hX=hZ
hY=eg
goto ba
}
eh=hZ
ei=eg
ao:ej=0
h1=ei*9
h2=5
ek=base.I32_rotl(eh+h1,int32(7))*h2
el=ek^h1+base.I32_rotl(ek,int32(14))
em=el^ek+base.I32_rotl(el,int32(26))
h3=em^el+base.I32_rotl(em,h2)
nY=Fn15170(m,a3,c,h,ej,h3^em+base.I32_rotl(h3,int32(24)),b5+12)
a=m.M
nZ= *_i32(a,uint32(b5)+12)
if nZ==ej{W=ej
goto r
}
n0= *_i32(a,uint32(nY)+16)
W=n0
r:m.G0=b5+16
if W==0{a7=j
X=C
goto q
}
n1= *_i32(a,uint32(W))
if n1<=0{a7=j
X=C
goto q
}
h4=l0+468
h5=0
Q=W+40
aD=j
a4=C
bb:h6= *_i32(a,uint32(Q-28))
h7= *_i32(a,uint32(l0)+316)
n2= *_i32(a,uint32(Q-20))
if h7!=n2{goto ap
}
if h6!=0{goto ap
}
n3= *_i32(a,uint32(Q))
b7= *_i32(a,uint32(l0)+36)
b8= *_i32(a,uint32(b7)+64)
if b8!=0{goto bc
}
bd:n5= *_i32(a,uint32(l0)+444)
h8= *_i32(a,uint32(b7)+36)
if b8!=0{goto be
}
en=h4
bf:h9= -1
ia= *_i32(a,uint32(en))
ib=ia+n3
if uint32(ib)<uint32(ia){goto bg
}
eo=ib
bh:ic=eo+20
if uint32(ic)<uint32(eo){goto bi
}
a5=ic
bj: *_i32(a,uint32(en))=a5
id= *_i32(a,uint32(l0)+480)
if id==0{goto s
}
if uint32(a5)<1000001{goto s
}
if a5!= -1{goto bk
}
bl: *_i32(a,uint32(b)+176)=9804892
b9=0
Fn15275(m,l0,1,114,3,b9,b9,b9,b9,8635152,b+176)
a=m.M
n9=m.ExcPending
if n9!=0{goto a
}
s:oa=Fn15261(m,l0,0,Q-16,1)
a=m.M
ob=m.ExcPending
if ob!=0{goto a
}
cd=aD
ce=a4+base.B2i32(0<oa)
aq:it=h5+1
ol= *_i32(a,uint32(W))
if it<ol{h5=it
Q=Q+36
aD=cd
a4=ce
goto bb
}
a7=cd
X=ce
q:iu= *_i32(a,uint32(b)+496)
if 0<w{goto bm
}
iF=iu
bn: *_i32(a,uint32(b)+496)=iF
iG=0
ex=a7+i
if ex<2{D=iG
eG=iG
goto ar
}
x=4
bo:iH=1
if uint32(int32(uint32(x)>>(uint(iH)%32)))<uint32(ex){x=x<<(uint(iH)%32)
goto bo
}
ot= *_i32(a,uint32(l0)+488)
if uint32(x)<=uint32(ot){goto bp
}
ov= *_i32(a,uint32(l0)+492)
iI=x<<2
ow= *(*int32)(unsafe.Add(a,_consts[14]))
ey=m.T0[ow].(func(*base.Module,int32,int32)int32)(m,ov,iI)
a=m.M
ox=m.ExcPending
if ox!=0{goto a
}
if ey==0{goto bq
}
*_i32(a,uint32(l0)+488)=x
*_i32(a,uint32(l0)+492)=ey
ez=iI
iJ=ey
br:if ez!=0{goto bs
}
bt:iK=0
if i<=iK{D=x
eG=iK
goto ar
}
iL=0
eA=iL
cl=iL
ac=j
ad=j
bu:iM=2
eB=p+cl<<(uint(iM)%32)
a9= *_i32(a,uint32(eB)+4)
ae= *_i32(a,uint32(eB))
oy= *_i32(a,uint32(l0)+340)
oz= *_i32(a,uint32(oy+eA<<(uint(iM)%32)))
eC= *_i32(a,uint32(eB)+8)
switch eC-2147483646{case 0:goto bv
case 1:goto bw
default:}
oB= *_i32(a,uint32(l0)+336)
oC= *_i32(a,uint32(oB+eC<<3+4))
oD= *_i32(a,uint32(l0)+484)
oE= *_i32(a,uint32(oD))
oF= *_i32(a,uint32(oE+eC*20)+8)
af=oC
ba=oF
as:iN= *_i32(a,uint32(l0)+492)
iO=(oz| -2147483648^ba+ba<<5+int32(uint32(ba)>>26)&31| -2147483648)&(x-1)
eD=iN+iO<<2
iP= *_i32(a,uint32(eD))
if 0<=iP{goto bx
}
iY=eD
by: *_i32(a,uint32(iY))=cl
ag=ac
ah=ad
i:iZ=eA+1
if iZ!=i{eA=iZ
cl=cl+5
ac=ag
ad=ah
goto bu
}
D=x
eG=base.B2i32(ag==0)&base.B2i32(1<ah)
ar:bb= *_i32(a,uint32(l0)+348)
if bb==0{A=p
ak=w
bk=j
goto t
}
cp=0
oQ=m.G0
cq=oQ-16
m.G0=cq
if bb==cp{Y=cp
goto u
}
if c==0{Y=cp
goto u
}
oR= *_i32(a,uint32(bb)+4)
if oR==0{Y=cp
goto u
}
i0= *_i32(a,uint32(bb)+16)
i1=base.I32_rotl(i0,int32(15))
i2=i0^15104
i3=int32(*_u8(a,uint32(c)))
if i3!=0{goto bz
}
i9=i1
ja=i2
bA:cr=ja*9
eJ=base.I32_rotl(i9+cr,int32(7))*5
if h==0{eM=eJ
eN=cr
goto at
}
jb=int32(*_u8(a,uint32(h)))
if jb==0{eM=eJ
eN=cr
goto at
}
eK=h+1
jc=jb
jd=eJ
je=cr
bB:eL=(je+jc&255)*9
jf=base.I32_rotl(eL+jd,int32(7))*5
jg=int32(*_u8(a,uint32(eK)))
if jg!=0{eK=eK+1
jc=jg
jd=jf
je=eL
goto bB
}
eM=jf
eN=eL
at:eO=0
jh=eN*9
ji=5
eP=base.I32_rotl(eM+jh,int32(7))*ji
eQ=eP^jh+base.I32_rotl(eP,int32(14))
eR=eQ^eP+base.I32_rotl(eQ,int32(26))
jj=eR^eQ+base.I32_rotl(eR,ji)
oS=Fn15170(m,bb,c,h,eO,jj^eR+base.I32_rotl(jj,int32(24)),cq+12)
a=m.M
oT= *_i32(a,uint32(cq)+12)
if oT==eO{Y=eO
goto u
}
oU= *_i32(a,uint32(oS)+16)
Y=oU
u:m.G0=cq+16
if Y==0{A=p
ak=w
bk=j
goto t
}
oV= *_i32(a,uint32(Y))
if oV<=0{A=p
ak=w
bk=j
goto t
}
ai=p
aj=w
eS=0
aF=U
bc=j
bC:Z=Y+8+eS*36
R= *_i32(a,uint32(Z)+12)
jk= *_i32(a,uint32(l0)+316)
S= *_i32(a,uint32(Z)+4)
if base.B2i32(R==jk)&base.B2i32(S==0)!=0{bh=ai
bi=aj
cD=aF
bj=bc
goto v
}
if jk==S{bh=ai
bi=aj
cD=aF
bj=bc
goto v
}
jl= -649879474
jm=2147483647
if S==0{goto bD
}
oW= *_i32(a,uint32(l0)+312)
if oW==S{goto bE
}
cs= *_i32(a,uint32(l0)+484)
bd= *_i32(a,uint32(cs)+4)
if bd==0{goto K
}
jn= *_i32(a,uint32(cs)+12)
jo= *_i32(a,uint32(Z))
jp=jo&(bd-1)
ct=jn+jp<<3
jq=jp
bF:jr= *_i32(a,uint32(ct))
if jr==0{goto K
}
be= *_i32(a,uint32(ct)+4)
if be==2147483647{goto au
}
if jr!=jo{goto au
}
oY= *_i32(a,uint32(l0)+336)
js=oY+be<<3
oZ= *_i32(a,uint32(js))
if oZ==S{goto bG
}
au:cu=jq+1
o0=base.B2i32(cu==bd)
if cu==bd{goto bH
}
jt=cu
bI:if cu==bd{goto bJ
}
ju=ct+8
bK:ct=ju
jq=jt
goto bF
d:goto a7
aX:lh=int32(*_u8(a,uint32(cU)+1))
if lh!=62{goto I
}
p=e
w=q
i=t
C=f
U=g
V=y
goto d
aY: *_i32(a,uint32(b)+208)=9761232
bt=0
Fn15275(m,l0,1,68,3,bt,bt,bt,bt,8635152,b+208)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
*_i64(a,uint32(b)+504)=cQ
p=e
w=q
i=t
C=f
U=g
V=y
goto d
aZ:if an==0{goto f
}
if c==0{goto f
}
fy= *_i32(a,uint32(an)+4)
if fy==0{goto f
}
fz= *_i32(a,uint32(an)+16)
cV=base.I32_rotl(fz,int32(15))
cW=fz^15104
if h!=0{goto bL
}
cZ=cV
c0=cW
bM:fJ=int32(*_u8(a,uint32(c)))
if fJ!=0{goto bN
}
fP=cZ
fQ=c0
bO:bu=fQ*9
c3=base.I32_rotl(fP+bu,int32(7))*5
if I!=0{goto bP
}
bv=c3
bw=bu
bQ:if d==0{c8=bv
c9=bw
goto av
}
f0=int32(*_u8(a,uint32(d)))
if f0==0{c8=bv
c9=bw
goto av
}
f1=f0
f2=bv
c6=d+1
f3=bw
bR:c7=(f3+f1&255)*9
f4=base.I32_rotl(c7+f2,int32(7))*5
f5=int32(*_u8(a,uint32(c6)))
if f5!=0{f1=f5
f2=f4
c6=c6+1
f3=c7
goto bR
}
c8=f4
c9=c7
av:lp= *_i32(a,uint32(an))
f6=c9*9
f7=5
da=base.I32_rotl(c8+f6,int32(7))*f7
db=da^f6+base.I32_rotl(da,int32(14))
dc=da^db+base.I32_rotl(db,int32(26))
f8=dc^db+base.I32_rotl(dc,f7)
f9=f8^dc+base.I32_rotl(f8,int32(24))
dd=fy-1
ga=f9&dd
gb=lp+ga*20
gc= *_i32(a,uint32(gb))
if gc==0{goto f
}
de=0
ao=gb
gd=gc
bS:if gd!=f9|-2147483648{goto w
}
aK= *_i32(a,uint32(ao)+4)
aL=0
if h==aL{goto bT
}
if c==0{ap=aL
goto j
}
if aK==0{ap=aL
goto j
}
lr=int32(*_u8(a,uint32(h)))
gf=lr
aM=aK
di=h+1
bU:gg=gf&255
ls=int32(*_u8(a,uint32(aM)))
if gg!=ls{ap=aL
goto j
}
if gg!=0{goto bV
}
bW:lt=int32(*_u8(a,uint32(aM+1)))
if lt!=58{ap=aL
goto j
}
bx=0
bX:gj=int32(*_u8(a,uint32(c+bx)))
lu=int32(*_u8(a,uint32(bx+aM+2)))
if gj!=lu{goto bY
}
gk=1
if gj!=0{bx=bx+gk
goto bX
}
ap=gk
j:aq=ap
k:if aq==0{goto w
}
aN= *_i32(a,uint32(ao)+8)
aO=0
if I==aO{goto bZ
}
if d==0{ar=aO
goto l
}
if aN==0{ar=aO
goto l
}
lw=int32(*_u8(a,uint32(I)))
gm=lw
aP=aN
dm=I+1
b0:gn=gm&255
lx=int32(*_u8(a,uint32(aP)))
if gn!=lx{ar=aO
goto l
}
if gn!=0{goto b1
}
b2:ly=int32(*_u8(a,uint32(aP+1)))
if ly!=58{ar=aO
goto l
}
by=0
b3:gr=int32(*_u8(a,uint32(d+by)))
lz=int32(*_u8(a,uint32(by+aP+2)))
if gr!=lz{goto b4
}
gs=1
if gr!=0{by=by+gs
goto b3
}
ar=gs
l:as=ar
m:if as==0{goto w
}
lA= *_i32(a,uint32(ao)+12)
if 0==lA{goto b5
}
gt=0
b6:if gt==0{goto w
}
lB= *_i32(a,uint32(ao)+16)
gw=lB
b7:dp=gw
goto a0
f:gw=0
goto b7
bL:fA=int32(*_u8(a,uint32(h)))
if fA!=0{goto b8
}
fG=cV
fH=cW
b9:fI=fH*9+522
cZ=base.I32_rotl(fI+fG,int32(7))*5
c0=fI
goto bM
b8:fB=fA
fC=cV
cX=h+1
fD=cW
ca:cY=(fD+fB&255)*9
fE=base.I32_rotl(cY+fC,int32(7))*5
fF=int32(*_u8(a,uint32(cX)))
if fF!=0{fB=fF
fC=fE
cX=cX+1
fD=cY
goto ca
}
fG=fE
fH=cY
goto b9
bN:fK=fJ
fL=cZ
c1=c+1
fM=c0
cb:c2=(fM+fK&255)*9
fN=base.I32_rotl(c2+fL,int32(7))*5
fO=int32(*_u8(a,uint32(c1)))
if fO!=0{fK=fO
fL=fN
c1=c1+1
fM=c2
goto cb
}
fP=fN
fQ=c2
goto bO
bP:fR=int32(*_u8(a,uint32(I)))
if fR!=0{goto cc
}
fX=c3
fY=bu
cd:fZ=fY*9+522
bv=base.I32_rotl(fZ+fX,int32(7))*5
bw=fZ
goto bQ
cc:fS=fR
fT=c3
c4=I+1
fU=bu
ce:c5=(fU+fS&255)*9
fV=base.I32_rotl(c5+fT,int32(7))*5
fW=int32(*_u8(a,uint32(c4)))
if fW!=0{fS=fW
fT=fV
c4=c4+1
fU=c5
goto ce
}
fX=fV
fY=c5
goto cd
w:gu=de+(ga+1)
if gu&dd!=0{goto cf
}
lC= *_i32(a,uint32(an))
dn=lC
cg:do= *_i32(a,uint32(dn))
if do==0{goto f
}
gv=de+1
if uint32(gv)<=uint32((gu-do)&dd){de=gv
ao=dn
gd=do
goto bS
}
goto f
bT:if c==aK{goto ch
}
if c==0{goto ci
}
if aK==0{goto cj
}
df=c
dg=aK
ck:ge=int32(*_u8(a,uint32(df)))
lq=int32(*_u8(a,uint32(dg)))
if ge==lq{goto cl
}
aq=0
goto k
ch:aq=1
goto k
ci:aq=0
goto k
cj:aq=0
goto k
cl:dh=1
if ge!=0{df=df+dh
dg=dg+dh
goto ck
}
ap=dh
goto j
bV:gh=1
gi=int32(*_u8(a,uint32(di)))
if gi!=0{gf=gi
aM=aM+gh
di=di+gh
goto bU
}
goto bW
bY:aq=0
goto k
bZ:if d==aN{goto cm
}
if d==0{goto cn
}
if aN==0{goto co
}
dj=d
dk=aN
cp:gl=int32(*_u8(a,uint32(dj)))
lv=int32(*_u8(a,uint32(dk)))
if gl==lv{goto cq
}
as=0
goto m
cm:as=1
goto m
cn:as=0
goto m
co:as=0
goto m
cq:dl=1
if gl!=0{dj=dj+dl
dk=dk+dl
goto cp
}
ar=dl
goto l
b1:gp=1
gq=int32(*_u8(a,uint32(dm)))
if gq!=0{gm=gq
aP=aP+gp
dm=dm+gp
goto b0
}
goto b2
b4:as=0
goto m
b5:gt=1
goto b6
cf:dn=ao+20
goto cg
J:nS= *_i32(a,uint32(u)+32)
*_i32(a,uint32(u)+32)=nS+1
goto a4
cr: *_i32(a,uint32(u)+16)=bA
if bz<5{bC=u
goto L
}
lE=int32(*_u8(a,uint32(u)+52))
if lE&64!=0{bC=u
goto L
}
lF= *_i32(a,uint32(u)+20)
if 249<lF-dq{bC=u
goto L
}
lG=Fn15280(m,l0)
a=m.M
lH=m.ExcPending
if lH!=0{goto a
}
lI= *_i32(a,uint32(l0)+36)
bC=lI
L:lJ= *_i32(a,uint32(bC)+16)
lK=int32(*_u8(a,uint32(lJ)))
if lK!=61{goto cs
}
Fn15283(m,l0)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
gA=0
ct:E= *_i32(a,uint32(l0)+36)
gB= *_i32(a,uint32(E)+16)
bE=gA
dr=gB
bF=gB
cu:bG=int32(*_u8(a,uint32(bF)))
if bG==32{goto M
}
if 2<=uint32((bG-9)&255){goto cv
}
if bG!=10{goto M
}
gC=1
*_i32(a,uint32(E)+32)=gC
lN= *_i32(a,uint32(E)+28)
*_i32(a,uint32(E)+28)=lN+gC
cw:g5=bE+1
if g5<bE{goto cx
}
dN=g5
cy:g6=1
dO=bF+g6
mt=int32(*_u8(a,uint32(dO)))
if mt!=0{bE=dN
dr=dr+g6
bF=dO
goto cu
}
*_i32(a,uint32(E)+16)=dO
mu=Fn15280(m,l0)
a=m.M
mv=m.ExcPending
if mv!=0{goto a
}
gA=dN
goto ct
a3:if bB!=13{goto cr
}
goto J
n: *_i64(a,uint32(b)+504)=cQ
if r==0{J=e
K=q
L=t
N=f
O=g
P=y
goto N
}
dP= *_i32(a,uint32(b)+500)
g7= *_i32(a,uint32(b)+492)
if g7<0{goto cz
}
aY=g7
cA:hb= *_i32(a,uint32(l0)+316)
if hb!=d{goto aw
}
if dP!=0{goto aw
}
mw= *_i32(a,uint32(l0)+296)
Fn15104(m,b+480,mw,r,aY)
a=m.M
mx=m.ExcPending
if mx!=0{goto a
}
kR= *_i64(a,uint32(b)+480)
*_i64(a,uint32(b)+520)=kR
kS=int64(uint64(kR)>>32)
if kS==0{goto cB
}
G=base.I32_wrap_i64(kS)
mz=int32(*_u8(a,uint32(G)))
if mz==0{goto O
}
mA=Fn15448(m,G,b+480)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
if mA<0{goto cC
}
dR= *_i32(a,uint32(b)+480)
if dR==0{goto cD
}
mE= *_i32(a,uint32(dR))
if mE!=0{goto cE
}
*_i64(a,uint32(b)+292)=0
*_i32(a,uint32(b)+288)=G
dS=0
Fn15275(m,l0,3,100,1,G,dS,dS,dS,9758181,b+288)
a=m.M
mF=m.ExcPending
if mF!=0{goto a
}
mG= *_i32(a,uint32(b)+480)
hc=mG
cF:Fn15450(m,hc)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
cG:mI= *_i32(a,uint32(l0)+320)
if G==mI{goto cH
}
if aY!=29{goto O
}
hd=9437078
if G==hd{goto cI
}
if G==0{goto cJ
}
dT=G
dU=hd
cK:he=int32(*_u8(a,uint32(dT)))
mL=int32(*_u8(a,uint32(dU)))
if he!=mL{goto cL
}
hf=1
if he!=0{dT=dT+hf
dU=dU+hf
goto cK
}
bW=1
P:if bW==0{goto O
}
ax=0
*_i32(a,uint32(l0)+356)=ax
*_i32(a,uint32(b)+264)=ax
*_i64(a,uint32(b)+256)=0
Fn15275(m,l0,3,200,2,ax,ax,ax,ax,9746274,b+256)
a=m.M
mM=m.ExcPending
if mM!=0{goto a
}
k=e
l=f
n=g
b:if F==0{J=k
K=q
L=t
N=l
O=n
P=y
goto N
}
nt= *(*int32)(unsafe.Add(a,_consts[15]))
m.T0[nt].(func(*base.Module,int32))(m,r)
a=m.M
nu=m.ExcPending
if nu!=0{goto a
}
J=k
K=q
L=t
N=l
O=n
P=y
N:a1= *_i32(a,uint32(l0)+36)
nv=int32(*_u8(a,uint32(a1)+52))
if nv&64!=0{b2=a1
goto ax
}
nw= *_i32(a,uint32(a1)+20)
nx= *_i32(a,uint32(a1)+16)
if 249<nw-nx{b2=a1
goto ax
}
ny=Fn15280(m,l0)
a=m.M
nz=m.ExcPending
if nz!=0{goto a
}
nA= *_i32(a,uint32(l0)+36)
b2=nA
ax:d2= *_i32(a,uint32(b2)+16)
hz=int32(*_u8(a,uint32(d2)))
switch hz-47{case 0:goto cM
default:case 15:p=J
w=K
i=L
C=N
U=O
V=P
goto d
}
cN:hA=hz
v=b2
d3=d2
hB=0
cO:d4=hA
d5=d3
a2=hB
d6=d3
cP:d7=d4&255
if d7==32{goto Q
}
if 2<=uint32((d4-9)&255){goto cQ
}
if d7!=10{goto Q
}
hC=1
*_i32(a,uint32(v)+32)=hC
nC= *_i32(a,uint32(v)+28)
*_i32(a,uint32(v)+28)=nC+hC
cR:hD=a2+1
if hD<a2{goto cS
}
d8=hD
cT:hE=1
d9=d5+hE
hF=int32(*_u8(a,uint32(d9)))
if hF!=0{d4=hF
d5=d9
a2=d8
d6=d6+hE
goto cP
}
*_i32(a,uint32(v)+16)=d9
nP=Fn15280(m,l0)
a=m.M
nQ=m.ExcPending
if nQ!=0{goto a
}
hG= *_i32(a,uint32(l0)+36)
hH= *_i32(a,uint32(hG)+16)
nR=int32(*_u8(a,uint32(hH)))
hA=nR
v=hG
d3=hH
hB=d8
goto cO
cs: *_i32(a,uint32(b)+464)=d
bD=0
Fn15275(m,l0,1,41,3,d,bD,bD,bD,9737983,b+464)
a=m.M
lL=m.ExcPending
if lL!=0{goto a
}
r=bD
F=aJ
goto n
M:ms= *_i32(a,uint32(E)+32)
*_i32(a,uint32(E)+32)=ms+1
goto cw
cU: *_i32(a,uint32(E)+16)=bF
if bE<5{goto R
}
lO=int32(*_u8(a,uint32(E)+52))
if lO&64!=0{goto R
}
lP= *_i32(a,uint32(E)+20)
if 249<lP-dr{goto R
}
lQ=Fn15280(m,l0)
a=m.M
lR=m.ExcPending
if lR!=0{goto a
}
R:ds=0
*_i32(a,uint32(b)+480)=ds
gD= *_i32(a,uint32(l0)+316)
aQ=Fn15214(m,l0,b+492,b+480,dp,base.B2i32(I==ds)&base.B2i32(gD==d)|base.B2i32(gD==I))
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
if aQ==0{r=ds
F=aJ
goto n
}
gE= *_i32(a,uint32(b)+480)
lT= *_i32(a,uint32(l0)+104)
if lT==0{goto x
}
lU= *_i32(a,uint32(l0)+28)
if lU!=1{goto x
}
if dp&1048576==0{goto x
}
if gE&2==0{goto x
}
dt=0
*_i32(a,uint32(l0)+100)=dt
*_i32(a,uint32(b)+452)=c
*_i32(a,uint32(b)+448)=d
Fn15275(m,l0,4,530,2,d,c,dt,dt,9745103,b+448)
a=m.M
lV=m.ExcPending
if lV!=0{goto a
}
x:gF=gE&1
lW= *_i32(a,uint32(l0)+312)
if I!=lW{goto ay
}
du=0
lX= *_i32(a,uint32(l0)+268)
if lX==du{aX=du
goto S
}
gG=8859716
if d==gG{goto cV
}
if d==0{goto cW
}
dv=d
dw=gG
cX:gH=int32(*_u8(a,uint32(dv)))
lY=int32(*_u8(a,uint32(dw)))
if gH!=lY{goto cY
}
gI=1
if gH!=0{dv=dv+gI
dw=dw+gI
goto cX
}
bH=1
T:if bH==0{aX=du
goto S
}
lZ= *_i32(a,uint32(b)+492)
o=Fn15577(m,aQ,lZ)
a=m.M
l4=m.ExcPending
if l4!=0{goto a
}
if o==0{goto az
}
if o==0{goto c
}
gJ=int32(*_u8(a,uint32(o)))
switch gJ-73{case 0:goto cZ
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto o
case 15:goto c0
default:}
switch gJ-105{case 0:goto c1
default:case 15:goto c2
}
o:dy=0
c3:aR=dy+1
bI=int32(*_u8(a,uint32(o+dy)))
if uint32((bI&223-65)&255)<26{dy=aR
goto c3
}
dz=aR-1
if 4<=dz{goto c4
}
if dz<2{goto c
}
aS=1
if bI==0{av=aS
goto g
}
if bI!=45{goto c
}
bJ=o+aR
dA=int32(*_u8(a,uint32(bJ)))
if uint32((dA-48)&255)<10{goto c5
}
if uint32((dA&223-65)&255)<=25{goto c6
}
T=bJ
at=dA
c7:gN=T-o
gO=gN-aR
switch gO-2{case 0:bM=T
aV=at
goto U
default:case 2:aU=T
dD=at
goto c8
}
if uint32(gO-5)<4{aW=at
goto V
}
if gN-3!=aR{goto c
}
if at==0{av=aS
goto g
}
if at!=45{goto c
}
l9=int32(*_u8(a,uint32(T)+1))
if uint32((l9-48)&255)<10{goto c9
}
dC=0
da:gP=1
aT=dC+gP
bK=int32(*_u8(a,uint32(dC+T+gP)))
if uint32((bK&223-65)&255)<26{dC=aT
goto da
}
gQ=T+aT
if aT==3{bM=gQ
aV=bK
goto U
}
if uint32(aT-6)<4{aW=bK
goto V
}
if aT!=5{goto c
}
aU=gQ
dD=bK
c8:if dD==0{av=aS
goto g
}
if dD!=45{goto c
}
ma=int32(*_u8(a,uint32(aU)+1))
if uint32((ma-48)&255)<10{goto db
}
dE=0
dc:gR=1
bL=dE+gR
dF=int32(*_u8(a,uint32(dE+aU+gR)))
if uint32((dF&223-65)&255)<26{dE=bL
goto dc
}
if uint32(bL-6)<4{aW=dF
goto V
}
if bL!=3{goto c
}
bM=aU+bL
aV=dF
U:if aV==0{av=aS
goto g
}
if aV!=45{goto c
}
dG=aS
dd:gS=dG+1
gT=int32(*_u8(a,uint32(bM+dG)))
if uint32((gT&223-65)&255)<26{dG=gS
goto dd
}
if uint32(gS-11)<4294967292{av=0
goto g
}
aW=gT
V:bN=base.B2i32(aW==0)|base.B2i32(aW==45)
W:if bN!=0{aX=o
goto S
}
bO=0
*_i32(a,uint32(b)+436)=bO
*_i32(a,uint32(b)+432)=o
gU=1
Fn15275(m,l0,gU,98,gU,o,bO,bO,bO,9741585,b+432)
a=m.M
me=m.ExcPending
if me!=0{goto a
}
aX=o
S:gV=8995086
if d==gV{goto de
}
if d==0{goto df
}
dH=d
dI=gV
dg:gW=int32(*_u8(a,uint32(dH)))
mf=int32(*_u8(a,uint32(dI)))
if gW!=mf{goto dh
}
gX=1
if gW!=0{dH=dH+gX
dI=dI+gX
goto dg
}
bP=1
X:if bP!=0{goto di
}
if aX==0{goto ay
}
bT=aX
Y:mn= *(*int32)(unsafe.Add(a,_consts[15]))
m.T0[mn].(func(*base.Module,int32))(m,bT)
a=m.M
mo=m.ExcPending
if mo!=0{goto a
}
ay:r=aQ
F=gF
goto n
cv:if bG!=13{goto cU
}
goto M
az:Fn15273(m,l0)
a=m.M
mp=m.ExcPending
if mp!=0{goto a
}
bU=0
if gF==bU{r=bU
F=bU
goto n
}
mq= *(*int32)(unsafe.Add(a,_consts[15]))
m.T0[mq].(func(*base.Module,int32))(m,aQ)
a=m.M
mr=m.ExcPending
if mr!=0{goto a
}
r=bU
F=1
goto n
cV:bH=1
goto T
cW:bH=0
goto T
cY:bH=0
goto T
g:bN=av
goto W
c:av=0
goto g
y:dx=o+2
dj:gK=int32(*_u8(a,uint32(dx)))
if uint32((gK&223-65)&255)<26{dx=dx+1
goto dj
}
bN=base.B2i32(gK==0)
goto W
c1:l8=int32(*_u8(a,uint32(o)+1))
if l8!=45{goto o
}
goto y
c0:l7=int32(*_u8(a,uint32(o)+1))
if l7==45{goto y
}
goto o
c2:l6=int32(*_u8(a,uint32(o)+1))
if l6!=45{goto o
}
goto y
cZ:l5=int32(*_u8(a,uint32(o)+1))
if l5!=45{goto o
}
goto y
c4:bN=base.B2i32(bI==0)&base.B2i32(uint32(dz)<9)
goto W
Z:mb=int32(*_u8(a,uint32(au)+1))
if 9<uint32((mb-48)&255){goto c
}
mc=int32(*_u8(a,uint32(au)+2))
if 9<uint32((mc-48)&255){goto c
}
md=int32(*_u8(a,uint32(au)+3))
bM=au+3
aV=md
goto U
c5:au=bJ
goto Z
c6:gL=bJ
dk:dB=gL+1
gM=int32(*_u8(a,uint32(dB)))
if uint32((gM&223-65)&255)<26{gL=dB
goto dk
}
T=dB
at=gM
goto c7
c9:au=T+1
goto Z
db:au=aU+1
goto Z
dl:bS=0
*_i32(a,uint32(b)+420)=bS
*_i32(a,uint32(b)+416)=z
g4=1
Fn15275(m,l0,g4,102,g4,z,bS,bS,bS,9765783,b+416)
a=m.M
mm=m.ExcPending
if mm!=0{goto a
}
bT=z
goto Y
de:bP=1
goto X
df:bP=0
goto X
dh:bP=0
goto X
di:mg= *_i32(a,uint32(b)+492)
z=Fn15577(m,aQ,mg)
a=m.M
mh=m.ExcPending
if mh!=0{goto a
}
if z==0{goto az
}
gY=8497425
if z==gY{goto dm
}
if z==0{goto dn
}
dJ=z
dK=gY
do:gZ=int32(*_u8(a,uint32(dJ)))
mi=int32(*_u8(a,uint32(dK)))
if gZ!=mi{goto dp
}
g0=1
if gZ!=0{dJ=dJ+g0
dK=dK+g0
goto do
}
bQ=1
aa:if bQ!=0{goto dq
}
g1=8873963
if z==g1{goto dr
}
if z==0{goto ds
}
dL=z
dM=g1
dt:g2=int32(*_u8(a,uint32(dL)))
mk=int32(*_u8(a,uint32(dM)))
if g2!=mk{goto du
}
g3=1
if g2!=0{dL=dL+g3
dM=dM+g3
goto dt
}
bR=1
ab:if bR==0{goto dl
}
ml= *_i32(a,uint32(l0)+232)
*_i32(a,uint32(ml))=1
bT=z
goto Y
dm:bQ=1
goto aa
dn:bQ=0
goto aa
dp:bQ=0
goto aa
dq:mj= *_i32(a,uint32(l0)+232)
*_i32(a,uint32(mj))=0
bT=z
goto Y
dr:bR=1
goto ab
ds:bR=0
goto ab
du:bR=0
goto ab
cx:dN=2147483647
goto cy
cz:if r==0{goto dv
}
g8=Fn37997(m,r)
a=m.M
g9=0
if g9<g8{goto dw
}
ha=g9
dx:dQ=ha
dy: *_i32(a,uint32(b)+492)=dQ
aY=dQ
goto cA
dv:dQ=0
goto dy
dw:ha=g8
goto dx
aw:if dP==hb{goto dz
}
hl=q+5
if e==0{goto aA
}
if g<hl{goto aA
}
nc= *_i32(a,uint32(l0)+340)
ht=nc
aZ=e
hu=g
dA:hv=2
a0=aZ+q<<(uint(hv)%32)
*_i32(a,uint32(a0))=d
*_i32(a,uint32(ht+t<<(uint(hv)%32)))=base.I32_wrap_i64(cQ)&2147483647|F<<31
*_i32(a,uint32(a0+4))=dP
nl= *_i32(a,uint32(b)+496)
*_i32(a,uint32(a0+8))=nl
hw=q+3
if F!=0{goto dB
}
hx= *_i32(a,uint32(l0)+36)
nn= *_i32(a,uint32(hx)+12)
*_i32(a,uint32(aZ+hw<<2))=r-nn
no= *_i32(a,uint32(b)+492)
np= *_i32(a,uint32(hx)+12)
*_i32(a,uint32(a0+16))=r+no-np
hy=y
dC:J=aZ
K=hl
L=t+1
N=f
O=hu
P=hy
goto N
cB:Fn15273(m,l0)
a=m.M
my=m.ExcPending
if my!=0{goto a
}
k=e
l=f
n=g
goto b
O:hg=0
mN=Fn15261(m,l0,hg,b+520,hg)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
k=e
l=f+base.B2i32(0<mN)
n=g
goto b
cC:Fn15273(m,l0)
a=m.M
mC=m.ExcPending
if mC!=0{goto a
}
k=e
l=f
n=g
goto b
cD:bV=0
*_i32(a,uint32(l0)+356)=bV
*_i64(a,uint32(b)+276)=0
*_i32(a,uint32(b)+272)=G
Fn15275(m,l0,3,99,2,G,bV,bV,bV,9776411,b+272)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
goto cG
cE:hc=dR
goto cF
cH:mJ= *_i32(a,uint32(l0)+312)
if mJ==d{k=e
l=f
n=g
goto b
}
aw=0
*_i32(a,uint32(l0)+356)=aw
*_i32(a,uint32(b)+248)=aw
*_i64(a,uint32(b)+240)=0
Fn15275(m,l0,3,200,2,aw,aw,aw,aw,9762911,b+240)
a=m.M
mK=m.ExcPending
if mK!=0{goto a
}
k=e
l=f
n=g
goto b
cI:bW=1
goto P
cJ:bW=0
goto P
cL:bW=0
goto P
dz:mP= *_i32(a,uint32(l0)+296)
Fn15104(m,b+480,mP,r,aY)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
kT= *_i64(a,uint32(b)+480)
*_i64(a,uint32(b)+520)=kT
kU=int64(uint64(kT)>>32)
if kU==0{goto dD
}
B=base.I32_wrap_i64(kU)
hh= *_i32(a,uint32(l0)+320)
mS= *_i32(a,uint32(l0)+312)
if d==mS{goto dE
}
if B==hh{goto dF
}
mV= *_i32(a,uint32(l0)+316)
if d==mV{goto dG
}
if aY!=29{goto aB
}
hi=9437078
if B==hi{goto dH
}
if B==0{goto dI
}
dV=B
dW=hi
dJ:hj=int32(*_u8(a,uint32(dV)))
mX=int32(*_u8(a,uint32(dW)))
if hj!=mX{goto dK
}
hk=1
if hj!=0{dV=dV+hk
dW=dW+hk
goto dJ
}
bX=1
ac:if bX==0{goto aB
}
aB=0
*_i32(a,uint32(l0)+356)=aB
*_i32(a,uint32(b)+408)=aB
*_i64(a,uint32(b)+400)=0
Fn15275(m,l0,3,200,2,aB,aB,aB,aB,9746274,b+400)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
k=e
l=f
n=g
goto b
dD:Fn15273(m,l0)
a=m.M
mR=m.ExcPending
if mR!=0{goto a
}
k=e
l=f
n=g
goto b
dE:if B==hh{k=e
l=f
n=g
goto b
}
ay=0
*_i32(a,uint32(l0)+356)=ay
*_i32(a,uint32(b)+312)=ay
*_i64(a,uint32(b)+304)=0
Fn15275(m,l0,3,200,2,ay,ay,ay,ay,9776315,b+304)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
k=e
l=f
n=g
goto b
dF:az=0
*_i32(a,uint32(l0)+356)=az
*_i32(a,uint32(b)+328)=az
*_i64(a,uint32(b)+320)=0
Fn15275(m,l0,3,200,2,az,az,az,az,9723402,b+320)
a=m.M
mU=m.ExcPending
if mU!=0{goto a
}
k=e
l=f
n=g
goto b
dG:aA=0
*_i32(a,uint32(l0)+356)=aA
*_i32(a,uint32(b)+344)=aA
*_i64(a,uint32(b)+336)=0
Fn15275(m,l0,3,200,2,aA,aA,aA,aA,9746227,b+336)
a=m.M
mW=m.ExcPending
if mW!=0{goto a
}
k=e
l=f
n=g
goto b
aB:mZ=int32(*_u8(a,uint32(B)))
if mZ==0{goto dL
}
m1=Fn15448(m,B,b+480)
a=m.M
m2=m.ExcPending
if m2!=0{goto a
}
if m1<0{goto dM
}
bZ= *_i32(a,uint32(b)+480)
if bZ==0{goto dN
}
m5= *_i32(a,uint32(l0)+268)
if m5==0{dY=bZ
goto aC
}
m6= *_i32(a,uint32(bZ))
if m6!=0{dY=bZ
goto aC
}
dX=0
*_i32(a,uint32(b)+392)=dX
*_i32(a,uint32(b)+388)=B
*_i32(a,uint32(b)+384)=d
Fn15275(m,l0,3,100,1,d,B,dX,dX,9758212,b+384)
a=m.M
m7=m.ExcPending
if m7!=0{goto a
}
m8= *_i32(a,uint32(b)+480)
dY=m8
aC:Fn15450(m,dY)
a=m.M
m9=m.ExcPending
if m9!=0{goto a
}
dO:na=Fn15261(m,l0,b+504,b+520,0)
a=m.M
nb=m.ExcPending
if nb!=0{goto a
}
k=e
l=f+base.B2i32(0<na)
n=g
goto b
dH:bX=1
goto ac
dI:bX=0
goto ac
dK:bX=0
goto ac
dL:bY=0
*_i32(a,uint32(l0)+356)=bY
*_i64(a,uint32(b)+356)=0
*_i32(a,uint32(b)+352)=d
Fn15275(m,l0,3,200,2,d,bY,bY,bY,9764544,b+352)
a=m.M
m0=m.ExcPending
if m0!=0{goto a
}
k=e
l=f
n=g
goto b
dM:Fn15273(m,l0)
a=m.M
m3=m.ExcPending
if m3!=0{goto a
}
k=e
l=f
n=g
goto b
dN:b0=0
*_i32(a,uint32(l0)+356)=b0
*_i32(a,uint32(b)+376)=b0
*_i32(a,uint32(b)+372)=B
*_i32(a,uint32(b)+368)=d
Fn15275(m,l0,3,99,2,d,B,b0,b0,9776443,b+368)
a=m.M
m4=m.ExcPending
if m4!=0{goto a
}
goto dO
aD:nr= *_i32(a,uint32(l0)+300)
ns= *_i32(a,uint32(l0)+304)
k=nr
l=f
n=ns
goto b
dP:Fn15278(m,l0,114,9074905)
a=m.M
nq=m.ExcPending
if nq!=0{goto a
}
goto aD
aA:dZ= *_i32(a,uint32(l0)+304)
hm=5
d0=base.I32_div_s(dZ,hm)
if hm<=dZ{goto dQ
}
b1=10
dR:nd= *_i32(a,uint32(l0)+300)
ne= *(*int32)(unsafe.Add(a,_consts[14]))
hr=m.T0[ne].(func(*base.Module,int32,int32)int32)(m,nd,b1*20)
a=m.M
nf=m.ExcPending
if nf!=0{goto a
}
if hr!=0{goto dS
}
dT:Fn15273(m,l0)
a=m.M
nj=m.ExcPending
if nj!=0{goto a
}
goto aD
dQ:if 447392429<uint32(dZ){goto dP
}
hn=100000000
ho=1
hp=int32(uint32(d0+ho)>>(uint(ho)%32))
if uint32(hn-hp)<uint32(d0){goto dU
}
hq=hp+d0
dV:b1=hq
goto dR
dU:hq=hn
goto dV
dW: *_i32(a,uint32(l0)+340)=d1
hs=b1*5
*_i32(a,uint32(l0)+304)=hs
nk= *_i32(a,uint32(l0)+300)
ht=d1
aZ=nk
hu=hs
goto dA
dS: *_i32(a,uint32(l0)+300)=hr
ng= *_i32(a,uint32(l0)+340)
nh= *(*int32)(unsafe.Add(a,_consts[14]))
d1=m.T0[nh].(func(*base.Module,int32,int32)int32)(m,ng,b1<<2)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
if d1!=0{goto dW
}
goto dT
dB:nm= *_i32(a,uint32(b)+492)
*_i32(a,uint32(a0+16))=r+nm
*_i32(a,uint32(aZ+hw<<2))=r
hy=1
goto dC
cM:nB=int32(*_u8(a,uint32(d2)+1))
if nB==62{p=J
w=K
i=L
C=N
U=O
V=P
goto d
}
goto cN
Q:nO= *_i32(a,uint32(v)+32)
*_i32(a,uint32(v)+32)=nO+1
goto cR
dX: *_i32(a,uint32(v)+16)=d5
if 5<=a2{goto dY
}
if a2!=0{aC=v
goto z
}
*_i32(a,uint32(b)+224)=9742526
b3=0
Fn15275(m,l0,1,65,3,b3,b3,b3,b3,8635152,b+224)
a=m.M
nI=m.ExcPending
if nI!=0{goto a
}
p=J
w=K
i=L
C=N
U=O
V=P
goto d
cQ:if d7!=13{goto dX
}
goto Q
z:nJ=int32(*_u8(a,uint32(aC)+52))
if nJ&64!=0{aJ=F
e=J
q=K
t=L
f=N
g=O
y=P
goto H
}
nK= *_i32(a,uint32(aC)+20)
nL= *_i32(a,uint32(aC)+16)
if 249<nK-nL{aJ=F
e=J
q=K
t=L
f=N
g=O
y=P
goto H
}
nM=Fn15280(m,l0)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
aJ=F
e=J
q=K
t=L
f=N
g=O
y=P
goto H
dY:nD=int32(*_u8(a,uint32(v)+52))
if nD&64!=0{aC=v
goto z
}
nE= *_i32(a,uint32(v)+20)
if 249<nE-d6{aC=v
goto z
}
nF=Fn15280(m,l0)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
nH= *_i32(a,uint32(l0)+36)
aC=nH
goto z
cS:d8=2147483647
goto cT
a5:ea=2147483647
goto a6
a8:ec=c+1
hO=hN
hP=hL
hQ=hM
dZ:ed=(hQ+hO&255)*9
hR=base.I32_rotl(ed+hP,int32(7))*5
hS=int32(*_u8(a,uint32(ec)))
if hS!=0{ec=ec+1
hO=hS
hP=hR
hQ=ed
goto dZ
}
hT=hR
hU=ed
goto a9
d0:Fn15278(m,l0,114,9074905)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
a7=aD
X=a4
goto q
ap:if h6==h7{goto d1
}
if 99999999<aD+i{goto d0
}
cd=aD+1
ce=a4
goto aq
bc:n4=int32(*_u8(a,uint32(b8)+72))
if n4&2!=0{goto s
}
goto bd
be:en=b8+76
goto bf
bg:eo=h9
goto bh
bi:a5=h9
goto bj
bk:n6=base.I32_div_u_s(a5,id)
ie= -1
n7= *_i32(a,uint32(b7)+16)
n8= *_i32(a,uint32(b7)+12)
ig=h8+(n7-n8)
if uint32(ig)<uint32(h8){goto d2
}
ep=ig
d3:ih=ep+n5
if uint32(ih)<uint32(ep){goto d4
}
ii=ih
d5:if uint32(n6)<=uint32(ii){goto s
}
goto bl
d2:ep=ie
goto d3
d4:ii=ie
goto d5
d1:oc= *_i32(a,uint32(Q))
ca= *_i32(a,uint32(l0)+36)
cb= *_i32(a,uint32(ca)+64)
if cb!=0{goto d6
}
d7:oe= *_i32(a,uint32(l0)+444)
ij= *_i32(a,uint32(ca)+36)
if cb!=0{goto d8
}
eq=h4
d9:ik= -1
il= *_i32(a,uint32(eq))
im=il+oc
if uint32(im)<uint32(il){goto ea
}
er=im
eb:in=er+20
if uint32(in)<uint32(er){goto ec
}
a6=in
ed: *_i32(a,uint32(eq))=a6
io= *_i32(a,uint32(l0)+480)
if io==0{goto A
}
if uint32(a6)<1000001{goto A
}
if a6!= -1{goto ee
}
ef: *_i32(a,uint32(b)+192)=9804892
cc=0
Fn15275(m,l0,1,114,3,cc,cc,cc,cc,8635152,b+192)
a=m.M
oi=m.ExcPending
if oi!=0{goto a
}
A:oj=Fn15261(m,l0,Q-24,Q-16,1)
a=m.M
ok=m.ExcPending
if ok!=0{goto a
}
cd=aD
ce=a4+base.B2i32(0<oj)
goto aq
d6:od=int32(*_u8(a,uint32(cb)+72))
if od&2!=0{goto A
}
goto d7
d8:eq=cb+76
goto d9
ea:er=ik
goto eb
ec:a6=ik
goto ed
ee:of=base.I32_div_u_s(a6,io)
ip= -1
og= *_i32(a,uint32(ca)+16)
oh= *_i32(a,uint32(ca)+12)
iq=ij+(og-oh)
if uint32(iq)<uint32(ij){goto eg
}
es=iq
eh:ir=es+oe
if uint32(ir)<uint32(es){goto ei
}
is=ir
ej:if uint32(of)<=uint32(is){goto A
}
goto ef
eg:es=ip
goto eh
ei:is=ip
goto ej
bm:et=0
eu=iu
ek:cf=p+et<<2
aE= *_i32(a,uint32(cf)+4)
if aE!=0{goto el
}
iD=eu
em:ew=2147483647
ck=iD
aE: *_i32(a,uint32(cf)+8)=ew
iE=et+5
if iE<w{et=iE
eu=ck
goto ek
}
iF=ck
goto bn
el:on= *_i32(a,uint32(l0)+312)
if on==aE{goto en
}
iv= *_i32(a,uint32(cf))
*_i32(a,uint32(b)+500)=aE
cg= *_i32(a,uint32(cf)+8)
ev= *_i32(a,uint32(l0)+484)
a8= *_i32(a,uint32(ev)+4)
if a8==0{goto ad
}
iw= *_i32(a,uint32(ev)+12)
ix=(a8-1)&cg
iy=ix
ch=iw+ix<<3
eo:iz= *_i32(a,uint32(ch))
if iz==0{goto ad
}
ci= *_i32(a,uint32(ch)+4)
if ci==2147483647{goto aF
}
if iz!=cg{goto aF
}
oo= *_i32(a,uint32(l0)+336)
op= *_i32(a,uint32(oo+ci<<3))
if op==aE{goto ep
}
aF:cj=iy+1
oq=base.B2i32(cj==a8)
if cj==a8{goto eq
}
iA=cj
er:if cj==a8{goto es
}
iB=ch+8
et:iy=iA
ch=iB
goto eo
en:ew=2147483646
ck=eu
goto aE
ad:iC=0
*_i32(a,uint32(l0)+356)=iC
*_i32(a,uint32(b)+168)=c
*_i32(a,uint32(b)+164)=iv
*_i32(a,uint32(b)+160)=aE
Fn15275(m,l0,3,201,2,aE,iv,c,iC,9766827,b+160)
a=m.M
os=m.ExcPending
if os!=0{goto a
}
iD=cg
goto em
ep:or= *_i32(a,uint32(ev)+24)
if or<=ci{ew=ci
ck=cg
goto aE
}
goto ad
eq:iA=0
goto er
es:iB=iw
goto et
e:if V==0{goto B
}
if i<=0{goto B
}
fn=0
if i!=1{goto eu
}
kM=fn
kN=fn
ev:qn= *_i32(a,uint32(l0)+340)
qo= *_i32(a,uint32(qn+kM<<2))
if 0<=qo{goto B
}
qp= *_i32(a,uint32(ab+kN<<2)+12)
qq= *(*int32)(unsafe.Add(a,_consts[15]))
m.T0[qq].(func(*base.Module,int32))(m,qp)
a=m.M
qr=m.ExcPending
if qr!=0{goto a
}
B: *_i32(a,uint32(l3))=X
cP=al
goto p
aG:qc= *_i32(a,uint32(l0)+300)
al=0
ab=qc
goto e
ew:Fn15278(m,l0,114,9074905)
a=m.M
qb=m.ExcPending
if qb!=0{goto a
}
goto aG
bq:Fn15273(m,l0)
a=m.M
qa=m.ExcPending
if qa!=0{goto a
}
al=c
ab=p
goto e
bp:ou= *_i32(a,uint32(l0)+492)
ez=x<<2
iJ=ou
goto br
bs:base.MemoryFill(m,iJ,int32(255),ez)
goto bt
bv:oA= *_i32(a,uint32(l0)+320)
af=oA
ba= -263905534
goto as
bw:if a9!=0{ag=ac
ah=ad
goto i
}
af=0
ba= -649879474
goto as
bx:oG= *_i32(a,uint32(l0)+300)
iQ=eD
eE=iP
iR=iO
ex:iS=eE<<2
iT=oG+iS
oH= *_i32(a,uint32(iT))
if ae!=oH{goto ae
}
iU= *_i32(a,uint32(iT)+8)
switch iU-2147483646{case 0:goto ey
case 1:goto ez
default:}
oJ= *_i32(a,uint32(l0)+336)
oK= *_i32(a,uint32(oJ+iU<<3+4))
if af==oK{goto af
}
ae:cn=iR+1
oP=base.B2i32(uint32(cn)<uint32(x))
if uint32(cn)<uint32(x){goto eA
}
iW=0
eB:if uint32(cn)<uint32(x){goto eC
}
co=iN
eD:iX= *_i32(a,uint32(co))
if 0<=iX{iQ=co
eE=iX
iR=iW
goto ex
}
iY=co
goto by
af:if eE==2147483647{ag=ac
ah=ad
goto i
}
oL= *_i32(a,uint32(iS+p)+4)
if oL==a9{goto eE
}
cm=0
*_i32(a,uint32(l0)+356)=cm
*_i32(a,uint32(b)+152)=cm
*_i32(a,uint32(b)+148)=af
*_i32(a,uint32(b)+144)=ae
Fn15275(m,l0,3,203,2,ae,af,cm,cm,9766463,b+144)
a=m.M
oO=m.ExcPending
if oO!=0{goto a
}
ag=ac
ah=ad+1
goto i
ez:if af!=0{goto ae
}
goto af
ey:oI= *_i32(a,uint32(l0)+320)
if af!=oI{goto ae
}
goto af
eE:if a9==0{goto eF
}
*_i32(a,uint32(b)+132)=ae
*_i32(a,uint32(b)+128)=a9
iV=0
Fn15275(m,l0,1,42,3,a9,ae,iV,iV,9766365,b+128)
a=m.M
oN=m.ExcPending
if oN!=0{goto a
}
ag=ac+1
ah=ad
goto i
eF: *_i32(a,uint32(b)+112)=ae
eF=0
Fn15275(m,l0,1,42,3,ae,eF,eF,eF,9766422,b+112)
a=m.M
oM=m.ExcPending
if oM!=0{goto a
}
ag=ac+1
ah=ad
goto i
eA:iW=cn
goto eB
eC:co=iQ+4
goto eD
t:if eG==0{goto ag
}
j2=D<<2
if j2!=0{goto eG
}
eH:if i<=0{goto ag
}
j3=0
cE=j3
e3=j3
eI:j4=A+cE<<2
bl= *_i32(a,uint32(j4)+4)
if bl==0{goto C
}
e4= *_i32(a,uint32(j4))
pC= *_i32(a,uint32(l0)+340)
pD= *_i32(a,uint32(pC+e3<<2))
pE= *_i32(a,uint32(l0)+296)
j5= *_i32(a,uint32(pE)+24)
e5=base.I32_rotl(j5,int32(15))
e6=j5^15104
cF=0
eJ:j6=bl+cF
j7=int32(*_u8(a,uint32(j6)))
if j7==0{bm=e5
e8=e6
goto ah
}
cG=(e6+j7)*9
e7=base.I32_rotl(cG+e5,int32(7))*5
if cF== -2{bm=e7
e8=cG
goto ah
}
j8=int32(*_u8(a,uint32(j6+1)))
if j8==0{bm=e7
e8=cG
goto ah
}
j9=(cG+j8)*9
e5=base.I32_rotl(j9+e7,int32(7))*5
e6=j9
cF=cF+2
goto eJ
bz:eH=c+1
i4=i3
i5=i1
i6=i2
eK:eI=(i6+i4&255)*9
i7=base.I32_rotl(eI+i5,int32(7))*5
i8=int32(*_u8(a,uint32(eH)))
if i8!=0{eH=eH+1
i4=i8
i5=i7
i6=eI
goto eK
}
i9=i7
ja=eI
goto bA
eL:A=bh
ak=bi
bk=bj
goto t
v:j1=eS+1
pA= *_i32(a,uint32(Y))
if j1<pA{ai=bh
aj=bi
eS=j1
aF=cD
bc=bj
goto bC
}
goto eL
D:if ex<2{goto ai
}
o6= *_i32(a,uint32(Z)+8)
jv= *_i32(a,uint32(l0)+492)
jw=(o6^aG+aG<<5+int32(uint32(aG)>>26)&31| -2147483648)&(D-1)
eU=jv+jw<<2
jx= *_i32(a,uint32(eU))
if 0<=jx{goto eM
}
jF=eU
eN: *_i32(a,uint32(jF))=aj
ai:pf= *_i32(a,uint32(Z)+32)
cz= *_i32(a,uint32(l0)+36)
cA= *_i32(a,uint32(cz)+64)
if cA!=0{goto eO
}
eP:ph= *_i32(a,uint32(l0)+444)
jG= *_i32(a,uint32(cz)+36)
if cA!=0{goto eQ
}
eW=l0+468
eR:jH= -1
jI= *_i32(a,uint32(eW))
jJ=jI+pf
if uint32(jJ)<uint32(jI){goto eS
}
eX=jJ
eT:jK=eX+20
if uint32(jK)<uint32(eX){goto eU
}
bf=jK
eV: *_i32(a,uint32(eW))=bf
jL= *_i32(a,uint32(l0)+480)
if jL==0{goto E
}
if uint32(bf)<1000001{goto E
}
if bf!= -1{goto eW
}
eX: *_i32(a,uint32(b)+64)=9804892
cB=0
Fn15275(m,l0,1,114,3,cB,cB,cB,cB,8635152,b- -64)
a=m.M
pl=m.ExcPending
if pl!=0{goto a
}
E:jQ=aj+5
if jQ<=aF{goto eY
}
jR=0
eZ:if jR==0{goto e0
}
e1=ai
j0=aF
e1:bg=e1+aj<<2
*_i32(a,uint32(bg))=R
*_i32(a,uint32(bg+8))=cv
*_i32(a,uint32(bg+4))=S
pu= *_i32(a,uint32(Z)+20)
*_i32(a,uint32(bg+12))=pu
pv= *_i32(a,uint32(Z)+24)
*_i32(a,uint32(bg+16))=pv
pw= *_i32(a,uint32(l0)+104)
if pw==0{goto aj
}
px= *_i32(a,uint32(l0)+28)
if px!=1{goto aj
}
py= *_i32(a,uint32(Z)+28)
if py==0{goto aj
}
e2=0
*_i32(a,uint32(l0)+100)=e2
*_i32(a,uint32(b)+52)=c
*_i32(a,uint32(b)+48)=R
Fn15275(m,l0,4,538,2,R,c,e2,e2,9727913,b+48)
a=m.M
pz=m.ExcPending
if pz!=0{goto a
}
aj:bh=e1
bi=jQ
cD=j0
bj=bc+1
goto v
bD:aa=0
cv=jm
aG=jl
goto D
bE:oX= *_i32(a,uint32(l0)+320)
aa=oX
cv=2147483646
aG= -263905534
goto D
e2:o3= *_i32(a,uint32(js+4))
o4= *_i32(a,uint32(cs))
o5= *_i32(a,uint32(o4+be*20)+8)
aa=o3
cv=be
aG=o5
goto D
K:eT=0
*_i32(a,uint32(l0)+356)=eT
*_i32(a,uint32(b)+104)=c
*_i32(a,uint32(b)+100)=R
*_i32(a,uint32(b)+96)=S
Fn15275(m,l0,3,201,2,S,R,c,eT,9766827,b+96)
a=m.M
o2=m.ExcPending
if o2!=0{goto a
}
aa=eT
cv=jm
aG=jl
goto D
bG:o1= *_i32(a,uint32(cs)+24)
if o1<=be{goto e2
}
goto K
bH:jt=0
goto bI
bJ:ju=jn
goto bK
eM:o7= *_i32(a,uint32(l0)+300)
jy=eU
eV=jx
jz=jw
e3:jA=eV<<2
jB=o7+jA
o8= *_i32(a,uint32(jB))
if R!=o8{goto ak
}
jC= *_i32(a,uint32(jB)+8)
switch jC-2147483646{case 0:goto e4
case 1:goto e5
default:}
pa= *_i32(a,uint32(l0)+336)
pb= *_i32(a,uint32(pa+jC<<3+4))
if aa==pb{goto al
}
ak:cx=jz+1
pe=base.B2i32(uint32(cx)<uint32(D))
if uint32(cx)<uint32(D){goto e6
}
jD=0
e7:if uint32(cx)<uint32(D){goto e8
}
cy=jv
e9:jE= *_i32(a,uint32(cy))
if 0<=jE{jy=cy
eV=jE
jz=jD
goto e3
}
jF=cy
goto eN
al:if eV==2147483647{goto ai
}
pc= *_i32(a,uint32(ai+jA)+4)
if pc==S{goto fa
}
cw=0
*_i32(a,uint32(l0)+356)=cw
*_i32(a,uint32(b)+88)=cw
*_i32(a,uint32(b)+84)=aa
*_i32(a,uint32(b)+80)=R
Fn15275(m,l0,3,203,2,R,aa,cw,cw,9766463,b+80)
a=m.M
pd=m.ExcPending
if pd!=0{goto a
}
goto ai
e5:if aa!=0{goto ak
}
goto al
e4:o9= *_i32(a,uint32(l0)+320)
if aa!=o9{goto ak
}
goto al
fa:bh=ai
bi=aj
cD=aF
bj=bc
goto v
e6:jD=cx
goto e7
e8:cy=jy+4
goto e9
eO:pg=int32(*_u8(a,uint32(cA)+72))
if pg&2!=0{goto E
}
goto eP
eQ:eW=cA+76
goto eR
eS:eX=jH
goto eT
eU:bf=jH
goto eV
eW:pi=base.I32_div_u_s(bf,jL)
jM= -1
pj= *_i32(a,uint32(cz)+16)
pk= *_i32(a,uint32(cz)+12)
jN=jG+(pj-pk)
if uint32(jN)<uint32(jG){goto fb
}
eY=jN
fc:jO=eY+ph
if uint32(jO)<uint32(eY){goto fd
}
jP=jO
fe:if uint32(pi)<=uint32(jP){goto E
}
goto eX
fb:eY=jM
goto fc
fd:jP=jM
goto fe
eY:jR=ai
goto eZ
e0:eZ= *_i32(a,uint32(l0)+304)
jS=5
e0=base.I32_div_s(eZ,jS)
if jS<=eZ{goto ff
}
cC=10
fg:pm= *_i32(a,uint32(l0)+300)
pn= *(*int32)(unsafe.Add(a,_consts[14]))
jX=m.T0[pn].(func(*base.Module,int32,int32)int32)(m,pm,cC*20)
a=m.M
po=m.ExcPending
if po!=0{goto a
}
if jX!=0{goto fh
}
fi:Fn15273(m,l0)
a=m.M
ps=m.ExcPending
if ps!=0{goto a
}
goto aG
ff:if 447392429<uint32(eZ){goto ew
}
jT=100000000
jU=1
jV=int32(uint32(e0+jU)>>(uint(jU)%32))
if uint32(jT-jV)<uint32(e0){goto fj
}
jW=jV+e0
fk:cC=jW
goto fg
fj:jW=jT
goto fk
fl: *_i32(a,uint32(l0)+340)=jY
jZ=cC*5
*_i32(a,uint32(l0)+304)=jZ
pt= *_i32(a,uint32(l0)+300)
e1=pt
j0=jZ
goto e1
fh: *_i32(a,uint32(l0)+300)=jX
pp= *_i32(a,uint32(l0)+340)
pq= *(*int32)(unsafe.Add(a,_consts[14]))
jY=m.T0[pq].(func(*base.Module,int32,int32)int32)(m,pp,cC<<2)
a=m.M
pr=m.ExcPending
if pr!=0{goto a
}
if jY!=0{goto fl
}
goto fi
ag:if 0<ak{goto fm
}
fn:fh= *_i32(a,uint32(b)+516)
pU= *_i32(a,uint32(l0)+312)
if fh==pU{goto fo
}
cJ= *_i32(a,uint32(l0)+484)
if fh!=0{goto fp
}
kC= *_i32(a,uint32(cJ)+20)
if kC!=2147483647{fl=kC
goto aH
}
H=0
h:if h==0{goto aI
}
if H!=0{goto aI
}
cM=0
*_i32(a,uint32(l0)+356)=cM
*_i32(a,uint32(b)+24)=cM
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=h
Fn15275(m,l0,3,201,2,h,c,cM,cM,9766785,b+16)
a=m.M
p2=m.ExcPending
if p2!=0{goto a
}
aI: *_i32(a,uint32(l1))=h
*_i32(a,uint32(l2))=H
kF= *_i32(a,uint32(l0))
if kF==0{al=c
ab=A
goto e
}
fm= *_i32(a,uint32(kF)+116)
if fm==0{al=c
ab=A
goto e
}
p3= *_i32(a,uint32(l0)+212)
if p3!=0{al=c
ab=A
goto e
}
kG= *_i32(a,uint32(l0)+4)
if 0<X{goto fq
}
kH=0
p8=base.I32_div_s(ak,int32(5))
m.T0[fm].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,kG,c,h,H,kH,kH,p8,bk,A)
a=m.M
p9=m.ExcPending
if p9!=0{goto a
}
al=c
ab=A
goto e
eG:pB= *_i32(a,uint32(l0)+492)
base.MemoryFill(m,pB,int32(255),j2)
goto eH
C:kl=e3+1
if kl!=i{cE=cE+5
e3=kl
goto eI
}
goto ag
fr:kb= *_i32(a,uint32(l0)+492)
kc=(pD| -2147483648^fb+fb<<5+int32(uint32(fb)>>26)&31| -2147483648)&(D-1)
fc=kb+kc<<2
kd= *_i32(a,uint32(fc))
if 0<=kd{goto fs
}
kj=fc
ft: *_i32(a,uint32(kj))=cE
goto C
fu:e9=bm^e8+base.I32_rotl(bm,int32(14))
fa=e9^bm+base.I32_rotl(e9,int32(26))
ka=fa^e9+base.I32_rotl(fa,int32(5))
fb=ka^fa+base.I32_rotl(ka,int32(24))| -2147483648
goto fr
ah:goto fu
fv:if fd==2147483647{goto C
}
*_i32(a,uint32(b)+36)=e4
*_i32(a,uint32(b)+32)=bl
kk=0
Fn15275(m,l0,1,42,3,bl,e4,kk,kk,9766365,b+32)
a=m.M
pJ=m.ExcPending
if pJ!=0{goto a
}
goto C
fs:pF= *_i32(a,uint32(l0)+300)
ke=fc
fd=kd
kf=kc
fw:kg=pF+fd<<2
pG= *_i32(a,uint32(kg))
if pG==e4{goto fx
}
fy:cH=kf+1
pI=base.B2i32(uint32(cH)<uint32(D))
if uint32(cH)<uint32(D){goto fz
}
kh=0
fA:if uint32(cH)<uint32(D){goto fB
}
cI=kb
fC:ki= *_i32(a,uint32(cI))
if 0<=ki{ke=cI
fd=ki
kf=kh
goto fw
}
kj=cI
goto ft
fx:pH= *_i32(a,uint32(kg)+4)
if bl==pH{goto fv
}
goto fy
fz:kh=cH
goto fA
fB:cI=ke+4
goto fC
fm:km=1
pK=base.I32_div_u_s(ak-km,int32(5))
kn=0
fe=kn
ff=kn
aH=A+16
fD:ko=aH-8
kp= *_i32(a,uint32(ko))
switch kp-2147483646{case 0:goto fE
case 1:fg=0
goto aJ
default:}
pM= *_i32(a,uint32(l0)+336)
pN= *_i32(a,uint32(pM+kp<<3+4))
fg=pN
aJ: *_i32(a,uint32(ko))=fg
if i<=fe{goto aK
}
pO= *_i32(a,uint32(l0)+340)
pP= *_i32(a,uint32(pO+ff))
if pP<0{goto aK
}
kq=aH-4
kr= *_i32(a,uint32(l0)+36)
pQ= *_i32(a,uint32(kr)+12)
pR= *_i32(a,uint32(kq))
*_i32(a,uint32(kq))=pQ+pR
pS= *_i32(a,uint32(kr)+12)
pT= *_i32(a,uint32(aH))
*_i32(a,uint32(aH))=pS+pT
aK:ks=fe+1
if pK+km!=ks{fe=ks
ff=ff+4
aH=aH+20
goto fD
}
goto fn
fE:pL= *_i32(a,uint32(l0)+320)
fg=pL
goto aJ
fo:pV= *_i32(a,uint32(l0)+320)
H=pV
goto h
aH:pZ= *_i32(a,uint32(cJ)+24)
if fl<pZ{goto fF
}
p0= *_i32(a,uint32(l0)+336)
kD= *_i32(a,uint32(p0+fl<<3+4))
p1=int32(*_u8(a,uint32(kD)))
if p1!=0{goto fG
}
kE=0
fH:H=kE
goto h
fp:cK=0
bn= *_i32(a,uint32(cJ)+4)
if bn==cK{H=cK
goto h
}
kt= *_i32(a,uint32(cJ)+12)
ku= *_i32(a,uint32(b)+512)
kv=ku&(bn-1)
kw=kt+kv<<3
kx= *_i32(a,uint32(kw))
if kx==0{H=cK
goto h
}
ky=kx
kz=kv
fi=kw
fI:if ky!=ku{goto aL
}
fj= *_i32(a,uint32(fi)+4)
if fj==2147483647{goto aL
}
pW= *_i32(a,uint32(l0)+336)
pX= *_i32(a,uint32(pW+fj<<3))
if pX==fh{fl=fj
goto aH
}
aL:cL=kz+1
pY=base.B2i32(cL==bn)
if cL==bn{goto fJ
}
kA=cL
fK:if cL==bn{goto fL
}
fk=fi+8
fM:kB= *_i32(a,uint32(fk))
if kB!=0{ky=kB
kz=kA
fi=fk
goto fI
}
H=cK
goto h
fJ:kA=0
goto fK
fL:fk=kt
goto fM
fF:H=0
goto h
fG:kE=kD
goto fH
fq:p4= *_i32(a,uint32(l0)+336)
p5= *_i32(a,uint32(l0)+328)
p6=base.I32_div_s(ak,int32(5))
m.T0[fm].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32))(m,kG,c,h,H,X,p4+(p5-X)<<3,p6,bk,A)
a=m.M
p7=m.ExcPending
if p7!=0{goto a
}
al=c
ab=A
goto e
eu:kI=1
kJ=i&2147483646
kK=10
cN=ab+32
kL=fn
cO=4
fN:qd= *_i32(a,uint32(l0)+340)
qe= *_i32(a,uint32(qd+cO-4))
if qe<0{goto fO
}
fP:qi= *_i32(a,uint32(l0)+340)
qj= *_i32(a,uint32(qi+cO))
if qj<0{goto fQ
}
fR:fo=kL+2
if kJ!=fo{cN=cN+40
kL=fo
cO=cO+8
goto fN
}
if i&kI==0{goto B
}
kM=fo
kN=int32(uint32(kJ-2)>>(uint(kI)%32))*kK+kK
goto ev
fO:qf= *_i32(a,uint32(cN-20))
qg= *(*int32)(unsafe.Add(a,_consts[15]))
m.T0[qg].(func(*base.Module,int32))(m,qf)
a=m.M
qh=m.ExcPending
if qh!=0{goto a
}
goto fP
fQ:qk= *_i32(a,uint32(cN))
ql= *(*int32)(unsafe.Add(a,_consts[15]))
m.T0[ql].(func(*base.Module,int32))(m,qk)
a=m.M
qm=m.ExcPending
if qm!=0{goto a
}
goto fR
aU:fp=2147483647
goto aV
}
func Fn24027(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var gB,c,k,dn,gC,gD,do,gE,e,gF,dp,dq,gG,g,gH,gI int32
var az,gJ,gK,gL,gM,gN,gO,bf,gP,dr,gQ,bg,gR,gS,gT,gU int32
var gV,ao,aA,ap,gW,ds,bh,bi,bj,bk,bl,bm,bn,aB,aC,bo int32
var dt,du,G,H,aD,d,I,J,K,L,C,N,O,D,gX,P int32
var n,gY,aE,gZ,g0,r,g1,g2,aF,bp,dv,bq,g3,dw,W,g4 int32
var dx,dy,dz,dA,br,bs,g5,dB,bt,dC,dD,dE,g6,dF,bu,dG int32
var dH,g7,dI,g8,dJ,bv,dK,bw,g9,ha,hb,hc,hd,dL,he,hf int32
var dM,hg,bx,dN,aq,hh,hi,dO,ae,dP,aG,hj,by,dQ,dR,hk int32
var hl,hm,aH,hn,dS,aI,bz,dT,bA,ho,hp,hq,af,hr,f,o int32
var hs,dU,dV,ar,dW,ht,hu,hv,hw,dX,dY,hx,hy,hz,hA,bB int32
var dZ,d0,hB,hC,hD,hE,d1,hF,d2,hG,ag,aJ,hH,d3,d4,hI int32
var d5,d6,d7,d8,bC,bD,d9,ea,aK,eb,ec,bE,aL,bF,ed,bG int32
var hJ,ee,X,hK,ef,eg,eh,ei,bH,bI,hL,ej,bJ,ek,el,em int32
var hM,en,bK,eo,ep,hN,eq,hO,er,bL,es,aM,et,bM,hP,hQ int32
var hR,hS,bN,hT,hU,hV,hW,hX,hY,hZ,h0,h1,h2,bO,eu,bP int32
var h3,h4,h5,h6,h7,h8,h9,ia,ib,ic,ev,id,ie,ig,ih,ii int32
var ij,ik,il,im,in,io,ew,bQ,ex,bR,ip,iq,ir,is,it,iu int32
var iv,iw,ix,iy,ey,iz,iA,iB,iC,iD,iE,iF,iG,iH,iI,ez int32
var bS,aN,bT,eA,bU,iJ,eB,ah,iK,eC,eD,bV,bW,iL,eE,bX int32
var eF,eG,eH,iM,eI,bY,eJ,eK,iN,eL,iO,eM,bZ,eN,b0,iP int32
var eO,iQ,iR,iS,iT,iU,Y,as,iV,iW,iX,iY,iZ,i0,i1,i2 int32
var i3,i4,b1,eP,b2,i5,i6,i7,i8,i9,ja,jb,jc,jd,je,eQ int32
var jf,b3,jg,jh,ji,jj,jk,jl,jm,b4,b5,b6,b7,b8,b9,ca int32
var cb,cc,cd,ce,cf,cg,jn,jo,ch,ci,cj,ck,cl,cm,cn,co int32
var cp,cq,cr,cs,aO,aP,aQ,aR,aS,aT,aU,aV,ct,aW,aX,cu int32
var cv,cw,cx,eR,cy,cz,cA,cB,eS,eT,eU,cC,cD,cE,cF,Q int32
var cG,eV,eW,eX,cH,eY,eZ,cI,jp,jq,jr,js,jt,ju,jv,jw int32
var jx,jy,jz,cJ,e0,jA,jB,jC,jD,jE,jF,jG,jH,jI,jJ,cK int32
var cL,aY,cM,cN,jK,R,cO,at,ai,aj,jL,jM,jN,jO,e1,e2 int32
var jP,j,jQ,jR,aZ,jS,jT,jU,jV,jW,cP,jX,e3,jY,cQ,jZ int32
var j0,j1,j2,j3,S,j4,e4,cR,j5,j6,Z,e5,j7,e6,e7,j8 int32
var a0,e8,j9,e9,fa,fb,ka,kb,kc,fc,kd,p,ke,kf,kg,a1 int32
var kh,a2,ki,kj,fd,kk,kl,km,aa,kn,fe,ff,a3,ko,fg,a4 int32
var fh,fi,fj,fk,a5,kp,kq,s,au,cS,fl,kr,ks,kt,ku,kv int32
var av,a6,kw,kx,fm,fn,ky,kz,kA,aw,fo,kB,fp,cT,T,fq int32
var kC,fr,kD,fs,ft,kE,ax,fu,fv,kF,kG,kH,kI,cU,fw,fx int32
var fy,kJ,kK,kL,fz,kM,kN,kO,cV,cW,fA,cX,cY,a7,kP,fB int32
var kQ,fC,kR,kS,kT,kU,kV,kW,kX,kY,kZ,k0,k1,ay,a8,k2 int32
var fD,fE,a9,ba,k3,cZ,c0,c1,q,c2,k4,fF,k5,c3,k6,k7 int32
var k8,k9,la,c4,fG,lb,t,u,v,w,ak,ab,al,lc,fH,ld int32
var h,le,lf,bb,lg,lh,li,lj,lk,ll,lm,c5,ln,fI,lo,c6 int32
var lp,lq,lr,ls,lt,U,x,y,V,lu,fJ,lv,i,lw,lx,bc int32
var ly,lz,lA,lB,lC,lD,lE,c7,lF,fK,lG,c8,lH,lI,lJ,lK int32
var lL,am int32
var lM,c9,lN,fL,da,db,b,z,lO,lP,lQ,dc,lR,lS,lT,fM int64
var fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,dd,de,fZ,A int64
var f0,f1,f2,f3,f4,f5,an,lU,E,f6,f7,f8,f9,ga,gb,gc int64
var l,lV,lW,lX,lY,gd,ge,gf,gg,gh,gi,gj,gk,lZ,l4,l5 int64
var l6,gl,gm,gn,gp,gq,gr,gs,df,gt,dg,dh,di,dj,bd,be int64
var dk,gu,dl,dm,ac,l7,gv,l8,l9,gw,ma,gx,mb,gy,B,ad int64
var mc,gz,F,md,gA int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=hX,hZ,h7,h9,ii,ik,it,iv,iD,iF,iZ,i1,i9,jb,jj,jl
_,_,_,_,_,_,_,_=jt,jv,jE,jG,lj,ll,lB,lD
gB=m.G0
c=gB-32
m.G0=c
k= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+12)=0
dn=Fn24021(m,l0,1)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
if dn!=0{U=l0
F=l1
x=dn
y=c
V=k
goto c
}
gD= *_i32(a,uint32(l0)+4)
do=Fn24022(m,gD,1,l1)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
if do!=0{U=l0
F=l1
x=do
y=c
V=k
goto c
}
e= *_i32(a,uint32(l0))
gF= *_i32(a,uint32(e)+40)
if gF!=0{goto X
}
*_i32(a,uint32(c)+28)=0
if l2!=0{goto q
}
if l3==0{goto r
}
e1= *_i32(a,uint32(l0)+28)
if e1==0{goto r
}
*_i32(a,uint32(l0)+28)=0
*_i32(a,uint32(c)+28)=e1
q: *_i32(a,uint32(c)+20)= -1
*_i32(a,uint32(c)+16)=l0
S=1
Y:j4= *_i32(a,uint32(e)+16)
if j4<S{goto Z
}
e4=0
cR=S-1
j5= *_i32(a,uint32(e)+24)
j6=int32(*_u8(a,uint32(cR+j5)))
if j6==e4{goto aa
}
cZ=e4
ab:if cZ==0{S=S+1
goto Y
}
ma= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=ma-1
c0=cZ
c1=0
s:q= *_i32(a,uint32(c)+28)
if q==0{goto ac
}
c2= *_i32(a,uint32(q))
mb= *_i64(a,uint32(q)+136)
if 0<mb{goto ad
}
ae:fF=Fn22911(m,q)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
c3=0
*_i32(a,uint32(q)+36)=c3
k6=1
*_u8(a,uint32(q)+151)=uint8(k6)
gy=0
*_i64(a,uint32(q)+40)=gy
k7=65282
*_u16(a,uint32(q)+148)=uint16(k7)
*_i64(a,uint32(q)+28)= -4294967295
*_i64(a,uint32(q)+64)=gy
*_i32(a,uint32(q)+48)=c3
if fF==c3{goto af
}
ag:k9=Fn22912(m,c2,fF)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
c4=k9
t:if c1!=0{goto ah
}
fG=c0
ai:t=l0
B=l1
u=fG
v=c
w=k
b:if u!=0{U=t
F=B
x=u
y=v
V=w
goto c
}
ak=t
ad=B
ab=v
al=w
aj:lc= *_i32(a,uint32(al)+56)
if lc!=0{goto ak
}
al:U=ak
F=ad
x=0
y=ab
V=al
c:lu= *_i32(a,uint32(V)+36)
switch lu{case 0,3:goto am
default:am=x
}
d:m.G0=y+32
return am
a:return 0
X:dp=0
*_i32(a,uint32(c)+16)=dp
dq=Fn23999(m,l0,9,c+16,dp)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
if dq!=0{U=l0
F=l1
x=dq
y=c
V=k
goto c
}
g= *_i32(a,uint32(c)+16)
gH=Fn23021(m,g,0)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
if gH!=0{goto u
}
az= *_i32(a,uint32(g)+100)
gJ=int32(*_u8(a,uint32(az)+17))
if gJ&144!=0{goto an
}
gL=4
*_u16(a,uint32(az)+16)=uint16(gL)
*_i64(a,uint32(az))=l1
u:gM=Fn22901(m,g)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
if gM==100{goto ao
}
c9=0
ap:if g==0{goto aq
}
bf= *_i32(a,uint32(g))
lN= *_i64(a,uint32(g)+136)
if 0<lN{goto ar
}
as:dr=Fn22911(m,g)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
bg=0
*_i32(a,uint32(g)+36)=bg
gR=1
*_u8(a,uint32(g)+151)=uint8(gR)
fL=0
*_i64(a,uint32(g)+40)=fL
gS=65282
*_u16(a,uint32(g)+148)=uint16(gS)
*_i64(a,uint32(g)+28)= -4294967295
*_i64(a,uint32(g)+64)=fL
*_i32(a,uint32(g)+48)=bg
if dr==bg{goto at
}
au:gU=Fn22912(m,bf,dr)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
ao=gU
v:if ao!=0{R=l0
ac=l1
cO=l3
at=ao
ai=c
aj=k
goto w
}
if c9==0{R=l0
ac=l1
cO=l3
at=ao
ai=c
aj=k
goto w
}
aA= *_i32(a,uint32(l0)+4)
ap=Fn24015(m,aA)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
if ap==0{cK=l0
dm=l1
cL=l3
aY=aA
cM=c
cN=k
goto x
}
ds= *_i32(a,uint32(ap)+28)
if 0<ds{goto av
}
cC=l0
dl=l1
cD=l3
cE=aA
cF=c
Q=ap
cG=k
aw:eV= *_i32(a,uint32(Q))
eW=1
*_i32(a,uint32(Q))=eV-eW
if eW<eV{cK=cC
dm=dl
cL=cD
aY=cE
cM=cF
cN=cG
goto x
}
eX= *_i32(a,uint32(Q)+28)
if 0<eX{goto ax
}
ay:jA= *(*int32)(unsafe.Add(a,_consts[16]))
if jA!=0{goto az
}
aA:jI= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[jI].(func(*base.Module,int32))(m,Q)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
cK=cC
dm=dl
cL=cD
aY=cE
cM=cF
cN=cG
x:jK= *_i32(a,uint32(aY)+44)
*_i32(a,uint32(aY)+44)=0
R=cK
ac=dm
cO=cL
at=jK
ai=cM
aj=cN
w:if cO==0{t=R
B=ac
u=at
v=ai
w=aj
goto b
}
if at!=0{t=R
B=ac
u=at
v=ai
w=aj
goto b
}
jL= *_i32(a,uint32(R))
jM= *_i32(a,uint32(jL)+36)
if jM!=3{ak=R
ad=ac
ab=ai
al=aj
goto aj
}
jN=Fn24031(m,R,ac)
a=m.M
jO=m.ExcPending
if jO!=0{goto a
}
t=R
B=ac
u=jN
v=ai
w=aj
goto b
an:Fn22916(m,az,l1)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
goto u
ao:lM=Fn22902(m,g,1)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
c9=lM
goto ap
aq:ao=0
goto v
ar:Fn22910(m,bf,g)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
goto as
at:gT=int32(*_u8(a,uint32(bf)+87))
if gT==0{ao=0
goto v
}
goto au
av:bh=l0
da=l1
bi=l3
bj=0
bk=aA
bl=c
bm=ap
db=c9
bn=k
aB=ds
aC=ap+32
aB:bo=aB-1
dt=aC+bo*12
du= *_i32(a,uint32(dt)+4)
if 0<du{goto aC
}
cw=bh
dk=da
cx=bi
eR=bj
cy=bk
cz=bl
cA=bm
gu=db
cB=bn
eS=bo
eT=aC
eU=aB
aD:if 2<=eU{bh=cw
da=dk
bi=cx
bj=eR
bk=cy
bl=cz
bm=cA
db=gu
bn=cB
aB=eS
aC=eT
goto aB
}
cC=cw
dl=dk
cD=cx
cE=cy
cF=cz
Q=cA
cG=cB
goto aw
aC:G=bh
b=da
H=bi
aD=bj
d=bk
I=bl
J=bm
z=db
K=bn
L=bo
C=du
N=aC
O=aB
D=dt
aE:gX= *_i32(a,uint32(D)+8)
P=C-1
n=gX+P*56
lO= *_i64(a,uint32(n)+16)
if uint64(z)<uint64(lO){aO=G
bd=b
aP=H
aQ=aD
aR=d
aS=I
aT=J
be=z
aU=K
aV=L
ct=P
aW=N
aX=O
cu=D
cv=C
goto l
}
lP= *_i64(a,uint32(n)+24)
if uint64(lP)<uint64(z){aO=G
bd=b
aP=H
aQ=aD
aR=d
aS=I
aT=J
be=z
aU=K
aV=L
ct=P
aW=N
aX=O
cu=D
cv=C
goto l
}
if aD==0{goto aF
}
aG:gY= *_i32(a,uint32(d)+36)
*_i32(a,uint32(d)+36)=gY+1
aE= *_i32(a,uint32(n)+32)
gZ=base.B2i32(aE<=0)
if aE<=0{goto aH
}
dc=base.I64_rem_u_s(b,base.I64_extend_i32_u(aE))
g0= *_i32(a,uint32(n))
r=Fn24094(m,d,dc|base.I64_extend_i32_u(g0+65536)<<37)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
if r==0{ch=G
di=b
ci=H
cj=d
ck=I
cl=J
dj=z
cm=K
cn=L
co=P
cp=N
cq=O
cr=D
cs=C
goto m
}
g2= *_i32(a,uint32(n)+32)
aF= *_i32(a,uint32(r))
bp= *_i32(a,uint32(aF)+4)
lR=base.I64_div_u_s(b,base.I64_extend_i32_s(g2))
dv= *_i32(a,uint32(r)+4)
bq=int32(*_u8(a,uint32(aF)))
g3=base.B2i32(bq==4)
if bq==4{goto aI
}
dw=3
aJ:if dv<=16{goto aK
}
W=int32(uint32(dv-8)>>(uint(dw)%32))
aL:lS=base.I64_rem_u_s(lR,base.I64_extend_i32_u(W))
if g3&base.B2i32(4294967296<=uint64(b))!=0{bw=2
goto y
}
if b==0{goto aM
}
dx=8
dy=int32(uint32((bp^base.I32_rotr(bp,int32(16)))&-16711936)>>(uint(dx)%32))^base.I32_rotr(bp,dx)
dz=1
if int32(uint32(W)>>(uint(dz)%32))<=dy{bw=dz
goto y
}
dA=base.I32_wrap_i64(lS)
br=dy+1
bs=8
*_i32(a,uint32(aF)+4)=int32(uint32((br^base.I32_rotr(br,int32(16)))&-16711936)>>(uint(bs)%32))^base.I32_rotr(br,bs)
g5= *_i32(a,uint32(r))
dB=g5+bs
if bq!=4{goto aN
}
bu=dA
dG=W+1
aO:dH=dB+bu<<2
g7= *_i32(a,uint32(dH))
if g7!=0{goto aP
}
bv=base.I32_wrap_i64(b)
dK=8
*_i32(a,uint32(dH))=int32(uint32((bv^base.I32_rotr(bv,int32(16)))&-16711936)>>(uint(dK)%32))^base.I32_rotr(bv,dK)
f:bw=0
y:if bw==0{goto aQ
}
dL=4
he= *_i32(a,uint32(r))
hf=int32(*_u8(a,uint32(he)))
if hf==dL{goto aR
}
dM=8
aS:hg= *_i32(a,uint32(n)+32)
bx=hg
dN=dM
fT=dc
aq=r
aT:hh= *_i32(a,uint32(d))
hi= *_i32(a,uint32(hh)+120)
dO=8
if 4294967295<uint64(b){goto aU
}
ae=dN
aV:dP=base.I32_div_s(hi-dO,ae)
if dP<=32{goto aW
}
aG=dP
aX:fU=1
switch bx{case 0:dd=32
de=fU
goto z
case 1:goto aY
default:}
aZ:fY=1
dd=base.I64_extend_i32_u(aG)
de=base.I64_extend_i32_s(bx)<<(uint(fY)%64)|fY
z:fZ=dd
A=de
a0:hk= *_i32(a,uint32(d)+44)
if hk!=0{aI=0
goto n
}
hl=Fn22857(m)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
if hl==0{goto a1
}
a2:if A<=0{goto a3
}
*_i32(a,uint32(d)+44)=7
bz=0
a4:f1=fZ*base.I64_extend_i32_u(ae)
f2=f1+20
dT=base.I32_wrap_i64(f2)
bA=bz
f3=A
a5:ho= *_i32(a,uint32(d)+44)
if ho!=0{goto A
}
hp=Fn22857(m)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if hp==0{goto a6
}
a7: *_i32(a,uint32(d)+44)=7
A:f4=f3-1
if f4!=0{bA=bA+4
f3=f4
goto a5
}
f=bz
B:o=base.I32_wrap_i64(A)
hs= *_i32(a,uint32(d)+44)
if hs!=0{goto C
}
dU=base.B2i32(o<=0)
if o<=0{goto D
}
dV=0
if o!=1{goto a8
}
dZ=dV
a9:d0=f+dZ<<2
hB= *_i32(a,uint32(d0))
hC= *_i32(a,uint32(hB))
*_u8(a,uint32(hC))=uint8(ae)
hD= *_i32(a,uint32(d0))
hE= *_i32(a,uint32(hD))
*_i32(a,uint32(hE)+4)=0
D:f5=base.I64_extend32_s(A)
an=0
ba:lU=int64(*_i32(a,uint32(n)+32))
if lU<=an{goto bb
}
d1=0
if an!=fT{goto bc
}
ag=aq
aJ=d1
bd:if ag==0{bN=d1
goto E
}
hH= *_i32(a,uint32(ag)+4)
d3=8
d4=4
hI= *_i32(a,uint32(ag))
d5=int32(*_u8(a,uint32(hI)))
if d5==d4{goto be
}
d6=d3
bf:d7=base.I32_div_s(hH-d3,d6)
if 0<d7{goto bg
}
bh:bM=0
bi:if an!=0{bN=bM
goto E
}
hP= *_i32(a,uint32(f))
hQ= *_i32(a,uint32(hP))
hR= *_i32(a,uint32(ag))
hS=int32(*_u8(a,uint32(hR)+1))
*_u8(a,uint32(hQ)+1)=uint8(hS)
bN=bM
E:if aJ!=0{goto bj
}
bk:if bN==0{an=an+1
goto ba
}
if f!=0{goto bl
}
bm:gk=1
fZ=base.I64_extend_i32_u(aG)
A=A<<(uint(gk)%64)|gk
goto a0
bn:cw=aO
dk=bd
cx=aP
eR=aQ
cy=aR
cz=aS
cA=aT
gu=be
cB=aU
eS=aV
eT=aW
eU=aX
goto aD
l:if 1<cv{G=aO
b=bd
H=aP
aD=aQ
d=aR
I=aS
J=aT
z=be
K=aU
L=aV
C=ct
N=aW
O=aX
D=cu
goto aE
}
goto bn
aF:lQ= *_i64(a,uint32(n)+40)
*_i64(a,uint32(n)+40)=lQ+1
goto aG
m:aO=ch
bd=di
aP=ci
aQ=1
aR=cj
aS=ck
aT=cl
be=dj
aU=cm
aV=cn
ct=co
aW=cp
aX=cq
cu=cr
cv=cs
goto l
o:jn= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[jn].(func(*base.Module,int32))(m,b6)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
ch=b4
di=dg
ci=b5
cj=b7
ck=b8
cl=b9
dj=dh
cm=ca
cn=cb
co=cc
cp=cd
cq=ce
cr=cf
cs=cg
goto m
F:jg= *(*int32)(unsafe.Add(a,_consts[18]))
jh=m.T0[jg].(func(*base.Module,int32)int32)(m,b3)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
jj=28166848
jk= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=jk-jh
jl=28166884
jm= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=jm-1
b4=G
dg=b
b5=H
b6=b3
b7=d
b8=I
b9=J
dh=z
ca=K
cb=L
cc=P
cd=N
ce=O
cf=D
cg=C
goto o
aH:bx=aE
dN=4
fT=4294967295
aq=0
goto aT
aI:dw=2
goto aJ
aK:W=1
goto aL
aM:g4=1
*_u8(a,uint32(aF)+1)=uint8(g4)
goto f
bo:fM=56
fN=65280
fO=40
fP=16711680
fQ=24
fR=4278190080
fS=8
*_i64(a,uint32(dD))=b<<(uint(fM)%64)|b&fN<<(uint(fO)%64)|(b&fP<<(uint(fQ)%64)|b&fR<<(uint(fS)%64))|(int64(uint64(b)>>(uint(fS)%64))&fR|int64(uint64(b)>>(uint(fQ)%64))&fP|(int64(uint64(b)>>(uint(fO)%64))&fN|int64(uint64(b)>>(uint(fM)%64))))
goto f
aN:bt=dA
dC=W+1
bp:dD=dB+bt<<3
lT= *_i64(a,uint32(dD))
if lT==0{goto bo
}
dE=1
g6=base.I32_rem_u_s(bt+dE,W)
dF=dC-dE
if dF!=0{bt=g6
dC=dF
goto bp
}
goto f
aP:dI=1
g8=base.I32_rem_u_s(bu+dI,W)
dJ=dG-dI
if dJ!=0{bu=g8
dG=dJ
goto aO
}
goto f
aQ:g9= *_i32(a,uint32(n))
ha= *_i32(a,uint32(r))
hb= *_i32(a,uint32(r)+4)
Fn24056(m,d,base.I64_extend_i32_u(g9+65536)<<37|dc,ha,hb)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
hd= *(*int32)(unsafe.Add(a,_consts[16]))
if hd!=0{b3=r
goto F
}
b4=G
dg=b
b5=H
b6=r
b7=d
b8=I
b9=J
dh=z
ca=K
cb=L
cc=P
cd=N
ce=O
cf=D
cg=C
goto o
aR:dM=dL
goto aS
aU:ae=dO
goto aV
aW:aG=32
goto aX
aY:hj= *_i32(a,uint32(aq))
by= *_i32(a,uint32(hj)+4)
dQ=8
dR=int32(uint32((by^base.I32_rotr(by,int32(16)))&-16711936)>>(uint(dQ)%32))^base.I32_rotr(by,dQ)
if uint32(int32(uint32(aG)>>2))<uint32(dR){goto aZ
}
fV=32
fW=base.I64_extend_i32_u(dR)<<2
if uint64(fW)<=uint64(fV){goto bq
}
fX=fW
br:dd=fX
de=fU
goto z
bq:fX=fV
goto br
g:if gZ==0{goto bs
}
bt:if Y==0{ch=G
di=b
ci=H
cj=d
ck=I
cl=J
dj=z
cm=K
cn=L
co=P
cp=N
cq=O
cr=D
cs=C
goto m
}
if 0<as{goto bu
}
bv:jf= *(*int32)(unsafe.Add(a,_consts[16]))
if jf==0{b4=G
dg=b
b5=H
b6=Y
b7=d
b8=I
b9=J
dh=z
ca=K
cb=L
cc=P
cd=N
ce=O
cf=D
cg=C
goto o
}
b3=Y
goto F
bw:if o==0{goto bx
}
lZ=base.I64_rem_u_s(b,f5)
ez=2
bS= *_i32(a,uint32(f+base.I32_wrap_i64(lZ)<<(uint(ez)%32)))
aN= *_i32(a,uint32(bS))
bT= *_i32(a,uint32(aN)+4)
l4=base.I64_div_u_s(b,base.I64_extend_i32_s(o))
eA= *_i32(a,uint32(bS)+4)
bU=int32(*_u8(a,uint32(aN)))
iJ=base.B2i32(bU==4)
if bU==4{goto by
}
eB=3
bz:if eA<=16{goto bA
}
ah=int32(uint32(eA-8)>>(uint(eB)%32))
bB:l5=base.I64_rem_u_s(l4,base.I64_extend_i32_u(ah))
if iJ&base.B2i32(4294967296<=uint64(b))!=0{goto e
}
if b==0{goto bC
}
eC=8
eD=base.I32_wrap_i64(l5)
bV=int32(uint32((bT^base.I32_rotr(bT,int32(16)))&-16711936)>>(uint(eC)%32))^base.I32_rotr(bT,eC)+1
bW=8
*_i32(a,uint32(aN)+4)=int32(uint32((bV^base.I32_rotr(bV,int32(16)))&-16711936)>>(uint(bW)%32))^base.I32_rotr(bV,bW)
iL= *_i32(a,uint32(bS))
eE=iL+bW
if bU!=4{goto bD
}
bY=eD
eJ=ah+1
bE:eK=eE+bY<<2
iN= *_i32(a,uint32(eK))
if iN!=0{goto bF
}
bZ=base.I32_wrap_i64(b)
eN=8
*_i32(a,uint32(eK))=int32(uint32((bZ^base.I32_rotr(bZ,int32(16)))&-16711936)>>(uint(eN)%32))^base.I32_rotr(bZ,eN)
e:if dU==0{goto bG
}
bH: *_i32(a,uint32(n)+32)=o
iT= *_i32(a,uint32(d)+104)
Fn24018(m,d,iT)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
Y=f
as=o
goto g
C:if f==0{goto bI
}
if 0<o{goto bJ
}
bK:iz= *(*int32)(unsafe.Add(a,_consts[16]))
if iz!=0{goto bL
}
bM:iH= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[iH].(func(*base.Module,int32))(m,f)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
Y=0
as=0
goto g
bb:io= *_i32(a,uint32(d)+44)
if io==0{goto bw
}
goto C
n:if A<=0{f=aI
goto B
}
bz=aI
goto a4
bN:dS=base.I32_wrap_i64(f0)
if dS==0{aI=aH
goto n
}
base.MemoryFill(m,aH,int32(0),dS)
aI=aH
goto n
a1:f0=A<<2
aH=Fn22859(m,f0)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
if aH!=0{goto bN
}
goto a2
a3:f=0
goto B
bO:if dT!=0{goto bP
}
bQ: *_i32(a,uint32(af))=af+12
*_i32(a,uint32(af)+4)=base.I32_wrap_i64(f1)+8
*_i32(a,uint32(bA))=af
goto A
a6:af=Fn22859(m,f2)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
if af!=0{goto bO
}
goto a7
bP:base.MemoryFill(m,af,int32(0),dT)
goto bQ
a8:ar=f
dW=dV
bR:ht= *_i32(a,uint32(ar))
hu= *_i32(a,uint32(ht))
*_u8(a,uint32(hu))=uint8(ae)
hv= *_i32(a,uint32(ar))
hw= *_i32(a,uint32(hv))
dX=0
*_i32(a,uint32(hw)+4)=dX
dY=ar+4
hx= *_i32(a,uint32(dY))
hy= *_i32(a,uint32(hx))
*_u8(a,uint32(hy))=uint8(ae)
hz= *_i32(a,uint32(dY))
hA= *_i32(a,uint32(hz))
*_i32(a,uint32(hA)+4)=dX
bB=dW+2
if o&2147483646!=bB{ar=ar+8
dW=bB
goto bR
}
if o&1==0{goto D
}
dZ=bB
goto a9
bc:hF= *_i32(a,uint32(n))
d2=Fn24094(m,d,base.I64_extend_i32_u(hF+65536)<<37+an)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
ag=d2
aJ=d2
goto bd
be:d6=d4
goto bf
bg:d8=8
bC=d8
bD=d8
d9=d7
bS:ea= *_i32(a,uint32(ag))
if d5==4{goto bT
}
E= *_i64(a,uint32(bC+ea))
if E==0{goto G
}
f6=56
f7=65280
f8=40
f9=16711680
ga=24
gb=4278190080
gc=8
l=E<<(uint(f6)%64)|E&f7<<(uint(f8)%64)|(E&f9<<(uint(ga)%64)|E&gb<<(uint(gc)%64))|(int64(uint64(E)>>(uint(gc)%64))&gb|int64(uint64(E)>>(uint(ga)%64))&f9|(int64(uint64(E)>>(uint(f8)%64))&f7|int64(uint64(E)>>(uint(f6)%64))))
bU:lV=base.I64_rem_u_s(l,f5)
ec=2
bE= *_i32(a,uint32(f+base.I32_wrap_i64(lV)<<(uint(ec)%32)))
aL= *_i32(a,uint32(bE))
bF= *_i32(a,uint32(aL)+4)
lW=base.I64_div_u_s(l,base.I64_extend_i32_s(o))
ed= *_i32(a,uint32(bE)+4)
bG=int32(*_u8(a,uint32(aL)))
hJ=base.B2i32(bG==4)
if bG==4{goto bV
}
ee=3
bW:if ed<=16{goto bX
}
X=int32(uint32(ed-8)>>(uint(ee)%32))
bY:lX=base.I64_rem_u_s(lW,base.I64_extend_i32_u(X))
if hJ&base.B2i32(4294967296<=uint64(l))!=0{aM=2
goto H
}
if l==0{goto bZ
}
ef=8
eg=int32(uint32((bF^base.I32_rotr(bF,int32(16)))&-16711936)>>(uint(ef)%32))^base.I32_rotr(bF,ef)
eh=1
if int32(uint32(X)>>(uint(eh)%32))<=eg{aM=eh
goto H
}
ei=base.I32_wrap_i64(lX)
bH=eg+1
bI=8
*_i32(a,uint32(aL)+4)=int32(uint32((bH^base.I32_rotr(bH,int32(16)))&-16711936)>>(uint(bI)%32))^base.I32_rotr(bH,bI)
hL= *_i32(a,uint32(bE))
ej=hL+bI
if bG!=4{goto b0
}
bK=ei
eo=X+1
b1:ep=ej+bK<<2
hN= *_i32(a,uint32(ep))
if hN!=0{goto b2
}
bL=base.I32_wrap_i64(l)
es=8
*_i32(a,uint32(ep))=int32(uint32((bL^base.I32_rotr(bL,int32(16)))&-16711936)>>(uint(es)%32))^base.I32_rotr(bL,es)
h:aM=0
H:if aM!=0{bM=aM
goto bi
}
G:et=d9-1
if et!=0{bC=bC+8
bD=bD+4
d9=et
goto bS
}
goto bh
bT:aK= *_i32(a,uint32(bD+ea))
if aK==0{goto G
}
eb=8
l=base.I64_extend_i32_u(int32(uint32((aK^base.I32_rotr(aK,int32(16)))&-16711936)>>(uint(eb)%32))^base.I32_rotr(aK,eb))
goto bU
bV:ee=ec
goto bW
bX:X=1
goto bY
bZ:hK=1
*_u8(a,uint32(aL)+1)=uint8(hK)
goto h
b3:gd=56
ge=65280
gf=40
gg=16711680
gh=24
gi=4278190080
gj=8
*_i64(a,uint32(el))=l<<(uint(gd)%64)|l&ge<<(uint(gf)%64)|(l&gg<<(uint(gh)%64)|l&gi<<(uint(gj)%64))|(int64(uint64(l)>>(uint(gj)%64))&gi|int64(uint64(l)>>(uint(gh)%64))&gg|(int64(uint64(l)>>(uint(gf)%64))&ge|int64(uint64(l)>>(uint(gd)%64))))
goto h
b0:bJ=ei
ek=X+1
b4:el=ej+bJ<<3
lY= *_i64(a,uint32(el))
if lY==0{goto b3
}
em=1
hM=base.I32_rem_u_s(bJ+em,X)
en=ek-em
if en!=0{bJ=hM
ek=en
goto b4
}
goto h
b2:eq=1
hO=base.I32_rem_u_s(bK+eq,X)
er=eo-eq
if er!=0{bK=hO
eo=er
goto b1
}
goto h
bj:hT= *(*int32)(unsafe.Add(a,_consts[16]))
if hT!=0{goto b5
}
b6:h1= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[h1].(func(*base.Module,int32))(m,aJ)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
goto bk
b5:hU= *(*int32)(unsafe.Add(a,_consts[18]))
hV=m.T0[hU].(func(*base.Module,int32)int32)(m,aJ)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
hX=28166848
hY= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=hY-hV
hZ=28166884
h0= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=h0-1
goto b6
bl:if dU==0{goto b7
}
b8:id= *(*int32)(unsafe.Add(a,_consts[16]))
if id!=0{goto b9
}
ca:im= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[im].(func(*base.Module,int32))(m,f)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
goto bm
b7:bO=f
eu=o
cb:bP= *_i32(a,uint32(bO))
if bP!=0{goto cc
}
cd:ev=eu-1
if ev!=0{bO=bO+4
eu=ev
goto cb
}
goto b8
cc:h3= *(*int32)(unsafe.Add(a,_consts[16]))
if h3!=0{goto ce
}
cf:ib= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[ib].(func(*base.Module,int32))(m,bP)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
goto cd
ce:h4= *(*int32)(unsafe.Add(a,_consts[18]))
h5=m.T0[h4].(func(*base.Module,int32)int32)(m,bP)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
h7=28166848
h8= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=h8-h5
h9=28166884
ia= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=ia-1
goto cf
b9:ie= *(*int32)(unsafe.Add(a,_consts[18]))
ig=m.T0[ie].(func(*base.Module,int32)int32)(m,f)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
ii=28166848
ij= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=ij-ig
ik=28166884
il= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=il-1
goto ca
bI:ew=0
Y=ew
as=ew
goto g
bJ:bQ=f
ex=base.I32_wrap_i64(A)
cg:bR= *_i32(a,uint32(bQ))
if bR!=0{goto ch
}
ci:ey=ex-1
if ey!=0{bQ=bQ+4
ex=ey
goto cg
}
goto bK
ch:ip= *(*int32)(unsafe.Add(a,_consts[16]))
if ip!=0{goto cj
}
ck:ix= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[ix].(func(*base.Module,int32))(m,bR)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
goto ci
cj:iq= *(*int32)(unsafe.Add(a,_consts[18]))
ir=m.T0[iq].(func(*base.Module,int32)int32)(m,bR)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
it=28166848
iu= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=iu-ir
iv=28166884
iw= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=iw-1
goto ck
bL:iA= *(*int32)(unsafe.Add(a,_consts[18]))
iB=m.T0[iA].(func(*base.Module,int32)int32)(m,f)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
iD=28166848
iE= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=iE-iB
iF=28166884
iG= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=iG-1
goto bM
bx:Y=f
as=0
goto g
by:eB=ez
goto bz
bA:ah=1
goto bB
bC:iK=1
*_u8(a,uint32(aN)+1)=uint8(iK)
goto e
cl:gl=56
gm=65280
gn=40
gp=16711680
gq=24
gr=4278190080
gs=8
*_i64(a,uint32(eG))=b<<(uint(gl)%64)|b&gm<<(uint(gn)%64)|(b&gp<<(uint(gq)%64)|b&gr<<(uint(gs)%64))|(int64(uint64(b)>>(uint(gs)%64))&gr|int64(uint64(b)>>(uint(gq)%64))&gp|(int64(uint64(b)>>(uint(gn)%64))&gm|int64(uint64(b)>>(uint(gl)%64))))
goto e
bD:bX=eD
eF=ah+1
cm:eG=eE+bX<<3
l6= *_i64(a,uint32(eG))
if l6==0{goto cl
}
eH=1
iM=base.I32_rem_u_s(bX+eH,ah)
eI=eF-eH
if eI!=0{bX=iM
eF=eI
goto cm
}
goto e
bF:eL=1
iO=base.I32_rem_u_s(bY+eL,ah)
eM=eJ-eL
if eM!=0{bY=iO
eJ=eM
goto bE
}
goto e
bG:b0=f
df=0
cn:iP= *_i32(a,uint32(n))
eO= *_i32(a,uint32(b0))
iQ= *_i32(a,uint32(eO))
iR= *_i32(a,uint32(eO)+4)
Fn24056(m,d,df+base.I64_extend_i32_u(iP+65536)<<37,iQ,iR)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
gt=df+1
if A&2147483647!=gt{b0=b0+4
df=gt
goto cn
}
goto bH
bs:iV= *(*int32)(unsafe.Add(a,_consts[16]))
if iV!=0{goto co
}
cp:i3= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[i3].(func(*base.Module,int32))(m,aq)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
goto bt
co:iW= *(*int32)(unsafe.Add(a,_consts[18]))
iX=m.T0[iW].(func(*base.Module,int32)int32)(m,aq)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
iZ=28166848
i0= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=i0-iX
i1=28166884
i2= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=i2-1
goto cp
bu:b1=Y
eP=as
cq:b2= *_i32(a,uint32(b1))
if b2!=0{goto cr
}
cs:eQ=eP-1
if eQ!=0{b1=b1+4
eP=eQ
goto cq
}
goto bv
cr:i5= *(*int32)(unsafe.Add(a,_consts[16]))
if i5!=0{goto ct
}
cu:jd= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[jd].(func(*base.Module,int32))(m,b2)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
goto cs
ct:i6= *(*int32)(unsafe.Add(a,_consts[18]))
i7=m.T0[i6].(func(*base.Module,int32)int32)(m,b2)
a=m.M
i8=m.ExcPending
if i8!=0{goto a
}
i9=28166848
ja= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=ja-i7
jb=28166884
jc= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=jc-1
goto cu
ax:cH=Q+40
eY=0
eZ=eX
cv:cI= *_i32(a,uint32(cH))
if cI!=0{goto cw
}
cJ=eZ
cx:e0=eY+1
if e0<cJ{cH=cH+12
eY=e0
eZ=cJ
goto cv
}
goto ay
cw:jp= *(*int32)(unsafe.Add(a,_consts[16]))
if jp!=0{goto cy
}
cz:jx= *(*int32)(unsafe.Add(a,_consts[17]))
m.T0[jx].(func(*base.Module,int32))(m,cI)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
jz= *_i32(a,uint32(Q)+28)
cJ=jz
goto cx
cy:jq= *(*int32)(unsafe.Add(a,_consts[18]))
jr=m.T0[jq].(func(*base.Module,int32)int32)(m,cI)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
jt=28166848
ju= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=ju-jr
jv=28166884
jw= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=jw-1
goto cz
az:jB= *(*int32)(unsafe.Add(a,_consts[18]))
jC=m.T0[jB].(func(*base.Module,int32)int32)(m,Q)
a=m.M
jD=m.ExcPending
if jD!=0{goto a
}
jE=28166848
jF= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=jF-jC
jG=28166884
jH= *(*int32)(unsafe.Add(a,_consts[20]))
*(*int32)(unsafe.Add(a,_consts[20]))=jH-1
goto aA
r:e2=Fn23999(m,l0,l3|2,c+28,0)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
if e2!=0{t=l0
B=l1
u=e2
v=c
w=k
goto b
}
j= *_i32(a,uint32(c)+28)
jQ=Fn23021(m,j,0)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
if jQ!=0{goto I
}
aZ= *_i32(a,uint32(j)+100)
jS=int32(*_u8(a,uint32(aZ)+17))
if jS&144!=0{goto cA
}
jU=4
*_u16(a,uint32(aZ)+16)=uint16(jU)
*_i64(a,uint32(aZ))=l1
I:jV=Fn22901(m,j)
a=m.M
jW=m.ExcPending
if jW!=0{goto a
}
if jV==100{goto q
}
if j==0{goto cB
}
cP= *_i32(a,uint32(j))
l7= *_i64(a,uint32(j)+136)
if 0<l7{goto cC
}
cD:e3=Fn22911(m,j)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
cQ=0
*_i32(a,uint32(j)+36)=cQ
jZ=1
*_u8(a,uint32(j)+151)=uint8(jZ)
gv=0
*_i64(a,uint32(j)+40)=gv
j0=65282
*_u16(a,uint32(j)+148)=uint16(j0)
*_i64(a,uint32(j)+28)= -4294967295
*_i64(a,uint32(j)+64)=gv
*_i32(a,uint32(j)+48)=cQ
if e3==cQ{goto cE
}
cF:j2=Fn22912(m,cP,e3)
a=m.M
j3=m.ExcPending
if j3!=0{goto a
}
t=l0
B=l1
u=j2
v=c
w=k
goto b
cA:Fn22916(m,aZ,l1)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
goto I
cB:t=l0
B=l1
u=0
v=c
w=k
goto b
cC:Fn22910(m,cP,j)
a=m.M
jX=m.ExcPending
if jX!=0{goto a
}
goto cD
cE:j1=int32(*_u8(a,uint32(cP)+87))
if j1==0{t=l0
B=l1
u=0
v=c
w=k
goto b
}
goto cF
cG:lb= *_i32(a,uint32(c)+28)
*_i32(a,uint32(l0)+28)=lb
t=l0
B=l1
u=0
v=c
w=k
goto b
Z:gx= *_i64(a,uint32(l0)+16)
if gx<=0{goto cH
}
*_i64(a,uint32(l0)+16)=gx-1
if l3!=0{goto cG
}
c0=0
c1=1
goto s
aa:Z= *_i32(a,uint32(c)+28)
if Z!=0{goto cI
}
kd= *_i32(a,uint32(l2+cR<<2))
p=kd
cJ:ke= *_i32(a,uint32(e)+64)
if ke==0{goto J
}
kf=Fn23991(m,e,p)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
if kf==0{goto J
}
a1=Fn22979(m,p)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
a2=int32(*_u16(a,uint32(p)+16))
if a2&2==0{goto K
}
ki=int32(*_u8(a,uint32(p)+18))
if ki!=1{goto K
}
kj= *_i32(a,uint32(p)+12)
aa=kj
i:kn=int32(*_u8(a,uint32(a1)+16))
if kn==0{a4=16
goto L
}
fe=20
ff=0
if aa==17{a9=fe
ba=ff
goto p
}
a3=17
cK:ko=int32(*_u8(a,uint32(a3+a1)))
if ko==0{a4=a3
goto L
}
fg=a3+1
if fg!=aa{a3=fg
goto cK
}
a9=fe
ba=ff
p:Fn22976(m,ba)
a=m.M
k3=m.ExcPending
if k3!=0{goto a
}
cZ=a9
goto ab
cI:e5= *_i32(a,uint32(Z)+120)
if e5==0{goto M
}
j7=int32(*_u16(a,uint32(Z)+144))
if uint32(j7)<=uint32(S){goto M
}
a0=e5+S*40
cL:e8=int32(*_u16(a,uint32(a0)+16))
if e8&8192!=0{goto cM
}
cN:e9= *_i32(a,uint32(Z))
fa= *_i32(a,uint32(Z)+36)
if fa==0{goto cO
}
cP:kb=Fn22912(m,e9,fa)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
fc=kb
cQ: *_i32(a,uint32(Z)+36)=fc
p=a0
goto cJ
M:e6= *_i32(a,uint32(Z))
e7=25
*_i32(a,uint32(e6)+64)=e7
Fn22921(m,e6,e7)
a=m.M
j8=m.ExcPending
if j8!=0{goto a
}
a0=24564760
goto cL
cM:j9=e8&40959|16384
*_u16(a,uint32(a0)+16)=uint16(j9)
goto cN
cO:fb=0
ka=int32(*_u8(a,uint32(e9)+87))
if ka==fb{fc=fb
goto cQ
}
goto cP
j: *_i64(a,uint32(e)+100)=0
k2= *_i32(a,uint32(l0)+24)
fD=k2+cR<<3
l8= *_i64(a,uint32(fD))
l9=int64(*_i32(a,uint32(c)+24))
gw=l8-l9
*_i64(a,uint32(fD))=gw
if ay!=0{goto cR
}
fE=base.I32_wrap_i64(gw>>63)&267
cS:a9=fE
ba=a8
goto p
N:kP= *_i32(a,uint32(e)+76)
if kP==0{goto cT
}
cU:fC= *_i32(a,uint32(e)+84)
if fC!=0{goto cV
}
kV= *_i32(a,uint32(e)+76)
kW= *_i32(a,uint32(e)+100)
kX= *_i32(a,uint32(e)+104)
kY= *_i32(a,uint32(e)+80)
kZ= *_i32(a,uint32(kY)+12)
k0=m.T0[kZ].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,kV,c+16,4,cY,cX,kW,kX,15693)
a=m.M
k1=m.ExcPending
if k1!=0{goto a
}
ay=k0
a8=a7
goto j
J:fj=0
fk=int32(*_u16(a,uint32(p)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(fk))%64)&1125899907104772==0{goto cW
}
s=p
au=fk
cS=fj
cX:fl=514
if au&fl!=fl{goto O
}
kr=int32(*_u8(a,uint32(s)+18))
if kr!=1{goto O
}
ks= *_i32(a,uint32(s)+8)
av=au
a6=ks
P:if av&2==0{goto Q
}
kw=int32(*_u8(a,uint32(s)+18))
if kw!=1{goto Q
}
kx= *_i32(a,uint32(s)+12)
aw=kx
k:fo=0
kB= *_i32(a,uint32(e)+64)
if kB==fo{goto cY
}
cT=0
T= *_i32(a,uint32(c)+28)
if T==cT{cV=cT
cW=cT
goto R
}
fq= *_i32(a,uint32(T)+120)
if fq==0{goto S
}
kC= *_i32(a,uint32(e)+16)
fr=kC+S
kD=int32(*_u16(a,uint32(T)+144))
if uint32(kD)<=uint32(fr){goto S
}
ax=fq+fr*40
cZ:fu=int32(*_u16(a,uint32(ax)+16))
fv=514
if fu&fv!=fv{goto T
}
kF=int32(*_u8(a,uint32(ax)+18))
if kF!=1{goto T
}
kG= *_i32(a,uint32(ax)+8)
cU=kG
U:fw= *_i32(a,uint32(T))
fx= *_i32(a,uint32(T)+36)
if fx==0{goto c0
}
c1:kK=Fn22912(m,fw,fx)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
fz=kK
c2: *_i32(a,uint32(T)+36)=fz
kM= *_i32(a,uint32(e)+16)
kN=Fn23017(m,T,kM+S)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
cV=cU
cW=kN
R: *_i32(a,uint32(e)+104)=cW
*_i32(a,uint32(e)+100)=cV
fA=0
*_i32(a,uint32(c)+24)=fA
if a6==fA{ay=fo
a8=cS
goto j
}
cX=aw
cY=a6
a7=cS
goto N
K:if a2&16!=0{goto c3
}
if a2&1!=0{aa=0
goto i
}
kl=Fn22983(m,p,1)
a=m.M
km=m.ExcPending
if km!=0{goto a
}
aa=kl
goto i
c3:fd= *_i32(a,uint32(p)+12)
if a2&1024==0{aa=fd
goto i
}
kk= *_i32(a,uint32(p))
aa=kk+fd
goto i
L:fh=16
*_i32(a,uint32(e)+100)=a1+fh
*_i32(a,uint32(e)+104)=a4-fh
fi=0
*_i32(a,uint32(c)+24)=fi
cX=aa+(a4^ -1)
cY=a4+a1+1
a7=fi
goto N
cW:a5=Fn22988(m,p)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
if a5!=0{kq=int32(*_u16(a,uint32(a5)+16))
s=a5
au=kq
cS=a5
goto cX
}
a9=7
ba=fj
goto p
O:if au&1!=0{av=au
a6=0
goto P
}
kt=Fn22866(m,s,1)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
kv=int32(*_u16(a,uint32(s)+16))
av=kv
a6=kt
goto P
Q:fm=av&65535
if av&16!=0{goto c4
}
if fm&1!=0{aw=0
goto k
}
kz=Fn22983(m,s,1)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
aw=kz
goto k
c4:fn= *_i32(a,uint32(s)+12)
if fm&1024==0{aw=fn
goto k
}
ky= *_i32(a,uint32(s))
aw=ky+fn
goto k
cY:fp=0
cV=fp
cW=fp
goto R
T:if fu&1!=0{cU=0
goto U
}
kH=Fn22866(m,ax,1)
a=m.M
kI=m.ExcPending
if kI!=0{goto a
}
cU=kH
goto U
S:fs= *_i32(a,uint32(T))
ft=25
*_i32(a,uint32(fs)+64)=ft
Fn22921(m,fs,ft)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
ax=24564760
goto cZ
c0:fy=0
kJ=int32(*_u8(a,uint32(fw)+87))
if kJ==fy{fz=fy
goto c2
}
goto c1
cT:fB=Fn24023(m,e)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
if fB!=0{ay=fB
a8=a7
goto j
}
goto cU
cV:kR= *_i32(a,uint32(e)+76)
kS= *_i32(a,uint32(fC)+8)
kT=m.T0[kS].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,kR,c+16,4,cY,cX,15693)
a=m.M
kU=m.ExcPending
if kU!=0{goto a
}
ay=kT
a8=a7
goto j
cR:fE=ay
goto cS
cH:c0=267
c1=0
goto s
ac:c4=0
goto t
ad:Fn22910(m,c2,q)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
goto ae
af:k8=int32(*_u8(a,uint32(c2)+87))
if k8==0{c4=0
goto t
}
goto ag
ah:fG=c4
goto ai
V:c5= *_i32(a,uint32(h))
mc= *_i64(a,uint32(h)+136)
if 0<mc{goto c5
}
c6:fI=Fn22911(m,h)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
c6=0
*_i32(a,uint32(h)+36)=c6
lp=1
*_u8(a,uint32(h)+151)=uint8(lp)
gz=0
*_i64(a,uint32(h)+40)=gz
lq=65282
*_u16(a,uint32(h)+148)=uint16(lq)
*_i64(a,uint32(h)+28)= -4294967295
*_i64(a,uint32(h)+64)=gz
*_i32(a,uint32(h)+48)=c6
if fI==c6{goto c7
}
c8:ls=Fn22912(m,c5,fI)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
U=ak
F=ad
x=ls
y=ab
V=al
goto c
ak:fH=Fn23999(m,ak,8,ab+12,0)
a=m.M
ld=m.ExcPending
if ld!=0{goto a
}
if fH!=0{U=ak
F=ad
x=fH
y=ab
V=al
goto c
}
h= *_i32(a,uint32(ab)+12)
le=Fn23021(m,h,0)
a=m.M
lf=m.ExcPending
if lf!=0{goto a
}
if le==0{goto c9
}
ll=Fn22901(m,h)
a=m.M
lm=m.ExcPending
if lm!=0{goto a
}
if h!=0{goto V
}
goto al
c9:bb= *_i32(a,uint32(h)+100)
lg=int32(*_u8(a,uint32(bb)+17))
if lg&144!=0{goto da
}
li=4
*_u16(a,uint32(bb)+16)=uint16(li)
*_i64(a,uint32(bb))=ad
db:lj=Fn22901(m,h)
a=m.M
lk=m.ExcPending
if lk!=0{goto a
}
goto V
da:Fn22916(m,bb,ad)
a=m.M
lh=m.ExcPending
if lh!=0{goto a
}
goto db
c5:Fn22910(m,c5,h)
a=m.M
ln=m.ExcPending
if ln!=0{goto a
}
goto c6
c7:lr=int32(*_u8(a,uint32(c5)+87))
if lr==0{U=ak
F=ad
x=0
y=ab
V=al
goto c
}
goto c8
am:if x!=0{am=x
goto d
}
fJ=Fn23999(m,U,6,y+12,0)
a=m.M
lv=m.ExcPending
if lv!=0{goto a
}
if fJ!=0{am=fJ
goto d
}
i= *_i32(a,uint32(y)+12)
lw=Fn23021(m,i,0)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
if lw==0{goto dc
}
lD=Fn22901(m,i)
a=m.M
lE=m.ExcPending
if lE!=0{goto a
}
if i==0{am=0
goto d
}
dd:c7= *_i32(a,uint32(i))
md= *_i64(a,uint32(i)+136)
if 0<md{goto de
}
df:fK=Fn22911(m,i)
a=m.M
lG=m.ExcPending
if lG!=0{goto a
}
c8=0
*_i32(a,uint32(i)+36)=c8
lH=1
*_u8(a,uint32(i)+151)=uint8(lH)
gA=0
*_i64(a,uint32(i)+40)=gA
lI=65282
*_u16(a,uint32(i)+148)=uint16(lI)
*_i64(a,uint32(i)+28)= -4294967295
*_i64(a,uint32(i)+64)=gA
*_i32(a,uint32(i)+48)=c8
if fK==c8{goto dg
}
W:lK=Fn22912(m,c7,fK)
a=m.M
lL=m.ExcPending
if lL!=0{goto a
}
am=lK
goto d
dc:bc= *_i32(a,uint32(i)+100)
ly=int32(*_u8(a,uint32(bc)+17))
if ly&144!=0{goto dh
}
lA=4
*_u16(a,uint32(bc)+16)=uint16(lA)
*_i64(a,uint32(bc))=F
di:lB=Fn22901(m,i)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
goto dd
dh:Fn22916(m,bc,F)
a=m.M
lz=m.ExcPending
if lz!=0{goto a
}
goto di
de:Fn22910(m,c7,i)
a=m.M
lF=m.ExcPending
if lF!=0{goto a
}
goto df
dg:lJ=int32(*_u8(a,uint32(c7)+87))
if lJ==0{am=0
goto d
}
goto W
goto W
}
func Fn26774(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32){a:=m.M
var lb,f,fm,ca,fn,lc,ld,cb,fo,b,c,le,cc,fp,cd,fq int32
var fr,fs,ft,fu,fv,fw,ce,cf,cg,ch,ci,cj,lf,aG,lg,fx int32
var i,fy,lh,ck,A,fz,li,cl,lj,cm,fA,e,lk,cn,aH,g int32
var fB,co,fC,ah,fD,fE,aI,cp,cq,fF,ai,fG,fH,ll,lm,aJ int32
var cr,fI,cs,ct,cu,cv,fJ,aK,ln,aL,cw,cx,cy,lo,fK,lp int32
var cz,cA,lq,cB,cC,aM,lr,aN,fL,fM,ls,cD,cE,lt,cF,cG int32
var lu,lv,lw,lx,aj,fN,fO,ly,lz,aO,ak,cH,cI,fP,fQ,lA int32
var lB,aP,fR,fS,cJ,cK,aQ,cL,aR,lC,fT,fU,lD,lE,aS,fV int32
var fW,lF,lG,lH,lI,lJ,lK,al,fX,fY,lL,lM,fZ,f0,lN,cM int32
var cN,lO,lP,f1,lQ,aT,lR,f2,f3,f4,f5,f6,f7,f8,h,H int32
var f9,lS,ga,gb,lT,cO,d,cP,gc,cQ,gd,lU,ge,aU,gf,lV int32
var gg,cR,gh,cS,lW,gi,gj,gk,lX,gl,cT,gm,gn,lY,gp,lZ int32
var ma,B,gq,mb,cU,mc,md,gr,gs,gt,cV,me,gu,mf,gv,gw int32
var cW,gx,cX,cY,gy,gz,gA,mg,gB,mh,mi,E,gC,gD,am,gE int32
var an,mj,mk,gF,ml,mm,cZ,gG,gH,mn,mo,gI,mp,mq,c0,gJ int32
var C,gK,P,gL,D,W,c1,gM,aV,gN,aW,gO,c2,c3,c4,c5 int32
var c6,X,gP,Q,aX,mr,R,Y,gQ,ms,mt,aY,c7,gR,c8,c9 int32
var da,db,gS,k,gT,gU,dc,dd,de,df,mu,gV,dg,dh,di,dj int32
var dk,mv,aZ,gW,mw,dl,dm,mx,dn,do,l,gX,gY,dp,gZ,g0 int32
var g1,a0,g2,my,dq,dr,mz,ds,dt,mA,mB,mC,mD,ao,g3,du int32
var dv,dw,dx,mE,g4,dy,g5,a1,dz,dA,dB,dC,a2,g6,a3,dD int32
var a4,mF,mG,mH,mI,dE,mJ,mK,mL,a5,a6,g7,S,mM,mN,mO int32
var mP,mQ,mR,mS,g8,g9,T,ha,hb,hc,hd,he,hf,dF,hg,mT int32
var mU,mV,mW,hh,hi,hj,a7,ap,hk,n,I,hl,hm,hn,ho,hp int32
var hq,hr,hs,ht,hu,hv,u,mX,a8,hw,hx,hy,hz,hA,a9,dG int32
var ba,bb,dH,mY,hB,dI,hC,hD,mZ,dJ,m0,hE,hF,bc,aq,hG int32
var o,J,hH,hI,hJ,hK,hL,hM,hN,hO,hP,hQ,hR,v,m1,bd int32
var hS,hT,hU,hV,hW,be,dK,bf,bg,dL,m2,hX,dM,hY,hZ,m3 int32
var dN,m4,bh,h0,dO,h1,h2,dP,dQ,m5,K,h3,dR,bi,dS,m6 int32
var h4,h5,h6,m7,h7,h8,ar,bj,dT,dU,h9,m8,dV,ia,m9,F int32
var ib,dW,ic,id,dX,dY,na,L,ie,dZ,bk,d0,nb,ig,ih,ii int32
var nc,ij,ik,as,bl,d1,d2,il,nd,d3,im,ne,w,s,in,nf int32
var Z,ng,nh,io,at,d4,ip,iq,ir,au,is,d5,it,bm,bn,bo int32
var d6,d7,d8,ni,d9,ea,iu,iv,iw,eb,ec,ed,bp,nj,nk,nl int32
var ix,bq,iy,iz,iA,iB,iC,ee,ef,br,eg,iD,eh,bs,ei,ej int32
var iE,iF,nm,iG,iH,nn,iI,iJ,iK,iL,iM,no,np,ek,iN,iO int32
var iP,av,iQ,iR,iS,el,em,bt,iT,iU,iV,bu,bv,en,bw,nq int32
var nr,ns,eo,ep,nt,nu,nv,nw,nx,iW,bx,aa,iX,iY,eq,er int32
var es,ny,U,ab,iZ,nz,nA,by,i0,i1,et,eu,p,ev,i2,bz int32
var ew,bA,nB,i3,ex,ey,ez,eA,nC,i4,bB,i5,i6,nD,nE,j int32
var i7,i8,bC,bD,i9,ja,nF,nG,nH,nI,nJ,nK,aw,nL,ac,jb int32
var bE,eB,jc,eC,eD,eE,eF,nM,jd,je,jf,bF,eG,eH,eI,eJ int32
var bG,jg,ad,bH,nN,nO,nP,nQ,eK,nR,nS,nT,bI,bJ,V,nU int32
var nV,nW,nX,nY,nZ,n0,jh,ji,eL,jj,jk,n1,n2,n3,n4,jl int32
var jm,jn,ax,ay,jo,q,N,jp,jq,jr,js,jt,ju,jv,jw,jx int32
var jy,jz,x,n5,bK,jA,jB,jC,jD,bL,eM,bM,bN,eN,n6,jE int32
var eO,jF,n7,n8,jG,jH,jI,az,aA,jJ,r,O,jK,jL,jM,jN int32
var jO,jP,jQ,jR,jS,jT,jU,y,n9,bO,jV,jW,jX,jY,bP,eP int32
var bQ,bR,eQ,oa,jZ,eR,j0,ob,oc,j1,bS,j2,eS,j3,j4,bT int32
var eT,od,ae,j5,eU,aB,j6,j7,oe,j8,j9,aC,eV,bU,ka,kb int32
var kc,kd,of,ke,kf,eW,kg,kh,og,G,ki,eX,kj,kk,bV,eY int32
var oh,af,kl,eZ,aD,km,kn,oi,ko,kp,aE,e0,bW,kq,kr,ks int32
var kt,oj,ku,kv,e1,kw,kx,ok,t,z,ky,ol,ag,om,on,kz int32
var aF,e2,kA,kB,kC,kD,e3,kE,bX,bY,bZ,kF,e4,e5,oo,kG int32
var b0,b1,kH,op,oq,or,kI,b2,kJ,kK,kL,kM,kN,e6,e7,b3 int32
var e8,kO,e9,b4,b5,kP,kQ,os,kR,ot,kS,kT,kU,kV,kW,ou int32
var ov,fa,kX,kY,kZ,k0,k1,fb,fc,b6,k2,b7,b8,b9,k3,ow int32
var k4,ox,oy,fd,fe,oz,k5,oA,oB,oC,oD,k6,k7,k8,k9,la int32
var ff,fg,fh,fi,fj,fk,oE,fl,oF int32
_,_,_,_,_=lS,mr,mT,ny,n1
lb=m.G0
f=lb-2832
m.G0=f
fm=2
ca=l14<<(uint(fm)%32)
fn=1
lc= *_i32(a,uint32(l0)+uint32(_consts[21]))
ld= *_i32(a,uint32(lc)+140)
cb=int32(uint32(ld)>>3)&fn
fo=l5<<(uint(fm)%32)
b= *_i32(a,uint32(fo)+uint32(_consts[22]))
c= *_i32(a,uint32(fo)+uint32(_consts[23]))
le= *_i32(a,uint32(l0)+4048)
cc= *_i32(a,uint32(le))
if l8!=0{goto ag
}
fx=l0+l16*1336
i= *_i32(a,uint32(fx+24))
if l15==0{goto ah
}
ck=fn
ai:A= *_i32(a,uint32(fx+20))
if l14==0{goto aj
}
cl=1
ak:lj= *_i32(a,uint32(l0)+4092)
cm=l4-l15<<2+lj>>(uint(i+3)%32)
if b<cm{goto al
}
fA=cm
am:if cl!=0{goto an
}
e=0
ao:lk= *_i32(a,uint32(l0)+4084)
cn=l3-ca+lk>>(uint(A+3)%32)
if c<cn{goto ap
}
aH=cn
aq:if ck!=0{goto ar
}
g=0
as:fB=l6-1
if uint32(fB&255)<8{goto J
}
if l9!=5{goto J
}
if cb!=0{goto at
}
aO=l10-1
ak=l10-l11
cH=int32(*_u8(a,uint32(l6)+uint32(_consts[24])))
cI=cH&2
fP=cH&4
if g|cI!=0{goto au
}
fQ=0
av:if fQ==0{goto aw
}
aQ=f+656
if cI==0{goto h
}
base.MemoryFill(m,f+640,int32(129),int32(160))
if 0<e{goto ax
}
if g<=0{goto h
}
if b==0{goto h
}
lE=int32(*_u8(a,uint32(ak)))
base.MemoryFill(m,aQ,lE,b)
h:aS=f+336
if fP==0{goto i
}
base.MemoryFill(m,f+320,int32(127),int32(160))
if 0<g{goto ay
}
if e<=0{goto i
}
if c==0{goto i
}
lG=int32(*_u8(a,uint32(aO)))
base.MemoryFill(m,aS,lG,c)
i:if cH&16!=0{goto az
}
aA:if l6!=0{goto aB
}
fX=0
fY=base.B2i32(fX<e)*152+base.B2i32(fX<g)*76+28169312
aC:lL= *_i32(a,uint32(fY+l5<<2))
m.T0[lL].(func(*base.Module,int32,int32,int32,int32))(m,l12,l13,aS,aQ)
a=m.M
lM=m.ExcPending
if lM!=0{goto j
}
a:m.G0=f+2832
return
aD:k6=0
if k6<b{goto aE
}
k7=k6
aF:k8=0
if k8<c{goto aG
}
k9=k8
aH:la=1
ff=cd
fg=l12<<(uint(la)%32)
fh=fs+(l3*l15<<2+ca+fr)
aI:if ff==k7{goto a
}
fi=fg
fj=fh
fk=k9
aJ:if fk!=0{goto aK
}
ff=ff+1
fg=l13<<(uint(la)%32)+fg
fh=l3+fh
goto aI
ag:fp=cc+l16<<4+82
cd=0
fq=base.B2i32(l16!=cd)
fr=int32(*_u16(a,uint32(l0+fq<<1)+uint32(_consts[25])))
fs= *_i32(a,uint32(l0+fq*1336)+128)
if cb!=0{goto aD
}
ft=0
if ft<b{goto aL
}
fu=ft
aM:fv=0
if fv<c{goto aN
}
fw=fv
aO:ce=cd
cf=l12
cg=fs+(l3*l15<<2+ca+fr)
aP:if ce==fu{goto a
}
ch=cf
ci=cg
cj=fw
aQ:if cj!=0{goto aR
}
ce=ce+1
cf=cf+l13
cg=l3+cg
goto aP
aL:fu=b
goto aM
aN:fw=c
goto aO
aR:lf=int32(*_u8(a,uint32(ci)))
aG=1
lg=int32(*_u8(a,uint32(fp+lf<<(uint(aG)%32))))
*_u8(a,uint32(ch))=uint8(lg)
ch=ch+aG
ci=ci+aG
cj=cj-aG
goto aQ
ah:if i!=0{goto aS
}
fy=4052
aT:lh=int32(*_u8(a,uint32(l0+fy)))
ck=lh
goto ai
aS:fy=4054
goto aT
aj:if A!=0{goto aU
}
fz=4053
aV:li=int32(*_u8(a,uint32(l0+fz)))
cl=li
goto ak
aU:fz=4055
goto aV
al:fA=b
goto am
an:e=fA
goto ao
ap:aH=c
goto aq
ar:g=aH
goto as
J:fZ=l5<<2
f0=0
lN= *_i32(a,uint32(l0)+4088)
cM=(f0-lN)>>5
cN=cm-b
if f0<cN{goto aW
}
f1=1
aX:lQ= *_i32(a,uint32(l0)+4080)
aT=int32(*_u8(a,uint32(cc)))
if A|i==0{h=aT
goto k
}
switch aT{case 0:goto aY
case 1:goto aZ
case 2:goto a0
default:}
switch aT-16{case 0:goto a1
case 1:goto a2
default:h=aT
}
k:H=int32(*_u8(a,uint32(l6)+uint32(_consts[24])))
if 7<uint32(fB&255){goto a3
}
lT=int32(*_u8(a,uint32(l6)+uint32(_consts[26])))
cO=l7+lT
d=cO
cP=base.B2i32(180<cO)
gc=base.B2i32(cO<90)
a4:cQ=(0-lQ)>>5
gd=int32(*_u8(a,uint32(cc)+1))
if gc==0{B= -1
goto f
}
lU= *_i32(a,uint32(l0)+4036)
ge= *_i32(a,uint32(fZ)+uint32(_consts[27]))
aU=ge+l14
if ck^1|base.B2i32(lU<=int32(int64(cQ)+int64(aU<<(uint(A)%32))))!=0{B=0
goto f
}
gf=1
lV=int32(*_u8(a,uint32(h)+uint32(_consts[28])))
gg=int32(uint32(lV)>>(uint(A)%32))
if uint32(gg)<=uint32(gf){goto a5
}
cR=gg
a6:if 0<l15{goto a7
}
gi=1
if aU<cR{B=gi
goto f
}
gj=int32(*_u8(a,uint32(l1)+uint32(_consts[29])))
gk=gj-1
lX=int32(*_u8(a,uint32(h)+uint32(_consts[30])))
gl=gk&cM>>(uint(lX)%32)
if gl==0{B=gi
goto f
}
cT=int32(*_u8(a,uint32(h)+uint32(_consts[31])))
gm=gk&cQ>>(uint(cT)%32)
if gj<=(gm+1)<<(uint(cT)%32){B=0
goto f
}
if gd&254==6{goto a8
}
gn=24793296
a9:lY= *_i32(a,uint32(h<<2+gn))
gp=int32(int64(gl<<(uint(5-cT)%32))+int64(gm))
lZ=base.I32_div_s(gp,int32(8))
ma=int32(*_u8(a,uint32(lY+lZ)))
B=int32(uint32(ma)>>(uint(gp&7)%32))&1
f:if cP!=0{goto ba
}
gq= -1
bb:if(base.B2i32(cP==0)|f1)&1!=0{E=gq
goto g
}
if l14<=0{goto K
}
if h&254!=14{goto K
}
if(int32(base.Ui32(int32(16))>>(uint(A)%32))+2147483647)&l14!=0{E=0
goto g
}
mb= *_i32(a,uint32(l5<<2)+uint32(_consts[32]))
cU=int32(base.Ui32(int32(16))>>(uint(i)%32))
mc=base.I32_rem_s(l15,cU)
md=int32(*_u8(a,uint32(h)+uint32(_consts[29])))
gr=int32(uint32(md)>>(uint(i)%32))
if uint32(gr)<uint32(cU){goto bc
}
gs=cU
bd:E=base.B2i32(mb+mc<gs)
g:gC=cn-c
if l16!=0{goto be
}
gD=4056
bf:am= *_i32(a,uint32(l0+gD))
if l16!=0{goto bg
}
gE=4060
bh:an= *_i32(a,uint32(l0+gE))
if an==0{goto L
}
if l16==0{goto bi
}
mk=int32(*_u8(a,uint32(an)+155))
if mk&128!=0{cZ=0
goto M
}
gF=0
ml=int32(*_i8(a,uint32(an)+16))
if gF<ml{cZ=gF
goto M
}
mm=int32(*_u8(a,uint32(an)+3))
cZ=base.B2i32(uint32((mm-9)&255)<3)
M:gG=cZ
bj:if gG==0{goto L
}
C=1
N:if b<cN{goto bk
}
gK=cN
bl:if 0<E{goto bm
}
P=E
bn:if c<gC{goto bo
}
gL=gC
bp:if 0<B{goto bq
}
D=B
br:if cb!=0{goto bs
}
iW=160
base.MemoryFill(m,f+640,int32(129),iW)
base.MemoryFill(m,f+320,int32(127),iW)
bx=l10-1
aa=l10-l11
if uint32((l6-9)&255)<248{goto bt
}
if d<91{goto bu
}
iY=1
eq=base.B2i32(uint32(d)<180)
er=iY
es=iY
O:ny=base.B2i32(l9==5)
if l9==5{goto bv
}
U=1
bw:if l9==5{goto bx
}
ab=1
by:if g|U!=0{goto bz
}
iZ=0
bA:if iZ==0{goto bB
}
p=f+656
if U==0{goto l
}
ev=0
if ev<=P{goto bC
}
i2=ev
bD:bz=i2+b
if 0<e{goto bE
}
if g<=0{goto l
}
if bz==0{goto l
}
nE=int32(*_u8(a,uint32(aa)))
base.MemoryFill(m,p,nE,bz)
l:j=f+336
if ab==0{goto m
}
i7=0
if i7<=D{goto bF
}
i8=i7
bG:bC=i8+c
if 0<g{goto bH
}
if e<=0{goto m
}
if bC==0{goto m
}
nG=int32(*_u8(a,uint32(bx)))
base.MemoryFill(m,j,nG,bC)
m:if base.B2i32(er==0)&base.B2i32(l9==5)!=0{goto P
}
nH=base.B2i32(g<=0)
if g<=0{goto Q
}
if e<=0{goto Q
}
nI=int32(*_u8(a,uint32(aa-1)))
aw=nI
x: *_u8(a,uint32(f)+655)=uint8(aw)
*_u8(a,uint32(f)+335)=uint8(aw)
if l9==5{goto P
}
nL=m.G0
ac=nL-1104
m.G0=ac
jb=l5<<2
bE= *_i32(a,uint32(jb)+uint32(_consts[23]))
eB= *_i32(a,uint32(jb)+uint32(_consts[22]))
jc=0
if jc<eB{goto bI
}
eC=jc
bJ:eD=eC
eE=p
eF=ac+33
bK:if eD!=0{goto bL
}
je=1
jf=bE+je
if jf!=0{goto bM
}
bN:bF=je
bO:if eB<bF{goto bP
}
eJ=33
bG=ac+bF*eJ
jg=bG-eJ
ad=1
bQ:if ad<=bE{goto bR
}
bF=bF+2
goto bO
at:co=1
fC=l10<<(uint(co)%32)
ah=fC-l11<<(uint(co)%32)
fD=l12<<(uint(co)%32)
fE=2
aI=fC-fE
cp=int32(*_u8(a,uint32(l6)+uint32(_consts[24])))
cq=cp&fE
fF= *_i32(a,uint32(l0)+uint32(_consts[33]))
ai=int32(128)<<(uint(fF-8)%32)
fG=cp&4
if g|cq!=0{goto bS
}
fH=0
bT:if fH==0{goto bU
}
aK=f+672
if cq==0{goto p
}
ln=int32(int64(ai)|int64(int32(1)))
aL=0
bV:if aL!=320{goto bW
}
if 0<e{goto bX
}
if g<=0{goto p
}
lq=int32(*_u16(a,uint32(ah)))
cB=aK
cC=b
bY:if cC==0{goto p
}
*_u16(a,uint32(cB))=uint16(lq)
cB=cB+2
cC=cC-1
goto bY
bS:fH=fG|e
goto bT
bU:if cq!=0{goto bZ
}
if 0<e{goto b0
}
aJ=ai-1
y:cr=0
if cr<b{goto b1
}
fI=cr
b2:cs=fD
ct=cr
b3:if fI==ct{goto a
}
cu=cs
cv=c
b4:if cv!=0{goto b5
}
fJ=1
cs=cs+l13<<(uint(fJ)%32)
ct=ct+fJ
goto b3
bZ:if!(0<g){aJ=int32(int64(ai)|int64(int32(1)))
goto y
}
ll=int32(*_u16(a,uint32(ah)))
aJ=ll
goto y
b0:lm=int32(*_u16(a,uint32(aI)))
aJ=lm
goto y
b1:fI=b
goto b2
b5: *_u16(a,uint32(cu))=uint16(aJ)
cu=cu+2
cv=cv-1
goto b4
p:aM=f+352
if fG==0{goto q
}
lr=ai-1
aN=0
b6:if aN!=320{goto b7
}
if 0<g{goto b8
}
if e<=0{goto q
}
lt=int32(*_u16(a,uint32(aI)))
cF=aM
cG=c
b9:if cG==0{goto q
}
*_u16(a,uint32(cF))=uint16(lt)
cF=cF+2
cG=cG-1
goto b9
bW: *_u16(a,uint32(f+640+aL))=uint16(ln)
aL=aL+2
goto bV
bX:cw=aK
cx=aI
cy=e
ca:if cy!=0{goto cb
}
if b<=e{goto p
}
fK=aK+e<<1
lp=int32(*_u16(a,uint32(fK-2)))
cz=fK
cA=b-e
cc:if cA==0{goto p
}
*_u16(a,uint32(cz))=uint16(lp)
cz=cz+2
cA=cA-1
goto cc
cb:lo=int32(*_u16(a,uint32(cx)))
*_u16(a,uint32(cw))=uint16(lo)
cw=cw+2
cx=l11<<1+cx
cy=cy-1
goto ca
q:if cp&16!=0{goto cd
}
ce:if l6!=0{goto cf
}
fN=0
fO=base.B2i32(fN<e)*152+base.B2i32(fN<g)*76+28168016
cg:ly= *_i32(a,uint32(fO+l5<<2))
m.T0[ly].(func(*base.Module,int32,int32,int32,int32,int32))(m,fD,l13,aM,aK,fF)
a=m.M
lz=m.ExcPending
if lz!=0{goto j
}
goto a
b7: *_u16(a,uint32(f+320+aN))=uint16(lr)
aN=aN+2
goto b6
b8:fL=g<<1
if fL!=0{goto ch
}
ci:if c<=g{goto q
}
fM=aM+g<<1
ls=int32(*_u16(a,uint32(fM-2)))
cD=fM
cE=c-g
cj:if cE==0{goto q
}
*_u16(a,uint32(cD))=uint16(ls)
cD=cD+2
cE=cE-1
goto cj
ch:base.MemoryCopy(m,aM,ah,fL)
goto ci
cd:lu=base.B2i32(g<=0)
if g<=0{goto R
}
if e<=0{goto R
}
lv=int32(*_u16(a,uint32(ah-2)))
aj=lv
z: *_u16(a,uint32(f)+350)=uint16(aj)
*_u16(a,uint32(f)+670)=uint16(aj)
goto ce
R:if lu==0{goto ck
}
if e<=0{aj=ai
goto z
}
lx=int32(*_u16(a,uint32(aI)))
aj=lx
goto z
ck:lw=int32(*_u16(a,uint32(ah)))
aj=lw
goto z
cf:fO=l6*76+28168320
goto cg
j:return
au:fQ=fP|e
goto av
aw:if cI!=0{goto cl
}
if e<=0{aP=127
goto A
}
lB=int32(*_u8(a,uint32(aO)))
aP=lB
A:fR=0
if fR<b{goto cm
}
fS=fR
cn:cJ=l12
cK=fS
co:if cK==0{goto a
}
if c!=0{goto cp
}
cq:cJ=cJ+l13
cK=cK-1
goto co
cl:if g<=0{aP=129
goto A
}
lA=int32(*_u8(a,uint32(ak)))
aP=lA
goto A
cm:fS=b
goto cn
cp:base.MemoryFill(m,cJ,aP,c)
goto cq
ax:cL=aO
aR=0
cr:if aR!=e{goto cs
}
if b<=e{goto h
}
fT=b-e
if fT==0{goto h
}
fU=aQ+e
lD=int32(*_u8(a,uint32(fU-1)))
base.MemoryFill(m,fU,lD,fT)
goto h
cs:lC=int32(*_u8(a,uint32(cL)))
*_u8(a,uint32(aQ+aR))=uint8(lC)
cL=cL+l11
aR=aR+1
goto cr
ay:if g!=0{goto ct
}
cu:if c<=g{goto i
}
fV=c-g
if fV==0{goto i
}
fW=g+aS
lF=int32(*_u8(a,uint32(fW-1)))
base.MemoryFill(m,fW,lF,fV)
goto i
ct:base.MemoryCopy(m,aS,ak,g)
goto cu
az:lH=base.B2i32(g<=0)
if g<=0{goto S
}
if e<=0{goto S
}
lI=int32(*_u8(a,uint32(ak-1)))
al=lI
B: *_u8(a,uint32(f)+655)=uint8(al)
*_u8(a,uint32(f)+335)=uint8(al)
goto aA
S:if lH==0{goto cv
}
if e<=0{al=128
goto B
}
lK=int32(*_u8(a,uint32(aO)))
al=lK
goto B
cv:lJ=int32(*_u8(a,uint32(ak)))
al=lJ
goto B
aB:fY=l6*76+28169616
goto aC
aW:lO= *_i32(a,uint32(l0)+4028)
lP= *_i32(a,uint32(fZ)+uint32(_consts[32]))
f1=cl^1|base.B2i32(lO<=int32(int64((lP+l15)<<(uint(i)%32))+int64(cM)))
goto aX
a2:if i==1{goto cw
}
f8=17
cx:h=f8
goto k
a1:if A==1{goto cy
}
f7=16
cz:h=f7
goto k
a0:if i==1{goto cA
}
f6=2
cB:h=f6
goto k
aZ:f4=1
if A==f4{goto cC
}
f5=f4
cD:h=f5
goto k
aY:lR=base.B2i32(i==1)
if i==1{goto cE
}
f2=2
cF:if A==1{goto cG
}
f3=lR
cH:h=f3
goto k
cE:f2=3
goto cF
cG:f3=f2
goto cH
cC:f5=3
goto cD
cA:f6=3
goto cB
cy:f7=4
goto cz
cw:f8=5
goto cx
a3:f9=0
lS=base.B2i32(l9!=5)
if l9!=5{goto cI
}
ga=H&8
cJ:if l9!=5{goto cK
}
gb=H&32
cL:d=f9
cP=gb
gc=ga
goto a4
cI:ga=f9
goto cJ
cK:gb=0
goto cL
a5:cR=gf
goto a6
a7:if h&254!=14{B=base.B2i32(aU<cR)
goto f
}
gh=16
cS=int32(uint32(gh)>>(uint(A)%32))
if int32(uint32(gh)>>(uint(i)%32))==l15{goto cM
}
cN:lW=base.I32_rem_s(l14,cS)
B=base.B2i32(lW+ge<cS)
goto f
cM:if aU==cS{B=1
goto f
}
goto cN
a8:gn=24793232
goto a9
ba:gq=0
goto bb
K:gt=0
if gt<l14{E=gt
goto g
}
cV=1
me= *_i32(a,uint32(l5<<2)+uint32(_consts[32]))
gu=me+l15
mf=int32(*_u8(a,uint32(h)+uint32(_consts[29])))
gv=int32(uint32(mf)>>(uint(i)%32))
if uint32(gv)<=uint32(cV){goto cO
}
gw=gv
cP:if gu<gw{E=cV
goto g
}
cW=int32(*_u8(a,uint32(l1)+uint32(_consts[29])))
gx=cW-1
cX=int32(*_u8(a,uint32(h)+uint32(_consts[30])))
cY=gx&cM>>(uint(cX)%32)
gy=int32(*_u8(a,uint32(h)+uint32(_consts[31])))
gz=gx&cQ>>(uint(gy)%32)
if gz==0{E=base.B2i32(cY<<(uint(cX)%32)>>(uint(i)%32)+gu<int32(uint32(cW)>>(uint(i)%32)))
goto g
}
if cW<=(cY+1)<<(uint(cX)%32){E=0
goto g
}
if gd&254==6{goto cQ
}
gA=24793456
cR:mg= *_i32(a,uint32(h<<2+gA))
gB=int32(int64(cY<<(uint(5-gy)%32))+int64(gz))
mh=base.I32_div_s(gB,int32(8))
mi=int32(*_u8(a,uint32(mg+mh)))
E=int32(uint32(mi)>>(uint(gB&7)%32))&1
goto g
bc:gs=gr
goto bd
cO:gw=cV
goto cP
cQ:gA=24793392
goto cR
be:gD=4064
goto bf
L:gH=0
if am==gH{C=gH
goto N
}
if l16==0{goto cS
}
mo=int32(*_u8(a,uint32(am)+155))
if mo&128!=0{c0=0
goto T
}
gI=0
mp=int32(*_i8(a,uint32(am)+16))
if gI<mp{c0=gI
goto T
}
mq=int32(*_u8(a,uint32(am)+3))
c0=base.B2i32(uint32((mq-9)&255)<3)
T:gJ=c0
cT:C=gJ
goto N
bg:gE=4068
goto bh
bi:mj=int32(*_u8(a,uint32(an)+2))
gG=base.B2i32(uint32((mj-9)&255)<3)
goto bj
cS:mn=int32(*_u8(a,uint32(am)+2))
gJ=base.B2i32(uint32((mn-9)&255)<3)
goto cT
bk:gK=b
goto bl
bm:P=gK
goto bn
bo:gL=c
goto bp
bq:D=gL
goto br
bs:W= *_i32(a,uint32(l0)+uint32(_consts[33]))
c1=int32(128)<<(uint(W-8)%32)
gM=int32(int64(c1)|int64(int32(1)))
aV=0
cU:if aV!=320{goto cV
}
gN=c1-1
aW=0
cW:if aW!=320{goto cX
}
gO=1
c2=l10<<(uint(gO)%32)
if uint32((l6-9)&255)<248{goto cY
}
c3=1
if d<91{c4=c3
c5=c3
c6=0
goto U
}
c4=base.B2i32(uint32(d)<180)
c5=c3
c6=1
U:X=c2-l11<<(uint(gO)%32)
gP=1
Q=l12<<(uint(gP)%32)
aX=c2-2
mr=base.B2i32(l9==5)
if l9==5{goto cZ
}
R=gP
c0:if l9==5{goto c1
}
Y=1
c2:if g|R!=0{goto c3
}
gQ=0
c4:if gQ==0{goto c5
}
k=f+352
if R==0{goto r
}
gT=0
if gT<=P{goto c6
}
gU=gT
c7:dc=gU+b
if 0<e{goto c8
}
if g<=0{goto r
}
mx=int32(*_u16(a,uint32(X)))
dn=dc
do=k
c9:if dn==0{goto r
}
*_u16(a,uint32(do))=uint16(mx)
dn=dn-1
do=do+2
goto c9
cV: *_u16(a,uint32(f+320+aV))=uint16(gM)
aV=aV+2
goto cU
cX: *_u16(a,uint32(aW+f))=uint16(gN)
aW=aW+2
goto cW
cY:c4=H&4
c5=H&16
c6=H&2
goto U
cZ:R=c6
goto c0
c1:Y=c4
goto c2
c3:gQ=Y|e
goto c4
c5:if R!=0{goto da
}
if e<=0{aY=gN
goto C
}
mt=int32(*_u16(a,uint32(aX)))
aY=mt
C:c7=0
if c7<b{goto db
}
gR=c7
dc:c8=Q
c9=c7
dd:if c9==gR{goto a
}
da=c8
db=c
de:if db!=0{goto df
}
gS=1
c8=c8+l13<<(uint(gS)%32)
c9=c9+gS
goto dd
da:if g<=0{aY=gM
goto C
}
ms=int32(*_u16(a,uint32(X)))
aY=ms
goto C
db:gR=b
goto dc
df: *_u16(a,uint32(da))=uint16(aY)
da=da+2
db=db-1
goto de
r:l=f+32
if Y==0{goto s
}
gX=0
if gX<=D{goto dg
}
gY=gX
dh:dp=gY+c
if 0<g{goto di
}
if e<=0{goto s
}
mz=int32(*_u16(a,uint32(aX)))
ds=l
dt=dp
dj:if dt==0{goto s
}
*_u16(a,uint32(ds))=uint16(mz)
ds=ds+2
dt=dt-1
goto dj
c6:gU=c
goto c7
c8:dd=k
de=aX
df=e
dk:if df!=0{goto dl
}
if P<=0{aZ=e
goto V
}
gV=b+P
if gV<e{goto dm
}
dg=gV
dn:dh=1
di=e<<(uint(dh)%32)+f+352
dj=l11*e<<(uint(dh)%32)+c2-2
dk=dg-e
do:if dk==0{aZ=dg
goto V
}
mv=int32(*_u16(a,uint32(dj)))
*_u16(a,uint32(di))=uint16(mv)
di=di+2
dj=dj+l11<<(uint(dh)%32)
dk=dk-1
goto do
dl:mu=int32(*_u16(a,uint32(de)))
*_u16(a,uint32(dd))=uint16(mu)
dd=dd+2
de=de+l11<<1
df=df-1
goto dk
V:if dc<=aZ{goto r
}
gW=k+aZ<<1
mw=int32(*_u16(a,uint32(gW-2)))
dl=gW
dm=dc-aZ
dp:if dm==0{goto r
}
*_u16(a,uint32(dl))=uint16(mw)
dl=dl+2
dm=dm-1
goto dp
dm:dg=e
goto dn
s:if base.B2i32(c5==0)&base.B2i32(l9==5)!=0{goto W
}
mA=base.B2i32(g<=0)
if g<=0{goto X
}
if e<=0{goto X
}
mB=int32(*_u16(a,uint32(X-2)))
ao=mB
D: *_u16(a,uint32(f)+30)=uint16(ao)
*_u16(a,uint32(f)+350)=uint16(ao)
if l9==5{goto W
}
g3=0
if g3<b{goto dq
}
du=g3
dr:dv=f+706
dw=k
dx=du
ds:if dx!=0{goto dt
}
g4=1
dy=c<<(uint(g4)%32)
g5=dy+2
if g5!=0{goto du
}
dv:a1=g4
dw:if b<a1{goto dx
}
dC=66
a2=f+640+a1*dC
g6=a2-dC
a3=1
dy:if a3<=c{goto dz
}
a1=a1+2
goto dw
dg:gY=b
goto dh
di:gZ=g<<1
if gZ!=0{goto dA
}
dB:if 0<D{goto dC
}
a0=aH
dD:if dp<=a0{goto s
}
g2=l+a0<<1
my=int32(*_u16(a,uint32(g2-2)))
dq=g2
dr=dp-a0
dE:if dr==0{goto s
}
*_u16(a,uint32(dq))=uint16(my)
dq=dq+2
dr=dr-1
goto dE
dA:base.MemoryCopy(m,l,X,gZ)
goto dB
dC:g0=D<<1
if g0!=0{goto dF
}
dG:a0=g+D
goto dD
dF:g1=c<<1
base.MemoryCopy(m,l+g1,g1+X,g0)
goto dG
W:if l2==0{goto dH
}
mT=base.B2i32(d==90)
if d==90{goto t
}
if d==180{goto t
}
if Y==0{goto E
}
if R==0{goto E
}
if c+b<24{goto E
}
mU=int32(*_u16(a,uint32(f)+30))
mV=int32(*_u16(a,uint32(f)+32))
mW=int32(*_u16(a,uint32(f+352)))
hh=int32(uint32(mU*6+(mV+mW)*5+8)>>4)
*_u16(a,uint32(f)+30)=uint16(hh)
*_u16(a,uint32(f)+350)=uint16(hh)
E:if g<=0{goto F
}
if Y==0{goto F
}
hi=f+30
if d<90{goto dI
}
hj=0
dJ:a7=g+hj+1
ap=d-90
hk=ap>>31
n=ap^hk-hk
I=c+b
if C==0{goto dK
}
if I<=8{goto dL
}
if uint32(I)<=16{goto dM
}
if uint32(I)<=24{goto dN
}
if ap!=0{goto dO
}
hv=0
dP:u=hv
b:mX=m.G0
a8=mX-272
m.G0=a8
if u==0{goto Y
}
hw=a7<<1
if hw!=0{goto dQ
}
dR:hx=1
if a7<=hx{goto dS
}
hy=a7
dT:hz=1
hA=a7-hz
a9=hz
dG= -1
dU:if a9==hy{goto Y
}
ba= -20
bb=dG
dH=0
dV:if ba!=0{goto dW
}
dJ=1
m0=int32(uint32(dH+8)>>4)
*_u16(a,uint32(hi+a9<<(uint(dJ)%32)))=uint16(m0)
a9=a9+dJ
dG=dG+dJ
goto dU
X:if mA==0{goto dX
}
if e<=0{ao=c1
goto D
}
mD=int32(*_u16(a,uint32(aX)))
ao=mD
goto D
dX:mC=int32(*_u16(a,uint32(X)))
ao=mC
goto D
dq:du=b
goto dr
dt:mE=int32(*_u16(a,uint32(dw)))
*_u16(a,uint32(dv))=uint16(mE)
dv=dv+66
dw=dw+2
dx=dx-1
goto ds
du:base.MemoryCopy(m,f+640,f+30,g5)
goto dv
dx:dz=Q
dA=du
dB=f+708
dY:if dA==0{goto a
}
if dy!=0{goto dZ
}
d0:dz=l13<<1+dz
dA=dA-1
dB=dB+66
goto dY
dZ:base.MemoryCopy(m,dz,dB,dy)
goto d0
dz:dD=a3<<1
a4=dD+g6
mF=int32(*_u16(a,uint32(a4)+6))
mG=int32(*_u16(a,uint32(a4)+4))
mH=int32(*_u16(a,uint32(a4)+2))
mI=int32(*_u16(a,uint32(a4)))
dE=dD-2
mJ=int32(*_u16(a,uint32(a2+dC+dE)))
mK=int32(*_u16(a,uint32(a2+dE)))
mL=int32(*_u16(a,uint32(dE+g6)))
a5= -64
a6=0
d1:if a5==0{goto d2
}
g7=66
S=a5+(l9<<6+24792368)
mM=int32(*_i8(a,uint32(S- -64)))
mN=int32(*_i8(a,uint32(S+65)))
mO=int32(*_i8(a,uint32(S+g7)))
mP=int32(*_i8(a,uint32(S+67)))
mQ=int32(*_i8(a,uint32(S+68)))
mR=int32(*_i8(a,uint32(S+69)))
mS=int32(*_i8(a,uint32(S+70)))
g8=(mM*mL+mN*mI+mO*mH+mP*mG+mQ*mF+mR*mK+mS*mJ+8)>>4
g9=0
if g9<g8{goto d3
}
T=g9
d4:switch W-10{case 0:goto d5
default:case 2:goto d6
}
ha=255
if uint32(ha)<=uint32(T){goto d7
}
hb=T
d8:dF=hb
Z: *_u16(a,uint32(a2+dD+int32(uint32(a6)>>2)*g7+a6&3<<1))=uint16(dF)
a5=a5+8
a6=a6+1
goto d1
d2:a3=a3+4
goto dy
d3:T=g8
goto d4
d6:he=4095
if uint32(he)<=uint32(T){goto d9
}
hf=T
ea:dF=hf
goto Z
d5:hc=1023
if uint32(hc)<=uint32(T){goto eb
}
hd=T
ec:dF=hd
goto Z
d7:hb=ha
goto d8
eb:hd=hc
goto ec
d9:hf=he
goto ea
n:if 89<=uint32(d-1){goto ed
}
in=d
ee:nf=int32(*_i16(a,uint32(in<<1)+uint32(_consts[34])))
Z=nf
ef:if uint32(d-91)<=88{goto eg
}
if uint32(d-181)<=88{goto eh
}
io=1
ei:at=io
ej:if uint32(d-1)<=88{goto ek
}
if uint32(d-91)<=88{goto el
}
if uint32(d-181)<=88{goto em
}
if d!=180{goto en
}
nw= *_i32(a,uint32(l5<<2)+uint32(_consts[35]))
m.T0[nw].(func(*base.Module,int32,int32,int32,int32,int32))(m,Q,l13,l,k,W)
a=m.M
nx=m.ExcPending
if nx!=0{goto j
}
goto a
dH:hg=0
w=hg
s=hg
goto n
t:bh=0
if d==90{F=bh
goto u
}
if uint32(d-130)<4294967217{F=bh
goto u
}
h0=c+b
if C!=0{goto eo
}
dO=17
ep:h1=base.B2i32(h0<dO)
if Y==0{F=h1
goto u
}
if dO<=h0{F=h1
goto u
}
if d<90{goto eq
}
h2=0
er:dP=h2+c
dQ=0
m5=m.G0
K=m5-48
m.G0=K
h3=int32(*_u16(a,uint32(l-2)))
*_u16(a,uint32(K)+2)=uint16(h3)
*_u16(a,uint32(K))=uint16(h3)
if dQ<dP{goto es
}
dR=dQ
et:bi=dQ
dS=dR
eu:if dS!=0{goto ev
}
h4=dP<<1
h5=4
h6=l-2
m7=int32(*_u16(a,uint32(h6+h4)))
*_u16(a,uint32(K+h4+h5))=uint16(m7)
h7=int32(*_u16(a,uint32(K)))
*_u16(a,uint32(l-h5))=uint16(h7)
h8=h7
ar=K|6
bj=h6
dT=dR
ew:if dT==0{goto ex
}
dU=4
h9=int32(*_u16(a,uint32(ar-dU)))
m8=int32(*_u16(a,uint32(ar)))
dV=2
ia=int32(*_u16(a,uint32(ar-dV)))
*_u16(a,uint32(bj+dV))=uint16(ia)
m9=Fn26126(m,((h9+ia)*9-(m8+h8&65535)+8)>>(uint(dU)%32),W)
a=m.M
*_u16(a,uint32(bj))=uint16(m9)
h8=h9
ar=ar+dV
bj=bj+dU
dT=dT-1
goto ew
F:if e<=0{goto t
}
if R==0{goto t
}
hE=f+350
if 180<d{goto ey
}
hF=0
ez:bc=e+hF+1
aq=d-180
hG=aq>>31
o=aq^hG-hG
J=b+c
if C==0{goto eA
}
if J<=8{goto eB
}
if uint32(J)<=16{goto eC
}
if uint32(J)<=24{goto eD
}
if aq!=0{goto eE
}
hR=0
eF:v=hR
c:m1=m.G0
bd=m1-272
m.G0=bd
if v==0{goto aa
}
hS=bc<<1
if hS!=0{goto eG
}
eH:hT=1
if bc<=hT{goto eI
}
hU=bc
eJ:hV=1
hW=bc-hV
be=hV
dK= -1
eK:if be==hU{goto aa
}
bf= -20
bg=dK
dL=0
eL:if bf!=0{goto eM
}
dN=1
m4=int32(uint32(dL+8)>>4)
*_u16(a,uint32(hE+be<<(uint(dN)%32)))=uint16(m4)
be=be+dN
dK=dK+dN
goto eK
dI:hj=b
goto dJ
dK:if I<=8{goto eN
}
if uint32(I)<=12{goto eO
}
if uint32(I)<=16{goto eP
}
if uint32(I)<=24{goto eQ
}
if uint32(I)<=32{goto eR
}
if ap!=0{goto eS
}
hq=0
eT:u=hq
goto b
eN:u=base.B2i32(55<uint32(n))
goto b
eO:u=base.B2i32(39<uint32(n))
goto b
eP:u=base.B2i32(39<uint32(n))
goto b
eQ:if 15<uint32(n){goto eU
}
hl=base.B2i32(7<uint32(n))
eV:if 31<uint32(n){goto eW
}
hm=hl
eX:u=hm
goto b
eU:hl=2
goto eV
eW:hm=3
goto eX
eR:hn=3
if uint32(hn)<uint32(n){goto eY
}
ho=base.B2i32(ap!=0)
eZ:if 31<uint32(n){goto e0
}
hp=ho
e1:u=hp
goto b
eY:ho=2
goto eZ
e0:hp=hn
goto e1
eS:hq=3
goto eT
dL:if 63<uint32(n){goto e2
}
hr=base.B2i32(39<uint32(n))
e3:u=hr
goto b
e2:hr=2
goto e3
dM:if 47<uint32(n){goto e4
}
hs=base.B2i32(19<uint32(n))
e5:u=hs
goto b
e4:hs=2
goto e5
dN:ht=3
if uint32(ht)<uint32(n){goto e6
}
hu=0
e7:u=hu
goto b
e6:hu=ht
goto e7
dO:hv=3
goto dP
Y:m.G0=a8+272
goto F
dQ:base.MemoryCopy(m,a8,hi,hw)
goto dR
dS:hy=hx
goto dT
dW:mY= *_i32(a,uint32(ba+(u*20+24792848)))
hB=0
if hB<bb{goto e8
}
dI=hB
e9:if dI<hA{goto fa
}
hC=hA
fb:hD=1
mZ=int32(*_u16(a,uint32(a8+hC<<(uint(hD)%32))))
ba=ba+4
bb=bb+hD
dH=dH+mY*mZ
goto dV
e8:dI=bb
goto e9
fa:hC=dI
goto fb
ey:hF=c
goto ez
eA:if J<=8{goto fc
}
if uint32(J)<=12{goto fd
}
if uint32(J)<=16{goto fe
}
if uint32(J)<=24{goto ff
}
if uint32(J)<=32{goto fg
}
if aq!=0{goto fh
}
hM=0
fi:v=hM
goto c
fc:v=base.B2i32(55<uint32(o))
goto c
fd:v=base.B2i32(39<uint32(o))
goto c
fe:v=base.B2i32(39<uint32(o))
goto c
ff:if 15<uint32(o){goto fj
}
hH=base.B2i32(7<uint32(o))
fk:if 31<uint32(o){goto fl
}
hI=hH
fm:v=hI
goto c
fj:hH=2
goto fk
fl:hI=3
goto fm
fg:hJ=3
if uint32(hJ)<uint32(o){goto fn
}
hK=base.B2i32(aq!=0)
fo:if 31<uint32(o){goto fp
}
hL=hK
fq:v=hL
goto c
fn:hK=2
goto fo
fp:hL=hJ
goto fq
fh:hM=3
goto fi
eB:if 63<uint32(o){goto fr
}
hN=base.B2i32(39<uint32(o))
fs:v=hN
goto c
fr:hN=2
goto fs
eC:if 47<uint32(o){goto ft
}
hO=base.B2i32(19<uint32(o))
fu:v=hO
goto c
ft:hO=2
goto fu
eD:hP=3
if uint32(hP)<uint32(o){goto fv
}
hQ=0
fw:v=hQ
goto c
fv:hQ=hP
goto fw
eE:hR=3
goto eF
aa:m.G0=bd+272
goto t
eG:base.MemoryCopy(m,bd,hE,hS)
goto eH
eI:hU=hT
goto eJ
eM:m2= *_i32(a,uint32(bf+(v*20+24792848)))
hX=0
if hX<bg{goto fx
}
dM=hX
fy:if dM<hW{goto fz
}
hY=hW
fA:hZ=1
m3=int32(*_u16(a,uint32(bd+hY<<(uint(hZ)%32))))
bf=bf+4
bg=bg+hZ
dL=dL+m2*m3
goto eL
fx:dM=bg
goto fy
fz:hY=dM
goto fA
u:if d==180{w=bh
s=F
goto n
}
if uint32(d-220)<4294967217{w=bh
s=F
goto n
}
ib=c+b
if C!=0{goto fB
}
dW=17
fC:ic=base.B2i32(ib<dW)
if R==0{w=ic
s=F
goto n
}
if dW<=ib{w=ic
s=F
goto n
}
if 180<d{goto fD
}
id=0
fE:dX=id+b
dY=0
na=m.G0
L=na-48
m.G0=L
ie=int32(*_u16(a,uint32(k-2)))
*_u16(a,uint32(L)+2)=uint16(ie)
*_u16(a,uint32(L))=uint16(ie)
if dY<dX{goto fF
}
dZ=dY
fG:bk=dY
d0=dZ
fH:if d0!=0{goto fI
}
ig=dX<<1
ih=4
ii=k-2
nc=int32(*_u16(a,uint32(ii+ig)))
*_u16(a,uint32(L+ig+ih))=uint16(nc)
ij=int32(*_u16(a,uint32(L)))
*_u16(a,uint32(k-ih))=uint16(ij)
ik=ij
as=L|6
bl=ii
d1=dZ
fJ:if d1==0{goto fK
}
d2=4
il=int32(*_u16(a,uint32(as-d2)))
nd=int32(*_u16(a,uint32(as)))
d3=2
im=int32(*_u16(a,uint32(as-d3)))
*_u16(a,uint32(bl+d3))=uint16(im)
ne=Fn26126(m,((il+im)*9-(nd+ik&65535)+8)>>(uint(d2)%32),W)
a=m.M
*_u16(a,uint32(bl))=uint16(ne)
ik=il
as=as+d3
bl=bl+d2
d1=d1-1
goto fJ
eo:dO=9
goto ep
eq:h2=b
goto er
fL:F=1
goto u
es:dR=dP
goto et
ex:m.G0=K+48
goto fL
ev:m6=int32(*_u16(a,uint32(l+bi)))
*_u16(a,uint32(bi+K+4))=uint16(m6)
bi=bi+2
dS=dS-1
goto eu
fB:dW=9
goto fC
fD:id=c
goto fE
fM:w=1
s=F
goto n
fF:dZ=dX
goto fG
fK:m.G0=L+48
goto fM
fI:nb=int32(*_u16(a,uint32(k+bk)))
*_u16(a,uint32(bk+L+4))=uint16(nb)
bk=bk+2
d0=d0-1
goto fH
ed:if 88<uint32(d-91){Z=1
goto ef
}
in=180-d
goto ee
eg:ng=int32(*_i16(a,uint32(d<<1)+uint32(_consts[36])))
at=ng
goto ej
eh:nh=int32(*_i16(a,uint32((270-d)<<1)+uint32(_consts[34])))
io=nh
goto ei
ek:d4=0
if d4<b{goto fN
}
ip=d4
fO:iq=0
if iq<c{goto fP
}
ir=iq
fQ:au=1
is=au<<(uint(s)%32)
d5=(c+b-au)<<(uint(s)%32)
it=l+d5<<(uint(au)%32)
bm=Q
bn=Z
bo=d4
fR:if ip==bo{goto ab
}
d6=bn>>(uint(6-s)%32)
if d5<=d6{goto fS
}
iv=1
iw=int32(uint32(bn<<(uint(s)%32))>>(uint(iv)%32))&31
eb=ir
ec=bm
ed=d6
bp=l+d6<<(uint(iv)%32)
fT:if eb!=0{goto fU
}
bm=bm+l13<<(uint(au)%32)
bn=Z+bn
bo=bo+1
goto fR
fN:ip=b
goto fO
fP:ir=c
goto fQ
ab:goto a
fS:d7=bm
d8=bo
fV:if b<=d8{goto ab
}
ni=int32(*_u16(a,uint32(it)))
d9=d7
ea=c
fW:if ea==0{iu=1
d7=d7+l13<<(uint(iu)%32)
d8=d8+iu
goto fV
}
*_u16(a,uint32(d9))=uint16(ni)
d9=d9+2
ea=ea-1
goto fW
fU:if ed<d5{goto fX
}
nl=int32(*_u16(a,uint32(it)))
ix=nl
fY: *_u16(a,uint32(ec))=uint16(ix)
eb=eb-1
ec=ec+2
ed=int32(int64(ed)+int64(is))
bp=is<<(uint(au)%32)+bp
goto fT
fX:nj=int32(*_u16(a,uint32(bp)))
nk=int32(*_u16(a,uint32(bp+2)))
ix=int32(uint32((32-iw)*nj+iw*nk+16)>>5)
goto fY
el:bq=0
if bq<b{goto fZ
}
iy=bq
f0:iz=0
if iz<c{goto f1
}
iA=iz
f2:iB=0
iC=6
ee=Q
ef=iB-Z
br=bq
eg=bq
f3:if br!=iy{goto f4
}
goto a
fZ:iy=b
goto f0
f1:iA=c
goto f2
f4:iD=int32(uint32(Z*(br^-1)<<(uint(s)%32))>>1)&31
eh=ef
bs=iB-at
ei=ee
ej=iA
f5:if ej==0{ee=ee+l13<<1
ef=ef-Z
br=br+1
eg=eg- -64
goto f3
}
iE=eh>>(uint(iC-s)%32)
if int32(-1)<<(uint(s)%32)<=iE{goto f6
}
iG=1
iH=k+(bs+eg)>>(uint(iC-w)%32)<<(uint(iG)%32)
nn=int32(*_u16(a,uint32(iH)))
iI=int32(uint32(bs<<(uint(w)%32))>>(uint(iG)%32))&31
iJ=iI
iK=iH
iL=nn*(32-iI)
f7:iM=2
no=int32(*_u16(a,uint32(iK+iM)))
np=int32(uint32(iL+iJ*no+16)>>5)
*_u16(a,uint32(ei))=uint16(np)
eh=eh- -64
bs=bs-at
ei=ei+iM
ej=ej-1
goto f5
f6:iF=l+iE<<1
nm=int32(*_u16(a,uint32(iF)))
iJ=iD
iK=iF
iL=(32-iD)*nm
goto f7
em:ek=0
if ek<c{goto f8
}
iN=ek
f9:iO=0
if iO<b{goto ga
}
iP=iO
gb:av=1
iQ=l13<<(uint(av)%32)
iR=av<<(uint(w)%32)
iS=(c+b-av)<<(uint(w)%32)
el=Q
em=ek
bt=at
gc:if iN!=em{goto gd
}
goto a
f8:iN=c
goto f9
ga:iP=b
goto gb
gd:iT=bt>>(uint(6-w)%32)
iU=1
iV=int32(uint32(bt<<(uint(w)%32))>>(uint(iU)%32))&31
bu=el
bv=0
en=iT
bw=k+iT<<(uint(iU)%32)
ge:if iP==bv{goto gf
}
if en<iS{goto gg
}
eo=bu
ep=bv
gh:if!(b<=ep){nt=int32(*_u16(a,uint32(k+iS<<(uint(av)%32))))
*_u16(a,uint32(eo))=uint16(nt)
eo=iQ+eo
ep=ep+1
goto gh
}
gf:el=el+2
em=em+1
bt=at+bt
goto gc
gg:nq=int32(*_u16(a,uint32(bw)))
nr=int32(*_u16(a,uint32(bw+2)))
ns=int32(uint32((32-iV)*nq+iV*nr+16)>>5)
*_u16(a,uint32(bu))=uint16(ns)
bu=iQ+bu
bv=bv+1
en=int32(int64(iR)+int64(en))
bw=iR<<(uint(av)%32)+bw
goto ge
en:if d!=90{goto a
}
nu= *_i32(a,uint32(l5<<2)+uint32(_consts[37]))
m.T0[nu].(func(*base.Module,int32,int32,int32,int32,int32))(m,Q,l13,l,k,W)
a=m.M
nv=m.ExcPending
if nv!=0{goto j
}
goto a
bt:eq=H&4
er=H&16
es=H&2
goto O
bu:iX=1
eq=iX
er=iX
es=0
goto O
bv:U=es
goto bw
bx:ab=eq
goto by
bz:iZ=ab|e
goto bA
bB:if U!=0{goto gi
}
if e<=0{by=127
goto G
}
nA=int32(*_u8(a,uint32(bx)))
by=nA
G:i0=0
if i0<b{goto gj
}
i1=i0
gk:et=l12
eu=i1
gl:if eu==0{goto a
}
if c!=0{goto gm
}
gn:et=et+l13
eu=eu-1
goto gl
gi:if g<=0{by=129
goto G
}
nz=int32(*_u8(a,uint32(aa)))
by=nz
goto G
gj:i1=b
goto gk
gm:base.MemoryFill(m,et,by,c)
goto gn
bC:i2=c
goto bD
bE:ew=bx
bA=ev
gp:if bA!=e{goto gq
}
if P<=0{bB=e
goto ac
}
i3=b+P
if i3<e{goto gr
}
ex=i3
gs:ey=e+f+656
ez=l11*e+l10-1
eA=ex-e
gt:if eA==0{bB=ex
goto ac
}
nC=int32(*_u8(a,uint32(ez)))
*_u8(a,uint32(ey))=uint8(nC)
i4=1
ey=ey+i4
ez=l11+ez
eA=eA-i4
goto gt
gq:nB=int32(*_u8(a,uint32(ew)))
*_u8(a,uint32(p+bA))=uint8(nB)
ew=ew+l11
bA=bA+1
goto gp
ac:if bz<=bB{goto l
}
i5=bz-bB
if i5==0{goto l
}
i6=p+bB
nD=int32(*_u8(a,uint32(i6-1)))
base.MemoryFill(m,i6,nD,i5)
goto l
gr:ex=e
goto gs
bF:i8=b
goto bG
bH:if g!=0{goto gu
}
gv:if 0<D{goto gw
}
bD=aH
gx:if bC<=bD{goto m
}
i9=bC-bD
if i9==0{goto m
}
ja=j+bD
nF=int32(*_u8(a,uint32(ja-1)))
base.MemoryFill(m,ja,nF,i9)
goto m
gu:base.MemoryCopy(m,j,aa,g)
goto gv
gw:if D!=0{goto gy
}
gz:bD=g+D
goto gx
gy:base.MemoryCopy(m,j+c,c+aa,D)
goto gz
P:if l2==0{goto gA
}
n1=base.B2i32(d==90)
if d==90{goto v
}
if d==180{goto v
}
if ab==0{goto H
}
if U==0{goto H
}
if c+b<24{goto H
}
n2=int32(*_u8(a,uint32(f)+335))
n3=int32(*_u8(a,uint32(f)+336))
n4=int32(*_u8(a,uint32(f+656)))
jl=int32(uint32(n2*6+(n3+n4)*5+8)>>4)
*_u8(a,uint32(f)+335)=uint8(jl)
*_u8(a,uint32(f)+655)=uint8(jl)
H:if g<=0{goto I
}
if ab==0{goto I
}
jm=f+320|15
if d<90{goto gB
}
jn=0
gC:ax=g+jn+1
ay=d-90
jo=ay>>31
q=ay^jo-jo
N=c+b
if C==0{goto gD
}
if N<=8{goto gE
}
if uint32(N)<=16{goto gF
}
if uint32(N)<=24{goto gG
}
if ay!=0{goto gH
}
jz=0
gI:x=jz
d:n5=m.G0
bK=n5-144
m.G0=bK
if x==0{goto ad
}
if ax!=0{goto gJ
}
gK:jA=1
if ax<=jA{goto gL
}
jB=ax
gM:jC=1
jD=ax-jC
bL=jC
eM= -1
gN:if bL==jB{goto ad
}
bM= -20
bN=eM
eN=0
gO:if bM!=0{goto gP
}
n8=int32(uint32(eN+8)>>4)
*_u8(a,uint32(jm+bL))=uint8(n8)
jG=1
bL=bL+jG
eM=eM+jG
goto gN
Q:if nH==0{goto gQ
}
if e<=0{aw=128
goto x
}
nK=int32(*_u8(a,uint32(bx)))
aw=nK
goto x
gQ:nJ=int32(*_u8(a,uint32(aa)))
aw=nJ
goto x
bI:eC=eB
goto bJ
bL:nM=int32(*_u8(a,uint32(eE)))
*_u8(a,uint32(eF))=uint8(nM)
jd=1
eD=eD-jd
eE=eE+jd
eF=eF+33
goto bK
bM:base.MemoryCopy(m,ac,j-1,jf)
goto bN
gR:m.G0=ac+1104
goto a
bP:eG=ac+34
eH=l12
eI=eC
gS:if eI==0{goto gR
}
if bE!=0{goto gT
}
gU:eG=eG+33
eH=eH+l13
eI=eI-1
goto gS
gT:base.MemoryCopy(m,eH,eG,bE)
goto gU
bR:bH=jg+ad
nN=int32(*_u8(a,uint32(bH)+3))
nO=int32(*_u8(a,uint32(bH)+2))
nP=int32(*_u8(a,uint32(bH)+1))
nQ=int32(*_u8(a,uint32(bH)))
eK=ad-1
nR=int32(*_u8(a,uint32(bG+eJ+eK)))
nS=int32(*_u8(a,uint32(eK+bG)))
nT=int32(*_u8(a,uint32(eK+jg)))
bI= -64
bJ=0
gV:if bI==0{ad=ad+4
goto bQ
}
V=bI+(l9<<6+24792368)
nU=int32(*_i8(a,uint32(V- -64)))
nV=int32(*_i8(a,uint32(V+65)))
nW=int32(*_i8(a,uint32(V+66)))
nX=int32(*_i8(a,uint32(V+67)))
nY=int32(*_i8(a,uint32(V+68)))
nZ=int32(*_i8(a,uint32(V+69)))
n0=int32(*_i8(a,uint32(V+70)))
jh=(nU*nT+nV*nQ+nW*nP+nX*nO+nY*nN+nZ*nS+n0*nR+8)>>4
ji=0
if ji<jh{goto gW
}
eL=ji
gX:if 255<=eL{goto gY
}
jj=eL
gZ: *_u8(a,uint32(bG+ad+int32(uint32(bJ)>>2)*33+bJ&3))=uint8(jj)
bI=bI+8
bJ=bJ+1
goto gV
gW:eL=jh
goto gX
gY:jj=255
goto gZ
o:if 89<=uint32(d-1){goto g0
}
ky=d
g1:ol=int32(*_i16(a,uint32(ky<<1)+uint32(_consts[34])))
ag=ol
g2:if uint32(d-91)<=88{goto g3
}
if uint32(d-181)<=88{goto g4
}
kz=1
g5:aF=kz
g6:if uint32(d-1)<=88{goto g7
}
if uint32(d-91)<=88{goto g8
}
if uint32(d-181)<=88{goto g9
}
if d!=180{goto ha
}
oC= *_i32(a,uint32(l5<<2)+uint32(_consts[38]))
m.T0[oC].(func(*base.Module,int32,int32,int32,int32))(m,l12,l13,j,p)
a=m.M
oD=m.ExcPending
if oD!=0{goto j
}
goto a
gA:jk=0
t=jk
z=jk
goto o
v:bS=0
if d==90{G=bS
goto w
}
if uint32(d-130)<4294967217{G=bS
goto w
}
j2=c+b
if C!=0{goto hb
}
eS=17
hc:j3=base.B2i32(j2<eS)
if ab==0{G=j3
goto w
}
if eS<=j2{G=j3
goto w
}
if d<90{goto hd
}
j4=0
he:bT=j4+c
eT=0
od=m.G0
ae=od-32
j5=int32(*_u8(a,uint32(j-1)))
*_u8(a,uint32(ae)+1)=uint8(j5)
*_u8(a,uint32(ae))=uint8(j5)
if eT<bT{goto hf
}
eU=eT
hg:aB=eT
hh:if aB==eU{goto hi
}
og=int32(*_u8(a,uint32(j+aB)))
*_u8(a,uint32(aB+ae+2))=uint8(og)
aB=aB+1
goto hh
I:if e<=0{goto v
}
if U==0{goto v
}
jH=f+640|15
if 180<d{goto hj
}
jI=0
hk:az=e+jI+1
aA=d-180
jJ=aA>>31
r=aA^jJ-jJ
O=b+c
if C==0{goto hl
}
if O<=8{goto hm
}
if uint32(O)<=16{goto hn
}
if uint32(O)<=24{goto ho
}
if aA!=0{goto hp
}
jU=0
hq:y=jU
e:n9=m.G0
bO=n9-144
m.G0=bO
if y==0{goto ae
}
if az!=0{goto hr
}
hs:jV=1
if az<=jV{goto ht
}
jW=az
hu:jX=1
jY=az-jX
bP=jX
eP= -1
hv:if bP==jW{goto ae
}
bQ= -20
bR=eP
eQ=0
hw:if bQ!=0{goto hx
}
oc=int32(uint32(eQ+8)>>4)
*_u8(a,uint32(jH+bP))=uint8(oc)
j1=1
bP=bP+j1
eP=eP+j1
goto hv
gB:jn=b
goto gC
gD:if N<=8{goto hy
}
if uint32(N)<=12{goto hz
}
if uint32(N)<=16{goto hA
}
if uint32(N)<=24{goto hB
}
if uint32(N)<=32{goto hC
}
if ay!=0{goto hD
}
ju=0
hE:x=ju
goto d
hy:x=base.B2i32(55<uint32(q))
goto d
hz:x=base.B2i32(39<uint32(q))
goto d
hA:x=base.B2i32(39<uint32(q))
goto d
hB:if 15<uint32(q){goto hF
}
jp=base.B2i32(7<uint32(q))
hG:if 31<uint32(q){goto hH
}
jq=jp
hI:x=jq
goto d
hF:jp=2
goto hG
hH:jq=3
goto hI
hC:jr=3
if uint32(jr)<uint32(q){goto hJ
}
js=base.B2i32(ay!=0)
hK:if 31<uint32(q){goto hL
}
jt=js
hM:x=jt
goto d
hJ:js=2
goto hK
hL:jt=jr
goto hM
hD:ju=3
goto hE
gE:if 63<uint32(q){goto hN
}
jv=base.B2i32(39<uint32(q))
hO:x=jv
goto d
hN:jv=2
goto hO
gF:if 47<uint32(q){goto hP
}
jw=base.B2i32(19<uint32(q))
hQ:x=jw
goto d
hP:jw=2
goto hQ
gG:jx=3
if uint32(jx)<uint32(q){goto hR
}
jy=0
hS:x=jy
goto d
hR:jy=jx
goto hS
gH:jz=3
goto gI
ad:m.G0=bK+144
goto I
gJ:base.MemoryCopy(m,bK,jm,ax)
goto gK
gL:jB=jA
goto gM
gP:n6= *_i32(a,uint32(bM+(x*20+24792848)))
jE=0
if jE<bN{goto hT
}
eO=jE
hU:if eO<jD{goto hV
}
jF=jD
hW:n7=int32(*_u8(a,uint32(bK+jF)))
bM=bM+4
bN=bN+1
eN=eN+n6*n7
goto gO
hT:eO=bN
goto hU
hV:jF=eO
goto hW
hj:jI=c
goto hk
hl:if O<=8{goto hX
}
if uint32(O)<=12{goto hY
}
if uint32(O)<=16{goto hZ
}
if uint32(O)<=24{goto h0
}
if uint32(O)<=32{goto h1
}
if aA!=0{goto h2
}
jP=0
h3:y=jP
goto e
hX:y=base.B2i32(55<uint32(r))
goto e
hY:y=base.B2i32(39<uint32(r))
goto e
hZ:y=base.B2i32(39<uint32(r))
goto e
h0:if 15<uint32(r){goto h4
}
jK=base.B2i32(7<uint32(r))
h5:if 31<uint32(r){goto h6
}
jL=jK
h7:y=jL
goto e
h4:jK=2
goto h5
h6:jL=3
goto h7
h1:jM=3
if uint32(jM)<uint32(r){goto h8
}
jN=base.B2i32(aA!=0)
h9:if 31<uint32(r){goto ia
}
jO=jN
ib:y=jO
goto e
h8:jN=2
goto h9
ia:jO=jM
goto ib
h2:jP=3
goto h3
hm:if 63<uint32(r){goto ic
}
jQ=base.B2i32(39<uint32(r))
id:y=jQ
goto e
ic:jQ=2
goto id
hn:if 47<uint32(r){goto ie
}
jR=base.B2i32(19<uint32(r))
ig:y=jR
goto e
ie:jR=2
goto ig
ho:jS=3
if uint32(jS)<uint32(r){goto ih
}
jT=0
ii:y=jT
goto e
ih:jT=jS
goto ii
hp:jU=3
goto hq
ae:m.G0=bO+144
goto v
hr:base.MemoryCopy(m,bO,jH,az)
goto hs
ht:jW=jV
goto hu
hx:oa= *_i32(a,uint32(bQ+(y*20+24792848)))
jZ=0
if jZ<bR{goto ij
}
eR=jZ
ik:if eR<jY{goto il
}
j0=jY
im:ob=int32(*_u8(a,uint32(bO+j0)))
bQ=bQ+4
bR=bR+1
eQ=eQ+oa*ob
goto hw
ij:eR=bR
goto ik
il:j0=eR
goto im
w:if d==180{t=G
z=bS
goto o
}
if uint32(d-220)<4294967217{t=G
z=bS
goto o
}
ki=c+b
if C!=0{goto in
}
eX=17
io:kj=base.B2i32(ki<eX)
if U==0{t=G
z=kj
goto o
}
if eX<=ki{t=G
z=kj
goto o
}
if 180<d{goto ip
}
kk=0
iq:bV=kk+b
eY=0
oh=m.G0
af=oh-32
kl=int32(*_u8(a,uint32(p-1)))
*_u8(a,uint32(af)+1)=uint8(kl)
*_u8(a,uint32(af))=uint8(kl)
if eY<bV{goto ir
}
eZ=eY
is:aD=eY
it:if aD==eZ{goto iu
}
ok=int32(*_u8(a,uint32(p+aD)))
*_u8(a,uint32(aD+af+2))=uint8(ok)
aD=aD+1
goto it
hb:eS=9
goto hc
hd:j4=b
goto he
iv:G=1
goto w
hf:eU=bT
goto hg
hi:j6=2
j7=j-1
oe=int32(*_u8(a,uint32(j7+bT)))
*_u8(a,uint32(bT+ae+j6))=uint8(oe)
j8=int32(*_u8(a,uint32(ae)))
*_u8(a,uint32(j-j6))=uint8(j8)
j9=j8
aC=ae|3
eV=eU
bU=j7
iw:if eV==0{goto iv
}
ka=1
kb=int32(*_u8(a,uint32(aC-ka)))
*_u8(a,uint32(bU+ka))=uint8(kb)
kc=255
kd=int32(*_u8(a,uint32(aC-2)))
of=int32(*_u8(a,uint32(aC)))
ke=((kb+kd)*9-(of+j9&kc)+8)>>4
kf=0
if kf<ke{goto ix
}
eW=kf
iy:if 255<=eW{goto iz
}
kg=eW
iA: *_u8(a,uint32(bU))=uint8(kg)
kh=1
j9=kd
aC=aC+kh
eV=eV-kh
bU=bU+2
goto iw
ix:eW=ke
goto iy
iz:kg=kc
goto iA
in:eX=9
goto io
ip:kk=c
goto iq
iB:t=G
z=1
goto o
ir:eZ=bV
goto is
iu:km=2
kn=p-1
oi=int32(*_u8(a,uint32(kn+bV)))
*_u8(a,uint32(bV+af+km))=uint8(oi)
ko=int32(*_u8(a,uint32(af)))
*_u8(a,uint32(p-km))=uint8(ko)
kp=ko
aE=af|3
e0=eZ
bW=kn
iC:if e0==0{goto iB
}
kq=1
kr=int32(*_u8(a,uint32(aE-kq)))
*_u8(a,uint32(bW+kq))=uint8(kr)
ks=255
kt=int32(*_u8(a,uint32(aE-2)))
oj=int32(*_u8(a,uint32(aE)))
ku=((kr+kt)*9-(oj+kp&ks)+8)>>4
kv=0
if kv<ku{goto iD
}
e1=kv
iE:if 255<=e1{goto iF
}
kw=e1
iG: *_u8(a,uint32(bW))=uint8(kw)
kx=1
kp=kt
aE=aE+kx
e0=e0-kx
bW=bW+2
goto iC
iD:e1=ku
goto iE
iF:kw=ks
goto iG
g0:if 88<uint32(d-91){ag=1
goto g2
}
ky=180-d
goto g1
g3:om=int32(*_i16(a,uint32(d<<1)+uint32(_consts[36])))
aF=om
goto g6
g4:on=int32(*_i16(a,uint32((270-d)<<1)+uint32(_consts[34])))
kz=on
goto g5
g7:e2=0
if e2<b{goto iH
}
kA=e2
iI:kB=0
if kB<c{goto iJ
}
kC=kB
iK:kD=1
e3=(c+b-kD)<<(uint(t)%32)
kE=int32(int64(j)+int64(e3))
bX=ag
bY=l12
bZ=e2
iL:if kA==bZ{goto af
}
kF=bX>>(uint(6-t)%32)
if e3<=kF{goto iM
}
kG=int32(uint32(bX<<(uint(t)%32))>>1)&31
b0=0
b1=kF
iN:if kC!=b0{goto iO
}
bX=bX+ag
bY=bY+l13
bZ=bZ+1
goto iL
iH:kA=b
goto iI
iJ:kC=c
goto iK
af:goto a
iM:e4=bY
e5=bZ
iP:if b<=e5{goto af
}
if c!=0{goto iQ
}
iR:e4=e4+l13
e5=e5+1
goto iP
iQ:oo=int32(*_u8(a,uint32(kE)))
base.MemoryFill(m,e4,oo,c)
goto iR
iO:if b1<e3{goto iS
}
or=int32(*_u8(a,uint32(kE)))
kI=or
iT: *_u8(a,uint32(bY+b0))=uint8(kI)
b0=b0+1
b1=int32(int64(kD<<(uint(t)%32))+int64(b1))
goto iN
iS:kH=b1+j
op=int32(*_u8(a,uint32(kH)))
oq=int32(*_u8(a,uint32(kH+1)))
kI=int32(uint32((32-kG)*op+kG*oq+16)>>5)
goto iT
g8:b2=0
if b2<b{goto iU
}
kJ=b2
iV:kK=0
if kK<c{goto iW
}
kL=kK
iX:kM=0
kN=6
e6=kM-ag
e7=l12
b3=b2
e8=b2
iY:if kJ!=b3{goto iZ
}
goto a
iU:kJ=b
goto iV
iW:kL=c
goto iX
iZ:kO=int32(uint32(ag*(b3^-1)<<(uint(t)%32))>>1)&31
e9=e6
b4=kM-aF
b5=0
i0:if kL==b5{goto i1
}
kP=e9>>(uint(kN-t)%32)
if int32(-1)<<(uint(t)%32)<=kP{goto i2
}
kR=p+(b4+e8)>>(uint(kN-z)%32)
ot=int32(*_u8(a,uint32(kR)))
kS=int32(uint32(b4<<(uint(z)%32))>>1)&31
kT=kS
kU=kR
kV=ot*(32-kS)
i3:kW=1
ou=int32(*_u8(a,uint32(kU+kW)))
ov=int32(uint32(kV+kT*ou+16)>>5)
*_u8(a,uint32(e7+b5))=uint8(ov)
e9=e9- -64
b4=b4-aF
b5=b5+kW
goto i0
i1:e6=e6-ag
e7=e7+l13
b3=b3+1
e8=e8- -64
goto iY
i2:kQ=j+kP
os=int32(*_u8(a,uint32(kQ)))
kT=kO
kU=kQ
kV=(32-kO)*os
goto i3
g9:fa=0
if fa<c{goto i4
}
kX=fa
i5:kY=0
if kY<b{goto i6
}
kZ=kY
i7:k0=1
k1=(c+b-k0)<<(uint(z)%32)
fb=fa
fc=l12
b6=aF
i8:if kX!=fb{goto i9
}
goto a
i4:kX=c
goto i5
i6:kZ=b
goto i7
i9:k2=int32(uint32(b6<<(uint(z)%32))>>1)&31
b7=fc
b8=0
b9=b6>>(uint(6-z)%32)
ja:if kZ==b8{goto jb
}
if b9<k1{goto jc
}
fd=b7
fe=b8
jd:if!(b<=fe){oz=int32(*_u8(a,uint32(int32(int64(p)+int64(k1)))))
*_u8(a,uint32(fd))=uint8(oz)
fd=fd+l13
fe=fe+1
goto jd
}
jb:k5=1
fb=fb+k5
fc=fc+k5
b6=aF+b6
goto i8
jc:k3=p+b9
ow=int32(*_u8(a,uint32(k3)))
k4=1
ox=int32(*_u8(a,uint32(k3+k4)))
oy=int32(uint32((32-k2)*ow+k2*ox+16)>>5)
*_u8(a,uint32(b7))=uint8(oy)
b7=b7+l13
b8=b8+k4
b9=int32(int64(k0<<(uint(z)%32))+int64(b9))
goto ja
ha:if d!=90{goto a
}
oA= *_i32(a,uint32(l5<<2)+uint32(_consts[39]))
m.T0[oA].(func(*base.Module,int32,int32,int32,int32))(m,l12,l13,j,p)
a=m.M
oB=m.ExcPending
if oB!=0{goto j
}
goto a
aE:k7=b
goto aF
aG:k9=c
goto aH
aK:oE=int32(*_u8(a,uint32(fj)))
fl=1
oF=int32(*_u16(a,uint32(fp+oE<<(uint(fl)%32))))
*_u16(a,uint32(fi))=uint16(oF)
fi=fi+2
fj=fj+fl
fk=fk-fl
goto aJ
}
func Fn27564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bG,ni,d,nj,nk,fi,c,nl,nm,D,fj,fk,nn,no,np,fl int32
var nq,nr,fm,fn,bH,ns,bI,fo,fp,bJ,fq,fr,fs,nt,nu,nv int32
var ft,fu,nw,bK,af,t,nx,ny,fv,nz,nA,nB,nC,nD,nE,fw int32
var nF,fx,fy,bL,bM,nG,fz,fA,fB,bN,bO,aH,bP,bQ,bR,b int32
var u,bS,bT,nH,fC,nI,nJ,nK,nL,bU,fD,nM,nN,nO,fE,fF int32
var nP,nQ,nR,nS,nT,fG,fH,nU,nV,bV,fI,bW,nW,fJ,nX,fK int32
var nY,nZ,bX,fL,fM,fN,fO,fP,fQ,n0,fR,n1,n2,aI,fS,n3 int32
var fT,bY,fU,fV,fW,n4,fX,n5,n6,bZ,fY,fZ,f0,f1,f2,f3 int32
var n7,f4,n8,n9,aJ,f5,oa,b0,f6,ob,f7,f8,oc,f9,od,oe int32
var b1,ga,gb,gc,gd,ge,gf,of,gg,og,oh,aK,gh,oi,gi,oj int32
var gj,g,b2,b3,b4,gk,ok,ol,om,on,oo,gl,gm,op,gn,oq int32
var or,b5,gp,gq,gr,gs,gt,gu,os,gv,ot,ou,aL,gw,ov,E int32
var ow,ox,oy,oz,gx,oA,gy,gz,oB,aM,gA,oC,oD,gB,gC,b6 int32
var gD,gE,b7,gF,gG,oE,gH,gI,b8,gJ,gK,b9,ca,cb,cc,cd int32
var ce,gL,gM,gN,gO,gP,oF,F,oG,oH,oI,oJ,oK,oL,ag,oM int32
var gQ,cf,gR,cg,gS,gT,aN,ah,ch,ci,cj,ck,cl,oN,oO,gU int32
var ai,gV,gW,gX,gY,oP,oQ,oR,gZ,oS,oT,oU,oV,oW,oX,oY int32
var oZ,aO,cm,o0,o1,o2,o3,o4,o5,o6,o7,o8,o9,g0,g1,pa int32
var cn,pb,aj,g2,g3,pc,co,g4,g5,pd,pe,g6,aP,g7,pf,g8 int32
var g9,ha,hb,hc,pg,ph,pi,pj,h,aQ,pk,aR,pl,pm,pn,po int32
var pp,cp,hd,he,pq,aS,hf,cq,pr,G,H,ps,pt,cr,pu,cs int32
var pv,ak,ct,cu,pw,px,py,pz,pA,pB,pC,pD,cv,hg,hh,cw int32
var hi,pE,hj,hk,pF,pG,pH,pI,cx,hl,hm,cy,hn,pJ,ho,hp int32
var pK,hq,cz,hr,hs,pL,ht,hu,hv,hw,pM,cA,pN,pO,hx,hy int32
var hz,pP,aT,pQ,cB,pR,pS,hA,hB,hC,pT,hD,cC,hE,pU,aU int32
var pV,hF,pW,pX,pY,pZ,p0,p1,p2,p3,hG,hH,p4,p5,p6,aV int32
var p7,p8,p9,qa,qb,qc,hI,qd,qe,v,qf,qg,hJ,hK,cD,hL int32
var hM,cE,hN,qh,hO,hP,hQ,cF,hR,hS,qi,hT,cG,cH,cI,al int32
var hU,qj,qk,hV,ql,hW,hX,hY,w,cJ,l,qm,qn,am,qo,cK int32
var aW,hZ,cL,h0,h1,aX,an,cM,cN,cO,cP,cQ,qp,qq,h2,ao int32
var h3,h4,h5,h6,ap,qr,qs,qt,qu,aq,h7,h8,h9,ia,cR,ib int32
var qv,ic,id,ie,ig,cS,qw,ih,qx,cT,qy,ii,qz,ij,qA,qB int32
var ik,il,qC,im,in,cU,io,ip,cV,iq,ir,cW,is,it,cX,cY int32
var cZ,c0,c1,c2,iu,iv,iw,ix,c3,qD,iy,qE,iz,qF,iA,qG int32
var qH,iB,qI,qJ,qK,qL,qM,qN,qO,qP,c4,qQ,c5,qR,iC,qS int32
var iD,qT,qU,iE,iF,qV,iG,iH,c6,iI,iJ,c7,iK,iL,c8,iM int32
var iN,c9,da,db,dc,dd,de,iO,iP,iQ,iR,df,qW,iS,iT,qX int32
var qY,qZ,q0,ar,q1,q2,q3,q4,q5,q6,aY,iU,q7,I,dg,q8 int32
var dh,q9,J,ra,iV,rb,iW,rc,iX,di,dj,rd,iY,re,K,iZ int32
var aZ,dk,dl,a0,rf,rg,i0,rh,i1,i2,i3,L,i4,i5,i6,dm int32
var N,as,ri,i7,rj,i8,rk,i9,ja,jb,x,jc,dn,do,a1,dp int32
var dq,dr,rl,ds,rm,jd,rn,je,ro,rp,jf,jg,rq,jh,ji,dt int32
var jj,jk,du,jl,jm,dv,jn,jo,dw,dx,dy,dz,dA,dB,jp,jq int32
var jr,js,dC,rr,jt,rs,ju,rt,dD,jv,dE,dF,dG,dH,ru,dI int32
var rv,rw,rx,ry,i,rz,dJ,jw,at,rA,dK,rB,jx,rC,jy,rD int32
var rE,jz,jA,rF,jB,jC,dL,jD,jE,dM,jF,jG,dN,jH,jI,dO int32
var dP,dQ,dR,dS,dT,jJ,jK,jL,jM,dU,rG,jN,rH,O,rI,rJ int32
var rK,rL,jO,rM,rN,dV,rO,jP,au,rP,dW,rQ,jQ,rR,jR,rS int32
var rT,jS,jT,rU,jU,jV,dX,jW,jX,dY,jY,jZ,dZ,j0,j1,d0 int32
var d1,d2,d3,d4,d5,j2,j3,j4,j5,d6,rV,j6,rW,j7,P,d7 int32
var rX,d8,rY,Q,rZ,j8,r0,j9,r1,ka,d9,ea,r2,kb,r3,R int32
var kc,a2,eb,ec,a3,r4,r5,kd,r6,ke,kf,kg,S,kh,ki,kj int32
var ed,T,av,r7,kk,r8,kl,r9,km,kn,ko,y,kp,ee,ef,a4 int32
var eg,eh,U,sa,sb,sc,sd,kq,se,sf,ei,sg,f,sh,si,V int32
var a5,sj,kr,sk,sl,sm,ej,ek,ks,kt,ku,sn,kv,so,sp,sq int32
var kw,sr,ss,kx,ky,kz,el,st,kA,su,kB,kC,kD,sv,kE,aw int32
var em,en,ax,W,eo,a6,sw,kF,a7,kG,kH,X,sx,kI,sy,a8 int32
var sz,kJ,sA,sB,sC,sD,sE,a9,sF,sG,kK,kL,kM,kN,kO,kP int32
var ep,kQ,eq,sH,ba,kR,kS,kT,er,kU,es,kV,sI,sJ,sK,sL int32
var sM,sN,sO,sP,j,et,sQ,k,sR,kW,sS,kX,kY,sT,kZ,sU int32
var sV,eu,k0,k1,ev,k2,sW,k3,sX,bb,ew,ex,bc,sY,k4,sZ int32
var s0,s1,s2,s3,s4,ay,bd,k5,az,be,s5,s6,k6,s7,s8,k7 int32
var k8,s9,ta,k9,tb,tc,ey,td,te,tf,tg,th,ti,ez,tj,tk int32
var tl,eA,tm,tn,to,r,tp,tq,tr,la,ts,tt,lb,tu,tv,tw int32
var tx,ty,tz,lc,tA,ld,tB,tC,z,le,lf,lg,tD,lh,A,li int32
var aA,tE,tF,lj,tG,tH,lk,ll,tI,tJ,lm,bf,ln,tK,lo,tL int32
var lp,tM,bg,eB,lq,tN,lr,tO,tP,tQ,tR,ls,tS,tT,tU,lt int32
var lu,lv,lw,tV,tW,lx,tX,tY,tZ,t0,t1,t2,ly,t3,lz,t4 int32
var t5,t6,Y,t7,t8,t9,ua,lA,lB,lC,lD,ub,uc,eC,lE,lF int32
var lG,lH,eD,ud,ue,lI,uf,ug,lJ,lK,uh,ui,lL,bh,lM,uj int32
var lN,uk,lO,ul,bi,eE,lP,um,lQ,un,uo,up,uq,lR,ur,us int32
var ut,lS,lT,lU,B,lV,uu,uv,lW,uw,ux,uy,uz,uA,uB,lX int32
var uC,lY,uD,uE,uF,lZ,uG,Z,uH,uI,uJ,uK,l5,l6,l7,eF int32
var uL,uM,eG,uN,uO,uP,s,uQ,uR,uS,l8,uT,uU,l9,uV,uW int32
var uX,uY,uZ,u0,ma,u1,mb,u2,u3,aa,u4,u5,u6,u7,mc,md int32
var me,mf,u8,u9,va,mg,bj,mh,vb,mi,vc,mj,vd,bk,eH,mk int32
var ve,ml,vf,vg,vh,vi,mm,vj,vk,vl,mn,mo,mp,vm,vn,vo int32
var vp,vq,bl,vr,vs,C,mq,vt,vu,mr,vv,vw,vx,vy,vz,vA int32
var ms,vB,mt,vC,vD,ab,vE,vF,vG,vH,mu,mv,mw,mx,vI,vJ int32
var my,vK,vL,vM,vN,bm,bn,mz,e,bo,vO,mA,vP,vQ,vR,mB int32
var mC,vS,vT,vU,vV,vW,vX,vY,vZ,v0,mD,v1,v2 int32
var bp,bq,eI,v3,v4,v5,v6,v7,v8,br,mE,mF,mG,eJ,mH,mI int64
var v9,eK,bs,mJ,mK,wa,mL,wb,wc,wd,aB,eL,eM int64
var q,eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,bt,bu float32
var bv,bw,bx,by,e0,e1,e2,e3,e4,e5,bz,bA,mM,mN,bB,bC float32
var mO,mP,n,e6,bD,mQ,mR,mS,ac,mT,mU,e7,mV,e8,e9,mW float32
var o,mX,mY,ad,fa,fb,fc,p,fd,bE,mZ,m0,m1,ae,m2,m3 float32
var fe,m4,ff,fg,m5,bF float32
var we,aC,wf,m6,wg,m7,wh,m8,wi,m9,wj,aD,wk,aE,aF,wl float64
var wm,na,wn,wo,nb,wp,wq,nc,wr,ws,nd,ne,aG,fh,nf,ng float64
var nh float64
_,_,_,_=ub,uL,u8,vI
bG=0
ni=m.G0
d=ni-288
m.G0=d
nj= *_i32(a,uint32(l0)+uint32(_consts[40]))
nk= *_i32(a,uint32(l0)+uint32(_consts[41]))
*_i32(a,uint32(d)+172)=bG
fi=23792
c=nj+l2*nk*fi+l3*fi
nl= *_i32(a,uint32(l0)+uint32(_consts[42]))
if nl==bG{goto I
}
nm= *_i32(a,uint32(l0)+uint32(_consts[43]))
if nm==0{goto I
}
D=2
fj=l3<<(uint(D)%32)
fk=l2<<8
nn= *_i32(a,uint32(fj+(fk+(l0+459280))))
no= *_i32(a,uint32(fk+(l0+442896)+fj))
np= *_i32(a,uint32(c))
fl=l4-np
nq= *_i32(a,uint32(c)+12)
nr= *_i32(a,uint32(c)+8)
fm= *_i32(a,uint32(l0)+uint32(_consts[44]))
fn= *_i32(a,uint32(fm)+36)
bH=fn+D
ns=int32(*_u8(a,uint32(fm)+77))
if ns!=0{goto aw
}
bI=3
ax:if bI==3{goto ay
}
fo=bI
az:fp= -1
bJ=bH-4
fq=int32(int64(fp<<(uint(bJ)%32))^int64(fp))
fr=no+int32(1)<<(uint(bH)%32)<<(uint(bH)%32)*fo*(((nq-nr+D)>>(uint(D)%32)+fq)>>(uint(bJ)%32))*(((fl+D)>>(uint(D)%32)+fq)>>(uint(bJ)%32))
*_i32(a,uint32(d)+172)=fr
*_i32(a,uint32(nn+fl>>(uint(fn)%32)<<3))=fr
I:fs=int32(*_u8(a,uint32(l0)+uint32(_consts[45])))
nt= *_i32(a,uint32(c)+12)
nu= *_i32(a,uint32(c)+8)
nv= *_i32(a,uint32(l0)+uint32(_consts[44]))
ft= *_i32(a,uint32(nv)+36)
fu=int32(int64(nt+(nu^-1))+int64(int32(1)<<(uint(ft)%32)))>>(uint(ft)%32)
nw= *_i32(a,uint32(l0)+uint32(_consts[46]))
bK= *_i32(a,uint32(l0)+uint32(_consts[44]))
af= *_i32(a,uint32(bK)+32)
t=int32(*_u8(a,uint32(bK)+28))
nx= *_i32(a,uint32(bK)+36)
ny= *_i32(a,uint32(c))
fv=0
base.MemoryFill(m,l1+4344,fv,int32(96))
bp=0
*_i64(a,uint32(l1)+uint32(_consts[47]))=bp
*_i64(a,uint32(l1)+uint32(_consts[48]))=bp
*_i64(a,uint32(l1)+uint32(_consts[49]))=bp
*_i64(a,uint32(l1)+uint32(_consts[50]))=bp
bq=4629771061636907072
*_i64(a,uint32(l1)+uint32(_consts[51]))=bq
*_i64(a,uint32(l1)+uint32(_consts[52]))=bq
*_i64(a,uint32(l1)+uint32(_consts[53]))=bq
*_i64(a,uint32(l1)+uint32(_consts[54]))=bq
nz= *_i32(a,uint32(c))
if base.B2i32(fs&1==fv)&base.B2i32(nz!=l4)!=0{goto J
}
nA= *_i32(a,uint32(l0)+uint32(_consts[55]))
if nA!=0{goto aA
}
aB:nC= *_i32(a,uint32(l0)+uint32(_consts[56]))
if nC==0{goto J
}
nD= *_i32(a,uint32(l0)+uint32(_consts[44]))
nE=int32(*_u8(a,uint32(nD)+77))
if nE!=0{goto aC
}
fw=3
aD:nF=0
*_u8(a,uint32(l1)+uint32(_consts[57]))=uint8(nF)
fx=2
if fw<fx{goto aE
}
fy=4
aF:bL=l1+7085
bM=fy
aG:if bM!=0{goto aH
}
J:fA=c+23760
fB=(l4-ny)>>(uint(nx)%32)
bN=l1+97212
bO=0
aI:if bO!=22{goto aJ
}
bP=2
bQ=l1+82424
bR= *_i32(a,uint32(c)+8)
b=bR
u=bG
bS=bR<<(uint(bP)%32)
bT=0-bR
aK:nH= *_i32(a,uint32(c)+12)
if b<nH{goto aL
}
vV= *_i32(a,uint32(l0)+uint32(_consts[42]))
if vV==0{goto K
}
vW= *_i32(a,uint32(l0)+uint32(_consts[43]))
if vW==0{goto K
}
vX= *_i32(a,uint32(l0+459280+l2<<8+l3<<2))
vY= *_i32(a,uint32(c))
vZ= *_i32(a,uint32(l0)+uint32(_consts[44]))
v0= *_i32(a,uint32(vZ)+36)
mD=vX+(l4-vY)>>(uint(v0)%32)<<3
v1= *_i32(a,uint32(d)+172)
v2= *_i32(a,uint32(mD))
*_i32(a,uint32(mD)+4)=v1-v2
K:m.G0=d+288
return
aw:bI=1
goto ax
ay:fo=2
goto az
aA:nB= *_i32(a,uint32(l0)+uint32(_consts[58]))
*_i32(a,uint32(l1)+uint32(_consts[59]))=nB
goto aB
aC:fw=1
goto aD
aE:fy=fx
goto aF
aH:nG=0
*_u8(a,uint32(bL))=uint8(nG)
fz=1
bL=bL+fz
bM=bM-fz
goto aG
aJ:aH=0
aM:if aH!=676{*_i32(a,uint32(aH+bN))=32
aH=aH+4
goto aM
}
bN=bN+676
bO=bO+1
goto aI
aL:fC=0
nI=int32(*_u8(a,uint32(l0)+uint32(_consts[60])))
switch nI-1{case 0:goto aN
case 1:goto aO
default:bU=fC
}
L:fD=bU
aP:nM= *_i32(a,uint32(l0)+uint32(_consts[61]))
m.T0[nM].(func(*base.Module,int32,int32,int32))(m,fA,fB,u-fD)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
nO=int32(*_u8(a,uint32(c)+uint32(_consts[62])))
fE=0
fF=base.B2i32(nO!=fE)&fs
if fF==fE{goto j
}
nP= *_i32(a,uint32(c))
if nP==l4{goto j
}
nQ= *_i32(a,uint32(c)+8)
if b==nQ{goto aQ
}
nT= *_i32(a,uint32(l1)+uint32(_consts[63]))
fG=nT+u*21244
fH= *_i32(a,uint32(l1)+uint32(_consts[64]))
nU= *_i32(a,uint32(c)+12)
if b+af<nU{goto aR
}
Fn27587(m,fH,fG-21244)
a=m.M
j:nV=int32(*_u8(a,uint32(l0)+uint32(_consts[65])))
if nV!=0{goto e
}
bV= *_i32(a,uint32(l0)+uint32(_consts[66]))
fI=2
if uint32(fI)<uint32(bV-fI){goto M
}
bW= *_i32(a,uint32(l0)+uint32(_consts[44]))
nW=int32(*_u8(a,uint32(bW)+77))
switch bV{case 0:goto aS
default:case 4:aI=0
goto n
}
fJ=1
nX= *_i32(a,uint32(c)+8)
if b!=nX{aI=fJ
goto n
}
if bV==2{goto aT
}
aU:aI=0
n:fS=aI
aV:if fS!=0{goto M
}
n3= *_i32(a,uint32(l1)+uint32(_consts[64]))
if nW!=0{goto aW
}
fT=3
aX:Fn29527(m,l1+43396,n3,fT)
a=m.M
M:bY= *_i32(a,uint32(l0)+uint32(_consts[67]))
fU=2
if uint32(fU)<uint32(bY-fU){goto N
}
fV= *_i32(a,uint32(l0)+uint32(_consts[44]))
switch bY{case 0:goto aY
default:case 4:aJ=0
goto o
}
fW=1
n4= *_i32(a,uint32(c)+8)
if b!=n4{aJ=fW
goto o
}
if bY==2{goto aZ
}
a0:aJ=0
o:f5=aJ
a1:if f5!=0{goto N
}
oa= *_i32(a,uint32(l1)+uint32(_consts[64]))
Fn29520(m,l0+243744,l1+12776,oa)
a=m.M
N:b0= *_i32(a,uint32(l0)+uint32(_consts[68]))
f6=2
if uint32(f6)<uint32(b0-f6){goto h
}
ob=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
if ob&253==0{goto h
}
f7= *_i32(a,uint32(l0)+uint32(_consts[44]))
switch b0{case 0:goto a2
default:case 4:aK=0
goto p
}
f8=1
oc= *_i32(a,uint32(c)+8)
if b!=oc{aK=f8
goto p
}
if b0==2{goto a3
}
a4:aK=0
p:gh=aK
a5:if gh!=0{goto h
}
oi= *_i32(a,uint32(l1)+uint32(_consts[64]))
gi=oi+11912
oj=int32(*_u8(a,uint32(l0)+uint32(_consts[70])))
gj=int32(*_u8(a,uint32(l0)+uint32(_consts[71])))
g= *_i32(a,uint32(l1)+uint32(_consts[72]))
if g!=0{goto a6
}
h:b4= *_i32(a,uint32(l0)+uint32(_consts[73]))
gk=2
if uint32(gk)<uint32(b4-gk){goto e
}
ok=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
if ok&253!=0{goto e
}
ol=int32(*_u8(a,uint32(l0)+uint32(_consts[74])))
if ol!=1{goto e
}
om=int32(*_u8(a,uint32(l0)+uint32(_consts[75])))
if om==0{goto e
}
on= *_i32(a,uint32(l0)+uint32(_consts[76]))
if on==1{goto e
}
oo=int32(*_u8(a,uint32(l0)+uint32(_consts[77])))
if oo==1{goto e
}
gl= *_i32(a,uint32(l0)+uint32(_consts[44]))
switch b4{case 0:goto a7
default:case 4:aL=0
goto q
}
gm=1
op= *_i32(a,uint32(c)+8)
if b!=op{aL=gm
goto q
}
if b4==2{goto a8
}
a9:aL=0
q:gw=aL
ba:if gw==0{ov= *_i32(a,uint32(l1)+uint32(_consts[64]))
E= *_i32(a,uint32(l1)+uint32(_consts[78]))
*_i32(a,uint32(E)+uint32(_consts[79]))=E+196616
*_i32(a,uint32(E)+uint32(_consts[80]))=E+65548
Fn27628(m,E,E+262152,ov+12198,-1)
a=m.M
}
e: *_i64(a,uint32(l1)+uint32(_consts[81]))=4294967296
eI=0
*_i64(a,uint32(l1)+uint32(_consts[82]))=eI
*_i64(a,uint32(l1)+uint32(_consts[83]))=eI
*_i64(a,uint32(l1)+uint32(_consts[84]))=12884901891
*_i32(a,uint32(l1)+uint32(_consts[85]))=0
*_i64(a,uint32(l1)+uint32(_consts[86]))=eI
*_i64(a,uint32(l1)+uint32(_consts[87]))=64
ow= *_i32(a,uint32(l0)+uint32(_consts[88]))
*_i32(a,uint32(l1)+uint32(_consts[89]))=ow
ox=int32(*_u8(a,uint32(l0)+uint32(_consts[60])))
if ox==2{goto bb
}
bc: *_i32(a,uint32(l1)+uint32(_consts[90]))= -1
oy=int32(*_u8(a,uint32(l0)+uint32(_consts[70])))
*_i32(a,uint32(l1)+uint32(_consts[91]))=oy
oz= *_i32(a,uint32(l0)+uint32(_consts[92]))
gx= *_i32(a,uint32(l0)+uint32(_consts[93]))
oA= *_i32(a,uint32(l0)+uint32(_consts[94]))
if gx!=0{goto bd
}
gy=oA
be:gz= -1
oB= *_i32(a,uint32(l0)+uint32(_consts[44]))
aM= *_i32(a,uint32(oB)+36)
gA=36
*_i32(a,uint32(l1)+uint32(_consts[95]))=oz+(gy+int32(int64(gz<<(uint(aM)%32))^int64(gz)))>>(uint(aM)%32)*(l4>>(uint(aM)%32))*gA+b>>(uint(aM)%32)*gA
oC=int32(*_u8(a,uint32(l0)+uint32(_consts[96])))
if oC!=0{goto bf
}
F=0
bg:oG=0
*_u16(a,uint32(l1)+uint32(_consts[97]))=uint16(oG)
oH=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
if oH&253!=0{goto g
}
oI= *_i32(a,uint32(l0)+uint32(_consts[46]))
if oI!=0{goto g
}
oJ=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
if oJ!=0{goto g
}
oK= *_i32(a,uint32(l0)+uint32(_consts[99]))
if oK==0{goto bh
}
bi:ag= *_i32(a,uint32(l0)+uint32(_consts[100]))
oM= *_i32(a,uint32(l0)+uint32(_consts[44]))
gQ=int32(*_u8(a,uint32(oM)+77))
if gQ!=0{goto bj
}
cf=3
bk:gR=0
*_i32(a,uint32(l1)+uint32(_consts[101]))=ag
if gR<cf{goto bl
}
cg=gR
bm:if 3<=cg{goto bn
}
gS=cg
bo:gT=int32(1)<<(uint(t)%32)
aN=0
ah=aN
ch=aN
ci=ag+40
bp:if ah!=gS*72{goto bq
}
oP= *_i32(a,uint32(l0)+uint32(_consts[99]))
if oP!=0{goto br
}
bs:if gQ!=0{goto g
}
oR= *_i32(a,uint32(l0)+uint32(_consts[102]))
if oR==0{goto g
}
gZ=1
Fn27565(m,l1,t,gZ)
a=m.M
*_u8(a,uint32(l1)+uint32(_consts[103]))=uint8(gZ)
g:oS=int32(*_u8(a,uint32(l0)+uint32(_consts[60])))
if oS!=2{goto k
}
oT= *_i32(a,uint32(l1)+uint32(_consts[104]))
oU=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
if oU==0{goto O
}
oV= *_i32(a,uint32(l0)+uint32(_consts[105]))
if base.F64_le(base.F64_add(base.F64_mul(base.F64_convert_i32_s(oV),float64(-0.25)),float64(1)),float64(0))!=0{goto k
}
oW= *_i32(a,uint32(l0)+uint32(_consts[46]))
if oW==0{goto O
}
oX= *_i32(a,uint32(l0)+uint32(_consts[106]))
if oX==0{goto k
}
O:oY=int32(*_u8(a,uint32(t)+uint32(_consts[107])))
oZ=int32(*_u8(a,uint32(t)+uint32(_consts[108])))
aO=oT
cm=oY*oZ
bt:if cm==0{goto k
}
*_i64(a,uint32(aO))= -4616189618054758400
*_i32(a,uint32(aO+8))= -1
aO=aO+16
cm=cm-1
goto bt
aN:nK=Fn27563(m,l0)
a=m.M
if nK==0{bU=fC
goto L
}
nL= *_i32(a,uint32(l0)+uint32(_consts[68]))
bU=base.B2i32(uint32(nL)<2)
goto L
aO:nJ=Fn27563(m,l0)
a=m.M
fD=nJ
goto aP
a:return
aQ:nR= *_i32(a,uint32(l1)+uint32(_consts[64]))
nS= *_i32(a,uint32(l1)+uint32(_consts[63]))
base.MemoryCopy(m,nR,nS,int32(21244))
goto j
aR:Fn27587(m,fH,fG)
a=m.M
goto j
aS:fS=1
goto aV
aT:fK= *_i32(a,uint32(c))
nY= *_i32(a,uint32(bW)+36)
nZ= *_i32(a,uint32(c)+4)
bX=2
fL=1
fM=(nZ-fK)<<(uint(bX)%32)-fL
fN= *_i32(a,uint32(bW)+32)
fO=fN<<(uint(bX)%32)
if fN==32{goto bu
}
fP=bX
bv:fQ=fO<<(uint(fP)%32)
n0=base.I32_div_s(int32(int64(fM)+int64(fQ)),fQ)
fR=n0*fO
n1=base.I32_div_s(fM+fR,fR)
n2=base.I32_rem_s((l4-fK)>>(uint(nY)%32),n1)
if n2!=0{aI=fJ
goto n
}
goto aU
bu:fP=fL
goto bv
aW:fT=1
goto aX
aY:f5=1
goto a1
aZ:fX= *_i32(a,uint32(c))
n5= *_i32(a,uint32(fV)+36)
n6= *_i32(a,uint32(c)+4)
bZ=2
fY=1
fZ=(n6-fX)<<(uint(bZ)%32)-fY
f0= *_i32(a,uint32(fV)+32)
f1=f0<<(uint(bZ)%32)
if f0==32{goto bw
}
f2=bZ
bx:f3=f1<<(uint(f2)%32)
n7=base.I32_div_s(int32(int64(fZ)+int64(f3)),f3)
f4=n7*f1
n8=base.I32_div_s(fZ+f4,f4)
n9=base.I32_rem_s((l4-fX)>>(uint(n5)%32),n8)
if n9!=0{aJ=fW
goto o
}
goto a0
bw:f2=fY
goto bx
a2:gh=1
goto a5
a3:f9= *_i32(a,uint32(c))
od= *_i32(a,uint32(f7)+36)
oe= *_i32(a,uint32(c)+4)
b1=2
ga=1
gb=(oe-f9)<<(uint(b1)%32)-ga
gc= *_i32(a,uint32(f7)+32)
gd=gc<<(uint(b1)%32)
if gc==32{goto by
}
ge=b1
bz:gf=gd<<(uint(ge)%32)
of=base.I32_div_s(int32(int64(gb)+int64(gf)),gf)
gg=of*gd
og=base.I32_div_s(gb+gg,gg)
oh=base.I32_rem_s((l4-f9)>>(uint(od)%32),og)
if oh!=0{aK=f8
goto p
}
goto a4
by:ge=ga
goto bz
a6: *_i32(a,uint32(g)+uint32(_consts[109]))=g+458752
*_i32(a,uint32(g)+uint32(_consts[110]))=g+327684
*_i32(a,uint32(g)+uint32(_consts[111]))=g+196616
*_i32(a,uint32(g)+uint32(_consts[112]))=g+65548
b2=g+524288
if oj!=0{goto bA
}
if gj!=0{goto bB
}
b3=b2
bC: *_i32(a,uint32(g)+uint32(_consts[113]))=b3
Fn27628(m,g,b3,gi,base.I32_extend8_s(gj))
a=m.M
goto h
bA: *_i32(a,uint32(g)+uint32(_consts[113]))=b2
Fn27628(m,g,b2,gi,-1)
a=m.M
goto h
bB:b3=g+524296
goto bC
a7:gw=1
goto ba
a8:gn= *_i32(a,uint32(c))
oq= *_i32(a,uint32(gl)+36)
or= *_i32(a,uint32(c)+4)
b5=2
gp=1
gq=(or-gn)<<(uint(b5)%32)-gp
gr= *_i32(a,uint32(gl)+32)
gs=gr<<(uint(b5)%32)
if gr==32{goto bD
}
gt=b5
bE:gu=gs<<(uint(gt)%32)
os=base.I32_div_s(int32(int64(gq)+int64(gu)),gu)
gv=os*gs
ot=base.I32_div_s(gq+gv,gv)
ou=base.I32_rem_s((l4-gn)>>(uint(oq)%32),ot)
if ou!=0{aL=gm
goto q
}
goto a9
bD:gt=gp
goto bE
bb: *_i32(a,uint32(l1)+uint32(_consts[114]))=128
goto bc
bd:gy=(gx+7)>>2& -2
goto be
bf:oD=int32(*_u8(a,uint32(l0)+uint32(_consts[115])))
if oD!=0{goto bF
}
gB=253708
bG:gC= *_i32(a,uint32(l0+gB))
if gC!=0{goto bH
}
gP=0
bI:oF= *_i32(a,uint32(l0+253668+gP<<2))
F=int32(uint32(oF)>>6)&1
goto bg
bF:gB=442776
goto bG
bH:b6= *_i32(a,uint32(l0)+uint32(_consts[94]))
gD=b6+bT
gE=int32(*_u8(a,uint32(t)+uint32(_consts[108])))
if gD<gE{goto bJ
}
b7=gE
bK:gF=0
if gF<b7{goto bL
}
gG=gF
bM:oE= *_i32(a,uint32(l0)+uint32(_consts[116]))
gH=oE-l4
gI=int32(*_u8(a,uint32(t)+uint32(_consts[107])))
if gH<gI{goto bN
}
b8=gI
bO:gJ=0
if gJ<b8{goto bP
}
gK=gJ
bQ:b9=8
ca=gC+(b+l4*b6)
cb=0
bR:if gK!=cb{goto bS
}
gP=b9&255
goto bI
bJ:b7=gD
goto bK
bL:gG=b7
goto bM
bN:b8=gH
goto bO
bP:gK=b8
goto bQ
bS:cc=gG
cd=ca
ce=b9
bT:if cc==0{b9=ce
ca=ca+b6
cb=cb+1
goto bR
}
gL=ce&255
gM=int32(*_u8(a,uint32(cd)))
if uint32(gL)<uint32(gM){goto bU
}
gN=gM
bV:gO=1
cc=cc-gO
cd=cd+gO
ce=gN
goto bT
bU:gN=gL
goto bV
bh:oL= *_i32(a,uint32(l0)+uint32(_consts[102]))
if oL==0{goto g
}
goto bi
bj:cf=1
goto bk
bl:cg=cf
goto bm
bn:gS=3
goto bo
bq:cj=0
ck=2
cl=base.B2i32(ah!=cj)<<(uint(ck)%32)
oN= *_i32(a,uint32(ag+16+cl))
oO= *_i32(a,uint32(cl+(ag+24)))
gU= *_i32(a,uint32(ci))
ai=l1+ah
gV= *_i32(a,uint32(cl+(ag+32)))
*_i32(a,uint32(ai+40))=gV
*_i32(a,uint32(ai+36))=oO
*_i32(a,uint32(ai+32))=oN
*_i32(a,uint32(ai+28))=gU
gW=l1+ch
gX= *_i32(a,uint32(gW+248))
gY= *_i32(a,uint32(gW+244))
*_i32(a,uint32(ai+24))=gU+gV*((l4-base.B2i32(gX!=cj)&l4&base.B2i32(gT&131077!=aN))<<(uint(ck)%32)>>(uint(gX)%32))+(b-base.B2i32(gY!=cj)&b&base.B2i32(gT&65539!=aN))<<(uint(ck)%32)>>(uint(gY)%32)
ah=ah+72
ch=ch+1336
ci=ci+4
goto bp
br:Fn27565(m,l1,t,0)
a=m.M
oQ=1
*_u8(a,uint32(l1)+uint32(_consts[97]))=uint8(oQ)
goto bs
k:if F!=0{goto d
}
o0=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
if o0==0{goto d
}
o1= *_i32(a,uint32(l0))
o2= *_i32(a,uint32(o1)+uint32(_consts[117]))
if o2!=0{goto bW
}
bX:o6= *_i32(a,uint32(l0)+uint32(_consts[118]))
if o6!=0{goto bY
}
pg= *_i32(a,uint32(l0)+uint32(_consts[119]))
if pg<=0{goto d
}
ph= *_i32(a,uint32(l0)+uint32(_consts[120]))
pi= *_i32(a,uint32(l0)+uint32(_consts[121]))
if 101376<ph*pi{goto d
}
v9= *_i64(a,uint32(l0)+uint32(_consts[122]))
if v9!=0{goto c
}
*_i32(a,uint32(l1)+uint32(_consts[123]))=0
d:hW= *_i32(a,uint32(l0)+uint32(_consts[124]))
hX= *_i32(a,uint32(l0)+uint32(_consts[125]))
hY=2
w=hW+hX*l4<<(uint(hY)%32)+b<<(uint(hY)%32)
cJ= *_i32(a,uint32(l0)+uint32(_consts[44]))
l=int32(*_u8(a,uint32(cJ)+28))
if nw!=0{goto bZ
}
ry=int32(*_u8(a,uint32(cJ)+77))
i= *_i32(a,uint32(l1)+uint32(_consts[126]))
Fn27566(m,l0,l1,c,i,d+176,l4,b,1)
a=m.M
rz=m.ExcPending
if rz!=0{goto a
}
if ry!=0{goto b0
}
dJ=3
b1:jw=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
if jw==2{goto b2
}
jP=0
if base.B2i32(F==jP)&base.B2i32(jw!=1)==jP{goto b3
}
f=l&255
*_i32(a,uint32(l1)+uint32(_consts[127]))=0
sh=int32(*_u8(a,uint32(l0)+uint32(_consts[128])))
if sh!=1{goto l
}
si=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
if si==0{goto l
}
V= *_i32(a,uint32(l0))
a5=int32(*_u8(a,uint32(l0)+uint32(_consts[129])))
sj=int32(*_u8(a,uint32(V+a5)+256))
if sj&254==4{goto l
}
kr=0
if 95<a5{ej=kr
goto P
}
sk= *_i32(a,uint32(V)+uint32(_consts[130]))
if sk==0{ej=kr
goto P
}
sl= *_i32(a,uint32(V)+uint32(_consts[131]))
sm=int32(*_u8(a,uint32(sl+a5*80)))
ej=sm
P:if ej==0{goto l
}
ek=int32(*_u8(a,uint32(l0)+uint32(_consts[132])))
ks=4
kt=8
ku=base.I32_div_s(b*ek+ks,kt)
sn=int32(*_u8(a,uint32(f)+uint32(_consts[133])))
kv=base.I32_div_s((b+sn)*ek+ks,kt)
so=int32(*_u8(a,uint32(f)+uint32(_consts[134])))
sp= *_i32(a,uint32(l0)+uint32(_consts[135]))
sq= *_i32(a,uint32(V)+uint32(_consts[131]))
kw=sq+a5*80
sr= *_i32(a,uint32(kw)+48)
ss= *_i32(a,uint32(kw)+4)
kx=int32(*_u8(a,uint32(V)+uint32(_consts[136])))
if base.I32_popcnt(kx)==1{goto b4
}
el=6
b5:st=int32(*_u8(a,uint32(el)+uint32(_consts[133])))
kA=int32(uint32(st*ek+4)>>3)
su=base.I32_div_s(kv-ku,kA)
*_i32(a,uint32(l1)+uint32(_consts[137]))=su
kB=bQ+1032
kC=bQ+520
kD=bQ+8
sv=int32(*_u8(a,uint32(el)+uint32(_consts[134])))
kE=0
aw=l4
em=kE
en=kE
b6:if aw<l4+so{goto b7
}
*_i32(a,uint32(l1)+uint32(_consts[127]))=en
l:sA=m.G0
sB=m.G4
if sA-sB<65536{goto b8
}
sC=m.G0
m.G0=sC-32
if i==0{goto r
}
sD=0
*_u8(a,uint32(i)+1)=uint8(sD)
if uint32(f)<3{goto r
}
sE=Fn27582(m,f)
a=m.M
a9=0
b9:if a9==16{goto r
}
sF= *_i32(a,uint32(i+4+a9))
Fn27586(m,sF,sE)
a=m.M
a9=a9+4
goto b9
bW:o3= *_i32(a,uint32(l0)+uint32(_consts[138]))
o4= *_i32(a,uint32(l0)+uint32(_consts[139]))
o5= *_i32(a,uint32(o3+o4*13568)+uint32(_consts[140]))
if o5!=0{goto d
}
goto bX
c:pj=m.G0
h=pj-48
m.G0=h
aQ= *_i32(a,uint32(l0)+uint32(_consts[141]))
pk= *_i32(a,uint32(aQ))
aR= *_i32(a,uint32(l0)+uint32(_consts[100]))
pl= *_i32(a,uint32(aR))
if pk!=pl{goto b
}
pm= *_i32(a,uint32(aQ)+8)
pn= *_i32(a,uint32(aR)+8)
if pm!=pn{goto b
}
po= *_i32(a,uint32(l1)+uint32(_consts[101]))
pp=int32(*_u8(a,uint32(po)+140))
if pp&8!=0{goto b
}
cp= *_i32(a,uint32(l0)+uint32(_consts[142]))
hd=2
he=b<<(uint(hd)%32)
pq= *_i32(a,uint32(aR)+40)
aS= *_i32(a,uint32(aR)+32)
hf=l4<<(uint(hd)%32)
cq=he+(pq+aS*hf)
pr= *_i32(a,uint32(aQ)+40)
G= *_i32(a,uint32(aQ)+32)
H=pr+G*hf+he
ps= *_i32(a,uint32(l0))
pt= *_i32(a,uint32(l0)+uint32(_consts[44]))
cr=int32(*_u8(a,uint32(pt)+28))
pu= *_i32(a,uint32(ps+cr*56)+uint32(_consts[143]))
cs=m.T0[pu].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,cq,aS,H,G,h+12)
a=m.M
pv=m.ExcPending
if pv!=0{goto a
}
ak= *_i32(a,uint32(h)+12)
if 35999<uint32(ak){goto Q
}
*_i32(a,uint32(l1)+uint32(_consts[123]))=2
if ak!=0{goto Q
}
*_i32(a,uint32(l1)+uint32(_consts[84]))=0
b:m.G0=h+48
goto d
bY:o7= *_i32(a,uint32(l0)+uint32(_consts[144]))
if o7!=0{goto ca
}
cb:o8= *_i32(a,uint32(l0)+uint32(_consts[145]))
o9= *_i32(a,uint32(l0)+uint32(_consts[146]))
if o8<o9-1{goto c
}
g0= *_i32(a,uint32(l0)+uint32(_consts[147]))
if g0==0{goto c
}
g1= *_i32(a,uint32(l0)+uint32(_consts[44]))
pa= *_i32(a,uint32(g1)+32)
cn=int32(*_u8(a,uint32(g1)+28))
pb=base.B2i32(cn==15)
aj=pa>>(uint(pb)%32)
g2=1
g3=aj-g2
pc= *_i32(a,uint32(l0)+uint32(_consts[94]))
co=base.I32_div_s(g3+pc,aj)
g4=base.I32_div_s(b,aj)
g5=base.I32_div_s(l4,aj)
pd= *_i32(a,uint32(l0)+uint32(_consts[116]))
pe=base.I32_div_s(g3+pd,aj)
if pe-g2<=g5{goto c
}
if co-1<=g4{goto c
}
g6=3
aP=g0+g4<<(uint(g6)%32)+co*g5<<(uint(g6)%32)
switch cn-12{case 0:goto cc
default:goto c
case 3:goto cd
}
ce: *_i32(a,uint32(l1)+uint32(_consts[84]))=0
goto d
ca:v3= *_i64(a,uint32(l0)+uint32(_consts[122]))
if v3==0{goto ce
}
goto cb
R: *_i32(a,uint32(l1)+uint32(_consts[84]))=hc
goto d
S:mE=1
mF=br+mE
if uint64(mF)<=uint64(mE){goto cf
}
pf= *_i32(a,uint32(l0)+uint32(_consts[105]))
if pf<9{goto c
}
g8= *_i32(a,uint32(l0)+uint32(_consts[121]))
g9= *_i32(a,uint32(l0)+uint32(_consts[120]))
if g8<g9{goto cg
}
ha=g9
ch:if 359<ha{goto c
}
mG=2
if cn==15{goto ci
}
eJ=br
cj:hb= *_i32(a,uint32(l0)+uint32(_consts[142]))
if hb!=0{goto ck
}
mH=15000
cl:if uint64(eJ)<=uint64(mH){goto c
}
if hb!=0{goto cm
}
mI=40000
cn:if uint64(mI)<=uint64(eJ){goto c
}
hc=3
goto R
cc:v8= *_i64(a,uint32(aP))
br=v8
goto S
cd:v4= *_i64(a,uint32(aP)+8)
v5= *_i64(a,uint32(aP))
g7=aP+co<<3
v6= *_i64(a,uint32(g7))
v7= *_i64(a,uint32(g7+8))
br=v4+v5+v6+v7
goto S
cf:if base.I32_wrap_i64(mF)-1!=0{goto c
}
hc=0
goto R
cg:ha=g8
goto ch
ci:eJ=int64(uint64(br+mG)>>(uint(mG)%64))
goto cj
ck:mH=30000
goto cl
cm:mI=80000
goto cn
Q:if cp!=0{goto co
}
eK=1000000
cp:bs=base.I64_extend_i32_u(ak)
if cp!=0{goto cq
}
mJ=10000
cr:if uint64(bs)<uint64(mJ){ct=1
goto T
}
if cp!=0{goto cs
}
mK=100000
ct:if uint64(bs)<uint64(mK){ct=2
goto T
}
if uint64(bs)<=uint64(eK){goto cu
}
ct=4
T: *_i32(a,uint32(l1)+uint32(_consts[84]))=ct
cu:cu=ak-cs
if uint32(int32(uint32(ak)>>1))<=uint32(cs){goto U
}
if uint32(cu)<10001{goto U
}
*_i32(a,uint32(l1)+uint32(_consts[83]))=1
V:if uint64(bs)<=uint64(int64(uint64(eK*7)>>3)){goto s
}
pw= *_i32(a,uint32(l1)+uint32(_consts[83]))
if pw!=0{goto s
}
px= *_i32(a,uint32(l1)+uint32(_consts[148]))
if px!=0{goto s
}
*_i32(a,uint32(l1)+uint32(_consts[149]))=0
s:py= *_i32(a,uint32(l0)+uint32(_consts[150]))
if py==0{goto b
}
pz= *_i32(a,uint32(l0)+uint32(_consts[151]))
if pz!=0{goto b
}
wa= *_i64(a,uint32(l0)+uint32(_consts[122]))
if 20000<uint64(wa){goto b
}
pA= *_i32(a,uint32(l0)+uint32(_consts[146]))
if 1<pA{goto b
}
pB= *_i32(a,uint32(l0)+uint32(_consts[58]))
pC= *_i32(a,uint32(l0)+uint32(_consts[44]))
pD= *_i32(a,uint32(pC)+72)
switch pD-8{case 0:cv=25074960
goto t
default:hj=65535
case 2:goto cv
case 4:goto cw
}
cx:hk=base.I32_extend16_s(hj)
pF= *_i32(a,uint32(l0))
pG= *_i32(a,uint32(pF)+uint32(_consts[152]))
pH= *_i32(a,uint32(l0)+uint32(_consts[44]))
pI= *_i32(a,uint32(pH)+72)
switch pI-8{case 0:cx=25074960
goto u
default:ho=65535
case 2:goto cy
case 4:goto cz
}
cA:hp=base.I32_extend16_s(ho)
pK= *_i32(a,uint32(l0)+uint32(_consts[150]))
if pK==1{goto cB
}
hs=hk*250
cC:if 15<uint32(cu){goto b
}
if uint32(hs)<uint32(cs){goto b
}
pL= *_i32(a,uint32(l0)+uint32(_consts[124]))
ht= *_i32(a,uint32(l0)+uint32(_consts[125]))
hu=2
hv=pL+ht*l4<<(uint(hu)%32)+b<<(uint(hu)%32)
hw=1
pM= *_i32(a,uint32(c))
if l4<=pM{aT=hw
goto W
}
cA= *_i32(a,uint32(hv-ht<<2))
pN=int32(*_u8(a,uint32(cA)+2))
if uint32(pN)<13{aT=hw
goto W
}
pO=int32(*_u16(a,uint32(cA)+8))
hx=24
hy=65535
hz=49
pP=int32(*_u16(a,uint32(cA)+10))
aT=base.B2i32(uint32((pO+hx)&hy)<uint32(hz))&base.B2i32(uint32((pP+hx)&hy)<uint32(hz))
W:pQ= *_i32(a,uint32(c)+8)
if b<=pQ{goto X
}
cB= *_i32(a,uint32(hv-4))
pR=int32(*_u8(a,uint32(cB)+2))
if uint32(pR)<13{goto X
}
pS=int32(*_u16(a,uint32(cB)+8))
hA=24
hB=65535
hC=49
pT=int32(*_u16(a,uint32(cB)+10))
if base.B2i32(uint32((pS+hA)&hB)<uint32(hC))&base.B2i32(uint32((pT+hA)&hB)<uint32(hC))&aT==0{goto b
}
cD:hD= *_i32(a,uint32(l0)+uint32(_consts[44]))
cC=int32(*_u8(a,uint32(hD)+28))
hE= *_i32(a,uint32(l0)+uint32(_consts[147]))
if hE!=0{goto cE
}
p0= *_i32(a,uint32(l0))
p1= *_i32(a,uint32(p0+cC*56)+uint32(_consts[153]))
p2=m.T0[p1].(func(*base.Module,int32,int32,int32,int32)int32)(m,cq,aS,H,G)
a=m.M
p3=m.ExcPending
if p3!=0{goto a
}
hG=p2
cF: *_i32(a,uint32(h)+44)=H+G
hH=1
*_i32(a,uint32(h)+40)=H+hH
*_i32(a,uint32(h)+36)=H-hH
*_i32(a,uint32(h)+32)=H-G
p4= *_i32(a,uint32(l0))
p5= *_i32(a,uint32(p4+cC*56)+uint32(_consts[154]))
m.T0[p5].(func(*base.Module,int32,int32,int32,int32,int32))(m,cq,aS,h+32,G,h+16)
a=m.M
p6=m.ExcPending
if p6!=0{goto a
}
aV=int32(uint32(hG*5)>>3)
p7= *_i32(a,uint32(h)+16)
if uint32(p7)<=uint32(aV){goto b
}
p8= *_i32(a,uint32(h)+20)
if uint32(p8)<=uint32(aV){goto b
}
p9= *_i32(a,uint32(h)+24)
if uint32(p9)<=uint32(aV){goto b
}
qa= *_i32(a,uint32(h)+28)
if uint32(qa)<=uint32(aV){goto b
}
qb=int32(*_u8(a,uint32(cr)+uint32(_consts[155])))
qc=int32(*_u8(a,uint32(cr)+uint32(_consts[156])))
hI= *_i32(a,uint32(l0)+uint32(_consts[100]))
qd= *_i32(a,uint32(hI)+96)
qe= *_i32(a,uint32(hI)+92)
v=0
cG:qf= *_i32(a,uint32(l0)+uint32(_consts[44]))
qg=int32(*_u8(a,uint32(qf)+77))
if qg!=0{goto cH
}
hJ=3
cI:if uint32(hJ)<=uint32(v){goto b
}
hK=0
if v!=0{goto cJ
}
cD=hK
cK:hL=b<<(uint(2-cD)%32)
hM= *_i32(a,uint32(l0)+uint32(_consts[141]))
cE=2
hN=v<<(uint(cE)%32)
qh= *_i32(a,uint32(hM+hN)+40)
hO=0
hP=base.B2i32(v!=hO)<<(uint(cE)%32)
hQ= *_i32(a,uint32(hM+hP)+32)
if v!=0{goto cL
}
cF=hO
cM:hR=l4<<(uint(cE-cF)%32)
hS= *_i32(a,uint32(l0)+uint32(_consts[100]))
qi= *_i32(a,uint32(hS+hN)+40)
hT= *_i32(a,uint32(hP+hS)+32)
cG=int32(int64(hL)+int64(qh+hQ*hR))
cH=int32(int64(hL)+int64(qi+hT*hR))
cI=hK
cN:if int32(uint32(qc)>>(uint(cF)%32))!=cI{goto cO
}
v=v+1
goto cG
co:eK=2000000
goto cp
cq:mJ=20000
goto cr
cs:mK=200000
goto ct
U:if 4999<uint32(cu){goto V
}
*_i32(a,uint32(l1)+uint32(_consts[148]))=1
goto V
t:hg=pB+0
hh=0
if hh<hg{goto cP
}
cw=hh
cQ:if 255<=cw{goto cR
}
hi=cw
cS:pE=int32(*_u16(a,uint32(cv+hi<<1)))
hj=pE
goto cx
cw:cv=25075984
goto t
cv:cv=25075472
goto t
cP:cw=hg
goto cQ
cR:hi=255
goto cS
u:hl=pG+0
hm=0
if hm<hl{goto cT
}
cy=hm
cU:if 255<=cy{goto cV
}
hn=cy
cW:pJ=int32(*_u16(a,uint32(cx+hn<<1)))
ho=pJ
goto cA
cz:cx=25075984
goto u
cy:cx=25075472
goto u
cT:cy=hl
goto cU
cV:hn=255
goto cW
cB:hq=250
if hp<=hq{goto cX
}
cz=hp
cY:if 1000<=cz{goto cZ
}
hr=cz
c0:hs=hr*hk
goto cC
cX:cz=hq
goto cY
cZ:hr=1000
goto c0
X:if aT==0{goto b
}
goto cD
cE:pU= *_i32(a,uint32(hD)+32)
aU=pU>>(uint(base.B2i32(cC==15))%32)
pV=base.I32_div_s(b,aU)
hF=3
pW=base.I32_div_s(l4,aU)
pX= *_i32(a,uint32(l0)+uint32(_consts[94]))
pY=base.I32_div_s(aU+pX-1,aU)
pZ= *_i32(a,uint32(hE+pV<<(uint(hF)%32)+pW*pY<<(uint(hF)%32)))
hG=pZ
goto cF
cH:hJ=1
goto cI
cJ:cD=qe
goto cK
cL:cF=qd
goto cM
cO:al=0
c1:if al!=int32(uint32(qb)>>(uint(cD)%32)){hU=al+cH
qj=int32(*_u8(a,uint32(hU)))
qk=int32(*_u8(a,uint32(cG+al)))
hV=1
ql=int32(uint32(qj+qk)>>(uint(hV)%32))
*_u8(a,uint32(hU))=uint8(ql)
al=al+hV
goto c1
}
cG=cG+hQ
cH=cH+hT
cI=cI+1
goto cN
i:if fF==0{goto v
}
vP= *_i32(a,uint32(c)+4)
if vP<=l4+af{goto v
}
if fu==1{goto c2
}
if u==0{goto v
}
vR= *_i32(a,uint32(l1)+uint32(_consts[63]))
mB=21244
mC=vR+u*mB-mB
c3:vS= *_i32(a,uint32(l1)+uint32(_consts[64]))
base.MemoryCopy(m,mC,vS,int32(21244))
v:vT= *_i32(a,uint32(l0)+uint32(_consts[157]))
m.T0[vT].(func(*base.Module,int32,int32,int32,int32))(m,fA,fB,u,fu)
a=m.M
vU=m.ExcPending
if vU!=0{goto a
}
b=b+af
u=u+1
bS=bS+af<<(uint(bP)%32)
bT=bT-af
goto aK
bZ:qm= *_i32(a,uint32(l1)+uint32(_consts[158]))
qn= *_i32(a,uint32(l0)+uint32(_consts[159]))
if qn!=0{goto c4
}
c5:if F!=0{goto w
}
iB=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
if iB==1{goto w
}
qI= *_i32(a,uint32(l0)+uint32(_consts[160]))
if qI==0{goto m
}
qJ= *_i32(a,uint32(l1)+uint32(_consts[149]))
if qJ!=1{goto m
}
qK=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
if qK&253==0{goto m
}
qL= *_i32(a,uint32(l0))
qM= *_i32(a,uint32(qL)+uint32(_consts[117]))
if qM==0{goto w
}
qN= *_i32(a,uint32(l0)+uint32(_consts[138]))
qO= *_i32(a,uint32(l0)+uint32(_consts[139]))
qP= *_i32(a,uint32(qN+qO*13568)+uint32(_consts[140]))
if qP!=0{goto m
}
w:c4=l&255
Fn29348(m,l0,c,l1,l4,b,c4)
a=m.M
qQ= *_i32(a,uint32(l1)+uint32(_consts[161]))
c5= *_i32(a,uint32(qQ))
qR=int32(*_u16(a,uint32(c5)+155))
iC=qR& -8
*_u16(a,uint32(c5)+155)=uint16(iC)
qS=int32(*_u8(a,uint32(l0)+uint32(_consts[96])))
if qS!=0{goto c6
}
c7:iT=int32(*_u8(a,uint32(l0)+uint32(_consts[162])))
qX= *_i32(a,uint32(l0)+uint32(_consts[160]))
if qX==0{ar=iT
goto Y
}
qY= *_i32(a,uint32(l1)+uint32(_consts[84]))
if 1<uint32(qY){ar=iT
goto Y
}
qZ= *_i32(a,uint32(l0)+uint32(_consts[44]))
q0=int32(*_u8(a,uint32(qZ)+28))
ar=q0
Y:q1= *_i32(a,uint32(l0)+uint32(_consts[163]))
if q1==0{aY=ar
goto x
}
q2= *_i32(a,uint32(l0)+uint32(_consts[151]))
if q2==0{aY=ar
goto x
}
q3= *_i32(a,uint32(l0))
q4= *_i32(a,uint32(q3)+uint32(_consts[164]))
if q4==0{aY=ar
goto x
}
*_i32(a,uint32(l1)+uint32(_consts[85]))=1
q5= *_i32(a,uint32(l0)+uint32(_consts[44]))
q6=int32(*_u8(a,uint32(q5)+28))
aY=q6
x:if F!=0{goto c8
}
iU=aY
c9:q7= *_i32(a,uint32(l1)+uint32(_consts[84]))
if q7!=0{goto da
}
db:I=iU&255
dg=0
q8= *_i32(a,uint32(l0)+uint32(_consts[165]))
dh= *_i32(a,uint32(l0)+uint32(_consts[166]))
q9=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
J=int32(*_u8(a,uint32(q9)+uint32(_consts[133])))
ra=base.I32_div_s(l4,J)
iV=160
rb=base.I32_div_s(b,J)
iW=q8+dh*ra*iV+rb*iV
rc= *_i32(a,uint32(c)+4)
iX=rc-l4
di=int32(*_u8(a,uint32(I)+uint32(_consts[133])))
dj=int32(*_u8(a,uint32(I)+uint32(_consts[134])))
rd= *_i32(a,uint32(c)+12)
iY=rd-b
re= *_i32(a,uint32(l0)+uint32(_consts[44]))
K= *_i32(a,uint32(re)+32)
if iY<K{goto Z
}
if iX<K{goto Z
}
iZ=2
aZ=dg
dk=dg
dc:if K<=aZ{goto aa
}
dl=w
a0=0
dd:if K<=a0{goto de
}
rf= *_i32(a,uint32(l0)+uint32(_consts[125]))
rg=base.I32_div_u_s(aZ,J)
i0=160
rh=base.I32_div_u_s(a0,J)
i1=iW+rg*dh*i0+rh*i0
*_i32(a,uint32(dl+dk*rf))=i1
*_u8(a,uint32(i1))=uint8(I)
dl=dl+di<<(uint(iZ)%32)
a0=a0+di
goto dd
c4:am= *_i32(a,uint32(l0)+uint32(_consts[100]))
qo=int32(*_u8(a,uint32(cJ)+77))
if qo!=0{goto df
}
cK=3
dg:aW=l&255
hZ=0
*_i32(a,uint32(l1)+uint32(_consts[101]))=am
if hZ<cK{goto dh
}
cL=hZ
di:if 3<=cL{goto dj
}
h0=cL
dk:h1=int32(1)<<(uint(aW)%32)
aX=0
an=aX
cM=aX
cN=am+40
dl:if an!=h0*72{goto dm
}
ap= *_i32(a,uint32(l0)+uint32(_consts[168]))
qr=int32(*_u8(a,uint32(l0)+uint32(_consts[169])))
if qr!=6{goto dn
}
qt=Fn27445(m,l0,l1)
a=m.M
qu=m.ExcPending
if qu!=0{goto a
}
aq=qt
do: *_i32(a,uint32(l1)+uint32(_consts[170]))=aq
h7= *_i32(a,uint32(l1)+uint32(_consts[59]))
h8=256-ap
if aq<h8{goto dp
}
h9=h8
dq:if aq<ap{goto dr
}
ia=h9
ds:cR=ia-h7
ib=cR>>31
qv=base.I32_div_s(ap,int32(4))
ic=0
id=(cR^ib-ib+qv)&(ic-ap)
if cR<ic{goto dt
}
ie=id
du:ig=ie+h7
if ig<=1{goto dv
}
cS=ig
dw:qw= *_i32(a,uint32(l0)+uint32(_consts[58]))
ih=cS-qw
*_i32(a,uint32(l1)+uint32(_consts[171]))=ih
*_i32(a,uint32(l1)+uint32(_consts[172]))=ih
Fn29348(m,l0,c,l1,l4,b,aW)
a=m.M
qx= *_i32(a,uint32(l1)+uint32(_consts[161]))
cT= *_i32(a,uint32(qx))
qy=int32(*_u16(a,uint32(cT)+155))
ii=qy& -8
*_u16(a,uint32(cT)+155)=uint16(ii)
qz=int32(*_u8(a,uint32(l0)+uint32(_consts[96])))
if qz!=0{goto dx
}
dy:qE= *_i32(a,uint32(l1)+uint32(_consts[161]))
iz= *_i32(a,uint32(qE))
*_i32(a,uint32(iz)+4)=cS
qF=int32(*_u16(a,uint32(iz)+155))
iA=0
Fn27462(m,l0,l1,qF&7,iA)
a=m.M
qG= *_i32(a,uint32(l1)+uint32(_consts[173]))
qH= *_i32(a,uint32(l1)+uint32(_consts[172]))
*_i32(a,uint32(l1)+uint32(_consts[173]))=qG|base.B2i32(qH!=iA)
goto c5
df:cK=1
goto dg
dh:cL=cK
goto di
dj:h0=3
goto dk
dm:cO=0
cP=2
cQ=base.B2i32(an!=cO)<<(uint(cP)%32)
qp= *_i32(a,uint32(am+16+cQ))
qq= *_i32(a,uint32(cQ+(am+24)))
h2= *_i32(a,uint32(cN))
ao=l1+an
h3= *_i32(a,uint32(cQ+(am+32)))
*_i32(a,uint32(ao+40))=h3
*_i32(a,uint32(ao+36))=qq
*_i32(a,uint32(ao+32))=qp
*_i32(a,uint32(ao+28))=h2
h4=l1+cM
h5= *_i32(a,uint32(h4+248))
h6= *_i32(a,uint32(h4+244))
*_i32(a,uint32(ao+24))=h2+h3*((l4-base.B2i32(h5!=cO)&l4&base.B2i32(h1&131077!=aX))<<(uint(cP)%32)>>(uint(h5)%32))+(b-base.B2i32(h6!=cO)&b&base.B2i32(h1&65539!=aX))<<(uint(cP)%32)>>(uint(h6)%32)
an=an+72
cM=cM+1336
cN=cN+4
goto dl
dn:qs= *_i32(a,uint32(l0)+uint32(_consts[58]))
aq=qs
goto do
dp:h9=aq
goto dq
dr:ia=ap
goto ds
dt:ie=0-id
goto du
dv:cS=1
goto dw
dx:ij=0
qA= *_i32(a,uint32(l0)+uint32(_consts[174]))
if qA==ij{goto dz
}
iy=ij
dA:Fn27462(m,l0,l1,iy,0)
a=m.M
goto dy
dz:qB=int32(*_u8(a,uint32(l0)+uint32(_consts[115])))
if qB!=0{goto dB
}
ik=253708
dC:il= *_i32(a,uint32(l0+ik))
if il!=0{goto dD
}
c3=0
dE:qD=ii|c3
*_u16(a,uint32(cT)+155)=uint16(qD)
iy=c3
goto dA
dB:ik=442776
goto dC
dD:qC= *_i32(a,uint32(l0)+uint32(_consts[116]))
im=qC-l4
in=int32(*_u8(a,uint32(aW)+uint32(_consts[175])))
if im<in{goto dF
}
cU=in
dG:io=0
if io<cU{goto dH
}
ip=io
dI:cV= *_i32(a,uint32(l0)+uint32(_consts[94]))
iq=cV-b
ir=int32(*_u8(a,uint32(aW)+uint32(_consts[176])))
if iq<ir{goto dJ
}
cW=ir
dK:is=0
if is<cW{goto dL
}
it=is
dM:cX=8
cY=il+l4*cV+b
cZ=0
dN:if cZ!=ip{goto dO
}
c3=cX&7
goto dE
dF:cU=im
goto dG
dH:ip=cU
goto dI
dJ:cW=iq
goto dK
dL:it=cW
goto dM
dO:c0=cX
c1=cY
c2=it
dP:if c2==0{cX=c0
cY=cY+cV
cZ=cZ+1
goto dN
}
iu=c0&255
iv=int32(*_u8(a,uint32(c1)))
if uint32(iu)<uint32(iv){goto dQ
}
iw=iv
dR:ix=1
c0=iw
c1=c1+ix
c2=c2-ix
goto dP
dQ:iw=iu
goto dR
y:ju=0
*_i32(a,uint32(l1)+uint32(_consts[177]))=ju
rt= *_i32(a,uint32(l0)+uint32(_consts[178]))
if rt==ju{goto ab
}
if l&255==15{goto dS
}
dD=1
dT:jv=0
dE=jv
dF=jv
dU:if dD==dE{goto ab
}
dG=dD
dH=hW+(bS+hX*(l4<<(uint(bP)%32)))
dV:if dG==0{goto dW
}
ru= *_i32(a,uint32(l0)+uint32(_consts[125]))
dI= *_i32(a,uint32(dH+dF*ru))
if dI!=0{goto dX
}
dY:dG=dG-1
dH=dH- -64
goto dV
m:if iB!=2{goto y
}
dr=l&255
Fn29348(m,l0,c,l1,l4,b,dr)
a=m.M
rl= *_i32(a,uint32(l1)+uint32(_consts[161]))
ds= *_i32(a,uint32(rl))
rm=int32(*_u16(a,uint32(ds)+155))
jd=rm& -8
*_u16(a,uint32(ds)+155)=uint16(jd)
rn=int32(*_u8(a,uint32(l0)+uint32(_consts[96])))
if rn!=0{goto dZ
}
d0:Fn29803(m,l0,c,l1,l1,l4,b)
a=m.M
rs=m.ExcPending
if rs!=0{goto a
}
goto y
c6:iD=0
qT= *_i32(a,uint32(l0)+uint32(_consts[174]))
if qT==iD{goto d1
}
iS=iD
d2:Fn27462(m,l0,l1,iS,0)
a=m.M
goto c7
d1:qU=int32(*_u8(a,uint32(l0)+uint32(_consts[115])))
if qU!=0{goto d3
}
iE=253708
d4:iF= *_i32(a,uint32(l0+iE))
if iF!=0{goto d5
}
df=0
d6:qW=iC|df
*_u16(a,uint32(c5)+155)=uint16(qW)
iS=df
goto d2
d3:iE=442776
goto d4
d5:qV= *_i32(a,uint32(l0)+uint32(_consts[116]))
iG=qV-l4
iH=int32(*_u8(a,uint32(c4)+uint32(_consts[175])))
if iG<iH{goto d7
}
c6=iH
d8:iI=0
if iI<c6{goto d9
}
iJ=iI
ea:c7= *_i32(a,uint32(l0)+uint32(_consts[94]))
iK=c7-b
iL=int32(*_u8(a,uint32(c4)+uint32(_consts[176])))
if iK<iL{goto eb
}
c8=iL
ec:iM=0
if iM<c8{goto ed
}
iN=iM
ee:c9=8
da=iF+l4*c7+b
db=0
ef:if db!=iJ{goto eg
}
df=c9&7
goto d6
d7:c6=iG
goto d8
d9:iJ=c6
goto ea
eb:c8=iK
goto ec
ed:iN=c8
goto ee
eg:dc=c9
dd=da
de=iN
eh:if de==0{c9=dc
da=da+c7
db=db+1
goto ef
}
iO=dc&255
iP=int32(*_u8(a,uint32(dd)))
if uint32(iO)<uint32(iP){goto ei
}
iQ=iP
ej:iR=1
dc=iQ
dd=dd+iR
de=de-iR
goto eh
ei:iQ=iO
goto ej
c8:iU=l
goto c9
da: *_i32(a,uint32(l1)+uint32(_consts[179]))=1
goto db
aa:goto y
Z:i2=3
if uint32(i2)<=uint32(I){goto ek
}
i3=I
el:L=dg
i4=dj
em:if K<=L{goto aa
}
i5=0
i6=iX-L
dm=di
N=i5
as=i4
en:if N<K{goto eo
}
L=L+as
i4=as
goto em
de:aZ=aZ+dj
dk=dk+dj<<(uint(iZ)%32)
goto dc
ek:i3=i2
goto el
z: *_u8(a,uint32(i9))=uint8(dp)
dm=a1
N=a1+N
as=dq
goto en
ac:a1=dm
dp=i3
dq=as
goto z
eo:ri= *_i32(a,uint32(l0)+uint32(_consts[125]))
i7=2
rj=base.I32_div_s(L,J)
i8=160
rk=base.I32_div_s(N,J)
i9=iW+dh*rj*i8+rk*i8
*_i32(a,uint32(w+ri*L<<(uint(i7)%32)+N<<(uint(i7)%32)))=i9
if i6<=i5{goto ac
}
ja=iY-N
if ja<=0{goto ac
}
jb=dm
x=I
jc=as
ep:if x<=0{a1=jb
dp=x
dq=jc
goto z
}
dn=int32(*_u8(a,uint32(x)+uint32(_consts[134])))
do=int32(*_u8(a,uint32(x)+uint32(_consts[133])))
if base.B2i32(dn<=i6)&base.B2i32(do<=ja)!=0{a1=do
dp=x
dq=dn
goto z
}
jb=do
x=x-3
jc=dn
goto ep
dZ:je=0
ro= *_i32(a,uint32(l0)+uint32(_consts[174]))
if ro==je{goto eq
}
jt=je
er:Fn27462(m,l0,l1,jt,0)
a=m.M
goto d0
eq:rp=int32(*_u8(a,uint32(l0)+uint32(_consts[115])))
if rp!=0{goto es
}
jf=253708
et:jg= *_i32(a,uint32(l0+jf))
if jg!=0{goto eu
}
dC=0
ev:rr=jd|dC
*_u16(a,uint32(ds)+155)=uint16(rr)
jt=dC
goto er
es:jf=442776
goto et
eu:rq= *_i32(a,uint32(l0)+uint32(_consts[116]))
jh=rq-l4
ji=int32(*_u8(a,uint32(dr)+uint32(_consts[175])))
if jh<ji{goto ew
}
dt=ji
ex:jj=0
if jj<dt{goto ey
}
jk=jj
ez:du= *_i32(a,uint32(l0)+uint32(_consts[94]))
jl=du-b
jm=int32(*_u8(a,uint32(dr)+uint32(_consts[176])))
if jl<jm{goto eA
}
dv=jm
eB:jn=0
if jn<dv{goto eC
}
jo=jn
eD:dw=8
dx=jg+l4*du+b
dy=0
eE:if dy!=jk{goto eF
}
dC=dw&7
goto ev
ew:dt=jh
goto ex
ey:jk=dt
goto ez
eA:dv=jl
goto eB
eC:jo=dv
goto eD
eF:dz=dw
dA=dx
dB=jo
eG:if dB==0{dw=dz
dx=dx+du
dy=dy+1
goto eE
}
jp=dz&255
jq=int32(*_u8(a,uint32(dA)))
if uint32(jp)<uint32(jq){goto eH
}
jr=jq
eI:js=1
dz=jr
dA=dA+js
dB=dB-js
goto eG
eH:jr=jp
goto eI
ab:Fn29372(m,l0,l1,c,w,d+172,l4,b,l&255,qm)
a=m.M
rx=m.ExcPending
if rx!=0{goto a
}
goto i
dS:dD=2
goto dT
dW:dE=dE+1
dF=dF- -64
goto dU
dX:rv=int32(*_u16(a,uint32(dI)+155))
rw=rv&34815|2048
*_u16(a,uint32(dI)+155)=uint16(rw)
goto dY
b0:dJ=1
goto b1
A:vL= *_i32(a,uint32(l0)+uint32(_consts[180]))
if vL!=1{goto i
}
vM= *_i32(a,uint32(l0)+uint32(_consts[41]))
if vM!=1{goto i
}
vN= *_i32(a,uint32(l0)+uint32(_consts[181]))
if vN!=1{goto i
}
bm=0
bn= -2464
eJ:if bn!=0{goto eK
}
goto i
b2:at=l&255
Fn29348(m,l0,c,l1,l4,b,at)
a=m.M
rA= *_i32(a,uint32(l1)+uint32(_consts[161]))
dK= *_i32(a,uint32(rA))
rB=int32(*_u16(a,uint32(dK)+155))
jx=rB& -8
*_u16(a,uint32(dK)+155)=uint16(jx)
rC=int32(*_u8(a,uint32(l0)+uint32(_consts[96])))
if rC!=0{goto eL
}
eM:Fn29803(m,l0,c,l1,l1,l4,b)
a=m.M
rH=m.ExcPending
if rH!=0{goto a
}
O=Fn26113(m,1,124)
a=m.M
if O!=0{goto eN
}
eO: *_i32(a,uint32(l1)+uint32(_consts[158]))=O
if O!=0{goto eP
}
rJ= *_i32(a,uint32(l1)+uint32(_consts[182]))
Fn26098(m,rJ,2,9306008,0)
a=m.M
rK=m.ExcPending
if rK!=0{goto a
}
rL= *_i32(a,uint32(l1)+uint32(_consts[158]))
jO=rL
eQ:Fn29350(m,l0,l1,c,w,d+172,l4,b,at,d+220,d+224,1,jO)
a=m.M
rM=m.ExcPending
if rM!=0{goto a
}
rN= *_i32(a,uint32(l1)+uint32(_consts[158]))
dV=0
rO=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
Fn27549(m,rN,dJ,dV,dV,rO)
a=m.M
*_i32(a,uint32(l1)+uint32(_consts[158]))=dV
goto A
eL:jy=0
rD= *_i32(a,uint32(l0)+uint32(_consts[174]))
if rD==jy{goto eR
}
jN=jy
eS:Fn27462(m,l0,l1,jN,0)
a=m.M
goto eM
eR:rE=int32(*_u8(a,uint32(l0)+uint32(_consts[115])))
if rE!=0{goto eT
}
jz=253708
eU:jA= *_i32(a,uint32(l0+jz))
if jA!=0{goto eV
}
dU=0
eW:rG=jx|dU
*_u16(a,uint32(dK)+155)=uint16(rG)
jN=dU
goto eS
eT:jz=442776
goto eU
eV:rF= *_i32(a,uint32(l0)+uint32(_consts[116]))
jB=rF-l4
jC=int32(*_u8(a,uint32(at)+uint32(_consts[175])))
if jB<jC{goto eX
}
dL=jC
eY:jD=0
if jD<dL{goto eZ
}
jE=jD
e0:dM= *_i32(a,uint32(l0)+uint32(_consts[94]))
jF=dM-b
jG=int32(*_u8(a,uint32(at)+uint32(_consts[176])))
if jF<jG{goto e1
}
dN=jG
e2:jH=0
if jH<dN{goto e3
}
jI=jH
e4:dO=8
dP=jA+l4*dM+b
dQ=0
e5:if dQ!=jE{goto e6
}
dU=dO&7
goto eW
eX:dL=jB
goto eY
eZ:jE=dL
goto e0
e1:dN=jF
goto e2
e3:jI=dN
goto e4
e6:dR=dO
dS=dP
dT=jI
e7:if dT==0{dO=dR
dP=dP+dM
dQ=dQ+1
goto e5
}
jJ=dR&255
jK=int32(*_u8(a,uint32(dS)))
if uint32(jJ)<uint32(jK){goto e8
}
jL=jK
e9:jM=1
dR=jL
dS=dS+jM
dT=dT-jM
goto e7
e8:jL=jJ
goto e9
eN: *_u8(a,uint32(O)+1)=uint8(at)
rI=0
*_u8(a,uint32(O))=uint8(rI)
goto eO
eP:jO=O
goto eQ
b3:au=l&255
Fn29348(m,l0,c,l1,l4,b,au)
a=m.M
rP= *_i32(a,uint32(l1)+uint32(_consts[161]))
dW= *_i32(a,uint32(rP))
rQ=int32(*_u16(a,uint32(dW)+155))
jQ=rQ& -8
*_u16(a,uint32(dW)+155)=uint16(jQ)
rR=int32(*_u8(a,uint32(l0)+uint32(_consts[96])))
if rR!=0{goto fa
}
fb:if F!=0{goto fc
}
rW=int32(*_u8(a,uint32(l0)+uint32(_consts[162])))
j7=rW
fd:P=j7&255
d7=0
rX= *_i32(a,uint32(l0)+uint32(_consts[165]))
d8= *_i32(a,uint32(l0)+uint32(_consts[166]))
rY=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
Q=int32(*_u8(a,uint32(rY)+uint32(_consts[133])))
rZ=base.I32_div_s(l4,Q)
j8=160
r0=base.I32_div_s(b,Q)
j9=rX+d8*rZ*j8+r0*j8
r1= *_i32(a,uint32(c)+4)
ka=r1-l4
d9=int32(*_u8(a,uint32(P)+uint32(_consts[133])))
ea=int32(*_u8(a,uint32(P)+uint32(_consts[134])))
r2= *_i32(a,uint32(c)+12)
kb=r2-b
r3= *_i32(a,uint32(l0)+uint32(_consts[44]))
R= *_i32(a,uint32(r3)+32)
if kb<R{goto ad
}
if ka<R{goto ad
}
kc=2
a2=d7
eb=d7
fe:if R<=a2{goto ae
}
ec=w
a3=0
ff:if R<=a3{goto fg
}
r4= *_i32(a,uint32(l0)+uint32(_consts[125]))
r5=base.I32_div_u_s(a2,Q)
kd=160
r6=base.I32_div_u_s(a3,Q)
ke=j9+r5*d8*kd+r6*kd
*_i32(a,uint32(ec+eb*r4))=ke
*_u8(a,uint32(ke))=uint8(P)
ec=ec+d9<<(uint(kc)%32)
a3=a3+d9
goto ff
fa:jR=0
rS= *_i32(a,uint32(l0)+uint32(_consts[174]))
if rS==jR{goto fh
}
j6=jR
fi:Fn27462(m,l0,l1,j6,0)
a=m.M
goto fb
fh:rT=int32(*_u8(a,uint32(l0)+uint32(_consts[115])))
if rT!=0{goto fj
}
jS=253708
fk:jT= *_i32(a,uint32(l0+jS))
if jT!=0{goto fl
}
d6=0
fm:rV=jQ|d6
*_u16(a,uint32(dW)+155)=uint16(rV)
j6=d6
goto fi
fj:jS=442776
goto fk
fl:rU= *_i32(a,uint32(l0)+uint32(_consts[116]))
jU=rU-l4
jV=int32(*_u8(a,uint32(au)+uint32(_consts[175])))
if jU<jV{goto fn
}
dX=jV
fo:jW=0
if jW<dX{goto fp
}
jX=jW
fq:dY= *_i32(a,uint32(l0)+uint32(_consts[94]))
jY=dY-b
jZ=int32(*_u8(a,uint32(au)+uint32(_consts[176])))
if jY<jZ{goto fr
}
dZ=jZ
fs:j0=0
if j0<dZ{goto ft
}
j1=j0
fu:d0=8
d1=jT+l4*dY+b
d2=0
fv:if d2!=jX{goto fw
}
d6=d0&7
goto fm
fn:dX=jU
goto fo
fp:jX=dX
goto fq
fr:dZ=jY
goto fs
ft:j1=dZ
goto fu
fw:d3=d0
d4=d1
d5=j1
fx:if d5==0{d0=d3
d1=d1+dY
d2=d2+1
goto fv
}
j2=d3&255
j3=int32(*_u8(a,uint32(d4)))
if uint32(j2)<uint32(j3){goto fy
}
j4=j3
fz:j5=1
d3=j4
d4=d4+j5
d5=d5-j5
goto fx
fy:j4=j2
goto fz
fc:j7=l
goto fd
fA:U=Fn26113(m,1,124)
a=m.M
if U!=0{goto fB
}
fC: *_i32(a,uint32(l1)+uint32(_consts[158]))=U
if U!=0{goto fD
}
sb= *_i32(a,uint32(l1)+uint32(_consts[182]))
Fn26098(m,sb,2,9306008,0)
a=m.M
sc=m.ExcPending
if sc!=0{goto a
}
sd= *_i32(a,uint32(l1)+uint32(_consts[158]))
kq=sd
fE:Fn29350(m,l0,l1,c,w,d+172,l4,b,au,d+220,d+224,1,kq)
a=m.M
se=m.ExcPending
if se!=0{goto a
}
sf= *_i32(a,uint32(l1)+uint32(_consts[158]))
ei=0
sg=int32(*_u8(a,uint32(l0)+uint32(_consts[98])))
Fn27549(m,sf,dJ,ei,ei,sg)
a=m.M
*_i32(a,uint32(l1)+uint32(_consts[158]))=ei
goto A
ae:goto fA
ad:kf=3
if uint32(kf)<=uint32(P){goto fF
}
kg=P
fG:S=d7
kh=ea
fH:if R<=S{goto ae
}
ki=0
kj=ka-S
ed=d9
T=ki
av=kh
fI:if T<R{goto fJ
}
S=S+av
kh=av
goto fH
fg:a2=a2+ea
eb=eb+ea<<(uint(kc)%32)
goto fe
fF:kg=kf
goto fG
B: *_u8(a,uint32(km))=uint8(eg)
ed=a4
T=a4+T
av=eh
goto fI
af:a4=ed
eg=kg
eh=av
goto B
fJ:r7= *_i32(a,uint32(l0)+uint32(_consts[125]))
kk=2
r8=base.I32_div_s(S,Q)
kl=160
r9=base.I32_div_s(T,Q)
km=j9+d8*r8*kl+r9*kl
*_i32(a,uint32(w+r7*S<<(uint(kk)%32)+T<<(uint(kk)%32)))=km
if kj<=ki{goto af
}
kn=kb-T
if kn<=0{goto af
}
ko=ed
y=P
kp=av
fK:if y<=0{a4=ko
eg=y
eh=kp
goto B
}
ee=int32(*_u8(a,uint32(y)+uint32(_consts[134])))
ef=int32(*_u8(a,uint32(y)+uint32(_consts[133])))
if base.B2i32(ee<=kj)&base.B2i32(ef<=kn)!=0{a4=ef
eg=y
eh=ee
goto B
}
ko=ef
y=y-3
kp=ee
goto fK
fB: *_u8(a,uint32(U)+1)=uint8(au)
sa=0
*_u8(a,uint32(U))=uint8(sa)
goto fC
fD:kq=U
goto fE
b4:ky=base.I32_ctz(kx)-2
if 5<=uint32(ky){goto fL
}
kz=ky*3
fM:el=kz
goto b5
fL:kz=6
goto fM
b7:ax=ku
W=em
eo=kB+em*28
a6=en
fN:if kv<=ax{goto fO
}
sw= *_i32(a,uint32(l0)+uint32(_consts[116]))
if base.B2i32(ax<(sp+7)>>2&-2)&base.B2i32(aw<sw)==0{goto fP
}
kG=W<<3
kH=int32(*_u8(a,uint32(V)+uint32(_consts[183])))
X=ss+(aw>>(uint(kH)%32)*sr+ax>>(uint(kH)%32))*200
sx= *_i32(a,uint32(X)+140)
kI=4
*_i64(a,uint32(kD+kG))=base.I64_extend_i32_s(sx<<(uint(kI)%32))
sy= *_i32(a,uint32(X)+136)
*_i64(a,uint32(kC+kG))=base.I64_extend_i32_s(sy<<(uint(kI)%32))
a8=kB+W*28
sz= *_i32(a,uint32(X)+188)
*_i32(a,uint32(a8)+24)=sz
wb= *_i64(a,uint32(X)+180)
*_i64(a,uint32(a8)+16)=wb
wc= *_i64(a,uint32(X)+172)
*_i64(a,uint32(a8)+8)=wc
wd= *_i64(a,uint32(X)+164)
*_i64(a,uint32(a8))=wd
kJ=a6+1
fQ:ax=kA+ax
W=W+1
eo=eo+28
a6=kJ
goto fN
fO:aw=aw+sv
em=W
en=a6
goto b6
fP:kF=W<<3
mL=9223372036854775807
*_i64(a,uint32(kC+kF))=mL
*_i64(a,uint32(kF+kD))=mL
a7=0
fR:if a7==28{kJ=a6
goto fQ
}
*_i32(a,uint32(a7+eo))= -2147450880
a7=a7+4
goto fR
fS:kK=int32(*_u8(a,uint32(l0)+uint32(_consts[184])))
kL=int32(*_u8(a,uint32(l0)+uint32(_consts[185])))
kM=int32(*_u8(a,uint32(l0)+uint32(_consts[186])))
kN=int32(*_u8(a,uint32(l0)+uint32(_consts[187])))
kO=0
if base.I32_popcnt(kN)!=1{ep=kO
goto ag
}
kP=base.I32_ctz(kN)
if 7<uint32(kP){ep=kO
goto ag
}
ep=base.I32_wrap_i64(int64(base.Ui64(int64(1084251531714232320))>>(uint(base.I64_extend_i32_u(kP<<3))%64)))
ag:kQ=ep&255
if uint32(kM)<uint32(kQ){goto fT
}
eq=kQ
fU:sH= *_i32(a,uint32(l0)+uint32(_consts[44]))
ba=int32(*_u8(a,uint32(sH)+28))
if uint32(eq)<uint32(ba){goto fV
}
kR=ba
fW: *_u8(a,uint32(l1)+uint32(_consts[188]))=uint8(kR)
kS=0
if base.I32_popcnt(kL)!=1{er=kS
goto ah
}
kT=base.I32_ctz(kL)
if 7<uint32(kT){er=kS
goto ah
}
er=base.I32_wrap_i64(int64(base.Ui64(int64(1084251531714232320))>>(uint(base.I64_extend_i32_u(kT<<3))%64)))
ah:kU=er&255
if uint32(kU)<uint32(kK){goto fX
}
es=kU
fY:if uint32(es)<uint32(ba){goto fZ
}
kV=ba
f0: *_u8(a,uint32(l1)+uint32(_consts[189]))=uint8(kV)
sI=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
if sI&253==0{goto f
}
sJ= *_i32(a,uint32(l0)+uint32(_consts[190]))
if sJ!=0{goto f
}
if f!=15{goto f
}
sK=int32(*_u8(a,uint32(l0)+uint32(_consts[191])))
if sK==0{goto f
}
sL= *_i32(a,uint32(l0)+uint32(_consts[116]))
if sL<l4+32{goto f
}
sM= *_i32(a,uint32(l0)+uint32(_consts[94]))
if sM<b+32{goto f
}
sN= *_i32(a,uint32(l0))
sO=int32(*_u8(a,uint32(l0)+uint32(_consts[129])))
sP=int32(*_u8(a,uint32(sN+sO)+256))
if sP&254==4{goto f
}
j=d+224
et=0
base.MemoryFill(m,j,et,int32(52))
q=float32(0)
sQ=m.G0
k=sQ-32
m.G0=k
sR= *_i32(a,uint32(l0)+uint32(_consts[44]))
kW=int32(*_u8(a,uint32(sR)+28))
sS=int32(*_u8(a,uint32(kW)+uint32(_consts[192])))
kX=4
kY=int32(uint32(sS)>>(uint(kX)%32))
sT=int32(*_u8(a,uint32(kW)+uint32(_consts[193])))
kZ=int32(uint32(sT)>>(uint(kX)%32))
sU= *_i32(a,uint32(l1)+uint32(_consts[194]))
sV= *_i32(a,uint32(l1)+uint32(_consts[195]))
switch sV-8{case 0:eu=25073424
goto C
default:k3=65535
case 2:goto f1
case 4:goto f2
}
f3:sX= *_i32(a,uint32(l1)+uint32(_consts[195]))
eN=float32(3.4028235e+38)
bb=et
eO=q
eP=q
eQ=q
eR=eN
eS=eN
eT=eN
eU=q
eV=q
eW=q
eX=q
eY=q
eZ=q
f4:if kZ!=bb{goto f5
}
ad=base.F32_convert_i32_u(kZ*kY)
fa=base.F32_div(eY,ad)
*_f32(a,uint32(j)+48)=base.F32_sub(base.F32_div(eZ,ad),base.F32_mul(fa,fa))
fb=base.F32_div(eW,ad)
*_f32(a,uint32(j)+44)=base.F32_sub(base.F32_div(eX,ad),base.F32_mul(fb,fb))
fc=base.F32_div(eU,ad)
*_f32(a,uint32(j)+40)=base.F32_sub(base.F32_div(eV,ad),base.F32_mul(fc,fc))
*_f32(a,uint32(j)+36)=eR
*_f32(a,uint32(j)+32)=eT
*_f32(a,uint32(j)+28)=eS
*_f32(a,uint32(j)+24)=eO
*_f32(a,uint32(j)+20)=eQ
*_f32(a,uint32(j)+16)=eP
k5=base.I32_extend16_s(k3)>>(uint(sX-8)%32)
p=base.F32_mul(base.F32_convert_i32_u(k5*k5),float32(0.00390625))
fd=float32(0)
az=base.I32_reinterpret_f32(p)
if az<=1054086095{goto f6
}
if uint32(az)<=2139095039{goto ai
}
bF=p
D: *_f32(a,uint32(j)+12)=bF
*_f32(a,uint32(j)+8)=fa
*_f32(a,uint32(j)+4)=fb
*_f32(a,uint32(j))=fc
m.G0=k+32
s5=Fn29410(m,l0,l1,d+224)
a=m.M
s6=m.ExcPending
if s6!=0{goto a
}
k6=int32(*_u8(a,uint32(l1)+uint32(_consts[188])))
if uint32(s5)<uint32(k6){goto f7
}
k7=k6
f8:k8=int32(*_u8(a,uint32(l1)+uint32(_consts[189])))
if uint32(k7)<=uint32(k8){ey=k8
goto aj
}
s9=Fn29410(m,l0,l1,d+224)
a=m.M
ta=m.ExcPending
if ta!=0{goto a
}
k9=int32(*_u8(a,uint32(l1)+uint32(_consts[188])))
if uint32(k9)<=uint32(s9){ey=k9
goto aj
}
tb=Fn29410(m,l0,l1,d+224)
a=m.M
tc=m.ExcPending
if tc!=0{goto a
}
ey=tb
aj: *_u8(a,uint32(l1)+uint32(_consts[188]))=uint8(ey)
f:td= *_i32(a,uint32(l0)+uint32(_consts[196]))
te= *_i32(a,uint32(l0)+uint32(_consts[197]))
if te==0{goto E
}
tf= *_i32(a,uint32(l0)+uint32(_consts[76]))
if tf!=0{goto f9
}
tg= *_i32(a,uint32(l0))
th= *_i32(a,uint32(tg)+uint32(_consts[198]))
if th==0{goto ga
}
ti=int32(*_u8(a,uint32(l0)+uint32(_consts[60])))
ez=base.B2i32(ti==1)
ak:if ez==0{goto al
}
tj=int32(*_u8(a,uint32(l0)+uint32(_consts[60])))
if tj!=1{goto al
}
tk= *_i32(a,uint32(l0)+uint32(_consts[199]))
if tk==0{goto E
}
al:tl= *_i32(a,uint32(l0)+uint32(_consts[159]))
if tl==0{goto E
}
eA=Fn26111(m,8,19304)
a=m.M
*_i32(a,uint32(l1)+uint32(_consts[200]))=eA
if eA!=0{goto gb
}
tm= *_i32(a,uint32(l1)+uint32(_consts[182]))
Fn26098(m,tm,2,8958096,0)
a=m.M
tn=m.ExcPending
if tn!=0{goto a
}
to= *_i32(a,uint32(l1)+uint32(_consts[200]))
r=to
gc:tp= *_i32(a,uint32(l0)+uint32(_consts[201]))
tq= *_i32(a,uint32(c)+16)
tr= *_i32(a,uint32(tp+tq<<2))
*_i32(a,uint32(l1)+uint32(_consts[202]))=l1+l4&31+4484
*_i32(a,uint32(l1)+uint32(_consts[203]))=b+tr
la= *_i32(a,uint32(l0)+uint32(_consts[44]))
ts=int32(*_u8(a,uint32(la)+28))
tt=int32(*_u8(a,uint32(la)+77))
if tt!=0{goto gd
}
lb=3
ge:Fn27580(m,l1,r,l4,b,ts,lb)
a=m.M
base.MemoryCopy(m,r+328,l1+151592,int32(1432))
tu= *_i32(a,uint32(l1)+uint32(_consts[204]))
*_i32(a,uint32(r)+1760)=tu
tv= *_i32(a,uint32(l1)+uint32(_consts[205]))
base.MemoryCopy(m,r+1764,tv,int32(192))
tw= *_i32(a,uint32(l0)+uint32(_consts[180]))
if tw==1{goto gf
}
gg:base.MemoryCopy(m,r+4424,l1+97212,int32(14872))
tx= *_i32(a,uint32(l0)+uint32(_consts[165]))
ty= *_i32(a,uint32(l0)+uint32(_consts[166]))
tz=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
lc=int32(*_u8(a,uint32(tz)+uint32(_consts[133])))
tA=base.I32_div_s(l4,lc)
ld=160
tB=base.I32_div_s(b,lc)
tC= *_i32(a,uint32(tx+ty*tA*ld+tB*ld)+4)
*_i32(a,uint32(r)+uint32(_consts[206]))=tC
z= *_i32(a,uint32(l1)+uint32(_consts[200]))
le=int32(*_u8(a,uint32(l0)+uint32(_consts[69])))
if le!=0{goto gh
}
lf=20
gi:if le!=0{goto gj
}
lg= -20
gk:tD= *_i32(a,uint32(l0)+uint32(_consts[168]))
lh= *_i32(a,uint32(l1)+uint32(_consts[171]))
A=lg
li=lh
aA=lh
aB=9223372036854775807
gl:if A<=lf{goto gm
}
Fn27569(m,l0,l1,c,i,d+176,l4,b,aA-li)
a=m.M
ud= *_i32(a,uint32(l0)+uint32(_consts[166]))
ue=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
lI=int32(*_u8(a,uint32(ue)+uint32(_consts[108])))
uf=base.I32_div_s(l4,lI)
ug=base.I32_div_s(b,lI)
lJ=160
lK=(ud*uf+ug)*lJ
uh= *_i32(a,uint32(l0)+uint32(_consts[165]))
ui= *_i32(a,uint32(lK+uh)+4)
lL=0
bh=int32(*_u8(a,uint32(f)+uint32(_consts[133])))
lM=bh<<2
uj=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
lN=int32(*_u8(a,uint32(uj)+uint32(_consts[133])))
uk=base.I32_div_u_s(bh,lN)
lO=uk*lJ
ul=int32(*_u8(a,uint32(f)+uint32(_consts[134])))
bi=lL
eE=lL
gn:if bi!=ul{goto gp
}
B= *_i32(a,uint32(l1)+uint32(_consts[200]))
lV= *_i32(a,uint32(l0)+uint32(_consts[44]))
uu=int32(*_u8(a,uint32(lV)+28))
uv=int32(*_u8(a,uint32(lV)+77))
if uv!=0{goto gq
}
lW=3
gr:Fn27579(m,l1,B,l4,b,uu,lW)
a=m.M
base.MemoryCopy(m,l1+151592,B+328,int32(1432))
uw= *_i32(a,uint32(B)+1760)
*_i32(a,uint32(l1)+uint32(_consts[204]))=uw
ux= *_i32(a,uint32(l1)+uint32(_consts[205]))
base.MemoryCopy(m,ux,B+1764,int32(192))
uy= *_i32(a,uint32(l0)+uint32(_consts[180]))
if uy==1{goto gs
}
gt:base.MemoryCopy(m,l1+97212,B+4424,int32(14872))
uz= *_i32(a,uint32(l0)+uint32(_consts[165]))
uA= *_i32(a,uint32(l0)+uint32(_consts[166]))
uB=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
lX=int32(*_u8(a,uint32(uB)+uint32(_consts[133])))
uC=base.I32_div_s(l4,lX)
lY=160
uD=base.I32_div_s(b,lX)
uE= *_i32(a,uint32(B)+uint32(_consts[206]))
*_i32(a,uint32(uz+uA*uC*lY+uD*lY)+4)=uE
uF= *_i32(a,uint32(l0)+uint32(_consts[165]))
*_i32(a,uint32(uF+lK)+4)=ui
lZ= *_i32(a,uint32(l1)+uint32(_consts[200]))
if lZ!=0{goto gu
}
gv: *_i32(a,uint32(l1)+uint32(_consts[200]))=0
E:if td==0{goto gw
}
eG=Fn26111(m,8,19304)
a=m.M
*_i32(a,uint32(l1)+uint32(_consts[207]))=eG
if eG!=0{goto gx
}
uN= *_i32(a,uint32(l1)+uint32(_consts[182]))
Fn26098(m,uN,2,8542927,0)
a=m.M
uO=m.ExcPending
if uO!=0{goto a
}
uP= *_i32(a,uint32(l1)+uint32(_consts[207]))
s=uP
gy:uQ= *_i32(a,uint32(l0)+uint32(_consts[201]))
uR= *_i32(a,uint32(c)+16)
uS= *_i32(a,uint32(uQ+uR<<2))
*_i32(a,uint32(l1)+uint32(_consts[202]))=l1+l4&31+4484
*_i32(a,uint32(l1)+uint32(_consts[203]))=b+uS
l8= *_i32(a,uint32(l0)+uint32(_consts[44]))
uT=int32(*_u8(a,uint32(l8)+28))
uU=int32(*_u8(a,uint32(l8)+77))
if uU!=0{goto gz
}
l9=3
gA:Fn27580(m,l1,s,l4,b,uT,l9)
a=m.M
base.MemoryCopy(m,s+328,l1+151592,int32(1432))
uV= *_i32(a,uint32(l1)+uint32(_consts[204]))
*_i32(a,uint32(s)+1760)=uV
uW= *_i32(a,uint32(l1)+uint32(_consts[205]))
base.MemoryCopy(m,s+1764,uW,int32(192))
uX= *_i32(a,uint32(l0)+uint32(_consts[180]))
if uX==1{goto gB
}
gC:base.MemoryCopy(m,s+4424,l1+97212,int32(14872))
uY= *_i32(a,uint32(l0)+uint32(_consts[165]))
uZ= *_i32(a,uint32(l0)+uint32(_consts[166]))
u0=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
ma=int32(*_u8(a,uint32(u0)+uint32(_consts[133])))
u1=base.I32_div_s(l4,ma)
mb=160
u2=base.I32_div_s(b,ma)
u3= *_i32(a,uint32(uY+uZ*u1*mb+u2*mb)+4)
*_i32(a,uint32(s)+uint32(_consts[206]))=u3
aa=Fn26113(m,1,124)
a=m.M
if aa!=0{goto gD
}
gE: *_i32(a,uint32(l1)+uint32(_consts[158]))=aa
if aa==0{goto gF
}
mc=aa
gG:md=d+88
me=d+176
base.MemoryCopy(m,md,me,int32(40))
mf=0
u8=Fn29382(m,l0,l1,c,d+172,l4,b,f,me,md,mc,i,mf,1,mf)
a=m.M
u9=m.ExcPending
if u9!=0{goto a
}
Fn27566(m,l0,l1,c,i,d+176,l4,b,0)
a=m.M
va=m.ExcPending
if va!=0{goto a
}
mg=0
bj=int32(*_u8(a,uint32(f)+uint32(_consts[133])))
mh=bj<<2
vb=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
mi=int32(*_u8(a,uint32(vb)+uint32(_consts[133])))
vc=base.I32_div_u_s(bj,mi)
mj=vc*160
vd=int32(*_u8(a,uint32(f)+uint32(_consts[134])))
bk=mg
eH=mg
gH:if bk!=vd{goto gI
}
vm=m.G0
vn=m.G4
if vm-vn<65536{goto gJ
}
vo=m.G0
m.G0=vo-32
if i==0{goto F
}
vp=0
*_u8(a,uint32(i)+1)=uint8(vp)
if uint32(f)<3{goto F
}
vq=Fn27582(m,f)
a=m.M
bl=0
gK:if bl==16{goto F
}
vr= *_i32(a,uint32(i+4+bl))
Fn27586(m,vr,vq)
a=m.M
bl=bl+4
goto gK
b8:base.Wasm_trap_unreachable()
for{}
gL:sG=m.G0
m.G0=sG+32
goto fS
r:goto gL
fT:eq=kM
goto fU
fV:kR=eq
goto fW
fX:es=kK
goto fY
fZ:kV=es
goto f0
C:k0=sU+et
k1=0
if k1<k0{goto gM
}
ev=k1
gN:if 255<=ev{goto gO
}
k2=ev
gP:sW=int32(*_u16(a,uint32(eu+k2<<1)))
k3=sW
goto f3
f2:eu=25074448
goto C
f1:eu=25073936
goto C
gM:ev=k0
goto gN
gO:k2=255
goto gP
f5:ew=b
ex=kY
bt=eO
bu=eP
bv=eQ
bw=eR
bx=eS
by=eT
e0=eU
e1=eV
e2=eW
e3=eX
e4=eY
e5=eZ
gQ:if ex==0{goto gR
}
bc=0
*_i32(a,uint32(k)+28)=bc
*_i32(a,uint32(k)+24)=bc
*_i32(a,uint32(k)+20)=bc
sY= *_i32(a,uint32(l0)+uint32(_consts[208]))
*_i32(a,uint32(k)+12)=bc
if sY!=0{goto gS
}
k4=1
gT:Fn29347(m,k+16,l0,l1,bb<<2+l4,ew,6,k4,k+12,0,k+28,k+24)
a=m.M
sZ=m.ExcPending
if sZ!=0{goto a
}
s0=int32(*_i16(a,uint32(k)+18))
s1=base.I32_div_s(s0,int32(8))
bz=base.F32_convert_i32_s(base.I32_extend16_s(s1))
bA=base.F32_abs(bz)
if base.F32_gt(bA,bu)!=0{goto gU
}
mM=bu
gV:if base.F32_lt(bA,bx)!=0{goto gW
}
mN=bx
gX:s2=int32(*_i16(a,uint32(k)+16))
s3=base.I32_div_s(s2,int32(8))
bB=base.F32_convert_i32_s(base.I32_extend16_s(s3))
bC=base.F32_abs(bB)
if base.F32_gt(bC,bv)!=0{goto gY
}
mO=bv
gZ:if base.F32_lt(bC,by)!=0{goto g0
}
mP=by
g1:s4= *_i32(a,uint32(k)+28)
n=base.F32_convert_i32_u(s4)
e6=float32(0)
ay=base.I32_reinterpret_f32(n)
if ay<=1054086095{goto g2
}
if uint32(ay)<=2139095039{goto am
}
o=n
G:if base.F32_gt(o,bt)!=0{goto g3
}
mX=bt
g4:if base.F32_lt(o,bw)!=0{goto g5
}
mY=bw
g6:ew=ew+4
ex=ex-1
bt=mX
bu=mM
bv=mO
bw=mY
bx=mN
by=mP
e0=base.F32_add(e0,o)
e1=base.F32_add(base.F32_mul(o,o),e1)
e2=base.F32_add(e2,bz)
e3=base.F32_add(base.F32_mul(bz,bz),e3)
e4=base.F32_add(e4,bB)
e5=base.F32_add(base.F32_mul(bB,bB),e5)
goto gQ
gR:bb=bb+1
eO=bt
eP=bu
eQ=bv
eR=bw
eS=bx
eT=by
eU=e0
eV=e1
eW=e2
eX=e3
eY=e4
eZ=e5
goto f4
gS:k4=7
goto gT
gU:mM=bA
goto gV
gW:mN=bA
goto gX
gY:mO=bC
goto gZ
g0:mP=bC
goto g1
an:o=mW
goto G
ao:e7=base.F32_div(ac,base.F32_add(ac,float32(2)))
mV=base.F32_mul(ac,base.F32_mul(ac,float32(0.5)))
e8=base.F32_mul(e7,e7)
e9=base.F32_mul(e8,e8)
mW=base.F32_add(base.F32_mul(mT,float32(0.6931381)),base.F32_add(ac,base.F32_sub(base.F32_add(base.F32_mul(e7,base.F32_add(mV,base.F32_add(base.F32_mul(e8,base.F32_add(base.F32_mul(e9,float32(0.28498787)),float32(0.6666666))),base.F32_mul(e9,base.F32_add(base.F32_mul(e9,float32(0.24279079)),float32(0.40000972)))))),mU),mV)))
goto an
am:bD=base.F32_add(n,float32(1))
bd=base.I32_reinterpret_f32(bD)+4913933
if uint32(bd)<=1275068415{goto g7
}
mR=e6
g8:mS=base.F32_convert_i32_s(int32(uint32(bd)>>23)-127)
ac=base.F32_add(base.F32_reinterpret_i32(bd&8388607+1060439283),float32(-1))
mT=mS
mU=base.F32_add(base.F32_mul(mS,float32(9.058001e-06)),mR)
goto ao
g2:if 3212836864<=uint32(ay){goto g9
}
if uint32(ay<<1)<1728053248{goto ha
}
if 3197498906<=uint32(ay){goto am
}
ac=n
mT=e6
mU=e6
goto ao
g9:if base.F32_eq(n,float32(-1))!=0{mW=math.Float32frombits(uint32(0xff800000))
goto an
}
o=base.F32_div(base.F32_sub(n,n),float32(0))
goto G
ha:o=n
goto G
g7:if 1082130431<uint32(bd){goto hb
}
mQ=base.F32_sub(n,base.F32_add(bD,float32(-1)))
hc:mR=base.F32_div(mQ,bD)
goto g8
hb:mQ=base.F32_add(base.F32_sub(n,bD),float32(1))
goto hc
g3:mX=o
goto g4
g5:mY=o
goto g6
ap:bF=m5
goto D
aq:fe=base.F32_div(ae,base.F32_add(ae,float32(2)))
m4=base.F32_mul(ae,base.F32_mul(ae,float32(0.5)))
ff=base.F32_mul(fe,fe)
fg=base.F32_mul(ff,ff)
m5=base.F32_add(base.F32_mul(m2,float32(0.6931381)),base.F32_add(ae,base.F32_sub(base.F32_add(base.F32_mul(fe,base.F32_add(m4,base.F32_add(base.F32_mul(ff,base.F32_add(base.F32_mul(fg,float32(0.28498787)),float32(0.6666666))),base.F32_mul(fg,base.F32_add(base.F32_mul(fg,float32(0.24279079)),float32(0.40000972)))))),m3),m4)))
goto ap
ai:bE=base.F32_add(p,float32(1))
be=base.I32_reinterpret_f32(bE)+4913933
if uint32(be)<=1275068415{goto hd
}
m0=fd
he:m1=base.F32_convert_i32_s(int32(uint32(be)>>23)-127)
ae=base.F32_add(base.F32_reinterpret_i32(be&8388607+1060439283),float32(-1))
m2=m1
m3=base.F32_add(base.F32_mul(m1,float32(9.058001e-06)),m0)
goto aq
f6:if 3212836864<=uint32(az){goto hf
}
if uint32(az<<1)<1728053248{goto hg
}
if 3197498906<=uint32(az){goto ai
}
ae=p
m2=fd
m3=fd
goto aq
hf:if base.F32_eq(p,float32(-1))!=0{m5=math.Float32frombits(uint32(0xff800000))
goto ap
}
bF=base.F32_div(base.F32_sub(p,p),float32(0))
goto D
hg:bF=p
goto D
hd:if 1082130431<uint32(be){goto hh
}
mZ=base.F32_sub(p,base.F32_add(bE,float32(-1)))
hi:m0=base.F32_div(mZ,bE)
goto he
hh:mZ=base.F32_add(base.F32_sub(p,bE),float32(1))
goto hi
f7:s7=Fn29410(m,l0,l1,d+224)
a=m.M
s8=m.ExcPending
if s8!=0{goto a
}
k7=s7
goto f8
f9:ez=0
goto ak
ga:ez=1
goto ak
gb:r=eA
goto gc
gd:lb=1
goto ge
gf:base.MemoryCopy(m,r+1960,c+21296,int32(2464))
goto gg
gh:lf=12
goto gi
gj:lg= -12
goto gk
gm:Fn27569(m,l0,l1,c,i,d+224,l4,b,A)
a=m.M
tE= *_i32(a,uint32(l0)+uint32(_consts[166]))
tF=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
lj=int32(*_u8(a,uint32(tF)+uint32(_consts[108])))
tG=base.I32_div_s(l4,lj)
tH=base.I32_div_s(b,lj)
lk=160
ll=(tE*tG+tH)*lk
tI= *_i32(a,uint32(l0)+uint32(_consts[165]))
tJ= *_i32(a,uint32(ll+tI)+4)
lm=0
bf=int32(*_u8(a,uint32(f)+uint32(_consts[133])))
ln=bf<<2
tK=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
lo=int32(*_u8(a,uint32(tK)+uint32(_consts[133])))
tL=base.I32_div_u_s(bf,lo)
lp=tL*lk
tM=int32(*_u8(a,uint32(f)+uint32(_consts[134])))
bg=lm
eB=lm
hj:if bg!=tM{goto hk
}
lw= *_i32(a,uint32(l0)+uint32(_consts[44]))
tV=int32(*_u8(a,uint32(lw)+28))
tW=int32(*_u8(a,uint32(lw)+77))
if tW!=0{goto hl
}
lx=3
hm:Fn27579(m,l1,z,l4,b,tV,lx)
a=m.M
base.MemoryCopy(m,l1+151592,z+328,int32(1432))
tX= *_i32(a,uint32(z)+1760)
*_i32(a,uint32(l1)+uint32(_consts[204]))=tX
tY= *_i32(a,uint32(l1)+uint32(_consts[205]))
base.MemoryCopy(m,tY,z+1764,int32(192))
tZ= *_i32(a,uint32(l0)+uint32(_consts[180]))
if tZ==1{goto hn
}
ho:base.MemoryCopy(m,l1+97212,z+4424,int32(14872))
t0= *_i32(a,uint32(l0)+uint32(_consts[165]))
t1= *_i32(a,uint32(l0)+uint32(_consts[166]))
t2=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
ly=int32(*_u8(a,uint32(t2)+uint32(_consts[133])))
t3=base.I32_div_s(l4,ly)
lz=160
t4=base.I32_div_s(b,ly)
t5= *_i32(a,uint32(z)+uint32(_consts[206]))
*_i32(a,uint32(t0+t1*t3*lz+t4*lz)+4)=t5
t6= *_i32(a,uint32(l0)+uint32(_consts[165]))
*_i32(a,uint32(t6+ll)+4)=tJ
Y=Fn26113(m,1,124)
a=m.M
if Y!=0{goto hp
}
hq: *_i32(a,uint32(l1)+uint32(_consts[158]))=Y
if Y==0{goto hr
}
lA=Y
hs:lB=d+128
lC=d+224
base.MemoryCopy(m,lB,lC,int32(40))
lD=0
ub=Fn29382(m,l0,l1,c,d+172,l4,b,f,lC,lB,lA,i,lD,1,lD)
a=m.M
uc=m.ExcPending
if uc!=0{goto a
}
eC= *_i32(a,uint32(l1)+uint32(_consts[171]))
eL= *_i64(a,uint32(d)+240)
if aB<=eL{goto ht
}
hu:eD=A+eC
eM=eL
ar:A=A+tD
li=eC
aA=eD
aB=eM
goto gl
hk:lq=bg+l4
tN= *_i32(a,uint32(l0)+uint32(_consts[125]))
lr=lq*tN+b
tO= *_i32(a,uint32(l0)+uint32(_consts[166]))
tP=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
if ln!=0{goto hv
}
hw:if bf!=0{goto hx
}
hy:if eB!=0{goto as
}
ls=int32(*_u8(a,uint32(tP)+uint32(_consts[133])))
tS=base.I32_div_s(b,ls)
tT=base.I32_div_s(lq,ls)
if lp==0{goto as
}
tU= *_i32(a,uint32(l0)+uint32(_consts[165]))
lt=160
base.MemoryFill(m,tU+tT*tO*lt+tS*lt,int32(0),lp)
as:lu=eB+1
if lu!=lo{goto hz
}
lv=0
hA:bg=bg+1
eB=lv
goto hj
hv:tQ= *_i32(a,uint32(l0)+uint32(_consts[124]))
base.MemoryFill(m,tQ+lr<<2,int32(0),ln)
goto hw
hx:tR= *_i32(a,uint32(l0)+uint32(_consts[209]))
base.MemoryFill(m,tR+lr,int32(0),bf)
goto hy
hz:lv=lu
goto hA
hl:lx=1
goto hm
hn:base.MemoryCopy(m,c+21296,z+1960,int32(2464))
goto ho
hp: *_u8(a,uint32(Y)+1)=uint8(f)
t7=0
*_u8(a,uint32(Y))=uint8(t7)
goto hq
hr:t8= *_i32(a,uint32(l1)+uint32(_consts[182]))
Fn26098(m,t8,2,9306008,0)
a=m.M
t9=m.ExcPending
if t9!=0{goto a
}
ua= *_i32(a,uint32(l1)+uint32(_consts[158]))
lA=ua
goto hs
ht:if aB!=eL{eD=aA
eM=aB
goto ar
}
lE=31
lF=A>>(uint(lE)%32)
lG=aA-eC
lH=lG>>(uint(lE)%32)
if uint32(lG^lH-lH)<=uint32(A^lF-lF){eD=aA
eM=aB
goto ar
}
goto hu
gp:lP=bi+l4
um= *_i32(a,uint32(l0)+uint32(_consts[125]))
lQ=lP*um+b
un= *_i32(a,uint32(l0)+uint32(_consts[166]))
uo=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
if lM!=0{goto hB
}
hC:if bh!=0{goto hD
}
hE:if eE!=0{goto at
}
lR=int32(*_u8(a,uint32(uo)+uint32(_consts[133])))
ur=base.I32_div_s(b,lR)
us=base.I32_div_s(lP,lR)
if lO==0{goto at
}
ut= *_i32(a,uint32(l0)+uint32(_consts[165]))
lS=160
base.MemoryFill(m,ut+us*un*lS+ur*lS,int32(0),lO)
at:lT=eE+1
if lT!=lN{goto hF
}
lU=0
hG:bi=bi+1
eE=lU
goto gn
hB:up= *_i32(a,uint32(l0)+uint32(_consts[124]))
base.MemoryFill(m,up+lQ<<2,int32(0),lM)
goto hC
hD:uq= *_i32(a,uint32(l0)+uint32(_consts[209]))
base.MemoryFill(m,uq+lQ,int32(0),bh)
goto hE
hF:lU=lT
goto hG
gq:lW=1
goto gr
gs:base.MemoryCopy(m,c+21296,B+1960,int32(2464))
goto gt
gu:uG= *_i32(a,uint32(lZ-4))
Fn38023(m,uG)
a=m.M
goto gv
au: *_i32(a,uint32(l1)+uint32(_consts[127]))=0
goto A
gw:Z=Fn26113(m,1,124)
a=m.M
if Z!=0{goto hH
}
hI: *_i32(a,uint32(l1)+uint32(_consts[158]))=Z
if Z==0{goto hJ
}
l5=Z
hK:l6=d+8
l7=d+176
base.MemoryCopy(m,l6,l7,int32(40))
eF=0
uL=Fn29382(m,l0,l1,c,d+172,l4,b,f,l7,l6,l5,i,eF,eF,eF)
a=m.M
uM=m.ExcPending
if uM!=0{goto a
}
goto au
hH: *_u8(a,uint32(Z)+1)=uint8(f)
uH=0
*_u8(a,uint32(Z))=uint8(uH)
goto hI
hJ:uI= *_i32(a,uint32(l1)+uint32(_consts[182]))
Fn26098(m,uI,2,9306008,0)
a=m.M
uJ=m.ExcPending
if uJ!=0{goto a
}
uK= *_i32(a,uint32(l1)+uint32(_consts[158]))
l5=uK
goto hK
gx:s=eG
goto gy
gz:l9=1
goto gA
gB:base.MemoryCopy(m,s+1960,c+21296,int32(2464))
goto gC
gD: *_u8(a,uint32(aa)+1)=uint8(f)
u4=0
*_u8(a,uint32(aa))=uint8(u4)
goto gE
gF:u5= *_i32(a,uint32(l1)+uint32(_consts[182]))
Fn26098(m,u5,2,9306008,0)
a=m.M
u6=m.ExcPending
if u6!=0{goto a
}
u7= *_i32(a,uint32(l1)+uint32(_consts[158]))
mc=u7
goto gG
gI:mk=bk+l4
ve= *_i32(a,uint32(l0)+uint32(_consts[125]))
ml=mk*ve+b
vf= *_i32(a,uint32(l0)+uint32(_consts[166]))
vg=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
if mh!=0{goto hL
}
hM:if bj!=0{goto hN
}
hO:if eH!=0{goto av
}
mm=int32(*_u8(a,uint32(vg)+uint32(_consts[133])))
vj=base.I32_div_s(b,mm)
vk=base.I32_div_s(mk,mm)
if mj==0{goto av
}
vl= *_i32(a,uint32(l0)+uint32(_consts[165]))
mn=160
base.MemoryFill(m,vl+vk*vf*mn+vj*mn,int32(0),mj)
av:mo=eH+1
if mo!=mi{goto hP
}
mp=0
hQ:bk=bk+1
eH=mp
goto gH
hL:vh= *_i32(a,uint32(l0)+uint32(_consts[124]))
base.MemoryFill(m,vh+ml<<2,int32(0),mh)
goto hM
hN:vi= *_i32(a,uint32(l0)+uint32(_consts[209]))
base.MemoryFill(m,vi+ml,int32(0),bj)
goto hO
hP:mp=mo
goto hQ
hR:C= *_i32(a,uint32(l1)+uint32(_consts[207]))
mq= *_i32(a,uint32(l0)+uint32(_consts[44]))
vt=int32(*_u8(a,uint32(mq)+28))
vu=int32(*_u8(a,uint32(mq)+77))
if vu!=0{goto hS
}
mr=3
hT:Fn27579(m,l1,C,l4,b,vt,mr)
a=m.M
base.MemoryCopy(m,l1+151592,C+328,int32(1432))
vv= *_i32(a,uint32(C)+1760)
*_i32(a,uint32(l1)+uint32(_consts[204]))=vv
vw= *_i32(a,uint32(l1)+uint32(_consts[205]))
base.MemoryCopy(m,vw,C+1764,int32(192))
vx= *_i32(a,uint32(l0)+uint32(_consts[180]))
if vx==1{goto hU
}
hV:base.MemoryCopy(m,l1+97212,C+4424,int32(14872))
vy= *_i32(a,uint32(l0)+uint32(_consts[165]))
vz= *_i32(a,uint32(l0)+uint32(_consts[166]))
vA=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
ms=int32(*_u8(a,uint32(vA)+uint32(_consts[133])))
vB=base.I32_div_s(l4,ms)
mt=160
vC=base.I32_div_s(b,ms)
vD= *_i32(a,uint32(C)+uint32(_consts[206]))
*_i32(a,uint32(vy+vz*vB*mt+vC*mt)+4)=vD
ab=Fn26113(m,1,124)
a=m.M
if ab!=0{goto hW
}
hX: *_i32(a,uint32(l1)+uint32(_consts[158]))=ab
if ab==0{goto hY
}
mu=ab
hZ:mv=d+48
mw=d+176
base.MemoryCopy(m,mv,mw,int32(40))
mx=0
vI=Fn29382(m,l0,l1,c,d+172,l4,b,f,mw,mv,mu,i,mx,2,mx)
a=m.M
vJ=m.ExcPending
if vJ!=0{goto a
}
my= *_i32(a,uint32(l1)+uint32(_consts[207]))
if my!=0{goto h0
}
h1: *_i32(a,uint32(l1)+uint32(_consts[207]))=0
goto au
gJ:base.Wasm_trap_unreachable()
for{}
h2:vs=m.G0
m.G0=vs+32
goto hR
F:goto h2
hS:mr=1
goto hT
hU:base.MemoryCopy(m,c+21296,C+1960,int32(2464))
goto hV
hW: *_u8(a,uint32(ab)+1)=uint8(f)
vE=0
*_u8(a,uint32(ab))=uint8(vE)
goto hX
hY:vF= *_i32(a,uint32(l1)+uint32(_consts[182]))
Fn26098(m,vF,2,9306008,0)
a=m.M
vG=m.ExcPending
if vG!=0{goto a
}
vH= *_i32(a,uint32(l1)+uint32(_consts[158]))
mu=vH
goto hZ
h0:vK= *_i32(a,uint32(my-4))
Fn38023(m,vK)
a=m.M
goto h1
eK:if int32(1)<<(uint(bm)%32)&196615!=0{goto h3
}
mz=0
h4:if mz!=0{goto H
}
e=c+bn
bo= *_i32(a,uint32(e)+uint32(_consts[210]))
vO= *_i32(a,uint32(e)+uint32(_consts[211]))
switch vO{case 0:goto h5
case 1:goto h6
default:}
h7:wj= *_f64(a,uint32(e)+uint32(_consts[212]))
aD=float64(3)
wk= *_f64(a,uint32(e)+uint32(_consts[213]))
aE=base.F64_convert_i32_s(bo)
aF=float64(0.25)
*_f64(a,uint32(e)+uint32(_consts[212]))=base.F64_mul(base.F64_add(base.F64_mul(wj,aD),base.F64_div(wk,aE)),aF)
wl= *_f64(a,uint32(e)+uint32(_consts[214]))
wm= *_f64(a,uint32(e)+uint32(_consts[215]))
na=base.F64_mul(base.F64_add(base.F64_mul(wl,aD),base.F64_div(wm,aE)),aF)
*_f64(a,uint32(e)+uint32(_consts[214]))=na
wn= *_f64(a,uint32(e)+uint32(_consts[216]))
wo= *_f64(a,uint32(e)+uint32(_consts[217]))
nb=base.F64_mul(base.F64_add(base.F64_mul(wn,aD),base.F64_div(wo,aE)),aF)
*_f64(a,uint32(e)+uint32(_consts[216]))=nb
wp= *_f64(a,uint32(e)+uint32(_consts[218]))
wq= *_f64(a,uint32(e)+uint32(_consts[219]))
nc=base.F64_mul(base.F64_add(base.F64_mul(wp,aD),base.F64_div(wq,aE)),aF)
*_f64(a,uint32(e)+uint32(_consts[218]))=nc
wr= *_f64(a,uint32(e)+uint32(_consts[220]))
ws= *_f64(a,uint32(e)+uint32(_consts[221]))
nd=base.F64_mul(base.F64_add(base.F64_mul(wr,aD),base.F64_div(ws,aE)),aF)
*_f64(a,uint32(e)+uint32(_consts[220]))=nd
ne=nd
aG=nb
fh=na
nf=nc
h8: *_i32(a,uint32(e)+uint32(_consts[211]))=1
mA=0
*_i32(a,uint32(e)+uint32(_consts[210]))=mA
ng=base.F64_sqrt(nf)
nh=base.F64_div(base.F64_sub(ne,base.F64_mul(aG,fh)),base.F64_sub(base.F64_mul(ng,ng),base.F64_mul(aG,aG)))
*_f64(a,uint32(e)+uint32(_consts[222]))=nh
*_f64(a,uint32(e)+uint32(_consts[223]))=base.F64_sub(fh,base.F64_mul(nh,aG))
base.MemoryFill(m,e+23832,mA,int32(40))
H:bm=bm+1
bn=bn+112
goto eJ
h3:mz=base.B2i32(uint32(bm)<=17)
goto h4
h6:if bo<64{goto H
}
goto h7
h5:if bo<200{goto H
}
we= *_f64(a,uint32(e)+uint32(_consts[213]))
aC=base.F64_convert_i32_u(bo)
*_f64(a,uint32(e)+uint32(_consts[212]))=base.F64_div(we,aC)
wf= *_f64(a,uint32(e)+uint32(_consts[215]))
m6=base.F64_div(wf,aC)
*_f64(a,uint32(e)+uint32(_consts[214]))=m6
wg= *_f64(a,uint32(e)+uint32(_consts[217]))
m7=base.F64_div(wg,aC)
*_f64(a,uint32(e)+uint32(_consts[216]))=m7
wh= *_f64(a,uint32(e)+uint32(_consts[219]))
m8=base.F64_div(wh,aC)
*_f64(a,uint32(e)+uint32(_consts[218]))=m8
wi= *_f64(a,uint32(e)+uint32(_consts[221]))
m9=base.F64_div(wi,aC)
*_f64(a,uint32(e)+uint32(_consts[220]))=m9
ne=m9
aG=m7
fh=m6
nf=m8
goto h8
c2:vQ= *_i32(a,uint32(l1)+uint32(_consts[63]))
mC=vQ
goto c3
}
func Fn30012(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)float64{base.Wasm_trap_unreachable()
for{}
}
func Fn37847(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var W,fb,h,fc,t,ax,b0,b1,b2,b3,b4,b5,b6,ay,X,b7 int32
var az,b8,b9,ca,N,f,i,p,g,s,e,j,B,G,cb,O int32
var aA,aB,aC,cc,cd,ce,fd,cf,cg,ch,aD,aE,ci,cj,ck,cl int32
var Y,cm,aF,cn,Z,co,cp,aG,cq,C,fe,cr,aa,ff,fg,fh int32
var fi,ab,cs,ct,cu,aH,fj,cv,cw,fk,cx,cy,cz,fl,fm,cA int32
var cB,fn,P,fo,cC,cD,aI,cE,cF,cG,cH,fp,fq,fr,ac,fs int32
var aJ,cI,cJ,cK,cL,Q,cM,cN,cO,cP,aK,cQ,cR,cS,aL,aM int32
var cT,cU,cV,v,cW,ft,cX,cY,cZ,ad,fu,aN,c0,c1,fv,c2 int32
var c3,c4,R,ae,c5,af,aO,c6,c7,aP,fw,c8,aQ,fx,c9,fy int32
var aR,da,w,db,ag,dc,S,dd,aS,aT,de,ah,aU,ai,aV,df int32
var dg,dh,di,fz,fA,aW,fB,aX,fC,dj,fD,aY,aZ,dk,dl,a0 int32
var fE,dm,a1,dn,do,fF,fG,dp,fH,T,dq,a2,dr,fI,aj,D int32
var a3,ds,a4,a5,dt,a6,du,ak,al,dv,dw,dx,a7,dy,a8,dz int32
var dA,fJ,fK,a9,dB,dC,dD,ba,dE,bb,bc,dF,fL,dG,dH,fM int32
var dI,fN,bd,fO,be,dJ,E,dK,fP,dL,fQ,dM,dN,am,an,dO int32
var dP,dQ,bf,dR,bg,dS,dT,fR,fS,bh,dU,dV,dW,bi,dX,fT int32
var b,d,dY,dZ,d0,bj,r,d1,d2,d3,fU,fV,fW,d4,d5,fX int32
var fY,fZ,bk,bl,f0,f1,f2,f3,H,d6,I,bm,q,d7,d8,d9 int32
var f4,f5,f6,ea,eb,f7,f8,f9,bn,bo,ga,gb,gc,gd,J,ec int32
var bp,ao,bq,ed,ee,ap,br,bs,ef,eg,ge,bt,bu,bv,eh,ei int32
var bw,ej,u,ek,bx,el,em,gf,gg,en,eo,ep,by,bz,eq,er int32
var aq,gh,bA,es,bB,et,eu,bC,ev,ar,ew,bD,ex,gi,ey,gj int32
var ez,x,gk,gl,gm,gn,bE,gp,gq,eA,eB,eC,as,bF,bG,eD int32
var eE,gr,bH,bI,bJ,eF,eG,bK,eH,U,eI,F,gs,bL,gt,eJ int32
var gu,K,gv,gw,bM,bN,bO,eK,bP,gx,eL,eM,at,eN,bQ,eO int32
var gy,eP,gz,eQ,gA,bR,eR,V,eS,au,gB,eT,gC,gD,eU,y int32
var bS,av,eV,gE,bT,eW,gF,eX,eY,gG,eZ,gH,bU,bV,L,bW int32
var bX,e0,gI,e1,e2,gJ,e3,gK,bY,e4,e5,z,A,e6,e7,e8 int32
var c,k,n,l,o,bZ,e9,fa,aw int32
_,_,_,_,_=fo,fs,ge,gh,gr
W=0
fb=m.G0
h=fb-48
m.G0=h
if l0&1!=0{goto J
}
fc= *_i32(a,uint32(l0))
t=l0
ax=fc
K: *_i64(a,uint32(h)+40)=0
b0= *(*int32)(unsafe.Add(a,_consts[224]))
if b0==0{goto L
}
b2=b0
M:if l1==0{aw=W
goto l
}
b3= *_i32(a,uint32(l1))
if b3==0{aw=W
goto l
}
b4= *_i32(a,uint32(l2))
if b4==0{aw=W
goto l
}
b5=int32(uint32(ax)>>16)
b6=26797217
ay=1
X=int32(uint32(ax)>>(uint(ay)%32))&32767
b7=int32(*_u8(a,uint32(b5)+uint32(_consts[225])))
az=int32(*_u8(a,uint32(X)+uint32(_consts[225])))
*(*int32)(unsafe.Add(a,_consts[224]))=26797184
b8=2
b9=b7<<(uint(b8)%32)
ca=0
N=az<<(uint(b8)%32)
f=b3
i=b4
p=az
g=W
s=b7
N:e=int32(*_u8(a,uint32(f)))
j=base.I32_extend8_s(e)
B=s&255
switch B-192{case 0,3:goto O
case 1,2,4,5:goto P
case 6:goto Q
case 7:goto R
case 8:goto S
default:case 10,12:goto T
case 11:goto U
case 16:goto V
case 17:goto W
case 18:goto X
case 24:goto n
case 25:goto Y
case 26:goto Z
case 32:goto aa
case 40:goto ab
}
bb=1
if j==0{goto ac
}
if uint32(e)<uint32(b9){b=e
d=bb
goto b
}
bc=e-b9
dF=b5+b6+bc+int32(uint32(bc)>>2)
fL=int32(*_u8(a,uint32(dF)+1))
dG=bc<<1&6
dH=fL<<(uint(8-dG)%32)&1020
fM=int32(*_u8(a,uint32(dF)))
dI=dH|int32(uint32(fM)>>(uint(dG)%32))
if 256<=uint32(dH){goto ad
}
bd=dI
ae:if bd!=0{b=bd
d=bb
goto b
}
d:c=25
a: *(*int32)(unsafe.Add(a,_consts[7]))=c
fa= -1
af: *(*int32)(unsafe.Add(a,_consts[224]))=b2
aw=fa
l:m.G0=h+48
return aw
J:t=0
ax=l0
goto K
L:b1=28255024
*(*int32)(unsafe.Add(a,_consts[224]))=b1
b2=b1
goto M
c:bZ=i-k
*_i32(a,uint32(l2))=bZ
e9=k+f
*_i32(a,uint32(l1))=e9
if bZ!=0{f=e9
i=bZ
p=n
g=l
s=o
goto N
}
fa=l
goto af
j:k=3
n=p
l=g
o=210
goto c
e:c=1
goto a
b:switch p-192{case 0,3:bR=p
goto o
case 1,2,4,5,10:K=p
goto p
case 6:goto ag
case 7:goto ah
case 8:goto ai
default:case 11:goto aj
case 12:goto ak
case 16:goto al
case 17:goto am
case 18:goto an
}
ao:eU=1
ap:y=b
bS=eU
av=g
q:if bS==0{goto aq
}
gE= *_i32(a,uint32(l4))
if gE==0{goto e
}
if uint32(y)<=255{goto ar
}
as:if uint32(p)<=63{goto at
}
au:bS=0
goto q
r:be=e-129
if 125<uint32(be){goto d
}
dJ=28
if i==1{c=dJ
goto a
}
E=int32(*_u8(a,uint32(f)+1))
if base.B2i32(B==218)&base.B2i32(uint32(E)<=160)!=0{goto d
}
if E!=127{goto av
}
aw:if uint32((E-58)&255)<246{goto d
}
if B!=216{goto d
}
if uint32(i)<4{c=dJ
goto a
}
fP=int32(*_u8(a,uint32(f)+2))
dL=fP-129
if 126<uint32(dL){goto d
}
fQ=int32(*_u8(a,uint32(f)+3))
dM=fQ-48
if 9<uint32(dM){c=25
goto a
}
dN=10
am=0
an=(be*dN+E)*1260+dL*dN+dM-60352
ax:dO=an-am
dP=0
dQ=dP
bf=26802304
dR=dP
ay:bg=0
dS=dQ
az:dT=bg+bf
fR=int32(*_u16(a,uint32(dT)))
fS=int32(*_u16(a,uint32(dT+2)))
bh=dS+base.B2i32(uint32(fR-am)<=uint32(dO))+base.B2i32(uint32(fS-am)<=uint32(dO))
dU=bg+4
if dU!=380{bg=dU
dS=bh
goto az
}
dV=dR+1
if dV!=126{dQ=bh
bf=bf+380
dR=dV
goto ay
}
dW=an+1
bi=bh+an
if uint32(dW)<=uint32(bi){am=dW
an=bi
goto ax
}
b=bi
d=4
goto b
aA:fO= *_i32(a,uint32(h)+36)
b=fO
d=C
goto b
ab:if 0<=j{goto aB
}
if i==1{goto aC
}
D=int32(*_u8(a,uint32(f)+1))
a3=e-161
if uint32(a3)<=92{goto aD
}
aE:a4=25
a5=e-129
if 69<uint32(a5){c=a4
goto a
}
if base.B2i32(a5==69)&base.B2i32(82<uint32(D))!=0{c=a4
goto a
}
dt=D-65
if uint32(dt)<26{a6=dt
goto s
}
if uint32((D-97)&255)<=25{goto aF
}
if 125<uint32((D+127)&255){c=a4
goto a
}
a6=D-77
s:if uint32(j)<4294967201{goto aG
}
du=a3*84+5696
aH:ak=44032
al=du+a6+44032
aI:dv=al-ak
dw=0
dx=dw
a7=26904288
dy=dw
aJ:a8=0
dz=dx
aK:dA=a8+a7
fJ=int32(*_u16(a,uint32(dA)))
fK=int32(*_u16(a,uint32(dA+2)))
a9=dz+base.B2i32(uint32(fJ-ak)<=uint32(dv))+base.B2i32(uint32(fK-ak)<=uint32(dv))
dB=a8+4
if dB!=188{a8=dB
dz=a9
goto aK
}
dC=dy+1
if dC!=93{dx=a9
a7=a7+188
dy=dC
goto aJ
}
dD=al+1
ba=a9+al
if uint32(dD)<=uint32(ba){ak=dD
al=ba
goto aI
}
b=ba
d=2
goto b
aa:if 0<=j{goto aL
}
if i==1{goto aM
}
R=25
ae=int32(*_u8(a,uint32(f)+1))
if uint32((ae-127)&255)<34{c=R
goto a
}
c5=ae+ -64
if 190<uint32(c5){c=R
goto a
}
if 126<uint32(ae){goto aN
}
af=c5
aO:aO=e-161
if 89<=uint32(aO){goto aP
}
a2=int32(*_u16(a,uint32(aO*314+af<<1)+uint32(_consts[226])))
if aO!=39{aj=a2
goto t
}
dr=af-58
if 8<uint32(dr){aj=a2
goto t
}
fI= *_i32(a,uint32(dr<<2)+uint32(_consts[227]))
aj=fI|a2
t:if aj==0{c=R
goto a
}
b=aj
d=2
goto b
n:if j<0{goto r
}
b=e
d=1
goto b
Y:if j!= -128{goto n
}
b=8364
d=1
goto b
Z:if 0<=j{goto aQ
}
if uint32(j)<4294967201{goto d
}
goto r
X:v=25
if j<0{c=v
goto a
}
if j==27{goto aR
}
ad=1
fu= *_i32(a,uint32(t)+4)
switch fu-ad{case 0:goto aS
case 1,2:goto aT
case 3:goto aU
default:b=e
d=ad
goto b
}
V:if 0<=j{goto aV
}
if i==1{goto aW
}
aL=int32(*_u8(a,uint32(f)+1))
if j== -114{goto aX
}
aM=25
cT=e-161
if 83<uint32(cT){c=aM
goto a
}
cU=aL-161
if 93<uint32(cU){c=aM
goto a
}
cV=int32(*_u16(a,uint32(cT*188+cU<<1)+uint32(_consts[228])))
if cV==0{c=aM
goto a
}
b=cV
d=2
goto b
W:cL=1
if 0<=j{b=e
d=cL
goto b
}
if uint32((j+95)&255)<=62{goto aY
}
if i==1{goto aZ
}
Q=int32(*_u8(a,uint32(f)+1))
cM=e-129
if 31<=uint32(cM){goto a0
}
cN=cM
a1:cO=cN<<1
if uint32((Q+-64)&255)<=94{goto a2
}
cP=Q-159
if 93<uint32(cP){goto d
}
aK=cO|1
cQ=cP
a3:cR=25
if 83<uint32(aK){c=cR
goto a
}
cS=int32(*_u16(a,uint32(aK*188+cQ<<1)+uint32(_consts[228])))
if cS==0{c=cR
goto a
}
b=cS
d=2
goto b
U:cH= *_i32(a,uint32(t)+4)
if cH!=0{k=0
n=p
l=g
o=cH
goto c
}
if uint32(i)<4{goto a4
}
fp=int32(*_u8(a,uint32(f)+3))
fq=int32(*_u8(a,uint32(f)+1))
fr=int32(*_u8(a,uint32(f)+2))
ac=fp|(fq<<16|e<<24|fr<<8)
fs=base.B2i32(ac== -131072)
if ac== -131072{goto a5
}
aJ=192
a6: *_i32(a,uint32(t)+4)=aJ
cI=4
if ac==65279{goto a7
}
cJ=0
a8:if ac== -131072{goto a9
}
cK=cJ
ba:k=cK
n=p
l=g
o=aJ
goto c
T:cB= *_i32(a,uint32(t)+4)
if cB!=0{k=0
n=p
l=g
o=cB
goto c
}
if i==1{goto bb
}
fn=int32(*_u8(a,uint32(f)+1))
P=fn|e<<8
fo=base.B2i32(P==65534)
if P==65534{goto bc
}
cC=196
bd:if P==65534{goto be
}
cD=194
bf:if B==204{goto bg
}
aI=cD
bh: *_i32(a,uint32(t)+4)=aI
cE=2
if P==65279{goto bi
}
cF=0
bj:if P==65534{goto bk
}
cG=cF
bl:k=cG
n=p
l=g
o=aI
goto c
P:ct=28
if i==1{c=ct
goto a
}
cu=1
aH=B&cu
fj=int32(*_u8(a,uint32(f+aH)))
cv=fj<<8
cw=aH^cu
fk=int32(*_u8(a,uint32(f+cw)))
cx=cv|fk
cy=cv&64512
if cy!=55296{goto bm
}
if B&254==196{goto d
}
if uint32(i)<4{c=ct
goto a
}
cz=f+2
fl=int32(*_u8(a,uint32(cz+aH)))
fm=int32(*_u8(a,uint32(cz+cw)))
cA=fl<<8|fm-56320
if 1023<uint32(cA){c=25
goto a
}
b=cx<<10+cA-56557568
d=4
goto b
u:cs=25
if 1114111<uint32(ab){c=cs
goto a
}
if ab&-2048==55296{c=cs
goto a
}
b=ab
d=4
goto b
O:if uint32(i)<4{goto bn
}
cr=3
aa=B&cr
ff=int32(*_u8(a,uint32(f+(aa^1))))
fg=int32(*_u8(a,uint32(aa+f)))
fh=int32(*_u8(a,uint32(f+(aa^2))))
fi=int32(*_u8(a,uint32(f+(aa^cr))))
ab=ff<<16|fg<<24|fh<<8|fi
goto u
Q:if uint32(i)<4{goto bo
}
fe= *_i32(a,uint32(f))
ab=fe
goto u
R:if j<0{goto d
}
b=e
d=1
goto b
S:if 0<=j{goto bp
}
G=h+36
cb=h+40
if cb!=0{goto bq
}
O=28255504
br:aA= *_i32(a,uint32(O))
if f==0{goto bs
}
if i==0{aG= -2
goto v
}
if aA!=0{goto bt
}
aB=int32(*_u8(a,uint32(f)))
aC=base.I32_extend8_s(aB)
if 0<=aC{goto bu
}
cc= *(*int32)(unsafe.Add(a,_consts[224]))
if cc!=0{goto bv
}
cd=28255024
*(*int32)(unsafe.Add(a,_consts[224]))=cd
ce=cd
bw:fd= *_i32(a,uint32(ce))
if fd==0{goto bx
}
cf=aB-194
if 50<uint32(cf){goto m
}
cg= *_i32(a,uint32(cf<<2)+uint32(_consts[229]))
ch=i-1
if ch==0{cq=cg
goto w
}
aD=f+1
aE=cg
ci=ch
by:cj=int32(*_u8(a,uint32(aD)))
ck=int32(uint32(cj)>>3)
if 7<uint32(ck-16|(aE>>26+ck)){goto m
}
cl=1
Y=ci-cl
cm=aE
aF=aD+cl
cn=cj
bz:Z=cn&255-128|cm<<6
if 0<=Z{goto bA
}
if Y==0{cq=Z
goto w
}
co=1
cp=int32(*_i8(a,uint32(aF)))
if cp< -64{Y=Y-co
cm=Z
aF=aF+co
cn=cp
goto bz
}
m: *(*int32)(unsafe.Add(a,_consts[7]))=25
*_i32(a,uint32(O))=0
aG= -1
v:C=aG
g:switch C+2{case 0:c=28
goto a
case 1:goto d
default:goto aA
}
bp:b=e
d=1
goto b
bq:O=cb
goto br
w: *_i32(a,uint32(O))=cq
C= -2
goto g
bs:if aA!=0{goto m
}
C=0
goto g
bt:aD=f
aE=aA
ci=i
goto by
bu:if G!=0{goto bB
}
bC:C=base.B2i32(aC!=0)
goto g
bB: *_i32(a,uint32(G))=aB
goto bC
bv:ce=cc
goto bw
bx:if G==0{aG=1
goto v
}
*_i32(a,uint32(G))=aC&57343
C=1
goto g
bA: *_i32(a,uint32(O))=0
if G!=0{goto bD
}
bE:C=i-Y
goto g
bD: *_i32(a,uint32(G))=Z
goto bE
bo:c=28
goto a
bn:c=28
goto a
bm:if cy==56320{c=25
goto a
}
b=cx
d=2
goto b
bb:c=28
goto a
bc:cC=197
goto bd
be:cD=193
goto bf
bg:aI=cC
goto bh
bi:cF=cE
goto bj
bk:cG=cE
goto bl
a4:c=28
goto a
a5:aJ=195
goto a6
a7:cJ=cI
goto a8
a9:cK=cI
goto ba
aY:b=e+65216
d=cL
goto b
aZ:c=28
goto a
a0:if e&240!=224{goto d
}
cN=e-193
goto a1
a2:if Q==127{goto d
}
aK=cO
cQ=Q+base.I32_extend8_s(Q)>>7+ -64
goto a3
aV:b=e
d=1
goto b
aW:c=28
goto a
aX:if uint32((aL+32)&255)<193{goto d
}
b=aL+65216
d=2
goto b
aR:if uint32(i)<3{goto bF
}
cW=int32(*_u8(a,uint32(f)+1))
switch cW-36{case 0,4:goto bG
default:c=v
goto a
}
bF:c=28
goto a
bG:ft=int32(*_u8(a,uint32(f)+2))
if cW==36{goto bH
}
cX=0
bI:cY=ft+cX
switch cY-66{case 0:goto bJ
case 1,2,3,4,5,6:c=v
goto a
case 7:goto bK
case 8:goto bL
default:}
switch cY-192{case 0:goto bM
default:c=v
goto a
case 2:}
cZ=3
*_i32(a,uint32(t)+4)=cZ
k=cZ
n=p
l=g
o=210
goto c
bM: *_i32(a,uint32(t)+4)=2
goto j
bK: *_i32(a,uint32(t)+4)=4
goto j
bL: *_i32(a,uint32(t)+4)=1
goto j
bJ: *_i32(a,uint32(t)+4)=0
goto j
bH:cX=128
goto bI
aU:if uint32((j-96)&255)<31{c=v
goto a
}
if uint32((j-33)&255)<94{goto bN
}
c4=e
bO:b=c4
d=ad
goto b
aT:if i==1{goto bP
}
c1=e-33
if 83<uint32(c1){c=v
goto a
}
fv=int32(*_u8(a,uint32(f)+1))
c2=fv-33
if 93<uint32(c2){c=v
goto a
}
c3=int32(*_u16(a,uint32(c1*188+c2<<1)+uint32(_consts[228])))
if c3==0{c=v
goto a
}
b=c3
d=2
goto b
aS:if j==92{goto bQ
}
aN=e
bR:if aN==126{goto bS
}
c0=aN
bT:b=c0
d=ad
goto b
bQ:aN=165
goto bR
bS:c0=8254
goto bT
bP:c=28
goto a
bN:c4=e+65344
goto bO
aQ:b=e
d=1
goto b
aL:b=e
d=1
goto b
aM:c=28
goto a
aN:af=ae-98
goto aO
aP:c6=e-135
if 119<uint32(c6){c=R
goto a
}
if uint32(j)<4294967201{goto bU
}
c7=e-224
bV:aP=af+c7*157
fw=int32(*_u16(a,uint32(int32(uint32(aP)>>3)&536870910)+uint32(_consts[230])))
c8=int32(*_u16(a,uint32(aP<<1)+uint32(_consts[231])))
aQ=int32(uint32(fw)>>(uint(aP&15)%32))<<17&131072|c8
if aQ&196352==56320{goto bW
}
if aQ==0{c=R
goto a
}
b=aQ
d=2
goto b
bU:c7=c6
goto bV
bW: *_i32(a,uint32(h)+24)=h+28
fx=9366198
c9=26797216
fy=int32(*(*uint8)(unsafe.Add(a,_consts[232])))
if fy!=0{goto bX
}
aR=c9
bY:da=int32(*_u8(a,uint32(aR)))
w=c9
db=117
bZ:if da==0{dg=w
goto x
}
ag=da
dc=db
S=aR
dd=w
y:aS=ag|32
if 244<uint32((ag-59)&255){ah=S
aU=aS
goto z
}
if 228<uint32((aS-124)&255){ah=S
aU=aS
goto z
}
aT=S+1
de=int32(*_u8(a,uint32(aT)))
if de!=0{ag=de
S=aT
goto y
}
ah=aT
aU=32
z:if aU&255!=dc{goto A
}
ai=dd+1
aV=int32(*_u8(a,uint32(ah)+1))
if aV==0{dg=ai
goto x
}
df=int32(*_u8(a,uint32(ai)))
if df!=0{ag=aV
dc=df
S=ah+1
dd=ai
goto y
}
dh=aV
di=ai
b0:fz=int32(*_u8(a,uint32(di)))
if dh!=fz{goto A
}
fA=int32(*_u8(a,uint32(w)))
if fA!=0{goto b1
}
dj=w
b2:dn=dj-26797215
b3: *_i32(a,uint32(h)+16)=4
*_i32(a,uint32(h)+20)=c8&255+8389750
*_i32(a,uint32(h)+12)=8
do=16
fF=Fn14357(m,dn<<(uint(do)%32)|(X<<(uint(ay)%32)|ay),h+20,h+do,h+24,h+12)
a=m.M
fG=m.ExcPending
if fG!=0{goto b4
}
dp= *_i32(a,uint32(l4))
fH= *_i32(a,uint32(h)+24)
T=fH-(h+28)
if uint32(dp)<uint32(T){goto e
}
dq= *_i32(a,uint32(l3))
if T!=0{goto b5
}
b6: *_i32(a,uint32(l4))=dp-T
*_i32(a,uint32(l3))=T+dq
k=2
n=p
l=g+base.B2i32(fF!=0)
o=224
goto c
bX:aR=fx
goto bY
b7:dn= -1
goto b3
A:fD=Fn37997(m,w)
a=m.M
aY=fD+w
aZ=aY+1
dk=int32(*_u8(a,uint32(aZ)))
if dk==0{goto b8
}
dm=aZ
a1=dk
b9:if a1!=0{w=dm
db=a1
goto bZ
}
goto b7
x:dh=0
di=dg
goto b0
b1:aW=w
ca:fB=Fn37997(m,aW)
a=m.M
aX=fB+aW+1
fC=int32(*_u8(a,uint32(aX)))
if fC!=0{aW=aX
goto ca
}
dj=aX
goto b2
b8:dl=int32(*_u8(a,uint32(aY+2)))
if 128<uint32(dl){goto cb
}
a0=aZ+dl*-5+322
cc:fE=int32(*_u8(a,uint32(a0)))
dm=a0
a1=fE
goto b9
cb:a0=aY+3
goto cc
b4:return 0
b5:base.MemoryCopy(m,dq,h+28,T)
goto b6
aB:b=e
d=1
goto b
aC:c=28
goto a
cd:dE=int32(*_u16(a,uint32(a3*188+ds<<1)+uint32(_consts[233])))
if dE==0{goto d
}
b=dE
d=2
goto b
aD:ds=D-161
if uint32(ds)<94{goto cd
}
goto aE
aF:a6=D-71
goto s
aG:du=a5*178
goto aH
ac:b=0
d=bb
goto b
ad:fN=int32(*_u16(a,uint32(dI<<1)+uint32(_consts[234])))
bd=fN
goto ae
ce:if base.I32_extend8_s(E)<0{goto cf
}
dX=dK
cg:fT=int32(*_u16(a,uint32(be*380+dX<<1)+uint32(_consts[235])))
b=fT
d=2
goto b
av:dK=E+ -64
if uint32(dK)<191{goto ce
}
goto aw
cf:dX=E-65
goto cg
f:e6= *_i32(a,uint32(l4))
if e6==0{goto e
}
e7= *_i32(a,uint32(l3))
*_u8(a,uint32(e7))=uint8(z)
e8=1
*_i32(a,uint32(l4))=e6-e8
*_i32(a,uint32(l3))=e7+e8
k=d
n=p
l=A
o=s
goto c
k:eU=0
goto ap
o:eR= *_i32(a,uint32(l4))
if uint32(eR)<4{goto e
}
V= *_i32(a,uint32(l3))
eS=3
au=bR&eS
gB=int32(uint32(b)>>24)
*_u8(a,uint32(V+au))=uint8(gB)
eT=4
*_i32(a,uint32(l4))=eR-eT
*_i32(a,uint32(l3))=V+eT
*_u8(a,uint32(V+(au^eS)))=uint8(b)
gC=int32(uint32(b)>>8)
*_u8(a,uint32(V+(au^2)))=uint8(gC)
gD=int32(uint32(b)>>16)
*_u8(a,uint32(V+(au^1)))=uint8(gD)
k=d
n=bR
l=g
o=s
goto c
aj:bR=192
goto o
p:gv=base.B2i32(65535<uint32(b))
if gv==0{goto ch
}
bM= *_i32(a,uint32(l4))
if K&254!=196{goto ci
}
bN=bM
cj:if uint32(bN)<2{goto e
}
bO= *_i32(a,uint32(l3))
eK=K&1
if 65535<uint32(b){goto ck
}
bP=b
cl:gx=int32(uint32(bP)>>8)
*_u8(a,uint32(bO+eK))=uint8(gx)
eL=2
*_i32(a,uint32(l4))=bN-eL
*_i32(a,uint32(l3))=bO+eL
*_u8(a,uint32(bO+(eK^1)))=uint8(bP)
k=d
n=K
l=g
o=s
goto c
ak:K=196
goto p
an:if uint32(b)<128{z=b
A=g
goto f
}
if uint32(b-65377)<63{goto B
}
if b==8254{goto B
}
if b!=165{goto cm
}
B:ez= *_i32(a,uint32(l4))
if uint32(ez)<7{goto e
}
x= *_i32(a,uint32(l3))
gk=10267
*_u16(a,uint32(x))=uint16(gk)
if b!=8254{goto cn
}
gm=74
*_u8(a,uint32(x)+2)=uint8(gm)
bE=126
C:gp=10267
*_u16(a,uint32(x)+4)=uint16(gp)
*_u8(a,uint32(x)+3)=uint8(bE)
gq=66
*_u8(a,uint32(x)+6)=uint8(gq)
eA=7
*_i32(a,uint32(l3))=x+eA
*_i32(a,uint32(l4))=ez-eA
k=d
n=210
l=g
o=s
goto c
al:if uint32(b)<128{z=b
A=g
goto f
}
if uint32(b-65377)<=62{ar=b-61760
goto D
}
if b==28711{ar=17005
goto D
}
ep=3439
by=6879
bz=ep
eq=0
er=ep
aq=28711
co:if by==1{goto k
}
gh=base.B2i32(uint32(b)<uint32(aq))
if uint32(b)<uint32(aq){goto cp
}
bA=by-bz
cq:es=int32(uint32(bA)>>1)
if uint32(b)<uint32(aq){goto cr
}
bB=er
cs:et=es+bB
eu=1
bC=int32(*_u16(a,uint32(et<<(uint(eu)%32))+uint32(_consts[236])))
ev=int32(*_u16(a,uint32(int32(uint32(bC)>>8)*188+bC&255<<(uint(eu)%32))+uint32(_consts[228])))
if b!=ev{by=bA
bz=es
eq=bB
er=et
aq=ev
goto co
}
ar=bC+8481
D:ew= *_i32(a,uint32(l4))
if uint32(ew)<2{goto e
}
bD= *_i32(a,uint32(l3))
ex=128
gi=ar^ex
*_u8(a,uint32(bD)+1)=uint8(gi)
ey=2
*_i32(a,uint32(l4))=ew-ey
gj=int32(uint32(ar)>>8)^ex
*_u8(a,uint32(bD))=uint8(gj)
*_i32(a,uint32(l3))=bD+ey
k=d
n=208
l=g
o=s
goto c
am:if uint32(b)<128{z=b
A=g
goto f
}
if b!=8254{goto ct
}
z=126
A=g+1
goto f
ah:if uint32(b)<128{goto ao
}
goto k
ai:bj= *_i32(a,uint32(l4))
if uint32(bj)<=3{goto cu
}
q= *_i32(a,uint32(l3))
if q==0{goto cv
}
if q!=0{goto cw
}
ec=1
cx:bp=ec
cy:if 4<uint32(bp){goto d
}
ao=bp
bq=q
E: *_i32(a,uint32(l4))=bj-ao
*_i32(a,uint32(l3))=ao+bq
k=d
n=200
l=g
o=s
goto c
ag:dY= *_i32(a,uint32(l4))
if uint32(dY)<4{goto e
}
dZ= *_i32(a,uint32(l3))
*_i32(a,uint32(dZ))=b
d0=4
*_i32(a,uint32(l4))=dY-d0
*_i32(a,uint32(l3))=dZ+d0
k=d
n=198
l=g
o=s
goto c
cu:r=h+28
if r==0{goto cz
}
if r!=0{goto cA
}
d6=1
cB:I=d6
cC:if uint32(bj)<uint32(I){goto e
}
bm= *_i32(a,uint32(l3))
if I==0{ao=I
bq=bm
goto E
}
base.MemoryCopy(m,bm,h+28,I)
ao=I
bq=bm
goto E
cz:I=0
goto cC
cA:if uint32(b)<=127{goto cD
}
d1= *(*int32)(unsafe.Add(a,_consts[224]))
if d1!=0{goto cE
}
d2=28255024
*(*int32)(unsafe.Add(a,_consts[224]))=d2
d3=d2
cF:fU= *_i32(a,uint32(d3))
if fU==0{goto cG
}
if uint32(b)<=2047{goto cH
}
if base.B2i32(b&-8192!=57344)&base.B2i32(55296<=uint32(b))==0{goto cI
}
if uint32(b-65536)<=1048575{goto cJ
}
*(*int32)(unsafe.Add(a,_consts[7]))=25
cK:H= -1
h:d6=H
goto cB
cD: *_u8(a,uint32(r))=uint8(b)
H=1
goto h
cE:d3=d1
goto cF
cG:if b&-128==57216{*_u8(a,uint32(r))=uint8(b)
H=1
goto h
}
*(*int32)(unsafe.Add(a,_consts[7]))=25
goto cK
cH:fV=b&63|128
*_u8(a,uint32(r)+1)=uint8(fV)
fW=int32(uint32(b)>>6)|192
*_u8(a,uint32(r))=uint8(fW)
H=2
goto h
cI:d4=63
d5=128
fX=b&d4|d5
*_u8(a,uint32(r)+2)=uint8(fX)
fY=int32(uint32(b)>>12)|224
*_u8(a,uint32(r))=uint8(fY)
fZ=int32(uint32(b)>>6)&d4|d5
*_u8(a,uint32(r)+1)=uint8(fZ)
H=3
goto h
cJ:bk=63
bl=128
f0=b&bk|bl
*_u8(a,uint32(r)+3)=uint8(f0)
f1=int32(uint32(b)>>18)|240
*_u8(a,uint32(r))=uint8(f1)
f2=int32(uint32(b)>>6)&bk|bl
*_u8(a,uint32(r)+2)=uint8(f2)
f3=int32(uint32(b)>>12)&bk|bl
*_u8(a,uint32(r)+1)=uint8(f3)
H=4
goto h
cv:bp=0
goto cy
cw:if uint32(b)<=127{goto cL
}
d7= *(*int32)(unsafe.Add(a,_consts[224]))
if d7!=0{goto cM
}
d8=28255024
*(*int32)(unsafe.Add(a,_consts[224]))=d8
d9=d8
cN:f4= *_i32(a,uint32(d9))
if f4==0{goto cO
}
if uint32(b)<=2047{goto cP
}
if base.B2i32(b&-8192!=57344)&base.B2i32(55296<=uint32(b))==0{goto cQ
}
if uint32(b-65536)<=1048575{goto cR
}
*(*int32)(unsafe.Add(a,_consts[7]))=25
cS:J= -1
i:ec=J
goto cx
cL: *_u8(a,uint32(q))=uint8(b)
J=1
goto i
cM:d9=d7
goto cN
cO:if b&-128==57216{*_u8(a,uint32(q))=uint8(b)
J=1
goto i
}
*(*int32)(unsafe.Add(a,_consts[7]))=25
goto cS
cP:f5=b&63|128
*_u8(a,uint32(q)+1)=uint8(f5)
f6=int32(uint32(b)>>6)|192
*_u8(a,uint32(q))=uint8(f6)
J=2
goto i
cQ:ea=63
eb=128
f7=b&ea|eb
*_u8(a,uint32(q)+2)=uint8(f7)
f8=int32(uint32(b)>>12)|224
*_u8(a,uint32(q))=uint8(f8)
f9=int32(uint32(b)>>6)&ea|eb
*_u8(a,uint32(q)+1)=uint8(f9)
J=3
goto i
cR:bn=63
bo=128
ga=b&bn|bo
*_u8(a,uint32(q)+3)=uint8(ga)
gb=int32(uint32(b)>>18)|240
*_u8(a,uint32(q))=uint8(gb)
gc=int32(uint32(b)>>6)&bn|bo
*_u8(a,uint32(q)+2)=uint8(gc)
gd=int32(uint32(b)>>12)&bn|bo
*_u8(a,uint32(q)+1)=uint8(gd)
J=4
goto i
cT:if uint32(b-65377)<=62{goto cU
}
ed=28711
if b==ed{u=17005
goto F
}
ee=3439
ap=ed
br=6879
bs=ee
ef=ee
eg=0
cV:if br==1{u=0
goto F
}
ge=base.B2i32(uint32(b)<uint32(ap))
if uint32(b)<uint32(ap){goto cW
}
bt=ef
cX:if uint32(b)<uint32(ap){goto cY
}
bu=br-bs
cZ:bv=1
eh=int32(uint32(bu)>>(uint(bv)%32))
ei=bt+eh
bw=int32(*_u16(a,uint32(ei<<(uint(bv)%32))+uint32(_consts[236])))
ej=int32(*_u16(a,uint32(int32(uint32(bw)>>8)*188+bw&255<<(uint(bv)%32))+uint32(_consts[228])))
if b!=ej{ap=ej
br=bu
bs=eh
ef=ei
eg=bt
goto cV
}
u=bw+8481
F:if u==0{goto k
}
ek= *_i32(a,uint32(l4))
if uint32(ek)<2{goto e
}
bx= *_i32(a,uint32(l3))
el=1
if uint32(u)<24320{goto c0
}
em=176
c1:gf=int32(uint32(int32(uint32(u)>>8)+el)>>(uint(el)%32))+em
*_u8(a,uint32(bx))=uint8(gf)
if u&256!=0{goto c2
}
en=u+126
c3: *_u8(a,uint32(bx)+1)=uint8(en)
eo=2
*_i32(a,uint32(l3))=bx+eo
*_i32(a,uint32(l4))=ek-eo
k=d
n=209
l=g
o=s
goto c
ct:if b!=165{goto cT
}
z=92
A=g+1
goto f
cU:z=b-65216
A=g
goto f
cW:bt=eg
goto cX
cY:bu=bs
goto cZ
c0:em=112
goto c1
c2:gg=base.I32_div_u_s(u&255,int32(96))
en=u+gg+31
goto c3
cp:bA=bz
goto cq
cr:bB=eq
goto cs
cm:eB=28711
if b==eB{U=17005
goto G
}
eC=3439
as=eB
bF=6879
bG=eC
eD=eC
eE=0
c4:if bF==1{U=0
goto G
}
gr=base.B2i32(uint32(b)<uint32(as))
if uint32(b)<uint32(as){goto c5
}
bH=eD
c6:if uint32(b)<uint32(as){goto c7
}
bI=bF-bG
c8:bJ=1
eF=int32(uint32(bI)>>(uint(bJ)%32))
eG=bH+eF
bK=int32(*_u16(a,uint32(eG<<(uint(bJ)%32))+uint32(_consts[236])))
eH=int32(*_u16(a,uint32(int32(uint32(bK)>>8)*188+bK&255<<(uint(bJ)%32))+uint32(_consts[228])))
if b!=eH{as=eH
bF=bI
bG=eF
eD=eG
eE=bH
goto c4
}
U=bK+8481
G:if U==0{goto k
}
eI= *_i32(a,uint32(l4))
if uint32(eI)<8{goto e
}
F= *_i32(a,uint32(l3))
gs=10267
*_u16(a,uint32(F)+5)=uint16(gs)
*_u8(a,uint32(F)+4)=uint8(U)
bL=8
gt=int32(uint32(U)>>(uint(bL)%32))
*_u8(a,uint32(F)+3)=uint8(gt)
eJ=66
*_u8(a,uint32(F)+2)=uint8(eJ)
gu=9243
*_u16(a,uint32(F))=uint16(gu)
*_u8(a,uint32(F)+7)=uint8(eJ)
*_i32(a,uint32(l4))=eI-bL
*_i32(a,uint32(l3))=F+bL
k=d
n=210
l=g
o=s
goto c
c9:gn=73
*_u8(a,uint32(x)+2)=uint8(gn)
bE=b+ -64
goto C
cn:if b!=165{goto c9
}
gl=74
*_u8(a,uint32(x)+2)=uint8(gl)
bE=92
goto C
c5:bH=eE
goto c6
c7:bI=bG
goto c8
ci:if uint32(bM)<4{goto e
}
eM=4
*_i32(a,uint32(l4))=bM-eM
at= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=at+eM
eN=1
bQ=K&eN
eO=b-65536
gy=int32(uint32(eO)>>18)|216
*_u8(a,uint32(at+bQ))=uint8(gy)
eP=bQ^eN
gz=int32(uint32(eO)>>10)
*_u8(a,uint32(at+eP))=uint8(gz)
eQ=at+2
gA=int32(uint32(b)>>8)&3|220
*_u8(a,uint32(eQ+bQ))=uint8(gA)
*_u8(a,uint32(eQ+eP))=uint8(b)
k=d
n=K
l=g
o=s
goto c
ch:gw= *_i32(a,uint32(l4))
bN=gw
goto cj
ck:bP=65533
goto cl
aq:eV=1
y=42
bS=eV
av=av+eV
goto q
ar:if uint32(y)<uint32(N){bU=y
goto H
}
bT=y-N
eW=X+b6+bT+int32(uint32(bT)>>2)
gF=int32(*_u8(a,uint32(eW)+1))
eX=bT<<1&6
eY=gF<<(uint(8-eX)%32)&1020
gG=int32(*_u8(a,uint32(eW)))
eZ=eY|int32(uint32(gG)>>(uint(eX)%32))
if uint32(eY)<256{bU=eZ
goto H
}
gH=int32(*_u16(a,uint32(eZ<<1)+uint32(_consts[234])))
bU=gH
H:if y==bU{z=y
A=av
goto f
}
goto as
at:bV=p<<2&252
L=bV
bW=ca-N+bV
bX=ca-az<<3+bV<<1
da:if uint32(L)<uint32(N){bY=L
goto I
}
e0=L+(X-N)+int32(uint32(bW)>>2)
gI=int32(*_u8(a,uint32(e0)+uint32(_consts[237])))
e1=bX&6
e2=gI<<(uint(8-e1)%32)&1020
gJ=int32(*_u8(a,uint32(e0)+uint32(_consts[238])))
e3=e2|int32(uint32(gJ)>>(uint(e1)%32))
if uint32(e2)<256{bY=e3
goto I
}
gK=int32(*_u16(a,uint32(e3<<1)+uint32(_consts[234])))
bY=gK
I:if y==bY{goto db
}
e4=1
e5=L+e4
if e5!=256{L=e5
bW=bW+e4
bX=bX+2
goto da
}
goto au
db:z=L
A=av
goto f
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
