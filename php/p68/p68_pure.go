//go:build !arm64 && !amd64

package p68
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p67"
"unsafe"
)
func Fn2995(m*base.Module,l0 int32,l1 int32){a:=m.M
var lN,b,cx,c,E,bN,cy,cz,bO,bP,cA,lO,q,cB,bQ,cC int32
var af,i,k,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,bR,cO int32
var cP,bS,l,j,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ,bT,n int32
var lP,h,c0,c1,c2,c3,c4,c5,c6,f,g,c7,c8,c9,bU,da int32
var db,lQ,lR,lS,dc,bV,ak,dd,de,df,dg,dh,di,dj,dk,dl int32
var dm,dn,do,dp,dq,dr,ds,lT,lU,lV,dt,bW,al,lW,lX,lY int32
var lZ,du,dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF int32
var d,bX,bY,bZ,b0,b1,b2,b3,b4,l2,l3,l4,l5,l6,l7,l8 int64
var l9,b5,b6,b7,b8,b9,ca,cb,cc,dG,dH,dI,dJ,dK,dL,dM int64
var dN,dO,dP,ma,dQ,r,s,dR,mb,dS,dT,dU,dV,mc,dW,dX int64
var md,dY,dZ,d0,d1,me,d2,d3,mf,d4,d5,d6,d7,mg,d8,d9 int64
var mh,ea,eb,cd,ce,cf,cg,ch,ci,cj,ck,t,u,ec,ed,ee int64
var ef,eg,eh,ei,ej,cl,cm,cn,co,cp,cq,cr,cs,ek,el,em int64
var en,eo,ep,eq,er,es,et,mi,eu,v,w,ev,mj,ew,ex,ey int64
var ez,mk,eA,eB,ml,eC,eD,eE,eF,mm,eG,eH,mn,eI,eJ,eK int64
var eL,mo,eM,eN,mp,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY int64
var eZ,e0,e1,e2,e3,e4,e5,mq,mr,ms,mt,mu,mv,e6,e7,e8 int64
var e9,fa,fb,fc,fd,mw,fe,H,x,ff,mx,am,fg,my,fh,fi int64
var mz,an,fj,fk,fl,fm,fn,fo,fp,fq,I,y,fr,mA,ao,fs int64
var ft,fu,mB,ap,fv,fw,fx,fy,fz,fA,fB,fC,J,z,fD,mC int64
var aq,fE,fF,fG,mD,ar,fH,fI,fJ,fK,fL,fM,fN,fO,K,A int64
var fP,mE,as,fQ,fR,fS,mF,at,fT,fU,fV,fW,fX,fY,fZ,mG int64
var mH,mI,mJ,f0,f1,F,mK,au,f2,mL,av,f3,f4,aw,f5,f6 int64
var f7,f8,f9,mM,ax,ga,mN,ay,L,gb,gc,az,gd,ge,gf,gg int64
var gh,mO,aA,gi,mP,aB,N,gj,gk,aC,gl,gm,gn,gp,gq,mQ int64
var aD,gr,mR,aE,O,gs,gt,aF,gu,gv,gw,gx,gy,mS,mT,mU int64
var mV,gz,gA,e,gB,mW,aG,gC,ag,gD,gE,ct,gF,gG,gH,gI int64
var gJ,mX,gK,aH,o,gL,gM,gN,gO,gP,gQ,gR,aI,gS,ah,gT int64
var gU,gV,gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5,mY,g6,g7,mZ int64
var m0,B,aJ,g8,aK,g9,ha,aL,hb,hc,hd,he,hf,m1,hg,cu int64
var hh,hi,hj,hk,hl,hm,hn,ho,hp,hq,hr,hs,ht,hu,hv,hw int64
var hx,hy,hz,hA,hB,hC,hD,hE,hF,aM,hG,aN,hH,hI,aO,P int64
var hJ,hK,aP,hL,hM,hN,hO,hP,hQ,aQ,hR,hS,aR,Q,hT,hU int64
var aS,hV,hW,hX,hY,hZ,m2,m3,h0,h1,h2,aT,h3,h4,aU,R int64
var h5,h6,aV,h7,h8,h9,ia,ib,ic,aW,id,ie,aX,S,ig,ih int64
var aY,ii,ij,ik,il,im,m4,m5,in,io,ip,aZ,iq,ir,a0,T int64
var is,it,a1,iu,iv,iw,ix,iy,iz,a2,iA,iB,a3,U,iC,iD int64
var a4,iE,iF,iG,iH,iI,m6,m7,iJ,iK,iL,a5,iM,iN,a6,V int64
var iO,iP,a7,iQ,iR,iS,iT,iU,iV,a8,iW,iX,a9,W,iY,iZ int64
var ba,i0,i1,i2,i3,i4,m8,i5,m9,i6,i7,i8,i9,ja,jb,jc int64
var jd,je,na,nb,nc,bb,jf,ai,jg,jh,cv,ji,jj,jk,jl,jm int64
var nd,ne,nf,jn,bc,p,jo,jp,jq,jr,js,jt,ju,bd,jv,aj int64
var jw,jx,jy,jz,jA,jB,jC,jD,jE,jF,jG,jH,jI,ng,jJ,jK int64
var nh,ni,G,nj,nk,be,jL,bf,jM,jN,bg,jO,jP,jQ,jR,jS int64
var nl,jT,cw,jU,jV,jW,jX,jY,jZ,j0,j1,j2,j3,j4,nm,nn int64
var j5,j6,j7,j8,j9,ka,kb,kc,no,np,kd,ke,kf,bh,kg,nq int64
var bi,kh,ki,nr,bj,X,kj,kk,bk,kl,km,kn,ko,kp,kq,ns int64
var bl,kr,ks,nt,bm,Y,kt,ku,bn,kv,kw,kx,ky,kz,nu,nv int64
var kA,kB,kC,nw,bo,kD,kE,nx,bp,Z,kF,kG,bq,kH,kI,kJ int64
var kK,kL,kM,ny,br,kN,kO,nz,bs,aa,kP,kQ,bt,kR,kS,kT int64
var kU,kV,nA,nB,kW,kX,kY,nC,bu,kZ,k0,nD,bv,ab,k1,k2 int64
var bw,k3,k4,k5,k6,k7,k8,nE,bx,k9,la,nF,by,ac,lb,lc int64
var bz,ld,le,lf,lg,lh,nG,nH,li,lj,lk,nI,bA,ll,lm,nJ int64
var bB,ad,ln,lo,bC,lp,lq,lr,ls,lt,lu,nK,bD,lv,lw,nL int64
var bE,ae,lx,ly,bF,lz,lA,lB,lC,lD,nM,lE,nN,lF,lG,lH int64
var lI,lJ,lK,lL,lM,C,bG,bH,bI,bJ,bK,bL,bM,D int64
lN=m.G0
b=lN-560
m.G0=b
cx= *_i32(a,uint32(l1)+560)
if cx!=0{c=cx
}else{c=l1- -64
}
d= *_i64(a,uint32(l1)+528)
if 241<=uint64(d){bX= *_i64(a,uint32(l1)+56)
bY= *_i64(a,uint32(l1)+48)
bZ= *_i64(a,uint32(l1)+40)
b0= *_i64(a,uint32(l1)+32)
b1= *_i64(a,uint32(l1)+24)
b2= *_i64(a,uint32(l1)+16)
b3= *_i64(a,uint32(l1)+8)
b4= *_i64(a,uint32(l1))
E= *_i32(a,uint32(l1)+512)
if 64<=uint32(E){bN=l1+256
cy= *_i32(a,uint32(l1)+520)
cz=c+cy<<3
bO=int32(uint32(E-1)>>6)
bP= *_i32(a,uint32(l1)+536)
cA=bP-cy
if uint32(bO)<uint32(cA){cl=bX
cm=bY
cO=cz
cn=bZ
co=b0
cp=b3
cq=b4
cr=b1
cs=b2
cP=bN
bS=bO
}else{lO= *_i32(a,uint32(l1)+540)
q=c+lO
l2= *_i64(a,uint32(q)+56)
l3= *_i64(a,uint32(q)+48)
l4= *_i64(a,uint32(q)+40)
l5= *_i64(a,uint32(q)+32)
l6= *_i64(a,uint32(q)+24)
l7= *_i64(a,uint32(q)+16)
l8= *_i64(a,uint32(q)+8)
l9= *_i64(a,uint32(q))
b5=bX
b6=bY
cB=cz
b7=bZ
b8=b0
b9=b3
ca=b4
cb=b1
cc=b2
bQ=bN
cC=bO
af=cA
for{if af!=0{dG=b5
i=bQ
dH=b6
k=cB
dI=b7
dJ=b8
dK=b9
dL=ca
dM=cb
dN=cc
cD=af
for{cE=48
dO= *_i64(a,uint32(i+cE))
cF=56
dP= *_i64(a,uint32(i+cF))
ma= *_i64(a,uint32(k+cF))
dQ=dP^ma
r=4294967295
s=32
dR=dO+dG+dQ&r*int64(uint64(dQ)>>(uint(s)%64))
mb= *_i64(a,uint32(k+cE))
dS=mb^dO
dT=dH+dP+dS&r*int64(uint64(dS)>>(uint(s)%64))
cG=32
dU= *_i64(a,uint32(i+cG))
cH=40
dV= *_i64(a,uint32(i+cH))
mc= *_i64(a,uint32(k+cH))
dW=dV^mc
dX=dU+dI+dW&r*int64(uint64(dW)>>(uint(s)%64))
md= *_i64(a,uint32(k+cG))
dY=md^dU
dZ=dJ+dV+dY&r*int64(uint64(dY)>>(uint(s)%64))
cI=16
d0= *_i64(a,uint32(i+cI))
cJ=24
d1= *_i64(a,uint32(i+cJ))
me= *_i64(a,uint32(k+cJ))
d2=d1^me
d3=d0+dM+d2&r*int64(uint64(d2)>>(uint(s)%64))
mf= *_i64(a,uint32(k+cI))
d4=mf^d0
d5=dN+d1+d4&r*int64(uint64(d4)>>(uint(s)%64))
d6= *_i64(a,uint32(i))
cK=8
d7= *_i64(a,uint32(i+cK))
cL=k+cK
mg= *_i64(a,uint32(cL))
d8=d7^mg
d9=d6+dK+d8&r*int64(uint64(d8)>>(uint(s)%64))
mh= *_i64(a,uint32(k))
ea=mh^d6
eb=dL+d7+ea&r*int64(uint64(ea)>>(uint(s)%64))
cM=cD-1
if cM!=0{dG=dR
i=i- -64
dH=dT
k=cL
dI=dX
dJ=dZ
dK=d9
dL=eb
dM=d3
dN=d5
cD=cM
continue
}
break
break
}
cd=dR
ce=dT
cf=dX
cg=dZ
ch=d9
ci=eb
cj=d3
ck=d5
}else{cd=b5
ce=b6
cf=b7
cg=b8
ch=b9
ci=ca
cj=cb
ck=cc
}
cN=bQ+af<<6
t=47
u=2654435761
ec=(l2^int64(uint64(cd)>>(uint(t)%64))^cd)*u
ed=(l3^int64(uint64(ce)>>(uint(t)%64))^ce)*u
ee=(l4^int64(uint64(cf)>>(uint(t)%64))^cf)*u
ef=(l5^int64(uint64(cg)>>(uint(t)%64))^cg)*u
eg=(l6^int64(uint64(cj)>>(uint(t)%64))^cj)*u
eh=(l7^int64(uint64(ck)>>(uint(t)%64))^ck)*u
ei=(l8^int64(uint64(ch)>>(uint(t)%64))^ch)*u
ej=(l9^int64(uint64(ci)>>(uint(t)%64))^ci)*u
bR=cC-af
if uint32(bP)<=uint32(bR){b5=ec
b6=ed
cB=c
b7=ee
b8=ef
b9=ei
ca=ej
cb=eg
cc=eh
bQ=cN
cC=bR
af=bP
continue
}
break
break
}
cl=ec
cm=ed
cO=c
cn=ee
co=ef
cp=ei
cq=ej
cr=eg
cs=eh
cP=cN
bS=bR
}
if bS!=0{ek=cl
el=cm
l=cO
em=cn
en=co
eo=cp
ep=cq
eq=cr
er=cs
j=cP
cQ=bS
for{cR=48
es= *_i64(a,uint32(j+cR))
cS=56
et= *_i64(a,uint32(j+cS))
mi= *_i64(a,uint32(l+cS))
eu=et^mi
v=4294967295
w=32
ev=es+ek+eu&v*int64(uint64(eu)>>(uint(w)%64))
mj= *_i64(a,uint32(l+cR))
ew=mj^es
ex=el+et+ew&v*int64(uint64(ew)>>(uint(w)%64))
cT=32
ey= *_i64(a,uint32(j+cT))
cU=40
ez= *_i64(a,uint32(j+cU))
mk= *_i64(a,uint32(l+cU))
eA=ez^mk
eB=ey+em+eA&v*int64(uint64(eA)>>(uint(w)%64))
ml= *_i64(a,uint32(l+cT))
eC=ml^ey
eD=en+ez+eC&v*int64(uint64(eC)>>(uint(w)%64))
cV=16
eE= *_i64(a,uint32(j+cV))
cW=24
eF= *_i64(a,uint32(j+cW))
mm= *_i64(a,uint32(l+cW))
eG=eF^mm
eH=eE+eq+eG&v*int64(uint64(eG)>>(uint(w)%64))
mn= *_i64(a,uint32(l+cV))
eI=mn^eE
eJ=er+eF+eI&v*int64(uint64(eI)>>(uint(w)%64))
eK= *_i64(a,uint32(j))
cX=8
eL= *_i64(a,uint32(j+cX))
cY=l+cX
mo= *_i64(a,uint32(cY))
eM=eL^mo
eN=eK+eo+eM&v*int64(uint64(eM)>>(uint(w)%64))
mp= *_i64(a,uint32(l))
eO=mp^eK
eP=ep+eL+eO&v*int64(uint64(eO)>>(uint(w)%64))
cZ=cQ-1
if cZ!=0{ek=ev
el=ex
l=cY
em=eB
en=eD
eo=eN
ep=eP
eq=eH
er=eJ
j=j- -64
cQ=cZ
continue
}
break
break
}
eQ=ev
eR=ex
eS=eB
eT=eD
eU=eN
eV=eP
eW=eH
eX=eJ
}else{eQ=cl
eR=cm
eS=cn
eT=co
eU=cp
eV=cq
eW=cr
eX=cs
}
eY=eQ
eZ=eR
e0=eS
e1=eT
e2=eU
e3=eV
e4=eW
e5=eX
n=E+bN+ -64
}else{bT=64-E
if bT!=0{base.MemoryCopy(m,b+496,l1+E+448,bT)
}else{}
if E!=0{base.MemoryCopy(m,b+496+bT,l1+256,E)
}else{}
eY=bX
eZ=bY
e0=bZ
e1=b0
e2=b3
e3=b4
e4=b1
e5=b2
n=b+496
}
lP= *_i32(a,uint32(l1)+540)
h=c+lP
mq= *_i64(a,uint32(h)+49)
mr= *_i64(a,uint32(h)+41)
ms= *_i64(a,uint32(h)+33)
mt= *_i64(a,uint32(h)+25)
mu= *_i64(a,uint32(h)+17)
mv= *_i64(a,uint32(h)+9)
e6= *_i64(a,uint32(n)+56)
e7= *_i64(a,uint32(n)+48)
e8= *_i64(a,uint32(n)+40)
e9= *_i64(a,uint32(n)+32)
fa= *_i64(a,uint32(n)+24)
fb= *_i64(a,uint32(n)+16)
c0=b+112
fc= *_i64(a,uint32(n))
fd= *_i64(a,uint32(n)+8)
mw= *_i64(a,uint32(h)+1)
fe=fd^mw
H=4294967295
x=32
ff=fc+e2+fe&H*int64(uint64(fe)>>(uint(x)%64))
mx= *_i64(a,uint32(c)+19)
am=ff^mx
fg=0
my= *_i64(a,uint32(h-7))
fh=my^fc
fi=fd+e3+fh&H*int64(uint64(fh)>>(uint(x)%64))
mz= *_i64(a,uint32(c)+11)
an=fi^mz
fj=int64(uint64(an)>>(uint(x)%64))
fk=int64(uint64(am)>>(uint(x)%64))
fl=an&H
fm=am&H
fn=fl*fm
fo=int64(uint64(fn)>>(uint(x)%64))+fl*fk
fp=fm*fj+fo&H
*_i64(a,uint32(c0)+8)=am*fg+fg*an+fj*fk+int64(uint64(fo)>>(uint(x)%64))+int64(uint64(fp)>>(uint(x)%64))
*_i64(a,uint32(c0))=fn&H|fp<<(uint(x)%64)
c1=b+80
fq=fa^mu
I=4294967295
y=32
fr=e4+fb+fq&I*int64(uint64(fq)>>(uint(y)%64))
mA= *_i64(a,uint32(c)+35)
ao=fr^mA
fs=0
ft=fb^mv
fu=e5+fa+ft&I*int64(uint64(ft)>>(uint(y)%64))
mB= *_i64(a,uint32(c)+27)
ap=fu^mB
fv=int64(uint64(ap)>>(uint(y)%64))
fw=int64(uint64(ao)>>(uint(y)%64))
fx=ap&I
fy=ao&I
fz=fx*fy
fA=int64(uint64(fz)>>(uint(y)%64))+fx*fw
fB=fy*fv+fA&I
*_i64(a,uint32(c1)+8)=ao*fs+fs*ap+fv*fw+int64(uint64(fA)>>(uint(y)%64))+int64(uint64(fB)>>(uint(y)%64))
*_i64(a,uint32(c1))=fz&I|fB<<(uint(y)%64)
c2=b+48
fC=e8^ms
J=4294967295
z=32
fD=e0+e9+fC&J*int64(uint64(fC)>>(uint(z)%64))
mC= *_i64(a,uint32(c)+51)
aq=fD^mC
fE=0
fF=e9^mt
fG=e1+e8+fF&J*int64(uint64(fF)>>(uint(z)%64))
mD= *_i64(a,uint32(c)+43)
ar=fG^mD
fH=int64(uint64(ar)>>(uint(z)%64))
fI=int64(uint64(aq)>>(uint(z)%64))
fJ=ar&J
fK=aq&J
fL=fJ*fK
fM=int64(uint64(fL)>>(uint(z)%64))+fJ*fI
fN=fK*fH+fM&J
*_i64(a,uint32(c2)+8)=aq*fE+fE*ar+fH*fI+int64(uint64(fM)>>(uint(z)%64))+int64(uint64(fN)>>(uint(z)%64))
*_i64(a,uint32(c2))=fL&J|fN<<(uint(z)%64)
c3=b+16
fO=e6^mq
K=4294967295
A=32
fP=eY+e7+fO&K*int64(uint64(fO)>>(uint(A)%64))
mE= *_i64(a,uint32(c)+67)
as=fP^mE
fQ=0
fR=e7^mr
fS=eZ+e6+fR&K*int64(uint64(fR)>>(uint(A)%64))
mF= *_i64(a,uint32(c)+59)
at=fS^mF
fT=int64(uint64(at)>>(uint(A)%64))
fU=int64(uint64(as)>>(uint(A)%64))
fV=at&K
fW=as&K
fX=fV*fW
fY=int64(uint64(fX)>>(uint(A)%64))+fV*fU
fZ=fW*fT+fY&K
*_i64(a,uint32(c3)+8)=as*fQ+fQ*at+fT*fU+int64(uint64(fY)>>(uint(A)%64))+int64(uint64(fZ)>>(uint(A)%64))
*_i64(a,uint32(c3))=fX&K|fZ<<(uint(A)%64)
mG= *_i64(a,uint32(b)+120)
mH= *_i64(a,uint32(b)+88)
mI= *_i64(a,uint32(b)+56)
mJ= *_i64(a,uint32(b)+24)
f0=d*-7046029288634856825+(mG^an*am)+(mH^ap*ao)+(mI^ar*aq)+(mJ^at*as)
f1=(int64(uint64(f0)>>37)^f0)*1609587791953885689
F=32
*_i64(a,uint32(b)+480)=int64(uint64(f1)>>(uint(F)%64))^f1
c4=b+96
mK= *_i64(a,uint32(h-3))
au=mK^ff
f2=0
mL= *_i64(a,uint32(h-11))
av=mL^fi
f3=int64(uint64(av)>>(uint(F)%64))
f4=int64(uint64(au)>>(uint(F)%64))
aw=4294967295
f5=av&aw
f6=au&aw
f7=f5*f6
f8=int64(uint64(f7)>>(uint(F)%64))+f5*f4
f9=f6*f3+f8&aw
*_i64(a,uint32(c4)+8)=au*f2+f2*av+f3*f4+int64(uint64(f8)>>(uint(F)%64))+int64(uint64(f9)>>(uint(F)%64))
*_i64(a,uint32(c4))=f7&aw|f9<<(uint(F)%64)
c5=b- -64
mM= *_i64(a,uint32(h)+13)
ax=mM^fr
ga=0
mN= *_i64(a,uint32(h)+5)
ay=mN^fu
L=32
gb=int64(uint64(ay)>>(uint(L)%64))
gc=int64(uint64(ax)>>(uint(L)%64))
az=4294967295
gd=ay&az
ge=ax&az
gf=gd*ge
gg=int64(uint64(gf)>>(uint(L)%64))+gd*gc
gh=ge*gb+gg&az
*_i64(a,uint32(c5)+8)=ax*ga+ga*ay+gb*gc+int64(uint64(gg)>>(uint(L)%64))+int64(uint64(gh)>>(uint(L)%64))
*_i64(a,uint32(c5))=gf&az|gh<<(uint(L)%64)
c6=b+32
mO= *_i64(a,uint32(h)+29)
aA=mO^fD
gi=0
mP= *_i64(a,uint32(h)+21)
aB=mP^fG
N=32
gj=int64(uint64(aB)>>(uint(N)%64))
gk=int64(uint64(aA)>>(uint(N)%64))
aC=4294967295
gl=aB&aC
gm=aA&aC
gn=gl*gm
gp=int64(uint64(gn)>>(uint(N)%64))+gl*gk
gq=gm*gj+gp&aC
*_i64(a,uint32(c6)+8)=aA*gi+gi*aB+gj*gk+int64(uint64(gp)>>(uint(N)%64))+int64(uint64(gq)>>(uint(N)%64))
*_i64(a,uint32(c6))=gn&aC|gq<<(uint(N)%64)
mQ= *_i64(a,uint32(h)+45)
aD=mQ^fP
gr=0
mR= *_i64(a,uint32(h)+37)
aE=mR^fS
O=32
gs=int64(uint64(aE)>>(uint(O)%64))
gt=int64(uint64(aD)>>(uint(O)%64))
aF=4294967295
gu=aE&aF
gv=aD&aF
gw=gu*gv
gx=int64(uint64(gw)>>(uint(O)%64))+gu*gt
gy=gv*gs+gx&aF
*_i64(a,uint32(b)+8)=aD*gr+gr*aE+gs*gt+int64(uint64(gx)>>(uint(O)%64))+int64(uint64(gy)>>(uint(O)%64))
*_i64(a,uint32(b))=gw&aF|gy<<(uint(O)%64)
mS= *_i64(a,uint32(b)+104)
mT= *_i64(a,uint32(b)+72)
mU= *_i64(a,uint32(b)+40)
mV= *_i64(a,uint32(b)+8)
gz=mS^av*au+(d*-4417276706812531889^ -1)+(mT^ax*ay)+(mU^aA*aB)+(mV^aD*aE)
gA=(int64(uint64(gz)>>37)^gz)*1609587791953885689
*_i64(a,uint32(b)+488)=int64(uint64(gA)>>32)^gA
}else{f=l1+256
g=base.I32_wrap_i64(d)
e= *_i64(a,uint32(l1)+544)
if e!=0{if uint64(d)<=16{if 9<=uint64(d){c7=b+320
gB= *_i64(a,uint32(f+g-8))
mW= *_i64(a,uint32(f))
aG=gB^(mW^(6455697860950631241-e))
gC=0
ag=32
gD=2654435761
gE=int64(uint64(aG)>>(uint(ag)%64))
ct=4294967295
gF=2246822535
gG=aG&ct
gH=gF*gG
gI=int64(uint64(gH)>>(uint(ag)%64))+gF*gE
gJ=gG*gD+gI&ct
*_i64(a,uint32(c7)+8)=aG*gC+gC+gD*gE+int64(uint64(gI)>>(uint(ag)%64))+int64(uint64(gJ)>>(uint(ag)%64))
*_i64(a,uint32(c7))=gH&ct|gJ<<(uint(ag)%64)
c8=b+304
mX= *_i64(a,uint32(b)+328)
gK=gB^(e-4466874330221494952)
aH=4294967295
o=mX+(gK&aH*2246822519+gK&-4294967296)
gL=56
gM=65280
gN=40
gO=16711680
gP=24
gQ=4278190080
gR=8
aI=aG*-7046029288634856825+d<<54-18014398509481984^(o<<(uint(gL)%64)|o&gM<<(uint(gN)%64)|(o&gO<<(uint(gP)%64)|o&gQ<<(uint(gR)%64))|(int64(uint64(o)>>(uint(gR)%64))&gQ|int64(uint64(o)>>(uint(gP)%64))&gO|(int64(uint64(o)>>(uint(gN)%64))&gM|int64(uint64(o)>>(uint(gL)%64)))))
gS=0
ah=32
gT=3266489917
gU=int64(uint64(aI)>>(uint(ah)%64))
gV=668265295
gW=aI&aH
gX=gV*gW
gY=int64(uint64(gX)>>(uint(ah)%64))+gV*gU
gZ=gW*gT+gY&aH
*_i64(a,uint32(c8)+8)=aI*gS+gS+gT*gU+int64(uint64(gY)>>(uint(ah)%64))+int64(uint64(gZ)>>(uint(ah)%64))
*_i64(a,uint32(c8))=gX&aH|gZ<<(uint(ah)%64)
g0= -4417276706812531889
g1=aI*g0
g2=37
g3=1609587791953885689
g4=(int64(uint64(g1)>>(uint(g2)%64))^g1)*g3
g5=32
*_i64(a,uint32(b)+480)=int64(uint64(g4)>>(uint(g5)%64))^g4
mY= *_i64(a,uint32(b)+312)
g6=mY+o*g0
g7=(int64(uint64(g6)>>(uint(g2)%64))^g6)*g3
*_i64(a,uint32(b)+488)=int64(uint64(g7)>>(uint(g5)%64))^g7
}else{if 4<=uint64(d){c9=b+336
mZ=int64(*_u32(a,uint32(f)))
m0=int64(*_u32(a,uint32(f+g-4)))
B=32
bU=base.I32_wrap_i64(e)
da=8
aJ=mZ|m0<<(uint(B)%64)^(base.I64_extend_i32_u(int32(uint32((bU^base.I32_rotr(bU,int32(16)))&-16711936)>>(uint(da)%32))^base.I32_rotr(bU,da))<<(uint(B)%64)^e-4255862940314790740)
g8=0
aK=d<<2-7046029288634856825
g9=int64(uint64(aK)>>(uint(B)%64))
ha=int64(uint64(aJ)>>(uint(B)%64))
aL=4294967295
hb=aK&aL
hc=aJ&aL
hd=hb*hc
he=int64(uint64(hd)>>(uint(B)%64))+hb*ha
hf=hc*g9+he&aL
*_i64(a,uint32(c9)+8)=aJ*g8+g8*aK+g9*ha+int64(uint64(he)>>(uint(B)%64))+int64(uint64(hf)>>(uint(B)%64))
*_i64(a,uint32(c9))=hd&aL|hf<<(uint(B)%64)
m1= *_i64(a,uint32(b)+344)
hg=aJ*aK
cu=m1+hg<<1
hh=(int64(uint64(cu)>>37)^cu)*1609587791953885689
*_i64(a,uint32(b)+488)=int64(uint64(hh)>>32)^hh
hi=int64(uint64(cu)>>3)^hg
hj=(int64(uint64(hi)>>35)^hi)* -6939452855193903323
*_i64(a,uint32(b)+480)=int64(uint64(hj)>>28)^hj
}else{if d!=0{db=1
lQ=int32(*_u8(a,uint32(f+g-db)))
lR=int32(*_u8(a,uint32(f+int32(uint32(g)>>(uint(db)%32)))))
lS=int32(*_u8(a,uint32(f)))
dc=16
bV=8
ak=lQ|(lR<<24|lS<<(uint(dc)%32))|g<<(uint(bV)%32)
hk=e+2267503259
hl=33
hm= -4417276706812531889
hn=(base.I64_extend_i32_u(ak)^int64(uint64(hk)>>(uint(hl)%64))^hk)*hm
ho=29
hp=1609587929392839161
hq=(int64(uint64(hn)>>(uint(ho)%64))^hn)*hp
hr=32
*_i64(a,uint32(b)+480)=int64(uint64(hq)>>(uint(hr)%64))^hq
hs=808198283-e
ht=(base.I64_extend_i32_u(base.I32_rotl(int32(uint32((ak^base.I32_rotr(ak,dc))&-16711936)>>(uint(bV)%32))^base.I32_rotr(ak,bV),int32(13)))^int64(uint64(hs)>>(uint(hl)%64))^hs)*hm
hu=(int64(uint64(ht)>>(uint(ho)%64))^ht)*hp
*_i64(a,uint32(b)+488)=int64(uint64(hu)>>(uint(hr)%64))^hu
}else{hv=e^ -7613947547284439735
hw=33
hx= -4417276706812531889
hy=(int64(uint64(hv)>>(uint(hw)%64))^hv)*hx
hz=29
hA=1609587929392839161
hB=(int64(uint64(hy)>>(uint(hz)%64))^hy)*hA
hC=32
*_i64(a,uint32(b)+488)=int64(uint64(hB)>>(uint(hC)%64))^hB
hD=e^7507096552062056628
hE=(int64(uint64(hD)>>(uint(hw)%64))^hD)*hx
hF=(int64(uint64(hE)>>(uint(hz)%64))^hE)*hA
*_i64(a,uint32(b)+480)=int64(uint64(hF)>>(uint(hC)%64))^hF
}
}
}
}else{if uint64(d)<=128{aM=d* -7046029288634856825
if uint64(d)<33{iJ=aM
iK=0
}else{if uint64(d)<65{in=aM
io=0
}else{if uint64(d)<97{h0=aM
h1=0
}else{dd=b+464
hG= *_i64(a,uint32(l1)+312)
aN=hG^(2111919702937427193-e)
hH=0
hI= *_i64(a,uint32(l1)+304)
aO=hI^(e+4554437623014685352)
P=32
hJ=int64(uint64(aO)>>(uint(P)%64))
hK=int64(uint64(aN)>>(uint(P)%64))
aP=4294967295
hL=aO&aP
hM=aN&aP
hN=hL*hM
hO=int64(uint64(hN)>>(uint(P)%64))+hL*hK
hP=hM*hJ+hO&aP
*_i64(a,uint32(dd)+8)=aN*hH+hH*aO+hJ*hK+int64(uint64(hO)>>(uint(P)%64))+int64(uint64(hP)>>(uint(P)%64))
*_i64(a,uint32(dd))=hN&aP|hP<<(uint(P)%64)
de=b+448
df=f+g
hQ= *_i64(a,uint32(df-56))
aQ=hQ^(7238261902898274248-e)
hR=0
hS= *_i64(a,uint32(df+-64))
aR=hS^(e+3556072174620004746)
Q=32
hT=int64(uint64(aR)>>(uint(Q)%64))
hU=int64(uint64(aQ)>>(uint(Q)%64))
aS=4294967295
hV=aR&aS
hW=aQ&aS
hX=hV*hW
hY=int64(uint64(hX)>>(uint(Q)%64))+hV*hU
hZ=hW*hT+hY&aS
*_i64(a,uint32(de)+8)=aQ*hR+hR*aR+hT*hU+int64(uint64(hY)>>(uint(Q)%64))+int64(uint64(hZ)>>(uint(Q)%64))
*_i64(a,uint32(de))=hX&aS|hZ<<(uint(Q)%64)
m2= *_i64(a,uint32(b)+472)
m3= *_i64(a,uint32(b)+456)
h0=m2^aN*aO+aM^(hQ+hS)
h1=m3^(hG+hI^aQ*aR)
}
dg=b+432
h2= *_i64(a,uint32(l1)+296)
aT=h2^(-6688317018830679928-e)
h3=0
h4= *_i64(a,uint32(l1)+288)
aU=h4^(e-3818837453329782724)
R=32
h5=int64(uint64(aU)>>(uint(R)%64))
h6=int64(uint64(aT)>>(uint(R)%64))
aV=4294967295
h7=aU&aV
h8=aT&aV
h9=h7*h8
ia=int64(uint64(h9)>>(uint(R)%64))+h7*h6
ib=h8*h5+ia&aV
*_i64(a,uint32(dg)+8)=aT*h3+h3*aU+h5*h6+int64(uint64(ia)>>(uint(R)%64))+int64(uint64(ib)>>(uint(R)%64))
*_i64(a,uint32(dg))=h9&aV|ib<<(uint(R)%64)
dh=b+416
di=f+g
ic= *_i64(a,uint32(di-40))
aW=ic^(-2833645246901970632-e)
id=0
ie= *_i64(a,uint32(di-48))
aX=ie^(e+5690594596133299313)
S=32
ig=int64(uint64(aX)>>(uint(S)%64))
ih=int64(uint64(aW)>>(uint(S)%64))
aY=4294967295
ii=aX&aY
ij=aW&aY
ik=ii*ij
il=int64(uint64(ik)>>(uint(S)%64))+ii*ih
im=ij*ig+il&aY
*_i64(a,uint32(dh)+8)=aW*id+id*aX+ig*ih+int64(uint64(il)>>(uint(S)%64))+int64(uint64(im)>>(uint(S)%64))
*_i64(a,uint32(dh))=ik&aY|im<<(uint(S)%64)
m4= *_i64(a,uint32(b)+440)
m5= *_i64(a,uint32(b)+424)
in=m4^aU*aT+h0^(ic+ie)
io=m5^aW*aX+h1^(h2+h4)
}
dj=b+400
ip= *_i64(a,uint32(l1)+280)
aZ=ip^(2410270004345854594-e)
iq=0
ir= *_i64(a,uint32(l1)+272)
a0=ir^(e+8711581037947681227)
T=32
is=int64(uint64(a0)>>(uint(T)%64))
it=int64(uint64(aZ)>>(uint(T)%64))
a1=4294967295
iu=a0&a1
iv=aZ&a1
iw=iu*iv
ix=int64(uint64(iw)>>(uint(T)%64))+iu*it
iy=iv*is+ix&a1
*_i64(a,uint32(dj)+8)=aZ*iq+iq*a0+is*it+int64(uint64(ix)>>(uint(T)%64))+int64(uint64(iy)>>(uint(T)%64))
*_i64(a,uint32(dj))=iw&a1|iy<<(uint(T)%64)
dk=b+384
dl=f+g
iz= *_i64(a,uint32(dl-24))
a2=iz^(5487137525590930912-e)
iA=0
iB= *_i64(a,uint32(dl-32))
a3=iB^(e-8204357891075471176)
U=32
iC=int64(uint64(a3)>>(uint(U)%64))
iD=int64(uint64(a2)>>(uint(U)%64))
a4=4294967295
iE=a3&a4
iF=a2&a4
iG=iE*iF
iH=int64(uint64(iG)>>(uint(U)%64))+iE*iD
iI=iF*iC+iH&a4
*_i64(a,uint32(dk)+8)=a2*iA+iA*a3+iC*iD+int64(uint64(iH)>>(uint(U)%64))+int64(uint64(iI)>>(uint(U)%64))
*_i64(a,uint32(dk))=iG&a4|iI<<(uint(U)%64)
m6= *_i64(a,uint32(b)+408)
m7= *_i64(a,uint32(b)+392)
iJ=m6^a0*aZ+in^(iz+iB)
iK=m7^a2*a3+io^(ip+ir)
}
dm=b+368
iL= *_i64(a,uint32(l1)+264)
a5=iL^(2066345149520216444-e)
iM=0
iN= *_i64(a,uint32(l1)+256)
a6=iN^(e-4734510112055689544)
V=32
iO=int64(uint64(a6)>>(uint(V)%64))
iP=int64(uint64(a5)>>(uint(V)%64))
a7=4294967295
iQ=a6&a7
iR=a5&a7
iS=iQ*iR
iT=int64(uint64(iS)>>(uint(V)%64))+iQ*iP
iU=iR*iO+iT&a7
*_i64(a,uint32(dm)+8)=a5*iM+iM*a6+iO*iP+int64(uint64(iT)>>(uint(V)%64))+int64(uint64(iU)>>(uint(V)%64))
*_i64(a,uint32(dm))=iS&a7|iU<<(uint(V)%64)
dn=b+352
do=f+g
iV= *_i64(a,uint32(do-8))
a8=iV^(2262974939099578482-e)
iW=0
iX= *_i64(a,uint32(do-16))
a9=iX^(e-2623469361688619810)
W=32
iY=int64(uint64(a9)>>(uint(W)%64))
iZ=int64(uint64(a8)>>(uint(W)%64))
ba=4294967295
i0=a9&ba
i1=a8&ba
i2=i0*i1
i3=int64(uint64(i2)>>(uint(W)%64))+i0*iZ
i4=i1*iY+i3&ba
*_i64(a,uint32(dn)+8)=a8*iW+iW*a9+iY*iZ+int64(uint64(i3)>>(uint(W)%64))+int64(uint64(i4)>>(uint(W)%64))
*_i64(a,uint32(dn))=i2&ba|i4<<(uint(W)%64)
m8= *_i64(a,uint32(b)+360)
i5=m8^a8*a9+iK^(iL+iN)
m9= *_i64(a,uint32(b)+376)
i6=m9^a6*a5+iJ^(iV+iX)
i7=i5+i6
i8=37
i9=1609587791953885689
ja=(int64(uint64(i7)>>(uint(i8)%64))^i7)*i9
jb=32
*_i64(a,uint32(b)+480)=int64(uint64(ja)>>(uint(jb)%64))^ja
jc=i6*-7046029288634856825+(d-e)*-4417276706812531889+i5*-8796714831421723037
jd=(int64(uint64(jc)>>(uint(i8)%64))^jc)*i9
*_i64(a,uint32(b)+488)=0-(int64(uint64(jd)>>(uint(jb)%64))^jd)
}else{Fn2996(m,b+480,f,g,21320640,e)
a=m.M
}
}
}else{if uint64(d)<=16{if 9<=uint64(d){dp=b+144
je= *_i64(a,uint32(f+g-8))
na= *_i64(a,uint32(f))
nb= *_i64(a,uint32(c)+40)
nc= *_i64(a,uint32(c)+32)
bb=je^(na^(nb^nc))
jf=0
ai=32
jg=2654435761
jh=int64(uint64(bb)>>(uint(ai)%64))
cv=4294967295
ji=2246822535
jj=bb&cv
jk=ji*jj
jl=int64(uint64(jk)>>(uint(ai)%64))+ji*jh
jm=jj*jg+jl&cv
*_i64(a,uint32(dp)+8)=bb*jf+jf+jg*jh+int64(uint64(jl)>>(uint(ai)%64))+int64(uint64(jm)>>(uint(ai)%64))
*_i64(a,uint32(dp))=jk&cv|jm<<(uint(ai)%64)
dq=b+128
nd= *_i64(a,uint32(b)+152)
ne= *_i64(a,uint32(c)+56)
nf= *_i64(a,uint32(c)+48)
jn=je^(ne^nf)
bc=4294967295
p=nd+(jn&bc*2246822519+jn&-4294967296)
jo=56
jp=65280
jq=40
jr=16711680
js=24
jt=4278190080
ju=8
bd=bb*-7046029288634856825+d<<54-18014398509481984^(p<<(uint(jo)%64)|p&jp<<(uint(jq)%64)|(p&jr<<(uint(js)%64)|p&jt<<(uint(ju)%64))|(int64(uint64(p)>>(uint(ju)%64))&jt|int64(uint64(p)>>(uint(js)%64))&jr|(int64(uint64(p)>>(uint(jq)%64))&jp|int64(uint64(p)>>(uint(jo)%64)))))
jv=0
aj=32
jw=3266489917
jx=int64(uint64(bd)>>(uint(aj)%64))
jy=668265295
jz=bd&bc
jA=jy*jz
jB=int64(uint64(jA)>>(uint(aj)%64))+jy*jx
jC=jz*jw+jB&bc
*_i64(a,uint32(dq)+8)=bd*jv+jv+jw*jx+int64(uint64(jB)>>(uint(aj)%64))+int64(uint64(jC)>>(uint(aj)%64))
*_i64(a,uint32(dq))=jA&bc|jC<<(uint(aj)%64)
jD= -4417276706812531889
jE=bd*jD
jF=37
jG=1609587791953885689
jH=(int64(uint64(jE)>>(uint(jF)%64))^jE)*jG
jI=32
*_i64(a,uint32(b)+480)=int64(uint64(jH)>>(uint(jI)%64))^jH
ng= *_i64(a,uint32(b)+136)
jJ=ng+p*jD
jK=(int64(uint64(jJ)>>(uint(jF)%64))^jJ)*jG
*_i64(a,uint32(b)+488)=int64(uint64(jK)>>(uint(jI)%64))^jK
}else{if 4<=uint64(d){dr=b+160
nh=int64(*_u32(a,uint32(f)))
ni=int64(*_u32(a,uint32(f+g-4)))
G=32
nj= *_i64(a,uint32(c)+24)
nk= *_i64(a,uint32(c)+16)
be=nh|ni<<(uint(G)%64)^(nj^nk)
jL=0
bf=d<<2-7046029288634856825
jM=int64(uint64(bf)>>(uint(G)%64))
jN=int64(uint64(be)>>(uint(G)%64))
bg=4294967295
jO=bf&bg
jP=be&bg
jQ=jO*jP
jR=int64(uint64(jQ)>>(uint(G)%64))+jO*jN
jS=jP*jM+jR&bg
*_i64(a,uint32(dr)+8)=be*jL+jL*bf+jM*jN+int64(uint64(jR)>>(uint(G)%64))+int64(uint64(jS)>>(uint(G)%64))
*_i64(a,uint32(dr))=jQ&bg|jS<<(uint(G)%64)
nl= *_i64(a,uint32(b)+168)
jT=be*bf
cw=nl+jT<<1
jU=(int64(uint64(cw)>>37)^cw)*1609587791953885689
*_i64(a,uint32(b)+488)=int64(uint64(jU)>>32)^jU
jV=int64(uint64(cw)>>3)^jT
jW=(int64(uint64(jV)>>35)^jV)* -6939452855193903323
*_i64(a,uint32(b)+480)=int64(uint64(jW)>>28)^jW
}else{if d!=0{ds=1
lT=int32(*_u8(a,uint32(f+g-ds)))
lU=int32(*_u8(a,uint32(f+int32(uint32(g)>>(uint(ds)%32)))))
lV=int32(*_u8(a,uint32(f)))
dt=16
bW=8
al=lT|(lU<<24|lV<<(uint(dt)%32))|g<<(uint(bW)%32)
lW= *_i32(a,uint32(c)+4)
lX= *_i32(a,uint32(c))
jX= -4417276706812531889
jY=base.I64_extend_i32_u(al^(lW^lX))*jX
jZ=29
j0=1609587929392839161
j1=(int64(uint64(jY)>>(uint(jZ)%64))^jY)*j0
j2=32
*_i64(a,uint32(b)+480)=int64(uint64(j1)>>(uint(j2)%64))^j1
lY= *_i32(a,uint32(c)+12)
lZ= *_i32(a,uint32(c)+8)
j3=base.I64_extend_i32_u(lY^lZ^base.I32_rotl(int32(uint32((al^base.I32_rotr(al,dt))&-16711936)>>(uint(bW)%32))^base.I32_rotr(al,bW),int32(13)))*jX
j4=(int64(uint64(j3)>>(uint(jZ)%64))^j3)*j0
*_i64(a,uint32(b)+488)=int64(uint64(j4)>>(uint(j2)%64))^j4
}else{nm= *_i64(a,uint32(c)+88)
nn= *_i64(a,uint32(c)+80)
j5=nm^nn
j6=33
j7= -4417276706812531889
j8=(int64(uint64(j5)>>(uint(j6)%64))^j5)*j7
j9=29
ka=1609587929392839161
kb=(int64(uint64(j8)>>(uint(j9)%64))^j8)*ka
kc=32
*_i64(a,uint32(b)+488)=int64(uint64(kb)>>(uint(kc)%64))^kb
no= *_i64(a,uint32(c)+72)
np= *_i64(a,uint32(c)+64)
kd=no^np
ke=(int64(uint64(kd)>>(uint(j6)%64))^kd)*j7
kf=(int64(uint64(ke)>>(uint(j9)%64))^ke)*ka
*_i64(a,uint32(b)+480)=int64(uint64(kf)>>(uint(kc)%64))^kf
}
}
}
}else{if uint64(d)<=128{bh=d* -7046029288634856825
if uint64(d)<33{li=bh
lj=0
}else{if uint64(d)<65{kW=bh
kX=0
}else{if uint64(d)<97{kA=bh
kB=0
}else{du=b+288
kg= *_i64(a,uint32(l1)+312)
nq= *_i64(a,uint32(c)+104)
bi=kg^nq
kh=0
ki= *_i64(a,uint32(l1)+304)
nr= *_i64(a,uint32(c)+96)
bj=ki^nr
X=32
kj=int64(uint64(bj)>>(uint(X)%64))
kk=int64(uint64(bi)>>(uint(X)%64))
bk=4294967295
kl=bj&bk
km=bi&bk
kn=kl*km
ko=int64(uint64(kn)>>(uint(X)%64))+kl*kk
kp=km*kj+ko&bk
*_i64(a,uint32(du)+8)=bi*kh+kh*bj+kj*kk+int64(uint64(ko)>>(uint(X)%64))+int64(uint64(kp)>>(uint(X)%64))
*_i64(a,uint32(du))=kn&bk|kp<<(uint(X)%64)
dv=b+272
dw=f+g
kq= *_i64(a,uint32(dw-56))
ns= *_i64(a,uint32(c)+120)
bl=kq^ns
kr=0
ks= *_i64(a,uint32(dw+-64))
nt= *_i64(a,uint32(c)+112)
bm=ks^nt
Y=32
kt=int64(uint64(bm)>>(uint(Y)%64))
ku=int64(uint64(bl)>>(uint(Y)%64))
bn=4294967295
kv=bm&bn
kw=bl&bn
kx=kv*kw
ky=int64(uint64(kx)>>(uint(Y)%64))+kv*ku
kz=kw*kt+ky&bn
*_i64(a,uint32(dv)+8)=bl*kr+kr*bm+kt*ku+int64(uint64(ky)>>(uint(Y)%64))+int64(uint64(kz)>>(uint(Y)%64))
*_i64(a,uint32(dv))=kx&bn|kz<<(uint(Y)%64)
nu= *_i64(a,uint32(b)+296)
nv= *_i64(a,uint32(b)+280)
kA=nu^bi*bj+bh^(ks+kq)
kB=nv^(kg+ki^bl*bm)
}
dx=b+256
kC= *_i64(a,uint32(l1)+296)
nw= *_i64(a,uint32(c)+72)
bo=kC^nw
kD=0
kE= *_i64(a,uint32(l1)+288)
nx= *_i64(a,uint32(c)+64)
bp=kE^nx
Z=32
kF=int64(uint64(bp)>>(uint(Z)%64))
kG=int64(uint64(bo)>>(uint(Z)%64))
bq=4294967295
kH=bp&bq
kI=bo&bq
kJ=kH*kI
kK=int64(uint64(kJ)>>(uint(Z)%64))+kH*kG
kL=kI*kF+kK&bq
*_i64(a,uint32(dx)+8)=bo*kD+kD*bp+kF*kG+int64(uint64(kK)>>(uint(Z)%64))+int64(uint64(kL)>>(uint(Z)%64))
*_i64(a,uint32(dx))=kJ&bq|kL<<(uint(Z)%64)
dy=b+240
dz=f+g
kM= *_i64(a,uint32(dz-40))
ny= *_i64(a,uint32(c)+88)
br=kM^ny
kN=0
kO= *_i64(a,uint32(dz-48))
nz= *_i64(a,uint32(c)+80)
bs=kO^nz
aa=32
kP=int64(uint64(bs)>>(uint(aa)%64))
kQ=int64(uint64(br)>>(uint(aa)%64))
bt=4294967295
kR=bs&bt
kS=br&bt
kT=kR*kS
kU=int64(uint64(kT)>>(uint(aa)%64))+kR*kQ
kV=kS*kP+kU&bt
*_i64(a,uint32(dy)+8)=br*kN+kN*bs+kP*kQ+int64(uint64(kU)>>(uint(aa)%64))+int64(uint64(kV)>>(uint(aa)%64))
*_i64(a,uint32(dy))=kT&bt|kV<<(uint(aa)%64)
nA= *_i64(a,uint32(b)+264)
nB= *_i64(a,uint32(b)+248)
kW=nA^bo*bp+kA^(kM+kO)
kX=nB^br*bs+kB^(kC+kE)
}
dA=b+224
kY= *_i64(a,uint32(l1)+280)
nC= *_i64(a,uint32(c)+40)
bu=kY^nC
kZ=0
k0= *_i64(a,uint32(l1)+272)
nD= *_i64(a,uint32(c)+32)
bv=k0^nD
ab=32
k1=int64(uint64(bv)>>(uint(ab)%64))
k2=int64(uint64(bu)>>(uint(ab)%64))
bw=4294967295
k3=bv&bw
k4=bu&bw
k5=k3*k4
k6=int64(uint64(k5)>>(uint(ab)%64))+k3*k2
k7=k4*k1+k6&bw
*_i64(a,uint32(dA)+8)=bu*kZ+kZ*bv+k1*k2+int64(uint64(k6)>>(uint(ab)%64))+int64(uint64(k7)>>(uint(ab)%64))
*_i64(a,uint32(dA))=k5&bw|k7<<(uint(ab)%64)
dB=b+208
dC=f+g
k8= *_i64(a,uint32(dC-24))
nE= *_i64(a,uint32(c)+56)
bx=k8^nE
k9=0
la= *_i64(a,uint32(dC-32))
nF= *_i64(a,uint32(c)+48)
by=la^nF
ac=32
lb=int64(uint64(by)>>(uint(ac)%64))
lc=int64(uint64(bx)>>(uint(ac)%64))
bz=4294967295
ld=by&bz
le=bx&bz
lf=ld*le
lg=int64(uint64(lf)>>(uint(ac)%64))+ld*lc
lh=le*lb+lg&bz
*_i64(a,uint32(dB)+8)=bx*k9+k9*by+lb*lc+int64(uint64(lg)>>(uint(ac)%64))+int64(uint64(lh)>>(uint(ac)%64))
*_i64(a,uint32(dB))=lf&bz|lh<<(uint(ac)%64)
nG= *_i64(a,uint32(b)+232)
nH= *_i64(a,uint32(b)+216)
li=nG^bu*bv+kW^(k8+la)
lj=nH^bx*by+kX^(kY+k0)
}
dD=b+192
lk= *_i64(a,uint32(l1)+264)
nI= *_i64(a,uint32(c)+8)
bA=lk^nI
ll=0
lm= *_i64(a,uint32(l1)+256)
nJ= *_i64(a,uint32(c))
bB=lm^nJ
ad=32
ln=int64(uint64(bB)>>(uint(ad)%64))
lo=int64(uint64(bA)>>(uint(ad)%64))
bC=4294967295
lp=bB&bC
lq=bA&bC
lr=lp*lq
ls=int64(uint64(lr)>>(uint(ad)%64))+lp*lo
lt=lq*ln+ls&bC
*_i64(a,uint32(dD)+8)=bA*ll+ll*bB+ln*lo+int64(uint64(ls)>>(uint(ad)%64))+int64(uint64(lt)>>(uint(ad)%64))
*_i64(a,uint32(dD))=lr&bC|lt<<(uint(ad)%64)
dE=b+176
dF=f+g
lu= *_i64(a,uint32(dF-8))
nK= *_i64(a,uint32(c)+24)
bD=lu^nK
lv=0
lw= *_i64(a,uint32(dF-16))
nL= *_i64(a,uint32(c)+16)
bE=lw^nL
ae=32
lx=int64(uint64(bE)>>(uint(ae)%64))
ly=int64(uint64(bD)>>(uint(ae)%64))
bF=4294967295
lz=bE&bF
lA=bD&bF
lB=lz*lA
lC=int64(uint64(lB)>>(uint(ae)%64))+lz*ly
lD=lA*lx+lC&bF
*_i64(a,uint32(dE)+8)=bD*lv+lv*bE+lx*ly+int64(uint64(lC)>>(uint(ae)%64))+int64(uint64(lD)>>(uint(ae)%64))
*_i64(a,uint32(dE))=lB&bF|lD<<(uint(ae)%64)
nM= *_i64(a,uint32(b)+184)
lE=nM^bD*bE+lj^(lk+lm)
nN= *_i64(a,uint32(b)+200)
lF=nN^bA*bB+li^(lu+lw)
lG=lE+lF
lH=37
lI=1609587791953885689
lJ=(int64(uint64(lG)>>(uint(lH)%64))^lG)*lI
lK=32
*_i64(a,uint32(b)+480)=int64(uint64(lJ)>>(uint(lK)%64))^lJ
lL=lF*-7046029288634856825+d*-4417276706812531889+lE*-8796714831421723037
lM=(int64(uint64(lL)>>(uint(lH)%64))^lL)*lI
*_i64(a,uint32(b)+488)=0-(int64(uint64(lM)>>(uint(lK)%64))^lM)
}else{Fn2996(m,b+480,f,g,c,0)
a=m.M
}
}
}
}
C= *_i64(a,uint32(b)+480)
bG=56
bH=65280
bI=40
bJ=16711680
bK=24
bL=4278190080
bM=8
*_i64(a,uint32(l0)+8)=C<<(uint(bG)%64)|C&bH<<(uint(bI)%64)|(C&bJ<<(uint(bK)%64)|C&bL<<(uint(bM)%64))|(int64(uint64(C)>>(uint(bM)%64))&bL|int64(uint64(C)>>(uint(bK)%64))&bJ|(int64(uint64(C)>>(uint(bI)%64))&bH|int64(uint64(C)>>(uint(bG)%64))))
D= *_i64(a,uint32(b)+488)
*_i64(a,uint32(l0))=D<<(uint(bG)%64)|D&bH<<(uint(bI)%64)|(D&bJ<<(uint(bK)%64)|D&bL<<(uint(bM)%64))|(int64(uint64(D)>>(uint(bM)%64))&bL|int64(uint64(D)>>(uint(bK)%64))&bJ|(int64(uint64(D)>>(uint(bI)%64))&bH|int64(uint64(D)>>(uint(bG)%64))))
m.G0=b+560
return
}
func Fn4490(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var aV,fS,w,aW,fT,aX,h,g,k,W,b,c,l,fU,i,fV int32
var aY,aZ,c1,x,c2,c3,c4,c5,fW,a0,fX,c6,c7,fY,am,fZ int32
var G,c8,c9,da,a1,a2,db,t,dc,dd,de,df,f0,a3,f1,dg int32
var dh,f2,a4,di,an,f3,H,dj,dk,dl,a5,a6,dm,u,dn,do int32
var dp,dq,f4,a7,f5,dr,ds,f6,a8,dt,ao,f7,I,du,dv,dw int32
var ap,a9,aq,e,dx,dy,dz,dA,f8,ba,f9,dB,dC,ga,bb,dD int32
var ar,gb,bc,dE,dF,dG,gc,dH,dI,gd,dJ,dK,dL,dM,ge,bd int32
var gf,dN,dO,gg,dP,as,gh,y,be,bf,dQ,bg,gi,gj,bh,bi int32
var bj,bk,dR,bl,gk,gl,bm,bn,X,dS,dT,bo,Y,z,dU,dV int32
var dW,dX,gm,bp,gn,dY,dZ,gp,O,bq,d0,d1,d2,br,d3,d4 int32
var bs,gq,d5,d6,at,d7,d8,au,d9,av,aw,ea,eb,ec,P,ax int32
var ed,Z,Q,aa,B,A,J,E,R,ay,S,K,d,bt,ee,az int32
var bu,bv,ef,bw,gr,gs,bx,by,bz,bA,eg,bB,gt,gu,bC,bD int32
var bE,eh,ei,ej,gv,ek,el,gw,em,en,eo,ep,gx,bF,gy,eq int32
var er,gz,es,bG,aA,bH,bI,et,bJ,gA,gB,bK,bL,bM,bN,eu int32
var bO,gC,gD,bP,bQ,ev,ew,bR,aB,bS,bT,ex,bU,gE,gF,bV int32
var bW,bX,bY,ey,bZ,gG,gH,b0,b1,ez,gI,gJ,gK,gL,gM,eA int32
var eB,eC,eD,gN,b2,gO,eE,eF,gP,b3,eG,eH,C,b4,eI,eJ int32
var eK,b5,eL,eM,b6,gQ,eN,eO,aC,eP,eQ,aD,eR,aE,aF,eS int32
var eT,eU,D,ab,b7,b8,eV,b9,gR,gS,ca,cb,cc,cd,eW,ce int32
var gT,gU,cf,cg,ac,ad,ae,af,ag,ah,ai,aj,aG,aH,eX,ch int32
var ak,v,eY,eZ,e0,e1,gV,ci,gW,e2,e3,gX,cj,e4,T,ck int32
var e5,e6,e7,cl,e8,e9,cm,gY,fa,fb,aI,fc,fd,aJ,fe,aK int32
var aL,ff,fg,fh,U,aM,fi,fj,L,V,s,cn,fk,aN,co,cp int32
var fl,cq,gZ,g0,cr,cs,ct,cu,fm,cv,g1,g2,cw,cx,cy,aO int32
var cz,cA,fn,cB,g3,g4,cC,cD,cE,cF,fo,cG,g5,g6,cH,cI int32
var fp,fq,cJ,aP,cK,cL,fr,cM,g7,g8,cN,cO,cP,cQ,fs,cR int32
var g9,ha,cS,cT,ft,hb,hc,hd,he,hf,fu,fv,fw,fx,hg,cU int32
var hh,fy,fz,hi,cV,fA,fB,N,cW,fC,fD,fE,fF,cX,fG,cY int32
var hj,fH,fI,fJ,aQ,fK,aR,fL,aS,aT,fM,fN,fO,al,aU,fP int32
var o,p,j,n,f,q,r,fQ,hk,hl,hm,hn,ho,hp,F,fR int32
var cZ,c0,hq,hr,hs int32
var ht,hu,hv,hw,hx,hy,hz,hA,hB,hC,hD,hE,hF,hG,hH,hI int64
aV=0
fS=m.G0
w=fS-1088
m.G0=w
*_i32(a,uint32(w)+1084)=l2
*_i32(a,uint32(w)+44)=aV
*_i32(a,uint32(w)+40)=l1
*_i64(a,uint32(w)+20)=0
aW=Fn11462(m,l2+22)
a=m.M
fT=m.ExcPending
if fT!=0{goto k
}
*_i32(a,uint32(w)+32)=l5
*_i32(a,uint32(w)+28)=l6
*_i32(a,uint32(w)+36)=aW
aX=aW+20
*_i32(a,uint32(w)+12)=aX
*_i32(a,uint32(w)+16)=l2+aX+1
if l2!=0{goto y
}
F=aW
fR=l4
cZ=aX
c0=w
z: *_i64(a,uint32(F)+8)=0
*_i64(a,uint32(F))=94489280513
*_i32(a,uint32(F)+16)=cZ-F-20
hq=0
*_u8(a,uint32(cZ))=uint8(hq)
if fR!=23248256{goto p
}
hr= *_i32(a,uint32(c0)+32)
if hr==4{goto p
}
hs= *_i32(a,uint32(F)+4)
*_i32(a,uint32(F)+4)=hs|512
p:m.G0=c0+1088
return F
k:return 0
y:h=l0
g=l3
k=l4
W=aV
b=w
c=base.B2i32(l3==23242096)
l=aV
A:fU= *_i32(a,uint32(g)+32)
i=m.T0[fU].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+40,b+1084,b+816,64,b+44)
a=m.M
fV=m.ExcPending
if fV!=0{goto k
}
switch h-1{case 0:goto B
case 1:goto C
case 2:goto D
case 3:goto E
case 4:goto F
case 5:goto G
case 6:goto H
default:}
if i!=0{goto I
}
o=h
p=g
j=k
n=b+48
f=b
q=c
r=l
a:fQ=f+48
hk= *_i32(a,uint32(f)+1084)
hl= *_i32(a,uint32(j)+36)
m.T0[hl].(func(*base.Module,int32,int32,int32,int32))(m,fQ,(n-fQ)>>2,f+12,base.B2i32(hk==0))
a=m.M
hm=m.ExcPending
if hm!=0{goto k
}
hn= *_i32(a,uint32(f)+1084)
if hn!=0{h=o
g=p
k=j
W=n
b=f
c=q
l=r
goto A
}
ho= *_i32(a,uint32(f)+12)
hp= *_i32(a,uint32(f)+36)
F=hp
fR=j
cZ=ho
c0=f
goto z
J:fj=W-4
L=b+48
V=0
K:s= *_i32(a,uint32(b+816+V<<2))
if 16777215<uint32(s){al=s
goto l
}
if s!=931{goto e
}
if V!=0{goto L
}
M:if W==0{goto e
}
if uint32(fj)<uint32(L){goto e
}
cy=fj
N:aO= *_i32(a,uint32(cy))
cz=9684
cA=10009
O:fn=int32(uint32(cz+cA)>>1)
cB=fn&2147483646
g3= *_i32(a,uint32(fn<<2|4)+uint32(_consts[0]))
if uint32(g3)<uint32(aO){goto P
}
g4= *_i32(a,uint32(cB<<2)+uint32(_consts[0]))
if uint32(g4)<=uint32(aO){goto q
}
cC=cz
cD=cB-2
Q:if cC<=cD{cz=cC
cA=cD
goto O
}
cE=10010
cF=10945
R:fo=int32(uint32(cE+cF)>>1)
cG=fo&2147483646
g5= *_i32(a,uint32(fo<<2|4)+uint32(_consts[0]))
if uint32(g5)<uint32(aO){goto S
}
g6= *_i32(a,uint32(cG<<2)+uint32(_consts[0]))
if uint32(g6)<=uint32(aO){goto T
}
cH=cE
cI=cG-2
U:if cH<=cI{cE=cH
cF=cI
goto R
}
e:if uint32(s)<=191{goto V
}
fx=int32(uint32(s)>>16)^s
hg=base.I32_rem_u_s(fx*73244475,int32(838))
cU=int32(*_i16(a,uint32(hg<<1)+uint32(_consts[1])))
if cU<=0{goto W
}
hh=base.I32_rem_u_s((cU^fx)*73244475,int32(1508))
fy=hh
X:fz=fy<<3
hi= *_i32(a,uint32(fz)+uint32(_consts[2]))
if hi!=s{N=s
goto r
}
cV= *_i32(a,uint32(fz)+uint32(_consts[3]))
if cV== -1{N=s
goto r
}
if s==304{goto Y
}
fA=cV
Z:if c!=0{goto aa
}
fB=cV
ab:N=fB
r:if uint32(N)<16777216{al=N
goto l
}
cW=int32(uint32(N)>>24)
fC=N&16777215<<2+22525088
fD=cW&7
if fD!=0{goto ac
}
fJ=fC
aQ=L
fK=cW
ad:if uint32(cW-1)<7{aU=aQ
goto s
}
aR=0
fL=fK
ae:aS=aR+aQ
aT=aR+fJ
hF= *_i64(a,uint32(aT+28))
*_i64(a,uint32(aS+24))=hF
hG= *_i64(a,uint32(aT+20))
*_i64(a,uint32(aS+16))=hG
fM=8
hH= *_i64(a,uint32(aT+12))
*_i64(a,uint32(aS+fM))=hH
hI= *_i64(a,uint32(aT+4))
*_i64(a,uint32(aS))=hI
fN=aR+32
fO=fL-fM
if fO!=0{aR=fN
fL=fO
goto ae
}
aU=fN+aQ
s:fP=V+1
if fP!=i{L=aU
V=fP
goto K
}
o=h
p=g
j=k
n=aU
f=b
q=c
r=l
goto a
af:ch=0
ak=b+48
ag:v= *_i32(a,uint32(b+816+ch<<2))
if 16777215<uint32(v){U=v
goto f
}
if uint32(v)<=180{goto ah
}
e1=int32(uint32(v)>>16)^v
gV=base.I32_rem_u_s(e1*73244475,int32(308))
ci=int32(*_i16(a,uint32(gV<<1)+uint32(_consts[4])))
if ci<=0{goto ai
}
gW=base.I32_rem_u_s((ci^e1)*73244475,int32(1606))
e2=gW
aj:e3=e2<<3
gX= *_i32(a,uint32(e3)+uint32(_consts[5]))
if gX!=v{U=v
goto f
}
cj= *_i32(a,uint32(e3)+uint32(_consts[6]))
if cj== -1{U=v
goto f
}
if v==304{goto ak
}
e4=cj
al:if c!=0{goto am
}
T=cj
an:if uint32(T)<16777216{U=T
goto f
}
ck=int32(uint32(T)>>24)
e5=T&16777215<<2+22525088
e6=ck&7
if e6!=0{goto ao
}
aI=ak
fc=e5
fd=ck
ap:if uint32(ck-1)<7{aM=aI
goto t
}
aJ=0
fe=fd
aq:aK=aJ+aI
aL=aJ+fc
hB= *_i64(a,uint32(aL+28))
*_i64(a,uint32(aK+24))=hB
hC= *_i64(a,uint32(aL+20))
*_i64(a,uint32(aK+16))=hC
ff=8
hD= *_i64(a,uint32(aL+12))
*_i64(a,uint32(aK+ff))=hD
hE= *_i64(a,uint32(aL+4))
*_i64(a,uint32(aK))=hE
fg=aJ+32
fh=fe-ff
if fh!=0{aJ=fg
fe=fh
goto aq
}
aM=fg+aI
t:fi=ch+1
if fi!=i{ch=fi
ak=aM
goto ag
}
o=h
p=g
j=k
n=aM
f=b
q=c
r=l
goto a
ar:Z=h
Q=g
aa=k
B=b+48
A=b
J=i
E=c
R=0
ay=l
S=W
K=W-4
as:d= *_i32(a,uint32(A+816+R<<2))
if 16777216<=uint32(d){goto at
}
if ay!=0{goto au
}
bE=int32(uint32(d)>>16)^d
eh=bE*73244475
ei=base.I32_rem_u_s(eh,int32(40))
ej=int32(*_i16(a,uint32(ei<<1)+uint32(_consts[7])))
if int64(1)<<(uint(base.I64_extend_i32_u(ei))%64)&602940739091!=0{goto av
}
gv=base.I32_rem_u_s((ej^bE)*73244475,int32(136))
ek=gv
aw:el=ek<<3
gw= *_i32(a,uint32(el)+uint32(_consts[8]))
if d==gw{goto ax
}
ay:if uint32(d)<=180{goto az
}
gx=base.I32_rem_u_s(eh,int32(306))
bF=int32(*_i16(a,uint32(gx<<1)+uint32(_consts[9])))
if bF<=0{goto aA
}
gy=base.I32_rem_u_s((bF^bE)*73244475,int32(1601))
eq=gy
aB:er=eq<<3
gz= *_i32(a,uint32(er)+uint32(_consts[10]))
if gz!=d{D=d
goto c
}
es= *_i32(a,uint32(er)+uint32(_consts[11]))
if es== -1{D=d
goto c
}
C=es
m:if uint32(C)<16777216{goto aC
}
b4=int32(uint32(C)>>24)
eI=C&16777215<<2+22525088
eJ=b4&7
if eJ!=0{goto aD
}
aC=B
eP=eI
eQ=b4
aE:if uint32(b4-1)<7{ab=aC
goto u
}
aD=0
eR=eQ
aF:aE=aD+aC
aF=aD+eP
hx= *_i64(a,uint32(aF+28))
*_i64(a,uint32(aE+24))=hx
hy= *_i64(a,uint32(aF+20))
*_i64(a,uint32(aE+16))=hy
eS=8
hz= *_i64(a,uint32(aF+12))
*_i64(a,uint32(aE+eS))=hz
hA= *_i64(a,uint32(aF+4))
*_i64(a,uint32(aE))=hA
eT=aD+32
eU=eR-eS
if eU!=0{aD=eT
eR=eU
goto aF
}
ab=eT+aC
u:b7=10010
b8=10945
aG:eV=int32(uint32(b7+b8)>>1)
b9=eV&2147483646
gR= *_i32(a,uint32(eV<<2|4)+uint32(_consts[0]))
if uint32(gR)<uint32(d){goto aH
}
gS= *_i32(a,uint32(b9<<2)+uint32(_consts[0]))
if uint32(gS)<=uint32(d){ac=Z
ad=Q
ae=aa
af=ab
ag=A
ah=J
ai=E
aj=ay
aG=S
aH=K
goto n
}
ca=b7
cb=b9-2
aI:if ca<=cb{b7=ca
b8=cb
goto aG
}
cc=9684
cd=10009
aJ:eW=int32(uint32(cc+cd)>>1)
ce=eW&2147483646
gT= *_i32(a,uint32(eW<<2|4)+uint32(_consts[0]))
if uint32(gT)<uint32(d){goto aK
}
gU= *_i32(a,uint32(ce<<2)+uint32(_consts[0]))
if uint32(gU)<=uint32(d){goto aL
}
cf=cc
cg=ce-2
aM:if cf<=cg{cc=cf
cd=cg
goto aJ
}
ac=Z
ad=Q
ae=aa
af=ab
ag=A
ah=J
ai=E
aj=0
aG=S
aH=K
n:eX=R+1
if eX!=ah{Z=ac
Q=ad
aa=ae
B=af
A=ag
J=ah
E=ai
R=eX
ay=aj
S=aG
K=aH
goto as
}
o=ac
p=ad
j=ae
n=af
f=ag
q=ai
r=aj
goto a
I:bo=0
Y=b+48
aN:z= *_i32(a,uint32(b+816+bo<<2))
if 16777215<uint32(z){P=z
goto g
}
if uint32(z)<=180{goto aO
}
dX=int32(uint32(z)>>16)^z
gm=base.I32_rem_u_s(dX*73244475,int32(306))
bp=int32(*_i16(a,uint32(gm<<1)+uint32(_consts[9])))
if bp<=0{goto aP
}
gn=base.I32_rem_u_s((bp^dX)*73244475,int32(1601))
dY=gn
aQ:dZ=dY<<3
gp= *_i32(a,uint32(dZ)+uint32(_consts[10]))
if gp!=z{P=z
goto g
}
O= *_i32(a,uint32(dZ)+uint32(_consts[11]))
if O== -1{P=z
goto g
}
if uint32(O)<16777216{P=O
goto g
}
bq=int32(uint32(O)>>24)
d0=O&16777215<<2+22525088
d1=bq&7
if d1!=0{goto aR
}
at=Y
d7=d0
d8=bq
aS:if uint32(bq-1)<7{ax=at
goto v
}
au=0
d9=d8
aT:av=au+at
aw=au+d7
ht= *_i64(a,uint32(aw+28))
*_i64(a,uint32(av+24))=ht
hu= *_i64(a,uint32(aw+20))
*_i64(a,uint32(av+16))=hu
ea=8
hv= *_i64(a,uint32(aw+12))
*_i64(a,uint32(av+ea))=hv
hw= *_i64(a,uint32(aw+4))
*_i64(a,uint32(av))=hw
eb=au+32
ec=d9-ea
if ec!=0{au=eb
d9=ec
goto aT
}
ax=eb+at
v:ed=bo+1
if ed!=i{bo=ed
Y=ax
goto aN
}
o=h
p=g
j=k
n=ax
f=b
q=c
r=l
goto a
aU:ap=b+48
a9=0
aq=l
aV:e= *_i32(a,uint32(b+816+a9<<2))
if 16777216<=uint32(e){goto aW
}
if aq!=0{goto aX
}
bc=int32(uint32(e)>>16)^e
dE=bc*73244475
dF=base.I32_rem_u_s(dE,int32(40))
dG=int32(*_i16(a,uint32(dF<<1)+uint32(_consts[7])))
if int64(1)<<(uint(base.I64_extend_i32_u(dF))%64)&602940739091!=0{goto aY
}
gc=base.I32_rem_u_s((dG^bc)*73244475,int32(136))
dH=gc
aZ:dI=dH<<3
gd= *_i32(a,uint32(dI)+uint32(_consts[8]))
if e==gd{goto a0
}
a1:if uint32(e)<=180{goto a2
}
ge=base.I32_rem_u_s(dE,int32(306))
bd=int32(*_i16(a,uint32(ge<<1)+uint32(_consts[9])))
if bd<=0{goto a3
}
gf=base.I32_rem_u_s((bd^bc)*73244475,int32(1601))
dN=gf
a4:dO=dN<<3
gg= *_i32(a,uint32(dO)+uint32(_consts[10]))
if gg!=e{y=e
goto b
}
dP= *_i32(a,uint32(dO)+uint32(_consts[11]))
if dP== -1{y=e
goto b
}
as=dP
a5:if uint32(as)<16777216{goto a6
}
gh= *_i32(a,uint32(as&16777215<<2)+uint32(_consts[12]))
y=gh
b: *_i32(a,uint32(ap))=y
be=10010
bf=10945
a7:dQ=int32(uint32(be+bf)>>1)
bg=dQ&2147483646
gi= *_i32(a,uint32(dQ<<2|4)+uint32(_consts[0]))
if uint32(gi)<uint32(e){goto a8
}
gj= *_i32(a,uint32(bg<<2)+uint32(_consts[0]))
if uint32(gj)<=uint32(e){X=aq
goto o
}
bh=be
bi=bg-2
a9:if bh<=bi{be=bh
bf=bi
goto a7
}
bj=9684
bk=10009
ba:dR=int32(uint32(bj+bk)>>1)
bl=dR&2147483646
gk= *_i32(a,uint32(dR<<2|4)+uint32(_consts[0]))
if uint32(gk)<uint32(e){goto bb
}
gl= *_i32(a,uint32(bl<<2)+uint32(_consts[0]))
if uint32(gl)<=uint32(e){goto bc
}
bm=bj
bn=bl-2
bd:if bm<=bn{bj=bm
bk=bn
goto ba
}
X=0
o:dS=ap+4
dT=a9+1
if dT!=i{ap=dS
a9=dT
aq=X
goto aV
}
o=h
p=g
j=k
n=dS
f=b
q=c
r=X
goto a
be:a5=b+816
a6=b+48
dm=i
bf:u= *_i32(a,uint32(a5))
if 16777215<uint32(u){I=u
goto h
}
if uint32(u)<=180{goto bg
}
dq=int32(uint32(u)>>16)^u
f4=base.I32_rem_u_s(dq*73244475,int32(308))
a7=int32(*_i16(a,uint32(f4<<1)+uint32(_consts[4])))
if a7<=0{goto bh
}
f5=base.I32_rem_u_s((a7^dq)*73244475,int32(1606))
dr=f5
bi:ds=dr<<3
f6= *_i32(a,uint32(ds)+uint32(_consts[5]))
if f6!=u{I=u
goto h
}
a8= *_i32(a,uint32(ds)+uint32(_consts[6]))
if a8== -1{I=u
goto h
}
if u==304{goto bj
}
dt=a8
bk:if c!=0{goto bl
}
ao=a8
bm:if uint32(ao)<16777216{I=ao
goto h
}
f7= *_i32(a,uint32(ao&16777215<<2)+uint32(_consts[12]))
I=f7
h: *_i32(a,uint32(a6))=I
du=4
dv=a6+du
dw=dm-1
if dw!=0{a5=a5+du
a6=dv
dm=dw
goto bf
}
o=h
p=g
j=k
n=dv
f=b
q=c
r=l
goto a
bn:a1=b+816
a2=b+48
db=i
bo:t= *_i32(a,uint32(a1))
if 16777215<uint32(t){H=t
goto i
}
if uint32(t)<=191{goto bp
}
df=int32(uint32(t)>>16)^t
f0=base.I32_rem_u_s(df*73244475,int32(838))
a3=int32(*_i16(a,uint32(f0<<1)+uint32(_consts[1])))
if a3<=0{goto bq
}
f1=base.I32_rem_u_s((a3^df)*73244475,int32(1508))
dg=f1
br:dh=dg<<3
f2= *_i32(a,uint32(dh)+uint32(_consts[2]))
if f2!=t{H=t
goto i
}
a4= *_i32(a,uint32(dh)+uint32(_consts[3]))
if a4== -1{H=t
goto i
}
if t==304{goto bs
}
di=a4
bt:if c!=0{goto bu
}
an=a4
bv:if uint32(an)<16777216{H=an
goto i
}
f3= *_i32(a,uint32(an&16777215<<2)+uint32(_consts[12]))
H=f3
i: *_i32(a,uint32(a2))=H
dj=4
dk=a2+dj
dl=db-1
if dl!=0{a1=a1+dj
a2=dk
db=dl
goto bo
}
o=h
p=g
j=k
n=dk
f=b
q=c
r=l
goto a
E:if i==0{goto bw
}
aY=b+816
aZ=b+48
c1=i
bx:x= *_i32(a,uint32(aY))
if 16777215<uint32(x){G=x
goto j
}
if uint32(x)<=180{goto by
}
c5=int32(uint32(x)>>16)^x
fW=base.I32_rem_u_s(c5*73244475,int32(306))
a0=int32(*_i16(a,uint32(fW<<1)+uint32(_consts[9])))
if a0<=0{goto bz
}
fX=base.I32_rem_u_s((a0^c5)*73244475,int32(1601))
c6=fX
bA:c7=c6<<3
fY= *_i32(a,uint32(c7)+uint32(_consts[10]))
if fY!=x{G=x
goto j
}
am= *_i32(a,uint32(c7)+uint32(_consts[11]))
if am== -1{G=x
goto j
}
if uint32(am)<16777216{G=am
goto j
}
fZ= *_i32(a,uint32(am&16777215<<2)+uint32(_consts[12]))
G=fZ
j: *_i32(a,uint32(aZ))=G
c8=4
c9=aZ+c8
da=c1-1
if da!=0{aY=aY+c8
aZ=c9
c1=da
goto bx
}
o=h
p=g
j=k
n=c9
f=b
q=c
r=l
goto a
F:if i!=0{goto bn
}
o=h
p=g
j=k
n=b+48
f=b
q=c
r=l
goto a
H:if i!=0{goto be
}
o=h
p=g
j=k
n=b+48
f=b
q=c
r=l
goto a
G:if i!=0{goto aU
}
o=h
p=g
j=k
n=b+48
f=b
q=c
r=l
goto a
B:if i!=0{goto J
}
o=h
p=g
j=k
n=b+48
f=b
q=c
r=l
goto a
D:if i!=0{goto af
}
o=h
p=g
j=k
n=b+48
f=b
q=c
r=l
goto a
C:if i!=0{goto ar
}
o=h
p=g
j=k
n=b+48
f=b
q=c
r=l
goto a
bw:o=h
p=g
j=k
n=b+48
f=b
q=c
r=l
goto a
by:if 25<uint32(x-97){G=x
goto j
}
c2=x-32
if x==105{goto bB
}
c3=c2
bC:if c!=0{goto bD
}
c4=c2
bE:G=c4
goto j
bB:c3=304
goto bC
bD:c4=c3
goto bE
bz:c6=0-a0
goto bA
bp:if 25<uint32(t-65){H=t
goto i
}
dc=t|32
if t==73{goto bF
}
dd=dc
bG:if c!=0{goto bH
}
de=dc
bI:H=de
goto i
bF:dd=305
goto bG
bH:de=dd
goto bI
bq:dg=0-a3
goto br
bs:di=105
goto bt
bu:an=di
goto bv
bg:if 25<uint32(u-65){I=u
goto h
}
dn=u|32
if u==73{goto bJ
}
do=dn
bK:if c!=0{goto bL
}
dp=dn
bM:I=dp
goto h
bJ:do=305
goto bK
bL:dp=do
goto bM
bh:dr=0-a7
goto bi
bj:dt=105
goto bk
bl:ao=dt
goto bm
aW: *_i32(a,uint32(ap))=e
X=aq
goto o
aX:if uint32(e)<=191{goto bN
}
dA=int32(uint32(e)>>16)^e
f8=base.I32_rem_u_s(dA*73244475,int32(838))
ba=int32(*_i16(a,uint32(f8<<1)+uint32(_consts[1])))
if ba<=0{goto bO
}
f9=base.I32_rem_u_s((ba^dA)*73244475,int32(1508))
dB=f9
bP:dC=dB<<3
ga= *_i32(a,uint32(dC)+uint32(_consts[2]))
if ga!=e{y=e
goto b
}
bb= *_i32(a,uint32(dC)+uint32(_consts[3]))
if bb== -1{y=e
goto b
}
if e==304{goto bQ
}
dD=bb
bR:if c!=0{goto bS
}
ar=bb
bT:if uint32(ar)<16777216{y=ar
goto b
}
gb= *_i32(a,uint32(ar&16777215<<2)+uint32(_consts[12]))
y=gb
goto b
bN:if 25<uint32(e-65){y=e
goto b
}
dx=e|32
if e==73{goto bU
}
dy=dx
bV:if c!=0{goto bW
}
dz=dx
bX:y=dz
goto b
bU:dy=305
goto bV
bW:dz=dy
goto bX
bO:dB=0-ba
goto bP
bQ:dD=105
goto bR
bS:ar=dD
goto bT
aY:dH=0-dG
goto aZ
a0:dJ= *_i32(a,uint32(dI)+uint32(_consts[13]))
if dJ!= -1{as=dJ
goto a5
}
goto a1
a2:if 25<uint32(e-97){y=e
goto b
}
dK=e-32
if e==105{goto bY
}
dL=dK
bZ:if c!=0{goto b0
}
dM=dK
b1:y=dM
goto b
bY:dL=304
goto bZ
b0:dM=dL
goto b1
a3:dN=0-bd
goto a4
a6:y=as
goto b
a8:bh=bg+2
bi=bf
goto a9
bb:bm=bl+2
bn=bk
goto bd
bc:X=1
goto o
g: *_i32(a,uint32(Y))=P
ax=Y+4
goto v
aO:if 25<uint32(z-97){P=z
goto g
}
dU=z-32
if z==105{goto b2
}
dV=dU
b3:if c!=0{goto b4
}
dW=dU
b5:P=dW
goto g
b2:dV=304
goto b3
b4:dW=dV
goto b5
aP:dY=0-bp
goto aQ
aR:d2=d1
br=Y
d3=d0
b6:d4=4
bs=d3+d4
gq= *_i32(a,uint32(bs))
*_i32(a,uint32(br))=gq
d5=br+d4
d6=d2-1
if d6!=0{d2=d6
br=d5
d3=bs
goto b6
}
at=d5
d7=bs
d8=int32(uint32(O)>>24)&248
goto aS
at: *_i32(a,uint32(B))=d
ac=Z
ad=Q
ae=aa
af=B+4
ag=A
ah=J
ai=E
aj=ay
aG=S
aH=K
goto n
c: *_i32(a,uint32(B))=D
ab=B+4
goto u
d:if uint32(d)<=191{goto b7
}
eD=int32(uint32(d)>>16)^d
gN=base.I32_rem_u_s(eD*73244475,int32(838))
b2=int32(*_i16(a,uint32(gN<<1)+uint32(_consts[1])))
if b2<=0{goto b8
}
gO=base.I32_rem_u_s((b2^eD)*73244475,int32(1508))
eE=gO
b9:eF=eE<<3
gP= *_i32(a,uint32(eF)+uint32(_consts[2]))
if gP!=d{C=d
goto m
}
b3= *_i32(a,uint32(eF)+uint32(_consts[3]))
if b3!= -1{goto ca
}
C=d
goto m
w:ew=R+1
if uint32(ew)<uint32(J){goto cb
}
cc:gI= *_i32(a,uint32(A)+40)
gJ= *_i32(a,uint32(A)+1084)
gK= *_i32(a,uint32(A)+44)
gL=Fn4491(m,gI,gJ,gK,Q)
a=m.M
gM=m.ExcPending
if gM!=0{goto k
}
if gL==0{D=962
goto c
}
goto d
x:if S==0{goto d
}
if uint32(K)<uint32(B){goto d
}
bG=K
cd:aA= *_i32(a,uint32(bG))
bH=9684
bI=10009
ce:et=int32(uint32(bH+bI)>>1)
bJ=et&2147483646
gA= *_i32(a,uint32(et<<2|4)+uint32(_consts[0]))
if uint32(gA)<uint32(aA){goto cf
}
gB= *_i32(a,uint32(bJ<<2)+uint32(_consts[0]))
if uint32(gB)<=uint32(aA){goto w
}
bK=bH
bL=bJ-2
cg:if bK<=bL{bH=bK
bI=bL
goto ce
}
bM=10010
bN=10945
ch:eu=int32(uint32(bM+bN)>>1)
bO=eu&2147483646
gC= *_i32(a,uint32(eu<<2|4)+uint32(_consts[0]))
if uint32(gC)<uint32(aA){goto ci
}
gD= *_i32(a,uint32(bO<<2)+uint32(_consts[0]))
if uint32(gD)<=uint32(aA){goto cj
}
bP=bM
bQ=bO-2
ck:if bP<=bQ{bM=bP
bN=bQ
goto ch
}
goto d
au:if d!=931{goto d
}
if R==0{goto x
}
bt=R
cl:ee=bt-1
az= *_i32(a,uint32(A+816+ee<<2))
bu=10010
bv=10945
cm:ef=int32(uint32(bu+bv)>>1)
bw=ef&2147483646
gr= *_i32(a,uint32(ef<<2|4)+uint32(_consts[0]))
if uint32(gr)<uint32(az){goto cn
}
gs= *_i32(a,uint32(bw<<2)+uint32(_consts[0]))
if uint32(gs)<=uint32(az){goto co
}
bx=bu
by=bw-2
cp:if bx<=by{bu=bx
bv=by
goto cm
}
bz=9684
bA=10009
cq:eg=int32(uint32(bz+bA)>>1)
bB=eg&2147483646
gt= *_i32(a,uint32(eg<<2|4)+uint32(_consts[0]))
if uint32(gt)<uint32(az){goto cr
}
gu= *_i32(a,uint32(bB<<2)+uint32(_consts[0]))
if uint32(gu)<=uint32(az){goto w
}
bC=bz
bD=bB-2
cs:if bC<=bD{bz=bC
bA=bD
goto cq
}
goto d
co:if 2<=bt{bt=ee
goto cl
}
goto x
cn:bx=bw+2
by=bv
goto cp
cr:bC=bB+2
bD=bA
goto cs
av:ek=0-ej
goto aw
ax:em= *_i32(a,uint32(el)+uint32(_consts[13]))
if em!= -1{C=em
goto m
}
goto ay
az:if 25<uint32(d-97){D=d
goto c
}
en=d-32
if d==105{goto ct
}
eo=en
cu:if E!=0{goto cv
}
ep=en
cw:D=ep
goto c
ct:eo=304
goto cu
cv:ep=eo
goto cw
aA:eq=0-bF
goto aB
cf:bK=bJ+2
bL=bI
goto cg
cj:ev=bG-4
if uint32(B)<=uint32(ev){bG=ev
goto cd
}
goto d
ci:bP=bO+2
bQ=bN
goto ck
cb:bR=ew
cx:aB= *_i32(a,uint32(A+816+bR<<2))
bS=10010
bT=10945
cy:ex=int32(uint32(bS+bT)>>1)
bU=ex&2147483646
gE= *_i32(a,uint32(ex<<2|4)+uint32(_consts[0]))
if uint32(gE)<uint32(aB){goto cz
}
gF= *_i32(a,uint32(bU<<2)+uint32(_consts[0]))
if uint32(gF)<=uint32(aB){goto cA
}
bV=bS
bW=bU-2
cB:if bV<=bW{bS=bV
bT=bW
goto cy
}
bX=9684
bY=10009
cC:ey=int32(uint32(bX+bY)>>1)
bZ=ey&2147483646
gG= *_i32(a,uint32(ey<<2|4)+uint32(_consts[0]))
if uint32(gG)<uint32(aB){goto cD
}
gH= *_i32(a,uint32(bZ<<2)+uint32(_consts[0]))
if uint32(gH)<=uint32(aB){goto d
}
b0=bX
b1=bZ-2
cE:if b0<=b1{bX=b0
bY=b1
goto cC
}
D=962
goto c
cA:ez=bR+1
if ez!=J{bR=ez
goto cx
}
goto cc
cz:bV=bU+2
bW=bT
goto cB
cD:b0=bZ+2
b1=bY
goto cE
b7:if 25<uint32(d-65){D=d
goto c
}
eA=d|32
if d==73{goto cF
}
eB=eA
cG:if E!=0{goto cH
}
eC=eA
cI:D=eC
goto c
cF:eB=305
goto cG
cH:eC=eB
goto cI
b8:eE=0-b2
goto b9
ca:if d==304{goto cJ
}
eG=b3
cK:if E!=0{goto cL
}
eH=b3
cM:C=eH
goto m
cJ:eG=105
goto cK
cL:eH=eG
goto cM
aC:D=C
goto c
aD:eK=eJ
b5=B
eL=eI
cN:eM=4
b6=eL+eM
gQ= *_i32(a,uint32(b6))
*_i32(a,uint32(b5))=gQ
eN=b5+eM
eO=eK-1
if eO!=0{eK=eO
b5=eN
eL=b6
goto cN
}
aC=eN
eP=b6
eQ=int32(uint32(C)>>24)&248
goto aE
aH:ca=b9+2
cb=b8
goto aI
aK:cf=ce+2
cg=cd
goto aM
aL:ac=Z
ad=Q
ae=aa
af=ab
ag=A
ah=J
ai=E
aj=1
aG=S
aH=K
goto n
f: *_i32(a,uint32(ak))=U
aM=ak+4
goto t
ah:if 25<uint32(v-65){U=v
goto f
}
eY=v|32
if v==73{goto cO
}
eZ=eY
cP:if c!=0{goto cQ
}
e0=eY
cR:U=e0
goto f
cO:eZ=305
goto cP
cQ:e0=eZ
goto cR
ai:e2=0-ci
goto aj
ak:e4=105
goto al
am:T=e4
goto an
ao:e7=e6
cl=ak
e8=e5
cS:e9=4
cm=e8+e9
gY= *_i32(a,uint32(cm))
*_i32(a,uint32(cl))=gY
fa=cl+e9
fb=e7-1
if fb!=0{e7=fb
cl=fa
e8=cm
goto cS
}
aI=fa
fc=cm
fd=int32(uint32(T)>>24)&248
goto ap
l: *_i32(a,uint32(L))=al
aU=L+4
goto s
q:fq=V+1
if uint32(fq)<uint32(i){goto cT
}
cU:hb= *_i32(a,uint32(b)+40)
hc= *_i32(a,uint32(b)+1084)
hd= *_i32(a,uint32(b)+44)
he=Fn4491(m,hb,hc,hd,g)
a=m.M
hf=m.ExcPending
if hf!=0{goto k
}
if he!=0{goto e
}
cV:al=962
goto l
L:cn=V
cW:fk=cn-1
aN= *_i32(a,uint32(b+816+fk<<2))
co=10010
cp=10945
cX:fl=int32(uint32(co+cp)>>1)
cq=fl&2147483646
gZ= *_i32(a,uint32(fl<<2|4)+uint32(_consts[0]))
if uint32(gZ)<uint32(aN){goto cY
}
g0= *_i32(a,uint32(cq<<2)+uint32(_consts[0]))
if uint32(g0)<=uint32(aN){goto cZ
}
cr=co
cs=cq-2
c0:if cr<=cs{co=cr
cp=cs
goto cX
}
ct=9684
cu=10009
c1:fm=int32(uint32(ct+cu)>>1)
cv=fm&2147483646
g1= *_i32(a,uint32(fm<<2|4)+uint32(_consts[0]))
if uint32(g1)<uint32(aN){goto c2
}
g2= *_i32(a,uint32(cv<<2)+uint32(_consts[0]))
if uint32(g2)<=uint32(aN){goto q
}
cw=ct
cx=cv-2
c3:if cw<=cx{ct=cw
cu=cx
goto c1
}
goto e
cZ:if 2<=cn{cn=fk
goto cW
}
goto M
cY:cr=cq+2
cs=cp
goto c0
c2:cw=cv+2
cx=cu
goto c3
P:cC=cB+2
cD=cA
goto Q
T:fp=cy-4
if uint32(L)<=uint32(fp){cy=fp
goto N
}
goto e
S:cH=cG+2
cI=cF
goto U
cT:cJ=fq
c4:aP= *_i32(a,uint32(b+816+cJ<<2))
cK=10010
cL=10945
c5:fr=int32(uint32(cK+cL)>>1)
cM=fr&2147483646
g7= *_i32(a,uint32(fr<<2|4)+uint32(_consts[0]))
if uint32(g7)<uint32(aP){goto c6
}
g8= *_i32(a,uint32(cM<<2)+uint32(_consts[0]))
if uint32(g8)<=uint32(aP){goto c7
}
cN=cK
cO=cM-2
c8:if cN<=cO{cK=cN
cL=cO
goto c5
}
cP=9684
cQ=10009
c9:fs=int32(uint32(cP+cQ)>>1)
cR=fs&2147483646
g9= *_i32(a,uint32(fs<<2|4)+uint32(_consts[0]))
if uint32(g9)<uint32(aP){goto da
}
ha= *_i32(a,uint32(cR<<2)+uint32(_consts[0]))
if uint32(ha)<=uint32(aP){goto e
}
cS=cP
cT=cR-2
db:if cS<=cT{cP=cS
cQ=cT
goto c9
}
goto cV
c7:ft=cJ+1
if ft!=i{cJ=ft
goto c4
}
goto cU
c6:cN=cM+2
cO=cL
goto c8
da:cS=cR+2
cT=cQ
goto db
V:if 25<uint32(s-65){al=s
goto l
}
fu=s|32
if s==73{goto dc
}
fv=fu
dd:if c!=0{goto de
}
fw=fu
df:al=fw
goto l
dc:fv=305
goto dd
de:fw=fv
goto df
W:fy=0-cU
goto X
Y:fA=105
goto Z
aa:fB=fA
goto ab
ac:fE=fD
fF=fC
cX=L
dg:fG=4
cY=fF+fG
hj= *_i32(a,uint32(cY))
*_i32(a,uint32(cX))=hj
fH=cX+fG
fI=fE-1
if fI!=0{fE=fI
fF=cY
cX=fH
goto dg
}
fJ=cY
aQ=fH
fK=int32(uint32(N)>>24)&248
goto ad
}
func Fn7575(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cU,gy,gz,c,b,g,aU,aV,gA,d,gB,gC,gD,cV,gE,gF int32
var gG,gH,gI,cW,gJ,gK,gL,gM,gN,gO,C,gP,gQ,cX,gR,gS int32
var gT,gU,gV,gW,gX,gY,gZ,D,g0,g1,cY,g2,g3,E,u,g4 int32
var cZ,g5,aW,aX,c0,c1,c2,X,c3,Y,c4,g6,g7,aY,g8,g9 int32
var ha,e,hb,hc,c5,hd,he,hf,hg,hh,hi,hj,hk,hl,Z,hm int32
var hn,ho,c6,hp,hq,hr,hs,ht,hu,hv,c7,hw,hx,hy,hz,hA int32
var hB,hC,hD,hE,c8,hF,hG,hH,hI,hJ,aa,hK,v,c9,hL,f int32
var da,db,hM,dc,dd,aZ,hN,o,hO,hP,a0,hQ,a1,ab,a2,a3 int32
var de,df,hR,dg,dh,F,di,hS,hT,hU,hV,hW,hX,hY,dj,ac int32
var a4,dk,a5,hZ,a6,h0,h1,dl,h2,dm,dn,do,h3,ad,h4,dp int32
var h5,dq,dr,ds,h6,G,h7,h8,H,h9,dt,a7,du,ia,a8,ib int32
var a9,ic,id,dv,ba,ie,bb,ae,bc,dw,bd,ig,be,ih,ii,dx int32
var ij,dy,dz,dA,dB,dC,bf,bg,ik,af,il,im,in,io,dD,ip int32
var bh,iq,bi,ir,bj,is,it,dE,bk,iu,bl,bm,dF,bn,iv,iw int32
var ix,dG,iy,dH,dI,dJ,dK,dL,iz,dM,dN,iA,bo,iB,bp,iC int32
var iD,dO,bq,iE,br,ag,bs,dP,bt,iF,bu,iG,iH,dQ,iI,dR int32
var dS,dT,iJ,dU,dV,iK,dW,dX,dY,iL,I,iM,iN,J,iO,dZ int32
var bv,d0,iP,bw,iQ,bx,iR,iS,d1,by,iT,bz,ah,bA,d2,bB int32
var iU,bC,iV,iW,d3,iX,d4,d5,d6,d7,d8,bD,bE,iY,ai,iZ int32
var i0,i1,i2,d9,i3,bF,i4,bG,i5,bH,i6,i7,ea,bI,i8,bJ int32
var bK,eb,bL,i9,ja,jb,ec,jc,ed,ee,ef,eg,p,jd,bM,K int32
var je,jf,bN,bO,jg,eh,jh,bP,bQ,ji,ei,bR,w,L,N,x int32
var jj,ej,jk,bS,bT,jl,ek,jm,bU,bV,jn,el,aj,em,y,bW int32
var en,ak,eo,jo,jp,jq,jr,q,js,bX,O,jt,ju,bY,bZ,jv int32
var ep,jw,b0,b1,jx,eq,b2,z,P,Q,A,jy,er,jz,b3,b4 int32
var jA,es,jB,b5,b6,jC,et,al,eu,B,b7,ev,am,ew,jD,jE int32
var ex,jF,b8,jG,b9,jH,jI,ey,ca,jJ,cb,an,cc,ez,cd,jK int32
var ce,jL,jM,eA,jN,eB,eC,eD,jO,eE,jP,jQ,jR,jS,eF,jT int32
var cf,jU,cg,jV,jW,eG,ch,jX,ci,ao,cj,eH,ck,jY,cl,jZ int32
var j0,eI,j1,eJ,eK,eL,j2,eM,eN,j3,j4,eO,eP,eQ,cm,j int32
var eR,j5,j6,j7,j8,j9,ap,cn,eS,co,ka,cp,kb,kc,eT,kd int32
var eU,eV,eW,ke,eX,aq,kf,k,cq,kg,ar,kh,eY,ki,kj,r int32
var eZ,e0,kk,kl,R,cr,e1,e2,e3,km,cs,e4,as,kn,ko,e5 int32
var e6,at,e7,e8,kp,ct,kq,cu,kr,ks,e9,cv,kt,cw,au,cx int32
var fa,cy,ku,cz,kv,kw,fb,kx,fc,fd,fe,ff,fg,cA,cB,ky int32
var av,kz,kA,kB,kC,fh,kD,cC,kE,cD,kF,cE,kG,kH,fi,cF int32
var kI,cG,cH,fj,cI,kJ,kK,kL,fk,kM,fl,fm,fn,fo,kN,l int32
var s,t,h,cJ,kO,cK,cL,fp,kP,kQ,kR,aw,fq,kS,fr,cM int32
var kT,fs,ft,cN,kU,kV,kW,fu,kX,kY,kZ,k0,fv,k1,k2,i int32
var k3,k4,k5,fw,k6,k7,k8,ax,k9,fx,la,ay,lb,n,lc,ld int32
var le,lf,fy,lg,az,cO,aA,aB,lh,li,lj,fz,lk,fA,fB,fC int32
var fD,cP,cQ,S,ll,lm,ln,lo,fE,lp,fF,lq,fG,fH,fI,lr int32
var ls,lt,lu,lv,T,lw,lx,fJ,ly,fK,U,lz,lA,fL,lB,lC int32
var lD,lE,fM,lF,lG,lH,fN,lI,lJ,lK,lL,lM,lN,V,lO,lP int32
var fO,lQ,lR,lS,lT,lU,lV,lW,lX,lY,W,lZ,l4,fP,l5,l6 int32
var fQ,fR,aC,fS,fT,aD,fU,fV,cR,aE,fW,fX,aF,fY,fZ,f0 int64
var aG,f1,f2,aH,f3,f4,f5,aI,f6,f7,aJ,f8,f9,cS,aK,ga int64
var gb,aL,gc,gd,ge,aM,gf,gg,aN,gh,gi,gj,aO,gk,gl,aP int64
var gm,gn,gp,aQ,gq,gr,aR,gs,gt,cT,aS,gu,gv,aT,gw,gx int64
var l7,l8,l9 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gC,gG,gN,gY,hy,h0,ih,im,iw,iG,iV,i0,ja,jL,jZ,kb
_,_,_,_,_,_,_,_,_,_,_=kv,kA,kK,kZ,k7,ld,li,lm,lu,lM,lX
cU=0
gy=m.G0
gz=m.G4
if gy-gz<65536{goto L
}
c=m.G0
b=c+ -64
m.G0=b
g= *_i32(a,uint32(l0)+16)
fQ=0
*_i64(a,uint32(b)+24)=fQ
*_i64(a,uint32(b)+16)=fQ
aU=0
*_i32(a,uint32(b)+8)=aU
aV= *(*int32)(unsafe.Add(a,_consts[14]))
gA= *_i32(a,uint32(l3)+32)
d=Fn15378(m,gA,aU,9205761,aU)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
gC=Fn15399(m,l3,d)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
if l1==0{goto t
}
cV=int32(*_u8(a,uint32(l1)+8))
switch cV-1{case 0:goto t
default:v=l1
c9=cV
case 7:goto M
}
N:if c9&255==7{goto O
}
P:if l2!=1{goto c
}
lH=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if lH&4!=0{goto Q
}
lR= *_i32(a,uint32(l0)+4)
lS= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+32)=0
Fn7537(m,d,lS,lR,b+32)
a=m.M
lT=m.ExcPending
if lT!=0{goto a
}
lU= *_i32(a,uint32(b)+32)
lV=Fn7534(m,d,8991167)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
lX=Fn15420(m,d,lV,8922776,lU+20)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
W= *_i32(a,uint32(b)+32)
if W==0{goto c
}
lZ=int32(*_u8(a,uint32(W)+4))
if lZ&64!=0{goto c
}
l4= *_i32(a,uint32(W))
fP=l4-1
*_i32(a,uint32(W))=fP
if fP!=0{goto c
}
Fn11415(m,W)
a=m.M
l5=m.ExcPending
if l5!=0{goto a
}
c:Fn13803(m,b)
a=m.M
l6=m.ExcPending
if l6!=0{goto a
}
b:m.G0=b- -64
return d
L:base.Wasm_trap_unreachable()
for{}
a:return 0
M:g3= *_i32(a,uint32(l1))
E= *_i32(a,uint32(g3)+16)
u= *(*int32)(unsafe.Add(a,_consts[16]))
if E!=u{goto R
}
aY=E
S:g8=Fn13254(m)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=g8
ha= *_i32(a,uint32(aY)+296)
e=m.T0[ha].(func(*base.Module,int32,int32,int32)int32)(m,aY,l1,0)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
if e==0{goto k
}
hc= *_i32(a,uint32(e)+64)
c5= *_i32(a,uint32(hc)+20)
if c5!=0{goto T
}
u:hf= *_i32(a,uint32(e)+64)
hg= *_i32(a,uint32(hf)+4)
hh=m.T0[hg].(func(*base.Module,int32)int32)(m,e)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
if hh!=0{goto e
}
hj= *(*int32)(unsafe.Add(a,_consts[17]))
if hj!=0{goto e
}
hk= *_i32(a,uint32(e)+64)
hl= *_i32(a,uint32(hk)+8)
Z=m.T0[hl].(func(*base.Module,int32)int32)(m,e)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
hn= *(*int32)(unsafe.Add(a,_consts[17]))
if hn!=0{goto e
}
ho= *_i32(a,uint32(e)+64)
c6= *_i32(a,uint32(ho)+12)
if c6!=0{goto U
}
hv=int32(*_u8(a,uint32(Z)+9))
if hv!=0{goto V
}
W:hx= *_i32(a,uint32(b))
hy=Fn13301(m,hx,Z)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
X:hA= *_i32(a,uint32(e)+64)
hB= *_i32(a,uint32(hA)+16)
m.T0[hB].(func(*base.Module,int32))(m,e)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
hD= *(*int32)(unsafe.Add(a,_consts[17]))
if hD==0{goto u
}
e:hE= *_i32(a,uint32(e))
c8=hE-1
*_i32(a,uint32(e))=c8
if c8==0{goto Y
}
hG= *_i32(a,uint32(e)+4)
if hG&-1008!=0{goto k
}
Fn13207(m,e)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
k:hI= *(*int32)(unsafe.Add(a,_consts[17]))
if hI==0{goto Z
}
Fn13803(m,b)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
*_i32(a,uint32(b)+8)=0
aa=l1
v:hK=int32(*_u8(a,uint32(aa)+8))
v=aa
c9=hK
goto N
t:if l2!=1{goto b
}
gE=Fn7534(m,d,8991167)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
gG=Fn15420(m,d,gE,8796988,8879606)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
gI=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
if gI&4!=0{goto aa
}
gS= *_i32(a,uint32(l0)+4)
gT= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+32)=0
Fn7537(m,d,gT,gS,c+-32)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
gV= *_i32(a,uint32(b)+32)
gW=Fn7534(m,d,8991167)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
gY=Fn15420(m,d,gW,8922776,gV+20)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
D= *_i32(a,uint32(b)+32)
if D==0{goto b
}
g0=int32(*_u8(a,uint32(D)+4))
if g0&64!=0{goto b
}
g1= *_i32(a,uint32(D))
cY=g1-1
*_i32(a,uint32(D))=cY
if cY!=0{goto b
}
Fn11415(m,D)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
goto b
aa: *_i64(a,uint32(b)+32)=0
if aV==1{goto ab
}
cW=8856155
ac:Fn7537(m,d,cW,8423907,c+-32)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
gK= *_i32(a,uint32(b)+32)
gL=Fn7534(m,d,8991167)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
gN=Fn15420(m,d,gL,8922776,gK+20)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
C= *_i32(a,uint32(b)+32)
if C==0{goto b
}
gP=int32(*_u8(a,uint32(C)+4))
if gP&64!=0{goto b
}
gQ= *_i32(a,uint32(C))
cX=gQ-1
*_i32(a,uint32(C))=cX
if cX!=0{goto b
}
Fn11415(m,C)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
goto b
ab:cW=9437421
goto ac
R:g4=int32(*_u8(a,uint32(u)+16))
if g4&1!=0{goto ad
}
c2=E
ae:X= *_i32(a,uint32(c2)+8)
c3=base.B2i32(X==u)
if X==u{Y=c3
goto l
}
if X!=0{c2=X
goto ae
}
Y=c3
l:c4=Y
af:if c4==0{aa=l1
goto v
}
g6= *_i32(a,uint32(l1))
g7= *_i32(a,uint32(g6)+16)
aY=g7
goto S
ad:cZ= *_i32(a,uint32(E)+312)
if cZ==0{goto ag
}
g5= *_i32(a,uint32(E)+328)
aW=g5
aX=cZ-1
ah:c0= *_i32(a,uint32(aW))
c1=base.B2i32(c0==u)
if c0==u{Y=c1
goto l
}
if aX!=0{aW=aW+4
aX=aX-1
goto ah
}
Y=c1
goto l
ag:c4=0
goto af
T:m.T0[c5].(func(*base.Module,int32))(m,e)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
he= *(*int32)(unsafe.Add(a,_consts[17]))
if he!=0{goto e
}
goto u
U:m.T0[c6].(func(*base.Module,int32,int32))(m,e,c+-32)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
hq= *(*int32)(unsafe.Add(a,_consts[17]))
if hq!=0{goto e
}
hr= *_i32(a,uint32(b))
hs=Fn11573(m,hr,c+-32,Z)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
Fn13803(m,c+-32)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
if hs!= -1{goto X
}
goto e
V:c7= *_i32(a,uint32(Z))
hw= *_i32(a,uint32(c7))
*_i32(a,uint32(c7))=hw+1
goto W
Y:Fn13596(m,e)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
goto k
Z:aa=b
goto v
O:hL= *_i32(a,uint32(v))
f= *_i32(a,uint32(hL)+24)
if g==0{goto f
}
da= *_i32(a,uint32(g)+20)
if da==0{goto g
}
db=Fn13251(m,da,8922850,51)
a=m.M
if db==0{goto m
}
hM= *_i32(a,uint32(db))
dc= *_i32(a,uint32(hM)+28)
if dc==0{goto m
}
dd=Fn13251(m,dc,8922807,42)
a=m.M
if dd==0{goto m
}
aZ= *_i32(a,uint32(dd))
hN= *_i32(a,uint32(aZ)+4)
o=Fn11471(m,hN)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
hP=Fn37997(m,o)
a=m.M
a0=Fn37984(m,o,91,hP+1)
a=m.M
if a0==0{goto ai
}
hQ=0
*_u8(a,uint32(a0))=uint8(hQ)
a1=a0
ab=1
w:a2=a1+1
a3=int32(*_u8(a,uint32(a2)))
if a3==0{j=ab
goto n
}
if a3==93{j=ab
goto n
}
if a3!=44{a1=a2
goto w
}
a1=a2
ab=ab+1
goto w
d:if l2==1{goto aj
}
ak:T= *_i32(a,uint32(b)+24)
if T!=0{goto al
}
am:fK=0
*_i32(a,uint32(b)+28)=fK
U= *_i32(a,uint32(b)+16)
if U!=0{goto an
}
ao: *_i32(a,uint32(b)+20)=0
if h!=0{goto ap
}
fM=fK
aq:Fn7577(m,d,t,h,fM,s,l,v,l2)
a=m.M
lF=m.ExcPending
if lF!=0{goto a
}
Fn11415(m,l)
a=m.M
lG=m.ExcPending
if lG!=0{goto a
}
goto P
n:eR= *_i32(a,uint32(aZ))
if eR!=0{goto ar
}
ap=Fn37997(m,o)
a=m.M
cn= *_i32(a,uint32(b)+24)
if cn!=0{goto as
}
cp=ap
at:kb=Fn13743(m,c+-40,cp,0)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
eT= *_i32(a,uint32(b)+24)
kd= *_i32(a,uint32(eT)+16)
eU=cp
eV=eT
eW=kd
au:if ap!=0{goto av
}
aw:ke= *_i32(a,uint32(b)+24)
*_i32(a,uint32(ke)+16)=eU
eX=cU
ax:aq=Fn11465(m,4,j,0)
a=m.M
kf=m.ExcPending
if kf!=0{goto a
}
*_i32(a,uint32(aq))=f
if 2<=uint32(j){goto ay
}
az:e8=c+ -1
gp=base.I64_extend_i32_s(f)
if f<0{goto aA
}
ks=0
*_u8(a,uint32(b)+63)=uint8(ks)
e9=e8
aR=gp
aB:cv=e9-1
gs=10
gt=base.I64_div_u_s(aR,gs)
kt=base.I32_wrap_i64(aR-gt*gs)|48
*_u8(a,uint32(cv))=uint8(kt)
if 9<uint64(aR){e9=cv
aR=gt
goto aB
}
cw=cv
aC:au=e8-cw
cx= *_i32(a,uint32(b)+16)
if cx!=0{goto aD
}
cz=au
aE:kv=Fn13743(m,c+-48,cz,0)
a=m.M
kw=m.ExcPending
if kw!=0{goto a
}
fb= *_i32(a,uint32(b)+16)
kx= *_i32(a,uint32(fb)+16)
fc=cz
fd=fb
fe=kx
aF:if au!=0{goto aG
}
aH:ff= *_i32(a,uint32(b)+16)
*_i32(a,uint32(ff)+16)=fc
if 2<=uint32(j){goto aI
}
aJ:Fn11415(m,o)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
l=aq
s=j
t=0
h=eX
goto d
x: *_i32(a,uint32(cm))=f
l=cm
s=eO
t=eP
h=eQ
goto d
f:jR=Fn7576(m,d,v,c+-40)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
eF=c+ -1
gj=base.I64_extend_i32_s(f)
if f<0{goto aK
}
jW=0
*_u8(a,uint32(b)+63)=uint8(jW)
eG=eF
aP=gj
aL:ch=eG-1
gm=10
gn=base.I64_div_u_s(aP,gm)
jX=base.I32_wrap_i64(aP-gn*gm)|48
*_u8(a,uint32(ch))=uint8(jX)
if 9<uint64(aP){eG=ch
aP=gn
goto aL
}
ci=ch
aM:ao=eF-ci
cj= *_i32(a,uint32(b)+16)
if cj!=0{goto aN
}
cl=ao
aO:jZ=Fn13743(m,c+-48,cl,0)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
eI= *_i32(a,uint32(b)+16)
j1= *_i32(a,uint32(eI)+16)
eJ=cl
eK=eI
eL=j1
aP:if ao!=0{goto aQ
}
aR:j2= *_i32(a,uint32(b)+16)
*_i32(a,uint32(j2)+16)=eJ
eM=0
eN=1
j3=Fn11465(m,4,eN,eM)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
eO=eN
eP=eM
eQ=jR
cm=j3
goto x
g:q= *_i32(a,uint32(g)+16)
if q==0{goto f
}
js= *_i32(a,uint32(q)+24)
if js!=1{goto f
}
bX=q+32
O= *_i32(a,uint32(q)+20)
jt=int32(*_u8(a,uint32(q)+8))
if jt&4!=0{goto aS
}
if O!=0{goto aT
}
*_i32(a,uint32(bX))=0
y:z= *_i32(a,uint32(g)+16)
P=0
Q= *_i32(a,uint32(z)+20)
A= *_i32(a,uint32(z+32))
jy= *_i32(a,uint32(z)+8)
er=jy&4
if er!=0{goto aU
}
if uint32(Q)<=uint32(A){B=P
goto h
}
jB= *_i32(a,uint32(z)+16)
b5=A
b6=jB+A<<5+8
aV:jC=int32(*_u8(a,uint32(b6)))
if jC!=0{al=b5
goto z
}
et=b5+1
if Q!=et{b5=et
b6=b6+32
goto aV
}
B=P
h:b7=B
aW:if b7==0{goto f
}
ev= *_i32(a,uint32(b7))
am= *_i32(a,uint32(ev)+28)
if am==0{goto f
}
ew= *_i32(a,uint32(am)+4)
if ew==0{goto f
}
jD= *_i32(a,uint32(am)+8)
Fn7537(m,d,jD,ew,c+-40)
a=m.M
jE=m.ExcPending
if jE!=0{goto a
}
ex=c+ -1
ge=base.I64_extend_i32_s(f)
if f<0{goto aX
}
jI=0
*_u8(a,uint32(b)+63)=uint8(jI)
ey=ex
aN=ge
aY:ca=ey-1
gh=10
gi=base.I64_div_u_s(aN,gh)
jJ=base.I32_wrap_i64(aN-gi*gh)|48
*_u8(a,uint32(ca))=uint8(jJ)
if 9<uint64(aN){ey=ca
aN=gi
goto aY
}
cb=ca
aZ:an=ex-cb
cc= *_i32(a,uint32(b)+16)
if cc!=0{goto a0
}
ce=an
a1:jL=Fn13743(m,c+-48,ce,0)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
eA= *_i32(a,uint32(b)+16)
jN= *_i32(a,uint32(eA)+16)
eB=ce
eC=eA
eD=jN
a2:if an!=0{goto a3
}
a4:jO= *_i32(a,uint32(b)+16)
*_i32(a,uint32(jO)+16)=eB
eE=1
jP=Fn11465(m,4,eE,0)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
eO=eE
eP=ev
eQ=am
cm=jP
goto x
m:de= *_i32(a,uint32(g)+20)
if de==0{goto g
}
df=Fn13251(m,de,8923590,48)
a=m.M
if df==0{goto o
}
hR= *_i32(a,uint32(df))
dg= *_i32(a,uint32(hR)+28)
if dg==0{goto o
}
dh=Fn13251(m,dg,8923639,41)
a=m.M
if dh==0{goto o
}
F= *_i32(a,uint32(dh))
di= *_i32(a,uint32(F))
if di!=0{goto a5
}
dj= *_i32(a,uint32(F)+4)
ac=Fn37997(m,dj)
a=m.M
a4= *_i32(a,uint32(b)+24)
if a4!=0{goto a6
}
a6=ac
a7:h0=Fn13743(m,c+-40,a6,0)
a=m.M
h1=m.ExcPending
if h1!=0{goto a
}
dl= *_i32(a,uint32(b)+24)
h2= *_i32(a,uint32(dl)+16)
dm=a6
dn=dl
do=h2
a8:if ac!=0{goto a9
}
ba:h3= *_i32(a,uint32(b)+24)
*_i32(a,uint32(h3)+16)=dm
ad=0
bb:h4= *_i32(a,uint32(g)+20)
dp=Fn13251(m,h4,8872915,49)
a=m.M
if dp==0{goto p
}
h5= *_i32(a,uint32(dp))
dq= *_i32(a,uint32(h5)+28)
if dq==0{goto p
}
dr=Fn13251(m,dq,8872965,42)
a=m.M
if dr==0{goto p
}
ds= *_i32(a,uint32(dr))
h6= *_i32(a,uint32(ds)+4)
G=Fn7545(m,h6)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
h8= *_i32(a,uint32(ds)+4)
H=Fn7546(m,G,h8)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
dt= *_i32(a,uint32(H))
if dt==0{goto bc
}
a7=dt
bd:du=c+ -1
fR=base.I64_extend_i32_s(a7)
if a7<0{goto be
}
id=0
*_u8(a,uint32(b)+63)=uint8(id)
dv=du
aD=fR
bf:ba=dv-1
fU=10
fV=base.I64_div_u_s(aD,fU)
ie=base.I32_wrap_i64(aD-fV*fU)|48
*_u8(a,uint32(ba))=uint8(ie)
if 9<uint64(aD){dv=ba
aD=fV
goto bf
}
bb=ba
bg:ae=du-bb
bc= *_i32(a,uint32(b)+16)
if bc!=0{goto bh
}
be=ae
bi:ih=Fn13743(m,c+-48,be,0)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
dx= *_i32(a,uint32(b)+16)
ij= *_i32(a,uint32(dx)+16)
dy=be
dz=dx
dA=ij
bj:if ae!=0{goto bk
}
bl:dB= *_i32(a,uint32(b)+16)
*_i32(a,uint32(dB)+16)=dy
if G<2{l=H
s=G
t=0
h=ad
goto d
}
dC=c+ -1
bf=dB
bg=1
bm:ik= *_i32(a,uint32(bf)+16)
af=ik+1
il= *_i32(a,uint32(b)+20)
if uint32(il)<=uint32(af){goto bn
}
dD=bf
bo:ip=44
*_u8(a,uint32(dD+af+19))=uint8(ip)
bh= *_i32(a,uint32(b)+16)
*_i32(a,uint32(bh)+16)=af
cR=int64(*_i32(a,uint32(H+bg<<2)))
if cR<0{goto bp
}
it=0
*_u8(a,uint32(b)+63)=uint8(it)
dE=dC
aF=cR
bq:bk=dE-1
fY=10
fZ=base.I64_div_u_s(aF,fY)
iu=base.I32_wrap_i64(aF-fZ*fY)|48
*_u8(a,uint32(bk))=uint8(iu)
if 9<uint64(aF){dE=bk
aF=fZ
goto bq
}
bl=bk
br:bm=dC-bl
dF= *_i32(a,uint32(bh)+16)
bn=bm+dF
iv= *_i32(a,uint32(b)+20)
if uint32(iv)<=uint32(bn){goto bs
}
dH=bh
dI=dF
bt:if bm!=0{goto bu
}
bv:dJ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(dJ)+16)=bn
dK=bg+1
if dK!=G{bf=dJ
bg=dK
goto bm
}
l=H
s=G
t=0
h=ad
goto d
ai:j=1
goto n
o:dU= *_i32(a,uint32(g)+20)
if dU==0{goto g
}
dV=Fn13251(m,dU,8872915,49)
a=m.M
if dV==0{goto g
}
iK= *_i32(a,uint32(dV))
dW= *_i32(a,uint32(iK)+28)
if dW==0{goto g
}
dX=Fn13251(m,dW,8872965,42)
a=m.M
if dX==0{goto g
}
dY= *_i32(a,uint32(dX))
iL= *_i32(a,uint32(dY)+4)
I=Fn7545(m,iL)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
iN= *_i32(a,uint32(dY)+4)
J=Fn7546(m,I,iN)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
dZ= *_i32(a,uint32(J))
if dZ==0{goto bw
}
bv=dZ
bx:d0=c+ -1
f5=base.I64_extend_i32_s(bv)
if bv<0{goto by
}
iS=0
*_u8(a,uint32(b)+63)=uint8(iS)
d1=d0
aJ=f5
bz:by=d1-1
f8=10
f9=base.I64_div_u_s(aJ,f8)
iT=base.I32_wrap_i64(aJ-f9*f8)|48
*_u8(a,uint32(by))=uint8(iT)
if 9<uint64(aJ){d1=by
aJ=f9
goto bz
}
bz=by
bA:ah=d0-bz
bA= *_i32(a,uint32(b)+16)
if bA!=0{goto bB
}
bC=ah
bC:iV=Fn13743(m,c+-48,bC,0)
a=m.M
iW=m.ExcPending
if iW!=0{goto a
}
d3= *_i32(a,uint32(b)+16)
iX= *_i32(a,uint32(d3)+16)
d4=bC
d5=iX
d6=d3
bD:if ah!=0{goto bE
}
bF:d7= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d7)+16)=d4
if 2<=I{goto bG
}
bH:p= *_i32(a,uint32(g)+16)
if p==0{goto i
}
jd= *_i32(a,uint32(p)+24)
if jd!=1{goto i
}
bM=p+32
K= *_i32(a,uint32(p)+20)
je=int32(*_u8(a,uint32(p)+8))
if je&4!=0{goto bI
}
if K!=0{goto bJ
}
*_i32(a,uint32(bM))=0
A:w= *_i32(a,uint32(g)+16)
L=0
N= *_i32(a,uint32(w)+20)
x= *_i32(a,uint32(w+32))
jj= *_i32(a,uint32(w)+8)
ej=jj&4
if ej!=0{goto bK
}
if uint32(N)<=uint32(x){y=L
goto j
}
jm= *_i32(a,uint32(w)+16)
bU=x
bV=jm+x<<5+8
bL:jn=int32(*_u8(a,uint32(bV)))
if jn!=0{aj=bU
goto B
}
el=bU+1
if N!=el{bU=el
bV=bV+32
goto bL
}
y=L
j:bW=y
bM:if bW==0{goto i
}
en= *_i32(a,uint32(bW))
ak= *_i32(a,uint32(en)+28)
if ak==0{goto i
}
eo= *_i32(a,uint32(ak)+4)
if eo==0{goto i
}
jo= *_i32(a,uint32(ak)+8)
Fn7537(m,d,jo,eo,c+-40)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
l=J
s=I
t=en
h=ak
goto d
a5:hS= *(*int32)(unsafe.Add(a,_consts[18]))
hT= *_i32(a,uint32(F)+4)
hU=Fn7636(m,hS,di,hT)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
hW= *_i32(a,uint32(F))
hX= *_i32(a,uint32(F)+4)
Fn7537(m,d,hW,hX,c+-40)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
ad=hU
goto bb
a6:dk= *_i32(a,uint32(a4)+16)
a5=dk+ac
hZ= *_i32(a,uint32(b)+28)
if uint32(a5)<uint32(hZ){dm=a5
dn=a4
do=dk
goto a8
}
a6=a5
goto a7
a9:base.MemoryCopy(m,dn+do+20,dj,ac)
goto ba
p:dL=Fn11434(m)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
dM=0
*_i32(a,uint32(dL))=dM
dN=c+ -1
f0=base.I64_extend_i32_s(f)
if f<dM{goto bN
}
iD=0
*_u8(a,uint32(b)+63)=uint8(iD)
dO=dN
aH=f0
bO:bq=dO-1
f3=10
f4=base.I64_div_u_s(aH,f3)
iE=base.I32_wrap_i64(aH-f4*f3)|48
*_u8(a,uint32(bq))=uint8(iE)
if 9<uint64(aH){dO=bq
aH=f4
goto bO
}
br=bq
bP:ag=dN-br
bs= *_i32(a,uint32(b)+16)
if bs!=0{goto bQ
}
bu=ag
bR:iG=Fn13743(m,c+-48,bu,0)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
dQ= *_i32(a,uint32(b)+16)
iI= *_i32(a,uint32(dQ)+16)
dR=bu
dS=iI
dT=dQ
bS:if ag!=0{goto bT
}
bU:iJ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(iJ)+16)=dR
l=dL
s=1
t=cU
h=ad
goto d
bc: *_i32(a,uint32(H))=f
a7=f
goto bd
be:ia=0
*_u8(a,uint32(b)+63)=uint8(ia)
a8=c+ -2
aC=0-fR
bV:fS=10
fT=base.I64_div_u_s(aC,fS)
ib=base.I32_wrap_i64(aC-fT*fS)|48
*_u8(a,uint32(a8))=uint8(ib)
a9=a8-1
if 9<uint64(aC){a8=a9
aC=fT
goto bV
}
ic=45
*_u8(a,uint32(a9))=uint8(ic)
bb=a9
goto bg
bh:dw= *_i32(a,uint32(bc)+16)
bd=dw+ae
ig= *_i32(a,uint32(b)+20)
if uint32(bd)<uint32(ig){dy=bd
dz=bc
dA=dw
goto bj
}
be=bd
goto bi
bk:base.MemoryCopy(m,dz+dA+20,bb,ae)
goto bl
bn:im=Fn13743(m,c+-48,af,0)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
io= *_i32(a,uint32(b)+16)
dD=io
goto bo
bp:iq=0
*_u8(a,uint32(b)+63)=uint8(iq)
bi=c+ -2
aE=0-cR
bW:fW=10
fX=base.I64_div_u_s(aE,fW)
ir=base.I32_wrap_i64(aE-fX*fW)|48
*_u8(a,uint32(bi))=uint8(ir)
bj=bi-1
if 9<uint64(aE){bi=bj
aE=fX
goto bW
}
is=45
*_u8(a,uint32(bj))=uint8(is)
bl=bj
goto br
bs:iw=Fn13743(m,c+-48,bn,0)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
dG= *_i32(a,uint32(b)+16)
iy= *_i32(a,uint32(dG)+16)
dH=dG
dI=iy
goto bt
bu:base.MemoryCopy(m,dH+dI+20,bl,bm)
goto bv
bN:iA=0
*_u8(a,uint32(b)+63)=uint8(iA)
bo=c+ -2
aG=0-f0
bX:f1=10
f2=base.I64_div_u_s(aG,f1)
iB=base.I32_wrap_i64(aG-f2*f1)|48
*_u8(a,uint32(bo))=uint8(iB)
bp=bo-1
if 9<uint64(aG){bo=bp
aG=f2
goto bX
}
iC=45
*_u8(a,uint32(bp))=uint8(iC)
br=bp
goto bP
bQ:dP= *_i32(a,uint32(bs)+16)
bt=dP+ag
iF= *_i32(a,uint32(b)+20)
if uint32(bt)<uint32(iF){dR=bt
dS=dP
dT=bs
goto bS
}
bu=bt
goto bR
bT:base.MemoryCopy(m,dS+dT+20,br,ag)
goto bU
bw: *_i32(a,uint32(J))=f
bv=f
goto bx
by:iP=0
*_u8(a,uint32(b)+63)=uint8(iP)
bw=c+ -2
aI=0-f5
bY:f6=10
f7=base.I64_div_u_s(aI,f6)
iQ=base.I32_wrap_i64(aI-f7*f6)|48
*_u8(a,uint32(bw))=uint8(iQ)
bx=bw-1
if 9<uint64(aI){bw=bx
aI=f7
goto bY
}
iR=45
*_u8(a,uint32(bx))=uint8(iR)
bz=bx
goto bA
bB:d2= *_i32(a,uint32(bA)+16)
bB=d2+ah
iU= *_i32(a,uint32(b)+20)
if uint32(bB)<uint32(iU){d4=bB
d5=d2
d6=bA
goto bD
}
bC=bB
goto bC
bE:base.MemoryCopy(m,d5+d6+20,bz,ah)
goto bF
bG:d8=c+ -1
bD=d7
bE=1
bZ:iY= *_i32(a,uint32(bD)+16)
ai=iY+1
iZ= *_i32(a,uint32(b)+20)
if uint32(iZ)<=uint32(ai){goto b0
}
d9=bD
b1:i3=44
*_u8(a,uint32(d9+ai+19))=uint8(i3)
bF= *_i32(a,uint32(b)+16)
*_i32(a,uint32(bF)+16)=ai
cS=int64(*_i32(a,uint32(J+bE<<2)))
if cS<0{goto b2
}
i7=0
*_u8(a,uint32(b)+63)=uint8(i7)
ea=d8
aL=cS
b3:bI=ea-1
gc=10
gd=base.I64_div_u_s(aL,gc)
i8=base.I32_wrap_i64(aL-gd*gc)|48
*_u8(a,uint32(bI))=uint8(i8)
if 9<uint64(aL){ea=bI
aL=gd
goto b3
}
bJ=bI
b4:bK=d8-bJ
eb= *_i32(a,uint32(bF)+16)
bL=bK+eb
i9= *_i32(a,uint32(b)+20)
if uint32(i9)<=uint32(bL){goto b5
}
ed=bF
ee=eb
b6:if bK!=0{goto b7
}
b8:ef= *_i32(a,uint32(b)+16)
*_i32(a,uint32(ef)+16)=bL
eg=bE+1
if eg!=I{bD=ef
bE=eg
goto bZ
}
goto bH
b0:i0=Fn13743(m,c+-48,ai,0)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
i2= *_i32(a,uint32(b)+16)
d9=i2
goto b1
b2:i4=0
*_u8(a,uint32(b)+63)=uint8(i4)
bG=c+ -2
aK=0-cS
b9:ga=10
gb=base.I64_div_u_s(aK,ga)
i5=base.I32_wrap_i64(aK-gb*ga)|48
*_u8(a,uint32(bG))=uint8(i5)
bH=bG-1
if 9<uint64(aK){bG=bH
aK=gb
goto b9
}
i6=45
*_u8(a,uint32(bH))=uint8(i6)
bJ=bH
goto b4
b5:ja=Fn13743(m,c+-48,bL,0)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
ec= *_i32(a,uint32(b)+16)
jc= *_i32(a,uint32(ec)+16)
ed=ec
ee=jc
goto b6
b7:base.MemoryCopy(m,ed+ee+20,bJ,bK)
goto b8
i:jq=Fn7576(m,d,v,c+-40)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
l=J
s=I
t=0
h=jq
goto d
q: *_i32(a,uint32(bM))=bR
goto A
C:bR=K
goto q
bJ:jh= *_i32(a,uint32(p)+16)
bP=0
bQ=jh+8
ca:ji=int32(*_u8(a,uint32(bQ)))
if ji!=0{bR=bP
goto q
}
ei=bP+1
if K!=ei{bP=ei
bQ=bQ+32
goto ca
}
goto C
cb:jf= *_i32(a,uint32(p)+16)
bN=0
bO=jf+8
cc:jg=int32(*_u8(a,uint32(bO)))
if jg!=0{bR=bN
goto q
}
eh=bN+1
if K!=eh{bN=eh
bO=bO+16
goto cc
}
goto C
bI:if K!=0{goto cb
}
*_i32(a,uint32(bM))=0
goto A
B:if uint32(N)<=uint32(aj){y=L
goto j
}
em= *_i32(a,uint32(w)+16)
if ej!=0{goto cd
}
y=em+aj<<5
goto j
bK:if uint32(N)<=uint32(x){y=L
goto j
}
jk= *_i32(a,uint32(w)+16)
bS=x
bT=jk+x<<4+8
ce:jl=int32(*_u8(a,uint32(bT)))
if jl!=0{aj=bS
goto B
}
ek=bS+1
if N!=ek{bS=ek
bT=bT+16
goto ce
}
y=L
goto j
cd:bW=em+aj<<4
goto bM
r: *_i32(a,uint32(bX))=b2
goto y
D:b2=O
goto r
aT:jw= *_i32(a,uint32(q)+16)
b0=0
b1=jw+8
cf:jx=int32(*_u8(a,uint32(b1)))
if jx!=0{b2=b0
goto r
}
eq=b0+1
if O!=eq{b0=eq
b1=b1+32
goto cf
}
goto D
cg:ju= *_i32(a,uint32(q)+16)
bY=0
bZ=ju+8
ch:jv=int32(*_u8(a,uint32(bZ)))
if jv!=0{b2=bY
goto r
}
ep=bY+1
if O!=ep{bY=ep
bZ=bZ+16
goto ch
}
goto D
aS:if O!=0{goto cg
}
*_i32(a,uint32(bX))=0
goto y
z:if uint32(Q)<=uint32(al){B=P
goto h
}
eu= *_i32(a,uint32(z)+16)
if er!=0{goto ci
}
B=eu+al<<5
goto h
aU:if uint32(Q)<=uint32(A){B=P
goto h
}
jz= *_i32(a,uint32(z)+16)
b3=A
b4=jz+A<<4+8
cj:jA=int32(*_u8(a,uint32(b4)))
if jA!=0{al=b3
goto z
}
es=b3+1
if Q!=es{b3=es
b4=b4+16
goto cj
}
B=P
goto h
ci:b7=eu+al<<4
goto aW
aX:jF=0
*_u8(a,uint32(b)+63)=uint8(jF)
b8=c+ -2
aM=0-ge
ck:gf=10
gg=base.I64_div_u_s(aM,gf)
jG=base.I32_wrap_i64(aM-gg*gf)|48
*_u8(a,uint32(b8))=uint8(jG)
b9=b8-1
if 9<uint64(aM){b8=b9
aM=gg
goto ck
}
jH=45
*_u8(a,uint32(b9))=uint8(jH)
cb=b9
goto aZ
a0:ez= *_i32(a,uint32(cc)+16)
cd=ez+an
jK= *_i32(a,uint32(b)+20)
if uint32(cd)<uint32(jK){eB=cd
eC=cc
eD=ez
goto a2
}
ce=cd
goto a1
a3:base.MemoryCopy(m,eC+eD+20,cb,an)
goto a4
aK:jT=0
*_u8(a,uint32(b)+63)=uint8(jT)
cf=c+ -2
aO=0-gj
cl:gk=10
gl=base.I64_div_u_s(aO,gk)
jU=base.I32_wrap_i64(aO-gl*gk)|48
*_u8(a,uint32(cf))=uint8(jU)
cg=cf-1
if 9<uint64(aO){cf=cg
aO=gl
goto cl
}
jV=45
*_u8(a,uint32(cg))=uint8(jV)
ci=cg
goto aM
aN:eH= *_i32(a,uint32(cj)+16)
ck=eH+ao
jY= *_i32(a,uint32(b)+20)
if uint32(ck)<uint32(jY){eJ=ck
eK=cj
eL=eH
goto aP
}
cl=ck
goto aO
aQ:base.MemoryCopy(m,eK+eL+20,ci,ao)
goto aR
ar:j5= *(*int32)(unsafe.Add(a,_consts[18]))
j6=Fn7636(m,j5,eR,o)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
j8= *_i32(a,uint32(aZ))
Fn7537(m,d,j8,o,c+-40)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
eX=j6
goto ax
as:eS= *_i32(a,uint32(cn)+16)
co=eS+ap
ka= *_i32(a,uint32(b)+28)
if uint32(co)<uint32(ka){eU=co
eV=cn
eW=eS
goto au
}
cp=co
goto at
av:base.MemoryCopy(m,eV+eW+20,o,ap)
goto aw
ay:k=v
cq=1
cm:if k==0{goto cn
}
kg=int32(*_u8(a,uint32(k)+8))
if kg!=7{at=k
goto s
}
ar= *_i32(a,uint32(k))
kh= *_i32(a,uint32(ar)+24)
if kh==0{at=k
goto s
}
eY= *_i32(a,uint32(ar)+20)
if eY==0{as=k
goto E
}
ki= *_i32(a,uint32(ar)+8)
kj= *_i32(a,uint32(ar)+16)
r=kj
eZ=eY
co:if ki&4!=0{goto cp
}
e0=r+32
kk=int32(*_u8(a,uint32(r)+8))
if kk!=12{R=r
cr=e0
goto F
}
kl= *_i32(a,uint32(r))
R=kl
cr=e0
F:e1=int32(*_u8(a,uint32(R)+8))
switch e1{case 0:goto cq
default:case 10:goto cr
}
cs=R
e4=e1
cs:if e4&255!=7{e5=cs
e6=0
goto ct
}
as=cs
E:kn= *_i32(a,uint32(as))
ko= *_i32(a,uint32(kn)+24)
e5=as
e6=ko
ct: *_i32(a,uint32(aq+cq<<2))=e6
at=e5
s:e7=cq+1
if e7!=j{k=at
cq=e7
goto cm
}
goto az
cn:at=0
goto s
cr:e3= *_i32(a,uint32(R))
km=int32(*_u8(a,uint32(e3)+16))
cs=e3+8
e4=km
goto cs
cp:R=r
cr=r+16
goto F
cq:e2=eZ-1
if e2==0{as=k
goto E
}
r=cr
eZ=e2
goto co
aA:kp=0
*_u8(a,uint32(b)+63)=uint8(kp)
ct=c+ -2
aQ=0-gp
cu:gq=10
gr=base.I64_div_u_s(aQ,gq)
kq=base.I32_wrap_i64(aQ-gr*gq)|48
*_u8(a,uint32(ct))=uint8(kq)
cu=ct-1
if 9<uint64(aQ){ct=cu
aQ=gr
goto cu
}
kr=45
*_u8(a,uint32(cu))=uint8(kr)
cw=cu
goto aC
aD:fa= *_i32(a,uint32(cx)+16)
cy=fa+au
ku= *_i32(a,uint32(b)+20)
if uint32(cy)<uint32(ku){fc=cy
fd=cx
fe=fa
goto aF
}
cz=cy
goto aE
aG:base.MemoryCopy(m,fd+fe+20,cw,au)
goto aH
aI:fg=c+ -1
cA=ff
cB=1
cv:ky= *_i32(a,uint32(cA)+16)
av=ky+1
kz= *_i32(a,uint32(b)+20)
if uint32(kz)<=uint32(av){goto cw
}
fh=cA
cx:kD=44
*_u8(a,uint32(fh+av+19))=uint8(kD)
cC= *_i32(a,uint32(b)+16)
*_i32(a,uint32(cC)+16)=av
cT=int64(*_i32(a,uint32(aq+cB<<2)))
if cT<0{goto cy
}
kH=0
*_u8(a,uint32(b)+63)=uint8(kH)
fi=fg
aT=cT
cz:cF=fi-1
gw=10
gx=base.I64_div_u_s(aT,gw)
kI=base.I32_wrap_i64(aT-gx*gw)|48
*_u8(a,uint32(cF))=uint8(kI)
if 9<uint64(aT){fi=cF
aT=gx
goto cz
}
cG=cF
cA:cH=fg-cG
fj= *_i32(a,uint32(cC)+16)
cI=cH+fj
kJ= *_i32(a,uint32(b)+20)
if uint32(kJ)<=uint32(cI){goto cB
}
fl=cC
fm=fj
cC:if cH!=0{goto cD
}
cE:fn= *_i32(a,uint32(b)+16)
*_i32(a,uint32(fn)+16)=cI
fo=cB+1
if fo!=j{cA=fn
cB=fo
goto cv
}
goto aJ
cw:kA=Fn13743(m,c+-48,av,0)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
kC= *_i32(a,uint32(b)+16)
fh=kC
goto cx
cy:kE=0
*_u8(a,uint32(b)+63)=uint8(kE)
cD=c+ -2
aS=0-cT
cF:gu=10
gv=base.I64_div_u_s(aS,gu)
kF=base.I32_wrap_i64(aS-gv*gu)|48
*_u8(a,uint32(cD))=uint8(kF)
cE=cD-1
if 9<uint64(aS){cD=cE
aS=gv
goto cF
}
kG=45
*_u8(a,uint32(cE))=uint8(kG)
cG=cE
goto cA
cB:kK=Fn13743(m,c+-48,cI,0)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
fk= *_i32(a,uint32(b)+16)
kM= *_i32(a,uint32(fk)+16)
fl=fk
fm=kM
goto cC
cD:base.MemoryCopy(m,fl+fm+20,cG,cH)
goto cE
aj:if aV!=1{goto cG
}
fv= *_i32(a,uint32(b)+24)
k1= *_i32(a,uint32(fv)+16)
k2=0
*_u8(a,uint32(fv+k1)+20)=uint8(k2)
i= *_i32(a,uint32(b)+24)
k3= *_i32(a,uint32(i)+16)
if k3!=11{ay=i
goto G
}
l7= *_i64(a,uint32(i)+20)
l8= *_i64(a,uint32(i+23))
if l7^6087017735238480760|(l8^7309475598943805754)!=0{ay=i
goto G
}
k4=int32(*_u8(a,uint32(i)+4))
if k4&64!=0{goto H
}
k5= *_i32(a,uint32(i))
fw=k5-1
*_i32(a,uint32(i))=fw
if fw!=0{goto H
}
Fn11415(m,i)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
H: *_i64(a,uint32(b)+24)=0
k7=Fn13743(m,c+-40,11,0)
a=m.M
k8=m.ExcPending
if k8!=0{goto a
}
ax= *_i32(a,uint32(b)+24)
k9= *_i32(a,uint32(ax)+16)
*_i32(a,uint32(ax)+16)=11
fx=ax+k9
l9= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(fx)+20)=l9
la= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(fx)+27)=la
ay=ax
G:lb= *_i32(a,uint32(ay)+16)
n=lb+1
lc= *_i32(a,uint32(b)+28)
if uint32(lc)<=uint32(n){goto cH
}
fy=ay
cI:lg=91
*_u8(a,uint32(fy+n+19))=uint8(lg)
az= *_i32(a,uint32(b)+24)
*_i32(a,uint32(az)+16)=n
cO= *_i32(a,uint32(b)+16)
if cO==0{goto cJ
}
aA= *_i32(a,uint32(cO)+16)
if aA==0{goto cK
}
aB=n+aA
lh= *_i32(a,uint32(b)+28)
if uint32(lh)<=uint32(aB){goto cL
}
fA=n
fB=az
cM:if aA!=0{goto cN
}
cO:fD= *_i32(a,uint32(b)+24)
*_i32(a,uint32(fD)+16)=aB
cP=aB
cQ=fD
I:S=cP+1
ll= *_i32(a,uint32(b)+28)
if uint32(ll)<=uint32(S){goto cP
}
fE=cQ
cQ:lp=93
*_u8(a,uint32(S+fE+19))=uint8(lp)
fF= *_i32(a,uint32(b)+24)
*_i32(a,uint32(fF)+16)=S
lq=0
*_u8(a,uint32(S+fF)+20)=uint8(lq)
fG=9437421
fH=8922892
fI=c+ -40
cR:lr= *_i32(a,uint32(fI))
ls=Fn7534(m,d,fG)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
lu=Fn15420(m,d,ls,fH,lr+20)
a=m.M
lv=m.ExcPending
if lv!=0{goto a
}
goto ak
cG:cJ= *_i32(a,uint32(b)+16)
kO= *_i32(a,uint32(cJ)+16)
if kO!=0{goto cS
}
fr=cJ
cT:cM= *_i32(a,uint32(b)+24)
if cM!=0{goto cU
}
cN=fr
cV:kU= *_i32(a,uint32(cN)+16)
kV=0
*_u8(a,uint32(cN+kU)+20)=uint8(kV)
cW:kW= *_i32(a,uint32(b)+24)
fu=8856155
kX=Fn7534(m,d,fu)
a=m.M
kY=m.ExcPending
if kY!=0{goto a
}
kZ=Fn15420(m,d,kX,8923672,kW+20)
a=m.M
k0=m.ExcPending
if k0!=0{goto a
}
fG=fu
fH=8872998
fI=c+ -48
goto cR
cS:cK=0
cL=cJ
cX:fp=cK+cL+20
kP=int32(*_u8(a,uint32(fp)))
if kP==44{goto cY
}
aw=cL
cZ:fq=cK+1
kS= *_i32(a,uint32(aw)+16)
if uint32(fq)<uint32(kS){cK=fq
cL=aw
goto cX
}
fr=aw
goto cT
cY:kQ=32
*_u8(a,uint32(fp))=uint8(kQ)
kR= *_i32(a,uint32(b)+16)
aw=kR
goto cZ
cU:kT= *_i32(a,uint32(cM)+16)
fs=0
*_u8(a,uint32(cM+kT)+20)=uint8(fs)
ft= *_i32(a,uint32(b)+16)
if ft==fs{goto cW
}
cN=ft
goto cV
cH:ld=Fn13743(m,c+-40,n,0)
a=m.M
le=m.ExcPending
if le!=0{goto a
}
lf= *_i32(a,uint32(b)+24)
fy=lf
goto cI
cJ:cP=n
cQ=az
goto I
cK:cP=n
cQ=az
goto I
cL:li=Fn13743(m,c+-40,aB,0)
a=m.M
lj=m.ExcPending
if lj!=0{goto a
}
fz= *_i32(a,uint32(b)+24)
lk= *_i32(a,uint32(fz)+16)
fA=lk
fB=fz
goto cM
cN:fC=20
base.MemoryCopy(m,fA+fB+fC,cO+fC,aA)
goto cO
cP:lm=Fn13743(m,c+-40,S,0)
a=m.M
ln=m.ExcPending
if ln!=0{goto a
}
lo= *_i32(a,uint32(b)+24)
fE=lo
goto cQ
al:lw=int32(*_u8(a,uint32(T)+4))
if lw&64!=0{goto J
}
lx= *_i32(a,uint32(T))
fJ=lx-1
*_i32(a,uint32(T))=fJ
if fJ!=0{goto J
}
Fn11415(m,T)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
J: *_i32(a,uint32(b)+24)=0
goto am
an:lz=int32(*_u8(a,uint32(U)+4))
if lz&64!=0{goto K
}
lA= *_i32(a,uint32(U))
fL=lA-1
*_i32(a,uint32(U))=fL
if fL!=0{goto K
}
Fn11415(m,U)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
K: *_i32(a,uint32(b)+16)=0
goto ao
ap:lC= *_i32(a,uint32(h)+8)
lD=Fn7534(m,d,lC)
a=m.M
lE=m.ExcPending
if lE!=0{goto a
}
fM=lD
goto aq
Q: *_i64(a,uint32(b)+32)=0
if aV==1{goto c0
}
fN=8856155
c1:Fn7537(m,d,fN,8423907,b+32)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
lJ= *_i32(a,uint32(b)+32)
lK=Fn7534(m,d,8991167)
a=m.M
lL=m.ExcPending
if lL!=0{goto a
}
lM=Fn15420(m,d,lK,8922776,lJ+20)
a=m.M
lN=m.ExcPending
if lN!=0{goto a
}
V= *_i32(a,uint32(b)+32)
if V==0{goto c
}
lO=int32(*_u8(a,uint32(V)+4))
if lO&64!=0{goto c
}
lP= *_i32(a,uint32(V))
fO=lP-1
*_i32(a,uint32(V))=fO
if fO!=0{goto c
}
Fn11415(m,V)
a=m.M
lQ=m.ExcPending
if lQ!=0{goto a
}
goto c
c0:fN=9437421
goto c1
}
func Fn7744(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cE,gV,b,I,cF,gW,au,gX,av,gY,gZ,g0,cG,aw,g1,J int32
var cH,K,ax,cI,ay,g2,az,g3,g4,cJ,g5,cK,cL,cM,cN,g6 int32
var g7,cO,cP,L,aA,cQ,aB,g8,aC,g9,ha,cR,hb,cS,aD,cT int32
var cU,N,hc,hd,he,hf,cV,hg,aE,cW,aF,hh,aG,hi,hj,cX int32
var hk,cY,cZ,c0,O,c1,c2,aH,p,hl,hm,hn,c3,ho,c4,c5 int32
var c6,c7,hp,aI,hq,hr,hs,c8,ht,c9,da,hu,aJ,hv,db,dc int32
var hw,aK,dd,c,P,hx,Q,de,aL,hy,aM,hz,hA,df,hB,aN int32
var dg,dh,hC,di,hD,dj,aO,hE,aP,dk,R,aQ,aR,hF,dl,aS int32
var dm,hG,hH,dn,hI,do,dp,aT,dq,dr,ds,dt,S,du,dv,aU int32
var hJ,aV,hK,aW,hL,hM,hN,dw,aX,hO,aY,dx,aZ,hP,a0,hQ int32
var hR,dy,hS,T,dz,dA,dB,hT,hU,dC,dD,a1,q,hV,hW,hX int32
var dE,hY,dF,dG,dH,hZ,a2,h0,h1,h2,dI,h3,dJ,dK,h4,a3 int32
var a4,dL,h5,h6,dM,U,r,h7,h8,dN,V,dO,a5,h9,a6,ia int32
var ib,dP,ic,dQ,dR,dS,dT,W,dU,a7,id,a8,ie,a9,ig,ih int32
var ii,dV,ba,ij,bb,dW,bc,ik,bd,il,im,dX,in,X,dY,dZ int32
var d0,io,ip,d1,d2,be,s,iq,ir,is,d3,it,d4,d5,d6,iu int32
var bf,iv,iw,ix,d7,iy,d8,d9,iz,bg,bh,ea,iA,iB,eb,t int32
var Y,iC,iD,iE,bi,iF,bj,iG,iH,iI,u,ec,iJ,ed,ee,bk int32
var bl,iK,iL,iM,ef,iN,eg,eh,ei,Z,ej,bm,iO,bn,iP,bo int32
var iQ,iR,iS,ek,bp,iT,el,em,en,eo,iU,ep,eq,iV,aa,er int32
var es,iW,g,iX,h,i,et,bq,iY,br,iZ,i0,eu,i1,ev,ew int32
var ex,ey,i2,i3,ez,bs,i4,bt,i5,i6,eA,i7,eB,bu,eC,ab int32
var eD,j,i8,i9,ja,jb,eE,jc,eF,eG,bv,v,jd,je,jf,eH int32
var jg,eI,eJ,eK,bw,ac,jh,ji,jj,eL,jk,eM,eN,eO,eP,jl int32
var eQ,eR,jm,eS,ad,bx,eT,by,jn,bz,jo,jp,eU,jq,eV,bA int32
var eW,eX,ae,jr,js,jt,ju,eY,jv,e,jw,bB,w,jx,jy,bC int32
var bD,jz,eZ,jA,bE,bF,jB,e0,bG,k,x,y,l,jC,e1,jD int32
var bH,bI,jE,e2,jF,bJ,bK,jG,e3,af,e4,n,bL,jH,e5,bM int32
var ag,bN,e6,bO,jI,bP,jJ,jK,e7,jL,e8,bQ,e9,fa,ah,jM int32
var jN,jO,jP,fb,jQ,bR,fc,bS,jR,bT,jS,jT,fd,jU,fe,ff int32
var fg,z,fh,fi,bU,bV,jV,jW,jX,fj,jY,fk,fl,fm,fn,fo int32
var jZ,fp,fq,j0,bW,j1,bX,j2,bY,j3,j4,j5,A,fr,j6,fs int32
var ft,bZ,ai,j7,j8,j9,fu,ka,fv,fw,fx,aj,kb,kc,kd,ke int32
var fy,kf,fz,b0,fA,b1,kg,b2,kh,ki,fB,kj,fC,fD,fE,kk int32
var b3,fF,b4,kl,b5,km,kn,fG,ko,ak,fH,fI,fJ,kp,kq,fK int32
var fL,b6,B,kr,ks,kt,fM,ku,fN,fO,fP,C,kv,kw,kx,ky int32
var fQ,kz,fR,o,kA,kB,kC,fS,kD,fT,fU,kE,D,kF,fV,al int32
var b7,fW,kG,b8,am,b9,kH,ca,kI,kJ,fX,kK,cb,fY,fZ,f0 int32
var f1,f2,f3,cc,kL,cd,kM,kN,kO,E,f4,kP,f5,kQ,f6,ce int32
var F,kR,kS,kT,f7,kU,f8,f9,ga,cf,kV,kW,kX,gb,kY,gc int32
var gd,kZ,ge,k0,an,gf,k1,k2,gg,ao,k3,gh,cg,ap,ch,gi int32
var ci,k4,cj,k5,k6,gj,k7,ck,gk,gl,gm,gn,cl,k8,gp,gq int32
var cm,k9,cn,la,lb,lc,f,gr,ld,co,gs,cp,cq,aq,le,lf int32
var lg,gt,lh,gu,gv,gw,ar,li,lj,lk,ll,gx,lm,cr,ln,lo int32
var lp,gy,lq,gz,gA,as,gB,gC,cs,G,lr,ls,lt,gD,lu,gE int32
var gF,gG,ct,lv,lw,lx,gH,ly,gI,gJ,lz,lA,gK,cu,at,cv int32
var gL,cw,lB,cx,lC,lD,gM,lE,gN,gO,cy,gP,gQ,cz,lF,gR int32
var gS,cA,lG,cB,lH,lI,lJ,gT,cC,lK,d,lL,H,lM,lN,gU int32
var lO,cD,lP,lQ int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gY,g3,g9,hd,hi,hm,hr,hz,hG,hL,hQ,hW,h1,ia,ig,il
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ir,iw,iG,iL,iQ,iZ,i5,i9,je,ji,jo,js,jJ,jN,jS,jW
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=j3,j8,kc,kh,km,ks,kw,kB,kI,kM,kS,kW,k5,la,lf,lj
_,_,_,_,_=lo,ls,lw,lC,lH
cE=0
gV=m.G0
b=gV-16
m.G0=b
*_i64(a,uint32(b)+8)=0
if cE<l2{goto B
}
C:g7= *_i32(a,uint32(l0))
switch g7{case 0:goto D
case 1:goto E
case 2:goto F
case 3,4,5:goto G
default:}
c:H= *_i32(a,uint32(b)+8)
if H==0{goto g
}
lM=int32(*_u8(a,uint32(H)+4))
if lM&64!=0{goto g
}
lN= *_i32(a,uint32(H))
gU=lN-1
*_i32(a,uint32(H))=gU
if gU!=0{goto g
}
Fn11415(m,H)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
g:cD= *_i32(a,uint32(l1))
if cD!=0{goto H
}
I:m.G0=b+16
return
B:I=cE
cF=l2
J:if I==0{goto K
}
gW= *_i32(a,uint32(I)+16)
au=gW+1
gX= *_i32(a,uint32(b)+12)
if uint32(au)<uint32(gX){cG=I
aw=au
goto L
}
av=au
M:gY=Fn13743(m,b+8,av,0)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
g0= *_i32(a,uint32(b)+8)
cG=g0
aw=av
L:g1=32
*_u8(a,uint32(cG+aw+19))=uint8(g1)
J= *_i32(a,uint32(b)+8)
*_i32(a,uint32(J)+16)=aw
cH=cF-1
if cH!=0{I=J
cF=cH
goto J
}
K= *_i32(a,uint32(J)+16)
ax= *_i32(a,uint32(l1))
if ax!=0{goto N
}
az=K
O:g3=Fn13743(m,l1,az,0)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
cJ= *_i32(a,uint32(l1))
g5= *_i32(a,uint32(cJ)+16)
cK=az
cL=cJ
cM=g5
P:if K!=0{goto Q
}
R:g6= *_i32(a,uint32(l1))
*_i32(a,uint32(g6)+16)=cK
goto C
K:av=1
goto M
a:return
N:cI= *_i32(a,uint32(ax)+16)
ay=cI+K
g2= *_i32(a,uint32(l1)+4)
if uint32(ay)<uint32(g2){cK=ay
cL=ax
cM=cI
goto P
}
az=ay
goto O
Q:cN=20
base.MemoryCopy(m,cL+cM+cN,J+cN,K)
goto R
b:lL= *_i32(a,uint32(l1))
*_i32(a,uint32(lL)+16)=d
goto c
G:el= *_i32(a,uint32(l0)+28)
if el==0{goto m
}
em= *_i32(a,uint32(el))
if base.B2i32(em!=300)&base.B2i32(em!=7)!=0{goto m
}
en= *_i32(a,uint32(l0)+20)
if en==0{goto d
}
eo=Fn13251(m,en,8922850,51)
a=m.M
if eo==0{goto h
}
iU= *_i32(a,uint32(eo))
ep= *_i32(a,uint32(iU)+28)
if ep==0{goto h
}
eq=Fn13251(m,ep,8922807,42)
a=m.M
if eq==0{goto h
}
iV= *_i32(a,uint32(eq))
aa= *_i32(a,uint32(iV)+4)
er=91
es=Fn37989(m,aa,er)
a=m.M
iW=int32(*_u8(a,uint32(es)))
if iW==er{goto S
}
g=0
T:if g==0{goto U
}
h=g-aa
V:i= *_i32(a,uint32(l1))
if h==0{goto W
}
if i!=0{goto X
}
bt=h
Y:i5=Fn13743(m,l1,bt,0)
a=m.M
i6=m.ExcPending
if i6!=0{goto a
}
eA= *_i32(a,uint32(l1))
i7= *_i32(a,uint32(eA)+16)
eB=eA
bu=bt
eC=i7
Z:if h==0{ab=bu
goto n
}
base.MemoryCopy(m,eB+eC+20,aa,h)
ab=bu
n:eD= *_i32(a,uint32(l1))
*_i32(a,uint32(eD)+16)=ab
j=ab+1
i8= *_i32(a,uint32(l1)+4)
if uint32(i8)<=uint32(j){goto aa
}
eE=eD
ab:jc=32
*_u8(a,uint32(j+eE+19))=uint8(jc)
eF= *_i32(a,uint32(l1))
*_i32(a,uint32(eF)+16)=j
eG= *_i32(a,uint32(l0)+8)
bv=Fn37997(m,eG)
a=m.M
v=bv+j
jd= *_i32(a,uint32(l1)+4)
if uint32(jd)<=uint32(v){goto ac
}
eI=j
eJ=eF
ad:if bv!=0{goto ae
}
af:eK= *_i32(a,uint32(l1))
*_i32(a,uint32(eK)+16)=v
if g==0{goto c
}
bw=Fn37997(m,g)
a=m.M
ac=bw+v
jh= *_i32(a,uint32(l1)+4)
if uint32(jh)<=uint32(ac){goto ag
}
eM=eK
eN=v
ah:if bw==0{d=ac
goto b
}
base.MemoryCopy(m,eM+eN+20,g,bw)
d=ac
goto b
F:bb= *_i32(a,uint32(l1))
if bb==0{goto ai
}
dW= *_i32(a,uint32(bb)+16)
bc=dW+6
ik= *_i32(a,uint32(l1)+4)
if uint32(bc)<uint32(ik){X=bc
dY=bb
dZ=dW
goto aj
}
bd=bc
ak:il=Fn13743(m,l1,bd,0)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
dX= *_i32(a,uint32(l1))
in= *_i32(a,uint32(dX)+16)
X=bd
dY=dX
dZ=in
aj:d0=dY+dZ
io=int32(*(*uint16)(unsafe.Add(a,_consts[21])))
*_u16(a,uint32(d0)+24)=uint16(io)
ip= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(d0)+20)=ip
d1= *_i32(a,uint32(l1))
*_i32(a,uint32(d1)+16)=X
d2= *_i32(a,uint32(l0)+8)
be=Fn37997(m,d2)
a=m.M
s=be+X
iq= *_i32(a,uint32(l1)+4)
if uint32(iq)<=uint32(s){goto al
}
d4=d1
d5=X
am:if be!=0{goto an
}
ao:d6= *_i32(a,uint32(l1))
*_i32(a,uint32(d6)+16)=s
iu= *_i32(a,uint32(l0)+16)
if iu==0{goto c
}
bf=s+2
iv= *_i32(a,uint32(l1)+4)
if uint32(iv)<=uint32(bf){goto ap
}
d8=d6
d9=s
aq:iz=31520
*_u16(a,uint32(d8+d9)+20)=uint16(iz)
bg= *_i32(a,uint32(l1))
*_i32(a,uint32(bg)+16)=bf
bh= *_i32(a,uint32(l0)+16)
ea= *_i32(a,uint32(bh)+20)
if ea==0{bm=bg
goto o
}
iA= *_i32(a,uint32(bh)+8)
iB= *_i32(a,uint32(bh)+16)
eb=ea
t=bg
Y=iB
ar:iC=int32(*_u8(a,uint32(Y+8)))
if iC!=0{goto as
}
Z=t
at:ej=eb-1
if ej!=0{eb=ej
t=Z
Y=Y+(32-iA<<2&16)
goto ar
}
if Z!=0{bm=Z
goto o
}
bo=1
au:iQ=Fn13743(m,l1,bo,0)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
iS= *_i32(a,uint32(l1))
ek=iS
bp=bo
av:iT=125
*_u8(a,uint32(ek+bp+19))=uint8(iT)
d=bp
goto b
E:aY= *_i32(a,uint32(l1))
if aY==0{goto aw
}
dx= *_i32(a,uint32(aY)+16)
aZ=dx+5
hP= *_i32(a,uint32(l1)+4)
if uint32(aZ)<uint32(hP){T=aZ
dz=aY
dA=dx
goto ax
}
a0=aZ
ay:hQ=Fn13743(m,l1,a0,0)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
dy= *_i32(a,uint32(l1))
hS= *_i32(a,uint32(dy)+16)
T=a0
dz=dy
dA=hS
ax:dB=dz+dA
hT=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
*_u8(a,uint32(dB)+24)=uint8(hT)
hU= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(dB)+20)=hU
dC= *_i32(a,uint32(l1))
*_i32(a,uint32(dC)+16)=T
dD= *_i32(a,uint32(l0)+8)
a1=Fn37997(m,dD)
a=m.M
q=a1+T
hV= *_i32(a,uint32(l1)+4)
if uint32(hV)<=uint32(q){goto az
}
dF=dC
dG=T
aA:if a1!=0{goto aB
}
aC:dH= *_i32(a,uint32(l1))
*_i32(a,uint32(dH)+16)=q
hZ= *_i32(a,uint32(l0)+16)
if hZ==0{goto c
}
a2=q+2
h0= *_i32(a,uint32(l1)+4)
if uint32(h0)<=uint32(a2){goto aD
}
dJ=dH
dK=q
aE:h4=31520
*_u16(a,uint32(dJ+dK)+20)=uint16(h4)
a3= *_i32(a,uint32(l1))
*_i32(a,uint32(a3)+16)=a2
a4= *_i32(a,uint32(l0)+16)
dL= *_i32(a,uint32(a4)+20)
if dL==0{a7=a3
goto p
}
h5= *_i32(a,uint32(a4)+8)
h6= *_i32(a,uint32(a4)+16)
dM=dL
U=h6
r=a3
aF:h7=int32(*_u8(a,uint32(U+8)))
if h7!=0{goto aG
}
W=r
aH:dU=dM-1
if dU!=0{dM=dU
U=U+(32-h5<<2&16)
r=W
goto aF
}
if W!=0{a7=W
goto p
}
a9=1
aI:ig=Fn13743(m,l1,a9,0)
a=m.M
ih=m.ExcPending
if ih!=0{goto a
}
ii= *_i32(a,uint32(l1))
dV=ii
ba=a9
aJ:ij=125
*_u8(a,uint32(dV+ba+19))=uint8(ij)
d=ba
goto b
D:cO= *_i32(a,uint32(l0)+28)
if cO!=0{goto aK
}
aE= *_i32(a,uint32(l1))
if aE==0{goto aL
}
cW= *_i32(a,uint32(aE)+16)
aF=cW+8
hh= *_i32(a,uint32(l1)+4)
if uint32(aF)<uint32(hh){cY=aF
cZ=aE
c0=cW
goto aM
}
aG=aF
aN:hi=Fn13743(m,l1,aG,0)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
cX= *_i32(a,uint32(l1))
hk= *_i32(a,uint32(cX)+16)
cY=aG
cZ=cX
c0=hk
aM: *_i64(a,uint32(cZ+c0)+20)=2334395648272068193
O=cY
aO:c1= *_i32(a,uint32(l1))
*_i32(a,uint32(c1)+16)=O
c2= *_i32(a,uint32(l0)+8)
aH=Fn37997(m,c2)
a=m.M
p=O+aH
hl= *_i32(a,uint32(l1)+4)
if uint32(hl)<=uint32(p){goto aP
}
c4=c1
c5=O
aQ:if aH!=0{goto aR
}
aS:c6= *_i32(a,uint32(l1))
*_i32(a,uint32(c6)+16)=p
c7= *_i32(a,uint32(l0)+24)
if c7==0{goto c
}
hp= *_i32(a,uint32(c7))
if hp==0{goto c
}
aI=p+2
hq= *_i32(a,uint32(l1)+4)
if uint32(hq)<=uint32(aI){goto aT
}
c9=p
da=c6
aU:hu=31520
*_u16(a,uint32(c9+da)+20)=uint16(hu)
aJ= *_i32(a,uint32(l1))
*_i32(a,uint32(aJ)+16)=aI
hv= *_i32(a,uint32(l0)+24)
db= *_i32(a,uint32(hv))
dc= *_i32(a,uint32(db)+20)
if dc==0{aU=aJ
goto q
}
hw= *_i32(a,uint32(db)+16)
aK=1
dd=dc<<5
c=aJ
P=hw+24
aV:hx=int32(*_u8(a,uint32(P-16)))
if hx!=0{goto aW
}
dt=aK
S=c
aX:du=32
dv=dd-du
if dv!=0{aK=dt
dd=dv
c=S
P=P+du
goto aV
}
if S!=0{aU=S
goto q
}
aW=1
aY:hL=Fn13743(m,l1,aW,0)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
hN= *_i32(a,uint32(l1))
dw=hN
aX=aW
aZ:hO=125
*_u8(a,uint32(dw+aX+19))=uint8(hO)
d=aX
goto b
aK:cP= *_i32(a,uint32(cO)+4)
L=Fn37997(m,cP)
a=m.M
aA= *_i32(a,uint32(l1))
if aA!=0{goto a0
}
aC=L
a1:g9=Fn13743(m,l1,aC,0)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
cR= *_i32(a,uint32(l1))
hb= *_i32(a,uint32(cR)+16)
cS=hb
aD=aC
cT=cR
a2:if L!=0{goto a3
}
a4:cU= *_i32(a,uint32(l1))
*_i32(a,uint32(cU)+16)=aD
N=aD+1
hc= *_i32(a,uint32(l1)+4)
if uint32(hc)<=uint32(N){goto a5
}
cV=cU
a6:hg=32
*_u8(a,uint32(N+cV+19))=uint8(hg)
O=N
goto aO
a0:cQ= *_i32(a,uint32(aA)+16)
aB=cQ+L
g8= *_i32(a,uint32(l1)+4)
if uint32(aB)<uint32(g8){cS=cQ
aD=aB
cT=aA
goto a2
}
aC=aB
goto a1
a3:base.MemoryCopy(m,cS+cT+20,cP,L)
goto a4
a5:hd=Fn13743(m,l1,N,0)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
hf= *_i32(a,uint32(l1))
cV=hf
goto a6
aL:aG=8
goto aN
aP:hm=Fn13743(m,l1,p,0)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
c3= *_i32(a,uint32(l1))
ho= *_i32(a,uint32(c3)+16)
c4=c3
c5=ho
goto aQ
aR:base.MemoryCopy(m,c4+c5+20,c2,aH)
goto aS
aT:hr=Fn13743(m,l1,aI,0)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
c8= *_i32(a,uint32(l1))
ht= *_i32(a,uint32(c8)+16)
c9=ht
da=c8
goto aU
q:hJ= *_i32(a,uint32(aU)+16)
aV=hJ+1
hK= *_i32(a,uint32(l1)+4)
if uint32(aV)<uint32(hK){dw=aU
aX=aV
goto aZ
}
aW=aV
goto aY
aW:Q= *_i32(a,uint32(P))
if aK&1==0{goto a7
}
dj=Q+20
aO= *_i32(a,uint32(Q)+16)
if c==0{goto a8
}
hE= *_i32(a,uint32(c)+16)
aP=hE
dk=c
R=aO
aQ=dj
a9:aR=aP+R
hF= *_i32(a,uint32(l1)+4)
if uint32(aR)<uint32(hF){do=aP
dp=dk
aT=R
dq=aR
dr=aQ
goto ba
}
dl=R
aS=aR
dm=aQ
bb:hG=Fn13743(m,l1,aS,0)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
dn= *_i32(a,uint32(l1))
hI= *_i32(a,uint32(dn)+16)
do=hI
dp=dn
aT=dl
dq=aS
dr=dm
ba:if aT!=0{goto bc
}
bd:ds= *_i32(a,uint32(l1))
*_i32(a,uint32(ds)+16)=dq
dt=0
S=ds
goto aX
a7:if c==0{goto be
}
de= *_i32(a,uint32(c)+16)
aL=de+2
hy= *_i32(a,uint32(l1)+4)
if uint32(aL)<uint32(hy){aN=aL
dg=c
dh=de
goto bf
}
aM=aL
bg:hz=Fn13743(m,l1,aM,0)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
df= *_i32(a,uint32(l1))
hB= *_i32(a,uint32(df)+16)
aN=aM
dg=df
dh=hB
bf:hC=8236
*_u16(a,uint32(dg+dh)+20)=uint16(hC)
di= *_i32(a,uint32(l1))
*_i32(a,uint32(di)+16)=aN
hD= *_i32(a,uint32(Q)+16)
aP=aN
dk=di
R=hD
aQ=Q+20
goto a9
be:aM=2
goto bg
a8:dl=aO
aS=aO
dm=dj
goto bb
bc:base.MemoryCopy(m,do+dp+20,dr,aT)
goto bd
aw:a0=5
goto ay
az:hW=Fn13743(m,l1,q,0)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
dE= *_i32(a,uint32(l1))
hY= *_i32(a,uint32(dE)+16)
dF=dE
dG=hY
goto aA
aB:base.MemoryCopy(m,dF+dG+20,dD,a1)
goto aC
aD:h1=Fn13743(m,l1,a2,0)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
dI= *_i32(a,uint32(l1))
h3= *_i32(a,uint32(dI)+16)
dJ=dI
dK=h3
goto aE
p:id= *_i32(a,uint32(a7)+16)
a8=id+1
ie= *_i32(a,uint32(l1)+4)
if uint32(a8)<uint32(ie){dV=a7
ba=a8
goto aJ
}
a9=a8
goto aI
aG:h8= *_i32(a,uint32(U))
dN= *_i32(a,uint32(h8)+8)
V=Fn37997(m,dN)
a=m.M
if r!=0{goto bh
}
a6=V
bi:ia=Fn13743(m,l1,a6,0)
a=m.M
ib=m.ExcPending
if ib!=0{goto a
}
dP= *_i32(a,uint32(l1))
ic= *_i32(a,uint32(dP)+16)
dQ=a6
dR=dP
dS=ic
bj:if V!=0{goto bk
}
bl:dT= *_i32(a,uint32(l1))
*_i32(a,uint32(dT)+16)=dQ
W=dT
goto aH
bh:dO= *_i32(a,uint32(r)+16)
a5=dO+V
h9= *_i32(a,uint32(l1)+4)
if uint32(a5)<uint32(h9){dQ=a5
dR=r
dS=dO
goto bj
}
a6=a5
goto bi
bk:base.MemoryCopy(m,dR+dS+20,dN,V)
goto bl
ai:bd=6
goto ak
al:ir=Fn13743(m,l1,s,0)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
d3= *_i32(a,uint32(l1))
it= *_i32(a,uint32(d3)+16)
d4=d3
d5=it
goto am
an:base.MemoryCopy(m,d4+d5+20,d2,be)
goto ao
ap:iw=Fn13743(m,l1,bf,0)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
d7= *_i32(a,uint32(l1))
iy= *_i32(a,uint32(d7)+16)
d8=d7
d9=iy
goto aq
o:iO= *_i32(a,uint32(bm)+16)
bn=iO+1
iP= *_i32(a,uint32(l1)+4)
if uint32(bn)<uint32(iP){ek=bm
bp=bn
goto av
}
bo=bn
goto au
as:iD= *_i32(a,uint32(Y))
if t==0{goto bm
}
iE= *_i32(a,uint32(t)+16)
bi=iE+1
iF= *_i32(a,uint32(l1)+4)
if uint32(bi)<uint32(iF){u=bi
ec=t
goto bn
}
bj=bi
bo:iG=Fn13743(m,l1,bj,0)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
iI= *_i32(a,uint32(l1))
u=bj
ec=iI
bn:iJ=44
*_u8(a,uint32(u+ec+19))=uint8(iJ)
ed= *_i32(a,uint32(l1))
*_i32(a,uint32(ed)+16)=u
ee= *_i32(a,uint32(iD)+8)
bk=Fn37997(m,ee)
a=m.M
bl=bk+u
iK= *_i32(a,uint32(l1)+4)
if uint32(iK)<=uint32(bl){goto bp
}
eg=u
eh=ed
bq:if bk!=0{goto br
}
bs:ei= *_i32(a,uint32(l1))
*_i32(a,uint32(ei)+16)=bl
Z=ei
goto at
bm:bj=1
goto bo
bp:iL=Fn13743(m,l1,bl,0)
a=m.M
iM=m.ExcPending
if iM!=0{goto a
}
ef= *_i32(a,uint32(l1))
iN= *_i32(a,uint32(ef)+16)
eg=iN
eh=ef
goto bq
br:base.MemoryCopy(m,eg+eh+20,ee,bk)
goto bs
m:b3= *_i32(a,uint32(l1))
if b3==0{goto bt
}
fF= *_i32(a,uint32(b3)+16)
b4=fF+7
kl= *_i32(a,uint32(l1)+4)
if uint32(b4)<uint32(kl){ak=b4
fH=b3
fI=fF
goto bu
}
b5=b4
bv:km=Fn13743(m,l1,b5,0)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
fG= *_i32(a,uint32(l1))
ko= *_i32(a,uint32(fG)+16)
ak=b5
fH=fG
fI=ko
bu:fJ=fH+fI
kp= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(fJ)+23)=kp
kq= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(fJ)+20)=kq
fK= *_i32(a,uint32(l1))
*_i32(a,uint32(fK)+16)=ak
fL= *_i32(a,uint32(l0)+8)
b6=Fn37997(m,fL)
a=m.M
B=b6+ak
kr= *_i32(a,uint32(l1)+4)
if uint32(kr)<=uint32(B){goto bw
}
fN=ak
fO=fK
bx:if b6!=0{goto by
}
bz:fP= *_i32(a,uint32(l1))
*_i32(a,uint32(fP)+16)=B
C=B+1
kv= *_i32(a,uint32(l1)+4)
if uint32(kv)<=uint32(C){goto bA
}
fQ=fP
bB:kz=32
*_u8(a,uint32(fQ+C+19))=uint8(kz)
fR= *_i32(a,uint32(l1))
*_i32(a,uint32(fR)+16)=C
o=B+3
kA= *_i32(a,uint32(l1)+4)
if uint32(kA)<=uint32(o){goto bC
}
fT=C
fU=fR
bD:kE=2683
*_u16(a,uint32(fT+fU)+20)=uint16(kE)
D= *_i32(a,uint32(l1))
*_i32(a,uint32(D)+16)=o
kF= *_i32(a,uint32(l0))
if kF&-2!=4{goto i
}
fV= *_i32(a,uint32(l0)+28)
if fV==0{goto i
}
al=fV
bE:if al==0{goto i
}
b7= *_i32(a,uint32(al)+16)
if b7==0{goto r
}
fW= *_i32(a,uint32(b7)+28)
if al==fW{goto r
}
kG= *_i32(a,uint32(b7))
if 2<uint32(kG){al=fW
goto bE
}
r:b8= *_i32(a,uint32(b)+8)
if b8!=0{goto bF
}
if D!=0{f2=o
f3=D
goto s
}
cd=1
bG:kM=Fn13743(m,l1,cd,0)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
kO= *_i32(a,uint32(l1))
E=cd
f4=kO
bH:kP=32
*_u8(a,uint32(E+f4+19))=uint8(kP)
f5= *_i32(a,uint32(l1))
*_i32(a,uint32(f5)+16)=E
kQ= *_i32(a,uint32(l0)+28)
f6= *_i32(a,uint32(kQ)+4)
ce=Fn37997(m,f6)
a=m.M
F=ce+E
kR= *_i32(a,uint32(l1)+4)
if uint32(kR)<=uint32(F){goto bI
}
f8=E
f9=f5
bJ:if ce!=0{goto bK
}
bL:ga= *_i32(a,uint32(l1))
*_i32(a,uint32(ga)+16)=F
cf=F+4
kV= *_i32(a,uint32(l1)+4)
if uint32(kV)<=uint32(cf){goto bM
}
gc=ga
gd=F
bN: *_i32(a,uint32(gc+gd)+20)=171663136
kZ= *_i32(a,uint32(l1))
*_i32(a,uint32(kZ)+16)=cf
i:ge= *_i32(a,uint32(l0)+32)
if ge!=0{goto bO
}
bP:an= *_i32(a,uint32(l0)+20)
if an==0{goto t
}
gf= *_i32(a,uint32(an)+20)
if gf==0{goto t
}
k1= *_i32(a,uint32(an)+8)
k2= *_i32(a,uint32(an)+16)
gg=gf
ao=k2
bQ:k3=int32(*_u8(a,uint32(ao+8)))
if k3!=0{goto bR
}
bS:gK=gg-1
if gK!=0{gg=gK
ao=ao+(32-k1<<2&16)
goto bQ
}
t:cu= *_i32(a,uint32(b)+8)
if cu!=0{goto bT
}
cz= *_i32(a,uint32(l1))
if cz==0{goto bU
}
lF= *_i32(a,uint32(cz)+16)
gR=lF
gS=cz
bV:cA=gR+1
lG= *_i32(a,uint32(l1)+4)
if uint32(cA)<uint32(lG){gT=gS
cC=cA
goto bW
}
cB=cA
bX:lH=Fn13743(m,l1,cB,0)
a=m.M
lI=m.ExcPending
if lI!=0{goto a
}
lJ= *_i32(a,uint32(l1))
gT=lJ
cC=cB
bW:lK=125
*_u8(a,uint32(gT+cC+19))=uint8(lK)
d=cC
goto b
j:fh= *_i32(a,uint32(l1))
*_i32(a,uint32(fh)+16)=z
fi= *_i32(a,uint32(l0)+8)
bU=Fn37997(m,fi)
a=m.M
bV=z+bU
jV= *_i32(a,uint32(l1)+4)
if uint32(jV)<=uint32(bV){goto bY
}
fk=fh
fl=z
bZ:if bU!=0{goto b0
}
b1:fm= *_i32(a,uint32(l1))
*_i32(a,uint32(fm)+16)=bV
fn= *_i32(a,uint32(l0)+20)
if fn==0{b0=fm
goto u
}
fo=Fn13251(m,fn,8872915,49)
a=m.M
if fo==0{goto k
}
jZ= *_i32(a,uint32(fo))
fp= *_i32(a,uint32(jZ)+28)
if fp==0{goto k
}
fq=Fn13251(m,fp,8923639,42)
a=m.M
if fq==0{goto k
}
j0= *_i32(a,uint32(fq))
bW= *_i32(a,uint32(l1))
if bW==0{goto b2
}
j1= *_i32(a,uint32(bW)+16)
bX=j1+1
j2= *_i32(a,uint32(l1)+4)
if uint32(bX)<uint32(j2){A=bX
fr=bW
goto b3
}
bY=bX
b4:j3=Fn13743(m,l1,bY,0)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
j5= *_i32(a,uint32(l1))
A=bY
fr=j5
b3:j6=91
*_u8(a,uint32(A+fr+19))=uint8(j6)
fs= *_i32(a,uint32(l1))
*_i32(a,uint32(fs)+16)=A
ft= *_i32(a,uint32(j0)+4)
bZ=Fn37997(m,ft)
a=m.M
ai=bZ+A
j7= *_i32(a,uint32(l1)+4)
if uint32(j7)<=uint32(ai){goto b5
}
fv=fs
fw=A
b6:if bZ!=0{goto b7
}
b8:fx= *_i32(a,uint32(l1))
*_i32(a,uint32(fx)+16)=ai
aj=ai+1
kb= *_i32(a,uint32(l1)+4)
if uint32(kb)<=uint32(aj){goto b9
}
fy=fx
ca:kf=93
*_u8(a,uint32(fy+aj+19))=uint8(kf)
d=aj
goto b
d:e= *_i32(a,uint32(l0)+16)
if e==0{goto e
}
jw= *_i32(a,uint32(e)+24)
if jw!=1{goto e
}
bB=e+32
w= *_i32(a,uint32(e)+20)
jx=int32(*_u8(a,uint32(e)+8))
if jx&4!=0{goto cb
}
if w!=0{goto cc
}
*_i32(a,uint32(bB))=0
v:k= *_i32(a,uint32(l0)+16)
x=0
y= *_i32(a,uint32(k)+20)
l= *_i32(a,uint32(k+32))
jC= *_i32(a,uint32(k)+8)
e1=jC&4
if e1!=0{goto cd
}
if uint32(y)<=uint32(l){n=x
goto f
}
jF= *_i32(a,uint32(k)+16)
bJ=l
bK=jF+l<<5+8
ce:jG=int32(*_u8(a,uint32(bK)))
if jG!=0{af=bJ
goto w
}
e3=bJ+1
if y!=e3{bJ=e3
bK=bK+32
goto ce
}
n=x
f:bL=n
cf:if bL==0{goto e
}
jH= *_i32(a,uint32(bL))
e5= *_i32(a,uint32(jH)+28)
if e5==0{goto e
}
bM= *_i32(a,uint32(e5)+4)
if bM==0{goto e
}
ag=Fn37997(m,bM)
a=m.M
bN= *_i32(a,uint32(l1))
if bN!=0{goto cg
}
bP=ag
ch:jJ=Fn13743(m,l1,bP,0)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
e7= *_i32(a,uint32(l1))
jL= *_i32(a,uint32(e7)+16)
e8=e7
bQ=bP
e9=jL
ci:if ag!=0{goto cj
}
ck:fa= *_i32(a,uint32(l1))
*_i32(a,uint32(fa)+16)=bQ
ah=bQ+1
jM= *_i32(a,uint32(l1)+4)
if uint32(jM)<=uint32(ah){goto cl
}
fb=fa
cm:jQ=32
*_u8(a,uint32(ah+fb+19))=uint8(jQ)
z=ah
goto j
h:eO= *_i32(a,uint32(l0)+20)
if eO==0{goto d
}
eP=Fn13251(m,eO,8923590,48)
a=m.M
if eP==0{goto d
}
jl= *_i32(a,uint32(eP))
eQ= *_i32(a,uint32(jl)+28)
if eQ==0{goto d
}
eR=Fn13251(m,eQ,8923639,42)
a=m.M
if eR==0{goto d
}
jm= *_i32(a,uint32(eR))
eS= *_i32(a,uint32(jm)+4)
ad=Fn37997(m,eS)
a=m.M
bx= *_i32(a,uint32(l1))
if bx!=0{goto cn
}
bz=ad
co:jo=Fn13743(m,l1,bz,0)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
eU= *_i32(a,uint32(l1))
jq= *_i32(a,uint32(eU)+16)
eV=jq
bA=bz
eW=eU
cp:if ad!=0{goto cq
}
cr:eX= *_i32(a,uint32(l1))
*_i32(a,uint32(eX)+16)=bA
ae=bA+1
jr= *_i32(a,uint32(l1)+4)
if uint32(jr)<=uint32(ae){goto cs
}
eY=eX
ct:jv=32
*_u8(a,uint32(ae+eY+19))=uint8(jv)
z=ae
goto j
S:g=es
goto T
U:iX=Fn37997(m,aa)
a=m.M
h=iX
goto V
W:if i==0{goto cu
}
et= *_i32(a,uint32(i)+16)
bq=et+7
iY= *_i32(a,uint32(l1)+4)
if uint32(bq)<uint32(iY){ev=et
ew=i
ex=bq
goto cv
}
br=bq
cw:iZ=Fn13743(m,l1,br,0)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
eu= *_i32(a,uint32(l1))
i1= *_i32(a,uint32(eu)+16)
ev=i1
ew=eu
ex=br
cv:ey=ev+ew
i2= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(ey)+23)=i2
i3= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(ey)+20)=i3
ab=ex
goto n
cu:br=7
goto cw
X:ez= *_i32(a,uint32(i)+16)
bs=ez+h
i4= *_i32(a,uint32(l1)+4)
if uint32(bs)<uint32(i4){eB=i
bu=bs
eC=ez
goto Z
}
bt=bs
goto Y
aa:i9=Fn13743(m,l1,j,0)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
jb= *_i32(a,uint32(l1))
eE=jb
goto ab
ac:je=Fn13743(m,l1,v,0)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
eH= *_i32(a,uint32(l1))
jg= *_i32(a,uint32(eH)+16)
eI=jg
eJ=eH
goto ad
ae:base.MemoryCopy(m,eI+eJ+20,eG,bv)
goto af
ag:ji=Fn13743(m,l1,ac,0)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
eL= *_i32(a,uint32(l1))
jk= *_i32(a,uint32(eL)+16)
eM=eL
eN=jk
goto ah
cn:eT= *_i32(a,uint32(bx)+16)
by=eT+ad
jn= *_i32(a,uint32(l1)+4)
if uint32(by)<uint32(jn){eV=eT
bA=by
eW=bx
goto cp
}
bz=by
goto co
cq:base.MemoryCopy(m,eV+eW+20,eS,ad)
goto cr
cs:js=Fn13743(m,l1,ae,0)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
ju= *_i32(a,uint32(l1))
eY=ju
goto ct
e:bR= *_i32(a,uint32(l1))
if bR==0{goto cx
}
fc= *_i32(a,uint32(bR)+16)
bS=fc+8
jR= *_i32(a,uint32(l1)+4)
if uint32(bS)<uint32(jR){fe=bS
ff=bR
fg=fc
goto cy
}
bT=bS
cz:jS=Fn13743(m,l1,bT,0)
a=m.M
jT=m.ExcPending
if jT!=0{goto a
}
fd= *_i32(a,uint32(l1))
jU= *_i32(a,uint32(fd)+16)
fe=bT
ff=fd
fg=jU
cy: *_i64(a,uint32(ff+fg)+20)=2334395648272068193
z=fe
goto j
l: *_i32(a,uint32(bB))=bG
goto v
x:bG=w
goto l
cc:jA= *_i32(a,uint32(e)+16)
bE=0
bF=jA+8
cA:jB=int32(*_u8(a,uint32(bF)))
if jB!=0{bG=bE
goto l
}
e0=bE+1
if w!=e0{bE=e0
bF=bF+32
goto cA
}
goto x
cB:jy= *_i32(a,uint32(e)+16)
bC=0
bD=jy+8
cC:jz=int32(*_u8(a,uint32(bD)))
if jz!=0{bG=bC
goto l
}
eZ=bC+1
if w!=eZ{bC=eZ
bD=bD+16
goto cC
}
goto x
cb:if w!=0{goto cB
}
*_i32(a,uint32(bB))=0
goto v
w:if uint32(y)<=uint32(af){n=x
goto f
}
e4= *_i32(a,uint32(k)+16)
if e1!=0{goto cD
}
n=e4+af<<5
goto f
cd:if uint32(y)<=uint32(l){n=x
goto f
}
jD= *_i32(a,uint32(k)+16)
bH=l
bI=jD+l<<4+8
cE:jE=int32(*_u8(a,uint32(bI)))
if jE!=0{af=bH
goto w
}
e2=bH+1
if y!=e2{bH=e2
bI=bI+16
goto cE
}
n=x
goto f
cD:bL=e4+af<<4
goto cf
cg:e6= *_i32(a,uint32(bN)+16)
bO=e6+ag
jI= *_i32(a,uint32(l1)+4)
if uint32(bO)<uint32(jI){e8=bN
bQ=bO
e9=e6
goto ci
}
bP=bO
goto ch
cj:base.MemoryCopy(m,e8+e9+20,bM,ag)
goto ck
cl:jN=Fn13743(m,l1,ah,0)
a=m.M
jO=m.ExcPending
if jO!=0{goto a
}
jP= *_i32(a,uint32(l1))
fb=jP
goto cm
cx:bT=8
goto cz
bY:jW=Fn13743(m,l1,bV,0)
a=m.M
jX=m.ExcPending
if jX!=0{goto a
}
fj= *_i32(a,uint32(l1))
jY= *_i32(a,uint32(fj)+16)
fk=fj
fl=jY
goto bZ
b0:base.MemoryCopy(m,fk+fl+20,fi,bU)
goto b1
y:kk=23899
*_u16(a,uint32(fC+fD)+20)=uint16(kk)
d=fE
goto b
z:kh=Fn13743(m,l1,b2,0)
a=m.M
ki=m.ExcPending
if ki!=0{goto a
}
fB= *_i32(a,uint32(l1))
kj= *_i32(a,uint32(fB)+16)
fC=fB
fD=kj
fE=b2
goto y
u:fA= *_i32(a,uint32(b0)+16)
b1=fA+2
kg= *_i32(a,uint32(l1)+4)
if uint32(b1)<uint32(kg){fC=b0
fD=fA
fE=b1
goto y
}
b2=b1
goto z
k:fz= *_i32(a,uint32(l1))
if fz!=0{b0=fz
goto u
}
b2=2
goto z
b2:bY=1
goto b4
b5:j8=Fn13743(m,l1,ai,0)
a=m.M
j9=m.ExcPending
if j9!=0{goto a
}
fu= *_i32(a,uint32(l1))
ka= *_i32(a,uint32(fu)+16)
fv=fu
fw=ka
goto b6
b7:base.MemoryCopy(m,fv+fw+20,ft,bZ)
goto b8
b9:kc=Fn13743(m,l1,aj,0)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
ke= *_i32(a,uint32(l1))
fy=ke
goto ca
bt:b5=7
goto bv
bw:ks=Fn13743(m,l1,B,0)
a=m.M
kt=m.ExcPending
if kt!=0{goto a
}
fM= *_i32(a,uint32(l1))
ku= *_i32(a,uint32(fM)+16)
fN=ku
fO=fM
goto bx
by:base.MemoryCopy(m,fN+fO+20,fL,b6)
goto bz
bA:kw=Fn13743(m,l1,C,0)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
ky= *_i32(a,uint32(l1))
fQ=ky
goto bB
bC:kB=Fn13743(m,l1,o,0)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
fS= *_i32(a,uint32(l1))
kD= *_i32(a,uint32(fS)+16)
fT=kD
fU=fS
goto bD
s:cc=f2+1
kL= *_i32(a,uint32(l1)+4)
if uint32(cc)<uint32(kL){E=cc
f4=f3
goto bH
}
cd=cc
goto bG
bF:am= *_i32(a,uint32(b8)+16)
if D!=0{goto cF
}
ca=am
cG:kI=Fn13743(m,l1,ca,0)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
fX= *_i32(a,uint32(l1))
kK= *_i32(a,uint32(fX)+16)
cb=ca
fY=kK
fZ=fX
cH:if am!=0{goto cI
}
cJ:f1= *_i32(a,uint32(l1))
*_i32(a,uint32(f1)+16)=cb
f2=cb
f3=f1
goto s
cF:b9=am+o
kH= *_i32(a,uint32(l1)+4)
if uint32(b9)<uint32(kH){cb=b9
fY=o
fZ=D
goto cH
}
ca=b9
goto cG
cI:f0=20
base.MemoryCopy(m,fY+fZ+f0,b8+f0,am)
goto cJ
bI:kS=Fn13743(m,l1,F,0)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
f7= *_i32(a,uint32(l1))
kU= *_i32(a,uint32(f7)+16)
f8=kU
f9=f7
goto bJ
bK:base.MemoryCopy(m,f8+f9+20,f6,ce)
goto bL
bM:kW=Fn13743(m,l1,cf,0)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
gb= *_i32(a,uint32(l1))
kY= *_i32(a,uint32(gb)+16)
gc=gb
gd=kY
goto bN
bO:Fn7745(m,ge,l1,l2+1)
a=m.M
k0=m.ExcPending
if k0!=0{goto a
}
goto bP
bR:gh= *_i32(a,uint32(ao))
cg= *_i32(a,uint32(b)+8)
if cg!=0{goto cK
}
cl= *_i32(a,uint32(l1))
if cl==0{goto cL
}
k8= *_i32(a,uint32(cl)+16)
gp=k8
gq=cl
cM:cm=gp+1
k9= *_i32(a,uint32(l1)+4)
if uint32(cm)<uint32(k9){f=cm
gr=gq
goto cN
}
cn=cm
cO:la=Fn13743(m,l1,cn,0)
a=m.M
lb=m.ExcPending
if lb!=0{goto a
}
lc= *_i32(a,uint32(l1))
f=cn
gr=lc
cN:ld=32
*_u8(a,uint32(f+gr+19))=uint8(ld)
co= *_i32(a,uint32(l1))
*_i32(a,uint32(co)+16)=f
gs= *_i32(a,uint32(gh)+32)
if gs==0{goto A
}
cp= *_i32(a,uint32(gs)+4)
if cp==0{goto A
}
cq=Fn37997(m,cp)
a=m.M
aq=cq+f
le= *_i32(a,uint32(l1)+4)
if uint32(le)<=uint32(aq){goto cP
}
gu=f
gv=co
cQ:if cq!=0{goto cR
}
cS:gw= *_i32(a,uint32(l1))
*_i32(a,uint32(gw)+16)=aq
ar=aq+1
li= *_i32(a,uint32(l1)+4)
if uint32(li)<=uint32(ar){goto cT
}
gx=gw
cU:lm=32
*_u8(a,uint32(gx+ar+19))=uint8(lm)
as=ar
cV:gB= *_i32(a,uint32(l1))
*_i32(a,uint32(gB)+16)=as
gC= *_i32(a,uint32(gh))
cs=Fn37997(m,gC)
a=m.M
G=as+cs
lr= *_i32(a,uint32(l1)+4)
if uint32(lr)<=uint32(G){goto cW
}
gE=as
gF=gB
cX:if cs!=0{goto cY
}
cZ:gG= *_i32(a,uint32(l1))
*_i32(a,uint32(gG)+16)=G
ct=G+2
lv= *_i32(a,uint32(l1)+4)
if uint32(lv)<=uint32(ct){goto c0
}
gI=G
gJ=gG
c1:lz=2619
*_u16(a,uint32(gI+gJ)+20)=uint16(lz)
lA= *_i32(a,uint32(l1))
*_i32(a,uint32(lA)+16)=ct
goto bS
cK:ap= *_i32(a,uint32(cg)+16)
ch= *_i32(a,uint32(l1))
if ch!=0{goto c2
}
cj=ap
c3:k5=Fn13743(m,l1,cj,0)
a=m.M
k6=m.ExcPending
if k6!=0{goto a
}
gj= *_i32(a,uint32(l1))
k7= *_i32(a,uint32(gj)+16)
ck=cj
gk=gj
gl=k7
c4:if ap!=0{goto c5
}
c6:gn= *_i32(a,uint32(l1))
*_i32(a,uint32(gn)+16)=ck
gp=ck
gq=gn
goto cM
c2:gi= *_i32(a,uint32(ch)+16)
ci=gi+ap
k4= *_i32(a,uint32(l1)+4)
if uint32(ci)<uint32(k4){ck=ci
gk=ch
gl=gi
goto c4
}
cj=ci
goto c3
c5:gm=20
base.MemoryCopy(m,gk+gl+gm,cg+gm,ap)
goto c6
cL:cn=1
goto cO
A:cr=f+8
ln= *_i32(a,uint32(l1)+4)
if uint32(ln)<=uint32(cr){goto c7
}
gz=co
gA=f
c8: *_i64(a,uint32(gA+gz)+20)=2327894055524716117
as=cr
goto cV
cP:lf=Fn13743(m,l1,aq,0)
a=m.M
lg=m.ExcPending
if lg!=0{goto a
}
gt= *_i32(a,uint32(l1))
lh= *_i32(a,uint32(gt)+16)
gu=lh
gv=gt
goto cQ
cR:base.MemoryCopy(m,gu+gv+20,cp,cq)
goto cS
cT:lj=Fn13743(m,l1,ar,0)
a=m.M
lk=m.ExcPending
if lk!=0{goto a
}
ll= *_i32(a,uint32(l1))
gx=ll
goto cU
c7:lo=Fn13743(m,l1,cr,0)
a=m.M
lp=m.ExcPending
if lp!=0{goto a
}
gy= *_i32(a,uint32(l1))
lq= *_i32(a,uint32(gy)+16)
gz=gy
gA=lq
goto c8
cW:ls=Fn13743(m,l1,G,0)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
gD= *_i32(a,uint32(l1))
lu= *_i32(a,uint32(gD)+16)
gE=lu
gF=gD
goto cX
cY:base.MemoryCopy(m,gE+gF+20,gC,cs)
goto cZ
c0:lw=Fn13743(m,l1,ct,0)
a=m.M
lx=m.ExcPending
if lx!=0{goto a
}
gH= *_i32(a,uint32(l1))
ly= *_i32(a,uint32(gH)+16)
gI=ly
gJ=gH
goto c1
bT:at= *_i32(a,uint32(cu)+16)
cv= *_i32(a,uint32(l1))
if cv!=0{goto c9
}
cx=at
da:lC=Fn13743(m,l1,cx,0)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
gM= *_i32(a,uint32(l1))
lE= *_i32(a,uint32(gM)+16)
gN=gM
gO=lE
cy=cx
db:if at!=0{goto dc
}
dd:gQ= *_i32(a,uint32(l1))
*_i32(a,uint32(gQ)+16)=cy
gR=cy
gS=gQ
goto bV
c9:gL= *_i32(a,uint32(cv)+16)
cw=gL+at
lB= *_i32(a,uint32(l1)+4)
if uint32(cw)<uint32(lB){gN=cv
gO=gL
cy=cw
goto db
}
cx=cw
goto da
dc:gP=20
base.MemoryCopy(m,gN+gO+gP,cu+gP,at)
goto dd
bU:cB=1
goto bX
H:lP= *_i32(a,uint32(cD)+16)
lQ=0
*_u8(a,uint32(cD+lP)+20)=uint8(lQ)
goto I
}
func Fn7745(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var K,L,N,b,r,e,c,s,O,f,P,g,Q,R,S,t int32
var h,T,i,u,j,v,U,V,d,w,W,X,Y,x,k,Z int32
var aa,y,l,ab,n,ac,ad,z,ae,A,B,C,D,af,ag,o int32
var E,p,ah,q,ai,aj,F,ak,G,H,I,al,J,am,an int32
var ao,ap int64
_,_,_=Q,ac,ai
K=m.G0
L=m.G4
if K-L<65536{goto h
}
N=m.G0
m.G0=N-32
b=l0
i:r= *_i32(a,uint32(b))
if r!=5{goto j
}
Z= *_i32(a,uint32(b)+12)
aa= *_i32(a,uint32(Z)+32)
b=aa
goto i
h:base.Wasm_trap_unreachable()
for{}
b:an=m.G0
m.G0=an+32
return
c:am= *_i32(a,uint32(l1))
*_i32(a,uint32(am)+16)=J
goto b
k:af= *_i32(a,uint32(b)+12)
Fn7744(m,af,l1,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
o= *_i32(a,uint32(l1))
if o==0{goto l
}
E= *_i32(a,uint32(o)+16)
p=E+2
ah= *_i32(a,uint32(l1)+4)
if uint32(p)<uint32(ah){G=o
H=E
I=p
goto m
}
q=p
n:ai=Fn13743(m,l1,q,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
F= *_i32(a,uint32(l1))
ak= *_i32(a,uint32(F)+16)
G=F
H=ak
I=q
m:al=2619
*_u16(a,uint32(G+H)+20)=uint16(al)
J=I
goto c
d:D=A+B
ao= *(*int64)(unsafe.Add(a,_consts[29]))
*_i64(a,uint32(D)+26)=ao
ap= *(*int64)(unsafe.Add(a,_consts[30]))
*_i64(a,uint32(D)+20)=ap
J=C
goto c
e:ac=Fn13743(m,l1,n,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
z= *_i32(a,uint32(l1))
ae= *_i32(a,uint32(z)+16)
A=z
B=ae
C=n
goto d
o:y= *_i32(a,uint32(k)+16)
l=y+14
ab= *_i32(a,uint32(l1)+4)
if uint32(l)<uint32(ab){A=k
B=y
C=l
goto d
}
n=l
goto e
j:switch r{case 0:goto k
case 1,2,3:goto p
default:case 6:goto q
}
f:goto b
g:goto o
p:j= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(j)+20)
if v==0{goto f
}
U= *_i32(a,uint32(j)+8)
V= *_i32(a,uint32(j)+16)
d=V
w=v
r:W=int32(*_u8(a,uint32(d+8)))
if W!=0{goto s
}
t:x=w-1
if x!=0{d=d+(32-U<<2&16)
w=x
goto r
}
goto f
q:e= *_i32(a,uint32(l1))
if 0<l2{goto u
}
if e!=0{k=e
goto g
}
n=14
goto e
u:c=e
s=l2
v:if c==0{goto w
}
O= *_i32(a,uint32(c)+16)
f=O+1
P= *_i32(a,uint32(l1)+4)
if uint32(f)<uint32(P){t=c
h=f
goto x
}
g=f
y:Q=Fn13743(m,l1,g,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l1))
t=S
h=g
x:T=32
*_u8(a,uint32(t+h+19))=uint8(T)
i= *_i32(a,uint32(l1))
*_i32(a,uint32(i)+16)=h
u=s-1
if u!=0{c=i
s=u
goto v
}
k=i
goto g
w:g=1
goto y
a:return
s:X= *_i32(a,uint32(d))
Fn7745(m,X,l1,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto t
l:q=2
goto n
}
func Fn9703(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var dq,dr,ds,c,dt,du,dv,dw,dx,b,dy,dz,a2,dA,dB,dC int32
var dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS int32
var dT,dU,a3,dV,dW,dX,dY,dZ,J,K,d0,a4,a5,d1,d2,d3 int32
var d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,X,as,Y,s,Z,a6 int32
var a7,at,aa,j,ab,ee,ef,e,eg,eh,ei,ej,ek,el,em,en int32
var a8,a9,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB int32
var eC,eD,eE,eF,eG,eH,eI,ba,eJ,eK,eL,eM,eN,eO,eP,eQ int32
var eR,au,eS,eT,eU,eV,eW,av,bb,L,bc,bd,be,bf,N,bg int32
var bh,bi,bj,t,bk,bl,ac,bm,k,aw,bn,ax,eX,ay,eY,eZ int32
var bo,e0,bp,bq,br,bs,e1,e2,e3,bt,az,e4,aA,e5,e6,bu int32
var e7,bv,bw,bx,by,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi int32
var fj,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft,fu,aB,fv,aC,fw int32
var fx,fy,bz,aD,fz,bA,bB,fA,fB,bC,fC,aE,fD,aF,fE,aG int32
var fF,fG,fH,ad,bD,fI,bE,aH,fJ,bF,bG,bH,h,q,fK,fL int32
var fM,O,fN,fO,u,fP,bI,bJ,bK,bL,fQ,fR,aI,bM,fS,l int32
var fT,fU,fV,fW,fX,fY,aJ,fZ,f0,v,bN,f1,ae,f2,f3,bO int32
var f4,f5,f6,f7,f8,bP,f9,bQ,ga,bR,gb,gc,gd,ge,gf,bS int32
var bT,gg,bU,bV,gh,gi,bW,w,bX,af,gj,gk,bY,gl,gm,gn int32
var gp,gq,gr,gs,bZ,b0,gt,b1,b2,gu,gv,aK,x,b3,ag,gw int32
var gx,b4,gy,gz,gA,gB,gC,b5,gD,gE,P,gF,gG,gH,ah,gI int32
var d,gJ,gK,gL,gM,gN,b6,b7,b8,aL,Q,R,b9,ca,aM,cb int32
var gO,cc,gP,gQ,gR,gS,gT,gU,gV,gW,f,gX,gY,cd,ce,cf int32
var cg,ch,gZ,ci,g0,g1,y,cj,ai,g2,g3,ck,g4,g5,g6,g7 int32
var g8,g9,ha,hb,cl,cm,cn,co,cp,hc,cq,hd,he,z,cr,aj int32
var hf,hg,cs,hh,hi,hj,hk,hl,hm,hn,ho,ct,hp,hq,hr,hs int32
var ht,hu,aN,hv,cu,cv,cw,cx,cy,cz,hw,cA,hx,hy,A,cB int32
var ak,hz,hA,cC,hB,hC,hD,hE,hF,hG,cD,cE,cF,cG,cH,hH int32
var cI,hI,hJ,B,cJ,al,hK,hL,cK,hM,hN,hO,hP,hQ,hR,hS int32
var C,cL,am,hT,hU,cM,hV,hW,hX,hY,hZ,cN,D,g,aO,S int32
var cO,aP,T,h0,h1,aQ,cP,h2,cQ,h3,h4,cR,h5,U,h6,h7 int32
var h8,cS,aR,h9,ia,ib,ic,cT,aS,id,aT,cU,ie,ig,ih,aU int32
var V,aV,cV,aW,aX,aY,i,r,ii,ij,ik,W,il,im,E,in int32
var cW,cX,cY,cZ,io,ip,aZ,n,iq,ir,c0,is,it,F,c1,an int32
var iu,iv,c2,iw,ix,iy,iz,iA,c3,iB,c4,iC,iD,a0,iE,iF int32
var c5,c6,c7,iG,iH,iI,o,a1,G,c8,ao,iJ,iK,c9,iL,iM int32
var iN,iO,iP,iQ,da,db,dc,dd,de,iR,df,iS,iT,H,dg,ap int32
var iU,iV,dh,iW,iX,iY,iZ,i0,i1,di,dj,dk,dl,dm,i2,dn int32
var i3,i4,I,do,aq,i5,i6,dp,i7,i8,i9,ja,jb,jc,jd,p int32
var je,jf,jg,ar int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dC,dS,ei,ek,eq,eG,eY,e5,fc,fs,fw,fF,f6,gn,gA,gL
_,_,_,_,_,_,_,_,_,_,_,_=g6,hj,hD,hO,hX,h3,ie,iy,iF,iN,iY,i9
dq=m.G0
dr=m.G4
if dq-dr<65536{goto aa
}
ds=m.G0
c=ds-32
m.G0=c
Fn4352(m)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
if l0==0{goto i
}
du=int32(*_u8(a,uint32(l1)+8))
if du!=6{goto i
}
dv= *_i32(a,uint32(l1))
dw= *_i32(a,uint32(dv)+16)
if dw!=0{goto i
}
dx=m.G0
b=dx-96
m.G0=b
dy=int32(*_u8(a,uint32(l4)+8))
if dy==6{goto ab
}
d4=int32(*_u8(a,uint32(l2)+8))
if d4!=6{goto D
}
d5= *_i32(a,uint32(l2))
d6= *_i32(a,uint32(d5)+16)
if d6==0{goto D
}
Fn9704(m,8933977)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
j:ah=0
k:m.G0=b+96
ar=ah
l:m.G0=c+32
return ar
aa:base.Wasm_trap_unreachable()
for{}
a:return 0
i:gI= *(*int32)(unsafe.Add(a,_consts[31]))
d=Fn3780(m,gI,88)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
if d==0{goto ac
}
gN= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(d)+84)=gN
b6= *_i32(a,uint32(l1))
b7= *_i32(a,uint32(b6)+16)
if b7==0{goto c
}
b8=b6+20
aL=b8
Q=0
ad:R=int32(*_u8(a,uint32(aL)))
if int32(1)<<(uint(R)%32)&9728!=0{goto ae
}
b9=0
af:if b9==0{goto ag
}
aM=Q
ah:cb=aL+1
if uint32(cb)<uint32(b8+b7){aL=cb
Q=aM
goto ad
}
switch aM-2{case 0:goto ai
case 1:goto aj
case 2:goto ak
case 3:goto al
default:}
c: *_i32(a,uint32(d)+8)=1
d:f=Fn13254(m)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=f
gY=int32(*_u8(a,uint32(l1)+8))
if gY!=6{goto am
}
cd= *_i32(a,uint32(l1))
ce= *_i32(a,uint32(cd)+16)
if ce!=0{goto an
}
cf=9844351
ao:cg=ce
ch=cf
ap:Fn4352(m)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
ci=Fn4371(m,d,ch,cg)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
if ci!=0{goto aq
}
ar:y= *(*int32)(unsafe.Add(a,_consts[32]))
if y==0{goto m
}
cj= *_i32(a,uint32(y)+8)
if cj==0{goto m
}
ai=0
as:g2= *_i32(a,uint32(y))
g3= *_i32(a,uint32(y)+12)
ck=g2+g3*ai
g4= *_i32(a,uint32(ck)+8)
g5= *_i32(a,uint32(ck))
g6=Fn9701(m,f,g4,g5,c+16)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
g8= *(*int32)(unsafe.Add(a,_consts[33]))
if g8!=0{goto at
}
if ai!=cj-1{ai=ai+1
goto as
}
at:if y!=0{goto au
}
m:if ci!=0{p=f
goto b
}
g9=int32(*_u8(a,uint32(l4)+8))
if g9==6{goto E
}
ha= *_i32(a,uint32(d)+8)
if base.B2i32(ha!=1)==0{goto av
}
hb=int32(*_u8(a,uint32(l4)+8))
if hb==6{goto E
}
co=0
cp=9844351
aw:Fn4352(m)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
cq=Fn4374(m,d,cp,co)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if cq!=0{goto ax
}
ay:z= *(*int32)(unsafe.Add(a,_consts[32]))
if z==0{goto n
}
cr= *_i32(a,uint32(z)+8)
if cr==0{goto n
}
aj=0
az:hf= *_i32(a,uint32(z))
hg= *_i32(a,uint32(z)+12)
cs=hf+hg*aj
hh= *_i32(a,uint32(cs)+8)
hi= *_i32(a,uint32(cs))
hj=Fn9701(m,f,hh,hi,c+16)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
hl= *(*int32)(unsafe.Add(a,_consts[33]))
if hl!=0{goto aA
}
if aj!=cr-1{aj=aj+1
goto az
}
aA:if z!=0{goto aB
}
n:if cq!=0{p=f
goto b
}
av:hm= *_i32(a,uint32(d)+12)
switch hm{case 0,5:goto F
default:}
hn= *_i32(a,uint32(d)+8)
if hn==7{goto F
}
ho=int32(*_u8(a,uint32(l2)+8))
cu=ho
aC:if cu&255!=6{goto aD
}
cv= *_i32(a,uint32(l2))
cw= *_i32(a,uint32(cv)+16)
if cw!=0{goto aE
}
cx=9844351
aF:cy=cw
cz=cx
aG:Fn4352(m)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
cA=Fn4372(m,d,cz,cy)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
if cA!=0{goto aH
}
aI:A= *(*int32)(unsafe.Add(a,_consts[32]))
if A==0{goto o
}
cB= *_i32(a,uint32(A)+8)
if cB==0{goto o
}
ak=0
aJ:hz= *_i32(a,uint32(A))
hA= *_i32(a,uint32(A)+12)
cC=hz+hA*ak
hB= *_i32(a,uint32(cC)+8)
hC= *_i32(a,uint32(cC))
hD=Fn9701(m,f,hB,hC,c+16)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
hF= *(*int32)(unsafe.Add(a,_consts[33]))
if hF!=0{goto aK
}
if ak!=cB-1{ak=ak+1
goto aJ
}
aK:if A!=0{goto aL
}
o:if cA!=0{p=f
goto b
}
hG=int32(*_u8(a,uint32(l3)+8))
if hG!=6{goto aM
}
cD= *_i32(a,uint32(l3))
cE= *_i32(a,uint32(cD)+16)
if cE!=0{goto aN
}
cF=9844351
aO:cG=cE
cH=cF
aP:Fn4352(m)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
cI=Fn4373(m,d,cH,cG)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
if cI!=0{goto aQ
}
aR:B= *(*int32)(unsafe.Add(a,_consts[32]))
if B==0{goto p
}
cJ= *_i32(a,uint32(B)+8)
if cJ==0{goto p
}
al=0
aS:hK= *_i32(a,uint32(B))
hL= *_i32(a,uint32(B)+12)
cK=hK+hL*al
hM= *_i32(a,uint32(cK)+8)
hN= *_i32(a,uint32(cK))
hO=Fn9701(m,f,hM,hN,c+16)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
hQ= *(*int32)(unsafe.Add(a,_consts[33]))
if hQ!=0{goto aT
}
if al!=cJ-1{al=al+1
goto aS
}
aT:if B!=0{goto aU
}
p:if cI!=0{p=f
goto b
}
hR=Fn9708(m,d,l5,0)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[32]))
if C==0{goto q
}
cL= *_i32(a,uint32(C)+8)
if cL==0{goto q
}
am=0
aV:hT= *_i32(a,uint32(C))
hU= *_i32(a,uint32(C)+12)
cM=hT+hU*am
hV= *_i32(a,uint32(cM)+8)
hW= *_i32(a,uint32(cM))
hX=Fn9701(m,f,hV,hW,c+16)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
hZ= *(*int32)(unsafe.Add(a,_consts[33]))
if hZ!=0{goto aW
}
if am!=cL-1{am=am+1
goto aV
}
aW:if C!=0{goto aX
}
q:if hR== -1{p=f
goto b
}
cN= *_i32(a,uint32(l6))
D=cN+20
g= *_i32(a,uint32(cN)+16)
aO=D+g
if g==0{T=D
goto r
}
S=D
aY:cO=int32(*_u8(a,uint32(S)))
if 13<uint32(cO){T=S
goto r
}
if int32(1)<<(uint(cO)%32)&9728==0{T=S
goto r
}
aP=S+1
if uint32(aP)<uint32(aO){S=aP
goto aY
}
T=aP
r:h0= *_i32(a,uint32(d)+12)
if h0!=0{goto G
}
if T!=aO{goto aZ
}
a0:if g!=0{goto a1
}
a2: *_i64(a,uint32(c)+16)=0
h3=Fn13743(m,c+16,g,0)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
if g!=0{goto a3
}
a4:U= *_i32(a,uint32(c)+16)
*_i32(a,uint32(U)+16)=g
h6=int32(*_u8(a,uint32(l7)+8))
if h6!=6{goto H
}
h7= *_i32(a,uint32(l7))
h8= *_i32(a,uint32(h7)+16)
if h8==0{goto H
}
cS=63
aR=g+1
h9= *_i32(a,uint32(c)+20)
if uint32(h9)<=uint32(aR){aT=aR
cU=cS
goto I
}
aU=U
V=aR
aV=cS
J: *_u8(a,uint32(aU+V+19))=uint8(aV)
cV= *_i32(a,uint32(c)+16)
*_i32(a,uint32(cV)+16)=V
aW=cV
aX=V
K:aY=0
*_u8(a,uint32(aW+aX)+20)=uint8(aY)
i= *_i32(a,uint32(c)+16)
if i==aY{n=aY
goto L
}
r= *_i32(a,uint32(i)+16)
ii= *_i32(a,uint32(c)+20)
if uint32(ii)<=uint32(r){goto a5
}
ij=int32(*_u8(a,uint32(i)+4))
if ij&64!=0{goto M
}
ik= *_i32(a,uint32(i))
if ik!=1{goto M
}
W=Fn11467(m,i,1,r,24)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
*_i64(a,uint32(W)+8)=0
*_i32(a,uint32(W)+16)=r
im= *_i32(a,uint32(W)+4)
*_i32(a,uint32(W)+4)=im& -513
aZ=W
N: *_i32(a,uint32(c)+20)=r
n=aZ
L: *_i32(a,uint32(c)+16)=0
Fn4352(m)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
ir= *_i32(a,uint32(n)+16)
c0=Fn4357(m,d,0,n+20,ir,19)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
if c0!=0{goto a6
}
a7:F= *(*int32)(unsafe.Add(a,_consts[32]))
if F==0{goto s
}
c1= *_i32(a,uint32(F)+8)
if c1==0{goto s
}
an=0
a8:iu= *_i32(a,uint32(F))
iv= *_i32(a,uint32(F)+12)
c2=iu+iv*an
iw= *_i32(a,uint32(c2)+8)
ix= *_i32(a,uint32(c2))
iy=Fn9701(m,f,iw,ix,c+28)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
iA= *(*int32)(unsafe.Add(a,_consts[33]))
if iA!=0{goto a9
}
if an!=c1-1{an=an+1
goto a8
}
a9:if F!=0{goto ba
}
s:c3= *_i32(a,uint32(n)+4)
if c3&64!=0{goto t
}
iB= *_i32(a,uint32(n))
c4=iB-1
*_i32(a,uint32(n))=c4
if c4!=0{goto t
}
if c3&128!=0{goto bb
}
Fn11415(m,n)
a=m.M
iC=m.ExcPending
if iC!=0{goto a
}
t:iD= *_i32(a,uint32(c))
o=iD
a1=base.B2i32(c0!=0)
O:G= *(*int32)(unsafe.Add(a,_consts[32]))
if G==0{goto u
}
c8= *_i32(a,uint32(G)+8)
if c8==0{goto u
}
ao=0
bc:iJ= *_i32(a,uint32(G))
iK= *_i32(a,uint32(G)+12)
c9=iJ+iK*ao
iL= *_i32(a,uint32(c9)+8)
iM= *_i32(a,uint32(c9))
iN=Fn9701(m,o,iL,iM,c+16)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
iP= *(*int32)(unsafe.Add(a,_consts[33]))
if iP!=0{goto bd
}
if ao!=c8-1{ao=ao+1
goto bc
}
bd:if G!=0{goto be
}
u:if a1!=0{p=o
goto b
}
iQ=int32(*_u8(a,uint32(l7)+8))
if iQ!=6{goto bf
}
da= *_i32(a,uint32(l7))
db= *_i32(a,uint32(da)+16)
if db!=0{goto bg
}
dc=9844351
bh:dd=db
de=dc
bi:Fn4352(m)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
df=Fn4376(m,d,de,dd)
a=m.M
iS=m.ExcPending
if iS!=0{goto a
}
if df!=0{goto bj
}
bk:H= *(*int32)(unsafe.Add(a,_consts[32]))
if H==0{goto v
}
dg= *_i32(a,uint32(H)+8)
if dg==0{goto v
}
ap=0
bl:iU= *_i32(a,uint32(H))
iV= *_i32(a,uint32(H)+12)
dh=iU+iV*ap
iW= *_i32(a,uint32(dh)+8)
iX= *_i32(a,uint32(dh))
iY=Fn9701(m,o,iW,iX,c+16)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto a
}
i0= *(*int32)(unsafe.Add(a,_consts[33]))
if i0!=0{goto bm
}
if ap!=dg-1{ap=ap+1
goto bl
}
bm:if H!=0{goto bn
}
v:if df!=0{p=o
goto b
}
i1=int32(*_u8(a,uint32(l8)+8))
if i1!=6{goto bo
}
di= *_i32(a,uint32(l8))
dj= *_i32(a,uint32(di)+16)
if dj!=0{goto bp
}
dk=9844351
bq:dl=dj
dm=dk
br:Fn4352(m)
a=m.M
i2=m.ExcPending
if i2!=0{goto a
}
dn=Fn4377(m,d,dm,dl)
a=m.M
i3=m.ExcPending
if i3!=0{goto a
}
if dn!=0{goto bs
}
bt:I= *(*int32)(unsafe.Add(a,_consts[32]))
if I==0{goto w
}
do= *_i32(a,uint32(I)+8)
if do==0{goto w
}
aq=0
bu:i5= *_i32(a,uint32(I))
i6= *_i32(a,uint32(I)+12)
dp=i5+i6*aq
i7= *_i32(a,uint32(dp)+8)
i8= *_i32(a,uint32(dp))
i9=Fn9701(m,o,i7,i8,c+16)
a=m.M
ja=m.ExcPending
if ja!=0{goto a
}
jb= *(*int32)(unsafe.Add(a,_consts[33]))
if jb!=0{goto bv
}
if aq!=do-1{aq=aq+1
goto bu
}
bv:if I!=0{goto bw
}
w:if dn!=0{p=o
goto b
}
jc=Fn9672(m,l9,o)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
if jc== -1{goto P
}
ar=d
goto l
ab:dz=int32(*_u8(a,uint32(l0)+64))
if dz==1{goto bx
}
dZ= *_i32(a,uint32(l0))
J= *_i32(a,uint32(l0)+4)
K=Fn11462(m,(J+28)&-8)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
*_i32(a,uint32(K)+16)=J
*_i64(a,uint32(K)+8)=0
*_i64(a,uint32(K))=94489280513
a4=K+20
if J!=0{goto by
}
bz:a5=0
*_u8(a,uint32(a4+J))=uint8(a5)
*_i32(a,uint32(b)+88)=262
*_i32(a,uint32(b)+80)=K
d1=Fn9703(m,a5,b+80,l2,l3,l4,l5,l6,l7,l8,l9)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
Fn13803(m,b+80)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
ah=d1
goto k
bx:a2=Fn13254(m)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=a2
dB= *(*int32)(unsafe.Add(a,_consts[34]))
dC=Fn11547(m,b+80,dB)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *(*int32)(unsafe.Add(a,_consts[34]))
dF= *_i32(a,uint32(b)+80)
Fn11637(m,dE,dF,8450068,7,9844351)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
dH= *(*int32)(unsafe.Add(a,_consts[35]))
dI=Fn11959(m,dH,8786088)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
*_i32(a,uint32(b)+72)=776
*_i32(a,uint32(b)+64)=dI
dK= *(*int32)(unsafe.Add(a,_consts[34]))
dL= *_i32(a,uint32(b)+80)
dM= *(*int32)(unsafe.Add(a,_consts[36]))
dN= *_i32(a,uint32(dM)+20)
Fn11630(m,dK,dL,dN,b- -64)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP= *(*int32)(unsafe.Add(a,_consts[34]))
dQ= *_i32(a,uint32(b)+80)
Fn11634(m,dP,dQ,8911993,7,1)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS=Fn13301(m,a2,b+80)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
*_i32(a,uint32(b))=8455570
*_i32(a,uint32(b)+4)=9560758
*_i32(a,uint32(b)+8)=8786088
*_i32(a,uint32(b)+12)=9560404
dU= *(*int32)(unsafe.Add(a,_consts[37]))
a3=Fn11991(m,dU,0,8605818,b)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW= *_i32(a,uint32(a3)+16)
Fn11631(m,dW,a3,8551057,6,b+48)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
Fn13803(m,b+48)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
ah=0
goto k
by:base.MemoryCopy(m,a4,dZ,J)
goto bz
D:d8=int32(*_u8(a,uint32(l3)+8))
if d8!=6{goto Q
}
d9= *_i32(a,uint32(l3))
ea= *_i32(a,uint32(d9)+16)
if ea==0{goto Q
}
Fn9704(m,8998779)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
goto j
Q:ec=int32(*_u8(a,uint32(l5)+8))
if ec==4{goto bA
}
X= *_i32(a,uint32(l6))
as=X+20
Y= *_i32(a,uint32(X)+16)
s=as+Y
if Y==0{goto bB
}
Z=as
bC:a6=int32(*_u8(a,uint32(Z)))
if 13<uint32(a6){goto R
}
if int32(1)<<(uint(a6)%32)&9728==0{goto R
}
a7=1
at=Z+a7
if uint32(at)<uint32(s){Z=at
goto bC
}
aa=a7
j=at
S:ab=Fn13254(m)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=ab
ef= *(*int32)(unsafe.Add(a,_consts[31]))
e=Fn4382(m,ef,l0)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
if e==0{goto bD
}
ek=base.B2i32(s!=j)
if s!=j{goto x
}
el=int32(*_u8(a,uint32(l0)+64))
if el&1==0{goto x
}
em=int32(*_u8(a,uint32(l7)+8))
if em==6{goto bE
}
en=int32(*_u8(a,uint32(l8)+8))
if en!=1{goto x
}
a8=8827907
bF:a9=Fn13254(m)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=a9
ep= *(*int32)(unsafe.Add(a,_consts[34]))
eq=Fn11547(m,b+80,ep)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es= *(*int32)(unsafe.Add(a,_consts[34]))
et= *_i32(a,uint32(b)+80)
Fn11637(m,es,et,8450068,7,9844351)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
ev= *(*int32)(unsafe.Add(a,_consts[35]))
ew=Fn11959(m,ev,8786088)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
*_i32(a,uint32(b)+72)=776
*_i32(a,uint32(b)+64)=ew
ey= *(*int32)(unsafe.Add(a,_consts[34]))
ez= *_i32(a,uint32(b)+80)
eA= *(*int32)(unsafe.Add(a,_consts[36]))
eB= *_i32(a,uint32(eA)+20)
Fn11630(m,ey,ez,eB,b- -64)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
eD= *(*int32)(unsafe.Add(a,_consts[34]))
eE= *_i32(a,uint32(b)+80)
Fn11634(m,eD,eE,8911993,7,1)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG=Fn13301(m,a9,b+80)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
*_i32(a,uint32(b)+16)=a8
*_i32(a,uint32(b)+20)=9560758
*_i32(a,uint32(b)+24)=8786088
*_i32(a,uint32(b)+28)=9560404
eI= *(*int32)(unsafe.Add(a,_consts[37]))
ba=Fn11991(m,eI,0,8605818,b+16)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
eK= *_i32(a,uint32(ba)+16)
Fn11631(m,eK,ba,8551057,6,b+48)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
Fn13803(m,b+48)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
P=ab
f:Fn9706(m,P)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
Fn13803(m,b+32)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
bG:Fn4367(m,e)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
goto j
bA:Fn9704(m,8468401)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
goto j
bB:aa=1
j=as
goto S
bH:aa=0
j=Z
goto S
R:goto bH
bD:eh= *(*int32)(unsafe.Add(a,_consts[38]))
ei=Fn11970(m,eh,8646551,0)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
P=ab
goto f
x:eN= *_i32(a,uint32(e)+76)
if eN!=0{goto bI
}
bJ:eQ= *_i32(a,uint32(l6))
eR= *_i32(a,uint32(eQ)+16)
if eR==0{goto y
}
au=3
eS=int32(*_u8(a,uint32(l0)+64))
if(aa|eS)&1!=0{t=au
goto e
}
eT=int32(*_u8(a,uint32(j)))
if eT!=47{goto bK
}
bL:eW= *_i32(a,uint32(l0)+8)
if eW!=7{goto bM
}
av=j+1
if uint32(s)<=uint32(av){N=av
goto z
}
bb=X+Y
L=av
bc=bb-j+19
bN:bd=int32(*_u8(a,uint32(L)))
if 13<uint32(bd){N=L
goto z
}
if int32(1)<<(uint(bd)%32)&9728==0{N=L
goto z
}
be=1
bf=bc-be
if bf!=0{L=L+be
bc=bf
goto bN
}
N=bb+20
z:if N==s{goto bO
}
bg=17
bh=int32(*_u8(a,uint32(N)))
if bh==92{goto bP
}
bi=14
bQ:if bh==47{goto bR
}
bj=bi
bS:t=bj
e: *_i64(a,uint32(b)+48)=0
bk= *_i32(a,uint32(l6))
bl=bk+20
if uint32(bl)<uint32(s){goto bT
}
bU:if s!=j{goto g
}
fA=int32(*_u8(a,uint32(l0)+64))
if fA&1==0{goto g
}
fB=int32(*_u8(a,uint32(l7)+8))
if fB!=1{goto g
}
bC=1
fC=int32(*_u8(a,uint32(l8)+8))
if fC==bC{goto g
}
aE= *_i32(a,uint32(b)+48)
if aE!=0{goto bV
}
aG=bC
bW:fF=Fn13743(m,b+48,aG,0)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
fH= *_i32(a,uint32(b)+48)
ad=aG
bD=fH
bX:fI=35
*_u8(a,uint32(ad+bD+19))=uint8(fI)
bE= *_i32(a,uint32(b)+48)
*_i32(a,uint32(bE)+16)=ad
bF=ad
bG=bE
bY:bH=0
*_u8(a,uint32(bF+bG)+20)=uint8(bH)
h= *_i32(a,uint32(b)+48)
if h!=0{goto bZ
}
bM=bH
b0: *_i32(a,uint32(b)+48)=0
l=bM
T:fT= *_i32(a,uint32(e)+52)
if fT!=0{goto b1
}
b2:Fn4352(m)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
fY= *_i32(a,uint32(l)+16)
aJ=Fn4357(m,e,l0,l+20,fY,t)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if aJ!=0{goto b3
}
v= *(*int32)(unsafe.Add(a,_consts[32]))
if v==0{goto h
}
bN= *_i32(a,uint32(v)+8)
if bN==0{goto h
}
f1= *_i32(a,uint32(b)+32)
ae=0
b4:f2= *_i32(a,uint32(v))
f3= *_i32(a,uint32(v)+12)
bO=f2+f3*ae
f4= *_i32(a,uint32(bO)+8)
f5= *_i32(a,uint32(bO))
f6=Fn9701(m,f1,f4,f5,b+80)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
f8= *(*int32)(unsafe.Add(a,_consts[33]))
if f8!=0{goto b5
}
if bN-1!=ae{ae=ae+1
goto b4
}
b5:if v!=0{goto b6
}
h:bP= *_i32(a,uint32(l)+4)
if bP&64!=0{goto A
}
f9= *_i32(a,uint32(l))
bQ=f9-1
*_i32(a,uint32(l))=bQ
if bQ!=0{goto A
}
if bP&128!=0{goto b7
}
Fn11415(m,l)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
A:bR=0
if aa|base.B2i32(aJ!=bR)==bR{goto b8
}
if aJ==0{goto y
}
ge= *_i32(a,uint32(b)+32)
P=ge
goto f
bE:a8=8404567
goto bF
bI:eO= *_i32(a,uint32(e)+84)
Fn3790(m,e+76,eO)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
goto bJ
y:gf=int32(*_u8(a,uint32(l7)+8))
if gf==6{goto b9
}
ca:gr=int32(*_u8(a,uint32(l8)+8))
if gr!=6{goto cb
}
bZ= *_i32(a,uint32(l8))
b0= *_i32(a,uint32(bZ)+16)
Fn4352(m)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
if b0!=0{goto cc
}
b1=9844351
cd:b2=Fn4377(m,e,b1,b0)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
if b2!=0{goto ce
}
cf:aK= *_i32(a,uint32(b)+32)
x= *(*int32)(unsafe.Add(a,_consts[32]))
if x==0{goto B
}
b3= *_i32(a,uint32(x)+8)
if b3==0{goto B
}
ag=0
cg:gw= *_i32(a,uint32(x))
gx= *_i32(a,uint32(x)+12)
b4=gw+gx*ag
gy= *_i32(a,uint32(b4)+8)
gz= *_i32(a,uint32(b4))
gA=Fn9701(m,aK,gy,gz,b+80)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
gC= *(*int32)(unsafe.Add(a,_consts[33]))
if gC!=0{goto ch
}
if ag!=b3-1{ag=ag+1
goto cg
}
ch:if x!=0{goto ci
}
B:if b2!=0{P=aK
goto f
}
b5=aK
cj:gD=Fn9672(m,l9,b5)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
if gD!= -1{ah=e
goto k
}
goto bG
bK:eU= *_i32(a,uint32(l0)+8)
if base.B2i32(eU!=1)==0{t=au
goto e
}
eV=int32(*_u8(a,uint32(j)))
if eV!=92{t=au
goto e
}
goto bL
bM:t=17
goto e
bO:t=14
goto e
bP:bi=bg
goto bQ
bR:bj=bg
goto bS
bT:ac=bl
bm=X+Y-bk
ck:k= *_i32(a,uint32(b)+48)
aw=int32(*_u8(a,uint32(ac)))
if aw!=35{goto cl
}
if k==0{goto cm
}
bt= *_i32(a,uint32(k)+16)
az=bt+3
e4= *_i32(a,uint32(b)+52)
if uint32(az)<uint32(e4){bv=k
bw=az
bx=bt
goto cn
}
aA=az
co:e5=Fn13743(m,b+48,aA,0)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
bu= *_i32(a,uint32(b)+48)
e7= *_i32(a,uint32(bu)+16)
bv=bu
bw=aA
bx=e7
cn:by=bv+bx
e8=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
*_u8(a,uint32(by)+22)=uint8(e8)
e9=int32(*(*uint16)(unsafe.Add(a,_consts[40])))
*_u16(a,uint32(by)+20)=uint16(e9)
fa= *_i32(a,uint32(b)+48)
*_i32(a,uint32(fa)+16)=bw
fb= *(*int32)(unsafe.Add(a,_consts[34]))
fc=Fn11547(m,b+80,fb)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe= *(*int32)(unsafe.Add(a,_consts[34]))
ff= *_i32(a,uint32(b)+80)
Fn11637(m,fe,ff,8450068,7,ac)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
fh= *(*int32)(unsafe.Add(a,_consts[35]))
fi=Fn11959(m,fh,8500173)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
*_i32(a,uint32(b)+72)=776
*_i32(a,uint32(b)+64)=fi
fk= *(*int32)(unsafe.Add(a,_consts[34]))
fl= *_i32(a,uint32(b)+80)
fm= *(*int32)(unsafe.Add(a,_consts[36]))
fn= *_i32(a,uint32(fm)+20)
Fn11630(m,fk,fl,fn,b- -64)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
fp= *(*int32)(unsafe.Add(a,_consts[34]))
fq= *_i32(a,uint32(b)+80)
Fn11634(m,fp,fq,8911993,7,0)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
fs=Fn13301(m,ab,b+80)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
U:bA=1
bB=bm-bA
if bB!=0{ac=ac+bA
bm=bB
goto ck
}
goto bU
cp:if k==0{goto cq
}
fu= *_i32(a,uint32(k)+16)
aB=fu+1
fv= *_i32(a,uint32(b)+52)
if uint32(aB)<uint32(fv){bz=k
aD=aB
goto cr
}
aC=aB
cs:fw=Fn13743(m,b+48,aC,0)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
fy= *_i32(a,uint32(b)+48)
bz=fy
aD=aC
cr: *_u8(a,uint32(bz+aD+19))=uint8(aw)
fz= *_i32(a,uint32(b)+48)
*_i32(a,uint32(fz)+16)=aD
goto U
cl:if aw!=63{goto cp
}
if k==0{goto ct
}
bn= *_i32(a,uint32(k)+16)
ax=bn+3
eX= *_i32(a,uint32(b)+52)
if uint32(ax)<uint32(eX){bp=k
bq=ax
br=bn
goto cu
}
ay=ax
cv:eY=Fn13743(m,b+48,ay,0)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
bo= *_i32(a,uint32(b)+48)
e0= *_i32(a,uint32(bo)+16)
bp=bo
bq=ay
br=e0
cu:bs=bp+br
e1=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
*_u8(a,uint32(bs)+22)=uint8(e1)
e2=int32(*(*uint16)(unsafe.Add(a,_consts[42])))
*_u16(a,uint32(bs)+20)=uint16(e2)
e3= *_i32(a,uint32(b)+48)
*_i32(a,uint32(e3)+16)=bq
goto U
ct:ay=3
goto cv
cm:aA=3
goto co
cq:aC=1
goto cs
cw:fS= *(*int32)(unsafe.Add(a,_consts[43]))
l=fS
goto T
g:aH= *_i32(a,uint32(b)+48)
if aH==0{goto cw
}
fJ= *_i32(a,uint32(aH)+16)
bF=fJ
bG=aH
goto bY
bV:fD= *_i32(a,uint32(aE)+16)
aF=fD+1
fE= *_i32(a,uint32(b)+52)
if uint32(aF)<uint32(fE){ad=aF
bD=aE
goto bX
}
aG=aF
goto bW
bZ:q= *_i32(a,uint32(h)+16)
fK= *_i32(a,uint32(b)+52)
if uint32(fK)<=uint32(q){goto cx
}
fL=int32(*_u8(a,uint32(h)+4))
if fL&64!=0{goto V
}
fM= *_i32(a,uint32(h))
if fM!=1{goto V
}
O=Fn11467(m,h,1,q,24)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
*_i64(a,uint32(O)+8)=0
*_i32(a,uint32(O)+16)=q
fO= *_i32(a,uint32(O)+4)
*_i32(a,uint32(O)+4)=fO& -513
aI=O
W: *_i32(a,uint32(b)+52)=q
bM=aI
goto b0
cx: *_i32(a,uint32(b)+48)=0
l=h
goto T
V:u=Fn11462(m,(q+28)&-8)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
*_i32(a,uint32(u)+16)=q
*_i64(a,uint32(u))=94489280513
*_i64(a,uint32(u)+8)=0
bI= *_i32(a,uint32(h)+16)
if uint32(q)<uint32(bI){goto cy
}
bJ=bI
cz:bK=bJ+1
if bK!=0{goto cA
}
cB:fQ=int32(*_u8(a,uint32(h)+4))
if fQ&64!=0{aI=u
goto W
}
fR= *_i32(a,uint32(h))
*_i32(a,uint32(h))=fR-1
aI=u
goto W
cy:bJ=q
goto cz
cA:bL=20
base.MemoryCopy(m,u+bL,h+bL,bK)
goto cB
b1:fU= *_i32(a,uint32(e)+84)
Fn3790(m,e+52,fU)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
fW=0
*_u8(a,uint32(e)+64)=uint8(fW)
*_i64(a,uint32(e)+56)=0
goto b2
b3:Fn9705(m,0,8827907)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
goto h
b6: *_i32(a,uint32(v)+8)=0
goto h
b7:Fn38023(m,l)
a=m.M
goto A
b8:gb= *_i32(a,uint32(e)+68)
if gb!=0{goto cC
}
cD:goto y
cC:gc= *_i32(a,uint32(e)+84)
Fn3790(m,e+68,gc)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
goto cD
b9:bS= *_i32(a,uint32(l7))
bT= *_i32(a,uint32(bS)+16)
Fn4352(m)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if bT!=0{goto cE
}
bU=9844351
cF:bV=Fn4376(m,e,bU,bT)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
if bV!=0{goto cG
}
cH:bW= *_i32(a,uint32(b)+32)
w= *(*int32)(unsafe.Add(a,_consts[32]))
if w==0{goto C
}
bX= *_i32(a,uint32(w)+8)
if bX==0{goto C
}
af=0
cI:gj= *_i32(a,uint32(w))
gk= *_i32(a,uint32(w)+12)
bY=gj+gk*af
gl= *_i32(a,uint32(bY)+8)
gm= *_i32(a,uint32(bY))
gn=Fn9701(m,bW,gl,gm,b+80)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq= *(*int32)(unsafe.Add(a,_consts[33]))
if gq!=0{goto cJ
}
if af!=bX-1{af=af+1
goto cI
}
cJ:if w!=0{goto cK
}
C:if bV!=0{P=bW
goto f
}
goto ca
cE:bU=bS+20
goto cF
cG:Fn9705(m,0,8847860)
a=m.M
gi=m.ExcPending
if gi!=0{goto a
}
goto cH
cK: *_i32(a,uint32(w)+8)=0
goto C
cb:gs= *_i32(a,uint32(b)+32)
b5=gs
goto cj
cc:b1=bZ+20
goto cd
ce:Fn9705(m,0,8490075)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
goto cf
ci: *_i32(a,uint32(x)+8)=0
goto B
ac:gK= *(*int32)(unsafe.Add(a,_consts[38]))
gL=Fn11970(m,gK,8646551,0)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
ar=0
goto l
ae:b9=base.B2i32(uint32(R)<=13)
goto af
ag:if Q==5{goto c
}
if uint32((R-65)&255)<26{goto cL
}
ca=R
cM: *_u8(a,uint32(Q+c))=uint8(ca)
aM=Q+1
goto ah
cL:ca=R+32
goto cM
ai:gW=int32(*_u16(a,uint32(c)))
if gW==29559{goto d
}
goto c
al:gU= *_i32(a,uint32(c))
gV=int32(*_u8(a,uint32(c+4)))
if gU^1886680168|(gV^115)!=0{goto c
}
goto d
ak:gS= *_i32(a,uint32(c))
if gS==1886680168{goto d
}
gT= *_i32(a,uint32(c))
if gT!=1701603686{goto c
}
goto d
aj:gO=int32(*_u16(a,uint32(c)))
cc=c+2
gP=int32(*_u8(a,uint32(cc)))
if gO^29798|(gP^112)==0{goto d
}
gQ=int32(*_u16(a,uint32(c)))
gR=int32(*_u8(a,uint32(cc)))
if gQ^29559|(gR^115)!=0{goto c
}
goto d
am:cg=0
ch=9844351
goto ap
an:cf=cd+20
goto ao
aq:Fn9705(m,0,8932470)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
goto ar
au: *_i32(a,uint32(y)+8)=0
goto m
P:Fn4367(m,d)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
ar=0
goto l
b:Fn9706(m,p)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
Fn13803(m,c)
a=m.M
jf=m.ExcPending
if jf!=0{goto a
}
goto P
E:cl= *_i32(a,uint32(l4))
cm= *_i32(a,uint32(cl)+16)
if cm!=0{goto cN
}
cn=9844351
cO:co=cm
cp=cn
goto aw
cN:cn=cl+20
goto cO
ax:Fn9705(m,0,8455570)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
goto ay
aB: *_i32(a,uint32(z)+8)=0
goto n
F:ct=int32(*_u8(a,uint32(l2)+8))
if ct!=6{goto X
}
hp= *_i32(a,uint32(l2))
hq= *_i32(a,uint32(hp)+16)
if hq==0{goto X
}
aN=8933977
Y:Fn9704(m,aN)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
p=f
goto b
X:hr=int32(*_u8(a,uint32(l3)+8))
if hr!=6{goto cP
}
hs= *_i32(a,uint32(l3))
ht= *_i32(a,uint32(hs)+16)
if ht!=0{aN=8998779
goto Y
}
cP:hu=int32(*_u8(a,uint32(l5)+8))
if hu==1{cu=ct
goto aC
}
aN=8468401
goto Y
aD:cy=0
cz=9844351
goto aG
aE:cx=cv+20
goto aF
aH:Fn9705(m,0,8934007)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
goto aI
aL: *_i32(a,uint32(A)+8)=0
goto o
aM:cG=0
cH=9844351
goto aP
aN:cF=cD+20
goto aO
aQ:Fn9705(m,0,8998892)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
goto aR
aU: *_i32(a,uint32(B)+8)=0
goto p
aX: *_i32(a,uint32(C)+8)=0
goto q
Z:o=f
a1=1
goto O
G:a0=int32(*_u8(a,uint32(l6)+8))
Fn4352(m)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
iF=base.B2i32(a0==6)
if a0==6{goto cQ
}
c5=9844351
cR:if g!=0{goto cS
}
c6=9844351
cT:if a0==6{goto cU
}
c7=0
cV:iG=Fn4375(m,d,c6,c7)
a=m.M
iH=m.ExcPending
if iH!=0{goto a
}
if iG==0{o=f
a1=0
goto O
}
Fn9705(m,0,8827907)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
goto Z
aZ:h1=int32(*_u8(a,uint32(T)))
if h1==47{goto G
}
goto a0
a1:aQ=D
cW:cP=int32(*_u8(a,uint32(aQ)))
if base.B2i32(cP!=63)&base.B2i32(cP!=35)==0{goto cX
}
cQ=aQ+1
if uint32(cQ)<uint32(aO){aQ=cQ
goto cW
}
goto a2
cX:Fn9705(m,0,8827907)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
goto Z
a3:cR= *_i32(a,uint32(c)+16)
h5= *_i32(a,uint32(cR)+16)
base.MemoryCopy(m,cR+h5+20,D,g)
goto a4
I:ie=Fn13743(m,c+16,aT,0)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
ih= *_i32(a,uint32(c)+16)
aU=ih
V=aT
aV=cU
goto J
H:ia=int32(*_u8(a,uint32(l8)+8))
if ia!=6{aW=U
aX=g
goto K
}
ib= *_i32(a,uint32(l8))
ic= *_i32(a,uint32(ib)+16)
if ic==0{aW=U
aX=g
goto K
}
cT=35
aS=g+1
id= *_i32(a,uint32(c)+20)
if uint32(aS)<uint32(id){aU=U
V=aS
aV=cT
goto J
}
aT=aS
cU=cT
goto I
a5:n=i
goto L
M:E=Fn11462(m,(r+28)&-8)
a=m.M
in=m.ExcPending
if in!=0{goto a
}
*_i32(a,uint32(E)+16)=r
*_i64(a,uint32(E))=94489280513
*_i64(a,uint32(E)+8)=0
cW= *_i32(a,uint32(i)+16)
if uint32(r)<uint32(cW){goto cY
}
cX=cW
cZ:cY=cX+1
if cY!=0{goto c0
}
c1:io=int32(*_u8(a,uint32(i)+4))
if io&64!=0{aZ=E
goto N
}
ip= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ip-1
aZ=E
goto N
cY:cX=r
goto cZ
c0:cZ=20
base.MemoryCopy(m,E+cZ,i+cZ,cY)
goto c1
a6:Fn9705(m,0,8827907)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
goto a7
ba: *_i32(a,uint32(F)+8)=0
goto s
bb:Fn38023(m,n)
a=m.M
goto t
cQ:c5=D
goto cR
cS:c6=c5
goto cT
cU:c7=g
goto cV
be: *_i32(a,uint32(G)+8)=0
goto u
bf:dd=0
de=9844351
goto bi
bg:dc=da+20
goto bh
bj:Fn9705(m,0,8847860)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
goto bk
bn: *_i32(a,uint32(H)+8)=0
goto v
bo:dl=0
dm=9844351
goto br
bp:dk=di+20
goto bq
bs:Fn9705(m,0,8490075)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
goto bt
bw: *_i32(a,uint32(I)+8)=0
goto w
}
func Fn14815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f9,ga,gb,gc,gd,at,a7,ge,gf,ct,cu,a8,gg,gh,gi,cv int32
var a9,gj,cw,gk,f,cx,gl,ab,cy,cz,gm,cA,t,gn,gp,e int32
var cB,ba,au,cC,cD,v,E,cE,bb,cF,bc,cG,cH,w,F,ac int32
var cI,cJ,bd,cK,be,cL,G,H,cM,I,gq,cN,ad,gr,gs,bf int32
var cO,cP,cQ,cR,cS,bg,cT,cU,cV,bh,bi,cW,cX,cY,cZ,c0 int32
var c1,c2,c3,c4,c5,c6,c7,c8,c9,gt,da,db,gu,dc,dd,gv int32
var de,df,gw,dg,dh,gx,di,gy,gz,gA,gB,gC,gD,gE,bj,dj int32
var dk,bk,dl,dm,av,dn,gF,gG,gH,gI,gJ,gK,gL,bl,J,do int32
var dp,aw,bm,dq,dr,ds,dt,K,du,bn,dv,bo,dw,dx,dy,ax int32
var gM,gN,gO,b,ay,bp,dz,dA,q,gP,az,gQ,gR,r,g,c int32
var gS,dB,aA,gT,gU,dC,ae,gV,dD,dE,gW,dF,gX,bq,dG,dH int32
var x,aB,br,gY,dI,dJ,af,aC,bs,gZ,g0,bt,bu,dK,dL,ag int32
var ah,bv,g1,g2,dM,dN,dO,bw,dP,dQ,ai,aD,dR,bx,g3,g4 int32
var aj,by,g5,bz,dS,aE,g6,aF,g7,bA,dT,bB,dU,dV,dW,L int32
var bC,dX,g8,ak,g9,ha,aG,hb,dY,dZ,bD,d0,hc,hd,d1,bE int32
var bF,he,hf,hg,bG,hh,y,N,aH,hi,bH,d2,aI,hj,hk,s int32
var hl,d3,d4,d,hm,hn,d5,ho,al,hp,d6,hq,hr,O,P,hs int32
var d7,ht,hu,d8,bI,d9,hv,hw,ea,bJ,eb,hx,hy,ec,bK,ed int32
var ee,ef,hz,eg,eh,Q,ei,hA,h,aJ,hB,bL,R,ej,hC,ek int32
var bM,el,em,en,eo,aK,bN,bO,bP,ep,aL,eq,er,hD,es,et int32
var am,eu,bQ,hE,ev,bR,ew,ex,ey,bS,hF,ez,eA,hG,hH,hI int32
var z,eB,bT,bU,hJ,hK,hL,eC,hM,eD,hN,hO,hP,eE,hQ,hR int32
var eF,hS,hT,eG,hU,bV,hV,hW,hX,hY,hZ,h0,eH,aM,h1,eI int32
var h2,h3,h4,eJ,bW,h5,h6,eK,h7,h8,h9,eL,ia,eM,ib,ic int32
var eN,eO,eP,eQ,id,eR,eS,eT,bX,bY,bZ,S,b0,eU,eV,aN int32
var eW,aO,aP,ie,T,b1,ig,ih,eX,ii,b2,eY,eZ,b3,b4,e0 int32
var ij,e1,e2,e3,e4,b5,b6,b7,e5,e6,u,U,an,e7,ik,b8 int32
var b9,il,e8,e9,aQ,fa,aR,aS,im,V,ca,in,io,fb,ip,cb int32
var fc,fd,cc,cd,fe,iq,ff,fg,fh,ir,is,it,iu,fi,ce,iv int32
var cf,fj,iw,ix,iy,iz,iA,iB,l,iC,fk,fl,aT,cg,iD,iE int32
var iF,iG,aU,fm,iH,iI,iJ,iK,iL,iM,iN,iO,fn,aV,iP,iQ int32
var aW,n,aX,iR,iS,ao,fo,fp,fq,iT,fr,fs,j,k,iU,iV int32
var iW,W,ft,fu,fv,fw,fx,iX,iY,ch,iZ,i0,i1,ci,fy,fz int32
var X,i2,i3,fA,cj,Y,i4,i5,fB,i6,ap,fC,i7,i8,i9,fD int32
var ck,fE,fF,fG,aY,A,fH,o,fI,fJ,fK,fL,ja,jb,jc,Z int32
var B,jd,je,fM,cl,jf,jg,jh,ji,aZ,fN,fO,fP,jj,fQ,fR int32
var fS,cm,jk,jl,jm,jn,a0,fT,a1,a2,fU,fV,fW,a3,a4,cn int32
var co,aa,jo,jp,fX,cp,jq,cq,cr,fY,fZ,f0,f1,aq,ar,f2 int32
var jr,js,jt,ju,jv,f3,jw,a5,jx,jy,jz,jA,jB,jC,p,C int32
var jD,f4 int32
var jE,jF,cs,a6,f5,f6,f7,jG,jH,jI,jJ,jK,jL,jM,as,jN int64
var jO,f8,jP,D,jQ,i,jR,jS,jT,jU,jV,jW,jX,jY,jZ,j0 int64
var j1,j2,j3,j4 int64
f9=m.G0
ga=m.G4
if f9-ga<65536{goto af
}
gb=m.G0
m.G0=gb-32
gc= *_i32(a,uint32(l1)+8)
gd= *_i32(a,uint32(l1)+4)
if uint32(gd)<uint32(gc){goto ag
}
at= *_i32(a,uint32(l2)+4)
a7= *_i32(a,uint32(l2)+8)
if uint32(at)<uint32(a7){goto ah
}
if 2<uint32(l3){goto ai
}
ge= *_i32(a,uint32(l0)+2432)
if ge!=0{goto aj
}
ct= *_i32(a,uint32(l0)+120)
cu= *_i32(a,uint32(l0)+2452)
if cu==0{goto ak
}
a8= -50
if ct!=1{p=a8
goto a
}
gg= *_i32(a,uint32(l2))
gh= *_i32(a,uint32(l0)+2440)
if gg!=gh{p=a8
goto a
}
gi= *_i32(a,uint32(l0)+2444)
if a7!=gi{p=a8
goto a
}
cv=1
al:a9=cu+(at-a7)
if 131071<uint32(a9){goto j
}
if l3!=0{goto j
}
if cv==0{goto j
}
*_i32(a,uint32(l2)+8)=at
jE= *_i64(a,uint32(l2))
*_i32(a,uint32(l0)+2452)=a9
*_i32(a,uint32(l0)+2448)=at
*_i64(a,uint32(l0)+2440)=jE
gj= *_i32(a,uint32(l0)+8)
if gj!=0{goto am
}
cw=6
an:C=cw
e:jD=m.G0
m.G0=jD+32
return C
af:base.Wasm_trap_unreachable()
for{}
ag:C= -70
goto e
ah:C= -72
goto e
ai:C= -42
goto e
a:C=p
goto e
k:if aU==1{goto ao
}
ap:iL= *_i32(a,uint32(l0)+304)
if iL!=1{goto s
}
iM= *_i32(a,uint32(l0)+2456)
iN= *_i32(a,uint32(l1)+4)
iO= *_i32(a,uint32(l1)+8)
if iM==iN-iO{goto s
}
C= -50
goto e
aj:gf= *_i32(a,uint32(l0)+300)
aU=gf
goto k
ak:cv=base.B2i32(ct==1)
goto al
j:gk=m.G0
f=gk-224
m.G0=f
cx=l0+8
base.MemoryCopy(m,f+44,cx,int32(180))
gl= *_i32(a,uint32(l0)+2492)
ab= *_i32(a,uint32(l0)+2488)
cy= *_i32(a,uint32(l0)+2484)
cz= *_i32(a,uint32(l0)+2464)
if cz==0{goto t
}
gm= *_i32(a,uint32(l0)+2476)
if gm!=0{goto t
}
cA= *_i32(a,uint32(l0)+2472)
t= *_i32(a,uint32(l0)+2468)
gn= *_i32(a,uint32(l0)+728)
*_i32(a,uint32(f)+8)=gn
jF= *_i64(a,uint32(l0)+720)
*_i64(a,uint32(f))=jF
gp=m.G0
e=gp-400
m.G0=e
base.MemoryCopy(m,e+220,cx,int32(180))
cB=l0+2476
ba=0
*_i32(a,uint32(cB))=ba
au= *_i32(a,uint32(f))
cC= *_i32(a,uint32(f)+4)
if base.B2i32(au==ba)^base.B2i32(cC==ba)!=0{s= -41
goto d
}
cD= *_i32(a,uint32(e)+328)
if cD!=0{goto aq
}
Fn14813(m,e+192,e+220,-1,t,2)
a=m.M
gy= *_i32(a,uint32(e)+216)
gz= *_i32(a,uint32(e)+212)
gA= *_i32(a,uint32(e)+208)
gB= *_i32(a,uint32(e)+204)
gC= *_i32(a,uint32(e)+200)
gD= *_i32(a,uint32(e)+192)
gE= *_i32(a,uint32(e)+196)
bj=gy
dj=gB
dk=gz
bk=gC
dl=gD
dm=gA
av=gE
ar:if uint32(bj-6)<4294967293{goto u
}
if uint32(bk)<=uint32(av){goto u
}
if uint32(av)<25{bl=av
J=bj
do=dj
dp=dk
aw=bk
bm=dl
dq=cD
dr=dm
goto as
}
u:dn=0
*_i32(a,uint32(e)+328)=dn
Fn14813(m,e+192,e+220,-1,t,2)
a=m.M
gF= *_i32(a,uint32(e)+216)
gG= *_i32(a,uint32(e)+212)
gH= *_i32(a,uint32(e)+208)
gI= *_i32(a,uint32(e)+204)
gJ= *_i32(a,uint32(e)+200)
gK= *_i32(a,uint32(e)+196)
gL= *_i32(a,uint32(e)+192)
bl=gK
J=gF
do=gI
dp=gG
aw=gJ
bm=gL
dq=dn
dr=gH
as: *_i32(a,uint32(e)+248)=J
*_i32(a,uint32(e)+244)=dp
*_i32(a,uint32(e)+240)=dr
*_i32(a,uint32(e)+236)=do
*_i32(a,uint32(e)+232)=aw
*_i32(a,uint32(e)+228)=bl
*_i32(a,uint32(e)+224)=bm
ds= *_i32(a,uint32(e)+360)
if ds!=0{K=ds
goto v
}
if uint32(J-6)<4294967293{K=2
goto v
}
if 14<uint32(bm){goto at
}
dt=2
au:K=dt
v: *_i32(a,uint32(e)+360)=K
if dq!=0{goto w
}
du=128
if J==1{bn=du
goto x
}
if 2<uint32(J-3){goto w
}
if K==1{bn=du
goto x
}
w:bn=int32(int64(int32(4)<<(uint(bl)%32))+int64(int32(128)))
x:dv= *_i32(a,uint32(f)+8)
bo= -64
dw=1
if K==dw{goto av
}
dx=0
aw:if 4294967293<=uint32(J-6){goto ax
}
dy=0
ay:ax=int32(int64(int32(4)<<(uint(aw)%32))+int64(dy))+bn+13616
if 4294967176<uint32(ax){s=bo
goto d
}
if au!=0{goto az
}
gO=Fn38022(m,ax)
a=m.M
b=gO
aA:if b==0{s=bo
goto d
}
*_i32(a,uint32(b)+uint32(_consts[44]))=K
ay=0
*_i32(a,uint32(b)+uint32(_consts[45]))=ay
*_i32(a,uint32(b)+uint32(_consts[46]))=dv
*_i32(a,uint32(b)+uint32(_consts[47]))=cC
*_i32(a,uint32(b)+uint32(_consts[48]))=au
*_i32(a,uint32(b)+56)=ay
*_i64(a,uint32(b)+48)=0
*_u8(a,uint32(b)+44)=uint8(ay)
bp=b+4912
*_i32(a,uint32(b)+32)=bp
*_i32(a,uint32(b)+28)=bp
*_i32(a,uint32(b)+24)=bp
dz=b+ax
*_i32(a,uint32(b)+20)=dz
dA=dz& -64
*_i32(a,uint32(b)+40)=dA
*_i32(a,uint32(b)+36)=dA
*_i32(a,uint32(b)+16)=b
q=e+12
base.MemoryCopy(m,q,e+220,int32(180))
gP=m.G0
az=gP-16
m.G0=az
gQ= *_i32(a,uint32(q)+28)
*_i32(a,uint32(b)+272)=gQ
jG= *_i64(a,uint32(q)+20)
*_i64(a,uint32(b)+264)=jG
jH= *_i64(a,uint32(q)+12)
*_i64(a,uint32(b)+256)=jH
jI= *_i64(a,uint32(q)+4)
*_i64(a,uint32(b)+248)=jI
gR= *_i32(a,uint32(q)+108)
*_i32(a,uint32(b)+172)=gR
if t!=ay{}
*_i32(a,uint32(b))=cz
f4=16
r=e+f4
g=b- -64
*_i32(a,uint32(b)+8)=cA
*_i32(a,uint32(b)+4)=t
c=b+f4
gS= *_i32(a,uint32(b)+52)
if gS==0{goto aB
}
aC:gU=1
*_u8(a,uint32(b)+44)=uint8(gU)
dC=0
aD: *_i32(a,uint32(b)+12)=dC
ae=0
*_i32(a,uint32(b)+uint32(_consts[49]))=ae
*_i64(a,uint32(b)+uint32(_consts[50]))=0
*_i32(a,uint32(b)+1316)=ae
jJ= *(*int64)(unsafe.Add(a,_consts[51]))
*_i64(a,uint32(b)+uint32(_consts[52]))=jJ
gV= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b)+uint32(_consts[54]))=gV
dD= *_i32(a,uint32(q)+140)
dE= *_i32(a,uint32(r)+24)
gW= *_i32(a,uint32(g)+108)
if gW!=0{goto y
}
if dE==1{bq=ae
goto z
}
if dD!=1{goto y
}
dF=3
if uint32(dE-dF)<uint32(dF){bq=ae
goto z
}
y:gX= *_i32(a,uint32(r)+4)
bq=int32(4)<<(uint(gX)%32)
z:dG= *_i32(a,uint32(r)+8)
*_i32(a,uint32(g)+20)=0
dH=9718121
*_i32(a,uint32(g)+8)=dH
*_i32(a,uint32(g)+4)=dH
x= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+16)=x
*_i32(a,uint32(g))=9718123
aB=0
*_i32(a,uint32(g)+220)=aB
*_i32(a,uint32(g)+32)=ae
*_i32(a,uint32(g)+180)=aB
*_i32(a,uint32(g)+140)=aB
*_i32(a,uint32(g)+24)=aB
*_i32(a,uint32(c)+12)=x
br=2
*_i32(a,uint32(g)+16)=br
*_i32(a,uint32(g)+28)=br
*_i32(a,uint32(g)+12)=br
gY= *_i32(a,uint32(c)+36)
if gY!=0{goto aE
}
*_i32(a,uint32(c)+16)=x
dI= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+24)=dI& -64
dJ=(0-x)&63
af=x+dJ
if uint32(dI)<uint32(af){goto aF
}
*_i32(a,uint32(c)+12)=af
*_i32(a,uint32(c)+8)=af
if dJ!=0{goto aG
}
aH: *_i32(a,uint32(c)+36)=1
aC=af
aI:bs=int32(int64(aC)+int64(int32(4)<<(uint(dG)%32)))
gZ= *_i32(a,uint32(c)+20)
if uint32(gZ)<uint32(bs){goto aJ
}
*_i32(a,uint32(c)+12)=bs
*_i32(a,uint32(g)+92)=aC
ah=bs
A:bv=ah+bq
g1= *_i32(a,uint32(c)+20)
if uint32(g1)<uint32(bv){goto aK
}
*_i32(a,uint32(c)+12)=bv
dM=bv
dN=ah
aL: *_i32(a,uint32(g)+100)=dN
aD=dM
dR=0
aM:bx=dR+aD
g3= *_i32(a,uint32(c)+20)
if uint32(g3)<uint32(bx){goto aN
}
*_i32(a,uint32(c)+12)=bx
aj=bx
by=aD
B: *_i32(a,uint32(g)+96)=by
g5=int32(*_u8(a,uint32(c)+28))
if g5!=0{goto aO
}
bz= *_i32(a,uint32(c)+16)
if uint32(aj)<=uint32(bz){aF=aj
goto C
}
dS=aj-bz
if dS!=0{goto aP
}
aQ:aE= *_i32(a,uint32(c)+12)
g6= *_i32(a,uint32(c)+16)
if uint32(aE)<=uint32(g6){aF=aE
goto C
}
*_i32(a,uint32(c)+16)=aE
aF=aE
C:if dD!=1{goto D
}
g7= *_i32(a,uint32(r)+24)
if uint32(g7-6)<4294967293{goto D
}
bA=int32(1)<<(uint(dG)%32)
dT= *_i32(a,uint32(c)+36)
if uint32(dT)<=1{goto aR
}
dX=aF
aS:g8= *_i32(a,uint32(c)+20)
ak=g8-int32(int64(bA)+int64(int32(63)))&-64
if uint32(ak)<uint32(dX){goto aT
}
ha= *_i32(a,uint32(c)+16)
if uint32(ak)<uint32(ha){goto aU
}
aV: *_i32(a,uint32(c)+20)=ak
aG=ak
E: *_i32(a,uint32(g)+40)=aG
if bA!=0{goto aW
}
aX: *_i64(a,uint32(g)+80)=0
hb= *_i32(a,uint32(r)+8)
dY=4
dZ= *_i32(a,uint32(r)+12)
if uint32(dZ)<=uint32(dY){goto aY
}
bD=dZ
aZ:if 6<=uint32(bD){goto a0
}
d0=bD
a1: *_i32(a,uint32(g)+36)=hb-d0
D:hc= *_i32(a,uint32(r)+24)
*_i32(a,uint32(g)+208)=hc
jK= *_i64(a,uint32(r)+16)
*_i64(a,uint32(g)+200)=jK
jL= *_i64(a,uint32(r)+8)
*_i64(a,uint32(g)+192)=jL
jM= *_i64(a,uint32(r))
*_i64(a,uint32(g)+184)=jM
hd=int32(*_u8(a,uint32(c)+28))
if hd!=0{goto a2
}
d1=0
a3:bE=d1
a4:if 4294967176<uint32(bE){y=bE
goto F
}
bF=1
*_i32(a,uint32(q)+32)=bF
*_i32(a,uint32(q)+44)=3
he= *_i32(a,uint32(b))
hf= *_i32(a,uint32(b)+4)
hg= *_i32(a,uint32(b)+12)
bG=Fn14826(m,b+288,g,0,c,q,he,hf,cA,bF,bF,hg,az+12)
a=m.M
if 4294967176<uint32(bG){y=bG
goto F
}
hh= *_i32(a,uint32(az)+12)
*_i32(a,uint32(b)+uint32(_consts[55]))=hh
y=bG
F:m.G0=az+16
if 4294967177<=uint32(y){goto a5
}
*_i32(a,uint32(cB))=b
s=0
d:m.G0=e+400
if 4294967176<uint32(s){aT=s
goto G
}
hl= *_i32(a,uint32(l0)+2476)
*_i32(a,uint32(l0)+2480)=hl
t:d3=l0+2484
d4=0
*_i32(a,uint32(d3)+8)=d4
*_i64(a,uint32(d3))=0
d= *_i32(a,uint32(l0)+2480)
if d==d4{goto H
}
hm= *_i32(a,uint32(l0)+2476)
if hm!=0{goto H
}
hn= *_i32(a,uint32(d)+uint32(_consts[45]))
*_i32(a,uint32(f)+88)=hn
H:if l3==2{goto a6
}
a7:if cy==0{goto a8
}
jO= *_i64(a,uint32(l0)+608)
f8=jO-1
if d!=0{D=f8
al=ab
goto I
}
O=ab
i=f8
P=0
g:Fn14813(m,f+16,f+44,i,O,P)
a=m.M
hs= *_i32(a,uint32(f)+40)
*_i32(a,uint32(f)+72)=hs
jR= *_i64(a,uint32(f)+32)
*_i64(a,uint32(f)+64)=jR
jS= *_i64(a,uint32(f)+24)
*_i64(a,uint32(f)+56)=jS
jT= *_i64(a,uint32(f)+16)
*_i64(a,uint32(f)+48)=jT
d7= *_i32(a,uint32(f)+172)
if d7!=0{bI=d7
goto J
}
ht= *_i32(a,uint32(f)+72)
if uint32(ht)<7{bI=2
goto J
}
hu= *_i32(a,uint32(f)+48)
if 16<uint32(hu){goto a9
}
d8=2
ba:bI=d8
J: *_i32(a,uint32(f)+172)=bI
d9= *_i32(a,uint32(f)+128)
if d9!=0{bJ=d9
goto K
}
hv= *_i32(a,uint32(f)+72)
if uint32(hv)<7{bJ=2
goto K
}
hw= *_i32(a,uint32(f)+48)
if 26<uint32(hw){goto bb
}
ea=2
bc:bJ=ea
K: *_i32(a,uint32(f)+128)=bJ
eb= *_i32(a,uint32(f)+184)
if eb!=0{bK=eb
goto L
}
hx= *_i32(a,uint32(f)+72)
if uint32(hx-6)<4294967293{bK=2
goto L
}
hy= *_i32(a,uint32(f)+48)
if 14<uint32(hy){goto bd
}
ec=2
be:bK=ec
L: *_i32(a,uint32(f)+184)=bK
ed= *_i32(a,uint32(f)+180)
if ed!=0{goto bf
}
ee=131072
bg: *_i32(a,uint32(f)+180)=ee
ef= *_i32(a,uint32(f)+220)
hz= *_i32(a,uint32(f)+88)
if hz<10{goto bh
}
eg=1
bi:if ef!=0{goto bj
}
eh=eg
bk: *_i32(a,uint32(f)+220)=eh
Q=f+44
ei=0
hA=m.G0
h=hA-192
m.G0=h
if d!=0{goto bl
}
eE=Fn14825(m,l0,Q,i,ab,0,1)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto b
}
if 4294967176<uint32(eE){l=eE
goto c
}
hR= *_i32(a,uint32(l0)+2152)
eF=0
hS= *_i32(a,uint32(l0)+2384)
hT=Fn14826(m,hR,l0+2160,l0+808,l0+556,l0+188,cy,ab,gl,eF,eF,hS,h+8)
a=m.M
eH=ab
aM=hT
bm:if 4294967176<uint32(aM){l=aM
goto c
}
*_i32(a,uint32(l0)+552)=eH
h1= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+548)=h1
l=aM
c:m.G0=h+192
if 4294967176<uint32(l){aT=l
goto G
}
*_i64(a,uint32(l0)+2404)=0
iC= *_i32(a,uint32(l0)+300)
if iC!=0{goto bn
}
fk= *_i32(a,uint32(l0)+600)
fl=fk+base.B2i32(i==base.I64_extend_i32_u(fk))
bo: *_i32(a,uint32(l0)+2412)=fl
*_i64(a,uint32(l0)+2432)=1
*_i64(a,uint32(l0)+2424)=0
aT=0
G:m.G0=f+224
if 4294967176<uint32(aT){p=aT
goto a
}
cg= *_i32(a,uint32(l0)+300)
if cg==1{goto bp
}
bq:iE= *_i32(a,uint32(l0)+304)
if iE!=1{aU=cg
goto k
}
iF= *_i32(a,uint32(l1)+4)
iG= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+2456)=iF-iG
aU=cg
goto k
am:cw=2
goto an
aq:v=e+192
E= *_i32(a,uint32(e)+264)
cs=0
cE=0
if base.B2i32(t==cE)&0==cE{goto br
}
a6= -1
bs:bb=644
cF=0
if cF<E{goto bt
}
bc=cF
bu:if 22<=bc{goto bv
}
cG=bc
bw:if E!=0{goto bx
}
cH=3
by:w=base.B2i32(uint64(a6)<262145)*bb+24030032+base.B2i32(uint64(a6)<131073)*bb+base.B2i32(uint64(a6)<16385)*bb+cH*28
switch int32(1){case 0:goto bz
case 1:goto bA
default:F=t
}
M:ac= *_i32(a,uint32(w)+24)
cI= *_i32(a,uint32(w)+8)
cJ= *_i32(a,uint32(w)+4)
bd= *_i32(a,uint32(w))
if 536870912<uint32(F){goto bB
}
cK=F+base.I32_wrap_i64(cs)
if uint32(cK)<64{goto bC
}
be=32-base.I32_clz(cK-1)
bD:if uint32(bd)<uint32(be){goto bE
}
cL=be
bF:G=cL
bG:if F==0{H=G
goto l
}
f5=int64(1)<<(uint(base.I64_extend_i32_u(G))%64)
f6=base.I64_extend_i32_u(F)
if uint64(cs+f6)<=uint64(f5){H=G
goto l
}
f7=f5+f6
if 1073741823<uint64(f7){H=30
goto l
}
H=32-base.I32_clz(base.I32_wrap_i64(f7)-1)
l:cM=H+1
if uint32(cI)<uint32(cM){goto bH
}
I=cM
bI:gq=base.B2i32(5<uint32(ac))
if 5<uint32(ac){goto bJ
}
cN=0
bK:if uint32(H)<uint32(cJ-gq){goto bL
}
ad=cJ
bM:gr= *_i32(a,uint32(w)+20)
gs= *_i32(a,uint32(w)+16)
bf= *_i32(a,uint32(w)+12)
if uint32(ac-3)<4294967294{goto bN
}
cO=24
if uint32(cO)<=uint32(ad){goto bO
}
cP=ad
bP:cQ=24
if uint32(cQ)<=uint32(I){goto bQ
}
cR=I
bR:bh=cR
bi=cP
N: *_i32(a,uint32(v)+24)=ac
*_i32(a,uint32(v)+16)=gs
*_i32(a,uint32(v)+12)=bf
*_i32(a,uint32(v)+8)=bh
*_i32(a,uint32(v)+4)=bi
cW=10
if uint32(G)<=uint32(cW){goto bS
}
cX=G
bT: *_i32(a,uint32(v))=cX
cY= -131072
if uint32(E)<=uint32(cY){goto bU
}
cZ=E
bV:if E<0{goto bW
}
c0=gr
bX: *_i32(a,uint32(v)+20)=c0
c1= *_i32(a,uint32(e)+232)
c2= *_i32(a,uint32(e)+200)
c3= *_i32(a,uint32(e)+216)
c4=3
if uint32(c3-c4)<uint32(c4){goto bY
}
c5=c2
bZ:if c1!=0{goto b0
}
c6=c5
b1:c7= *_i32(a,uint32(e)+248)
if c7!=0{goto b2
}
c8=c3
b3:c9= *_i32(a,uint32(e)+244)
gt= *_i32(a,uint32(e)+212)
if c9!=0{goto b4
}
da=gt
b5:db= *_i32(a,uint32(e)+240)
gu= *_i32(a,uint32(e)+208)
if db!=0{goto b6
}
dc=gu
b7:dd= *_i32(a,uint32(e)+236)
gv= *_i32(a,uint32(e)+204)
if dd!=0{goto b8
}
de=gv
b9:df= *_i32(a,uint32(e)+224)
gw= *_i32(a,uint32(e)+192)
if df!=0{goto ca
}
dg=gw
cb:dh= *_i32(a,uint32(e)+228)
gx= *_i32(a,uint32(e)+196)
if dh!=0{goto cc
}
di=gx
cd:bj=c8
dj=de
dk=da
bk=c6
dl=dg
dm=dc
av=di
goto ar
br:a6=cs+base.I64_extend_i32_u(t)+0
goto bs
bt:bc=E
goto bu
bv:cG=22
goto bw
bx:cH=cG
goto by
bz:F=0
goto M
bA:F=t
goto M
bB:G=bd
goto bG
bC:be=6
goto bD
bE:cL=bd
goto bF
bH:I=cI
goto bI
bJ:cN= -1
goto bK
bL:ad=H-cN
goto bM
bN:if uint32(ac-6)<4294967293{bh=I
bi=ad
goto N
}
cS=4
if uint32(bf)<=uint32(cS){goto ce
}
bg=bf
cf:if 6<=uint32(bg){goto cg
}
cT=bg
ch:cU=cT|24
if uint32(I)<uint32(cU){goto ci
}
cV=cU
cj:bh=cV
bi=ad
goto N
bO:cP=cO
goto bP
bQ:cR=cQ
goto bR
ce:bg=cS
goto cf
cg:cT=6
goto ch
ci:cV=I
goto cj
bS:cX=cW
goto bT
bU:cZ=cY
goto bV
bW:c0=0-cZ
goto bX
bY:c5=c2+2
goto bZ
b0:c6=c1
goto b1
b2:c8=c7
goto b3
b4:da=c9
goto b5
b6:dc=db
goto b7
b8:de=dd
goto b9
ca:dg=df
goto cb
cc:di=dh
goto cd
at:dt=1
goto au
av:dx=int32(int64(dw<<(uint(aw)%32))+int64(int32(63)))&bo
goto aw
ax:dy=dx
goto ay
az:gM=m.T0[au].(func(*base.Module,int32,int32)int32)(m,dv,ax)
a=m.M
gN=m.ExcPending
if gN==0{b=gM
goto aA
}
b:return 0
ck: *_i32(a,uint32(b)+32)=aA
*_i32(a,uint32(b)+28)=aA
*_i32(a,uint32(b)+24)=aA
dC=dB
goto aD
aB:dB= *_i32(a,uint32(b)+24)
aA=dB+8704
gT= *_i32(a,uint32(b)+20)
if uint32(aA)<=uint32(gT){goto ck
}
goto aC
cl:dO=0
*_i32(a,uint32(g)+100)=dO
bw= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+16)=bw
dP= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+24)=dP& -64
dQ=(dO-bw)&63
ai=bw+dQ
if uint32(dP)<uint32(ai){aj=x
by=bt
goto B
}
*_i32(a,uint32(c)+12)=ai
*_i32(a,uint32(c)+8)=ai
if dQ!=0{goto cm
}
cn: *_i32(a,uint32(c)+36)=1
aD=ai
dR=0
goto aM
aF:bt=0
*_i32(a,uint32(g)+92)=bt
bu= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+16)=bu
dK= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+24)=dK& -64
dL=(bt-bu)&63
ag=bu+dL
if uint32(dK)<uint32(ag){goto cl
}
*_i32(a,uint32(c)+12)=ag
*_i32(a,uint32(c)+8)=ag
if dL!=0{goto co
}
cp: *_i32(a,uint32(c)+36)=1
ah=ag
goto A
aE:aC=x
goto aI
aG: *_i32(a,uint32(c)+16)=af
goto aH
aJ:g0=1
*_u8(a,uint32(c)+28)=uint8(g0)
*_i32(a,uint32(g)+92)=0
ah=aC
goto A
co: *_i32(a,uint32(c)+16)=ag
goto cp
aK:g2=1
*_u8(a,uint32(c)+28)=uint8(g2)
dM=ah
dN=0
goto aL
cm: *_i32(a,uint32(c)+16)=ai
goto cn
aN:g4=1
*_u8(a,uint32(c)+28)=uint8(g4)
aj=aD
by=0
goto B
aO:bE= -64
goto a4
aP:base.MemoryFill(m,bz,int32(0),dS)
goto aQ
aR:if dT!=0{bC=aF
goto O
}
bB= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+16)=bB
dU= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+24)=dU& -64
dV=0
dW=(dV-bB)&63
L=bB+dW
if uint32(dU)<uint32(L){aG=dV
goto E
}
*_i32(a,uint32(c)+12)=L
*_i32(a,uint32(c)+8)=L
if dW==0{bC=L
goto O
}
*_i32(a,uint32(c)+16)=L
bC=L
O: *_i32(a,uint32(c)+36)=2
dX=bC
goto aS
aT:g9=1
*_u8(a,uint32(c)+28)=uint8(g9)
aG=0
goto E
aU: *_i32(a,uint32(c)+16)=ak
goto aV
aW:base.MemoryFill(m,aG,int32(0),bA)
goto aX
aY:bD=dY
goto aZ
a0:d0=6
goto a1
a2:d1= -64
goto a3
a5:N=b+16
aH= *_i32(a,uint32(b)+16)
if uint32(aH)<=uint32(b){goto cq
}
bH=1
cr:d2= *_i32(a,uint32(b)+uint32(_consts[46]))
aI= *_i32(a,uint32(b)+uint32(_consts[47]))
*_i32(a,uint32(N)+40)=0
as=0
*_i64(a,uint32(N)+32)=as
*_i64(a,uint32(N)+24)=as
*_i64(a,uint32(N)+16)=as
*_i64(a,uint32(N)+8)=as
*_i64(a,uint32(N))=as
if aH!=0{goto cs
}
ct:if bH==0{s=y
goto d
}
if aI==0{goto P
}
m.T0[aI].(func(*base.Module,int32,int32))(m,d2,b)
a=m.M
hk=m.ExcPending
if hk!=0{goto b
}
s=y
goto d
cq:hi= *_i32(a,uint32(b)+20)
bH=base.B2i32(uint32(hi)<=uint32(b))
goto cr
P:Fn38023(m,b)
a=m.M
s=y
goto d
cu:Fn38023(m,aH)
a=m.M
if bH==0{s=y
goto d
}
goto P
cs:if aI==0{goto cu
}
m.T0[aI].(func(*base.Module,int32,int32))(m,d2,aH)
a=m.M
hj=m.ExcPending
if hj!=0{goto b
}
goto ct
a6: *_i64(a,uint32(l0)+608)=base.I64_extend_i32_u(a9+1)
goto a7
I:hp= *_i32(a,uint32(d)+172)
if hp!=0{O=al
i=D
P=1
goto g
}
d6= *_i32(a,uint32(f)+104)
if D== -1{goto Q
}
hq= *_i32(a,uint32(d)+272)
jQ=int64(*_u32(a,uint32(hq<<2)+uint32(_consts[56])))
if uint64(D)<=uint64(jQ){goto Q
}
if d6==1{goto R
}
O=al
i=D
P=0
goto g
cv:jP= *_i64(a,uint32(l0)+608)
ho= *_i32(a,uint32(d)+4)
D=jP-1
al=ho
goto I
a8:if d!=0{goto cv
}
jN= *_i64(a,uint32(l0)+608)
d5=0
O=d5
i=jN-1
P=d5
goto g
R:hr= *_i32(a,uint32(f)+92)
O=al
i=D
P=base.B2i32(hr==0)
goto g
Q:if d6!=2{goto R
}
O=al
i=D
P=0
goto g
a9:d8=1
goto ba
bb:ea=1
goto bc
bd:ec=1
goto be
bf:ee=ed
goto bg
bh:eg=2
goto bi
bj:eh=ef
goto bk
m:eI=h+8
base.MemoryCopy(m,eI,Q,int32(180))
h2= *_i32(a,uint32(h)+12)
jW= *_i64(a,uint32(d)+248)
*_i64(a,uint32(h)+12)=jW
jX= *_i64(a,uint32(d)+256)
*_i64(a,uint32(h)+20)=jX
jY= *_i64(a,uint32(d)+264)
*_i64(a,uint32(h)+28)=jY
h3= *_i32(a,uint32(d)+272)
*_i32(a,uint32(h)+36)=h3
h4= *_i32(a,uint32(d)+uint32(_consts[44]))
*_i32(a,uint32(h)+148)=h4
*_i32(a,uint32(h)+12)=h2
eJ=1
bW=Fn14825(m,l0,eI,i,0,eJ,eJ)
a=m.M
h5=m.ExcPending
if h5!=0{goto b
}
if 4294967176<uint32(bW){l=bW
goto c
}
h6= *_i32(a,uint32(l0)+564)
*_i32(a,uint32(l0)+572)=h6
eK= *_i32(a,uint32(d)+272)
if eK==1{goto cw
}
eL=eK-3
if 2<uint32(eL){goto S
}
ia= *_i32(a,uint32(d)+uint32(_consts[44]))
if ia!=1{goto S
}
eM= *_i32(a,uint32(d)+256)
ib= *_i32(a,uint32(d)+156)
ic= *_i32(a,uint32(l0)+2252)
e3=eM
e4=ib
b5=ei
b6=l0+2160
b7=int32(1)<<(uint(eM)%32)
e5=ic
cx:e6=int32(4)<<(uint(e3)%32)
if e6==0{u=b5
U=b6
an=b7
goto n
}
base.MemoryCopy(m,e5,e4,e6)
u=b5
U=b6
an=b7
n:e7= *_i32(a,uint32(l0)+216)
if e7==1{goto f
}
if uint32(e7-3)<=2{goto cy
}
cz:b8= *_i32(a,uint32(d)+164)
b9= *_i32(a,uint32(l0)+2260)
il= *_i32(a,uint32(d)+272)
if 4294967294<=uint32(il-3){goto cA
}
fh=u<<2
if fh==0{goto f
}
base.MemoryCopy(m,b9,b8,fh)
f:ir= *_i32(a,uint32(d)+272)
if uint32(ir-6)<4294967293{goto T
}
is= *_i32(a,uint32(d)+uint32(_consts[44]))
if is!=1{goto T
}
if an!=0{goto cB
}
cC:jZ= *_i64(a,uint32(d)+144)
*_i64(a,uint32(l0)+2240)=jZ
T:fi= *_i32(a,uint32(l0)+2192)
if fi!=0{goto cD
}
ce=0
cE:if ce!=0{goto cF
}
cG:cf=d- -64
fj= *_i32(a,uint32(l0)+568)
iw= *_i32(a,uint32(l0)+572)
if uint32(iw)<uint32(fj){goto cH
}
cI:j0= *_i64(a,uint32(cf)+16)
*_i64(a,uint32(U)+16)=j0
j1= *_i64(a,uint32(cf)+8)
*_i64(a,uint32(U)+8)=j1
j2= *_i64(a,uint32(cf))
*_i64(a,uint32(U))=j2
ix= *_i32(a,uint32(d)+92)
*_i32(a,uint32(l0)+2188)=ix
iy= *_i32(a,uint32(d)+88)
*_i32(a,uint32(l0)+2184)=iy
iz= *_i32(a,uint32(d)+uint32(_consts[55]))
*_i32(a,uint32(l0)+548)=iz
iA= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l0)+552)=iA
iB= *_i32(a,uint32(l0)+2152)
base.MemoryCopy(m,iB,d+288,int32(4596))
l=bW
goto c
o:eG=Fn14825(m,l0,Q,i,aJ,0,1)
a=m.M
hU=m.ExcPending
if hU!=0{goto b
}
if 4294967177<=uint32(eG){l=eG
goto c
}
bV=0
*_i32(a,uint32(h)+8)=bV
hV= *_i32(a,uint32(l0)+2152)
hW= *_i32(a,uint32(d))
hX= *_i32(a,uint32(d)+4)
hY= *_i32(a,uint32(d)+8)
hZ= *_i32(a,uint32(l0)+2384)
h0=Fn14826(m,hV,l0+2160,l0+808,l0+556,l0+188,hW,hX,hY,bV,bV,hZ,h+8)
a=m.M
eH=aJ
aM=h0
goto bm
bl:aJ= *_i32(a,uint32(d)+4)
if aJ==0{goto o
}
if uint64(i)<131072{goto p
}
if i== -1{goto p
}
if uint64(i)<uint64(base.I64_extend_i32_u(aJ)*6){goto p
}
hB= *_i32(a,uint32(d)+uint32(_consts[45]))
if hB!=0{goto o
}
p:bL= *_i32(a,uint32(Q)+60)
if bL==3{goto o
}
R= *_i32(a,uint32(d)+272)
ej= *_i32(a,uint32(d)+172)
if ej==0{goto cJ
}
cK:base.MemoryCopy(m,h+8,Q,int32(180))
ek=6
bM= *_i32(a,uint32(d)+256)
el=bM-2
if uint32(el)<=uint32(ek){goto cL
}
em=el
cM:en=3
if uint32(R-en)<uint32(en){goto cN
}
eo=bM
cO:if ej!=0{goto cP
}
aK=bM
cQ:bN= *_i32(a,uint32(d)+252)
bO= *_i32(a,uint32(d)+248)
if uint64(i)<=536870912{goto cR
}
if i== -1{am=aK
eu=bN
goto cS
}
aL=bO
cT:eq=aL+1
if uint32(aK)<uint32(eq){goto cU
}
er=eq
cV:hD=base.B2i32(5<uint32(R))
if 5<uint32(R){goto cW
}
es=0
cX:if uint32(aL)<uint32(bN-hD){goto cY
}
et=bN
cZ:am=er
eu=et
cS:jV= *_i64(a,uint32(d)+264)
bQ= *_i32(a,uint32(d)+260)
if uint32(R-6)<4294967293{bS=am
goto U
}
hE= *_i32(a,uint32(h)+148)
if 1<uint32(hE){bS=am
goto U
}
ev=4
if uint32(bQ)<=uint32(ev){goto c0
}
bR=bQ
c1:if 6<=uint32(bR){goto c2
}
ew=bR
c3:ex=ew|24
if uint32(am)<uint32(ex){goto c4
}
ey=ex
c5:bS=ey
U: *_i32(a,uint32(h)+36)=R
*_i64(a,uint32(h)+28)=jV
*_i32(a,uint32(h)+24)=bQ
*_i32(a,uint32(h)+20)=bS
*_i32(a,uint32(h)+16)=eu
hF= *_i32(a,uint32(d)+uint32(_consts[44]))
*_i32(a,uint32(h)+148)=hF
ez=0
eA=Fn14825(m,l0,h+8,i,ez,ez,1)
a=m.M
hG=m.ExcPending
if hG!=0{goto b
}
if 4294967176<uint32(eA){l=eA
goto c
}
hH= *_i32(a,uint32(d)+64)
hI= *_i32(a,uint32(d)+68)
z=hH-hI
eB= *_i32(a,uint32(d)+76)
if z!=eB{goto c6
}
c7:hN= *_i32(a,uint32(d)+uint32(_consts[55]))
*_i32(a,uint32(l0)+548)=hN
hO= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l0)+552)=hO
hP= *_i32(a,uint32(l0)+2152)
base.MemoryCopy(m,hP,d+288,int32(4596))
l=0
goto c
cJ:if i== -1{goto V
}
jU=int64(*_u32(a,uint32(R<<2)+uint32(_consts[56])))
if uint64(i)<=uint64(jU){goto V
}
if bL!=1{goto m
}
c8:hC= *_i32(a,uint32(Q)+48)
if hC!=0{goto m
}
goto cK
V:if bL==2{goto m
}
goto c8
cL:em=ek
goto cM
cN:eo=em
goto cO
cP:aK=eo
goto cQ
cR:if uint64(i)<64{goto c9
}
bP=32-base.I32_clz(base.I32_wrap_i64(i)-1)
da:if uint32(bO)<uint32(bP){goto db
}
ep=bP
dc:aL=ep
goto cT
c9:bP=6
goto da
db:ep=bO
goto dc
cU:er=aK
goto cV
cW:es= -1
goto cX
cY:et=aL-es
goto cZ
c0:bR=ev
goto c1
c2:ew=6
goto c3
c4:ey=am
goto c5
c6:bT= -30
bU=z-eB
hJ= *_i32(a,uint32(d)+uint32(_consts[52]))
if uint32(bU)<=uint32(hJ-1){l=bT
goto c
}
hK= *_i32(a,uint32(d)+uint32(_consts[57]))
if uint32(bU)<=uint32(hK-1){l=bT
goto c
}
hL= *_i32(a,uint32(d)+uint32(_consts[54]))
if uint32(bU)<=uint32(hL-1){l=bT
goto c
}
*_i32(a,uint32(l0)+2340)=d- -64
eC= *_i32(a,uint32(l0)+2172)
if uint32(eC)<uint32(z){goto dd
}
eD=eC
de: *_i32(a,uint32(l0)+2184)=eD
goto c7
dd: *_i32(a,uint32(l0)+2176)=z
*_i32(a,uint32(l0)+2172)=z
hM= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2160)=hM+z
eD=z
goto de
W:eU=S&3
eV=0
if 4<=uint32(S){goto df
}
eY=eV
dg:eZ=eY<<2
b3=bX+eZ
b4=eZ+b0
e0=eU
dh:ij= *_i32(a,uint32(b3))
*_i32(a,uint32(b4))=int32(uint32(ij)>>8)
e1=4
e2=e0-1
if e2!=0{b3=b3+e1
b4=b4+e1
e0=e2
goto dh
}
u=bY
U=bZ
an=S
goto n
cw:h7= *_i32(a,uint32(d)+256)
h8= *_i32(a,uint32(d)+156)
h9= *_i32(a,uint32(l0)+2252)
bX=h8
bY=ei
bZ=l0+2160
S=int32(1)<<(uint(h7)%32)
b0=h9
goto W
S:eN=l0+2160
eO=1
eP= *_i32(a,uint32(d)+256)
eQ=eO<<(uint(eP)%32)
id= *_i32(a,uint32(d)+252)
eR=eO<<(uint(id)%32)
eS= *_i32(a,uint32(d)+156)
eT= *_i32(a,uint32(l0)+2252)
if uint32(eL)<4294967294{e3=eP
e4=eS
b5=eR
b6=eN
b7=eQ
e5=eT
goto cx
}
bX=eS
bY=eR
bZ=eN
S=eQ
b0=eT
goto W
df:aN=0
eW=eV
di:aO=aN+b0
aP=aN+bX
ie= *_i32(a,uint32(aP))
T=8
*_i32(a,uint32(aO))=int32(uint32(ie)>>(uint(T)%32))
b1=4
ig= *_i32(a,uint32(aP+b1))
*_i32(a,uint32(aO+b1))=int32(uint32(ig)>>(uint(T)%32))
ih= *_i32(a,uint32(aP+T))
*_i32(a,uint32(aO+T))=int32(uint32(ih)>>(uint(T)%32))
eX=12
ii= *_i32(a,uint32(aP+eX))
*_i32(a,uint32(aO+eX))=int32(uint32(ii)>>(uint(T)%32))
b2=eW+b1
if S&-4!=b2{aN=aN+16
eW=b2
goto di
}
if eU==0{u=bY
U=bZ
an=S
goto n
}
eY=b2
goto dg
cy:ik= *_i32(a,uint32(l0)+328)
if ik==1{goto f
}
goto cz
cA:if u==0{goto f
}
e8=u&3
e9=0
if 4<=uint32(u){goto dj
}
fc=e9
dk:fd=fc<<2
cc=b8+fd
cd=fd+b9
fe=e8
dl:iq= *_i32(a,uint32(cc))
*_i32(a,uint32(cd))=int32(uint32(iq)>>8)
ff=4
fg=fe-1
if fg!=0{cc=cc+ff
cd=cd+ff
fe=fg
goto dl
}
goto f
dj:aQ=0
fa=e9
dm:aR=aQ+b9
aS=aQ+b8
im= *_i32(a,uint32(aS))
V=8
*_i32(a,uint32(aR))=int32(uint32(im)>>(uint(V)%32))
ca=4
in= *_i32(a,uint32(aS+ca))
*_i32(a,uint32(aR+ca))=int32(uint32(in)>>(uint(V)%32))
io= *_i32(a,uint32(aS+V))
*_i32(a,uint32(aR+V))=int32(uint32(io)>>(uint(V)%32))
fb=12
ip= *_i32(a,uint32(aS+fb))
*_i32(a,uint32(aR+fb))=int32(uint32(ip)>>(uint(V)%32))
cb=fa+ca
if u&-4!=cb{aQ=aQ+16
fa=cb
goto dm
}
if e8==0{goto f
}
fc=cb
goto dk
cB:it= *_i32(a,uint32(l0)+2200)
iu= *_i32(a,uint32(d)+104)
base.MemoryCopy(m,it,iu,an)
goto cC
cD:ce=int32(4)<<(uint(fi)%32)
goto cE
cF:iv= *_i32(a,uint32(l0)+2256)
base.MemoryFill(m,iv,int32(0),ce)
goto cG
cH: *_i32(a,uint32(l0)+572)=fj
goto cI
bn:fl=0
goto bo
bp:iD= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l0)+2448)=iD
j3= *_i64(a,uint32(l2))
*_i64(a,uint32(l0)+2440)=j3
goto bq
ao:fm= -50
iH= *_i32(a,uint32(l0)+2440)
iI= *_i32(a,uint32(l2))
if iH!=iI{p=fm
goto a
}
iJ= *_i32(a,uint32(l0)+2448)
iK= *_i32(a,uint32(l2)+8)
if iJ!=iK{p=fm
goto a
}
goto ap
s:fn=0
aV= *_i32(a,uint32(l2))
if aV!=0{goto dn
}
aW=fn
n=fn
do:aX= *_i32(a,uint32(l1))
if aX!=0{goto dp
}
ao=0
fo=0
dq:if aU==1{goto dr
}
fs=aW
ds:j=fo
k=fs
X:iU= *_i32(a,uint32(l0)+2432)
dt:switch iU{case 0:goto du
case 1:goto dv
case 2:goto dw
default:goto dt
}
dn:iP= *_i32(a,uint32(l2)+8)
iQ= *_i32(a,uint32(l2)+4)
aW=aV+iP
n=aV+iQ
goto do
dp:iR= *_i32(a,uint32(l1)+4)
iS= *_i32(a,uint32(l1)+8)
ao=aX+iR
fo=aX+iS
goto dq
dr:fp= *_i32(a,uint32(l0)+2452)
fq=0
*_i32(a,uint32(l0)+2452)=fq
iT= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=iT-fp
if aW!=0{goto dx
}
fr=fq
dy:fs=fr
goto ds
dx:fr=aW-fp
goto dy
h: *_i32(a,uint32(l1)+8)=aq-aX
*_i32(a,uint32(l2)+8)=ar-aV
f2= *_i32(a,uint32(l0)+300)
jr= *_i32(a,uint32(l0)+2436)
if jr==0{goto dz
}
dA:if f2==1{goto dB
}
dC:jy= *_i32(a,uint32(l0)+304)
if jy==1{goto dD
}
dE:jB= *_i32(a,uint32(l0)+2424)
jC= *_i32(a,uint32(l0)+2428)
C=jB-jC
goto e
Y: *_i32(a,uint32(l0)+2452)=fZ
aq=f0
ar=f1
goto h
dF: *_i64(a,uint32(l0)+608)=0
fY=0
*_i32(a,uint32(l0)+2432)=fY
fZ=fY
f0=cq
f1=cr
goto Y
q:goto dF
Z:cn=ao-j
co=fW-a4
if uint32(cn)<uint32(co){goto dG
}
aa=co
dH:if aa!=0{goto dI
}
fX=a4
dJ: *_i32(a,uint32(l0)+2428)=fX+aa
cp=aa+j
if uint32(cn)<uint32(co){aq=cp
ar=a3
goto h
}
*_i64(a,uint32(l0)+2424)=0
jq= *_i32(a,uint32(l0)+2436)
if jq!=0{cq=cp
cr=a3
goto q
}
*_i32(a,uint32(l0)+2432)=1
j=cp
k=a3
goto X
aa:if uint32(fL)<=uint32(aY){Z=aY
B=j
goto ab
}
ja= *_i32(a,uint32(l0)+304)
if ja==1{Z=aY
B=j
goto ab
}
jb= *_i32(a,uint32(l0)+2420)
jc= *_i32(a,uint32(l0)+2416)
Z=jb
B=jc
ab:if fH!=0{goto dK
}
fS=o+A
cm=base.B2i32(l3==2)&base.B2i32(fS==n)
if cm!=0{goto dL
}
jm=Fn14819(m,l0,B,Z,A,o,0)
a=m.M
jn=m.ExcPending
if jn!=0{goto b
}
a0=jm
dM:if 4294967176<uint32(a0){p=a0
goto a
}
*_i32(a,uint32(l0)+2436)=cm
if A!=0{goto dN
}
fT=0
dO:a1=a0
a2=fT
fU=cm
dP:if j==B{goto dQ
}
*_i64(a,uint32(l0)+2428)=8589934592
*_i32(a,uint32(l0)+2424)=a1
fW=a1
a3=a2
a4=0
goto Z
ac:if uint32(o)<=4278255359{goto dR
}
dS:fL= -72
goto aa
ad:fE=n-ck
fF= *_i32(a,uint32(l0)+600)
if uint32(fE)<uint32(fF){goto dT
}
fG=fF
dU:aY=fD
A=ck
fH=0
o=fG
goto ac
i:fC=ao-j
i7= *_i32(a,uint32(l0)+300)
if i7!=0{fD=fC
ck=ap
goto ad
}
i8= *_i32(a,uint32(l0)+2408)
i9= *_i32(a,uint32(l0)+2404)
aY=fC
A=ap
fH=1
o=i8-i9
goto ac
du:p= -62
goto a
dv:if l3!=2{goto r
}
W=n-k
if uint32(W)<=4278255359{goto dV
}
dW:fw= -72
dX:fx=ao-j
if uint32(fx)<uint32(fw){goto dY
}
dZ:iY= *_i32(a,uint32(l0)+2408)
if iY!=0{goto r
}
ch=Fn14828(m,l0,j,fx,k,W)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto b
}
if 4294967176<uint32(ch){p=ch
goto a
}
*_i32(a,uint32(l0)+2436)=1
cq=ch+j
cr=n
goto q
dw:iV= *_i32(a,uint32(l0)+2424)
iW= *_i32(a,uint32(l0)+2428)
fW=iV
a3=k
a4=iW
goto Z
r:i0= *_i32(a,uint32(l0)+300)
if i0==0{goto d0
}
switch l3{case 0:goto d1
case 1:goto d2
default:}
d3:fD=ao-j
ck=k
goto ad
dV:ft=131072
if uint32(W)<uint32(ft){goto d4
}
fu=0
d5:fv=int32(uint32(W)>>8)+W+fu
if fv!=0{fw=fv
goto dX
}
goto dW
d4:fu=int32(uint32(ft-W)>>11)
goto d5
dY:iX= *_i32(a,uint32(l0)+304)
if iX!=1{goto r
}
goto dZ
d0:i1= *_i32(a,uint32(l0)+2412)
ci= *_i32(a,uint32(l0)+2408)
fy=i1-ci
fz=n-k
if uint32(fy)<uint32(fz){goto d6
}
X=fz
d7:if X!=0{goto d8
}
fA=ci
d9:cj=fA+X
*_i32(a,uint32(l0)+2408)=cj
if k!=0{goto ea
}
Y=0
eb:switch l3{case 0:goto ec
case 1:goto ed
default:ap=Y
goto i
}
d6:X=fy
goto d7
d8:if X!=0{goto ee
}
ef:i3= *_i32(a,uint32(l0)+2408)
fA=i3
goto d9
ee:i2= *_i32(a,uint32(l0)+2396)
base.MemoryCopy(m,i2+ci,k,X)
goto ef
ea:Y=X+k
goto eb
ed:i5= *_i32(a,uint32(l0)+2404)
if cj==i5{aq=j
ar=Y
goto h
}
ap=Y
goto i
ec:i4= *_i32(a,uint32(l0)+2412)
if uint32(i4)<=uint32(cj){ap=Y
goto i
}
aq=j
ar=Y
goto h
d2:if k!=n{goto d3
}
aq=j
ar=n
goto h
d1:fB=n-k
i6= *_i32(a,uint32(l0)+600)
if uint32(i6)<=uint32(fB){ap=k
goto i
}
fZ=fB
f0=j
f1=n
goto Y
dT:fG=fE
goto dU
dR:fI=131072
if uint32(o)<uint32(fI){goto eg
}
fJ=0
eh:fK=int32(uint32(o)>>8)+o+fJ
if fK!=0{fL=fK
goto aa
}
goto dS
eg:fJ=int32(uint32(fI-o)>>11)
goto eh
dK:jd= *_i32(a,uint32(l0)+2396)
je= *_i32(a,uint32(l0)+2404)
fM=jd+je
cl=base.B2i32(l3==2)&base.B2i32(A==n)
if cl!=0{goto ei
}
jh=Fn14819(m,l0,B,Z,fM,o,0)
a=m.M
ji=m.ExcPending
if ji!=0{goto b
}
aZ=jh
ej:if 4294967176<uint32(aZ){p=aZ
goto a
}
*_i32(a,uint32(l0)+2436)=cl
fN= *_i32(a,uint32(l0)+600)
fO= *_i32(a,uint32(l0)+2408)
fP=fN+fO
*_i32(a,uint32(l0)+2412)=fP
jj= *_i32(a,uint32(l0)+2400)
if uint32(jj)<uint32(fP){goto ek
}
fR=fO
el: *_i32(a,uint32(l0)+2404)=fR
a1=aZ
a2=A
fU=cl
goto dP
ei:jf=Fn14828(m,l0,B,Z,fM,o)
a=m.M
jg=m.ExcPending
if jg!=0{goto b
}
aZ=jf
goto ej
ek: *_i32(a,uint32(l0)+2412)=fN
fQ=0
*_i32(a,uint32(l0)+2408)=fQ
fR=fQ
goto el
dL:jk=Fn14828(m,l0,B,Z,A,o)
a=m.M
jl=m.ExcPending
if jl!=0{goto b
}
a0=jk
goto dM
dN:fT=fS
goto dO
dQ:fV=a1+j
if fU==0{j=fV
k=a2
goto X
}
cq=fV
cr=a2
goto q
dG:aa=cn
goto dH
dI:if aa!=0{goto em
}
en:jp= *_i32(a,uint32(l0)+2428)
fX=jp
goto dJ
em:jo= *_i32(a,uint32(l0)+2416)
base.MemoryCopy(m,j,jo+a4,aa)
goto en
dz:if f2==1{goto eo
}
ju= *_i32(a,uint32(l0)+2412)
jv= *_i32(a,uint32(l0)+2408)
f3=ju-jv
if f3!=0{a5=f3
goto ae
}
jw= *_i32(a,uint32(l0)+600)
a5=jw
ae:if 4294967176<uint32(a5){p=a5
goto a
}
goto dA
eo:js= *_i32(a,uint32(l0)+600)
jt= *_i32(a,uint32(l0)+2452)
a5=js-jt
goto ae
dB:jx= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l0)+2448)=jx
j4= *_i64(a,uint32(l2))
*_i64(a,uint32(l0)+2440)=j4
goto dC
dD:jz= *_i32(a,uint32(l1)+4)
jA= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+2456)=jz-jA
goto dE
}
func Fn15214(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var be,L,b,du,bf,dv,P,dw,dx,dy,dz,dA,dB,N,bg,bh int32
var bi,dC,ae,dD,dE,Q,as,dF,bj,bk,c,d,at,af,bl,ag int32
var dG,dH,dI,dJ,dK,dL,l,F,au,dM,t,dN,bm,dO,dP,dQ int32
var dR,dS,bn,dT,dU,bo,bp,av,dV,aw,dW,dX,dY,bq,br,dZ int32
var bs,n,G,d0,d1,d2,d3,d4,d5,bt,bu,ax,d6,ay,d7,d8 int32
var bv,bw,bx,d9,ea,eb,H,by,ec,bz,ed,ee,I,bA,ef,bB int32
var eg,eh,bC,ei,bD,bE,ah,ej,u,ek,bF,el,em,en,eo,ep int32
var bG,eq,er,bH,bI,az,es,aA,et,eu,ev,bJ,bK,ew,bL,o int32
var v,ex,ey,ez,eA,eB,eC,bM,bN,aB,eD,aC,eE,eF,bO,bP int32
var bQ,eG,eH,eI,eJ,eK,R,bR,eL,eM,eN,bS,eO,eP,bT,bU int32
var aD,eQ,aE,eR,eS,bV,bW,eT,ai,w,eU,bX,eV,eW,eX,bY int32
var eY,eZ,bZ,b0,aF,e0,aG,e1,e2,e3,b1,b2,e4,b3,p,k int32
var e5,e6,e7,e8,e9,fa,b4,b5,aH,fb,aI,fc,fd,b6,b7,fe int32
var ff,q,r,b8,b9,fg,fh,fi,S,ca,fj,fk,fl,cb,fm,fn int32
var cc,cd,aJ,fo,aK,fp,fq,ce,cf,fr,g,h,fs,ft,T,fu int32
var fv,fw,fx,fy,cg,ch,aL,fz,aM,fA,fB,ci,cj,ck,fC,fD int32
var fE,fF,U,fG,fH,fI,fJ,fK,fL,cl,cm,aN,fM,aO,fN,fO int32
var cn,co,fP,fQ,fR,V,fS,fT,fU,fV,fW,cp,cq,aP,fX,aQ int32
var fY,fZ,cr,cs,j,O,f0,aR,aS,aT,W,f1,f2,f3,f4,aj int32
var ak,ct,f5,f6,X,cu,f7,f8,f9,cv,ga,gb,cw,cx,aU,gc int32
var aV,gd,ge,cy,cz,gf,f,cA,gg,s,gh,gi,cB,gj,gk,Y int32
var gl,gm,gn,gp,gq,cC,cD,aW,gr,aX,gs,gt,cE,cF,cG,gu int32
var gv,gw,C,gx,Z,gy,gz,gA,gB,cH,cI,aY,gC,cJ,gD,gE int32
var aZ,gF,gG,cK,gH,gI,gJ,gK,cL,gL,gM,gN,gO,al,am,gP int32
var gQ,cM,a0,cN,cO,cP,a1,cQ,aa,cR,gR,cS,gS,gT,cT,a2 int32
var cU,cV,an,gU,gV,gW,ab,gX,gY,gZ,g0,g1,g2,cW,cX,a3 int32
var g3,a4,g4,g5,cY,cZ,g6,g7,a5,c0,c1,c2,y,g8,z,g9 int32
var ha,hb,hc,c3,c4,a6,hd,c5,he,hf,hg,a7,hh,hi,c6,c7 int32
var x,hj,hk,hl,hm,hn,ho,c8,c9,a8,hp,a9,hq,hr,da,db int32
var hs,ht,e,hu,hv,hw,ao,dc,hx,hy,hz,hA,hB,i,hC,ac int32
var hD,hE,hF,hG,dd,de,ba,hH,df,hI,hJ,bb,hK,hL,dg,ad int32
var hM,dh,ap,aq,di,hN,bc,hO,hP,hQ,dj,hR,hS,hT,hU,dk int32
var hV,dl,hW,hX,hY,ar,dm,dn,do,J,dp,hZ,dq,h0,h1,A int32
var B,K,dr,h2,ds,h3,h4,D,E,h5,dt,h6,h7,h8,h9,ia int32
var bd int32
_,_,_=dz,dI,f0
be=0
L=m.G0
b=L+ -64
m.G0=b
du= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(b)+60)=be
*_i32(a,uint32(b)+52)=be
*_i64(a,uint32(b)+44)=0
if du&524288!=0{goto O
}
bf=10000000
P: *_i32(a,uint32(b)+56)=bf
dv= *_i32(a,uint32(l0)+16)
P= *_i32(a,uint32(l0)+36)
dw=int32(*_u8(a,uint32(P)+52))
if dw&64!=0{N=P
goto x
}
dx= *_i32(a,uint32(P)+20)
dy= *_i32(a,uint32(P)+16)
if 249<dx-dy{N=P
goto x
}
dz=Fn15280(m,l0)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
dB= *_i32(a,uint32(l0)+36)
N=dB
x:bg= *_i32(a,uint32(N)+16)
bh=int32(*_u8(a,uint32(bg)))
switch bh-34{case 0,5:goto Q
default:}
bi=0
Fn15278(m,l0,39,bi)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
bd=bi
y:m.G0=b- -64
return bd
O:bf=1000000000
goto P
a:return 0
Q:ae=1
*_i32(a,uint32(b)+40)=ae
*_i32(a,uint32(N)+16)=bg+ae
dD= *_i32(a,uint32(N)+32)
*_i32(a,uint32(N)+32)=dD+ae
dE= *_i32(a,uint32(l0)+212)
if ae<dE{goto i
}
Q=l3&1048574
as=l4|dv
dF= *_i32(a,uint32(l0)+216)
if dF!=0{goto R
}
bj= -7
S:bk=0
c=bk
d=bk
z:at= *_i32(a,uint32(l0)+36)
af= *_i32(a,uint32(at)+16)
bl= *_i32(a,uint32(at)+20)
if uint32(bl)<=uint32(af){goto T
}
if 9<bl-af{l=af
goto A
}
dH=int32(*_u8(a,uint32(at)+52))
if dH&64!=0{l=af
goto A
}
dI=Fn15280(m,l0)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK= *_i32(a,uint32(l0)+36)
dL= *_i32(a,uint32(dK)+16)
l=dL
A:F=int32(*_i8(a,uint32(l)))
if F<0{goto U
}
if F!=38{goto V
}
fh=int32(*_u8(a,uint32(l)+1))
if fh==35{goto W
}
if c<=0{f=c
goto j
}
f6= *_i32(a,uint32(b)+56)
X= *_i32(a,uint32(b)+48)
if uint32(f6-X)<uint32(c){goto X
}
f8= *_i32(a,uint32(b)+52)
if uint32(c)<uint32(f8-X){goto Y
}
if uint32(X^2147483647)<=uint32(c){goto Z
}
gb= *_i32(a,uint32(b)+44)
cw=240
cx=(X+c)<<1
if uint32(cx)<=uint32(cw){goto aa
}
aU=cx
ab:gc= *(*int32)(unsafe.Add(a,_consts[58]))
aV=m.T0[gc].(func(*base.Module,int32,int32)int32)(m,gb,aU)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
if aV==0{goto ac
}
*_i32(a,uint32(b)+52)=aU
*_i32(a,uint32(b)+44)=aV
ge= *_i32(a,uint32(b)+48)
cy=ge
cz=aV
ad:if c!=0{goto ae
}
af:gf= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=gf+c
ag:f=0
j:cA=Fn15215(m,l0)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
if cA==0{goto B
}
s=Fn15213(m,l0,cA,1)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
if s==0{goto B
}
gi= *_i32(a,uint32(s)+48)
if gi==6{goto ah
}
if as!=0{goto ai
}
gL= *_i32(a,uint32(s)+72)
if gL|bj!= -1{goto aj
}
ak:gO= *_i32(a,uint32(s)+76)
al= *_i32(a,uint32(l0)+36)
am= *_i32(a,uint32(al)+64)
if am!=0{goto al
}
am:gQ= *_i32(a,uint32(l0)+444)
cM= *_i32(a,uint32(al)+36)
if am!=0{goto an
}
a0=l0+468
ao:cN= -1
cO= *_i32(a,uint32(a0))
cP=cO+gO
if uint32(cP)<uint32(cO){goto ap
}
a1=cP
aq:cQ=a1+20
if uint32(cQ)<uint32(a1){goto ar
}
aa=cQ
as: *_i32(a,uint32(a0))=aa
cR= *_i32(a,uint32(l0)+480)
if cR==0{goto p
}
if uint32(aa)<1000001{goto p
}
if aa!= -1{goto at
}
au: *_i32(a,uint32(b))=9804892
an=0
Fn15275(m,l0,1,114,3,an,an,an,an,8635152,b)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
gV= *_i32(a,uint32(s)+40)
gW=0
*_u8(a,uint32(gV))=uint8(gW)
i:dt= *_i32(a,uint32(b)+60)
switch dt{case 0:goto q
default:case 2:goto av
}
Fn15278(m,l0,dt,8841945)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
q:h8= *_i32(a,uint32(b)+44)
h9= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[h9].(func(*base.Module,int32))(m,h8)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
bd=0
goto y
R:bj= -5
goto S
T: *_i32(a,uint32(b)+32)=9765761
ag=0
Fn15275(m,l0,1,40,3,ag,ag,ag,ag,8635152,L+-32)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
goto i
d:h5= *_i32(a,uint32(l0)+212)
if h5<=1{c=D
d=E
goto z
}
goto i
c:K= *_i32(a,uint32(l0)+36)
dr= *_i32(a,uint32(K)+16)
h2=int32(*_u8(a,uint32(dr)))
if h2==10{goto aw
}
h4= *_i32(a,uint32(K)+32)
*_i32(a,uint32(K)+32)=h4+1
ax: *_i32(a,uint32(K)+16)=dr+1
D=A
E=B
goto d
C:J= *_i32(a,uint32(l0)+36)
dp= *_i32(a,uint32(J)+16)
hZ=int32(*_u8(a,uint32(dp)))
if hZ==10{goto ay
}
h1= *_i32(a,uint32(J)+32)
*_i32(a,uint32(J)+32)=h1+1
az: *_i32(a,uint32(J)+16)=dp+1
bd=do
goto y
D: *_i32(a,uint32(l2))=dn
do=dm
goto C
r:if l2==0{do=ar
goto C
}
dm=ar
dn=aq|1
goto D
E:dl=0
hW= *_i32(a,uint32(b)+44)
hX= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[hX].(func(*base.Module,int32))(m,hW)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
if l1==0{ar=dl
goto r
}
*_i32(a,uint32(l1))=0
ar=dl
goto r
F:Fn15273(m,l0)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
goto E
aA:dk=1
*_i32(a,uint32(b)+40)=dk
A=c+dk
B=d
goto c
B:hU= *_i32(a,uint32(l0)+212)
if hU<=1{c=f
goto z
}
goto i
aB:if l2==0{goto G
}
hu= *_i32(a,uint32(b)+44)
if hu!=0{goto G
}
if l1!=0{goto aC
}
aD:if Q==0{ao=d
goto s
}
hv= *_i32(a,uint32(b)+40)
if hv==0{ao=d
goto s
}
if c<=0{ao=d
goto s
}
hw= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=hw-1
ao=d|2
s:dc= *_i32(a,uint32(b)+60)
switch dc{case 0:goto H
default:case 2:goto aE
}
Fn15278(m,l0,dc,8841945)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
H:hz= *_i32(a,uint32(b)+44)
hA= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[hA].(func(*base.Module,int32))(m,hz)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
dm=l-c
dn=ao
goto D
b: *_i32(a,uint32(b)+40)=0
D=e
E=d
goto d
U:au=Fn15210(m,l0,l,9758016)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if au==0{goto aF
}
I= *_i32(a,uint32(l0)+36)
bA= *_i32(a,uint32(I)+16)
ef=int32(*_u8(a,uint32(bA)))
if ef==10{goto aG
}
eh= *_i32(a,uint32(I)+32)
*_i32(a,uint32(I)+32)=eh+1
aH: *_i32(a,uint32(I)+16)=au+bA
e=au+c
goto b
aF:t= *_i32(a,uint32(b)+48)
if c<=0{n=t
G=c
goto f
}
dN= *_i32(a,uint32(b)+56)
if uint32(dN-t)<uint32(c){goto aI
}
dP= *_i32(a,uint32(l0)+36)
dQ= *_i32(a,uint32(dP)+16)
dR= *_i32(a,uint32(b)+52)
if uint32(c)<uint32(dR-t){goto aJ
}
if uint32(t^2147483647)<=uint32(c){goto aK
}
dU= *_i32(a,uint32(b)+44)
bo=240
bp=(t+c)<<1
if uint32(bp)<=uint32(bo){goto aL
}
av=bp
aM:dV= *(*int32)(unsafe.Add(a,_consts[58]))
aw=m.T0[dV].(func(*base.Module,int32,int32)int32)(m,dU,av)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if aw==0{goto aN
}
*_i32(a,uint32(b)+52)=av
*_i32(a,uint32(b)+44)=aw
dY= *_i32(a,uint32(b)+48)
bq=aw
br=dY
aO:if c!=0{goto aP
}
aQ:dZ= *_i32(a,uint32(b)+48)
bs=dZ+c
*_i32(a,uint32(b)+48)=bs
n=bs
G=0
f:d0= *_i32(a,uint32(b)+56)
if uint32(d0-n)<=2{goto aR
}
d2= *_i32(a,uint32(b)+52)
if 4<=uint32(d2-n){goto aS
}
if n&-4==2147483644{goto aT
}
d5= *_i32(a,uint32(b)+44)
bt=240
bu=n<<1+6
if uint32(bu)<=uint32(bt){goto aU
}
ax=bu
aV:d6= *(*int32)(unsafe.Add(a,_consts[58]))
ay=m.T0[d6].(func(*base.Module,int32,int32)int32)(m,d5,ax)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if ay==0{goto aW
}
*_i32(a,uint32(b)+52)=ax
*_i32(a,uint32(b)+44)=ay
d8= *_i32(a,uint32(b)+48)
bv=ay
bw=d8
aX:bx=bv+bw
d9=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
*_u8(a,uint32(bx)+2)=uint8(d9)
ea=int32(*(*uint16)(unsafe.Add(a,_consts[61])))
*_u16(a,uint32(bx))=uint16(ea)
eb= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=eb+3
k:H= *_i32(a,uint32(l0)+36)
by= *_i32(a,uint32(H)+16)
ec=int32(*_u8(a,uint32(by)))
if ec==10{goto aY
}
ee= *_i32(a,uint32(H)+32)
*_i32(a,uint32(H)+32)=ee+1
aZ: *_i32(a,uint32(H)+16)=by+1
e=G
goto b
aI:bm=0
dO= *_i32(a,uint32(b)+60)
if dO!=0{n=t
G=bm
goto f
}
*_i32(a,uint32(b)+60)=114
n=t
G=bm
goto f
aJ:dS= *_i32(a,uint32(b)+44)
bq=dS
br=t
goto aO
aK:bn=0
dT= *_i32(a,uint32(b)+60)
if dT!=0{n=t
G=bn
goto f
}
*_i32(a,uint32(b)+60)=114
n=t
G=bn
goto f
aL:av=bo
goto aM
aN: *_i32(a,uint32(b)+60)=2
dX= *_i32(a,uint32(b)+48)
n=dX
G=0
goto f
aP:base.MemoryCopy(m,bq+br,dQ-c,c)
goto aQ
aR:d1= *_i32(a,uint32(b)+60)
if d1!=0{goto k
}
*_i32(a,uint32(b)+60)=114
goto k
aS:d3= *_i32(a,uint32(b)+44)
bv=d3
bw=n
goto aX
aT:d4= *_i32(a,uint32(b)+60)
if d4!=0{goto k
}
*_i32(a,uint32(b)+60)=114
goto k
aU:ax=bt
goto aV
aW: *_i32(a,uint32(b)+60)=2
goto k
aY:bz=1
*_i32(a,uint32(H)+32)=bz
ed= *_i32(a,uint32(H)+28)
*_i32(a,uint32(H)+28)=ed+bz
goto aZ
aG:bB=1
*_i32(a,uint32(I)+32)=bB
eg= *_i32(a,uint32(I)+28)
*_i32(a,uint32(I)+28)=eg+bB
goto aH
V:bC=F&255
if 33<=uint32(F){goto a0
}
bD=bC-9
if int32(1)<<(uint(bD)%32)&8388627!=0{goto a1
}
bE=0
a2:if bE==0{goto a3
}
if Q==0{goto I
}
eJ= *_i32(a,uint32(b)+40)
if eJ==0{goto I
}
if c<=0{ai=c
goto t
}
eK= *_i32(a,uint32(b)+56)
R= *_i32(a,uint32(b)+48)
if uint32(eK-R)<uint32(c){goto a4
}
eM= *_i32(a,uint32(b)+52)
if uint32(c)<uint32(eM-R){goto a5
}
if uint32(R^2147483647)<=uint32(c){goto a6
}
eP= *_i32(a,uint32(b)+44)
bT=240
bU=(R+c)<<1
if uint32(bU)<=uint32(bT){goto a7
}
aD=bU
a8:eQ= *(*int32)(unsafe.Add(a,_consts[58]))
aE=m.T0[eQ].(func(*base.Module,int32,int32)int32)(m,eP,aD)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if aE==0{goto a9
}
*_i32(a,uint32(b)+52)=aD
*_i32(a,uint32(b)+44)=aE
eS= *_i32(a,uint32(b)+48)
bV=eS
bW=aE
ba:if c!=0{goto bb
}
bc:eT= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=eT+c
bd:ai=0
t:q=ai
r=d|2
e: *_i32(a,uint32(b)+40)=1
if F!=13{A=q
B=r
goto c
}
b8= *_i32(a,uint32(l0)+36)
b9= *_i32(a,uint32(b8)+16)
fg=int32(*_u8(a,uint32(b9)+1))
if fg!=10{A=q
B=r
goto c
}
*_i32(a,uint32(b8)+16)=b9+1
A=q
B=r
goto c
a0:if bC==bh{goto aB
}
if F==60{goto be
}
bf: *_i32(a,uint32(b)+40)=0
A=c+1
B=d
goto c
be:Fn15278(m,l0,38,0)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
goto bf
a1:bE=base.B2i32(uint32(bD)<=23)
goto a2
a3: *_i32(a,uint32(b)+16)=9758016
ah=0
Fn15275(m,l0,1,9,3,ah,ah,ah,ah,8635152,L+-48)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
u= *_i32(a,uint32(b)+48)
if c<=0{o=u
v=c
goto g
}
ek= *_i32(a,uint32(b)+56)
if uint32(ek-u)<uint32(c){goto bg
}
em= *_i32(a,uint32(l0)+36)
en= *_i32(a,uint32(em)+16)
eo= *_i32(a,uint32(b)+52)
if uint32(c)<uint32(eo-u){goto bh
}
if uint32(u^2147483647)<=uint32(c){goto bi
}
er= *_i32(a,uint32(b)+44)
bH=240
bI=(u+c)<<1
if uint32(bI)<=uint32(bH){goto bj
}
az=bI
bk:es= *(*int32)(unsafe.Add(a,_consts[58]))
aA=m.T0[es].(func(*base.Module,int32,int32)int32)(m,er,az)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if aA==0{goto bl
}
*_i32(a,uint32(b)+52)=az
*_i32(a,uint32(b)+44)=aA
ev= *_i32(a,uint32(b)+48)
bJ=aA
bK=ev
bm:if c!=0{goto bn
}
bo:ew= *_i32(a,uint32(b)+48)
bL=ew+c
*_i32(a,uint32(b)+48)=bL
o=bL
v=0
g:ex= *_i32(a,uint32(b)+56)
if uint32(ex-o)<=2{goto bp
}
ez= *_i32(a,uint32(b)+52)
if 4<=uint32(ez-o){goto bq
}
if o&-4==2147483644{goto br
}
eC= *_i32(a,uint32(b)+44)
bM=240
bN=o<<1+6
if uint32(bN)<=uint32(bM){goto bs
}
aB=bN
bt:eD= *(*int32)(unsafe.Add(a,_consts[58]))
aC=m.T0[eD].(func(*base.Module,int32,int32)int32)(m,eC,aB)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
if aC==0{goto bu
}
*_i32(a,uint32(b)+52)=aB
*_i32(a,uint32(b)+44)=aC
eF= *_i32(a,uint32(b)+48)
bO=aC
bP=eF
bv:bQ=bO+bP
eG=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
*_u8(a,uint32(bQ)+2)=uint8(eG)
eH=int32(*(*uint16)(unsafe.Add(a,_consts[61])))
*_u16(a,uint32(bQ))=uint16(eH)
eI= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=eI+3
J: *_i32(a,uint32(b)+40)=0
A=v
B=d
goto c
bg:bF=0
el= *_i32(a,uint32(b)+60)
if el!=0{o=u
v=bF
goto g
}
*_i32(a,uint32(b)+60)=114
o=u
v=bF
goto g
bh:ep= *_i32(a,uint32(b)+44)
bJ=ep
bK=u
goto bm
bi:bG=0
eq= *_i32(a,uint32(b)+60)
if eq!=0{o=u
v=bG
goto g
}
*_i32(a,uint32(b)+60)=114
o=u
v=bG
goto g
bj:az=bH
goto bk
bl: *_i32(a,uint32(b)+60)=2
eu= *_i32(a,uint32(b)+48)
o=eu
v=0
goto g
bn:base.MemoryCopy(m,bJ+bK,en-c,c)
goto bo
bp:ey= *_i32(a,uint32(b)+60)
if ey!=0{goto J
}
*_i32(a,uint32(b)+60)=114
*_i32(a,uint32(b)+40)=0
A=v
B=d
goto c
bq:eA= *_i32(a,uint32(b)+44)
bO=eA
bP=o
goto bv
br:eB= *_i32(a,uint32(b)+60)
if eB!=0{goto J
}
*_i32(a,uint32(b)+60)=114
*_i32(a,uint32(b)+40)=0
A=v
B=d
goto c
bs:aB=bM
goto bt
bu: *_i32(a,uint32(b)+60)=2
*_i32(a,uint32(b)+40)=0
A=v
B=d
goto c
I:if F==32{goto aA
}
w= *_i32(a,uint32(b)+48)
if c<=0{p=w
k=c
goto h
}
eU= *_i32(a,uint32(b)+56)
if uint32(eU-w)<uint32(c){goto bw
}
eW= *_i32(a,uint32(b)+52)
if uint32(c)<uint32(eW-w){goto bx
}
if uint32(w^2147483647)<=uint32(c){goto by
}
eZ= *_i32(a,uint32(b)+44)
bZ=240
b0=(w+c)<<1
if uint32(b0)<=uint32(bZ){goto bz
}
aF=b0
bA:e0= *(*int32)(unsafe.Add(a,_consts[58]))
aG=m.T0[e0].(func(*base.Module,int32,int32)int32)(m,eZ,aF)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
if aG==0{goto bB
}
*_i32(a,uint32(b)+52)=aF
*_i32(a,uint32(b)+44)=aG
e3= *_i32(a,uint32(b)+48)
b1=e3
b2=aG
bC:if c!=0{goto bD
}
bE:e4= *_i32(a,uint32(b)+48)
b3=e4+c
*_i32(a,uint32(b)+48)=b3
p=b3
k=0
h:e5= *_i32(a,uint32(b)+56)
if p==e5{goto bF
}
e7= *_i32(a,uint32(b)+52)
if 2<=uint32(e7-p){goto bG
}
if p&-2==2147483646{goto bH
}
fa= *_i32(a,uint32(b)+44)
b4=240
b5=p<<1+2
if uint32(b5)<=uint32(b4){goto bI
}
aH=b5
bJ:fb= *(*int32)(unsafe.Add(a,_consts[58]))
aI=m.T0[fb].(func(*base.Module,int32,int32)int32)(m,fa,aH)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
if aI==0{goto bK
}
*_i32(a,uint32(b)+52)=aH
*_i32(a,uint32(b)+44)=aI
fd= *_i32(a,uint32(b)+48)
b6=fd
b7=aI
bL:fe=32
*_u8(a,uint32(b6+b7))=uint8(fe)
ff= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=ff+1
q=k
r=d
goto e
a4:bR=0
eL= *_i32(a,uint32(b)+60)
if eL!=0{ai=bR
goto t
}
*_i32(a,uint32(b)+60)=114
q=bR
r=d|2
goto e
a5:eN= *_i32(a,uint32(b)+44)
bV=R
bW=eN
goto ba
a6:bS=0
eO= *_i32(a,uint32(b)+60)
if eO!=0{ai=bS
goto t
}
*_i32(a,uint32(b)+60)=114
q=bS
r=d|2
goto e
a7:aD=bT
goto a8
a9: *_i32(a,uint32(b)+60)=2
goto bd
bb:base.MemoryCopy(m,bV+bW,l-c,c)
goto bc
bw:bX=0
eV= *_i32(a,uint32(b)+60)
if eV!=0{p=w
k=bX
goto h
}
*_i32(a,uint32(b)+60)=114
p=w
k=bX
goto h
bx:eX= *_i32(a,uint32(b)+44)
b1=w
b2=eX
goto bC
by:bY=0
eY= *_i32(a,uint32(b)+60)
if eY!=0{p=w
k=bY
goto h
}
*_i32(a,uint32(b)+60)=114
p=w
k=bY
goto h
bz:aF=bZ
goto bA
bB: *_i32(a,uint32(b)+60)=2
e2= *_i32(a,uint32(b)+48)
p=e2
k=0
goto h
bD:base.MemoryCopy(m,b1+b2,l-c,c)
goto bE
bF:e6= *_i32(a,uint32(b)+60)
if e6!=0{q=k
r=d
goto e
}
*_i32(a,uint32(b)+60)=114
q=k
r=d
goto e
bG:e8= *_i32(a,uint32(b)+44)
b6=p
b7=e8
goto bL
bH:e9= *_i32(a,uint32(b)+60)
if e9!=0{q=k
r=d
goto e
}
*_i32(a,uint32(b)+60)=114
q=k
r=d
goto e
bI:aH=b4
goto bJ
bK: *_i32(a,uint32(b)+60)=2
q=k
r=d
goto e
W:if c<=0{g=c
goto l
}
fi= *_i32(a,uint32(b)+56)
S= *_i32(a,uint32(b)+48)
if uint32(fi-S)<uint32(c){goto bM
}
fk= *_i32(a,uint32(b)+52)
if uint32(c)<uint32(fk-S){goto bN
}
if uint32(S^2147483647)<=uint32(c){goto bO
}
fn= *_i32(a,uint32(b)+44)
cc=240
cd=(S+c)<<1
if uint32(cd)<=uint32(cc){goto bP
}
aJ=cd
bQ:fo= *(*int32)(unsafe.Add(a,_consts[58]))
aK=m.T0[fo].(func(*base.Module,int32,int32)int32)(m,fn,aJ)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
if aK==0{goto bR
}
*_i32(a,uint32(b)+52)=aJ
*_i32(a,uint32(b)+44)=aK
fq= *_i32(a,uint32(b)+48)
ce=fq
cf=aK
bS:if c!=0{goto bT
}
bU:fr= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=fr+c
bV:g=0
l:h=Fn15197(m,l0)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
if h==0{goto i
}
if h!=38{goto K
}
if as!=0{goto K
}
ft= *_i32(a,uint32(b)+56)
T= *_i32(a,uint32(b)+48)
if uint32(ft-T)<=4{goto bW
}
fv= *_i32(a,uint32(b)+52)
if 6<=uint32(fv-T){goto bX
}
if 2147483642<=T{goto bY
}
fy= *_i32(a,uint32(b)+44)
cg=240
ch=T<<1+10
if uint32(ch)<=uint32(cg){goto bZ
}
aL=ch
b0:fz= *(*int32)(unsafe.Add(a,_consts[58]))
aM=m.T0[fz].(func(*base.Module,int32,int32)int32)(m,fy,aL)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
if aM==0{goto b1
}
*_i32(a,uint32(b)+52)=aL
*_i32(a,uint32(b)+44)=aM
fB= *_i32(a,uint32(b)+48)
ci=aM
cj=fB
b2:ck=ci+cj
fC=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
*_u8(a,uint32(ck)+4)=uint8(fC)
fD= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(ck))=fD
fE= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=fE+5
e=g
goto b
bM:ca=0
fj= *_i32(a,uint32(b)+60)
if fj!=0{g=ca
goto l
}
*_i32(a,uint32(b)+60)=114
g=ca
goto l
bN:fl= *_i32(a,uint32(b)+44)
ce=S
cf=fl
goto bS
bO:cb=0
fm= *_i32(a,uint32(b)+60)
if fm!=0{g=cb
goto l
}
*_i32(a,uint32(b)+60)=114
g=cb
goto l
bP:aJ=cc
goto bQ
bR: *_i32(a,uint32(b)+60)=2
goto bV
bT:base.MemoryCopy(m,ce+cf,l-c,c)
goto bU
K:if h==32{goto b3
}
fR= *_i32(a,uint32(b)+56)
V= *_i32(a,uint32(b)+48)
if uint32(fR-V)<=3{goto b4
}
fT= *_i32(a,uint32(b)+52)
if 5<=uint32(fT-V){goto b5
}
if 2147483643<=V{goto b6
}
fW= *_i32(a,uint32(b)+44)
cp=240
cq=V<<1+8
if uint32(cq)<=uint32(cp){goto b7
}
aP=cq
b8:fX= *(*int32)(unsafe.Add(a,_consts[58]))
aQ=m.T0[fX].(func(*base.Module,int32,int32)int32)(m,fW,aP)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if aQ==0{goto b9
}
*_i32(a,uint32(b)+52)=aP
*_i32(a,uint32(b)+44)=aQ
fZ= *_i32(a,uint32(b)+48)
cr=fZ
cs=aQ
ca:j=cr+cs
if h<=127{goto cb
}
O=0
if j==O{aj=O
goto u
}
if h<0{aj=O
goto u
}
if 128<=uint32(h){goto cc
}
*_u8(a,uint32(j))=uint8(h)
aj=1
u:ak=aj
v:ct=ak
cd:f5= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=ct+f5
e=g
goto b
bW:fu= *_i32(a,uint32(b)+60)
if fu!=0{e=g
goto b
}
*_i32(a,uint32(b)+60)=114
e=g
goto b
bX:fw= *_i32(a,uint32(b)+44)
ci=fw
cj=T
goto b2
bY:fx= *_i32(a,uint32(b)+60)
if fx!=0{e=g
goto b
}
*_i32(a,uint32(b)+60)=114
e=g
goto b
bZ:aL=cg
goto b0
b1: *_i32(a,uint32(b)+60)=2
e=g
goto b
b3:if Q==0{goto ce
}
fF= *_i32(a,uint32(b)+40)
if fF!=0{*_i32(a,uint32(b)+40)=1
D=g
E=d|2
goto d
}
ce:U= *_i32(a,uint32(b)+48)
fG= *_i32(a,uint32(b)+56)
if U==fG{goto cf
}
fI= *_i32(a,uint32(b)+52)
if 2<=uint32(fI-U){goto cg
}
if U&-2==2147483646{goto ch
}
fL= *_i32(a,uint32(b)+44)
cl=240
cm=U<<1+2
if uint32(cm)<=uint32(cl){goto ci
}
aN=cm
cj:fM= *(*int32)(unsafe.Add(a,_consts[58]))
aO=m.T0[fM].(func(*base.Module,int32,int32)int32)(m,fL,aN)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
if aO==0{goto ck
}
*_i32(a,uint32(b)+52)=aN
*_i32(a,uint32(b)+44)=aO
fO= *_i32(a,uint32(b)+48)
cn=aO
co=fO
cl:fP=32
*_u8(a,uint32(cn+co))=uint8(fP)
fQ= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=fQ+1
L: *_i32(a,uint32(b)+40)=1
D=g
E=d
goto d
cf:fH= *_i32(a,uint32(b)+60)
if fH!=0{goto L
}
*_i32(a,uint32(b)+60)=114
*_i32(a,uint32(b)+40)=1
D=g
E=d
goto d
cg:fJ= *_i32(a,uint32(b)+44)
cn=fJ
co=U
goto cl
ch:fK= *_i32(a,uint32(b)+60)
if fK!=0{goto L
}
*_i32(a,uint32(b)+60)=114
*_i32(a,uint32(b)+40)=1
D=g
E=d
goto d
ci:aN=cl
goto cj
ck: *_i32(a,uint32(b)+60)=2
*_i32(a,uint32(b)+40)=1
D=g
E=d
goto d
b4:fS= *_i32(a,uint32(b)+60)
if fS!=0{e=g
goto b
}
*_i32(a,uint32(b)+60)=114
e=g
goto b
b5:fU= *_i32(a,uint32(b)+44)
cr=V
cs=fU
goto ca
b6:fV= *_i32(a,uint32(b)+60)
if fV!=0{e=g
goto b
}
*_i32(a,uint32(b)+60)=114
e=g
goto b
b7:aP=cp
goto b8
b9: *_i32(a,uint32(b)+60)=2
e=g
goto b
cb: *_u8(a,uint32(j))=uint8(h)
ct=1
goto cd
cc:f0=base.B2i32(uint32(h)<2048)
if uint32(h)<2048{goto cm
}
if uint32(h)<65536{goto cn
}
if 1114111<uint32(h){aj=O
goto u
}
aR=1
aS=240
aT=18
W=12
M:f1=aS|int32(uint32(h)>>(uint(aT)%32))
*_u8(a,uint32(j))=uint8(f1)
f2=int32(uint32(h)>>(uint(W)%32))&63|128
*_u8(a,uint32(j)+1)=uint8(f2)
if uint32(h)<2048{goto co
}
f3=int32(uint32(h)>>(uint(W-6)%32))&63|128
*_u8(a,uint32(j)+2)=uint8(f3)
if aR==0{goto cp
}
f4=int32(uint32(h)>>(uint(W-12)%32))&63|128
*_u8(a,uint32(j)+3)=uint8(f4)
ak=j+4-j
goto v
cm:aR=O
aS=192
aT=6
W=0
goto M
cn:aR=O
aS=224
aT=12
W=6
goto M
co:ak=j+2-j
goto v
cp:ak=j+3-j
goto v
X:cu=0
f7= *_i32(a,uint32(b)+60)
if f7!=0{f=cu
goto j
}
*_i32(a,uint32(b)+60)=114
f=cu
goto j
Y:f9= *_i32(a,uint32(b)+44)
cy=X
cz=f9
goto ad
Z:cv=0
ga= *_i32(a,uint32(b)+60)
if ga!=0{f=cv
goto j
}
*_i32(a,uint32(b)+60)=114
f=cv
goto j
aa:aU=cw
goto ab
ac: *_i32(a,uint32(b)+60)=2
goto ag
ae:base.MemoryCopy(m,cy+cz,l-c,c)
goto af
ah:cB= *_i32(a,uint32(s)+40)
gj=int32(*_u8(a,uint32(cB)))
if gj!=38{goto N
}
if as!=0{goto N
}
gk= *_i32(a,uint32(b)+56)
Y= *_i32(a,uint32(b)+48)
if uint32(gk-Y)<=4{goto cq
}
gm= *_i32(a,uint32(b)+52)
if 6<=uint32(gm-Y){goto cr
}
if 2147483642<=Y{goto cs
}
gq= *_i32(a,uint32(b)+44)
cC=240
cD=Y<<1+10
if uint32(cD)<=uint32(cC){goto ct
}
aW=cD
cu:gr= *(*int32)(unsafe.Add(a,_consts[58]))
aX=m.T0[gr].(func(*base.Module,int32,int32)int32)(m,gq,aW)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
if aX==0{goto cv
}
*_i32(a,uint32(b)+52)=aW
*_i32(a,uint32(b)+44)=aX
gt= *_i32(a,uint32(b)+48)
cE=aX
cF=gt
cw:cG=cE+cF
gu=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
*_u8(a,uint32(cG)+4)=uint8(gu)
gv= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(cG))=gv
gw= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=gw+5
e=f
goto b
N:C= *_i32(a,uint32(s)+44)
gx= *_i32(a,uint32(b)+56)
Z= *_i32(a,uint32(b)+48)
if uint32(gx-Z)<uint32(C){goto cx
}
gz= *_i32(a,uint32(b)+52)
if uint32(gz-Z)<=uint32(C){goto cy
}
aZ=Z
cz:if C!=0{goto cA
}
cK=aZ
cB: *_i32(a,uint32(b)+48)=cK+C
e=f
goto b
cq:gl= *_i32(a,uint32(b)+60)
if gl!=0{e=f
goto b
}
*_i32(a,uint32(b)+60)=114
e=f
goto b
cr:gn= *_i32(a,uint32(b)+44)
cE=gn
cF=Y
goto cw
cs:gp= *_i32(a,uint32(b)+60)
if gp!=0{e=f
goto b
}
*_i32(a,uint32(b)+60)=114
e=f
goto b
ct:aW=cC
goto cu
cv: *_i32(a,uint32(b)+60)=2
e=f
goto b
cx:gy= *_i32(a,uint32(b)+60)
if gy!=0{e=f
goto b
}
*_i32(a,uint32(b)+60)=114
e=f
goto b
cy:if uint32(Z^2147483647)<=uint32(C){goto cC
}
gB= *_i32(a,uint32(b)+44)
cH=240
cI=(Z+C)<<1
if uint32(cI)<=uint32(cH){goto cD
}
aY=cI
cE:gC= *(*int32)(unsafe.Add(a,_consts[58]))
cJ=m.T0[gC].(func(*base.Module,int32,int32)int32)(m,gB,aY)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
if cJ==0{goto cF
}
*_i32(a,uint32(b)+52)=aY
*_i32(a,uint32(b)+44)=cJ
gE= *_i32(a,uint32(b)+48)
aZ=gE
goto cz
cC:gA= *_i32(a,uint32(b)+60)
if gA!=0{e=f
goto b
}
*_i32(a,uint32(b)+60)=114
e=f
goto b
cD:aY=cH
goto cE
cF: *_i32(a,uint32(b)+60)=2
e=f
goto b
cA:if C!=0{goto cG
}
cH:gG= *_i32(a,uint32(b)+48)
cK=gG
goto cB
cG:gF= *_i32(a,uint32(b)+44)
base.MemoryCopy(m,gF+aZ,cB,C)
goto cH
ai:gH= *_i32(a,uint32(s)+40)
gI= *_i32(a,uint32(l0)+40)
gJ=Fn15203(m,l0,L+-20,gH,s,base.B2i32(Q!=0),L+-24,gI,1)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
if gJ!=0{goto cI
}
cL=d
cJ:D=f
E=cL
goto d
cI:cL=d|2
goto cJ
aj:gM= *_i32(a,uint32(l0)+40)
Fn15216(m,l0,s,gM)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
goto ak
p:ab= *_i32(a,uint32(b)+48)
gX= *_i32(a,uint32(b)+56)
if ab==gX{goto cK
}
gZ= *_i32(a,uint32(b)+52)
if 2<=uint32(gZ-ab){goto cL
}
if ab&-2==2147483646{goto cM
}
g2= *_i32(a,uint32(b)+44)
cW=240
cX=ab<<1+2
if uint32(cX)<=uint32(cW){goto cN
}
a3=cX
cO:g3= *(*int32)(unsafe.Add(a,_consts[58]))
a4=m.T0[g3].(func(*base.Module,int32,int32)int32)(m,g2,a3)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
if a4==0{goto cP
}
*_i32(a,uint32(b)+52)=a3
*_i32(a,uint32(b)+44)=a4
g5= *_i32(a,uint32(b)+48)
cY=g5
cZ=a4
cQ:g6=38
*_u8(a,uint32(cY+cZ))=uint8(g6)
g7= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=g7+1
m:a5= *_i32(a,uint32(s)+8)
if a5==0{goto cR
}
c0=Fn37997(m,a5)
a=m.M
c1=0
if c1<c0{goto cS
}
c2=c1
cT:y=c2
cU:g8= *_i32(a,uint32(b)+56)
z= *_i32(a,uint32(b)+48)
if uint32(g8-z)<uint32(y){goto cV
}
ha= *_i32(a,uint32(b)+52)
if uint32(ha-z)<=uint32(y){goto cW
}
a7=z
cX:if y!=0{goto cY
}
c6=a7
cZ:c7=c6+y
*_i32(a,uint32(b)+48)=c7
x=c7
n:hj= *_i32(a,uint32(b)+56)
if x==hj{goto c0
}
hl= *_i32(a,uint32(b)+52)
if 2<=uint32(hl-x){goto c1
}
if x&-2==2147483646{goto c2
}
ho= *_i32(a,uint32(b)+44)
c8=240
c9=x<<1+2
if uint32(c9)<=uint32(c8){goto c3
}
a8=c9
c4:hp= *(*int32)(unsafe.Add(a,_consts[58]))
a9=m.T0[hp].(func(*base.Module,int32,int32)int32)(m,ho,a8)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if a9==0{goto c5
}
*_i32(a,uint32(b)+52)=a8
*_i32(a,uint32(b)+44)=a9
hr= *_i32(a,uint32(b)+48)
da=a9
db=hr
c6:hs=59
*_u8(a,uint32(da+db))=uint8(hs)
ht= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=ht+1
e=f
goto b
al:gP=int32(*_u8(a,uint32(am)+72))
if gP&2!=0{goto p
}
goto am
an:a0=am+76
goto ao
ap:a1=cN
goto aq
ar:aa=cN
goto as
at:gR=base.I32_div_u_s(aa,cR)
cS= -1
gS= *_i32(a,uint32(al)+16)
gT= *_i32(a,uint32(al)+12)
cT=cM+(gS-gT)
if uint32(cT)<uint32(cM){goto c7
}
a2=cT
c8:cU=a2+gQ
if uint32(cU)<uint32(a2){goto c9
}
cV=cU
da:if uint32(gR)<=uint32(cV){goto p
}
goto au
c7:a2=cS
goto c8
c9:cV=cS
goto da
cK:gY= *_i32(a,uint32(b)+60)
if gY!=0{goto m
}
*_i32(a,uint32(b)+60)=114
goto m
cL:g0= *_i32(a,uint32(b)+44)
cY=ab
cZ=g0
goto cQ
cM:g1= *_i32(a,uint32(b)+60)
if g1!=0{goto m
}
*_i32(a,uint32(b)+60)=114
goto m
cN:a3=cW
goto cO
cP: *_i32(a,uint32(b)+60)=2
goto m
cR:y=0
goto cU
cS:c2=c0
goto cT
cV:g9= *_i32(a,uint32(b)+60)
if g9!=0{x=z
goto n
}
*_i32(a,uint32(b)+60)=114
x=z
goto n
cW:if uint32(z^2147483647)<=uint32(y){goto db
}
hc= *_i32(a,uint32(b)+44)
c3=240
c4=(y+z)<<1
if uint32(c4)<=uint32(c3){goto dc
}
a6=c4
dd:hd= *(*int32)(unsafe.Add(a,_consts[58]))
c5=m.T0[hd].(func(*base.Module,int32,int32)int32)(m,hc,a6)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
if c5==0{goto de
}
*_i32(a,uint32(b)+52)=a6
*_i32(a,uint32(b)+44)=c5
hg= *_i32(a,uint32(b)+48)
a7=hg
goto cX
db:hb= *_i32(a,uint32(b)+60)
if hb!=0{x=z
goto n
}
*_i32(a,uint32(b)+60)=114
x=z
goto n
dc:a6=c3
goto dd
de: *_i32(a,uint32(b)+60)=2
hf= *_i32(a,uint32(b)+48)
x=hf
goto n
cY:if y!=0{goto df
}
dg:hi= *_i32(a,uint32(b)+48)
c6=hi
goto cZ
df:hh= *_i32(a,uint32(b)+44)
base.MemoryCopy(m,hh+a7,a5,y)
goto dg
c0:hk= *_i32(a,uint32(b)+60)
if hk!=0{e=f
goto b
}
*_i32(a,uint32(b)+60)=114
e=f
goto b
c1:hm= *_i32(a,uint32(b)+44)
da=hm
db=x
goto c6
c2:hn= *_i32(a,uint32(b)+60)
if hn!=0{e=f
goto b
}
*_i32(a,uint32(b)+60)=114
e=f
goto b
c3:a8=c8
goto c4
c5: *_i32(a,uint32(b)+60)=2
e=f
goto b
G:if 0<c{goto dh
}
di:ad= *_i32(a,uint32(b)+48)
if Q==0{ap=ad
aq=d
goto w
}
hM= *_i32(a,uint32(b)+40)
if hM==0{ap=ad
aq=d
goto w
}
if ad==0{ap=ad
aq=d
goto w
}
dh=ad-1
*_i32(a,uint32(b)+48)=dh
ap=dh
aq=d|2
w:di= *_i32(a,uint32(b)+44)
if di==0{goto dj
}
hQ=0
*_u8(a,uint32(ap+di))=uint8(hQ)
dk:dj= *_i32(a,uint32(b)+60)
switch dj{case 0:goto dl
default:case 2:goto F
}
Fn15278(m,l0,dj,8841945)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
goto E
aC: *_i32(a,uint32(l1))=c
goto aD
aE:Fn15273(m,l0)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
goto H
dh:i=L+ -20
hC= *_i32(a,uint32(i)+12)
ac= *_i32(a,uint32(i)+4)
if uint32(hC-ac)<uint32(c){goto dm
}
hE= *_i32(a,uint32(i)+8)
if uint32(hE-ac)<=uint32(c){goto dn
}
bb=ac
do:if c!=0{goto dp
}
dg=bb
dq: *_i32(a,uint32(i)+4)=dg+c
o:goto di
dm:hD= *_i32(a,uint32(i)+16)
if hD!=0{goto o
}
*_i32(a,uint32(i)+16)=114
goto o
dn:if uint32(ac^2147483647)<=uint32(c){goto dr
}
hG= *_i32(a,uint32(i))
dd=240
de=(ac+c)<<1
if uint32(de)<=uint32(dd){goto ds
}
ba=de
dt:hH= *(*int32)(unsafe.Add(a,_consts[58]))
df=m.T0[hH].(func(*base.Module,int32,int32)int32)(m,hG,ba)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
if df==0{goto du
}
*_i32(a,uint32(i)+8)=ba
*_i32(a,uint32(i))=df
hJ= *_i32(a,uint32(i)+4)
bb=hJ
goto do
dr:hF= *_i32(a,uint32(i)+16)
if hF!=0{goto o
}
*_i32(a,uint32(i)+16)=114
goto o
ds:ba=dd
goto dt
du: *_i32(a,uint32(i)+16)=2
goto o
dp:if c!=0{goto dv
}
dw:hL= *_i32(a,uint32(i)+4)
dg=hL
goto dq
dv:hK= *_i32(a,uint32(i))
base.MemoryCopy(m,hK+bb,l-c,c)
goto dw
dj:hN= *(*int32)(unsafe.Add(a,_consts[64]))
bc=m.T0[hN].(func(*base.Module,int32)int32)(m,1)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
*_i32(a,uint32(b)+44)=bc
if bc!=0{hP=0
*_u8(a,uint32(bc))=uint8(hP)
goto dk
}
*_i32(a,uint32(b)+60)=2
goto F
dl:if l1!=0{goto dx
}
dy:hS= *_i32(a,uint32(b)+44)
ar=hS
goto r
dx:hR= *_i32(a,uint32(b)+48)
*_i32(a,uint32(l1))=hR
goto dy
ay:dq=1
*_i32(a,uint32(J)+32)=dq
h0= *_i32(a,uint32(J)+28)
*_i32(a,uint32(J)+28)=h0+dq
goto az
aw:ds=1
*_i32(a,uint32(K)+32)=ds
h3= *_i32(a,uint32(K)+28)
*_i32(a,uint32(K)+28)=h3+ds
goto ax
av:Fn15273(m,l0)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
goto q
goto q
}
func Fn15219(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,ay,i,l,d,az,aA,aB,aC,aD,aE,T,aF,aG,aH,aI int32
var aJ,aK,x,aL,aM,aN,aO,aP,aQ,U,aR,aS,aT,aU,aV,aW int32
var y,aX,aY,aZ,a0,V,a1,u,a2,a3,z,a4,a5,a6,A,W int32
var a7,a8,B,n,j,X,C,a9,ba,D,Y,Z,aa,O,bb,ab int32
var bc,bd,be,bf,bg,bh,bi,v,ac,bj,bk,bl,E,ad,bm,r int32
var F,G,ae,o,af,bn,ag,bo,bp,ah,bq,p,br,ai,bs,H int32
var bt,bu,bv,bw,aj,bx,I,by,bz,bA,ak,bB,al,bC,am,bD int32
var an,bE,J,g,k,h,ao,bF,b,bG,ap,aq,ar,P,bH,as int32
var bI,bJ,bK,bL,bM,bN,bO,bP,bQ,K,at,f,s,bR,Q,R int32
var S,w,bS,bT,bU,bV,L,N,au,q,av,bW,aw,bX,bY,bZ int32
var b0,b1,t,ax,b2,e int32
_,_,_=aH,aT,bR
c=0
ay=m.G0
i=ay-48
m.G0=i
*_i32(a,uint32(l1))=c
l= *_i32(a,uint32(l0)+36)
d= *_i32(a,uint32(l)+16)
az=int32(*_u8(a,uint32(d)))
switch az-80{case 0:goto s
default:e=c
case 3:goto t
}
b:m.G0=i+48
return e
c:aj=0
bx=m.G0
I=bx-16
m.G0=I
by=int32(*_u8(a,uint32(l0)+362))
bz= *_i32(a,uint32(l0)+36)
bA= *_i32(a,uint32(bz)+16)
ak=int32(*_u8(a,uint32(bA)))
switch ak-34{case 0:al=ak
goto k
default:case 5:goto u
}
Fn15278(m,l0,43,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
t=aj
e:m.G0=I+16
if t!=0{e=t
goto b
}
ax=0
Fn15278(m,l0,70,ax)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
e=ax
goto b
s:aM=int32(*_u8(a,uint32(d)+1))
if aM!=85{e=c
goto b
}
aN=int32(*_u8(a,uint32(d)+2))
if aN!=66{e=c
goto b
}
aO=int32(*_u8(a,uint32(d)+3))
if aO!=76{e=c
goto b
}
aP=int32(*_u8(a,uint32(d)+4))
if aP!=73{e=c
goto b
}
aQ=int32(*_u8(a,uint32(d)+5))
if aQ!=67{e=c
goto b
}
U=6
*_i32(a,uint32(l)+16)=d+U
aR= *_i32(a,uint32(l)+32)
*_i32(a,uint32(l)+32)=aR+U
aS=int32(*_u8(a,uint32(d)+6))
if aS==0{goto v
}
w:aV=Fn15196(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto x
}
y:aY=int32(*_u8(a,uint32(l0)+362))
aZ= *_i32(a,uint32(l0)+36)
a0= *_i32(a,uint32(aZ)+16)
V=int32(*_u8(a,uint32(a0)))
switch V-34{case 0:u=V
goto l
default:case 5:goto z
}
Fn15278(m,l0,43,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
p=0
d: *_i32(a,uint32(l1))=p
if p==0{goto A
}
B:ai=Fn15196(m,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if l2!=0{goto C
}
if ai==0{e=c
goto b
}
bu= *_i32(a,uint32(l0)+36)
bv= *_i32(a,uint32(bu)+16)
bw=int32(*_u8(a,uint32(bv)))
switch bw-34{case 0,5:goto c
default:e=c
goto b
}
t:aA=int32(*_u8(a,uint32(d)+1))
if aA!=89{e=c
goto b
}
aB=int32(*_u8(a,uint32(d)+2))
if aB!=83{e=c
goto b
}
aC=int32(*_u8(a,uint32(d)+3))
if aC!=84{e=c
goto b
}
aD=int32(*_u8(a,uint32(d)+4))
if aD!=69{e=c
goto b
}
aE=int32(*_u8(a,uint32(d)+5))
if aE!=77{e=c
goto b
}
T=6
*_i32(a,uint32(l)+16)=d+T
aF= *_i32(a,uint32(l)+32)
*_i32(a,uint32(l)+32)=aF+T
aG=int32(*_u8(a,uint32(d)+6))
if aG==0{goto D
}
E:aJ=Fn15196(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto c
}
*_i32(a,uint32(i))=9828408
x=0
Fn15275(m,l0,1,65,3,x,x,x,x,8635152,i)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto c
D:aH=Fn15280(m,l0)
a=m.M
aI=m.ExcPending
if aI==0{goto E
}
a:return 0
v:aT=Fn15280(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto w
x: *_i32(a,uint32(i)+32)=9828502
y=0
Fn15275(m,l0,1,65,3,y,y,y,y,8635152,i+32)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto y
l:Fn15283(m,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *(*int32)(unsafe.Add(a,_consts[64]))
z=m.T0[a3].(func(*base.Module,int32)int32)(m,100)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if z!=0{goto F
}
Fn15273(m,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
p=0
goto d
z:u=39
goto l
m:Fn15278(m,l0,44,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
p=ah
goto d
f:ae=0
*_u8(a,uint32(r+F))=uint8(ae)
if G==ae{ah=r
goto m
}
o= *_i32(a,uint32(l0)+36)
af= *_i32(a,uint32(o)+16)
bn=int32(*_u8(a,uint32(af)))
if bn==10{goto G
}
bp= *_i32(a,uint32(o)+32)
*_i32(a,uint32(o)+32)=bp+1
H: *_i32(a,uint32(o)+16)=af+1
p=r
goto d
I:if aY&8!=0{goto J
}
B=50000
K:n=z
j=100
X=A
C=c
L:a9= *_i32(a,uint32(l0)+212)
if 2<=a9{goto M
}
D=C+1
if D<j{goto N
}
if 0<j{goto O
}
O=1
P:bb= *(*int32)(unsafe.Add(a,_consts[58]))
ab=m.T0[bb].(func(*base.Module,int32,int32)int32)(m,n,O)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if ab!=0{v=ab
ac=O
goto n
}
Fn15273(m,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[be].(func(*base.Module,int32))(m,n)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
p=0
goto d
F:a5= *_i32(a,uint32(l0)+36)
a6= *_i32(a,uint32(a5)+16)
A=int32(*_u8(a,uint32(a6)))
W=base.B2i32(u==A)
a7=int32(*_u8(a,uint32(A)+uint32(_consts[65])))
if a7==0{goto Q
}
if A!=u{goto I
}
r=z
F=c
G=W
goto f
Q:r=z
F=c
G=W
goto f
J:B=10000000
goto K
R:r=v
F=D
G=ad
goto f
M:ba=0
*_u8(a,uint32(n+C))=uint8(ba)
ah=n
goto m
n: *_u8(a,uint32(v+C))=uint8(X)
Fn15283(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(l0)+36)
bl= *_i32(a,uint32(bk)+16)
E=int32(*_u8(a,uint32(bl)))
ad=base.B2i32(u==E)
bm=int32(*_u8(a,uint32(E)+uint32(_consts[65])))
if bm==0{r=v
F=D
G=ad
goto f
}
if E!=u{n=v
j=ac
X=E
C=D
goto L
}
goto R
N:v=n
ac=j
goto n
S:Fn15278(m,l0,110,9314273)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[bh].(func(*base.Module,int32))(m,n)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
p=0
goto d
O:if uint32(B)<=uint32(j){goto S
}
Y=1
Z=int32(uint32(j+Y)>>(uint(Y)%32))
if B-Z<j{goto T
}
aa=Z+j
U:O=aa
goto P
T:aa=B
goto U
G:ag=1
*_i32(a,uint32(o)+32)=ag
bo= *_i32(a,uint32(o)+28)
*_i32(a,uint32(o)+28)=bo+ag
goto H
A:Fn15278(m,l0,71,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto B
C:if ai!=0{goto c
}
*_i32(a,uint32(i)+16)=9742922
H=0
Fn15275(m,l0,1,65,3,H,H,H,H,8635152,i+16)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto c
k:Fn15283(m,l0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
am=100
bD= *(*int32)(unsafe.Add(a,_consts[64]))
an=m.T0[bD].(func(*base.Module,int32)int32)(m,am)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if an==0{goto V
}
if by&8!=0{goto W
}
J=50000
X:g=an
k=am
h=aj
Y:ao=Fn15284(m,l0,I+12)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if ao==2097152{goto Z
}
b=ao
aa:if b<=255{goto ab
}
if uint32(b)<55296{goto g
}
if 4294959105<uint32(b-65534){goto g
}
if uint32(b-1114112)<4293918720{goto ac
}
g:if h+5<k{goto ad
}
if 0<k{goto ae
}
P=1
af:bH= *(*int32)(unsafe.Add(a,_consts[58]))
as=m.T0[bH].(func(*base.Module,int32,int32)int32)(m,g,P)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if as!=0{K=as
at=P
goto o
}
bJ= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[bJ].(func(*base.Module,int32))(m,g)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
V:Fn15273(m,l0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
t=0
goto e
u:al=39
goto k
h:Fn15283(m,l0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
t=g
goto e
W:J=10000000
goto X
o:if uint32(b)<=127{goto ag
}
f=K+h
s=0
if f==s{L=s
goto i
}
if b<0{L=s
goto i
}
if 128<=uint32(b){goto ah
}
*_u8(a,uint32(f))=uint8(b)
L=1
i:N=L
j:au=N+h
ai:q= *_i32(a,uint32(l0)+36)
av= *_i32(a,uint32(q)+16)
bW=int32(*_u8(a,uint32(av)))
if bW==10{goto aj
}
bY= *_i32(a,uint32(q)+32)
*_i32(a,uint32(q)+32)=bY+1
ak:bZ= *_i32(a,uint32(I)+12)
*_i32(a,uint32(q)+16)=av+bZ
g=K
k=at
h=au
goto Y
al:Fn15278(m,l0,110,8801761)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[bP].(func(*base.Module,int32))(m,g)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
t=0
goto e
p:Fn15278(m,l0,44,0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
t=g
goto e
ac:bM=0
*_u8(a,uint32(g+h))=uint8(bM)
if uint32(b-57344)<8190{goto h
}
if uint32(b-65536)<1048576{goto h
}
goto p
q:bL=0
*_u8(a,uint32(g+h))=uint8(bL)
goto p
Z:b=65533
goto aa
ab:if b<=31{goto am
}
an:if b!=al{goto g
}
bG=0
*_u8(a,uint32(g+h))=uint8(bG)
goto h
am:if 13<uint32(b){goto q
}
if int32(1)<<(uint(b)%32)&9728==0{goto q
}
goto an
ad:K=g
at=k
goto o
ae:if uint32(J)<=uint32(k){goto al
}
ap=1
aq=int32(uint32(k+ap)>>(uint(ap)%32))
if J-aq<k{goto ao
}
ar=aq+k
ap:P=ar
goto af
ao:ar=J
goto ap
ag: *_u8(a,uint32(K+h))=uint8(b)
au=h+1
goto ai
ah:bR=base.B2i32(uint32(b)<2048)
if uint32(b)<2048{goto aq
}
if uint32(b)<65536{goto ar
}
if 1114111<uint32(b){L=s
goto i
}
Q=1
R=240
S=18
w=12
r:bS=R|int32(uint32(b)>>(uint(S)%32))
*_u8(a,uint32(f))=uint8(bS)
bT=int32(uint32(b)>>(uint(w)%32))&63|128
*_u8(a,uint32(f)+1)=uint8(bT)
if uint32(b)<2048{goto as
}
bU=int32(uint32(b)>>(uint(w-6)%32))&63|128
*_u8(a,uint32(f)+2)=uint8(bU)
if Q==0{goto at
}
bV=int32(uint32(b)>>(uint(w-12)%32))&63|128
*_u8(a,uint32(f)+3)=uint8(bV)
N=f+4-f
goto j
aq:Q=s
R=192
S=6
w=0
goto r
ar:Q=s
R=224
S=12
w=6
goto r
as:N=f+2-f
goto j
at:N=f+3-f
goto j
aj:aw=1
*_i32(a,uint32(q)+32)=aw
bX= *_i32(a,uint32(q)+28)
*_i32(a,uint32(q)+28)=bX+aw
goto ak
}
func Fn15668(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,P,p,q,Q,d,f,x,y,z,R,S,T,U,A,B int32
var C,V,r,W,X,Y,Z,j,k,aa,ab,D,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av int32
var s,E,F,l,aw,G,ax,H,n,g,h,t,ay,az,aA,u int32
var aB,aC,aD,c,I,J,v,K,i,aE,aF,aG,aH,aI,L,w int32
var e,aJ,aK,N,aL,aM,aN,aO,O,o int32
_,_,_,_,_,_,_,_,_,_,_,_=aa,ac,ae,ag,ai,ak,am,ap,ar,at,aH,aJ
b= *_i32(a,uint32(l0)+8)
Fn15344(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
p= -1
q= *_i32(a,uint32(l1)+4)
switch q-9{case 0,4:goto i
default:o=p
}
c:return o
a:return 0
i:if l2==0{goto j
}
d=l2
k:f= *_i32(a,uint32(l0)+12)
if base.B2i32(f&48==0)&base.B2i32(q==13)|f&64!=0{goto l
}
if q==9{goto e
}
if f&48!=0{goto e
}
return 0
j:Q= *_i32(a,uint32(l1)+60)
d=Q
goto k
d:if w==0{goto m
}
e= *_i32(a,uint32(l0)+8)
aJ=Fn15551(m,e)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
N= *_i32(a,uint32(e)+12)
if N!=0{goto n
}
o:O=0
*_i32(a,uint32(l0))=O
o=O
goto c
l:x=0
y= *_i32(a,uint32(l0))
if y==x{goto p
}
A=f
B=x
C=y
q:Fn15660(m,b,l1,C,A&1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
w=B
goto d
p:if d!=0{goto r
}
z=9259183
s:R=Fn15669(m,l0,z)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R<0{o=p
goto c
}
T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(l0)+12)
A=U
B=1
C=T
goto q
r:z=d
goto s
e:r=0
if d==r{j=f
k=r
goto f
}
W= *_i32(a,uint32(l0))
if W!=0{j=f
k=r
goto f
}
X=Fn15669(m,l0,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X<0{o=p
goto c
}
Z= *_i32(a,uint32(l0)+12)
j=Z
k=1
f:if j&2==0{goto t
}
s=j
u:E=int32(uint32(s)>>4)&1
if s&8!=0{v=E
goto g
}
if l1==0{goto v
}
F= *_i32(a,uint32(l1)+12)
if F!=0{goto w
}
x:ax= *_i32(a,uint32(l1)+44)
H=ax
y:n=H
z:if n==0{v=E
goto g
}
g= *_i32(a,uint32(n)+56)
h= *_i32(a,uint32(n)+52)
if g|h==0{c= -1
goto b
}
if h!=0{goto A
}
B:if g!=0{goto C
}
D:c=0
b:I=0
if I<c{goto E
}
J=I
F:v=J
g:K= *_i32(a,uint32(l1)+12)
if K==0{w=k
goto d
}
i=K
G: *_i32(a,uint32(l0)+16)=0
if v!=0{goto H
}
Fn15671(m,l0,i)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
I:aG= *_i32(a,uint32(i)+4)
if 2<=uint32(aG-19){goto J
}
K:L= *_i32(a,uint32(i)+24)
if L!=0{i=L
goto G
}
w=k
goto d
t:aa=Fn15539(m,b,15,9596549)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
D= *_i32(a,uint32(l1)+56)
if D!=0{goto L
}
ae=Fn15539(m,b,3,9433393)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
M:ag=Fn15539(m,b,1,9599225)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if d!=0{goto N
}
O:ao= *_i32(a,uint32(l1)+40)
switch ao{case 0:goto P
case 1:goto Q
default:}
h:at=Fn15539(m,b,3,9790113)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l0)+12)
s=av
goto u
L:ac=Fn15573(m,b,D)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto M
N:ai=Fn15539(m,b,11,9596591)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn15573(m,b,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn15539(m,b,1,9599225)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto O
Q:ar=Fn15539(m,b,17,9583927)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto h
P:ap=Fn15539(m,b,16,9594605)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto h
v:n=0
goto z
w:l=F
R:aw= *_i32(a,uint32(l)+4)
if aw==14{H=l
goto y
}
G= *_i32(a,uint32(l)+24)
if G!=0{l=G
goto R
}
goto x
A:t=1
ay=Fn15581(m,h,9251038)
a=m.M
if ay!=0{c=t
goto b
}
az=Fn15581(m,h,9251003)
a=m.M
if az!=0{c=t
goto b
}
aA=Fn15581(m,h,9251148)
a=m.M
if aA!=0{c=t
goto b
}
goto B
C:u=1
aB=Fn15581(m,g,8997261)
a=m.M
if aB!=0{c=u
goto b
}
aC=Fn15581(m,g,8997070)
a=m.M
if aC!=0{c=u
goto b
}
aD=Fn15581(m,g,8997370)
a=m.M
if aD!=0{c=u
goto b
}
goto D
E:J=c
goto F
H:Fn15670(m,l0,i)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto I
J:aH=Fn15539(m,b,1,9843598)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto K
m:return 0
n:Fn15129(m,N)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(e)+12)=0
aM= *_i32(a,uint32(e)+16)
Fn15073(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=0
*_i32(a,uint32(e)+16)=aO
goto o
}
func Fn15670(m*base.Module,l0 int32,l1 int32){a:=m.M
var eu,ev,ew,y,b,ex,ey,b8,ez,i,q,c,r,z,A,b9 int32
var eA,eB,eC,eD,eE,eF,ca,eG,eH,eI,eJ,cb,eK,eL,eM,cc int32
var cd,ce,eN,eO,eP,eQ,eR,eS,eT,cf,cg,eU,eV,eW,eX,eY int32
var eZ,e0,ch,as,e1,e2,ci,at,cj,au,av,ck,e3,cl,E,e4 int32
var e5,e6,e7,aw,f,B,F,e,s,u,v,w,e8,ax,cm,ay int32
var az,cn,e9,co,G,fa,aA,cp,aB,aC,cq,fb,cr,H,fc,aD int32
var cs,aE,aF,ct,fd,cu,I,fe,aG,cv,aH,aI,cw,ff,cx,J int32
var fg,aJ,cy,aK,aL,cz,fh,cA,K,cB,j,t,k,n,fi,cC int32
var L,cD,aM,aN,cE,fj,cF,N,aO,cG,aP,aQ,cH,fk,cI,O int32
var aR,cJ,aS,aT,cK,fl,cL,P,aU,cM,aV,aW,cN,fm,cO,Q int32
var aX,cP,aY,aZ,cQ,fn,cR,R,a0,cS,a1,a2,cT,fo,cU,S int32
var a3,cV,a4,a5,cW,fp,cX,T,a6,cY,a7,a8,cZ,fq,c0,U int32
var a9,c1,ba,bb,c2,fr,c3,V,fs,ft,fu,fv,fw,fx,fy,fz int32
var fA,c4,fB,fC,fD,fE,fF,bc,c5,bd,be,c6,fG,c7,W,bf int32
var c8,bg,bh,c9,fH,da,X,db,bi,dc,dd,Y,bj,de,bk,bl int32
var df,fI,dg,Z,dh,fJ,aa,fK,bm,di,bn,bo,fL,fM,dj,fN int32
var dk,dl,dm,dn,fO,fP,fQ,do,fR,fS,fT,fU,fV,fW,fX,fY int32
var fZ,dp,f0,f1,f2,bp,bq,dq,f3,x,f4,dr,br,ds,bs,bt int32
var dt,f5,du,ab,f6,d,f7,dv,bu,bv,dw,f8,dx,ac,dy,dz int32
var bw,bx,dA,f9,dB,ad,by,dC,bz,bA,dD,ga,dE,ae,bB,dF int32
var bC,bD,dG,gb,dH,af,dI,bE,bF,dJ,gc,dK,ag,dL,bG,bH int32
var dM,gd,dN,ah,dO,bI,bJ,dP,ge,dQ,ai,dR,dS,bK,bL,dT int32
var gf,dU,aj,bM,dV,bN,bO,dW,gg,dX,ak,bP,dY,bQ,bR,dZ int32
var gh,d0,al,d1,bS,bT,d2,gi,d3,am,d4,bU,bV,d5,gj,d6 int32
var an,d7,bW,bX,d8,gk,d9,ao,g,h,gl,gm,gn,gp,gq,gr int32
var gs,gt,gu,gv,ea,gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,gG int32
var eb,ec,gH,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR,gS,gT,gU int32
var gV,bY,gW,ed,bZ,gX,ee,gY,gZ,b0,ef,g0,ap,g1,eg,g2 int32
var g3,g4,eh,g5,g6,g7,g8,g9,ha,hb,hc,hd,he,hf,hg,hh int32
var hi,hj,hk,hl,hm,hn,ho,hp,hq,hr,hs,ht,hu,hv,hw,hx int32
var hy,hz,hA,hB,hC,aq,ei,hD,hE,ej,o,p,ek,hF,hG,hH int32
var hI,b1,hJ,hK,hL,hM,C,ar,hN,hO,hP,hQ,hR,hS,hT,hU int32
var el,b2,l,b3,D,b4,hV,hW,hX,em,hY,hZ,b5,en,eo,h0 int32
var ep,h1,h2,b6,h3,h4,eq,er,h5,h6,h7,h8,es,et,h9,ia int32
var ib,ic,id,ie,ig,ih,ii,b7 int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=eB,eN,eS,eU,eW,eZ,e6,fs,fv,fx,fz,fC,fS,fV,fY,f0
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gl,gn,gr,gu,gw,gy,gA,gD,gF,gH,gJ,gM,gO,gQ,gS,gU
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gY,g6,g9,hc,hf,hi,hk,hm,hp,hs,hu,hw,hz,hB,hD,hH
_,_,_,_,_,_,_,_,_,_,_,_=hJ,hL,hO,hQ,hS,hW,h5,h7,h9,ib,ie,ih
eu=m.G0
ev=m.G4
if eu-ev<65536{goto ah
}
ew=m.G0
y=ew-16
m.G0=y
if l1==0{goto X
}
b= *_i32(a,uint32(l0)+8)
ex= *_i32(a,uint32(l0)+20)
ey= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=ey|16
b8=l0+24
ez= *_i32(a,uint32(l1)+20)
q=ez
r=l1
A=0
i=q
c=r
z=A
j:b9= *_i32(a,uint32(c)+4)
if b9!=11{goto ai
}
eF= *_i32(a,uint32(c)+20)
if eF!=i{goto b
}
ca= *_i32(a,uint32(c)+12)
if ca!=0{q=c
r=ca
i=q
c=r
goto j
}
b:if l1==c{goto X
}
b2=c
b3=i
b4=z
el=b2
l=b3
D=b4
aj:hV= *_i32(a,uint32(l0)+20)
if hV==1{goto ak
}
al:em= *_i32(a,uint32(el)+24)
if em!=0{q=l
r=em
A=D
i=q
c=r
z=A
goto j
}
hY= *_i32(a,uint32(l)+20)
hZ= *_i32(a,uint32(l)+4)
if hZ!=1{b7=D
goto Y
}
b5= *_i32(a,uint32(l0)+16)
if 0<b5{goto am
}
eo=b5
an:h0= *_i32(a,uint32(l0)+20)
if h0!=1{goto k
}
ep= *_i32(a,uint32(l0)+12)
if ep&512!=0{goto k
}
if ep&1024==0{goto ao
}
b6=eo
ap:h3= *_i32(a,uint32(l0)+8)
h4= *_i32(a,uint32(l0)+92)
eq= *_i32(a,uint32(l0)+88)
if b6<eq{goto aq
}
er=eq
ar:h5=Fn15539(m,h3,h4*er,b8)
a=m.M
h6=m.ExcPending
if h6!=0{goto a
}
k:h7=Fn15539(m,b,2,9437774)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
es= *_i32(a,uint32(l)+36)
if es==0{goto Z
}
et= *_i32(a,uint32(es)+12)
if et==0{goto Z
}
h9=Fn15573(m,b,et)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
ib=Fn15539(m,b,1,9362624)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
Z:id= *_i32(a,uint32(l)+8)
ie=Fn15573(m,b,id)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
ih=Fn15539(m,b,1,9358281)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
if l!=D{b7=D
goto Y
}
*_i32(a,uint32(l0)+20)=ex
b7=0
Y:if l1!=l{b2=l
b3=hY
b4=b7
el=b2
l=b3
D=b4
goto aj
}
X:m.G0=y+16
return
ah:base.Wasm_trap_unreachable()
for{}
as:Fn15676(m,l0,c)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
goto b
at:aq= *_i32(a,uint32(c)+40)
if aq!=0{goto au
}
av:hD=Fn15539(m,b,12,9357587)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
goto b
aw:hw=Fn15539(m,b,1,9582293)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
hy= *_i32(a,uint32(c)+8)
hz=Fn15573(m,b,hy)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
hB=Fn15539(m,b,1,9360477)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
goto b
ax:ho= *_i32(a,uint32(c)+40)
if ho==0{goto b
}
hp=Fn15539(m,b,4,9510581)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
hr= *_i32(a,uint32(c)+40)
hs=Fn15573(m,b,hr)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
hu=Fn15539(m,b,3,9357934)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
goto b
ay:g8= *_i32(a,uint32(c)+40)
g9=Fn15539(m,b,2,9335456)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
hb= *_i32(a,uint32(c)+8)
hc=Fn15573(m,b,hb)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if g8!=0{goto az
}
hm=Fn15539(m,b,2,9357749)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
goto b
aA:ap= *_i32(a,uint32(c)+40)
if ap==0{goto b
}
g1= *_i32(a,uint32(c)+8)
if g1!=24056021{goto aB
}
g6=Fn15573(m,b,ap)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
goto b
aC:if l1==c{goto i
}
eJ= *_i32(a,uint32(l0)+20)
if eJ!=1{goto i
}
cb= *_i32(a,uint32(l0)+12)
if cb&512!=0{goto i
}
if cb&1024==0{goto aD
}
aE:eL= *_i32(a,uint32(l0)+8)
eM= *_i32(a,uint32(l0)+92)
cc= *_i32(a,uint32(l0)+16)
cd= *_i32(a,uint32(l0)+88)
if cc<cd{goto aF
}
ce=cd
aG:eN=Fn15539(m,eL,eM*ce,b8)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
i:eP= *_i32(a,uint32(c)+20)
if eP==i{goto aa
}
eQ= *_i32(a,uint32(c)+12)
if eQ==0{goto aa
}
Fn15670(m,l0,c)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
goto b
aH:Fn15675(m,b,c)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
goto b
aI:Fn15674(m,l0,c)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
goto b
aJ:Fn15673(m,b,c)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
goto b
ai:switch b9-1{case 0:goto aC
case 1:goto as
case 2:goto aA
case 3:goto at
case 4:goto aw
default:goto b
case 6:goto ay
case 7:goto ax
case 8,12:goto aK
case 13:case 14:goto aJ
case 15:goto aI
case 16:goto aH
case 17:goto aL
}
Fn15672(m,l0,c)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
goto b
aL:Fn15663(m,b,c,l0)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
goto b
aK:eA= *_i32(a,uint32(l0))
eB=Fn15668(m,l0,c,eA)
a=m.M
eC=m.ExcPending
if eC==0{goto b
}
a:return
aD:eK= *(*int32)(unsafe.Add(a,_consts[66]))
if eK==0{goto i
}
goto aE
aF:ce=cc
goto aG
aa:eS=Fn15539(m,b,1,9359045)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
cf= *_i32(a,uint32(c)+36)
if cf==0{goto ab
}
cg= *_i32(a,uint32(cf)+12)
if cg==0{goto ab
}
eU=Fn15573(m,b,cg)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW=Fn15539(m,b,1,9362624)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
ab:eY= *_i32(a,uint32(c)+8)
eZ=Fn15573(m,b,eY)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
ch= *_i32(a,uint32(c)+48)
if ch!=0{goto aM
}
aN:at= *_i32(a,uint32(c)+8)
cj=8792282
if at==cj{goto aO
}
if at==0{goto aP
}
au=at
av=cj
aQ:ck=int32(*_u8(a,uint32(au)))
e3=int32(*_u8(a,uint32(av)))
if ck!=e3{goto aR
}
cl=1
if ck!=0{au=au+cl
av=av+cl
goto aQ
}
E=1
l:if E==0{goto m
}
e4= *_i32(a,uint32(c)+36)
if e4!=0{goto m
}
e5= *_i32(a,uint32(c)+48)
if e5!=0{goto m
}
e6=Fn15573(m,b,9594768)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
m:aw= *_i32(a,uint32(c)+44)
if aw==0{goto n
}
f= *_i32(a,uint32(aw)+20)
B= *_i32(a,uint32(l0)+8)
F=0
e=aw
s=F
u=F
v=F
w=F
aS:e8= *_i32(a,uint32(e)+36)
if e8!=0{goto o
}
ax= *_i32(a,uint32(e)+8)
cm=9021539
if ax==cm{goto aT
}
if ax==0{goto aU
}
ay=ax
az=cm
aV:cn=int32(*_u8(a,uint32(ay)))
e9=int32(*_u8(a,uint32(az)))
if cn!=e9{goto aW
}
co=1
if cn!=0{ay=ay+co
az=az+co
goto aV
}
G=1
p:if G!=0{goto aX
}
fa= *_i32(a,uint32(e)+36)
if fa!=0{goto o
}
aA= *_i32(a,uint32(e)+8)
cp=8939413
if aA==cp{goto aY
}
if aA==0{goto aZ
}
aB=aA
aC=cp
a0:cq=int32(*_u8(a,uint32(aB)))
fb=int32(*_u8(a,uint32(aC)))
if cq!=fb{goto a1
}
cr=1
if cq!=0{aB=aB+cr
aC=aC+cr
goto a0
}
H=1
q:if H!=0{goto a2
}
fc= *_i32(a,uint32(e)+36)
if fc!=0{goto o
}
aD= *_i32(a,uint32(e)+8)
cs=8859716
if aD==cs{goto a3
}
if aD==0{goto a4
}
aE=aD
aF=cs
a5:ct=int32(*_u8(a,uint32(aE)))
fd=int32(*_u8(a,uint32(aF)))
if ct!=fd{goto a6
}
cu=1
if ct!=0{aE=aE+cu
aF=aF+cu
goto a5
}
I=1
r:if I!=0{goto a7
}
fe= *_i32(a,uint32(e)+36)
if fe==0{j=s
t=u
k=v
n=w
goto f
}
o:aG= *_i32(a,uint32(e)+8)
cv=8859716
if aG==cv{goto a8
}
if aG==0{goto a9
}
aH=aG
aI=cv
ba:cw=int32(*_u8(a,uint32(aH)))
ff=int32(*_u8(a,uint32(aI)))
if cw!=ff{goto bb
}
cx=1
if cw!=0{aH=aH+cx
aI=aI+cx
goto ba
}
J=1
s:if J==0{j=s
t=u
k=v
n=w
goto f
}
fg= *_i32(a,uint32(e)+36)
aJ= *_i32(a,uint32(fg)+12)
cy=8792038
if aJ==cy{goto bc
}
if aJ==0{goto bd
}
aK=aJ
aL=cy
be:cz=int32(*_u8(a,uint32(aK)))
fh=int32(*_u8(a,uint32(aL)))
if cz!=fh{goto bf
}
cA=1
if cz!=0{aK=aK+cA
aL=aL+cA
goto be
}
K=1
t:if K!=0{goto bg
}
cB=s
bh:j=cB
t=u
k=v
n=w
f:Fn15676(m,l0,e)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
cC= *_i32(a,uint32(e)+24)
if cC!=0{e=cC
s=j
u=t
v=k
w=n
goto aS
}
if n==0{goto g
}
if t!=0{goto g
}
if f==0{goto g
}
L= *_i32(a,uint32(f)+8)
if L==0{goto g
}
cD=9154951
if L==cD{goto bi
}
if L==0{goto bj
}
aM=L
aN=cD
bk:cE=int32(*_u8(a,uint32(aM)))
fj=int32(*_u8(a,uint32(aN)))
if cE!=fj{goto bl
}
cF=1
if cE!=0{aM=aM+cF
aN=aN+cF
goto bk
}
N=1
u:if N!=0{goto e
}
aO= *_i32(a,uint32(f)+8)
cG=8696614
if aO==cG{goto bm
}
if aO==0{goto bn
}
aP=aO
aQ=cG
bo:cH=int32(*_u8(a,uint32(aP)))
fk=int32(*_u8(a,uint32(aQ)))
if cH!=fk{goto bp
}
cI=1
if cH!=0{aP=aP+cI
aQ=aQ+cI
goto bo
}
O=1
v:if O!=0{goto e
}
aR= *_i32(a,uint32(f)+8)
cJ=8438235
if aR==cJ{goto bq
}
if aR==0{goto br
}
aS=aR
aT=cJ
bs:cK=int32(*_u8(a,uint32(aS)))
fl=int32(*_u8(a,uint32(aT)))
if cK!=fl{goto bt
}
cL=1
if cK!=0{aS=aS+cL
aT=aT+cL
goto bs
}
P=1
w:if P!=0{goto e
}
aU= *_i32(a,uint32(f)+8)
cM=8859785
if aU==cM{goto bu
}
if aU==0{goto bv
}
aV=aU
aW=cM
bw:cN=int32(*_u8(a,uint32(aV)))
fm=int32(*_u8(a,uint32(aW)))
if cN!=fm{goto bx
}
cO=1
if cN!=0{aV=aV+cO
aW=aW+cO
goto bw
}
Q=1
x:if Q!=0{goto e
}
aX= *_i32(a,uint32(f)+8)
cP=8695529
if aX==cP{goto by
}
if aX==0{goto bz
}
aY=aX
aZ=cP
bA:cQ=int32(*_u8(a,uint32(aY)))
fn=int32(*_u8(a,uint32(aZ)))
if cQ!=fn{goto bB
}
cR=1
if cQ!=0{aY=aY+cR
aZ=aZ+cR
goto bA
}
R=1
y:if R!=0{goto e
}
a0= *_i32(a,uint32(f)+8)
cS=8510929
if a0==cS{goto bC
}
if a0==0{goto bD
}
a1=a0
a2=cS
bE:cT=int32(*_u8(a,uint32(a1)))
fo=int32(*_u8(a,uint32(a2)))
if cT!=fo{goto bF
}
cU=1
if cT!=0{a1=a1+cU
a2=a2+cU
goto bE
}
S=1
z:if S!=0{goto e
}
a3= *_i32(a,uint32(f)+8)
cV=8772937
if a3==cV{goto bG
}
if a3==0{goto bH
}
a4=a3
a5=cV
bI:cW=int32(*_u8(a,uint32(a4)))
fp=int32(*_u8(a,uint32(a5)))
if cW!=fp{goto bJ
}
cX=1
if cW!=0{a4=a4+cX
a5=a5+cX
goto bI
}
T=1
A:if T!=0{goto e
}
a6= *_i32(a,uint32(f)+8)
cY=8933358
if a6==cY{goto bK
}
if a6==0{goto bL
}
a7=a6
a8=cY
bM:cZ=int32(*_u8(a,uint32(a7)))
fq=int32(*_u8(a,uint32(a8)))
if cZ!=fq{goto bN
}
c0=1
if cZ!=0{a7=a7+c0
a8=a8+c0
goto bM
}
U=1
B:if U!=0{goto e
}
a9= *_i32(a,uint32(f)+8)
c1=8932629
if a9==c1{goto bO
}
if a9==0{goto bP
}
ba=a9
bb=c1
bQ:c2=int32(*_u8(a,uint32(ba)))
fr=int32(*_u8(a,uint32(bb)))
if c2!=fr{goto bR
}
c3=1
if c2!=0{ba=ba+c3
bb=bb+c3
goto bQ
}
V=1
C:if V==0{goto g
}
e:fs=Fn15539(m,B,5,9596877)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
Fn15677(m,l0,n)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
fv=Fn15539(m,B,1,9599225)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
g:if k==0{goto ac
}
if j!=0{goto ac
}
fx=Fn15539(m,B,11,9596603)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
c4=k
bS:Fn15677(m,l0,c4)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
fC=Fn15539(m,B,1,9599225)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
n:if i==0{goto h
}
fE= *_i32(a,uint32(i)+20)
fF= *_i32(a,uint32(c)+32)
if fE!=fF{goto h
}
bc= *_i32(a,uint32(c)+8)
c5=9090332
if bc==c5{goto bT
}
if bc==0{goto bU
}
bd=bc
be=c5
bV:c6=int32(*_u8(a,uint32(bd)))
fG=int32(*_u8(a,uint32(be)))
if c6!=fG{goto bW
}
c7=1
if c6!=0{bd=bd+c7
be=be+c7
goto bV
}
W=1
D:if W==0{goto h
}
bf= *_i32(a,uint32(i)+8)
c8=8792282
if bf==c8{goto bX
}
if bf==0{goto bY
}
bg=bf
bh=c8
bZ:c9=int32(*_u8(a,uint32(bg)))
fH=int32(*_u8(a,uint32(bh)))
if c9!=fH{goto b0
}
da=1
if c9!=0{bg=bg+da
bh=bh+da
goto bZ
}
X=1
E:if X==0{goto h
}
db=1
bi=0
dc= *_i32(a,uint32(c)+12)
if dc==bi{bp=db
bq=bi
goto F
}
dd=c+12
Y=dc
b1:bj= *_i32(a,uint32(Y)+8)
de=9141379
if bj==de{goto b2
}
if bj==0{goto b3
}
bk=bj
bl=de
b4:df=int32(*_u8(a,uint32(bk)))
fI=int32(*_u8(a,uint32(bl)))
if df!=fI{goto b5
}
dg=1
if df!=0{bk=bk+dg
bl=bl+dg
goto b4
}
Z=1
G:if Z==0{goto H
}
dh=Fn15422(m,Y,8438028,0,y+12)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
if dh<0{goto b6
}
if dh!=0{goto H
}
bm= *_i32(a,uint32(y)+12)
di=8924402
if bm!=di{goto b7
}
b8:dm=0
b9:dn=dm
ca:fO= *_i32(a,uint32(y)+12)
fP= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[fP].(func(*base.Module,int32))(m,fO)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
if dn==0{goto h
}
H:do= *_i32(a,uint32(Y)+24)
if do!=0{Y=do
goto b1
}
fR= *_i32(a,uint32(dd))
if fR==0{bp=db
bq=bi
goto F
}
fS=Fn15539(m,b,1,9358281)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
fU= *_i32(a,uint32(l0)+20)
if fU==1{goto cb
}
cc:fY=Fn15573(m,b,9358343)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
dp= *_i32(a,uint32(l0))
if dp==0{goto cd
}
f0=Fn15573(m,b,dp)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
ce:gU=Fn15539(m,b,4,9357917)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
bY=dd
cf:gW= *_i32(a,uint32(l0)+20)
if gW!=1{b0=z
goto ad
}
ed= *_i32(a,uint32(bY))
if ed!=0{goto cg
}
ch:gY=Fn15539(m,b,1,9843598)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
b0=z
ad:ef= *_i32(a,uint32(l0)+16)
if 0<=ef{goto ci
}
cj:g0= *_i32(a,uint32(bY))
q=c
r=g0
A=b0
i=q
c=r
z=A
goto j
aM:as=ch
ck:e1= *_i32(a,uint32(l0)+8)
Fn15663(m,e1,as,l0)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
ci= *_i32(a,uint32(as))
if ci!=0{as=ci
goto ck
}
goto aN
aO:E=1
goto l
aP:E=0
goto l
aR:E=0
goto l
aT:G=1
goto p
aU:G=0
goto p
aW:G=0
goto p
aX:j=s
t=e
k=v
n=w
goto f
aY:H=1
goto q
aZ:H=0
goto q
a1:H=0
goto q
a2:j=s
t=u
k=v
n=e
goto f
a3:I=1
goto r
a4:I=0
goto r
a6:I=0
goto r
a7:j=s
t=u
k=e
n=w
goto f
a8:J=1
goto s
a9:J=0
goto s
bb:J=0
goto s
bc:K=1
goto t
bd:K=0
goto t
bf:K=0
goto t
bg:cB=e
goto bh
bi:N=1
goto u
bj:N=0
goto u
bl:N=0
goto u
bm:O=1
goto v
bn:O=0
goto v
bp:O=0
goto v
bq:P=1
goto w
br:P=0
goto w
bt:P=0
goto w
bu:Q=1
goto x
bv:Q=0
goto x
bx:Q=0
goto x
by:R=1
goto y
bz:R=0
goto y
bB:R=0
goto y
bC:S=1
goto z
bD:S=0
goto z
bF:S=0
goto z
bG:T=1
goto A
bH:T=0
goto A
bJ:T=0
goto A
bK:U=1
goto B
bL:U=0
goto B
bN:U=0
goto B
bO:V=1
goto C
bP:V=0
goto C
bR:V=0
goto C
ac:if j==0{goto n
}
if k!=0{goto n
}
fz=Fn15539(m,B,7,9596615)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
c4=j
goto bS
cd:gS=Fn15539(m,b,5,9370927)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
goto ce
cl:gQ=Fn15539(m,b,1,9358281)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
bY=c+12
goto cf
F:dq= *_i32(a,uint32(c)+36)
if dq!=0{goto cm
}
cn:x=0
if c==x{h= -1
goto c
}
f4= *_i32(a,uint32(c)+4)
if f4!=1{g=x
goto d
}
dr= *_i32(a,uint32(c)+36)
if dr!=0{goto co
}
cp:f6= *_i32(a,uint32(c)+12)
if f6!=0{g=x
goto d
}
d= *_i32(a,uint32(c)+8)
if d==0{g=x
goto d
}
f7=int32(*_u8(a,uint32(d)))
switch f7-97{case 0:goto cq
case 1:goto cr
case 2:goto cs
default:g=x
case 5:goto ct
case 7:goto cu
case 8:goto cv
case 11:goto cw
case 12:goto cx
case 15:goto cy
}
d:h=g
c:if bq^1|base.B2i32(h!=1)!=0{goto ae
}
gl=Fn15539(m,b,3,9357918)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
goto b
h:f2= *_i32(a,uint32(c)+12)
if f2!=0{goto cl
}
bp=0
bq=1
goto F
bT:W=1
goto D
bU:W=0
goto D
bW:W=0
goto D
bX:X=1
goto E
bY:X=0
goto E
b0:X=0
goto E
b2:Z=1
goto G
b3:Z=0
goto G
b5:Z=0
goto G
b6:if b!=0{goto cz
}
cA:aa=0
Fn15147(m,aa,aa,aa,7,aa)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
goto H
cz: *_i32(a,uint32(b)+28)=2
goto cA
b7:if bm==0{goto cB
}
bn=bm
bo=di
cC:fL=int32(*_u8(a,uint32(bn)))
fM=int32(*_u8(a,uint32(fL)+uint32(_consts[67])))
dj=int32(*_u8(a,uint32(bo)))
fN=int32(*_u8(a,uint32(dj)+uint32(_consts[67])))
dk=fM-fN
if dk!=0{dm=dk
goto b9
}
dl=1
if dj!=0{bn=bn+dl
bo=bo+dl
goto cC
}
goto b8
cB:dn= -1
goto ca
cb:fV=Fn15539(m,b,1,9843598)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
Fn15678(m,l0)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
goto cc
ae:gn=Fn15539(m,b,1,9358281)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
if bp==0{goto af
}
gq= *_i32(a,uint32(l0)+20)
if gq==1{goto cD
}
cE:gu=Fn15573(m,b,9358343)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
ea= *_i32(a,uint32(l0))
if ea!=0{goto cF
}
gy=Fn15539(m,b,5,9370927)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
cG:gA=Fn15539(m,b,4,9357917)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
gC= *_i32(a,uint32(l0)+20)
if gC!=1{goto af
}
gD=Fn15539(m,b,1,9843598)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
af:gF=Fn15539(m,b,2,9437774)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
eb= *_i32(a,uint32(c)+36)
if eb==0{goto ag
}
ec= *_i32(a,uint32(eb)+12)
if ec==0{goto ag
}
gH=Fn15573(m,b,ec)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
gJ=Fn15539(m,b,1,9362624)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
ag:gL= *_i32(a,uint32(c)+8)
gM=Fn15573(m,b,gL)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
gO=Fn15539(m,b,1,9358281)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
goto b
cm:f3= *_i32(a,uint32(dq)+12)
if f3!=0{goto ae
}
goto cn
co:br= *_i32(a,uint32(dr)+8)
ds=8792167
if br==ds{goto cH
}
if br==0{goto cI
}
bs=br
bt=ds
cJ:dt=int32(*_u8(a,uint32(bs)))
f5=int32(*_u8(a,uint32(bt)))
if dt!=f5{goto cK
}
du=1
if dt!=0{bs=bs+du
bt=bt+du
goto cJ
}
ab=1
I:if ab==0{g=x
goto d
}
goto cp
cH:ab=1
goto I
cI:ab=0
goto I
cK:ab=0
goto I
cy:d7=8781093
if d==d7{goto cL
}
if d==0{goto cM
}
bW=d
bX=d7
cN:d8=int32(*_u8(a,uint32(bW)))
gk=int32(*_u8(a,uint32(bX)))
if d8!=gk{goto cO
}
d9=1
if d8!=0{bW=bW+d9
bX=bX+d9
goto cN
}
ao=1
J:g=base.B2i32(ao!=0)
goto d
cx:d4=9141379
if d==d4{goto cP
}
if d==0{goto cQ
}
bU=d
bV=d4
cR:d5=int32(*_u8(a,uint32(bU)))
gj=int32(*_u8(a,uint32(bV)))
if d5!=gj{goto cS
}
d6=1
if d5!=0{bU=bU+d6
bV=bV+d6
goto cR
}
an=1
K:h=base.B2i32(an!=0)
goto c
cw:d1=8808059
if d==d1{goto cT
}
if d==0{goto cU
}
bS=d
bT=d1
cV:d2=int32(*_u8(a,uint32(bS)))
gi=int32(*_u8(a,uint32(bT)))
if d2!=gi{goto cW
}
d3=1
if d2!=0{bS=bS+d3
bT=bT+d3
goto cV
}
am=1
L:h=base.B2i32(am!=0)
goto c
cv:dR=1
dS=8859785
if d==dS{goto cX
}
if d==0{goto cY
}
bK=d
bL=dS
cZ:dT=int32(*_u8(a,uint32(bK)))
gf=int32(*_u8(a,uint32(bL)))
if dT!=gf{goto c0
}
dU=1
if dT!=0{bK=bK+dU
bL=bL+dU
goto cZ
}
aj=1
M:if aj!=0{g=dR
goto d
}
bM= *_i32(a,uint32(c)+8)
dV=8452663
if bM==dV{goto c1
}
if bM==0{goto c2
}
bN=bM
bO=dV
c3:dW=int32(*_u8(a,uint32(bN)))
gg=int32(*_u8(a,uint32(bO)))
if dW!=gg{goto c4
}
dX=1
if dW!=0{bN=bN+dX
bO=bO+dX
goto c3
}
ak=1
N:if ak!=0{g=dR
goto d
}
bP= *_i32(a,uint32(c)+8)
dY=8428329
if bP==dY{goto c5
}
if bP==0{goto c6
}
bQ=bP
bR=dY
c7:dZ=int32(*_u8(a,uint32(bQ)))
gh=int32(*_u8(a,uint32(bR)))
if dZ!=gh{goto c8
}
d0=1
if dZ!=0{bQ=bQ+d0
bR=bR+d0
goto c7
}
al=1
O:h=base.B2i32(al!=0)
goto c
cu:dO=8652653
if d==dO{goto c9
}
if d==0{goto da
}
bI=d
bJ=dO
db:dP=int32(*_u8(a,uint32(bI)))
ge=int32(*_u8(a,uint32(bJ)))
if dP!=ge{goto dc
}
dQ=1
if dP!=0{bI=bI+dQ
bJ=bJ+dQ
goto db
}
ai=1
P:h=base.B2i32(ai!=0)
goto c
ct:dL=8933358
if d==dL{goto dd
}
if d==0{goto de
}
bG=d
bH=dL
df:dM=int32(*_u8(a,uint32(bG)))
gd=int32(*_u8(a,uint32(bH)))
if dM!=gd{goto dg
}
dN=1
if dM!=0{bG=bG+dN
bH=bH+dN
goto df
}
ah=1
Q:h=base.B2i32(ah!=0)
goto c
cs:dI=8788202
if d==dI{goto dh
}
if d==0{goto di
}
bE=d
bF=dI
dj:dJ=int32(*_u8(a,uint32(bE)))
gc=int32(*_u8(a,uint32(bF)))
if dJ!=gc{goto dk
}
dK=1
if dJ!=0{bE=bE+dK
bF=bF+dK
goto dj
}
ag=1
R:h=base.B2i32(ag!=0)
goto c
cr:dy=1
dz=8682150
if d==dz{goto dl
}
if d==0{goto dm
}
bw=d
bx=dz
dn:dA=int32(*_u8(a,uint32(bw)))
f9=int32(*_u8(a,uint32(bx)))
if dA!=f9{goto do
}
dB=1
if dA!=0{bw=bw+dB
bx=bx+dB
goto dn
}
ad=1
S:if ad!=0{g=dy
goto d
}
by= *_i32(a,uint32(c)+8)
dC=8908005
if by==dC{goto dp
}
if by==0{goto dq
}
bz=by
bA=dC
dr:dD=int32(*_u8(a,uint32(bz)))
ga=int32(*_u8(a,uint32(bA)))
if dD!=ga{goto ds
}
dE=1
if dD!=0{bz=bz+dE
bA=bA+dE
goto dr
}
ae=1
T:if ae!=0{g=dy
goto d
}
bB= *_i32(a,uint32(c)+8)
dF=8478766
if bB==dF{goto dt
}
if bB==0{goto du
}
bC=bB
bD=dF
dv:dG=int32(*_u8(a,uint32(bC)))
gb=int32(*_u8(a,uint32(bD)))
if dG!=gb{goto dw
}
dH=1
if dG!=0{bC=bC+dH
bD=bD+dH
goto dv
}
af=1
U:h=base.B2i32(af!=0)
goto c
cq:dv=9153951
if d==dv{goto dx
}
if d==0{goto dy
}
bu=d
bv=dv
dz:dw=int32(*_u8(a,uint32(bu)))
f8=int32(*_u8(a,uint32(bv)))
if dw!=f8{goto dA
}
dx=1
if dw!=0{bu=bu+dx
bv=bv+dx
goto dz
}
ac=1
V:h=base.B2i32(ac!=0)
goto c
dx:ac=1
goto V
dy:ac=0
goto V
dA:ac=0
goto V
dl:ad=1
goto S
dm:ad=0
goto S
do:ad=0
goto S
dp:ae=1
goto T
dq:ae=0
goto T
ds:ae=0
goto T
dt:af=1
goto U
du:af=0
goto U
dw:af=0
goto U
dh:ag=1
goto R
di:ag=0
goto R
dk:ag=0
goto R
dd:ah=1
goto Q
de:ah=0
goto Q
dg:ah=0
goto Q
c9:ai=1
goto P
da:ai=0
goto P
dc:ai=0
goto P
cX:aj=1
goto M
cY:aj=0
goto M
c0:aj=0
goto M
c1:ak=1
goto N
c2:ak=0
goto N
c4:ak=0
goto N
c5:al=1
goto O
c6:al=0
goto O
c8:al=0
goto O
cT:am=1
goto L
cU:am=0
goto L
cW:am=0
goto L
cP:an=1
goto K
cQ:an=0
goto K
cS:an=0
goto K
cL:ao=1
goto J
cM:ao=0
goto J
cO:ao=0
goto J
cD:gr=Fn15539(m,b,1,9843598)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
Fn15678(m,l0)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
goto cE
cF:gw=Fn15573(m,b,ea)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
goto cG
cg:bZ=ed
dB:gX= *_i32(a,uint32(bZ)+4)
switch gX-3{case 0,2:goto dC
default:}
ee= *_i32(a,uint32(bZ)+24)
if ee!=0{bZ=ee
goto dB
}
goto ch
dC: *_i32(a,uint32(l0)+20)=0
b0=c
goto ad
ci: *_i32(a,uint32(l0)+16)=ef+1
goto cj
aB:eg= *_i32(a,uint32(l0)+96)
if eg!=0{goto dD
}
g3= *_i32(a,uint32(l0)+8)
g4= *_i32(a,uint32(l0))
if g4!=0{goto dE
}
eh=2
dF:Fn15538(m,g3,ap,-1,eh)
a=m.M
g5=m.ExcPending
if g5!=0{goto a
}
goto b
dD:Fn15572(m,b,ap,eg)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
goto b
dE:eh=0
goto dF
az:he= *_i32(a,uint32(c)+40)
if he!=0{goto dG
}
dH:hk=Fn15539(m,b,2,9357749)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
goto b
dG:hf=Fn15539(m,b,1,9718121)
a=m.M
hg=m.ExcPending
if hg!=0{goto a
}
hh= *_i32(a,uint32(c)+40)
hi=Fn15573(m,b,hh)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
goto dH
dI:ej=ei
o=aq
p=aq
dJ:ek=ej&255
if ek!=93{goto dK
}
hF=int32(*_u8(a,uint32(o)+1))
if hF!=93{goto dL
}
hG=int32(*_u8(a,uint32(o)+2))
if hG!=62{goto dM
}
hH=Fn15539(m,b,9,9165883)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
b1=o+2
hJ=Fn15539(m,b,b1-p,p)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
hL=Fn15539(m,b,3,9357596)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
C=b1
ar=b1
W:hN=int32(*_u8(a,uint32(C)+1))
ej=hN
o=C+1
p=ar
goto dJ
au:ei=int32(*_u8(a,uint32(aq)))
if ei!=0{goto dI
}
goto av
dN:if o==p{goto b
}
hO=Fn15539(m,b,9,9165883)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
hQ=Fn15573(m,b,p)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
hS=Fn15539(m,b,3,9357596)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
goto b
dK:if ek==0{goto dN
}
C=o
ar=p
goto W
dL:C=o
ar=p
goto W
dM:C=o
ar=p
goto W
ak:hW=Fn15539(m,b,1,9843598)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
goto al
am:en=b5-1
*_i32(a,uint32(l0)+16)=en
eo=en
goto an
ao:h1= *(*int32)(unsafe.Add(a,_consts[66]))
if h1==0{goto k
}
h2= *_i32(a,uint32(l0)+16)
b6=h2
goto ap
aq:er=b6
goto ar
}
func Fn15671(m*base.Module,l0 int32,l1 int32){a:=m.M
var aD,aE,aF,aG,k,aH,b,c,g,i,h,j,l,G,aI,aJ int32
var aK,aL,aM,H,aN,aO,aP,aQ,I,aR,aS,aT,J,K,L,aU int32
var aV,aW,aX,aY,aZ,a0,N,O,a1,a2,a3,a4,a5,a6,a7,P int32
var t,a8,a9,Q,R,u,ba,S,T,U,bb,bc,bd,be,bf,bg int32
var bh,V,W,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,X,v int32
var bt,Y,bu,p,bv,bw,bx,by,bz,Z,bA,q,bB,aa,bC,bD int32
var bE,ab,bF,bG,bH,bI,ac,bJ,bK,bL,ad,ae,af,bM,bN,bO int32
var bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4 int32
var b5,b6,b7,b8,ag,b9,ca,cb,ah,ai,aj,cc,cd,ce,cf,cg int32
var ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,r,ak,ct,cu int32
var al,e,f,am,cv,cw,cx,cy,w,cz,cA,cB,cC,n,s,cD int32
var cE,cF,cG,cH,cI,cJ,cK,cL,x,y,d,z,o,A,cM,cN int32
var cO,cP,an,cQ,cR,B,ao,ap,cS,aq,cT,cU,C,cV,cW,ar int32
var as,cX,cY,cZ,c0,at,au,c1,c2,c3,c4,c5,c6,c7,c8,av int32
var c9,da,aw,db,D,E,ax,dc,dd,ay,az,de,df,aA,aB,aC int32
var dg,dh,F,di int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aJ,aU,aZ,a1,a3,a6,bd,bg,bi,bk,bn,br,bv,by,bG,bM
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bP,bS,bX,b0,b2,b6,cc,cf,ci,ck,cm,cp,cr,ct,cx,cz
_,_,_,_,_,_,_,_,_,_,_,_,_=cB,cE,cG,cI,cO,cX,cZ,c1,c3,c6,c9,de,dg
aD=m.G0
aE=m.G4
if aD-aE<65536{goto s
}
aF=m.G0
m.G0=aF-32
if l1==0{goto k
}
aG= *_i32(a,uint32(l0)+20)
k=l0+24
aH= *_i32(a,uint32(l1)+20)
b= *_i32(a,uint32(l0)+8)
g=l1
h=aH
l=0
c=g
i=h
j=l
f:G= *_i32(a,uint32(c)+4)
if G!=11{goto t
}
aM= *_i32(a,uint32(c)+20)
if aM!=i{goto b
}
H= *_i32(a,uint32(c)+12)
if H!=0{g=H
h=c
c=g
i=h
goto f
}
b:if l1==c{goto k
}
y=c
z=i
A=j
x=y
d=z
o=A
u:cM= *_i32(a,uint32(l0)+20)
if cM!=1{goto l
}
cN= *_i32(a,uint32(x)+4)
if uint32(cN-19)<2{goto l
}
cO=Fn15539(m,b,1,9843598)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
l:an= *_i32(a,uint32(x)+24)
if an!=0{g=an
h=d
l=o
c=g
i=h
j=l
goto f
}
cQ= *_i32(a,uint32(d)+20)
cR= *_i32(a,uint32(d)+4)
if cR!=1{F=o
goto m
}
B= *_i32(a,uint32(l0)+16)
if 0<B{goto v
}
ap=B
w:cS= *_i32(a,uint32(l0)+20)
if cS!=1{goto g
}
aq= *_i32(a,uint32(l0)+12)
if aq&512!=0{goto g
}
if aq&1024==0{goto x
}
C=ap
y:cV= *_i32(a,uint32(l0)+8)
cW= *_i32(a,uint32(l0)+92)
ar= *_i32(a,uint32(l0)+88)
if C<ar{goto z
}
as=ar
A:cX=Fn15539(m,cV,cW*as,k)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
g:cZ=Fn15539(m,b,2,9437774)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
at= *_i32(a,uint32(d)+36)
if at==0{goto n
}
au= *_i32(a,uint32(at)+12)
if au==0{goto n
}
c1=Fn15573(m,b,au)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
c3=Fn15539(m,b,1,9362624)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
n:c5= *_i32(a,uint32(d)+8)
c6=Fn15573(m,b,c5)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8= *_i32(a,uint32(l0)+20)
if c8!=2{goto h
}
av= *_i32(a,uint32(l0)+8)
if av==0{goto h
}
c9=Fn15539(m,av,1,9843598)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
aw= *_i32(a,uint32(l0)+16)
if aw<=0{goto h
}
db= *_i32(a,uint32(l0)+88)
D=0
E=db
ax=aw
B:dc= *_i32(a,uint32(l0)+8)
dd= *_i32(a,uint32(l0)+92)
ay=ax-D
if ay<E{goto C
}
az=E
D:de=Fn15539(m,dc,dd*az,k)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
aA= *_i32(a,uint32(l0)+88)
aB=aA+D
aC= *_i32(a,uint32(l0)+16)
if aB<aC{D=aB
E=aA
ax=aC
goto B
}
h:dg=Fn15539(m,b,1,9358281)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
if d!=o{F=o
goto m
}
*_i32(a,uint32(l0)+20)=aG
F=0
m:if d!=l1{y=d
z=cQ
A=F
x=y
d=z
o=A
goto u
}
k:di=m.G0
m.G0=di+32
return
s:base.Wasm_trap_unreachable()
for{}
E:Fn15663(m,b,c,l0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
goto b
F:Fn15676(m,l0,c)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
goto b
G:r= *_i32(a,uint32(c)+40)
if r!=0{goto H
}
I:ct=Fn15539(m,b,12,9357587)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
goto b
J:cm=Fn15539(m,b,1,9582293)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *_i32(a,uint32(c)+8)
cp=Fn15573(m,b,co)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
cr=Fn15539(m,b,1,9360477)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto b
K:if l1==c{goto c
}
b8= *_i32(a,uint32(l0)+20)
if b8!=1{goto c
}
ag= *_i32(a,uint32(l0)+12)
if ag&512!=0{goto c
}
if ag&1024==0{goto L
}
M:ca= *_i32(a,uint32(l0)+8)
cb= *_i32(a,uint32(l0)+92)
ah= *_i32(a,uint32(l0)+16)
ai= *_i32(a,uint32(l0)+88)
if ah<ai{goto N
}
aj=ai
O:cc=Fn15539(m,ca,cb*aj,k)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
c:ce= *_i32(a,uint32(c)+40)
if ce==0{goto b
}
cf=Fn15539(m,b,4,9510581)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(c)+40)
ci=Fn15573(m,b,ch)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck=Fn15539(m,b,3,9357934)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto b
P:if l1==c{goto d
}
bI= *_i32(a,uint32(l0)+20)
if bI!=1{goto d
}
ac= *_i32(a,uint32(l0)+12)
if ac&512!=0{goto d
}
if ac&1024==0{goto Q
}
R:bK= *_i32(a,uint32(l0)+8)
bL= *_i32(a,uint32(l0)+92)
ad= *_i32(a,uint32(l0)+16)
ae= *_i32(a,uint32(l0)+88)
if ad<ae{goto S
}
af=ae
T:bM=Fn15539(m,bK,bL*af,k)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
d:bO= *_i32(a,uint32(c)+40)
bP=Fn15539(m,b,2,9335456)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(c)+8)
bS=Fn15573(m,b,bR)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bO!=0{goto U
}
b4= *_i32(a,uint32(l0)+20)
if b4==2{goto V
}
W:b6=Fn15539(m,b,2,9357749)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto b
X:q= *_i32(a,uint32(c)+40)
if q==0{goto b
}
bB= *_i32(a,uint32(c)+8)
if bB!=24056021{goto Y
}
bG=Fn15573(m,b,q)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto b
Z:if l1==c{goto e
}
aQ= *_i32(a,uint32(l0)+20)
if aQ!=1{goto e
}
I= *_i32(a,uint32(l0)+12)
if I&512!=0{goto e
}
if I&1024==0{goto aa
}
ab:aS= *_i32(a,uint32(l0)+8)
aT= *_i32(a,uint32(l0)+92)
J= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(l0)+88)
if J<K{goto ac
}
L=K
ad:aU=Fn15539(m,aS,aT*L,k)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e:aW= *_i32(a,uint32(c)+20)
if aW==i{goto o
}
aX= *_i32(a,uint32(c)+12)
if aX==0{goto o
}
Fn15671(m,l0,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
ae:Fn15675(m,b,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
af:Fn15674(m,l0,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
ag:Fn15673(m,b,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
t:switch G-1{case 0:goto Z
case 1:goto F
case 2:goto X
case 3:goto G
case 4:goto J
default:goto b
case 6:goto P
case 7:goto K
case 8,12:goto ah
case 13:case 14:goto ag
case 15:goto af
case 16:goto ae
case 17:goto E
}
Fn15672(m,l0,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
ah:aI= *_i32(a,uint32(l0))
aJ=Fn15668(m,l0,c,aI)
a=m.M
aK=m.ExcPending
if aK==0{goto b
}
a:return
aa:aR= *(*int32)(unsafe.Add(a,_consts[66]))
if aR==0{goto e
}
goto ab
ac:L=J
goto ad
o:aZ=Fn15539(m,b,1,9359045)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
N= *_i32(a,uint32(c)+36)
if N==0{goto p
}
O= *_i32(a,uint32(N)+12)
if O==0{goto p
}
a1=Fn15573(m,b,O)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=Fn15539(m,b,1,9362624)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
p:a5= *_i32(a,uint32(c)+8)
a6=Fn15573(m,b,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
P= *_i32(a,uint32(c)+48)
if P!=0{goto ai
}
aj:R= *_i32(a,uint32(c)+44)
if R!=0{goto ak
}
al:T= *_i32(a,uint32(c)+12)
if T==0{goto am
}
X= *_i32(a,uint32(l0)+20)
switch X-1{case 0:goto an
case 1:goto q
default:p=j
}
i:bv=Fn15539(m,b,1,9358281)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(l0)+20)
if bx==1{goto ao
}
ap:Z= *_i32(a,uint32(l0)+16)
if 0<=Z{goto aq
}
ar:bA= *_i32(a,uint32(c)+12)
g=bA
h=c
l=p
c=g
i=h
j=l
goto f
ai:t=P
as:a8= *_i32(a,uint32(l0)+8)
Fn15663(m,a8,t,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Q= *_i32(a,uint32(t))
if Q!=0{t=Q
goto as
}
goto aj
ak:u=R
at:Fn15676(m,l0,u)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
S= *_i32(a,uint32(u)+24)
if S!=0{u=S
goto at
}
goto al
am:U= *_i32(a,uint32(l0)+20)
bb=int32(*_u8(a,uint32(l0)+12))
if bb&4==0{goto au
}
if U==2{goto av
}
aw:bg=Fn15539(m,b,3,9437773)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
V= *_i32(a,uint32(c)+36)
if V==0{goto r
}
W= *_i32(a,uint32(V)+12)
if W==0{goto r
}
bi=Fn15573(m,b,W)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn15539(m,b,1,9362624)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
r:bm= *_i32(a,uint32(c)+8)
bn=Fn15573(m,b,bm)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(l0)+20)
if bp==2{goto ax
}
ay:br=Fn15539(m,b,1,9358281)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto b
au:if U==2{goto az
}
aA:bd=Fn15539(m,b,2,9357919)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
az:Fn15664(m,l0,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto aA
av:Fn15664(m,l0,1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto aw
ax:Fn15664(m,l0,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto ay
q:Fn15664(m,l0,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
p=j
goto i
an:v=T
aB:bt= *_i32(a,uint32(v)+4)
if uint32(bt-3)<=2{goto aC
}
Y= *_i32(a,uint32(v)+24)
if Y!=0{v=Y
goto aB
}
if X!=2{p=j
goto i
}
goto q
aC: *_i32(a,uint32(l0)+20)=0
p=c
goto i
ao:by=Fn15539(m,b,1,9843598)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto ap
aq: *_i32(a,uint32(l0)+16)=Z+1
goto ar
Y:aa= *_i32(a,uint32(l0)+96)
if aa!=0{goto aD
}
bD= *_i32(a,uint32(l0)+8)
bE= *_i32(a,uint32(l0))
if bE!=0{goto aE
}
ab=2
aF:Fn15538(m,bD,q,-1,ab)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto b
aD:Fn15572(m,b,q,aa)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto b
aE:ab=0
goto aF
Q:bJ= *(*int32)(unsafe.Add(a,_consts[66]))
if bJ==0{goto d
}
goto R
S:af=ad
goto T
U:bU= *_i32(a,uint32(c)+40)
if bU!=0{goto aG
}
aH:b2=Fn15539(m,b,2,9357749)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto b
aG:bV= *_i32(a,uint32(l0)+20)
if bV==2{goto aI
}
bX=Fn15539(m,b,1,9718121)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aJ:bZ= *_i32(a,uint32(c)+40)
b0=Fn15573(m,b,bZ)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto aH
aI:Fn15664(m,l0,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto aJ
V:Fn15664(m,l0,0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto W
L:b9= *(*int32)(unsafe.Add(a,_consts[66]))
if b9==0{goto c
}
goto M
N:aj=ah
goto O
aK:al=ak
e=r
f=r
aL:am=al&255
if am!=93{goto aM
}
cv=int32(*_u8(a,uint32(e)+1))
if cv!=93{goto aN
}
cw=int32(*_u8(a,uint32(e)+2))
if cw!=62{goto aO
}
cx=Fn15539(m,b,9,9165883)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
w=e+2
cz=Fn15539(m,b,w-f,f)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB=Fn15539(m,b,3,9357596)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
n=w
s=w
j:cD=int32(*_u8(a,uint32(n)+1))
al=cD
e=n+1
f=s
goto aL
H:ak=int32(*_u8(a,uint32(r)))
if ak!=0{goto aK
}
goto I
aP:if e==f{goto b
}
cE=Fn15539(m,b,9,9165883)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG=Fn15573(m,b,f)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI=Fn15539(m,b,3,9357596)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
goto b
aM:if am==0{goto aP
}
n=e
s=f
goto j
aN:n=e
s=f
goto j
aO:n=e
s=f
goto j
v:ao=B-1
*_i32(a,uint32(l0)+16)=ao
ap=ao
goto w
x:cT= *(*int32)(unsafe.Add(a,_consts[66]))
if cT==0{goto g
}
cU= *_i32(a,uint32(l0)+16)
C=cU
goto y
z:as=C
goto A
C:az=ay
goto D
}
func Fn15672(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,i,j,k,l,n,o,p,q,r,s,t,u,v,w,x int32
var d,y,z,A,B,C,D,E,F,G,H,I,e,f,J,K int32
var L,N,g,c,O,h,P,Q int32
_,_,_,_,_,_,_,_=i,l,p,t,w,F,H,P
if l1==0{goto c
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto c
}
i=Fn15539(m,b,10,9609053)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
k= *_i32(a,uint32(l1)+8)
l=Fn15573(m,b,k)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(l1)+52)
if o!=0{goto f
}
v= *_i32(a,uint32(l1)+56)
if v==0{goto g
}
w=Fn15539(m,b,8,9608263)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=l1+56
h:y= *_i32(a,uint32(d))
Fn15574(m,b,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g:A= *_i32(a,uint32(l1)+48)
if A!=0{goto b
}
B= *_i32(a,uint32(l1)+40)
if B!=0{goto b
}
C= *_i32(a,uint32(l1)+44)
if C!=0{goto b
}
D= *_i32(a,uint32(l1)+36)
if D!=0{goto b
}
E= *_i32(a,uint32(l1)+60)
if E!=0{goto b
}
F=Fn15539(m,b,1,9358281)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
c:return
a:return
f:p=Fn15539(m,b,8,9609296)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *_i32(a,uint32(l1)+52)
Fn15574(m,b,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn15539(m,b,1,9718121)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d=l1+56
goto h
b:H=Fn15539(m,b,3,9774524)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e= *_i32(a,uint32(l1)+36)
if e==0{goto d
}
f= *_i32(a,uint32(l1)+32)
if f!=0{goto i
}
j:Fn15180(m,e,10395,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d:L= *_i32(a,uint32(l0)+20)
N= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=4294967295
g= *_i32(a,uint32(l1)+12)
if g!=0{goto k
}
e: *_i32(a,uint32(l0)+16)=N
*_i32(a,uint32(l0)+20)=L
P=Fn15539(m,b,2,9357597)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
i:J= *_i32(a,uint32(f)+44)
if J!=l1{goto d
}
goto j
k:c=g
l:Fn15671(m,l0,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
h= *_i32(a,uint32(c)+24)
if h!=0{c=h
goto l
}
goto e
goto e
}
func Fn29336(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var B,fv,fw,fx,b,fy,j,fz,fA,L,k,aW,n,bV,aX,bW int32
var fB,aY,bX,v,r,aZ,a0,N,O,a1,fC,bY,bZ,a2,b0,P int32
var Q,fD,fE,fF,fG,a3,fH,fI,fJ,b1,fK,fL,fM,fN,b2,b3 int32
var b4,b5,al,b6,b7,fO,fP,fQ,am,fR,a4,fS,fT,fU,b8,b9 int32
var ca,cb,cc,cd,an,fV,ce,fW,cf,cg,ch,ci,cj,ao,fX,ck int32
var fY,ap,E,fZ,f0,f1,f2,f3,cl,cm,cn,a5,co,a6,cp,cq int32
var a7,cr,cs,ct,f4,cu,f5,f6,f7,cv,f8,f9,ga,F,aq,w int32
var ar,as,a8,cw,a9,C,cx,cy,gb,cz,cA,cB,cC,gc,R,ba int32
var cD,cE,cF,gd,bb,cG,cH,cI,ge,u,x,cJ,S,gf,gg,bc int32
var cK,at,cL,au,av,aw,ax,cM,gh,bd,gi,gj,cN,gk,gl,gm int32
var gn,gp,cO,be,G,ay,gq,cP,cQ,H,gr,gs,cR,cS,gt,cT int32
var az,cU,cV,cW,cX,cY,cZ,c0,c1,c2,aA,gu,c3,gv,gw,c4 int32
var c5,c6,c7,gx,c8,c9,da,db,gy,gz,gA,gB,gC,dc,dd,bf int32
var bg,bh,gD,gE,gF,gG,bi,aB,aC,gH,gI,de,df,dg,dh,di int32
var bj,bk,dj,gJ,gK,I,bl,gL,gM,gN,gO,gP,aD,gQ,dk,dl int32
var dm,aE,bm,T,bn,aF,aG,dn,gR,gS,gT,gU,do,dp,gV,dq int32
var gW,gX,gY,dr,bo,bp,bq,gZ,ds,dt,du,dv,dw,g0,g1,g2 int32
var dx,dy,dz,g3,d,o,g4,dA,g5,g6,g7,g8,g9,dB,ha,br int32
var hb,dC,dD,J,bs,dE,hc,hd,he,dF,hf,hg,hh,y,dG,bt int32
var dH,dI,dJ,dK,bu,dL,dM,dN,hi,aH,hj,dO,hk,dP,dQ,dR int32
var hl,hm,hn,s,ho,U,hp,hq,hr,hs,ht,dS,aI,hu,hv,aJ int32
var hw,dT,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7 int32
var V,bv,bw,aK,aL,K,t,hx,d8,hy,hz,hA,hB,hC,hD,hE int32
var d9,hF,hG,ea,hH,eb,bx,ec,hI,hJ,ed,hK,hL,aM,hM,ee int32
var hN,ef,hO,eg,hP,W,hQ,hR,hS,hT,hU,eh,aN,hV,hW,aO int32
var hX,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,ew int32
var X,aP,hY,ex,ey,by,bz,ez,eA,hZ,h0,bA,Y,Z,aQ,h1 int32
var aa,ab,bB,h2,h3,h4,eB,h5,eC,eD,h6,h7,eE,ac,h8,h9 int32
var ia,ib,ic,id,ie,eF,eG,ad,eH,D,bC,ig,ih,ii,ij,bD int32
var eI,eJ,ik,il,im,in,io,ip,l,iq,eK,ir,is,it,iu,iv int32
var eL,iw,ix,iy,iz,bE,iA,iB,iC,iD,iE,iF,iG,iH,eM,eN int32
var eO,iI,iJ,eP,iK,iL,iM,iN,eQ,iO,iP,iQ,eR,iR,iS,eS int32
var iT,eT,iU,iV,eU,ae,iW,iX,iY,iZ,i0,i1,i2,i3,i4,eV int32
var i5,i6,i7,eW,eX,i8,i9,eY,af,ja,jb,jc,jd,je,jf,jg int32
var jh,ji,jj,jk,jl,jm,jn,jo,jp,jq,jr,js,jt,ju,g,eZ int32
var f,jv,c,p,jw,jx,jy,jz,jA,e0,e1,bF,bG,h,e,jB int32
var jC,e2,jD,jE,jF,jG,jH,jI,jJ,jK,bH,i,jL,ag,e3,jM int32
var jN,e4,jO,bI,e5,e6,e7,jP,jQ,bJ,e8,e9,jR,ah,fa,fb int32
var fc,q,bK,z,fd,A,jS,jT,jU,jV,aR,jW,jX,jY,jZ,j0 int32
var j1,j2,j3,j4,bL,j5,bM,j6,j7,j8,j9,ka,kb,kc,kd,ke int32
var kf,kg,bN,kh,bO,ki,kj,kk,bP,aS,bQ,fe,ff,fg,bR,fh int32
var fi,fj,fk,kl,km,kn,ko,kp,kq,kr,ks,kt,ku,kv,kw,kx int32
var ky,kz,fl,kA,kB,kC,kD,fm,fn,fo,kE,kF,fp,ai,kG,kH int32
var kI,kJ,kK,kL,kM,bS,aT,aj,bT,kN,kO,kP,kQ,kR,kS,kT int32
var kU,kV,kW,fq,kX,kY,fr,ak,kZ,k0,k1,k2,k3,k4,k5,bU int32
var k6,k7,k8,k9,la,aU,lb,lc,ld,aV,le,lf,fs,ft,lg,fu int64
var lh int64
_,_,_,_,_,_,_,_,_,_,_,_,_=hY,jo,js,j7,kj,km,ko,kr,kt,kv,ky,lb,le
B=0
fv=m.G0
fw=m.G4
if fv-fw<65536{goto M
}
fx=m.G0
b=fx-1072
m.G0=b
fy= *_i32(a,uint32(l1)+uint32(_consts[68]))
j= *_i32(a,uint32(fy))
fz= *_i32(a,uint32(l0)+uint32(_consts[69]))
fA=int32(*_u8(a,uint32(fz)+77))
base.MemoryFill(m,b+1008,int32(0),int32(60))
if fA!=0{goto N
}
L=3
O:k=l1+224
aW=j+16
n=int32(*_i8(a,uint32(aW)))
bV=0
aX= *_i32(a,uint32(l0+n<<2)+uint32(_consts[70]))
if 7<uint32((n-1)&255){aY=bV
goto s
}
bW= *_i32(a,uint32(l0+n&255<<2)+uint32(_consts[71]))
if bW== -1{aY=0
goto s
}
fB= *_i32(a,uint32(l0+bW<<2)+uint32(_consts[72]))
aY=fB
s:if aY!=aX{goto P
}
bX=bV
Q:if aX!=0{goto R
}
v=0
S:r= *_i32(a,uint32(l1)+uint32(_consts[73]))
aZ= *_i32(a,uint32(l1)+228)
a0= *_i32(a,uint32(l1)+224)
if v!=0{goto T
}
U:fM= *_i32(a,uint32(l0)+uint32(_consts[74]))
if fM==0{goto t
}
fN= *_i32(a,uint32(l0)+uint32(_consts[75]))
if fN==0{goto t
}
b2= *_i32(a,uint32(l1+n<<2)+uint32(_consts[76]))
b3=16
if b2<=b3{goto V
}
b4=b2
W:b5= -1
X:al=b5+1
if b4<<(uint(al)%32)<1023{b5=al
goto X
}
b6=9
if uint32(b6)<=uint32(al){goto Y
}
b7=al
Z:fO= *_i32(a,uint32(l0)+uint32(_consts[77]))
fP=base.I32_div_s(b7+fO,int32(2))
am=fP
aa:fR= *_i32(a,uint32(l1)+uint32(_consts[68]))
a4= *_i32(a,uint32(fR))
fS=int32(*_u16(a,uint32(a4)+155))
fT=int32(*_u8(a,uint32(a4)+2))
Fn27629(m,b+480,0,a4+16,int32(uint32(fS)>>4)&3+base.B2i32(uint32((fT-21)&255)<2),l1+11376)
a=m.M
fU= *_i32(a,uint32(b)+480)
*_i32(a,uint32(b)+1004)=fU
b8=int32(*_u8(a,uint32(j)+24))
if b8!=0{goto ab
}
cf=b+480
cg=b+1004
ch=int32(*_i16(a,uint32(cg)))
ci= -1
cj=31
ao=3
fX=int32(uint32(ch+int32(uint32(ch^ci)>>(uint(cj)%32))+ao)>>(uint(ao)%32))
*_u16(a,uint32(cf))=uint16(fX)
ck=int32(*_i16(a,uint32(cg)+2))
fY=int32(uint32(ck+int32(uint32(ck^ci)>>(uint(cj)%32))+ao)>>(uint(ao)%32))
*_u16(a,uint32(cf)+2)=uint16(fY)
ac:ap= *_i32(a,uint32(b)+480)
*_i32(a,uint32(b)+1000)=ap
base.MemoryFill(m,b+480,int32(0),int32(520))
*_i32(a,uint32(b)+480)=ap
E=1
fZ= *_i32(a,uint32(l0)+uint32(_consts[78]))
if fZ!=0{u=E
x=B
goto d
}
if b8!=0{u=E
x=B
goto d
}
f0= *_i32(a,uint32(l1)+uint32(_consts[79]))
if f0==0{u=E
x=B
goto d
}
f1= *_i32(a,uint32(l1)+228)
f2= *_i32(a,uint32(l1)+224)
f3= *_i32(a,uint32(l0))
cl=int32(*_u8(a,uint32(f3)+uint32(_consts[80])))
if base.I32_popcnt(cl)==1{goto ad
}
a5=6
ae:co=int32(*_u8(a,uint32(l2)+uint32(_consts[81])))
a6=int32(*_u8(a,uint32(a5)+uint32(_consts[81])))
cp=base.I32_div_u_s(co,a6)
cq=int32(*_u8(a,uint32(l2)+uint32(_consts[82])))
a7=int32(*_u8(a,uint32(a5)+uint32(_consts[82])))
cr=base.I32_div_u_s(cq,a7)
if uint32(cq)<uint32(a7){u=E
x=B
goto d
}
if uint32(co)<uint32(a6){u=E
x=B
goto d
}
cs=cr*cp
*_i32(a,uint32(b)+484)=cs
ct= *_i32(a,uint32(l1)+uint32(_consts[83]))
f4= *_i32(a,uint32(l0)+uint32(_consts[69]))
cu=int32(*_u8(a,uint32(f4)+28))
f5=int32(*_u8(a,uint32(cu)+uint32(_consts[81])))
f6=base.I32_rem_s(f2,f5)
f7=base.I32_div_s(base.I32_extend16_s(f6),a6)
cv=28
f8=int32(*_u8(a,uint32(cu)+uint32(_consts[82])))
f9=base.I32_rem_s(f1,f8)
ga=base.I32_div_s(base.I32_extend16_s(f9),a7)
F=E
aq=B
af:if uint32(aq)<uint32(cp){goto ag
}
cI=cs<<1
if F<3{u=F
x=cI
goto d
}
Fn37972(m,b+480,F,8,18764)
a=m.M
ge=m.ExcPending
if ge!=0{goto a
}
u=F
x=cI
d:cJ=2
if cJ<=u{goto ah
}
S=u
ai:gf= *_i32(a,uint32(l0)+uint32(_consts[84]))
if gf==0{goto l
}
gg=int32(*_u8(a,uint32(j)+24))
if gg!=0{goto l
}
bc=0
if bc<S{goto aj
}
cK=bc
ak:at=l1+11376
cL=l7+5208
au=bc
al:if au==cK{goto l
}
av=b+480+au<<3
aw=0
ax=l7+5210
am:cM= *_i32(a,uint32(l7)+uint32(_consts[85]))
if aw<cM{goto an
}
gy= *_i32(a,uint32(av))
*_i32(a,uint32(cL+cM<<2))=gy
gz= *_i32(a,uint32(l7)+uint32(_consts[85]))
gA=int32(*_u8(a,uint32(j)+155))
gB=int32(uint32(gA)>>4)&3
*_u8(a,uint32(l7+5232+gz))=uint8(gB)
gC= *_i32(a,uint32(l7)+uint32(_consts[85]))
*_i32(a,uint32(l7)+uint32(_consts[85]))=gC+1
ao:au=au+1
goto al
M:base.Wasm_trap_unreachable()
for{}
N:L=1
goto O
P:bX=aX+1228
goto Q
R:v=bX
goto S
T:N=l1+272
O=b+1008
a1=L
ap:if a1!=0{goto aq
}
bY=0
if v==bY{goto u
}
bZ=0
if bZ<L{goto ar
}
a2=bZ
as:if 3<=a2{goto at
}
b0=a2
au:P=0
Q=l1+248
av:if P==b0<<2{goto u
}
fD= *_i32(a,uint32(l1)+uint32(_consts[68]))
fE= *_i32(a,uint32(fD))
fF=int32(*_u8(a,uint32(fE)))
fG= *_i32(a,uint32(P+(v+40)))
a3=base.B2i32(P!=0)<<2
fH= *_i32(a,uint32(v+16+a3))
fI= *_i32(a,uint32(a3+(v+24)))
fJ= *_i32(a,uint32(a3+(v+32)))
b1=4
fK= *_i32(a,uint32(Q-b1))
fL= *_i32(a,uint32(Q))
Fn26793(m,Q+24,fF,fG,fH,fI,fJ,a0,aZ,bY,fK,fL)
a=m.M
P=P+b1
Q=Q+1336
goto av
aq:fC= *_i32(a,uint32(N)+16)
*_i32(a,uint32(O)+16)=fC
k6= *_i64(a,uint32(N)+8)
*_i64(a,uint32(O)+8)=k6
k7= *_i64(a,uint32(N))
*_i64(a,uint32(O))=k7
N=N+1336
O=O+20
a1=a1-1
goto ap
u:goto U
ar:a2=L
goto as
at:b0=3
goto au
t:fQ= *_i32(a,uint32(l0)+uint32(_consts[77]))
am=fQ
goto aa
V:b4=b3
goto W
Y:b7=b6
goto Z
ab:b9=b+480
ca=j+8
cb=int32(*_i16(a,uint32(ca)))
cc= -1
cd=31
an=3
fV=int32(uint32(cb+int32(uint32(cb^cc)>>(uint(cd)%32))+an)>>(uint(an)%32))
*_u16(a,uint32(b9))=uint16(fV)
ce=int32(*_i16(a,uint32(ca)+2))
fW=int32(uint32(ce+int32(uint32(ce^cc)>>(uint(cd)%32))+an)>>(uint(an)%32))
*_u16(a,uint32(b9)+2)=uint16(fW)
goto ac
ad:cm=base.I32_ctz(cl)-2
if 5<=uint32(cm){goto aw
}
cn=cm*3
ax:a5=cn
goto ae
aw:cn=6
goto ax
ag:w=F
ar=0
ay:if!(uint32(ar)<uint32(cr)){F=w
aq=aq+1
goto af
}
as= *_i32(a,uint32(l1+ct*base.I32_extend16_s(f7)*cv+base.I32_extend16_s(ga)*cv+n<<2+aq*ct*28+ar*28)+uint32(_consts[86]))
if as== -2147450880{goto az
}
a8= -1
cw=as^a8
a9=31
C=3
cx=as>>16+int32(uint32(cw)>>(uint(a9)%32))+C
cy=cx>>(uint(C)%32)
gb=int32(uint32(cx)>>(uint(C)%32))
cz=base.I32_extend16_s(as)+int32(uint32(cw)>>15)&1+C
cA=cz>>(uint(C)%32)
cB=0
if cB<w{goto aA
}
cC=cB
aB:gc=int32(uint32(cz)>>3)
R=b+480
ba=cC
aC:if ba!=0{goto aD
}
bb=b+480+w<<3
cG=1
*_i32(a,uint32(bb)+4)=cG
*_u16(a,uint32(bb)+2)=uint16(gb)
*_u16(a,uint32(bb))=uint16(gc)
cH=w+cG
aE:w=cH
ar=ar+1
goto ay
az:u=w
x=B
goto d
aA:cC=w
goto aB
aD:cD=int32(*_i16(a,uint32(R)))
if 7<uint32(cD+int32(uint32(cD^-1)>>31)+3^(cA+int32(uint32(cA^a8)>>(uint(a9)%32))+C)){goto aF
}
cE=int32(*_i16(a,uint32(R+2)))
if!(7<uint32(cE+int32(uint32(cE^-1)>>31)+3^(cy+int32(uint32(cy^a8)>>(uint(a9)%32))+C))){cF=R+4
gd= *_i32(a,uint32(cF))
*_i32(a,uint32(cF))=gd+1
cH=w
goto aE
}
aF:R=R+8
ba=ba-1
goto aC
a:return
ah:S=cJ
goto ai
l:dc=int32(*_u8(a,uint32(l2)+uint32(_consts[87])))
dd=int32(*_u8(a,uint32(l2)+uint32(_consts[88])))
if uint32(dc)<uint32(dd){goto aG
}
bf=dd
aH:bg=int32(*_u8(a,uint32(l0)+uint32(_consts[89])))
bh= *_i32(a,uint32(l0)+uint32(_consts[90]))
if uint32(bh-1)<=2{goto aI
}
if bh!=4{goto g
}
if uint32(bf)<16{goto g
}
gE= *_i32(a,uint32(l1)+uint32(_consts[91]))
if 3<uint32(gE){goto g
}
gF= *_i32(a,uint32(l1)+uint32(_consts[92]))
if 191<gF{goto g
}
aJ:if 8<uint32(bg){bi=0
goto v
}
gG=int32(*_u8(a,uint32(bg)+uint32(_consts[93])))
bi=gG
v:aB=bi&255
aC=Fn29340(m,l0,l1,aB)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
if l4==2147483647{I=am
goto w
}
gI=int32(*_u8(a,uint32(aB)+uint32(_consts[94])))
de=gI*3176
df=aC+de
if 0<l4{goto aK
}
gK= *_i32(a,uint32(df)+2992)
I=gK
w: *_i32(a,uint32(l6))= -2147450880
bl=0
gL= *_i32(a,uint32(l0)+uint32(_consts[95]))
if gL==bl{aD=bl
goto x
}
gM= *_i32(a,uint32(l0))
gN=int32(*_u8(a,uint32(l0)+uint32(_consts[96])))
gO=int32(*_u8(a,uint32(gM+gN)+256))
if gO!=3{aD=bl
goto x
}
gP= *_i32(a,uint32(l0)+uint32(_consts[97]))
aD=base.B2i32(gP<3)
x:gQ=int32(*_u8(a,uint32(j)+24))
switch gQ{case 0:goto aL
case 1:goto aM
default:}
m:m.G0=b+1072
return
aj:cK=S
goto ak
y: *_i32(a,uint32(av))= -2147450880
goto ao
an:gh= *_i32(a,uint32(l7)+56)
bd=int32(*_u8(a,uint32(aw+cL+24)))
gi= *_i32(a,uint32(gh+bd<<5+n<<2))
if gi==0{goto aN
}
aO:cN=2
gk=int32(*_i16(a,uint32(ax-cN)))
gl=int32(*_i16(a,uint32(av)))
gm=int32(*_i16(a,uint32(av)+2))
gn=int32(*_i16(a,uint32(ax)))
gp=int32(*_u8(a,uint32(j)+2))
cO=255
be=(bd+base.B2i32(uint32((gp-21)&cO)<uint32(cN)))&cO
G=int32(*_i8(a,uint32(aW)))
ay=int32(*_i8(a,uint32(aW)+1))
if ay<=0{goto aP
}
cQ=5
if base.B2i32(G<cQ)&base.B2i32(uint32(cQ)<=uint32(ay))!=0{goto z
}
H=0
aQ:if H==9{goto z
}
gr=int32(*_u8(a,uint32(H)+uint32(_consts[98])))
if gr==G&255{goto aR
}
aS:H=H+1
goto aQ
c:aw=aw+1
ax=ax+4
goto am
aN:gj=int32(*_u16(a,uint32(j)+155))
if int32(uint32(gj)>>4)&3!=bd{goto c
}
goto aO
aT:cT=gn-gm
az=31
cU=cT>>(uint(az)%32)
cV=cT^cU-cU
cW=gk-gl
cX=cW>>(uint(az)%32)
cY=cW^cX-cX
cZ=b+160
c0=b+288
c1=int32(*_i16(a,uint32(c0)))
c2= -1
aA=3
gu=int32(uint32(c1+int32(uint32(c1^c2)>>(uint(az)%32))+aA)>>(uint(aA)%32))
*_u16(a,uint32(cZ))=uint16(gu)
c3=int32(*_i16(a,uint32(c0)+2))
gv=int32(uint32(c3+int32(uint32(c3^c2)>>(uint(az)%32))+aA)>>(uint(aA)%32))
*_u16(a,uint32(cZ)+2)=uint16(gv)
gw=int32(*_i16(a,uint32(b)+162))
c4=gw-ap>>16
c5=31
c6=c4>>(uint(c5)%32)
c7=c4^c6-c6
gx=int32(*_i16(a,uint32(b)+160))
c8=gx-base.I32_extend16_s(ap)
c9=c8>>(uint(c5)%32)
da=c8^c9-c9
db= *_i32(a,uint32(l0)+uint32(_consts[84]))
if 2<=db{goto aU
}
if db!=1{goto c
}
if 1<uint32(cY+cV){goto c
}
if uint32(da+c7)<2{goto y
}
goto c
A:gt= *_i32(a,uint32(cS))
*_i32(a,uint32(b+288))=gt
goto aT
aP:gq=int32(*_u8(a,uint32(at+G+1160)))
if be<gq{goto aV
}
cP=at+G<<2+1192
aW:cS=cP
goto A
aV:cP=at+G<<5+be<<3
goto aW
B:cS=at+base.I32_extend8_s(cR)<<5+be<<3+0
goto A
z:cR=ay<<2+G-13
goto B
aX:cR=H+20
goto B
aR:gs=int32(*_u8(a,uint32(H)+uint32(_consts[99])))
if gs==ay&255{goto aX
}
goto aS
aU:if 1<uint32(cY){goto c
}
if 1<uint32(cV){goto c
}
if 1<uint32(da){goto c
}
if 2<=uint32(c7){goto c
}
goto y
aG:bf=dc
goto aH
g:bi=bg
goto v
aI:gD= *_i32(a,uint32(bh<<2)+uint32(_consts[100]))
if bf<gD{goto g
}
goto aJ
aK:dg= *_i32(a,uint32(df)+2992)
dh=2
di=1
bj=de+dg<<(uint(dh)%32)-am<<(uint(dh)%32)+aC+3080
bk=0-am
aY:dj=bk-1
gJ= *_i32(a,uint32(bj))
if gJ<=l4<<(uint(di)%32){goto aZ
}
if 0<bk+(dg-di){bj=bj-4
bk=dj
goto aY
}
aZ:I=dj^ -1
goto w
n:h1= *_i32(a,uint32(l6))
if h1== -2147450880{goto m
}
if v==0{goto C
}
aa=l1+272
ab=b+1008
bB=L
a0:if bB==0{goto C
}
h2= *_i32(a,uint32(ab)+16)
*_i32(a,uint32(aa)+16)=h2
k9= *_i64(a,uint32(ab)+8)
*_i64(a,uint32(aa)+8)=k9
la= *_i64(a,uint32(ab))
*_i64(a,uint32(aa))=la
aa=aa+1336
ab=ab+20
bB=bB-1
goto a0
aM:g0= *_i32(a,uint32(b)+1000)
*_i32(a,uint32(b)+36)=g0
Fn29256(m,b+288,l0,l1,l2,b+1004,b+36,aC,aB,aD)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
g2= *_i32(a,uint32(b)+1000)
*_i32(a,uint32(b)+32)=g2
dx=32
dy=b+dx
dz=0
g3=m.G0
d=g3-dx
m.G0=d
o=b+288
g4= *_i32(a,uint32(o)+96)
if g4==dz{goto a1
}
hh= *_i32(a,uint32(dy))
*_i32(a,uint32(l6))=hh
y=b+336
dG= *_i32(a,uint32(y))
bt=int32(*_i16(a,uint32(l6)+2))
dH= *_i32(a,uint32(y)+4)
if bt<dH{goto a2
}
dI=dH
a3:if bt<dG{goto a4
}
dJ=dI
a5: *_u16(a,uint32(l6)+2)=uint16(dJ)
dK= *_i32(a,uint32(y)+8)
bu=int32(*_i16(a,uint32(l6)))
dL= *_i32(a,uint32(y)+12)
if bu<dL{goto a6
}
dM=dL
a7:if bu<dK{goto a8
}
dN=dM
a9: *_u16(a,uint32(l6))=uint16(dN)
hi=int32(*_i16(a,uint32(l6)+2))
aH= *_i32(a,uint32(o)+8)
hj= *_i32(a,uint32(aH))
dO= *_i32(a,uint32(aH)+16)
hk=int32(*_i16(a,uint32(l6)))
dP= *_i32(a,uint32(o)+32)
dQ= *_i32(a,uint32(o)+36)
dR= *_i32(a,uint32(o)+4)
hl= *_i32(a,uint32(dR)+44)
hm=m.T0[hl].(func(*base.Module,int32,int32,int32,int32)int32)(m,hi+(hj+dO*hk),dO,dP,dQ)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
s=b+388
ho=m.G0
U=ho-16
m.G0=U
hp= *_i32(a,uint32(s)+28)
hq= *_i32(a,uint32(s)+12)
hr=int32(*_u8(a,uint32(s)+8))
hs=int32(*_u16(a,uint32(l6)))
ht=int32(*_u16(a,uint32(s)+4))
dS=3
aI=(hs-ht)<<(uint(dS)%32)
*_u16(a,uint32(U)+12)=uint16(aI)
hu=int32(*_u16(a,uint32(l6)+2))
hv=int32(*_u16(a,uint32(s)+6))
aJ=(hu-hv)<<(uint(dS)%32)
*_u16(a,uint32(U)+14)=uint16(aJ)
switch hr{case 0:goto ba
case 1:goto bb
case 2:goto bc
case 3:goto bd
default:V=0
}
h:m.G0=U+16
bv=dz
bw=hm+V
be:if bv==8{ez=bw
goto D
}
aK=0
aL=25387216
K= -1
t=bw
bf:if aK==4{goto bg
}
hD=int32(*_u16(a,uint32(aL)))
hE=int32(*_u16(a,uint32(l6)))
d9=hD+hE
*_u16(a,uint32(d)+28)=uint16(d9)
hF=int32(*_u16(a,uint32(aL+2)))
hG=int32(*_u16(a,uint32(l6)+2))
ea=hF+hG
*_u16(a,uint32(d)+30)=uint16(ea)
hH= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+12)=hH
eb=d+12
bx=0
ec=int32(*_i16(a,uint32(eb)+2))
hI= *_i32(a,uint32(y))
if ec<hI{aM=bx
goto o
}
hJ= *_i32(a,uint32(y)+4)
if hJ<ec{aM=bx
goto o
}
ed=int32(*_i16(a,uint32(eb)))
hK= *_i32(a,uint32(y)+8)
if ed<hK{aM=bx
goto o
}
hL= *_i32(a,uint32(y)+12)
aM=base.B2i32(ed<=hL)
o:if aM==0{by=K
bz=t
goto E
}
hM= *_i32(a,uint32(aH))
ee= *_i32(a,uint32(aH)+16)
hN= *_i32(a,uint32(dR)+44)
ef=m.T0[hN].(func(*base.Module,int32,int32,int32,int32)int32)(m,base.I32_extend16_s(ea)+(hM+ee*base.I32_extend16_s(d9)),ee,dP,dQ)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
if uint32(t)<=uint32(ef){by=K
bz=t
goto E
}
eg=d+28
hP=m.G0
W=hP-16
m.G0=W
hQ= *_i32(a,uint32(s)+28)
hR= *_i32(a,uint32(s)+12)
hS=int32(*_u8(a,uint32(s)+8))
hT=int32(*_u16(a,uint32(eg)))
hU=int32(*_u16(a,uint32(s)+4))
eh=3
aN=(hT-hU)<<(uint(eh)%32)
*_u16(a,uint32(W)+12)=uint16(aN)
hV=int32(*_u16(a,uint32(eg)+2))
hW=int32(*_u16(a,uint32(s)+6))
aO=(hV-hW)<<(uint(eh)%32)
*_u16(a,uint32(W)+14)=uint16(aO)
switch hS{case 0:goto bh
case 1:goto bi
case 2:goto bj
case 3:goto bk
default:X=0
}
i:m.G0=W+16
aP=X+ef
hY=base.B2i32(uint32(aP)<uint32(t))
if uint32(aP)<uint32(t){goto bl
}
ex=t
bm:if uint32(aP)<uint32(t){goto bn
}
ey=K
bo:by=ey
bz=ex
E:aK=aK+1
aL=aL+4
K=by
t=bz
goto bf
aL:dk=0
if dk<S{goto bp
}
dl=dk
bq:dm=32768
aE=b+480
bm=dl
T=2147483647
bn=0
aF=dm
aG=dm
br:if bm==0{Y=T
Z=aF
aQ=aG
goto n
}
dn= *_i32(a,uint32(aE))
*_i32(a,uint32(b)+80)=dn
if dn!= -2147450880{goto bs
}
dt=T
du=bn
dv=aF
dw=aG
bt:aE=aE+8
bm=bm-1
T=dt
bn=du
aF=dv
aG=dw
goto br
bp:dl=S
goto bq
bs:gR= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+28)=gR
Fn29256(m,b+288,l0,l1,l2,b+1004,b+28,aC,aB,aD)
a=m.M
gS=m.ExcPending
if gS!=0{goto a
}
gT=int32(*_u8(a,uint32(l0)+uint32(_consts[101])))
if gT!=0{goto bu
}
dp=0
bv:gV= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+24)=gV
dq=Fn29272(m,b+24,b+288,I,dp,b+40,b+160,b+132)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
if dq<T{goto bw
}
bo=T
bp=aF
bq=aG
bx:gZ= *_i32(a,uint32(aE+4))
ds=gZ+bn
if x*3<ds<<2{Y=bo
Z=bp
aQ=bq
goto n
}
dt=bo
du=ds
dv=bp
dw=bq
goto bt
bu:gU= *_i32(a,uint32(l0)+uint32(_consts[102]))
if gU!=0{goto by
}
do=0
bz:dp=do
goto bv
by:do=b+448
goto bz
bw:gX= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l6))=gX
k8= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+432)=k8
gY= *_i32(a,uint32(b)+168)
*_i32(a,uint32(b)+440)=gY
dr= *_i32(a,uint32(b)+132)
bo=dq
bp=int32(uint32(dr)>>16)
bq=dr
goto bx
p:m.G0=d+32
Y=bA
Z=32768
aQ=32768
goto n
a1:dA= *_i32(a,uint32(dy))
*_i32(a,uint32(d)+16)=dA
g5= *_i32(a,uint32(o)+44)
*_i32(a,uint32(d)+8)=dA
*_i32(a,uint32(d)+20)=0
g6=Fn29283(m,o,d+8,d+28,I,d+24)
a=m.M
g7=m.ExcPending
if g7!=0{goto a
}
if g6!=2147483647{goto bA
}
dB=2147483647
bB:ha= *_i32(a,uint32(d)+28)
*_i32(a,uint32(l6))=ha
br= *_i32(a,uint32(d)+24)
hb= *_i32(a,uint32(g5)+2992)
dC=hb+(I^ -1)
if dC<br{goto bC
}
dD=dC
bD:J=br
bs=dB
F:if J==dD{bA=bs
goto p
}
dE= *_i32(a,uint32(d)+20)
if dE!=0{goto bE
}
hc= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+4)=hc
hd=Fn29283(m,o,d+4,d+28,J+(I+1),d+20)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
if hd==2147483647{goto G
}
dF=Fn29284(m,o,d+28)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
if dF<bs{goto bF
}
G:J=J+1
goto F
bA:g8=Fn29284(m,o,d+28)
a=m.M
g9=m.ExcPending
if g9!=0{goto a
}
dB=g8
goto bB
bC:dD=br
goto bD
bF:hg= *_i32(a,uint32(d)+28)
*_i32(a,uint32(l6))=hg
J=J+1
bs=dF
goto F
bE: *_i32(a,uint32(d)+20)=dE-1
goto G
a2:dI=bt
goto a3
a4:dJ=dG
goto a5
a6:dM=bu
goto a7
a8:dN=dK
goto a9
bd:d3=base.I32_extend16_s(aJ)
d4=31
d5=d3>>(uint(d4)%32)
d6=base.I32_extend16_s(aI)
d7=d6>>(uint(d4)%32)
V=d3^d5-d5+(d6^d7-d7)
goto h
bc:dY=base.I32_extend16_s(aJ)
dZ=31
d0=dY>>(uint(dZ)%32)
d1=base.I32_extend16_s(aI)
d2=d1>>(uint(dZ)%32)
V=int32(uint32((dY^d0-d0+(d1^d2-d2))*15)>>3)
goto h
bb:dT=base.I32_extend16_s(aJ)
dU=31
dV=dT>>(uint(dU)%32)
dW=base.I32_extend16_s(aI)
dX=dW>>(uint(dU)%32)
V=(dT^dV-dV+(dW^dX-dX))<<2
goto h
ba:hw=Fn29264(m,U+12,hq,b+404)
a=m.M
V=int32(uint32(hw*hp+256)>>9)
goto h
bG:eA=2147483647
if ez==eA{bA=eA
goto p
}
hZ=Fn29284(m,o,l6)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
bA=hZ
goto p
D:goto bG
bg:if K== -1{ez=t
goto D
}
hx=int32(*_u16(a,uint32(l6)))
d8=K<<2
hy=int32(*_u16(a,uint32(d8)+uint32(_consts[103])))
hz=hx+hy
*_u16(a,uint32(l6))=uint16(hz)
hA=int32(*_u16(a,uint32(l6)+2))
hB=int32(*_u16(a,uint32(d8)+uint32(_consts[104])))
hC=hA+hB
*_u16(a,uint32(l6)+2)=uint16(hC)
bv=bv+1
bw=t
goto be
bk:es=base.I32_extend16_s(aO)
et=31
eu=es>>(uint(et)%32)
ev=base.I32_extend16_s(aN)
ew=ev>>(uint(et)%32)
X=es^eu-eu+(ev^ew-ew)
goto i
bj:en=base.I32_extend16_s(aO)
eo=31
ep=en>>(uint(eo)%32)
eq=base.I32_extend16_s(aN)
er=eq>>(uint(eo)%32)
X=int32(uint32((en^ep-ep+(eq^er-er))*15)>>3)
goto i
bi:ei=base.I32_extend16_s(aO)
ej=31
ek=ei>>(uint(ej)%32)
el=base.I32_extend16_s(aN)
em=el>>(uint(ej)%32)
X=(ei^ek-ek+(el^em-em))<<2
goto i
bh:hX=Fn29264(m,W+12,hR,b+404)
a=m.M
X=int32(uint32(hX*hQ+256)>>9)
goto i
bl:ex=aP
goto bm
bn:ey=aK
goto bo
C:h3= *_i32(a,uint32(l0)+uint32(_consts[105]))
if h3<2{goto j
}
h4=int32(*_u8(a,uint32(j)+24))
if h4!=0{goto j
}
eB= *_i32(a,uint32(l6))
if eB== -2147450880{goto j
}
*_i32(a,uint32(b)+160)=eB<<3& -458760
h5=int32(*_u16(a,uint32(j)+155))
eC=b+160
eD=b+1004
h6= *_i32(a,uint32(r)+uint32(_consts[106]))
h7=m.G0
eE=16
ac=h7-eE
m.G0=ac
h8=int32(*_u16(a,uint32(eC)))
h9=int32(*_u16(a,uint32(eD)))
ia=h8-h9
*_u16(a,uint32(ac)+12)=uint16(ia)
ib=int32(*_u16(a,uint32(eC)+2))
ic=int32(*_u16(a,uint32(eD)+2))
id=ib-ic
*_u16(a,uint32(ac)+14)=uint16(id)
ie=Fn29264(m,ac+12,r,h6)
a=m.M
m.G0=ac+eE
eF=(ie*108- -64)>>7
eG=int32(uint32(h5)>>4)&3
ad=l5+eG*20
*_i32(a,uint32(ad)+12)=Y
*_i32(a,uint32(ad)+8)=eF
eH= *_i32(a,uint32(b)+160)
*_i32(a,uint32(ad)+4)=eH
D=l5
bC=eG
bH:if bC==0{goto j
}
ig= *_i32(a,uint32(D+4))
if ig==eH{goto bI
}
bJ:bD= *_i32(a,uint32(D+12))
if bD==2147483647{goto q
}
eI= *_i32(a,uint32(l0)+uint32(_consts[105]))
if eI<3{goto q
}
if eI==3{goto bK
}
eJ=0
bL:if Y<=eJ+bD{goto q
}
ik= *_i32(a,uint32(D))
il= *_i32(a,uint32(ad))
if ik<il{goto H
}
q:D=D+20
bC=bC-1
goto bH
j:im=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if im==1{goto bM
}
bN:if Y==2147483647{goto e
}
ip=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if ip!=0{goto e
}
l=l0+243744
*_i32(a,uint32(b)+284)= -2147450880
*_i64(a,uint32(b)+276)= -9223231297218904064
Fn29261(m,b+160,l0,l1,l2,b+1004,b+448)
a=m.M
iq=int32(*_u16(a,uint32(l6)))
eK=3
ir=iq<<(uint(eK)%32)
*_u16(a,uint32(b)+156)=uint16(ir)
is=int32(*_u16(a,uint32(l6)+2))
it=is<<(uint(eK)%32)
*_u16(a,uint32(b)+158)=uint16(it)
iu=int32(*_u8(a,uint32(j)+24))
switch iu{case 0:goto bO
case 1:goto bP
default:}
b:if l7==0{goto e
}
kA= *_i32(a,uint32(l0)+uint32(_consts[105]))
if kA<=0{goto e
}
kB=int32(*_u8(a,uint32(j)+24))
if kB!=0{goto e
}
kC= *_i32(a,uint32(l6))
if kC== -2147450880{goto e
}
kD=int32(*_u16(a,uint32(j)+155))
fm=int32(uint32(kD)>>4)&3
fn=l5+fm*20
fo=b+1004
kE= *_i32(a,uint32(r)+uint32(_consts[106]))
kF=m.G0
fp=16
ai=kF-fp
m.G0=ai
kG=int32(*_u16(a,uint32(l6)))
kH=int32(*_u16(a,uint32(fo)))
kI=kG-kH
*_u16(a,uint32(ai)+12)=uint16(kI)
kJ=int32(*_u16(a,uint32(l6)+2))
kK=int32(*_u16(a,uint32(fo)+2))
kL=kJ-kK
*_u16(a,uint32(ai)+14)=uint16(kL)
kM=Fn29264(m,ai+12,r,kE)
a=m.M
m.G0=ai+fp
bS=(kM*108- -64)>>7
aT=l5
aj=n<<2
bT=fm
bQ:if bT==0{bU=bS
goto r
}
kN= *_i32(a,uint32(l7)+56)
kO= *_i32(a,uint32(kN+aj))
if kO==0{goto I
}
kP= *_i32(a,uint32(l6))
kQ= *_i32(a,uint32(l7)+48)
kR= *_i32(a,uint32(kQ+aj))
if kP!=kR{goto I
}
kS= *_i32(a,uint32(aT+16))
if kS!=0{goto J
}
kT= *_i32(a,uint32(aT))
kU= *_i32(a,uint32(l7)+52)
kV= *_i32(a,uint32(kU+aj))
kW= *_i32(a,uint32(fn))
if kT+kV<=kW+bS{goto J
}
I:aT=aT+20
aj=aj+32
bT=bT-1
goto bQ
bR: *_i32(a,uint32(l6))= -2147450880
goto m
H:goto bR
bI:ih= *_i32(a,uint32(D))
ii= *_i32(a,uint32(D+8))
ij= *_i32(a,uint32(ad))
if ih+ii<=ij+eF{goto H
}
goto bJ
bK:eJ=bD>>2
goto bL
bM:in=int32(*_u16(a,uint32(l6)))
io=int32(*_u16(a,uint32(l6)+2))
*_i32(a,uint32(l6))=in<<3&65528|io<<19
goto bN
r: *_i32(a,uint32(l3))=bU
goto m
e:fq=b+1004
kX= *_i32(a,uint32(r)+uint32(_consts[106]))
kY=m.G0
fr=16
ak=kY-fr
m.G0=ak
kZ=int32(*_u16(a,uint32(l6)))
k0=int32(*_u16(a,uint32(fq)))
k1=kZ-k0
*_u16(a,uint32(ak)+12)=uint16(k1)
k2=int32(*_u16(a,uint32(l6)+2))
k3=int32(*_u16(a,uint32(fq)+2))
k4=k2-k3
*_u16(a,uint32(ak)+14)=uint16(k4)
k5=Fn29264(m,ak+12,r,kX)
a=m.M
m.G0=ak+fr
bU=(k5*108- -64)>>7
goto r
bP:ju= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+20)=ju
g=b+272
eZ=2
f=l1+n<<(uint(eZ)%32)+151348
jv=m.G0
c=jv-32
m.G0=c
p=b+160
jw=int32(*_u8(a,uint32(p)+68))
jx= *_i32(a,uint32(p)+12)
jy=int32(*_u8(a,uint32(p)+8))
jz= *_i32(a,uint32(p))
jA= *_i32(a,uint32(b+20))
*_i32(a,uint32(l6))=jA
e0=3
e1=e0-jy
if jz!=0{goto bS
}
bF=eZ
bT:if e1<bF{goto bU
}
bG=bF
bV:h=p- -64
e=b+192
if jw!=0{goto bW
}
e2= *_i32(a,uint32(p)+72)
jD= *_i32(a,uint32(e2))
jE= *_i32(a,uint32(e2)+16)
jF= *_i32(a,uint32(p)+96)
jG= *_i32(a,uint32(p)+100)
jH= *_i32(a,uint32(p)+64)
jI= *_i32(a,uint32(jH)+48)
jJ=m.T0[jI].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,jD,jE,jF,jG,f)
a=m.M
jK=m.ExcPending
if jK!=0{goto a
}
bH=jJ
bX:i=b+176
*_i32(a,uint32(g))=bH
jL=m.G0
ag=jL-16
m.G0=ag
e3=int32(*_u8(a,uint32(e)+8))
if e3==4{ah=0
goto k
}
lh=int64(*_i32(a,uint32(e)+24))
jM= *_i32(a,uint32(e)+12)
jN=int32(*_u16(a,uint32(l6)+2))
e4= *_i32(a,uint32(e))
jO=int32(*_u16(a,uint32(e4)+2))
bI=jN-jO
*_u16(a,uint32(ag)+14)=uint16(bI)
e5=15
e6=base.I32_extend16_s(bI)>>(uint(e5)%32)
e7=bI^e6-e6
jP=int32(*_u16(a,uint32(l6)))
jQ=int32(*_u16(a,uint32(e4)))
bJ=jP-jQ
*_u16(a,uint32(ag)+12)=uint16(bJ)
e8=base.I32_extend16_s(bJ)>>(uint(e5)%32)
e9=bJ^e8-e8
switch e3{case 0:goto bY
case 1:goto bZ
default:ah=0
case 3:goto b0
}
k:m.G0=ag+16
*_i32(a,uint32(c)+4)=ah+bH
fa=0
if fa<bG{goto b1
}
fb=fa
b2:fc=base.B2i32(1<jx)
q=4
bK=fb
b3:if bK!=0{goto b4
}
m.G0=c+32
goto b
bO:iv=int32(*_u8(a,uint32(l0)+uint32(_consts[108])))
if iv!=0{goto b5
}
jq= *_i32(a,uint32(l0)+uint32(_consts[109]))
jr= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+4)=jr
js=m.T0[jq].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,k,l,b+160,b+4,b+432,l6,b+272,l1+n<<2+151348,0)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
goto b
b5:eL=aQ&65535|Z<<16
if eL== -2147450880{goto K
}
iw= *_i32(a,uint32(l6))
if eL==iw{goto K
}
ix= *_i32(a,uint32(l0)+uint32(_consts[109]))
iy= *_i32(a,uint32(l0)+uint32(_consts[110]))
iz= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+16)=iz
bE=l1+n<<2
iA=m.T0[ix].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,k,l,b+160,b+16,b+432,l6,b+272,bE+151348,b+276)
a=m.M
iB=m.ExcPending
if iB!=0{goto a
}
if 1<iy{goto b
}
iC= *_i32(a,uint32(l1)+252)
*_i32(a,uint32(b)+132)=iC
iD= *_i32(a,uint32(l1)+1588)
*_i32(a,uint32(b)+136)=iD
iE= *_i32(a,uint32(l1)+2924)
*_i32(a,uint32(b)+140)=iE
iF= *_i32(a,uint32(l1)+268)
*_i32(a,uint32(b)+144)=iF
iG= *_i32(a,uint32(l1)+1604)
*_i32(a,uint32(b)+148)=iG
iH= *_i32(a,uint32(l1)+2940)
*_i32(a,uint32(b)+152)=iH
eM=3
eN=aQ<<(uint(eM)%32)
*_i32(a,uint32(b)+156)=eN&65528|Z<<19
eO=base.I32_extend16_s(Z<<(uint(eM)%32))
iI= *_i32(a,uint32(b)+176)
if eO<iI{goto b
}
iJ= *_i32(a,uint32(b)+180)
if iJ<eO{goto b
}
eP=base.I32_extend16_s(eN)
iK= *_i32(a,uint32(b)+184)
if eP<iK{goto b
}
iL= *_i32(a,uint32(b)+188)
if iL<eP{goto b
}
iM= *_i32(a,uint32(l0)+uint32(_consts[109]))
iN= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+12)=iN
eQ=m.T0[iM].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,k,l,b+160,b+12,0,b+128,b+272,b+124,b+276)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
iP= *_i32(a,uint32(l0)+uint32(_consts[110]))
if iP!=0{goto L
}
if eQ==2147483647{goto L
}
iQ= *_i32(a,uint32(l6))
*_i32(a,uint32(j)+8)=iQ
eR=0
Fn29655(m,l,k,a0,aZ,b+132,l2,eR,eR)
a=m.M
iR=m.ExcPending
if iR!=0{goto a
}
aU=0
*_i64(a,uint32(b)+88)=aU
*_i64(a,uint32(b)+80)=aU
*_i64(a,uint32(b)+96)=aU
*_i64(a,uint32(b)+104)=aU
iS=1
*_u8(a,uint32(b)+112)=uint8(iS)
eS=int32(*_u8(a,uint32(l2)+uint32(_consts[111])))
lb=Fn29721(m,l0,l1,b+80,9223372036854775807,l2,eS)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
eT=b+1004
iU= *_i32(a,uint32(r)+uint32(_consts[106]))
iV=m.G0
eU=16
ae=iV-eU
m.G0=ae
iW=int32(*_u16(a,uint32(l6)))
iX=int32(*_u16(a,uint32(eT)))
iY=iW-iX
*_u16(a,uint32(ae)+12)=uint16(iY)
iZ=int32(*_u16(a,uint32(l6)+2))
i0=int32(*_u16(a,uint32(eT)+2))
i1=iZ-i0
*_u16(a,uint32(ae)+14)=uint16(i1)
i2=Fn29264(m,ae+12,r,iU)
a=m.M
m.G0=ae+eU
lc=int64(*_i32(a,uint32(l1)+uint32(_consts[112])))
ld= *_i64(a,uint32(b)+88)
i3= *_i32(a,uint32(b)+128)
*_i32(a,uint32(j)+8)=i3
i4= *_i32(a,uint32(b)+80)
eV=0
Fn29655(m,l,k,a0,aZ,b+132,l2,eV,eV)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
aV=0
*_i64(a,uint32(b)+48)=aV
*_i64(a,uint32(b)+40)=aV
*_i64(a,uint32(b)+56)=aV
*_i64(a,uint32(b)+64)=aV
i6=1
*_u8(a,uint32(b)+72)=uint8(i6)
le=Fn29721(m,l0,l1,b+40,9223372036854775807,l2,eS)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
eW=b+128
eX=b+1004
i8= *_i32(a,uint32(r)+uint32(_consts[106]))
i9=m.G0
eY=16
af=i9-eY
m.G0=af
ja=int32(*_u16(a,uint32(eW)))
jb=int32(*_u16(a,uint32(eX)))
jc=ja-jb
*_u16(a,uint32(af)+12)=uint16(jc)
jd=int32(*_u16(a,uint32(eW)+2))
je=int32(*_u16(a,uint32(eX)+2))
jf=jd-je
*_u16(a,uint32(af)+14)=uint16(jf)
jg=Fn29264(m,af+12,r,i8)
a=m.M
m.G0=af+eY
jh= *_i32(a,uint32(b)+40)
lf=int64(*_i32(a,uint32(l1)+uint32(_consts[112])))
fs=256
ft=9
lg= *_i64(a,uint32(b)+48)
fu=7
if ld<<(uint(fu)%64)+(lc*base.I64_extend_i32_s((i2*108- -64)>>7+i4)+fs)>>(uint(ft)%64)<=(base.I64_extend_i32_s((jg*108- -64)>>7+jh)*lf+fs)>>(uint(ft)%64)+lg<<(uint(fu)%64){goto b
}
ji= *_i32(a,uint32(b)+128)
*_i32(a,uint32(l6))=ji
jj= *_i32(a,uint32(b)+124)
*_i32(a,uint32(bE)+uint32(_consts[113]))=jj
goto b
K:jm= *_i32(a,uint32(l0)+uint32(_consts[109]))
jn= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+8)=jn
jo=m.T0[jm].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,k,l,b+160,b+8,b+432,l6,b+272,l1+n<<2+151348,b+276)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
goto b
L:if iA<=eQ{goto b
}
jk= *_i32(a,uint32(b)+128)
*_i32(a,uint32(l6))=jk
jl= *_i32(a,uint32(b)+124)
*_i32(a,uint32(bE)+uint32(_consts[113]))=jl
goto b
bS:bF=e0
goto bT
bU:bG=e1
goto bV
bW:jB=Fn29299(m,k,l,l6,h,f)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
bH=jB
goto bX
b0:ah=(base.I32_extend16_s(e7)+base.I32_extend16_s(e9))>>3
goto k
bZ:ah=(base.I32_extend16_s(e7)+base.I32_extend16_s(e9))>>2
goto k
bY:jR=Fn29264(m,ag+12,jM,b+208)
a=m.M
ah=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(jR)*lh- -8192)>>14))
goto k
b1:fb=bG
goto b2
b4:z= *_i32(a,uint32(l6))
fd=0
*_i32(a,uint32(c)+28)=fd
A=int32(uint32(z)>>16)
jS=A-q
*_u16(a,uint32(c)+26)=uint16(jS)
*_u16(a,uint32(c)+24)=uint16(z)
jT=A+q
*_u16(a,uint32(c)+22)=uint16(jT)
*_u16(a,uint32(c)+20)=uint16(z)
*_u16(a,uint32(c)+18)=uint16(A)
jU=z-q
*_u16(a,uint32(c)+16)=uint16(jU)
*_u16(a,uint32(c)+14)=uint16(A)
jV=z+q
*_u16(a,uint32(c)+12)=uint16(jV)
aR=fd-q
jW=int32(*_u8(a,uint32(p)+68))
if jW!=0{goto b6
}
j9=Fn29301(m,c+24,l6,i,h,e,c+4,f,g,c+28)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
kb=Fn29301(m,c+20,l6,i,h,e,c+4,f,g,c+28)
a=m.M
kc=m.ExcPending
if kc!=0{goto a
}
kd=Fn29301(m,c+16,l6,i,h,e,c+4,f,g,c+28)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
kf=Fn29301(m,c+12,l6,i,h,e,c+4,f,g,c+28)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
if uint32(kb)<uint32(j9){goto b7
}
bN=aR
b8:kh=bN+A
*_u16(a,uint32(c)+10)=uint16(kh)
if uint32(kf)<uint32(kd){goto b9
}
bO=aR
ca:ki=bO+z
*_u16(a,uint32(c)+8)=uint16(ki)
kj=Fn29301(m,c+8,l6,i,h,e,c+4,f,g,c+28)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
bP=bO
aS=bN
cb:bQ=int32(*_u16(a,uint32(l6)))
if bQ==z&65535{goto cc
}
if fc==0{goto f
}
ff=int32(*_u16(a,uint32(l6)+2))
if ff==A{goto cd
}
fg=aS
ce:bR=ff
fh=bP
fi=fg
cf:fj=fh+bQ
*_u16(a,uint32(c)+28)=uint16(fj)
*_u16(a,uint32(c)+30)=uint16(bR)
fk=bR+fi
*_u16(a,uint32(c)+26)=uint16(fk)
*_u16(a,uint32(c)+24)=uint16(bQ)
*_u16(a,uint32(c)+22)=uint16(fk)
*_u16(a,uint32(c)+20)=uint16(fj)
*_i32(a,uint32(c)+16)=0
kl=int32(*_u8(a,uint32(p)+68))
if kl!=0{goto cg
}
kt=Fn29301(m,c+28,l6,i,h,e,c+4,f,g,c+16)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
kv=Fn29301(m,c+24,l6,i,h,e,c+4,f,g,c+16)
a=m.M
kw=m.ExcPending
if kw!=0{goto a
}
kx= *_i32(a,uint32(c)+16)
if kx==0{goto f
}
ky=Fn29301(m,c+20,l6,i,h,e,c+4,f,g,c+16)
a=m.M
kz=m.ExcPending
if kz!=0{goto a
}
f:fl=1
q=int32(uint32(q)>>(uint(fl)%32))
bK=bK-fl
goto b3
b6:jX=Fn29300(m,k,l,c+24,l6,i,h,e,c+4,f,g,c+28)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
jZ=Fn29300(m,k,l,c+20,l6,i,h,e,c+4,f,g,c+28)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
j1=Fn29300(m,k,l,c+16,l6,i,h,e,c+4,f,g,c+28)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
j3=Fn29300(m,k,l,c+12,l6,i,h,e,c+4,f,g,c+28)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
if uint32(jZ)<uint32(jX){goto ch
}
bL=aR
ci:j5=bL+A
*_u16(a,uint32(c)+10)=uint16(j5)
if uint32(j3)<uint32(j1){goto cj
}
bM=aR
ck:j6=bM+z
*_u16(a,uint32(c)+8)=uint16(j6)
j7=Fn29300(m,k,l,c+8,l6,i,h,e,c+4,f,g,c+28)
a=m.M
j8=m.ExcPending
if j8!=0{goto a
}
bP=bM
aS=bL
goto cb
ch:bL=q
goto ci
cj:bM=q
goto ck
b7:bN=q
goto b8
b9:bO=q
goto ca
cc:fe=int32(*_u16(a,uint32(l6)+2))
if fe==A{goto f
}
if fc==0{goto f
}
bR=fe
fh=0-bP
fi=aS
goto cf
cd:fg=0-aS
goto ce
cg:km=Fn29300(m,k,l,c+28,l6,i,h,e,c+4,f,g,c+16)
a=m.M
kn=m.ExcPending
if kn!=0{goto a
}
ko=Fn29300(m,k,l,c+24,l6,i,h,e,c+4,f,g,c+16)
a=m.M
kp=m.ExcPending
if kp!=0{goto a
}
kq= *_i32(a,uint32(c)+16)
if kq==0{goto f
}
kr=Fn29300(m,k,l,c+20,l6,i,h,e,c+4,f,g,c+16)
a=m.M
ks=m.ExcPending
if ks!=0{goto a
}
goto f
cl: *_i32(a,uint32(fn)+16)=1
bU=bS
goto r
J:goto cl
}
func Fn31166(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,gS,b,B,gT,gU,cM,cN,gV,gW,ad,a4,cO,a5,cP,a6 int32
var a7,gX,gY,gZ,a8,cQ,cR,g0,cS,a9,ba,g1,bb,cT,bc,ae int32
var bd,g2,g3,g4,cU,o,cV,cW,cX,af,cY,cZ,g5,ag,be,c0 int32
var g6,c1,ah,bf,c2,bg,ai,c3,aj,c4,ak,c5,c6,g7,c7,bh int32
var al,N,c8,c9,g8,g9,ha,da,db,dc,dd,x,p,de,df,dg int32
var O,hb,dh,di,dj,hc,hd,dk,dl,dm,he,hf,bi,hg,hh,hi int32
var hj,s,dn,hk,do,hl,dp,y,dq,c,hm,hn,bj,dr,ds,ho int32
var dt,hp,du,dv,hq,dw,dx,dy,hr,hs,ht,hu,hv,am,hw,dz int32
var C,g,hx,hy,dA,hz,an,dB,hA,hB,ao,dC,bk,dD,ap,hC int32
var hD,hE,dE,dF,bl,dG,hF,hG,hH,dH,j,k,l,h,i,hI int32
var hJ,dI,bm,dJ,dK,bn,hK,dL,dM,hL,hM,hN,dN,bo,dO,dP int32
var P,dQ,hO,dR,dS,dT,hP,hQ,dU,Q,hR,hS,dV,bp,hT,hU int32
var hV,hW,hX,hY,hZ,h0,D,h1,dW,h2,h3,dX,dY,dZ,d0,d1 int32
var h4,h5,h6,d2,t,d3,d4,h7,h8,bq,h9,ia,R,ib,ic,id int32
var ie,ig,ih,ii,ij,ik,il,aq,d5,d6,im,in,io,d7,d8,ip int32
var S,d9,iq,ea,eb,ec,ir,is,ed,it,ee,iu,iv,ar,iw,as int32
var br,ix,at,bs,ef,eg,eh,iy,au,iz,ei,av,iA,ej,aw,iB int32
var iC,bt,iD,iE,iF,iG,bu,iH,ek,el,iI,iJ,iK,iL,iM,iN int32
var iO,iP,iQ,iR,iS,iT,iU,iV,iW,iX,iY,iZ,i0,i1,i2,i3 int32
var i4,i5,i6,q,em,en,bv,i7,i8,eo,ax,i9,ep,eq,er,es int32
var ja,jb,et,jc,eu,ay,jd,je,jf,jg,az,aA,T,aB,U,aC int32
var ev,bw,bx,jh,ew,ex,aD,ey,by,ji,jj,ez,jk,eA,jl,eB int32
var eC,jm,jn,eD,eE,eF,jo,eG,eH,bz,eI,eJ,eK,jp,eL,eM int32
var eN,jq,bA,eO,bB,eP,eQ,eR,bC,jr,aE,eS,eT,eU,eV,js int32
var aF,jt,eW,eX,eY,eZ,e0,e1,e2,e3,ju,e4,bD,e5,e6,jv int32
var jw,e,jx,jy,e7,jz,n,jA,E,jB,e8,e9,V,fa,aG,aH int32
var bE,fb,jC,fc,bF,jD,fd,jE,jF,jG,jH,fe,aI,z,aJ,bG int32
var ff,jI,fg,jJ,jK,jL,W,F,aK,bH,fh,jM,fi,X,jN,fj int32
var bI,u,aL,bJ,fk,jO,fl,f,jP,bK,bL,fm,aM,aN,aO,bM int32
var bN,aP,fn,bO,bP,bQ,fo,bR,bS,bT,fp,bU,bV,bW,fq,fr int32
var fs,bX,bY,aQ,v,bZ,w,Y,b0,Z,b1,b2,b3,G,jQ,ft int32
var fu,fv,b4,aa,jR,jS,fw,jT,jU,fx,jV,jW,fy,jX,jY,b5 int32
var fz,fA,aR,jZ,j0,fB,fC,H,j1,j2,b6,I,j3,j4,b7,J int32
var j5,j6,ab,fD,fE,b8,ac,j7,j8,fF,j9,ka,fG,kb,kc,fH int32
var kd,ke,b9,fI,fJ,aS,kf,kg,fK,fL,fM,kh,ki,ca,fN,kj int32
var cb,fO,cc,kk,fP,aT,kl,km,kn,ko,kp,kq,d,kr,ks,fQ int32
var kt,ku,cd,fR,ce,fS,kv,cf,fT,cg,kw,fU,ch,fV,fW,fX int32
var fY,kx,ci,fZ,ky,cj,f0,ck,kz,f1,cl,f2,f3,aU,cm,f4 int32
var f5,f6,kA,cn,f7,co,kB,f8,cp,cq,f9,ga,gb,gc,kC,cr int32
var gd,cs,kD,ge,ct,aV,gf,gg,gh,K,gi,kE,cu,gj,cv,kF int32
var gk,cw,aW,gl,gm,gn,cx,gp,gq,gr,gs,gt,aX,cy,gu,cz int32
var cA,gv,gw,gx,cB,A,aY,aZ,a0,kG,cC,cD,gy,cE,gz,gA int32
var L,gB,kH,cF,gC,cG,kI,gD,a1,gE,kJ,cH,gF,cI,kK,gG int32
var a2,kL,kM,kN,kO,kP,kQ,kR,kS,kT,kU,cJ int32
var kV,kW,kX,kY,kZ,k0,cK,gH,gI,k1,cL,gJ,gK,gL,gM,k2 int64
var gN,a3,gO,gP,gQ,gR,k3 int64
_,_,_,_,_,_,_,_,_=iJ,iM,iP,iS,iU,iX,i0,i3,kG
r=0
gS=m.G0
b=gS-16
m.G0=b
B= *_i32(a,uint32(l1)+100)
gT=Fn30803(m,l0,r)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
if gT!=0{goto b
}
cM=l1+184
cN=Fn30831(m,l0,25737520,cM)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
*_i32(a,uint32(b)+8)=cN
if cN!=0{goto b
}
gW= *_i32(a,uint32(cM))
if gW!=1885562369{goto b
}
ad= *_i32(a,uint32(l1)+188)
if ad==0{goto b
}
a4= *_i32(a,uint32(l0)+4)
if uint32(a4)<16{goto b
}
cO=int32(uint32(a4)>>4)
if base.B2i32(uint32(ad)<=9)&base.B2i32(uint32(ad)<=uint32(cO))==0{goto I
}
cP=ad
J:a6=0
a7=Fn30786(m,B,16,a6,cP,a6,b+8)
a=m.M
gX=m.ExcPending
if gX!=0{goto a
}
*_i32(a,uint32(l1)+192)=a7
gY= *_i32(a,uint32(b)+8)
if gY!=0{goto b
}
gZ= *_i32(a,uint32(l1)+188)
if gZ==0{bb=a7
cT=a6
goto p
}
a8=a7
cQ=r
K:cR=Fn30831(m,l0,25737536,a8)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
*_i32(a,uint32(b)+8)=cR
if cR!=0{goto h
}
cS=cQ+1
a9= *_i32(a,uint32(l1)+188)
if uint32(cS)<uint32(a9){a8=a8+16
cQ=cS
goto K
}
ba= *_i32(a,uint32(l1)+192)
if a9!=1{bb=ba
cT=a9
goto p
}
g1= *_i32(a,uint32(l0)+4)
bh=ba
al=g1
N=ba
q:c8= *_i32(a,uint32(N)+12)
if uint32(al)<uint32(c8){goto L
}
c9=al-c8
g8= *_i32(a,uint32(N)+8)
if uint32(c9)<uint32(g8){goto M
}
N: *_i32(a,uint32(b))=0
dc=bh
O: *_i64(a,uint32(l1))=1
dd=0
if l2<dd{cJ=dd
goto r
}
x= *_i32(a,uint32(l1)+100)
p=0
de=3
df= *_i32(a,uint32(l1)+188)
if df==p{goto P
}
dg=df
O=dc
Q:hb= *_i32(a,uint32(O))
if hb==1{goto R
}
dh=dg-1
if dh!=0{dg=dh
O=O+16
goto Q
}
j=0
k=de
l=p
e: *_i32(a,uint32(b)+8)=k
h=j
i=l
d:Fn30730(m,x,h)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
Fn30730(m,x,i)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
dI= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=dI
if dI!=0{goto b
}
bm= *_i32(a,uint32(l1)+188)
if bm==0{goto s
}
dJ= *_i32(a,uint32(l1)+192)
dK=bm
bn=dJ
S:hK= *_i32(a,uint32(bn))
if hK!=256{goto T
}
dN=dJ
bo=bm
dO=0
U:if bo==0{goto b
}
dP= *_i32(a,uint32(l1)+100)
P=dN
dQ=bo
V:hO= *_i32(a,uint32(P))
if hO!=4{goto W
}
dS= *_i32(a,uint32(P+12))
dT= *_i32(a,uint32(l0)+8)
if uint32(dS)<uint32(dT){goto b
}
hP=Fn30804(m,l0,dS-dT)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
if hP!=0{goto b
}
*_i32(a,uint32(b)+4)=0
dU= *_i32(a,uint32(P+8))
Q=Fn30830(m,l0,b+4)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
hS= *_i32(a,uint32(b)+4)
if hS!=0{goto b
}
dV=256
if(Q|dV)&-256!=dV{goto b
}
bp=Q&4
if uint32(Q)<=255{goto X
}
if bp!=0{goto Y
}
hZ=Fn30828(m,l0,b+4)
a=m.M
h0=m.ExcPending
if h0!=0{goto a
}
D=hZ
j:h1= *_i32(a,uint32(b)+4)
if h1!=0{goto b
}
dW=D-1
if uint32(Q)<=255{goto Z
}
h3=base.I32_div_u_s(dU,int32(5))
if uint32(h3)<=uint32(dW){goto b
}
aa:dX=65534
if uint32(dX)<=uint32(D){goto ab
}
dY=D
ac:dZ=dY+1
*_i32(a,uint32(l1)+288)=dZ
d0=0
d1=Fn30786(m,dP,16,d0,dZ,d0,b+4)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
*_i32(a,uint32(l1)+292)=d1
h5= *_i32(a,uint32(b)+4)
if h5!=0{goto b
}
h6= *_i32(a,uint32(l1)+288)
if uint32(h6)<2{goto t
}
if bp!=0{goto ad
}
d2=25737792
ae:t=d1
d3=1
af:d4=t+16
if base.B2i32(255<uint32(Q))==0{goto ag
}
bq=Fn30831(m,l0,25737824,b+8)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
if bq!=0{aq=bq
goto u
}
ia=int32(*_u8(a,uint32(b)+8))
R=128
ib=ia-R
*_u16(a,uint32(t+16))=uint16(ib)
ic=int32(*_u8(a,uint32(b)+9))
id=ic-R
*_u16(a,uint32(t+18))=uint16(id)
ie=int32(*_u8(a,uint32(b)+10))
ig=ie-R
*_u16(a,uint32(t+20))=uint16(ig)
ih=int32(*_u8(a,uint32(b)+11))
ii=ih-R
*_u16(a,uint32(t+22))=uint16(ii)
ij=0
*_u16(a,uint32(t+26))=uint16(ij)
ik=int32(*_u8(a,uint32(b)+12))
il=ik-R
*_u16(a,uint32(t+24))=uint16(il)
aq=bq
u:d5=0
*_i32(a,uint32(t+28))=d5
*_i32(a,uint32(b)+4)=aq
if aq==d5{goto ah
}
in= *_i32(a,uint32(l1)+292)
Fn30730(m,dP,in)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
*_i32(a,uint32(l1)+292)=0
d7= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=d7
if d7!=0{goto b
}
ai:d8= *_i32(a,uint32(l1)+188)
if d8==0{goto b
}
ip= *_i32(a,uint32(l1)+192)
S=ip
d9=d8
aj:iq= *_i32(a,uint32(S))
if iq!=8{goto ak
}
eb= *_i32(a,uint32(S+12))
ec= *_i32(a,uint32(l0)+8)
if uint32(eb)<uint32(ec){goto b
}
ir=Fn30804(m,l0,eb-ec)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
if ir!=0{goto b
}
ed=8
it= *_i32(a,uint32(S+ed))
ee=Fn30819(m,l0,ed)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
*_i32(a,uint32(b)+8)=ee
if ee!=0{goto b
}
iv= *_i32(a,uint32(l0)+36)
ar= *_i32(a,uint32(l0)+32)
if uint32(iv)<=uint32(ar+3){goto al
}
iw= *_i32(a,uint32(ar))
*_i32(a,uint32(l0)+32)=ar+4
as=iw
am:br=as&4
if br!=0{goto an
}
iy= *_i32(a,uint32(l0)+36)
au= *_i32(a,uint32(l0)+32)
if uint32(iy)<=uint32(au+3){goto ao
}
iz= *_i32(a,uint32(au))
*_i32(a,uint32(l0)+32)=au+4
ei=iz
ap:av=ei
aq:Fn30821(m,l0)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
if 255<uint32(as){goto b
}
ej=65534
if uint32(ej)<=uint32(av){goto ar
}
aw=av
as:iB= *_i32(a,uint32(l1)+288)
if aw!=iB-1{goto b
}
if av!=0{goto at
}
au:if br==0{goto av
}
iU=Fn30806(m,l0,b+8)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
iW= *_i32(a,uint32(b)+8)
if iW!=0{goto b
}
iX=Fn30806(m,l0,b+8)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
iZ= *_i32(a,uint32(b)+8)
if iZ!=0{goto b
}
i0=Fn30806(m,l0,b+8)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
i2= *_i32(a,uint32(b)+8)
if i2!=0{goto b
}
i3=Fn30806(m,l0,b+8)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
aw:i5= *_i32(a,uint32(b)+8)
if i5!=0{goto b
}
*_i32(a,uint32(l1)+312)=as
i6=m.G0
q=i6-16
m.G0=q
em=3
en= *_i32(a,uint32(l1)+188)
if en==0{e=em
goto c
}
bv=l1+296
i7= *_i32(a,uint32(l1)+192)
i8= *_i32(a,uint32(l1)+100)
eo=en
ax=i7
ax:i9= *_i32(a,uint32(ax))
if i9!=32{goto ay
}
eq=83
er= *_i32(a,uint32(ax+12))
es= *_i32(a,uint32(l0)+8)
if uint32(er)<uint32(es){e=eq
goto c
}
ja=Fn30804(m,l0,er-es)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
if ja!=0{e=eq
goto c
}
*_i32(a,uint32(q)+12)=0
et=Fn30830(m,l0,q+12)
a=m.M
jc=m.ExcPending
if jc!=0{goto a
}
eu= *_i32(a,uint32(q)+12)
if eu!=0{e=eu
goto c
}
if 255<uint32(et){e=3
goto c
}
ay=et&4
if ay!=0{goto az
}
jf=Fn30831(m,l0,25737888,bv)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
az=jf
aA: *_i32(a,uint32(q)+12)=az
if az!=0{e=az
goto c
}
aA=8
T=int32(*_u16(a,uint32(l1)+296))
aB=int32(*_u16(a,uint32(l1)+298))
if uint32(aB)<uint32(T){e=aA
goto c
}
if 255<uint32(aB){e=aA
goto c
}
U=int32(*_u16(a,uint32(l1)+300))
aC=int32(*_u16(a,uint32(l1)+302))
if uint32(aC)<uint32(U){e=aA
goto c
}
if 255<uint32(aC){e=aA
goto c
}
ev=int32(*_u16(a,uint32(l1)+304))
bw=ev&255
if uint32(aB)<uint32(bw){goto k
}
if uint32(bw)<uint32(T){goto k
}
bx=int32(uint32(ev)>>8)
if uint32(bx)<uint32(U){goto k
}
if uint32(bx)<=uint32(aC){ew=bw
ex=bx
goto aB
}
k:jh=U<<8+T
*_u16(a,uint32(l1)+304)=uint16(jh)
ew=T
ex=U
aB:aD=1
ey=(aC-U+aD)*(aB-T+aD)
by=Fn30819(m,l0,ey<<(uint(aD)%32))
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
*_i32(a,uint32(q)+12)=by
if by!=0{e=by
goto c
}
jj= *_i32(a,uint32(l0)+32)
ez=int32(*_u16(a,uint32(l1)+296))
jk=int32(*_u16(a,uint32(l1)+298))
eA=1
jl=int32(*_u16(a,uint32(l1)+300))
eB=jj+(ew-ez+(jk-ez+eA)*(ex-jl))<<(uint(eA)%32)
eC=0
jm=int32(*_u8(a,uint32(eB+base.B2i32(ay==eC))))
jn=int32(*_u8(a,uint32(eB+base.B2i32(ay!=eC))))
eD=jm<<8|jn
if eD!=65535{goto aC
}
eH=aD
aD:bz= *_i32(a,uint32(l1)+292)
eI=bz+eH<<4
kZ= *_i64(a,uint32(eI)+8)
*_i64(a,uint32(bz)+8)=kZ
k0= *_i64(a,uint32(eI))
*_i64(a,uint32(bz))=k0
eJ=0
eK=Fn30786(m,i8,2,eJ,ey,eJ,q+12)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
*_i32(a,uint32(l1)+308)=eK
eL= *_i32(a,uint32(q)+12)
if eL!=0{e=eL
goto c
}
eM=int32(*_u16(a,uint32(l1)+300))
eN=int32(*_u16(a,uint32(l1)+302))
if uint32(eM)<=uint32(eN){goto aE
}
aF:Fn30821(m,l0)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
jw= *_i32(a,uint32(q)+12)
e=jw
c:m.G0=q+16
*_i32(a,uint32(b))=e
if e!=0{goto b
}
if dO==0{goto aG
}
aH:e7= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=e7|18
jz=int32(*_u8(a,uint32(l1)+199))
if jz!=0{goto aI
}
aJ:n=0
jA=m.G0
E=jA-16
m.G0=E
*_i32(a,uint32(l1)+12)=n
*_i32(a,uint32(E)+12)=n
jB= *_i32(a,uint32(l1)+100)
e8=7
e9=8682731
V= *_i32(a,uint32(l1)+280)
if V<=n{goto aK
}
aG= *_i32(a,uint32(l1)+284)
aH=aG-8
bE=1
aL:fb=aH+12
jC= *_i32(a,uint32(aH+8))
fc=Fn37990(m,jC,9190456)
a=m.M
if V<=bE{goto aM
}
if fc!=0{aH=fb
bE=bE+1
goto aL
}
aM:bF=2
if fc!=0{aI=bF
z=n
goto l
}
jD=int32(*_u8(a,uint32(fb)))
if jD==0{aI=bF
z=n
goto l
}
fd=aH+16
jE= *_i32(a,uint32(fd))
jF=int32(*_u8(a,uint32(jE)))
switch jF-73{case 0,6,32,38:goto aN
default:aI=bF
z=n
}
l:aJ=aG-8
bG=1
aO:ff=aJ+12
jI= *_i32(a,uint32(aJ+8))
fg=Fn37990(m,jI,9300315)
a=m.M
if V<=bG{goto aP
}
if fg!=0{aJ=ff
bG=bG+1
goto aO
}
aP:if fg!=0{W=r
F=1
goto m
}
jJ=int32(*_u8(a,uint32(ff)))
if jJ==0{W=r
F=1
goto m
}
jK= *_i32(a,uint32(aJ+16))
jL=int32(*_u8(a,uint32(jK)))
if jL|32!=98{W=r
F=1
goto m
}
*_i32(a,uint32(l1)+12)=aI
W=9010400
F=0
m:aK=aG-8
bH=1
aQ:fh=aK+12
jM= *_i32(a,uint32(aK+8))
fi=Fn37990(m,jM,9300678)
a=m.M
if V<=bH{goto aR
}
if fi!=0{aK=fh
bH=bH+1
goto aQ
}
aR:X=0
if fi!=0{u=X
goto f
}
jN=int32(*_u8(a,uint32(fh)))
if jN==0{u=X
goto f
}
fj= *_i32(a,uint32(aK+16))
bI=int32(*_u8(a,uint32(fj)))
if bI==0{u=X
goto f
}
if bI==78{u=X
goto f
}
if bI==110{u=X
goto f
}
u=fj
f:aL=aG-8
bJ=1
aS:fk=aL+12
jO= *_i32(a,uint32(aL+8))
fl=Fn37990(m,jO,9300717)
a=m.M
if V<=bJ{goto aT
}
if fl!=0{aL=fk
bJ=bJ+1
goto aS
}
aT:f=0
if fl!=0{bM=f
bN=f
aP=f
goto v
}
jP=int32(*_u8(a,uint32(fk)))
if jP==0{aM=f
aN=f
aO=f
goto n
}
bK= *_i32(a,uint32(aL+16))
bL=int32(*_u8(a,uint32(bK)))
if bL==0{aM=f
aN=f
aO=f
goto n
}
if bL==78{aM=f
aN=f
aO=f
goto n
}
if bL==110{bM=f
bN=f
aP=f
goto v
}
fm=Fn37997(m,bK)
a=m.M
aM=bK
aN=fm
aO=fm+1
n:bM=aM
bN=aN
aP=aO
v:if F!=0{goto aU
}
fn=Fn37997(m,W)
a=m.M
bO=aP+fn+1
bP=fn
bQ=W
aV:if z!=0{goto aW
}
bR=bO
bS=r
bT=0
aX:if u==0{goto aY
}
fp=Fn37997(m,u)
a=m.M
bU=bR+fp+1
bV=u
bW=fp
aZ:fq=0
fr=base.B2i32(z==fq)
fs=base.B2i32(u==fq)
if bU!=0{goto a0
}
bX=fs
bY=8
aQ=e9
v=e8
bZ=bV
w=bW
Y=bP
b0=bQ
Z=bS
b1=F
b2=bT
b3=fr
w:G=Fn30775(m,jB,bY,E+12)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
*_i32(a,uint32(l1)+24)=G
ft= *_i32(a,uint32(E)+12)
if ft==0{goto a1
}
ca=ft
a2:m.G0=E+16
*_i32(a,uint32(b))=ca
if ca!=0{goto b
}
fN= *_i32(a,uint32(l1)+280)
if 0<fN{goto a3
}
a4:aT=0
a5:if aT==0{goto x
}
kl=int32(*_u8(a,uint32(aT)+4))
if kl==0{goto x
}
km= *_i32(a,uint32(aT)+8)
kn=Fn30840(m,B,km,b)
a=m.M
ko=m.ExcPending
if ko!=0{goto a
}
*_i32(a,uint32(l1)+20)=kn
kp= *_i32(a,uint32(b))
if kp==0{goto y
}
b:cJ=3
r:m.G0=b+16
return cJ
a:return 0
I:if 144<=uint32(a4){goto a6
}
a5=cO
a7: *_i32(a,uint32(l1)+188)=a5
cP=a5
goto J
a6:a5=9
goto a7
h:g9= *_i32(a,uint32(l1)+192)
Fn30730(m,B,g9)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
da=0
*_i32(a,uint32(l1)+192)=da
db= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=db
if db!=0{goto b
}
dc=da
goto O
z: *_i32(a,uint32(b)+8)=9
goto h
p:bc=0
ae=cT
a8:bd=bc+1
if bd==ae{goto a9
}
g4= *_i32(a,uint32(bb)+12)
cU=0
o=bb
cV=g4
cW=cU
cX=cU
ba:af=o+16
cY=o+28
cZ= *_i32(a,uint32(cY))
if uint32(cZ)<uint32(cV){goto bb
}
ag=cZ
be=cX
bc:c0= *_i32(a,uint32(o+8))
if uint32(ag)<uint32(c0){goto z
}
g6= *_i32(a,uint32(o+12))
if uint32(ag-c0)<uint32(g6){goto z
}
c1=cW+1
ah= *_i32(a,uint32(l1)+188)
if uint32(c1)<uint32(ah+(bc^-1)){o=af
cV=ag
cW=c1
cX=be
goto ba
}
bf=ah-1
if be!=0{goto bd
}
be:c2= *_i32(a,uint32(l0)+4)
bg= *_i32(a,uint32(l1)+192)
if bf==0{bh=bg
al=c2
N=bg
goto q
}
ai=bg
c3=ah
aj=c2
c4=bf
bf:ak=ai+12
c5=c4
bg:c6= *_i32(a,uint32(ak-4))
if uint32(c6)<=uint32(aj){goto bh
}
bi: *_i32(a,uint32(b)+8)=8
goto h
a9:g2= *_i32(a,uint32(l0)+4)
g3= *_i32(a,uint32(l1)+192)
ai=g3
c3=ae
aj=g2
c4=ae-1
goto bf
bb:kV= *_i64(a,uint32(af)+8)
kW= *_i64(a,uint32(af))
kX= *_i64(a,uint32(o)+8)
*_i64(a,uint32(o+24))=kX
kY= *_i64(a,uint32(o))
*_i64(a,uint32(o))=kW
*_i64(a,uint32(o)+8)=kV
*_i64(a,uint32(af))=kY
g5= *_i32(a,uint32(cY))
ag=g5
be=1
goto bc
bd:if uint32(bd)<uint32(bf){bc=bd
ae=ah
goto a8
}
goto be
bj:bh=ai
al=aj
N=ai+c3<<4-16
goto q
bk:c7=c5-1
if c7!=0{ak=ak+16
c5=c7
goto bg
}
goto bj
bh:g7= *_i32(a,uint32(ak))
if uint32(g7)<=uint32(aj-c6){goto bk
}
goto bi
L: *_i32(a,uint32(b)+8)=8
goto h
M: *_i32(a,uint32(N)+8)=c9
goto N
P:j=0
k=de
l=p
goto e
R:di= *_i32(a,uint32(O+12))
dj= *_i32(a,uint32(l0)+8)
if uint32(di)<uint32(dj){goto A
}
hc=Fn30804(m,l0,di-dj)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if hc!=0{goto A
}
*_i32(a,uint32(b)+8)=0
dk=8
dl= *_i32(a,uint32(O+dk))
dm=Fn30830(m,l0,b+dk)
a=m.M
he=m.ExcPending
if he!=0{goto a
}
hf= *_i32(a,uint32(b)+8)
if hf!=0{goto bl
}
if 255<uint32(dm){goto bm
}
bi=dm&4
if bi!=0{goto bn
}
hi=Fn30830(m,l0,b+8)
a=m.M
hj=m.ExcPending
if hj!=0{goto a
}
s=hi
bo:dn=0
hk= *_i32(a,uint32(b)+8)
if hk!=0{h=dn
i=p
goto d
}
do=8
hl=base.I32_div_u_s(dl,int32(9))
if uint32(hl)<uint32(s){j=dn
k=do
l=p
goto e
}
dp=256
if uint32(dp)<=uint32(s){goto bp
}
y=s
bq: *_i32(a,uint32(l1)+280)=y
dq=0
c=Fn30786(m,x,12,dq,y,dq,b+8)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
hn= *_i32(a,uint32(b)+8)
if hn!=0{h=c
i=p
goto d
}
if s!=0{goto br
}
bs:dv=Fn30804(m,l0,(s-y)*9)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
*_i32(a,uint32(b)+8)=dv
dw=0
if dv!=0{goto bt
}
dx=s&3
if dx==0{goto B
}
dy=Fn30804(m,l0,4-dx)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
*_i32(a,uint32(b)+8)=dy
if dy==0{goto B
}
j=c
k=83
l=dw
goto e
A:j=0
k=83
l=p
goto e
bl:h=0
i=p
goto d
bm:h=0
i=p
goto d
bn:hg=Fn30806(m,l0,b+8)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
s=hg
goto bo
bp:y=dp
goto bq
br:bj=p
bu:dr=c+bj
if bi!=0{goto bv
}
dt=Fn30831(m,l0,25737600,dr)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
*_i32(a,uint32(b)+8)=dt
if dt!=0{h=c
i=0
goto d
}
bw:du=bj+12
if y*12!=du{bj=du
goto bu
}
goto bs
bv:ds=Fn30831(m,l0,25737568,dr)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
*_i32(a,uint32(b)+8)=ds
if ds==0{goto bw
}
h=c
i=0
goto d
bt:j=c
k=83
l=dw
goto e
B:if bi!=0{goto bx
}
hu=Fn30830(m,l0,b+8)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
am=hu
by:hw= *_i32(a,uint32(b)+8)
if hw!=0{goto bz
}
if uint32(s*-9+dl)<uint32(am){goto bA
}
dz=16777472
if uint32(dz)<=uint32(am){goto bB
}
C=am
bC:g=Fn30775(m,x,C+1,b+8)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
hy= *_i32(a,uint32(b)+8)
if hy!=0{h=c
i=g
goto d
}
dA=Fn30801(m,l0,g,C)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
*_i32(a,uint32(b)+8)=dA
if dA!=0{h=c
i=g
goto d
}
an=0
*_u8(a,uint32(C+g))=uint8(an)
dB=Fn30732(m,x,12,an,y,an,b+8)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
hB= *_i32(a,uint32(b)+8)
if hB!=0{h=c
i=g
goto d
}
*_i32(a,uint32(l1)+284)=dB
if s==0{j=c
k=an
l=g
goto e
}
ao=0
bD:dC=9
bk=c+ao
dD= *_i32(a,uint32(bk))
if uint32(C)<uint32(dD){j=c
k=dC
l=g
goto e
}
ap=dB+ao
hC=Fn30840(m,x,g+dD,b+8)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
*_i32(a,uint32(ap))=hC
hE= *_i32(a,uint32(b)+8)
if hE!=0{h=c
i=g
goto d
}
dE=4
dF=int32(*_u8(a,uint32(bk+dE)))
*_u8(a,uint32(ap+dE))=uint8(dF)
bl= *_i32(a,uint32(bk+8))
if dF!=0{goto bE
}
*_i32(a,uint32(ap+8))=bl
bF:dH=ao+12
if y*12!=dH{ao=dH
goto bD
}
j=c
k=0
l=g
goto e
bx:hs=Fn30806(m,l0,b+8)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
am=hs
goto by
bz:h=c
i=0
goto d
bA:j=c
k=do
l=0
goto e
bB:C=dz
goto bC
bE:if uint32(C)<uint32(bl){j=c
k=dC
l=g
goto e
}
dG=8
hF=Fn30840(m,x,g+bl,b+dG)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
*_i32(a,uint32(ap+dG))=hF
hH= *_i32(a,uint32(b)+8)
if hH==0{goto bF
}
h=c
i=g
goto d
s:dM=Fn31176(m,l0,l1,2)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
*_i32(a,uint32(b))=dM
if dM!=0{goto b
}
hM= *_i32(a,uint32(l1)+188)
hN= *_i32(a,uint32(l1)+192)
dN=hN
bo=hM
dO=1
goto U
T:dL=dK-1
if dL!=0{dK=dL
bn=bn+16
goto S
}
goto s
W:dR=dQ-1
if dR!=0{P=P+16
dQ=dR
goto V
}
goto b
X:if bp!=0{goto bG
}
hV=Fn30830(m,l0,b+4)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
D=hV
goto j
bG:hT=Fn30806(m,l0,b+4)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
D=hT
goto j
Y:hX=Fn30802(m,l0,b+4)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
D=hX
goto j
Z:h2=base.I32_div_u_s(dU,int32(12))
if uint32(dW)<uint32(h2){goto aa
}
goto b
ab:dY=dX
goto ac
t: *_i32(a,uint32(b))=0
goto ai
ad:d2=25737760
goto ae
ag:h7=Fn30831(m,l0,d2,d4)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
aq=h7
goto u
ah:d6=d3+1
im= *_i32(a,uint32(l1)+288)
if uint32(im)<=uint32(d6){goto t
}
t=d4
d3=d6
goto af
ak:ea=d9-1
if ea!=0{S=S+16
d9=ea
goto aj
}
goto b
al: *_i32(a,uint32(l0)+32)=ar
as=0
goto am
an:ix= *_i32(a,uint32(l0)+36)
at= *_i32(a,uint32(l0)+32)
if uint32(at+3)<uint32(ix){goto bH
}
eg=0
eh=at
bI: *_i32(a,uint32(l0)+32)=eh
av=eg
goto aq
bH:bs= *_i32(a,uint32(at))
ef=8
eg=int32(uint32((bs^base.I32_rotr(bs,int32(16)))&-16711936)>>(uint(ef)%32))^base.I32_rotr(bs,ef)
eh=at+4
goto bI
ao: *_i32(a,uint32(l0)+32)=au
ei=0
goto ap
ar:aw=ej
goto as
at:iC= *_i32(a,uint32(l0)+8)
bt=0
bJ:if br!=0{goto bK
}
iF=Fn30830(m,l0,b+8)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
bu=iF
bL:iH= *_i32(a,uint32(l1)+292)
if uint32(bu)<=uint32(it){goto bM
}
ek=0
bN: *_i32(a,uint32(iH+bt+28))=iC+aw<<2+16+ek
el=bt+16
if aw<<4!=el{bt=el
goto bJ
}
iI= *_i32(a,uint32(b)+8)
if iI!=0{goto b
}
goto au
bK:iD=Fn30806(m,l0,b+8)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
bu=iD
goto bL
bM:ek=bu
goto bN
av:iJ=Fn30830(m,l0,b+8)
a=m.M
iK=m.ExcPending
if iK!=0{goto a
}
iL= *_i32(a,uint32(b)+8)
if iL!=0{goto b
}
iM=Fn30830(m,l0,b+8)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
iO= *_i32(a,uint32(b)+8)
if iO!=0{goto b
}
iP=Fn30830(m,l0,b+8)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
iR= *_i32(a,uint32(b)+8)
if iR!=0{goto b
}
iS=Fn30830(m,l0,b+8)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
goto aw
ay:ep=eo-1
if ep!=0{eo=ep
ax=ax+16
goto ax
}
e=em
goto c
az:jd=Fn30831(m,l0,25737856,bv)
a=m.M
je=m.ExcPending
if je!=0{goto a
}
az=jd
goto aA
aC:eE=1
eF=(eD+eE)&65535
jo= *_i32(a,uint32(l1)+288)
if uint32(jo)<=uint32(eF){goto bO
}
eG=eF
bP:eH=eG
goto aD
bO:eG=eE
goto bP
aE:jq=int32(*_u16(a,uint32(l1)+298))
bA=eK
eO=eN
bB=jq
eP=eM
bQ:eQ=int32(*_u16(a,uint32(bv)))
if uint32(eQ)<=uint32(bB&65535){goto bR
}
e4=bA
bD=eO
e5=bB
bS:e6=eP+1
if uint32(e6&65535)<=uint32(bD){bA=e4
eO=bD
bB=e5
eP=e6
goto bQ
}
goto aF
bR:eR=eQ
bC=bA
bT:if ay!=0{goto bU
}
js= *_i32(a,uint32(l0)+36)
aF= *_i32(a,uint32(l0)+32)
if uint32(js)<=uint32(aF+1){goto bV
}
jt=int32(*_u16(a,uint32(aF)))
eW=jt
eX=aF+2
bW: *_i32(a,uint32(l0)+32)=eX
eY=eW
bX:eZ=eY+1
if 65535<=uint32(eZ){goto bY
}
e0=eZ
bZ: *_u16(a,uint32(bC))=uint16(e0)
e1=bC+2
e2=int32(*_u16(a,uint32(l1)+298))
e3=eR+1
if uint32(e3&65535)<=uint32(e2){eR=e3
bC=e1
goto bT
}
ju=int32(*_u16(a,uint32(l1)+302))
e4=e1
bD=ju
e5=e2
goto bS
bU:jr= *_i32(a,uint32(l0)+36)
aE= *_i32(a,uint32(l0)+32)
if uint32(aE+1)<uint32(jr){goto b0
}
eU=0
eV=aE
b1: *_i32(a,uint32(l0)+32)=eV
eY=eU&65535
goto bX
b0:eS=int32(*_u16(a,uint32(aE)))
eT=8
eU=eS<<(uint(eT)%32)|int32(uint32(eS)>>(uint(eT)%32))
eV=aE+2
goto b1
bV:eW=0
eX=aF
goto bW
bY:e0=65535
goto bZ
aG:jx=Fn31176(m,l0,l1,256)
a=m.M
jy=m.ExcPending
if jy!=0{goto a
}
if jx!=0{goto b
}
goto aH
aI: *_i32(a,uint32(l1)+8)=e7|22
goto aJ
aK:fa=1
bX=fa
bY=8
aQ=e9
v=e8
bZ=n
w=n
Y=n
b0=r
Z=r
b1=fa
b2=r
b3=1
goto w
aN: *_i32(a,uint32(l1)+12)=1
jG= *_i32(a,uint32(fd))
jH=int32(*_u8(a,uint32(jG)))
if jH&223==79{goto b2
}
fe=9114464
b3:aI=3
z=fe
goto l
b2:fe=8879696
goto b3
aU:bO=aP
bP=n
bQ=0
goto aV
aW:fo=Fn37997(m,z)
a=m.M
bR=bO+fo+1
bS=fo
bT=z
goto aX
aY:bU=bR
bV=n
bW=0
goto aZ
a0:bX=fs
bY=bU
aQ=bM
v=bN
bZ=bV
w=bW
Y=bP
b0=bQ
Z=bS
b1=F
b2=bT
b3=fr
goto w
a1:if aQ!=0{goto b4
}
H=G
b5:if b1==0{goto b6
}
I=H
b7:if b3==0{goto b8
}
J=I
b9:if bX!=0{goto ca
}
j5= *_i32(a,uint32(l1)+24)
if j5!=J{goto cb
}
ab=J
cc:if w!=0{goto cd
}
ce:if w==0{goto C
}
fD=w&3
fE=0
if 4<=uint32(w){goto cf
}
fI=fE
cg:fJ=fD
aS=ab+fI
ch:kf=int32(*_u8(a,uint32(aS)))
if kf==32{goto ci
}
cj:fK=1
fL=fJ-fK
if fL!=0{fJ=fL
aS=aS+fK
goto ch
}
C:fM=ab+w
ck:kh=0
*_u8(a,uint32(fM))=uint8(kh)
ki= *_i32(a,uint32(E)+12)
ca=ki
goto a2
b4:if v!=0{goto cl
}
cm:if v==0{goto D
}
fu=v&3
fv=0
if 4<=uint32(v){goto cn
}
fz=fv
co:fA=fu
aR=G+fz
cp:jZ=int32(*_u8(a,uint32(aR)))
if jZ==32{goto cq
}
cr:fB=1
fC=fA-fB
if fC!=0{fA=fC
aR=aR+fB
goto cp
}
D:H=G+v
goto b5
cl:base.MemoryCopy(m,G,aQ,v)
goto cm
cn:b4=fv
cs:aa=G+b4
jR=int32(*_u8(a,uint32(aa)))
if jR==32{goto ct
}
cu:fw=aa+1
jT=int32(*_u8(a,uint32(fw)))
if jT==32{goto cv
}
cw:fx=aa+2
jV=int32(*_u8(a,uint32(fx)))
if jV==32{goto cx
}
cy:fy=aa+3
jX=int32(*_u8(a,uint32(fy)))
if jX==32{goto cz
}
cA:b5=b4+4
if v&-4!=b5{b4=b5
goto cs
}
if fu==0{goto D
}
fz=b5
goto co
ct:jS=45
*_u8(a,uint32(aa))=uint8(jS)
goto cu
cv:jU=45
*_u8(a,uint32(fw))=uint8(jU)
goto cw
cx:jW=45
*_u8(a,uint32(fx))=uint8(jW)
goto cy
cz:jY=45
*_u8(a,uint32(fy))=uint8(jY)
goto cA
cq:j0=45
*_u8(a,uint32(aR))=uint8(j0)
goto cr
b6:j1= *_i32(a,uint32(l1)+24)
if j1!=H{goto cB
}
b6=H
cC:if Y!=0{goto cD
}
cE:I=b6+Y
goto b7
cB:j2=32
*_u8(a,uint32(H))=uint8(j2)
b6=H+1
goto cC
cD:base.MemoryCopy(m,b6,b0,Y)
goto cE
b8:j3= *_i32(a,uint32(l1)+24)
if j3!=I{goto cF
}
b7=I
cG:if Z!=0{goto cH
}
cI:J=b7+Z
goto b9
cF:j4=32
*_u8(a,uint32(I))=uint8(j4)
b7=I+1
goto cG
cH:base.MemoryCopy(m,b7,b2,Z)
goto cI
ca:fM=J
goto ck
cb:j6=32
*_u8(a,uint32(J))=uint8(j6)
ab=J+1
goto cc
cd:base.MemoryCopy(m,ab,bZ,w)
goto ce
cf:b8=fE
cJ:ac=ab+b8
j7=int32(*_u8(a,uint32(ac)))
if j7==32{goto cK
}
cL:fF=ac+1
j9=int32(*_u8(a,uint32(fF)))
if j9==32{goto cM
}
cN:fG=ac+2
kb=int32(*_u8(a,uint32(fG)))
if kb==32{goto cO
}
cP:fH=ac+3
kd=int32(*_u8(a,uint32(fH)))
if kd==32{goto cQ
}
cR:b9=b8+4
if w&-4!=b9{b8=b9
goto cJ
}
if fD==0{goto C
}
fI=b9
goto cg
cK:j8=45
*_u8(a,uint32(ac))=uint8(j8)
goto cL
cM:ka=45
*_u8(a,uint32(fF))=uint8(ka)
goto cN
cO:kc=45
*_u8(a,uint32(fG))=uint8(kc)
goto cP
cQ:ke=45
*_u8(a,uint32(fH))=uint8(ke)
goto cR
ci:kg=45
*_u8(a,uint32(aS))=uint8(kg)
goto cj
y: *_i32(a,uint32(l1)+28)=1
kq= *_i32(a,uint32(l1)+288)
*_i32(a,uint32(l1)+16)=kq
d=Fn30728(m,B,16,b)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
*_i32(a,uint32(l1)+32)=d
ks= *_i32(a,uint32(b))
if ks!=0{goto b
}
fQ=32767
kt= *_i32(a,uint32(l1)+208)
ku= *_i32(a,uint32(l1)+204)
cd=kt+ku
fR=cd>>31
if uint32(cd-32768)<4294901761{goto cS
}
ce=cd^fR-fR
cT: *_u16(a,uint32(d))=uint16(ce)
fS= *_i32(a,uint32(l1)+280)
if 0<fS{goto cU
}
cV:ch=0
cW:if ch!=0{goto cX
}
fY=1
kx=base.I32_div_s(base.I32_extend16_s(ce)<<(uint(fY)%32)|fY,int32(3))
ci=kx
E: *_u16(a,uint32(d)+2)=uint16(ci)
fZ= *_i32(a,uint32(l1)+280)
if 0<fZ{goto cY
}
cZ:cl=0
c0:if cl!=0{goto c1
}
c2:f6= *_i32(a,uint32(l1)+280)
if 0<f6{goto c3
}
c4:cp=0
c5:if cp!=0{goto c6
}
c7:gb=0
gc= *_i32(a,uint32(l1)+280)
if gb<gc{goto c8
}
c9:ct=0
da:if ct==0{K=gb
goto F
}
aV= *_i32(a,uint32(ct)+8)
if uint32(aV-32768)<4294901761{K=32767
goto F
}
gf=0
gg=16
if aV<gf{goto db
}
gh=aV
dc:K=gh
F:gi= *_i32(a,uint32(l1)+280)
if 0<gi{goto dd
}
de:cw=0
df:if cw!=0{goto dg
}
gp= *_i32(a,uint32(d)+12)
if gp!=0{L=gp
goto g
}
gq= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+12)=gq
L=gq
g: *_i32(a,uint32(d)+8)=L
gB= *_i32(a,uint32(l1)+280)
if 0<gB{goto dh
}
di:a1=0
dj:gE= *_i32(a,uint32(l1)+280)
if 0<gE{goto dk
}
G:a2=0
dl:if a1==0{goto i
}
kL=int32(*_u8(a,uint32(a1)+4))
if kL==0{goto i
}
if a2==0{goto i
}
kM=int32(*_u8(a,uint32(a2)+4))
if kM==0{goto i
}
kN= *_i32(a,uint32(a2)+8)
kO=Fn30840(m,B,kN,b)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
*_i32(a,uint32(l1)+176)=kO
kQ= *_i32(a,uint32(b))
if kQ!=0{goto b
}
kR= *_i32(a,uint32(a1)+8)
kS=Fn30840(m,B,kR,b)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
*_i32(a,uint32(l1)+180)=kS
i:kU= *_i32(a,uint32(b))
if kU!=0{goto b
}
cJ=0
goto r
x: *_i32(a,uint32(l1)+20)=0
goto y
a3:kj= *_i32(a,uint32(l1)+284)
cb=1
fO=kj-12
dm:cc=fO+12
kk= *_i32(a,uint32(cc))
fP=Fn37990(m,kk,9299543)
a=m.M
if fN<=cb{goto dn
}
if fP!=0{cb=cb+1
fO=cc
goto dm
}
dn:if fP==0{aT=cc
goto a5
}
goto a4
cS:ce=fQ
goto cT
cU:kv= *_i32(a,uint32(l1)+284)
cf=1
fT=kv-12
do:cg=fT+12
kw= *_i32(a,uint32(cg))
fU=Fn37990(m,kw,9273918)
a=m.M
if fS<=cf{goto dp
}
if fU!=0{cf=cf+1
fT=cg
goto do
}
dp:if fU==0{ch=cg
goto cW
}
goto cV
cX:fV= *_i32(a,uint32(ch)+8)
if uint32(fV-327666)<4294311965{ci=fQ
goto E
}
fW=base.I32_div_s(fV+5,int32(10))
fX=fW>>31
ci=fW^fX-fX
goto E
cY:ky= *_i32(a,uint32(l1)+284)
cj=1
f0=ky-12
dq:ck=f0+12
kz= *_i32(a,uint32(ck))
f1=Fn37990(m,kz,9287354)
a=m.M
if fZ<=cj{goto dr
}
if f1!=0{cj=cj+1
f0=ck
goto dq
}
dr:if f1==0{cl=ck
goto c0
}
goto cZ
c1:f2= *_i32(a,uint32(cl)+8)
f3=f2>>31
aU=f2^f3-f3
if uint32(aU)<=328898{goto ds
}
f5=32767
dt: *_i32(a,uint32(d)+4)=f5
goto c2
ds:cK=base.I64_extend_i32_s(int32(72270))
if cK==0{goto du
}
gH=base.I64_extend_i32_s(aU)
if aU<0{goto dv
}
gI=gH
dw:k1=base.I64_div_u_s(base.I64_extend_i32_s(int32(460800))*gI+int64(uint64(cK)>>1),cK)
cm=base.I32_wrap_i64(k1)
dx:if aU>>31|1<0{goto dy
}
f4=cm
dz:f5=f4
goto dt
du:cm=2147483647
goto dx
dv:gI=0-gH
goto dw
dy:f4=0-cm
goto dz
c3:kA= *_i32(a,uint32(l1)+284)
cn=1
f7=kA-12
dA:co=f7+12
kB= *_i32(a,uint32(co))
f8=Fn37990(m,kB,9287558)
a=m.M
if f6<=cn{goto dB
}
if f8!=0{cn=cn+1
f7=co
goto dA
}
dB:if f8==0{cp=co
goto c5
}
goto c4
c6:cq= *_i32(a,uint32(cp)+8)
f9=cq>>31
if uint32(cq-32768)<4294901761{goto dC
}
ga=(cq^f9-f9)<<6
dD: *_i32(a,uint32(d)+12)=ga
goto c7
dC:ga=2097088
goto dD
c8:kC= *_i32(a,uint32(l1)+284)
cr=1
gd=kC-12
dE:cs=gd+12
kD= *_i32(a,uint32(cs))
ge=Fn37990(m,kD,9173826)
a=m.M
if gc<=cr{goto dF
}
if ge!=0{cr=cr+1
gd=cs
goto dE
}
dF:if ge==0{ct=cs
goto da
}
goto c9
db:gh=(gf-aV<<(uint(gg)%32))>>(uint(gg)%32)
goto dc
o:if K==0{L=A
goto g
}
if aY&65535==0{L=A
goto g
}
aZ=base.I32_extend16_s(aY)
a0=0
gN=base.I64_extend_i32_s(aZ)
kG=base.B2i32(aZ<a0)
if aZ<a0{goto dG
}
a3=gN
dH:if a3==0{goto dI
}
gO=base.I64_extend_i32_s(K)
if K<0{goto dJ
}
gP=gO
dK:gQ=base.I64_extend_i32_s(A)
if A<0{goto dL
}
gR=gQ
dM:k3=base.I64_div_u_s(gP*gR+int64(uint64(a3)>>1),a3)
cC=base.I32_wrap_i64(k3)
dN:cD=0
gy=A>>31|1
if K<cD{goto dO
}
cE=gy
dP:if aZ<a0{goto dQ
}
gz=cE
dR:if gz<0{goto dS
}
gA=cC
dT:L=gA
goto g
H:cz=base.I32_extend16_s(cy)
cL=base.I64_extend_i32_s(int32(72))
if cL==0{goto dU
}
gJ=base.I64_extend_i32_s(cz)
if cz<0{goto dV
}
gK=gJ
dW:gL=base.I64_extend_i32_s(aX)
if aX<0{goto dX
}
gM=gL
dY:k2=base.I64_div_u_s(gK*gM+int64(uint64(cL)>>1),cL)
cA=base.I32_wrap_i64(k2)
dZ:gv=0
gw=aX>>31|1
if cz<gv{goto d0
}
gx=gw
d1:if gx<0{goto d2
}
cB=cA
d3: *_i32(a,uint32(gu))=cB
A=cB
aY=cy
goto o
d4:gr=32767
gs= *_i32(a,uint32(d)+12)
if gs!=0{A=gs
aY=gr
goto o
}
gt= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+12)=gt
aX=gt
cy=gr
gu=d+12
goto H
dd:kE= *_i32(a,uint32(l1)+284)
cu=1
gj=kE-12
d5:cv=gj+12
kF= *_i32(a,uint32(cv))
gk=Fn37990(m,kF,9166533)
a=m.M
if gi<=cu{goto d6
}
if gk!=0{cu=cu+1
gj=cv
goto d5
}
d6:if gk==0{cw=cv
goto df
}
goto de
dg:aW= *_i32(a,uint32(cw)+8)
if uint32(aW-32768)<4294901761{goto d4
}
gl=aW>>31
gm=aW^gl-gl
gn= *_i32(a,uint32(d)+12)
if gn!=0{A=gn
aY=gm
goto o
}
cx= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+12)=cx
if aW==0{L=cx
goto g
}
aX=cx
cy=gm
gu=d+12
goto H
dU:cA=2147483647
goto dZ
dV:gK=0-gJ
goto dW
dX:gM=0-gL
goto dY
d0:gx=gv-gw
goto d1
d2:cB=0-cA
goto d3
dG:a3=0-gN
goto dH
dI:cC=2147483647
goto dN
dJ:gP=0-gO
goto dK
dL:gR=0-gQ
goto dM
dO:cE=cD-gy
goto dP
dQ:gz=cD-cE
goto dR
dS:gA=a0-cC
goto dT
dh:kH= *_i32(a,uint32(l1)+284)
cF=1
gC=kH-12
d7:cG=gC+12
kI= *_i32(a,uint32(cG))
gD=Fn37990(m,kI,9167335)
a=m.M
if gB<=cF{goto d8
}
if gD!=0{cF=cF+1
gC=cG
goto d7
}
d8:if gD==0{a1=cG
goto dj
}
goto di
dk:kJ= *_i32(a,uint32(l1)+284)
cH=1
gF=kJ-12
d9:cI=gF+12
kK= *_i32(a,uint32(cI))
gG=Fn37990(m,kK,9282012)
a=m.M
if gE<=cH{goto ea
}
if gG!=0{cH=cH+1
gF=cI
goto d9
}
ea:if gG==0{a2=cI
goto dl
}
goto G
goto G
}
func Fn37443(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var az,hn,g,dd,de,df,r,dg,dh,ho,hp,aT,hq,hr,di,j int32
var dj,W,dk,aU,v,dl,dm,hs,ht,dn,hu,hv,do,k,dp,X int32
var dq,aV,y,dr,hw,d,hx,hy,ds,hz,hA,dt,hB,l,du,Y int32
var dv,aW,f,aA,dw,hC,dx,aX,hD,hE,hF,aY,hG,hH,dy,hI int32
var hJ,ag,dz,dA,hK,hL,dB,hM,z,b,hN,hO,hP,aZ,A,a0 int32
var hQ,aB,w,a1,hR,hS,dC,dD,hT,hU,hV,hW,hX,a2,a3,c int32
var a4,hY,dE,a5,hZ,h0,dF,dG,dH,h1,a6,h2,dI,dJ,dK,h3 int32
var a7,h4,dL,dM,dN,h5,a8,h6,dO,dP,dQ,h7,a9,h8,dR,dS int32
var h9,ba,ia,dT,dU,ib,bb,ic,id,ie,ig,ih,ah,ii,ij,ik int32
var il,im,dV,dW,in,ai,io,ip,dX,iq,dY,dZ,ir,bc,is,it int32
var bd,iu,be,iv,bf,iw,ix,iy,iz,iA,aj,d0,iB,iC,d1,iD int32
var d2,iE,e,N,iF,d3,d4,bg,iG,bh,iH,iI,iJ,iK,iL,d5 int32
var bi,iM,iN,iO,iP,iQ,iR,iS,d6,d7,iT,aC,iU,d8,d9,iV int32
var bj,bk,iW,iX,iY,iZ,i0,ea,i1,i2,eb,bl,i3,i4,i5,i6 int32
var i7,ec,i8,i9,ed,ja,bm,jb,jc,jd,je,jf,bn,jg,bo,jh int32
var ee,ef,bp,ji,jj,bq,br,eg,jk,jl,jm,jn,jo,jp,jq,jr int32
var js,bs,jt,bt,ju,jv,bu,jw,jx,jy,jz,eh,ei,ej,jA,bv int32
var bw,bx,jB,jC,jD,jE,jF,jG,by,jH,bz,O,jI,ek,el,bA int32
var bB,em,en,eo,ep,s,eq,aD,er,jJ,jK,jL,P,jM,jN,jO int32
var jP,es,et,Z,bC,jQ,bD,bE,eu,ev,Q,ew,jR,aE,bF,bG int32
var jS,ex,jT,jU,jV,bH,ak,ey,jW,jX,ez,jY,jZ,bI,j0,i int32
var eA,j1,bJ,j2,bK,bL,j3,j4,eB,j5,bM,j6,eC,h,al,j7 int32
var j8,j9,ka,aF,eD,kb,kc,kd,eE,bN,ke,kf,eF,kg,kh,am int32
var eG,eH,ki,kj,eI,kk,bO,kl,km,kn,q,an,ko,kp,B,kq int32
var bP,bQ,kr,eJ,ks,eK,bR,kt,ku,kv,kw,kx,ky,bS,ao,eL int32
var kz,kA,eM,kB,eN,kC,kD,kE,kF,aG,kG,n,kH,kI,kJ,kK int32
var kL,kM,kN,kO,kP,kQ,kR,bT,eO,kS,eP,kT,kU,x,kV,kW int32
var kX,kY,kZ,k0,k1,k2,aH,aI,eQ,eR,eS,k3,k4,k5,k6,eT int32
var eU,bU,eV,k7,k8,bV,o,k9,la,lb,lc,ld,le,lf,lg,lh int32
var li,lj,bW,eW,lk,eX,ll,lm,ln,aJ,bX,bY,eY,t,bZ,eZ int32
var lo,R,lp,b0,lq,e0,lr,ls,e1,lt,lu,e2,e3,lv,e4,e5 int32
var p,lw,lx,ly,lz,lA,lB,lC,lD,lE,lF,lG,b1,e6,lH,e7 int32
var e8,lI,aK,lJ,e9,fa,ap,b2,lK,lL,lM,lN,fb,lO,fc,lP int32
var b3,fd,fe,b4,aa,b5,aq,ff,b6,fg,fh,aL,aM,fi,fj,lQ int32
var b7,fk,fl,b8,b9,fm,fn,ca,cb,fo,fp,cc,cd,fq,fr,ce int32
var cf,fs,ft,cg,ch,fu,fv,ci,cj,fw,fx,ck,cl,fy,fz,cm int32
var S,cn,co,lR,ar,cp,lS,as,lT,lU,lV,fA,lW,lX,lY,lZ int32
var at,l3,l4,l5,au,fB,cq,fC,fD,fE,fF,fG,T,cr,fH,fI int32
var fJ,fK,av,ab,l6,fL,cs,fM,aw,fN,l7,l8,fO,l9,fP,ct int32
var ma,mb,mc,cu,fQ,md,me,mf,mg,mh,mi,mj,mk,ml,mm,mn int32
var mo,fR,mp,mq,mr,ms,mt,mu,mv,ac,cv,cw,mw,mx,aN,C int32
var D int32
var fS,fT,fU,fV,aO,my,E,F,fW,aP,ax,G,mz,mA,fX,cx int64
var mB,u,fY,mC,mD,fZ,mE,mF,U,mG,mH,f0,aQ,mI,f1,f2 int64
var cy,mJ,cz,f3,mK,cA,f4,mL,cB,f5,mM,cC,f6,mN,cD,f7 int64
var mO,cE,f8,mP,f9,mQ,mR,ga,gb,cF,mS,cG,gc,mT,cH,gd int64
var mU,mV,H,cI,ge,mW,gf,gg,mX,gh,mY,cJ,cK,mZ,cL,gi int64
var m0,m1,cM,gj,cN,m2,cO,gk,m3,cP,gl,m4,cQ,gm,m5,m6 int64
var I,cR,gn,m7,m8,cS,cT,gp,m9,na,ad,cU,gq,nb,nc,ae int64
var nd,gr,gs,gt,gu,ne,nf,ng,gv,nh,gw,ni,cV,nj,nk,gx int64
var nl,gy,nm,gz,nn,cW,gA,no,np,nq,gB,nr,ns,nt,aR,cX int64
var gC,cY,cZ,nu,c0,gD,nv,nw,c1,c2,nx,c3,ny,nz,gE,c4 int64
var gF,gG,gH,gI,gJ,gK,J,c5,gL,c6,gM,gN,gO,gP,gQ,af int64
var gR,gS,gT,gU,gV,gW,gX,gY,nA,nB,nC,gZ,nD,nE,V,nF int64
var g0,c7,c8,K,c9,da,nG,nH,g1,db,nI,nJ,nK,nL,g2,g3 int64
var nM,nN,nO,nP,g4,nQ,g5,nR,g6,g7,ay,g8,g9,nS,ha,hb int64
var hc,nT,nU,nV,L,hd,aS,he,nW,nX,hf,hg,hh,hi,nY,nZ int64
var dc,n0,hj,n1,n2,n3,n4 int64
var hk,hl,hm float64
_=mw
az=0
hn=m.G0
g=hn+ -64
m.G0=g
if az<=l1{goto aZ
}
dd=az
a0:if dd==0{goto a1
}
fS= *_i64(a,uint32(l0)+24)
fT=16639
if fS&fT!=fT{goto a2
}
fU=65535
if fS&fU==fU{goto a3
}
r=l1|16
a4:dg=24
if r&dg==dg{goto a5
}
fV= -1
*_i64(a,uint32(g)+16)=fV
*_i32(a,uint32(g)+8)=0
aO=0
*_i64(a,uint32(g))=aO
*_i64(a,uint32(g)+48)=aO
*_i64(a,uint32(g)+40)=fV
*_i64(a,uint32(g)+24)=aO
*_i64(a,uint32(g)+32)=aO
ho=Fn37502(m,l0,g)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
if ho!=0{goto a6
}
if r&2!=0{goto a7
}
hs=Fn37488(m,l0)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
if hs<0{goto a8
}
if r&8!=0{goto a9
}
hw=m.G0
d=hw-640
m.G0=d
fW= -1
*_i64(a,uint32(d)+16)=fW
*_i32(a,uint32(d)+8)=0
aP=0
*_i64(a,uint32(d))=aP
*_i64(a,uint32(d)+48)=aP
*_i64(a,uint32(d)+40)=fW
*_i64(a,uint32(d)+24)=aP
*_i64(a,uint32(d)+32)=aP
hx=Fn37502(m,l0,d)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
if hx<0{goto ba
}
hB=int32(*_u8(a,uint32(d)))
if hB&4==0{goto bb
}
ax= *_i64(a,uint32(d)+24)
l=Fn38022(m,112)
a=m.M
if l==0{goto bc
}
Y=Fn38022(m,24)
a=m.M
if Y==0{goto bd
}
dv=0
*_i32(a,uint32(Y)+16)=dv
*_i64(a,uint32(Y)+8)=0
*_i32(a,uint32(Y))=dv
be: *_i32(a,uint32(l)+92)=Y
if Y==0{goto bf
}
G=0
*_i64(a,uint32(l))=G
Fn1855(m,l+8)
a=m.M
*_i64(a,uint32(l)+104)=G
aW=0
*_i32(a,uint32(l)+96)=aW
*_i64(a,uint32(l)+20)=G
*_i64(a,uint32(l)+28)=G
*_i64(a,uint32(l)+33)=G
*_i64(a,uint32(l)+48)=G
*_i64(a,uint32(l)+56)=G
*_i32(a,uint32(l)+64)=aW
*_i64(a,uint32(l)+72)=G
*_i64(a,uint32(l)+80)=G
*_i32(a,uint32(l)+88)=aW
f=l
B:if f==0{goto bg
}
*_i32(a,uint32(f)+100)=0
*_i64(a,uint32(f)+20)=0
*_i32(a,uint32(f)+4)=r
*_i32(a,uint32(f))=l0
if r&16!=0{goto bh
}
bi:if ax==0{goto bj
}
if 21<uint64(ax){goto bk
}
bl:aX=f+8
if aX!=0{goto bm
}
i:fR=f+8
if l2!=0{goto bn
}
bo:mp= *_i32(a,uint32(fR))
if mp!=19{goto f
}
mq=Fn37499(m,l0,0,0)
a=m.M
mr=m.ExcPending
if mr!=0{goto a
}
if mq<0{goto f
}
n4=Fn37497(m,l0,d- -64,4)
a=m.M
ms=m.ExcPending
if ms!=0{goto a
}
if n4!=4{goto f
}
mt= *_i32(a,uint32(d)+64)
if mt!=67324752{goto f
}
if l2!=0{goto bp
}
f:mu= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=mu+1
Fn37391(m,f)
a=m.M
mv=m.ExcPending
if mv!=0{goto a
}
ac=0
j:m.G0=d+640
cv=g
cw=ac
bq:if cw!=0{C=cw
D=cv
goto d
}
mw=Fn37456(m,l0)
a=m.M
mx=m.ExcPending
if mx!=0{goto a
}
aN=cv
o:C=0
D=aN
d:m.G0=D- -64
return C
aZ:dd=l0
goto a0
a1:de=0
if l2!=0{goto br
}
bs:C=de
D=g
goto d
br: *_i32(a,uint32(l2)+4)=de
*_i32(a,uint32(l2))=18
goto bs
a2:df=0
if l2!=0{goto bt
}
bu:C=df
D=g
goto d
bt: *_i32(a,uint32(l2)+4)=df
*_i32(a,uint32(l2))=28
goto bu
a3:r=l1
goto a4
a5:dh=0
if l2!=0{goto bv
}
bw:C=dh
D=g
goto d
bv: *_i32(a,uint32(l2)+4)=dh
*_i32(a,uint32(l2))=25
goto bw
a:return 0
a6:aT=l0+12
hq= *_i32(a,uint32(aT))
if hq==5{goto bx
}
by:if l2!=0{goto bz
}
bA:aN=g
goto o
bB:if r&1==0{goto bC
}
j=Fn38022(m,112)
a=m.M
if j==0{goto bD
}
W=Fn38022(m,24)
a=m.M
if W==0{goto bE
}
dk=0
*_i32(a,uint32(W)+16)=dk
*_i64(a,uint32(W)+8)=0
*_i32(a,uint32(W))=dk
bF: *_i32(a,uint32(j)+92)=W
if W==0{goto bG
}
E=0
*_i64(a,uint32(j))=E
Fn1855(m,j+8)
a=m.M
*_i64(a,uint32(j)+104)=E
aU=0
*_i32(a,uint32(j)+96)=aU
*_i64(a,uint32(j)+20)=E
*_i64(a,uint32(j)+28)=E
*_i64(a,uint32(j)+33)=E
*_i64(a,uint32(j)+48)=E
*_i64(a,uint32(j)+56)=E
*_i32(a,uint32(j)+64)=aU
*_i64(a,uint32(j)+72)=E
*_i64(a,uint32(j)+80)=E
*_i32(a,uint32(j)+88)=aU
v=j
C:if v==0{aN=g
goto o
}
dl=0
*_i32(a,uint32(v)+100)=dl
*_i64(a,uint32(v)+20)=0
*_i32(a,uint32(v)+4)=r
*_i32(a,uint32(v))=l0
if r&16==dl{C=v
D=g
goto d
}
*_i64(a,uint32(v)+20)=8589934594
C=v
D=g
goto d
bx:hr= *_i32(a,uint32(aT)+4)
if hr==44{goto bB
}
goto by
bz:my= *_i64(a,uint32(aT))
*_i64(a,uint32(l2))=my
goto bA
bC:di=0
if l2!=0{goto bH
}
bI:C=di
D=g
goto d
bH: *_i32(a,uint32(l2)+4)=di
*_i32(a,uint32(l2))=9
goto bI
bD:dj=0
Fn37398(m,l2,14,dj)
a=m.M
v=dj
goto C
bE:Fn37398(m,l2,14,0)
a=m.M
goto bF
bG:Fn38023(m,j)
a=m.M
v=0
goto C
a7:dm=0
if l2!=0{goto bJ
}
bK:C=dm
D=g
goto d
bJ: *_i32(a,uint32(l2)+4)=dm
*_i32(a,uint32(l2))=10
goto bK
a8:if l0==0{goto bL
}
dn=Fn37471(m,l0)
a=m.M
if l2==0{goto D
}
hu= *_i32(a,uint32(dn))
*_i32(a,uint32(l2))=hu
hv= *_i32(a,uint32(dn)+4)
do=hv
bM: *_i32(a,uint32(l2)+4)=do
D:aN=g
goto o
bL:if l2==0{goto D
}
*_i32(a,uint32(l2))=18
do=0
goto bM
a9:k=Fn38022(m,112)
a=m.M
if k==0{goto bN
}
X=Fn38022(m,24)
a=m.M
if X==0{goto bO
}
dq=0
*_i32(a,uint32(X)+16)=dq
*_i64(a,uint32(X)+8)=0
*_i32(a,uint32(X))=dq
bP: *_i32(a,uint32(k)+92)=X
if X==0{goto bQ
}
F=0
*_i64(a,uint32(k))=F
Fn1855(m,k+8)
a=m.M
*_i64(a,uint32(k)+104)=F
aV=0
*_i32(a,uint32(k)+96)=aV
*_i64(a,uint32(k)+20)=F
*_i64(a,uint32(k)+28)=F
*_i64(a,uint32(k)+33)=F
*_i64(a,uint32(k)+48)=F
*_i64(a,uint32(k)+56)=F
*_i32(a,uint32(k)+64)=aV
*_i64(a,uint32(k)+72)=F
*_i64(a,uint32(k)+80)=F
*_i32(a,uint32(k)+88)=aV
y=k
E:if y==0{goto F
}
dr=0
*_i32(a,uint32(y)+100)=dr
*_i64(a,uint32(y)+20)=0
*_i32(a,uint32(y)+4)=r
*_i32(a,uint32(y))=l0
if r&16==dr{goto F
}
*_i64(a,uint32(y)+20)=8589934594
F:cv=g
cw=y
goto bq
bN:dp=0
Fn37398(m,l2,14,dp)
a=m.M
y=dp
goto E
bO:Fn37398(m,l2,14,0)
a=m.M
goto bP
bQ:Fn38023(m,k)
a=m.M
y=0
goto E
ba:if l0==0{goto bR
}
ds=Fn37471(m,l0)
a=m.M
if l2==0{goto G
}
hz= *_i32(a,uint32(ds))
*_i32(a,uint32(l2))=hz
hA= *_i32(a,uint32(ds)+4)
dt=hA
bS: *_i32(a,uint32(l2)+4)=dt
G:ac=az
goto j
bR:if l2==0{goto G
}
*_i32(a,uint32(l2))=18
dt=0
goto bS
bb:if l2!=0{goto bT
}
bU:ac=az
goto j
bT: *_i32(a,uint32(l2)+4)=58
*_i32(a,uint32(l2))=4
goto bU
bc:du=0
Fn37398(m,l2,14,du)
a=m.M
f=du
goto B
bd:Fn37398(m,l2,14,0)
a=m.M
goto be
bf:Fn38023(m,l)
a=m.M
f=0
goto B
bg:ac=0
goto j
bh: *_i64(a,uint32(f)+20)=8589934594
goto bi
bk:fX=65578
if uint64(fX)<=uint64(ax){goto bV
}
cx=ax
bW:hD=Fn37499(m,l0,0-cx,2)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
if 0<=hD{goto H
}
hF= *_i32(a,uint32(f))
aY=hF+12
hG= *_i32(a,uint32(aY))
if hG==4{goto bX
}
bY:dy=f+8
if dy!=0{goto bZ
}
b0:goto i
bj:aA=l0
b1:mz= *_i64(a,uint32(aA)+24)
if mz&262144!=0{goto b2
}
dw= *_i32(a,uint32(aA))
if dw!=0{aA=dw
goto b1
}
dx=1
b3:if dx==0{goto bl
}
ac=f
goto j
b2:mA=Fn37455(m,aA,0,0,18)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
dx=base.B2i32(mA!=0)
goto b3
bm: *_i32(a,uint32(aX)+4)=0
*_i32(a,uint32(aX))=19
goto i
H:hI= *_i32(a,uint32(f))
u=Fn37504(m,hI)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
if u<0{goto b4
}
hM= *_i32(a,uint32(f))
z=f+8
b=Fn37363(m,hM,cx,0,z)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
if b==0{goto i
}
if 65578<=uint64(ax){goto b5
}
b6:aZ=d+576
if aZ!=0{goto b7
}
b8:A=0
h:a0= *_i32(a,uint32(b)+4)
if A==0{goto b9
}
hQ= *_i32(a,uint32(b)+4)
if A==hQ{goto b
}
aB=A-1
ca:if uint32(aB)<uint32(a0){goto b
}
w=aB
a1=aB
cb:hR=int32(*_u8(a,uint32(w)))
if hR==80{goto cc
}
cd:dC=1
dD=w-dC
if uint32(a0)<=uint32(dD){w=dD
a1=a1-dC
goto cb
}
b:if b!=0{goto ce
}
cf:if z!=0{goto cg
}
ch:goto i
bV:cx=fX
goto bW
bX:hH= *_i32(a,uint32(aY)+4)
if hH==22{goto H
}
goto bY
bZ:mB= *_i64(a,uint32(aY))
*_i64(a,uint32(dy))=mB
goto b0
b4:ag=f+8
dz= *_i32(a,uint32(f))
if dz==0{goto ci
}
dA=Fn37471(m,dz)
a=m.M
if ag==0{goto I
}
hK= *_i32(a,uint32(dA))
*_i32(a,uint32(ag))=hK
hL= *_i32(a,uint32(dA)+4)
dB=hL
cj: *_i32(a,uint32(ag)+4)=dB
I:goto i
ci:if ag==0{goto I
}
*_i32(a,uint32(ag))=18
dB=0
goto cj
b5:fY=20
mC= *_i64(a,uint32(b)+8)
if uint64(mC)<uint64(fY){goto ck
}
*_i64(a,uint32(b)+16)=fY
hP=1
*_u8(a,uint32(b))=uint8(hP)
cl:goto b6
ck:hO=0
*_u8(a,uint32(b))=uint8(hO)
goto cl
b7: *_i32(a,uint32(aZ)+4)=0
*_i32(a,uint32(aZ))=19
goto b8
p:nj= *_i64(a,uint32(c)+32)
nk= *_i64(a,uint32(c)+40)
if nj!=nk{goto J
}
jr= *_i32(a,uint32(c)+24)
if jr!=0{goto J
}
js= *_i32(a,uint32(c)+28)
if js==0{goto cm
}
J:bs=d+576
if bs!=0{goto cn
}
co:Fn37377(m,c)
a=m.M
jt=m.ExcPending
if jt!=0{goto a
}
goto b
cp: *_i64(a,uint32(c)+56)=ae
*_i64(a,uint32(c)+48)=ad
jq=1
*_u8(a,uint32(c)+76)=uint8(jq)
*_i64(a,uint32(c)+40)=I
*_i64(a,uint32(c)+32)=I
*_i32(a,uint32(c)+28)=ai
*_i32(a,uint32(c)+24)=aC
goto p
b9:mD= *_i64(a,uint32(b)+8)
aB=a0+base.I32_wrap_i64(mD)-4
goto ca
cq:hT= *_i32(a,uint32(b)+4)
fZ=base.I64_extend_i32_s(a1-hT)
mE= *_i64(a,uint32(b)+8)
if uint64(mE)<uint64(fZ){goto cr
}
*_i64(a,uint32(b)+16)=fZ
hV=1
*_u8(a,uint32(b))=uint8(hV)
cs:hW=int32(*_u8(a,uint32(b)))
if hW==1{goto ct
}
U=0
cu:hX=int32(*_u8(a,uint32(b)))
if hX==1{goto cv
}
f0=0
cw:if uint64(f0)<=21{goto cx
}
a3=d+576
c=Fn38022(m,80)
a=m.M
if c==0{goto cy
}
a4=0
*_u8(a,uint32(c)+76)=uint8(a4)
*_i32(a,uint32(c)+72)=a4
*_i32(a,uint32(c))=a4
aQ=0
*_i64(a,uint32(c)+8)=aQ
*_i64(a,uint32(c)+16)=aQ
*_i64(a,uint32(c)+48)=aQ
*_i64(a,uint32(c)+56)=aQ
cz:if c==0{A=w
goto h
}
hY=int32(*_u8(a,uint32(b)))
if hY==1{goto cA
}
f1=0
cB: *_i64(a,uint32(c)+64)=f1+u
dE=0
f2= *_i64(a,uint32(b)+16)
cy=f2+4
if uint64(cy)<uint64(f2){a5=dE
goto K
}
mJ= *_i64(a,uint32(b)+8)
if uint64(mJ)<uint64(cy){a5=dE
goto K
}
*_i64(a,uint32(b)+16)=cy
a5=1
K: *_u8(a,uint32(b))=uint8(a5)
hZ=0
*_u8(a,uint32(c)+76)=uint8(hZ)
h0=int32(*_u8(a,uint32(b)))
if h0!=1{goto L
}
cz= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(cz){goto L
}
f3=cz+2
mK= *_i64(a,uint32(b)+8)
if uint64(f3)<=uint64(mK){goto cC
}
L:dF=0
*_u8(a,uint32(b))=uint8(dF)
a6=dF
M: *_i32(a,uint32(c)+24)=a6&65535
h2=int32(*_u8(a,uint32(b)))
if h2!=1{goto N
}
cA= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(cA){goto N
}
f4=cA+2
mL= *_i64(a,uint32(b)+8)
if uint64(f4)<=uint64(mL){goto cD
}
N:dI=0
*_u8(a,uint32(b))=uint8(dI)
a7=dI
O: *_i32(a,uint32(c)+28)=a7&65535
h4=int32(*_u8(a,uint32(b)))
if h4!=1{goto P
}
cB= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(cB){goto P
}
f5=cB+2
mM= *_i64(a,uint32(b)+8)
if uint64(f5)<=uint64(mM){goto cE
}
P:dL=0
*_u8(a,uint32(b))=uint8(dL)
a8=dL
Q: *_i64(a,uint32(c)+32)=base.I64_extend_i32_u(a8&65535)
h6=int32(*_u8(a,uint32(b)))
if h6!=1{goto R
}
cC= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(cC){goto R
}
f6=cC+2
mN= *_i64(a,uint32(b)+8)
if uint64(f6)<=uint64(mN){goto cF
}
R:dO=0
*_u8(a,uint32(b))=uint8(dO)
a9=dO
S: *_i64(a,uint32(c)+40)=base.I64_extend_i32_u(a9&65535)
h8=int32(*_u8(a,uint32(b)))
if h8!=1{goto T
}
cD= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(cD){goto T
}
f7=cD+4
mO= *_i64(a,uint32(b)+8)
if uint64(f7)<=uint64(mO){goto cG
}
T:dR=0
*_u8(a,uint32(b))=uint8(dR)
ba=dR
U: *_i64(a,uint32(c)+48)=base.I64_extend_i32_u(ba)
ia=int32(*_u8(a,uint32(b)))
if ia!=1{goto V
}
cE= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(cE){goto V
}
f8=cE+4
mP= *_i64(a,uint32(b)+8)
if uint64(f8)<=uint64(mP){goto cH
}
V:dT=0
*_u8(a,uint32(b))=uint8(dT)
bb=dT
W: *_i64(a,uint32(c)+56)=base.I64_extend_i32_u(bb)
if uint64(U)<20{goto X
}
ic= *_i32(a,uint32(b)+4)
id= *_i32(a,uint32(ic+base.I32_wrap_i64(U)-20))
if id!=117853008{goto X
}
f9=U-20
mQ= *_i64(a,uint32(b)+8)
if uint64(mQ)<uint64(f9){goto cI
}
*_i64(a,uint32(b)+16)=f9
ig=1
*_u8(a,uint32(b))=uint8(ig)
cJ:ih= *_i32(a,uint32(f)+20)
ah= *_i32(a,uint32(f))
ii=int32(*_u8(a,uint32(b)))
if ii==1{goto cK
}
ga=0
cL:ij=int32(*_u8(a,uint32(b)))
if ij!=1{goto Y
}
gb= *_i64(a,uint32(b)+16)
cF=gb+4
if uint64(cF)<uint64(gb){goto Y
}
mS= *_i64(a,uint32(b)+8)
if uint64(cF)<=uint64(mS){goto cM
}
Y:ik=0
*_u8(a,uint32(b))=uint8(ik)
Z:im=int32(*_u8(a,uint32(b)))
if im!=1{goto aa
}
cG= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(cG){goto aa
}
gc=cG+4
mT= *_i64(a,uint32(b)+8)
if uint64(gc)<=uint64(mT){goto cN
}
aa:dV=0
*_u8(a,uint32(b))=uint8(dV)
ai=dV
ab:io=int32(*_u8(a,uint32(b)))
if io!=1{goto ac
}
cH= *_i64(a,uint32(b)+16)
if 18446744073709551607<uint64(cH){goto ac
}
gd=cH+8
mU= *_i64(a,uint32(b)+8)
if uint64(gd)<=uint64(mU){goto cO
}
ac:ip=0
*_u8(a,uint32(b))=uint8(ip)
H=0
ad:iq=int32(*_u8(a,uint32(b)))
if iq!=1{goto ae
}
cI= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(cI){goto ae
}
ge=cI+4
mW= *_i64(a,uint32(b)+8)
if uint64(ge)<=uint64(mW){goto cP
}
ae:dY=0
*_u8(a,uint32(b))=uint8(dY)
bc=dY
af:is=Fn37444(m,H,b,u,ah,9844201)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
if is!=0{goto cQ
}
Fn37377(m,c)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
A=w
goto h
cc:hS= *_i32(a,uint32(w))
if hS==101010256{goto cq
}
goto cd
cr:hU=0
*_u8(a,uint32(b))=uint8(hU)
goto cs
ct:mF= *_i64(a,uint32(b)+16)
U=mF
goto cu
cv:mG= *_i64(a,uint32(b)+8)
mH= *_i64(a,uint32(b)+16)
f0=mG-mH
goto cw
cx:a2=d+576
if a2!=0{goto cR
}
cS:A=w
goto h
cR: *_i32(a,uint32(a2)+4)=7
*_i32(a,uint32(a2))=21
goto cS
cy:if a3!=0{goto cT
}
cU:goto cz
cT: *_i32(a,uint32(a3)+4)=0
*_i32(a,uint32(a3))=14
goto cU
cA:mI= *_i64(a,uint32(b)+16)
f1=mI
goto cB
cC:dG=0
dH= *_i32(a,uint32(b)+4)
if dH==dG{a6=dG
goto M
}
*_i64(a,uint32(b)+16)=f3
h1=int32(*_u16(a,uint32(dH+base.I32_wrap_i64(cz))))
a6=h1
goto M
cD:dJ=0
dK= *_i32(a,uint32(b)+4)
if dK==dJ{a7=dJ
goto O
}
*_i64(a,uint32(b)+16)=f4
h3=int32(*_u16(a,uint32(dK+base.I32_wrap_i64(cA))))
a7=h3
goto O
cE:dM=0
dN= *_i32(a,uint32(b)+4)
if dN==dM{a8=dM
goto Q
}
*_i64(a,uint32(b)+16)=f5
h5=int32(*_u16(a,uint32(dN+base.I32_wrap_i64(cB))))
a8=h5
goto Q
cF:dP=0
dQ= *_i32(a,uint32(b)+4)
if dQ==dP{a9=dP
goto S
}
*_i64(a,uint32(b)+16)=f6
h7=int32(*_u16(a,uint32(dQ+base.I32_wrap_i64(cC))))
a9=h7
goto S
cG:dS= *_i32(a,uint32(b)+4)
if dS!=0{*_i64(a,uint32(b)+16)=f7
h9= *_i32(a,uint32(dS+base.I32_wrap_i64(cD)))
ba=h9
goto U
}
ba=0
goto U
cH:dU= *_i32(a,uint32(b)+4)
if dU!=0{*_i64(a,uint32(b)+16)=f8
ib= *_i32(a,uint32(dU+base.I32_wrap_i64(cE)))
bb=ib
goto W
}
bb=0
goto W
ag:goto cp
X:bq= *_i32(a,uint32(c)+28)
br= *_i32(a,uint32(c)+24)
eg=bq|br
if eg==0{goto q
}
if br==bq{goto q
}
if uint32(br)<uint32(bq){goto cV
}
ne= *_i64(a,uint32(c)+48)
nf= *_i64(a,uint32(c)+64)
if uint64(nf)<uint64(ne){goto q
}
Fn37377(m,c)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
A=w
goto h
cI:ie=0
*_u8(a,uint32(b))=uint8(ie)
goto cJ
cK:mR= *_i64(a,uint32(b)+16)
ga=mR
goto cL
cM:il= *_i32(a,uint32(b)+4)
if il==0{goto Z
}
*_i64(a,uint32(b)+16)=cF
goto Z
cN:dW= *_i32(a,uint32(b)+4)
if dW!=0{*_i64(a,uint32(b)+16)=gc
in= *_i32(a,uint32(dW+base.I32_wrap_i64(cG)))
ai=in
goto ab
}
ai=0
goto ab
cO:dX= *_i32(a,uint32(b)+4)
if dX!=0{*_i64(a,uint32(b)+16)=gd
mV= *_i64(a,uint32(dX+base.I32_wrap_i64(cH)))
H=mV
goto ad
}
H=0
goto ad
cP:dZ= *_i32(a,uint32(b)+4)
if dZ!=0{*_i64(a,uint32(b)+16)=ge
ir= *_i32(a,uint32(dZ+base.I32_wrap_i64(cI)))
bc=ir
goto af
}
bc=0
goto af
cQ:if bc!=1{goto cW
}
if H<0{goto cX
}
gf=H+56
gg=u+ga
if uint64(gg)<uint64(gf){goto cY
}
if uint64(H)<uint64(u){goto ah
}
mX= *_i64(a,uint32(b)+8)
if uint64(u+mX)<uint64(gf){goto ah
}
gh=H-u
mY= *_i64(a,uint32(b)+8)
if uint64(mY)<uint64(gh){goto cZ
}
*_i64(a,uint32(b)+16)=gh
iy=1
*_u8(a,uint32(b))=uint8(iy)
c0:e=b
N=0
c1:iF=int32(*_u8(a,uint32(e)))
if iF!=1{goto ai
}
cJ= *_i64(a,uint32(e)+16)
cK=cJ+4
if uint64(cK)<uint64(cJ){goto ai
}
mZ= *_i64(a,uint32(e)+8)
if uint64(cK)<=uint64(mZ){goto c2
}
ai:d3=0
*_u8(a,uint32(e))=uint8(d3)
bg=d3
aj:iG= *_i32(a,uint32(bg))
if iG!=101075792{goto c3
}
iK=int32(*_u8(a,uint32(e)))
if iK!=1{goto ak
}
cL= *_i64(a,uint32(e)+16)
if 18446744073709551607<uint64(cL){goto ak
}
gi=cL+8
m0= *_i64(a,uint32(e)+8)
if uint64(gi)<=uint64(m0){goto c4
}
ak:iL=0
*_u8(a,uint32(e))=uint8(iL)
cM=0
al:if ih&4==0{goto am
}
if H+cM+12==gg{goto am
}
bi=d+576
if bi!=0{goto c5
}
c6:if N==0{goto g
}
if e!=0{goto c7
}
c8:Fn37377(m,c)
a=m.M
iO=m.ExcPending
if iO!=0{goto a
}
goto b
cW:bd=d+576
if bd!=0{goto c9
}
da:Fn37377(m,c)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
goto b
c9: *_i32(a,uint32(bd)+4)=0
*_i32(a,uint32(bd))=1
goto da
cX:be=d+576
if be!=0{goto db
}
dc:Fn37377(m,c)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
goto b
db: *_i32(a,uint32(be)+4)=22
*_i32(a,uint32(be))=4
goto dc
cY:bf=d+576
if bf!=0{goto dd
}
de:Fn37377(m,c)
a=m.M
iw=m.ExcPending
if iw!=0{goto a
}
goto b
dd: *_i32(a,uint32(bf)+4)=8
*_i32(a,uint32(bf))=21
goto de
g:Fn37377(m,c)
a=m.M
ji=m.ExcPending
if ji!=0{goto a
}
goto b
ah:iz=Fn37499(m,ah,H,0)
a=m.M
iA=m.ExcPending
if iA!=0{goto a
}
if iz<0{goto df
}
d2=Fn37363(m,ah,56,d- -64,d+576)
a=m.M
iE=m.ExcPending
if iE!=0{goto a
}
if d2==0{goto g
}
e=d2
N=1
goto c1
cZ:ix=0
*_u8(a,uint32(b))=uint8(ix)
goto c0
df:aj=d+576
if ah==0{goto dg
}
d0=Fn37471(m,ah)
a=m.M
if aj==0{goto an
}
iB= *_i32(a,uint32(d0))
*_i32(a,uint32(aj))=iB
iC= *_i32(a,uint32(d0)+4)
d1=iC
dh: *_i32(a,uint32(aj)+4)=d1
an:Fn37377(m,c)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
goto b
dg:if aj==0{goto an
}
*_i32(a,uint32(aj))=18
d1=0
goto dh
c2:d4= *_i32(a,uint32(e)+4)
if d4!=0{*_i64(a,uint32(e)+16)=cK
bg=d4+base.I32_wrap_i64(cJ)
goto aj
}
bg=0
goto aj
c3:bh=d+576
if bh!=0{goto di
}
dj:if N==0{goto g
}
if e!=0{goto dk
}
dl:Fn37377(m,c)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto a
}
goto b
di: *_i32(a,uint32(bh)+4)=9
*_i32(a,uint32(bh))=21
goto dj
dk:iH=int32(*_u8(a,uint32(e)+1))
if iH==1{goto dm
}
dn:Fn38023(m,e)
a=m.M
goto dl
dm:iI= *_i32(a,uint32(e)+4)
Fn38023(m,iI)
a=m.M
goto dn
c4:d5= *_i32(a,uint32(e)+4)
if d5!=0{*_i64(a,uint32(e)+16)=gi
m1= *_i64(a,uint32(d5+base.I32_wrap_i64(cL)))
cM=m1
goto al
}
cM=0
goto al
am:iP=int32(*_u8(a,uint32(e)))
if iP!=1{goto ao
}
gj= *_i64(a,uint32(e)+16)
cN=gj+4
if uint64(cN)<uint64(gj){goto ao
}
m2= *_i64(a,uint32(e)+8)
if uint64(cN)<=uint64(m2){goto do
}
ao:iQ=0
*_u8(a,uint32(e))=uint8(iQ)
ap:iS=int32(*_u8(a,uint32(e)))
if iS!=1{goto aq
}
cO= *_i64(a,uint32(e)+16)
if 18446744073709551611<uint64(cO){goto aq
}
gk=cO+4
m3= *_i64(a,uint32(e)+8)
if uint64(gk)<=uint64(m3){goto dp
}
aq:d6=0
*_u8(a,uint32(e))=uint8(d6)
aC=d6
ar:iU=int32(*_u8(a,uint32(e)))
if iU!=1{goto as
}
cP= *_i64(a,uint32(e)+16)
if 18446744073709551611<uint64(cP){goto as
}
gl=cP+4
m4= *_i64(a,uint32(e)+8)
if uint64(gl)<=uint64(m4){goto dq
}
as:d8=0
*_u8(a,uint32(e))=uint8(d8)
bj=d8
at:if bj!=ai{goto dr
}
iZ=int32(*_u8(a,uint32(e)))
if iZ!=1{goto au
}
cQ= *_i64(a,uint32(e)+16)
if 18446744073709551607<uint64(cQ){goto au
}
gm=cQ+8
m5= *_i64(a,uint32(e)+8)
if uint64(gm)<=uint64(m5){goto ds
}
au:i0=0
*_u8(a,uint32(e))=uint8(i0)
I=0
av:i1=int32(*_u8(a,uint32(e)))
if i1!=1{goto aw
}
cR= *_i64(a,uint32(e)+16)
if 18446744073709551607<uint64(cR){goto aw
}
gn=cR+8
m7= *_i64(a,uint32(e)+8)
if uint64(gn)<=uint64(m7){goto dt
}
aw:i2=0
*_u8(a,uint32(e))=uint8(i2)
cS=0
ax:if I!=cS{goto du
}
i6=int32(*_u8(a,uint32(e)))
if i6!=1{goto ay
}
cT= *_i64(a,uint32(e)+16)
if 18446744073709551607<uint64(cT){goto ay
}
gp=cT+8
m9= *_i64(a,uint32(e)+8)
if uint64(gp)<=uint64(m9){goto dv
}
ay:i7=0
*_u8(a,uint32(e))=uint8(i7)
ad=0
az:i8=int32(*_u8(a,uint32(e)))
if i8!=1{goto aA
}
cU= *_i64(a,uint32(e)+16)
if 18446744073709551607<uint64(cU){goto aA
}
gq=cU+8
nb= *_i64(a,uint32(e)+8)
if uint64(gq)<=uint64(nb){goto dw
}
aA:i9=0
*_u8(a,uint32(e))=uint8(i9)
ae=0
aB:ja=int32(*_u8(a,uint32(e)))
if ja==0{goto dx
}
if N!=0{goto dy
}
dz:if base.B2i32(uint64(ad)<=uint64(ae^-1))&base.B2i32(0<=ae)==0{goto dA
}
nd=base.I64_div_u_s(ad,int64(46))
if uint64(nd)<uint64(I){goto dB
}
gr= *_i64(a,uint32(c)+48)
if base.B2i32(gr!=4294967295)&base.B2i32(gr!=ad)!=0{goto k
}
gs= *_i64(a,uint32(c)+56)
if base.B2i32(gs!=4294967295)&base.B2i32(ae!=gs)!=0{goto k
}
gt= *_i64(a,uint32(c)+40)
if base.B2i32(gt!=65535)&base.B2i32(I!=gt)!=0{goto k
}
gu= *_i64(a,uint32(c)+32)
if base.B2i32(gu!=65535)&base.B2i32(I!=gu)!=0{goto k
}
ee= *_i32(a,uint32(c)+24)
if base.B2i32(ee!=65535)&base.B2i32(ee!=aC)!=0{goto k
}
ef= *_i32(a,uint32(c)+28)
if ef==65535{goto ag
}
if ef==ai{goto ag
}
k:bp=d+576
if bp!=0{goto dC
}
dD:goto g
c5: *_i32(a,uint32(bi)+4)=8
*_i32(a,uint32(bi))=21
goto c6
c7:iM=int32(*_u8(a,uint32(e)+1))
if iM==1{goto dE
}
dF:Fn38023(m,e)
a=m.M
goto c8
dE:iN= *_i32(a,uint32(e)+4)
Fn38023(m,iN)
a=m.M
goto dF
do:iR= *_i32(a,uint32(e)+4)
if iR==0{goto ap
}
*_i64(a,uint32(e)+16)=cN
goto ap
dp:d7= *_i32(a,uint32(e)+4)
if d7!=0{*_i64(a,uint32(e)+16)=gk
iT= *_i32(a,uint32(d7+base.I32_wrap_i64(cO)))
aC=iT
goto ar
}
aC=0
goto ar
dq:d9= *_i32(a,uint32(e)+4)
if d9!=0{*_i64(a,uint32(e)+16)=gl
iV= *_i32(a,uint32(d9+base.I32_wrap_i64(cP)))
bj=iV
goto at
}
bj=0
goto at
dr:bk=d+576
if bk!=0{goto dG
}
dH:if N==0{goto g
}
if e!=0{goto dI
}
dJ:Fn37377(m,c)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
goto b
dG: *_i32(a,uint32(bk)+4)=22
*_i32(a,uint32(bk))=21
goto dH
dI:iW=int32(*_u8(a,uint32(e)+1))
if iW==1{goto dK
}
dL:Fn38023(m,e)
a=m.M
goto dJ
dK:iX= *_i32(a,uint32(e)+4)
Fn38023(m,iX)
a=m.M
goto dL
ds:ea= *_i32(a,uint32(e)+4)
if ea!=0{*_i64(a,uint32(e)+16)=gm
m6= *_i64(a,uint32(ea+base.I32_wrap_i64(cQ)))
I=m6
goto av
}
I=0
goto av
dt:eb= *_i32(a,uint32(e)+4)
if eb!=0{*_i64(a,uint32(e)+16)=gn
m8= *_i64(a,uint32(eb+base.I32_wrap_i64(cR)))
cS=m8
goto ax
}
cS=0
goto ax
du:bl=d+576
if bl!=0{goto dM
}
dN:if N==0{goto g
}
if e!=0{goto dO
}
dP:Fn37377(m,c)
a=m.M
i5=m.ExcPending
if i5!=0{goto a
}
goto b
dM: *_i32(a,uint32(bl)+4)=0
*_i32(a,uint32(bl))=1
goto dN
dO:i3=int32(*_u8(a,uint32(e)+1))
if i3==1{goto dQ
}
dR:Fn38023(m,e)
a=m.M
goto dP
dQ:i4= *_i32(a,uint32(e)+4)
Fn38023(m,i4)
a=m.M
goto dR
dv:ec= *_i32(a,uint32(e)+4)
if ec!=0{*_i64(a,uint32(e)+16)=gp
na= *_i64(a,uint32(ec+base.I32_wrap_i64(cT)))
ad=na
goto az
}
ad=0
goto az
dw:ed= *_i32(a,uint32(e)+4)
if ed!=0{*_i64(a,uint32(e)+16)=gq
nc= *_i64(a,uint32(ed+base.I32_wrap_i64(cU)))
ae=nc
goto aB
}
ae=0
goto aB
dx:bm=d+576
if bm!=0{goto dS
}
dT:if N==0{goto g
}
if e!=0{goto dU
}
dV:Fn37377(m,c)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
goto b
dS: *_i32(a,uint32(bm)+4)=0
*_i32(a,uint32(bm))=20
goto dT
dU:jb=int32(*_u8(a,uint32(e)+1))
if jb==1{goto dW
}
dX:Fn38023(m,e)
a=m.M
goto dV
dW:jc= *_i32(a,uint32(e)+4)
Fn38023(m,jc)
a=m.M
goto dX
dy:if e!=0{goto dY
}
dZ:goto dz
dY:je=int32(*_u8(a,uint32(e)+1))
if je==1{goto d0
}
d1:Fn38023(m,e)
a=m.M
goto dZ
d0:jf= *_i32(a,uint32(e)+4)
Fn38023(m,jf)
a=m.M
goto d1
dA:bn=d+576
if bn!=0{goto d2
}
d3:Fn37377(m,c)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
goto b
d2: *_i32(a,uint32(bn)+4)=22
*_i32(a,uint32(bn))=4
goto d3
dB:bo=d+576
if bo!=0{goto d4
}
d5:Fn37377(m,c)
a=m.M
jh=m.ExcPending
if jh!=0{goto a
}
goto b
d4: *_i32(a,uint32(bo)+4)=11
*_i32(a,uint32(bo))=21
goto d5
dC: *_i32(a,uint32(bp)+4)=10
*_i32(a,uint32(bp))=21
goto dD
q:if eg!=0{goto d6
}
gv= *_i64(a,uint32(c)+56)
nh= *_i64(a,uint32(c)+64)
if gv|nh!=0{cV=gv
goto aC
}
gw=0
ni= *_i64(a,uint32(c)+40)
if ni==gw{goto p
}
cV=gw
aC:jm= *_i32(a,uint32(f))
jn=Fn37444(m,cV,b,u,jm,9844231)
a=m.M
jo=m.ExcPending
if jo!=0{goto a
}
if jn!=0{goto p
}
Fn37377(m,c)
a=m.M
jp=m.ExcPending
if jp!=0{goto a
}
A=w
goto h
cV:Fn37377(m,c)
a=m.M
jk=m.ExcPending
if jk!=0{goto a
}
A=w
goto h
d6:ng= *_i64(a,uint32(c)+56)
cV=ng
goto aC
cm:gx= *_i64(a,uint32(c)+48)
nl= *_i64(a,uint32(c)+56)
gy=gx+nl
if uint64(gy)<uint64(gx){goto d7
}
jv= *_i32(a,uint32(f)+20)
if jv&4==0{goto aD
}
nm= *_i64(a,uint32(c)+64)
if gy==nm{goto aD
}
bu=d+576
if bu!=0{goto d8
}
d9:Fn37377(m,c)
a=m.M
jw=m.ExcPending
if jw!=0{goto a
}
goto b
cn: *_i32(a,uint32(bs)+4)=0
*_i32(a,uint32(bs))=1
goto co
d7:bt=d+576
if bt!=0{goto ea
}
eb:Fn37377(m,c)
a=m.M
ju=m.ExcPending
if ju!=0{goto a
}
goto b
ea: *_i32(a,uint32(bt)+4)=22
*_i32(a,uint32(bt))=4
goto eb
aD:gz=U+20
nn= *_i64(a,uint32(b)+8)
if uint64(nn)<uint64(gz){goto ec
}
*_i64(a,uint32(b)+16)=gz
jy=1
*_u8(a,uint32(b))=uint8(jy)
ed:jz=int32(*_u8(a,uint32(b)))
if jz!=1{goto aE
}
cW= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(cW){goto aE
}
gA=cW+2
no= *_i64(a,uint32(b)+8)
if uint64(gA)<=uint64(no){goto ee
}
aE:eh=0
*_u8(a,uint32(b))=uint8(eh)
bv=eh
aF:bw=bv&65535
np= *_i64(a,uint32(c)+48)
nq= *_i64(a,uint32(c)+56)
if uint64(U+u)<uint64(np+nq){goto ef
}
if bw==0{goto eg
}
eh:gB=U+22
nr= *_i64(a,uint32(b)+8)
if uint64(nr)<uint64(gB){goto ei
}
*_i64(a,uint32(b)+16)=gB
jE=1
*_u8(a,uint32(b))=uint8(jE)
ej:jF=int32(*_u8(a,uint32(b)))
if jF==1{goto ek
}
aR=0
el:cX=base.I64_extend_i32_u(bw)
if aR!=cX{goto em
}
bz=bw
en:O=bz&65535
if O==0{goto r
}
jI=int32(*_u8(a,uint32(b)))
if jI!=1{goto aG
}
cY= *_i64(a,uint32(b)+16)
cZ=cY+base.I64_extend_i32_u(bz)&65535
if uint64(cZ)<uint64(cY){goto aG
}
nu= *_i64(a,uint32(b)+8)
if uint64(cZ)<=uint64(nu){goto eo
}
aG:ek=0
*_u8(a,uint32(b))=uint8(ek)
bA=ek
aH:bB=d+576
if O!=0{goto ep
}
eq:P=0
l: *_i32(a,uint32(c)+72)=P
if P!=0{goto r
}
Fn37377(m,c)
a=m.M
jM=m.ExcPending
if jM!=0{goto a
}
goto b
d8: *_i32(a,uint32(bu)+4)=3
*_i32(a,uint32(bu))=21
goto d9
ec:jx=0
*_u8(a,uint32(b))=uint8(jx)
goto ed
ee:ei=0
ej= *_i32(a,uint32(b)+4)
if ej==ei{bv=ei
goto aF
}
*_i64(a,uint32(b)+16)=gA
jA=int32(*_u16(a,uint32(ej+base.I32_wrap_i64(cW))))
bv=jA
goto aF
ef:bx=d+576
if bx!=0{goto er
}
es:Fn37377(m,c)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
goto b
er: *_i32(a,uint32(bx)+4)=1
*_i32(a,uint32(bx))=21
goto es
r:c0= *_i64(a,uint32(c)+56)
if uint64(u)<=uint64(c0){goto et
}
ex=0
jT= *_i32(a,uint32(f))
jU=Fn37499(m,jT,c0,ex)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
bH= *_i32(a,uint32(f))
if jU<0{goto eu
}
ny=Fn37504(m,bH)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto a
}
nz= *_i64(a,uint32(c)+56)
if ny==nz{i=ex
goto aI
}
bI=d+576
if bI!=0{goto ev
}
ew:Fn37377(m,c)
a=m.M
j0=m.ExcPending
if j0!=0{goto a
}
goto b
eg:jC=int32(*_u8(a,uint32(f)+4))
if jC&4==0{goto r
}
goto eh
ei:jD=0
*_u8(a,uint32(b))=uint8(jD)
goto ej
ek:ns= *_i64(a,uint32(b)+8)
nt= *_i64(a,uint32(b)+16)
aR=ns-nt
goto el
em:jG=int32(*_u8(a,uint32(f)+4))
if jG&4!=0{goto ex
}
if uint64(aR)<uint64(cX){goto ey
}
gC=cX
ez:bz=base.I32_wrap_i64(gC)
goto en
ex:by=d+576
if by!=0{goto eA
}
eB:Fn37377(m,c)
a=m.M
jH=m.ExcPending
if jH!=0{goto a
}
goto b
eA: *_i32(a,uint32(by)+4)=2
*_i32(a,uint32(by))=21
goto eB
ey:gC=aR
goto ez
eo:el= *_i32(a,uint32(b)+4)
if el!=0{*_i64(a,uint32(b)+16)=cZ
bA=el+base.I32_wrap_i64(cY)
goto aH
}
bA=0
goto aH
ep:switch int32(-1){case 0:goto eC
case 1:goto eD
case 2:goto eE
default:eo=1
ep=0
}
eF:s=Fn38022(m,20)
a=m.M
if s==0{goto eG
}
aD=Fn38022(m,O+1)
a=m.M
*_i32(a,uint32(s))=aD
if aD==0{goto eH
}
if O!=0{goto eI
}
eJ:er=0
*_i32(a,uint32(s)+16)=er
*_i64(a,uint32(s)+8)=0
*_u16(a,uint32(s)+4)=uint16(O)
*_u8(a,uint32(O+aD))=uint8(er)
if eo!=0{goto eK
}
jJ=Fn37525(m,s,ep)
a=m.M
if jJ!=5{goto eL
}
jK= *_i32(a,uint32(s))
Fn38023(m,jK)
a=m.M
jL= *_i32(a,uint32(s)+12)
Fn38023(m,jL)
a=m.M
Fn38023(m,s)
a=m.M
Fn37398(m,bB,18,0)
a=m.M
goto eq
aJ:eo=0
ep=en
goto eF
eC:en=2
goto aJ
eE:em=0
Fn37398(m,bB,18,em)
a=m.M
P=em
goto l
eD:en=4
goto aJ
eG:eq=0
Fn37398(m,bB,14,eq)
a=m.M
P=eq
goto l
eH:Fn38023(m,s)
a=m.M
P=0
goto l
eI:base.MemoryCopy(m,aD,bA,O)
goto eJ
eK:P=s
goto l
eL:P=s
goto l
aI:gE= *_i64(a,uint32(c)+40)
if gE==0{bK=1
goto aK
}
eA=0
j1=Fn37447(m,c,c+16,16,gE,d+576)
a=m.M
if j1==eA{bK=eA
goto aK
}
c4= *_i64(a,uint32(c)+8)
gF= *_i64(a,uint32(c)+16)
if uint64(c4)<uint64(gF){goto eM
}
gJ=gF
eN: *_i64(a,uint32(c)+8)=gJ
bK=1
aK:if bK==0{goto m
}
gK= *_i64(a,uint32(c)+48)
if gK==0{goto eO
}
bL=0
J=0
c5=gK
eP:gL= *_i64(a,uint32(c)+8)
j3=base.B2i32(J!=gL)
if j3==0{goto eQ
}
eR:h=Fn38022(m,104)
a=m.M
if h!=0{goto eS
}
eT:j7= *_i32(a,uint32(c))
*_i32(a,uint32(j7+bL))=h
if h!=0{goto eU
}
eV:aF=d+576
eD=21
kb= *_i32(a,uint32(aF))
if kb==eD{goto eW
}
if J!=gL{goto m
}
kd= *_i32(a,uint32(d+576))
if kd!=19{goto m
}
gU=8388607
if uint64(gU)<=uint64(J){goto eX
}
gV=J
eY:eE=base.I32_wrap_i64(gV)<<8|4
eZ:if aF!=0{goto e0
}
m:Fn37377(m,c)
a=m.M
mk=m.ExcPending
if mk!=0{goto a
}
if i!=0{goto e1
}
e2:goto b
et:gD=c0-u
nv= *_i64(a,uint32(b)+8)
if uint64(nv)<uint64(gD){goto e3
}
*_i64(a,uint32(b)+16)=gD
jO=1
*_u8(a,uint32(b))=uint8(jO)
e4:nw= *_i64(a,uint32(c)+48)
jP=int32(*_u8(a,uint32(b)))
if jP!=1{goto aL
}
c1= *_i64(a,uint32(b)+16)
c2=c1+nw
if uint64(c2)<uint64(c1){goto aL
}
nx= *_i64(a,uint32(b)+8)
if uint64(c2)<=uint64(nx){goto e5
}
aL:es=0
*_u8(a,uint32(b))=uint8(es)
Z=es
aM:if Z==0{goto e6
}
c3= *_i64(a,uint32(c)+48)
bD=0
if 4294967295<uint64(c3){aE=bD
goto s
}
if Z==0{goto e7
}
ev=Fn38022(m,24)
a=m.M
if ev==0{aE=bD
goto s
}
Q=ev
ew=Z
e8: *_i64(a,uint32(Q)+16)=0
*_i64(a,uint32(Q)+8)=c3
*_i32(a,uint32(Q)+4)=ew
jR=1
*_u8(a,uint32(Q))=uint8(jR)
*_u8(a,uint32(Q)+1)=uint8(base.B2i32(Z==0))
aE=Q
s:bF=aE
e9:if bF!=0{i=bF
goto aI
}
bG=d+576
if bG!=0{goto fa
}
fb:Fn37377(m,c)
a=m.M
jS=m.ExcPending
if jS!=0{goto a
}
goto b
e3:jN=0
*_u8(a,uint32(b))=uint8(jN)
goto e4
e5:et= *_i32(a,uint32(b)+4)
if et!=0{*_i64(a,uint32(b)+16)=c2
Z=et+base.I32_wrap_i64(c1)
goto aM
}
Z=0
goto aM
e6:bC=d+576
if bC!=0{goto fc
}
fd:Fn37377(m,c)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
goto b
fc: *_i32(a,uint32(bC)+4)=3
*_i32(a,uint32(bC))=21
goto fd
e7:bE=Fn38022(m,base.I32_wrap_i64(c3))
a=m.M
if bE==0{aE=bD
goto s
}
eu=Fn38022(m,24)
a=m.M
if eu!=0{Q=eu
ew=bE
goto e8
}
Fn38023(m,bE)
a=m.M
bF=0
goto e9
fa: *_i32(a,uint32(bG)+4)=0
*_i32(a,uint32(bG))=14
goto fb
eu:ak=d+576
if bH==0{goto fe
}
ey=Fn37471(m,bH)
a=m.M
if ak==0{goto aN
}
jW= *_i32(a,uint32(ey))
*_i32(a,uint32(ak))=jW
jX= *_i32(a,uint32(ey)+4)
ez=jX
ff: *_i32(a,uint32(ak)+4)=ez
aN:Fn37377(m,c)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
goto b
fe:if ak==0{goto aN
}
*_i32(a,uint32(ak))=18
ez=0
goto ff
ev: *_i32(a,uint32(bI)+4)=0
*_i32(a,uint32(bI))=19
goto ew
eM:gG=c4
bJ=base.I32_wrap_i64(c4)<<4
fg:j2= *_i32(a,uint32(c))
Fn37393(m,j2+bJ)
a=m.M
gH=gG+1
gI= *_i64(a,uint32(c)+16)
if uint64(gH)<uint64(gI){gG=gH
bJ=bJ+16
goto fg
}
gJ=gI
goto eN
aO:if i!=0{goto fh
}
fi:Fn37377(m,c)
a=m.M
mj=m.ExcPending
if mj!=0{goto a
}
goto b
fj:ke=int32(*_u8(a,uint32(f)+4))
if ke&4==0{goto t
}
if i!=0{goto fk
}
kg= *_i32(a,uint32(f))
gZ=Fn37504(m,kg)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
if gZ<0{goto fl
}
nD= *_i64(a,uint32(c)+48)
nE= *_i64(a,uint32(c)+56)
if gZ==nD+nE{goto t
}
fm:bO=d+576
if bO!=0{goto fn
}
fo:goto aO
u:bN=d+576
if bN!=0{goto fp
}
fq:goto aO
aP:nA= *_i64(a,uint32(c)+8)
if gY==nA{goto fj
}
goto u
eO:gY=0
goto aP
fr:gY=gW
goto aP
eQ:if uint64(c5)<46{goto u
}
j4=int32(*_u8(a,uint32(c)+76))
if j4&1!=0{goto u
}
eB=0
j5=Fn37447(m,c,c+16,16,65536,d+576)
a=m.M
if j5==eB{eC=eB
goto fs
}
c6= *_i64(a,uint32(c)+8)
gM= *_i64(a,uint32(c)+16)
if uint64(c6)<uint64(gM){goto ft
}
gQ=gM
fu: *_i64(a,uint32(c)+8)=gQ
eC=1
fs:if eC==0{goto m
}
goto eR
ft:gN=c6
bM=base.I32_wrap_i64(c6)<<4
fv:j6= *_i32(a,uint32(c))
Fn37393(m,j6+bM)
a=m.M
gO=gN+1
gP= *_i64(a,uint32(c)+16)
if uint64(gO)<uint64(gP){gN=gO
bM=bM+16
goto fv
}
gQ=gP
goto fu
eS:af=0
*_i64(a,uint32(h)+32)=af
*_i64(a,uint32(h)+20)=af
*_i32(a,uint32(h)+16)= -1
al=0
*_u16(a,uint32(h)+12)=uint16(al)
*_i32(a,uint32(h)+8)=656191
*_i64(a,uint32(h))=281474976710656
*_i64(a,uint32(h)+40)=af
*_i64(a,uint32(h)+48)=af
*_i64(a,uint32(h)+56)=af
*_u16(a,uint32(h)+64)=uint16(al)
*_i32(a,uint32(h)+88)=al
*_u16(a,uint32(h)+84)=uint16(al)
*_i32(a,uint32(h)+80)=al
*_i64(a,uint32(h)+72)=af
*_i32(a,uint32(h)+68)= -2118778880
goto eT
fw:gW=J+1
gX=c5-gR
if gX!=0{bL=bL+16
J=gW
c5=gX
goto eP
}
goto fr
eU:j8= *_i32(a,uint32(f))
j9= *_i32(a,uint32(f)+4)
gR=Fn37385(m,h,j8,i,0,0,int32(uint32(j9&4)>>2),d+576)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
if 0<=gR{goto fw
}
goto eV
eW:kc= *_i32(a,uint32(d+576)+4)
gS=8388607
if uint64(gS)<=uint64(J){goto fx
}
gT=J
fy:eE=kc&255|base.I32_wrap_i64(gT)<<8
goto eZ
fx:gT=gS
goto fy
eX:gV=gU
goto eY
e0: *_i32(a,uint32(aF)+4)=eE
*_i32(a,uint32(aF))=eD
goto m
fp: *_i32(a,uint32(bN)+4)=5
*_i32(a,uint32(bN))=21
goto fq
t:if i!=0{goto fz
}
fA:kn=int32(*_u8(a,uint32(f)+4))
if kn&4==0{goto v
}
q=d- -64
V=0
*_i64(a,uint32(q)+32)=V
*_i64(a,uint32(q)+20)=V
*_i32(a,uint32(q)+16)= -1
an=0
*_u16(a,uint32(q)+12)=uint16(an)
*_i32(a,uint32(q)+8)=656191
*_i64(a,uint32(q))=281474976710656
*_i64(a,uint32(q)+40)=V
*_i64(a,uint32(q)+48)=V
*_i64(a,uint32(q)+56)=V
*_u16(a,uint32(q)+64)=uint16(an)
*_i32(a,uint32(q)+88)=an
*_u16(a,uint32(q)+84)=uint16(an)
*_i32(a,uint32(q)+80)=an
*_i64(a,uint32(q)+72)=V
*_i32(a,uint32(q)+68)= -2118778880
nF= *_i64(a,uint32(c)+8)
if nF==V{goto v
}
ko= *_i32(a,uint32(c))
kp= *_i32(a,uint32(ko))
g0= *_i64(a,uint32(kp)+72)
B=0
c7=g0
c8=g0
K=0
fB:kq= *_i32(a,uint32(c))
bP= *_i32(a,uint32(kq+B))
c9= *_i64(a,uint32(bP)+72)
if uint64(c9)<uint64(c7){goto fC
}
da=c7
fD:nG= *_i64(a,uint32(c)+56)
if uint64(nG)<uint64(da){goto fE
}
nH= *_i64(a,uint32(bP)+32)
eJ= *_i32(a,uint32(bP)+48)
if eJ!=0{goto fF
}
eK=0
fG:g1=c9+nH+base.I64_extend_i32_u(eK&65535)+30
if uint64(c8)<uint64(g1){goto fH
}
db=c8
fI:nI= *_i64(a,uint32(c)+56)
if uint64(nI)<uint64(db){goto fJ
}
ku= *_i32(a,uint32(f))
kv= *_i32(a,uint32(c))
kw= *_i32(a,uint32(kv+B))
nJ= *_i64(a,uint32(kw)+72)
kx=Fn37499(m,ku,nJ,0)
a=m.M
ky=m.ExcPending
if ky!=0{goto a
}
bS= *_i32(a,uint32(f))
if kx<0{goto fK
}
eN=1
kC= *_i32(a,uint32(c))
kD= *_i32(a,uint32(kC+B))
nK= *_i64(a,uint32(kD)+32)
nL=Fn37385(m,d- -64,bS,0,eN,nK,eN,d+576)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
if nL== -1{goto fL
}
kU= *_i32(a,uint32(c))
x= *_i32(a,uint32(kU+B))
kV=int32(*_u16(a,uint32(x)+10))
kW=int32(*_u16(a,uint32(d)+74))
if uint32(kV)<uint32(kW){goto e
}
kX= *_i32(a,uint32(x)+16)
kY= *_i32(a,uint32(d)+80)
if kX!=kY{goto e
}
kZ=int32(*_u16(a,uint32(x)+20))
k0=int32(*_u16(a,uint32(d)+84))
if kZ!=k0{goto e
}
k1=int32(*_u16(a,uint32(x)+22))
k2=int32(*_u16(a,uint32(d)+86))
if k1!=k2{goto e
}
aH= *_i32(a,uint32(x)+48)
aI= *_i32(a,uint32(d)+112)
eQ=0
if aI!=0{goto fM
}
eR=eQ
fN:if eR==0{goto fO
}
eS=int32(*_u16(a,uint32(aH)+4))
k3=int32(*_u16(a,uint32(aI)+4))
if eS==k3{goto fP
}
eT=eQ
fQ:eU=eT
fR:if eU==0{goto e
}
bU= *_i32(a,uint32(d)+88)
eV= *_i32(a,uint32(x)+24)
k7=base.B2i32(bU!=eV)
if bU!=eV{goto aQ
}
nM= *_i64(a,uint32(x)+32)
nN= *_i64(a,uint32(d)+96)
if nM!=nN{goto aQ
}
nO= *_i64(a,uint32(x)+40)
nP= *_i64(a,uint32(d)+104)
if nO==nP{goto w
}
aQ:if base.B2i32(bU!=0)&k7!=0{goto e
}
k8=int32(*_u16(a,uint32(d)+76))
if k8&8==0{goto e
}
g4= *_i64(a,uint32(d)+96)
if g4!=0{goto fS
}
fT:g5= *_i64(a,uint32(d)+104)
if g5==0{goto w
}
nR= *_i64(a,uint32(x)+40)
if nR==g5{goto w
}
e:bV=d+576
g6=8388607
if uint64(g6)<=uint64(K){goto fU
}
g7=K
fV:if bV!=0{goto fW
}
fX:o=d- -64
k9=int32(*_u8(a,uint32(o)+5))
if k9==1{goto fY
}
fZ:lb= *_i32(a,uint32(o)+48)
Fn37516(m,lb)
a=m.M
*_i32(a,uint32(o)+48)=0
lc=int32(*_u8(a,uint32(o)+5))
if lc!=1{goto f0
}
f1:ld=int32(*_u8(a,uint32(o)))
if ld&8==0{goto f2
}
f0:le= *_i32(a,uint32(o)+52)
Fn37404(m,le)
a=m.M
*_i32(a,uint32(o)+52)=0
lf=int32(*_u8(a,uint32(o)+5))
if lf!=1{goto f3
}
f2:lg=int32(*_u8(a,uint32(o)))
if lg&4==0{goto f4
}
f3:lh= *_i32(a,uint32(o)+56)
Fn37516(m,lh)
a=m.M
*_i32(a,uint32(o)+56)=0
li=int32(*_u8(a,uint32(o)+5))
if li!=1{goto f5
}
f4:lj=int32(*_u8(a,uint32(o)))
if lj&128==0{goto f6
}
f5:bW= *_i32(a,uint32(o)+88)
if bW!=0{goto f7
}
eX=0
f8:Fn38023(m,eX)
a=m.M
*_i32(a,uint32(o)+88)=0
f6:Fn37377(m,c)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
goto b
fk:kf=int32(*_u8(a,uint32(i)))
if kf==1{goto f9
}
eF=0
ga:if eF==0{goto fm
}
goto t
f9:nB= *_i64(a,uint32(i)+16)
nC= *_i64(a,uint32(i)+8)
eF=base.B2i32(nB==nC)
goto ga
fl:am=d+576
eG= *_i32(a,uint32(f))
if eG==0{goto gb
}
eH=Fn37471(m,eG)
a=m.M
if am==0{goto aR
}
ki= *_i32(a,uint32(eH))
*_i32(a,uint32(am))=ki
kj= *_i32(a,uint32(eH)+4)
eI=kj
gc: *_i32(a,uint32(am)+4)=eI
aR:Fn37377(m,c)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
goto b
gb:if am==0{goto aR
}
*_i32(a,uint32(am))=18
eI=0
goto gc
fn: *_i32(a,uint32(bO)+4)=3
*_i32(a,uint32(bO))=21
goto fo
fz:kl=int32(*_u8(a,uint32(i)+1))
if kl==1{goto gd
}
ge:Fn38023(m,i)
a=m.M
goto fA
gd:km= *_i32(a,uint32(i)+4)
Fn38023(m,km)
a=m.M
goto ge
v:if b!=0{goto gf
}
gg:lN= *_i32(a,uint32(c))
*_i32(a,uint32(f)+64)=lN
nU= *_i64(a,uint32(c)+8)
*_i64(a,uint32(f)+48)=nU
nV= *_i64(a,uint32(c)+16)
*_i64(a,uint32(f)+56)=nV
fb= *_i32(a,uint32(c)+72)
if fb!=0{goto gh
}
fc=0
gi:if fc&65535!=22{goto c
}
lP= *_i32(a,uint32(c)+72)
b3= *_i32(a,uint32(lP))
fd=9510307
fe=int32(*_u8(a,uint32(b3)))
if fe==0{goto gj
}
b4=b3+1
aa=fd
b5=13
aq=fe
gk:ff=int32(*_u8(a,uint32(aa)))
if aq!=ff{aL=aa
aM=aq
goto x
}
if ff==0{aL=aa
aM=aq
goto x
}
if b5==0{aL=aa
aM=aq
goto x
}
b6=1
fg=aa+b6
fh=int32(*_u8(a,uint32(b4)))
if fh!=0{b4=b4+b6
aa=fg
b5=b5-b6
aq=fh
goto gk
}
aL=fg
aM=0
x:fi=aL
fj=aM
gl:lQ=int32(*_u8(a,uint32(fi)))
if fj-lQ!=0{goto c
}
L= *_i64(a,uint32(b3)+14)
b7=base.I32_wrap_i64(L)
fk=base.I32_extend8_s(b7)
if uint32((b7-48)&255)<=9{goto gm
}
if 6<=uint32((b7-65)&255){goto gn
}
fl=fk-55
gp:b8=fl
gq:b9=base.I32_wrap_i64(int64(uint64(L)>>8))
fm=base.I32_extend8_s(b9)
if uint32((b9-48)&255)<=9{goto gr
}
if 6<=uint32((b9-65)&255){goto gs
}
fn=fm-55
gt:ca=fn
gu:if b8<0{goto c
}
if ca<0{goto c
}
cb=base.I32_wrap_i64(int64(uint64(L)>>16))
fo=base.I32_extend8_s(cb)
if 10<=uint32((cb-48)&255){goto gv
}
cc=fo-48
gw:cd=base.I32_wrap_i64(int64(uint64(L)>>24))
fq=base.I32_extend8_s(cd)
if 10<=uint32((cd-48)&255){goto gx
}
ce=fq-48
gy:if cc<0{goto c
}
if ce<0{goto c
}
cf=base.I32_wrap_i64(int64(uint64(L)>>32))
fs=base.I32_extend8_s(cf)
if 10<=uint32((cf-48)&255){goto gz
}
cg=fs-48
gA:ch=base.I32_wrap_i64(int64(uint64(L)>>40))
fu=base.I32_extend8_s(ch)
if 10<=uint32((ch-48)&255){goto gB
}
ci=fu-48
gC:if cg<0{goto c
}
if ci<0{goto c
}
cj=base.I32_wrap_i64(int64(uint64(L)>>48))
fw=base.I32_extend8_s(cj)
if 10<=uint32((cj-48)&255){goto gD
}
ck=fw-48
gE:cl=base.I32_wrap_i64(int64(uint64(L)>>56))
fy=base.I32_extend8_s(cl)
if 10<=uint32((cl-48)&255){goto gF
}
cm=fy-48
gG:if ck<0{goto c
}
if cm<0{goto c
}
S=d+576
hd= -1
*_i64(a,uint32(S)+16)=hd
*_i32(a,uint32(S)+8)=0
aS=0
*_i64(a,uint32(S))=aS
*_i64(a,uint32(S)+48)=aS
*_i64(a,uint32(S)+40)=hd
*_i64(a,uint32(S)+24)=aS
*_i64(a,uint32(S)+32)=aS
cn=4
co=8
*_i32(a,uint32(d)+624)=ck<<(uint(cn)%32)+(cg<<(uint(cn)%32)+(ca<<(uint(co)%32)+b8<<12+cc<<(uint(cn)%32)+ce)<<(uint(co)%32)+ci)<<(uint(co)%32)+cm
he= *_i64(a,uint32(c)+48)
*_i64(a,uint32(d)+600)=he
nW= *_i64(a,uint32(d)+576)
*_i64(a,uint32(d)+576)=nW|36
lR= *_i32(a,uint32(f))
nX= *_i64(a,uint32(c)+56)
hf=0
ar=0
cp=Fn37506(m,lR,nX,he,d+576,hf,ar,ar,ar,hf,ar,ar)
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
if cp==0{goto c
}
as=Fn37469(m,cp,1,0)
a=m.M
lT=m.ExcPending
if lT!=0{goto a
}
if as!=0{goto gH
}
fA=cp
gI:Fn37479(m,fA)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
c:at= *_i32(a,uint32(c)+72)
l3=int32(*_u8(a,uint32(f)+20))
if l3&4!=0{goto gJ
}
*_i32(a,uint32(f)+32)=at
gK:Fn38023(m,c)
a=m.M
au= *_i32(a,uint32(f)+92)
hh= *_i64(a,uint32(f)+48)
if hh==0{goto y
}
hk=float64(4.294967295e+09)
hl=base.F64_div(base.F64_convert_i64_u(hh),float64(0.75))
if base.F64_ge(hl,hk)!=0{goto gL
}
hm=hl
gM:fB=base.I32_trunc_sat_f64_u(hm)
if uint32(fB)<=2147483648{goto gN
}
T= -2147483648
gO:cr= *_i32(a,uint32(au))
if uint32(T)<=uint32(cr){goto y
}
fH=4
fI=0
if T==fI{av=fI
goto aS
}
hi=base.I64_extend_i32_u(T)*base.I64_extend_i32_u(fH)
fJ=base.I32_wrap_i64(hi)
if uint32(T|fH)<65536{av=fJ
goto aS
}
if base.I32_wrap_i64(int64(uint64(hi)>>32))!=0{goto gP
}
fK=fJ
gQ:av=fK
aS:ab=Fn38022(m,av)
a=m.M
if ab==0{goto z
}
l6=int32(*_u8(a,uint32(ab-4)))
if l6&3==0{goto z
}
if av==0{goto z
}
base.MemoryFill(m,ab,int32(0),av)
z:if ab==0{goto gR
}
fL= *_i32(a,uint32(au)+16)
if cr==0{goto aT
}
nY= *_i64(a,uint32(au)+8)
if nY==0{goto aT
}
cs=0
gS:fM= *_i32(a,uint32(fL+cs<<2))
if fM!=0{goto gT
}
gU:fP=cs+1
if fP!=cr{cs=fP
goto gS
}
aT:Fn38023(m,fL)
a=m.M
*_i32(a,uint32(au))=T
*_i32(a,uint32(au)+16)=ab
y:nZ= *_i64(a,uint32(f)+48)
if nZ!=0{goto gV
}
gW:mg= *_i32(a,uint32(f)+20)
*_i32(a,uint32(f)+24)=mg
ac=f
goto j
fC:da=c9
goto fD
fE:bQ=d+576
if bQ!=0{goto gX
}
gY:Fn37377(m,c)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
goto b
gX: *_i32(a,uint32(bQ)+4)=0
*_i32(a,uint32(bQ))=19
goto gY
fF:ks=int32(*_u16(a,uint32(eJ)+4))
eK=ks
goto fG
fH:db=g1
goto fI
fJ:bR=d+576
if bR!=0{goto gZ
}
g0:Fn37377(m,c)
a=m.M
kt=m.ExcPending
if kt!=0{goto a
}
goto b
gZ: *_i32(a,uint32(bR)+4)=0
*_i32(a,uint32(bR))=19
goto g0
fK:ao=d+576
if bS==0{goto g1
}
eL=Fn37471(m,bS)
a=m.M
if ao==0{goto aU
}
kz= *_i32(a,uint32(eL))
*_i32(a,uint32(ao))=kz
kA= *_i32(a,uint32(eL)+4)
eM=kA
g2: *_i32(a,uint32(ao)+4)=eM
aU:Fn37377(m,c)
a=m.M
kB=m.ExcPending
if kB!=0{goto a
}
goto b
g1:if ao==0{goto aU
}
*_i32(a,uint32(ao))=18
eM=0
goto g2
fL:kF= *_i32(a,uint32(d+576))
if kF==21{goto g3
}
g4:n=d- -64
kH=int32(*_u8(a,uint32(n)+5))
if kH==1{goto g5
}
g6:kJ= *_i32(a,uint32(n)+48)
Fn37516(m,kJ)
a=m.M
*_i32(a,uint32(n)+48)=0
kK=int32(*_u8(a,uint32(n)+5))
if kK!=1{goto g7
}
g8:kL=int32(*_u8(a,uint32(n)))
if kL&8==0{goto g9
}
g7:kM= *_i32(a,uint32(n)+52)
Fn37404(m,kM)
a=m.M
*_i32(a,uint32(n)+52)=0
kN=int32(*_u8(a,uint32(n)+5))
if kN!=1{goto ha
}
g9:kO=int32(*_u8(a,uint32(n)))
if kO&4==0{goto hb
}
ha:kP= *_i32(a,uint32(n)+56)
Fn37516(m,kP)
a=m.M
*_i32(a,uint32(n)+56)=0
kQ=int32(*_u8(a,uint32(n)+5))
if kQ!=1{goto hc
}
hb:kR=int32(*_u8(a,uint32(n)))
if kR&128==0{goto hd
}
hc:bT= *_i32(a,uint32(n)+88)
if bT!=0{goto he
}
eP=0
hf:Fn38023(m,eP)
a=m.M
*_i32(a,uint32(n)+88)=0
hd:Fn37377(m,c)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
goto b
g3:aG=d+576
kG= *_i32(a,uint32(aG)+4)
g2=8388607
if uint64(g2)<=uint64(K){goto hg
}
g3=K
hh:if aG!=0{goto hi
}
hj:goto g4
hg:g3=g2
goto hh
hi: *_i32(a,uint32(aG)+4)=kG&255|base.I32_wrap_i64(g3)<<8
*_i32(a,uint32(aG))=21
goto hj
g5:kI=int32(*_u8(a,uint32(n)))
if kI&2==0{goto g8
}
goto g6
he:eO=Fn37997(m,bT)
a=m.M
if eO!=0{goto hk
}
hl:kS= *_i32(a,uint32(n)+88)
eP=kS
goto hf
hk:base.MemoryFill(m,bT,int32(0),eO)
goto hl
w:lm= *_i32(a,uint32(c))
ln= *_i32(a,uint32(lm+B))
aJ= *_i32(a,uint32(ln)+52)
bX= *_i32(a,uint32(d)+116)
if aJ!=0{goto hm
}
e3=bX
hn:lv= *_i32(a,uint32(c))
e4= *_i32(a,uint32(lv+B))
*_i32(a,uint32(e4)+52)=e3
e5=1
*_u8(a,uint32(e4)+4)=uint8(e5)
*_i32(a,uint32(d)+116)=0
p=d- -64
lw=int32(*_u8(a,uint32(p)+5))
if lw==e5{goto ho
}
hp:ly= *_i32(a,uint32(p)+48)
Fn37516(m,ly)
a=m.M
*_i32(a,uint32(p)+48)=0
lz=int32(*_u8(a,uint32(p)+5))
if lz!=1{goto hq
}
hr:lA=int32(*_u8(a,uint32(p)))
if lA&8==0{goto hs
}
hq:lB= *_i32(a,uint32(p)+52)
Fn37404(m,lB)
a=m.M
*_i32(a,uint32(p)+52)=0
lC=int32(*_u8(a,uint32(p)+5))
if lC!=1{goto ht
}
hs:lD=int32(*_u8(a,uint32(p)))
if lD&4==0{goto hu
}
ht:lE= *_i32(a,uint32(p)+56)
Fn37516(m,lE)
a=m.M
*_i32(a,uint32(p)+56)=0
lF=int32(*_u8(a,uint32(p)+5))
if lF!=1{goto hv
}
hu:lG=int32(*_u8(a,uint32(p)))
if lG&128==0{goto hw
}
hv:b1= *_i32(a,uint32(p)+88)
if b1!=0{goto hx
}
e7=0
hy:Fn38023(m,e7)
a=m.M
*_i32(a,uint32(p)+88)=0
hw:e8=0
lI= *_i32(a,uint32(c))
aK= *_i32(a,uint32(lI+B))
lJ= *_i32(a,uint32(aK)+16)
if lJ!=0{ap=e8
goto A
}
e9=int32(*_u16(a,uint32(aK)+84))
switch e9-257{case 0:goto hz
case 1:goto hA
case 2:goto hB
default:}
switch e9{case 0:ay=0
goto n
case 1:goto hC
default:ap=e8
}
A:if ap!=0{goto hD
}
hc=K+1
nT= *_i64(a,uint32(c)+8)
if uint64(hc)<uint64(nT){B=B+16
c7=da
c8=db
K=hc
goto fB
}
goto v
fM:eR=aH
goto fN
fO:eU=base.B2i32(aH==aI)
goto fR
fP:k4= *_i32(a,uint32(aH))
k5= *_i32(a,uint32(aI))
k6=Fn37983(m,k4,k5,eS)
a=m.M
eT=base.B2i32(k6==0)
goto fQ
fS:nQ= *_i64(a,uint32(x)+32)
if nQ!=g4{goto e
}
goto fT
fU:g7=g6
goto fV
fW: *_i32(a,uint32(bV)+4)=base.I32_wrap_i64(g7)<<8|6
*_i32(a,uint32(bV))=21
goto fX
fY:la=int32(*_u8(a,uint32(o)))
if la&2==0{goto f1
}
goto fZ
f7:eW=Fn37997(m,bW)
a=m.M
if eW!=0{goto hE
}
hF:lk= *_i32(a,uint32(o)+88)
eX=lk
goto f8
hE:base.MemoryFill(m,bW,int32(0),eW)
goto hF
hm:bY=aJ
hG:eY= *_i32(a,uint32(bY))
if eY!=0{bY=eY
goto hG
}
if bX!=0{goto hH
}
hI:e3=aJ
goto hn
hH:t=bX
bZ=bY
hJ:eZ= *_i32(a,uint32(t))
lo=int32(*_u16(a,uint32(t)+8))
R=aJ
hK:lp=int32(*_u16(a,uint32(R)+8))
if lp!=lo{goto aV
}
b0=int32(*_u16(a,uint32(R)+10))
lq=int32(*_u16(a,uint32(t)+10))
if b0!=lq{goto aV
}
e0= *_i32(a,uint32(t)+12)
if b0==0{goto aW
}
lr= *_i32(a,uint32(R)+12)
ls=Fn37983(m,lr,e0,b0)
a=m.M
if ls==0{goto aW
}
aV:e1= *_i32(a,uint32(R))
if e1!=0{R=e1
goto hK
}
*_i32(a,uint32(t))=0
*_i32(a,uint32(bZ))=t
e2=t
hL:if eZ!=0{t=eZ
bZ=e2
goto hJ
}
goto hI
aW: *_i32(a,uint32(t))=0
lt= *_i32(a,uint32(R)+4)
lu= *_i32(a,uint32(t)+4)
*_i32(a,uint32(R)+4)=lt|lu&768
Fn38023(m,e0)
a=m.M
Fn38023(m,t)
a=m.M
e2=bZ
goto hL
ho:lx=int32(*_u8(a,uint32(p)))
if lx&2==0{goto hr
}
goto hp
hx:e6=Fn37997(m,b1)
a=m.M
if e6!=0{goto hM
}
hN:lH= *_i32(a,uint32(p)+88)
e7=lH
goto hy
hM:base.MemoryFill(m,b1,int32(0),e6)
goto hN
n:g8= *_i64(a,uint32(aK)+40)
g9=g8+ay
if uint64(g9)<uint64(g8){ap=20
goto A
}
nS= *_i64(a,uint32(aK)+32)
if nS!=g9{goto hO
}
fa=0
hP:ap=fa
goto A
hB:ay=28
goto n
hA:ay=24
goto n
hz:ay=20
goto n
hC:ay=12
goto n
hO:fa=20
goto hP
hD:b2=d+576
ha=8388607
if uint64(ha)<=uint64(K){goto hQ
}
hb=K
hR:if b2!=0{goto hS
}
hT:Fn37377(m,c)
a=m.M
lK=m.ExcPending
if lK!=0{goto a
}
goto b
hQ:hb=ha
goto hR
hS: *_i32(a,uint32(b2)+4)=ap|base.I32_wrap_i64(hb)<<8
*_i32(a,uint32(b2))=21
goto hT
gf:lL=int32(*_u8(a,uint32(b)+1))
if lL==1{goto hU
}
hV:Fn38023(m,b)
a=m.M
goto gg
hU:lM= *_i32(a,uint32(b)+4)
Fn38023(m,lM)
a=m.M
goto hV
gh:lO=int32(*_u16(a,uint32(fb)+4))
fc=lO
goto gi
gj:fi=fd
fj=0
goto gl
gm:b8=fk-48
goto gq
gn:fl= -1
goto gp
gr:ca=fm-48
goto gu
gs:fn= -1
goto gt
gv:if 6<=uint32((cb-65)&255){goto hW
}
fp=fo-55
hX:cc=fp
goto gw
hW:fp= -1
goto hX
gx:if 6<=uint32((cd-65)&255){goto hY
}
fr=fq-55
hZ:ce=fr
goto gy
hY:fr= -1
goto hZ
gz:if 6<=uint32((cf-65)&255){goto h0
}
ft=fs-55
h1:cg=ft
goto gA
h0:ft= -1
goto h1
gB:if 6<=uint32((ch-65)&255){goto h2
}
fv=fu-55
h3:ci=fv
goto gC
h2:fv= -1
goto h3
gD:if 6<=uint32((cj-65)&255){goto h4
}
fx=fw-55
h5:ck=fx
goto gE
h4:fx= -1
goto h5
gF:if 6<=uint32((cl-65)&255){goto h6
}
fz=fy-55
h7:cm=fz
goto gG
h6:fz= -1
goto h7
aX:hg=Fn37497(m,as,d- -64,512)
a=m.M
lX=m.ExcPending
if lX!=0{goto a
}
if 0<hg{goto aX
}
Fn37479(m,as)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
if hg!=0{goto c
}
lZ= *_i32(a,uint32(f)+20)
*_i32(a,uint32(f)+20)=lZ|4
goto c
gH:lU=Fn37488(m,as)
a=m.M
lV=m.ExcPending
if lV!=0{goto a
}
if lU==0{goto aX
}
fA=as
goto gI
gJ:if at!=0{goto h8
}
h9:goto gK
h8:l4= *_i32(a,uint32(at))
Fn38023(m,l4)
a=m.M
l5= *_i32(a,uint32(at)+12)
Fn38023(m,l5)
a=m.M
Fn38023(m,at)
a=m.M
goto h9
gL:hm=hk
goto gM
gN:cq=1
fC=fB-cq
fD=int32(uint32(fC)>>(uint(cq)%32))|fC
fE=int32(uint32(fD)>>2)|fD
fF=int32(uint32(fE)>>4)|fE
fG=int32(uint32(fF)>>8)|fF
T=int32(uint32(fG)>>16)|fG+cq
goto gO
gP:fK= -1
goto gQ
gR:if z!=0{goto ia
}
ib:goto y
ia: *_i32(a,uint32(z)+4)=0
*_i32(a,uint32(z))=14
goto ib
gT:aw=fM
ic:fN= *_i32(a,uint32(aw)+24)
l7= *_i32(a,uint32(aw)+28)
l8=base.I32_rem_u_s(l7,T)
fO=ab+l8<<2
l9= *_i32(a,uint32(fO))
*_i32(a,uint32(aw)+24)=l9
*_i32(a,uint32(fO))=aw
if fN!=0{aw=fN
goto ic
}
goto gU
gV:ct=0
dc=0
id:ma= *_i32(a,uint32(f)+64)
mb= *_i32(a,uint32(ma+ct))
mc= *_i32(a,uint32(mb)+48)
cu=0
fQ=Fn37517(m,mc,cu,cu,l2)
a=m.M
if fQ==cu{goto f
}
md= *_i32(a,uint32(f)+92)
me=Fn37432(m,md,fQ,dc,8,z)
a=m.M
if me!=0{goto aY
}
if r&4==0{goto ie
}
ig:if l2!=0{goto ih
}
ii:goto f
aY:hj=dc+1
n1= *_i64(a,uint32(f)+48)
if uint64(hj)<uint64(n1){ct=ct+16
dc=hj
goto id
}
goto gW
ie:mf= *_i32(a,uint32(z))
if mf==10{goto aY
}
goto ig
ih:n0= *_i64(a,uint32(z))
*_i64(a,uint32(l2))=n0
goto ii
fh:mh=int32(*_u8(a,uint32(i)+1))
if mh==1{goto ij
}
ik:Fn38023(m,i)
a=m.M
goto fi
ij:mi= *_i32(a,uint32(i)+4)
Fn38023(m,mi)
a=m.M
goto ik
e1:ml=int32(*_u8(a,uint32(i)+1))
if ml==1{goto il
}
im:Fn38023(m,i)
a=m.M
goto e2
il:mm= *_i32(a,uint32(i)+4)
Fn38023(m,mm)
a=m.M
goto im
ce:mn=int32(*_u8(a,uint32(b)+1))
if mn==1{goto in
}
io:Fn38023(m,b)
a=m.M
goto cf
in:mo= *_i32(a,uint32(b)+4)
Fn38023(m,mo)
a=m.M
goto io
cg:n2= *_i64(a,uint32(d+576))
*_i64(a,uint32(z))=n2
goto ch
bn:n3= *_i64(a,uint32(fR))
*_i64(a,uint32(l2))=n3
goto bo
bp: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=35
goto f
}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
