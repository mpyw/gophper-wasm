//go:build !arm64 && !amd64

package p143
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p142"
"math"
"unsafe"
)
func Fn979(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,ae,b,w,x,k,i,af,y,ag,r,s,z,A,B,l int32
var C,n,D,ah,ai,E,aj,F,ak,al,e,f,G,H,o,j int32
var am,I,an,t,u,J,K,L,p,N,q,O,ao,ap,P,aq int32
var Q,ar,as,g,h,at,au,av,aw,R,S,T,U,ax,ay,az int32
var aA,V,aB,aC,W,X,aD,aE,aF,aG,v,aH,aI,Y,Z,aa int32
var ab,ac,aJ,d,aK,aL,aM,aN int32
var ad,aO,aP,aQ,aR int64
c=0
ae=m.G0
b=ae-48
m.G0=b
ad=0
*_i64(a,uint32(b)+40)=ad
*_i64(a,uint32(b)+32)=ad
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+24)=c
w=int32(*_u8(a,uint32(l0)+8))
if w==8{goto i
}
E=w
j:switch E&255-1{case 0:goto k
default:case 3:goto l
case 5:goto m
}
F=1
ak=Fn11526(m,l0,b+40,F)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{d=F
goto b
}
e=0
f=c
c:G=int32(*_u8(a,uint32(l1)+8))
if G==8{goto n
}
P=G
o:switch P&255-1{case 0:goto p
default:case 3:goto q
case 5:goto r
}
Q=1
ar=Fn11526(m,l1,b+32,Q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{d=Q
goto b
}
g=0
h=c
d:if e!=0{goto s
}
if f!=0{goto t
}
aQ= *_i64(a,uint32(b)+40)
av=Fn1042(m,aQ)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+28)=av
R=0
u: *_i32(a,uint32(b)+20)=R
v:if g!=0{goto w
}
if h==0{goto x
}
W=1
X=h+20
aD= *_i32(a,uint32(h)+16)
aE=Fn1060(m,b+24,X,X+aD,0,b+16,W)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{d=W
goto b
}
aG= *_i32(a,uint32(b)+16)
v=aG
g:aH= *_i32(a,uint32(b)+20)
if aH|v<0{goto y
}
Y= *_i32(a,uint32(b)+28)
Z= *_i32(a,uint32(b)+24)
aa= *_i32(a,uint32(Y)+4)
ab= *_i32(a,uint32(Z)+4)
if uint32(ab)<uint32(aa){goto z
}
ac=ab
A:aJ=Fn1031(m,Y,Z,ac,1)
a=m.M
d=aJ
b:aK=int32(*_u8(a,uint32(l0)+8))
if aK!=8{goto B
}
C:aM=int32(*_u8(a,uint32(l1)+8))
if aM!=8{goto D
}
h:m.G0=b+48
return d
k: *_i64(a,uint32(b)+40)=0
d=1
goto b
m:aj= *_i32(a,uint32(l0))
e=0
f=aj
goto c
l:aO= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+40)=aO
e=0
f=c
goto c
i:x= *_i32(a,uint32(l0))
k= *_i32(a,uint32(x)+16)
i= *(*int32)(unsafe.Add(a,_consts[0]))
if k==i{e=x
f=c
goto c
}
af=int32(*_u8(a,uint32(i)+16))
if af&1!=0{goto E
}
B=k
F:l= *_i32(a,uint32(B)+8)
C=base.B2i32(l==i)
if l==i{n=C
goto e
}
if l!=0{B=l
goto F
}
n=C
e:D=n
G:if D!=0{goto H
}
ai=int32(*_u8(a,uint32(l0)+8))
E=ai
goto j
E:y= *_i32(a,uint32(k)+312)
if y==0{goto I
}
ag= *_i32(a,uint32(k)+328)
r=ag
s=y-1
J:z= *_i32(a,uint32(r))
A=base.B2i32(z==i)
if z==i{n=A
goto e
}
if s!=0{r=r+4
s=s-1
goto J
}
n=A
goto e
I:D=0
goto G
H:ah= *_i32(a,uint32(l0))
e=ah
f=c
goto c
a:return 0
p: *_i64(a,uint32(b)+32)=0
d=1
goto b
r:aq= *_i32(a,uint32(l1))
g=0
h=aq
goto d
q:aP= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+32)=aP
g=0
h=c
goto d
n:H= *_i32(a,uint32(l1))
o= *_i32(a,uint32(H)+16)
j= *(*int32)(unsafe.Add(a,_consts[0]))
if o==j{g=H
h=c
goto d
}
am=int32(*_u8(a,uint32(j)+16))
if am&1!=0{goto K
}
L=o
L:p= *_i32(a,uint32(L)+8)
N=base.B2i32(p==j)
if p==j{q=N
goto f
}
if p!=0{L=p
goto L
}
q=N
f:O=q
M:if O!=0{goto N
}
ap=int32(*_u8(a,uint32(l1)+8))
P=ap
goto o
K:I= *_i32(a,uint32(o)+312)
if I==0{goto O
}
an= *_i32(a,uint32(o)+328)
t=an
u=I-1
P:J= *_i32(a,uint32(t))
K=base.B2i32(J==j)
if J==j{q=K
goto f
}
if u!=0{t=t+4
u=u-1
goto P
}
q=K
goto f
O:O=0
goto M
N:ao= *_i32(a,uint32(l1))
g=ao
h=c
goto d
t:S=1
T=20
U=f+T
ax= *_i32(a,uint32(f)+16)
ay=Fn1060(m,b+28,U,U+ax,0,b+T,S)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{d=S
goto b
}
goto v
s:at= *_i32(a,uint32(e-8))
*_i32(a,uint32(b)+28)=at
au= *_i32(a,uint32(e-12))
R=au
goto u
w:aA= *_i32(a,uint32(g-8))
*_i32(a,uint32(b)+24)=aA
V= *_i32(a,uint32(g-12))
*_i32(a,uint32(b)+16)=V
v=V
goto g
x:aR= *_i64(a,uint32(b)+32)
aB=Fn1042(m,aR)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+24)=aB
v=0
goto g
y: *_i32(a,uint32(b))=2147483647
Fn13880(m,9102044,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d=1
goto b
z:ac=aa
goto A
B:Fn1045(m,b+28)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto C
D:Fn1045(m,b+24)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto h
goto h
}
func Fn3885(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var gp,pn,b,cE,v,j,gq,w,at,cF,cG,po,x,gr,au,pp int32
var cH,aN,l,cI,gs,aO,pq,cJ,cK,gt,cL,aP,gu,cM,gv,gw int32
var pr,gx,gy,Q,ps,gz,gA,gB,cN,gC,pt,cO,pu,pv,gD,gE int32
var gF,gG,pw,gH,gI,px,cP,gJ,gK,cQ,aQ,gL,gM,aR,gN,gO int32
var gP,R,cR,cS,gQ,aS,cT,py,gR,gS,av,gT,aT,gU,n,cU int32
var gV,cV,S,k,e,cW,pz,y,gW,aw,pA,cX,aU,o,cY,gX int32
var aV,pB,cZ,c0,gY,c1,aW,gZ,c2,g0,g1,pC,g2,g3,T,pD int32
var g4,g5,g6,c3,g7,pE,c4,pF,pG,g8,g9,ha,hb,pH,hc,hd int32
var pI,c5,he,hf,c6,aX,hg,hh,aY,hi,hj,hk,U,c7,c8,hl int32
var aZ,c9,pJ,a0,da,hm,hn,a1,a2,V,pK,ho,hp,ax,pL,db int32
var hq,hr,z,g,hs,c,ht,pM,pN,a3,hu,hv,dc,dd,hw,a4 int32
var pO,hx,hy,pP,pQ,de,pR,A,hz,ay,pS,df,a5,p,dg,hA int32
var a6,pT,dh,di,hB,dj,a7,hC,dk,hD,hE,pU,hF,hG,W,pV int32
var hH,hI,hJ,dl,hK,pW,dm,pX,pY,hL,hM,hN,hO,pZ,hP,hQ int32
var p0,dn,hR,hS,do,a8,hT,hU,a9,hV,hW,hX,X,dp,dq,hY int32
var ba,dr,ds,hZ,dt,h0,bb,p1,h1,h2,p2,du,p3,h3,p4,h4 int32
var Y,dv,h5,h6,h7,f,Z,h8,dw,h9,ia,p5,B,ib,az,p6 int32
var dx,bc,q,dy,ic,bd,p7,dz,dA,id,dB,be,ie,dC,ig,ih int32
var p8,ii,ij,aa,p9,ik,il,im,dD,in,qa,dE,qb,qc,io,ip int32
var iq,ir,qd,is,it,qe,dF,iu,iv,dG,bf,iw,ix,bg,iy,iz int32
var iA,ab,dH,dI,iB,bh,dJ,qf,qg,bi,dK,iC,iD,bj,bk,ac int32
var qh,iE,iF,aA,qi,dL,iG,iH,C,h,iI,d,iJ,qj,qk,dM int32
var dN,iK,dO,dP,iL,iM,ql,D,iN,aB,qm,dQ,bl,r,dR,iO int32
var bm,qn,dS,dT,iP,dU,bn,iQ,dV,iR,iS,qo,iT,iU,ad,qp int32
var iV,iW,iX,dW,iY,qq,dX,qr,qs,iZ,i0,i1,i2,qt,i3,i4 int32
var qu,dY,i5,i6,dZ,bo,i7,i8,bp,i9,ja,jb,ae,d0,d1,jc int32
var bq,d2,qv,d3,qw,E,jd,aC,qx,d4,br,s,d5,je,bs,qy int32
var d6,d7,jf,d8,bt,jg,d9,jh,ji,qz,jj,jk,af,qA,jl,jm int32
var jn,ea,jo,qB,eb,qC,qD,jp,jq,jr,js,qE,jt,ju,qF,ec int32
var jv,jw,ed,bu,jx,jy,bv,jz,jA,jB,ag,ee,ef,jC,bw,eg int32
var qG,jD,qH,F,jE,aD,qI,eh,bx,t,ei,jF,by,qJ,ej,ek int32
var jG,el,bz,jH,em,jI,jJ,qK,jK,jL,ah,qL,jM,jN,jO,en int32
var jP,qM,eo,qN,qO,jQ,jR,jS,jT,qP,jU,jV,qQ,ep,jW,jX int32
var eq,bA,jY,jZ,bB,j0,j1,j2,ai,er,es,j3,bC,et,qR,j4 int32
var qS,eu,qT,G,j5,aE,qU,ev,bD,u,ew,j6,bE,qV,ex,ey int32
var j7,ez,bF,j8,eA,j9,ka,qW,kb,kc,aj,qX,kd,ke,kf,eB int32
var kg,qY,eC,qZ,q0,kh,ki,kj,kk,q1,kl,km,q2,eD,kn,ko int32
var eE,bG,kp,kq,bH,kr,ks,kt,ak,eF,eG,ku,bI,eH,kv,bJ int32
var kw,q3,i int32
var bK,kx,bL,aF,ky,kz,kA,kB,kC,kD,bM,kE,eI,eJ,q4,kF int64
var q5,eK,kG,eL,kH,kI,eM,eN,kJ,al,kK,bN,kL,kM,kN,kO int64
var kP,bO,eO,kQ,kR,kS,kT,kU,bP,kV,kW,kX,kY,eP,kZ,k0 int64
var k1,eQ,eR,k2,bQ,k3,eS,eT,k4,eU,k5,k6,k7,bR,k8,bS int64
var aG,k9,la,lb,lc,ld,le,bT,lf,eV,eW,q6,lg,q7,eX,lh int64
var eY,li,lj,eZ,e0,lk,am,ll,bU,lm,ln,lo,lp,lq,bV,e1 int64
var lr,ls,lt,lu,lv,bW,lw,lx,ly,lz,e2,lA,lB,lC,e3,e4 int64
var lD,bX,lE,e5,e6,lF,e7,lG,lH,lI,bY,lJ,bZ,aH,lK,lL int64
var lM,lN,lO,lP,b0,lQ,e8,e9,q8,lR,q9,fa,lS,fb,lT,lU int64
var fc,fd,lV,an,lW,b1,lX,lY,lZ,l4,l5,b2,fe,l6,l7,l8 int64
var l9,ma,b3,mb,mc,md,me,ff,mf,mg,mh,fg,fh,mi,b4,mj int64
var fi,fj,mk,fk,ml,mm,mn,b5,mo,b6,aI,mp,mq,mr,ms,mt int64
var mu,b7,mv,fl,fm,ra,mw,rb,fn,mx,fo,my,mz,fp,fq,mA int64
var ao,mB,b8,mC,mD,mE,mF,mG,b9,fr,mH,mI,mJ,mK,mL,ca int64
var mM,mN,mO,mP,fs,mQ,mR,mS,ft,fu,mT,cb,mU,fv,fw,mV int64
var fx,mW,mX,mY,cc,mZ,cd,aJ,m0,m1,m2,m3,m4,m5,ce,m6 int64
var fy,fz,rc,m7,rd,fA,m8,fB,m9,na,fC,fD,nb,ap,nc,cf int64
var nd,ne,nf,ng,nh,cg,fE,ni,nj,nk,nl,nm,ch,nn,no,np int64
var nq,fF,nr,ns,nt,fG,fH,nu,ci,nv,fI,fJ,nw,fK,nx,ny int64
var nz,cj,nA,ck,aK,nB,nC,nD,nE,nF,nG,cl,nH,fL,fM,re int64
var nI,rf,fN,nJ,fO,nK,nL,fP,fQ,nM,aq,nN,cm,nO,nP,nQ int64
var nR,nS,cn,fR,nT,nU,nV,nW,nX,co,nY,nZ,n0,n1,fS,n2 int64
var n3,n4,fT,fU,n5,cp,n6,fV,fW,n7,fX,n8,n9,oa,cq,ob int64
var cr,aL,oc,od,oe,of,og,oh,cs,oi,fY,fZ,rg,oj,rh,f0 int64
var ok,f1,ol,om,f2,f3,on,ar,oo,ct,op,oq,or,os,ot,cu int64
var f4,ou,ov,ow,ox,oy,cv,oz,oA,oB,oC,f5,oD,oE,oF,f6 int64
var f7,oG,cw,oH,f8,f9,oI,ga,oJ,oK,oL,cx,oM,cy,aM,oN int64
var oO,oP,oQ,oR,oS,cz,oT,gb,gc,ri,oU,rj,gd,oV,ge,oW int64
var oX,gf,gg,oY,as,oZ,cA,o0,o1,o2,o3,o4,cB,gh,o5,o6 int64
var o7,o8,o9,cC,pa,pb,pc,pd,gi,pe,pf,pg,gj,gk,ph,cD int64
var pi,gl,gm,pj,gn,pk,pl,pm int64
var H,I,J,K,L,N,O,P float64
gp=0
pn=m.G0
b=pn-128
m.G0=b
cE=l1+32
v=l2
j=gp
aq:gq=j+b
w=int32(*_u8(a,uint32(v)))
if 9<uint32((w-48)&255){goto ar
}
if j!=128{goto as
}
at=128
at:cF=v+1
if uint32(cF)<uint32(l3){v=cF
j=at
goto aq
}
cG=0
bK=0
po=m.G0
x=po-32
m.G0=x
gr=b+at
if at==cG{aN=b
l=b
goto q
}
au=b
au:pp=int32(*_u8(a,uint32(au)))
if pp!=48{aN=au
l=au
goto q
}
cH=au+1
if uint32(cH)<uint32(gr){au=cH
goto au
}
aN=cH
l=b
q:cI=gr-aN
gs=l+cI-1
if cI<2{cK=gs
goto r
}
aO=gs
av:pq=int32(*_u8(a,uint32(aO)))
if pq!=48{cK=aO
goto r
}
cJ=aO-1
if uint32(l)<uint32(cJ){aO=cJ
goto av
}
cK=cJ
r:gt=cK-l
cL=gt+1
if cL==0{H=float64(0)
goto d
}
aP=cG+cI
if 309<aP{H=math.Float64frombits(uint64(0x7ff0000000000000))
goto d
}
if aP< -323{H=float64(0)
goto d
}
gu=2
kx=bK
cM=0
gv=(at+cG+b)<<(uint(gu)%32)-aN<<(uint(gu)%32)-4
aw:gw=cM+l
pr=int32(*_u8(a,uint32(gw)))
bL=kx*10+base.I64_extend_i32_u(pr-48)&255
gx=gv-4
gy=1
Q=cM+gy
if uint32(l+cL)<=uint32(gw+gy){goto ax
}
if uint64(bL)<1844674407370955161{kx=bL
cM=Q
gv=gx
goto aw
}
ax:if Q!=cL{goto ay
}
aF=bL
ky=bK
az:gz=aP-Q
if aF==0{goto aA
}
if aF<0{bM=bK
goto s
}
kz=bK
kA=aF
aB:kB=1
kC=kz+kB
kD=kA<<(uint(kB)%64)
if 0<=kD{kz=kC
kA=kD
goto aB
}
bM=kC
s:if gz< -348{H=float64(0)
goto d
}
kE=bM&4294967295
eI=ky<<(uint(kE)%64)
eJ=aF<<(uint(kE)%64)
gA=base.I32_wrap_i64(bM)
gB=8
cN=x+gB
gC=0
*_i32(a,uint32(cN)+12)=gC
pt=base.I32_div_s(gz+348,gB)
cO=pt<<4
pu=int32(*_i16(a,uint32(cO)+uint32(_consts[1])))
*_i32(a,uint32(cN)+8)=pu
q4= *_i64(a,uint32(cO)+uint32(_consts[2]))
*_i64(a,uint32(cN))=q4
pv=int32(*_i16(a,uint32(cO)+uint32(_consts[3])))
*_i32(a,uint32(x+28))=pv
kF= *_i64(a,uint32(x)+8)
gD= *_i32(a,uint32(x)+28)
gE=aP-gD
if Q==gE{goto aC
}
gF=gE-Q
if uint32(gF)<=7{goto aD
}
gH=gC
eK=0
aE:if 18-gt<gF{goto aF
}
kG=eI
aG:eL=32
kH=eK*(eJ&4294967295)
kI=2147483648
eM=eK*int64(uint64(eJ)>>(uint(eL)%64))+int64(uint64(kH)>>(uint(eL)%64))+int64(uint64(kH&kI+kI)>>(uint(eL)%64))
eN=kG
gI=gH-gA- -64
aH:px= *_i32(a,uint32(x)+16)
if eN==0{goto aI
}
kJ=9
aJ:al=32
kK=int64(uint64(eM)>>(uint(al)%64))
bN=4294967295
kL=kF&bN
kM=kK*kL
kN=int64(uint64(kF)>>(uint(al)%64))
kO=eM&bN
kP=kO*kN
bO=int64(uint64(kM)>>(uint(al)%64))+kK*kN+int64(uint64(kP)>>(uint(al)%64))+int64(uint64(kM&bN+int64(uint64(kO*kL)>>(uint(al)%64))+kP&bN+2147483648)>>(uint(al)%64))
if bO==0{goto aK
}
eO=0
if bO<eO{bP=eO
goto t
}
kQ=eO
kR=bO
aL:kS=1
kT=kQ+kS
kU=kR<<(uint(kS)%64)
if 0<=kU{kQ=kT
kR=kU
goto aL
}
bP=kT
t:kV=bP&4294967295
kW=(kJ+eN)<<(uint(kV)%64)
kX=bO<<(uint(kV)%64)
cP=gI+px-base.I32_wrap_i64(bP)
gJ=cP+1202
if uint32(gJ)<=uint32(cP+128){goto aM
}
gK=0
aN:cQ=cP- -64
if-1086<cQ{goto aO
}
aQ=gK
aP:if 3<uint32(aQ){goto aQ
}
gL=4-aQ
kY=base.I64_extend_i32_u(gL)
gM=gL+cQ
eP=int64(uint64(kX)>>(uint(kY)%64))
kZ=kW>>(uint(kY)%64)+9
aR=60
aR:gN=aR+gM
k0=base.I64_extend_i32_u(aR)
k1= -1
eQ=int64(uint64(eP)>>(uint(k0)%64))+base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(aR-1))%64)+kZ)<=uint64(eP&(k1<<(uint(k0)%64)^k1)<<3)))
if 9007199254740992<=uint64(eQ){goto aS
}
bQ=eQ
R=gN
aT:if 971<R{H=math.Float64frombits(uint64(0x7ff0000000000000))
goto d
}
if R< -1074{H=float64(0)
goto d
}
k3=bQ&4503599627370496
if R== -1074{goto u
}
if k3!=0{goto u
}
eS=bQ
cR=R
aU:cS=cR-1
eT=eS<<1
k4=eS&2251799813685248
gQ=base.B2i32(k4==0)
if cR< -1072{aS=cS
eU=eT
cT=gQ
goto v
}
if k4==0{eS=eT
cR=cS
goto aU
}
aS=cS
eU=eT
cT=gQ
v:k5=base.I64_extend_i32_u(aS+1075)<<52
if cT&1!=0{goto aV
}
k6=k5
aW:if aS== -1074{goto aX
}
k7=k5
aY:H=base.F64_reinterpret_i64(eU&4503599627370495|k7)
d:m.G0=x+32
py=0
*_u8(a,uint32(l1)+24)=uint8(py)
*_i32(a,uint32(l1)+56)=14
*_f64(a,uint32(l1)+16)=H
i=cF
c:m.G0=b+128
return i
ar:if w&255!=46{goto aZ
}
gR=v+1
if uint32(l3)<=uint32(gR){goto w
}
gS=int32(*_u8(a,uint32(gR)))
if uint32((gS-58)&255)<246{goto w
}
av=v+2
gT=gS
aT=j
a0:gU=128
if aT!=gU{goto a1
}
n=gU
a2:if uint32(l3)<=uint32(av){goto a3
}
cU=int32(*_u8(a,uint32(av)))
gV=av+1
if uint32((cU-48)&255)<10{av=gV
gT=cU
aT=n
goto a0
}
cV=cU
S=b+n
k=j-n
e=gV-1
a4:if cV&223!=69{goto a5
}
*_i32(a,uint32(cE))=e
a3=e+1
if uint32(l3)<=uint32(a3){goto a6
}
h3=0
p4=int32(*_u8(a,uint32(a3)))
switch p4-43{case 0:h4=h3
goto x
default:Y=a3
dv=h3
case 2:goto a7
}
a8:if uint32(l3)<=uint32(Y){goto y
}
h5=int32(*_u8(a,uint32(Y)))
if uint32((h5-58)&255)<246{goto y
}
h6=h5-48
h7=Y+1
if uint32(h7)<uint32(l3){goto a9
}
dO=h6
ba:dP=S-b
if dv!=0{goto bb
}
iL=dO
bc:iM=iL+k
cc=0
ql=m.G0
D=ql-32
m.G0=D
iN=b+dP
if dP==0{bl=b
r=b
goto z
}
aB=b
bd:qm=int32(*_u8(a,uint32(aB)))
if qm!=48{bl=aB
r=aB
goto z
}
dQ=aB+1
if uint32(dQ)<uint32(iN){aB=dQ
goto bd
}
bl=dQ
r=b
z:dR=iN-bl
iO=r+dR-1
if dR<2{dT=iO
goto A
}
bm=iO
be:qn=int32(*_u8(a,uint32(bm)))
if qn!=48{dT=bm
goto A
}
dS=bm-1
if uint32(r)<uint32(dS){bm=dS
goto be
}
dT=dS
A:iP=dT-r
dU=iP+1
if dU==0{L=float64(0)
goto e
}
bn=iM+dR
if 309<bn{L=math.Float64frombits(uint64(0x7ff0000000000000))
goto e
}
if bn< -323{L=float64(0)
goto e
}
iQ=2
mZ=cc
dV=0
iR=(dP+iM+b)<<(uint(iQ)%32)-bl<<(uint(iQ)%32)-4
bf:iS=dV+r
qo=int32(*_u8(a,uint32(iS)))
cd=mZ*10+base.I64_extend_i32_u(qo-48)&255
iT=iR-4
iU=1
ad=dV+iU
if uint32(r+dU)<=uint32(iS+iU){goto bg
}
if uint64(cd)<1844674407370955161{mZ=cd
dV=ad
iR=iT
goto bf
}
bg:if ad!=dU{goto bh
}
aJ=cd
m0=cc
bi:iV=bn-ad
if aJ==0{goto bj
}
if aJ<0{ce=cc
goto B
}
m1=cc
m2=aJ
bk:m3=1
m4=m1+m3
m5=m2<<(uint(m3)%64)
if 0<=m5{m1=m4
m2=m5
goto bk
}
ce=m4
B:if iV< -348{L=float64(0)
goto e
}
m6=ce&4294967295
fy=m0<<(uint(m6)%64)
fz=aJ<<(uint(m6)%64)
iW=base.I32_wrap_i64(ce)
iX=8
dW=D+iX
iY=0
*_i32(a,uint32(dW)+12)=iY
qq=base.I32_div_s(iV+348,iX)
dX=qq<<4
qr=int32(*_i16(a,uint32(dX)+uint32(_consts[1])))
*_i32(a,uint32(dW)+8)=qr
rc= *_i64(a,uint32(dX)+uint32(_consts[2]))
*_i64(a,uint32(dW))=rc
qs=int32(*_i16(a,uint32(dX)+uint32(_consts[3])))
*_i32(a,uint32(D+28))=qs
m7= *_i64(a,uint32(D)+8)
iZ= *_i32(a,uint32(D)+28)
i0=bn-iZ
if ad==i0{goto bl
}
i1=i0-ad
if uint32(i1)<=7{goto bm
}
i3=iY
fA=0
bn:if 18-iP<i1{goto bo
}
m8=fy
bp:fB=32
m9=fA*(fz&4294967295)
na=2147483648
fC=fA*int64(uint64(fz)>>(uint(fB)%64))+int64(uint64(m9)>>(uint(fB)%64))+int64(uint64(m9&na+na)>>(uint(fB)%64))
fD=m8
i4=i3-iW- -64
bq:qu= *_i32(a,uint32(D)+16)
if fD==0{goto br
}
nb=9
bs:ap=32
nc=int64(uint64(fC)>>(uint(ap)%64))
cf=4294967295
nd=m7&cf
ne=nc*nd
nf=int64(uint64(m7)>>(uint(ap)%64))
ng=fC&cf
nh=ng*nf
cg=int64(uint64(ne)>>(uint(ap)%64))+nc*nf+int64(uint64(nh)>>(uint(ap)%64))+int64(uint64(ne&cf+int64(uint64(ng*nd)>>(uint(ap)%64))+nh&cf+2147483648)>>(uint(ap)%64))
if cg==0{goto bt
}
fE=0
if cg<fE{ch=fE
goto C
}
ni=fE
nj=cg
bu:nk=1
nl=ni+nk
nm=nj<<(uint(nk)%64)
if 0<=nm{ni=nl
nj=nm
goto bu
}
ch=nl
C:nn=ch&4294967295
no=(nb+fD)<<(uint(nn)%64)
np=cg<<(uint(nn)%64)
dY=i4+qu-base.I32_wrap_i64(ch)
i5=dY+1202
if uint32(i5)<=uint32(dY+128){goto bv
}
i6=0
bw:dZ=dY- -64
if-1086<dZ{goto bx
}
bo=i6
by:if 3<uint32(bo){goto bz
}
i7=4-bo
nq=base.I64_extend_i32_u(i7)
i8=i7+dZ
fF=int64(uint64(np)>>(uint(nq)%64))
nr=no>>(uint(nq)%64)+9
bp=60
bA:i9=bp+i8
ns=base.I64_extend_i32_u(bp)
nt= -1
fG=int64(uint64(fF)>>(uint(ns)%64))+base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bp-1))%64)+nr)<=uint64(fF&(nt<<(uint(ns)%64)^nt)<<3)))
if 9007199254740992<=uint64(fG){goto bB
}
ci=fG
ae=i9
bC:if 971<ae{L=math.Float64frombits(uint64(0x7ff0000000000000))
goto e
}
if ae< -1074{L=float64(0)
goto e
}
nv=ci&4503599627370496
if ae== -1074{goto D
}
if nv!=0{goto D
}
fI=ci
d0=ae
bD:d1=d0-1
fJ=fI<<1
nw=fI&2251799813685248
jc=base.B2i32(nw==0)
if d0< -1072{bq=d1
fK=fJ
d2=jc
goto E
}
if nw==0{fI=fJ
d0=d1
goto bD
}
bq=d1
fK=fJ
d2=jc
E:nx=base.I64_extend_i32_u(bq+1075)<<52
if d2&1!=0{goto bE
}
ny=nx
bF:if bq== -1074{goto bG
}
nz=nx
bH:L=base.F64_reinterpret_i64(fK&4503599627370495|nz)
e:m.G0=D+32
qv=1
*_u8(a,uint32(l1)+24)=uint8(qv)
*_i32(a,uint32(l1)+56)=14
*_f64(a,uint32(l1)+16)=L
i=l3
goto c
as: *_u8(a,uint32(gq))=uint8(w)
at=j+1
goto at
ay:ps=int32(*_u8(a,uint32(Q+l)))
aF=bL+base.I64_extend_i32_u(base.B2i32(52<uint32(ps)))
ky=4
goto az
aA:bM=64
goto s
aC:eM=eJ
eN=eI
gI=0-gA
goto aH
aD:gG=gx-gD<<2
q5=int64(*_u32(a,uint32(gG)+uint32(_consts[4])))
pw= *_i32(a,uint32(gG)+uint32(_consts[5]))
gH=pw
eK=q5
goto aE
aF:kG=eI+4
goto aG
aI:kJ=8
goto aJ
aK:bP=64
goto t
aM:gK=gJ
goto aN
aO:aQ=53
goto aP
aQ:gM=cQ
eP=kX
kZ=kW
aR=64-aQ
goto aR
aS:eR=eQ
gO=gN
bI:gP=gO+1
k2=int64(uint64(eR)>>1)
if 18014398509481983<uint64(eR){eR=k2
gO=gP
goto bI
}
bQ=k2
R=gP
goto aT
u:aS=R
eU=bQ
cT=base.B2i32(k3==0)
goto v
aV:k6=0
goto aW
aX:k7=k6
goto aY
y:j4=Y-1
qS=int32(*_u8(a,uint32(j4)))
eu=S-b
cx=0
qT=m.G0
G=qT-32
m.G0=G
j5=b+eu
if eu==0{bD=b
u=b
goto F
}
aE=b
bJ:qU=int32(*_u8(a,uint32(aE)))
if qU!=48{bD=aE
u=aE
goto F
}
ev=aE+1
if uint32(ev)<uint32(j5){aE=ev
goto bJ
}
bD=ev
u=b
F:ew=j5-bD
j6=u+ew-1
if ew<2{ey=j6
goto G
}
bE=j6
bK:qV=int32(*_u8(a,uint32(bE)))
if qV!=48{ey=bE
goto G
}
ex=bE-1
if uint32(u)<uint32(ex){bE=ex
goto bK
}
ey=ex
G:j7=ey-u
ez=j7+1
if ez==0{P=float64(0)
goto f
}
bF=k+ew
if 309<bF{P=math.Float64frombits(uint64(0x7ff0000000000000))
goto f
}
if bF< -323{P=float64(0)
goto f
}
j8=2
oM=cx
eA=0
j9=(eu+k+b)<<(uint(j8)%32)-bD<<(uint(j8)%32)-4
bL:ka=eA+u
qW=int32(*_u8(a,uint32(ka)))
cy=oM*10+base.I64_extend_i32_u(qW-48)&255
kb=j9-4
kc=1
aj=eA+kc
if uint32(u+ez)<=uint32(ka+kc){goto bM
}
if uint64(cy)<1844674407370955161{oM=cy
eA=aj
j9=kb
goto bL
}
bM:if aj!=ez{goto bN
}
aM=cy
oN=cx
bO:kd=bF-aj
if aM==0{goto bP
}
if aM<0{cz=cx
goto H
}
oO=cx
oP=aM
bQ:oQ=1
oR=oO+oQ
oS=oP<<(uint(oQ)%64)
if 0<=oS{oO=oR
oP=oS
goto bQ
}
cz=oR
H:if kd< -348{P=float64(0)
goto f
}
oT=cz&4294967295
gb=oN<<(uint(oT)%64)
gc=aM<<(uint(oT)%64)
ke=base.I32_wrap_i64(cz)
kf=8
eB=G+kf
kg=0
*_i32(a,uint32(eB)+12)=kg
qY=base.I32_div_s(kd+348,kf)
eC=qY<<4
qZ=int32(*_i16(a,uint32(eC)+uint32(_consts[1])))
*_i32(a,uint32(eB)+8)=qZ
ri= *_i64(a,uint32(eC)+uint32(_consts[2]))
*_i64(a,uint32(eB))=ri
q0=int32(*_i16(a,uint32(eC)+uint32(_consts[3])))
*_i32(a,uint32(G+28))=q0
oU= *_i64(a,uint32(G)+8)
kh= *_i32(a,uint32(G)+28)
ki=bF-kh
if aj==ki{goto bR
}
kj=ki-aj
if uint32(kj)<=7{goto bS
}
kl=kg
gd=0
bT:if 18-j7<kj{goto bU
}
oV=gb
bV:ge=32
oW=gd*(gc&4294967295)
oX=2147483648
gf=gd*int64(uint64(gc)>>(uint(ge)%64))+int64(uint64(oW)>>(uint(ge)%64))+int64(uint64(oW&oX+oX)>>(uint(ge)%64))
gg=oV
km=kl-ke- -64
bW:q2= *_i32(a,uint32(G)+16)
if gg==0{goto bX
}
oY=9
bY:as=32
oZ=int64(uint64(gf)>>(uint(as)%64))
cA=4294967295
o0=oU&cA
o1=oZ*o0
o2=int64(uint64(oU)>>(uint(as)%64))
o3=gf&cA
o4=o3*o2
cB=int64(uint64(o1)>>(uint(as)%64))+oZ*o2+int64(uint64(o4)>>(uint(as)%64))+int64(uint64(o1&cA+int64(uint64(o3*o0)>>(uint(as)%64))+o4&cA+2147483648)>>(uint(as)%64))
if cB==0{goto bZ
}
gh=0
if cB<gh{cC=gh
goto I
}
o5=gh
o6=cB
b0:o7=1
o8=o5+o7
o9=o6<<(uint(o7)%64)
if 0<=o9{o5=o8
o6=o9
goto b0
}
cC=o8
I:pa=cC&4294967295
pb=(oY+gg)<<(uint(pa)%64)
pc=cB<<(uint(pa)%64)
eD=km+q2-base.I32_wrap_i64(cC)
kn=eD+1202
if uint32(kn)<=uint32(eD+128){goto b1
}
ko=0
b2:eE=eD- -64
if-1086<eE{goto b3
}
bG=ko
b4:if 3<uint32(bG){goto b5
}
kp=4-bG
pd=base.I64_extend_i32_u(kp)
kq=kp+eE
gi=int64(uint64(pc)>>(uint(pd)%64))
pe=pb>>(uint(pd)%64)+9
bH=60
b6:kr=bH+kq
pf=base.I64_extend_i32_u(bH)
pg= -1
gj=int64(uint64(gi)>>(uint(pf)%64))+base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bH-1))%64)+pe)<=uint64(gi&(pg<<(uint(pf)%64)^pg)<<3)))
if 9007199254740992<=uint64(gj){goto b7
}
cD=gj
ak=kr
b8:if 971<ak{P=math.Float64frombits(uint64(0x7ff0000000000000))
goto f
}
if ak< -1074{P=float64(0)
goto f
}
pi=cD&4503599627370496
if ak== -1074{goto J
}
if pi!=0{goto J
}
gl=cD
eF=ak
b9:eG=eF-1
gm=gl<<1
pj=gl&2251799813685248
ku=base.B2i32(pj==0)
if eF< -1072{bI=eG
gn=gm
eH=ku
goto K
}
if pj==0{gl=gm
eF=eG
goto b9
}
bI=eG
gn=gm
eH=ku
K:pk=base.I64_extend_i32_u(bI+1075)<<52
if eH&1!=0{goto ca
}
pl=pk
cb:if bI== -1074{goto cc
}
pm=pk
cd:P=base.F64_reinterpret_i64(gn&4503599627370495|pm)
f:m.G0=G+32
*_i32(a,uint32(l1)+56)=11
*_f64(a,uint32(l1)+16)=P
kv=255
*_u8(a,uint32(l1)+24)=uint8(base.B2i32(w&kv==46))
if qS==cV&kv{goto ce
}
bJ=Y-2
cf:kw=Fn3881(m,l0,cE,bJ,l3)
a=m.M
q3=m.ExcPending
if q3!=0{goto n
}
*_i32(a,uint32(l1)+32)=bJ
*_i32(a,uint32(l1)+36)=kw-bJ
i=kw
goto c
cg: *_i32(a,uint32(l0)+52)=2
i=0
goto c
ch: *_i32(a,uint32(l0)+52)=2
i=0
goto c
a3:jD=j-n
cq=0
qH=m.G0
F=qH-32
m.G0=F
jE=b+n
if n==0{bx=b
t=b
goto L
}
aD=b
ci:qI=int32(*_u8(a,uint32(aD)))
if qI!=48{bx=aD
t=aD
goto L
}
eh=aD+1
if uint32(eh)<uint32(jE){aD=eh
goto ci
}
bx=eh
t=b
L:ei=jE-bx
jF=t+ei-1
if ei<2{ek=jF
goto M
}
by=jF
cj:qJ=int32(*_u8(a,uint32(by)))
if qJ!=48{ek=by
goto M
}
ej=by-1
if uint32(t)<uint32(ej){by=ej
goto cj
}
ek=ej
M:jG=ek-t
el=jG+1
if el==0{O=float64(0)
goto g
}
bz=jD+ei
if 309<bz{O=math.Float64frombits(uint64(0x7ff0000000000000))
goto g
}
if bz< -323{O=float64(0)
goto g
}
jH=2
ob=cq
em=0
jI=(n+jD+b)<<(uint(jH)%32)-bx<<(uint(jH)%32)-4
ck:jJ=em+t
qK=int32(*_u8(a,uint32(jJ)))
cr=ob*10+base.I64_extend_i32_u(qK-48)&255
jK=jI-4
jL=1
ah=em+jL
if uint32(t+el)<=uint32(jJ+jL){goto cl
}
if uint64(cr)<1844674407370955161{ob=cr
em=ah
jI=jK
goto ck
}
cl:if ah!=el{goto cm
}
aL=cr
oc=cq
cn:jM=bz-ah
if aL==0{goto co
}
if aL<0{cs=cq
goto N
}
od=cq
oe=aL
cp:of=1
og=od+of
oh=oe<<(uint(of)%64)
if 0<=oh{od=og
oe=oh
goto cp
}
cs=og
N:if jM< -348{O=float64(0)
goto g
}
oi=cs&4294967295
fY=oc<<(uint(oi)%64)
fZ=aL<<(uint(oi)%64)
jN=base.I32_wrap_i64(cs)
jO=8
en=F+jO
jP=0
*_i32(a,uint32(en)+12)=jP
qM=base.I32_div_s(jM+348,jO)
eo=qM<<4
qN=int32(*_i16(a,uint32(eo)+uint32(_consts[1])))
*_i32(a,uint32(en)+8)=qN
rg= *_i64(a,uint32(eo)+uint32(_consts[2]))
*_i64(a,uint32(en))=rg
qO=int32(*_i16(a,uint32(eo)+uint32(_consts[3])))
*_i32(a,uint32(F+28))=qO
oj= *_i64(a,uint32(F)+8)
jQ= *_i32(a,uint32(F)+28)
jR=bz-jQ
if ah==jR{goto cq
}
jS=jR-ah
if uint32(jS)<=7{goto cr
}
jU=jP
f0=0
cs:if 18-jG<jS{goto ct
}
ok=fY
cu:f1=32
ol=f0*(fZ&4294967295)
om=2147483648
f2=f0*int64(uint64(fZ)>>(uint(f1)%64))+int64(uint64(ol)>>(uint(f1)%64))+int64(uint64(ol&om+om)>>(uint(f1)%64))
f3=ok
jV=jU-jN- -64
cv:qQ= *_i32(a,uint32(F)+16)
if f3==0{goto cw
}
on=9
cx:ar=32
oo=int64(uint64(f2)>>(uint(ar)%64))
ct=4294967295
op=oj&ct
oq=oo*op
or=int64(uint64(oj)>>(uint(ar)%64))
os=f2&ct
ot=os*or
cu=int64(uint64(oq)>>(uint(ar)%64))+oo*or+int64(uint64(ot)>>(uint(ar)%64))+int64(uint64(oq&ct+int64(uint64(os*op)>>(uint(ar)%64))+ot&ct+2147483648)>>(uint(ar)%64))
if cu==0{goto cy
}
f4=0
if cu<f4{cv=f4
goto O
}
ou=f4
ov=cu
cz:ow=1
ox=ou+ow
oy=ov<<(uint(ow)%64)
if 0<=oy{ou=ox
ov=oy
goto cz
}
cv=ox
O:oz=cv&4294967295
oA=(on+f3)<<(uint(oz)%64)
oB=cu<<(uint(oz)%64)
ep=jV+qQ-base.I32_wrap_i64(cv)
jW=ep+1202
if uint32(jW)<=uint32(ep+128){goto cA
}
jX=0
cB:eq=ep- -64
if-1086<eq{goto cC
}
bA=jX
cD:if 3<uint32(bA){goto cE
}
jY=4-bA
oC=base.I64_extend_i32_u(jY)
jZ=jY+eq
f5=int64(uint64(oB)>>(uint(oC)%64))
oD=oA>>(uint(oC)%64)+9
bB=60
cF:j0=bB+jZ
oE=base.I64_extend_i32_u(bB)
oF= -1
f6=int64(uint64(f5)>>(uint(oE)%64))+base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bB-1))%64)+oD)<=uint64(f5&(oF<<(uint(oE)%64)^oF)<<3)))
if 9007199254740992<=uint64(f6){goto cG
}
cw=f6
ai=j0
cH:if 971<ai{O=math.Float64frombits(uint64(0x7ff0000000000000))
goto g
}
if ai< -1074{O=float64(0)
goto g
}
oH=cw&4503599627370496
if ai== -1074{goto P
}
if oH!=0{goto P
}
f8=cw
er=ai
cI:es=er-1
f9=f8<<1
oI=f8&2251799813685248
j3=base.B2i32(oI==0)
if er< -1072{bC=es
ga=f9
et=j3
goto Q
}
if oI==0{f8=f9
er=es
goto cI
}
bC=es
ga=f9
et=j3
Q:oJ=base.I64_extend_i32_u(bC+1075)<<52
if et&1!=0{goto cJ
}
oK=oJ
cK:if bC== -1074{goto cL
}
oL=oJ
cM:O=base.F64_reinterpret_i64(ga&4503599627370495|oL)
g:m.G0=F+32
qR=1
*_u8(a,uint32(l1)+24)=uint8(qR)
*_i32(a,uint32(l1)+56)=14
*_f64(a,uint32(l1)+16)=O
i=av
goto c
w:d3=0
cj=0
qw=m.G0
E=qw-32
m.G0=E
jd=b+j
if j==d3{br=b
s=b
goto R
}
aC=b
cN:qx=int32(*_u8(a,uint32(aC)))
if qx!=48{br=aC
s=aC
goto R
}
d4=aC+1
if uint32(d4)<uint32(jd){aC=d4
goto cN
}
br=d4
s=b
R:d5=jd-br
je=s+d5-1
if d5<2{d7=je
goto S
}
bs=je
cO:qy=int32(*_u8(a,uint32(bs)))
if qy!=48{d7=bs
goto S
}
d6=bs-1
if uint32(s)<uint32(d6){bs=d6
goto cO
}
d7=d6
S:jf=d7-s
d8=jf+1
if d8==0{N=float64(0)
goto h
}
bt=d3+d5
if 309<bt{N=math.Float64frombits(uint64(0x7ff0000000000000))
goto h
}
if bt< -323{N=float64(0)
goto h
}
jg=2
nA=cj
d9=0
jh=(j+d3+b)<<(uint(jg)%32)-br<<(uint(jg)%32)-4
cP:ji=d9+s
qz=int32(*_u8(a,uint32(ji)))
ck=nA*10+base.I64_extend_i32_u(qz-48)&255
jj=jh-4
jk=1
af=d9+jk
if uint32(s+d8)<=uint32(ji+jk){goto cQ
}
if uint64(ck)<1844674407370955161{nA=ck
d9=af
jh=jj
goto cP
}
cQ:if af!=d8{goto cR
}
aK=ck
nB=cj
cS:jl=bt-af
if aK==0{goto cT
}
if aK<0{cl=cj
goto T
}
nC=cj
nD=aK
cU:nE=1
nF=nC+nE
nG=nD<<(uint(nE)%64)
if 0<=nG{nC=nF
nD=nG
goto cU
}
cl=nF
T:if jl< -348{N=float64(0)
goto h
}
nH=cl&4294967295
fL=nB<<(uint(nH)%64)
fM=aK<<(uint(nH)%64)
jm=base.I32_wrap_i64(cl)
jn=8
ea=E+jn
jo=0
*_i32(a,uint32(ea)+12)=jo
qB=base.I32_div_s(jl+348,jn)
eb=qB<<4
qC=int32(*_i16(a,uint32(eb)+uint32(_consts[1])))
*_i32(a,uint32(ea)+8)=qC
re= *_i64(a,uint32(eb)+uint32(_consts[2]))
*_i64(a,uint32(ea))=re
qD=int32(*_i16(a,uint32(eb)+uint32(_consts[3])))
*_i32(a,uint32(E+28))=qD
nI= *_i64(a,uint32(E)+8)
jp= *_i32(a,uint32(E)+28)
jq=bt-jp
if af==jq{goto cV
}
jr=jq-af
if uint32(jr)<=7{goto cW
}
jt=jo
fN=0
cX:if 18-jf<jr{goto cY
}
nJ=fL
cZ:fO=32
nK=fN*(fM&4294967295)
nL=2147483648
fP=fN*int64(uint64(fM)>>(uint(fO)%64))+int64(uint64(nK)>>(uint(fO)%64))+int64(uint64(nK&nL+nL)>>(uint(fO)%64))
fQ=nJ
ju=jt-jm- -64
c0:qF= *_i32(a,uint32(E)+16)
if fQ==0{goto c1
}
nM=9
c2:aq=32
nN=int64(uint64(fP)>>(uint(aq)%64))
cm=4294967295
nO=nI&cm
nP=nN*nO
nQ=int64(uint64(nI)>>(uint(aq)%64))
nR=fP&cm
nS=nR*nQ
cn=int64(uint64(nP)>>(uint(aq)%64))+nN*nQ+int64(uint64(nS)>>(uint(aq)%64))+int64(uint64(nP&cm+int64(uint64(nR*nO)>>(uint(aq)%64))+nS&cm+2147483648)>>(uint(aq)%64))
if cn==0{goto c3
}
fR=0
if cn<fR{co=fR
goto U
}
nT=fR
nU=cn
c4:nV=1
nW=nT+nV
nX=nU<<(uint(nV)%64)
if 0<=nX{nT=nW
nU=nX
goto c4
}
co=nW
U:nY=co&4294967295
nZ=(nM+fQ)<<(uint(nY)%64)
n0=cn<<(uint(nY)%64)
ec=ju+qF-base.I32_wrap_i64(co)
jv=ec+1202
if uint32(jv)<=uint32(ec+128){goto c5
}
jw=0
c6:ed=ec- -64
if-1086<ed{goto c7
}
bu=jw
c8:if 3<uint32(bu){goto c9
}
jx=4-bu
n1=base.I64_extend_i32_u(jx)
jy=jx+ed
fS=int64(uint64(n0)>>(uint(n1)%64))
n2=nZ>>(uint(n1)%64)+9
bv=60
da:jz=bv+jy
n3=base.I64_extend_i32_u(bv)
n4= -1
fT=int64(uint64(fS)>>(uint(n3)%64))+base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bv-1))%64)+n2)<=uint64(fS&(n4<<(uint(n3)%64)^n4)<<3)))
if 9007199254740992<=uint64(fT){goto db
}
cp=fT
ag=jz
dc:if 971<ag{N=math.Float64frombits(uint64(0x7ff0000000000000))
goto h
}
if ag< -1074{N=float64(0)
goto h
}
n6=cp&4503599627370496
if ag== -1074{goto V
}
if n6!=0{goto V
}
fV=cp
ee=ag
dd:ef=ee-1
fW=fV<<1
n7=fV&2251799813685248
jC=base.B2i32(n7==0)
if ee< -1072{bw=ef
fX=fW
eg=jC
goto W
}
if n7==0{fV=fW
ee=ef
goto dd
}
bw=ef
fX=fW
eg=jC
W:n8=base.I64_extend_i32_u(bw+1075)<<52
if eg&1!=0{goto de
}
n9=n8
df:if bw== -1074{goto dg
}
oa=n8
dh:N=base.F64_reinterpret_i64(fX&4503599627370495|oa)
h:m.G0=E+32
qG=0
*_u8(a,uint32(l1)+24)=uint8(qG)
*_i32(a,uint32(l1)+56)=14
*_f64(a,uint32(l1)+16)=N
i=v
goto c
aZ:cV=w
S=gq
k=gp
e=v
goto a4
a1: *_u8(a,uint32(b+aT))=uint8(gT)
n=aT+1
goto a2
a5:cW=S-b
bR=0
pz=m.G0
y=pz-32
m.G0=y
gW=b+cW
if cW==0{aU=b
o=b
goto X
}
aw=b
di:pA=int32(*_u8(a,uint32(aw)))
if pA!=48{aU=aw
o=aw
goto X
}
cX=aw+1
if uint32(cX)<uint32(gW){aw=cX
goto di
}
aU=cX
o=b
X:cY=gW-aU
gX=o+cY-1
if cY<2{c0=gX
goto Y
}
aV=gX
dj:pB=int32(*_u8(a,uint32(aV)))
if pB!=48{c0=aV
goto Y
}
cZ=aV-1
if uint32(o)<uint32(cZ){aV=cZ
goto dj
}
c0=cZ
Y:gY=c0-o
c1=gY+1
if c1==0{I=float64(0)
goto i
}
aW=k+cY
if 309<aW{I=math.Float64frombits(uint64(0x7ff0000000000000))
goto i
}
if aW< -323{I=float64(0)
goto i
}
gZ=2
k8=bR
c2=0
g0=(cW+k+b)<<(uint(gZ)%32)-aU<<(uint(gZ)%32)-4
dk:g1=c2+o
pC=int32(*_u8(a,uint32(g1)))
bS=k8*10+base.I64_extend_i32_u(pC-48)&255
g2=g0-4
g3=1
T=c2+g3
if uint32(o+c1)<=uint32(g1+g3){goto dl
}
if uint64(bS)<1844674407370955161{k8=bS
c2=T
g0=g2
goto dk
}
dl:if T!=c1{goto dm
}
aG=bS
k9=bR
dn:g4=aW-T
if aG==0{goto do
}
if aG<0{bT=bR
goto Z
}
la=bR
lb=aG
dp:lc=1
ld=la+lc
le=lb<<(uint(lc)%64)
if 0<=le{la=ld
lb=le
goto dp
}
bT=ld
Z:if g4< -348{I=float64(0)
goto i
}
lf=bT&4294967295
eV=k9<<(uint(lf)%64)
eW=aG<<(uint(lf)%64)
g5=base.I32_wrap_i64(bT)
g6=8
c3=y+g6
g7=0
*_i32(a,uint32(c3)+12)=g7
pE=base.I32_div_s(g4+348,g6)
c4=pE<<4
pF=int32(*_i16(a,uint32(c4)+uint32(_consts[1])))
*_i32(a,uint32(c3)+8)=pF
q6= *_i64(a,uint32(c4)+uint32(_consts[2]))
*_i64(a,uint32(c3))=q6
pG=int32(*_i16(a,uint32(c4)+uint32(_consts[3])))
*_i32(a,uint32(y+28))=pG
lg= *_i64(a,uint32(y)+8)
g8= *_i32(a,uint32(y)+28)
g9=aW-g8
if T==g9{goto dq
}
ha=g9-T
if uint32(ha)<=7{goto dr
}
hc=g7
eX=0
ds:if 18-gY<ha{goto dt
}
lh=eV
du:eY=32
li=eX*(eW&4294967295)
lj=2147483648
eZ=eX*int64(uint64(eW)>>(uint(eY)%64))+int64(uint64(li)>>(uint(eY)%64))+int64(uint64(li&lj+lj)>>(uint(eY)%64))
e0=lh
hd=hc-g5- -64
dv:pI= *_i32(a,uint32(y)+16)
if e0==0{goto dw
}
lk=9
dx:am=32
ll=int64(uint64(eZ)>>(uint(am)%64))
bU=4294967295
lm=lg&bU
ln=ll*lm
lo=int64(uint64(lg)>>(uint(am)%64))
lp=eZ&bU
lq=lp*lo
bV=int64(uint64(ln)>>(uint(am)%64))+ll*lo+int64(uint64(lq)>>(uint(am)%64))+int64(uint64(ln&bU+int64(uint64(lp*lm)>>(uint(am)%64))+lq&bU+2147483648)>>(uint(am)%64))
if bV==0{goto dy
}
e1=0
if bV<e1{bW=e1
goto aa
}
lr=e1
ls=bV
dz:lt=1
lu=lr+lt
lv=ls<<(uint(lt)%64)
if 0<=lv{lr=lu
ls=lv
goto dz
}
bW=lu
aa:lw=bW&4294967295
lx=(lk+e0)<<(uint(lw)%64)
ly=bV<<(uint(lw)%64)
c5=hd+pI-base.I32_wrap_i64(bW)
he=c5+1202
if uint32(he)<=uint32(c5+128){goto dA
}
hf=0
dB:c6=c5- -64
if-1086<c6{goto dC
}
aX=hf
dD:if 3<uint32(aX){goto dE
}
hg=4-aX
lz=base.I64_extend_i32_u(hg)
hh=hg+c6
e2=int64(uint64(ly)>>(uint(lz)%64))
lA=lx>>(uint(lz)%64)+9
aY=60
dF:hi=aY+hh
lB=base.I64_extend_i32_u(aY)
lC= -1
e3=int64(uint64(e2)>>(uint(lB)%64))+base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(aY-1))%64)+lA)<=uint64(e2&(lC<<(uint(lB)%64)^lC)<<3)))
if 9007199254740992<=uint64(e3){goto dG
}
bX=e3
U=hi
dH:if 971<U{I=math.Float64frombits(uint64(0x7ff0000000000000))
goto i
}
if U< -1074{I=float64(0)
goto i
}
lE=bX&4503599627370496
if U== -1074{goto ab
}
if lE!=0{goto ab
}
e5=bX
c7=U
dI:c8=c7-1
e6=e5<<1
lF=e5&2251799813685248
hl=base.B2i32(lF==0)
if c7< -1072{aZ=c8
e7=e6
c9=hl
goto ac
}
if lF==0{e5=e6
c7=c8
goto dI
}
aZ=c8
e7=e6
c9=hl
ac:lG=base.I64_extend_i32_u(aZ+1075)<<52
if c9&1!=0{goto dJ
}
lH=lG
dK:if aZ== -1074{goto dL
}
lI=lG
dM:I=base.F64_reinterpret_i64(e7&4503599627370495|lI)
i:m.G0=y+32
*_u8(a,uint32(l1)+24)=uint8(base.B2i32(w&255==46))
*_i32(a,uint32(l1)+56)=14
*_f64(a,uint32(l1)+16)=I
pJ=m.G0
a0=pJ-16
m.G0=a0
*_i32(a,uint32(a0)+12)=e
if uint32(l3)<=uint32(e){goto dN
}
da=int32(*_u8(a,uint32(e)))
hm=base.I32_extend8_s(da)
if 0<=hm{goto dO
}
z=1
g=Fn3876(m,a0+12,l3)
a=m.M
if g==2097151{c=z
goto a
}
if uint32(g)<=12271{goto dP
}
if uint32(g)<12289{goto j
}
if uint32(g)<=64975{goto dQ
}
if uint32(g)<65008{goto j
}
if uint32(g)<65534{c=z
goto a
}
if uint32(g-65536)<1048576{c=z
goto a
}
j:hs=g-8204
if 53<=uint32(hs){goto dR
}
c=base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747))>>(uint(base.I64_extend_i32_u(hs))%64)))
a:m.G0=a0+16
if c&1!=0{goto dS
}
pN=int32(*_u8(a,uint32(e)))
if pN!=37{goto dT
}
*_i32(a,uint32(l1)+56)=15
i=e+1
goto c
dm:pD=int32(*_u8(a,uint32(T+o)))
aG=bS+base.I64_extend_i32_u(base.B2i32(52<uint32(pD)))
k9=4
goto dn
do:bT=64
goto Z
dq:eZ=eW
e0=eV
hd=0-g5
goto dv
dr:hb=g2-g8<<2
q7=int64(*_u32(a,uint32(hb)+uint32(_consts[4])))
pH= *_i32(a,uint32(hb)+uint32(_consts[5]))
hc=pH
eX=q7
goto ds
dt:lh=eV+4
goto du
dw:lk=8
goto dx
dy:bW=64
goto aa
dA:hf=he
goto dB
dC:aX=53
goto dD
dE:hh=c6
e2=ly
lA=lx
aY=64-aX
goto dF
dG:e4=e3
hj=hi
dU:hk=hj+1
lD=int64(uint64(e4)>>1)
if 18014398509481983<uint64(e4){e4=lD
hj=hk
goto dU
}
bX=lD
U=hk
goto dH
ab:aZ=U
e7=bX
c9=base.B2i32(lE==0)
goto ac
dJ:lH=0
goto dK
dL:lI=lH
goto dM
dN:c=0
goto a
dO:if da!=92{goto dV
}
db=1
hq=e+db
if uint32(l3)<=uint32(hq){c=db
goto a
}
hr=int32(*_u8(a,uint32(hq)))
if 14<=uint32(hr){c=db
goto a
}
c=int32(base.Ui32(int32(3071))>>(uint(hr)%32))
goto a
dV:if da!=45{ax=hm
goto o
}
hn=e+1
if uint32(l3)<=uint32(hn){goto dW
}
a1=int32(*_u8(a,uint32(hn)))
a2=base.I32_extend8_s(a1)
if a2<0{ax=a2
goto o
}
if a2==45{goto dX
}
V=1
pK=int32(*_u8(a,uint32(a1)+uint32(_consts[6])))
if pK==V{c=V
goto a
}
if a1==0{c=V
goto a
}
if a1!=92{ax=a2
goto o
}
ho=e+2
if uint32(l3)<=uint32(ho){c=V
goto a
}
hp=int32(*_u8(a,uint32(ho)))
if 13<uint32(hp){c=V
goto a
}
if int32(1)<<(uint(hp)%32)&13312==0{c=V
goto a
}
ax=92
o:pL=int32(*_u8(a,uint32(ax&255)+uint32(_consts[6])))
c=base.B2i32(ax==0)|base.B2i32(pL==1)
goto a
dW:c=0
goto a
dX:c=1
goto a
dP:if uint32(g)<=8191{goto dY
}
if uint32(g)<8304{goto j
}
if 4294964624<=uint32(g-11264){goto j
}
c=z
goto a
dY:if 894<uint32(g){c=z
goto a
}
if 645<=uint32(g-248){goto j
}
c=z
goto a
dQ:if 4294960896<=uint32(g-63744){goto j
}
c=z
goto a
dR:c=0
goto a
dS: *_i32(a,uint32(l1)+56)=11
ht=Fn3881(m,l0,cE,e,l3)
a=m.M
pM=m.ExcPending
if pM==0{*_i32(a,uint32(l1)+32)=e
*_i32(a,uint32(l1)+36)=ht-e
i=ht
goto c
}
n:return 0
dT:i=e
goto c
a6:hu=1
*_i32(a,uint32(l1)+36)=hu
hv= *_i32(a,uint32(l0)+40)
dc= *_i32(a,uint32(l0)+36)
if uint32(hv-dc)<=uint32(hu){goto dZ
}
hy=dc
d0:pP=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(hy))=uint8(pP)
pQ= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=pQ+1
de=S-b
bY=0
pR=m.G0
A=pR-32
m.G0=A
hz=b+de
if de==0{a5=b
p=b
goto ad
}
ay=b
d1:pS=int32(*_u8(a,uint32(ay)))
if pS!=48{a5=ay
p=ay
goto ad
}
df=ay+1
if uint32(df)<uint32(hz){ay=df
goto d1
}
a5=df
p=b
ad:dg=hz-a5
hA=p+dg-1
if dg<2{di=hA
goto ae
}
a6=hA
d2:pT=int32(*_u8(a,uint32(a6)))
if pT!=48{di=a6
goto ae
}
dh=a6-1
if uint32(p)<uint32(dh){a6=dh
goto d2
}
di=dh
ae:hB=di-p
dj=hB+1
if dj==0{J=float64(0)
goto k
}
a7=k+dg
if 309<a7{J=math.Float64frombits(uint64(0x7ff0000000000000))
goto k
}
if a7< -323{J=float64(0)
goto k
}
hC=2
lJ=bY
dk=0
hD=(de+k+b)<<(uint(hC)%32)-a5<<(uint(hC)%32)-4
d3:hE=dk+p
pU=int32(*_u8(a,uint32(hE)))
bZ=lJ*10+base.I64_extend_i32_u(pU-48)&255
hF=hD-4
hG=1
W=dk+hG
if uint32(p+dj)<=uint32(hE+hG){goto d4
}
if uint64(bZ)<1844674407370955161{lJ=bZ
dk=W
hD=hF
goto d3
}
d4:if W!=dj{goto d5
}
aH=bZ
lK=bY
d6:hH=a7-W
if aH==0{goto d7
}
if aH<0{b0=bY
goto af
}
lL=bY
lM=aH
d8:lN=1
lO=lL+lN
lP=lM<<(uint(lN)%64)
if 0<=lP{lL=lO
lM=lP
goto d8
}
b0=lO
af:if hH< -348{J=float64(0)
goto k
}
lQ=b0&4294967295
e8=lK<<(uint(lQ)%64)
e9=aH<<(uint(lQ)%64)
hI=base.I32_wrap_i64(b0)
hJ=8
dl=A+hJ
hK=0
*_i32(a,uint32(dl)+12)=hK
pW=base.I32_div_s(hH+348,hJ)
dm=pW<<4
pX=int32(*_i16(a,uint32(dm)+uint32(_consts[1])))
*_i32(a,uint32(dl)+8)=pX
q8= *_i64(a,uint32(dm)+uint32(_consts[2]))
*_i64(a,uint32(dl))=q8
pY=int32(*_i16(a,uint32(dm)+uint32(_consts[3])))
*_i32(a,uint32(A+28))=pY
lR= *_i64(a,uint32(A)+8)
hL= *_i32(a,uint32(A)+28)
hM=a7-hL
if W==hM{goto d9
}
hN=hM-W
if uint32(hN)<=7{goto ea
}
hP=hK
fa=0
eb:if 18-hB<hN{goto ec
}
lS=e8
ed:fb=32
lT=fa*(e9&4294967295)
lU=2147483648
fc=fa*int64(uint64(e9)>>(uint(fb)%64))+int64(uint64(lT)>>(uint(fb)%64))+int64(uint64(lT&lU+lU)>>(uint(fb)%64))
fd=lS
hQ=hP-hI- -64
ee:p0= *_i32(a,uint32(A)+16)
if fd==0{goto ef
}
lV=9
eg:an=32
lW=int64(uint64(fc)>>(uint(an)%64))
b1=4294967295
lX=lR&b1
lY=lW*lX
lZ=int64(uint64(lR)>>(uint(an)%64))
l4=fc&b1
l5=l4*lZ
b2=int64(uint64(lY)>>(uint(an)%64))+lW*lZ+int64(uint64(l5)>>(uint(an)%64))+int64(uint64(lY&b1+int64(uint64(l4*lX)>>(uint(an)%64))+l5&b1+2147483648)>>(uint(an)%64))
if b2==0{goto eh
}
fe=0
if b2<fe{b3=fe
goto ag
}
l6=fe
l7=b2
ei:l8=1
l9=l6+l8
ma=l7<<(uint(l8)%64)
if 0<=ma{l6=l9
l7=ma
goto ei
}
b3=l9
ag:mb=b3&4294967295
mc=(lV+fd)<<(uint(mb)%64)
md=b2<<(uint(mb)%64)
dn=hQ+p0-base.I32_wrap_i64(b3)
hR=dn+1202
if uint32(hR)<=uint32(dn+128){goto ej
}
hS=0
ek:do=dn- -64
if-1086<do{goto el
}
a8=hS
em:if 3<uint32(a8){goto en
}
hT=4-a8
me=base.I64_extend_i32_u(hT)
hU=hT+do
ff=int64(uint64(md)>>(uint(me)%64))
mf=mc>>(uint(me)%64)+9
a9=60
eo:hV=a9+hU
mg=base.I64_extend_i32_u(a9)
mh= -1
fg=int64(uint64(ff)>>(uint(mg)%64))+base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(a9-1))%64)+mf)<=uint64(ff&(mh<<(uint(mg)%64)^mh)<<3)))
if 9007199254740992<=uint64(fg){goto ep
}
b4=fg
X=hV
eq:if 971<X{J=math.Float64frombits(uint64(0x7ff0000000000000))
goto k
}
if X< -1074{J=float64(0)
goto k
}
mj=b4&4503599627370496
if X== -1074{goto ah
}
if mj!=0{goto ah
}
fi=b4
dp=X
er:dq=dp-1
fj=fi<<1
mk=fi&2251799813685248
hY=base.B2i32(mk==0)
if dp< -1072{ba=dq
fk=fj
dr=hY
goto ai
}
if mk==0{fi=fj
dp=dq
goto er
}
ba=dq
fk=fj
dr=hY
ai:ml=base.I64_extend_i32_u(ba+1075)<<52
if dr&1!=0{goto es
}
mm=ml
et:if ba== -1074{goto eu
}
mn=ml
ev:J=base.F64_reinterpret_i64(fk&4503599627370495|mn)
k:m.G0=A+32
*_i32(a,uint32(l1)+56)=11
*_f64(a,uint32(l1)+16)=J
*_u8(a,uint32(l1)+24)=uint8(base.B2i32(w&255==46))
ds= *_i32(a,uint32(l0)+36)
hZ= *_i32(a,uint32(l0)+40)
if uint32(hZ)<=uint32(ds){goto ew
}
h2=ds
ex:p2=0
*_u8(a,uint32(h2))=uint8(p2)
du= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+44)=du
p3= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=du
*_i32(a,uint32(l1)+48)=p3-du
i=a3
goto c
dZ:dd= *_i32(a,uint32(l0)+32)
hw=hv-dd+1025
a4=Fn4328(m,dd,hw)
a=m.M
pO=m.ExcPending
if pO!=0{goto n
}
if a4==0{goto ch
}
*_i32(a,uint32(l0)+32)=a4
*_i32(a,uint32(l0)+40)=a4+hw
hx=a4+(dc-dd)
*_i32(a,uint32(l0)+36)=hx
hy=hx
goto d0
d5:pV=int32(*_u8(a,uint32(W+p)))
aH=bZ+base.I64_extend_i32_u(base.B2i32(52<uint32(pV)))
lK=4
goto d6
d7:b0=64
goto af
d9:fc=e9
fd=e8
hQ=0-hI
goto ee
ea:hO=hF-hL<<2
q9=int64(*_u32(a,uint32(hO)+uint32(_consts[4])))
pZ= *_i32(a,uint32(hO)+uint32(_consts[5]))
hP=pZ
fa=q9
goto eb
ec:lS=e8+4
goto ed
ef:lV=8
goto eg
eh:b3=64
goto ag
ej:hS=hR
goto ek
el:a8=53
goto em
en:hU=do
ff=md
mf=mc
a9=64-a8
goto eo
ep:fh=fg
hW=hV
ey:hX=hW+1
mi=int64(uint64(fh)>>1)
if 18014398509481983<uint64(fh){fh=mi
hW=hX
goto ey
}
b4=mi
X=hX
goto eq
ah:ba=X
fk=b4
dr=base.B2i32(mj==0)
goto ai
es:mm=0
goto et
eu:mn=mm
goto ev
ew:dt= *_i32(a,uint32(l0)+32)
h0=hZ-dt+1024
bb=Fn4328(m,dt,h0)
a=m.M
p1=m.ExcPending
if p1!=0{goto n
}
if bb==0{goto cg
}
*_i32(a,uint32(l0)+32)=bb
*_i32(a,uint32(l0)+40)=bb+h0
h1=bb+(ds-dt)
*_i32(a,uint32(l0)+36)=h1
h2=h1
goto ex
x:Y=e+2
dv=h4
goto a8
a7:h4=1
goto x
a9:f=h7
Z=h6
ez:h8=int32(*_u8(a,uint32(f)))
if 10<=uint32((h8-48)&255){goto eA
}
if Z<214748364{goto eB
}
dN=Z
eC:iK=f+1
if uint32(iK)<uint32(l3){f=iK
Z=dN
goto ez
}
dO=dN
goto ba
eA:dw=S-b
if dv!=0{goto eD
}
h9=Z
eE:ia=h9+k
b5=0
p5=m.G0
B=p5-32
m.G0=B
ib=b+dw
if dw==0{bc=b
q=b
goto aj
}
az=b
eF:p6=int32(*_u8(a,uint32(az)))
if p6!=48{bc=az
q=az
goto aj
}
dx=az+1
if uint32(dx)<uint32(ib){az=dx
goto eF
}
bc=dx
q=b
aj:dy=ib-bc
ic=q+dy-1
if dy<2{dA=ic
goto ak
}
bd=ic
eG:p7=int32(*_u8(a,uint32(bd)))
if p7!=48{dA=bd
goto ak
}
dz=bd-1
if uint32(q)<uint32(dz){bd=dz
goto eG
}
dA=dz
ak:id=dA-q
dB=id+1
if dB==0{K=float64(0)
goto l
}
be=ia+dy
if 309<be{K=math.Float64frombits(uint64(0x7ff0000000000000))
goto l
}
if be< -323{K=float64(0)
goto l
}
ie=2
mo=b5
dC=0
ig=(dw+ia+b)<<(uint(ie)%32)-bc<<(uint(ie)%32)-4
eH:ih=dC+q
p8=int32(*_u8(a,uint32(ih)))
b6=mo*10+base.I64_extend_i32_u(p8-48)&255
ii=ig-4
ij=1
aa=dC+ij
if uint32(q+dB)<=uint32(ih+ij){goto eI
}
if uint64(b6)<1844674407370955161{mo=b6
dC=aa
ig=ii
goto eH
}
eI:if aa!=dB{goto eJ
}
aI=b6
mp=b5
eK:ik=be-aa
if aI==0{goto eL
}
if aI<0{b7=b5
goto al
}
mq=b5
mr=aI
eM:ms=1
mt=mq+ms
mu=mr<<(uint(ms)%64)
if 0<=mu{mq=mt
mr=mu
goto eM
}
b7=mt
al:if ik< -348{K=float64(0)
goto l
}
mv=b7&4294967295
fl=mp<<(uint(mv)%64)
fm=aI<<(uint(mv)%64)
il=base.I32_wrap_i64(b7)
im=8
dD=B+im
in=0
*_i32(a,uint32(dD)+12)=in
qa=base.I32_div_s(ik+348,im)
dE=qa<<4
qb=int32(*_i16(a,uint32(dE)+uint32(_consts[1])))
*_i32(a,uint32(dD)+8)=qb
ra= *_i64(a,uint32(dE)+uint32(_consts[2]))
*_i64(a,uint32(dD))=ra
qc=int32(*_i16(a,uint32(dE)+uint32(_consts[3])))
*_i32(a,uint32(B+28))=qc
mw= *_i64(a,uint32(B)+8)
io= *_i32(a,uint32(B)+28)
ip=be-io
if aa==ip{goto eN
}
iq=ip-aa
if uint32(iq)<=7{goto eO
}
is=in
fn=0
eP:if 18-id<iq{goto eQ
}
mx=fl
eR:fo=32
my=fn*(fm&4294967295)
mz=2147483648
fp=fn*int64(uint64(fm)>>(uint(fo)%64))+int64(uint64(my)>>(uint(fo)%64))+int64(uint64(my&mz+mz)>>(uint(fo)%64))
fq=mx
it=is-il- -64
eS:qe= *_i32(a,uint32(B)+16)
if fq==0{goto eT
}
mA=9
eU:ao=32
mB=int64(uint64(fp)>>(uint(ao)%64))
b8=4294967295
mC=mw&b8
mD=mB*mC
mE=int64(uint64(mw)>>(uint(ao)%64))
mF=fp&b8
mG=mF*mE
b9=int64(uint64(mD)>>(uint(ao)%64))+mB*mE+int64(uint64(mG)>>(uint(ao)%64))+int64(uint64(mD&b8+int64(uint64(mF*mC)>>(uint(ao)%64))+mG&b8+2147483648)>>(uint(ao)%64))
if b9==0{goto eV
}
fr=0
if b9<fr{ca=fr
goto am
}
mH=fr
mI=b9
eW:mJ=1
mK=mH+mJ
mL=mI<<(uint(mJ)%64)
if 0<=mL{mH=mK
mI=mL
goto eW
}
ca=mK
am:mM=ca&4294967295
mN=(mA+fq)<<(uint(mM)%64)
mO=b9<<(uint(mM)%64)
dF=it+qe-base.I32_wrap_i64(ca)
iu=dF+1202
if uint32(iu)<=uint32(dF+128){goto eX
}
iv=0
eY:dG=dF- -64
if-1086<dG{goto eZ
}
bf=iv
e0:if 3<uint32(bf){goto e1
}
iw=4-bf
mP=base.I64_extend_i32_u(iw)
ix=iw+dG
fs=int64(uint64(mO)>>(uint(mP)%64))
mQ=mN>>(uint(mP)%64)+9
bg=60
e2:iy=bg+ix
mR=base.I64_extend_i32_u(bg)
mS= -1
ft=int64(uint64(fs)>>(uint(mR)%64))+base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(bg-1))%64)+mQ)<=uint64(fs&(mS<<(uint(mR)%64)^mS)<<3)))
if 9007199254740992<=uint64(ft){goto e3
}
cb=ft
ab=iy
e4:if 971<ab{K=math.Float64frombits(uint64(0x7ff0000000000000))
goto l
}
if ab< -1074{K=float64(0)
goto l
}
mU=cb&4503599627370496
if ab== -1074{goto an
}
if mU!=0{goto an
}
fv=cb
dH=ab
e5:dI=dH-1
fw=fv<<1
mV=fv&2251799813685248
iB=base.B2i32(mV==0)
if dH< -1072{bh=dI
fx=fw
dJ=iB
goto ao
}
if mV==0{fv=fw
dH=dI
goto e5
}
bh=dI
fx=fw
dJ=iB
ao:mW=base.I64_extend_i32_u(bh+1075)<<52
if dJ&1!=0{goto e6
}
mX=mW
e7:if bh== -1074{goto e8
}
mY=mW
e9:K=base.F64_reinterpret_i64(fx&4503599627370495|mY)
l:m.G0=B+32
qf=1
*_u8(a,uint32(l1)+24)=uint8(qf)
*_i32(a,uint32(l1)+56)=14
*_f64(a,uint32(l1)+16)=K
qg=m.G0
bi=qg-16
m.G0=bi
*_i32(a,uint32(bi)+12)=f
if uint32(l3)<=uint32(f){goto fa
}
dK=int32(*_u8(a,uint32(f)))
iC=base.I32_extend8_s(dK)
if 0<=iC{goto fb
}
C=1
h=Fn3876(m,bi+12,l3)
a=m.M
if h==2097151{d=C
goto b
}
if uint32(h)<=12271{goto fc
}
if uint32(h)<12289{goto m
}
if uint32(h)<=64975{goto fd
}
if uint32(h)<65008{goto m
}
if uint32(h)<65534{d=C
goto b
}
if uint32(h-65536)<1048576{d=C
goto b
}
m:iI=h-8204
if 53<=uint32(iI){goto fe
}
d=base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747))>>(uint(base.I64_extend_i32_u(iI))%64)))
b:m.G0=bi+16
if d&1!=0{goto ff
}
qk=int32(*_u8(a,uint32(f)))
if qk!=37{dM=f
goto ap
}
*_i32(a,uint32(l1)+56)=15
dM=f+1
ap:i=dM
goto c
eD:h9=0-Z
goto eE
eJ:p9=int32(*_u8(a,uint32(aa+q)))
aI=b6+base.I64_extend_i32_u(base.B2i32(52<uint32(p9)))
mp=4
goto eK
eL:b7=64
goto al
eN:fp=fm
fq=fl
it=0-il
goto eS
eO:ir=ii-io<<2
rb=int64(*_u32(a,uint32(ir)+uint32(_consts[4])))
qd= *_i32(a,uint32(ir)+uint32(_consts[5]))
is=qd
fn=rb
goto eP
eQ:mx=fl+4
goto eR
eT:mA=8
goto eU
eV:ca=64
goto am
eX:iv=iu
goto eY
eZ:bf=53
goto e0
e1:ix=dG
fs=mO
mQ=mN
bg=64-bf
goto e2
e3:fu=ft
iz=iy
fg:iA=iz+1
mT=int64(uint64(fu)>>1)
if 18014398509481983<uint64(fu){fu=mT
iz=iA
goto fg
}
cb=mT
ab=iA
goto e4
an:bh=ab
fx=cb
dJ=base.B2i32(mU==0)
goto ao
e6:mX=0
goto e7
e8:mY=mX
goto e9
fa:d=0
goto b
fb:if dK!=92{goto fh
}
dL=1
iG=f+dL
if uint32(l3)<=uint32(iG){d=dL
goto b
}
iH=int32(*_u8(a,uint32(iG)))
if 14<=uint32(iH){d=dL
goto b
}
d=int32(base.Ui32(int32(3071))>>(uint(iH)%32))
goto b
fh:if dK!=45{aA=iC
goto p
}
iD=f+1
if uint32(l3)<=uint32(iD){goto fi
}
bj=int32(*_u8(a,uint32(iD)))
bk=base.I32_extend8_s(bj)
if bk<0{aA=bk
goto p
}
if bk==45{goto fj
}
ac=1
qh=int32(*_u8(a,uint32(bj)+uint32(_consts[6])))
if qh==ac{d=ac
goto b
}
if bj==0{d=ac
goto b
}
if bj!=92{aA=bk
goto p
}
iE=f+2
if uint32(l3)<=uint32(iE){d=ac
goto b
}
iF=int32(*_u8(a,uint32(iE)))
if 13<uint32(iF){d=ac
goto b
}
if int32(1)<<(uint(iF)%32)&13312==0{d=ac
goto b
}
aA=92
p:qi=int32(*_u8(a,uint32(aA&255)+uint32(_consts[6])))
d=base.B2i32(aA==0)|base.B2i32(qi==1)
goto b
fi:d=0
goto b
fj:d=1
goto b
fc:if uint32(h)<=8191{goto fk
}
if uint32(h)<8304{goto m
}
if 4294964624<=uint32(h-11264){goto m
}
d=C
goto b
fk:if 894<uint32(h){d=C
goto b
}
if 645<=uint32(h-248){goto m
}
d=C
goto b
fd:if 4294960896<=uint32(h-63744){goto m
}
d=C
goto b
fe:d=0
goto b
ff: *_i32(a,uint32(l1)+56)=11
iJ=Fn3881(m,l0,l1+32,f,l3)
a=m.M
qj=m.ExcPending
if qj!=0{goto n
}
*_i32(a,uint32(l1)+32)=f
*_i32(a,uint32(l1)+36)=iJ-f
dM=iJ
goto ap
eB:dN=Z*10+h8-48
goto eC
bb:iL=0-dO
goto bc
bh:qp=int32(*_u8(a,uint32(ad+r)))
aJ=cd+base.I64_extend_i32_u(base.B2i32(52<uint32(qp)))
m0=4
goto bi
bj:ce=64
goto B
bl:fC=fz
fD=fy
i4=0-iW
goto bq
bm:i2=iT-iZ<<2
rd=int64(*_u32(a,uint32(i2)+uint32(_consts[4])))
qt= *_i32(a,uint32(i2)+uint32(_consts[5]))
i3=qt
fA=rd
goto bn
bo:m8=fy+4
goto bp
br:nb=8
goto bs
bt:ch=64
goto C
bv:i6=i5
goto bw
bx:bo=53
goto by
bz:i8=dZ
fF=np
nr=no
bp=64-bo
goto bA
bB:fH=fG
ja=i9
fl:jb=ja+1
nu=int64(uint64(fH)>>1)
if 18014398509481983<uint64(fH){fH=nu
ja=jb
goto fl
}
ci=nu
ae=jb
goto bC
D:bq=ae
fK=ci
d2=base.B2i32(nv==0)
goto E
bE:ny=0
goto bF
bG:nz=ny
goto bH
cR:qA=int32(*_u8(a,uint32(af+s)))
aK=ck+base.I64_extend_i32_u(base.B2i32(52<uint32(qA)))
nB=4
goto cS
cT:cl=64
goto T
cV:fP=fM
fQ=fL
ju=0-jm
goto c0
cW:js=jj-jp<<2
rf=int64(*_u32(a,uint32(js)+uint32(_consts[4])))
qE= *_i32(a,uint32(js)+uint32(_consts[5]))
jt=qE
fN=rf
goto cX
cY:nJ=fL+4
goto cZ
c1:nM=8
goto c2
c3:co=64
goto U
c5:jw=jv
goto c6
c7:bu=53
goto c8
c9:jy=ed
fS=n0
n2=nZ
bv=64-bu
goto da
db:fU=fT
jA=jz
fm:jB=jA+1
n5=int64(uint64(fU)>>1)
if 18014398509481983<uint64(fU){fU=n5
jA=jB
goto fm
}
cp=n5
ag=jB
goto dc
V:bw=ag
fX=cp
eg=base.B2i32(n6==0)
goto W
de:n9=0
goto df
dg:oa=n9
goto dh
cm:qL=int32(*_u8(a,uint32(ah+t)))
aL=cr+base.I64_extend_i32_u(base.B2i32(52<uint32(qL)))
oc=4
goto cn
co:cs=64
goto N
cq:f2=fZ
f3=fY
jV=0-jN
goto cv
cr:jT=jK-jQ<<2
rh=int64(*_u32(a,uint32(jT)+uint32(_consts[4])))
qP= *_i32(a,uint32(jT)+uint32(_consts[5]))
jU=qP
f0=rh
goto cs
ct:ok=fY+4
goto cu
cw:on=8
goto cx
cy:cv=64
goto O
cA:jX=jW
goto cB
cC:bA=53
goto cD
cE:jZ=eq
f5=oB
oD=oA
bB=64-bA
goto cF
cG:f7=f6
j1=j0
fn:j2=j1+1
oG=int64(uint64(f7)>>1)
if 18014398509481983<uint64(f7){f7=oG
j1=j2
goto fn
}
cw=oG
ai=j2
goto cH
P:bC=ai
ga=cw
et=base.B2i32(oH==0)
goto Q
cJ:oK=0
goto cK
cL:oL=oK
goto cM
bN:qX=int32(*_u8(a,uint32(aj+u)))
aM=cy+base.I64_extend_i32_u(base.B2i32(52<uint32(qX)))
oN=4
goto bO
bP:cz=64
goto H
bR:gf=gc
gg=gb
km=0-ke
goto bW
bS:kk=kb-kh<<2
rj=int64(*_u32(a,uint32(kk)+uint32(_consts[4])))
q1= *_i32(a,uint32(kk)+uint32(_consts[5]))
kl=q1
gd=rj
goto bT
bU:oV=gb+4
goto bV
bX:oY=8
goto bY
bZ:cC=64
goto I
b1:ko=kn
goto b2
b3:bG=53
goto b4
b5:kq=eE
gi=pc
pe=pb
bH=64-bG
goto b6
b7:gk=gj
ks=kr
fo:kt=ks+1
ph=int64(uint64(gk)>>1)
if 18014398509481983<uint64(gk){gk=ph
ks=kt
goto fo
}
cD=ph
ak=kt
goto b8
J:bI=ak
gn=cD
eH=base.B2i32(pi==0)
goto K
ca:pl=0
goto cb
cc:pm=pl
goto cd
ce:bJ=j4
goto cf
}
func Fn3951(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,k,v,al,l,w,am,x,y,z,A,an,ao,ap,aq,B int32
var C,ar,as,D,E,F,at,G,au,H,av,I,J,K,L,n int32
var b,c,f,N,O,aw,h,d,o,i,p,q,P,ax,Q,R int32
var S,ay,az,aA,T,aB,U,r,V,j,W,g,aC,X,Y,s int32
var Z,aD,aa,aE,ab,aF,ac,aG,ad,ae,af,ag,aH,aI,aJ,t int32
var ah,ai,aj,ak,aK,aL,aM,aN,u int32
_=aC
e=0
*_i32(a,uint32(l0)+36)=e
k= *_i32(a,uint32(l0)+40)
if k==e{goto b
}
v=1
al=int32(*_u8(a,uint32(l0)+33))
if al==v{goto h
}
aq= *_i32(a,uint32(l0)+28)
if aq!=0{goto i
}
as= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(as){goto j
}
E= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(l0)+8)
if uint32(E)<uint32(F){goto k
}
return 15
c:return u
d:n=L
b=I
c=J
f=K
N=k
e:if n==0{goto l
}
*_i32(a,uint32(l1))=f+1
j=int32(*_u8(a,uint32(f)))
W=j+ -64
g=base.I32_extend8_s(j)
if base.B2i32(62<uint32(W))&base.B2i32(94<=uint32((j+95)&255))==0{goto m
}
n:if 0<=g{goto o
}
p:ad= *_i32(a,uint32(l0)+16)
if ad==0{goto q
}
ae= *_i32(a,uint32(l0)+20)
if uint32(c)<uint32(ae+b){goto r
}
ag=ae<<2
if ag!=0{goto s
}
t:aI= *_i32(a,uint32(l0)+12)
aJ= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aI+aJ
a:n=0
goto e
k: *_i32(a,uint32(l0)+40)=0
av= *_i32(a,uint32(l1))
I=E
J=F
K=av
L=1
goto d
b:I=e
J=e
K=e
L=0
goto d
h:l=0
*_u8(a,uint32(l0)+33)=uint8(l)
*_i32(a,uint32(l0)+40)=l
w= *_i32(a,uint32(l0)+16)
if w==l{u=v
goto c
}
am= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(l0)+20)
y= *_i32(a,uint32(l0)+12)
if uint32(am)<uint32(x+y){goto u
}
A=x<<2
if A!=0{goto v
}
w:ao= *_i32(a,uint32(l0)+12)
ap= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ao+ap
goto b
u:z=1
*_u8(a,uint32(l0)+33)=uint8(z)
*_i32(a,uint32(l0)+40)=z
return 15
v:an= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,an+y<<2,w,A)
goto w
x:at= *_i32(a,uint32(l0)+4)
G=at+B<<2
*_i32(a,uint32(G))=k
au= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(G+4))=au
*_i32(a,uint32(l0)+12)=C
H=0
*_i32(a,uint32(l0)+28)=H
*_i32(a,uint32(l0)+40)=H
goto b
i:B= *_i32(a,uint32(l0)+12)
C=B+2
ar= *_i32(a,uint32(l0)+8)
if uint32(C)<=uint32(ar){goto x
}
return 15
j:D=14
*_i32(a,uint32(l0)+36)=D
u=D
goto c
l:O= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(O){goto y
}
aw= *_i32(a,uint32(l0)+12)
h=O
d=aw
z:o= *_i32(a,uint32(l0)+8)
if uint32(o)<=uint32(d){u=15
goto c
}
i=h+1
*_i32(a,uint32(l1))=i
p=int32(*_u8(a,uint32(h)))
q=base.I32_extend8_s(p)
if 0<=q{goto A
}
if uint32((q+1)&255)<=129{goto B
}
if uint32(l2)<=uint32(i){goto C
}
n=1
b=d
c=o
f=i
N=q
goto e
y:return 0
D:return 0
f:if uint32(r)<uint32(l2){h=r
d=V
goto z
}
goto D
A:P=d+1
*_i32(a,uint32(l0)+12)=P
ax= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ax+d<<2))=p
r=i
V=P
goto f
B:Q= *_i32(a,uint32(l0)+16)
if Q==0{goto E
}
R= *_i32(a,uint32(l0)+20)
if uint32(o)<uint32(R+d){goto F
}
S=R<<2
if S!=0{goto G
}
H:az= *_i32(a,uint32(l0)+12)
aA= *_i32(a,uint32(l0)+20)
T=az+aA
*_i32(a,uint32(l0)+12)=T
aB= *_i32(a,uint32(l1))
r=aB
V=T
goto f
E:return 1
F: *_i32(a,uint32(l1))=h
return 15
G:ay= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ay+d<<2,Q,S)
goto H
C:U=14
*_i32(a,uint32(l0)+36)=U
*_i32(a,uint32(l0)+40)=p
return U
g:t= *_i32(a,uint32(s<<2)+uint32(_consts[7]))
*_i32(a,uint32(l0)+24)=t
if t==2097151{goto I
}
*_i32(a,uint32(l0)+12)=b+1
aN= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aN+b<<2))=t
goto a
m:aC=base.B2i32(uint32(g)<127)
if uint32(g)<127{goto J
}
X= -20351
K:if uint32(g)<127{goto L
}
Y=j
M:s=N&255*157+X+Y
switch s-1133{case 0:goto N
case 1,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,32:goto g
case 2:goto O
case 31:goto P
case 33:goto Q
default:}
if s!=0{goto g
}
goto n
Q:ac=b+2
if uint32(c)<uint32(ac){goto R
}
*_i32(a,uint32(l0)+12)=ac
aG= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(aG+b<<2))=3350074491114
goto a
P:ab=b+2
if uint32(c)<uint32(ab){goto S
}
*_i32(a,uint32(l0)+12)=ab
aF= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(aF+b<<2))=3315714752746
goto a
O:aa=b+2
if uint32(c)<uint32(aa){goto T
}
*_i32(a,uint32(l0)+12)=aa
aE= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(aE+b<<2))=3350074491082
goto a
N:Z=b+2
if uint32(c)<uint32(Z){goto U
}
*_i32(a,uint32(l0)+12)=Z
aD= *_i32(a,uint32(l0)+4)
*_i64(a,uint32(aD+b<<2))=3315714752714
goto a
J:X= -20253
goto K
L:Y=W
goto M
U: *_i32(a,uint32(l0)+28)=772
*_i32(a,uint32(l0)+40)=202
return 15
T: *_i32(a,uint32(l0)+28)=780
*_i32(a,uint32(l0)+40)=202
return 15
S: *_i32(a,uint32(l0)+28)=772
*_i32(a,uint32(l0)+40)=234
return 15
R: *_i32(a,uint32(l0)+28)=780
*_i32(a,uint32(l0)+40)=234
return 15
o: *_i32(a,uint32(l1))=f
goto p
q:return 1
r:af=1
*_i32(a,uint32(l0)+40)=af
*_u8(a,uint32(l0)+33)=uint8(af)
return 15
s:aH= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aH+b<<2,ad,ag)
goto t
I:if 0<=g{goto V
}
W:ah= *_i32(a,uint32(l0)+16)
if ah==0{goto X
}
ai= *_i32(a,uint32(l0)+20)
if uint32(c)<uint32(ai+b){goto Y
}
ak=ai<<2
if ak!=0{goto Z
}
aa:aL= *_i32(a,uint32(l0)+12)
aM= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aL+aM
goto a
V: *_i32(a,uint32(l1))=f
goto W
X:return 1
Y:aj=1
*_i32(a,uint32(l0)+40)=aj
*_u8(a,uint32(l0)+33)=uint8(aj)
return 15
Z:aK= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aK+b<<2,ah,ak)
goto aa
}
func Fn4194(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var az,aA,aB,b,V,W,A,X,Y,i,B,Z,p,aC,aa,aD int32
var ab,C,aE,q,f,r,j,k,D,ac,s,aF,ad,aG,E,ae int32
var l,F,af,t,aH,ag,aI,G,ah,ai,u,aj,H,aJ,ak,al int32
var am,I,an,n,J,ao,v,aK,ap,aL,K,aq,g,aM,d,aN int32
var aO,ar,aP,aQ,aR,L,aS,aT,aU,as,aV,aW,N,aX,aY,e int32
var aZ,at,O,au,w,a0,x,a1,a2,a3,a4,y,P,a5,Q,R int32
var av,S,o,T,aw,z,a6,ax,a7,U,ay,c,a8 int32
var h int64
_=aJ
az=m.G0
aA=m.G4
if az-aA<65536{goto e
}
aB=m.G0
m.G0=aB-32
*_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
b=l1
g:V=int32(*_u8(a,uint32(b)))
switch V{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12:y=b
goto c
case 13:goto i
default:}
if V!=60{y=b
goto c
}
W= *_i32(a,uint32(l0)+72)
A= *_i32(a,uint32(l0)+68)
X=b+1
Y= *_i32(a,uint32(l0)+76)
i=X-Y
if uint32(W)<uint32(A+i){goto j
}
ab=Y
C=A
k:if i!=0{goto l
}
m: *_i32(a,uint32(l0)+68)=i+C
*_i32(a,uint32(l0))=3120
aE= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aE)+4)=b
c=X
a:a8=m.G0
m.G0=a8+32
return c
e:base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
r: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
s: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
f:Q=l1
R=l1
t:av= *_i32(a,uint32(l0)+72)
S= *_i32(a,uint32(l0)+68)
o=Q-R
if uint32(av)<uint32(S+o){goto u
}
U=S
ay=R
v:if o!=0{goto w
}
x: *_i32(a,uint32(l0)+68)=o+U
c=Q
goto a
y:a5= *_i32(a,uint32(l0)+76)
Q=P
R=a5
goto t
c:P=y+1
if P!=l2{b=P
goto g
}
goto y
h:am= *_i32(a,uint32(l0)+72)
I= *_i32(a,uint32(l0)+68)
an= *_i32(a,uint32(l0)+76)
n=b-an
if uint32(am)<uint32(I+n){goto z
}
K=I
aq=an
A:if n!=0{goto B
}
C:g=n+K
*_i32(a,uint32(l0)+68)=g
aM=int32(*_u8(a,uint32(l0)+128))
if aM==1{goto D
}
*_i32(a,uint32(l0)+76)=b+1
at= *_i32(a,uint32(l0)+72)
if uint32(at)<uint32(g+3){goto E
}
x=g
F:a1=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
*_u8(a,uint32(x)+2)=uint8(a1)
a2=int32(*(*uint16)(unsafe.Add(a,_consts[9])))
*_u16(a,uint32(x))=uint16(a2)
*_i32(a,uint32(l0)+68)=x+3
a3= *_i32(a,uint32(l0)+44)
Fn3912(m,a3,b,45)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
y=b
goto c
i:q= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l0)+68)
r= *_i32(a,uint32(l0)+76)
j=b+1
if uint32(l2)<=uint32(j){goto G
}
l=j-r
if uint32(q)<uint32(f+l){goto H
}
G=f
ah=r
I:if l!=0{goto J
}
K:ai=G+l
*_i32(a,uint32(l0)+68)=ai
u=10
*_u8(a,uint32(ai-1))=uint8(u)
aj=b+2
*_i32(a,uint32(l0)+76)=aj
H=int32(*_u8(a,uint32(b)+1))
aJ=base.B2i32(H==u)
if H==u{goto L
}
ak=j
M: *_i32(a,uint32(l0)+76)=ak
if H==u{goto N
}
al=b
O:y=al
goto c
j:B= *_i32(a,uint32(l0)+64)
Z=i+W-B+4096
p=Fn4328(m,B,Z)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
*_i32(a,uint32(l0)+64)=p
if p==0{goto s
}
*_i32(a,uint32(l0)+72)=p+Z
aa=p+(A-B)
*_i32(a,uint32(l0)+68)=aa
aD= *_i32(a,uint32(l0)+76)
ab=aD
C=aa
goto k
b:return 0
l:base.MemoryCopy(m,C,ab,i)
goto m
G:k=b-r
if uint32(q)<uint32(f+k){goto P
}
E=f
ae=r
Q:if k!=0{goto R
}
S: *_i32(a,uint32(l0)+4)=3119
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=k+E
c=j
goto a
P:D= *_i32(a,uint32(l0)+64)
ac=k+q-D+4096
s=Fn4328(m,D,ac)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
*_i32(a,uint32(l0)+64)=s
if s==0{goto r
}
*_i32(a,uint32(l0)+72)=s+ac
ad=s+(f-D)
*_i32(a,uint32(l0)+68)=ad
aG= *_i32(a,uint32(l0)+76)
E=ad
ae=aG
goto Q
R:base.MemoryCopy(m,E,ae,k)
goto S
H:F= *_i32(a,uint32(l0)+64)
af=l+q-F+4096
t=Fn4328(m,F,af)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto q
}
*_i32(a,uint32(l0)+72)=t+af
ag=t+(f-F)
*_i32(a,uint32(l0)+68)=ag
aI= *_i32(a,uint32(l0)+76)
G=ag
ah=aI
goto I
J:base.MemoryCopy(m,G,ah,l)
goto K
L:ak=aj
goto M
N:al=j
goto O
z:J= *_i32(a,uint32(l0)+64)
ao=n+am-J+4096
v=Fn4328(m,J,ao)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
*_i32(a,uint32(l0)+64)=v
if v==0{goto p
}
*_i32(a,uint32(l0)+72)=ao+v
ap=v+(I-J)
*_i32(a,uint32(l0)+68)=ap
aL= *_i32(a,uint32(l0)+76)
K=ap
aq=aL
goto A
B:base.MemoryCopy(m,K,aq,n)
goto C
D:d= *_i32(a,uint32(l0)+32)
aN= *_i32(a,uint32(d))
if aN!=0{goto T
}
U: *_i32(a,uint32(d)+40)=2
*_i32(a,uint32(d)+20)=g
ar= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(d)+16)=ar
if g==ar{e=d
goto d
}
aP=int32(*_u8(a,uint32(l0)+120))
if aP&16==0{goto V
}
L=d
W:aS=int32(*_u8(a,uint32(L)+44))
if aS&1!=0{goto X
}
as=L
Y:aV= *_i32(a,uint32(l0)+12)
aW= *_i32(a,uint32(l0)+8)
N=m.T0[aW].(func(*base.Module,int32,int32,int32)int32)(m,l0,as,aV)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
*_i32(a,uint32(l0)+32)=N
if N!=0{e=N
goto d
}
aY= *_i32(a,uint32(l0)+124)
if aY!=0{goto Z
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
T:aO= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(d)+4)=aO
goto U
d:h=0
*_i64(a,uint32(e)+40)=h
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
aZ= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=aZ
c=l2
goto a
V:Fn4163(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
aR= *_i32(a,uint32(l0)+32)
L=aR
goto W
X:Fn4164(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
aU= *_i32(a,uint32(l0)+32)
as=aU
goto Y
Z:c=l2
goto a
E:O= *_i32(a,uint32(l0)+64)
au=at-O+4099
w=Fn4328(m,O,au)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
*_i32(a,uint32(l0)+64)=w
if w==0{goto o
}
*_i32(a,uint32(l0)+72)=au+w
x=w+(g-O)
goto F
u:T= *_i32(a,uint32(l0)+64)
aw=o+av-T+4096
z=Fn4328(m,T,aw)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
*_i32(a,uint32(l0)+64)=z
if z==0{goto n
}
*_i32(a,uint32(l0)+72)=aw+z
ax=z+(S-T)
*_i32(a,uint32(l0)+68)=ax
a7= *_i32(a,uint32(l0)+76)
U=ax
ay=a7
goto v
w:base.MemoryCopy(m,U,ay,o)
goto x
}
func Fn4204(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var az,aA,aB,b,V,W,A,X,Y,i,B,Z,p,aC,aa,aD int32
var ab,C,aE,q,f,r,j,k,D,ac,s,aF,ad,aG,E,ae int32
var l,F,af,t,aH,ag,aI,G,ah,ai,u,aj,H,aJ,ak,al int32
var am,I,an,n,J,ao,v,aK,ap,aL,K,aq,g,aM,d,aN int32
var aO,ar,aP,aQ,aR,L,aS,aT,aU,as,aV,aW,N,aX,aY,e int32
var aZ,at,O,au,w,a0,x,a1,a2,a3,a4,y,P,a5,Q,R int32
var av,S,o,T,aw,z,a6,ax,a7,U,ay,c,a8 int32
var h int64
_=aJ
az=m.G0
aA=m.G4
if az-aA<65536{goto e
}
aB=m.G0
m.G0=aB-32
*_i32(a,uint32(l0)+76)=l1
if l1==l2{goto f
}
b=l1
g:V=int32(*_u8(a,uint32(b)))
switch V{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12:y=b
goto c
case 13:goto i
default:}
if V!=60{y=b
goto c
}
W= *_i32(a,uint32(l0)+72)
A= *_i32(a,uint32(l0)+68)
X=b+1
Y= *_i32(a,uint32(l0)+76)
i=X-Y
if uint32(W)<uint32(A+i){goto j
}
ab=Y
C=A
k:if i!=0{goto l
}
m: *_i32(a,uint32(l0)+68)=i+C
*_i32(a,uint32(l0))=3131
aE= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(aE)+4)=b
c=X
a:a8=m.G0
m.G0=a8+32
return c
e:base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
r: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
s: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
f:Q=l1
R=l1
t:av= *_i32(a,uint32(l0)+72)
S= *_i32(a,uint32(l0)+68)
o=Q-R
if uint32(av)<uint32(S+o){goto u
}
U=S
ay=R
v:if o!=0{goto w
}
x: *_i32(a,uint32(l0)+68)=o+U
c=Q
goto a
y:a5= *_i32(a,uint32(l0)+76)
Q=P
R=a5
goto t
c:P=y+1
if P!=l2{b=P
goto g
}
goto y
h:am= *_i32(a,uint32(l0)+72)
I= *_i32(a,uint32(l0)+68)
an= *_i32(a,uint32(l0)+76)
n=b-an
if uint32(am)<uint32(I+n){goto z
}
K=I
aq=an
A:if n!=0{goto B
}
C:g=n+K
*_i32(a,uint32(l0)+68)=g
aM=int32(*_u8(a,uint32(l0)+128))
if aM==1{goto D
}
*_i32(a,uint32(l0)+76)=b+1
at= *_i32(a,uint32(l0)+72)
if uint32(at)<uint32(g+3){goto E
}
x=g
F:a1=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
*_u8(a,uint32(x)+2)=uint8(a1)
a2=int32(*(*uint16)(unsafe.Add(a,_consts[9])))
*_u16(a,uint32(x))=uint16(a2)
*_i32(a,uint32(l0)+68)=x+3
a3= *_i32(a,uint32(l0)+44)
Fn3912(m,a3,b,45)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
y=b
goto c
i:q= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(l0)+68)
r= *_i32(a,uint32(l0)+76)
j=b+1
if uint32(l2)<=uint32(j){goto G
}
l=j-r
if uint32(q)<uint32(f+l){goto H
}
G=f
ah=r
I:if l!=0{goto J
}
K:ai=G+l
*_i32(a,uint32(l0)+68)=ai
u=10
*_u8(a,uint32(ai-1))=uint8(u)
aj=b+2
*_i32(a,uint32(l0)+76)=aj
H=int32(*_u8(a,uint32(b)+1))
aJ=base.B2i32(H==u)
if H==u{goto L
}
ak=j
M: *_i32(a,uint32(l0)+76)=ak
if H==u{goto N
}
al=b
O:y=al
goto c
j:B= *_i32(a,uint32(l0)+64)
Z=i+W-B+4096
p=Fn4328(m,B,Z)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
*_i32(a,uint32(l0)+64)=p
if p==0{goto s
}
*_i32(a,uint32(l0)+72)=p+Z
aa=p+(A-B)
*_i32(a,uint32(l0)+68)=aa
aD= *_i32(a,uint32(l0)+76)
ab=aD
C=aa
goto k
b:return 0
l:base.MemoryCopy(m,C,ab,i)
goto m
G:k=b-r
if uint32(q)<uint32(f+k){goto P
}
E=f
ae=r
Q:if k!=0{goto R
}
S: *_i32(a,uint32(l0)+4)=3130
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=k+E
c=j
goto a
P:D= *_i32(a,uint32(l0)+64)
ac=k+q-D+4096
s=Fn4328(m,D,ac)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
*_i32(a,uint32(l0)+64)=s
if s==0{goto r
}
*_i32(a,uint32(l0)+72)=s+ac
ad=s+(f-D)
*_i32(a,uint32(l0)+68)=ad
aG= *_i32(a,uint32(l0)+76)
E=ad
ae=aG
goto Q
R:base.MemoryCopy(m,E,ae,k)
goto S
H:F= *_i32(a,uint32(l0)+64)
af=l+q-F+4096
t=Fn4328(m,F,af)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
*_i32(a,uint32(l0)+64)=t
if t==0{goto q
}
*_i32(a,uint32(l0)+72)=t+af
ag=t+(f-F)
*_i32(a,uint32(l0)+68)=ag
aI= *_i32(a,uint32(l0)+76)
G=ag
ah=aI
goto I
J:base.MemoryCopy(m,G,ah,l)
goto K
L:ak=aj
goto M
N:al=j
goto O
z:J= *_i32(a,uint32(l0)+64)
ao=n+am-J+4096
v=Fn4328(m,J,ao)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
*_i32(a,uint32(l0)+64)=v
if v==0{goto p
}
*_i32(a,uint32(l0)+72)=ao+v
ap=v+(I-J)
*_i32(a,uint32(l0)+68)=ap
aL= *_i32(a,uint32(l0)+76)
K=ap
aq=aL
goto A
B:base.MemoryCopy(m,K,aq,n)
goto C
D:d= *_i32(a,uint32(l0)+32)
aN= *_i32(a,uint32(d))
if aN!=0{goto T
}
U: *_i32(a,uint32(d)+40)=2
*_i32(a,uint32(d)+20)=g
ar= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(d)+16)=ar
if g==ar{e=d
goto d
}
aP=int32(*_u8(a,uint32(l0)+120))
if aP&16==0{goto V
}
L=d
W:aS=int32(*_u8(a,uint32(L)+44))
if aS&1!=0{goto X
}
as=L
Y:aV= *_i32(a,uint32(l0)+12)
aW= *_i32(a,uint32(l0)+8)
N=m.T0[aW].(func(*base.Module,int32,int32,int32)int32)(m,l0,as,aV)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
*_i32(a,uint32(l0)+32)=N
if N!=0{e=N
goto d
}
aY= *_i32(a,uint32(l0)+124)
if aY!=0{goto Z
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
T:aO= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(d)+4)=aO
goto U
d:h=0
*_i64(a,uint32(e)+40)=h
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
aZ= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=aZ
c=l2
goto a
V:Fn4163(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
aR= *_i32(a,uint32(l0)+32)
L=aR
goto W
X:Fn4164(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
aU= *_i32(a,uint32(l0)+32)
as=aU
goto Y
Z:c=l2
goto a
E:O= *_i32(a,uint32(l0)+64)
au=at-O+4099
w=Fn4328(m,O,au)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
*_i32(a,uint32(l0)+64)=w
if w==0{goto o
}
*_i32(a,uint32(l0)+72)=au+w
x=w+(g-O)
goto F
u:T= *_i32(a,uint32(l0)+64)
aw=o+av-T+4096
z=Fn4328(m,T,aw)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
*_i32(a,uint32(l0)+64)=z
if z==0{goto n
}
*_i32(a,uint32(l0)+72)=aw+z
ax=z+(S-T)
*_i32(a,uint32(l0)+68)=ax
a7= *_i32(a,uint32(l0)+76)
U=ax
ay=a7
goto v
w:base.MemoryCopy(m,U,ay,o)
goto x
}
func Fn4551(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,a4,u,P,Q,R,S,T,U,v,a5,a6,V,W,w int32
var X,a7,Y,Z,aa,ab,ac,ad,x,a8,a9,ae,af,y,z,A int32
var c,d,j,b,ba,bb,bc,bd,be,bf,bg,i,ag,ah,l,bh int32
var q,r,ai,aj,ak,al,am,an,B,bi,bj,ao,ap,bk,aq,C int32
var ar,as,at,au,av,aw,D,bl,bm,ax,ay,E,az,bn,bo,F int32
var aA,aB,G,aC,aD,aE,aF,aG,aH,H,bp,bq,aI,aJ,I,aK int32
var br,bs,aL,J,aM,aN,aO,aP,aQ,aR,K,bt,bu,aS,aT,s int32
var L,aU,bv,o,p,aV,k,n,bw,aW,t,aX,aY,aZ,a0,N int32
var bx,by,a1,a2,O,a3,bz,e,f int32
g= *_i32(a,uint32(l2)+4)
h= *_i32(a,uint32(l2))
if l1!=0{goto g
}
k=h
n=g
h:if l3==0{e=k
f=n
goto a
}
bw=int32(*_u8(a,uint32(l2)+8))
if bw&1==0{e=k
f=n
goto a
}
if k==n{goto i
}
O=k
a3=n
j:bz=15
*_u8(a,uint32(O))=uint8(bz)
e=O+1
f=a3
a: *_i32(a,uint32(l2)+4)=f
*_i32(a,uint32(l2))=e
return
g:a4=int32(*_u8(a,uint32(l2)+8))
if a4&16==0{goto k
}
if uint32(l1)<=uint32(g-h){y=h
z=g
goto e
}
Y= *_i32(a,uint32(l2)+24)
Z=1
aa=g-Y-20
ab=int32(uint32(aa)>>(uint(Z)%32))
if uint32(l1)<uint32(ab){goto l
}
ac=l1
m:ad=ac+aa
x=Fn11479(m,Y,Z,ad,21)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
if x==0{e=h
f=g
goto a
}
a9= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=x
ae=20
af=x+ae
y=af+(h-a9)-ae
z=af+ad
e:A=l0
c=y
d=z
j=l1-1
n:b= *_i32(a,uint32(A))
if uint32(b)<=1105{goto o
}
if uint32(b+-8192)<=1645{goto p
}
if uint32(b-12032)<=1245{goto q
}
if uint32(b-19712)<=21148{goto r
}
if uint32(b-43776)<=11427{goto s
}
if uint32(b-63488)<=523{goto t
}
if 230<uint32(b-65280){i=0
goto c
}
bg=int32(*_u16(a,uint32(b<<1)+uint32(_consts[10])))
i=bg
c:ag=i&65535
if uint32(i&255)<161{goto u
}
ah=ag-32896
v:if uint32(ag)<41216{goto w
}
l=ah
x:if base.B2i32(uint32(l)<=32896)&base.B2i32(8352<uint32(l-128))==0{goto y
}
bk= *_i32(a,uint32(l2)+8)
aq=bk&1
if uint32(l)<=127{goto z
}
aB=d-c
if aq==0{goto A
}
J=j+2
if uint32(J)<=uint32(aB){s=c
L=d
goto f
}
aM= *_i32(a,uint32(l2)+24)
aN=1
aO=d-aM-20
aP=int32(uint32(aO)>>(uint(aN)%32))
if uint32(J)<uint32(aP){goto B
}
aQ=J
C:aR=aQ+aO
K=Fn11479(m,aM,aN,aR,21)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
if K==0{e=c
f=d
goto a
}
bu= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=K
aS=20
aT=K+aS
s=aT+(c-bu)-aS
L=aT+aR
f:aU=8
bv=l<<(uint(aU)%32)|int32(uint32(l&65280)>>(uint(aU)%32))
*_u16(a,uint32(s))=uint16(bv)
o=s+2
p=L
d:aV=j-1
if aV!= -1{A=A+4
c=o
d=p
j=aV
goto n
}
k=o
n=p
goto h
k:u=l1+4
if uint32(g-h)<uint32(u){goto D
}
w=h
X=g
E: *_i32(a,uint32(w))=1126769691
a7= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=a7|16
y=w+4
z=X
goto e
D:P= *_i32(a,uint32(l2)+24)
Q=1
R=g-P-20
S=int32(uint32(R)>>(uint(Q)%32))
if uint32(u)<uint32(S){goto F
}
T=u
G:U=T+R
v=Fn11479(m,P,Q,U,21)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
if v==0{e=h
f=g
goto a
}
a6= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=v
V=20
W=v+V
w=W+(h-a6)-V
X=W+U
goto E
F:T=S
goto G
b:return
l:ac=ab
goto m
o:ba=int32(*_u16(a,uint32(b<<1)+uint32(_consts[11])))
i=ba
goto c
p:bb=int32(*_u16(a,uint32(b<<1)+uint32(_consts[12])))
i=bb
goto c
q:bc=int32(*_u16(a,uint32(b<<1)+uint32(_consts[13])))
i=bc
goto c
r:bd=int32(*_u16(a,uint32(b<<1)+uint32(_consts[14])))
i=bd
goto c
s:be=int32(*_u16(a,uint32(b<<1)+uint32(_consts[15])))
i=be
goto c
t:bf=int32(*_u16(a,uint32(b<<1)+uint32(_consts[16])))
i=bf
goto c
u:ah=b
goto v
w:l=b
goto x
y: *_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3341,l2)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
q= *_i32(a,uint32(l2)+4)
r= *_i32(a,uint32(l2))
if uint32(j)<=uint32(q-r){o=r
p=q
goto d
}
ai= *_i32(a,uint32(l2)+24)
aj=1
ak=q-ai-20
al=int32(uint32(ak)>>(uint(aj)%32))
if uint32(j)<uint32(al){goto H
}
am=j
I:an=am+ak
B=Fn11479(m,ai,aj,an,21)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
if B==0{e=r
f=q
goto a
}
bj= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=B
ao=20
ap=B+ao
o=ap+(r-bj)-ao
p=ap+an
goto d
H:am=al
goto I
z:if aq!=0{goto J
}
F=c
aA=d
K: *_u8(a,uint32(F))=uint8(l)
o=F+1
p=aA
goto d
J:C=j+2
if uint32(d-c)<uint32(C){goto L
}
E=c
az=d
M:bn=15
*_u8(a,uint32(E))=uint8(bn)
bo= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=bo& -2
F=E+1
aA=az
goto K
L:ar= *_i32(a,uint32(l2)+24)
as=1
at=d-ar-20
au=int32(uint32(at)>>(uint(as)%32))
if uint32(C)<uint32(au){goto N
}
av=C
O:aw=av+at
D=Fn11479(m,ar,as,aw,21)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if D==0{e=c
f=d
goto a
}
bm= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=D
ax=20
ay=D+ax
E=ay+(c-bm)-ax
az=ay+aw
goto M
N:av=au
goto O
A:G=j+3
if uint32(aB)<uint32(G){goto P
}
I=c
aK=d
Q:br=14
*_u8(a,uint32(I))=uint8(br)
bs= *_i32(a,uint32(l2)+8)
aL=1
*_i32(a,uint32(l2)+8)=bs|aL
s=I+aL
L=aK
goto f
P:aC= *_i32(a,uint32(l2)+24)
aD=1
aE=d-aC-20
aF=int32(uint32(aE)>>(uint(aD)%32))
if uint32(G)<uint32(aF){goto R
}
aG=G
S:aH=aG+aE
H=Fn11479(m,aC,aD,aH,21)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
if H==0{e=c
f=d
goto a
}
bq= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=H
aI=20
aJ=H+aI
I=aJ+(c-bq)-aI
aK=aJ+aH
goto Q
R:aG=aF
goto S
B:aQ=aP
goto C
i:aW= *_i32(a,uint32(l2)+24)
t=1
aX=k-aW-20
aY=int32(uint32(aX)>>(uint(t)%32))
if uint32(aY)<=uint32(t){goto T
}
aZ=aY
U:a0=aZ+aX
N=Fn11479(m,aW,t,a0,21)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
if N==0{e=k
f=n
goto a
}
by= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=N
a1=20
a2=N+a1
O=a2+(k-by)-a1
a3=a2+a0
goto j
T:aZ=t
goto U
}
func Fn4855(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,aD,bD,aE,bE,K,bF,bG,aF,aG,bH,aH,aI,aJ,aK,bI int32
var L,N,O,P,aL,bJ,bK,aM,aN,aO,aP,aQ,Q,bL,b,R int32
var j,bM,S,T,U,aR,bN,bO,bP,aS,aT,g,V,l,n,d int32
var aU,W,aV,X,aW,Y,aX,Z,aa,ab,ac,aY,aZ,r,a0,x int32
var a1,a2,ad,h,bQ,ae,bR,bS,bT,bU,af,ag,ah,s,bV,bW int32
var ai,bX,bY,bZ,a3,b0,a4,b1,a5,a6,aj,ak,al,a7,v,b2 int32
var w,b3,y,a8,b4,a9,b5,ba,bb,b6,bc,b7,bd,be,b8,bf int32
var b9,bg,bh,q,bi,z,A,f,ca,c,cb,B,cc,cd,C,ce int32
var cf,D,cg,ch,bj,E,ci,cj,ck,cl,cm,cn,co,cp,bk,F int32
var cq,cr,cs,ct,cu,cv,cw,cx,bl,G,cy,cz,cA,cB,cC,cD int32
var cE,cF,bm,k,am,o,p,e,bn,an,bo,ao,bp,ap,bq,aq int32
var ar,as,at,br,bs,t,bt,H,bu,bv,au,i,cG,av,cH,cI int32
var cJ,cK,aw,ax,ay,u,cL,cM,az,cN,cO,cP,bw,cQ,bx,cR int32
var by,bz,aA,bA,bB,aB,bC,cS,aC,cT int32
var I int64
J=0
aD=1
bD= *_i32(a,uint32(l0)+28)
if bD!=aD{goto e
}
K=l0+48
bF=int32(*_u8(a,uint32(l0)+56))
if bF==6{goto f
}
aF=1
aG=Fn11520(m,K,aF)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if aG!=0{L=aG
goto c
}
aH=9
aI=K
aJ=aF
aK=4
g:Fn11503(m,aH,aJ,0,aK,aI)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
return
c:N= *_i32(a,uint32(l0)+16)
O=N-16
P= *_i32(a,uint32(O))
if P==0{goto h
}
if P==0{goto i
}
bK= *_i32(a,uint32(P)+104)
aM=bK
j:aN=L+20
aO= *_i32(a,uint32(L)+16)
aP= *_i32(a,uint32(O))
if aP==0{aA=38
goto k
}
aQ=aP+8
Q= *_i32(a,uint32(aQ)+20)
if Q!=0{goto l
}
m:bL=m.G0
b=bL-32
m.G0=b
R=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(488)))
j=Fn38022(m,R)
a=m.M
if j==0{goto b
}
bM=int32(*_u8(a,uint32(j-4)))
if bM&3==0{goto b
}
if R==0{goto b
}
base.MemoryFill(m,j,int32(0),R)
b:if j!=0{goto n
}
o:m.G0=b+32
*_i32(a,uint32(aQ)+20)=j
aA=0
k:bA=N-4
*_i32(a,uint32(bA))=0
*_i32(a,uint32(N-8))=aA
switch aA{case 0,15,21,22,24,32:goto p
default:}
bB= *_i32(a,uint32(O))
aB=0
if bB==aB{aC=aB
goto d
}
bC= *_i32(a,uint32(bB)+540)
if bC==0{aC=aB
goto d
}
cS= *_i32(a,uint32(bC)+24)
aC=cS
d: *_i32(a,uint32(bA))=aC
*_i32(a,uint32(l1)+8)=2
return
e:aE=1
Fn11502(m,aE,aE)
a=m.M
bE=m.ExcPending
if bE==0{aH=aD
aI=J
aJ=J
aK=0
goto g
}
a:return
f:bG= *_i32(a,uint32(K))
L=bG
goto c
h:aL=0
Fn13876(m,aL,9058008,aL)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
return
i:aM=0
goto j
l:if Q!=0{goto q
}
r:goto m
q:Fn38023(m,Q)
a=m.M
goto r
n:I=0
*_i64(a,uint32(b)+24)=I
*_i64(a,uint32(b)+16)=I
*_i64(a,uint32(b)+8)=I
*_i64(a,uint32(b))=I
if aO!=0{goto s
}
t:g=j+248
V= *_i32(a,uint32(b))
l=16
n= -16711936
d=8
aU=int32(uint32((V^base.I32_rotr(V,l))&n)>>(uint(d)%32))^base.I32_rotr(V,d)
*_i32(a,uint32(g))=aU
W= *_i32(a,uint32(b)+4)
aV=int32(uint32((W^base.I32_rotr(W,l))&n)>>(uint(d)%32))^base.I32_rotr(W,d)
*_i32(a,uint32(g)+4)=aV
X= *_i32(a,uint32(b)+8)
aW=int32(uint32((X^base.I32_rotr(X,l))&n)>>(uint(d)%32))^base.I32_rotr(X,d)
*_i32(a,uint32(g)+8)=aW
Y= *_i32(a,uint32(b)+12)
aX=int32(uint32((Y^base.I32_rotr(Y,l))&n)>>(uint(d)%32))^base.I32_rotr(Y,d)
*_i32(a,uint32(g)+12)=aX
Z= *_i32(a,uint32(b)+16)
*_i32(a,uint32(g)+16)=int32(uint32((Z^base.I32_rotr(Z,l))&n)>>(uint(d)%32))^base.I32_rotr(Z,d)
aa= *_i32(a,uint32(b)+20)
*_i32(a,uint32(g)+20)=int32(uint32((aa^base.I32_rotr(aa,l))&n)>>(uint(d)%32))^base.I32_rotr(aa,d)
ab= *_i32(a,uint32(b)+24)
*_i32(a,uint32(g)+24)=int32(uint32((ab^base.I32_rotr(ab,l))&n)>>(uint(d)%32))^base.I32_rotr(ab,d)
ac= *_i32(a,uint32(b)+28)
aY=int32(uint32((ac^base.I32_rotr(ac,l))&n)>>(uint(d)%32))^base.I32_rotr(ac,d)
*_i32(a,uint32(g)+28)=aY
aZ=aX
r=aY
a0=aU
x= -192
a1=aV
a2=aW
ad=26616800
u:h=g+x
bQ= *_i32(a,uint32(ad))
ae=1020
bR=int32(*_u8(a,uint32(int32(uint32(r)>>22)&ae)+uint32(_consts[17])))
bS=int32(*_u8(a,uint32(int32(uint32(r)>>14)&ae)+uint32(_consts[18])))
bT=int32(*_u8(a,uint32(int32(uint32(r)>>6)&ae)+uint32(_consts[19])))
bU=int32(*_u8(a,uint32(r&255<<2)+uint32(_consts[20])))
af=bQ^(bR^(bS<<24^a0^bT<<16^bU<<8))
*_i32(a,uint32(h+224))=af
ag=af^a1
*_i32(a,uint32(h+228))=ag
ah=ag^a2
*_i32(a,uint32(h+232))=ah
s=aZ^ah
*_i32(a,uint32(h+236))=s
if x==0{goto v
}
bV=int32(*_u8(a,uint32(s&255<<2)+uint32(_consts[17])))
bW= *_i32(a,uint32(h+208))
ai=1020
bX=int32(*_u8(a,uint32(int32(uint32(s)>>22)&ai)+uint32(_consts[18])))
bY=int32(*_u8(a,uint32(int32(uint32(s)>>14)&ai)+uint32(_consts[19])))
bZ=int32(*_u8(a,uint32(int32(uint32(s)>>6)&ai)+uint32(_consts[20])))
a3=bV^(bW^bX<<24^bY<<16^bZ<<8)
*_i32(a,uint32(h+240))=a3
b0= *_i32(a,uint32(h+212))
a4=b0^a3
*_i32(a,uint32(h+244))=a4
b1= *_i32(a,uint32(h+216))
a5=b1^a4
*_i32(a,uint32(h+248))=a5
a6=r^a5
*_i32(a,uint32(h+252))=a6
aZ=s
r=a6
a0=af
x=x+32
a1=ag
a2=ah
ad=ad+4
goto u
s:S=0
T=aN
w:if S!=32{goto x
}
U=0
y:aR=b+U
bN=int32(*_u8(a,uint32(aR)))
bO=int32(*_u8(a,uint32(T)))
bP=bN^bO
*_u8(a,uint32(aR))=uint8(bP)
aS=1
aT=T+aS
if uint32(aT)<uint32(aO+aN){S=U+aS
T=aT
goto w
}
goto t
x:U=S
goto y
z: *_i32(a,uint32(j)+244)=14
k=j+4
am= *_i32(a,uint32(b))
o=16
p= -16711936
e=8
bn=int32(uint32((am^base.I32_rotr(am,o))&p)>>(uint(e)%32))^base.I32_rotr(am,e)
*_i32(a,uint32(k))=bn
an= *_i32(a,uint32(b)+4)
bo=int32(uint32((an^base.I32_rotr(an,o))&p)>>(uint(e)%32))^base.I32_rotr(an,e)
*_i32(a,uint32(k)+4)=bo
ao= *_i32(a,uint32(b)+8)
bp=int32(uint32((ao^base.I32_rotr(ao,o))&p)>>(uint(e)%32))^base.I32_rotr(ao,e)
*_i32(a,uint32(k)+8)=bp
ap= *_i32(a,uint32(b)+12)
bq=int32(uint32((ap^base.I32_rotr(ap,o))&p)>>(uint(e)%32))^base.I32_rotr(ap,e)
*_i32(a,uint32(k)+12)=bq
aq= *_i32(a,uint32(b)+16)
*_i32(a,uint32(k)+16)=int32(uint32((aq^base.I32_rotr(aq,o))&p)>>(uint(e)%32))^base.I32_rotr(aq,e)
ar= *_i32(a,uint32(b)+20)
*_i32(a,uint32(k)+20)=int32(uint32((ar^base.I32_rotr(ar,o))&p)>>(uint(e)%32))^base.I32_rotr(ar,e)
as= *_i32(a,uint32(b)+24)
*_i32(a,uint32(k)+24)=int32(uint32((as^base.I32_rotr(as,o))&p)>>(uint(e)%32))^base.I32_rotr(as,e)
at= *_i32(a,uint32(b)+28)
br=int32(uint32((at^base.I32_rotr(at,o))&p)>>(uint(e)%32))^base.I32_rotr(at,e)
*_i32(a,uint32(k)+28)=br
bs=bq
t=br
bt=bn
H= -192
bu=bo
bv=bp
au=26616800
A:i=k+H
cG= *_i32(a,uint32(au))
av=1020
cH=int32(*_u8(a,uint32(int32(uint32(t)>>22)&av)+uint32(_consts[17])))
cI=int32(*_u8(a,uint32(int32(uint32(t)>>14)&av)+uint32(_consts[18])))
cJ=int32(*_u8(a,uint32(int32(uint32(t)>>6)&av)+uint32(_consts[19])))
cK=int32(*_u8(a,uint32(t&255<<2)+uint32(_consts[20])))
aw=cG^(cH^(cI<<24^bt^cJ<<16^cK<<8))
*_i32(a,uint32(i+224))=aw
ax=aw^bu
*_i32(a,uint32(i+228))=ax
ay=ax^bv
*_i32(a,uint32(i+232))=ay
u=bs^ay
*_i32(a,uint32(i+236))=u
if H==0{goto B
}
cL=int32(*_u8(a,uint32(u&255<<2)+uint32(_consts[17])))
cM= *_i32(a,uint32(i+208))
az=1020
cN=int32(*_u8(a,uint32(int32(uint32(u)>>22)&az)+uint32(_consts[18])))
cO=int32(*_u8(a,uint32(int32(uint32(u)>>14)&az)+uint32(_consts[19])))
cP=int32(*_u8(a,uint32(int32(uint32(u)>>6)&az)+uint32(_consts[20])))
bw=cL^(cM^cN<<24^cO<<16^cP<<8)
*_i32(a,uint32(i+240))=bw
cQ= *_i32(a,uint32(i+212))
bx=cQ^bw
*_i32(a,uint32(i+244))=bx
cR= *_i32(a,uint32(i+216))
by=cR^bx
*_i32(a,uint32(i+248))=by
bz=t^by
*_i32(a,uint32(i+252))=bz
bs=u
t=bz
bt=aw
H=H+32
bu=ax
bv=ay
au=au+4
goto A
v:aj=4
ak=J
al=224
a7=56
C:v=ak+g
b2= *_i32(a,uint32(v))
w=g+al
b3= *_i32(a,uint32(w))
*_i32(a,uint32(v))=b3
y=4
a8=v+y
b4= *_i32(a,uint32(a8))
a9=w+y
b5= *_i32(a,uint32(a9))
*_i32(a,uint32(a8))=b5
ba=8
bb=v+ba
b6= *_i32(a,uint32(bb))
bc=w+ba
b7= *_i32(a,uint32(bc))
*_i32(a,uint32(bb))=b7
bd=12
be=v+bd
b8= *_i32(a,uint32(be))
bf=w+bd
b9= *_i32(a,uint32(bf))
*_i32(a,uint32(be))=b9
*_i32(a,uint32(w))=b2
*_i32(a,uint32(a9))=b4
*_i32(a,uint32(bc))=b6
*_i32(a,uint32(bf))=b8
bg=16
bh=a7-y
if aj<bh{aj=aj+y
ak=ak+bg
al=al-bg
a7=bh
goto C
}
q=j+264
bi=13
D:z= *_i32(a,uint32(q))
A=14
f=1020
ca=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(A)%32))&f)+uint32(_consts[17])))
c=2
cb= *_i32(a,uint32(ca<<(uint(c)%32))+uint32(_consts[21]))
B=22
cc=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(B)%32))&f)+uint32(_consts[17])))
cd= *_i32(a,uint32(cc<<(uint(c)%32))+uint32(_consts[22]))
C=6
ce=int32(*_u8(a,uint32(int32(uint32(z)>>(uint(C)%32))&f)+uint32(_consts[17])))
cf= *_i32(a,uint32(ce<<(uint(c)%32))+uint32(_consts[23]))
D=255
cg=int32(*_u8(a,uint32(z&D<<(uint(c)%32))+uint32(_consts[17])))
ch= *_i32(a,uint32(cg<<(uint(c)%32))+uint32(_consts[24]))
*_i32(a,uint32(q))=cb^cd^cf^ch
bj=q+4
E= *_i32(a,uint32(bj))
ci=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(A)%32))&f)+uint32(_consts[17])))
cj= *_i32(a,uint32(ci<<(uint(c)%32))+uint32(_consts[21]))
ck=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(B)%32))&f)+uint32(_consts[17])))
cl= *_i32(a,uint32(ck<<(uint(c)%32))+uint32(_consts[22]))
cm=int32(*_u8(a,uint32(int32(uint32(E)>>(uint(C)%32))&f)+uint32(_consts[17])))
cn= *_i32(a,uint32(cm<<(uint(c)%32))+uint32(_consts[23]))
co=int32(*_u8(a,uint32(E&D<<(uint(c)%32))+uint32(_consts[17])))
cp= *_i32(a,uint32(co<<(uint(c)%32))+uint32(_consts[24]))
*_i32(a,uint32(bj))=cj^cl^cn^cp
bk=q+8
F= *_i32(a,uint32(bk))
cq=int32(*_u8(a,uint32(int32(uint32(F)>>(uint(A)%32))&f)+uint32(_consts[17])))
cr= *_i32(a,uint32(cq<<(uint(c)%32))+uint32(_consts[21]))
cs=int32(*_u8(a,uint32(int32(uint32(F)>>(uint(B)%32))&f)+uint32(_consts[17])))
ct= *_i32(a,uint32(cs<<(uint(c)%32))+uint32(_consts[22]))
cu=int32(*_u8(a,uint32(int32(uint32(F)>>(uint(C)%32))&f)+uint32(_consts[17])))
cv= *_i32(a,uint32(cu<<(uint(c)%32))+uint32(_consts[23]))
cw=int32(*_u8(a,uint32(F&D<<(uint(c)%32))+uint32(_consts[17])))
cx= *_i32(a,uint32(cw<<(uint(c)%32))+uint32(_consts[24]))
*_i32(a,uint32(bk))=cr^ct^cv^cx
bl=q+12
G= *_i32(a,uint32(bl))
cy=int32(*_u8(a,uint32(int32(uint32(G)>>(uint(A)%32))&f)+uint32(_consts[17])))
cz= *_i32(a,uint32(cy<<(uint(c)%32))+uint32(_consts[21]))
cA=int32(*_u8(a,uint32(int32(uint32(G)>>(uint(B)%32))&f)+uint32(_consts[17])))
cB= *_i32(a,uint32(cA<<(uint(c)%32))+uint32(_consts[22]))
cC=int32(*_u8(a,uint32(int32(uint32(G)>>(uint(C)%32))&f)+uint32(_consts[17])))
cD= *_i32(a,uint32(cC<<(uint(c)%32))+uint32(_consts[23]))
cE=int32(*_u8(a,uint32(G&D<<(uint(c)%32))+uint32(_consts[17])))
cF= *_i32(a,uint32(cE<<(uint(c)%32))+uint32(_consts[24]))
*_i32(a,uint32(bl))=cz^cB^cD^cF
bm=bi-1
if bm!=0{q=q+16
bi=bm
goto D
}
goto z
B: *_i32(a,uint32(j))=14
goto o
p:cT=1
*_u8(a,uint32(aM)+2)=uint8(cT)
*_i32(a,uint32(l1)+8)=3
return
}
func Fn5615(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,a2,a3,a4,a5,a6,a7,a8,aj,ak,a9,al,am,ba,J,K int64
var d,b,bb,bc,L,bd,be,bf,bg,an,bh,u,bi,i,e,bj int32
var bk,v,bl,ao,bm,N,O,ap,aq,ar,w,as,x,at,bn,P int32
var bo,y,au,av,bp,bq,br,bs,bt,j,f,bu,bv,z,bw,aw int32
var bx,Q,R,ax,ay,az,A,aA,B,aB,by,S,bz,bA,bB,bC int32
var bD,T,bE,U,bF,bG,bH,aC,bI,V,aD,bJ,bK,bL,aE,o int32
var C,aF,bM,bN,bO,bP,bQ,bR,k,g,aG,c,aH,bS,bT,D int32
var aI,aJ,W,bU,aK,bV,bW,bX,aL,bY,E,bZ,aM,p,q,b0 int32
var b1,X,F,aN,b2,Y,Z,b3,b4,aO,b5,h,aP,l,G,r int32
var aa,aQ,b6,aR,b7,aS,aT,aU,H,I,ab,aV,aW,ac,aX,aY int32
var b8,ad,ae,b9,ca,aZ,af,n,ag,cb,a0,ah,cc,cd,ce,cf int32
var cg,ch,ci,s,cj,t,ck,a1,cl int32
ai=0
d=m.G0
b=d+ -64
m.G0=b
*_i64(a,uint32(b)+40)=ai
bb= *_i32(a,uint32(l0)+28)
switch bb-2{case 0:goto s
case 1:goto t
default:}
Fn11502(m,2,3)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
b:m.G0=b- -64
return
c:aG= *_i32(a,uint32(g))
c= *_i32(a,uint32(aG-12))
if c==0{goto u
}
bT= *_i32(a,uint32(l0)+28)
if(k^1)&base.B2i32(bT!=2)==0{goto v
}
al= *_i64(a,uint32(b)+48)
if al<0{goto w
}
if c==0{goto x
}
bX= *_i32(a,uint32(c))
aL=bX
y:am= *_i64(a,uint32(b)+48)
if base.I64_extend_i32_s(aL)<=al{goto z
}
E=base.I32_wrap_i64(am)
A:bZ= *_i32(a,uint32(l0)+28)
aM= *_i32(a,uint32(b)+60)
if aM!=0{goto B
}
J= *_i64(a,uint32(b)+40)
if J<0{ah=9434638
goto l
}
if c==0{goto C
}
cb= *_i32(a,uint32(c)+4)
a0=cb
D:if J<base.I64_extend_i32_s(a0){K=J
goto m
}
ah=8508927
l: *_i32(a,uint32(b))=bZ
Fn13880(m,ah,b)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto b
E:bR= *_i32(a,uint32(C))
*_i32(a,uint32(b)+60)=bR
k=o
g=j
goto c
F:bQ= *_i32(a,uint32(y))
*_i32(a,uint32(b)+60)=bQ
k=0
g=i
goto c
t:j=l0+48
f= *(*int32)(unsafe.Add(a,_consts[25]))
bu=int32(*_u8(a,uint32(l0)+56))
if bu==8{goto G
}
S=f
H:if S==0{goto I
}
bA= *_i32(a,uint32(S)+4)
Fn11503(m,3,1,bA+20,0,j)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto b
s:bc= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(bc)+8)
bd= *_i32(a,uint32(L)+16)
if bd!=15{goto e
}
a2= *_i64(a,uint32(L)+20)
a3= *_i64(a,uint32(L+27))
if a2^7521983781496907632|(a3^8389209344368074600)!=0{goto e
}
Fn13870(m,8192,9080402,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[26]))
if bf!=0{goto b
}
bg= *_i32(a,uint32(l0)+28)
if bg==2{goto e
}
an=2
Fn11502(m,an,an)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
u=0
Fn11503(m,1,u,u,u,u)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
e:i=l0+48
e= *(*int32)(unsafe.Add(a,_consts[25]))
bj=int32(*_u8(a,uint32(l0)+56))
if bj==8{goto J
}
P=e
K:if P!=0{goto L
}
Fn11503(m,9,1,0,18,i)
a=m.M
bo=m.ExcPending
if bo==0{goto b
}
a:return
L:bs= *_i32(a,uint32(P)+4)
Fn11503(m,3,1,bs+20,0,i)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
f:y=l0- -64
au=int32(*_u8(a,uint32(l0)+72))
if au==6{goto F
}
if au==4{goto M
}
bp=Fn11533(m,y,d+-4,d+-24,2)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp!=0{k=0
g=i
goto c
}
Fn11503(m,9,2,0,28,y)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
J:if e==0{goto f
}
bk= *_i32(a,uint32(i))
v= *_i32(a,uint32(bk)+16)
if v==e{goto f
}
bl=int32(*_u8(a,uint32(e)+16))
if bl&1!=0{goto N
}
ar=v
O:w= *_i32(a,uint32(ar)+8)
as=base.B2i32(w==e)
if w==e{x=as
goto g
}
if w!=0{ar=w
goto O
}
x=as
g:at=x
P:if at!=0{goto f
}
bn= *(*int32)(unsafe.Add(a,_consts[25]))
P=bn
goto K
N:ao= *_i32(a,uint32(v)+312)
if ao==0{goto Q
}
bm= *_i32(a,uint32(v)+328)
N=bm
O=ao-1
R:ap= *_i32(a,uint32(N))
aq=base.B2i32(ap==e)
if ap==e{x=aq
goto g
}
if O!=0{N=N+4
O=O-1
goto R
}
x=aq
goto g
Q:at=0
goto P
M:av=0
*_i32(a,uint32(b)+60)=av
a4= *_i64(a,uint32(y))
*_i64(a,uint32(b)+40)=a4
k=av
g=i
goto c
h:bC= *(*int32)(unsafe.Add(a,_consts[27]))
bD= *_i32(a,uint32(bC)+12)
T= *_i32(a,uint32(bD)+8)
bE= *_i32(a,uint32(T)+16)
if bE!=9{goto n
}
a5= *_i64(a,uint32(T)+20)
a6=int64(*_u8(a,uint32(T+28)))
if a5^7815279607919110000|(a6^116)!=0{goto n
}
U=l0- -64
bF=int32(*_u8(a,uint32(l0)+72))
if bF==4{goto S
}
bG=Fn11526(m,U,d+-16,2)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{o=0
goto i
}
aC=0
Fn11503(m,9,2,aC,aC,U)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
G:if f==0{goto h
}
bv= *_i32(a,uint32(j))
z= *_i32(a,uint32(bv)+16)
if z==f{goto h
}
bw=int32(*_u8(a,uint32(f)+16))
if bw&1!=0{goto T
}
az=z
U:A= *_i32(a,uint32(az)+8)
aA=base.B2i32(A==f)
if A==f{B=aA
goto j
}
if A!=0{az=A
goto U
}
B=aA
j:aB=B
V:if aB!=0{goto h
}
by= *(*int32)(unsafe.Add(a,_consts[25]))
S=by
goto H
T:aw= *_i32(a,uint32(z)+312)
if aw==0{goto W
}
bx= *_i32(a,uint32(z)+328)
Q=bx
R=aw-1
X:ax= *_i32(a,uint32(Q))
ay=base.B2i32(ax==f)
if ax==f{B=ay
goto j
}
if R!=0{Q=Q+4
R=R-1
goto X
}
B=ay
goto j
W:aB=0
goto V
I:Fn11503(m,9,1,0,18,j)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto b
i:C=l0+80
aF=int32(*_u8(a,uint32(l0)+88))
if aF==6{goto E
}
if aF==4{goto Y
}
bM=Fn11533(m,C,d+-4,d+-24,3)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM!=0{k=o
g=j
goto c
}
Fn11503(m,9,3,0,28,C)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto b
o: *_i64(a,uint32(b)+48)=ak
o=aE
goto i
p:ak=aj
aE=0
goto o
n:V=l0- -64
aD=int32(*_u8(a,uint32(l0)+72))
if aD!=4{goto Z
}
a8= *_i64(a,uint32(V))
aj=a8
goto p
S:a7= *_i64(a,uint32(U))
aj=a7
goto p
Z:if aD==1{goto aa
}
bJ=Fn11526(m,V,d+-16,2)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto ab
}
o=0
goto i
aa:ak=ai
aE=1
goto o
ab:Fn11503(m,9,2,0,1,V)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto b
Y: *_i32(a,uint32(b)+60)=0
a9= *_i64(a,uint32(C))
*_i64(a,uint32(b)+40)=a9
k=o
g=j
goto c
u:aH=0
Fn13876(m,aH,9048848,aH)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto b
v:D=aG-8
aI= *_i32(a,uint32(D))
if aI<0{goto ac
}
W=aI
ad:if c==0{goto ae
}
bU= *_i32(a,uint32(c))
aK=bU
af:if aK<=W{goto ag
}
bV= *_i32(a,uint32(D))
*_i32(a,uint32(D))=bV+1
E=W
goto A
ac:aJ=0
*_i32(a,uint32(D))=aJ
W=aJ
goto ad
ae:aK=0
goto af
ag: *_i32(a,uint32(l1)+8)=2
goto b
w:Fn11511(m,2,9434711,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto b
x:aL=0
goto y
z:ba= *_i64(a,uint32(g))
*_i64(a,uint32(b)+24)=ba
*_i64(a,uint32(b)+16)=am
Fn10898(m,0,2,9011157,d+-48)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m: *_i64(a,uint32(b)+40)=K
cd=Fn36675(m,c,E,base.I32_wrap_i64(K))
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd!=0{goto ah
}
cf= *_i32(a,uint32(b)+40)
cg=Fn36673(m,c,E,cf)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(b)+40)
s=Fn36674(m,c,E,ci)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
t=Fn11462(m,(s+28)&-8)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(t)+16)=s
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
a1=t+20
if s!=0{goto ai
}
aj: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=t
cl=0
*_u8(a,uint32(s+a1))=uint8(cl)
goto b
B:p=aM+20
q= -1
if c==0{n=q
goto d
}
if p==0{n=q
goto d
}
b0=int32(*_u8(a,uint32(p)))
if b0==0{n=q
goto d
}
b1= *_i32(a,uint32(c)+8)
if b1==0{n=q
goto d
}
X=p
ak:F=int32(*_u8(a,uint32(X)))
if F==34{goto k
}
if F==0{goto al
}
b5=Fn34283(m,F)
a=m.M
if b5==base.I32_extend8_s(F){X=X+1
goto ak
}
k:h=Fn37993(m,p)
a=m.M
if h==0{n=q
goto d
}
aP=int32(*_u8(a,uint32(h)))
if aP!=0{goto am
}
aW=h
an:ac=0
*_u8(a,uint32(aW))=uint8(ac)
aX= -1
aY= *_i32(a,uint32(c)+4)
if aY<=ac{af=aX
goto q
}
b8= *_i32(a,uint32(c)+8)
ad=b8
ae=ac
ao:b9= *_i32(a,uint32(ad))
ca=Fn37990(m,h,b9)
a=m.M
if ca==0{goto ap
}
aZ=ae+1
if aY!=aZ{ad=ad+28
ae=aZ
goto ao
}
af=aX
q:Fn38023(m,h)
a=m.M
n=af
d:ag=n
aq:if 0<=ag{goto ar
}
ah=8508999
goto l
al:aN= *_i32(a,uint32(c)+4)
if aN<=0{goto k
}
b2= *_i32(a,uint32(c)+8)
Y=b2
Z=0
as:b3= *_i32(a,uint32(Y))
b4=Fn37990(m,p,b3)
a=m.M
if b4==0{goto at
}
aO=Z+1
if aN!=aO{Y=Y+28
Z=aO
goto as
}
goto k
at:ag=Z
goto aq
am:l=h
G=aP
r=h
aa=0
au:if aa&1!=0{goto av
}
aR=G&255
if aR==34{goto aw
}
b7=Fn34283(m,aR)
a=m.M
aS=b7
ax:aT=aS
aU=l
ay: *_u8(a,uint32(r))=uint8(aT)
H=aU
I=r+1
ab=aa
r:aV=int32(*_u8(a,uint32(H)+1))
if aV!=0{l=H+1
G=aV
r=I
aa=ab
goto au
}
aW=I
goto an
av:if G&255!=34{aS=G
goto ax
}
aQ=34
b6=int32(*_u8(a,uint32(l)+1))
if b6==aQ{aT=aQ
aU=l+1
goto ay
}
H=l
I=r
ab=0
goto r
aw:H=l
I=r
ab=1
goto r
ap:af=ae
goto q
ar:K=base.I64_extend_i32_u(ag)
goto m
C:a0=0
goto D
ah: *_i32(a,uint32(l1)+8)=1
goto b
ai:base.MemoryCopy(m,a1,cg,s)
goto aj
}
func Fn6493(m*base.Module,l0 int32)int32{a:=m.M
var aV,X,aW,aX,r,s,aY,b,aZ,a0,t,Y,u,Z,v,a1 int32
var a2,aa,a3,a4,i,j,ab,ac,ad,a5,ae,w,k,a6,a7,af int32
var a8,ag,ah,ai,aj,f,a9,ba,bb,bc,ak,bd,al,am,be,x int32
var bf,y,bg,bh,an,z,bi,A,B,C,bj,bk,bl,ao,bm,ap int32
var aq,D,d,ar,bn,E,bo,F,bp,G,bq,br,bs,g,as,bt int32
var at,au,H,I,bu,bv,bw,av,bx,aw,ax,ay,by,J,bz,K int32
var bA,L,bB,bC,bD,h,az,bE,aA,N,O,P,bF,bG,bH,aB int32
var bI,aC,aD,aE,bJ,bK,bL,bM,bN,bO,Q,bP,bQ,bR,bS,c int32
var bT,R,bU,aF,S,aG,l,n,aH,bV,bW,aI,T,aJ,U,o int32
var aK,aL,bX,aM,bY,bZ,b0,e,b1,aN,b2,b3,b4,b5,b6,aO int32
var b7,aP,b8 int32
var b9,V,p,aQ,aR,q,aS,aT,aU,ca,cb,W,cc int64
_,_,_,_,_,_,_,_,_,_,_,_=aZ,a1,a6,ba,bk,bq,bv,bB,bG,bT,b5,ca
aV= *(*int32)(unsafe.Add(a,_consts[28]))
X=Fn13251(m,aV,8709264,27)
a=m.M
if X!=0{goto j
}
r=0
k:if r!=0{goto l
}
s=0
m:aY=m.G0
b=aY-48
m.G0=b
*_i64(a,uint32(b)+8)=0
aZ=Fn13743(m,b+8,128,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
t= *_i32(a,uint32(b)+8)
if t==0{goto n
}
Y= *_i32(a,uint32(t)+16)
u=Y+9
Z= *_i32(a,uint32(b)+12)
if uint32(u)<uint32(Z){i=t
j=u
ab=Y
ac=Z
goto o
}
v=u
p:a1=Fn13743(m,b+8,v,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
aa= *_i32(a,uint32(b)+8)
a3= *_i32(a,uint32(aa)+16)
a4= *_i32(a,uint32(b)+12)
i=aa
j=v
ab=a3
ac=a4
o:ad=i+ab
a5=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
*_u8(a,uint32(ad)+28)=uint8(a5)
b9= *(*int64)(unsafe.Add(a,_consts[30]))
*_i64(a,uint32(ad)+20)=b9
*_i32(a,uint32(i)+16)=j
ae= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(ae)+16)
k=w+j
if uint32(ac)<=uint32(k){goto q
}
ag=i
ah=j
r:if w!=0{goto s
}
t:aj= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aj)+16)=k
f=k+1
a9= *_i32(a,uint32(b)+12)
if uint32(a9)<=uint32(f){goto u
}
ak=aj
v:bd=58
*_u8(a,uint32(ak+f+19))=uint8(bd)
al= *_i32(a,uint32(b)+8)
*_i32(a,uint32(al)+16)=f
am=b+47
V=int64(*_i32(a,uint32(l0)+12))
if V<0{goto w
}
bh=0
*_u8(a,uint32(b)+47)=uint8(bh)
an=am
q=V
x:z=an-1
aS=10
aT=base.I64_div_u_s(q,aS)
bi=base.I32_wrap_i64(q-aT*aS)|48
*_u8(a,uint32(z))=uint8(bi)
if 9<uint64(q){an=z
q=aT
goto x
}
A=z
y:B=am-A
C=B+f
bj= *_i32(a,uint32(b)+12)
if uint32(bj)<=uint32(C){goto z
}
ap=f
aq=al
A:if B!=0{goto B
}
C:D= *_i32(a,uint32(b)+8)
*_i32(a,uint32(D)+16)=C
if s!=0{goto D
}
bR= *_i32(a,uint32(D)+16)
bS=0
*_u8(a,uint32(D+bR)+20)=uint8(bS)
e:c= *_i32(a,uint32(b)+8)
m.G0=b+48
bT=28089568
aU= *_i64(a,uint32(c)+8)
if aU==0{goto E
}
W=aU
F:R= *(*int32)(unsafe.Add(a,_consts[31]))
bU= *(*int32)(unsafe.Add(a,_consts[32]))
aF= *_i32(a,uint32(R+(bU|base.I32_wrap_i64(W))<<2))
if aF== -1{goto G
}
S=aF+R
aG= *_i32(a,uint32(S)+24)
if aG==c{U=S
goto f
}
l=S
n=aG
H:cc= *_i64(a,uint32(l)+16)
if cc!=W{goto d
}
if n==0{goto d
}
aH= *_i32(a,uint32(n)+16)
bV= *_i32(a,uint32(c)+16)
if aH!=bV{goto d
}
bW=Fn37983(m,n+20,c+20,aH)
a=m.M
if bW==0{U=l
goto f
}
d:aI= *_i32(a,uint32(l)+12)
if aI== -1{goto I
}
T=aI+R
aJ= *_i32(a,uint32(T)+24)
if aJ!=c{l=T
n=aJ
goto H
}
U=T
f:o=U
g:if o!=0{goto J
}
e=Fn11492(m,1,32)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
aN=0
b2=1
*_u8(a,uint32(e)+20)=uint8(b2)
*_i32(a,uint32(e)+16)=aN
*_i32(a,uint32(e)+12)=4
*_i32(a,uint32(e)+8)=aN
*_i64(a,uint32(e))=0
b3= *_i32(a,uint32(c)+16)
b4= *(*int32)(unsafe.Add(a,_consts[33]))
b5=Fn13514(m,c+20,b3,e,b4)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
aO= *_i32(a,uint32(c)+4)
if aO&64!=0{goto h
}
b7= *_i32(a,uint32(c))
aP=b7-1
*_i32(a,uint32(c))=aP
if aP!=0{goto h
}
if aO&128!=0{goto K
}
Fn11415(m,c)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
h:return e
j:aW= *_i32(a,uint32(X))
aX= *_i32(a,uint32(aW)+20)
r=aX
goto k
l:s=r+20
goto m
a:return 0
n:v=9
goto p
q:a6=Fn13743(m,b+8,k,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
af= *_i32(a,uint32(b)+8)
a8= *_i32(a,uint32(af)+16)
ag=af
ah=a8
goto r
s:ai=20
base.MemoryCopy(m,ag+ah+ai,ae+ai,w)
goto t
u:ba=Fn13743(m,b+8,f,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(b)+8)
ak=bc
goto v
w:be=0
*_u8(a,uint32(b)+47)=uint8(be)
x=b+46
p=0-V
L:aQ=10
aR=base.I64_div_u_s(p,aQ)
bf=base.I32_wrap_i64(p-aR*aQ)|48
*_u8(a,uint32(x))=uint8(bf)
y=x-1
if 9<uint64(p){x=y
p=aR
goto L
}
bg=45
*_u8(a,uint32(y))=uint8(bg)
A=y
goto y
z:bk=Fn13743(m,b+8,C,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ao= *_i32(a,uint32(b)+8)
bm= *_i32(a,uint32(ao)+16)
ap=bm
aq=ao
goto A
B:base.MemoryCopy(m,ap+aq+20,A,B)
goto C
D:d=s
c:ar=int32(*_u8(a,uint32(d)))
switch ar-97{case 0:goto M
case 1,2,3,4,5,6,7,9,10,11,12,13,14,16,17,18,19:goto b
case 8:goto N
case 15:goto O
case 20:goto P
default:}
if ar!=0{goto b
}
Q= *_i32(a,uint32(b)+8)
if Q==0{goto e
}
bP= *_i32(a,uint32(Q)+16)
bQ=0
*_u8(a,uint32(Q+bP)+20)=uint8(bQ)
goto e
b:d=d+1
goto c
M:bM= *_i32(a,uint32(l0)+16)
bN= *_i32(a,uint32(l0)+20)
Fn6513(m,b+8,bM,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto b
O:bK= *_i32(a,uint32(l0)+20)
Fn6513(m,b+8,0,bK)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
d=d+1
goto c
P:J= *_i32(a,uint32(b)+8)
if J==0{goto Q
}
bz= *_i32(a,uint32(J)+16)
K=bz+1
bA= *_i32(a,uint32(b)+12)
if uint32(K)<uint32(bA){h=K
az=J
goto R
}
L=K
S:bB=Fn13743(m,b+8,L,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(b)+8)
h=L
az=bD
R:bE=58
*_u8(a,uint32(h+az+19))=uint8(bE)
aA= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aA)+16)=h
N= *_i32(a,uint32(l0)+16)
if N==0{goto b
}
O= *_i32(a,uint32(N)+16)
P=O+h
bF= *_i32(a,uint32(b)+12)
if uint32(bF)<=uint32(P){goto T
}
aC=h
aD=aA
U:if O!=0{goto V
}
W:bJ= *_i32(a,uint32(b)+8)
*_i32(a,uint32(bJ)+16)=P
d=d+1
goto c
N:bn= *_i32(a,uint32(l0)+96)
if bn==0{goto b
}
E= *_i32(a,uint32(b)+8)
if E==0{goto X
}
bo= *_i32(a,uint32(E)+16)
F=bo+1
bp= *_i32(a,uint32(b)+12)
if uint32(F)<uint32(bp){g=F
as=E
goto Y
}
G=F
Z:bq=Fn13743(m,b+8,G,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(b)+8)
g=G
as=bs
Y:bt=58
*_u8(a,uint32(g+as+19))=uint8(bt)
at= *_i32(a,uint32(b)+8)
*_i32(a,uint32(at)+16)=g
au= *_i32(a,uint32(l0)+96)
H= *_i32(a,uint32(au)+16)
I=H+g
bu= *_i32(a,uint32(b)+12)
if uint32(bu)<=uint32(I){goto aa
}
aw=g
ax=at
ab:if H!=0{goto ac
}
ad:by= *_i32(a,uint32(b)+8)
*_i32(a,uint32(by)+16)=I
d=d+1
goto c
X:G=1
goto Z
aa:bv=Fn13743(m,b+8,I,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
av= *_i32(a,uint32(b)+8)
bx= *_i32(a,uint32(av)+16)
aw=bx
ax=av
goto ab
ac:ay=20
base.MemoryCopy(m,aw+ax+ay,au+ay,H)
goto ad
Q:L=1
goto S
T:bG=Fn13743(m,b+8,P,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aB= *_i32(a,uint32(b)+8)
bI= *_i32(a,uint32(aB)+16)
aC=bI
aD=aB
goto U
V:aE=20
base.MemoryCopy(m,aC+aD+aE,N+aE,O)
goto W
E:ca=Fn13772(m,c)
a=m.M
cb= *_i64(a,uint32(c)+8)
W=cb
goto F
G:o=0
goto g
I:o=0
goto g
J:aK= *_i32(a,uint32(o))
aL= *_i32(a,uint32(c)+4)
if aL&64!=0{goto i
}
bX= *_i32(a,uint32(c))
aM=bX-1
*_i32(a,uint32(c))=aM
if aM!=0{goto i
}
if aL&128!=0{goto ae
}
Fn11415(m,c)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
i:b0= *_i32(a,uint32(aK)+20)
return b0
ae:Fn38023(m,c)
a=m.M
bY= *_i32(a,uint32(aK)+20)
return bY
K:Fn38023(m,c)
a=m.M
return e
}
func Fn7636(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var R,b,S,e,c,n,k,T,o,p,U,w,x,y,z,A int32
var V,q,B,f,W,X,Y,C,Z,g,aa,ab,ac,ad,ae,af int32
var d,ag,ah,ai,D,aj,r,s,ak,al,am,an,ao,E,h,t int32
var ap,l,F,aq,ar,as,at,au,G,i,H,av,aw,I,ax,ay int32
var az,aA,aB,u,J,K,aC,aD,L,aE,aF,j,aG,N,aH,O int32
var aI,P,aJ,aK,Q,aL int32
var v,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0 int64
var a1,a2,a3,a4 int64
_=aE
R=m.G0
b=R-96
m.G0=b
if l1!=0{goto j
}
e=0
k:c=Fn37997(m,l2)
a=m.M
n=e+1
if n!=0{goto l
}
N=1
*_i32(a,uint32(b)+8)=N
*_i64(a,uint32(b))= -4294967295
Fn13872(m,N,9513995,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:S=Fn37997(m,l1)
a=m.M
e=S
goto k
m:Q=1
*_i32(a,uint32(b)+72)=Q
*_i64(a,uint32(b)+64)= -4294967295
Fn13872(m,Q,9513995,b- -64)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=141733920769
Fn13872(m,1,9513995,b+48)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:P=1
*_i32(a,uint32(b)+40)=P
*_i64(a,uint32(b)+32)= -4294967295
Fn13872(m,P,9513995,b+32)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p: *_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+20)=n
O=1
*_i32(a,uint32(b)+16)=O
Fn13872(m,O,9513995,b+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:v=base.I64_extend_i32_u(n)+base.I64_extend_i32_u(c)
if 4294967296<=uint64(v){goto p
}
if v==4294967295{goto o
}
k=Fn11462(m,base.I32_wrap_i64(v)+1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if e==0{goto e
}
if e==0{goto e
}
base.MemoryCopy(m,k,l1,e)
e:o=n+c
p=e+k
U=58
*_u8(a,uint32(p))=uint8(U)
if c==0{goto f
}
if c==0{goto f
}
base.MemoryCopy(m,p+1,l2,c)
f:w=0
*_u8(a,uint32(p+c+1))=uint8(w)
x=Fn13251(m,27997528,k,o)
a=m.M
if x==w{goto q
}
A=x
r:V= *_i32(a,uint32(A))
j=V
b:Fn11415(m,k)
a=m.M
aG=m.ExcPending
if aG==0{m.G0=b+96
return j
}
a:return 0
d:q=0
switch e-39{case 0:goto s
default:j=q
goto b
case 2:goto t
}
q:if l0==0{goto d
}
y= *_i32(a,uint32(l0)+64)
if y==0{goto d
}
z=Fn13251(m,y,k,o)
a=m.M
if z==0{goto d
}
A=z
goto r
g:if 4294967263<=uint32(c){goto n
}
B=c+33
if B== -1{goto m
}
f=Fn11462(m,c+34)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=58
*_u8(a,uint32(f)+32)=uint8(X)
aX= *(*int64)(unsafe.Add(a,_consts[34]))
*_i64(a,uint32(f)+24)=aX
aY= *(*int64)(unsafe.Add(a,_consts[35]))
*_i64(a,uint32(f)+16)=aY
aZ= *(*int64)(unsafe.Add(a,_consts[36]))
*_i64(a,uint32(f)+8)=aZ
a0= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(f))=a0
if c==0{goto h
}
if c==0{goto h
}
base.MemoryCopy(m,f+33,l2,c)
h:Y=0
*_u8(a,uint32(f+c+33))=uint8(Y)
C=Fn13251(m,27997528,f,B)
a=m.M
if C!=0{goto u
}
g=0
v:Fn11415(m,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if l0==0{goto w
}
if g==0{goto x
}
ab=int32(*_u8(a,uint32(l0)+88))
if ab==1{goto y
}
ae=Fn11437(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d=ae
z:a1= *_i64(a,uint32(g)+24)
*_i64(a,uint32(d)+24)=a1
a2= *_i64(a,uint32(g)+16)
*_i64(a,uint32(d)+16)=a2
a3= *_i64(a,uint32(g)+8)
*_i64(a,uint32(d)+8)=a3
a4= *_i64(a,uint32(g))
*_i64(a,uint32(d))=a4
ag=int32(*_u8(a,uint32(l0)+88))
if ag==1{goto A
}
ak=Fn11472(m,l1,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(d)+8)=ak
am= *_i32(a,uint32(d)+4)
an=Fn11471(m,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
E=an
B: *_i32(a,uint32(d)+4)=E
h= *_i32(a,uint32(d)+12)
if h==0{goto c
}
t= *_i32(a,uint32(h)+4)
if t&128==0{goto C
}
D:if t&64!=0{goto E
}
l= *_i32(a,uint32(h)+16)
F=(l+28)& -8
aq=int32(*_u8(a,uint32(l0)+88))
if aq==1{goto F
}
at=Fn11462(m,F)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
G=22
i=at
G: *_i32(a,uint32(i)+16)=l
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+4)=G
*_i32(a,uint32(i))=1
H=i+20
if l!=0{goto H
}
I:av=0
*_u8(a,uint32(l+H))=uint8(av)
*_i32(a,uint32(d)+12)=i
c:I= *_i32(a,uint32(l0)+64)
if I==0{goto J
}
L=I
K: *_i32(a,uint32(b)+88)=13
*_i32(a,uint32(b)+80)=d
aE=Fn13293(m,L,k,o,b+80)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
j=d
goto b
s:aS= *_i64(a,uint32(l1))
aT= *_i64(a,uint32(l1+8))
aU= *_i64(a,uint32(l1+16))
aV= *_i64(a,uint32(l1+24))
aW= *_i64(a,uint32(l1+31))
if aS^8588134942460114024|(aT^8245860241316411255)|(aU^3472050119785983847|(aV^7290606935566659381))|(aW^7453010313431182949)!=0{j=q
goto b
}
goto g
t:aM= *_i64(a,uint32(l1))
aN= *_i64(a,uint32(l1+8))
aO= *_i64(a,uint32(l1+16))
aP= *_i64(a,uint32(l1+24))
aQ= *_i64(a,uint32(l1+32))
aR=int64(*_u8(a,uint32(l1+40)))
if aM^8299904566308402280|(aN^8659985995764426851)|(aO^8011464350922665069|(aP^3418339248475957106))|(aQ^7453010313431182949|(aR^47))==0{goto g
}
j=q
goto b
u:Z= *_i32(a,uint32(C))
g=Z
goto v
w:j=g
goto b
x:j=g
goto b
y:ac=Fn11413(m,32)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=ac
goto z
A:ah=Fn11473(m,l1,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(d)+8)=ah
D= *_i32(a,uint32(d)+4)
aj=Fn37997(m,D)
a=m.M
r=aj+1
s=Fn38022(m,r)
a=m.M
if s==0{goto i
}
if r==0{goto i
}
base.MemoryCopy(m,s,D,r)
i:E=s
goto B
L:if t&64!=0{goto c
}
aw= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aw+1
goto c
C:ap=int32(*_u8(a,uint32(l0)+88))
if ap!=1{goto L
}
goto D
E: *_i32(a,uint32(d)+12)=h
goto c
F:ar=Fn11413(m,F)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
G=150
i=ar
goto G
H:base.MemoryCopy(m,H,h+20,l)
goto I
J:ax=int32(*_u8(a,uint32(l0)+88))
if ax==1{goto M
}
aA=Fn11440(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
u=aA
N: *_i32(a,uint32(l0)+64)=u
J=int32(*_u8(a,uint32(l0)+88))
if J!=0{goto O
}
K=5779
P:Fn13253(m,u,0,K,J)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l0)+64)
L=aD
goto K
M:ay=Fn11413(m,56)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
u=ay
goto N
O:K=5785
goto P
}
func Fn7665(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bs,b,ai,c,bt,bu,aj,i,ak,bv,bw,al,F,bx,am,an int32
var ao,G,f,H,j,ap,I,aq,ar,u,v,as,at,by,au,av int32
var k,aw,bz,bA,ax,J,bB,bC,bD,bE,ay,l,az,bF,bG,aA int32
var K,bH,bI,aB,bJ,w,aC,aD,e,aE,aF,aG,bK,n,bL,aH int32
var bM,bN,x,aI,bO,y,aJ,bP,L,bQ,bR,bS,aK,bT,bU,aL int32
var bV,bW,bX,bY,d,bZ,b0,aM,b1,aN,b2,N,z,O,aO,P int32
var b3,Q,b4,b5,aP,b6,R,aQ,aR,aS,o,b7,b8,b9,ca,aT int32
var cb,aU,aV,cc,S,T,U,cd,V,A,W,aW,X,ce,aX,aY int32
var Y,cf,cg,aZ,ch,a0,Z,a1,aa,a2,a3,ci,cj,ck,cl,cm int32
var a4,cn,a5,co,a6,cp,cq,cr,cs,p,ct,cu,a7,cv,cw,cx int32
var cy,cz,a8,a9,cA,cB,cC,ba,q,bb,cD,cE,bc,ab,cF,r int32
var bd,be,ac,g,ad,s,bf,ae,bg,bh,B,C,bi,bj,cG,bk int32
var bl,af,h,ag,t,bm,ah,bn,bo,D,E,bp,bq,cH,cI,cJ int32
var br int32
var cK,cL,cM,cN,cO,cP,cQ,cR,cS int64
_,_,_,_=bR,b4,b8,cf
bs=m.G0
b=bs-112
m.G0=b
ai= *_i32(a,uint32(l1)+12)
if ai!=0{goto o
}
p:m.G0=b+112
return
o:c=ai
q:bt=Fn7686(m,c,8419902,l2)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt!=0{goto r
}
bX=Fn7686(m,c,8678763,l2)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!=0{goto s
}
cw=Fn7663(m,c)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if cw==0{goto b
}
cy=Fn7686(m,c,8727533,0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy!=0{goto b
}
a8= *_i32(a,uint32(c)+8)
if a8!=0{goto t
}
a9=9844351
u: *_i32(a,uint32(b)+32)=a9
Fn13870(m,1,9336726,b+32)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
b:br= *_i32(a,uint32(c)+24)
if br!=0{c=br
goto q
}
goto p
g:cC= *_i32(a,uint32(l3)+4)
if cC!=1{goto b
}
ba= *_i32(a,uint32(c)+44)
if ba!=0{goto v
}
w:ab=0
x:if ab!=0{goto y
}
Fn13870(m,1,8941387,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto b
h:Fn13313(m,l4)
a=m.M
cB=m.ExcPending
if cB==0{cM= *_i64(a,uint32(b)+88)
*_i64(a,uint32(l4)+48)=cM
cN= *_i64(a,uint32(b)+80)
*_i64(a,uint32(l4)+40)=cN
cO= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l4)+32)=cO
cP= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l4)+24)=cP
cQ= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l4)+16)=cQ
cR= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l4)+8)=cR
cS= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l4))=cS
goto g
}
a:return
r:aj= *_i32(a,uint32(c)+44)
if aj!=0{goto z
}
A:F=0
B:if F==0{goto i
}
bx= *_i32(a,uint32(F)+12)
am= *_i32(a,uint32(bx)+40)
an=8801753
ao=int32(*_u8(a,uint32(am)))
if ao==0{goto C
}
G=am+1
f=an
H=7
j=ao
D:ap=int32(*_u8(a,uint32(f)))
if j!=ap{u=f
v=j
goto c
}
if ap==0{u=f
v=j
goto c
}
if H==0{u=f
v=j
goto c
}
I=1
aq=f+I
ar=int32(*_u8(a,uint32(G)))
if ar!=0{G=G+I
f=aq
H=H-I
j=ar
goto D
}
u=aq
v=0
c:as=u
at=v
E:by=int32(*_u8(a,uint32(as)))
if at-by!=0{goto i
}
au=2
F: *_i32(a,uint32(l3)+4)=au
av= *_i32(a,uint32(c)+44)
if av!=0{goto G
}
H:J=0
I:if J!=0{goto J
}
K:ay= *_i32(a,uint32(c)+44)
if ay!=0{goto L
}
M:K=0
N:if K==0{goto g
}
bH= *_i32(a,uint32(K)+12)
bI= *_i32(a,uint32(bH)+40)
aB=0
Fn13253(m,b+40,aB,5795,aB)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
w=bI
j:aC=int32(*_u8(a,uint32(w)))
if aC==0{goto h
}
aD=aC
e=w
O:aE=aD&255
if aE!=32{goto P
}
bW=int32(*_u8(a,uint32(e)+1))
aD=bW
e=e+1
goto O
i:au=1
goto F
z:i=aj
Q:ak= *_i32(a,uint32(i)+8)
if ak==0{goto k
}
bv=Fn37990(m,ak,8901943)
a=m.M
if bv!=0{goto k
}
bw= *_i32(a,uint32(i)+36)
if 0|bw==0{F=i
goto B
}
k:al= *_i32(a,uint32(i)+24)
if al!=0{i=al
goto Q
}
goto A
C:as=an
at=0
goto E
G:k=av
R:aw= *_i32(a,uint32(k)+8)
if aw==0{goto l
}
bz=Fn37990(m,aw,8994363)
a=m.M
if bz!=0{goto l
}
bA= *_i32(a,uint32(k)+36)
if 0|bA==0{J=k
goto I
}
l:ax= *_i32(a,uint32(k)+24)
if ax!=0{k=ax
goto R
}
goto H
J:bB= *_i32(a,uint32(J)+12)
bC= *_i32(a,uint32(bB)+40)
bD=Fn11471(m,bC)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(l3))=bD
goto K
L:l=ay
S:az= *_i32(a,uint32(l)+8)
if az==0{goto m
}
bF=Fn37990(m,az,8534197)
a=m.M
if bF!=0{goto m
}
bG= *_i32(a,uint32(l)+36)
if 0|bG==0{K=l
goto N
}
m:aA= *_i32(a,uint32(l)+24)
if aA!=0{l=aA
goto S
}
goto M
P:if aE==0{goto h
}
aF=32
aG=Fn37989(m,e,aF)
a=m.M
bK=int32(*_u8(a,uint32(aG)))
if bK==aF{goto T
}
n=0
U:if n!=0{goto V
}
W:aH= *_i32(a,uint32(l4)+20)
if aH!=0{goto X
}
Y: *_i32(a,uint32(b)+16)=e
Fn13870(m,1,9342223,b+16)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
Z:bU=Fn37997(m,e)
a=m.M
aL=bU+e
if n==0{w=aL
goto j
}
bV=32
*_u8(a,uint32(n))=uint8(bV)
w=aL
goto j
T:n=aG
goto U
V:bL=0
*_u8(a,uint32(n))=uint8(bL)
goto W
X:bM= *_i32(a,uint32(l4)+8)
bN= *_i32(a,uint32(l4)+16)
x=bN
aI=aH
aa:bO=int32(*_u8(a,uint32(x+8)))
if bO==0{goto d
}
y= *_i32(a,uint32(x))
aJ= *_i32(a,uint32(y)+12)
if aJ==0{goto d
}
bP=Fn37990(m,e,aJ)
a=m.M
if bP!=0{goto d
}
L=Fn11435(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
cK= *_i64(a,uint32(y)+8)
*_i64(a,uint32(L)+8)=cK
cL= *_i64(a,uint32(y))
*_i64(a,uint32(L))=cL
*_i32(a,uint32(y)+12)=0
*_i32(a,uint32(b)+104)=13
*_i32(a,uint32(b)+96)=L
bR=Fn13301(m,b+40,b+96)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
goto Z
d:aK=aI-1
if aK!=0{x=x+(32-bM<<2&16)
aI=aK
goto aa
}
goto Y
s:d=Fn7674(m,l0,c,l2,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i64(a,uint32(b)+96)=0
b0= *_i32(a,uint32(l3)+12)
if b0==0{goto ab
}
ac:N= *_i32(a,uint32(d)+4)
if N!=0{goto ad
}
S= *_i32(a,uint32(d))
T=Fn37997(m,S)
a=m.M
U= *_i32(a,uint32(b)+96)
if U==0{goto ae
}
cd= *_i32(a,uint32(U)+16)
V=cd
A=T
W=S
aW=U
af:X=V+A
ce= *_i32(a,uint32(b)+100)
if uint32(X)<uint32(ce){a0=V
Z=A
a1=W
aa=X
a2=aW
goto ag
}
aX=A
aY=W
Y=X
ah:cf=Fn13743(m,b+96,Y,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aZ= *_i32(a,uint32(b)+96)
ch= *_i32(a,uint32(aZ)+16)
a0=ch
Z=aX
a1=aY
aa=Y
a2=aZ
ag:if Z!=0{goto ai
}
aj:a3= *_i32(a,uint32(b)+96)
ci=0
*_u8(a,uint32(a3+aa)+20)=uint8(ci)
*_i32(a,uint32(a3)+16)=aa
cj= *_i32(a,uint32(l3)+12)
ck= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b)+48)=13
*_i32(a,uint32(b)+40)=d
cl=Fn13284(m,cj,ck,b+40)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl==0{goto ak
}
al:p= *_i32(a,uint32(b)+96)
if p==0{goto b
}
ct=int32(*_u8(a,uint32(p)+4))
if ct&64!=0{goto b
}
cu= *_i32(a,uint32(p))
a7=cu-1
*_i32(a,uint32(p))=a7
if a7!=0{goto b
}
Fn11415(m,p)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto b
ab:aM=Fn11440(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(l3)+12)=aM
aN=0
Fn13253(m,aM,aN,5794,aN)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto ac
ad:z=Fn37997(m,N)
a=m.M
O= *_i32(a,uint32(b)+96)
if O!=0{goto am
}
Q=z
an:b4=Fn13743(m,b+96,Q,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aP= *_i32(a,uint32(b)+96)
b6= *_i32(a,uint32(aP)+16)
R=Q
aQ=b6
aR=aP
ao:if z!=0{goto ap
}
aq:aS= *_i32(a,uint32(b)+96)
*_i32(a,uint32(aS)+16)=R
o=R+1
b7= *_i32(a,uint32(b)+100)
if uint32(b7)<=uint32(o){goto ar
}
aT=aS
as:cb=58
*_u8(a,uint32(o+aT+19))=uint8(cb)
aU= *_i32(a,uint32(b)+96)
*_i32(a,uint32(aU)+16)=o
aV= *_i32(a,uint32(d))
cc=Fn37997(m,aV)
a=m.M
V=o
A=cc
W=aV
aW=aU
goto af
am:aO= *_i32(a,uint32(O)+16)
P=aO+z
b3= *_i32(a,uint32(b)+100)
if uint32(P)<uint32(b3){R=P
aQ=aO
aR=O
goto ao
}
Q=P
goto an
ap:base.MemoryCopy(m,aQ+aR+20,N,z)
goto aq
ar:b8=Fn13743(m,b+96,o,0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(b)+96)
aT=ca
goto as
ae:aX=T
aY=S
Y=T
goto ah
ai:base.MemoryCopy(m,a0+a2+20,a1,Z)
goto aj
ak:a4= *_i32(a,uint32(d))
if a4!=0{goto at
}
au:a5= *_i32(a,uint32(d)+4)
if a5!=0{goto av
}
aw:a6= *_i32(a,uint32(d)+24)
if a6!=0{goto ax
}
ay:Fn11415(m,d)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto al
at:Fn11415(m,a4)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto au
av:Fn11415(m,a5)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
goto aw
ax:Fn13313(m,a6)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(d)+24)
Fn11415(m,cq)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto ay
t:a9=a8
goto u
v:q=ba
az:bb= *_i32(a,uint32(q)+8)
if bb==0{goto n
}
cD=Fn37990(m,bb,8941425)
a=m.M
if cD!=0{goto n
}
cE= *_i32(a,uint32(q)+36)
if 0|cE==0{ab=q
goto x
}
n:bc= *_i32(a,uint32(q)+24)
if bc!=0{q=bc
goto az
}
goto w
y:cF= *_i32(a,uint32(ab)+12)
r= *_i32(a,uint32(cF)+40)
bd=9437421
be=int32(*_u8(a,uint32(r)))
if be==0{goto aA
}
ac=r+1
g=bd
ad=41
s=be
aB:bf=int32(*_u8(a,uint32(g)))
if s!=bf{B=g
C=s
goto e
}
if bf==0{B=g
C=s
goto e
}
if ad==0{B=g
C=s
goto e
}
ae=1
bg=g+ae
bh=int32(*_u8(a,uint32(ac)))
if bh!=0{ac=ac+ae
g=bg
ad=ad-ae
s=bh
goto aB
}
B=bg
C=0
e:bi=B
bj=C
aC:cG=int32(*_u8(a,uint32(bi)))
if bj-cG==0{goto aD
}
bk=8856155
bl=int32(*_u8(a,uint32(r)))
if bl==0{goto aE
}
af=r+1
h=bk
ag=39
t=bl
aF:bm=int32(*_u8(a,uint32(h)))
if t!=bm{D=h
E=t
goto f
}
if bm==0{D=h
E=t
goto f
}
if ag==0{D=h
E=t
goto f
}
ah=1
bn=h+ah
bo=int32(*_u8(a,uint32(af)))
if bo!=0{af=af+ah
h=bn
ag=ag-ah
t=bo
goto aF
}
D=bn
E=0
f:bp=D
bq=E
aG:cH=int32(*_u8(a,uint32(bp)))
if bq-cH==0{goto aH
}
*_i32(a,uint32(b))=r
Fn13870(m,1,9569144,b)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto b
aA:bi=bd
bj=0
goto aC
aD: *_i32(a,uint32(l3)+8)=1
goto b
aE:bp=bk
bq=0
goto aG
aH: *_i32(a,uint32(l3)+8)=2
goto b
}
func Fn8606(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,av,l,h,aw,z,ax,A,B,i,ay,G,H,az,I,J int32
var aA,aB,aC,K,c,aD,aE,L,aF,d,N,aG,aH,e,q,aI int32
var aJ,aK,aL,O,aM,P,aN,t,Q,aO,aP,R,S,aQ,T,aR int32
var aS,aT,aU,aV,aW,U,aX,f,aY,aZ,u,V,W,a0,a1,n int32
var C,r,X,a2,Y,a3,o,D,a4,a5,a6,Z,E,aa,ab,ac int32
var a7,v,ad,ae,a8,b,a9,ba,af,bb,j,ag,ah,ai,bc,k int32
var g,bd,aj,be,ak,al,bf,s,bg,bh,bi,bj,bk,bl,bm,am int32
var bn,bo,bp,bq,br,bs,an,ao,p,w,ap,aq,ar,F,bt,bu int32
var bv,as,bw int32
var at,bx,x,by,bz,bA,bB,au int64
_,_=br,bu
y=0
av=m.G0
l=av-32
m.G0=l
h= *_i32(a,uint32(l0)+28)
aw=int32(*_u8(a,uint32(l0)+27))
if aw&8!=0{goto j
}
if h!=0{goto k
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
b:m.G0=l+32
return
j:z=0
Fn11503(m,10,h,z,z,z)
a=m.M
ax=m.ExcPending
if ax==0{goto b
}
c:return
k:A=l0+48
B=y
i=A
at=0
l:ay=int32(*_u8(a,uint32(i+8)))
if ay!=7{goto m
}
aE= *_i32(a,uint32(i))
bx=int64(*_u32(a,uint32(aE)+24))
x=at+bx
L=B+1
if h!=L{B=L
i=i+16
at=x
goto l
}
if 33554432<=uint64(x){goto n
}
d= *_i32(a,uint32(A))
if h!=2{goto d
}
N= *_i32(a,uint32(l0)+64)
aG= *_i32(a,uint32(d)+24)
if aG==0{goto o
}
aH= *_i32(a,uint32(N)+24)
if aH!=0{goto d
}
e=d
q=A
p:aI=int32(*_u8(a,uint32(e)+8))
if aI&4!=0{goto q
}
P= *_i32(a,uint32(e)+20)
if P!=0{goto r
}
s:aQ= *_i32(a,uint32(q)+4)
T= *_i32(a,uint32(q)+8)
*_i32(a,uint32(l1)+8)=T
*_i32(a,uint32(l1)+4)=aQ
*_i32(a,uint32(l1))=e
if T&65280==0{goto b
}
aR= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aR+1
goto b
m:G=int32(*_u8(a,uint32(i)+8))
if G==10{goto t
}
I=i
J=G
u:switch J&255-2{case 0:goto v
case 1:goto w
case 2:goto x
case 3:goto y
case 4:goto z
case 5:goto A
case 6:goto B
case 7:goto C
case 8,9,13,15:goto D
case 10:goto E
case 11:goto F
case 12:goto G
case 14:goto H
case 16:goto I
case 17:goto J
default:K=8793884
}
K:c=K
a: *_i32(a,uint32(l)+16)=c
Fn11510(m,B+1,8752040,l+16)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
goto b
I:K=8787396
goto K
w:c=8879606
goto a
v:c=8905609
goto a
D:base.Wasm_trap_unreachable()
for{}
J:c=8524527
goto a
H:c=9023364
goto a
G:c=9017202
goto a
A:c=8423666
goto a
F:c=8952703
goto a
E:c=8952984
goto a
C:c=8987399
goto a
z:c=8850815
goto a
y:c=8524692
goto a
x:c=8482294
goto a
B:aA= *_i32(a,uint32(I))
aB= *_i32(a,uint32(aA)+16)
aC= *_i32(a,uint32(aB)+4)
c=aC+20
goto a
t:H= *_i32(a,uint32(i))
az=int32(*_u8(a,uint32(H)+16))
I=H+8
J=az
goto u
n: *_i32(a,uint32(l))=33554432
Fn13876(m,0,8445622,l)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
goto b
d:aS=int32(*_u8(a,uint32(d)+8))
if aS&4!=0{goto L
}
b=Fn13257(m,base.I32_wrap_i64(x))
a=m.M
a9=m.ExcPending
if a9!=0{goto c
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=b
Fn13265(m,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto c
}
af= *_i32(a,uint32(d)+20)
if af==0{p=b
w=y
goto e
}
bb= *_i32(a,uint32(d)+16)
j=bb
ag=af<<5
M:ah=int32(*_u8(a,uint32(j+8)))
if ah==0{goto g
}
if ah!=10{k=j
goto h
}
ai= *_i32(a,uint32(j))
bc= *_i32(a,uint32(ai))
if bc!=1{k=j
goto h
}
k=ai+8
h:g= *_i32(a,uint32(j+24))
bd=int32(*_u8(a,uint32(k)+9))
if bd!=0{goto N
}
O:if g!=0{goto P
}
br=Fn13302(m,b,k)
a=m.M
bs=m.ExcPending
if bs!=0{goto c
}
g:an=32
ao=ag-an
if ao!=0{j=j+an
ag=ao
goto M
}
p=b
w=y
e:if h!=1{goto Q
}
R:if w==0{goto b
}
bw= *_i32(a,uint32(p))
*_i32(a,uint32(p))=bw+1
goto b
o:e=N
q=l0- -64
goto p
q:aJ= *_i32(a,uint32(e)+20)
aK= *_i32(a,uint32(e)+24)
if aJ!=aK{goto d
}
aL= *_i32(a,uint32(q)+4)
O= *_i32(a,uint32(q)+8)
*_i32(a,uint32(l1)+8)=O
*_i32(a,uint32(l1)+4)=aL
*_i32(a,uint32(l1))=e
if O&65280==0{goto b
}
aM= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aM+1
goto b
r:aN= *_i32(a,uint32(e)+16)
t=aN+24
Q=P<<5
S:aO=int32(*_u8(a,uint32(t-16)))
if aO!=0{goto T
}
U:R=32
S=Q-R
if S!=0{t=t+R
Q=S
goto S
}
goto s
T:aP= *_i32(a,uint32(t))
if aP==0{goto d
}
goto U
L:aT= *_i32(a,uint32(d)+20)
aU= *_i32(a,uint32(d)+24)
if aT!=aU{goto f
}
aV=int32(*_u8(a,uint32(l0)+57))
if aV==0{goto f
}
aW=int32(*_u8(a,uint32(d)+4))
if aW&192!=0{goto f
}
U=1
aX= *_i32(a,uint32(d))
if aX==U{*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
p=d
w=U
goto e
}
f:f=Fn13257(m,base.I32_wrap_i64(x))
a=m.M
aY=m.ExcPending
if aY!=0{goto c
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
Fn13263(m,f)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto c
}
u= *_i32(a,uint32(f)+20)
V= *_i32(a,uint32(d)+20)
if V!=0{goto V
}
v=u
ad=u
W: *_i32(a,uint32(f)+20)=v
ae=0
*_i32(a,uint32(f)+32)=ae
*_i64(a,uint32(f)+40)=base.I64_extend_i32_u(v)
a8= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=a8+(v-ad)
p=f
w=ae
goto e
V:W=4
a0= *_i32(a,uint32(d)+16)
a1= *_i32(a,uint32(f)+16)
n=a0
C=u
r=a1+u<<(uint(W)%32)
X=V<<(uint(W)%32)
X:a2=int32(*_u8(a,uint32(n+8)))
switch a2{case 0:E=C
aa=r
goto Y
default:case 10:goto Z
}
o=n
i:D= *_i32(a,uint32(o))
a4=int32(*_u8(a,uint32(o)+9))
if a4!=0{goto aa
}
Z=D
ab:by= *_i64(a,uint32(o)+4)
*_i64(a,uint32(r)+4)=by
*_i32(a,uint32(r))=Z
E=C+1
aa=r+16
Y:ab=16
ac=X-ab
if ac!=0{n=n+ab
C=E
r=aa
X=ac
goto X
}
a7= *_i32(a,uint32(f)+20)
v=E
ad=a7
goto W
Z:Y= *_i32(a,uint32(n))
a3= *_i32(a,uint32(Y))
if a3!=1{o=n
goto i
}
o=Y+8
goto i
aa:a5= *_i32(a,uint32(D))
*_i32(a,uint32(D))=a5+1
a6= *_i32(a,uint32(o))
Z=a6
goto ab
N:aj= *_i32(a,uint32(k))
be= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=be+1
goto O
P:ak= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ak+1
bz= *_i64(a,uint32(k))
al=ak<<5
bf= *_i32(a,uint32(b)+16)
s=al+bf
bg= *_i32(a,uint32(k)+8)
*_i32(a,uint32(s)+8)=bg
*_i64(a,uint32(s))=bz
bh=int32(*_u8(a,uint32(g)+4))
if bh&64!=0{goto ac
}
bi= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=bi& -17
bj=int32(*_u8(a,uint32(g)+4))
if bj&64==0{goto ad
}
ae:bA= *_i64(a,uint32(g)+8)
if bA==0{bl= *_i32(a,uint32(g)+16)
bB=Fn13773(m,g+20,bl)
a=m.M
*_i64(a,uint32(g)+8)=bB
}
ac: *_i32(a,uint32(s)+24)=g
au= *_i64(a,uint32(g)+8)
*_i64(a,uint32(s)+16)=au
bm= *_i32(a,uint32(b)+12)
am=(bm|base.I32_wrap_i64(au))<<2
bn= *_i32(a,uint32(b)+16)
bo= *_i32(a,uint32(am+bn))
*_i32(a,uint32(s)+12)=bo
bp= *_i32(a,uint32(b)+16)
*_i32(a,uint32(bp+am))=al
bq= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=bq+1
goto g
ad:bk= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bk+1
goto ae
Q:ap=2
if uint32(h)<=uint32(ap){goto af
}
aq=h
ag:ar=aq-1
F=l0- -64
ah:bt= *_i32(a,uint32(F))
bu=Fn8603(m,p,bt)
a=m.M
bv=m.ExcPending
if bv!=0{goto c
}
as=ar-1
if as!=0{ar=as
F=F+16
goto ah
}
goto R
af:aq=ap
goto ag
}
func Fn9197(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,f,L,av,B,aw,ax,N,O,ay,g,y,C,D int32
var P,Q,R,az,S,z,E,aA,T,aB,aC,U,V,W,X,h int32
var i,j,k,aD,l,Y,aE,F,G,Z,aa,ab,ac,H,ad,n int32
var o,aF,aG,aH,aI,aJ,ae,af,aK,p,aL,aM,q,aN,aO,aP int32
var aQ,aR,ag,aS,ah,I,r,aT,aU,aV,s,aW,aX,aY,aZ,a0 int32
var ai,a1,t,a2,a3,u,a4,aj,ak,a5,a6,a7,al,a8,am,a9 int32
var v,ba,bb,bc,e,w,bd,be,bf,an,bg,ao,bh,bi,ap,bj int32
var x,bk,bl,aq,bm,bn,bo,bp int32
var J,bq,ar,K,A float64
var br,bs,as,at,au,bt,bu int64
_=aO
c=0
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b)+44)=c
*_i64(a,uint32(b)+32)=4
*_i32(a,uint32(b)+28)=c
f= *_i32(a,uint32(l0)+28)
if uint32(f-7)<=4294967289{goto t
}
B=l0+48
aw=int32(*_u8(a,uint32(l0)+56))
if aw==6{goto u
}
N=1
O=Fn11520(m,B,N)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if O!=0{g=O
goto k
}
h=B
i=9
j=4
k=N
c:Fn11503(m,i,k,0,j,h)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e:m.G0=b- -64
return
l:Fn11185(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if H!=0{goto v
}
aJ=int32(*_u8(a,uint32(b)+32))
if aJ&16!=0{p=0
goto f
}
ae= *(*int32)(unsafe.Add(a,_consts[38]))
if ae!=0{p=ae
goto f
}
af=Fn11243(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[38]))=af
p=af
f:aL=int32(*_u8(a,uint32(b)+32))
if aL&1==0{goto g
}
aM= *_i32(a,uint32(g)+16)
q=Fn11204(m,g+20,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+16)=q+20
aO=Fn13850(m,d+-20,0,8607115,d+-48)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=int32(*_u8(a,uint32(q)+4))
if aQ&64!=0{goto g
}
aR= *_i32(a,uint32(q))
ag=aR-1
*_i32(a,uint32(q))=ag
if ag!=0{goto g
}
Fn11415(m,q)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
g:ah=0
if base.F64_lt(A,float64(0))!=0{I=ah
goto m
}
if base.F64_ge(A,float64(1.844674407370955e+13))!=0{I=ah
goto m
}
as=base.I64_trunc_sat_f64_u(base.F64_mul(A,float64(1e+06)))
at=1000000
au=base.I64_div_u_s(as,at)
*_i64(a,uint32(b)+48)=au
*_i64(a,uint32(b)+56)=as-au*at
I=d+ -16
m:if n==0{goto n
}
r= *_i32(a,uint32(n))
aT= *_i32(a,uint32(r)+24)
if aT!=0{goto w
}
Fn13804(m,r+8)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(r)+16)=4
*_i64(a,uint32(r)+8)=0
n:if o==0{goto o
}
s= *_i32(a,uint32(o))
aW= *_i32(a,uint32(s)+24)
if aW!=0{goto x
}
Fn13804(m,s+8)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(s)+16)=6
aZ= *(*int32)(unsafe.Add(a,_consts[39]))
*_i32(a,uint32(s)+8)=aZ
o:a0= *_i32(a,uint32(g)+16)
ai= *_i32(a,uint32(b)+32)
a1= *_i32(a,uint32(b)+44)
t=Fn11253(m,g+20,a0,8,int32(uint32(ai)>>1)&2|ai<<3&16,a1,I,p,d+-36,d+-24)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn11186(m,p)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if t!=0{goto h
}
u=Fn9324(m,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b))=u
aj= *_i32(a,uint32(b)+28)
if aj!=0{goto y
}
ak=8646096
z: *_i32(a,uint32(b)+4)=ak
Fn10898(m,0,2,9521841,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=int32(*_u8(a,uint32(u)+4))
if a6&64!=0{goto h
}
a7= *_i32(a,uint32(u))
al=a7-1
*_i32(a,uint32(u))=al
if al!=0{goto h
}
Fn11415(m,u)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
h:am= *_i32(a,uint32(b)+44)
if am!=0{goto A
}
B:if t==0{goto C
}
x= *_i32(a,uint32(b)+28)
if x==0{goto i
}
bk=int32(*_u8(a,uint32(x)+4))
if bk&64!=0{goto i
}
bl= *_i32(a,uint32(x))
aq=bl-1
*_i32(a,uint32(x))=aq
if aq!=0{goto i
}
Fn11415(m,x)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
i:bn= *_i32(a,uint32(t)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=bn
bo=int32(*_u16(a,uint32(t)+80))
bp=bo|16
*_u16(a,uint32(t)+80)=uint16(bp)
goto e
p:bs= *(*int64)(unsafe.Add(a,_consts[40]))
H=Z
ad=ac
A=base.F64_convert_i64_s(bs)
n=aa
o=ab
goto l
j: *_i32(a,uint32(l1)+8)=2
Z=c
aa=F
ab=G
ac=l1+8
goto p
d: *_i32(a,uint32(l1)+8)=2
Y=l1+8
if S!=0{Z=l
aa=y
ab=C
ac=Y
goto p
}
if uint64(base.I64_reinterpret_f64(K)<<1)<18437736874454810624{H=l
ad=Y
A=K
n=y
o=C
goto l
}
Fn11511(m,4,8884188,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto e
t:L=1
Fn11502(m,L,6)
a=m.M
av=m.ExcPending
if av==0{h=c
i=L
j=c
k=c
goto c
}
a:return
k:if f==1{F=c
G=c
goto j
}
y=l0- -64
if uint32(f)<3{F=y
G=c
goto j
}
C=l0+80
if f==3{F=y
G=C
goto j
}
D=l0+96
P=int32(*_u8(a,uint32(l0)+104))
if P!=5{goto D
}
bq= *_f64(a,uint32(D))
ar=bq
E:K=ar
S=0
F:z=0
if uint32(f)<5{l=z
goto d
}
E=l0+112
aA=int32(*_u8(a,uint32(l0)+120))
if aA==4{goto G
}
T=5
aB=Fn11526(m,E,d+-32,T)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto q
}
h=E
i=9
j=z
k=T
goto c
u:ax= *_i32(a,uint32(B))
g=ax
goto k
D:Q=1
if P==Q{K=float64(0)
S=Q
goto F
}
R=4
J=Fn11529(m,D,R)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if base.F64_eq(J,J)!=0{ar=J
goto E
}
h=D
i=9
j=21
k=R
goto c
q:U=6
if f!=U{l=z
goto d
}
V=l0+128
W=9
X=int32(*_u8(a,uint32(l0)+136))
if X==W{goto H
}
if X==1{l=z
goto d
}
h=V
i=W
j=15
k=U
goto c
G:br= *_i64(a,uint32(E))
*_i64(a,uint32(b)+32)=br
goto q
H:l=V
goto d
v:aG= *(*int32)(unsafe.Add(a,_consts[41]))
aH=Fn13505(m,H,8450230,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
p=aH
goto f
w:Fn11616(m,r,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto n
x:Fn11618(m,s)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto o
y:ak=aj+20
goto z
A:Fn11415(m,am)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto B
C:if n==0{goto r
}
v= *_i32(a,uint32(n))
ba= *_i32(a,uint32(v)+24)
if ba!=0{goto I
}
Fn13804(m,v+8)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(v)+16)=4
bu=int64(*_i32(a,uint32(b)+40))
*_i64(a,uint32(v)+8)=bu
r:e= *_i32(a,uint32(b)+28)
if o==0{goto s
}
if e==0{goto s
}
w= *_i32(a,uint32(o))
bd= *_i32(a,uint32(w)+24)
if bd!=0{goto J
}
Fn13804(m,w+8)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
an= *_i32(a,uint32(b)+28)
*_i32(a,uint32(w)+8)=an
bg= *_i32(a,uint32(an)+4)
if bg&64!=0{goto K
}
ao=262
L: *_i32(a,uint32(w)+16)=ao
b: *_i32(a,uint32(ad))=2
goto e
I:bt=int64(*_i32(a,uint32(b)+40))
Fn11616(m,v,bt)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto r
s:if e==0{goto b
}
bh=int32(*_u8(a,uint32(e)+4))
if bh&64!=0{goto b
}
bi= *_i32(a,uint32(e))
ap=bi-1
*_i32(a,uint32(e))=ap
if ap!=0{goto b
}
Fn11415(m,e)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto b
J:Fn11619(m,w,e)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
K:ao=6
goto L
}
func Fn9814(m*base.Module)int32{a:=m.M
var R,S,T,j,U,V,W,X,Y,Z,aa,q,b,r,ab,s int32
var ac,c,t,ad,u,ae,af,k,ag,ah,ai,aj,ak,al,am,d int32
var v,an,w,ao,x,e,y,ap,z,aq,ar,as,A,B,at,l int32
var au,av,C,aw,ax,D,ay,az,n,aA,aB,E,o,F,G,aC int32
var aD,aE,H,I,aF,aG,aH,aI,aJ,f,J,aK,K,aL,L,aM int32
var aN,aO,aP,aQ,aR,p,aS,aT,aU,aV,aW,g,aX,aY,aZ,a0 int32
var N,a1,a2,a3,a4,a5,a6,a7,O,a8,a9,ba,h,bb,P,Q int32
var i,bc,bd,be,bf,bg int32
var bh int64
_,_,_,_,_=aj,am,a3,a6,a9
R=m.G0
S=m.G4
if R-S<65536{goto g
}
T=m.G0
m.G0=T-32
j= *(*int32)(unsafe.Add(a,_consts[42]))
if j!=0{goto h
}
i:bg=m.G0
m.G0=bg+32
return 0
g:base.Wasm_trap_unreachable()
for{}
h:if j&2!=0{goto j
}
k=j
k:if k&4!=0{goto l
}
l=k
m:if l&1!=0{goto n
}
n=l
o:if n&16!=0{goto p
}
E=n
q:if E&32!=0{goto r
}
s:aH= *(*int32)(unsafe.Add(a,_consts[46]))
Fn9893(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=0
*(*uint8)(unsafe.Add(a,_consts[47]))=uint8(aJ)
*(*int64)(unsafe.Add(a,_consts[48]))=0
f= *(*int32)(unsafe.Add(a,_consts[49]))
if f!=0{goto t
}
u:L= *(*int32)(unsafe.Add(a,_consts[50]))
if L!=0{goto v
}
w:aM= *(*int32)(unsafe.Add(a,_consts[51]))
Fn9926(m,aM,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[52]))
Fn9926(m,aO,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *(*int32)(unsafe.Add(a,_consts[53]))
Fn9926(m,aQ,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
p=0
*(*int32)(unsafe.Add(a,_consts[51]))=p
*(*int32)(unsafe.Add(a,_consts[53]))=p
aS= *(*int32)(unsafe.Add(a,_consts[54]))
Fn9926(m,aS,p)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[54]))=0
aU= *(*int32)(unsafe.Add(a,_consts[55]))
Fn9893(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=m.G0
g=aW-16
m.G0=g
aX= *(*int32)(unsafe.Add(a,_consts[56]))
if aX!=0{goto x
}
y:m.G0=g+16
h= *(*int32)(unsafe.Add(a,_consts[57]))
bb= *_i32(a,uint32(h)+12)
P=bb-1
*_i32(a,uint32(h)+12)=P
if P==0{goto z
}
A: *(*int32)(unsafe.Add(a,_consts[57]))=0
i= *(*int32)(unsafe.Add(a,_consts[58]))
if i!=0{goto B
}
C:goto i
j:U=0
*(*uint8)(unsafe.Add(a,_consts[43]))=uint8(U)
V= *(*int32)(unsafe.Add(a,_consts[44]))
Fn9893(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[44]))=0
X= *(*int32)(unsafe.Add(a,_consts[45]))
Fn9893(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[45]))=0
Z= *(*int32)(unsafe.Add(a,_consts[59]))
Fn9893(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[59]))=0
q= *(*int32)(unsafe.Add(a,_consts[60]))
if q!=0{goto D
}
E:b= *(*int32)(unsafe.Add(a,_consts[61]))
if b!=0{goto F
}
G:c= *(*int32)(unsafe.Add(a,_consts[62]))
if c!=0{goto H
}
I:af= *(*int32)(unsafe.Add(a,_consts[42]))
k=af
goto k
a:return 0
D:Fn38023(m,q)
a=m.M
*(*int64)(unsafe.Add(a,_consts[63]))=0
goto E
F:r= *_i32(a,uint32(b)+4)
if r&64!=0{goto c
}
ab= *_i32(a,uint32(b))
s=ab-1
*_i32(a,uint32(b))=s
if s!=0{goto c
}
if r&128!=0{goto J
}
Fn11415(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c: *(*int32)(unsafe.Add(a,_consts[61]))=0
goto G
J:Fn38023(m,b)
a=m.M
goto c
H:t= *_i32(a,uint32(c)+4)
if t&64!=0{goto d
}
ad= *_i32(a,uint32(c))
u=ad-1
*_i32(a,uint32(c))=u
if u!=0{goto d
}
if t&128!=0{goto K
}
Fn11415(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[62]))=0
goto I
K:Fn38023(m,c)
a=m.M
goto d
l:ag=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if ag==1{goto L
}
M:d= *(*int32)(unsafe.Add(a,_consts[65]))
if d==0{goto b
}
v= *_i32(a,uint32(d)+4)
if v&64!=0{goto b
}
an= *_i32(a,uint32(d))
w=an-1
*_i32(a,uint32(d))=w
if w!=0{goto b
}
if v&128!=0{goto N
}
Fn11415(m,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:x= *(*int32)(unsafe.Add(a,_consts[66]))
if x!=0{goto O
}
P:e= *(*int32)(unsafe.Add(a,_consts[67]))
if e!=0{goto Q
}
R:ar= *(*int32)(unsafe.Add(a,_consts[68]))
Fn9893(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[68]))=0
A= *(*int32)(unsafe.Add(a,_consts[69]))
if A!=0{goto S
}
T:B= *(*int32)(unsafe.Add(a,_consts[70]))
if B!=0{goto U
}
V:at= *(*int32)(unsafe.Add(a,_consts[42]))
l=at
goto m
L:ah= *(*int32)(unsafe.Add(a,_consts[71]))
ai= *_i32(a,uint32(ah)+4)
aj=m.T0[ai].(func(*base.Module,int32)int32)(m,28082012)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[72]))
am=Fn14042(m,al)
a=m.M
goto M
N:Fn38023(m,d)
a=m.M
goto b
O:Fn38023(m,x)
a=m.M
*(*int32)(unsafe.Add(a,_consts[66]))=0
goto P
Q:y= *_i32(a,uint32(e)+4)
if y&64!=0{goto e
}
ap= *_i32(a,uint32(e))
z=ap-1
*_i32(a,uint32(e))=z
if z!=0{goto e
}
if y&128!=0{goto W
}
Fn11415(m,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e: *(*int32)(unsafe.Add(a,_consts[67]))=0
goto R
W:Fn38023(m,e)
a=m.M
goto e
S:Fn38023(m,A)
a=m.M
*(*int32)(unsafe.Add(a,_consts[69]))=0
goto T
U:Fn38023(m,B)
a=m.M
*(*int32)(unsafe.Add(a,_consts[70]))=0
goto V
n:au= *(*int32)(unsafe.Add(a,_consts[73]))
Fn9926(m,au,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
C=0
*(*int32)(unsafe.Add(a,_consts[73]))=C
aw= *(*int32)(unsafe.Add(a,_consts[74]))
Fn9926(m,aw,C)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[74]))=0
D= *(*int32)(unsafe.Add(a,_consts[75]))
if D!=0{goto X
}
Y:az= *(*int32)(unsafe.Add(a,_consts[42]))
n=az
goto o
X:Fn9893(m,D)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[75]))=0
goto Y
p:Fn10175(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *(*int32)(unsafe.Add(a,_consts[42]))
E=aB
goto q
r:o= *(*int32)(unsafe.Add(a,_consts[76]))
if o!=0{goto Z
}
aa: *(*int32)(unsafe.Add(a,_consts[76]))=0
goto s
Z:F= *(*int32)(unsafe.Add(a,_consts[77]))
G= *_i32(a,uint32(F)+12)
if G!=0{goto ab
}
H=F
I=o
ac:aF= *_i32(a,uint32(H)+4)
m.T0[aF].(func(*base.Module,int32))(m,I)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto aa
ab:m.T0[G].(func(*base.Module,int32))(m,o)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[77]))
aE= *(*int32)(unsafe.Add(a,_consts[76]))
H=aD
I=aE
goto ac
t:J= *_i32(a,uint32(f)+4)
if J&64!=0{goto f
}
aK= *_i32(a,uint32(f))
K=aK-1
*_i32(a,uint32(f))=K
if K!=0{goto f
}
if J&128!=0{goto ad
}
Fn11415(m,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
f: *(*int32)(unsafe.Add(a,_consts[49]))=0
goto u
ad:Fn38023(m,f)
a=m.M
goto f
v:Fn38023(m,L)
a=m.M
*(*int32)(unsafe.Add(a,_consts[50]))=0
goto w
x:aY=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
if aY==1{goto ae
}
af:O= *(*int32)(unsafe.Add(a,_consts[79]))
if O!=0{goto ag
}
ah:a8= *(*int32)(unsafe.Add(a,_consts[56]))
a9=Fn37923(m,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[56]))=0
goto y
ae:aZ=Fn14000(m)
a=m.M
bh=Fn9959(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
N=Fn9960(m,bh)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i64(a,uint32(g))=base.I64_extend_i32_s(aZ)
*_i32(a,uint32(g)+8)=N
a2= *(*int32)(unsafe.Add(a,_consts[56]))
a3=Fn37939(m,a2,9836302,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *(*int32)(unsafe.Add(a,_consts[56]))
a6=Fn37926(m,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn38023(m,N)
a=m.M
goto af
ag:Fn38023(m,O)
a=m.M
*(*int32)(unsafe.Add(a,_consts[79]))=0
goto ah
z:Q= *_i32(a,uint32(h)+8)
if Q!=0{goto ai
}
aj:Fn38023(m,h)
a=m.M
goto A
ai:Fn38023(m,Q)
a=m.M
goto aj
B:bc= *_i32(a,uint32(i))
Fn9893(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(i)+4)
Fn9893(m,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn38023(m,i)
a=m.M
goto C
}
func Fn9851(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ct,cu,cv,cw,c,cx,cy,cz,cA,cB,D,E,cC,F,cD,aI int32
var v,G,cE,cF,aJ,cG,cH,aK,cI,cJ,aL,H,I,cK,cL,aM int32
var J,aN,aO,aP,cM,cN,w,cO,aQ,cP,cQ,x,aR,cR,aS,cS int32
var cT,aT,aU,cU,cV,aV,cW,k,cX,l,K,h,L,aW,N,cY int32
var aX,aY,aZ,cZ,c0,c1,c2,c3,c4,O,y,a0,P,c5,a1,Q int32
var n,a2,c6,c7,c8,a3,c9,da,db,a4,R,z,dc,dd,de,df int32
var b,S,T,dg,U,dh,a5,A,V,di,dj,g,dk,dl,dm,dn int32
var o,a6,W,a7,a8,X,a9,ba,do,bb,dp,dq,dr,Y,bc,bd int32
var Z,ds,aa,dt,be,du,ab,bf,dv,bg,ac,bh,dw,dx,bi,dy int32
var dz,bj,dA,dB,bk,ad,ae,dC,dD,bl,af,bm,bn,bo,dE,dF int32
var i,dG,p,bp,dH,dI,B,bq,dJ,f,dK,dL,br,dM,dN,dO int32
var dP,dQ,q,bs,ag,bt,bu,ah,bv,bw,dR,bx,dS,dT,dU,ai int32
var by,bz,aj,dV,ak,dW,bA,dX,al,bB,dY,bC,am,bD,dZ,d0 int32
var bE,d1,d2,bF,bG,d3,bH,C,bI,d4,bJ,j,d,d5,d6,bK int32
var d7,d8,d9,ea,eb,r,bL,an,bM,bN,ao,bO,bP,ec,bQ,ed int32
var ee,ef,ap,bR,bS,aq,eg,ar,eh,bT,ei,as,bU,ej,bV,at int32
var bW,ek,el,bX,em,en,eo,s,e,ep,eq,bY,er,es,et,eu int32
var ev,t,bZ,au,b0,b1,av,b2,b3,ew,b4,ex,ey,ez,aw,b5 int32
var b6,ax,eA,ay,eB,b7,eC,az,b8,eD,b9,aA,ca,eE,eF,cb int32
var eG,eH,cc,cd,ce,eI,eJ,cf,eK,eL,eM,u,cg,aB,ch,ci int32
var aC,cj,ck,eN,cl,eO,eP,eQ,aD,cm,cn,aE,eR,aF,eS,co int32
var eT,aG,cp,eU,cq,aH,cr,eV,eW,cs,eX,eY,eZ,e0,e1,e2 int32
var e3,e4,e5 int32
_,_=de,e3
ct=m.G0
cu=m.G4
if ct-cu<65536{goto o
}
cv=m.G0
m.G0=cv-32
cw= *(*int32)(unsafe.Add(a,_consts[80]))
c=m.T0[cw].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if c!=0{goto p
}
q:e5=m.G0
m.G0=e5+32
return c
o:base.Wasm_trap_unreachable()
for{}
a:return 0
p:cy=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if cy!=1{goto f
}
cz=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if cz&1==0{goto f
}
cA=int32(*_u8(a,uint32(c)+7))
if cA&2==0{goto f
}
Fn10024(m,c)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[82]))
E= *_i32(a,uint32(D)+20)
if E!=0{goto r
}
aL=0
s: *(*int32)(unsafe.Add(a,_consts[83]))=aL
H= *(*int32)(unsafe.Add(a,_consts[84]))
I= *_i32(a,uint32(H)+20)
if I!=0{goto t
}
aV=0
u: *(*int32)(unsafe.Add(a,_consts[85]))=aV
f:cW=m.G0
k=cW-16
m.G0=k
cX=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if cX&4==0{goto g
}
l= *(*int32)(unsafe.Add(a,_consts[68]))
if l==0{goto g
}
K= *_i32(a,uint32(c)+104)
h=K+20
L= *_i32(a,uint32(K)+16)
if h!=0{goto v
}
c2= *_i32(a,uint32(l))
c3= *_i32(a,uint32(l)+12)
c4=base.I32_rem_u_s(int32(-1237862857),c3)
O=0
y=0
a0=c2+c4<<2
w:P=0
c5= *_i32(a,uint32(a0))
a1= *_i32(a,uint32(c5))
if a1==P{R=P
goto j
}
Q=a1
x:n= *_i32(a,uint32(Q))
a2= *_i32(a,uint32(n)+12)
if h==0{goto y
}
if a2==1{goto b
}
c7= *_i32(a,uint32(n)+8)
if O!=c7{goto b
}
c8=int32(*_u8(a,uint32(y)))
a3= *_i32(a,uint32(n)+4)
c9=int32(*_u8(a,uint32(a3)))
if c8!=c9{goto b
}
da=Fn37983(m,y,a3,O)
a=m.M
if da!=0{goto b
}
z:db= *_i32(a,uint32(n))
*_i32(a,uint32(k+12))=db
R=1
j:if R==0{goto A
}
B:b= *_i32(a,uint32(k)+12)
S= *(*int32)(unsafe.Add(a,_consts[82]))
T= *_i32(a,uint32(S)+20)
if T!=0{goto C
}
bk=0
D: *(*int32)(unsafe.Add(a,_consts[86]))=bk
ad= *(*int32)(unsafe.Add(a,_consts[84]))
ae= *_i32(a,uint32(ad)+20)
if ae!=0{goto E
}
cf=0
F: *(*int32)(unsafe.Add(a,_consts[87]))=cf
eK=m.G0
eL=m.G4
if eK-eL<65536{goto G
}
eM=m.G0
m.G0=eM-32
u=Fn38022(m,16)
a=m.M
cg= *_i32(a,uint32(c)+108)
*_i32(a,uint32(u))=cg
aB= *_i32(a,uint32(c)+112)
*_i32(a,uint32(u)+4)=aB
*_i32(a,uint32(u)+8)=aB-cg
ch=Fn9934(m,aB+1)
a=m.M
ci= *_i32(a,uint32(c)+64)
if ci!=0{goto H
}
I: *_i32(a,uint32(u)+12)=ch
cn= *_i32(a,uint32(b))
aE= *_i32(a,uint32(b)+4)
if uint32(cn)<uint32(aE){goto J
}
if aE!=0{goto K
}
aF=16
L: *_i32(a,uint32(b)+4)=aF
eS= *_i32(a,uint32(b)+8)
co=Fn38025(m,eS,aF<<2)
a=m.M
*_i32(a,uint32(b)+8)=co
eT= *_i32(a,uint32(b))
aG=eT
cp=co
M: *_i32(a,uint32(b))=aG+1
*_i32(a,uint32(cp+aG<<2))=u
eU= *_i32(a,uint32(c)+120)
if eU!=0{goto N
}
k:eY=m.G0
m.G0=eY+32
eZ=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if eZ!=1{goto g
}
e0= *_i32(a,uint32(c)+104)
e1= *(*int32)(unsafe.Add(a,_consts[71]))
e2= *_i32(a,uint32(e1)+20)
e3=m.T0[e2].(func(*base.Module,int32,int32)int32)(m,28082012,e0)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
g:m.G0=k+16
goto q
r:cC= *_i32(a,uint32(D)+8)
F=cC<<2&16
cD= *_i32(a,uint32(D)+16)
aI=32
v=cD+((aI-F)*E+F)-aI
G=E
O:cE=int32(*_u8(a,uint32(v+8)))
if cE==0{goto l
}
cF= *(*int32)(unsafe.Add(a,_consts[83]))
if G==cF{goto P
}
aJ= *_i32(a,uint32(v))
cG=int32(*_u8(a,uint32(aJ)))
if cG!=2{goto l
}
Fn10024(m,aJ)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
l:aK=G-1
if aK!=0{v=v+(F| -32)
G=aK
goto O
}
P:cI= *(*int32)(unsafe.Add(a,_consts[82]))
cJ= *_i32(a,uint32(cI)+20)
aL=cJ
goto s
t:cK= *_i32(a,uint32(H)+16)
cL= *_i32(a,uint32(H)+8)
aM=cL<<2&16
J=I
aN=cK+(32-aM)*I
Q:aO=aN+aM
aP=aO-32
cM=int32(*_u8(a,uint32(aO-24)))
if cM==0{goto h
}
cN= *(*int32)(unsafe.Add(a,_consts[85]))
if J==cN{goto R
}
w= *_i32(a,uint32(aP))
cO=int32(*_u8(a,uint32(w)))
if cO!=2{goto h
}
aQ= *_i32(a,uint32(w)+68)
if aQ==0{goto h
}
cP= *_i32(a,uint32(w)+56)
cQ= *_i32(a,uint32(w)+64)
x=cQ
aR=aQ
S:cR=int32(*_u8(a,uint32(x+8)))
if cR==0{goto m
}
aS= *_i32(a,uint32(x))
cS=int32(*_u8(a,uint32(aS)))
if cS!=2{goto m
}
Fn10024(m,aS)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
m:aT=aR-1
if aT!=0{x=x+(32-cP<<2&16)
aR=aT
goto S
}
h:aU=J-1
if aU!=0{J=aU
aN=aP
goto Q
}
R:cU= *(*int32)(unsafe.Add(a,_consts[84]))
cV= *_i32(a,uint32(cU)+20)
aV=cV
goto u
v:if L==0{goto T
}
aW=5381
N=h
U:cY=int32(*_i8(a,uint32(N)))
aX=cY^aW*33
aY=N+1
if uint32(aY)<uint32(h+L){aW=aX
N=aY
goto U
}
aZ=aX
V:cZ= *_i32(a,uint32(l))
c0= *_i32(a,uint32(l)+12)
c1=base.I32_rem_u_s(aZ,c0)
O=L
y=h
a0=cZ+c1<<2
goto w
T:aZ=5381
goto V
W:R=P
goto j
b:a4= *_i32(a,uint32(Q)+8)
if a4!=0{Q=a4
goto x
}
goto W
y:if a2==0{goto b
}
c6= *_i32(a,uint32(n)+4)
if c6==y{goto z
}
goto b
A:z=Fn38022(m,12)
a=m.M
*_i32(a,uint32(z)+8)=0
*_i64(a,uint32(z))=0
*_i32(a,uint32(k)+12)=z
dc= *(*int32)(unsafe.Add(a,_consts[68]))
dd= *_i32(a,uint32(K)+16)
de=Fn9887(m,dc,h,dd,z)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
goto B
C:dg= *_i32(a,uint32(S)+8)
U=dg<<2&16
dh= *_i32(a,uint32(S)+16)
a5=32
A=dh+((a5-U)*T+U)-a5
V=T
X:di=int32(*_u8(a,uint32(A+8)))
if di==0{goto n
}
dj= *(*int32)(unsafe.Add(a,_consts[86]))
if V==dj{goto Y
}
g= *_i32(a,uint32(A))
dk=int32(*_u8(a,uint32(g)))
if dk==1{goto n
}
dl=m.G0
dm=m.G4
if dl-dm<65536{goto Z
}
dn=m.G0
m.G0=dn-32
o=Fn38022(m,16)
a=m.M
a6= *_i32(a,uint32(g)+108)
*_i32(a,uint32(o))=a6
W= *_i32(a,uint32(g)+112)
*_i32(a,uint32(o)+4)=W
*_i32(a,uint32(o)+8)=W-a6
a7=Fn9934(m,W+1)
a=m.M
a8= *_i32(a,uint32(g)+64)
if a8!=0{goto aa
}
ab: *_i32(a,uint32(o)+12)=a7
bd= *_i32(a,uint32(b))
Z= *_i32(a,uint32(b)+4)
if uint32(bd)<uint32(Z){goto ac
}
if Z!=0{goto ad
}
aa=16
ae: *_i32(a,uint32(b)+4)=aa
dt= *_i32(a,uint32(b)+8)
be=Fn38025(m,dt,aa<<2)
a=m.M
*_i32(a,uint32(b)+8)=be
du= *_i32(a,uint32(b))
ab=du
bf=be
af: *_i32(a,uint32(b))=ab+1
*_i32(a,uint32(bf+ab<<2))=o
dv= *_i32(a,uint32(g)+120)
if dv!=0{goto ag
}
ah:dz=m.G0
m.G0=dz+32
n:bj=V-1
if bj!=0{A=A+(U| -32)
V=bj
goto X
}
Y:dA= *(*int32)(unsafe.Add(a,_consts[82]))
dB= *_i32(a,uint32(dA)+20)
bk=dB
goto D
Z:base.Wasm_trap_unreachable()
for{}
aa:X=20
a9=0
ba=a8
ai:do= *_i32(a,uint32(g)+68)
bb=do+X
dp=int32(*_u8(a,uint32(bb+4)))
if dp==101{goto aj
}
Y=ba
ak:bc=a9+1
if uint32(bc)<uint32(Y){X=X+28
a9=bc
ba=Y
goto ai
}
goto ab
aj:dq= *_i32(a,uint32(bb))
Fn9936(m,a7,dq)
a=m.M
dr= *_i32(a,uint32(g)+64)
Y=dr
goto ak
ac:ds= *_i32(a,uint32(b)+8)
ab=bd
bf=ds
goto af
ad:aa=Z<<1
goto ae
ag:bg=0
ac=bg
bh=bg
al:dw= *_i32(a,uint32(g)+128)
dx= *_i32(a,uint32(dw+ac))
Fn10059(m,b,dx)
a=m.M
bi=bh+1
dy= *_i32(a,uint32(g)+120)
if uint32(bi)<uint32(dy){ac=ac+4
bh=bi
goto al
}
goto ah
E:dC= *_i32(a,uint32(ad)+16)
dD= *_i32(a,uint32(ad)+8)
bl=dD<<2&16
af=ae
bm=dC+(32-bl)*ae
am:bn=bm+bl
bo=bn-32
dE=int32(*_u8(a,uint32(bn-24)))
if dE==0{goto i
}
dF= *(*int32)(unsafe.Add(a,_consts[87]))
if af==dF{goto an
}
i= *_i32(a,uint32(bo))
dG=int32(*_u8(a,uint32(i)))
if dG==1{goto i
}
p= *_i32(a,uint32(c)+104)
bp= *_i32(a,uint32(i)+68)
if bp!=0{goto ao
}
ap:bG= *_i32(a,uint32(i)+124)
if bG==0{goto i
}
d3= *_i32(a,uint32(i)+120)
bH=p+20
C=d3
bI=bG<<5
aq:d4=int32(*_u8(a,uint32(C+8)))
if d4==0{goto c
}
bJ= *_i32(a,uint32(C))
j= *_i32(a,uint32(bJ)+36)
if j==0{goto c
}
d= *_i32(a,uint32(j))
if d==0{s=j
goto d
}
d5=int32(*_u8(a,uint32(d)))
if d5==1{s=j
goto d
}
d6= *_i32(a,uint32(p)+16)
bK= *_i32(a,uint32(d)+104)
d7= *_i32(a,uint32(bK)+16)
if d6!=d7{s=j
goto d
}
d8=Fn37990(m,bH,bK+20)
a=m.M
if d8!=0{s=j
goto d
}
d9=m.G0
ea=m.G4
if d9-ea<65536{goto ar
}
eb=m.G0
m.G0=eb-32
r=Fn38022(m,16)
a=m.M
bL= *_i32(a,uint32(d)+108)
*_i32(a,uint32(r))=bL
an= *_i32(a,uint32(d)+112)
*_i32(a,uint32(r)+4)=an
*_i32(a,uint32(r)+8)=an-bL
bM=Fn9934(m,an+1)
a=m.M
bN= *_i32(a,uint32(d)+64)
if bN!=0{goto as
}
at: *_i32(a,uint32(r)+12)=bM
bS= *_i32(a,uint32(b))
aq= *_i32(a,uint32(b)+4)
if uint32(bS)<uint32(aq){goto au
}
if aq!=0{goto av
}
ar=16
aw: *_i32(a,uint32(b)+4)=ar
eh= *_i32(a,uint32(b)+8)
bT=Fn38025(m,eh,ar<<2)
a=m.M
*_i32(a,uint32(b)+8)=bT
ei= *_i32(a,uint32(b))
as=ei
bU=bT
ax: *_i32(a,uint32(b))=as+1
*_i32(a,uint32(bU+as<<2))=r
ej= *_i32(a,uint32(d)+120)
if ej!=0{goto ay
}
az:en=m.G0
m.G0=en+32
eo= *_i32(a,uint32(bJ)+36)
s=eo
d:e= *_i32(a,uint32(s)+4)
if e==0{goto c
}
ep=int32(*_u8(a,uint32(e)))
if ep==1{goto c
}
eq= *_i32(a,uint32(p)+16)
bY= *_i32(a,uint32(e)+104)
er= *_i32(a,uint32(bY)+16)
if eq!=er{goto c
}
es=Fn37990(m,bH,bY+20)
a=m.M
if es!=0{goto c
}
et=m.G0
eu=m.G4
if et-eu<65536{goto aA
}
ev=m.G0
m.G0=ev-32
t=Fn38022(m,16)
a=m.M
bZ= *_i32(a,uint32(e)+108)
*_i32(a,uint32(t))=bZ
au= *_i32(a,uint32(e)+112)
*_i32(a,uint32(t)+4)=au
*_i32(a,uint32(t)+8)=au-bZ
b0=Fn9934(m,au+1)
a=m.M
b1= *_i32(a,uint32(e)+64)
if b1!=0{goto aB
}
aC: *_i32(a,uint32(t)+12)=b0
b6= *_i32(a,uint32(b))
ax= *_i32(a,uint32(b)+4)
if uint32(b6)<uint32(ax){goto aD
}
if ax!=0{goto aE
}
ay=16
aF: *_i32(a,uint32(b)+4)=ay
eB= *_i32(a,uint32(b)+8)
b7=Fn38025(m,eB,ay<<2)
a=m.M
*_i32(a,uint32(b)+8)=b7
eC= *_i32(a,uint32(b))
az=eC
b8=b7
aG: *_i32(a,uint32(b))=az+1
*_i32(a,uint32(b8+az<<2))=t
eD= *_i32(a,uint32(e)+120)
if eD!=0{goto aH
}
aI:eH=m.G0
m.G0=eH+32
c:cc=32
cd=bI-cc
if cd!=0{C=C+cc
bI=cd
goto aq
}
i:ce=af-1
if ce!=0{af=ce
bm=bo
goto am
}
an:eI= *(*int32)(unsafe.Add(a,_consts[84]))
eJ= *_i32(a,uint32(eI)+20)
cf=eJ
goto F
ao:dH= *_i32(a,uint32(i)+56)
dI= *_i32(a,uint32(i)+64)
B=dI
bq=bp
aJ:dJ=int32(*_u8(a,uint32(B+8)))
if dJ==0{goto e
}
f= *_i32(a,uint32(B))
dK=int32(*_u8(a,uint32(f)))
if dK==1{goto e
}
dL= *_i32(a,uint32(p)+16)
br= *_i32(a,uint32(f)+104)
dM= *_i32(a,uint32(br)+16)
if dL!=dM{goto e
}
dN=Fn37990(m,p+20,br+20)
a=m.M
if dN!=0{goto e
}
dO=m.G0
dP=m.G4
if dO-dP<65536{goto aK
}
dQ=m.G0
m.G0=dQ-32
q=Fn38022(m,16)
a=m.M
bs= *_i32(a,uint32(f)+108)
*_i32(a,uint32(q))=bs
ag= *_i32(a,uint32(f)+112)
*_i32(a,uint32(q)+4)=ag
*_i32(a,uint32(q)+8)=ag-bs
bt=Fn9934(m,ag+1)
a=m.M
bu= *_i32(a,uint32(f)+64)
if bu!=0{goto aL
}
aM: *_i32(a,uint32(q)+12)=bt
bz= *_i32(a,uint32(b))
aj= *_i32(a,uint32(b)+4)
if uint32(bz)<uint32(aj){goto aN
}
if aj!=0{goto aO
}
ak=16
aP: *_i32(a,uint32(b)+4)=ak
dW= *_i32(a,uint32(b)+8)
bA=Fn38025(m,dW,ak<<2)
a=m.M
*_i32(a,uint32(b)+8)=bA
dX= *_i32(a,uint32(b))
al=dX
bB=bA
aQ: *_i32(a,uint32(b))=al+1
*_i32(a,uint32(bB+al<<2))=q
dY= *_i32(a,uint32(f)+120)
if dY!=0{goto aR
}
aS:d2=m.G0
m.G0=d2+32
e:bF=bq-1
if bF!=0{B=B+(32-dH<<2&16)
bq=bF
goto aJ
}
goto ap
aK:base.Wasm_trap_unreachable()
for{}
aL:ah=20
bv=0
bw=bu
aT:dR= *_i32(a,uint32(f)+68)
bx=dR+ah
dS=int32(*_u8(a,uint32(bx+4)))
if dS==101{goto aU
}
ai=bw
aV:by=bv+1
if uint32(by)<uint32(ai){ah=ah+28
bv=by
bw=ai
goto aT
}
goto aM
aU:dT= *_i32(a,uint32(bx))
Fn9936(m,bt,dT)
a=m.M
dU= *_i32(a,uint32(f)+64)
ai=dU
goto aV
aN:dV= *_i32(a,uint32(b)+8)
al=bz
bB=dV
goto aQ
aO:ak=aj<<1
goto aP
aR:bC=0
am=bC
bD=bC
aW:dZ= *_i32(a,uint32(f)+128)
d0= *_i32(a,uint32(dZ+am))
Fn10059(m,b,d0)
a=m.M
bE=bD+1
d1= *_i32(a,uint32(f)+120)
if uint32(bE)<uint32(d1){am=am+4
bD=bE
goto aW
}
goto aS
ar:base.Wasm_trap_unreachable()
for{}
as:ao=20
bO=0
bP=bN
aX:ec= *_i32(a,uint32(d)+68)
bQ=ec+ao
ed=int32(*_u8(a,uint32(bQ+4)))
if ed==101{goto aY
}
ap=bP
aZ:bR=bO+1
if uint32(bR)<uint32(ap){ao=ao+28
bO=bR
bP=ap
goto aX
}
goto at
aY:ee= *_i32(a,uint32(bQ))
Fn9936(m,bM,ee)
a=m.M
ef= *_i32(a,uint32(d)+64)
ap=ef
goto aZ
au:eg= *_i32(a,uint32(b)+8)
as=bS
bU=eg
goto ax
av:ar=aq<<1
goto aw
ay:bV=0
at=bV
bW=bV
a0:ek= *_i32(a,uint32(d)+128)
el= *_i32(a,uint32(ek+at))
Fn10059(m,b,el)
a=m.M
bX=bW+1
em= *_i32(a,uint32(d)+120)
if uint32(bX)<uint32(em){at=at+4
bW=bX
goto a0
}
goto az
aA:base.Wasm_trap_unreachable()
for{}
aB:av=20
b2=0
b3=b1
a1:ew= *_i32(a,uint32(e)+68)
b4=ew+av
ex=int32(*_u8(a,uint32(b4+4)))
if ex==101{goto a2
}
aw=b3
a3:b5=b2+1
if uint32(b5)<uint32(aw){av=av+28
b2=b5
b3=aw
goto a1
}
goto aC
a2:ey= *_i32(a,uint32(b4))
Fn9936(m,b0,ey)
a=m.M
ez= *_i32(a,uint32(e)+64)
aw=ez
goto a3
aD:eA= *_i32(a,uint32(b)+8)
az=b6
b8=eA
goto aG
aE:ay=ax<<1
goto aF
aH:b9=0
aA=b9
ca=b9
a4:eE= *_i32(a,uint32(e)+128)
eF= *_i32(a,uint32(eE+aA))
Fn10059(m,b,eF)
a=m.M
cb=ca+1
eG= *_i32(a,uint32(e)+120)
if uint32(cb)<uint32(eG){aA=aA+4
ca=cb
goto a4
}
goto aI
G:base.Wasm_trap_unreachable()
for{}
H:aC=20
cj=0
ck=ci
a5:eN= *_i32(a,uint32(c)+68)
cl=eN+aC
eO=int32(*_u8(a,uint32(cl+4)))
if eO==101{goto a6
}
aD=ck
a7:cm=cj+1
if uint32(cm)<uint32(aD){aC=aC+28
cj=cm
ck=aD
goto a5
}
goto I
a6:eP= *_i32(a,uint32(cl))
Fn9936(m,ch,eP)
a=m.M
eQ= *_i32(a,uint32(c)+64)
aD=eQ
goto a7
J:eR= *_i32(a,uint32(b)+8)
aG=cn
cp=eR
goto M
K:aF=aE<<1
goto L
N:cq=0
aH=cq
cr=cq
a8:eV= *_i32(a,uint32(c)+128)
eW= *_i32(a,uint32(eV+aH))
Fn10059(m,b,eW)
a=m.M
cs=cr+1
eX= *_i32(a,uint32(c)+120)
if uint32(cs)<uint32(eX){aH=aH+4
cr=cs
goto a8
}
goto k
goto k
}
func Fn10824(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var az,b,z,aA,A,d,t,j,c,I,J,B,K,L,N,O int32
var f,P,aB,Q,C,R,aC,S,u,T,U,aD,aE,aF,k,l int32
var V,W,X,Y,n,aG,aH,Z,aI,o,aJ,p,aK,aa,aL,ab int32
var aM,g,ac,aN,aO,ad,v,q,D,ae,af,ag,aP,ah,ai,aj int32
var ak,E,al,aQ,am,aR,aS,aT,r,aU,an,aV,ao,aW,F,ap int32
var aX,aq,aY,aZ,a0,h,s,a1,ar,a2,a3,a4,a5,w,a6,as int32
var i,a7,G,at,x int32
var y,a8,a9,ba,bb,bc,e,bd,be,bf,bg,bh,au,av,aw,H int64
var ax,ay int64
var bi float64
az=m.G0
b=az-48
m.G0=b
z= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+44)=z
if l1==0{goto n
}
if l2!=0{goto o
}
p:x=0
d:m.G0=b+48
return x
n:x=1
goto d
o:aA= *_i32(a,uint32(l0)+4)
A=z+aA
d=l1
t=0
j=l3
c=z
q:y= -2
if c==A{goto r
}
I=int32(*_u8(a,uint32(c)))
if uint32(I)<=250{goto s
}
B=A-c
switch I-251{case 0:goto t
case 1:goto u
case 2:goto v
default:}
if uint32(B)<9{goto w
}
L=c+9
*_i32(a,uint32(b)+44)=L
bb=int64(*_u32(a,uint32(c)+1))
f=L
e=bb
b:if uint64(base.I64_extend_i32_s(A-f))<uint64(e){goto x
}
u= *_i32(a,uint32(j+96))
T=u*12
U= *_i32(a,uint32(T)+uint32(_consts[88]))
aD= *_i32(a,uint32(T)+uint32(_consts[89]))
aE=int32(*(*uint8)(unsafe.Add(a,_consts[90])))
if aE!=1{goto e
}
if uint32(u)<=255{goto y
}
k=108
z:l= *(*int32)(unsafe.Add(a,_consts[91]))
if l==0{goto g
}
V= *_i32(a,uint32(l))
if V!=k{goto A
}
B:be= *_i64(a,uint32(l)+1296)
*_i64(a,uint32(l)+1296)=be+e
g:if l5==0{goto e
}
X= *_i32(a,uint32(l5))
if X!=k{goto C
}
D:bg= *_i64(a,uint32(l5)+1296)
*_i64(a,uint32(l5)+1296)=bg+e
e:if u==16{goto E
}
if l4==0{goto h
}
if U!=4{goto h
}
ab=j+84
aM=int32(*_u8(a,uint32(ab)))
if aM&64!=0{goto f
}
g=base.I32_wrap_i64(e)
ac=f+g
aN=int32(*_u8(a,uint32(ac)))
aO=0
*_u8(a,uint32(ac))=uint8(aO)
ad= *_i32(a,uint32(b)+44)
if aD<=7{goto F
}
ay=Fn37978(m,ad,0,10)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=int32(*_u8(a,uint32(ab)))
if aS&32==0{goto i
}
if 0<=ay{goto i
}
aT= *_i32(a,uint32(b)+44)
r=Fn11462(m,(g+28)&-8)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(r)+16)=g
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
an=r+20
if g!=0{goto G
}
H: *_i32(a,uint32(d))=r
aV=0
*_u8(a,uint32(g+an))=uint8(aV)
ao=262
I: *_i32(a,uint32(d+8))=ao
aW= *_i32(a,uint32(b)+44)
*_u8(a,uint32(aW+g))=uint8(aN)
i=g
c:a7= *_i32(a,uint32(b)+44)
G=a7+i
J: *_i32(a,uint32(b)+44)=G
at=d+16
if uint32(at)<uint32(l1+l2<<4){d=at
t=t+1
j=j+112
c=G
goto q
}
goto p
r:f=c
e=y
goto b
s:J=c+1
*_i32(a,uint32(b)+44)=J
a8=int64(*_u8(a,uint32(c)))
f=J
e=a8
goto b
K:O=c+3
*_i32(a,uint32(b)+44)=O
bc=int64(*_u16(a,uint32(c)+1))
f=O
e=bc
goto b
t:N=1
*_i32(a,uint32(d+8))=N
G=c+N
goto J
v:if uint32(B)<4{goto L
}
K=c+4
*_i32(a,uint32(b)+44)=K
a9=int64(*_u16(a,uint32(c)+1))
ba=int64(*_u8(a,uint32(c)+3))
f=K
e=a9|ba<<16
goto b
u:if 3<=uint32(B){goto K
}
f=c
e=y
goto b
L:f=c
e=y
goto b
w:f=c
e=y
goto b
x:P=0
Fn10898(m,P,2,8513810,P)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Q=1
if t==0{x=Q
goto d
}
C=l1
R=t
M:Fn13803(m,C)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
S=R-1
if S!=0{C=C+16
R=S
goto M
}
x=Q
goto d
a:return 0
y:aF=int32(*_u8(a,uint32(u)+uint32(_consts[92])))
k=aF
goto z
A:W=l+k<<3
bd= *_i64(a,uint32(W)+8)
*_i64(a,uint32(W)+8)=bd+1
if V==161{goto g
}
goto B
C:Y=l5+8+k<<3
bf= *_i64(a,uint32(Y))
*_i64(a,uint32(Y))=bf+1
if X==161{goto e
}
goto D
E:n=base.I32_wrap_i64(e)
Fn10705(m,d,j,0,b+44,n)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=aH-n
if l4!=0{i=n
goto c
}
Z=d+8
aI=int32(*_u8(a,uint32(Z)))
if aI!=4{i=n
goto c
}
bh= *_i64(a,uint32(d))
*_i64(a,uint32(b))=bh
o=Fn11088(m,b+16,22,8442292,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
p=Fn11462(m,(o+28)&-8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(p)+16)=o
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
aa=p+20
if o!=0{goto N
}
O: *_i32(a,uint32(Z))=262
*_i32(a,uint32(d))=p
aL=0
*_u8(a,uint32(o+aa))=uint8(aL)
i=n
goto c
N:base.MemoryCopy(m,aa,b+16,o)
goto O
f:h=base.I32_wrap_i64(e)
if 2<=uint32(h){goto P
}
if h==0{goto Q
}
a4=int32(*_u8(a,uint32(f)))
a5= *_i32(a,uint32(a4<<2)+uint32(_consts[93]))
w=a5
j: *_i32(a,uint32(d))=w
a6= *_i32(a,uint32(w)+4)
if a6&64!=0{goto R
}
as=262
S: *_i32(a,uint32(d+8))=as
i=h
goto c
h:if l4==0{goto f
}
if U!=5{goto f
}
F=base.I32_wrap_i64(e)
ap=f+F
aX=int32(*_u8(a,uint32(ap)))
aq=0
*_u8(a,uint32(ap))=uint8(aq)
aY= *_i32(a,uint32(b)+44)
bi=Fn13787(m,aY,aq)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(d+8))=5
*_f64(a,uint32(d))=bi
a0= *_i32(a,uint32(b)+44)
*_u8(a,uint32(a0+F))=uint8(aX)
i=F
goto c
k:ao=4
goto I
F:au=0
v=ad
l:q=v+1
D=int32(*_i8(a,uint32(v)))
ae=D&255
if ae==32{v=q
goto l
}
if 4294967290<uint32(D-14){v=q
goto l
}
af=1
switch ae-43{case 0:ag=af
goto m
default:case 2:goto T
}
ah=q-1
ai=D
aj=af
U:ak=ai-48
if uint32(ak)<=9{goto V
}
H=au
W:if aj!=0{goto X
}
ax=H
Y: *_i64(a,uint32(d))=ax
goto k
m:aP=int32(*_i8(a,uint32(q)))
ah=q
ai=aP
aj=ag
goto U
T:ag=0
goto m
V:E=ah+1
al=ak
av=au
Z:aw=av*10-base.I64_extend_i32_u(al)
aQ=int32(*_i8(a,uint32(E)))
am=aQ-48
if uint32(am)<10{E=E+1
al=am
av=aw
goto Z
}
H=aw
goto W
X:ax=0-H
goto Y
i: *_i64(a,uint32(d))=ay
goto k
G:base.MemoryCopy(m,an,aT,g)
goto H
P:s=Fn11465(m,h,1,24)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(s)+16)=h
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
ar=s+20
if h!=0{goto aa
}
ab:a2=0
*_u8(a,uint32(h+ar))=uint8(a2)
w=s
goto j
aa:base.MemoryCopy(m,ar,f,h)
goto ab
Q:a3= *(*int32)(unsafe.Add(a,_consts[39]))
w=a3
goto j
R:as=6
goto S
}
func Fn11209(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var be,bf,bg,k,bh,bi,N,l,bj,an,j,O,bk,bl,bm,bn int32
var t,bo,bp,ao,n,bq,u,ap,br,aq,bs,ar,as,at,v,P int32
var d,Q,b,R,bt,bu,au,bv,av,e,S,aw,T,ax,w,ay int32
var az,bw,aA,c,x,U,aB,bx,aC,y,V,W,aD,by,bz,bA int32
var bB,bC,X,aE,f,Y,aF,Z,aG,z,aH,aI,bD,aJ,bE,A int32
var bF,bG,aa,aK,ab,aL,B,aM,aN,bH,aO,aP,aQ,bI,bJ,g int32
var ac,aR,ad,aS,C,aT,aU,bK,h,ae,aV,af,aW,D,aX,aY int32
var bL,bM,p,q,bN,ag,aZ,a0,ah,bO,E,a1,bP,bQ,bR,bS int32
var bT,F,a2,a3,a4,bU,bV,a5,bW,G,bX,r,a6,ai,H,I int32
var bY,bZ,b0,b1,i int32
var a7,b2,b3,b4,b5,o,b6,J,b7,b8,a8,a9,ba,K,b9,aj int64
var ca,cb,bb,bc,s,ak,al,cc,cd,ce,cf,am,L,cg,bd,ch int64
be=m.G0
bf=m.G4
if be-bf<65536{goto p
}
bg=m.G0
k=bg-16
m.G0=k
bh=int32(*_u16(a,uint32(l0)+80))
bi= *_i32(a,uint32(l0)+8)
if bi!=0{goto q
}
s= *_i64(a,uint32(l0)+144)
ak= *_i64(a,uint32(l0)+136)
al=s-ak
if base.I64_extend_i32_u(l1)<=al{goto r
}
ag= *_i32(a,uint32(l0)+128)
if ag==0{goto s
}
cc=int64(*_u32(a,uint32(l0)+152))
cd=int64(*_u32(a,uint32(l0)+132))
if cc<=cd-s{goto t
}
if ak<s{goto u
}
am=al
v: *_i64(a,uint32(l0)+136)=0
*_i64(a,uint32(l0)+144)=am
L=am
d:a0= *_i32(a,uint32(l0)+152)
ah= *_i32(a,uint32(l0)+132)
if base.I64_extend_i32_u(a0)<=base.I64_extend_i32_u(ah)-L{goto w
}
E=a0+ah
a1= *_i32(a,uint32(l0)+128)
bP=int32(*_u8(a,uint32(l0)+80))
if bP&1!=0{goto x
}
bS=Fn11477(m,a1,E)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
F=bS
y:if F==0{goto z
}
*_i32(a,uint32(l0)+132)=E
*_i32(a,uint32(l0)+128)=F
cg= *_i64(a,uint32(l0)+144)
a2=E
bd=cg
a3=F
A:a4=base.I32_wrap_i64(bd)
bU= *_i32(a,uint32(l0))
bV= *_i32(a,uint32(bU)+4)
a5=m.T0[bV].(func(*base.Module,int32,int32,int32)int32)(m,l0,a3+a4,a2-a4)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if a5<0{goto B
}
ch= *_i64(a,uint32(l0)+144)
*_i64(a,uint32(l0)+144)=ch+base.I64_extend_i32_u(a5)
G=0
e:bX=int32(*_u16(a,uint32(l0)+80))
if(bX^bh)&8==0{i=G
goto b
}
r=G
C:a6= *_i32(a,uint32(l0)+116)
if a6==0{i=r
goto b
}
ai= *_i32(a,uint32(a6)+20)
if ai==0{i=r
goto b
}
H= *_i32(a,uint32(ai))
if H==0{i=r
goto b
}
I=0
bY= *_i32(a,uint32(H)+16)
bZ= *_i32(a,uint32(H)+20)
b0= *_i32(a,uint32(H))
m.T0[b0].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,ai,8,I,I,I,bY,bZ,I)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
i=r
b:m.G0=k+16
return i
p:base.Wasm_trap_unreachable()
for{}
q:N= *_i32(a,uint32(l0)+152)
a7=0
*_i64(a,uint32(k)+8)=a7
*_i64(a,uint32(k))=a7
l=Fn11474(m,N)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if l==0{goto D
}
if uint32(l1)<uint32(N){goto E
}
an=N
F:j=k+8
O=k
G:bk=int32(*_u8(a,uint32(l0)+80))
if bk&8!=0{goto f
}
b2= *_i64(a,uint32(l0)+144)
b3= *_i64(a,uint32(l0)+136)
if base.I64_extend_i32_u(an)<=b2-b3{goto f
}
bl= *_i32(a,uint32(l0)+152)
bm= *_i32(a,uint32(l0))
bn= *_i32(a,uint32(bm)+4)
t=m.T0[bn].(func(*base.Module,int32,int32,int32)int32)(m,l0,l,bl)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if t<0{goto H
}
if t==0{goto g
}
ao=0
n=Fn11121(m,l0,l,t,ao,ao)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
u= *_i32(a,uint32(j)+4)
if n!=u{goto I
}
J:br=int32(*_u16(a,uint32(l0)+80))
aq=2
as=int32(uint32(br)>>(uint(aq)%32))&aq
K:at= *_i32(a,uint32(l0)+8)
if at==0{goto L
}
P=at
Q=j
R=O
v=P
d=Q
b=R
M:bt= *_i32(a,uint32(v))
bu= *_i32(a,uint32(bt))
au=m.T0[bu].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,v,d,b,0,as)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if au!=2{goto N
}
*_i64(a,uint32(d))=0
av= *_i32(a,uint32(v)+24)
if av!=0{P=av
Q=b
R=d
v=P
d=Q
b=R
goto M
}
aA= *_i32(a,uint32(b))
if aA==0{goto O
}
c=aA
P:o= *_i64(a,uint32(l0)+144)
x= *_i32(a,uint32(l0)+132)
U= *_i32(a,uint32(l0)+128)
if U==0{K=o
y=x
goto h
}
b6=int64(*_u32(a,uint32(c)+16))
if b6<=base.I64_extend_i32_u(x)-o{K=o
y=x
goto h
}
J= *_i64(a,uint32(l0)+136)
if J<o{goto Q
}
a8=o
aC=x
a9=J
R: *_i64(a,uint32(l0)+136)=0
ba=a8-a9
*_i64(a,uint32(l0)+144)=ba
K=ba
y=aC
h:V= *_i32(a,uint32(c)+16)
if base.I64_extend_i32_u(y)-K<base.I64_extend_i32_u(V){goto S
}
A=V
aj=K
T:if A!=0{goto U
}
bb=aj
bc=0
V: *_i64(a,uint32(l0)+144)=bb+bc
aa= *_i32(a,uint32(c)+4)
if aa!=0{goto W
}
ab= *_i32(a,uint32(c))
aL= *_i32(a,uint32(c)+8)
if aL==0{B=ab
goto i
}
*_i32(a,uint32(aL))=ab
B=ab
i:if B==0{goto X
}
aN=B
Y: *_i32(a,uint32(aN)+4)=aa
Z: *_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
Fn11124(m,c)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aO= *_i32(a,uint32(b))
if aO!=0{c=aO
goto P
}
p=b
q=d
c:if 0<t{j=p
O=q
goto G
}
f:Fn11415(m,l)
a=m.M
bN=m.ExcPending
if bN==0{i=0
goto b
}
a:return 0
D:i= -1
goto b
E:an=l1
goto F
g:bs=int32(*_u8(a,uint32(l0)+80))
if bs&8!=0{goto aa
}
ar=1
ab:as=ar
goto K
H:b4= *_i64(a,uint32(l0)+144)
b5= *_i64(a,uint32(l0)+136)
if b4!=b5{goto g
}
Fn11415(m,l)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
G= -1
goto e
I: *_i32(a,uint32(n))=0
*_i32(a,uint32(n)+4)=u
if u!=0{goto ac
}
ap=j
ad: *_i32(a,uint32(ap))=n
*_i32(a,uint32(n)+8)=j
*_i32(a,uint32(j)+4)=n
goto J
ac:ap=u
goto ad
aa:ar=2
goto ab
j:bI=int32(*_u16(a,uint32(l0)+80))
bJ=bI|520
*_u16(a,uint32(l0)+80)=uint16(bJ)
ae:g= *_i32(a,uint32(aQ))
if g!=0{goto af
}
ag:h= *_i32(a,uint32(aP))
if h!=0{goto ah
}
Fn11415(m,l)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
r= -1
goto C
L:aP=O
aQ=j
goto j
ai:aP=b
aQ=d
goto j
N:switch au{case 0:goto ai
case 1:goto k
default:}
aj:p=d
q=b
goto c
k:e= *_i32(a,uint32(b))
if e==0{goto aj
}
S= *_i32(a,uint32(e)+4)
if S!=0{goto ak
}
T= *_i32(a,uint32(e))
ax= *_i32(a,uint32(e)+8)
if ax==0{w=T
goto l
}
*_i32(a,uint32(ax))=T
w=T
l:if w==0{goto al
}
az=w
am: *_i32(a,uint32(az)+4)=S
an: *_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
Fn11124(m,e)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto k
ak:aw= *_i32(a,uint32(e))
*_i32(a,uint32(S))=aw
w=aw
goto l
al:ay= *_i32(a,uint32(e)+8)
if ay==0{goto an
}
az=ay
goto am
O:p=b
q=d
goto c
Q:aB=base.I32_wrap_i64(o-J)
if aB!=0{goto ao
}
ap:bx= *_i32(a,uint32(l0)+132)
b7= *_i64(a,uint32(l0)+144)
b8= *_i64(a,uint32(l0)+136)
a8=b7
aC=bx
a9=b8
goto R
ao:base.MemoryCopy(m,U,U+base.I32_wrap_i64(J),aB)
goto ap
S:W=V+y
aD= *_i32(a,uint32(l0)+128)
by=int32(*_u8(a,uint32(l0)+80))
if by&1!=0{goto aq
}
bB=Fn11477(m,aD,W)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
X=bB
ar:if X==0{goto as
}
*_i32(a,uint32(l0)+132)=W
*_i32(a,uint32(l0)+128)=X
b9= *_i64(a,uint32(l0)+144)
bE= *_i32(a,uint32(c)+16)
A=bE
aj=b9
goto T
aq:bz=Fn11469(m,aD,W)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
X=bz
goto ar
as:aE= *_i32(a,uint32(b))
if aE==0{goto at
}
f=aE
au:Y= *_i32(a,uint32(f)+4)
if Y!=0{goto av
}
Z= *_i32(a,uint32(f))
aG= *_i32(a,uint32(f)+8)
if aG==0{z=Z
goto m
}
*_i32(a,uint32(aG))=Z
z=Z
m:if z==0{goto aw
}
aI=z
ax: *_i32(a,uint32(aI)+4)=Y
ay: *_i32(a,uint32(f)+8)=0
*_i64(a,uint32(f))=0
Fn11124(m,f)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
aJ= *_i32(a,uint32(b))
if aJ!=0{f=aJ
goto au
}
p=b
q=d
goto c
at:p=b
q=d
goto c
av:aF= *_i32(a,uint32(f))
*_i32(a,uint32(Y))=aF
z=aF
goto m
aw:aH= *_i32(a,uint32(f)+8)
if aH==0{goto ay
}
aI=aH
goto ax
U:if A!=0{goto az
}
aA:ca= *_i64(a,uint32(l0)+144)
cb=int64(*_u32(a,uint32(c)+16))
bb=ca
bc=cb
goto V
az:bF= *_i32(a,uint32(l0)+128)
bG= *_i32(a,uint32(c)+12)
base.MemoryCopy(m,bF+base.I32_wrap_i64(aj),bG,A)
goto aA
W:aK= *_i32(a,uint32(c))
*_i32(a,uint32(aa))=aK
B=aK
goto i
X:aM= *_i32(a,uint32(c)+8)
if aM==0{goto Z
}
aN=aM
goto Y
af:ac= *_i32(a,uint32(g)+4)
if ac!=0{goto aB
}
ad= *_i32(a,uint32(g))
aS= *_i32(a,uint32(g)+8)
if aS==0{C=ad
goto n
}
*_i32(a,uint32(aS))=ad
C=ad
n:if C==0{goto aC
}
aU=C
aD: *_i32(a,uint32(aU)+4)=ac
aE: *_i32(a,uint32(g)+8)=0
*_i64(a,uint32(g))=0
Fn11124(m,g)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto ae
aB:aR= *_i32(a,uint32(g))
*_i32(a,uint32(ac))=aR
C=aR
goto n
aC:aT= *_i32(a,uint32(g)+8)
if aT==0{goto aE
}
aU=aT
goto aD
ah:ae= *_i32(a,uint32(h)+4)
if ae!=0{goto aF
}
af= *_i32(a,uint32(h))
aW= *_i32(a,uint32(h)+8)
if aW==0{D=af
goto o
}
*_i32(a,uint32(aW))=af
D=af
o:if D==0{goto aG
}
aY=D
aH: *_i32(a,uint32(aY)+4)=ae
aI: *_i32(a,uint32(h)+8)=0
*_i64(a,uint32(h))=0
Fn11124(m,h)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto ag
aF:aV= *_i32(a,uint32(h))
*_i32(a,uint32(ae))=aV
D=aV
goto o
aG:aX= *_i32(a,uint32(h)+8)
if aX==0{goto aI
}
aY=aX
goto aH
r:i=0
goto b
s:L=s
goto d
t:L=s
goto d
u:aZ=base.I32_wrap_i64(al)
if aZ!=0{goto aJ
}
aK:ce= *_i64(a,uint32(l0)+144)
cf= *_i64(a,uint32(l0)+136)
am=ce-cf
goto v
aJ:base.MemoryCopy(m,ag,ag+base.I32_wrap_i64(ak),aZ)
goto aK
w:bO= *_i32(a,uint32(l0)+128)
a2=ah
bd=L
a3=bO
goto A
x:bQ=Fn11469(m,a1,E)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
F=bQ
goto y
z:i= -1
goto b
B:G= -1
goto e
}
func Fn11229(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,at,au,av,p,aw,f,b,ax,B,t,C,D,ay,O,P int32
var az,aA,Q,R,w,E,aB,F,g,aC,aD,aE,u,aF,aG,k int32
var aH,S,T,aI,aJ,U,aK,V,G,aL,W,aM,aN,aO,X,aP int32
var aQ,Y,Z,x,aa,ab,l,i,aR,ac,ad,aS,y,d,H,ae int32
var af,q,I,ag,r,aT,aU,s,aV,aW,n,aX,ah,aY,ai,aj int32
var aZ,a0,ak,J,K,L,N,al,a1,h,j,a2,a3,v,a4,a5 int32
var o,a6,am,an,ao,a7,a8,z,a9,A,ap,aq,ba,c int32
var bb,bc,ar,bd,as int64
e=0
at=m.G0
au=m.G4
if at-au<65536{goto p
}
av=m.G0
p=av-144
m.G0=p
if l1==0{goto q
}
if l1!= -1{goto r
}
f=0
s:if uint32(f-1)<=32766{goto t
}
V=0
base.MemoryFill(m,p,V,int32(144))
G= *_i32(a,uint32(l0)+56)
if G==V{goto e
}
aL= *_i32(a,uint32(G))
W= *_i32(a,uint32(aL)+8)
if W==0{goto e
}
aM=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,G,l0,p)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Y=aM
u:Z=8192
if Y!=0{l=Z
goto c
}
ar= *_i64(a,uint32(p)+48)
if ar<=0{l=Z
goto c
}
bd= *_i64(a,uint32(l0)+120)
as=ar-bd
if as<=0{goto v
}
x=base.I32_wrap_i64(as)- -8192
w:if uint32(f)<uint32(x){goto x
}
aa=x
y:if l1!= -1{goto z
}
ab=x
A:l=ab
c:i=Fn11474(m,(l+28)&-8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if i==0{c=e
goto b
}
*_i32(a,uint32(i)+16)=l
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i))=1
*_i32(a,uint32(i)+4)=22
ac=i+20
ad=Fn11211(m,l0,ac,l)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if ad<=0{A=i
goto f
}
y=l
d=i
H=ad
ae=0
af=ac
B:q=H+ae
if uint32(y)<=uint32(q+2048){goto C
}
K=y
L=d
N=H+af
D:al=Fn11211(m,l0,N,K-q)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if 0<al{y=K
d=L
H=al
ae=q
af=N
goto B
}
h=L
j=q
E:if j==0{A=h
goto f
}
a2=int32(*_u8(a,uint32(h)+4))
if a2&64!=0{goto g
}
a3= *_i32(a,uint32(h))
if a3!=1{goto g
}
v=Fn11467(m,h,1,j,24)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i64(a,uint32(v)+8)=0
*_i32(a,uint32(v)+16)=j
a5= *_i32(a,uint32(v)+4)
*_i32(a,uint32(v)+4)=a5& -513
z=v
h:a9=0
*_u8(a,uint32(z+j)+20)=uint8(a9)
c=z
b:m.G0=p+144
return c
p:base.Wasm_trap_unreachable()
for{}
q:aw= *(*int32)(unsafe.Add(a,_consts[39]))
c=aw
goto b
r:f=l1
goto s
t:b=Fn11474(m,(f+28)&65528)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if b==0{c=e
goto b
}
*_i32(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b))=1
*_i32(a,uint32(b)+4)=22
B=b+20
if l1== -1{g=e
goto i
}
t=e
C=B
F:bb= *_i64(a,uint32(l0)+144)
bc= *_i64(a,uint32(l0)+136)
if bb<=bc{goto G
}
H:E=Fn11211(m,l0,C,f-t)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if E<=0{goto j
}
F=t+E
if uint32(F)<uint32(f){t=F
C=E+C
goto F
}
g=F
i: *_i32(a,uint32(b)+16)=g
aC=0
*_u8(a,uint32(g+B))=uint8(aC)
if uint32(int32(uint32(f)>>1))<=uint32(g){goto I
}
aD=int32(*_u8(a,uint32(b)+4))
if aD&64!=0{goto k
}
aE= *_i32(a,uint32(b))
if aE!=1{goto k
}
u=Fn11467(m,b,1,g,24)
a=m.M
aF=m.ExcPending
if aF==0{*_i64(a,uint32(u)+8)=0
*_i32(a,uint32(u)+16)=g
aG= *_i32(a,uint32(u)+4)
*_i32(a,uint32(u)+4)=aG& -513
c=u
goto b
}
a:return 0
J:U= *_i32(a,uint32(b)+4)
if U&64!=0{c=e
goto b
}
if U&128!=0{goto K
}
Fn11415(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c=e
goto b
L:if t==0{goto J
}
g=t
goto i
j:goto L
G:D=int32(*_u16(a,uint32(l0)+80))
if D&8!=0{w=D
goto d
}
ay= *_i32(a,uint32(l0))
O= *_i32(a,uint32(ay)+32)
if O==0{w=D
goto d
}
P=0
az=m.T0[O].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,12,P,P)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Q=int32(*_u16(a,uint32(l0)+80))
if az!= -1{w=Q
goto d
}
R=Q|8
*_u16(a,uint32(l0)+80)=uint16(R)
w=R
d:if w&8!=0{goto j
}
goto H
I:c=b
goto b
k:k=Fn11462(m,(g+28)&-8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(k)+16)=g
*_i64(a,uint32(k)+8)=0
*_i32(a,uint32(k)+4)=22
S=1
*_i32(a,uint32(k))=S
T=g+S
if T!=0{goto M
}
N:aI=int32(*_u8(a,uint32(b)+4))
if aI&64!=0{c=k
goto b
}
aJ= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aJ-1
c=k
goto b
M:base.MemoryCopy(m,k+20,B,T)
goto N
K:Fn38023(m,b)
a=m.M
c=e
goto b
e:aO= *_i32(a,uint32(l0))
X= *_i32(a,uint32(aO)+28)
if X==0{goto O
}
aP=m.T0[X].(func(*base.Module,int32,int32)int32)(m,l0,p)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Y=aP
goto u
O:l=8192
goto c
v:x=8192
goto w
x:aa=l1
goto y
z:ab=aa
goto A
l:Fn11415(m,aq)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c=e
goto b
f:ap= *_i32(a,uint32(A)+4)
if ap&64!=0{c=e
goto b
}
if ap&128==0{aq=A
goto l
}
Fn38023(m,A)
a=m.M
c=e
goto b
m:K=r
L=J
N=J+q+20
goto D
C:if q==f{goto P
}
I=y- -8192
if uint32(f)<uint32(I){goto Q
}
ag=I
R:if l1!= -1{goto S
}
r=I
T:aT=int32(*_u8(a,uint32(d)+4))
if aT&64!=0{goto n
}
aU= *_i32(a,uint32(d))
if aU!=1{goto n
}
s=Fn11479(m,d,1,r,24)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if s==0{goto o
}
*_i64(a,uint32(s)+8)=0
*_i32(a,uint32(s)+16)=r
aW= *_i32(a,uint32(s)+4)
*_i32(a,uint32(s)+4)=aW& -513
J=s
goto m
P:h=d
j=f
goto E
Q:ag=l1
goto R
S:r=ag
goto T
o:ak= *_i32(a,uint32(d)+4)
if ak&64!=0{c=e
goto b
}
if ak&128==0{aq=d
goto l
}
Fn38023(m,d)
a=m.M
c=e
goto b
n:n=Fn11474(m,(r+28)&-8)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if n==0{goto o
}
*_i32(a,uint32(n)+16)=r
*_i32(a,uint32(n)+4)=22
*_i64(a,uint32(n)+8)=0
ah=1
*_i32(a,uint32(n))=ah
aY= *_i32(a,uint32(d)+16)
ai=aY+ah
if ai!=0{goto U
}
V:aZ=int32(*_u8(a,uint32(d)+4))
if aZ&64==0{goto W
}
X:J=n
goto m
U:aj=20
base.MemoryCopy(m,n+aj,d+aj,ai)
goto V
W:a0= *_i32(a,uint32(d))
*_i32(a,uint32(d))=a0-1
goto X
g:o=Fn11462(m,(j+28)&-8)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(o)+16)=j
*_i64(a,uint32(o)+8)=0
*_i32(a,uint32(o)+4)=22
am=1
*_i32(a,uint32(o))=am
an=j+am
if an!=0{goto Y
}
Z:a7=int32(*_u8(a,uint32(h)+4))
if a7&64!=0{z=o
goto h
}
a8= *_i32(a,uint32(h))
*_i32(a,uint32(h))=a8-1
z=o
goto h
Y:ao=20
base.MemoryCopy(m,o+ao,h+ao,an)
goto Z
}
func Fn13313(m*base.Module,l0 int32){a:=m.M
var aC,aD,aE,s,b,aF,l,z,aG,A,o,B,aH,aI,aJ,C int32
var D,E,c,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,F int32
var G,t,H,aW,aX,I,J,K,d,aY,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,a7,a8,a9,ba,bb,bc,bd,L,be,N,g,bf,u,O int32
var P,p,Q,bg,bh,bi,R,S,T,e,bj,bk,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,bu,U,V,v,W,bv,bw,X,Y,Z,f int32
var bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM int32
var aa,n,ab,bN,bO,bP,i,ac,bQ,ad,bR,ae,af,w,ag,j int32
var ah,bS,ai,bT,aj,ak,q,bU,bV,k,al,bW,am,bX,an,bY int32
var ao,x,y,ap,aq,bZ,ar,as,r,b0,at,au,av,aw,h,b1 int32
var ax,b2,ay,b3,az,b4,aA,b5,b6,aB,b7,b8,b9 int32
aC=m.G0
aD=m.G4
if aC-aD<65536{goto k
}
aE=m.G0
m.G0=aE-32
s= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+20)
if b!=0{goto l
}
if s&8==0{goto d
}
h:b9=m.G0
m.G0=b9+32
return
k:base.Wasm_trap_unreachable()
for{}
d:b5= *_i32(a,uint32(l0)+16)
b6= *_i32(a,uint32(l0)+12)
aB=b5+b6<<2
b7=int32(*_u8(a,uint32(l0)+4))
if b7&128!=0{goto m
}
Fn11415(m,aB)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto h
i:ao= *(*int32)(unsafe.Add(a,_consts[94]))
if ao==0{goto j
}
x= *(*int32)(unsafe.Add(a,_consts[95]))
y=12
ap=ao*y
aq=ap-y
bZ=base.I32_div_u_s(aq,y)
ar=(bZ+1)&3
if ar!=0{goto n
}
aw=x
o:if uint32(aq)<36{goto j
}
h=aw
p:b1= *_i32(a,uint32(h))
if l0==b1{goto q
}
r:ax=h+12
b2= *_i32(a,uint32(ax))
if l0==b2{goto s
}
t:ay=h+24
b3= *_i32(a,uint32(ay))
if l0==b3{goto u
}
v:az=h+36
b4= *_i32(a,uint32(az))
if l0==b4{goto w
}
x:aA=h+48
if aA!=x+ap{h=aA
goto p
}
j:goto d
b:bY=int32(*_u8(a,uint32(l0)+10))
if bY==0{goto d
}
goto i
y:q=g
z:bU= *_i32(a,uint32(l0)+48)
m.T0[bU].(func(*base.Module,int32))(m,q)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
k= *_i32(a,uint32(q+24))
if k==0{goto e
}
al= *_i32(a,uint32(k)+4)
if al&64!=0{goto e
}
bW= *_i32(a,uint32(k))
am=bW-1
*_i32(a,uint32(k))=am
if am!=0{goto e
}
if al&128!=0{goto A
}
Fn11415(m,k)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
e:an=q+32
if an!=u{q=an
goto z
}
goto b
l:if s&4!=0{goto B
}
N=s&16
g= *_i32(a,uint32(l0)+16)
bf= *_i32(a,uint32(l0)+48)
if bf!=0{goto C
}
if N!=0{goto b
}
w=g+24
ag=b<<5
D:j= *_i32(a,uint32(w))
if j==0{goto f
}
ah= *_i32(a,uint32(j)+4)
if ah&64!=0{goto f
}
bS= *_i32(a,uint32(j))
ai=bS-1
*_i32(a,uint32(j))=ai
if ai!=0{goto f
}
if ah&128!=0{goto E
}
Fn11415(m,j)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
f:aj=32
ak=ag-aj
if ak!=0{w=w+aj
ag=ak
goto D
}
goto b
B:aF= *_i32(a,uint32(l0)+48)
if aF==0{goto g
}
l= *_i32(a,uint32(l0)+16)
z=l+b<<4
aG= *_i32(a,uint32(l0)+24)
if aG!=b{goto F
}
G=b&7
if G!=0{goto G
}
K=l
H:if uint32((b-1)&268435455)<7{goto g
}
d=K
I:aY= *_i32(a,uint32(l0)+48)
m.T0[aY].(func(*base.Module,int32))(m,d)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l0)+48)
m.T0[a0].(func(*base.Module,int32))(m,d+16)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(l0)+48)
m.T0[a2].(func(*base.Module,int32))(m,d+32)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(l0)+48)
m.T0[a4].(func(*base.Module,int32))(m,d+48)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l0)+48)
m.T0[a6].(func(*base.Module,int32))(m,d- -64)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l0)+48)
m.T0[a8].(func(*base.Module,int32))(m,d+80)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(l0)+48)
m.T0[ba].(func(*base.Module,int32))(m,d+96)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(l0)+48)
m.T0[bc].(func(*base.Module,int32))(m,d+112)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
L=d+128
if L!=z{d=L
goto I
}
g:be=int32(*_u8(a,uint32(l0)+10))
if be!=0{goto i
}
goto d
F:A=b&3
if A!=0{goto J
}
E=l
K:if uint32((b-1)&268435455)<3{goto g
}
c=E
L:aK=int32(*_u8(a,uint32(c+8)))
if aK!=0{goto M
}
N:aN=int32(*_u8(a,uint32(c+24)))
if aN!=0{goto O
}
P:aQ=int32(*_u8(a,uint32(c+40)))
if aQ!=0{goto Q
}
R:aT=int32(*_u8(a,uint32(c+56)))
if aT!=0{goto S
}
T:F=c- -64
if F!=z{c=F
goto L
}
goto g
J:o=l
B=A
U:aH=int32(*_u8(a,uint32(o+8)))
if aH!=0{goto V
}
W:C=o+16
D=B-1
if D!=0{o=C
B=D
goto U
}
E=C
goto K
V:aI= *_i32(a,uint32(l0)+48)
m.T0[aI].(func(*base.Module,int32))(m,o)
a=m.M
aJ=m.ExcPending
if aJ==0{goto W
}
a:return
M:aL= *_i32(a,uint32(l0)+48)
m.T0[aL].(func(*base.Module,int32))(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto N
O:aO= *_i32(a,uint32(l0)+48)
m.T0[aO].(func(*base.Module,int32))(m,c+16)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto P
Q:aR= *_i32(a,uint32(l0)+48)
m.T0[aR].(func(*base.Module,int32))(m,c+32)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto R
S:aU= *_i32(a,uint32(l0)+48)
m.T0[aU].(func(*base.Module,int32))(m,c+48)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto T
G:t=l
H=G
X:aW= *_i32(a,uint32(l0)+48)
m.T0[aW].(func(*base.Module,int32))(m,t)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
I=t+16
J=H-1
if J!=0{t=I
H=J
goto X
}
K=I
goto H
C:u=g+b<<5
O= *_i32(a,uint32(l0)+24)
if N!=0{goto Y
}
if b==O{goto y
}
n=g
ab=b<<5
Z:bN=int32(*_u8(a,uint32(n+8)))
if bN==0{goto c
}
bO= *_i32(a,uint32(l0)+48)
m.T0[bO].(func(*base.Module,int32))(m,n)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
i= *_i32(a,uint32(n+24))
if i==0{goto c
}
ac= *_i32(a,uint32(i)+4)
if ac&64!=0{goto c
}
bQ= *_i32(a,uint32(i))
ad=bQ-1
*_i32(a,uint32(i))=ad
if ad!=0{goto c
}
if ac&128!=0{goto aa
}
Fn11415(m,i)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
c:ae=32
af=ab-ae
if af!=0{n=n+ae
ab=af
goto Z
}
goto b
Y:if b!=O{goto ab
}
V=b&7
if V!=0{goto ac
}
Z=g
ad:if uint32((b-1)&134217727)<7{goto b
}
f=Z
ae:bx= *_i32(a,uint32(l0)+48)
m.T0[bx].(func(*base.Module,int32))(m,f)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(l0)+48)
m.T0[bz].(func(*base.Module,int32))(m,f+32)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(l0)+48)
m.T0[bB].(func(*base.Module,int32))(m,f- -64)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(l0)+48)
m.T0[bD].(func(*base.Module,int32))(m,f+96)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(l0)+48)
m.T0[bF].(func(*base.Module,int32))(m,f+128)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l0)+48)
m.T0[bH].(func(*base.Module,int32))(m,f+160)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(l0)+48)
m.T0[bJ].(func(*base.Module,int32))(m,f+192)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(l0)+48)
m.T0[bL].(func(*base.Module,int32))(m,f+224)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aa=f+256
if aa!=u{f=aa
goto ae
}
goto b
ab:P=b&3
if P!=0{goto af
}
T=g
ag:if uint32((b-1)&134217727)<3{goto b
}
e=T
ah:bj=int32(*_u8(a,uint32(e+8)))
if bj!=0{goto ai
}
aj:bm=int32(*_u8(a,uint32(e+40)))
if bm!=0{goto ak
}
al:bp=int32(*_u8(a,uint32(e+72)))
if bp!=0{goto am
}
an:bs=int32(*_u8(a,uint32(e+104)))
if bs!=0{goto ao
}
ap:U=e+128
if U!=u{e=U
goto ah
}
goto b
af:p=g
Q=P
aq:bg=int32(*_u8(a,uint32(p+8)))
if bg!=0{goto ar
}
as:R=p+32
S=Q-1
if S!=0{p=R
Q=S
goto aq
}
T=R
goto ag
ar:bh= *_i32(a,uint32(l0)+48)
m.T0[bh].(func(*base.Module,int32))(m,p)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto as
ai:bk= *_i32(a,uint32(l0)+48)
m.T0[bk].(func(*base.Module,int32))(m,e)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto aj
ak:bn= *_i32(a,uint32(l0)+48)
m.T0[bn].(func(*base.Module,int32))(m,e+32)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto al
am:bq= *_i32(a,uint32(l0)+48)
m.T0[bq].(func(*base.Module,int32))(m,e- -64)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto an
ao:bt= *_i32(a,uint32(l0)+48)
m.T0[bt].(func(*base.Module,int32))(m,e+96)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto ap
ac:v=g
W=V
at:bv= *_i32(a,uint32(l0)+48)
m.T0[bv].(func(*base.Module,int32))(m,v)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
X=v+32
Y=W-1
if Y!=0{v=X
W=Y
goto at
}
Z=X
goto ad
aa:Fn38023(m,i)
a=m.M
goto c
E:Fn38023(m,j)
a=m.M
goto f
A:Fn38023(m,k)
a=m.M
goto e
n:as=ar*12
r=x
au:b0= *_i32(a,uint32(r))
if l0==b0{goto av
}
aw:at=12
au=r+at
av=as-at
if av!=0{as=av
r=au
goto au
}
aw=au
goto o
av: *_i32(a,uint32(r))= -1
goto aw
q: *_i32(a,uint32(h))= -1
goto r
s: *_i32(a,uint32(ax))= -1
goto t
u: *_i32(a,uint32(ay))= -1
goto v
w: *_i32(a,uint32(az))= -1
goto x
m:Fn38023(m,aB)
a=m.M
goto h
}
func Fn14791(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ab,ax,b,ay,az,aA,ac,aB,ad,ae,j,z,A,af,B,C int32
var bp,aC,ag,aD,k,D,bq,aE,aF,l,E,ah,aG,aH,aI,aJ int32
var aK,ai,F,f,G,aL,H,br,bs,bt,c,d,aM,I,aj,bu int32
var ak,n,J,K,aN,L,bv,aO,aP,o,p,aQ,bw,aR,aS,q int32
var r,al,N,am,O,aT,bx,aU,aV,P,s,an,aW,t,aX,aY int32
var g,h,aZ,u,i,Q,R,S,T,by,v,bz,w,bA,x,bB int32
var ao,a0,a1,a2,U,ap,aq,a3,a4,ar,a5,y,as,a6,V,bC int32
var a7,at,a8,a9,ba,bb,bD,bE,W,au,bc,bd,be,bF,av,bf int32
var X,bg,aw,bG,bH,bh,bI,Y int32
var bJ,e,bi,Z,bK,bj,bk,bL,aa,bl,bM,bm,bn,bo int64
_,_,_,_,_,_=bq,by,bz,bA,bB,bC
ab=0
ax= -1
if l1!=0{goto i
}
b=11
j:if uint32(b)<5{Y=ax
goto b
}
if 12<uint32(b){goto k
}
ay=32-base.I32_clz(l3)
az=33-base.I32_clz(l4)
if uint32(ay)<uint32(az){goto l
}
aA=az
m:if uint32(b)<uint32(aA){Y=ax
goto b
}
if l5!=0{goto n
}
ac=1
o:aB=int32(uint32(l3)>>(uint(b)%32))
bJ=base.I64_div_u_s(int64(4611686018427387904),base.I64_extend_i32_u(l3))
e=base.I64_extend_i32_u(62-b)
ad=int32(1)<<(uint(b)%32)
ae=l2
j=l0
z=ad
A=ab
af=ab
B=ab
p:C= *_i32(a,uint32(ae))
if C==l3{Y=0
goto b
}
if C==0{goto q
}
if uint32(C)<=uint32(aB){goto r
}
bi=bJ*base.I64_extend_i32_u(C)
Z=int64(uint64(bi)>>(uint(e)%64))
if 7<uint64(Z){goto s
}
aC=base.I32_wrap_i64(Z)
bK=int64(*_u32(a,uint32(aC<<2)+uint32(_consts[96])))
ag=base.B2i32(uint64(bK<<(uint(e-20)%64))<uint64(bi-Z<<(uint(e)%64)))+aC
t: *_u16(a,uint32(j))=uint16(ag)
aD=65535
k=ag&aD
D=B&aD
bq=base.B2i32(uint32(D)<uint32(k))
if uint32(D)<uint32(k){goto u
}
aE=D
v:if uint32(D)<uint32(k){goto w
}
aF=A
x:l=z-k
E=aF
ah=aE
d:aG=af+1
if uint32(aG)<=uint32(l4){ae=ae+4
j=j+2
z=l
A=E
af=aG
B=ah
goto p
}
aH=1
aI=l0+E<<(uint(aH)%32)
aJ=int32(*_i16(a,uint32(aI)))
if aJ>>(uint(aH)%32)<=0-l{goto y
}
bI=aJ+l
*_u16(a,uint32(aI))=uint16(bI)
a:Y=b
b:return Y
i:b=l1
goto j
k:return-44
l:aA=ay
goto m
n:ac= -1
goto o
q:bp=0
*_u16(a,uint32(j))=uint16(bp)
l=z
E=A
ah=B
goto d
r: *_u16(a,uint32(j))=uint16(ac)
l=z-1
E=A
ah=B
goto d
s:ag=base.I32_wrap_i64(Z)
goto t
u:aE=k
goto v
w:aF=af
goto x
y:aK=int32(uint32(l3*3)>>(uint(b+1)%32))
ai=l2
F=l3
f=l0
G=0
aL= -1
z:H= *_i32(a,uint32(ai))
if H==0{goto A
}
if uint32(H)<=uint32(aB){goto B
}
if uint32(H)<=uint32(aK){goto C
}
bt=65534
*_u16(a,uint32(f))=uint16(bt)
c=F
d=G
e:aM=aL+1
if l4!=aM{ai=ai+4
F=c
f=f+2
G=d
aL=aM
goto z
}
I=ad-d
if I==0{goto a
}
aj=l4+1
bu=base.I32_div_u_s(c,I)
if uint32(aK)<uint32(bu){goto D
}
an=c
aW=d
t=I
E:if aW==aj{goto F
}
if an==0{goto G
}
bj= -1
bk=bj<<(uint(e-1)%64)^bj
bL=base.I64_div_u_s(bk+base.I64_extend_i32_u(t)<<(uint(e)%64),base.I64_extend_i32_u(an))
X=l0
bg=0
aw=l2
aa=bk
H:bG=int32(*_u16(a,uint32(X)))
if bG==65534{goto I
}
bo=aa
J:bh=bg+1
if uint32(bh)<=uint32(l4){X=X+2
bg=bh
aw=aw+4
aa=bo
goto H
}
goto a
A:br=0
*_u16(a,uint32(f))=uint16(br)
c=F
d=G
goto e
f:c=F-H
d=G+1
goto e
B: *_u16(a,uint32(f))=uint16(ac)
goto f
C:bs=1
*_u16(a,uint32(f))=uint16(bs)
goto f
D:ak=base.I32_div_u_s(c*3,I<<1)
if l4==0{goto K
}
n=l0
J=c
K=l2
aN=0
L=d
L:bv=int32(*_u16(a,uint32(n)))
if bv!=65534{o=J
p=L
goto g
}
aO= *_i32(a,uint32(K))
if uint32(ak)<uint32(aO){o=J
p=L
goto g
}
aP=1
*_u16(a,uint32(n))=uint16(aP)
o=J-aO
p=L+aP
g:aQ=n+2
bw=int32(*_u16(a,uint32(aQ)))
if bw!=65534{q=o
r=p
goto h
}
aR= *_i32(a,uint32(K+4))
if uint32(ak)<uint32(aR){q=o
r=p
goto h
}
aS=1
*_u16(a,uint32(aQ))=uint16(aS)
q=o-aR
r=p+aS
h:al=aN+2
if(l4+1)&-2!=al{n=n+4
J=q
K=K+8
aN=al
L=r
goto L
}
if l4&1!=0{P=q
s=r
goto c
}
N=q
am=al
O=r
M:aT=l0+am<<1
bx=int32(*_u16(a,uint32(aT)))
if bx!=65534{P=N
s=O
goto c
}
aU= *_i32(a,uint32(l2+am<<2))
if uint32(ak)<uint32(aU){P=N
s=O
goto c
}
aV=1
*_u16(a,uint32(aT))=uint16(aV)
P=N-aU
s=O+aV
c:an=P
aW=s
t=ad-s
goto E
K:N=c
am=0
O=d
goto M
F:aX=3
aY=aj&aX
g=0
if uint32(aX)<=uint32(l4){goto N
}
aq=g
a3=g
a4=g
O:ar=aq
a5=a3
y=a4
as=l2+aq<<2
a6=aY
P:V= *_i32(a,uint32(as))
bC=base.B2i32(uint32(y)<uint32(V))
if uint32(y)<uint32(V){goto Q
}
a7=y
R:if uint32(y)<uint32(V){goto S
}
at=a5
T:a8=1
a9=a6-a8
if a9!=0{ar=ar+a8
a5=at
y=a7
as=as+4
a6=a9
goto P
}
ba=at
U:bb=l0+ba<<1
bD=int32(*_u16(a,uint32(bb)))
bE=bD+t
*_u16(a,uint32(bb))=uint16(bE)
goto a
N:h=g
aZ=g
u=g
i=l2
V:Q= *_i32(a,uint32(i+12))
R= *_i32(a,uint32(i+8))
S= *_i32(a,uint32(i+4))
T= *_i32(a,uint32(i))
by=base.B2i32(uint32(u)<uint32(T))
if uint32(u)<uint32(T){goto W
}
v=u
X:bz=base.B2i32(uint32(v)<uint32(S))
if uint32(v)<uint32(S){goto Y
}
w=v
Z:bA=base.B2i32(uint32(w)<uint32(R))
if uint32(w)<uint32(R){goto aa
}
x=w
ab:bB=base.B2i32(uint32(x)<uint32(Q))
if uint32(x)<uint32(Q){goto ac
}
ao=x
ad:if uint32(u)<uint32(T){goto ae
}
a0=aZ
af:if uint32(v)<uint32(S){goto ag
}
a1=a0
ah:if uint32(w)<uint32(R){goto ai
}
a2=a1
aj:if uint32(x)<uint32(Q){goto ak
}
U=a2
al:ap=h+4
if ap!=aj&-4{h=ap
aZ=U
u=ao
i=i+16
goto V
}
if aY==0{ba=U
goto U
}
aq=ap
a3=U
a4=ao
goto O
W:v=T
goto X
Y:w=S
goto Z
aa:x=R
goto ab
ac:ao=Q
goto ad
ae:a0=h
goto af
ag:a1=h+1
goto ah
ai:a2=h+2
goto aj
ak:U=h+3
goto al
Q:a7=V
goto R
S:at=ar
goto T
G:if t==0{goto a
}
W=0
au=t
am:bc=l0+W<<1
bd=int32(*_i16(a,uint32(bc)))
if 0<bd{goto an
}
av=au
ao:if W!=l4{goto ap
}
bf=0
aq:if av!=0{W=bf
au=av
goto am
}
goto a
an:be=1
bF=bd+be
*_u16(a,uint32(bc))=uint16(bF)
av=au-be
goto ao
ap:bf=W+1
goto aq
I:bl=int64(uint64(aa)>>(uint(e)%64))
bM=int64(*_u32(a,uint32(aw)))
bm=bL*bM+aa
bn=int64(uint64(bm)>>(uint(e)%64))
if bl!=bn{bH=base.I32_wrap_i64(bn)-base.I32_wrap_i64(bl)
*_u16(a,uint32(X))=uint16(bH)
bo=bm
goto J
}
return-1
}
func Fn14954(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var S,bg,D,E,T,x,U,bh,an,ao,V,b,W,bi,ap,aq int32
var bj,F,bk,bl,bm,bn,ar,as,at,au,bo,av,aw,ax,ay,az int32
var aA,y,bp,j,e,k,bq,br,z,bs,bt,aB,aC,aD,aE,G int32
var aF,X,aG,aH,aI,l,A,bu,bv,aJ,n,Y,bw,bx,aK,Z int32
var B,aL,aa,o,p,ab,aM,aN,aO,ac,ad,ae,aP,af,aQ,ag int32
var aR,aS,aT,aU,aV,H,c,I,aW,q,r,J,K,ah,aX,s int32
var aY,L,aZ,a0,N,a1,ai,a2,a3,a4,C,t,by,bz,a5,aj int32
var u,bA,bB,a6,ak,d,a7,O,al,v,w,a8,am,bC,bD,a9 int32
var ba,bb,P,Q,bc,bd,be,f,g,h,i,bf,R int32
S=0
bg=m.G0
D=bg-16
m.G0=D
E= *_i32(a,uint32(l1)+4)
T= *_i32(a,uint32(l1)+28)
if uint32(l3)<uint32(E+T){R=S
goto c
}
x=l3-E
if uint32(x)<=uint32(T){goto k
}
U=T
l:bh=Fn14939(m,l1,U+E,l4,x,4,0)
a=m.M
an=bh+U
if uint32(an)<uint32(x){U=an
goto l
}
ao= *_i32(a,uint32(l1)+4)
V=ao
b=l3-ao
m: *_i32(a,uint32(l1)+28)=x
W= *_i32(a,uint32(l1)+16)
bi= *_i32(a,uint32(l1)+184)
ap=int32(1)<<(uint(bi)%32)
if uint32(ap)<uint32(b-W){goto n
}
aq=W
o:bj= *_i32(a,uint32(l1)+24)
if bj!=0{goto p
}
F=aq
q:bk= *_i32(a,uint32(l1)+188)
bl= *_i32(a,uint32(l1)+92)
bm= *_i32(a,uint32(l3))
bn= *_i32(a,uint32(l1)+192)
ar=bl+int32(uint32(bm*-1640531535)>>(uint(32-bn)%32))<<2
as= *_i32(a,uint32(ar))
at=l7-1
au= *_i32(a,uint32(l1)+100)
bo= *_i32(a,uint32(l1)+196)
if 4294967292<uint32(l6){goto r
}
av=4095
aw= *_i32(a,uint32(l1)+204)
if uint32(av)<=uint32(aw){goto s
}
ax=aw
t:ay=l3+8
az=1
aA=l4-3
y=l3+4
bp= *_i32(a,uint32(l1)+12)
j=l6
e=S
k=at
u:if j==3{goto v
}
br= *_i32(a,uint32(l5+j<<2))
z=br
w:if uint32(b-bp)<=uint32(z-1){o=e
p=k
goto b
}
if uint32(b-z)<uint32(F){o=e
p=k
goto b
}
bs= *_i32(a,uint32(l3))
bt= *_i32(a,uint32(l3-z))
if bs!=bt{o=e
p=k
goto b
}
aB=0-z
aC=y+aB
if uint32(aA)<=uint32(y){goto x
}
aD= *_i32(a,uint32(aC))
aE= *_i32(a,uint32(y))
if aD==aE{goto y
}
Z=int32(uint32(base.I32_ctz(aD^aE))>>3)
d:B=Z+4
if uint32(B)<=uint32(k){o=e
p=k
goto b
}
aL=l0+e<<3
*_i32(a,uint32(aL)+4)=B
*_i32(a,uint32(aL))=j+(az-l6)
aa=e+1
if uint32(ax)<uint32(B){R=aa
goto c
}
if B+l3==l4{R=aa
goto c
}
o=aa
p=B
b:if j!=l6+2{j=j+1
e=o
k=p
goto u
}
ab=o
aM=p
z:aN=b+9
aO= -1
ac=1
ad=int32(int64(aO<<(uint(bk-ac)%32))^int64(aO))
ae=au+b&ad<<3
aP=ae+4
*_i32(a,uint32(ar))=b
if uint32(F)<=uint32(ac){goto A
}
af=F
B:if uint32(as)<uint32(af){f=ab
g=ae
h=aP
i=aN
goto a
}
aQ=b-ad
if uint32(aQ)<=uint32(b){goto C
}
ag=0
D:aR=1
aS=4
aT=3
aU=l4-aT
aV=0
H=aV
c=as
I=ab
aW=aR<<(uint(bo)%32)
q=ae
r=aP
J=aN
K=aV
ah=aM
E:aX=c+V
if uint32(H)<uint32(K){goto F
}
s=K
G:aY=aX+s
L=l3+s
if uint32(aU)<=uint32(L){goto H
}
aZ= *_i32(a,uint32(aY))
a0= *_i32(a,uint32(L))
if aZ==a0{goto I
}
ak=int32(uint32(base.I32_ctz(aZ^a0))>>3)
e:d=ak+s
if uint32(ah)<uint32(d){goto J
}
v=I
w=J
a8=ah
K:am=au+c&ad<<3
bC=int32(*_u8(a,uint32(d+aX)))
bD=int32(*_u8(a,uint32(d+l3)))
if uint32(bC)<uint32(bD){goto L
}
*_i32(a,uint32(r))=c
if uint32(ag)<uint32(c){goto M
}
f=v
g=q
h=D+12
i=w
a:bf=0
*_i32(a,uint32(h))=bf
*_i32(a,uint32(g))=bf
*_i32(a,uint32(l1)+28)=i-8
R=f
c:m.G0=D+16
return R
k:V=E
b=x
goto m
n:aq=b-ap
goto o
p:F=W
goto q
r:ab=S
aM=at
goto z
s:ax=av
goto t
v:bq= *_i32(a,uint32(l5))
z=bq-1
goto w
f:if uint32(l4-az)<=uint32(l){n=l
Y=A
goto g
}
bu=int32(*_u16(a,uint32(A)))
bv=int32(*_u16(a,uint32(l)))
if bu!=bv{n=l
Y=A
goto g
}
aJ=2
n=l+aJ
Y=A+aJ
g:if uint32(n)<uint32(l4){goto N
}
aK=n
O:Z=aK-y
goto d
x:l=y
A=aC
goto f
y:G=0
P:aF=G+(aB+ay)
X=G+ay
if uint32(aA)<=uint32(X){l=X
A=aF
goto f
}
aG=G+4
aH= *_i32(a,uint32(aF))
aI= *_i32(a,uint32(X))
if aH==aI{G=aG
goto P
}
Z=int32(uint32(base.I32_ctz(aI^aH))>>3)+aG
goto d
N:bw=int32(*_u8(a,uint32(Y)))
bx=int32(*_u8(a,uint32(n)))
aK=n+base.B2i32(bw==bx)
goto O
A:af=ac
goto B
C:ag=aQ
goto D
Q:f=v
g=P
h=Q
i=w
goto a
F:s=H
goto G
h:if uint32(l4-aR)<=uint32(t){aj=C
u=t
goto i
}
by=int32(*_u16(a,uint32(C)))
bz=int32(*_u16(a,uint32(t)))
if by!=bz{aj=C
u=t
goto i
}
a5=2
aj=C+a5
u=t+a5
i:if uint32(u)<uint32(l4){goto R
}
a6=u
S:ak=a6-L
goto e
H:C=aY
t=L
goto h
I:N=0
T:a1=N+(V+aS+(c+s))
ai=N+(s+(l3+aS))
if uint32(aU)<=uint32(ai){C=a1
t=ai
goto h
}
a2=N+4
a3= *_i32(a,uint32(a1))
a4= *_i32(a,uint32(ai))
if a3==a4{N=a2
goto T
}
ak=int32(uint32(base.I32_ctz(a3^a4))>>3)+a2
goto e
R:bA=int32(*_u8(a,uint32(aj)))
bB=int32(*_u8(a,uint32(u)))
a6=u+base.B2i32(bA==bB)
goto S
J:a7=l0+I<<3
*_i32(a,uint32(a7)+4)=d
*_i32(a,uint32(a7))=b+aT-c
if uint32(J-c)<uint32(d){goto U
}
O=J
V:al=I+1
if 4096<uint32(d){f=al
g=q
h=r
i=O
goto a
}
if d+l3==l4{f=al
g=q
h=r
i=O
goto a
}
v=al
w=O
a8=d
goto K
U:O=d+c
goto V
j:bd=aW-1
if bd==0{f=v
g=P
h=Q
i=w
goto a
}
be= *_i32(a,uint32(ba))
if uint32(af)<=uint32(be){H=bb
c=be
I=v
aW=bd
q=P
r=Q
J=w
K=bc
ah=a8
goto E
}
goto Q
W:a9=am+4
ba=a9
bb=d
P=a9
Q=r
bc=K
goto j
L: *_i32(a,uint32(q))=c
if uint32(ag)<uint32(c){goto W
}
f=v
g=D+12
h=r
i=w
goto a
M:ba=am
bb=H
P=q
Q=am
bc=d
goto j
}
func Fn15160(m*base.Module,l0 int32)int32{var a int32
switch l0-1{case 0:goto b
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto c
case 3:goto d
case 4:goto e
case 5:a=8883099
goto f
case 6:goto g
case 7:goto h
case 8:goto i
case 17:goto j
case 18:goto k
case 19:goto l
case 20:goto m
case 22:goto n
case 23:goto o
case 24:goto p
case 31:goto q
case 32:goto r
case 33:goto s
case 35,36:goto t
case 37:goto u
case 38:goto v
case 42:goto w
case 43:goto x
case 45:goto y
case 47:goto z
case 48:goto A
case 49:goto B
case 50:goto C
case 51:goto D
case 53:goto E
case 54:goto F
case 55:goto G
case 56:goto H
case 58:goto I
case 59:goto J
case 60:goto K
case 61:goto L
case 63:goto M
case 66:goto N
case 68:goto O
case 69:goto P
case 70:goto Q
case 72:goto R
case 73:goto S
case 74:goto T
case 77:goto U
case 78:goto V
case 79:goto W
case 80:goto X
case 81:goto Y
case 82:goto Z
case 83:goto aa
case 84:goto ab
case 85:goto ac
case 87:goto ad
case 88:goto ae
case 91:goto af
case 94:goto ag
case 95:goto ah
case 109:goto ai
case 113:goto aj
case 114:goto a
case 115:goto ak
case 116:goto al
case 117:goto am
default:}
switch l0-1500{case 0:goto an
case 1:goto ao
case 2:goto ap
case 3:goto aq
case 4:goto ar
case 5:goto as
case 6:goto at
case 7:goto au
case 8:goto av
case 9:goto aw
case 10:goto ax
case 11:goto ay
case 12:goto az
case 13:goto aA
case 14:goto aB
case 15:goto a
case 16:goto aC
case 17:goto aD
case 18:goto aE
case 19:goto aF
case 20:goto aG
case 21:goto aH
case 22:goto aI
case 23:goto aJ
case 24:goto aK
case 25:goto aL
case 26:goto aM
case 27:goto aN
case 28:goto aO
case 29:goto aP
case 30:goto aQ
case 31:goto aR
case 32:goto aS
case 33:goto aT
case 34:goto aU
case 35:goto aV
case 36:goto aW
case 37:goto aX
case 38:goto aY
case 39:goto aZ
case 40:goto a0
case 41:goto a1
case 42:goto a2
case 43:goto a3
case 44:goto a4
case 45:goto a5
case 46:goto a6
case 47:goto a7
case 48:goto a8
case 49:goto a9
case 50:goto ba
case 51:goto bb
case 52:goto bc
case 53:goto bd
case 54:goto be
case 55:goto bf
case 56:goto bg
case 57:goto bh
default:}
c:a=8965022
f:return a
bh:return 8787806
bg:return 8409473
bf:return 8901728
be:return 8901802
bd:return 8806164
bc:return 9045684
bb:return 9039155
ba:return 8512433
a9:return 8647886
a8:return 8794115
a7:return 8452425
a6:return 8647964
a5:return 8647644
a4:return 8645848
a3:return 8396465
a2:return 8807967
a1:return 8453898
a0:return 8546509
aZ:return 8808976
aY:return 8778283
aX:return 8959337
aW:return 8925436
aV:return 9027454
aU:return 8545182
aT:return 8730351
aS:return 9032687
aR:return 8394202
aQ:return 8400999
aP:return 9035292
aO:return 8992767
aN:return 8994910
aM:return 8954023
aL:return 8645244
aK:return 8400506
aJ:return 8992791
aI:return 8778210
aH:return 8842196
aG:return 8825046
aF:return 8572677
aE:return 8592207
aD:return 8401125
aC:return 8644837
aB:return 8796114
aA:return 8544986
az:return 8959873
ay:return 8545393
ax:return 8533453
aw:return 8646801
av:return 9074315
au:return 8586881
at:return 9065352
as:return 8398486
ar:return 8965354
aq:return 8638062
ap:return 8953029
ao:return 9067831
an:return 8649245
i:return 8661031
q:return 8857146
al:return 8396496
ak:return 8597662
a:return 8487519
aj:return 9074777
X:return 8856671
ai:return 8842295
ah:return 8741849
ac:return 8807405
ab:return 9076110
e:return 8488001
d:return 8394469
U:return 9572346
V:return 8938641
r:return 9599145
s:return 9581444
T:return 9576886
S:return 9002826
K:return 9039574
n:return 9577189
Y:return 8926623
H:return 9038780
G:return 9051539
I:return 9048598
ag:return 9038396
J:return 8507841
am:return 8507981
Z:return 9038705
R:return 9576873
m:return 8507920
F:return 9038859
E:return 9038897
O:return 9038742
D:return 9038819
C:return 8730860
N:return 8730820
B:return 8730778
af:return 9023870
aa:return 9051353
A:return 8731552
z:return 8913724
M:return 8939402
y:return 8937370
W:return 9525911
Q:return 8845089
P:return 8845402
L:return 8482982
x:return 9038962
w:return 9038932
u:return 8580054
v:return 9039038
ad:return 8507878
t:return 9039009
ae:return 8690002
p:return 9577214
o:return 8938179
l:return 8836639
k:return 8836601
j:return 8487946
b:return 8647430
h:return 8884539
g:return 8883134
}
func Fn15521(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,cR,b,ag,cS,R,ah,a7,cT,f,a8,a9,h,cU,ba,x int32
var ai,y,cV,S,cW,cX,bb,cY,cZ,c0,c1,p,aj,bc,z,ak int32
var A,c2,T,c3,c4,bd,c5,c6,c7,c8,B,C,c9,da,db,dc int32
var dd,de,U,D,V,E,F,df,W,dg,dh,be,di,dj,dk,dl int32
var q,bf,G,al,bg,H,dm,X,dn,do,bh,dp,dq,dr,ds,r int32
var bi,bj,Y,dt,du,d,bk,bl,dv,dw,dx,bm,dy,s,t,am int32
var an,bn,bo,Z,dz,ao,aa,dA,bp,dB,u,I,dC,bq,br,ap int32
var aq,bs,ab,bt,bu,ar,bv,dD,ac,dE,bw,dF,c,J,bx,by int32
var ad,dG,dH,as,dI,at,au,av,bz,dJ,bA,K,bB,bC,bD,bE int32
var dK,dL,L,bF,dM,dN,dO,bG,dP,aw,ax,dQ,dR,bH,dS,ae int32
var bI,bJ,bK,v,k,bL,bM,bN,bO,bP,bQ,ay,bR,bS,az,bT int32
var bU,aA,bV,bW,bX,bY,aB,aC,aD,aE,bZ,b0,aF,b1,b2,b3 int32
var i,b4,aG,b5,dT,dU,dV,dW,dX,dY,b6,aH,aI,b7,dZ,l int32
var b8,w,n,b9,ca,cb,cc,cd,ce,aJ,cf,cg,aK,ch,ci,aL int32
var cj,ck,cl,cm,aM,aN,aO,aP,cn,co,aQ,cp,cq,cr,j,cs int32
var aR,ct,d0,d1,d2,d3,d4,d5,cu,aS,aT,cv,d6,o,cw,cx int32
var cy,d7,d8,aU,aV,aW,aX,aY,cz,d9,cA,N,cB,cC,cD,cE int32
var ea,eb,O,ec,cF,aZ,a0,a1,a2,cG,ed,cH,P,cI,cJ,cK int32
var ee,ef,af,eg,a3,a4,a5,cL,eh,cM,Q,cN,cO,cP,cQ,ei int32
var ej,a6,ek,el,em,en,eo,e int32
_,_,_,_,_,_,_,_=dt,dw,dG,dK,d7,ea,ee,ei
g=0
cR=m.G0
b=cR-176
m.G0=b
if l1==g{e=g
goto c
}
ag= *_i32(a,uint32(l1)+44)
if ag==0{goto K
}
if l2==0{e=g
goto c
}
L:if l3==0{e=g
goto c
}
R= *_i32(a,uint32(l2)+8)
if R==0{e=g
goto c
}
ah= *_i32(a,uint32(l3)+8)
if ah==0{e=g
goto c
}
a7= *_i32(a,uint32(l3)+36)
if a7!=0{goto M
}
f=0
N:a8= *_i32(a,uint32(l2)+36)
if a8==0{U=ag
D=ah
V=R
goto v
}
a9= *_i32(a,uint32(a8)+12)
if a9==0{U=ag
D=ah
V=R
goto v
}
h=Fn15346(m,R,a9,b+112,50)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
if h==0{goto O
}
ba= *_i32(a,uint32(l1)+44)
if ba==0{goto w
}
x= *_i32(a,uint32(ba)+44)
if x==0{goto w
}
ai= *_i32(a,uint32(l3)+8)
y=0
cV=m.G0
S=cV-16
m.G0=S
if x==y{p=y
goto f
}
if ai==0{p=y
goto f
}
cW= *_i32(a,uint32(x)+4)
if cW==0{p=y
goto f
}
cX= *_i32(a,uint32(x)+16)
bb=0
cY=Fn15169(m,cX,ai,f,h,bb)
a=m.M
cZ=Fn15170(m,x,ai,f,h,cY,S+12)
a=m.M
c0= *_i32(a,uint32(S)+12)
if c0==bb{p=y
goto f
}
c1= *_i32(a,uint32(cZ)+16)
p=c1
f:m.G0=S+16
if p!=0{C=p
goto o
}
w:aj=0
bc= *_i32(a,uint32(l1)+48)
if bc==aj{C=aj
goto o
}
z= *_i32(a,uint32(bc)+44)
if z==0{C=aj
goto o
}
ak= *_i32(a,uint32(l3)+8)
A=0
c2=m.G0
T=c2-16
m.G0=T
if z==A{B=A
goto g
}
if ak==0{B=A
goto g
}
c3= *_i32(a,uint32(z)+4)
if c3==0{B=A
goto g
}
c4= *_i32(a,uint32(z)+16)
bd=0
c5=Fn15169(m,c4,ak,f,h,bd)
a=m.M
c6=Fn15170(m,z,ak,f,h,c5,T+12)
a=m.M
c7= *_i32(a,uint32(T)+12)
if c7==bd{B=A
goto g
}
c8= *_i32(a,uint32(c6)+16)
B=c8
g:m.G0=T+16
C=B
o:if h==b+112{goto x
}
c9= *_i32(a,uint32(l2)+8)
if h==c9{goto x
}
da= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[da].(func(*base.Module,int32))(m,h)
a=m.M
db=m.ExcPending
if db!=0{goto b
}
x:if C!=0{d=C
goto p
}
dc= *_i32(a,uint32(l3)+8)
dd= *_i32(a,uint32(l2)+8)
de= *_i32(a,uint32(l1)+44)
U=de
D=dc
V=dd
v:if U==0{goto y
}
E= *_i32(a,uint32(U)+44)
if E==0{goto y
}
F=0
df=m.G0
W=df-16
m.G0=W
if E==F{q=F
goto h
}
if D==0{q=F
goto h
}
dg= *_i32(a,uint32(E)+4)
if dg==0{q=F
goto h
}
dh= *_i32(a,uint32(E)+16)
be=0
di=Fn15169(m,dh,D,f,V,be)
a=m.M
dj=Fn15170(m,E,D,f,V,di,W+12)
a=m.M
dk= *_i32(a,uint32(W)+12)
if dk==be{q=F
goto h
}
dl= *_i32(a,uint32(dj)+16)
q=dl
h:m.G0=W+16
if q!=0{d=q
goto p
}
y:bf= *_i32(a,uint32(l1)+48)
if bf==0{goto z
}
G= *_i32(a,uint32(bf)+44)
if G==0{goto z
}
al= *_i32(a,uint32(l3)+8)
bg= *_i32(a,uint32(l2)+8)
H=0
dm=m.G0
X=dm-16
m.G0=X
if G==H{r=H
goto i
}
if al==0{r=H
goto i
}
dn= *_i32(a,uint32(G)+4)
if dn==0{r=H
goto i
}
do= *_i32(a,uint32(G)+16)
bh=0
dp=Fn15169(m,do,al,f,bg,bh)
a=m.M
dq=Fn15170(m,G,al,f,bg,dp,X+12)
a=m.M
dr= *_i32(a,uint32(X)+12)
if dr==bh{r=H
goto i
}
ds= *_i32(a,uint32(dq)+16)
r=ds
i:m.G0=X+16
if r!=0{d=r
goto p
}
z:bi= *_i32(a,uint32(l3)+8)
bj= *_i32(a,uint32(l2)+8)
Y=0
*_i32(a,uint32(b)+8)=Y
*_i32(a,uint32(b)+4)=bj
*_i32(a,uint32(b))=bi
dt=Fn15486(m,l0,l2,533,2,bi,bj,Y,Y,9735209,b)
a=m.M
du=m.ExcPending
if du!=0{goto b
}
e=Y
c:m.G0=b+176
return e
K:if l2==0{e=g
goto c
}
cS= *_i32(a,uint32(l1)+48)
if cS!=0{goto L
}
e=g
goto c
M:cT= *_i32(a,uint32(a7)+12)
f=cT
goto N
O:Fn15483(m,l0)
a=m.M
eo=m.ExcPending
if eo!=0{goto b
}
e=0
goto c
p:bk= *_i32(a,uint32(l3)+48)
if bk==0{goto A
}
bl= *_i32(a,uint32(l1)+64)
if bl==0{goto A
}
dv= *_i32(a,uint32(bk)+4)
dw=Fn15185(m,bl,dv,10361)
a=m.M
dx=m.ExcPending
if dx!=0{goto b
}
A:bm= *_i32(a,uint32(d)+40)
*_i32(a,uint32(l3)+40)=bm
if l1!=0{goto P
}
s=0
Q:switch bm-2{case 0,1,3,8:goto R
case 2,4:goto S
case 5:goto T
case 6,7:goto U
default:c=1
}
a:J=c
j:if J==0{goto V
}
as=1
W:dI= *_i32(a,uint32(d)+44)
if dI!=4{L=as
goto B
}
at= *_i32(a,uint32(d)+48)
if l4==at{goto X
}
if l4==0{goto Y
}
if at==0{goto Z
}
au=l4
av=at
aa:bz=int32(*_u8(a,uint32(au)))
dJ=int32(*_u8(a,uint32(av)))
if bz!=dJ{goto ab
}
bA=1
if bz!=0{au=au+bA
av=av+bA
goto aa
}
K=1
k:if K!=0{L=as
goto B
}
bB= *_i32(a,uint32(l3)+8)
bC= *_i32(a,uint32(l2)+8)
bD= *_i32(a,uint32(d)+48)
*_i32(a,uint32(b)+88)=bD
*_i32(a,uint32(b)+84)=bC
*_i32(a,uint32(b)+80)=bB
bE=0
dK=Fn15486(m,l0,l2,500,2,bB,bC,bD,bE,9829249,b+80)
a=m.M
dL=m.ExcPending
if dL!=0{goto b
}
L=bE
B:bF= *_i32(a,uint32(d)+40)
if bF==2{goto ac
}
aw=bF
ax=L
ad:if uint32(aw-3)<=1{goto ae
}
ae=ax
bI=aw
af:if bI!=10{O=ae
goto q
}
bJ= *_i32(a,uint32(d)+52)
bK= *_i32(a,uint32(l1)+44)
if bK==0{goto C
}
v= *_i32(a,uint32(bK)+36)
if v==0{goto C
}
k=0
if v==k{l=k
goto d
}
if l4==0{l=k
goto d
}
bL= *_i32(a,uint32(v)+4)
if bL==0{l=k
goto d
}
bM= *_i32(a,uint32(v)+16)
bN=base.I32_rotl(bM,int32(15))
bO=bM^15104
bP=int32(*_u8(a,uint32(l4)))
if bP!=0{goto ag
}
aA=bO
bV=bN
ah:bW= *_i32(a,uint32(v))
bX=aA*81
bY=7
aB=5
aC=base.I32_rotl(bX+base.I32_rotl(bV+aA*9,bY)*aB,bY)*aB
aD=aC^bX+base.I32_rotl(aC,int32(14))
aE=aD^aC+base.I32_rotl(aD,int32(26))
bZ=aE^aD+base.I32_rotl(aE,aB)
b0=bZ^aE+base.I32_rotl(bZ,int32(24))
aF=bL-1
b1=b0&aF
b2=bW+b1*20
b3= *_i32(a,uint32(b2))
if b3==0{l=k
goto d
}
i=b2
b4=b3
aG=0
ai:if b4!=b0|-2147483648{goto r
}
b5= *_i32(a,uint32(i)+4)
dT= *_i32(a,uint32(v)+12)
if dT==0{goto s
}
if l4!=b5{goto s
}
dU= *_i32(a,uint32(i)+8)
if dU!=0{goto s
}
dV= *_i32(a,uint32(i)+12)
if dV==0{goto D
}
s:dW=Fn37990(m,b5,l4)
a=m.M
if dW!=0{goto r
}
dX= *_i32(a,uint32(i)+8)
if dX!=0{goto r
}
dY= *_i32(a,uint32(i)+12)
if dY==0{goto D
}
r:b6=aG+(b1+1)
if b6&aF!=0{goto aj
}
aH=bW
ak:aI= *_i32(a,uint32(aH))
if aI==0{l=k
goto d
}
b7=aG+1
if uint32(b7)<=uint32((b6-aI)&aF){i=aH
b4=aI
aG=b7
goto ai
}
l=k
d:if l!=0{aU=ae
goto E
}
C:b8= *_i32(a,uint32(l1)+48)
if b8==0{goto F
}
w= *_i32(a,uint32(b8)+36)
if w==0{goto F
}
n=0
if w==n{o=n
goto e
}
if l4==0{o=n
goto e
}
b9= *_i32(a,uint32(w)+4)
if b9==0{o=n
goto e
}
ca= *_i32(a,uint32(w)+16)
cb=base.I32_rotl(ca,int32(15))
cc=ca^15104
cd=int32(*_u8(a,uint32(l4)))
if cd!=0{goto al
}
aL=cc
cj=cb
am:ck= *_i32(a,uint32(w))
cl=aL*81
cm=7
aM=5
aN=base.I32_rotl(cl+base.I32_rotl(cj+aL*9,cm)*aM,cm)*aM
aO=aN^cl+base.I32_rotl(aN,int32(14))
aP=aO^aN+base.I32_rotl(aO,int32(26))
cn=aP^aO+base.I32_rotl(aP,aM)
co=cn^aP+base.I32_rotl(cn,int32(24))
aQ=b9-1
cp=co&aQ
cq=ck+cp*20
cr= *_i32(a,uint32(cq))
if cr==0{o=n
goto e
}
j=cq
cs=cr
aR=0
an:if cs!=co|-2147483648{goto t
}
ct= *_i32(a,uint32(j)+4)
d0= *_i32(a,uint32(w)+12)
if d0==0{goto u
}
if l4!=ct{goto u
}
d1= *_i32(a,uint32(j)+8)
if d1!=0{goto u
}
d2= *_i32(a,uint32(j)+12)
if d2==0{goto G
}
u:d3=Fn37990(m,ct,l4)
a=m.M
if d3!=0{goto t
}
d4= *_i32(a,uint32(j)+8)
if d4!=0{goto t
}
d5= *_i32(a,uint32(j)+12)
if d5==0{goto G
}
t:cu=aR+(cp+1)
if cu&aQ!=0{goto ao
}
aS=ck
ap:aT= *_i32(a,uint32(aS))
if aT==0{o=n
goto e
}
cv=aR+1
if uint32(cv)<=uint32((cu-aT)&aQ){j=aS
cs=aT
aR=cv
goto an
}
o=n
e:if o!=0{aU=ae
goto E
}
F:cw= *_i32(a,uint32(l3)+8)
cx= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+72)=cx
*_i32(a,uint32(b)+68)=cw
*_i32(a,uint32(b)+64)=l4
cy=0
d7=Fn15486(m,l0,l2,537,2,l4,cw,cx,cy,9744938,b- -64)
a=m.M
d8=m.ExcPending
if d8!=0{goto b
}
aU=cy
E:if bJ!=0{goto aq
}
ar:cC= *_i32(a,uint32(l3)+8)
cD= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+56)=cD
*_i32(a,uint32(b)+52)=cC
*_i32(a,uint32(b)+48)=l4
cE=0
ea=Fn15486(m,l0,l2,527,2,l4,cC,cD,cE,9730735,b+48)
a=m.M
eb=m.ExcPending
if eb!=0{goto b
}
O=cE
q:ec= *_i32(a,uint32(d)+40)
if ec!=9{af=O
goto H
}
cF=d+52
as:aZ= *_i32(a,uint32(cF))
if aZ!=0{goto at
}
cI= *_i32(a,uint32(l3)+8)
cJ= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+40)=cJ
*_i32(a,uint32(b)+36)=cI
*_i32(a,uint32(b)+32)=l4
cK=0
ee=Fn15486(m,l0,l2,502,2,l4,cI,cJ,cK,9728488,b+32)
a=m.M
ef=m.ExcPending
if ef!=0{goto b
}
af=cK
H:eg= *_i32(a,uint32(d)+44)
if eg!=4{a6=af
goto I
}
a3= *_i32(a,uint32(d)+48)
if a3==l4{goto au
}
if a3==0{goto av
}
if l4==0{goto aw
}
a4=a3
a5=l4
ax:cL=int32(*_u8(a,uint32(a4)))
eh=int32(*_u8(a,uint32(a5)))
if cL!=eh{goto ay
}
cM=1
if cL!=0{a4=a4+cM
a5=a5+cM
goto ax
}
Q=1
l:if Q!=0{a6=af
goto I
}
cN= *_i32(a,uint32(l3)+8)
cO= *_i32(a,uint32(l2)+8)
cP= *_i32(a,uint32(d)+48)
*_i32(a,uint32(b)+24)=cP
*_i32(a,uint32(b)+20)=cO
*_i32(a,uint32(b)+16)=cN
cQ=0
ei=Fn15486(m,l0,l2,502,2,cN,cO,cP,cQ,9829833,b+16)
a=m.M
ej=m.ExcPending
if ej!=0{goto b
}
a6=cQ
I:ek= *_i32(a,uint32(l3)+8)
el= *_i32(a,uint32(d)+40)
em=Fn15522(m,l0,l1,ek,el,l4)
a=m.M
en=m.ExcPending
if en==0{e=em&a6
goto c
}
b:return 0
P:dy= *_i32(a,uint32(l1)+92)
s=dy&4
goto Q
az:J=base.B2i32(bs==0)
goto j
T:ac=0
if l4==ac{c=ac
goto a
}
dE=int32(*_u8(a,uint32(l4)))
if dE==0{c=ac
goto a
}
bw=Fn15204(m,l4,-1,s|2)
a=m.M
if bw==0{c=ac
goto a
}
dF=int32(*_u8(a,uint32(bw)))
J=base.B2i32(dF==0)
goto j
U:u=0
if l4==u{c=u
goto a
}
I=l4
aA:dC=int32(*_u8(a,uint32(I)))
bq=dC-9
if 23<uint32(bq){goto J
}
if int32(1)<<(uint(bq)%32)&8388627==0{goto J
}
I=I+1
goto aA
R:aa=0
if l4==aa{c=aa
goto a
}
dA=int32(*_u8(a,uint32(l4)))
if dA==0{c=aa
goto a
}
bp=Fn15204(m,l4,-1,s)
a=m.M
if bp==0{c=aa
goto a
}
dB=int32(*_u8(a,uint32(bp)))
J=base.B2i32(dB==0)
goto j
S:t=0
if l4==t{c=t
goto a
}
am=Fn15204(m,l4,-1,s)
a=m.M
if am==0{c=t
goto a
}
if am==l4{c=t
goto a
}
an=am
aB:bn=int32(*_u8(a,uint32(an)))
if bn!=32{J=base.B2i32(bn==0)
goto j
}
bo=an
aC:Z=bo+1
dz=int32(*_u8(a,uint32(Z)))
if dz==32{bo=Z
goto aC
}
ao=Fn15204(m,Z,-1,s)
a=m.M
if ao==0{c=t
goto a
}
if ao!=Z{an=ao
goto aB
}
c=t
goto a
aD:br=s|2
ap=Fn15204(m,I,-1,br)
a=m.M
if ap==0{c=u
goto a
}
if I==ap{c=u
goto a
}
aq=ap
aE:bs=int32(*_u8(a,uint32(aq)))
if bs!=32{goto az
}
ab=aq
bt=32
aF:bu=bt&255
if bu!=32{goto aG
}
bv=ab+1
dD=int32(*_u8(a,uint32(bv)))
ab=bv
bt=dD
goto aF
J:goto aD
aG:if bu==0{c=1
goto a
}
ar=Fn15204(m,ab,-1,br)
a=m.M
if ar==0{c=u
goto a
}
if ab!=ar{aq=ar
goto aE
}
c=u
goto a
V:bx= *_i32(a,uint32(l3)+8)
by= *_i32(a,uint32(l2)+8)
ad=0
*_i32(a,uint32(b)+104)=ad
*_i32(a,uint32(b)+100)=by
*_i32(a,uint32(b)+96)=bx
dG=Fn15486(m,l0,l2,502,2,bx,by,ad,ad,9764336,b+96)
a=m.M
dH=m.ExcPending
if dH!=0{goto b
}
as=ad
goto W
X:K=1
goto k
Y:K=0
goto k
Z:K=0
goto k
ab:K=0
goto k
ac:if l0!=0{goto aH
}
aI:dN=Fn15505(m,l0,l1,l4,l3)
a=m.M
dO=m.ExcPending
if dO!=0{goto b
}
if dN!=0{goto aJ
}
bG=0
aK:dP= *_i32(a,uint32(d)+40)
aw=dP
ax=bG
goto ad
aH:dM=int32(*_u8(a,uint32(l0)+28))
if dM&8!=0{O=L
goto q
}
goto aI
aJ:bG=L
goto aK
ae:dQ=Fn15511(m,l0,l1,l4,l3)
a=m.M
dR=m.ExcPending
if dR!=0{goto b
}
if dQ!=0{goto aL
}
bH=0
aM:dS= *_i32(a,uint32(d)+40)
ae=bH
bI=dS
goto af
aL:bH=ax
goto aM
ag:bQ=bP
ay=l4+1
bR=bO
bS=bN
aN:az=(bR+bQ&255)*9
bT=base.I32_rotl(az+bS,int32(7))*5
bU=int32(*_u8(a,uint32(ay)))
if bU!=0{bQ=bU
ay=ay+1
bR=az
bS=bT
goto aN
}
aA=az
bV=bT
goto ah
aO:dZ= *_i32(a,uint32(i)+16)
l=dZ
goto d
D:goto aO
aj:aH=i+20
goto ak
al:ce=cd
aJ=l4+1
cf=cc
cg=cb
aP:aK=(cf+ce&255)*9
ch=base.I32_rotl(aK+cg,int32(7))*5
ci=int32(*_u8(a,uint32(aJ)))
if ci!=0{ce=ci
aJ=aJ+1
cf=aK
cg=ch
goto aP
}
aL=aK
cj=ch
goto am
aQ:d6= *_i32(a,uint32(j)+16)
o=d6
goto e
G:goto aQ
ao:aS=j+20
goto ap
aq:aV=bJ
aR:aW= *_i32(a,uint32(aV)+4)
if aW==l4{goto aS
}
if aW==0{goto aT
}
if l4==0{goto aU
}
aX=aW
aY=l4
aV:cz=int32(*_u8(a,uint32(aX)))
d9=int32(*_u8(a,uint32(aY)))
if cz!=d9{goto aW
}
cA=1
if cz!=0{aX=aX+cA
aY=aY+cA
goto aV
}
N=1
m:if N!=0{O=aU
goto q
}
cB= *_i32(a,uint32(aV))
if cB!=0{aV=cB
goto aR
}
goto ar
aS:N=1
goto m
aT:N=0
goto m
aU:N=0
goto m
aW:N=0
goto m
at:a0= *_i32(a,uint32(aZ)+4)
if a0==l4{goto aX
}
if a0==0{goto aY
}
if l4==0{goto aZ
}
a1=a0
a2=l4
a0:cG=int32(*_u8(a,uint32(a1)))
ed=int32(*_u8(a,uint32(a2)))
if cG!=ed{goto a1
}
cH=1
if cG!=0{a1=a1+cH
a2=a2+cH
goto a0
}
P=1
n:if P==0{cF=aZ
goto as
}
af=O
goto H
aX:P=1
goto n
aY:P=0
goto n
aZ:P=0
goto n
a1:P=0
goto n
au:Q=1
goto l
av:Q=0
goto l
aw:Q=0
goto l
ay:Q=0
goto l
}
func Fn15883(m*base.Module,l0 int32){a:=m.M
var C,an,d,b,D,ao,e,E,ap,aq,f,F,ar,as,G,at int32
var au,av,g,H,aw,ax,h,I,ay,az,J,aA,aB,aC,aD,aE int32
var i,K,aF,aG,j,L,aH,aI,N,aJ,O,aK,aL,aM,k,P int32
var aN,aO,l,Q,aP,aQ,aR,aS,n,R,aT,aU,o,S,aV,aW int32
var aX,aY,p,T,aZ,a0,q,U,a1,a2,r,V,a3,a4,a5,a6 int32
var a7,a8,s,W,a9,ba,t,X,bb,bc,bd,be,u,Y,bf,bg int32
var v,Z,bh,bi,aa,w,ab,bj,bk,ac,bl,bm,bn,bo,x,ad int32
var bp,bq,y,ae,br,bs,z,af,bt,bu,ag,bv,bw,ah,c,ai int32
var aj,bx,by,bz,bA,bB,A,ak,bC,bD,B,al,bE,bF,bG,bH int32
var bI,bJ,am,bK int32
C= *_i32(a,uint32(l0)+4)
if C!=0{goto n
}
o:return
n:if 0<C{goto p
}
q: *_i32(a,uint32(l0)+4)=0
goto o
p:an= *_i32(a,uint32(l0))
d=0
r:b= *_i32(a,uint32(an+d<<2))
if b==0{goto b
}
D= *_i32(a,uint32(b))
switch D-2{case 0,19:goto s
case 1,7,8,9,10,11,17,18:goto b
case 2,3:goto t
case 4,5,6:goto u
case 12:goto v
case 13:goto w
case 14:goto x
case 15:goto y
case 16:goto z
case 20,21,22:goto A
case 23:goto B
case 24:goto C
default:}
switch D-2000{case 0:goto D
case 1:goto E
default:}
b:am=d+1
bK= *_i32(a,uint32(l0)+4)
if am<bK{d=am
goto r
}
goto q
D:bI= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bI].(func(*base.Module,int32))(m,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto b
z:A= *_i32(a,uint32(b)+8)
if A==0{goto c
}
ak= *_i32(a,uint32(A))
bC= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bC].(func(*base.Module,int32))(m,A)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if ak==0{goto c
}
B=ak
F:al= *_i32(a,uint32(B))
bE= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bE].(func(*base.Module,int32))(m,B)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if al!=0{B=al
goto F
}
c:bG= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bG].(func(*base.Module,int32))(m,b)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto b
A:x= *_i32(a,uint32(b)+4)
if x==0{goto d
}
ad= *_i32(a,uint32(x))
bp= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bp].(func(*base.Module,int32))(m,x)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if ad==0{goto d
}
y=ad
G:ae= *_i32(a,uint32(y))
br= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[br].(func(*base.Module,int32))(m,y)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if ae!=0{y=ae
goto G
}
d:z= *_i32(a,uint32(b)+24)
if z!=0{goto H
}
I:ah= *_i32(a,uint32(b)+28)
if ah!=0{goto J
}
K:bA= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bA].(func(*base.Module,int32))(m,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto b
s:u= *_i32(a,uint32(b)+8)
if u==0{goto e
}
Y= *_i32(a,uint32(u))
bf= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bf].(func(*base.Module,int32))(m,u)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if Y==0{goto e
}
v=Y
L:Z= *_i32(a,uint32(v))
bh= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bh].(func(*base.Module,int32))(m,v)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if Z!=0{v=Z
goto L
}
e:aa= *_i32(a,uint32(b)+32)
if aa!=0{goto M
}
N:ac= *_i32(a,uint32(b)+36)
if ac!=0{goto O
}
P:bn= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bn].(func(*base.Module,int32))(m,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
y:s= *_i32(a,uint32(b)+4)
if s==0{goto f
}
W= *_i32(a,uint32(s))
a9= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[a9].(func(*base.Module,int32))(m,s)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if W==0{goto f
}
t=W
Q:X= *_i32(a,uint32(t))
bb= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bb].(func(*base.Module,int32))(m,t)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if X!=0{t=X
goto Q
}
f:bd= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bd].(func(*base.Module,int32))(m,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
x:p= *_i32(a,uint32(b)+24)
if p==0{goto g
}
T= *_i32(a,uint32(p))
aZ= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aZ].(func(*base.Module,int32))(m,p)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if T==0{goto g
}
q=T
R:U= *_i32(a,uint32(q))
a1= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[a1].(func(*base.Module,int32))(m,q)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if U!=0{q=U
goto R
}
g:r= *_i32(a,uint32(b)+56)
if r!=0{goto S
}
T:a7= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[a7].(func(*base.Module,int32))(m,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
u:n= *_i32(a,uint32(b)+4)
if n==0{goto h
}
R= *_i32(a,uint32(n))
aT= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aT].(func(*base.Module,int32))(m,n)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if R==0{goto h
}
o=R
U:S= *_i32(a,uint32(o))
aV= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aV].(func(*base.Module,int32))(m,o)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if S!=0{o=S
goto U
}
h:aX= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aX].(func(*base.Module,int32))(m,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
B:k= *_i32(a,uint32(b)+4)
if k==0{goto i
}
P= *_i32(a,uint32(k))
aN= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aN].(func(*base.Module,int32))(m,k)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if P==0{goto i
}
l=P
V:Q= *_i32(a,uint32(l))
aP= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aP].(func(*base.Module,int32))(m,l)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if Q!=0{l=Q
goto V
}
i:aR= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aR].(func(*base.Module,int32))(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
v:i= *_i32(a,uint32(b)+24)
if i==0{goto j
}
K= *_i32(a,uint32(i))
aF= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aF].(func(*base.Module,int32))(m,i)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if K==0{goto j
}
j=K
W:L= *_i32(a,uint32(j))
aH= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aH].(func(*base.Module,int32))(m,j)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if L!=0{j=L
goto W
}
j:N= *_i32(a,uint32(b)+84)
if N!=0{goto X
}
Y:O= *_i32(a,uint32(b)+96)
if O!=0{goto Z
}
aa:aL= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aL].(func(*base.Module,int32))(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
E:aD= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aD].(func(*base.Module,int32))(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
C:g= *_i32(a,uint32(b)+4)
if g==0{goto k
}
H= *_i32(a,uint32(g))
aw= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aw].(func(*base.Module,int32))(m,g)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if H==0{goto k
}
h=H
ab:I= *_i32(a,uint32(h))
ay= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[ay].(func(*base.Module,int32))(m,h)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if I!=0{h=I
goto ab
}
k:J= *_i32(a,uint32(b)+32)
if J!=0{goto ac
}
ad:aB= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[aB].(func(*base.Module,int32))(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
w:e= *_i32(a,uint32(b)+32)
if e==0{goto l
}
E= *_i32(a,uint32(e))
ap= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[ap].(func(*base.Module,int32))(m,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if E==0{goto l
}
f=E
ae:F= *_i32(a,uint32(f))
ar= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[ar].(func(*base.Module,int32))(m,f)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if F!=0{f=F
goto ae
}
l:G= *_i32(a,uint32(b)+68)
if G!=0{goto af
}
ag:au= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[au].(func(*base.Module,int32))(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
t:Fn15879(m,b)
a=m.M
ao=m.ExcPending
if ao==0{goto b
}
a:return
af:Fn16058(m,G)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto ag
ac:Fn16058(m,J)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto ad
X:Fn15766(m,N)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto Y
Z:Fn16058(m,O)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto aa
S:V= *_i32(a,uint32(r))
if V!=0{goto ah
}
ai:a5= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[a5].(func(*base.Module,int32))(m,r)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto T
ah:a3= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[a3].(func(*base.Module,int32))(m,V)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto ai
M:w=aa
aj:ab= *_i32(a,uint32(w))
bj= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bj].(func(*base.Module,int32))(m,w)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if ab!=0{w=ab
goto aj
}
goto N
O:bl= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bl].(func(*base.Module,int32))(m,ac)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto P
H:af= *_i32(a,uint32(z)+16)
if af!=0{goto ak
}
ag=z
al:bv= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[bv].(func(*base.Module,int32))(m,ag)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto I
ak:Fn15686(m,af)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(b)+24)
ag=bu
goto al
J:c=ah
am:ai= *_i32(a,uint32(c))
aj= *_i32(a,uint32(c)+16)
if aj!=0{goto an
}
m:by= *(*int32)(unsafe.Add(a,_consts[97]))
m.T0[by].(func(*base.Module,int32))(m,c)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if ai!=0{c=ai
goto am
}
goto K
an:Fn15686(m,aj)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto m
goto m
}
func Fn16953(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aq,b,N,O,ar,as,P,Q,R,S,c,at,au,p,av,q int32
var aw,r,ax,ay,s,az,aA,k,l,T,U,aB,V,aC,W,aD int32
var aE,t,u,v,X,aF,aG,Y,Z,aH,aI,w,aJ,aK,aL,x int32
var aM,y,f,aN,aO,aP,aa,ab,z,g,aQ,aR,A,aS,ac,aT int32
var aU,ad,aV,aW,B,aX,aY,aZ,a0,ae,C,af,D,a1,a2,E int32
var a3,a4,a5,F,a6,j,G,n,ag,ah,a7,a8,d,a9,ba,bb int32
var bc,ai,bd,be,bf,bg,bh,aj,bi,ak,bj,bk,al,H,bl,bm int32
var I,bn,J,bo,bp,K,bq,o,am,br,bs,bt,an,bu,bv,ao int32
var e,bw,bx,L,by,h,i,bz,bA,bB,ap int32
aq=m.G0
b=aq-32
m.G0=b
*_i32(a,uint32(b)+28)=0
N= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(l0)+12)
ar= *_i32(a,uint32(O)+116)
as=int32(*_u8(a,uint32(ar)+40))
if as&8!=0{goto d
}
P= *_i32(a,uint32(O))
if P<772{goto d
}
if P==65536{goto d
}
Q= *_i32(a,uint32(l1)+8)
if Q!=0{goto i
}
j:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9133899,1203,8806597)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
p=0
Fn16899(m,l0,50,282,p,p)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e=p
b:h=e
i=0
c:bz= *_i32(a,uint32(b)+28)
Fn18829(m,bz,9133899,1307)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn18570(m,i)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ap=h
k:m.G0=b+32
return ap
g:Fn17928(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn17929(m,9133899,1285,8806597)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
L=0
Fn16899(m,l0,50,159,L,L)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
h=L
i=d
goto c
d:y= *_i32(a,uint32(l1)+8)
if 3<=uint32(y){goto l
}
m:Fn17928(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn17929(m,9133899,1228,8806597)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
A=0
Fn16899(m,l0,50,159,A,A)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
e=A
goto b
n: *_i32(a,uint32(l1)+8)=R-c
q=S+1
*_i32(a,uint32(l1))=q+c
aw= *_i32(a,uint32(l0)+60)
if aw!=0{goto o
}
if c==0{goto d
}
Fn17928(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17929(m,9133899,1220,8806597)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
x=0
Fn16899(m,l0,50,282,x,x)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
e=x
goto b
i:R=Q-1
S= *_i32(a,uint32(l1))
c=int32(*_u8(a,uint32(S)))
if uint32(c)<=uint32(R){goto n
}
goto j
a:return 0
o:r= *_i32(a,uint32(l0)+2624)
if r==0{goto p
}
aA= *_i32(a,uint32(l0)+2628)
if c==aA{goto q
}
r:Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9133899,1214,8806597)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
w=0
Fn16899(m,l0,50,282,w,w)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
e=w
goto b
p:if c==0{goto d
}
Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9133899,1209,8806597)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
s=0
Fn16899(m,l0,50,282,s,s)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e=s
goto b
q:k=0
if c==k{goto s
}
if c!=1{goto t
}
v=k
X=k
u:aF=int32(*_u8(a,uint32(q+v)))
aG=int32(*_u8(a,uint32(r+v)))
Y=X|(aF^aG)
v:Z=Y
w:if Z==0{goto d
}
goto r
s:Z=0
goto w
t:l=k
T=k
x:U=q+l
aB=int32(*_u8(a,uint32(U)))
V=r+l
aC=int32(*_u8(a,uint32(V)))
W=1
aD=int32(*_u8(a,uint32(U+W)))
aE=int32(*_u8(a,uint32(V+W)))
t=T|(aB^aC)|(aD^aE)
u=l+2
if c&-2!=u{l=u
T=t
goto x
}
if c&1==0{Y=t
goto v
}
v=u
X=t
goto u
y:if g==0{goto z
}
ac= *_i32(a,uint32(l0)+12)
aT= *_i32(a,uint32(ac)+116)
aU=int32(*_u8(a,uint32(aT)+40))
if aU&8!=0{goto h
}
ad= *_i32(a,uint32(ac))
if ad<772{goto h
}
if ad==65536{j=g
G=g
n=z
goto e
}
if uint32(g)<=2{goto A
}
aY=int32(*_u8(a,uint32(f)+5))
aZ=int32(*_u8(a,uint32(f)+4))
a0=int32(*_u8(a,uint32(f)+3))
ae=6
C=y-ae
*_i32(a,uint32(l1)+8)=C
af=f+ae
*_i32(a,uint32(l1))=af
D=aY|(aZ<<8|a0<<16)
if D==0{goto B
}
if uint32(D)<=uint32(C){j=D
G=C
n=af
goto e
}
Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9133899,1262,8806597)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
F=0
Fn16899(m,l0,50,159,F,F)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
e=F
goto b
l:f= *_i32(a,uint32(l1))
aN=int32(*_u8(a,uint32(f)+2))
aO=int32(*_u8(a,uint32(f)+1))
aP=int32(*_u8(a,uint32(f)))
aa=3
ab=y-aa
*_i32(a,uint32(l1)+8)=ab
z=f+aa
*_i32(a,uint32(l1))=z
g=aN|(aO<<8|aP<<16)
if ab==g{goto y
}
goto m
z:ap=1
goto k
e: *_i32(a,uint32(l1)+8)=G-j
*_i32(a,uint32(b)+12)=n
ag=j+n
*_i32(a,uint32(l1))=ag
ah=0
a7= *_i32(a,uint32(N))
a8= *_i32(a,uint32(N)+672)
d=Fn20004(m,b+12,j,a7,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if d!=0{goto C
}
D:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9133899,1268,8806597)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ai=0
Fn16899(m,l0,50,159,ai,ai)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
h=ah
i=d
goto c
h:j=g
G=g
n=z
goto e
A:Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9133899,1249,8806597)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
B=0
Fn16899(m,l0,50,159,B,B)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e=B
goto b
B:Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9133899,1254,8806597)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
E=0
Fn16899(m,l0,50,349,E,E)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
e=E
goto b
E:be=Fn18569(m,d)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto F
}
ak= *_i32(a,uint32(l0)+12)
bj= *_i32(a,uint32(ak)+116)
bk=int32(*_u8(a,uint32(bj)+40))
if bk&8!=0{goto f
}
al= *_i32(a,uint32(ak))
if al<772{goto f
}
if al==65536{goto f
}
H= *_i32(a,uint32(l1)+8)
if H!=g-j-3{goto G
}
if uint32(H)<2{goto g
}
J= *_i32(a,uint32(l1))
bo=int32(*_u8(a,uint32(J)))
bp=int32(*_u8(a,uint32(J)+1))
K=bo<<8|bp
if K!=H-2{goto g
}
bq= *_i32(a,uint32(l1)+4)
o=0
*_i32(a,uint32(l1)+8)=o
am=J+2
*_i32(a,uint32(b)+16)=am
*_i32(a,uint32(b)+24)=K
*_i32(a,uint32(l1))=K+am
*_i32(a,uint32(b)+20)=bq
br=Fn16750(m,l0,b+16,65536,b+28,o,1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==0{h=o
i=d
goto c
}
bt= *_i32(a,uint32(b)+28)
an=0
bu=Fn16752(m,l0,65536,bt,an,an,1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{h=o
i=d
goto c
}
f:ao=1
if l2==0{h=ao
i=d
goto c
}
*_i32(a,uint32(l2))=d
e=ao
goto b
C:ba= *_i32(a,uint32(b)+12)
if ba==ag{goto E
}
goto D
F:Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9133899,1273,8806597)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
aj=0
Fn16899(m,l0,80,239,aj,aj)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
h=ah
i=d
goto c
G:Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9133899,1280,8806597)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
I=0
Fn16899(m,l0,50,271,I,I)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
h=I
i=d
goto c
}
func Fn17093(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,bc,b,S,T,bd,be,U,V,bf,W,bg,X,Y,Z,bh int32
var aa,g,D,E,ab,ac,ad,ae,s,F,bi,af,h,G,t,i int32
var ag,ah,ai,aj,bj,ak,al,bk,bl,am,bm,an,H,l,ao,n int32
var u,ap,aq,ar,as,at,e,o,j,I,au,bn,av,aw,ax,ay int32
var az,aA,aB,v,w,bo,bp,bq,aC,br,J,aD,aE,aF,aG,aH int32
var K,bs,aI,aJ,aK,aL,L,f,p,N,aM,aN,aO,aP,O,aQ int32
var aR,bt,aS,aT,aU,aV,aW,aX,x,aY,y,aZ,a0,bu,a1,a2 int32
var bv,a3,a4,P,a5,bw,z,Q,A,a6,bx,by,a7,bz,a8,a9 int32
var B,C,ba,bb,q,bA,bB,bC,bD,R,k,c,d int32
r=0
bc=m.G0
b=bc-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
S= *_i32(a,uint32(l3)+16)
if S==r{goto g
}
T= *_i32(a,uint32(S)+24)
if T==0{goto g
}
bd=m.T0[T].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
c=bd
d=b
a:m.G0=d+16
return c
g:U=int32(*_u8(a,uint32(l3)))
if U==0{goto o
}
W= *_i32(a,uint32(l0))
if W==0{goto p
}
if U==5{goto q
}
bg= *_i32(a,uint32(l3)+4)
X=bg
r:if X!= -4{goto h
}
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y))
*_i32(a,uint32(l2))=Z
g=Y+4
D=Z
i:E= -2
switch D+1{case 0:c=E
d=b
goto a
default:case 2:goto s
case 3,11:goto t
case 4:goto u
case 6:goto v
case 7:goto w
}
q= *_i32(a,uint32(g))
bA= *_i32(a,uint32(l3)+20)
if bA!=2048{goto j
}
bB=int32(*_u8(a,uint32(q)+12))
if bB&16==0{goto j
}
if l1==0{c=E
d=b
goto a
}
*_i32(a,uint32(q))=0
*_i32(a,uint32(q)+8)=l1
c=E
d=b
goto a
b:return 0
q:aa= *_i32(a,uint32(W)+4)
*_i32(a,uint32(l2))=aa
g=l0
D=aa
goto i
h:bh= *_i32(a,uint32(l2))
g=l0
D=bh
goto i
o:V= *_i32(a,uint32(l3)+4)
if V==1{goto h
}
bf= *_i32(a,uint32(l0))
if bf!=0{X=V
goto r
}
c= -1
d=b
goto a
p:c= -1
d=b
goto a
c:if l1==0{goto d
}
if k==0{goto d
}
if k==0{goto d
}
base.MemoryCopy(m,l1,R,k)
d:c=k
d=b
goto a
t:l= *_i32(a,uint32(g))
ao=0
if l1!=0{goto x
}
n=ao
y:if n!=0{goto z
}
ar=1
as= *_i32(a,uint32(l)+8)
if as==0{B=ar
C=b
goto e
}
at= *_i32(a,uint32(l))
if at==0{B=ar
C=b
goto e
}
e=at
o=as
j=r
A:I=int32(*_i8(a,uint32(o)))
au=1
bn=int32(*_u8(a,uint32(l)+5))
if bn&au==0{goto B
}
av=255
if 4294967168<uint32(I){f=av
p=au
goto f
}
aw=0
if I!= -128{f=av
p=aw
goto f
}
if 2<=uint32(e){goto C
}
L=aw
D:f=0-L
p=L
f:N=e+p
if j==0{A=N
a6=r
goto E
}
*_u8(a,uint32(j))=uint8(f)
aM=1
aN=f&aM
aO=e+o
aP=p+j+e
if e&aM!=0{goto F
}
aT=aO
aU=aN
aV=aP
aW=e
G:if e==1{z=N
Q=j
goto k
}
aX=2
x=aV-aX
aY=aW
y=aT-aX
aZ=aU
H:a0=1
bu=int32(*_u8(a,uint32(y+a0)))
a1=255
a2=aZ+(bu^f)&a1
*_u8(a,uint32(x+a0))=uint8(a2)
bv=int32(*_u8(a,uint32(y)))
a3=8
a4=(bv^f)&a1+int32(uint32(a2)>>(uint(a3)%32))
*_u8(a,uint32(x))=uint8(a4)
P=2
a5=aY-P
if a5!=0{x=x-P
aY=a5
y=y-P
aZ=int32(uint32(a4)>>(uint(a3)%32))
goto H
}
z=N
Q=j
k:A=z
a6=z+Q
E:if A<0{goto I
}
if n==0{B=A
C=b
goto e
}
a8=A
a9=a6
J: *_i32(a,uint32(n))=a9
B=a8
C=b
e:ba=C
bb=B
K:c=bb
d=ba
goto a
u:if l1!=0{goto L
}
h=0
M:G=0
t= *_i32(a,uint32(g))
if t==G{H=G
goto l
}
i= *_i32(a,uint32(t))
if i==2147483647{H=G
goto l
}
if 0<i{goto N
}
if h==0{goto m
}
am= *_i32(a,uint32(h))
bm=0
*_u8(a,uint32(am))=uint8(bm)
an=am+1
O: *_i32(a,uint32(h))=an
m:H=i+1
l:c=H
d=b
goto a
s:s= -1
F= *_i32(a,uint32(g))
if F==s{c=s
d=b
goto a
}
bi= *_i32(a,uint32(l3)+4)
if bi== -4{goto n
}
af= *_i32(a,uint32(l3)+20)
if F!=0{goto P
}
if af==0{c=s
d=b
goto a
}
n: *_u8(a,uint32(b)+11)=uint8(F)
R=b+11
k=1
goto c
w:ab= -1
ac= *_i32(a,uint32(g))
ad= *_i32(a,uint32(ac)+16)
if ad==0{c=ab
d=b
goto a
}
ae= *_i32(a,uint32(ac)+12)
if ae!=0{R=ad
k=ae
goto c
}
c=ab
d=b
goto a
v:c=0
d=b
goto a
P:if af<=0{goto n
}
c=s
d=b
goto a
L:h=b+12
goto M
N:if h==0{goto m
}
ag= *_i32(a,uint32(h))
ah= *_i32(a,uint32(t)+12)
ai=ah&(ah<<28>>31)&7
*_u8(a,uint32(ag))=uint8(ai)
aj=ag+1
if i!=0{goto Q
}
R:ak=aj+i
al=ak-1
bk=int32(*_u8(a,uint32(al)))
bl=bk&(int32(255)<<(uint(ai)%32))
*_u8(a,uint32(al))=uint8(bl)
an=ak
goto O
Q:bj= *_i32(a,uint32(t)+8)
base.MemoryCopy(m,aj,bj,i)
goto R
S:bw=0
*_u8(a,uint32(u))=uint8(bw)
z=1
Q=u
goto k
x:n=b+12
goto y
z:u= *_i32(a,uint32(n))
ap= *_i32(a,uint32(l)+8)
if ap!=0{goto T
}
U:if u!=0{goto S
}
a8=1
a9=r
goto J
T:aq= *_i32(a,uint32(l))
if aq!=0{e=aq
o=ap
j=u
goto A
}
goto U
B:f=ao
p=base.B2i32(I<0)
goto f
C:ax=e-1
ay=3
az=ax&ay
aA=0
if uint32(ay)<=uint32(e-2){goto V
}
aE=aA
aF=1
W:aG=aE
aH=az
K=aF+o
X:bs=int32(*_u8(a,uint32(K)))
aI=aG|bs
aJ=1
aK=aH-aJ
if aK!=0{aG=aI
aH=aK
K=K+aJ
goto X
}
aL=aI
Y:L=base.B2i32(aL!=0)
goto D
V:aB=aA
v=0
Z:w=o+v
bo=int32(*_u8(a,uint32(w+1)))
bp=int32(*_u8(a,uint32(w+2)))
bq=int32(*_u8(a,uint32(w+3)))
aC=4
br=int32(*_u8(a,uint32(w+aC)))
J=aB|bo|bp|bq|br
aD=v+aC
if ax&-4!=aD{aB=J
v=aD
goto Z
}
if az==0{aL=J
goto Y
}
aE=J
aF=v+5
goto W
F:O=1
aQ=aP-O
aR=aO-O
bt=int32(*_u8(a,uint32(aR)))
aS=aN+(bt^f&255)
*_u8(a,uint32(aQ))=uint8(aS)
aT=aR
aU=int32(uint32(aS)>>8)
aV=aQ
aW=e-O
goto G
I:Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
Fn17929(m,9121468,213,9232800)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
a7=0
Fn17930(m,13,223,a7,a7)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
ba=b
bb=0
goto K
j:bC= *_i32(a,uint32(q))
bD= *_i32(a,uint32(q)+8)
R=bD
k=bC
goto c
}
func Fn17181(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aj,o,b,w,ak,al,x,am,y,an,ao,ap,h,z,A,B int32
var i,C,p,j,aq,k,ar,as,at,q,r,D,E,F,G,s int32
var au,H,I,J,K,L,av,aw,N,O,ax,ay,az,aA,t,u int32
var aB,aC,aD,P,aE,aF,aG,e,f,Q,R,aH,v,S,aI,d int32
var aJ,T,aK,U,aL,aM,l,V,aN,W,X,aO,aP,aQ,aR,aS int32
var aT,Y,aU,aV,aW,Z,aX,aY,aa,ab,aZ,a0,a1,n,a2,ac int32
var a3,a4,a5,a6,a7,a8,ad,a9,ba,bb,ae,bc,bd,be,bf,bg int32
var bh,bi,bj,bk,bl,bm,af,g,bn,bo,ag,bp,bq,br,bs,ah int32
var bt,bu,bv,c int32
var ai int64
_=bl
aj=m.G0
o=aj-16
m.G0=o
b= *_i32(a,uint32(l0)+40)
switch l1-1{case 0:goto f
case 1:goto g
case 2:goto h
case 3,4,5,6,7,8,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27:goto i
case 9:goto j
case 10:goto k
case 11:goto l
case 12:goto m
case 28:goto n
default:}
switch l1-101{case 0:goto o
default:case 15:goto p
case 16:goto q
case 21:goto r
}
i:ag= *_i32(a,uint32(l0)+44)
if ag==0{goto s
}
bp=Fn17205(m,ag,l1,l2,l3)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
c=bp
a:m.G0=o+16
return c
t:br=Fn17205(m,Z,11,l2,l3)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
ah= *_i32(a,uint32(l0)+44)
bt= *_i32(a,uint32(ah)+32)
*_i32(a,uint32(l0)+32)=bt
bu= *_i32(a,uint32(l0)+28)
bv= *_i32(a,uint32(ah)+28)
*_i32(a,uint32(l0)+28)=bu|bv&15
c=br
goto a
n:bl=Fn17178(m,l0,o+15,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
af= *_i32(a,uint32(b)+12)
if l2<af{goto u
}
g=af
v:if g==0{c=g
goto a
}
bn= *_i32(a,uint32(b)+8)
bo= *_i32(a,uint32(b)+16)
base.MemoryCopy(m,l3,bn+bo,g)
c=g
goto a
l:bf= *_i32(a,uint32(b))
bg=Fn17218(m,l3,117,bf,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
if 0<bg{goto w
}
x:c=0
goto a
k:Z= *_i32(a,uint32(l0)+44)
if Z==0{goto y
}
aX= *_i32(a,uint32(b)+24)
if aX<=0{goto t
}
aY= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aY& -16
aa= *_i32(a,uint32(b)+24)
if 0<aa{goto z
}
A: *_i64(a,uint32(b)+24)=0
a9= *_i32(a,uint32(l0)+44)
ba=Fn17205(m,a9,11,l2,l3)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
ae= *_i32(a,uint32(l0)+44)
bc= *_i32(a,uint32(ae)+32)
*_i32(a,uint32(l0)+32)=bc
bd= *_i32(a,uint32(l0)+28)
be= *_i32(a,uint32(ae)+28)
*_i32(a,uint32(l0)+28)=bd|be&15
c=ba
goto a
o:aP= *_i32(a,uint32(l0)+44)
if aP==0{goto B
}
aQ= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aQ& -16
aR= *_i32(a,uint32(l0)+44)
aS=Fn17205(m,aR,101,l2,l3)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
Y= *_i32(a,uint32(l0)+44)
aU= *_i32(a,uint32(Y)+32)
*_i32(a,uint32(l0)+32)=aU
aV= *_i32(a,uint32(l0)+28)
aW= *_i32(a,uint32(Y)+28)
*_i32(a,uint32(l0)+28)=aV|aW&15
c=aS
goto a
q:if l3==0{e=l2
f=l2
goto d
}
aE= *_i32(a,uint32(l3))
if aE==0{goto C
}
aG= *_i32(a,uint32(b))
e=aG
f=l2
d:Q= *_i32(a,uint32(b)+20)
R= *_i32(a,uint32(b)+8)
if e<4097{d=R
goto e
}
aH= *_i32(a,uint32(b))
if e==aH{d=R
goto e
}
v=0
if l2<=v{c=v
goto a
}
S=Fn18826(m,l2,9130557,329)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
if S==0{c=v
goto a
}
d=S
e:if f<4097{l=Q
goto c
}
aJ= *_i32(a,uint32(b)+4)
if f==aJ{l=Q
goto c
}
T=Fn18826(m,l2,9130557,334)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if T!=0{l=T
goto c
}
U=0
aL= *_i32(a,uint32(b)+8)
if d==aL{c=U
goto a
}
Fn18829(m,d,9130557,337)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
c=U
goto a
r:az= *_i32(a,uint32(b))
if l2<=az{goto D
}
t=0
if l2<=t{c=t
goto a
}
u=Fn18826(m,l2,9130557,298)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if u==0{c=t
goto a
}
aC= *_i32(a,uint32(b)+8)
Fn18829(m,aC,9130557,301)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(b)+8)=u
P=u
E: *_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+16)=0
if l2!=0{goto F
}
G:c=1
goto a
j:N= *_i32(a,uint32(b)+12)
if N!=0{c=N
goto a
}
O= *_i32(a,uint32(l0)+44)
if O==0{goto H
}
ax=Fn17205(m,O,10,l2,l3)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
c=ax
goto a
m:K= *_i32(a,uint32(b)+24)
if K!=0{c=K
goto a
}
L= *_i32(a,uint32(l0)+44)
if L==0{goto I
}
av=Fn17205(m,L,13,l2,l3)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
c=av
goto a
p:h= *_i32(a,uint32(b)+12)
if h<=0{goto J
}
z=h&3
A= *_i32(a,uint32(b)+16)
B= *_i32(a,uint32(b)+8)
i=0
if 4<=uint32(h){goto K
}
D=i
E=i
L:F=z
G=D
s=B+(E+A)
M:au=int32(*_u8(a,uint32(s)))
H=G+base.B2i32(au==10)
I=1
J=F-I
if J!=0{F=J
G=H
s=s+I
goto M
}
c=H
goto a
h:ap= *_i32(a,uint32(b)+24)
c=ap
goto a
g:x=0
am= *_i32(a,uint32(b)+12)
if x<am{c=x
goto a
}
y= *_i32(a,uint32(l0)+44)
if y==0{goto N
}
an=Fn17205(m,y,2,l2,l3)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
c=an
goto a
f:ai=0
*_i64(a,uint32(b)+12)=ai
*_i64(a,uint32(b)+24)=ai
w= *_i32(a,uint32(l0)+44)
if w==0{goto O
}
ak=Fn17205(m,w,1,l2,l3)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
c=ak
goto a
O:c=0
goto a
b:return 0
N:c=1
goto a
J:c=0
goto a
K:C=i
p=i
P:j=p+(A+B)
aq=int32(*_u8(a,uint32(j)))
k=10
ar=int32(*_u8(a,uint32(j+1)))
as=int32(*_u8(a,uint32(j+2)))
at=int32(*_u8(a,uint32(j+3)))
q=C+base.B2i32(aq==k)+base.B2i32(ar==k)+base.B2i32(as==k)+base.B2i32(at==k)
r=p+4
if h&2147483644!=r{C=q
p=r
goto P
}
if z==0{c=q
goto a
}
D=q
E=r
goto L
I:c=0
goto a
H:c=0
goto a
D:aA= *_i32(a,uint32(b)+8)
P=aA
goto E
F:base.MemoryCopy(m,P,l3,l2)
goto G
C:aF= *_i32(a,uint32(b)+4)
e=l2
f=aF
goto d
c:V= *_i32(a,uint32(b)+8)
if d!=V{goto Q
}
R:W=1
X= *_i32(a,uint32(b)+20)
if X==l{c=W
goto a
}
Fn18829(m,X,9130557,349)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
*_i32(a,uint32(b)+20)=l
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+4)=f
c=W
goto a
Q:Fn18829(m,V,9130557,342)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
*_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b)+12)=0
*_i32(a,uint32(b))=e
goto R
B:c=0
goto a
y:c=0
goto a
z:ab=aa
S:aZ= *_i32(a,uint32(l0)+44)
a0= *_i32(a,uint32(b)+20)
a1= *_i32(a,uint32(b)+28)
n=Fn17210(m,aZ,a0+a1,ab)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
ac= *_i32(a,uint32(l0)+44)
a3= *_i32(a,uint32(ac)+32)
*_i32(a,uint32(l0)+32)=a3
a4= *_i32(a,uint32(l0)+28)
a5= *_i32(a,uint32(ac)+28)
*_i32(a,uint32(l0)+28)=a4|a5&15
if n<=0{c=n
goto a
}
a6= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=a6+n
a7= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=a7-n
a8= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a8& -16
ad= *_i32(a,uint32(b)+24)
if 0<ad{ab=ad
goto S
}
goto A
w:bi= *_i32(a,uint32(b)+4)
bj=Fn17218(m,l3,117,bi,1)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if 0<bj{c=1
goto a
}
goto x
u:g=l2
goto v
s:c=0
goto a
}
func Fn18410(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,ac,ad,ae,b,af,ag,ah,C,ai,aj,q,ak,al,D,am int32
var an,ao,ap,aq,r,ar,E,F,as,at,s,au,t,av,g,l int32
var j,G,H,aw,ax,ay,az,aA,aB,aC,aD,aE,u,aF,I,aG int32
var J,aH,K,aI,aJ,aK,L,aL,aM,e,N,aN,aO,aP,v,aQ int32
var aR,aS,aT,w,aU,aV,aW,O,aX,P,Q,aY,aZ,a0,a1,a2 int32
var a3,a4,x,a5,n,a6,R,S,a7,c,f,h,a8,a9,ba,y int32
var bb,bc,T,bd,U,i,be,bf,bg,z,bh,V,bi,bj,W,bk int32
var bl,bm,bn,X,bo,Y,bp,bq,Z,br,bs,bt,bu,aa,bv,bw int32
var bx,A,by,bz,bA,B,bB,k,bC,bD,ab,d,bE,bF,bG,o int32
p=0
ac=m.G0
ad=m.G4
if ac-ad<65536{goto n
}
ae=m.G0
b=ae-16
m.G0=b
*_i32(a,uint32(b)+12)=0
if l0!=0{goto o
}
p:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9126581,42,8499223)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
C=0
Fn17930(m,6,134,C,C)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
o=p
d:m.G0=b+16
return o
n:base.Wasm_trap_unreachable()
for{}
q:Fn18624(m,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0))=l1
q= *_i32(a,uint32(l0)+64)
if q==0{goto r
}
if l3==0{goto g
}
an= *_i32(a,uint32(l3))
ao= *_i32(a,uint32(q))
if an==ao{goto g
}
Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9126581,54,8499223)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
r=0
Fn17930(m,6,101,r,r)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
o=r
goto d
o:af= *_i32(a,uint32(l0)+12)
if af!=0{goto q
}
goto p
a:return 0
b:Fn18624(m,l0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(l0))=0
bF= *_i32(a,uint32(b)+12)
Fn18433(m,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
o=d
goto d
r:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9126581,50,8499223)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
D=0
Fn17930(m,6,154,D,D)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d=p
goto b
g:E= *_i32(a,uint32(l0)+16)
F= *_i32(a,uint32(q)+48)
if F==0{goto h
}
if F==E{goto h
}
Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9126581,62,8499223)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
s=0
Fn17930(m,6,786691,s,s)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=s
goto b
h:t=Fn18429(m,E,14)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if t!=0{goto s
}
Fn17928(m)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17929(m,9126581,68,8499223)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
B=0
Fn17930(m,6,134,B,B)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
d=B
goto b
c:bC= *_i32(a,uint32(b)+12)
Fn18433(m,bC)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
ab=0
*_i32(a,uint32(b)+12)=ab
if ab<k{o=1
goto d
}
d=k
goto b
s:g=0
l=1
j=p
t:if g==0{goto i
}
G= *_i32(a,uint32(g)+16)
H=1
*_i32(a,uint32(g)+16)=G-H
if H<G{goto i
}
aw= *_i32(a,uint32(g)+4)
Fn18829(m,aw,9126581,443)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(g)+12)
Fn18963(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn18829(m,g,9126581,446)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
i:aB= *_i32(a,uint32(b)+12)
Fn18433(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+12)=0
if l==1{goto u
}
aG= *_i32(a,uint32(l0)+16)
J= *_i32(a,uint32(aG)+20)
aH= *_i32(a,uint32(l0)+8)
K=Fn18053(m,J,14,t,aH,11513,11514,11515)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if K!=0{e=K
N=J
goto j
}
Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9126581,117,8499223)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
L=0
Fn17930(m,6,150,L,L)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d= -2
goto b
v:if f==0{goto w
}
*_i32(a,uint32(l0)+20)=c
bc= *_i32(a,uint32(c)+20)
T= *_i32(a,uint32(c)+12)
if T==0{goto x
}
bd= *_i32(a,uint32(T)+108)
U=bd
y:i=m.T0[bc].(func(*base.Module,int32)int32)(m,U)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(l0)+24)=i
if i==0{goto z
}
if l1!=8192{goto A
}
if h!=0{goto B
}
Z= *_i32(a,uint32(c)+32)
if Z==0{goto k
}
br=m.T0[Z].(func(*base.Module,int32,int32,int32)int32)(m,i,f,l2)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
k=br
goto c
e:if f==0{goto C
}
D:goto v
j:aN= *_i32(a,uint32(l0)+16)
aO= *_i32(a,uint32(aN)+12)
aP= *_i32(a,uint32(l0)+8)
v=Fn18430(m,N,aO,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(b)+12)=v
if v==0{goto E
}
aR= *_i32(a,uint32(l0)+64)
aS= *_i32(a,uint32(l0)+4)
aT= *_i32(a,uint32(l0)+8)
w=Fn18564(m,aR,aS,b+12,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if l3==0{n=j
goto f
}
if w==0{n=j
goto f
}
aV= *_i32(a,uint32(l0)+4)
aW= *_i32(a,uint32(l0)+8)
O=Fn18564(m,l3,aV,b+12,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if O!=0{n=O
goto f
}
P= *_i32(a,uint32(e)+16)
Q=1
*_i32(a,uint32(e)+16)=P-Q
if P<=Q{goto F
}
G:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9126581,146,8499223)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
x=0
Fn17930(m,6,134,x,x)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
d=x
goto b
H:aM= *_i32(a,uint32(u)+12)
e=u
N=aM
goto j
u:aD= *_i32(a,uint32(l0)+4)
aE= *_i32(a,uint32(l0)+8)
u=Fn18051(m,aD,14,t,aE,11513,11514,11515)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if u!=0{goto H
}
I=0
c=I
f=I
h=j
goto e
l:Fn18433(m,v)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
c=e
f=R
h=S
goto e
E:R=0
S=j
goto l
f:a6= *_i32(a,uint32(b)+12)
if a6!=0{c=e
f=w
h=n
goto e
}
R=w
S=n
goto l
F:aY= *_i32(a,uint32(e)+4)
Fn18829(m,aY,9126581,443)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(e)+12)
Fn18963(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn18829(m,e,9126581,446)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto G
C:if uint32(l)<2{g=c
l=l+1
j=h
goto t
}
goto D
w:Fn18412(m,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9126581,157,8499223)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
y=0
Fn17930(m,6,134,y,y)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
d=y
goto b
x:U=0
goto y
z:Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9126581,165,8499223)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
z=0
Fn17930(m,6,134,z,z)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
d=z
goto b
I:Fn17928(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn17929(m,9126581,195,8499223)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
A=0
Fn17930(m,6,134,A,A)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
d=A
goto b
A:if l1!=4096{goto I
}
if h!=0{goto J
}
W= *_i32(a,uint32(c)+24)
if W==0{goto m
}
bk=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,i,f,l2)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
k=bk
goto c
m:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9126581,177,8499223)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
X=0
Fn17930(m,6,150,X,X)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
d= -2
goto b
J:V= *_i32(a,uint32(c)+64)
if V==0{goto m
}
bi=m.T0[V].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,f,h,l2)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
k=bi
goto c
k:Fn17928(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn17929(m,9126581,189,8499223)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
aa=0
Fn17930(m,6,150,aa,aa)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
d= -2
goto b
B:Y= *_i32(a,uint32(c)+68)
if Y==0{goto k
}
bp=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,f,h,l2)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
k=bp
goto c
}
func Fn19112(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Y,Z,aa,b,q,e,ab,ac,ad,r,ae,af,s,ag,ah,ai int32
var aj,ak,B,al,am,c,h,an,ao,ap,aq,ar,as,C,at,au int32
var D,av,E,aw,ax,ay,az,F,aA,t,aB,aC,aD,G,aE,H int32
var aF,aG,aH,aI,aJ,u,i,aK,v,aL,w,aM,I,aN,aO,aP int32
var aQ,aR,aS,aT,aU,aV,aW,x,aX,J,n,K,aY,aZ,a0,y int32
var j,k,a1,a2,a3,a4,a5,a6,a7,z,L,N,a8,a9,ba,O int32
var bb,bc,P,bd,be,Q,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,g,R,bu,S,bv,bw,bx,by,bz,bA,bB int32
var T,bC,U,bD,bE,bF,d,bG,f,bH,V,l,o,bI,bJ,bK int32
var p,bL,W,bM,X,bN,A,bO,bP,bQ,bR,bS,bT int32
_,_,_,_,_=ah,al,bq,bv,bE
Y=m.G0
Z=m.G4
if Y-Z<65536{goto o
}
aa=m.G0
b=aa-48
m.G0=b
q=0
*_i32(a,uint32(b)+44)=q
*_i32(a,uint32(b)+40)=q
*_i32(a,uint32(b)+36)=q
e=Fn19435(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if e!=0{goto p
}
q:if e==0{goto r
}
s=Fn17151(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if s==0{d=0
goto b
}
ah=Fn17932(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn19123(m,l0,b+44,b+40,b+36,b+28)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto s
}
B=s
t:al=Fn17935(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c=B
e:h= *_i32(a,uint32(b)+44)
an=Fn37990(m,h,9292999)
a=m.M
if an==0{goto g
}
ao=Fn37990(m,h,9292994)
a=m.M
if ao==0{goto g
}
ap=Fn37990(m,h,9292974)
a=m.M
if ap!=0{goto u
}
g:aq= *_i32(a,uint32(c))
if aq!=0{goto v
}
au=Fn37990(m,h,9292974)
a=m.M
D=Fn20027(m,l2,l3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(c))=D
if D==0{d=c
goto b
}
if au!=0{goto w
}
E=11777
x:y=E
j=0
k=c
h:a1= *_i32(a,uint32(b)+40)
a2=Fn19118(m,a1,b+8)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{d=c
goto b
}
a4= *_i32(a,uint32(b)+36)
a5=Fn19119(m,b+8,a4,b+28,0,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{d=c
goto b
}
a7= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+32)=a7
z= *_i32(a,uint32(b)+28)
if j!=0{goto y
}
bb=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,k,b+32,z)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto c
}
P=170
z:Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9125233,P,8429810)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Q=0
Fn17930(m,9,524301,Q,Q)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
d=c
b:Fn17152(m,d)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
f=e
i:if f==0{goto A
}
bH= *_i32(a,uint32(f))
V=bH
B:if 0<V{goto C
}
D:if f!=0{goto E
}
j:A=0
k:bO= *_i32(a,uint32(b)+44)
Fn18829(m,bO,9125233,211)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(b)+40)
Fn18829(m,bQ,9125233,212)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(b)+36)
Fn18829(m,bS,9125233,213)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
m.G0=b+48
return A
o:base.Wasm_trap_unreachable()
for{}
a:return 0
p: *_i32(a,uint32(e)+24)=11776
goto q
r:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9125233,70,8429810)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
r=0
Fn17930(m,9,524303,r,r)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17152(m,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f=r
goto i
l:R=Fn17921(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if R<0{goto F
}
S=8388607
G:if S&R==108{goto H
}
bE=Fn17935(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
d=g
goto b
s:g=s
goto l
I:g=c
goto l
c:bk= *_i32(a,uint32(b)+44)
Fn18829(m,bk,9125233,181)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(b)+44)=0
bm= *_i32(a,uint32(b)+40)
Fn18829(m,bm,9125233,183)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(b)+40)=0
bo= *_i32(a,uint32(b)+36)
Fn18829(m,bo,9125233,185)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(b)+36)=0
bq=Fn17932(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=Fn19123(m,l0,b+44,b+40,b+36,b+28)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{B=c
goto t
}
goto I
m:bg=Fn19118(m,K,c+12)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{d=c
goto b
}
bi= *_i32(a,uint32(b)+36)
*_i32(a,uint32(c)+36)=bi
bj= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+32)=bj
*_i32(a,uint32(b)+36)=0
goto c
J:y=11770
j=0
k=c+4
goto h
K:H=0
if h==t{u=H
goto n
}
aF=Fn37990(m,h,9171546)
a=m.M
if aF==0{u=H
goto n
}
aG=0
*_u8(a,uint32(t-1))=uint8(aG)
aH= *_i32(a,uint32(b)+44)
aI=Fn18586(m,aH)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
u=aI
n: *_i64(a,uint32(c)+32)=0
i=Fn18827(m,48,9118582,20)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if i!=0{goto L
}
n=0
M: *_i32(a,uint32(c)+8)=n
if n==0{d=c
goto b
}
K= *_i32(a,uint32(b)+40)
aY=Fn37997(m,K)
a=m.M
if 10<aY{goto m
}
aZ= *_i32(a,uint32(b)+44)
a0=Fn37990(m,aZ,9171546)
a=m.M
if a0==0{goto m
}
y=11778
j=u
k=n+12
goto h
N:d=0
goto b
u:aw=Fn37990(m,h,9257269)
a=m.M
if aw==0{goto O
}
t=Fn38006(m,h,9171829)
a=m.M
if t==0{goto c
}
aB= *_i32(a,uint32(c)+8)
if aB==0{goto K
}
aC=Fn19448(m,e,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{d=c
goto b
}
G=Fn17151(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if G!=0{c=G
goto e
}
goto N
v:ar=Fn19448(m,e,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{d=c
goto b
}
C=Fn17151(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if C!=0{c=C
goto e
}
d=0
goto b
w:E=312
goto x
O:ax= *_i32(a,uint32(c)+4)
if ax==0{goto J
}
ay=Fn19448(m,e,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{d=c
goto b
}
F=Fn17151(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if F!=0{c=F
goto e
}
d=0
goto b
L:v=Fn17099(m,24126696)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(i)+4)=v
w=Fn17054(m,4)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(i)+8)=w
if w!=0{goto P
}
I=0
Q:if I==0{goto R
}
J=i
S:n=J
goto M
P:I=v
goto Q
R:Fn17140(m,v)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17052(m,w)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(i)+12)
Fn18570(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(i)+24)
if aR!=0{goto T
}
U:Fn18829(m,i,9118582,45)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9118582,28,8436522)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
x=0
Fn17930(m,13,524301,x,x)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
J=x
goto S
T:aS= *_i32(a,uint32(i)+20)
Fn18829(m,aS,9118582,44)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto U
y:L=b+32
N=Fn17064(m,j,k,L,z,l2,l3)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if N!=0{goto V
}
a9=Fn17063(m,j,k,L,z,l2,l3)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
O=a9
W:if O!=0{goto c
}
P=166
goto z
V:O=N
goto W
F:S=2147483647
goto G
H:bv=Fn17933(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(g))
if bx!=0{goto d
}
by= *_i32(a,uint32(g)+4)
if by!=0{goto d
}
bz= *_i32(a,uint32(g)+8)
if bz!=0{goto d
}
bA= *_i32(a,uint32(g)+36)
if bA!=0{goto d
}
Fn17152(m,g)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
A=e
goto k
d:T=Fn19448(m,e,g)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if T!=0{goto X
}
U=g
Y:Fn17152(m,U)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if T==0{f=e
goto i
}
A=e
goto k
X:U=0
goto Y
A:V= -1
goto B
C:l=0
Z:o=0
if f==o{p=o
goto f
}
if l<0{p=o
goto f
}
bI= *_i32(a,uint32(f))
if bI<=l{p=o
goto f
}
bJ= *_i32(a,uint32(f)+4)
bK= *_i32(a,uint32(bJ+l<<2))
p=bK
f:Fn17152(m,p)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
W=l+1
if f==0{goto aa
}
bM= *_i32(a,uint32(f))
X=bM
ab:if W<X{l=W
goto Z
}
goto D
aa:X= -1
goto ab
E:Fn19439(m,f)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto j
goto j
}
func Fn20423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,ao,ap,aq,D,E,ar,k,q,as,at,au,av,h,F,G int32
var aw,ax,ay,az,H,v,aA,l,i,aB,aC,aD,aE,I,J,aF int32
var aG,aH,aI,K,w,aJ,aK,aL,aM,L,N,O,P,Q,aN,aO int32
var aP,aQ,R,r,aR,S,n,T,aS,aT,aU,aV,U,V,d,x int32
var aW,aX,aY,aZ,W,X,Y,Z,aa,a0,a1,a2,a3,ab,y,j int32
var b,c,a4,a5,a6,a7,ac,ad,z,a8,a9,ba,bb,s,A,B int32
var bc,bd,be,bf,ae,t,af,o,ag,ah,bg,ai,bh,bi,aj,bj int32
var bk,bl,C,u,bm,bn,bo,bp,bq,br,bs,p,bt,bu,bv,bw int32
var ak,bx,by,al,bz,bA,e,bB,bC,am,f,bD int32
var bE,bF,bG,an,bH,bI,bJ,bK,bL int64
g=0
ao=m.G0
ap=m.G4
if ao-ap<65536{goto h
}
aq=m.G0
m.G0=aq-32
if uint32(l5)<16{f=g
goto b
}
if uint32(l3)<uint32(l5){f=g
goto b
}
if l1!=0{goto i
}
am=l5
j: *_i32(a,uint32(l2))=am
f=1
b:bD=m.G0
m.G0=bD+32
return f
h:base.Wasm_trap_unreachable()
for{}
i:D=int32(*_u8(a,uint32(l0)+80))
if D&16!=0{f=g
goto b
}
E= *_i32(a,uint32(l0)+76)
if D&2!=0{goto k
}
switch E{case 0:goto l
case 1:goto m
case 2:goto n
default:f=g
goto b
}
c:if e==0{f=g
goto b
}
bB=int32(*_u8(a,uint32(l0)+80))
bC=bB|16
*_u8(a,uint32(l0)+80)=uint8(bC)
am=e
goto j
k:switch E{case 0:goto o
case 1:goto p
case 2:default:f=g
goto b
}
aR=m.G0
S=16
n=aR-S
m.G0=n
if l5==S{goto q
}
V=l5&15
if V!=0{goto r
}
d=16
s:x=l5-d
aW= *_i32(a,uint32(l0)+112)
aX= *_i32(a,uint32(aW)+4)
aY=m.T0[aX].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,x)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{y=0
goto f
}
W=16-d
if W!=0{goto t
}
u:X=0
Y=base.B2i32(d==X)
if Y==X{goto v
}
w:Z=l1+x
aa=Z-16
if Y==0{goto x
}
y:a0= *_i32(a,uint32(l0)+112)
a1= *_i32(a,uint32(a0)+4)
a2=m.T0[a1].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,aa,n,16)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto z
}
ab=0
A:y=ab
f:m.G0=n+16
e=y
goto c
p:aA=m.G0
l=aA-16
m.G0=l
i=l5&15
if i==0{goto B
}
if l5==16{goto C
}
w=l5& -16
aJ= *_i32(a,uint32(l0)+112)
aK= *_i32(a,uint32(aJ)+4)
aL=m.T0[aK].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,w)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{r=0
goto e
}
L=16-i
if L!=0{goto D
}
E:N=0
O=base.B2i32(i==N)
if O==N{goto F
}
G:P=l1+w
Q=P-16
if O==0{goto H
}
I:aN= *_i32(a,uint32(l0)+112)
aO= *_i32(a,uint32(aN)+4)
aP=m.T0[aO].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,Q,l,16)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto J
}
R=0
K:r=R
e:m.G0=l+16
e=r
goto c
o:ar=m.G0
k=ar-16
m.G0=k
q=l5& -16
as= *_i32(a,uint32(l0)+112)
at= *_i32(a,uint32(as)+4)
au=m.T0[at].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,q)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto L
}
h=l5&15
if h==0{v=q
goto g
}
F=16-h
if F!=0{goto M
}
N:if h!=0{goto O
}
P:G=16
aw= *_i32(a,uint32(l0)+112)
ax= *_i32(a,uint32(aw)+4)
ay=m.T0[ax].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1+q+h-G,k,G)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto Q
}
H=0
R:v=H
g:m.G0=k+16
e=v
goto c
a:return 0
L:v=0
goto g
M:base.MemoryFill(m,h+k,int32(0),F)
goto N
O:base.MemoryCopy(m,k,l4+q,h)
goto P
Q:H=l5
goto R
B:aB= *_i32(a,uint32(l0)+112)
aC= *_i32(a,uint32(aB)+4)
aD=m.T0[aC].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,l5)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto S
}
I=0
T:r=I
goto e
S:I=l5
goto T
C:J=16
aF= *_i32(a,uint32(l0)+112)
aG= *_i32(a,uint32(aF)+4)
aH=m.T0[aG].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,J)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto U
}
K=0
V:r=K
goto e
U:K=J
goto V
D:base.MemoryFill(m,i+l,int32(0),L)
goto E
F:base.MemoryCopy(m,l,l4+w,i)
goto G
H:base.MemoryCopy(m,P,Q,i)
goto I
J:R=l5
goto K
q:T=16
aS= *_i32(a,uint32(l0)+112)
aT= *_i32(a,uint32(aS)+4)
aU=m.T0[aT].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,T)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto W
}
U=0
X:y=U
goto f
W:U=T
goto X
r:d=V
goto s
t:base.MemoryFill(m,d+n,int32(0),W)
goto u
v:base.MemoryCopy(m,n,l4+x,d)
goto w
x:base.MemoryCopy(m,Z,aa,d)
goto y
z:ab=l5
goto A
n:bz=Fn20424(m,l0,l4,l1,l5)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
e=bz
goto c
m:if l5&15==0{goto Y
}
bx=Fn20424(m,l0,l4,l1,l5)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
al=bx
Z:e=al
goto c
l:j=m.G0
b=j+ -64
m.G0=b
c=l5&15
if c==0{goto aa
}
ad=c|16
if ad!=l5{goto ab
}
s=l1
A=l4
ac:B=A+c
bE= *_i64(a,uint32(B)+8)
bF= *_i64(a,uint32(B))
bG= *_i64(a,uint32(l0)+32)
an=0
*_i64(a,uint32(l0)+32)=an
bH= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=an
*_i64(a,uint32(b)+56)=bH
*_i64(a,uint32(b)+48)=bG
*_i64(a,uint32(b)+16)=bF
*_i64(a,uint32(b)+24)=bE
bc= *_i32(a,uint32(l0)+112)
bd= *_i32(a,uint32(bc)+4)
be=m.T0[bd].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,B,16)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{goto ad
}
if c!=0{goto ae
}
af:ae=16-c
if ae!=0{goto ag
}
ah:t=l0+32
af=0
if c!=1{goto ai
}
u=af
aj:bm=int32(*_u8(a,uint32(b+u)))
bn=int32(*_u8(a,uint32(j+-32+u)))
bo=bm^bn
*_u8(a,uint32(s+16+u))=uint8(bo)
ak:bI= *_i64(a,uint32(b)+56)
*_i64(a,uint32(t)+8)=bI
bJ= *_i64(a,uint32(b)+48)
*_i64(a,uint32(t))=bJ
bp= *_i32(a,uint32(l0)+112)
bq= *_i32(a,uint32(bp)+4)
br=m.T0[bq].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,s,j+-32,16)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==0{goto al
}
bK= *_i64(a,uint32(b)+24)
*_i64(a,uint32(t)+8)=bK
bL= *_i64(a,uint32(b)+16)
*_i64(a,uint32(t))=bL
p=l5
d:m.G0=b- -64
e=p
goto c
aa:a4= *_i32(a,uint32(l0)+112)
a5= *_i32(a,uint32(a4)+4)
a6=m.T0[a5].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,l5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=0{goto am
}
ac=0
an:p=ac
goto d
am:ac=l5
goto an
ab:z=l5-ad
a8= *_i32(a,uint32(l0)+112)
a9= *_i32(a,uint32(a8)+4)
ba=m.T0[a9].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,z)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba!=0{s=l1+z
A=l4+z
goto ac
}
p=0
goto d
ad:p=0
goto d
ae:base.MemoryCopy(m,j+-32,A,c)
goto af
ag:base.MemoryCopy(m,j+-32+c,b+c,ae)
goto ah
ai:o=af
ao:ag=s+o
ah=b+o
bg=int32(*_u8(a,uint32(ah)))
ai=j+ -32+o
bh=int32(*_u8(a,uint32(ai)))
bi=bg^bh
*_u8(a,uint32(ag+16))=uint8(bi)
aj=1
bj=int32(*_u8(a,uint32(ah+aj)))
bk=int32(*_u8(a,uint32(ai+aj)))
bl=bj^bk
*_u8(a,uint32(ag+17))=uint8(bl)
C=o+2
if l5&14!=C{o=C
goto ao
}
if l5&1==0{goto ak
}
u=C
goto aj
al:p=0
goto d
Y:bt= *_i32(a,uint32(l0)+112)
bu= *_i32(a,uint32(bt)+4)
bv=m.T0[bu].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,l5)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!=0{goto ap
}
ak=0
aq:al=ak
goto Z
ap:ak=l5
goto aq
}
func Fn21595(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,aM,aN,aO,aP,aQ,S,aR,aS,aT,aU,T,aV,r,aW,y int32
var E,s,F,o,aX,e,aY,U,V,n,aZ,G,W,z,f,a0 int32
var b,a1,d,a2,X,a3,q,A,c,a4,Y,t,Z,a5,a6,aa int32
var a7,a8,B,ab,ac,H,a9,ba,u,ad,v,ae,bb,bc,af,bd int32
var be,C,ag,ah,bf,bg,p,bh,bi,ai,aj,ak,al,am,I,w int32
var bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,J,an,x,ao int32
var bv,bw,ap,bx,by,K,L,bz,bA,N,O,D,aq,ar,P,as int32
var at,bB,au,bC,av,bD,bE,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,bF,bG,bH,aG,bI,bJ,Q,R,bK,bL,aH,bM,g,h,i int32
var j,k,bN,bO,bP,bQ,bR,aI int32
var aJ,aK,aL int64
l=0
aM=Fn21596(m,l0,l3)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto g
}
aI=l
h:return aI
a:return 0
g:aO= *_i32(a,uint32(l0)+12)
if aO==0{goto i
}
aS= *_i32(a,uint32(l0)+20)
if aS==0{goto j
}
r= *_i32(a,uint32(l0+4))
aJ= *_i64(a,uint32(l0)+32)
aW= *_i32(a,uint32(l0)+40)
y= *_i32(a,uint32(l0)+24)
E= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l0)+16)
F= *_i32(a,uint32(l0)+12)
o=Fn17984(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if o==0{goto k
}
e=Fn18081(m,r)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
U=218
V=71
n=Fn18082(m,r)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if n<=0{Q=U
R=V
goto c
}
if e<=0{Q=U
R=V
goto c
}
G=e+y-1
W=base.I32_rem_u_s(G,e)
z=G-W
f=Fn18826(m,e,9131056,76)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b=Fn18826(m,n,9131056,77)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d=Fn18826(m,e+1,9131056,78)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if s!=0{goto l
}
q=l
m:A=q+z
c=Fn18826(m,A,9131056,85)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if f==0{g=b
h=c
i=d
j=f
k=l
goto b
}
if b==0{g=b
h=c
i=d
j=f
k=l
goto b
}
if d==0{g=b
h=c
i=d
j=f
k=l
goto b
}
if c==0{g=b
h=c
i=d
j=f
k=l
goto b
}
if e!=0{goto n
}
o:if G==W{u=c
goto d
}
Y=0
if z!=1{goto p
}
ac=Y
H=c
q:a9=base.I32_rem_u_s(ac,y)
ba=int32(*_u8(a,uint32(E+a9)))
*_u8(a,uint32(H))=uint8(ba)
u=H+1
d:if q==0{goto e
}
ad=0
if q!=1{goto r
}
ag=ad
ah=u
s:bf=base.I32_rem_u_s(ag,s)
bg=int32(*_u8(a,uint32(F+bf)))
*_u8(a,uint32(ah))=uint8(bg)
e:p=0
bh=Fn17991(m,o,r)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{g=b
h=c
i=d
j=f
k=p
goto b
}
ai=2
aj=1
ak=e&aj
al=e&2147483646
am=e-aj
I=l1
w=l2
t:bj=Fn17992(m,o,f,e)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{g=b
h=c
i=d
j=f
k=p
goto b
}
bl=Fn17992(m,o,c,A)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{g=b
h=c
i=d
j=f
k=p
goto b
}
bn=Fn17994(m,o,b,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{g=b
h=c
i=d
j=f
k=p
goto b
}
if uint64(aJ)<2{goto f
}
aK=aJ-1
u:bp=Fn17991(m,o,r)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{g=b
h=c
i=d
j=f
k=p
goto b
}
br=Fn17992(m,o,b,n)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==0{g=b
h=c
i=d
j=f
k=p
goto b
}
bt=Fn17994(m,o,b,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt!=0{goto v
}
g=b
h=c
i=d
j=f
k=p
b:Fn18829(m,g,9131056,131)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Fn18829(m,i,9131056,132)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn18829(m,j,9131056,133)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn18829(m,h,9131056,134)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17985(m,o)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aI=k
goto h
i:Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9131056,230,8877819)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
S=0
Fn17930(m,57,130,S,S)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
return 0
j:Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn17929(m,9131056,235,8877819)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
T=0
Fn17930(m,57,131,T,T)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
return 0
c:Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9131056,R,8877732)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aH=0
Fn17930(m,57,Q,aH,aH)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
g=l
h=l
i=l
j=l
k=l
goto b
k:Q=524294
R=65
goto c
l:X=s+e-1
a3=base.I32_rem_u_s(X,e)
q=X-a3
goto m
n:base.MemoryFill(m,f,aW,e)
goto o
p:t=Y
w:Z=t+c
a5=base.I32_rem_u_s(t,y)
a6=int32(*_u8(a,uint32(E+a5)))
*_u8(a,uint32(Z))=uint8(a6)
aa=1
a7=base.I32_rem_u_s(t+aa,y)
a8=int32(*_u8(a,uint32(E+a7)))
*_u8(a,uint32(Z+aa))=uint8(a8)
B=t+2
if z&-2!=B{t=B
goto w
}
ab=B+c
if z&1==0{u=ab
goto d
}
ac=B
H=ab
goto q
r:v=ad
x:ae=v+u
bb=base.I32_rem_u_s(v,s)
bc=int32(*_u8(a,uint32(F+bb)))
*_u8(a,uint32(ae))=uint8(bc)
af=1
bd=base.I32_rem_u_s(v+af,s)
be=int32(*_u8(a,uint32(F+bd)))
*_u8(a,uint32(ae+af))=uint8(be)
C=v+2
if q&-2!=C{v=C
goto x
}
if q&1==0{goto e
}
ag=C
ah=C+u
goto s
y:g=b
h=c
i=d
j=f
k=p
goto b
f:if uint32(w)<uint32(n){goto z
}
J=n
A:if J!=0{goto B
}
C:if uint32(w)<=uint32(n){goto D
}
an=0
if am!=0{goto E
}
L=an
F:bz=base.I32_rem_u_s(L,n)
bA=int32(*_u8(a,uint32(b+bz)))
*_u8(a,uint32(L+d))=uint8(bA)
G:if A!=0{goto H
}
I:bI=Fn17991(m,o,r)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{I=I+n
w=w-n
goto t
}
goto y
v:aL=aK-1
if aL==0{goto f
}
aK=aL
goto u
z:J=w
goto A
B:base.MemoryCopy(m,I,b,J)
goto C
D:g=b
h=c
i=d
j=f
k=1
goto b
E:x=an
J:ao=x+d
bv=base.I32_rem_u_s(x,n)
bw=int32(*_u8(a,uint32(b+bv)))
*_u8(a,uint32(ao))=uint8(bw)
ap=1
bx=base.I32_rem_u_s(x+ap,n)
by=int32(*_u8(a,uint32(b+bx)))
*_u8(a,uint32(ao+ap))=uint8(by)
K=x+2
if al!=K{x=K
goto J
}
if ak==0{goto G
}
L=K
goto F
H:N=c-ai
O=0
K:if am==0{goto L
}
D=e
aq=1
ar=al
M:P=D+N
as=1
at=P+as
bB=int32(*_u8(a,uint32(at)))
au=D+(d-ai)
bC=int32(*_u8(a,uint32(au+as)))
av=aq+bB+bC
*_u8(a,uint32(at))=uint8(av)
bD=int32(*_u8(a,uint32(au)))
bE=int32(*_u8(a,uint32(P)))
aw=8
ax=bD+(bE+int32(uint32(av&65280)>>(uint(aw)%32)))
*_u8(a,uint32(P))=uint8(ax)
ay=int32(uint32(ax)>>(uint(aw)%32))
az=2
aA=D-az
aB=ar-az
if aB!=0{D=aA
aq=ay
ar=aB
goto M
}
if ak==0{goto N
}
aC=aA
aD=ay
O:aE=aC-1
aF=aE+(O+c)
bF=int32(*_u8(a,uint32(aE+d)))
bG=int32(*_u8(a,uint32(aF)))
bH=bF+(aD+bG)
*_u8(a,uint32(aF))=uint8(bH)
N:aG=e+O
if uint32(aG)<uint32(A){N=N+e
O=aG
goto K
}
goto I
L:aC=e
aD=1
goto O
}
func Fn22178(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,X,G,O,P,F,E,b,c,d,e,f,g,h,i,j int32
var k,l,n,o,p,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az,Q,aA,aB,aC,R,S,aD,L,aE,q,r,s,t,u,v int32
var w,x,y,z,A,B,C,D,T,U,aF,aG,aH,aI,V,aJ int32
var aK,N,W,aL,aM,aN,aO,aP,aQ,aR,K,aS,I,aT,aU,aV int32
var J int32
H=0
X=m.G0
G=X-80
m.G0=G
*_i32(a,uint32(G)+8)=H
if l0==H{J=H
goto d
}
O=0
base.MemoryFill(m,G+12,O,int32(68))
if l1==O{goto e
}
P= *_i32(a,uint32(l1))
if P==0{goto e
}
F=l1
E=P
b=H
c=H
d=H
e=H
f=H
g=H
h=H
i=H
j=H
k=H
l=H
n=H
o=H
p=H
i:Y=int32(*_u8(a,uint32(E)))
switch Y-100{case 0:goto j
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
case 9:goto k
case 14:goto l
case 15:goto m
}
a:T=F+20
U= *_i32(a,uint32(T))
if U!=0{F=T
E=U
b=q
c=r
d=s
e=t
f=u
g=v
h=w
i=x
j=y
k=z
l=A
n=B
o=C
p=D
goto i
}
e:aF=Fn22141(m,l0,G+12,l1,G+8)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
if aF==0{J=H
goto d
}
aH= *_i32(a,uint32(G)+8)
if aH!=0{J=1
goto d
}
aI= *_i32(a,uint32(l0)+140)
V= *_i32(a,uint32(l0))
if V!=0{goto n
}
o:aK= *_i32(a,uint32(G)+76)
if aK!=0{goto p
}
f:aQ=Fn22140(m,l0,G+12)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
K=aQ
g:aS= *_i32(a,uint32(l0))
if aS==0{J=K
goto d
}
J=K
d:m.G0=G+80
return J
b:Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
Fn17929(m,9111133,I,8674675)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
*_i32(a,uint32(G))=E
Fn17930(m,57,252,9040380,G)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
J=H
goto d
m:aB=int32(*_u8(a,uint32(E)+1))
if aB!=116{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
aC=int32(*_u8(a,uint32(E)+2))
switch aC-97{case 0:goto q
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
case 17:goto r
}
l:ao=int32(*_u8(a,uint32(E)+1))
if ao!=101{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ap=int32(*_u8(a,uint32(E)+2))
if ap!=115{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
aq=int32(*_u8(a,uint32(E)+3))
if aq!=101{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ar=int32(*_u8(a,uint32(E)+4))
if ar!=101{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
as=int32(*_u8(a,uint32(E)+5))
if as!=100{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
at=int32(*_u8(a,uint32(E)+6))
if at!=95{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
au=int32(*_u8(a,uint32(E)+7))
switch au-99{case 0:goto s
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
case 15:goto t
case 17:goto u
}
k:aa=int32(*_u8(a,uint32(E)+1))
switch aa-97{case 0:goto v
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
case 8:goto w
}
j:Z=Fn37990(m,8464904,E+1)
a=m.M
if Z!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if b==0{*_i32(a,uint32(G)+76)=F
q=F
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
I=74
goto b
w:aj=int32(*_u8(a,uint32(E)+2))
if aj!=110{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ak=int32(*_u8(a,uint32(E)+3))
if ak!=95{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
al=int32(*_u8(a,uint32(E)+4))
switch al-101{case 0:goto x
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
case 9:goto y
}
v:ab=int32(*_u8(a,uint32(E)+2))
if ab!=120{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ac=int32(*_u8(a,uint32(E)+3))
if ac!=95{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ad=int32(*_u8(a,uint32(E)+4))
switch ad-97{case 0:goto z
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
case 4:goto A
case 13:goto B
case 15:goto C
case 17:}
ai=Fn37990(m,8464015,E+5)
a=m.M
if ai!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if g!=0{goto D
}
*_i32(a,uint32(G)+20)=F
q=b
r=c
s=d
t=e
u=f
v=F
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
C:ah=Fn37990(m,8762708,E+5)
a=m.M
if ah!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if f!=0{goto E
}
*_i32(a,uint32(G)+40)=F
q=b
r=c
s=d
t=e
u=F
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
B:ag=Fn37990(m,8762924,E+5)
a=m.M
if ag!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if e!=0{goto F
}
*_i32(a,uint32(G)+36)=F
q=b
r=c
s=d
t=F
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
A:af=Fn37990(m,8762340,E+5)
a=m.M
if af!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if d!=0{goto G
}
*_i32(a,uint32(G)+28)=F
q=b
r=c
s=F
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
z:ae=Fn37990(m,8762811,E+5)
a=m.M
if ae!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if c==0{*_i32(a,uint32(G)+44)=F
q=b
r=F
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
I=114
goto b
G:I=125
goto b
F:I=136
goto b
E:I=147
goto b
D:I=158
goto b
y:an=Fn37990(m,8762924,E+5)
a=m.M
if an!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if i!=0{goto H
}
*_i32(a,uint32(G)+32)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=F
y=j
z=k
A=l
B=n
C=o
D=p
goto a
x:am=Fn37990(m,8762340,E+5)
a=m.M
if am!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if h==0{*_i32(a,uint32(G)+24)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=F
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
I=184
goto b
H:I=195
goto b
u:ax=int32(*_u8(a,uint32(E)+8))
if ax!=105{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ay=int32(*_u8(a,uint32(E)+9))
if ay!=109{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
az=int32(*_u8(a,uint32(E)+10))
if az!=101{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
Q=int32(*_u8(a,uint32(E)+11))
if Q!=0{goto I
}
if n!=0{goto J
}
*_i32(a,uint32(G)+52)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=F
C=o
D=p
goto a
t:aw=Fn37990(m,8533634,E+8)
a=m.M
if aw!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if k!=0{goto K
}
*_i32(a,uint32(G)+56)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=F
A=l
B=n
C=o
D=p
goto a
s:av=Fn37990(m,8657191,E+8)
a=m.M
if av!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if j==0{*_i32(a,uint32(G)+48)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=F
z=k
A=l
B=n
C=o
D=p
goto a
}
I=238
goto b
K:I=249
goto b
I:if Q!=95{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
aA=Fn37990(m,8800706,E+12)
a=m.M
if aA!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if l==0{*_i32(a,uint32(G)+60)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=F
B=n
C=o
D=p
goto a
}
I=276
goto b
J:I=285
goto b
r:aE=Fn37990(m,8826550,E+3)
a=m.M
if aE!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if p!=0{goto L
}
*_i32(a,uint32(G)+16)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=F
goto a
q:R=int32(*_u8(a,uint32(E)+3))
if R!=116{goto M
}
S=int32(*_u8(a,uint32(E)+4))
if S!=101{goto N
}
aD=int32(*_u8(a,uint32(E)+5))
L=aD
h:if L!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if o!=0{goto O
}
*_i32(a,uint32(G)+12)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=F
D=p
goto a
M:L=116-R
goto h
N:L=101-S
goto h
O:I=314
goto b
L:I=325
goto b
c:return 0
n:aJ= *_i32(a,uint32(V))
if base.B2i32(aJ==1)==0{J=0
goto d
}
goto o
p:N=0
W= *_i32(a,uint32(aI))
if W==N{K=N
goto g
}
aL= *_i32(a,uint32(G)+76)
aM=Fn18080(m,W)
a=m.M
aN=m.ExcPending
if aN!=0{goto c
}
aO=Fn18915(m,aL,aM)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
if aO==0{K=N
goto g
}
goto f
goto f
}
func Fn22199(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,X,G,O,P,F,E,b,c,d,e,f,g,h,i,j int32
var k,l,n,o,p,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az,Q,aA,aB,aC,R,S,aD,L,aE,q,r,s,t,u,v int32
var w,x,y,z,A,B,C,D,T,U,aF,aG,aH,aI,V,aJ int32
var aK,N,W,aL,aM,aN,aO,aP,aQ,aR,K,aS,I,aT,aU,aV int32
var J int32
H=0
X=m.G0
G=X-80
m.G0=G
*_i32(a,uint32(G)+8)=H
if l0==H{J=H
goto d
}
O=0
base.MemoryFill(m,G+12,O,int32(68))
if l1==O{goto e
}
P= *_i32(a,uint32(l1))
if P==0{goto e
}
F=l1
E=P
b=H
c=H
d=H
e=H
f=H
g=H
h=H
i=H
j=H
k=H
l=H
n=H
o=H
p=H
i:Y=int32(*_u8(a,uint32(E)))
switch Y-100{case 0:goto j
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
case 9:goto k
case 14:goto l
case 15:goto m
}
a:T=F+20
U= *_i32(a,uint32(T))
if U!=0{F=T
E=U
b=q
c=r
d=s
e=t
f=u
g=v
h=w
i=x
j=y
k=z
l=A
n=B
o=C
p=D
goto i
}
e:aF=Fn22141(m,l0,G+12,l1,G+8)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
if aF==0{J=H
goto d
}
aH= *_i32(a,uint32(G)+8)
if aH!=0{J=1
goto d
}
aI= *_i32(a,uint32(l0)+140)
V= *_i32(a,uint32(l0))
if V!=0{goto n
}
o:aK= *_i32(a,uint32(G)+76)
if aK!=0{goto p
}
f:aQ=Fn22140(m,l0,G+12)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
K=aQ
g:aS= *_i32(a,uint32(l0))
if aS==0{J=K
goto d
}
J=K
d:m.G0=G+80
return J
b:Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto c
}
Fn17929(m,9112468,I,8675173)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
*_i32(a,uint32(G))=E
Fn17930(m,57,252,9040380,G)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
J=H
goto d
m:aB=int32(*_u8(a,uint32(E)+1))
if aB!=116{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
aC=int32(*_u8(a,uint32(E)+2))
switch aC-97{case 0:goto q
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
case 17:goto r
}
l:ao=int32(*_u8(a,uint32(E)+1))
if ao!=101{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ap=int32(*_u8(a,uint32(E)+2))
if ap!=115{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
aq=int32(*_u8(a,uint32(E)+3))
if aq!=101{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ar=int32(*_u8(a,uint32(E)+4))
if ar!=101{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
as=int32(*_u8(a,uint32(E)+5))
if as!=100{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
at=int32(*_u8(a,uint32(E)+6))
if at!=95{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
au=int32(*_u8(a,uint32(E)+7))
switch au-99{case 0:goto s
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
case 15:goto t
case 17:goto u
}
k:aa=int32(*_u8(a,uint32(E)+1))
switch aa-97{case 0:goto v
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
case 8:goto w
}
j:Z=Fn37990(m,8464904,E+1)
a=m.M
if Z!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if b==0{*_i32(a,uint32(G)+76)=F
q=F
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
I=74
goto b
w:aj=int32(*_u8(a,uint32(E)+2))
if aj!=110{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ak=int32(*_u8(a,uint32(E)+3))
if ak!=95{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
al=int32(*_u8(a,uint32(E)+4))
switch al-101{case 0:goto x
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
case 9:goto y
}
v:ab=int32(*_u8(a,uint32(E)+2))
if ab!=120{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ac=int32(*_u8(a,uint32(E)+3))
if ac!=95{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ad=int32(*_u8(a,uint32(E)+4))
switch ad-97{case 0:goto z
default:q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
case 4:goto A
case 13:goto B
case 15:goto C
case 17:}
ai=Fn37990(m,8464015,E+5)
a=m.M
if ai!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if g!=0{goto D
}
*_i32(a,uint32(G)+20)=F
q=b
r=c
s=d
t=e
u=f
v=F
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
C:ah=Fn37990(m,8762708,E+5)
a=m.M
if ah!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if f!=0{goto E
}
*_i32(a,uint32(G)+40)=F
q=b
r=c
s=d
t=e
u=F
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
B:ag=Fn37990(m,8762924,E+5)
a=m.M
if ag!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if e!=0{goto F
}
*_i32(a,uint32(G)+36)=F
q=b
r=c
s=d
t=F
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
A:af=Fn37990(m,8762340,E+5)
a=m.M
if af!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if d!=0{goto G
}
*_i32(a,uint32(G)+28)=F
q=b
r=c
s=F
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
z:ae=Fn37990(m,8762811,E+5)
a=m.M
if ae!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if c==0{*_i32(a,uint32(G)+44)=F
q=b
r=F
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
I=114
goto b
G:I=125
goto b
F:I=136
goto b
E:I=147
goto b
D:I=158
goto b
y:an=Fn37990(m,8762924,E+5)
a=m.M
if an!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if i!=0{goto H
}
*_i32(a,uint32(G)+32)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=F
y=j
z=k
A=l
B=n
C=o
D=p
goto a
x:am=Fn37990(m,8762340,E+5)
a=m.M
if am!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if h==0{*_i32(a,uint32(G)+24)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=F
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
I=184
goto b
H:I=195
goto b
u:ax=int32(*_u8(a,uint32(E)+8))
if ax!=105{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
ay=int32(*_u8(a,uint32(E)+9))
if ay!=109{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
az=int32(*_u8(a,uint32(E)+10))
if az!=101{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
Q=int32(*_u8(a,uint32(E)+11))
if Q!=0{goto I
}
if n!=0{goto J
}
*_i32(a,uint32(G)+52)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=F
C=o
D=p
goto a
t:aw=Fn37990(m,8533634,E+8)
a=m.M
if aw!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if k!=0{goto K
}
*_i32(a,uint32(G)+56)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=F
A=l
B=n
C=o
D=p
goto a
s:av=Fn37990(m,8657191,E+8)
a=m.M
if av!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if j==0{*_i32(a,uint32(G)+48)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=F
z=k
A=l
B=n
C=o
D=p
goto a
}
I=238
goto b
K:I=249
goto b
I:if Q!=95{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
aA=Fn37990(m,8800706,E+12)
a=m.M
if aA!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if l==0{*_i32(a,uint32(G)+60)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=F
B=n
C=o
D=p
goto a
}
I=276
goto b
J:I=285
goto b
r:aE=Fn37990(m,8826550,E+3)
a=m.M
if aE!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if p!=0{goto L
}
*_i32(a,uint32(G)+16)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=F
goto a
q:R=int32(*_u8(a,uint32(E)+3))
if R!=116{goto M
}
S=int32(*_u8(a,uint32(E)+4))
if S!=101{goto N
}
aD=int32(*_u8(a,uint32(E)+5))
L=aD
h:if L!=0{q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=o
D=p
goto a
}
if o!=0{goto O
}
*_i32(a,uint32(G)+12)=F
q=b
r=c
s=d
t=e
u=f
v=g
w=h
x=i
y=j
z=k
A=l
B=n
C=F
D=p
goto a
M:L=116-R
goto h
N:L=101-S
goto h
O:I=314
goto b
L:I=325
goto b
c:return 0
n:aJ= *_i32(a,uint32(V))
if base.B2i32(aJ==1)==0{J=0
goto d
}
goto o
p:N=0
W= *_i32(a,uint32(aI+4))
if W==N{K=N
goto g
}
aL= *_i32(a,uint32(G)+76)
aM=Fn18080(m,W)
a=m.M
aN=m.ExcPending
if aN!=0{goto c
}
aO=Fn18915(m,aL,aM)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
if aO==0{K=N
goto g
}
goto f
goto f
}
func Fn22625(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var c2,bp,j,bq,bI,bb,bc,br,bd,be,G,bs,bJ,bK,bt,bL int32
var bM,R,bu,bf,b,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd int32
var de,df,dg,dh,di,S,k,f,dj,l,dk,n,dl,o,p,dm int32
var dn,do,T,dp,dq,dr,ds,U,dt,du,dv,dw,V,dx,dy,dz int32
var dA,W,dB,dC,dD,dE,X,dF,dG,dH,dI,Y,dJ,dK,dL,dM int32
var Z,dN,dO,dP,dQ,aa,dR,dS,dT,dU,ab,dV,dW,dX,dY,ac int32
var dZ,d0,d1,d2,ad,d3,d4,d5,d6,ae,d7,d8,d9,ea,af,eb int32
var ec,ed,ee,ag,ef,eg,eh,ei,ah,ej,ek,el,em,en,eo,N int32
var O,ai,ep,bN,eq,bO,er,es,et,eu,bP,bQ,bR,bS,I,bg int32
var F,J,bT,bU,bV,K,aj,bW,ev,bX,bY,bZ,ew,b0,b1,b2 int32
var ex,b3,b4,b5,ey,b6,b7,b8,b9,ez,ca,cb,cc,cd,eA,ce int32
var cf,cg,eB,ch,ci,bh,c,eC,eD,eE,eF,eG,eH,eI,eJ,eK int32
var eL,eM,eN,eO,eP,eQ,eR,ak,q,g,eS,r,eT,s,eU,t int32
var u,eV,eW,eX,al,eY,eZ,e0,e1,am,e2,e3,e4,e5,an,e6 int32
var e7,e8,e9,ao,fa,fb,fc,fd,ap,fe,ff,fg,fh,aq,fi,fj int32
var fk,fl,ar,fm,fn,fo,fp,as,fq,fr,fs,ft,at,fu,fv,fw int32
var fx,au,fy,fz,fA,fB,av,fC,fD,fE,fF,aw,fG,fH,fI,fJ int32
var ax,fK,fL,fM,fN,ay,fO,fP,fQ,fR,az,fS,fT,fU,fV,fW int32
var fX,aA,aB,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv int32
var cw,cx,cy,cz,bi,H,bv,cA,cB,bw,cC,cD,aC,bx,by,bz int32
var bj,d,fY,fZ,f0,f1,f2,f3,f4,f5,f6,f7,f8,f9,ga,gb int32
var gc,gd,aD,v,h,ge,w,gf,x,gg,y,z,gh,gi,gj,aE int32
var gk,gl,gm,gn,aF,gp,gq,gr,gs,aG,gt,gu,gv,gw,aH,gx int32
var gy,gz,gA,aI,gB,gC,gD,gE,aJ,gF,gG,gH,gI,aK,gJ,gK int32
var gL,gM,aL,gN,gO,gP,gQ,aM,gR,gS,gT,gU,aN,gV,gW,gX int32
var gY,aO,gZ,g0,g1,g2,aP,g3,g4,g5,g6,aQ,g7,g8,g9,ha int32
var aR,hb,hc,hd,he,aS,hf,hg,hh,hi,hj,hk,hl,bk,hm,bl int32
var aT,hn,cE,ho,cF,hp,hq,hr,hs,cG,cH,cI,bA,cJ,bm,bB int32
var bC,bD,cK,cL,aU,bE,bF,bG,bn,e,ht,hu,hv,hw,hx,hy int32
var hz,hA,hB,hC,hD,hE,hF,hG,hH,hI,aV,A,i,hJ,B,hK int32
var C,hL,D,E,hM,hN,hO,aW,hP,hQ,hR,hS,aX,hT,hU,hV int32
var hW,aY,hX,hY,hZ,h0,aZ,h1,h2,h3,h4,a0,h5,h6,h7,h8 int32
var a1,h9,ia,ib,ic,a2,id,ie,ig,ih,a3,ii,ij,ik,il,a4 int32
var im,in,io,ip,a5,iq,ir,is,it,a6,iu,iv,iw,ix,a7,iy int32
var iz,iA,iB,a8,iC,iD,iE,iF,a9,iG,iH,iI,iJ,ba,iK,iL int32
var iM,iN,iO,iP,L,iQ,bH,iR,bo,cM,iS,cN,cO,iT,cP,cQ int32
var iU,cR,cS,cT,cU,iV,cV,cW,iW,cX,iX,P,Q,cY,iY,cZ int32
var iZ,c0,i0,i1,i2,i3,c1 int32
c2=m.G0
bp=16
j=c2-bp
m.G0=j
bq= *_i32(a,uint32(l4)+4)
bI= -16711936
bb=8
bc=int32(uint32((bq^base.I32_rotr(bq,bp))&bI)>>(uint(bb)%32))^base.I32_rotr(bq,bb)
br= *_i32(a,uint32(l4))
bd=int32(uint32((br^base.I32_rotr(br,bp))&bI)>>(uint(bb)%32))^base.I32_rotr(br,bb)
if l5!=0{goto n
}
if 8<=l2{goto o
}
bA=l0
cJ=l1
bm=l2
bB=bc
bC=bd
p:if bm==0{goto q
}
bD= *_i32(a,uint32(bA)+4)
cK=16
cL= -16711936
aU=8
bE=int32(uint32((bD^base.I32_rotr(bD,cK))&cL)>>(uint(aU)%32))^base.I32_rotr(bD,aU)
*_i32(a,uint32(j)+12)=bE
bF= *_i32(a,uint32(bA))
bG=int32(uint32((bF^base.I32_rotr(bF,cK))&cL)>>(uint(aU)%32))^base.I32_rotr(bF,aU)
*_i32(a,uint32(j)+8)=bG
bn=j+aU
e=l3+72
ht= *_i32(a,uint32(l3)+8)
hu= *_i32(a,uint32(l3)+12)
hv= *_i32(a,uint32(l3)+16)
hw= *_i32(a,uint32(l3)+20)
hx= *_i32(a,uint32(l3)+24)
hy= *_i32(a,uint32(l3)+28)
hz= *_i32(a,uint32(l3)+32)
hA= *_i32(a,uint32(l3)+36)
hB= *_i32(a,uint32(l3)+40)
hC= *_i32(a,uint32(l3)+44)
hD= *_i32(a,uint32(l3)+48)
hE= *_i32(a,uint32(l3)+52)
hF= *_i32(a,uint32(l3)+56)
hG= *_i32(a,uint32(l3)+60)
hH= *_i32(a,uint32(l3)+68)
hI= *_i32(a,uint32(bn))
aV=hH^hI
A=14
i=1020
hJ= *_i32(a,uint32(e+int32(uint32(aV)>>(uint(A)%32))&i)+1024)
B=22
hK= *_i32(a,uint32(e+int32(uint32(aV)>>(uint(B)%32))&i))
C=6
hL= *_i32(a,uint32(e+int32(uint32(aV)>>(uint(C)%32))&i)+2048)
D=255
E=2
hM= *_i32(a,uint32(e+aV&D<<(uint(E)%32))+3072)
hN= *_i32(a,uint32(l3)+64)
hO= *_i32(a,uint32(bn)+4)
aW=hJ+hK^hL+hM^(hN^hO)
hP= *_i32(a,uint32(e+int32(uint32(aW)>>(uint(A)%32))&i)+1024)
hQ= *_i32(a,uint32(e+int32(uint32(aW)>>(uint(B)%32))&i))
hR= *_i32(a,uint32(e+int32(uint32(aW)>>(uint(C)%32))&i)+2048)
hS= *_i32(a,uint32(e+aW&D<<(uint(E)%32))+3072)
aX=hG^(hP+hQ^hR+hS)^aV
hT= *_i32(a,uint32(e+int32(uint32(aX)>>(uint(A)%32))&i)+1024)
hU= *_i32(a,uint32(e+int32(uint32(aX)>>(uint(B)%32))&i))
hV= *_i32(a,uint32(e+int32(uint32(aX)>>(uint(C)%32))&i)+2048)
hW= *_i32(a,uint32(e+aX&D<<(uint(E)%32))+3072)
aY=hF^(hT+hU^hV+hW)^aW
hX= *_i32(a,uint32(e+int32(uint32(aY)>>(uint(A)%32))&i)+1024)
hY= *_i32(a,uint32(e+int32(uint32(aY)>>(uint(B)%32))&i))
hZ= *_i32(a,uint32(e+int32(uint32(aY)>>(uint(C)%32))&i)+2048)
h0= *_i32(a,uint32(e+aY&D<<(uint(E)%32))+3072)
aZ=hE^(hX+hY^hZ+h0)^aX
h1= *_i32(a,uint32(e+int32(uint32(aZ)>>(uint(A)%32))&i)+1024)
h2= *_i32(a,uint32(e+int32(uint32(aZ)>>(uint(B)%32))&i))
h3= *_i32(a,uint32(e+int32(uint32(aZ)>>(uint(C)%32))&i)+2048)
h4= *_i32(a,uint32(e+aZ&D<<(uint(E)%32))+3072)
a0=hD^(h1+h2^h3+h4)^aY
h5= *_i32(a,uint32(e+int32(uint32(a0)>>(uint(A)%32))&i)+1024)
h6= *_i32(a,uint32(e+int32(uint32(a0)>>(uint(B)%32))&i))
h7= *_i32(a,uint32(e+int32(uint32(a0)>>(uint(C)%32))&i)+2048)
h8= *_i32(a,uint32(e+a0&D<<(uint(E)%32))+3072)
a1=hC^(h5+h6^h7+h8)^aZ
h9= *_i32(a,uint32(e+int32(uint32(a1)>>(uint(A)%32))&i)+1024)
ia= *_i32(a,uint32(e+int32(uint32(a1)>>(uint(B)%32))&i))
ib= *_i32(a,uint32(e+int32(uint32(a1)>>(uint(C)%32))&i)+2048)
ic= *_i32(a,uint32(e+a1&D<<(uint(E)%32))+3072)
a2=hB^(h9+ia^ib+ic)^a0
id= *_i32(a,uint32(e+int32(uint32(a2)>>(uint(A)%32))&i)+1024)
ie= *_i32(a,uint32(e+int32(uint32(a2)>>(uint(B)%32))&i))
ig= *_i32(a,uint32(e+int32(uint32(a2)>>(uint(C)%32))&i)+2048)
ih= *_i32(a,uint32(e+a2&D<<(uint(E)%32))+3072)
a3=hA^(id+ie^ig+ih)^a1
ii= *_i32(a,uint32(e+int32(uint32(a3)>>(uint(A)%32))&i)+1024)
ij= *_i32(a,uint32(e+int32(uint32(a3)>>(uint(B)%32))&i))
ik= *_i32(a,uint32(e+int32(uint32(a3)>>(uint(C)%32))&i)+2048)
il= *_i32(a,uint32(e+a3&D<<(uint(E)%32))+3072)
a4=hz^(ii+ij^ik+il)^a2
im= *_i32(a,uint32(e+int32(uint32(a4)>>(uint(A)%32))&i)+1024)
in= *_i32(a,uint32(e+int32(uint32(a4)>>(uint(B)%32))&i))
io= *_i32(a,uint32(e+int32(uint32(a4)>>(uint(C)%32))&i)+2048)
ip= *_i32(a,uint32(e+a4&D<<(uint(E)%32))+3072)
a5=hy^(im+in^io+ip)^a3
iq= *_i32(a,uint32(e+int32(uint32(a5)>>(uint(A)%32))&i)+1024)
ir= *_i32(a,uint32(e+int32(uint32(a5)>>(uint(B)%32))&i))
is= *_i32(a,uint32(e+int32(uint32(a5)>>(uint(C)%32))&i)+2048)
it= *_i32(a,uint32(e+a5&D<<(uint(E)%32))+3072)
a6=hx^(iq+ir^is+it)^a4
iu= *_i32(a,uint32(e+int32(uint32(a6)>>(uint(A)%32))&i)+1024)
iv= *_i32(a,uint32(e+int32(uint32(a6)>>(uint(B)%32))&i))
iw= *_i32(a,uint32(e+int32(uint32(a6)>>(uint(C)%32))&i)+2048)
ix= *_i32(a,uint32(e+a6&D<<(uint(E)%32))+3072)
a7=hw^(iu+iv^iw+ix)^a5
iy= *_i32(a,uint32(e+int32(uint32(a7)>>(uint(A)%32))&i)+1024)
iz= *_i32(a,uint32(e+int32(uint32(a7)>>(uint(B)%32))&i))
iA= *_i32(a,uint32(e+int32(uint32(a7)>>(uint(C)%32))&i)+2048)
iB= *_i32(a,uint32(e+a7&D<<(uint(E)%32))+3072)
a8=hv^(iy+iz^iA+iB)^a6
iC= *_i32(a,uint32(e+int32(uint32(a8)>>(uint(A)%32))&i)+1024)
iD= *_i32(a,uint32(e+int32(uint32(a8)>>(uint(B)%32))&i))
iE= *_i32(a,uint32(e+int32(uint32(a8)>>(uint(C)%32))&i)+2048)
iF= *_i32(a,uint32(e+a8&D<<(uint(E)%32))+3072)
a9=hu^(iC+iD^iE+iF)^a7
iG= *_i32(a,uint32(e+int32(uint32(a9)>>(uint(A)%32))&i)+1024)
iH= *_i32(a,uint32(e+int32(uint32(a9)>>(uint(B)%32))&i))
iI= *_i32(a,uint32(e+int32(uint32(a9)>>(uint(C)%32))&i)+2048)
iJ= *_i32(a,uint32(e+a9&D<<(uint(E)%32))+3072)
ba=ht^(iG+iH^iI+iJ)^a8
iK= *_i32(a,uint32(e+ba&D<<(uint(E)%32))+3072)
iL= *_i32(a,uint32(e+int32(uint32(ba)>>(uint(C)%32))&i)+2048)
iM= *_i32(a,uint32(e+int32(uint32(ba)>>(uint(A)%32))&i)+1024)
iN= *_i32(a,uint32(e+int32(uint32(ba)>>(uint(B)%32))&i))
iO= *_i32(a,uint32(l3)+4)
iP= *_i32(a,uint32(l3))
*_i32(a,uint32(bn))=iP^ba
*_i32(a,uint32(bn)+4)=iO^(iK+(iL^(iN+iM)))^a9
L=cJ+bm
iQ= *_i32(a,uint32(j)+12)
bH=iQ^bB
iR= *_i32(a,uint32(j)+8)
bo=iR^bC
switch bm-1{case 0:cX=L
goto a
case 1:cV=L
goto b
case 2:cT=L
goto c
case 3:cR=L
goto d
case 4:cP=L
goto e
case 5:cN=L
goto f
case 6:goto r
default:P=bG
Q=bE
}
g: *_u8(a,uint32(l4)+3)=uint8(P)
cY=8
iY=int32(uint32(Q)>>(uint(cY)%32))
*_u8(a,uint32(l4)+6)=uint8(iY)
cZ=16
iZ=int32(uint32(Q)>>(uint(cZ)%32))
*_u8(a,uint32(l4)+5)=uint8(iZ)
c0=24
i0=int32(uint32(Q)>>(uint(c0)%32))
*_u8(a,uint32(l4)+4)=uint8(i0)
i1=int32(uint32(P)>>(uint(cY)%32))
*_u8(a,uint32(l4)+2)=uint8(i1)
i2=int32(uint32(P)>>(uint(cZ)%32))
*_u8(a,uint32(l4)+1)=uint8(i2)
i3=int32(uint32(P)>>(uint(c0)%32))
*_u8(a,uint32(l4))=uint8(i3)
c1=Q
s: *_u8(a,uint32(l4)+7)=uint8(c1)
m.G0=j+16
return
n:if 8<=l2{goto t
}
bS=l0
I=l1
bg=l2
F=bc
J=bd
u:if bg==0{goto v
}
K=bS+bg
aj=0
switch bg-1{case 0:ce=K
cf=aj
cg=F
goto h
case 1:ca=K
cb=aj
cc=F
goto i
case 2:b6=K
b7=aj
b8=F
goto j
case 3:b3=K
b4=F
goto k
case 4:b0=K
b1=aj
goto l
case 5:bX=K
bY=aj
goto m
case 6:goto w
default:ch=F
ci=J
}
x: *_i32(a,uint32(j)+12)=ch
*_i32(a,uint32(j)+8)=ci
bh=j+8
c=l3+72
eC= *_i32(a,uint32(l3)+60)
eD= *_i32(a,uint32(l3)+56)
eE= *_i32(a,uint32(l3)+52)
eF= *_i32(a,uint32(l3)+48)
eG= *_i32(a,uint32(l3)+44)
eH= *_i32(a,uint32(l3)+40)
eI= *_i32(a,uint32(l3)+36)
eJ= *_i32(a,uint32(l3)+32)
eK= *_i32(a,uint32(l3)+28)
eL= *_i32(a,uint32(l3)+24)
eM= *_i32(a,uint32(l3)+20)
eN= *_i32(a,uint32(l3)+16)
eO= *_i32(a,uint32(l3)+12)
eP= *_i32(a,uint32(l3)+8)
eQ= *_i32(a,uint32(l3))
eR= *_i32(a,uint32(bh))
ak=eQ^eR
q=14
g=1020
eS= *_i32(a,uint32(c+int32(uint32(ak)>>(uint(q)%32))&g)+1024)
r=22
eT= *_i32(a,uint32(c+int32(uint32(ak)>>(uint(r)%32))&g))
s=6
eU= *_i32(a,uint32(c+int32(uint32(ak)>>(uint(s)%32))&g)+2048)
t=255
u=2
eV= *_i32(a,uint32(c+ak&t<<(uint(u)%32))+3072)
eW= *_i32(a,uint32(l3)+4)
eX= *_i32(a,uint32(bh)+4)
al=eS+eT^eU+eV^(eW^eX)
eY= *_i32(a,uint32(c+int32(uint32(al)>>(uint(q)%32))&g)+1024)
eZ= *_i32(a,uint32(c+int32(uint32(al)>>(uint(r)%32))&g))
e0= *_i32(a,uint32(c+int32(uint32(al)>>(uint(s)%32))&g)+2048)
e1= *_i32(a,uint32(c+al&t<<(uint(u)%32))+3072)
am=eP^(eY+eZ^e0+e1)^ak
e2= *_i32(a,uint32(c+int32(uint32(am)>>(uint(q)%32))&g)+1024)
e3= *_i32(a,uint32(c+int32(uint32(am)>>(uint(r)%32))&g))
e4= *_i32(a,uint32(c+int32(uint32(am)>>(uint(s)%32))&g)+2048)
e5= *_i32(a,uint32(c+am&t<<(uint(u)%32))+3072)
an=eO^(e2+e3^e4+e5)^al
e6= *_i32(a,uint32(c+int32(uint32(an)>>(uint(q)%32))&g)+1024)
e7= *_i32(a,uint32(c+int32(uint32(an)>>(uint(r)%32))&g))
e8= *_i32(a,uint32(c+int32(uint32(an)>>(uint(s)%32))&g)+2048)
e9= *_i32(a,uint32(c+an&t<<(uint(u)%32))+3072)
ao=eN^(e6+e7^e8+e9)^am
fa= *_i32(a,uint32(c+int32(uint32(ao)>>(uint(q)%32))&g)+1024)
fb= *_i32(a,uint32(c+int32(uint32(ao)>>(uint(r)%32))&g))
fc= *_i32(a,uint32(c+int32(uint32(ao)>>(uint(s)%32))&g)+2048)
fd= *_i32(a,uint32(c+ao&t<<(uint(u)%32))+3072)
ap=eM^(fa+fb^fc+fd)^an
fe= *_i32(a,uint32(c+int32(uint32(ap)>>(uint(q)%32))&g)+1024)
ff= *_i32(a,uint32(c+int32(uint32(ap)>>(uint(r)%32))&g))
fg= *_i32(a,uint32(c+int32(uint32(ap)>>(uint(s)%32))&g)+2048)
fh= *_i32(a,uint32(c+ap&t<<(uint(u)%32))+3072)
aq=eL^(fe+ff^fg+fh)^ao
fi= *_i32(a,uint32(c+int32(uint32(aq)>>(uint(q)%32))&g)+1024)
fj= *_i32(a,uint32(c+int32(uint32(aq)>>(uint(r)%32))&g))
fk= *_i32(a,uint32(c+int32(uint32(aq)>>(uint(s)%32))&g)+2048)
fl= *_i32(a,uint32(c+aq&t<<(uint(u)%32))+3072)
ar=eK^(fi+fj^fk+fl)^ap
fm= *_i32(a,uint32(c+int32(uint32(ar)>>(uint(q)%32))&g)+1024)
fn= *_i32(a,uint32(c+int32(uint32(ar)>>(uint(r)%32))&g))
fo= *_i32(a,uint32(c+int32(uint32(ar)>>(uint(s)%32))&g)+2048)
fp= *_i32(a,uint32(c+ar&t<<(uint(u)%32))+3072)
as=eJ^(fm+fn^fo+fp)^aq
fq= *_i32(a,uint32(c+int32(uint32(as)>>(uint(q)%32))&g)+1024)
fr= *_i32(a,uint32(c+int32(uint32(as)>>(uint(r)%32))&g))
fs= *_i32(a,uint32(c+int32(uint32(as)>>(uint(s)%32))&g)+2048)
ft= *_i32(a,uint32(c+as&t<<(uint(u)%32))+3072)
at=eI^(fq+fr^fs+ft)^ar
fu= *_i32(a,uint32(c+int32(uint32(at)>>(uint(q)%32))&g)+1024)
fv= *_i32(a,uint32(c+int32(uint32(at)>>(uint(r)%32))&g))
fw= *_i32(a,uint32(c+int32(uint32(at)>>(uint(s)%32))&g)+2048)
fx= *_i32(a,uint32(c+at&t<<(uint(u)%32))+3072)
au=eH^(fu+fv^fw+fx)^as
fy= *_i32(a,uint32(c+int32(uint32(au)>>(uint(q)%32))&g)+1024)
fz= *_i32(a,uint32(c+int32(uint32(au)>>(uint(r)%32))&g))
fA= *_i32(a,uint32(c+int32(uint32(au)>>(uint(s)%32))&g)+2048)
fB= *_i32(a,uint32(c+au&t<<(uint(u)%32))+3072)
av=eG^(fy+fz^fA+fB)^at
fC= *_i32(a,uint32(c+int32(uint32(av)>>(uint(q)%32))&g)+1024)
fD= *_i32(a,uint32(c+int32(uint32(av)>>(uint(r)%32))&g))
fE= *_i32(a,uint32(c+int32(uint32(av)>>(uint(s)%32))&g)+2048)
fF= *_i32(a,uint32(c+av&t<<(uint(u)%32))+3072)
aw=eF^(fC+fD^fE+fF)^au
fG= *_i32(a,uint32(c+int32(uint32(aw)>>(uint(q)%32))&g)+1024)
fH= *_i32(a,uint32(c+int32(uint32(aw)>>(uint(r)%32))&g))
fI= *_i32(a,uint32(c+int32(uint32(aw)>>(uint(s)%32))&g)+2048)
fJ= *_i32(a,uint32(c+aw&t<<(uint(u)%32))+3072)
ax=eE^(fG+fH^fI+fJ)^av
fK= *_i32(a,uint32(c+int32(uint32(ax)>>(uint(q)%32))&g)+1024)
fL= *_i32(a,uint32(c+int32(uint32(ax)>>(uint(r)%32))&g))
fM= *_i32(a,uint32(c+int32(uint32(ax)>>(uint(s)%32))&g)+2048)
fN= *_i32(a,uint32(c+ax&t<<(uint(u)%32))+3072)
ay=eD^(fK+fL^fM+fN)^aw
fO= *_i32(a,uint32(c+int32(uint32(ay)>>(uint(q)%32))&g)+1024)
fP= *_i32(a,uint32(c+int32(uint32(ay)>>(uint(r)%32))&g))
fQ= *_i32(a,uint32(c+int32(uint32(ay)>>(uint(s)%32))&g)+2048)
fR= *_i32(a,uint32(c+ay&t<<(uint(u)%32))+3072)
az=eC^(fO+fP^fQ+fR)^ax
fS= *_i32(a,uint32(c+az&t<<(uint(u)%32))+3072)
fT= *_i32(a,uint32(c+int32(uint32(az)>>(uint(s)%32))&g)+2048)
fU= *_i32(a,uint32(c+int32(uint32(az)>>(uint(q)%32))&g)+1024)
fV= *_i32(a,uint32(c+int32(uint32(az)>>(uint(r)%32))&g))
fW= *_i32(a,uint32(l3)+64)
fX= *_i32(a,uint32(l3)+68)
*_i32(a,uint32(bh))=fX^az
*_i32(a,uint32(bh)+4)=fW^(fS+(fT^(fV+fU)))^ay
aA= *_i32(a,uint32(j)+12)
*_u8(a,uint32(I)+7)=uint8(aA)
aB= *_i32(a,uint32(j)+8)
*_u8(a,uint32(I)+3)=uint8(aB)
cj=8
ck=int32(uint32(aA)>>(uint(cj)%32))
*_u8(a,uint32(I)+6)=uint8(ck)
cl=16
cm=int32(uint32(aA)>>(uint(cl)%32))
*_u8(a,uint32(I)+5)=uint8(cm)
cn=24
co=int32(uint32(aA)>>(uint(cn)%32))
*_u8(a,uint32(I)+4)=uint8(co)
cp=int32(uint32(aB)>>(uint(cj)%32))
*_u8(a,uint32(I)+2)=uint8(cp)
cq=int32(uint32(aB)>>(uint(cl)%32))
*_u8(a,uint32(I)+1)=uint8(cq)
cr=int32(uint32(aB)>>(uint(cn)%32))
*_u8(a,uint32(I))=uint8(cr)
cs=ck
ct=cr
cu=cm
cv=cq
cw=co
cx=aA
cy=aB
cz=cp
y: *_u8(a,uint32(l4)+6)=uint8(cs)
*_u8(a,uint32(l4)+5)=uint8(cu)
*_u8(a,uint32(l4)+4)=uint8(cw)
*_u8(a,uint32(l4)+3)=uint8(cy)
*_u8(a,uint32(l4)+2)=uint8(cz)
*_u8(a,uint32(l4)+1)=uint8(cv)
*_u8(a,uint32(l4))=uint8(ct)
c1=cx
goto s
t:be=l0
G=l1
bs=l2
bJ=bc
bK=bd
z:bt= *_i32(a,uint32(be))
bL=16
bM= -16711936
R=8
*_i32(a,uint32(j)+8)=int32(uint32((bt^base.I32_rotr(bt,bL))&bM)>>(uint(R)%32))^base.I32_rotr(bt,R)^bK
bu= *_i32(a,uint32(be+4))
*_i32(a,uint32(j)+12)=int32(uint32((bu^base.I32_rotr(bu,bL))&bM)>>(uint(R)%32))^base.I32_rotr(bu,R)^bJ
bf=j+R
b=l3+72
c3= *_i32(a,uint32(l3)+60)
c4= *_i32(a,uint32(l3)+56)
c5= *_i32(a,uint32(l3)+52)
c6= *_i32(a,uint32(l3)+48)
c7= *_i32(a,uint32(l3)+44)
c8= *_i32(a,uint32(l3)+40)
c9= *_i32(a,uint32(l3)+36)
da= *_i32(a,uint32(l3)+32)
db= *_i32(a,uint32(l3)+28)
dc= *_i32(a,uint32(l3)+24)
dd= *_i32(a,uint32(l3)+20)
de= *_i32(a,uint32(l3)+16)
df= *_i32(a,uint32(l3)+12)
dg= *_i32(a,uint32(l3)+8)
dh= *_i32(a,uint32(l3))
di= *_i32(a,uint32(bf))
S=dh^di
k=14
f=1020
dj= *_i32(a,uint32(b+int32(uint32(S)>>(uint(k)%32))&f)+1024)
l=22
dk= *_i32(a,uint32(b+int32(uint32(S)>>(uint(l)%32))&f))
n=6
dl= *_i32(a,uint32(b+int32(uint32(S)>>(uint(n)%32))&f)+2048)
o=255
p=2
dm= *_i32(a,uint32(b+S&o<<(uint(p)%32))+3072)
dn= *_i32(a,uint32(l3)+4)
do= *_i32(a,uint32(bf)+4)
T=dj+dk^dl+dm^(dn^do)
dp= *_i32(a,uint32(b+int32(uint32(T)>>(uint(k)%32))&f)+1024)
dq= *_i32(a,uint32(b+int32(uint32(T)>>(uint(l)%32))&f))
dr= *_i32(a,uint32(b+int32(uint32(T)>>(uint(n)%32))&f)+2048)
ds= *_i32(a,uint32(b+T&o<<(uint(p)%32))+3072)
U=dg^(dp+dq^dr+ds)^S
dt= *_i32(a,uint32(b+int32(uint32(U)>>(uint(k)%32))&f)+1024)
du= *_i32(a,uint32(b+int32(uint32(U)>>(uint(l)%32))&f))
dv= *_i32(a,uint32(b+int32(uint32(U)>>(uint(n)%32))&f)+2048)
dw= *_i32(a,uint32(b+U&o<<(uint(p)%32))+3072)
V=df^(dt+du^dv+dw)^T
dx= *_i32(a,uint32(b+int32(uint32(V)>>(uint(k)%32))&f)+1024)
dy= *_i32(a,uint32(b+int32(uint32(V)>>(uint(l)%32))&f))
dz= *_i32(a,uint32(b+int32(uint32(V)>>(uint(n)%32))&f)+2048)
dA= *_i32(a,uint32(b+V&o<<(uint(p)%32))+3072)
W=de^(dx+dy^dz+dA)^U
dB= *_i32(a,uint32(b+int32(uint32(W)>>(uint(k)%32))&f)+1024)
dC= *_i32(a,uint32(b+int32(uint32(W)>>(uint(l)%32))&f))
dD= *_i32(a,uint32(b+int32(uint32(W)>>(uint(n)%32))&f)+2048)
dE= *_i32(a,uint32(b+W&o<<(uint(p)%32))+3072)
X=dd^(dB+dC^dD+dE)^V
dF= *_i32(a,uint32(b+int32(uint32(X)>>(uint(k)%32))&f)+1024)
dG= *_i32(a,uint32(b+int32(uint32(X)>>(uint(l)%32))&f))
dH= *_i32(a,uint32(b+int32(uint32(X)>>(uint(n)%32))&f)+2048)
dI= *_i32(a,uint32(b+X&o<<(uint(p)%32))+3072)
Y=dc^(dF+dG^dH+dI)^W
dJ= *_i32(a,uint32(b+int32(uint32(Y)>>(uint(k)%32))&f)+1024)
dK= *_i32(a,uint32(b+int32(uint32(Y)>>(uint(l)%32))&f))
dL= *_i32(a,uint32(b+int32(uint32(Y)>>(uint(n)%32))&f)+2048)
dM= *_i32(a,uint32(b+Y&o<<(uint(p)%32))+3072)
Z=db^(dJ+dK^dL+dM)^X
dN= *_i32(a,uint32(b+int32(uint32(Z)>>(uint(k)%32))&f)+1024)
dO= *_i32(a,uint32(b+int32(uint32(Z)>>(uint(l)%32))&f))
dP= *_i32(a,uint32(b+int32(uint32(Z)>>(uint(n)%32))&f)+2048)
dQ= *_i32(a,uint32(b+Z&o<<(uint(p)%32))+3072)
aa=da^(dN+dO^dP+dQ)^Y
dR= *_i32(a,uint32(b+int32(uint32(aa)>>(uint(k)%32))&f)+1024)
dS= *_i32(a,uint32(b+int32(uint32(aa)>>(uint(l)%32))&f))
dT= *_i32(a,uint32(b+int32(uint32(aa)>>(uint(n)%32))&f)+2048)
dU= *_i32(a,uint32(b+aa&o<<(uint(p)%32))+3072)
ab=c9^(dR+dS^dT+dU)^Z
dV= *_i32(a,uint32(b+int32(uint32(ab)>>(uint(k)%32))&f)+1024)
dW= *_i32(a,uint32(b+int32(uint32(ab)>>(uint(l)%32))&f))
dX= *_i32(a,uint32(b+int32(uint32(ab)>>(uint(n)%32))&f)+2048)
dY= *_i32(a,uint32(b+ab&o<<(uint(p)%32))+3072)
ac=c8^(dV+dW^dX+dY)^aa
dZ= *_i32(a,uint32(b+int32(uint32(ac)>>(uint(k)%32))&f)+1024)
d0= *_i32(a,uint32(b+int32(uint32(ac)>>(uint(l)%32))&f))
d1= *_i32(a,uint32(b+int32(uint32(ac)>>(uint(n)%32))&f)+2048)
d2= *_i32(a,uint32(b+ac&o<<(uint(p)%32))+3072)
ad=c7^(dZ+d0^d1+d2)^ab
d3= *_i32(a,uint32(b+int32(uint32(ad)>>(uint(k)%32))&f)+1024)
d4= *_i32(a,uint32(b+int32(uint32(ad)>>(uint(l)%32))&f))
d5= *_i32(a,uint32(b+int32(uint32(ad)>>(uint(n)%32))&f)+2048)
d6= *_i32(a,uint32(b+ad&o<<(uint(p)%32))+3072)
ae=c6^(d3+d4^d5+d6)^ac
d7= *_i32(a,uint32(b+int32(uint32(ae)>>(uint(k)%32))&f)+1024)
d8= *_i32(a,uint32(b+int32(uint32(ae)>>(uint(l)%32))&f))
d9= *_i32(a,uint32(b+int32(uint32(ae)>>(uint(n)%32))&f)+2048)
ea= *_i32(a,uint32(b+ae&o<<(uint(p)%32))+3072)
af=c5^(d7+d8^d9+ea)^ad
eb= *_i32(a,uint32(b+int32(uint32(af)>>(uint(k)%32))&f)+1024)
ec= *_i32(a,uint32(b+int32(uint32(af)>>(uint(l)%32))&f))
ed= *_i32(a,uint32(b+int32(uint32(af)>>(uint(n)%32))&f)+2048)
ee= *_i32(a,uint32(b+af&o<<(uint(p)%32))+3072)
ag=c4^(eb+ec^ed+ee)^ae
ef= *_i32(a,uint32(b+int32(uint32(ag)>>(uint(k)%32))&f)+1024)
eg= *_i32(a,uint32(b+int32(uint32(ag)>>(uint(l)%32))&f))
eh= *_i32(a,uint32(b+int32(uint32(ag)>>(uint(n)%32))&f)+2048)
ei= *_i32(a,uint32(b+ag&o<<(uint(p)%32))+3072)
ah=c3^(ef+eg^eh+ei)^af
ej= *_i32(a,uint32(b+ah&o<<(uint(p)%32))+3072)
ek= *_i32(a,uint32(b+int32(uint32(ah)>>(uint(n)%32))&f)+2048)
el= *_i32(a,uint32(b+int32(uint32(ah)>>(uint(k)%32))&f)+1024)
em= *_i32(a,uint32(b+int32(uint32(ah)>>(uint(l)%32))&f))
en= *_i32(a,uint32(l3)+64)
eo= *_i32(a,uint32(l3)+68)
*_i32(a,uint32(bf))=eo^ah
*_i32(a,uint32(bf)+4)=en^(ej+(ek^(em+el)))^ag
N= *_i32(a,uint32(j)+12)
*_u8(a,uint32(G+7))=uint8(N)
O= *_i32(a,uint32(j)+8)
*_u8(a,uint32(G+3))=uint8(O)
ai=8
ep=int32(uint32(N)>>(uint(ai)%32))
*_u8(a,uint32(G+6))=uint8(ep)
bN=16
eq=int32(uint32(N)>>(uint(bN)%32))
*_u8(a,uint32(G+5))=uint8(eq)
bO=24
er=int32(uint32(N)>>(uint(bO)%32))
*_u8(a,uint32(G+4))=uint8(er)
es=int32(uint32(O)>>(uint(ai)%32))
*_u8(a,uint32(G+2))=uint8(es)
et=int32(uint32(O)>>(uint(bN)%32))
*_u8(a,uint32(G+1))=uint8(et)
eu=int32(uint32(O)>>(uint(bO)%32))
*_u8(a,uint32(G))=uint8(eu)
bP=be+ai
bQ=G+ai
bR=bs-ai
if 15<uint32(bs){be=bP
G=bQ
bs=bR
bJ=N
bK=O
goto z
}
bS=bP
I=bQ
bg=bR
F=N
J=O
goto u
v:bT=8
bU=16
bV=24
cs=int32(uint32(F)>>(uint(bT)%32))
ct=int32(uint32(J)>>(uint(bV)%32))
cu=int32(uint32(F)>>(uint(bU)%32))
cv=int32(uint32(J)>>(uint(bU)%32))
cw=int32(uint32(F)>>(uint(bV)%32))
cx=F
cy=J
cz=int32(uint32(J)>>(uint(bT)%32))
goto y
h:eB=int32(*_u8(a,uint32(ce-1)))
ch=cg
ci=eB<<24|cf^J
goto x
i:cd=ca-1
eA=int32(*_u8(a,uint32(cd)))
ce=cd
cf=eA<<16|cb
cg=cc
goto h
j:b9=b6-1
ez=int32(*_u8(a,uint32(b9)))
ca=b9
cb=ez<<8|b7
cc=b8
goto i
k:b5=b3-1
ey=int32(*_u8(a,uint32(b5)))
b6=b5
b7=ey
b8=b4
goto j
l:b2=b0-1
ex=int32(*_u8(a,uint32(b2)))
b3=b2
b4=ex<<24|b1^F
goto k
m:bZ=bX-1
ew=int32(*_u8(a,uint32(bZ)))
b0=bZ
b1=ew<<16|bY
goto l
w:bW=K-1
ev=int32(*_u8(a,uint32(bW)))
bX=bW
bY=ev<<8
goto m
o:bi=l0
H=l1
bv=l2
cA=bc
cB=bd
A:bw= *_i32(a,uint32(bi))
cC=16
cD= -16711936
aC=8
bx=int32(uint32((bw^base.I32_rotr(bw,cC))&cD)>>(uint(aC)%32))^base.I32_rotr(bw,aC)
*_i32(a,uint32(j)+8)=bx
by= *_i32(a,uint32(bi+4))
bz=int32(uint32((by^base.I32_rotr(by,cC))&cD)>>(uint(aC)%32))^base.I32_rotr(by,aC)
*_i32(a,uint32(j)+12)=bz
bj=j+aC
d=l3+72
fY= *_i32(a,uint32(l3)+8)
fZ= *_i32(a,uint32(l3)+12)
f0= *_i32(a,uint32(l3)+16)
f1= *_i32(a,uint32(l3)+20)
f2= *_i32(a,uint32(l3)+24)
f3= *_i32(a,uint32(l3)+28)
f4= *_i32(a,uint32(l3)+32)
f5= *_i32(a,uint32(l3)+36)
f6= *_i32(a,uint32(l3)+40)
f7= *_i32(a,uint32(l3)+44)
f8= *_i32(a,uint32(l3)+48)
f9= *_i32(a,uint32(l3)+52)
ga= *_i32(a,uint32(l3)+56)
gb= *_i32(a,uint32(l3)+60)
gc= *_i32(a,uint32(l3)+68)
gd= *_i32(a,uint32(bj))
aD=gc^gd
v=14
h=1020
ge= *_i32(a,uint32(d+int32(uint32(aD)>>(uint(v)%32))&h)+1024)
w=22
gf= *_i32(a,uint32(d+int32(uint32(aD)>>(uint(w)%32))&h))
x=6
gg= *_i32(a,uint32(d+int32(uint32(aD)>>(uint(x)%32))&h)+2048)
y=255
z=2
gh= *_i32(a,uint32(d+aD&y<<(uint(z)%32))+3072)
gi= *_i32(a,uint32(l3)+64)
gj= *_i32(a,uint32(bj)+4)
aE=ge+gf^gg+gh^(gi^gj)
gk= *_i32(a,uint32(d+int32(uint32(aE)>>(uint(v)%32))&h)+1024)
gl= *_i32(a,uint32(d+int32(uint32(aE)>>(uint(w)%32))&h))
gm= *_i32(a,uint32(d+int32(uint32(aE)>>(uint(x)%32))&h)+2048)
gn= *_i32(a,uint32(d+aE&y<<(uint(z)%32))+3072)
aF=gb^(gk+gl^gm+gn)^aD
gp= *_i32(a,uint32(d+int32(uint32(aF)>>(uint(v)%32))&h)+1024)
gq= *_i32(a,uint32(d+int32(uint32(aF)>>(uint(w)%32))&h))
gr= *_i32(a,uint32(d+int32(uint32(aF)>>(uint(x)%32))&h)+2048)
gs= *_i32(a,uint32(d+aF&y<<(uint(z)%32))+3072)
aG=ga^(gp+gq^gr+gs)^aE
gt= *_i32(a,uint32(d+int32(uint32(aG)>>(uint(v)%32))&h)+1024)
gu= *_i32(a,uint32(d+int32(uint32(aG)>>(uint(w)%32))&h))
gv= *_i32(a,uint32(d+int32(uint32(aG)>>(uint(x)%32))&h)+2048)
gw= *_i32(a,uint32(d+aG&y<<(uint(z)%32))+3072)
aH=f9^(gt+gu^gv+gw)^aF
gx= *_i32(a,uint32(d+int32(uint32(aH)>>(uint(v)%32))&h)+1024)
gy= *_i32(a,uint32(d+int32(uint32(aH)>>(uint(w)%32))&h))
gz= *_i32(a,uint32(d+int32(uint32(aH)>>(uint(x)%32))&h)+2048)
gA= *_i32(a,uint32(d+aH&y<<(uint(z)%32))+3072)
aI=f8^(gx+gy^gz+gA)^aG
gB= *_i32(a,uint32(d+int32(uint32(aI)>>(uint(v)%32))&h)+1024)
gC= *_i32(a,uint32(d+int32(uint32(aI)>>(uint(w)%32))&h))
gD= *_i32(a,uint32(d+int32(uint32(aI)>>(uint(x)%32))&h)+2048)
gE= *_i32(a,uint32(d+aI&y<<(uint(z)%32))+3072)
aJ=f7^(gB+gC^gD+gE)^aH
gF= *_i32(a,uint32(d+int32(uint32(aJ)>>(uint(v)%32))&h)+1024)
gG= *_i32(a,uint32(d+int32(uint32(aJ)>>(uint(w)%32))&h))
gH= *_i32(a,uint32(d+int32(uint32(aJ)>>(uint(x)%32))&h)+2048)
gI= *_i32(a,uint32(d+aJ&y<<(uint(z)%32))+3072)
aK=f6^(gF+gG^gH+gI)^aI
gJ= *_i32(a,uint32(d+int32(uint32(aK)>>(uint(v)%32))&h)+1024)
gK= *_i32(a,uint32(d+int32(uint32(aK)>>(uint(w)%32))&h))
gL= *_i32(a,uint32(d+int32(uint32(aK)>>(uint(x)%32))&h)+2048)
gM= *_i32(a,uint32(d+aK&y<<(uint(z)%32))+3072)
aL=f5^(gJ+gK^gL+gM)^aJ
gN= *_i32(a,uint32(d+int32(uint32(aL)>>(uint(v)%32))&h)+1024)
gO= *_i32(a,uint32(d+int32(uint32(aL)>>(uint(w)%32))&h))
gP= *_i32(a,uint32(d+int32(uint32(aL)>>(uint(x)%32))&h)+2048)
gQ= *_i32(a,uint32(d+aL&y<<(uint(z)%32))+3072)
aM=f4^(gN+gO^gP+gQ)^aK
gR= *_i32(a,uint32(d+int32(uint32(aM)>>(uint(v)%32))&h)+1024)
gS= *_i32(a,uint32(d+int32(uint32(aM)>>(uint(w)%32))&h))
gT= *_i32(a,uint32(d+int32(uint32(aM)>>(uint(x)%32))&h)+2048)
gU= *_i32(a,uint32(d+aM&y<<(uint(z)%32))+3072)
aN=f3^(gR+gS^gT+gU)^aL
gV= *_i32(a,uint32(d+int32(uint32(aN)>>(uint(v)%32))&h)+1024)
gW= *_i32(a,uint32(d+int32(uint32(aN)>>(uint(w)%32))&h))
gX= *_i32(a,uint32(d+int32(uint32(aN)>>(uint(x)%32))&h)+2048)
gY= *_i32(a,uint32(d+aN&y<<(uint(z)%32))+3072)
aO=f2^(gV+gW^gX+gY)^aM
gZ= *_i32(a,uint32(d+int32(uint32(aO)>>(uint(v)%32))&h)+1024)
g0= *_i32(a,uint32(d+int32(uint32(aO)>>(uint(w)%32))&h))
g1= *_i32(a,uint32(d+int32(uint32(aO)>>(uint(x)%32))&h)+2048)
g2= *_i32(a,uint32(d+aO&y<<(uint(z)%32))+3072)
aP=f1^(gZ+g0^g1+g2)^aN
g3= *_i32(a,uint32(d+int32(uint32(aP)>>(uint(v)%32))&h)+1024)
g4= *_i32(a,uint32(d+int32(uint32(aP)>>(uint(w)%32))&h))
g5= *_i32(a,uint32(d+int32(uint32(aP)>>(uint(x)%32))&h)+2048)
g6= *_i32(a,uint32(d+aP&y<<(uint(z)%32))+3072)
aQ=f0^(g3+g4^g5+g6)^aO
g7= *_i32(a,uint32(d+int32(uint32(aQ)>>(uint(v)%32))&h)+1024)
g8= *_i32(a,uint32(d+int32(uint32(aQ)>>(uint(w)%32))&h))
g9= *_i32(a,uint32(d+int32(uint32(aQ)>>(uint(x)%32))&h)+2048)
ha= *_i32(a,uint32(d+aQ&y<<(uint(z)%32))+3072)
aR=fZ^(g7+g8^g9+ha)^aP
hb= *_i32(a,uint32(d+int32(uint32(aR)>>(uint(v)%32))&h)+1024)
hc= *_i32(a,uint32(d+int32(uint32(aR)>>(uint(w)%32))&h))
hd= *_i32(a,uint32(d+int32(uint32(aR)>>(uint(x)%32))&h)+2048)
he= *_i32(a,uint32(d+aR&y<<(uint(z)%32))+3072)
aS=fY^(hb+hc^hd+he)^aQ
hf= *_i32(a,uint32(d+aS&y<<(uint(z)%32))+3072)
hg= *_i32(a,uint32(d+int32(uint32(aS)>>(uint(x)%32))&h)+2048)
hh= *_i32(a,uint32(d+int32(uint32(aS)>>(uint(v)%32))&h)+1024)
hi= *_i32(a,uint32(d+int32(uint32(aS)>>(uint(w)%32))&h))
hj= *_i32(a,uint32(l3)+4)
hk= *_i32(a,uint32(l3))
*_i32(a,uint32(bj))=hk^aS
*_i32(a,uint32(bj)+4)=hj^(hf+(hg^(hi+hh)))^aR
hl= *_i32(a,uint32(j)+12)
bk=cA^hl
*_u8(a,uint32(H+7))=uint8(bk)
hm= *_i32(a,uint32(j)+8)
bl=cB^hm
*_u8(a,uint32(H+3))=uint8(bl)
aT=8
hn=int32(uint32(bk)>>(uint(aT)%32))
*_u8(a,uint32(H+6))=uint8(hn)
cE=16
ho=int32(uint32(bk)>>(uint(cE)%32))
*_u8(a,uint32(H+5))=uint8(ho)
cF=24
hp=int32(uint32(bk)>>(uint(cF)%32))
*_u8(a,uint32(H+4))=uint8(hp)
hq=int32(uint32(bl)>>(uint(aT)%32))
*_u8(a,uint32(H+2))=uint8(hq)
hr=int32(uint32(bl)>>(uint(cE)%32))
*_u8(a,uint32(H+1))=uint8(hr)
hs=int32(uint32(bl)>>(uint(cF)%32))
*_u8(a,uint32(H))=uint8(hs)
cG=bi+aT
cH=H+aT
cI=bv-aT
if 15<uint32(bv){bi=cG
H=cH
bv=cI
cA=bz
cB=bx
goto A
}
bA=cG
cJ=cH
bm=cI
bB=bz
bC=bx
goto p
q:P=bC
Q=bB
goto g
a:iX=int32(uint32(bo)>>24)
*_u8(a,uint32(cX-1))=uint8(iX)
P=bG
Q=bE
goto g
b:cW=cV-1
iW=int32(uint32(bo)>>16)
*_u8(a,uint32(cW))=uint8(iW)
cX=cW
goto a
c:cU=cT-1
iV=int32(uint32(bo)>>8)
*_u8(a,uint32(cU))=uint8(iV)
cV=cU
goto b
d:cS=cR-1
*_u8(a,uint32(cS))=uint8(bo)
cT=cS
goto c
e:cQ=cP-1
iU=int32(uint32(bH)>>24)
*_u8(a,uint32(cQ))=uint8(iU)
cR=cQ
goto d
f:cO=cN-1
iT=int32(uint32(bH)>>16)
*_u8(a,uint32(cO))=uint8(iT)
cP=cO
goto e
r:cM=L-1
iS=int32(uint32(bH)>>8)
*_u8(a,uint32(cM))=uint8(iS)
cN=cM
goto f
}
func Fn22640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ew,bJ,f,bK,ca,Z,aa,bL,ab,ac,G,bM,cb,cc,bN,cd int32
var ce,R,bO,ad,ex,ey,ez,eA,eB,cf,eC,eD,ae,g,h,eE int32
var i,b,eF,j,eG,k,eH,cg,eI,eJ,af,eK,eL,eM,eN,ch int32
var eO,ag,eP,eQ,eR,eS,ci,eT,eU,ah,eV,eW,eX,eY,cj,eZ int32
var e0,ai,e1,e2,e3,e4,ck,e5,aj,e6,e7,e8,e9,cl,fa,fb int32
var ak,fc,fd,fe,ff,cm,fg,fh,al,fi,fj,fk,fl,cn,fm,am int32
var fn,fo,fp,fq,co,fr,fs,an,ft,fu,fv,fw,cp,fx,fy,ao int32
var fz,fA,fB,fC,bP,fD,ap,fE,fF,fG,fH,bQ,fI,fJ,fK,fL int32
var aq,ar,as,fM,at,l,fN,au,fO,av,fP,cq,fQ,fR,aw,fS int32
var fT,fU,fV,cr,fW,ax,fX,fY,fZ,f0,cs,f1,f2,ay,f3,f4 int32
var f5,f6,ct,cu,N,O,S,f7,cv,f8,cw,f9,ga,gb,gc,cx int32
var cy,cz,cA,I,az,F,J,cB,cC,cD,K,T,cE,gd,cF,cG int32
var cH,ge,cI,cJ,cK,gf,cL,cM,cN,gg,cO,cP,cQ,cR,gh,cS int32
var cT,cU,cV,gi,cW,cX,cY,gj,cZ,c0,aA,gk,gl,gm,gn,gp int32
var c1,gq,gr,aB,n,o,gs,p,c,gt,q,gu,r,gv,c2,gw int32
var gx,aC,gy,gz,gA,gB,c3,gC,aD,gD,gE,gF,gG,c4,gH,gI int32
var aE,gJ,gK,gL,gM,c5,gN,gO,aF,gP,gQ,gR,gS,c6,gT,aG int32
var gU,gV,gW,gX,c7,gY,gZ,aH,g0,g1,g2,g3,c8,g4,g5,aI int32
var g6,g7,g8,g9,c9,ha,aJ,hb,hc,hd,he,da,hf,hg,aK,hh int32
var hi,hj,hk,db,hl,hm,aL,hn,ho,hp,hq,bR,hr,aM,hs,ht int32
var hu,hv,bS,hw,hx,hy,hz,aN,aO,aP,hA,aQ,s,hB,aR,hC int32
var aS,hD,dc,hE,hF,aT,hG,hH,hI,hJ,dd,hK,aU,hL,hM,hN int32
var hO,de,hP,hQ,aV,hR,hS,hT,hU,df,dg,U,V,dh,di,dj int32
var dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,aW,H int32
var bT,dy,dz,bU,dA,dB,W,bV,bW,bX,aX,bY,dC,hV,hW,hX int32
var hY,hZ,h0,aY,aZ,a0,h1,a1,t,h2,a2,h3,a3,h4,dD,h5 int32
var a4,h6,h7,h8,h9,dE,ia,ib,a5,ic,id,ie,ig,dF,ih,ii int32
var a6,ij,ik,il,im,bZ,dG,in,io,ip,iq,ir,a7,u,v,is int32
var w,d,it,x,iu,y,iv,dH,iw,ix,a8,iy,iz,iA,iB,dI int32
var iC,iD,a9,iE,iF,iG,iH,dJ,iI,ba,iJ,iK,iL,iM,dK,iN int32
var iO,bb,iP,iQ,iR,iS,dL,iT,iU,bc,iV,iW,iX,iY,dM,iZ int32
var bd,i0,i1,i2,i3,dN,i4,i5,be,i6,i7,i8,i9,dO,ja,jb int32
var bf,jc,jd,je,jf,dP,jg,bg,jh,ji,jj,jk,dQ,jl,jm,bh int32
var jn,jo,jp,jq,dR,bi,jr,js,jt,ju,jv,bj,jw,bk,X,jx int32
var dS,jy,dT,jz,jA,jB,jC,dU,dV,dW,b0,dX,bl,b1,b2,b3 int32
var dY,dZ,Y,b4,b5,b6,bm,b7,d0,jD,jE,jF,jG,jH,jI,bn int32
var bo,bp,jJ,bq,z,jK,br,jL,bs,jM,d1,jN,bt,jO,jP,jQ int32
var jR,d2,jS,jT,bu,jU,jV,jW,jX,d3,jY,jZ,bv,j0,j1,j2 int32
var j3,b8,d4,j4,j5,j6,j7,j8,bw,A,B,j9,C,e,ka,D int32
var kb,E,kc,d5,kd,ke,bx,kf,kg,kh,ki,d6,kj,kk,by,kl int32
var km,kn,ko,d7,kp,bz,kq,kr,ks,kt,d8,ku,kv,bA,kw,kx int32
var ky,kz,d9,kA,kB,bB,kC,kD,kE,kF,ea,kG,bC,kH,kI,kJ int32
var kK,eb,kL,kM,bD,kN,kO,kP,kQ,ec,kR,kS,bE,kT,kU,kV int32
var kW,ed,kX,bF,kY,kZ,k0,k1,ee,k2,k3,bG,k4,k5,k6,k7 int32
var ef,bH,k8,k9,la,lb,L,lc,b9,ld,bI,eg,le,eh,ei,lf int32
var ej,ek,lg,el,em,en,eo,lh,ep,eq,li,er,lj,P,Q,es int32
var lk,et,ll,eu,lm,ln,lo,lp,ev int32
ew=m.G0
bJ=16
f=ew-bJ
m.G0=f
bK= *_i32(a,uint32(l4)+4)
ca= -16711936
Z=8
aa=int32(uint32((bK^base.I32_rotr(bK,bJ))&ca)>>(uint(Z)%32))^base.I32_rotr(bK,Z)
bL= *_i32(a,uint32(l4))
ab=int32(uint32((bL^base.I32_rotr(bL,bJ))&ca)>>(uint(Z)%32))^base.I32_rotr(bL,Z)
if l5!=0{goto n
}
if 8<=l2{goto o
}
b0=l0
dX=l1
bl=l2
b1=aa
b2=ab
p:if bl==0{goto q
}
b3= *_i32(a,uint32(b0)+4)
dY=16
dZ= -16711936
Y=8
b4=int32(uint32((b3^base.I32_rotr(b3,dY))&dZ)>>(uint(Y)%32))^base.I32_rotr(b3,Y)
*_i32(a,uint32(f)+12)=b4
b5= *_i32(a,uint32(b0))
b6=int32(uint32((b5^base.I32_rotr(b5,dY))&dZ)>>(uint(Y)%32))^base.I32_rotr(b5,Y)
*_i32(a,uint32(f)+8)=b6
bm=f+Y
b7= *_i32(a,uint32(bm)+4)
d0= *_i32(a,uint32(bm))
jD= *_i32(a,uint32(l3)+4)
jE= *_i32(a,uint32(l3))
jF= *_i32(a,uint32(l3)+128)
if jF==0{goto r
}
b8=b7
d4=d0
s:j4= *_i32(a,uint32(l3)+16)
j5= *_i32(a,uint32(l3)+40)
j6= *_i32(a,uint32(l3)+64)
j7= *_i32(a,uint32(l3)+88)
j8= *_i32(a,uint32(l3)+92)
bw=base.I32_rotl(j7-b8,j8)
A=255
B=2
j9= *_i32(a,uint32(bw&A<<(uint(B)%32))+uint32(_consts[98]))
C=6
e=1020
ka= *_i32(a,uint32(int32(uint32(bw)>>(uint(C)%32))&e)+uint32(_consts[99]))
D=22
kb= *_i32(a,uint32(int32(uint32(bw)>>(uint(D)%32))&e)+uint32(_consts[100]))
E=14
kc= *_i32(a,uint32(int32(uint32(bw)>>(uint(E)%32))&e)+uint32(_consts[101]))
d5=j9+ka^kb-kc^d4
kd= *_i32(a,uint32(l3)+80)
ke= *_i32(a,uint32(l3)+84)
bx=base.I32_rotl(d5^kd,ke)
kf= *_i32(a,uint32(int32(uint32(bx)>>(uint(E)%32))&e)+uint32(_consts[101]))
kg= *_i32(a,uint32(int32(uint32(bx)>>(uint(D)%32))&e)+uint32(_consts[100]))
kh= *_i32(a,uint32(int32(uint32(bx)>>(uint(C)%32))&e)+uint32(_consts[99]))
ki= *_i32(a,uint32(bx&A<<(uint(B)%32))+uint32(_consts[98]))
d6=kf^(kg+(kh-ki))^b8
kj= *_i32(a,uint32(l3)+72)
kk= *_i32(a,uint32(l3)+76)
by=base.I32_rotl(d6+kj,kk)
kl= *_i32(a,uint32(by&A<<(uint(B)%32))+uint32(_consts[98]))
km= *_i32(a,uint32(int32(uint32(by)>>(uint(C)%32))&e)+uint32(_consts[99]))
kn= *_i32(a,uint32(int32(uint32(by)>>(uint(D)%32))&e)+uint32(_consts[100]))
ko= *_i32(a,uint32(int32(uint32(by)>>(uint(E)%32))&e)+uint32(_consts[101]))
d7=kl^km-kn+ko^d5
kp= *_i32(a,uint32(l3)+68)
bz=base.I32_rotl(j6-d7,kp)
kq= *_i32(a,uint32(bz&A<<(uint(B)%32))+uint32(_consts[98]))
kr= *_i32(a,uint32(int32(uint32(bz)>>(uint(C)%32))&e)+uint32(_consts[99]))
ks= *_i32(a,uint32(int32(uint32(bz)>>(uint(D)%32))&e)+uint32(_consts[100]))
kt= *_i32(a,uint32(int32(uint32(bz)>>(uint(E)%32))&e)+uint32(_consts[101]))
d8=kq+kr^ks-kt^d6
ku= *_i32(a,uint32(l3)+56)
kv= *_i32(a,uint32(l3)+60)
bA=base.I32_rotl(d8^ku,kv)
kw= *_i32(a,uint32(int32(uint32(bA)>>(uint(E)%32))&e)+uint32(_consts[101]))
kx= *_i32(a,uint32(int32(uint32(bA)>>(uint(D)%32))&e)+uint32(_consts[100]))
ky= *_i32(a,uint32(int32(uint32(bA)>>(uint(C)%32))&e)+uint32(_consts[99]))
kz= *_i32(a,uint32(bA&A<<(uint(B)%32))+uint32(_consts[98]))
d9=kw^(kx+(ky-kz))^d7
kA= *_i32(a,uint32(l3)+48)
kB= *_i32(a,uint32(l3)+52)
bB=base.I32_rotl(d9+kA,kB)
kC= *_i32(a,uint32(bB&A<<(uint(B)%32))+uint32(_consts[98]))
kD= *_i32(a,uint32(int32(uint32(bB)>>(uint(C)%32))&e)+uint32(_consts[99]))
kE= *_i32(a,uint32(int32(uint32(bB)>>(uint(D)%32))&e)+uint32(_consts[100]))
kF= *_i32(a,uint32(int32(uint32(bB)>>(uint(E)%32))&e)+uint32(_consts[101]))
ea=kC^kD-kE+kF^d8
kG= *_i32(a,uint32(l3)+44)
bC=base.I32_rotl(j5-ea,kG)
kH= *_i32(a,uint32(bC&A<<(uint(B)%32))+uint32(_consts[98]))
kI= *_i32(a,uint32(int32(uint32(bC)>>(uint(C)%32))&e)+uint32(_consts[99]))
kJ= *_i32(a,uint32(int32(uint32(bC)>>(uint(D)%32))&e)+uint32(_consts[100]))
kK= *_i32(a,uint32(int32(uint32(bC)>>(uint(E)%32))&e)+uint32(_consts[101]))
eb=kH+kI^kJ-kK^d9
kL= *_i32(a,uint32(l3)+32)
kM= *_i32(a,uint32(l3)+36)
bD=base.I32_rotl(eb^kL,kM)
kN= *_i32(a,uint32(int32(uint32(bD)>>(uint(E)%32))&e)+uint32(_consts[101]))
kO= *_i32(a,uint32(int32(uint32(bD)>>(uint(D)%32))&e)+uint32(_consts[100]))
kP= *_i32(a,uint32(int32(uint32(bD)>>(uint(C)%32))&e)+uint32(_consts[99]))
kQ= *_i32(a,uint32(bD&A<<(uint(B)%32))+uint32(_consts[98]))
ec=kN^(kO+(kP-kQ))^ea
kR= *_i32(a,uint32(l3)+24)
kS= *_i32(a,uint32(l3)+28)
bE=base.I32_rotl(ec+kR,kS)
kT= *_i32(a,uint32(bE&A<<(uint(B)%32))+uint32(_consts[98]))
kU= *_i32(a,uint32(int32(uint32(bE)>>(uint(C)%32))&e)+uint32(_consts[99]))
kV= *_i32(a,uint32(int32(uint32(bE)>>(uint(D)%32))&e)+uint32(_consts[100]))
kW= *_i32(a,uint32(int32(uint32(bE)>>(uint(E)%32))&e)+uint32(_consts[101]))
ed=kT^kU-kV+kW^eb
kX= *_i32(a,uint32(l3)+20)
bF=base.I32_rotl(j4-ed,kX)
kY= *_i32(a,uint32(bF&A<<(uint(B)%32))+uint32(_consts[98]))
kZ= *_i32(a,uint32(int32(uint32(bF)>>(uint(C)%32))&e)+uint32(_consts[99]))
k0= *_i32(a,uint32(int32(uint32(bF)>>(uint(D)%32))&e)+uint32(_consts[100]))
k1= *_i32(a,uint32(int32(uint32(bF)>>(uint(E)%32))&e)+uint32(_consts[101]))
ee=kY+kZ^k0-k1^ec
k2= *_i32(a,uint32(l3)+8)
k3= *_i32(a,uint32(l3)+12)
bG=base.I32_rotl(ee^k2,k3)
k4= *_i32(a,uint32(int32(uint32(bG)>>(uint(E)%32))&e)+uint32(_consts[101]))
k5= *_i32(a,uint32(int32(uint32(bG)>>(uint(D)%32))&e)+uint32(_consts[100]))
k6= *_i32(a,uint32(int32(uint32(bG)>>(uint(C)%32))&e)+uint32(_consts[99]))
k7= *_i32(a,uint32(bG&A<<(uint(B)%32))+uint32(_consts[98]))
ef=k4^(k5+(k6-k7))^ed
*_i32(a,uint32(bm)+4)=ef
bH=base.I32_rotl(ef+jE,jD)
k8= *_i32(a,uint32(bH&A<<(uint(B)%32))+uint32(_consts[98]))
k9= *_i32(a,uint32(int32(uint32(bH)>>(uint(C)%32))&e)+uint32(_consts[99]))
la= *_i32(a,uint32(int32(uint32(bH)>>(uint(D)%32))&e)+uint32(_consts[100]))
lb= *_i32(a,uint32(int32(uint32(bH)>>(uint(E)%32))&e)+uint32(_consts[101]))
*_i32(a,uint32(bm))=k8^k9-la+lb^ee
L=dX+bl
lc= *_i32(a,uint32(f)+12)
b9=lc^b1
ld= *_i32(a,uint32(f)+8)
bI=ld^b2
switch bl-1{case 0:er=L
goto a
case 1:ep=L
goto b
case 2:en=L
goto c
case 3:el=L
goto d
case 4:ej=L
goto e
case 5:eh=L
goto f
case 6:goto t
default:P=b6
Q=b4
}
g: *_u8(a,uint32(l4)+3)=uint8(P)
es=8
lk=int32(uint32(Q)>>(uint(es)%32))
*_u8(a,uint32(l4)+6)=uint8(lk)
et=16
ll=int32(uint32(Q)>>(uint(et)%32))
*_u8(a,uint32(l4)+5)=uint8(ll)
eu=24
lm=int32(uint32(Q)>>(uint(eu)%32))
*_u8(a,uint32(l4)+4)=uint8(lm)
ln=int32(uint32(P)>>(uint(es)%32))
*_u8(a,uint32(l4)+2)=uint8(ln)
lo=int32(uint32(P)>>(uint(et)%32))
*_u8(a,uint32(l4)+1)=uint8(lo)
lp=int32(uint32(P)>>(uint(eu)%32))
*_u8(a,uint32(l4))=uint8(lp)
ev=Q
u: *_u8(a,uint32(l4)+7)=uint8(ev)
m.G0=f+16
return
n:if 8<=l2{goto v
}
cA=l0
I=l1
az=l2
F=aa
J=ab
w:if az==0{goto x
}
K=cA+az
T=0
switch az-1{case 0:cW=K
cX=T
cY=F
goto h
case 1:cS=K
cT=T
cU=F
goto i
case 2:cO=K
cP=T
cQ=F
goto j
case 3:cL=K
cM=F
goto k
case 4:cI=K
cJ=T
goto l
case 5:cF=K
cG=T
goto m
case 6:goto y
default:cZ=F
c0=J
}
z: *_i32(a,uint32(f)+12)=cZ
*_i32(a,uint32(f)+8)=c0
aA=f+8
gk= *_i32(a,uint32(l3)+88)
gl= *_i32(a,uint32(l3)+64)
gm= *_i32(a,uint32(l3)+40)
gn= *_i32(a,uint32(l3)+16)
gp= *_i32(a,uint32(aA))
c1= *_i32(a,uint32(aA)+4)
gq= *_i32(a,uint32(l3))
gr= *_i32(a,uint32(l3)+4)
aB=base.I32_rotl(c1+gq,gr)
n=255
o=2
gs= *_i32(a,uint32(aB&n<<(uint(o)%32))+uint32(_consts[98]))
p=6
c=1020
gt= *_i32(a,uint32(int32(uint32(aB)>>(uint(p)%32))&c)+uint32(_consts[99]))
q=22
gu= *_i32(a,uint32(int32(uint32(aB)>>(uint(q)%32))&c)+uint32(_consts[100]))
r=14
gv= *_i32(a,uint32(int32(uint32(aB)>>(uint(r)%32))&c)+uint32(_consts[101]))
c2=gp^(gs^gt-gu+gv)
gw= *_i32(a,uint32(l3)+8)
gx= *_i32(a,uint32(l3)+12)
aC=base.I32_rotl(c2^gw,gx)
gy= *_i32(a,uint32(int32(uint32(aC)>>(uint(r)%32))&c)+uint32(_consts[101]))
gz= *_i32(a,uint32(int32(uint32(aC)>>(uint(q)%32))&c)+uint32(_consts[100]))
gA= *_i32(a,uint32(int32(uint32(aC)>>(uint(p)%32))&c)+uint32(_consts[99]))
gB= *_i32(a,uint32(aC&n<<(uint(o)%32))+uint32(_consts[98]))
c3=gy^(gz+(gA-gB))^c1
gC= *_i32(a,uint32(l3)+20)
aD=base.I32_rotl(gn-c3,gC)
gD= *_i32(a,uint32(aD&n<<(uint(o)%32))+uint32(_consts[98]))
gE= *_i32(a,uint32(int32(uint32(aD)>>(uint(p)%32))&c)+uint32(_consts[99]))
gF= *_i32(a,uint32(int32(uint32(aD)>>(uint(q)%32))&c)+uint32(_consts[100]))
gG= *_i32(a,uint32(int32(uint32(aD)>>(uint(r)%32))&c)+uint32(_consts[101]))
c4=gD+gE^gF-gG^c2
gH= *_i32(a,uint32(l3)+24)
gI= *_i32(a,uint32(l3)+28)
aE=base.I32_rotl(c4+gH,gI)
gJ= *_i32(a,uint32(aE&n<<(uint(o)%32))+uint32(_consts[98]))
gK= *_i32(a,uint32(int32(uint32(aE)>>(uint(p)%32))&c)+uint32(_consts[99]))
gL= *_i32(a,uint32(int32(uint32(aE)>>(uint(q)%32))&c)+uint32(_consts[100]))
gM= *_i32(a,uint32(int32(uint32(aE)>>(uint(r)%32))&c)+uint32(_consts[101]))
c5=gJ^gK-gL+gM^c3
gN= *_i32(a,uint32(l3)+32)
gO= *_i32(a,uint32(l3)+36)
aF=base.I32_rotl(c5^gN,gO)
gP= *_i32(a,uint32(int32(uint32(aF)>>(uint(r)%32))&c)+uint32(_consts[101]))
gQ= *_i32(a,uint32(int32(uint32(aF)>>(uint(q)%32))&c)+uint32(_consts[100]))
gR= *_i32(a,uint32(int32(uint32(aF)>>(uint(p)%32))&c)+uint32(_consts[99]))
gS= *_i32(a,uint32(aF&n<<(uint(o)%32))+uint32(_consts[98]))
c6=gP^(gQ+(gR-gS))^c4
gT= *_i32(a,uint32(l3)+44)
aG=base.I32_rotl(gm-c6,gT)
gU= *_i32(a,uint32(aG&n<<(uint(o)%32))+uint32(_consts[98]))
gV= *_i32(a,uint32(int32(uint32(aG)>>(uint(p)%32))&c)+uint32(_consts[99]))
gW= *_i32(a,uint32(int32(uint32(aG)>>(uint(q)%32))&c)+uint32(_consts[100]))
gX= *_i32(a,uint32(int32(uint32(aG)>>(uint(r)%32))&c)+uint32(_consts[101]))
c7=gU+gV^gW-gX^c5
gY= *_i32(a,uint32(l3)+48)
gZ= *_i32(a,uint32(l3)+52)
aH=base.I32_rotl(c7+gY,gZ)
g0= *_i32(a,uint32(aH&n<<(uint(o)%32))+uint32(_consts[98]))
g1= *_i32(a,uint32(int32(uint32(aH)>>(uint(p)%32))&c)+uint32(_consts[99]))
g2= *_i32(a,uint32(int32(uint32(aH)>>(uint(q)%32))&c)+uint32(_consts[100]))
g3= *_i32(a,uint32(int32(uint32(aH)>>(uint(r)%32))&c)+uint32(_consts[101]))
c8=g0^g1-g2+g3^c6
g4= *_i32(a,uint32(l3)+56)
g5= *_i32(a,uint32(l3)+60)
aI=base.I32_rotl(c8^g4,g5)
g6= *_i32(a,uint32(int32(uint32(aI)>>(uint(r)%32))&c)+uint32(_consts[101]))
g7= *_i32(a,uint32(int32(uint32(aI)>>(uint(q)%32))&c)+uint32(_consts[100]))
g8= *_i32(a,uint32(int32(uint32(aI)>>(uint(p)%32))&c)+uint32(_consts[99]))
g9= *_i32(a,uint32(aI&n<<(uint(o)%32))+uint32(_consts[98]))
c9=g6^(g7+(g8-g9))^c7
ha= *_i32(a,uint32(l3)+68)
aJ=base.I32_rotl(gl-c9,ha)
hb= *_i32(a,uint32(aJ&n<<(uint(o)%32))+uint32(_consts[98]))
hc= *_i32(a,uint32(int32(uint32(aJ)>>(uint(p)%32))&c)+uint32(_consts[99]))
hd= *_i32(a,uint32(int32(uint32(aJ)>>(uint(q)%32))&c)+uint32(_consts[100]))
he= *_i32(a,uint32(int32(uint32(aJ)>>(uint(r)%32))&c)+uint32(_consts[101]))
da=hb+hc^hd-he^c8
hf= *_i32(a,uint32(l3)+72)
hg= *_i32(a,uint32(l3)+76)
aK=base.I32_rotl(da+hf,hg)
hh= *_i32(a,uint32(aK&n<<(uint(o)%32))+uint32(_consts[98]))
hi= *_i32(a,uint32(int32(uint32(aK)>>(uint(p)%32))&c)+uint32(_consts[99]))
hj= *_i32(a,uint32(int32(uint32(aK)>>(uint(q)%32))&c)+uint32(_consts[100]))
hk= *_i32(a,uint32(int32(uint32(aK)>>(uint(r)%32))&c)+uint32(_consts[101]))
db=hh^hi-hj+hk^c9
hl= *_i32(a,uint32(l3)+80)
hm= *_i32(a,uint32(l3)+84)
aL=base.I32_rotl(db^hl,hm)
hn= *_i32(a,uint32(int32(uint32(aL)>>(uint(r)%32))&c)+uint32(_consts[101]))
ho= *_i32(a,uint32(int32(uint32(aL)>>(uint(q)%32))&c)+uint32(_consts[100]))
hp= *_i32(a,uint32(int32(uint32(aL)>>(uint(p)%32))&c)+uint32(_consts[99]))
hq= *_i32(a,uint32(aL&n<<(uint(o)%32))+uint32(_consts[98]))
bR=hn^(ho+(hp-hq))^da
hr= *_i32(a,uint32(l3)+92)
aM=base.I32_rotl(gk-bR,hr)
hs= *_i32(a,uint32(aM&n<<(uint(o)%32))+uint32(_consts[98]))
ht= *_i32(a,uint32(int32(uint32(aM)>>(uint(p)%32))&c)+uint32(_consts[99]))
hu= *_i32(a,uint32(int32(uint32(aM)>>(uint(q)%32))&c)+uint32(_consts[100]))
hv= *_i32(a,uint32(int32(uint32(aM)>>(uint(r)%32))&c)+uint32(_consts[101]))
bS=hs+ht^hu-hv^db
hw= *_i32(a,uint32(l3)+128)
if hw!=0{goto A
}
hx= *_i32(a,uint32(l3)+112)
hy= *_i32(a,uint32(l3)+96)
hz= *_i32(a,uint32(l3)+100)
aN=base.I32_rotl(hy+bS,hz)
aO=255
aP=2
hA= *_i32(a,uint32(aN&aO<<(uint(aP)%32))+uint32(_consts[98]))
aQ=6
s=1020
hB= *_i32(a,uint32(int32(uint32(aN)>>(uint(aQ)%32))&s)+uint32(_consts[99]))
aR=22
hC= *_i32(a,uint32(int32(uint32(aN)>>(uint(aR)%32))&s)+uint32(_consts[100]))
aS=14
hD= *_i32(a,uint32(int32(uint32(aN)>>(uint(aS)%32))&s)+uint32(_consts[101]))
dc=hA^hB-hC+hD^bR
hE= *_i32(a,uint32(l3)+104)
hF= *_i32(a,uint32(l3)+108)
aT=base.I32_rotl(dc^hE,hF)
hG= *_i32(a,uint32(int32(uint32(aT)>>(uint(aS)%32))&s)+uint32(_consts[101]))
hH= *_i32(a,uint32(int32(uint32(aT)>>(uint(aR)%32))&s)+uint32(_consts[100]))
hI= *_i32(a,uint32(int32(uint32(aT)>>(uint(aQ)%32))&s)+uint32(_consts[99]))
hJ= *_i32(a,uint32(aT&aO<<(uint(aP)%32))+uint32(_consts[98]))
dd=hG^(hH+(hI-hJ))^bS
hK= *_i32(a,uint32(l3)+116)
aU=base.I32_rotl(hx-dd,hK)
hL= *_i32(a,uint32(aU&aO<<(uint(aP)%32))+uint32(_consts[98]))
hM= *_i32(a,uint32(int32(uint32(aU)>>(uint(aQ)%32))&s)+uint32(_consts[99]))
hN= *_i32(a,uint32(int32(uint32(aU)>>(uint(aR)%32))&s)+uint32(_consts[100]))
hO= *_i32(a,uint32(int32(uint32(aU)>>(uint(aS)%32))&s)+uint32(_consts[101]))
de=hL+hM^hN-hO^dc
hP= *_i32(a,uint32(l3)+120)
hQ= *_i32(a,uint32(l3)+124)
aV=base.I32_rotl(de+hP,hQ)
hR= *_i32(a,uint32(aV&aO<<(uint(aP)%32))+uint32(_consts[98]))
hS= *_i32(a,uint32(int32(uint32(aV)>>(uint(aQ)%32))&s)+uint32(_consts[99]))
hT= *_i32(a,uint32(int32(uint32(aV)>>(uint(aR)%32))&s)+uint32(_consts[100]))
hU= *_i32(a,uint32(int32(uint32(aV)>>(uint(aS)%32))&s)+uint32(_consts[101]))
df=de
dg=hR^hS-hT+hU^dd
B: *_i32(a,uint32(aA))=dg
*_i32(a,uint32(aA)+4)=df
U= *_i32(a,uint32(f)+12)
*_u8(a,uint32(I)+7)=uint8(U)
V= *_i32(a,uint32(f)+8)
*_u8(a,uint32(I)+3)=uint8(V)
dh=8
di=int32(uint32(U)>>(uint(dh)%32))
*_u8(a,uint32(I)+6)=uint8(di)
dj=16
dk=int32(uint32(U)>>(uint(dj)%32))
*_u8(a,uint32(I)+5)=uint8(dk)
dl=24
dm=int32(uint32(U)>>(uint(dl)%32))
*_u8(a,uint32(I)+4)=uint8(dm)
dn=int32(uint32(V)>>(uint(dh)%32))
*_u8(a,uint32(I)+2)=uint8(dn)
do=int32(uint32(V)>>(uint(dj)%32))
*_u8(a,uint32(I)+1)=uint8(do)
dp=int32(uint32(V)>>(uint(dl)%32))
*_u8(a,uint32(I))=uint8(dp)
dq=di
dr=dp
ds=dk
dt=do
du=dm
dv=U
dw=V
dx=dn
C: *_u8(a,uint32(l4)+6)=uint8(dq)
*_u8(a,uint32(l4)+5)=uint8(ds)
*_u8(a,uint32(l4)+4)=uint8(du)
*_u8(a,uint32(l4)+3)=uint8(dw)
*_u8(a,uint32(l4)+2)=uint8(dx)
*_u8(a,uint32(l4)+1)=uint8(dt)
*_u8(a,uint32(l4))=uint8(dr)
ev=dv
goto u
v:ac=l0
G=l1
bM=l2
cb=aa
cc=ab
D:bN= *_i32(a,uint32(ac))
cd=16
ce= -16711936
R=8
*_i32(a,uint32(f)+8)=int32(uint32((bN^base.I32_rotr(bN,cd))&ce)>>(uint(R)%32))^base.I32_rotr(bN,R)^cc
bO= *_i32(a,uint32(ac+4))
*_i32(a,uint32(f)+12)=int32(uint32((bO^base.I32_rotr(bO,cd))&ce)>>(uint(R)%32))^base.I32_rotr(bO,R)^cb
ad=f+R
ex= *_i32(a,uint32(l3)+88)
ey= *_i32(a,uint32(l3)+64)
ez= *_i32(a,uint32(l3)+40)
eA= *_i32(a,uint32(l3)+16)
eB= *_i32(a,uint32(ad))
cf= *_i32(a,uint32(ad)+4)
eC= *_i32(a,uint32(l3))
eD= *_i32(a,uint32(l3)+4)
ae=base.I32_rotl(cf+eC,eD)
g=255
h=2
eE= *_i32(a,uint32(ae&g<<(uint(h)%32))+uint32(_consts[98]))
i=6
b=1020
eF= *_i32(a,uint32(int32(uint32(ae)>>(uint(i)%32))&b)+uint32(_consts[99]))
j=22
eG= *_i32(a,uint32(int32(uint32(ae)>>(uint(j)%32))&b)+uint32(_consts[100]))
k=14
eH= *_i32(a,uint32(int32(uint32(ae)>>(uint(k)%32))&b)+uint32(_consts[101]))
cg=eB^(eE^eF-eG+eH)
eI= *_i32(a,uint32(l3)+8)
eJ= *_i32(a,uint32(l3)+12)
af=base.I32_rotl(cg^eI,eJ)
eK= *_i32(a,uint32(int32(uint32(af)>>(uint(k)%32))&b)+uint32(_consts[101]))
eL= *_i32(a,uint32(int32(uint32(af)>>(uint(j)%32))&b)+uint32(_consts[100]))
eM= *_i32(a,uint32(int32(uint32(af)>>(uint(i)%32))&b)+uint32(_consts[99]))
eN= *_i32(a,uint32(af&g<<(uint(h)%32))+uint32(_consts[98]))
ch=eK^(eL+(eM-eN))^cf
eO= *_i32(a,uint32(l3)+20)
ag=base.I32_rotl(eA-ch,eO)
eP= *_i32(a,uint32(ag&g<<(uint(h)%32))+uint32(_consts[98]))
eQ= *_i32(a,uint32(int32(uint32(ag)>>(uint(i)%32))&b)+uint32(_consts[99]))
eR= *_i32(a,uint32(int32(uint32(ag)>>(uint(j)%32))&b)+uint32(_consts[100]))
eS= *_i32(a,uint32(int32(uint32(ag)>>(uint(k)%32))&b)+uint32(_consts[101]))
ci=eP+eQ^eR-eS^cg
eT= *_i32(a,uint32(l3)+24)
eU= *_i32(a,uint32(l3)+28)
ah=base.I32_rotl(ci+eT,eU)
eV= *_i32(a,uint32(ah&g<<(uint(h)%32))+uint32(_consts[98]))
eW= *_i32(a,uint32(int32(uint32(ah)>>(uint(i)%32))&b)+uint32(_consts[99]))
eX= *_i32(a,uint32(int32(uint32(ah)>>(uint(j)%32))&b)+uint32(_consts[100]))
eY= *_i32(a,uint32(int32(uint32(ah)>>(uint(k)%32))&b)+uint32(_consts[101]))
cj=eV^eW-eX+eY^ch
eZ= *_i32(a,uint32(l3)+32)
e0= *_i32(a,uint32(l3)+36)
ai=base.I32_rotl(cj^eZ,e0)
e1= *_i32(a,uint32(int32(uint32(ai)>>(uint(k)%32))&b)+uint32(_consts[101]))
e2= *_i32(a,uint32(int32(uint32(ai)>>(uint(j)%32))&b)+uint32(_consts[100]))
e3= *_i32(a,uint32(int32(uint32(ai)>>(uint(i)%32))&b)+uint32(_consts[99]))
e4= *_i32(a,uint32(ai&g<<(uint(h)%32))+uint32(_consts[98]))
ck=e1^(e2+(e3-e4))^ci
e5= *_i32(a,uint32(l3)+44)
aj=base.I32_rotl(ez-ck,e5)
e6= *_i32(a,uint32(aj&g<<(uint(h)%32))+uint32(_consts[98]))
e7= *_i32(a,uint32(int32(uint32(aj)>>(uint(i)%32))&b)+uint32(_consts[99]))
e8= *_i32(a,uint32(int32(uint32(aj)>>(uint(j)%32))&b)+uint32(_consts[100]))
e9= *_i32(a,uint32(int32(uint32(aj)>>(uint(k)%32))&b)+uint32(_consts[101]))
cl=e6+e7^e8-e9^cj
fa= *_i32(a,uint32(l3)+48)
fb= *_i32(a,uint32(l3)+52)
ak=base.I32_rotl(cl+fa,fb)
fc= *_i32(a,uint32(ak&g<<(uint(h)%32))+uint32(_consts[98]))
fd= *_i32(a,uint32(int32(uint32(ak)>>(uint(i)%32))&b)+uint32(_consts[99]))
fe= *_i32(a,uint32(int32(uint32(ak)>>(uint(j)%32))&b)+uint32(_consts[100]))
ff= *_i32(a,uint32(int32(uint32(ak)>>(uint(k)%32))&b)+uint32(_consts[101]))
cm=fc^fd-fe+ff^ck
fg= *_i32(a,uint32(l3)+56)
fh= *_i32(a,uint32(l3)+60)
al=base.I32_rotl(cm^fg,fh)
fi= *_i32(a,uint32(int32(uint32(al)>>(uint(k)%32))&b)+uint32(_consts[101]))
fj= *_i32(a,uint32(int32(uint32(al)>>(uint(j)%32))&b)+uint32(_consts[100]))
fk= *_i32(a,uint32(int32(uint32(al)>>(uint(i)%32))&b)+uint32(_consts[99]))
fl= *_i32(a,uint32(al&g<<(uint(h)%32))+uint32(_consts[98]))
cn=fi^(fj+(fk-fl))^cl
fm= *_i32(a,uint32(l3)+68)
am=base.I32_rotl(ey-cn,fm)
fn= *_i32(a,uint32(am&g<<(uint(h)%32))+uint32(_consts[98]))
fo= *_i32(a,uint32(int32(uint32(am)>>(uint(i)%32))&b)+uint32(_consts[99]))
fp= *_i32(a,uint32(int32(uint32(am)>>(uint(j)%32))&b)+uint32(_consts[100]))
fq= *_i32(a,uint32(int32(uint32(am)>>(uint(k)%32))&b)+uint32(_consts[101]))
co=fn+fo^fp-fq^cm
fr= *_i32(a,uint32(l3)+72)
fs= *_i32(a,uint32(l3)+76)
an=base.I32_rotl(co+fr,fs)
ft= *_i32(a,uint32(an&g<<(uint(h)%32))+uint32(_consts[98]))
fu= *_i32(a,uint32(int32(uint32(an)>>(uint(i)%32))&b)+uint32(_consts[99]))
fv= *_i32(a,uint32(int32(uint32(an)>>(uint(j)%32))&b)+uint32(_consts[100]))
fw= *_i32(a,uint32(int32(uint32(an)>>(uint(k)%32))&b)+uint32(_consts[101]))
cp=ft^fu-fv+fw^cn
fx= *_i32(a,uint32(l3)+80)
fy= *_i32(a,uint32(l3)+84)
ao=base.I32_rotl(cp^fx,fy)
fz= *_i32(a,uint32(int32(uint32(ao)>>(uint(k)%32))&b)+uint32(_consts[101]))
fA= *_i32(a,uint32(int32(uint32(ao)>>(uint(j)%32))&b)+uint32(_consts[100]))
fB= *_i32(a,uint32(int32(uint32(ao)>>(uint(i)%32))&b)+uint32(_consts[99]))
fC= *_i32(a,uint32(ao&g<<(uint(h)%32))+uint32(_consts[98]))
bP=fz^(fA+(fB-fC))^co
fD= *_i32(a,uint32(l3)+92)
ap=base.I32_rotl(ex-bP,fD)
fE= *_i32(a,uint32(ap&g<<(uint(h)%32))+uint32(_consts[98]))
fF= *_i32(a,uint32(int32(uint32(ap)>>(uint(i)%32))&b)+uint32(_consts[99]))
fG= *_i32(a,uint32(int32(uint32(ap)>>(uint(j)%32))&b)+uint32(_consts[100]))
fH= *_i32(a,uint32(int32(uint32(ap)>>(uint(k)%32))&b)+uint32(_consts[101]))
bQ=fE+fF^fG-fH^cp
fI= *_i32(a,uint32(l3)+128)
if fI!=0{goto E
}
fJ= *_i32(a,uint32(l3)+112)
fK= *_i32(a,uint32(l3)+96)
fL= *_i32(a,uint32(l3)+100)
aq=base.I32_rotl(fK+bQ,fL)
ar=255
as=2
fM= *_i32(a,uint32(aq&ar<<(uint(as)%32))+uint32(_consts[98]))
at=6
l=1020
fN= *_i32(a,uint32(int32(uint32(aq)>>(uint(at)%32))&l)+uint32(_consts[99]))
au=22
fO= *_i32(a,uint32(int32(uint32(aq)>>(uint(au)%32))&l)+uint32(_consts[100]))
av=14
fP= *_i32(a,uint32(int32(uint32(aq)>>(uint(av)%32))&l)+uint32(_consts[101]))
cq=fM^fN-fO+fP^bP
fQ= *_i32(a,uint32(l3)+104)
fR= *_i32(a,uint32(l3)+108)
aw=base.I32_rotl(cq^fQ,fR)
fS= *_i32(a,uint32(int32(uint32(aw)>>(uint(av)%32))&l)+uint32(_consts[101]))
fT= *_i32(a,uint32(int32(uint32(aw)>>(uint(au)%32))&l)+uint32(_consts[100]))
fU= *_i32(a,uint32(int32(uint32(aw)>>(uint(at)%32))&l)+uint32(_consts[99]))
fV= *_i32(a,uint32(aw&ar<<(uint(as)%32))+uint32(_consts[98]))
cr=fS^(fT+(fU-fV))^bQ
fW= *_i32(a,uint32(l3)+116)
ax=base.I32_rotl(fJ-cr,fW)
fX= *_i32(a,uint32(ax&ar<<(uint(as)%32))+uint32(_consts[98]))
fY= *_i32(a,uint32(int32(uint32(ax)>>(uint(at)%32))&l)+uint32(_consts[99]))
fZ= *_i32(a,uint32(int32(uint32(ax)>>(uint(au)%32))&l)+uint32(_consts[100]))
f0= *_i32(a,uint32(int32(uint32(ax)>>(uint(av)%32))&l)+uint32(_consts[101]))
cs=fX+fY^fZ-f0^cq
f1= *_i32(a,uint32(l3)+120)
f2= *_i32(a,uint32(l3)+124)
ay=base.I32_rotl(cs+f1,f2)
f3= *_i32(a,uint32(ay&ar<<(uint(as)%32))+uint32(_consts[98]))
f4= *_i32(a,uint32(int32(uint32(ay)>>(uint(at)%32))&l)+uint32(_consts[99]))
f5= *_i32(a,uint32(int32(uint32(ay)>>(uint(au)%32))&l)+uint32(_consts[100]))
f6= *_i32(a,uint32(int32(uint32(ay)>>(uint(av)%32))&l)+uint32(_consts[101]))
ct=cs
cu=f3^f4-f5+f6^cr
F: *_i32(a,uint32(ad))=cu
*_i32(a,uint32(ad)+4)=ct
N= *_i32(a,uint32(f)+12)
*_u8(a,uint32(G+7))=uint8(N)
O= *_i32(a,uint32(f)+8)
*_u8(a,uint32(G+3))=uint8(O)
S=8
f7=int32(uint32(N)>>(uint(S)%32))
*_u8(a,uint32(G+6))=uint8(f7)
cv=16
f8=int32(uint32(N)>>(uint(cv)%32))
*_u8(a,uint32(G+5))=uint8(f8)
cw=24
f9=int32(uint32(N)>>(uint(cw)%32))
*_u8(a,uint32(G+4))=uint8(f9)
ga=int32(uint32(O)>>(uint(S)%32))
*_u8(a,uint32(G+2))=uint8(ga)
gb=int32(uint32(O)>>(uint(cv)%32))
*_u8(a,uint32(G+1))=uint8(gb)
gc=int32(uint32(O)>>(uint(cw)%32))
*_u8(a,uint32(G))=uint8(gc)
cx=ac+S
cy=G+S
cz=bM-S
if 15<uint32(bM){ac=cx
G=cy
bM=cz
cb=N
cc=O
goto D
}
cA=cx
I=cy
az=cz
F=N
J=O
goto w
E:ct=bP
cu=bQ
goto F
x:cB=8
cC=16
cD=24
dq=int32(uint32(F)>>(uint(cB)%32))
dr=int32(uint32(J)>>(uint(cD)%32))
ds=int32(uint32(F)>>(uint(cC)%32))
dt=int32(uint32(J)>>(uint(cC)%32))
du=int32(uint32(F)>>(uint(cD)%32))
dv=F
dw=J
dx=int32(uint32(J)>>(uint(cB)%32))
goto C
h:gj=int32(*_u8(a,uint32(cW-1)))
cZ=cY
c0=gj<<24|cX^J
goto z
i:cV=cS-1
gi=int32(*_u8(a,uint32(cV)))
cW=cV
cX=gi<<16|cT
cY=cU
goto h
j:cR=cO-1
gh=int32(*_u8(a,uint32(cR)))
cS=cR
cT=gh<<8|cP
cU=cQ
goto i
k:cN=cL-1
gg=int32(*_u8(a,uint32(cN)))
cO=cN
cP=gg
cQ=cM
goto j
l:cK=cI-1
gf=int32(*_u8(a,uint32(cK)))
cL=cK
cM=gf<<24|cJ^F
goto k
m:cH=cF-1
ge=int32(*_u8(a,uint32(cH)))
cI=cH
cJ=ge<<16|cG
goto l
y:cE=K-1
gd=int32(*_u8(a,uint32(cE)))
cF=cE
cG=gd<<8
goto m
A:df=bR
dg=bS
goto B
o:aW=l0
H=l1
bT=l2
dy=aa
dz=ab
G:bU= *_i32(a,uint32(aW))
dA=16
dB= -16711936
W=8
bV=int32(uint32((bU^base.I32_rotr(bU,dA))&dB)>>(uint(W)%32))^base.I32_rotr(bU,W)
*_i32(a,uint32(f)+8)=bV
bW= *_i32(a,uint32(aW+4))
bX=int32(uint32((bW^base.I32_rotr(bW,dA))&dB)>>(uint(W)%32))^base.I32_rotr(bW,W)
*_i32(a,uint32(f)+12)=bX
aX=f+W
bY= *_i32(a,uint32(aX)+4)
dC= *_i32(a,uint32(aX))
hV= *_i32(a,uint32(l3)+4)
hW= *_i32(a,uint32(l3))
hX= *_i32(a,uint32(l3)+128)
if hX==0{goto H
}
bZ=bY
dG=dC
I:in= *_i32(a,uint32(l3)+16)
io= *_i32(a,uint32(l3)+40)
ip= *_i32(a,uint32(l3)+64)
iq= *_i32(a,uint32(l3)+88)
ir= *_i32(a,uint32(l3)+92)
a7=base.I32_rotl(iq-bZ,ir)
u=255
v=2
is= *_i32(a,uint32(a7&u<<(uint(v)%32))+uint32(_consts[98]))
w=6
d=1020
it= *_i32(a,uint32(int32(uint32(a7)>>(uint(w)%32))&d)+uint32(_consts[99]))
x=22
iu= *_i32(a,uint32(int32(uint32(a7)>>(uint(x)%32))&d)+uint32(_consts[100]))
y=14
iv= *_i32(a,uint32(int32(uint32(a7)>>(uint(y)%32))&d)+uint32(_consts[101]))
dH=is+it^iu-iv^dG
iw= *_i32(a,uint32(l3)+80)
ix= *_i32(a,uint32(l3)+84)
a8=base.I32_rotl(dH^iw,ix)
iy= *_i32(a,uint32(int32(uint32(a8)>>(uint(y)%32))&d)+uint32(_consts[101]))
iz= *_i32(a,uint32(int32(uint32(a8)>>(uint(x)%32))&d)+uint32(_consts[100]))
iA= *_i32(a,uint32(int32(uint32(a8)>>(uint(w)%32))&d)+uint32(_consts[99]))
iB= *_i32(a,uint32(a8&u<<(uint(v)%32))+uint32(_consts[98]))
dI=iy^(iz+(iA-iB))^bZ
iC= *_i32(a,uint32(l3)+72)
iD= *_i32(a,uint32(l3)+76)
a9=base.I32_rotl(dI+iC,iD)
iE= *_i32(a,uint32(a9&u<<(uint(v)%32))+uint32(_consts[98]))
iF= *_i32(a,uint32(int32(uint32(a9)>>(uint(w)%32))&d)+uint32(_consts[99]))
iG= *_i32(a,uint32(int32(uint32(a9)>>(uint(x)%32))&d)+uint32(_consts[100]))
iH= *_i32(a,uint32(int32(uint32(a9)>>(uint(y)%32))&d)+uint32(_consts[101]))
dJ=iE^iF-iG+iH^dH
iI= *_i32(a,uint32(l3)+68)
ba=base.I32_rotl(ip-dJ,iI)
iJ= *_i32(a,uint32(ba&u<<(uint(v)%32))+uint32(_consts[98]))
iK= *_i32(a,uint32(int32(uint32(ba)>>(uint(w)%32))&d)+uint32(_consts[99]))
iL= *_i32(a,uint32(int32(uint32(ba)>>(uint(x)%32))&d)+uint32(_consts[100]))
iM= *_i32(a,uint32(int32(uint32(ba)>>(uint(y)%32))&d)+uint32(_consts[101]))
dK=iJ+iK^iL-iM^dI
iN= *_i32(a,uint32(l3)+56)
iO= *_i32(a,uint32(l3)+60)
bb=base.I32_rotl(dK^iN,iO)
iP= *_i32(a,uint32(int32(uint32(bb)>>(uint(y)%32))&d)+uint32(_consts[101]))
iQ= *_i32(a,uint32(int32(uint32(bb)>>(uint(x)%32))&d)+uint32(_consts[100]))
iR= *_i32(a,uint32(int32(uint32(bb)>>(uint(w)%32))&d)+uint32(_consts[99]))
iS= *_i32(a,uint32(bb&u<<(uint(v)%32))+uint32(_consts[98]))
dL=iP^(iQ+(iR-iS))^dJ
iT= *_i32(a,uint32(l3)+48)
iU= *_i32(a,uint32(l3)+52)
bc=base.I32_rotl(dL+iT,iU)
iV= *_i32(a,uint32(bc&u<<(uint(v)%32))+uint32(_consts[98]))
iW= *_i32(a,uint32(int32(uint32(bc)>>(uint(w)%32))&d)+uint32(_consts[99]))
iX= *_i32(a,uint32(int32(uint32(bc)>>(uint(x)%32))&d)+uint32(_consts[100]))
iY= *_i32(a,uint32(int32(uint32(bc)>>(uint(y)%32))&d)+uint32(_consts[101]))
dM=iV^iW-iX+iY^dK
iZ= *_i32(a,uint32(l3)+44)
bd=base.I32_rotl(io-dM,iZ)
i0= *_i32(a,uint32(bd&u<<(uint(v)%32))+uint32(_consts[98]))
i1= *_i32(a,uint32(int32(uint32(bd)>>(uint(w)%32))&d)+uint32(_consts[99]))
i2= *_i32(a,uint32(int32(uint32(bd)>>(uint(x)%32))&d)+uint32(_consts[100]))
i3= *_i32(a,uint32(int32(uint32(bd)>>(uint(y)%32))&d)+uint32(_consts[101]))
dN=i0+i1^i2-i3^dL
i4= *_i32(a,uint32(l3)+32)
i5= *_i32(a,uint32(l3)+36)
be=base.I32_rotl(dN^i4,i5)
i6= *_i32(a,uint32(int32(uint32(be)>>(uint(y)%32))&d)+uint32(_consts[101]))
i7= *_i32(a,uint32(int32(uint32(be)>>(uint(x)%32))&d)+uint32(_consts[100]))
i8= *_i32(a,uint32(int32(uint32(be)>>(uint(w)%32))&d)+uint32(_consts[99]))
i9= *_i32(a,uint32(be&u<<(uint(v)%32))+uint32(_consts[98]))
dO=i6^(i7+(i8-i9))^dM
ja= *_i32(a,uint32(l3)+24)
jb= *_i32(a,uint32(l3)+28)
bf=base.I32_rotl(dO+ja,jb)
jc= *_i32(a,uint32(bf&u<<(uint(v)%32))+uint32(_consts[98]))
jd= *_i32(a,uint32(int32(uint32(bf)>>(uint(w)%32))&d)+uint32(_consts[99]))
je= *_i32(a,uint32(int32(uint32(bf)>>(uint(x)%32))&d)+uint32(_consts[100]))
jf= *_i32(a,uint32(int32(uint32(bf)>>(uint(y)%32))&d)+uint32(_consts[101]))
dP=jc^jd-je+jf^dN
jg= *_i32(a,uint32(l3)+20)
bg=base.I32_rotl(in-dP,jg)
jh= *_i32(a,uint32(bg&u<<(uint(v)%32))+uint32(_consts[98]))
ji= *_i32(a,uint32(int32(uint32(bg)>>(uint(w)%32))&d)+uint32(_consts[99]))
jj= *_i32(a,uint32(int32(uint32(bg)>>(uint(x)%32))&d)+uint32(_consts[100]))
jk= *_i32(a,uint32(int32(uint32(bg)>>(uint(y)%32))&d)+uint32(_consts[101]))
dQ=jh+ji^jj-jk^dO
jl= *_i32(a,uint32(l3)+8)
jm= *_i32(a,uint32(l3)+12)
bh=base.I32_rotl(dQ^jl,jm)
jn= *_i32(a,uint32(int32(uint32(bh)>>(uint(y)%32))&d)+uint32(_consts[101]))
jo= *_i32(a,uint32(int32(uint32(bh)>>(uint(x)%32))&d)+uint32(_consts[100]))
jp= *_i32(a,uint32(int32(uint32(bh)>>(uint(w)%32))&d)+uint32(_consts[99]))
jq= *_i32(a,uint32(bh&u<<(uint(v)%32))+uint32(_consts[98]))
dR=jn^(jo+(jp-jq))^dP
*_i32(a,uint32(aX)+4)=dR
bi=base.I32_rotl(dR+hW,hV)
jr= *_i32(a,uint32(bi&u<<(uint(v)%32))+uint32(_consts[98]))
js= *_i32(a,uint32(int32(uint32(bi)>>(uint(w)%32))&d)+uint32(_consts[99]))
jt= *_i32(a,uint32(int32(uint32(bi)>>(uint(x)%32))&d)+uint32(_consts[100]))
ju= *_i32(a,uint32(int32(uint32(bi)>>(uint(y)%32))&d)+uint32(_consts[101]))
*_i32(a,uint32(aX))=jr^js-jt+ju^dQ
jv= *_i32(a,uint32(f)+12)
bj=dy^jv
*_u8(a,uint32(H+7))=uint8(bj)
jw= *_i32(a,uint32(f)+8)
bk=dz^jw
*_u8(a,uint32(H+3))=uint8(bk)
X=8
jx=int32(uint32(bj)>>(uint(X)%32))
*_u8(a,uint32(H+6))=uint8(jx)
dS=16
jy=int32(uint32(bj)>>(uint(dS)%32))
*_u8(a,uint32(H+5))=uint8(jy)
dT=24
jz=int32(uint32(bj)>>(uint(dT)%32))
*_u8(a,uint32(H+4))=uint8(jz)
jA=int32(uint32(bk)>>(uint(X)%32))
*_u8(a,uint32(H+2))=uint8(jA)
jB=int32(uint32(bk)>>(uint(dS)%32))
*_u8(a,uint32(H+1))=uint8(jB)
jC=int32(uint32(bk)>>(uint(dT)%32))
*_u8(a,uint32(H))=uint8(jC)
dU=aW+X
dV=H+X
dW=bT-X
if 15<uint32(bT){aW=dU
H=dV
bT=dW
dy=bX
dz=bV
goto G
}
b0=dU
dX=dV
bl=dW
b1=bX
b2=bV
goto p
H:hY= *_i32(a,uint32(l3)+112)
hZ= *_i32(a,uint32(l3)+120)
h0= *_i32(a,uint32(l3)+124)
aY=base.I32_rotl(hZ+bY,h0)
aZ=255
a0=2
h1= *_i32(a,uint32(aY&aZ<<(uint(a0)%32))+uint32(_consts[98]))
a1=6
t=1020
h2= *_i32(a,uint32(int32(uint32(aY)>>(uint(a1)%32))&t)+uint32(_consts[99]))
a2=22
h3= *_i32(a,uint32(int32(uint32(aY)>>(uint(a2)%32))&t)+uint32(_consts[100]))
a3=14
h4= *_i32(a,uint32(int32(uint32(aY)>>(uint(a3)%32))&t)+uint32(_consts[101]))
dD=h1^h2-h3+h4^dC
h5= *_i32(a,uint32(l3)+116)
a4=base.I32_rotl(hY-dD,h5)
h6= *_i32(a,uint32(a4&aZ<<(uint(a0)%32))+uint32(_consts[98]))
h7= *_i32(a,uint32(int32(uint32(a4)>>(uint(a1)%32))&t)+uint32(_consts[99]))
h8= *_i32(a,uint32(int32(uint32(a4)>>(uint(a2)%32))&t)+uint32(_consts[100]))
h9= *_i32(a,uint32(int32(uint32(a4)>>(uint(a3)%32))&t)+uint32(_consts[101]))
dE=h6+h7^h8-h9^bY
ia= *_i32(a,uint32(l3)+104)
ib= *_i32(a,uint32(l3)+108)
a5=base.I32_rotl(dE^ia,ib)
ic= *_i32(a,uint32(int32(uint32(a5)>>(uint(a3)%32))&t)+uint32(_consts[101]))
id= *_i32(a,uint32(int32(uint32(a5)>>(uint(a2)%32))&t)+uint32(_consts[100]))
ie= *_i32(a,uint32(int32(uint32(a5)>>(uint(a1)%32))&t)+uint32(_consts[99]))
ig= *_i32(a,uint32(a5&aZ<<(uint(a0)%32))+uint32(_consts[98]))
dF=ic^(id+(ie-ig))^dD
ih= *_i32(a,uint32(l3)+96)
ii= *_i32(a,uint32(l3)+100)
a6=base.I32_rotl(dF+ih,ii)
ij= *_i32(a,uint32(a6&aZ<<(uint(a0)%32))+uint32(_consts[98]))
ik= *_i32(a,uint32(int32(uint32(a6)>>(uint(a1)%32))&t)+uint32(_consts[99]))
il= *_i32(a,uint32(int32(uint32(a6)>>(uint(a2)%32))&t)+uint32(_consts[100]))
im= *_i32(a,uint32(int32(uint32(a6)>>(uint(a3)%32))&t)+uint32(_consts[101]))
bZ=ij^ik-il+im^dE
dG=dF
goto I
q:P=b2
Q=b1
goto g
r:jG= *_i32(a,uint32(l3)+112)
jH= *_i32(a,uint32(l3)+120)
jI= *_i32(a,uint32(l3)+124)
bn=base.I32_rotl(jH+b7,jI)
bo=255
bp=2
jJ= *_i32(a,uint32(bn&bo<<(uint(bp)%32))+uint32(_consts[98]))
bq=6
z=1020
jK= *_i32(a,uint32(int32(uint32(bn)>>(uint(bq)%32))&z)+uint32(_consts[99]))
br=22
jL= *_i32(a,uint32(int32(uint32(bn)>>(uint(br)%32))&z)+uint32(_consts[100]))
bs=14
jM= *_i32(a,uint32(int32(uint32(bn)>>(uint(bs)%32))&z)+uint32(_consts[101]))
d1=jJ^jK-jL+jM^d0
jN= *_i32(a,uint32(l3)+116)
bt=base.I32_rotl(jG-d1,jN)
jO= *_i32(a,uint32(bt&bo<<(uint(bp)%32))+uint32(_consts[98]))
jP= *_i32(a,uint32(int32(uint32(bt)>>(uint(bq)%32))&z)+uint32(_consts[99]))
jQ= *_i32(a,uint32(int32(uint32(bt)>>(uint(br)%32))&z)+uint32(_consts[100]))
jR= *_i32(a,uint32(int32(uint32(bt)>>(uint(bs)%32))&z)+uint32(_consts[101]))
d2=jO+jP^jQ-jR^b7
jS= *_i32(a,uint32(l3)+104)
jT= *_i32(a,uint32(l3)+108)
bu=base.I32_rotl(d2^jS,jT)
jU= *_i32(a,uint32(int32(uint32(bu)>>(uint(bs)%32))&z)+uint32(_consts[101]))
jV= *_i32(a,uint32(int32(uint32(bu)>>(uint(br)%32))&z)+uint32(_consts[100]))
jW= *_i32(a,uint32(int32(uint32(bu)>>(uint(bq)%32))&z)+uint32(_consts[99]))
jX= *_i32(a,uint32(bu&bo<<(uint(bp)%32))+uint32(_consts[98]))
d3=jU^(jV+(jW-jX))^d1
jY= *_i32(a,uint32(l3)+96)
jZ= *_i32(a,uint32(l3)+100)
bv=base.I32_rotl(d3+jY,jZ)
j0= *_i32(a,uint32(bv&bo<<(uint(bp)%32))+uint32(_consts[98]))
j1= *_i32(a,uint32(int32(uint32(bv)>>(uint(bq)%32))&z)+uint32(_consts[99]))
j2= *_i32(a,uint32(int32(uint32(bv)>>(uint(br)%32))&z)+uint32(_consts[100]))
j3= *_i32(a,uint32(int32(uint32(bv)>>(uint(bs)%32))&z)+uint32(_consts[101]))
b8=j0^j1-j2+j3^d2
d4=d3
goto s
a:lj=int32(uint32(bI)>>24)
*_u8(a,uint32(er-1))=uint8(lj)
P=b6
Q=b4
goto g
b:eq=ep-1
li=int32(uint32(bI)>>16)
*_u8(a,uint32(eq))=uint8(li)
er=eq
goto a
c:eo=en-1
lh=int32(uint32(bI)>>8)
*_u8(a,uint32(eo))=uint8(lh)
ep=eo
goto b
d:em=el-1
*_u8(a,uint32(em))=uint8(bI)
en=em
goto c
e:ek=ej-1
lg=int32(uint32(b9)>>24)
*_u8(a,uint32(ek))=uint8(lg)
el=ek
goto d
f:ei=eh-1
lf=int32(uint32(b9)>>16)
*_u8(a,uint32(ei))=uint8(lf)
ej=ei
goto e
t:eg=L-1
le=int32(uint32(b9)>>8)
*_u8(a,uint32(eg))=uint8(le)
eh=eg
goto f
}
func Fn27171(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var dT,g,dU,b,l,dV,dW,an,dX,dY,dZ,bH,bI,d0,ao,d1 int32
var d2,bJ,E,bK,bL,d3,bM,bN,bO,F,ap,G,bP,bQ,d4,d5 int32
var d6,H,bR,bS,d7,bT,bU,I,aq,J,bV,bW,d8,d9,ea,eb int32
var ar,s,n,ec,ed,bX,as,bY,ee,at,t,au,bZ,ef,av,b0 int32
var b1,b2,aw,b3,K,L,b4,c,u,o,ax,b5,N,O,eg,b6 int32
var eh,b7,ay,b8,b9,ca,v,az,cb,P,cc,aA,Q,aB,cd,ce int32
var ei,w,cf,aC,R,cg,S,aD,aE,ch,ci,ej,aF,aG,aH,cj int32
var ck,i,aI,d,aJ,cl,cm,aK,aL,ek,cn,aM,aN,el,co,cp int32
var cq,em,cr,cs,T,U,aO,ct,aP,aQ,en,cu,cv,aR,cw,cx int32
var aS,aT,aU,cy,eo,cz,ep,cA,cB,p,x,aV,aW,eq,cC,cD int32
var cE,cF,cG,cH,cI,er,es,cJ,et,eu,V,cK,cL,ev,cM,cN int32
var cO,W,aX,X,cP,cQ,ew,ex,ey,Y,cR,cS,ez,cT,cU,Z int32
var aY,aa,cV,cW,eA,eB,cX,h,eC,j,k,ab,eD,eE,cY,aZ int32
var cZ,eF,a0,y,a1,c0,eG,a2,c1,c2,c3,a3,c4,ac,ad,c5 int32
var e,z,q,a4,c6,ae,af,eH,c7,eI,c8,a5,c9,da,db,A int32
var a6,dc,ag,dd,a7,ah,a8,de,df,eJ,B,dg,a9,ai,dh,aj int32
var ba,bb,di,dj,eK,bc,bd,be,dk,dl,bf,f,bg,dm,dn,bh int32
var bi,eL,do,bj,bk,eM,dp,dq,dr,eN,ds,ak,al,bl,dt,bm int32
var bn,eO,du,dv,bo,dw,dx,bp,bq,br,dy,eP,dz,eQ,dA,bs int32
var dB,r,C,bt,bu,eR,dC,dD,dE,dF,dG,dH,dI,eS,bv,bw int32
var bx,by,eT,dJ,bz,bA,eU,dK,bB,bC,eV,dL,bD,bE,dM,am int32
var bF,bG,D,eW,dN,eX,dO,dP,eY,dQ,dR,dS,eZ int32
dT=m.G0
g=dT-48
m.G0=g
dU= *_i32(a,uint32(l1)+4048)
b= *_i32(a,uint32(dU))
l=b+82
dV=int32(*_u8(a,uint32(b)))
dW=int32(*_u8(a,uint32(dV)+uint32(_consts[102])))
an=dW-6
dX= *_i32(a,uint32(l0)+uint32(_consts[103]))
dY=int32(*_u8(a,uint32(dX)+77))
dZ=int32(*_u8(a,uint32(b)+2))
if dZ!=0{goto b
}
bH= *_i32(a,uint32(l1)+4056)
bI= *_i32(a,uint32(l1)+4060)
if bI!=0{goto n
}
ao=0
o:d1= *_i32(a,uint32(l1)+uint32(_consts[104]))
if bH!=0{goto p
}
bJ=ao
q:E=d1+an*18+bJ*6
bK=E+11204
bL=Fn27039(m,l2+8,bK,2)
a=m.M
d3=int32(*_u8(a,uint32(l2)+32))
if d3!=0{goto r
}
s:if bL==0{goto b
}
d6= *_i32(a,uint32(l1)+uint32(_consts[104]))
H=d6+an<<4
bR=H+9720
bS=Fn27039(m,l2+8,bR,7)
a=m.M
d7=int32(*_u8(a,uint32(l2)+32))
if d7!=0{goto t
}
u:ea=bS+2
*_u8(a,uint32(b)+130)=uint8(ea)
eb= *_i32(a,uint32(l0)+uint32(_consts[103]))
ar= *_i32(a,uint32(eb)+72)
s=0
n=g+16
ec= *_i32(a,uint32(l1)+4088)
if(s-ec)&504==s{goto v
}
bX= *_i32(a,uint32(l1)+4056)
as= *_i32(a,uint32(l1)+4060)
if as!=0{goto w
}
bY=bX
x:at=s
t=bY
au=0
y:bZ=0
if t!=0{goto z
}
av=s
A:if au|av==0{ck=bZ
goto d
}
b0=82
b1=0
b2=bZ
aw=b1
b3=au
K=av
L=b1
B:b4=1
c=b2
u=aw
o=b3
ax=at+b0+aw<<(uint(b4)%32)
C:if K!=0{goto D
}
b5=0
E:if b5==0{goto F
}
N=int32(*_u16(a,uint32(t+b0+L<<(uint(b4)%32))))
O=int32(*_u16(a,uint32(ax)))
if uint32(N)<uint32(O){goto G
}
if 0<c{goto H
}
I:b7=1
*_u16(a,uint32(n+c<<(uint(b7)%32)))=uint16(O)
ay=c+b7
J:b8=1
b9=o-b8
ca=u+b8
if O!=N{c=ay
u=ca
o=b9
ax=ax+2
goto C
}
aF=ay
aG=ca
aH=b9
e:cj=1
b2=aF
aw=aG
b3=aH
K=K-cj
L=L+cj
goto B
b:if dY!=0{goto a
}
er=int32(*_u8(a,uint32(b)+3))
if er!=0{goto a
}
es=int32(*_u8(a,uint32(l1)+12))
if es!=1{goto a
}
cJ=0
et= *_i32(a,uint32(l1)+uint32(_consts[104]))
eu=int32(*_u8(a,uint32(b)+130))
V=et+base.B2i32(eu!=cJ)*6
cK=V+11330
cL=Fn27039(m,l2+8,cK,2)
a=m.M
ev=int32(*_u8(a,uint32(l2)+32))
if ev!=0{goto K
}
L:if cL==0{goto a
}
ey= *_i32(a,uint32(l1)+uint32(_consts[104]))
Y=ey+an<<4
cR=Y+9832
cS=Fn27039(m,l2+8,cR,7)
a=m.M
ez=int32(*_u8(a,uint32(l2)+32))
if ez!=0{goto M
}
N:cX=cS+2
*_u8(a,uint32(b)+131)=uint8(cX)
h=cX&255
eC= *_i32(a,uint32(l0)+uint32(_consts[103]))
j= *_i32(a,uint32(eC)+72)
k=g+16
ab=0
eD= *_i32(a,uint32(l1)+4088)
if(ab-eD)&504==ab{goto O
}
cY= *_i32(a,uint32(l1)+4056)
aZ= *_i32(a,uint32(l1)+4060)
if aZ!=0{goto P
}
cZ=cY
Q:a0=ab
y=cZ
a1=0
R:c0=0
if y!=0{goto S
}
a2=ab
T:if a1|a2==0{dl=c0
goto f
}
c1=82
c2=8
c3=c0
a3=c2
c4=a1
ac=a2
ad=c2
U:c5=1
e=c3
z=a3
q=c4
a4=a0+c1+a3<<(uint(c5)%32)
V:if ac!=0{goto W
}
c6=0
X:if c6==0{goto Y
}
ae=int32(*_u16(a,uint32(y+c1+ad<<(uint(c5)%32))))
af=int32(*_u16(a,uint32(a4)))
if uint32(ae)<uint32(af){goto Z
}
if 0<e{goto aa
}
ab:c8=1
*_u16(a,uint32(k+e<<(uint(c8)%32)))=uint16(af)
a5=e+c8
ac:c9=1
da=q-c9
db=z+c9
if af!=ae{e=a5
z=db
q=da
a4=a4+2
goto V
}
bc=a5
bd=db
be=da
g:dk=1
c3=bc
a3=bd
c4=be
ac=ac-dk
ad=ad+dk
goto U
n:d0=int32(*_u8(a,uint32(bI)+130))
ao=base.B2i32(d0!=0)
goto o
p:d2=int32(*_u8(a,uint32(bH)+130))
bJ=ao+base.B2i32(d2!=0)
goto q
r:bM=4
bN=int32(*_u16(a,uint32(E)+uint32(_consts[105])))
bO=int32(uint32(bN)>>(uint(bM)%32))+bM
F=bK
ap=0
ad:G=int32(*_u16(a,uint32(F)))
if ap<base.I32_extend8_s(bL){goto ae
}
bP=G-int32(uint32(G)>>(uint(bO)%32))
af: *_u16(a,uint32(F))=uint16(bP)
bQ=ap+1
if 1!=bQ{F=F+2
ap=bQ
goto ad
}
d4=int32(*_u16(a,uint32(E)+uint32(_consts[105])))
d5=d4+base.B2i32(uint32(bN)<32)
*_u16(a,uint32(E)+uint32(_consts[105]))=uint16(d5)
goto s
ae:bP=G+(32768-G)>>(uint(bO)%32)
goto af
t:bT=int32(*_u16(a,uint32(H)+uint32(_consts[106])))
bU=int32(uint32(bT)>>4)+5
I=bR
aq=0
ag:J=int32(*_u16(a,uint32(I)))
if aq<base.I32_extend8_s(bS){goto ah
}
bV=J-int32(uint32(J)>>(uint(bU)%32))
ai: *_u16(a,uint32(I))=uint16(bV)
bW=aq+1
if 6!=bW{I=I+2
aq=bW
goto ag
}
d8=int32(*_u16(a,uint32(H)+uint32(_consts[106])))
d9=d8+base.B2i32(uint32(bT)<32)
*_u16(a,uint32(H)+uint32(_consts[106]))=uint16(d9)
goto u
ah:bV=J+(32768-J)>>(uint(bU)%32)
goto ai
aj:i=int32(*_u8(a,uint32(b)+130))
aI=s
d=0
aJ=g+16
ak:if base.B2i32(aI<ck)&base.B2i32(d<i)==0{goto al
}
eo=Fn27037(m,l2+8)
a=m.M
if eo!=0{goto am
}
cA=d
an:aI=aI+1
d=cA
aJ=aJ+2
goto ak
w:ee=int32(*_u8(a,uint32(as+0)+130))
at=as
t=bX
au=ee
goto y
v:ed= *_i32(a,uint32(l1)+4056)
bY=ed
goto x
z:ef=int32(*_u8(a,uint32(t+0)+130))
av=ef
goto A
d:goto aj
F:v=c
az=u
cb=o
ao:P=1
cc=n+v<<(uint(P)%32)
aA=at+82+az<<(uint(P)%32)
Q=cb-P
aB=az+P
ap:if Q+1<=0{goto aq
}
cd=int32(*_u16(a,uint32(aA)))
if 0<v{goto ar
}
as: *_u16(a,uint32(cc))=uint16(cd)
v=v+1
az=aB
cb=Q
goto ao
D:b5=o
goto E
G:if 0<c{goto at
}
au:b6=1
*_u16(a,uint32(n+c<<(uint(b6)%32)))=uint16(N)
aF=c+b6
aG=u
aH=o
goto e
at:eg=int32(*_u16(a,uint32(n+c<<1-2)))
if N==eg{aF=c
aG=u
aH=o
goto e
}
goto au
H:eh=int32(*_u16(a,uint32(n+c<<1-2)))
if O==eh{ay=c
goto J
}
goto I
aq:w=v
cf=K
aC=L
av:R=1
cg=n+w<<(uint(R)%32)
S=cf-R
aD=t+82+aC<<(uint(R)%32)
aE=aC+R
aw:if S+1<=0{ck=w
goto d
}
ch=int32(*_u16(a,uint32(aD)))
if 0<w{goto ax
}
ay: *_u16(a,uint32(cg))=uint16(ch)
w=w+1
cf=S
aC=aE
goto av
ar:ce=1
ei=int32(*_u16(a,uint32(cc-2)))
if ei==cd&65535{aA=aA+2
Q=Q-ce
aB=aB+ce
goto ap
}
goto as
ax:ci=1
ej=int32(*_u16(a,uint32(cg-2)))
if ej==ch&65535{S=S-ci
aD=aD+2
aE=aE+ci
goto aw
}
goto ay
az:cI=i<<1
if cI==0{goto b
}
base.MemoryCopy(m,l,g,cI)
goto b
aA:cB=0
if d==cB{goto h
}
p=d
x=cB
aV=i
aW=l
aB:if aV==0{goto h
}
if d<=x{goto aC
}
cC=int32(*_u16(a,uint32(g+x<<1)))
if p<i{goto aD
}
aE:cF=p
cG=x+1
cH=cC
aF: *_u16(a,uint32(aW))=uint16(cH)
p=cF
x=cG
aV=aV-1
aW=aW+2
goto aB
i:goto aA
al:if i<=d{goto az
}
cl=d<<1
cm=l+cl
aK=ar
aL=0
aG:if 0<aK{goto aH
}
*_u16(a,uint32(cm))=uint16(aL)
if i<=d+1{goto i
}
aM=2
aN=0
aI:if 0<aM{goto aJ
}
cp=1
cq=cp<<(uint(ar)%32)
em=int32(*_u16(a,uint32(cm)))
cr= -1
cs=cq-cp
T=cl+b+84
U=ar+aN-3
aO=d^cr+i
ct=int32(int64(cq)+int64(em^cr))
aK:if aO==0{goto i
}
aP=U
aQ=0
aL:if 0<aP{goto aM
}
cv=int32(*_u16(a,uint32(T-2)))
aR=aQ+cv+1
if aR<cs{goto aN
}
cw=cs
aO:cx=0
if cx<=aR{goto aP
}
aS=cx
aQ: *_u16(a,uint32(T))=uint16(aS)
aT=cv-aS&65535+ct
if 2<=aT{goto aR
}
aU=0
aS:if U<aU{goto aT
}
cy=aU
aU:T=T+2
U=cy
aO=aO-1
ct=aT
goto aK
aH:ek=Fn27066(m,l2)
a=m.M
cn=aK-1
aK=cn
aL=int32(int64(ek<<(uint(cn)%32))|int64(aL))
goto aG
aJ:el=Fn27066(m,l2)
a=m.M
co=aM-1
aM=co
aN=int32(int64(el<<(uint(co)%32))|int64(aN))
goto aI
aM:en=Fn27066(m,l2)
a=m.M
cu=aP-1
aP=cu
aQ=int32(int64(en<<(uint(cu)%32))|int64(aQ))
goto aL
aN:cw=aR
goto aO
aP:aS=cw
goto aQ
aR:aU=32-base.I32_clz(aT-1)
goto aS
aT:cy=U
goto aU
am:cz=1
ep=int32(*_u16(a,uint32(aJ)))
*_u16(a,uint32(g+d<<(uint(cz)%32)))=uint16(ep)
cA=d+cz
goto an
h:goto b
j:cF=p+1
cG=x
cH=cE
goto aF
aC:eq=int32(*_u16(a,uint32(l+p<<1)))
cE=eq
goto j
aD:cD=int32(*_u16(a,uint32(l+p<<1)))
if uint32(cD)<uint32(cC&65535){cE=cD
goto j
}
goto aE
a:m.G0=g+48
return
K:cM=4
cN=int32(*_u16(a,uint32(V)+uint32(_consts[107])))
cO=int32(uint32(cN)>>(uint(cM)%32))+cM
W=cK
aX=0
aV:X=int32(*_u16(a,uint32(W)))
if aX<base.I32_extend8_s(cL){goto aW
}
cP=X-int32(uint32(X)>>(uint(cO)%32))
aX: *_u16(a,uint32(W))=uint16(cP)
cQ=aX+1
if 1!=cQ{W=W+2
aX=cQ
goto aV
}
ew=int32(*_u16(a,uint32(V)+uint32(_consts[107])))
ex=ew+base.B2i32(uint32(cN)<32)
*_u16(a,uint32(V)+uint32(_consts[107]))=uint16(ex)
goto L
aW:cP=X+(32768-X)>>(uint(cO)%32)
goto aX
M:cT=int32(*_u16(a,uint32(Y)+uint32(_consts[108])))
cU=int32(uint32(cT)>>4)+5
Z=cR
aY=0
aY:aa=int32(*_u16(a,uint32(Z)))
if aY<base.I32_extend8_s(cS){goto aZ
}
cV=aa-int32(uint32(aa)>>(uint(cU)%32))
a0: *_u16(a,uint32(Z))=uint16(cV)
cW=aY+1
if 6!=cW{Z=Z+2
aY=cW
goto aY
}
eA=int32(*_u16(a,uint32(Y)+uint32(_consts[108])))
eB=eA+base.B2i32(uint32(cT)<32)
*_u16(a,uint32(Y)+uint32(_consts[108]))=uint16(eB)
goto N
aZ:cV=aa+(32768-aa)>>(uint(cU)%32)
goto a0
a1:bf=cJ
f=0
bg=k
a2:if base.B2i32(bf<dl)&base.B2i32(f<h)==0{goto a3
}
eP=Fn27037(m,l2+8)
a=m.M
if eP!=0{goto a4
}
dA=f
a5:bf=bf+1
f=dA
bg=bg+2
goto a2
P:eF=int32(*_u8(a,uint32(aZ+1)+130))
a0=aZ
y=cY
a1=eF
goto R
O:eE= *_i32(a,uint32(l1)+4056)
cZ=eE
goto Q
S:eG=int32(*_u8(a,uint32(y+1)+130))
a2=eG
goto T
f:goto a1
Y:A=e
a6=z
dc=q
a6:ag=1
dd=k+A<<(uint(ag)%32)
a7=a0+82+a6<<(uint(ag)%32)
ah=dc-ag
a8=a6+ag
a7:if ah+1<=0{goto a8
}
de=int32(*_u16(a,uint32(a7)))
if 0<A{goto a9
}
ba: *_u16(a,uint32(dd))=uint16(de)
A=A+1
a6=a8
dc=ah
goto a6
W:c6=q
goto X
Z:if 0<e{goto bb
}
bc:c7=1
*_u16(a,uint32(k+e<<(uint(c7)%32)))=uint16(ae)
bc=e+c7
bd=z
be=q
goto g
bb:eH=int32(*_u16(a,uint32(k+e<<1-2)))
if ae==eH{bc=e
bd=z
be=q
goto g
}
goto bc
aa:eI=int32(*_u16(a,uint32(k+e<<1-2)))
if af==eI{a5=e
goto ac
}
goto ab
a8:B=A
dg=ac
a9=ad
bd:ai=1
dh=k+B<<(uint(ai)%32)
aj=dg-ai
ba=y+82+a9<<(uint(ai)%32)
bb=a9+ai
be:if aj+1<=0{dl=B
goto f
}
di=int32(*_u16(a,uint32(ba)))
if 0<B{goto bf
}
bg: *_u16(a,uint32(dh))=uint16(di)
B=B+1
dg=aj
a9=bb
goto bd
a9:df=1
eJ=int32(*_u16(a,uint32(dd-2)))
if eJ==de&65535{a7=a7+2
ah=ah-df
a8=a8+df
goto a7
}
goto ba
bf:dj=1
eK=int32(*_u16(a,uint32(dh-2)))
if eK==di&65535{aj=aj-dj
ba=ba+2
bb=bb+dj
goto be
}
goto bg
c:eS=Fn27037(m,l2+8)
a=m.M
if eS==0{goto bh
}
bz=2
bA=0
bi:if 0<bz{goto bj
}
bB=j
bC=0
bk:if 0<bB{goto bl
}
*_u16(a,uint32(b)+114)=uint16(bC)
bD=1
bE=bD<<(uint(j)%32)
if uint32(h)<=uint32(bD){goto bm
}
dM=h
bn:am=b+116
bF=dM-1
bo:if bF==0{goto a
}
bG=bA+j-4
D=0
bp:if 0<bG{goto bq
}
if D!=0{goto br
}
dP=0
bs:eY=int32(*_u16(a,uint32(am-2)))
dQ=dP+eY
dR=dQ>>31&bE+dQ
if bE<=dR{goto bt
}
dS=0
bu:eZ=dR-dS
*_u16(a,uint32(am))=uint16(eZ)
am=am+2
bF=bF-1
goto bo
bv:dI=h<<1
if dI==0{goto c
}
base.MemoryCopy(m,b+98,g,dI)
goto c
bw:bs=b+98
dB=0
if f==dB{goto k
}
r=f
C=dB
bt=h
bu=bs
bx:if bt==0{goto k
}
if f<=C{goto by
}
dC=int32(*_u16(a,uint32(g+C<<1)))
if r<h{goto bz
}
bA:dF=r
dG=C+1
dH=dC
bB: *_u16(a,uint32(bu))=uint16(dH)
r=dF
C=dG
bt=bt-1
bu=bu+2
goto bx
l:goto bw
a3:if h<=f{goto bv
}
dm=f<<1
dn=l+dm+16
bh=j
bi=0
bC:if 0<bh{goto bD
}
*_u16(a,uint32(dn))=uint16(bi)
if h+8<=f+9{goto l
}
bj=2
bk=0
bE:if 0<bj{goto bF
}
dq=1
dr=dq<<(uint(j)%32)
eN=int32(*_u16(a,uint32(dn)))
ds=dr-dq
ak=dm+b+100
al=bk+j-3
bl=f^ -1+h
dt=dr-eN
bG:if bl==0{goto l
}
bm=al
bn=0
bH:if 0<bm{goto bI
}
dv=int32(*_u16(a,uint32(ak-2)))
bo=bn+dv
if bo<ds{goto bJ
}
dw=ds
bK:dx=0
if dx<=bo{goto bL
}
bp=dx
bM: *_u16(a,uint32(ak))=uint16(bp)
bq=dv-bp&65535+dt
if 2<=bq{goto bN
}
br=0
bO:if al<br{goto bP
}
dy=br
bQ:ak=ak+2
al=dy
bl=bl-1
dt=bq
goto bG
bD:eL=Fn27066(m,l2)
a=m.M
do=bh-1
bh=do
bi=int32(int64(eL<<(uint(do)%32))|int64(bi))
goto bC
bF:eM=Fn27066(m,l2)
a=m.M
dp=bj-1
bj=dp
bk=int32(int64(eM<<(uint(dp)%32))|int64(bk))
goto bE
bI:eO=Fn27066(m,l2)
a=m.M
du=bm-1
bm=du
bn=int32(int64(eO<<(uint(du)%32))|int64(bn))
goto bH
bJ:dw=bo
goto bK
bL:bp=dw
goto bM
bN:br=32-base.I32_clz(bq-1)
goto bO
bP:dy=al
goto bQ
a4:dz=1
eQ=int32(*_u16(a,uint32(bg)))
*_u16(a,uint32(g+f<<(uint(dz)%32)))=uint16(eQ)
dA=f+dz
goto a5
k:goto c
m:dF=r+1
dG=C
dH=dE
goto bB
by:eR=int32(*_u16(a,uint32(bs+r<<1)))
dE=eR
goto m
bz:dD=int32(*_u16(a,uint32(bs+r<<1)))
if uint32(dD)<uint32(dC&65535){dE=dD
goto m
}
goto bA
bh:bv=b+114
bw=h
bR:if bw==0{goto a
}
bx=j
by=0
bS:if!(0<bx){*_u16(a,uint32(bv))=uint16(by)
bv=bv+2
bw=bw-1
goto bR
}
eT=Fn27066(m,l2)
a=m.M
dJ=bx-1
bx=dJ
by=int32(int64(eT<<(uint(dJ)%32))|int64(by))
goto bS
bj:eU=Fn27066(m,l2)
a=m.M
dK=bz-1
bz=dK
bA=int32(int64(eU<<(uint(dK)%32))|int64(bA))
goto bi
bl:eV=Fn27066(m,l2)
a=m.M
dL=bB-1
bB=dL
bC=int32(int64(eV<<(uint(dL)%32))|int64(bC))
goto bk
bm:dM=bD
goto bn
bq:eW=Fn27066(m,l2)
a=m.M
dN=bG-1
bG=dN
D=int32(int64(eW<<(uint(dN)%32))|int64(D))
goto bp
br:eX=Fn27037(m,l2+8)
a=m.M
if eX!=0{goto bT
}
dO=D
bU:dP=dO
goto bs
bT:dO=0-D
goto bU
bt:dS=bE
goto bu
}
func Fn29141(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,by,bz,bA,b,an,ao,ap,aq,ar,as,at,au,av,bB,l int32
var aw,E,bC,bD,bE,F,ax,ay,d,g,G,H,I,x,az,aA int32
var J,aB,aC,bF,bG,y,z,bH,n,bI,bJ,bK,aD,aE,bL,K int32
var L,bM,bN,bO,aF,bP,bQ,bR,bS,aG,bT,bU,bV,bW,o,bX int32
var bY,bZ,b0,b1,b2,b3,b4,aH,b5,b6,j,b7,b8,b9,aI,ca int32
var cb,aJ,cc,aK,p,aL,q,aM,aN,A,aO,aP,r,aQ,aR,N int32
var O,P,h,s,f,t,Q,R,aS,cd,k,aT,aU,aV,ce,cf int32
var S,cg,T,aW,aX,aY,aZ,U,V,W,a0,ch,ci,cj,ck,c int32
var a1,cl,a2,e,a3,X,cm,Y,cn,co,cp,cq,cr,cs,a4,Z int32
var u,ct,cu,a5,cv,cw,cx,cy,cz,cA,v,a6,B,w,aa,ab int32
var C,cB,D,ac,cC,a7,a8,a9,ad,ba,bb,ae,bc,bd,af,be int32
var bf,ag,bg,bh,ah,bi,bj,ai,bk,bl,aj,bm,bn,bo,cD,cE int32
var bp,cF,bq,cG,cH,cI,cJ,cK,cL,cM,br,bs,cN,cO,bt,bu int32
var ak,bv,bw,cP,al,cQ,bx,cR,am int32
var cS,cT,cU,cV int64
_,_=cg,cj
i=0
by=m.G0
bz=m.G4
if by-bz<65536{goto h
}
bA=m.G0
b=bA-32
m.G0=b
an=l0+224
ao=i
ap= -1
aq=i
ar=i
as=i
at=i
au=i
i:if ap!=1{goto j
}
ay=ao
d=aq
g=ar
G=as
H=at
I=au
k:if ay!=0{goto l
}
*_i32(a,uint32(l0)+220)=1
bQ= *_i32(a,uint32(b)+28)
bR= *_i32(a,uint32(bQ)+uint32(_consts[103]))
bS= *_i32(a,uint32(bR)+36)
aG= *_i32(a,uint32(d+G<<2)+uint32(_consts[109]))
*_i32(a,uint32(b)+20)=aG
bT= *_i32(a,uint32(d)+uint32(_consts[110]))
if bT!=0{goto m
}
b1= *_i32(a,uint32(g))
*_i32(a,uint32(b1)+uint32(_consts[111]))=0
c:b2= *_i32(a,uint32(g))
b3= *_i32(a,uint32(b)+28)
b4= *_i32(a,uint32(b3)+uint32(_consts[112]))
*_i32(a,uint32(b2)+uint32(_consts[113]))=b4
*_i32(a,uint32(b)+16)=0
aH=aG
n: *_i32(a,uint32(b)+12)= -1
b5=int32(*_u8(a,uint32(d)+uint32(_consts[114])))
if b5!=0{goto o
}
b6= *_i32(a,uint32(d)+uint32(_consts[115]))
j=b6+aH*23792
b7= *_i32(a,uint32(b)+28)
b8= *_i32(a,uint32(b7)+uint32(_consts[103]))
b9= *_i32(a,uint32(b8)+32)
aI= *_i32(a,uint32(j)+uint32(_consts[116]))
ca= *_i32(a,uint32(j)+4)
if aI<ca{goto p
}
aK=0
q:if aK==0{goto r
}
s:c= *_i32(a,uint32(g))
*_i64(a,uint32(c)+uint32(_consts[117]))=0
a1= *_i32(a,uint32(c)+uint32(_consts[118]))
*_i32(a,uint32(c)+uint32(_consts[113]))=a1
cl= *_i32(a,uint32(d)+uint32(_consts[115]))
a2= *_i32(a,uint32(b)+20)
e=cl+a2*23792
a3=e+32
*_i32(a,uint32(c)+uint32(_consts[119]))=a3
X= *_i32(a,uint32(b)+12)
cm= *_i32(a,uint32(e)+20)
Y= *_i32(a,uint32(e)+16)
cn=int32(*_u8(a,uint32(e)+uint32(_consts[120])))
if cn!=0{goto t
}
u:base.MemoryCopy(m,a1,a3,int32(21244))
v:cq= *_i32(a,uint32(b)+28)
cr= *_i32(a,uint32(cq)+uint32(_consts[103]))
cs=int32(*_u8(a,uint32(cr)+77))
if cs!=0{goto w
}
a4=12
x:Z= *_i32(a,uint32(b)+28)
u=0
y:if u!=a4{goto z
}
a5=Y<<2
cv= *_i32(a,uint32(Z)+uint32(_consts[121]))
cw= *_i32(a,uint32(a5+cv))
*_i32(a,uint32(c)+uint32(_consts[122]))=cw
cx= *_i32(a,uint32(Z)+uint32(_consts[123]))
cy= *_i32(a,uint32(cx+a5))
*_i32(a,uint32(c)+uint32(_consts[124]))=cy
cz= *_i32(a,uint32(b)+28)
cA= *_i32(a,uint32(cz)+uint32(_consts[103]))
v=0
base.MemoryFill(m,c+7100,v,int32(4096))
*_i32(a,uint32(c)+uint32(_consts[125]))=v
*_i32(a,uint32(c)+uint32(_consts[126]))=v
*_u8(a,uint32(c)+uint32(_consts[127]))=uint8(v)
*_u16(a,uint32(c)+uint32(_consts[128]))=uint16(v)
cS= *_i64(a,uint32(cA)+96)
*_i64(a,uint32(c)+uint32(_consts[129]))=cS
a6= *_i32(a,uint32(c)+uint32(_consts[130]))
if a6!=0{goto A
}
B:Fn27564(m,d,c,Y,cm,X)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE= *_i32(a,uint32(e)+uint32(_consts[131]))
bp=1
*_i32(a,uint32(e)+uint32(_consts[131]))=cE-bp
cT= *_i64(a,uint32(e)+uint32(_consts[132]))
cU= *_i64(a,uint32(c)+uint32(_consts[117]))
*_i64(a,uint32(e)+uint32(_consts[132]))=cT+cU
cF= *_i32(a,uint32(d)+uint32(_consts[133]))
bq=cF+X>>(uint(bS)%32)<<2
cG= *_i32(a,uint32(bq))
*_i32(a,uint32(bq))=cG+bp
aH=a2
goto n
h:base.Wasm_trap_unreachable()
for{}
b:m.G0=b+32
return am
d:am=1
goto b
C:bx=0
*_i32(a,uint32(l0)+220)=bx
cR= *_i32(a,uint32(g))
*_i32(a,uint32(cR)+uint32(_consts[111]))=bx
goto d
D: *_i32(a,uint32(l0)+220)=0
goto d
j:av= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(av)+uint32(_consts[134]))=l0+12
bB= *_i32(a,uint32(l0)+400)
l= *_i32(a,uint32(l0))
aw=l+243744
*_i32(a,uint32(b)+28)=aw
E=0
bC= *_i32(a,uint32(l)+uint32(_consts[135]))
if bC==E{F=E
goto e
}
bD= *_i32(a,uint32(l)+uint32(_consts[136]))
if bD!=0{F=1
goto e
}
bE= *_i32(a,uint32(l)+uint32(_consts[137]))
F=base.B2i32(bE!=0)
e: *_u8(a,uint32(b)+27)=uint8(F)
ax=b+8
if ax!=0{*_i32(a,uint32(an)+4)=1
*_i32(a,uint32(an))=ax
ay=E
d=l
g=l0+4
G=bB
H=aw
I=av+7076
goto k
}
base.Wasm_trap_unreachable()
for{}
o:goto D
a:cO=int32(m.ExcTag)
cV=int64(m.ExcVals[0])
m.ExcPending=0
if cO==0{goto E
}
m.ExcPending=1
F:return 0
l:x=0
*_i32(a,uint32(l0)+220)=x
az= *_i32(a,uint32(d)+uint32(_consts[138]))
if x<az{goto G
}
aA=x
H:J= *_i32(a,uint32(d)+uint32(_consts[139]))
aB=0
if aB<J{goto I
}
aC=aB
J:bF= *_i32(a,uint32(d)+uint32(_consts[140]))
bG= *_i32(a,uint32(bF)+32)
y=x
K:if y!=aA{goto L
}
aF=0
bP=int32(*_u8(a,uint32(b)+27))
if bP!=1{am=aF
goto b
}
am=aF
goto b
G:aA=az
goto H
I:aC=J
goto J
L:z=0
M:if z==aC{goto N
}
bH= *_i32(a,uint32(d)+uint32(_consts[115]))
n=bH+y*J*23792+z*23792
bI= *_i32(a,uint32(n)+12)
bJ= *_i32(a,uint32(n)+8)
bK= *_i32(a,uint32(H)+uint32(_consts[103]))
aD= *_i32(a,uint32(bK)+36)
aE=int32(int64(bI+(bJ^-1))+int64(int32(1)<<(uint(aD)%32)))>>(uint(aD)%32)
bL= *_i32(a,uint32(n))
K=bL
L=0
O:bM= *_i32(a,uint32(n)+4)
if bM<=K{goto P
}
bN= *_i32(a,uint32(d)+uint32(_consts[141]))
m.T0[bN].(func(*base.Module,int32,int32,int32,int32))(m,n+23760,L,aE-1,aE)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
K=K+bG
L=L+1
goto O
N:y=y+1
goto K
P:z=z+1
goto M
m:bU= *_i32(a,uint32(b)+28)
bV= *_i32(a,uint32(bU)+uint32(_consts[103]))
bW=int32(*_u8(a,uint32(bV)+28))
o=Fn26113(m,1,124)
a=m.M
if o!=0{goto Q
}
R:bY= *_i32(a,uint32(g))
*_i32(a,uint32(bY)+uint32(_consts[111]))=o
if o!=0{goto c
}
bZ= *_i32(a,uint32(I))
Fn26098(m,bZ,2,9306008,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto c
Q: *_u8(a,uint32(o)+1)=uint8(bW)
bX=0
*_u8(a,uint32(o))=uint8(bX)
goto R
S:cH=int32(*_u8(a,uint32(b)+27))
if cH!=1{}
cI= *_i32(a,uint32(g))
cJ= *_i32(a,uint32(cI)+uint32(_consts[111]))
cK= *_i32(a,uint32(b)+28)
cL= *_i32(a,uint32(cK)+uint32(_consts[103]))
cM=int32(*_u8(a,uint32(cL)+77))
if cM!=0{goto T
}
br=3
U:bs=0
cN=int32(*_u8(a,uint32(d)+uint32(_consts[142])))
Fn27549(m,cJ,br,bs,bs,cN)
a=m.M
goto C
p: *_i32(a,uint32(b+12))=aI
cb= *_i32(a,uint32(j)+uint32(_consts[131]))
aJ=1
*_i32(a,uint32(j)+uint32(_consts[131]))=cb+aJ
cc= *_i32(a,uint32(j)+uint32(_consts[116]))
*_i32(a,uint32(j)+uint32(_consts[116]))=cc+b9
aK=aJ
goto q
r:p= *_i32(a,uint32(b)+28)
aL= *_i32(a,uint32(d)+uint32(_consts[115]))
q=0
aM= *_i32(a,uint32(p)+uint32(_consts[143]))
if q<aM{goto V
}
aN=q
W:A= *_i32(a,uint32(p)+uint32(_consts[144]))
aO=0
if aO<A{goto X
}
aP=aO
Y:r= -1
aQ=2147483647
aR=q
N=aL
O=q
P=q
Z:if P!=aN{goto aa
}
if r!= -1{goto ab
}
*_i32(a,uint32(b+16))=1
ac:ck= *_i32(a,uint32(b)+16)
if ck!=0{goto S
}
goto s
V:aN=aM
goto W
X:aP=A
goto Y
aa:h=N
s=r
f=aQ
t=aR
Q=aP
R=O
ad:if Q==0{goto ae
}
aS=Fn26150(m,p,h)
a=m.M
cd=Fn26151(m,p,h)
a=m.M
k= *_i32(a,uint32(h)+uint32(_consts[131]))
aT=1
aU=(cd+aT)>>(uint(aT)%32)
if aU<aS{goto af
}
aV=aS
ag:if aV<=k{U=s
V=f
W=t
goto f
}
ce= *_i32(a,uint32(h+4))
cf= *_i32(a,uint32(h)+uint32(_consts[116]))
S=ce-cf
if S<=0{U=s
V=f
W=t
goto f
}
cg=base.B2i32(k<f)
if k<f{goto ah
}
T=t
ai:aW=base.B2i32(T<S)&base.B2i32(k<=f)
if aW!=0{goto aj
}
aX=s
ak:if aW!=0{goto al
}
aY=T
am:if k<f{goto an
}
aZ=f
ao:U=aX
V=aZ
W=aY
f:a0=1
h=h+23792
s=U
f=V
t=W
Q=Q-a0
R=R+a0
goto ad
ae:r=s
aQ=f
aR=t
N=N+A*23792
O=A+O
P=P+1
goto Z
af:aV=aU
goto ag
ah:T=0
goto ai
aj:aX=R
goto ak
al:aY=S
goto am
an:aZ=k
goto ao
ab: *_i32(a,uint32(b+20))=r
ch= *_i32(a,uint32(p)+uint32(_consts[103]))
ci= *_i32(a,uint32(ch)+32)
cj=Fn29143(m,aL+r*23792,b+12,ci)
a=m.M
goto ac
t:co= *_i32(a,uint32(e)+uint32(_consts[145]))
*_i32(a,uint32(c)+uint32(_consts[146]))=co
cp= *_i32(a,uint32(e))
if X!=cp{goto v
}
goto u
w:a4=4
goto x
z:ct= *_i32(a,uint32(u+(Z+15912)))
cu= *_i32(a,uint32(ct+Y<<2))
*_i32(a,uint32(u+c)+uint32(_consts[147]))=cu
u=u+4
goto y
A:B=a6+16968
w=0
aa=B
ap:if w==256{goto aq
}
a8=1
a9=int32(uint32(w)>>(uint(a8)%32))
if w&a8!=0{goto ar
}
ad=a9
as:ba=1
bb=int32(uint32(ad)>>(uint(ba)%32))
if ad&ba!=0{goto at
}
ae=bb
au:bc=1
bd=int32(uint32(ae)>>(uint(bc)%32))
if ae&bc!=0{goto av
}
af=bd
aw:be=1
bf=int32(uint32(af)>>(uint(be)%32))
if af&be!=0{goto ax
}
ag=bf
ay:bg=1
bh=int32(uint32(ag)>>(uint(bg)%32))
if ag&bg!=0{goto az
}
ah=bh
aA:bi=1
bj=int32(uint32(ah)>>(uint(bi)%32))
if ah&bi!=0{goto aB
}
ai=bj
aC:bk=1
bl=int32(uint32(ai)>>(uint(bk)%32))
if ai&bk!=0{goto aD
}
aj=bl
aE:bm=1
bn=int32(uint32(aj)>>(uint(bm)%32))
if aj&bm!=0{goto aF
}
bo=bn
aG: *_i32(a,uint32(aa))=bo
w=w+1
aa=aa+4
goto ap
aq:ab=B
C=0
aH:if C==256{goto B
}
cB= *_i32(a,uint32(B+C<<2))
D=1024
ac=cB
aI:if D!=8192{cC= *_i32(a,uint32(B+ac&255<<2))
a7=cC^int32(uint32(ac)>>8)
*_i32(a,uint32(ab+D))=a7
D=D+1024
ac=a7
goto aI
}
ab=ab+4
C=C+1
goto aH
ar:ad=a9^ -2097792136
goto as
at:ae=bb^ -2097792136
goto au
av:af=bd^ -2097792136
goto aw
ax:ag=bf^ -2097792136
goto ay
az:ah=bh^ -2097792136
goto aA
aB:ai=bj^ -2097792136
goto aC
aD:aj=bl^ -2097792136
goto aE
aF:bo=bn^ -2097792136
goto aG
T:br=1
goto U
E:bt=int32(cV)
m.G0=b
bu= *_i32(a,uint32(bt+4))
ak= *_i32(a,uint32(bt))
bv=b+8
bw= *_i32(a,uint32(ak)+4)
if bw==0{goto g
}
if bv==0{goto g
}
cP= *_i32(a,uint32(ak))
if cP==bv{goto aJ
}
al=0
aK:if al!=0{ao=bu
ap=al
aq=d
ar=g
as=G
at=H
au=I
goto i
}
Fn14365(m,ak,bu)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto F
}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
aJ:al=bw
goto aK
}
func Fn30042(m*base.Module,l0 int32){a:=m.M
var aa,ab,d,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,g,k,c,i,l,h,n,L,ar,as,o,N,O,P int32
var at,au,av,j,Q,R,aw,p,q,r,s,ax,S,ay,t,u int32
var T,U,V,az,W,X,Y,b,v,w,x,y,z,A,B,C int32
var D,E,F,G,H,I,J,K,e,f,Z int32
aa= *_i32(a,uint32(l0)+uint32(_consts[148]))
if aa!=0{ab=int32(*(*uint8)(unsafe.Add(a,_consts[149])))
d=408
ac=int32(*(*uint8)(unsafe.Add(a,_consts[150])))
ad=int32(*(*uint8)(unsafe.Add(a,_consts[151])))
ae=int32(*(*uint8)(unsafe.Add(a,_consts[152])))
af=int32(*(*uint8)(unsafe.Add(a,_consts[153])))
ag=int32(*(*uint8)(unsafe.Add(a,_consts[154])))
ah=int32(*(*uint8)(unsafe.Add(a,_consts[155])))
ai=int32(*(*uint8)(unsafe.Add(a,_consts[156])))
aj=int32(*(*uint8)(unsafe.Add(a,_consts[157])))
ak=int32(*(*uint8)(unsafe.Add(a,_consts[158])))
al=int32(*(*uint8)(unsafe.Add(a,_consts[159])))
am=int32(*(*uint8)(unsafe.Add(a,_consts[160])))
an=int32(*(*uint8)(unsafe.Add(a,_consts[161])))
ao=int32(*(*uint8)(unsafe.Add(a,_consts[162])))
ap=int32(*(*uint8)(unsafe.Add(a,_consts[163])))
aq=int32(*(*uint8)(unsafe.Add(a,_consts[164])))
g=0
k=l0+6
for{c=l0+5284+g*3264
i=0
l=k
for{h=0
n=l
for{L=l0+4+g*264+i*33+h*11
if h!=0{ar=int32(*_u8(a,uint32(L)))
as=int32(*_u16(a,uint32((ar^255)<<1)+uint32(_consts[165])))
o=as
}else{o=0
}
N=c+i*408+h*136
O=int32(*_u8(a,uint32(L)+1))
P=1
at=int32(*_u16(a,uint32(O<<(uint(P)%32))+uint32(_consts[165])))
au=at+o
*_u16(a,uint32(N))=uint16(au)
av=int32(*_u16(a,uint32((O^255)<<(uint(P)%32))+uint32(_consts[165])))
j=1
for{Q=j<<2
R=int32(*_u16(a,uint32(Q)+uint32(_consts[166])))
if R==0{U=0
}else{aw=int32(*_u16(a,uint32(Q)+uint32(_consts[167])))
p=R
q=aw
r=0
s=n
for{if p&1!=0{ax=int32(*_u8(a,uint32(s)))
S=1
ay=int32(*_u16(a,uint32((ax^(0-q&S)&255)<<(uint(S)%32))+uint32(_consts[165])))
t=r+ay
}else{t=r
}
u=1
T=int32(uint32(p)>>(uint(u)%32))
if T!=0{p=T
q=int32(uint32(q)>>(uint(u)%32))
r=t
s=s+u
continue
}
break
break
}
U=t
}
V=1
az=U+(o+av)
*_u16(a,uint32(N+j<<(uint(V)%32)))=uint16(az)
W=j+V
if W!=68{j=W
continue
}
break
break
}
X=h+1
if X!=3{h=X
n=n+11
continue
}
break
break
}
Y=i+1
if Y!=8{i=Y
l=l+33
continue
}
break
break
}
b=l0+18340+g*192
v=c+ab*d
*_i32(a,uint32(b)+180)=v
w=c+ac*d
*_i32(a,uint32(b)+168)=w
x=c+ad*d
*_i32(a,uint32(b)+156)=x
y=c+ae*d
*_i32(a,uint32(b)+144)=y
z=c+af*d
*_i32(a,uint32(b)+132)=z
A=c+ag*d
*_i32(a,uint32(b)+120)=A
B=c+ah*d
*_i32(a,uint32(b)+108)=B
C=c+ai*d
*_i32(a,uint32(b)+96)=C
D=c+aj*d
*_i32(a,uint32(b)+84)=D
E=c+ak*d
*_i32(a,uint32(b)+72)=E
F=c+al*d
*_i32(a,uint32(b)+60)=F
G=c+am*d
*_i32(a,uint32(b)+48)=G
H=c+an*d
*_i32(a,uint32(b)+36)=H
I=c+ao*d
*_i32(a,uint32(b)+24)=I
J=c+ap*d
*_i32(a,uint32(b)+12)=J
K=c+aq*d
*_i32(a,uint32(b))=K
e=272
*_i32(a,uint32(b)+188)=v+e
f=136
*_i32(a,uint32(b)+184)=v+f
*_i32(a,uint32(b)+176)=w+e
*_i32(a,uint32(b)+172)=w+f
*_i32(a,uint32(b)+164)=x+e
*_i32(a,uint32(b)+160)=x+f
*_i32(a,uint32(b)+152)=y+e
*_i32(a,uint32(b)+148)=y+f
*_i32(a,uint32(b)+140)=z+e
*_i32(a,uint32(b)+136)=z+f
*_i32(a,uint32(b)+128)=A+e
*_i32(a,uint32(b)+124)=A+f
*_i32(a,uint32(b)+116)=B+e
*_i32(a,uint32(b)+112)=B+f
*_i32(a,uint32(b)+104)=C+e
*_i32(a,uint32(b)+100)=C+f
*_i32(a,uint32(b)+92)=D+e
*_i32(a,uint32(b)+88)=D+f
*_i32(a,uint32(b)+80)=E+e
*_i32(a,uint32(b)+76)=E+f
*_i32(a,uint32(b)+68)=F+e
*_i32(a,uint32(b)+64)=F+f
*_i32(a,uint32(b)+56)=G+e
*_i32(a,uint32(b)+52)=G+f
*_i32(a,uint32(b)+44)=H+e
*_i32(a,uint32(b)+40)=H+f
*_i32(a,uint32(b)+32)=I+e
*_i32(a,uint32(b)+28)=I+f
*_i32(a,uint32(b)+20)=J+e
*_i32(a,uint32(b)+16)=J+f
*_i32(a,uint32(b)+8)=K+e
*_i32(a,uint32(b)+4)=K+f
Z=g+1
if Z!=4{g=Z
k=k+264
continue
}
break
break
}
*_i32(a,uint32(l0)+uint32(_consts[148]))=0
}else{}
return
}
func Fn30143(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var X,c,bk,s,q,Y,f,bl,Z,bm,t,bn,bo,aa,ab,ac int32
var bp,u,ad,bq,ae,br,bs,b,g,h,af,i,ag,ah,ai,aj int32
var ak,v,al,j,am,k,an,ao,ap,aq,ar,w,as,l,at,n int32
var au,av,aw,ax,ay,x,az,o,aA,p,aB,aC,aD,aE,aF,y int32
var aG,bt,bu,aH,bv,r,aI,bw,bx,aJ,aK,z,A,aL,aM,by int32
var bz,aN,aO,B,C,D,aP,aQ,bA,bB,aR,aS,E,F,G,aT int32
var aU,bC,bD,aV,aW,H,I,aX,aY,aZ,a0,bE,J,a1,a2,bF int32
var a3,bG int32
var bH,d,e,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU int64
var bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4 int64
var b5,K,a4,a5,a6,L,N,a7,b6,O,a8,a9,ba,P,Q,bb float64
var b7,R,bc,bd,be,S,T,bf,b8,U,bg,bh,bi,V,W,bj float64
X=0
c= *_i32(a,uint32(l0)+24)
if l1==X{goto a
}
bk= *_i32(a,uint32(c)+52)
if 0<bk{goto c
}
ae=l1
d:br= *_i32(a,uint32(c)+4)
bs= *_i32(a,uint32(br)+88)
if bs!=0{goto e
}
f:b= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+280)
if g!=0{goto g
}
bt= *_i32(a,uint32(b))
bu= *_i32(a,uint32(bt)+32)
if bu<=0{goto h
}
aH= *_i32(a,uint32(b)+1092)
bv= *_i32(a,uint32(b)+16)
r=bv<<6+25634320
aI=63
bw= *_i32(a,uint32(b)+1096)
bx=int32(*_u16(a,uint32(b)+634))
aJ=bw*bx>>3
if aI<=aJ{goto i
}
aK=aJ
j:z=int32(*_u8(a,uint32(r+aK)))
if aH<z{goto k
}
A=aH
l:aL= *_i32(a,uint32(b)+1836)
aM=63
by= *_i32(a,uint32(b)+1840)
bz=int32(*_u16(a,uint32(b)+1378))
aN=by*bz>>3
if aM<=aN{goto m
}
aO=aN
n:B=int32(*_u8(a,uint32(r+aO)))
if aL<B{goto o
}
C=aL
p:if uint32(C)<uint32(A){goto q
}
D=C
r:aP= *_i32(a,uint32(b)+2580)
aQ=63
bA= *_i32(a,uint32(b)+2584)
bB=int32(*_u16(a,uint32(b)+2122))
aR=bA*bB>>3
if aQ<=aR{goto s
}
aS=aR
t:E=int32(*_u8(a,uint32(r+aS)))
if aP<E{goto u
}
F=aP
v:if uint32(F)<uint32(D){goto w
}
G=F
x:aT= *_i32(a,uint32(b)+3324)
aU=63
bC= *_i32(a,uint32(b)+3328)
bD=int32(*_u16(a,uint32(b)+2866))
aV=bC*bD>>3
if aU<=aV{goto y
}
aW=aV
z:H=int32(*_u8(a,uint32(r+aW)))
if aT<H{goto A
}
I=aT
B:if uint32(I)<uint32(G){goto C
}
aX=I
D:aY=aX
aZ=12
E: *_i32(a,uint32(aZ+b))=aY
h:return ae
a:a0=0
Fn30164(m,c+56)
a=m.M
bE= *_i32(a,uint32(c)+52)
if a0<bE{goto F
}
G:a3= *_i32(a,uint32(c)+4)
bG= *_i32(a,uint32(a3)+92)
if bG==0{goto H
}
I:return 0
c:s=l1&1
q=c+116
Y=X
J:f=q-28
bl= *_i32(a,uint32(f)+12)
Z=int32(1)<<(uint(8-bl)%32)
K:bm= *_i32(a,uint32(f))
t=bm>>1
*_i32(a,uint32(f))=t
if 126<t{goto b
}
bn=int32(*_u8(a,uint32(t)+uint32(_consts[168])))
*_i32(a,uint32(f))=bn
bo= *_i32(a,uint32(f)+4)
aa=1
*_i32(a,uint32(f)+4)=bo<<(uint(aa)%32)
ab= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=ab+aa
if ab<0{goto b
}
Fn30157(m,f)
a=m.M
b:ac=int32(uint32(Z)>>1)
if ac!=0{Z=ac
goto K
}
*_i32(a,uint32(f)+12)=0
Fn30157(m,f)
a=m.M
bp= *_i32(a,uint32(q))
if bp!=0{goto L
}
u=s
M:ad=Y+1
bq= *_i32(a,uint32(c)+52)
if ad<bq{s=u
q=q+32
Y=ad
goto J
}
if u==0{goto a
}
ae=s
goto d
L:u=0
goto M
e:bH= *_i64(a,uint32(l0)+168)
d=7
e=3
bI=int64(uint64(bH+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[169]))=uint32(bI)
bJ= *_i64(a,uint32(l0)+192)
bK=int64(uint64(bJ+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[170]))=uint32(bK)
bL= *_i64(a,uint32(l0)+216)
bM=int64(uint64(bL+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[171]))=uint32(bM)
bN= *_i64(a,uint32(l0)+240)
bO=int64(uint64(bN+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[172]))=uint32(bO)
bP= *_i64(a,uint32(l0)+176)
bQ=int64(uint64(bP+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[173]))=uint32(bQ)
bR= *_i64(a,uint32(l0)+200)
bS=int64(uint64(bR+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[174]))=uint32(bS)
bT= *_i64(a,uint32(l0)+224)
bU=int64(uint64(bT+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[175]))=uint32(bU)
bV= *_i64(a,uint32(l0)+248)
bW=int64(uint64(bV+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[176]))=uint32(bW)
bX= *_i64(a,uint32(l0)+184)
bY=int64(uint64(bX+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[177]))=uint32(bY)
bZ= *_i64(a,uint32(l0)+208)
b0=int64(uint64(bZ+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[178]))=uint32(b0)
b1= *_i64(a,uint32(l0)+232)
b2=int64(uint64(b1+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[179]))=uint32(b2)
b3= *_i64(a,uint32(l0)+256)
b4=int64(uint64(b3+d)>>(uint(e)%64))
*_u32(a,uint32(c)+uint32(_consts[180]))=uint32(b4)
goto f
g:b5= *_f64(a,uint32(g))
h=1
af=0
i=g+24
K=base.F64_mul(b5,float64(1.00001))
N:a4= *_f64(a,uint32(i))
a5= *_f64(a,uint32(i-8))
a6= *_f64(a,uint32(i-16))
ag=base.F64_lt(K,a6)
if ag!=0{goto O
}
L=K
P:ah=base.F64_lt(L,a5)
if ah!=0{goto Q
}
N=L
R:ai=base.F64_lt(N,a4)
if ai!=0{goto S
}
a7=N
T:if ag!=0{goto U
}
aj=af
V:if ah!=0{goto W
}
ak=aj
X:if ai!=0{goto Y
}
v=ak
Z:al=h+3
if al!=64{h=al
af=v
i=i+24
K=a7
goto N
}
*_i32(a,uint32(b)+1092)=v
b6= *_f64(a,uint32(g)+512)
j=1
am=0
k=g+536
O=base.F64_mul(b6,float64(1.00001))
aa:a8= *_f64(a,uint32(k))
a9= *_f64(a,uint32(k-8))
ba= *_f64(a,uint32(k-16))
an=base.F64_lt(O,ba)
if an!=0{goto ab
}
P=O
ac:ao=base.F64_lt(P,a9)
if ao!=0{goto ad
}
Q=P
ae:ap=base.F64_lt(Q,a8)
if ap!=0{goto af
}
bb=Q
ag:if an!=0{goto ah
}
aq=am
ai:if ao!=0{goto aj
}
ar=aq
ak:if ap!=0{goto al
}
w=ar
am:as=j+3
if as!=64{j=as
am=w
k=k+24
O=bb
goto aa
}
*_i32(a,uint32(b)+1836)=w
b7= *_f64(a,uint32(g)+1024)
l=1
at=0
n=g+1048
R=base.F64_mul(b7,float64(1.00001))
an:bc= *_f64(a,uint32(n))
bd= *_f64(a,uint32(n-8))
be= *_f64(a,uint32(n-16))
au=base.F64_lt(R,be)
if au!=0{goto ao
}
S=R
ap:av=base.F64_lt(S,bd)
if av!=0{goto aq
}
T=S
ar:aw=base.F64_lt(T,bc)
if aw!=0{goto as
}
bf=T
at:if au!=0{goto au
}
ax=at
av:if av!=0{goto aw
}
ay=ax
ax:if aw!=0{goto ay
}
x=ay
az:az=l+3
if az!=64{l=az
at=x
n=n+24
R=bf
goto an
}
*_i32(a,uint32(b)+2580)=x
b8= *_f64(a,uint32(g)+1536)
o=1
aA=0
p=g+1560
U=base.F64_mul(b8,float64(1.00001))
aA:bg= *_f64(a,uint32(p))
bh= *_f64(a,uint32(p-8))
bi= *_f64(a,uint32(p-16))
aB=base.F64_lt(U,bi)
if aB!=0{goto aB
}
V=U
aC:aC=base.F64_lt(V,bh)
if aC!=0{goto aD
}
W=V
aE:aD=base.F64_lt(W,bg)
if aD!=0{goto aF
}
bj=W
aG:if aB!=0{goto aH
}
aE=aA
aI:if aC!=0{goto aJ
}
aF=aE
aK:if aD!=0{goto aL
}
y=aF
aM:aG=o+3
if aG!=64{o=aG
aA=y
p=p+24
U=bj
goto aA
}
aY=y
aZ=3324
goto E
O:L=a6
goto P
Q:N=a5
goto R
S:a7=a4
goto T
U:aj=h
goto V
W:ak=h+1
goto X
Y:v=h+2
goto Z
ab:P=ba
goto ac
ad:Q=a9
goto ae
af:bb=a8
goto ag
ah:aq=j
goto ai
aj:ar=j+1
goto ak
al:w=j+2
goto am
ao:S=be
goto ap
aq:T=bd
goto ar
as:bf=bc
goto at
au:ax=l
goto av
aw:ay=l+1
goto ax
ay:x=l+2
goto az
aB:V=bi
goto aC
aD:W=bh
goto aE
aF:bj=bg
goto aG
aH:aE=o
goto aI
aJ:aF=o+1
goto aK
aL:y=o+2
goto aM
i:aK=aI
goto j
k: *_i32(a,uint32(b)+1092)=z
A=z
goto l
m:aO=aM
goto n
o: *_i32(a,uint32(b)+1836)=B
C=B
goto p
q:D=A
goto r
s:aS=aQ
goto t
u: *_i32(a,uint32(b)+2580)=E
F=E
goto v
w:G=D
goto x
y:aW=aU
goto z
A: *_i32(a,uint32(b)+3324)=H
I=H
goto B
C:aX=G
goto D
F:J=c+88
a1=a0
aN:Fn30164(m,J)
a=m.M
a2=a1+1
bF= *_i32(a,uint32(c)+52)
if a2<bF{J=J+32
a1=a2
goto aN
}
goto G
H: *_i32(a,uint32(a3)+92)=1
goto I
}
func Fn30632(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aT,n,aU,aV,h,o,b,j,H,aW,w,aX,I,x,J,y int32
var aY,p,aZ,z,K,a0,L,a1,N,a2,a3,q,O,P,a4,a5 int32
var A,Q,a6,a7,r,R,a8,a9,k,S,ba,bb,s,T,B,U int32
var V,c,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,ao,d,i,C,bc,e,D,ap,aq,t,u,ar int32
var l,E,as,at,au,F,av,G,aw,bd,v,be,ax,ay,az,f int32
var g,bf,bg,aA,aB,aC,aD,aE,aF,bh,bi,aG,aH,aI,aJ,aK int32
var aL,bj,bk,aM,aN,bl,bm,aO,aP,bn,bo,aQ,aR,bp,bq,aS int32
aT=m.G0
n=aT-384
m.G0=n
aU= *_i32(a,uint32(l0)+324)
aV= *_i32(a,uint32(l1)+80)
h=l2
o=0
for{b=o+n
j=o+aV
H=192
aW= *_i32(a,uint32(j+H))
w=96
aX=int32(*_i16(a,uint32(h+w)))
I=aW*aX
x=13
J=I<<(uint(x)%32)
y= -64
aY= *_i32(a,uint32(j-y))
p=32
aZ=int32(*_i16(a,uint32(h+p)))
z=aY*aZ
K=J+z*11190
a0=int32(*_i16(a,uint32(h-y)))
L=128
a1= *_i32(a,uint32(j+L))
N=a0*a1*10033
a2=int32(*_i16(a,uint32(h)))
a3= *_i32(a,uint32(j))
q=a2*a3<<(uint(x)%32)|1024
O=N+q
P=K+O
a4= *_i32(a,uint32(j+w))
a5=int32(*_i16(a,uint32(h+48)))
A=a4*a5
Q=A*10703
a6= *_i32(a,uint32(j+p))
a7=int32(*_i16(a,uint32(h+16)))
r=a6*a7
R=224
a8= *_i32(a,uint32(j+R))
a9=int32(*_i16(a,uint32(h+112)))
k=a8*a9
S=160
ba= *_i32(a,uint32(j+S))
bb=int32(*_i16(a,uint32(h+80)))
s=ba*bb
T=s+r
B=(k+T)*7053
U=B+T*2139
V=Q+r*2295+U
c=11
*_i32(a,uint32(b+352))=(P-V)>>(uint(c)%32)
*_i32(a,uint32(b))=(P+V)>>(uint(c)%32)
W=(z-I)<<(uint(x)%32)
X=W+q
Y=r-k
Z=A-s
aa=(Y+Z)*4433
ab=aa+Y*6270
*_i32(a,uint32(b+320))=(X-ab)>>(uint(c)%32)
*_i32(a,uint32(b+p))=(X+ab)>>(uint(c)%32)
ac=A* -4433
ad=(s+k)* -8565
ae=ac+s*-12112+ad+U
af=z*2998-J
ag=q-N
ah=af+ag
*_i32(a,uint32(b-y))=(ae+ah)>>(uint(c)%32)
*_i32(a,uint32(b+288))=(ah-ae)>>(uint(c)%32)
ai=k*12998-Q+B+ad
aj=ag-af
*_i32(a,uint32(b+w))=(ai+aj)>>(uint(c)%32)
*_i32(a,uint32(b+256))=(aj-ai)>>(uint(c)%32)
ak=aa+Z*-15137
al=q-W
*_i32(a,uint32(b+L))=(ak+al)>>(uint(c)%32)
*_i32(a,uint32(b+R))=(al-ak)>>(uint(c)%32)
am=ac+r*-5540+k*-16244+B
an=O-K
*_i32(a,uint32(b+S))=(am+an)>>(uint(c)%32)
*_i32(a,uint32(b+H))=(an-am)>>(uint(c)%32)
ao=o+4
if ao!=p{h=h+2
o=ao
continue
}
break
break
}
d=aU+128
i=n
C=0
for{bc= *_i32(a,uint32(l3+C))
e=bc+l4
D= *_i32(a,uint32(i+12))
ap=D*10703
aq=4
t= *_i32(a,uint32(i+aq))
u= *_i32(a,uint32(i+20))
ar=u+t
l= *_i32(a,uint32(i+28))
E=(ar+l)*7053
as=E+ar*2139
at=ap+t*2295+as
au= *_i32(a,uint32(i+24))
F=13
av=au<<(uint(F)%32)
G= *_i32(a,uint32(i+8))
aw=av+G*11190
bd= *_i32(a,uint32(i))
v=bd<<(uint(F)%32)+131072
be= *_i32(a,uint32(i+16))
ax=be*10033
ay=v+ax
az=aw+ay
f=18
g=1023
bf=int32(*_u8(a,uint32(d+int32(uint32(at+az)>>(uint(f)%32))&g)))
*_u8(a,uint32(e))=uint8(bf)
bg=int32(*_u8(a,uint32(d+int32(uint32(az-at)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+11)=uint8(bg)
aA=t-l
aB=D-u
aC=(aA+aB)*4433
aD=aC+aA*6270
aE=(G-au)<<(uint(F)%32)
aF=aE+v
bh=int32(*_u8(a,uint32(d+int32(uint32(aD+aF)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+1)=uint8(bh)
bi=int32(*_u8(a,uint32(d+int32(uint32(aF-aD)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+10)=uint8(bi)
aG=D* -4433
aH=(u+l)* -8565
aI=aG+u*-12112+aH+as
aJ=G*2998-av
aK=v-ax
aL=aJ+aK
bj=int32(*_u8(a,uint32(d+int32(uint32(aI+aL)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+2)=uint8(bj)
bk=int32(*_u8(a,uint32(d+int32(uint32(aL-aI)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+9)=uint8(bk)
aM=l*12998-ap+E+aH
aN=aK-aJ
bl=int32(*_u8(a,uint32(d+int32(uint32(aM+aN)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+3)=uint8(bl)
bm=int32(*_u8(a,uint32(d+int32(uint32(aN-aM)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+8)=uint8(bm)
aO=aC+aB*-15137
aP=v-aE
bn=int32(*_u8(a,uint32(d+int32(uint32(aO+aP)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+4)=uint8(bn)
bo=int32(*_u8(a,uint32(d+int32(uint32(aP-aO)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+7)=uint8(bo)
aQ=aG+t*-5540+l*-16244+E
aR=ay-aw
bp=int32(*_u8(a,uint32(d+int32(uint32(aQ+aR)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+5)=uint8(bp)
bq=int32(*_u8(a,uint32(d+int32(uint32(aR-aQ)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+6)=uint8(bq)
aS=C+aq
if aS!=48{i=i+32
C=aS
continue
}
break
break
}
m.G0=n+384
return
}
func Fn31628(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bQ,b,c,ad,bR,n,ae,bS,bT,af,s,bU,ag,C,D,ah int32
var ai,bV,aj,ak,bW,bX,d,bY,bZ,al,b0,t,am,an,E,b1 int32
var ao,b2,ap,aq,ar,g,as,b3,b4,at,b5,b6,i,o,au,av int32
var p,aw,ax,ay,az,j,k,aA,F,aB,aC,aD,aE,aF,aG,aH int32
var aI,G,H,aJ,aK,aL,aM,b7,aN,aO,aP,aQ,aR,aS,aT,aU int32
var u,b8,I,J,b9,aV,aW,K,aX,ca,L,v,cb,N,cc,cd int32
var aY,O,l,aZ,a0,a1,q,w,a2,a3,a4,a5,a6,a7,P,a8 int32
var x,a9,ba,bb,bc,bd,be,y,ce,Q,R,cf,bf,bg,cg,r int32
var h,bh,ch,ci,bi,z,cj,bj,S,T,bk,bl,ck,bm,bn,cl int32
var bo,cm,bp,cn,bq,co,cp,cq,br,bs,U,bt,V,W,cr,X int32
var cs,bu,bv,bw,ct,bx,cu,Y,cv,by,bz,cw,cx,Z,bA,cy int32
var e,f,cz,bB,bC int32
var A,bD,cA,cB,cC,cD,cE,cF,cG,cH,aa,bE,bF,cI,cJ,bG int64
var B,ab,bH,bI,cK,bJ,cL,bK,cM,bL,cN,bM,ac,bN,cO,cP int64
var bO,bP,cQ,cR,cS,cT int64
bQ=m.G0
b=bQ-16
m.G0=b
c= *_i32(a,uint32(l1))
ad=Fn31612(m,b,l0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if ad==0{goto o
}
bB=b
bC=ad
p:m.G0=bB+16
return bC
a:return 0
o:n=c-1
ae=0
if ae<n{goto q
}
d:if 134217729<=uint32(c){goto r
}
bX=m.G0
d=bX-16
m.G0=d
if c<0{goto s
}
bY= *_i32(a,uint32(l2))
bZ= *_i32(a,uint32(b))
al=bY+bZ
if al<=510{goto t
}
aX=Fn31610(m,d,al+1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if aX!=0{r=aX
goto c
}
L= *_i32(a,uint32(b))
v= *_i32(a,uint32(l2))
*_i32(a,uint32(d))=L+v+1
if 0<L{goto u
}
v:y= *_i32(a,uint32(d))
if 0<y{goto w
}
if y!=0{goto e
}
x: *_i32(a,uint32(d)+8)=0
e:cQ= *_i64(a,uint32(d)+8)
cR= *_i64(a,uint32(b)+8)
*_i64(a,uint32(d)+8)=cR
cS= *_i64(a,uint32(d))
cT= *_i64(a,uint32(b))
*_i64(a,uint32(d))=cT
*_i64(a,uint32(b))=cS
*_i64(a,uint32(b)+8)=cQ
Fn31597(m,d)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
r=0
c:m.G0=d+16
if r!=0{e=b
f=r
goto b
}
y:h=c+1
bh=0
if bh<h{goto z
}
f:bn=Fn31617(m,l0,h*28,l0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if bn!=0{e=b
f=bn
goto b
}
bo=Fn31637(m,b,l1,b,h)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if bo!=0{e=b
f=bo
goto b
}
bp=Fn31623(m,l0,b,l0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if bp!=0{e=b
f=bp
goto b
}
bq=0
co= *_i32(a,uint32(l0)+8)
if co==1{U= -1
goto g
}
cp= *_i32(a,uint32(l0))
if 1<cp{goto A
}
cq= *_i32(a,uint32(l0)+12)
br= *_i32(a,uint32(cq))
if uint32(bq)<uint32(br){U=1
goto g
}
if uint32(br)<uint32(bq){goto B
}
bs=0
C:U=bs
g:bt=U
D:if bt== -1{goto E
}
h:Y= *_i32(a,uint32(l0)+8)
cv= *_i32(a,uint32(l1)+8)
if Y!=cv{goto F
}
if Y==1{goto G
}
cx=Fn31599(m,l0,l1)
a=m.M
Z=cx
i:if Z== -1{goto H
}
bA=Fn31639(m,l0,l1,l0)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if bA==0{goto h
}
e=b
f=bA
b:Fn31597(m,e)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
bB=e
bC=f
goto p
q:bS= *_i32(a,uint32(b))
if bS<=n{goto I
}
bT= *_i32(a,uint32(b)+12)
af=ae
s=bT
J:bU= *_i32(a,uint32(s+n<<2))
*_i32(a,uint32(s))=bU
ag=s+4
C=af+1
D= *_i32(a,uint32(b))
if C<D-n{af=C
s=ag
goto J
}
ah=D-C
if 0<ah{goto K
}
aj=D
L: *_i32(a,uint32(b))=aj-n
goto d
I:Fn31624(m,b)
a=m.M
goto d
K:ai=ah<<2
if ai!=0{goto M
}
N:bV= *_i32(a,uint32(b))
aj=bV
goto L
M:base.MemoryFill(m,ag,int32(0),ai)
goto N
r:ak=Fn31618(m,b,l2,b)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if ak==0{goto y
}
e=b
f=ak
goto b
s:r= -3
goto c
t:b0=m.G0
t=b0-2048
m.G0=t
if c<0{goto O
}
am= *_i32(a,uint32(l2))
an= *_i32(a,uint32(b))
E=am+an
b1= *_i32(a,uint32(b)+4)
if b1<E{goto P
}
ar=am
g=E
as=an
Q:if g<=c{goto R
}
at=ar-1
b5= *_i32(a,uint32(l2)+12)
b6= *_i32(a,uint32(b)+12)
i=c
A=0
S:if i<at{goto T
}
o=at
U:au=i-o
av=as-au
if o<av{goto V
}
p=av
W:if p<=0{B=A
goto j
}
aw=p&3
ax=2
ay=b6+au<<(uint(ax)%32)
az=b5+o<<(uint(ax)%32)
if 4<=uint32(p){goto X
}
aH=ay
aI=az
bE=A
Y:G=aH
H=aI
aJ=aw
bF=bE
Z:cI=int64(*_u32(a,uint32(H)))
cJ=int64(*_u32(a,uint32(G)))
bG=cI*cJ+bF
aK=4
aL=aJ-1
if aL!=0{G=G+aK
H=H-aK
aJ=aL
bF=bG
goto Z
}
B=bG
j: *_i32(a,uint32(t+i<<2))=base.I32_wrap_i64(B)&268435455
aM=i+1
if aM!=g{i=aM
A=int64(uint64(B)>>28)
goto S
}
b7= *_i32(a,uint32(b))
*_i32(a,uint32(b))=g
aN= *_i32(a,uint32(b)+12)
aO=(g-c)<<2
if aO!=0{goto aa
}
ab:aQ=b7
aR=g
aS=aN+g<<2
ac:aT=aQ-aR
if aT<=0{goto k
}
aU=aT<<2
if aU==0{goto k
}
base.MemoryFill(m,aS,int32(0),aU)
k:u= *_i32(a,uint32(b))
if 0<u{goto ad
}
if u!=0{goto l
}
ae: *_i32(a,uint32(b)+8)=0
l:K=0
m:m.G0=t+2048
r=K
goto c
O:K= -3
goto m
P:ao=Fn31607(m,b,E)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if ao!=0{K=ao
goto m
}
ap= *_i32(a,uint32(l2))
aq= *_i32(a,uint32(b))
ar=ap
g=ap+aq
as=aq
goto Q
R:b3= *_i32(a,uint32(b))
*_i32(a,uint32(b))=g
b4= *_i32(a,uint32(b)+12)
aQ=b3
aR=c
aS=b4+c<<2
goto ac
T:o=i
goto U
V:p=o+1
goto W
X:j=ay
k=az
aA=p&2147483644
bD=A
af:cA=int64(*_u32(a,uint32(k)))
cB=int64(*_u32(a,uint32(j)))
F=4
cC=int64(*_u32(a,uint32(k-F)))
cD=int64(*_u32(a,uint32(j+F)))
aB=8
cE=int64(*_u32(a,uint32(k-aB)))
cF=int64(*_u32(a,uint32(j+aB)))
aC=12
cG=int64(*_u32(a,uint32(k-aC)))
cH=int64(*_u32(a,uint32(j+aC)))
aa=cA*cB+bD+cC*cD+cE*cF+cG*cH
aD=16
aE=k-aD
aF=j+aD
aG=aA-F
if aG!=0{j=aF
k=aE
aA=aG
bD=aa
goto af
}
if aw==0{B=aa
goto j
}
aH=aF
aI=aE
bE=aa
goto Y
aa:aP=c<<2
base.MemoryCopy(m,aN+aP,aP+t,aO)
goto ab
ad:b8= *_i32(a,uint32(b)+12)
I=b8+u<<2-4
J=u+1
ag:b9= *_i32(a,uint32(I))
if b9!=0{goto l
}
*_i32(a,uint32(b))=J-2
aV=1
aW=J-aV
if aV<aW{I=I-4
J=aW
goto ag
}
goto ae
u:cb= *_i32(a,uint32(d)+12)
N=cb+c<<2
cc= *_i32(a,uint32(l2)+12)
cd= *_i32(a,uint32(b)+12)
aY=v-c
O=aY
l=0
ah:aZ=c-l
if aZ<v{goto ai
}
bb=N
bc=0
aj: *_i32(a,uint32(bb))=bc
bd=1
be=l+bd
if be!=L{O=O+bd
l=be
goto ah
}
goto v
ai:a0=2
a1=cc+aZ<<(uint(a0)%32)
ab=int64(*_u32(a,uint32(cd+l<<(uint(a0)%32))))
bH=0
if c-v!=l-1{goto ak
}
x=N
a9=a1
bN=bH
al:cO=int64(*_u32(a,uint32(x)))
cP=int64(*_u32(a,uint32(a9)))
bO=cO+bN&4294967295+cP*ab
*_i32(a,uint32(x))=base.I32_wrap_i64(bO)&268435455
ba=x+4
bP=int64(uint64(bO)>>28)
am:bb=ba
bc=base.I32_wrap_i64(bP)
goto aj
ak:q=N
w=a1
a2=O& -2
bI=bH
an:cK=int64(*_u32(a,uint32(q)))
bJ=4294967295
cL=int64(*_u32(a,uint32(w)))
bK=cK+bI&bJ+cL*ab
a3=268435455
*_i32(a,uint32(q))=base.I32_wrap_i64(bK)&a3
a4=4
a5=q+a4
cM=int64(*_u32(a,uint32(a5)))
bL=28
cN=int64(*_u32(a,uint32(w+a4)))
bM=cM+int64(uint64(bK)>>(uint(bL)%64))&bJ+cN*ab
*_i32(a,uint32(a5))=base.I32_wrap_i64(bM)&a3
ac=int64(uint64(bM)>>(uint(bL)%64))
a6=8
a7=w+a6
P=q+a6
a8=a2-2
if a8!=0{q=P
w=a7
a2=a8
bI=ac
goto an
}
if(l+aY)&1==0{ba=P
bP=ac
goto am
}
x=P
a9=a7
bN=ac
goto al
w:ce= *_i32(a,uint32(d)+12)
Q=ce+y<<2-4
R=y+1
ao:cf= *_i32(a,uint32(Q))
if cf!=0{goto e
}
*_i32(a,uint32(d))=R-2
bf=1
bg=R-bf
if bf<bg{Q=Q-4
R=bg
goto ao
}
goto x
z:ch= *_i32(a,uint32(b))
if ch<=h{goto ap
}
ci= *_i32(a,uint32(b)+12)
bi=bh
z=ci
aq:cj= *_i32(a,uint32(z+h<<2))
*_i32(a,uint32(z))=cj
bj=z+4
S=bi+1
T= *_i32(a,uint32(b))
if S<T-h{bi=S
z=bj
goto aq
}
bk=T-S
if 0<bk{goto ar
}
bm=T
as: *_i32(a,uint32(b))=bm-h
goto f
ap:Fn31624(m,b)
a=m.M
goto f
ar:bl=bk<<2
if bl!=0{goto at
}
au:ck= *_i32(a,uint32(b))
bm=ck
goto as
at:base.MemoryFill(m,bj,int32(0),bl)
goto au
A:bt=1
goto D
B:bs= -1
goto C
E:V=0
W= *_i32(a,uint32(b)+12)
*_i32(a,uint32(W))=1
*_i32(a,uint32(b)+8)=V
cr= *_i32(a,uint32(W))
X=base.B2i32(cr!=V)
*_i32(a,uint32(b))=X
cs= *_i32(a,uint32(b)+4)
bu=cs-X
if bu<=V{goto n
}
bv=bu<<2
if bv==0{goto n
}
base.MemoryFill(m,W+X<<2,int32(0),bv)
n:bw=Fn31614(m,b,h)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if bw!=0{e=b
f=bw
goto b
}
bx=Fn31595(m,l0,b,l0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if bx!=0{e=b
f=bx
goto b
}
goto h
F:by=1
if Y==by{goto av
}
bz=by
aw:Z=bz
goto i
av:bz= -1
goto aw
G:cw=Fn31599(m,l1,l0)
a=m.M
Z=cw
goto i
H:e=b
f=0
goto b
}
func Fn32003(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var n,aL,b,aM,p,aN,ae,aO,aP,Q,aQ,g,R,D,af,ag int32
var E,ah,F,ai,G,aj,H,d,ak,al,am,an,ao,i,ap,c int32
var h,w,q,x,r,aR,aS,aq,S,aT,ar,as,at,au,T,U int32
var av,aw,V,I,e,ax,ay,aU,az,W,aA,y,aB,aC,J,X int32
var K,s,t,Y,u,Z,aa,ab,aV,aD,aE,j,l,v,aF,aG int32
var aW,L,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,f,aH,ac,aI,aJ,z,k,bd,aK,A,N,O,B,o int32
var be,P,bf,bg,bh,ad,bi,C int32
var bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx,by int64
var bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int64
var bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4 int64
var b5,b6,b7,b8,b9,ca,cb,cc int64
n=0
aL=m.G0
b=aL-144
m.G0=b
*_i32(a,uint32(b)+140)=n
aM= *_i32(a,uint32(l4))
if n<aM{C=n
goto b
}
p=Fn34278(m,140)
a=m.M
aN=m.ExcPending
if aN!=0{goto e
}
if p!=0{goto p
}
ad=0
bi= *_i32(a,uint32(l4))
if ad<bi{C=ad
goto b
}
*_i32(a,uint32(l4))=7
C=ad
b:m.G0=b+144
return C
e:return 0
p: *_i32(a,uint32(p)+4)=25840716
*_i32(a,uint32(p))=25840680
ae=0
base.MemoryFill(m,p+72,ae,int32(65))
aO= *_i32(a,uint32(l4))
if ae<aO{goto q
}
g=p
r:R= *_i32(a,uint32(l0)+52)
if R==0{P=n
goto f
}
D=8
af=R+D
ag=120
E=g+ag
ah=104
F=g+ah
ai=88
G=g+ai
aj=72
H=g+aj
d=g+D
ak=4
al=R+ak
am=b+ag
an=b+ah
ao=b+ai
i=b+D
ap=b+aj
c=b+ak
h=n
w=n
q=2147483647
x= -1
r=n
s:if w!=0{goto t
}
aS= *_i32(a,uint32(al+h<<2))
if aS!=0{goto g
}
u:if h==51{o=r
goto h
}
aq=h-51
S=af+h<<2
v:aT= *_i32(a,uint32(S))
if aT!=0{goto g
}
ar=aq+1
if ar!=0{aq=ar
S=S+4
goto v
}
o=r
h:if l5==0{P=o
goto f
}
if o==0{P=o
goto f
}
be= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l5))=be
P=o
f:if g!=0{goto w
}
k:C=P
goto b
q:Fn33742(m,p)
a=m.M
aP=m.ExcPending
if aP!=0{goto e
}
Q=0
aQ= *_i32(a,uint32(l4))
if Q<aQ{C=Q
goto b
}
g=Q
goto r
g:if w!=0{goto x
}
at= *_i32(a,uint32(al+h<<2))
if at!=0{V=h
I=at
goto l
}
y:au=h+1
if au==52{goto m
}
T=au
U=af+h<<2
z:av= *_i32(a,uint32(U))
if av==0{goto A
}
V=T
I=av
l:e= *_i32(a,uint32(I)+68)
bj= *_i64(a,uint32(e)+60)
*_i64(a,uint32(d)+56)=bj
bk= *_i64(a,uint32(e)+52)
*_i64(a,uint32(d)+48)=bk
bl= *_i64(a,uint32(e)+44)
*_i64(a,uint32(d)+40)=bl
bm= *_i64(a,uint32(e)+36)
*_i64(a,uint32(d)+32)=bm
bn= *_i64(a,uint32(e)+28)
*_i64(a,uint32(d)+24)=bn
bo= *_i64(a,uint32(e)+20)
*_i64(a,uint32(d)+16)=bo
bp= *_i64(a,uint32(e)+12)
*_i64(a,uint32(d)+8)=bp
bq= *_i64(a,uint32(e)+4)
*_i64(a,uint32(d))=bq
br= *_i64(a,uint32(e)+76)
*_i64(a,uint32(H)+8)=br
bs= *_i64(a,uint32(e)+68)
*_i64(a,uint32(H))=bs
bt= *_i64(a,uint32(e)+92)
*_i64(a,uint32(G)+8)=bt
bu= *_i64(a,uint32(e)+84)
*_i64(a,uint32(G))=bu
bv= *_i64(a,uint32(e)+100)
*_i64(a,uint32(F))=bv
bw= *_i64(a,uint32(e)+108)
*_i64(a,uint32(F)+8)=bw
bx= *_i64(a,uint32(e)+116)
*_i64(a,uint32(E))=bx
by= *_i64(a,uint32(e)+124)
*_i64(a,uint32(E)+8)=by
ax=int32(*_u8(a,uint32(e)+132))
*_u8(a,uint32(g)+136)=uint8(ax)
az=ax
W=V
aA=I
B:bz= *_i64(a,uint32(d))
*_i64(a,uint32(i))=bz
bA= *_i64(a,uint32(d)+8)
*_i64(a,uint32(i)+8)=bA
bB= *_i64(a,uint32(d)+16)
*_i64(a,uint32(i)+16)=bB
bC= *_i64(a,uint32(d)+24)
*_i64(a,uint32(i)+24)=bC
bD= *_i64(a,uint32(d)+32)
*_i64(a,uint32(i)+32)=bD
bE= *_i64(a,uint32(d)+40)
*_i64(a,uint32(i)+40)=bE
bF= *_i64(a,uint32(d)+48)
*_i64(a,uint32(i)+48)=bF
bG= *_i64(a,uint32(d)+56)
*_i64(a,uint32(i)+56)=bG
*_i32(a,uint32(b)+4)=25840716
*_i32(a,uint32(b))=25840680
bH= *_i64(a,uint32(H)+8)
*_i64(a,uint32(ap)+8)=bH
bI= *_i64(a,uint32(H))
*_i64(a,uint32(ap))=bI
bJ= *_i64(a,uint32(G))
*_i64(a,uint32(ao))=bJ
bK= *_i64(a,uint32(G)+8)
*_i64(a,uint32(ao)+8)=bK
bL= *_i64(a,uint32(F))
*_i64(a,uint32(an))=bL
bM= *_i64(a,uint32(F)+8)
*_i64(a,uint32(an)+8)=bM
bN= *_i64(a,uint32(E))
*_i64(a,uint32(am))=bN
bO= *_i64(a,uint32(E)+8)
*_i64(a,uint32(am)+8)=bO
*_u8(a,uint32(b)+136)=uint8(az)
y= *_i32(a,uint32(l0)+uint32(_consts[181]))
if y==0{goto n
}
bP= *_i64(a,uint32(b)+72)
bQ= *_i64(a,uint32(y)+72)
aB=80
bR= *_i64(a,uint32(b+aB))
bS= *_i64(a,uint32(y+aB))
if bP^bQ|(bR^bS)!=0{goto n
}
bT= *_i64(a,uint32(b)+88)
bU= *_i64(a,uint32(y)+88)
aC=96
bV= *_i64(a,uint32(b+aC))
bW= *_i64(a,uint32(y+aC))
if bT^bU|(bV^bW)==0{N=q
O=x
B=r
goto i
}
n:J=0
X=J
K=i
s=J
t=J
Y=l1+D
u=J
C:Z=int32(1)<<(uint(X)%32)
if Z&l2!=0{goto D
}
aV= *_i32(a,uint32(K))
if aV==0{j=s
l=t
v=u
goto c
}
E:j=s+65536
l=t
v=int32(int64(Z)|int64(u))
c:aF=4
aG=X+1
if aG!=16{X=aG
K=K+aF
s=j
t=l
Y=Y+aF
u=v
goto C
}
if q<=j{goto F
}
G:aW= *_i32(a,uint32(l0)+52)
L=b+140
if L!=0{goto H
}
I:aX=int32(*_u8(a,uint32(c)+116))
if aX!=0{f=0
goto a
}
aY=int32(*_u8(a,uint32(c)+117))
if aY!=0{f=1
goto a
}
aZ=int32(*_u8(a,uint32(c)+118))
if aZ!=0{f=2
goto a
}
a0=int32(*_u8(a,uint32(c)+119))
if a0!=0{f=3
goto a
}
a1=int32(*_u8(a,uint32(c)+120))
if a1!=0{f=4
goto a
}
a2=int32(*_u8(a,uint32(c)+121))
if a2!=0{f=5
goto a
}
a3=int32(*_u8(a,uint32(c)+122))
if a3!=0{f=6
goto a
}
a4=int32(*_u8(a,uint32(c)+123))
if a4!=0{f=7
goto a
}
a5=int32(*_u8(a,uint32(c)+124))
if a5!=0{f=8
goto a
}
a6=int32(*_u8(a,uint32(c)+125))
if a6!=0{f=9
goto a
}
a7=int32(*_u8(a,uint32(c)+126))
if a7!=0{f=10
goto a
}
a8=int32(*_u8(a,uint32(c)+127))
if a8!=0{f=11
goto a
}
a9=int32(*_u8(a,uint32(c)+128))
if a9!=0{f=12
goto a
}
ba=int32(*_u8(a,uint32(c)+129))
if ba!=0{f=13
goto a
}
bb=int32(*_u8(a,uint32(c)+130))
if bb!=0{f=14
goto a
}
bc=int32(*_u8(a,uint32(c)+131))
if bc==0{goto J
}
f=15
a:aH=b+104
ac=int32(*_i8(a,uint32(f+aH)))
if uint32(ac-65)<26{goto K
}
if 25<uint32(ac-97){goto L
}
aI= -280
M:aJ= *_i32(a,uint32(aI+aW+ac&65535<<2))
if aJ!=0{goto N
}
O:A=0
j: *_i32(a,uint32(l3)+8)=v
*_i32(a,uint32(l3)+4)=l
if j==0{o=A
goto h
}
N=j
O=l
B=A
i:if W<52{h=W
w=aA
q=N
x=O
r=B
goto s
}
o=B
goto h
t:aR= *_i32(a,uint32(w)+140)
if aR==0{goto u
}
goto g
m:ay=0
base.MemoryFill(m,d,ay,int32(128))
aU=int32(*_u8(a,uint32(g)+136))
az=aU
W=52
aA=ay
goto B
x:as= *_i32(a,uint32(w)+140)
if as==0{goto y
}
V=h
I=as
goto l
A:aw=T+1
if aw!=52{T=aw
U=U+4
goto z
}
goto m
P:aD=aa-ab
aE=aD>>31
j=aD^aE-aE+s
l=t
v=u
goto c
D:aa= *_i32(a,uint32(Y))
ab= *_i32(a,uint32(K))
if aa==ab{j=s
l=t
v=u
goto c
}
if aa==0{goto E
}
if ab!=0{goto P
}
j=s+4096
l=int32(int64(Z)|int64(t))
v=u
goto c
F:if j!=q{N=q
O=x
B=r
goto i
}
if l<=x{N=q
O=x
B=r
goto i
}
goto G
H: *_i32(a,uint32(L))=0
goto I
J:A=0
goto j
K:aI= -256
goto M
L:A=0
goto j
N:z=aJ
Q:k= *_i32(a,uint32(z)+68)
if L!=0{goto R
}
b5= *_i64(a,uint32(k)+100)
b6= *_i64(a,uint32(aH))
b7= *_i64(a,uint32(k+108))
b8= *_i64(a,uint32(b+112))
if b5^b6|(b7^b8)!=0{goto d
}
b9= *_i64(a,uint32(k)+116)
ca= *_i64(a,uint32(c)+116)
cb= *_i64(a,uint32(k+124))
cc= *_i64(a,uint32(b+128))
if b9^ca|(cb^cc)!=0{goto d
}
o:A=z+72
goto j
d:aK= *_i32(a,uint32(z)+140)
if aK!=0{z=aK
goto Q
}
goto O
R:bX= *_i64(a,uint32(k)+68)
bY= *_i64(a,uint32(c)+68)
bZ= *_i64(a,uint32(k+76))
b0= *_i64(a,uint32(b+80))
if bX^bY|(bZ^b0)!=0{goto d
}
b1= *_i64(a,uint32(k)+84)
b2= *_i64(a,uint32(c)+84)
b3= *_i64(a,uint32(k+92))
b4= *_i64(a,uint32(b+96))
if b1^b2|(b3^b4)!=0{goto d
}
bd=int32(*_u8(a,uint32(z)+136))
if bd==0{goto o
}
*_i32(a,uint32(L))=k
goto o
w:bf= *_i32(a,uint32(g))
bg= *_i32(a,uint32(bf)+4)
m.T0[bg].(func(*base.Module,int32))(m,g)
a=m.M
bh=m.ExcPending
if bh!=0{goto e
}
goto k
goto k
}
func Fn33721(m*base.Module,l0 int32,l1 int32){a:=m.M
var ak,d,al,am,q,an,ao,ap,c,h,aq,ar,as,at,C,D int32
var E,F,G,au,H,k,r,av,I,l,s,b,i,aw,ax,ay int32
var j,J,az,t,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,e,aN,K,aO,L,aP,aQ,aR,u,aS,N,v,O,P,w int32
var x,y,Q,aT,R,aU,aV,aW,aX,z,A,S,T,U,V,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,W int32
var X,Y,Z,aa,be,ab,n,B,bf,ac,o,bg,ad,f,bh,bi int32
var bj,bk,ae,bl,p,bm,af,bn,bo,bp,bq,br,bs,bt,bu,bv int32
var bw,g,bx,by,bz,bA,ag,bB,ah,bC,bD,bE,bF,bG,ai,bH int32
var bI,bJ,bK,bL,bM,bN,bO,aj,bP,bQ,bR,bS,bT,bU int32
var bV,bW,bX,bY,bZ,b0,b1 int64
_,_,_,_,_,_,_=aQ,a7,a9,bb,bt,bD,bL
ak=m.G0
d=ak-80
m.G0=d
al=int32(*_u8(a,uint32(l0)+53))
if al==0{goto k
}
l:m.G0=d+80
return
k:am=1
*_u8(a,uint32(l0)+53)=uint8(am)
*_i32(a,uint32(d)+72)=l0
*_i32(a,uint32(d)+68)=25886740
q=Fn35240(m,20633,20634,0,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(d)+76)=q
ao= *_i32(a,uint32(l1))
if ao<=0{goto m
}
n:ap=m.G0
c=ap-80
m.G0=c
h=d+68
aq= *_i32(a,uint32(h)+4)
ar= *_i32(a,uint32(aq)+40)
Fn35664(m,ar,9844351,h,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l1))
if 0<at{goto c
}
*_i32(a,uint32(c)+76)= -1
C= *_i32(a,uint32(h)+8)
D=c+76
E= *_i32(a,uint32(D))
F=E+1
G= *_i32(a,uint32(C)+28)
if G<=F{goto o
}
au= *_i32(a,uint32(C))
H=12
k=au+E*H+H
r=F
p:av= *_i32(a,uint32(k))
if 0<=av{goto q
}
I=r+1
if I<G{k=k+12
r=I
goto p
}
l=0
e:if l==0{goto c
}
s=l
r:b= *_i32(a,uint32(s)+4)
if b!=25887388{goto s
}
t:W= *_i32(a,uint32(h)+8)
X=c+76
Y= *_i32(a,uint32(X))
Z=Y+1
aa= *_i32(a,uint32(W)+28)
if aa<=Z{goto u
}
be= *_i32(a,uint32(W))
ab=12
n=be+Y*ab+ab
B=Z
v:bf= *_i32(a,uint32(n))
if 0<=bf{goto w
}
ac=B+1
if ac<aa{n=n+12
B=ac
goto v
}
o=0
f:if o!=0{s=o
goto r
}
c:m.G0=c+80
bg= *_i32(a,uint32(l1))
if 0<bg{goto g
}
ad=0
f=Fn33578(m,1,ad,ad,l1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(l1))
if bi<=0{goto x
}
if f==0{goto g
}
d:bQ= *_i32(a,uint32(f))
bR= *_i32(a,uint32(bQ)+4)
m.T0[bR].(func(*base.Module,int32))(m,f)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
g: *_i32(a,uint32(d)+68)=25886740
bT= *_i32(a,uint32(d)+76)
Fn35245(m,bT)
a=m.M
bU=m.ExcPending
if bU==0{goto l
}
a:return
m: *_i32(a,uint32(q)+16)=21775
*_i32(a,uint32(q)+20)=21816
goto n
o:l=0
goto e
q: *_i32(a,uint32(D))=r
l=k
goto e
s:i= *_i32(a,uint32(s)+8)
aw=Fn37997(m,i)
a=m.M
if uint32(aw)<5{goto h
}
ax= *_i32(a,uint32(i))
ay=int32(*_u8(a,uint32(i+4)))
if ax^1635018093|(ay^58)!=0{goto h
}
j=b+4
J=5
az=Fn37997(m,i)
a=m.M
t=Fn35512(m,c+12,i+J,az-J)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(h)+4)
aC= *_i32(a,uint32(aB)+48)
aD= *_i32(a,uint32(b)+4)
if aD==25887386{goto y
}
z:aE= *_i32(a,uint32(b)+8)
if aE==25887386{goto A
}
B:aF= *_i32(a,uint32(b)+12)
if aF==25887386{goto C
}
D:aG= *_i32(a,uint32(b)+16)
if aG==25887386{goto E
}
F:aH= *_i32(a,uint32(b)+20)
if aH==25887386{goto G
}
H:aI= *_i32(a,uint32(b)+24)
if aI==25887386{goto I
}
J:aJ= *_i32(a,uint32(b)+28)
if aJ==25887386{goto K
}
L:aK= *_i32(a,uint32(l1))
if aK<=0{goto M
}
N:aQ=Fn35521(m,t)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
i:bd= *_i32(a,uint32(l1))
if 0<bd{goto c
}
goto t
O: *_i32(a,uint32(l1))=7
bb=Fn35521(m,t)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto i
h:u=Fn35512(m,c+12,i,-1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
N= *_i32(a,uint32(c)+20)
v=int32(*_i16(a,uint32(c)+16))
if v<0{goto P
}
O=v>>5
Q:if 0<O{goto R
}
S:V=b+4
aY= *_i32(a,uint32(h)+4)
aZ= *_i32(a,uint32(aY)+44)
a0= *_i32(a,uint32(b)+4)
if a0==25887386{goto T
}
U:a1= *_i32(a,uint32(b)+8)
if a1==25887386{goto V
}
W:a2= *_i32(a,uint32(b)+12)
if a2==25887386{goto X
}
Y:a3= *_i32(a,uint32(b)+16)
if a3==25887386{goto Z
}
aa:a4= *_i32(a,uint32(b)+20)
if a4==25887386{goto ab
}
ac:a5= *_i32(a,uint32(b)+24)
if a5==25887386{goto ad
}
ae:a6= *_i32(a,uint32(b)+28)
if a6==25887386{goto af
}
ag:a7=Fn33705(m,aZ,V,u,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=Fn35521(m,u)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto i
y: *_i32(a,uint32(j))=0
goto z
A: *_i32(a,uint32(b)+8)=0
goto B
C: *_i32(a,uint32(b)+12)=0
goto D
E: *_i32(a,uint32(b)+16)=0
goto F
G: *_i32(a,uint32(b)+20)=0
goto H
I: *_i32(a,uint32(b)+24)=0
goto J
K: *_i32(a,uint32(b)+28)=0
goto L
M:aL=Fn34203(m,t)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
bV= *_i64(a,uint32(j))
bW= *_i64(a,uint32(b+12))
bX= *_i64(a,uint32(b+20))
bY=int64(*_u32(a,uint32(b+28)))
if bV|bW|(bX|bY)==0{goto ah
}
e=Fn34278(m,32)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if e==0{goto O
}
K=0
*_u8(a,uint32(e)+28)=uint8(K)
bZ= *_i64(a,uint32(j))
*_i64(a,uint32(e))=bZ
b0= *_i64(a,uint32(j)+8)
*_i64(a,uint32(e)+8)=b0
b1= *_i64(a,uint32(j)+16)
*_i64(a,uint32(e)+16)=b1
aO= *_i32(a,uint32(j)+24)
*_i32(a,uint32(e)+24)=aO
*_u8(a,uint32(e)+29)=uint8(K)
L=e
ai:Fn35252(m,aC,aL,L,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto N
ah:L=25886724
goto ai
P:O=N
goto Q
R:P=0
w=P
x=v
y=P
Q=N
aj:aT= *_i32(a,uint32(c)+28)
if x&2!=0{goto ak
}
R=aT
al:aU=int32(*_u16(a,uint32(R+w)))
if aU==58{goto am
}
z=x
A=Q
an:S=y+1
T=base.I32_extend16_s(z)
if T<0{goto ao
}
U=T>>5
ap:if S<U{w=w+2
x=z
y=S
Q=A
goto aj
}
goto S
ak:R=c+18
goto al
am:Fn35556(m,u,y,47)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(c)+20)
aX=int32(*_u16(a,uint32(c)+16))
z=aX
A=aW
goto an
ao:U=A
goto ap
T: *_i32(a,uint32(V))=0
goto U
V: *_i32(a,uint32(b)+8)=0
goto W
X: *_i32(a,uint32(b)+12)=0
goto Y
Z: *_i32(a,uint32(b)+16)=0
goto aa
ab: *_i32(a,uint32(b)+20)=0
goto ac
ad: *_i32(a,uint32(b)+24)=0
goto ae
af: *_i32(a,uint32(b)+28)=0
goto ag
u:o=0
goto f
w: *_i32(a,uint32(X))=B
o=n
goto f
x:bj= *_i32(a,uint32(f))
bk= *_i32(a,uint32(bj)+28)
ae=m.T0[bk].(func(*base.Module,int32,int32)int32)(m,f,l1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if ae==0{goto d
}
p=ae
aq:bm= *_i32(a,uint32(l1))
if 0<bm{goto d
}
af=Fn35514(m,d+4,p)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(l0)+44)
bp=Fn35554(m,af)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=Fn35250(m,bo,bp)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{goto j
}
bt=Fn33703(m,l0,p,l1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(l0))
bw= *_i32(a,uint32(bv)+24)
g=m.T0[bw].(func(*base.Module,int32,int32,int32)int32)(m,l0,p,l1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l1))
if by<=0{goto ar
}
if g==0{goto j
}
b:bI= *_i32(a,uint32(g))
bJ= *_i32(a,uint32(bI)+4)
m.T0[bJ].(func(*base.Module,int32))(m,g)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
j:bL=Fn35521(m,af)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(f))
bO= *_i32(a,uint32(bN)+28)
aj=m.T0[bO].(func(*base.Module,int32,int32)int32)(m,f,l1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if aj!=0{p=aj
goto aq
}
goto d
ar:bz= *_i32(a,uint32(g))
bA= *_i32(a,uint32(bz)+28)
ag=m.T0[bA].(func(*base.Module,int32,int32)int32)(m,g,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if ag==0{goto b
}
ah=ag
as:bC= *_i32(a,uint32(l1))
if 0<bC{goto b
}
bD=Fn33704(m,l0,ah,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(g))
bG= *_i32(a,uint32(bF)+28)
ai=m.T0[bG].(func(*base.Module,int32,int32)int32)(m,g,l1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if ai!=0{ah=ai
goto as
}
goto b
goto b
}
func Fn33839(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a4,a5,a6,K,aa,a7,g,a8,ab,a9,L,ba,n,bb,ac,bc int32
var ad,bd,be,bf,bg,N,bh,bi,bj,O,bk,b,bl,ae,bm,bn int32
var bo,bp,af,bq,c,br,P,d,bs,bt,ag,o,bu,bv,bw,bx int32
var by,bz,bA,C,x,bB,Q,bC,p,bD,bE,ah,q,bF,bG,r int32
var bH,bI,bJ,bK,bL,bM,D,bN,i,ai,aj,bO,bP,bQ,bR,ak int32
var al,am,an,ao,bS,y,j,ap,E,bT,bU,bV,bW,bX,bY,bZ int32
var b0,aq,ar,b1,e,b2,f,b3,b4,as,s,b5,b6,b7,b8,b9 int32
var ca,cb,F,z,cc,R,cd,t,ce,cf,at,u,cg,ch,v,ci int32
var cj,ck,cl,cm,cn,G,co,k,au,av,cp,cq,cr,cs,aw,ax int32
var ay,az,aA,ct,A,H,cu,cv,cw,cx,cy,aB,cz,aC,aD,cA int32
var cB,cC,cD,aE,cE,aF,aG,cF,aH,aI,aJ,aK,cG,cH,aL,S int32
var aM,aN,cI,cJ,cK,T,cL,cM,aO,aP,cN,cO,cP,I,aQ,aR int32
var cQ,cR,cS,cT,cU,cV,aS,cW,aT,cX,B,aU,U,J,cY,V int32
var W,cZ,X,aV,h,aW,aX,aY,l,Y,aZ,c0,a0,c1,Z,c2 int32
var c3,a1,a2,c4,c5,c6,c7,c8,c9,a3,w,da int32
_,_,_,_,_,_,_,_,_,_,_=be,bi,bU,bX,bZ,cv,cx,cJ,cL,cR,c7
a4=m.G0
a5=m.G4
if a4-a5<65536{goto A
}
a6=m.G0
m.G0=a6-32
i:K= *_i32(a,uint32(l0)+380)
switch K-1{case 0:goto B
case 1:goto C
default:}
if K<3{goto r
}
aU= *_i32(a,uint32(l0)+388)
if aU==0{goto r
}
U=l0+400
J=aU-1
cY= *_i32(a,uint32(U)+8)
V=int32(*_i16(a,uint32(U)+4))
if V<0{goto D
}
W=V>>5
E:if uint32(W)<=uint32(J){l=65535
goto b
}
cZ= *_i32(a,uint32(U)+16)
if V&2!=0{goto F
}
X=cZ
G:aV=X+J<<1
h=int32(*_u16(a,uint32(aV)))
if h&63488!=55296{l=h
goto b
}
if h&1024==0{goto H
}
if J<=0{l=h
goto b
}
aY=int32(*_u16(a,uint32(aV-2)))
if aY&64512!=55296{l=h
goto b
}
l=h+aY<<10-56613888
b:Y=l
I:if uint32(Y)<65536{goto J
}
aZ= -2
K:c0= *_i32(a,uint32(l0)+388)
*_i32(a,uint32(l0)+388)=aZ+c0
w=Y
c:da=m.G0
m.G0=da+32
return w
A:base.Wasm_trap_unreachable()
for{}
s: *_i32(a,uint32(l0)+380)=a3
goto i
d:w=B
goto c
C:cT= *_i32(a,uint32(l0)+388)
cU= *_i32(a,uint32(l0)+384)
if cT==cU{a3=1
goto s
}
cV= *_i32(a,uint32(l0)+376)
aS=Fn35277(m,cV)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if uint32(aS)<65536{goto L
}
aT= -2
M:cX= *_i32(a,uint32(l0)+388)
*_i32(a,uint32(l0)+388)=aT+cX
B=aS
goto d
B:aa= *_i32(a,uint32(l0)+376)
a7= *_i32(a,uint32(aa)+48)
g=m.T0[a7].(func(*base.Module,int32)int32)(m,aa)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if g<0{goto N
}
if uint32(g)<768{B=g
goto d
}
ab=int32(*_u8(a,uint32(int32(uint32(g)>>5))+uint32(_consts[182])))
if ab==0{B=g
goto d
}
a9= *_i32(a,uint32(ab<<2)+uint32(_consts[183]))
if int32(uint32(a9)>>(uint(g)%32))&1==0{B=g
goto d
}
L= *_i32(a,uint32(l0)+376)
if g&2096897!=3841{goto O
}
N=L
P:bh= *_i32(a,uint32(N)+44)
bi=m.T0[bh].(func(*base.Module,int32)int32)(m,N)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
O=0
bk=m.G0
b=bk+ -64
m.G0=b
bl= *_i32(a,uint32(l1))
if bl<=O{goto Q
}
aO=O
R:m.G0=b- -64
if aO!=0{goto i
}
w= -1
goto c
a:return 0
N: *_i32(a,uint32(l0)+388)=0
*_i64(a,uint32(l0)+380)=2
w= -1
goto c
j:if g&2147482624!=56320{aQ=n
goto t
}
if n<0{goto S
}
I=n
T:if I&-1024!=55296{aQ=I
goto t
}
w=g+I<<10-56613888
goto c
O:ba= *_i32(a,uint32(L)+48)
n=m.T0[ba].(func(*base.Module,int32)int32)(m,L)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if n<192{goto j
}
ac=int32(*_u8(a,uint32(int32(uint32(n)>>5))+uint32(_consts[184])))
if ac==0{goto j
}
bc= *_i32(a,uint32(ac<<2)+uint32(_consts[185]))
if int32(uint32(bc)>>(uint(n)%32))&1==0{goto j
}
ad= *_i32(a,uint32(l0)+376)
bd= *_i32(a,uint32(ad)+44)
be=m.T0[bd].(func(*base.Module,int32)int32)(m,ad)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l0)+376)
N=bg
goto P
Q:ae= *_i32(a,uint32(l0)+376)
bm= *_i32(a,uint32(ae)+24)
bn=m.T0[bm].(func(*base.Module,int32,int32)int32)(m,ae,1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l0)+388)=bn
bp=2
*_u16(a,uint32(b)+4)=uint16(bp)
*_i32(a,uint32(b))=26254004
af=O
U:bq= *_i32(a,uint32(l0)+376)
c=Fn35277(m,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if c<0{goto u
}
P=0
d= *_i32(a,uint32(l0)+396)
bs=int32(*_u16(a,uint32(d)+4))
if uint32(c)<uint32(bs){E=P
goto k
}
if uint32(c)<=65535{goto V
}
W:if c&-1024!=55296{goto X
}
Q=1
bC=int32(*_u16(a,uint32(d)+22))
if uint32(Q)<uint32(bC){i=Q
goto g
}
p=Q
Y:bD=int32(*_u16(a,uint32(d)+30))
if uint32(bD)<=uint32(p){y=0
goto e
}
bE=int32(*_u16(a,uint32(d)+26))
if uint32(bE)<=uint32(p){i=p
goto g
}
ah=p&6
if 3<=uint32(ah){goto Z
}
j=int32(uint32(ah)>>1)
v:ap=j&255
if ap!=0{goto aa
}
E=j
k:bT=int32(*_u16(a,uint32(b)+4))
if uint32(bT)<=31{goto ab
}
bW= *_i32(a,uint32(l0)+376)
bX=Fn35276(m,bW)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
u:cG= *_i32(a,uint32(l0)+388)
cH= *_i32(a,uint32(b)+8)
aL=int32(*_i16(a,uint32(b)+4))
if aL<0{goto ac
}
S=aL>>5
ad: *_i32(a,uint32(l0)+384)=cG-S
aM=1
aN= *_i32(a,uint32(l0)+376)
cI= *_i32(a,uint32(aN)+28)
cJ=m.T0[cI].(func(*base.Module,int32,int32,int32)int32)(m,aN,S,aM)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*_i32(a,uint32(l0)+380)=2
T=aM
w:cL=Fn35521(m,b)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
aO=T
goto R
x:aK=int32(uint32(aJ)>>8)
if aK!=0{af=aK
goto U
}
goto u
aa:bZ=Fn35532(m,b,c)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
aq=af&255
if uint32(aq)<uint32(ap){goto ae
}
ar=0
af:if ar==0{goto ag
}
if uint32(j)<256{goto l
}
y:b1= *_i32(a,uint32(l0)+376)
e=Fn35277(m,b1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if e<0{goto l
}
f= *_i32(a,uint32(l0)+396)
b3=int32(*_u16(a,uint32(f)+4))
if uint32(e)<uint32(b3){goto m
}
if uint32(e)<=65535{goto ah
}
ai:if e&-1024!=55296{goto aj
}
R=1
cd=int32(*_u16(a,uint32(f)+22))
if uint32(R)<uint32(cd){k=R
goto h
}
t=R
ak:ce=int32(*_u16(a,uint32(f)+30))
if uint32(ce)<=uint32(t){A=0
goto f
}
cf=int32(*_u16(a,uint32(f)+26))
if uint32(cf)<=uint32(t){k=t
goto h
}
at=t&6
if 3<=uint32(at){goto al
}
H=int32(uint32(at)>>1)
z:if H!=0{goto am
}
m:cu= *_i32(a,uint32(l0)+376)
cv=Fn35276(m,cu)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
l:aB=0
cz= *_i32(a,uint32(b)+8)
aC=int32(*_i16(a,uint32(b)+4))
if aC<aB{goto an
}
aD=aC>>5
ao:Fn35564(m,b,aD)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB= *_i32(a,uint32(l0)+396)
Fn34559(m,cB,b,l0+400,l1)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD= *_i32(a,uint32(l1))
if 0<cD{T=aB
goto w
}
*_i32(a,uint32(l0)+380)=4
aE= *_i32(a,uint32(l0)+388)
*_i32(a,uint32(l0)+392)=aE
cE= *_i32(a,uint32(b)+8)
aF=int32(*_i16(a,uint32(b)+4))
if aF<0{goto ap
}
aG=aF>>5
aq: *_i32(a,uint32(l0)+384)=aE-aG
cF= *_i32(a,uint32(l0)+408)
aH=int32(*_i16(a,uint32(l0)+404))
if aH<0{goto ar
}
aI=aH>>5
as: *_i32(a,uint32(l0)+388)=aI
T=1
goto w
V:bt= *_i32(a,uint32(d)+40)
ag=int32(*_u8(a,uint32(bt+int32(uint32(c)>>8))))
if ag==0{E=P
goto k
}
if int32(1)<<(uint(int32(uint32(c)>>5)&7)%32)&ag==0{E=P
goto k
}
goto W
e:j=y
goto v
g:ai=0
aj=i&65535
bO=int32(*_u16(a,uint32(d)+10))
if uint32(aj)<=uint32(bO){y=ai
goto e
}
bP=int32(*_u16(a,uint32(d)+12))
if aj==bP|1{y=ai
goto e
}
bQ= *_i32(a,uint32(d)+36)
bR=int32(*_u16(a,uint32(d)+22))
ak=int32(*_u16(a,uint32(d)+26))
if uint32(i&65535)<uint32(ak){goto at
}
al=bR+(i-ak)
au:am=bQ+al&65534
an=int32(*_u16(a,uint32(am)))
ao=int32(uint32(an)>>8)
if an&128==0{y=ao
goto e
}
bS=int32(*_u8(a,uint32(am-1)))
y=bS<<8|ao
goto e
X:o= *_i32(a,uint32(d)+32)
bu= *_i32(a,uint32(o)+4)
if uint32(c)<=65535{goto av
}
if uint32(c)<=1114111{goto aw
}
bA= *_i32(a,uint32(o)+12)
C=bA-1
n:x=int32(*_u16(a,uint32(bu+C<<1)))
bB=int32(*_u16(a,uint32(d)+22))
if uint32(x)<uint32(bB){i=x
goto g
}
if uint32(x)<64512{p=x
goto Y
}
j=int32(uint32(x)>>1)&255*257
goto v
av:bv= *_i32(a,uint32(o))
bw=int32(*_u16(a,uint32(bv+int32(uint32(c)>>5)&134217726)))
C=bw+c&63
goto n
aw:bx= *_i32(a,uint32(o)+16)
if!(bx<=c){bz=Fn35190(m,o,c)
a=m.M
C=bz
goto n
}
by= *_i32(a,uint32(o)+12)
C=by-2
goto n
Z:q= *_i32(a,uint32(d)+32)
bF= *_i32(a,uint32(q)+4)
bG=int32(*_u16(a,uint32(d)+24))
r=c+int32(uint32(p)>>3)-bG
if uint32(r)<=65535{goto ax
}
if uint32(r)<=1114111{goto ay
}
bM= *_i32(a,uint32(q)+12)
D=bM-1
o:bN=int32(*_u16(a,uint32(bF+D<<1)))
i=bN
goto g
ax:bH= *_i32(a,uint32(q))
bI=int32(*_u16(a,uint32(bH+int32(uint32(r)>>5)&134217726)))
D=bI+r&63
goto o
ay:bJ= *_i32(a,uint32(q)+16)
if!(bJ<=r){bL=Fn35190(m,q,r)
a=m.M
D=bL
goto o
}
bK= *_i32(a,uint32(q)+12)
D=bK-2
goto o
at:al=i
goto au
ab:bU=Fn35532(m,b,c)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aJ=E
goto x
ae:ar=aq
goto af
ag:switch j-33154{case 0,2:goto y
default:aJ=j
goto x
}
az:goto l
am:cx=Fn35532(m,b,e)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if 255<uint32(H){goto y
}
goto az
ah:b4= *_i32(a,uint32(f)+40)
as=int32(*_u8(a,uint32(b4+int32(uint32(e)>>8))))
if as==0{goto m
}
if int32(1)<<(uint(int32(uint32(e)>>5)&7)%32)&as==0{goto m
}
goto ai
f:H=A
goto z
h:au=0
av=k&65535
cp=int32(*_u16(a,uint32(f)+10))
if uint32(av)<=uint32(cp){A=au
goto f
}
cq=int32(*_u16(a,uint32(f)+12))
if av==cq|1{A=au
goto f
}
cr= *_i32(a,uint32(f)+36)
cs=int32(*_u16(a,uint32(f)+22))
aw=int32(*_u16(a,uint32(f)+26))
if uint32(k&65535)<uint32(aw){goto aA
}
ax=cs+(k-aw)
aB:ay=cr+ax&65534
az=int32(*_u16(a,uint32(ay)))
aA=int32(uint32(az)>>8)
if az&128==0{A=aA
goto f
}
ct=int32(*_u8(a,uint32(ay-1)))
A=ct<<8|aA
goto f
aj:s= *_i32(a,uint32(f)+32)
b5= *_i32(a,uint32(s)+4)
if uint32(e)<=65535{goto aC
}
if uint32(e)<=1114111{goto aD
}
cb= *_i32(a,uint32(s)+12)
F=cb-1
p:z=int32(*_u16(a,uint32(b5+F<<1)))
cc=int32(*_u16(a,uint32(f)+22))
if uint32(z)<uint32(cc){k=z
goto h
}
if uint32(z)<64512{t=z
goto ak
}
H=int32(uint32(z)>>1)&255*257
goto z
aC:b6= *_i32(a,uint32(s))
b7=int32(*_u16(a,uint32(b6+int32(uint32(e)>>5)&134217726)))
F=b7+e&63
goto p
aD:b8= *_i32(a,uint32(s)+16)
if!(b8<=e){ca=Fn35190(m,s,e)
a=m.M
F=ca
goto p
}
b9= *_i32(a,uint32(s)+12)
F=b9-2
goto p
al:u= *_i32(a,uint32(f)+32)
cg= *_i32(a,uint32(u)+4)
ch=int32(*_u16(a,uint32(f)+24))
v=e+int32(uint32(t)>>3)-ch
if uint32(v)<=65535{goto aE
}
if uint32(v)<=1114111{goto aF
}
cn= *_i32(a,uint32(u)+12)
G=cn-1
q:co=int32(*_u16(a,uint32(cg+G<<1)))
k=co
goto h
aE:ci= *_i32(a,uint32(u))
cj=int32(*_u16(a,uint32(ci+int32(uint32(v)>>5)&134217726)))
G=cj+v&63
goto q
aF:ck= *_i32(a,uint32(u)+16)
if!(ck<=v){cm=Fn35190(m,u,v)
a=m.M
G=cm
goto q
}
cl= *_i32(a,uint32(u)+12)
G=cl-2
goto q
aA:ax=k
goto aB
an:aD=cz
goto ao
ap:aG=cE
goto aq
ar:aI=cF
goto as
ac:S=cH
goto ad
t:if aQ<0{B=g
goto d
}
aR= *_i32(a,uint32(l0)+376)
cQ= *_i32(a,uint32(aR)+44)
cR=m.T0[cQ].(func(*base.Module,int32)int32)(m,aR)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
w=g
goto c
S:aP= *_i32(a,uint32(l0)+376)
cN= *_i32(a,uint32(aP)+48)
cO=m.T0[cN].(func(*base.Module,int32)int32)(m,aP)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
I=cO
goto T
L:aT= -1
goto M
r:switch K{case 0:goto aG
default:case 3:goto aH
}
aI:c9= *_i32(a,uint32(l0)+384)
*_i32(a,uint32(l0)+392)=c9
a3=1
goto s
D:W=cY
goto E
F:X=l0+406
goto G
H:aW=J+1
if aW==W{l=h
goto b
}
aX=int32(*_u16(a,uint32(X+aW<<1)))
if aX&64512!=56320{l=h
goto b
}
Y=h<<10+aX-56613888
goto I
J:aZ= -1
goto K
aH:a2= *_i32(a,uint32(l0)+376)
c4= *_i32(a,uint32(l0)+384)
c5= *_i32(a,uint32(l0)+392)
c6= *_i32(a,uint32(a2)+28)
c7=m.T0[c6].(func(*base.Module,int32,int32,int32)int32)(m,a2,c4-c5,1)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto aI
aG:a0= *_i32(a,uint32(l0)+376)
c1= *_i32(a,uint32(a0)+24)
Z=m.T0[c1].(func(*base.Module,int32,int32)int32)(m,a0,1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(l0)+392)=Z
*_i32(a,uint32(l0)+388)=Z
c3= *_i32(a,uint32(l0)+384)
if Z==c3{goto aJ
}
a1=2
aK: *_i32(a,uint32(l0)+380)=a1
goto i
aJ:a1=1
goto aK
}
func Fn33862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aU,h,b,i,c0,aV,g,c1,aW,aX,j,aY,c2,F,G,aZ int32
var a0,a1,a2,c3,c4,H,I,J,c5,K,a3,a4,L,a5,a6,a7 int32
var a8,a9,ba,bb,c6,N,d,O,c7,c,k,bc,c8,bd,P,c9 int32
var be,Q,da,bf,db,dc,R,bg,dd,l,bh,de,bi,S,df,bj int32
var T,dg,bk,dh,di,U,bl,dj,n,bm,dk,bn,V,dl,bo,W int32
var dm,bp,dn,do,X,bq,dp,o,br,dq,bs,Y,dr,bt,Z,ds int32
var bu,dt,du,aa,bv,dv,bw,p,bx,dw,by,ab,dx,bz,ac,dy int32
var bA,dz,dA,ad,bB,dB,bC,q,bD,dC,bE,ae,dD,bF,af,dE int32
var bG,dF,dG,ag,bH,dH,r,bI,dI,bJ,ah,dJ,bK,ai,dK,bL int32
var dL,dM,aj,bM,dN,s,bN,dO,bO,ak,dP,bP,al,dQ,bQ,dR int32
var dS,am,bR,dT,t,bS,dU,bT,an,dV,bU,ao,dW,bV,dX,dY int32
var ap,bW,dZ,u,bX,d0,bY,aq,d1,bZ,ar,d2,b0,d3,d4,as int32
var b1,d5,v,b2,d6,b3,at,d7,b4,au,d8,b5,d9,ea,av,b6 int32
var eb,w,b7,ec,b8,aw,ed,b9,ax,ee,ca,ef,eg,ay,cb,eh int32
var x,cc,ei,cd,az,ej,ce,aA,ek,cf,el,em,aB,cg,en,y int32
var ch,eo,ci,aC,ep,cj,aD,eq,ck,er,es,aE,cl,et,z,cm int32
var eu,cn,aF,ev,co,aG,ew,cp,ex,ey,aH,cq,ez,A,cr,eA int32
var cs,aI,eB,ct,aJ,eC,cu,eD,eE,aK,cv,eF,B,cw,eG,cx int32
var aL,eH,cy,aM,eI,cz,eJ,eK,aN,cA,eL,C,cB,eM,cC,aO int32
var eN,cD,aP,eO,cE,eP,eQ,aQ,cF,eR,D,cG,eS,cH,aR,eT int32
var cI,aS,eU,cJ,eV,eW,aT,cK,eX,cL,cM,cN,eY,e,cO,eZ int32
var cP,e0,cQ,cR,e1,f,cS,e2,cT,e3 int32
var cU,cV,e4,E,cW,cX int64
var e5,e6,e7,e8,cY,e9,fa,fb,cZ,fc,fd,fe,ff,fg,fh float64
aU=0
h=m.G0
b=h+ -64
m.G0=b
i= *_i32(a,uint32(l1)+4)
if i<=aU{goto v
}
aV= *_i32(a,uint32(l1))
g=aU
w:c1=int32(*_u8(a,uint32(aV+g)))
if c1!=94{goto x
}
j=h+ -40
aY=0
c2= *_i32(a,uint32(l1))
F= *_i32(a,uint32(l1)+4)
if aY<F{goto y
}
G=F
z: *_i32(a,uint32(j))=c2+G
aZ=F-G
if g<aZ{goto A
}
a0=aZ
B:a1=0
if a1<=g{goto C
}
a2=a1
D: *_i32(a,uint32(j)+4)=a2
c3= *_i32(a,uint32(j)+4)
c4= *_i32(a,uint32(j))
H=h+ -40
I=g+1
J= *(*int32)(unsafe.Add(a,_consts[186]))
c5= *_i32(a,uint32(l1))
K= *_i32(a,uint32(l1)+4)
if I<K{goto E
}
a3=K
F:a4=0
if a4<=I{goto G
}
L=a4
H: *_i32(a,uint32(H))=c5+L
a5=K-L
if J<a5{goto I
}
a6=a5
J:a7=0
if a7<=J{goto K
}
a8=a7
L: *_i32(a,uint32(H)+4)=a8
cU= *_i64(a,uint32(H))
cV=0
*_i64(a,uint32(b)+32)=cV
a9=0
*_i32(a,uint32(b)+24)=a9
*_i64(a,uint32(b)+40)=cV
*_u16(a,uint32(b)+56)=uint16(a9)
ba=9844351
*_i32(a,uint32(b)+52)=ba
*_i32(a,uint32(b)+48)=ba
bb=base.I32_wrap_i64(int64(uint64(cU)>>32))
e5=Fn32386(m,h+-40,base.I32_wrap_i64(cU),bb,h+-44)
a=m.M
c6= *_i32(a,uint32(b)+20)
if bb!=c6{goto M
}
N:N=c4
d=base.I32_trunc_sat_f64_s(e5)
O=c3
b: *_i32(a,uint32(b)+16)=O
*_i32(a,uint32(b)+12)=N
e4= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b))=e4
c7=m.G0
c=c7-48
m.G0=c
k=c+40
bc=8783760
*_i32(a,uint32(k))=bc
c8=Fn37997(m,bc)
a=m.M
*_i32(a,uint32(k)+4)=c8
bd=0
P= *_i32(a,uint32(b)+4)
c9= *_i32(a,uint32(k)+4)
if P!=c9{R=bd
goto c
}
if P==0{goto O
}
be= *_i32(a,uint32(b))
Q=P-1
da=int32(*_u8(a,uint32(be+Q)))
bf= *_i32(a,uint32(k))
db=int32(*_u8(a,uint32(bf+Q)))
if da!=db{R=bd
goto c
}
dc=Fn37983(m,be,bf,Q)
a=m.M
R=base.B2i32(dc==0)
c:bg=R
P:if bg!=0{goto Q
}
l=c+40
bh=9404057
*_i32(a,uint32(l))=bh
de=Fn37997(m,bh)
a=m.M
*_i32(a,uint32(l)+4)=de
bi=0
S= *_i32(a,uint32(b)+4)
df= *_i32(a,uint32(l)+4)
if S!=df{U=bi
goto d
}
if S==0{goto R
}
bj= *_i32(a,uint32(b))
T=S-1
dg=int32(*_u8(a,uint32(bj+T)))
bk= *_i32(a,uint32(l))
dh=int32(*_u8(a,uint32(bk+T)))
if dg!=dh{U=bi
goto d
}
di=Fn37983(m,bj,bk,T)
a=m.M
U=base.B2i32(di==0)
d:bl=U
S:if bl!=0{goto T
}
n=c+40
bm=9397541
*_i32(a,uint32(n))=bm
dk=Fn37997(m,bm)
a=m.M
*_i32(a,uint32(n)+4)=dk
bn=0
V= *_i32(a,uint32(b)+4)
dl= *_i32(a,uint32(n)+4)
if V!=dl{X=bn
goto e
}
if V==0{goto U
}
bo= *_i32(a,uint32(b))
W=V-1
dm=int32(*_u8(a,uint32(bo+W)))
bp= *_i32(a,uint32(n))
dn=int32(*_u8(a,uint32(bp+W)))
if dm!=dn{X=bn
goto e
}
do=Fn37983(m,bo,bp,W)
a=m.M
X=base.B2i32(do==0)
e:bq=X
V:if bq!=0{goto W
}
o=c+40
br=9397551
*_i32(a,uint32(o))=br
dq=Fn37997(m,br)
a=m.M
*_i32(a,uint32(o)+4)=dq
bs=0
Y= *_i32(a,uint32(b)+4)
dr= *_i32(a,uint32(o)+4)
if Y!=dr{aa=bs
goto f
}
if Y==0{goto X
}
bt= *_i32(a,uint32(b))
Z=Y-1
ds=int32(*_u8(a,uint32(bt+Z)))
bu= *_i32(a,uint32(o))
dt=int32(*_u8(a,uint32(bu+Z)))
if ds!=dt{aa=bs
goto f
}
du=Fn37983(m,bt,bu,Z)
a=m.M
aa=base.B2i32(du==0)
f:bv=aa
Y:if bv!=0{goto Z
}
p=c+40
bx=9397531
*_i32(a,uint32(p))=bx
dw=Fn37997(m,bx)
a=m.M
*_i32(a,uint32(p)+4)=dw
by=0
ab= *_i32(a,uint32(b)+4)
dx= *_i32(a,uint32(p)+4)
if ab!=dx{ad=by
goto g
}
if ab==0{goto aa
}
bz= *_i32(a,uint32(b))
ac=ab-1
dy=int32(*_u8(a,uint32(bz+ac)))
bA= *_i32(a,uint32(p))
dz=int32(*_u8(a,uint32(bA+ac)))
if dy!=dz{ad=by
goto g
}
dA=Fn37983(m,bz,bA,ac)
a=m.M
ad=base.B2i32(dA==0)
g:bB=ad
ab:if bB!=0{goto ac
}
q=c+40
bD=9397507
*_i32(a,uint32(q))=bD
dC=Fn37997(m,bD)
a=m.M
*_i32(a,uint32(q)+4)=dC
bE=0
ae= *_i32(a,uint32(b)+4)
dD= *_i32(a,uint32(q)+4)
if ae!=dD{ag=bE
goto h
}
if ae==0{goto ad
}
bF= *_i32(a,uint32(b))
af=ae-1
dE=int32(*_u8(a,uint32(bF+af)))
bG= *_i32(a,uint32(q))
dF=int32(*_u8(a,uint32(bG+af)))
if dE!=dF{ag=bE
goto h
}
dG=Fn37983(m,bF,bG,af)
a=m.M
ag=base.B2i32(dG==0)
h:bH=ag
ae:if bH!=0{goto af
}
r=c+40
bI=9284437
*_i32(a,uint32(r))=bI
dI=Fn37997(m,bI)
a=m.M
*_i32(a,uint32(r)+4)=dI
bJ=0
ah= *_i32(a,uint32(b)+4)
dJ= *_i32(a,uint32(r)+4)
if ah!=dJ{aj=bJ
goto i
}
if ah==0{goto ag
}
bK= *_i32(a,uint32(b))
ai=ah-1
dK=int32(*_u8(a,uint32(bK+ai)))
bL= *_i32(a,uint32(r))
dL=int32(*_u8(a,uint32(bL+ai)))
if dK!=dL{aj=bJ
goto i
}
dM=Fn37983(m,bK,bL,ai)
a=m.M
aj=base.B2i32(dM==0)
i:bM=aj
ah:if bM!=0{goto ai
}
s=c+40
bN=8395969
*_i32(a,uint32(s))=bN
dO=Fn37997(m,bN)
a=m.M
*_i32(a,uint32(s)+4)=dO
bO=0
ak= *_i32(a,uint32(b)+4)
dP= *_i32(a,uint32(s)+4)
if ak!=dP{am=bO
goto j
}
if ak==0{goto aj
}
bP= *_i32(a,uint32(b))
al=ak-1
dQ=int32(*_u8(a,uint32(bP+al)))
bQ= *_i32(a,uint32(s))
dR=int32(*_u8(a,uint32(bQ+al)))
if dQ!=dR{am=bO
goto j
}
dS=Fn37983(m,bP,bQ,al)
a=m.M
am=base.B2i32(dS==0)
j:bR=am
ak:if bR!=0{goto al
}
t=c+40
bS=8860268
*_i32(a,uint32(t))=bS
dU=Fn37997(m,bS)
a=m.M
*_i32(a,uint32(t)+4)=dU
bT=0
an= *_i32(a,uint32(b)+4)
dV= *_i32(a,uint32(t)+4)
if an!=dV{ap=bT
goto k
}
if an==0{goto am
}
bU= *_i32(a,uint32(b))
ao=an-1
dW=int32(*_u8(a,uint32(bU+ao)))
bV= *_i32(a,uint32(t))
dX=int32(*_u8(a,uint32(bV+ao)))
if dW!=dX{ap=bT
goto k
}
dY=Fn37983(m,bU,bV,ao)
a=m.M
ap=base.B2i32(dY==0)
k:bW=ap
an:if bW!=0{goto ao
}
u=c+40
bX=8547360
*_i32(a,uint32(u))=bX
d0=Fn37997(m,bX)
a=m.M
*_i32(a,uint32(u)+4)=d0
bY=0
aq= *_i32(a,uint32(b)+4)
d1= *_i32(a,uint32(u)+4)
if aq!=d1{as=bY
goto l
}
if aq==0{goto ap
}
bZ= *_i32(a,uint32(b))
ar=aq-1
d2=int32(*_u8(a,uint32(bZ+ar)))
b0= *_i32(a,uint32(u))
d3=int32(*_u8(a,uint32(b0+ar)))
if d2!=d3{as=bY
goto l
}
d4=Fn37983(m,bZ,b0,ar)
a=m.M
as=base.B2i32(d4==0)
l:b1=as
aq:if b1!=0{goto ar
}
v=c+40
b2=8942038
*_i32(a,uint32(v))=b2
d6=Fn37997(m,b2)
a=m.M
*_i32(a,uint32(v)+4)=d6
b3=0
at= *_i32(a,uint32(b)+4)
d7= *_i32(a,uint32(v)+4)
if at!=d7{av=b3
goto m
}
if at==0{goto as
}
b4= *_i32(a,uint32(b))
au=at-1
d8=int32(*_u8(a,uint32(b4+au)))
b5= *_i32(a,uint32(v))
d9=int32(*_u8(a,uint32(b5+au)))
if d8!=d9{av=b3
goto m
}
ea=Fn37983(m,b4,b5,au)
a=m.M
av=base.B2i32(ea==0)
m:b6=av
at:if b6!=0{goto au
}
w=c+40
b7=9179664
*_i32(a,uint32(w))=b7
ec=Fn37997(m,b7)
a=m.M
*_i32(a,uint32(w)+4)=ec
b8=0
aw= *_i32(a,uint32(b)+4)
ed= *_i32(a,uint32(w)+4)
if aw!=ed{ay=b8
goto n
}
if aw==0{goto av
}
b9= *_i32(a,uint32(b))
ax=aw-1
ee=int32(*_u8(a,uint32(b9+ax)))
ca= *_i32(a,uint32(w))
ef=int32(*_u8(a,uint32(ca+ax)))
if ee!=ef{ay=b8
goto n
}
eg=Fn37983(m,b9,ca,ax)
a=m.M
ay=base.B2i32(eg==0)
n:cb=ay
aw:if cb!=0{goto ax
}
x=c+40
cc=9271603
*_i32(a,uint32(x))=cc
ei=Fn37997(m,cc)
a=m.M
*_i32(a,uint32(x)+4)=ei
cd=0
az= *_i32(a,uint32(b)+4)
ej= *_i32(a,uint32(x)+4)
if az!=ej{aB=cd
goto o
}
if az==0{goto ay
}
ce= *_i32(a,uint32(b))
aA=az-1
ek=int32(*_u8(a,uint32(ce+aA)))
cf= *_i32(a,uint32(x))
el=int32(*_u8(a,uint32(cf+aA)))
if ek!=el{aB=cd
goto o
}
em=Fn37983(m,ce,cf,aA)
a=m.M
aB=base.B2i32(em==0)
o:cg=aB
az:if cg!=0{goto aA
}
y=c+40
ch=8683814
*_i32(a,uint32(y))=ch
eo=Fn37997(m,ch)
a=m.M
*_i32(a,uint32(y)+4)=eo
ci=0
aC= *_i32(a,uint32(b)+4)
ep= *_i32(a,uint32(y)+4)
if aC!=ep{aE=ci
goto p
}
if aC==0{goto aB
}
cj= *_i32(a,uint32(b))
aD=aC-1
eq=int32(*_u8(a,uint32(cj+aD)))
ck= *_i32(a,uint32(y))
er=int32(*_u8(a,uint32(ck+aD)))
if eq!=er{aE=ci
goto p
}
es=Fn37983(m,cj,ck,aD)
a=m.M
aE=base.B2i32(es==0)
p:cl=aE
aC:if cl!=0{goto aD
}
z=c+40
cm=9005898
*_i32(a,uint32(z))=cm
eu=Fn37997(m,cm)
a=m.M
*_i32(a,uint32(z)+4)=eu
cn=0
aF= *_i32(a,uint32(b)+4)
ev= *_i32(a,uint32(z)+4)
if aF!=ev{aH=cn
goto q
}
if aF==0{goto aE
}
co= *_i32(a,uint32(b))
aG=aF-1
ew=int32(*_u8(a,uint32(co+aG)))
cp= *_i32(a,uint32(z))
ex=int32(*_u8(a,uint32(cp+aG)))
if ew!=ex{aH=cn
goto q
}
ey=Fn37983(m,co,cp,aG)
a=m.M
aH=base.B2i32(ey==0)
q:cq=aH
aF:if cq!=0{goto aG
}
A=c+40
cr=9397521
*_i32(a,uint32(A))=cr
eA=Fn37997(m,cr)
a=m.M
*_i32(a,uint32(A)+4)=eA
cs=0
aI= *_i32(a,uint32(b)+4)
eB= *_i32(a,uint32(A)+4)
if aI!=eB{aK=cs
goto r
}
if aI==0{goto aH
}
ct= *_i32(a,uint32(b))
aJ=aI-1
eC=int32(*_u8(a,uint32(ct+aJ)))
cu= *_i32(a,uint32(A))
eD=int32(*_u8(a,uint32(cu+aJ)))
if eC!=eD{aK=cs
goto r
}
eE=Fn37983(m,ct,cu,aJ)
a=m.M
aK=base.B2i32(eE==0)
r:cv=aK
aI:if cv!=0{goto aJ
}
B=c+40
cw=9404045
*_i32(a,uint32(B))=cw
eG=Fn37997(m,cw)
a=m.M
*_i32(a,uint32(B)+4)=eG
cx=0
aL= *_i32(a,uint32(b)+4)
eH= *_i32(a,uint32(B)+4)
if aL!=eH{aN=cx
goto s
}
if aL==0{goto aK
}
cy= *_i32(a,uint32(b))
aM=aL-1
eI=int32(*_u8(a,uint32(cy+aM)))
cz= *_i32(a,uint32(B))
eJ=int32(*_u8(a,uint32(cz+aM)))
if eI!=eJ{aN=cx
goto s
}
eK=Fn37983(m,cy,cz,aM)
a=m.M
aN=base.B2i32(eK==0)
s:cA=aN
aL:if cA!=0{goto aM
}
C=c+40
cB=8783749
*_i32(a,uint32(C))=cB
eM=Fn37997(m,cB)
a=m.M
*_i32(a,uint32(C)+4)=eM
cC=0
aO= *_i32(a,uint32(b)+4)
eN= *_i32(a,uint32(C)+4)
if aO!=eN{aQ=cC
goto t
}
if aO==0{goto aN
}
cD= *_i32(a,uint32(b))
aP=aO-1
eO=int32(*_u8(a,uint32(cD+aP)))
cE= *_i32(a,uint32(C))
eP=int32(*_u8(a,uint32(cE+aP)))
if eO!=eP{aQ=cC
goto t
}
eQ=Fn37983(m,cD,cE,aP)
a=m.M
aQ=base.B2i32(eQ==0)
t:cF=aQ
aO:if cF!=0{goto aP
}
D=c+40
cG=9179512
*_i32(a,uint32(D))=cG
eS=Fn37997(m,cG)
a=m.M
*_i32(a,uint32(D)+4)=eS
cH=0
aR= *_i32(a,uint32(b)+4)
eT= *_i32(a,uint32(D)+4)
if aR!=eT{aT=cH
goto u
}
if aR==0{goto aQ
}
cI= *_i32(a,uint32(b))
aS=aR-1
eU=int32(*_u8(a,uint32(cI+aS)))
cJ= *_i32(a,uint32(D))
eV=int32(*_u8(a,uint32(cJ+aS)))
if eU!=eV{aT=cH
goto u
}
eW=Fn37983(m,cI,cJ,aS)
a=m.M
aT=base.B2i32(eW==0)
u:cK=aT
aR:if cK!=0{goto aS
}
cZ=base.F64_convert_i32_s(d)
E= *_i64(a,uint32(b))
if l2== -1{goto aT
}
*_i64(a,uint32(c)+16)=E
*_i64(a,uint32(c)+24)=E
cQ=c+16
cR=0
e1=m.G0
f=e1-48
m.G0=f
cX=0
*_i64(a,uint32(f)+16)=cX
*_i32(a,uint32(f)+8)=cR
*_i64(a,uint32(f)+24)=cX
*_u16(a,uint32(f)+40)=uint16(cR)
cS=9844351
*_i32(a,uint32(f)+36)=cS
*_i32(a,uint32(f)+32)=cS
e2= *_i32(a,uint32(cQ))
cT= *_i32(a,uint32(cQ)+4)
ff=Fn32386(m,f+8,e2,cT,f+4)
a=m.M
e3= *_i32(a,uint32(f)+4)
if e3!=cT{goto aU
}
aV:m.G0=f+48
fg= *_f64(a,uint32(l0))
fh=Fn37887(m,ff,cZ)
a=m.M
*_f64(a,uint32(l0))=base.F64_mul(fg,fh)
a:m.G0=c+48
m.G0=b- -64
return
v:c0= *_i32(a,uint32(l1))
N=c0
d=1
O=i
goto b
x:aW=1
aX=g+aW
if i!=aX{g=aX
goto w
}
N=aV
d=aW
O=i
goto b
y:G=aY
goto z
A:a0=g
goto B
C:a2=a0
goto D
E:a3=I
goto F
G:L=a3
goto H
I:a6=J
goto J
K:a8=a6
goto L
M: *_i32(a,uint32(l3))=3
goto N
O:bg=1
goto P
Q:dd= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=dd+l2*d
goto a
R:bl=1
goto S
T:dj= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=dj+l2*d<<1
goto a
U:bq=1
goto V
W:dp= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=dp+l2*d*3
goto a
X:bv=1
goto Y
Z:dv= *_i32(a,uint32(l0)+28)
bw=l2*d
*_i32(a,uint32(l0)+28)=dv+bw*3
e6= *_f64(a,uint32(l0)+8)
e7=Fn37887(m,float64(1728),base.F64_convert_i32_s(bw))
a=m.M
*_f64(a,uint32(l0)+8)=base.F64_mul(e6,e7)
goto a
aa:bB=1
goto ab
ac:dB= *_i32(a,uint32(l0)+28)
bC=l2*d
*_i32(a,uint32(l0)+28)=dB+bC*3
e8= *_f64(a,uint32(l0))
cY=base.F64_convert_i32_s(bC)
e9=Fn37887(m,float64(231),cY)
a=m.M
*_f64(a,uint32(l0))=base.F64_mul(e8,e9)
fa= *_f64(a,uint32(l0)+8)
fb=Fn37887(m,float64(1728),cY)
a=m.M
*_f64(a,uint32(l0)+8)=base.F64_mul(fa,fb)
goto a
ad:bH=1
goto ae
af:dH= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=dH+l2*d
goto a
ag:bM=1
goto ah
ai:dN= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=dN+l2*d
goto a
aj:bR=1
goto ak
al:dT= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=dT+l2*d
goto a
am:bW=1
goto an
ao:dZ= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=dZ+l2*d
goto a
ap:b1=1
goto aq
ar:d5= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=d5+l2*d
goto a
as:b6=1
goto at
au:eb= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=eb+l2*d
goto a
av:cb=1
goto aw
ax:eh= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=eh+l2*d
goto a
ay:cg=1
goto az
aA:en= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=en+l2*d
goto a
aB:cl=1
goto aC
aD:et= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=et+l2*d
goto a
aE:cq=1
goto aF
aG:ez= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+68)=ez+l2*d
goto a
aH:cv=1
goto aI
aJ:eF= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=eF+l2*d
goto a
aK:cA=1
goto aL
aM:eL= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=eL+l2*d
goto a
aN:cF=1
goto aO
aP:eR= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+80)=eR+l2*d
goto a
aQ:cK=1
goto aR
aS:eX= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=eX+l2*d
goto a
aT: *_i64(a,uint32(c)+8)=E
*_i64(a,uint32(c)+32)=E
cL=8
cM=c+cL
cN=0
eY=m.G0
e=eY-48
m.G0=e
cW=0
*_i64(a,uint32(e)+16)=cW
*_i32(a,uint32(e)+8)=cN
*_i64(a,uint32(e)+24)=cW
*_u16(a,uint32(e)+40)=uint16(cN)
cO=9844351
*_i32(a,uint32(e)+36)=cO
*_i32(a,uint32(e)+32)=cO
eZ= *_i32(a,uint32(cM))
cP= *_i32(a,uint32(cM)+4)
fc=Fn32386(m,e+cL,eZ,cP,e+4)
a=m.M
e0= *_i32(a,uint32(e)+4)
if e0!=cP{goto aW
}
aX:m.G0=e+48
fd= *_f64(a,uint32(l0)+8)
fe=Fn37887(m,fc,cZ)
a=m.M
*_f64(a,uint32(l0)+8)=base.F64_mul(fd,fe)
goto a
aW: *_i32(a,uint32(l3))=3
goto aX
aU: *_i32(a,uint32(l3))=3
goto aV
}
func Fn34095(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var av,b,J,K,u,L,N,v,O,P,aw,ax,ay,w,Q,az int32
var R,aA,aB,aC,aD,j,aE,x,S,aF,y,aG,T,aH,U,V int32
var aI,aJ,aK,aL,z,aM,aN,aO,aP,aQ,aR,aS,aT,W,X,aU int32
var aV,aW,A,Y,aX,o,aY,p,aZ,Z,B,aa,C,a0,a1,a2 int32
var ab,D,ac,a3,E,ad,a4,a5,a6,F,a7,n,a8,ae,a9,af int32
var ba,ag,G,bb,H,ah,bc,ai,bd,be,aj,bf,ak,bg,al,am int32
var an,c,bh,bi,bj,bk,e,bl,bm,bn,ao,h,q,bo,bp,bq int32
var br,bs,k,r,ap,bt,bu,bv,bw,bx,by,bz,bA,bB,d,bC int32
var f,bD,bE,bF,aq,i,s,bG,bH,bI,bJ,bK,l,t,ar,bL int32
var bM,bN,bO,bP,bQ,bR,bS,bT,bU,as,bV,bW,bX,bY,g,bZ int32
var at,b0,b1,au,I,b2,b3,b4,b5 int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aA,aC,aI,aK,bu,bw,bM,bO,bR,bT,bV,bX,b0,b2,b4
av=m.G0
b=av-336
m.G0=b
J=2
*_u16(a,uint32(b)+276)=uint16(J)
K=26254004
*_i32(a,uint32(b)+272)=K
*_u16(a,uint32(b)+212)=uint16(J)
*_i32(a,uint32(b)+208)=K
if l3!=0{goto o
}
u=25891552
p:L=68
N=l0+L
v=1
q:O=int32(*_u16(a,uint32(b)+276))
if O&1!=0{goto r
}
ay= *_i32(a,uint32(b)+280)
w=base.I32_extend16_s(O)
if w<0{goto s
}
Q=w>>5
t:if Q==0{goto e
}
az=w&30
*_u16(a,uint32(b)+276)=uint16(az)
e:R=v&1
if R!=0{goto u
}
aC=Fn35502(m,b+272,25891632,0,-1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+4)=25891632
v:j=Fn35514(m,b+144,l1+L)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
x=0
S=Fn34401(m,b- -64,9844351,x,x,x)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
y=Fn35579(m,j,S)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
T=0
aH= *_i32(a,uint32(y)+8)
U=int32(*_i16(a,uint32(y)+4))
if U<T{goto w
}
V=U>>5
x:aI=Fn35560(m,b+272,y,T,V)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn34397(m,S)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
z=0
*_i32(a,uint32(b)+140)=z
aM= *_i32(a,uint32(l0)+264)
*_i32(a,uint32(b)+116)=z
*_i32(a,uint32(b)+68)=40
*_i32(a,uint32(b)+64)=b+73
*_u16(a,uint32(b)+72)=uint16(z)
aN=Fn34276(m,b- -64,b+272,b+140)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(aN))
Fn34739(m,b+128,aM,aP,b+140)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=int32(*_u8(a,uint32(b)+72))
if aR!=0{goto y
}
z:W= *_i32(a,uint32(b)+140)
if 0<W{goto b
}
if W== -127{goto b
}
X=int32(*_u16(a,uint32(b)+148))
if X&1!=0{goto A
}
aW= *_i32(a,uint32(b)+152)
A=base.I32_extend16_s(X)
if A<0{goto B
}
Y=A>>5
C:if Y==0{goto f
}
aX=A&30
*_u16(a,uint32(b)+148)=uint16(aX)
f:o=b+128
aY=m.G0
p=aY-16
m.G0=p
Fn35368(m,28250380)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Z= *_i32(a,uint32(o)+8)
if Z!=0{F=Z
goto g
}
B=0
*_i32(a,uint32(p)+12)=B
aa= *_i32(a,uint32(o)+4)
C=p+12
if C==B{goto D
}
a0= *_i32(a,uint32(C))
if a0<=0{goto E
}
ab=B
F:D=ab
h:ac=Fn34278(m,36)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if ac!=0{goto G
}
*_i32(a,uint32(o)+8)=0
a5=Fn34393(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
F=a5
g:a7= *(*int32)(unsafe.Add(a,_consts[187]))
Fn37808(m,a7)
a=m.M
m.G0=p+16
n=Fn34463(m,F,j)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ae=int32(*_u16(a,uint32(l0)+72))
if ae&1!=0{goto H
}
af=int32(*_u16(a,uint32(n)+4))
if af&1!=0{goto b
}
ba= *_i32(a,uint32(l0)+76)
ag=base.I32_extend16_s(ae)
if ag<0{goto I
}
G=ag>>5
J:bb= *_i32(a,uint32(n)+8)
H=base.I32_extend16_s(af)
if H<0{goto K
}
ah=H>>5
L:if G!=ah{goto b
}
bc= *_i32(a,uint32(n)+16)
if H&2!=0{goto M
}
ai=bc
N:bd= *_i32(a,uint32(N)+16)
be=int32(*_u16(a,uint32(N)+4))
if be&2!=0{goto O
}
aj=bd
P:bf=Fn37983(m,aj,ai,G<<1)
a=m.M
if base.B2i32(bf==0)==0{goto b
}
Q:ak=0
*_i32(a,uint32(b)+140)=ak
bg= *_i32(a,uint32(l2)+8)
al=int32(*_i16(a,uint32(l2)+4))
if al<ak{goto R
}
am=al>>5
S:if am!=0{goto T
}
d=b- -64
bC=m.G0
f=bC-16
m.G0=f
*_i32(a,uint32(f)+12)=0
bD= *_i32(a,uint32(b+128)+4)
bE=Fn35656(m,bD,1,f+12,b+140)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(f)+8)=bE
aq=8
i= *_i32(a,uint32(f)+12)
*_u16(a,uint32(d)+4)=uint16(aq)
*_i32(a,uint32(d))=26254004
s= *_i32(a,uint32(f+aq))
if s==0{goto U
}
if i< -1{goto c
}
if 0&base.B2i32(i== -1)!=0{goto c
}
if i== -1{goto V
}
bH=int32(*_u16(a,uint32(s+i<<1)))
if bH!=0{goto c
}
l=i
t=8
i:if l<=1023{goto W
}
*_i32(a,uint32(d)+8)=l
ar=t| -32
X: *_i32(a,uint32(d)+16)=s
*_u16(a,uint32(d)+4)=uint16(ar)
*_i32(a,uint32(d)+12)=l+1
j:bL= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+4)=bL
m.G0=f+16
bM=Fn35529(m,b+208,b- -64)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn35521(m,b- -64)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(b)+140)
if bQ<=0{goto k
}
b:bR=Fn34737(m,b+128)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn35521(m,j)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
as=0
if R!=0{v=as
goto q
}
I=as
l:b2=Fn35521(m,b+208)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=Fn35521(m,b+272)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
m.G0=b+336
return I
o:u=25891584
goto p
Y:bV=Fn34737(m,b+128)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn35521(m,j)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
g=Fn34278(m,84)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if g==0{goto Z
}
at=2
*_u16(a,uint32(g)+8)=uint16(at)
*_i64(a,uint32(g)+72)=0
*_i32(a,uint32(g))=at
*_i32(a,uint32(g)+4)=26254004
b0=Fn35527(m,g+4,b+208)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if v&1!=0{goto aa
}
au=l3
ab: *_i32(a,uint32(g)+68)=au
I=g
goto l
r:P=b+272
aw=int32(*_u8(a,uint32(P)+4))
if aw&1!=0{goto ac
}
ad:goto e
ac:ax=2
*_u16(a,uint32(P)+4)=uint16(ax)
goto ad
s:Q=ay
goto t
u:aA=Fn35502(m,b+272,u,0,-1)
a=m.M
aB=m.ExcPending
if aB==0{*_i32(a,uint32(b))=u
goto v
}
a:return 0
w:V=aH
goto x
y:aS= *_i32(a,uint32(b)+64)
Fn34280(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto z
k:goto Y
A:aU=int32(*_u8(a,uint32(j)+4))
if aU&1!=0{goto ae
}
af:goto f
ae:aV=2
*_u16(a,uint32(j)+4)=uint16(aV)
goto af
B:Y=aW
goto C
D:D=0
goto h
E:if aa!=0{a1= *_i32(a,uint32(aa)+4)
a2= *_i32(a,uint32(a1))
ab=a2
goto F
}
*_i32(a,uint32(C))=1
D=0
goto h
G:E=0
ad=Fn34401(m,ac,D,E,E,E)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(o)+8)=ad
F=ad
goto g
H:a9=int32(*_u16(a,uint32(n)+4))
if a9&1!=0{goto Q
}
goto b
I:G=ba
goto J
K:ah=bb
goto L
M:ai=n+6
goto N
O:aj=l0+74
goto P
R:am=bg
goto S
T:an=0
*_i32(a,uint32(b)+60)=an
*_i32(a,uint32(b)+12)=40
*_i32(a,uint32(b)+8)=b+17
*_u16(a,uint32(b)+16)=uint16(an)
c=b- -64
bh=Fn34276(m,b+8,l2,b+140)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(bh))
bk=m.G0
e=bk-16
m.G0=e
*_i32(a,uint32(e)+12)=0
bl= *_i32(a,uint32(b+128)+4)
bm=Fn35668(m,bl,bj,e+12,b+140)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(e)+8)=bm
ao=8
h= *_i32(a,uint32(e)+12)
*_u16(a,uint32(c)+4)=uint16(ao)
*_i32(a,uint32(c))=26254004
q= *_i32(a,uint32(e+ao))
if q==0{goto ag
}
if h< -1{goto d
}
if 0&base.B2i32(h== -1)!=0{goto d
}
if h== -1{goto ah
}
bp=int32(*_u16(a,uint32(q+h<<1)))
if bp!=0{goto d
}
k=h
r=8
m:if k<=1023{goto ai
}
*_i32(a,uint32(c)+8)=k
ap=r| -32
aj: *_i32(a,uint32(c)+16)=q
*_u16(a,uint32(c)+4)=uint16(ap)
*_i32(a,uint32(c)+12)=k+1
n:bt= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+4)=bt
m.G0=e+16
bu=Fn35529(m,b+208,b- -64)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn35521(m,b- -64)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=int32(*_u8(a,uint32(b)+16))
if by!=0{goto ak
}
al:bB= *_i32(a,uint32(b)+140)
if 0<bB{goto b
}
goto k
ag:bo=2
*_u16(a,uint32(c)+4)=uint16(bo)
goto n
ah:if h!= -1{k=h
r=8
goto m
}
br=Fn35766(m,q)
a=m.M
bs=int32(*_u16(a,uint32(c)+4))
k=br
r=bs
goto m
d:bq=1
*_u16(a,uint32(c)+4)=uint16(bq)
*_i64(a,uint32(c)+12)=0
goto n
ai:ap=r&31|k<<5
goto aj
ak:bz= *_i32(a,uint32(b)+8)
Fn34280(m,bz)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto al
U:bG=2
*_u16(a,uint32(d)+4)=uint16(bG)
goto j
V:if i!= -1{l=i
t=8
goto i
}
bJ=Fn35766(m,s)
a=m.M
bK=int32(*_u16(a,uint32(d)+4))
l=bJ
t=bK
goto i
c:bI=1
*_u16(a,uint32(d)+4)=uint16(bI)
*_i64(a,uint32(d)+12)=0
goto j
W:ar=t&31|l<<5
goto X
Z:I=0
goto l
aa:au=0
goto ab
}
func Fn35164(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var ap,cE,z,b,cF,f,e,D,bn,bo,cG,cH,cI,cJ,bp,bq int32
var aq,cK,cL,cM,E,br,bs,bt,cN,cO,ar,A,B,T,U,bu int32
var bv,V,g,h,W,bw,bx,by,as,at,bz,N,O,bA,v,bB int32
var w,au,cP,bC,bD,cQ,av,cR,aw,ax,cS,X,Y,bE,r,F int32
var cT,P,bF,x,s,ay,bG,G,j,H,cU,cV,k,bH,Z,bI int32
var cW,az,cX,bJ,cY,C,aA,bK,bL,bM,bN,t,i,y,aa,aB int32
var aC,aD,cZ,aE,aF,ab,aG,aH,aI,aJ,aK,c0,aL,aM,aN,ac int32
var aO,ad,ae,af,ag,I,Q,l,bO,bP,aP,bQ,aQ,c1,aR,bR int32
var bS,bT,bU,bV,bW,n,bX,o,c2,bY,c3,bZ,c4,b0,c5,b1 int32
var c6,b2,c7,b3,c8,b4,c9,ah,b5,aS,b6,b7,b8,J,K,b9 int32
var da,aT,ca,db,dc,dd,cb,aU,aV,cc,cd,aW,aX,ce,de,cf int32
var cg,ch,aY,ci,df,R,dg,c,d,dh,ai,di,cj,dj,aZ,ck int32
var dk,dl,dm,dn,cl,do,dp,aj,ak,L,a0,a1,a2,a3,dq,a4 int32
var a5,al,a6,a7,a8,a9,ba,dr,bb,bc,bd,am,be,bf,bg,bh int32
var bi,S,an,u,cm,cn,bj,co,bk,ds,bl,cp,cq,cr,cs,ct int32
var cu,p,cv,q,dt,cw,du,cx,dv,cy,dw,cz,dx,cA,dy,cB int32
var dz,cC,dA,ao,cD,bm int32
_=cS
ap=0
cE=m.G0
z=cE-16
m.G0=z
*_u8(a,uint32(l0)+67)=uint8(ap)
b= *_i32(a,uint32(l1)+224)
if b!=0{goto z
}
A:dg=int32(*_u8(a,uint32(l0)+29))
if dg&128==0{goto b
}
if 65536<=uint32(l2){goto B
}
if 40870<=uint32(l2){goto C
}
if uint32(l2)<1106{goto b
}
if uint32(l2)<7743{goto D
}
if l2==7743{goto b
}
if 8208<=uint32(l2){goto m
}
c= -7744
d=26243408
a:dh= *_i32(a,uint32(d)+8)
ai=dh+(c+l2)-1687218
di=base.I32_div_u_s(ai,int32(12600))
cj=127
dj=di-cj
*_u8(a,uint32(z)+12)=uint8(dj)
aZ=10
ck=base.I32_div_u_s(ai,aZ)
dk=base.I32_rem_u_s(ck,int32(126))
dl=dk-cj
*_u8(a,uint32(z)+14)=uint8(dl)
dm=base.I32_div_u_s(ai,int32(1260))
dn=base.I32_rem_u_s(dm,aZ)
cl=48
do=dn|cl
*_u8(a,uint32(z)+13)=uint8(do)
dp=ai-ck*aZ|cl
*_u8(a,uint32(z)+15)=uint8(dp)
aj=z+12
ak=4
L= *_i32(a,uint32(l5))
if l7==0{goto n
}
a0= *_i32(a,uint32(l7))
if a0==0{goto n
}
if uint32(L)<uint32(l6){goto E
}
bf=aj
bg=L
bh=ak
bi=a0
o: *_i32(a,uint32(l7))=bi
S=bf
an=bg
u=bh
h: *_i32(a,uint32(l5))=an
if 0<u{goto F
}
G:bm=ap
p:m.G0=z+16
return bm
z:cF=m.G0
f=cF-48
m.G0=f
e=0
*_i32(a,uint32(f)+12)=e
D= *_i32(a,uint32(l3))
bn=int32(*_i8(a,uint32(l0)+35))
if b==e{G=e
goto d
}
bo=l2>>10
cG= *_i32(a,uint32(b)+44)
if cG<=bo{G=e
goto d
}
cH= *_i32(a,uint32(b)+60)
cI= *_i32(a,uint32(b)+52)
cJ= *_i32(a,uint32(b)+40)
bp=b+cJ
bq=3
aq=1
cK=int32(*_u16(a,uint32(bp+bo<<(uint(aq)%32))))
cL=int32(*_u16(a,uint32(bp+int32(uint32(l2)>>(uint(bq)%32))&126+cK<<(uint(aq)%32))))
cM=int32(*_u16(a,uint32(b+cI+cL<<(uint(bq)%32)+l2&15<<(uint(aq)%32))))
E= *_i32(a,uint32(b+cH+cM<<2))
if E==0{G=e
goto d
}
if uint32(E)<=2031615{goto H
}
if E&536870912!=0{G=e
goto d
}
if base.B2i32(bn==0)&(base.B2i32(uint32(E)<1073741824)&base.B2i32(uint32(l2-63744)<4294960896))&base.B2i32(uint32(l2-1114112)<4294836224)!=0{G=e
goto d
}
ay=E
bG=2
I:if ay== -2147483647{goto J
}
*_i32(a,uint32(f+12))=ay
G=bG
d:j=G
i:if 2<=j{goto K
}
if j<0{goto L
}
ci=0
if j!=1{R=ci
goto f
}
df=1
*_u8(a,uint32(l0)+67)=uint8(df)
R=ci
f:m.G0=f+48
if R!=0{bm=ap
goto p
}
goto A
c:if s!=0{ay=x
bG=s
goto I
}
j=0
goto i
M:if l9!=0{x=g
s=h
goto c
}
bF=A+B
if 19<bF{x=g
s=h
goto c
}
j= -2-bF
goto i
H:br=base.B2i32(bn==0)
bs=l2-63744
bt=l2-1114112
cN= *_i32(a,uint32(b)+24)
cO= *_i32(a,uint32(b)+20)
ar=E
A=e
B=e
T=e
U=e
N:bu=b+cO+ar<<1
bv=b+cN+ar<<2
V= *_i32(a,uint32(bv))
if V==0{g=T
h=U
goto j
}
if V&536870912!=0{g=T
h=U
goto j
}
if base.B2i32(uint32(V)<1073741824)&(br&(base.B2i32(uint32(bs)<4294960896)&base.B2i32(uint32(bt)<4294836224)))!=0{g=T
h=U
goto j
}
g=V
h=A+B+2
j:W=int32(*_u16(a,uint32(bu)))
if A<e{goto O
}
if(l4-D)>>1<=B{goto M
}
bx=1
by=D+B<<(uint(bx)%32)
as=A
at=B+bx
P:bz=2
N=bu+bz
O=int32(*_u16(a,uint32(by)))
bA=0
if uint32(W)<uint32(bz){r=bA
F=W
goto e
}
v=bA
bB=W
w=W
Q:if uint32(bB)<=4{goto R
}
aw=base.I32_div_s(v+w,int32(2))
ax=int32(*_u16(a,uint32(N+aw<<1)))
cS=base.B2i32(uint32(O&65535)<uint32(ax))
if uint32(O&65535)<uint32(ax){goto S
}
X=w
T:if uint32(O&65535)<uint32(ax){goto U
}
Y=aw
V:bE=X-Y
if 1<bE{v=Y
bB=bE
w=X
goto Q
}
r=Y
F=X
e:if F<=r{x=g
s=h
goto c
}
if r<0{x=g
s=h
goto c
}
cT=int32(*_u16(a,uint32(N+r<<1)))
if cT!=O&65535{x=g
s=h
goto c
}
P= *_i32(a,uint32(bv+4+r<<2))
if uint32(P)<16777216{ar=P
A=as
B=at
T=g
U=h
goto N
}
if P&536870912!=0{x=g
s=h
goto c
}
if base.B2i32(uint32(P)<1073741824)&base.B2i32(uint32(bs)<4294960896)&br&base.B2i32(uint32(bt)<4294836224)!=0{x=g
s=h
goto c
}
x=P
s=as+at+2
goto c
O:bw=1
by=e+A<<(uint(bw)%32)
as=A+bw
at=B
goto P
R:au=O&65535
cP=int32(*_u16(a,uint32(N+v<<1)))
if uint32(au)<=uint32(cP){r=v
F=w
goto e
}
bC=1
bD=v+bC
cQ=int32(*_u16(a,uint32(N+bD<<(uint(bC)%32))))
if uint32(au)<=uint32(cQ){goto W
}
av=v+2
if w<=av{goto q
}
cR=int32(*_u16(a,uint32(N+av<<1)))
if uint32(cR)<uint32(au){goto q
}
r=av
F=w
goto e
W:r=bD
F=w
goto e
q:r=v+3
F=w
goto e
S:X=aw
goto T
U:Y=v
goto V
J:j=1
goto i
K:H= *_i32(a,uint32(f)+12)
if H&520093696==16777216{goto X
}
Y: *_i32(a,uint32(l3))=D+j<<1-4
k=int32(uint32(H)>>24)&31
if uint32(k)<=3{goto Z
}
cY= *_i32(a,uint32(b)+32)
C=b+cY+H&16777215
r:aA= *_i32(a,uint32(l0)+52)
if aA==0{t=C
i=k
goto k
}
bK=1
if k!=bK{goto s
}
if aA<=1{goto s
}
bL=bK
bM=15
aa: *_i32(a,uint32(l0)+52)=bL
*_u8(a,uint32(f)+16)=uint8(bM)
bN=f+16|1
if C==bN{goto t
}
if k==0{goto t
}
base.MemoryCopy(m,bN,C,k)
t:t=f+16
i=k+1
k:y= *_i32(a,uint32(l5))
if l7==0{goto u
}
aa= *_i32(a,uint32(l7))
if aa==0{goto u
}
if i<=0{goto ab
}
if uint32(y)<uint32(l6){goto ac
}
ad=t
ae=y
af=i
ag=aa
l: *_i32(a,uint32(l7))=ag
I=ad
Q=ae
l=af
g: *_i32(a,uint32(l5))=Q
if 0<l{goto ad
}
ae:R=1
goto f
X:cU= *_i32(a,uint32(l0)+24)
cV=int32(*_u8(a,uint32(cU)+200))
if cV==219{R=0
goto f
}
goto Y
Z:bH=1
Z=f+16|bH
switch k-bH{case 0:bJ=Z
case 1:az=Z
goto v
case 2:goto af
default:C=Z
goto r
}
ag: *_u8(a,uint32(bJ))=uint8(H)
C=Z
goto r
v:cX=int32(uint32(H)>>8)
*_u8(a,uint32(az))=uint8(cX)
bJ=az+1
goto ag
af:bI=16
cW=int32(uint32(H)>>(uint(bI)%32))
*_u8(a,uint32(f)+17)=uint8(cW)
az=f+bI|2
goto v
s:if aA!=1{t=C
i=k
goto k
}
if uint32(k)<2{t=C
i=k
goto k
}
bL=2
bM=14
goto aa
ac:aH=t
aI=i
aJ=y
aK=aa
ah:c0=int32(*_u8(a,uint32(aH)))
*_u8(a,uint32(aJ))=uint8(c0)
*_i32(a,uint32(aK))=l8
aL=1
aM=aI-aL
aN=aK+4
ac=aJ+aL
aO=aH+aL
if uint32(aI)<2{ad=aO
ae=ac
af=aM
ag=aN
goto l
}
if uint32(ac)<uint32(l6){aH=aO
aI=aM
aJ=ac
aK=aN
goto ah
}
ad=aO
ae=ac
af=aM
ag=aN
goto l
u:if i<=0{goto ai
}
if uint32(l6)<=uint32(y){goto aj
}
aB=t
aC=i
aD=y
ak:cZ=int32(*_u8(a,uint32(aB)))
*_u8(a,uint32(aD))=uint8(cZ)
aE=1
aF=aC-aE
ab=aD+aE
aG=aB+aE
if uint32(aC)<2{I=aG
Q=ab
l=aF
goto g
}
if uint32(ab)<uint32(l6){aB=aG
aC=aF
aD=ab
goto ak
}
I=aG
Q=ab
l=aF
goto g
ab:ad=t
ae=y
af=i
ag=aa
goto l
ai:I=t
Q=y
l=i
goto g
aj:I=t
Q=y
l=i
goto g
ad:if l0==0{goto w
}
*_u8(a,uint32(l0)+63)=uint8(l)
bO=l0+76
bP=l&7
if bP==0{goto al
}
aP=I
bQ=bP
aQ=bO
am:c1=int32(*_u8(a,uint32(aP)))
*_u8(a,uint32(aQ))=uint8(c1)
aR=1
bR=aQ+aR
bS=aP+aR
bT=bQ-aR
if bT!=0{aP=bS
bQ=bT
aQ=bR
goto am
}
bU=bS
bV=bR
bW=l& -8
an:if uint32(l)<8{goto w
}
n=bU
bX=bW+8
o=bV
ao:c2=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(o))=uint8(c2)
bY=1
c3=int32(*_u8(a,uint32(n+bY)))
*_u8(a,uint32(o+bY))=uint8(c3)
bZ=2
c4=int32(*_u8(a,uint32(n+bZ)))
*_u8(a,uint32(o+bZ))=uint8(c4)
b0=3
c5=int32(*_u8(a,uint32(n+b0)))
*_u8(a,uint32(o+b0))=uint8(c5)
b1=4
c6=int32(*_u8(a,uint32(n+b1)))
*_u8(a,uint32(o+b1))=uint8(c6)
b2=5
c7=int32(*_u8(a,uint32(n+b2)))
*_u8(a,uint32(o+b2))=uint8(c7)
b3=6
c8=int32(*_u8(a,uint32(n+b3)))
*_u8(a,uint32(o+b3))=uint8(c8)
b4=7
c9=int32(*_u8(a,uint32(n+b4)))
*_u8(a,uint32(o+b4))=uint8(c9)
ah=8
b5=bX-ah
if ah<b5{n=n+ah
bX=b5
o=o+ah
goto ao
}
w: *_i32(a,uint32(l10))=15
goto ae
al:bU=I
bV=bO
bW=l
goto an
L: *_i32(a,uint32(l0)+180)=l2
aS= -2-j
if 4294967293<uint32(j){aY=D
goto x
}
b6=aS&3
b7=0
if uint32(j)<=4294967290{goto ap
}
cc=b7
cd=D
aq:aW=cc<<1+l0+184
aX=cd
ce=b6
ar:de=int32(*_u16(a,uint32(aX)))
*_u16(a,uint32(aW))=uint16(de)
cf=2
cg=aX+cf
ch=ce-1
if ch!=0{aW=aW+cf
aX=cg
ce=ch
goto ar
}
aY=cg
x: *_u8(a,uint32(l0)+253)=uint8(aS)
*_i32(a,uint32(l3))=aY
R=1
goto f
ap:b8=b7
J=l0+190
K=D
as:b9=6
da=int32(*_u16(a,uint32(K)))
*_u16(a,uint32(J-b9))=uint16(da)
aT=4
ca=2
db=int32(*_u16(a,uint32(K+ca)))
*_u16(a,uint32(J-aT))=uint16(db)
dc=int32(*_u16(a,uint32(K+aT)))
*_u16(a,uint32(J-ca))=uint16(dc)
dd=int32(*_u16(a,uint32(K+b9)))
*_u16(a,uint32(J))=uint16(dd)
cb=8
aU=K+cb
aV=b8+aT
if aS&-4!=aV{b8=aV
J=J+cb
K=aU
goto as
}
if b6==0{aY=aU
goto x
}
cc=aV
cd=aU
goto aq
b: *_i32(a,uint32(l10))=10
bm=l2
goto p
B:if 1114111<uint32(l2){goto b
}
c= -65536
d=26243360
goto a
m:if 4294963000<uint32(l2-63788){goto at
}
if uint32(l2)<9795{goto b
}
if uint32(l2)<11905{goto au
}
if 4294966265<uint32(l2-65072){goto av
}
if 4294966410<uint32(l2-16470){goto aw
}
if uint32(l2)<13851{goto b
}
if uint32(l2)<14616{goto ax
}
if 4294966592<uint32(l2-19575){goto ay
}
if uint32(l2)<16736{goto b
}
if uint32(l2)<17207{goto az
}
if 4294966854<uint32(l2-18759){goto aA
}
if uint32(l2)<17623{goto b
}
if uint32(l2)<17996{goto aB
}
if uint32(l2)<=65509{goto b
}
c= -65510
d=26243568
goto a
C:if 55295<uint32(l2){goto m
}
c= -40870
d=26243376
goto a
D:c= -1106
d=26243392
goto a
at:c= -59493
d=26243424
goto a
au:c= -9795
d=26243440
goto a
av:c= -64042
d=26243456
goto a
aw:c= -15585
d=26243472
goto a
ax:c= -13851
d=26243488
goto a
ay:c= -18872
d=26243504
goto a
az:c= -16736
d=26243520
goto a
aA:c= -18318
d=26243536
goto a
aB:c= -17623
d=26243552
goto a
E:a7=aj
a8=ak
a9=L
ba=a0
aC:dr=int32(*_u8(a,uint32(a7)))
*_u8(a,uint32(a9))=uint8(dr)
*_i32(a,uint32(ba))=l8
bb=1
bc=a8-bb
bd=ba+4
am=a9+bb
be=a7+bb
if uint32(a8)<2{bf=be
bg=am
bh=bc
bi=bd
goto o
}
if uint32(am)<uint32(l6){a7=be
a8=bc
a9=am
ba=bd
goto aC
}
bf=be
bg=am
bh=bc
bi=bd
goto o
n:if uint32(l6)<=uint32(L){goto aD
}
a1=aj
a2=ak
a3=L
aE:dq=int32(*_u8(a,uint32(a1)))
*_u8(a,uint32(a3))=uint8(dq)
a4=1
a5=a2-a4
al=a3+a4
a6=a1+a4
if uint32(a2)<2{S=a6
an=al
u=a5
goto h
}
if uint32(al)<uint32(l6){a1=a6
a2=a5
a3=al
goto aE
}
S=a6
an=al
u=a5
goto h
aD:S=aj
an=L
u=ak
goto h
F:if l0==0{goto y
}
*_u8(a,uint32(l0)+63)=uint8(u)
cm=l0+76
cn=u&7
if cn==0{goto aF
}
bj=S
co=cn
bk=cm
aG:ds=int32(*_u8(a,uint32(bj)))
*_u8(a,uint32(bk))=uint8(ds)
bl=1
cp=bk+bl
cq=bj+bl
cr=co-bl
if cr!=0{bj=cq
co=cr
bk=cp
goto aG
}
cs=cq
ct=cp
cu=u& -8
aH:if uint32(u)<8{goto y
}
p=cs
cv=cu+8
q=ct
aI:dt=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(q))=uint8(dt)
cw=1
du=int32(*_u8(a,uint32(p+cw)))
*_u8(a,uint32(q+cw))=uint8(du)
cx=2
dv=int32(*_u8(a,uint32(p+cx)))
*_u8(a,uint32(q+cx))=uint8(dv)
cy=3
dw=int32(*_u8(a,uint32(p+cy)))
*_u8(a,uint32(q+cy))=uint8(dw)
cz=4
dx=int32(*_u8(a,uint32(p+cz)))
*_u8(a,uint32(q+cz))=uint8(dx)
cA=5
dy=int32(*_u8(a,uint32(p+cA)))
*_u8(a,uint32(q+cA))=uint8(dy)
cB=6
dz=int32(*_u8(a,uint32(p+cB)))
*_u8(a,uint32(q+cB))=uint8(dz)
cC=7
dA=int32(*_u8(a,uint32(p+cC)))
*_u8(a,uint32(q+cC))=uint8(dA)
ao=8
cD=cv-ao
if ao<cD{p=p+ao
cv=cD
q=q+ao
goto aI
}
y: *_i32(a,uint32(l10))=15
goto G
aF:cs=S
ct=cm
cu=u
goto aH
}
func Fn35280(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a5,t,S,an,j,ao,ap,aq,ar,n,a6,T,y,a7,u,as int32
var a8,F,at,au,av,aw,U,ax,a9,v,o,p,g,ba,ay,V int32
var G,b,W,H,X,c,q,w,Y,Z,az,bb,aA,z,aB,bc int32
var aC,I,bd,aD,aE,aF,aG,aH,aI,J,aa,be,aJ,aK,ab,aL int32
var A,d,k,l,ac,aM,K,L,ad,r,aN,aO,aP,aQ,bf,aR int32
var ae,B,N,af,ag,aS,ah,aT,aU,x,C,O,P,e,aV,aW int32
var aX,bg,aY,Q,s,aZ,bh,bi,a0,a1,bj,a2,ai,D,aj,ak int32
var al,R,a3,bk,h,i,bl,a4,am,E,f int32
a5=m.G0
t=a5-16
m.G0=t
switch l2{case 0,3:j=l1
goto g
case 1:goto n
case 2,4:goto o
default:f= -1
}
b:m.G0=t+16
return f
j:g= *_i32(a,uint32(l0))
if 0<v{goto p
}
bf= *_i32(a,uint32(l0)+20)
if bf==0{goto q
}
*_i32(a,uint32(l0)+20)=0
aR=1
ae=v+aR
B=o-4
N=p-aR
r:if 0<=ae{h=N
i=B
goto c
}
if B<=0{h=N
i=B
goto c
}
af=ae
ag=N
aS=B
s:ah=1
aT=aS-ah
*_i32(a,uint32(t)+12)=aT
aU=int32(*_i8(a,uint32(aT+g)))
if 0<=aU{goto t
}
x=t+12
C=aU&255
if C&192!=128{goto a
}
O= *_i32(a,uint32(x))
if O<=0{goto a
}
P=O-1
e=int32(*_u8(a,uint32(g+P)))
if uint32((e+62)&255)<=50{goto u
}
if P<=0{goto a
}
if-65<base.I32_extend8_s(e){goto a
}
aY=C&63
Q=O-2
s=int32(*_u8(a,uint32(g+Q)))
if uint32((s+32)&255)<=20{goto v
}
if Q<=0{goto a
}
if-65<base.I32_extend8_s(s){goto a
}
a0=O-3
a1=int32(*_u8(a,uint32(g+a0)))
if 4<uint32((a1+16)&255){goto a
}
bj=int32(*_u8(a,uint32(int32(uint32(s)>>4))+uint32(_consts[188])))
a2=a1&7
if int32(uint32(bj)>>(uint(a2)%32))&1==0{goto a
}
*_i32(a,uint32(x))=a0
ai=s<<12&258048|a2<<18|(e<<6&4032|aY)
k:D=ai
h:if D<65536{aj=ah
ak= -1
goto l
}
if-1<=af{goto w
}
aj=2
ak= -2
l:al=ag+ak
R= *_i32(a,uint32(t)+12)
a3=af+aj
if 0<=a3{h=al
i=R
goto c
}
if 0<R{af=a3
ag=al
aS=R
goto s
}
h=al
i=R
c:bl= *_i32(a,uint32(l0)+12)
a4=bl
am=h
E=i
x: *_i32(a,uint32(l0)+8)=E
if 0<=a4{goto y
}
if 1<E{goto z
}
*_i32(a,uint32(l0)+12)=E
f=E
goto b
A:a9= *_i32(a,uint32(l0)+8)
v=as
o=a9
p=u
goto j
m:au=0
if F<=au-l1{goto B
}
av= *_i32(a,uint32(l0)+16)
if l1<av-F{v=l1
o=F
p=at
goto j
}
aw=0
*_i32(a,uint32(l0)+20)=aw
*_i32(a,uint32(l0)+8)=av
U= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+12)=U
if U<aw{goto C
}
ax=U
D:f=ax
goto b
E:if l1==0{goto F
}
a8= *_i32(a,uint32(l0)+8)
F=a8
at=S
goto m
G:n= *_i32(a,uint32(l0)+4)
if uint32(n)<=uint32(j){goto H
}
T=0
y= *_i32(a,uint32(l0)+12)
if base.B2i32(T<=y)&base.B2i32(uint32(int32(uint32(y)>>1))<=uint32(j))==T{goto I
}
if n<0{goto J
}
if j-y<=n-j{u=y
goto i
}
*_i32(a,uint32(l0)+12)=n
*_i32(a,uint32(l0)+20)=0
a7= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+8)=a7
u=n
i:as=j-u
if as!=0{goto A
}
f=u
goto b
K:ap= -1
*_i32(a,uint32(l0)+12)=ap
aq=0
*_i32(a,uint32(l0)+20)=aq
ar= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+8)=ar
if l1<aq{F=ar
at=ap
goto m
}
f= -2
goto b
g:ao=0
if ao<j{goto G
}
*_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+20)=0
f=ao
goto b
o:an= *_i32(a,uint32(l0)+4)
if an<0{goto K
}
j=l1+an
goto g
n:S= *_i32(a,uint32(l0)+12)
if S<0{goto E
}
j=l1+S
goto g
H: *_i32(a,uint32(l0)+12)=n
*_i32(a,uint32(l0)+20)=0
a6= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+8)=a6
f=n
goto b
I: *_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+20)=0
u=T
goto i
J:u=y
goto i
F:f= -2
goto b
B: *_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+20)=0
f=au
goto b
C:ax= -2
goto D
p:ba= *_i32(a,uint32(l0)+20)
if ba!=0{goto L
}
V=v
G=p
M:b= *_i32(a,uint32(l0)+16)
if V==0{K=o
L=G
goto f
}
if b<=o{K=o
L=G
goto f
}
W=V
H=o
X=G
N:c=H+1
q= -1
w=int32(*_i8(a,uint32(H+g)))
if 0<=w{A=c
goto e
}
if b==c{A=c
goto e
}
Y=w&255
if 4294967264<=uint32(w){goto O
}
if uint32(w)<4294967234{A=c
goto e
}
J=c
aa=Y&31
P:be=int32(*_u8(a,uint32(J+g)))
aJ=be^ -128
if 63<uint32(aJ&255){A=J
goto e
}
aK=1
ab=J+aK
if uint32(aa)<1024{d=ab
k=aK
l=q
goto d
}
if 1<W{goto Q
}
*_i32(a,uint32(l0)+20)=aJ&255|aa<<6
aL=1
ad=ab
r=X+aL
aN= -1
aO=aL
R:if ad!=b{goto S
}
aP= *_i32(a,uint32(l0)+4)
if aP<0{goto T
}
if 0<=p{h=r
i=b
goto c
}
aQ=aP+aN
*_i32(a,uint32(l0)+12)=aQ
a4=aQ
am=r
E=b
goto x
L: *_i32(a,uint32(l0)+20)=0
ay=1
V=v-ay
G=p+ay
goto M
f:ad=K
r=L
aN=0
aO=0
goto R
U:K=d
L=ac
goto f
d:ac=X+k
aM=W+l
if aM<=0{K=d
L=ac
goto f
}
if d<b{W=aM
H=d
X=ac
goto N
}
goto U
e:d=A
k=1
l=q
goto d
O:if uint32(w)<=4294967279{goto V
}
if 4294967284<uint32(w){A=c
goto e
}
z=1
aB=int32(*_u8(a,uint32(c+g)))
bc=int32(*_i8(a,uint32(int32(uint32(aB)>>4))+uint32(_consts[189])))
aC=Y-240
if int32(uint32(bc)>>(uint(aC)%32))&z==0{goto W
}
I=H+2
if b==I{goto X
}
bd=int32(*_u8(a,uint32(I+g)))
aD=bd^ -128
if 63<uint32(aD&255){goto Y
}
aE=aD
aF=I
aG=z
aH=aB&63|aC<<6
Z:aI=aF+1
if b==aI{goto aa
}
J=aI
aa=aE&255|aH<<6
goto P
V:Z=1
az=Y&15
bb=int32(*_u8(a,uint32(az)+uint32(_consts[190])))
aA=int32(*_u8(a,uint32(c+g)))
if int32(uint32(bb)>>(uint(int32(uint32(aA)>>5))%32))&Z!=0{aE=aA&63
aF=c
aG=Z
aH=az
goto Z
}
d=c
k=Z
l=q
goto d
W:d=c
k=z
l=q
goto d
X:d=b
k=z
l=q
goto d
Y:d=I
k=z
l=q
goto d
aa:d=b
k=aG
l=q
goto d
Q:d=ab
k=2
l= -2
goto d
S:h=r
i=ad
goto c
T:if p<0{h=r
i=b
goto c
}
*_i32(a,uint32(l0)+4)=aO+r
h=r
i=b
goto c
q:ae=v
B=o
N=p
goto r
w: *_i32(a,uint32(l0)+20)=D
bk= *_i32(a,uint32(t)+12)
h=ag-1
i=bk+4
goto c
t:aj=ah
ak= -1
goto l
ab:ai=65533
goto k
a:goto ab
u:if uint32(e)<=223{goto ac
}
if uint32(e)<=239{goto ad
}
aW=e&7
aX=int32(uint32(C)>>4)&11+26275337
ae:bg=int32(*_u8(a,uint32(aX)))
if int32(uint32(bg)>>(uint(aW)%32))&1==0{goto a
}
*_i32(a,uint32(x))=P
D=65533
goto h
ac: *_i32(a,uint32(x))=P
D=C&63|e<<6-12288
goto h
ad:aV=5
aW=int32(uint32(C)>>(uint(aV)%32))&aV
aX=e&15+9432376
goto ae
v:if uint32(s)<=239{goto af
}
bi=int32(*_u8(a,uint32(int32(uint32(e)>>4))+uint32(_consts[188])))
if int32(uint32(bi)>>(uint(s&7)%32))&1==0{goto a
}
*_i32(a,uint32(x))=Q
D=65533
goto h
af:aZ=s&15
bh=int32(*_u8(a,uint32(aZ)+uint32(_consts[190])))
if int32(uint32(bh)>>(uint(int32(uint32(e)>>5))%32))&1==0{goto a
}
*_i32(a,uint32(x))=Q
ai=e<<6&4032|aZ<<12|aY
goto k
y: *_i32(a,uint32(l0)+12)=am
f=am
goto b
z:f= -2
goto b
}
func Fn36586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var Y,L,r,s,g,Z,N,aa,O,ab,P,V,W,f,n,o int32
var p,q,Q,ac,t,c,ad,u,ae,v,af,w,x,ag,h,ah int32
var ai,aj,ak,al,i,am,an,ao,ap,aq,j,ar,as,at,au,av int32
var k,aw,y,d,ax,z,ay,A,az,B,C,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,X,aL,aM,aN,aO,aP,D,aQ,E,e int32
var aR,l,F,aS,G,H,aT,b,I,J,aU,R,K,aV,aW,aX int32
var aY,aZ,S,a0,a1,a2,a3,a4,T,a5,a6,a7,a8,a9,U int32
Y= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(l2)+12)
r=16
s= -16711936
g=8
Z= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(l2)+8)
aa= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(l2)+4)
ab= *_i32(a,uint32(l0))
P= *_i32(a,uint32(l2))
V=1
W=l1>>(uint(V)%32)
f=l0
n=Z^(int32(uint32((N^base.I32_rotr(N,r))&s)>>(uint(g)%32))^base.I32_rotr(N,g))
o=Y^(int32(uint32((L^base.I32_rotr(L,r))&s)>>(uint(g)%32))^base.I32_rotr(L,g))
p=ab^(int32(uint32((P^base.I32_rotr(P,r))&s)>>(uint(g)%32))^base.I32_rotr(P,g))
q=aa^(int32(uint32((O^base.I32_rotr(O,r))&s)>>(uint(g)%32))^base.I32_rotr(O,g))
Q=W-V
for{ac= *_i32(a,uint32(f+28))
t=14
c=1020
ad= *_i32(a,uint32(int32(uint32(p)>>(uint(t)%32))&c)+uint32(_consts[191]))
u=22
ae= *_i32(a,uint32(int32(uint32(o)>>(uint(u)%32))&c)+uint32(_consts[192]))
v=6
af= *_i32(a,uint32(int32(uint32(q)>>(uint(v)%32))&c)+uint32(_consts[193]))
w=255
x=2
ag= *_i32(a,uint32(n&w<<(uint(x)%32))+uint32(_consts[194]))
h=ac^(ad^ae^af^ag)
ah= *_i32(a,uint32(f+24))
ai= *_i32(a,uint32(q&w<<(uint(x)%32))+uint32(_consts[194]))
aj= *_i32(a,uint32(int32(uint32(p)>>(uint(v)%32))&c)+uint32(_consts[193]))
ak= *_i32(a,uint32(int32(uint32(o)>>(uint(t)%32))&c)+uint32(_consts[191]))
al= *_i32(a,uint32(int32(uint32(n)>>(uint(u)%32))&c)+uint32(_consts[192]))
i=ah^(ai^(aj^(ak^al)))
am= *_i32(a,uint32(f+20))
an= *_i32(a,uint32(p&w<<(uint(x)%32))+uint32(_consts[194]))
ao= *_i32(a,uint32(int32(uint32(o)>>(uint(v)%32))&c)+uint32(_consts[193]))
ap= *_i32(a,uint32(int32(uint32(n)>>(uint(t)%32))&c)+uint32(_consts[191]))
aq= *_i32(a,uint32(int32(uint32(q)>>(uint(u)%32))&c)+uint32(_consts[192]))
j=am^(an^(ao^(ap^aq)))
ar= *_i32(a,uint32(f+16))
as= *_i32(a,uint32(o&w<<(uint(x)%32))+uint32(_consts[194]))
at= *_i32(a,uint32(int32(uint32(n)>>(uint(v)%32))&c)+uint32(_consts[193]))
au= *_i32(a,uint32(int32(uint32(q)>>(uint(t)%32))&c)+uint32(_consts[191]))
av= *_i32(a,uint32(int32(uint32(p)>>(uint(u)%32))&c)+uint32(_consts[192]))
k=ar^(as^(at^(au^av)))
if Q!=0{aw= *_i32(a,uint32(f+44))
y=14
d=1020
ax= *_i32(a,uint32(int32(uint32(k)>>(uint(y)%32))&d)+uint32(_consts[191]))
z=22
ay= *_i32(a,uint32(int32(uint32(h)>>(uint(z)%32))&d)+uint32(_consts[192]))
A=6
az= *_i32(a,uint32(int32(uint32(j)>>(uint(A)%32))&d)+uint32(_consts[193]))
B=255
C=2
aA= *_i32(a,uint32(i&B<<(uint(C)%32))+uint32(_consts[194]))
aB= *_i32(a,uint32(f+40))
aC= *_i32(a,uint32(j&B<<(uint(C)%32))+uint32(_consts[194]))
aD= *_i32(a,uint32(int32(uint32(k)>>(uint(A)%32))&d)+uint32(_consts[193]))
aE= *_i32(a,uint32(int32(uint32(h)>>(uint(y)%32))&d)+uint32(_consts[191]))
aF= *_i32(a,uint32(int32(uint32(i)>>(uint(z)%32))&d)+uint32(_consts[192]))
aG= *_i32(a,uint32(f+36))
aH= *_i32(a,uint32(k&B<<(uint(C)%32))+uint32(_consts[194]))
aI= *_i32(a,uint32(int32(uint32(h)>>(uint(A)%32))&d)+uint32(_consts[193]))
aJ= *_i32(a,uint32(int32(uint32(i)>>(uint(y)%32))&d)+uint32(_consts[191]))
aK= *_i32(a,uint32(int32(uint32(j)>>(uint(z)%32))&d)+uint32(_consts[192]))
X=f+32
aL= *_i32(a,uint32(X))
aM= *_i32(a,uint32(h&B<<(uint(C)%32))+uint32(_consts[194]))
aN= *_i32(a,uint32(int32(uint32(i)>>(uint(A)%32))&d)+uint32(_consts[193]))
aO= *_i32(a,uint32(int32(uint32(j)>>(uint(y)%32))&d)+uint32(_consts[191]))
aP= *_i32(a,uint32(int32(uint32(k)>>(uint(z)%32))&d)+uint32(_consts[192]))
f=X
n=aB^(aC^(aD^(aE^aF)))
o=aw^(ax^ay^az^aA)
p=aL^(aM^(aN^(aO^aP)))
q=aG^(aH^(aI^(aJ^aK)))
Q=Q-1
continue
}
break
break
}
D=l0+W<<5
aQ= *_i32(a,uint32(D))
E=14
e=1020
aR=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(E)%32))&e)+uint32(_consts[19])))
l=16
F=22
aS=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(F)%32))&e)+uint32(_consts[18])))
G=24
H=6
aT=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(H)%32))&e)+uint32(_consts[20])))
b=8
I=255
J=2
aU=int32(*_u8(a,uint32(h&I<<(uint(J)%32))+uint32(_consts[17])))
R=aQ^(aR<<(uint(l)%32)|aS<<(uint(G)%32)|aT<<(uint(b)%32)|aU)
K= -16711936
*_i32(a,uint32(l3))=int32(uint32((R^base.I32_rotr(R,l))&K)>>(uint(b)%32))^base.I32_rotr(R,b)
aV= *_i32(a,uint32(D+4))
aW=int32(*_u8(a,uint32(k&I<<(uint(J)%32))+uint32(_consts[17])))
aX=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(E)%32))&e)+uint32(_consts[19])))
aY=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(F)%32))&e)+uint32(_consts[18])))
aZ=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(H)%32))&e)+uint32(_consts[20])))
S=aV^(aW|(aX<<(uint(l)%32)|aY<<(uint(G)%32)|aZ<<(uint(b)%32)))
*_i32(a,uint32(l3)+4)=int32(uint32((S^base.I32_rotr(S,l))&K)>>(uint(b)%32))^base.I32_rotr(S,b)
a0= *_i32(a,uint32(D+b))
a1=int32(*_u8(a,uint32(j&I<<(uint(J)%32))+uint32(_consts[17])))
a2=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(E)%32))&e)+uint32(_consts[19])))
a3=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(F)%32))&e)+uint32(_consts[18])))
a4=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(H)%32))&e)+uint32(_consts[20])))
T=a0^(a1|(a2<<(uint(l)%32)|a3<<(uint(G)%32)|a4<<(uint(b)%32)))
*_i32(a,uint32(l3)+8)=int32(uint32((T^base.I32_rotr(T,l))&K)>>(uint(b)%32))^base.I32_rotr(T,b)
a5= *_i32(a,uint32(D+12))
a6=int32(*_u8(a,uint32(i&I<<(uint(J)%32))+uint32(_consts[17])))
a7=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(E)%32))&e)+uint32(_consts[19])))
a8=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(F)%32))&e)+uint32(_consts[18])))
a9=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(H)%32))&e)+uint32(_consts[20])))
U=a5^(a6|(a7<<(uint(l)%32)|a8<<(uint(G)%32)|a9<<(uint(b)%32)))
*_i32(a,uint32(l3)+12)=int32(uint32((U^base.I32_rotr(U,l))&K)>>(uint(b)%32))^base.I32_rotr(U,b)
return
}
func Fn36587(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var Y,L,r,s,g,Z,N,aa,O,ab,P,V,W,f,n,o int32
var p,q,Q,ac,t,c,ad,u,ae,v,af,w,x,ag,h,ah int32
var ai,aj,ak,al,i,am,an,ao,ap,aq,j,ar,as,at,au,av int32
var k,aw,y,d,ax,z,ay,A,az,B,C,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,X,aL,aM,aN,aO,aP,D,aQ,E,e int32
var aR,l,F,aS,G,H,aT,b,I,J,aU,R,K,aV,aW,aX int32
var aY,aZ,S,a0,a1,a2,a3,a4,T,a5,a6,a7,a8,a9,U int32
Y= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(l2)+12)
r=16
s= -16711936
g=8
Z= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(l2)+8)
aa= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(l2)+4)
ab= *_i32(a,uint32(l0))
P= *_i32(a,uint32(l2))
V=1
W=l1>>(uint(V)%32)
f=l0
n=Z^(int32(uint32((N^base.I32_rotr(N,r))&s)>>(uint(g)%32))^base.I32_rotr(N,g))
o=Y^(int32(uint32((L^base.I32_rotr(L,r))&s)>>(uint(g)%32))^base.I32_rotr(L,g))
p=ab^(int32(uint32((P^base.I32_rotr(P,r))&s)>>(uint(g)%32))^base.I32_rotr(P,g))
q=aa^(int32(uint32((O^base.I32_rotr(O,r))&s)>>(uint(g)%32))^base.I32_rotr(O,g))
Q=W-V
for{ac= *_i32(a,uint32(f+28))
t=14
c=1020
ad= *_i32(a,uint32(int32(uint32(n)>>(uint(t)%32))&c)+uint32(_consts[21]))
u=22
ae= *_i32(a,uint32(int32(uint32(o)>>(uint(u)%32))&c)+uint32(_consts[22]))
v=6
af= *_i32(a,uint32(int32(uint32(q)>>(uint(v)%32))&c)+uint32(_consts[23]))
w=255
x=2
ag= *_i32(a,uint32(p&w<<(uint(x)%32))+uint32(_consts[24]))
h=ac^(ad^ae^af^ag)
ah= *_i32(a,uint32(f+24))
ai= *_i32(a,uint32(o&w<<(uint(x)%32))+uint32(_consts[24]))
aj= *_i32(a,uint32(int32(uint32(p)>>(uint(v)%32))&c)+uint32(_consts[23]))
ak= *_i32(a,uint32(int32(uint32(q)>>(uint(t)%32))&c)+uint32(_consts[21]))
al= *_i32(a,uint32(int32(uint32(n)>>(uint(u)%32))&c)+uint32(_consts[22]))
i=ah^(ai^(aj^(ak^al)))
am= *_i32(a,uint32(f+20))
an= *_i32(a,uint32(n&w<<(uint(x)%32))+uint32(_consts[24]))
ao= *_i32(a,uint32(int32(uint32(o)>>(uint(v)%32))&c)+uint32(_consts[23]))
ap= *_i32(a,uint32(int32(uint32(p)>>(uint(t)%32))&c)+uint32(_consts[21]))
aq= *_i32(a,uint32(int32(uint32(q)>>(uint(u)%32))&c)+uint32(_consts[22]))
j=am^(an^(ao^(ap^aq)))
ar= *_i32(a,uint32(f+16))
as= *_i32(a,uint32(q&w<<(uint(x)%32))+uint32(_consts[24]))
at= *_i32(a,uint32(int32(uint32(n)>>(uint(v)%32))&c)+uint32(_consts[23]))
au= *_i32(a,uint32(int32(uint32(o)>>(uint(t)%32))&c)+uint32(_consts[21]))
av= *_i32(a,uint32(int32(uint32(p)>>(uint(u)%32))&c)+uint32(_consts[22]))
k=ar^(as^(at^(au^av)))
if Q!=0{aw= *_i32(a,uint32(f+44))
y=14
d=1020
ax= *_i32(a,uint32(int32(uint32(i)>>(uint(y)%32))&d)+uint32(_consts[21]))
z=22
ay= *_i32(a,uint32(int32(uint32(h)>>(uint(z)%32))&d)+uint32(_consts[22]))
A=6
az= *_i32(a,uint32(int32(uint32(j)>>(uint(A)%32))&d)+uint32(_consts[23]))
B=255
C=2
aA= *_i32(a,uint32(k&B<<(uint(C)%32))+uint32(_consts[24]))
aB= *_i32(a,uint32(f+40))
aC= *_i32(a,uint32(h&B<<(uint(C)%32))+uint32(_consts[24]))
aD= *_i32(a,uint32(int32(uint32(k)>>(uint(A)%32))&d)+uint32(_consts[23]))
aE= *_i32(a,uint32(int32(uint32(j)>>(uint(y)%32))&d)+uint32(_consts[21]))
aF= *_i32(a,uint32(int32(uint32(i)>>(uint(z)%32))&d)+uint32(_consts[22]))
aG= *_i32(a,uint32(f+36))
aH= *_i32(a,uint32(i&B<<(uint(C)%32))+uint32(_consts[24]))
aI= *_i32(a,uint32(int32(uint32(h)>>(uint(A)%32))&d)+uint32(_consts[23]))
aJ= *_i32(a,uint32(int32(uint32(k)>>(uint(y)%32))&d)+uint32(_consts[21]))
aK= *_i32(a,uint32(int32(uint32(j)>>(uint(z)%32))&d)+uint32(_consts[22]))
X=f+32
aL= *_i32(a,uint32(X))
aM= *_i32(a,uint32(j&B<<(uint(C)%32))+uint32(_consts[24]))
aN= *_i32(a,uint32(int32(uint32(i)>>(uint(A)%32))&d)+uint32(_consts[23]))
aO= *_i32(a,uint32(int32(uint32(h)>>(uint(y)%32))&d)+uint32(_consts[21]))
aP= *_i32(a,uint32(int32(uint32(k)>>(uint(z)%32))&d)+uint32(_consts[22]))
f=X
n=aB^(aC^(aD^(aE^aF)))
o=aw^(ax^ay^az^aA)
p=aL^(aM^(aN^(aO^aP)))
q=aG^(aH^(aI^(aJ^aK)))
Q=Q-1
continue
}
break
break
}
D=l0+W<<5
aQ= *_i32(a,uint32(D))
E=14
e=1020
aR=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(E)%32))&e)+uint32(_consts[195])))
l=16
F=22
aS=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(F)%32))&e)+uint32(_consts[196])))
G=24
H=6
aT=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(H)%32))&e)+uint32(_consts[197])))
b=8
I=255
J=2
aU=int32(*_u8(a,uint32(j&I<<(uint(J)%32))+uint32(_consts[198])))
R=aQ^(aR<<(uint(l)%32)|aS<<(uint(G)%32)|aT<<(uint(b)%32)|aU)
K= -16711936
*_i32(a,uint32(l3))=int32(uint32((R^base.I32_rotr(R,l))&K)>>(uint(b)%32))^base.I32_rotr(R,b)
aV= *_i32(a,uint32(D+4))
aW=int32(*_u8(a,uint32(i&I<<(uint(J)%32))+uint32(_consts[198])))
aX=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(E)%32))&e)+uint32(_consts[195])))
aY=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(F)%32))&e)+uint32(_consts[196])))
aZ=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(H)%32))&e)+uint32(_consts[197])))
S=aV^(aW|(aX<<(uint(l)%32)|aY<<(uint(G)%32)|aZ<<(uint(b)%32)))
*_i32(a,uint32(l3)+4)=int32(uint32((S^base.I32_rotr(S,l))&K)>>(uint(b)%32))^base.I32_rotr(S,b)
a0= *_i32(a,uint32(D+b))
a1=int32(*_u8(a,uint32(h&I<<(uint(J)%32))+uint32(_consts[198])))
a2=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(E)%32))&e)+uint32(_consts[195])))
a3=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(F)%32))&e)+uint32(_consts[196])))
a4=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(H)%32))&e)+uint32(_consts[197])))
T=a0^(a1|(a2<<(uint(l)%32)|a3<<(uint(G)%32)|a4<<(uint(b)%32)))
*_i32(a,uint32(l3)+8)=int32(uint32((T^base.I32_rotr(T,l))&K)>>(uint(b)%32))^base.I32_rotr(T,b)
a5= *_i32(a,uint32(D+12))
a6=int32(*_u8(a,uint32(k&I<<(uint(J)%32))+uint32(_consts[198])))
a7=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(E)%32))&e)+uint32(_consts[195])))
a8=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(F)%32))&e)+uint32(_consts[196])))
a9=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(H)%32))&e)+uint32(_consts[197])))
U=a5^(a6|(a7<<(uint(l)%32)|a8<<(uint(G)%32)|a9<<(uint(b)%32)))
*_i32(a,uint32(l3)+12)=int32(uint32((U^base.I32_rotr(U,l))&K)>>(uint(b)%32))^base.I32_rotr(U,b)
return
}
func Fn37887(m*base.Module,l0 float64,l1 float64)float64{a:=m.M
var N,O,P,Q,p,q,R,j,r,S,h,T,U,s,f,t int32
var k,V,W int32
var b,X,c,Y,u,v,Z,aa,ab,ac,ad,l,n,ae,w,af int64
var ag,ah,x,aK,y,ai int64
var z,aj,A,ak,B,al,am,aL,aM,an,ao,ap,C,aq,ar,as float64
var at,aN,aO,au,av,d,D,E,aw,aP,aQ,F,aR,aS,aT,aU float64
var aV,aW,ax,G,H,I,ay,aX,aY,aZ,az,aA,aB,a0,a1,i float64
var J,a2,a3,a4,a5,a6,K,aC,L,aD,g,o,aE,aF,aG,aH float64
var aI,aJ,e float64
N=0
b=base.I64_reinterpret_f64(l1)
X=52
O=2047
P=base.I32_wrap_i64(int64(uint64(b)>>(uint(X)%64)))&O
Q=P-1086
c=base.I64_reinterpret_f64(l0)
p=base.I32_wrap_i64(int64(uint64(c)>>(uint(X)%64)))
if base.B2i32(4294967167<uint32(Q))&base.B2i32(4294965250<=uint32(p-O))!=0{n=c
f=N
goto d
}
Y=1
u=b<<(uint(Y)%64)
if 18437736874454810623<=uint64(u-Y){goto f
}
Z=1
if 18437736874454810623<=uint64(c<<(uint(Z)%64)-Z){goto g
}
if c<0{goto h
}
l=c
U=p
s=N
i:if uint32(Q)<=4294967167{goto j
}
if U!=0{n=l
f=s
goto d
}
n=base.I64_reinterpret_f64(base.F64_mul(l0,float64(4.503599627370496e+15)))&9223372036854775807-234187180623265792
f=s
d:ae= -134217728
an=base.F64_reinterpret_i64(b&ae)
w=n-4604531861337669632
af=n-w&-4503599627370496
ao=base.F64_reinterpret_i64((af+2147483648)& -4294967296)
t=base.I32_wrap_i64(int64(uint64(w)>>45))&127<<5
ap= *_f64(a,uint32(t)+uint32(_consts[199]))
C=base.F64_add(base.F64_mul(ao,ap),float64(-1))
aq= *(*float64)(unsafe.Add(a,_consts[200]))
ar=base.F64_mul(C,aq)
as=base.F64_mul(C,ar)
ag=52
at=base.F64_convert_i64_s(w>>(uint(ag)%64))
aN= *(*float64)(unsafe.Add(a,_consts[201]))
aO= *_f64(a,uint32(t)+uint32(_consts[202]))
au=base.F64_add(base.F64_mul(at,aN),aO)
av=base.F64_mul(ap,base.F64_sub(base.F64_reinterpret_i64(af),ao))
d=base.F64_add(C,av)
D=base.F64_add(au,d)
E=base.F64_add(as,D)
aw=base.F64_mul(aq,d)
aP= *(*float64)(unsafe.Add(a,_consts[203]))
aQ= *_f64(a,uint32(t)+uint32(_consts[204]))
F=base.F64_mul(d,aw)
aR= *(*float64)(unsafe.Add(a,_consts[205]))
aS= *(*float64)(unsafe.Add(a,_consts[206]))
aT= *(*float64)(unsafe.Add(a,_consts[207]))
aU= *(*float64)(unsafe.Add(a,_consts[208]))
aV= *(*float64)(unsafe.Add(a,_consts[209]))
aW= *(*float64)(unsafe.Add(a,_consts[210]))
ax=base.F64_add(base.F64_add(base.F64_add(as,base.F64_sub(D,E)),base.F64_add(base.F64_mul(av,base.F64_add(ar,aw)),base.F64_add(base.F64_add(base.F64_mul(at,aP),aQ),base.F64_add(d,base.F64_sub(au,D))))),base.F64_mul(base.F64_mul(d,F),base.F64_add(base.F64_mul(F,base.F64_add(base.F64_mul(F,base.F64_add(base.F64_mul(d,aR),aS)),base.F64_add(base.F64_mul(d,aT),aU))),base.F64_add(base.F64_mul(d,aV),aW))))
G=base.F64_add(E,ax)
H=base.F64_reinterpret_i64(base.I64_reinterpret_f64(G)&ae)
I=base.F64_mul(an,H)
ah=base.I64_reinterpret_f64(I)
k=base.I32_wrap_i64(int64(uint64(ah)>>(uint(ag)%64)))&2047
if uint32(k-969)<63{V=k
goto e
}
if uint32(k)<=968{goto k
}
if uint32(k)<1033{V=0
goto e
}
if ah<0{goto l
}
aY=Fn37869(m,f,float64(3.105036184601418e+231))
a=m.M
return aY
a:return e
f:z=float64(1)
if c==4607182418800017408{e=z
goto a
}
if u==0{e=z
goto a
}
v=c<<1
if base.B2i32(uint64(u)<18437736874454810625)&base.B2i32(uint64(v)<=18437736874454810624)==0{goto m
}
if v==9214364837600034816{e=z
goto a
}
if base.B2i32(b<0)^base.B2i32(uint64(v)<9214364837600034816)!=0{goto n
}
aj=base.F64_mul(l1,l1)
o:return aj
m:return base.F64_add(l0,l1)
n:aj=float64(0)
goto o
g:A=base.F64_mul(l0,l0)
if c<0{goto p
}
B=A
q:if 0<=b{e=B
goto a
}
return base.F64_div(float64(1),B)
p:q=base.I32_wrap_i64(int64(uint64(b)>>52))&2047
if uint32(q)<1023{j=0
goto b
}
if 1075<uint32(q){j=2
goto b
}
aa=1
ab=aa<<(uint(base.I64_extend_i32_u(1075-q))%64)
if(ab-aa)&b!=0{j=0
goto b
}
if b&ab==0{goto r
}
R=1
s:j=R
b:if j==1{goto t
}
ak=A
u:B=ak
goto q
r:R=2
goto s
t:ak=base.F64_neg(A)
goto u
h:r=base.I32_wrap_i64(int64(uint64(b)>>52))&2047
if uint32(r)<1023{h=0
goto c
}
if 1075<uint32(r){h=2
goto c
}
ac=1
ad=ac<<(uint(base.I64_extend_i32_u(1075-r))%64)
if(ad-ac)&b!=0{h=0
goto c
}
if b&ad==0{goto v
}
S=1
w:h=S
c:if h==0{goto x
}
if h==1{goto y
}
T=0
z:l=base.I64_reinterpret_f64(l0)&9223372036854775807
U=p&2047
s=T
goto i
v:S=2
goto w
x:al=base.F64_sub(l0,l0)
return base.F64_div(al,al)
y:T=262144
goto z
j:am=float64(1)
if l==4607182418800017408{e=am
goto a
}
if uint32(P)<958{e=am
goto a
}
if base.B2i32(b<0)==base.B2i32(4607182418800017408<uint64(l)){aM=Fn37869(m,0,float64(1.2882297539194267e-231))
a=m.M
return aM
}
aL=Fn37869(m,0,float64(3.105036184601418e+231))
a=m.M
return aL
e:aZ= *(*float64)(unsafe.Add(a,_consts[211]))
az= *(*float64)(unsafe.Add(a,_consts[212]))
aA=base.F64_add(base.F64_mul(I,aZ),az)
aB=base.F64_sub(aA,az)
a0= *(*float64)(unsafe.Add(a,_consts[213]))
a1= *(*float64)(unsafe.Add(a,_consts[214]))
i=base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1,an),H),base.F64_mul(l1,base.F64_add(base.F64_add(ax,base.F64_sub(E,G)),base.F64_sub(G,H)))),base.F64_add(base.F64_mul(aB,a0),base.F64_add(base.F64_mul(aB,a1),I)))
J=base.F64_mul(i,i)
a2= *(*float64)(unsafe.Add(a,_consts[215]))
a3= *(*float64)(unsafe.Add(a,_consts[216]))
a4= *(*float64)(unsafe.Add(a,_consts[217]))
a5= *(*float64)(unsafe.Add(a,_consts[218]))
x=base.I64_reinterpret_f64(aA)
W=base.I32_wrap_i64(x)<<4&2032
a6= *_f64(a,uint32(W)+uint32(_consts[219]))
K=base.F64_add(base.F64_mul(base.F64_mul(J,J),base.F64_add(base.F64_mul(i,a2),a3)),base.F64_add(base.F64_mul(J,base.F64_add(base.F64_mul(i,a4),a5)),base.F64_add(a6,i)))
aK= *_i64(a,uint32(W)+uint32(_consts[220]))
y=aK+(x+base.I64_extend_i32_u(f))<<45
if V==0{goto A
}
aJ=base.F64_reinterpret_i64(y)
e=base.F64_add(base.F64_mul(aJ,K),aJ)
goto a
k:if f!=0{goto B
}
ay=float64(1)
C:return ay
B:ay=float64(-1)
goto C
l:aX=Fn37869(m,f,float64(1.2882297539194267e-231))
a=m.M
return aX
A:if x&2147483648==0{goto D
}
ai=y+4602678819172646912
L=base.F64_reinterpret_i64(ai)
aD=base.F64_mul(L,K)
g=base.F64_add(aD,L)
if base.F64_lt(base.F64_abs(g),float64(1))!=0{goto E
}
aH=g
F:aI=base.F64_mul(aH,float64(2.2250738585072014e-308))
G:return aI
D:aC=base.F64_reinterpret_i64(y-4544132024016830464)
aI=base.F64_mul(base.F64_add(base.F64_mul(aC,K),aC),float64(5.486124068793689e+303))
goto G
E:if base.F64_lt(g,float64(0))!=0{goto H
}
o=float64(1)
I:aE=base.F64_add(g,o)
aF=base.F64_sub(base.F64_add(aE,base.F64_add(base.F64_add(aD,base.F64_sub(L,g)),base.F64_add(g,base.F64_sub(o,aE)))),o)
if base.F64_eq(aF,float64(0))!=0{goto J
}
aG=aF
K:aH=aG
goto F
H:o=float64(-1)
goto I
J:aG=base.F64_reinterpret_i64(ai&int64(-9223372036854775807-1))
goto K
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
