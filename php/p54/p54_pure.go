//go:build !arm64 && !amd64

package p54
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p53"
"unsafe"
)
func Fn5206(m*base.Module,l0 int32)int32{a:=m.M
var hD,cX,hE,bi,b,hF,bj,hG,hH,cY,hI,hJ,hK,cZ,bk,af int32
var hL,hM,hN,c0,hO,hP,c1,hQ,bl,o,hR,hS,c2,hT,hU,p int32
var hV,aD,hW,hX,c3,hY,hZ,h0,ag,h1,c4,h2,c5,h3,c6,h4 int32
var c7,c8,h5,h6,h7,h8,h9,aE,ia,c9,ib,ic,da,id,bm,q int32
var ie,ig,db,ih,ii,r,ij,aF,ik,il,dc,im,in,io,dd,bn int32
var ip,de,iq,df,ir,dg,is,dh,di,it,dj,iu,s,dk,iv,k int32
var bo,dl,iw,ix,dm,iy,bp,t,iz,iA,dn,iB,iC,u,iD,aG int32
var iE,iF,do,iG,iH,iI,ah,iJ,dp,iK,dq,iL,dr,iM,ds,dt int32
var iN,iO,iP,du,dv,iQ,dw,iR,iS,iT,iU,dx,bq,dy,iV,iW int32
var dz,iX,dA,iY,iZ,i0,dB,dC,br,dD,dE,i1,dF,i2,i3,i4 int32
var bs,dG,dH,i5,i6,dI,i7,dJ,i8,i,dK,i9,l,bt,dL,ja int32
var jb,dM,jc,bu,v,jd,je,dN,jf,jg,w,jh,aH,ji,jj,dO int32
var jk,jl,jm,ai,jn,dP,jo,dQ,jp,dR,jq,dS,dT,bv,dU,jr int32
var bw,dV,js,jt,ju,jv,jw,dW,bx,dX,jx,by,dY,dZ,d0,jy int32
var d1,d2,jz,f,jA,jB,jC,d3,jD,bz,d4,jE,d5,jF,aI,bA int32
var d6,jG,jH,d7,jI,bB,x,jJ,jK,d8,jL,jM,y,jN,aJ,jO int32
var jP,d9,jQ,jR,jS,aj,jT,ea,jU,eb,jV,ec,jW,ed,jX,aK int32
var jY,jZ,ee,j0,ef,j1,j2,j3,eg,eh,j4,j5,ei,j6,z,ej int32
var j7,bC,n,bD,ek,j8,j9,el,ka,bE,A,kb,kc,em,kd,ke int32
var B,kf,aL,kg,kh,en,ki,kj,kk,ak,kl,eo,km,ep,kn,eq int32
var ko,er,es,kp,c,kq,kr,et,ks,al,bF,eu,kt,ku,ev,kv int32
var bG,C,kw,kx,ew,ky,kz,D,kA,aM,kB,kC,ex,kD,kE,kF int32
var am,kG,ey,kH,ez,kI,eA,kJ,eB,eC,an,kK,eD,kL,kM,eE int32
var kN,bH,E,kO,kP,eF,kQ,kR,F,kS,aN,kT,kU,eG,kV,kW int32
var kX,ao,kY,eH,kZ,eI,k0,eJ,k1,eK,k2,eL,eM,k3,aO,k4 int32
var k5,eN,k6,eO,k7,k8,eP,eQ,k9,bI,eR,bJ,la,eS,bK,lb int32
var lc,eT,ld,bL,eU,eV,eW,bM,le,lf,eX,lg,bN,lh,li,eY int32
var lj,bO,eZ,e0,e1,lk,e2,ll,bP,lm,bQ,ln,e3,aP,e4,lo int32
var e5,e6,lp,bR,lq,e7,lr,e8,e9,ls,bS,fa,fb,lt,bT,fc int32
var fd,fe,lu,bU,G,lv,lw,ff,lx,ly,H,lz,aQ,lA,lB,fg int32
var lC,lD,lE,fh,bV,lF,fi,lG,fj,lH,fk,lI,fl,fm,ap,lJ int32
var fn,lK,lL,fo,lM,bW,I,lN,lO,fp,lP,lQ,J,lR,aR,lS int32
var lT,fq,lU,lV,lW,aq,lX,fr,lY,fs,lZ,ft,l1,fu,l2,fv int32
var fw,l3,aS,l4,l5,fx,l6,fy,l7,l8,l9,ma,fz,e,fA,mb int32
var bX,fB,mc,md,fC,me,bY,mf,K,mg,mh,fD,mi,mj,mk,ml int32
var mm,mn,aT,mo,mp,fE,mq,mr,ms,ar,mt,mu,mv,fF,mw,bZ int32
var mx,fG,my,fH,mz,fI,mA,mB,fJ,fK,mC,b0,fL,mD,mE,fM int32
var mF,b1,mG,L,mH,mI,fN,mJ,mK,mL,mM,mN,mO,aU,mP,mQ int32
var fO,mR,mS,fP,mT,as,mU,mV,mW,fQ,mX,b2,mY,fR,mZ,fS int32
var m0,fT,m1,m2,fU,fV,fW,fX,m3,m4,m5,m6,g,fY,fZ,b3 int32
var f0,m7,m8,f1,m9,b4,b5,N,na,nb,f2,nc,nd,aV,ne,O int32
var nf,b6,aW,ng,nh,f3,ni,nj,b7,nk,nl,nm,at,nn,f4,no int32
var f5,np,f6,nq,nr,f7,f8,ns,b8,b9,f9,nt,nu,ga,nv,ca int32
var cb,P,nw,nx,gb,ny,nz,cc,nA,Q,nB,cd,aX,nC,nD,gc int32
var nE,nF,ce,nG,nH,nI,au,nJ,gd,nK,ge,nL,gf,nM,nN,gg int32
var gh,gi,gj,nO,nP,nQ,aY,gk,d,cf,gl,aZ,gm,nR,nS,gn int32
var nT,cg,ch,ci,R,nU,nV,gp,nW,gq,nX,cj,ck,nY,S,nZ int32
var n0,cl,a0,n1,n2,gr,n3,n4,n5,cm,n6,n7,n8,n9,av,oa int32
var gs,ob,gt,oc,gu,od,oe,of,gv,gw,og,a1,cn,a2,gx,oh int32
var oi,gy,oj,co,ok,cp,T,ol,om,gz,on,oo,op,a3,oq,U int32
var or,os,cq,a4,ot,ou,gA,ov,ow,ox,cr,oy,oz,oA,oB,aw int32
var oC,gB,oD,gC,oE,gD,oF,oG,oH,gE,gF,oI,oJ,V,a5,gG int32
var oK,oL,gH,oM,cs,oN,ct,W,oO,oP,gI,oQ,oR,oS,a6,oT int32
var X,oU,oV,cu,a7,oW,oX,gJ,oY,oZ,o0,cv,o1,o2,o3,o4 int32
var ax,o5,gK,o6,gL,o7,gM,o8,o9,pa,gN,gO,pb,pc,a8,pd int32
var pe,cw,gP,gQ,gR,gS,gT,pf,pg,a9,gU,gV,gW,ba,cx,gX int32
var ph,pi,gY,pj,cy,cz,Y,cA,Z,pk,pl,gZ,pm,g0,pn,cB int32
var cC,po,aa,pp,pq,cD,bb,pr,ps,g1,pt,pu,pv,cE,pw,px int32
var py,pz,ay,pA,g2,pB,g3,pC,g4,pD,pE,pF,g5,g6,pG,bc int32
var h,g7,cF,g8,pH,pI,g9,pJ,cG,cH,cI,ab,pK,pL,ha,pM int32
var hb,pN,cJ,bd,pO,ac,pP,pQ,cK,be,pR,pS,hc,pT,pU,pV int32
var cL,pW,pX,pY,pZ,az,p0,hd,p1,he,p2,hf,p3,p4,p5,hg int32
var hh,hi,p6,cM,aA,p7,j,hj,hk,hl,cN,hm,p8,p9,hn,qa int32
var cO,cP,cQ,ad,qb,qc,ho,qd,hp,qe,cR,cS,qf,ae,qg,qh int32
var cT,bf,qi,qj,hq,qk,ql,qm,cU,qn,qo,qp,qq,aB,qr,hr int32
var qs,hs,qt,ht,qu,qv,qw,hu,hv,qx,bg,hw,cV,hx,hy,hz int32
var qy,qz,bh,cW,hA,hB,hC,qA,qB,aC int32
var qC,qD,qE,qF,qG,qH,qI,qJ,qK,qL,qM,qN,qO,qP,qQ,qR int64
var qS,qT,qU,qV,qW,qX,qY,qZ,q0,q1,q2,q3,q4,q5,q6,q7 int64
var q8,q9,ra,rb,rc,rd,re,rf int64
_,_,_=lm,ls,lt
hD=int32(*_u8(a,uint32(l0)))
if hD!=2{goto aV
}
cX=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)))
a=m.M
if cX==0{goto aW
}
hE= *_i32(a,uint32(cX))
bi=hE
aX:if bi!=0{aC=bi
goto g
}
b=Fn5221(m,l0,376)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
bj= *_i32(a,uint32(b)+16)
hG= *(*int32)(unsafe.Add(a,_consts[0]))
hH=int32(*_u8(a,uint32(hG)+296))
if hH==0{goto aY
}
cZ=bj|134217728
*_i32(a,uint32(b)+16)=cZ
bk=cZ
n: *_i32(a,uint32(b)+220)=0
if bk&4194304!=0{goto c
}
af= *_i32(a,uint32(b)+4)
hL=int32(*_u8(a,uint32(af)+4))
if hL&32!=0{goto aZ
}
a0:c0= *(*int32)(unsafe.Add(a,_consts[1]))
hO= *_i32(a,uint32(c0)+152)
if uint32(hO)<=uint32(af){goto a1
}
a2:c1=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(af),int64(61)))
a=m.M
if c1==0{goto a3
}
hQ= *_i32(a,uint32(c1))
bl=hQ
a4:o= *_i32(a,uint32(b)+4)
if bl!=0{goto a5
}
hU= *_i32(a,uint32(o)+16)
p=Fn5221(m,o,hU+21)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
aD= *_i32(a,uint32(b)+4)
hW=int32(*_u8(a,uint32(aD)+4))
if hW&64!=0{goto o
}
hX= *_i32(a,uint32(aD))
c3=hX-1
*_i32(a,uint32(aD))=c3
if c3!=0{goto o
}
Fn11415(m,aD)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
o: *_i32(a,uint32(b)+4)=p
qC= *_i64(a,uint32(p)+8)
if qC==0{goto a6
}
ag=p
a7: *_i32(a,uint32(ag))=2
h1= *_i32(a,uint32(ag)+4)
c4=h1&512
h2=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if h2==0{goto a8
}
a9:c6=86
*_i32(a,uint32(ag)+4)=c6
h4= *_i32(a,uint32(b)+4)
c7=h4
c8=c4|c6
ba: *_i32(a,uint32(c7)+4)=c8
p:h5=int32(*_u8(a,uint32(b)+16))
if h5&4!=0{goto q
}
h6= *(*int32)(unsafe.Add(a,_consts[0]))
h7=int32(*_u8(a,uint32(h6)+296))
if h7!=0{goto q
}
h8= *_i32(a,uint32(b)+4)
Fn5205(m,h8)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
q:aE= *_i32(a,uint32(b)+8)
if aE==0{goto c
}
ia=int32(*_u8(a,uint32(b)+16))
if ia&8!=0{goto c
}
c9= *(*int32)(unsafe.Add(a,_consts[1]))
ib= *_i32(a,uint32(c9)+152)
if uint32(ib)<=uint32(aE){goto bb
}
bc:da=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(aE),int64(61)))
a=m.M
if da==0{goto bd
}
id= *_i32(a,uint32(da))
bm=id
be:q= *_i32(a,uint32(b)+8)
if bm!=0{goto bf
}
ii= *_i32(a,uint32(q)+16)
r=Fn5221(m,q,ii+21)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
aF= *_i32(a,uint32(b)+8)
ik=int32(*_u8(a,uint32(aF)+4))
if ik&64!=0{goto r
}
il= *_i32(a,uint32(aF))
dc=il-1
*_i32(a,uint32(aF))=dc
if dc!=0{goto r
}
Fn11415(m,aF)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
r: *_i32(a,uint32(b)+8)=r
qE= *_i64(a,uint32(r)+8)
if qE==0{goto bg
}
dd=r
bh: *_i32(a,uint32(dd))=2
bn= *_i32(a,uint32(b)+8)
ip= *_i32(a,uint32(bn)+4)
de=ip&512
iq=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if iq==0{goto bi
}
bj:dg=86
*_i32(a,uint32(bn)+4)=dg
is= *_i32(a,uint32(b)+8)
dh=is
di=de|dg
bk: *_i32(a,uint32(dh)+4)=di
c:Fn5207(m,b+48)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
dj= *_i32(a,uint32(b)+68)
if dj!=0{goto bl
}
bm:iQ= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=iQ&24
dw= *_i32(a,uint32(b)+32)
if dw==0{goto s
}
iR= *_i32(a,uint32(b)+24)
iS=Fn5220(m,dw,iR<<4)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
*_i32(a,uint32(b)+32)=iS
iU= *_i32(a,uint32(b)+24)
if iU<=0{goto s
}
dx=0
bq=dx
dy=dx
bn:iV= *_i32(a,uint32(b)+32)
Fn5209(m,iV+bq)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
dz=dy+1
iX= *_i32(a,uint32(b)+24)
if dz<iX{bq=bq+16
dy=dz
goto bn
}
s:dA= *_i32(a,uint32(b)+36)
if dA==0{goto t
}
iY= *_i32(a,uint32(b)+28)
iZ=Fn5220(m,dA,iY<<4)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
*_i32(a,uint32(b)+36)=iZ
dB= *_i32(a,uint32(b)+28)
if dB!=0{goto bo
}
bp:dH= *_i32(a,uint32(b)+16)
if dH&128==0{goto t
}
if dH&8!=0{goto bq
}
dI=0
br: *_i32(a,uint32(b)+40)=dI
t:Fn5207(m,b+160)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
dJ= *_i32(a,uint32(b)+180)
if dJ!=0{goto bs
}
bt:j4= *_i32(a,uint32(b)+168)
*_i32(a,uint32(b)+168)=j4&24
Fn5207(m,b+104)
a=m.M
j5=m.ExcPending
if j5!=0{goto a
}
ei= *_i32(a,uint32(b)+124)
if ei!=0{goto bu
}
bv:lk= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+112)=lk&24
e2= *_i32(a,uint32(b)+224)
if e2==0{goto u
}
ll= *_i32(a,uint32(b)+24)
bP=ll<<2
lm=27990356
bQ= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bQ+(bP+7)&-8
if bP!=0{goto bw
}
bx: *_i32(a,uint32(b)+224)=bQ
ln= *_i32(a,uint32(b)+24)
if ln<=0{goto u
}
e3=0
aP=e3
e4=e3
by:lo= *_i32(a,uint32(b)+224)
e5= *_i32(a,uint32(lo+aP))
if e5==0{goto v
}
e6=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(e5),int64(61)))
a=m.M
if e6==0{goto bz
}
lp= *_i32(a,uint32(e6))
bR=lp
bA:if bR==0{goto v
}
lq= *_i32(a,uint32(b)+224)
*_i32(a,uint32(lq+aP))=bR
v:e7=e4+1
lr= *_i32(a,uint32(b)+24)
if e7<lr{aP=aP+4
e4=e7
goto by
}
u:e8= *_i32(a,uint32(b)+284)
if e8!=0{goto bB
}
bC:fa= *_i32(a,uint32(b)+288)
if fa!=0{goto bD
}
bE:fc= *_i32(a,uint32(b)+16)
if fc&4194304!=0{aC=b
goto g
}
*_i32(a,uint32(b)+16)=fc|4194304
fd= *_i32(a,uint32(b)+360)
if fd==0{goto w
}
fe=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(fd),int64(61)))
a=m.M
if fe==0{goto bF
}
lu= *_i32(a,uint32(fe))
bU=lu
bG:G= *_i32(a,uint32(b)+360)
if bU!=0{goto bH
}
ly= *_i32(a,uint32(G)+16)
H=Fn5221(m,G,ly+21)
a=m.M
lz=m.ExcPending
if lz!=0{goto a
}
aQ= *_i32(a,uint32(b)+360)
lA=int32(*_u8(a,uint32(aQ)+4))
if lA&64!=0{goto x
}
lB= *_i32(a,uint32(aQ))
fg=lB-1
*_i32(a,uint32(aQ))=fg
if fg!=0{goto x
}
Fn11415(m,aQ)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
x: *_i32(a,uint32(b)+360)=H
qS= *_i64(a,uint32(H)+8)
if qS==0{goto bI
}
fh=H
bJ: *_i32(a,uint32(fh))=2
bV= *_i32(a,uint32(b)+360)
lF= *_i32(a,uint32(bV)+4)
fi=lF&512
lG=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if lG==0{goto bK
}
bL:fk=86
*_i32(a,uint32(bV)+4)=fk
lI= *_i32(a,uint32(b)+360)
fl=lI
fm=fi|fk
bM: *_i32(a,uint32(fl)+4)=fm
w:ap= *_i32(a,uint32(b)+356)
if ap==0{goto d
}
lJ=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if lJ==1{goto bN
}
fu=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(ap),int64(61)))
a=m.M
if fu==0{goto bO
}
l2= *_i32(a,uint32(fu))
fv=l2
bP:if fv!=0{goto h
}
fw= *_i32(a,uint32(b)+356)
Fn5226(m,fw,fw)
a=m.M
l3=m.ExcPending
if l3!=0{goto a
}
aS= *_i32(a,uint32(b)+356)
l4=int32(*_u8(a,uint32(aS)+4))
if l4&64!=0{goto h
}
l5= *_i32(a,uint32(aS))
fx=l5-1
*_i32(a,uint32(aS))=fx
if fx!=0{goto h
}
Fn11415(m,aS)
a=m.M
l6=m.ExcPending
if l6!=0{goto a
}
h: *_i32(a,uint32(b)+356)=0
d:fy= *_i32(a,uint32(b)+344)
if fy!=0{goto bQ
}
bR:l9= *_i32(a,uint32(b)+312)
if l9==0{goto y
}
ma=int32(*_u8(a,uint32(b)+16))
if ma&8!=0{goto y
}
fz=0
e=fz
fA=fz
bS:mb= *_i32(a,uint32(b)+328)
bX= *_i32(a,uint32(mb+e))
fB= *(*int32)(unsafe.Add(a,_consts[1]))
mc= *_i32(a,uint32(fB)+152)
if uint32(mc)<=uint32(bX){goto bT
}
bU:fC=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bX),int64(61)))
a=m.M
if fC==0{goto bV
}
me= *_i32(a,uint32(fC))
bY=me
bW:mf= *_i32(a,uint32(b)+328)
K= *_i32(a,uint32(mf+e))
if bY!=0{goto bX
}
mk= *_i32(a,uint32(K)+16)
ml=Fn5221(m,K,mk+21)
a=m.M
mm=m.ExcPending
if mm!=0{goto a
}
mn= *_i32(a,uint32(b)+328)
aT= *_i32(a,uint32(mn+e))
mo=int32(*_u8(a,uint32(aT)+4))
if mo&64!=0{goto z
}
mp= *_i32(a,uint32(aT))
fE=mp-1
*_i32(a,uint32(aT))=fE
if fE!=0{goto z
}
Fn11415(m,aT)
a=m.M
mq=m.ExcPending
if mq!=0{goto a
}
z:mr= *_i32(a,uint32(b)+328)
*_i32(a,uint32(mr+e))=ml
ms= *_i32(a,uint32(b)+328)
ar= *_i32(a,uint32(ms+e))
qW= *_i64(a,uint32(ar)+8)
if qW==0{goto bY
}
fF=ar
bZ: *_i32(a,uint32(fF))=2
mw= *_i32(a,uint32(b)+328)
bZ= *_i32(a,uint32(mw+e))
mx= *_i32(a,uint32(bZ)+4)
fG=mx&512
my=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if my==0{goto b0
}
b1:fI=86
*_i32(a,uint32(bZ)+4)=fI
mA= *_i32(a,uint32(b)+328)
mB= *_i32(a,uint32(mA+e))
fJ=mB
fK=fG|fI
b2: *_i32(a,uint32(fJ)+4)=fK
A:mC= *_i32(a,uint32(b)+328)
b0= *_i32(a,uint32(mC+e+4))
fL= *(*int32)(unsafe.Add(a,_consts[1]))
mD= *_i32(a,uint32(fL)+152)
if uint32(mD)<=uint32(b0){goto b3
}
b4:fM=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(b0),int64(61)))
a=m.M
if fM==0{goto b5
}
mF= *_i32(a,uint32(fM))
b1=mF
b6:mG= *_i32(a,uint32(b)+328)
L= *_i32(a,uint32(mG+e+4))
if b1!=0{goto b7
}
mL= *_i32(a,uint32(L)+16)
mM=Fn5221(m,L,mL+21)
a=m.M
mN=m.ExcPending
if mN!=0{goto a
}
mO= *_i32(a,uint32(b)+328)
aU= *_i32(a,uint32(mO+e+4))
mP=int32(*_u8(a,uint32(aU)+4))
if mP&64!=0{goto B
}
mQ= *_i32(a,uint32(aU))
fO=mQ-1
*_i32(a,uint32(aU))=fO
if fO!=0{goto B
}
Fn11415(m,aU)
a=m.M
mR=m.ExcPending
if mR!=0{goto a
}
B:mS= *_i32(a,uint32(b)+328)
fP=4
*_i32(a,uint32(mS+e+fP))=mM
mT= *_i32(a,uint32(b)+328)
as= *_i32(a,uint32(mT+e+fP))
qY= *_i64(a,uint32(as)+8)
if qY==0{goto b8
}
fQ=as
b9: *_i32(a,uint32(fQ))=2
mX= *_i32(a,uint32(b)+328)
b2= *_i32(a,uint32(mX+e+4))
mY= *_i32(a,uint32(b2)+4)
fR=mY&512
mZ=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if mZ==0{goto ca
}
cb:fT=86
*_i32(a,uint32(b2)+4)=fT
m1= *_i32(a,uint32(b)+328)
m2= *_i32(a,uint32(m1+e+4))
fU=m2
fV=fR|fT
cc: *_i32(a,uint32(fU)+4)=fV
C:fW=fA+1
fX= *_i32(a,uint32(b)+312)
if uint32(fW)<uint32(fX){e=e+8
fA=fW
goto bS
}
m3= *_i32(a,uint32(b)+328)
m4=Fn5220(m,m3,fX<<3)
a=m.M
m5=m.ExcPending
if m5!=0{goto a
}
*_i32(a,uint32(b)+328)=m4
y:m6= *_i32(a,uint32(b)+316)
if m6==0{aC=b
goto g
}
g=4
fY=0
cd:fZ= *_i32(a,uint32(b)+332)
b3= *_i32(a,uint32(fZ+g-4))
f0= *(*int32)(unsafe.Add(a,_consts[1]))
m7= *_i32(a,uint32(f0)+152)
if uint32(m7)<=uint32(b3){goto ce
}
cf:f1=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(b3),int64(61)))
a=m.M
if f1==0{goto cg
}
m9= *_i32(a,uint32(f1))
b4=m9
ch:b5= *_i32(a,uint32(b)+332)
N= *_i32(a,uint32(b5+g-4))
if b4!=0{goto ci
}
ne= *_i32(a,uint32(N)+16)
O=Fn5221(m,N,ne+21)
a=m.M
nf=m.ExcPending
if nf!=0{goto a
}
b6= *_i32(a,uint32(b)+332)
aW= *_i32(a,uint32(b6+g-4))
ng=int32(*_u8(a,uint32(aW)+4))
if ng&64!=0{b7=b6
goto D
}
nh= *_i32(a,uint32(aW))
f3=nh-1
*_i32(a,uint32(aW))=f3
if f3!=0{b7=b6
goto D
}
Fn11415(m,aW)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
nj= *_i32(a,uint32(b)+332)
b7=nj
D: *_i32(a,uint32(g+b7-4))=O
q0= *_i64(a,uint32(O)+8)
if q0==0{goto cj
}
at=O
ck: *_i32(a,uint32(at))=2
nn= *_i32(a,uint32(at)+4)
f4=nn&512
no=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if no==0{goto cl
}
cm:f6=86
*_i32(a,uint32(at)+4)=f6
nq= *_i32(a,uint32(b)+332)
nr= *_i32(a,uint32(nq+g-4))
f7=nr
f8=f4|f6
cn: *_i32(a,uint32(f7)+4)=f8
ns= *_i32(a,uint32(b)+332)
b8=ns
E:b9= *_i32(a,uint32(g+b8))
f9= *(*int32)(unsafe.Add(a,_consts[1]))
nt= *_i32(a,uint32(f9)+152)
if uint32(nt)<=uint32(b9){goto co
}
cp:ga=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(b9),int64(61)))
a=m.M
if ga==0{goto cq
}
nv= *_i32(a,uint32(ga))
ca=nv
cr:cb= *_i32(a,uint32(b)+332)
P= *_i32(a,uint32(cb+g))
if ca!=0{goto cs
}
nA= *_i32(a,uint32(P)+16)
Q=Fn5221(m,P,nA+21)
a=m.M
nB=m.ExcPending
if nB!=0{goto a
}
cd= *_i32(a,uint32(b)+332)
aX= *_i32(a,uint32(cd+g))
nC=int32(*_u8(a,uint32(aX)+4))
if nC&64!=0{ce=cd
goto F
}
nD= *_i32(a,uint32(aX))
gc=nD-1
*_i32(a,uint32(aX))=gc
if gc!=0{ce=cd
goto F
}
Fn11415(m,aX)
a=m.M
nE=m.ExcPending
if nE!=0{goto a
}
nF= *_i32(a,uint32(b)+332)
ce=nF
F: *_i32(a,uint32(g+ce))=Q
q2= *_i64(a,uint32(Q)+8)
if q2==0{goto ct
}
au=Q
cu: *_i32(a,uint32(au))=2
nJ= *_i32(a,uint32(au)+4)
gd=nJ&512
nK=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if nK==0{goto cv
}
cw:gf=86
*_i32(a,uint32(au)+4)=gf
nM= *_i32(a,uint32(b)+332)
nN= *_i32(a,uint32(nM+g))
gg=nN
gh=gd|gf
cx: *_i32(a,uint32(gg)+4)=gh
G:gi=fY+1
gj= *_i32(a,uint32(b)+316)
if uint32(gi)<uint32(gj){g=g+8
fY=gi
goto cd
}
nO= *_i32(a,uint32(b)+332)
nP=Fn5220(m,nO,gj<<3)
a=m.M
nQ=m.ExcPending
if nQ!=0{goto a
}
*_i32(a,uint32(b)+332)=nP
aY= *_i32(a,uint32(b)+336)
if aY!=0{goto cy
}
cz:a9= *_i32(a,uint32(b)+340)
if a9==0{aC=b
goto g
}
gU= *_i32(a,uint32(a9))
if gU!=0{goto cA
}
hB=a9
hC=4
cB:qA=Fn5220(m,hB,hC)
a=m.M
qB=m.ExcPending
if qB!=0{goto a
}
*_i32(a,uint32(b)+340)=qA
aC=b
g:return aC
aV:return l0
aW:bi=0
goto aX
a:return 0
aY:cY=bj|128
*_i32(a,uint32(b)+16)=cY
if bj&4104!=8{*_i32(a,uint32(b)+216)=0
bk=cY
goto n
}
hI=Fn13884(m)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
*_i32(a,uint32(b)+216)=hI
hK= *_i32(a,uint32(b)+16)
bk=hK
goto n
aZ:hM= *(*int32)(unsafe.Add(a,_consts[5]))
hN= *_i32(a,uint32(af))
*_i32(a,uint32(hM+hN))=0
goto a0
a1:hP= *_i32(a,uint32(c0)+156)
if uint32(af)<uint32(hP){goto p
}
goto a2
a3:bl=0
goto a4
a5:hR=int32(*_u8(a,uint32(o)+4))
if hR&64!=0{goto H
}
hS= *_i32(a,uint32(o))
c2=hS-1
*_i32(a,uint32(o))=c2
if c2!=0{goto H
}
Fn11415(m,o)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
H: *_i32(a,uint32(b)+4)=bl
goto p
a6:hZ= *_i32(a,uint32(p)+16)
qD=Fn13773(m,p+20,hZ)
a=m.M
*_i64(a,uint32(p)+8)=qD
h0= *_i32(a,uint32(b)+4)
ag=h0
goto a7
I:c7=ag
c8=c4|342
goto ba
a8:c5= *(*int32)(unsafe.Add(a,_consts[0]))
if c5==0{goto I
}
h3=int32(*_u8(a,uint32(c5)+296))
if h3!=1{goto I
}
goto a9
bb:ic= *_i32(a,uint32(c9)+156)
if uint32(aE)<uint32(ic){goto c
}
goto bc
bd:bm=0
goto be
bf:ie=int32(*_u8(a,uint32(q)+4))
if ie&64!=0{goto J
}
ig= *_i32(a,uint32(q))
db=ig-1
*_i32(a,uint32(q))=db
if db!=0{goto J
}
Fn11415(m,q)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
J: *_i32(a,uint32(b)+8)=bm
goto c
bg:in= *_i32(a,uint32(r)+16)
qF=Fn13773(m,r+20,in)
a=m.M
*_i64(a,uint32(r)+8)=qF
io= *_i32(a,uint32(b)+8)
dd=io
goto bh
K:dh=bn
di=de|342
goto bk
bi:df= *(*int32)(unsafe.Add(a,_consts[0]))
if df==0{goto K
}
ir=int32(*_u8(a,uint32(df)+296))
if ir!=1{goto K
}
goto bj
bl:iu= *_i32(a,uint32(b)+64)
s=iu
dk=dj<<5
cC:iv=int32(*_u8(a,uint32(s+8)))
if iv!=0{goto cD
}
cE:du=32
dv=dk-du
if dv!=0{s=s+du
dk=dv
goto cC
}
goto bm
cD:k=s+24
bo= *_i32(a,uint32(k))
dl= *(*int32)(unsafe.Add(a,_consts[1]))
iw= *_i32(a,uint32(dl)+152)
if uint32(iw)<=uint32(bo){goto cF
}
cG:dm=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bo),int64(61)))
a=m.M
if dm==0{goto cH
}
iy= *_i32(a,uint32(dm))
bp=iy
cI:t= *_i32(a,uint32(k))
if bp!=0{goto cJ
}
iC= *_i32(a,uint32(t)+16)
u=Fn5221(m,t,iC+21)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
aG= *_i32(a,uint32(k))
iE=int32(*_u8(a,uint32(aG)+4))
if iE&64!=0{goto L
}
iF= *_i32(a,uint32(aG))
do=iF-1
*_i32(a,uint32(aG))=do
if do!=0{goto L
}
Fn11415(m,aG)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
L: *_i32(a,uint32(k))=u
qG= *_i64(a,uint32(u)+8)
if qG==0{goto cK
}
ah=u
cL: *_i32(a,uint32(ah))=2
iJ= *_i32(a,uint32(ah)+4)
dp=iJ&512
iK=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if iK==0{goto cM
}
cN:dr=86
*_i32(a,uint32(ah)+4)=dr
iM= *_i32(a,uint32(k))
ds=iM
dt=dp|dr
cO: *_i32(a,uint32(ds)+4)=dt
M:iN= *_i32(a,uint32(s))
iO=Fn5208(m,iN,b)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
*_i32(a,uint32(s))=iO
goto cE
cF:ix= *_i32(a,uint32(dl)+156)
if uint32(bo)<uint32(ix){goto M
}
goto cG
cH:bp=0
goto cI
cJ:iz=int32(*_u8(a,uint32(t)+4))
if iz&64!=0{goto N
}
iA= *_i32(a,uint32(t))
dn=iA-1
*_i32(a,uint32(t))=dn
if dn!=0{goto N
}
Fn11415(m,t)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
N: *_i32(a,uint32(k))=bp
goto M
cK:iH= *_i32(a,uint32(u)+16)
qH=Fn13773(m,u+20,iH)
a=m.M
*_i64(a,uint32(u)+8)=qH
iI= *_i32(a,uint32(k))
ah=iI
goto cL
O:ds=ah
dt=dp|342
goto cO
cM:dq= *(*int32)(unsafe.Add(a,_consts[0]))
if dq==0{goto O
}
iL=int32(*_u8(a,uint32(dq)+296))
if iL!=1{goto O
}
goto cN
bo:dC=0
br=dC
dD=dC
dE=dB
cP:i1= *_i32(a,uint32(b)+36)
dF=i1+br
i2=int32(*_u8(a,uint32(dF+8)))
if i2!=12{goto cQ
}
bs=dE
cR:dG=dD+1
if uint32(dG)<uint32(bs){br=br+16
dD=dG
dE=bs
goto cP
}
goto bp
cQ:Fn5209(m,dF)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
i4= *_i32(a,uint32(b)+28)
bs=i4
goto cR
bq:i5=Fn13884(m)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
dI=i5
goto br
bs:i8= *_i32(a,uint32(b)+176)
i=i8
dK=dJ<<5
cS:i9=int32(*_u8(a,uint32(i+8)))
if i9==0{goto e
}
l=i+24
bt= *_i32(a,uint32(l))
dL= *(*int32)(unsafe.Add(a,_consts[1]))
ja= *_i32(a,uint32(dL)+152)
if uint32(ja)<=uint32(bt){goto cT
}
cU:dM=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bt),int64(61)))
a=m.M
if dM==0{goto cV
}
jc= *_i32(a,uint32(dM))
bu=jc
cW:v= *_i32(a,uint32(l))
if bu!=0{goto cX
}
jg= *_i32(a,uint32(v)+16)
w=Fn5221(m,v,jg+21)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
aH= *_i32(a,uint32(l))
ji=int32(*_u8(a,uint32(aH)+4))
if ji&64!=0{goto P
}
jj= *_i32(a,uint32(aH))
dO=jj-1
*_i32(a,uint32(aH))=dO
if dO!=0{goto P
}
Fn11415(m,aH)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
P: *_i32(a,uint32(l))=w
qI= *_i64(a,uint32(w)+8)
if qI==0{goto cY
}
ai=w
cZ: *_i32(a,uint32(ai))=2
jn= *_i32(a,uint32(ai)+4)
dP=jn&512
jo=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if jo==0{goto c0
}
c1:dR=86
*_i32(a,uint32(ai)+4)=dR
jq= *_i32(a,uint32(l))
dS=jq
dT=dP|dR
c2: *_i32(a,uint32(dS)+4)=dT
Q:bv= *_i32(a,uint32(i))
dU=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bv),int64(61)))
a=m.M
if dU==0{goto c3
}
jr= *_i32(a,uint32(dU))
bw=jr
c4:if bw!=0{goto c5
}
dV= *_i32(a,uint32(bv)+24)
js=int32(*_u8(a,uint32(dV)+16))
if js&128!=0{goto c6
}
c7:ju=int32(*_u8(a,uint32(dV)))
if ju==1{goto e
}
jv= *(*int32)(unsafe.Add(a,_consts[0]))
jw=int32(*_u8(a,uint32(jv)+296))
if jw==0{goto c8
}
c9:jz= *_i32(a,uint32(i))
f=Fn5221(m,jz,40)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
*_i32(a,uint32(i))=f
Fn5209(m,f)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
jC= *_i32(a,uint32(f)+24)
d3=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(jC),int64(61)))
a=m.M
if d3==0{goto da
}
jD= *_i32(a,uint32(d3))
bz=jD
db:if bz!=0{goto dc
}
dd:d4= *_i32(a,uint32(f)+16)
if d4==0{goto b
}
jE=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
d5=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(d4),int64(61)))
a=m.M
if d5==0{goto de
}
jF= *_i32(a,uint32(d5))
aI=jF
df:if jE==1{goto dg
}
if aI!=0{goto i
}
ed= *_i32(a,uint32(f)+16)
Fn5226(m,ed,ed)
a=m.M
jX=m.ExcPending
if jX!=0{goto a
}
aK= *_i32(a,uint32(f)+16)
jY=int32(*_u8(a,uint32(aK)+4))
if jY&64!=0{goto i
}
jZ= *_i32(a,uint32(aK))
ee=jZ-1
*_i32(a,uint32(aK))=ee
if ee!=0{goto i
}
Fn11415(m,aK)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
i: *_i32(a,uint32(f)+16)=0
b:ef= *_i32(a,uint32(f)+20)
if ef!=0{goto dh
}
di:Fn5211(m,f+28)
a=m.M
j3=m.ExcPending
if j3!=0{goto a
}
e:eg=32
eh=dK-eg
if eh!=0{i=i+eg
dK=eh
goto cS
}
goto bt
cT:jb= *_i32(a,uint32(dL)+156)
if uint32(bt)<uint32(jb){goto Q
}
goto cU
cV:bu=0
goto cW
cX:jd=int32(*_u8(a,uint32(v)+4))
if jd&64!=0{goto R
}
je= *_i32(a,uint32(v))
dN=je-1
*_i32(a,uint32(v))=dN
if dN!=0{goto R
}
Fn11415(m,v)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
R: *_i32(a,uint32(l))=bu
goto Q
cY:jl= *_i32(a,uint32(w)+16)
qJ=Fn13773(m,w+20,jl)
a=m.M
*_i64(a,uint32(w)+8)=qJ
jm= *_i32(a,uint32(l))
ai=jm
goto cZ
S:dS=ai
dT=dP|342
goto c2
c0:dQ= *(*int32)(unsafe.Add(a,_consts[0]))
if dQ==0{goto S
}
jp=int32(*_u8(a,uint32(dQ)+296))
if jp!=1{goto S
}
goto c1
c3:bw=0
goto c4
c5: *_i32(a,uint32(i))=bw
goto e
c6:jt=int32(*_u8(a,uint32(bv)+12))
if jt&8==0{goto e
}
goto c7
c8:dW= *_i32(a,uint32(i))
bx= *(*int32)(unsafe.Add(a,_consts[6]))
if bx==0{goto j
}
dX= *_i32(a,uint32(bx)+4)
if dX<=0{goto j
}
jx= *_i32(a,uint32(bx))
by=jx
dY=dX
dj:dZ= *_i32(a,uint32(by))
d0= *_i32(a,uint32(dZ)+12)
if uint32(dW)<uint32(d0){goto T
}
jy= *_i32(a,uint32(dZ)+4)
if uint32(d0+jy)<=uint32(dW){goto T
}
d2=1
dk:if d2!=0{goto e
}
goto c9
j:d2=0
goto dk
T:d1=dY-1
if d1!=0{by=by+4
dY=d1
goto dj
}
goto j
da:bz=0
goto db
dc: *_i32(a,uint32(f)+24)=bz
goto dd
de:aI=0
goto df
dg:if aI!=0{goto dl
}
bA= *_i32(a,uint32(f)+16)
d6= *(*int32)(unsafe.Add(a,_consts[1]))
jG= *_i32(a,uint32(d6)+152)
if uint32(jG)<=uint32(bA){goto dm
}
dn:d7=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bA),int64(61)))
a=m.M
if d7==0{goto do
}
jI= *_i32(a,uint32(d7))
bB=jI
dp:x= *_i32(a,uint32(f)+16)
if bB!=0{goto dq
}
jM= *_i32(a,uint32(x)+16)
y=Fn5221(m,x,jM+21)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
aJ= *_i32(a,uint32(f)+16)
jO=int32(*_u8(a,uint32(aJ)+4))
if jO&64!=0{goto U
}
jP= *_i32(a,uint32(aJ))
d9=jP-1
*_i32(a,uint32(aJ))=d9
if d9!=0{goto U
}
Fn11415(m,aJ)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
U: *_i32(a,uint32(f)+16)=y
qK= *_i64(a,uint32(y)+8)
if qK==0{goto dr
}
aj=y
ds: *_i32(a,uint32(aj))=2
jT= *_i32(a,uint32(aj)+4)
ea=jT&512
jU=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if jU==0{goto dt
}
du:ec=86
*_i32(a,uint32(aj)+4)=ec
jW= *_i32(a,uint32(f)+16)
*_i32(a,uint32(jW)+4)=ea|ec
goto b
dl: *_i32(a,uint32(f)+16)=aI
goto b
dm:jH= *_i32(a,uint32(d6)+156)
if uint32(bA)<uint32(jH){goto b
}
goto dn
do:bB=0
goto dp
dq:jJ=int32(*_u8(a,uint32(x)+4))
if jJ&64!=0{goto V
}
jK= *_i32(a,uint32(x))
d8=jK-1
*_i32(a,uint32(x))=d8
if d8!=0{goto V
}
Fn11415(m,x)
a=m.M
jL=m.ExcPending
if jL!=0{goto a
}
V: *_i32(a,uint32(f)+16)=bB
goto b
dr:jR= *_i32(a,uint32(y)+16)
qL=Fn13773(m,y+20,jR)
a=m.M
*_i64(a,uint32(y)+8)=qL
jS= *_i32(a,uint32(f)+16)
aj=jS
goto ds
W: *_i32(a,uint32(aj)+4)=ea|342
goto b
dt:eb= *(*int32)(unsafe.Add(a,_consts[0]))
if eb==0{goto W
}
jV=int32(*_u8(a,uint32(eb)+296))
if jV!=1{goto W
}
goto du
dh:j1=Fn5210(m,ef)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
*_i32(a,uint32(f)+20)=j1
goto di
bu:j6= *_i32(a,uint32(b)+120)
z=j6
ej=ei<<5
dv:j7=int32(*_u8(a,uint32(z+8)))
if j7==0{goto X
}
bC= *_i32(a,uint32(z))
n=z+24
bD= *_i32(a,uint32(n))
ek= *(*int32)(unsafe.Add(a,_consts[1]))
j8= *_i32(a,uint32(ek)+152)
if uint32(j8)<=uint32(bD){goto dw
}
dx:el=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bD),int64(61)))
a=m.M
if el==0{goto dy
}
ka= *_i32(a,uint32(el))
bE=ka
dz:A= *_i32(a,uint32(n))
if bE!=0{goto dA
}
ke= *_i32(a,uint32(A)+16)
B=Fn5221(m,A,ke+21)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
aL= *_i32(a,uint32(n))
kg=int32(*_u8(a,uint32(aL)+4))
if kg&64!=0{goto Y
}
kh= *_i32(a,uint32(aL))
en=kh-1
*_i32(a,uint32(aL))=en
if en!=0{goto Y
}
Fn11415(m,aL)
a=m.M
ki=m.ExcPending
if ki!=0{goto a
}
Y: *_i32(a,uint32(n))=B
qM= *_i64(a,uint32(B)+8)
if qM==0{goto dB
}
ak=B
dC: *_i32(a,uint32(ak))=2
kl= *_i32(a,uint32(ak)+4)
eo=kl&512
km=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if km==0{goto dD
}
dE:eq=86
*_i32(a,uint32(ak)+4)=eq
ko= *_i32(a,uint32(n))
er=ko
es=eo|eq
dF: *_i32(a,uint32(er)+4)=es
Z:kp= *_i32(a,uint32(bC)+20)
if l0==kp{goto dG
}
eY=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bC),int64(61)))
a=m.M
if eY==0{goto dH
}
lj= *_i32(a,uint32(eY))
bO=lj
dI:if bO==0{goto X
}
eZ=bO
dJ: *_i32(a,uint32(z))=eZ
X:e0=32
e1=ej-e0
if e1!=0{z=z+e0
ej=e1
goto dv
}
goto bv
dw:j9= *_i32(a,uint32(ek)+156)
if uint32(bD)<uint32(j9){goto Z
}
goto dx
dy:bE=0
goto dz
dA:kb=int32(*_u8(a,uint32(A)+4))
if kb&64!=0{goto aa
}
kc= *_i32(a,uint32(A))
em=kc-1
*_i32(a,uint32(A))=em
if em!=0{goto aa
}
Fn11415(m,A)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
aa: *_i32(a,uint32(n))=bE
goto Z
dB:kj= *_i32(a,uint32(B)+16)
qN=Fn13773(m,B+20,kj)
a=m.M
*_i64(a,uint32(B)+8)=qN
kk= *_i32(a,uint32(n))
ak=kk
goto dC
ab:er=ak
es=eo|342
goto dF
dD:ep= *(*int32)(unsafe.Add(a,_consts[0]))
if ep==0{goto ab
}
kn=int32(*_u8(a,uint32(ep)+296))
if kn!=1{goto ab
}
goto dE
dG:c=Fn5221(m,bC,40)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
kr= *_i32(a,uint32(c)+20)
et=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(kr),int64(61)))
a=m.M
if et==0{goto dK
}
ks= *_i32(a,uint32(et))
al=ks
dL:if al!=0{goto dM
}
dN:bF= *_i32(a,uint32(c)+8)
eu= *(*int32)(unsafe.Add(a,_consts[1]))
kt= *_i32(a,uint32(eu)+152)
if uint32(kt)<=uint32(bF){goto dO
}
dP:ev=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(bF),int64(61)))
a=m.M
if ev==0{goto dQ
}
kv= *_i32(a,uint32(ev))
bG=kv
dR:C= *_i32(a,uint32(c)+8)
if bG!=0{goto dS
}
kz= *_i32(a,uint32(C)+16)
D=Fn5221(m,C,kz+21)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
aM= *_i32(a,uint32(c)+8)
kB=int32(*_u8(a,uint32(aM)+4))
if kB&64!=0{goto ac
}
kC= *_i32(a,uint32(aM))
ex=kC-1
*_i32(a,uint32(aM))=ex
if ex!=0{goto ac
}
Fn11415(m,aM)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
ac: *_i32(a,uint32(c)+8)=D
qO= *_i64(a,uint32(D)+8)
if qO==0{goto dT
}
am=D
dU: *_i32(a,uint32(am))=2
kG= *_i32(a,uint32(am)+4)
ey=kG&512
kH=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if kH==0{goto dV
}
dW:eA=86
*_i32(a,uint32(am)+4)=eA
kJ= *_i32(a,uint32(c)+8)
eB=kJ
eC=ey|eA
dX: *_i32(a,uint32(eB)+4)=eC
ad:an= *_i32(a,uint32(c)+12)
if an==0{goto f
}
kK=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if kK==1{goto dY
}
eK=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(an),int64(61)))
a=m.M
if eK==0{goto dZ
}
k2= *_i32(a,uint32(eK))
eL=k2
d0:if eL==0{goto d1
}
d2:aO= *_i32(a,uint32(c)+12)
k4=int32(*_u8(a,uint32(aO)+4))
if k4&64!=0{goto ae
}
k5= *_i32(a,uint32(aO))
eN=k5-1
*_i32(a,uint32(aO))=eN
if eN!=0{goto ae
}
Fn11415(m,aO)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
ae: *_i32(a,uint32(c)+12)=0
f:eO= *_i32(a,uint32(c)+16)
if eO!=0{goto d3
}
d4:eP= *_i32(a,uint32(c)+32)
if eP==0{goto af
}
eQ=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(eP),int64(61)))
a=m.M
if eQ==0{goto d5
}
k9= *_i32(a,uint32(eQ))
bI=k9
d6:if bI==0{goto af
}
*_i32(a,uint32(c)+32)=bI
af:eR= *_i32(a,uint32(c)+36)
if eR==0{goto ag
}
bJ=Fn5221(m,eR,8)
a=m.M
la=m.ExcPending
if la!=0{goto a
}
*_i32(a,uint32(c)+36)=bJ
eS= *_i32(a,uint32(bJ))
if eS!=0{goto d7
}
eV=bJ
d8:eW= *_i32(a,uint32(eV)+4)
if eW==0{goto ag
}
bM=Fn5208(m,eW,al)
a=m.M
le=m.ExcPending
if le!=0{goto a
}
lf= *_i32(a,uint32(bM)+52)
eX=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(lf),int64(61)))
a=m.M
if eX==0{goto d9
}
lg= *_i32(a,uint32(eX))
bN=lg
ea:if bN!=0{goto eb
}
ec:lh= *_i32(a,uint32(c)+36)
*_i32(a,uint32(lh)+4)=bM
ag:Fn5211(m,c+24)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
eZ=c
goto dJ
dK:al=0
goto dL
dM: *_i32(a,uint32(c)+20)=al
goto dN
dO:ku= *_i32(a,uint32(eu)+156)
if uint32(bF)<uint32(ku){goto ad
}
goto dP
dQ:bG=0
goto dR
dS:kw=int32(*_u8(a,uint32(C)+4))
if kw&64!=0{goto ah
}
kx= *_i32(a,uint32(C))
ew=kx-1
*_i32(a,uint32(C))=ew
if ew!=0{goto ah
}
Fn11415(m,C)
a=m.M
ky=m.ExcPending
if ky!=0{goto a
}
ah: *_i32(a,uint32(c)+8)=bG
goto ad
dT:kE= *_i32(a,uint32(D)+16)
qP=Fn13773(m,D+20,kE)
a=m.M
*_i64(a,uint32(D)+8)=qP
kF= *_i32(a,uint32(c)+8)
am=kF
goto dU
ai:eB=am
eC=ey|342
goto dX
dV:ez= *(*int32)(unsafe.Add(a,_consts[0]))
if ez==0{goto ai
}
kI=int32(*_u8(a,uint32(ez)+296))
if kI!=1{goto ai
}
goto dW
dY:eD= *(*int32)(unsafe.Add(a,_consts[1]))
kL= *_i32(a,uint32(eD)+152)
if uint32(kL)<=uint32(an){goto ed
}
ee:eE=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(an),int64(61)))
a=m.M
if eE==0{goto ef
}
kN= *_i32(a,uint32(eE))
bH=kN
eg:E= *_i32(a,uint32(c)+12)
if bH!=0{goto eh
}
kR= *_i32(a,uint32(E)+16)
F=Fn5221(m,E,kR+21)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
aN= *_i32(a,uint32(c)+12)
kT=int32(*_u8(a,uint32(aN)+4))
if kT&64!=0{goto aj
}
kU= *_i32(a,uint32(aN))
eG=kU-1
*_i32(a,uint32(aN))=eG
if eG!=0{goto aj
}
Fn11415(m,aN)
a=m.M
kV=m.ExcPending
if kV!=0{goto a
}
aj: *_i32(a,uint32(c)+12)=F
qQ= *_i64(a,uint32(F)+8)
if qQ==0{goto ei
}
ao=F
ej: *_i32(a,uint32(ao))=2
kY= *_i32(a,uint32(ao)+4)
eH=kY&512
kZ=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if kZ==0{goto ek
}
el:eJ=86
*_i32(a,uint32(ao)+4)=eJ
k1= *_i32(a,uint32(c)+12)
*_i32(a,uint32(k1)+4)=eH|eJ
goto f
ed:kM= *_i32(a,uint32(eD)+156)
if uint32(an)<uint32(kM){goto f
}
goto ee
ef:bH=0
goto eg
eh:kO=int32(*_u8(a,uint32(E)+4))
if kO&64!=0{goto ak
}
kP= *_i32(a,uint32(E))
eF=kP-1
*_i32(a,uint32(E))=eF
if eF!=0{goto ak
}
Fn11415(m,E)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
ak: *_i32(a,uint32(c)+12)=bH
goto f
ei:kW= *_i32(a,uint32(F)+16)
qR=Fn13773(m,F+20,kW)
a=m.M
*_i64(a,uint32(F)+8)=qR
kX= *_i32(a,uint32(c)+12)
ao=kX
goto ej
al: *_i32(a,uint32(ao)+4)=eH|342
goto f
ek:eI= *(*int32)(unsafe.Add(a,_consts[0]))
if eI==0{goto al
}
k0=int32(*_u8(a,uint32(eI)+296))
if k0!=1{goto al
}
goto el
dZ:eL=0
goto d0
d1:eM= *_i32(a,uint32(c)+12)
Fn5226(m,eM,eM)
a=m.M
k3=m.ExcPending
if k3!=0{goto a
}
goto d2
d3:k7=Fn5210(m,eO)
a=m.M
k8=m.ExcPending
if k8!=0{goto a
}
*_i32(a,uint32(c)+16)=k7
goto d4
d5:bI=0
goto d6
d7:bK=Fn5208(m,eS,al)
a=m.M
lb=m.ExcPending
if lb!=0{goto a
}
lc= *_i32(a,uint32(bK)+52)
eT=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(lc),int64(61)))
a=m.M
if eT==0{goto em
}
ld= *_i32(a,uint32(eT))
bL=ld
en:if bL!=0{goto eo
}
ep:eU= *_i32(a,uint32(c)+36)
*_i32(a,uint32(eU))=bK
eV=eU
goto d8
em:bL=0
goto en
eo: *_i32(a,uint32(bK)+52)=bL
goto ep
d9:bN=0
goto ea
eb: *_i32(a,uint32(bM)+52)=bN
goto ec
dH:bO=0
goto dI
bw:base.MemoryCopy(m,bQ,e2,bP)
goto bx
bz:bR=0
goto bA
bB:e9=24
ls=27990356
bS= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bS+e9
base.MemoryCopy(m,bS,e8,e9)
*_i32(a,uint32(b)+284)=bS
goto bC
bD:fb=16
lt=27990356
bT= *(*int32)(unsafe.Add(a,_consts[3]))
*(*int32)(unsafe.Add(a,_consts[3]))=bT+fb
base.MemoryCopy(m,bT,fa,fb)
*_i32(a,uint32(b)+288)=bT
goto bE
bF:bU=0
goto bG
bH:lv=int32(*_u8(a,uint32(G)+4))
if lv&64!=0{goto am
}
lw= *_i32(a,uint32(G))
ff=lw-1
*_i32(a,uint32(G))=ff
if ff!=0{goto am
}
Fn11415(m,G)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
am: *_i32(a,uint32(b)+360)=bU
goto w
bI:lD= *_i32(a,uint32(H)+16)
qT=Fn13773(m,H+20,lD)
a=m.M
*_i64(a,uint32(H)+8)=qT
lE= *_i32(a,uint32(b)+360)
fh=lE
goto bJ
an:fl=bV
fm=fi|342
goto bM
bK:fj= *(*int32)(unsafe.Add(a,_consts[0]))
if fj==0{goto an
}
lH=int32(*_u8(a,uint32(fj)+296))
if lH!=1{goto an
}
goto bL
bN:fn= *(*int32)(unsafe.Add(a,_consts[1]))
lK= *_i32(a,uint32(fn)+152)
if uint32(lK)<=uint32(ap){goto eq
}
er:fo=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(ap),int64(61)))
a=m.M
if fo==0{goto es
}
lM= *_i32(a,uint32(fo))
bW=lM
et:I= *_i32(a,uint32(b)+356)
if bW!=0{goto eu
}
lQ= *_i32(a,uint32(I)+16)
J=Fn5221(m,I,lQ+21)
a=m.M
lR=m.ExcPending
if lR!=0{goto a
}
aR= *_i32(a,uint32(b)+356)
lS=int32(*_u8(a,uint32(aR)+4))
if lS&64!=0{goto ao
}
lT= *_i32(a,uint32(aR))
fq=lT-1
*_i32(a,uint32(aR))=fq
if fq!=0{goto ao
}
Fn11415(m,aR)
a=m.M
lU=m.ExcPending
if lU!=0{goto a
}
ao: *_i32(a,uint32(b)+356)=J
qU= *_i64(a,uint32(J)+8)
if qU==0{goto ev
}
aq=J
ew: *_i32(a,uint32(aq))=2
lX= *_i32(a,uint32(aq)+4)
fr=lX&512
lY=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if lY==0{goto ex
}
ey:ft=86
*_i32(a,uint32(aq)+4)=ft
l1= *_i32(a,uint32(b)+356)
*_i32(a,uint32(l1)+4)=fr|ft
goto d
eq:lL= *_i32(a,uint32(fn)+156)
if uint32(ap)<uint32(lL){goto d
}
goto er
es:bW=0
goto et
eu:lN=int32(*_u8(a,uint32(I)+4))
if lN&64!=0{goto ap
}
lO= *_i32(a,uint32(I))
fp=lO-1
*_i32(a,uint32(I))=fp
if fp!=0{goto ap
}
Fn11415(m,I)
a=m.M
lP=m.ExcPending
if lP!=0{goto a
}
ap: *_i32(a,uint32(b)+356)=bW
goto d
ev:lV= *_i32(a,uint32(J)+16)
qV=Fn13773(m,J+20,lV)
a=m.M
*_i64(a,uint32(J)+8)=qV
lW= *_i32(a,uint32(b)+356)
aq=lW
goto ew
aq: *_i32(a,uint32(aq)+4)=fr|342
goto d
ex:fs= *(*int32)(unsafe.Add(a,_consts[0]))
if fs==0{goto aq
}
lZ=int32(*_u8(a,uint32(fs)+296))
if lZ!=1{goto aq
}
goto ey
bO:fv=0
goto bP
bQ:l7=Fn5210(m,fy)
a=m.M
l8=m.ExcPending
if l8!=0{goto a
}
*_i32(a,uint32(b)+344)=l7
goto bR
bT:md= *_i32(a,uint32(fB)+156)
if uint32(bX)<uint32(md){goto A
}
goto bU
bV:bY=0
goto bW
bX:mg=int32(*_u8(a,uint32(K)+4))
if mg&64!=0{goto ar
}
mh= *_i32(a,uint32(K))
fD=mh-1
*_i32(a,uint32(K))=fD
if fD!=0{goto ar
}
Fn11415(m,K)
a=m.M
mi=m.ExcPending
if mi!=0{goto a
}
ar:mj= *_i32(a,uint32(b)+328)
*_i32(a,uint32(mj+e))=bY
goto A
bY:mt= *_i32(a,uint32(ar)+16)
qX=Fn13773(m,ar+20,mt)
a=m.M
*_i64(a,uint32(ar)+8)=qX
mu= *_i32(a,uint32(b)+328)
mv= *_i32(a,uint32(mu+e))
fF=mv
goto bZ
as:fJ=bZ
fK=fG|342
goto b2
b0:fH= *(*int32)(unsafe.Add(a,_consts[0]))
if fH==0{goto as
}
mz=int32(*_u8(a,uint32(fH)+296))
if mz!=1{goto as
}
goto b1
b3:mE= *_i32(a,uint32(fL)+156)
if uint32(b0)<uint32(mE){goto C
}
goto b4
b5:b1=0
goto b6
b7:mH=int32(*_u8(a,uint32(L)+4))
if mH&64!=0{goto at
}
mI= *_i32(a,uint32(L))
fN=mI-1
*_i32(a,uint32(L))=fN
if fN!=0{goto at
}
Fn11415(m,L)
a=m.M
mJ=m.ExcPending
if mJ!=0{goto a
}
at:mK= *_i32(a,uint32(b)+328)
*_i32(a,uint32(mK+e+4))=b1
goto C
b8:mU= *_i32(a,uint32(as)+16)
qZ=Fn13773(m,as+20,mU)
a=m.M
*_i64(a,uint32(as)+8)=qZ
mV= *_i32(a,uint32(b)+328)
mW= *_i32(a,uint32(mV+e+4))
fQ=mW
goto b9
au:fU=b2
fV=fR|342
goto cc
ca:fS= *(*int32)(unsafe.Add(a,_consts[0]))
if fS==0{goto au
}
m0=int32(*_u8(a,uint32(fS)+296))
if m0!=1{goto au
}
goto cb
ce:m8= *_i32(a,uint32(f0)+156)
if uint32(b3)<uint32(m8){b8=fZ
goto E
}
goto cf
cg:b4=0
goto ch
ci:na=int32(*_u8(a,uint32(N)+4))
if na&64!=0{aV=b5
goto av
}
nb= *_i32(a,uint32(N))
f2=nb-1
*_i32(a,uint32(N))=f2
if f2!=0{aV=b5
goto av
}
Fn11415(m,N)
a=m.M
nc=m.ExcPending
if nc!=0{goto a
}
nd= *_i32(a,uint32(b)+332)
aV=nd
av: *_i32(a,uint32(g+aV-4))=b4
b8=aV
goto E
cj:nk= *_i32(a,uint32(O)+16)
q1=Fn13773(m,O+20,nk)
a=m.M
*_i64(a,uint32(O)+8)=q1
nl= *_i32(a,uint32(b)+332)
nm= *_i32(a,uint32(nl+g-4))
at=nm
goto ck
aw:f7=at
f8=f4|342
goto cn
cl:f5= *(*int32)(unsafe.Add(a,_consts[0]))
if f5==0{goto aw
}
np=int32(*_u8(a,uint32(f5)+296))
if np!=1{goto aw
}
goto cm
co:nu= *_i32(a,uint32(f9)+156)
if uint32(b9)<uint32(nu){goto G
}
goto cp
cq:ca=0
goto cr
cs:nw=int32(*_u8(a,uint32(P)+4))
if nw&64!=0{cc=cb
goto ax
}
nx= *_i32(a,uint32(P))
gb=nx-1
*_i32(a,uint32(P))=gb
if gb!=0{cc=cb
goto ax
}
Fn11415(m,P)
a=m.M
ny=m.ExcPending
if ny!=0{goto a
}
nz= *_i32(a,uint32(b)+332)
cc=nz
ax: *_i32(a,uint32(g+cc))=ca
goto G
ct:nG= *_i32(a,uint32(Q)+16)
q3=Fn13773(m,Q+20,nG)
a=m.M
*_i64(a,uint32(Q)+8)=q3
nH= *_i32(a,uint32(b)+332)
nI= *_i32(a,uint32(nH+g))
au=nI
goto cu
ay:gg=au
gh=gd|342
goto cx
cv:ge= *(*int32)(unsafe.Add(a,_consts[0]))
if ge==0{goto ay
}
nL=int32(*_u8(a,uint32(ge)+296))
if nL!=1{goto ay
}
goto cw
cy:gk= *_i32(a,uint32(aY))
if gk!=0{goto ez
}
gS=aY
gT=4
eA:pf=Fn5220(m,gS,gT)
a=m.M
pg=m.ExcPending
if pg!=0{goto a
}
*_i32(a,uint32(b)+336)=pf
goto cz
ez:d=0
cf=aY
gl=gk
eB:aZ= *_i32(a,uint32(gl))
if aZ==0{a1=cf
goto k
}
gm= *(*int32)(unsafe.Add(a,_consts[1]))
nR= *_i32(a,uint32(gm)+152)
if uint32(nR)<=uint32(aZ){goto eC
}
eD:gn=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(aZ),int64(61)))
a=m.M
if gn==0{goto eE
}
nT= *_i32(a,uint32(gn))
cg=nT
eF:ch= *_i32(a,uint32(b)+336)
ci= *_i32(a,uint32(ch+d))
R= *_i32(a,uint32(ci))
if cg!=0{goto eG
}
nY= *_i32(a,uint32(R)+16)
S=Fn5221(m,R,nY+21)
a=m.M
nZ=m.ExcPending
if nZ!=0{goto a
}
n0= *_i32(a,uint32(b)+336)
cl= *_i32(a,uint32(n0+d))
a0= *_i32(a,uint32(cl))
n1=int32(*_u8(a,uint32(a0)+4))
if n1&64!=0{cm=cl
goto az
}
n2= *_i32(a,uint32(a0))
gr=n2-1
*_i32(a,uint32(a0))=gr
if gr!=0{cm=cl
goto az
}
Fn11415(m,a0)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
n4= *_i32(a,uint32(b)+336)
n5= *_i32(a,uint32(n4+d))
cm=n5
az: *_i32(a,uint32(cm))=S
q4= *_i64(a,uint32(S)+8)
if q4==0{goto eH
}
av=S
eI: *_i32(a,uint32(av))=2
oa= *_i32(a,uint32(av)+4)
gs=oa&512
ob=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if ob==0{goto eJ
}
eK:gu=86
*_i32(a,uint32(av)+4)=gu
od= *_i32(a,uint32(b)+336)
oe= *_i32(a,uint32(od+d))
of= *_i32(a,uint32(oe))
gv=of
gw=gs|gu
eL: *_i32(a,uint32(gv)+4)=gw
og= *_i32(a,uint32(b)+336)
a1=og
k:cn= *_i32(a,uint32(d+a1))
a2= *_i32(a,uint32(cn)+4)
if a2==0{V=cn
goto l
}
gx= *(*int32)(unsafe.Add(a,_consts[1]))
oh= *_i32(a,uint32(gx)+152)
if uint32(oh)<=uint32(a2){goto eM
}
eN:gy=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(a2),int64(61)))
a=m.M
if gy==0{goto eO
}
oj= *_i32(a,uint32(gy))
co=oj
eP:ok= *_i32(a,uint32(b)+336)
cp= *_i32(a,uint32(ok+d))
T= *_i32(a,uint32(cp)+4)
if co!=0{goto eQ
}
oq= *_i32(a,uint32(T)+16)
U=Fn5221(m,T,oq+21)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
os= *_i32(a,uint32(b)+336)
cq= *_i32(a,uint32(os+d))
a4= *_i32(a,uint32(cq)+4)
ot=int32(*_u8(a,uint32(a4)+4))
if ot&64!=0{cr=cq
goto aA
}
ou= *_i32(a,uint32(a4))
gA=ou-1
*_i32(a,uint32(a4))=gA
if gA!=0{cr=cq
goto aA
}
Fn11415(m,a4)
a=m.M
ov=m.ExcPending
if ov!=0{goto a
}
ow= *_i32(a,uint32(b)+336)
ox= *_i32(a,uint32(ow+d))
cr=ox
aA: *_i32(a,uint32(cr)+4)=U
q6= *_i64(a,uint32(U)+8)
if q6==0{goto eR
}
aw=U
eS: *_i32(a,uint32(aw))=2
oC= *_i32(a,uint32(aw)+4)
gB=oC&512
oD=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if oD==0{goto eT
}
eU:gD=86
*_i32(a,uint32(aw)+4)=gD
oF= *_i32(a,uint32(b)+336)
oG= *_i32(a,uint32(oF+d))
oH= *_i32(a,uint32(oG)+4)
gE=oH
gF=gB|gD
eV: *_i32(a,uint32(gE)+4)=gF
oI= *_i32(a,uint32(b)+336)
oJ= *_i32(a,uint32(oI+d))
V=oJ
l:a5= *_i32(a,uint32(V)+8)
if a5==0{a8=V
goto m
}
gG= *(*int32)(unsafe.Add(a,_consts[1]))
oK= *_i32(a,uint32(gG)+152)
if uint32(oK)<=uint32(a5){goto eW
}
eX:gH=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(a5),int64(61)))
a=m.M
if gH==0{goto eY
}
oM= *_i32(a,uint32(gH))
cs=oM
eZ:oN= *_i32(a,uint32(b)+336)
ct= *_i32(a,uint32(oN+d))
W= *_i32(a,uint32(ct)+8)
if cs!=0{goto e0
}
oT= *_i32(a,uint32(W)+16)
X=Fn5221(m,W,oT+21)
a=m.M
oU=m.ExcPending
if oU!=0{goto a
}
oV= *_i32(a,uint32(b)+336)
cu= *_i32(a,uint32(oV+d))
a7= *_i32(a,uint32(cu)+8)
oW=int32(*_u8(a,uint32(a7)+4))
if oW&64!=0{cv=cu
goto aB
}
oX= *_i32(a,uint32(a7))
gJ=oX-1
*_i32(a,uint32(a7))=gJ
if gJ!=0{cv=cu
goto aB
}
Fn11415(m,a7)
a=m.M
oY=m.ExcPending
if oY!=0{goto a
}
oZ= *_i32(a,uint32(b)+336)
o0= *_i32(a,uint32(oZ+d))
cv=o0
aB: *_i32(a,uint32(cv)+8)=X
q8= *_i64(a,uint32(X)+8)
if q8==0{goto e1
}
ax=X
e2: *_i32(a,uint32(ax))=2
o5= *_i32(a,uint32(ax)+4)
gK=o5&512
o6=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if o6==0{goto e3
}
e4:gM=86
*_i32(a,uint32(ax)+4)=gM
o8= *_i32(a,uint32(b)+336)
o9= *_i32(a,uint32(o8+d))
pa= *_i32(a,uint32(o9)+8)
gN=pa
gO=gK|gM
e5: *_i32(a,uint32(gN)+4)=gO
pb= *_i32(a,uint32(b)+336)
pc= *_i32(a,uint32(pb+d))
a8=pc
m:pd=Fn5220(m,a8,16)
a=m.M
pe=m.ExcPending
if pe!=0{goto a
}
cw= *_i32(a,uint32(b)+336)
gP=cw+d
*_i32(a,uint32(gP))=pd
gQ=4
gR= *_i32(a,uint32(gP+gQ))
if gR!=0{d=d+gQ
cf=cw
gl=gR
goto eB
}
gS=cw
gT=d+8
goto eA
eC:nS= *_i32(a,uint32(gm)+156)
if uint32(aZ)<uint32(nS){a1=cf
goto k
}
goto eD
eE:cg=0
goto eF
eG:nU=int32(*_u8(a,uint32(R)+4))
if nU&64!=0{cj=ch
ck=ci
goto aC
}
nV= *_i32(a,uint32(R))
gp=nV-1
*_i32(a,uint32(R))=gp
if gp!=0{cj=ch
ck=ci
goto aC
}
Fn11415(m,R)
a=m.M
nW=m.ExcPending
if nW!=0{goto a
}
gq= *_i32(a,uint32(b)+336)
nX= *_i32(a,uint32(gq+d))
cj=gq
ck=nX
aC: *_i32(a,uint32(ck))=cg
a1=cj
goto k
eH:n6= *_i32(a,uint32(S)+16)
q5=Fn13773(m,S+20,n6)
a=m.M
*_i64(a,uint32(S)+8)=q5
n7= *_i32(a,uint32(b)+336)
n8= *_i32(a,uint32(n7+d))
n9= *_i32(a,uint32(n8))
av=n9
goto eI
aD:gv=av
gw=gs|342
goto eL
eJ:gt= *(*int32)(unsafe.Add(a,_consts[0]))
if gt==0{goto aD
}
oc=int32(*_u8(a,uint32(gt)+296))
if oc!=1{goto aD
}
goto eK
eM:oi= *_i32(a,uint32(gx)+156)
if uint32(a2)<uint32(oi){V=cn
goto l
}
goto eN
eO:co=0
goto eP
eQ:ol=int32(*_u8(a,uint32(T)+4))
if ol&64!=0{a3=cp
goto aE
}
om= *_i32(a,uint32(T))
gz=om-1
*_i32(a,uint32(T))=gz
if gz!=0{a3=cp
goto aE
}
Fn11415(m,T)
a=m.M
on=m.ExcPending
if on!=0{goto a
}
oo= *_i32(a,uint32(b)+336)
op= *_i32(a,uint32(oo+d))
a3=op
aE: *_i32(a,uint32(a3)+4)=co
V=a3
goto l
eR:oy= *_i32(a,uint32(U)+16)
q7=Fn13773(m,U+20,oy)
a=m.M
*_i64(a,uint32(U)+8)=q7
oz= *_i32(a,uint32(b)+336)
oA= *_i32(a,uint32(oz+d))
oB= *_i32(a,uint32(oA)+4)
aw=oB
goto eS
aF:gE=aw
gF=gB|342
goto eV
eT:gC= *(*int32)(unsafe.Add(a,_consts[0]))
if gC==0{goto aF
}
oE=int32(*_u8(a,uint32(gC)+296))
if oE!=1{goto aF
}
goto eU
eW:oL= *_i32(a,uint32(gG)+156)
if uint32(a5)<uint32(oL){a8=V
goto m
}
goto eX
eY:cs=0
goto eZ
e0:oO=int32(*_u8(a,uint32(W)+4))
if oO&64!=0{a6=ct
goto aG
}
oP= *_i32(a,uint32(W))
gI=oP-1
*_i32(a,uint32(W))=gI
if gI!=0{a6=ct
goto aG
}
Fn11415(m,W)
a=m.M
oQ=m.ExcPending
if oQ!=0{goto a
}
oR= *_i32(a,uint32(b)+336)
oS= *_i32(a,uint32(oR+d))
a6=oS
aG: *_i32(a,uint32(a6)+8)=cs
a8=a6
goto m
e1:o1= *_i32(a,uint32(X)+16)
q9=Fn13773(m,X+20,o1)
a=m.M
*_i64(a,uint32(X)+8)=q9
o2= *_i32(a,uint32(b)+336)
o3= *_i32(a,uint32(o2+d))
o4= *_i32(a,uint32(o3)+8)
ax=o4
goto e2
aH:gN=ax
gO=gK|342
goto e5
e3:gL= *(*int32)(unsafe.Add(a,_consts[0]))
if gL==0{goto aH
}
o7=int32(*_u8(a,uint32(gL)+296))
if o7!=1{goto aH
}
goto e4
cA:gV=gU
gW=a9
ba=0
e6:cx= *_i32(a,uint32(gV))
gX= *(*int32)(unsafe.Add(a,_consts[1]))
ph= *_i32(a,uint32(gX)+152)
if uint32(ph)<=uint32(cx){goto e7
}
e8:gY=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(cx),int64(61)))
a=m.M
if gY==0{goto e9
}
pj= *_i32(a,uint32(gY))
cy=pj
fa:cz= *_i32(a,uint32(b)+340)
Y=ba<<2
cA= *_i32(a,uint32(cz+Y))
Z= *_i32(a,uint32(cA))
if cy!=0{goto fb
}
po= *_i32(a,uint32(Z)+16)
aa=Fn5221(m,Z,po+21)
a=m.M
pp=m.ExcPending
if pp!=0{goto a
}
pq= *_i32(a,uint32(b)+340)
cD= *_i32(a,uint32(pq+Y))
bb= *_i32(a,uint32(cD))
pr=int32(*_u8(a,uint32(bb)+4))
if pr&64!=0{cE=cD
goto aI
}
ps= *_i32(a,uint32(bb))
g1=ps-1
*_i32(a,uint32(bb))=g1
if g1!=0{cE=cD
goto aI
}
Fn11415(m,bb)
a=m.M
pt=m.ExcPending
if pt!=0{goto a
}
pu= *_i32(a,uint32(b)+340)
pv= *_i32(a,uint32(pu+Y))
cE=pv
aI: *_i32(a,uint32(cE))=aa
ra= *_i64(a,uint32(aa)+8)
if ra==0{goto fc
}
ay=aa
fd: *_i32(a,uint32(ay))=2
pA= *_i32(a,uint32(ay)+4)
g2=pA&512
pB=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if pB==0{goto fe
}
ff:g4=86
*_i32(a,uint32(ay)+4)=g4
pD= *_i32(a,uint32(b)+340)
pE= *_i32(a,uint32(pD+Y))
pF= *_i32(a,uint32(pE))
g5=pF
g6=g2|g4
fg: *_i32(a,uint32(g5)+4)=g6
pG= *_i32(a,uint32(b)+340)
bc=pG
aJ:h=ba<<2
g7= *_i32(a,uint32(bc+h))
cF= *_i32(a,uint32(g7)+4)
g8= *(*int32)(unsafe.Add(a,_consts[1]))
pH= *_i32(a,uint32(g8)+152)
if uint32(pH)<=uint32(cF){goto fh
}
fi:g9=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(cF),int64(61)))
a=m.M
if g9==0{goto fj
}
pJ= *_i32(a,uint32(g9))
cG=pJ
fk:cH= *_i32(a,uint32(b)+340)
cI= *_i32(a,uint32(cH+h))
ab= *_i32(a,uint32(cI)+4)
if cG!=0{goto fl
}
pO= *_i32(a,uint32(ab)+16)
ac=Fn5221(m,ab,pO+21)
a=m.M
pP=m.ExcPending
if pP!=0{goto a
}
pQ= *_i32(a,uint32(b)+340)
cK= *_i32(a,uint32(pQ+h))
be= *_i32(a,uint32(cK)+4)
pR=int32(*_u8(a,uint32(be)+4))
if pR&64!=0{cL=cK
goto aK
}
pS= *_i32(a,uint32(be))
hc=pS-1
*_i32(a,uint32(be))=hc
if hc!=0{cL=cK
goto aK
}
Fn11415(m,be)
a=m.M
pT=m.ExcPending
if pT!=0{goto a
}
pU= *_i32(a,uint32(b)+340)
pV= *_i32(a,uint32(pU+h))
cL=pV
aK: *_i32(a,uint32(cL)+4)=ac
rc= *_i64(a,uint32(ac)+8)
if rc==0{goto fm
}
az=ac
fn: *_i32(a,uint32(az))=2
p0= *_i32(a,uint32(az)+4)
hd=p0&512
p1=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if p1==0{goto fo
}
fp:hf=86
*_i32(a,uint32(az)+4)=hf
p3= *_i32(a,uint32(b)+340)
p4= *_i32(a,uint32(p3+h))
p5= *_i32(a,uint32(p4)+4)
hg=p5
hh=hd|hf
fq: *_i32(a,uint32(hg)+4)=hh
hi= *_i32(a,uint32(b)+340)
p6= *_i32(a,uint32(hi+h))
cM=hi
aA=p6
aL:p7= *_i32(a,uint32(aA)+8)
if p7!=0{goto fr
}
hy=aA
hz=12
fs:qy=Fn5220(m,hy,hz)
a=m.M
qz=m.ExcPending
if qz!=0{goto a
}
bh= *_i32(a,uint32(b)+340)
*_i32(a,uint32(bh+h))=qy
cW=ba+1
hA= *_i32(a,uint32(bh+cW<<2))
if hA!=0{gV=hA
gW=bh
ba=cW
goto e6
}
hB=bh
hC=cW<<2+4
goto cB
e7:pi= *_i32(a,uint32(gX)+156)
if uint32(cx)<uint32(pi){bc=gW
goto aJ
}
goto e8
e9:cy=0
goto fa
fb:pk=int32(*_u8(a,uint32(Z)+4))
if pk&64!=0{cB=cz
cC=cA
goto aM
}
pl= *_i32(a,uint32(Z))
gZ=pl-1
*_i32(a,uint32(Z))=gZ
if gZ!=0{cB=cz
cC=cA
goto aM
}
Fn11415(m,Z)
a=m.M
pm=m.ExcPending
if pm!=0{goto a
}
g0= *_i32(a,uint32(b)+340)
pn= *_i32(a,uint32(g0+Y))
cB=g0
cC=pn
aM: *_i32(a,uint32(cC))=cy
bc=cB
goto aJ
fc:pw= *_i32(a,uint32(aa)+16)
rb=Fn13773(m,aa+20,pw)
a=m.M
*_i64(a,uint32(aa)+8)=rb
px= *_i32(a,uint32(b)+340)
py= *_i32(a,uint32(px+Y))
pz= *_i32(a,uint32(py))
ay=pz
goto fd
aN:g5=ay
g6=g2|342
goto fg
fe:g3= *(*int32)(unsafe.Add(a,_consts[0]))
if g3==0{goto aN
}
pC=int32(*_u8(a,uint32(g3)+296))
if pC!=1{goto aN
}
goto ff
fh:pI= *_i32(a,uint32(g8)+156)
if uint32(cF)<uint32(pI){cM=bc
aA=g7
goto aL
}
goto fi
fj:cG=0
goto fk
fl:pK=int32(*_u8(a,uint32(ab)+4))
if pK&64!=0{cJ=cH
bd=cI
goto aO
}
pL= *_i32(a,uint32(ab))
ha=pL-1
*_i32(a,uint32(ab))=ha
if ha!=0{cJ=cH
bd=cI
goto aO
}
Fn11415(m,ab)
a=m.M
pM=m.ExcPending
if pM!=0{goto a
}
hb= *_i32(a,uint32(b)+340)
pN= *_i32(a,uint32(hb+h))
cJ=hb
bd=pN
aO: *_i32(a,uint32(bd)+4)=cG
cM=cJ
aA=bd
goto aL
fm:pW= *_i32(a,uint32(ac)+16)
rd=Fn13773(m,ac+20,pW)
a=m.M
*_i64(a,uint32(ac)+8)=rd
pX= *_i32(a,uint32(b)+340)
pY= *_i32(a,uint32(pX+h))
pZ= *_i32(a,uint32(pY)+4)
az=pZ
goto fn
aP:hg=az
hh=hd|342
goto fq
fo:he= *(*int32)(unsafe.Add(a,_consts[0]))
if he==0{goto aP
}
p2=int32(*_u8(a,uint32(he)+296))
if p2!=1{goto aP
}
goto fp
fr:j=12
hj=cM
hk=aA
hl=0
ft:cN= *_i32(a,uint32(j+hk))
hm= *(*int32)(unsafe.Add(a,_consts[1]))
p8= *_i32(a,uint32(hm)+152)
if uint32(p8)<=uint32(cN){goto fu
}
fv:hn=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(cN),int64(61)))
a=m.M
if hn==0{goto fw
}
qa= *_i32(a,uint32(hn))
cO=qa
fx:cP= *_i32(a,uint32(b)+340)
cQ= *_i32(a,uint32(cP+h))
ad= *_i32(a,uint32(cQ+j))
if cO!=0{goto fy
}
qf= *_i32(a,uint32(ad)+16)
ae=Fn5221(m,ad,qf+21)
a=m.M
qg=m.ExcPending
if qg!=0{goto a
}
qh= *_i32(a,uint32(b)+340)
cT= *_i32(a,uint32(qh+h))
bf= *_i32(a,uint32(cT+j))
qi=int32(*_u8(a,uint32(bf)+4))
if qi&64!=0{cU=cT
goto aQ
}
qj= *_i32(a,uint32(bf))
hq=qj-1
*_i32(a,uint32(bf))=hq
if hq!=0{cU=cT
goto aQ
}
Fn11415(m,bf)
a=m.M
qk=m.ExcPending
if qk!=0{goto a
}
ql= *_i32(a,uint32(b)+340)
qm= *_i32(a,uint32(ql+h))
cU=qm
aQ: *_i32(a,uint32(j+cU))=ae
re= *_i64(a,uint32(ae)+8)
if re==0{goto fz
}
aB=ae
fA: *_i32(a,uint32(aB))=2
qr= *_i32(a,uint32(aB)+4)
hr=qr&512
qs=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if qs==0{goto fB
}
aR:ht=86
*_i32(a,uint32(aB)+4)=ht
qu= *_i32(a,uint32(b)+340)
qv= *_i32(a,uint32(qu+h))
qw= *_i32(a,uint32(qv+j))
hu=qw
hv=hr|ht
fC: *_i32(a,uint32(hu)+4)=hv
qx= *_i32(a,uint32(b)+340)
bg=qx
aS:hw=hl+1
cV= *_i32(a,uint32(h+bg))
hx= *_i32(a,uint32(cV)+8)
if uint32(hw)<uint32(hx){j=j+4
hj=bg
hk=cV
hl=hw
goto ft
}
hy=cV
hz=hx<<2+12
goto fs
fu:p9= *_i32(a,uint32(hm)+156)
if uint32(cN)<uint32(p9){bg=hj
goto aS
}
goto fv
fw:cO=0
goto fx
fy:qb=int32(*_u8(a,uint32(ad)+4))
if qb&64!=0{cR=cQ
cS=cP
goto aT
}
qc= *_i32(a,uint32(ad))
ho=qc-1
*_i32(a,uint32(ad))=ho
if ho!=0{cR=cQ
cS=cP
goto aT
}
Fn11415(m,ad)
a=m.M
qd=m.ExcPending
if qd!=0{goto a
}
hp= *_i32(a,uint32(b)+340)
qe= *_i32(a,uint32(hp+h))
cR=qe
cS=hp
aT: *_i32(a,uint32(cR+j))=cO
bg=cS
goto aS
fz:qn= *_i32(a,uint32(ae)+16)
rf=Fn13773(m,ae+20,qn)
a=m.M
*_i64(a,uint32(ae)+8)=rf
qo= *_i32(a,uint32(b)+340)
qp= *_i32(a,uint32(qo+h))
qq= *_i32(a,uint32(qp+j))
aB=qq
goto fA
aU:hu=aB
hv=hr|342
goto fC
fB:hs= *(*int32)(unsafe.Add(a,_consts[0]))
if hs==0{goto aU
}
qt=int32(*_u8(a,uint32(hs)+296))
if qt!=1{goto aU
}
goto aR
goto aR
}
func Fn7550(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var B,dm,dn,do,b,c,d,e,f,g,h,i,j,k,l,bi int32
var bj,E,ab,af,bk,F,aB,dp,bl,aC,bm,ag,ah,bn,dq,dr int32
var bo,aD,bp,aE,O,ds,dt,bq,aF,du,ai,dv,dw,br,dx,aj int32
var dy,dz,bs,dA,bt,q,dB,aG,aH,aI,dC,bu,aJ,bv,P,bw int32
var dD,aK,dE,dF,bx,aL,Q,by,dG,dH,bz,dI,bA,dJ,bB,bC int32
var ak,dK,bD,aM,G,dL,dM,dN,dO,dP,aN,dQ,bE,dR,dS,dT int32
var dU,dV,dW,R,bF,dX,dY,bG,dZ,bH,d0,bI,bJ,al,d1,bK int32
var aO,H,d2,d3,d4,d5,d6,aP,d7,bL,d8,d9,ea,eb,aQ,bM int32
var ec,aR,bN,S,bO,ed,aS,ee,ef,bP,aT,am,T,bQ,eg,eh int32
var bR,ei,bS,ej,bT,bU,an,ek,bV,aU,I,el,em,en,eo,ep int32
var aV,eq,bW,bX,er,ao,bY,ap,es,et,aW,eu,bZ,b0,ev,ew int32
var ex,ey,ez,U,eA,eB,eC,eD,V,b1,eE,eF,b2,eG,b3,eH int32
var b4,b5,aq,eI,b6,aX,J,eJ,eK,eL,eM,eN,aY,eO,b7,eP int32
var eQ,eR,eS,eT,eU,eV,eW,aZ,b8,W,b9,eX,a0,eY,eZ,ca int32
var a1,X,cb,e0,e1,cc,e2,cd,e3,ce,cf,ar,e4,cg,a2,K int32
var e5,e6,e7,e8,e9,a3,fa,ch,fb,fc,fd,a4,ci,fe,cj,ff int32
var fg,fh,y,L,ck,fi,fj,fk,fl,fm,fn,fo,cl,fp,fq,fr int32
var fs,ft,as,cm,fu,fv,a5,cn,Y,co,fw,a6,fx,fy,cp,a7 int32
var Z,cq,fz,fA,cr,fB,cs,fC,ct,cu,at,fD,cv,a8,N,fE int32
var fF,fG,fH,fI,a9,fJ,cw,fK,fL,fM,cx,fN,cy,fO,fP,fQ int32
var cz,D,fR,fS,fT,fU,cA,fV,fW,cB,fX,cC,fY,cD,cE,au int32
var fZ,cF,ba,av,f0,cG,f1,cH,f2,f3,f4,C,f5,cI,f6,f7 int32
var f8,cJ,f9,cK,ga,gb,gc,cL,gd,cM,ge,gf,gg,cN,gh,cO int32
var gi,gj,gk,cP,gl,gm,cQ,gn,gp,cR,gq,gr,cS,gs,gt,cT int32
var gu,cU,gv,gw,gx,cV,gy,ac,gz,gA,gB,gC,gD,cW,cX,cY int32
var aw,gE,gF,gG,cZ,c0,z,c1,r,s,t,u,c2,o,A,v int32
var p,w,bb,c3,gH,x,c4,c5,ax,c6,gI,c7,bc,c8,aa,bd int32
var gJ,gK,gL,c9,da,ad,be,ay,gM,gN,gO,gP,gQ,gR,gS,db int32
var dc,gT,gU,gV,dd,de,gW,gX,gY,gZ,df,g0,ae,dg,g1,g2 int32
var g3,dh,di,bf,dj,dk,g4,bg,g5,g6,g7,g8,g9,ha,hb,hc int32
var hd,he,hf int32
var n,dl,hg,hh,bh,hi,hj,hk,hl,hm,az,hn,ho,hp,hq,hr int64
var hs,ht,hu,aA,hv,hw,hx int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dU,ev,ex,eU,fg,fs,fP,fU,f2,gf,gs,gF,gP,gR,hg
B=0
dm=m.G0
dn=m.G4
if dm-dn<65536{goto an
}
do=m.G0
b=do-352
m.G0=b
n=base.I64_extend_i32_u(l2)
c=B
d=B
e=B
f=B
g=B
h=B
i=B
j=B
k=B
l=B
bi= -1
bj=B
ao:if bi!=1{goto ap
}
c0=c
z=f
c1=h
r=i
s=j
t=k
u=l
c2=1
aq:o=c0
A=d
v=e
p=g
w=c1
bb=c2
c3=bj
F:if bb==0{goto ar
}
if c3!=0{goto as
}
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+316)=v
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
*_i32(a,uint32(b)+320)=A
gT= *_i32(a,uint32(A)+32)
Fn7547(m,b+232,gT,v)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[7]))=p
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+316)=v
*_i32(a,uint32(b)+320)=A
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
Fn15359(m,v)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
dd= *_i32(a,uint32(A))
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+316)=v
*_i32(a,uint32(b)+320)=A
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
de= *_i32(a,uint32(l0))
gW= *_i32(a,uint32(de)+16)
gX=Fn37997(m,dd)
a=m.M
*_i32(a,uint32(b)+316)=v
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+320)=A
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
Fn11631(m,gW,de,dd,gX,b+232)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
gZ=int32(*_u8(a,uint32(r)))
if gZ==0{ae=A
goto h
}
df= *_i32(a,uint32(b)+232)
g0= *_i32(a,uint32(df))
*_i32(a,uint32(df))=g0-1
ae=A
h:dg=w-1
if dg!=0{goto at
}
b:m.G0=b+352
return l0
an:base.Wasm_trap_unreachable()
for{}
a:g3=int32(m.ExcTag)
hx=int64(m.ExcVals[0])
m.ExcPending=0
if g3==0{goto au
}
m.ExcPending=1
av:return 0
d:if E!=0{goto aw
}
*_i32(a,uint32(l0)+8)=1
if l2==0{goto b
}
a5= *_i32(a,uint32(l2)+44)
if a5==0{goto G
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
cn=8991167
if a5!=0{goto ax
}
ay:a7=0
H:if a7==0{goto G
}
*_i32(a,uint32(l0)+8)=1
goto b
k:dy=int32(*_u8(a,uint32(aj)+8))
if dy!=6{q=ab
goto d
}
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
dz= *_i32(a,uint32(aj))
bs=Fn12035(m,dz,4)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if bs!=0{goto az
}
bt=ab
aA:q=bt
goto d
I:dx= *_i32(a,uint32(br))
aj=dx+8
goto k
ap:E= *_i32(a,uint32(l1)+16)
if l3!=0{q=l3
goto d
}
ab= *(*int32)(unsafe.Add(a,_consts[8]))
af= *(*int32)(unsafe.Add(a,_consts[9]))
if af==0{q=ab
goto d
}
bk= *_i32(a,uint32(l1)+4)
if bk==0{q=ab
goto d
}
F= *_i32(a,uint32(l1)+12)
if F!=0{goto aB
}
bq=af
aF=bk
aC: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
du=Fn37997(m,aF)
a=m.M
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
ai=Fn13251(m,bq,aF,du)
a=m.M
if ai==0{q=ab
goto d
}
dv=int32(*_u8(a,uint32(ai)+8))
if dv!=10{aj=ai
goto k
}
br=ai
goto I
aD:dw=int32(*_u8(a,uint32(O)+8))
if dw==10{br=O
goto I
}
aj=O
goto k
aB: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
dl= *_i64(a,uint32(F)+8)
if dl==0{goto aE
}
bh=dl
aF:aB= *_i32(a,uint32(af)+16)
dp= *_i32(a,uint32(af)+12)
bl= *_i32(a,uint32(aB+(dp|base.I32_wrap_i64(bh))<<2))
if bl== -1{goto aG
}
aC=bl+aB
bm= *_i32(a,uint32(aC)+24)
if bm==F{aE=aC
goto J
}
ag=aC
ah=bm
aH:hi= *_i64(a,uint32(ag)+16)
if hi!=bh{goto l
}
if ah==0{goto l
}
bn= *_i32(a,uint32(ah)+16)
dq= *_i32(a,uint32(F)+16)
if bn!=dq{goto l
}
dr=Fn37983(m,ah+20,F+20,bn)
a=m.M
if dr==0{aE=ag
goto J
}
l:bo= *_i32(a,uint32(ag)+12)
if bo== -1{goto aI
}
aD=bo+aB
bp= *_i32(a,uint32(aD)+24)
if bp!=F{ag=aD
ah=bp
goto aH
}
aE=aD
J:O=aE
K:if O!=0{goto aD
}
ds= *(*int32)(unsafe.Add(a,_consts[9]))
dt= *_i32(a,uint32(l1)+4)
bq=ds
aF=dt
goto aC
aE:hg=Fn13772(m,F)
a=m.M
hh= *_i64(a,uint32(F)+8)
bh=hh
goto aF
aG:O=0
goto K
aI:O=0
goto K
az:bt=bs
goto aA
aw:dB= *_i32(a,uint32(E))
switch dB-4{case 0:goto aJ
case 1:goto aK
default:}
i: *_i32(a,uint32(l0)+8)=1
if l2==0{goto b
}
aZ= *_i32(a,uint32(l2)+44)
if aZ==0{goto L
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
b8=8991167
if aZ!=0{goto aL
}
aM:a1=0
M:if a1==0{goto L
}
*_i32(a,uint32(l0)+8)=1
goto b
c:ck= *_i32(a,uint32(E)+32)
if ck==0{goto f
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=y
Fn7591(m,l0,ck,l2)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
if L==0{goto f
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=y
fj=Fn7552(m,l0,8406301,b+296)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
if fj==0{goto aN
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=y
fo=int32(*_u8(a,uint32(l0)+8))
switch fo-7{case 0:goto aO
case 1:goto aP
default:}
f:as= *_i32(a,uint32(E)+20)
if as==0{goto b
}
cm= *_i32(a,uint32(as)+20)
if cm==0{goto b
}
fu= *_i32(a,uint32(as)+8)
fv= *_i32(a,uint32(as)+16)
c0=fv
z=y
c1=cm
r=b+241
s=b+240
t=l2+44
u=32-fu<<2&16
c2=0
goto aq
aK:aQ= *_i32(a,uint32(E)+28)
if aQ==0{goto i
}
if l1==aQ{goto i
}
bM= *_i32(a,uint32(aQ)+16)
if bM==0{goto N
}
ec= *_i32(a,uint32(bM))
if uint32(ec)<3{goto N
}
if l2==0{goto aQ
}
aR= *_i32(a,uint32(l2)+44)
if aR==0{goto O
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
bN=8991167
if aR!=0{goto aR
}
aS:aT=0
P:if aT==0{goto O
}
*_i32(a,uint32(l0)+8)=1
goto b
aJ:aG= *_i32(a,uint32(E)+28)
if aG==0{goto i
}
if l1==aG{goto i
}
aH=aG
aT:aI= *_i32(a,uint32(aH)+16)
if aI==0{goto Q
}
dC= *_i32(a,uint32(aI))
if uint32(dC)<3{goto Q
}
bu= *_i32(a,uint32(aI)+28)
if bu!=0{aH=bu
goto aT
}
*_i32(a,uint32(l0)+8)=1
if l2==0{goto b
}
aJ= *_i32(a,uint32(l2)+44)
if aJ==0{goto aU
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
bv=8991167
if aJ!=0{goto aV
}
aW:aL=0
R:if aL!=0{*_i32(a,uint32(l0)+8)=1
goto b
}
aU:R= *(*int32)(unsafe.Add(a,_consts[10]))
if R==0{goto m
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
bF=0
dX=int32(*_u8(a,uint32(R)+8))
if dX&4!=0{goto aX
}
bH= *_i32(a,uint32(R)+16)
d0= *_i32(a,uint32(R)+12)
bI= *_i32(a,uint32(bH+(d0|base.I32_wrap_i64(n))<<2))
if bI== -1{aO=bF
goto n
}
bJ=bI
aY:al=bJ+bH
hm= *_i64(a,uint32(al)+16)
if hm!=n{goto S
}
d1= *_i32(a,uint32(al)+24)
if d1!=0{goto S
}
H=al
T:if H==0{goto m
}
d2=int32(*_u8(a,uint32(l0)+9))
if d2==0{goto U
}
d3=int32(*_u8(a,uint32(H)+9))
if d3==0{goto U
}
d4= *_i32(a,uint32(l0))
d5= *_i32(a,uint32(H))
if d4==d5{goto m
}
U: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn13803(m,l0)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
aP= *_i32(a,uint32(H))
d7= *_i32(a,uint32(H)+4)
bL= *_i32(a,uint32(H)+8)
*_i32(a,uint32(l0)+8)=bL
*_i32(a,uint32(l0)+4)=d7
*_i32(a,uint32(l0))=aP
if bL&65280==0{goto b
}
d8= *_i32(a,uint32(aP))
*_i32(a,uint32(aP))=d8+1
goto b
Q: *_i32(a,uint32(l0)+8)=1
Q= *(*int32)(unsafe.Add(a,_consts[10]))
if Q==0{goto o
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
by=0
dG=int32(*_u8(a,uint32(Q)+8))
if dG&4!=0{goto aZ
}
bA= *_i32(a,uint32(Q)+16)
dJ= *_i32(a,uint32(Q)+12)
bB= *_i32(a,uint32(bA+(dJ|base.I32_wrap_i64(n))<<2))
if bB== -1{aM=by
goto p
}
bC=bB
a0:ak=bC+bA
hk= *_i64(a,uint32(ak)+16)
if hk!=n{goto V
}
dK= *_i32(a,uint32(ak)+24)
if dK!=0{goto V
}
G=ak
W:if G==0{goto o
}
dL=int32(*_u8(a,uint32(l0)+9))
if dL==0{goto X
}
dM=int32(*_u8(a,uint32(G)+9))
if dM==0{goto X
}
dN= *_i32(a,uint32(l0))
dO= *_i32(a,uint32(G))
if dN==dO{goto o
}
X: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn13803(m,l0)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
aN= *_i32(a,uint32(G))
dQ= *_i32(a,uint32(G)+4)
bE= *_i32(a,uint32(G)+8)
*_i32(a,uint32(l0)+8)=bE
*_i32(a,uint32(l0)+4)=dQ
*_i32(a,uint32(l0))=aN
if bE&65280==0{goto b
}
dR= *_i32(a,uint32(aN))
*_i32(a,uint32(aN))=dR+1
goto b
aV:P=aJ
a1:bw= *_i32(a,uint32(P)+8)
if bw==0{goto q
}
dD=Fn37990(m,bw,8796988)
a=m.M
if dD!=0{goto q
}
aK= *_i32(a,uint32(P)+36)
if aK==0{goto a2
}
dE= *_i32(a,uint32(aK)+8)
dF=Fn37990(m,dE,bv)
a=m.M
if dF==0{aL=P
goto R
}
q:bx= *_i32(a,uint32(P)+24)
if bx!=0{P=bx
goto a1
}
goto aW
a2:if bv|aK!=0{goto q
}
aL=P
goto R
o: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
dS=Fn11547(m,l0,q)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if dS!=0{goto b
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
dU=Fn7529(m,b+264,aH,l2)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn7589(m,l0,b+264)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
y=f
L=0
goto c
p:G=aM
goto W
aZ:hj=int64(*_u32(a,uint32(Q)+20))
if uint64(n)<uint64(hj){goto a3
}
a4:G=0
goto W
a3:dH= *_i32(a,uint32(Q)+16)
bz=dH+base.I32_wrap_i64(n)<<4
dI=int32(*_u8(a,uint32(bz)+8))
if dI!=0{aM=bz
goto p
}
goto a4
a5:aM=by
goto p
V:bD= *_i32(a,uint32(ak)+12)
if bD!= -1{bC=bD
goto a0
}
goto a5
m: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
d9=Fn11547(m,l0,q)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if d9!=0{goto b
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn7590(m,l0,l2)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
y=f
L=0
goto c
n:H=aO
goto T
aX:hl=int64(*_u32(a,uint32(R)+20))
if uint64(n)<uint64(hl){goto a6
}
a7:H=0
goto T
a6:dY= *_i32(a,uint32(R)+16)
bG=dY+base.I32_wrap_i64(n)<<4
dZ=int32(*_u8(a,uint32(bG)+8))
if dZ!=0{aO=bG
goto n
}
goto a7
a8:aO=bF
goto n
S:bK= *_i32(a,uint32(al)+12)
if bK!= -1{bJ=bK
goto aY
}
goto a8
N: *_i32(a,uint32(l0)+8)=1
V= *(*int32)(unsafe.Add(a,_consts[10]))
if V==0{goto r
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
b1=0
eE=int32(*_u8(a,uint32(V)+8))
if eE&4!=0{goto a9
}
b3= *_i32(a,uint32(V)+16)
eH= *_i32(a,uint32(V)+12)
b4= *_i32(a,uint32(b3+(eH|base.I32_wrap_i64(n))<<2))
if b4== -1{aX=b1
goto s
}
b5=b4
ba:aq=b5+b3
hq= *_i64(a,uint32(aq)+16)
if hq!=n{goto Y
}
eI= *_i32(a,uint32(aq)+24)
if eI!=0{goto Y
}
J=aq
Z:if J==0{goto r
}
eJ=int32(*_u8(a,uint32(l0)+9))
if eJ==0{goto aa
}
eK=int32(*_u8(a,uint32(J)+9))
if eK==0{goto aa
}
eL= *_i32(a,uint32(l0))
eM= *_i32(a,uint32(J))
if eL==eM{goto r
}
aa: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn13803(m,l0)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
aY= *_i32(a,uint32(J))
eO= *_i32(a,uint32(J)+4)
b7= *_i32(a,uint32(J)+8)
*_i32(a,uint32(l0)+8)=b7
*_i32(a,uint32(l0)+4)=eO
*_i32(a,uint32(l0))=aY
if b7&65280==0{goto b
}
eP= *_i32(a,uint32(aY))
*_i32(a,uint32(aY))=eP+1
goto b
aQ: *_i32(a,uint32(l0)+8)=1
goto b
O: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
am=0
T= *(*int32)(unsafe.Add(a,_consts[10]))
if T==am{ao=am
goto t
}
az=base.I64_extend_i32_u(l2)
bQ=0
eg=int32(*_u8(a,uint32(T)+8))
if eg&4!=0{goto bb
}
bS= *_i32(a,uint32(T)+16)
ej= *_i32(a,uint32(T)+12)
bT= *_i32(a,uint32(bS+(ej|base.I32_wrap_i64(az))<<2))
if bT== -1{aU=bQ
goto u
}
bU=bT
bc:an=bU+bS
ho= *_i64(a,uint32(an)+16)
if ho!=az{goto ab
}
ek= *_i32(a,uint32(an)+24)
if ek!=0{goto ab
}
I=an
ac:if I==0{ao=am
goto t
}
el=int32(*_u8(a,uint32(l0)+9))
if el==0{goto ad
}
em=int32(*_u8(a,uint32(I)+9))
if em==0{goto ad
}
en= *_i32(a,uint32(l0))
eo= *_i32(a,uint32(I))
if en==eo{ao=am
goto t
}
ad:Fn13803(m,l0)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
aV= *_i32(a,uint32(I))
eq= *_i32(a,uint32(I)+4)
bW= *_i32(a,uint32(I)+8)
*_i32(a,uint32(l0)+8)=bW
*_i32(a,uint32(l0)+4)=eq
*_i32(a,uint32(l0))=aV
if bW&65280==0{bY=1
goto bd
}
bX=1
er= *_i32(a,uint32(aV))
*_i32(a,uint32(aV))=er+bX
ao=bX
t:bY=ao
bd:if bY!=0{goto b
}
ap= *_i32(a,uint32(E)+28)
es= *(*int32)(unsafe.Add(a,_consts[8]))
if q==es{goto e
}
et= *_i32(a,uint32(ap)+24)
if et!=5739{goto e
}
aW= *_i32(a,uint32(ap)+16)
if aW==0{goto e
}
eu= *_i32(a,uint32(aW))
if 2<uint32(eu-3){goto e
}
bZ= *_i32(a,uint32(aW)+28)
if bZ!=0{goto be
}
bf: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
ev=Fn7550(m,l0,ap,l2,q)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
bg: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn7590(m,l0,l2)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
U=Fn7552(m,l0,8406301,b+296)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
eB=int32(*_u8(a,uint32(l0)+8))
if eB!=8{goto bh
}
eC= *(*int32)(unsafe.Add(a,_consts[8]))
if eC==q{goto bi
}
eD= *_i32(a,uint32(l0))
*_i32(a,uint32(eD)+16)=q
y=U
L=U
goto c
aR:S=aR
bj:bO= *_i32(a,uint32(S)+8)
if bO==0{goto v
}
ed=Fn37990(m,bO,8796988)
a=m.M
if ed!=0{goto v
}
aS= *_i32(a,uint32(S)+36)
if aS==0{goto bk
}
ee= *_i32(a,uint32(aS)+8)
ef=Fn37990(m,ee,bN)
a=m.M
if ef==0{aT=S
goto P
}
v:bP= *_i32(a,uint32(S)+24)
if bP!=0{S=bP
goto bj
}
goto aS
bk:if bN|aS!=0{goto v
}
aT=S
goto P
u:I=aU
goto ac
bb:hn=int64(*_u32(a,uint32(T)+20))
if uint64(az)<uint64(hn){goto bl
}
bm:I=0
goto ac
bl:eh= *_i32(a,uint32(T)+16)
bR=eh+base.I32_wrap_i64(az)<<4
ei=int32(*_u8(a,uint32(bR)+8))
if ei!=0{aU=bR
goto u
}
goto bm
bn:aU=bQ
goto u
ab:bV= *_i32(a,uint32(an)+12)
if bV!= -1{bU=bV
goto bc
}
goto bn
e: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
ex=Fn7529(m,l0,ap,l2)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
goto bg
be:b0= *_i32(a,uint32(bZ))
if b0==7{goto e
}
if b0==300{goto e
}
goto bf
bh:y=U
L=U
goto c
bi:y=U
L=U
goto c
r: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
eQ=Fn11547(m,l0,q)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if eQ!=0{goto b
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn7590(m,l0,l2)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
eT= *_i32(a,uint32(E)+28)
eU=Fn7529(m,b+248,eT,l2)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn7589(m,l0,b+248)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
y=f
L=0
goto c
s:J=aX
goto Z
a9:hp=int64(*_u32(a,uint32(V)+20))
if uint64(n)<uint64(hp){goto bo
}
bp:J=0
goto Z
bo:eF= *_i32(a,uint32(V)+16)
b2=eF+base.I32_wrap_i64(n)<<4
eG=int32(*_u8(a,uint32(b2)+8))
if eG!=0{aX=b2
goto s
}
goto bp
bq:aX=b1
goto s
Y:b6= *_i32(a,uint32(aq)+12)
if b6!= -1{b5=b6
goto ba
}
goto bq
L:X= *(*int32)(unsafe.Add(a,_consts[10]))
if X==0{goto w
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
cb=0
e0=int32(*_u8(a,uint32(X)+8))
if e0&4!=0{goto br
}
cd= *_i32(a,uint32(X)+16)
e3= *_i32(a,uint32(X)+12)
ce= *_i32(a,uint32(cd+(e3|base.I32_wrap_i64(n))<<2))
if ce== -1{a2=cb
goto x
}
cf=ce
bs:ar=cf+cd
hs= *_i64(a,uint32(ar)+16)
if hs!=n{goto ae
}
e4= *_i32(a,uint32(ar)+24)
if e4!=0{goto ae
}
K=ar
af:if K==0{goto w
}
e5=int32(*_u8(a,uint32(l0)+9))
if e5==0{goto ag
}
e6=int32(*_u8(a,uint32(K)+9))
if e6==0{goto ag
}
e7= *_i32(a,uint32(l0))
e8= *_i32(a,uint32(K))
if e7==e8{goto w
}
ag: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn13803(m,l0)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
a3= *_i32(a,uint32(K))
fa= *_i32(a,uint32(K)+4)
ch= *_i32(a,uint32(K)+8)
*_i32(a,uint32(l0)+8)=ch
*_i32(a,uint32(l0)+4)=fa
*_i32(a,uint32(l0))=a3
if ch&65280==0{goto b
}
fb= *_i32(a,uint32(a3))
*_i32(a,uint32(a3))=fb+1
goto b
aL:W=aZ
bt:b9= *_i32(a,uint32(W)+8)
if b9==0{goto y
}
eX=Fn37990(m,b9,8796988)
a=m.M
if eX!=0{goto y
}
a0= *_i32(a,uint32(W)+36)
if a0==0{goto bu
}
eY= *_i32(a,uint32(a0)+8)
eZ=Fn37990(m,eY,b8)
a=m.M
if eZ==0{a1=W
goto M
}
y:ca= *_i32(a,uint32(W)+24)
if ca!=0{W=ca
goto bt
}
goto aM
bu:if b8|a0!=0{goto y
}
a1=W
goto M
w: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
fc=Fn11547(m,l0,q)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc!=0{goto b
}
a4=0
ci= *(*int32)(unsafe.Add(a,_consts[10]))
if ci==a4{y=f
L=a4
goto c
}
fe=int32(*_u8(a,uint32(l0)+9))
if fe!=0{goto bv
}
bw: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
fg=Fn13303(m,ci,n,l0)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
y=f
L=a4
goto c
x:K=a2
goto af
br:hr=int64(*_u32(a,uint32(X)+20))
if uint64(n)<uint64(hr){goto bx
}
by:K=0
goto af
bx:e1= *_i32(a,uint32(X)+16)
cc=e1+base.I32_wrap_i64(n)<<4
e2=int32(*_u8(a,uint32(cc)+8))
if e2!=0{a2=cc
goto x
}
goto by
bz:a2=cb
goto x
ae:cg= *_i32(a,uint32(ar)+12)
if cg!= -1{cf=cg
goto bs
}
goto bz
bv:cj= *_i32(a,uint32(l0))
ff= *_i32(a,uint32(cj))
*_i32(a,uint32(cj))=ff+1
goto bw
aN: *_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=y
fl= *_i32(a,uint32(l2)+12)
Fn7592(m,l0,fl)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=y
Fn7590(m,l0,l2)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
goto f
aO:fr= *_i32(a,uint32(l0))
fs=Fn13311(m,fr,8406301,3)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
goto f
aP:cl= *_i32(a,uint32(l0))
fp= *_i32(a,uint32(cl)+16)
Fn11633(m,fp,cl,8406301,3)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
goto f
G:Z= *(*int32)(unsafe.Add(a,_consts[10]))
if Z==0{goto z
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
cq=0
fz=int32(*_u8(a,uint32(Z)+8))
if fz&4!=0{goto bA
}
cs= *_i32(a,uint32(Z)+16)
fC= *_i32(a,uint32(Z)+12)
ct= *_i32(a,uint32(cs+(fC|base.I32_wrap_i64(n))<<2))
if ct== -1{a8=cq
goto A
}
cu=ct
bB:at=cu+cs
hu= *_i64(a,uint32(at)+16)
if hu!=n{goto ah
}
fD= *_i32(a,uint32(at)+24)
if fD!=0{goto ah
}
N=at
ai:if N==0{goto z
}
fE=int32(*_u8(a,uint32(l0)+9))
if fE==0{goto aj
}
fF=int32(*_u8(a,uint32(N)+9))
if fF==0{goto aj
}
fG= *_i32(a,uint32(l0))
fH= *_i32(a,uint32(N))
if fG==fH{goto z
}
aj: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn13803(m,l0)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
a9= *_i32(a,uint32(N))
fJ= *_i32(a,uint32(N)+4)
cw= *_i32(a,uint32(N)+8)
*_i32(a,uint32(l0)+8)=cw
*_i32(a,uint32(l0)+4)=fJ
*_i32(a,uint32(l0))=a9
if cw&65280==0{goto b
}
fK= *_i32(a,uint32(a9))
*_i32(a,uint32(a9))=fK+1
goto b
ax:Y=a5
bC:co= *_i32(a,uint32(Y)+8)
if co==0{goto B
}
fw=Fn37990(m,co,8796988)
a=m.M
if fw!=0{goto B
}
a6= *_i32(a,uint32(Y)+36)
if a6==0{goto bD
}
fx= *_i32(a,uint32(a6)+8)
fy=Fn37990(m,fx,cn)
a=m.M
if fy==0{a7=Y
goto H
}
B:cp= *_i32(a,uint32(Y)+24)
if cp!=0{Y=cp
goto bC
}
goto ay
bD:if cn|a6!=0{goto B
}
a7=Y
goto H
z: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
fL=Fn11547(m,l0,q)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if fL!=0{goto b
}
cx= *(*int32)(unsafe.Add(a,_consts[10]))
if cx!=0{goto bE
}
bF:cz= *_i32(a,uint32(l2)+12)
if cz==0{goto b
}
D=cz
bG:fR= *_i32(a,uint32(D)+4)
if fR!=1{goto g
}
*_i32(a,uint32(b)+56)=1
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
fS=Fn7527(m,D)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
fU=27997584
aA=999998
cA=0
fV=int32(*(*uint8)(unsafe.Add(a,_consts[11])))
if fV&4!=0{goto bH
}
cC= *(*int32)(unsafe.Add(a,_consts[12]))
fY= *(*int32)(unsafe.Add(a,_consts[13]))
cD= *_i32(a,uint32(cC+(fY|base.I32_wrap_i64(aA))<<2))
if cD== -1{ba=cA
goto C
}
cE=cD
bI:au=cE+cC
hw= *_i64(a,uint32(au)+16)
if hw!=aA{goto ak
}
fZ= *_i32(a,uint32(au)+24)
if fZ!=0{goto ak
}
av=au
al:if av!=0{goto bJ
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
cG=0
Fn13870(m,1,8857045,cG)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
cH=cG
bK: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
f2=Fn7529(m,b+48,cH,fS)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
f4= *_i32(a,uint32(D)+8)
C=Fn7552(m,l0,f4,b+32)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if C==0{goto bL
}
gm=int32(*_u8(a,uint32(C)+8))
if gm!=7{goto bM
}
ac= *_i32(a,uint32(C))
gz= *_i32(a,uint32(ac))
if uint32(gz)<2{aw=C
goto D
}
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
gA=Fn13279(m,ac)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
*_i32(a,uint32(C)+8)=775
*_i32(a,uint32(C))=gA
gC=int32(*_u8(a,uint32(ac)+4))
if gC&64!=0{aw=C
goto D
}
gD= *_i32(a,uint32(ac))
cW=C
cX=ac
cY=gD
bN: *_i32(a,uint32(cX))=cY-1
aw=cW
D:gE= *_i32(a,uint32(aw))
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
gF=Fn13301(m,gE,b+48)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
g:cZ= *_i32(a,uint32(D)+24)
if cZ!=0{D=cZ
goto bG
}
goto b
A:N=a8
goto ai
bA:ht=int64(*_u32(a,uint32(Z)+20))
if uint64(n)<uint64(ht){goto bO
}
bP:N=0
goto ai
bO:fA= *_i32(a,uint32(Z)+16)
cr=fA+base.I32_wrap_i64(n)<<4
fB=int32(*_u8(a,uint32(cr)+8))
if fB!=0{a8=cr
goto A
}
goto bP
bQ:a8=cq
goto A
ah:cv= *_i32(a,uint32(at)+12)
if cv!= -1{cu=cv
goto bB
}
goto bQ
bE:fN=int32(*_u8(a,uint32(l0)+9))
if fN!=0{goto bR
}
bS: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
fP=Fn13303(m,cx,n,l0)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
goto bF
bR:cy= *_i32(a,uint32(l0))
fO= *_i32(a,uint32(cy))
*_i32(a,uint32(cy))=fO+1
goto bS
C:av=ba
goto al
bH:hv=int64(*(*uint32)(unsafe.Add(a,_consts[14])))
if uint64(aA)<uint64(hv){goto bT
}
bU:av=0
goto al
bT:fW= *(*int32)(unsafe.Add(a,_consts[12]))
cB=fW+base.I32_wrap_i64(aA)<<4
fX=int32(*_u8(a,uint32(cB)+8))
if fX!=0{ba=cB
goto C
}
goto bU
bV:ba=cA
goto C
ak:cF= *_i32(a,uint32(au)+12)
if cF!= -1{cE=cF
goto bI
}
goto bV
bJ:f0= *_i32(a,uint32(av))
cH=f0
goto bK
bL:cI= *_i32(a,uint32(D)+24)
if cI!=0{goto bW
}
bX: *_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
cJ= *_i32(a,uint32(l0))
f9= *_i32(a,uint32(cJ)+16)
cK= *_i32(a,uint32(D)+8)
ga=Fn37997(m,cK)
a=m.M
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn11631(m,f9,cJ,cK,ga,b+48)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc=int32(*_u8(a,uint32(b)+57))
if gc==0{goto g
}
cL= *_i32(a,uint32(b)+48)
gd= *_i32(a,uint32(cL))
*_i32(a,uint32(cL))=gd-1
goto g
bY: *_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
cM=Fn13254(m)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=cM
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
gf=Fn13301(m,cM,b+48)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
cN= *_i32(a,uint32(l0))
gh= *_i32(a,uint32(cN)+16)
cO= *_i32(a,uint32(D)+8)
gi=Fn37997(m,cO)
a=m.M
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn11631(m,gh,cN,cO,gi,b+16)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
gk=int32(*_u8(a,uint32(b)+25))
if gk==0{goto g
}
cP= *_i32(a,uint32(b)+16)
gl= *_i32(a,uint32(cP))
*_i32(a,uint32(cP))=gl-1
goto g
bW: *_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
f6= *_i32(a,uint32(D)+8)
f7=Fn7689(m,cI,f6,0)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
if f7!=0{goto bY
}
goto bX
bM: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
cQ=Fn13254(m)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
*_i32(a,uint32(b)+288)=775
*_i32(a,uint32(b)+280)=cQ
gp=int32(*_u8(a,uint32(C)+9))
if gp!=0{goto bZ
}
cS=cQ
b0: *_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
gs=Fn13301(m,cS,C)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
cT= *_i32(a,uint32(l0))
gu= *_i32(a,uint32(cT)+16)
cU= *_i32(a,uint32(D)+8)
gv=Fn37997(m,cU)
a=m.M
*_i32(a,uint32(b)+316)=e
*_i32(a,uint32(b)+312)=g
*_i32(a,uint32(b)+320)=d
*_i32(a,uint32(b)+324)=c
*_i32(a,uint32(b)+328)=h
*_i32(a,uint32(b)+332)=i
*_i32(a,uint32(b)+336)=j
*_i32(a,uint32(b)+340)=k
*_i32(a,uint32(b)+344)=l
*_i32(a,uint32(b)+348)=f
Fn11631(m,gu,cT,cU,gv,b+280)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
gx=int32(*_u8(a,uint32(b)+289))
if gx==0{goto b1
}
cV= *_i32(a,uint32(b)+280)
gy= *_i32(a,uint32(cV))
cW=b+280
cX=cV
cY=gy
goto bN
bZ:cR= *_i32(a,uint32(C))
gq= *_i32(a,uint32(cR))
*_i32(a,uint32(cR))=gq+1
gr= *_i32(a,uint32(b)+280)
cS=gr
goto b0
b1:aw=b+280
goto D
at:o=o+u
A=ae
w=dg
bb=0
goto F
as: *(*int32)(unsafe.Add(a,_consts[7]))=p
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+316)=v
*_i32(a,uint32(b)+320)=A
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
Fn15359(m,v)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
*_i32(a,uint32(b)+316)=v
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+320)=A
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
Fn13860(m)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ar:gH=int32(*_u8(a,uint32(o)+8))
if gH==0{ae=A
goto h
}
x= *_i32(a,uint32(o))
c4= *_i32(a,uint32(x))
if c4==0{ae=x
goto h
}
c5= *_i32(a,uint32(t))
*_i32(a,uint32(b)+316)=v
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+320)=x
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
if c5!=0{goto b2
}
b3:bc=0
b4:if bc==0{goto E
}
c8= *_i32(a,uint32(bc)+12)
if c8==0{goto E
}
aa= *_i32(a,uint32(c8)+40)
if aa==0{goto E
}
bd= *_i32(a,uint32(x)+16)
if bd==0{ad=aa
goto j
}
*_i32(a,uint32(b)+316)=v
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+320)=x
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
gJ=Fn37990(m,bd,aa)
a=m.M
if gJ==0{ad=aa
goto j
}
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+316)=v
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
*_i32(a,uint32(b)+320)=x
gK= *_i32(a,uint32(x))
*_i32(a,uint32(b)+8)=aa
*_i32(a,uint32(b)+4)=bd
*_i32(a,uint32(b))=gK
Fn13870(m,1,9532526,b)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
ad=aa
j: *_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+316)=v
*_i32(a,uint32(b)+320)=x
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
be=0
ay=Fn15378(m,be,be,9205761,be)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
*_i32(a,uint32(b)+316)=ay
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+320)=x
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
gN=Fn15382(m,ad)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
*_i32(a,uint32(b)+316)=ay
*_i32(a,uint32(b)+312)=p
*_i32(a,uint32(b)+320)=x
*_i32(a,uint32(b)+324)=o
*_i32(a,uint32(b)+328)=w
*_i32(a,uint32(b)+332)=r
*_i32(a,uint32(b)+336)=s
*_i32(a,uint32(b)+340)=t
*_i32(a,uint32(b)+344)=u
*_i32(a,uint32(b)+348)=z
gP=Fn15399(m,ay,gN)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
*_i32(a,uint32(s))=1
gR=28089328
gS= *(*int32)(unsafe.Add(a,_consts[7]))
*(*int32)(unsafe.Add(a,_consts[7]))=b- -64
db=b- -64
dc=b+12
if dc==0{goto b5
}
*_i32(a,uint32(db)+4)=1
*_i32(a,uint32(db))=dc
A=x
v=ay
p=gS
bb=1
c3=0
goto F
E:c9= *_i32(a,uint32(x)+16)
if c9!=0{ad=c9
goto j
}
da= *_i32(a,uint32(x)+12)
if da==0{ae=x
goto h
}
ad=da
goto j
b2:ax=c5
b6:c6= *_i32(a,uint32(ax)+8)
if c6==0{goto b7
}
gI=Fn37990(m,c6,c4)
a=m.M
if gI==0{bc=ax
goto b4
}
b7:c7= *_i32(a,uint32(ax)+24)
if c7!=0{ax=c7
goto b6
}
goto b3
b5:base.Wasm_trap_unreachable()
for{}
au:dh=int32(hx)
m.G0=b
di= *_i32(a,uint32(dh+4))
bf= *_i32(a,uint32(dh))
dj=b+12
dk= *_i32(a,uint32(bf)+4)
if dk==0{goto am
}
if dj==0{goto am
}
g4= *_i32(a,uint32(bf))
if g4==dj{goto b8
}
bg=0
b9:if bg!=0{goto ca
}
Fn14365(m,bf,di)
a=m.M
hf=m.ExcPending
if hf!=0{goto av
}
base.Wasm_trap_unreachable()
for{}
am:base.Wasm_trap_unreachable()
for{}
b8:bg=dk
goto b9
ca:g5= *_i32(a,uint32(b)+348)
g6= *_i32(a,uint32(b)+344)
g7= *_i32(a,uint32(b)+340)
g8= *_i32(a,uint32(b)+336)
g9= *_i32(a,uint32(b)+332)
ha= *_i32(a,uint32(b)+328)
hb= *_i32(a,uint32(b)+324)
hc= *_i32(a,uint32(b)+320)
hd= *_i32(a,uint32(b)+316)
he= *_i32(a,uint32(b)+312)
c=hb
d=hc
e=hd
f=g5
g=he
h=ha
i=g9
j=g8
k=g7
l=g6
bi=bg
bj=di
goto ao
}
func Fn10417(m*base.Module,l0 int32)int32{a:=m.M
var o,f,cU,d,cV,aT,O,cW,z,aU,aV,aW,cX,cY,P,aX int32
var aY,aZ,a0,a1,a2,a3,A,b,Q,cZ,c0,c1,c2,c3,c4,a4 int32
var g,c5,c6,R,a5,c7,c8,c9,da,a6,db,dc,dd,de,df,dg int32
var dh,di,a7,B,dj,dk,a8,dl,a9,S,ba,dm,dn,do,dp,dq int32
var i,bb,bc,bd,dr,ds,T,dt,be,bf,bg,bh,bi,du,U,bj int32
var bk,bl,bm,dv,dw,dx,bn,dy,dz,bo,dA,dB,dC,dD,dE,dF int32
var dG,dH,dI,h,dJ,bp,C,dK,dL,dM,bq,br,bs,bt,dN,D int32
var V,W,bu,dO,X,bv,Y,bw,Z,dP,dQ,s,dR,dS,bx,dT int32
var dU,aa,dV,ab,dW,dX,ac,by,dY,bz,dZ,d0,d1,d2,d3,d4 int32
var d5,d6,d7,d8,E,j,d9,bA,bB,ea,eb,ec,bC,bD,bE,bF int32
var ed,F,ad,ae,bG,ee,af,bH,ag,bI,ah,ef,eg,t,eh,ei int32
var bJ,ej,ek,ai,el,aj,bK,em,en,ak,bL,bM,al,bN,eo,ep int32
var eq,er,es,et,eu,bO,u,bP,bQ,bR,ev,G,am,an,bS,ew int32
var ao,bT,ap,bU,aq,ex,ey,v,ez,eA,bV,eB,eC,ar,eD,as int32
var bW,eE,eF,bX,bY,eG,bZ,at,b0,eH,eI,eJ,H,I,eK,b1 int32
var eL,eM,eN,au,eO,b2,eP,J,av,aw,b3,eQ,ax,b4,ay,b5 int32
var az,eR,eS,w,eT,eU,b6,eV,eW,aA,eX,aB,b7,eY,eZ,aC int32
var b8,aD,b9,e0,e1,e2,x,e3,e4,e5,e6,e7,e8,e9,fa,fb int32
var K,fc,aE,fd,fe,ff,ca,aF,fg,cb,fh,L,aG,aH,cc,fi int32
var aI,cd,aJ,ce,aK,fj,fk,y,fl,fm,cf,fn,fo,aL,fp,aM int32
var cg,fq,fr,aN,ch,aO,ci,cj,k,fs,ft,fu,ck,aP,cl,aQ int32
var cm,e,c,fv,cn,fw,N,aR,fx,co,cp,fy,cq,cr,fz,fA int32
var cs,fB,fC,fD,fE int32
var l,n,fF,p,fG,fH,ct,cu,cv,cw,cx,aS,cy,cz,cA,cB int64
var q,fI,fJ,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,r int64
var fK,fL,cO,cP,cQ,cR,cS,cT int64
o=m.G0
f=o+ -64
m.G0=f
cU= *_i32(a,uint32(l0)+304)
if cU!=0{goto s
}
t:b=l0+248
n=0
*_i64(a,uint32(b)+48)=n
*_i64(a,uint32(b)+40)=n
*_i64(a,uint32(b)+32)=n
*_i64(a,uint32(b)+24)=n
*_i64(a,uint32(b)+16)=n
*_i64(a,uint32(b)+8)=n
*_i64(a,uint32(b))=n
Q=1
cZ= *_i32(a,uint32(l0)+128)
if cZ!=0{e=Q
goto c
}
c0= *_i32(a,uint32(l0))
if c0!=0{e=Q
goto c
}
c1= *_i32(a,uint32(l0)+204)
switch c1{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
case 7:goto B
case 8:goto C
case 9:goto D
case 10:goto E
case 11:goto F
case 12:goto G
case 13:goto H
case 14:goto I
case 15:goto J
case 16:goto K
case 17:goto L
case 18:goto M
case 19:goto N
case 20:goto O
case 21:goto P
case 22:goto Q
case 23:e=Q
goto c
default:}
d:c=0
b:if c==0{goto R
}
*_i32(a,uint32(l0)+304)=1
h:fE= *_i32(a,uint32(l0)+304)
m.G0=f- -64
return fE
s:d=l0+248
cV= *_i32(a,uint32(d))
switch cV-3{case 0:goto S
default:case 2:goto T
case 3:goto U
case 4:goto V
case 6:goto W
}
g:l=0
*_i64(a,uint32(d)+48)=l
*_i64(a,uint32(d)+40)=l
*_i64(a,uint32(d)+32)=l
*_i64(a,uint32(d)+24)=l
*_i64(a,uint32(d)+16)=l
*_i64(a,uint32(d)+8)=l
*_i64(a,uint32(d))=l
*_i32(a,uint32(l0)+304)=0
goto t
i:Fn38023(m,A)
a=m.M
goto g
j:a3= *_i32(a,uint32(d)+8)
if a3==0{goto g
}
A=a3
goto i
W:a2= *_i32(a,uint32(d)+4)
if a2==0{goto j
}
Fn38023(m,a2)
a=m.M
goto j
V:a1= *_i32(a,uint32(d)+4)
if a1==0{goto j
}
Fn38023(m,a1)
a=m.M
goto j
U:aY= *_i32(a,uint32(d)+4)
if aY!=0{goto X
}
Y:aZ= *_i32(a,uint32(d)+8)
if aZ!=0{goto Z
}
aa:a0= *_i32(a,uint32(d)+12)
if a0!=0{A=a0
goto i
}
goto g
T:aX= *_i32(a,uint32(d)+4)
if aX!=0{A=aX
goto i
}
goto g
S:aT= *_i32(a,uint32(d)+4)
if aT!=0{goto ab
}
ac:O= *_i32(a,uint32(d)+8)
cW= *_i32(a,uint32(d)+12)
if O!=cW{goto ad
}
P=O
ae:if P!=0{A=P
goto i
}
goto g
ab:Fn38023(m,aT)
a=m.M
goto ac
ad:z=O
af:aU= *_i32(a,uint32(z))
if aU!=0{goto ag
}
ah:aV= *_i32(a,uint32(z+4))
if aV!=0{goto ai
}
aj:aW=z+8
cX= *_i32(a,uint32(d)+12)
if aW!=cX{z=aW
goto af
}
cY= *_i32(a,uint32(d)+8)
P=cY
goto ae
ag:Fn38023(m,aU)
a=m.M
goto ah
ai:Fn38023(m,aV)
a=m.M
goto aj
X:Fn38023(m,aY)
a=m.M
goto Y
Z:Fn38023(m,aZ)
a=m.M
goto aa
c:c=e
goto b
e:e=1
goto c
Q:fs= *_i32(a,uint32(l0)+156)
if fs==0{goto ak
}
al:ck=0
aP= *_i32(a,uint32(l0)+144)
if aP==ck{e=ck
goto c
}
*_i32(a,uint32(l0)+204)=20
cR= *_i64(a,uint32(aP)+16)
cl= *_i32(a,uint32(aP)+24)
aQ=Fn38022(m,1)
a=m.M
if aQ==0{goto am
}
cm=0
*_u8(a,uint32(aQ))=uint8(cm)
*_i64(a,uint32(b))=6
cS=4294967296
*_i64(a,uint32(b)+24)=cS
*_i64(a,uint32(b)+16)=cS
*_i32(a,uint32(b)+12)=aQ
*_i32(a,uint32(b)+8)=cm
*_i32(a,uint32(b)+52)=cl
*_i32(a,uint32(b)+40)=cl
cT=base.I64_extend_i32_u(base.I32_wrap_i64(cR))|cR&-4294967296
*_i64(a,uint32(b)+44)=cT
*_i64(a,uint32(b)+32)=cT
goto e
P:e9= *_i32(a,uint32(l0)+156)
if e9!=0{goto k
}
fa=Fn14413(m,l0)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if fa!=0{goto k
}
k=0
f:c=k
goto b
O:e7=Fn14409(m,l0,b,0)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
c=e7
goto b
N:e5=Fn14409(m,l0,b,1)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
c=e5
goto b
M:e0= *_i32(a,uint32(l0)+156)
if e0==0{goto an
}
ao:x= *_i32(a,uint32(l0)+144)
if x==0{goto d
}
*_i32(a,uint32(l0)+204)=15
*_i32(a,uint32(b))=10
*_i32(a,uint32(b)+52)=0
r=0
*_i64(a,uint32(b)+44)=r
*_i64(a,uint32(b)+36)=r
*_i64(a,uint32(b)+28)=r
*_i64(a,uint32(b)+20)=r
*_i64(a,uint32(b)+12)=r
*_i64(a,uint32(b)+4)=r
fK= *_i64(a,uint32(x)+16)
*_i64(a,uint32(b)+32)=fK
e3= *_i32(a,uint32(x)+24)
*_i32(a,uint32(b)+40)=e3
fL= *_i64(a,uint32(x)+16)
*_i64(a,uint32(b)+44)=fL
e4= *_i32(a,uint32(x)+24)
*_i32(a,uint32(b)+52)=e4
c=1
goto b
L:eH= *_i32(a,uint32(l0)+156)
if eH==0{goto ap
}
aq:H=0
I= *_i32(a,uint32(l0)+144)
if I==H{e=H
goto c
}
eK= *_i32(a,uint32(I))
if eK!=17{aC=I
goto l
}
b1=0
*_i32(a,uint32(l0)+156)=b1
*_i32(a,uint32(l0)+128)=b1
*_i32(a,uint32(l0)+144)=I+40
eL= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=eL+1
eM=Fn14413(m,l0)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
if eM==0{e=H
goto c
}
au= *_i32(a,uint32(l0)+144)
if au==0{e=H
goto c
}
eO= *_i32(a,uint32(au))
switch eO-11{case 0,4:aC=au
goto l
default:}
b2= *_i32(a,uint32(l0)+200)
eP= *_i32(a,uint32(l0)+196)
if b2==eP{goto ar
}
aB=b2
as: *_i32(a,uint32(aB))=18
*_i32(a,uint32(l0)+200)=aB+4
b7=0
eY=Fn14405(m,l0,b,b7,b7)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
c=eY
goto b
K:es= *_i32(a,uint32(l0)+156)
if es==0{goto at
}
au:bO=0
u= *_i32(a,uint32(l0)+144)
if u==bO{e=bO
goto c
}
bP= *_i32(a,uint32(u))
if int32(1)<<(uint(bP)%32)&165888!=0{goto av
}
bQ=0
aw:if bQ==0{goto ax
}
bX= *_i32(a,uint32(u)+36)
cI= *_i64(a,uint32(u)+28)
bY=0
*_i32(a,uint32(l0)+156)=bY
*_i32(a,uint32(l0)+204)=17
*_i32(a,uint32(l0)+144)=u+40
*_i32(a,uint32(l0)+128)=bY
eG= *_i32(a,uint32(l0)+152)
bZ=1
*_i32(a,uint32(l0)+152)=eG+bZ
at=Fn38022(m,bZ)
a=m.M
if at==0{goto ay
}
b0=0
*_u8(a,uint32(at))=uint8(b0)
*_i64(a,uint32(b))=6
cJ=4294967296
*_i64(a,uint32(b)+24)=cJ
*_i64(a,uint32(b)+16)=cJ
*_i32(a,uint32(b)+12)=at
*_i32(a,uint32(b)+8)=b0
*_i32(a,uint32(b)+52)=bX
*_i32(a,uint32(b)+40)=bX
cK=base.I64_extend_i32_u(base.I32_wrap_i64(cI))|cI&-4294967296
*_i64(a,uint32(b)+44)=cK
*_i64(a,uint32(b)+32)=cK
goto e
J:eq=Fn14408(m,l0,b,0)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
c=eq
goto b
I:eo=Fn14408(m,l0,b,1)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
c=eo
goto b
H:d6= *_i32(a,uint32(l0)+156)
if d6==0{goto az
}
aA:E=0
j= *_i32(a,uint32(l0)+144)
if j==E{e=E
goto c
}
d9= *_i32(a,uint32(j))
if d9==17{goto aB
}
*_i32(a,uint32(l0)+204)=12
cF= *_i64(a,uint32(j)+16)
bM= *_i32(a,uint32(j)+24)
al=Fn38022(m,1)
a=m.M
if al==0{goto aC
}
bN=0
*_u8(a,uint32(al))=uint8(bN)
*_i64(a,uint32(b))=6
cG=4294967296
*_i64(a,uint32(b)+24)=cG
*_i64(a,uint32(b)+16)=cG
*_i32(a,uint32(b)+12)=al
*_i32(a,uint32(b)+8)=bN
*_i32(a,uint32(b)+52)=bM
*_i32(a,uint32(b)+40)=bM
cH=base.I64_extend_i32_u(base.I32_wrap_i64(cF))|cF&-4294967296
*_i64(a,uint32(b)+44)=cH
*_i64(a,uint32(b)+32)=cH
goto e
G:d4=Fn14407(m,l0,b,0)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
c=d4
goto b
F:d2=Fn14407(m,l0,b,1)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
c=d2
goto b
E:dG= *_i32(a,uint32(l0)+156)
if dG==0{goto aD
}
aE:h= *_i32(a,uint32(l0)+144)
if h==0{goto d
}
dJ= *_i32(a,uint32(h))
if dJ==14{goto aF
}
dY= *_i32(a,uint32(l0)+200)
bz=dY-4
*_i32(a,uint32(l0)+200)=bz
dZ= *_i32(a,uint32(bz))
*_i32(a,uint32(l0)+204)=dZ
*_i32(a,uint32(b))=8
*_i32(a,uint32(b)+52)=0
q=0
*_i64(a,uint32(b)+44)=q
*_i64(a,uint32(b)+36)=q
*_i64(a,uint32(b)+28)=q
*_i64(a,uint32(b)+20)=q
*_i64(a,uint32(b)+12)=q
*_i64(a,uint32(b)+4)=q
fI= *_i64(a,uint32(h)+16)
*_i64(a,uint32(b)+32)=fI
d0= *_i32(a,uint32(h)+24)
*_i32(a,uint32(b)+40)=d0
fJ= *_i64(a,uint32(h)+16)
*_i64(a,uint32(b)+44)=fJ
d1= *_i32(a,uint32(h)+24)
*_i32(a,uint32(b)+52)=d1
c=1
goto b
D:dE=Fn14406(m,l0,b,0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
c=dE
goto b
C:dC=Fn14406(m,l0,b,1)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
c=dC
goto b
B:bo=0
dA=Fn14405(m,l0,b,bo,bo)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
c=dA
goto b
A:bn=1
dy=Fn14405(m,l0,b,bn,bn)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
c=dy
goto b
z:dw=Fn14405(m,l0,b,1,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
c=dw
goto b
y:do= *_i32(a,uint32(l0)+156)
if do==0{goto aG
}
aH:i= *_i32(a,uint32(l0)+144)
if i==0{goto d
}
cw= *_i64(a,uint32(i)+16)
bb=base.I32_wrap_i64(cw)
bc=base.I32_wrap_i64(int64(uint64(cw)>>32))
bd= *_i32(a,uint32(i)+24)
dr= *_i32(a,uint32(i))
if dr==6{goto aI
}
be=1
bf=bc
bg=bb
bh=bd
aJ:bi= *_i32(a,uint32(l0)+228)
du= *_i32(a,uint32(l0)+220)
if bi!=du{goto aK
}
aL: *_i32(a,uint32(l0)+204)=2
*_i32(a,uint32(b))=4
aS=0
*_i64(a,uint32(b)+24)=aS
*_i64(a,uint32(b)+16)=aS
*_i64(a,uint32(b)+8)=aS
*_i32(a,uint32(b)+4)=be
*_i32(a,uint32(b)+52)=bh
*_i32(a,uint32(b)+40)=bd
cy=32
*_i64(a,uint32(b)+44)=base.I64_extend_i32_u(bg)|base.I64_extend_i32_u(bf)<<(uint(cy)%64)
*_i64(a,uint32(b)+32)=base.I64_extend_i32_u(bb)|base.I64_extend_i32_u(bc)<<(uint(cy)%64)
goto e
x:dg= *_i32(a,uint32(l0)+156)
if dg==0{goto aM
}
aN:a7=0
B= *_i32(a,uint32(l0)+144)
if B==a7{e=a7
goto c
}
dj= *_i32(a,uint32(B))
if uint32(dj-2)<=4{goto aO
}
dm=Fn14405(m,l0,b,1,0)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
c=dm
goto b
w:de=Fn14404(m,l0,b,0)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
c=de
goto b
v:dc=Fn14404(m,l0,b,1)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
c=dc
goto b
u:c2= *_i32(a,uint32(l0)+156)
if c2==0{goto aP
}
aQ:a4=0
g= *_i32(a,uint32(l0)+144)
if g==a4{e=a4
goto c
}
c5= *_i32(a,uint32(g))
if c5!=1{goto aR
}
R=1
*_i32(a,uint32(l0)+204)=R
*_i32(a,uint32(b))=R
a5=0
*_i32(a,uint32(b)+52)=a5
p=0
*_i64(a,uint32(b)+44)=p
*_i64(a,uint32(b)+36)=p
*_i64(a,uint32(b)+28)=p
*_i64(a,uint32(b)+20)=p
*_i64(a,uint32(b)+12)=p
*_i64(a,uint32(b)+4)=p
c7= *_i32(a,uint32(g)+24)
*_i32(a,uint32(b)+40)=c7
fG= *_i64(a,uint32(g)+16)
*_i64(a,uint32(b)+32)=fG
fH= *_i64(a,uint32(g)+16)
*_i64(a,uint32(b)+44)=fH
c8= *_i32(a,uint32(g)+24)
*_i32(a,uint32(b)+52)=c8
c9= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+4)=c9
*_i32(a,uint32(l0)+156)=a5
da= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=da+R
a6= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=a6+40
db= *_i32(a,uint32(a6))
*_i32(a,uint32(l0)+128)=base.B2i32(db==2)
goto e
aP:c3=Fn14413(m,l0)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3==0{goto d
}
goto aQ
a:return 0
aR:fF= *_i64(a,uint32(g)+16)
c6= *_i32(a,uint32(g)+24)
*_i32(a,uint32(l0)+24)=c6
*_i64(a,uint32(l0)+16)=fF
*_i32(a,uint32(l0)+4)=9336051
*_i32(a,uint32(l0))=4
c=0
goto b
aM:dh=Fn14413(m,l0)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh==0{goto d
}
goto aN
aO:dk= *_i32(a,uint32(l0)+200)
a8=dk-4
*_i32(a,uint32(l0)+200)=a8
dl= *_i32(a,uint32(a8))
*_i32(a,uint32(l0)+204)=dl
ct= *_i64(a,uint32(B)+16)
a9= *_i32(a,uint32(B)+24)
S=Fn38022(m,1)
a=m.M
if S!=0{ba=0
*_u8(a,uint32(S))=uint8(ba)
*_i64(a,uint32(b))=6
cu=4294967296
*_i64(a,uint32(b)+24)=cu
*_i64(a,uint32(b)+16)=cu
*_i32(a,uint32(b)+12)=S
*_i32(a,uint32(b)+8)=ba
*_i32(a,uint32(b)+52)=a9
*_i32(a,uint32(b)+40)=a9
cv=base.I64_extend_i32_u(base.I32_wrap_i64(ct))|ct&-4294967296
*_i64(a,uint32(b)+44)=cv
*_i64(a,uint32(b)+32)=cv
goto e
}
*_i32(a,uint32(l0))=1
c=0
goto b
aG:dp=Fn14413(m,l0)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if dp==0{goto d
}
goto aH
aI:ds= *_i32(a,uint32(i)+36)
cx= *_i64(a,uint32(i)+28)
T=0
*_i32(a,uint32(l0)+156)=T
*_i32(a,uint32(l0)+144)=i+40
*_i32(a,uint32(l0)+128)=T
dt= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=dt+1
be=T
bf=base.I32_wrap_i64(int64(uint64(cx)>>32))
bg=base.I32_wrap_i64(cx)
bh=ds
goto aJ
aK:U=bi
aS:bj=U-8
*_i32(a,uint32(l0)+228)=bj
bk= *_i32(a,uint32(U-4))
bl= *_i32(a,uint32(bj))
if bl!=0{goto aT
}
aU:if bk!=0{goto aV
}
aW:bm= *_i32(a,uint32(l0)+228)
dv= *_i32(a,uint32(l0)+220)
if bm!=dv{U=bm
goto aS
}
goto aL
aT:Fn38023(m,bl)
a=m.M
goto aU
aV:Fn38023(m,bk)
a=m.M
goto aW
aD:dH=Fn14413(m,l0)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if dH==0{goto d
}
goto aE
aF:bp= *_i32(a,uint32(h)+36)
cz= *_i64(a,uint32(h)+28)
C=0
*_i32(a,uint32(l0)+156)=C
*_i32(a,uint32(l0)+144)=h+40
*_i32(a,uint32(l0)+128)=C
dK= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=dK+1
dL=Fn14413(m,l0)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if dL==0{e=C
goto c
}
bq= *_i32(a,uint32(l0)+144)
if bq==0{e=C
goto c
}
br= *_i32(a,uint32(bq))
if int32(1)<<(uint(br)%32)&213504!=0{goto aX
}
bs=0
aY:if bs==0{goto aZ
}
*_i32(a,uint32(l0)+204)=10
ac=Fn38022(m,1)
a=m.M
if ac==0{goto a0
}
by=0
*_u8(a,uint32(ac))=uint8(by)
*_i64(a,uint32(b))=6
cA=4294967296
*_i64(a,uint32(b)+24)=cA
*_i64(a,uint32(b)+16)=cA
*_i32(a,uint32(b)+12)=ac
*_i32(a,uint32(b)+8)=by
*_i32(a,uint32(b)+52)=bp
*_i32(a,uint32(b)+40)=bp
cB=base.I64_extend_i32_u(base.I32_wrap_i64(cz))|cz&-4294967296
*_i64(a,uint32(b)+44)=cB
*_i64(a,uint32(b)+32)=cB
goto e
aX:bs=base.B2i32(uint32(br)<=17)
goto aY
aZ:bt= *_i32(a,uint32(l0)+200)
dN= *_i32(a,uint32(l0)+196)
if bt==dN{goto a1
}
ab=bt
a2: *_i32(a,uint32(ab))=10
*_i32(a,uint32(l0)+200)=ab+4
dW=Fn14405(m,l0,b,1,0)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
c=dW
goto b
a3: *_i32(a,uint32(l0))=1
c=0
goto b
a1:D=l0+192
V=l0+200
W=l0+196
bu=0
dO= *_i32(a,uint32(W))
X= *_i32(a,uint32(D))
bv=dO-X
if 1073741822<bv{aa=bu
goto m
}
Y=1
bw=bv<<(uint(Y)%32)
if uint32(bw)<=uint32(Y){goto a4
}
Z=bw
a5:if X!=0{goto a6
}
dQ=Fn38022(m,Z)
a=m.M
s=dQ
a7:if s==0{aa=bu
goto m
}
dR= *_i32(a,uint32(V))
dS= *_i32(a,uint32(D))
*_i32(a,uint32(V))=s+(dR-dS)
bx=1
dT= *_i32(a,uint32(W))
dU= *_i32(a,uint32(D))
*_i32(a,uint32(W))=s+(dT-dU)<<(uint(bx)%32)
*_i32(a,uint32(D))=s
aa=bx
m:if aa==0{goto a3
}
dV= *_i32(a,uint32(V))
ab=dV
goto a2
a4:Z=Y
goto a5
a6:dP=Fn38025(m,X,Z)
a=m.M
s=dP
goto a7
a0: *_i32(a,uint32(l0))=1
c=0
goto b
az:d7=Fn14413(m,l0)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if d7==0{goto d
}
goto aA
aB:bA= *_i32(a,uint32(j)+36)
cC= *_i64(a,uint32(j)+28)
bB=0
*_i32(a,uint32(l0)+156)=bB
*_i32(a,uint32(l0)+144)=j+40
*_i32(a,uint32(l0)+128)=bB
ea= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=ea+1
eb=Fn14413(m,l0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if eb==0{e=E
goto c
}
bC= *_i32(a,uint32(l0)+144)
if bC==0{e=E
goto c
}
bD= *_i32(a,uint32(bC))
if int32(1)<<(uint(bD)%32)&197120!=0{goto a8
}
bE=0
a9:if bE==0{goto ba
}
*_i32(a,uint32(l0)+204)=12
ak=Fn38022(m,1)
a=m.M
if ak==0{goto bb
}
bL=0
*_u8(a,uint32(ak))=uint8(bL)
*_i64(a,uint32(b))=6
cD=4294967296
*_i64(a,uint32(b)+24)=cD
*_i64(a,uint32(b)+16)=cD
*_i32(a,uint32(b)+12)=ak
*_i32(a,uint32(b)+8)=bL
*_i32(a,uint32(b)+52)=bA
*_i32(a,uint32(b)+40)=bA
cE=base.I64_extend_i32_u(base.I32_wrap_i64(cC))|cC&-4294967296
*_i64(a,uint32(b)+44)=cE
*_i64(a,uint32(b)+32)=cE
goto e
a8:bE=base.B2i32(uint32(bD)<=17)
goto a9
ba:bF= *_i32(a,uint32(l0)+200)
ed= *_i32(a,uint32(l0)+196)
if bF==ed{goto bc
}
aj=bF
bd: *_i32(a,uint32(aj))=12
*_i32(a,uint32(l0)+200)=aj+4
bK=1
em=Fn14405(m,l0,b,bK,bK)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
c=em
goto b
be: *_i32(a,uint32(l0))=1
c=0
goto b
bc:F=l0+192
ad=l0+200
ae=l0+196
bG=0
ee= *_i32(a,uint32(ae))
af= *_i32(a,uint32(F))
bH=ee-af
if 1073741822<bH{ai=bG
goto n
}
ag=1
bI=bH<<(uint(ag)%32)
if uint32(bI)<=uint32(ag){goto bf
}
ah=bI
bg:if af!=0{goto bh
}
eg=Fn38022(m,ah)
a=m.M
t=eg
bi:if t==0{ai=bG
goto n
}
eh= *_i32(a,uint32(ad))
ei= *_i32(a,uint32(F))
*_i32(a,uint32(ad))=t+(eh-ei)
bJ=1
ej= *_i32(a,uint32(ae))
ek= *_i32(a,uint32(F))
*_i32(a,uint32(ae))=t+(ej-ek)<<(uint(bJ)%32)
*_i32(a,uint32(F))=t
ai=bJ
n:if ai==0{goto be
}
el= *_i32(a,uint32(ad))
aj=el
goto bd
bf:ah=ag
goto bg
bh:ef=Fn38025(m,af,ah)
a=m.M
t=ef
goto bi
bb: *_i32(a,uint32(l0))=1
c=0
goto b
aC: *_i32(a,uint32(l0))=1
c=0
goto b
at:et=Fn14413(m,l0)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if et==0{goto d
}
goto au
av:bQ=base.B2i32(uint32(bP)<=17)
goto aw
ax:bR= *_i32(a,uint32(l0)+200)
ev= *_i32(a,uint32(l0)+196)
if bR==ev{goto bj
}
as=bR
bk: *_i32(a,uint32(as))=17
*_i32(a,uint32(l0)+200)=as+4
bW=0
eE=Fn14405(m,l0,b,bW,bW)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
c=eE
goto b
bl: *_i32(a,uint32(l0))=1
c=0
goto b
bj:G=l0+192
am=l0+200
an=l0+196
bS=0
ew= *_i32(a,uint32(an))
ao= *_i32(a,uint32(G))
bT=ew-ao
if 1073741822<bT{ar=bS
goto o
}
ap=1
bU=bT<<(uint(ap)%32)
if uint32(bU)<=uint32(ap){goto bm
}
aq=bU
bn:if ao!=0{goto bo
}
ey=Fn38022(m,aq)
a=m.M
v=ey
bp:if v==0{ar=bS
goto o
}
ez= *_i32(a,uint32(am))
eA= *_i32(a,uint32(G))
*_i32(a,uint32(am))=v+(ez-eA)
bV=1
eB= *_i32(a,uint32(an))
eC= *_i32(a,uint32(G))
*_i32(a,uint32(an))=v+(eB-eC)<<(uint(bV)%32)
*_i32(a,uint32(G))=v
ar=bV
o:if ar==0{goto bl
}
eD= *_i32(a,uint32(am))
as=eD
goto bk
bm:aq=ap
goto bn
bo:ex=Fn38025(m,ao,aq)
a=m.M
v=ex
goto bp
ay: *_i32(a,uint32(l0))=1
c=0
goto b
ap:eI=Fn14413(m,l0)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
if eI==0{goto d
}
goto aq
l: *_i32(a,uint32(l0)+204)=18
cL= *_i64(a,uint32(aC)+16)
b8= *_i32(a,uint32(aC)+24)
aD=Fn38022(m,1)
a=m.M
if aD==0{goto bq
}
b9=0
*_u8(a,uint32(aD))=uint8(b9)
*_i64(a,uint32(b))=6
cM=4294967296
*_i64(a,uint32(b)+24)=cM
*_i64(a,uint32(b)+16)=cM
*_i32(a,uint32(b)+12)=aD
*_i32(a,uint32(b)+8)=b9
*_i32(a,uint32(b)+52)=b8
*_i32(a,uint32(b)+40)=b8
cN=base.I64_extend_i32_u(base.I32_wrap_i64(cL))|cL&-4294967296
*_i64(a,uint32(b)+44)=cN
*_i64(a,uint32(b)+32)=cN
c=1
goto b
br: *_i32(a,uint32(l0))=1
c=0
goto b
ar:J=l0+192
av=l0+200
aw=l0+196
b3=0
eQ= *_i32(a,uint32(aw))
ax= *_i32(a,uint32(J))
b4=eQ-ax
if 1073741822<b4{aA=b3
goto p
}
ay=1
b5=b4<<(uint(ay)%32)
if uint32(b5)<=uint32(ay){goto bs
}
az=b5
bt:if ax!=0{goto bu
}
eS=Fn38022(m,az)
a=m.M
w=eS
bv:if w==0{aA=b3
goto p
}
eT= *_i32(a,uint32(av))
eU= *_i32(a,uint32(J))
*_i32(a,uint32(av))=w+(eT-eU)
b6=1
eV= *_i32(a,uint32(aw))
eW= *_i32(a,uint32(J))
*_i32(a,uint32(aw))=w+(eV-eW)<<(uint(b6)%32)
*_i32(a,uint32(J))=w
aA=b6
p:if aA==0{goto br
}
eX= *_i32(a,uint32(av))
aB=eX
goto as
bs:az=ay
goto bt
bu:eR=Fn38025(m,ax,az)
a=m.M
w=eR
goto bv
bq: *_i32(a,uint32(l0))=1
goto d
an:e1=Fn14413(m,l0)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if e1==0{goto d
}
goto ao
k:K= *_i32(a,uint32(l0)+144)
if K!=0{goto bw
}
cj=0
bx:k=cj
goto f
bw:fc= *_i32(a,uint32(K))
if fc!=17{aN=K
goto q
}
aE=0
*_i32(a,uint32(l0)+156)=aE
*_i32(a,uint32(l0)+128)=aE
*_i32(a,uint32(l0)+144)=K+40
fd= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=fd+1
fe=Fn14413(m,l0)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe==0{k=aE
goto f
}
ca=0
aF= *_i32(a,uint32(l0)+144)
if aF==ca{k=ca
goto f
}
fg= *_i32(a,uint32(aF))
switch fg-13{case 0,2:aN=aF
goto q
default:}
cb= *_i32(a,uint32(l0)+200)
fh= *_i32(a,uint32(l0)+196)
if cb==fh{goto by
}
aM=cb
bz: *_i32(a,uint32(aM))=20
*_i32(a,uint32(l0)+200)=aM+4
cg=0
fq=Fn14405(m,l0,b,cg,cg)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
k=fq
goto f
q: *_i32(a,uint32(l0)+204)=20
cO= *_i64(a,uint32(aN)+16)
ch= *_i32(a,uint32(aN)+24)
aO=Fn38022(m,1)
a=m.M
if aO==0{goto bA
}
ci=0
*_u8(a,uint32(aO))=uint8(ci)
*_i64(a,uint32(b))=6
cP=4294967296
*_i64(a,uint32(b)+24)=cP
*_i64(a,uint32(b)+16)=cP
*_i32(a,uint32(b)+12)=aO
*_i32(a,uint32(b)+8)=ci
*_i32(a,uint32(b)+52)=ch
*_i32(a,uint32(b)+40)=ch
cQ=base.I64_extend_i32_u(base.I32_wrap_i64(cO))|cO&-4294967296
*_i64(a,uint32(b)+44)=cQ
*_i64(a,uint32(b)+32)=cQ
cj=1
goto bx
bB: *_i32(a,uint32(l0))=1
k=0
goto f
by:L=l0+192
aG=l0+200
aH=l0+196
cc=0
fi= *_i32(a,uint32(aH))
aI= *_i32(a,uint32(L))
cd=fi-aI
if 1073741822<cd{aL=cc
goto r
}
aJ=1
ce=cd<<(uint(aJ)%32)
if uint32(ce)<=uint32(aJ){goto bC
}
aK=ce
bD:if aI!=0{goto bE
}
fk=Fn38022(m,aK)
a=m.M
y=fk
bF:if y==0{aL=cc
goto r
}
fl= *_i32(a,uint32(aG))
fm= *_i32(a,uint32(L))
*_i32(a,uint32(aG))=y+(fl-fm)
cf=1
fn= *_i32(a,uint32(aH))
fo= *_i32(a,uint32(L))
*_i32(a,uint32(aH))=y+(fn-fo)<<(uint(cf)%32)
*_i32(a,uint32(L))=y
aL=cf
r:if aL==0{goto bB
}
fp= *_i32(a,uint32(aG))
aM=fp
goto bz
bC:aK=aJ
goto bD
bE:fj=Fn38025(m,aI,aK)
a=m.M
y=fj
goto bF
bA: *_i32(a,uint32(l0))=1
k=0
goto f
ak:ft=Fn14413(m,l0)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
if ft==0{goto d
}
goto al
am: *_i32(a,uint32(l0))=1
c=0
goto b
R: *_i32(a,uint32(l0)+304)=0
fv= *_i32(a,uint32(l0))
cn=fv-1
if uint32(cn)<=3{goto bG
}
N=8707918
bH:aR= *_i32(a,uint32(l0)+4)
if aR!=0{goto bI
}
*_i32(a,uint32(f))=N
Fn10898(m,0,2,8846088,f)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
goto h
bG:fw= *_i32(a,uint32(cn<<2)+uint32(_consts[15]))
N=fw
goto bH
bI:fx= *_i32(a,uint32(l0)+24)
co=1
cp=fx+co
fy= *_i32(a,uint32(l0)+20)
cq=fy+co
cr= *_i32(a,uint32(l0)+28)
if cr!=0{goto bJ
}
*_i32(a,uint32(f)+28)=cp
*_i32(a,uint32(f)+24)=cq
*_i32(a,uint32(f)+20)=aR
*_i32(a,uint32(f)+16)=N
Fn10898(m,0,2,9530927,o+-48)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
goto h
bJ:fz= *_i32(a,uint32(l0)+36)
fA= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(o+-16))=cr
cs=1
*_i32(a,uint32(o+-8))=fA+cs
*_i32(a,uint32(o+-12))=fz+cs
*_i32(a,uint32(f)+44)=cp
*_i32(a,uint32(f)+40)=cq
*_i32(a,uint32(f)+36)=aR
*_i32(a,uint32(f)+32)=N
Fn10898(m,0,2,9530783,o+-32)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
goto h
goto h
}
func Fn11363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var fb,bM,f,bN,fc,fd,fe,ff,fg,bO,D,fh,fi,fj,fk,fl int32
var ad,E,fm,fn,fo,fp,fq,F,fr,fs,ft,fu,bP,fv,fw,fx int32
var bQ,fy,fz,fA,fB,G,fC,fD,fE,fF,bR,fG,fH,fI,bS,fJ int32
var fK,ae,fL,fM,H,fN,bT,fO,fP,bU,fQ,fR,af,fS,fT,fU int32
var bV,fV,bW,fW,ag,fX,fY,fZ,bX,f0,f1,f2,f3,bY,f4,bZ int32
var f5,ah,f6,f7,f8,f9,b0,ga,ai,gb,gc,gd,ge,gf,gg,b1 int32
var gh,gi,b2,aj,b3,ak,al,gj,t,gk,gl,b4,gm,am,b5,an int32
var b6,b7,b8,ao,gn,b,gp,e,d,b9,gq,gr,gs,gt,gu,ca int32
var ap,cb,cc,gv,gw,gx,gy,cd,ce,gz,gA,gB,cf,cg,u,gC int32
var gD,gE,v,gF,gG,gH,gI,gJ,gK,aq,gL,ch,ci,gM,gN,cj int32
var gO,ck,gP,cl,cm,g,gQ,gR,gS,gT,gU,gV,cn,gW,gX,gY int32
var ar,gZ,g0,g1,g2,as,g3,g4,g5,g6,co,g7,cp,g8,g9,ha int32
var hb,cq,hc,cr,cs,hd,he,hf,ct,cu,I,hg,hh,cv,hi,cw int32
var hj,hk,at,hl,cx,cy,hm,hn,cz,ho,cA,hp,cB,cC,h,hq int32
var hr,hs,ht,hu,hv,cD,hw,hx,hy,hz,au,hA,cE,cF,hB,hC int32
var hD,cG,hE,av,hF,hG,cH,cI,i,hH,hI,hJ,hK,cJ,hL,hM int32
var hN,hO,aw,hP,hQ,hR,hS,cK,hT,ax,hU,hV,cL,hW,cM,cN int32
var hX,hY,ay,hZ,cO,cP,h0,h1,cQ,h2,cR,h3,cS,cT,j,h4 int32
var h5,h6,h7,h8,h9,cU,ia,ib,ic,az,id,ie,ig,ih,aA,ii int32
var ij,ik,il,cV,im,cW,in,io,ip,iq,aB,ir,cX,cY,is,it int32
var iu,cZ,iv,aC,iw,ix,c0,c1,k,iy,iz,aD,c2,iA,iB,J int32
var iC,iD,iE,iF,aE,iG,iH,iI,c3,iJ,c4,iK,aF,iL,c5,iM int32
var c6,c7,iN,aG,aH,aI,iO,c8,iP,iQ,iR,iS,aJ,iT,c9,da int32
var iU,iV,iW,db,iX,aK,iY,iZ,dc,dd,l,i0,i1,de,df,i2 int32
var i3,dg,i4,i5,i6,i7,aL,i8,i9,ja,jb,dh,jc,aM,jd,je int32
var di,jf,aN,K,jg,dj,jh,ji,jj,jk,aO,jl,dk,dl,jm,jn int32
var jo,dm,jp,aP,jq,jr,dn,do,n,js,jt,aQ,dp,ju,jv,L int32
var jw,jx,jy,jz,aR,jA,jB,jC,dq,jD,dr,jE,aS,jF,ds,jG int32
var dt,du,jH,aT,aU,aV,dv,jI,jJ,jK,jL,jM,jN,aW,jO,dw int32
var dx,jP,jQ,jR,dy,jS,aX,jT,jU,dz,dA,o,jV,jW,dB,dC int32
var jX,jY,dD,jZ,j0,j1,j2,aY,j3,j4,j5,j6,dE,j7,aZ,j8 int32
var j9,dF,ka,a0,N,a1,kb,kc,kd,ke,kf,a2,kg,dG,dH,kh int32
var ki,kj,dI,kk,a3,kl,km,dJ,dK,p,kn,ko,kp,kq,dL,kr int32
var ks,kt,ku,a4,kv,kw,kx,ky,dM,kz,a5,kA,kB,dN,kC,dO int32
var kD,kE,kF,kG,kH,a6,kI,dP,dQ,kJ,kK,kL,dR,kM,a7,kN int32
var kO,dS,dT,q,kP,kQ,kR,kS,dU,kT,kU,kV,kW,a8,kX,kY int32
var kZ,k0,dV,k1,a9,k2,k3,dW,k4,dX,k5,dY,k6,k7,ba,k8 int32
var dZ,d0,k9,la,lb,d1,lc,bb,ld,le,d2,d3,r,lf,lg,lh int32
var li,d4,lj,lk,ll,lm,bc,ln,lo,lp,lq,d5,lr,bd,ls,lt int32
var d6,lu,d7,d8,lv,lw,lx,ly,d9,lz,lA,be,lB,ea,eb,lC int32
var lD,lE,ec,lF,bf,lG,lH,ed,ee,s,lI,lJ,lK,lL,ef,lM int32
var lN,lO,lP,bg,lQ,lR,lS,lT,eg,lU,bh,lV,lW,eh,lX,ei int32
var lY,ej,ek,lZ,l5,l6,l7,l8,el,em,en,l9,ma,bi,mb,eo int32
var mc,w,md,me,mf,bj,mg,mh,mi,mj,bk,mk,ml,mm,mn,ep int32
var mo,eq,bl,mp,mq,mr,ms,bm,mt,bn,bo,mu,mv,bp,mw,c int32
var x,er int32
var mx,my,mz,y,mA,mB,mC,mD,mE,mF,mG,z,bq,br,es,et int64
var A,bs,eu,ev,ew,ex,ey,ez,mH,B,bt,O,mI,C,bu,P int64
var Q,eA,bv,eB,bw,eC,eD,eE,eF,eG,eH,mJ,mK,mL,mM,mN int64
var eI,mO,eJ,mP,eK,mQ,eL,mR,mS,mT,eM,mU,eN,mV,eO,mW int64
var mX,eP,mY,eQ,mZ,eR,m0,eS,m1,eT,m2,eU,m3,bx,by,m4 int64
var R,m5,bz,S,T,m6,bA,bB,m7,U,m8,bC,V,W,m9,bD int64
var bE,na,X,nb,bF,Y,Z,nc,bG,bH,nd,aa,ne,bI,ab,ac int64
var nf,eV,ng,nh,eW,ni,eX,nj,eY,nk,nl,eZ,nm,e0,nn,e1 int64
var no,np,e2,nq,e3,nr,e4,ns,nt,e5,nu,e6,nv,nw,nx,ny int64
var e7,nz,e8,nA,e9,nB,nC,bJ,nD,bK,bL,fa int64
fb= *_i32(a,uint32(l1)+40)
bM=fb+l2<<5
f= *_i32(a,uint32(bM)+16)
if f!=0{goto W
}
ao= *_i32(a,uint32(bM)+8)
if 0<=ao{goto X
}
er=0
Y:return er
W: *_i64(a,uint32(l4)+8)=int64(-9223372036854775807-1)
*_i64(a,uint32(l4))=9223372036854775807
bN=0
*_u16(a,uint32(l4)+16)=uint16(bN)
fc= *_i32(a,uint32(f)+4)
if fc<bN{goto k
}
fd=int32(*_u8(a,uint32(f)+68))
if fd!=1{goto k
}
fe= *_i32(a,uint32(f)+48)
if fe!=0{goto Z
}
ae= *_i32(a,uint32(l1)+44)
fL= *_i32(a,uint32(f)+80)
fM= *_i32(a,uint32(fL))
H=ae+fM*40
fN=int32(*_u8(a,uint32(H)+4))
if fN&1!=0{goto aa
}
if l3==0{goto b
}
bZ= *_i32(a,uint32(f)+40)
if bZ<0{goto ab
}
ah=ae+bZ*40
f6=int32(*_u8(a,uint32(ah)+4))
if f6&1!=0{goto ac
}
f9=1
*_u8(a,uint32(l4)+16)=uint8(f9)
O=int64(-9223372036854775807-1)
h: *_i64(a,uint32(l4))=O
b0= *_i32(a,uint32(f)+44)
if b0<0{goto ad
}
ai=ae+b0*40
gb=int32(*_u8(a,uint32(ai)+4))
if gb&1!=0{goto ae
}
ge=1
*_u8(a,uint32(l4)+17)=uint8(ge)
*_i64(a,uint32(l4)+8)=9223372036854775807
b:mJ= *_i64(a,uint32(l4))
mK= *_i64(a,uint32(l4)+8)
return base.B2i32(mJ<=mK)
k:gf= *_i32(a,uint32(l1)+8)
gg= *_i32(a,uint32(f)+64)
b1= *_i32(a,uint32(gf+gg*56)+20)
if b1==0{goto b
}
gh= *_i32(a,uint32(l1)+44)
gi= *_i32(a,uint32(f)+80)
b2=0
aj=b2
b3=b1
ak=gi
P=int64(-9223372036854775807-1)
Q=9223372036854775807
al=b2
af:gj= *_i32(a,uint32(ak))
t=gh+gj*40
gk=int32(*_u8(a,uint32(t)+4))
if gk&1!=0{goto ag
}
if l3==0{b6=aj
eG=P
eH=Q
b7=al
goto ah
}
eC=9223372036854775807
*_i64(a,uint32(l4)+8)=eC
eD=int64(-9223372036854775807-1)
*_i64(a,uint32(l4))=eD
am=1
*_u8(a,uint32(l4)+16)=uint8(am)
eE=eC
eF=eD
b5=am
an=am
ai: *_u8(a,uint32(l4)+17)=uint8(an)
b6=an
eG=eE
eH=eF
b7=b5
ah:b8=b3-1
if b8!=0{aj=b6
b3=b8
ak=ak+4
P=eG
Q=eH
al=b7
goto af
}
goto b
Z:ff= *_i32(a,uint32(l1)+44)
fg= *_i32(a,uint32(f)+80)
bO= *_i32(a,uint32(fg))
D=ff+bO*40
fh=int32(*_u8(a,uint32(D)+4))
if fh&1!=0{goto aj
}
if l3==0{goto b
}
*_i64(a,uint32(l4)+8)=9223372036854775807
*_i64(a,uint32(l4))=int64(-9223372036854775807-1)
fK=257
*_u16(a,uint32(l4)+16)=uint16(fK)
goto b
aj:mx= *_i64(a,uint32(D)+24)
*_i64(a,uint32(l4)+16)=mx
my= *_i64(a,uint32(D)+16)
*_i64(a,uint32(l4)+8)=my
mz= *_i64(a,uint32(D)+8)
*_i64(a,uint32(l4))=mz
y= *_i64(a,uint32(f)+8)
mA= *_i64(a,uint32(f)+16)
if y!=mA{goto b
}
fi=int32(*_u8(a,uint32(f)+24))
if fi!=0{goto b
}
fj=int32(*_u8(a,uint32(f)+25))
if fj!=0{goto b
}
fk= *_i32(a,uint32(f)+40)
if 0<=fk{goto b
}
fl= *_i32(a,uint32(f)+44)
if 0<=fl{goto b
}
ad= *_i32(a,uint32(l1)+40)
E= *_i32(a,uint32(ad+bO<<5)+8)
if E<0{goto b
}
fm= *_i32(a,uint32(l0)+68)
fn=int32(*_u8(a,uint32(fm+E*28)+24))
switch fn-34{case 0,2:case 1,3:goto ak
default:goto b
}
fz=int32(*_u8(a,uint32(l4)+17))
if fz!=0{goto b
}
fA= *_i32(a,uint32(l1)+36)
fB= *_i32(a,uint32(fA+E*36))
G= *_i32(a,uint32(ad+fB<<5)+16)
if G==0{goto b
}
fC= *_i32(a,uint32(G)+4)
if 0<=fC{goto b
}
fD= *_i32(a,uint32(l1)+8)
fE= *_i32(a,uint32(G)+64)
fF= *_i32(a,uint32(fD+fE*56)+20)
if fF!=2{goto b
}
bR= *_i32(a,uint32(G)+80)
fG= *_i32(a,uint32(bR)+4)
if fG!=l2{goto b
}
fH= *_i32(a,uint32(l1)+44)
fI= *_i32(a,uint32(bR))
bS=fH+fI*40
fJ=int32(*_u8(a,uint32(bS)+4))
if fJ&1==0{goto b
}
mC= *_i64(a,uint32(bS)+16)
if y<=mC{goto b
}
*_i64(a,uint32(l4)+8)=y-1
goto b
ak:fo=int32(*_u8(a,uint32(l4)+16))
if fo!=0{goto b
}
fp= *_i32(a,uint32(l1)+36)
fq= *_i32(a,uint32(fp+E*36))
F= *_i32(a,uint32(ad+fq<<5)+16)
if F==0{goto b
}
fr= *_i32(a,uint32(F)+4)
if 0<=fr{goto b
}
fs= *_i32(a,uint32(l1)+8)
ft= *_i32(a,uint32(F)+64)
fu= *_i32(a,uint32(fs+ft*56)+20)
if fu!=2{goto b
}
bP= *_i32(a,uint32(F)+80)
fv= *_i32(a,uint32(bP)+4)
if fv!=l2{goto b
}
fw= *_i32(a,uint32(l1)+44)
fx= *_i32(a,uint32(bP))
bQ=fw+fx*40
fy=int32(*_u8(a,uint32(bQ)+4))
if fy&1==0{goto b
}
mB= *_i64(a,uint32(bQ)+8)
if mB<=y{goto b
}
*_i64(a,uint32(l4))=y+1
goto b
aa:mD= *_i64(a,uint32(H)+24)
*_i64(a,uint32(l4)+16)=mD
mE= *_i64(a,uint32(H)+16)
*_i64(a,uint32(l4)+8)=mE
mF= *_i64(a,uint32(H)+8)
*_i64(a,uint32(l4))=mF
bT= *_i32(a,uint32(f)+40)
if bT<0{goto al
}
if l3==0{goto am
}
fR= *_i32(a,uint32(l1)+44)
af=fR+bT*40
fS=int32(*_u8(a,uint32(af)+4))
if fS&1==0{goto i
}
fT=int32(*_u8(a,uint32(af)+24))
if fT==1{goto an
}
bV=0
ao:fV=bV&1
*_u8(a,uint32(l4)+16)=uint8(fV)
z= *_i64(a,uint32(f)+8)
bq= *_i64(a,uint32(af)+8)
if base.B2i32(0<z)&base.B2i32(z^9223372036854775807<bq)!=0{goto i
}
if base.B2i32(z<0)&base.B2i32(bq<int64(-9223372036854775807-1)-z)!=0{goto i
}
br=bq+z
ap:es= *_i64(a,uint32(l4))
if es<br{goto aq
}
et=es
ar: *_i64(a,uint32(l4))=et
i:bW= *_i32(a,uint32(f)+44)
if bW<0{goto l
}
if l3==0{goto b
}
fW= *_i32(a,uint32(l1)+44)
ag=fW+bW*40
fX=int32(*_u8(a,uint32(ag)+4))
if fX&1==0{goto b
}
A= *_i64(a,uint32(f)+16)
bs= *_i64(a,uint32(ag)+16)
if base.B2i32(0<A)&base.B2i32(A^9223372036854775807<bs)!=0{goto m
}
if base.B2i32(A<0)&base.B2i32(bs<int64(-9223372036854775807-1)-A)!=0{goto m
}
eu=bs+A
ev= *_i64(a,uint32(l4)+8)
if eu<ev{goto as
}
ew=ev
at: *_i64(a,uint32(l4)+8)=ew
m:fY=int32(*_u8(a,uint32(ag)+25))
if fY==1{goto au
}
bX=0
av:f0=bX&1
*_u8(a,uint32(l4)+17)=uint8(f0)
goto b
l:ex= *_i64(a,uint32(f)+16)
ey= *_i64(a,uint32(l4)+8)
if ex<ey{goto aw
}
ez=ey
ax: *_i64(a,uint32(l4)+8)=ez
f2=int32(*_u8(a,uint32(f)+25))
if f2==1{goto ay
}
bY=0
az:f4=bY&1
*_u8(a,uint32(l4)+17)=uint8(f4)
goto b
am:f1= *_i32(a,uint32(f)+44)
if 0<=f1{goto b
}
goto l
al:fO=int32(*_u8(a,uint32(f)+24))
if fO==1{goto aA
}
bU=0
aB:fQ=bU&1
*_u8(a,uint32(l4)+16)=uint8(fQ)
mG= *_i64(a,uint32(f)+8)
br=mG
goto ap
aA:fP=int32(*_u8(a,uint32(l4)+16))
bU=fP
goto aB
an:fU=int32(*_u8(a,uint32(l4)+16))
bV=fU
goto ao
aq:et=br
goto ar
as:ew=eu
goto at
au:fZ=int32(*_u8(a,uint32(l4)+17))
bX=fZ
goto av
aw:ez=ex
goto ax
ay:f3=int32(*_u8(a,uint32(l4)+17))
bY=f3
goto az
ab:f5=int32(*_u8(a,uint32(f)+24))
*_u8(a,uint32(l4)+16)=uint8(f5)
mH= *_i64(a,uint32(f)+8)
O=mH
goto h
ac:B= *_i64(a,uint32(f)+8)
bt= *_i64(a,uint32(ah)+8)
if base.B2i32(0<B)&base.B2i32(B^9223372036854775807<bt)==0{goto aC
}
aD:f7=1
*_u8(a,uint32(l4)+16)=uint8(f7)
O=int64(-9223372036854775807-1)
goto h
aE:f8=int32(*_u8(a,uint32(ah)+24))
*_u8(a,uint32(l4)+16)=uint8(f8)
O=B+bt
goto h
aC:if base.B2i32(B<0)&base.B2i32(bt<int64(-9223372036854775807-1)-B)==0{goto aE
}
goto aD
ad:mI= *_i64(a,uint32(f)+16)
*_i64(a,uint32(l4)+8)=mI
ga=int32(*_u8(a,uint32(f)+25))
*_u8(a,uint32(l4)+17)=uint8(ga)
goto b
ae:C= *_i64(a,uint32(f)+16)
bu= *_i64(a,uint32(ai)+16)
if base.B2i32(0<C)&base.B2i32(C^9223372036854775807<bu)==0{goto aF
}
aG: *_i64(a,uint32(l4)+8)=9223372036854775807
gc=1
*_u8(a,uint32(l4)+17)=uint8(gc)
goto b
aH: *_i64(a,uint32(l4)+8)=bu+C
gd=int32(*_u8(a,uint32(ai)+25))
*_u8(a,uint32(l4)+17)=uint8(gd)
goto b
aF:if base.B2i32(C<0)&base.B2i32(bu<int64(-9223372036854775807-1)-C)==0{goto aH
}
goto aG
ag:gl=int32(*_u8(a,uint32(t)+24))
b4=al|gl
*_u8(a,uint32(l4)+16)=uint8(b4)
eA= *_i64(a,uint32(t)+8)
if Q<eA{goto aI
}
bv=eA
aJ: *_i64(a,uint32(l4))=bv
eB= *_i64(a,uint32(t)+16)
if eB<P{goto aK
}
bw=eB
aL: *_i64(a,uint32(l4)+8)=bw
gm=int32(*_u8(a,uint32(t)+25))
eE=bw
eF=bv
b5=b4
an=aj|gm
goto ai
aI:bv=Q
goto aJ
aK:bw=P
goto aL
X:gn= *_i32(a,uint32(l0)+68)
b=gn+ao*28
gp= *_i32(a,uint32(l1)+36)
e=gp+ao*36
d=0
*_u16(a,uint32(l4)+16)=uint16(d)
b9=int32(*_u8(a,uint32(b)+24))
switch b9-1{case 0,1,2,3,4,5,6,8,9,10:goto aM
default:c=d
case 12:goto aN
case 21:goto aO
case 22,23,24,26,27,28:goto aP
case 25:goto aQ
case 30,151,166,168:goto aR
case 33:goto aS
case 34:goto aT
case 35:goto aU
case 36:goto aV
case 50:goto aW
case 59,128,129,130:goto aX
case 62,63:goto aY
case 74,75:goto aZ
case 116:goto a0
case 120:goto a1
case 136:goto a2
case 170:goto a3
case 189:goto a4
}
a:x=c
g:er=x
goto Y
c:c=1
goto a
j:fa= -1
*_i64(a,uint32(l4)+8)=bK^fa
*_i64(a,uint32(l4))=bL^fa
goto c
n:mu=int32(*_u8(a,uint32(bn)+8))
if mu==4{goto a5
}
bJ=int64(-9223372036854775807-1)
a6:if ca==0{goto a7
}
bp=bo
a8:mw=int32(*_u8(a,uint32(bp)+8))
if mw!=4{bK=bJ
bL=9223372036854775807
goto j
}
nD= *_i64(a,uint32(bp))
bK=bJ
bL=nD
goto j
o:mp=int32(*_u8(a,uint32(bl)+8))
if mp==4{goto a9
}
e9=int64(-9223372036854775807-1)
ba: *_i64(a,uint32(l4))=e9
if cq!=0{goto bb
}
mr= *_i32(a,uint32(l0)+124)
ms= *_i32(a,uint32(b)+4)
bm=mr+ms<<4
bc:mt=int32(*_u8(a,uint32(bm)+8))
if mt!=4{goto bd
}
nB= *_i64(a,uint32(bm))
*_i64(a,uint32(l4)+8)=nB
goto c
p: *_u8(a,uint32(l4)+17)=uint8(eq)
goto c
q:eq=1
goto p
r:mg=int32(*_u8(a,uint32(bj)+8))
if mg==4{goto be
}
e7=int64(-9223372036854775807-1)
bf: *_i64(a,uint32(l4))=e7
if at!=0{goto bg
}
mi= *_i32(a,uint32(l0)+124)
mj= *_i32(a,uint32(b)+4)
bk=mi+mj<<4
bh:mk=int32(*_u8(a,uint32(bk)+8))
if mk==4{goto bi
}
e8=9223372036854775807
bj: *_i64(a,uint32(l4)+8)=e8
if at!=0{goto bk
}
mm= *_i32(a,uint32(l0)+124)
mn= *_i32(a,uint32(b)+4)
ep=mm+mn<<4
bl:mo=int32(*_u8(a,uint32(ep)+8))
if mo==4{eq=0
goto p
}
goto q
bm:me=int32(*_u8(a,uint32(cD)+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(me!=4))
mf= *_i32(a,uint32(b)+4)
bj=mf
goto r
aX:l8= *_i32(a,uint32(e)+20)
if l8!=l2{c=d
goto a
}
el= *(*int32)(unsafe.Add(a,_consts[16]))
em= *_i32(a,uint32(l0+el<<2+132))
if em==0{c=d
goto a
}
en= *_i32(a,uint32(em)+64)
if en==0{c=d
goto a
}
l9= *_i32(a,uint32(l0)+68)
ma=base.I32_div_s(b-l9,int32(7))
bi= *_i32(a,uint32(en+ma))
if bi==0{c=d
goto a
}
mb=int32(*_u8(a,uint32(bi)+27))
if mb!=0{c=d
goto a
}
eo= *_i32(a,uint32(bi)+12)
mc=int32(*_u8(a,uint32(eo)))
if mc!=2{c=d
goto a
}
w= *_i32(a,uint32(eo+el<<2+132))
if w==0{c=d
goto a
}
md=int32(*_u8(a,uint32(w)+76))
if md&1==0{c=d
goto a
}
nv= *_i64(a,uint32(w)+96)
*_i64(a,uint32(l4)+16)=nv
nw= *_i64(a,uint32(w)+88)
*_i64(a,uint32(l4)+8)=nw
nx= *_i64(a,uint32(w)+80)
*_i64(a,uint32(l4))=nx
goto c
a4: *_i64(a,uint32(l4)+8)=9223372036854775807
*_i64(a,uint32(l4))=int64(-9223372036854775807-1)
goto c
a3: *_i64(a,uint32(l4)+8)=9223372036854775807
*_i64(a,uint32(l4))=0
goto c
a1:l7= *_i32(a,uint32(e)+20)
if l7!=l2{c=d
goto a
}
*_i64(a,uint32(l4)+8)=9223372036854775807
*_i64(a,uint32(l4))=0
goto c
aY:lY= *_i32(a,uint32(e)+20)
if lY!=l2{c=d
goto a
}
ej= *_i32(a,uint32(l0)+28)
if ej==0{c=d
goto a
}
ek= *_i32(a,uint32(b)+4)
lZ= *_i32(a,uint32(l0)+20)
if uint32(lZ)<uint32(ek){c=d
goto a
}
l5= *_i32(a,uint32(ej+ek*20-12))
if l5&262141!=16{c=d
goto a
}
l6=0
*_u8(a,uint32(l4)+17)=uint8(l6)
*_i64(a,uint32(l4)+8)=9223372036854775807
*_i64(a,uint32(l4))=int64(-9223372036854775807-1)
goto c
a2:ly= *_i32(a,uint32(e)+12)
if ly!=l2{c=d
goto a
}
d9=int32(*_u8(a,uint32(b-4)))
if 29<uint32(d9){c=d
goto a
}
if int32(1)<<(uint(d9)%32)&998244352==0{c=d
goto a
}
lz=int32(*_u8(a,uint32(b)+25))
switch lz{case 0:c=d
goto a
case 1:goto bn
default:}
ed= *_i32(a,uint32(l1)+44)
if ed==0{c=d
goto a
}
ee= *_i32(a,uint32(e))
if ee<0{c=d
goto a
}
s=ed+ee*40
lI=int32(*_u8(a,uint32(s)+4))
if lI&1==0{c=d
goto a
}
ns= *_i64(a,uint32(s)+8)
*_i64(a,uint32(l4))=ns
lJ=int32(*_u8(a,uint32(s)+4))
if lJ&1!=0{goto bo
}
e5=9223372036854775807
bp: *_i64(a,uint32(l4)+8)=e5
lK=int32(*_u8(a,uint32(s)+4))
if lK&1!=0{goto bq
}
ef=1
br: *_u8(a,uint32(l4)+16)=uint8(ef)
lM=int32(*_u8(a,uint32(s)+4))
if lM&1==0{goto s
}
lN=int32(*_u8(a,uint32(s)+25))
*_u8(a,uint32(l4)+17)=uint8(lN)
goto c
aQ:d8= *_i32(a,uint32(b)+16)
switch d8-8{case 0,4:c=d
goto a
default:}
lv= *_i32(a,uint32(e)+12)
if l2!=lv{goto bs
}
bt:lx=Fn11351(m,l0,l1,b,e,d8&255,l4)
a=m.M
x=lx
goto g
aP:k5= *_i32(a,uint32(e)+48)
if k5!=l2{c=d
goto a
}
dY=1
k6=int32(*_u8(a,uint32(b)+53))
switch k6{case 0:c=dY
goto a
case 1:goto bu
default:}
d2= *_i32(a,uint32(l1)+44)
if d2==0{goto c
}
d3= *_i32(a,uint32(e)+36)
if d3<0{goto c
}
r=d2+d3*40
lf=int32(*_u8(a,uint32(r)+4))
if lf&1==0{c=dY
goto a
}
no= *_i64(a,uint32(r)+8)
*_i64(a,uint32(l4))=no
lg=int32(*_u8(a,uint32(r)+4))
if lg&1!=0{goto bv
}
e2=9223372036854775807
bw: *_i64(a,uint32(l4)+8)=e2
lh=int32(*_u8(a,uint32(r)+4))
if lh&1!=0{goto bx
}
d4=1
by: *_u8(a,uint32(l4)+16)=uint8(d4)
lj=int32(*_u8(a,uint32(r)+4))
if lj&1==0{goto t
}
lk=int32(*_u8(a,uint32(r)+25))
*_u8(a,uint32(l4)+17)=uint8(lk)
goto c
aO:kD= *_i32(a,uint32(e)+12)
if kD==l2{goto u
}
kE= *_i32(a,uint32(e)+16)
if kE==l2{goto u
}
kF= *_i32(a,uint32(e)+20)
if kF!=l2{c=d
goto a
}
u:kG=int32(*_u8(a,uint32(b)+26))
switch kG{case 0:c=d
goto a
case 1:goto bz
default:}
dS= *_i32(a,uint32(l1)+44)
if dS==0{c=d
goto a
}
dT= *_i32(a,uint32(e)+4)
if dT<0{c=d
goto a
}
q=dS+dT*40
kP=int32(*_u8(a,uint32(q)+4))
if kP&1==0{c=d
goto a
}
nk= *_i64(a,uint32(q)+8)
*_i64(a,uint32(l4))=nk
kQ=int32(*_u8(a,uint32(q)+4))
if kQ&1!=0{goto bA
}
eZ=9223372036854775807
bB: *_i64(a,uint32(l4)+8)=eZ
kR=int32(*_u8(a,uint32(q)+4))
if kR&1!=0{goto bC
}
dU=1
bD: *_u8(a,uint32(l4)+16)=uint8(dU)
kT=int32(*_u8(a,uint32(q)+4))
if kT&1==0{goto v
}
kU=int32(*_u8(a,uint32(q)+25))
*_u8(a,uint32(l4)+17)=uint8(kU)
goto c
aZ:kd= *_i32(a,uint32(e)+12)
if kd!=l2{c=d
goto a
}
ke=int32(*_u8(a,uint32(b)+25))
switch ke{case 0:c=d
goto a
case 1:goto bE
default:}
dJ= *_i32(a,uint32(l1)+44)
if dJ==0{c=d
goto a
}
dK= *_i32(a,uint32(e))
if dK<0{c=d
goto a
}
p=dJ+dK*40
kn=int32(*_u8(a,uint32(p)+4))
if kn&1==0{c=d
goto a
}
ng= *_i64(a,uint32(p)+8)
*_i64(a,uint32(l4))=ng
ko=int32(*_u8(a,uint32(p)+4))
if ko&1!=0{goto bF
}
eW=9223372036854775807
bG: *_i64(a,uint32(l4)+8)=eW
kp=int32(*_u8(a,uint32(p)+4))
if kp&1!=0{goto bH
}
dL=1
bI: *_u8(a,uint32(l4)+16)=uint8(dL)
kr=int32(*_u8(a,uint32(p)+4))
if kr&1==0{goto w
}
ks=int32(*_u8(a,uint32(p)+25))
*_u8(a,uint32(l4)+17)=uint8(ks)
goto c
aV:jK= *_i32(a,uint32(e)+12)
if l2!=jK{goto bJ
}
bK:jM=int32(*_u8(a,uint32(b)+25))
switch jM{case 0:c=d
goto a
case 1:goto bL
default:}
dz= *_i32(a,uint32(l1)+44)
if dz==0{c=d
goto a
}
dA= *_i32(a,uint32(e))
if dA<0{c=d
goto a
}
o=dz+dA*40
jV=int32(*_u8(a,uint32(o)+4))
if jV&1==0{c=d
goto a
}
bH= *_i64(a,uint32(o)+8)
*_i64(a,uint32(l4))=bH
jW=int32(*_u8(a,uint32(o)+4))
if jW&1!=0{goto bM
}
aa=9223372036854775807
bN: *_i64(a,uint32(l4)+8)=aa
dB=1
dC=l4+8
jX=int32(*_u8(a,uint32(o)+4))
if jX&dB!=0{goto bO
}
dD=1
bP: *_u8(a,uint32(l4)+16)=uint8(dD)
jZ=int32(*_u8(a,uint32(o)+4))
if jZ&1==0{a0=dC
N=dB
ab=aa
ac=bH
goto x
}
j0=int32(*_u8(a,uint32(o)+25))
a0=dC
N=j0
ab=aa
ac=bH
x: *_u8(a,uint32(l4)+17)=uint8(N)
a1=1
kb= *_i32(a,uint32(e)+20)
if kb==l2{c=a1
goto a
}
if ac!=int64(-9223372036854775807-1){goto bQ
}
kc=1
*_u8(a,uint32(l4)+16)=uint8(kc)
bR:if ab==int64(-9223372036854775807-1){c=a1
goto a
}
if N&1!=0{c=a1
goto a
}
*_i64(a,uint32(a0))=ab-1
goto c
aU:jh= *_i32(a,uint32(e)+12)
if l2!=jh{goto bS
}
bT:jj=int32(*_u8(a,uint32(b)+25))
switch jj{case 0:c=d
goto a
case 1:goto bU
default:}
dn= *_i32(a,uint32(l1)+44)
if dn==0{c=d
goto a
}
do= *_i32(a,uint32(e))
if do<0{c=d
goto a
}
n=dn+do*40
js=int32(*_u8(a,uint32(n)+4))
if js&1==0{c=d
goto a
}
bE= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l4))=bE
jt=int32(*_u8(a,uint32(n)+4))
if jt&1!=0{goto bV
}
X=9223372036854775807
bW: *_i64(a,uint32(l4)+8)=X
aQ=1
dp=l4+8
ju=int32(*_u8(a,uint32(n)+4))
if ju&aQ!=0{goto bX
}
L=aQ
bY: *_u8(a,uint32(l4)+16)=uint8(L)
jw=int32(*_u8(a,uint32(n)+4))
if jw&1==0{aT=L
aU=aQ
aV=dp
Y=X
Z=bE
goto y
}
jx=int32(*_u8(a,uint32(n)+25))
aT=L
aU=jx
aV=dp
Y=X
Z=bE
y: *_u8(a,uint32(l4)+17)=uint8(aU)
dv=1
jI= *_i32(a,uint32(e)+20)
if jI==l2{c=dv
goto a
}
if Y!=9223372036854775807{goto bZ
}
jJ=1
*_u8(a,uint32(l4)+17)=uint8(jJ)
b0:if(base.B2i32(Z==9223372036854775807)|aT)&1!=0{c=dv
goto a
}
*_i64(a,uint32(l4))=Z+1
x=1
goto g
aT:iP= *_i32(a,uint32(e)+12)
if l2!=iP{goto b1
}
b2:iR=int32(*_u8(a,uint32(b)+25))
switch iR{case 0:c=d
goto a
case 1:goto b3
default:}
dc= *_i32(a,uint32(l1)+44)
if dc==0{c=d
goto a
}
dd= *_i32(a,uint32(e))
if dd<0{c=d
goto a
}
l=dc+dd*40
i0=int32(*_u8(a,uint32(l)+4))
if i0&1==0{c=d
goto a
}
bB= *_i64(a,uint32(l)+8)
*_i64(a,uint32(l4))=bB
i1=int32(*_u8(a,uint32(l)+4))
if i1&1!=0{goto b4
}
U=9223372036854775807
b5: *_i64(a,uint32(l4)+8)=U
de=1
df=l4+8
i2=int32(*_u8(a,uint32(l)+4))
if i2&de!=0{goto b6
}
dg=1
b7: *_u8(a,uint32(l4)+16)=uint8(dg)
i4=int32(*_u8(a,uint32(l)+4))
if i4&1==0{aN=df
K=de
V=U
W=bB
goto z
}
i5=int32(*_u8(a,uint32(l)+25))
aN=df
K=i5
V=U
W=bB
z: *_u8(a,uint32(l4)+17)=uint8(K)
if W!=int64(-9223372036854775807-1){goto b8
}
jg=1
*_u8(a,uint32(l4)+16)=uint8(jg)
b9:dj=1
if V==int64(-9223372036854775807-1){c=dj
goto a
}
if K&1!=0{c=dj
goto a
}
*_i64(a,uint32(aN))=V-1
goto c
aS:in= *_i32(a,uint32(e)+12)
if l2!=in{goto ca
}
cb:ip=int32(*_u8(a,uint32(b)+25))
switch ip{case 0:c=d
goto a
case 1:goto cc
default:}
c0= *_i32(a,uint32(l1)+44)
if c0==0{c=d
goto a
}
c1= *_i32(a,uint32(e))
if c1<0{c=d
goto a
}
k=c0+c1*40
iy=int32(*_u8(a,uint32(k)+4))
if iy&1==0{c=d
goto a
}
by= *_i64(a,uint32(k)+8)
*_i64(a,uint32(l4))=by
iz=int32(*_u8(a,uint32(k)+4))
if iz&1!=0{goto cd
}
R=9223372036854775807
ce: *_i64(a,uint32(l4)+8)=R
aD=1
c2=l4+8
iA=int32(*_u8(a,uint32(k)+4))
if iA&aD!=0{goto cf
}
J=aD
cg: *_u8(a,uint32(l4)+16)=uint8(J)
iC=int32(*_u8(a,uint32(k)+4))
if iC&1==0{aG=c2
aH=aD
aI=J
S=R
T=by
goto A
}
iD=int32(*_u8(a,uint32(k)+25))
aG=c2
aH=iD
aI=J
S=R
T=by
A: *_u8(a,uint32(l4)+17)=uint8(aH)
if S!=9223372036854775807{goto ch
}
iO=1
*_u8(a,uint32(l4)+17)=uint8(iO)
ci:c8=1
if(base.B2i32(T==9223372036854775807)|aI)&c8!=0{c=c8
goto a
}
*_i64(a,uint32(l4))=T+1
x=1
goto g
a0:cN= *_i32(a,uint32(e)+12)
if cN!=l2{c=d
goto a
}
if cN<0{c=d
goto a
}
hX=int32(*_u8(a,uint32(b)+25))
switch hX{case 0:c=d
goto a
case 1:goto cj
default:}
cS= *_i32(a,uint32(l1)+44)
if cS==0{c=d
goto a
}
cT= *_i32(a,uint32(e))
if cT<0{c=d
goto a
}
j=cS+cT*40
h4=int32(*_u8(a,uint32(j)+4))
if h4&1==0{c=d
goto a
}
h5=int32(*_u8(a,uint32(j)+24))
*_u8(a,uint32(l4)+16)=uint8(h5)
h6=int32(*_u8(a,uint32(j)+4))
if h6&1!=0{goto ck
}
eR=int64(-9223372036854775807-1)
cl: *_i64(a,uint32(l4))=eR
h7=int32(*_u8(a,uint32(j)+4))
if h7&1!=0{goto cm
}
eS=9223372036854775807
cn: *_i64(a,uint32(l4)+8)=eS
h8=int32(*_u8(a,uint32(j)+4))
if h8&1==0{goto B
}
h9=int32(*_u8(a,uint32(j)+25))
*_u8(a,uint32(l4)+17)=uint8(h9)
goto c
aR:cw= *_i32(a,uint32(e)+12)
if cw!=l2{goto d
}
if cw<0{goto d
}
hj=int32(*_u8(a,uint32(b)+25))
switch hj{case 0:goto d
case 1:goto co
default:}
cB= *_i32(a,uint32(l1)+44)
if cB==0{goto d
}
cC= *_i32(a,uint32(e))
if cC<0{goto d
}
h=cB+cC*40
hq=int32(*_u8(a,uint32(h)+4))
if hq&1==0{goto d
}
hr=int32(*_u8(a,uint32(h)+24))
*_u8(a,uint32(l4)+16)=uint8(hr)
hs=int32(*_u8(a,uint32(h)+4))
if hs&1!=0{goto cp
}
eM=int64(-9223372036854775807-1)
cq: *_i64(a,uint32(l4))=eM
ht=int32(*_u8(a,uint32(h)+4))
if ht&1!=0{goto cr
}
eN=9223372036854775807
cs: *_i64(a,uint32(l4)+8)=eN
hu=int32(*_u8(a,uint32(h)+4))
if hu&1==0{goto q
}
hv=int32(*_u8(a,uint32(h)+25))
*_u8(a,uint32(l4)+17)=uint8(hv)
goto c
aW:gI= *_i32(a,uint32(e)+12)
if l2==gI{goto ct
}
g8= *_i32(a,uint32(e)+20)
if g8!=l2{c=d
goto a
}
g9= *_i32(a,uint32(b)+16)
if g9!=4{c=d
goto a
}
ha=int32(*_u8(a,uint32(b)+25))
switch ha{case 0:goto e
case 1:goto cu
default:}
ct= *_i32(a,uint32(l1)+44)
if ct==0{goto e
}
cu= *_i32(a,uint32(e))
if cu<0{goto e
}
I=ct+cu*40
hg=int32(*_u8(a,uint32(I)+4))
if hg&1==0{goto e
}
mR= *_i64(a,uint32(I)+8)
*_i64(a,uint32(l4))=mR
hh=int32(*_u8(a,uint32(I)+4))
if hh&1==0{goto cv
}
mS= *_i64(a,uint32(I)+16)
*_i64(a,uint32(l4)+8)=mS
goto c
aN:gs= *_i32(a,uint32(e)+20)
if gs!=l2{c=d
goto a
}
gt=int32(*_u8(a,uint32(b)+25))
switch gt{case 0:c=d
goto a
case 1:goto cw
default:}
cf= *_i32(a,uint32(l1)+44)
if cf==0{c=d
goto a
}
cg= *_i32(a,uint32(e))
if cg<0{c=d
goto a
}
u=cf+cg*40
gC=int32(*_u8(a,uint32(u)+4))
if gC&1==0{c=d
goto a
}
gD=int32(*_u8(a,uint32(u)+24))
if gD!=0{goto f
}
gE=int32(*_u8(a,uint32(u)+25))
if gE!=0{goto f
}
mL= *_i64(a,uint32(u)+8)
mM= *_i64(a,uint32(u)+16)
bK=mL
bL=mM
goto j
aM:gq= *_i32(a,uint32(e)+20)
if gq!=l2{c=d
goto a
}
gr=Fn11351(m,l0,l1,b,e,b9,l4)
a=m.M
x=gr
goto g
f: *_i64(a,uint32(l4)+8)=9223372036854775807
*_i64(a,uint32(l4))=int64(-9223372036854775807-1)
goto c
cx:v= *_i32(a,uint32(b)+4)
gF=int32(*_u8(a,uint32(v)+8))
if gF!=4{c=d
goto a
}
gG=int32(*_u8(a,uint32(v)+8))
if gG!=4{goto f
}
gH=int32(*_u8(a,uint32(v)+8))
if gH==4{bn=v
bo=v
goto n
}
goto f
cw:gu= *_i32(a,uint32(l0)+4)
ca=gu&33554432
if ca!=0{goto cx
}
ap= *_i32(a,uint32(b)+4)
cb=4
cc=ap<<(uint(cb)%32)
gv= *_i32(a,uint32(l0)+124)
gw=int32(*_u8(a,uint32(cc+gv)+8))
if gw!=cb{c=d
goto a
}
gx= *_i32(a,uint32(l0)+124)
gy=int32(*_u8(a,uint32(gx+cc)+8))
if gy!=4{goto f
}
cd=4
ce=ap<<(uint(cd)%32)
gz= *_i32(a,uint32(l0)+124)
gA=int32(*_u8(a,uint32(ce+gz)+8))
if gA!=cd{goto f
}
gB= *_i32(a,uint32(l0)+124)
bn=gB+ce
bo=ap
goto n
ct:if l2<0{c=d
goto a
}
gJ=int32(*_u8(a,uint32(b)+25))
switch gJ{case 0:c=d
goto a
case 1:goto cy
default:}
cl= *_i32(a,uint32(l1)+44)
if cl==0{c=d
goto a
}
cm= *_i32(a,uint32(e))
if cm<0{c=d
goto a
}
g=cl+cm*40
gQ=int32(*_u8(a,uint32(g)+4))
if gQ&1==0{c=d
goto a
}
gR=int32(*_u8(a,uint32(g)+24))
*_u8(a,uint32(l4)+16)=uint8(gR)
gS=int32(*_u8(a,uint32(g)+4))
if gS&1!=0{goto cz
}
eI=int64(-9223372036854775807-1)
cA: *_i64(a,uint32(l4))=eI
gT=int32(*_u8(a,uint32(g)+4))
if gT&1!=0{goto cB
}
eJ=9223372036854775807
cC: *_i64(a,uint32(l4)+8)=eJ
gU=int32(*_u8(a,uint32(g)+4))
if gU&1==0{goto C
}
gV=int32(*_u8(a,uint32(g)+25))
*_u8(a,uint32(l4)+17)=uint8(gV)
goto c
D: *_u8(a,uint32(l4)+17)=uint8(cp)
goto c
C:cp=1
goto D
E:gZ=int32(*_u8(a,uint32(ar)+8))
if gZ==4{goto cD
}
eK=int64(-9223372036854775807-1)
cE: *_i64(a,uint32(l4))=eK
if aq!=0{goto cF
}
g1= *_i32(a,uint32(l0)+124)
g2= *_i32(a,uint32(b)+4)
as=g1+g2<<4
cG:g3=int32(*_u8(a,uint32(as)+8))
if g3==4{goto cH
}
eL=9223372036854775807
cI: *_i64(a,uint32(l4)+8)=eL
if aq!=0{goto cJ
}
g5= *_i32(a,uint32(l0)+124)
g6= *_i32(a,uint32(b)+4)
co=g5+g6<<4
cK:g7=int32(*_u8(a,uint32(co)+8))
if g7==4{cp=0
goto D
}
goto C
cL:cn= *_i32(a,uint32(b)+4)
gW=int32(*_u8(a,uint32(cn)+8))
if gW!=4{c=d
goto a
}
gX=int32(*_u8(a,uint32(cn)+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(gX!=4))
gY= *_i32(a,uint32(b)+4)
ar=gY
goto E
cy:gK= *_i32(a,uint32(l0)+4)
aq=gK&33554432
if aq!=0{goto cL
}
gL= *_i32(a,uint32(b)+4)
ch=4
ci=gL<<(uint(ch)%32)
gM= *_i32(a,uint32(l0)+124)
gN=int32(*_u8(a,uint32(ci+gM)+8))
if gN!=ch{c=d
goto a
}
cj= *_i32(a,uint32(l0)+124)
gO=int32(*_u8(a,uint32(cj+ci)+8))
ck=4
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(gO!=ck))
gP= *_i32(a,uint32(b)+4)
ar=cj+gP<<(uint(ck)%32)
goto E
cz:mN= *_i64(a,uint32(g)+8)
eI=mN
goto cA
cB:mO= *_i64(a,uint32(g)+16)
eJ=mO
goto cC
cD:mP= *_i64(a,uint32(ar))
eK=mP
goto cE
cF:g0= *_i32(a,uint32(b)+4)
as=g0
goto cG
cH:mQ= *_i64(a,uint32(as))
eL=mQ
goto cI
cJ:g4= *_i32(a,uint32(b)+4)
co=g4
goto cK
e: *_i64(a,uint32(l4)+8)=9223372036854775807
*_i64(a,uint32(l4))=int64(-9223372036854775807-1)
goto c
cM:cv= *_i32(a,uint32(b)+4)
hi=int32(*_u8(a,uint32(cv)+8))
if hi==4{bl=cv
goto o
}
goto e
cu:hb= *_i32(a,uint32(l0)+4)
cq=hb&33554432
if cq!=0{goto cM
}
hc= *_i32(a,uint32(b)+4)
cr=4
cs=hc<<(uint(cr)%32)
hd= *_i32(a,uint32(l0)+124)
he=int32(*_u8(a,uint32(cs+hd)+8))
if he!=cr{goto e
}
hf= *_i32(a,uint32(l0)+124)
bl=hf+cs
goto o
cv: *_i64(a,uint32(l4)+8)=9223372036854775807
goto c
d:hx= *_i32(a,uint32(e)+20)
if hx!=l2{c=d
goto a
}
hy=int32(*_u8(a,uint32(b)+25))
switch hy{case 0:c=d
goto a
case 1:goto cN
default:}
cH= *_i32(a,uint32(l1)+44)
if cH==0{c=d
goto a
}
cI= *_i32(a,uint32(e))
if cI<0{c=d
goto a
}
i=cH+cI*40
hH=int32(*_u8(a,uint32(i)+4))
if hH&1==0{c=d
goto a
}
mW= *_i64(a,uint32(i)+8)
*_i64(a,uint32(l4))=mW
hI=int32(*_u8(a,uint32(i)+4))
if hI&1!=0{goto cO
}
eP=9223372036854775807
cP: *_i64(a,uint32(l4)+8)=eP
hJ=int32(*_u8(a,uint32(i)+4))
if hJ&1!=0{goto cQ
}
cJ=1
cR: *_u8(a,uint32(l4)+16)=uint8(cJ)
hL=int32(*_u8(a,uint32(i)+4))
if hL&1==0{goto F
}
hM=int32(*_u8(a,uint32(i)+25))
*_u8(a,uint32(l4)+17)=uint8(hM)
goto c
cS:cD= *_i32(a,uint32(b)+4)
hw=int32(*_u8(a,uint32(cD)+8))
if hw==4{goto bm
}
goto d
co:hk= *_i32(a,uint32(l0)+4)
at=hk&33554432
if at!=0{goto cS
}
hl= *_i32(a,uint32(b)+4)
cx=4
cy=hl<<(uint(cx)%32)
hm= *_i32(a,uint32(l0)+124)
hn=int32(*_u8(a,uint32(cy+hm)+8))
if hn!=cx{goto d
}
cz= *_i32(a,uint32(l0)+124)
ho=int32(*_u8(a,uint32(cz+cy)+8))
cA=4
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(ho!=cA))
hp= *_i32(a,uint32(b)+4)
bj=cz+hp<<(uint(cA)%32)
goto r
cp:mT= *_i64(a,uint32(h)+8)
eM=mT
goto cq
cr:mU= *_i64(a,uint32(h)+16)
eN=mU
goto cs
G: *_u8(a,uint32(l4)+17)=uint8(cM)
goto c
F:cM=1
goto G
H:hP=int32(*_u8(a,uint32(aw)+8))
if hP==4{goto cT
}
eQ=9223372036854775807
cU: *_i64(a,uint32(l4)+8)=eQ
if au!=0{goto cV
}
cK= *_i32(a,uint32(l0)+124)
hT= *_i32(a,uint32(b)+4)
ax=4
hU=int32(*_u8(a,uint32(cK+hT<<(uint(ax)%32))+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(hU!=ax))
hV= *_i32(a,uint32(b)+4)
cL=cK+hV<<(uint(ax)%32)
cW:hW=int32(*_u8(a,uint32(cL)+8))
if hW==4{cM=0
goto G
}
goto F
cX:hN= *_i32(a,uint32(l0)+124)
hO= *_i32(a,uint32(b)+4)
aw=hN+hO<<4
goto H
cN:hz= *_i32(a,uint32(l0)+4)
au=hz&33554432
if au==0{goto cY
}
cG= *_i32(a,uint32(b)+4)
hE=int32(*_u8(a,uint32(cG)+8))
if hE!=4{c=d
goto a
}
av=cG
cZ:hF=int32(*_u8(a,uint32(av)+8))
if hF==4{goto c0
}
eO=int64(-9223372036854775807-1)
c1: *_i64(a,uint32(l4))=eO
if au==0{goto cX
}
hG= *_i32(a,uint32(b)+4)
aw=hG
goto H
cY:hA= *_i32(a,uint32(b)+4)
cE=4
cF=hA<<(uint(cE)%32)
hB= *_i32(a,uint32(l0)+124)
hC=int32(*_u8(a,uint32(cF+hB)+8))
if hC!=cE{c=d
goto a
}
hD= *_i32(a,uint32(l0)+124)
av=hD+cF
goto cZ
c0:mV= *_i64(a,uint32(av))
eO=mV
goto c1
cO:mX= *_i64(a,uint32(i)+16)
eP=mX
goto cP
cQ:hK=int32(*_u8(a,uint32(i)+24))
cJ=hK
goto cR
cT:mY= *_i64(a,uint32(aw))
eQ=mY
goto cU
cV:hQ= *_i32(a,uint32(b)+4)
hR=int32(*_u8(a,uint32(hQ)+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(hR!=4))
hS= *_i32(a,uint32(b)+4)
cL=hS
goto cW
I: *_u8(a,uint32(l4)+17)=uint8(cW)
goto c
B:cW=1
goto I
J:id=int32(*_u8(a,uint32(az)+8))
if id==4{goto c2
}
eT=int64(-9223372036854775807-1)
c3: *_i64(a,uint32(l4))=eT
if ay!=0{goto c4
}
ig= *_i32(a,uint32(l0)+124)
ih= *_i32(a,uint32(b)+4)
aA=ig+ih<<4
c5:ii=int32(*_u8(a,uint32(aA)+8))
if ii==4{goto c6
}
eU=9223372036854775807
c7: *_i64(a,uint32(l4)+8)=eU
if ay!=0{goto c8
}
ik= *_i32(a,uint32(l0)+124)
il= *_i32(a,uint32(b)+4)
cV=ik+il<<4
c9:im=int32(*_u8(a,uint32(cV)+8))
if im==4{cW=0
goto I
}
goto B
da:cU= *_i32(a,uint32(b)+4)
ia=int32(*_u8(a,uint32(cU)+8))
if ia!=4{c=d
goto a
}
ib=int32(*_u8(a,uint32(cU)+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(ib!=4))
ic= *_i32(a,uint32(b)+4)
az=ic
goto J
cj:hY= *_i32(a,uint32(l0)+4)
ay=hY&33554432
if ay!=0{goto da
}
hZ= *_i32(a,uint32(b)+4)
cO=4
cP=hZ<<(uint(cO)%32)
h0= *_i32(a,uint32(l0)+124)
h1=int32(*_u8(a,uint32(cP+h0)+8))
if h1!=cO{c=d
goto a
}
cQ= *_i32(a,uint32(l0)+124)
h2=int32(*_u8(a,uint32(cQ+cP)+8))
cR=4
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(h2!=cR))
h3= *_i32(a,uint32(b)+4)
az=cQ+h3<<(uint(cR)%32)
goto J
ck:mZ= *_i64(a,uint32(j)+8)
eR=mZ
goto cl
cm:m0= *_i64(a,uint32(j)+16)
eS=m0
goto cn
c2:m1= *_i64(a,uint32(az))
eT=m1
goto c3
c4:ie= *_i32(a,uint32(b)+4)
aA=ie
goto c5
c6:m2= *_i64(a,uint32(aA))
eU=m2
goto c7
c8:ij= *_i32(a,uint32(b)+4)
cV=ij
goto c9
ca:io= *_i32(a,uint32(e)+20)
if io!=l2{c=d
goto a
}
goto cb
K:iG=int32(*_u8(a,uint32(aE)+8))
if iG==4{goto db
}
bz=9223372036854775807
dc: *_i64(a,uint32(l4)+8)=bz
if aB!=0{goto dd
}
c4= *_i32(a,uint32(l0)+124)
iK= *_i32(a,uint32(b)+4)
aF=4
iL=int32(*_u8(a,uint32(c4+iK<<(uint(aF)%32))+8))
c5=base.B2i32(iL!=aF)
*_u8(a,uint32(l4)+16)=uint8(c5)
iM= *_i32(a,uint32(b)+4)
c6=c5
c7=c4+iM<<(uint(aF)%32)
de:iN=int32(*_u8(a,uint32(c7)+8))
aG=l4+8
aH=base.B2i32(iN!=4)
aI=c6
S=bz
T=bx
goto A
df:iE= *_i32(a,uint32(l0)+124)
iF= *_i32(a,uint32(b)+4)
aE=iE+iF<<4
goto K
cc:iq= *_i32(a,uint32(l0)+4)
aB=iq&33554432
if aB==0{goto dg
}
cZ= *_i32(a,uint32(b)+4)
iv=int32(*_u8(a,uint32(cZ)+8))
if iv!=4{c=d
goto a
}
aC=cZ
dh:iw=int32(*_u8(a,uint32(aC)+8))
if iw==4{goto di
}
bx=int64(-9223372036854775807-1)
dj: *_i64(a,uint32(l4))=bx
if aB==0{goto df
}
ix= *_i32(a,uint32(b)+4)
aE=ix
goto K
dg:ir= *_i32(a,uint32(b)+4)
cX=4
cY=ir<<(uint(cX)%32)
is= *_i32(a,uint32(l0)+124)
it=int32(*_u8(a,uint32(cY+is)+8))
if it!=cX{c=d
goto a
}
iu= *_i32(a,uint32(l0)+124)
aC=iu+cY
goto dh
di:m3= *_i64(a,uint32(aC))
bx=m3
goto dj
cd:m4= *_i64(a,uint32(k)+16)
R=m4
goto ce
cf:iB=int32(*_u8(a,uint32(k)+24))
J=iB
goto cg
db:m5= *_i64(a,uint32(aE))
bz=m5
goto dc
dd:iH= *_i32(a,uint32(b)+4)
iI=int32(*_u8(a,uint32(iH)+8))
c3=base.B2i32(iI!=4)
*_u8(a,uint32(l4)+16)=uint8(c3)
iJ= *_i32(a,uint32(b)+4)
c6=c3
c7=iJ
goto de
ch: *_i64(a,uint32(aG))=S+1
goto ci
b1:iQ= *_i32(a,uint32(e)+20)
if iQ!=l2{c=d
goto a
}
goto b2
L:i8=int32(*_u8(a,uint32(aL)+8))
if i8==4{goto dk
}
bC=9223372036854775807
dl: *_i64(a,uint32(l4)+8)=bC
if aJ!=0{goto dm
}
dh= *_i32(a,uint32(l0)+124)
jc= *_i32(a,uint32(b)+4)
aM=4
jd=int32(*_u8(a,uint32(dh+jc<<(uint(aM)%32))+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(jd!=aM))
je= *_i32(a,uint32(b)+4)
di=dh+je<<(uint(aM)%32)
dn:jf=int32(*_u8(a,uint32(di)+8))
aN=l4+8
K=base.B2i32(jf!=4)
V=bC
W=bA
goto z
do:i6= *_i32(a,uint32(l0)+124)
i7= *_i32(a,uint32(b)+4)
aL=i6+i7<<4
goto L
b3:iS= *_i32(a,uint32(l0)+4)
aJ=iS&33554432
if aJ==0{goto dp
}
db= *_i32(a,uint32(b)+4)
iX=int32(*_u8(a,uint32(db)+8))
if iX!=4{c=d
goto a
}
aK=db
dq:iY=int32(*_u8(a,uint32(aK)+8))
if iY==4{goto dr
}
bA=int64(-9223372036854775807-1)
ds: *_i64(a,uint32(l4))=bA
if aJ==0{goto do
}
iZ= *_i32(a,uint32(b)+4)
aL=iZ
goto L
dp:iT= *_i32(a,uint32(b)+4)
c9=4
da=iT<<(uint(c9)%32)
iU= *_i32(a,uint32(l0)+124)
iV=int32(*_u8(a,uint32(da+iU)+8))
if iV!=c9{c=d
goto a
}
iW= *_i32(a,uint32(l0)+124)
aK=iW+da
goto dq
dr:m6= *_i64(a,uint32(aK))
bA=m6
goto ds
b4:m7= *_i64(a,uint32(l)+16)
U=m7
goto b5
b6:i3=int32(*_u8(a,uint32(l)+24))
dg=i3
goto b7
dk:m8= *_i64(a,uint32(aL))
bC=m8
goto dl
dm:i9= *_i32(a,uint32(b)+4)
ja=int32(*_u8(a,uint32(i9)+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(ja!=4))
jb= *_i32(a,uint32(b)+4)
di=jb
goto dn
b8: *_i64(a,uint32(l4))=W-1
goto b9
bS:ji= *_i32(a,uint32(e)+20)
if ji!=l2{c=d
goto a
}
goto bT
M:jA=int32(*_u8(a,uint32(aR)+8))
if jA==4{goto dt
}
bF=9223372036854775807
du: *_i64(a,uint32(l4)+8)=bF
if aO!=0{goto dv
}
dr= *_i32(a,uint32(l0)+124)
jE= *_i32(a,uint32(b)+4)
aS=4
jF=int32(*_u8(a,uint32(dr+jE<<(uint(aS)%32))+8))
ds=base.B2i32(jF!=aS)
*_u8(a,uint32(l4)+16)=uint8(ds)
jG= *_i32(a,uint32(b)+4)
dt=ds
du=dr+jG<<(uint(aS)%32)
dw:jH=int32(*_u8(a,uint32(du)+8))
aT=dt
aU=base.B2i32(jH!=4)
aV=l4+8
Y=bF
Z=bD
goto y
dx:jy= *_i32(a,uint32(l0)+124)
jz= *_i32(a,uint32(b)+4)
aR=jy+jz<<4
goto M
bU:jk= *_i32(a,uint32(l0)+4)
aO=jk&33554432
if aO==0{goto dy
}
dm= *_i32(a,uint32(b)+4)
jp=int32(*_u8(a,uint32(dm)+8))
if jp!=4{c=d
goto a
}
aP=dm
dz:jq=int32(*_u8(a,uint32(aP)+8))
if jq==4{goto dA
}
bD=int64(-9223372036854775807-1)
dB: *_i64(a,uint32(l4))=bD
if aO==0{goto dx
}
jr= *_i32(a,uint32(b)+4)
aR=jr
goto M
dy:jl= *_i32(a,uint32(b)+4)
dk=4
dl=jl<<(uint(dk)%32)
jm= *_i32(a,uint32(l0)+124)
jn=int32(*_u8(a,uint32(dl+jm)+8))
if jn!=dk{c=d
goto a
}
jo= *_i32(a,uint32(l0)+124)
aP=jo+dl
goto dz
dA:m9= *_i64(a,uint32(aP))
bD=m9
goto dB
bV:na= *_i64(a,uint32(n)+16)
X=na
goto bW
bX:jv=int32(*_u8(a,uint32(n)+24))
L=jv
goto bY
dt:nb= *_i64(a,uint32(aR))
bF=nb
goto du
dv:jB= *_i32(a,uint32(b)+4)
jC=int32(*_u8(a,uint32(jB)+8))
dq=base.B2i32(jC!=4)
*_u8(a,uint32(l4)+16)=uint8(dq)
jD= *_i32(a,uint32(b)+4)
dt=dq
du=jD
goto dw
bZ: *_i64(a,uint32(aV))=Y+1
goto b0
bJ:jL= *_i32(a,uint32(e)+20)
if jL!=l2{c=d
goto a
}
goto bK
N:j3=int32(*_u8(a,uint32(aY)+8))
if j3==4{goto dC
}
bI=9223372036854775807
dD: *_i64(a,uint32(l4)+8)=bI
if aW!=0{goto dE
}
dE= *_i32(a,uint32(l0)+124)
j7= *_i32(a,uint32(b)+4)
aZ=4
j8=int32(*_u8(a,uint32(dE+j7<<(uint(aZ)%32))+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(j8!=aZ))
j9= *_i32(a,uint32(b)+4)
dF=dE+j9<<(uint(aZ)%32)
dF:ka=int32(*_u8(a,uint32(dF)+8))
a0=l4+8
N=base.B2i32(ka!=4)
ab=bI
ac=bG
goto x
dG:j1= *_i32(a,uint32(l0)+124)
j2= *_i32(a,uint32(b)+4)
aY=j1+j2<<4
goto N
bL:jN= *_i32(a,uint32(l0)+4)
aW=jN&33554432
if aW==0{goto dH
}
dy= *_i32(a,uint32(b)+4)
jS=int32(*_u8(a,uint32(dy)+8))
if jS!=4{c=d
goto a
}
aX=dy
dI:jT=int32(*_u8(a,uint32(aX)+8))
if jT==4{goto dJ
}
bG=int64(-9223372036854775807-1)
dK: *_i64(a,uint32(l4))=bG
if aW==0{goto dG
}
jU= *_i32(a,uint32(b)+4)
aY=jU
goto N
dH:jO= *_i32(a,uint32(b)+4)
dw=4
dx=jO<<(uint(dw)%32)
jP= *_i32(a,uint32(l0)+124)
jQ=int32(*_u8(a,uint32(dx+jP)+8))
if jQ!=dw{c=d
goto a
}
jR= *_i32(a,uint32(l0)+124)
aX=jR+dx
goto dI
dJ:nc= *_i64(a,uint32(aX))
bG=nc
goto dK
bM:nd= *_i64(a,uint32(o)+16)
aa=nd
goto bN
bO:jY=int32(*_u8(a,uint32(o)+24))
dD=jY
goto bP
dC:ne= *_i64(a,uint32(aY))
bI=ne
goto dD
dE:j4= *_i32(a,uint32(b)+4)
j5=int32(*_u8(a,uint32(j4)+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(j5!=4))
j6= *_i32(a,uint32(b)+4)
dF=j6
goto dF
bQ: *_i64(a,uint32(l4))=ac-1
goto bR
O: *_u8(a,uint32(l4)+17)=uint8(dO)
goto c
w:dO=1
goto O
P:kv=int32(*_u8(a,uint32(a4)+8))
if kv==4{goto dL
}
eX=9223372036854775807
dM: *_i64(a,uint32(l4)+8)=eX
if a2!=0{goto dN
}
dM= *_i32(a,uint32(l0)+124)
kz= *_i32(a,uint32(b)+4)
a5=4
kA=int32(*_u8(a,uint32(dM+kz<<(uint(a5)%32))+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(kA!=a5))
kB= *_i32(a,uint32(b)+4)
dN=dM+kB<<(uint(a5)%32)
dO:kC=int32(*_u8(a,uint32(dN)+8))
if kC==4{dO=0
goto O
}
goto w
dP:kt= *_i32(a,uint32(l0)+124)
ku= *_i32(a,uint32(b)+4)
a4=kt+ku<<4
goto P
bE:kf= *_i32(a,uint32(l0)+4)
a2=kf&33554432
if a2==0{goto dQ
}
dI= *_i32(a,uint32(b)+4)
kk=int32(*_u8(a,uint32(dI)+8))
if kk!=4{c=d
goto a
}
a3=dI
dR:kl=int32(*_u8(a,uint32(a3)+8))
if kl==4{goto dS
}
eV=int64(-9223372036854775807-1)
dT: *_i64(a,uint32(l4))=eV
if a2==0{goto dP
}
km= *_i32(a,uint32(b)+4)
a4=km
goto P
dQ:kg= *_i32(a,uint32(b)+4)
dG=4
dH=kg<<(uint(dG)%32)
kh= *_i32(a,uint32(l0)+124)
ki=int32(*_u8(a,uint32(dH+kh)+8))
if ki!=dG{c=d
goto a
}
kj= *_i32(a,uint32(l0)+124)
a3=kj+dH
goto dR
dS:nf= *_i64(a,uint32(a3))
eV=nf
goto dT
bF:nh= *_i64(a,uint32(p)+16)
eW=nh
goto bG
bH:kq=int32(*_u8(a,uint32(p)+24))
dL=kq
goto bI
dL:ni= *_i64(a,uint32(a4))
eX=ni
goto dM
dN:kw= *_i32(a,uint32(b)+4)
kx=int32(*_u8(a,uint32(kw)+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(kx!=4))
ky= *_i32(a,uint32(b)+4)
dN=ky
goto dO
Q: *_u8(a,uint32(l4)+17)=uint8(dX)
goto c
v:dX=1
goto Q
R:kX=int32(*_u8(a,uint32(a8)+8))
if kX==4{goto dU
}
e0=9223372036854775807
dV: *_i64(a,uint32(l4)+8)=e0
if a6!=0{goto dW
}
dV= *_i32(a,uint32(l0)+124)
k1= *_i32(a,uint32(b)+8)
a9=4
k2=int32(*_u8(a,uint32(dV+k1<<(uint(a9)%32))+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(k2!=a9))
k3= *_i32(a,uint32(b)+8)
dW=dV+k3<<(uint(a9)%32)
dX:k4=int32(*_u8(a,uint32(dW)+8))
if k4==4{dX=0
goto Q
}
goto v
dY:kV= *_i32(a,uint32(l0)+124)
kW= *_i32(a,uint32(b)+8)
a8=kV+kW<<4
goto R
bz:kH= *_i32(a,uint32(l0)+4)
a6=kH&33554432
if a6==0{goto dZ
}
dR= *_i32(a,uint32(b)+8)
kM=int32(*_u8(a,uint32(dR)+8))
if kM!=4{c=d
goto a
}
a7=dR
d0:kN=int32(*_u8(a,uint32(a7)+8))
if kN==4{goto d1
}
eY=int64(-9223372036854775807-1)
d2: *_i64(a,uint32(l4))=eY
if a6==0{goto dY
}
kO= *_i32(a,uint32(b)+8)
a8=kO
goto R
dZ:kI= *_i32(a,uint32(b)+8)
dP=4
dQ=kI<<(uint(dP)%32)
kJ= *_i32(a,uint32(l0)+124)
kK=int32(*_u8(a,uint32(dQ+kJ)+8))
if kK!=dP{c=d
goto a
}
kL= *_i32(a,uint32(l0)+124)
a7=kL+dQ
goto d0
d1:nj= *_i64(a,uint32(a7))
eY=nj
goto d2
bA:nl= *_i64(a,uint32(q)+16)
eZ=nl
goto bB
bC:kS=int32(*_u8(a,uint32(q)+24))
dU=kS
goto bD
dU:nm= *_i64(a,uint32(a8))
e0=nm
goto dV
dW:kY= *_i32(a,uint32(b)+8)
kZ=int32(*_u8(a,uint32(kY)+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(kZ!=4))
k0= *_i32(a,uint32(b)+8)
dW=k0
goto dX
S: *_u8(a,uint32(l4)+17)=uint8(d7)
goto c
t:d7=1
goto S
T:ln=int32(*_u8(a,uint32(bc)+8))
if ln==4{goto d3
}
e3=9223372036854775807
d4: *_i64(a,uint32(l4)+8)=e3
if ba!=0{goto d5
}
d5= *_i32(a,uint32(l0)+124)
lr= *_i32(a,uint32(b)+32)
bd=4
ls=int32(*_u8(a,uint32(d5+lr<<(uint(bd)%32))+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(ls!=bd))
lt= *_i32(a,uint32(b)+32)
d6=d5+lt<<(uint(bd)%32)
d6:lu=int32(*_u8(a,uint32(d6)+8))
if lu==4{d7=0
goto S
}
goto t
d7:ll= *_i32(a,uint32(l0)+124)
lm= *_i32(a,uint32(b)+32)
bc=ll+lm<<4
goto T
bu:k7= *_i32(a,uint32(l0)+4)
ba=k7&33554432
if ba==0{goto d8
}
d1= *_i32(a,uint32(b)+32)
lc=int32(*_u8(a,uint32(d1)+8))
if lc!=4{goto c
}
bb=d1
d9:ld=int32(*_u8(a,uint32(bb)+8))
if ld==4{goto ea
}
e1=int64(-9223372036854775807-1)
eb: *_i64(a,uint32(l4))=e1
if ba==0{goto d7
}
le= *_i32(a,uint32(b)+32)
bc=le
goto T
d8:k8= *_i32(a,uint32(b)+32)
dZ=4
d0=k8<<(uint(dZ)%32)
k9= *_i32(a,uint32(l0)+124)
la=int32(*_u8(a,uint32(d0+k9)+8))
if la!=dZ{goto c
}
lb= *_i32(a,uint32(l0)+124)
bb=lb+d0
goto d9
ea:nn= *_i64(a,uint32(bb))
e1=nn
goto eb
bv:np= *_i64(a,uint32(r)+16)
e2=np
goto bw
bx:li=int32(*_u8(a,uint32(r)+24))
d4=li
goto by
d3:nq= *_i64(a,uint32(bc))
e3=nq
goto d4
d5:lo= *_i32(a,uint32(b)+32)
lp=int32(*_u8(a,uint32(lo)+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(lp!=4))
lq= *_i32(a,uint32(b)+32)
d6=lq
goto d6
bs:lw= *_i32(a,uint32(e)+20)
if lw!=l2{c=d
goto a
}
goto bt
U: *_u8(a,uint32(l4)+17)=uint8(ei)
goto c
s:ei=1
goto U
V:lQ=int32(*_u8(a,uint32(bg)+8))
if lQ==4{goto ec
}
e6=9223372036854775807
ed: *_i64(a,uint32(l4)+8)=e6
if be!=0{goto ee
}
eg= *_i32(a,uint32(l0)+124)
lU= *_i32(a,uint32(b)+4)
bh=4
lV=int32(*_u8(a,uint32(eg+lU<<(uint(bh)%32))+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(lV!=bh))
lW= *_i32(a,uint32(b)+4)
eh=eg+lW<<(uint(bh)%32)
ef:lX=int32(*_u8(a,uint32(eh)+8))
if lX==4{ei=0
goto U
}
goto s
eg:lO= *_i32(a,uint32(l0)+124)
lP= *_i32(a,uint32(b)+4)
bg=lO+lP<<4
goto V
bn:lA= *_i32(a,uint32(l0)+4)
be=lA&33554432
if be==0{goto eh
}
ec= *_i32(a,uint32(b)+4)
lF=int32(*_u8(a,uint32(ec)+8))
if lF!=4{c=d
goto a
}
bf=ec
ei:lG=int32(*_u8(a,uint32(bf)+8))
if lG==4{goto ej
}
e4=int64(-9223372036854775807-1)
ek: *_i64(a,uint32(l4))=e4
if be==0{goto eg
}
lH= *_i32(a,uint32(b)+4)
bg=lH
goto V
eh:lB= *_i32(a,uint32(b)+4)
ea=4
eb=lB<<(uint(ea)%32)
lC= *_i32(a,uint32(l0)+124)
lD=int32(*_u8(a,uint32(eb+lC)+8))
if lD!=ea{c=d
goto a
}
lE= *_i32(a,uint32(l0)+124)
bf=lE+eb
goto ei
ej:nr= *_i64(a,uint32(bf))
e4=nr
goto ek
bo:nt= *_i64(a,uint32(s)+16)
e5=nt
goto bp
bq:lL=int32(*_u8(a,uint32(s)+24))
ef=lL
goto br
ec:nu= *_i64(a,uint32(bg))
e6=nu
goto ed
ee:lR= *_i32(a,uint32(b)+4)
lS=int32(*_u8(a,uint32(lR)+8))
*_u8(a,uint32(l4)+16)=uint8(base.B2i32(lS!=4))
lT= *_i32(a,uint32(b)+4)
eh=lT
goto ef
be:ny= *_i64(a,uint32(bj))
e7=ny
goto bf
bg:mh= *_i32(a,uint32(b)+4)
bk=mh
goto bh
bi:nz= *_i64(a,uint32(bk))
e8=nz
goto bj
bk:ml= *_i32(a,uint32(b)+4)
ep=ml
goto bl
a9:nA= *_i64(a,uint32(bl))
e9=nA
goto ba
bb:mq= *_i32(a,uint32(b)+4)
bm=mq
goto bc
bd: *_i64(a,uint32(l4)+8)=9223372036854775807
goto c
a5:nC= *_i64(a,uint32(bn))
bJ=nC
goto a6
a7:mv= *_i32(a,uint32(l0)+124)
bp=mv+bo<<4
goto a8
}
func Fn13211(m*base.Module)int32{a:=m.M
var f1,k1,k2,k3,U,f2,dx,k4,bT,k5,f3,bU,k6,f4,aQ,al int32
var k7,k8,k9,f5,la,f6,dy,f7,lb,dz,lc,ld,f8,f9,le,bV int32
var dA,dB,lf,ga,dC,lg,dD,gb,lh,dE,li,lj,gc,lk,ll,gd int32
var lm,ln,lo,lp,ge,lq,gf,gg,lr,gh,ls,bW,bX,b,V,W int32
var X,lt,lu,bY,lv,gi,dF,lw,lx,s,bZ,gj,gk,gl,gm,gn int32
var dG,dH,gp,gq,gr,aR,ly,dI,b0,dJ,gs,dK,gt,gu,lz,dL int32
var dM,gv,gw,gx,gy,dN,b1,dO,gz,lA,Y,h,i,lB,D,b2 int32
var gA,lC,gB,lD,dP,aS,gC,aT,b3,lE,gD,aU,lF,gE,lG,lH int32
var dQ,dR,b4,b5,gF,E,F,lI,gG,lJ,gH,lK,dS,gI,aV,aW int32
var b6,lL,gJ,aX,lM,gK,lN,lO,dT,dU,b7,b8,gL,Z,lP,dV int32
var b9,lQ,gM,ca,aY,gN,aZ,lR,a0,lS,gO,lT,lU,dW,dX,cb int32
var cc,gP,am,aa,ab,dY,lV,lW,cd,an,ce,ao,cf,dZ,cg,lX int32
var ap,lY,gQ,gR,ch,a1,a2,lZ,a3,l0,gS,l1,l2,d0,d1,ci int32
var cj,gT,gU,gV,gW,l3,a4,l4,gX,gY,gZ,a5,d2,ck,l5,l6 int32
var d3,l7,aq,l8,g0,a6,a7,g1,a8,l9,ma,d4,mb,a9,mc,g2 int32
var md,me,d5,d6,cl,cm,g3,g4,g5,g6,o,l,d7,g7,g8,g9 int32
var ha,hb,hc,hd,he,ar,d8,hf,cn,hg,d9,hh,mf,mg,mh,ba int32
var hi,hj,ea,hk,co,eb,hl,ec,hm,mi,mj,mk,ml,cp,bb,hn int32
var cq,ed,ho,cr,hp,ee,hq,mm,mn,hr,mo,mp,hs,ht,mq,ac int32
var as,bc,at,bd,au,be,hu,hv,hw,hx,ef,eg,hy,hz,hA,bf int32
var mr,eh,cs,ei,hB,ej,hC,hD,ms,ek,el,mt,ct,hE,hF,em int32
var hG,c,en,eo,ep,mu,mv,cu,eq,mw,hH,hI,cv,hJ,hK,hL int32
var ad,g,G,H,cw,ae,er,af,mx,my,cx,mz,mA,mB,mC,mD int32
var es,I,mE,hM,mF,et,hN,av,aw,cy,mG,hO,bg,mH,hP,mI int32
var mJ,eu,ev,bh,bi,hQ,J,K,mK,hR,mL,hS,mM,ew,hT,ax int32
var ay,cz,mN,hU,bj,mO,hV,mP,mQ,ex,ey,bk,bl,hW,L,mR int32
var ez,cA,mS,eA,mT,cB,bm,hX,bn,mU,bo,mV,hY,mW,mX,eB int32
var eC,cC,cD,hZ,h0,mY,ag,N,O,P,Q,eD,mZ,m0,h1,bp int32
var eE,cE,m1,m2,eF,m3,az,m4,h2,bq,br,h3,bs,m5,m6,eG int32
var m7,bt,m8,h4,m9,na,eH,eI,cF,cG,h5,h6,h7,h8,nb,nc int32
var bu,nd,h9,ia,cH,aA,cI,aB,aC,aD,cJ,eJ,cK,ne,aE,nf int32
var ib,ic,cL,bv,bw,ng,bx,nh,id,ni,nj,eK,eL,cM,cN,ie int32
var ig,ih,ii,t,p,u,v,eM,ij,ik,il,im,in,aF,by,bz int32
var bA,bB,nk,bC,eN,io,nl,ah,nm,ip,cO,iq,eO,bD,ir,nn int32
var no,np,nq,nr,is,it,eP,eQ,iu,iv,iw,eR,w,j,k,R int32
var aG,cP,ix,eS,cQ,ns,cR,bE,eT,aH,eU,nt,iy,eV,nu,eW int32
var iz,nv,eX,nw,nx,iA,ny,nz,iB,nA,nB,nC,nD,iC,nE,iD int32
var ai,q,eY,nF,iE,nG,eZ,iF,cS,cT,iG,nH,nI,nJ,nK,e0 int32
var e1,e2,e3,iH,bF,bG,nL,nM,x,nN,iI,e4,cU,cV,iJ,cW int32
var nO,nP,nQ,nR,e5,e6,e7,e8,iK,bH,bI,cX,e9,nS,iL,fa int32
var nT,fb,iM,nU,fc,nV,nW,iN,nX,nY,iO,nZ,n0,n1,n2,iP int32
var n3,iQ,S,y,z,fd,n4,n5,iR,fe,bJ,cY,n6,n7,ff,n8 int32
var iS,iT,bK,cZ,iU,c0,n9,oa,fg,ob,oc,od,oe,fh,fi,fj int32
var fk,iV,iW,iX,iY,fl,bL,fm,bM,fn,c1,c2,of,iZ,i0,c3 int32
var i1,c4,c5,og,oh,oi,oj,fo,fp,fq,fr,i2,i3,i4,i5,A int32
var r,B,fs,i6,i7,i8,i9,ja,ft,jb,d,fu,jc,jd,je,ok int32
var c6,ol,jf,om,on,fv,jg,c7,jh,ji,jj,C,jk,oo,op,oq int32
var or,os,ot,fw,jl,ou,aI,bN,ov,ow,ox,oy,n,oz,jm,fx int32
var oA,oB,oC,jn,oD,oE,oF,oG,jo,fy,oH,oI,jp,fz,oJ,c8 int32
var aJ,oK,oL,jq,oM,jr,js,oN,oO,oP,fA,oQ,oR,jt,c9,oS int32
var oT,fB,oU,oV,ju,fC,oW,fD,da,jv,oX,jw,oY,oZ,db,o0 int32
var jx,o1,jy,o2,o3,o4,o5,dc,o6,jz,jA,o7,o8,e,bO,dd int32
var aK,fE,aL,jB,fF,jC,o9,pa,de,pb,jD,fG,jE,pc,jF,jG int32
var f,jH,pd,jI,jJ,pe,jK,pf,jL,pg,ph,pi,pj,pk,fH,pl int32
var pm,pn,jM,po,jN,jO,pp,jP,df,fI,jQ,jR,pq,pr,jS,ps int32
var pt,jT,pu,pv,fJ,jU,pw,dg,px,jV,py,pz,pA,pB,dh,jW int32
var bP,di,jX,jY,jZ,j0,fK,fL,j1,j2,j3,bQ,pC,fM,dj,fN int32
var j4,fO,j5,j6,pD,fP,fQ,pE,bR,dk,dl,dm,dn,fR,do,fS int32
var dp,fT,j7,fU,j8,j9,fV,ka,pF,pG,aj,kb,pH,pI,pJ,kc int32
var bS,aM,pK,pL,pM,kd,ke,kf,fW,kg,aN,pN,fX,pO,pP,kh int32
var ki,pQ,dq,kj,pR,kk,pS,kl,km,pT,pU,ak,kn,ko,pV,kp int32
var fY,pW,dr,pX,kq,pY,ds,pZ,kr,ks int32
var kt,ku,kv,kw,p0,p1,p2,T,kx,ky,kz,kA,p3,aO,dt,fZ int64
var kB,kC,kD,kE,p4,p5,p6,du,kF,kG,kH,kI,p7,p8,p9,qa int64
var f0,kJ,kK,kL,qb,aP,kM,kN,kO,kP,qc,qd,qe,kQ,kR,kS int64
var kT,qf,qg,qh,qi,dv,dw,kU,kV,kW,kX,kY,kZ,qj,qk,ql int64
var qm,k0,qn,qo,qp int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=li,lk,lm,lo,lw,mm,mo,nw,ny,nA,nC,nV,nX,nZ,n1,oK
_,_,_,_,_,_,_,_=o1,pl,pq,ps,py,pA,pY,pZ
f1=0
k1=m.G0
k2=m.G4
if k1-k2<65536{goto ai
}
k3=m.G0
U=k3-4128
m.G0=U
kt=0
*_i64(a,uint32(U)+16)=kt
*_i64(a,uint32(U)+8)=kt
f2=8
dx=U+f2
k4=m.G0
bT=k4-16
m.G0=bT
k5= *(*int32)(unsafe.Add(a,_consts[17]))
f3=Fn37745(m,k5,1,bT+f2)
a=m.M
if f3!=0{goto aj
}
*_i32(a,uint32(dx)+12)=0
ku= *_i64(a,uint32(bT)+8)
kv=1000000000
kw=base.I64_div_u_s(ku,kv)
*_i64(a,uint32(dx))=kw
p0=ku-kw*kv
*_u32(a,uint32(dx)+8)=uint32(p0)
ak:m.G0=bT+16
p1= *_i64(a,uint32(U)+8)
p2=int64(*_i32(a,uint32(U)+16))
bU= *(*int32)(unsafe.Add(a,_consts[18]))
if bU==0{bW=bU
goto r
}
k6=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
if k6&1!=0{bW=bU
goto r
}
f4= *(*int32)(unsafe.Add(a,_consts[20]))
if f4==0{bW=bU
goto r
}
aQ=f4
al:al= *_i32(a,uint32(aQ)+12)
if al==0{goto l
}
k7=int32(*_u8(a,uint32(al)))
if k7==1{goto l
}
k8= *_i32(a,uint32(aQ))
k9= *_i32(a,uint32(al)+68)
f5=base.I32_div_s(k8-k9,int32(28))
la= *_i32(a,uint32(al)+88)
if la==0{goto l
}
f6=0
dy=f6
f7=f6
am:lb= *_i32(a,uint32(al)+96)
dz=lb+dy
lc= *_i32(a,uint32(dz+4))
if uint32(f5)<uint32(lc){goto l
}
ld= *_i32(a,uint32(dz+8))
if uint32(ld)<=uint32(f5){goto f
}
f8= *_i32(a,uint32(dz))
if f8&6!=0{goto f
}
f9=aQ+f8&-8
le=int32(*_u8(a,uint32(f9)+9))
if le&2==0{goto f
}
bV= *_i32(a,uint32(f9))
dA= *_i32(a,uint32(bV)+4)
if uint32(dA)<1024{goto f
}
*_i32(a,uint32(bV)+4)=dA&1023
dB=int32(uint32(dA)>>10)&1048575
lf= *(*int32)(unsafe.Add(a,_consts[21]))
if 524288<=uint32(lf){goto an
}
lm=28093216
ln= *(*int32)(unsafe.Add(a,_consts[22]))
*(*int32)(unsafe.Add(a,_consts[22]))=dB
lo=28093232
lp= *(*int32)(unsafe.Add(a,_consts[18]))
ge=1
*(*int32)(unsafe.Add(a,_consts[18]))=lp-ge
lq= *(*int32)(unsafe.Add(a,_consts[23]))
gf=2
*_i32(a,uint32(lq+dB<<(uint(gf)%32)))=ln<<(uint(gf)%32)|ge
f:gg=f7+1
lr= *_i32(a,uint32(al)+88)
if uint32(gg)<uint32(lr){dy=dy+12
f7=gg
goto am
}
l:gh= *_i32(a,uint32(aQ)+32)
if gh!=0{aQ=gh
goto al
}
ls= *(*int32)(unsafe.Add(a,_consts[18]))
bW=ls
r:bX=bW
b=U
V=f1
W=f1
T=p1*-1000000000-p2
X=1
ao:if bX!=0{goto ap
}
jA=0
o7= *(*int32)(unsafe.Add(a,_consts[21]))
if o7!=1{bR=jA
dk=b
dl=V
dm=W
dv=T
dn=X
goto m
}
fR=jA
do=b
fS=V
dp=W
dw=T
fT=X
B:j7=1
if fS&fT&j7!=0{bX=fR
b=do
V=j7
W=dp
T=dw
X=0
goto ao
}
aj=do
kb=dp
kV=dw
aq:pH= *(*int32)(unsafe.Add(a,_consts[24]))
Fn11415(m,pH)
a=m.M
pI=m.ExcPending
if pI!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[24]))=0
*(*int64)(unsafe.Add(a,_consts[25]))=0
pJ=1
*(*uint8)(unsafe.Add(a,_consts[19]))=uint8(pJ)
kc= *(*int32)(unsafe.Add(a,_consts[20]))
if kc!=0{goto ar
}
as:pV=0
*(*uint8)(unsafe.Add(a,_consts[19]))=uint8(pV)
kW=0
*_i64(a,uint32(aj)+16)=kW
*_i64(a,uint32(aj)+8)=kW
kp=8
fY=aj+kp
pW=m.G0
dr=pW-16
m.G0=dr
pX= *(*int32)(unsafe.Add(a,_consts[17]))
kq=Fn37745(m,pX,1,dr+kp)
a=m.M
if kq!=0{goto at
}
*_i32(a,uint32(fY)+12)=0
kX= *_i64(a,uint32(dr)+8)
kY=1000000000
kZ=base.I64_div_u_s(kX,kY)
*_i64(a,uint32(fY))=kZ
qj=kX-kZ*kY
*_u32(a,uint32(fY)+8)=uint32(qj)
au:m.G0=dr+16
pY=28093256
qk= *(*int64)(unsafe.Add(a,_consts[26]))
ql=int64(*_i32(a,uint32(aj)+16))
qm= *_i64(a,uint32(aj)+8)
*(*int64)(unsafe.Add(a,_consts[26]))=qk+(ql+(qm*1000000000+kV))
kr=aj
ks=kb
av:m.G0=kr+4128
return ks
ai:base.Wasm_trap_unreachable()
for{}
aj: *(*int32)(unsafe.Add(a,_consts[27]))=f3
goto ak
an:ga= *(*int32)(unsafe.Add(a,_consts[23]))
dC=ga+dB<<2
lg= *_i32(a,uint32(dC))
if lg&-4!=bV{goto aw
}
dE=dC
ax:li=28093216
lj= *(*int32)(unsafe.Add(a,_consts[22]))
gc=2
*(*int32)(unsafe.Add(a,_consts[22]))=(dE-ga)>>(uint(gc)%32)
lk=28093232
ll= *(*int32)(unsafe.Add(a,_consts[18]))
gd=1
*(*int32)(unsafe.Add(a,_consts[18]))=ll-gd
*_i32(a,uint32(dE))=lj<<(uint(gc)%32)|gd
goto f
aw:dD=dC
ay:gb=dD+2097152
lh= *_i32(a,uint32(dD)+uint32(_consts[28]))
if bV!=lh&-4{dD=gb
goto ay
}
dE=gb
goto ax
C:pZ=28093256
qn= *(*int64)(unsafe.Add(a,_consts[26]))
qo=int64(*_i32(a,uint32(ds)+uint32(_consts[29])))
qp= *_i64(a,uint32(ds)+uint32(_consts[30]))
*(*int64)(unsafe.Add(a,_consts[26]))=qn+(qo+(qp*1000000000+k0))
kr=ds
ks=0
goto av
az:j9= *_i32(a,uint32(fU)+12)
if j9!=0{goto aA
}
aB:pG=0
*(*uint8)(unsafe.Add(a,_consts[19]))=uint8(pG)
aj=fU
kb=j8
kV=kU
goto aq
D:goto az
m: *(*int32)(unsafe.Add(a,_consts[21]))=bR+1
*(*int32)(unsafe.Add(a,_consts[22]))=0
fR=bR
do=dk
fS=dl
dp=dm
dw=dv
fT=dn
goto B
s:jB= *_i32(a,uint32(e)+12)
if jB!=0{goto aC
}
aD:kM=0
*_i64(a,uint32(e)+uint32(_consts[29]))=kM
*_i64(a,uint32(e)+uint32(_consts[30]))=kM
pa=m.G0
de=pa-16
m.G0=de
pb= *(*int32)(unsafe.Add(a,_consts[17]))
jD=Fn37745(m,pb,1,de+8)
a=m.M
if jD!=0{goto aE
}
*_i32(a,uint32(e)+uint32(_consts[31]))=0
kN= *_i64(a,uint32(de)+8)
kO=1000000000
kP=base.I64_div_u_s(kN,kO)
*_i64(a,uint32(e)+uint32(_consts[30]))=kP
qc=kN-kP*kO
*_u32(a,uint32(e)+uint32(_consts[29]))=uint32(qc)
aF:m.G0=de+16
qd=int64(*_i32(a,uint32(e)+uint32(_consts[29])))
qe= *_i64(a,uint32(e)+uint32(_consts[30]))
if bO!=1{goto aG
}
aH:kQ=0
*_i64(a,uint32(e)+uint32(_consts[29]))=kQ
*_i64(a,uint32(e)+uint32(_consts[30]))=kQ
pw=m.G0
dg=pw-16
m.G0=dg
px= *(*int32)(unsafe.Add(a,_consts[17]))
jV=Fn37745(m,px,1,dg+8)
a=m.M
if jV!=0{goto aI
}
*_i32(a,uint32(e)+uint32(_consts[31]))=0
kR= *_i64(a,uint32(dg)+8)
kS=1000000000
kT=base.I64_div_u_s(kR,kS)
*_i64(a,uint32(e)+uint32(_consts[30]))=kT
qf=kR-kT*kS
*_u32(a,uint32(e)+uint32(_consts[29]))=uint32(qf)
aJ:m.G0=dg+16
py=28093240
pz= *(*int32)(unsafe.Add(a,_consts[32]))
*(*int32)(unsafe.Add(a,_consts[32]))=pz+dd
pA=28093272
qg= *(*int64)(unsafe.Add(a,_consts[33]))
qh=int64(*_i32(a,uint32(e)+uint32(_consts[29])))
qi= *_i64(a,uint32(e)+uint32(_consts[30]))
*(*int64)(unsafe.Add(a,_consts[33]))=qg+(qh-qd+(qi-qe)*1000000000)
pB=0
*(*uint8)(unsafe.Add(a,_consts[19]))=uint8(pB)
dh=dd+fE
jW= *(*int32)(unsafe.Add(a,_consts[21]))
bP= *(*int32)(unsafe.Add(a,_consts[18]))
if jW==bP+1{fR=bP
do=e
fS=aK
dp=dh
dw=aP
fT=aL
goto B
}
if bP==0{goto aK
}
di= *(*int32)(unsafe.Add(a,_consts[23]))
jX=4
jY=di+jX
jZ=di+jW<<2-jX
if uint32(jZ)<=uint32(jY){bR=bP
dk=e
dl=aK
dm=dh
dv=aP
dn=aL
goto m
}
j0=jZ
fK=jY
aL:fL=fK-4
j1=fK+(-4-di)
aM:j2=4
j3=j1+j2
bQ=fL+j2
pC= *_i32(a,uint32(bQ))
if pC&3!=1{fL=bQ
j1=j3
goto aM
}
fM=j0
aN:dj=fM-4
fN= *_i32(a,uint32(fM))
if fN&3==1{fM=dj
goto aN
}
j4=dj+4
if uint32(j4)<=uint32(bQ){goto aO
}
*_i32(a,uint32(bQ))=fN
fO=j3>>2
if 524288<=uint32(fO){goto aP
}
j5=fO
aQ:j6=fN& -4
pD= *_i32(a,uint32(j6)+4)
*_i32(a,uint32(j6)+4)=pD&-1073740801+j5<<10
if uint32(dj)<=uint32(di+bP<<2){goto aR
}
fP=dj
fQ=fL+8
aS:if uint32(fQ)<uint32(fP){j0=fP
fK=fQ
goto aL
}
aR:pE= *(*int32)(unsafe.Add(a,_consts[18]))
bR=pE
dk=e
dl=aK
dm=dh
dv=aP
dn=aL
goto m
aT:if hF==0{fU=as
j8=at
kU=aO
goto D
}
o8= *(*int32)(unsafe.Add(a,_consts[21]))
e=as
bO=o8
dd=0
aK=bc
fE=at
aP=aO
aL=bd
goto s
ap: *_i64(a,uint32(b)+8)=0
lt=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
if lt==1{goto aU
}
dF=1
*(*uint8)(unsafe.Add(a,_consts[19]))=uint8(dF)
lw=28093236
lx= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=lx+dF
s= *(*int32)(unsafe.Add(a,_consts[23]))
bZ=bX+dF
gj= *(*int32)(unsafe.Add(a,_consts[21]))
if bZ==gj{goto aV
}
gk=4
gl=s+gk
gm=s+gj<<2-gk
if uint32(gm)<=uint32(gl){goto aW
}
gn=gm
dG=gl
aX:dH=dG-4
gp=dG+(-4-s)
aY:gq=4
gr=gp+gq
aR=dH+gq
ly= *_i32(a,uint32(aR))
if ly&3!=1{dH=aR
gp=gr
goto aY
}
dI=gn
aZ:b0=dI-4
dJ= *_i32(a,uint32(dI))
if dJ&3==1{dI=b0
goto aZ
}
gs=b0+4
if uint32(gs)<=uint32(aR){goto a0
}
*_i32(a,uint32(aR))=dJ
dK=gr>>2
if 524288<=uint32(dK){goto a1
}
gt=dK
a2:gu=dJ& -4
lz= *_i32(a,uint32(gu)+4)
*_i32(a,uint32(gu)+4)=lz&-1073740801+gt<<10
if uint32(b0)<=uint32(s+bX<<2){goto a3
}
dL=b0
dM=dH+8
a4:if uint32(dM)<uint32(dL){gn=dL
dG=dM
goto aX
}
a3:gv= *(*int32)(unsafe.Add(a,_consts[18]))
gw=1
gx=gv+gw
*(*int32)(unsafe.Add(a,_consts[21]))=gx
gy=0
*(*int32)(unsafe.Add(a,_consts[22]))=gy
if gv==gy{ac=s
as=b
bc=V
at=W
aO=T
bd=X
au=gw
goto n
}
dN=s+gx<<2
E:b1=s+4
a5:dO= *_i32(a,uint32(b1))
if dO&3!=0{goto o
}
gz= *_i32(a,uint32(dO)+4)
if uint32(gz)<3221225472{goto o
}
*_i32(a,uint32(dO)+4)=gz& -1073741825
lA= *_i32(a,uint32(b1))
Y=lA
h=0
i=b+8
g:lB= *_i32(a,uint32(Y)+4)
D=Y
b2=lB
a6:gA=b2&15
if gA!=10{goto a7
}
l3=int32(*_u8(a,uint32(D)+17))
if l3&2==0{o=h
l=i
goto b
}
a4= *_i32(a,uint32(D)+8)
l4= *_i32(a,uint32(a4))
*_i32(a,uint32(a4))=l4-1
gX= *_i32(a,uint32(a4)+4)
if gX< -1073741824{o=h
l=i
goto b
}
gY=gX&1073741823| -2147483648
*_i32(a,uint32(a4)+4)=gY
D=a4
b2=gY
goto a6
aU:kx=0
*_i64(a,uint32(b)+uint32(_consts[29]))=kx
*_i64(a,uint32(b)+uint32(_consts[30]))=kx
lu=m.G0
bY=lu-16
m.G0=bY
lv= *(*int32)(unsafe.Add(a,_consts[17]))
gi=Fn37745(m,lv,1,bY+8)
a=m.M
if gi!=0{goto a8
}
*_i32(a,uint32(b)+uint32(_consts[31]))=0
ky= *_i64(a,uint32(bY)+8)
kz=1000000000
kA=base.I64_div_u_s(ky,kz)
*_i64(a,uint32(b)+uint32(_consts[30]))=kA
p3=ky-kA*kz
*_u32(a,uint32(b)+uint32(_consts[29]))=uint32(p3)
a9:m.G0=bY+16
ds=b
k0=T
goto C
a8: *(*int32)(unsafe.Add(a,_consts[27]))=gi
goto a9
n:be= *(*int32)(unsafe.Add(a,_consts[18]))
if au!=be+1{goto ba
}
hF=be
em=au
bb:if em==1{goto aT
}
hG=0
c=as
en=1
eo=hG
ep=hG
mu=em
mv=bc
cu=at
dt=aO
eq=bd
bc:mw= *(*int32)(unsafe.Add(a,_consts[23]))
hH=2
hI=mw+en<<(uint(hH)%32)
cv= *_i32(a,uint32(hI))
*_i32(a,uint32(hI))=cv|hH
hJ= *_i32(a,uint32(cv)+4)
if hJ&-1073741824==1073741824{goto bd
}
bC=eo
eN=ep
be:io=en+1
if io!=mu{en=io
eo=bC
ep=eN
goto bc
}
nl= *(*int32)(unsafe.Add(a,_consts[18]))
if nl==0{fU=c
j8=cu
kU=dt
goto D
}
ah= *(*int32)(unsafe.Add(a,_consts[21]))
if eN==0{e=c
bO=ah
dd=bC
aK=mv
fE=cu
aP=dt
aL=eq
goto s
}
nm=base.B2i32(ah==1)
if nm==0{goto bf
}
d=c
fu=ah
jc=bC
jd=cu
fZ=dt
je=eq
bg:kB=0
*_i64(a,uint32(d)+uint32(_consts[29]))=kB
*_i64(a,uint32(d)+uint32(_consts[30]))=kB
ok=m.G0
c6=ok-16
m.G0=c6
ol= *(*int32)(unsafe.Add(a,_consts[17]))
jf=Fn37745(m,ol,1,c6+8)
a=m.M
if jf!=0{goto bh
}
*_i32(a,uint32(d)+uint32(_consts[31]))=0
kC= *_i64(a,uint32(c6)+8)
kD=1000000000
kE=base.I64_div_u_s(kC,kD)
*_i64(a,uint32(d)+uint32(_consts[30]))=kE
p4=kC-kE*kD
*_u32(a,uint32(d)+uint32(_consts[29]))=uint32(p4)
bi:m.G0=c6+16
p5=int64(*_i32(a,uint32(d)+uint32(_consts[29])))
p6= *_i64(a,uint32(d)+uint32(_consts[30]))
om= *(*int32)(unsafe.Add(a,_consts[35]))
if om==0{goto bj
}
*(*int32)(unsafe.Add(a,_consts[36]))=1
ou= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[37]))=ou
aI= *(*int32)(unsafe.Add(a,_consts[38]))
bN= *(*int32)(unsafe.Add(a,_consts[39]))
if bN!=0{goto bk
}
bl:ov= *(*int32)(unsafe.Add(a,_consts[40]))
if aI==0{goto bm
}
oy=m.G0
n=oy-32
m.G0=n
oz= *_i32(a,uint32(aI)+192)
jm= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(oz)+32)=jm
fx= *(*int32)(unsafe.Add(a,_consts[35]))
if fx!=0{goto bn
}
bo: *(*int32)(unsafe.Add(a,_consts[35]))=aI
oA= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(aI)+108)=oA
du=0
*_i64(a,uint32(n))=du
*_i64(a,uint32(n)+8)=du
*_i64(a,uint32(n)+16)=du
*_i64(a,uint32(n)+24)=du
oB= *_i32(a,uint32(aI)+112)
*_i32(a,uint32(n))=oB
*_i32(a,uint32(n)+16)=1
Fn13187(m,n)
a=m.M
oC=m.ExcPending
if oC!=0{goto a
}
jn=int32(*_u8(a,uint32(n)+24))
if jn&2==0{goto bp
}
*(*int32)(unsafe.Add(a,_consts[35]))=0
Fn13860(m)
a=m.M
oG=m.ExcPending
if oG!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aV:dN=s+bZ<<2
goto E
aW: *(*int32)(unsafe.Add(a,_consts[21]))=bZ
*(*int32)(unsafe.Add(a,_consts[22]))=0
dN=s+bZ<<2
goto E
a0:dL=gs
dM=aR
goto a4
a1:gt=dK&524287|524288
goto a2
bq:hd= *(*int32)(unsafe.Add(a,_consts[23]))
he=1
ar= *(*int32)(unsafe.Add(a,_consts[21]))
if ar==he{ac=hd
as=b
bc=V
at=W
aO=T
bd=X
au=he
goto n
}
d8=4
hf=1
cn=hd
br:hg=d8+cn
d9= *_i32(a,uint32(hg))
if d9&3!=0{ba=cn
goto F
}
hh= *_i32(a,uint32(d9)+4)
if-1073741825<hh{ba=cn
goto F
}
*_i32(a,uint32(d9)+4)=hh&1073741823|1073741824
mf= *_i32(a,uint32(hg))
Fn13213(m,mf,b+8)
a=m.M
mg=m.ExcPending
if mg!=0{goto a
}
mh= *(*int32)(unsafe.Add(a,_consts[23]))
ba=mh
F:hi=hf+1
if ar!=hi{d8=d8+4
hf=hi
cn=ba
goto br
}
hj= *(*int32)(unsafe.Add(a,_consts[21]))
if hj==ar{goto bs
}
ea=ar<<2
hk=ar
co=ba
eb=hj
bt:hl=ea+co
ec= *_i32(a,uint32(hl))
if ec&3!=0{cp=co
bb=eb
goto G
}
hm= *_i32(a,uint32(ec)+4)
if-1073741825<hm{cp=co
bb=eb
goto G
}
*_i32(a,uint32(ec)+4)=hm&1073741823|1073741824
mi= *_i32(a,uint32(hl))
Fn13213(m,mi,b+8)
a=m.M
mj=m.ExcPending
if mj!=0{goto a
}
mk= *(*int32)(unsafe.Add(a,_consts[21]))
ml= *(*int32)(unsafe.Add(a,_consts[23]))
cp=ml
bb=mk
G:hn=hk+1
if hn!=bb{ea=ea+4
hk=hn
co=cp
eb=bb
goto bt
}
cq=cp
ed=bb
bu:ho=1
if ed==ho{ac=cq
as=b
bc=V
at=W
aO=T
bd=X
au=ho
goto n
}
cr=4
bv:hp=cr+cq
ee= *_i32(a,uint32(hp))
if ee&3!=0{goto H
}
hq= *_i32(a,uint32(ee)+4)
if 1073741823<uint32(hq){goto H
}
*_i32(a,uint32(ee)+4)=hq&1023
mm=28093216
mn= *(*int32)(unsafe.Add(a,_consts[22]))
hr=2
*(*int32)(unsafe.Add(a,_consts[22]))=cr>>(uint(hr)%32)
mo=28093232
mp= *(*int32)(unsafe.Add(a,_consts[18]))
hs=1
*(*int32)(unsafe.Add(a,_consts[18]))=mp-hs
*_i32(a,uint32(hp))=mn<<(uint(hr)%32)|hs
H:ht=cr+4
if ed<<2!=ht{cr=ht
goto bv
}
mq= *(*int32)(unsafe.Add(a,_consts[21]))
ac=cq
as=b
bc=V
at=W
aO=T
bd=X
au=mq
goto n
o:hc=b1+4
if hc!=dN{b1=hc
goto a5
}
goto bq
b:if o==0{goto bw
}
g7=o-1
g8=g7
g9=l
ha=l+g7<<2+8
bx:hb= *_i32(a,uint32(ha))
if hb!=0{Y=hb
h=g8
i=g9
goto g
}
goto o
by:if dY==0{o=aa
l=ab
goto b
}
gZ= *_i32(a,uint32(am)+16)
a5=gZ
d2=gZ+32
ck=1-dY
bz:l5=int32(*_u8(a,uint32(a5+8)))
if l5==12{goto bA
}
d3=a5
bB:l7=int32(*_u8(a,uint32(d3)+9))
if l7&2==0{goto I
}
aq= *_i32(a,uint32(d3))
l8= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=l8-1
g0= *_i32(a,uint32(aq)+4)
if g0< -1073741824{goto I
}
*_i32(a,uint32(aq)+4)=g0&1073741823| -2147483648
if ck==0{Y=aq
h=aa
i=ab
goto g
}
a6=d2
a7=aa
g1=0
a8=ab
bC:l9=int32(*_u8(a,uint32(a6+8)))
if l9==12{goto bD
}
d4=a6
bE:mb=int32(*_u8(a,uint32(d4)+9))
if mb&2==0{cl=a7
cm=a8
goto J
}
a9= *_i32(a,uint32(d4))
mc= *_i32(a,uint32(a9))
*_i32(a,uint32(a9))=mc-1
g2= *_i32(a,uint32(a9)+4)
if g2< -1073741824{cl=a7
cm=a8
goto J
}
*_i32(a,uint32(a9)+4)=g2&1073741823| -2147483648
if a7==1022{goto bF
}
d5=a7
d6=a8
bG: *_i32(a,uint32(d6+d5<<2)+8)=a9
cl=d5+1
cm=d6
J:g3=g1-1
if g3!=ck{a6=a6+32
a7=cl
g1=g3
a8=cm
goto bC
}
Y=aq
h=cl
i=cm
goto g
a7:switch gA-7{case 0:am=D
aa=h
ab=i
goto t
case 1:goto bH
default:o=h
l=i
goto b
}
u:if ce==0{o=an
l=ao
goto b
}
cf=cd
dZ=cd+25
cg=1-ce
bI:lX=int32(*_u8(a,uint32(cf+9)))
if lX&2==0{goto K
}
ap= *_i32(a,uint32(cf))
lY= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=lY-1
gQ= *_i32(a,uint32(ap)+4)
if gQ< -1073741824{goto K
}
*_i32(a,uint32(ap)+4)=gQ&1073741823| -2147483648
if cg==0{Y=ap
h=an
i=ao
goto g
}
gR=0
ch=dZ
a1=an
a2=ao
bJ:lZ=int32(*_u8(a,uint32(ch)))
if lZ&2==0{ci=a1
cj=a2
goto L
}
a3= *_i32(a,uint32(ch-9))
l0= *_i32(a,uint32(a3))
*_i32(a,uint32(a3))=l0-1
gS= *_i32(a,uint32(a3)+4)
if gS< -1073741824{ci=a1
cj=a2
goto L
}
*_i32(a,uint32(a3)+4)=gS&1073741823| -2147483648
if a1==1022{goto bK
}
d0=a1
d1=a2
bL: *_i32(a,uint32(d1+d0<<2)+8)=a3
ci=d0+1
cj=d1
L:gT=gR-1
if gT!=cg{gR=gT
ch=ch+16
a1=ci
a2=cj
goto bJ
}
Y=ap
h=ci
i=cj
goto g
t:dY= *_i32(a,uint32(am)+20)
lV=int32(*_u8(a,uint32(am)+8))
if lV&4==0{goto by
}
lW= *_i32(a,uint32(am)+16)
cd=lW
an=aa
ce=dY
ao=ab
goto u
bH:if b2&512!=0{o=h
l=i
goto b
}
if b2&128==0{E=h
F=i
goto M
}
Fn13823(m,D,b+4104,b+4124)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
gB= *_i32(a,uint32(b)+uint32(_consts[42]))
if gB==0{E=h
F=i
goto M
}
lD= *_i32(a,uint32(b)+uint32(_consts[30]))
dP=lD
aS=h
gC=gB
aT=i
bM:b3= *_i32(a,uint32(dP))
lE=int32(*_u8(a,uint32(b3)+9))
if lE&2==0{b4=aS
b5=aT
goto N
}
gD= *_i32(a,uint32(b3)+8)
*_i32(a,uint32(b3)+8)=gD|65536
aU= *_i32(a,uint32(b3))
if gD&131072==0{goto bN
}
bO:gE= *_i32(a,uint32(aU)+4)
if gE< -1073741824{b4=aS
b5=aT
goto N
}
*_i32(a,uint32(aU)+4)=gE&1073741823| -2147483648
if aS==1022{goto bP
}
dQ=aS
dR=aT
bQ: *_i32(a,uint32(dR+dQ<<2)+8)=aU
b4=dQ+1
b5=dR
N:gF=gC-2
if gF!=0{dP=dP+32
aS=b4
gC=gF
aT=b5
goto bM
}
E=b4
F=b5
M:lI= *_i32(a,uint32(D)+20)
gG= *_i32(a,uint32(lI)+88)
if gG==9815{goto bR
}
Z=m.T0[gG].(func(*base.Module,int32,int32,int32)int32)(m,D,b+4104,b+4124)
a=m.M
lP=m.ExcPending
if lP!=0{goto a
}
dV= *_i32(a,uint32(b)+uint32(_consts[30]))
b9= *_i32(a,uint32(b)+uint32(_consts[42]))
if Z==0{cd=dV
an=E
ce=b9
ao=F
goto u
}
lQ= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=lQ-1
gM= *_i32(a,uint32(Z)+4)
if gM< -1073741824{cd=dV
an=E
ce=b9
ao=F
goto u
}
*_i32(a,uint32(Z)+4)=gM&1073741823| -2147483648
if b9==0{am=Z
aa=E
ab=F
goto t
}
ca=dV
aY=E
gN=b9
aZ=F
bS:lR=int32(*_u8(a,uint32(ca+9)))
if lR&2==0{cb=aY
cc=aZ
goto O
}
a0= *_i32(a,uint32(ca))
lS= *_i32(a,uint32(a0))
*_i32(a,uint32(a0))=lS-1
gO= *_i32(a,uint32(a0)+4)
if gO< -1073741824{cb=aY
cc=aZ
goto O
}
*_i32(a,uint32(a0)+4)=gO&1073741823| -2147483648
if aY==1022{goto bT
}
dW=aY
dX=aZ
bU: *_i32(a,uint32(dX+dW<<2)+8)=a0
cb=dW+1
cc=dX
O:gP=gN-1
if gP!=0{ca=ca+16
aY=cb
gN=gP
aZ=cc
goto bS
}
am=Z
aa=cb
ab=cc
goto t
a:return 0
bN:lF= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=lF-1
goto bO
bP:lG=Fn13212(m,aT)
a=m.M
lH=m.ExcPending
if lH!=0{goto a
}
dQ=0
dR=lG
goto bQ
bR:Fn13822(m,D,b+4104,b+4124)
a=m.M
lJ=m.ExcPending
if lJ!=0{goto a
}
gH= *_i32(a,uint32(b)+uint32(_consts[42]))
if gH==0{o=E
l=F
goto b
}
lK= *_i32(a,uint32(b)+uint32(_consts[30]))
dS=lK
gI=gH
aV=E
aW=F
bV:b6= *_i32(a,uint32(dS))
lL=int32(*_u8(a,uint32(b6)+9))
if lL&2==0{b7=aV
b8=aW
goto P
}
gJ= *_i32(a,uint32(b6)+8)
*_i32(a,uint32(b6)+8)=gJ|131072
aX= *_i32(a,uint32(b6))
if gJ&65536==0{goto bW
}
bX:gK= *_i32(a,uint32(aX)+4)
if gK< -1073741824{b7=aV
b8=aW
goto P
}
*_i32(a,uint32(aX)+4)=gK&1073741823| -2147483648
if aV==1022{goto bY
}
dT=aV
dU=aW
bZ: *_i32(a,uint32(dU+dT<<2)+8)=aX
b7=dT+1
b8=dU
P:gL=gI-1
if gL!=0{dS=dS+16
gI=gL
aV=b7
aW=b8
goto bV
}
o=b7
l=b8
goto b
bW:lM= *_i32(a,uint32(aX))
*_i32(a,uint32(aX))=lM-1
goto bX
bY:lN=Fn13212(m,aW)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
dT=0
dU=lN
goto bZ
bT:lT=Fn13212(m,aZ)
a=m.M
lU=m.ExcPending
if lU!=0{goto a
}
dW=0
dX=lT
goto bU
b0:o=an
l=ao
goto b
K:gU=16
gV=1
gW=cg+gV
if gW!=gV{cf=cf+gU
dZ=dZ+gU
cg=gW
goto bI
}
goto b0
bK:l1=Fn13212(m,a2)
a=m.M
l2=m.ExcPending
if l2!=0{goto a
}
d0=0
d1=l1
goto bL
b1:o=aa
l=ab
goto b
bA:l6= *_i32(a,uint32(a5))
d3=l6
goto bB
I:g4=32
g5=1
g6=ck+g5
if g6!=g5{a5=a5+g4
d2=d2+g4
ck=g6
goto bz
}
goto b1
bD:ma= *_i32(a,uint32(a6))
d4=ma
goto bE
bF:md=Fn13212(m,a8)
a=m.M
me=m.ExcPending
if me!=0{goto a
}
d5=0
d6=md
goto bG
bw:d7= *_i32(a,uint32(l))
if d7==0{goto o
}
g8=1021
g9=d7
ha=d7+4092
goto bx
bs:cq=ba
ed=ar
goto bu
ba:if be==0{goto b2
}
hu=4
hv=ac+hu
hw=ac+au<<2-hu
if uint32(hw)<=uint32(hv){ct=be
goto Q
}
hx=hw
ef=hv
b3:eg=ef-4
hy=ef+(-4-ac)
b4:hz=4
hA=hy+hz
bf=eg+hz
mr= *_i32(a,uint32(bf))
if mr&3!=1{eg=bf
hy=hA
goto b4
}
eh=hx
b5:cs=eh-4
ei= *_i32(a,uint32(eh))
if ei&3==1{eh=cs
goto b5
}
hB=cs+4
if uint32(hB)<=uint32(bf){goto b6
}
*_i32(a,uint32(bf))=ei
ej=hA>>2
if 524288<=uint32(ej){goto b7
}
hC=ej
b8:hD=ei& -4
ms= *_i32(a,uint32(hD)+4)
*_i32(a,uint32(hD)+4)=ms&-1073740801+hC<<10
if uint32(cs)<=uint32(ac+be<<2){goto b9
}
ek=cs
el=eg+8
ca:if uint32(el)<uint32(ek){hx=ek
ef=el
goto b3
}
b9:mt= *(*int32)(unsafe.Add(a,_consts[18]))
ct=mt
Q:hE=ct+1
*(*int32)(unsafe.Add(a,_consts[21]))=hE
*(*int32)(unsafe.Add(a,_consts[22]))=0
hF=ct
em=hE
goto bb
b2:ct=0
goto Q
b6:ek=hB
el=bf
goto ca
b7:hC=ej&524287|524288
goto b8
bd:hK=hJ&1073741823
*_i32(a,uint32(cv)+4)=hK
hL=0
ad=hK
g=cv
G=hL
H=c+8
cw=hL
ae=ep
R:er=ad&15
switch er-7{case 0:goto cb
case 1:goto cc
default:}
nb=base.B2i32(er!=10)
if er!=10{goto v
}
nc=int32(*_u8(a,uint32(g)+17))
if nc&2==0{goto v
}
bu= *_i32(a,uint32(g)+8)
nd= *_i32(a,uint32(bu))
*_i32(a,uint32(bu))=nd+1
h9= *_i32(a,uint32(bu)+4)
if h9&-1073741824!=1073741824{goto v
}
ia=h9&1073741823
*_i32(a,uint32(bu)+4)=ia
ad=ia
g=bu
goto R
cd:bC=u+eo
eN=v
goto be
S:goto cd
h:nk= *_i32(a,uint32(aF)+4)
ad=nk
g=aF
G=by
H=bz
cw=bA
ae=bB
goto R
c:if t==0{goto ce
}
ij=t-1
ik=ij
il=p
im=p+ij<<2+8
cf:in= *_i32(a,uint32(im))
if in==0{goto S
}
aF=in
by=ik
bz=il
bA=u
bB=v
goto h
w:if cI==0{t=aA
p=aB
u=aC
v=aD
goto c
}
cJ=cH
eJ=cH+25
cK=1-cI
cg:ne=int32(*_u8(a,uint32(cJ+9)))
if ne&2==0{goto T
}
aE= *_i32(a,uint32(cJ))
nf= *_i32(a,uint32(aE))
*_i32(a,uint32(aE))=nf+1
ib= *_i32(a,uint32(aE)+4)
if ib&-1073741824!=1073741824{goto T
}
*_i32(a,uint32(aE)+4)=ib&1073741823
if cK==0{aF=aE
by=aA
bz=aB
bA=aC
bB=aD
goto h
}
ic=0
cL=eJ
bv=aA
bw=aB
ch:ng=int32(*_u8(a,uint32(cL)))
if ng&2==0{cM=bv
cN=bw
goto U
}
bx= *_i32(a,uint32(cL-9))
nh= *_i32(a,uint32(bx))
*_i32(a,uint32(bx))=nh+1
id= *_i32(a,uint32(bx)+4)
if id&-1073741824!=1073741824{cM=bv
cN=bw
goto U
}
*_i32(a,uint32(bx)+4)=id&1073741823
if bv==1022{goto ci
}
eK=bv
eL=bw
cj: *_i32(a,uint32(eL+eK<<2)+8)=bx
cM=eK+1
cN=eL
U:ie=ic-1
if cK!=ie{ic=ie
cL=cL+16
bv=cM
bw=cN
goto ch
}
aF=aE
by=cM
bz=cN
bA=aC
bB=aD
goto h
p:eD= *_i32(a,uint32(ag)+20)
mZ=int32(*_u8(a,uint32(ag)+8))
if mZ&4!=0{goto ck
}
if eD==0{t=N
p=O
u=P
v=Q
goto c
}
h1= *_i32(a,uint32(ag)+16)
bp=h1
eE=h1+32
cE=1-eD
cl:m1=int32(*_u8(a,uint32(bp+8)))
if m1==12{goto cm
}
eF=bp
cn:m3=int32(*_u8(a,uint32(eF)+9))
if m3&2==0{goto V
}
az= *_i32(a,uint32(eF))
m4= *_i32(a,uint32(az))
*_i32(a,uint32(az))=m4+1
h2= *_i32(a,uint32(az)+4)
if h2&-1073741824!=1073741824{goto V
}
*_i32(a,uint32(az)+4)=h2&1073741823
if cE==0{aF=az
by=N
bz=O
bA=P
bB=Q
goto h
}
bq=eE
br=N
h3=0
bs=O
co:m5=int32(*_u8(a,uint32(bq+8)))
if m5==12{goto cp
}
eG=bq
cq:m7=int32(*_u8(a,uint32(eG)+9))
if m7&2==0{cF=br
cG=bs
goto W
}
bt= *_i32(a,uint32(eG))
m8= *_i32(a,uint32(bt))
*_i32(a,uint32(bt))=m8+1
h4= *_i32(a,uint32(bt)+4)
if h4&-1073741824!=1073741824{cF=br
cG=bs
goto W
}
*_i32(a,uint32(bt)+4)=h4&1073741823
if br==1022{goto cr
}
eH=br
eI=bs
cs: *_i32(a,uint32(eI+eH<<2)+8)=bt
cF=eH+1
cG=eI
W:h5=h3-1
if cE!=h5{bq=bq+32
br=cF
h3=h5
bs=cG
goto co
}
aF=az
by=cF
bz=cG
bA=P
bB=Q
goto h
cb:h0=cw+1
if 1023<uint32(ad){ag=g
N=G
O=H
P=h0
Q=ae
goto p
}
Fn13214(m,g)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
ag=g
N=G
O=H
P=h0
Q=ae
goto p
cc:af=cw+1
if ad&512!=0{t=G
p=H
u=af
v=ae
goto c
}
if uint32(ad)<=1023{goto ct
}
cx=ad
cu:if cx&256!=0{es=cx
I=ae
goto X
}
mz= *_i32(a,uint32(g)+20)
mA= *_i32(a,uint32(mz)+8)
if mA==1284{goto cv
}
cw:mD= *_i32(a,uint32(g)+4)
es=mD
I=1
X:if es&128==0{J=G
K=H
goto Y
}
Fn13824(m,g,c+4124,c+4104)
a=m.M
mE=m.ExcPending
if mE!=0{goto a
}
hM= *_i32(a,uint32(c)+uint32(_consts[30]))
if hM==0{J=G
K=H
goto Y
}
mF= *_i32(a,uint32(c)+uint32(_consts[42]))
et=mF
hN=hM
av=G
aw=H
cx:cy= *_i32(a,uint32(et))
mG=int32(*_u8(a,uint32(cy)+9))
if mG&2==0{bh=av
bi=aw
goto x
}
hO= *_i32(a,uint32(cy)+8)
if hO&65536==0{bh=av
bi=aw
goto x
}
*_i32(a,uint32(cy)+8)=hO& -196609
bg= *_i32(a,uint32(cy))
mH= *_i32(a,uint32(bg))
*_i32(a,uint32(bg))=mH+1
hP= *_i32(a,uint32(bg)+4)
if hP&-1073741824!=1073741824{bh=av
bi=aw
goto x
}
*_i32(a,uint32(bg)+4)=hP&1073741823
if av==1022{goto cy
}
eu=av
ev=aw
cz: *_i32(a,uint32(ev+eu<<2)+8)=bg
bh=eu+1
bi=ev
x:hQ=hN-1
if hQ!=0{et=et+16
hN=hQ
av=bh
aw=bi
goto cx
}
J=bh
K=bi
Y:mK= *_i32(a,uint32(g)+20)
hR= *_i32(a,uint32(mK)+88)
if hR==9815{goto cA
}
L=m.T0[hR].(func(*base.Module,int32,int32,int32)int32)(m,g,c+4124,c+4104)
a=m.M
mR=m.ExcPending
if mR!=0{goto a
}
ez= *_i32(a,uint32(c)+uint32(_consts[42]))
cA= *_i32(a,uint32(c)+uint32(_consts[30]))
if L==0{cH=ez
aA=J
cI=cA
aB=K
aC=af
aD=I
goto w
}
mS= *_i32(a,uint32(L))
*_i32(a,uint32(L))=mS+1
eA= *_i32(a,uint32(L)+4)
if eA&-1073741824!=1073741824{cH=ez
aA=J
cI=cA
aB=K
aC=af
aD=I
goto w
}
*_i32(a,uint32(L)+4)=eA&1073741823
if eA&1073740800==0{goto cB
}
cC:if cA==0{ag=L
N=J
O=K
P=af
Q=I
goto p
}
cB=ez
bm=J
hX=cA
bn=K
cD:mU=int32(*_u8(a,uint32(cB+9)))
if mU&2==0{cC=bm
cD=bn
goto Z
}
bo= *_i32(a,uint32(cB))
mV= *_i32(a,uint32(bo))
*_i32(a,uint32(bo))=mV+1
hY= *_i32(a,uint32(bo)+4)
if hY&-1073741824!=1073741824{cC=bm
cD=bn
goto Z
}
*_i32(a,uint32(bo)+4)=hY&1073741823
if bm==1022{goto cE
}
eB=bm
eC=bn
cF: *_i32(a,uint32(eC+eB<<2)+8)=bo
cC=eB+1
cD=eC
Z:hZ=hX-1
if hZ!=0{cB=cB+16
bm=cC
hX=hZ
bn=cD
goto cD
}
ag=L
N=cC
O=cD
P=af
Q=I
goto p
ct:Fn13214(m,g)
a=m.M
mx=m.ExcPending
if mx!=0{goto a
}
my= *_i32(a,uint32(g)+4)
cx=my
goto cu
cv:mB= *_i32(a,uint32(g)+16)
mC= *_i32(a,uint32(mB)+232)
if mC==0{es=cx
I=ae
goto X
}
goto cw
cy:mI=Fn13212(m,aw)
a=m.M
mJ=m.ExcPending
if mJ!=0{goto a
}
eu=0
ev=mI
goto cz
cA:Fn13822(m,g,c+4124,c+4104)
a=m.M
mL=m.ExcPending
if mL!=0{goto a
}
hS= *_i32(a,uint32(c)+uint32(_consts[30]))
if hS==0{t=J
p=K
u=af
v=I
goto c
}
mM= *_i32(a,uint32(c)+uint32(_consts[42]))
ew=mM
hT=hS
ax=J
ay=K
cG:cz= *_i32(a,uint32(ew))
mN=int32(*_u8(a,uint32(cz)+9))
if mN&2==0{bk=ax
bl=ay
goto y
}
hU= *_i32(a,uint32(cz)+8)
if hU&131072==0{bk=ax
bl=ay
goto y
}
*_i32(a,uint32(cz)+8)=hU& -196609
bj= *_i32(a,uint32(cz))
mO= *_i32(a,uint32(bj))
*_i32(a,uint32(bj))=mO+1
hV= *_i32(a,uint32(bj)+4)
if hV&-1073741824!=1073741824{bk=ax
bl=ay
goto y
}
*_i32(a,uint32(bj)+4)=hV&1073741823
if ax==1022{goto cH
}
ex=ax
ey=ay
cI: *_i32(a,uint32(ey+ex<<2)+8)=bj
bk=ex+1
bl=ey
y:hW=hT-1
if hW!=0{ew=ew+16
hT=hW
ax=bk
ay=bl
goto cG
}
t=bk
p=bl
u=af
v=I
goto c
cH:mP=Fn13212(m,ay)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
ex=0
ey=mP
goto cI
cB:Fn13214(m,L)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
goto cC
cE:mW=Fn13212(m,bn)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
eB=0
eC=mW
goto cF
ck:m0= *_i32(a,uint32(ag)+16)
cH=m0
aA=N
cI=eD
aB=O
aC=P
aD=Q
goto w
cJ:t=N
p=O
u=P
v=Q
goto c
cm:m2= *_i32(a,uint32(bp))
eF=m2
goto cn
V:h6=32
h7=1
h8=cE+h7
if h8!=h7{bp=bp+h6
eE=eE+h6
cE=h8
goto cl
}
goto cJ
cp:m6= *_i32(a,uint32(bq))
eG=m6
goto cq
cr:m9=Fn13212(m,bs)
a=m.M
na=m.ExcPending
if na!=0{goto a
}
eH=0
eI=m9
goto cs
v:t=G
p=H
u=nb+cw
v=ae
goto c
cK:t=aA
p=aB
u=aC
v=aD
goto c
T:ig=16
ih=1
ii=cK+ih
if ii!=ih{cJ=cJ+ig
eJ=eJ+ig
cK=ii
goto cg
}
goto cK
ci:ni=Fn13212(m,bw)
a=m.M
nj=m.ExcPending
if nj!=0{goto a
}
eK=0
eL=ni
goto cj
ce:eM= *_i32(a,uint32(p))
if eM==0{goto S
}
ik=1021
il=eM
im=eM+4092
goto cf
bf:ip= *(*int32)(unsafe.Add(a,_consts[23]))
cO=ip+4
iq=1
cL:eO= *_i32(a,uint32(cO))
if eO&3!=2{goto aa
}
bD=eO& -4
ir= *_i32(a,uint32(bD)+4)
if ir&271!=8{goto aa
}
nn= *_i32(a,uint32(bD)+20)
no= *_i32(a,uint32(nn)+8)
if no==1284{goto cM
}
cN: *_i32(a,uint32(cO))=eO|3
nr= *_i32(a,uint32(bD)+4)
is=nr| -1073741824
cO: *_i32(a,uint32(bD)+4)=is
aa:it=iq+1
if ah!=it{cO=cO+4
iq=it
goto cL
}
eP=bC
eQ=ip
iu=1
cP:iv= *_i32(a,uint32(eQ)+4)
iw=3
if iv&iw==iw{goto cQ
}
ft=eP
cR:jb=iu+1
if jb!=ah{eP=ft
eQ=eQ+4
iu=jb
goto cP
}
d=c
fu=ah
jc=ft
jd=cu
fZ=dt
je=eq
goto bg
cS:is=ir|256
goto cO
cM:np= *_i32(a,uint32(bD)+16)
nq= *_i32(a,uint32(np)+232)
if nq==0{goto cS
}
goto cN
cQ:eR=0
w=iv& -4
j=eR
k=c+8
R=eR
aG=eR
i:if aG&1==0{ai=w
goto ab
}
cP= *_i32(a,uint32(w)+4)
if cP&1073740800!=0{goto cT
}
ix=0
cU:if ix==0{goto cV
}
eT=cP
aH=w
cW: *_i32(a,uint32(aH)+4)=eT&1023
eU=int32(uint32(eT)>>10)
nt= *(*int32)(unsafe.Add(a,_consts[21]))
if 524288<=uint32(nt){goto cX
}
nA=28093216
nB= *(*int32)(unsafe.Add(a,_consts[22]))
*(*int32)(unsafe.Add(a,_consts[22]))=eU
nC=28093232
nD= *(*int32)(unsafe.Add(a,_consts[18]))
iC=1
*(*int32)(unsafe.Add(a,_consts[18]))=nD-iC
nE= *(*int32)(unsafe.Add(a,_consts[23]))
iD=2
*_i32(a,uint32(nE+eU<<(uint(iD)%32)))=nB<<(uint(iD)%32)|iC
ai=aH
ab:q=R+1
eY= *_i32(a,uint32(ai)+4)
switch eY&15-7{case 0:S=ai
y=j
z=k
goto j
case 1:goto cY
default:A=j
r=k
B=q
}
d:if A==0{goto cZ
}
i6=A-1
i7=i6
i8=r
i9=r+i6<<2+8
c0:ja= *_i32(a,uint32(i9))
if ja!=0{w=ja
j=i7
k=i8
R=B
aG=1
goto i
}
c1:ft=eP-B
goto cR
cT:ix=base.B2i32(uint32(cP)<=1073741823)
goto cU
cV:eS=cP
cQ=w
ac:if eS&15!=10{A=j
r=k
B=R
goto d
}
ns=int32(*_u8(a,uint32(cQ)+17))
if ns&2==0{A=j
r=k
B=R
goto d
}
cR= *_i32(a,uint32(cQ)+8)
bE= *_i32(a,uint32(cR)+4)
if 1073741823<uint32(bE){eS=bE
cQ=cR
goto ac
}
if bE&1073740800==0{eS=bE
cQ=cR
goto ac
}
eT=bE
aH=cR
goto cW
cX:iy= *(*int32)(unsafe.Add(a,_consts[23]))
eV=iy+eU<<2
nu= *_i32(a,uint32(eV))
if nu&-4!=aH{goto c2
}
eX=eV
c3:nw=28093216
nx= *(*int32)(unsafe.Add(a,_consts[22]))
iA=2
*(*int32)(unsafe.Add(a,_consts[22]))=(eX-iy)>>(uint(iA)%32)
ny=28093232
nz= *(*int32)(unsafe.Add(a,_consts[18]))
iB=1
*(*int32)(unsafe.Add(a,_consts[18]))=nz-iB
*_i32(a,uint32(eX))=nx<<(uint(iA)%32)|iB
ai=aH
goto ab
c2:eW=eV
c4:iz=eW+2097152
nv= *_i32(a,uint32(eW)+uint32(_consts[28]))
if aH!=nv&-4{eW=iz
goto c4
}
eX=iz
goto c3
ad:if fm==0{A=bL
r=bM
B=q
goto d
}
fn=fl+25
c1=fl
c2=1-fm
c5:of=int32(*_u8(a,uint32(c1+9)))
if of&2!=0{goto c6
}
i3=16
i4=1
i5=c2+i4
if i5!=i4{fn=fn+i3
c1=c1+i3
c2=i5
goto c5
}
A=bL
r=bM
B=q
goto d
j:fd= *_i32(a,uint32(S)+20)
n4=int32(*_u8(a,uint32(S)+8))
if n4&4!=0{goto c7
}
if fd==0{A=y
r=z
B=q
goto d
}
iR= *_i32(a,uint32(S)+16)
fe=iR+32
bJ=iR
cY=1-fd
c8:n6=int32(*_u8(a,uint32(bJ+8)))
if n6==12{goto c9
}
ff=bJ
da:n8=int32(*_u8(a,uint32(ff)+9))
if n8&2!=0{goto db
}
iW=32
iX=1
iY=cY+iX
if iY!=iX{fe=fe+iW
bJ=bJ+iW
cY=iY
goto c8
}
A=y
r=z
B=q
goto d
cY:if eY&512!=0{A=j
r=k
B=q
goto d
}
if eY&128==0{bF=j
bG=k
goto ae
}
Fn13824(m,ai,c+4124,c+4104)
a=m.M
nF=m.ExcPending
if nF!=0{goto a
}
iE= *_i32(a,uint32(c)+uint32(_consts[30]))
if iE==0{bF=j
bG=k
goto ae
}
nG= *_i32(a,uint32(c)+uint32(_consts[42]))
eZ=nG
iF=iE
cS=j
cT=k
dc:iG= *_i32(a,uint32(eZ))
nH=int32(*_u8(a,uint32(iG)+9))
if nH&2!=0{goto dd
}
e2=cS
e3=cT
de:iH=iF-1
if iH!=0{eZ=eZ+16
iF=iH
cS=e2
cT=e3
goto dc
}
bF=e2
bG=e3
ae:nL= *_i32(a,uint32(ai)+20)
nM= *_i32(a,uint32(nL)+88)
x=m.T0[nM].(func(*base.Module,int32,int32,int32)int32)(m,ai,c+4124,c+4104)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
iI= *_i32(a,uint32(c)+uint32(_consts[42]))
e4= *_i32(a,uint32(c)+uint32(_consts[30]))
if x==0{fl=iI
bL=bF
fm=e4
bM=bG
goto ad
}
if e4!=0{goto df
}
bH=bF
bI=bG
dg:cX= *_i32(a,uint32(x)+4)
if 1073741823<uint32(cX){S=x
y=bH
z=bI
goto j
}
if cX&1073740800==0{S=x
y=bH
z=bI
goto j
}
*_i32(a,uint32(x)+4)=cX&1023
e9=int32(uint32(cX)>>10)
nS= *(*int32)(unsafe.Add(a,_consts[21]))
if 524288<=uint32(nS){goto dh
}
nZ=28093216
n0= *(*int32)(unsafe.Add(a,_consts[22]))
*(*int32)(unsafe.Add(a,_consts[22]))=e9
n1=28093232
n2= *(*int32)(unsafe.Add(a,_consts[18]))
iP=1
*(*int32)(unsafe.Add(a,_consts[18]))=n2-iP
n3= *(*int32)(unsafe.Add(a,_consts[23]))
iQ=2
*_i32(a,uint32(n3+e9<<(uint(iQ)%32)))=n0<<(uint(iQ)%32)|iP
S=x
y=bH
z=bI
goto j
dd:nI= *_i32(a,uint32(iG))
if cS==1022{goto di
}
e0=cS
e1=cT
dj: *_i32(a,uint32(e1+e0<<2)+8)=nI
e2=e0+1
e3=e1
goto de
di:nJ=Fn13212(m,cT)
a=m.M
nK=m.ExcPending
if nK!=0{goto a
}
e0=0
e1=nJ
goto dj
df:cU=iI
cV=bF
iJ=e4
cW=bG
dk:nO=int32(*_u8(a,uint32(cU+9)))
if nO&2!=0{goto dl
}
e7=cV
e8=cW
dm:iK=iJ-1
if iK!=0{cU=cU+16
cV=e7
iJ=iK
cW=e8
goto dk
}
bH=e7
bI=e8
goto dg
dl:nP= *_i32(a,uint32(cU))
if cV==1022{goto dn
}
e5=cV
e6=cW
do: *_i32(a,uint32(e6+e5<<2)+8)=nP
e7=e5+1
e8=e6
goto dm
dn:nQ=Fn13212(m,cW)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
e5=0
e6=nQ
goto do
dh:iL= *(*int32)(unsafe.Add(a,_consts[23]))
fa=iL+e9<<2
nT= *_i32(a,uint32(fa))
if nT&-4!=x{goto dp
}
fc=fa
dq:nV=28093216
nW= *(*int32)(unsafe.Add(a,_consts[22]))
iN=2
*(*int32)(unsafe.Add(a,_consts[22]))=(fc-iL)>>(uint(iN)%32)
nX=28093232
nY= *(*int32)(unsafe.Add(a,_consts[18]))
iO=1
*(*int32)(unsafe.Add(a,_consts[18]))=nY-iO
*_i32(a,uint32(fc))=nW<<(uint(iN)%32)|iO
S=x
y=bH
z=bI
goto j
dp:fb=fa
dr:iM=fb+2097152
nU= *_i32(a,uint32(fb)+uint32(_consts[28]))
if x!=nU&-4{fb=iM
goto dr
}
fc=iM
goto dq
c7:n5= *_i32(a,uint32(S)+16)
fl=n5
bL=y
fm=fd
bM=z
goto ad
c9:n7= *_i32(a,uint32(bJ))
ff=n7
goto da
db:iS= *_i32(a,uint32(ff))
iT=1
if cY==0{w=iS
j=y
k=z
R=q
aG=iT
goto i
}
bK=fe
cZ=y
iU=0
c0=z
ds:n9=int32(*_u8(a,uint32(bK+8)))
if n9==12{goto dt
}
fg=bK
du:ob=int32(*_u8(a,uint32(fg)+9))
if ob&2!=0{goto dv
}
fj=cZ
fk=c0
dw:iV=iU-1
if iV!=cY{bK=bK+32
cZ=fj
iU=iV
c0=fk
goto ds
}
w=iS
j=fj
k=fk
R=q
aG=iT
goto i
dt:oa= *_i32(a,uint32(bK))
fg=oa
goto du
dv:oc= *_i32(a,uint32(fg))
if cZ==1022{goto dx
}
fh=cZ
fi=c0
dy: *_i32(a,uint32(fi+fh<<2)+8)=oc
fj=fh+1
fk=fi
goto dw
dx:od=Fn13212(m,c0)
a=m.M
oe=m.ExcPending
if oe!=0{goto a
}
fh=0
fi=od
goto dy
c6:iZ= *_i32(a,uint32(c1))
i0=1
if c2==0{w=iZ
j=bL
k=bM
R=q
aG=i0
goto i
}
c3=fn
i1=0
c4=bL
c5=bM
dz:og=int32(*_u8(a,uint32(c3)))
if og&2!=0{goto dA
}
fq=c4
fr=c5
dB:i2=i1-1
if i2!=c2{c3=c3+16
i1=i2
c4=fq
c5=fr
goto dz
}
w=iZ
j=fq
k=fr
R=q
aG=i0
goto i
dA:oh= *_i32(a,uint32(c3-9))
if c4==1022{goto dC
}
fo=c4
fp=c5
dD: *_i32(a,uint32(fp+fo<<2)+8)=oh
fq=fo+1
fr=fp
goto dB
dC:oi=Fn13212(m,c5)
a=m.M
oj=m.ExcPending
if oj!=0{goto a
}
fo=0
fp=oi
goto dD
cZ:fs= *_i32(a,uint32(r))
if fs==0{goto c1
}
i7=1021
i8=fs
i9=fs+4092
goto c0
bh: *(*int32)(unsafe.Add(a,_consts[27]))=jf
goto bi
z:kF=0
*_i64(a,uint32(d)+uint32(_consts[29]))=kF
*_i64(a,uint32(d)+uint32(_consts[30]))=kF
oZ=m.G0
db=oZ-16
m.G0=db
o0= *(*int32)(unsafe.Add(a,_consts[17]))
jx=Fn37745(m,o0,1,db+8)
a=m.M
if jx!=0{goto dE
}
*_i32(a,uint32(d)+uint32(_consts[31]))=0
kG= *_i64(a,uint32(db)+8)
kH=1000000000
kI=base.I64_div_u_s(kG,kH)
*_i64(a,uint32(d)+uint32(_consts[30]))=kI
p7=kG-kI*kH
*_u32(a,uint32(d)+uint32(_consts[29]))=uint32(p7)
dF:m.G0=db+16
o1=28093264
p8= *(*int64)(unsafe.Add(a,_consts[43]))
p9=int64(*_i32(a,uint32(d)+uint32(_consts[29])))
qa= *_i64(a,uint32(d)+uint32(_consts[30]))
*(*int64)(unsafe.Add(a,_consts[43]))=p8+(p9-p5+(qa-p6)*1000000000)
jy=1
o2=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if o2!=jy{e=d
bO=fu
dd=jc
aK=jy
fE=jd
aP=fZ
aL=je
goto s
}
o3= *(*int32)(unsafe.Add(a,_consts[24]))
Fn11415(m,o3)
a=m.M
o4=m.ExcPending
if o4!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[24]))=0
f0=0
*(*int64)(unsafe.Add(a,_consts[25]))=f0
*_i64(a,uint32(d)+uint32(_consts[29]))=f0
*_i64(a,uint32(d)+uint32(_consts[30]))=f0
o5=m.G0
dc=o5-16
m.G0=dc
o6= *(*int32)(unsafe.Add(a,_consts[17]))
jz=Fn37745(m,o6,1,dc+8)
a=m.M
if jz!=0{goto dG
}
*_i32(a,uint32(d)+uint32(_consts[31]))=0
kJ= *_i64(a,uint32(dc)+8)
kK=1000000000
kL=base.I64_div_u_s(kJ,kK)
*_i64(a,uint32(d)+uint32(_consts[30]))=kL
qb=kJ-kL*kK
*_u32(a,uint32(d)+uint32(_consts[29]))=uint32(qb)
dH:m.G0=dc+16
ds=d
k0=fZ
goto C
bj:if ah==1{goto z
}
on= *(*int32)(unsafe.Add(a,_consts[23]))
fv=4
jg=fu-1
c7=on
dI:jh=fv+c7
ji= *_i32(a,uint32(jh))
jj=3
if ji&jj!=jj{fw=c7
goto af
}
C=ji& -4
*_i32(a,uint32(jh))=C
jk= *_i32(a,uint32(C)+4)
if jk&256!=0{fw=c7
goto af
}
*_i32(a,uint32(C)+4)=jk|256
oo= *_i32(a,uint32(C))
*_i32(a,uint32(C))=oo+1
op= *_i32(a,uint32(C)+20)
oq= *_i32(a,uint32(op)+8)
m.T0[oq].(func(*base.Module,int32))(m,C)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
os= *_i32(a,uint32(C))
*_i32(a,uint32(C))=os-1
ot= *(*int32)(unsafe.Add(a,_consts[23]))
fw=ot
af:jl=jg-1
if jl!=0{fv=fv+4
jg=jl
c7=fw
goto dI
}
goto z
bk: *(*int32)(unsafe.Add(a,_consts[39]))=0
goto bl
ag:fy= *(*int32)(unsafe.Add(a,_consts[39]))
if fy!=0{goto dJ
}
fz=bN
dK:oJ=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if oJ==1{goto dL
}
fD=fz
dM: *(*int32)(unsafe.Add(a,_consts[40]))=ov
*(*int32)(unsafe.Add(a,_consts[39]))=fD
if bN!=0{goto e
}
if fD==0{goto e
}
da= *(*int32)(unsafe.Add(a,_consts[20]))
if da==0{goto e
}
jv= *_i32(a,uint32(da)+12)
if jv==0{goto e
}
oX=int32(*_u8(a,uint32(jv)))
if oX==1{goto e
}
jw= *_i32(a,uint32(da))
oY=int32(*_u8(a,uint32(jw)+24))
if oY==149{goto e
}
*(*int32)(unsafe.Add(a,_consts[40]))=jw
*_i32(a,uint32(da))=28089832
e:goto z
bm:ow=Fn13215(m)
a=m.M
ox=m.ExcPending
if ox!=0{goto a
}
jo=ow
goto ag
bn: *_i32(a,uint32(fx)+188)=jm
goto bo
dN:jo=aI
goto ag
bp: *(*int32)(unsafe.Add(a,_consts[35]))=fx
if jn&1!=0{goto dO
}
Fn13803(m,n+8)
a=m.M
oF=m.ExcPending
if oF!=0{goto a
}
dP:m.G0=n+32
goto dN
dO:oD= *_i32(a,uint32(n)+8)
Fn11965(m,oD)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
goto dP
dJ:if bN!=0{goto dQ
}
jp=fy
dR: *(*int32)(unsafe.Add(a,_consts[39]))=0
fz=jp
goto dK
dQ:Fn11962(m,fy,bN)
a=m.M
oH=m.ExcPending
if oH!=0{goto a
}
oI= *(*int32)(unsafe.Add(a,_consts[39]))
jp=oI
goto dR
dL:c8=fz
aJ=jo
dS:oK=28093280
oL= *(*int32)(unsafe.Add(a,_consts[36]))
jq=1
*(*int32)(unsafe.Add(a,_consts[36]))=oL+jq
oM= *_i32(a,uint32(aJ))
jr=oM-jq
*_i32(a,uint32(aJ))=jr
js=0
*(*int32)(unsafe.Add(a,_consts[38]))=js
if jr==js{goto dT
}
oO= *_i32(a,uint32(aJ)+4)
if oO&-1008!=0{goto ah
}
Fn13207(m,aJ)
a=m.M
oP=m.ExcPending
if oP!=0{goto a
}
ah:fA= *(*int32)(unsafe.Add(a,_consts[39]))
if fA==0{goto dU
}
if c8!=0{goto dV
}
jt=fA
dW: *(*int32)(unsafe.Add(a,_consts[39]))=0
c9=jt
dX:oS=Fn13215(m)
a=m.M
oT=m.ExcPending
if oT!=0{goto a
}
fB= *(*int32)(unsafe.Add(a,_consts[39]))
if fB==0{goto dY
}
if c9!=0{goto dZ
}
ju=fB
d0: *(*int32)(unsafe.Add(a,_consts[39]))=0
fC=ju
d1:oW=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if oW!=0{c8=fC
aJ=oS
goto dS
}
fD=fC
goto dM
dT:Fn13596(m,aJ)
a=m.M
oN=m.ExcPending
if oN!=0{goto a
}
goto ah
dU:c9=c8
goto dX
dV:Fn11962(m,fA,c8)
a=m.M
oQ=m.ExcPending
if oQ!=0{goto a
}
oR= *(*int32)(unsafe.Add(a,_consts[39]))
jt=oR
goto dW
dY:fC=c9
goto d1
dZ:Fn11962(m,fB,c9)
a=m.M
oU=m.ExcPending
if oU!=0{goto a
}
oV= *(*int32)(unsafe.Add(a,_consts[39]))
ju=oV
goto d0
dE: *(*int32)(unsafe.Add(a,_consts[27]))=jx
goto dF
dG: *(*int32)(unsafe.Add(a,_consts[27]))=jz
goto dH
aC:fF=jB
d2:jC= *_i32(a,uint32(fF)+4)
Fn11415(m,fF)
a=m.M
o9=m.ExcPending
if o9!=0{goto a
}
if jC!=0{fF=jC
goto d2
}
goto aD
aE: *(*int32)(unsafe.Add(a,_consts[27]))=jD
goto aF
aG:fG=4
jE=bO-1
d3:pc= *(*int32)(unsafe.Add(a,_consts[23]))
jF=pc+fG
jG= *_i32(a,uint32(jF))
if jG&3!=2{goto A
}
f=jG& -4
jH= *_i32(a,uint32(f)+4)
switch jH&15-7{case 0:goto d4
case 1:goto d5
default:}
A:jN=jE-1
if jN!=0{fG=fG+4
jE=jN
goto d3
}
jO=4
pp= *(*int32)(unsafe.Add(a,_consts[23]))
jP=pp+jO
df=jP
fI=jP
jQ=bO<<2-jO
d6:jR= *_i32(a,uint32(df))
if jR&3==2{goto d7
}
d8:fJ=4
jU=jQ-fJ
if jU!=0{df=df+fJ
fI=fI+fJ
jQ=jU
goto d6
}
goto aH
d4: *_i32(a,uint32(f)+4)=jH&-32|17
Fn13313(m,f)
a=m.M
po=m.ExcPending
if po!=0{goto a
}
goto A
d5:pd= *(*int32)(unsafe.Add(a,_consts[46]))
jI= *_i32(a,uint32(f)+8)
jJ=2
*_i32(a,uint32(pd+jI<<(uint(jJ)%32)))=f|1
pe= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=pe&-32|17
jK= *_i32(a,uint32(f)+20)
pf= *_i32(a,uint32(jK))
*_i32(a,uint32(jF))=f-pf|jJ
jL= *_i32(a,uint32(f)+4)
if jL&512==0{goto d9
}
fH=jI
ea:pl=28089760
pm= *(*int32)(unsafe.Add(a,_consts[47]))
*(*int32)(unsafe.Add(a,_consts[47]))=fH
pn= *(*int32)(unsafe.Add(a,_consts[46]))
jM=1
*_i32(a,uint32(pn+fH<<2))=pm<<(uint(jM)%32)|jM
goto A
d9: *_i32(a,uint32(f)+4)=jL|512
pg= *_i32(a,uint32(f))
*_i32(a,uint32(f))=pg+1
ph= *_i32(a,uint32(jK)+4)
m.T0[ph].(func(*base.Module,int32))(m,f)
a=m.M
pi=m.ExcPending
if pi!=0{goto a
}
pj= *_i32(a,uint32(f))
*_i32(a,uint32(f))=pj-1
pk= *_i32(a,uint32(f)+8)
fH=pk
goto ea
d7:pq=28093232
pr= *(*int32)(unsafe.Add(a,_consts[18]))
jS=1
*(*int32)(unsafe.Add(a,_consts[18]))=pr-jS
ps=28093216
pt= *(*int32)(unsafe.Add(a,_consts[22]))
jT=2
*_i32(a,uint32(df))=pt<<(uint(jT)%32)|jS
pu= *(*int32)(unsafe.Add(a,_consts[23]))
*(*int32)(unsafe.Add(a,_consts[22]))=(fI-pu)>>(uint(jT)%32)
Fn11415(m,jR&-4)
a=m.M
pv=m.ExcPending
if pv!=0{goto a
}
goto d8
aI: *(*int32)(unsafe.Add(a,_consts[27]))=jV
goto aJ
aK:bR=0
dk=e
dl=aK
dm=dh
dv=aP
dn=aL
goto m
aO:fP=j4
fQ=bQ
goto aS
aP:j5=fO&524287|524288
goto aQ
aA:fV=j9
eb:ka= *_i32(a,uint32(fV)+4)
Fn11415(m,fV)
a=m.M
pF=m.ExcPending
if pF!=0{goto a
}
if ka!=0{fV=ka
goto eb
}
goto aB
ar:bS=kc
ec:aM= *_i32(a,uint32(bS)+12)
if aM==0{goto q
}
pK=int32(*_u8(a,uint32(aM)))
if pK==1{goto q
}
pL= *_i32(a,uint32(bS))
pM= *_i32(a,uint32(aM)+68)
kd=base.I32_div_s(pL-pM,int32(28))
ke= *_i32(a,uint32(aM)+88)
if ke==0{goto q
}
kf=0
fW=kf
kg=kf
aN=ke
ed:pN= *_i32(a,uint32(aM)+96)
fX=pN+fW
pO= *_i32(a,uint32(fX+4))
if uint32(kd)<uint32(pO){goto q
}
pP= *_i32(a,uint32(fX+8))
if uint32(pP)<=uint32(kd){ak=aN
goto k
}
kh= *_i32(a,uint32(fX))
if kh&6!=0{ak=aN
goto k
}
ki=bS+kh&-8
pQ=int32(*_u8(a,uint32(ki)+9))
if pQ&2==0{ak=aN
goto k
}
dq= *_i32(a,uint32(ki))
kj= *_i32(a,uint32(dq)+4)
if kj==26{goto ee
}
kl=dq
km=kj
ef:if km&-1008!=0{ak=aN
goto k
}
Fn13207(m,kl)
a=m.M
pT=m.ExcPending
if pT!=0{goto a
}
pU= *_i32(a,uint32(aM)+88)
ak=pU
k:kn=kg+1
if uint32(kn)<uint32(ak){fW=fW+12
kg=kn
aN=ak
goto ed
}
q:ko= *_i32(a,uint32(bS)+32)
if ko!=0{bS=ko
goto ec
}
goto as
ee:pR=int32(*_u8(a,uint32(dq)+17))
if pR&2==0{ak=aN
goto k
}
kk= *_i32(a,uint32(dq)+8)
pS= *_i32(a,uint32(kk)+4)
kl=kk
km=pS
goto ef
at: *(*int32)(unsafe.Add(a,_consts[27]))=kq
goto au
}
func Fn14819(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var dM,qU,a6,hv,an,a7,hw,dN,hx,qV,dO,hy,qW,hz,hA,hB int32
var dP,hC,qX,hD,qY,bZ,hE,qZ,I,u,q0,dQ,J,dR,hF,dS int32
var hG,q1,hH,hI,hJ,q2,q3,q4,dT,b0,Q,ao,a8,dU,ap,hK int32
var hL,q5,hM,q6,q7,q8,dV,b1,R,a9,ba,dW,hN,hO,q9,hP int32
var ra,j,bb,rb,b2,hQ,rc,b3,aq,dX,b4,dY,b,ar,B,g int32
var as,S,l,i,o,d,k,v,at,au,D,T,K,U,V,W int32
var hR,hS,hT,hU,rd,re,dZ,h,bc,hV,d0,rf,hW,rg,hX,hY int32
var hZ,h0,d1,rh,h1,ri,h2,h3,h4,d2,b5,h5,h6,d3,rj,h7 int32
var rk,h8,h9,d4,b6,ia,d5,b7,ib,ic,id,ie,d6,b8,b9,rl int32
var d7,ig,rm,d8,rn,ih,ro,rp,ii,rq,rr,ij,rs,ca,ik,rt int32
var il,ru,rv,im,rw,cb,in,rx,io,ry,rz,ip,rA,cc,iq,rB int32
var ir,rC,is,rD,it,rE,bd,iu,t,cd,av,d9,ea,eb,ce,cf int32
var rF,ec,iv,rG,ed,rH,iw,rI,rJ,ix,rK,rL,iy,rM,iz,cg int32
var iA,rN,iB,rO,rP,iC,rQ,iD,ch,iE,rR,iF,rS,rT,iG,rU int32
var iH,ci,iI,rV,iJ,rW,rX,iK,rY,aw,rZ,cj,ee,ef,w,r0 int32
var r1,r2,r3,r4,r5,r6,r7,iL,iM,iN,iO,eg,e,ck,X,eh int32
var iP,r8,ei,iQ,iR,r9,iS,ej,cl,sa,iT,ek,sb,z,sc,el int32
var sd,se,sf,sg,sh,si,sj,be,em,iU,iV,iW,en,cm,iX,iY int32
var iZ,i0,i1,ax,bf,sk,sl,i2,ay,eo,sm,sn,i3,ep,i4,bg int32
var cn,az,i5,so,sp,sq,sr,i6,i7,aA,ss,st,su,aB,sv,c int32
var sw,sx,eq,sy,sz,i8,er,i9,es,et,L,E,Y,Z,aa,C int32
var eu,ab,ac,ja,jb,n,co,f,aC,sA,sB,ev,sC,jc,sD,jd int32
var je,ew,jf,cp,sE,jg,jh,ji,cq,jj,ex,aD,jk,jl,jm,jn int32
var ey,ez,eA,cr,eB,jo,jp,eC,eD,jq,jr,eE,js,jt,ju,sF int32
var aE,cs,aF,ct,jv,jw,cu,jx,sG,sH,sI,sJ,eF,jy,eG,jz int32
var jA,jB,sK,sL,jC,jD,sM,jE,ad,jF,cv,eH,jG,eI,sN,jH int32
var sO,jI,jJ,jK,eJ,jL,cw,sP,jM,jN,jO,cx,jP,eK,aG,jQ int32
var jR,jS,jT,eL,eM,eN,eO,eP,jU,jV,eQ,eR,jW,jX,jY,jZ int32
var sQ,j0,j1,cy,eS,eT,j2,eU,cz,cA,j3,j4,j5,j6,sR,sS int32
var j7,j8,j9,sT,sU,eV,eW,ka,eX,kb,kc,kd,ke,sV,sW,kf int32
var eY,kg,sX,bh,bi,kh,eZ,e0,ki,e1,kj,kk,kl,km,kn,e2 int32
var ko,kp,kq,e3,e4,e5,kr,sY,ks,kt,ku,kv,cB,e6,kw,e7 int32
var sZ,kx,s0,ky,kz,kA,e8,kB,cC,s1,kC,kD,kE,cD,kF,e9 int32
var aH,kG,kH,kI,kJ,fa,fb,fc,fd,fe,kK,kL,ff,fg,kM,kN int32
var kO,kP,s2,kQ,kR,cE,cF,fh,kS,fi,cG,cH,kT,kU,kV,kW int32
var s3,s4,kX,kY,kZ,s5,s6,fj,fk,k0,fl,k1,k2,k3,k4,s7 int32
var s8,k5,fm,k6,s9,bj,bk,k7,fn,fo,k8,fp,k9,la,lb,lc int32
var ld,fq,le,lf,lg,fr,fs,ft,lh,ta,tb,li,lj,lk,ll,cI int32
var fu,lm,fv,tc,ln,td,lo,lp,lq,fw,lr,cJ,te,ls,lt,lu int32
var cK,lv,fx,aI,lw,lx,ly,lz,fy,fz,fA,fB,fC,lA,lB,fD int32
var fE,lC,lD,lE,lF,tf,lG,lH,cL,cM,fF,lI,fG,cN,cO,lJ int32
var lK,lL,lM,tg,th,lN,lO,lP,ti,tj,fH,fI,lQ,fJ,lR,lS int32
var lT,lU,tk,tl,lV,fK,lW,tm,bl,bm,lX,fL,fM,lY,fN,lZ int32
var l6,l7,l8,l9,fO,ma,mb,mc,fP,fQ,fR,md,tn,to,me,mf int32
var mg,fS,tp,cP,tq,fT,bn,mh,fU,mi,mj,mk,ml,mm,mn,r int32
var ae,bo,aJ,aK,aL,aM,aN,aO,fV,fW,mo,cQ,mp,mq,mr,tr int32
var cR,ms,mt,fX,ts,mu,mv,fY,mw,x,mx,aP,my,mz,cS,aQ int32
var mA,cT,cU,mB,mC,fZ,tt,mD,mE,f0,tu,mF,mG,mH,f1,f2 int32
var mI,mJ,mK,mL,f3,tv,mM,mN,cV,mO,mP,cW,cX,mQ,mR,mS int32
var mT,mU,tw,mV,mW,mX,mY,mZ,tx,m0,m1,m2,f4,f5,m3,m4 int32
var f6,m5,m6,m7,ty,m8,m9,na,bp,nb,tz,nc,tA,nd,bq,cY int32
var cZ,c0,c1,c2,c3,c4,c5,ne,nf,ng,nh,ni,nj,nk,nl,nm int32
var nn,no,f7,np,F,br,aR,c6,f8,nq,nr,ns,nt,bs,nu,f9 int32
var nv,nw,ga,nx,c7,c8,ny,nz,nA,nB,nC,tB,nD,nE,nF,nG int32
var nH,tC,nI,nJ,nK,gb,gc,nL,nM,gd,nN,nO,nP,tD,nQ,nR int32
var ge,bt,nS,tE,gf,nT,nU,nV,tF,c9,da,db,dc,bu,N,bv int32
var gg,gh,tG,tH,tI,nW,dd,de,nX,tJ,nY,tK,tL,tM,tN,tO int32
var tP,gi,bw,aS,gj,df,gk,tQ,nZ,n0,gl,gm,tR,n1,gn,gp int32
var n2,n3,n4,n5,n6,n7,tS,gq,s,n8,n9,oa,ob,dg,tT,tU int32
var dh,oc,tV,tW,gr,tX,od,tY,tZ,gs,t0,t1,t2,t3,oe,af int32
var bx,of,t4,t5,t6,og,oh,oi,t7,by,oj,aT,ok,ol,om,gt int32
var on,t8,t9,ua,oo,di,op,oq,or,ub,uc,ag,ud,ue,bz,os int32
var uf,gu,gv,dj,ot,bA,ug,gw,uh,ou,ov,ui,gx,uj,ow,dk int32
var ox,gy,oy,uk,gz,ul,oz,dl,um,gA,oA,gB,gC,gD,dm,gE int32
var oB,aU,aV,gF,gG,oC,oD,oE,dn,bB,oF,un,gH,uo,oG,oH int32
var up,gI,uq,oI,do,oJ,oK,gJ,ur,gK,us,oL,gL,oM,oN,dp int32
var oO,bC,ut,oP,oQ,uu,oR,oS,uv,oT,oU,uw,oV,dq,oW,oX int32
var gM,oY,ux,oZ,o0,uy,o1,gN,gO,o2,G,gP,dr,uz,uA,o3 int32
var ds,gQ,gR,o4,dt,bD,uB,gS,uC,o5,o6,uD,gT,uE,o7,du int32
var o8,o9,gU,uF,gV,uG,pa,dv,uH,uI,pb,uJ,pc,gW,dw,pd int32
var gX,uK,gY,gZ,g0,pe,pf,dx,bE,uL,g1,uM,pg,ph,uN,g2 int32
var uO,pi,dy,pj,pk,g3,uP,g4,uQ,pl,dz,uR,uS,uT,uU,g5 int32
var pm,bF,uV,pn,po,pp,uW,ah,pq,g6,pr,g7,uX,ps,ai,g8 int32
var dA,pt,pu,g9,ha,pv,uY,hb,uZ,u0,u1,pw,u2,A,u3,u4 int32
var u5,u6,u7,H,bG,aW,px,hc,hd,dB,py,pz,pA,pB,pC,bH int32
var pD,pE,u8,pF,dC,O,u9,pG,pH,va,he,vb,pI,pJ,hf,hg int32
var pK,pL,pM,pN,pO,pP,pQ,hh,pR,hi,hj,pS,vc,vd,ve,vf int32
var aX,pT,pU,pV,pW,aj,vg,vh,bI,hk,pX,pY,pZ,hl,dD,p0 int32
var p1,p2,p3,p4,aY,bJ,vi,vj,p5,aZ,hm,vk,vl,p6,hn,p7 int32
var bK,dE,a0,p8,vm,vn,vo,vp,p9,qa,a1,vq,bL,qb,vr,bM int32
var a2,dF,vs,vt,ho,vu,y,ak,bN,a3,a4,al,am,bO,bP,bQ int32
var bR,a5,bS,bT,bU,bV,bW,bX,hp,qc,hq,hr,qd,qe,p,q int32
var vv,P,vw,vx,vy,vz,vA,dG,dH,dI,vB,vC,vD,vE,vF,vG int64
var vH,vI,vJ,vK,qf,qg,qh,qi,vL,dJ,dK,dL,qj,vM,qk,vN int64
var ql,vO,qm,hs,qn,vP,vQ,qo,qp,qq,qr,vR,vS,qs,qt,qu int64
var qv,qw,vT,qx,vU,qy,qz,qA,vV,vW,qB,qC,ht,qD,qE,vX int64
var qF,vY,qG,qH,qI,vZ,v0,qJ,qK,hu,qL,qM,qN,v1,v2,qO int64
var qP,qQ,v3,v4,v5,qR,bY,v6,v7,v8,v9,wa,wb,wc,wd,we int64
var wf,wg,wh,wi,wj,wk,wl,wm,wn,wo,wp,qS,wq,qT int64
_,_,_=sQ,s2,tf
dM=0
qU=m.G0
a6=qU-32
m.G0=a6
hv= *_i32(a,uint32(l0))
if hv==dM{goto ag
}
if hv==1{goto ah
}
dR=l1
hF=l2
dS=dM
ai:if l4==0{goto aj
}
hG=l0+2160
q1= *_i32(a,uint32(l0)+2264)
hH=0
hI= *_i32(a,uint32(l0)+2160)
hJ=base.B2i32(q1!=hH)|base.B2i32(l3!=hI)
if hJ==hH{goto ak
}
dT= *_i32(a,uint32(l0)+2172)
*_i32(a,uint32(l0)+2176)=dT
b0= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2168)=b0
Q=hI-b0
*_i32(a,uint32(l0)+2172)=Q
*_i32(a,uint32(l0)+2164)=l3-Q
if 7<uint32(Q-dT){ao=Q
a8=b0
dU=dT
goto L
}
*_i32(a,uint32(l0)+2176)=Q
ao=Q
a8=b0
dU=Q
L:ap=l3+l4
*_i32(a,uint32(hG))=ap
if uint32(ap)<=uint32(a8+dU){goto M
}
if uint32(ao+a8)<=uint32(l3){goto M
}
hK=ap-a8
if uint32(hK)<uint32(ao){goto al
}
hL=ao
am: *_i32(a,uint32(l0)+2176)=hL
M:if hJ!=0{goto an
}
ao:q5= *_i32(a,uint32(l0)+272)
if q5!=1{goto t
}
hM= *_i32(a,uint32(l0)+808)
if hM==l3{goto ap
}
dV= *_i32(a,uint32(l0)+820)
*_i32(a,uint32(l0)+824)=dV
b1= *_i32(a,uint32(l0)+812)
*_i32(a,uint32(l0)+816)=b1
R=hM-b1
*_i32(a,uint32(l0)+820)=R
*_i32(a,uint32(l0)+812)=l3-R
if 7<uint32(R-dV){a9=R
ba=b1
dW=dV
goto N
}
*_i32(a,uint32(l0)+824)=R
a9=R
ba=b1
dW=R
N: *_i32(a,uint32(l0)+808)=ap
if uint32(ap)<=uint32(ba+dW){goto t
}
if uint32(a9+ba)<=uint32(l3){goto t
}
hN=ap-ba
if uint32(hN)<uint32(a9){goto aq
}
hO=a9
ar: *_i32(a,uint32(l0)+824)=hO
t:vw= *_i64(a,uint32(l0)+624)
vx= *_i64(a,uint32(l0)+616)
q9= *_i32(a,uint32(l0)+192)
hP= *_i32(a,uint32(l0)+600)
ra= *_i32(a,uint32(l0)+224)
if ra!=0{goto as
}
at:b=l0
ar=dR
B=hF
g=l3
as=l4
S=l5
l=dR
i=a6
o=l0+2628
d=l0+2672
hs=vx-vw
k=l0+764
v=hP
at=l4
au=dS
D=int32(1)<<(uint(q9)%32)
T=hG
K=l0+2716
U=l0+188
V=l0+556
W=base.B2i32(uint32(hP)<131072)
au:hR=0
if base.B2i32(W==hR)&base.B2i32(131071<uint32(at))==hR{goto av
}
hT=131072
if hs<3{e=hT
goto j
}
hU= *_i32(a,uint32(b)+320)
switch hU{case 0:goto aw
case 1:e=hT
goto j
default:}
dZ=hU-2
ax:h= *_i32(a,uint32(b)+2384)
bc=0
if dZ==bc{goto ay
}
base.MemoryFill(m,h,int32(0),int32(8200))
ie=1
d6=dZ-ie
switch d6-ie{case 0:goto az
case 1:goto aA
case 2:goto aB
default:}
base.MemoryFill(m,h,int32(0),int32(1024))
b8=bc
aC:b9=b8+g
rl=int32(*_u8(a,uint32(b9)))
d7=2
ig=h+rl<<(uint(d7)%32)
rm= *_i32(a,uint32(ig))
d8=1
*_i32(a,uint32(ig))=rm+d8
rn=int32(*_u8(a,uint32(b9+43)))
ih=h+rn<<(uint(d7)%32)
ro= *_i32(a,uint32(ih))
*_i32(a,uint32(ih))=ro+d8
rp=int32(*_u8(a,uint32(b9+86)))
ii=h+rp<<(uint(d7)%32)
rq= *_i32(a,uint32(ii))
*_i32(a,uint32(ii))=rq+d8
if 8061<uint32(b8){bd=190
goto k
}
rr=int32(*_u8(a,uint32(b9+129)))
ij=h+rr<<2
rs= *_i32(a,uint32(ij))
*_i32(a,uint32(ij))=rs+1
b8=b8+172
goto aC
a:m.G0=q+32
return p
ag:p= -60
q=a6
goto a
ah:vv= *_i64(a,uint32(l0)+608)
P=vv-1
an= *_i32(a,uint32(l0)+548)
a7=l0+188
hw= *_i32(a,uint32(a7)+32)
if hw!=0{goto aD
}
dN=dM
aE:if uint32(l2)<18{dQ= -70
goto u
}
hx=0
qV= *_i32(a,uint32(a7)+40)
if qV!=0{goto aF
}
dO=base.B2i32(an!=hx)+base.B2i32(255<uint32(an))+base.B2i32(65535<uint32(an))
aG:hy=0
qW= *_i32(a,uint32(a7)+36)
if hy<qW{goto aH
}
hz=hy
aI:hA=0
hB= *_i32(a,uint32(a7)+4)
dP=base.B2i32(hw!=hA)&base.B2i32(uint64(P)<=uint64(base.I64_extend_i32_u(int32(1)<<(uint(hB)%32))))
if dP!=0{goto aJ
}
hC=hA
aK:qX=dO+hz|hC|dN<<6
hD=0
qY= *_i32(a,uint32(a7))
if qY==hD{goto aL
}
bZ=hD
aM: *_u8(a,uint32(l1+bZ))=uint8(qX)
hE=bZ|1
if dP==0{goto aN
}
I=hE
aO:switch dO-1{case 0:goto aP
case 1:goto aQ
case 2:goto aR
default:u=I
}
v:switch dN-1{case 0:goto aS
case 1:goto aT
case 2:goto aU
default:}
if dP==0{dQ=u
goto u
}
*_u8(a,uint32(l1+u))=uint8(P)
J=u+1
w:if 4294967176<uint32(J){goto aV
}
*_i32(a,uint32(l0))=2
dR=l1+J
hF=l2-J
dS=J
goto ai
aD:dN=base.B2i32(255<uint64(P))+base.B2i32(65791<uint64(P))+base.B2i32(4294967294<uint64(P))
goto aE
u:J=dQ
goto w
aF:dO=hx
goto aG
aH:hz=4
goto aI
aJ:hC=32
goto aK
aL: *_i32(a,uint32(l1))= -47205080
bZ=4
goto aM
aN:qZ=hB<<3-80
*_u8(a,uint32(l1+hE))=uint8(qZ)
I=bZ|2
goto aO
aR: *_i32(a,uint32(l1+I))=an
u=I+4
goto v
aQ: *_u16(a,uint32(l1+I))=uint16(an)
u=I+2
goto v
aP: *_u8(a,uint32(l1+I))=uint8(an)
u=I+1
goto v
aU: *_i64(a,uint32(l1+u))=P
dQ=u+8
goto u
aT: *_u32(a,uint32(l1+u))=uint32(P)
J=u+4
goto w
aS:q0=base.I32_wrap_i64(P)-256
*_u16(a,uint32(l1+u))=uint16(q0)
J=u+2
goto w
aV:p=J
q=a6
goto a
aj:p=dS
q=a6
goto a
ak:q2= *_i32(a,uint32(l0)+2172)
q3= *_i32(a,uint32(l0)+2176)
q4= *_i32(a,uint32(l0)+2168)
ao=q2
a8=q4
dU=q3
goto L
al:hL=hK
goto am
an: *_i32(a,uint32(l0)+2188)=ao
*_i32(a,uint32(l0)+2264)=0
goto ao
ap:q6= *_i32(a,uint32(l0)+820)
q7= *_i32(a,uint32(l0)+824)
q8= *_i32(a,uint32(l0)+816)
a9=q6
ba=q8
dW=q7
goto N
aq:hO=hN
goto ar
as:j=l0+632
if l3==0{goto x
}
vy= *_i64(a,uint32(j))
*_i64(a,uint32(j))=vy+base.I64_extend_i32_u(l4)
bb= *_i32(a,uint32(j)+72)
if uint32(bb+l4)<=31{goto aW
}
b2=l3+l4
if bb!=0{goto aX
}
b3=l3
aY:if uint32(b3+32)<=uint32(b2){goto aZ
}
b4=b3
a0:if uint32(b2)<=uint32(b4){goto x
}
dY=b2-b4
if dY!=0{goto a1
}
a2: *_i32(a,uint32(j)+72)=dY
x:goto at
aW:if l4!=0{goto a3
}
a4:rb= *_i32(a,uint32(j)+72)
*_i32(a,uint32(j)+72)=rb+l4
goto x
a3:base.MemoryCopy(m,j+bb+40,l3,l4)
goto a4
aX:hQ=32-bb
if hQ!=0{goto a5
}
a6:rc= *_i32(a,uint32(j)+72)
*_i32(a,uint32(j)+72)=0
vz= *_i64(a,uint32(j)+8)
vA= *_i64(a,uint32(j)+40)
dG= -4417276706812531889
dH=31
dI= -7046029288634856825
*_i64(a,uint32(j)+8)=base.I64_rotl(vz+vA*dG,dH)*dI
vB= *_i64(a,uint32(j)+16)
vC= *_i64(a,uint32(j)+48)
*_i64(a,uint32(j)+16)=base.I64_rotl(vB+vC*dG,dH)*dI
vD= *_i64(a,uint32(j)+24)
vE= *_i64(a,uint32(j)+56)
*_i64(a,uint32(j)+24)=base.I64_rotl(vD+vE*dG,dH)*dI
vF= *_i64(a,uint32(j)+32)
vG= *_i64(a,uint32(j)+64)
*_i64(a,uint32(j)+32)=base.I64_rotl(vF+vG*dG,dH)*dI
b3=l3-rc+32
goto aY
a5:base.MemoryCopy(m,l0+672+bb,l3,hQ)
goto a6
aZ:vH= *_i64(a,uint32(j)+32)
vI= *_i64(a,uint32(j)+24)
vJ= *_i64(a,uint32(j)+16)
vK= *_i64(a,uint32(j)+8)
aq=b3
qf=vH
qg=vI
qh=vJ
qi=vK
a7:vL= *_i64(a,uint32(aq))
dJ= -4417276706812531889
dK=31
dL= -7046029288634856825
qj=base.I64_rotl(vL*dJ+qi,dK)*dL
*_i64(a,uint32(j)+8)=qj
vM= *_i64(a,uint32(aq+8))
qk=base.I64_rotl(vM*dJ+qh,dK)*dL
*_i64(a,uint32(j)+16)=qk
vN= *_i64(a,uint32(aq+16))
ql=base.I64_rotl(vN*dJ+qg,dK)*dL
*_i64(a,uint32(j)+24)=ql
vO= *_i64(a,uint32(aq+24))
qm=base.I64_rotl(vO*dJ+qf,dK)*dL
*_i64(a,uint32(j)+32)=qm
dX=aq+32
if uint32(dX)<=uint32(b2-32){aq=dX
qf=qm
qg=ql
qh=qk
qi=qj
goto a7
}
b4=dX
goto a0
a1:base.MemoryCopy(m,l0+672,b4,dY)
goto a2
a8:if a4==0{goto O
}
if uint32(hp)<=uint32(ak){goto O
}
*_i32(a,uint32(y))=3
O:hq=hp-ak
if 4294967176<uint32(hq){p=hq
q=am
goto a
}
wp= *_i64(a,uint32(y)+616)
qS=wp+base.I64_extend_i32_u(a3)
*_i64(a,uint32(y)+616)=qS
wq= *_i64(a,uint32(y)+624)
hr=hq+a5
*_i64(a,uint32(y)+624)=wq+base.I64_extend_i32_u(hr)
qT= *_i64(a,uint32(y)+608)
if uint64(qT)<uint64(qS+1){goto a9
}
qd=hr
ba:if qT!=0{goto bb
}
qe=hr
bc:p=qe
q=am
goto a
j:ck= -70
if uint32(B)<6{p=ck
q=i
goto a
}
X=e+g
Fn14820(m,T,V,U,g,X)
a=m.M
eh= *_i32(a,uint32(b)+2184)
iP= *_i32(a,uint32(b)+2164)
if uint32(X-iP)<=uint32(eh+D){goto bd
}
be:ei=0
*_i32(a,uint32(b)+2340)=ei
*_i32(a,uint32(b)+2184)=ei
iQ=ei
bf:iR=g-iP
if uint32(iR)<=uint32(iQ+D){goto bg
}
iS= *_i32(a,uint32(b)+2176)
ej=iR-D
if uint32(iS)<uint32(ej){goto bh
}
cl=iS
bi:sa= *_i32(a,uint32(b)+2172)
if uint32(sa)<uint32(cl){goto bj
}
bk:iT=0
*_i32(a,uint32(b)+2340)=iT
*_i32(a,uint32(b)+2184)=iT
ek=cl
bl:sb= *_i32(a,uint32(b)+2188)
if uint32(sb)<uint32(ek){goto bm
}
bn:if e==at{goto bo
}
z=0
bp:sc= *_i32(a,uint32(b)+240)
if sc!=0{goto bq
}
tW= *_i32(a,uint32(b)+316)
if tW==1{goto br
}
pq=3
g6=l+pq
pr=B-pq
g7=Fn14821(m,b,g,e)
a=m.M
uX=m.ExcPending
if uX!=0{goto y
}
if 4294967176<uint32(g7){bM=g7
goto l
}
ps= *_i32(a,uint32(b)+740)
if g7==1{goto bs
}
ai=b+764
g8= *_i32(a,uint32(b)+2152)
if ps!=0{goto bt
}
hj=0
pS= *_i32(a,uint32(b)+772)
vc= *_i32(a,uint32(b)+776)
vd= *_i32(a,uint32(b)+2156)
ve= *_i32(a,uint32(b)+2384)
vf= *_i32(a,uint32(b)+2388)
aX=Fn14830(m,g6,pr,pS,vc-pS,ai,g8,vd,b+188,ve,vf)
a=m.M
if aX==hj{aj=hj
goto z
}
if base.B2i32(aX== -70)&base.B2i32(uint32(e)<=uint32(pr))!=0{aj=hj
goto z
}
if 4294967176<uint32(aX){goto bu
}
pT=7
pU= *_i32(a,uint32(b)+216)
if uint32(pU)<=uint32(pT){goto bv
}
pV=pU
bw:if uint32(aX)<uint32(e-int32(uint32(e)>>(uint(pV-1)%32))-2){goto bx
}
pW=0
by:aj=pW
z:vg= *_i32(a,uint32(b)+756)
if vg!=0{goto A
}
if 24<uint32(aj){goto A
}
if e==1{goto P
}
vh=int32(*_u8(a,uint32(g)))
bI=e&15
if bI!=0{goto bz
}
bK=0
bA:if uint32(e)<16{goto P
}
dE=vh*16843009
a0=g+bI
p8=e& -16
bB:vm= *_i32(a,uint32(a0))
if vm!=dE{a1=bK
goto d
}
vn= *_i32(a,uint32(a0+4))
if vn!=dE{a1=bK
goto d
}
vo= *_i32(a,uint32(a0+8))
if vo!=dE{a1=bK
goto d
}
vp= *_i32(a,uint32(a0+12))
if vp!=dE{a1=bK
goto d
}
p9=16
qa=p8-p9
if qa!=0{a0=a0+p9
p8=qa
goto bB
}
P:a1=1
d:if a1==0{goto A
}
vq=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(g6))=uint8(vq)
bL=1
B:qb= *_i32(a,uint32(b)+2152)
vr= *_i32(a,uint32(qb)+uint32(_consts[48]))
if vr!=2{bM=bL
goto l
}
*_i32(a,uint32(qb)+uint32(_consts[48]))=1
bM=bL
l:a2=bM
bC:if 4294967176<uint32(a2){goto bD
}
switch a2{case 0:goto bE
case 1:goto bF
default:}
ho=a2<<3|z|4
bG: *_u16(a,uint32(l))=uint16(ho)
vu=int32(uint32(ho)>>16)
*_u8(a,uint32(l)+2)=uint8(vu)
y=b
ak=ar
bN=X
a3=as
a4=S
al=a2+3
am=i
bO=o
bP=d
bQ=k
bR=v
a5=au
bS=D
bT=T
bU=K
bV=U
bW=V
bX=W
m: *_i32(a,uint32(y)+756)=0
hp=al+l
qc=at-e
if qc!=0{b=y
ar=ak
B=B-al
g=bN
as=a3
S=a4
l=hp
i=am
o=bO
d=bP
hs=hs+base.I64_extend_i32_u(e)-base.I64_extend_i32_u(al)
k=bQ
v=bR
at=qc
au=a5
D=bS
T=bT
K=bU
U=bV
V=bW
W=bX
goto au
}
goto a8
av:if uint32(at)<uint32(v){goto bH
}
hS=v
bI:e=hS
goto j
bH:hS=at
goto bI
aw:rd= *_i32(a,uint32(b)+216)
re= *_i32(a,uint32(rd<<2)+uint32(_consts[49]))
dZ=re
goto ax
C:e=eg
goto j
D:eg=v
goto C
ay:hV=0
base.MemoryFill(m,h,hV,int32(8200))
d0=g
bJ:rf=int32(*_u8(a,uint32(d0)))
hW=h+rf<<2
rg= *_i32(a,uint32(hW))
hX=1
*_i32(a,uint32(hW))=rg+hX
hY=d0+hX
if uint32(hY)<uint32(g+512){d0=hY
goto bJ
}
hZ=512
h0=g+v-hZ
d1=h0
bK:rh=int32(*_u8(a,uint32(d1)))
h1=h+4100+rh<<2
ri= *_i32(a,uint32(h1))
h2=1
*_i32(a,uint32(h1))=ri+h2
h3=d1+h2
if uint32(h3)<uint32(h0+hZ){d1=h3
goto bK
}
h4=512
*_i32(a,uint32(h)+uint32(_consts[50]))=h4
*_i32(a,uint32(h)+uint32(_consts[51]))=h4
d2=hV
qn=0
bL:b5=h+d2
vP=int64(*_u32(a,uint32(b5+4)))
vQ=int64(*_u32(a,uint32(b5)+uint32(_consts[30])))
qo=9
qp=(vP-vQ)<<(uint(qo)%64)
qq=63
qr=qp>>(uint(qq)%64)
vR=int64(*_u32(a,uint32(b5)))
vS=int64(*_u32(a,uint32(b5)+uint32(_consts[52])))
qs=(vR-vS)<<(uint(qo)%64)
qt=qs>>(uint(qq)%64)
qu=qp^qr-qr+(qs^qt-qt+qn)
h5=d2+8
if h5!=1024{d2=h5
qn=qu
goto bL
}
if uint64(qu)<229376{goto D
}
h6=g+int32(uint32(v)>>1)-256
d3=h6
bM:rj=int32(*_u8(a,uint32(d3)))
h7=h+2048+rj<<2
rk= *_i32(a,uint32(h7))
h8=1
*_i32(a,uint32(h7))=rk+h8
h9=d3+h8
if uint32(h9)<uint32(h6+512){d3=h9
goto bM
}
*_i32(a,uint32(h)+uint32(_consts[53]))=512
qv=int64(*_u32(a,uint32(h)+uint32(_consts[50])))
d4=0
qw=0
bN:b6=h+d4
vT=int64(*_u32(a,uint32(b6+4)))
qx=9
vU=int64(*_u32(a,uint32(b6+2052)))
qy=vT<<(uint(qx)%64)-vU*qv
qz=63
qA=qy>>(uint(qz)%64)
vV=int64(*_u32(a,uint32(b6)))
vW=int64(*_u32(a,uint32(b6+2048)))
qB=vV<<(uint(qx)%64)-vW*qv
qC=qB>>(uint(qz)%64)
ht=qy^qA-qA+(qB^qC-qC+qw)
ia=d4+8
if ia!=1024{d4=ia
qw=ht
goto bN
}
qD=int64(*_u32(a,uint32(h)+uint32(_consts[51])))
d5=2048
qE=0
bO:b7=h+d5
vX=int64(*_u32(a,uint32(b7+2056)))
qF=9
vY=int64(*_u32(a,uint32(b7+4)))
qG=vX<<(uint(qF)%64)-vY*qD
qH=63
qI=qG>>(uint(qH)%64)
vZ=int64(*_u32(a,uint32(b7+2052)))
v0=int64(*_u32(a,uint32(b7)))
qJ=vZ<<(uint(qF)%64)-v0*qD
qK=qJ>>(uint(qH)%64)
hu=qG^qI-qI+(qJ^qK-qK+qE)
ib=d5+8
if ib!=3072{d5=ib
qE=hu
goto bO
}
if uint64(hu)<uint64(ht){goto bP
}
ic=98304
bQ:if uint64(ht-hu+87380)<174761{goto bR
}
id=ic
bS:eg=id
goto C
bP:ic=32768
goto bQ
bR:id=65536
goto bS
k: *_i32(a,uint32(h)+uint32(_consts[50]))=bd
iu=v+ -8192
if uint32(iu)<8192{goto D
}
t=h+4100
cd=3
av=g
d9=8192
ea=bd
bT:switch d6-1{case 0:goto bU
case 1:goto bV
case 2:goto bW
default:}
eb=0
base.MemoryFill(m,t,eb,int32(1024))
*_i32(a,uint32(h)+uint32(_consts[51]))=eb
ce=eb
bX:cf=ce+av
rF=int32(*_u8(a,uint32(cf- -8192)))
ec=2
iv=t+rF<<(uint(ec)%32)
rG= *_i32(a,uint32(iv))
ed=1
*_i32(a,uint32(iv))=rG+ed
rH=int32(*_u8(a,uint32(cf)+uint32(_consts[54])))
iw=t+rH<<(uint(ec)%32)
rI= *_i32(a,uint32(iw))
*_i32(a,uint32(iw))=rI+ed
rJ=int32(*_u8(a,uint32(cf)+uint32(_consts[55])))
ix=t+rJ<<(uint(ec)%32)
rK= *_i32(a,uint32(ix))
*_i32(a,uint32(ix))=rK+ed
if 8061<uint32(ce){aw=190
goto n
}
rL=int32(*_u8(a,uint32(cf)+uint32(_consts[56])))
iy=t+rL<<2
rM= *_i32(a,uint32(iy))
*_i32(a,uint32(iy))=rM+1
ce=ce+172
goto bX
aB:base.MemoryFill(m,h,int32(0),int32(4100))
cc=bc
bY:iq=cc+g
rB=int32(*_u16(a,uint32(iq)))
ir=h+int32(uint32(rB*-1640531527)>>20)&4092
rC= *_i32(a,uint32(ir))
*_i32(a,uint32(ir))=rC+1
if cc==8190{goto bZ
}
is=1
rD=int32(*_u16(a,uint32(iq+is)))
it=h+int32(uint32(rD*-1640531527)>>20)&4092
rE= *_i32(a,uint32(it))
*_i32(a,uint32(it))=rE+is
cc=cc+2
goto bY
aA:base.MemoryFill(m,h,int32(0),int32(4100))
cb=bc
b0:in=cb+g
rx=int32(*_u16(a,uint32(in)))
io=h+int32(uint32(rx*-1640531527)>>20)&4092
ry= *_i32(a,uint32(io))
*_i32(a,uint32(io))=ry+1
if 8185<uint32(cb){bd=1638
goto k
}
rz=int32(*_u16(a,uint32(in+5)))
ip=h+int32(uint32(rz*-1640531527)>>20)&4092
rA= *_i32(a,uint32(ip))
*_i32(a,uint32(ip))=rA+1
cb=cb+10
goto b0
az:base.MemoryFill(m,h,int32(0),int32(2048))
ca=bc
b1:ik=ca+g
rt=int32(*_u16(a,uint32(ik)))
il=h+int32(uint32(rt*-1640531527)>>21)&2044
ru= *_i32(a,uint32(il))
*_i32(a,uint32(il))=ru+1
if 8179<uint32(ca){bd=744
goto k
}
rv=int32(*_u16(a,uint32(ik+11)))
im=h+int32(uint32(rv*-1640531527)>>21)&2044
rw= *_i32(a,uint32(im))
*_i32(a,uint32(im))=rw+1
ca=ca+22
goto b1
bZ:bd=8191
goto k
n: *_i32(a,uint32(h)+uint32(_consts[51]))=aw
qL=base.I64_extend_i32_u(aw)
qM=base.I64_extend_i32_u(ea)
rZ= *_i32(a,uint32(d6<<2)+uint32(_consts[57]))
cj=h
ee=1
qN=0
b2:v1=int64(*_u32(a,uint32(cj)))
v2=int64(*_u32(a,uint32(cj)+uint32(_consts[52])))
qO=v1*qL-v2*qM
qP=qO>>63
qQ=qO^qP-qP+qN
if int32(uint32(ee)>>(uint(rZ)%32))==0{cj=cj+4
ee=ee+1
qN=qQ
goto b2
}
if uint64(int64(uint64(base.I64_extend_i32_s(cd+14)*qM*qL)>>4))<=uint64(qQ){eg=d9
goto C
}
ef= -4096
b3:w=h+ef
r0= *_i32(a,uint32(w)+uint32(_consts[50]))
r1= *_i32(a,uint32(w)+uint32(_consts[51]))
*_i32(a,uint32(w)+uint32(_consts[50]))=r0+r1
r2= *_i32(a,uint32(w)+uint32(_consts[52]))
r3= *_i32(a,uint32(w)+uint32(_consts[58]))
*_i32(a,uint32(w)+uint32(_consts[52]))=r2+r3
r4= *_i32(a,uint32(w)+uint32(_consts[30]))
r5= *_i32(a,uint32(w)+uint32(_consts[59]))
*_i32(a,uint32(w)+uint32(_consts[30]))=r4+r5
r6= *_i32(a,uint32(w)+uint32(_consts[60]))
r7= *_i32(a,uint32(w)+uint32(_consts[61]))
*_i32(a,uint32(w)+uint32(_consts[60]))=r6+r7
iL=ef+16
if iL!=0{ef=iL
goto b3
}
iM=ea+aw
*_i32(a,uint32(h)+uint32(_consts[50]))=iM
iN= -8192
iO=d9-iN
if uint32(iO)<=uint32(iu){cd=cd-base.B2i32(0<cd)
av=av-iN
d9=iO
ea=iM
goto bT
}
goto D
bW:iH=0
base.MemoryFill(m,t,iH,int32(4100))
ci=iH
b4:iI=ci+av
rV=int32(*_u16(a,uint32(iI- -8192)))
iJ=t+int32(uint32(rV*-1640531527)>>20)&4092
rW= *_i32(a,uint32(iJ))
*_i32(a,uint32(iJ))=rW+1
if ci==8190{goto b5
}
rX=int32(*_u16(a,uint32(iI)+uint32(_consts[62])))
iK=t+int32(uint32(rX*-1640531527)>>20)&4092
rY= *_i32(a,uint32(iK))
*_i32(a,uint32(iK))=rY+1
ci=ci+2
goto b4
bV:iD=0
base.MemoryFill(m,t,iD,int32(4100))
ch=iD
b6:iE=ch+av
rR=int32(*_u16(a,uint32(iE- -8192)))
iF=t+int32(uint32(rR*-1640531527)>>20)&4092
rS= *_i32(a,uint32(iF))
*_i32(a,uint32(iF))=rS+1
if 8185<uint32(ch){aw=1638
goto n
}
rT=int32(*_u16(a,uint32(iE)+uint32(_consts[63])))
iG=t+int32(uint32(rT*-1640531527)>>20)&4092
rU= *_i32(a,uint32(iG))
*_i32(a,uint32(iG))=rU+1
ch=ch+10
goto b6
bU:iz=0
base.MemoryFill(m,t,iz,int32(2048))
cg=iz
b7:iA=cg+av
rN=int32(*_u16(a,uint32(iA- -8192)))
iB=t+int32(uint32(rN*-1640531527)>>21)&2044
rO= *_i32(a,uint32(iB))
*_i32(a,uint32(iB))=rO+1
if 8179<uint32(cg){aw=744
goto n
}
rP=int32(*_u16(a,uint32(iA)+uint32(_consts[64])))
iC=t+int32(uint32(rP*-1640531527)>>21)&2044
rQ= *_i32(a,uint32(iC))
*_i32(a,uint32(iC))=rQ+1
cg=cg+22
goto b7
b5:aw=8191
goto n
bd:r8= *_i32(a,uint32(b)+2172)
if eh==r8{iQ=eh
goto bf
}
goto be
bg:r9= *_i32(a,uint32(b)+2176)
ek=r9
goto bl
bh: *_i32(a,uint32(b)+2176)=ej
cl=ej
goto bi
bj: *_i32(a,uint32(b)+2172)=cl
goto bk
bm: *_i32(a,uint32(b)+2188)=ek
goto bn
bo:z=S
goto bp
bq:el=Fn14821(m,b,g,e)
a=m.M
sd=m.ExcPending
if sd!=0{goto y
}
if 4294967176<uint32(el){goto b8
}
if el!=0{goto o
}
se= *_i32(a,uint32(b)+756)
if se!=0{goto p
}
sf= *_i32(a,uint32(b)+768)
sg= *_i32(a,uint32(b)+764)
if 31<uint32(sf-sg){goto p
}
sh= *_i32(a,uint32(b)+776)
si= *_i32(a,uint32(b)+772)
if 9<uint32(sh-si){goto p
}
if e==1{goto Q
}
sj=int32(*_u8(a,uint32(g)))
be=e&15
if be!=0{goto b9
}
bg=0
ca:if uint32(e)<16{goto Q
}
cn=sj*16843009
az=g+be
i5=e& -16
cb:so= *_i32(a,uint32(az))
if so!=cn{aA=bg
goto e
}
sp= *_i32(a,uint32(az+4))
if sp!=cn{aA=bg
goto e
}
sq= *_i32(a,uint32(az+8))
if sq!=cn{aA=bg
goto e
}
sr= *_i32(a,uint32(az+12))
if sr!=cn{aA=bg
goto e
}
i6=16
i7=i5-i6
if i7!=0{az=az+i6
i5=i7
goto cb
}
Q:aA=1
e:if aA==0{goto p
}
ss=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(l)+3)=uint8(ss)
st=int32(uint32(e)>>13)
*_u8(a,uint32(l)+2)=uint8(st)
su=z|e<<3|2
*_u16(a,uint32(l))=uint16(su)
dh=4
R:oc= *_i32(a,uint32(b)+2152)
tV= *_i32(a,uint32(oc)+uint32(_consts[48]))
if tV!=2{goto cc
}
*_i32(a,uint32(oc)+uint32(_consts[48]))=1
y=b
ak=ar
bN=X
a3=as
a4=S
al=dh
am=i
bO=o
bP=d
bQ=k
bR=v
a5=au
bS=D
bT=T
bU=K
bV=U
bW=V
bX=W
goto m
y:return 0
b8:p=el
q=i
goto a
o:dg=e+3
if uint32(B)<uint32(dg){p=ck
q=i
goto a
}
tT=int32(uint32(e)>>13)
*_u8(a,uint32(l)+2)=uint8(tT)
tU=z|e<<3
*_u16(a,uint32(l))=uint16(tU)
if e!=0{goto cd
}
ce:if 4294967176<uint32(dg){p=dg
q=i
goto a
}
dh=dg
goto R
p:aB=0
sv=m.G0
c=sv-320
m.G0=c
sw= *_i32(a,uint32(b)+2152)
sx= *_i32(a,uint32(b)+2156)
eq=b+188
sy= *_i32(a,uint32(b)+2384)
sz= *_i32(a,uint32(b)+2388)
i8=Fn14816(m,b+764,sw,sx,eq,c+12,sy,sz)
a=m.M
if 4294967176<uint32(i8){s=i8
goto b
}
er= *_i32(a,uint32(c)+12)
i9=base.B2i32(er==2)
es=B+l
et= *_i32(a,uint32(b)+776)
L= *_i32(a,uint32(b)+772)
E=et-L
Y= *_i32(a,uint32(b)+788)
Z= *_i32(a,uint32(b)+784)
aa= *_i32(a,uint32(b)+780)
C= *_i32(a,uint32(b)+2156)
eu= *_i32(a,uint32(b)+2152)
ab= *_i32(a,uint32(b)+768)
ac= *_i32(a,uint32(b)+764)
if ab==ac{goto cf
}
ja= *_i32(a,uint32(b)+240)
jb=ab-ac
n=jb>>3
co= *_i32(a,uint32(b)+2388)
f= *_i32(a,uint32(b)+2384)
*_i32(a,uint32(c)+304)=255
switch er{case 0:ad=E
goto q
case 1:goto cg
case 2,3:goto ch
default:}
ad=0
q:jF= *_i32(a,uint32(c)+152)
*_i32(a,uint32(c)+304)=31
cv=c+304
if uint32(n)<=1499{goto ci
}
if f&3!=0{goto f
}
if uint32(co)<4096{goto f
}
sQ=Fn14786(m,f,cv,Y,n,0,f)
a=m.M
f:j0=0
switch jF{case 0:goto cj
case 1:e4=j0
goto E
default:}
if jF&-2!=2{e4=j0
goto E
}
eY=C+1032
kg= *_i32(a,uint32(c)+304)
sX=int32(*_u16(a,uint32(eY)+2))
if uint32(kg)<=uint32(sX){goto ck
}
kp= -1
cl:kq=kp
cm:e3=kq
cn:if uint32(e3)<4294967177{e4=e3
goto E
}
co:ku=n*10
cp:kv= *_i32(a,uint32(c)+148)
*_i32(a,uint32(c)+304)=35
cB=c+304
if uint32(n)<=1499{goto cq
}
if f&3!=0{goto g
}
if uint32(co)<4096{goto g
}
s2=Fn14786(m,f,cB,aa,n,0,f)
a=m.M
g:kQ=0
switch kv{case 0:goto cr
case 1:fs=kQ
goto F
default:}
if kv&-2!=2{fs=kQ
goto F
}
fm=C+3256
k6= *_i32(a,uint32(c)+304)
s9=int32(*_u16(a,uint32(fm)+2))
if uint32(k6)<=uint32(s9){goto cs
}
lf= -1
ct:lg=lf
cu:fr=lg
cv:if uint32(fr)<4294967177{fs=fr
goto F
}
cw:lk=n*10
cx:ll= *_i32(a,uint32(c)+156)
*_i32(a,uint32(c)+304)=52
cI=c+304
if uint32(n)<=1499{goto cy
}
if f&3!=0{goto h
}
if uint32(co)<4096{goto h
}
tf=Fn14786(m,f,cI,Z,n,0,f)
a=m.M
h:lG=0
switch ll{case 0:goto cz
case 1:fQ=lG
goto G
default:}
if ll&-2!=2{fQ=lG
goto G
}
fK=C+1804
lW= *_i32(a,uint32(c)+304)
tm=int32(*_u16(a,uint32(fK)+2))
if uint32(lW)<=uint32(tm){goto cA
}
mb= -1
cB:mc=mb
cC:fP=mc
cD:if uint32(fP)<4294967177{fQ=fP
goto G
}
cE:mg=n*10
cF:if 1340<uint32(ja){goto cG
}
fS=1340
cH:tp= *_i32(a,uint32(c)+296)
cP=tp+(ad+ku+lk+mg)+6
if L==et{goto cI
}
tq=base.I32_div_u_s(ad<<8,E)
fT=tq
cJ:bn=1
mh=base.I32_div_u_s(cP+int32(uint32(fS)>>(uint(bn)%32)),fS)
if uint32(mh)<=uint32(bn){goto cK
}
fU=mh
cL:mi=base.I32_div_u_s(cP<<8,fU)
mj=base.I32_div_u_s((cP-ad)<<8,n)
if uint32(e)<uint32(cP){goto cM
}
mk=fU-1
if mk!=0{goto cN
}
ml=n
mm=jb
mn=bn
cO:F=ac
br=ml
aR=l
c6=g
f8=E
nq=Y
nr=Z
ns=mm
nt=aa
bs=mn
nu=L
f9=i9
cP:nv=0
*_i32(a,uint32(c)+304)=nv
*_i32(a,uint32(c)+316)=nv
if F==ab{ge=aB
goto S
}
nw= *_i32(a,uint32(b)+764)
ga= *_i32(a,uint32(b)+804)
nx=0
if br!=1{goto cQ
}
nL=nx
nM=aB
cR:gd=3
nN=F+nL<<(uint(gd)%32)
nO=int32(*_u16(a,uint32(nN)+6))
nP=nO+gd
if(nN-nw)>>(uint(gd)%32)==ga{goto cS
}
nR=nP
cT:ge=nR+nM
S:bt=Fn14841(m,C,c+12,F,br,nu,f8,nt,nr,nq,eq,aR,es-aR,f9,bs,c+304,c+316,z)
a=m.M
if 4294967176<uint32(bt){s=bt
goto b
}
if bt==0{c9=F
da=aR
db=c6
dc=bs
goto T
}
nS=f8+ge
if uint32(nS)<=uint32(bt){c9=F
da=aR
db=c6
dc=bs
goto T
}
tE= *_i32(a,uint32(c)+316)
if tE!=0{goto cU
}
gf=bs
cV:nT=F+ns
nU=bt+aR
nV=nS+c6
tF= *_i32(a,uint32(c)+304)
if tF!=0{bu=nT
N=nU
bv=nV
gg=gf
goto U
}
c9=nT
da=nU
db=nV
dc=gf
T:if f9==0{bu=c9
N=da
bv=db
gg=dc
goto U
}
base.MemoryCopy(m,C,eu,int32(1032))
bu=c9
N=da
bv=db
gg=dc
U:if gg!=0{goto cW
}
cX:nW=e+g
if uint32(nW)<=uint32(bv){gq=N
goto V
}
dd=nW-bv
de=dd+3
if uint32(es-N)<uint32(de){goto cY
}
nX=dd<<3+z
*_u16(a,uint32(N))=uint16(nX)
tJ=int32(uint32(nX)>>16)
*_u8(a,uint32(N)+2)=uint8(tJ)
if dd!=0{goto cZ
}
c0:if 4294967176<uint32(de){s=de
goto b
}
nY=de+N
if uint32(ab)<=uint32(bu){gq=nY
goto V
}
tK= *_i32(a,uint32(eu)+uint32(_consts[65]))
*_i32(a,uint32(c)+312)=tK
v3= *_i64(a,uint32(eu)+uint32(_consts[66]))
*_i64(a,uint32(c)+304)=v3
if uint32(ac)<uint32(bu){goto c1
}
c2:tS= *_i32(a,uint32(c)+312)
*_i32(a,uint32(C)+uint32(_consts[65]))=tS
v4= *_i64(a,uint32(c)+304)
*_i64(a,uint32(C)+uint32(_consts[66]))=v4
gq=nY
V:s=gq-l
b:m.G0=c+320
if s== -70{goto o
}
if 4294967176<uint32(s){goto c3
}
if s==0{goto o
}
n8=7
n9= *_i32(a,uint32(b)+216)
if uint32(n9)<=uint32(n8){goto c4
}
oa=n9
c5:ob=1
if uint32(e-int32(uint32(e)>>(uint(oa-ob)%32))+ob)<=uint32(s){goto o
}
v5= *_i64(a,uint32(b)+2152)
*_i64(a,uint32(b)+2152)=base.I64_rotl(v5,int64(32))
dh=s
goto R
b9:em=g+be
iU=g+1
if 5<=uint32(be){goto c6
}
ax=iU
bf=g
c7:if uint32(em-1)<=uint32(ax){ay=ax
eo=bf
goto W
}
sk=int32(*_u16(a,uint32(bf)))
sl=int32(*_u16(a,uint32(ax)))
if sk!=sl{ay=ax
eo=bf
goto W
}
i2=2
ay=ax+i2
eo=bf+i2
W:if uint32(ay)<uint32(em){goto c8
}
i3=ay
c9:ep=i3-iU
X:i4=0
if ep!=be-1{aA=i4
goto e
}
bg=i4
goto ca
da:ep=int32(uint32(base.I32_ctz(iV^iW))>>3)
goto X
c6:iV= *_i32(a,uint32(g))
iW= *_i32(a,uint32(g)+1)
if iV!=iW{goto da
}
en=0
db:cm=g+en
iX=cm+5
if uint32(em-3)<=uint32(iX){goto dc
}
iY=4
iZ=en+iY
i0= *_i32(a,uint32(cm+iY))
i1= *_i32(a,uint32(iX))
if i0==i1{en=iZ
goto db
}
ep=int32(uint32(base.I32_ctz(i0^i1))>>3)+iZ
goto X
dc:ax=cm+5
bf=cm+4
goto c7
c8:sm=int32(*_u8(a,uint32(eo)))
sn=int32(*_u8(a,uint32(ay)))
i3=ay+base.B2i32(sm==sn)
goto c9
cN:r=ac
ae=l
bo=g
aJ=Y
aK=Z
aL=aa
aM=bn
aN=L
aO=i9
fV=aB
dd:fW=1
mo=ab-r
cQ=mo>>3
if uint32(cQ)<2{x=fW
goto H
}
if fV!=0{goto de
}
mp=30720
df:mq=int32(*_u16(a,uint32(r)+4))
mr=mp+mj+fT*mq
if uint32(mi)<uint32(mr){x=fW
goto H
}
tr=int32(*_u16(a,uint32(r)+6))
cR=r+14
ms=mr
mt=mq+tr+3
fX=fW
dg:ts=int32(*_u16(a,uint32(cR)))
mu=int32(*_u16(a,uint32(cR-2)))
mv=ts+(mt+mu)+3
fY=ms+mj+mu*fT
if base.B2i32(uint32(mi)<uint32(fY))&base.B2i32(uint32(fY)<uint32(mv<<8))!=0{x=fX
goto H
}
mw=fX+1
if cQ!=mw{cR=cR+8
ms=fY
mt=mv
fX=mw
goto dg
}
x=cQ
H:mx=r+x<<3
if mx==ab{ng=r
nh=cQ
ni=ae
nj=bo
nk=aJ
nl=aK
nm=mo
nn=aL
no=aM
f7=aN
np=aO
goto dh
}
aP=0
*_i32(a,uint32(c)+304)=aP
*_i32(a,uint32(c)+316)=aP
my=1
mz=x&my
cS= *_i32(a,uint32(b)+764)
aQ= *_i32(a,uint32(b)+804)
mA=x-my
if mA!=0{goto di
}
mI=aP
mJ=aP
dj:mK=3
mL=r+mI<<(uint(mK)%32)
f3=int32(*_u16(a,uint32(mL)+4))
if(mL-cS)>>(uint(mK)%32)==aQ{goto dk
}
mN=f3
dl:cV=mN+mJ
dm:if mA==0{goto dn
}
mP=0
cW=r-cS
cX=r+14
mQ=mP
mR=mP
do:mS=int32(*_u16(a,uint32(cX-8)))
mT=3
mU=mS+mT
if cW>>(uint(mT)%32)==aQ{goto dp
}
mW=mU
dq:mX=int32(*_u16(a,uint32(cX)))
mY=3
mZ=mX+mY
if(cW+8)>>(uint(mY)%32)==aQ{goto dr
}
m1=mZ
ds:m2=16
f4=m1+(mW+mQ)
f5=mR+2
if x&-2!=f5{cW=cW+m2
cX=cX+m2
mQ=f4
mR=f5
goto do
}
if mz==0{na=f4
goto dt
}
m3=f4
m4=f5
du:f6=3
m5=r+m4<<(uint(f6)%32)
m6=int32(*_u16(a,uint32(m5)+6))
m7=m6+f6
if(m5-cS)>>(uint(f6)%32)==aQ{goto dv
}
m9=m7
dw:na=m9+m3
dt:bp=Fn14841(m,C,c+12,r,x,aN,cV,aL,aK,aJ,eq,ae,es-ae,aO,aM,c+304,c+316,0)
a=m.M
if 4294967176<uint32(bp){s=bp
goto b
}
if bp==0{bq=r
cY=ae
cZ=bo
c0=aJ
c1=aK
c2=aL
c3=aM
c4=aN
c5=aO
goto Y
}
nb=na+cV
if uint32(nb)<=uint32(bp){bq=r
cY=ae
cZ=bo
c0=aJ
c1=aK
c2=aL
c3=aM
c4=aN
c5=aO
goto Y
}
tz= *_i32(a,uint32(c)+316)
if tz!=0{goto dx
}
nc=aM
dy:tA= *_i32(a,uint32(c)+304)
if tA!=0{goto dz
}
nd=aO
dA:bq=mx
cY=bp+ae
cZ=nb+bo
c0=x+aJ
c1=x+aK
c2=x+aL
c3=nc
c4=cV+aN
c5=nd
Y:ne=fV+1
if uint32(ne)<uint32(mk){r=bq
ae=cY
bo=cZ
aJ=c0
aK=c1
aL=c2
aM=c3
aN=c4
aO=c5
fV=ne
goto dd
}
nf=ab-bq
ng=bq
nh=nf>>3
ni=cY
nj=cZ
nk=c0
nl=c1
nm=nf
nn=c2
no=c3
f7=c4
np=c5
dh:F=ng
br=nh
aR=ni
c6=nj
f8=et-f7
nq=nk
nr=nl
ns=nm
nt=nn
bs=no
nu=f7
f9=np
goto cP
cf:ml=aB
mm=aB
mn=1
goto cO
ch:aC=c+304
if f&3!=0{goto dB
}
if uint32(co)<4096{goto dC
}
sA= *_i32(a,uint32(aC))
if uint32(sA)<=254{goto dD
}
*_i32(a,uint32(aC))=255
if uint32(E)<=1499{goto dE
}
sF=Fn14786(m,f,aC,L,E,0,f)
a=m.M
aE=sF
i:if 4294967176<uint32(aE){ad=E
goto q
}
cs= *_i32(a,uint32(c)+304)
aF=0
if aF<=cs{goto dF
}
jD=aF
dG:sM= *_i32(a,uint32(c)+144)
if er==2{goto dH
}
jE=0
dI:ad=jD+jE+3
goto q
cg:ad=1
goto q
dB:aE= -1
goto i
dC:aE= -66
goto i
dD:sB=Fn14786(m,f,aC,L,E,1,f)
a=m.M
aE=sB
goto i
dE:base.MemoryFill(m,f,int32(0),int32(1024))
if E==0{ju=0
*_i32(a,uint32(aC))=ju
aE=ju
goto i
}
ev=L
dJ:sC=int32(*_u8(a,uint32(ev)))
jc=f+sC<<2
sD= *_i32(a,uint32(jc))
jd=1
*_i32(a,uint32(jc))=sD+jd
je=ev+jd
if uint32(je)<uint32(L+E){ev=je
goto dJ
}
ew=f+1020
jf=257
dK:cp=jf-1
sE= *_i32(a,uint32(ew))
if sE==0{ew=ew-4
jf=cp
goto dK
}
jg=cp-1
*_i32(a,uint32(aC))=jg
jh=3
ji=cp&jh
cq=0
if uint32(jh)<=uint32(jg){goto dL
}
jo=cq
jp=cq
dM:eC=jp
eD=f+jo<<2
jq=ji
dN:jr= *_i32(a,uint32(eD))
if uint32(eC)<uint32(jr){goto dO
}
eE=eC
dP:js=jq-1
if js!=0{eC=eE
eD=eD+4
jq=js
goto dN
}
jt=eE
dQ:aE=jt
goto i
dL:jj=cq
ex=cq
aD=f
dR:jk= *_i32(a,uint32(aD+12))
jl= *_i32(a,uint32(aD+8))
jm= *_i32(a,uint32(aD+4))
jn= *_i32(a,uint32(aD))
if uint32(ex)<uint32(jn){goto dS
}
ey=ex
dT:if uint32(ey)<uint32(jm){goto dU
}
ez=ey
dV:if uint32(ez)<uint32(jl){goto dW
}
eA=ez
dX:if uint32(eA)<uint32(jk){goto dY
}
cr=eA
dZ:eB=jj+4
if cp&-4!=eB{jj=eB
ex=cr
aD=aD+16
goto dR
}
if ji==0{jt=cr
goto dQ
}
jo=eB
jp=cr
goto dM
dS:ey=jn
goto dT
dU:ez=jm
goto dV
dW:eA=jl
goto dX
dY:cr=jk
goto dZ
dO:eE=jr
goto dP
dF:if cs==0{goto d0
}
ct=C+8
jv=aF
jw=aF
cu=f
d1:jx=4
sG=int32(*_u8(a,uint32(ct-jx)))
sH= *_i32(a,uint32(cu))
sI=int32(*_u8(a,uint32(ct)))
sJ= *_i32(a,uint32(cu+jx))
eF=sG*sH+jv+sI*sJ
jy=8
eG=jw+2
if(cs+1)&-2!=eG{ct=ct+jy
jv=eF
jw=eG
cu=cu+jy
goto d1
}
if cs&1!=0{jC=eF
goto d2
}
jz=eF
jA=eG
d3:jB=jA<<2
sK=int32(*_u8(a,uint32(jB+(C+4))))
sL= *_i32(a,uint32(f+jB))
jC=sK*sL+jz
d2:jD=int32(uint32(jC)>>3)
goto dG
d0:jz=aF
jA=aF
goto d3
dH:jE=sM
goto dI
d4: *_i32(a,uint32(cv))=0
goto f
ci:eH= *_i32(a,uint32(cv))
jG=eH<<2+4
if jG!=0{goto d5
}
d6:if n==0{goto d4
}
eI=Y
d7:sN=int32(*_u8(a,uint32(eI)))
jH=f+sN<<2
sO= *_i32(a,uint32(jH))
jI=1
*_i32(a,uint32(jH))=sO+jI
jJ=eI+jI
if uint32(jJ)<uint32(Y+n){eI=jJ
goto d7
}
jK=2
eJ=f+eH<<(uint(jK)%32)
jL=eH+jK
d8:cw=jL-1
sP= *_i32(a,uint32(eJ))
if sP==0{eJ=eJ-4
jL=cw
goto d8
}
jM=cw-1
*_i32(a,uint32(cv))=jM
jN=3
jO=cw&jN
cx=0
if uint32(jN)<=uint32(jM){goto d9
}
jU=cx
jV=cx
ea:eQ=jV
eR=f+jU<<2
jW=jO
eb:jX= *_i32(a,uint32(eR))
if uint32(eQ)<uint32(jX){goto ec
}
jY=eQ
ed:jZ=jW-1
if jZ!=0{eQ=jY
eR=eR+4
jW=jZ
goto eb
}
goto f
d5:base.MemoryFill(m,f,int32(0),jG)
goto d6
d9:jP=cx
eK=cx
aG=f
ee:jQ= *_i32(a,uint32(aG+12))
jR= *_i32(a,uint32(aG+8))
jS= *_i32(a,uint32(aG+4))
jT= *_i32(a,uint32(aG))
if uint32(eK)<uint32(jT){goto ef
}
eL=eK
eg:if uint32(eL)<uint32(jS){goto eh
}
eM=eL
ei:if uint32(eM)<uint32(jR){goto ej
}
eN=eM
ek:if uint32(eN)<uint32(jQ){goto el
}
eO=eN
em:eP=jP+4
if cw&-4!=eP{jP=eP
eK=eO
aG=aG+16
goto ee
}
if jO==0{goto f
}
jU=eP
jV=eO
goto ea
ef:eL=jT
goto eg
eh:eM=jS
goto ei
ej:eN=jR
goto ek
el:eO=jQ
goto em
ec:jY=jX
goto ed
E:e5=Y
kr=e4
en:sY=int32(*_u8(a,uint32(e5)))
ks=kr+sY
kt=e5+1
if uint32(kt)<uint32(n+Y){e5=kt
kr=ks
goto en
}
ku=int32(uint32(ks)>>3)
goto cp
cj:j1= *_i32(a,uint32(c)+304)
if 28<uint32(j1){goto co
}
cy=0
eS=3
eT=j1+1
if 2<=uint32(eT){goto eo
}
ka=cy
eX=cy
ep:kb=1
kc=int32(*_u16(a,uint32(eX<<(uint(kb)%32))+uint32(_consts[67])))
if kc==65535{goto eq
}
kd=kc
er:ke=2
sV= *_i32(a,uint32(base.I32_extend16_s(kd)<<(uint(eS)%32)<<(uint(ke)%32))+uint32(_consts[68]))
sW= *_i32(a,uint32(f+eX<<(uint(ke)%32)))
kf=sV*sW+ka
es:e3=int32(uint32(kf)>>8)
goto cn
eo:j2=1
if uint32(eT)<=uint32(j2){goto et
}
eU=eT
eu:cz=24033872
cA=f
j3=cy
j4=cy
ev:j5=int32(*_u16(a,uint32(cz+2)))
if j5==65535{goto ew
}
j6=j5
ex:sR= *_i32(a,uint32(base.I32_extend16_s(j6)<<(uint(eS)%32)<<2)+uint32(_consts[68]))
sS= *_i32(a,uint32(cA+4))
j7=int32(*_u16(a,uint32(cz)))
if j7==65535{goto ey
}
j8=j7
ez:j9=2
sT= *_i32(a,uint32(base.I32_extend16_s(j8)<<(uint(eS)%32)<<(uint(j9)%32))+uint32(_consts[68]))
sU= *_i32(a,uint32(cA))
eV=sR*sS+(sT*sU+j3)
eW=j4+j9
if eU&-2!=eW{cz=cz+4
cA=cA+8
j3=eV
j4=eW
goto ev
}
if eU&1==0{kf=eV
goto es
}
ka=eV
eX=eW
goto ep
et:eU=j2
goto eu
ew:j6=1
goto ex
ey:j8=1
goto ez
eq:kd=kb
goto er
ck:bh=1
bi=int32(*_u16(a,uint32(eY)))
if bi!=0{goto eA
}
kh=bh
eB:eZ=kh<<2+eY+8
e0=f
ki=kg+bh
e1=0
eC:kj= *_i32(a,uint32(e0))
if kj!=0{goto eD
}
e2=e1
eE:ko=ki-1
if ko!=0{eZ=eZ+8
e0=e0+4
ki=ko
e1=e2
goto eC
}
kp=int32(uint32(e2)>>8)
goto cl
eA:kh=bh<<(uint(bi-bh)%32)
goto eB
eD:kk= *_i32(a,uint32(eZ))
kl=int32(uint32(kk)>>16)+1
km=8
kn=kl<<(uint(km)%32)-int32(uint32(kl<<24-int32(int64(kk)+int64(bh<<(uint(bi)%32)))<<(uint(km)%32))>>(uint(bi)%32))
if!(uint32(bi<<8+256)<=uint32(kn)){e2=kj*kn+e1
goto eE
}
kq= -1
goto cm
eF: *_i32(a,uint32(cB))=0
goto g
cq:e6= *_i32(a,uint32(cB))
kw=e6<<2+4
if kw!=0{goto eG
}
eH:if n==0{goto eF
}
e7=aa
eI:sZ=int32(*_u8(a,uint32(e7)))
kx=f+sZ<<2
s0= *_i32(a,uint32(kx))
ky=1
*_i32(a,uint32(kx))=s0+ky
kz=e7+ky
if uint32(kz)<uint32(aa+n){e7=kz
goto eI
}
kA=2
e8=f+e6<<(uint(kA)%32)
kB=e6+kA
eJ:cC=kB-1
s1= *_i32(a,uint32(e8))
if s1==0{e8=e8-4
kB=cC
goto eJ
}
kC=cC-1
*_i32(a,uint32(cB))=kC
kD=3
kE=cC&kD
cD=0
if uint32(kD)<=uint32(kC){goto eK
}
kK=cD
kL=cD
eL:ff=kL
fg=f+kK<<2
kM=kE
eM:kN= *_i32(a,uint32(fg))
if uint32(ff)<uint32(kN){goto eN
}
kO=ff
eO:kP=kM-1
if kP!=0{ff=kO
fg=fg+4
kM=kP
goto eM
}
goto g
eG:base.MemoryFill(m,f,int32(0),kw)
goto eH
eK:kF=cD
e9=cD
aH=f
eP:kG= *_i32(a,uint32(aH+12))
kH= *_i32(a,uint32(aH+8))
kI= *_i32(a,uint32(aH+4))
kJ= *_i32(a,uint32(aH))
if uint32(e9)<uint32(kJ){goto eQ
}
fa=e9
eR:if uint32(fa)<uint32(kI){goto eS
}
fb=fa
eT:if uint32(fb)<uint32(kH){goto eU
}
fc=fb
eV:if uint32(fc)<uint32(kG){goto eW
}
fd=fc
eX:fe=kF+4
if cC&-4!=fe{kF=fe
e9=fd
aH=aH+16
goto eP
}
if kE==0{goto g
}
kK=fe
kL=fd
goto eL
eQ:fa=kJ
goto eR
eS:fb=kI
goto eT
eU:fc=kH
goto eV
eW:fd=kG
goto eX
eN:kO=kN
goto eO
F:ft=aa
lh=fs
eY:ta=int32(*_u8(a,uint32(ft)))
tb=int32(*_u8(a,uint32(ta)+uint32(_consts[69])))
li=lh+tb
lj=ft+1
if uint32(lj)<uint32(n+aa){ft=lj
lh=li
goto eY
}
lk=int32(uint32(li)>>3)
goto cx
cr:kR= *_i32(a,uint32(c)+304)
if 35<uint32(kR){goto cw
}
cE=0
cF=2
fh=kR+1
if uint32(cF)<=uint32(fh){goto eZ
}
k0=cE
fl=cE
e0:k1=1
k2=int32(*_u16(a,uint32(fl<<(uint(k1)%32))+uint32(_consts[70])))
if k2==65535{goto e1
}
k3=k2
e2:k4=2
s7= *_i32(a,uint32(base.I32_extend16_s(k3)<<(uint(cF)%32)<<(uint(k4)%32))+uint32(_consts[68]))
s8= *_i32(a,uint32(f+fl<<(uint(k4)%32)))
k5=s7*s8+k0
e3:fr=int32(uint32(k5)>>8)
goto cv
eZ:kS=1
if uint32(fh)<=uint32(kS){goto e4
}
fi=fh
e5:cG=24033984
cH=f
kT=cE
kU=cE
e6:kV=int32(*_u16(a,uint32(cG+2)))
if kV==65535{goto e7
}
kW=kV
e8:s3= *_i32(a,uint32(base.I32_extend16_s(kW)<<(uint(cF)%32)<<2)+uint32(_consts[68]))
s4= *_i32(a,uint32(cH+4))
kX=int32(*_u16(a,uint32(cG)))
if kX==65535{goto e9
}
kY=kX
fa:kZ=2
s5= *_i32(a,uint32(base.I32_extend16_s(kY)<<(uint(cF)%32)<<(uint(kZ)%32))+uint32(_consts[68]))
s6= *_i32(a,uint32(cH))
fj=s3*s4+(s5*s6+kT)
fk=kU+kZ
if fi&-2!=fk{cG=cG+4
cH=cH+8
kT=fj
kU=fk
goto e6
}
if fi&1==0{k5=fj
goto e3
}
k0=fj
fl=fk
goto e0
e4:fi=kS
goto e5
e7:kW=1
goto e8
e9:kY=1
goto fa
e1:k3=k1
goto e2
cs:bj=1
bk=int32(*_u16(a,uint32(fm)))
if bk!=0{goto fb
}
k7=bj
fc:fn=k7<<2+fm+8
fo=f
k8=k6+bj
fp=0
fd:k9= *_i32(a,uint32(fo))
if k9!=0{goto fe
}
fq=fp
ff:le=k8-1
if le!=0{fn=fn+8
fo=fo+4
k8=le
fp=fq
goto fd
}
lf=int32(uint32(fq)>>8)
goto ct
fb:k7=bj<<(uint(bk-bj)%32)
goto fc
fe:la= *_i32(a,uint32(fn))
lb=int32(uint32(la)>>16)+1
lc=8
ld=lb<<(uint(lc)%32)-int32(uint32(lb<<24-int32(int64(la)+int64(bj<<(uint(bk)%32)))<<(uint(lc)%32))>>(uint(bk)%32))
if!(uint32(bk<<8+256)<=uint32(ld)){fq=k9*ld+fp
goto ff
}
lg= -1
goto cu
fg: *_i32(a,uint32(cI))=0
goto h
cy:fu= *_i32(a,uint32(cI))
lm=fu<<2+4
if lm!=0{goto fh
}
fi:if n==0{goto fg
}
fv=Z
fj:tc=int32(*_u8(a,uint32(fv)))
ln=f+tc<<2
td= *_i32(a,uint32(ln))
lo=1
*_i32(a,uint32(ln))=td+lo
lp=fv+lo
if uint32(lp)<uint32(Z+n){fv=lp
goto fj
}
lq=2
fw=f+fu<<(uint(lq)%32)
lr=fu+lq
fk:cJ=lr-1
te= *_i32(a,uint32(fw))
if te==0{fw=fw-4
lr=cJ
goto fk
}
ls=cJ-1
*_i32(a,uint32(cI))=ls
lt=3
lu=cJ&lt
cK=0
if uint32(lt)<=uint32(ls){goto fl
}
lA=cK
lB=cK
fm:fD=lB
fE=f+lA<<2
lC=lu
fn:lD= *_i32(a,uint32(fE))
if uint32(fD)<uint32(lD){goto fo
}
lE=fD
fp:lF=lC-1
if lF!=0{fD=lE
fE=fE+4
lC=lF
goto fn
}
goto h
fh:base.MemoryFill(m,f,int32(0),lm)
goto fi
fl:lv=cK
fx=cK
aI=f
fq:lw= *_i32(a,uint32(aI+12))
lx= *_i32(a,uint32(aI+8))
ly= *_i32(a,uint32(aI+4))
lz= *_i32(a,uint32(aI))
if uint32(fx)<uint32(lz){goto fr
}
fy=fx
fs:if uint32(fy)<uint32(ly){goto ft
}
fz=fy
fu:if uint32(fz)<uint32(lx){goto fv
}
fA=fz
fw:if uint32(fA)<uint32(lw){goto fx
}
fB=fA
fy:fC=lv+4
if cJ&-4!=fC{lv=fC
fx=fB
aI=aI+16
goto fq
}
if lu==0{goto h
}
lA=fC
lB=fB
goto fm
fr:fy=lz
goto fs
ft:fz=ly
goto fu
fv:fA=lx
goto fw
fx:fB=lw
goto fy
fo:lE=lD
goto fp
G:fR=Z
md=fQ
fz:tn=int32(*_u8(a,uint32(fR)))
to=int32(*_u8(a,uint32(tn)+uint32(_consts[71])))
me=md+to
mf=fR+1
if uint32(mf)<uint32(n+Z){fR=mf
md=me
goto fz
}
mg=int32(uint32(me)>>3)
goto cF
cz:lH= *_i32(a,uint32(c)+304)
if 52<uint32(lH){goto cE
}
cL=0
cM=2
fF=lH+1
if uint32(cM)<=uint32(fF){goto fA
}
lQ=cL
fJ=cL
fB:lR=1
lS=int32(*_u16(a,uint32(fJ<<(uint(lR)%32))+uint32(_consts[72])))
if lS==65535{goto fC
}
lT=lS
fD:lU=2
tk= *_i32(a,uint32(base.I32_extend16_s(lT)<<(uint(cM)%32)<<(uint(lU)%32))+uint32(_consts[68]))
tl= *_i32(a,uint32(f+fJ<<(uint(lU)%32)))
lV=tk*tl+lQ
fE:fP=int32(uint32(lV)>>8)
goto cD
fA:lI=1
if uint32(fF)<=uint32(lI){goto fF
}
fG=fF
fG:cN=24034128
cO=f
lJ=cL
lK=cL
fH:lL=int32(*_u16(a,uint32(cN+2)))
if lL==65535{goto fI
}
lM=lL
fJ:tg= *_i32(a,uint32(base.I32_extend16_s(lM)<<(uint(cM)%32)<<2)+uint32(_consts[68]))
th= *_i32(a,uint32(cO+4))
lN=int32(*_u16(a,uint32(cN)))
if lN==65535{goto fK
}
lO=lN
fL:lP=2
ti= *_i32(a,uint32(base.I32_extend16_s(lO)<<(uint(cM)%32)<<(uint(lP)%32))+uint32(_consts[68]))
tj= *_i32(a,uint32(cO))
fH=tg*th+(ti*tj+lJ)
fI=lK+lP
if fG&-2!=fI{cN=cN+4
cO=cO+8
lJ=fH
lK=fI
goto fH
}
if fG&1==0{lV=fH
goto fE
}
lQ=fH
fJ=fI
goto fB
fF:fG=lI
goto fG
fI:lM=1
goto fJ
fK:lO=1
goto fL
fC:lT=lR
goto fD
cA:bl=1
bm=int32(*_u16(a,uint32(fK)))
if bm!=0{goto fM
}
lX=bl
fN:fL=lX<<2+fK+8
fM=f
lY=lW+bl
fN=0
fO:lZ= *_i32(a,uint32(fM))
if lZ!=0{goto fP
}
fO=fN
fQ:ma=lY-1
if ma!=0{fL=fL+8
fM=fM+4
lY=ma
fN=fO
goto fO
}
mb=int32(uint32(fO)>>8)
goto cB
fM:lX=bl<<(uint(bm-bl)%32)
goto fN
fP:l6= *_i32(a,uint32(fL))
l7=int32(uint32(l6)>>16)+1
l8=8
l9=l7<<(uint(l8)%32)-int32(uint32(l7<<24-int32(int64(l6)+int64(bl<<(uint(bm)%32)))<<(uint(l8)%32))>>(uint(bm)%32))
if!(uint32(bm<<8+256)<=uint32(l9)){fO=lZ*l9+fN
goto fQ
}
mc= -1
goto cC
cG:fS=ja
goto cH
cI:fT=256
goto cJ
cK:fU=bn
goto cL
cM:s=0
goto b
de:mp=0
goto df
di:cT=r-cS
cU=r+12
mB=aP
mC=aP
fR:fZ=int32(*_u16(a,uint32(cU-8)))
if cT>>3==aQ{goto fS
}
mE=fZ
fT:f0=int32(*_u16(a,uint32(cU)))
if(cT+8)>>3==aQ{goto fU
}
mG=f0
fV:mH=16
f1=mG+(mE+mC)
f2=mB+2
if x&-2!=f2{cT=cT+mH
cU=cU+mH
mB=f2
mC=f1
goto fR
}
if mz==0{cV=f1
goto dm
}
mI=f2
mJ=f1
goto dj
fS:tt= *_i32(a,uint32(b)+800)
if tt==1{goto fW
}
mD=fZ
fX:mE=mD
goto fT
fW:mD=fZ|65536
goto fX
fU:tu= *_i32(a,uint32(b)+800)
if tu==1{goto fY
}
mF=f0
fZ:mG=mF
goto fV
fY:mF=f0|65536
goto fZ
dk:tv= *_i32(a,uint32(b)+800)
if tv==1{goto f0
}
mM=f3
f1:mN=mM
goto dl
f0:mM=f3|65536
goto f1
dn:mO=0
m3=mO
m4=mO
goto du
dp:tw= *_i32(a,uint32(b)+800)
if tw==2{goto f2
}
mV=mU
f3:mW=mV
goto dq
f2:mV=mS+65539
goto f3
dr:tx= *_i32(a,uint32(b)+800)
if tx==2{goto f4
}
m0=mZ
f5:m1=m0
goto ds
f4:m0=mX+65539
goto f5
dv:ty= *_i32(a,uint32(b)+800)
if ty==2{goto f6
}
m8=m7
f7:m9=m8
goto dw
f6:m8=m6+65539
goto f7
dx:nc=0
goto dy
dz:nd=0
goto dA
cQ:c7=F-nw
c8=F+14
ny=nx
nz=aB
f8:nA=int32(*_u16(a,uint32(c8-8)))
nB=3
nC=nA+nB
if c7>>(uint(nB)%32)==ga{goto f9
}
nE=nC
ga:nF=int32(*_u16(a,uint32(c8)))
nG=3
nH=nF+nG
if(c7+8)>>(uint(nG)%32)==ga{goto gb
}
nJ=nH
gc:nK=16
gb=nJ+(nE+nz)
gc=ny+2
if br&-2!=gc{c7=c7+nK
c8=c8+nK
ny=gc
nz=gb
goto f8
}
if br&1==0{ge=gb
goto S
}
nL=gc
nM=gb
goto cR
f9:tB= *_i32(a,uint32(b)+800)
if tB==2{goto gd
}
nD=nC
ge:nE=nD
goto ga
gd:nD=nA+65539
goto ge
gb:tC= *_i32(a,uint32(b)+800)
if tC==2{goto gf
}
nI=nH
gg:nJ=nI
goto gc
gf:nI=nF+65539
goto gg
cS:tD= *_i32(a,uint32(b)+800)
if tD==2{goto gh
}
nQ=nP
gi:nR=nQ
goto cT
gh:nQ=nO+65539
goto gi
cU:gf=0
goto cV
cW:gh=0
tG= *_i32(a,uint32(c)+148)
if uint32(tG-1)<2{s=gh
goto b
}
tH= *_i32(a,uint32(c)+156)
if uint32(tH-1)<2{s=gh
goto b
}
tI= *_i32(a,uint32(c)+152)
if 4294967293<uint32(tI-3){s=gh
goto b
}
goto cX
cY:s= -70
goto b
cZ:base.MemoryCopy(m,N+3,bv,dd)
goto c0
c1:tL= *_i32(a,uint32(b)+764)
tM= *_i32(a,uint32(b)+804)
tN= *_i32(a,uint32(c)+308)
tO= *_i32(a,uint32(c)+312)
tP= *_i32(a,uint32(c)+304)
gi=ac-tL
bw=tN
aS=tP
gj=tO
df=ac
gj:gk=int32(*_u16(a,uint32(df+4)))
if gi>>3==tM{goto gk
}
n0=gk
gl:gl= *_i32(a,uint32(df))
if 4<=uint32(gl){goto gm
}
gm=gl+base.B2i32(n0==0)-1
switch gm{case 0:n3=bw
n4=aS
n5=gj
goto gn
default:case 3:goto gp
}
tR= *_i32(a,uint32(c+304+gm<<2))
n1=tR
gq: *_i32(a,uint32(c)+308)=aS
if gm==1{goto gr
}
gn=bw
gs: *_i32(a,uint32(c)+312)=gn
gp=n1
n2=gn
gt: *_i32(a,uint32(c)+304)=gp
n3=aS
n4=gp
n5=n2
gn:n6=8
n7=df+n6
if uint32(n7)<uint32(bu){gi=gi+n6
bw=n3
aS=n4
gj=n5
df=n7
goto gj
}
goto c2
gk:tQ= *_i32(a,uint32(b)+800)
if tQ==1{goto gu
}
nZ=gk
gv:n0=nZ
goto gl
gu:nZ=gk|65536
goto gv
gm: *_i32(a,uint32(c)+308)=aS
*_i32(a,uint32(c)+312)=bw
gp=gl-3
n2=bw
goto gt
gp:n1=aS-1
goto gq
gr:gn=gj
goto gs
c3:p=s
q=i
goto a
c4:oa=n8
goto c5
cd:base.MemoryCopy(m,l+3,g,e)
goto ce
cc:y=b
ak=ar
bN=X
a3=as
a4=S
al=dh
am=i
bO=o
bP=d
bQ=k
bR=v
a5=au
bS=D
bT=T
bU=K
bV=U
bW=V
bX=W
goto m
br:gr=Fn14821(m,b,g,e)
a=m.M
tX=m.ExcPending
if tX!=0{goto y
}
if 4294967176<uint32(gr){goto gw
}
if gr==1{goto gx
}
t2= *_i32(a,uint32(b)+764)
t3= *_i32(a,uint32(b)+768)
oe=0
*_i32(a,uint32(i)+20)=oe
*_i32(a,uint32(i)+16)=K
af=(t3-t2)>>3
if 5<=uint32(af){goto gy
}
di=oe
gz:op= *_i32(a,uint32(b)+2152)
oq= *_i32(a,uint32(op)+uint32(_consts[65]))
qR= *_i64(a,uint32(op)+uint32(_consts[66]))
bY=0
*_i64(a,uint32(d))=bY
*_i64(a,uint32(d)+8)=bY
*_i64(a,uint32(d)+16)=bY
*_i64(a,uint32(d)+24)=bY
*_i64(a,uint32(d)+32)=bY
or=0
*_i32(a,uint32(d)+40)=or
*_i64(a,uint32(i)+16)=qR
*_i32(a,uint32(i)+24)=oq
*_i64(a,uint32(i))=qR
*_i32(a,uint32(i)+8)=oq
if di==or{goto gA
}
v6= *_i64(a,uint32(k))
*_i64(a,uint32(o))=v6
v7= *_i64(a,uint32(k)+8)
*_i64(a,uint32(o)+8)=v7
v8= *_i64(a,uint32(k)+16)
*_i64(a,uint32(o)+16)=v8
v9= *_i64(a,uint32(k)+24)
*_i64(a,uint32(o)+24)=v9
wa= *_i64(a,uint32(k)+32)
*_i64(a,uint32(o)+32)=wa
uc= *_i32(a,uint32(k)+40)
*_i32(a,uint32(o)+40)=uc
ag= *_i32(a,uint32(b)+2716)
ud= *_i32(a,uint32(b)+800)
if ud==0{goto Z
}
ue= *_i32(a,uint32(b)+804)
if uint32(ue)<uint32(ag){goto Z
}
*_i32(a,uint32(b)+2664)=0
Z:bz= *_i32(a,uint32(b)+764)
*_i32(a,uint32(b)+2628)=bz
os=3
*_i32(a,uint32(b)+2632)=bz+ag<<(uint(os)%32)
uf= *_i32(a,uint32(b)+768)
if(uf-bz)>>(uint(os)%32)!=ag{goto gB
}
gC:gA=0
oA=gA
gB=g
gC=B
gD=l
dm=gA
gE=gA
gD:oB= *_i32(a,uint32(b)+2632)
aU= *_i32(a,uint32(b)+2628)
if oB!=aU{goto gE
}
gO=0
gF:if di==dm{goto gG
}
o2=K+dm<<2
G= *_i32(a,uint32(o2))
gP= *_i32(a,uint32(o2+4))
dr=0
uz= *_i32(a,uint32(k)+40)
*_i32(a,uint32(d)+40)=uz
wb= *_i64(a,uint32(k)+32)
*_i64(a,uint32(d)+32)=wb
wc= *_i64(a,uint32(k)+24)
*_i64(a,uint32(d)+24)=wc
wd= *_i64(a,uint32(k)+16)
*_i64(a,uint32(d)+16)=wd
we= *_i64(a,uint32(k)+8)
*_i64(a,uint32(d)+8)=we
wf= *_i64(a,uint32(k))
*_i64(a,uint32(d))=wf
if G!=0{goto gH
}
gI:uI= *_i32(a,uint32(k)+36)
if uI==0{goto aa
}
pb= *_i32(a,uint32(k)+40)
if base.B2i32(uint32(G)<=uint32(pb))&base.B2i32(uint32(pb)<uint32(gP))==0{goto gJ
}
uJ= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=uJ-G
aa:pc= *_i32(a,uint32(k))
gW=3
dw=pc+G<<(uint(gW)%32)
*_i32(a,uint32(d))=dw
pd= *_i32(a,uint32(k))
gX=pd+gP<<(uint(gW)%32)
*_i32(a,uint32(d)+4)=gX
uK= *_i32(a,uint32(k)+4)
if(uK-pd)>>(uint(gW)%32)!=gP{goto gK
}
gL:uS= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=uS+G
uT= *_i32(a,uint32(d)+20)
*_i32(a,uint32(d)+20)=uT+G
uU= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=uU+G
g5=gO
pm=0
gM:bF=Fn14824(m,b,o,i+16,i,gD,gC,gB,g5,pm,1)
a=m.M
if 4294967176<uint32(bF){goto gN
}
uV= *_i32(a,uint32(d)+40)
*_i32(a,uint32(o)+40)=uV
wg= *_i64(a,uint32(d)+32)
*_i64(a,uint32(o)+32)=wg
wh= *_i64(a,uint32(d)+24)
*_i64(a,uint32(o)+24)=wh
wi= *_i64(a,uint32(d)+16)
*_i64(a,uint32(o)+16)=wi
wj= *_i64(a,uint32(d)+8)
*_i64(a,uint32(o)+8)=wj
wk= *_i64(a,uint32(d))
*_i64(a,uint32(o))=wk
pn=bF+oA
po=dm+1
if uint32(po)<=uint32(di){oA=pn
gB=g5+gB
gC=gC-bF
gD=bF+gD
dm=po
gE=gO+gE
goto gD
}
pp= *_i32(a,uint32(b)+2152)
uW= *_i32(a,uint32(i)+24)
*_i32(a,uint32(pp)+uint32(_consts[65]))=uW
wl= *_i64(a,uint32(i)+16)
*_i64(a,uint32(pp)+uint32(_consts[66]))=wl
ah=pn
r:if uint32(ah)<4294967177{y=b
ak=ar
bN=X
a3=as
a4=S
al=ah
am=i
bO=o
bP=d
bQ=k
bR=v
a5=au
bS=D
bT=T
bU=K
bV=U
bW=V
bX=W
goto m
}
p=ah
q=i
goto a
gw:p=gr
q=i
goto a
gx:od= *_i32(a,uint32(b)+2152)
tY= *_i32(a,uint32(od)+uint32(_consts[48]))
if tY==2{goto gO
}
gP:tZ= *_i32(a,uint32(b)+740)
if tZ!=0{goto gQ
}
gs=e+3
if uint32(B)<uint32(gs){p=ck
q=i
goto a
}
t0=int32(uint32(e)>>13)
*_u8(a,uint32(l)+2)=uint8(t0)
t1=z|e<<3
*_u16(a,uint32(l))=uint16(t1)
if e==0{goto gR
}
base.MemoryCopy(m,l+3,g,e)
ah=gs
goto r
gO: *_i32(a,uint32(od)+uint32(_consts[48]))=1
goto gP
gQ:p= -106
q=i
goto a
gR:ah=gs
goto r
gy:bx=i+16
of=0
t4=m.G0
t5=m.G4
if t4-t5<65536{goto gS
}
t6=m.G0
m.G0=t6-32
if uint32(af-of)<300{goto c
}
og=b+2584
oh=b+2540
oi=b+2496
t7= *_i32(a,uint32(bx)+4)
by=of
oj=t7
gT:if 195<uint32(oj){goto c
}
Fn14818(m,oi,k,by,af)
a=m.M
aT=int32(uint32(by+af)>>1)
Fn14818(m,oh,k,by,aT)
a=m.M
Fn14818(m,og,k,aT,af)
a=m.M
ok=Fn14833(m,oi,b)
a=m.M
ol=Fn14833(m,oh,b)
a=m.M
om=Fn14833(m,og,b)
a=m.M
if 4294967176<uint32(ok){goto c
}
if 4294967176<uint32(ol){goto c
}
if 4294967176<uint32(om){goto c
}
if uint32(ok)<=uint32(ol+om){goto c
}
Fn14823(m,bx,by,aT,b,k)
a=m.M
gt= *_i32(a,uint32(bx)+4)
if 195<uint32(gt){goto c
}
on=gt+1
*_i32(a,uint32(bx)+4)=on
t8= *_i32(a,uint32(bx))
*_i32(a,uint32(t8+gt<<2))=aT
if 299<uint32(af-aT){by=aT
oj=on
goto gT
}
c:t9=m.G0
m.G0=t9+32
ua= *_i32(a,uint32(i)+16)
oo= *_i32(a,uint32(i)+20)
*_i32(a,uint32(ua+oo<<2))=af
di=oo
goto gz
gS:base.Wasm_trap_unreachable()
for{}
gA:ub=Fn14824(m,b,k,i+16,i,l,B,g,e,z,0)
a=m.M
ah=ub
goto r
gB:if ag==0{goto gU
}
gu= *_i32(a,uint32(b)+2668)
gv=0
if ag!=1{goto gV
}
gy=gv
oy=gv
gW:uk=int32(*_u16(a,uint32(bz+gy<<3)+4))
gz=oy+uk
if gy!=gu{dl=gz
goto I
}
ul= *_i32(a,uint32(b)+2664)
if ul==1{goto gX
}
oz=gz
gY:dl=oz
I:um= *_i32(a,uint32(b)+2636)
*_i32(a,uint32(b)+2640)=um+dl
goto gC
gU:dl=0
goto I
gV:dj=bz+12
ot=gv
bA=0
gZ:ug=int32(*_u16(a,uint32(dj-8)))
gw=ot+ug
if bA==gu{goto g0
}
ov=gw
g1:ui=int32(*_u16(a,uint32(dj)))
gx=ov+ui
if gu==bA+1{goto g2
}
dk=gx
g3:ox=bA+2
if ox!=ag&-2{dj=dj+16
ot=dk
bA=ox
goto gZ
}
if ag&1==0{dl=dk
goto I
}
gy=bA+2
oy=dk
goto gW
g0:uh= *_i32(a,uint32(b)+2664)
if uh==1{goto g4
}
ou=gw
g5:ov=ou
goto g1
g4:ou=gw+65536
goto g5
g2:uj= *_i32(a,uint32(b)+2664)
if uj==1{goto g6
}
ow=gx
g7:dk=ow
goto g3
g6:ow=gx+65536
goto g7
gX:oz=gz+65536
goto gY
gE:aV= *_i32(a,uint32(b)+2668)
gF=oB-aU
gG=gF>>3
oC=gG-1
if oC==0{goto g8
}
oE=0
dn=aU+12
bB=oE
oF=oE
g9:un=int32(*_u16(a,uint32(dn-8)))
gH=oF+un
if bB==aV{goto ha
}
oH=gH
hb:up=int32(*_u16(a,uint32(dn)))
gI=oH+up
if aV==bB+1{goto hc
}
do=gI
hd:oJ=bB+2
if oJ!=gG&-2{dn=dn+16
bB=oJ
oF=do
goto g9
}
if gF&8==0{gL=do
goto ab
}
oK=do
gJ=bB+2
he:ur=int32(*_u16(a,uint32(aU+gJ<<3)+4))
gK=ur+oK
if aV!=gJ{gL=gK
goto ab
}
us= *_i32(a,uint32(b)+2664)
if us==1{goto hf
}
oL=gK
hg:gL=oL
ab:if oC==0{goto hh
}
oN=0
dp=aU+14
oO=oN
bC=oN
hi:ut=int32(*_u16(a,uint32(dp-8)))
oP=oO+ut
oQ=oP+3
if bC==aV{goto hj
}
oS=oQ
hk:uv=int32(*_u16(a,uint32(dp)))
oT=oS+uv
oU=oT+3
if aV==bC+1{goto hl
}
dq=oU
hm:oW=bC+2
if oW!=gG&-2{dp=dp+16
oO=dq
bC=oW
goto hi
}
if gF&8==0{gN=dq
goto ac
}
oX=dq
gM=bC+2
hn:oY=3
ux=int32(*_u16(a,uint32(aU+gM<<(uint(oY)%32))+6))
oZ=ux+oX
o0=oZ+oY
if aV!=gM{gN=o0
goto ac
}
uy= *_i32(a,uint32(b)+2664)
if uy==2{goto ho
}
o1=o0
hp:gN=o1
ac:gO=gN+gL
goto gF
g8:oD=0
oK=oD
gJ=oD
goto he
ha:uo= *_i32(a,uint32(b)+2664)
if uo==1{goto hq
}
oG=gH
hr:oH=oG
goto hb
hq:oG=gH+65536
goto hr
hc:uq= *_i32(a,uint32(b)+2664)
if uq==1{goto hs
}
oI=gI
ht:do=oI
goto hd
hs:oI=gI+65536
goto ht
hf:oL=gK+65536
goto hg
hh:oM=0
oX=oM
gM=oM
goto hn
hj:uu= *_i32(a,uint32(b)+2664)
if uu==2{goto hu
}
oR=oQ
hv:oS=oR
goto hk
hu:oR=oP+65539
goto hv
hl:uw= *_i32(a,uint32(b)+2664)
if uw==2{goto hw
}
oV=oU
hx:dq=oV
goto hm
hw:oV=oT+65539
goto hx
ho:o1=oZ+65539
goto hp
gG:g5=e-gE
pm=z
goto gM
gH:uA= *_i32(a,uint32(k))
o3=uA+G<<3
ds= *_i32(a,uint32(d))
if o3==ds{goto hy
}
gQ= *_i32(a,uint32(d)+40)
gR=o3-ds
if gR!=8{goto hz
}
o9=dr
gU=dr
hA:uF=int32(*_u16(a,uint32(ds+gU<<3)+4))
gV=o9+uF
if gU!=gQ{dv=gV
goto J
}
uG= *_i32(a,uint32(d)+36)
if uG==1{goto hB
}
pa=gV
hC:dv=pa
J:uH= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=uH+dv
goto gI
hy:dv=dr
goto J
hz:o4=dr
dt=ds+12
bD=0
hD:uB=int32(*_u16(a,uint32(dt-8)))
gS=o4+uB
if bD==gQ{goto hE
}
o6=gS
hF:uD=int32(*_u16(a,uint32(dt)))
gT=o6+uD
if gQ==bD+1{goto hG
}
du=gT
hH:o8=bD+2
if o8!=gR>>3&-2{o4=du
dt=dt+16
bD=o8
goto hD
}
if gR&8==0{dv=du
goto J
}
o9=du
gU=bD+2
goto hA
hE:uC= *_i32(a,uint32(d)+36)
if uC==1{goto hI
}
o5=gS
hJ:o6=o5
goto hF
hI:o5=gS+65536
goto hJ
hG:uE= *_i32(a,uint32(d)+36)
if uE==1{goto hK
}
o7=gT
hL:du=o7
goto hH
hK:o7=gT+65536
goto hL
hB:pa=gV+65536
goto hC
gJ: *_i32(a,uint32(d)+36)=0
goto aa
gK:if gX==dw{goto hM
}
gY= *_i32(a,uint32(d)+40)
gZ=0
g0=gX-dw
if g0!=8{goto hN
}
pk=gZ
g3=gZ
hO:uP=int32(*_u16(a,uint32(dw+g3<<3)+4))
g4=pk+uP
if g3!=gY{dz=g4
goto K
}
uQ= *_i32(a,uint32(d)+36)
if uQ==1{goto hP
}
pl=g4
hQ:dz=pl
K:uR= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+12)=uR+dz
goto gL
hM:dz=0
goto K
hN:pe=3
pf=gZ
dx=G<<(uint(pe)%32)+pc+12
bE=0
hR:uL=int32(*_u16(a,uint32(dx-8)))
g1=pf+uL
if bE==gY{goto hS
}
ph=g1
hT:uN=int32(*_u16(a,uint32(dx)))
g2=ph+uN
if gY==bE+1{goto hU
}
dy=g2
hV:pj=bE+2
if pj!=g0>>(uint(pe)%32)&-2{pf=dy
dx=dx+16
bE=pj
goto hR
}
if g0&8==0{dz=dy
goto K
}
pk=dy
g3=bE+2
goto hO
hS:uM= *_i32(a,uint32(d)+36)
if uM==1{goto hW
}
pg=g1
hX:ph=pg
goto hT
hW:pg=g1+65536
goto hX
hU:uO= *_i32(a,uint32(d)+36)
if uO==1{goto hY
}
pi=g2
hZ:dy=pi
goto hV
hY:pi=g2+65536
goto hZ
hP:pl=g4+65536
goto hQ
gN:ah=bF
goto r
bs:if ps!=0{bM= -106
goto l
}
bL=0
goto B
bt:dA=b+740
pt=0
pu= *_i32(a,uint32(ai)+4)
g9= *_i32(a,uint32(ai))
ha=(pu-g9)>>3
pv=ha+1
uY= *_i32(a,uint32(dA)+12)
hb= *_i32(a,uint32(dA)+8)
if uint32(pv)<=uint32(uY-hb){goto h0
}
hi= -70
h1:if 4294967176<uint32(hi){bM=hi
goto l
}
wn= *_i64(a,uint32(b)+2152)
*_i64(a,uint32(b)+2152)=base.I64_rotl(wn,int64(32))
a2=0
goto bC
h0:uZ= *_i32(a,uint32(ai)+8)
u0= *_i32(a,uint32(ai)+12)
u1= *_i32(a,uint32(dA)+4)
pw=u1+hb<<4
u2=m.G0
A=u2-16
u3= *_i32(a,uint32(g8)+uint32(_consts[65]))
*_i32(a,uint32(A)+8)=u3
wm= *_i64(a,uint32(g8)+uint32(_consts[66]))
*_i64(a,uint32(A))=wm
if pu!=g9{goto h2
}
pQ=pt
h3: *_i32(a,uint32(dA)+8)=hb+pv
hh=pw+ha<<4
pR=0
*_i32(a,uint32(hh)+8)=pR
*_i32(a,uint32(hh)+4)=u0-(pQ+uZ)
*_i32(a,uint32(hh))=pR
hi=0
goto h1
h2:u4= *_i32(a,uint32(ai)+40)
u5= *_i32(a,uint32(A)+8)
u6= *_i32(a,uint32(A)+4)
u7= *_i32(a,uint32(A))
H=pw
bG=g9
aW=u7
px=pt
hc=u4
hd=u5
dB=u6
py=ha
h4:pz=H+12
pA=0
*_i32(a,uint32(pz))=pA
pB=4
pC=H+pB
bH=int32(*_u16(a,uint32(bG+pB)))
*_i32(a,uint32(pC))=bH
pD=H+8
pE=int32(*_u16(a,uint32(bG+6)))
*_i32(a,uint32(pD))=pE+3
if hc==pA{goto h5
}
h6:dC=bH
ad:O= *_i32(a,uint32(bG))
if uint32(O-1)<=2{goto h7
}
pG=3
pH=O-pG
*_i32(a,uint32(H))=pH
if uint32(O)<=uint32(pG){goto s
}
hf=pH
hg=dB
h8: *_i32(a,uint32(A)+4)=aW
*_i32(a,uint32(A)+8)=hg
*_i32(a,uint32(A))=hf
pK=hf
pL=hg
pM=aW
h9:pN=1
pO=px+dC
pP=py-pN
if pP!=0{H=H+16
bG=bG+8
aW=pK
px=pO
hc=hc-pN
hd=pL
dB=pM
py=pP
goto h4
}
pQ=pO
goto h3
h5:u8= *_i32(a,uint32(ai)+36)
switch u8-1{case 0:goto ia
case 1:default:dC=bH
goto ad
}
*_i32(a,uint32(pD))=pE+65539
goto h6
ia:pF=bH|65536
*_i32(a,uint32(pC))=pF
dC=pF
goto ad
s:he=O-base.B2i32(bH!=0)
switch he{case 0:pK=aW
pL=hd
pM=dB
goto h9
default:case 3:goto ib
}
vb= *_i32(a,uint32(A+he<<2))
pI=vb
ic:if he==1{goto id
}
pJ=dB
ie:hf=pI
hg=pJ
goto h8
ig:va= *_i32(a,uint32(A+O<<2))
*_i32(a,uint32(H))=va
goto s
h7: *_i32(a,uint32(pz))=O
if dC!=0{goto ih
}
if O!=3{goto ig
}
*_i32(a,uint32(H))=aW-1
goto s
ih:u9= *_i32(a,uint32(A+O<<2-4))
*_i32(a,uint32(H))=u9
goto s
ib:pI=aW-1
goto ic
id:pJ=hd
goto ie
bu:aj=aX
goto z
bv:pV=pT
goto bw
bx:pW=aX
goto by
A:if 4294967174<uint32(aj-2){bL=aj
goto B
}
wo= *_i64(a,uint32(b)+2152)
*_i64(a,uint32(b)+2152)=base.I64_rotl(wo,int64(32))
bL=aj
goto B
bz:hk=g+bI
pX=g+1
if 5<=uint32(bI){goto ii
}
aY=pX
bJ=g
ij:if uint32(hk-1)<=uint32(aY){aZ=aY
hm=bJ
goto ae
}
vi=int32(*_u16(a,uint32(bJ)))
vj=int32(*_u16(a,uint32(aY)))
if vi!=vj{aZ=aY
hm=bJ
goto ae
}
p5=2
aZ=aY+p5
hm=bJ+p5
ae:if uint32(aZ)<uint32(hk){goto ik
}
p6=aZ
il:hn=p6-pX
af:p7=0
if hn!=bI-1{a1=p7
goto d
}
bK=p7
goto bA
im:hn=int32(uint32(base.I32_ctz(pY^pZ))>>3)
goto af
ii:pY= *_i32(a,uint32(g))
pZ= *_i32(a,uint32(g)+1)
if pY!=pZ{goto im
}
hl=0
in:dD=g+hl
p0=dD+5
if uint32(hk-3)<=uint32(p0){goto io
}
p1=4
p2=hl+p1
p3= *_i32(a,uint32(dD+p1))
p4= *_i32(a,uint32(p0))
if p3==p4{hl=p2
goto in
}
hn=int32(uint32(base.I32_ctz(p3^p4))>>3)+p2
goto af
io:aY=dD+5
bJ=dD+4
goto ij
ik:vk=int32(*_u8(a,uint32(hm)))
vl=int32(*_u8(a,uint32(aZ)))
p6=aZ+base.B2i32(vk==vl)
goto il
bD:p=a2
q=i
goto a
bF:ho=z|e<<3|2
goto bG
bE:dF=e+3
if uint32(B)<uint32(dF){p=ck
q=i
goto a
}
vs=int32(uint32(e)>>13)
*_u8(a,uint32(l)+2)=uint8(vs)
vt=z|e<<3
*_u16(a,uint32(l))=uint16(vt)
if e!=0{goto ip
}
iq:if uint32(dF)<4294967177{y=b
ak=ar
bN=X
a3=as
a4=S
al=dF
am=i
bO=o
bP=d
bQ=k
bR=v
a5=au
bS=D
bT=T
bU=K
bV=U
bW=V
bX=W
goto m
}
p=dF
q=i
goto a
ip:base.MemoryCopy(m,g6,g,e)
goto iq
a9:qd= -72
goto ba
bb:qe=qd
goto bc
}
func Fn16318(m*base.Module)int32{return 167
}
func Fn18345(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var av,ma,mb,cK,mc,md,me,cL,mf,mg,mh,cM,mi,f,mj,c int32
var mk,ml,mm,t,bI,cN,br,cO,cP,cQ,cR,cS,cT,cU,cV,cW int32
var cX,cY,cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,mn,z int32
var db,j,dc,dd,de,bJ,df,bK,dg,dh,di,bL,dj,dk,dl,bM int32
var dm,dn,do,bN,dp,dq,dr,bO,ds,dt,du,bP,dv,dw,dx,dy int32
var dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO int32
var dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4 int32
var d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek int32
var r,el,s,em,en,eo,bQ,ep,bR,eq,er,es,et,bS,bT,u int32
var v,eu,P,ev,ew,bU,ex,bV,ey,ez,eA,eB,bW,bX,eC,eD int32
var eE,eF,eG,eH,eI,eJ,eK,eL,eM,eN,eO,eP,eQ,eR,eS,eT int32
var eU,eV,mo,eW,eX,mp,eY,eZ,mq,e0,e1,mr,e2,e3,ms,e4 int32
var e5,mt,e6,e7,mu,e8,e9,mv,fa,fb,mw,fc,fd,mx,fe,ff int32
var k,fg,Q,fh,fi,bY,fj,bZ,fk,fl,fm,fn,b0,b1,l,fo int32
var R,fp,fq,b2,fr,b3,fs,ft,fu,fv,b4,b5,fw,fx,b6,p int32
var fy,fz,fA,fB,fC,fD,fE,fF,fG,b7,b8,w,x,aI,fH,my int32
var fI,mz,aJ,mA,b9,mB,fJ,bs,ca,mC,aK,fK,mD,cb,mE,mF int32
var aL,mG,mH,fL,mI,aM,fM,mJ,fN,mK,mL,aN,mM,mN,mO,aO int32
var mP,mQ,fO,mR,aP,mS,mT,mU,aQ,mV,fP,mW,mX,bt,mY,mZ int32
var m0,m1,m2,fQ,aR,fR,m3,fS,m4,m5,m6,fT,fU,m7,m8,fV int32
var m9,na,b,S,aS,fW,fX,fY,fZ,f0,f1,aw,T,f2,f3,f4 int32
var bu,cc,cd,A,ce,nb,n,ax,ay,cf,cg,ch,f5,nc,f6,q int32
var nd,ne,nf,ng,nh,ni,nj,f7,nk,nl,f8,nm int32
var f9,nn,no,np,nq,nr,ns,nt,nu,nv,nw,nx,ny,nz,nA,nB int64
var nC,nD,nE,nF,nG,nH,nI,nJ,nK,nL,nM,nN,nO,ga,aT,gb int64
var aU,gc,az,gd,aV,nP,ge,gf,gg,gh,aW,gi,nQ,gj,gk,nR int64
var gl,gm,gn,gp,gq,gr,gs,gt,nS,nT,gu,gv,gw,gx,nU,gy int64
var gz,nV,nW,gA,gB,nX,nY,o,nZ,n0,n1,n2,n3,U,ci,V int64
var aA,aB,B,af,C,ag,bv,D,cj,bw,aX,aY,ck,gC,ah,gD int64
var ai,gE,aZ,gF,a0,gG,gH,a1,n4,gI,cl,cm,gJ,gK,gL,gM int64
var gN,gO,gP,n5,gQ,gR,a2,n6,gS,gT,n7,gU,gV,gW,n8,gX int64
var gY,gZ,n9,oa,g0,g1,ob,g2,g3,oc,od,W,cn,X,aC,aD int64
var E,aj,F,ak,bx,G,co,by,a3,a4,cp,g4,al,g5,am,g6 int64
var a5,g7,a6,g8,g9,a7,oe,ha,cq,cr,hb,hc,hd,he,hf,hg int64
var hh,of,hi,hj,a8,og,hk,hl,oh,hm,hn,ho,oi,hp,hq,hr int64
var oj,ok,hs,ht,ol,hu,hv,om,on,Y,cs,Z,aE,aF,H,an int64
var I,ao,bz,J,ct,bA,a9,ba,cu,hw,ap,hx,aq,hy,bb,hz int64
var bc,hA,hB,bd,oo,hC,cv,cw,hD,hE,hF,hG,hH,hI,hJ,op int64
var hK,hL,be,oq,hM,hN,or,hO,hP,hQ,os,hR,hS,hT,ot,ou int64
var hU,hV,ov,hW,hX,ow,ox,aa,cx,ab,aG,aH,K,ar,L,as int64
var bB,N,cy,bC,bf,bg,cz,hY,at,hZ,au,h0,bh,h1,bi,h2 int64
var h3,bj,oy,h4,cA,cB,h5,h6,h7,h8,h9,ia,ib,oz,ic,id int64
var bk,oA,ie,ig,oB,ih,ii,ij,oC,ik,il,im,oD,oE,in,io int64
var oF,ip,iq,oG,oH,y,ir,is,bl,it,bm,iu,bn,iv,bo,iw int64
var bp,bq,ix,iy,iz,iA,iB,iC,iD,iE,iF,iG,iH,iI,iJ,iK int64
var oI,oJ,ac,oK,ad,oL,ae,oM,oN,oO,oP,oQ,oR,oS,oT,oU int64
var oV,oW,oX,oY,oZ,o0,o1,o2,o3,o4,o5,o6,o7,o8,o9,pa int64
var pb,pc,pd,O,iL,iM,iN,iO,iP,iQ,iR,iS,pe,pf,pg,ph int64
var pi,pj,pk,pl,iT,iU,iV,g,h,iW,iX,cC,iY,iZ,i0,i1 int64
var cD,i2,i3,i4,cE,i5,i6,i7,i8,cF,i9,ja,jb,jc,cG,jd int64
var je,jf,jg,cH,jh,ji,jj,jk,cI,jl,jm,jn,jo,cJ,jp,jq int64
var jr,js,jt,ju,jv,jw,jx,jy,jz,jA,jB,jC,jD,jE,jF,jG int64
var jH,jI,jJ,jK,jL,jM,jN,jO,jP,jQ,jR,jS,jT,jU,jV,jW int64
var jX,d,jY,jZ,e,j0,j1,j2,j3,j4,j5,j6,j7,j8,j9,ka int64
var kb,kc,i,kd,ke,kf,kg,bD,kh,ki,kj,kk,kl,km,kn,ko int64
var kp,kq,kr,ks,kt,ku,pm,pn,kv,po,pp,kw,pq,pr,kx,ky int64
var ps,pt,kz,pu,pv,pw,px,py,pz,kA,pA,pB,kB,kC,kD,pC int64
var pD,kE,pE,pF,kF,pG,pH,kG,kH,pI,pJ,kI,pK,pL,pM,pN int64
var pO,pP,kJ,pQ,pR,kK,kL,kM,pS,pT,kN,pU,pV,kO,pW,pX int64
var kP,kQ,pY,pZ,kR,p0,p1,p2,p3,p4,p5,kS,p6,p7,kT,kU int64
var kV,p8,p9,kW,qa,qb,kX,qc,qd,kY,kZ,qe,qf,k0,qg,qh int64
var qi,qj,qk,ql,k1,qm,qn,k2,k3,k4,qo,qp,k5,qq,qr,k6 int64
var qs,qt,k7,k8,qu,qv,k9,qw,qx,la,qy,qz,qA,qB,qC,qD int64
var lb,lc,ld,le,lf,lg,lh,li,lj,lk,ll,lm,ln,lo,lp,lq int64
var lr,ls,lt,lu,lv,lw,lx,ly,lz,lA,lB,lC,lD,lE,lF,lG int64
var lH,lI,lJ,lK,lL,lM,lN,lO,lP,lQ,lR,lS,lT,lU,lV,lW int64
var lX,lY,lZ,qE,qF,qG,qH,qI,qJ,qK,qL,qM,l6,qN,qO,qP int64
var qQ,qR,qS,qT,qU,bE,bF,qV,qW,qX,bG,bH,l7,l8,qY,qZ int64
var q0,q1,q2,q3,q4,q5,l9 int64
_=qE
if l1==0{goto c
}
if l0==0{goto c
}
av= *_i32(a,uint32(l1)+68)
if av!=0{goto f
}
c:Fn17928(m)
a=m.M
ma=m.ExcPending
if ma!=0{goto a
}
Fn17929(m,9118763,116,8413525)
a=m.M
mb=m.ExcPending
if mb!=0{goto a
}
cK=0
Fn17930(m,57,128,cK,cK)
a=m.M
mc=m.ExcPending
if mc!=0{goto a
}
return 0
f:if l2==32{goto d
}
if l2==56{goto d
}
Fn17928(m)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
Fn17929(m,9118763,122,8413525)
a=m.M
me=m.ExcPending
if me!=0{goto a
}
cL=0
Fn17930(m,57,105,cL,cL)
a=m.M
mf=m.ExcPending
if mf==0{return 0
}
a:return 0
d:if l3==0{goto b
}
if uint32(l5)<uint32(l2){goto g
}
f=l0+9
if l2==32{goto h
}
na=m.G0
b=na-576
m.G0=b
S=b+384
oI=int64(*_u32(a,uint32(f)))
oJ=int64(*_u8(a,uint32(f)+4))
ac=32
oK=int64(*_u8(a,uint32(f)+5))
ad=40
oL=int64(*_u8(a,uint32(f)+6))
ae=48
*_i64(a,uint32(S))=oI|oJ<<(uint(ac)%64)|oK<<(uint(ad)%64)|oL<<(uint(ae)%64)
oM=int64(*_u32(a,uint32(f)+7))
oN=int64(*_u8(a,uint32(f)+11))
oO=int64(*_u8(a,uint32(f)+12))
oP=int64(*_u8(a,uint32(f)+13))
*_i64(a,uint32(S)+8)=oM|oN<<(uint(ac)%64)|oO<<(uint(ad)%64)|oP<<(uint(ae)%64)
oQ=int64(*_u32(a,uint32(f)+14))
oR=int64(*_u8(a,uint32(f)+18))
oS=int64(*_u8(a,uint32(f)+19))
oT=int64(*_u8(a,uint32(f)+20))
*_i64(a,uint32(S)+16)=oQ|oR<<(uint(ac)%64)|oS<<(uint(ad)%64)|oT<<(uint(ae)%64)
oU=int64(*_u32(a,uint32(f)+21))
oV=int64(*_u8(a,uint32(f)+25))
oW=int64(*_u8(a,uint32(f)+26))
oX=int64(*_u8(a,uint32(f)+27))
*_i64(a,uint32(S)+24)=oU|oV<<(uint(ac)%64)|oW<<(uint(ad)%64)|oX<<(uint(ae)%64)
oY=int64(*_u32(a,uint32(f)+28))
oZ=int64(*_u8(a,uint32(f)+32))
o0=int64(*_u8(a,uint32(f)+33))
o1=int64(*_u8(a,uint32(f)+34))
*_i64(a,uint32(S)+32)=oY|oZ<<(uint(ac)%64)|o0<<(uint(ad)%64)|o1<<(uint(ae)%64)
o2=int64(*_u32(a,uint32(f)+35))
o3=int64(*_u8(a,uint32(f)+39))
o4=int64(*_u8(a,uint32(f)+40))
o5=int64(*_u8(a,uint32(f)+41))
*_i64(a,uint32(S)+40)=o2|o3<<(uint(ac)%64)|o4<<(uint(ad)%64)|o5<<(uint(ae)%64)
o6=int64(*_u32(a,uint32(f)+42))
o7=int64(*_u8(a,uint32(f)+46))
o8=int64(*_u8(a,uint32(f)+47))
o9=int64(*_u8(a,uint32(f)+48))
*_i64(a,uint32(S)+48)=o6|o7<<(uint(ac)%64)|o8<<(uint(ad)%64)|o9<<(uint(ae)%64)
pa=int64(*_u32(a,uint32(f)+49))
pb=int64(*_u8(a,uint32(f)+53))
pc=int64(*_u8(a,uint32(f)+54))
pd=int64(*_u8(a,uint32(f)+55))
*_i64(a,uint32(S)+56)=pa|(pb<<(uint(ac)%64)|pc<<(uint(ad)%64))|pd&255<<(uint(ae)%64)
O=0
*_i64(a,uint32(b)+256)=O
*_i64(a,uint32(b)+264)=O
*_i64(a,uint32(b)+272)=O
*_i64(a,uint32(b)+280)=O
*_i64(a,uint32(b)+288)=O
*_i64(a,uint32(b)+296)=O
*_i64(a,uint32(b)+304)=O
*_i64(a,uint32(b)+312)=O
iL= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(b)+376)=iL
iM= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(b)+368)=iM
iN= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(b)+360)=iN
iO= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(b)+352)=iO
iP= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(b)+344)=iP
iQ= *(*int64)(unsafe.Add(a,_consts[78]))
*_i64(a,uint32(b)+336)=iQ
iR= *(*int64)(unsafe.Add(a,_consts[79]))
*_i64(a,uint32(b)+328)=iR
iS= *(*int64)(unsafe.Add(a,_consts[80]))
*_i64(a,uint32(b)+320)=iS
pe= *_i64(a,uint32(b)+440)
*_i64(a,uint32(b)+248)=pe
pf= *_i64(a,uint32(b)+432)
*_i64(a,uint32(b)+240)=pf
pg= *_i64(a,uint32(b)+424)
*_i64(a,uint32(b)+232)=pg
ph= *_i64(a,uint32(b)+416)
*_i64(a,uint32(b)+224)=ph
pi= *_i64(a,uint32(b)+408)
*_i64(a,uint32(b)+216)=pi
pj= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+208)=pj
pk= *_i64(a,uint32(b)+392)
*_i64(a,uint32(b)+200)=pk
pl= *_i64(a,uint32(b)+384)
*_i64(a,uint32(b)+192)=pl
*_i64(a,uint32(b)+184)=iL
*_i64(a,uint32(b)+176)=iM
*_i64(a,uint32(b)+168)=iN
*_i64(a,uint32(b)+160)=iO
*_i64(a,uint32(b)+152)=iP
*_i64(a,uint32(b)+144)=iQ
*_i64(a,uint32(b)+136)=iR
*_i64(a,uint32(b)+128)=iS
aS=447
iT=O
i:iU= *_i64(a,uint32(b)+192)
iV= *_i64(a,uint32(b)+320)
fW=int32(uint32(aS)>>3)
fX=int32(*_u8(a,uint32(av+fW)))
if aS==447{goto j
}
fY=fX
k:if fW!=0{goto l
}
fZ=fX&252
m:f0=1
g=0-base.I64_extend_i32_u(int32(uint32(fZ&255)>>(uint(aS&7)%32))&f0)
h=iT^g
*_i64(a,uint32(b)+512)=h
iW=h&(iU^iV)
iX=iU^iW
*_i64(a,uint32(b)+192)=iX
cC=iV^iW
*_i64(a,uint32(b)+320)=cC
iY= *_i64(a,uint32(b)+328)
iZ= *_i64(a,uint32(b)+200)
*_i64(a,uint32(b)+512)=h
i0=h&(iY^iZ)
i1=iZ^i0
*_i64(a,uint32(b)+200)=i1
cD=iY^i0
*_i64(a,uint32(b)+328)=cD
i2= *_i64(a,uint32(b)+208)
i3= *_i64(a,uint32(b)+336)
*_i64(a,uint32(b)+512)=h
i4=h&(i2^i3)
cE=i3^i4
*_i64(a,uint32(b)+336)=cE
i5=i2^i4
*_i64(a,uint32(b)+208)=i5
i6= *_i64(a,uint32(b)+216)
i7= *_i64(a,uint32(b)+344)
*_i64(a,uint32(b)+512)=h
i8=h&(i6^i7)
cF=i7^i8
*_i64(a,uint32(b)+344)=cF
i9=i6^i8
*_i64(a,uint32(b)+216)=i9
ja= *_i64(a,uint32(b)+224)
jb= *_i64(a,uint32(b)+352)
*_i64(a,uint32(b)+512)=h
jc=h&(ja^jb)
cG=jb^jc
*_i64(a,uint32(b)+352)=cG
jd=ja^jc
*_i64(a,uint32(b)+224)=jd
je= *_i64(a,uint32(b)+232)
jf= *_i64(a,uint32(b)+360)
*_i64(a,uint32(b)+512)=h
jg=h&(je^jf)
cH=jf^jg
*_i64(a,uint32(b)+360)=cH
jh=je^jg
*_i64(a,uint32(b)+232)=jh
ji= *_i64(a,uint32(b)+240)
jj= *_i64(a,uint32(b)+368)
*_i64(a,uint32(b)+512)=h
jk=h&(ji^jj)
cI=jj^jk
*_i64(a,uint32(b)+368)=cI
jl=ji^jk
*_i64(a,uint32(b)+240)=jl
jm= *_i64(a,uint32(b)+248)
jn= *_i64(a,uint32(b)+376)
*_i64(a,uint32(b)+512)=h
jo=h&(jm^jn)
cJ=jn^jo
*_i64(a,uint32(b)+376)=cJ
jp=jm^jo
*_i64(a,uint32(b)+248)=jp
jq= *_i64(a,uint32(b)+128)
jr= *_i64(a,uint32(b)+256)
*_i64(a,uint32(b)+512)=h
js=h&(jq^jr)
jt=jq^js
*_i64(a,uint32(b)+128)=jt
ju= *_i64(a,uint32(b)+136)
jv= *_i64(a,uint32(b)+264)
*_i64(a,uint32(b)+512)=h
jw=h&(ju^jv)
jx=ju^jw
*_i64(a,uint32(b)+136)=jx
jy= *_i64(a,uint32(b)+144)
jz= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+512)=h
jA=h&(jy^jz)
jB=jy^jA
*_i64(a,uint32(b)+144)=jB
jC= *_i64(a,uint32(b)+152)
jD= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+512)=h
jE=h&(jC^jD)
jF=jC^jE
*_i64(a,uint32(b)+152)=jF
jG= *_i64(a,uint32(b)+160)
jH= *_i64(a,uint32(b)+288)
*_i64(a,uint32(b)+512)=h
jI=h&(jG^jH)
jJ=jG^jI
*_i64(a,uint32(b)+160)=jJ
jK= *_i64(a,uint32(b)+168)
jL= *_i64(a,uint32(b)+296)
*_i64(a,uint32(b)+512)=h
jM=h&(jK^jL)
jN=jK^jM
*_i64(a,uint32(b)+168)=jN
jO= *_i64(a,uint32(b)+176)
jP= *_i64(a,uint32(b)+304)
*_i64(a,uint32(b)+512)=h
jQ=h&(jO^jP)
jR=jO^jQ
*_i64(a,uint32(b)+176)=jR
jS= *_i64(a,uint32(b)+184)
jT= *_i64(a,uint32(b)+312)
*_i64(a,uint32(b)+512)=h
jU=h&(jS^jT)
jV=jS^jU
*_i64(a,uint32(b)+184)=jV
jW=jU^jT
jX=jW+cJ
d=72057594037927935
jY=jP^jQ
jZ=jY+cI
e=56
*_i64(a,uint32(b)+120)=jX&d+int64(uint64(jZ)>>(uint(e)%64))
j0=jL^jM
j1=cH+j0
*_i64(a,uint32(b)+112)=jZ&d+int64(uint64(j1)>>(uint(e)%64))
j2=int64(uint64(jX)>>(uint(e)%64))
j3=jH^jI
j4=j2+(cG+j3)
*_i64(a,uint32(b)+104)=j1&d+int64(uint64(j4)>>(uint(e)%64))
j5=jD^jE
j6=cF+j5
*_i64(a,uint32(b)+96)=j4&d+int64(uint64(j6)>>(uint(e)%64))
j7=jz^jA
j8=cE+j7
*_i64(a,uint32(b)+88)=j6&d+int64(uint64(j8)>>(uint(e)%64))
j9=jv^jw
ka=cD+j9
*_i64(a,uint32(b)+80)=j8&d+int64(uint64(ka)>>(uint(e)%64))
kb=jr^js
kc=cC+kb
*_i64(a,uint32(b)+72)=ka&d+int64(uint64(kc)>>(uint(e)%64))
*_i64(a,uint32(b)+64)=kc&d+j2
i=144115188075855870
kd=cJ-jW+i
ke=cI-jY+i
*_i64(a,uint32(b)+56)=kd&d+int64(uint64(ke)>>(uint(e)%64))
kf=cH-j0+i
*_i64(a,uint32(b)+48)=ke&d+int64(uint64(kf)>>(uint(e)%64))
kg=int64(uint64(kd)>>(uint(e)%64))
bD=144115188075855868
kh=kg+(cG-j3)+bD
*_i64(a,uint32(b)+40)=kf&d+int64(uint64(kh)>>(uint(e)%64))
ki=cF-j5+i
*_i64(a,uint32(b)+32)=kh&d+int64(uint64(ki)>>(uint(e)%64))
kj=cE-j7+i
*_i64(a,uint32(b)+24)=ki&d+int64(uint64(kj)>>(uint(e)%64))
kk=cD-j9+i
*_i64(a,uint32(b)+16)=kj&d+int64(uint64(kk)>>(uint(e)%64))
kl=cC-kb+i
*_i64(a,uint32(b)+8)=kk&d+int64(uint64(kl)>>(uint(e)%64))
*_i64(a,uint32(b))=kg+kl&d
km=jp-jV+i
kn=jl-jR+i
*_i64(a,uint32(b)+312)=km&d+int64(uint64(kn)>>(uint(e)%64))
ko=jh-jN+i
*_i64(a,uint32(b)+304)=kn&d+int64(uint64(ko)>>(uint(e)%64))
kp=int64(uint64(km)>>(uint(e)%64))
kq=kp+(jd-jJ)+bD
*_i64(a,uint32(b)+296)=ko&d+int64(uint64(kq)>>(uint(e)%64))
kr=i9-jF+i
*_i64(a,uint32(b)+288)=kq&d+int64(uint64(kr)>>(uint(e)%64))
ks=i5-jB+i
*_i64(a,uint32(b)+280)=kr&d+int64(uint64(ks)>>(uint(e)%64))
kt=i1-jx+i
*_i64(a,uint32(b)+272)=ks&d+int64(uint64(kt)>>(uint(e)%64))
ku=iX-jt+i
*_i64(a,uint32(b)+264)=kt&d+int64(uint64(ku)>>(uint(e)%64))
*_i64(a,uint32(b)+256)=ku&d+kp
f1=b+320
aw=b- -64
T=b+256
Fn18313(m,f1,aw,T)
a=m.M
pm= *_i64(a,uint32(b)+248)
pn= *_i64(a,uint32(b)+184)
kv=pm+pn
po= *_i64(a,uint32(b)+240)
pp= *_i64(a,uint32(b)+176)
kw=po+pp
*_i64(a,uint32(b)+312)=kv&d+int64(uint64(kw)>>(uint(e)%64))
pq= *_i64(a,uint32(b)+232)
pr= *_i64(a,uint32(b)+168)
kx=pq+pr
*_i64(a,uint32(b)+304)=kw&d+int64(uint64(kx)>>(uint(e)%64))
ky=int64(uint64(kv)>>(uint(e)%64))
ps= *_i64(a,uint32(b)+224)
pt= *_i64(a,uint32(b)+160)
kz=ky+(ps+pt)
*_i64(a,uint32(b)+296)=kx&d+int64(uint64(kz)>>(uint(e)%64))
pu= *_i64(a,uint32(b)+192)
pv= *_i64(a,uint32(b)+128)
pw= *_i64(a,uint32(b)+200)
px= *_i64(a,uint32(b)+136)
py= *_i64(a,uint32(b)+216)
pz= *_i64(a,uint32(b)+152)
kA=py+pz
pA= *_i64(a,uint32(b)+208)
pB= *_i64(a,uint32(b)+144)
kB=pA+pB
*_i64(a,uint32(b)+280)=kA&d+int64(uint64(kB)>>(uint(e)%64))
*_i64(a,uint32(b)+288)=kz&d+int64(uint64(kA)>>(uint(e)%64))
kC=pw+px
*_i64(a,uint32(b)+272)=kB&d+int64(uint64(kC)>>(uint(e)%64))
kD=pu+pv
*_i64(a,uint32(b)+264)=kC&d+int64(uint64(kD)>>(uint(e)%64))
*_i64(a,uint32(b)+256)=kD&d+ky
f2=b+192
Fn18313(m,f2,b,T)
a=m.M
pC= *_i64(a,uint32(b)+376)
pD= *_i64(a,uint32(b)+248)
kE=pC-pD+i
pE= *_i64(a,uint32(b)+368)
pF= *_i64(a,uint32(b)+240)
kF=pE-pF+i
*_i64(a,uint32(b)+184)=kE&d+int64(uint64(kF)>>(uint(e)%64))
pG= *_i64(a,uint32(b)+360)
pH= *_i64(a,uint32(b)+232)
kG=pG-pH+i
*_i64(a,uint32(b)+176)=kF&d+int64(uint64(kG)>>(uint(e)%64))
kH=int64(uint64(kE)>>(uint(e)%64))
pI= *_i64(a,uint32(b)+352)
pJ= *_i64(a,uint32(b)+224)
kI=kH+(pI-pJ)+bD
*_i64(a,uint32(b)+168)=kG&d+int64(uint64(kI)>>(uint(e)%64))
pK= *_i64(a,uint32(b)+192)
pL= *_i64(a,uint32(b)+320)
pM= *_i64(a,uint32(b)+200)
pN= *_i64(a,uint32(b)+328)
pO= *_i64(a,uint32(b)+344)
pP= *_i64(a,uint32(b)+216)
kJ=pO-pP+i
pQ= *_i64(a,uint32(b)+336)
pR= *_i64(a,uint32(b)+208)
kK=pQ-pR+i
*_i64(a,uint32(b)+152)=kJ&d+int64(uint64(kK)>>(uint(e)%64))
*_i64(a,uint32(b)+160)=kI&d+int64(uint64(kJ)>>(uint(e)%64))
kL=pN-pM+i
*_i64(a,uint32(b)+144)=kK&d+int64(uint64(kL)>>(uint(e)%64))
kM=pL-pK+i
*_i64(a,uint32(b)+136)=kL&d+int64(uint64(kM)>>(uint(e)%64))
*_i64(a,uint32(b)+128)=kH+kM&d
f3=b+128
Fn18315(m,T,f3)
a=m.M
Fn18313(m,f3,b+384,T)
a=m.M
pS= *_i64(a,uint32(b)+248)
pT= *_i64(a,uint32(b)+376)
kN=pS+pT
pU= *_i64(a,uint32(b)+240)
pV= *_i64(a,uint32(b)+368)
kO=pU+pV
*_i64(a,uint32(b)+312)=kN&d+int64(uint64(kO)>>(uint(e)%64))
pW= *_i64(a,uint32(b)+232)
pX= *_i64(a,uint32(b)+360)
kP=pW+pX
*_i64(a,uint32(b)+304)=kO&d+int64(uint64(kP)>>(uint(e)%64))
kQ=int64(uint64(kN)>>(uint(e)%64))
pY= *_i64(a,uint32(b)+224)
pZ= *_i64(a,uint32(b)+352)
kR=kQ+(pY+pZ)
*_i64(a,uint32(b)+296)=kP&d+int64(uint64(kR)>>(uint(e)%64))
p0= *_i64(a,uint32(b)+192)
p1= *_i64(a,uint32(b)+320)
p2= *_i64(a,uint32(b)+200)
p3= *_i64(a,uint32(b)+328)
p4= *_i64(a,uint32(b)+216)
p5= *_i64(a,uint32(b)+344)
kS=p4+p5
p6= *_i64(a,uint32(b)+208)
p7= *_i64(a,uint32(b)+336)
kT=p6+p7
*_i64(a,uint32(b)+280)=kS&d+int64(uint64(kT)>>(uint(e)%64))
*_i64(a,uint32(b)+288)=kR&d+int64(uint64(kS)>>(uint(e)%64))
kU=p2+p3
*_i64(a,uint32(b)+272)=kT&d+int64(uint64(kU)>>(uint(e)%64))
kV=p0+p1
*_i64(a,uint32(b)+264)=kU&d+int64(uint64(kV)>>(uint(e)%64))
*_i64(a,uint32(b)+256)=kV&d+kQ
Fn18315(m,f2,T)
a=m.M
Fn18315(m,T,aw)
a=m.M
Fn18315(m,aw,b)
a=m.M
Fn18313(m,f1,T,aw)
a=m.M
p8= *_i64(a,uint32(b)+312)
p9= *_i64(a,uint32(b)+120)
kW=p8-p9+i
qa= *_i64(a,uint32(b)+304)
qb= *_i64(a,uint32(b)+112)
kX=qa-qb+i
*_i64(a,uint32(b)+56)=kW&d+int64(uint64(kX)>>(uint(e)%64))
qc= *_i64(a,uint32(b)+296)
qd= *_i64(a,uint32(b)+104)
kY=qc-qd+i
*_i64(a,uint32(b)+48)=kX&d+int64(uint64(kY)>>(uint(e)%64))
kZ=int64(uint64(kW)>>(uint(e)%64))
qe= *_i64(a,uint32(b)+288)
qf= *_i64(a,uint32(b)+96)
k0=kZ+(qe-qf)+bD
*_i64(a,uint32(b)+40)=kY&d+int64(uint64(k0)>>(uint(e)%64))
qg= *_i64(a,uint32(b)+64)
qh= *_i64(a,uint32(b)+256)
qi= *_i64(a,uint32(b)+72)
qj= *_i64(a,uint32(b)+264)
qk= *_i64(a,uint32(b)+280)
ql= *_i64(a,uint32(b)+88)
k1=qk-ql+i
qm= *_i64(a,uint32(b)+272)
qn= *_i64(a,uint32(b)+80)
k2=qm-qn+i
*_i64(a,uint32(b)+24)=k1&d+int64(uint64(k2)>>(uint(e)%64))
*_i64(a,uint32(b)+32)=k0&d+int64(uint64(k1)>>(uint(e)%64))
k3=qj-qi+i
*_i64(a,uint32(b)+16)=k2&d+int64(uint64(k3)>>(uint(e)%64))
k4=qh-qg+i
*_i64(a,uint32(b)+8)=k3&d+int64(uint64(k4)>>(uint(e)%64))
*_i64(a,uint32(b))=kZ+k4&d
Fn18314(m,aw,b,39081)
a=m.M
qo= *_i64(a,uint32(b)+312)
qp= *_i64(a,uint32(b)+120)
k5=qo+qp
qq= *_i64(a,uint32(b)+304)
qr= *_i64(a,uint32(b)+112)
k6=qq+qr
*_i64(a,uint32(b)+120)=k5&d+int64(uint64(k6)>>(uint(e)%64))
qs= *_i64(a,uint32(b)+296)
qt= *_i64(a,uint32(b)+104)
k7=qs+qt
*_i64(a,uint32(b)+112)=k6&d+int64(uint64(k7)>>(uint(e)%64))
k8=int64(uint64(k5)>>(uint(e)%64))
qu= *_i64(a,uint32(b)+288)
qv= *_i64(a,uint32(b)+96)
k9=k8+(qu+qv)
*_i64(a,uint32(b)+104)=k7&d+int64(uint64(k9)>>(uint(e)%64))
qw= *_i64(a,uint32(b)+280)
qx= *_i64(a,uint32(b)+88)
la=qw+qx
*_i64(a,uint32(b)+96)=k9&d+int64(uint64(la)>>(uint(e)%64))
qy= *_i64(a,uint32(b)+256)
qz= *_i64(a,uint32(b)+64)
qA= *_i64(a,uint32(b)+264)
qB= *_i64(a,uint32(b)+72)
qC= *_i64(a,uint32(b)+272)
qD= *_i64(a,uint32(b)+80)
lb=qC+qD
*_i64(a,uint32(b)+88)=la&d+int64(uint64(lb)>>(uint(e)%64))
lc=qA+qB
*_i64(a,uint32(b)+80)=lb&d+int64(uint64(lc)>>(uint(e)%64))
ld=qy+qz
*_i64(a,uint32(b)+72)=lc&d+int64(uint64(ld)>>(uint(e)%64))
*_i64(a,uint32(b)+64)=ld&d+k8
Fn18313(m,T,b,aw)
a=m.M
f4=aS-f0
if f4!= -1{aS=f4
iT=g
goto i
}
le= *_i64(a,uint32(b)+192)
lf= *_i64(a,uint32(b)+320)
*_i64(a,uint32(b)+512)=g
lg=g&(lf^le)
*_i64(a,uint32(b)+320)=lf^lg
*_i64(a,uint32(b)+192)=le^lg
lh= *_i64(a,uint32(b)+328)
li= *_i64(a,uint32(b)+200)
*_i64(a,uint32(b)+512)=g
lj=g&(li^lh)
*_i64(a,uint32(b)+328)=lh^lj
*_i64(a,uint32(b)+200)=li^lj
lk= *_i64(a,uint32(b)+336)
ll= *_i64(a,uint32(b)+208)
*_i64(a,uint32(b)+512)=g
lm=g&(ll^lk)
*_i64(a,uint32(b)+336)=lk^lm
*_i64(a,uint32(b)+208)=ll^lm
ln= *_i64(a,uint32(b)+216)
lo= *_i64(a,uint32(b)+344)
*_i64(a,uint32(b)+512)=g
lp=g&(lo^ln)
*_i64(a,uint32(b)+344)=lo^lp
*_i64(a,uint32(b)+216)=ln^lp
lq= *_i64(a,uint32(b)+224)
lr= *_i64(a,uint32(b)+352)
*_i64(a,uint32(b)+512)=g
ls=g&(lr^lq)
*_i64(a,uint32(b)+352)=lr^ls
*_i64(a,uint32(b)+224)=lq^ls
lt= *_i64(a,uint32(b)+232)
lu= *_i64(a,uint32(b)+360)
*_i64(a,uint32(b)+512)=g
lv=g&(lu^lt)
*_i64(a,uint32(b)+360)=lu^lv
*_i64(a,uint32(b)+232)=lt^lv
lw= *_i64(a,uint32(b)+240)
lx= *_i64(a,uint32(b)+368)
*_i64(a,uint32(b)+512)=g
ly=g&(lx^lw)
*_i64(a,uint32(b)+368)=lx^ly
*_i64(a,uint32(b)+240)=lw^ly
lz= *_i64(a,uint32(b)+248)
lA= *_i64(a,uint32(b)+376)
*_i64(a,uint32(b)+512)=g
lB=g&(lA^lz)
*_i64(a,uint32(b)+376)=lA^lB
*_i64(a,uint32(b)+248)=lz^lB
lC= *_i64(a,uint32(b)+128)
lD= *_i64(a,uint32(b)+256)
*_i64(a,uint32(b)+512)=g
lE=g&(lD^lC)
*_i64(a,uint32(b)+256)=lD^lE
*_i64(a,uint32(b)+128)=lC^lE
lF= *_i64(a,uint32(b)+136)
lG= *_i64(a,uint32(b)+264)
*_i64(a,uint32(b)+512)=g
lH=g&(lG^lF)
*_i64(a,uint32(b)+264)=lG^lH
*_i64(a,uint32(b)+136)=lF^lH
lI= *_i64(a,uint32(b)+144)
lJ= *_i64(a,uint32(b)+272)
*_i64(a,uint32(b)+512)=g
lK=g&(lJ^lI)
*_i64(a,uint32(b)+272)=lJ^lK
*_i64(a,uint32(b)+144)=lI^lK
lL= *_i64(a,uint32(b)+152)
lM= *_i64(a,uint32(b)+280)
*_i64(a,uint32(b)+512)=g
lN=g&(lM^lL)
*_i64(a,uint32(b)+280)=lM^lN
*_i64(a,uint32(b)+152)=lL^lN
lO= *_i64(a,uint32(b)+160)
lP= *_i64(a,uint32(b)+288)
*_i64(a,uint32(b)+512)=g
lQ=g&(lP^lO)
*_i64(a,uint32(b)+288)=lP^lQ
*_i64(a,uint32(b)+160)=lO^lQ
lR= *_i64(a,uint32(b)+168)
lS= *_i64(a,uint32(b)+296)
*_i64(a,uint32(b)+512)=g
lT=g&(lS^lR)
*_i64(a,uint32(b)+296)=lS^lT
*_i64(a,uint32(b)+168)=lR^lT
lU= *_i64(a,uint32(b)+176)
lV= *_i64(a,uint32(b)+304)
*_i64(a,uint32(b)+512)=g
lW=g&(lV^lU)
*_i64(a,uint32(b)+304)=lV^lW
*_i64(a,uint32(b)+176)=lU^lW
lX= *_i64(a,uint32(b)+184)
lY= *_i64(a,uint32(b)+312)
*_i64(a,uint32(b)+512)=g
lZ=g&(lY^lX)
*_i64(a,uint32(b)+312)=lY^lZ
*_i64(a,uint32(b)+184)=lX^lZ
bu=b+512
cc=b+256
Fn18315(m,bu,cc)
a=m.M
cd=b+448
qE=Fn18323(m,cd,bu)
a=m.M
Fn18315(m,bu,cd)
a=m.M
Fn18313(m,cd,bu,cc)
a=m.M
qF= *_i64(a,uint32(b)+504)
*_i64(a,uint32(b)+312)=qF
qG= *_i64(a,uint32(b)+496)
*_i64(a,uint32(b)+304)=qG
qH= *_i64(a,uint32(b)+488)
*_i64(a,uint32(b)+296)=qH
qI= *_i64(a,uint32(b)+480)
*_i64(a,uint32(b)+288)=qI
qJ= *_i64(a,uint32(b)+472)
*_i64(a,uint32(b)+280)=qJ
qK= *_i64(a,uint32(b)+464)
*_i64(a,uint32(b)+272)=qK
qL= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+264)=qL
qM= *_i64(a,uint32(b)+448)
*_i64(a,uint32(b)+256)=qM
A=b+384
Fn18313(m,A,b+320,cc)
a=m.M
ce=0
l6=0
nb=m.G0
n=nb-80
m.G0=n
qN= *_i64(a,uint32(A)+56)
*_i64(a,uint32(n)+72)=qN
qO= *_i64(a,uint32(A)+48)
*_i64(a,uint32(n)+64)=qO
qP= *_i64(a,uint32(A)+40)
*_i64(a,uint32(n)+56)=qP
qQ= *_i64(a,uint32(A)+32)
*_i64(a,uint32(n)+48)=qQ
qR= *_i64(a,uint32(A)+24)
*_i64(a,uint32(n)+40)=qR
qS= *_i64(a,uint32(A)+16)
*_i64(a,uint32(n)+32)=qS
qT= *_i64(a,uint32(A)+8)
*_i64(a,uint32(n)+24)=qT
qU= *_i64(a,uint32(A))
*_i64(a,uint32(n)+16)=qU
Fn18317(m,n+16)
a=m.M
ax=ce
bE=l6
bF=l6
ay=ce
cf=ce
n:if 7<uint32(ax){cg=ax
bG=bE
bH=bF
ch=ay
goto e
}
if 7<uint32(ay){cg=ax
bG=bE
bH=bF
ch=ay
goto e
}
qV= *_i64(a,uint32(n+16+ay<<3))
Fn38031(m,n,qV,0,ax)
a=m.M
qW= *_i64(a,uint32(n)+8)
qX= *_i64(a,uint32(n))
cg=ax|56
bG=qW|bE
bH=qX|bF
ch=ay+1
e: *_u8(a,uint32(l3+cf))=uint8(bH)
l7=8
f5=cf+1
if f5!=56{ax=cg-8
bE=int64(uint64(bG)>>(uint(l7)%64))
bF=bG<<56|int64(uint64(bH)>>(uint(l7)%64))
ay=ch
cf=f5
goto n
}
m.G0=n+80
l8=0
nc=m.G0
f6= -64
q=nc+f6
m.G0=q
Fn18321(m,q,b+384,24235248)
a=m.M
Fn18317(m,q)
a=m.M
qY= *_i64(a,uint32(q))
qZ= *_i64(a,uint32(q)+8)
q0= *_i64(a,uint32(q)+16)
q1= *_i64(a,uint32(q)+24)
q2= *_i64(a,uint32(q)+32)
q3= *_i64(a,uint32(q)+40)
q4= *_i64(a,uint32(q)+48)
q5= *_i64(a,uint32(q)+56)
m.G0=q-f6
if q5|(q4|(q3|(q2|(q1|(q0|(qY|qZ))))))==l8{goto o
}
l9=l8
p:Fn18832(m,b+384,64)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
Fn18832(m,b+320,64)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
Fn18832(m,b+256,64)
a=m.M
nf=m.ExcPending
if nf!=0{goto a
}
Fn18832(m,b+192,64)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
Fn18832(m,b+128,64)
a=m.M
nh=m.ExcPending
if nh!=0{goto a
}
Fn18832(m,b- -64,64)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
Fn18832(m,b,64)
a=m.M
nj=m.ExcPending
if nj!=0{goto a
}
m.G0=b+576
f7= -1
if base.I32_wrap_i64(l9)^f7==f7{goto b
}
Fn17928(m)
a=m.M
nk=m.ExcPending
if nk!=0{goto a
}
Fn17929(m,9118763,160,8413525)
a=m.M
nl=m.ExcPending
if nl!=0{goto a
}
f8=0
Fn17930(m,57,164,f8,f8)
a=m.M
nm=m.ExcPending
if nm!=0{goto a
}
return 0
b: *_i32(a,uint32(l4))=l2
return 1
g:Fn17928(m)
a=m.M
mg=m.ExcPending
if mg!=0{goto a
}
Fn17929(m,9118763,131,8413525)
a=m.M
mh=m.ExcPending
if mh!=0{goto a
}
cM=0
Fn17930(m,57,106,cM,cM)
a=m.M
mi=m.ExcPending
if mi!=0{goto a
}
return 0
h:mj=m.G0
c=mj-368
m.G0=c
f9= *_i64(a,uint32(av))
*_i64(a,uint32(c))=f9
nn= *_i64(a,uint32(av)+24)
*_i64(a,uint32(c)+24)=nn
no= *_i64(a,uint32(av)+16)
*_i64(a,uint32(c)+16)=no
np= *_i64(a,uint32(av)+8)
*_i64(a,uint32(c)+8)=np
mk=base.I32_wrap_i64(f9)&248
*_u8(a,uint32(c))=uint8(mk)
ml=int32(*_u8(a,uint32(c)+31))
mm=ml&63|64
*_u8(a,uint32(c)+31)=uint8(mm)
t=c+320
nq=int64(*_u32(a,uint32(f)))
nr=int64(*_u8(a,uint32(f)+31))
ns=int64(*_u8(a,uint32(f)+30))
nt=int64(*_u8(a,uint32(f)+29))
nu=int64(*_u8(a,uint32(f)+6))
nv=int64(*_u8(a,uint32(f)+5))
nw=int64(*_u8(a,uint32(f)+4))
nx=int64(*_u8(a,uint32(f)+9))
ny=int64(*_u8(a,uint32(f)+8))
nz=int64(*_u8(a,uint32(f)+7))
nA=int64(*_u8(a,uint32(f)+12))
nB=int64(*_u8(a,uint32(f)+11))
nC=int64(*_u8(a,uint32(f)+10))
nD=int64(*_u8(a,uint32(f)+15))
nE=int64(*_u8(a,uint32(f)+14))
nF=int64(*_u8(a,uint32(f)+13))
nG=int64(*_u8(a,uint32(f)+28))
nH=int64(*_u8(a,uint32(f)+27))
nI=int64(*_u8(a,uint32(f)+26))
nJ=int64(*_u8(a,uint32(f)+25))
nK=int64(*_u8(a,uint32(f)+24))
nL=int64(*_u8(a,uint32(f)+23))
nM=int64(*_u8(a,uint32(f)+21))
nN=int64(*_u8(a,uint32(f)+20))
nO=int64(*_u8(a,uint32(f)+22))
ga=int64(*_u32(a,uint32(f)+16))
aT=16777216
gb=ga+aT
aU=25
gc=nM<<15|nN<<7|nO<<23+int64(uint64(gb)>>(uint(aU)%64))
az=33554432
gd=gc+az
aV=4227858432
nP=gc-gd&aV
*_u32(a,uint32(t)+24)=uint32(nP)
ge=13
gf=5
gg=21
gh=nK<<(uint(ge)%64)|nL<<(uint(gf)%64)|nJ<<(uint(gg)%64)
aW=26
gi=gh+aT
nQ=gh+int64(uint64(gd)>>(uint(aW)%64))-gi&1040187392
*_u32(a,uint32(t)+28)=uint32(nQ)
gj=nH<<12|nI<<4|nG<<20+int64(uint64(gi)>>(uint(aU)%64))
gk=gj+az
nR=gj-gk&aV
*_u32(a,uint32(t)+32)=uint32(nR)
gl=10
gm=2
gn=18
gp=19
gq=nB<<11|nC<<3|nA<<(uint(gp)%64)
gr=gq+aT
gs=nE<<(uint(gl)%64)|nF<<(uint(gm)%64)|nD<<(uint(gn)%64)+int64(uint64(gr)>>(uint(aU)%64))
gt=gs+az
nS=ga-gb&4261412864+int64(uint64(gt)>>(uint(aW)%64))
*_u32(a,uint32(t)+20)=uint32(nS)
nT=gs-gt&aV
*_u32(a,uint32(t)+16)=uint32(nT)
gu=nv<<14|nw<<6|nu<<22
gv=gu+aT
gw=ny<<(uint(ge)%64)|nz<<(uint(gf)%64)|nx<<(uint(gg)%64)+int64(uint64(gv)>>(uint(aU)%64))
gx=gw+az
nU=gw-gx&aV
*_u32(a,uint32(t)+8)=uint32(nU)
gy=nr<<(uint(gn)%64)&33292288|(ns<<(uint(gl)%64)|nt<<(uint(gm)%64))
gz=gy+aT
nV=gy+int64(uint64(gk)>>(uint(aW)%64))-gz&az
*_u32(a,uint32(t)+36)=uint32(nV)
nW=int64(uint64(gx)>>(uint(aW)%64))+gq-gr&234881024
*_u32(a,uint32(t)+12)=uint32(nW)
gA=nq+int64(uint64(gz)>>(uint(aU)%64))*gp
gB=gA+az
nX=gu-gv&2113929216+int64(uint64(gB)>>(uint(aW)%64))
*_u32(a,uint32(t)+4)=uint32(nX)
nY=gA-gB&aV
*_u32(a,uint32(t))=uint32(nY)
bI=0
*_i32(a,uint32(c)+308)=bI
o=0
*_i64(a,uint32(c)+300)=o
*_i64(a,uint32(c)+292)=o
*_i64(a,uint32(c)+284)=o
*_i64(a,uint32(c)+276)=o
cN=1
*_i32(a,uint32(c)+272)=cN
*_i64(a,uint32(c)+224)=o
*_i64(a,uint32(c)+232)=o
*_i64(a,uint32(c)+240)=o
*_i64(a,uint32(c)+248)=o
*_i64(a,uint32(c)+256)=o
nZ= *_i64(a,uint32(c)+320)
*_i64(a,uint32(c)+176)=nZ
n0= *_i64(a,uint32(c)+328)
*_i64(a,uint32(c)+184)=n0
n1= *_i64(a,uint32(c)+336)
*_i64(a,uint32(c)+192)=n1
n2= *_i64(a,uint32(c)+344)
*_i64(a,uint32(c)+200)=n2
n3= *_i64(a,uint32(c)+352)
*_i64(a,uint32(c)+208)=n3
*_i32(a,uint32(c)+164)=bI
*_i64(a,uint32(c)+156)=o
*_i64(a,uint32(c)+148)=o
*_i64(a,uint32(c)+140)=o
*_i64(a,uint32(c)+132)=o
*_i32(a,uint32(c)+128)=cN
br=254
cO=bI
q:cP= *_i32(a,uint32(c)+296)
cQ= *_i32(a,uint32(c)+200)
cR= *_i32(a,uint32(c)+204)
cS= *_i32(a,uint32(c)+300)
cT= *_i32(a,uint32(c)+208)
cU= *_i32(a,uint32(c)+304)
cV= *_i32(a,uint32(c)+212)
cW= *_i32(a,uint32(c)+308)
cX= *_i32(a,uint32(c)+176)
cY= *_i32(a,uint32(c)+272)
cZ= *_i32(a,uint32(c)+180)
c0= *_i32(a,uint32(c)+276)
c1= *_i32(a,uint32(c)+184)
c2= *_i32(a,uint32(c)+280)
c3= *_i32(a,uint32(c)+188)
c4= *_i32(a,uint32(c)+284)
c5= *_i32(a,uint32(c)+192)
c6= *_i32(a,uint32(c)+288)
c7= *_i32(a,uint32(c)+196)
c8= *_i32(a,uint32(c)+292)
c9= *_i32(a,uint32(c)+128)
da= *_i32(a,uint32(c)+224)
mn=int32(*_u8(a,uint32(c+int32(uint32(br)>>3))))
z=1
db=int32(uint32(mn)>>(uint(br&7)%32))&z
j=0-(db^cO)
dc= *_i32(a,uint32(c)+152)
dd= *_i32(a,uint32(c)+248)
de=j&(dc^dd)
bJ=de^dc
*_i32(a,uint32(c)+152)=bJ
df=(c9^da)&j
bK=c9^df
*_i32(a,uint32(c)+128)=bK
dg= *_i32(a,uint32(c)+132)
dh= *_i32(a,uint32(c)+228)
di=(dg^dh)&j
bL=di^dg
*_i32(a,uint32(c)+132)=bL
dj= *_i32(a,uint32(c)+136)
dk= *_i32(a,uint32(c)+232)
dl=(dj^dk)&j
bM=dl^dj
*_i32(a,uint32(c)+136)=bM
dm= *_i32(a,uint32(c)+140)
dn= *_i32(a,uint32(c)+236)
do=(dm^dn)&j
bN=do^dm
*_i32(a,uint32(c)+140)=bN
dp= *_i32(a,uint32(c)+144)
dq= *_i32(a,uint32(c)+240)
dr=(dp^dq)&j
bO=dr^dp
*_i32(a,uint32(c)+144)=bO
ds= *_i32(a,uint32(c)+148)
dt= *_i32(a,uint32(c)+244)
du=(ds^dt)&j
bP=du^ds
*_i32(a,uint32(c)+148)=bP
dv= *_i32(a,uint32(c)+156)
dw= *_i32(a,uint32(c)+252)
dx= *_i32(a,uint32(c)+160)
dy= *_i32(a,uint32(c)+256)
dz= *_i32(a,uint32(c)+164)
dA= *_i32(a,uint32(c)+260)
dB=(cP^cQ)&j
dC=cQ^dB
*_i32(a,uint32(c)+104)=dC-bJ
dD=(c7^c8)&j
dE=c7^dD
*_i32(a,uint32(c)+100)=dE-bP
dF=(c5^c6)&j
dG=c5^dF
*_i32(a,uint32(c)+96)=dG-bO
dH=(c3^c4)&j
dI=c3^dH
*_i32(a,uint32(c)+92)=dI-bN
dJ=(c1^c2)&j
dK=c1^dJ
*_i32(a,uint32(c)+88)=dK-bM
dL=(cZ^c0)&j
dM=cZ^dL
*_i32(a,uint32(c)+84)=dM-bL
dN=(cX^cY)&j
dO=cX^dN
*_i32(a,uint32(c)+80)=dO-bK
dP=(cV^cW)&j
dQ=cV^dP
dR=(dz^dA)&j
dS=dz^dR
*_i32(a,uint32(c)+116)=dQ-dS
dT=(cT^cU)&j
dU=cT^dT
dV=(dx^dy)&j
dW=dx^dV
*_i32(a,uint32(c)+112)=dU-dW
dX=(cR^cS)&j
dY=cR^dX
dZ=(dv^dw)&j
d0=dv^dZ
*_i32(a,uint32(c)+108)=dY-d0
d1=cW^dP
d2=dA^dR
*_i32(a,uint32(c)+68)=d1-d2
d3=cU^dT
d4=dy^dV
*_i32(a,uint32(c)+64)=d3-d4
d5=cS^dX
d6=dZ^dw
*_i32(a,uint32(c)+60)=d5-d6
d7=cP^dB
d8=dd^de
*_i32(a,uint32(c)+56)=d7-d8
d9=c8^dD
ea=dt^du
*_i32(a,uint32(c)+52)=d9-ea
eb=c6^dF
ec=dq^dr
*_i32(a,uint32(c)+48)=eb-ec
ed=c4^dH
ee=dn^do
*_i32(a,uint32(c)+44)=ed-ee
ef=c2^dJ
eg=dk^dl
*_i32(a,uint32(c)+40)=ef-eg
eh=c0^dL
ei=dh^di
*_i32(a,uint32(c)+36)=eh-ei
ej=cY^dN
ek=da^df
*_i32(a,uint32(c)+32)=ej-ek
*_i32(a,uint32(c)+308)=d1+d2
*_i32(a,uint32(c)+304)=d3+d4
*_i32(a,uint32(c)+300)=d6+d5
*_i32(a,uint32(c)+296)=d7+d8
*_i32(a,uint32(c)+292)=d9+ea
*_i32(a,uint32(c)+288)=eb+ec
*_i32(a,uint32(c)+284)=ed+ee
*_i32(a,uint32(c)+280)=ef+eg
*_i32(a,uint32(c)+276)=eh+ei
*_i32(a,uint32(c)+272)=ej+ek
*_i32(a,uint32(c)+260)=dQ+dS
*_i32(a,uint32(c)+256)=dU+dW
*_i32(a,uint32(c)+252)=dY+d0
*_i32(a,uint32(c)+248)=dC+bJ
*_i32(a,uint32(c)+244)=dE+bP
*_i32(a,uint32(c)+240)=dG+bO
*_i32(a,uint32(c)+236)=dI+bN
*_i32(a,uint32(c)+232)=dK+bM
*_i32(a,uint32(c)+228)=dM+bL
*_i32(a,uint32(c)+224)=dO+bK
r=c+80
Fn18302(m,c+128,r,c+272)
a=m.M
el=c+224
s=c+32
Fn18302(m,el,el,s)
a=m.M
em= *_i32(a,uint32(s)+12)
U=base.I64_extend_i32_s(em<<(uint(z)%32))
ci=base.I64_extend_i32_s(em)
en= *_i32(a,uint32(s)+16)
V=base.I64_extend_i32_s(en)
eo= *_i32(a,uint32(s)+8)
aA=base.I64_extend_i32_s(eo<<(uint(z)%32))
bQ= *_i32(a,uint32(s)+20)
aB=base.I64_extend_i32_s(bQ<<(uint(z)%32))
ep= *_i32(a,uint32(s)+4)
B=base.I64_extend_i32_s(ep<<(uint(z)%32))
bR= *_i32(a,uint32(s)+24)
af=base.I64_extend_i32_s(bR)
eq= *_i32(a,uint32(s))
C=base.I64_extend_i32_s(eq<<(uint(z)%32))
er= *_i32(a,uint32(s)+32)
es=19
ag=base.I64_extend_i32_s(er*es)
bv=base.I64_extend_i32_s(er)
et= *_i32(a,uint32(s)+36)
bS=38
D=base.I64_extend_i32_s(et*bS)
bT= *_i32(a,uint32(s)+28)
cj=base.I64_extend_i32_s(bT<<(uint(z)%32))
bw=base.I64_extend_i32_s(bQ)
aX=base.I64_extend_i32_s(eo)
aY=base.I64_extend_i32_s(bT*bS)
ck=base.I64_extend_i32_s(bT)
gC=B*U+aX*aX+C*V+aY*ck+ag*base.I64_extend_i32_s(bR<<(uint(z)%32))+D*aB
ah=33554432
gD=gC+ah
ai=26
gE=B*V+aA*ci+bw*C+ag*cj+D*af+gD>>(uint(ai)%64)
aZ=16777216
gF=gE+aZ
a0=25
gG=U*ci+V*aA+aB*B+af*C+ag*bv+D*cj+gF>>(uint(a0)%64)
gH=gG+ah
a1=4227858432
n4=gG-gH&a1
*_u32(a,uint32(r)+24)=uint32(n4)
gI=base.I64_extend_i32_s(ep)
cl=base.I64_extend_i32_s(bR*es)
cm=base.I64_extend_i32_s(en<<(uint(z)%32))
gJ=base.I64_extend_i32_s(eq)
gK=base.I64_extend_i32_s(bQ*bS)*bw+gJ*gJ+cl*cm+U*aY+ag*aA+B*D
gL=gK+ah
gM=aB*cl+C*gI+V*aY+ag*U+D*aX+gL>>(uint(ai)%64)
gN=gM+aZ
gO=C*aX+B*gI+cl*af+aB*aY+ag*cm+D*U+gN>>(uint(a0)%64)
gP=gO+ah
n5=gO-gP&a1
*_u32(a,uint32(r)+8)=uint32(n5)
gQ=aA*bw+V*U+B*af+C*ck+D*bv+gH>>(uint(ai)%64)
gR=gQ+aZ
a2=4261412864
n6=gQ-gR&a2
*_u32(a,uint32(r)+28)=uint32(n6)
gS=C*ci+B*aX+af*aY+ag*aB+D*V+gP>>(uint(ai)%64)
gT=gS+aZ
n7=gS-gT&a2
*_u32(a,uint32(r)+12)=uint32(n7)
gU=base.I64_extend_i32_s(et)
gV=af*aA+V*V+U*aB+B*cj+C*bv+D*gU+gR>>(uint(a0)%64)
gW=gV+ah
n8=gV-gW&a1
*_u32(a,uint32(r)+32)=uint32(n8)
gX= -67108864
gY=gC-gD&gX+gT>>(uint(a0)%64)
gZ=gY+ah
n9=gE-gF&a2+int64(uint64(gZ)>>(uint(ai)%64))
*_u32(a,uint32(r)+20)=uint32(n9)
oa=gY-gZ&a1
*_u32(a,uint32(r)+16)=uint32(oa)
g0=U*af+bw*cm+aA*ck+B*bv+C*gU+gW>>(uint(ai)%64)
g1=g0+aZ
ob=g0-g1&a2
*_u32(a,uint32(r)+36)=uint32(ob)
g2=gK-gL&gX+g1>>(uint(a0)%64)*19
g3=g2+ah
oc=gM-gN&a2+int64(uint64(g3)>>(uint(ai)%64))
*_u32(a,uint32(r)+4)=uint32(oc)
od=g2-g3&a1
*_u32(a,uint32(r))=uint32(od)
u=c+32
v=c+272
eu= *_i32(a,uint32(v)+12)
P=1
W=base.I64_extend_i32_s(eu<<(uint(P)%32))
cn=base.I64_extend_i32_s(eu)
ev= *_i32(a,uint32(v)+16)
X=base.I64_extend_i32_s(ev)
ew= *_i32(a,uint32(v)+8)
aC=base.I64_extend_i32_s(ew<<(uint(P)%32))
bU= *_i32(a,uint32(v)+20)
aD=base.I64_extend_i32_s(bU<<(uint(P)%32))
ex= *_i32(a,uint32(v)+4)
E=base.I64_extend_i32_s(ex<<(uint(P)%32))
bV= *_i32(a,uint32(v)+24)
aj=base.I64_extend_i32_s(bV)
ey= *_i32(a,uint32(v))
F=base.I64_extend_i32_s(ey<<(uint(P)%32))
ez= *_i32(a,uint32(v)+32)
eA=19
ak=base.I64_extend_i32_s(ez*eA)
bx=base.I64_extend_i32_s(ez)
eB= *_i32(a,uint32(v)+36)
bW=38
G=base.I64_extend_i32_s(eB*bW)
bX= *_i32(a,uint32(v)+28)
co=base.I64_extend_i32_s(bX<<(uint(P)%32))
by=base.I64_extend_i32_s(bU)
a3=base.I64_extend_i32_s(ew)
a4=base.I64_extend_i32_s(bX*bW)
cp=base.I64_extend_i32_s(bX)
g4=E*W+a3*a3+F*X+a4*cp+ak*base.I64_extend_i32_s(bV<<(uint(P)%32))+G*aD
al=33554432
g5=g4+al
am=26
g6=E*X+aC*cn+by*F+ak*co+G*aj+g5>>(uint(am)%64)
a5=16777216
g7=g6+a5
a6=25
g8=W*cn+X*aC+aD*E+aj*F+ak*bx+G*co+g7>>(uint(a6)%64)
g9=g8+al
a7=4227858432
oe=g8-g9&a7
*_u32(a,uint32(u)+24)=uint32(oe)
ha=base.I64_extend_i32_s(ex)
cq=base.I64_extend_i32_s(bV*eA)
cr=base.I64_extend_i32_s(ev<<(uint(P)%32))
hb=base.I64_extend_i32_s(ey)
hc=base.I64_extend_i32_s(bU*bW)*by+hb*hb+cq*cr+W*a4+ak*aC+E*G
hd=hc+al
he=aD*cq+F*ha+X*a4+ak*W+G*a3+hd>>(uint(am)%64)
hf=he+a5
hg=F*a3+E*ha+cq*aj+aD*a4+ak*cr+G*W+hf>>(uint(a6)%64)
hh=hg+al
of=hg-hh&a7
*_u32(a,uint32(u)+8)=uint32(of)
hi=aC*by+X*W+E*aj+F*cp+G*bx+g9>>(uint(am)%64)
hj=hi+a5
a8=4261412864
og=hi-hj&a8
*_u32(a,uint32(u)+28)=uint32(og)
hk=F*cn+E*a3+aj*a4+ak*aD+G*X+hh>>(uint(am)%64)
hl=hk+a5
oh=hk-hl&a8
*_u32(a,uint32(u)+12)=uint32(oh)
hm=base.I64_extend_i32_s(eB)
hn=aj*aC+X*X+W*aD+E*co+F*bx+G*hm+hj>>(uint(a6)%64)
ho=hn+al
oi=hn-ho&a7
*_u32(a,uint32(u)+32)=uint32(oi)
hp= -67108864
hq=g4-g5&hp+hl>>(uint(a6)%64)
hr=hq+al
oj=g6-g7&a8+int64(uint64(hr)>>(uint(am)%64))
*_u32(a,uint32(u)+20)=uint32(oj)
ok=hq-hr&a7
*_u32(a,uint32(u)+16)=uint32(ok)
hs=W*aj+by*cr+aC*cp+E*bx+F*hm+ho>>(uint(am)%64)
ht=hs+a5
ol=hs-ht&a8
*_u32(a,uint32(u)+36)=uint32(ol)
hu=hc-hd&hp+ht>>(uint(a6)%64)*19
hv=hu+al
om=he-hf&a8+int64(uint64(hv)>>(uint(am)%64))
*_u32(a,uint32(u)+4)=uint32(om)
on=hu-hv&a7
*_u32(a,uint32(u))=uint32(on)
eC= *_i32(a,uint32(c)+224)
eD= *_i32(a,uint32(c)+128)
*_i32(a,uint32(c)+176)=eC+eD
eE= *_i32(a,uint32(c)+228)
eF= *_i32(a,uint32(c)+132)
*_i32(a,uint32(c)+180)=eE+eF
eG= *_i32(a,uint32(c)+232)
eH= *_i32(a,uint32(c)+136)
*_i32(a,uint32(c)+184)=eG+eH
eI= *_i32(a,uint32(c)+236)
eJ= *_i32(a,uint32(c)+140)
*_i32(a,uint32(c)+188)=eI+eJ
eK= *_i32(a,uint32(c)+240)
eL= *_i32(a,uint32(c)+144)
*_i32(a,uint32(c)+192)=eK+eL
eM= *_i32(a,uint32(c)+244)
eN= *_i32(a,uint32(c)+148)
*_i32(a,uint32(c)+196)=eM+eN
*_i32(a,uint32(c)+244)=eN-eM
*_i32(a,uint32(c)+240)=eL-eK
*_i32(a,uint32(c)+232)=eH-eG
*_i32(a,uint32(c)+228)=eF-eE
*_i32(a,uint32(c)+224)=eD-eC
*_i32(a,uint32(c)+236)=eJ-eI
eO= *_i32(a,uint32(c)+248)
eP= *_i32(a,uint32(c)+152)
*_i32(a,uint32(c)+200)=eO+eP
eQ= *_i32(a,uint32(c)+252)
eR= *_i32(a,uint32(c)+156)
*_i32(a,uint32(c)+204)=eQ+eR
eS= *_i32(a,uint32(c)+256)
eT= *_i32(a,uint32(c)+160)
*_i32(a,uint32(c)+208)=eS+eT
eU= *_i32(a,uint32(c)+260)
eV= *_i32(a,uint32(c)+164)
*_i32(a,uint32(c)+212)=eU+eV
*_i32(a,uint32(c)+260)=eV-eU
*_i32(a,uint32(c)+256)=eT-eS
*_i32(a,uint32(c)+252)=eR-eQ
*_i32(a,uint32(c)+248)=eP-eO
Fn18302(m,c+272,c+32,c+80)
a=m.M
mo= *_i32(a,uint32(c)+56)
eW= *_i32(a,uint32(c)+104)
eX=mo-eW
*_i32(a,uint32(c)+56)=eX
mp= *_i32(a,uint32(c)+52)
eY= *_i32(a,uint32(c)+100)
eZ=mp-eY
*_i32(a,uint32(c)+52)=eZ
mq= *_i32(a,uint32(c)+32)
e0= *_i32(a,uint32(c)+80)
e1=mq-e0
*_i32(a,uint32(c)+32)=e1
mr= *_i32(a,uint32(c)+36)
e2= *_i32(a,uint32(c)+84)
e3=mr-e2
*_i32(a,uint32(c)+36)=e3
ms= *_i32(a,uint32(c)+40)
e4= *_i32(a,uint32(c)+88)
e5=ms-e4
*_i32(a,uint32(c)+40)=e5
mt= *_i32(a,uint32(c)+44)
e6= *_i32(a,uint32(c)+92)
e7=mt-e6
*_i32(a,uint32(c)+44)=e7
mu= *_i32(a,uint32(c)+48)
e8= *_i32(a,uint32(c)+96)
e9=mu-e8
*_i32(a,uint32(c)+48)=e9
mv= *_i32(a,uint32(c)+60)
fa= *_i32(a,uint32(c)+108)
fb=mv-fa
*_i32(a,uint32(c)+60)=fb
mw= *_i32(a,uint32(c)+64)
fc= *_i32(a,uint32(c)+112)
fd=mw-fc
*_i32(a,uint32(c)+64)=fd
mx= *_i32(a,uint32(c)+68)
fe= *_i32(a,uint32(c)+116)
ff=mx-fe
*_i32(a,uint32(c)+68)=ff
k=c+224
fg= *_i32(a,uint32(k)+12)
Q=1
Y=base.I64_extend_i32_s(fg<<(uint(Q)%32))
cs=base.I64_extend_i32_s(fg)
fh= *_i32(a,uint32(k)+16)
Z=base.I64_extend_i32_s(fh)
fi= *_i32(a,uint32(k)+8)
aE=base.I64_extend_i32_s(fi<<(uint(Q)%32))
bY= *_i32(a,uint32(k)+20)
aF=base.I64_extend_i32_s(bY<<(uint(Q)%32))
fj= *_i32(a,uint32(k)+4)
H=base.I64_extend_i32_s(fj<<(uint(Q)%32))
bZ= *_i32(a,uint32(k)+24)
an=base.I64_extend_i32_s(bZ)
fk= *_i32(a,uint32(k))
I=base.I64_extend_i32_s(fk<<(uint(Q)%32))
fl= *_i32(a,uint32(k)+32)
fm=19
ao=base.I64_extend_i32_s(fl*fm)
bz=base.I64_extend_i32_s(fl)
fn= *_i32(a,uint32(k)+36)
b0=38
J=base.I64_extend_i32_s(fn*b0)
b1= *_i32(a,uint32(k)+28)
ct=base.I64_extend_i32_s(b1<<(uint(Q)%32))
bA=base.I64_extend_i32_s(bY)
a9=base.I64_extend_i32_s(fi)
ba=base.I64_extend_i32_s(b1*b0)
cu=base.I64_extend_i32_s(b1)
hw=H*Y+a9*a9+I*Z+ba*cu+ao*base.I64_extend_i32_s(bZ<<(uint(Q)%32))+J*aF
ap=33554432
hx=hw+ap
aq=26
hy=H*Z+aE*cs+bA*I+ao*ct+J*an+hx>>(uint(aq)%64)
bb=16777216
hz=hy+bb
bc=25
hA=Y*cs+Z*aE+aF*H+an*I+ao*bz+J*ct+hz>>(uint(bc)%64)
hB=hA+ap
bd=4227858432
oo=hA-hB&bd
*_u32(a,uint32(k)+24)=uint32(oo)
hC=base.I64_extend_i32_s(fj)
cv=base.I64_extend_i32_s(bZ*fm)
cw=base.I64_extend_i32_s(fh<<(uint(Q)%32))
hD=base.I64_extend_i32_s(fk)
hE=base.I64_extend_i32_s(bY*b0)*bA+hD*hD+cv*cw+Y*ba+ao*aE+H*J
hF=hE+ap
hG=aF*cv+I*hC+Z*ba+ao*Y+J*a9+hF>>(uint(aq)%64)
hH=hG+bb
hI=I*a9+H*hC+cv*an+aF*ba+ao*cw+J*Y+hH>>(uint(bc)%64)
hJ=hI+ap
op=hI-hJ&bd
*_u32(a,uint32(k)+8)=uint32(op)
hK=aE*bA+Z*Y+H*an+I*cu+J*bz+hB>>(uint(aq)%64)
hL=hK+bb
be=4261412864
oq=hK-hL&be
*_u32(a,uint32(k)+28)=uint32(oq)
hM=I*cs+H*a9+an*ba+ao*aF+J*Z+hJ>>(uint(aq)%64)
hN=hM+bb
or=hM-hN&be
*_u32(a,uint32(k)+12)=uint32(or)
hO=base.I64_extend_i32_s(fn)
hP=an*aE+Z*Z+Y*aF+H*ct+I*bz+J*hO+hL>>(uint(bc)%64)
hQ=hP+ap
os=hP-hQ&bd
*_u32(a,uint32(k)+32)=uint32(os)
hR= -67108864
hS=hw-hx&hR+hN>>(uint(bc)%64)
hT=hS+ap
ot=hy-hz&be+int64(uint64(hT)>>(uint(aq)%64))
*_u32(a,uint32(k)+20)=uint32(ot)
ou=hS-hT&bd
*_u32(a,uint32(k)+16)=uint32(ou)
hU=Y*an+bA*cw+aE*cu+H*bz+I*hO+hQ>>(uint(aq)%64)
hV=hU+bb
ov=hU-hV&be
*_u32(a,uint32(k)+36)=uint32(ov)
hW=hE-hF&hR+hV>>(uint(bc)%64)*19
hX=hW+ap
ow=hG-hH&be+int64(uint64(hX)>>(uint(aq)%64))
*_u32(a,uint32(k)+4)=uint32(ow)
ox=hW-hX&bd
*_u32(a,uint32(k))=uint32(ox)
l=c+176
fo= *_i32(a,uint32(l)+12)
R=1
aa=base.I64_extend_i32_s(fo<<(uint(R)%32))
cx=base.I64_extend_i32_s(fo)
fp= *_i32(a,uint32(l)+16)
ab=base.I64_extend_i32_s(fp)
fq= *_i32(a,uint32(l)+8)
aG=base.I64_extend_i32_s(fq<<(uint(R)%32))
b2= *_i32(a,uint32(l)+20)
aH=base.I64_extend_i32_s(b2<<(uint(R)%32))
fr= *_i32(a,uint32(l)+4)
K=base.I64_extend_i32_s(fr<<(uint(R)%32))
b3= *_i32(a,uint32(l)+24)
ar=base.I64_extend_i32_s(b3)
fs= *_i32(a,uint32(l))
L=base.I64_extend_i32_s(fs<<(uint(R)%32))
ft= *_i32(a,uint32(l)+32)
fu=19
as=base.I64_extend_i32_s(ft*fu)
bB=base.I64_extend_i32_s(ft)
fv= *_i32(a,uint32(l)+36)
b4=38
N=base.I64_extend_i32_s(fv*b4)
b5= *_i32(a,uint32(l)+28)
cy=base.I64_extend_i32_s(b5<<(uint(R)%32))
bC=base.I64_extend_i32_s(b2)
bf=base.I64_extend_i32_s(fq)
bg=base.I64_extend_i32_s(b5*b4)
cz=base.I64_extend_i32_s(b5)
hY=K*aa+bf*bf+L*ab+bg*cz+as*base.I64_extend_i32_s(b3<<(uint(R)%32))+N*aH
at=33554432
hZ=hY+at
au=26
h0=K*ab+aG*cx+bC*L+as*cy+N*ar+hZ>>(uint(au)%64)
bh=16777216
h1=h0+bh
bi=25
h2=aa*cx+ab*aG+aH*K+ar*L+as*bB+N*cy+h1>>(uint(bi)%64)
h3=h2+at
bj=4227858432
oy=h2-h3&bj
*_u32(a,uint32(l)+24)=uint32(oy)
h4=base.I64_extend_i32_s(fr)
cA=base.I64_extend_i32_s(b3*fu)
cB=base.I64_extend_i32_s(fp<<(uint(R)%32))
h5=base.I64_extend_i32_s(fs)
h6=base.I64_extend_i32_s(b2*b4)*bC+h5*h5+cA*cB+aa*bg+as*aG+K*N
h7=h6+at
h8=aH*cA+L*h4+ab*bg+as*aa+N*bf+h7>>(uint(au)%64)
h9=h8+bh
ia=L*bf+K*h4+cA*ar+aH*bg+as*cB+N*aa+h9>>(uint(bi)%64)
ib=ia+at
oz=ia-ib&bj
*_u32(a,uint32(l)+8)=uint32(oz)
ic=aG*bC+ab*aa+K*ar+L*cz+N*bB+h3>>(uint(au)%64)
id=ic+bh
bk=4261412864
oA=ic-id&bk
*_u32(a,uint32(l)+28)=uint32(oA)
ie=L*cx+K*bf+ar*bg+as*aH+N*ab+ib>>(uint(au)%64)
ig=ie+bh
oB=ie-ig&bk
*_u32(a,uint32(l)+12)=uint32(oB)
ih=base.I64_extend_i32_s(fv)
ii=ar*aG+ab*ab+aa*aH+K*cy+L*bB+N*ih+id>>(uint(bi)%64)
ij=ii+at
oC=ii-ij&bj
*_u32(a,uint32(l)+32)=uint32(oC)
ik= -67108864
il=hY-hZ&ik+ig>>(uint(bi)%64)
im=il+at
oD=h0-h1&bk+int64(uint64(im)>>(uint(au)%64))
*_u32(a,uint32(l)+20)=uint32(oD)
oE=il-im&bj
*_u32(a,uint32(l)+16)=uint32(oE)
in=aa*ar+bC*cB+aG*cz+K*bB+L*ih+ij>>(uint(au)%64)
io=in+bh
oF=in-io&bk
*_u32(a,uint32(l)+36)=uint32(oF)
ip=h6-h7&ik+io>>(uint(bi)%64)*19
iq=ip+at
oG=h8-h9&bk+int64(uint64(iq)>>(uint(au)%64))
*_u32(a,uint32(l)+4)=uint32(oG)
oH=ip-iq&bj
*_u32(a,uint32(l))=uint32(oH)
y=121666
ir=base.I64_extend_i32_s(fb)*y
is=base.I64_extend_i32_s(eZ)*y
bl=16777216
it=is+bl
bm=25
iu=base.I64_extend_i32_s(eX)*y+it>>(uint(bm)%64)
bn=33554432
iv=iu+bn
bo=26
iw=ir+bl
bp=4261412864
*_i32(a,uint32(c)+108)=fa+base.I32_wrap_i64(ir+int64(uint64(iv)>>(uint(bo)%64))-iw&bp)
bq=4227858432
*_i32(a,uint32(c)+104)=eW+base.I32_wrap_i64(iu-iv&bq)
ix=base.I64_extend_i32_s(e7)*y
iy=ix+bl
iz=base.I64_extend_i32_s(e9)*y+iy>>(uint(bm)%64)
iA=iz+bn
*_i32(a,uint32(c)+100)=eY+base.I32_wrap_i64(int64(uint64(iA)>>(uint(bo)%64))+is-it&bp)
*_i32(a,uint32(c)+96)=e8+base.I32_wrap_i64(iz-iA&bq)
iB=base.I64_extend_i32_s(e3)*y
iC=iB+bl
iD=base.I64_extend_i32_s(e5)*y+iC>>(uint(bm)%64)
iE=iD+bn
*_i32(a,uint32(c)+92)=e6+base.I32_wrap_i64(int64(uint64(iE)>>(uint(bo)%64))+ix-iy&bp)
*_i32(a,uint32(c)+88)=e4+base.I32_wrap_i64(iD-iE&bq)
iF=base.I64_extend_i32_s(fd)*y+iw>>(uint(bm)%64)
iG=iF+bn
*_i32(a,uint32(c)+112)=fc+base.I32_wrap_i64(iF-iG&bq)
iH=base.I64_extend_i32_s(ff)*y
iI=iH+bl
*_i32(a,uint32(c)+116)=fe+base.I32_wrap_i64(int64(uint64(iG)>>(uint(bo)%64))+iH-iI&bp)
iJ=iI>>(uint(bm)%64)*19+base.I64_extend_i32_s(e1)*y
iK=iJ+bn
*_i32(a,uint32(c)+84)=e2+base.I32_wrap_i64(iB-iC&bp+int64(uint64(iK)>>(uint(bo)%64)))
*_i32(a,uint32(c)+80)=e0+base.I32_wrap_i64(iJ-iK&bq)
fw=c+224
Fn18302(m,c+128,c+320,fw)
a=m.M
Fn18302(m,fw,c+32,c+80)
a=m.M
fx=br-1
if fx!= -1{br=fx
cO=db
goto q
}
b6=c+224
Fn18304(m,b6,b6)
a=m.M
p=c+272
Fn18302(m,p,p,b6)
a=m.M
fy= *_i32(a,uint32(p)+32)
fz= *_i32(a,uint32(p)+28)
fA= *_i32(a,uint32(p)+24)
fB= *_i32(a,uint32(p)+20)
fC= *_i32(a,uint32(p)+16)
fD= *_i32(a,uint32(p)+12)
fE= *_i32(a,uint32(p)+8)
fF= *_i32(a,uint32(p)+4)
fG= *_i32(a,uint32(p))
b7= *_i32(a,uint32(p)+36)
b8=19
w=25
x=26
aI=((fy+(fz+(fA+(fB+(fC+(fD+(fE+(fF+(fG+(b7*b8+16777216)>>(uint(w)%32))>>(uint(x)%32))>>(uint(w)%32))>>(uint(x)%32))>>(uint(w)%32))>>(uint(x)%32))>>(uint(w)%32))>>(uint(x)%32))>>(uint(w)%32))>>(uint(x)%32)+b7)>>(uint(w)%32)*b8+fG
*_u8(a,uint32(l3))=uint8(aI)
fH=16
my=int32(uint32(aI)>>(uint(fH)%32))
*_u8(a,uint32(l3)+2)=uint8(my)
fI=8
mz=int32(uint32(aI)>>(uint(fI)%32))
*_u8(a,uint32(l3)+1)=uint8(mz)
aJ=fF+aI>>(uint(x)%32)
mA=int32(uint32(aJ)>>14)
*_u8(a,uint32(l3)+5)=uint8(mA)
b9=6
mB=int32(uint32(aJ)>>(uint(b9)%32))
*_u8(a,uint32(l3)+4)=uint8(mB)
fJ=24
bs=3
ca=2
mC=int32(uint32(aI)>>(uint(fJ)%32))&bs|aJ<<(uint(ca)%32)
*_u8(a,uint32(l3)+3)=uint8(mC)
aK=fE+aJ>>(uint(w)%32)
fK=13
mD=int32(uint32(aK)>>(uint(fK)%32))
*_u8(a,uint32(l3)+8)=uint8(mD)
cb=5
mE=int32(uint32(aK)>>(uint(cb)%32))
*_u8(a,uint32(l3)+7)=uint8(mE)
mF=aK<<(uint(bs)%32)|int32(uint32(aJ&29360128)>>22)
*_u8(a,uint32(l3)+6)=uint8(mF)
aL=fD+aK>>(uint(x)%32)
mG=int32(uint32(aL)>>11)
*_u8(a,uint32(l3)+11)=uint8(mG)
mH=int32(uint32(aL)>>(uint(bs)%32))
*_u8(a,uint32(l3)+10)=uint8(mH)
fL=21
mI=aL<<(uint(cb)%32)|int32(uint32(aK&65011712)>>(uint(fL)%32))
*_u8(a,uint32(l3)+9)=uint8(mI)
aM=fC+aL>>(uint(w)%32)
fM=18
mJ=int32(uint32(aM)>>(uint(fM)%32))
*_u8(a,uint32(l3)+15)=uint8(mJ)
fN=10
mK=int32(uint32(aM)>>(uint(fN)%32))
*_u8(a,uint32(l3)+14)=uint8(mK)
mL=int32(uint32(aM)>>(uint(ca)%32))
*_u8(a,uint32(l3)+13)=uint8(mL)
aN=fB+aM>>(uint(x)%32)
*_u8(a,uint32(l3)+16)=uint8(aN)
mM=aM<<(uint(b9)%32)|int32(uint32(aL&33030144)>>(uint(b8)%32))
*_u8(a,uint32(l3)+12)=uint8(mM)
mN=int32(uint32(aN)>>(uint(fH)%32))
*_u8(a,uint32(l3)+18)=uint8(mN)
mO=int32(uint32(aN)>>(uint(fI)%32))
*_u8(a,uint32(l3)+17)=uint8(mO)
aO=fA+aN>>(uint(w)%32)
mP=int32(uint32(aO)>>15)
*_u8(a,uint32(l3)+21)=uint8(mP)
mQ=int32(uint32(aO)>>7)
*_u8(a,uint32(l3)+20)=uint8(mQ)
fO=1
mR=int32(uint32(aN)>>(uint(fJ)%32))&fO|aO<<(uint(fO)%32)
*_u8(a,uint32(l3)+19)=uint8(mR)
aP=fz+aO>>(uint(x)%32)
mS=int32(uint32(aP)>>(uint(fK)%32))
*_u8(a,uint32(l3)+24)=uint8(mS)
mT=int32(uint32(aP)>>(uint(cb)%32))
*_u8(a,uint32(l3)+23)=uint8(mT)
mU=aP<<(uint(bs)%32)|int32(uint32(aO&58720256)>>23)
*_u8(a,uint32(l3)+22)=uint8(mU)
aQ=fy+aP>>(uint(w)%32)
mV=int32(uint32(aQ)>>12)
*_u8(a,uint32(l3)+27)=uint8(mV)
fP=4
mW=int32(uint32(aQ)>>(uint(fP)%32))
*_u8(a,uint32(l3)+26)=uint8(mW)
mX=aQ<<(uint(fP)%32)|int32(uint32(aP&31457280)>>(uint(fL)%32))
*_u8(a,uint32(l3)+25)=uint8(mX)
bt=b7+aQ>>(uint(x)%32)
mY=int32(uint32(bt)>>(uint(fN)%32))
*_u8(a,uint32(l3)+30)=uint8(mY)
mZ=int32(uint32(bt)>>(uint(ca)%32))
*_u8(a,uint32(l3)+29)=uint8(mZ)
m0=int32(uint32(bt&33292288)>>(uint(fM)%32))
*_u8(a,uint32(l3)+31)=uint8(m0)
m1=bt<<(uint(b9)%32)|int32(uint32(aQ&66060288)>>20)
*_u8(a,uint32(l3)+28)=uint8(m1)
Fn18832(m,c,32)
a=m.M
m2=m.ExcPending
if m2!=0{goto a
}
fQ=0
aR=fQ
fR=fQ
r:m3=int32(*_u8(a,uint32(aR)+uint32(_consts[81])))
fS=l3+aR
m4=int32(*_u8(a,uint32(fS)))
m5=int32(*_u8(a,uint32(aR)+uint32(_consts[82])))
m6=int32(*_u8(a,uint32(fS+1)))
fT=fR|(m3^m4)|(m5^m6)
fU=aR+2
if 32!=fU{aR=fU
fR=fT
goto r
}
m.G0=c+368
if fT!=0{goto b
}
Fn17928(m)
a=m.M
m7=m.ExcPending
if m7!=0{goto a
}
Fn17929(m,9118763,146,8413525)
a=m.M
m8=m.ExcPending
if m8!=0{goto a
}
fV=0
Fn17930(m,57,164,fV,fV)
a=m.M
m9=m.ExcPending
if m9!=0{goto a
}
return 0
j:fY= -1
goto k
l:fZ=fY
goto m
o:l9= -1
goto p
}
func Fn29075(m*base.Module,l0 int32,l1 int32){a:=m.M
var bi,i,hU,hV,hW,hX,hY,hZ,h0,h1,k,h2,h3,cM,cN,O int32
var ap,cO,cP,h4,cQ,cR,h5,h6,P,aq,cS,cT,h7,cU,cV,cW int32
var h8,h9,ia,ib,bj,ic,id,bk,cX,bl,ie,ig,ih,cY,bm,cZ int32
var ii,bn,c0,ij,c1,c2,c3,c4,g,ik,e,il,im,in,c5,c6 int32
var c7,io,c8,c9,ip,iq,ir,Q,bo,is,it,da,iu,iv,ar,iw int32
var ix,iy,iz,iA,db,C,iB,as,at,bp,bq,iC,iD,iE,iF,f int32
var iG,dc,l,iH,iI,iJ,iK,iL,iM,iN,dd,iO,iP,de,df,iQ int32
var dg,iR,iS,dh,di,iT,iU,iV,iW,iX,au,iY,iZ,i0,i1,dj int32
var i2,i3,dk,i4,i5,dl,dm,i6,i7,s,i8,i9,ja,jb,jc,br int32
var y,jd,je,dn,jf,do,dp,bs,bt,jg,jh,R,bu,dq,dr,ds int32
var dt,ji,jj,jk,jl,bv,jm,jn,jo,jp,jq,du,bw,dv,dw,jr int32
var js,jt,ju,dx,jv,jw,dy,jx,dz,jy,jz,bx,jA,jB,by,dA int32
var bz,jC,jD,jE,jF,dB,dC,jG,jH,jI,jJ,jK,S,jL,D,av int32
var dD,dE,bA,dF,dG,E,dH,dI,jM,jN,jO,dJ,jP,F,bB,dK int32
var bC,bD,aw,ax,ay,az,bE,G,bF,aA,aB,aC,aD,aE,dL,dM int32
var dN,bG,dO,dP,dQ,jQ,dR,dS,dT,dU,dV,dW,dX,dY,jR,dZ int32
var jS,d0,d1,d2,d3,jT,jU,d4,bH,bI,aF,jV,z,jW,d5,d6 int32
var d7,jX,c,jY,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej int32
var ek,el,em,en,eo,ep,eq,er,es,et,eu,aG,T,ev,jZ,j0 int32
var ew,ex,ey,bJ,U,j1,t,bK,bL,bM,aH,bN,ez,j2,eA,bO int32
var eB,eC,eD,aI,bP,aJ,V,bQ,A,j3,j4,eE,j5,eF,j6,j7 int32
var eG,eH,eI,eJ,eK,eL,eM,bR,eN,aK,W,bS,H,j8,j9,eO int32
var eP,ka,q,kb,kc,kd,ke,kf,kg,kh,eQ,ki,eR,kj,kk,eS int32
var kl,km,kn,ko,kp,kq,eT,j,kr,bT,ks,kt,b,ku,kv,bU int32
var kw,eU,kx,ky,kz,kA,bV,kB,eV,kC,I,kD,kE,eW,eX,aL int32
var aM,eY,eZ,kF,kG,kH,kI,e0,aN,X,kJ,kK,kL,kM,kN,kO int32
var e1,kP,kQ,aO,Y,bW,e2,e3,e4,kR,bX,aP,J,kS,kT,kU int32
var e5,e6,kV,kW,e7,Z,u,kX,kY,kZ,e8,e9,aQ,aR,fa,fb int32
var k0,k1,fc,aS,aT,fd,k2,k3,fe,k4,aU,bY,k5,k6,k7,k8 int32
var k9,aa,aV,ff,la,fg,lb,lc,fh,ld,le,fi,lf,fj,lg,lh int32
var li,lj,lk,bZ,d,fk,fl,b0,ll,lm,ln,lo,ab,lp,lq,fm int32
var lr,ls,lt,fn,aW,lu,b1,lv,fo,lw,lx,fp,ly,lz,lA,lB int32
var aX,fq,lC,lD,fr,b2,fs,ft,fu,b3,fv,fw,lE,fx,lF,lG int32
var aY,fy,b4,b5,lH,fz,lI,aZ,lJ,v,lK,b6,b7,lL,lM,fA int32
var fB,fC,lN,lO,lP,lQ,fD,fE,b8,fF,fG,lR,lS,lT,fH,lU int32
var lV,lW,lX,lY,b9,fI,fJ,ca,fK,fL,fM,lZ,l2,l3,l4,fN int32
var fO,K,a0,ac,cb,ad,cc,cd,l5,a1,l6,fP,l7,l8,fQ,ce int32
var cf,cg,a2,ch,a3,ci,l9,ma,fR,fS,fT,fU,mb,fV,mc,md int32
var fW,ae,fX,me,mf,mg,fY,mh,mi,fZ,f0,mj,mk,ml,f1,mm int32
var mn,f2,cj,ck,cl,a4,cm,a5,cn,mo,mp,f3,f4,f5,f6,co int32
var mq,mr,ms,f7,h,mt,f8,mu,cp,cq,f9,mv,mw,a6,mx,ga int32
var my,mz,gb,mA,mB,gc,gd,mC,af,ge,mD,mE,mF,gf,cr,mG int32
var mH,mI,mJ,gg,gh,gi,cs,mK,mL,mM,gj,ct,mN,mO,mP,mQ int32
var mR,mS,mT,a7,mU,mV,mW,mX,mY,cu,mZ,m0,m1,m2,m3,m4 int32
var m5,m6,gk,gl,m7,gm,gn,m8,m9,ag,na,nb,nc,cv,nd,ne int32
var w,nf,gp,gq,ng,a8,cw,nh,ni,a9,gr,gs,nj,nk,L,nl int32
var nm,gt,gu,gv,ba,gw,nn,no,np,nq,nr,ns,nt,nu,gx,nv int32
var o,gy,nw,nx,ny,gz,nz,nA,nB,nC,ah,nD,nE,nF,nG,x int32
var nH,gA,gB,nI,bb,cx,nJ,nK,bc,gC,gD,nL,nM,nN,bd,be int32
var nO,nP,nQ,nR,gE,cy,nS,gF,gG,cz,cA,nT,gH,nU,nV,nW int32
var nX,nY,nZ,n0,n,n1,n2,gI,gJ,ai,bf,gK,gL,n3,gM,gN int32
var n4,n5,aj,bg,gO,gP,n6,gQ,gR,gS,n7,n8 int32
var n9,oa,ob,oc,od,oe,of,og,oh,oi,oj,ok,ol,om,on,oo float64
var op,oq,or,os,ot,ou,ov,ow,ox,oy,oz,oA,oB,oC,oD,oE float64
var oF,oG,oH,oI,oJ,oK,oL,oM,oN,oO,oP,oQ,oR,oS,oT,oU float64
var oV,oW,cB,gT,cC,gU,oX,gV,oY,oZ,gW,gX,gY,gZ,o0,g0 float64
var g1,o1,o2,o3,o4,o5,r,g2,cD,g3,g4,g5,g6,g7,g8,p float64
var o6,g9,ha,hb,hc,hd,N,o7,ak,he,o8,cE,o9,pa,hf,hg float64
var hh,pb,pc,hi,hj,pd,cF,hk,hl,pe,B,pf,hm,hn,ho,hp float64
var pg,ph,pi,pj float64
var pk,pl,pm,pn,po,pp,pq,pr,ps,pt,pu,pv,pw,px,py,cG int64
var cH,al,hq,cI,hr,pz,pA,hs,cJ,am,ht,cK,pB,pC,hu,bh int64
var pD,hv,pE,pF,hw,pG,pH,pI,pJ,pK,pL,pM,pN,pO,pP,hx int64
var hy,hz,hA,hB,pQ,hC,an,ao,pR,hD,pS,hE,hF,hG,hH,hI int64
var pT,pU,pV,hJ,pW,pX,pY,hK,pZ,hL,hM,hN,p0,p1,hO,p2 int64
var p3,p4,p5,cL,hP,hQ,p6,hR,p7,hS,hT,p8,p9,qa,qb,qc int64
_,_,_=ig,jD,lK
bi=0
i= *_i32(a,uint32(l0))
hU= *_i32(a,uint32(i)+uint32(_consts[83]))
if hU!=0{goto aw
}
cY=i+256
bm=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
cZ=cY+bm
ii=int32(*_u8(a,uint32(cZ)))
bn=258792
ax:c0=bn+36
if c0==259116{c1=0
goto ay
}
ij=int32(*_u8(a,uint32(l0+bn)))
if ij==0{bn=c0
goto ax
}
c1=1
ay:c2=i+ii<<2
c3= *_i32(a,uint32(c2)+uint32(_consts[85]))
if c3!=2147483647{goto az
}
c4=0
aA: *_i32(a,uint32(c2)+uint32(_consts[85]))=c4|c1
g= *_i32(a,uint32(l0)+uint32(_consts[86]))
if g==0{goto J
}
ik= *_i32(a,uint32(i)+uint32(_consts[87]))
e= *_i32(a,uint32(ik)+16)
if e==0{goto J
}
ob= *_f64(a,uint32(e))
oc= *_f64(a,uint32(g))
*_f64(a,uint32(e))=base.F64_sub(ob,oc)
od= *_f64(a,uint32(e)+8)
oe= *_f64(a,uint32(g)+8)
*_f64(a,uint32(e)+8)=base.F64_sub(od,oe)
of= *_f64(a,uint32(e)+16)
og= *_f64(a,uint32(g)+16)
*_f64(a,uint32(e)+16)=base.F64_sub(of,og)
oh= *_f64(a,uint32(e)+24)
oi= *_f64(a,uint32(g)+24)
*_f64(a,uint32(e)+24)=base.F64_sub(oh,oi)
oj= *_f64(a,uint32(e)+32)
ok= *_f64(a,uint32(g)+32)
*_f64(a,uint32(e)+32)=base.F64_sub(oj,ok)
ol= *_f64(a,uint32(e)+40)
om= *_f64(a,uint32(g)+40)
*_f64(a,uint32(e)+40)=base.F64_sub(ol,om)
on= *_f64(a,uint32(e)+48)
oo= *_f64(a,uint32(g)+48)
*_f64(a,uint32(e)+48)=base.F64_sub(on,oo)
op= *_f64(a,uint32(e)+56)
oq= *_f64(a,uint32(g)+56)
*_f64(a,uint32(e)+56)=base.F64_sub(op,oq)
or= *_f64(a,uint32(e)+64)
os= *_f64(a,uint32(g)+64)
*_f64(a,uint32(e)+64)=base.F64_sub(or,os)
ot= *_f64(a,uint32(e)+72)
ou= *_f64(a,uint32(g)+72)
*_f64(a,uint32(e)+72)=base.F64_sub(ot,ou)
ov= *_f64(a,uint32(e)+80)
ow= *_f64(a,uint32(g)+80)
*_f64(a,uint32(e)+80)=base.F64_sub(ov,ow)
ox= *_f64(a,uint32(e)+88)
oy= *_f64(a,uint32(g)+88)
*_f64(a,uint32(e)+88)=base.F64_sub(ox,oy)
oz= *_f64(a,uint32(e)+96)
oA= *_f64(a,uint32(g)+96)
*_f64(a,uint32(e)+96)=base.F64_sub(oz,oA)
oB= *_f64(a,uint32(e)+104)
oC= *_f64(a,uint32(g)+104)
*_f64(a,uint32(e)+104)=base.F64_sub(oB,oC)
oD= *_f64(a,uint32(e)+112)
oE= *_f64(a,uint32(g)+112)
*_f64(a,uint32(e)+112)=base.F64_sub(oD,oE)
oF= *_f64(a,uint32(e)+120)
oG= *_f64(a,uint32(g)+120)
*_f64(a,uint32(e)+120)=base.F64_sub(oF,oG)
oH= *_f64(a,uint32(e)+128)
oI= *_f64(a,uint32(g)+128)
*_f64(a,uint32(e)+128)=base.F64_sub(oH,oI)
oJ= *_f64(a,uint32(e)+136)
oK= *_f64(a,uint32(g)+136)
*_f64(a,uint32(e)+136)=base.F64_sub(oJ,oK)
oL= *_f64(a,uint32(e)+144)
oM= *_f64(a,uint32(g)+144)
*_f64(a,uint32(e)+144)=base.F64_sub(oL,oM)
oN= *_f64(a,uint32(e)+152)
oO= *_f64(a,uint32(g)+152)
*_f64(a,uint32(e)+152)=base.F64_sub(oN,oO)
oP= *_f64(a,uint32(e)+160)
oQ= *_f64(a,uint32(g)+160)
*_f64(a,uint32(e)+160)=base.F64_sub(oP,oQ)
oR= *_f64(a,uint32(e)+168)
oS= *_f64(a,uint32(g)+168)
*_f64(a,uint32(e)+168)=base.F64_sub(oR,oS)
oT= *_f64(a,uint32(e)+184)
oU= *_f64(a,uint32(g)+184)
*_f64(a,uint32(e)+184)=base.F64_sub(oT,oU)
oV= *_f64(a,uint32(e)+176)
oW= *_f64(a,uint32(g)+176)
*_f64(a,uint32(e)+176)=base.F64_sub(oV,oW)
J:il= *_i32(a,uint32(l0)+uint32(_consts[88]))
if il==1{goto m
}
im=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if im==1{goto m
}
in=int32(*_u8(a,uint32(l0)+uint32(_consts[90])))
if in!=0{goto m
}
c5=i+12524
c6=2
c7=c5+bm<<(uint(c6)%32)
io= *_i32(a,uint32(c7))
if io!=c6{goto s
}
c8=1
c9=bm-c8
ip= *_i32(a,uint32(c5+c9<<2))
if ip!=c8{goto s
}
iq=int32(*_u8(a,uint32(c9+cY)))
if iq!=6{goto s
}
pm= *_i64(a,uint32(i)+184)
*_i64(a,uint32(l0)+uint32(_consts[91]))=pm
pn= *_i64(a,uint32(i)+176)
*_i64(a,uint32(l0)+uint32(_consts[92]))=pn
po= *_i64(a,uint32(i)+168)
*_i64(a,uint32(l0)+uint32(_consts[93]))=po
pp= *_i64(a,uint32(i)+160)
*_i64(a,uint32(l0)+uint32(_consts[94]))=pp
s:ir= *_i32(a,uint32(l0)+uint32(_consts[95]))
Q=8
bo=0
is=Fn27568(m,l0)
a=m.M
if is==bo{ar=bo
goto t
}
it= *_i32(a,uint32(l0)+uint32(_consts[96]))
if it!=0{ar=bo
goto t
}
da=1
iu=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
if iu==da{ar=da
goto t
}
iv= *_i32(a,uint32(l0)+uint32(_consts[98]))
ar=base.B2i32(1<iv)
t:if ar==0{C=Q
goto j
}
iw= *_i32(a,uint32(i)+uint32(_consts[99]))
if iw!=1{C=Q
goto j
}
ix= *_i32(a,uint32(i)+uint32(_consts[100]))
if ix!=1{C=Q
goto j
}
iy= *_i32(a,uint32(i)+uint32(_consts[101]))
if iy!=0{C=Q
goto j
}
iz= *_i32(a,uint32(ir)+40)
if iz!=0{C=Q
goto j
}
iA= *_i32(a,uint32(l0)+uint32(_consts[102]))
if iA!=0{goto aB
}
db=8
aC:C=db
j:iB= *_i32(a,uint32(l0)+uint32(_consts[103]))
as=0
at=l0+244140
aD:if as!=C{goto aE
}
iE= *_i32(a,uint32(c7))
if iE!=1{goto K
}
iF=int32(*_u8(a,uint32(cZ)))
if iF!=6{goto K
}
pq= *_i64(a,uint32(l0)+uint32(_consts[91]))
*_i64(a,uint32(i)+184)=pq
pr= *_i64(a,uint32(l0)+uint32(_consts[92]))
*_i64(a,uint32(i)+176)=pr
ps= *_i64(a,uint32(l0)+uint32(_consts[93]))
*_i64(a,uint32(i)+168)=ps
pt= *_i64(a,uint32(l0)+uint32(_consts[94]))
*_i64(a,uint32(i)+160)=pt
K:f= *_i32(a,uint32(l0))
iG=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
dc=int32(*_u8(a,uint32(f+iG)+256))
pu=int64(*_u32(a,uint32(l1)+8))
*_i32(a,uint32(l0)+uint32(_consts[104]))=base.I32_wrap_i64(pu)<<3
l= *_i32(a,uint32(l0)+uint32(_consts[105]))
iH= *_i32(a,uint32(l0)+uint32(_consts[106]))
iI= *_i32(a,uint32(l0)+uint32(_consts[107]))
Fn29490(m,l0,0,iH,iI)
a=m.M
iJ= *_i32(a,uint32(l0)+uint32(_consts[108]))
if iJ!=1{goto L
}
iK=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if iK==0{goto aF
}
iL= *_i32(a,uint32(l0)+uint32(_consts[110]))
if iL==0{goto L
}
iM= *_i32(a,uint32(l0)+uint32(_consts[105]))
iN= *_i32(a,uint32(l0)+uint32(_consts[95]))
dd= *_i32(a,uint32(iN)+72)
switch dd-8{case 0:cB=float64(0.25)
goto u
default:gT=float64(-1)
case 2:goto aG
case 4:goto aH
}
aI:iP= *_i32(a,uint32(l0)+uint32(_consts[104]))
pv= *_i64(a,uint32(l0)+uint32(_consts[111]))
de=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(gT,base.F64_convert_i32_s(iP)),base.F64_sqrt(base.F64_convert_i64_u(pv))))
df= *_i32(a,uint32(l0)+uint32(_consts[112]))
if df!=0{goto aJ
}
dg=de
aK: *_i32(a,uint32(l0)+uint32(_consts[112]))=dg
L:iR=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if iR!=0{goto aL
}
aF: *_i32(a,uint32(f)+uint32(_consts[113]))=l
iS= *_i32(a,uint32(f)+uint32(_consts[114]))
dh=2
*_i32(a,uint32(f)+uint32(_consts[114]))=(l+iS*3+dh)>>(uint(dh)%32)
di=1
iT= *_i32(a,uint32(l0)+uint32(_consts[115]))
if iT!=0{s=di
goto f
}
pw= *_i64(a,uint32(l0)+uint32(_consts[116]))
*_i64(a,uint32(l0)+uint32(_consts[117]))=base.I64_rotl(pw,int64(32))
s=di
f:i8= *_i32(a,uint32(f)+uint32(_consts[118]))
if i8<=l{goto aM
}
*_i32(a,uint32(f)+uint32(_consts[118]))=l
if s==0{goto k
}
aN: *_i32(a,uint32(f)+uint32(_consts[119]))=l
k:br= *_i32(a,uint32(l0)+uint32(_consts[104]))
y= *_i32(a,uint32(l0))
jd= *_i32(a,uint32(l0)+uint32(_consts[120]))
if jd==0{goto aO
}
py= *_i64(a,uint32(y)+uint32(_consts[121]))
je= *_i32(a,uint32(l0)+uint32(_consts[122]))
cG=py+base.I64_extend_i32_s(je-br)
aP:cH= *_i64(a,uint32(y)+uint32(_consts[123]))
if cG<cH{goto aQ
}
al=cH
aR: *_i64(a,uint32(y)+uint32(_consts[121]))=al
dn= *_i32(a,uint32(l0)+uint32(_consts[124]))
if dn==1{goto aS
}
hr=al
aT: *_i64(a,uint32(y)+uint32(_consts[125]))=hr
jf= *_i32(a,uint32(y)+uint32(_consts[126]))
if jf==0{goto M
}
do= *_i32(a,uint32(l0)+uint32(_consts[127]))
dp= *_i32(a,uint32(l0)+uint32(_consts[128]))
bs=do+1
bt=do*13568+22808
aU:if dp<=bs{goto M
}
jg= *_i32(a,uint32(l0)+uint32(_consts[129]))
jh= *_i32(a,uint32(l0)+uint32(_consts[115]))
R=jg+jh*dp*13568+bt
pz= *_i64(a,uint32(R)+uint32(_consts[130]))
oY= *_f64(a,uint32(R)+uint32(_consts[131]))
oZ=Fn37889(m,base.F64_div(base.F64_convert_i64_s(pz),oY))
a=m.M
bu=R+216
pA= *_i64(a,uint32(bu))
hs=pA+base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(oZ)-br)
cJ= *_i64(a,uint32(R))
if hs<cJ{goto aV
}
am=cJ
aW: *_i64(a,uint32(bu))=am
dq=R+184
*_i64(a,uint32(dq))=am
if dn==1{goto aX
}
aY:bs=bs+1
bt=bt+13568
goto aU
d:return
aw:hV= *_i32(a,uint32(i)+uint32(_consts[132]))
if hV==0{goto g
}
hW= *_i32(a,uint32(l1)+8)
if hW==0{goto g
}
hX= *_i32(a,uint32(l0)+uint32(_consts[133]))
if hX==0{goto aZ
}
a0:h1=m.G0
k=h1-336
m.G0=k
h2= *_i32(a,uint32(l0)+uint32(_consts[134]))
h3= *_i32(a,uint32(l0)+uint32(_consts[135]))
cM= *_i32(a,uint32(l0)+uint32(_consts[136]))
cN= *_i32(a,uint32(l0)+uint32(_consts[137]))
Fn28594(m,h2,h3+1228,k+8,cM,cN)
a=m.M
O= -32
ap=64
a1:if O!=0{goto a2
}
if uint32(cM)<=uint32(cN){goto v
}
h5= *_i32(a,uint32(l0)+uint32(_consts[134]))
h6= *_i32(a,uint32(h5)+140)
if h6&8==0{goto v
}
P= -32
aq=88
a3:if P==0{goto v
}
cS=168
cT=k+cS
h7= *_i32(a,uint32(k+aq- -64))
*_i32(a,uint32(cT+aq))=h7
cU=cT+P
cV=8
cW=k+cV+P
oa= *_f64(a,uint32(cW+112))
*_f64(a,uint32(cU+cS))=oa
pl= *_i64(a,uint32(cW+144))
*_i64(a,uint32(cU+136))=pl
P=P+cV
aq=aq+4
goto a3
g:ia= *_i32(a,uint32(l1)+40)
if ia!=1{goto d
}
ib= *_i32(a,uint32(l0))
bj= *_i32(a,uint32(ib)+236)
ic= *_i32(a,uint32(l1)+32)
id=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if bj==0{goto w
}
bk=bj+id<<4
cX= *_i32(a,uint32(bk)+8)
if cX==0{goto w
}
bl=bk+8
if ic==0{goto a4
}
a5:ig=Fn29251(m,bj,bk+12)
a=m.M
ih= *_i32(a,uint32(bl))
*_i32(a,uint32(bl))=ih-1
w:return
aZ:hY= *_i32(a,uint32(l0)+uint32(_consts[88]))
if hY==1{goto g
}
hZ=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if hZ==1{goto g
}
h0= *_i32(a,uint32(l0)+uint32(_consts[120]))
if h0==0{goto g
}
goto a0
a2:cO=8
cP=k+cO
h4= *_i32(a,uint32(cP+ap))
*_i32(a,uint32(k+ap+112))=h4
cQ=k+168+O
cR=cP+O
n9= *_f64(a,uint32(cR+32))
*_f64(a,uint32(cQ+88))=n9
pk= *_i64(a,uint32(cR- -64))
*_i64(a,uint32(cQ+56))=pk
O=O+cO
ap=ap+4
goto a1
v: *_i32(a,uint32(k)+168)=3
h8= *_i32(a,uint32(l0))
h9= *_i32(a,uint32(h8)+244)
Fn26103(m,h9,k+168)
a=m.M
m.G0=k+336
goto g
a4:ie= *_i32(a,uint32(bl)+8)
if cX!=ie{goto w
}
goto a5
az:c4=c3
goto aA
m:jy= *_i32(a,uint32(l1)+40)
if jy==1{goto a6
}
a7:jF= *_i32(a,uint32(l0)+uint32(_consts[120]))
if jF!=0{goto a8
}
a9:dC= *_i32(a,uint32(l0)+uint32(_consts[88]))
jG= *_i32(a,uint32(i)+uint32(_consts[138]))
if jG!=0{goto ba
}
fj=dC
bb:if fj==1{goto n
}
bc:lg=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if lg==1{goto n
}
lh= *_i32(a,uint32(l0)+uint32(_consts[88]))
if lh!=0{goto bd
}
li= *_i32(a,uint32(l0))
lj= *_i32(a,uint32(li)+uint32(_consts[139]))
if lj==0{goto be
}
lk=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
bZ=base.B2i32(lk==1)
N:if bZ==0{goto bf
}
bg:f7=7
h= *_i32(a,uint32(l0))
mt=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
f8= *_i32(a,uint32(h+mt<<2)+1008)
if uint32(f8)<=uint32(f7){goto bh
}
cp=f7
bi:cq=i+69588
f9=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if f9&253==0{goto O
}
mv=int32(*_u8(a,uint32(l0)+uint32(_consts[140])))
if mv!=0{goto O
}
mw=int32(*_u8(a,uint32(l0)+uint32(_consts[141])))
if mw!=1{goto P
}
O:a6=0
bj:if a6==32{goto bk
}
*_i32(a,uint32(a6+cq))= -1
a6=a6+4
goto bj
aB:db=7
goto aC
aE:if int32(uint32(iB)>>(uint(as)%32))&1!=0{goto bl
}
bm:as=as+1
at=at+4
goto aD
bl:bp= *_i32(a,uint32(l0)+uint32(_consts[135]))
bq= *_i32(a,uint32(at))
if bq!=0{goto bn
}
bo: *_i32(a,uint32(at))=bp
iD= *_i32(a,uint32(bp))
*_i32(a,uint32(bp))=iD+1
goto bm
bn:iC= *_i32(a,uint32(bq))
*_i32(a,uint32(bq))=iC-1
goto bo
aL:iU= *_i32(a,uint32(l0))
iV= *_i32(a,uint32(iU)+uint32(_consts[126]))
if iV!=0{goto bp
}
bq:iX= *_i32(a,uint32(l0)+uint32(_consts[142]))
if iX!=0{goto Q
}
au=0
iY= *_i32(a,uint32(l0)+uint32(_consts[143]))
if iY!=0{s=au
goto f
}
iZ=int32(*_u8(a,uint32(l0)+uint32(_consts[144])))
if iZ!=0{s=au
goto f
}
if dc==6{s=au
goto f
}
i0=int32(*_u8(a,uint32(l0)+uint32(_consts[145])))
if i0!=0{s=au
goto f
}
Q: *_i32(a,uint32(f)+uint32(_consts[146]))=l
i1= *_i32(a,uint32(f)+uint32(_consts[147]))
dj=2
*_i32(a,uint32(f)+uint32(_consts[147]))=(l+i1*3+dj)>>(uint(dj)%32)
i2= *_i32(a,uint32(f)+uint32(_consts[148]))
*_i32(a,uint32(f)+uint32(_consts[148]))=i2+1
i3= *_i32(a,uint32(l0)+uint32(_consts[95]))
dk= *_i32(a,uint32(i3)+72)
switch dk-8{case 0:cC=float64(0.25)
goto x
default:gU=float64(-1)
case 2:goto br
case 4:goto bs
}
bt:oX= *_f64(a,uint32(f)+uint32(_consts[149]))
gV=base.F64_add(gU,oX)
*_f64(a,uint32(f)+uint32(_consts[149]))=gV
i5= *_i32(a,uint32(l0)+uint32(_consts[150]))
dl=i5+l
*_i32(a,uint32(l0)+uint32(_consts[150]))=dl
dm= *_i32(a,uint32(f)+uint32(_consts[148]))
*_f64(a,uint32(f)+uint32(_consts[151]))=base.F64_div(gV,base.F64_convert_i32_s(dm))
i6=base.I32_div_s(dl,dm)
*_i32(a,uint32(l0)+uint32(_consts[152]))=i6
i7=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
s=base.B2i32(i7==0)
goto f
u:iO=Fn27029(m,iM,0,dd)
a=m.M
gT=base.F64_mul(cB,base.F64_convert_i32_s(iO))
goto aI
aH:cB=float64(0.015625)
goto u
aG:cB=float64(0.0625)
goto u
aJ:iQ=base.I32_div_s(df*7+de,int32(8))
dg=iQ
goto aK
bp:iW= *_i32(a,uint32(l0)+uint32(_consts[108]))
if iW==1{goto Q
}
goto bq
x:i4=Fn27029(m,l,0,dk)
a=m.M
gU=base.F64_mul(cC,base.F64_convert_i32_s(i4))
goto bt
bs:cC=float64(0.015625)
goto x
br:cC=float64(0.0625)
goto x
aM:if s!=0{goto bu
}
i9= *_i32(a,uint32(f)+uint32(_consts[153]))
if i9!=0{goto k
}
ja=int32(*_u8(a,uint32(l0)+uint32(_consts[145])))
if ja!=0{goto R
}
if dc==6{goto R
}
jb=int32(*_u8(a,uint32(l0)+uint32(_consts[144])))
if jb!=1{goto k
}
jc= *_i32(a,uint32(l0)+uint32(_consts[143]))
if jc!=0{goto k
}
R: *_i32(a,uint32(f)+uint32(_consts[118]))=l
goto k
bu: *_i32(a,uint32(f)+uint32(_consts[118]))=l
goto aN
bv:dr= *_i32(a,uint32(l0)+uint32(_consts[122]))
*_i32(a,uint32(l0)+uint32(_consts[154]))=dr
ds=1
dt= *_i32(a,uint32(l0)+uint32(_consts[106]))
ji= *_i32(a,uint32(l0)+uint32(_consts[155]))
if dt!=ji{bv=ds
goto S
}
jj= *_i32(a,uint32(l0)+uint32(_consts[156]))
if dt!=jj{bv=ds
goto S
}
jk= *_i32(a,uint32(l0)+uint32(_consts[157]))
jl= *_i32(a,uint32(l0)+uint32(_consts[158]))
bv=base.B2i32(jk!=jl)
S:if bv!=0{goto bw
}
bx:du= *_i32(a,uint32(l0)+uint32(_consts[104]))
bw=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if bw==0{goto by
}
pB=int64(*_i32(a,uint32(l0)+uint32(_consts[116])))
pC=int64(*_i32(a,uint32(f)+uint32(_consts[159])))
hu=3
bh=2
pD=int64(uint64(pB+pC*hu+bh)>>(uint(bh)%64))
*_u32(a,uint32(f)+uint32(_consts[159]))=uint32(pD)
hv=base.I64_extend_i32_s(du)
pE=int64(*_i32(a,uint32(f)+uint32(_consts[160])))
pF=int64(uint64(hv+pE*hu+bh)>>(uint(bh)%64))
*_u32(a,uint32(f)+uint32(_consts[160]))=uint32(pF)
hw=hv
bz:pG= *_i64(a,uint32(f)+uint32(_consts[161]))
*_i64(a,uint32(f)+uint32(_consts[161]))=pG+hw
pH= *_i64(a,uint32(f)+uint32(_consts[162]))
dv= *_i32(a,uint32(l0)+uint32(_consts[120]))
if dv!=0{goto bA
}
dw=0
bB: *_i64(a,uint32(f)+uint32(_consts[162]))=pH+base.I64_extend_i32_s(dw)
jr= *_i32(a,uint32(l0)+uint32(_consts[96]))
if jr<3{goto o
}
js=int32(*_u8(a,uint32(l0)+uint32(_consts[163])))
if js&1==0{goto o
}
jt=int32(*_u8(a,uint32(l0)+uint32(_consts[145])))
if jt!=1{goto o
}
switch bw{case 0,3:goto o
default:}
*_i32(a,uint32(l0)+uint32(_consts[164]))=0
ju=int32(*_u8(a,uint32(l0)+uint32(_consts[144])))
if ju!=0{goto T
}
U:dz= *_i32(a,uint32(l0)+uint32(_consts[165]))
pI= *_i64(a,uint32(l0)+uint32(_consts[166]))
if uint64(pI)<=9999{goto bC
}
bD: *_i64(a,uint32(l0)+uint32(_consts[167]))=0
pJ= *_i64(a,uint32(l0)+uint32(_consts[106]))
*_i64(a,uint32(l0)+uint32(_consts[168]))=pJ
*_i32(a,uint32(l0)+uint32(_consts[165]))=dz+1
goto m
aO:px= *_i64(a,uint32(y)+uint32(_consts[121]))
cG=px-base.I64_extend_i32_s(br)
goto aP
aQ:al=cG
goto aR
aS:hq=0-cH
if hq<al{goto bE
}
cI=hq
bF: *_i64(a,uint32(y)+uint32(_consts[121]))=cI
hr=cI
goto aT
bE:cI=al
goto bF
M:goto bv
aV:am=hs
goto aW
aX:ht=0-cJ
if ht<am{goto bG
}
cK=ht
bH: *_i64(a,uint32(dq))=cK
*_i64(a,uint32(bu))=cK
goto aY
bG:cK=am
goto bH
bw:gW=float64(2.147483647e+09)
jm= *_i32(a,uint32(l0)+uint32(_consts[116]))
jn= *_i32(a,uint32(l0)+uint32(_consts[169]))
jo= *_i32(a,uint32(l0)+uint32(_consts[170]))
jp= *_i32(a,uint32(l0)+uint32(_consts[107]))
jq= *_i32(a,uint32(l0)+uint32(_consts[106]))
gX=base.F64_div(base.F64_convert_i32_s(jm),base.F64_div(base.F64_convert_i32_s(jn*jo),base.F64_convert_i32_s(jp*jq)))
if base.F64_ge(gX,gW)!=0{goto bI
}
gY=gX
bJ: *_i32(a,uint32(l0)+uint32(_consts[116]))=base.I32_trunc_sat_f64_s(gY)
goto bx
bI:gY=gW
goto bJ
by:hw=base.I64_extend_i32_s(du)
goto bz
bA:dw=dr
goto bB
T:jx= *_i32(a,uint32(l0)+uint32(_consts[171]))
*_i32(a,uint32(l0)+uint32(_consts[172]))=jx
goto U
o:dx=int32(*_u8(a,uint32(l0)+uint32(_consts[144])))
if dx==0{goto bK
}
bL: *_i32(a,uint32(l0)+uint32(_consts[164]))=0
V:if bw==0{goto bM
}
bN:if dx==0{goto U
}
goto T
bO:if dv==0{goto V
}
jw= *_i32(a,uint32(l0)+uint32(_consts[164]))
*_i32(a,uint32(l0)+uint32(_consts[164]))=jw+1
goto V
bK:jv= *_i32(a,uint32(l0)+uint32(_consts[143]))
if jv==0{goto bO
}
goto bL
bM:dy=0
*_i32(a,uint32(l0)+uint32(_consts[173]))=dy
*_i32(a,uint32(l0)+uint32(_consts[174]))=dy
goto bN
bC: *_i32(a,uint32(l0)+uint32(_consts[175]))=dz
goto bD
a6:jz= *_i32(a,uint32(l0))
bx= *_i32(a,uint32(jz)+236)
jA= *_i32(a,uint32(l1)+32)
jB=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if bx==0{goto y
}
by=bx+jB<<4
dA= *_i32(a,uint32(by)+8)
if dA==0{goto y
}
bz=by+8
if jA==0{goto bP
}
bQ:jD=Fn29251(m,bx,by+12)
a=m.M
jE= *_i32(a,uint32(bz))
*_i32(a,uint32(bz))=jE-1
y:goto a7
bP:jC= *_i32(a,uint32(bz)+8)
if dA!=jC{goto y
}
goto bQ
a8:dB= *_i32(a,uint32(l0))
pK= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(dB)+192)=pK
pL= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(dB)+200)=pL
goto a9
n:nd= *_i32(a,uint32(i)+uint32(_consts[101]))
if nd==0{goto z
}
ne=int32(*_u8(a,uint32(l0)+uint32(_consts[90])))
if ne!=0{goto z
}
w= *_i32(a,uint32(l0))
nf= *_i32(a,uint32(w)+uint32(_consts[126]))
if nf!=0{goto bR
}
gp=243760
bS:gq= *_i32(a,uint32(l0+gp))
ng=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if ng==0{goto bT
}
ni= *_i32(a,uint32(w)+uint32(_consts[101]))
if ni==0{goto A
}
a9=0
bU:if a9==28{goto A
}
gr= *_i32(a,uint32(a9+(w+80264)))
gs=gr<<2
nj= *_i32(a,uint32(w+80292+gs))
if nj!=0{goto bV
}
bW:a9=a9+4
goto bU
ba:if dC==1{goto n
}
jH=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if jH==1{goto bc
}
jI=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if jI!=0{goto W
}
jJ=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
jK=int32(*_u8(a,uint32(i+jJ)+uint32(_consts[176])))
if jK!=0{goto W
}
Fn29243(m,l0)
a=m.M
W:S= *_i32(a,uint32(l1)+8)
pM= *_i64(a,uint32(l1)+16)
pN= *_i64(a,uint32(l1)+24)
jL=m.G0
D=jL-16
m.G0=D
av= *_i32(a,uint32(l0)+uint32(_consts[106]))
dD= *_i32(a,uint32(l0)+uint32(_consts[155]))
if av==dD{goto bX
}
dE=31
bY:bA= *_i32(a,uint32(l0)+uint32(_consts[177]))
dF=0
if dF<bA{goto bZ
}
dG=dF
b0:E= *_i32(a,uint32(l0)+uint32(_consts[178]))
dH=0
if dH<E{goto b1
}
dI=dH
b2:jM=int32(*_u8(a,uint32(l0)+uint32(_consts[179])))
jN= *_i32(a,uint32(l0)+uint32(_consts[180]))
jO= *_i32(a,uint32(l0)+uint32(_consts[133]))
dJ= *_i32(a,uint32(l0)+uint32(_consts[120]))
jP= *_i32(a,uint32(l0)+uint32(_consts[181]))
F= *_i32(a,uint32(l0)+uint32(_consts[107]))
bB= *_i32(a,uint32(l0))
dK=2147483647
bC=jN
bD=bi
aw=dK
ax=dK
ay=bi
az=bi
bE=1
b3:if dG!=bD{goto b4
}
pO=int64(*_i32(a,uint32(l0)+uint32(_consts[107])))
pP=int64(*_i32(a,uint32(l0)+uint32(_consts[155])))
jS= *_i32(a,uint32(l0)+uint32(_consts[95]))
d0=int32(*_u8(a,uint32(jS)+69))
if d0==1{goto b5
}
hx=36
b6:if d0!=0{goto b7
}
hy=15
b8:d1=129
if uint32(S)<=uint32(d1){goto b9
}
d2=S
ca:gZ=base.F64_div(base.F64_convert_i64_s(pO*pP*hy>>3),base.F64_convert_i32_u(d2-128))
d3=1
jT= *_i32(a,uint32(l0)+uint32(_consts[182]))
jU= *_i32(a,uint32(l0)+uint32(_consts[183]))
d4=int32(int64(d3<<(uint(jT+8)%32))|int64(d3<<(uint(jU)%32)))
bH=F*dD
bI=bA*E
aF= *_i32(a,uint32(l0)+uint32(_consts[95]))
jV=int32(*_u8(a,uint32(aF)+57))
z=0
cb:jW= *_i32(a,uint32(aF)+112)
if z<=jW{goto cc
}
m.G0=D+16
lf= *_i32(a,uint32(l0)+uint32(_consts[88]))
fj=lf
goto bb
bX:dE=15
goto bY
bZ:dG=bA
goto b0
b1:dI=E
goto b2
b4:G=bC
bF=dI
aA=aw
aB=ax
aC=ay
aD=az
aE=bE
cd:if bF==0{bC=bC+E*23792
bD=bD+1
aw=aA
ax=aB
ay=aC
az=aD
bE=aE
goto b3
}
dL= *_i32(a,uint32(G+12))
dM=8
dN= *_i32(a,uint32(G+dM))
bG=dL-dN
dO=base.I32_div_s(jM<<2*bG,dM)
if dO<aC{goto ce
}
dP=dO
cf:dQ=4
jQ= *_i32(a,uint32(G+dQ))
dR= *_i32(a,uint32(G))
dS=bG*(jQ-dR)<<(uint(dQ)%32)
if dS<aD{goto cg
}
dT=dS
ch:dU=F-dR<<2
if aB<dU{goto ci
}
dV=dU
cj:dW=av-dN<<2
if aA<dW{goto ck
}
dX=dW
cl:if dE<bG{goto cm
}
dY=0
cn:jR= *_i32(a,uint32(l0)+uint32(_consts[184]))
if dL==jR{goto co
}
dZ=dY
cp:G=G+23792
bF=bF-1
aA=dX
aB=dV
aC=dP
aD=dT
aE=dZ
goto cd
ce:dP=aC
goto cf
cg:dT=aD
goto ch
ci:dV=aB
goto cj
ck:dX=aA
goto cl
cm:dY=aE
goto cn
co:dZ=aE
goto cp
b5:hx=30
goto b6
b7:hy=hx
goto b8
b9:d2=d1
goto ca
h:z=z+1
goto cb
cc:d5=z<<2
d6= *_i32(a,uint32(aF+116+d5))
if d6&d4!=d4{goto cq
}
d7=0
cr:if d7!=0{goto h
}
jX= *_i32(a,uint32(bB)+uint32(_consts[138]))
if int32(uint32(jX)>>(uint(z)%32))&1==0{goto h
}
c= *_i32(a,uint32(d5+(bB+24072)))
jY= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=jY&bE
o0= *_f64(a,uint32(c)+32)
*_f64(a,uint32(c)+32)=base.F64_add(o0,base.F64_convert_i32_u(S))
d8= *_i32(a,uint32(c)+4)
if az<d8{goto cs
}
d9=az
ct: *_i32(a,uint32(c)+4)=d9
ea= *_i32(a,uint32(c)+8)
if ay<ea{goto cu
}
eb=ay
cv: *_i32(a,uint32(c)+8)=eb
ec= *_i32(a,uint32(c)+12)
if ec<aw{goto cw
}
ed=aw
cx: *_i32(a,uint32(c)+12)=ed
ee= *_i32(a,uint32(c)+16)
if ee<ax{goto cy
}
ef=ax
cz: *_i32(a,uint32(c)+16)=ef
eg= *_i32(a,uint32(c)+24)
if eg<av{goto cA
}
eh=av
cB: *_i32(a,uint32(c)+24)=eh
ei= *_i32(a,uint32(c)+28)
if ei<F{goto cC
}
ej=F
cD: *_i32(a,uint32(c)+28)=ej
g0= *_f64(a,uint32(c)+48)
if base.F64_lt(g0,gZ)!=0{goto cE
}
g1=gZ
cF: *_f64(a,uint32(c)+48)=g1
ek= *_i32(a,uint32(c)+60)
if bH<ek{goto cG
}
el=bH
cH: *_i32(a,uint32(c)+60)=el
em= *_i32(a,uint32(c)+64)
en= *_i32(a,uint32(l0)+uint32(_consts[155]))
if en<em{goto cI
}
eo=en
cJ: *_i32(a,uint32(c)+64)=eo
ep= *_i32(a,uint32(c)+68)
if F<ep{goto cK
}
eq=F
cL: *_i32(a,uint32(c)+68)=eq
er= *_i32(a,uint32(c)+84)
if E<er{goto cM
}
es=E
cN: *_i32(a,uint32(c)+84)=es
et= *_i32(a,uint32(c)+80)
if bI<et{goto cO
}
eu=bI
cP: *_i32(a,uint32(c)+80)=eu
aG=c+136
T= *_i32(a,uint32(c)+uint32(_consts[185]))
if T<=255{goto cQ
}
j0= *_i32(a,uint32(c)+uint32(_consts[186]))
ew=1
ex=base.I32_rem_s(j0+ew,int32(256))
*_i32(a,uint32(c)+uint32(_consts[186]))=ex
ey=T-ew
bJ=ex
U=T
cR:j1=base.I32_rem_s(ey+bJ,int32(256))
t=aG+j1*40
*_i32(a,uint32(t)+36)=jO
*_i32(a,uint32(t)+32)=dJ
*_i32(a,uint32(t)+28)=bI
*_i32(a,uint32(t)+24)=jP
*_i32(a,uint32(t)+20)=bH
*_i32(a,uint32(t)+16)=S
*_i64(a,uint32(t)+8)=pN
*_i64(a,uint32(t))=pM
if dJ!=0{goto cS
}
cT:aK=0
W=c
bS=c+10508
cU:if aK==28{goto cV
}
b=c+10384+aK*1968
ku=int32(*_u8(a,uint32(b)))
if ku!=0{goto b
}
kv= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+64)=kv+1
bU= *_i32(a,uint32(l0)+uint32(_consts[133]))
kw= *_i32(a,uint32(l0)+uint32(_consts[120]))
eU=bU|kw
kx= *_i32(a,uint32(l0)+uint32(_consts[155]))
ky= *_i32(a,uint32(l0)+uint32(_consts[107]))
if bU==0{goto cW
}
cX:if eU!=0{goto cY
}
cZ:bV=kx*ky
kB= *_i32(a,uint32(b)+1920)
eV=kB+S<<3
*_i32(a,uint32(b)+1920)=eV
if bU!=0{goto c0
}
kH=int32(*_u8(a,uint32(b)+1))
kI= *_i32(a,uint32(b)+68)
e0= *_i32(a,uint32(b)+8)
o5= *_f64(a,uint32(b)+40)
if kH!=1{goto c1
}
g8=float64(-1)
c2:p=g8
X:if base.F64_lt(p,float64(0))!=0{goto Y
}
kL= *_i32(a,uint32(b)+1944)
*_i32(a,uint32(b)+1944)=bV
o6= *_f64(a,uint32(b)+1928)
*_f64(a,uint32(b)+1928)=p
g9= *_f64(a,uint32(b)+1960)
ha=base.F64_div(base.F64_convert_i32_s(kL),base.F64_sub(p,o6))
if base.F64_lt(ha,g9)!=0{goto c3
}
hb=ha
c4: *_f64(a,uint32(b)+1960)=hb
hc= *_f64(a,uint32(b)+1912)
kM= *_i32(a,uint32(b)+4)
hd=base.F64_add(p,base.F64_div(base.F64_convert_i32_s(kM+e0),float64(-90000)))
if base.F64_gt(hc,hd)!=0{goto c5
}
N=hd
c6: *_f64(a,uint32(b)+1904)=N
o7= *_f64(a,uint32(b)+56)
ak=base.F64_add(base.F64_div(base.F64_convert_i32_u(eV),o7),N)
*_f64(a,uint32(b)+1912)=ak
if base.F64_lt(p,ak)==0{goto Z
}
kN=int32(*_u8(a,uint32(b)+2))
if kN!=0{goto Z
}
kO=5
*_u8(a,uint32(b))=uint8(kO)
b:fi=1968
aK=aK+1
W=W+fi
bS=bS+fi
goto cU
cq:d7=d6
goto cr
cs:d9=d8
goto ct
cu:eb=ea
goto cv
cw:ed=ec
goto cx
cy:ef=ee
goto cz
cA:eh=eg
goto cB
cC:ej=ei
goto cD
cE:g1=g0
goto cF
cG:el=ek
goto cH
cI:eo=em
goto cJ
cK:eq=ep
goto cL
cM:es=er
goto cN
cO:eu=et
goto cP
cQ:ev=T+1
*_i32(a,uint32(c)+uint32(_consts[185]))=ev
jZ= *_i32(a,uint32(c)+uint32(_consts[186]))
ey=T
bJ=jZ
U=ev
goto cR
cS:hz=10000000
bK=base.I32_rem_s(bJ+U-1,int32(256))
hA= *_i64(a,uint32(aG+bK*40)+8)
if hA<=hz{goto c7
}
hB=hA
c8:bL=bK
bM= -1
aH=1
c9:if bM+U-1<0{goto aa
}
if bL<=0{goto da
}
bN=bL-1
db:ez=aG+bN*40
j2= *_i32(a,uint32(ez)+32)
if j2!=0{goto dc
}
dd:eA=1
bL=bN
bM=bM-eA
aH=aH+eA
goto c9
c7:hB=hz
goto c8
de:if U<aH{goto df
}
bO=aH
dg:eB=0
if eB<bO{goto dh
}
eC=eB
di:hC=0
eD=0
aI=bK
bP=eC
aJ=eD
V=0
bQ=eD
an=hC
ao=hC
dj:if bP!=0{goto dk
}
eG= *_i32(a,uint32(c)+72)
if V<eG{goto dl
}
eH=V
dm: *_i32(a,uint32(c)+72)=eH
hF= *_i64(a,uint32(c)+88)
if an<hF{goto dn
}
hG=an
do: *_i64(a,uint32(c)+88)=hG
hH= *_i64(a,uint32(c)+96)
if ao<hH{goto dp
}
hI=ao
dq: *_i64(a,uint32(c)+96)=hI
eI= *_i32(a,uint32(c)+76)
if aJ<eI{goto dr
}
eJ=aJ
ds: *_i32(a,uint32(c)+76)=eJ
eK= *_i32(a,uint32(c))
eL=2147483647
eM=bQ<<3
if uint32(eL)<=uint32(eM){goto dt
}
bR=eM
du:if bR<eK{goto dv
}
eN=bR
dw: *_i32(a,uint32(c))=eN
o1= *_f64(a,uint32(c)+40)
pT= *_i64(a,uint32(l0)+uint32(_consts[187]))
pU= *_i64(a,uint32(l0)+uint32(_consts[188]))
*_f64(a,uint32(c)+40)=base.F64_add(o1,base.F64_div(base.F64_convert_i64_s(pT-pU),float64(1e+07)))
goto cT
aa:goto de
da:bN=255
goto db
dc:pQ= *_i64(a,uint32(ez))
if pQ<hB-10000000{goto aa
}
goto dd
df:bO=U
goto dg
dh:eC=bO
goto di
dk:A=aG+aI*40
j3= *_i32(a,uint32(A)+36)
if j3==0{goto dx
}
eE=V
hD=ao
dy:j5= *_i32(a,uint32(A)+32)
if j5!=0{goto dz
}
hE=an
dA:if aI<=0{goto dB
}
eF=aI-1
dC:j6= *_i32(a,uint32(A)+16)
j7= *_i32(a,uint32(A)+28)
aI=eF
bP=bP-1
aJ=j7+aJ
V=eE
bQ=j6+bQ
an=hE
ao=hD
goto dj
dx:pR=int64(*_i32(a,uint32(A)+20))
j4= *_i32(a,uint32(A)+24)
eE=j4+V
hD=ao+pR
goto dy
dz:pS=int64(*_i32(a,uint32(A)+20))
hE=an+pS
goto dA
dB:eF=255
goto dC
dl:eH=eG
goto dm
dn:hG=hF
goto do
dp:hI=hH
goto dq
dr:eJ=eI
goto ds
dt:bR=eL
goto du
dv:eN=eK
goto dw
cV:H=int32(*_u8(a,uint32(z+(bB+24036))))
if 28<=uint32(H){goto h
}
j8= *_i32(a,uint32(l0)+uint32(_consts[189]))
if j8==0{goto h
}
j9=int32(*_u8(a,uint32(z+(aF+321))))
eO=c+H*1968
eP=int32(*_u8(a,uint32(eO)+uint32(_consts[190])))
if eP==7{goto ab
}
if eP==0{goto ab
}
j=19
a:if j==21{goto h
}
kr= *_i32(a,uint32(l0)+uint32(_consts[191]))
*_i32(a,uint32(D)+4)=H&3
bT=2
ks= *_i32(a,uint32(j<<(uint(bT)%32))+uint32(_consts[192]))
*_i32(a,uint32(D)+8)=ks
*_i32(a,uint32(D))=int32(uint32(H)>>(uint(bT)%32))+bT
Fn26098(m,kr,1,8633505,D)
a=m.M
kt=m.ExcPending
if kt!=0{goto dD
}
goto h
ab:ka= *_i32(a,uint32(c)+60)
q=H*80
kb= *_i32(a,uint32(q)+uint32(_consts[193]))
if kb<ka{goto dE
}
kc= *_i32(a,uint32(c)+64)
kd= *_i32(a,uint32(q)+uint32(_consts[194]))
if kd<kc{goto dF
}
ke= *_i32(a,uint32(c)+68)
kf= *_i32(a,uint32(q)+uint32(_consts[195]))
if kf<ke{goto dG
}
kg= *_i32(a,uint32(c)+84)
kh= *_i32(a,uint32(q)+uint32(_consts[196]))
if kh<kg{goto dH
}
eQ= *_i32(a,uint32(q)+uint32(_consts[197]))
ki= *_i32(a,uint32(c)+80)
if eQ<ki{goto dI
}
eR= *_i32(a,uint32(c)+72)
kj= *_i32(a,uint32(q)+uint32(_consts[198]))
if kj<eR{goto dJ
}
o2= *_f64(a,uint32(eO)+uint32(_consts[199]))
pV= *_i64(a,uint32(q)+uint32(_consts[200]))
if base.F64_gt(o2,base.F64_convert_i64_s(pV))!=0{goto dK
}
hJ= *_i64(a,uint32(c)+96)
pW= *_i64(a,uint32(q)+uint32(_consts[201]))
if pW<hJ{goto dL
}
kk= *_i32(a,uint32(c)+76)
if eQ*120<kk{goto dM
}
eS= *_i32(a,uint32(c)+4)
if 9437184<eS{goto dN
}
kl= *_i32(a,uint32(c)+8)
if 4096<kl{goto dO
}
km= *_i32(a,uint32(c)+12)
if km<8{goto dP
}
kn= *_i32(a,uint32(c)+16)
if kn<8{goto dQ
}
ko= *_i32(a,uint32(c)+24)
if ko<16{goto dR
}
kp= *_i32(a,uint32(c)+28)
if kp<16{goto dS
}
kq= *_i32(a,uint32(c)+20)
if kq==0{goto dT
}
o3= *_f64(a,uint32(c)+48)
o4=Fn29244(m,q+25383696,j9,jV,hJ)
a=m.M
if base.F64_lt(o3,o4)!=0{goto dU
}
if int32(1)<<(uint(H)%32)&268422348==0{goto dV
}
if eS*eR<588251137{goto dW
}
eT=17
dX:j=eT
goto a
dE:j=0
goto a
dF:j=1
goto a
dG:j=2
goto a
dH:j=5
goto a
dI:j=6
goto a
dJ:j=13
goto a
dK:j=14
goto a
dL:j=15
goto a
dM:j=7
goto a
dN:j=8
goto a
dO:j=9
goto a
dP:j=10
goto a
dQ:j=11
goto a
dR:j=3
goto a
dS:j=4
goto a
dT:j=12
goto a
dU:j=16
goto a
dV:j=21
goto a
dW:eT=21
goto dX
dD:return
cW:kz= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+68)=kz+1
goto cX
cY:kA= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=kA+1
goto cZ
l:if eU==0{goto b
}
aV=b+aa*24
ff= *_i32(a,uint32(b)+72)
*_i32(a,uint32(aV)+120)=ff
la= *_i32(a,uint32(aV)+116)
fg=1
*_i32(a,uint32(aV)+116)=la+fg
hk=float64(-1)
lb=int32(*_u8(a,uint32(b)+1))
if lb==fg{B=hk
goto ac
}
hl= *_f64(a,uint32(b)+48)
if base.F64_lt(hl,float64(0))!=0{B=hk
goto ac
}
lc= *_i32(a,uint32(b)+12)
pe= *_f64(a,uint32(b)+32)
B=base.F64_add(base.F64_mul(base.F64_convert_i32_s(lc*ff),pe),hl)
ac: *_f64(a,uint32(aV)+128)=B
fh=base.F64_ge(B,float64(0))
if fh==0{goto ad
}
pf= *_f64(a,uint32(b)+40)
if base.F64_gt(pf,B)==0{goto ad
}
ld=4
*_u8(a,uint32(b))=uint8(ld)
goto b
c0:kC= *_i32(a,uint32(l0)+uint32(_consts[202]))
I= *_i32(a,uint32(b+kC<<2+76))
if I<0{goto dY
}
kE=int32(*_u8(a,uint32(b+I*24)+124))
if kE!=0{aa=I
goto l
}
eW=b+112
eX=eW+I*24
aL=0
aM=b+76
dZ:if aL!=8{goto d0
}
aa=I
goto l
dY:kD=3
*_u8(a,uint32(b))=uint8(kD)
goto b
d0:if int32(base.Ui32(int32(255))>>(uint(aL)%32))&1!=0{goto d1
}
d2:aL=aL+1
aM=aM+4
goto dZ
d1:eY= *_i32(a,uint32(aM))
if eY!= -1{goto d3
}
d4: *_i32(a,uint32(aM))=I
kG= *_i32(a,uint32(eX))
*_i32(a,uint32(eX))=kG+1
goto d2
d3:eZ=eW+eY*24
kF= *_i32(a,uint32(eZ))
*_i32(a,uint32(eZ))=kF-1
goto d4
Y:k9=2
*_u8(a,uint32(b))=uint8(k9)
goto b
d5:p=base.F64_div(base.F64_convert_i32_s(e0),float64(90000))
goto X
c1:if kI==0{goto d5
}
aN=0
X=b+112
r=float64(1e+16)
d6:if aN==10{goto d7
}
kJ= *_i32(a,uint32(X))
if kJ==0{goto d8
}
g5=r
d9:aN=aN+1
X=X+24
r=g5
goto d6
ea:if base.F64_lt(r,float64(1e+16))!=0{goto eb
}
g6=float64(-1)
ec:if 9<uint32(aN){goto ed
}
g7=o5
ee:g8=g7
goto c2
d7:if base.F64_lt(r,float64(1e+16))!=0{goto ef
}
g2=float64(-1)
eg:p=g2
goto X
ef:g2=r
goto eg
d8:kK= *_i32(a,uint32(X+4))
if kK==0{goto ea
}
cD= *_f64(a,uint32(X+16))
if base.F64_gt(r,cD)!=0{goto eh
}
g3=r
ei:if base.F64_ge(cD,float64(0))!=0{goto ej
}
g4=r
ek:g5=g4
goto d9
eh:g3=cD
goto ei
ej:g4=g3
goto ek
eb:g6=r
goto ec
ed:g7=g6
goto ee
c3:hb=g9
goto c4
c5:N=hc
goto c6
Z: *_i32(a,uint32(b)+1920)=0
e1=b+368
kP= *_i32(a,uint32(b)+356)
kQ= *_i32(a,uint32(b)+352)
aO=kQ
Y=kP
el:bW=e1+aO*24
he= *_f64(a,uint32(bW)+16)
if base.F64_le(he,ak)==0{goto em
}
cE= *_f64(a,uint32(b)+360)
if Y<=0{hf=cE
goto ae
}
if base.F64_gt(base.F64_add(base.F64_sub(he,N),cE),float64(1))!=0{goto af
}
e2=1
e3=Y-e2
*_i32(a,uint32(b)+356)=e3
e4=base.I32_rem_s(aO+e2,int32(64))
*_i32(a,uint32(b)+352)=e4
o9= *_f64(a,uint32(bW)+8)
pa= *_f64(a,uint32(bW))
*_f64(a,uint32(b)+360)=base.F64_sub(cE,base.F64_sub(o9,pa))
aO=e4
Y=e3
goto el
en:pX= *_i64(a,uint32(b)+24)
e5=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if e5&253!=0{goto eo
}
e7=bV
ep: *_f64(a,uint32(b)+40)=base.F64_add(p,base.F64_div(base.F64_convert_i32_s(e7),base.F64_convert_i64_s(pX)))
Z=bS
u=0
eq:if u==10{goto Y
}
kX= *_i32(a,uint32(Z-12))
if kX==0{goto er
}
es:Z=Z+24
u=u+1
goto eq
af:kU=6
*_u8(a,uint32(b))=uint8(kU)
goto b
et: *_i32(a,uint32(b)+356)=Y+1
hg=base.F64_add(base.F64_sub(ak,N),hf)
*_f64(a,uint32(b)+360)=hg
kR=base.I32_rem_s(aO+Y,int32(64))
bX=e1+kR*24
*_f64(a,uint32(bX)+16)=p
*_f64(a,uint32(bX)+8)=ak
*_f64(a,uint32(bX))=N
if base.F64_gt(hg,float64(1))!=0{goto af
}
aP=0
eu:if aP==240{goto en
}
J=W+aP
kS= *_i32(a,uint32(J)+uint32(_consts[203]))
if kS<=0{goto p
}
hh= *_f64(a,uint32(J)+uint32(_consts[204]))
if base.F64_ge(hh,float64(0))==0{goto p
}
if base.F64_le(hh,p)==0{goto p
}
*_i32(a,uint32(J)+uint32(_consts[203]))=0
kT= *_i32(a,uint32(J)+uint32(_consts[205]))
if kT!=0{goto p
}
*_i64(a,uint32(J)+uint32(_consts[204]))= -4616189618054758400
*_i32(a,uint32(J)+uint32(_consts[206]))= -1
p:aP=aP+24
goto eu
ae:goto et
em:o8= *_f64(a,uint32(b)+360)
hf=o8
goto ae
eo:e6= *_i32(a,uint32(l0)+uint32(_consts[95]))
kV= *_i32(a,uint32(e6)+12)
kW= *_i32(a,uint32(e6)+8)
e7=kV*kW
goto ep
ev: *_u8(a,uint32(Z))=uint8(e5)
kZ= *_i32(a,uint32(l0)+uint32(_consts[103]))
e8=b+112
e9=e8+u*24
aQ=0
aR=b+76
ew:if aQ!=8{goto ex
}
pb= *_f64(a,uint32(b)+48)
if base.F64_lt(pb,float64(0))==0{aa=u
goto l
}
fc=0
aS=fc
aT=fc
ey:if aS!=240{goto ez
}
k4= *_i32(a,uint32(b)+16)
if aT<k4-1{aa=u
goto l
}
pc= *_f64(a,uint32(b)+40)
*_f64(a,uint32(b)+48)=pc
aU=0
eA:if aU==240{aa=u
goto l
}
bY=aU+W
k5= *_i32(a,uint32(bY)+uint32(_consts[203]))
if k5!=0{goto eB
}
eC:aU=aU+24
goto eA
er:kY= *_i32(a,uint32(Z-8))
if kY==0{goto ev
}
goto es
ex:if int32(uint32(kZ)>>(uint(aQ)%32))&1!=0{goto eD
}
eE:aQ=aQ+1
aR=aR+4
goto ew
eD:fa= *_i32(a,uint32(aR))
if fa!= -1{goto eF
}
eG: *_i32(a,uint32(aR))=u
k1= *_i32(a,uint32(e9))
*_i32(a,uint32(e9))=k1+1
goto eE
eF:fb=e8+fa*24
k0= *_i32(a,uint32(fb))
*_i32(a,uint32(fb))=k0-1
goto eG
ez:fd=aS+W
k2= *_i32(a,uint32(fd)+uint32(_consts[205]))
if k2<=0{goto eH
}
eI:fe=aT+1
eJ:aS=aS+24
aT=fe
goto ey
eH:k3= *_i32(a,uint32(fd)+uint32(_consts[203]))
if k3<=0{fe=aT
goto eJ
}
goto eI
eB:k6= *_i32(a,uint32(bY)+uint32(_consts[206]))
hi=float64(-1)
k7=int32(*_u8(a,uint32(b)+1))
if k7==1{cF=hi
goto ag
}
hj= *_f64(a,uint32(b)+48)
if base.F64_lt(hj,float64(0))!=0{cF=hi
goto ag
}
k8= *_i32(a,uint32(b)+12)
pd= *_f64(a,uint32(b)+32)
cF=base.F64_add(base.F64_mul(base.F64_convert_i32_s(k8*k6),pd),hj)
ag: *_f64(a,uint32(bY)+uint32(_consts[204]))=cF
goto eC
ad:le= *_i32(a,uint32(b)+1948)
*_i32(a,uint32(b)+1948)=bV
hm= *_f64(a,uint32(b)+1936)
*_f64(a,uint32(b)+1936)=B
if fh==0{goto b
}
if base.F64_ge(hm,float64(0))==0{goto b
}
hn= *_f64(a,uint32(b)+1952)
ho=base.F64_div(base.F64_convert_i32_s(le),base.F64_sub(B,hm))
if base.F64_lt(ho,hn)!=0{goto eK
}
hp=ho
eL: *_f64(a,uint32(b)+1952)=hp
goto b
eK:hp=hn
goto eL
bd:bZ=0
goto N
be:bZ=1
goto N
bf:d= *_i32(a,uint32(l0))
fk=1
fl= *_i32(a,uint32(l0)+uint32(_consts[88]))
if uint32(fk)<uint32(fl){ab=fk
goto q
}
b0=0
if fl!=0{ab=b0
goto q
}
ll=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if ll!=0{ab=b0
goto q
}
lm= *_i32(a,uint32(l0))
ln= *_i32(a,uint32(lm)+uint32(_consts[139]))
if ln==0{ab=b0
goto q
}
lo=int32(*_u8(a,uint32(l0)+uint32(_consts[97])))
ab=base.B2i32(lo!=1)
q:if ab==0{goto c
}
lp= *_i32(a,uint32(l0)+uint32(_consts[207]))
if lp!=0{goto eM
}
eN:fm=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
lr= *_i32(a,uint32(d)+uint32(_consts[208]))
if lr<=fm{goto eO
}
eP:lt=int32(*_u8(a,uint32(fm+d)+256))
switch lt-3{case 0,3:goto eQ
default:}
fn= *_i32(a,uint32(l0)+uint32(_consts[209]))
aW=fn-240
*_i32(a,uint32(l0)+uint32(_consts[209]))=aW
lu= *_i32(a,uint32(d)+uint32(_consts[87]))
b1= *_i32(a,uint32(lu)+4)
lv= *_i32(a,uint32(d)+uint32(_consts[139]))
if lv!=0{goto eR
}
if uint32(b1)<=uint32(aW){goto c
}
*_i32(a,uint32(l0)+uint32(_consts[209]))=fn
c:pY= *_i64(a,uint32(d)+uint32(_consts[210]))
aX= *_i32(a,uint32(l0)+uint32(_consts[211]))
fq= *_i32(a,uint32(l0)+uint32(_consts[104]))
hK=pY+base.I64_extend_i32_s(aX-fq)
*_i64(a,uint32(d)+uint32(_consts[210]))=hK
pZ= *_i64(a,uint32(d)+uint32(_consts[212]))
hL=pZ-base.I64_extend_i32_s(aX)
hM=0
if hM<hL{goto eS
}
hN=hM
eT: *_i64(a,uint32(d)+uint32(_consts[212]))=hN
lC= *_i32(a,uint32(l0)+uint32(_consts[213]))
if lC!=0{goto eU
}
eV:lD= *_i32(a,uint32(d)+uint32(_consts[214]))
*_i32(a,uint32(d)+uint32(_consts[214]))=lD+fq
fr= *_i32(a,uint32(d)+uint32(_consts[215]))
b2=aX+fr
if base.B2i32(fr<0)^base.B2i32(b2<aX)!=0{goto eW
}
fs=b2
eX: *_i32(a,uint32(d)+uint32(_consts[215]))=fs
hO= *_i64(a,uint32(d)+uint32(_consts[161]))
if hO!=0{goto eY
}
fw=0
eZ: *_i32(a,uint32(d)+uint32(_consts[216]))=fw
lE= *_i32(a,uint32(l0)+uint32(_consts[143]))
if lE!=0{goto ah
}
fx=7
lF= *_i32(a,uint32(l0))
lG=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
aY= *_i32(a,uint32(lF+lG<<2)+1008)
if aY<=fx{goto e0
}
fy=aY
e1:b4=aY<<2+d+45148
b5=fy-aY
e2:if b5==0{goto ah
}
lH= *_i32(a,uint32(l0)+uint32(_consts[105]))
*_i32(a,uint32(b4))=lH
b4=b4+4
b5=b5-1
goto e2
eM:lq=int32(*_u8(a,uint32(l0)+uint32(_consts[217])))
if lq==1{goto c
}
goto eN
eO:ls= *_i32(a,uint32(l0)+uint32(_consts[218]))
if ls!=0{goto c
}
goto eP
eQ:lz= *_i32(a,uint32(d)+uint32(_consts[139]))
if lz==0{goto c
}
lA= *_i32(a,uint32(d)+uint32(_consts[87]))
lB= *_i32(a,uint32(lA))
*_i32(a,uint32(l0)+uint32(_consts[209]))=lB
goto c
eR:if uint32(b1)<=uint32(aW){goto c
}
fo=b1-aW-240
if fo!=0{goto e3
}
e4:fp= *_i32(a,uint32(d)+uint32(_consts[87]))
ly= *_i32(a,uint32(fp)+4)
*_i32(a,uint32(fp)+4)=ly-240
goto c
e3:lw= *_i32(a,uint32(d)+uint32(_consts[219]))
lx= *_i32(a,uint32(d)+uint32(_consts[220]))
base.MemoryCopy(m,lw,lx,fo)
goto e4
eS:hN=hL
goto eT
eU:p0=int64(*_i32(a,uint32(l0)+uint32(_consts[221])))
*_i32(a,uint32(l0)+uint32(_consts[221]))=0
p1= *_i64(a,uint32(d)+uint32(_consts[222]))
*_i64(a,uint32(d)+uint32(_consts[222]))=p1-p0
goto eV
eW:fs=b2>>31^ -2147483648
goto eX
eY:ft= -100
p2=base.I64_div_s(hK*100,hO)
fu=base.I32_wrap_i64(p2)
if fu<=ft{goto e5
}
b3=fu
e6:if 100<=b3{goto e7
}
fv=b3
e8:fw=fv
goto eZ
e5:b3=ft
goto e6
e7:fv=100
goto e8
ah:fz=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if fz==0{goto e9
}
lI= *_i32(a,uint32(d)+uint32(_consts[223]))
*_i32(a,uint32(d)+uint32(_consts[224]))=lI
p4= *_i64(a,uint32(d)+uint32(_consts[225]))
p5=int64(*_i32(a,uint32(l0)+uint32(_consts[211])))
cL=p4-p5
fa:hP=0
if hP<cL{goto fb
}
hQ=hP
fc: *_i64(a,uint32(d)+uint32(_consts[225]))=hQ
aZ= *_i32(a,uint32(l0)+uint32(_consts[108]))
if aZ==3{goto i
}
lJ= *_i32(a,uint32(l0)+uint32(_consts[143]))
if lJ!=0{goto i
}
v= *_i32(a,uint32(d)+uint32(_consts[159]))
if v<=0{goto i
}
lK=base.B2i32(aZ==2)
if aZ==2{goto fd
}
b6=48
fe:if aZ==2{goto ff
}
b7= -48
fg:lL= *_i32(a,uint32(l0)+uint32(_consts[226]))
lM= *_i32(a,uint32(l0)+uint32(_consts[227]))
fA=lL-lM
fB= *_i32(a,uint32(l0)+uint32(_consts[228]))
if 99<fB{goto ai
}
fC= *_i32(a,uint32(d)+uint32(_consts[160]))
if v<=fC{goto ai
}
lN=base.I32_div_u_s((v-fC)*100,v)
if lN<fB{goto aj
}
lO= *_i32(a,uint32(d)+uint32(_consts[216]))
if lO<=0{goto aj
}
lP= *_i32(a,uint32(d)+uint32(_consts[229]))
*_i32(a,uint32(d)+uint32(_consts[229]))=lP+1
aj:lQ= *_i32(a,uint32(d)+uint32(_consts[230]))
*_i32(a,uint32(d)+uint32(_consts[230]))=lQ-1
r:b9= *_i32(a,uint32(d)+uint32(_consts[229]))
if b9<b6{goto fh
}
fI=b6
fi:if b9<b7{goto fj
}
fJ=fI
fk: *_i32(a,uint32(d)+uint32(_consts[229]))=fJ
ca= *_i32(a,uint32(d)+uint32(_consts[230]))
if ca<fA{goto fl
}
fK=fA
fm:fL=0
if fL<=ca{goto fn
}
fM=fL
fo: *_i32(a,uint32(d)+uint32(_consts[230]))=fM
if fz&253==0{goto i
}
lZ= *_i32(a,uint32(l0))
l2=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
l3=int32(*_u8(a,uint32(lZ+l2)+256))
if l3&-2==2{goto i
}
l4= *_i32(a,uint32(l0)+uint32(_consts[211]))
fN=base.I32_div_s(l4,int32(2))
fO= *_i32(a,uint32(l0)+uint32(_consts[104]))
if fN<=fO{goto i
}
p6= *_i64(a,uint32(d)+uint32(_consts[222]))
hR=p6+base.I64_extend_i32_u(fN-fO)
p7=int64(*_i32(a,uint32(l0)+uint32(_consts[122])))
hS=p7<<2
if hR<hS{goto fp
}
hT=hS
fq: *_i64(a,uint32(d)+uint32(_consts[222]))=hT
i:K= *_i32(a,uint32(l0))
a0=K+256
ac=K+12524
cb=l0+484888
ad=0
cc=l0+476428
cd=l0+475724
fr:l5= *_i32(a,uint32(l0)+uint32(_consts[231]))
if ad<=l5{goto fs
}
mq= *_i32(a,uint32(l0)+uint32(_consts[120]))
if mq==0{goto ak
}
mr=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
ms= *_i32(a,uint32(ac+mr<<2))
if ms<=0{goto ak
}
pg= *_f64(a,uint32(l0)+uint32(_consts[232]))
*_f64(a,uint32(l0)+uint32(_consts[233]))=pg
ak:goto bg
e0:fy=fx
goto e1
e9:p3= *_i64(a,uint32(d)+uint32(_consts[225]))
cL=p3
goto fa
fb:hQ=cL
goto fc
fd:b6=20
goto fe
ff:b7= -20
goto fg
ai:fD= *_i32(a,uint32(l0)+uint32(_consts[234]))
if 99<fD{goto al
}
fE= *_i32(a,uint32(d)+uint32(_consts[160]))
if fE<=v{goto al
}
b8=100
fF=base.I32_div_u_s((fE-v)*b8,v)
if uint32(b8)<=uint32(fF){goto ft
}
fG=fF
fu:if fG<fD{goto am
}
lR= *_i32(a,uint32(d)+uint32(_consts[216]))
if 0<=lR{goto am
}
lS= *_i32(a,uint32(d)+uint32(_consts[230]))
*_i32(a,uint32(d)+uint32(_consts[230]))=lS+1
am:lT= *_i32(a,uint32(d)+uint32(_consts[229]))
*_i32(a,uint32(d)+uint32(_consts[229]))=lT-1
goto r
al:fH= *_i32(a,uint32(l0)+uint32(_consts[104]))
lU= *_i32(a,uint32(l0)+uint32(_consts[211]))
if fH<=lU<<1{goto an
}
lV= *_i32(a,uint32(l0)+uint32(_consts[122]))
if fH<=lV<<1{goto an
}
lW= *_i32(a,uint32(d)+uint32(_consts[230]))
*_i32(a,uint32(d)+uint32(_consts[230]))=lW+1
goto r
ft:fG=b8
goto fu
an:lX= *_i32(a,uint32(d)+uint32(_consts[160]))
if v<=lX{goto r
}
lY= *_i32(a,uint32(d)+uint32(_consts[230]))
*_i32(a,uint32(d)+uint32(_consts[230]))=lY-1
goto r
fh:fI=b9
goto fi
fj:fJ=b7
goto fk
fl:fK=ca
goto fm
fn:fM=fK
goto fo
fp:hT=hR
goto fq
fs:a1=ad<<2
l6= *_i32(a,uint32(l0+580724+a1))
if l6==0{goto B
}
fP=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
l7= *_i32(a,uint32(ac+fP<<2))
if l7<=0{goto B
}
l8=int32(*_u8(a,uint32(fP+a0)))
fQ=l8*1216
ce=K+70412+fQ
cf=fQ+cc
cg=0
fv:if cg==19{goto B
}
a2=ce
ch=cf
a3=15
ci=1024
fw:if 0<=a3{goto fx
}
fU= -64
ce=ce-fU
cf=cf-fU
cg=cg+1
goto fv
B:mb= *_i32(a,uint32(a1+(l0+580764)))
if mb==0{goto C
}
fV=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
mc= *_i32(a,uint32(ac+fV<<2))
if mc<=0{goto C
}
md=int32(*_u8(a,uint32(fV+a0)))
fW=md*88
ae=0
fy:if ae==88{goto C
}
fX=fW+(K+69708)+ae
me= *_i32(a,uint32(fX))
mf= *_i32(a,uint32(ae+(cd+fW)))
*_i32(a,uint32(fX))=(me+mf)>>1
ae=ae+4
goto fy
fx:l9= *_i32(a,uint32(a2))
ma= *_i32(a,uint32(ch))
fR=(l9+ma)>>1
if a3!=0{goto fz
}
fS=ci
fA: *_i32(a,uint32(a2))=fS
fT=4
a2=a2-fT
ch=ch-fT
a3=a3-1
ci=ci-fR
goto fw
fz:fS=fR
goto fA
C:mg= *_i32(a,uint32(a1+(l0+580804)))
if mg==0{goto ao
}
fY=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
mh= *_i32(a,uint32(ac+fY<<2))
if mh<=0{goto ao
}
mi=int32(*_u8(a,uint32(fY+a0)))
fZ=mi<<2
f0=K+70324+fZ
mj= *_i32(a,uint32(f0))
mk= *_i32(a,uint32(l0+ad*10500+fZ)+uint32(_consts[235]))
*_i32(a,uint32(f0))=(mj+mk)>>1
ao:ml= *_i32(a,uint32(a1+(l0+580844)))
if ml==0{goto D
}
f1=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
mm= *_i32(a,uint32(ac+f1<<2))
if mm<=0{goto D
}
mn=int32(*_u8(a,uint32(f1+a0)))
f2=mn*192
cj=K+78872+f2
ck=f2+cb
cl=0
fB:if cl==16{goto D
}
a4=cj
cm=ck
a5=2
cn=1536
fC:if 0<=a5{goto fD
}
f6=12
cj=cj+f6
ck=ck+f6
cl=cl+1
goto fB
D:co=10500
cb=cb+co
ad=ad+1
cc=cc+co
cd=cd+co
goto fr
fD:mo= *_i32(a,uint32(a4))
mp= *_i32(a,uint32(cm))
f3=(mo+mp)>>1
if a5!=0{goto fE
}
f4=cn
fF: *_i32(a,uint32(a4))=f4
f5=4
a4=a4-f5
cm=cm-f5
a5=a5-1
cn=cn-f3
goto fC
fE:f4=f3
goto fF
bh:mu=int32(*_u8(a,uint32(f8)+uint32(_consts[236])))
cp=mu
goto bi
P:mz= *_i32(a,uint32(l0)+uint32(_consts[133]))
if mz==0{goto fG
}
gb=1
mA=int32(*_u8(a,uint32(l0)+uint32(_consts[140])))
if mA==gb{goto fH
}
gc=gb
fI:gd=gc
fJ:if gd!=0{goto E
}
if f9==0{goto fK
}
mC= *_i32(a,uint32(l0)+uint32(_consts[103]))
af=0
fL:if af==8{goto E
}
if int32(uint32(mC)>>(uint(af)%32))&1!=0{ge=af
goto ap
}
af=af+1
goto fL
bk:mx= *_i32(a,uint32(l0)+uint32(_consts[120]))
if mx!=0{goto fM
}
ga=243988
fN:my= *_i32(a,uint32(l0+ga))
*_i32(a,uint32(cq+cp<<2))=my
goto P
fM:ga=243976
goto fN
E:mD= *_i32(a,uint32(l0)+uint32(_consts[120]))
if mD!=0{goto fO
}
cu=h
fP:mZ= *_i32(a,uint32(cu)+uint32(_consts[101]))
if mZ!=0{goto fQ
}
m1=int32(*_u8(a,uint32(l0)+uint32(_consts[237])))
if m1!=1{goto e
}
m2=int32(*_u8(a,uint32(l0)+uint32(_consts[238])))
if m2!=0{goto e
}
m3=int32(*_u8(a,uint32(l0)+uint32(_consts[239])))
if m3!=0{goto e
}
m4=int32(*_u8(a,uint32(l0)+uint32(_consts[240])))
if m4!=0{goto e
}
m5=int32(*_u8(a,uint32(l0)+uint32(_consts[241])))
if m5!=0{goto e
}
m6=int32(*_u8(a,uint32(l0)+uint32(_consts[242])))
gk=m6^1
fR:if gk==0{goto e
}
fS:gl= *_i32(a,uint32(l0)+uint32(_consts[243]))
if gl<=0{goto e
}
*_i32(a,uint32(l0)+uint32(_consts[243]))=gl-1
e:m7=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
gm=m7+1
if gm&255!=250{goto fT
}
gn=0
fU: *_u8(a,uint32(l0)+uint32(_consts[84]))=uint8(gn)
m8=int32(*_u8(a,uint32(l0)+uint32(_consts[244])))
if m8==0{goto fV
}
ag= *_i32(a,uint32(l0))
na= *_i32(a,uint32(l0)+uint32(_consts[133]))
if na!=0{cv=ag
goto aq
}
nb= *_i32(a,uint32(l0)+uint32(_consts[245]))
*_i32(a,uint32(ag)+212)=nb
nc= *_i32(a,uint32(l0)+uint32(_consts[246]))
*_i32(a,uint32(ag)+216)=nc
p8= *_i64(a,uint32(l0)+uint32(_consts[247]))
*_i64(a,uint32(ag)+220)=p8
cv=ag
aq:base.MemoryCopy(m,cv+69512,l0+590404,int32(76))
goto n
fG:gd=0
goto fJ
fH:mB=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
gc=base.B2i32(mB==0)
goto fI
ap: *_i32(a,uint32(cq+cp<<2))=ge
goto E
fK:ge=0
goto ap
fO:mE= *_i32(a,uint32(l0)+uint32(_consts[218]))
if mE==0{goto ar
}
mF= *_i32(a,uint32(h)+uint32(_consts[248]))
if 2<=mF{goto fW
}
gj= *_i32(a,uint32(h)+uint32(_consts[249]))
if 2<=gj{goto fX
}
as:mR= *_i32(a,uint32(l0)+uint32(_consts[115]))
mS= *_i32(a,uint32(l0)+uint32(_consts[98]))
if mR!=mS-1{goto ar
}
mT= *_i32(a,uint32(l0)+uint32(_consts[174]))
a7=1
*_i32(a,uint32(l0)+uint32(_consts[174]))=mT+a7
mU= *_i32(a,uint32(l0)+uint32(_consts[218]))
*_i32(a,uint32(l0)+uint32(_consts[218]))=mU-a7
mV= *_i32(a,uint32(l0)+uint32(_consts[250]))
*_i32(a,uint32(l0)+uint32(_consts[250]))=mV-a7
mW= *_i32(a,uint32(l0)+uint32(_consts[173]))
*_i32(a,uint32(l0)+uint32(_consts[173]))=mW+a7
ar:mX= *_i32(a,uint32(l0)+uint32(_consts[120]))
if mX!=0{goto fS
}
mY= *_i32(a,uint32(l0))
cu=mY
goto fP
fW:gf= *_i32(a,uint32(h)+uint32(_consts[249]))
if 2<=gf{goto fY
}
gg=1
fZ:if gg!=0{goto F
}
gh= *_i32(a,uint32(h)+uint32(_consts[251]))
if gh<=0{goto F
}
gi= *_i32(a,uint32(h)+uint32(_consts[248]))
if gi<=0{goto F
}
cs=1
*_i32(a,uint32(h)+uint32(_consts[248]))=gi-cs
*_i32(a,uint32(h)+uint32(_consts[251]))=gh-cs
mK= *_i32(a,uint32(h)+uint32(_consts[252]))
mL= *_i32(a,uint32(h)+uint32(_consts[253]))
mM=base.I32_rem_s(mK+cs,mL)
*_i32(a,uint32(h)+uint32(_consts[252]))=mM
F:goto as
fY:cr=1
*_i32(a,uint32(h)+uint32(_consts[249]))=gf-cr
mG= *_i32(a,uint32(h)+uint32(_consts[248]))
*_i32(a,uint32(h)+uint32(_consts[248]))=mG+cr
mH= *_i32(a,uint32(h)+uint32(_consts[254]))
mI= *_i32(a,uint32(h)+uint32(_consts[253]))
mJ=base.I32_rem_s(mH+cr,mI)
*_i32(a,uint32(h)+uint32(_consts[254]))=mJ
gg=0
goto fZ
fX:ct=1
*_i32(a,uint32(h)+uint32(_consts[249]))=gj-ct
mN= *_i32(a,uint32(h)+uint32(_consts[248]))
*_i32(a,uint32(h)+uint32(_consts[248]))=mN+ct
mO= *_i32(a,uint32(h)+uint32(_consts[254]))
mP= *_i32(a,uint32(h)+uint32(_consts[253]))
mQ=base.I32_rem_s(mO+ct,mP)
*_i32(a,uint32(h)+uint32(_consts[254]))=mQ
goto as
fQ:m0= *_i32(a,uint32(cu)+uint32(_consts[255]))
gk=m0
goto fR
fT:gn=gm
goto fU
fV:m9= *_i32(a,uint32(l0))
cv=m9
goto aq
z:nr= *_i32(a,uint32(i)+uint32(_consts[126]))
if nr!=0{goto f0
}
f1:nU= *_i32(a,uint32(i)+uint32(_consts[132]))
if nU==0{goto d
}
nV= *_i32(a,uint32(l1)+8)
if nV==0{goto d
}
nW= *_i32(a,uint32(l0)+uint32(_consts[133]))
if nW==0{goto f2
}
f3:n0=m.G0
n=n0-336
m.G0=n
n1= *_i32(a,uint32(l0)+uint32(_consts[134]))
n2= *_i32(a,uint32(l0)+uint32(_consts[135]))
gI= *_i32(a,uint32(l0)+uint32(_consts[136]))
gJ= *_i32(a,uint32(l0)+uint32(_consts[137]))
Fn28594(m,n1,n2+1228,n+8,gI,gJ)
a=m.M
ai= -32
bf=64
f4:if ai!=0{goto f5
}
if uint32(gI)<=uint32(gJ){goto G
}
n4= *_i32(a,uint32(l0)+uint32(_consts[134]))
n5= *_i32(a,uint32(n4)+140)
if n5&8==0{goto G
}
aj= -32
bg=88
f6:if aj==0{goto G
}
gO=168
gP=n+gO
n6= *_i32(a,uint32(n+bg- -64))
*_i32(a,uint32(gP+bg))=n6
gQ=gP+aj
gR=8
gS=n+gR+aj
pj= *_f64(a,uint32(gS+112))
*_f64(a,uint32(gQ+gO))=pj
qc= *_i64(a,uint32(gS+144))
*_i64(a,uint32(gQ+136))=qc
aj=aj+gR
bg=bg+4
goto f6
f7:L= *_i32(a,uint32(l0))
nl=1
*_u8(a,uint32(L)+uint32(_consts[256]))=uint8(nl)
nm= *_i32(a,uint32(L)+uint32(_consts[126]))
if nm!=0{goto f8
}
gt=243760
f9:gu= *_i32(a,uint32(l0+gt))
if gu==0{goto at
}
gv=0
*_u8(a,uint32(L)+uint32(_consts[256]))=uint8(gv)
ba=gv
ga:if ba==28{goto at
}
gw=ba+L
nn= *_i32(a,uint32(gw)+uint32(_consts[257]))
if nn==0{goto au
}
no= *_i32(a,uint32(gw)+uint32(_consts[258]))
np= *_i32(a,uint32(L+80348+no<<2))
if np!=gu-1{goto au
}
nq=1
*_u8(a,uint32(L)+uint32(_consts[256]))=uint8(nq)
au:ba=ba+4
goto ga
bR:gp=590000
goto bS
A:goto f7
bT:a8=0
cw=w+80348
gb:if a8==8{goto A
}
*_i32(a,uint32(cw))=gq
nh= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_u8(a,uint32(a8+(w+80380)))=uint8(nh)
a8=a8+1
cw=cw+4
goto gb
bV: *_i32(a,uint32(gs+(w+80348)))=gq
nk= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_u8(a,uint32(gr+(w+80380)))=uint8(nk)
goto bW
at:goto z
f8:gt=590000
goto f9
f0:ns= *_i32(a,uint32(l0)+uint32(_consts[129]))
nt= *_i32(a,uint32(l0)+uint32(_consts[128]))
nu= *_i32(a,uint32(l0)+uint32(_consts[115]))
gx=13568
nv= *_i32(a,uint32(l0)+uint32(_consts[127]))
o=ns+nt*nu*gx+nv*gx
gy=712
base.MemoryCopy(m,o,l0+383424,gy)
nw= *_i32(a,uint32(l0))
base.MemoryCopy(m,o+gy,nw+36544,int32(12760))
p9=int64(*_i32(a,uint32(l0)+uint32(_consts[259])))
*_i64(a,uint32(o)+uint32(_consts[260]))=p9
nx=int32(*_u8(a,uint32(l0)+uint32(_consts[84])))
*_u8(a,uint32(o)+uint32(_consts[261]))=uint8(nx)
ny= *_i32(a,uint32(l0)+uint32(_consts[262]))
*_i32(a,uint32(o)+uint32(_consts[263]))=ny
gz= *_i32(a,uint32(l0)+uint32(_consts[115]))
if gz==0{goto gc
}
gd:nz=int32(*_u8(a,uint32(l0)+uint32(_consts[264])))
if nz!=3{goto H
}
nA= *_i32(a,uint32(l0)+uint32(_consts[98]))
if nA<2{goto H
}
nB= *_i32(a,uint32(l0)+uint32(_consts[127]))
if nB!=0{goto H
}
nC= *_i32(a,uint32(o)+uint32(_consts[265]))
ah= *_i32(a,uint32(l0)+uint32(_consts[266]))
nD= *_i32(a,uint32(ah)+40)
*_i32(a,uint32(o)+uint32(_consts[265]))=nD
*_i32(a,uint32(ah)+40)=nC
nE= *_i32(a,uint32(ah)+12)
*_i32(a,uint32(o)+uint32(_consts[267]))=nE
qa= *_i64(a,uint32(ah)+28)
*_i64(a,uint32(o)+uint32(_consts[268]))=qa
nF= *_i32(a,uint32(ah)+112)
*_i32(a,uint32(o)+uint32(_consts[269]))=nF
H:nG=int32(*_u8(a,uint32(l0)+uint32(_consts[90])))
if nG==0{goto ge
}
gE=gz
gf:cy= *_i32(a,uint32(l0)+uint32(_consts[98]))
if gE!=cy-1{goto av
}
nS= *_i32(a,uint32(l0)+uint32(_consts[270]))
*_i32(a,uint32(l0)+uint32(_consts[270]))=nS+1
gF=0
if gF<cy{goto gg
}
gG=gF
gh:cz=gG
cA=l0+590280
gi:if cz==0{goto av
}
nT=0
*_u8(a,uint32(cA))=uint8(nT)
gH=1
cz=cz-gH
cA=cA+gH
goto gi
gc:ph= *_f64(a,uint32(l0)+uint32(_consts[233]))
*_f64(a,uint32(l0)+uint32(_consts[271]))=ph
goto gd
ge:x= *_i32(a,uint32(l0))
nH= *_i32(a,uint32(x)+uint32(_consts[126]))
if nH!=0{goto gj
}
gA=243760
gk:gB= *_i32(a,uint32(l0+gA))
nI=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if nI==0{goto gl
}
nK= *_i32(a,uint32(x)+uint32(_consts[101]))
if nK==0{goto I
}
bc=0
gm:if bc==28{goto I
}
gC= *_i32(a,uint32(bc+(x+80264)))
gD=gC<<2
nL= *_i32(a,uint32(x+80292+gD))
if nL!=0{goto gn
}
gp:bc=bc+4
goto gm
gq:nN=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
bd=0
be=l0+590016
gr:if bd!=8{goto gs
}
nR= *_i32(a,uint32(l0)+uint32(_consts[115]))
gE=nR
goto gf
gj:gA=590000
goto gk
I:goto gq
gl:bb=0
cx=x+80348
gt:if bb==8{goto I
}
*_i32(a,uint32(cx))=gB
nJ= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_u8(a,uint32(bb+(x+80380)))=uint8(nJ)
bb=bb+1
cx=cx+4
goto gt
gn: *_i32(a,uint32(gD+(x+80348)))=gB
nM= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_u8(a,uint32(gC+(x+80380)))=uint8(nM)
goto gp
gs:if nN&-3!=0{goto gu
}
gv:nP= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(be))=nP
nQ= *_i32(a,uint32(l0)+uint32(_consts[127]))
*_i32(a,uint32(be+32))=nQ
gw:bd=bd+1
be=be+4
goto gr
gu:nO= *_i32(a,uint32(l0)+uint32(_consts[103]))
if int32(uint32(nO)>>(uint(bd)%32))&1==0{goto gw
}
goto gv
av:goto f1
gg:gG=cy
goto gh
f2:nX= *_i32(a,uint32(l0)+uint32(_consts[88]))
if nX==1{goto d
}
nY=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
if nY==1{goto d
}
nZ= *_i32(a,uint32(l0)+uint32(_consts[120]))
if nZ==0{goto d
}
goto f3
f5:gK=8
gL=n+gK
n3= *_i32(a,uint32(gL+bf))
*_i32(a,uint32(n+bf+112))=n3
gM=n+168+ai
gN=gL+ai
pi= *_f64(a,uint32(gN+32))
*_f64(a,uint32(gM+88))=pi
qb= *_i64(a,uint32(gN- -64))
*_i64(a,uint32(gM+56))=qb
ai=ai+gK
bf=bf+4
goto f4
G: *_i32(a,uint32(n)+168)=3
n7= *_i32(a,uint32(l0))
n8= *_i32(a,uint32(n7)+244)
Fn26103(m,n8,n+168)
a=m.M
m.G0=n+336
goto d
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
