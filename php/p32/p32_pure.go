//go:build !arm64 && !amd64

package p32
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p31"
"math"
"unsafe"
)
func Fn13873(m*base.Module){a:=m.M
var b int32
*(*int32)(unsafe.Add(a,_consts[0]))=0
b=1
*(*uint8)(unsafe.Add(a,_consts[1]))=uint8(b)
return
}
func Fn14848(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ao,b,a4,lv,lw,eQ,lx,ly,f,ae,E,gW,lz,lA,ap,xZ int32
var j,dd,x0,k,lB,lC,lD,lE,l,af,n,d,e,c,lF,lG int32
var lH,de,lI,eR,x1,a5,o,a6,lJ,a7,gX,lK,x2,lL,x3,x4 int32
var df,gY,eS,gZ,eT,g0,aq,g1,lM,g2,a8,g3,ag,g4,lN,g5 int32
var eU,g6,g7,x5,g8,g9,lO,lP,x6,lQ,x7,x8,lR,lS,a9,ha int32
var hb,x9,ya,lT,yb,lU,lV,lW,lX,lY,eV,ba,lZ,hc,l5,hd int32
var dg,dh,he,yc,yd,hf,l6,l7,l8,l9,ma,mb,mc,md,me,mf int32
var mg,mh,mi,ye,yf,mj,eW,eX,eY,hg,F,bb,eZ,e0,hh,mk int32
var ml,e1,mm,mn,mo,mp,mq,bc,mr,ms,mt,mu,mv,di,bd,yg int32
var yh,mw,hi,be,yi,yj,mx,hj,ar,my,as,e2,bf,dj,mz,mA int32
var mB,mC,mD,mE,bg,dk,mF,mG,mH,mI,bh,hk,mJ,hl,hm,mK int32
var yk,hn,mL,mM,mN,mO,mP,G,H,yl,mQ,ym,mR,yn,mS,yo int32
var mT,yp,mU,yq,mV,yr,mW,ys,mX,mY,yt,ho,yu,yv,yw,at int32
var mZ,yx,m0,dl,yy,m1,e3,m2,yz,m3,hp,C,hq,e4,hr,bi int32
var hs,m4,yA,dm,ht,m5,m6,m7,m8,dn,m9,na,nb,nc,nd,bj int32
var do,yB,yC,ne,bk,hu,yD,yE,nf,e5,ng,yF,bl,hv,nh,yG int32
var ni,yH,nj,au,dp,dq,nk,nl,nm,nn,dr,no,e6,yI,bm,p int32
var bn,np,bo,hw,nq,yJ,nr,yK,yL,ns,hx,e7,hy,e8,hz,av int32
var hA,e9,hB,bp,hC,an,hD,nt,hE,fa,hF,hG,yM,hH,hI,nu int32
var nv,yN,yO,nw,fb,hJ,hK,yP,yQ,nx,ny,nz,nA,nB,bq,fc int32
var nC,hL,nD,hM,hN,ds,dt,yR,yS,hO,nE,nF,nG,nH,nI,nJ int32
var nK,nL,nM,nN,nO,nP,nQ,yT,yU,nR,fd,fe,ff,br,hP,I int32
var fg,fh,hQ,nS,nT,fi,nU,nV,nW,nX,nY,bs,nZ,n0,n1,n2 int32
var n3,du,bt,yV,yW,n4,hR,bu,yX,yY,n5,hS,aw,n6,ax,fj int32
var bv,dv,n7,n8,n9,oa,ob,oc,bw,dw,od,oe,of,og,bx,hT int32
var oh,hU,hV,oi,yZ,hW,oj,ok,ol,om,on,J,K,y0,oo,y1 int32
var op,y2,oq,y3,or,y4,os,y5,ot,y6,ou,y7,ov,ow,y8,hX int32
var y9,za,zb,ay,ox,zc,oy,dx,zd,oz,fk,oA,ze,oB,hY,D int32
var hZ,fl,h0,by,h1,oC,zf,dy,h2,oD,oE,oF,oG,dz,oH,oI int32
var oJ,oK,oL,bz,dA,zg,zh,oM,bA,h3,zi,zj,oN,fm,oO,zk int32
var bB,h4,oP,zl,oQ,zm,oR,az,dB,dC,oS,oT,oU,dD,oV,fn int32
var zn,q,bC,oW,bD,h5,oX,oY,zo,oZ,h6,fo,h7,fp,h8,aA int32
var h9,fq,ia,bE,ib,ah,ic,fr,id,ie,zp,ig,ih,zq,zr,zs int32
var o0,fs,ii,ij,zt,zu,o1,o2,o3,o4,o5,bF,ft,o6,ik,o7 int32
var il,im,dE,dF,zv,zw,in,o8,o9,pa,pb,pc,pd,pe,pf,pg int32
var ph,pi,pj,pk,zx,pl,fu,fv,fw,bG,io,L,fx,fy,ip,pm int32
var pn,fz,po,pp,pq,pr,ps,bH,pt,pu,pv,pw,px,dG,bI,zy int32
var zz,py,iq,bJ,zA,zB,pz,ir,aB,pA,aC,fA,bK,dH,pB,pC int32
var pD,pE,pF,pG,bL,dI,pH,pI,pJ,pK,bM,is,pL,it,iu,pM int32
var zC,iv,pN,pO,pP,pQ,pR,N,O,zD,pS,zE,pT,zF,pU,zG int32
var pV,zH,pW,zI,pX,zJ,pY,zK,pZ,p0,zL,iw,zM,zN,zO,aD int32
var p1,zP,p2,dJ,fB,p3,p4,ix,w,iy,fC,iz,bN,iA,zQ,zR int32
var dK,iB,p5,p6,p7,p8,dL,p9,qa,qb,qc,qd,bO,dM,zS,zT int32
var qe,bP,iC,zU,zV,qf,fD,qg,zW,bQ,iD,qh,zX,qi,zY,qj int32
var aE,dN,dO,qk,ql,qm,dP,qn,fE,zZ,r,bR,qo,bS,iE,qp int32
var qq,z0,qr,iF,fF,iG,fG,iH,aF,iI,fH,iJ,bT,iK,ai,iL int32
var fI,iM,iN,z1,iO,iP,z2,z3,z4,qs,fJ,iQ,iR,z5,z6,qt int32
var qu,qv,qw,qx,bU,fK,qy,iS,qz,iT,iU,dQ,dR,z7,z8,iV int32
var qA,qB,qC,qD,qE,qF,qG,qH,qI,qJ,qK,qL,qM,z9,qN,fL int32
var fM,fN,bV,iW,P,fO,fP,iX,qO,qP,fQ,qQ,qR,qS,qT,qU int32
var bW,qV,qW,qX,qY,qZ,dS,bX,Aa,Ab,q0,iY,bY,Ac,Ad,q1 int32
var iZ,aG,q2,aH,fR,bZ,dT,q3,q4,q5,q6,q7,q8,b0,dU,q9 int32
var ra,rb,rc,b1,i0,rd,i1,i2,re,Ae,i3,rf,rg,rh,ri,rj int32
var Q,R,Af,rk,Ag,rl,Ah,rm,Ai,rn,Aj,ro,Ak,rp,Al,rq int32
var Am,rr,rs,An,i4,Ao,Ap,Aq,aI,rt,Ar,ru,dV,fS,rv,rw int32
var i5,x,i6,fT,i7,b2,i8,As,At,dW,i9,rx,ry,rz,rA,dX int32
var rB,rC,rD,rE,rF,b3,dY,Au,Av,rG,b4,ja,Aw,Ax,rH,fU int32
var rI,Ay,b5,jb,rJ,Az,rK,AA,rL,aJ,dZ,d0,rM,rN,rO,d1 int32
var rP,fV,AB,s,b6,rQ,b7,jc,rR,rS,AC,rT,jd,fW,je,fX int32
var jf,aK,jg,fY,jh,b8,ji,aj,jj,fZ,jk,jl,AD,jm,jn,AE int32
var AF,AG,rU,f0,jo,jp,AH,AI,rV,rW,rX,rY,rZ,b9,f1,r0 int32
var jq,r1,jr,js,d2,d3,AJ,AK,jt,r2,r3,r4,r5,r6,r7,r8 int32
var r9,sa,sb,sc,sd,se,AL,sf,f2,f3,f4,ca,ju,S,f5,f6 int32
var jv,sg,sh,f7,si,sj,sk,sl,sm,cb,sn,so,sp,sq,sr,d4 int32
var cc,AM,AN,ss,jw,cd,AO,AP,st,jx,aL,su,aM,f8,ce,d5 int32
var sv,sw,sx,sy,sz,sA,cf,d6,sB,sC,sD,sE,cg,jy,sF,jz int32
var jA,sG,AQ,jB,sH,sI,sJ,sK,sL,T,U,AR,sM,AS,sN,AT int32
var sO,AU,sP,AV,sQ,AW,sR,AX,sS,AY,sT,sU,AZ,jC,A0,A1 int32
var A2,aN,sV,A3,sW,d7,f9,sX,sY,jD,y,jE,ga,jF,ch,jG int32
var A4,A5,d8,jH,sZ,s0,s1,s2,d9,s3,s4,s5,s6,s7,ci,ea int32
var A6,A7,s8,cj,jI,A8,A9,s9,gb,ta,Ba,ck,jJ,tb,Bb,tc int32
var Bc,td,aO,eb,ec,te,tf,tg,ed,th,gc,Bd,t,cl,ti,cm int32
var jK,tj,tk,Be,ee,jL,gd,jM,ge,jN,aP,jO,tl,jP,cn,jQ int32
var ak,jR,gf,jS,jT,Bf,jU,jV,Bg,Bh,tm,Bi,tn,co,jW,jX int32
var Bj,Bk,to,Bl,tp,tq,tr,ts,tt,gg,cp,tu,jY,tv,jZ,ef int32
var eg,j0,Bm,Bn,j1,tw,tx,ty,tz,tA,tB,tC,tD,tE,tF,tG int32
var tH,tI,Bo,tJ,gh,gi,gj,j2,V,cq,gk,gl,j3,tK,tL,gm int32
var tM,tN,tO,tP,tQ,cr,tR,tS,tT,tU,tV,eh,cs,Bp,Bq,tW int32
var j4,ct,Br,Bs,tX,j5,aQ,tY,aR,gn,cu,ei,tZ,t0,t1,t2 int32
var t3,t4,cv,ej,t5,t6,t7,t8,cw,j6,t9,j7,j8,ua,Bt,j9 int32
var ub,uc,ud,ue,uf,W,X,Bu,ug,Bv,uh,Bw,ui,Bx,uj,By int32
var uk,Bz,ul,BA,um,BB,un,uo,BC,ka,BD,BE,BF,aS,up,BG int32
var uq,ek,gp,ur,us,kb,z,kc,gq,kd,cx,ke,BH,BI,el,kf int32
var ut,uu,uv,uw,em,ux,uy,uz,uA,uB,cy,en,BJ,BK,uC,cz int32
var kg,BL,BM,uD,gr,uE,BN,cA,kh,uF,BO,uG,BP,uH,aT,eo int32
var ep,uI,uJ,uK,eq,uL,gs,BQ,u,cB,uM,cC,ki,uN,uO,BR int32
var er,kj,gt,kk,gu,kl,aU,km,uP,kn,cD,ko,al,kp,gv,kq int32
var kr,BS,ks,kt,BT,BU,uQ,BV,uR,cE,ku,kv,BW,BX,uS,BY int32
var uT,uU,uV,uW,uX,gw,cF,uY,kw,uZ,kx,es,et,ky,BZ,B0 int32
var kz,u0,u1,u2,u3,u4,u5,u6,u7,u8,u9,va,vb,vc,B1,vd int32
var gx,gy,gz,kA,Y,cG,gA,gB,kB,ve,vf,gC,vg,vh,vi,vj int32
var vk,cH,vl,vm,vn,vo,vp,eu,cI,B2,B3,vq,kC,cJ,B4,B5 int32
var vr,kD,aV,vs,aW,gD,cK,ev,vt,vu,vv,vw,vx,vy,cL,ew int32
var vz,vA,vB,vC,cM,kE,vD,kF,kG,vE,B6,kH,vF,vG,vH,vI int32
var vJ,Z,aa,B7,vK,B8,vL,B9,vM,Ca,vN,Cb,vO,Cc,vP,Cd int32
var vQ,Ce,vR,vS,Cf,kI,Cg,Ch,Ci,aX,vT,Cj,vU,ex,gE,vV int32
var vW,kJ,A,kK,gF,kL,cN,kM,Ck,Cl,ey,kN,vX,vY,vZ,v0 int32
var ez,v1,v2,v3,v4,v5,cO,eA,Cm,Cn,v6,cP,kO,Co,Cp,v7 int32
var gG,v8,Cq,cQ,kP,v9,Cr,wa,Cs,wb,aY,eB,eC,wc,wd,we int32
var eD,wf,gH,Ct,v,cR,wg,cS,kQ,wh,wi,Cu,eE,kR,gI,kS int32
var gJ,kT,aZ,kU,wj,kV,cT,kW,am,kX,gK,kY,kZ,Cv,k0,k1 int32
var Cw,Cx,wk,Cy,wl,cU,k2,k3,Cz,CA,wm,CB,wn,wo,wp,wq int32
var wr,gL,cV,ws,k4,wt,k5,eF,eG,k6,CC,CD,k7,wu,wv,ww int32
var wx,wy,wz,wA,wB,wC,wD,wE,wF,wG,CE,wH,gM,gN,gO,k8 int32
var ab,cW,gP,gQ,k9,wI,wJ,gR,wK,wL,wM,wN,wO,cX,wP,wQ int32
var wR,wS,wT,eH,cY,CF,CG,wU,la,cZ,CH,CI,wV,lb,a0,wW int32
var a1,gS,c0,eI,wX,wY,wZ,w0,w1,w2,c1,eJ,w3,w4,w5,w6 int32
var c2,lc,w7,ld,le,w8,CJ,lf,w9,xa,xb,xc,xd,ac,ad,CK int32
var xe,CL,xf,CM,xg,CN,xh,CO,xi,CP,xj,CQ,xk,CR,xl,xm int32
var CS,lg,CT,CU,CV,a2,xn,CW,xo,eK,gT,xp,xq,lh,B,li int32
var gU,lj,c3,lk,CX,CY,eL,ll,xr,xs,xt,xu,eM,xv,xw,xx int32
var xy,xz,c4,eN,CZ,C0,xA,c5,lm,C1,C2,xB,gV,xC,C3,c6 int32
var ln,xD,C4,xE,C5,xF,a3,eO,eP,xG,xH,i,g,h,xI,xJ int32
var lo,xK,xL,xM int32
var C6,C7,C8,C9,Da,Db,Dc,Dd,De,Df,Dg,Dh,Di,Dj,Dk,Dl int64
var Dm,Dn,Do,Dp,Dq,Dr,Ds,Dt,Du,Dv,Dw,Dx,Dy,Dz,DA,DB int64
var c7,DC,DD,xN,lp,DE,DF,DG,DH,DI,DJ,DK,DL,DM,DN,DO int64
var DP,DQ,DR,DS,DT,DU,xO,DV,DW,DX,DY,c8,DZ,D0,xP,lq int64
var D1,D2,D3,D4,D5,D6,D7,D8,D9,Ea,Eb,Ec,Ed,Ee,Ef,Eg int64
var Eh,xQ,Ei,Ej,Ek,El,c9,Em,En,xR,lr,Eo,Ep,Eq,Er,Es int64
var Et,Eu,Ev,Ew,Ex,Ey,Ez,EA,EB,EC,ED,EE,xS,EF,EG,EH int64
var EI,da,EJ,EK,xT,ls,EL,EM,EN,EO,EP,EQ,ER,ES,ET,EU int64
var EV,EW,EX,EY,EZ,E0,E1,xU,E2,E3,E4,E5,db,E6,E7,xV int64
var lt,E8,E9,Fa,Fb,Fc,Fd,Fe,Ff,Fg,Fh,Fi,Fj,Fk,Fl,Fm int64
var Fn,Fo,xW,Fp,Fq,Fr,Fs,dc,Ft,Fu,xX,lu,Fv,Fw,Fx,Fy int64
var Fz,FA,FB,FC,FD,FE,FF,FG,FH,FI,FJ,FK,FL,xY,FM,FN int64
var FO,FP int64
_,_,_,_,_,_=xZ,x0,ya,Bk,BX,CA
ao= *_i32(a,uint32(l2))
b= *_i32(a,uint32(l0)+4)
a4= *_i32(a,uint32(l0)+12)
lv=l3-b+l4
lw= *_i32(a,uint32(l0)+184)
eQ=int32(1)<<(uint(lw)%32)
if uint32(eQ)<uint32(lv-a4){goto a8
}
lx=a4
a9:ly= *_i32(a,uint32(l0)+24)
if ly!=0{goto ba
}
f=lx
bb:ae=b+f
E=l3+base.B2i32(l3==ae)
gW=E-b
if uint32(eQ)<uint32(gW-a4){goto bc
}
lz=a4
bd:if ly!=0{goto be
}
lA=lz
bf:ap=gW-lA
xZ=base.B2i32(uint32(ap)<uint32(ao))
if uint32(ap)<uint32(ao){goto bg
}
j=ao
bh:dd= *_i32(a,uint32(l2)+4)
x0=base.B2i32(uint32(ap)<uint32(dd))
if uint32(ap)<uint32(dd){goto bi
}
k=dd
bj:lB=1
lC= *_i32(a,uint32(l0)+204)
if uint32(lC)<=uint32(lB){goto bk
}
lD=lC
bl:lE=1
l=lD+lE
af=E+l
n=af+lE
d=l3+l4
e=d-8
c= *_i32(a,uint32(l0)+92)
lF= *_i32(a,uint32(l0)+200)
if uint32(lw)<=18{goto bm
}
switch lF-5{case 0:goto bn
case 1:goto bo
case 2:goto bp
default:}
if uint32(e)<=uint32(n){i=l3
g=j
h=k
goto a
}
nm=1
nn=32
dr=d-nn
no=d-nm
e6=d-3
yI= *_i32(a,uint32(l0)+192)
bm=nn-yI
p=l3
bn=E
np=n
bo=j
hw=k
nq=af
bq:yJ= *_i32(a,uint32(bn))
nr=int32(uint32(yJ*-1640531535)>>(uint(bm)%32))
yK= *_i32(a,uint32(c+nr<<2))
yL= *_i32(a,uint32(bn)+1)
hx=nr
hy=bn
hz=np
hA=bn+1
hB=yK
hC=l
hD=nq
hE=yL
hF=bn+128
ns=hx
e7=hy
e8=hz
av=hA
e9=hB
bp=hC
an=hD
nt=hE
fa=hF
br:hG=an+(0-bo)
yM= *_i32(a,uint32(hG))
hH=e7-b
*_i32(a,uint32(c+ns<<2))=hH
hI=int32(uint32(nt*-1640531535)>>(uint(bm)%32))
nu= *_i32(a,uint32(an))
if yM==nu{goto bs
}
nv=0
bt:if nv==0{goto bu
}
nJ=1
nK=int32(*_u8(a,uint32(hG-nJ)))
nL=int32(*_u8(a,uint32(an-nJ)))
*_i32(a,uint32(c+hI<<2))=av-b
nM=base.B2i32(nK==nL)
if nK==nL{goto bv
}
nN=4
bw:br=nN
hP=hG-nM
I=an-nM
fg=bo
fh=hw
hQ=hH
nS=1
bx:nT=br+hP
fi=br+I
if uint32(e6)<=uint32(fi){goto by
}
nU= *_i32(a,uint32(nT))
nV= *_i32(a,uint32(fi))
if nU!=nV{goto bz
}
nW=br+I
nX=4
nY=br+hP
bs=0
bA:nZ=bs+(nW+nX)
if uint32(e6)<=uint32(nZ){goto bB
}
n0=bs+4
n1= *_i32(a,uint32(bs+(nY+nX)))
n2= *_i32(a,uint32(nZ))
if n1==n2{bs=n0
goto bA
}
hS=int32(uint32(base.I32_ctz(n2^n1))>>3)+n0
z:aw=I-p
n6=br+hS
ax= *_i32(a,uint32(l1)+12)
if uint32(I)<=uint32(dr){goto bC
}
if uint32(p)<=uint32(dr){goto bD
}
bx=p
hT=ax
bE:if uint32(I)<=uint32(bx){goto d
}
oh=(I-bx)&7
if oh==0{goto bF
}
hU=hT
hV=bx
oi=oh
bG:yZ=int32(*_u8(a,uint32(hV)))
*_u8(a,uint32(hU))=uint8(yZ)
hW=1
oj=hU+hW
ok=hV+hW
ol=oi-hW
if ol!=0{hU=oj
hV=ok
oi=ol
goto bG
}
om=oj
on=ok
bH:if 4294967288<uint32(bx-I){goto d
}
J=om
K=on
bI:y0=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(J))=uint8(y0)
oo=1
y1=int32(*_u8(a,uint32(K+oo)))
*_u8(a,uint32(J+oo))=uint8(y1)
op=2
y2=int32(*_u8(a,uint32(K+op)))
*_u8(a,uint32(J+op))=uint8(y2)
oq=3
y3=int32(*_u8(a,uint32(K+oq)))
*_u8(a,uint32(J+oq))=uint8(y3)
or=4
y4=int32(*_u8(a,uint32(K+or)))
*_u8(a,uint32(J+or))=uint8(y4)
os=5
y5=int32(*_u8(a,uint32(K+os)))
*_u8(a,uint32(J+os))=uint8(y5)
ot=6
y6=int32(*_u8(a,uint32(K+ot)))
*_u8(a,uint32(J+ot))=uint8(y6)
ou=7
y7=int32(*_u8(a,uint32(K+ou)))
*_u8(a,uint32(J+ou))=uint8(y7)
ov=8
ow=K+ov
if ow!=I{J=J+ov
K=ow
goto bI
}
d:y8= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=y8+aw
hX= *_i32(a,uint32(l1)+4)
if uint32(aw)<65536{ay=hX
goto A
}
*_i32(a,uint32(l1)+36)=1
y9= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(hX-y9)>>3
ay=hX
A: *_i32(a,uint32(ay))=nS
*_u16(a,uint32(ay)+4)=uint16(aw)
ox=n6-3
if 65536<=uint32(ox){goto bJ
}
bK: *_u16(a,uint32(ay)+6)=uint16(ox)
oy=ay+8
*_i32(a,uint32(l1)+4)=oy
dx=I+n6
if uint32(e)<uint32(dx){goto bL
}
zd= *_i32(a,uint32(hQ+b)+2)
oz= -1640531535
fk=2
*_i32(a,uint32(c+int32(uint32(zd*oz)>>(uint(bm)%32))<<(uint(fk)%32)))=hQ+fk
oA=dx-fk
ze= *_i32(a,uint32(oA))
*_i32(a,uint32(c+int32(uint32(ze*oz)>>(uint(bm)%32))<<(uint(fk)%32)))=oA-b
if fh==0{goto bM
}
hY=oy
hZ=dx
h0=fg
h1=fh
oB=hY
D=hZ
fl=h0
by=h1
bN:oC= *_i32(a,uint32(D))
zf= *_i32(a,uint32(D-by))
if oC!=zf{goto bO
}
dy=D+4
h2=0-by
oD=dy+h2
if uint32(e6)<=uint32(dy){goto bP
}
oE= *_i32(a,uint32(oD))
oF= *_i32(a,uint32(dy))
if oE!=oF{goto bQ
}
oG=D+8
dz=0
bR:oH=dz+oG
if uint32(e6)<=uint32(oH){goto bS
}
oI=dz+4
oJ= *_i32(a,uint32(dz+(oG+h2)))
oK= *_i32(a,uint32(oH))
if oJ==oK{dz=oI
goto bR
}
fm=int32(uint32(base.I32_ctz(oK^oJ))>>3)+oI
B: *_i32(a,uint32(c+int32(uint32(oC*-1640531535)>>(uint(bm)%32))<<2))=D-b
if uint32(D)<=uint32(dr){goto bT
}
bB=oB
bU:h4=D+fm+4
oP=1
*_i32(a,uint32(bB))=oP
zl=0
*_u16(a,uint32(bB)+4)=uint16(zl)
oQ=fm+oP
if 65536<=uint32(oQ){goto bV
}
bW: *_u16(a,uint32(bB)+6)=uint16(oQ)
oR=bB+8
*_i32(a,uint32(l1)+4)=oR
if uint32(h4)<=uint32(e){hY=oR
hZ=h4
h0=by
h1=fl
oB=hY
D=hZ
fl=h0
by=h1
goto bN
}
az=h4
dB=by
dC=fl
e:oS=l+az
oT=oS+1
if uint32(oT)<uint32(e){p=az
bn=az
np=oT
bo=dB
hw=dC
nq=oS
goto bq
}
i=az
g=dB
h=dC
a:if uint32(ap)<uint32(ao){goto bX
}
xI=0
bY:if g!=0{goto bZ
}
xJ=xI
b0: *_i32(a,uint32(l2))=xJ
if uint32(ap)<uint32(dd){goto b1
}
lo=0
b2:if g!=0{goto b3
}
xK=lo
b4:if uint32(ap)<uint32(ao){goto b5
}
xL=lo
b6:if h!=0{goto b7
}
xM=xL
b8: *_i32(a,uint32(l2)+4)=xM
return d-i
a8:lx=lv-eQ
goto a9
ba:f=a4
goto bb
bc:lz=gW-eQ
goto bd
be:lA=a4
goto bf
bg:j=0
goto bh
bi:k=0
goto bj
bk:lD=lB
goto bl
b9:if uint32(e)<=uint32(n){i=l3
g=j
h=k
goto a
}
we=1
eD=d-32
wf=d-we
gH=d-3
Ct= *_i32(a,uint32(l0)+192)
dc=base.I64_extend_i32_u(64-Ct)
v=l3
cR=E
wg=n
cS=j
kQ=k
wh=af
ca:Ft= *_i64(a,uint32(cR))
wi=base.I32_wrap_i64(int64(uint64(Ft*-3523014627271114752)>>(uint(dc)%64)))
Cu= *_i32(a,uint32(c+wi<<2))
Fu= *_i64(a,uint32(cR)+1)
kR=Cu
kS=cR
kT=wg
kU=cR+1
kV=wi
kW=l
lu=Fu
kX=wh
kY=cR+128
eE=kR
gI=kS
gJ=kT
aZ=kU
wj=kV
cT=kW
xX=lu
am=kX
gK=kY
cb:kZ=am+(0-cS)
Cv= *_i32(a,uint32(kZ))
k0=gI-b
*_i32(a,uint32(c+wj<<2))=k0
k1=base.I32_wrap_i64(int64(uint64(xX*-3523014627271114752)>>(uint(dc)%64)))
if cS!=0{goto cc
}
cd:Cx= *_i32(a,uint32(gI))
if uint32(eE)<uint32(f){goto ce
}
wk=eE+b
cf:Cy= *_i32(a,uint32(wk))
if Cx!=Cy{goto C
}
if uint32(eE)<uint32(f){goto C
}
wn=eE
wo=gI
wp=k1
wq=aZ
wr=k0
cg: *_i32(a,uint32(c+wp<<2))=wq-b
gL=wn
cV=wo
ws=wr
ch:k4=gL+b
wt=cV-k4
k5=4
if uint32(gL)<=uint32(f){gM=k4
gN=cV
gO=k5
goto f
}
if uint32(cV)<=uint32(v){gM=k4
gN=cV
gO=k5
goto f
}
eF=cV-1
eG=gL+(b-we)
k6=k5
ci:CC=int32(*_u8(a,uint32(eF)))
CD=int32(*_u8(a,uint32(eG)))
if CC!=CD{goto cj
}
k7=1
wu=eG-k7
wv=eF-k7
ww=k6+k7
if uint32(v)<uint32(eF){goto ck
}
cl:wx=1
gM=wu+wx
gN=wv+wx
gO=ww
f:k8=gM
ab=gN
cW=gO
gP=wt
gQ=cS
k9=ws
wI=wt+3
cm:wJ=k8+cW
gR=ab+cW
if uint32(gH)<=uint32(gR){goto cn
}
wK= *_i32(a,uint32(wJ))
wL= *_i32(a,uint32(gR))
if wK!=wL{goto co
}
wM=ab+cW
wN=4
wO=k8+cW
cX=0
cp:wP=wM+wN+cX
if uint32(gH)<=uint32(wP){goto cq
}
wQ=cX+4
wR= *_i32(a,uint32(cX+(wO+wN)))
wS= *_i32(a,uint32(wP))
if wR==wS{cX=wQ
goto cp
}
lb=int32(uint32(base.I32_ctz(wS^wR))>>3)+wQ
D:a0=ab-v
wW=lb+cW
a1= *_i32(a,uint32(l1)+12)
if uint32(ab)<=uint32(eD){goto cr
}
if uint32(v)<=uint32(eD){goto cs
}
c2=v
lc=a1
ct:if uint32(ab)<=uint32(c2){goto g
}
w7=(ab-c2)&7
if w7==0{goto cu
}
ld=lc
le=c2
w8=w7
cv:CJ=int32(*_u8(a,uint32(le)))
*_u8(a,uint32(ld))=uint8(CJ)
lf=1
w9=ld+lf
xa=le+lf
xb=w8-lf
if xb!=0{ld=w9
le=xa
w8=xb
goto cv
}
xc=w9
xd=xa
cw:if 4294967288<uint32(c2-ab){goto g
}
ac=xc
ad=xd
cx:CK=int32(*_u8(a,uint32(ad)))
*_u8(a,uint32(ac))=uint8(CK)
xe=1
CL=int32(*_u8(a,uint32(ad+xe)))
*_u8(a,uint32(ac+xe))=uint8(CL)
xf=2
CM=int32(*_u8(a,uint32(ad+xf)))
*_u8(a,uint32(ac+xf))=uint8(CM)
xg=3
CN=int32(*_u8(a,uint32(ad+xg)))
*_u8(a,uint32(ac+xg))=uint8(CN)
xh=4
CO=int32(*_u8(a,uint32(ad+xh)))
*_u8(a,uint32(ac+xh))=uint8(CO)
xi=5
CP=int32(*_u8(a,uint32(ad+xi)))
*_u8(a,uint32(ac+xi))=uint8(CP)
xj=6
CQ=int32(*_u8(a,uint32(ad+xj)))
*_u8(a,uint32(ac+xj))=uint8(CQ)
xk=7
CR=int32(*_u8(a,uint32(ad+xk)))
*_u8(a,uint32(ac+xk))=uint8(CR)
xl=8
xm=ad+xl
if xm!=ab{ac=ac+xl
ad=xm
goto cx
}
g:CS= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=CS+a0
lg= *_i32(a,uint32(l1)+4)
if uint32(a0)<65536{a2=lg
goto E
}
*_i32(a,uint32(l1)+36)=1
CT= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(lg-CT)>>3
a2=lg
E: *_i32(a,uint32(a2))=wI
*_u16(a,uint32(a2)+4)=uint16(a0)
xn=wW-3
if 65536<=uint32(xn){goto cy
}
cz: *_u16(a,uint32(a2)+6)=uint16(xn)
xo=a2+8
*_i32(a,uint32(l1)+4)=xo
eK=ab+wW
if uint32(e)<uint32(eK){goto cA
}
FL= *_i64(a,uint32(k9+b)+2)
xY= -3523014627271114752
gT=2
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(FL*xY)>>(uint(dc)%64)))<<(uint(gT)%32)))=k9+gT
xp=eK-gT
FM= *_i64(a,uint32(xp))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(FM*xY)>>(uint(dc)%64)))<<(uint(gT)%32)))=xp-b
if gQ==0{goto cB
}
lh=xo
li=eK
lj=gP
lk=gQ
xq=lh
B=li
gU=lj
c3=lk
cC:CX= *_i32(a,uint32(B))
CY= *_i32(a,uint32(B-c3))
if CX!=CY{goto cD
}
eL=B+4
ll=0-c3
xr=eL+ll
if uint32(gH)<=uint32(eL){goto cE
}
xs= *_i32(a,uint32(xr))
xt= *_i32(a,uint32(eL))
if xs!=xt{goto cF
}
xu=B+8
eM=0
cG:xv=eM+xu
if uint32(gH)<=uint32(xv){goto cH
}
xw=eM+4
xx= *_i32(a,uint32(eM+(xu+ll)))
xy= *_i32(a,uint32(xv))
if xx==xy{eM=xw
goto cG
}
gV=int32(uint32(base.I32_ctz(xy^xx))>>3)+xw
F:FN= *_i64(a,uint32(B))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(FN*-3523014627271114752)>>(uint(dc)%64)))<<2))=B-b
if uint32(B)<=uint32(eD){goto cI
}
c6=xq
cJ:ln=B+gV+4
xD=1
*_i32(a,uint32(c6))=xD
C4=0
*_u16(a,uint32(c6)+4)=uint16(C4)
xE=gV+xD
if 65536<=uint32(xE){goto cK
}
cL: *_u16(a,uint32(c6)+6)=uint16(xE)
xF=c6+8
*_i32(a,uint32(l1)+4)=xF
if uint32(ln)<=uint32(e){lh=xF
li=ln
lj=c3
lk=gU
xq=lh
B=li
gU=lj
c3=lk
goto cC
}
a3=ln
eO=c3
eP=gU
h:xG=l+a3
xH=xG+1
if uint32(xH)<uint32(e){v=a3
cR=a3
wg=xH
cS=eO
kQ=eP
wh=xG
goto ca
}
i=a3
g=eO
h=eP
goto a
cM:if uint32(e)<=uint32(n){i=l3
g=j
h=k
goto a
}
uK=1
eq=d-32
uL=d-uK
gs=d-3
BQ= *_i32(a,uint32(l0)+192)
db=base.I64_extend_i32_u(64-BQ)
u=l3
cB=E
uM=n
cC=j
ki=k
uN=af
cN:E6= *_i64(a,uint32(cB))
uO=base.I32_wrap_i64(int64(uint64(E6*-3523014627193847808)>>(uint(db)%64)))
BR= *_i32(a,uint32(c+uO<<2))
E7= *_i64(a,uint32(cB)+1)
kj=BR
kk=cB
kl=uM
km=cB+1
kn=uO
ko=l
lt=E7
kp=uN
kq=cB+128
er=kj
gt=kk
gu=kl
aU=km
uP=kn
cD=ko
xV=lt
al=kp
gv=kq
cO:kr=al+(0-cC)
BS= *_i32(a,uint32(kr))
ks=gt-b
*_i32(a,uint32(c+uP<<2))=ks
kt=base.I32_wrap_i64(int64(uint64(xV*-3523014627193847808)>>(uint(db)%64)))
if cC!=0{goto cP
}
cQ:BU= *_i32(a,uint32(gt))
if uint32(er)<uint32(f){goto cR
}
uQ=er+b
cS:BV= *_i32(a,uint32(uQ))
if BU!=BV{goto G
}
if uint32(er)<uint32(f){goto G
}
uT=er
uU=gt
uV=kt
uW=aU
uX=ks
cT: *_i32(a,uint32(c+uV<<2))=uW-b
gw=uT
cF=uU
uY=uX
cU:kw=gw+b
uZ=cF-kw
kx=4
if uint32(gw)<=uint32(f){gx=kw
gy=cF
gz=kx
goto i
}
if uint32(cF)<=uint32(u){gx=kw
gy=cF
gz=kx
goto i
}
es=cF-1
et=gw+(b-uK)
ky=kx
cV:BZ=int32(*_u8(a,uint32(es)))
B0=int32(*_u8(a,uint32(et)))
if BZ!=B0{goto cW
}
kz=1
u0=et-kz
u1=es-kz
u2=ky+kz
if uint32(u)<uint32(es){goto cX
}
cY:u3=1
gx=u0+u3
gy=u1+u3
gz=u2
i:kA=gx
Y=gy
cG=gz
gA=uZ
gB=cC
kB=uY
ve=uZ+3
cZ:vf=kA+cG
gC=Y+cG
if uint32(gs)<=uint32(gC){goto c0
}
vg= *_i32(a,uint32(vf))
vh= *_i32(a,uint32(gC))
if vg!=vh{goto c1
}
vi=Y+cG
vj=4
vk=kA+cG
cH=0
c2:vl=vi+vj+cH
if uint32(gs)<=uint32(vl){goto c3
}
vm=cH+4
vn= *_i32(a,uint32(cH+(vk+vj)))
vo= *_i32(a,uint32(vl))
if vn==vo{cH=vm
goto c2
}
kD=int32(uint32(base.I32_ctz(vo^vn))>>3)+vm
H:aV=Y-u
vs=kD+cG
aW= *_i32(a,uint32(l1)+12)
if uint32(Y)<=uint32(eq){goto c4
}
if uint32(u)<=uint32(eq){goto c5
}
cM=u
kE=aW
c6:if uint32(Y)<=uint32(cM){goto j
}
vD=(Y-cM)&7
if vD==0{goto c7
}
kF=kE
kG=cM
vE=vD
c8:B6=int32(*_u8(a,uint32(kG)))
*_u8(a,uint32(kF))=uint8(B6)
kH=1
vF=kF+kH
vG=kG+kH
vH=vE-kH
if vH!=0{kF=vF
kG=vG
vE=vH
goto c8
}
vI=vF
vJ=vG
c9:if 4294967288<uint32(cM-Y){goto j
}
Z=vI
aa=vJ
da:B7=int32(*_u8(a,uint32(aa)))
*_u8(a,uint32(Z))=uint8(B7)
vK=1
B8=int32(*_u8(a,uint32(aa+vK)))
*_u8(a,uint32(Z+vK))=uint8(B8)
vL=2
B9=int32(*_u8(a,uint32(aa+vL)))
*_u8(a,uint32(Z+vL))=uint8(B9)
vM=3
Ca=int32(*_u8(a,uint32(aa+vM)))
*_u8(a,uint32(Z+vM))=uint8(Ca)
vN=4
Cb=int32(*_u8(a,uint32(aa+vN)))
*_u8(a,uint32(Z+vN))=uint8(Cb)
vO=5
Cc=int32(*_u8(a,uint32(aa+vO)))
*_u8(a,uint32(Z+vO))=uint8(Cc)
vP=6
Cd=int32(*_u8(a,uint32(aa+vP)))
*_u8(a,uint32(Z+vP))=uint8(Cd)
vQ=7
Ce=int32(*_u8(a,uint32(aa+vQ)))
*_u8(a,uint32(Z+vQ))=uint8(Ce)
vR=8
vS=aa+vR
if vS!=Y{Z=Z+vR
aa=vS
goto da
}
j:Cf= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=Cf+aV
kI= *_i32(a,uint32(l1)+4)
if uint32(aV)<65536{aX=kI
goto I
}
*_i32(a,uint32(l1)+36)=1
Cg= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(kI-Cg)>>3
aX=kI
I: *_i32(a,uint32(aX))=ve
*_u16(a,uint32(aX)+4)=uint16(aV)
vT=vs-3
if 65536<=uint32(vT){goto db
}
dc: *_u16(a,uint32(aX)+6)=uint16(vT)
vU=aX+8
*_i32(a,uint32(l1)+4)=vU
ex=Y+vs
if uint32(e)<uint32(ex){goto dd
}
Fo= *_i64(a,uint32(kB+b)+2)
xW= -3523014627193847808
gE=2
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(Fo*xW)>>(uint(db)%64)))<<(uint(gE)%32)))=kB+gE
vV=ex-gE
Fp= *_i64(a,uint32(vV))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(Fp*xW)>>(uint(db)%64)))<<(uint(gE)%32)))=vV-b
if gB==0{goto de
}
kJ=vU
kK=ex
kL=gA
kM=gB
vW=kJ
A=kK
gF=kL
cN=kM
df:Ck= *_i32(a,uint32(A))
Cl= *_i32(a,uint32(A-cN))
if Ck!=Cl{goto dg
}
ey=A+4
kN=0-cN
vX=ey+kN
if uint32(gs)<=uint32(ey){goto dh
}
vY= *_i32(a,uint32(vX))
vZ= *_i32(a,uint32(ey))
if vY!=vZ{goto di
}
v0=A+8
ez=0
dj:v1=ez+v0
if uint32(gs)<=uint32(v1){goto dk
}
v2=ez+4
v3= *_i32(a,uint32(ez+(v0+kN)))
v4= *_i32(a,uint32(v1))
if v3==v4{ez=v2
goto dj
}
gG=int32(uint32(base.I32_ctz(v4^v3))>>3)+v2
J:Fq= *_i64(a,uint32(A))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(Fq*-3523014627193847808)>>(uint(db)%64)))<<2))=A-b
if uint32(A)<=uint32(eq){goto dl
}
cQ=vW
dm:kP=A+gG+4
v9=1
*_i32(a,uint32(cQ))=v9
Cr=0
*_u16(a,uint32(cQ)+4)=uint16(Cr)
wa=gG+v9
if 65536<=uint32(wa){goto dn
}
do: *_u16(a,uint32(cQ)+6)=uint16(wa)
wb=cQ+8
*_i32(a,uint32(l1)+4)=wb
if uint32(kP)<=uint32(e){kJ=wb
kK=kP
kL=cN
kM=gF
vW=kJ
A=kK
gF=kL
cN=kM
goto df
}
aY=kP
eB=cN
eC=gF
k:wc=l+aY
wd=wc+1
if uint32(wd)<uint32(e){u=aY
cB=aY
uM=wd
cC=eB
ki=eC
uN=wc
goto cN
}
i=aY
g=eB
h=eC
goto a
dp:if uint32(e)<=uint32(n){i=l3
g=j
h=k
goto a
}
tg=1
ed=d-32
th=d-tg
gc=d-3
Bd= *_i32(a,uint32(l0)+192)
da=base.I64_extend_i32_u(64-Bd)
t=l3
cl=E
ti=n
cm=j
jK=k
tj=af
dq:EJ= *_i64(a,uint32(cl))
tk=base.I32_wrap_i64(int64(uint64(EJ*-3523014627193167104)>>(uint(da)%64)))
Be= *_i32(a,uint32(c+tk<<2))
EK= *_i64(a,uint32(cl)+1)
jL=Be
jM=cl
jN=ti
jO=cl+1
jP=tk
jQ=l
ls=EK
jR=tj
jS=cl+128
ee=jL
gd=jM
ge=jN
aP=jO
tl=jP
cn=jQ
xT=ls
ak=jR
gf=jS
dr:jT=ak+(0-cm)
Bf= *_i32(a,uint32(jT))
jU=gd-b
*_i32(a,uint32(c+tl<<2))=jU
jV=base.I32_wrap_i64(int64(uint64(xT*-3523014627193167104)>>(uint(da)%64)))
if cm!=0{goto ds
}
dt:Bh= *_i32(a,uint32(gd))
if uint32(ee)<uint32(f){goto du
}
tm=ee+b
dv:Bi= *_i32(a,uint32(tm))
if Bh!=Bi{goto K
}
if uint32(ee)<uint32(f){goto K
}
tp=ee
tq=gd
tr=jV
ts=aP
tt=jU
dw: *_i32(a,uint32(c+tr<<2))=ts-b
gg=tp
cp=tq
tu=tt
dx:jY=gg+b
tv=cp-jY
jZ=4
if uint32(gg)<=uint32(f){gh=jY
gi=cp
gj=jZ
goto l
}
if uint32(cp)<=uint32(t){gh=jY
gi=cp
gj=jZ
goto l
}
ef=cp-1
eg=gg+(b-tg)
j0=jZ
dy:Bm=int32(*_u8(a,uint32(ef)))
Bn=int32(*_u8(a,uint32(eg)))
if Bm!=Bn{goto dz
}
j1=1
tw=eg-j1
tx=ef-j1
ty=j0+j1
if uint32(t)<uint32(ef){goto dA
}
dB:tz=1
gh=tw+tz
gi=tx+tz
gj=ty
l:j2=gh
V=gi
cq=gj
gk=tv
gl=cm
j3=tu
tK=tv+3
dC:tL=j2+cq
gm=V+cq
if uint32(gc)<=uint32(gm){goto dD
}
tM= *_i32(a,uint32(tL))
tN= *_i32(a,uint32(gm))
if tM!=tN{goto dE
}
tO=V+cq
tP=4
tQ=j2+cq
cr=0
dF:tR=tO+tP+cr
if uint32(gc)<=uint32(tR){goto dG
}
tS=cr+4
tT= *_i32(a,uint32(cr+(tQ+tP)))
tU= *_i32(a,uint32(tR))
if tT==tU{cr=tS
goto dF
}
j5=int32(uint32(base.I32_ctz(tU^tT))>>3)+tS
L:aQ=V-t
tY=j5+cq
aR= *_i32(a,uint32(l1)+12)
if uint32(V)<=uint32(ed){goto dH
}
if uint32(t)<=uint32(ed){goto dI
}
cw=t
j6=aR
dJ:if uint32(V)<=uint32(cw){goto m
}
t9=(V-cw)&7
if t9==0{goto dK
}
j7=j6
j8=cw
ua=t9
dL:Bt=int32(*_u8(a,uint32(j8)))
*_u8(a,uint32(j7))=uint8(Bt)
j9=1
ub=j7+j9
uc=j8+j9
ud=ua-j9
if ud!=0{j7=ub
j8=uc
ua=ud
goto dL
}
ue=ub
uf=uc
dM:if 4294967288<uint32(cw-V){goto m
}
W=ue
X=uf
dN:Bu=int32(*_u8(a,uint32(X)))
*_u8(a,uint32(W))=uint8(Bu)
ug=1
Bv=int32(*_u8(a,uint32(X+ug)))
*_u8(a,uint32(W+ug))=uint8(Bv)
uh=2
Bw=int32(*_u8(a,uint32(X+uh)))
*_u8(a,uint32(W+uh))=uint8(Bw)
ui=3
Bx=int32(*_u8(a,uint32(X+ui)))
*_u8(a,uint32(W+ui))=uint8(Bx)
uj=4
By=int32(*_u8(a,uint32(X+uj)))
*_u8(a,uint32(W+uj))=uint8(By)
uk=5
Bz=int32(*_u8(a,uint32(X+uk)))
*_u8(a,uint32(W+uk))=uint8(Bz)
ul=6
BA=int32(*_u8(a,uint32(X+ul)))
*_u8(a,uint32(W+ul))=uint8(BA)
um=7
BB=int32(*_u8(a,uint32(X+um)))
*_u8(a,uint32(W+um))=uint8(BB)
un=8
uo=X+un
if uo!=V{W=W+un
X=uo
goto dN
}
m:BC= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=BC+aQ
ka= *_i32(a,uint32(l1)+4)
if uint32(aQ)<65536{aS=ka
goto M
}
*_i32(a,uint32(l1)+36)=1
BD= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(ka-BD)>>3
aS=ka
M: *_i32(a,uint32(aS))=tK
*_u16(a,uint32(aS)+4)=uint16(aQ)
up=tY-3
if 65536<=uint32(up){goto dO
}
dP: *_u16(a,uint32(aS)+6)=uint16(up)
uq=aS+8
*_i32(a,uint32(l1)+4)=uq
ek=V+tY
if uint32(e)<uint32(ek){goto dQ
}
E1= *_i64(a,uint32(j3+b)+2)
xU= -3523014627193167104
gp=2
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(E1*xU)>>(uint(da)%64)))<<(uint(gp)%32)))=j3+gp
ur=ek-gp
E2= *_i64(a,uint32(ur))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(E2*xU)>>(uint(da)%64)))<<(uint(gp)%32)))=ur-b
if gl==0{goto dR
}
kb=uq
kc=ek
kd=gk
ke=gl
us=kb
z=kc
gq=kd
cx=ke
dS:BH= *_i32(a,uint32(z))
BI= *_i32(a,uint32(z-cx))
if BH!=BI{goto dT
}
el=z+4
kf=0-cx
ut=el+kf
if uint32(gc)<=uint32(el){goto dU
}
uu= *_i32(a,uint32(ut))
uv= *_i32(a,uint32(el))
if uu!=uv{goto dV
}
uw=z+8
em=0
dW:ux=em+uw
if uint32(gc)<=uint32(ux){goto dX
}
uy=em+4
uz= *_i32(a,uint32(em+(uw+kf)))
uA= *_i32(a,uint32(ux))
if uz==uA{em=uy
goto dW
}
gr=int32(uint32(base.I32_ctz(uA^uz))>>3)+uy
N:E3= *_i64(a,uint32(z))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(E3*-3523014627193167104)>>(uint(da)%64)))<<2))=z-b
if uint32(z)<=uint32(ed){goto dY
}
cA=us
dZ:kh=z+gr+4
uF=1
*_i32(a,uint32(cA))=uF
BO=0
*_u16(a,uint32(cA)+4)=uint16(BO)
uG=gr+uF
if 65536<=uint32(uG){goto d0
}
d1: *_u16(a,uint32(cA)+6)=uint16(uG)
uH=cA+8
*_i32(a,uint32(l1)+4)=uH
if uint32(kh)<=uint32(e){kb=uH
kc=kh
kd=cx
ke=gq
us=kb
z=kc
gq=kd
cx=ke
goto dS
}
aT=kh
eo=cx
ep=gq
n:uI=l+aT
uJ=uI+1
if uint32(uJ)<uint32(e){t=aT
cl=aT
ti=uJ
cm=eo
jK=ep
tj=uI
goto dq
}
i=aT
g=eo
h=ep
goto a
bm:switch lF-5{case 0:goto b9
case 1:goto cM
case 2:goto dp
default:}
if uint32(e)<=uint32(n){i=l3
g=j
h=k
goto a
}
lG=1
lH=32
de=d-lH
lI=d-lG
eR=d-3
x1= *_i32(a,uint32(l0)+192)
a5=lH-x1
o=l3
a6=E
lJ=n
a7=j
gX=k
lK=af
d2:x2= *_i32(a,uint32(a6))
lL=int32(uint32(x2*-1640531535)>>(uint(a5)%32))
x3= *_i32(a,uint32(c+lL<<2))
x4= *_i32(a,uint32(a6)+1)
gY=x3
gZ=a6
g0=lJ
g1=a6+1
g2=lL
g3=l
g4=lK
g5=x4
g6=a6+128
df=gY
eS=gZ
eT=g0
aq=g1
lM=g2
a8=g3
ag=g4
lN=g5
eU=g6
d3:g7=ag+(0-a7)
x5= *_i32(a,uint32(g7))
g8=eS-b
*_i32(a,uint32(c+lM<<2))=g8
g9=int32(uint32(lN*-1640531535)>>(uint(a5)%32))
lO= *_i32(a,uint32(ag))
if x5==lO{goto d4
}
lP=0
d5:if lP==0{goto d6
}
mb=1
mc=int32(*_u8(a,uint32(g7-mb)))
md=int32(*_u8(a,uint32(ag-mb)))
*_i32(a,uint32(c+g9<<2))=aq-b
me=base.B2i32(mc==md)
if mc==md{goto d7
}
mf=4
d8:hg=g7-me
F=ag-me
bb=mf
eZ=a7
e0=gX
hh=g8
mk=1
d9:ml=hg+bb
e1=F+bb
if uint32(eR)<=uint32(e1){goto ea
}
mm= *_i32(a,uint32(ml))
mn= *_i32(a,uint32(e1))
if mm!=mn{goto eb
}
mo=F+bb
mp=4
mq=hg+bb
bc=0
ec:mr=mo+mp+bc
if uint32(eR)<=uint32(mr){goto ed
}
ms=bc+4
mt= *_i32(a,uint32(bc+(mq+mp)))
mu= *_i32(a,uint32(mr))
if mt==mu{bc=ms
goto ec
}
hj=int32(uint32(base.I32_ctz(mu^mt))>>3)+ms
O:ar=F-o
my=hj+bb
as= *_i32(a,uint32(l1)+12)
if uint32(F)<=uint32(de){goto ee
}
if uint32(o)<=uint32(de){goto ef
}
bh=o
hk=as
eg:if uint32(F)<=uint32(bh){goto o
}
mJ=(F-bh)&7
if mJ==0{goto eh
}
hl=hk
hm=bh
mK=mJ
ei:yk=int32(*_u8(a,uint32(hm)))
*_u8(a,uint32(hl))=uint8(yk)
hn=1
mL=hl+hn
mM=hm+hn
mN=mK-hn
if mN!=0{hl=mL
hm=mM
mK=mN
goto ei
}
mO=mL
mP=mM
ej:if 4294967288<uint32(bh-F){goto o
}
G=mO
H=mP
ek:yl=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(G))=uint8(yl)
mQ=1
ym=int32(*_u8(a,uint32(H+mQ)))
*_u8(a,uint32(G+mQ))=uint8(ym)
mR=2
yn=int32(*_u8(a,uint32(H+mR)))
*_u8(a,uint32(G+mR))=uint8(yn)
mS=3
yo=int32(*_u8(a,uint32(H+mS)))
*_u8(a,uint32(G+mS))=uint8(yo)
mT=4
yp=int32(*_u8(a,uint32(H+mT)))
*_u8(a,uint32(G+mT))=uint8(yp)
mU=5
yq=int32(*_u8(a,uint32(H+mU)))
*_u8(a,uint32(G+mU))=uint8(yq)
mV=6
yr=int32(*_u8(a,uint32(H+mV)))
*_u8(a,uint32(G+mV))=uint8(yr)
mW=7
ys=int32(*_u8(a,uint32(H+mW)))
*_u8(a,uint32(G+mW))=uint8(ys)
mX=8
mY=H+mX
if mY!=F{G=G+mX
H=mY
goto ek
}
o:yt= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=yt+ar
ho= *_i32(a,uint32(l1)+4)
if uint32(ar)<65536{at=ho
goto P
}
*_i32(a,uint32(l1)+36)=1
yu= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(ho-yu)>>3
at=ho
P: *_i32(a,uint32(at))=mk
*_u16(a,uint32(at)+4)=uint16(ar)
mZ=my-3
if 65536<=uint32(mZ){goto el
}
em: *_u16(a,uint32(at)+6)=uint16(mZ)
m0=at+8
*_i32(a,uint32(l1)+4)=m0
dl=F+my
if uint32(e)<uint32(dl){goto en
}
yy= *_i32(a,uint32(hh+b)+2)
m1= -1640531535
e3=2
*_i32(a,uint32(c+int32(uint32(yy*m1)>>(uint(a5)%32))<<(uint(e3)%32)))=hh+e3
m2=dl-e3
yz= *_i32(a,uint32(m2))
*_i32(a,uint32(c+int32(uint32(yz*m1)>>(uint(a5)%32))<<(uint(e3)%32)))=m2-b
if e0==0{goto eo
}
hp=m0
hq=dl
hr=eZ
hs=e0
m3=hp
C=hq
e4=hr
bi=hs
ep:m4= *_i32(a,uint32(C))
yA= *_i32(a,uint32(C-bi))
if m4!=yA{goto eq
}
dm=C+4
ht=0-bi
m5=dm+ht
if uint32(eR)<=uint32(dm){goto er
}
m6= *_i32(a,uint32(m5))
m7= *_i32(a,uint32(dm))
if m6!=m7{goto es
}
m8=C+8
dn=0
et:m9=dn+m8
if uint32(eR)<=uint32(m9){goto eu
}
na=dn+4
nb= *_i32(a,uint32(dn+(m8+ht)))
nc= *_i32(a,uint32(m9))
if nb==nc{dn=na
goto et
}
e5=int32(uint32(base.I32_ctz(nc^nb))>>3)+na
Q: *_i32(a,uint32(c+int32(uint32(m4*-1640531535)>>(uint(a5)%32))<<2))=C-b
if uint32(C)<=uint32(de){goto ev
}
bl=m3
ew:hv=C+e5+4
nh=1
*_i32(a,uint32(bl))=nh
yG=0
*_u16(a,uint32(bl)+4)=uint16(yG)
ni=e5+nh
if 65536<=uint32(ni){goto ex
}
ey: *_u16(a,uint32(bl)+6)=uint16(ni)
nj=bl+8
*_i32(a,uint32(l1)+4)=nj
if uint32(hv)<=uint32(e){hp=nj
hq=hv
hr=bi
hs=e4
m3=hp
C=hq
e4=hr
bi=hs
goto ep
}
au=hv
dp=bi
dq=e4
p:nk=l+au
nl=nk+1
if uint32(nl)<uint32(e){o=au
a6=au
lJ=nl
a7=dp
gX=dq
lK=nk
goto d2
}
i=au
g=dp
h=dq
goto a
b:hg=eW
F=eX
bb=eY
eZ=l5
e0=a7
hh=lZ
mk=l5+3
goto d9
ez:mj=1
eW=dh+mj
eX=dg+mj
eY=he
goto b
R:mi=a8+eT
ye= *_i32(a,uint32(c+hb<<2))
yf= *_i32(a,uint32(eT))
if uint32(mi)<uint32(e){gY=ye
gZ=ag
g0=mi
g1=eT
g2=hb
g3=mh
g4=ma
g5=yf
g6=mg
df=gY
eS=gZ
eT=g0
aq=g1
lM=g2
a8=g3
ag=g4
lN=g5
eU=g6
goto d3
}
i=o
g=a7
h=gX
goto a
eA:mg=eU+128
mh=a8+1
goto R
d4:lP=a7
goto d5
d6:x6= *_i32(a,uint32(eS))
if uint32(df)<uint32(f){goto eB
}
lQ=df+b
eC:x7= *_i32(a,uint32(lQ))
if x6==x7{goto eD
}
lR=lO
eE:lS=c+g9<<2
a9= *_i32(a,uint32(lS))
ha=aq-b
*_i32(a,uint32(lS))=ha
hb=int32(uint32(lR*-1640531535)>>(uint(a5)%32))
x9= *_i32(a,uint32(aq))
ya=base.B2i32(uint32(a9)<uint32(f))
if uint32(a9)<uint32(f){goto eF
}
lT=a9+b
eG:yb= *_i32(a,uint32(lT))
if x9!=yb{goto S
}
if uint32(a9)<uint32(f){goto S
}
if 5<=uint32(a8){eV=a9
ba=aq
lZ=ha
goto eH
}
lU=a9
lV=aq
lW=hb
lX=ag
lY=ha
eI: *_i32(a,uint32(c+lW<<2))=lX-b
eV=lU
ba=lV
lZ=lY
eH:hc=eV+b
l5=ba-hc
hd=4
if uint32(eV)<=uint32(f){eW=hc
eX=ba
eY=hd
goto b
}
if uint32(ba)<=uint32(o){eW=hc
eX=ba
eY=hd
goto b
}
dg=ba-1
dh=eV+(b-lG)
he=hd
eJ:yc=int32(*_u8(a,uint32(dg)))
yd=int32(*_u8(a,uint32(dh)))
if yc!=yd{goto ez
}
hf=1
l6=dh-hf
l7=dg-hf
l8=he+hf
if uint32(o)<uint32(dg){goto eK
}
eL:l9=1
eW=l6+l9
eX=l7+l9
eY=l8
goto b
S:ma=ag+a8
if uint32(eU)<=uint32(ma){goto eA
}
mg=eU
mh=a8
goto R
eB:lQ=24034244
goto eC
eD:if!(uint32(f)<=uint32(df)){x8= *_i32(a,uint32(ag))
lR=x8
goto eE
}
lU=df
lV=eS
lW=g9
lX=aq
lY=g8
goto eI
eF:lT=24034244
goto eG
eK:if uint32(ae)<uint32(dh){dg=l7
dh=l6
he=l8
goto eJ
}
goto eL
d7:mf=5
goto d8
eb:hj=int32(uint32(base.I32_ctz(mm^mn))>>3)
goto O
T:if uint32(lI)<=uint32(bd){hi=di
be=bd
goto U
}
yg=int32(*_u16(a,uint32(di)))
yh=int32(*_u16(a,uint32(bd)))
if yg!=yh{hi=di
be=bd
goto U
}
mw=2
hi=di+mw
be=bd+mw
U:if uint32(be)<uint32(d){goto eM
}
mx=be
eN:hj=mx-e1
goto O
ea:di=ml
bd=e1
goto T
ed:mv=4
di=bc+mq+mv
bd=bc+mo+mv
goto T
eM:yi=int32(*_u8(a,uint32(hi)))
yj=int32(*_u8(a,uint32(be)))
mx=be+base.B2i32(yi==yj)
goto eN
V:yv= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=yv+ar
yw= *_i32(a,uint32(l1)+4)
at=yw
goto P
ee:C6= *_i64(a,uint32(o))
C7= *_i64(a,uint32(o)+8)
*_i64(a,uint32(as)+8)=C7
*_i64(a,uint32(as))=C6
if uint32(ar)<17{goto V
}
C8= *_i64(a,uint32(o)+16)
e2= *_i32(a,uint32(l1)+12)
C9= *_i64(a,uint32(o)+24)
*_i64(a,uint32(e2)+24)=C9
*_i64(a,uint32(e2)+16)=C8
if uint32(ar)<33{goto V
}
bf=e2+32
dj=o+48
eO:mz=16
mA=dj-mz
Da= *_i64(a,uint32(mA))
Db= *_i64(a,uint32(mA)+8)
*_i64(a,uint32(bf)+8)=Db
*_i64(a,uint32(bf))=Da
Dc= *_i64(a,uint32(dj))
Dd= *_i64(a,uint32(dj)+8)
*_i64(a,uint32(bf+24))=Dd
*_i64(a,uint32(bf+mz))=Dc
mB=32
mC=bf+mB
if uint32(mC)<uint32(ar+e2){bf=mC
dj=dj+mB
goto eO
}
goto o
ef:De= *_i64(a,uint32(o))
Df= *_i64(a,uint32(o)+8)
*_i64(a,uint32(as)+8)=Df
*_i64(a,uint32(as))=De
mD=de-o
mE=as+mD
if 17<=uint32(mD){goto eP
}
eQ:bh=de
hk=mE
goto eg
eP:bg=as+16
dk=o+32
eR:mF=16
mG=dk-mF
Dg= *_i64(a,uint32(mG))
Dh= *_i64(a,uint32(mG)+8)
*_i64(a,uint32(bg)+8)=Dh
*_i64(a,uint32(bg))=Dg
Di= *_i64(a,uint32(dk))
Dj= *_i64(a,uint32(dk)+8)
*_i64(a,uint32(bg+24))=Dj
*_i64(a,uint32(bg+mF))=Di
mH=32
mI=bg+mH
if uint32(mI)<uint32(mE){bg=mI
dk=dk+mH
goto eR
}
goto eQ
eh:mO=hk
mP=bh
goto ej
el: *_i32(a,uint32(l1)+36)=2
yx= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(at-yx)>>3
goto em
en:au=dl
dp=eZ
dq=e0
goto p
eo:au=dl
dp=eZ
dq=0
goto p
eq:au=C
dp=e4
dq=bi
goto p
es:e5=int32(uint32(base.I32_ctz(m6^m7))>>3)
goto Q
W:if uint32(lI)<=uint32(bj){bk=bj
hu=do
goto X
}
yB=int32(*_u16(a,uint32(do)))
yC=int32(*_u16(a,uint32(bj)))
if yB!=yC{bk=bj
hu=do
goto X
}
ne=2
bk=bj+ne
hu=do+ne
X:if uint32(bk)<uint32(d){goto eS
}
nf=bk
eT:e5=nf-dm
goto Q
er:bj=dm
do=m5
goto W
eu:nd=C+dn+8
bj=nd
do=nd+ht
goto W
eS:yD=int32(*_u8(a,uint32(hu)))
yE=int32(*_u8(a,uint32(bk)))
nf=bk+base.B2i32(yD==yE)
goto eT
ev:Dk= *_i64(a,uint32(C))
ng= *_i32(a,uint32(l1)+12)
Dl= *_i64(a,uint32(C)+8)
*_i64(a,uint32(ng)+8)=Dl
*_i64(a,uint32(ng))=Dk
yF= *_i32(a,uint32(l1)+4)
bl=yF
goto ew
ex: *_i32(a,uint32(l1)+36)=2
yH= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bl-yH)>>3
goto ey
bn:if uint32(e)<=uint32(n){i=l3
g=j
h=k
goto a
}
rO=1
d1=d-32
rP=d-rO
fV=d-3
AB= *_i32(a,uint32(l0)+192)
c9=base.I64_extend_i32_u(64-AB)
s=l3
b6=E
rQ=n
b7=j
jc=k
rR=af
eU:Em= *_i64(a,uint32(b6))
rS=base.I32_wrap_i64(int64(uint64(Em*-3523014627271114752)>>(uint(c9)%64)))
AC= *_i32(a,uint32(c+rS<<2))
En= *_i64(a,uint32(b6)+1)
jd=rS
je=b6
jf=rQ
jg=b6+1
jh=AC
ji=l
lr=En
jj=rR
jk=b6+128
rT=jd
fW=je
fX=jf
aK=jg
fY=jh
b8=ji
xR=lr
aj=jj
fZ=jk
eV:jl=aj+(0-b7)
AD= *_i32(a,uint32(jl))
jm=fW-b
*_i32(a,uint32(c+rT<<2))=jm
jn=base.I32_wrap_i64(int64(uint64(xR*-3523014627271114752)>>(uint(c9)%64)))
if b7!=0{goto eW
}
eX:if uint32(fY)<uint32(f){goto Y
}
AF= *_i32(a,uint32(fW))
AG= *_i32(a,uint32(fY+b))
if AF!=AG{goto Y
}
rV=jn
rW=fW
rX=fY
rY=aK
rZ=jm
eY: *_i32(a,uint32(c+rV<<2))=rY-b
b9=rW
f1=rX
r0=rZ
eZ:jq=f1+b
r1=b9-jq
jr=4
if uint32(f1)<=uint32(f){f2=jr
f3=jq
f4=b9
goto q
}
if uint32(b9)<=uint32(s){f2=jr
f3=jq
f4=b9
goto q
}
js=jr
d2=b9-1
d3=f1+(b-rO)
e0:AJ=int32(*_u8(a,uint32(d2)))
AK=int32(*_u8(a,uint32(d3)))
if AJ!=AK{goto e1
}
jt=1
r2=d3-jt
r3=d2-jt
r4=js+jt
if uint32(s)<uint32(d2){goto e2
}
e3:r5=1
f2=r4
f3=r2+r5
f4=r3+r5
q:ca=f2
ju=f3
S=f4
f5=r1
f6=b7
jv=r0
sg=r1+3
e4:sh=ca+ju
f7=ca+S
if uint32(fV)<=uint32(f7){goto e5
}
si= *_i32(a,uint32(sh))
sj= *_i32(a,uint32(f7))
if si!=sj{goto e6
}
sk=ca+S
sl=4
sm=ca+ju
cb=0
e7:sn=cb+(sk+sl)
if uint32(fV)<=uint32(sn){goto e8
}
so=cb+4
sp= *_i32(a,uint32(cb+(sm+sl)))
sq= *_i32(a,uint32(sn))
if sp==sq{cb=so
goto e7
}
jx=int32(uint32(base.I32_ctz(sq^sp))>>3)+so
Z:aL=S-s
su=ca+jx
aM= *_i32(a,uint32(l1)+12)
if uint32(S)<=uint32(d1){goto e9
}
if uint32(s)<=uint32(d1){goto fa
}
cg=s
jy=aM
fb:if uint32(S)<=uint32(cg){goto r
}
sF=(S-cg)&7
if sF==0{goto fc
}
jz=jy
jA=cg
sG=sF
fd:AQ=int32(*_u8(a,uint32(jA)))
*_u8(a,uint32(jz))=uint8(AQ)
jB=1
sH=jz+jB
sI=jA+jB
sJ=sG-jB
if sJ!=0{jz=sH
jA=sI
sG=sJ
goto fd
}
sK=sH
sL=sI
fe:if 4294967288<uint32(cg-S){goto r
}
T=sK
U=sL
ff:AR=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(T))=uint8(AR)
sM=1
AS=int32(*_u8(a,uint32(U+sM)))
*_u8(a,uint32(T+sM))=uint8(AS)
sN=2
AT=int32(*_u8(a,uint32(U+sN)))
*_u8(a,uint32(T+sN))=uint8(AT)
sO=3
AU=int32(*_u8(a,uint32(U+sO)))
*_u8(a,uint32(T+sO))=uint8(AU)
sP=4
AV=int32(*_u8(a,uint32(U+sP)))
*_u8(a,uint32(T+sP))=uint8(AV)
sQ=5
AW=int32(*_u8(a,uint32(U+sQ)))
*_u8(a,uint32(T+sQ))=uint8(AW)
sR=6
AX=int32(*_u8(a,uint32(U+sR)))
*_u8(a,uint32(T+sR))=uint8(AX)
sS=7
AY=int32(*_u8(a,uint32(U+sS)))
*_u8(a,uint32(T+sS))=uint8(AY)
sT=8
sU=U+sT
if sU!=S{T=T+sT
U=sU
goto ff
}
r:AZ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=AZ+aL
jC= *_i32(a,uint32(l1)+4)
if uint32(aL)<65536{aN=jC
goto aa
}
*_i32(a,uint32(l1)+36)=1
A0= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(jC-A0)>>3
aN=jC
aa: *_i32(a,uint32(aN))=sg
*_u16(a,uint32(aN)+4)=uint16(aL)
sV=su-3
if 65536<=uint32(sV){goto fg
}
fh: *_u16(a,uint32(aN)+6)=uint16(sV)
sW=aN+8
*_i32(a,uint32(l1)+4)=sW
d7=S+su
if uint32(e)<uint32(d7){goto fi
}
EE= *_i64(a,uint32(jv+b)+2)
xS= -3523014627271114752
f9=2
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(EE*xS)>>(uint(c9)%64)))<<(uint(f9)%32)))=jv+f9
sX=d7-f9
EF= *_i64(a,uint32(sX))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(EF*xS)>>(uint(c9)%64)))<<(uint(f9)%32)))=sX-b
if f6==0{goto fj
}
jD=sW
jE=d7
jF=f5
jG=f6
sY=jD
y=jE
ga=jF
ch=jG
fk:A4= *_i32(a,uint32(y))
A5= *_i32(a,uint32(y-ch))
if A4!=A5{goto fl
}
d8=y+4
jH=0-ch
sZ=d8+jH
if uint32(fV)<=uint32(d8){goto fm
}
s0= *_i32(a,uint32(sZ))
s1= *_i32(a,uint32(d8))
if s0!=s1{goto fn
}
s2=y+8
d9=0
fo:s3=d9+s2
if uint32(fV)<=uint32(s3){goto fp
}
s4=d9+4
s5= *_i32(a,uint32(d9+(s2+jH)))
s6= *_i32(a,uint32(s3))
if s5==s6{d9=s4
goto fo
}
gb=int32(uint32(base.I32_ctz(s6^s5))>>3)+s4
ab:EG= *_i64(a,uint32(y))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(EG*-3523014627271114752)>>(uint(c9)%64)))<<2))=y-b
if uint32(y)<=uint32(d1){goto fq
}
ck=sY
fr:jJ=y+gb+4
tb=1
*_i32(a,uint32(ck))=tb
Bb=0
*_u16(a,uint32(ck)+4)=uint16(Bb)
tc=gb+tb
if 65536<=uint32(tc){goto fs
}
ft: *_u16(a,uint32(ck)+6)=uint16(tc)
td=ck+8
*_i32(a,uint32(l1)+4)=td
if uint32(jJ)<=uint32(e){jD=td
jE=jJ
jF=ch
jG=ga
sY=jD
y=jE
ga=jF
ch=jG
goto fk
}
aO=jJ
eb=ch
ec=ga
s:te=l+aO
tf=te+1
if uint32(tf)<uint32(e){s=aO
b6=aO
rQ=tf
b7=eb
jc=ec
rR=te
goto eU
}
i=aO
g=eb
h=ec
goto a
bo:if uint32(e)<=uint32(n){i=l3
g=j
h=k
goto a
}
qm=1
dP=d-32
qn=d-qm
fE=d-3
zZ= *_i32(a,uint32(l0)+192)
c8=base.I64_extend_i32_u(64-zZ)
r=l3
bR=E
qo=n
bS=j
iE=k
qp=af
fu:DZ= *_i64(a,uint32(bR))
qq=base.I32_wrap_i64(int64(uint64(DZ*-3523014627193847808)>>(uint(c8)%64)))
z0= *_i32(a,uint32(c+qq<<2))
D0= *_i64(a,uint32(bR)+1)
iF=qq
iG=bR
iH=qo
iI=bR+1
iJ=z0
iK=l
lq=D0
iL=qp
iM=bR+128
qr=iF
fF=iG
fG=iH
aF=iI
fH=iJ
bT=iK
xP=lq
ai=iL
fI=iM
fv:iN=ai+(0-bS)
z1= *_i32(a,uint32(iN))
iO=fF-b
*_i32(a,uint32(c+qr<<2))=iO
iP=base.I32_wrap_i64(int64(uint64(xP*-3523014627193847808)>>(uint(c8)%64)))
if bS!=0{goto fw
}
fx:if uint32(fH)<uint32(f){goto ac
}
z3= *_i32(a,uint32(fF))
z4= *_i32(a,uint32(fH+b))
if z3!=z4{goto ac
}
qt=iP
qu=fF
qv=fH
qw=aF
qx=iO
fy: *_i32(a,uint32(c+qt<<2))=qw-b
bU=qu
fK=qv
qy=qx
fz:iS=fK+b
qz=bU-iS
iT=4
if uint32(fK)<=uint32(f){fL=iT
fM=iS
fN=bU
goto t
}
if uint32(bU)<=uint32(r){fL=iT
fM=iS
fN=bU
goto t
}
iU=iT
dQ=bU-1
dR=fK+(b-qm)
fA:z7=int32(*_u8(a,uint32(dQ)))
z8=int32(*_u8(a,uint32(dR)))
if z7!=z8{goto fB
}
iV=1
qA=dR-iV
qB=dQ-iV
qC=iU+iV
if uint32(r)<uint32(dQ){goto fC
}
fD:qD=1
fL=qC
fM=qA+qD
fN=qB+qD
t:bV=fL
iW=fM
P=fN
fO=qz
fP=bS
iX=qy
qO=qz+3
fE:qP=bV+iW
fQ=bV+P
if uint32(fE)<=uint32(fQ){goto fF
}
qQ= *_i32(a,uint32(qP))
qR= *_i32(a,uint32(fQ))
if qQ!=qR{goto fG
}
qS=bV+P
qT=4
qU=bV+iW
bW=0
fH:qV=bW+(qS+qT)
if uint32(fE)<=uint32(qV){goto fI
}
qW=bW+4
qX= *_i32(a,uint32(bW+(qU+qT)))
qY= *_i32(a,uint32(qV))
if qX==qY{bW=qW
goto fH
}
iZ=int32(uint32(base.I32_ctz(qY^qX))>>3)+qW
ad:aG=P-r
q2=bV+iZ
aH= *_i32(a,uint32(l1)+12)
if uint32(P)<=uint32(dP){goto fJ
}
if uint32(r)<=uint32(dP){goto fK
}
b1=r
i0=aH
fL:if uint32(P)<=uint32(b1){goto u
}
rd=(P-b1)&7
if rd==0{goto fM
}
i1=i0
i2=b1
re=rd
fN:Ae=int32(*_u8(a,uint32(i2)))
*_u8(a,uint32(i1))=uint8(Ae)
i3=1
rf=i1+i3
rg=i2+i3
rh=re-i3
if rh!=0{i1=rf
i2=rg
re=rh
goto fN
}
ri=rf
rj=rg
fO:if 4294967288<uint32(b1-P){goto u
}
Q=ri
R=rj
fP:Af=int32(*_u8(a,uint32(R)))
*_u8(a,uint32(Q))=uint8(Af)
rk=1
Ag=int32(*_u8(a,uint32(R+rk)))
*_u8(a,uint32(Q+rk))=uint8(Ag)
rl=2
Ah=int32(*_u8(a,uint32(R+rl)))
*_u8(a,uint32(Q+rl))=uint8(Ah)
rm=3
Ai=int32(*_u8(a,uint32(R+rm)))
*_u8(a,uint32(Q+rm))=uint8(Ai)
rn=4
Aj=int32(*_u8(a,uint32(R+rn)))
*_u8(a,uint32(Q+rn))=uint8(Aj)
ro=5
Ak=int32(*_u8(a,uint32(R+ro)))
*_u8(a,uint32(Q+ro))=uint8(Ak)
rp=6
Al=int32(*_u8(a,uint32(R+rp)))
*_u8(a,uint32(Q+rp))=uint8(Al)
rq=7
Am=int32(*_u8(a,uint32(R+rq)))
*_u8(a,uint32(Q+rq))=uint8(Am)
rr=8
rs=R+rr
if rs!=P{Q=Q+rr
R=rs
goto fP
}
u:An= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=An+aG
i4= *_i32(a,uint32(l1)+4)
if uint32(aG)<65536{aI=i4
goto ae
}
*_i32(a,uint32(l1)+36)=1
Ao= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(i4-Ao)>>3
aI=i4
ae: *_i32(a,uint32(aI))=qO
*_u16(a,uint32(aI)+4)=uint16(aG)
rt=q2-3
if 65536<=uint32(rt){goto fQ
}
fR: *_u16(a,uint32(aI)+6)=uint16(rt)
ru=aI+8
*_i32(a,uint32(l1)+4)=ru
dV=P+q2
if uint32(e)<uint32(dV){goto fS
}
Eh= *_i64(a,uint32(iX+b)+2)
xQ= -3523014627193847808
fS=2
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(Eh*xQ)>>(uint(c8)%64)))<<(uint(fS)%32)))=iX+fS
rv=dV-fS
Ei= *_i64(a,uint32(rv))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(Ei*xQ)>>(uint(c8)%64)))<<(uint(fS)%32)))=rv-b
if fP==0{goto fT
}
i5=ru
i6=dV
i7=fO
i8=fP
rw=i5
x=i6
fT=i7
b2=i8
fU:As= *_i32(a,uint32(x))
At= *_i32(a,uint32(x-b2))
if As!=At{goto fV
}
dW=x+4
i9=0-b2
rx=dW+i9
if uint32(fE)<=uint32(dW){goto fW
}
ry= *_i32(a,uint32(rx))
rz= *_i32(a,uint32(dW))
if ry!=rz{goto fX
}
rA=x+8
dX=0
fY:rB=dX+rA
if uint32(fE)<=uint32(rB){goto fZ
}
rC=dX+4
rD= *_i32(a,uint32(dX+(rA+i9)))
rE= *_i32(a,uint32(rB))
if rD==rE{dX=rC
goto fY
}
fU=int32(uint32(base.I32_ctz(rE^rD))>>3)+rC
af:Ej= *_i64(a,uint32(x))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(Ej*-3523014627193847808)>>(uint(c8)%64)))<<2))=x-b
if uint32(x)<=uint32(dP){goto f0
}
b5=rw
f1:jb=x+fU+4
rJ=1
*_i32(a,uint32(b5))=rJ
Az=0
*_u16(a,uint32(b5)+4)=uint16(Az)
rK=fU+rJ
if 65536<=uint32(rK){goto f2
}
f3: *_u16(a,uint32(b5)+6)=uint16(rK)
rL=b5+8
*_i32(a,uint32(l1)+4)=rL
if uint32(jb)<=uint32(e){i5=rL
i6=jb
i7=b2
i8=fT
rw=i5
x=i6
fT=i7
b2=i8
goto fU
}
aJ=jb
dZ=b2
d0=fT
v:rM=l+aJ
rN=rM+1
if uint32(rN)<uint32(e){r=aJ
bR=aJ
qo=rN
bS=dZ
iE=d0
qp=rM
goto fu
}
i=aJ
g=dZ
h=d0
goto a
bp:if uint32(e)<=uint32(n){i=l3
g=j
h=k
goto a
}
oU=1
dD=d-32
oV=d-oU
fn=d-3
zn= *_i32(a,uint32(l0)+192)
c7=base.I64_extend_i32_u(64-zn)
q=l3
bC=E
oW=n
bD=j
h5=k
oX=af
f4:DC= *_i64(a,uint32(bC))
oY=base.I32_wrap_i64(int64(uint64(DC*-3523014627193167104)>>(uint(c7)%64)))
zo= *_i32(a,uint32(c+oY<<2))
DD= *_i64(a,uint32(bC)+1)
h6=oY
h7=bC
h8=oW
h9=bC+1
ia=zo
ib=l
lp=DD
ic=oX
id=bC+128
oZ=h6
fo=h7
fp=h8
aA=h9
fq=ia
bE=ib
xN=lp
ah=ic
fr=id
f5:ie=ah+(0-bD)
zp= *_i32(a,uint32(ie))
ig=fo-b
*_i32(a,uint32(c+oZ<<2))=ig
ih=base.I32_wrap_i64(int64(uint64(xN*-3523014627193167104)>>(uint(c7)%64)))
if bD!=0{goto f6
}
f7:if uint32(fq)<uint32(f){goto ag
}
zr= *_i32(a,uint32(fo))
zs= *_i32(a,uint32(fq+b))
if zr!=zs{goto ag
}
o1=ih
o2=fo
o3=fq
o4=aA
o5=ig
f8: *_i32(a,uint32(c+o1<<2))=o4-b
bF=o2
ft=o3
o6=o5
f9:ik=ft+b
o7=bF-ik
il=4
if uint32(ft)<=uint32(f){fu=il
fv=ik
fw=bF
goto w
}
if uint32(bF)<=uint32(q){fu=il
fv=ik
fw=bF
goto w
}
im=il
dE=bF-1
dF=ft+(b-oU)
ga:zv=int32(*_u8(a,uint32(dE)))
zw=int32(*_u8(a,uint32(dF)))
if zv!=zw{goto gb
}
in=1
o8=dF-in
o9=dE-in
pa=im+in
if uint32(q)<uint32(dE){goto gc
}
gd:pb=1
fu=pa
fv=o8+pb
fw=o9+pb
w:bG=fu
io=fv
L=fw
fx=o7
fy=bD
ip=o6
pm=o7+3
ge:pn=bG+io
fz=bG+L
if uint32(fn)<=uint32(fz){goto gf
}
po= *_i32(a,uint32(pn))
pp= *_i32(a,uint32(fz))
if po!=pp{goto gg
}
pq=bG+L
pr=4
ps=bG+io
bH=0
gh:pt=bH+(pq+pr)
if uint32(fn)<=uint32(pt){goto gi
}
pu=bH+4
pv= *_i32(a,uint32(bH+(ps+pr)))
pw= *_i32(a,uint32(pt))
if pv==pw{bH=pu
goto gh
}
ir=int32(uint32(base.I32_ctz(pw^pv))>>3)+pu
ah:aB=L-q
pA=bG+ir
aC= *_i32(a,uint32(l1)+12)
if uint32(L)<=uint32(dD){goto gj
}
if uint32(q)<=uint32(dD){goto gk
}
bM=q
is=aC
gl:if uint32(L)<=uint32(bM){goto x
}
pL=(L-bM)&7
if pL==0{goto gm
}
it=is
iu=bM
pM=pL
gn:zC=int32(*_u8(a,uint32(iu)))
*_u8(a,uint32(it))=uint8(zC)
iv=1
pN=it+iv
pO=iu+iv
pP=pM-iv
if pP!=0{it=pN
iu=pO
pM=pP
goto gn
}
pQ=pN
pR=pO
gp:if 4294967288<uint32(bM-L){goto x
}
N=pQ
O=pR
gq:zD=int32(*_u8(a,uint32(O)))
*_u8(a,uint32(N))=uint8(zD)
pS=1
zE=int32(*_u8(a,uint32(O+pS)))
*_u8(a,uint32(N+pS))=uint8(zE)
pT=2
zF=int32(*_u8(a,uint32(O+pT)))
*_u8(a,uint32(N+pT))=uint8(zF)
pU=3
zG=int32(*_u8(a,uint32(O+pU)))
*_u8(a,uint32(N+pU))=uint8(zG)
pV=4
zH=int32(*_u8(a,uint32(O+pV)))
*_u8(a,uint32(N+pV))=uint8(zH)
pW=5
zI=int32(*_u8(a,uint32(O+pW)))
*_u8(a,uint32(N+pW))=uint8(zI)
pX=6
zJ=int32(*_u8(a,uint32(O+pX)))
*_u8(a,uint32(N+pX))=uint8(zJ)
pY=7
zK=int32(*_u8(a,uint32(O+pY)))
*_u8(a,uint32(N+pY))=uint8(zK)
pZ=8
p0=O+pZ
if p0!=L{N=N+pZ
O=p0
goto gq
}
x:zL= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=zL+aB
iw= *_i32(a,uint32(l1)+4)
if uint32(aB)<65536{aD=iw
goto ai
}
*_i32(a,uint32(l1)+36)=1
zM= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(iw-zM)>>3
aD=iw
ai: *_i32(a,uint32(aD))=pm
*_u16(a,uint32(aD)+4)=uint16(aB)
p1=pA-3
if 65536<=uint32(p1){goto gr
}
gs: *_u16(a,uint32(aD)+6)=uint16(p1)
p2=aD+8
*_i32(a,uint32(l1)+4)=p2
dJ=L+pA
if uint32(e)<uint32(dJ){goto gt
}
DU= *_i64(a,uint32(ip+b)+2)
xO= -3523014627193167104
fB=2
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(DU*xO)>>(uint(c7)%64)))<<(uint(fB)%32)))=ip+fB
p3=dJ-fB
DV= *_i64(a,uint32(p3))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(DV*xO)>>(uint(c7)%64)))<<(uint(fB)%32)))=p3-b
if fy==0{goto gu
}
ix=p2
iy=dJ
iz=fx
iA=fy
p4=ix
w=iy
fC=iz
bN=iA
gv:zQ= *_i32(a,uint32(w))
zR= *_i32(a,uint32(w-bN))
if zQ!=zR{goto gw
}
dK=w+4
iB=0-bN
p5=dK+iB
if uint32(fn)<=uint32(dK){goto gx
}
p6= *_i32(a,uint32(p5))
p7= *_i32(a,uint32(dK))
if p6!=p7{goto gy
}
p8=w+8
dL=0
gz:p9=dL+p8
if uint32(fn)<=uint32(p9){goto gA
}
qa=dL+4
qb= *_i32(a,uint32(dL+(p8+iB)))
qc= *_i32(a,uint32(p9))
if qb==qc{dL=qa
goto gz
}
fD=int32(uint32(base.I32_ctz(qc^qb))>>3)+qa
aj:DW= *_i64(a,uint32(w))
*_i32(a,uint32(c+base.I32_wrap_i64(int64(uint64(DW*-3523014627193167104)>>(uint(c7)%64)))<<2))=w-b
if uint32(w)<=uint32(dD){goto gB
}
bQ=p4
gC:iD=w+fD+4
qh=1
*_i32(a,uint32(bQ))=qh
zX=0
*_u16(a,uint32(bQ)+4)=uint16(zX)
qi=fD+qh
if 65536<=uint32(qi){goto gD
}
gE: *_u16(a,uint32(bQ)+6)=uint16(qi)
qj=bQ+8
*_i32(a,uint32(l1)+4)=qj
if uint32(iD)<=uint32(e){ix=qj
iy=iD
iz=bN
iA=fC
p4=ix
w=iy
fC=iz
bN=iA
goto gv
}
aE=iD
dN=bN
dO=fC
y:qk=l+aE
ql=qk+1
if uint32(ql)<uint32(e){q=aE
bC=aE
oW=ql
bD=dN
h5=dO
oX=qk
goto f4
}
i=aE
g=dN
h=dO
goto a
c:br=fd
hP=fe
I=ff
fg=nD
fh=bo
hQ=nC
nS=nD+3
goto bx
gF:nR=1
fd=hN
fe=dt+nR
ff=ds+nR
goto c
ak:nQ=bp+e8
yT= *_i32(a,uint32(c+hK<<2))
yU= *_i32(a,uint32(e8))
if uint32(nQ)<uint32(e){hx=hK
hy=an
hz=nQ
hA=e8
hB=yT
hC=nP
hD=nI
hE=yU
hF=nO
ns=hx
e7=hy
e8=hz
av=hA
e9=hB
bp=hC
an=hD
nt=hE
fa=hF
goto br
}
i=p
g=bo
h=hw
goto a
gG:nO=fa+128
nP=bp+1
goto ak
bs:nv=bo
goto bt
bu:if uint32(e9)<uint32(f){goto al
}
yN= *_i32(a,uint32(e7))
yO= *_i32(a,uint32(e9+b))
if yN!=yO{goto al
}
nx=hI
ny=e7
nz=e9
nA=av
nB=hH
gH: *_i32(a,uint32(c+nx<<2))=nA-b
bq=ny
fc=nz
nC=nB
gI:hL=fc+b
nD=bq-hL
hM=4
if uint32(fc)<=uint32(f){fd=hM
fe=hL
ff=bq
goto c
}
if uint32(bq)<=uint32(p){fd=hM
fe=hL
ff=bq
goto c
}
hN=hM
ds=bq-1
dt=fc+(b-nm)
gJ:yR=int32(*_u8(a,uint32(ds)))
yS=int32(*_u8(a,uint32(dt)))
if yR!=yS{goto gF
}
hO=1
nE=dt-hO
nF=ds-hO
nG=hN+hO
if uint32(p)<uint32(ds){goto gK
}
gL:nH=1
fd=nG
fe=nE+nH
ff=nF+nH
goto c
am:nI=an+bp
if uint32(fa)<=uint32(nI){goto gG
}
nO=fa
nP=bp
goto ak
al:nw=c+hI<<2
fb= *_i32(a,uint32(nw))
hJ=av-b
*_i32(a,uint32(nw))=hJ
hK=int32(uint32(nu*-1640531535)>>(uint(bm)%32))
if uint32(fb)<uint32(f){goto am
}
yP= *_i32(a,uint32(av))
yQ= *_i32(a,uint32(fb+b))
if yP!=yQ{goto am
}
if 5<=uint32(bp){bq=av
fc=fb
nC=hJ
goto gI
}
nx=hK
ny=av
nz=fb
nA=an
nB=hJ
goto gH
gK:if uint32(ae)<uint32(dt){hN=nG
ds=nF
dt=nE
goto gJ
}
goto gL
bv:nN=5
goto bw
bz:hS=int32(uint32(base.I32_ctz(nU^nV))>>3)
goto z
an:if uint32(no)<=uint32(bt){hR=du
bu=bt
goto ao
}
yV=int32(*_u16(a,uint32(du)))
yW=int32(*_u16(a,uint32(bt)))
if yV!=yW{hR=du
bu=bt
goto ao
}
n4=2
hR=du+n4
bu=bt+n4
ao:if uint32(bu)<uint32(d){goto gM
}
n5=bu
gN:hS=n5-fi
goto z
by:du=nT
bt=fi
goto an
bB:n3=4
du=bs+nY+n3
bt=bs+nW+n3
goto an
gM:yX=int32(*_u8(a,uint32(hR)))
yY=int32(*_u8(a,uint32(bu)))
n5=bu+base.B2i32(yX==yY)
goto gN
ap:za= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=za+aw
zb= *_i32(a,uint32(l1)+4)
ay=zb
goto A
bC:Dm= *_i64(a,uint32(p))
Dn= *_i64(a,uint32(p)+8)
*_i64(a,uint32(ax)+8)=Dn
*_i64(a,uint32(ax))=Dm
if uint32(aw)<17{goto ap
}
Do= *_i64(a,uint32(p)+16)
fj= *_i32(a,uint32(l1)+12)
Dp= *_i64(a,uint32(p)+24)
*_i64(a,uint32(fj)+24)=Dp
*_i64(a,uint32(fj)+16)=Do
if uint32(aw)<33{goto ap
}
bv=fj+32
dv=p+48
gO:n7=16
n8=dv-n7
Dq= *_i64(a,uint32(n8))
Dr= *_i64(a,uint32(n8)+8)
*_i64(a,uint32(bv)+8)=Dr
*_i64(a,uint32(bv))=Dq
Ds= *_i64(a,uint32(dv))
Dt= *_i64(a,uint32(dv)+8)
*_i64(a,uint32(bv+24))=Dt
*_i64(a,uint32(bv+n7))=Ds
n9=32
oa=bv+n9
if uint32(oa)<uint32(fj+aw){bv=oa
dv=dv+n9
goto gO
}
goto d
bD:Du= *_i64(a,uint32(p))
Dv= *_i64(a,uint32(p)+8)
*_i64(a,uint32(ax)+8)=Dv
*_i64(a,uint32(ax))=Du
ob=dr-p
oc=ax+ob
if 17<=uint32(ob){goto gP
}
gQ:bx=dr
hT=oc
goto bE
gP:bw=ax+16
dw=p+32
gR:od=16
oe=dw-od
Dw= *_i64(a,uint32(oe))
Dx= *_i64(a,uint32(oe)+8)
*_i64(a,uint32(bw)+8)=Dx
*_i64(a,uint32(bw))=Dw
Dy= *_i64(a,uint32(dw))
Dz= *_i64(a,uint32(dw)+8)
*_i64(a,uint32(bw+24))=Dz
*_i64(a,uint32(bw+od))=Dy
of=32
og=bw+of
if uint32(og)<uint32(oc){bw=og
dw=dw+of
goto gR
}
goto gQ
bF:om=hT
on=bx
goto bH
bJ: *_i32(a,uint32(l1)+36)=2
zc= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(ay-zc)>>3
goto bK
bL:az=dx
dB=fg
dC=fh
goto e
bM:az=dx
dB=fg
dC=0
goto e
bO:az=D
dB=fl
dC=by
goto e
bQ:fm=int32(uint32(base.I32_ctz(oE^oF))>>3)
goto B
aq:if uint32(no)<=uint32(bz){bA=bz
h3=dA
goto ar
}
zg=int32(*_u16(a,uint32(dA)))
zh=int32(*_u16(a,uint32(bz)))
if zg!=zh{bA=bz
h3=dA
goto ar
}
oM=2
bA=bz+oM
h3=dA+oM
ar:if uint32(bA)<uint32(d){goto gS
}
oN=bA
gT:fm=oN-dy
goto B
bP:bz=dy
dA=oD
goto aq
bS:oL=D+dz+8
bz=oL
dA=oL+h2
goto aq
gS:zi=int32(*_u8(a,uint32(h3)))
zj=int32(*_u8(a,uint32(bA)))
oN=bA+base.B2i32(zi==zj)
goto gT
bT:DA= *_i64(a,uint32(D))
oO= *_i32(a,uint32(l1)+12)
DB= *_i64(a,uint32(D)+8)
*_i64(a,uint32(oO)+8)=DB
*_i64(a,uint32(oO))=DA
zk= *_i32(a,uint32(l1)+4)
bB=zk
goto bU
bV: *_i32(a,uint32(l1)+36)=2
zm= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bB-zm)>>3
goto bW
gb:pl=1
fu=im
fv=dF+pl
fw=dE+pl
goto w
as:pk=bE+fp
zx= *_i32(a,uint32(c+ij<<2))
DF= *_i64(a,uint32(fp))
if uint32(pk)<uint32(e){h6=ij
h7=ah
h8=pk
h9=fp
ia=zx
ib=pj
lp=DF
ic=pc
id=pi
oZ=h6
fo=h7
fp=h8
aA=h9
fq=ia
bE=ib
xN=lp
ah=ic
fr=id
goto f5
}
i=q
g=bD
h=h5
goto a
gU:pi=fr+128
pj=bE+1
goto as
gV:pd=1
pe=int32(*_u8(a,uint32(ie-pd)))
pf=int32(*_u8(a,uint32(ah-pd)))
*_i32(a,uint32(c+ih<<2))=aA-b
pg=base.B2i32(pe==pf)
if pe==pf{goto gW
}
ph=4
gX:bG=ph
io=ie-pg
L=ah-pg
fx=bD
fy=h5
ip=ig
pm=1
goto ge
f6:zq= *_i32(a,uint32(ah))
if zq==zp{goto gV
}
goto f7
at:pc=ah+bE
if uint32(fr)<=uint32(pc){goto gU
}
pi=fr
pj=bE
goto as
ag:o0=c+ih<<2
fs= *_i32(a,uint32(o0))
ii=aA-b
*_i32(a,uint32(o0))=ii
DE= *_i64(a,uint32(ah))
ij=base.I32_wrap_i64(int64(uint64(DE*-3523014627193167104)>>(uint(c7)%64)))
if uint32(fs)<uint32(f){goto at
}
zt= *_i32(a,uint32(aA))
zu= *_i32(a,uint32(fs+b))
if zt!=zu{goto at
}
if 5<=uint32(bE){bF=aA
ft=fs
o6=ii
goto f9
}
o1=ij
o2=aA
o3=fs
o4=ah
o5=ii
goto f8
gc:if uint32(ae)<uint32(dF){im=pa
dE=o9
dF=o8
goto ga
}
goto gd
gW:ph=5
goto gX
gg:ir=int32(uint32(base.I32_ctz(po^pp))>>3)
goto ah
au:if uint32(oV)<=uint32(bI){iq=dG
bJ=bI
goto av
}
zy=int32(*_u16(a,uint32(dG)))
zz=int32(*_u16(a,uint32(bI)))
if zy!=zz{iq=dG
bJ=bI
goto av
}
py=2
iq=dG+py
bJ=bI+py
av:if uint32(bJ)<uint32(d){goto gY
}
pz=bJ
gZ:ir=pz-fz
goto ah
gf:dG=pn
bI=fz
goto au
gi:px=4
dG=bH+ps+px
bI=bH+pq+px
goto au
gY:zA=int32(*_u8(a,uint32(iq)))
zB=int32(*_u8(a,uint32(bJ)))
pz=bJ+base.B2i32(zA==zB)
goto gZ
aw:zN= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=zN+aB
zO= *_i32(a,uint32(l1)+4)
aD=zO
goto ai
gj:DG= *_i64(a,uint32(q))
DH= *_i64(a,uint32(q)+8)
*_i64(a,uint32(aC)+8)=DH
*_i64(a,uint32(aC))=DG
if uint32(aB)<17{goto aw
}
DI= *_i64(a,uint32(q)+16)
fA= *_i32(a,uint32(l1)+12)
DJ= *_i64(a,uint32(q)+24)
*_i64(a,uint32(fA)+24)=DJ
*_i64(a,uint32(fA)+16)=DI
if uint32(aB)<33{goto aw
}
bK=fA+32
dH=q+48
g0:pB=16
pC=dH-pB
DK= *_i64(a,uint32(pC))
DL= *_i64(a,uint32(pC)+8)
*_i64(a,uint32(bK)+8)=DL
*_i64(a,uint32(bK))=DK
DM= *_i64(a,uint32(dH))
DN= *_i64(a,uint32(dH)+8)
*_i64(a,uint32(bK+24))=DN
*_i64(a,uint32(bK+pB))=DM
pD=32
pE=bK+pD
if uint32(pE)<uint32(fA+aB){bK=pE
dH=dH+pD
goto g0
}
goto x
gk:DO= *_i64(a,uint32(q))
DP= *_i64(a,uint32(q)+8)
*_i64(a,uint32(aC)+8)=DP
*_i64(a,uint32(aC))=DO
pF=dD-q
pG=aC+pF
if 17<=uint32(pF){goto g1
}
g2:bM=dD
is=pG
goto gl
g1:bL=aC+16
dI=q+32
g3:pH=16
pI=dI-pH
DQ= *_i64(a,uint32(pI))
DR= *_i64(a,uint32(pI)+8)
*_i64(a,uint32(bL)+8)=DR
*_i64(a,uint32(bL))=DQ
DS= *_i64(a,uint32(dI))
DT= *_i64(a,uint32(dI)+8)
*_i64(a,uint32(bL+24))=DT
*_i64(a,uint32(bL+pH))=DS
pJ=32
pK=bL+pJ
if uint32(pK)<uint32(pG){bL=pK
dI=dI+pJ
goto g3
}
goto g2
gm:pQ=is
pR=bM
goto gp
gr: *_i32(a,uint32(l1)+36)=2
zP= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aD-zP)>>3
goto gs
gt:aE=dJ
dN=fx
dO=fy
goto y
gu:aE=dJ
dN=fx
dO=0
goto y
gw:aE=w
dN=fC
dO=bN
goto y
gy:fD=int32(uint32(base.I32_ctz(p6^p7))>>3)
goto aj
ax:if uint32(oV)<=uint32(bO){bP=bO
iC=dM
goto ay
}
zS=int32(*_u16(a,uint32(dM)))
zT=int32(*_u16(a,uint32(bO)))
if zS!=zT{bP=bO
iC=dM
goto ay
}
qe=2
bP=bO+qe
iC=dM+qe
ay:if uint32(bP)<uint32(d){goto g4
}
qf=bP
g5:fD=qf-dK
goto aj
gx:bO=dK
dM=p5
goto ax
gA:qd=w+dL+8
bO=qd
dM=qd+iB
goto ax
g4:zU=int32(*_u8(a,uint32(iC)))
zV=int32(*_u8(a,uint32(bP)))
qf=bP+base.B2i32(zU==zV)
goto g5
gB:DX= *_i64(a,uint32(w))
qg= *_i32(a,uint32(l1)+12)
DY= *_i64(a,uint32(w)+8)
*_i64(a,uint32(qg)+8)=DY
*_i64(a,uint32(qg))=DX
zW= *_i32(a,uint32(l1)+4)
bQ=zW
goto gC
gD: *_i32(a,uint32(l1)+36)=2
zY= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(bQ-zY)>>3
goto gE
fB:qN=1
fL=iU
fM=dR+qN
fN=dQ+qN
goto t
az:qM=bT+fG
z9= *_i32(a,uint32(c+iR<<2))
D2= *_i64(a,uint32(fG))
if uint32(qM)<uint32(e){iF=iR
iG=ai
iH=qM
iI=fG
iJ=z9
iK=qL
lq=D2
iL=qE
iM=qK
qr=iF
fF=iG
fG=iH
aF=iI
fH=iJ
bT=iK
xP=lq
ai=iL
fI=iM
goto fv
}
i=r
g=bS
h=iE
goto a
g6:qK=fI+128
qL=bT+1
goto az
g7:qF=1
qG=int32(*_u8(a,uint32(iN-qF)))
qH=int32(*_u8(a,uint32(ai-qF)))
*_i32(a,uint32(c+iP<<2))=aF-b
qI=base.B2i32(qG==qH)
if qG==qH{goto g8
}
qJ=4
g9:bV=qJ
iW=iN-qI
P=ai-qI
fO=bS
fP=iE
iX=iO
qO=1
goto fE
fw:z2= *_i32(a,uint32(ai))
if z2==z1{goto g7
}
goto fx
aA:qE=ai+bT
if uint32(fI)<=uint32(qE){goto g6
}
qK=fI
qL=bT
goto az
ac:qs=c+iP<<2
fJ= *_i32(a,uint32(qs))
iQ=aF-b
*_i32(a,uint32(qs))=iQ
D1= *_i64(a,uint32(ai))
iR=base.I32_wrap_i64(int64(uint64(D1*-3523014627193847808)>>(uint(c8)%64)))
if uint32(fJ)<uint32(f){goto aA
}
z5= *_i32(a,uint32(aF))
z6= *_i32(a,uint32(fJ+b))
if z5!=z6{goto aA
}
if 5<=uint32(bT){bU=aF
fK=fJ
qy=iQ
goto fz
}
qt=iR
qu=aF
qv=fJ
qw=ai
qx=iQ
goto fy
fC:if uint32(ae)<uint32(dR){iU=qC
dQ=qB
dR=qA
goto fA
}
goto fD
g8:qJ=5
goto g9
fG:iZ=int32(uint32(base.I32_ctz(qQ^qR))>>3)
goto ad
aB:if uint32(qn)<=uint32(bX){iY=dS
bY=bX
goto aC
}
Aa=int32(*_u16(a,uint32(dS)))
Ab=int32(*_u16(a,uint32(bX)))
if Aa!=Ab{iY=dS
bY=bX
goto aC
}
q0=2
iY=dS+q0
bY=bX+q0
aC:if uint32(bY)<uint32(d){goto ha
}
q1=bY
hb:iZ=q1-fQ
goto ad
fF:dS=qP
bX=fQ
goto aB
fI:qZ=4
dS=bW+qU+qZ
bX=bW+qS+qZ
goto aB
ha:Ac=int32(*_u8(a,uint32(iY)))
Ad=int32(*_u8(a,uint32(bY)))
q1=bY+base.B2i32(Ac==Ad)
goto hb
aD:Ap= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=Ap+aG
Aq= *_i32(a,uint32(l1)+4)
aI=Aq
goto ae
fJ:D3= *_i64(a,uint32(r))
D4= *_i64(a,uint32(r)+8)
*_i64(a,uint32(aH)+8)=D4
*_i64(a,uint32(aH))=D3
if uint32(aG)<17{goto aD
}
D5= *_i64(a,uint32(r)+16)
fR= *_i32(a,uint32(l1)+12)
D6= *_i64(a,uint32(r)+24)
*_i64(a,uint32(fR)+24)=D6
*_i64(a,uint32(fR)+16)=D5
if uint32(aG)<33{goto aD
}
bZ=fR+32
dT=r+48
hc:q3=16
q4=dT-q3
D7= *_i64(a,uint32(q4))
D8= *_i64(a,uint32(q4)+8)
*_i64(a,uint32(bZ)+8)=D8
*_i64(a,uint32(bZ))=D7
D9= *_i64(a,uint32(dT))
Ea= *_i64(a,uint32(dT)+8)
*_i64(a,uint32(bZ+24))=Ea
*_i64(a,uint32(bZ+q3))=D9
q5=32
q6=bZ+q5
if uint32(q6)<uint32(fR+aG){bZ=q6
dT=dT+q5
goto hc
}
goto u
fK:Eb= *_i64(a,uint32(r))
Ec= *_i64(a,uint32(r)+8)
*_i64(a,uint32(aH)+8)=Ec
*_i64(a,uint32(aH))=Eb
q7=dP-r
q8=aH+q7
if 17<=uint32(q7){goto hd
}
he:b1=dP
i0=q8
goto fL
hd:b0=aH+16
dU=r+32
hf:q9=16
ra=dU-q9
Ed= *_i64(a,uint32(ra))
Ee= *_i64(a,uint32(ra)+8)
*_i64(a,uint32(b0)+8)=Ee
*_i64(a,uint32(b0))=Ed
Ef= *_i64(a,uint32(dU))
Eg= *_i64(a,uint32(dU)+8)
*_i64(a,uint32(b0+24))=Eg
*_i64(a,uint32(b0+q9))=Ef
rb=32
rc=b0+rb
if uint32(rc)<uint32(q8){b0=rc
dU=dU+rb
goto hf
}
goto he
fM:ri=i0
rj=b1
goto fO
fQ: *_i32(a,uint32(l1)+36)=2
Ar= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aI-Ar)>>3
goto fR
fS:aJ=dV
dZ=fO
d0=fP
goto v
fT:aJ=dV
dZ=fO
d0=0
goto v
fV:aJ=x
dZ=fT
d0=b2
goto v
fX:fU=int32(uint32(base.I32_ctz(ry^rz))>>3)
goto af
aE:if uint32(qn)<=uint32(b3){b4=b3
ja=dY
goto aF
}
Au=int32(*_u16(a,uint32(dY)))
Av=int32(*_u16(a,uint32(b3)))
if Au!=Av{b4=b3
ja=dY
goto aF
}
rG=2
b4=b3+rG
ja=dY+rG
aF:if uint32(b4)<uint32(d){goto hg
}
rH=b4
hh:fU=rH-dW
goto af
fW:b3=dW
dY=rx
goto aE
fZ:rF=x+dX+8
b3=rF
dY=rF+i9
goto aE
hg:Aw=int32(*_u8(a,uint32(ja)))
Ax=int32(*_u8(a,uint32(b4)))
rH=b4+base.B2i32(Aw==Ax)
goto hh
f0:Ek= *_i64(a,uint32(x))
rI= *_i32(a,uint32(l1)+12)
El= *_i64(a,uint32(x)+8)
*_i64(a,uint32(rI)+8)=El
*_i64(a,uint32(rI))=Ek
Ay= *_i32(a,uint32(l1)+4)
b5=Ay
goto f1
f2: *_i32(a,uint32(l1)+36)=2
AA= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(b5-AA)>>3
goto f3
e1:sf=1
f2=js
f3=d3+sf
f4=d2+sf
goto q
aG:se=b8+fX
AL= *_i32(a,uint32(c+jp<<2))
Ep= *_i64(a,uint32(fX))
if uint32(se)<uint32(e){jd=jp
je=aj
jf=se
jg=fX
jh=AL
ji=sd
lr=Ep
jj=r6
jk=sc
rT=jd
fW=je
fX=jf
aK=jg
fY=jh
b8=ji
xR=lr
aj=jj
fZ=jk
goto eV
}
i=s
g=b7
h=jc
goto a
hi:sc=fZ+128
sd=b8+1
goto aG
hj:r7=1
r8=int32(*_u8(a,uint32(jl-r7)))
r9=int32(*_u8(a,uint32(aj-r7)))
*_i32(a,uint32(c+jn<<2))=aK-b
sa=base.B2i32(r8==r9)
if r8==r9{goto hk
}
sb=4
hl:ca=sb
ju=jl-sa
S=aj-sa
f5=b7
f6=jc
jv=jm
sg=1
goto e4
eW:AE= *_i32(a,uint32(aj))
if AE==AD{goto hj
}
goto eX
aH:r6=aj+b8
if uint32(fZ)<=uint32(r6){goto hi
}
sc=fZ
sd=b8
goto aG
Y:rU=c+jn<<2
f0= *_i32(a,uint32(rU))
jo=aK-b
*_i32(a,uint32(rU))=jo
Eo= *_i64(a,uint32(aj))
jp=base.I32_wrap_i64(int64(uint64(Eo*-3523014627271114752)>>(uint(c9)%64)))
if uint32(f0)<uint32(f){goto aH
}
AH= *_i32(a,uint32(aK))
AI= *_i32(a,uint32(f0+b))
if AH!=AI{goto aH
}
if 5<=uint32(b8){b9=aK
f1=f0
r0=jo
goto eZ
}
rV=jp
rW=aK
rX=f0
rY=aj
rZ=jo
goto eY
e2:if uint32(ae)<uint32(d3){js=r4
d2=r3
d3=r2
goto e0
}
goto e3
hk:sb=5
goto hl
e6:jx=int32(uint32(base.I32_ctz(si^sj))>>3)
goto Z
aI:if uint32(rP)<=uint32(cc){jw=d4
cd=cc
goto aJ
}
AM=int32(*_u16(a,uint32(d4)))
AN=int32(*_u16(a,uint32(cc)))
if AM!=AN{jw=d4
cd=cc
goto aJ
}
ss=2
jw=d4+ss
cd=cc+ss
aJ:if uint32(cd)<uint32(d){goto hm
}
st=cd
hn:jx=st-f7
goto Z
e5:d4=sh
cc=f7
goto aI
e8:sr=4
d4=cb+sm+sr
cc=cb+sk+sr
goto aI
hm:AO=int32(*_u8(a,uint32(jw)))
AP=int32(*_u8(a,uint32(cd)))
st=cd+base.B2i32(AO==AP)
goto hn
aK:A1= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=A1+aL
A2= *_i32(a,uint32(l1)+4)
aN=A2
goto aa
e9:Eq= *_i64(a,uint32(s))
Er= *_i64(a,uint32(s)+8)
*_i64(a,uint32(aM)+8)=Er
*_i64(a,uint32(aM))=Eq
if uint32(aL)<17{goto aK
}
Es= *_i64(a,uint32(s)+16)
f8= *_i32(a,uint32(l1)+12)
Et= *_i64(a,uint32(s)+24)
*_i64(a,uint32(f8)+24)=Et
*_i64(a,uint32(f8)+16)=Es
if uint32(aL)<33{goto aK
}
ce=f8+32
d5=s+48
ho:sv=16
sw=d5-sv
Eu= *_i64(a,uint32(sw))
Ev= *_i64(a,uint32(sw)+8)
*_i64(a,uint32(ce)+8)=Ev
*_i64(a,uint32(ce))=Eu
Ew= *_i64(a,uint32(d5))
Ex= *_i64(a,uint32(d5)+8)
*_i64(a,uint32(ce+24))=Ex
*_i64(a,uint32(ce+sv))=Ew
sx=32
sy=ce+sx
if uint32(sy)<uint32(f8+aL){ce=sy
d5=d5+sx
goto ho
}
goto r
fa:Ey= *_i64(a,uint32(s))
Ez= *_i64(a,uint32(s)+8)
*_i64(a,uint32(aM)+8)=Ez
*_i64(a,uint32(aM))=Ey
sz=d1-s
sA=aM+sz
if 17<=uint32(sz){goto hp
}
hq:cg=d1
jy=sA
goto fb
hp:cf=aM+16
d6=s+32
hr:sB=16
sC=d6-sB
EA= *_i64(a,uint32(sC))
EB= *_i64(a,uint32(sC)+8)
*_i64(a,uint32(cf)+8)=EB
*_i64(a,uint32(cf))=EA
EC= *_i64(a,uint32(d6))
ED= *_i64(a,uint32(d6)+8)
*_i64(a,uint32(cf+24))=ED
*_i64(a,uint32(cf+sB))=EC
sD=32
sE=cf+sD
if uint32(sE)<uint32(sA){cf=sE
d6=d6+sD
goto hr
}
goto hq
fc:sK=jy
sL=cg
goto fe
fg: *_i32(a,uint32(l1)+36)=2
A3= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aN-A3)>>3
goto fh
fi:aO=d7
eb=f5
ec=f6
goto s
fj:aO=d7
eb=f5
ec=0
goto s
fl:aO=y
eb=ga
ec=ch
goto s
fn:gb=int32(uint32(base.I32_ctz(s0^s1))>>3)
goto ab
aL:if uint32(rP)<=uint32(ci){cj=ci
jI=ea
goto aM
}
A6=int32(*_u16(a,uint32(ea)))
A7=int32(*_u16(a,uint32(ci)))
if A6!=A7{cj=ci
jI=ea
goto aM
}
s8=2
cj=ci+s8
jI=ea+s8
aM:if uint32(cj)<uint32(d){goto hs
}
s9=cj
ht:gb=s9-d8
goto ab
fm:ci=d8
ea=sZ
goto aL
fp:s7=y+d9+8
ci=s7
ea=s7+jH
goto aL
hs:A8=int32(*_u8(a,uint32(jI)))
A9=int32(*_u8(a,uint32(cj)))
s9=cj+base.B2i32(A8==A9)
goto ht
fq:EH= *_i64(a,uint32(y))
ta= *_i32(a,uint32(l1)+12)
EI= *_i64(a,uint32(y)+8)
*_i64(a,uint32(ta)+8)=EI
*_i64(a,uint32(ta))=EH
Ba= *_i32(a,uint32(l1)+4)
ck=Ba
goto fr
fs: *_i32(a,uint32(l1)+36)=2
Bc= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(ck-Bc)>>3
goto ft
dz:tJ=1
gh=eg+tJ
gi=ef+tJ
gj=j0
goto l
aN:tI=cn+ge
Bo= *_i32(a,uint32(c+jX<<2))
EM= *_i64(a,uint32(ge))
if uint32(tI)<uint32(e){jL=Bo
jM=ak
jN=tI
jO=ge
jP=jX
jQ=tH
ls=EM
jR=tA
jS=tG
ee=jL
gd=jM
ge=jN
aP=jO
tl=jP
cn=jQ
xT=ls
ak=jR
gf=jS
goto dr
}
i=t
g=cm
h=jK
goto a
hu:tG=gf+128
tH=cn+1
goto aN
hv:tB=1
tC=int32(*_u8(a,uint32(jT-tB)))
tD=int32(*_u8(a,uint32(ak-tB)))
*_i32(a,uint32(c+jV<<2))=aP-b
tE=base.B2i32(tC==tD)
if tC==tD{goto hw
}
tF=4
hx:j2=jT-tE
V=ak-tE
cq=tF
gk=cm
gl=jK
j3=jU
tK=1
goto dC
ds:Bg= *_i32(a,uint32(ak))
if Bg==Bf{goto hv
}
goto dt
aO:tA=ak+cn
if uint32(gf)<=uint32(tA){goto hu
}
tG=gf
tH=cn
goto aN
K:tn=c+jV<<2
co= *_i32(a,uint32(tn))
jW=aP-b
*_i32(a,uint32(tn))=jW
EL= *_i64(a,uint32(ak))
jX=base.I32_wrap_i64(int64(uint64(EL*-3523014627193167104)>>(uint(da)%64)))
Bj= *_i32(a,uint32(aP))
Bk=base.B2i32(uint32(co)<uint32(f))
if uint32(co)<uint32(f){goto hy
}
to=co+b
hz:Bl= *_i32(a,uint32(to))
if Bj!=Bl{goto aO
}
if uint32(co)<uint32(f){goto aO
}
if 5<=uint32(cn){gg=co
cp=aP
tu=jW
goto dx
}
tp=co
tq=aP
tr=jX
ts=ak
tt=jW
goto dw
du:tm=24034244
goto dv
hy:to=24034244
goto hz
dA:if uint32(ae)<uint32(eg){ef=tx
eg=tw
j0=ty
goto dy
}
goto dB
hw:tF=5
goto hx
dE:j5=int32(uint32(base.I32_ctz(tM^tN))>>3)
goto L
aP:if uint32(th)<=uint32(cs){j4=eh
ct=cs
goto aQ
}
Bp=int32(*_u16(a,uint32(eh)))
Bq=int32(*_u16(a,uint32(cs)))
if Bp!=Bq{j4=eh
ct=cs
goto aQ
}
tW=2
j4=eh+tW
ct=cs+tW
aQ:if uint32(ct)<uint32(d){goto hA
}
tX=ct
hB:j5=tX-gm
goto L
dD:eh=tL
cs=gm
goto aP
dG:tV=4
eh=cr+tQ+tV
cs=cr+tO+tV
goto aP
hA:Br=int32(*_u8(a,uint32(j4)))
Bs=int32(*_u8(a,uint32(ct)))
tX=ct+base.B2i32(Br==Bs)
goto hB
aR:BE= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=BE+aQ
BF= *_i32(a,uint32(l1)+4)
aS=BF
goto M
dH:EN= *_i64(a,uint32(t))
EO= *_i64(a,uint32(t)+8)
*_i64(a,uint32(aR)+8)=EO
*_i64(a,uint32(aR))=EN
if uint32(aQ)<17{goto aR
}
EP= *_i64(a,uint32(t)+16)
gn= *_i32(a,uint32(l1)+12)
EQ= *_i64(a,uint32(t)+24)
*_i64(a,uint32(gn)+24)=EQ
*_i64(a,uint32(gn)+16)=EP
if uint32(aQ)<33{goto aR
}
cu=gn+32
ei=t+48
hC:tZ=16
t0=ei-tZ
ER= *_i64(a,uint32(t0))
ES= *_i64(a,uint32(t0)+8)
*_i64(a,uint32(cu)+8)=ES
*_i64(a,uint32(cu))=ER
ET= *_i64(a,uint32(ei))
EU= *_i64(a,uint32(ei)+8)
*_i64(a,uint32(cu+24))=EU
*_i64(a,uint32(cu+tZ))=ET
t1=32
t2=cu+t1
if uint32(t2)<uint32(aQ+gn){cu=t2
ei=ei+t1
goto hC
}
goto m
dI:EV= *_i64(a,uint32(t))
EW= *_i64(a,uint32(t)+8)
*_i64(a,uint32(aR)+8)=EW
*_i64(a,uint32(aR))=EV
t3=ed-t
t4=aR+t3
if 17<=uint32(t3){goto hD
}
hE:cw=ed
j6=t4
goto dJ
hD:cv=aR+16
ej=t+32
hF:t5=16
t6=ej-t5
EX= *_i64(a,uint32(t6))
EY= *_i64(a,uint32(t6)+8)
*_i64(a,uint32(cv)+8)=EY
*_i64(a,uint32(cv))=EX
EZ= *_i64(a,uint32(ej))
E0= *_i64(a,uint32(ej)+8)
*_i64(a,uint32(cv+24))=E0
*_i64(a,uint32(cv+t5))=EZ
t7=32
t8=cv+t7
if uint32(t8)<uint32(t4){cv=t8
ej=ej+t7
goto hF
}
goto hE
dK:ue=j6
uf=cw
goto dM
dO: *_i32(a,uint32(l1)+36)=2
BG= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aS-BG)>>3
goto dP
dQ:aT=ek
eo=gk
ep=gl
goto n
dR:aT=ek
eo=gk
ep=0
goto n
dT:aT=z
eo=gq
ep=cx
goto n
dV:gr=int32(uint32(base.I32_ctz(uu^uv))>>3)
goto N
aS:if uint32(th)<=uint32(cy){cz=cy
kg=en
goto aT
}
BJ=int32(*_u16(a,uint32(en)))
BK=int32(*_u16(a,uint32(cy)))
if BJ!=BK{cz=cy
kg=en
goto aT
}
uC=2
cz=cy+uC
kg=en+uC
aT:if uint32(cz)<uint32(d){goto hG
}
uD=cz
hH:gr=uD-el
goto N
dU:cy=el
en=ut
goto aS
dX:uB=z+em+8
cy=uB
en=uB+kf
goto aS
hG:BL=int32(*_u8(a,uint32(kg)))
BM=int32(*_u8(a,uint32(cz)))
uD=cz+base.B2i32(BL==BM)
goto hH
dY:E4= *_i64(a,uint32(z))
uE= *_i32(a,uint32(l1)+12)
E5= *_i64(a,uint32(z)+8)
*_i64(a,uint32(uE)+8)=E5
*_i64(a,uint32(uE))=E4
BN= *_i32(a,uint32(l1)+4)
cA=BN
goto dZ
d0: *_i32(a,uint32(l1)+36)=2
BP= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(cA-BP)>>3
goto d1
cW:vd=1
gx=et+vd
gy=es+vd
gz=ky
goto i
aU:vc=cD+gu
B1= *_i32(a,uint32(c+kv<<2))
E9= *_i64(a,uint32(gu))
if uint32(vc)<uint32(e){kj=B1
kk=al
kl=vc
km=gu
kn=kv
ko=vb
lt=E9
kp=u4
kq=va
er=kj
gt=kk
gu=kl
aU=km
uP=kn
cD=ko
xV=lt
al=kp
gv=kq
goto cO
}
i=u
g=cC
h=ki
goto a
hI:va=gv+128
vb=cD+1
goto aU
hJ:u5=1
u6=int32(*_u8(a,uint32(kr-u5)))
u7=int32(*_u8(a,uint32(al-u5)))
*_i32(a,uint32(c+kt<<2))=aU-b
u8=base.B2i32(u6==u7)
if u6==u7{goto hK
}
u9=4
hL:kA=kr-u8
Y=al-u8
cG=u9
gA=cC
gB=ki
kB=ks
ve=1
goto cZ
cP:BT= *_i32(a,uint32(al))
if BT==BS{goto hJ
}
goto cQ
aV:u4=al+cD
if uint32(gv)<=uint32(u4){goto hI
}
va=gv
vb=cD
goto aU
G:uR=c+kt<<2
cE= *_i32(a,uint32(uR))
ku=aU-b
*_i32(a,uint32(uR))=ku
E8= *_i64(a,uint32(al))
kv=base.I32_wrap_i64(int64(uint64(E8*-3523014627193847808)>>(uint(db)%64)))
BW= *_i32(a,uint32(aU))
BX=base.B2i32(uint32(cE)<uint32(f))
if uint32(cE)<uint32(f){goto hM
}
uS=cE+b
hN:BY= *_i32(a,uint32(uS))
if BW!=BY{goto aV
}
if uint32(cE)<uint32(f){goto aV
}
if 5<=uint32(cD){gw=cE
cF=aU
uY=ku
goto cU
}
uT=cE
uU=aU
uV=kv
uW=al
uX=ku
goto cT
cR:uQ=24034244
goto cS
hM:uS=24034244
goto hN
cX:if uint32(ae)<uint32(et){es=u1
et=u0
ky=u2
goto cV
}
goto cY
hK:u9=5
goto hL
c1:kD=int32(uint32(base.I32_ctz(vg^vh))>>3)
goto H
aW:if uint32(uL)<=uint32(cI){kC=eu
cJ=cI
goto aX
}
B2=int32(*_u16(a,uint32(eu)))
B3=int32(*_u16(a,uint32(cI)))
if B2!=B3{kC=eu
cJ=cI
goto aX
}
vq=2
kC=eu+vq
cJ=cI+vq
aX:if uint32(cJ)<uint32(d){goto hO
}
vr=cJ
hP:kD=vr-gC
goto H
c0:eu=vf
cI=gC
goto aW
c3:vp=4
eu=cH+vk+vp
cI=cH+vi+vp
goto aW
hO:B4=int32(*_u8(a,uint32(kC)))
B5=int32(*_u8(a,uint32(cJ)))
vr=cJ+base.B2i32(B4==B5)
goto hP
aY:Ch= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=Ch+aV
Ci= *_i32(a,uint32(l1)+4)
aX=Ci
goto I
c4:Fa= *_i64(a,uint32(u))
Fb= *_i64(a,uint32(u)+8)
*_i64(a,uint32(aW)+8)=Fb
*_i64(a,uint32(aW))=Fa
if uint32(aV)<17{goto aY
}
Fc= *_i64(a,uint32(u)+16)
gD= *_i32(a,uint32(l1)+12)
Fd= *_i64(a,uint32(u)+24)
*_i64(a,uint32(gD)+24)=Fd
*_i64(a,uint32(gD)+16)=Fc
if uint32(aV)<33{goto aY
}
cK=gD+32
ev=u+48
hQ:vt=16
vu=ev-vt
Fe= *_i64(a,uint32(vu))
Ff= *_i64(a,uint32(vu)+8)
*_i64(a,uint32(cK)+8)=Ff
*_i64(a,uint32(cK))=Fe
Fg= *_i64(a,uint32(ev))
Fh= *_i64(a,uint32(ev)+8)
*_i64(a,uint32(cK+24))=Fh
*_i64(a,uint32(cK+vt))=Fg
vv=32
vw=cK+vv
if uint32(vw)<uint32(aV+gD){cK=vw
ev=ev+vv
goto hQ
}
goto j
c5:Fi= *_i64(a,uint32(u))
Fj= *_i64(a,uint32(u)+8)
*_i64(a,uint32(aW)+8)=Fj
*_i64(a,uint32(aW))=Fi
vx=eq-u
vy=aW+vx
if 17<=uint32(vx){goto hR
}
hS:cM=eq
kE=vy
goto c6
hR:cL=aW+16
ew=u+32
hT:vz=16
vA=ew-vz
Fk= *_i64(a,uint32(vA))
Fl= *_i64(a,uint32(vA)+8)
*_i64(a,uint32(cL)+8)=Fl
*_i64(a,uint32(cL))=Fk
Fm= *_i64(a,uint32(ew))
Fn= *_i64(a,uint32(ew)+8)
*_i64(a,uint32(cL+24))=Fn
*_i64(a,uint32(cL+vz))=Fm
vB=32
vC=cL+vB
if uint32(vC)<uint32(vy){cL=vC
ew=ew+vB
goto hT
}
goto hS
c7:vI=kE
vJ=cM
goto c9
db: *_i32(a,uint32(l1)+36)=2
Cj= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(aX-Cj)>>3
goto dc
dd:aY=ex
eB=gA
eC=gB
goto k
de:aY=ex
eB=gA
eC=0
goto k
dg:aY=A
eB=gF
eC=cN
goto k
di:gG=int32(uint32(base.I32_ctz(vY^vZ))>>3)
goto J
aZ:if uint32(uL)<=uint32(cO){cP=cO
kO=eA
goto a0
}
Cm=int32(*_u16(a,uint32(eA)))
Cn=int32(*_u16(a,uint32(cO)))
if Cm!=Cn{cP=cO
kO=eA
goto a0
}
v6=2
cP=cO+v6
kO=eA+v6
a0:if uint32(cP)<uint32(d){goto hU
}
v7=cP
hV:gG=v7-ey
goto J
dh:cO=ey
eA=vX
goto aZ
dk:v5=A+ez+8
cO=v5
eA=v5+kN
goto aZ
hU:Co=int32(*_u8(a,uint32(kO)))
Cp=int32(*_u8(a,uint32(cP)))
v7=cP+base.B2i32(Co==Cp)
goto hV
dl:Fr= *_i64(a,uint32(A))
v8= *_i32(a,uint32(l1)+12)
Fs= *_i64(a,uint32(A)+8)
*_i64(a,uint32(v8)+8)=Fs
*_i64(a,uint32(v8))=Fr
Cq= *_i32(a,uint32(l1)+4)
cQ=Cq
goto dm
dn: *_i32(a,uint32(l1)+36)=2
Cs= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(cQ-Cs)>>3
goto do
cj:wH=1
gM=eG+wH
gN=eF+wH
gO=k6
goto f
a1:wG=cT+gJ
CE= *_i32(a,uint32(c+k3<<2))
Fw= *_i64(a,uint32(gJ))
if uint32(wG)<uint32(e){kR=CE
kS=am
kT=wG
kU=gJ
kV=k3
kW=wF
lu=Fw
kX=wy
kY=wE
eE=kR
gI=kS
gJ=kT
aZ=kU
wj=kV
cT=kW
xX=lu
am=kX
gK=kY
goto cb
}
i=v
g=cS
h=kQ
goto a
hW:wE=gK+128
wF=cT+1
goto a1
hX:wz=1
wA=int32(*_u8(a,uint32(kZ-wz)))
wB=int32(*_u8(a,uint32(am-wz)))
*_i32(a,uint32(c+k1<<2))=aZ-b
wC=base.B2i32(wA==wB)
if wA==wB{goto hY
}
wD=4
hZ:k8=kZ-wC
ab=am-wC
cW=wD
gP=cS
gQ=kQ
k9=k0
wI=1
goto cm
cc:Cw= *_i32(a,uint32(am))
if Cw==Cv{goto hX
}
goto cd
a2:wy=am+cT
if uint32(gK)<=uint32(wy){goto hW
}
wE=gK
wF=cT
goto a1
C:wl=c+k1<<2
cU= *_i32(a,uint32(wl))
k2=aZ-b
*_i32(a,uint32(wl))=k2
Fv= *_i64(a,uint32(am))
k3=base.I32_wrap_i64(int64(uint64(Fv*-3523014627271114752)>>(uint(dc)%64)))
Cz= *_i32(a,uint32(aZ))
CA=base.B2i32(uint32(cU)<uint32(f))
if uint32(cU)<uint32(f){goto h0
}
wm=cU+b
h1:CB= *_i32(a,uint32(wm))
if Cz!=CB{goto a2
}
if uint32(cU)<uint32(f){goto a2
}
if 5<=uint32(cT){gL=cU
cV=aZ
ws=k2
goto ch
}
wn=cU
wo=aZ
wp=k3
wq=am
wr=k2
goto cg
ce:wk=24034244
goto cf
h0:wm=24034244
goto h1
ck:if uint32(ae)<uint32(eG){eF=wv
eG=wu
k6=ww
goto ci
}
goto cl
hY:wD=5
goto hZ
co:lb=int32(uint32(base.I32_ctz(wK^wL))>>3)
goto D
a3:if uint32(wf)<=uint32(cY){la=eH
cZ=cY
goto a4
}
CF=int32(*_u16(a,uint32(eH)))
CG=int32(*_u16(a,uint32(cY)))
if CF!=CG{la=eH
cZ=cY
goto a4
}
wU=2
la=eH+wU
cZ=cY+wU
a4:if uint32(cZ)<uint32(d){goto h2
}
wV=cZ
h3:lb=wV-gR
goto D
cn:eH=wJ
cY=gR
goto a3
cq:wT=4
eH=cX+wO+wT
cY=cX+wM+wT
goto a3
h2:CH=int32(*_u8(a,uint32(la)))
CI=int32(*_u8(a,uint32(cZ)))
wV=cZ+base.B2i32(CH==CI)
goto h3
a5:CU= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=CU+a0
CV= *_i32(a,uint32(l1)+4)
a2=CV
goto E
cr:Fx= *_i64(a,uint32(v))
Fy= *_i64(a,uint32(v)+8)
*_i64(a,uint32(a1)+8)=Fy
*_i64(a,uint32(a1))=Fx
if uint32(a0)<17{goto a5
}
Fz= *_i64(a,uint32(v)+16)
gS= *_i32(a,uint32(l1)+12)
FA= *_i64(a,uint32(v)+24)
*_i64(a,uint32(gS)+24)=FA
*_i64(a,uint32(gS)+16)=Fz
if uint32(a0)<33{goto a5
}
c0=gS+32
eI=v+48
h4:wX=16
wY=eI-wX
FB= *_i64(a,uint32(wY))
FC= *_i64(a,uint32(wY)+8)
*_i64(a,uint32(c0)+8)=FC
*_i64(a,uint32(c0))=FB
FD= *_i64(a,uint32(eI))
FE= *_i64(a,uint32(eI)+8)
*_i64(a,uint32(c0+24))=FE
*_i64(a,uint32(c0+wX))=FD
wZ=32
w0=c0+wZ
if uint32(w0)<uint32(a0+gS){c0=w0
eI=eI+wZ
goto h4
}
goto g
cs:FF= *_i64(a,uint32(v))
FG= *_i64(a,uint32(v)+8)
*_i64(a,uint32(a1)+8)=FG
*_i64(a,uint32(a1))=FF
w1=eD-v
w2=a1+w1
if 17<=uint32(w1){goto h5
}
h6:c2=eD
lc=w2
goto ct
h5:c1=a1+16
eJ=v+32
h7:w3=16
w4=eJ-w3
FH= *_i64(a,uint32(w4))
FI= *_i64(a,uint32(w4)+8)
*_i64(a,uint32(c1)+8)=FI
*_i64(a,uint32(c1))=FH
FJ= *_i64(a,uint32(eJ))
FK= *_i64(a,uint32(eJ)+8)
*_i64(a,uint32(c1+24))=FK
*_i64(a,uint32(c1+w3))=FJ
w5=32
w6=c1+w5
if uint32(w6)<uint32(w2){c1=w6
eJ=eJ+w5
goto h7
}
goto h6
cu:xc=lc
xd=c2
goto cw
cy: *_i32(a,uint32(l1)+36)=2
CW= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(a2-CW)>>3
goto cz
cA:a3=eK
eO=gP
eP=gQ
goto h
cB:a3=eK
eO=gP
eP=0
goto h
cD:a3=B
eO=gU
eP=c3
goto h
cF:gV=int32(uint32(base.I32_ctz(xs^xt))>>3)
goto F
a6:if uint32(wf)<=uint32(c4){c5=c4
lm=eN
goto a7
}
CZ=int32(*_u16(a,uint32(eN)))
C0=int32(*_u16(a,uint32(c4)))
if CZ!=C0{c5=c4
lm=eN
goto a7
}
xA=2
c5=c4+xA
lm=eN+xA
a7:if uint32(c5)<uint32(d){goto h8
}
xB=c5
h9:gV=xB-eL
goto F
cE:c4=eL
eN=xr
goto a6
cH:xz=B+eM+8
c4=xz
eN=xz+ll
goto a6
h8:C1=int32(*_u8(a,uint32(lm)))
C2=int32(*_u8(a,uint32(c5)))
xB=c5+base.B2i32(C1==C2)
goto h9
cI:FO= *_i64(a,uint32(B))
xC= *_i32(a,uint32(l1)+12)
FP= *_i64(a,uint32(B)+8)
*_i64(a,uint32(xC)+8)=FP
*_i64(a,uint32(xC))=FO
C3= *_i32(a,uint32(l1)+4)
c6=C3
goto cJ
cK: *_i32(a,uint32(l1)+36)=2
C5= *_i32(a,uint32(l1))
*_i32(a,uint32(l1)+40)=(c6-C5)>>3
goto cL
bX:xI=ao
goto bY
bZ:xJ=g
goto b0
b1:lo=dd
goto b2
b3:xK=ao
goto b4
b5:xL=xK
goto b6
b7:xM=h
goto b8
}
func Fn25858(m*base.Module,l0 int32){a:=m.M
var l,iF,a9,dx,dy,dz,dA,dB,dC,n,K,bG,bH,dD,dE,iG int32
var iH,dF,dG,bI,dH,iI,dI,ba,iJ,iK,dJ,dK,iL,bJ,iM,ac int32
var iN,dL,t,b,A,ay,ad,az,d,i,aA,o,dM,dN,iO,B int32
var dO,dP,iP,aB,L,dQ,dR,C,dS,aC,aD,dT,dU,bK,dV,D int32
var aE,aF,dW,dX,bL,dY,dZ,E,d0,u,iQ,d1,iR,d2,ae,bM int32
var d3,af,aG,d4,d5,d6,iS,iT,d7,d8,d9,ea,eb,ec,iU,iV int32
var ed,ee,ef,eg,eh,ei,iW,iX,ej,ek,el,bb,bc,bd,be,p int32
var q,em,F,aH,bf,aI,bg,aJ,iY,en,iZ,i0,v,i1,i2,eo int32
var bN,i3,i4,i5,bO,ag,i6,ep,bP,eq,er,bQ,es,et,bR,i7 int32
var eu,i8,i9,ev,aK,ew,aL,aM,ex,ey,ez,eA,N,O,ja,eB int32
var eC,P,eD,jb,jc,bS,jd,je,jf,eE,eF,eG,bT,aN,jg,bh int32
var jh,eH,ji,jj,eI,jk,jl,eJ,jm,jn,bU,eK,eL,bi,jo,jp int32
var eM,eN,jq,r,jr,js,bj,bk,bl,jt,ju,jv,jw,jx,jy,jz int32
var jA,jB,bm,jC,jD,jE,jF,jG,jH,jI,jJ,jK,jL,jM,eO,jN int32
var jO,jP,jQ,eP,jR,jS,aO,jT,eQ,eR,eS,eT,jU,bV,w,jV int32
var bW,bn,bX,jW,bY,eU,bZ,ah,jX,eV,eW,jY,eX,jZ,eY,eZ int32
var j0,e0,j1,e1,j2,e2,j3,j4,j5,j6,j7,b0,e3,e4,e5,b1 int32
var aP,ai,bo,b2,j8,aj,G,e6,e7,Q,e8,j9,e9,fa,ka,fb int32
var fc,kb,kc,kd,ke,aQ,fd,fe,kf,b3,kg,ak,H,ff,fg,R int32
var fh,kh,fi,fj,ki,fk,fl,kj,kk,kl,km,aR,fm,fn,b4,kn int32
var al,I,fo,fp,S,fq,ko,fr,fs,kp,ft,fu,kq,kr,ks,kt int32
var aS,fv,fw,ku,fx,fy,fz,b5,fA,kv,b6,b7,fB,fC,kw,fD int32
var fE,fF,x,f,kx,j,b8,b9,ky,kz,s,aT,am,ca,an,fG int32
var bp,fH,fI,bq,fJ,kA,cb,fK,fL,fM,T,aU,kB,aV,fN,kC int32
var fO,kD,cc,kE,U,fP,fQ,br,fR,kF,cd,kG,fS,fT,fU,V int32
var aW,kH,aX,bs,fV,kI,fW,kJ,fX,kK,fY,kL,kM,kN,kO,W int32
var kP,kQ,fZ,kR,ce,kS,cf,f0,kT,f1,kU,f2,kV,cg,kW,kX int32
var kY,kZ,k0,f3,f4,f5,f6,f7,ao,ap,bt,f8,ch,f9,ci,ga int32
var k1,k2,cj,ck,cl,bu,gb,cm,gc,cn,gd,k3,k4,co,cp,cq int32
var cr,cs,ct,cu,bv,c,k5,k6,aY,bw,aZ,k7,k8,ge,k9,cv int32
var cw,cx,cy,la,lb,gf,lc,ld,le,lf,lg,gg,lh,li,lj,lk int32
var ll,cz,y,cA,gh,aq,lm,gi,gj,ln,lo,gk,lp,gl,gm,lq int32
var lr,gn,ls,cB,lt,lu,gp,lv,lw,gq,lx,ly,gr,lz,gs,lA int32
var lB,lC,gt,gu,gv,gw,gx,lD,gy,gz,gA,gB,gC,lE,lF,e int32
var g,lG,lH,a0,gD,lI,gE,cC,lJ,a1,gF,lK,gG,cD,lL,k int32
var lM,lN,lO,gH,lP,gI,cE,lQ,a2,gJ,lR,gK,cF,lS,a3,gL int32
var lT,gM,cG,lU,a4,gN,lV,gO,cH,lW,a5,gP,lX,gQ,cI,lY int32
var a6,gR,lZ,gS,cJ,l1,cK,l2,l3,l4,gT,a7,gU,z,gV,cL int32
var X,l5,l6,gW,l7,l8,gX,l9,ma,gY,mb,mc,gZ,md,me,g0 int32
var mf,mg,g1,g2,ar,mh,mi,mj,mk,ml,mm,cM,J,mn,h,g3 int32
var g4,g5,g6,g7,bx,Y,g8,mo,mp,g9,mq,mr,ha,ms,mt,hb int32
var mu,mv,cN,hc,by,hd,mw,mx,he,hf,hg,hh,hi,hj,bz,Z int32
var hk,my,mz,hl,mA,mB,hm,mC,mD,hn,mE,mF,cO,ho,bA,hp int32
var mG,mH,hq,hr,hs,ht,hu,hv,bB,aa,hw,mI,mJ,hx,mK,mL int32
var hy,mM,mN,hz,mO,mP,cP,hA,hB,bC,mQ,mR,hC,mS,hD,hE int32
var hF,hG,hH,hI,mT,mU,mV,hJ,mW,as,hK,hL,hM,mX,hN,cQ int32
var at,mY,mZ,hO,hP,hQ,m0,m1,m2,au,m3,ab,bD,hR,m4,hS int32
var hT,hU,av,m5,cR,hV,hW,hX,aw,m6,m7,hY,hZ,ax,m8,cS int32
var cT,h0,h1,a8,m9,na,nb,nc,nd,ne,nf,ng,nh,ni,h2,h3 int32
var nj,h4,h5,h6,nk,h7,h8,nl,h9,nm,nn,no,np,nq,nr,ns int32
var cU,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,c5,bE,c6,bF,c7 float64
var c8,c9,da,db,dc,dd,de,df,dg,dh,di,dj,ia,dk,ib,dl float64
var dm,dn,ic,nt,do,id,nu,dp,ie,nv,dq,ig,ih,ii,nw,dr float64
var ds,ij,nx,ik,ny,il,nz,im,nA,in,nB,io,nC,dt,du,dv float64
var dw,ip,nD,iq,nE,ir,nF,is,nG,it,nH,iu,nI,iv,nJ,iw float64
var nK,ix,nL,iy,nM,iz,nN,iA,nO,iB,nP,iC,nQ,iD,nR,iE float64
var nS float64
var nT int64
_,_,_=iO,iP,lG
l=0
iF=m.G0
a9=iF-16
m.G0=a9
dx= *_i32(a,uint32(l0)+532)
if dx!=0{n=dx
goto o
}
dy= *_i32(a,uint32(l0)+536)
if dy!=0{n=dy
goto o
}
dz= *_i32(a,uint32(l0)+540)
if dz!=0{n=dz
goto o
}
dA= *_i32(a,uint32(l0)+528)
if dA==0{goto F
}
cU=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),base.F64_convert_i32_s(dA)),float64(0.5)))
if base.F64_ge(cU,float64(-2.147483648e+09))!=0{goto aq
}
dB=0
ar:if base.F64_le(cU,float64(2.147483647e+09))!=0{goto as
}
dC=0
at:n=dC
o:if n<=0{goto F
}
K= *_i32(a,uint32(l0)+528)
if 0<K{goto au
}
cW=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),base.F64_convert_i32_s(n)),float64(0.5)))
if base.F64_ge(cW,float64(-2.147483648e+09))!=0{goto av
}
dD=0
aw:if base.F64_le(cW,float64(2.147483647e+09))!=0{goto ax
}
dE=0
ay:dG=n
bI=dE
az: *_i32(a,uint32(l0)+528)=bI
*_i32(a,uint32(l0)+532)=dG
dH=bI
aA:iI= *_i32(a,uint32(l0)+224)
dI=dH
ba=iI& -8193
aB: *_i32(a,uint32(l0)+224)=ba
if ba&262272==262144{goto aC
}
aD:dJ= *_i32(a,uint32(l0)+224)
if base.B2i32(uint32(dI-105001)<4294957295)==0{goto aE
}
bJ=dJ
aF:if bJ&6291456!=0{goto aG
}
v=bJ
aH:if v&256!=0{goto aI
}
eo=16512
if v&eo!=eo{goto f
}
bN=int32(*_u16(a,uint32(l0)+462))
i3=int32(*_u16(a,uint32(l0)+464))
if bN!=i3{goto f
}
i4=int32(*_u16(a,uint32(l0)+466))
if bN!=i4{goto f
}
*_u16(a,uint32(l0)+468)=uint16(bN)
i5= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=i5|2048
f:bO=int32(*_u8(a,uint32(l0)+439))
if bO==3{goto aJ
}
if bO&4!=0{goto aK
}
eu=v& -8388609
*_i32(a,uint32(l0)+224)=eu
i8= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=i8& -8193
i9=int32(*_u16(a,uint32(l0)+432))
if i9!=0{aK=eu
goto G
}
ev=v& -8388993
*_i32(a,uint32(l0)+224)=ev
aK=ev
G:if bO&2!=0{goto p
}
ew=4352
if aK&ew!=ew{goto p
}
aL=int32(*_u16(a,uint32(l0)+592))
aM=int32(*_u16(a,uint32(l0)+468))
ex=int32(*_u8(a,uint32(l0)+440))
if base.I32_popcnt(ex)!=1{N=aM
O=aL
goto h
}
switch base.I32_ctz(ex){case 0:goto aL
case 1:goto aM
case 2:goto aN
default:N=aM
O=aL
}
h: *_u16(a,uint32(l0)+464)=uint16(N)
*_u16(a,uint32(l0)+466)=uint16(N)
*_u16(a,uint32(l0)+462)=uint16(N)
if aK&33554432!=0{goto p
}
*_u16(a,uint32(l0)+588)=uint16(O)
*_u16(a,uint32(l0)+590)=uint16(O)
*_u16(a,uint32(l0)+586)=uint16(O)
p:r=aK
i:if r&896!=640{goto H
}
jr=int32(*_u8(a,uint32(l0)+440))
if jr==16{goto H
}
js=int32(*_u16(a,uint32(l0)+462))
bj=255
bk=32895
bl=16
jt=int32(uint32(js*bj+bk)>>(uint(bl)%32))
*_u16(a,uint32(l0)+462)=uint16(jt)
ju=int32(*_u16(a,uint32(l0)+464))
jv=int32(uint32(ju*bj+bk)>>(uint(bl)%32))
*_u16(a,uint32(l0)+464)=uint16(jv)
jw=int32(*_u16(a,uint32(l0)+466))
jx=int32(uint32(jw*bj+bk)>>(uint(bl)%32))
*_u16(a,uint32(l0)+466)=uint16(jx)
jy=int32(*_u16(a,uint32(l0)+468))
jz=int32(uint32(jy*bj+bk)>>(uint(bl)%32))
*_u16(a,uint32(l0)+468)=uint16(jz)
H:if r&67109888==0{goto q
}
if r&384!=128{goto q
}
jA=int32(*_u8(a,uint32(l0)+440))
if jA!=16{goto q
}
jB=int32(*_u16(a,uint32(l0)+462))
bm=257
jC=jB*bm
*_u16(a,uint32(l0)+462)=uint16(jC)
jD=int32(*_u16(a,uint32(l0)+464))
jE=jD*bm
*_u16(a,uint32(l0)+464)=uint16(jE)
jF=int32(*_u16(a,uint32(l0)+466))
jG=jF*bm
*_u16(a,uint32(l0)+466)=uint16(jG)
jH=int32(*_u16(a,uint32(l0)+468))
jI=jH*bm
*_u16(a,uint32(l0)+468)=uint16(jI)
q:jJ=int32(*_u16(a,uint32(l0)+468))
*_u16(a,uint32(l0)+478)=uint16(jJ)
nT= *_i64(a,uint32(l0)+460)
*_i64(a,uint32(l0)+470)=nT
if r&8192!=0{goto d
}
if r&6291456!=0{goto aO
}
eO=r
aP:if eO&128==0{goto I
}
jN= *_i32(a,uint32(l0)+532)
if uint32(jN-105001)<4294957295{goto d
}
jO= *_i32(a,uint32(l0)+528)
if uint32(jO-105001)<4294957295{goto d
}
jP=int32(*_u8(a,uint32(l0)+452))
if jP!=3{goto I
}
jQ= *_i32(a,uint32(l0)+456)
if uint32(jQ-105001)<4294957295{goto d
}
I:eP= *_i32(a,uint32(l0)+224)
if eP&8388608!=0{goto aQ
}
aO=eP
aR:if aO&128==0{J=aO
goto e
}
jT=int32(*_u8(a,uint32(l0)+439))
if jT!=3{J=aO
goto e
}
eQ=int32(*_u16(a,uint32(l0)+432))
if eQ!=0{goto aS
}
e2=aO
aT:cM=e2& -129
aU: *_i32(a,uint32(l0)+224)=cM
J=cM
e:if J&4104!=8{goto g
}
mn=int32(*_u8(a,uint32(l0)+439))
if mn!=3{goto g
}
*_i32(a,uint32(l0)+224)=J& -4105
h=int32(*_u16(a,uint32(l0)+424))
g3=int32(*_u8(a,uint32(l0)+568))
if 6<uint32((g3-1)&255){goto r
}
if h==0{goto r
}
g4=8-g3
g5=h&3
g6= *_i32(a,uint32(l0)+420)
g7=0
if 4<=uint32(h){goto aV
}
hc=g7
aW:by=g6+hc*3
hd=g5
aX:mw=int32(*_u8(a,uint32(by)))
mx=int32(uint32(mw)>>(uint(g4&65535)%32))
*_u8(a,uint32(by))=uint8(mx)
he=hd-1
if he!=0{by=by+3
hd=he
goto aX
}
r:hf=int32(*_u8(a,uint32(l0)+569))
if 6<uint32((hf-1)&255){goto s
}
if h==0{goto s
}
hg=8-hf
hh=h&3
hi= *_i32(a,uint32(l0)+420)
hj=0
if 4<=uint32(h){goto aY
}
ho=hj
aZ:bA=ho*3+hi+1
hp=hh
a0:mG=int32(*_u8(a,uint32(bA)))
mH=int32(uint32(mG)>>(uint(hg&65535)%32))
*_u8(a,uint32(bA))=uint8(mH)
hq=hp-1
if hq!=0{bA=bA+3
hp=hq
goto a0
}
s:hr=int32(*_u8(a,uint32(l0)+570))
if 6<uint32((hr-1)&255){goto g
}
if h==0{goto g
}
hs=8-hr
ht=h&3
hu= *_i32(a,uint32(l0)+420)
hv=0
if 4<=uint32(h){goto a1
}
hA=hv
a2:hB=ht
bC=hA*3+hu+2
a3:mQ=int32(*_u8(a,uint32(bC)))
mR=int32(uint32(mQ)>>(uint(hs&65535)%32))
*_u8(a,uint32(bC))=uint8(mR)
hC=hB-1
if hC!=0{hB=hC
bC=bC+3
goto a3
}
g:m.G0=a9+16
mS=int32(*_u8(a,uint32(l0)+436))
if mS!=0{goto a4
}
mV= *_i32(a,uint32(l0)+364)
*_i32(a,uint32(l0)+368)=mV
hJ= *_i32(a,uint32(l0)+360)
*_i32(a,uint32(l0)+380)=hJ
mW= *_i32(a,uint32(l0)+224)
as=mW
hK=hJ
a5:hL=int32(*_u8(a,uint32(l0)+442))
if as&4!=0{goto a6
}
cQ=hL
a7:at=cQ&255
if as&4096!=0{goto a8
}
if as&512==0{ab=at
goto t
}
*_i32(a,uint32(l0)+224)=as& -4609
ab=at
t:bD= *_i32(a,uint32(l0)+224)
hR=bD&32768
if hR==0{av=ab
goto u
}
m4=int32(*_u8(a,uint32(l0)+439))
switch m4{case 0:goto a9
default:av=ab
case 2,3:goto ba
}
u:if bD&16384==0{aw=av
goto v
}
if hR!=0{goto J
}
m5=int32(*_u16(a,uint32(l0)+432))
if int32(uint32(bD)>>12)&base.B2i32(m5!=0)!=0{goto J
}
cR=int32(*_u8(a,uint32(l0)+439))
if cR!=4{goto bb
}
J:if uint32(av)<17{goto bc
}
hV=64
bd:aw=hV
v:if bD&1048576!=0{goto be
}
ax=aw
bf:m8=0
*_u8(a,uint32(l0)+447)=uint8(m8)
*_u8(a,uint32(l0)+446)=uint8(ax)
cS=7
cT=3
h0=(hK+cS)& -8
if uint32(cS)<uint32(ax){goto bg
}
h1=int32(uint32(ax*h0)>>(uint(cT)%32))
bh:a8=int32(uint32(ax+cS)>>(uint(cT)%32))+h1+49
m9= *_i32(a,uint32(l0)+816)
if uint32(m9)<uint32(a8){goto bi
}
bj:h7= *_i32(a,uint32(l0)+376)
if h7!= -1{goto bk
}
Fn25806(m,l0,8402077)
a=m.M
nq=m.ExcPending
if nq!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
F:dF=100000
dG=dF
bI=dF
goto az
aq:dB=base.I32_trunc_sat_f64_s(cU)
goto ar
as:dC=dB
goto at
K:iH= *_i32(a,uint32(l0)+224)
dI=K
ba=iH|8192
goto aB
bl:iG= *_i32(a,uint32(a9)+12)
*_i32(a,uint32(l0)+528)=K
*_i32(a,uint32(l0)+532)=n
if base.B2i32(uint32(iG-105001)<4294957295)==0{dH=K
goto aA
}
goto K
au:if n==0{bG=l
goto L
}
if K==0{bG=l
goto L
}
cV=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(n),base.F64_convert_i32_s(K)),float64(100000)),float64(0.5)))
if base.F64_le(cV,float64(2.147483647e+09))==0{bH=l
goto M
}
if base.F64_ge(cV,float64(-2.147483648e+09))==0{bH=l
goto M
}
bG=base.I32_trunc_sat_f64_s(cV)
L: *_i32(a,uint32(a9+12))=bG
bH=1
M:if bH!=0{goto bl
}
*_i32(a,uint32(l0)+528)=K
*_i32(a,uint32(l0)+532)=n
goto K
av:dD=base.I32_trunc_sat_f64_s(cW)
goto aw
ax:dE=dD
goto ay
aC:iJ=0
*_u16(a,uint32(l0)+432)=uint16(iJ)
*_i32(a,uint32(l0)+224)=ba& -41943425
iK= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=iK& -8193
goto aD
aE:dK=dJ& -8388609
*_i32(a,uint32(l0)+224)=dK
iL= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=iL& -8193
bJ=dK
goto aF
aG:iM=m.G0
ac=iM-48
m.G0=ac
iN=int32(*_u8(a,uint32(l0)+733))
if iN!=0{goto c
}
dL= *_i32(a,uint32(l0)+356)
if base.B2i32(dL&65536==0)&base.B2i32(dL&8388672!=64)!=0{goto N
}
t=ac+12
b=l0+492
A= *_i32(a,uint32(b))
if 110000<uint32(A){goto a
}
ay= *_i32(a,uint32(b)+4)
if ay<0{goto a
}
if 110000-A<ay{goto a
}
ad= *_i32(a,uint32(b)+8)
if 110000<uint32(ad){goto a
}
az= *_i32(a,uint32(b)+12)
if az<0{goto a
}
if 110000-ad<az{goto a
}
d= *_i32(a,uint32(b)+16)
if 110000<uint32(d){goto a
}
i= *_i32(a,uint32(b)+20)
if i<0{goto a
}
if 110000-d<i{goto a
}
aA= *_i32(a,uint32(b)+24)
if 110000<uint32(aA){goto a
}
o= *_i32(a,uint32(b)+28)
if o<5{goto a
}
if 110000-aA<o{goto a
}
dM=ay-i
dN=ad-d
iO=base.B2i32(ad==d)
if ad==d{B=l
goto O
}
if ay==i{B=l
goto O
}
cX=base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dN),base.F64_convert_i32_s(dM)),float64(0.125)),float64(0.5)))
if base.F64_gt(cX,float64(2.147483647e+09))!=0{goto a
}
if base.F64_lt(cX,float64(-2.147483648e+09))!=0{goto a
}
B=base.I32_trunc_sat_f64_s(cX)
O:dO=A-d
dP=az-i
iP=base.B2i32(A==d)
if A==d{L=B
goto w
}
if az==i{L=B
goto w
}
cY=base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dO),base.F64_convert_i32_s(dP)),float64(0.125)),float64(0.5)))
if base.F64_gt(cY,float64(2.147483647e+09))!=0{goto a
}
if base.F64_lt(cY,float64(-2.147483648e+09))!=0{goto a
}
aB=base.I32_trunc_sat_f64_s(cY)
if 0<aB{goto bm
}
if 0<=aB{L=B
goto w
}
if aB+2147483647<B{goto a
}
bn:L=B-aB
w:dQ=o-i
dR=0
if ad==d{C=dR
goto P
}
if i==o{C=dR
goto P
}
cZ=base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dN),base.F64_convert_i32_s(dQ)),float64(0.125)),float64(0.5)))
if base.F64_gt(cZ,float64(2.147483647e+09))!=0{goto a
}
if base.F64_lt(cZ,float64(-2.147483648e+09))!=0{goto a
}
C=base.I32_trunc_sat_f64_s(cZ)
P:dS=aA-d
if az==i{aD=C
goto x
}
if d==aA{aD=C
goto x
}
c0=base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dP),base.F64_convert_i32_s(dS)),float64(0.125)),float64(0.5)))
if base.F64_gt(c0,float64(2.147483647e+09))!=0{goto a
}
if base.F64_lt(c0,float64(-2.147483648e+09))!=0{goto a
}
aC=base.I32_trunc_sat_f64_s(c0)
if 0<aC{goto bo
}
if 0<=aC{aD=C
goto x
}
if aC+2147483647<C{goto Q
}
bp:aD=C-aC
x:if aD==0{goto a
}
dT=aD
dU=1
bq:if L!=0{goto br
}
bK=0
bs:if dU&base.B2i32(o<bK)==0{goto a
}
dV=0
if ay==i{D=dV
goto R
}
if d==aA{D=dV
goto R
}
c2=base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dM),base.F64_convert_i32_s(dS)),float64(0.125)),float64(0.5)))
if base.F64_gt(c2,float64(2.147483647e+09))!=0{goto a
}
if base.F64_lt(c2,float64(-2.147483648e+09))!=0{goto a
}
D=base.I32_trunc_sat_f64_s(c2)
R:if A==d{aF=D
goto y
}
if i==o{aF=D
goto y
}
c3=base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dO),base.F64_convert_i32_s(dQ)),float64(0.125)),float64(0.5)))
if base.F64_gt(c3,float64(2.147483647e+09))!=0{goto a
}
if base.F64_lt(c3,float64(-2.147483648e+09))!=0{goto a
}
aE=base.I32_trunc_sat_f64_s(c3)
if 0<aE{goto bt
}
if 0<=aE{aF=D
goto y
}
if aE+2147483647<D{goto S
}
bu:aF=D-aE
y:if aF!=0{dW=aF
dX=1
goto T
}
a:el=1
bv:if el!=0{goto N
}
bb= *_i32(a,uint32(ac)+16)
if bb<0{goto c
}
bc= *_i32(a,uint32(ac)+40)
bd= *_i32(a,uint32(ac)+28)
be=bc+(bd+bb)
if be<=0{goto c
}
if bb!=0{goto bw
}
p=l
bx:if bd<0{goto c
}
if 32768<uint32(p){goto c
}
if bd!=0{goto by
}
q=0
bz:if bc<0{goto c
}
if 32768<uint32(q){goto c
}
if bc==0{goto bA
}
dj=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bc),float64(32768)),base.F64_convert_i32_u(be)),float64(0.5)))
if base.F64_le(dj,float64(2.147483647e+09))==0{goto c
}
if base.F64_ge(dj,float64(-2.147483648e+09))==0{goto c
}
em=base.I32_trunc_sat_f64_s(dj)
if 32768<uint32(em){goto c
}
F=em
bB:aH=q+p+F
if 32769<uint32(aH){goto c
}
if base.B2i32(aH!=32769)&base.B2i32(32767<uint32(aH))!=0{aI=q
bg=F
aJ=p
goto z
}
if aH==32769{goto bC
}
bf=base.B2i32(uint32(aH)<32768)
bD:if uint32(q)<uint32(p){goto U
}
if uint32(q)<uint32(F){goto U
}
aI=q+bf
bg=F
aJ=p
z:if aI+aJ+bg!=32768{goto bE
}
*_u16(a,uint32(l0)+734)=uint16(aJ)
en=aI
bF: *_u16(a,uint32(l0)+736)=uint16(en)
c:m.G0=ac+48
i0= *_i32(a,uint32(l0)+224)
v=i0
goto aH
bE:Fn25806(m,l0,8538843)
a=m.M
iZ=m.ExcPending
if iZ!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
N:iY=6968
*_u16(a,uint32(l0)+734)=uint16(iY)
en=23434
goto bF
bm:if B<aB-2147483647{goto a
}
goto bn
Q:dT=50000
dU=0
goto bq
bo:if aC-2147483647<=C{goto bp
}
goto Q
br:c1=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(o),base.F64_convert_i32_s(L)),base.F64_convert_i32_s(dT)),float64(0.5)))
if base.F64_le(c1,float64(2.147483647e+09))==0{goto a
}
if base.F64_ge(c1,float64(-2.147483648e+09))==0{goto a
}
bK=base.I32_trunc_sat_f64_s(c1)
goto bs
T:if L!=0{goto bG
}
bL=0
bH:if dX&base.B2i32(o<bL)==0{goto a
}
dY=0
c5=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),base.F64_convert_i32_u(o)),float64(0.5)))
if base.F64_ge(c5,float64(-2.147483648e+09))!=0{goto bI
}
dZ=dY
bJ:if base.F64_le(c5,float64(2.147483647e+09))!=0{goto bK
}
E=0
bL:bE=base.F64_convert_i32_u(bK)
c6=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),bE),float64(0.5)))
if base.F64_ge(c6,float64(-2.147483648e+09))!=0{goto bM
}
d0=0
bN:if base.F64_le(c6,float64(2.147483647e+09))!=0{goto bO
}
u=0
bP:if 0<u{goto bQ
}
if 0<=u{ae=E
bM=dY
goto V
}
iR=base.B2i32(u+2147483647<E)
if u+2147483647<E{goto bR
}
d2=E-u
bS:ae=d2
bM=iR
V:bF=base.F64_convert_i32_u(bL)
c7=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),bF),float64(0.5)))
if base.F64_ge(c7,float64(-2.147483648e+09))!=0{goto bT
}
d3=0
bU:if base.F64_le(c7,float64(2.147483647e+09))!=0{goto bV
}
af=0
bW:if 0<af{goto bX
}
if 0<=af{aG=ae
goto W
}
if ae<=af+2147483647{goto X
}
goto a
S:dW=50000
dX=0
goto T
bt:if aE-2147483647<=D{goto bu
}
goto S
bG:c4=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(o),base.F64_convert_i32_s(L)),base.F64_convert_i32_s(dW)),float64(0.5)))
if base.F64_le(c4,float64(2.147483647e+09))==0{goto a
}
if base.F64_ge(c4,float64(-2.147483648e+09))==0{goto a
}
bL=base.I32_trunc_sat_f64_s(c4)
goto bH
bI:dZ=base.I32_trunc_sat_f64_s(c5)
goto bJ
bK:E=dZ
goto bL
bM:d0=base.I32_trunc_sat_f64_s(c6)
goto bN
bO:u=d0
goto bP
bQ:iQ=base.B2i32(E<u-2147483647)
if E<u-2147483647{goto bY
}
d1=E-u
bZ:ae=d1
bM=iQ
goto V
bY:d1=50000
goto bZ
bR:d2=50000
goto bS
W:if bM|base.B2i32(aG<=0)!=0{goto a
}
if A!=0{goto b0
}
d4=0
b1: *_i32(a,uint32(t))=d4
d5= *_i32(a,uint32(b)+4)
if d5!=0{goto b2
}
d6=0
b3: *_i32(a,uint32(t)+4)=d6
iS= *_i32(a,uint32(b)+4)
iT= *_i32(a,uint32(b))
d7=iS+iT
if d7!=100000{goto b4
}
d8=0
b5: *_i32(a,uint32(t)+8)=d8
d9= *_i32(a,uint32(b)+8)
if d9!=0{goto b6
}
ea=0
b7: *_i32(a,uint32(t)+12)=ea
eb= *_i32(a,uint32(b)+12)
if eb!=0{goto b8
}
ec=0
b9: *_i32(a,uint32(t)+16)=ec
iU= *_i32(a,uint32(b)+12)
iV= *_i32(a,uint32(b)+8)
ed=iU+iV
if ed!=100000{goto ca
}
ee=0
cb: *_i32(a,uint32(t)+20)=ee
ef= *_i32(a,uint32(b)+16)
if ef!=0{goto cc
}
eg=0
cd: *_i32(a,uint32(t)+24)=eg
eh= *_i32(a,uint32(b)+20)
if eh!=0{goto ce
}
ei=0
cf: *_i32(a,uint32(t)+28)=ei
iW= *_i32(a,uint32(b)+20)
iX= *_i32(a,uint32(b)+16)
ej=iW+iX
if ej!=100000{goto cg
}
ek=0
ch: *_i32(a,uint32(t)+32)=ek
el=0
goto bv
X:aG=ae-af
goto W
bT:d3=base.I32_trunc_sat_f64_s(c7)
goto bU
bV:af=d3
goto bW
bX:if ae<af-2147483647{goto a
}
goto X
b0:c8=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(A),float64(100000)),bE),float64(0.5)))
if base.F64_le(c8,float64(2.147483647e+09))==0{goto a
}
if base.F64_ge(c8,float64(-2.147483648e+09))==0{goto a
}
d4=base.I32_trunc_sat_f64_s(c8)
goto b1
b2:c9=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(d5),float64(100000)),bE),float64(0.5)))
if base.F64_le(c9,float64(2.147483647e+09))==0{goto a
}
if base.F64_ge(c9,float64(-2.147483648e+09))==0{goto a
}
d6=base.I32_trunc_sat_f64_s(c9)
goto b3
b4:da=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(100000-d7),float64(100000)),bE),float64(0.5)))
if base.F64_le(da,float64(2.147483647e+09))==0{goto a
}
if base.F64_ge(da,float64(-2.147483648e+09))==0{goto a
}
d8=base.I32_trunc_sat_f64_s(da)
goto b5
b6:db=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(d9),float64(100000)),bF),float64(0.5)))
if base.F64_le(db,float64(2.147483647e+09))==0{goto a
}
if base.F64_ge(db,float64(-2.147483648e+09))==0{goto a
}
ea=base.I32_trunc_sat_f64_s(db)
goto b7
b8:dc=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(eb),float64(100000)),bF),float64(0.5)))
if base.F64_le(dc,float64(2.147483647e+09))==0{goto a
}
if base.F64_ge(dc,float64(-2.147483648e+09))==0{goto a
}
ec=base.I32_trunc_sat_f64_s(dc)
goto b9
ca:dd=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(100000-ed),float64(100000)),bF),float64(0.5)))
if base.F64_le(dd,float64(2.147483647e+09))==0{goto a
}
if base.F64_ge(dd,float64(-2.147483648e+09))==0{goto a
}
ee=base.I32_trunc_sat_f64_s(dd)
goto cb
cc:de=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aG),base.F64_convert_i32_s(ef)),float64(100000)),float64(0.5)))
if base.F64_gt(de,float64(2.147483647e+09))!=0{goto a
}
if base.F64_lt(de,float64(-2.147483648e+09))!=0{goto a
}
eg=base.I32_trunc_sat_f64_s(de)
goto cd
ce:df=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aG),base.F64_convert_i32_s(eh)),float64(100000)),float64(0.5)))
if base.F64_gt(df,float64(2.147483647e+09))!=0{goto a
}
if base.F64_lt(df,float64(-2.147483648e+09))!=0{goto a
}
ei=base.I32_trunc_sat_f64_s(df)
goto cf
cg:dg=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aG),base.F64_convert_i32_s(100000-ej)),float64(100000)),float64(0.5)))
if base.F64_gt(dg,float64(2.147483647e+09))!=0{goto a
}
if base.F64_lt(dg,float64(-2.147483648e+09))!=0{goto a
}
ek=base.I32_trunc_sat_f64_s(dg)
goto ch
bw:dh=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bb),float64(32768)),base.F64_convert_i32_u(be)),float64(0.5)))
if base.F64_le(dh,float64(2.147483647e+09))==0{goto c
}
if base.F64_ge(dh,float64(-2.147483648e+09))==0{goto c
}
p=base.I32_trunc_sat_f64_s(dh)
goto bx
by:di=base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bd),float64(32768)),base.F64_convert_i32_u(be)),float64(0.5)))
if base.F64_le(di,float64(2.147483647e+09))==0{goto c
}
if base.F64_ge(di,float64(-2.147483648e+09))==0{goto c
}
q=base.I32_trunc_sat_f64_s(di)
goto bz
bA:F=0
goto bB
bC:bf= -1
goto bD
U:if uint32(p)<uint32(q){goto ci
}
if!(uint32(p)<uint32(F)){aI=q
bg=F
aJ=bf+p
goto z
}
ci:aI=q
bg=F+bf
aJ=p
goto z
b:return
aI:i1=int32(*_u8(a,uint32(l0)+439))
if i1&2!=0{goto f
}
i2= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=i2|2048
goto f
A:eD=4352
if P&eD!=eD{r=P
goto i
}
jb= *_i32(a,uint32(l0)+420)
jc=int32(*_u8(a,uint32(l0)+460))
bS=jb+jc*3
jd=int32(*_u8(a,uint32(bS)))
*_u16(a,uint32(l0)+462)=uint16(jd)
je=int32(*_u8(a,uint32(bS)+1))
*_u16(a,uint32(l0)+464)=uint16(je)
jf=int32(*_u8(a,uint32(bS)+2))
*_u16(a,uint32(l0)+466)=uint16(jf)
if P&34078720!=524288{r=P
goto i
}
if ag==0{r=P
goto i
}
eE=ag&3
eF= *_i32(a,uint32(l0)+580)
eG=0
if 4<=uint32(ag){goto cj
}
eK=eG
ck:eL=eE
bi=eK+eF
cl:jo=int32(*_u8(a,uint32(bi)))
jp=jo^ -1
*_u8(a,uint32(bi))=uint8(jp)
eM=1
eN=eL-eM
if eN!=0{eL=eN
bi=bi+eM
goto cl
}
cm:jq= *_i32(a,uint32(l0)+224)
r=jq
goto i
Y:eC=eB& -8388993
*_i32(a,uint32(l0)+224)=eC
P=eC
goto A
cn:ja= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=ja& -8193
eB=v
goto Y
aJ:ag=int32(*_u16(a,uint32(l0)+432))
if ag==0{goto cn
}
i6= *_i32(a,uint32(l0)+580)
ep=ag
bP=i6
eq=l
co:er=int32(*_u8(a,uint32(bP)))
if er!=255{goto cp
}
bQ=eq
cq:es=1
et=ep-es
if et!=0{ep=et
bP=bP+es
eq=bQ
goto co
}
bR=v& -8388609
*_i32(a,uint32(l0)+224)=bR
i7= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=i7& -8193
if bQ!=0{P=bR
goto A
}
eB=bR
goto Y
cp:if er!=0{P=v
goto A
}
bQ=1
goto cq
aK:aK=v
goto G
aN:eA=17
N=aM*eA
O=aL*eA
goto h
aM:ez=85
N=aM*ez
O=aL*ez
goto h
aL:ey=255
N=aM*ey
O=aL*ey
goto h
cj:bT=eG
cr:aN=bT+eF
jg=int32(*_u8(a,uint32(aN)))
bh= -1
jh=jg^bh
*_u8(a,uint32(aN))=uint8(jh)
eH=aN+1
ji=int32(*_u8(a,uint32(eH)))
jj=ji^bh
*_u8(a,uint32(eH))=uint8(jj)
eI=aN+2
jk=int32(*_u8(a,uint32(eI)))
jl=jk^bh
*_u8(a,uint32(eI))=uint8(jl)
eJ=aN+3
jm=int32(*_u8(a,uint32(eJ)))
jn=jm^bh
*_u8(a,uint32(eJ))=uint8(jn)
bU=bT+4
if ag&65532!=bU{bT=bU
goto cr
}
if eE==0{goto cm
}
eK=bU
goto ck
d:j3=int32(*_u8(a,uint32(l0)+440))
j4= *_i32(a,uint32(l0)+544)
if j4==0{goto cs
}
ct:Fn25808(m,l0,8497710)
a=m.M
j6=m.ExcPending
if j6!=0{goto b
}
Fn25804(m,l0)
a=m.M
j7=m.ExcPending
if j7!=0{goto b
}
cu:b0= *_i32(a,uint32(l0)+532)
ia=base.F64_convert_i32_s(b0)
dk=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),ia),float64(0.5)))
if base.F64_ge(dk,float64(-2.147483648e+09))!=0{goto cv
}
e3=0
cw:e4= *_i32(a,uint32(l0)+528)
if e4<=0{goto cx
}
ib=base.F64_convert_i32_u(e4)
dl=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),ib),float64(0.5)))
if base.F64_ge(dl,float64(-2.147483648e+09))!=0{goto cy
}
e5=0
cz:if base.F64_le(dl,float64(2.147483647e+09))!=0{goto cA
}
b1=0
cB:if b0==0{goto B
}
dm=base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15),ib),ia),float64(0.5)))
if base.F64_le(dm,float64(2.147483647e+09))==0{goto B
}
if base.F64_ge(dm,float64(-2.147483648e+09))==0{goto B
}
aP=b1
ai=base.I32_trunc_sat_f64_s(dm)
Z:if base.F64_le(dk,float64(2.147483647e+09))!=0{goto cC
}
bo=0
cD:if j3<=8{goto cE
}
ku=int32(*_u8(a,uint32(l0)+439))
if ku&2!=0{goto cF
}
kv=int32(*_u8(a,uint32(l0)+571))
b6=kv
cG:if uint32((b6-1)&255)<15{goto cH
}
b7=0
cI:fB=b7&255
if uint32(fB)<=5{goto cJ
}
fC=fB
cK:kw= *_i32(a,uint32(l0)+224)
fD=kw&67109888
if fD!=0{goto cL
}
fE=b7
cM:fF=fE&255
if 8<=uint32(fF){goto cN
}
x=fF
cO: *_i32(a,uint32(l0)+524)=x
if fD!=0{goto cP
}
Fn25805(m,l0,l0+548,x,ai)
a=m.M
kL=m.ExcPending
if kL!=0{goto b
}
C:kM= *_i32(a,uint32(l0)+224)
if kM&6291584==0{goto j
}
Fn25805(m,l0,l0+564,x,bo)
a=m.M
kN=m.ExcPending
if kN!=0{goto b
}
Fn25805(m,l0,l0+560,x,aP)
a=m.M
kO=m.ExcPending
if kO!=0{goto b
}
j:W= *_i32(a,uint32(l0)+224)
if W&128!=0{goto cQ
}
l4=int32(*_u8(a,uint32(l0)+439))
if l4!=3{J=W
goto e
}
if W&6291456!=0{goto cR
}
gT=0
cS:if gT!=0{J=W
goto e
}
a7=int32(*_u16(a,uint32(l0)+424))
if a7==0{goto aa
}
gU= *_i32(a,uint32(l0)+420)
z= *_i32(a,uint32(l0)+544)
if a7!=1{goto cT
}
g2=l
cU:ar=gU+g2*3
mh=int32(*_u8(a,uint32(ar)))
mi=int32(*_u8(a,uint32(z+mh)))
*_u8(a,uint32(ar))=uint8(mi)
mj=int32(*_u8(a,uint32(ar)+1))
mk=int32(*_u8(a,uint32(z+mj)))
*_u8(a,uint32(ar)+1)=uint8(mk)
ml=int32(*_u8(a,uint32(ar)+2))
mm=int32(*_u8(a,uint32(z+ml)))
*_u8(a,uint32(ar)+2)=uint8(mm)
aa:cM=W& -8321
goto aU
aO:jK= *_i32(a,uint32(l0)+532)
if uint32(jK-105001)<4294957295{goto d
}
jL= *_i32(a,uint32(l0)+528)
if uint32(jL-105001)<4294957295{goto d
}
jM= *_i32(a,uint32(l0)+224)
eO=jM
goto aP
aQ:jR= *_i32(a,uint32(l0)+528)
if uint32(jR-105001)<4294957295{goto d
}
jS= *_i32(a,uint32(l0)+224)
aO=jS
goto aR
aS:eR=int32(*_u8(a,uint32(l0)+466))
eS=int32(*_u8(a,uint32(l0)+464))
eT=int32(*_u8(a,uint32(l0)+462))
jU= *_i32(a,uint32(l0)+420)
bV=0
w=jU
cV:jV= *_i32(a,uint32(l0)+580)
bW=jV+bV
bn=int32(*_u8(a,uint32(bW)))
if bn==255{goto ab
}
if bn==0{goto cW
}
bX=255
jW=int32(*_u8(a,uint32(w)))
bY=128
eU=eT*(bn^bX)+jW*bn+bY
bZ=65280
ah=8
jX=int32(uint32(int32(uint32(eU&bZ)>>(uint(ah)%32))+eU)>>(uint(ah)%32))
*_u8(a,uint32(w))=uint8(jX)
eV=w+1
eW=int32(*_u8(a,uint32(bW)))
jY=int32(*_u8(a,uint32(eV)))
eX=eS*(eW^bX)+eW*jY+bY
jZ=int32(uint32(int32(uint32(eX&bZ)>>(uint(ah)%32))+eX)>>(uint(ah)%32))
*_u8(a,uint32(eV))=uint8(jZ)
eY=w+2
eZ=int32(*_u8(a,uint32(bW)))
j0=int32(*_u8(a,uint32(eY)))
e0=eR*(eZ^bX)+eZ*j0+bY
j1=int32(uint32(int32(uint32(e0&bZ)>>(uint(ah)%32))+e0)>>(uint(ah)%32))
*_u8(a,uint32(eY))=uint8(j1)
ab:e1=bV+1
if eQ!=e1{bV=e1
w=w+3
goto cV
}
j2= *_i32(a,uint32(l0)+224)
e2=j2
goto aT
cW: *_u8(a,uint32(w))=uint8(eT)
*_u8(a,uint32(w+2))=uint8(eR)
*_u8(a,uint32(w+1))=uint8(eS)
goto ab
cs:j5= *_i32(a,uint32(l0)+548)
if j5==0{goto cu
}
goto ct
cv:e3=base.I32_trunc_sat_f64_s(dk)
goto cw
cx:aP=b0
ai=100000
goto Z
cy:e5=base.I32_trunc_sat_f64_s(dl)
goto cz
cA:b1=e5
goto cB
B:aP=b1
ai=0
goto Z
cC:bo=e3
goto cD
cE:b2=Fn25826(m,l0,256)
a=m.M
j8=m.ExcPending
if j8!=0{goto b
}
*_i32(a,uint32(l0)+544)=b2
if uint32(ai-95000)<=10000{goto cX
}
aQ=0
dn=float64(0)
cY:if uint32(aQ-1)<=253{goto cZ
}
fd=aQ
c0: *_u8(a,uint32(aQ+b2))=uint8(fd)
fe=aQ+1
if fe!=256{aQ=fe
dn=base.F64_add(dn,float64(1))
goto cY
}
c1:kf= *_i32(a,uint32(l0)+224)
if kf&6291584==0{goto j
}
b3=Fn25826(m,l0,256)
a=m.M
kg=m.ExcPending
if kg!=0{goto b
}
*_i32(a,uint32(l0)+556)=b3
if uint32(bo-95000)<=10000{goto c2
}
aR=0
do=float64(0)
c3:if uint32(aR-1)<=253{goto c4
}
fm=aR
c5: *_u8(a,uint32(aR+b3))=uint8(fm)
fn=aR+1
if fn!=256{aR=fn
do=base.F64_add(do,float64(1))
goto c3
}
c6:b4=Fn25826(m,l0,256)
a=m.M
kn=m.ExcPending
if kn!=0{goto b
}
*_i32(a,uint32(l0)+552)=b4
if uint32(aP-95000)<=10000{goto c7
}
aS=0
dp=float64(0)
c8:if uint32(aS-1)<=253{goto c9
}
fv=aS
da: *_u8(a,uint32(aS+b4))=uint8(fv)
fw=aS+1
if fw!=256{aS=fw
dp=base.F64_add(dp,float64(1))
goto c8
}
goto j
cX:aj=7
db:G=aj+b2
*_u8(a,uint32(G))=uint8(aj)
e6=1
e7=7
Q=aj-e7
e8=6
j9=Q+e8
*_u8(a,uint32(G-e6))=uint8(j9)
e9=2
fa=5
ka=Q+fa
*_u8(a,uint32(G-e9))=uint8(ka)
fb=3
fc=4
kb=Q+fc
*_u8(a,uint32(G-fb))=uint8(kb)
kc=Q+fb
*_u8(a,uint32(G-fc))=uint8(kc)
kd=Q+e9
*_u8(a,uint32(G-fa))=uint8(kd)
ke=Q+e6
*_u8(a,uint32(G-e8))=uint8(ke)
*_u8(a,uint32(G-e7))=uint8(Q)
if aj!=255{aj=aj+8
goto db
}
goto c1
cZ:ic=float64(255)
nt=Fn37887(m,base.F64_div(dn,ic),base.F64_mul(base.F64_convert_i32_s(ai),float64(1e-05)))
a=m.M
fd=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nt,ic),float64(0.5))))
goto c0
c2:ak=7
dc:H=ak+b3
*_u8(a,uint32(H))=uint8(ak)
ff=1
fg=7
R=ak-fg
fh=6
kh=R+fh
*_u8(a,uint32(H-ff))=uint8(kh)
fi=2
fj=5
ki=R+fj
*_u8(a,uint32(H-fi))=uint8(ki)
fk=3
fl=4
kj=R+fl
*_u8(a,uint32(H-fk))=uint8(kj)
kk=R+fk
*_u8(a,uint32(H-fl))=uint8(kk)
kl=R+fi
*_u8(a,uint32(H-fj))=uint8(kl)
km=R+ff
*_u8(a,uint32(H-fh))=uint8(km)
*_u8(a,uint32(H-fg))=uint8(R)
if ak!=255{ak=ak+8
goto dc
}
goto c6
c4:id=float64(255)
nu=Fn37887(m,base.F64_div(do,id),base.F64_mul(base.F64_convert_i32_s(bo),float64(1e-05)))
a=m.M
fm=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nu,id),float64(0.5))))
goto c5
c7:al=7
dd:I=al+b4
*_u8(a,uint32(I))=uint8(al)
fo=1
fp=7
S=al-fp
fq=6
ko=S+fq
*_u8(a,uint32(I-fo))=uint8(ko)
fr=2
fs=5
kp=S+fs
*_u8(a,uint32(I-fr))=uint8(kp)
ft=3
fu=4
kq=S+fu
*_u8(a,uint32(I-ft))=uint8(kq)
kr=S+ft
*_u8(a,uint32(I-fu))=uint8(kr)
ks=S+fr
*_u8(a,uint32(I-fs))=uint8(ks)
kt=S+fo
*_u8(a,uint32(I-fq))=uint8(kt)
*_u8(a,uint32(I-fp))=uint8(S)
if base.B2i32(al==255)==0{al=al+8
goto dd
}
goto j
c9:ie=float64(255)
nv=Fn37887(m,base.F64_div(dp,ie),base.F64_mul(base.F64_convert_i32_s(aP),float64(1e-05)))
a=m.M
fv=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nv,ie),float64(0.5))))
goto da
cF:fx=int32(*_u8(a,uint32(l0)+570))
fy=int32(*_u8(a,uint32(l0)+569))
fz=int32(*_u8(a,uint32(l0)+568))
if uint32(fz)<uint32(fy){goto de
}
b5=fz
df:if uint32(b5)<uint32(fx){goto dg
}
fA=b5
dh:b6=fA
goto cG
de:b5=fy
goto df
dg:fA=fx
goto dh
cH:b7=16-b6
goto cI
cJ:fC=5
goto cK
cL:fE=fC
goto cM
cN:x=8
goto cO
cP:f=Fn25825(m,l0,int32(base.Ui32(int32(1024))>>(uint(x)%32)))
a=m.M
kx=m.ExcPending
if kx!=0{goto b
}
*_i32(a,uint32(l0)+548)=f
j=8-x
b8=f
b9=1
di:ky=Fn25826(m,l0,512)
a=m.M
kz=m.ExcPending
if kz!=0{goto b
}
*_i32(a,uint32(b8))=ky
if int32(uint32(b9)>>(uint(j)%32))==0{b8=b8+4
b9=b9+1
goto di
}
dq=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),base.F64_convert_i32_s(ai)),float64(0.5)))
if base.F64_ge(dq,float64(-2.147483648e+09))!=0{goto dj
}
ig=float64(0)
dk:if base.F64_le(dq,float64(2.147483647e+09))!=0{goto dl
}
ih=float64(0)
dm:s=int32(base.Ui32(int32(255))>>(uint(x)%32))
aT=int32(base.Ui32(int32(65536))>>(uint(x)%32))
am=0
ca=l
dn:an=ca*257
fG=65535
ii=float64(65535)
nw=Fn37887(m,base.F64_div(base.F64_convert_i32_u(an&fG+128),ii),ih)
a=m.M
bp=base.I32_div_u_s((aT-1)*base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nw,ii),float64(0.5))))+32768,fG)
if uint32(am)<=uint32(bp){goto do
}
U=am
dp:fP=ca+1
if fP!=255{am=U
ca=fP
goto dn
}
if uint32(aT)<=uint32(U){goto C
}
fQ=(aT-U)&3
if fQ!=0{goto dq
}
fU=U
dr:if 4294967292<uint32(U-aT){goto C
}
V=fU
ds:aW=2
kH= *_i32(a,uint32(f+s&V<<(uint(aW)%32)))
aX=1
bs=65535
*_u16(a,uint32(kH+int32(uint32(V)>>(uint(j)%32))<<(uint(aX)%32)))=uint16(bs)
fV=V+aX
kI= *_i32(a,uint32(f+fV&s<<(uint(aW)%32)))
*_u16(a,uint32(kI+int32(uint32(fV)>>(uint(j)%32))<<(uint(aX)%32)))=uint16(bs)
fW=V+aW
kJ= *_i32(a,uint32(f+fW&s<<(uint(aW)%32)))
*_u16(a,uint32(kJ+int32(uint32(fW)>>(uint(j)%32))<<(uint(aX)%32)))=uint16(bs)
fX=V+3
kK= *_i32(a,uint32(f+fX&s<<(uint(aW)%32)))
*_u16(a,uint32(kK+int32(uint32(fX)>>(uint(j)%32))<<(uint(aX)%32)))=uint16(bs)
fY=V+4
if fY!=aT{V=fY
goto ds
}
goto C
dj:ig=base.F64_mul(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dq)),float64(1e-05))
goto dk
dl:ih=ig
goto dm
do:fH=bp-am
fI=(fH+1)&3
if fI!=0{goto dt
}
fM=am
du:if 3<=uint32(fH){goto dv
}
dw:U=bp+1
goto dp
dt:bq=am
fJ=fI
dx:kA= *_i32(a,uint32(f+bq&s<<2))
cb=1
*_u16(a,uint32(kA+int32(uint32(bq)>>(uint(j)%32))<<(uint(cb)%32)))=uint16(an)
fK=bq+cb
fL=fJ-cb
if fL!=0{bq=fK
fJ=fL
goto dx
}
fM=fK
goto du
dv:T=fM
dy:aU=2
kB= *_i32(a,uint32(f+T&s<<(uint(aU)%32)))
aV=1
*_u16(a,uint32(kB+int32(uint32(T)>>(uint(j)%32))<<(uint(aV)%32)))=uint16(an)
fN=T+aV
kC= *_i32(a,uint32(f+fN&s<<(uint(aU)%32)))
*_u16(a,uint32(kC+int32(uint32(fN)>>(uint(j)%32))<<(uint(aV)%32)))=uint16(an)
fO=T+aU
kD= *_i32(a,uint32(f+fO&s<<(uint(aU)%32)))
*_u16(a,uint32(kD+int32(uint32(fO)>>(uint(j)%32))<<(uint(aV)%32)))=uint16(an)
cc=T+3
kE= *_i32(a,uint32(f+cc&s<<(uint(aU)%32)))
*_u16(a,uint32(kE+int32(uint32(cc)>>(uint(j)%32))<<(uint(aV)%32)))=uint16(an)
if cc!=bp{T=T+4
goto dy
}
goto dw
dq:br=U
fR=fQ
dz:kF= *_i32(a,uint32(f+s&br<<2))
cd=1
kG=65535
*_u16(a,uint32(kF+int32(uint32(br)>>(uint(j)%32))<<(uint(cd)%32)))=uint16(kG)
fS=br+cd
fT=fR-cd
if fT!=0{br=fS
fR=fT
goto dz
}
fU=fS
goto dr
cQ:if W&6291456!=0{goto dA
}
dB:kQ=int32(*_u8(a,uint32(l0)+439))
if kQ==3{goto dC
}
lB=int32(*_u8(a,uint32(l0)+452))
switch lB-1{case 0:goto dD
case 1:goto dE
case 2:goto dF
default:}
Fn25806(m,l0,8922591)
a=m.M
lE=m.ExcPending
if lE!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
dA:Fn25808(m,l0,8423988)
a=m.M
kP=m.ExcPending
if kP!=0{goto b
}
goto dB
dC:fZ=int32(*_u16(a,uint32(l0)+424))
kR= *_i32(a,uint32(l0)+420)
ce=100000
kS=int32(*_u8(a,uint32(l0)+452))
switch kS-1{case 0:goto dG
case 1:goto dH
case 2:goto dI
default:ao=ce
ap=ce
}
ac:bt=int32(*_u16(a,uint32(l0)+462))
if uint32(ap-105001)<4294957295{goto dJ
}
k1=int32(*_u8(a,uint32(l0)+464))
k2=int32(*_u8(a,uint32(l0)+466))
cj=bt
ck=k1
cl=k2
dK:bu=int32(*_u16(a,uint32(l0)+462))
if uint32(ao-105001)<4294957295{goto dL
}
k3=int32(*_u8(a,uint32(l0)+466))
k4=int32(*_u8(a,uint32(l0)+464))
co=k3
cp=bu
cq=k4
cr=cj
cs=ck
ct=cl
ad:if fZ!=0{goto dM
}
dN:lz= *_i32(a,uint32(l0)+224)
gs=lz& -8321
*_i32(a,uint32(l0)+224)=gs
lA= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=lA& -8193
J=gs
goto e
dI:k0= *_i32(a,uint32(l0)+456)
dr=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),base.F64_convert_i32_s(k0)),float64(0.5)))
if base.F64_ge(dr,float64(-2.147483648e+09))!=0{goto dO
}
f3=0
dP:if base.F64_le(dr,float64(2.147483647e+09))!=0{goto dQ
}
f4=0
dR:f5= *_i32(a,uint32(l0)+456)
f6= *_i32(a,uint32(l0)+528)
if f5==0{goto k
}
if f6==0{goto k
}
ds=base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15),base.F64_convert_i32_s(f5)),base.F64_convert_i32_s(f6)),float64(0.5)))
if base.F64_le(ds,float64(2.147483647e+09))==0{goto k
}
if base.F64_ge(ds,float64(-2.147483648e+09))==0{goto k
}
f7=base.I32_trunc_sat_f64_s(ds)
dS:ao=f4
ap=f7
goto ac
dG:kZ= *_i32(a,uint32(l0)+528)
ao=kZ
ap=ce
goto ac
dH:cf= *_i32(a,uint32(l0)+556)
f0=int32(*_u16(a,uint32(l0)+466))
kT=int32(*_u8(a,uint32(cf+f0)))
f1=int32(*_u16(a,uint32(l0)+464))
kU=int32(*_u8(a,uint32(cf+f1)))
f2=int32(*_u16(a,uint32(l0)+462))
kV=int32(*_u8(a,uint32(cf+f2)))
cg= *_i32(a,uint32(l0)+544)
kW=int32(*_u8(a,uint32(cg+f0)))
kX=int32(*_u8(a,uint32(cg+f1)))
kY=int32(*_u8(a,uint32(cg+f2)))
co=kT
cp=kV
cq=kU
cr=kY
cs=kX
ct=kW
goto ad
dO:f3=base.I32_trunc_sat_f64_s(dr)
goto dP
dQ:f4=f3
goto dR
k:f7=0
goto dS
dJ:if uint32(bt-1)<=253{goto dT
}
f8=bt
dU:ch=int32(*_u16(a,uint32(l0)+464))
if uint32(ch-1)<=253{goto dV
}
f9=ch
dW:ci=int32(*_u16(a,uint32(l0)+466))
if uint32(ci-1)<=253{goto dX
}
ga=ci
dY:cj=f8&255
ck=f9&255
cl=ga&255
goto dK
dT:ij=float64(255)
nx=Fn37887(m,base.F64_div(base.F64_convert_i32_u(bt),ij),base.F64_mul(base.F64_convert_i32_s(ap),float64(1e-05)))
a=m.M
f8=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nx,ij),float64(0.5))))
goto dU
dV:ik=float64(255)
ny=Fn37887(m,base.F64_div(base.F64_convert_i32_u(ch),ik),base.F64_mul(base.F64_convert_i32_s(ap),float64(1e-05)))
a=m.M
f9=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ny,ik),float64(0.5))))
goto dW
dX:il=float64(255)
nz=Fn37887(m,base.F64_div(base.F64_convert_i32_u(ci),il),base.F64_mul(base.F64_convert_i32_s(ap),float64(1e-05)))
a=m.M
ga=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nz,il),float64(0.5))))
goto dY
dL:if uint32(bu-1)<=253{goto dZ
}
gb=bu
d0:cm=int32(*_u16(a,uint32(l0)+464))
if uint32(cm-1)<=253{goto d1
}
gc=cm
d2:cn=int32(*_u16(a,uint32(l0)+466))
if uint32(cn-1)<=253{goto d3
}
gd=cn
d4:co=gd&255
cp=gb&255
cq=gc&255
cr=cj
cs=ck
ct=cl
goto ad
dZ:im=float64(255)
nA=Fn37887(m,base.F64_div(base.F64_convert_i32_u(bu),im),base.F64_mul(base.F64_convert_i32_s(ao),float64(1e-05)))
a=m.M
gb=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nA,im),float64(0.5))))
goto d0
d1:in=float64(255)
nB=Fn37887(m,base.F64_div(base.F64_convert_i32_u(cm),in),base.F64_mul(base.F64_convert_i32_s(ao),float64(1e-05)))
a=m.M
gc=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nB,in),float64(0.5))))
goto d2
d3:io=float64(255)
nC=Fn37887(m,base.F64_div(base.F64_convert_i32_u(cn),io),base.F64_mul(base.F64_convert_i32_s(ao),float64(1e-05)))
a=m.M
gd=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nC,io),float64(0.5))))
goto d4
dM:cu=255
bv=0
c=kR
d5:k5=int32(*_u16(a,uint32(l0)+432))
if uint32(k5)<=uint32(bv){goto ae
}
k6= *_i32(a,uint32(l0)+580)
aY=k6+bv
bw=int32(*_u8(a,uint32(aY)))
if bw==255{goto ae
}
if bw==0{goto d6
}
aZ= *_i32(a,uint32(l0)+556)
k7=int32(*_u8(a,uint32(c)))
k8=int32(*_u8(a,uint32(aZ+k7)))
ge=k8*bw
k9=int32(*_u8(a,uint32(l0)+221))
if k9&32!=0{goto d7
}
cz= *_i32(a,uint32(l0)+552)
y=255
cA=128
gh=(bw^y)*(cp&cu)+ge+cA
aq=8
lm=int32(*_u8(a,uint32(cz+int32(uint32(int32(uint32(gh)>>(uint(aq)%32))&y+gh)>>(uint(aq)%32))&y)))
*_u8(a,uint32(c))=uint8(lm)
gi=c+1
gj=int32(*_u8(a,uint32(aY)))
ln=int32(*_u8(a,uint32(gi)))
lo=int32(*_u8(a,uint32(aZ+ln)))
gk=(gj^y)*(cq&cu)+gj*lo+cA
lp=int32(*_u8(a,uint32(cz+int32(uint32(int32(uint32(gk)>>(uint(aq)%32))&y+gk)>>(uint(aq)%32))&y)))
*_u8(a,uint32(gi))=uint8(lp)
gl=c+2
gm=int32(*_u8(a,uint32(aY)))
lq=int32(*_u8(a,uint32(gl)))
lr=int32(*_u8(a,uint32(aZ+lq)))
gn=(gm^y)*(co&cu)+gm*lr+cA
ls=int32(*_u8(a,uint32(cz+int32(uint32(int32(uint32(gn)>>(uint(aq)%32))&y+gn)>>(uint(aq)%32))&y)))
*_u8(a,uint32(gl))=uint8(ls)
D:gr=bv+1
if fZ!=gr{bv=gr
c=c+3
goto d5
}
goto dN
ae:cB= *_i32(a,uint32(l0)+544)
lt=int32(*_u8(a,uint32(c)))
lu=int32(*_u8(a,uint32(cB+lt)))
*_u8(a,uint32(c))=uint8(lu)
gp=c+1
lv=int32(*_u8(a,uint32(gp)))
lw=int32(*_u8(a,uint32(cB+lv)))
*_u8(a,uint32(gp))=uint8(lw)
gq=c+2
lx=int32(*_u8(a,uint32(gq)))
ly=int32(*_u8(a,uint32(cB+lx)))
*_u8(a,uint32(gq))=uint8(ly)
goto D
d6: *_u8(a,uint32(c))=uint8(cr)
*_u8(a,uint32(c+2))=uint8(ct)
*_u8(a,uint32(c+1))=uint8(cs)
goto D
d7:cv= *_i32(a,uint32(l0)+552)
cw=128
cx=65535
cy=255
la=base.I32_div_u_s((ge+cw)&cx,cy)
lb=int32(*_u8(a,uint32(cv+la)))
*_u8(a,uint32(c))=uint8(lb)
gf=c+1
lc=int32(*_u8(a,uint32(aY)))
ld=int32(*_u8(a,uint32(gf)))
le=int32(*_u8(a,uint32(aZ+ld)))
lf=base.I32_div_u_s((lc*le+cw)&cx,cy)
lg=int32(*_u8(a,uint32(cv+lf)))
*_u8(a,uint32(gf))=uint8(lg)
gg=c+2
lh=int32(*_u8(a,uint32(aY)))
li=int32(*_u8(a,uint32(gg)))
lj=int32(*_u8(a,uint32(aZ+li)))
lk=base.I32_div_u_s((lh*lj+cw)&cx,cy)
ll=int32(*_u8(a,uint32(cv+lk)))
*_u8(a,uint32(gg))=uint8(ll)
goto D
E:lG=base.B2i32(uint32(e-105001)<4294957295)
lH=base.B2i32(uint32(g-105001)<4294957295)
if uint32(e-105001)<4294957295{goto d8
}
d9:if uint32(g-105001)<4294957295{goto ea
}
eb:k=int32(*_u16(a,uint32(l0)+462))
lM=int32(*_u16(a,uint32(l0)+464))
if k!=lM{goto af
}
lN=int32(*_u16(a,uint32(l0)+466))
if k!=lN{goto af
}
lO=int32(*_u16(a,uint32(l0)+468))
if k==lO{goto ec
}
af:if uint32(e-105001)<4294957295{goto ed
}
ee:if lH==0{goto ag
}
a4=int32(*_u16(a,uint32(l0)+462))
gN=a4-1
lV=int32(*_u8(a,uint32(l0)+440))
if lV==8{goto ef
}
if 65533<uint32(gN){cH=a4
goto ah
}
iA=float64(65535)
nO=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a4),iA),base.F64_mul(base.F64_convert_i32_s(g),float64(1e-05)))
a=m.M
cH=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nO,iA),float64(0.5))))
ah:lW=cH&65535
*_u16(a,uint32(l0)+462)=uint16(lW)
a5=int32(*_u16(a,uint32(l0)+464))
gP=a5-1
lX=int32(*_u8(a,uint32(l0)+440))
if lX==8{goto eg
}
if 65533<uint32(gP){cI=a5
goto ai
}
iC=float64(65535)
nQ=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a5),iC),base.F64_mul(base.F64_convert_i32_s(g),float64(1e-05)))
a=m.M
cI=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nQ,iC),float64(0.5))))
ai:lY=cI&65535
*_u16(a,uint32(l0)+464)=uint16(lY)
a6=int32(*_u16(a,uint32(l0)+466))
gR=a6-1
lZ=int32(*_u8(a,uint32(l0)+440))
if lZ==8{goto eh
}
if 65533<uint32(gR){cJ=a6
goto aj
}
iE=float64(65535)
nS=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a6),iE),base.F64_mul(base.F64_convert_i32_s(g),float64(1e-05)))
a=m.M
cJ=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nS,iE),float64(0.5))))
aj:l1=cJ&65535
*_u16(a,uint32(l0)+466)=uint16(l1)
ag:l2=1
*_u8(a,uint32(l0)+452)=uint8(l2)
l3= *_i32(a,uint32(l0)+224)
J=l3
goto e
dD:lF= *_i32(a,uint32(l0)+528)
e=lF
g=100000
goto E
dF:lD= *_i32(a,uint32(l0)+456)
dv=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),base.F64_convert_i32_s(lD)),float64(0.5)))
if base.F64_ge(dv,float64(-2.147483648e+09))!=0{goto ei
}
gy=0
ej:if base.F64_le(dv,float64(2.147483647e+09))!=0{goto ek
}
gz=0
el:gA= *_i32(a,uint32(l0)+456)
gB= *_i32(a,uint32(l0)+528)
if gA==0{goto l
}
if gB==0{goto l
}
dw=base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15),base.F64_convert_i32_s(gA)),base.F64_convert_i32_s(gB)),float64(0.5)))
if base.F64_le(dw,float64(2.147483647e+09))==0{goto l
}
if base.F64_ge(dw,float64(-2.147483648e+09))==0{goto l
}
gC=base.I32_trunc_sat_f64_s(dw)
em:e=gz
g=gC
goto E
dE:lC= *_i32(a,uint32(l0)+532)
dt=base.F64_floor(base.F64_add(base.F64_div(float64(1e+10),base.F64_convert_i32_s(lC)),float64(0.5)))
if base.F64_ge(dt,float64(-2.147483648e+09))!=0{goto en
}
gt=0
eo:if base.F64_le(dt,float64(2.147483647e+09))!=0{goto ep
}
gu=0
eq:gv= *_i32(a,uint32(l0)+532)
gw= *_i32(a,uint32(l0)+528)
if gv==0{goto m
}
if gw==0{goto m
}
du=base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15),base.F64_convert_i32_s(gv)),base.F64_convert_i32_s(gw)),float64(0.5)))
if base.F64_le(du,float64(2.147483647e+09))==0{goto m
}
if base.F64_ge(du,float64(-2.147483648e+09))==0{goto m
}
gx=base.I32_trunc_sat_f64_s(du)
er:e=gu
g=gx
goto E
en:gt=base.I32_trunc_sat_f64_s(dt)
goto eo
ep:gu=gt
goto eq
m:gx=0
goto er
ei:gy=base.I32_trunc_sat_f64_s(dv)
goto ej
ek:gz=gy
goto el
l:gC=0
goto em
d8:a0=int32(*_u16(a,uint32(l0)+468))
gD=a0-1
lI=int32(*_u8(a,uint32(l0)+440))
if lI==8{goto es
}
if 65533<uint32(gD){cC=a0
goto ak
}
iq=float64(65535)
nE=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a0),iq),base.F64_mul(base.F64_convert_i32_s(e),float64(1e-05)))
a=m.M
cC=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nE,iq),float64(0.5))))
ak:lJ=cC&65535
*_u16(a,uint32(l0)+478)=uint16(lJ)
goto d9
es:if uint32(gD)<=253{goto et
}
gE=a0
eu:cC=gE&255
goto ak
et:ip=float64(255)
nD=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a0),ip),base.F64_mul(base.F64_convert_i32_s(e),float64(1e-05)))
a=m.M
gE=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nD,ip),float64(0.5))))
goto eu
ea:a1=int32(*_u16(a,uint32(l0)+468))
gF=a1-1
lK=int32(*_u8(a,uint32(l0)+440))
if lK==8{goto ev
}
if 65533<uint32(gF){cD=a1
goto al
}
is=float64(65535)
nG=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a1),is),base.F64_mul(base.F64_convert_i32_s(g),float64(1e-05)))
a=m.M
cD=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nG,is),float64(0.5))))
al:lL=cD&65535
*_u16(a,uint32(l0)+468)=uint16(lL)
goto eb
ev:if uint32(gF)<=253{goto ew
}
gG=a1
ex:cD=gG&255
goto al
ew:ir=float64(255)
nF=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a1),ir),base.F64_mul(base.F64_convert_i32_s(g),float64(1e-05)))
a=m.M
gG=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nF,ir),float64(0.5))))
goto ex
ec: *_u16(a,uint32(l0)+466)=uint16(k)
*_u16(a,uint32(l0)+464)=uint16(k)
*_u16(a,uint32(l0)+462)=uint16(k)
cK=int32(*_u16(a,uint32(l0)+478))
*_u16(a,uint32(l0)+476)=uint16(cK)
*_u16(a,uint32(l0)+474)=uint16(cK)
*_u16(a,uint32(l0)+472)=uint16(cK)
goto ag
ed:gH=k-1
lP=int32(*_u8(a,uint32(l0)+440))
if lP==8{goto ey
}
if 65533<uint32(gH){cE=k
goto am
}
iu=float64(65535)
nI=Fn37887(m,base.F64_div(base.F64_convert_i32_u(k),iu),base.F64_mul(base.F64_convert_i32_s(e),float64(1e-05)))
a=m.M
cE=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nI,iu),float64(0.5))))
am:lQ=cE&65535
*_u16(a,uint32(l0)+472)=uint16(lQ)
a2=int32(*_u16(a,uint32(l0)+464))
gJ=a2-1
lR=int32(*_u8(a,uint32(l0)+440))
if lR==8{goto ez
}
if 65533<uint32(gJ){cF=a2
goto an
}
iw=float64(65535)
nK=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a2),iw),base.F64_mul(base.F64_convert_i32_s(e),float64(1e-05)))
a=m.M
cF=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nK,iw),float64(0.5))))
an:lS=cF&65535
*_u16(a,uint32(l0)+474)=uint16(lS)
a3=int32(*_u16(a,uint32(l0)+466))
gL=a3-1
lT=int32(*_u8(a,uint32(l0)+440))
if lT==8{goto eA
}
if 65533<uint32(gL){cG=a3
goto ao
}
iy=float64(65535)
nM=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a3),iy),base.F64_mul(base.F64_convert_i32_s(e),float64(1e-05)))
a=m.M
cG=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nM,iy),float64(0.5))))
ao:lU=cG&65535
*_u16(a,uint32(l0)+476)=uint16(lU)
goto ee
ey:if uint32(gH)<=253{goto eB
}
gI=k
eC:cE=gI&255
goto am
eB:it=float64(255)
nH=Fn37887(m,base.F64_div(base.F64_convert_i32_u(k),it),base.F64_mul(base.F64_convert_i32_s(e),float64(1e-05)))
a=m.M
gI=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nH,it),float64(0.5))))
goto eC
ez:if uint32(gJ)<=253{goto eD
}
gK=a2
eE:cF=gK&255
goto an
eD:iv=float64(255)
nJ=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a2),iv),base.F64_mul(base.F64_convert_i32_s(e),float64(1e-05)))
a=m.M
gK=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nJ,iv),float64(0.5))))
goto eE
eA:if uint32(gL)<=253{goto eF
}
gM=a3
eG:cG=gM&255
goto ao
eF:ix=float64(255)
nL=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a3),ix),base.F64_mul(base.F64_convert_i32_s(e),float64(1e-05)))
a=m.M
gM=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nL,ix),float64(0.5))))
goto eG
ef:if uint32(gN)<=253{goto eH
}
gO=a4
eI:cH=gO&255
goto ah
eH:iz=float64(255)
nN=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a4),iz),base.F64_mul(base.F64_convert_i32_s(g),float64(1e-05)))
a=m.M
gO=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nN,iz),float64(0.5))))
goto eI
eg:if uint32(gP)<=253{goto eJ
}
gQ=a5
eK:cI=gQ&255
goto ai
eJ:iB=float64(255)
nP=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a5),iB),base.F64_mul(base.F64_convert_i32_s(g),float64(1e-05)))
a=m.M
gQ=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nP,iB),float64(0.5))))
goto eK
eh:if uint32(gR)<=253{goto eL
}
gS=a6
eM:cJ=gS&255
goto aj
eL:iD=float64(255)
nR=Fn37887(m,base.F64_div(base.F64_convert_i32_u(a6),iD),base.F64_mul(base.F64_convert_i32_s(g),float64(1e-05)))
a=m.M
gS=base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nR,iD),float64(0.5))))
goto eM
cR:gT=W&4096
goto cS
cT:gV=1
cL=0
eN:X=cL+gU
l5=int32(*_u8(a,uint32(X)))
l6=int32(*_u8(a,uint32(z+l5)))
*_u8(a,uint32(X))=uint8(l6)
gW=X+1
l7=int32(*_u8(a,uint32(gW)))
l8=int32(*_u8(a,uint32(z+l7)))
*_u8(a,uint32(gW))=uint8(l8)
gX=X+2
l9=int32(*_u8(a,uint32(gX)))
ma=int32(*_u8(a,uint32(z+l9)))
*_u8(a,uint32(gX))=uint8(ma)
gY=X+3
mb=int32(*_u8(a,uint32(gY)))
mc=int32(*_u8(a,uint32(z+mb)))
*_u8(a,uint32(gY))=uint8(mc)
gZ=X+4
md=int32(*_u8(a,uint32(gZ)))
me=int32(*_u8(a,uint32(z+md)))
*_u8(a,uint32(gZ))=uint8(me)
g0=X+5
mf=int32(*_u8(a,uint32(g0)))
mg=int32(*_u8(a,uint32(z+mf)))
*_u8(a,uint32(g0))=uint8(mg)
g1=cL+6
if int32(uint32(a7)>>(uint(gV)%32))*6!=g1{cL=g1
goto eN
}
if a7&gV==0{goto aa
}
g2=a7&65534
goto cU
aV:bx=g4&65535
Y=g6
g8=g7
eO:mo=int32(*_u8(a,uint32(Y)))
mp=int32(uint32(mo)>>(uint(bx)%32))
*_u8(a,uint32(Y))=uint8(mp)
g9=Y+3
mq=int32(*_u8(a,uint32(g9)))
mr=int32(uint32(mq)>>(uint(bx)%32))
*_u8(a,uint32(g9))=uint8(mr)
ha=Y+6
ms=int32(*_u8(a,uint32(ha)))
mt=int32(uint32(ms)>>(uint(bx)%32))
*_u8(a,uint32(ha))=uint8(mt)
hb=Y+9
mu=int32(*_u8(a,uint32(hb)))
mv=int32(uint32(mu)>>(uint(bx)%32))
*_u8(a,uint32(hb))=uint8(mv)
cN=g8+4
if h&65532!=cN{Y=Y+12
g8=cN
goto eO
}
if g5==0{goto r
}
hc=cN
goto aW
aY:bz=hg&65535
Z=hi+10
hk=hj
eP:my=int32(*_u8(a,uint32(Z)))
mz=int32(uint32(my)>>(uint(bz)%32))
*_u8(a,uint32(Z))=uint8(mz)
hl=Z-9
mA=int32(*_u8(a,uint32(hl)))
mB=int32(uint32(mA)>>(uint(bz)%32))
*_u8(a,uint32(hl))=uint8(mB)
hm=Z-6
mC=int32(*_u8(a,uint32(hm)))
mD=int32(uint32(mC)>>(uint(bz)%32))
*_u8(a,uint32(hm))=uint8(mD)
hn=Z-3
mE=int32(*_u8(a,uint32(hn)))
mF=int32(uint32(mE)>>(uint(bz)%32))
*_u8(a,uint32(hn))=uint8(mF)
cO=hk+4
if h&65532!=cO{Z=Z+12
hk=cO
goto eP
}
if hh==0{goto s
}
ho=cO
goto aZ
a1:bB=hs&65535
aa=hu+11
hw=hv
eQ:mI=int32(*_u8(a,uint32(aa)))
mJ=int32(uint32(mI)>>(uint(bB)%32))
*_u8(a,uint32(aa))=uint8(mJ)
hx=aa-9
mK=int32(*_u8(a,uint32(hx)))
mL=int32(uint32(mK)>>(uint(bB)%32))
*_u8(a,uint32(hx))=uint8(mL)
hy=aa-6
mM=int32(*_u8(a,uint32(hy)))
mN=int32(uint32(mM)>>(uint(bB)%32))
*_u8(a,uint32(hy))=uint8(mN)
hz=aa-3
mO=int32(*_u8(a,uint32(hz)))
mP=int32(uint32(mO)>>(uint(bB)%32))
*_u8(a,uint32(hz))=uint8(mP)
cP=hw+4
if h&65532!=cP{aa=aa+12
hw=cP
goto eQ
}
if ht==0{goto g
}
hA=cP
goto a2
a4:hD= *_i32(a,uint32(l0)+364)
hE= *_i32(a,uint32(l0)+224)
if hE&2!=0{goto eR
}
hF=int32(uint32(hD+7)>>3)
eS: *_i32(a,uint32(l0)+368)=hF
hG= *_i32(a,uint32(l0)+360)
hH=int32(*_u8(a,uint32(l0)+437))
hI=int32(*_u8(a,uint32(hH)+uint32(_consts[2])))
mT=int32(*_u8(a,uint32(hH)+uint32(_consts[3])))
mU=base.I32_div_u_s(hG+hI+(mT^-1),hI)
*_i32(a,uint32(l0)+380)=mU
as=hE
hK=hG
goto a5
eR:hF=hD
goto eS
a6:hM=8
mX=int32(*_u8(a,uint32(l0)+440))
if uint32(mX)<uint32(hM){goto eT
}
hN=hL
eU:cQ=hN
goto a7
eT:hN=hM
goto eU
a8:mY=int32(*_u8(a,uint32(l0)+439))
switch mY{case 0:goto eV
default:au=at
case 2:goto eW
case 3:goto eX
}
n:if as&512==0{ab=au
goto t
}
m3=int32(*_u8(a,uint32(l0)+440))
ab=au<<(uint(base.B2i32(uint32(m3)<16))%32)
goto t
eW:m1=int32(*_u16(a,uint32(l0)+432))
if m1==0{au=at
goto n
}
m2=base.I32_div_u_s(cQ&255<<2,int32(3))
au=m2
goto n
eV:hP=8
if uint32(at)<=uint32(hP){goto eY
}
hQ=at
eZ:m0=int32(*_u16(a,uint32(l0)+432))
au=hQ<<(uint(base.B2i32(m0!=0))%32)
goto n
eX:mZ=int32(*_u16(a,uint32(l0)+432))
if mZ!=0{goto e0
}
hO=24
e1:au=hO
goto n
e0:hO=32
goto e1
eY:hQ=hP
goto eZ
ba:hT=32
if uint32(hT)<uint32(ab){goto e2
}
hU=hT
e3:av=hU
goto u
a9:if uint32(ab)<9{goto e4
}
hS=32
e5:av=hS
goto u
e4:hS=16
goto e5
e2:hU=64
goto e3
bb:if uint32(av)<=8{goto e6
}
if cR==6{goto e7
}
hX=48
e8:aw=hX
goto v
bc:hV=32
goto bd
e6:if cR==6{goto e9
}
hW=24
fa:aw=hW
goto v
e9:hW=32
goto fa
e7:hX=64
goto e8
be:m6=int32(*_u8(a,uint32(l0)+213))
m7=int32(*_u8(a,uint32(l0)+212))
hY=m6*m7
if uint32(aw)<uint32(hY){goto fb
}
hZ=aw
fc:ax=hZ
goto bf
fb:hZ=hY
goto fc
bg:h1=h0*int32(uint32(ax)>>(uint(cT)%32))
goto bh
bi:na= *_i32(a,uint32(l0)+764)
Fn25824(m,l0,na)
a=m.M
nb=m.ExcPending
if nb!=0{goto b
}
nc= *_i32(a,uint32(l0)+836)
Fn25824(m,l0,nc)
a=m.M
nd=m.ExcPending
if nd!=0{goto b
}
ne=int32(*_u8(a,uint32(l0)+436))
if ne!=0{goto fd
}
nh=Fn25826(m,l0,a8)
a=m.M
ni=m.ExcPending
if ni!=0{goto b
}
h2=nh
fe: *_i32(a,uint32(l0)+764)=h2
h3=Fn25826(m,l0,a8)
a=m.M
nj=m.ExcPending
if nj!=0{goto b
}
*_i32(a,uint32(l0)+836)=h3
*_i32(a,uint32(l0)+816)=a8
h4=32
h5= -16
h6=1
*_i32(a,uint32(l0)+392)=(h3+h4)&h5-h6
nk= *_i32(a,uint32(l0)+764)
*_i32(a,uint32(l0)+396)=(nk+h4)&h5-h6
goto bj
fd:nf=Fn25825(m,l0,a8)
a=m.M
ng=m.ExcPending
if ng!=0{goto b
}
h2=nf
goto fe
ff:nr= *_i32(a,uint32(l0)+256)
Fn25806(m,l0,nr)
a=m.M
ns=m.ExcPending
if ns!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
bk:h8=h7+1
if h8!=0{goto fg
}
fh:h9= *_i32(a,uint32(l0)+820)
if h9!=0{goto fi
}
ap:nn=Fn25859(m,l0,1229209940)
a=m.M
no=m.ExcPending
if no!=0{goto b
}
if nn!=0{goto ff
}
np= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(l0)+220)=np|64
return
fg:nl= *_i32(a,uint32(l0)+392)
base.MemoryFill(m,nl,int32(0),h8)
goto fh
fi: *_i64(a,uint32(l0)+820)=0
Fn25824(m,l0,h9)
a=m.M
nm=m.ExcPending
if nm!=0{goto b
}
goto ap
goto ap
}
func Fn29077(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Ah,Ai,Aj,lQ,lR,c,i,lS,lT,t,u,v,w,e,f,g int32
var Ak,lU,lV,lW,fO,Al,Am,An,Ao,aC,cW,Ap,lX,lY,lZ,l2 int32
var cX,l3,l4,l5,Aq,Ar,l6,l7,fP,l8,l9,cY,ma,mb,mc,As int32
var md,At,me,mf,fQ,fR,Au,Av,Aw,Ax,Ay,Az,AA,AB,AC,fS int32
var mg,AD,mh,AE,AF,fT,AG,mi,AH,mj,AI,AJ,AK,fU,ai,AL int32
var AM,AN,mk,fV,AO,ml,AP,mm,bL,aN,AQ,mn,AR,AS,AT,AU int32
var mo,mp,mq,AV,mr,AW,ms,AX,AY,AZ,a4,a5,a6,aD,A0,O int32
var ag,mt,A1,A2,A3,A4,A5,A6,A7,A8,mu,cZ,fW,A9,mv,Ba int32
var Bb,mw,mx,my,Bc,mz,mA,c0,Bd,Be,Bf,fX,Bg,mB,Bh,Bi int32
var Bj,aO,Bk,Bl,Bm,Bn,fY,mC,Bo,Bp,Bq,fZ,mD,c1,mE,mF int32
var Br,Bs,Bt,Bu,Bv,Bw,Bx,mG,f0,By,Bz,f1,mH,BA,mI,BB int32
var BC,f2,BD,mJ,BE,mK,BF,BG,BH,f3,mL,mM,mN,f4,L,BI int32
var mO,mP,mQ,BJ,mR,mS,mT,mU,mV,mW,BK,BL,c2,a7,BM,BN int32
var mX,f5,f6,BO,mY,f7,f8,c3,f9,ga,BP,BQ,BR,BS,mZ,BT int32
var BU,BV,BW,BX,gb,m0,BY,gc,gd,ge,BZ,B0,B1,B2,B3,m1 int32
var B4,B5,B6,B7,bM,at,au,c4,B8,B9,m2,Ca,Cb,an,Cc,gf int32
var Cd,Ce,bN,T,m3,m4,Cf,A,x,av,Cg,Ch,Ci,Cj,m5,Ck int32
var Cl,c5,Cm,m6,m7,Cn,Co,Cp,Cq,m8,Cr,Cs,Ct,Cu,bO,Cv int32
var Cw,Cx,m9,Cy,Cz,na,CA,CB,nb,nc,nd,ne,nf,CC,CD,CE int32
var ng,CF,CG,CH,CI,CJ,nh,gg,ni,nj,CK,CL,CM,nk,nl,CN int32
var CO,nm,nn,gh,no,a8,np,nq,ah,c6,c7,bP,CP,a9,CQ,gi int32
var gj,CR,CS,nr,ns,nt,CT,CU,gk,CV,gl,CW,gm,gn,CX,ba int32
var bQ,CY,gp,gq,CZ,C0,nu,nv,nw,C1,C2,gr,C3,gs,C4,gt int32
var gu,C5,nx,ny,gv,nz,nA,C6,C7,C8,C9,Da,Db,nB,Dc,Dd int32
var De,Df,Dg,Dh,Di,nC,Dj,Dk,gw,Dl,nD,Dm,Dn,Do,Dp,nE int32
var Dq,nF,nG,nH,gx,gy,gz,Dr,B,Ds,C,nI,nJ,nK,nL,nM int32
var nN,nO,nP,nQ,nR,nS,nT,nU,nV,nW,nX,nY,nZ,n0,n1,n2 int32
var n3,n4,n5,n6,n7,n8,n9,Dt,Du,Dv,Dw,gA,Dx,Dy,gB,oa int32
var ob,gC,Dz,DA,DB,DC,bR,oc,DD,od,DE,DF,c8,DG,gD,DH int32
var oe,DI,DJ,DK,DL,of,DM,DN,DO,DP,gE,gF,og,oh,oi,DQ int32
var DR,bb,DS,DT,DU,DV,DW,DX,DY,DZ,oj,D0,D1,gG,ok,ol int32
var om,on,gH,D2,D3,D4,D5,bS,D6,D7,D8,oo,ao,aP,D9,Ea int32
var Eb,op,oq,Ec,or,Ed,Ee,gI,Ef,Eg,Eh,os,Ei,c9,Ej,bc int32
var Ek,El,Em,ot,En,bd,ou,Eo,ov,Ep,Eq,gJ,Er,bT,j,Es int32
var Et,Eu,Ev,Ew,Ex,gK,Ey,ow,Ez,EA,ox,EB,EC,oy,oz,oA int32
var oB,oC,ED,EE,EF,oD,EG,EH,EI,EJ,EK,oE,gL,oF,oG,EL int32
var EM,aQ,EN,oH,EO,EP,EQ,ER,ES,ET,oI,EU,EV,EW,EX,EY int32
var EZ,da,E0,E1,E2,E3,gM,gN,oJ,E4,E5,E6,E7,E8,oK,E9 int32
var Fa,Fb,Fc,Fd,oL,gO,oM,oN,Fe,oO,Ff,gP,oP,oQ,gQ,gR int32
var oR,Fg,Fh,oS,Fi,Fj,Fk,oT,Fl,Fm,Fn,db,be,aw,gS,Fo int32
var Fp,Fq,Fr,Fs,Ft,bf,Fu,Fv,Fw,Fx,Fy,gT,gU,gV,dc,dd int32
var Fz,FA,oU,oV,oW,oX,gW,oY,de,df,oZ,FB,FC,bg,bU,gX int32
var o0,dg,FD,FE,o1,FF,FG,FH,FI,aR,aS,o2,o3,o4,gY,o5 int32
var aE,o6,o7,gZ,o8,o9,FJ,FK,pa,pb,pc,pd,pe,g0,pf,pg int32
var FL,FM,ph,dh,FN,aT,di,g1,FO,pi,pj,FP,pk,FQ,FR,g2 int32
var FS,pl,pm,FT,dj,FU,pn,FV,FW,po,FX,FY,pp,FZ,g3,g4 int32
var pq,F0,F1,pr,ps,dk,F2,F3,pt,pu,pv,F4,g5,bV,dl,dm int32
var F5,pw,px,bW,py,g6,pz,g7,F6,F7,g8,pA,pB,bh,pC,F8 int32
var F9,Ga,Gb,pD,pE,Gc,aF,Gd,Ge,pF,g9,pG,Gf,pH,Gg,Gh int32
var bi,pI,ha,Gi,pJ,hb,pK,dn,do,Gj,Gk,hc,Gl,Gm,Gn,Go int32
var Gp,dp,pL,Gq,bX,Gr,Gs,hd,pM,he,pN,dq,dr,Gt,Gu,hf int32
var hg,pO,ds,dt,Gv,Gw,hh,pP,Gx,Gy,Gz,du,GA,GB,GC,GD int32
var GE,GF,GG,GH,pQ,pR,GI,GJ,GK,GL,GM,GN,GO,GP,pS,pT int32
var GQ,GR,GS,pU,pV,GT,pW,GU,GV,GW,GX,GY,pX,ap,aU,GZ int32
var G1,G2,pY,pZ,G3,p0,G5,G6,hi,G7,G8,G9,p1,Ha,dv,Hb int32
var bj,Hc,Hd,He,p2,Hf,bk,p3,Hg,p4,Hh,Hi,Hj,Hk,Hl,Hm int32
var dw,Hn,hj,hk,p5,p6,p7,Ho,Hp,bl,Hq,Hr,Hs,Ht,Hu,p8 int32
var Hv,Hw,Hx,p9,Hy,Hz,HA,HB,qa,qb,qc,qd,qe,HC,HD,HE int32
var hl,qf,HF,HG,HH,dx,hm,qg,HI,HJ,qh,qi,qj,HK,qk,dy int32
var HL,HM,ql,HN,qm,HO,HP,dz,HQ,bY,dA,HR,HS,qn,HT,hn int32
var ho,hp,HU,HV,HW,qo,qp,dB,dC,dD,dE,dF,dG,bZ,dH,dI int32
var dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV,b0,HX,HY int32
var dW,HZ,dX,H0,qq,H1,H2,qr,qs,qt,H3,qu,qv,qw,D,dY int32
var hq,hr,dZ,bm,b1,hs,ht,hu,d0,hv,d1,d2,hw,hx,hy,hz int32
var d3,d4,d5,d6,d7,H4,aV,H5,H6,hA,hB,qx,H7,qy,H8,qz int32
var H9,Ia,b2,hC,d8,Ib,Ic,Id,Ie,qA,If,qB,qC,qD,qE,Ig int32
var bn,bo,qF,hD,hE,b3,Ih,Ii,hF,qG,d9,hG,hH,Ij,qH,Ik int32
var Il,qI,af,qJ,qK,Im,bp,b4,hI,hJ,In,Io,qL,qM,qN,Ip int32
var Iq,hK,Ir,hL,Is,hM,qO,It,Iu,qP,qQ,qR,bq,hN,hO,Iv int32
var Iw,qS,qT,qU,Ix,Iy,hP,Iz,hQ,IA,hR,qV,IB,br,IC,hS int32
var hT,ID,IE,qW,qX,qY,IF,IG,hU,IH,hV,II,hW,hX,hY,hZ int32
var h0,qZ,q0,q1,q2,h1,q3,q4,q5,h2,q6,h3,h4,q7,q8,q9 int32
var ra,h5,h6,h7,h8,ax,b5,rb,b6,b7,b8,b9,ca,cb,cc,cd int32
var ea,IJ,IK,IL,h9,IM,rc,IN,IO,IP,b,F,aj,ia,eb,ec int32
var d,ib,ic,aW,z,id,G,H,ae,rd,ie,ig,E,I,J,K int32
var IQ,re,IR,IS,IT,rf,IU,ed,ih,IV,IW,IX,rg,rh,IY,IZ int32
var I0,I1,I2,ri,ee,I3,rj,ac,ii,ij,ik,rk,rl,rm,I4,ef int32
var eg,il,I5,rn,ro,I6,im,in,bs,I7,eh,I8,I9,Ja,Jb,ay int32
var Jc,rp,bt,Jd,ce,Je,Jf,Jg,Jh,Ji,Jj,Jk,Jl,Jm,bu,io int32
var rq,Jn,Jo,ip,Jp,Jq,Jr,Js,Jt,Ju,Jv,Jw,Jx,Jy,iq,Jz int32
var JA,rr,JB,JC,ei,rs,JD,JE,JF,JG,JH,JI,JJ,JK,JL,ir int32
var rt,ru,rv,rw,rx,is,ry,rz,JM,JN,JO,cf,it,rA,iu,rB int32
var iv,iw,ej,JP,JQ,cg,ix,rC,JR,aX,rD,aY,rE,JS,JT,rF int32
var rG,N,ch,ci,cj,rH,JU,JV,rI,JW,aZ,JX,JY,rJ,rK,ek int32
var JZ,J0,rL,J1,a0,rM,J2,J3,iy,az,J4,J5,J6,rN,rO,J7 int32
var J8,J9,Ka,rP,rQ,aG,Kb,Kc,rR,Kd,iz,Ke,iA,Kf,Kg,Kh int32
var rS,Ki,iB,Kj,rT,Kk,el,ck,rU,Kl,Km,Kn,rV,rW,rX,rY int32
var em,iC,rZ,Ko,Kp,Kq,Kr,Ks,Kt,r0,Ku,Kv,r1,Kw,Kx,r2 int32
var Ky,Kz,iD,KA,KB,iE,KC,KD,en,r3,r4,iF,iG,iH,r5,r6 int32
var iI,iJ,KE,KF,KG,KH,r7,r8,aH,KI,KJ,r9,KK,iK,KL,sa int32
var KM,sb,iL,eo,KN,KO,KP,iM,KQ,sc,KR,KS,KT,sd,KU,iN int32
var se,KV,KW,KX,KY,sf,KZ,K0,K1,K2,K3,K4,K5,sg,K6,K7 int32
var K8,K9,La,iO,Lb,Lc,sh,Ld,si,iP,Le,Lf,iQ,sj,Lg,sk int32
var iR,Lh,iS,sl,iT,sm,sn,iU,iV,iW,Li,ep,iX,iY,Lj,Lk int32
var so,Ll,Lm,Ln,Lo,Lp,Lq,Lr,sp,sq,Ls,iZ,Lt,sr,ss,st int32
var su,Lu,Lv,eq,Lw,sv,Lx,i0,Ly,Lz,sw,i1,LA,LB,LC,LD int32
var i2,sx,sy,LE,LF,er,LG,LH,LI,LJ,i3,LK,es,sz,LL,et int32
var LM,LN,LO,LP,i4,sA,sB,LQ,LR,eu,LS,LT,LU,LV,sC,ak int32
var LW,LX,sD,sE,sF,LY,LZ,L0,sG,sH,i5,sI,sJ,bv,ev,L2 int32
var sK,L3,i6,sL,sM,L8,sN,Ma,Mb,sO,sP,sQ,i7,i8,Mc,ew int32
var Md,sR,sS,sT,Me,sU,sV,Mf,Mg,i9,sW,sX,sY,sZ,ja,s0 int32
var s1,Mh,Mi,Mj,cl,Mk,Ml,Mm,cm,ex,s2,s3,s4,Mn,s5,s6 int32
var s7,s8,Mo,Mp,Mq,s9,Mr,ta,tb,tc,jb,td,te,tf,Ms,Mt int32
var jc,Mu,jd,tg,Mv,th,ti,tj,tk,tl,je,Mw,aI,tm,tn,Mx int32
var My,Mz,MA,to,jf,MB,MC,MD,ME,MF,MG,MH,MI,MJ,ey,MK int32
var jg,ML,MM,MN,ez,MO,cn,MP,MQ,MR,tp,ad,tq,tr,ts,tt int32
var co,a1,eA,tu,eB,jh,MS,MT,MU,tv,ji,MV,tw,jj,MW,MX int32
var jk,MY,MZ,tx,M0,eC,ty,M1,tz,M2,tA,M3,tB,M4,M5,tC int32
var M6,M7,M8,jl,M9,Na,tD,Nb,Nc,jm,tE,tF,tG,tH,jn,tI int32
var tJ,Nd,cp,Ne,Nf,Ng,cq,eD,tK,tL,tM,Nh,tN,tO,tP,tQ int32
var Ni,Nj,Nk,tR,Nl,tS,tT,tU,jo,tV,tW,tX,a2,Nm,tY,tZ int32
var Nn,No,Np,Nq,t0,jp,Nr,jq,Ns,Nt,Nu,Nv,jr,t1,Nw,Nx int32
var Ny,Nz,NA,js,NB,NC,ND,jt,t2,t3,t4,NE,ju,NF,NG,NH int32
var NI,jv,NJ,jw,y,eE,NK,t5,t6,t7,t8,bw,t9,ua,NL,ub int32
var NM,NN,NO,uc,NP,NQ,NR,NS,NT,NU,NV,NW,NX,ud,ue,NY int32
var uf,ug,uh,NZ,N0,ui,N1,jx,N2,eF,N3,uj,N4,uk,jy,cr int32
var ul,N5,N6,um,un,N7,N8,N9,Oa,Ob,Oc,Od,Oe,Of,Og,Oh int32
var jz,Oi,uo,jA,Oj,Ok,Ol,Om,On,up,Oo,Op,Oq,uq,ur,Or int32
var Os,Ot,Ou,Ov,Ow,Ox,Oy,us,ut,P,Oz,uu,OA,eG,uv,OB int32
var OC,OD,uw,OE,OF,ux,uy,OG,OH,OI,OJ,uz,OK,OL,OM,ON int32
var OO,uA,OP,uB,OQ,jB,OR,OS,OT,OU,OV,OW,OX,OY,OZ,O0 int32
var O1,O2,jC,eH,O3,uC,cs,jD,jE,jF,eI,O4,ct,uD,O5,jG int32
var jH,jI,O6,O7,O8,uE,uF,O9,uG,Pa,jJ,Pb,Pc,Pd,Pe,eJ int32
var Pf,jK,Pg,Ph,Pi,eK,cu,Pj,uH,jL,jM,eL,uI,uJ,uK,Pk int32
var cv,uL,Pl,jN,Pm,Pn,uM,Po,Pp,eM,Pq,aJ,cw,uN,jO,Pr int32
var eN,jP,Ps,Pt,uO,Pu,uP,eO,bx,al,Pv,Pw,Px,Py,Pz,PA int32
var jQ,eP,PB,PC,PD,PE,PF,PG,uQ,PH,PI,PJ,uR,PK,PL,uS int32
var PM,uT,uU,PN,PO,jR,uV,jS,cx,PP,jT,uW,PQ,uX,PR,jU int32
var eQ,jV,PS,uY,am,aA,PT,PU,PV,PW,jW,uZ,PX,u0,u1,PY int32
var eR,eS,jX,u2,PZ,u3,u4,P0,P1,P2,P3,P4,P5,P6,P7,P8 int32
var P9,jY,Qa,Qb,Qc,Qd,eT,Qe,u5,cy,u6,Qf,jZ,Qg,Qh,u7 int32
var u8,Qi,Qj,j0,cz,Qk,Ql,Qm,Qn,Qo,cA,u9,Qp,Qq,va,j1 int32
var j2,eU,j3,j4,vb,eV,vc,Qr,eW,Qs,aq,vd,ve,vf,vg,vh int32
var eX,j5,vi,eY,j6,j7,eZ,j8,j9,ka,kb,kc,vj,kd,vk,ke int32
var vl,vm,vn,vo,vp,vq,vr,vs,vt,vu,vv,vw,Qt,vx,vy,vz int32
var e0,kf,Qu,Qv,ar,kg,vA,vB,vC,vD,vE,e1,kh,ki,kj,e2 int32
var kk,kl,km,kn,vF,vG,vH,ko,kp,vI,vJ,vK,vL,vM,vN,vO int32
var vP,vQ,vR,vS,Qw,vT,vU,vV,vW,e3,kq,Qx,e4,vX,Qy,Qz int32
var vY,QA,vZ,QB,v0,QC,QD,QE,QF,aB,QG,kr,QH,QI,QJ,ks int32
var QK,QL,QM,QN,QO,e5,QP,kt,QQ,e6,e7,e8,ku,QR,QS,v1 int32
var kv,cB,QT,QU,QV,v2,v3,QW,v4,v5,QX,QY,QZ,v6,v7,Q0 int32
var e9,Q1,v8,v9,Q2,Q3,Q4,Q5,Q6,Q7,kw,Q8,Q9,Ra,Rb,Rc int32
var fa,Rd,Re,Rf,Rg,Rh,wa,Ri,as,fb,Rj,Rk,Rl,kx,fc,ky int32
var wb,wc,wd,we,wf,wg,wh,fd,Rm,kz,by,Rn,wi,cC,Ro,wj int32
var kA,wk,wl,wm,wn,Rp,Rq,kB,bz,Rr,wo,cD,Rs,wp,kC,wq int32
var wr,ws,wt,Rt,Ru,Rv,a3,bA,fe,Rw,Rx,Ry,kD,ff,kE,wu int32
var wv,Rz,RA,fg,RB,RC,RD,RE,ww,kF,RF,RG,cE,wx,RH,RI int32
var RJ,RK,kG,wy,wz,wA,cF,RL,wB,RM,RN,RO,RP,RQ,wC,wD int32
var wE,RR,RS,wF,RT,RU,RV,RW,RX,wG,RY,cG,RZ,R0,R1,wH int32
var wI,R2,R3,fh,R4,R5,R6,R7,fi,wJ,R8,fj,fk,kH,wK,wL int32
var R9,Sa,wM,Sb,wN,Sc,wO,cH,Sd,Se,Sf,Sg,Sh,Si,cI,Sj int32
var wP,Sk,Sl,Sm,Sn,cJ,So,Sp,Sq,Sr,Ss,St,cK,Su,Sv,Sw int32
var fl,Sx,Sy,wQ,Sz,SA,wR,SB,SC,SD,wS,cL,wT,wU,wV,wW int32
var wX,SE,wY,aK,kI,SF,SG,cM,SH,SI,SJ,SK,SL,SM,bB,wZ int32
var SN,SO,SP,SQ,SR,aL,SS,ST,SU,SV,fm,kJ,w0,w1,SW,w2 int32
var w3,kK,kL,kM,SX,SY,w4,w5,kN,w6,kO,kP,kQ,kR,SZ,S0 int32
var bC,fn,kS,w7,w8,S1,w9,xa,kT,kU,kV,S2,S3,xb,xc,kW int32
var xd,kX,kY,kZ,k0,S4,S5,bD,fo,k1,xe,xf,S6,xg,xh,k2 int32
var k3,k4,S7,S8,xi,xj,k5,xk,k6,k7,k8,k9,S9,Ta,S,U int32
var V,W,X,Q,R,Y,Z,aa,ab,Tb,Tc,Td,k,l,n,o int32
var h,p,q,r,s,Te,xl,xm,la,xn,xo,Tf,lb,Tg,Th,xp int32
var lc,ld int32
var Ti,xq,fp,xr,xs,xt,Tj,Tk,Tl,le,Tm,xu,Tn,xv,xw,lf int64
var To,xx,Tp,xy,xz,xA,xB,xC,lg,xD,Tq,lh,fq,xE,li,xF int64
var lj,xG,fr,fs,cN,xH,xI,Tr,Ts,lk,xJ,Tt,xK,xL,Tu,xM int64
var Tv,ll,Tw,cO,ft,xN,xO,lm,cP,xP,xQ,Tx,xR,xS,xT,xU int64
var xV,Ty,xW,xX,Tz,xY,xZ,x0,TA,x1,x2,TB,bE,aM,TC,TD int64
var cQ,x3,TE,ln,TF,TG,TH,x4,x5,x6,TI,x7,TJ,TK,fu,TL int64
var x8,lo,TM,TN,TO,x9,TP,cR,TQ,fv,lp,TR,fw,ya,yb,bF int64
var TS,TT,TU,lq,bG,yc,yd,ye,yf,TV,TW,yg,yh,yi,TX,cS int64
var yj,yk,lr,yl,ym,TY,ls,yn,yo,lt,yp,yq,lu,yr,fx,ys int64
var yt,yu,yv,yw,yx,lv,TZ,T1,T2,yy,T3,cT,T4,fy,lw,T5 int64
var fz,yz,yA,bH,T6,T7,T8,lx,bI,yB,yC,yD,yE,T9,Ua,yF int64
var yG,yH,Ub,cU,yI,yJ,ly,yK,yL,yM,yN,yO,Uc,Ud,Ue,Uf int64
var lz,fA,yP,lA,fB,yQ,Ug,Uh,Ui,Uj,Uk int64
var Ul,Um,Un,Uo,Up,Uq,Ur,Us,Ut,Uu,Uv,Uw,Ux,Uy,Uz,UA float64
var UB,UC,UD,UE,UF,UG,UH,UI,UJ,UK,UL,UM,UN,UO,UP,UQ float64
var UR,US,UT,UU,UV,lB,UW,yR,UX,UY,yS,UZ,U0,U1,bJ,yT float64
var yU,U2,U3,yV,lC,yW,yX,U4,U5,yY,U6,lD,yZ,y0,y1,y2 float64
var U7,lE,y3,y4,y5,U8,y6,U9,Va,Vb,fC,y7,fD,lF,Vc,Vd float64
var y8,y9,za,lG,zb,zc,zd,ze,lH,zf,zg,Ve,Vf,fE,Vg,Vh float64
var zh,Vi,zi,Vj,zj,zk,Vk,zl,zm,zn,zo,zp,lI,zq,zr,zs float64
var lJ,zt,zu,Vl,Vm,lK,Vn,zv,Vo,Vp,Vq,Vr,Vs,Vt,Vu,zw float64
var zx,zy,zz,zA,zB,zC,zD,fF,zE,zF,lL,zG,zH,bK,fG,fH float64
var zI,fI,zJ,zK,zL,zM,zN,zO,zP,fJ,zQ,lM,zR,zS,Vv,zT float64
var fK,zU,lN,zV,zW,Vw,zX,lO,Vx,zY,zZ,z0,z1,lP,Vy,z2 float64
var z3,z4,z5,z6,Vz,z7,z8,z9,fL,VA,cV,fM,Aa,Ab,Ac,Ad float64
var Ae,VB float64
var Af,fN,Ag float32
_=R6
Ah=m.G0
Ai=m.G4
if Ah-Ai<65536{goto cO
}
Aj=m.G0
lQ=16
lR=Aj-lQ
m.G0=lR
c=l0
i=l1
lS= -1
lT=0
t=l1+12
u=l0+243788
v=lR
w=l1+8
e=l1+40
f=l1+24
g=l1+lQ
cP:if lS!=1{goto cQ
}
lW=lT
cR:fO= *_i32(a,uint32(u))
if lW!=0{goto cS
}
*_i32(a,uint32(fO)+208)=1
Am= *_i32(a,uint32(c))
An= *_i32(a,uint32(Am)+uint32(_consts[4]))
if An!=0{goto cT
}
cU:fU=0
*_i32(a,uint32(c)+uint32(_consts[5]))=fU
*_u8(a,uint32(c)+uint32(_consts[6]))=uint8(fU)
*_i32(a,uint32(i)+8)=fU
ai= *_i32(a,uint32(c)+uint32(_consts[7]))
if ai!=0{goto cV
}
cW:AM=int32(*_u8(a,uint32(c)+uint32(_consts[8])))
AN=int32(*_u8(a,uint32(c)+uint32(_consts[9])))
if AN!=0{goto cX
}
mk=AM^1
cY: *_u8(a,uint32(c)+uint32(_consts[10]))=uint8(mk)
fV= *_i32(a,uint32(c)+uint32(_consts[11]))
if fV!=0{goto cZ
}
c0:ml= *_i32(a,uint32(c)+uint32(_consts[12]))
AP=int32(*_u8(a,uint32(ml)+16))
mm= *_i32(a,uint32(ml)+12)
bL=0
c1:if bL==AP*22668{goto c2
}
aN=mm+bL
AQ= *_i32(a,uint32(aN))
if AQ!=0{goto c3
}
mn=aN+1280
AR= *_i32(a,uint32(mn))
if AR!=0{goto c4
}
mo=mm
c5: *_i32(a,uint32(aN))=1
mp=mo+bL
*_i32(a,uint32(c)+uint32(_consts[11]))=mp
mq= *_i32(a,uint32(mp+1296))
if mq!=0{goto c6
}
c7:AV= *_i32(a,uint32(c)+uint32(_consts[11]))
mr= *_i32(a,uint32(AV)+1300)
if mr!=0{goto c8
}
c9:ms= *_i32(a,uint32(c)+uint32(_consts[11]))
xq=0
*_i64(a,uint32(ms)+1396)=xq
*_i64(a,uint32(ms)+1388)=xq
AX= *_i32(a,uint32(c)+uint32(_consts[11]))
if AX!=0{goto da
}
c2:AY= *_i32(a,uint32(u))
Fn26098(m,AY,1,8932667,0)
a=m.M
AZ=m.ExcPending
if AZ!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
da:a4= *_i32(a,uint32(i))
a5= *_i32(a,uint32(i)+4)
a6= *_i32(a,uint32(i)+36)
aD= *_i32(a,uint32(i)+32)
fp=0
A0=m.G0
O=A0-208
m.G0=O
ag= *_i32(a,uint32(c))
*_i64(a,uint32(O)+184)=fp
*_i64(a,uint32(O)+192)=fp
mt=0
base.MemoryFill(m,O+108,mt,int32(76))
*_i32(a,uint32(O)+104)=mt
if aD!=0{goto db
}
A1= *_i32(a,uint32(ag)+236)
A2=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
A3= *_i32(a,uint32(A1+A2<<4)+8)
A4= *_i32(a,uint32(c))
A5= *_i32(a,uint32(A4)+236)
A6=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
A7= *_i32(a,uint32(A5+A6<<4)+16)
if A3<A7{goto dc
}
A8= *_i32(a,uint32(c))
mu=A8
dd:cZ= *_i32(a,uint32(mu)+236)
fW=0
A9=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
if cZ==fW{goto de
}
mv=cZ+A9<<4+8
Ba= *_i32(a,uint32(mv))
if Ba<=fW{mz=0
goto df
}
Bb= *_i32(a,uint32(mv)+4)
mw=Bb+fW
mx= *_i32(a,uint32(cZ))
if mx<=mw{goto dg
}
my=0
dh:Bc= *_i32(a,uint32(cZ)+40)
mz=Bc+(mw-my)*176
df:mA=mz
di:if mA==0{goto dj
}
aO=c+243744
Bk= *_i32(a,uint32(c)+uint32(_consts[14]))
if Bk!=0{goto dk
}
Bl= *_i32(a,uint32(c))
Bm= *_i32(a,uint32(Bl)+uint32(_consts[15]))
if Bm==0{goto dl
}
Bn=int32(*_u8(a,uint32(c)+uint32(_consts[16])))
fY=base.B2i32(Bn==1)
aK:if fY==0{goto aL
}
mC=0
Bo= *_i32(a,uint32(c)+uint32(_consts[14]))
if Bo!=0{fZ=mC
goto aM
}
Bp= *_i32(a,uint32(c)+uint32(_consts[17]))
if Bp<=0{fZ=mC
goto aM
}
Bq=int32(*_u8(a,uint32(c)+uint32(_consts[16])))
fZ=base.B2i32(Bq==1)
aM:if fZ!=0{goto aL
}
mD= *_i32(a,uint32(c)+uint32(_consts[18]))
if 0<mD{goto dm
}
c1=mD
dn: *_i32(a,uint32(c)+uint32(_consts[18]))=c1
mE= *_i32(a,uint32(c)+uint32(_consts[19]))
if mE<c1{goto do
}
mF=c1
dp: *_i32(a,uint32(c)+uint32(_consts[19]))=mF
aL:Br= *_i32(a,uint32(c)+uint32(_consts[20]))
Bs= *_i32(a,uint32(c)+uint32(_consts[21]))
Bt=int32(*_u8(a,uint32(c)+uint32(_consts[22])))
Bu=Fn26220(m,aO,Br,Bs,Bt)
a=m.M
Bv=m.ExcPending
if Bv!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
if Bu!=0{goto dq
}
dr:mG=1
f0= *_i32(a,uint32(c)+uint32(_consts[14]))
if f0==mG{goto ds
}
By=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
if By==1{goto dt
}
Bz=int32(*_u8(a,uint32(c)+uint32(_consts[23])))
f1=int32(*_u8(a,uint32(Bz)+uint32(_consts[24])))
mH=f1-1
BA= *_i32(a,uint32(c)+uint32(_consts[25]))
mI=base.I32_div_s(mH+BA,f1)
BB= *_i32(a,uint32(c)+uint32(_consts[26]))
BC=base.I32_div_s(mH+BB,f1)
f2=mI*BC
BD= *_i32(a,uint32(c)+uint32(_consts[27]))
if BD<f2{goto du
}
f3=f0
dv: *_i32(a,uint32(c)+uint32(_consts[28]))=mI
*_i64(a,uint32(c)+uint32(_consts[29]))=0
mL=c+261376
mM=1
if f3==mM{bM=mM
at=mL
goto u
}
mN=f3
f4=mL
dw:L= *_i32(a,uint32(c))
BI= *_i32(a,uint32(L)+uint32(_consts[30]))
if BI!=0{goto dx
}
mO= *_i32(a,uint32(c)+uint32(_consts[31]))
mP= *_i32(a,uint32(c)+uint32(_consts[32]))
mQ= *_i32(a,uint32(c)+uint32(_consts[17]))
BJ=4098
*_u16(a,uint32(L)+uint32(_consts[33]))=uint16(BJ)
*_i32(a,uint32(L)+uint32(_consts[34]))=32
mR= *_i32(a,uint32(c)+uint32(_consts[26]))
mS=31
mT=2
mU= -8
mV= *_i32(a,uint32(c)+uint32(_consts[25]))
mW=(mV+mS)>>(uint(mT)%32)&mU
BK= *_i32(a,uint32(L)+228)
BL= *_i32(a,uint32(BK)+uint32(_consts[35]))
c2= -8400
dy:if c2!=0{goto dz
}
*_i32(a,uint32(L)+uint32(_consts[36]))=L+54112
if mQ<2{goto aN
}
BN=base.I32_div_u_s(int32(2147418101),int32(105))
if uint32(BN)<4112{goto aO
}
mX=431760
f5=Fn26112(m,mX)
a=m.M
if f5==0{goto aO
}
base.MemoryFill(m,f5,int32(0),mX)
f6=f5
dA: *_i32(a,uint32(L)+uint32(_consts[37]))=f6
if f6==0{goto dB
}
dC:mY=base.B2i32(BL!=0)
f7=L+51768
f8=L+61988
c3=L+53448
f9=L+61792
ga=mQ
dD:if ga==0{goto dE
}
BW= *_i32(a,uint32(c3))
BX= *_i32(a,uint32(c3-4))
gb=BW*BX
m0=200
if gb!=0{goto dF
}
dG:gc=gb*m0
gd=Fn26112(m,gc)
a=m.M
if gd==0{goto aP
}
if gc!=0{goto dH
}
dI:ge=gd
dJ: *_i32(a,uint32(f9))=ge
if ge==0{goto dK
}
dL:B0= *_i32(a,uint32(L)+uint32(_consts[38]))
B1= *_i32(a,uint32(L)+uint32(_consts[39]))
B2=int32(*_u8(a,uint32(L)+uint32(_consts[40])))
B3= *_i32(a,uint32(L)+uint32(_consts[34]))
m1=0
B4=Fn26184(m,f8,mO,mP,B0,B1,B2,B3,m1,m1,mY)
a=m.M
B5=m.ExcPending
if B5!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
if B4!=0{goto dM
}
dN:f8=f8+148
c3=c3+80
f9=f9+4
ga=ga-1
goto dD
cO:base.Wasm_trap_unreachable()
for{}
Q:m.G0=lc+16
return ld
dO:Th= *_i32(a,uint32(Q))
xp=0
*_i32(a,uint32(Th)+208)=xp
lc=R
ld=xp
goto Q
cQ:Ak= *_i32(a,uint32(c)+uint32(_consts[41]))
lU=Ak+212
lV=v+12
if lV!=0{*_i32(a,uint32(lU)+4)=1
*_i32(a,uint32(lU))=lV
lW=0
goto cR
}
base.Wasm_trap_unreachable()
for{}
cS: *_i32(a,uint32(fO)+208)=0
Al= *_i32(a,uint32(fO))
lc=v
ld=Al
goto Q
aQ:goto dO
a:Te=int32(m.ExcTag)
Uk=int64(m.ExcVals[0])
m.ExcPending=0
if Te==0{goto dP
}
m.ExcPending=1
dQ:return 0
cT:Ao=m.G0
aC=Ao-16
m.G0=aC
cW=0
*_i32(a,uint32(aC)+12)=cW
*_i32(a,uint32(c)+uint32(_consts[42]))=cW
*_i32(a,uint32(aC)+8)=cW
Ap= *_i32(a,uint32(c)+uint32(_consts[43]))
lX=13568
lY=Ap*lX
lZ= *_i32(a,uint32(c)+uint32(_consts[44]))
l2= *_i32(a,uint32(c)+uint32(_consts[45]))
cX= *_i32(a,uint32(c)+uint32(_consts[46]))
l3=lY+(lZ+l2*cX*lX)
if cX<=cW{goto R
}
l4=1
l5=lZ+(cX-l4)*l2*13568+lY
Aq= *_i32(a,uint32(l5)+uint32(_consts[47]))
if Aq!=l4{goto R
}
Ar= *_i32(a,uint32(l5)+uint32(_consts[48]))
if Ar!=1{goto R
}
*_i32(a,uint32(c)+uint32(_consts[42]))=1
R:l6= *_i32(a,uint32(c)+uint32(_consts[31]))
l7= *_i32(a,uint32(c)+uint32(_consts[32]))
fP= *_i32(a,uint32(l3)+uint32(_consts[48]))
l8=aC+12
l9=aC+8
cY= *_i32(a,uint32(l3)+uint32(_consts[47]))
if cY==0{goto S
}
if l8==0{goto S
}
if l9==0{goto S
}
ma=1
if base.B2i32(fP==ma)&base.B2i32(cY==ma)!=0{goto dR
}
mb=base.I32_div_s(l7*fP,cY)
mc=2
As=base.I32_rem_s(mb,mc)
md=base.I32_div_s(fP*l6,cY)
At=base.I32_rem_s(md,mc)
me=As+mb
mf=At+md
dS: *_i32(a,uint32(l8))=mf
*_i32(a,uint32(l9))=me
S:fQ= *_i32(a,uint32(aC)+8)
fR= *_i32(a,uint32(aC)+12)
if fQ*fR<=76800{goto dT
}
dU: *_i32(a,uint32(c)+uint32(_consts[21]))=fQ
*_i32(a,uint32(c)+uint32(_consts[20]))=fR
Av=int32(*_u8(a,uint32(c)+uint32(_consts[22])))
Aw=Fn26220(m,c+243744,fR,fQ,Av)
a=m.M
Ax=m.ExcPending
if Ax!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
if Aw!=0{goto dV
}
dW:AA= *_i32(a,uint32(c)+uint32(_consts[14]))
if AA==1{goto aR
}
AB=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
if AB==1{goto aR
}
AC=int32(*_u8(a,uint32(c)+uint32(_consts[23])))
fS=int32(*_u8(a,uint32(AC)+uint32(_consts[49])))
mg=fS-1
AD= *_i32(a,uint32(c)+uint32(_consts[25]))
mh=base.I32_div_s(mg+AD,fS)
AE= *_i32(a,uint32(c)+uint32(_consts[26]))
AF=base.I32_div_s(mg+AE,fS)
fT=mh*AF
AG= *_i32(a,uint32(c)+uint32(_consts[27]))
if AG<fT{goto dX
}
dY: *_i32(a,uint32(c)+uint32(_consts[28]))=mh
aR:Fn28615(m,c)
a=m.M
AK=m.ExcPending
if AK!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
m.G0=aC+16
goto cU
dR:me=l7
mf=l6
goto dS
dT:Au=1
*_u8(a,uint32(c+cX)+uint32(_consts[50]))=uint8(Au)
goto dU
dV:Ay= *_i32(a,uint32(c)+uint32(_consts[41]))
Fn26098(m,Ay,2,8556429,0)
a=m.M
Az=m.ExcPending
if Az!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
goto dW
dX:mi= *_i32(a,uint32(c)+uint32(_consts[51]))
if mi!=0{goto dZ
}
d0: *_i64(a,uint32(c)+uint32(_consts[51]))=0
mj=Fn26111(m,8,fT*84)
a=m.M
*_i32(a,uint32(c)+uint32(_consts[51]))=mj
if mj==0{goto d1
}
d2: *_i32(a,uint32(c)+uint32(_consts[27]))=fT
goto dY
dZ:AH= *_i32(a,uint32(mi-4))
Fn38023(m,AH)
a=m.M
goto d0
d1:AI= *_i32(a,uint32(c)+uint32(_consts[41]))
Fn26098(m,AI,2,8907859,0)
a=m.M
AJ=m.ExcPending
if AJ!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
goto d2
cV:AL=1
*_u8(a,uint32(c)+uint32(_consts[52]))=uint8(AL)
*_i32(a,uint32(ai)+uint32(_consts[53]))=ai+524296
*_i32(a,uint32(ai)+uint32(_consts[54]))=ai+458752
*_i32(a,uint32(ai)+uint32(_consts[55]))=ai+327684
*_i32(a,uint32(ai)+uint32(_consts[56]))=ai+196616
*_i32(a,uint32(ai)+uint32(_consts[57]))=ai+65548
goto cW
cX:mk=0
goto cY
cZ: *_i32(a,uint32(c)+uint32(_consts[11]))=0
AO= *_i32(a,uint32(fV))
*_i32(a,uint32(fV))=AO-1
goto c0
c3:bL=bL+22668
goto c1
c4:AS= *_i32(a,uint32(aN+1284))
*_i32(a,uint32(aN+1268))=AS
Ti= *_i64(a,uint32(aN+1288))
*_i64(a,uint32(aN+1272))=Ti
*_i32(a,uint32(mn))=0
AT= *_i32(a,uint32(c)+uint32(_consts[12]))
AU= *_i32(a,uint32(AT)+12)
mo=AU
goto c5
c6: *_i32(a,uint32(mq)+4)=0
goto c7
c8:AW=0
*_u8(a,uint32(mr))=uint8(AW)
goto c9
b:m.G0=W+208
*_i32(a,uint32(S)+uint32(_consts[58]))=0
switch V+1{case 0:goto d3
case 1:goto aQ
default:}
Tc= *_i32(a,uint32(Q))
Fn26098(m,Tc,1,8932967,0)
a=m.M
Td=m.ExcPending
if Td!=0{k=S
l=U
n=X
o=Q
h=R
p=Y
q=Z
r=aa
s=ab
goto a
}
goto aQ
db:mu=ag
goto dd
dc:S=c
U=i
V= -1
W=O
X=t
Q=u
R=v
Y=w
Z=e
aa=f
ab=g
goto b
de:mA=0
goto di
dg:my=mx
goto dh
dj:c0= -1
if aD==0{S=c
U=i
V=c0
W=O
X=t
Q=u
R=v
Y=w
Z=e
aa=f
ab=g
goto b
}
Bd= *_i32(a,uint32(c)+uint32(_consts[14]))
if Bd!=1{S=c
U=i
V=c0
W=O
X=t
Q=u
R=v
Y=w
Z=e
aa=f
ab=g
goto b
}
Be= *_i32(a,uint32(c))
Bf= *_i32(a,uint32(Be)+uint32(_consts[59]))
if Bf!=0{S=c
U=i
V=c0
W=O
X=t
Q=u
R=v
Y=w
Z=e
aa=f
ab=g
goto b
}
fX= *_i32(a,uint32(c))
Bg= *_i32(a,uint32(fX)+uint32(_consts[60]))
mB= *_i32(a,uint32(Bg)+12)
if mB==0{goto aS
}
Bh= *_i32(a,uint32(fX)+uint32(_consts[15]))
if Bh!=0{goto aS
}
Bi= *_i32(a,uint32(fX)+244)
Fn29163(m,mB,Bi)
a=m.M
aS:Bj= *_i32(a,uint32(c))
*_i32(a,uint32(Bj)+uint32(_consts[59]))=1
S=c
U=i
V=c0
W=O
X=t
Q=u
R=v
Y=w
Z=e
aa=f
ab=g
goto b
dk:fY=0
goto aK
dl:fY=1
goto aK
dm:c1=1
goto dn
do:mF=mE
goto dp
dq:Bw= *_i32(a,uint32(c)+uint32(_consts[41]))
Fn26098(m,Bw,2,8556429,0)
a=m.M
Bx=m.ExcPending
if Bx!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
goto dr
u:au=ag+256
c4=0
*_i32(a,uint32(c)+uint32(_consts[61]))=c4
B8=Fn27568(m,c)
a=m.M
if B8==c4{an=c4
goto T
}
B9= *_i32(a,uint32(c)+uint32(_consts[17]))
if B9!=0{an=c4
goto T
}
m2=1
Ca=int32(*_u8(a,uint32(c)+uint32(_consts[16])))
if Ca==m2{an=m2
goto T
}
Cb= *_i32(a,uint32(c)+uint32(_consts[62]))
an=base.B2i32(1<Cb)
T:if an!=0{goto d4
}
if bM==1{dB=c
dC=i
dD=f
dE=g
dF=e
dG=aD
bZ=O
dH=a6
dI=au
dJ=ag
dK=t
dL=an
dM=u
dN=v
dO=aO
dP=at
dQ=a4
dR=a5
dS=w
dT=e
dU=f
dV=g
goto v
}
Cc=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
if Cc==1{dB=c
dC=i
dD=f
dE=g
dF=e
dG=aD
bZ=O
dH=a6
dI=au
dJ=ag
dK=t
dL=an
dM=u
dN=v
dO=aO
dP=at
dQ=a4
dR=a5
dS=w
dT=e
dU=f
dV=g
goto v
}
gf= *_i32(a,uint32(c))
Cd=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
Ce= *_i32(a,uint32(gf+Cd<<2)+uint32(_consts[64]))
if Ce<=0{goto aT
}
bN=0
d5:if bN==32{goto aT
}
Ul= *_f64(a,uint32(bN+(gf+45208)))
*_f64(a,uint32(bN+(c+384080)))=Ul
bN=bN+8
goto d5
ds: *_i64(a,uint32(c)+uint32(_consts[29]))=0
bM=mG
at=c+261376
goto u
dt: *_i64(a,uint32(c)+uint32(_consts[29]))=0
mN=f0
f4=c+261376
goto dw
du:mJ= *_i32(a,uint32(c)+uint32(_consts[51]))
if mJ!=0{goto d6
}
d7: *_i64(a,uint32(c)+uint32(_consts[51]))=0
mK=Fn26111(m,8,f2*84)
a=m.M
*_i32(a,uint32(c)+uint32(_consts[51]))=mK
if mK==0{goto d8
}
d9: *_i32(a,uint32(c)+uint32(_consts[27]))=f2
BH= *_i32(a,uint32(c)+uint32(_consts[14]))
f3=BH
goto dv
d6:BE= *_i32(a,uint32(mJ-4))
Fn38023(m,BE)
a=m.M
goto d7
d8:BF= *_i32(a,uint32(c)+uint32(_consts[41]))
Fn26098(m,BF,2,8907859,0)
a=m.M
BG=m.ExcPending
if BG!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
goto d9
dx:bM=mN
at=f4
goto u
ea:B7= *_i32(a,uint32(c)+uint32(_consts[14]))
bM=B7
at=f4
goto u
dz:a7=L+c2
*_i32(a,uint32(a7)+uint32(_consts[65]))=(mR+mS)>>(uint(mT)%32)&mU
*_i32(a,uint32(a7)+uint32(_consts[66]))=mW
BM=0
*_u8(a,uint32(a7)+uint32(_consts[30]))=uint8(BM)
*_i32(a,uint32(a7)+uint32(_consts[67]))=mV
*_i32(a,uint32(a7)+uint32(_consts[68]))=mR
*_i32(a,uint32(a7)+uint32(_consts[69]))=mW
c2=c2+80
goto dy
aN:goto ea
aO:f6=0
goto dA
dB:Fn26098(m,L+51768,2,8458407,0)
a=m.M
BO=m.ExcPending
if BO!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
goto dC
dE:BP= *_i32(a,uint32(L)+uint32(_consts[38]))
BQ= *_i32(a,uint32(L)+uint32(_consts[39]))
BR=int32(*_u8(a,uint32(L)+uint32(_consts[40])))
BS= *_i32(a,uint32(L)+uint32(_consts[34]))
mZ=0
BT=Fn26184(m,L+69172,mO,mP,BP,BQ,BR,BS,mZ,mZ,mY)
a=m.M
BU=m.ExcPending
if BU!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
if BT!=0{goto eb
}
ec: *_i64(a,uint32(L)+uint32(_consts[70]))= -1
goto aN
eb:Fn26098(m,f7,2,8670681,0)
a=m.M
BV=m.ExcPending
if BV!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
goto ec
aP:ge=0
goto dJ
dF:BY=base.I32_div_u_s(int32(2147418101),gb)
if uint32(BY)<uint32(m0){goto aP
}
goto dG
dH:base.MemoryFill(m,gd,int32(0),gc)
goto dI
dK:Fn26098(m,f7,2,9160298,0)
a=m.M
BZ=m.ExcPending
if BZ!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
goto dL
dM:Fn26098(m,f7,2,8670781,0)
a=m.M
B6=m.ExcPending
if B6!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
goto dN
aU:IQ=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
re=0
*_i32(a,uint32(aW+IQ<<2)+uint32(_consts[71]))=re
*_i32(a,uint32(d)+184)=aj
IR= *_i32(a,uint32(b))
IS= *_i32(a,uint32(IR)+uint32(_consts[4]))
if IS==re{goto ed
}
ee:if ec==0{goto aV
}
rf=d+184
*_i32(a,uint32(rf)+4)=ec
IU= *_i32(a,uint32(b)+uint32(_consts[72]))
if IU==0{goto w
}
ed=b+590088
ih= *_i32(a,uint32(b))
IV= *_i32(a,uint32(ih)+uint32(_consts[4]))
if IV!=0{goto aW
}
IW= *_i32(a,uint32(b)+uint32(_consts[73]))
if IW==0{goto aW
}
IX= *_i32(a,uint32(b)+uint32(_consts[74]))
if IX!=0{ee=ed
goto U
}
aW:rg= *_i32(a,uint32(b)+uint32(_consts[46]))
if rg==0{goto ef
}
if rg<=0{goto w
}
I2= *_i32(a,uint32(b)+uint32(_consts[75]))
if I2!=0{goto eg
}
ri=0
eh:ee=ri
U: *_i32(a,uint32(rf)+4)=ee
w:I3= *_i32(a,uint32(d)+184)
rj=I3
ei:Tu= *_i64(a,uint32(aj)+160)
xM= *_i64(a,uint32(aj)+152)
*_i64(a,uint32(eb))=xM
Tv= *_i64(a,uint32(aj)+160)
*_i64(a,uint32(ia))=Tv
*_i32(a,uint32(b)+uint32(_consts[76]))=rj
*_i64(a,uint32(d)+192)=Tu-xM
ll= *_i64(a,uint32(aj)+152)
Tw= *_i64(a,uint32(b)+uint32(_consts[77]))
if ll<Tw{goto ej
}
ek:ac= *_i32(a,uint32(aj)+172)
*_i32(a,uint32(b)+uint32(_consts[78]))=127
if ac&8323072!=0{goto el
}
rm= *_i32(a,uint32(b))
I4= *_i32(a,uint32(rm)+uint32(_consts[79]))
if I4==0{goto aX
}
ef=0
eg=127
il=rm+80236
em:if base.B2i32(ef==7)==0{goto en
}
if 127<eg{goto aX
}
ro=eg
eo: *_i32(a,uint32(b)+uint32(_consts[78]))=ro
aX:if ac&58720256!=0{goto ep
}
ay= *_i32(a,uint32(b))
Jc= *_i32(a,uint32(ay)+uint32(_consts[79]))
if Jc!=0{goto eq
}
Jo=0
*_u8(a,uint32(b)+uint32(_consts[80]))=uint8(Jo)
V:ip=1
Jp=int32(uint32(ac)>>30)&ip
*_u8(a,uint32(b)+uint32(_consts[81]))=uint8(Jp)
Jq=int32(*_u8(a,uint32(b)+uint32(_consts[82])))
Jr=Jq&(int32(uint32(ac)>>27)^ -1)
*_u8(a,uint32(b)+uint32(_consts[83]))=uint8(Jr)
Js=int32(*_u8(a,uint32(b)+uint32(_consts[84])))
Jt=Js|int32(uint32(ac)>>28)&ip
*_u8(a,uint32(b)+uint32(_consts[85]))=uint8(Jt)
Ju=int32(*_u8(a,uint32(b)+uint32(_consts[86])))
Jv=Ju|int32(uint32(ac)>>29)&ip
*_u8(a,uint32(b)+uint32(_consts[87]))=uint8(Jv)
if ac&67108864!=0{goto er
}
es:Jx= *_i32(a,uint32(aj)+172)
*_i32(a,uint32(z))=Jx&1
Jy= *_i32(a,uint32(d)+124)
if Jy!=0{goto et
}
eu:JR= *_i32(a,uint32(d)+132)
if JR==0{goto ev
}
ew:if id!=0{goto ex
}
tC=0
M6= *_i32(a,uint32(b)+uint32(_consts[14]))
if M6!=0{jl=tC
goto aY
}
M7= *_i32(a,uint32(b)+uint32(_consts[17]))
if M7<=0{jl=tC
goto aY
}
M8=int32(*_u8(a,uint32(b)+uint32(_consts[16])))
jl=base.B2i32(M8==1)
aY:if jl==0{goto x
}
M9= *_i32(a,uint32(b)+uint32(_consts[88]))
if M9!=1{goto x
}
Na=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
tD=int32(*_u8(a,uint32(ic+Na)))
if tD==0{goto ey
}
cp= *_i32(a,uint32(b))
lw= *_i64(a,uint32(cp)+uint32(_consts[89]))
T5= *_i64(a,uint32(cp)+uint32(_consts[90]))
fz=lw-T5
Ne=Fn28608(m,b)
a=m.M
if Ne==0{bH=fz
goto aZ
}
Nf=int32(*_u8(a,uint32(b)+uint32(_consts[91])))
if Nf==0{goto ez
}
eA:yz=0-lw
if fz<yz{goto eB
}
yA=yz
eC:bH=yA
aZ:cq= *_i32(a,uint32(b)+uint32(_consts[92]))
T6=base.I64_div_s(lw,int64(100))
eD= *_i32(a,uint32(b)+uint32(_consts[93]))
if eD!=0{goto eD
}
lx=base.I64_extend_i32_s(cq)
a0:Nh= *_i32(a,uint32(cp)+uint32(_consts[4]))
if Nh==0{goto eE
}
tQ=200
Ni= *_i32(a,uint32(b)+uint32(_consts[44]))
Nj= *_i32(a,uint32(b)+uint32(_consts[45]))
Nk= *_i32(a,uint32(b)+uint32(_consts[46]))
tR=13568
Nl= *_i32(a,uint32(b)+uint32(_consts[43]))
tS= *_i32(a,uint32(Ni+Nj*Nk*tR+Nl*tR)+uint32(_consts[94]))
tT=tS>>4
if tT<=tQ{goto eF
}
tU=tT
eG:bI=base.I64_extend_i32_s(tS)
jo=tU
eH:yB=T6+1
if 0<bH{goto eI
}
if 0<=bH{cU=bI
goto a1
}
Ua=base.I64_div_s(bH,yB)
yF=0-Ua
yG=int64(*_i32(a,uint32(b)+uint32(_consts[95])))
if yF<yG{goto eJ
}
yH=yG
eK:Ub=base.I64_div_s(base.I64_extend32_s(yH)*bI,int64(200))
cU=Ub+bI
a1:tV= *_i32(a,uint32(b)+uint32(_consts[96]))
if tV!=0{goto eL
}
ly=cU
eM:yK=2147483647
if yK<=ly{goto eN
}
yL=ly
eO:tW=base.I32_wrap_i64(yL)
if tW<jo{goto eP
}
tX=tW
eQ:a2=tX
eR:Nm=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
*_i32(a,uint32(aW+Nm<<2)+uint32(_consts[97]))=a2
tY= *_i32(a,uint32(b)+uint32(_consts[20]))
tZ= *_i32(a,uint32(b)+uint32(_consts[21]))
*_i32(a,uint32(b)+uint32(_consts[98]))=a2
Nn=Fn29500(m,b+243744)
a=m.M
if Nn==0{jp=a2
goto a2
}
No= *_i32(a,uint32(b)+uint32(_consts[88]))
if No==1{jp=a2
goto a2
}
z3=float64(2.147483647e+09)
Np= *_i32(a,uint32(b)+uint32(_consts[32]))
Nq= *_i32(a,uint32(b)+uint32(_consts[31]))
z4=base.F64_mul(base.F64_div(base.F64_convert_i32_s(Np*Nq),base.F64_convert_i32_s(tY*tZ)),base.F64_convert_i32_s(a2))
if base.F64_ge(z4,z3)!=0{goto eS
}
z5=z4
eT:t0=base.I32_trunc_sat_f64_s(z5)
*_i32(a,uint32(b)+uint32(_consts[98]))=t0
jp=t0
a2:yM=2147483647
yN=base.I64_div_s(base.I64_extend_i32_s(jp)<<12,base.I64_extend_i32_s(tY*tZ))
if yM<=yN{goto eU
}
yO=yN
eV: *_u32(a,uint32(b)+uint32(_consts[99]))=uint32(yO)
*_i32(a,uint32(b)+uint32(_consts[100]))=a2
x:Nr=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
jq=int32(*_u8(a,uint32(ic+Nr)))
Ns= *_i32(a,uint32(d)+132)
if Ns==0{goto a3
}
Nt=int32(*_u8(a,uint32(d)+112))
if Nt==0{goto a3
}
Nu=1
*_u8(a,uint32(d)+112)=uint8(Nu)
a3:Nv= *_i32(a,uint32(b)+uint32(_consts[101]))
*_i32(a,uint32(d)+180)=Nv
if id!=0{goto W
}
jr=1
t1= *_i32(a,uint32(b)+uint32(_consts[14]))
if t1==jr{goto a4
}
Nw=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if Nw==1{goto a4
}
Nx= *_i32(a,uint32(b)+uint32(_consts[14]))
if Nx!=0{goto eW
}
Ny= *_i32(a,uint32(b))
Nz= *_i32(a,uint32(Ny)+uint32(_consts[15]))
if Nz==0{goto eX
}
NA=int32(*_u8(a,uint32(b)+uint32(_consts[16])))
js=base.B2i32(NA==1)
a5:if js==0{goto W
}
a4:NB= *_i32(a,uint32(b)+uint32(_consts[102]))
if NB==0{jt=jr
goto a6
}
NC= *_i32(a,uint32(b)+uint32(_consts[103]))
if NC==0{jt=jr
goto a6
}
ND= *_i32(a,uint32(z))
jt=ND
a6:t2=jt&base.B2i32(uint32((jq-6)&255)<254)
t3=base.B2i32(t2==0)
if t2!=0{ju=t3
goto a7
}
if t1==1{ju=t3
goto a7
}
t4=1
NE=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if NE!=t4{goto W
}
ju=t4
a7: *_u8(a,uint32(d)+112)=uint8(ju)
W:NF= *_i32(a,uint32(b)+uint32(_consts[14]))
if NF!=0{goto eY
}
NG= *_i32(a,uint32(b))
NH= *_i32(a,uint32(NG)+uint32(_consts[15]))
if NH==0{goto eZ
}
NI=int32(*_u8(a,uint32(b)+uint32(_consts[16])))
jv=base.B2i32(NI==1)
a8:if jv==0{goto a9
}
NJ=int32(*_u8(a,uint32(b)+uint32(_consts[104])))
if NJ!=3{goto a9
}
jw= *_i32(a,uint32(b)+uint32(_consts[105]))
y= *_i32(a,uint32(b)+uint32(_consts[106]))
eE= *_i32(a,uint32(b))
NK= *_i32(a,uint32(eE)+uint32(_consts[4]))
t5= *_i32(a,uint32(b)+uint32(_consts[107]))
t6=base.B2i32(NK==0)&base.B2i32(t5==1)
if t6!=0{goto e0
}
bw=jw
e1:t9= *_i32(a,uint32(b)+uint32(_consts[108]))
ua= *_i32(a,uint32(b)+uint32(_consts[109]))
NL=int32(*_u8(a,uint32(b)+uint32(_consts[110])))
ub=NL&253
if ub==0{goto ba
}
if ua!=0{goto ba
}
NM=int32(*_u8(a,uint32(eE)+uint32(_consts[111])))
if NM!=1{goto e2
}
ba: *_i64(a,uint32(y)+80)=4598175219545276416
*_i32(a,uint32(y)+4)=5
e2:NN= *_i32(a,uint32(b)+uint32(_consts[101]))
if 10<=NN{goto e3
}
uc=0
e4: *_i32(a,uint32(y)+104)=1
*_i32(a,uint32(y)+108)=uc
if ub==0{goto d
}
NP= *_i32(a,uint32(b)+uint32(_consts[112]))
if NP==0{goto e5
}
e6:NR= *_i32(a,uint32(b)+uint32(_consts[14]))
if NR!=0{goto X
}
NS= *_i32(a,uint32(b)+uint32(_consts[17]))
if NS<=0{goto X
}
NT=int32(*_u8(a,uint32(b)+uint32(_consts[16])))
if NT!=1{goto X
}
NU=int32(*_u8(a,uint32(b)+uint32(_consts[91])))
if NU!=0{goto d
}
NV= *_i32(a,uint32(b)+uint32(_consts[113]))
if NV!=0{goto d
}
X:NW=int32(*_u8(a,uint32(b)+uint32(_consts[114])))
if NW!=0{goto d
}
NX= *_i32(a,uint32(b)+uint32(_consts[115]))
if NX|ua!=0{goto d
}
ud= *_i32(a,uint32(b)+uint32(_consts[43]))
if 0<ud{goto d
}
ue= *_i32(a,uint32(b)+uint32(_consts[116]))
NY= *_i32(a,uint32(b)+uint32(_consts[62]))
if ue!=NY{goto d
}
uf= *_i32(a,uint32(eE)+uint32(_consts[117]))
ug=12
if t9<=ug{goto e7
}
uh=t9
e8:if uf<uh+4{goto d
}
if 2<=ue{goto e9
}
fa:if base.B2i32(235<uint32(uf))&base.B2i32(21<=bw)!=0{goto d
}
ui= *_i32(a,uint32(b)+uint32(_consts[118]))
if ui==0{goto bb
}
if 29<ui{goto bb
}
if 40<bw{goto d
}
bb:N1=int32(*_u8(a,uint32(eE)+uint32(_consts[111])))
if N1!=1{goto fb
}
d: *_i32(a,uint32(y)+104)=0
fc:On= *_i32(a,uint32(b)+uint32(_consts[14]))
ur=On
fd:if ur==1{goto bc
}
Or=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if Or==1{goto bc
}
fe:Os=int32(*_u8(a,uint32(b)+uint32(_consts[87])))
if Os==1{goto ff
}
fg:Ou=int32(*_u8(a,uint32(b)+uint32(_consts[119])))
if Ou==1{goto fh
}
fi:Ox=int32(*_u8(a,uint32(b)+uint32(_consts[83])))
*_u8(a,uint32(b)+uint32(_consts[120]))=uint8(Ox)
Oy=int32(*_u8(a,uint32(b)+uint32(_consts[85])))
us=int32(*_u8(a,uint32(d)+112))
if us!=0{goto fj
}
ut=0
fk: *_i32(a,uint32(d)+108)=(ut|base.B2i32(us==3))&1
bc:P=d+176
Oz=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
uu=int32(*_u8(a,uint32(aW+Oz)+uint32(_consts[121])))
OA= *_i32(a,uint32(d)+132)
eG=0
uv=int32(*_u8(a,uint32(d)+112))
OB= *_i32(a,uint32(d)+124)
*_i32(a,uint32(b)+uint32(_consts[113]))=eG
switch jq&255{case 0:goto fl
case 1:goto fm
case 2:goto fn
case 3:goto fo
case 4:goto fp
case 5:goto fq
case 6:goto fr
default:}
e:OM=int32(*_u8(a,uint32(b)+uint32(_consts[80])))
if OM!=1{goto y
}
ON= *_i32(a,uint32(b)+uint32(_consts[14]))
if ON==1{goto y
}
OO=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if OO==1{goto y
}
uA=int32(*_u8(a,uint32(b)+uint32(_consts[122])))
*_u8(a,uint32(P)+2)=uint8(uA)
OP=int32(*_u8(a,uint32(b)+uint32(_consts[123])))
*_u8(a,uint32(P)+1)=uint8(OP)
uB=int32(*_u8(a,uint32(b)+uint32(_consts[124])))
*_u8(a,uint32(P))=uint8(uB)
OQ= *_i32(a,uint32(b))
jB=OQ+256
if uB==1{goto fs
}
if uA&1==0{goto bd
}
ft:OU=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
OV=3
*_u8(a,uint32(jB+OU))=uint8(OV)
bd:OW=int32(*_u8(a,uint32(b)+uint32(_consts[123])))
if OW!=1{goto y
}
OX=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
OY=6
*_u8(a,uint32(jB+OX))=uint8(OY)
y:if base.B2i32(OA==eG)&(base.B2i32(uv==3)|base.B2i32(uv==eG)&base.B2i32(OB!=eG))!=0{goto fu
}
fv:O1= *_i32(a,uint32(b)+uint32(_consts[14]))
if O1==1{goto z
}
O2=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if O2==1{goto z
}
jC= *_i32(a,uint32(b))
eH=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
O3=int32(*_u8(a,uint32(jC+eH)+256))
if O3==0{goto fw
}
uC=0
base.MemoryFill(m,d,uC,int32(64))
cs=uC
jD=b+244144
jE=d|8
jF=7
fx:if cs==8{goto be
}
eI=d+cs<<3
O4= *_i32(a,uint32(eI)+4)
if O4!= -1{goto fy
}
fz:uF=1
cs=cs+uF
jD=jD+4
jE=jE+8
jF=jF-uF
goto fx
bf:ea= -1
if rb==0{S=ax
U=b5
V=ea
W=b6
X=b7
Q=b8
R=b9
Y=ca
Z=cb
aa=cc
ab=cd
goto b
}
IJ= *_i32(a,uint32(ax)+uint32(_consts[14]))
if IJ!=1{S=ax
U=b5
V=ea
W=b6
X=b7
Q=b8
R=b9
Y=ca
Z=cb
aa=cc
ab=cd
goto b
}
IK= *_i32(a,uint32(ax))
IL= *_i32(a,uint32(IK)+uint32(_consts[59]))
if IL!=0{S=ax
U=b5
V=ea
W=b6
X=b7
Q=b8
R=b9
Y=ca
Z=cb
aa=cc
ab=cd
goto b
}
h9= *_i32(a,uint32(ax))
IM= *_i32(a,uint32(h9)+uint32(_consts[60]))
rc= *_i32(a,uint32(IM)+12)
if rc==0{goto bg
}
IN= *_i32(a,uint32(h9)+uint32(_consts[15]))
if IN!=0{goto bg
}
IO= *_i32(a,uint32(h9)+244)
Fn29163(m,rc,IO)
a=m.M
bg:IP= *_i32(a,uint32(ax))
*_i32(a,uint32(IP)+uint32(_consts[59]))=1
S=ax
U=b5
V=ea
W=b6
X=b7
Q=b8
R=b9
Y=ca
Z=cb
aa=cc
ab=cd
goto b
bh:if h0!=0{b=hY
F=hZ
aj=h0
ia=qZ
eb=q0
ec=q1
d=h1
ib=q3
ic=q4
aW=q5
z=h2
id=q6
G=h3
H=h4
ae=q7
rd=q8
ie=q9
ig=ra
E=h5
I=h6
J=h7
K=h8
goto aU
}
ax=hY
b5=hZ
rb=q2
b6=h1
b7=h2
b8=h3
b9=h4
ca=h5
cb=h6
cc=h7
cd=h8
goto bf
bi:d7= *_i32(a,uint32(D))
H4=int32(*_u8(a,uint32(D)+uint32(_consts[63])))
aV=int32(*_u8(a,uint32(d7+H4)+506))
if aV==0{goto fA
}
H5= *_i32(a,uint32(d7)+236)
H6=int32(*_u8(a,uint32(D)+uint32(_consts[13])))
hA= -1
fB:if hA==aV|aV>>31{goto bj
}
hB=hA+1
qx=Fn29253(m,H5,hB,H6)
a=m.M
if qx==0{goto bj
}
H7= *_i32(a,uint32(qx)+172)
if H7!=1{hA=hB
goto fB
}
qy=hB
fC:if qy== -1{bn=aV
bo=bm
goto j
}
H8= *_i32(a,uint32(D)+uint32(_consts[88]))
if H8==3{bn=aV
bo=bm
goto j
}
qz=1
H9= *_i32(a,uint32(D)+uint32(_consts[14]))
if H9==qz{bn=aV
bo=bm
goto j
}
Ia=int32(*_u8(a,uint32(D)+uint32(_consts[13])))
if Ia==1{bn=aV
bo=bm
goto j
}
b2=qz
fD:hC=1
*_i32(a,uint32(dZ))=hC
d8=0
Ib= *_i32(a,uint32(D)+uint32(_consts[125]))
if Ib<2{goto A
}
Ic=int32(*_u8(a,uint32(D)+uint32(_consts[63])))
Id=int32(*_u8(a,uint32(Ic+(d7+256))))
if Id!=3{goto A
}
Ie= *_i32(a,uint32(D)+uint32(_consts[14]))
if Ie==1{goto bk
}
qA=int32(*_u8(a,uint32(D)+uint32(_consts[13])))
if qA==1{goto bk
}
If= *_i32(a,uint32(D))
qB= *_i32(a,uint32(If)+236)
if qB==0{goto A
}
qC=qB+qA<<4
qD= *_i32(a,uint32(qC)+8)
if qD==0{goto A
}
if b2!=0{bn=d8
bo=b2
goto j
}
qE=0
Ig= *_i32(a,uint32(qC+8)+8)
if qD!=Ig{hD=d8
hE=hC
b3=qE
goto bl
}
bn=d8
bo=qE
j:qF=0
*_i32(a,uint32(dZ))=qF
hD=bn
hE=qF
b3=bo
bl:Ih= *_i32(a,uint32(D)+uint32(_consts[14]))
if Ih==1{hF=b3
goto bm
}
Ii=int32(*_u8(a,uint32(D)+uint32(_consts[13])))
if Ii!=1{d9=hD
hG=hE
hH=b3
goto fE
}
hF=b3
bm:qG=1
*_i32(a,uint32(dZ))=qG
d9=0
hG=qG
hH=hF
fE: *_i32(a,uint32(b1)+124)=hG
Ij=int32(*_u8(a,uint32(D)+uint32(_consts[63])))
qH= *_i32(a,uint32(d7+Ij<<2)+uint32(_consts[71]))
if qH==0{af=d9
goto bn
}
Ik= *_i32(a,uint32(D)+uint32(_consts[14]))
if Ik==1{af=d9
goto bn
}
Il=int32(*_u8(a,uint32(D)+uint32(_consts[13])))
if Il==1{goto fF
}
qI=qH
fG:af=qI
bn:if hG!=0{goto fH
}
IB= *_i32(a,uint32(D))
br= *_i32(a,uint32(IB)+236)
IC=int32(*_u8(a,uint32(D)+uint32(_consts[13])))
if br==0{goto fI
}
hS=br+IC<<4+8
hT=0
if hT<=af{goto fJ
}
IF=int32(*_u8(a,uint32(br)+48))
if uint32(IF)<uint32(0-af){hW=hT
goto bo
}
IG= *_i32(a,uint32(hS)+4)
hU=IG+af
if 0<=hU{hV=hU
goto bp
}
IH= *_i32(a,uint32(br))
hV=IH+hU
bp:II= *_i32(a,uint32(br)+40)
hW=II+hV*176
bo:hX=hW
fK:if hX==0{ax=D
b5=dY
rb=hH
b6=b1
b7=d0
b8=d1
b9=d2
ca=d3
cb=d4
cc=d5
cd=d6
goto bf
}
*_i32(a,uint32(D)+uint32(_consts[5]))=1
b=D
F=dY
aj=hX
ia=hq
eb=hr
ec=0
d=b1
ib=hs
ic=ht
aW=hu
z=d0
id=hv
G=d1
H=d2
ae=hw
rd=hx
ie=hy
ig=hz
E=d3
I=d4
J=d5
K=d6
goto aU
k:HX=int32(*_u8(a,uint32(dA+au)))
if HX==4{goto fL
}
fM:if b0==0{D=c
dY=i
hq=f
hr=g
dZ=e
bm=aD
b1=O
hs=a6
ht=au
hu=ag
d0=t
hv=an
d1=u
d2=v
hw=aO
hx=at
hy=a4
hz=a5
d3=w
d4=e
d5=f
d6=g
goto bi
}
dW=0
HZ= *_i32(a,uint32(c))
dX= *_i32(a,uint32(HZ)+236)
H0=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
if dX==dW{goto fN
}
qq=dX+H0<<4+8
H1= *_i32(a,uint32(qq))
if H1<=dW{qu=0
goto fO
}
H2= *_i32(a,uint32(qq)+4)
qr=H2+dW
qs= *_i32(a,uint32(dX))
if qs<=qr{goto fP
}
qt=0
fQ:H3= *_i32(a,uint32(dX)+40)
qu=H3+(qr-qt)*176
fO:qv=qu
fR:qw=1
*_i32(a,uint32(e))=qw
*_i32(a,uint32(O)+124)=qw
hY=c
hZ=i
h0=qv
qZ=f
q0=g
q1=dW
q2=aD
h1=O
q3=a6
q4=au
q5=ag
h2=t
q6=an
h3=u
h4=v
q7=aO
q8=at
q9=a4
ra=a5
h5=w
h6=e
h7=f
h8=g
goto bh
v: *_i32(a,uint32(bZ)+132)=0
D=dB
dY=dC
hq=dD
hr=dE
dZ=dF
bm=dG
b1=bZ
hs=dH
ht=dI
hu=dJ
d0=dK
hv=dL
d1=dM
d2=dN
hw=dO
hx=dP
hy=dQ
hz=dR
d3=dS
d4=dT
d5=dU
d6=dV
goto bi
d4:qa=bM
fS:if qa==1{dB=c
dC=i
dD=f
dE=g
dF=e
dG=aD
bZ=O
dH=a6
dI=au
dJ=ag
dK=t
dL=an
dM=u
dN=v
dO=aO
dP=at
dQ=a4
dR=a5
dS=w
dT=e
dU=f
dV=g
goto v
}
qb=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
if qb==1{dB=c
dC=i
dD=f
dE=g
dF=e
dG=aD
bZ=O
dH=a6
dI=au
dJ=ag
dK=t
dL=an
dM=u
dN=v
dO=aO
dP=at
dQ=a4
dR=a5
dS=w
dT=e
dU=f
dV=g
goto v
}
qc=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
qd=int32(*_u8(a,uint32(au+qc)))
if qd==4{goto fT
}
fU:hl=base.B2i32(qd==5)
bq: *_i32(a,uint32(O)+132)=hl
qf=0
HF= *_i32(a,uint32(c)+uint32(_consts[102]))
if HF==qf{dz=qf
goto Y
}
HG= *_i32(a,uint32(t))
HH= *_i32(a,uint32(c))
dx= *_i32(a,uint32(HH)+236)
hm=0
if dx==hm{goto fV
}
qg=dx+qb<<4+8
HI= *_i32(a,uint32(qg))
if HI<=hm{qk=0
goto fW
}
HJ= *_i32(a,uint32(qg)+4)
qh=HJ+hm
qi= *_i32(a,uint32(dx))
if qi<=qh{goto fX
}
qj=0
fY:HK= *_i32(a,uint32(dx)+40)
qk=HK+(qh-qj)*176
fW:dy=qk
fZ:if dy==0{dz=1
goto Y
}
HL=int32(*_u8(a,uint32(c)+uint32(_consts[84])))
if HL==0{goto f0
}
ql=1
f1:HN=int32(*_u8(a,uint32(c)+uint32(_consts[86])))
if HN==0{goto f2
}
f3:HP= *_i32(a,uint32(c)+uint32(_consts[126]))
dz=(base.B2i32(HP==0)|HG)&1
Y:HQ= *_i32(a,uint32(O)+132)
bY=dz&HQ
*_i32(a,uint32(O)+132)=bY
dA=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
HR= *_i32(a,uint32(c)+uint32(_consts[127]))
if HR==0{b0=bY
goto k
}
HS=int32(*_u8(a,uint32(dA+au)))
if HS&254!=4{b0=bY
goto k
}
qn=ag+7524
HT= *_i32(a,uint32(qn+dA<<2))
hn=dA
ho=qn
hp=ag+13774
f4:if hn==0{b0=bY
goto k
}
HU= *_i32(a,uint32(ho))
if HU==HT{goto f5
}
qp=1
hn=hn-qp
ho=ho+4
hp=hp+qp
goto f4
aT:base.MemoryCopy(m,c+590404,gf+69512,int32(76))
T=O+108
m3= *_i32(a,uint32(t))
m4=0
Cf=m.G0
A=Cf-512
m.G0=A
x= *_i32(a,uint32(c))
av=x+256
Cg= *_i32(a,uint32(c)+uint32(_consts[14]))
if Cg!=0{goto Z
}
Ch= *_i32(a,uint32(c)+uint32(_consts[17]))
if Ch<=0{goto Z
}
Ci=int32(*_u8(a,uint32(c)+uint32(_consts[16])))
if Ci!=1{goto Z
}
Cj= *_i32(a,uint32(c))
m5= *_i32(a,uint32(Cj)+236)
Ck= *_i32(a,uint32(m5))
Cl=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
c5=Fn28597(m,m5,Ck,Cl)
a=m.M
if c5==0{goto f6
}
if c5<=0{goto aa
}
Cm= *_i32(a,uint32(c)+uint32(_consts[126]))
if Cm<=c5{goto aa
}
*_i32(a,uint32(c)+uint32(_consts[126]))=c5
aa:m6=x+6016
m7=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
Cn=int32(*_u8(a,uint32(m6+m7)))
*_u8(a,uint32(T)+4)=uint8(Cn)
if m3&1!=0{goto br
}
Co= *_i32(a,uint32(x)+uint32(_consts[128]))
if Co<=m7{goto br
}
Cp= *_i32(a,uint32(c))
Cq=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
m8= *_i32(a,uint32(Cp+Cq<<2)+uint32(_consts[97]))
Cr=Fn27568(m,c)
a=m.M
if Cr!=0{goto f7
}
f8: *_i32(a,uint32(c)+uint32(_consts[100]))=m8
br:Cu= *_i32(a,uint32(c)+uint32(_consts[126]))
if Cu<=0{goto f9
}
ga:CL= *_i32(a,uint32(x)+uint32(_consts[128]))
CM=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
if CL!=CM{goto h
}
nk= *_i32(a,uint32(c)+uint32(_consts[17]))
if 32<=nk{goto gb
}
gh=16
gc:xr=0
*_i64(a,uint32(c)+uint32(_consts[129]))=xr
*_i64(a,uint32(c)+uint32(_consts[130]))=xr
no= *_i32(a,uint32(c)+uint32(_consts[126]))
if gh<no{goto gd
}
a8=no
ge:if a8<=1{goto gf
}
np=a8
gg:nq=1
ah=nq
c6=c+383656
c7=c+383496
bP=nq
gh:if ah==np{nA=a8
goto bs
}
xs=0
*_i64(a,uint32(A)+256)=xs
*_i64(a,uint32(A)+248)=xs
CP= *_i32(a,uint32(c))
a9= *_i32(a,uint32(CP)+236)
CQ=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
if a9==0{goto gi
}
gi=a9+CQ<<4+8
gj=0
if gj<=ah{goto gj
}
CT=int32(*_u8(a,uint32(a9)+48))
if uint32(CT)<uint32(0-ah){gm=gj
goto bt
}
CU= *_i32(a,uint32(gi)+4)
gk=CU+ah
if 0<=gk{gl=gk
goto bu
}
CV= *_i32(a,uint32(a9))
gl=CV+gk
bu:CW= *_i32(a,uint32(a9)+40)
gm=CW+gl*176
bt:gn=gm
gk:CX= *_i32(a,uint32(c))
ba= *_i32(a,uint32(CX)+236)
bQ=ah-1
CY=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
if ba==0{goto gl
}
gp=ba+CY<<4+8
gq=0
if gq<=bQ{goto gm
}
C1=int32(*_u8(a,uint32(ba)+48))
if uint32(C1)<uint32(0-bQ){gt=gq
goto bv
}
C2= *_i32(a,uint32(gp)+4)
gr=C2+bQ
if 0<=gr{gs=gr
goto bw
}
C3= *_i32(a,uint32(ba))
gs=C3+gr
bw:C4= *_i32(a,uint32(ba)+40)
gt=C4+gs*176
bv:gu=gt
gn:if gn==0{gv=bP
goto bx
}
if gu==0{gv=bP
goto bx
}
*_i32(a,uint32(c7))= -1
*_i64(a,uint32(c6))=0
*_i32(a,uint32(A)+252)=gu
*_i32(a,uint32(A)+248)=gn
Fn29516(m,c,A+248)
a=m.M
C5=m.ExcPending
if C5!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
nx= *_i32(a,uint32(c)+uint32(_consts[109]))
*_i32(a,uint32(c7))=nx
xt= *_i64(a,uint32(c)+uint32(_consts[131]))
*_i64(a,uint32(c6))=xt
ny=1
if base.B2i32(nx==ny)&base.B2i32(uint32(ny)<uint32(ah))!=0{goto gp
}
Tj= *_i64(a,uint32(c)+uint32(_consts[129]))
*_i64(a,uint32(c)+uint32(_consts[129]))=Tj+xt
gv=bP+1
bx:ah=ah+1
c6=c6+8
c7=c7+4
bP=gv
goto gh
h:m.G0=A+512
HB= *_i32(a,uint32(c)+uint32(_consts[14]))
qa=HB
goto fS
Z:Df= *_i32(a,uint32(c)+uint32(_consts[132]))
if Df==0{goto ab
}
Dg=int32(*_u8(a,uint32(c)+uint32(_consts[133])))
if Dg&2==0{goto ab
}
Dh= *_i32(a,uint32(c)+uint32(_consts[134]))
if Dh==0{goto ab
}
Di=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
nC=int32(*_u8(a,uint32(av+Di)))
*_i32(a,uint32(T)+16)=base.B2i32(nC!=3)&base.B2i32(nC!=6)
ab:Dj= *_i32(a,uint32(c)+uint32(_consts[135]))
if Dj==0{goto by
}
Dk=int32(*_u8(a,uint32(c)+uint32(_consts[136])))
if Dk!=1{goto by
}
gw=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
Dl=int32(*_u8(a,uint32(x+gw)+uint32(_consts[137])))
*_u8(a,uint32(T)+4)=uint8(Dl)
nD=int32(*_u8(a,uint32(gw+av)))
*_i32(a,uint32(T)+16)=base.B2i32(nD!=3)&base.B2i32(nD!=6)
if gw!=0{goto h
}
le=0
*_i64(a,uint32(x)+uint32(_consts[138]))=le
*_i64(a,uint32(x)+uint32(_consts[139]))=le
*_i64(a,uint32(x)+uint32(_consts[140]))=le
Dm= *_i32(a,uint32(c))
Fn29695(m,Dm+49304,c,av)
a=m.M
Dn=m.ExcPending
if Dn!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
goto h
f6: *_i32(a,uint32(c)+uint32(_consts[126]))=0
goto aa
f7:Cs= *_i32(a,uint32(c)+uint32(_consts[20]))
Ct= *_i32(a,uint32(c)+uint32(_consts[21]))
Fn29505(m,c,m8,Cs,Ct)
a=m.M
goto f8
f9:bO=0
*_i32(a,uint32(c)+uint32(_consts[105]))=bO
*_u8(a,uint32(T)+4)=uint8(bO)
Cv=int32(*_u8(a,uint32(c)+uint32(_consts[141])))
Cw= *_i32(a,uint32(c)+uint32(_consts[17]))
*_i32(a,uint32(x)+uint32(_consts[142]))=Cv&base.B2i32(2<Cw)
base.MemoryFill(m,av,bO,int32(23772))
*_i32(a,uint32(c)+uint32(_consts[143]))=bO
*_u8(a,uint32(c)+uint32(_consts[63]))=uint8(bO)
Cx= *_i32(a,uint32(c))
m9= *_i32(a,uint32(Cx)+236)
Cy= *_i32(a,uint32(m9))
Cz=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
na=Fn28597(m,m9,Cy,Cz)
a=m.M
CA= *_i32(a,uint32(c)+uint32(_consts[102]))
if CA!=0{goto gq
}
nb=1
gr: *_i32(a,uint32(x)+uint32(_consts[144]))=base.B2i32(nb==0)
if na== -1{goto gs
}
nf=na
gt: *_i32(a,uint32(c)+uint32(_consts[126]))=nf
CC= *_i32(a,uint32(c))
CD= *_i32(a,uint32(CC)+236)
CE=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
ng=Fn29254(m,CD,CE)
a=m.M
CF= *_i32(a,uint32(c))
CG= *_i32(a,uint32(CF)+236)
CH=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
CI=Fn29255(m,CG,CH)
a=m.M
if CI<=ng{goto gu
}
gg=ng
gv:ni= *_i32(a,uint32(c)+uint32(_consts[126]))
if ni<gg{goto gw
}
nj=gg
gx: *_i32(a,uint32(c)+uint32(_consts[126]))=nj
gy:CK=0
*_u8(a,uint32(x)+256)=uint8(CK)
*_i32(a,uint32(x)+uint32(_consts[145]))=2300
goto ga
gq:CB= *_i32(a,uint32(c)+uint32(_consts[126]))
nb=CB
goto gr
gs:nc=1
nd= *_i32(a,uint32(c)+uint32(_consts[103]))
if nd<=nc{goto gz
}
ne=nd
gA:nf=ne
goto gt
gz:ne=nc
goto gA
gu:CJ= *_i32(a,uint32(c))
nh= *_i32(a,uint32(CJ)+uint32(_consts[146]))
if nh<=0{goto gy
}
gg=nh
goto gv
gw:nj=ni
goto gx
gb:nl=32
CN= *_i32(a,uint32(c)+uint32(_consts[147]))
CO=base.I32_div_s(CN,int32(-2))
nm=CO+nk
if nl<=nm{goto gB
}
nn=nm
gC:gh=nn
goto gc
gB:nn=nl
goto gC
gd:a8=gh
goto ge
gf:np=1
goto gg
bs:Tk= *_i64(a,uint32(c)+uint32(_consts[129]))
Tl=base.I64_div_u_s(Tk,base.I64_extend_i32_s(bP))
*_i64(a,uint32(c)+uint32(_consts[129]))=Tl
Fn29433(m,c,nA,15)
a=m.M
Fn29434(m,c,T,0)
a=m.M
C6=m.ExcPending
if C6!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
C7= *_i32(a,uint32(x)+uint32(_consts[148]))
*_i32(a,uint32(c)+uint32(_consts[143]))=C7
C8=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
C9=int32(*_u8(a,uint32(m6+C8)))
*_u8(a,uint32(T)+4)=uint8(C9)
Da= *_i32(a,uint32(c))
Db=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
nB= *_i32(a,uint32(Da+Db<<2)+uint32(_consts[97]))
Dc=Fn27568(m,c)
a=m.M
if Dc!=0{goto gD
}
gE: *_i32(a,uint32(c)+uint32(_consts[100]))=nB
*_i64(a,uint32(c)+uint32(_consts[131]))= -1
*_i32(a,uint32(c)+uint32(_consts[109]))=0
*_i64(a,uint32(c)+uint32(_consts[130]))=0
goto h
gp:if a8<ah{goto gF
}
nz=ah
gG:nA=nz
goto bs
gi:gn=0
goto gk
gj:CR= *_i32(a,uint32(gi))
if CR<=ah{gm=gj
goto bt
}
CS= *_i32(a,uint32(gi)+4)
nr=CS+ah
ns= *_i32(a,uint32(a9))
if ns<=nr{goto gH
}
nt=0
gI:gl=nr-nt
goto bu
gH:nt=ns
goto gI
gl:gu=0
goto gn
gm:CZ= *_i32(a,uint32(gp))
if CZ<=bQ{gt=gq
goto bv
}
C0= *_i32(a,uint32(gp)+4)
nu=C0+bQ
nv= *_i32(a,uint32(ba))
if nv<=nu{goto gJ
}
nw=0
gK:gs=nu-nw
goto bw
gJ:nw=nv
goto gK
gF:nz=a8
goto gG
gD:Dd= *_i32(a,uint32(c)+uint32(_consts[20]))
De= *_i32(a,uint32(c)+uint32(_consts[21]))
Fn29505(m,c,nB,Dd,De)
a=m.M
goto gE
by:Do= *_i32(a,uint32(c)+uint32(_consts[102]))
if Do!=0{goto ac
}
Dp= *_i32(a,uint32(c)+uint32(_consts[149]))
if Dp==0{goto ac
}
nE=0
Dq= *_i32(a,uint32(c)+uint32(_consts[132]))
if Dq!=0{goto gL
}
gM:gA=0
gN:if gA==0{goto ac
}
Dx= *_i32(a,uint32(c)+uint32(_consts[41]))
Fn26098(m,Dx,gA,9064053,0)
a=m.M
Dy=m.ExcPending
if Dy!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
ac:gB= *_i32(a,uint32(c)+uint32(_consts[150]))
oa=1
ob= *_i32(a,uint32(c)+uint32(_consts[14]))
if uint32(oa)<uint32(ob){bR=oa
goto B
}
gC=0
if ob!=0{bR=gC
goto B
}
Dz=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
if Dz!=0{bR=gC
goto B
}
DA= *_i32(a,uint32(c))
DB= *_i32(a,uint32(DA)+uint32(_consts[15]))
if DB==0{bR=gC
goto B
}
DC=int32(*_u8(a,uint32(c)+uint32(_consts[16])))
bR=base.B2i32(DC!=1)
B:if gB!=0{goto gO
}
oc=bR
gP:if oc!=0{goto h
}
DD= *_i32(a,uint32(c))
od= *_i32(a,uint32(DD)+236)
DE= *_i32(a,uint32(od))
DF=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
c8=Fn28597(m,od,DE,DF)
a=m.M
if c8==0{goto gQ
}
if c8<=0{goto ad
}
DG= *_i32(a,uint32(c)+uint32(_consts[126]))
if DG<=c8{goto ad
}
*_i32(a,uint32(c)+uint32(_consts[126]))=c8
ad:gD=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
DH=int32(*_u8(a,uint32(av+gD)))
oe=x+6016
DI=int32(*_u8(a,uint32(oe+gD)))
*_u8(a,uint32(T)+4)=uint8(DI)
if m3&1!=0{goto bz
}
DJ= *_i32(a,uint32(x)+uint32(_consts[128]))
if DJ<=gD{goto bz
}
DK= *_i32(a,uint32(c))
DL=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
of= *_i32(a,uint32(DK+DL<<2)+uint32(_consts[97]))
DM=Fn27568(m,c)
a=m.M
if DM!=0{goto gR
}
gS: *_i32(a,uint32(c)+uint32(_consts[100]))=of
switch DH-3{case 0,3:goto gT
default:}
bz:DW= *_i32(a,uint32(c)+uint32(_consts[88]))
if DW==3{goto gU
}
gV:DY= *_i32(a,uint32(x)+uint32(_consts[128]))
DZ=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
if DY!=DZ{goto C
}
oj= *_i32(a,uint32(c))
D0= *_i32(a,uint32(oj)+uint32(_consts[15]))
if D0==0{goto C
}
D1= *_i32(a,uint32(oj)+uint32(_consts[151]))
if D1==0{goto C
}
gG=Fn29436(m,c,x+24416,17,0)
a=m.M
if gG== -1{goto C
}
ok= *_i32(a,uint32(c)+uint32(_consts[126]))
if ok<gG{goto gW
}
ol=gG
gX: *_i32(a,uint32(c)+uint32(_consts[126]))=ol
C:base.MemoryFill(m,A+248,int32(0),int32(240))
om=1
on= *_i32(a,uint32(c)+uint32(_consts[14]))
if uint32(om)<uint32(on){bS=om
goto D
}
gH=0
if on!=0{bS=gH
goto D
}
D2=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
if D2!=0{bS=gH
goto D
}
D3= *_i32(a,uint32(c))
D4= *_i32(a,uint32(D3)+uint32(_consts[15]))
if D4==0{bS=gH
goto D
}
D5=int32(*_u8(a,uint32(c)+uint32(_consts[16])))
bS=base.B2i32(D5!=1)
D:if bS!=0{goto gY
}
Eq= *_i32(a,uint32(c)+uint32(_consts[152]))
*_i32(a,uint32(c)+uint32(_consts[153]))=Eq
gJ=m4
bA:base.MemoryCopy(m,A+8,A+248,int32(240))
Er= *_i32(a,uint32(c)+uint32(_consts[126]))
if Er<=0{goto gZ
}
g0:FX= *_i32(a,uint32(c)+uint32(_consts[154]))
if FX<=0{goto g1
}
g2:pp=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
FZ= *_i32(a,uint32(x)+uint32(_consts[128]))
if pp==FZ{goto g3
}
dw=pp
g4:Hn=int32(*_u8(a,uint32(dw+av)))
switch Hn-3{case 0,3:goto g5
default:}
*_i32(a,uint32(c)+uint32(_consts[61]))=gJ
p8=dw
g6:Hv=int32(*_u8(a,uint32(p8+oe)))
*_u8(a,uint32(T)+4)=uint8(Hv)
Hw= *_i32(a,uint32(c))
Hx=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
p9= *_i32(a,uint32(Hw+Hx<<2)+uint32(_consts[97]))
Hy=Fn27568(m,c)
a=m.M
if Hy!=0{goto g7
}
g8: *_i32(a,uint32(c)+uint32(_consts[100]))=p9
goto h
gL:nF= *_i32(a,uint32(c)+uint32(_consts[155]))
nG=0
if nG<nF{goto g9
}
nH=nG
ha:gx=nH
gy=nE
gz=nE
hb:if gx!=0{goto hc
}
Dt= *_i32(a,uint32(c)+uint32(_consts[156]))
Du= *_i32(a,uint32(c)+uint32(_consts[149]))
Dv=m.T0[Du].(func(*base.Module,int32,int32)int32)(m,Dt,c+591044)
a=m.M
Dw=m.ExcPending
if Dw!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
if Dv==1{gA=1
goto gN
}
goto gM
g9:nH=nF
goto ha
hc:Dr= *_i32(a,uint32(c)+uint32(_consts[157]))
B=Dr+gy
Ds= *_i32(a,uint32(x)+uint32(_consts[158]))
C=Ds+gz
Um= *_f64(a,uint32(C))
*_f64(a,uint32(B))=Um
nI=8
Un= *_f64(a,uint32(C+nI))
*_f64(a,uint32(B+nI))=Un
nJ=16
Uo= *_f64(a,uint32(C+nJ))
*_f64(a,uint32(B+nJ))=Uo
nK=32
Up= *_f64(a,uint32(C+nK))
*_f64(a,uint32(B+nK))=Up
nL=40
Uq= *_f64(a,uint32(C+nL))
*_f64(a,uint32(B+nL))=Uq
nM=24
Ur= *_f64(a,uint32(C+nM))
*_f64(a,uint32(B+nM))=Ur
nN=56
Us= *_f64(a,uint32(C+nN))
*_f64(a,uint32(B+48))=Us
nO= -64
Ut= *_f64(a,uint32(C-nO))
*_f64(a,uint32(B+nN))=Ut
nP=72
Uu= *_f64(a,uint32(C+nP))
*_f64(a,uint32(B-nO))=Uu
nQ=80
Uv= *_f64(a,uint32(C+nQ))
*_f64(a,uint32(B+nP))=Uv
nR=88
Uw= *_f64(a,uint32(C+nR))
*_f64(a,uint32(B+nQ))=Uw
nS=96
Ux= *_f64(a,uint32(C+nS))
*_f64(a,uint32(B+nR))=Ux
nT=104
Uy= *_f64(a,uint32(C+nT))
*_f64(a,uint32(B+nS))=Uy
nU=112
Uz= *_f64(a,uint32(C+nU))
*_f64(a,uint32(B+nT))=Uz
nV=120
UA= *_f64(a,uint32(C+nV))
*_f64(a,uint32(B+nU))=UA
nW=128
UB= *_f64(a,uint32(C+nW))
*_f64(a,uint32(B+nV))=UB
nX=136
UC= *_f64(a,uint32(C+nX))
*_f64(a,uint32(B+nW))=UC
nY=144
UD= *_f64(a,uint32(C+nY))
*_f64(a,uint32(B+nX))=UD
nZ=152
UE= *_f64(a,uint32(C+nZ))
*_f64(a,uint32(B+nY))=UE
n0=160
UF= *_f64(a,uint32(C+n0))
*_f64(a,uint32(B+nZ))=UF
n1=168
n2=176
UG= *_f64(a,uint32(C+n2))
*_f64(a,uint32(B+n1))=UG
n3=184
UH= *_f64(a,uint32(C+n3))
*_f64(a,uint32(B+n2))=UH
UI= *_f64(a,uint32(C+n1))
*_f64(a,uint32(B+n0))=UI
n4=192
UJ= *_f64(a,uint32(C+n4))
*_f64(a,uint32(B+n3))=UJ
n5=200
Tm= *_i64(a,uint32(C+n5))
*_i64(a,uint32(B+n4))=Tm
n6=208
UK= *_f64(a,uint32(C+n6))
*_f64(a,uint32(B+n5))=UK
n7=216
UL= *_f64(a,uint32(C+n7))
*_f64(a,uint32(B+n6))=UL
n8=224
UM= *_f64(a,uint32(C+n8))
*_f64(a,uint32(B+n7))=UM
n9=232
UN= *_f64(a,uint32(C+n9))
*_f64(a,uint32(B+n8))=UN
gx=gx-1
gy=gy+n9
gz=gz+240
goto hb
gO:oc=0
goto gP
gQ: *_i32(a,uint32(c)+uint32(_consts[126]))=0
goto ad
gR:DN= *_i32(a,uint32(c)+uint32(_consts[20]))
DO= *_i32(a,uint32(c)+uint32(_consts[21]))
Fn29505(m,c,of,DN,DO)
a=m.M
goto gS
gT:DP=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
gE=int32(*_u8(a,uint32(x+DP)+506))
gF=0
og= *_i32(a,uint32(c)+uint32(_consts[150]))
oh=og+gE*240
oi= *_i32(a,uint32(x)+uint32(_consts[60]))
if gF<=gE{goto hd
}
DR= *_i32(a,uint32(oi))
if uint32(oh)<uint32(DR){bb=gF
goto bB
}
he:bb=og+gE*240
bB:if bb!=0{goto hf
}
hg:goto h
hd:DQ= *_i32(a,uint32(oi)+4)
if uint32(oh)<uint32(DQ){goto he
}
bb=gF
goto bB
hf:UO= *_f64(a,uint32(bb)+16)
UP=Fn37882(m,UO)
a=m.M
*_f64(a,uint32(c)+uint32(_consts[159]))=UP
DS= *_i32(a,uint32(c))
DT= *_i32(a,uint32(DS)+uint32(_consts[60]))
DU= *_i32(a,uint32(DT)+12)
UQ= *_f64(a,uint32(DU)+24)
if base.F64_lt(UQ,float64(0))==0{goto hh
}
hi:UT= *_f64(a,uint32(bb)+88)
DV=base.F64_ge(UT,float64(0.15))
*_u8(a,uint32(c)+uint32(_consts[160]))=uint8(DV)
goto hg
hh:UR= *_f64(a,uint32(bb)+24)
US=Fn37882(m,UR)
a=m.M
*_f64(a,uint32(c)+uint32(_consts[161]))=US
goto hi
gU:DX= *_i32(a,uint32(c)+uint32(_consts[152]))
*_i32(a,uint32(c)+uint32(_consts[153]))=DX
goto gV
gW:ol=ok
goto gX
gY:D6= *_i32(a,uint32(x)+uint32(_consts[128]))
D7=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
if D6<=D7{goto hj
}
hk:oo=A+248
ao= *_i32(a,uint32(c))
aP= *_i32(a,uint32(ao)+uint32(_consts[60]))
D9= *_i32(a,uint32(c)+uint32(_consts[88]))
if D9==3{bd=aP
goto l
}
Ea= *_i32(a,uint32(c)+uint32(_consts[102]))
if Ea!=0{bd=aP
goto l
}
Eb=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
if Eb!=0{bd=aP
goto l
}
op= *_i32(a,uint32(aP)+12)
if op==0{bd=aP
goto l
}
oq= *_i32(a,uint32(aP)+16)
if oq==0{bd=aP
goto l
}
Ec= *_i32(a,uint32(ao)+uint32(_consts[15]))
if Ec==0{gI=ao
goto bC
}
base.MemoryCopy(m,oq,op,int32(240))
or= *_i32(a,uint32(c))
Ed= *_i32(a,uint32(or)+uint32(_consts[15]))
if Ed==0{gI=or
goto bC
}
Ee= *_i32(a,uint32(c)+uint32(_consts[92]))
os=Ee
hl:Ei= *_i32(a,uint32(ao)+uint32(_consts[60]))
c9= *_i32(a,uint32(Ei)+16)
UV= *_f64(a,uint32(c9)+32)
lB= *_f64(a,uint32(c9)+184)
UW= *_f64(a,uint32(c9)+88)
yR= *_f64(a,uint32(c9)+96)
Ej= *_i32(a,uint32(c)+uint32(_consts[162]))
bc=Fn29448(m,c,base.F64_div(UV,lB),base.F64_add(base.F64_div(UW,lB),base.F64_div(base.F64_add(yR,yR),base.F64_mul(lB,base.F64_convert_i32_s(Ej)))),os)
a=m.M
*_i32(a,uint32(c)+uint32(_consts[163]))=bc
*_i32(a,uint32(c)+uint32(_consts[153]))=bc
*_i32(a,uint32(ao)+uint32(_consts[164]))=bc
Ek= *_i32(a,uint32(c)+uint32(_consts[165]))
El= *_i32(a,uint32(Ek)+72)
UX=Fn29485(m,bc,El)
a=m.M
*_i32(a,uint32(ao)+uint32(_consts[117]))=bc
*_f64(a,uint32(ao)+uint32(_consts[166]))=UX
Em= *_i32(a,uint32(c)+uint32(_consts[112]))
ot=base.I32_div_s(bc+Em,int32(2))
*_i32(a,uint32(ao)+uint32(_consts[167]))=ot
*_i32(a,uint32(ao)+uint32(_consts[168]))=ot
En= *_i32(a,uint32(ao)+uint32(_consts[60]))
bd=En
l:ou= *_i32(a,uint32(c)+uint32(_consts[150]))
Eo= *_i32(a,uint32(bd)+4)
if uint32(ou)<uint32(Eo){goto hm
}
hn:Fn29435(m,c,oo)
a=m.M
gJ=gB
goto bA
hj:D8= *_i32(a,uint32(c)+uint32(_consts[126]))
if D8!=0{gJ=m4
goto bA
}
goto hk
bC:xu=2147483647
Tn= *_i64(a,uint32(gI)+uint32(_consts[169]))
Ef= *_i32(a,uint32(gI)+uint32(_consts[60]))
Eg= *_i32(a,uint32(Ef)+12)
UU= *_f64(a,uint32(Eg)+184)
Eh= *_i32(a,uint32(c)+uint32(_consts[102]))
xv=base.I64_div_s(Tn,base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_sub(UU,base.F64_convert_i32_u(Eh)))))
if xu<=xv{goto ho
}
xw=xv
hp:os=base.I32_wrap_i64(xw)
goto hl
ho:xw=xu
goto hp
hm:ov=240
base.MemoryCopy(m,oo,ou,ov)
Ep= *_i32(a,uint32(c)+uint32(_consts[150]))
*_i32(a,uint32(c)+uint32(_consts[150]))=Ep+ov
goto hn
gZ:bT=0
*_u8(a,uint32(T)+4)=uint8(bT)
*_i32(a,uint32(c)+uint32(_consts[105]))=bT
j= *_i32(a,uint32(c))
Es=int32(*_u8(a,uint32(c)+uint32(_consts[141])))
Et= *_i32(a,uint32(c)+uint32(_consts[17]))
*_i32(a,uint32(j)+uint32(_consts[142]))=Es&base.B2i32(2<Et)
UY= *_f64(a,uint32(A)+280)
base.MemoryFill(m,j+256,bT,int32(23772))
*_i32(a,uint32(c)+uint32(_consts[143]))=bT
*_u8(a,uint32(c)+uint32(_consts[63]))=uint8(bT)
Eu= *_i32(a,uint32(c)+uint32(_consts[14]))
if Eu!=0{goto hq
}
Ev= *_i32(a,uint32(c))
Ew= *_i32(a,uint32(Ev)+uint32(_consts[15]))
if Ew==0{goto hr
}
Ex=int32(*_u8(a,uint32(c)+uint32(_consts[16])))
gK=base.B2i32(Ex==1)
bD:if gK!=0{goto hs
}
aQ= *_i32(a,uint32(c)+uint32(_consts[150]))
*_i64(a,uint32(A)+504)=4607182418800017408
lf=0
*_i64(a,uint32(j)+uint32(_consts[170]))=lf
*_i64(a,uint32(j)+uint32(_consts[171]))=lf
EN= *_i32(a,uint32(j)+uint32(_consts[172]))
*_i32(a,uint32(j)+uint32(_consts[144]))=EN
*_i64(a,uint32(A)+496)=lf
yS= *_f64(a,uint32(A)+264)
oH=c+442808
EO= *_i32(a,uint32(j)+uint32(_consts[60]))
EP= *_i32(a,uint32(EO)+12)
EQ= *_i32(a,uint32(c)+uint32(_consts[173]))
UZ= *_f64(a,uint32(j)+uint32(_consts[174]))
U0= *_f64(a,uint32(j)+uint32(_consts[175]))
U1=Fn29439(m,oH,EP,A+248,EQ,UZ,U0)
a=m.M
ER= *_i32(a,uint32(c)+uint32(_consts[132]))
if ER==0{goto ae
}
ES=int32(*_u8(a,uint32(c)+uint32(_consts[133])))
if ES&2==0{goto ae
}
ET= *_i32(a,uint32(c)+uint32(_consts[176]))
if ET==0{goto ae
}
oI=8
EU= *_i32(a,uint32(c)+uint32(_consts[132]))
if EU==0{da=oI
goto bE
}
EV=int32(*_u8(a,uint32(c)+uint32(_consts[133])))
if EV&2==0{da=oI
goto bE
}
EW= *_i32(a,uint32(c)+uint32(_consts[156]))
EX= *_i32(a,uint32(c)+uint32(_consts[176]))
EY=m.T0[EX].(func(*base.Module,int32,int32)int32)(m,EW,A+488)
a=m.M
EZ=m.ExcPending
if EZ!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
da=base.B2i32(EY!=0)
bE:if da==0{goto ht
}
E1= *_i32(a,uint32(c)+uint32(_consts[41]))
Fn26098(m,E1,da,9064287,0)
a=m.M
E2=m.ExcPending
if E2!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
af:E4= *_i32(a,uint32(c))
E5= *_i32(a,uint32(E4)+uint32(_consts[15]))
if E5!=0{goto hu
}
hv:Fe=int32(*_u8(a,uint32(c)+uint32(_consts[177])))
if Fe!=1{goto bF
}
oO= *_i32(a,uint32(c)+uint32(_consts[126]))
Ff= *_i32(a,uint32(c)+uint32(_consts[103]))
if oO<=Ff{goto bF
}
*_i32(a,uint32(c)+uint32(_consts[150]))=aQ
gP=base.I32_div_s(oO,int32(2))
*_i32(a,uint32(c)+uint32(_consts[126]))=gP
oP=0
if oP<gP{goto hw
}
oQ=oP
hx:gQ=oQ
gR=aQ
hy:oR=1
if gQ==0{db=oR
goto E
}
Fg= *_i32(a,uint32(j)+uint32(_consts[60]))
Fh= *_i32(a,uint32(Fg)+4)
if uint32(Fh)<=uint32(gR){db=oR
goto E
}
oS=gR+240
*_i32(a,uint32(c)+uint32(_consts[150]))=oS
gQ=gQ-1
gR=oS
goto hy
bG:base.MemoryCopy(m,A+248,A+8,int32(240))
*_i64(a,uint32(po)+uint32(_consts[70]))= -1
goto g0
hq:gK=0
goto bD
hr:gK=1
goto bD
hs:Ey= *_i32(a,uint32(c))
ow= *_i32(a,uint32(Ey)+236)
Ez= *_i32(a,uint32(ow))
EA=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
ox=Fn28597(m,ow,Ez,EA)
a=m.M
EB= *_i32(a,uint32(c)+uint32(_consts[102]))
if EB!=0{goto hz
}
oy=1
hA: *_i32(a,uint32(j)+uint32(_consts[144]))=base.B2i32(oy==0)
if ox== -1{goto hB
}
oC=ox
hC: *_i32(a,uint32(c)+uint32(_consts[126]))=oC
ED= *_i32(a,uint32(c))
EE= *_i32(a,uint32(ED)+236)
EF=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
oD=Fn29254(m,EE,EF)
a=m.M
EG= *_i32(a,uint32(c))
EH= *_i32(a,uint32(EG)+236)
EI=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
EJ=Fn29255(m,EH,EI)
a=m.M
if EJ<=oD{goto hD
}
gL=oD
hE:oF= *_i32(a,uint32(c)+uint32(_consts[126]))
if oF<gL{goto hF
}
oG=gL
hG: *_i32(a,uint32(c)+uint32(_consts[126]))=oG
hH:EL=0
*_u8(a,uint32(j)+256)=uint8(EL)
*_i32(a,uint32(j)+uint32(_consts[145]))=2300
EM= *_i32(a,uint32(c))
po=EM
goto bG
hz:EC= *_i32(a,uint32(c)+uint32(_consts[126]))
oy=EC
goto hA
hB:oz=1
oA= *_i32(a,uint32(c)+uint32(_consts[103]))
if oA<=oz{goto hI
}
oB=oA
hJ:oC=oB
goto hC
hI:oB=oz
goto hJ
hD:EK= *_i32(a,uint32(c))
oE= *_i32(a,uint32(EK)+uint32(_consts[146]))
if oE<=0{goto hH
}
gL=oE
goto hE
hF:oG=oF
goto hG
ae:E3= *_i32(a,uint32(c)+uint32(_consts[103]))
gM=Fn29436(m,c,j+24416,E3,1)
a=m.M
gN= *_i32(a,uint32(c)+uint32(_consts[103]))
if gM!= -1{goto hK
}
*_i32(a,uint32(c)+uint32(_consts[126]))=gN
goto af
ht:E0= *_i32(a,uint32(A)+492)
*_i32(a,uint32(c)+uint32(_consts[126]))=E0
goto af
hK:if gN<gM{goto hL
}
oJ=gM
hM: *_i32(a,uint32(c)+uint32(_consts[126]))=oJ
goto af
hL:oJ=gN
goto hM
hu:E6= *_i32(a,uint32(c))
E7= *_i32(a,uint32(E6)+236)
E8=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
oK=Fn29254(m,E7,E8)
a=m.M
E9= *_i32(a,uint32(c))
Fa= *_i32(a,uint32(E9)+236)
Fb=int32(*_u8(a,uint32(c)+uint32(_consts[13])))
Fc=Fn29255(m,Fa,Fb)
a=m.M
if Fc<=oK{goto hN
}
gO=oK
hO:oM= *_i32(a,uint32(c)+uint32(_consts[126]))
if oM<gO{goto hP
}
oN=gO
hQ: *_i32(a,uint32(c)+uint32(_consts[126]))=oN
hR:goto hv
hN:Fd= *_i32(a,uint32(c))
oL= *_i32(a,uint32(Fd)+uint32(_consts[146]))
if oL<=0{goto hR
}
gO=oL
goto hO
hP:oN=oM
goto hQ
E: *_i32(a,uint32(j)+uint32(_consts[172]))=db
be=0
bJ=float64(0)
hS:aw= *_i32(a,uint32(c)+uint32(_consts[126]))
if be<aw{goto hT
}
To= *_i64(a,uint32(j)+uint32(_consts[169]))
if 0<To{goto hU
}
hV:Fw= *_i32(a,uint32(c))
Fx= *_i32(a,uint32(Fw)+uint32(_consts[15]))
if Fx==0{goto hW
}
Fy= *_i32(a,uint32(c)+uint32(_consts[88]))
if Fy!=3{goto bH
}
*_i64(a,uint32(j)+uint32(_consts[170]))=0
xG=fp
hX:Va= *_f64(a,uint32(c)+uint32(_consts[178]))
de=base.I32_trunc_sat_f64_s(base.F64_mul(Va,float64(5)))
if aw<=de{df=de
fr=9223372036854775807
goto bI
}
df=de
fr=base.I64_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_convert_i64_u(xG),base.F64_convert_i32_s(de)),base.F64_convert_i32_s(aw)))
bI: *_i32(a,uint32(c)+uint32(_consts[150]))=aQ
oZ=0
Vb=Fn29440(m,c,yS,A+504,A+496,oZ)
a=m.M
*_i32(a,uint32(c)+uint32(_consts[150]))=aQ
fC= *_f64(a,uint32(A)+504)
*_i32(a,uint32(j)+uint32(_consts[179]))=base.I32_trunc_sat_f64_s(base.F64_mul(fC,float64(100)))
FB= *_i32(a,uint32(j)+uint32(_consts[60]))
FC= *_i32(a,uint32(FB)+4)
bg= *_i32(a,uint32(c)+uint32(_consts[126]))
y7=float64(0)
bU=aQ
fD=y7
gX=oZ
lF=y7
hY:if uint32(FC)<=uint32(bU){goto bJ
}
if bg<=gX{goto bJ
}
Vc= *_f64(a,uint32(bU+32))
Vd= *_f64(a,uint32(bU+16))
bU=bU+240
fD=base.F64_add(fD,Vc)
gX=gX+1
lF=base.F64_add(lF,Vd)
goto hY
bF:Fi= *_i32(a,uint32(c)+uint32(_consts[150]))
Fj= *_i32(a,uint32(j)+uint32(_consts[60]))
Fk= *_i32(a,uint32(Fj)+4)
if Fi==Fk{goto hZ
}
h0:Fm= *_i32(a,uint32(c)+uint32(_consts[126]))
Fn= *_i32(a,uint32(c)+uint32(_consts[103]))
db=base.B2i32(Fn<=Fm)
goto E
hw:oQ=gP
goto hx
hZ:oT=1
Fl= *_i32(a,uint32(c)+uint32(_consts[14]))
if uint32(oT)<uint32(Fl){db=oT
goto E
}
goto h0
hT:gS=0
Fo= *_i32(a,uint32(j)+uint32(_consts[180]))
if be<gS-Fo{bf=gS
goto bK
}
Fp= *_i32(a,uint32(j)+uint32(_consts[181]))
if Fp<=be{bf=gS
goto bK
}
Fq= *_i32(a,uint32(j)+uint32(_consts[158]))
Fr= *_i32(a,uint32(j)+uint32(_consts[182]))
Fs= *_i32(a,uint32(j)+uint32(_consts[183]))
Ft=base.I32_rem_s(Fr+be,Fs)
bf=Fq+Ft*240
bK:if bf!=0{goto h1
}
y2=bJ
h2:be=be+1
bJ=y2
goto hS
h1:Fu= *_i32(a,uint32(c)+uint32(_consts[173]))
yT= *_f64(a,uint32(j)+uint32(_consts[174]))
yU= *_f64(a,uint32(j)+uint32(_consts[175]))
if j+36208==0{goto h3
}
U2= *_f64(a,uint32(j)+uint32(_consts[184]))
U3= *_f64(a,uint32(j)+uint32(_consts[185]))
yV= *_f64(a,uint32(j)+uint32(_consts[186]))
lC=base.F64_div(base.F64_mul(U2,base.F64_div(U3,yV)),yV)
yW=Fn29426(m,oH,bf)
a=m.M
if base.F64_eq(yW,math.Float64frombits(uint64(0xfff0000000000000)))!=0{goto h4
}
yX=base.F64_abs(base.F64_sqrt(yW))
h5:U4= *_f64(a,uint32(bf)+32)
U5= *_f64(a,uint32(bf)+8)
if base.F64_lt(lC,float64(0))!=0{goto h6
}
yY=float64(1e-06)
h7:U6=Fn37887(m,base.F64_div(base.F64_mul(U4,U5),base.F64_add(lC,yY)),base.F64_div(base.F64_convert_i32_s(Fu),float64(100)))
a=m.M
lD=base.F64_mul(yX,base.F64_mul(lC,U6))
if base.F64_lt(yU,lD)!=0{goto h8
}
yZ=lD
h9:if base.F64_gt(yT,lD)!=0{goto ia
}
y0=yZ
ib:y1=y0
ic:Fv= *_i32(a,uint32(j)+uint32(_consts[187]))
*_i32(a,uint32(j)+uint32(_consts[187]))=Fv+1
y2=base.F64_add(bJ,y1)
goto h2
h3:y1=float64(0)
goto ic
h4:yX=math.Float64frombits(uint64(0x7ff0000000000000))
goto h5
h6:yY=float64(-1e-06)
goto h7
h8:yZ=yU
goto h9
ia:y0=yT
goto ib
bL:df=2147483647
fr=9223372036854775807
goto bI
bH:xx=int64(*_i32(a,uint32(c)+uint32(_consts[92])))
Tp=int64(*_i32(a,uint32(c)+uint32(_consts[188])))
xy=xx*Tp
if-99<=xy{goto id
}
xC=fp
ie:gT= *_i32(a,uint32(c)+uint32(_consts[189]))
if gT==0{goto ig
}
gU=0
if gU<aw{goto ih
}
gV=gU
ii:dc=aQ
dd=gU
lE=float64(0)
y3=UY
ij:if dd!=gV{goto ik
}
oU=gV
y5=lE
il:oV=oU+1
if oV<aw{goto im
}
oW=aw
in:y6=base.F64_div(y5,base.F64_convert_i32_s(oW))
io:gW= *_i32(a,uint32(c))
oY= *_i32(a,uint32(gW)+uint32(_consts[15]))
if oY!=0{goto ip
}
U9= *_f64(a,uint32(gW)+uint32(_consts[190]))
Tq= *_i64(a,uint32(gW)+uint32(_consts[169]))
lh=base.I64_extend_i32_s(aw)
fq=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_div(bJ,U9),base.F64_convert_i64_s(Tq)))
bM:xE=xC*lh
if fq<xE{goto iq
}
li=xE
ir:xF=0
if xF<li{goto is
}
lj=xF
it: *_i64(a,uint32(j)+uint32(_consts[170]))=lj
if oY!=0{xG=lj
goto hX
}
goto bL
hU:U7= *_f64(a,uint32(j)+uint32(_consts[190]))
if base.F64_gt(U7,float64(0))!=0{goto bH
}
goto hV
hW: *_i64(a,uint32(j)+uint32(_consts[170]))=0
goto bL
id:xz=base.I64_div_s(xy,int64(100))
xA=int64(*_i32(a,uint32(c)+uint32(_consts[191])))
if xz<xA{goto iu
}
xB=xA
iv:xC=xB
goto ie
iu:xB=xz
goto iv
ig:y6=float64(0)
goto io
ih:gV=aw
goto ii
iw:oX=dc+240
*_i32(a,uint32(c)+uint32(_consts[150]))=oX
U8= *_f64(a,uint32(dc+32))
dc=oX
dd=dd+1
lE=y4
y3=U8
goto ij
ik:y4=base.F64_add(y3,lE)
Fz= *_i32(a,uint32(j)+uint32(_consts[60]))
FA= *_i32(a,uint32(Fz)+4)
if uint32(dc)<uint32(FA){goto iw
}
oU=dd
y5=y4
goto il
im:oW=oV
goto in
ip:lg=base.I64_extend_i32_s(aw)
xD=xx*lg
if gT==0{lh=lg
fq=xD
goto bM
}
lh=lg
fq=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_div(y6,base.F64_div(base.F64_convert_i32_u(gT),float64(10))),base.F64_convert_i64_s(xD)))
goto bM
iq:li=fq
goto ir
is:lj=li
goto it
ix:o0=base.I32_trunc_sat_f64_s(Vb)
*_i32(a,uint32(j)+uint32(_consts[145]))=o0
*_i32(a,uint32(j)+uint32(_consts[192]))=base.I32_trunc_sat_f64_s(base.F64_div(lF,base.F64_add(fD,y8)))
dg= *_i32(a,uint32(c))
FD= *_i32(a,uint32(dg)+uint32(_consts[15]))
if FD==0{aR=bg
aS=o0
fE=fC
goto ag
}
FE= *_i32(a,uint32(c)+uint32(_consts[88]))
if FE==3{goto iy
}
Ve=Fn29440(m,c,yS,A+504,A+496,1)
a=m.M
*_i32(a,uint32(c)+uint32(_consts[150]))=aQ
FH= *_i32(a,uint32(j)+uint32(_consts[145]))
FI= *_i32(a,uint32(c)+uint32(_consts[126]))
Vf= *_f64(a,uint32(A)+504)
aR=FI
aS=FH+base.I32_trunc_sat_f64_s(Ve)
fE=Vf
ag:if base.F64_gt(fE,float64(0.99))==0{goto bN
}
if aR<9{goto bN
}
o2=5400
if aS<=o2{goto iz
}
o3=aS
iA:aE=o3
iB: *_i32(a,uint32(j)+uint32(_consts[145]))=aE
if aR<df{goto iC
}
o6=df
iD:o7=o6-1
fs= *_i64(a,uint32(j)+uint32(_consts[170]))
if fs<fr{goto iE
}
cN=fr
iF:gZ=0
if aE==gZ{g0=gZ
goto bO
}
if cN<=0{g0=gZ
goto bO
}
if o7<=0{goto iG
}
o8=o7*100+aE
if 1024<=aE{goto iH
}
pa=o8
pb=aE
iI:Tr=base.I64_div_s(cN*base.I64_extend_i32_s(pb),base.I64_extend_i32_s(pa))
pc=base.I32_wrap_i64(Tr)
pd=0
if pd<pc{goto iJ
}
pe=pd
iK:g0=pe
bO:pf=g0
iL:pg=1
FL= *_i32(a,uint32(c)+uint32(_consts[193]))
FM= *_i32(a,uint32(c)+uint32(_consts[194]))
ph=int32(int64(pg<<(uint(FL+8)%32))|int64(pg<<(uint(FM)%32)))
dh= *_i32(a,uint32(c)+uint32(_consts[165]))
FN= *_i32(a,uint32(c))
aT=pf
di=24036
g1=dh+116
iM:FO= *_i32(a,uint32(dh)+112)
if di-24036<=FO{goto iN
}
FU=0
*_u8(a,uint32(j)+256)=uint8(FU)
*_i32(a,uint32(j)+uint32(_consts[97]))=aT
Ts= *_i64(a,uint32(j)+uint32(_consts[170]))
*_i64(a,uint32(j)+uint32(_consts[170]))=Ts-base.I64_extend_i32_s(aT)
pn= *_i32(a,uint32(c))
FV= *_i32(a,uint32(pn)+uint32(_consts[15]))
if FV!=0{goto iO
}
zh=base.F64_sub(bJ,U1)
iP: *_f64(a,uint32(j)+uint32(_consts[171]))=zh
Vi= *_f64(a,uint32(j)+uint32(_consts[190]))
*_f64(a,uint32(j)+uint32(_consts[190]))=base.F64_sub(Vi,bJ)
po=pn
goto bG
iQ:if base.F64_lt(fD,float64(0))!=0{goto iR
}
y8=float64(1e-06)
iS:goto ix
bJ:goto iQ
iR:y8=float64(-1e-06)
goto iS
iy:o1= *_i32(a,uint32(dg)+uint32(_consts[187]))
if bg<=o1{goto iT
}
y9=base.F64_sqrt(base.F64_convert_i32_s(bg))
za=float64(10)
if base.F64_lt(y9,za)!=0{goto iU
}
lG=za
iV:zb=float64(4)
if base.F64_gt(lG,zb)!=0{goto iW
}
zc=zb
iX:FG= *_i32(a,uint32(dg)+uint32(_consts[145]))
zd=base.F64_sqrt(base.F64_convert_i32_s(o1))
ze=float64(10)
if base.F64_lt(zd,ze)!=0{goto iY
}
lH=ze
iZ:zf=float64(4)
if base.F64_gt(lH,zf)!=0{goto i0
}
zg=zf
i1:aR=bg
aS=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(zc,float64(14)),float64(75)),base.F64_convert_i32_s(FG)),base.F64_add(base.F64_mul(zg,float64(14)),float64(75)))))
fE=fC
goto ag
iT:FF= *_i32(a,uint32(dg)+uint32(_consts[145]))
aR=bg
aS=FF
fE=fC
goto ag
iU:lG=y9
goto iV
iW:zc=lG
goto iX
iY:lH=zd
goto iZ
i0:zg=lH
goto i1
bN:o4=aR*3
if o4<aS{goto i2
}
gY=o4
i3:if gY<=600{goto i4
}
o5=gY
i5:aE=o5
goto iB
iz:o3=o2
goto iA
i2:gY=aS
goto i3
i4:o5=600
goto i5
iC:o6=aR
goto iD
iE:cN=fs
goto iF
iG:xH=2147483647
if uint64(xH)<=uint64(cN){goto i6
}
xI=cN
i7:pf=base.I32_wrap_i64(xI)
goto iL
i6:xI=xH
goto i7
iH:o9=int32(uint32(aE)>>10)
FJ=base.I32_div_u_s(o8,o9)
FK=base.I32_div_u_s(aE,o9)
pa=FJ
pb=FK
goto iI
iJ:pe=pc
goto iK
iN:pi= *_i32(a,uint32(g1))
if pi&ph!=ph{goto i8
}
pj=0
i9:if pj!=0{dj=aT
goto ah
}
FP= *_i32(a,uint32(c))
pk=int32(*_u8(a,uint32(FP+di)))
if 27<uint32(pk){dj=aT
goto ah
}
FQ=int32(*_u8(a,uint32(dh)+321))
FR=int32(*_i8(a,uint32(dh)+69))
Vg=Fn29240(m,pk,FQ,FR)
a=m.M
Vh= *_f64(a,uint32(c)+uint32(_consts[178]))
g2=base.I32_trunc_sat_f64_s(base.F64_div(Vg,Vh))<<3
if aT<=g2{dj=aT
goto ah
}
FS= *_i32(a,uint32(c)+uint32(_consts[126]))
pl=FS-1
pm=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(pl),float64(100)),base.F64_convert_i32_s(g2)),base.F64_convert_i64_s(fs-base.I64_extend_i32_s(g2))))
*_i32(a,uint32(FN)+uint32(_consts[145]))=pm
FT=Fn29428(m,pl,pm,fs)
a=m.M
dj=FT
ah:aT=dj
di=di+1
g1=g1+4
goto iM
i8:pj=pi
goto i9
iO:FW= *_i32(a,uint32(c)+uint32(_consts[126]))
zh=base.F64_convert_i32_s(FW-1)
goto iP
g1:FY= *_i32(a,uint32(c)+uint32(_consts[195]))
*_i32(a,uint32(c)+uint32(_consts[154]))=FY
goto g2
g3:g3= *_i32(a,uint32(c))
lk=0
*_i64(a,uint32(g3)+uint32(_consts[138]))=lk
*_i64(a,uint32(g3)+uint32(_consts[139]))=lk
*_i64(a,uint32(g3)+uint32(_consts[140]))=lk
g4= *_i32(a,uint32(c)+uint32(_consts[17]))
if 32<=g4{goto ja
}
dk=16
jb:F2= *_i32(a,uint32(c)+uint32(_consts[195]))
if 0<F2{goto jc
}
pv=dk
jd:if g4==0{goto je
}
g5=pv
jf:bV= *_i32(a,uint32(c)+uint32(_consts[126]))
if g5<bV{goto jg
}
dl=bV
jh:dm= *_i32(a,uint32(c)+uint32(_consts[105]))
if 2<=uint32(dm){goto ji
}
jj:px=150
if px<=bV{goto jk
}
bW=bV
jl:py= *_i32(a,uint32(x)+uint32(_consts[60]))
g6= *_i32(a,uint32(py)+4)
pz= *_i32(a,uint32(c)+uint32(_consts[150]))
g7=base.I32_div_s(g6-pz,int32(240))
F6= *_i32(a,uint32(c))
F7= *_i32(a,uint32(F6)+uint32(_consts[15]))
if F7!=0{goto jm
}
pF=g7+base.B2i32(dm==0)
if bW<pF{goto jn
}
g9=pF
jo: *_i32(a,uint32(x)+uint32(_consts[196]))=g9
if dm!=0{goto jp
}
pG= -240
jq:Gf=Fn29445(m,pz+pG,g9,x+36632,x+36628)
a=m.M
pH=Gf
jr:if pH!= -1{goto ai
}
Gg= *_i32(a,uint32(c)+uint32(_consts[41]))
Fn26098(m,Gg,2,8565273,0)
a=m.M
Gh=m.ExcPending
if Gh!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
ai:bi=x+36632
pI= *_i32(a,uint32(x)+uint32(_consts[197]))
ha= *_i32(a,uint32(c)+uint32(_consts[105]))
Gi= *_i32(a,uint32(x)+uint32(_consts[198]))
pJ=ha-Gi
hb=0
if hb<pI{goto js
}
pK=hb
jt:dn=bi
do=hb
ju:if pK==do{goto jv
}
Gj= *_i32(a,uint32(dn))
if Gj<=pJ{goto jw
}
jx:dn=dn+56
do=do+1
goto ju
ja:pq=32
F0= *_i32(a,uint32(c)+uint32(_consts[147]))
F1=base.I32_div_s(F0,int32(-2))
pr=F1+g4
if pq<=pr{goto jy
}
ps=pr
jz:dk=ps
goto jb
jy:ps=pq
goto jz
jc:F3= *_i32(a,uint32(c)+uint32(_consts[154]))
pt=F3+1
if pt<dk{goto jA
}
pu=dk
jB:pv=pu
goto jd
jA:pu=pt
goto jB
je:F4= *_i32(a,uint32(c)+uint32(_consts[199]))
g5=F4
goto jf
jg:dl=g5
goto jh
ji:F5= *_i32(a,uint32(x)+uint32(_consts[196]))
pw=F5-dm
if bV<=pw{goto ai
}
if dl<pw{goto ai
}
goto jj
jk:bW=px
goto jl
jm:if bW<g7{goto jC
}
g8=g7
jD: *_i32(a,uint32(x)+uint32(_consts[196]))=g8
pA= *_i32(a,uint32(py))
pB=g6-240
bh=pA
jE:if base.B2i32(uint32(pB)<=uint32(bh))==0{goto jF
}
if uint32(pA)<=uint32(pB){goto jG
}
jH:pC= *_i32(a,uint32(x)+uint32(_consts[60]))
F8= *_i32(a,uint32(pC))
F9= *_i32(a,uint32(pC)+4)
Ga= *_i32(a,uint32(c)+uint32(_consts[41]))
Fn29443(m,F8,F9,Ga)
a=m.M
Gb=m.ExcPending
if Gb!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
pD= *_i32(a,uint32(x)+uint32(_consts[60]))
pE= *_i32(a,uint32(pD))
Gc= *_i32(a,uint32(pD)+4)
aF=pE+240
jI:if base.B2i32(uint32(Gc)<=uint32(aF))==0{goto jJ
}
*_i64(a,uint32(pE)+216)=4607182418800017408
Gd= *_i32(a,uint32(c)+uint32(_consts[150]))
Ge=Fn29445(m,Gd,g8,x+36632,x+36628)
a=m.M
pH=Ge
goto jr
jC:g8=bW
goto jD
jF:zi= *_f64(a,uint32(bh+312))
Vj= *_f64(a,uint32(bh+296))
*_i64(a,uint32(bh+200))=base.I64_extend_i32_u(base.F64_ge(zi,float64(0.5))&base.F64_gt(zi,Vj))
bh=bh+240
goto jE
jG: *_i64(a,uint32(g6-40))=0
goto jH
jJ:zj= *_f64(a,uint32(aF-224))
zk= *_f64(a,uint32(aF+16))
Vk= *_f64(a,uint32(aF+32))
zl=base.F64_mul(zj,base.F64_sub(zk,Vk))
if base.F64_gt(zl,float64(0.001))!=0{goto jK
}
zm=float64(0.03162277660168379)
jL:zn= *_f64(a,uint32(aF+208))
zo=base.F64_sub(zj,zn)
zp=float64(0.001)
if base.F64_gt(zo,zp)!=0{goto jM
}
lI=zp
jN:zq=base.F64_sub(zk,zn)
zr=float64(0.001)
if base.F64_gt(zq,zr)!=0{goto jO
}
zs=zr
jP:lJ=base.F64_mul(base.F64_div(zm,lI),base.F64_sqrt(base.F64_div(lI,zs)))
if base.F64_gt(lJ,float64(1))!=0{goto jQ
}
zt=lJ
jR:if base.F64_lt(lJ,float64(0))!=0{goto jS
}
zu=zt
jT: *_f64(a,uint32(aF+216))=zu
aF=aF+240
goto jI
jK:zm=base.F64_sqrt(zl)
goto jL
jM:lI=zo
goto jN
jO:zs=zq
goto jP
jQ:zt=float64(1)
goto jR
jS:zu=float64(0)
goto jT
jn:g9=bW
goto jo
jp:pG=0
goto jq
aj:Fn29433(m,c,dl,15)
a=m.M
if dl<17{goto c
}
Gn=int32(*_u8(a,uint32(c)+uint32(_consts[200])))
if Gn!=1{goto c
}
Go= *_i32(a,uint32(c)+uint32(_consts[17]))
if Go<32{goto c
}
Gp= *_i32(a,uint32(c)+uint32(_consts[201]))
if Gp==3{goto c
}
dp= *_i32(a,uint32(x)+uint32(_consts[197]))
pL=x+36564
Gq= *_i32(a,uint32(x)+uint32(_consts[202]))
bX= *_i32(a,uint32(pL+Gq<<2))
Gr= *_i32(a,uint32(c)+uint32(_consts[105]))
Gs= *_i32(a,uint32(x)+uint32(_consts[198]))
hd=bX+Gr-Gs
pM=hd-1
he=0
if he<dp{goto jU
}
pN=he
jV:dq=bi
dr=he
jW:if pN==dr{goto jX
}
Gt= *_i32(a,uint32(dq))
if Gt<=pM{goto jY
}
jZ:dq=dq+56
dr=dr+1
goto jW
ak:Gm= *_i32(a,uint32(c))
*_i32(a,uint32(Gm)+uint32(_consts[203]))=0
goto aj
j0:if 0<=hc{goto j1
}
if ha!=0{goto aj
}
goto ak
js:pK=pI
goto jt
bP:goto j0
jv:hc= -1
goto bP
jw:Gk= *_i32(a,uint32(dn+4))
if pJ<=Gk{hc=do
goto bP
}
goto jx
j1:if ha==0{goto ak
}
Gl= *_i32(a,uint32(bi+hc*56)+48)
if Gl==2{goto ak
}
goto aj
c:Fn29434(m,c,T,0)
a=m.M
GV=m.ExcPending
if GV!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
GW=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
GX=int32(*_u8(a,uint32(av+GW)))
if GX==3{goto bQ
}
GY= *_i32(a,uint32(c)+uint32(_consts[105]))
if GY<=0{goto bQ
}
pX=A+248
ap= *_i32(a,uint32(c))
aU= *_i32(a,uint32(ap)+uint32(_consts[60]))
GZ= *_i32(a,uint32(c)+uint32(_consts[88]))
if GZ==3{bk=aU
goto m
}
G1= *_i32(a,uint32(c)+uint32(_consts[102]))
if G1!=0{bk=aU
goto m
}
G2=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
if G2!=0{bk=aU
goto m
}
pY= *_i32(a,uint32(aU)+12)
if pY==0{bk=aU
goto m
}
pZ= *_i32(a,uint32(aU)+16)
if pZ==0{bk=aU
goto m
}
G3= *_i32(a,uint32(ap)+uint32(_consts[15]))
if G3==0{hi=ap
goto bR
}
base.MemoryCopy(m,pZ,pY,int32(240))
p0= *_i32(a,uint32(c))
G5= *_i32(a,uint32(p0)+uint32(_consts[15]))
if G5==0{hi=p0
goto bR
}
G6= *_i32(a,uint32(c)+uint32(_consts[92]))
p1=G6
j2:Ha= *_i32(a,uint32(ap)+uint32(_consts[60]))
dv= *_i32(a,uint32(Ha)+16)
Vm= *_f64(a,uint32(dv)+32)
lK= *_f64(a,uint32(dv)+184)
Vn= *_f64(a,uint32(dv)+88)
zv= *_f64(a,uint32(dv)+96)
Hb= *_i32(a,uint32(c)+uint32(_consts[162]))
bj=Fn29448(m,c,base.F64_div(Vm,lK),base.F64_add(base.F64_div(Vn,lK),base.F64_div(base.F64_add(zv,zv),base.F64_mul(lK,base.F64_convert_i32_s(Hb)))),p1)
a=m.M
*_i32(a,uint32(c)+uint32(_consts[163]))=bj
*_i32(a,uint32(c)+uint32(_consts[153]))=bj
*_i32(a,uint32(ap)+uint32(_consts[164]))=bj
Hc= *_i32(a,uint32(c)+uint32(_consts[165]))
Hd= *_i32(a,uint32(Hc)+72)
Vo=Fn29485(m,bj,Hd)
a=m.M
*_i32(a,uint32(ap)+uint32(_consts[117]))=bj
*_f64(a,uint32(ap)+uint32(_consts[166]))=Vo
He= *_i32(a,uint32(c)+uint32(_consts[112]))
p2=base.I32_div_s(bj+He,int32(2))
*_i32(a,uint32(ap)+uint32(_consts[167]))=p2
*_i32(a,uint32(ap)+uint32(_consts[168]))=p2
Hf= *_i32(a,uint32(ap)+uint32(_consts[60]))
bk=Hf
m:p3= *_i32(a,uint32(c)+uint32(_consts[150]))
Hg= *_i32(a,uint32(bk)+4)
if uint32(p3)<uint32(Hg){goto j3
}
j4:Fn29435(m,c,pX)
a=m.M
bQ:Fn29434(m,c,T,1)
a=m.M
Hi=m.ExcPending
if Hi!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
Hj= *_i32(a,uint32(c))
Fn29695(m,Hj+49304,c,av)
a=m.M
Hk=m.ExcPending
if Hk!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
Hl= *_i32(a,uint32(x)+uint32(_consts[148]))
*_i32(a,uint32(c)+uint32(_consts[143]))=Hl
Hm=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
dw=Hm
goto g4
j5:hg=0
if hg<dp{goto j6
}
pO=hg
j7:ds=bi
dt=hg
j8:if pO==dt{goto j9
}
Gv= *_i32(a,uint32(ds))
if Gv<=hd{goto ka
}
kb:ds=ds+56
dt=dt+1
goto j8
jU:pN=dp
goto jV
bS:goto j5
jX:hf= -1
goto bS
jY:Gu= *_i32(a,uint32(dq+4))
if pM<=Gu{hf=dr
goto bS
}
goto jZ
kc:pP=1
Gx= *_i32(a,uint32(c)+uint32(_consts[126]))
if Gx<=bX{du=pP
goto al
}
if hf!= -1{goto kd
}
ke:if hh== -1{goto kf
}
Gz= *_i32(a,uint32(bi+hh*56)+48)
du=base.B2i32(Gz==2)
al:if bX<17{goto c
}
GA= *_i32(a,uint32(c)+uint32(_consts[204]))
if 16<GA{goto c
}
Fn29434(m,c,T,0)
a=m.M
GB=m.ExcPending
if GB!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
GC= *_i32(a,uint32(c))
Fn29695(m,GC+49304,c,av)
a=m.M
GD=m.ExcPending
if GD!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
base.MemoryCopy(m,A+248,A+8,int32(240))
GE= *_i32(a,uint32(c)+uint32(_consts[132]))
if GE==0{goto bT
}
GF= *_i32(a,uint32(c)+uint32(_consts[205]))
if GF!=0{goto c
}
GG=int32(*_u8(a,uint32(c)+uint32(_consts[133])))
if GG&1==0{goto bT
}
GH= *_i32(a,uint32(c)+uint32(_consts[206]))
if GH!=0{goto c
}
bT:pQ= *_i32(a,uint32(c))
pR= *_i32(a,uint32(c)+uint32(_consts[201]))
Fn29709(m,c,T)
a=m.M
GI=m.ExcPending
if GI!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
if pR==2{goto kg
}
GN= *_i32(a,uint32(c)+uint32(_consts[105]))
if 0<GN{goto kh
}
pS=1
ki:if pR!=1{goto bU
}
pT=Fn29711(m,c,2,T)
a=m.M
GQ=m.ExcPending
if GQ!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
if pT==2{goto bU
}
pV=base.B2i32(pT==0)
kj:if pV==0{goto c
}
kk:Fn29433(m,c,16,1)
a=m.M
if du==0{goto c
}
GT= *_i32(a,uint32(x)+uint32(_consts[202]))
pW=pL+GT<<2
GU= *_i32(a,uint32(pW))
if 3<bX-GU{goto c
}
*_i32(a,uint32(pW))=bX
goto c
j6:pO=dp
goto j7
bV:goto kc
j9:hh= -1
goto bV
ka:Gw= *_i32(a,uint32(ds+4))
if hd<=Gw{hh=dt
goto bV
}
goto kb
kd:Gy= *_i32(a,uint32(bi+hf*56)+48)
if Gy==2{du=pP
goto al
}
goto ke
kf:du=0
goto al
kg:GJ= *_i32(a,uint32(pQ)+uint32(_consts[207]))
GK= *_i32(a,uint32(pQ)+uint32(_consts[208]))
if base.F64_ge(base.F64_convert_i32_s(GJ),base.F64_mul(base.F64_convert_i32_s(GK*50),float64(1.4)))!=0{goto c
}
GL=Fn29711(m,c,3,T)
a=m.M
GM=m.ExcPending
if GM!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
if GL==0{goto kk
}
goto c
kh:GO= *_i32(a,uint32(c))
GP= *_i32(a,uint32(GO)+uint32(_consts[209]))
pS=int32(uint32(GP)>>31)
goto ki
bU:GR=Fn29711(m,c,1,T)
a=m.M
GS=m.ExcPending
if GS!=0{k=c
l=i
n=t
o=u
h=v
p=w
q=e
r=f
s=g
goto a
}
pU=base.B2i32(GR==0)
if pS|pU!=0{pV=pU
goto kj
}
*_i32(a,uint32(c)+uint32(_consts[29]))=1
goto c
bR:xJ=2147483647
Tt= *_i64(a,uint32(hi)+uint32(_consts[169]))
G7= *_i32(a,uint32(hi)+uint32(_consts[60]))
G8= *_i32(a,uint32(G7)+12)
Vl= *_f64(a,uint32(G8)+184)
G9= *_i32(a,uint32(c)+uint32(_consts[102]))
xK=base.I64_div_s(Tt,base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_sub(Vl,base.F64_convert_i32_u(G9)))))
if xJ<=xK{goto kl
}
xL=xK
km:p1=base.I32_wrap_i64(xL)
goto j2
kl:xL=xJ
goto km
j3:p4=240
base.MemoryCopy(m,pX,p3,p4)
Hh= *_i32(a,uint32(c)+uint32(_consts[150]))
*_i32(a,uint32(c)+uint32(_consts[150]))=Hh+p4
goto j4
g5: *_i32(a,uint32(c)+uint32(_consts[150]))=gB
hj=int32(*_u8(a,uint32(dw+x)+506))
hk=0
p5= *_i32(a,uint32(c)+uint32(_consts[150]))
p6=p5+hj*240
p7= *_i32(a,uint32(x)+uint32(_consts[60]))
if hk<=hj{goto kn
}
Hp= *_i32(a,uint32(p7))
if uint32(p6)<uint32(Hp){bl=hk
goto bW
}
ko:bl=p5+hj*240
bW:if bl!=0{goto kp
}
kq:Hu=int32(*_u8(a,uint32(c)+uint32(_consts[63])))
p8=Hu
goto g6
kn:Ho= *_i32(a,uint32(p7)+4)
if uint32(p6)<uint32(Ho){goto ko
}
bl=hk
goto bW
kp:Vp= *_f64(a,uint32(bl)+16)
Vq=Fn37882(m,Vp)
a=m.M
*_f64(a,uint32(c)+uint32(_consts[159]))=Vq
Hq= *_i32(a,uint32(c))
Hr= *_i32(a,uint32(Hq)+uint32(_consts[60]))
Hs= *_i32(a,uint32(Hr)+12)
Vr= *_f64(a,uint32(Hs)+24)
if base.F64_lt(Vr,float64(0))==0{goto kr
}
ks:Vu= *_f64(a,uint32(bl)+88)
Ht=base.F64_ge(Vu,float64(0.15))
*_u8(a,uint32(c)+uint32(_consts[160]))=uint8(Ht)
goto kq
kr:Vs= *_f64(a,uint32(bl)+24)
Vt=Fn37882(m,Vs)
a=m.M
*_f64(a,uint32(c)+uint32(_consts[161]))=Vt
goto ks
g7:Hz= *_i32(a,uint32(c)+uint32(_consts[20]))
HA= *_i32(a,uint32(c)+uint32(_consts[21]))
Fn29505(m,c,p9,Hz,HA)
a=m.M
goto g8
fT:qe=1
HC=int32(*_u8(a,uint32(qc+ag)+uint32(_consts[121])))
if HC==0{hl=qe
goto bq
}
HD= *_i32(a,uint32(c))
HE= *_i32(a,uint32(HD)+252)
if HE!=0{hl=qe
goto bq
}
goto fU
fV:dy=0
goto fZ
fX:qj=qi
goto fY
f0:HM=int32(*_u8(a,uint32(dy)+175))
ql=int32(uint32(HM&16)>>4)
goto f1
f2:qm=1
HO= *_i32(a,uint32(dy)+172)
if ql|int32(uint32(HO&536870912)>>29)!=qm{dz=qm
goto Y
}
goto f3
f5:HV=int32(*_u8(a,uint32(hp)))
if HV!=1{b0=bY
goto k
}
HW=1
*_u8(a,uint32(c)+uint32(_consts[6]))=uint8(HW)
qo=0
*_i32(a,uint32(O)+132)=qo
b0=qo
goto k
fL:HY= *_i32(a,uint32(c))
*_i32(a,uint32(HY)+252)=0
goto fM
fN:qv=0
goto fR
fP:qt=qs
goto fQ
A:hD=d8
hE=hC
b3=b2
goto bl
bk:hF=b2
goto bm
fA:b2=bm
goto fD
bj:qy= -1
goto fC
fF:qI=d9
goto fG
fH:qJ=int32(*_u8(a,uint32(D)+uint32(_consts[13])))
qK= *_i32(a,uint32(D))
Im= *_i32(a,uint32(D)+uint32(_consts[102]))
if Im==0{goto kt
}
bp= *_i32(a,uint32(qK)+236)
b4=af-1
if bp==0{goto ku
}
hI=bp+qJ&255<<4+8
hJ=0
if hJ<=b4{goto kv
}
Ip=int32(*_u8(a,uint32(bp)+48))
if uint32(Ip)<uint32(0-b4){hM=hJ
goto bX
}
Iq= *_i32(a,uint32(hI)+4)
hK=Iq+b4
if 0<=hK{hL=hK
goto bY
}
Ir= *_i32(a,uint32(bp))
hL=Ir+hK
bY:Is= *_i32(a,uint32(bp)+40)
hM=Is+hL*176
bX:qO=hM
kw:It=int32(*_u8(a,uint32(D)+uint32(_consts[13])))
Iu= *_i32(a,uint32(D))
qP=qO
qQ=It
qR=Iu
kx:bq= *_i32(a,uint32(qR)+236)
if bq==0{goto ky
}
hN=bq+qQ&255<<4+8
hO=0
if hO<=af{goto kz
}
Ix=int32(*_u8(a,uint32(bq)+48))
if uint32(Ix)<uint32(0-af){hR=hO
goto bZ
}
Iy= *_i32(a,uint32(hN)+4)
hP=Iy+af
if 0<=hP{hQ=hP
goto b0
}
Iz= *_i32(a,uint32(bq))
hQ=Iz+hP
b0:IA= *_i32(a,uint32(bq)+40)
hR=IA+hQ*176
bZ:qV=hR
kA:hY=D
hZ=dY
h0=qV
qZ=hq
q0=hr
q1=qP
q2=hH
h1=b1
q3=hs
q4=ht
q5=hu
h2=d0
q6=hv
h3=d1
h4=d2
q7=hw
q8=hx
q9=hy
ra=hz
h5=d3
h6=d4
h7=d5
h8=d6
goto bh
kt:qP=0
qQ=qJ
qR=qK
goto kx
ku:qO=0
goto kw
kv:In= *_i32(a,uint32(hI))
if In<=b4{hM=hJ
goto bX
}
Io= *_i32(a,uint32(hI)+4)
qL=Io+b4
qM= *_i32(a,uint32(bp))
if qM<=qL{goto kB
}
qN=0
kC:hL=qL-qN
goto bY
kB:qN=qM
goto kC
ky:qV=0
goto kA
kz:Iv= *_i32(a,uint32(hN))
if Iv<=af{hR=hO
goto bZ
}
Iw= *_i32(a,uint32(hN)+4)
qS=Iw+af
qT= *_i32(a,uint32(bq))
if qT<=qS{goto kD
}
qU=0
kE:hQ=qS-qU
goto b0
kD:qU=qT
goto kE
fI:hX=0
goto fK
fJ:ID= *_i32(a,uint32(hS))
if ID<=af{hW=hT
goto bo
}
IE= *_i32(a,uint32(hS)+4)
qW=IE+af
qX= *_i32(a,uint32(br))
if qX<=qW{goto kF
}
qY=0
kG:hV=qW-qY
goto bp
kF:qY=qX
goto kG
aV: *_i32(a,uint32(d)+188)=ec
rj=aj
goto ei
ed:IT= *_i32(a,uint32(b)+uint32(_consts[73]))
if IT==0{goto aV
}
goto ee
ef:rh= *_i32(a,uint32(b)+uint32(_consts[75]))
if rh==0{goto w
}
IY= *_i32(a,uint32(b)+uint32(_consts[44]))
IZ= *_i32(a,uint32(IY)+556)
if IZ!=0{ee=ed
goto U
}
I0= *_i32(a,uint32(ih)+uint32(_consts[210]))
I1= *_i32(a,uint32(ih+I0<<2)+uint32(_consts[211]))
if uint32(I1)<uint32(rh-1){ee=ed
goto U
}
goto w
eg:ri=ed
goto eh
ej: *_i64(a,uint32(b)+uint32(_consts[212]))=ll
*_i64(a,uint32(b)+uint32(_consts[77]))=ll
goto ek
el:if ac&65536!=0{goto kH
}
ii=127
kI:if ac&131072!=0{goto kJ
}
ij=ii
kK:if ac&262144!=0{goto kL
}
ik=ij
kM:if ac&524288!=0{goto kN
}
rk=ik
kO:if ac&1048576!=0{goto kP
}
rl=int32(uint32(ac)>>17)&48
kQ:ro=rk^rl
goto eo
kH:ii=126
goto kI
kJ:ij=ii&125
goto kK
kL:ik=ij&123
goto kM
kN:rk=ik&119
goto kO
kP:rl=112
goto kQ
en:I5= *_i32(a,uint32(il))
if I5!=0{goto kR
}
rn=int32(1)<<(uint(ef)%32)
kS:ef=ef+1
eg=rn^eg
il=il+4
goto em
kR:rn=0
goto kS
ep:I6=1
*_u8(a,uint32(b)+uint32(_consts[80]))=uint8(I6)
if ac&8388608!=0{goto kT
}
im=127
kU:if ac&16777216!=0{goto kV
}
in=im
kW:if ac&33554432!=0{goto kX
}
bs=in
kY:I7=int32(uint32(bs)>>6)
*_u8(a,uint32(b)+uint32(_consts[122]))=uint8(I7)
eh=1
I8=bs&eh
*_u8(a,uint32(b)+uint32(_consts[213]))=uint8(I8)
I9=int32(uint32(bs)>>3)&eh
*_u8(a,uint32(b)+uint32(_consts[124]))=uint8(I9)
Ja=int32(uint32(bs)>>5)&eh
*_u8(a,uint32(b)+uint32(_consts[214]))=uint8(Ja)
Jb=int32(uint32(bs)>>4)&eh
*_u8(a,uint32(b)+uint32(_consts[123]))=uint8(Jb)
goto V
kT:im=126
goto kU
kV:in=im&119
goto kW
kX:bs=in&15
goto kY
eq:rp=1
*_u8(a,uint32(b)+uint32(_consts[80]))=uint8(rp)
bt=ay+80292
Jd= *_i32(a,uint32(ay)+uint32(_consts[215]))
ce=2
Je= *_i32(a,uint32(bt+Jd<<(uint(ce)%32)))
Jf= *_i32(a,uint32(ay)+uint32(_consts[216]))
Jg= *_i32(a,uint32(bt+Jf<<(uint(ce)%32)))
Jh= *_i32(a,uint32(ay)+uint32(_consts[217]))
Ji= *_i32(a,uint32(bt+Jh<<(uint(ce)%32)))
Jj= *_i32(a,uint32(ay)+uint32(_consts[218]))
Jk= *_i32(a,uint32(bt+Jj<<(uint(ce)%32)))
Jl= *_i32(a,uint32(ay)+uint32(_consts[210]))
Jm= *_i32(a,uint32(bt+Jl<<(uint(ce)%32)))
*_i32(a,uint32(ay)+uint32(_consts[219]))=rp
bu=0
*_u8(a,uint32(b)+uint32(_consts[213]))=uint8(base.B2i32(Jm!=bu))
*_u8(a,uint32(b)+uint32(_consts[124]))=uint8(base.B2i32(Jk!=bu))
*_u8(a,uint32(b)+uint32(_consts[123]))=uint8(base.B2i32(Ji!=bu))
*_u8(a,uint32(b)+uint32(_consts[214]))=uint8(base.B2i32(Jg!=bu))
*_u8(a,uint32(b)+uint32(_consts[122]))=uint8(base.B2i32(Je!=bu))
io=bu
kZ:rq=io+4
if rq==36{goto V
}
Jn= *_i32(a,uint32(io+bt))
if Jn!=1{io=rq
goto kZ
}
*_i32(a,uint32(ay)+uint32(_consts[219]))=0
goto V
er:Jw=256
*_u16(a,uint32(b)+uint32(_consts[220]))=uint16(Jw)
goto es
et:cO= *_i64(a,uint32(aj)+160)
ft= *_i64(a,uint32(aj)+152)
iq=0
Jz=Fn27568(m,b)
a=m.M
if Jz==iq{ei=iq
goto am
}
JA= *_i32(a,uint32(b)+uint32(_consts[17]))
if JA!=0{ei=iq
goto am
}
rr=1
JB=int32(*_u8(a,uint32(b)+uint32(_consts[16])))
if JB==rr{ei=rr
goto am
}
JC= *_i32(a,uint32(b)+uint32(_consts[62]))
ei=base.B2i32(1<JC)
am:if ei==0{goto k0
}
k1:xN=cO-ft
if xN<=0{goto F
}
zw=base.F64_div(float64(1e+07),base.F64_convert_i64_u(xN))
*_f64(a,uint32(b)+uint32(_consts[221]))=zw
fF=zw
b1:if base.F64_lt(fF,float64(0.1))!=0{goto k2
}
zE=fF
k3: *_f64(a,uint32(b)+uint32(_consts[178]))=zE
JJ= *_i32(a,uint32(b)+uint32(_consts[20]))
JK= *_i32(a,uint32(b)+uint32(_consts[21]))
JL=Fn26207(m,JJ,JK)
a=m.M
ir= *_i32(a,uint32(b)+uint32(_consts[222]))
*_i32(a,uint32(b)+uint32(_consts[199]))=ir
zF=float64(2.147483647e+09)
Ty= *_i64(a,uint32(b)+uint32(_consts[223]))
lL= *_f64(a,uint32(b)+uint32(_consts[178]))
zG=Fn37889(m,base.F64_div(base.F64_convert_i64_s(Ty),lL))
a=m.M
if base.F64_ge(zG,zF)!=0{goto k4
}
zH=zG
k5:rt=base.I32_trunc_sat_f64_s(zH)
*_i32(a,uint32(b)+uint32(_consts[92]))=rt
xW=2147483647
xX=base.I64_extend_i32_s(rt)
Tz=int64(*_i32(a,uint32(b)+uint32(_consts[224])))
xY=base.I64_div_s(xX*Tz,int64(100))
if xW<=xY{goto k6
}
xZ=xY
k7:ru=base.I32_wrap_i64(xZ)
if ru<=200{goto k8
}
rv=ru
k9: *_i32(a,uint32(b)+uint32(_consts[225]))=rv
rw=JL*250
x0=2147483647
TA=int64(*_i32(a,uint32(b)+uint32(_consts[188])))
x1=base.I64_div_s(xX*TA,int64(100))
if x0<=x1{goto la
}
x2=x1
lb:rx=base.I32_wrap_i64(x2)
if rx<rw{goto lc
}
is=rx
ld:if is<=2025000{goto le
}
ry=is
lf: *_i32(a,uint32(b)+uint32(_consts[191]))=ry
rz= *_i32(a,uint32(b)+uint32(_consts[226]))
if rz==0{goto lg
}
cf=rz
lh:if ir==0{goto li
}
ej=ir
lj:JP= *_i32(a,uint32(b))
JQ= *_i32(a,uint32(JP)+uint32(_consts[15]))
if JQ!=0{goto lk
}
cg=250
ll: *_i32(a,uint32(b)+uint32(_consts[227]))=cg
if cg<ej{goto lm
}
ix=ej
ln:if cf<ix{goto lo
}
rC=ix
lp: *_i32(a,uint32(b)+uint32(_consts[204]))=rC
an: *_i64(a,uint32(b)+uint32(_consts[212]))=cO
*_i64(a,uint32(b)+uint32(_consts[228]))=ft
goto eu
F:xO= *_i64(a,uint32(b)+uint32(_consts[77]))
if xO!=ft{goto lq
}
xU=cO-ft
if xU==0{goto an
}
xV=xU
lr:zD=base.F64_div(float64(1e+07),base.F64_convert_i64_s(xV))
*_f64(a,uint32(b)+uint32(_consts[221]))=zD
fF=zD
goto b1
k0:rs= *_i32(a,uint32(b))
JD= *_i32(a,uint32(rs)+uint32(_consts[4]))
if JD==0{goto F
}
JE= *_i32(a,uint32(rs)+uint32(_consts[79]))
if JE==0{goto F
}
JF= *_i32(a,uint32(b)+uint32(_consts[62]))
if JF<2{goto F
}
goto k1
lq:lm= *_i64(a,uint32(b)+uint32(_consts[212]))
cP=cO-lm
xP= *_i64(a,uint32(b)+uint32(_consts[228]))
if xP!=lm{goto ls
}
if cP==0{goto an
}
lt:zx=float64(1e+07)
zy= *_f64(a,uint32(b)+uint32(_consts[178]))
zz=base.F64_div(zx,zy)
xR=10000000
xS=cO-xO
if xR<=xS{goto lu
}
xT=xS
lv:zA=base.F64_convert_i64_s(xT)
zB=base.F64_div(zx,base.F64_div(base.F64_mul(zz,base.F64_add(base.F64_sub(zA,zz),base.F64_convert_i64_s(cP))),zA))
*_f64(a,uint32(b)+uint32(_consts[221]))=zB
JG= *_i32(a,uint32(b))
JH=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
JI= *_i32(a,uint32(JG+JH<<2)+uint32(_consts[64]))
if 0<JI{goto lw
}
zC=zB
lx:fF=zC
goto b1
ls:if cP==0{goto an
}
xQ=lm-xP
Tx=base.I64_div_s((cP-xQ)*10,xQ)
if base.I32_wrap_i64(Tx)==0{goto lt
}
xV=cP
goto lr
lu:xT=xR
goto lv
lw:zC=zy
goto lx
k2:zE=float64(30)
goto k3
k4:zH=zF
goto k5
k6:xZ=xW
goto k7
k8:rv=200
goto k9
la:x2=x0
goto lb
lc:is=rw
goto ld
le:ry=2025000
goto lf
lg:JM= *_i32(a,uint32(b)+uint32(_consts[31]))
JN= *_i32(a,uint32(b)+uint32(_consts[32]))
JO=Fn29488(m,JM,JN,lL)
a=m.M
cf=JO
goto lh
li:it=32
rA=base.I32_trunc_sat_f64_s(base.F64_mul(lL,float64(0.75)))
if it<=rA{goto ly
}
iu=rA
lz:rB=iu&1+iu
if cf<rB{goto lA
}
iv=cf
lB:if iv<=32{goto lC
}
iw=iv
lD: *_i32(a,uint32(b)+uint32(_consts[199]))=iw
ej=iw
goto lj
ly:iu=it
goto lz
lA:iv=rB
goto lB
lC:iw=it
goto lD
lk:cg=ej+1
goto ll
lm: *_i32(a,uint32(b)+uint32(_consts[199]))=cg
ix=cg
goto ln
lo:rC=cf
goto lp
G:S=b
U=F
V=1
W=d
X=z
Q=G
R=H
Y=E
Z=I
aa=J
ab=K
goto b
ev:aX= *_i32(a,uint32(b)+uint32(_consts[229]))
if aX!=0{goto lE
}
JZ= *_i32(a,uint32(b)+uint32(_consts[165]))
J0=int32(*_u8(a,uint32(JZ)+109))
rL=J0
lF:J1= *_i32(a,uint32(b)+uint32(_consts[11]))
*_u8(a,uint32(J1)+564)=uint8(rL)
ln= *_i64(a,uint32(ib))
TF=base.I64_div_s(ln,int64(2))
TG= *_i64(a,uint32(eb))
TH=int64(*_i32(a,uint32(ib)+8))
x4=base.I64_div_s(TF-base.I64_extend_i32_u(base.B2i32(1<ln))+TG*TH,ln)
if 4294967295<uint64(x4){goto G
}
*_u32(a,uint32(b)+uint32(_consts[230]))=uint32(x4)
goto ew
lE:TB= *_i64(a,uint32(eb))
bE= *_i64(a,uint32(ia))
rD=0
aY=b+258092
aM=TB
rE=1
lG:JS= *_i32(a,uint32(aX))
if aY!=0{goto lH
}
rF=0
lI:rG=0
ch=JS
cj=rG
N=ch
ci=cj
b2:if N==0{ek=rG
goto ao
}
rH= *_i32(a,uint32(N)+664)
TC= *_i64(a,uint32(N)+648)
if aM<TC{ch=rH
cj=N
N=ch
ci=cj
goto b2
}
TD= *_i64(a,uint32(N)+656)
if TD<=aM{ch=rH
cj=N
N=ch
ci=cj
goto b2
}
if aY==0{goto b3
}
base.MemoryCopy(m,aY,N,int32(648))
if aM==0{goto b3
}
*_u16(a,uint32(aY)+644)=uint16(rF)
b3:if rE!=0{ek=1
goto ao
}
cQ= *_i64(a,uint32(N)+656)
x3= *_i64(a,uint32(N)+648)
JU=base.B2i32(x3<aM)
if x3<aM{goto b4
}
if bE<cQ{goto b4
}
JV= *_i32(a,uint32(aX)+4)
if N==JV{goto lJ
}
lK:rI= *_i32(a,uint32(N)+664)
if ci!=0{goto lL
}
*_i32(a,uint32(aX))=rI
lM:if N!=0{goto lN
}
n:rJ=1
rK=0
if cQ<bE{rD=rJ
aY=rK
aM=cQ
rE=rK
goto lG
}
ek=rJ
ao:rL=ek|rD&1
goto lF
lH:JT=int32(*_u16(a,uint32(aY)+644))
base.MemoryFill(m,aY,int32(0),int32(648))
rF=JT
goto lI
b4:if JU==0{goto lO
}
if bE<cQ{goto b5
}
*_i64(a,uint32(N)+656)=aM
goto n
lJ: *_i32(a,uint32(aX)+4)=ci
goto lK
lL: *_i32(a,uint32(ci)+664)=rI
goto lM
lN:JW= *_i32(a,uint32(N-4))
Fn38023(m,JW)
a=m.M
goto n
b5:aZ=Fn26111(m,8,672)
a=m.M
if aZ==0{ek=0
goto ao
}
*_i64(a,uint32(aZ)+648)=bE
JX= *_i32(a,uint32(N)+664)
*_i32(a,uint32(aZ)+664)=JX
TE= *_i64(a,uint32(N)+656)
*_i64(a,uint32(aZ)+656)=TE
base.MemoryCopy(m,aZ,N,int32(648))
*_i64(a,uint32(N)+656)=aM
*_i32(a,uint32(N)+664)=aZ
JY= *_i32(a,uint32(aX)+4)
if JY!=N{goto n
}
*_i32(a,uint32(aX)+4)=aZ
goto n
lO:if cQ<=bE{goto b5
}
*_i64(a,uint32(N)+648)=bE
goto n
ex:a0=d+112
rM=d+184
J2= *_i32(a,uint32(z))
J3=m.G0
iy=J3-16
m.G0=iy
az= *_i32(a,uint32(b))
J4= *_i32(a,uint32(b)+uint32(_consts[46]))
J5= *_i32(a,uint32(b)+uint32(_consts[45]))
J6= *_i32(a,uint32(b)+uint32(_consts[43]))
rN= *_i32(a,uint32(b)+uint32(_consts[231]))
if 0<rN{goto lP
}
lQ:J7= *_i32(a,uint32(az)+uint32(_consts[4]))
if J7!=0{goto lR
}
iA=az
lS:Kf= *_i32(a,uint32(iA)+uint32(_consts[79]))
if Kf==0{goto H
}
Kg= *_i32(a,uint32(b)+uint32(_consts[45]))
if Kg!=1{goto H
}
Kh= *_i32(a,uint32(b)+uint32(_consts[62]))
if Kh!=1{goto H
}
rS=1
Ki=int32(*_u8(a,uint32(iA)+uint32(_consts[232])))
if Ki!=rS{goto H
}
iB= *_i32(a,uint32(b))
Kj= *_i32(a,uint32(iB)+uint32(_consts[4]))
if Kj!=0{goto lT
}
rT=243760
lU:Kk= *_i32(a,uint32(b+rT))
el=0
ck=2147483647
lV:if base.B2i32(el==28)==0{goto lW
}
if 2147483652<uint32(ck-2147483647){rY=rS
goto lX
}
H:rY=0
lX:em=az+256
iC=J4*J5+J6
rZ= *_i32(a,uint32(b))
*_u8(a,uint32(rZ)+uint32(_consts[111]))=uint8(rY)
if J2&1!=0{goto I
}
Ko= *_i32(a,uint32(b)+uint32(_consts[102]))
if Ko==0{goto I
}
Kp= *_i32(a,uint32(rZ)+uint32(_consts[4]))
if Kp==0{goto lY
}
Ks= *_i32(a,uint32(b)+uint32(_consts[46]))
if Ks!=0{goto o
}
Kt=int32(*_u8(a,uint32(b)+uint32(_consts[177])))
if Kt!=1{goto o
}
r0= *_i32(a,uint32(b)+uint32(_consts[103]))
if r0==0{goto I
}
Ku= *_i32(a,uint32(b)+uint32(_consts[75]))
Kv=base.I32_rem_u_s(Ku,r0)
if Kv!=0{goto o
}
I:r1=0
*_u8(a,uint32(a0))=uint8(r1)
Kw= *_i32(a,uint32(b)+uint32(_consts[102]))
if Kw!=0{goto lZ
}
r2=r1
l0:Ky= *_i32(a,uint32(b)+uint32(_consts[103]))
*_i32(a,uint32(b)+uint32(_consts[126]))=Ky
Kz=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
iD=0
*_u8(a,uint32(em+Kz))=uint8(iD)
KA=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
*_u8(a,uint32(az+KA)+uint32(_consts[137]))=uint8(iD)
KB=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
*_u8(a,uint32(az+KB)+uint32(_consts[121]))=uint8(iD)
*_i32(a,uint32(az)+uint32(_consts[144]))=r2
*_i32(a,uint32(az)+uint32(_consts[145]))=2300
iE= *_i32(a,uint32(b))
KC= *_i32(a,uint32(iE)+uint32(_consts[4]))
if KC!=0{goto l1
}
sb=iE
l2:iL=0
*_i32(a,uint32(sb)+uint32(_consts[219]))=iL
*_i32(a,uint32(b)+uint32(_consts[74]))=iL
*_i32(a,uint32(b)+uint32(_consts[233]))=iL
ap:KX= *_i32(a,uint32(b)+uint32(_consts[234]))
if KX==0{goto b6
}
KY= *_i32(a,uint32(b)+uint32(_consts[235]))
if KY!=100{goto b6
}
*_i64(a,uint32(b)+uint32(_consts[131]))=0
sf=0
*_i32(a,uint32(b)+uint32(_consts[236]))=sf
*_i32(a,uint32(b)+uint32(_consts[109]))=sf
TK= *_i64(a,uint32(b)+uint32(_consts[130]))
*_i64(a,uint32(b)+uint32(_consts[130]))=int64(uint64(TK*3)>>2)
J:K7= *_i32(a,uint32(b)+uint32(_consts[237]))
if K7==0{goto p
}
K8=int32(*_u8(a,uint32(a0)))
if K8!=0{goto l3
}
l4:La= *_i32(a,uint32(b)+uint32(_consts[46]))
if La!=0{goto p
}
iO= *_i32(a,uint32(b)+uint32(_consts[165]))
Lb=int32(*_u8(a,uint32(iO)+76))
if Lb!=0{goto p
}
Lc= *_i32(a,uint32(b)+uint32(_consts[238]))
if Lc==0{goto p
}
sh= *_i32(a,uint32(rM))
Ld= *_i32(a,uint32(sh)+40)
si= *_i32(a,uint32(sh)+32)
iP=0
*_i32(a,uint32(b)+uint32(_consts[239]))=iP
Le= *_i32(a,uint32(iO)+32)
Lf=int32(*_u8(a,uint32(iO)+28))
iQ=Le>>(uint(base.B2i32(Lf==15))%32)
sj=iQ-1
Lg= *_i32(a,uint32(b)+uint32(_consts[26]))
sk=base.I32_div_s(sj+Lg,iQ)
if iP<sk{goto l5
}
iR=iP
l6:Lh= *_i32(a,uint32(b)+uint32(_consts[25]))
iS=base.I32_div_s(sj+Lh,iQ)
sl=0
if sl<iS{goto l7
}
iT=sl
l8:sm=0
sn=Ld
iU=sm
iV=sm
fu=0
l9:if iR!=iV{goto ma
}
iW=iR*iT
if 0<iW{goto mb
}
x8=fu
mc: *_i64(a,uint32(b)+uint32(_consts[240]))=int64(uint64(x8)>>12)
p:Lm=int32(*_u8(a,uint32(b)+uint32(_consts[241])))
if Lm==3{goto md
}
i2=0
sx= *_i32(a,uint32(b)+uint32(_consts[242]))
if sx==i2{er=i2
goto aq
}
sy= *_i32(a,uint32(b)+uint32(_consts[243]))
if sy==0{er=i2
goto aq
}
LE= *_i32(a,uint32(b)+uint32(_consts[20]))
if LE!=sx{er=1
goto aq
}
LF= *_i32(a,uint32(b)+uint32(_consts[21]))
er=base.B2i32(LF!=sy)
aq:if er==0{goto K
}
LG= *_i32(a,uint32(b)+uint32(_consts[242]))
LH= *_i32(a,uint32(b)+uint32(_consts[243]))
LI= *_i32(a,uint32(b)+uint32(_consts[20]))
LJ= *_i32(a,uint32(b)+uint32(_consts[21]))
Fn29517(m,b,LG,LH,LI,LJ)
a=m.M
K:LO= *_i32(a,uint32(b)+uint32(_consts[244]))
if LO!=0{goto q
}
LP=int32(*_u8(a,uint32(a0)))
i4=0
sA= *_i32(a,uint32(b)+uint32(_consts[242]))
if sA==i4{eu=i4
goto ar
}
sB= *_i32(a,uint32(b)+uint32(_consts[243]))
if sB==0{eu=i4
goto ar
}
LQ= *_i32(a,uint32(b)+uint32(_consts[20]))
if LQ!=sA{eu=1
goto ar
}
LR= *_i32(a,uint32(b)+uint32(_consts[21]))
eu=base.B2i32(LR!=sB)
ar:if eu!=0{goto b7
}
LS= *_i32(a,uint32(b)+uint32(_consts[109]))
if LS!=0{goto b7
}
LT= *_i32(a,uint32(b)+uint32(_consts[143]))
if LT!=0{goto q
}
b7:LU= *_i32(a,uint32(b)+uint32(_consts[43]))
if LU!=0{goto q
}
LV= *_i32(a,uint32(b)+uint32(_consts[46]))
if LV!=0{goto q
}
sC=LP&255
ak= *_i32(a,uint32(b))
LW=int32(*_u8(a,uint32(b)+uint32(_consts[104])))
if LW!=3{sE=10
goto b8
}
LX= *_i32(a,uint32(b)+uint32(_consts[106]))
sD= *_i32(a,uint32(LX))
if 0<sD{sE=sD
goto b8
}
i5=80
me:sI= *_i32(a,uint32(b)+uint32(_consts[118]))
if sI<40{goto mf
}
sJ=i5
mg:if sI!=0{goto mh
}
bv=i5
mi: *_i32(a,uint32(ak)+uint32(_consts[148]))=bv
ev= *_i32(a,uint32(b)+uint32(_consts[126]))
if bv<=ev{goto b9
}
L2=int32(*_u8(a,uint32(b)+uint32(_consts[177])))
if L2!=1{goto b9
}
*_i32(a,uint32(ak)+uint32(_consts[207]))=2000
*_i32(a,uint32(ak)+uint32(_consts[148]))=ev
sK=ev
mj:L3=int32(*_u8(a,uint32(b)+uint32(_consts[177])))
i6=sK
sL=L3
mk:sM=0
*_u8(a,uint32(b)+uint32(_consts[63]))=uint8(sM)
*_i32(a,uint32(b)+uint32(_consts[143]))=i6
*_i32(a,uint32(ak)+uint32(_consts[245]))=sL
L8= *_i32(a,uint32(ak)+uint32(_consts[4]))
if L8==sM{sS=i6
goto ca
}
*_i32(a,uint32(ak)+uint32(_consts[207]))=1
*_i64(a,uint32(ak)+uint32(_consts[148]))=249
sN=249
*_i32(a,uint32(b)+uint32(_consts[143]))=sN
Ma= *_i32(a,uint32(b)+uint32(_consts[45]))
Mb= *_i32(a,uint32(b)+uint32(_consts[62]))
sO=Ma*Mb
sP=0
if sP<sO{goto ml
}
sQ=sP
mm:i7=sQ
i8=13557
mn:if i7==0{sS=sN
goto ca
}
Mc= *_i32(a,uint32(b)+uint32(_consts[44]))
ew=Mc+i8
Md=0
*_u8(a,uint32(ew))=uint8(Md)
*_i64(a,uint32(ew-4349))=249
sR=1
*_i32(a,uint32(ew-12833))=sR
*_i32(a,uint32(ew-13533))=249
i7=i7-sR
i8=i8+13568
goto mn
lP:bK= *_f64(a,uint32(b)+uint32(_consts[178]))
x5=base.I64_reinterpret_f64(bK)
rO=base.I32_wrap_i64(int64(uint64(x5)>>52))&2047
if uint32(rO)<=1074{goto mo
}
zK=bK
mp:zL=zK
mq:if base.F64_gt(bK,float64(1))!=0{goto mr
}
zM=bK
ms:zN=base.F64_ceil(base.F64_div(base.F64_mul(zM,base.F64_convert_i32_u(rN)),float64(1000)))
if base.F64_ge(zN,float64(2.147483647e+09))!=0{goto mt
}
zO=zN
mu: *_i32(a,uint32(b)+uint32(_consts[246]))=base.I32_trunc_sat_f64_s(zO)
goto lQ
mo:if uint32(rO)<=1021{goto mv
}
fG=base.F64_abs(bK)
fH=base.F64_sub(base.F64_add(base.F64_add(fG,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),fG)
if base.F64_gt(fH,float64(0.5))!=0{goto mw
}
zI=base.F64_add(fG,fH)
if base.F64_le(fH,float64(-0.5))==0{fI=zI
goto cb
}
fI=base.F64_add(zI,float64(1))
cb:if x5<0{goto mx
}
zJ=fI
my:zK=zJ
goto mp
mv:zL=base.F64_mul(bK,float64(0))
goto mq
mw:fI=base.F64_add(base.F64_add(fG,fH),float64(-1))
goto cb
mx:zJ=base.F64_neg(fI)
goto my
mr:zM=zL
goto ms
mt:zO=float64(2.147483647e+09)
goto mu
lR:J8= *_i32(a,uint32(b)+uint32(_consts[44]))
J9= *_i32(a,uint32(b)+uint32(_consts[45]))
Ka= *_i32(a,uint32(b)+uint32(_consts[46]))
rP=13568
rQ= *_i32(a,uint32(b)+uint32(_consts[43]))
aG=J8+J9*Ka*rP+rQ*rP
Kb= *_i32(a,uint32(b)+uint32(_consts[191]))
*_i32(a,uint32(aG)+532)=Kb
zP= *_f64(a,uint32(b)+uint32(_consts[178]))
Kc= *_i32(a,uint32(aG)+uint32(_consts[247]))
fJ=base.F64_div(zP,base.F64_convert_i32_s(Kc))
*_f64(a,uint32(aG)+uint32(_consts[248]))=fJ
zQ=float64(2.147483647e+09)
x6= *_i64(a,uint32(aG)+uint32(_consts[249]))
lM=Fn37889(m,base.F64_div(base.F64_convert_i64_s(x6),fJ))
a=m.M
if base.F64_ge(lM,zQ)!=0{goto mz
}
zR=lM
mA:rR=base.I32_trunc_sat_f64_s(zR)
*_i32(a,uint32(aG)+524)=rR
if rQ==0{iz=rR
goto cc
}
Kd= *_i32(a,uint32(aG-96))
zS=base.F64_div(zP,base.F64_convert_i32_s(Kd))
if base.F64_lt(zS,fJ)!=0{goto mB
}
iz=base.I32_trunc_sat_f64_s(lM)
cc: *_i32(a,uint32(aG)+uint32(_consts[94]))=iz
Fn29682(m,b)
a=m.M
Ke= *_i32(a,uint32(b))
iA=Ke
goto lS
mz:zR=zQ
goto mA
mB:TI= *_i64(a,uint32(aG-88))
Vv=Fn37889(m,base.F64_div(base.F64_convert_i64_s(x6-TI),base.F64_sub(fJ,zS)))
a=m.M
iz=base.I32_trunc_sat_f64_s(Vv)
goto cc
lT:rT=590000
goto lU
lW:rU=el+iB
Kl= *_i32(a,uint32(rU)+uint32(_consts[250]))
if Kl!=0{goto mC
}
rX=ck
mD:el=el+4
ck=rX
goto lV
mC:Km= *_i32(a,uint32(rU)+uint32(_consts[210]))
Kn= *_i32(a,uint32(iB+80348+Km<<2))
rV=Kk+1-Kn
if rV<ck{goto mE
}
rW=ck
mF:rX=rW
goto mD
mE:rW=rV
goto mF
o:eo=1
*_u8(a,uint32(a0))=uint8(eo)
KN=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
*_u8(a,uint32(em+KN))=uint8(eo)
KO=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
*_u8(a,uint32(az+KO)+uint32(_consts[137]))=uint8(eo)
KP=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
*_u8(a,uint32(az+KP)+uint32(_consts[121]))=uint8(eo)
iM= *_i32(a,uint32(b))
KQ= *_i32(a,uint32(iM)+uint32(_consts[4]))
if KQ!=0{goto mG
}
mH:KU= *_i32(a,uint32(iM)+uint32(_consts[79]))
if KU==0{goto ap
}
iN=0
mI:se=iN+4
if se!=32{goto mJ
}
KW=2
*_u8(a,uint32(a0))=uint8(KW)
goto ap
lY:Kq=int32(*_u8(a,uint32(b)+uint32(_consts[177])))
if Kq!=1{goto o
}
Kr= *_i32(a,uint32(b)+uint32(_consts[126]))
if Kr==0{goto I
}
goto o
lZ:Kx= *_i32(a,uint32(b)+uint32(_consts[126]))
r2=base.B2i32(Kx==0)
goto l0
l1:KD= *_i32(a,uint32(b)+uint32(_consts[102]))
if KD!=0{goto mK
}
sa=iE
mL:KM= *_i32(a,uint32(b)+uint32(_consts[44]))
*_i32(a,uint32(KM+iC*13568)+uint32(_consts[251]))=1
sb=sa
goto l2
mK:en=0
r3= *_i32(a,uint32(b)+uint32(_consts[62]))
if en<r3{goto mM
}
r4=en
mN:iF=en
iG=en
mO:if r4!=iG{goto mP
}
KF= *_i32(a,uint32(b)+uint32(_consts[44]))
KG= *_i32(a,uint32(b)+uint32(_consts[45]))
KH= *_i32(a,uint32(b)+uint32(_consts[46]))
r7=13568
r8= *_i32(a,uint32(b)+uint32(_consts[43]))
aH=KF+KG*KH*r7+r8*r7
KI= *_i32(a,uint32(b)+uint32(_consts[191]))
*_i32(a,uint32(aH)+532)=KI
zT= *_f64(a,uint32(b)+uint32(_consts[178]))
KJ= *_i32(a,uint32(aH)+uint32(_consts[247]))
fK=base.F64_div(zT,base.F64_convert_i32_s(KJ))
*_f64(a,uint32(aH)+uint32(_consts[248]))=fK
zU=float64(2.147483647e+09)
x7= *_i64(a,uint32(aH)+uint32(_consts[249]))
lN=Fn37889(m,base.F64_div(base.F64_convert_i64_s(x7),fK))
a=m.M
if base.F64_ge(lN,zU)!=0{goto mQ
}
zV=lN
mR:r9=base.I32_trunc_sat_f64_s(zV)
*_i32(a,uint32(aH)+524)=r9
if r8==0{iK=r9
goto cd
}
KK= *_i32(a,uint32(aH-96))
zW=base.F64_div(zT,base.F64_convert_i32_s(KK))
if base.F64_lt(zW,fK)!=0{goto mS
}
iK=base.I32_trunc_sat_f64_s(lN)
cd: *_i32(a,uint32(aH)+uint32(_consts[94]))=iK
Fn29682(m,b)
a=m.M
KL= *_i32(a,uint32(b))
sa=KL
goto mL
mM:r4=r3
goto mN
mP:iH= *_i32(a,uint32(b)+uint32(_consts[45]))
r5=0
if r5<iH{goto mT
}
r6=r5
mU:iI=r6
iJ=iH*iF+13532
mV:if iI!=0{goto mW
}
iF=iF+13568
iG=iG+1
goto mO
mT:r6=iH
goto mU
mW:KE= *_i32(a,uint32(b)+uint32(_consts[44]))
*_i32(a,uint32(KE+iJ))=0
iI=iI-1
iJ=iJ+13568
goto mV
mQ:zV=zU
goto mR
mS:TJ= *_i64(a,uint32(aH-88))
Vw=Fn37889(m,base.F64_div(base.F64_convert_i64_s(x7-TJ),base.F64_sub(fK,zW)))
a=m.M
iK=base.I32_trunc_sat_f64_s(Vw)
goto cd
mG:sc= *_i32(a,uint32(b)+uint32(_consts[44]))
KR= *_i32(a,uint32(b)+uint32(_consts[46]))
if KR!=0{goto mX
}
sd=0
mY: *_i32(a,uint32(sc+iC*13568)+uint32(_consts[251]))=sd
goto mH
mX:KS= *_i32(a,uint32(b)+uint32(_consts[43]))
KT= *_i32(a,uint32(sc+KS*13568)+uint32(_consts[251]))
sd=KT
goto mY
mJ:KV= *_i32(a,uint32(iM+80236+iN))
if KV==0{iN=se
goto mI
}
goto ap
b6:KZ= *_i32(a,uint32(b)+uint32(_consts[252]))
if KZ==0{goto J
}
K0= *_i32(a,uint32(b)+uint32(_consts[46]))
if K0!=0{goto J
}
K1= *_i32(a,uint32(b)+uint32(_consts[253]))
K2= *_i32(a,uint32(b)+uint32(_consts[20]))
if K1!=K2{goto ce
}
K3= *_i32(a,uint32(b)+uint32(_consts[254]))
K4= *_i32(a,uint32(b)+uint32(_consts[21]))
if K3!=K4{goto ce
}
Fn29516(m,b,rM)
a=m.M
K5=m.ExcPending
if K5!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
goto J
ce:sg= *_i32(a,uint32(b)+uint32(_consts[255]))
if sg!=0{goto mZ
}
m0: *_i64(a,uint32(b)+uint32(_consts[255]))=0
goto J
mZ:K6= *_i32(a,uint32(sg-4))
Fn38023(m,K6)
a=m.M
goto m0
l3:K9= *_i32(a,uint32(b)+uint32(_consts[109]))
if K9==0{goto p
}
goto l4
l5:iR=sk
goto l6
l7:iT=iS
goto l8
ma:ep=sn
iX=iT
iY=iU
lo=fu
m1:if iX!=0{goto m2
}
sn=ep+(si-iS)<<6
iU=iY
iV=iV+1
fu=lo
goto l9
mb:Li=base.I32_div_s(iU*100,iW)
*_i32(a,uint32(b)+uint32(_consts[239]))=Li
TL=base.I64_div_u_s(fu,base.I64_extend_i32_u(iW))
x8=TL
goto mc
m2:Lj= *_i32(a,uint32(b))
Lk= *_i32(a,uint32(Lj)+uint32(_consts[256]))
so=m.T0[Lk].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ep,si,25558688,0,iy+12)
a=m.M
Ll=m.ExcPending
if Ll!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
ep=ep- -64
iX=iX-1
iY=iY+base.B2i32(so==0)
lo=lo+base.I64_extend_i32_u(so)
goto m1
f:i3= *_i32(a,uint32(b)+uint32(_consts[31]))
LK= *_i32(a,uint32(b)+uint32(_consts[257]))
switch LK-1{case 0:goto m3
case 1:goto m4
default:}
*_i32(a,uint32(b)+uint32(_consts[242]))=i3
LN= *_i32(a,uint32(b)+uint32(_consts[32]))
*_i32(a,uint32(b)+uint32(_consts[243]))=LN
goto K
as: *_i32(a,uint32(b)+uint32(_consts[258]))=0
*_i64(a,uint32(b)+uint32(_consts[259]))=0
goto f
md:Ln= *_i32(a,uint32(b)+uint32(_consts[62]))
if Ln!=1{goto f
}
Lo= *_i32(a,uint32(b)+uint32(_consts[43]))
if Lo!=0{goto f
}
Lp=int32(*_u8(a,uint32(b)+uint32(_consts[110])))
if Lp==0{goto m5
}
zX= *_f64(a,uint32(b)+uint32(_consts[178]))
Lq= *_i32(a,uint32(b)+uint32(_consts[105]))
if base.F64_lt(zX,base.F64_convert_i32_s(Lq))==0{goto f
}
Lr= *_i32(a,uint32(b)+uint32(_consts[109]))
if Lr!=0{goto f
}
sp= *_i32(a,uint32(b)+uint32(_consts[20]))
sq= *_i32(a,uint32(b)+uint32(_consts[21]))
Ls= *_i32(a,uint32(b)+uint32(_consts[259]))
iZ= *_i32(a,uint32(b))
Lt= *_i32(a,uint32(iZ)+uint32(_consts[164]))
sr=Ls+Lt
*_i32(a,uint32(b)+uint32(_consts[259]))=sr
ss=60
st=base.I32_trunc_sat_f64_s(base.F64_mul(zX,float64(3)))
if st<=ss{goto m6
}
su=st
m7:TM= *_i64(a,uint32(iZ)+uint32(_consts[90]))
TN= *_i64(a,uint32(iZ)+uint32(_consts[89]))
TO=base.I64_div_s(TN*30,int64(100))
if TM<base.I64_extend32_s(TO){goto m8
}
m9:Lv= *_i32(a,uint32(b)+uint32(_consts[258]))
eq=Lv+1
*_i32(a,uint32(b)+uint32(_consts[258]))=eq
if eq<su{goto f
}
Lw=base.I32_div_s(sr,eq)
sv= *_i32(a,uint32(b)+uint32(_consts[257]))
if sq*sp<25560{goto cf
}
Lx= *_i32(a,uint32(b)+uint32(_consts[260]))
if Lx<=int32(uint32(eq)>>2){goto cf
}
i0=2
if uint32(sv)<uint32(i0){sw=i0
i1=i0
goto cg
}
goto as
m5: *_i32(a,uint32(b)+uint32(_consts[258]))=0
*_i64(a,uint32(b)+uint32(_consts[259]))=0
goto f
m6:su=ss
goto m7
m8:Lu= *_i32(a,uint32(b)+uint32(_consts[260]))
*_i32(a,uint32(b)+uint32(_consts[260]))=Lu+1
goto m9
cg: *_i32(a,uint32(b)+uint32(_consts[258]))=0
*_i32(a,uint32(b)+uint32(_consts[257]))=sw
*_i64(a,uint32(b)+uint32(_consts[259]))=0
LA= *_i32(a,uint32(b)+uint32(_consts[31]))
LB=base.I32_div_s(LA,i1)
LC= *_i32(a,uint32(b)+uint32(_consts[32]))
LD=base.I32_div_s(LC,i1)
Fn29517(m,b,LB,LD,sp,sq)
a=m.M
goto f
cf:if sv==0{goto as
}
Ly= *_i32(a,uint32(b)+uint32(_consts[261]))
Lz=base.I32_div_s(Ly*70,int32(100))
if Lz<=Lw{goto as
}
sw=0
i1=1
goto cg
m4:et=1
*_i32(a,uint32(b)+uint32(_consts[242]))=(i3+et)>>(uint(et)%32)
LM= *_i32(a,uint32(b)+uint32(_consts[32]))
*_i32(a,uint32(b)+uint32(_consts[243]))=(LM+et)>>(uint(et)%32)
goto K
m3:es=3
sz=2
*_i32(a,uint32(b)+uint32(_consts[242]))=(i3*es+es)>>(uint(sz)%32)
LL= *_i32(a,uint32(b)+uint32(_consts[32]))
*_i32(a,uint32(b)+uint32(_consts[243]))=(LL*es+es)>>(uint(sz)%32)
goto K
q:sU=int32(*_u8(a,uint32(a0)))
sV= *_i32(a,uint32(b)+uint32(_consts[88]))
if sV==1{goto na
}
switch sU{case 0,2:goto nb
default:}
Mt=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
jc=int32(*_u8(a,uint32(em+Mt)))
Mu=Fn28608(m,b)
a=m.M
if Mu!=0{goto nc
}
jd=10
nd:tg= *_i32(a,uint32(b)+uint32(_consts[92]))
ls=base.I64_extend_i32_s(tg)
Mv= *_i32(a,uint32(b))
th= *_i32(a,uint32(Mv)+uint32(_consts[148]))
yn=base.I64_extend_i32_s(th)
if 3<uint32(jc){goto ch
}
if jc==1{goto ch
}
yo=ls*base.I64_extend_i32_u(jd)*yn
ne:ti= *_i32(a,uint32(b)+uint32(_consts[225]))
tj=tg>>5
if tj<ti{goto nf
}
tk=tj
ng:lt=base.I64_extend_i32_s(tk)
yp=base.I64_div_s(yo,base.I64_extend_i32_s(jd+th-1))
if lt<yp{goto nh
}
yq=lt
ni:if jc&254==4{goto nj
}
lu=yq
nk:yr=int64(*_i32(a,uint32(b)+uint32(_consts[191])))
if lu<yr{goto nl
}
fx=yr
nm:tl= *_i32(a,uint32(b)+uint32(_consts[96]))
if tl!=0{goto nn
}
yu=fx
no:je=base.I32_wrap_i64(yu)
np:if sV!=3{aI=je
goto at
}
Mw= *_i32(a,uint32(b)+uint32(_consts[152]))
*_i32(a,uint32(b)+uint32(_consts[153]))=Mw
aI=je
at:tm= *_i32(a,uint32(b)+uint32(_consts[20]))
tn= *_i32(a,uint32(b)+uint32(_consts[21]))
*_i32(a,uint32(b)+uint32(_consts[98]))=aI
Mx=Fn29500(m,b+243744)
a=m.M
if Mx==0{jf=aI
goto ci
}
My= *_i32(a,uint32(b)+uint32(_consts[88]))
if My==1{jf=aI
goto ci
}
zZ=float64(2.147483647e+09)
Mz= *_i32(a,uint32(b)+uint32(_consts[32]))
MA= *_i32(a,uint32(b)+uint32(_consts[31]))
z0=base.F64_mul(base.F64_div(base.F64_convert_i32_s(Mz*MA),base.F64_convert_i32_s(tm*tn)),base.F64_convert_i32_s(aI))
if base.F64_ge(z0,zZ)!=0{goto nq
}
z1=z0
nr:to=base.I32_trunc_sat_f64_s(z1)
*_i32(a,uint32(b)+uint32(_consts[98]))=to
jf=to
ci:yv=2147483647
yw=base.I64_div_s(base.I64_extend_i32_s(jf)<<12,base.I64_extend_i32_s(tm*tn))
if yv<=yw{goto ns
}
yx=yw
nt: *_u32(a,uint32(b)+uint32(_consts[99]))=uint32(yx)
*_i32(a,uint32(b)+uint32(_consts[100]))=aI
MB=int32(*_u8(a,uint32(a0)))
*_u8(a,uint32(b)+uint32(_consts[110]))=uint8(MB)
MC= *_i32(a,uint32(b))
MD= *_i32(a,uint32(MC)+uint32(_consts[4]))
if MD==0{goto r
}
ME= *_i32(a,uint32(b)+uint32(_consts[262]))
if ME!=0{goto r
}
MF= *_i32(a,uint32(b)+uint32(_consts[263]))
if MF==0{goto r
}
MG= *_i32(a,uint32(b)+uint32(_consts[62]))
if MG<2{goto r
}
MH= *_i32(a,uint32(b)+uint32(_consts[44]))
MI= *_i32(a,uint32(MH+iC*13568)+uint32(_consts[251]))
if MI!=0{goto r
}
MJ= *_i32(a,uint32(b)+uint32(_consts[78]))
*_i32(a,uint32(b)+uint32(_consts[78]))=MJ^8
r:m.G0=iy+16
ey=0
MK=Fn28601(m,b)
a=m.M
if MK==ey{ez=ey
goto au
}
jg= *_i32(a,uint32(b))
ML= *_i32(a,uint32(jg)+uint32(_consts[264]))
if ML!=1{ez=ey
goto au
}
MM= *_i32(a,uint32(jg)+uint32(_consts[265]))
if MM!=1{ez=ey
goto au
}
MN= *_i32(a,uint32(jg)+uint32(_consts[79]))
ez=base.B2i32(MN==0)
au:if ez==0{goto x
}
MO=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
cn=0
MP=256
*_u16(a,uint32(b)+uint32(_consts[122]))=uint16(MP)
MQ=1
*_u16(a,uint32(b)+uint32(_consts[213]))=uint16(MQ)
*_i32(a,uint32(b)+uint32(_consts[78]))=cn
MR= *_i32(a,uint32(b)+uint32(_consts[127]))
if MR!=0{goto nu
}
tp=243760
nv:ad= *_i32(a,uint32(b))
tq= *_i32(a,uint32(b)+uint32(_consts[266]))
if tq==0{co=4
goto av
}
lv= *_i64(a,uint32(b)+uint32(_consts[130]))
tr=tq*24
TZ= *_i64(a,uint32(tr)+uint32(_consts[267]))
if uint64(TZ)<uint64(lv){co=3
goto av
}
ts=tr+25558208
T1= *_i64(a,uint32(ts-16))
if uint64(T1)<uint64(lv){co=4
goto av
}
T2= *_i64(a,uint32(ts-8))
if uint64(T2)<uint64(lv){goto nw
}
tt=6
nx:co=tt
av:a1= *_i32(a,uint32(b+tp))
eA=cn
ny:if eA==28{goto nz
}
*_i32(a,uint32(eA+(ad+80264)))=7
eA=eA+4
goto ny
b8:sF=160
LY= *_i32(a,uint32(b)+uint32(_consts[268]))
LZ= *_i32(a,uint32(LY<<2)+uint32(_consts[269]))
L0=base.I32_div_u_s(int32(100),sE)
sG=LZ*L0
if sF<=sG{goto nA
}
sH=sG
nB:i5=sH
goto me
nA:sH=sF
goto nB
mf:sJ=16
goto mg
mh:bv=sJ
goto mi
b9: *_i32(a,uint32(ak)+uint32(_consts[207]))=2000
if bv<ev{i6=bv
sL=0
goto mk
}
sK=bv
goto mj
ca:if sC!=0{goto nC
}
sT=0
nD: *_u8(a,uint32(ak)+256)=uint8(sT)
*_i32(a,uint32(ak)+uint32(_consts[128]))=sS
Me=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
*_u8(a,uint32(ak+Me)+uint32(_consts[121]))=uint8(base.B2i32(sC!=0))
goto q
ml:sQ=sO
goto mm
nC:sT=2
goto nD
na:switch sU{case 0,2:goto nE
default:}
Mi=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
Mj=int32(*_u8(a,uint32(em+Mi)))
cl= *_i32(a,uint32(b))
lp= *_i64(a,uint32(cl)+uint32(_consts[89]))
TR= *_i64(a,uint32(cl)+uint32(_consts[90]))
fw=lp-TR
Mk=Fn28608(m,b)
a=m.M
if Mk==0{bF=fw
goto cj
}
Ml=int32(*_u8(a,uint32(b)+uint32(_consts[91])))
if Ml==0{goto nF
}
nG:ya=0-lp
if fw<ya{goto nH
}
yb=ya
nI:bF=yb
cj:cm= *_i32(a,uint32(b)+uint32(_consts[92]))
TS=base.I64_div_s(lp,int64(100))
ex= *_i32(a,uint32(b)+uint32(_consts[93]))
if ex!=0{goto nJ
}
lq=base.I64_extend_i32_s(cm)
ck:Mn= *_i32(a,uint32(cl)+uint32(_consts[4]))
if Mn==0{goto nK
}
s8=200
Mo= *_i32(a,uint32(b)+uint32(_consts[44]))
Mp= *_i32(a,uint32(b)+uint32(_consts[45]))
Mq= *_i32(a,uint32(b)+uint32(_consts[46]))
s9=13568
Mr= *_i32(a,uint32(b)+uint32(_consts[43]))
ta= *_i32(a,uint32(Mo+Mp*Mq*s9+Mr*s9)+uint32(_consts[94]))
tb=ta>>4
if tb<=s8{goto nL
}
tc=tb
nM:bG=base.I64_extend_i32_s(ta)
jb=tc
nN:yc=TS+1
if 0<bF{goto nO
}
if 0<=bF{cS=bG
goto cl
}
TW=base.I64_div_s(bF,yc)
yg=0-TW
yh=int64(*_i32(a,uint32(b)+uint32(_consts[95])))
if yg<yh{goto nP
}
yi=yh
nQ:TX=base.I64_div_s(base.I64_extend32_s(yi)*bG,int64(200))
cS=TX+bG
cl:td= *_i32(a,uint32(b)+uint32(_consts[96]))
if td!=0{goto nR
}
lr=cS
nS:yl=2147483647
if yl<=lr{goto nT
}
ym=lr
nU:te=base.I32_wrap_i64(ym)
if te<jb{goto nV
}
tf=te
nW:aI=tf
goto at
nE:Mf= *_i32(a,uint32(b)+uint32(_consts[102]))
if Mf==0{goto nX
}
sY=32
lO= *_f64(a,uint32(b)+uint32(_consts[178]))
Vx=Fn37889(m,base.F64_add(base.F64_add(lO,lO),float64(-16)))
a=m.M
sZ=base.I32_trunc_sat_f64_s(Vx)
if sZ<=sY{goto nY
}
ja=sZ
nZ:TQ=int64(*_i32(a,uint32(b)+uint32(_consts[92])))
zY=base.F64_mul(lO,float64(0.5))
s0= *_i32(a,uint32(b)+uint32(_consts[105]))
if base.F64_gt(zY,base.F64_convert_i32_s(s0))!=0{goto n0
}
s1=ja
n1:fv=TQ*base.I64_extend_i32_s(s1+16)>>4
aw:Mh=Fn29512(m,b,fv)
a=m.M
aI=Mh
goto at
nX:Mg= *_i32(a,uint32(b))
x9= *_i64(a,uint32(Mg)+uint32(_consts[270]))
if x9<=4294967295{goto n2
}
cR=2147483647
n3:i9= *_i32(a,uint32(b)+uint32(_consts[45]))
if i9<2{fv=cR
goto aw
}
if 536870910<cR{fv=cR
goto aw
}
sW=3
if uint32(sW)<=uint32(i9){goto n4
}
sX=i9
n5:fv=cR<<(uint(base.I64_extend_i32_u(sX-1))%64)
goto aw
n2:TP=base.I64_div_s(x9,int64(2))
cR=base.I64_extend32_s(TP)
goto n3
n4:sX=sW
goto n5
nY:ja=sY
goto nZ
n0:s1=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(ja*s0),zY))
goto n1
nF:Mm=int32(*_u8(a,uint32(b)+uint32(_consts[271])))
if Mm!=1{bF=fw
goto cj
}
goto nG
nH:yb=fw
goto nI
nJ:switch Mj-2{case 0,2:goto n6
default:}
s4= *_i32(a,uint32(cl)+uint32(_consts[148]))
TU=base.I64_div_s(base.I64_extend_i32_s(cm)*base.I64_extend_i32_s(s4)*100,base.I64_extend_i32_s(s4*100+ex))
lq=TU
goto ck
n6:s2= *_i32(a,uint32(cl)+uint32(_consts[148]))
s3=100
TT=base.I64_div_s(base.I64_extend_i32_s(s2)*(base.I64_extend_i32_s(ex+s3)*base.I64_extend_i32_s(cm)),base.I64_extend_i32_s(s2*s3+ex))
lq=TT
goto ck
nK:s5=200
s6=cm>>4
if s6<=s5{goto n7
}
s7=s6
n8:bG=lq
jb=s7
goto nN
n7:s7=s5
goto n8
nL:tc=s8
goto nM
nO:yd=base.I64_div_s(bF,yc)
ye=int64(*_i32(a,uint32(b)+uint32(_consts[272])))
if yd<ye{goto n9
}
yf=ye
oa:TV=base.I64_div_s(base.I64_extend32_s(yf)*bG,int64(-200))
cS=TV+bG
goto cl
n9:yf=yd
goto oa
nP:yi=yg
goto nQ
nR:yj=base.I64_div_s(base.I64_extend_i32_s(cm)*base.I64_extend_i32_u(td),int64(100))
if cS<yj{goto ob
}
yk=yj
oc:lr=yk
goto nS
ob:yk=cS
goto oc
nT:ym=yl
goto nU
nV:tf=jb
goto nW
nb:TY=int64(*_i32(a,uint32(b)+uint32(_consts[92])))
Ms=Fn29512(m,b,TY*25)
a=m.M
je=Ms
goto np
nc:jd=6
goto nd
ch:yo=yn*ls
goto ne
nf:tk=ti
goto ng
nh:yq=yp
goto ni
nj:lu=lt
goto nk
nl:fx=lu
goto nm
nn:ys=base.I64_div_s(base.I64_extend_i32_u(tl)*ls,int64(100))
if fx<ys{goto od
}
yt=ys
oe:yu=yt
goto no
od:yt=fx
goto oe
nq:z1=zZ
goto nr
ns:yx=yv
goto nt
nu:tp=384000
goto nv
nw:tt=5
goto nx
nz:tu=ad+80292
eB=0
of:if eB!=32{*_i32(a,uint32(eB+tu))=0
eB=eB+4
goto of
}
jh= *_i32(a,uint32(b)+uint32(_consts[78]))
*_i32(a,uint32(b)+uint32(_consts[78]))=jh^1
MS= *_i32(a,uint32(b)+uint32(_consts[273]))
if MS!=0{goto cm
}
*_i32(a,uint32(b)+uint32(_consts[78]))=jh^73
MT= *_i32(a,uint32(b)+uint32(_consts[274]))
if MT==0{goto cm
}
*_i32(a,uint32(b)+uint32(_consts[78]))=jh^75
cm:if 2<=uint32(a1){goto og
}
tv=cn
oh:ji=base.I32_rem_u_s(a1,int32(6))
if uint32(co)<uint32(a1){goto oi
}
tw=cn
oj:jj=0
MW= *_i32(a,uint32(b)+uint32(_consts[274]))
if MW==jj{jk=jj
goto cn
}
if uint32(a1)<3{jk=jj
goto cn
}
MX=base.I32_rem_u_s(a1-2,int32(6))
jk=MX
cn: *_i32(a,uint32(ad)+uint32(_consts[275]))=ji
*_i32(a,uint32(ad)+uint32(_consts[210]))=tv
MY= *_i32(a,uint32(b)+uint32(_consts[274]))
if MY!=0{goto ok
}
ol: *_i32(a,uint32(ad)+uint32(_consts[215]))=tw
*_i32(a,uint32(ad)+uint32(_consts[218]))=6
*_i32(a,uint32(tu+ji<<2))=1
if base.B2i32(MO==cn)==0{goto co
}
MZ=int32(*_u8(a,uint32(b)+uint32(_consts[110])))
if MZ==0{goto co
}
tx=1
*_i32(a,uint32(ad)+uint32(_consts[276]))=tx
*_u8(a,uint32(b)+uint32(_consts[124]))=uint8(tx)
co: *_i32(a,uint32(b)+uint32(_consts[277]))=1
M0= *_i32(a,uint32(ad)+uint32(_consts[210]))
eC=7
ty=base.B2i32(M0<eC)
*_i32(a,uint32(b)+uint32(_consts[277]))=ty
M1= *_i32(a,uint32(ad)+uint32(_consts[275]))
tz=ty&base.B2i32(M1<eC)
*_i32(a,uint32(b)+uint32(_consts[277]))=tz
M2= *_i32(a,uint32(ad)+uint32(_consts[218]))
tA=tz&base.B2i32(M2<eC)
*_i32(a,uint32(b)+uint32(_consts[277]))=tA
*_i32(a,uint32(ad)+uint32(_consts[278]))=6
M3= *_i32(a,uint32(ad)+uint32(_consts[215]))
tB=tA&base.B2i32(M3<eC)
*_i32(a,uint32(b)+uint32(_consts[277]))=tB
M4= *_i32(a,uint32(b)+uint32(_consts[274]))
if M4!=0{goto om
}
on:goto x
og:MU=base.I32_rem_u_s(a1-1,int32(6))
tv=MU
goto oh
oi:MV=base.I32_rem_u_s(a1-co,int32(6))
tw=MV
goto oj
ok: *_i32(a,uint32(ad)+uint32(_consts[279]))=ji
*_i32(a,uint32(ad)+uint32(_consts[275]))=jk
goto ol
om:M5= *_i32(a,uint32(ad)+uint32(_consts[279]))
*_i32(a,uint32(b)+uint32(_consts[277]))=tB&base.B2i32(M5<7)
goto on
ey:Nb= *_i32(a,uint32(b)+uint32(_consts[102]))
if Nb==0{goto oo
}
tG=32
lP= *_f64(a,uint32(b)+uint32(_consts[178]))
Vy=Fn37889(m,base.F64_add(base.F64_add(lP,lP),float64(-16)))
a=m.M
tH=base.I32_trunc_sat_f64_s(Vy)
if tH<=tG{goto op
}
jn=tH
oq:T4=int64(*_i32(a,uint32(b)+uint32(_consts[92])))
z2=base.F64_mul(lP,float64(0.5))
tI= *_i32(a,uint32(b)+uint32(_consts[105]))
if base.F64_gt(z2,base.F64_convert_i32_s(tI))!=0{goto or
}
tJ=jn
os:fy=T4*base.I64_extend_i32_s(tJ+16)>>4
ax:Nd=Fn29512(m,b,fy)
a=m.M
a2=Nd
goto eR
oo:Nc= *_i32(a,uint32(b))
yy= *_i64(a,uint32(Nc)+uint32(_consts[270]))
if yy<=4294967295{goto ot
}
cT=2147483647
ou:jm= *_i32(a,uint32(b)+uint32(_consts[45]))
if jm<2{fy=cT
goto ax
}
if 536870910<cT{fy=cT
goto ax
}
tE=3
if uint32(tE)<=uint32(jm){goto ov
}
tF=jm
ow:fy=cT<<(uint(base.I64_extend_i32_u(tF-1))%64)
goto ax
ot:T3=base.I64_div_s(yy,int64(2))
cT=base.I64_extend32_s(T3)
goto ou
ov:tF=tE
goto ow
op:jn=tG
goto oq
or:tJ=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(jn*tI),z2))
goto os
ez:Ng=int32(*_u8(a,uint32(b)+uint32(_consts[271])))
if Ng!=1{bH=fz
goto aZ
}
goto eA
eB:yA=fz
goto eC
eD:switch tD-2{case 0,2:goto ox
default:}
tM= *_i32(a,uint32(cp)+uint32(_consts[148]))
T8=base.I64_div_s(base.I64_extend_i32_s(cq)*base.I64_extend_i32_s(tM)*100,base.I64_extend_i32_s(tM*100+eD))
lx=T8
goto a0
ox:tK= *_i32(a,uint32(cp)+uint32(_consts[148]))
tL=100
T7=base.I64_div_s(base.I64_extend_i32_s(tK)*(base.I64_extend_i32_s(eD+tL)*base.I64_extend_i32_s(cq)),base.I64_extend_i32_s(tK*tL+eD))
lx=T7
goto a0
eE:tN=200
tO=cq>>4
if tO<=tN{goto oy
}
tP=tO
oz:bI=lx
jo=tP
goto eH
oy:tP=tN
goto oz
eF:tU=tQ
goto eG
eI:yC=base.I64_div_s(bH,yB)
yD=int64(*_i32(a,uint32(b)+uint32(_consts[272])))
if yC<yD{goto oA
}
yE=yD
oB:T9=base.I64_div_s(base.I64_extend32_s(yE)*bI,int64(-200))
cU=T9+bI
goto a1
oA:yE=yC
goto oB
eJ:yH=yF
goto eK
eL:yI=base.I64_div_s(base.I64_extend_i32_s(cq)*base.I64_extend_i32_u(tV),int64(100))
if cU<yI{goto oC
}
yJ=yI
oD:ly=yJ
goto eM
oC:yJ=cU
goto oD
eN:yL=yK
goto eO
eP:tX=jo
goto eQ
eS:z5=z3
goto eT
eU:yO=yM
goto eV
eW:js=0
goto a5
eX:js=1
goto a5
a9:up= *_i32(a,uint32(b)+uint32(_consts[14]))
if up!=1{goto oE
}
oF:Op= *_i32(a,uint32(b)+uint32(_consts[112]))
if Op!=0{goto oG
}
Oq= *_i32(a,uint32(b)+uint32(_consts[280]))
uq=Oq
oH: *_i32(a,uint32(b)+uint32(_consts[281]))=base.B2i32(uq==0)
ur=up
goto fd
eY:jv=0
goto a8
eZ:jv=1
goto a8
e0:t7= *_i32(a,uint32(y)+112)
if jw<t7{goto oI
}
t8=t7
oJ:bw=t8
goto e1
oI:t8=jw
goto oJ
e3:NO=int32(*_u8(a,uint32(b)+uint32(_consts[114])))
uc=base.B2i32(NO==0)
goto e4
fb:jx= *_i32(a,uint32(b)+uint32(_consts[45]))
if jx<=2{goto oK
}
eF=15
oL: *_i32(a,uint32(y))=eF
N3= *_i32(a,uint32(b)+uint32(_consts[234]))
if N3==0{cr=eF
goto cp
}
uj=100
N4= *_i32(a,uint32(b)+uint32(_consts[235]))
uk=(uj-N4)*eF
jy=base.I32_div_s(uk,uj)
*_i32(a,uint32(y))=jy
if 198<uint32(uk+99){cr=jy
goto cp
}
*_i32(a,uint32(y)+104)=0
cr=jy
cp:ul=0
*_i32(a,uint32(y)+20)=ul
*_i32(a,uint32(y)+8)=60
if t5!=1{goto oM
}
um=ul
un=10
oN: *_i32(a,uint32(y)+88)=un
N7=32
*_u16(a,uint32(y)+64)=uint16(N7)
*_i32(a,uint32(y)+116)=um
if 0<cr{goto oO
}
VA= *_f64(a,uint32(y)+80)
cV=base.F64_add(VA,float64(2.25))
ay: *_f64(a,uint32(y)+72)=cV
fM=cV
cq:Oc= *_i32(a,uint32(b)+uint32(_consts[21]))
Od= *_i32(a,uint32(b)+uint32(_consts[20]))
if 101376<Oc*Od{goto az
}
if 2<=jx{goto oP
}
Of= *_i32(a,uint32(b)+uint32(_consts[92]))
if Of<=2999{goto oQ
}
*_i32(a,uint32(y)+8)=50
Aa=float64(2)
if base.F64_gt(fM,Aa)!=0{goto oR
}
Ab=Aa
oS: *_f64(a,uint32(y)+72)=Ab
az:Oh= *_i32(a,uint32(b)+uint32(_consts[88]))
if Oh!=0{jA=cr
goto cr
}
jz=10
*_i32(a,uint32(y)+88)=jz
*_i64(a,uint32(y)+72)=4609434218613702656
*_i32(a,uint32(y))=jz
Oi=int32(*_u8(a,uint32(b)+uint32(_consts[271])))
if Oi!=1{jA=jz
goto cr
}
*_i64(a,uint32(y)+72)=4607182418800017408
uo=0
*_i32(a,uint32(y))=uo
jA=uo
cr:Oj= *_i32(a,uint32(b)+uint32(_consts[244]))
if Oj!=0{goto oT
}
oU:goto fc
e5:NQ= *_i32(a,uint32(b)+uint32(_consts[280]))
if NQ==0{goto d
}
goto e6
e7:uh=ug
goto e8
e9:NZ= *_i32(a,uint32(b)+uint32(_consts[44]))
N0= *_i32(a,uint32(NZ+ud*13568)+uint32(_consts[251]))
if N0!=0{goto d
}
goto fa
oK:N2= *_i32(a,uint32(y)+4)
eF=N2+10
goto oL
oM:N5= *_i32(a,uint32(b)+uint32(_consts[165]))
N6=int32(*_u8(a,uint32(N5)+28))
um=base.B2i32(N6==12)
un=15
goto oN
oO:if t6==0{goto oV
}
Vz= *_f64(a,uint32(y)+80)
z7=float64(0.75)
N9=base.I32_div_s(bw,int32(10))
z8=base.F64_mul(base.F64_convert_i32_s(N9),float64(0.1))
if base.F64_gt(z8,z7)!=0{goto oW
}
z9=z8
oX:fL=base.F64_sub(base.F64_add(Vz,float64(3)),z9)
*_f64(a,uint32(y)+72)=fL
if 9<bw{fM=fL
goto cq
}
Oa= *_i32(a,uint32(b)+uint32(_consts[282]))
if 0<=Oa{goto oY
}
oZ:cV=base.F64_add(fL,float64(-0.25))
goto ay
oV:z6= *_f64(a,uint32(y)+80)
N8=base.I32_div_u_s(int32(100),cr)
if bw<jx*N8<<2{cV=base.F64_add(z6,float64(3))
goto ay
}
cV=base.F64_add(z6,float64(2.25))
goto ay
oW:z9=z7
goto oX
oY:Ob= *_i32(a,uint32(b)+uint32(_consts[283]))
if 0<=Ob{fM=fL
goto cq
}
goto oZ
oP: *_i32(a,uint32(y)+88)=13
Oe=32
*_u16(a,uint32(y)+64)=uint16(Oe)
goto az
oQ: *_i32(a,uint32(y)+88)=13
Og=16
*_u16(a,uint32(y)+64)=uint16(Og)
goto az
oR:Ab=fM
goto oS
oT: *_i32(a,uint32(y)+32)=0
Ok= *_i32(a,uint32(b)+uint32(_consts[25]))
Ol= *_i32(a,uint32(b)+uint32(_consts[26]))
Om=base.I32_div_s(Ok*(Ol*jA),int32(100))
*_i32(a,uint32(y)+28)=Om
goto oU
oE:Oo=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if Oo!=1{goto fe
}
goto oF
oG:uq=1
goto oH
ff:Ot=3
*_u8(a,uint32(d)+112)=uint8(Ot)
goto fg
fh:Ov=0
*_u8(a,uint32(b)+uint32(_consts[119]))=uint8(Ov)
Ow=int32(*_u8(a,uint32(b)+uint32(_consts[220])))
*_u8(a,uint32(b)+uint32(_consts[10]))=uint8(Ow)
goto fi
fj:ut=Oy
goto fk
fr:OK=0
*_u8(a,uint32(P)+2)=uint8(OK)
OL=256
*_u16(a,uint32(P))=uint16(OL)
goto e
fq:uz=0
*_u8(a,uint32(P)+2)=uint8(uz)
*_u16(a,uint32(P))=uint16(uz)
*_i32(a,uint32(b)+uint32(_consts[113]))=1
goto e
fo:if uu==0{goto o0
}
OI=1
*_u8(a,uint32(P)+2)=uint8(OI)
OJ=0
*_u16(a,uint32(P))=uint16(OJ)
goto e
fp:ux=1
*_u8(a,uint32(P))=uint8(ux)
*_i32(a,uint32(b)+uint32(_consts[113]))=ux
uy=base.B2i32(uu==0)
*_u8(a,uint32(P)+2)=uint8(uy)
*_u8(a,uint32(P)+1)=uint8(uy)
goto e
fn:OE=0
*_u8(a,uint32(P)+2)=uint8(OE)
OF=1
*_u16(a,uint32(P))=uint16(OF)
goto e
fm:uw=0
*_u8(a,uint32(P)+2)=uint8(uw)
*_u16(a,uint32(P))=uint16(uw)
goto e
fl:OC=1
*_u8(a,uint32(P)+2)=uint8(OC)
OD=257
*_u16(a,uint32(P))=uint16(OD)
goto e
o0:OG=1
*_u8(a,uint32(P)+2)=uint8(OG)
OH=257
*_u16(a,uint32(P))=uint16(OH)
goto e
fs:OR=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
OS=2
*_u8(a,uint32(jB+OR))=uint8(OS)
OT=int32(*_u8(a,uint32(b)+uint32(_consts[122])))
if OT!=0{goto ft
}
goto bd
fu:OZ=1
*_u8(a,uint32(P)+2)=uint8(OZ)
O0=257
*_u16(a,uint32(P))=uint16(O0)
goto fv
z: *_i64(a,uint32(b)+uint32(_consts[284]))=0
Uc= *_i64(a,uint32(b)+uint32(_consts[285]))
*_i64(a,uint32(d)+168)=Uc
Ud= *_i64(a,uint32(b)+uint32(_consts[286]))
*_i64(a,uint32(d)+160)=Ud
Ue= *_i64(a,uint32(b)+uint32(_consts[287]))
*_i64(a,uint32(d)+152)=Ue
Uf= *_i64(a,uint32(b)+uint32(_consts[288]))
*_i64(a,uint32(d)+144)=Uf
P0= *_i32(a,uint32(d)+132)
if P0==0{goto o1
}
o2:P2= *_i32(a,uint32(b)+uint32(_consts[14]))
if P2==1{goto aA
}
P3=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if P3==1{goto aA
}
P4=int32(*_u8(a,uint32(d)+112))
if P4&-3!=0{goto aA
}
Fn29066(m,b,b+244184)
a=m.M
P5=m.ExcPending
if P5!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
aA:P6= *_i32(a,uint32(b)+uint32(_consts[14]))
if P6!=0{goto o3
}
P7= *_i32(a,uint32(b))
P8= *_i32(a,uint32(P7)+uint32(_consts[15]))
if P8==0{goto o4
}
P9=int32(*_u8(a,uint32(b)+uint32(_consts[16])))
jY=base.B2i32(P9==1)
cs:if jY==0{goto aB
}
Qa=int32(*_u8(a,uint32(b)+uint32(_consts[16])))
if Qa!=1{goto aB
}
Qb= *_i32(a,uint32(b)+uint32(_consts[17]))
if Qb!=0{goto aB
}
Qc=Fn29071(m,b,ie,ig,d+184,d+108,d+104)
a=m.M
Qd=m.ExcPending
if Qd!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
if Qc!=0{goto G
}
aC:cJ=0
So= *_i32(a,uint32(b))
Sp= *_i32(a,uint32(So)+uint32(_consts[289]))
if Sp==cJ{cK=cJ
goto L
}
Sq= *_i32(a,uint32(b)+uint32(_consts[14]))
if Sq==1{cK=cJ
goto L
}
Sr=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if Sr==1{cK=cJ
goto L
}
Ss= *_i32(a,uint32(b)+uint32(_consts[290]))
if Ss==0{cK=cJ
goto L
}
St=int32(*_u8(a,uint32(b)+uint32(_consts[6])))
cK=St^1
L:if cK==0{goto ct
}
Su= *_i32(a,uint32(b)+uint32(_consts[291]))
if Su==0{goto ct
}
*_i32(a,uint32(b)+uint32(_consts[292]))=b+261228
ct:Sv= *_i32(a,uint32(b)+uint32(_consts[14]))
if Sv==1{goto aD
}
Sw=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if Sw==1{goto aD
}
fl=int32(*_u8(a,uint32(b)+uint32(_consts[110])))
Sx= *_i32(a,uint32(b)+uint32(_consts[293]))
if Sx==0{goto cu
}
Sy=int32(*_u8(a,uint32(b)+uint32(_consts[294])))
if fl&255!=0{goto o5
}
wQ=0
o6:if wQ!=0{goto cu
}
Sz= *_i32(a,uint32(z))
cL=Sz& -16
o7: *_i32(a,uint32(z))=cL
if fl&253!=0{goto o8
}
wT=cL
o9:wU=wT
wV=16
pa:wW=wV|wU
*_i32(a,uint32(z))=wW
wX=wW
pb:SE=int32(*_u8(a,uint32(b)+uint32(_consts[294])))
if SE!=1{goto aD
}
*_i32(a,uint32(z))=wX|64
aD:wY= *_i32(a,uint32(d)+104)
*_i32(a,uint32(E))=wY
aK=0
if wY==aK{S=b
U=F
V=aK
W=d
X=z
Q=G
R=H
Y=E
Z=I
aa=J
ab=K
goto b
}
kI= *_i32(a,uint32(b))
SF= *_i32(a,uint32(kI)+uint32(_consts[79]))
if SF!=0{goto pc
}
cM=0
SH=int32(*_u8(a,uint32(b)+uint32(_consts[80])))
if SH!=1{bB=cM
goto s
}
SI=int32(*_u8(a,uint32(b)+uint32(_consts[122])))
if SI!=0{bB=cM
goto s
}
SJ=int32(*_u8(a,uint32(b)+uint32(_consts[214])))
if SJ!=0{bB=cM
goto s
}
SK=int32(*_u8(a,uint32(b)+uint32(_consts[123])))
if SK!=0{bB=cM
goto s
}
SL=int32(*_u8(a,uint32(b)+uint32(_consts[124])))
if SL!=0{bB=cM
goto s
}
SM=int32(*_u8(a,uint32(b)+uint32(_consts[213])))
bB=SM^1
s:wZ=bB
pd: *_i32(a,uint32(b)+uint32(_consts[295]))=wZ
SN= *_i32(a,uint32(kI)+uint32(_consts[4]))
if SN==0{goto pe
}
pf:SP= *_i32(a,uint32(b)+uint32(_consts[46]))
SQ= *_i32(a,uint32(b)+uint32(_consts[62]))
if SP!=SQ-1{S=b
U=F
V=aK
W=d
X=z
Q=G
R=H
Y=E
Z=I
aa=J
ab=K
goto b
}
SR= *_i32(a,uint32(b)+uint32(_consts[43]))
if SR!=0{S=b
U=F
V=aK
W=d
X=z
Q=G
R=H
Y=E
Z=I
aa=J
ab=K
goto b
}
aL= *_i32(a,uint32(b)+uint32(_consts[296]))
SS= *_i32(a,uint32(aL))
ST= *_i32(a,uint32(b)+uint32(_consts[297]))
if SS!=ST{S=b
U=F
V=aK
W=d
X=z
Q=G
R=H
Y=E
Z=I
aa=J
ab=K
goto b
}
SU= *_i32(a,uint32(aL)+8)
SV= *_i32(a,uint32(b)+uint32(_consts[298]))
if SU!=SV{S=b
U=F
V=aK
W=d
X=z
Q=G
R=H
Y=E
Z=I
aa=J
ab=K
goto b
}
fm= *_i32(a,uint32(aL+24))
kJ= *_i32(a,uint32(aL+16))
w0= *_i32(a,uint32(b)+uint32(_consts[299]))
w1= *_i32(a,uint32(aL)+40)
SW=int32(*_u8(a,uint32(aL)+140))
if SW&8==0{goto pg
}
w4=0
if w4<fm{goto ph
}
w5=w4
pi:kN=1
w6=kJ<<(uint(kN)%32)
kO=w5
kP=w0<<(uint(kN)%32)
kQ=w1<<(uint(kN)%32)
pj:if kO==0{goto cv
}
if w6!=0{goto pk
}
pl:kR=1
SZ= *_i32(a,uint32(b)+uint32(_consts[300]))
S0= *_i32(a,uint32(aL)+32)
kO=kO-kR
kP=kP+SZ<<(uint(kR)%32)
kQ=kQ+S0<<(uint(kR)%32)
goto pj
be:O9= *_i32(a,uint32(b)+uint32(_consts[102]))
uG=aW+506
Pa=int32(*_u8(a,uint32(uG+eH)))
jJ=O9+Pa
Pb= *_i32(a,uint32(aW+eH<<2)+uint32(_consts[64]))
if Pb!=0{goto M
}
Pc=int32(*_u8(a,uint32(b)+uint32(_consts[80])))
if Pc==0{goto pm
}
Pe= *_i32(a,uint32(jC)+uint32(_consts[79]))
if Pe==0{goto pn
}
po:cu=0
pp:if cu==28{goto M
}
Pj= *_i32(a,uint32(cu+(jC+80264)))
*_i32(a,uint32(cu+(b+243964)))=Pj
cu=cu+4
goto pp
fw:base.MemoryFill(m,d,int32(255),int32(64))
goto be
fy:ct= *_i32(a,uint32(b+244140+cs<<2))
if ct==0{goto pq
}
O5= *_i32(a,uint32(ct))
if O5<2{goto cw
}
jG=jF
jH=jE
jI=jD
pr:if jG==0{goto cw
}
O6= *_i32(a,uint32(jI))
if ct==O6{goto ps
}
pt:jG=jG-1
jH=jH+8
jI=jI+4
goto pr
cx: *_i32(a,uint32(eI))=uE
goto fz
pq:uD= -1
*_i32(a,uint32(eI)+4)=uD
uE=uD
goto cx
cw:O7= *_i32(a,uint32(ct)+36)
*_i32(a,uint32(eI)+4)=O7
O8= *_i32(a,uint32(ct)+68)
uE=O8
goto cx
ps: *_i64(a,uint32(jH))= -1
goto pt
M:uH=b+244140
jL=0
jM=d- -64
eL= -7
pu:if eL!=0{goto pv
}
if jL&1==0{goto pw
}
px:jN=0
Pm=Fn27568(m,b)
a=m.M
if Pm==jN{eM=jN
goto aE
}
Pn= *_i32(a,uint32(b)+uint32(_consts[17]))
if Pn!=0{eM=jN
goto aE
}
uM=1
Po=int32(*_u8(a,uint32(b)+uint32(_consts[16])))
if Po==uM{eM=uM
goto aE
}
Pp= *_i32(a,uint32(b)+uint32(_consts[62]))
eM=base.B2i32(1<Pp)
aE:Pq= *_i32(a,uint32(b)+uint32(_consts[78]))
aJ=1
cw=Pq
py:if aJ!=7{goto pz
}
*_i32(a,uint32(d)+140)=cw
eO=7
bx= *_i32(a,uint32(b))
al=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
Pv=int32(*_u8(a,uint32(bx+al)+uint32(_consts[301])))
if Pv!=0{am=al
aA=eO
goto g
}
Pw=int32(*_u8(a,uint32(d)+112))
switch Pw{case 0,2:am=al
aA=eO
goto g
default:}
Px= *_i32(a,uint32(d)+108)
if Px!=0{am=al
aA=eO
goto g
}
Py=int32(*_u8(a,uint32(b)+uint32(_consts[81])))
if Py!=0{am=al
aA=eO
goto g
}
Pz= *_i32(a,uint32(b)+uint32(_consts[135]))
if Pz!=0{goto pA
}
PC= *_i32(a,uint32(b)+uint32(_consts[302]))
if PC!=0{am=al
aA=0
goto g
}
PD= *_i32(a,uint32(bx)+uint32(_consts[4]))
if PD==0{goto pB
}
pC:PF= *_i32(a,uint32(b)+uint32(_consts[62]))
if PF<=1{goto pD
}
pE:uQ=7
PH= *_i32(a,uint32(b))
PI= *_i32(a,uint32(PH)+uint32(_consts[250]))
if PI!=1{jS=uQ
goto aF
}
PJ= *_i32(a,uint32(b)+uint32(_consts[288]))
uR=b+PJ<<2
PK= *_i32(a,uint32(uR)+uint32(_consts[303]))
PL= *_i32(a,uint32(b)+uint32(_consts[46]))
if PK!=PL{jS=uQ
goto aF
}
uS= *_i32(a,uint32(uR)+uint32(_consts[304]))
PM= *_i32(a,uint32(b)+uint32(_consts[43]))
if PM<=uS{goto pF
}
uT=0
pG:if uS!=0{goto pH
}
uU=0
pI:cx=uU
N:PP=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
am=PP
aA=cx
g: *_i32(a,uint32(d)+116)=aA
PT=int32(*_u8(a,uint32(am+uG)))
*_i32(a,uint32(d)+120)=PT
PU=int32(*_u8(a,uint32(b)+uint32(_consts[305])))
if PU==0{goto pJ
}
PW= *_i32(a,uint32(b)+uint32(_consts[306]))
jW=int32(1)<<(uint(PW)%32)
pK:uZ= -1
*_i32(a,uint32(d)+136)=uZ
PX=int32(*_u8(a,uint32(am+aW)+uint32(_consts[301])))
*_i32(a,uint32(d)+128)=jW
u0=0
if PX!=0{goto pL
}
u1=jW
pM: *_i32(a,uint32(d)+128)=u1
PY= *_i32(a,uint32(d)+132)
if PY==0{goto z
}
eR=u0
eS=uZ
jX=uH
pN:if eR!=8{goto pO
}
*_i32(a,uint32(d)+136)=eS
goto z
pm:Fn28606(m,d,jJ,b,eH,1,b+243964)
a=m.M
Pd=m.ExcPending
if Pd!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
goto M
pn:eJ=0
Pf=Fn28601(m,b)
a=m.M
if Pf==eJ{eK=eJ
goto aG
}
jK= *_i32(a,uint32(b))
Pg= *_i32(a,uint32(jK)+uint32(_consts[264]))
if Pg!=1{eK=eJ
goto aG
}
Ph= *_i32(a,uint32(jK)+uint32(_consts[265]))
if Ph!=1{eK=eJ
goto aG
}
Pi= *_i32(a,uint32(jK)+uint32(_consts[79]))
eK=base.B2i32(Pi==0)
aG:if eK==0{goto M
}
goto po
pv:uI=0
uJ=int32(*_u8(a,uint32(eL)+uint32(_consts[307])))
if 7<uint32((uJ-1)&255){cv=uI
goto cy
}
uK= *_i32(a,uint32(b+243960+uJ<<2))
if uK== -1{cv=uI
goto cy
}
Pk= *_i32(a,uint32(uH+uK<<2))
cv=Pk
cy:if cv!=0{goto pP
}
uL=0
pQ: *_i32(a,uint32(jM))=uL
jL=base.B2i32(cv!=0)|jL
jM=jM+4
eL=eL+1
goto pu
pP:uL=cv+1228
goto pQ
pw:Pl=int32(*_u8(a,uint32(d)+112))
if Pl&253==1{goto G
}
goto px
pz:if eM==0{jO=aJ
goto cz
}
if aJ!=3{jO=aJ
goto cz
}
uN= *_i32(a,uint32(b)+uint32(_consts[308]))
jO=uN|uN>>31+1
cz:Pr= *_i32(a,uint32(d- -64+aJ<<2))
eN=0
jP=d- -64
pR:if eN!=jO{goto pS
}
uP=cw
pT:aJ=aJ+1
cw=uP
goto py
cA:eN=eN+1
jP=jP+4
goto pR
pS:Ps= *_i32(a,uint32(jP))
if Pr!=Ps{goto cA
}
Pt=int32(*_i8(a,uint32(eN)+uint32(_consts[309])))
uO=1
if int32(uint32(cw)>>(uint(Pt-uO)%32))&uO==0{goto cA
}
Pu=int32(*_u8(a,uint32(aJ)+uint32(_consts[309])))
uP=cw&base.I32_rotl(int32(-2),Pu-1)
goto pT
pA:PA= *_i32(a,uint32(bx+al<<2)+uint32(_consts[310]))
jQ=b+243964
eP=0
pU:if eP==7{goto pV
}
PB= *_i32(a,uint32(jQ))
if PB==PA{am=al
aA=eP
goto g
}
jQ=jQ+4
eP=eP+1
goto pU
pV:am=al
aA=7
goto g
pW:jT=7
uW= *_i32(a,uint32(bx+al<<2)+1008)
if uint32(uW)<=uint32(jT){goto pX
}
uX=jT
pY:PR= *_i32(a,uint32(bx+uX<<2)+uint32(_consts[311]))
jU=1
eQ=0
jV=jT
pZ:if eQ==28{am=al
aA=jV
goto g
}
PS= *_i32(a,uint32(b+243964+eQ))
if PS==PR{goto p0
}
uY=jV
p1:jU=jU+1
eQ=eQ+4
jV=uY
goto pZ
pB:PE= *_i32(a,uint32(bx)+uint32(_consts[79]))
if PE==0{goto pW
}
goto pC
aF:cx=jS
goto N
p2:PN= *_i32(a,uint32(b))
PO= *_i32(a,uint32(PN)+uint32(_consts[79]))
if PO==0{cx=7
goto N
}
jR= *_i32(a,uint32(b)+uint32(_consts[78]))
if jR&1!=0{cx=0
goto N
}
if jR&8!=0{cx=3
goto N
}
if jR&64!=0{goto p3
}
uV=7
p4:jS=uV
goto aF
pD:PG= *_i32(a,uint32(b)+uint32(_consts[45]))
if PG<2{goto p2
}
goto pE
pF:uT=7
goto pG
pH:uU=uT
goto pI
p3:uV=6
goto p4
pX:PQ=int32(*_u8(a,uint32(uW)+uint32(_consts[312])))
uX=PQ
goto pY
p0:uY=jU-1
goto p1
pJ:PV=Fn28603(m,b,d+108,jq&255,am,jJ,d)
a=m.M
jW=PV
goto pK
pL:u1=u0
goto pM
pO:u2= *_i32(a,uint32(jX))
if u2!=0{goto p5
}
u4=eS
p6:eR=eR+1
eS=u4
jX=jX+4
goto pN
p5:PZ= *_i32(a,uint32(u2)+36)
if PZ==jJ{goto p7
}
u3=eS
p8:u4=u3
goto p6
p7:u3=eR
goto p8
o1:P1=int32(*_u8(a,uint32(b)+uint32(_consts[313])))
*_u8(a,uint32(b)+uint32(_consts[314]))=uint8(P1)
goto o2
aB:eT= *_i32(a,uint32(b))
Qe=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
u5=eT+256+Qe
cy=int32(*_u8(a,uint32(u5)))
u6=6
Qf=int32(*_u8(a,uint32(u5+250)))
jZ=base.B2i32(cy==u6)&base.B2i32(uint32(u6)<uint32(Qf))
Qg= *_i32(a,uint32(b)+uint32(_consts[147]))
if Qg<=0{goto p9
}
Qh= *_i32(a,uint32(b)+uint32(_consts[17]))
u7=base.B2i32(1<Qh)
qa:if u7==0{j0=1
goto cB
}
u8=1
Qi= *_i32(a,uint32(b)+uint32(_consts[14]))
if Qi==u8{j0=u8
goto cB
}
Qj=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
j0=base.B2i32(Qj==1)
cB:if jZ!=0{goto cC
}
switch cy{case 0,3:goto cC
default:aB=1
}
i:QG=int32(*_u8(a,uint32(d)+112))
*_u8(a,uint32(b)+uint32(_consts[110]))=uint8(QG)
kr= *_i32(a,uint32(d)+184)
QH= *_i32(a,uint32(b)+uint32(_consts[20]))
QI= *_i32(a,uint32(b)+uint32(_consts[21]))
Fn29069(m,b,QH,QI)
a=m.M
QJ=m.ExcPending
if QJ!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
if aB!=0{goto aH
}
ks=0
*_i32(a,uint32(d)+64)=ks
*_i32(a,uint32(d)+204)=ks
QK= *_i32(a,uint32(b)+uint32(_consts[31]))
QL= *_i32(a,uint32(b)+uint32(_consts[32]))
QM=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
QN=Fn29495(m,b,QK,QL,QM,d+204,d- -64)
a=m.M
QO=m.ExcPending
if QO!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
switch cy{case 0,3:goto qb
default:}
cD:if jZ!=0{goto qc
}
qd:a3= *_i32(a,uint32(kr)+144)
if a3==0{goto aH
}
bA= *_i32(a,uint32(d)+184)
fe= -1
if bA==0{cE=fe
goto O
}
if a3==0{cE=fe
goto O
}
Rw= *_i32(a,uint32(a3)+4)
if Rw==0{cE=fe
goto O
}
Rx= *_i32(a,uint32(bA)+144)
if a3!=Rx{goto qe
}
qf:cE=0
O:wx=cE
qg:if wx==0{goto aH
}
RH= *_i32(a,uint32(b)+uint32(_consts[41]))
Fn26098(m,RH,2,8933055,0)
a=m.M
RI=m.ExcPending
if RI!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
aH:RJ= *_i32(a,uint32(d)+124)
*_i32(a,uint32(b)+uint32(_consts[290]))=RJ
RK=int32(*_u8(a,uint32(d)+112))
kG=cy&254
if kG!=2{goto qh
}
wy=0
qi:if wy==0{goto qj
}
qk:RT=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
if RT!=0{goto t
}
RU= *_i32(a,uint32(b)+uint32(_consts[14]))
if RU==1{goto t
}
RV=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if RV==1{goto t
}
RW= *_i32(a,uint32(b)+uint32(_consts[17]))
if 2<=RW{goto ql
}
wG=0
qm:RY= *_i32(a,uint32(eT)+uint32(_consts[128]))
if RY<=105{goto qn
}
cG=0
qo:RZ=int32(*_u8(a,uint32(d)+112))
if RZ==0{fh=cG
goto aI
}
R0= *_i32(a,uint32(b)+uint32(_consts[132]))
if R0!=0{goto qp
}
wI=base.B2i32(kG==2)
qq:if cG==0{fh=cG
goto aI
}
if wI!=0{fh=cG
goto aI
}
R2= *_i32(a,uint32(b)+uint32(_consts[135]))
if R2==0{goto cE
}
R3=int32(*_u8(a,uint32(b)+uint32(_consts[136])))
fh=base.B2i32(R3==1)
aI:if fh==0{goto cE
}
R4= *_i32(a,uint32(rd))
if R4!=0{goto t
}
Fn29709(m,b,d+108)
a=m.M
R5=m.ExcPending
if R5!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
R6=Fn29711(m,b,0,d+108)
a=m.M
R7=m.ExcPending
if R7!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
t:wN=Fn29071(m,b,ie,ig,d+184,d+108,d+104)
a=m.M
Sc=m.ExcPending
if Sc!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
wO=0
if aB|base.B2i32(wN!=wO)==wO{goto qr
}
if wN!=0{goto G
}
goto aC
o3:jY=0
goto cs
o4:jY=1
goto cs
p9:u7=0
goto qa
cC:cz=1
if j0!=0{aB=cz
goto i
}
Qk=int32(*_u8(a,uint32(d)+112))
if Qk==0{goto qs
}
if jZ!=0{goto qt
}
qu:aB=0
goto i
qt:QF= *_i32(a,uint32(b)+uint32(_consts[315]))
aB=base.B2i32(QF==0)
goto i
qs:Ql= *_i32(a,uint32(b)+uint32(_consts[125]))
if Ql==0{aB=cz
goto i
}
Qm= *_i32(a,uint32(d)+132)
if Qm!=0{aB=cz
goto i
}
Qn= *_i32(a,uint32(b)+uint32(_consts[112]))
if Qn==0{goto qv
}
qw: *_i64(a,uint32(d))=0
cA= *_i32(a,uint32(d)+184)
u9=0
Qp= *_i32(a,uint32(b)+uint32(_consts[165]))
Qq= *_i32(a,uint32(Qp)+72)
va=50
j1=d
j2=cA+40
eU=u9
qx:if eU<=u9{goto qy
}
VB= *_f64(a,uint32(d))
if base.F64_gt(VB,float64(0))==0{aB=cz
goto i
}
Fn27012(m,ae+9792)
a=m.M
e4= *_i32(a,uint32(ae)+216)
vX= *_i32(a,uint32(e4)+80)
if vX!=0{goto qz
}
vZ=e4
qA:Fn27024(m,vZ+1404)
a=m.M
QB= *_i32(a,uint32(ae)+216)
v0=0
*_u16(a,uint32(QB)+1412)=uint16(v0)
QC=257
*_u16(a,uint32(ae)+uint32(_consts[316]))=uint16(QC)
Fn27024(m,ae+13846)
a=m.M
*_u16(a,uint32(ae)+uint32(_consts[317]))=uint16(v0)
Fn27018(m,ae)
a=m.M
QD= *_i32(a,uint32(ae)+uint32(_consts[318]))
Fn27023(m,QD)
a=m.M
Fn27022(m,ae)
a=m.M
QE= *_i32(a,uint32(ae)+uint32(_consts[318]))
*_i32(a,uint32(QE)+uint32(_consts[319]))=1
Fn27026(m,ae)
a=m.M
goto qu
qv:Qo= *_i32(a,uint32(b)+uint32(_consts[280]))
if Qo==0{aB=cz
goto i
}
goto qw
qy:j3=base.B2i32(eU!=0)<<2
j4= *_i32(a,uint32(cA+32+j3))
vb= *_i32(a,uint32(j3+(cA+16)))
eV= *_i32(a,uint32(j3+(cA+24)))
vc= *_i32(a,uint32(j2))
Qr=int32(*_u8(a,uint32(cA)+140))
if Qr&8!=0{goto qB
}
Qv=m.G0
ar=Qv-48
kg=1
vA=vb-kg
if vA<=kg{goto qC
}
vB=vA
qD:vC=2
if eV<=vC{goto qE
}
vD=eV
qF:vE=1
e1=0
kh=vc
lA=0
ki=vE
qG:if ki!=vD-vE{goto qH
}
if 16<=e1{goto qI
}
Ad=float64(-1)
qJ:Ae=Ad
qK: *_f64(a,uint32(j1))=Ae
j1=j1+8
j2=j2+4
eU=eU+1
goto qx
qB:eW=1
Qs=m.G0
aq=Qs-48
vd=vb-eW
if vd<=eW{goto qL
}
ve=vd
qM:vf=j4<<1
vg=2
if eV<=vg{goto qN
}
vh=eV
qO:eX=1
j5=Qq-8
vi=eX<<(uint(j5)%32)>>(uint(eX)%32)
eY=0
lz=0
j6=eX
j7=vc<<(uint(eW)%32)
qP:if j6!=vh-eX{goto qQ
}
if 16<=eY{goto qR
}
Ac=float64(-1)
qS:Ae=Ac
goto qK
qL:ve=eW
goto qM
qN:vh=vg
goto qO
qQ:eZ=eY
j8=1
j9=j7
fA=lz
qT:if j8==ve{goto qU
}
ka=aq
kb=j9
kc= -1
qV:if kc!=2{goto qW
}
vj= *_i32(a,uint32(aq))
kd= *_i32(a,uint32(aq)+24)
vk= *_i32(a,uint32(aq)+8)
ke= *_i32(a,uint32(aq)+32)
vl= *_i32(a,uint32(aq)+12)
vm= *_i32(a,uint32(aq)+20)
vn=1
vo=vj+kd-(vk+ke)+(vl-vm)<<(uint(vn)%32)
vp=31
vq=vo>>(uint(vp)%32)
vr=vj+vk
vs= *_i32(a,uint32(aq)+4)
vt= *_i32(a,uint32(aq)+28)
vu=vr-(kd+ke)+(vs-vt)<<(uint(vn)%32)
vv=vu>>(uint(vp)%32)
if(vo^vq-vq+vi+(vu^vv-vv))>>(uint(j5)%32)<va{goto qX
}
vz=eZ
yP=fA
qY:eZ=vz
j8=j8+1
j9=j9+2
fA=yP
goto qT
qU:eY=eZ
lz=fA
j6=j6+1
j7=j7+vf
goto qP
qW:e0=0
kf=ka
qZ:if e0!=6{goto q0
}
ka=ka+12
kb=kb+vf
kc=kc+1
goto qV
qX:vw=1
Qt= *_i32(a,uint32(aq)+16)
vx=kd+vr+ke-(vl+vm+vs+vt)<<(uint(vw)%32)+Qt<<2
vy=vx>>31
vz=eZ+vw
yP=fA+base.I64_extend_i32_s((vx^vy-vy+vi)>>(uint(j5)%32))
goto qY
q0:Qu=int32(*_u16(a,uint32(e0+kb)))
*_i32(a,uint32(kf))=Qu
e0=e0+2
kf=kf+4
goto qZ
qR:Ac=base.F64_mul(base.F64_div(base.F64_convert_i64_s(lz),base.F64_convert_i32_u(eY*6)),float64(1.25331413732))
goto qS
qC:vB=kg
goto qD
qE:vD=vC
goto qF
qH:kj=kh
e2=e1
fB=lA
kk=1
q1:if kk==vB{goto q2
}
kl=ar
km=kj
kn= -1
q3:if kn!=2{goto q4
}
vF= *_i32(a,uint32(ar)+8)
vG= *_i32(a,uint32(ar))
vH=vF+vG
ko= *_i32(a,uint32(ar)+24)
kp= *_i32(a,uint32(ar)+32)
vI= *_i32(a,uint32(ar)+4)
vJ= *_i32(a,uint32(ar)+28)
vK=1
vL=vH-(ko+kp)+(vI-vJ)<<(uint(vK)%32)
vM=31
vN=vL>>(uint(vM)%32)
vO= *_i32(a,uint32(ar)+12)
vP= *_i32(a,uint32(ar)+20)
vQ=ko+vG-(kp+vF)+(vO-vP)<<(uint(vK)%32)
vR=vQ>>(uint(vM)%32)
if vL^vN-vN+(vQ^vR-vR)<va{goto q5
}
vV=e2
yQ=fB
q6:vW=1
kj=kj+vW
e2=vV
fB=yQ
kk=kk+vW
goto q1
q2:e1=e2
kh=kh+j4
lA=fB
ki=ki+1
goto qG
q4:e3=0
kq=kl
q7:if e3!=3{goto q8
}
kl=kl+12
km=km+j4
kn=kn+1
goto q3
q5:vS=1
Qw= *_i32(a,uint32(ar)+16)
vT=ko+vH+kp-(vP+vO+vI+vJ)<<(uint(vS)%32)+Qw<<2
vU=vT>>31
vV=e2+vS
yQ=fB+base.I64_extend_i32_u(vT^vU-vU)
goto q6
q8:Qx=int32(*_u8(a,uint32(e3+km)))
*_i32(a,uint32(kq))=Qx
e3=e3+1
kq=kq+4
goto q7
qI:Ad=base.F64_mul(base.F64_div(base.F64_convert_i64_s(lA),base.F64_convert_i32_u(e1*6)),float64(1.25331413732))
goto qJ
qz:Qy= *_i32(a,uint32(e4)+260)
Qz= *_i32(a,uint32(e4)+256)
vY=Qy*Qz
if vY!=0{goto q9
}
ra:QA= *_i32(a,uint32(ae)+216)
vZ=QA
goto qA
q9:base.MemoryFill(m,vX,int32(0),vY)
goto ra
qb:e5= *_i32(a,uint32(b))
QP=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
kt=0
QQ= *_i32(a,uint32(e5)+uint32(_consts[320]))
if QQ==kt{goto rb
}
e6=kt
e7=e5+49800
e8=448
ku=e5+49308
rc:if e8==480{cB=e6
goto cF
}
QR= *_i32(a,uint32(e7))
if QR==0{kv=e6
goto cG
}
QS= *_i32(a,uint32(e7-16))
if QS!=QP{kv=e6
goto cG
}
v1=e5+49304+e8
Ug= *_i64(a,uint32(v1)+8)
*_i64(a,uint32(d)+8)=Ug
Uh= *_i64(a,uint32(v1))
*_i64(a,uint32(d))=Uh
kv=ku
cG:e6=kv
e7=e7+4
e8=e8+16
ku=ku+148
goto rc
rd:if cB!=0{goto re
}
v9=ks
rf:Q2=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
Q3=int32(*_u8(a,uint32(eT+Q2)+uint32(_consts[137])))
if Q3==0{goto cD
}
Q4= *_i32(a,uint32(b))
*_i32(a,uint32(Q4)+252)=v9
goto cD
cF:goto rd
rb:cB=kt
goto cF
re: *_i32(a,uint32(d)+184)=cB
QT= *_i32(a,uint32(b)+uint32(_consts[165]))
QU= *_i32(a,uint32(QT)+72)
QV=int32(*_u8(a,uint32(b)+uint32(_consts[321])))
v2=1
if QV==0{e9=v2
goto cH
}
Ui= *_i64(a,uint32(d)+8)
Uj= *_i64(a,uint32(d))
v3=1
QW= *_i32(a,uint32(cB)+16)
v4=63
v5=64
QX=base.I32_div_s(QW+v4,v5)
QY= *_i32(a,uint32(cB)+24)
QZ=base.I32_div_s(QY+v4,v5)
v6=QX*QZ
if v6<=v3{goto rg
}
v7=v6
rh:Af=base.F32_convert_i32_u(v7)
fN=base.F32_div(base.F32_convert_i64_s(Uj),Af)
Q0=Fn27029(m,QN,0,QU)
a=m.M
Ag=base.F32_convert_i32_s(Q0)
if base.F32_lt(fN,base.F32_mul(base.F32_mul(Ag,float32(0.7)),Ag))!=0{goto ri
}
rj:e9=0
cH:if e9!=0{goto rk
}
v8=0
rl: *_i32(a,uint32(b)+uint32(_consts[5]))=v8
v9=e9
goto rf
rg:v7=v3
goto rh
ri:if base.F64_lt(base.F64_promote_f32(base.F32_sqrt(base.F32_sub(base.F32_div(base.F32_convert_i64_s(Ui),Af),base.F32_mul(fN,fN)))),base.F64_mul(base.F64_promote_f32(fN),float64(1.2)))!=0{e9=v2
goto cH
}
goto rj
rk:Q1= *_i32(a,uint32(b)+uint32(_consts[5]))
v8=Q1|1
goto rl
qc:Q5= *_i32(a,uint32(b))
Q6= *_i32(a,uint32(b)+uint32(_consts[31]))
Q7= *_i32(a,uint32(b)+uint32(_consts[32]))
kw= *_i32(a,uint32(b)+uint32(_consts[165]))
Q8= *_i32(a,uint32(kw)+96)
Q9= *_i32(a,uint32(kw)+100)
Ra=int32(*_u8(a,uint32(kw)+76))
Rb= *_i32(a,uint32(b)+uint32(_consts[322]))
Rc= *_i32(a,uint32(b)+uint32(_consts[323]))
fa=0
Rd=int32(*_u8(a,uint32(b)+uint32(_consts[324])))
Re=Fn26183(m,Q5+49604,Q6,Q7,Q8,Q9,Ra,Rb,Rc,fa,fa,fa,Rd,fa)
a=m.M
Rf=m.ExcPending
if Rf!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
if Re!=0{goto rm
}
rn:wa=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
Ri=int32(*_u8(a,uint32(eT+wa)+506))
as= *_i32(a,uint32(b))
fb=as+49604
Fn29693(m,b,Ri,wa,d,fb)
a=m.M
Rj=m.ExcPending
if Rj!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
Rk= *_i32(a,uint32(b)+uint32(_consts[165]))
Rl=int32(*_u8(a,uint32(Rk)+77))
if Rl!=0{goto ro
}
kx=3
rp:fc=0
if fc<kx{goto rq
}
ky=fc
rr:wb=as+49636
wc=as+49644
wd=as+49620
we=as+49628
wf=as+49612
wg= *_i32(a,uint32(as)+uint32(_consts[325]))
wh= *_i32(a,uint32(as)+uint32(_consts[326]))
fd= *_i32(a,uint32(as)+uint32(_consts[327]))
Rm=int32(*_u8(a,uint32(as)+uint32(_consts[328])))
if Rm&8!=0{goto rs
}
kB=wc
bz=fc
rt:if bz==ky{goto cI
}
Rr= *_i32(a,uint32(kB))
wo=0
cD=base.B2i32(bz!=wo)<<2
Rs= *_i32(a,uint32(wb+cD))
wp= *_i32(a,uint32(cD+wd))
kC= *_i32(a,uint32(cD+we))
if bz!=0{goto ru
}
wq=wo
rv:wr=fd>>(uint(wq)%32)
if bz!=0{goto rw
}
ws=0
rx:wt=fd>>(uint(ws)%32)
Rt= *_i32(a,uint32(cD+wf))
Ru= *_i32(a,uint32(fb+cD))
Fn26131(m,Rr,Rs,wp,kC,wr,wt,wr+Rt-kC,wt+Ru-wp,0,kC)
a=m.M
kB=kB+4
bz=bz+1
goto rt
rm:Rg= *_i32(a,uint32(b)+uint32(_consts[41]))
Fn26098(m,Rg,2,8864328,0)
a=m.M
Rh=m.ExcPending
if Rh!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
goto rn
ry:Rv= *_i32(a,uint32(b)+uint32(_consts[5]))
*_i32(a,uint32(b)+uint32(_consts[5]))=Rv|1
goto qd
ro:kx=1
goto rp
rz: *_i32(a,uint32(d)+184)=fb
goto ry
rq:ky=kx
goto rr
cI:goto rz
rs:kz=wc
by=fc
rA:if by==ky{goto cI
}
Rn= *_i32(a,uint32(kz))
wi=0
cC=base.B2i32(by!=wi)<<2
Ro= *_i32(a,uint32(wb+cC))
wj= *_i32(a,uint32(cC+wd))
kA= *_i32(a,uint32(cC+we))
if by!=0{goto rB
}
wk=wi
rC:wl=fd>>(uint(wk)%32)
if by!=0{goto rD
}
wm=0
rE:wn=fd>>(uint(wm)%32)
Rp= *_i32(a,uint32(cC+wf))
Rq= *_i32(a,uint32(fb+cC))
Fn26130(m,Rn,Ro,wj,kA,wl,wn,wl+Rp-kA,wn+Rq-wj,0,kA)
a=m.M
kz=kz+4
by=by+1
goto rA
rB:wk=wg
goto rC
rD:wm=wh
goto rE
ru:wq=wg
goto rv
rw:ws=wh
goto rx
qe:Fn26182(m,bA)
a=m.M
Ry= *_i32(a,uint32(a3))
kD=Fn26110(m,Ry)
a=m.M
*_i32(a,uint32(bA)+144)=kD
if kD==0{cE=fe
goto O
}
ff=0
kE=kD
wu= -1
rF:wv=wu+1
Rz= *_i32(a,uint32(kE))
if uint32(Rz)<=uint32(wv){goto rG
}
RA= *_i32(a,uint32(a3)+4)
fg= *_i32(a,uint32(RA+ff))
RB= *_i32(a,uint32(fg))
RC= *_i32(a,uint32(fg)+4)
RD= *_i32(a,uint32(fg)+8)
RE= *_i32(a,uint32(fg)+12)
ww=Fn26108(m,RB,RC,RD,RE)
a=m.M
kF= *_i32(a,uint32(bA)+144)
RF= *_i32(a,uint32(kF)+4)
*_i32(a,uint32(RF+ff))=ww
if ww!=0{ff=ff+4
kE=kF
wu=wv
goto rF
}
Fn26107(m,kF)
a=m.M
*_i32(a,uint32(bA)+144)=0
wx= -1
goto qg
rG:RG= *_i32(a,uint32(a3))
*_i32(a,uint32(kE))=RG
goto qf
qh:wy=RK
goto qi
qj:wz= *_i32(a,uint32(b)+uint32(_consts[20]))
wA= *_i32(a,uint32(b)+uint32(_consts[21]))
if wA<wz{goto rH
}
cF=wA
rI:RL=Fn29262(m,cF)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[329]))=RL
wB= *_i32(a,uint32(b)+uint32(_consts[330]))
if wB==0{goto cJ
}
RM=int32(*_u8(a,uint32(b)+uint32(_consts[110])))
if RM&253!=0{goto rJ
}
wF=cF
rK: *_i32(a,uint32(b)+uint32(_consts[331]))=wF
cJ:goto qk
rH:cF=wz
goto rI
rJ:RN= *_i32(a,uint32(b)+uint32(_consts[290]))
if RN==0{goto rL
}
rM:if wB<2{goto aJ
}
wC= *_i32(a,uint32(b)+uint32(_consts[331]))
if wC== -1{goto aJ
}
wD=wC<<1
if cF<wD{goto rN
}
wE=wD
rO:RR=Fn29262(m,wE)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[329]))=RR
aJ:RS=int32(*_u8(a,uint32(b)+uint32(_consts[332])))
if RS!=1{goto cJ
}
wF= -1
goto rK
rL:RO= *_i32(a,uint32(b))
RP=int32(*_u8(a,uint32(b)+uint32(_consts[63])))
RQ=int32(*_u8(a,uint32(RO+RP)+256))
if RQ!=6{goto aJ
}
goto rM
rN:wE=cF
goto rO
ql:RX=int32(*_u8(a,uint32(b)+uint32(_consts[200])))
wG=RX
goto qm
qn:cG=wG
goto qo
cE:fi= *_i32(a,uint32(b))
wJ=fi+53384
R8=4098
*_u16(a,uint32(fi)+uint32(_consts[33]))=uint16(R8)
*_i32(a,uint32(fi)+uint32(_consts[333]))=0
fj=8
rP:if fj==8408{goto rQ
}
Sb=0
*_u8(a,uint32(wJ+fj))=uint8(Sb)
fj=fj+80
goto rP
qp:R1= *_i32(a,uint32(b)+uint32(_consts[205]))
if R1!=0{goto rR
}
wH=base.B2i32(kG==2)
rS:wI=wH
goto qq
rR:wH=base.B2i32(uint32((cy-1)&255)<3)
goto rS
rQ:fk=0
kH=fi+61792
rT:if fk==3840{goto t
}
wK= *_i32(a,uint32(kH))
if wK==0{goto cK
}
wL=wJ+fk
R9= *_i32(a,uint32(wL- -64))
Sa= *_i32(a,uint32(wL+60))
wM=R9*Sa*200
if wM==0{goto cK
}
base.MemoryFill(m,wK,int32(0),wM)
cK:fk=fk+80
kH=kH+4
goto rT
qr:cH=0
Sd= *_i32(a,uint32(b))
Se= *_i32(a,uint32(Sd)+uint32(_consts[289]))
if Se==cH{cI=cH
goto P
}
Sf= *_i32(a,uint32(b)+uint32(_consts[14]))
if Sf==1{cI=cH
goto P
}
Sg=int32(*_u8(a,uint32(b)+uint32(_consts[13])))
if Sg==1{cI=cH
goto P
}
Sh= *_i32(a,uint32(b)+uint32(_consts[290]))
if Sh==0{cI=cH
goto P
}
Si=int32(*_u8(a,uint32(b)+uint32(_consts[6])))
cI=Si^1
P:if cI==0{goto aC
}
Sj=int32(*_u8(a,uint32(b)+uint32(_consts[334])))
wP=0
Sk= *_i32(a,uint32(b)+uint32(_consts[322]))
Sl=int32(*_u8(a,uint32(b)+uint32(_consts[324])))
Sm=Fn26167(m,ae,kr,b+260924,Sj,wP,wP,1,Sk,Sl)
a=m.M
Sn=m.ExcPending
if Sn!=0{k=b
l=F
n=z
o=G
h=H
p=E
q=I
r=J
s=K
goto a
}
*_i32(a,uint32(b)+uint32(_consts[296]))=kr
*_i32(a,uint32(b)+uint32(_consts[292]))=Sm
goto aC
o8:if fl&255!=3{wX=cL
goto pb
}
wU=cL
wV=32
goto pa
cu:SA=int32(*_u8(a,uint32(b)+uint32(_consts[335])))
wR=2
SB=int32(*_u8(a,uint32(b)+uint32(_consts[91])))
SC= *_i32(a,uint32(z))
SD=int32(*_u8(a,uint32(b)+uint32(_consts[271])))
wS=SA<<(uint(wR)%32)&4|(SB<<3&8|(SC&-15|SD<<1&wR))
if fl&255==0{goto rU
}
cL=wS& -2
goto o7
o5:wQ=base.B2i32(Sy==1)
goto o6
rU:wT=wS|1
goto o9
pc:SG= *_i32(a,uint32(kI)+uint32(_consts[219]))
wZ=SG
goto pd
pe:SO= *_i32(a,uint32(b)+uint32(_consts[127]))
if SO<=0{S=b
U=F
V=aK
W=d
X=z
Q=G
R=H
Y=E
Z=I
aa=J
ab=K
goto b
}
goto pf
rV:bC= *_i32(a,uint32(b)+uint32(_consts[296]))
fn= *_i32(a,uint32(bC+28))
kS= *_i32(a,uint32(bC+20))
w7= *_i32(a,uint32(b)+uint32(_consts[336]))
w8= *_i32(a,uint32(bC)+44)
S1=int32(*_u8(a,uint32(bC)+140))
if S1&8==0{goto rW
}
xb=0
if xb<fn{goto rX
}
xc=xb
rY:kW=1
xd=kS<<(uint(kW)%32)
kX=xc
kY=w7<<(uint(kW)%32)
kZ=w8<<(uint(kW)%32)
rZ:if kX==0{goto cL
}
if xd!=0{goto r0
}
r1:k0=1
S4= *_i32(a,uint32(b)+uint32(_consts[337]))
S5= *_i32(a,uint32(bC)+36)
kX=kX-k0
kY=kY+S4<<(uint(k0)%32)
kZ=kZ+S5<<(uint(k0)%32)
goto rZ
cv:goto rV
pg:w2=0
if w2<fm{goto r2
}
w3=w2
r3:kK=w3
kL=w0
kM=w1
r4:if kK==0{goto cv
}
if kJ!=0{goto r5
}
r6:SX= *_i32(a,uint32(b)+uint32(_consts[300]))
SY= *_i32(a,uint32(aL)+32)
kK=kK-1
kL=kL+SX
kM=kM+SY
goto r4
r2:w3=fm
goto r3
r5:base.MemoryCopy(m,kL,kM,kJ)
goto r6
ph:w5=fm
goto pi
pk:base.MemoryCopy(m,kP,kQ,w6)
goto pl
r7:bD= *_i32(a,uint32(b)+uint32(_consts[296]))
fo= *_i32(a,uint32(bD+28))
k1= *_i32(a,uint32(bD+20))
xe= *_i32(a,uint32(b)+uint32(_consts[338]))
xf= *_i32(a,uint32(bD)+48)
S6=int32(*_u8(a,uint32(bD)+140))
if S6&8==0{goto r8
}
xi=0
if xi<fo{goto r9
}
xj=xi
sa:k5=1
xk=k1<<(uint(k5)%32)
k6=xj
k7=xe<<(uint(k5)%32)
k8=xf<<(uint(k5)%32)
sb:if k6==0{goto cM
}
if xk!=0{goto sc
}
sd:k9=1
S9= *_i32(a,uint32(b)+uint32(_consts[337]))
Ta= *_i32(a,uint32(bD)+36)
k6=k6-k9
k7=k7+S9<<(uint(k9)%32)
k8=k8+Ta<<(uint(k9)%32)
goto sb
cL:goto r7
rW:w9=0
if w9<fn{goto se
}
xa=w9
sf:kT=xa
kU=w7
kV=w8
sg:if kT==0{goto cL
}
if kS!=0{goto sh
}
si:S2= *_i32(a,uint32(b)+uint32(_consts[337]))
S3= *_i32(a,uint32(bC)+36)
kT=kT-1
kU=kU+S2
kV=kV+S3
goto sg
se:xa=fn
goto sf
sh:base.MemoryCopy(m,kU,kV,kS)
goto si
rX:xc=fn
goto rY
r0:base.MemoryCopy(m,kY,kZ,xd)
goto r1
sj:S=b
U=F
V=aK
W=d
X=z
Q=G
R=H
Y=E
Z=I
aa=J
ab=K
goto b
cM:goto sj
r8:xg=0
if xg<fo{goto sk
}
xh=xg
sl:k2=xh
k3=xe
k4=xf
sm:if k2==0{goto cM
}
if k1!=0{goto sn
}
so:S7= *_i32(a,uint32(b)+uint32(_consts[337]))
S8= *_i32(a,uint32(bD)+36)
k2=k2-1
k3=k3+S7
k4=k4+S8
goto sm
sk:xh=fo
goto sl
sn:base.MemoryCopy(m,k3,k4,k1)
goto so
r9:xj=fo
goto sa
sc:base.MemoryCopy(m,k7,k8,xk)
goto sd
d3:Tb= *_i32(a,uint32(Q))
*_i32(a,uint32(Tb)+208)=0
lc=R
ld= -1
goto Q
dP:xl=int32(Uk)
m.G0=h
xm= *_i32(a,uint32(xl+4))
la= *_i32(a,uint32(xl))
xn=h+12
xo= *_i32(a,uint32(la)+4)
if xo==0{goto cN
}
if xn==0{goto cN
}
Tf= *_i32(a,uint32(la))
if Tf==xn{goto sp
}
lb=0
sq:if lb==0{goto sr
}
c=k
i=l
lS=lb
lT=xm
t=n
u=o
v=h
w=p
e=q
f=r
g=s
goto cP
cN:base.Wasm_trap_unreachable()
for{}
sp:lb=xo
goto sq
sr:Fn14365(m,la,xm)
a=m.M
Tg=m.ExcPending
if Tg!=0{goto dQ
}
base.Wasm_trap_unreachable()
for{}
}
func Fn35427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var am,bE,bF,bG,an,j,ao,K,aQ,aR,ap,aS,aT,h,k,L int32
var d,N,aU,i,l,O,aV,aW,aX,e,b,bH,bI,bJ,aY,aZ int32
var a0,a1,t,bK,o,bL,a2,a3,a4,P,aq,bM,Q,R,a5,y int32
var ar,a6,as,bN,at,bO,a7,S,a8,au,bP,T,U,a9,z,p int32
var av,bQ,aw,bR,ba,V,bb,ax,bS,W,X,bc,A,u,ay,f int32
var c,bT,bU,bV,bd,be,bf,bg,v,bW,q,bX,bh,bi,bj,Y int32
var az,bY,Z,aa,bk,B,aA,bl,aB,bZ,aC,b0,bm,ab,bn,aD int32
var b1,ac,ad,bo,C,r,aE,b2,aF,b3,bp,ae,bq,aG,b4,af int32
var ag,br,D,w,aH,g,aI,bs,b5,bt,E,bu,b6,b7,aJ,b8 int32
var bv,ah,b9,ca,cb,cc,F,bw,G,H,bx,n,x,by,ai,aK int32
var bz,aL,cd,ce,cf,cg,aM,ch,aN,I,ci,bA,aj,bB,bC,aO int32
var cj,ak,al,bD,J,aP,ck,cl,cm,cn,s int32
_,_,_,_,_,_,_,_,_,_,_,_,_=bM,bN,bP,bQ,bS,bY,bZ,b1,b2,b4,cb,cj,cm
am=0
bE=m.G0
bF=m.G4
if bE-bF<65536{goto r
}
bG=m.G0
an=bG-320
m.G0=an
if 0<l2{goto s
}
if 0<=l2{s=am
goto b
}
aI=0
t:bs=aI+2
b5=int32(*_u16(a,uint32(l1+aI)))
if b5!=0{aI=bs
goto t
}
bt=(bs-2)>>1
if bt==0{s=am
goto b
}
E=bt
u:bu= *_i32(a,uint32(l0)+48)
if bu!=0{goto v
}
aJ= *_i32(a,uint32(l0)+44)
if aJ==0{goto n
}
b8= *_i32(a,uint32(aJ)+4)
if b8==0{goto n
}
if l3!=0{goto w
}
bv=41
x:ah=Fn35493(m,an,l0,aJ,bv)
a=m.M
b9=m.ExcPending
if b9!=0{goto e
}
ca= *_i32(a,uint32(ah)+180)
if ca!=0{goto y
}
cb=Fn35494(m,ah)
a=m.M
cc=m.ExcPending
if cc!=0{goto e
}
n:F=am
z:bw=1
G=F+bw
H=int32(*_u16(a,uint32(l1+F<<(uint(bw)%32))))
if H&64512!=55296{n=H
x=G
goto m
}
if E==G{n=H
x=G
goto m
}
bx=int32(*_u16(a,uint32(l1+G<<1)))
if bx&64512!=56320{n=H
x=G
goto m
}
n=H<<10+bx-56613888
x=F+2
m:by= *_i32(a,uint32(l0)+24)
if by==0{goto A
}
aL=by
B:cd= *_i32(a,uint32(aL))
ce= *_i32(a,uint32(cd)+8)
cf=m.T0[ce].(func(*base.Module,int32,int32)int32)(m,aL,n)
a=m.M
cg=m.ExcPending
if cg!=0{goto e
}
aP=cf
o:if aP!=base.B2i32(l3!=0){s=F
goto b
}
if x<E{F=x
goto z
}
s=x
b:m.G0=an+320
return s
r:base.Wasm_trap_unreachable()
for{}
s:j= *_i32(a,uint32(l0)+24)
if j==0{E=l2
goto u
}
ao=1
K=l1+l2<<(uint(ao)%32)
aQ=j+776
aR=j+520
ap=4
aS=j+ap
aT=j+264
h= *_i32(a,uint32(j)+832)
k= *_i32(a,uint32(j)+828)
L=(h+k)>>(uint(ao)%32)
d= *_i32(a,uint32(j)+848)
N=2
aU=d+k<<(uint(N)%32)
i= *_i32(a,uint32(j)+844)
l= *_i32(a,uint32(j)+840)
O=(i+l)>>(uint(ao)%32)
aV=d+l<<(uint(N)%32)
aW=d+h<<(uint(N)%32)-ap
aX=d+i<<(uint(N)%32)-ap
if l3==0{goto C
}
f=l1
D:c=int32(*_u16(a,uint32(f)))
if uint32(c)<=255{goto E
}
if uint32(c)<=2047{goto F
}
if uint32((c- -8192)&65535)<=63487{goto G
}
if 56319<uint32(c){goto p
}
aA=f+2
if aA==K{goto p
}
bl=int32(*_u16(a,uint32(aA)))
if 64511<uint32((bl- -8192)&65535){goto H
}
p:aB= *_i32(a,uint32(aU))
bZ=base.B2i32(c<aB)
if c<aB{goto I
}
aC=h
J:if c<aB{C=aC
goto f
}
if h<=k{C=aC
goto f
}
b0= *_i32(a,uint32(aW))
if b0<=c{C=h
goto f
}
if k==L{C=h
goto f
}
bm=h
ab=L
bn=k
K:aD= *_i32(a,uint32(d+ab<<2))
b1=base.B2i32(c<aD)
if c<aD{goto L
}
ac=ab
M:if c<aD{goto N
}
ad=bm
O:bo=(ac+ad)>>1
if ac!=bo{bm=ad
ab=bo
bn=ac
goto K
}
C=ad
f:if C&1!=0{w=f
goto c
}
g=f
a:s=(g-l1)>>1
goto b
C:e=l1
P:b=int32(*_u16(a,uint32(e)))
if uint32(b)<=255{goto Q
}
if uint32(b)<=2047{goto R
}
if uint32((b- -8192)&65535)<=63487{goto S
}
if 56319<uint32(b){goto q
}
ar=e+2
if ar==K{goto q
}
a6=int32(*_u16(a,uint32(ar)))
if 64511<uint32((a6- -8192)&65535){goto T
}
q:as= *_i32(a,uint32(aU))
bN=base.B2i32(b<as)
if b<as{goto U
}
at=h
V:if b<as{z=at
goto g
}
if h<=k{z=at
goto g
}
bO= *_i32(a,uint32(aW))
if bO<=b{z=h
goto g
}
if k==L{z=h
goto g
}
a7=h
S=L
a8=k
W:au= *_i32(a,uint32(d+S<<2))
bP=base.B2i32(b<au)
if b<au{goto X
}
T=S
Y:if b<au{goto Z
}
U=a7
aa:a9=(T+U)>>1
if T!=a9{a7=U
S=a9
a8=T
goto W
}
z=U
g:if z&1==0{u=e
goto d
}
g=e
goto a
d:ay=u+2
if uint32(ay)<uint32(K){e=ay
goto P
}
g=ay
goto a
Q:bH=int32(*_u8(a,uint32(b+aS)))
if bH==0{u=e
goto d
}
g=e
goto a
R:bI= *_i32(a,uint32(aT+b&63<<2))
if int32(uint32(bI)>>(uint(int32(uint32(b)>>6))%32))&1==0{u=e
goto d
}
g=e
goto a
S:bJ= *_i32(a,uint32(aR+int32(uint32(b)>>4)&252))
aY=int32(uint32(b)>>12)
aZ=int32(uint32(bJ)>>(uint(aY)%32))&65537
if uint32(aZ)<=1{goto ab
}
a0=2
a1=aQ+aY<<(uint(a0)%32)
t= *_i32(a,uint32(a1))
bK= *_i32(a,uint32(d+t<<(uint(a0)%32)))
if b<bK{goto ac
}
o= *_i32(a,uint32(a1)+4)
if o<=t{y=o
goto h
}
bL= *_i32(a,uint32(d+o<<2-4))
if bL<=b{y=o
goto h
}
a2=(o+t)>>1
if a2==t{y=o
goto h
}
a3=o
a4=t
P=a2
ad:aq= *_i32(a,uint32(d+P<<2))
bM=base.B2i32(b<aq)
if b<aq{goto ae
}
Q=P
af:if b<aq{goto ag
}
R=a3
ah:a5=(Q+R)>>1
if Q!=a5{a3=R
a4=Q
P=a5
goto ad
}
y=R
h:if y&1==0{u=e
goto d
}
g=e
goto a
ab:if aZ==0{u=e
goto d
}
g=e
goto a
ac:y=t
goto h
ae:Q=a4
goto af
ag:R=P
goto ah
T:p=b<<10+a6-56613888
av= *_i32(a,uint32(aV))
bQ=base.B2i32(p<av)
if p<av{goto ai
}
aw=i
aj:if p<av{A=aw
goto i
}
if i<=l{A=aw
goto i
}
bR= *_i32(a,uint32(aX))
if bR<=p{A=i
goto i
}
if l==O{A=i
goto i
}
ba=i
V=O
bb=l
ak:ax= *_i32(a,uint32(d+V<<2))
bS=base.B2i32(p<ax)
if p<ax{goto al
}
W=V
am:if p<ax{goto an
}
X=ba
ao:bc=(W+X)>>1
if W!=bc{ba=X
V=bc
bb=W
goto ak
}
A=X
i:if A&1!=0{g=e
goto a
}
u=ar
goto d
U:at=k
goto V
X:T=a8
goto Y
Z:U=S
goto aa
ai:aw=l
goto aj
al:W=bb
goto am
an:X=V
goto ao
ap:g=aH
goto a
c:aH=w+2
if uint32(aH)<uint32(K){f=aH
goto D
}
goto ap
E:bT=int32(*_u8(a,uint32(c+aS)))
if bT!=0{w=f
goto c
}
g=f
goto a
F:bU= *_i32(a,uint32(aT+c&63<<2))
if int32(uint32(bU)>>(uint(int32(uint32(c)>>6))%32))&1!=0{w=f
goto c
}
g=f
goto a
G:bV= *_i32(a,uint32(aR+int32(uint32(c)>>4)&252))
bd=int32(uint32(c)>>12)
be=int32(uint32(bV)>>(uint(bd)%32))&65537
if uint32(be)<=1{goto aq
}
bf=2
bg=aQ+bd<<(uint(bf)%32)
v= *_i32(a,uint32(bg))
bW= *_i32(a,uint32(d+v<<(uint(bf)%32)))
if c<bW{goto ar
}
q= *_i32(a,uint32(bg)+4)
if q<=v{B=q
goto j
}
bX= *_i32(a,uint32(d+q<<2-4))
if bX<=c{B=q
goto j
}
bh=(q+v)>>1
if bh==v{B=q
goto j
}
bi=q
bj=v
Y=bh
as:az= *_i32(a,uint32(d+Y<<2))
bY=base.B2i32(c<az)
if c<az{goto at
}
Z=Y
au:if c<az{goto av
}
aa=bi
aw:bk=(Z+aa)>>1
if Z!=bk{bi=aa
bj=Z
Y=bk
goto as
}
B=aa
j:if B&1!=0{w=f
goto c
}
g=f
goto a
aq:if be!=0{w=f
goto c
}
g=f
goto a
ar:B=v
goto j
at:Z=bj
goto au
av:aa=Y
goto aw
H:r=c<<10+bl-56613888
aE= *_i32(a,uint32(aV))
b2=base.B2i32(r<aE)
if r<aE{goto ax
}
aF=i
ay:if r<aE{D=aF
goto k
}
if i<=l{D=aF
goto k
}
b3= *_i32(a,uint32(aX))
if b3<=r{D=i
goto k
}
if l==O{D=i
goto k
}
bp=i
ae=O
bq=l
az:aG= *_i32(a,uint32(d+ae<<2))
b4=base.B2i32(r<aG)
if r<aG{goto aA
}
af=ae
aB:if r<aG{goto aC
}
ag=bp
aD:br=(af+ag)>>1
if af!=br{bp=ag
ae=br
bq=af
goto az
}
D=ag
k:if D&1==0{g=f
goto a
}
w=aA
goto c
I:aC=k
goto J
L:ac=bn
goto M
N:ad=ab
goto O
ax:aF=l
goto ay
aA:af=bq
goto aB
aC:ag=ae
goto aD
v:b6=Fn35495(m,bu,l1,E,l3)
a=m.M
b7=m.ExcPending
if b7==0{s=b6
goto b
}
e:return 0
y:ck=Fn35495(m,ah,l1,E,l3)
a=m.M
cl=m.ExcPending
if cl!=0{goto e
}
cm=Fn35494(m,ah)
a=m.M
cn=m.ExcPending
if cn!=0{goto e
}
s=ck
goto b
w:bv=42
goto x
aE:if 1114111<n{aP=0
goto o
}
aM= *_i32(a,uint32(ai)+8)
ch= *_i32(a,uint32(aM))
if n<ch{J=0
goto l
}
aN= *_i32(a,uint32(ai)+16)
I=aN-1
if aN<2{J=I
goto l
}
ci= *_i32(a,uint32(aM+aN<<2-8))
if ci<=n{J=I
goto l
}
bA=int32(uint32(I)>>1)
if bA==0{J=I
goto l
}
aj=bA
bB=0
bC=I
aF:aO= *_i32(a,uint32(aM+aj<<2))
cj=base.B2i32(n<aO)
if n<aO{goto aG
}
ak=aj
aH:if n<aO{goto aI
}
al=bC
aJ:bD=int32(uint32(ak+al)>>1)
if ak!=bD{aj=bD
bB=ak
bC=al
goto aF
}
J=al
l:aP=J&1
goto o
A:ai=l0
aK:aK= *_i32(a,uint32(ai)+48)
if aK==0{goto aE
}
bz= *_i32(a,uint32(aK)+28)
if bz==0{ai=aK+4
goto aK
}
aL=bz
goto B
aG:ak=bB
goto aH
aI:al=aj
goto aJ
}
func Fn35455(m*base.Module,l0 int32)int32{a:=m.M
var bj,dy,dz,dA,dB,dC,dD,c,dE,bk,dF,bl,dG,dH,dI,bm int32
var dJ,bn,dK,dL,dM,aG,dN,dO,dP,dQ,dR,dS,b,dT,i,aH int32
var bo,dU,u,dV,bp,T,bq,br,aI,dW,U,V,bs,D,W,E int32
var bt,bu,v,dX,dY,l,dZ,bv,bw,bx,X,aJ,d0,Y,Z,by int32
var F,bz,d1,w,d2,n,d3,bA,bB,bC,aa,aK,d4,ab,ac,bD int32
var G,d5,ad,aL,H,aM,bE,bF,d6,ae,bG,bH,bI,bJ,bK,bL int32
var bM,d7,d8,bN,bO,af,ag,bP,bQ,aN,aO,bR,aP,aQ,k,I int32
var J,x,bS,o,d,bT,ah,e,bU,d9,K,y,aR,ai,bV,ea int32
var bW,aS,p,bX,eb,bY,bZ,ec,b0,ed,b1,ee,b2,aT,aj,b3 int32
var ef,b4,b5,aU,L,eg,b6,eh,b7,ei,b8,ej,b9,aV,ak,ca int32
var al,aW,N,ek,cb,el,cc,em,cd,en,ce,z,cf,cg,q,ch int32
var eo,ci,cj,ep,ck,eq,cl,er,aX,cm,am,cn,es,co,cp,aY int32
var aZ,et,cq,eu,a0,a1,cr,cs,a2,ct,cu,cv,j,O,a3,an int32
var a4,r,cw,f,cx,ev,cy,cz,a5,ao,cA,a6,P,A,g,cB int32
var ap,h,cC,ew,Q,B,a7,aq,cD,ex,cE,a8,s,cF,ey,cG int32
var cH,ez,cI,eA,cJ,eB,cK,a9,ar,cL,eC,cM,cN,ba,R,eD int32
var cO,eE,cP,eF,cQ,eG,cR,bb,as,cS,at,bc,S,eH,cT,eI int32
var cU,eJ,cV,eK,cW,C,cX,cY,t,cZ,eL,c0,c1,eM,c2,eN int32
var c3,eO,bd,c4,au,c5,eP,c6,c7,eQ,c8,av,aw,c9,da,be int32
var eR,db,eS,dc,dd,eT,bf,ax,de,eU,ay,df,eV,dg,eW,dh int32
var eX,di,bg,az,dj,eY,aA,dk,eZ,dl,e0,dm,e1,dn,bh,aB int32
var do,e2,aC,aD,dp,e3,dq,e4,dr,e5,ds,bi,aE,dt,e6,aF int32
var du,e7,dv,e8,dw,e9,dx,fa,fb int32
_,_,_=dW,d0,d4
bj=0
dy=m.G0
dz=m.G4
if dy-dz<65536{goto m
}
dA=m.G0
m.G0=dA-32
dB= *_i32(a,uint32(l0)+24)
dC= *_i32(a,uint32(l0)+48)
if dB|dC!=0{goto b
}
dD=int32(*_u8(a,uint32(l0)+20))
if dD&1!=0{goto b
}
c=Fn35449(m,l0)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
bk= *_i32(a,uint32(c)+44)
if bk==0{goto i
}
dF= *_i32(a,uint32(bk)+4)
if dF==0{goto i
}
bl=Fn34278(m,320)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if bl==0{goto n
}
dM= *_i32(a,uint32(c)+44)
aG=Fn35493(m,bl,c,dM,63)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
*_i32(a,uint32(l0)+48)=aG
dO= *_i32(a,uint32(aG)+180)
if dO!=0{goto b
}
dP=Fn35494(m,aG)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
Fn33742(m,dP)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
*_i32(a,uint32(l0)+48)=0
o:b=Fn34278(m,856)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
if b!=0{goto p
}
*_i32(a,uint32(l0)+24)=0
Fn35412(m,c)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
b:fb=m.G0
m.G0=fb+32
return l0
m:base.Wasm_trap_unreachable()
for{}
i:dS= *_i32(a,uint32(l0)+48)
if dS!=0{goto b
}
goto o
a:return 0
n: *_i32(a,uint32(l0)+48)=0
dH= *_i32(a,uint32(l0)+24)
if dH!=0{goto j
}
dI= *_i32(a,uint32(c)+8)
*_i32(a,uint32(dI))=1114112
*_i32(a,uint32(c)+16)=1
bm= *_i32(a,uint32(c)+36)
if bm!=0{goto q
}
r:bn= *_i32(a,uint32(c)+44)
if bn==0{goto j
}
Fn35875(m,bn)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
j:dL=1
*_u8(a,uint32(l0)+20)=uint8(dL)
goto b
q:Fn34280(m,bm)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
*_i64(a,uint32(c)+36)=0
goto r
p:i= *_i32(a,uint32(c)+8)
aH= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+852)=aH
*_i32(a,uint32(b)+848)=i
*_i32(a,uint32(b))=26253668
bo=0
base.MemoryFill(m,b+4,bo,int32(256))
base.MemoryFill(m,b+264,bo,int32(512))
dU= *_i32(a,uint32(i))
if 2048<dU{D=bj
goto e
}
u=aH-1
if aH<2{D=u
goto e
}
dV= *_i32(a,uint32(i+u<<2-4))
if dV<2049{D=u
goto e
}
bp=int32(uint32(u)>>1)
if bp==0{D=u
goto e
}
T=bp
bq=u
br=bj
s:aI= *_i32(a,uint32(i+T<<2))
dW=base.B2i32(2048<aI)
if 2048<aI{goto t
}
U=T
u:if 2048<aI{goto v
}
V=bq
w:bs=(U+V)>>1
if U!=bs{T=bs
bq=V
br=U
goto s
}
D=V
e: *_i32(a,uint32(b)+776)=D
W=1
x:E=W<<12
bt=2
bu=b+776+W<<(uint(bt)%32)
v= *_i32(a,uint32(bu-4))
dX= *_i32(a,uint32(i+v<<(uint(bt)%32)))
if E<dX{goto y
}
dY= *_i32(a,uint32(b)+852)
l=dY-1
if l<=v{F=l
goto f
}
dZ= *_i32(a,uint32(i+l<<2-4))
if dZ<=E{F=l
goto f
}
bv=(v+l)>>1
if bv==v{F=l
goto f
}
bw=v
bx=l
X=bv
z:aJ= *_i32(a,uint32(i+X<<2))
d0=base.B2i32(E<aJ)
if E<aJ{goto A
}
Y=X
B:if E<aJ{goto C
}
Z=bx
D:by=(Y+Z)>>1
if Y!=by{bw=Y
bx=Z
X=by
goto z
}
F=Z
f: *_i32(a,uint32(bu))=F
bz=W+1
if bz!=17{W=bz
goto x
}
d1= *_i32(a,uint32(b)+852)
*_i32(a,uint32(b)+844)=d1-1
w= *_i32(a,uint32(b)+836)
d2= *_i32(a,uint32(i+w<<2))
if 65533<d2{goto E
}
n= *_i32(a,uint32(b)+840)
if n<=w{G=n
goto g
}
d3= *_i32(a,uint32(i+n<<2-4))
if d3<65534{G=n
goto g
}
bA=(w+n)>>1
if bA==w{G=n
goto g
}
bB=w
bC=n
aa=bA
F:aK= *_i32(a,uint32(i+aa<<2))
d4=base.B2i32(65533<aK)
if 65533<aK{goto G
}
ab=aa
H:if 65533<aK{goto I
}
ac=bC
J:bD=(ab+ac)>>1
if ab!=bD{bB=ab
bC=ac
aa=bD
goto F
}
G=ac
g:d5=G&1
*_u8(a,uint32(b)+260)=uint8(d5)
ad=0
K:aL= *_i32(a,uint32(b)+848)
H= *_i32(a,uint32(aL+ad<<2))
aM=ad+1
bE= *_i32(a,uint32(b)+852)
if bE<=aM{goto L
}
bF=2
d6= *_i32(a,uint32(aL+aM<<(uint(bF)%32)))
ae=d6
bG=ad+bF
M:if 255<H{bN=aL
bO=bE
goto N
}
bH=H+1
if bH<ae{goto O
}
bI=bH
P:bJ=H^ -1+bI
bK=255-H
if uint32(bJ)<uint32(bK){goto Q
}
bL=bK
R:bM=bL+1
if bM!=0{goto S
}
T:if ae<257{ad=bG
goto K
}
d7= *_i32(a,uint32(b)+852)
d8= *_i32(a,uint32(b)+848)
bN=d8
bO=d7
N:af=1
ag=bN
U:if bO<=af{goto V
}
bP=af+2
bQ= *_i32(a,uint32(ag+4))
if bQ<129{af=bP
ag=ag+8
goto U
}
aN=bQ
aO=bP-1
W:bR=128
aP= *_i32(a,uint32(ag))
if aP<=bR{goto X
}
aQ=aP
Y:if aP<=2047{goto Z
}
cr=aN
cs=aO
a2=aQ
aa:if 65535<uint32(a2){goto k
}
ct=cr
cu=cs
cv=a2
ab:j=b+520
O=2048
a3=ct
an=cu
a4=cv
ac:if O<a4{goto ad
}
r=O
ae:cw=65536
if cw<=a3{goto af
}
f=a3
ag:if f<=r{av=O
aw=f
goto h
}
if r&63!=0{goto ah
}
a5=O
ao=r
ai:if f<=ao{av=a5
aw=f
goto h
}
cA=f& -64
if ao<cA{goto aj
}
ak:if f&63==0{av=a5
aw=f
goto h
}
c7=j+int32(uint32(f)>>4)&252
eQ= *_i32(a,uint32(c7))
*_i32(a,uint32(c7))=int32(int64(eQ)|int64(int32(65537)<<(uint(int32(uint32(f)>>12))%32)))
c8=cA- -64
av=c8
aw=c8
h:if aw==65536{goto k
}
c9= *_i32(a,uint32(b)+848)
da= *_i32(a,uint32(c9+an<<2))
be=an+1
eR= *_i32(a,uint32(b)+852)
if eR<=be{goto al
}
db=2
eS= *_i32(a,uint32(c9+be<<(uint(db)%32)))
dc=eS
dd=an+db
am:if da<65536{O=av
a3=dc
an=dd
a4=da
goto ac
}
k:eT=int32(*_u8(a,uint32(b)+260))
if eT!=0{goto an
}
bi=0
ao:aE=bi+b
dt=aE+648
e6= *_i32(a,uint32(dt))
aF= -536879105
*_i32(a,uint32(dt))=e6&aF
du=aE+652
e7= *_i32(a,uint32(du))
*_i32(a,uint32(du))=e7&aF
dv=aE+656
e8= *_i32(a,uint32(dv))
*_i32(a,uint32(dv))=e8&aF
dw=aE+660
e9= *_i32(a,uint32(dw))
*_i32(a,uint32(dw))=e9&aF
dx=bi+16
if dx!=128{bi=dx
goto ao
}
l: *_i32(a,uint32(l0)+24)=b
goto b
t:U=br
goto u
v:V=T
goto w
y:F=v
goto f
A:Y=bw
goto B
C:Z=X
goto D
E:G=w
goto g
G:ab=bB
goto H
I:ac=aa
goto J
L:ae=1114112
bG=aM
goto M
O:bI=ae
goto P
Q:bL=bJ
goto R
S:base.MemoryFill(m,H+(b+4),int32(1),bM)
goto T
V:aN=1114112
aO=af
goto W
X:aQ=bR
goto Y
Z:k=b+264
I=aN
J=aO
x=aQ
ap:bS=2048
if bS<=I{goto aq
}
o=I
ar:d=x&63
bT=1
ah=x>>6
e=bT<<(uint(ah)%32)
if o==x+bT{goto as
}
K=o&63
y=o>>6
if y==ah{goto at
}
if d!=0{goto au
}
aV=ah
av:if aV<y{goto aw
}
ax:if K==0{goto c
}
if y==32{goto ay
}
z=int32(1)<<(uint(y)%32)
az:cf=o&3
cg=0
if 4<=uint32(K){goto aA
}
cm=cg
aB:am=k+cm<<2
cn=cf
aC:es= *_i32(a,uint32(am))
*_i32(a,uint32(am))=es|z
co=cn-1
if co!=0{am=am+4
cn=co
goto aC
}
c:if 2048<I{goto aD
}
cp= *_i32(a,uint32(b)+848)
aY= *_i32(a,uint32(cp+J<<2))
aZ=J+1
et= *_i32(a,uint32(b)+852)
if et<=aZ{goto aE
}
cq=2
eu= *_i32(a,uint32(cp+aZ<<(uint(cq)%32)))
a0=eu
a1=J+cq
aF:if aY<2048{I=a0
J=a1
x=aY
goto ap
}
cr=a0
cs=a1
a2=aY
goto aa
aq:o=bS
goto ar
as:bU=k+d<<2
d9= *_i32(a,uint32(bU))
*_i32(a,uint32(bU))=int32(int64(d9)|int64(e))
goto c
at:if uint32(K)<=uint32(d){goto c
}
aR=(o-x)&3
if aR!=0{goto aG
}
aS=d
aH:if 4294967292<uint32(d-K){goto c
}
p=k+aS<<2
bX=K-aS
aI:eb= *_i32(a,uint32(p))
*_i32(a,uint32(p))=int32(int64(eb)|int64(e))
bY=4
bZ=p+bY
ec= *_i32(a,uint32(bZ))
*_i32(a,uint32(bZ))=int32(int64(ec)|int64(e))
b0=p+8
ed= *_i32(a,uint32(b0))
*_i32(a,uint32(b0))=int32(int64(ed)|int64(e))
b1=p+12
ee= *_i32(a,uint32(b1))
*_i32(a,uint32(b1))=int32(int64(ee)|int64(e))
b2=bX-bY
if b2!=0{p=p+16
bX=b2
goto aI
}
goto c
aG:ai=k+d<<2
bV=aR
aJ:ea= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=int32(int64(ea)|int64(e))
bW=bV-1
if bW!=0{ai=ai+4
bV=bW
goto aJ
}
aS=d+aR
goto aH
au:aT=(0-x)&3
if aT!=0{goto aK
}
b5=d
aL:if 3<=uint32(d^63){goto aM
}
aN:aV=ah+1
goto av
aK:aj=k+d<<2
b3=aT
aO:ef= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=int32(int64(ef)|int64(e))
b4=b3-1
if b4!=0{aj=aj+4
b3=b4
goto aO
}
b5=d+aT
goto aL
aM:aU=b5<<2
aP:L=k+aU
eg= *_i32(a,uint32(L))
*_i32(a,uint32(L))=int32(int64(eg)|int64(e))
b6=L+4
eh= *_i32(a,uint32(b6))
*_i32(a,uint32(b6))=int32(int64(eh)|int64(e))
b7=L+8
ei= *_i32(a,uint32(b7))
*_i32(a,uint32(b7))=int32(int64(ei)|int64(e))
b8=L+12
ej= *_i32(a,uint32(b8))
*_i32(a,uint32(b8))=int32(int64(ej)|int64(e))
b9=aU+16
if b9!=256{aU=b9
goto aP
}
goto aN
aw:ak= -1
if 32<=y{goto aQ
}
ca=int32(int64(ak<<(uint(y)%32))^int64(ak))
aR:al=ak<<(uint(aV)%32)&ca
aW=0
aS:N=k+aW
ek= *_i32(a,uint32(N))
*_i32(a,uint32(N))=ek|al
cb=N+4
el= *_i32(a,uint32(cb))
*_i32(a,uint32(cb))=el|al
cc=N+8
em= *_i32(a,uint32(cc))
*_i32(a,uint32(cc))=em|al
cd=N+12
en= *_i32(a,uint32(cd))
*_i32(a,uint32(cd))=en|al
ce=aW+16
if ce!=256{aW=ce
goto aS
}
goto ax
aQ:ca=ak
goto aR
ay:z= -2147483648
goto az
aA:q=k
ch=cg
aT:eo= *_i32(a,uint32(q))
*_i32(a,uint32(q))=eo|z
ci=4
cj=q+ci
ep= *_i32(a,uint32(cj))
*_i32(a,uint32(cj))=ep|z
ck=q+8
eq= *_i32(a,uint32(ck))
*_i32(a,uint32(ck))=eq|z
cl=q+12
er= *_i32(a,uint32(cl))
*_i32(a,uint32(cl))=er|z
aX=ch+ci
if o&60!=aX{q=q+16
ch=aX
goto aT
}
if cf==0{goto c
}
cm=aX
goto aB
aD:ct=I
cu=J
cv=2048
goto ab
aE:a0=1114112
a1=aZ
goto aF
ad:r=a4
goto ae
af:f=cw
goto ag
ah:cx=j+int32(uint32(r)>>4)&252
ev= *_i32(a,uint32(cx))
*_i32(a,uint32(cx))=int32(int64(ev)|int64(int32(65537)<<(uint(int32(uint32(r)>>12))%32)))
cy= -64
cz=r&cy-cy
a5=cz
ao=cz
goto ai
aj:a6=6
P=int32(uint32(ao)>>(uint(a6)%32))
A=int32(uint32(f)>>(uint(a6)%32))
g=P&63
cB=1
ap=P>>(uint(a6)%32)
h=cB<<(uint(ap)%32)
if A==P+cB{goto aU
}
Q=A&63
B=A>>6
if B==ap{goto aV
}
if g!=0{goto aW
}
bb=ap
aX:if bb<B{goto aY
}
aZ:if Q==0{goto d
}
if B==32{goto a0
}
C=int32(1)<<(uint(B)%32)
a1:cX=A&3
cY=0
if 4<=uint32(Q){goto a2
}
c4=cY
a3:au=j+c4<<2
c5=cX
a4:eP= *_i32(a,uint32(au))
*_i32(a,uint32(au))=eP|C
c6=c5-1
if c6!=0{au=au+4
c5=c6
goto a4
}
d:goto ak
aU:cC=j+g<<2
ew= *_i32(a,uint32(cC))
*_i32(a,uint32(cC))=int32(int64(ew)|int64(h))
goto d
aV:if uint32(Q)<=uint32(g){goto d
}
a7=(A-P)&3
if a7!=0{goto a5
}
a8=g
a6:if 4294967292<uint32(g-Q){goto d
}
s=j+a8<<2
cF=Q-a8
a7:ey= *_i32(a,uint32(s))
*_i32(a,uint32(s))=int32(int64(ey)|int64(h))
cG=4
cH=s+cG
ez= *_i32(a,uint32(cH))
*_i32(a,uint32(cH))=int32(int64(ez)|int64(h))
cI=s+8
eA= *_i32(a,uint32(cI))
*_i32(a,uint32(cI))=int32(int64(eA)|int64(h))
cJ=s+12
eB= *_i32(a,uint32(cJ))
*_i32(a,uint32(cJ))=int32(int64(eB)|int64(h))
cK=cF-cG
if cK!=0{s=s+16
cF=cK
goto a7
}
goto d
a5:aq=j+g<<2
cD=a7
a8:ex= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=int32(int64(ex)|int64(h))
cE=cD-1
if cE!=0{aq=aq+4
cD=cE
goto a8
}
a8=g+a7
goto a6
aW:a9=(0-P)&3
if a9!=0{goto a9
}
cN=g
ba:if 3<=uint32(g^63){goto bb
}
bc:bb=ap+1
goto aX
a9:ar=j+g<<2
cL=a9
bd:eC= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=int32(int64(eC)|int64(h))
cM=cL-1
if cM!=0{ar=ar+4
cL=cM
goto bd
}
cN=g+a9
goto ba
bb:ba=cN<<2
be:R=j+ba
eD= *_i32(a,uint32(R))
*_i32(a,uint32(R))=int32(int64(eD)|int64(h))
cO=R+4
eE= *_i32(a,uint32(cO))
*_i32(a,uint32(cO))=int32(int64(eE)|int64(h))
cP=R+8
eF= *_i32(a,uint32(cP))
*_i32(a,uint32(cP))=int32(int64(eF)|int64(h))
cQ=R+12
eG= *_i32(a,uint32(cQ))
*_i32(a,uint32(cQ))=int32(int64(eG)|int64(h))
cR=ba+16
if cR!=256{ba=cR
goto be
}
goto bc
aY:as= -1
if 32<=B{goto bf
}
cS=int32(int64(as<<(uint(B)%32))^int64(as))
bg:at=as<<(uint(bb)%32)&cS
bc=0
bh:S=j+bc
eH= *_i32(a,uint32(S))
*_i32(a,uint32(S))=eH|at
cT=S+4
eI= *_i32(a,uint32(cT))
*_i32(a,uint32(cT))=eI|at
cU=S+8
eJ= *_i32(a,uint32(cU))
*_i32(a,uint32(cU))=eJ|at
cV=S+12
eK= *_i32(a,uint32(cV))
*_i32(a,uint32(cV))=eK|at
cW=bc+16
if cW!=256{bc=cW
goto bh
}
goto aZ
bf:cS=as
goto bg
a0:C= -2147483648
goto a1
a2:t=j
cZ=cY
bi:eL= *_i32(a,uint32(t))
*_i32(a,uint32(t))=eL|C
c0=4
c1=t+c0
eM= *_i32(a,uint32(c1))
*_i32(a,uint32(c1))=eM|C
c2=t+8
eN= *_i32(a,uint32(c2))
*_i32(a,uint32(c2))=eN|C
c3=t+12
eO= *_i32(a,uint32(c3))
*_i32(a,uint32(c3))=eO|C
bd=cZ+c0
if A&60!=bd{t=t+16
cZ=bd
goto bi
}
if cX==0{goto d
}
c4=bd
goto a3
al:dc=1114112
dd=be
goto am
an:bf=0
bj:ax=bf+b
de=ax+264
eU= *_i32(a,uint32(de))
ay=3
*_i32(a,uint32(de))=eU|ay
df=ax+268
eV= *_i32(a,uint32(df))
*_i32(a,uint32(df))=eV|ay
dg=ax+272
eW= *_i32(a,uint32(dg))
*_i32(a,uint32(dg))=eW|ay
dh=ax+276
eX= *_i32(a,uint32(dh))
*_i32(a,uint32(dh))=eX|ay
di=bf+16
if di!=256{bf=di
goto bj
}
bg=0
bk:az=bg+b
dj=az+520
eY= *_i32(a,uint32(dj))
aA=1
*_i32(a,uint32(dj))=eY|aA
dk=az+524
eZ= *_i32(a,uint32(dk))
*_i32(a,uint32(dk))=eZ|aA
dl=az+528
e0= *_i32(a,uint32(dl))
*_i32(a,uint32(dl))=e0|aA
dm=az+532
e1= *_i32(a,uint32(dm))
*_i32(a,uint32(dm))=e1|aA
dn=bg+16
if dn!=128{bg=dn
goto bk
}
bh=0
bl:aB=bh+b
do=aB+648
e2= *_i32(a,uint32(do))
aC= -536879105
aD=8192
*_i32(a,uint32(do))=e2&aC|aD
dp=aB+652
e3= *_i32(a,uint32(dp))
*_i32(a,uint32(dp))=e3&aC|aD
dq=aB+656
e4= *_i32(a,uint32(dq))
*_i32(a,uint32(dq))=e4&aC|aD
dr=aB+660
e5= *_i32(a,uint32(dr))
*_i32(a,uint32(dr))=e5&aC|aD
ds=bh+16
if ds!=128{bh=ds
goto bl
}
goto l
goto l
}
func Fn35456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aM,bE,bF,bG,an,h,ao,aN,ap,aO,aP,aQ,aR,f,i,K int32
var d,L,aS,g,j,N,aT,aU,aV,l,o,b,bH,bI,bJ,aW int32
var aX,aY,aZ,x,bK,p,bL,a0,a1,a2,O,aq,bM,P,Q,a3 int32
var B,a4,a5,ar,bN,as,bO,a6,R,a7,at,bP,S,T,a8,C int32
var q,au,bQ,av,bR,U,a9,ba,aw,bS,V,W,bb,D,r,n int32
var s,c,bT,bU,bV,bc,bd,be,bf,y,bW,t,bX,bg,bh,bi int32
var X,ax,bY,Y,Z,bj,E,bk,bl,ay,bZ,az,b0,bm,aa,bn int32
var aA,b1,ab,ac,bo,F,u,aB,b2,aC,b3,ad,bp,bq,aD,b4 int32
var ae,af,br,G,v,e,aE,bs,b5,bt,ag,bu,b6,b7,aF,b8 int32
var bv,ah,b9,ca,cb,cc,z,bw,ai,H,bx,A,k,by,aj,aG int32
var bz,aH,cd,ce,cf,cg,aI,ch,aJ,I,ci,bA,ak,bB,bC,aK int32
var cj,al,am,bD,J,aL,ck,cl,cm,cn,w int32
_,_,_,_,_,_,_,_,_,_,_,_,_=bM,bN,bP,bQ,bS,bY,bZ,b1,b2,b4,cb,cj,cm
aM=0
bE=m.G0
bF=m.G4
if bE-bF<65536{goto s
}
bG=m.G0
an=bG-320
m.G0=an
if 0<l2{goto t
}
if 0<=l2{w=aM
goto b
}
aE=0
u:bs=aE+2
b5=int32(*_u16(a,uint32(l1+aE)))
if b5!=0{aE=bs
goto u
}
bt=(bs-2)>>1
if bt==0{w=aM
goto b
}
ag=bt
v:bu= *_i32(a,uint32(l0)+48)
if bu!=0{goto w
}
aF= *_i32(a,uint32(l0)+44)
if aF==0{goto n
}
b8= *_i32(a,uint32(aF)+4)
if b8==0{goto n
}
if l3!=0{goto x
}
bv=25
y:ah=Fn35493(m,an,l0,aF,bv)
a=m.M
b9=m.ExcPending
if b9!=0{goto e
}
ca= *_i32(a,uint32(ah)+180)
if ca!=0{goto z
}
cb=Fn35494(m,ah)
a=m.M
cc=m.ExcPending
if cc!=0{goto e
}
n:z=ag
A:bw=1
ai=z-bw
H=int32(*_u16(a,uint32(l1+ai<<(uint(bw)%32))))
if z<2{A=ai
k=H
goto m
}
if H&64512!=56320{A=ai
k=H
goto m
}
bx=int32(*_u16(a,uint32(l1+z<<1-4)))
if bx&64512!=55296{A=ai
k=H
goto m
}
A=z-2
k=H+bx<<10-56613888
m:by= *_i32(a,uint32(l0)+24)
if by==0{goto B
}
aH=by
C:cd= *_i32(a,uint32(aH))
ce= *_i32(a,uint32(cd)+8)
cf=m.T0[ce].(func(*base.Module,int32,int32)int32)(m,aH,k)
a=m.M
cg=m.ExcPending
if cg!=0{goto e
}
aL=cf
o:if aL!=base.B2i32(l3!=0){w=z
goto b
}
if 0<A{z=A
goto A
}
w=A
b:m.G0=an+320
return w
s:base.Wasm_trap_unreachable()
for{}
t:h= *_i32(a,uint32(l0)+24)
if h==0{ag=l2
goto v
}
ao=1
aN=l1+l2<<(uint(ao)%32)
ap=4
aO=h+ap
aP=h+264
aQ=h+776
aR=h+520
f= *_i32(a,uint32(h)+832)
i= *_i32(a,uint32(h)+828)
K=(f+i)>>(uint(ao)%32)
d= *_i32(a,uint32(h)+848)
L=2
aS=d+i<<(uint(L)%32)
g= *_i32(a,uint32(h)+844)
j= *_i32(a,uint32(h)+840)
N=(g+j)>>(uint(ao)%32)
aT=d+j<<(uint(L)%32)
aU=d+f<<(uint(L)%32)-ap
aV=d+g<<(uint(L)%32)-ap
if l3==0{goto D
}
n=aN
E:s=n-2
c=int32(*_u16(a,uint32(s)))
if uint32(c)<=255{goto F
}
if uint32(c)<=2047{goto G
}
if uint32((c- -8192)&65535)<=63487{goto H
}
if uint32(c)<56320{goto p
}
if s==l1{goto p
}
bk=n-4
bl=int32(*_u16(a,uint32(bk)))
if 64511<uint32((bl+9216)&65535){goto I
}
p:ay= *_i32(a,uint32(aS))
bZ=base.B2i32(c<ay)
if c<ay{goto J
}
az=f
K:if c<ay{F=az
goto f
}
if f<=i{F=az
goto f
}
b0= *_i32(a,uint32(aU))
if b0<=c{F=f
goto f
}
if i==K{F=f
goto f
}
bm=f
aa=K
bn=i
L:aA= *_i32(a,uint32(d+aa<<2))
b1=base.B2i32(c<aA)
if c<aA{goto M
}
ab=aa
N:if c<aA{goto O
}
ac=bm
P:bo=(ab+ac)>>1
if ab!=bo{bm=ac
aa=bo
bn=ab
goto L
}
F=ac
f:if F&1!=0{v=s
goto c
}
e=n
a:w=(e-l1)>>1
goto b
q:e=l1
goto a
D:l=aN
Q:o=l-2
b=int32(*_u16(a,uint32(o)))
if uint32(b)<=255{goto R
}
if uint32(b)<=2047{goto S
}
if uint32((b- -8192)&65535)<=63487{goto T
}
if uint32(b)<56320{goto r
}
if o==l1{goto r
}
a4=l-4
a5=int32(*_u16(a,uint32(a4)))
if 64511<uint32((a5+9216)&65535){goto U
}
r:ar= *_i32(a,uint32(aS))
bN=base.B2i32(b<ar)
if b<ar{goto V
}
as=f
W:if b<ar{C=as
goto g
}
if f<=i{C=as
goto g
}
bO= *_i32(a,uint32(aU))
if bO<=b{C=f
goto g
}
if i==K{C=f
goto g
}
a6=f
R=K
a7=i
X:at= *_i32(a,uint32(d+R<<2))
bP=base.B2i32(b<at)
if b<at{goto Y
}
S=R
Z:if b<at{goto aa
}
T=a6
ab:a8=(S+T)>>1
if S!=a8{a6=T
R=a8
a7=S
goto X
}
C=T
g:if C&1==0{r=o
goto d
}
e=l
goto a
d:if r!=l1{l=r
goto Q
}
goto q
R:bH=int32(*_u8(a,uint32(b+aO)))
if bH==0{r=o
goto d
}
e=l
goto a
S:bI= *_i32(a,uint32(aP+b&63<<2))
if int32(uint32(bI)>>(uint(int32(uint32(b)>>6))%32))&1==0{r=o
goto d
}
e=l
goto a
T:bJ= *_i32(a,uint32(aR+int32(uint32(b)>>4)&252))
aW=int32(uint32(b)>>12)
aX=int32(uint32(bJ)>>(uint(aW)%32))&65537
if uint32(aX)<=1{goto ac
}
aY=2
aZ=aQ+aW<<(uint(aY)%32)
x= *_i32(a,uint32(aZ))
bK= *_i32(a,uint32(d+x<<(uint(aY)%32)))
if b<bK{goto ad
}
p= *_i32(a,uint32(aZ)+4)
if p<=x{B=p
goto h
}
bL= *_i32(a,uint32(d+p<<2-4))
if bL<=b{B=p
goto h
}
a0=(p+x)>>1
if a0==x{B=p
goto h
}
a1=p
a2=x
O=a0
ae:aq= *_i32(a,uint32(d+O<<2))
bM=base.B2i32(b<aq)
if b<aq{goto af
}
P=O
ag:if b<aq{goto ah
}
Q=a1
ai:a3=(P+Q)>>1
if P!=a3{a1=Q
a2=P
O=a3
goto ae
}
B=Q
h:if B&1==0{r=o
goto d
}
e=l
goto a
ac:if aX==0{r=o
goto d
}
e=l
goto a
ad:B=x
goto h
af:P=a2
goto ag
ah:Q=O
goto ai
U:q=b+a5<<10-56613888
au= *_i32(a,uint32(aT))
bQ=base.B2i32(q<au)
if q<au{goto aj
}
av=g
ak:if q<au{D=av
goto i
}
if g<=j{D=av
goto i
}
bR= *_i32(a,uint32(aV))
if bR<=q{D=g
goto i
}
if j==N{D=g
goto i
}
U=N
a9=g
ba=j
al:aw= *_i32(a,uint32(d+U<<2))
bS=base.B2i32(q<aw)
if q<aw{goto am
}
V=U
an:if q<aw{goto ao
}
W=a9
ap:bb=(V+W)>>1
if V!=bb{U=bb
a9=W
ba=V
goto al
}
D=W
i:if D&1!=0{e=l
goto a
}
r=a4
goto d
V:as=i
goto W
Y:S=a7
goto Z
aa:T=R
goto ab
aj:av=j
goto ak
am:V=ba
goto an
ao:W=U
goto ap
c:if v!=l1{n=v
goto E
}
goto q
F:bT=int32(*_u8(a,uint32(c+aO)))
if bT!=0{v=s
goto c
}
e=n
goto a
G:bU= *_i32(a,uint32(aP+c&63<<2))
if int32(uint32(bU)>>(uint(int32(uint32(c)>>6))%32))&1!=0{v=s
goto c
}
e=n
goto a
H:bV= *_i32(a,uint32(aR+int32(uint32(c)>>4)&252))
bc=int32(uint32(c)>>12)
bd=int32(uint32(bV)>>(uint(bc)%32))&65537
if uint32(bd)<=1{goto aq
}
be=2
bf=aQ+bc<<(uint(be)%32)
y= *_i32(a,uint32(bf))
bW= *_i32(a,uint32(d+y<<(uint(be)%32)))
if c<bW{goto ar
}
t= *_i32(a,uint32(bf)+4)
if t<=y{E=t
goto j
}
bX= *_i32(a,uint32(d+t<<2-4))
if bX<=c{E=t
goto j
}
bg=(t+y)>>1
if bg==y{E=t
goto j
}
bh=t
bi=y
X=bg
as:ax= *_i32(a,uint32(d+X<<2))
bY=base.B2i32(c<ax)
if c<ax{goto at
}
Y=X
au:if c<ax{goto av
}
Z=bh
aw:bj=(Y+Z)>>1
if Y!=bj{bh=Z
bi=Y
X=bj
goto as
}
E=Z
j:if E&1!=0{v=s
goto c
}
e=n
goto a
aq:if bd!=0{v=s
goto c
}
e=n
goto a
ar:E=y
goto j
at:Y=bi
goto au
av:Z=X
goto aw
I:u=c+bl<<10-56613888
aB= *_i32(a,uint32(aT))
b2=base.B2i32(u<aB)
if u<aB{goto ax
}
aC=g
ay:if u<aB{G=aC
goto k
}
if g<=j{G=aC
goto k
}
b3= *_i32(a,uint32(aV))
if b3<=u{G=g
goto k
}
if j==N{G=g
goto k
}
ad=N
bp=g
bq=j
az:aD= *_i32(a,uint32(d+ad<<2))
b4=base.B2i32(u<aD)
if u<aD{goto aA
}
ae=ad
aB:if u<aD{goto aC
}
af=bp
aD:br=(ae+af)>>1
if ae!=br{ad=br
bp=af
bq=ae
goto az
}
G=af
k:if G&1==0{e=n
goto a
}
v=bk
goto c
J:az=i
goto K
M:ab=bn
goto N
O:ac=aa
goto P
ax:aC=j
goto ay
aA:ae=bq
goto aB
aC:af=ad
goto aD
w:b6=Fn35496(m,bu,l1,ag,l3)
a=m.M
b7=m.ExcPending
if b7==0{w=b6
goto b
}
e:return 0
z:ck=Fn35496(m,ah,l1,ag,l3)
a=m.M
cl=m.ExcPending
if cl!=0{goto e
}
cm=Fn35494(m,ah)
a=m.M
cn=m.ExcPending
if cn!=0{goto e
}
w=ck
goto b
x:bv=26
goto y
aE:if 1114111<k{aL=0
goto o
}
aI= *_i32(a,uint32(aj)+8)
ch= *_i32(a,uint32(aI))
if k<ch{J=0
goto l
}
aJ= *_i32(a,uint32(aj)+16)
I=aJ-1
if aJ<2{J=I
goto l
}
ci= *_i32(a,uint32(aI+aJ<<2-8))
if ci<=k{J=I
goto l
}
bA=int32(uint32(I)>>1)
if bA==0{J=I
goto l
}
ak=bA
bB=0
bC=I
aF:aK= *_i32(a,uint32(aI+ak<<2))
cj=base.B2i32(k<aK)
if k<aK{goto aG
}
al=ak
aH:if k<aK{goto aI
}
am=bC
aJ:bD=int32(uint32(al+am)>>1)
if al!=bD{ak=bD
bB=al
bC=am
goto aF
}
J=am
l:aL=J&1
goto o
B:aj=l0
aK:aG= *_i32(a,uint32(aj)+48)
if aG==0{goto aE
}
bz= *_i32(a,uint32(aG)+28)
if bz==0{aj=aG+4
goto aK
}
aH=bz
goto C
aG:al=bB
goto aH
aI:am=ak
goto aJ
}
func Fn35457(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Y,bu,bv,bw,Z,e,b,aa,az,ab,ac,aA,bx,aB,ad,aC int32
var ae,af,aD,by,aE,ag,aF,ah,ai,aj,aG,G,aH,aI,aJ,aK int32
var aL,bz,H,bA,aM,i,j,aN,u,I,v,aO,bB,ak,aP,w int32
var aQ,bC,al,aR,l,d,aS,am,bD,x,bE,aT,bF,an,aU,y int32
var ao,aV,aW,q,bG,n,bH,aX,aY,aZ,J,ap,bI,K,L,a0 int32
var z,bJ,a1,bK,a2,a3,o,A,aq,r,bL,bM,a4,a5,a6,N int32
var ar,bN,O,P,a7,B,bO,a8,bP,a9,bQ,bR,s,C,g,ba int32
var k,bb,bS,bT,as,bU,bc,Q,bV,bW,bX,bY,D,h,t,R int32
var bd,bZ,be,bf,b0,bg,S,b1,bh,bi,bj,bk,bl,T,bm,b2 int32
var bn,f,c,bo,U,at,bp,au,b3,b4,b5,b6,av,b7,aw,E int32
var b8,bq,V,br,bs,ax,b9,W,X,bt,F,ay,ca,cb,cc,cd int32
var p int32
_,_,_,_,_=bI,bN,bX,b9,cc
Y=0
bu=m.G0
bv=m.G4
if bu-bv<65536{goto q
}
bw=m.G0
Z=bw-320
m.G0=Z
if 0<l2{goto r
}
if 0<=l2{p=Y
goto d
}
ba=Fn37997(m,l1)
a=m.M
if ba==0{p=Y
goto d
}
k=ba
s:bb= *_i32(a,uint32(l0)+48)
if bb!=0{goto t
}
as= *_i32(a,uint32(l0)+44)
if as==0{goto n
}
bU= *_i32(a,uint32(as)+4)
if bU==0{goto n
}
if l3!=0{goto u
}
bc=37
v:Q=Fn35493(m,Z,l0,as,bc)
a=m.M
bV=m.ExcPending
if bV!=0{goto f
}
bW= *_i32(a,uint32(Q)+184)
if bW!=0{goto w
}
bX=Fn35494(m,Q)
a=m.M
bY=m.ExcPending
if bY!=0{goto f
}
n:D=Y
x:h=D+1
t=int32(*_i8(a,uint32(l1+D)))
R=t&255
if 0<=t{f=h
c=R
goto b
}
if k==h{goto k
}
if 4294967264<=uint32(t){goto y
}
if uint32(t)<4294967234{goto z
}
T=h
bm=R&31
A:b2=int32(*_u8(a,uint32(l1+T)))
bn=(b2^ -128)&255
if 63<uint32(bn){goto B
}
f=T+1
c=bm<<6|bn
b:bo= *_i32(a,uint32(l0)+24)
if bo==0{goto C
}
au=bo
D:b3= *_i32(a,uint32(au))
b4= *_i32(a,uint32(b3)+8)
b5=m.T0[b4].(func(*base.Module,int32,int32)int32)(m,au,c)
a=m.M
b6=m.ExcPending
if b6!=0{goto f
}
ay=b5
o:if ay!=base.B2i32(l3!=0){p=D
goto d
}
if f<k{D=f
goto x
}
p=f
d:m.G0=Z+320
return p
q:base.Wasm_trap_unreachable()
for{}
r:e= *_i32(a,uint32(l0)+24)
if e==0{k=l2
goto s
}
b=l1+l2
aa=int32(*_i8(a,uint32(l1)))
if 0<=aa{goto E
}
ai=l1
aj=l2
F:aG=0
G=base.B2i32(l3!=aG)
aH=b-1
aI=int32(*_i8(a,uint32(aH)))
if aG<=aI{goto G
}
if 4294967231<uint32(aI){H=aH
goto l
}
if aj<2{goto H
}
aJ=b-2
aK=int32(*_u8(a,uint32(aJ)))
if 223<uint32(aK){H=aJ
goto l
}
if-65<base.I32_extend8_s(aK){goto I
}
if aj==2{goto J
}
aL=b-3
bz=int32(*_u8(a,uint32(aL)))
if 240<=uint32(bz){H=aL
goto l
}
i=b
j=b
g:if uint32(i)<=uint32(ai){g=j
goto a
}
aN=e+4
u=ai
K:I=int32(*_i8(a,uint32(u)))
if I<0{l=I
d=u
goto p
}
if l3==0{goto L
}
v=u+1
aO=I
M:bB=int32(*_u8(a,uint32(aN+aO&255)))
if bB==0{goto N
}
if i==v{g=j
goto a
}
ak=int32(*_i8(a,uint32(v)))
aP=v+1
if 0<=ak{v=aP
aO=ak
goto M
}
l=ak
d=aP-1
p:aS=l&255
am=d+1
if 4294967264<=uint32(l){goto O
}
if uint32(l)<4294967232{goto c
}
bP=int32(*_u8(a,uint32(am)))
a9=(bP^ -128)&255
if 63<uint32(a9){goto c
}
bQ= *_i32(a,uint32(e+264+a9<<2))
if(int32(uint32(bQ)>>(uint(aS)%32))^base.B2i32(l3!=0))&1!=0{s=d
goto e
}
C=d+2
m:if uint32(C)<uint32(i){u=C
goto K
}
g=j
a:p=g-l1
goto d
E:az=e+4
if l3!=0{goto P
}
ae=l2-1
af=l1
aD=aa
Q:by=int32(*_u8(a,uint32(az+aD&255)))
if by!=0{g=af
goto a
}
if ae==0{g=b
goto a
}
aE=1
ag=af+aE
aF=int32(*_i8(a,uint32(ag)))
if 0<=aF{ae=ae-aE
af=ag
aD=aF
goto Q
}
ah=ag
R:ai=ah
aj=b-ah
goto F
P:ab=l2-1
ac=l1
aA=aa
S:bx=int32(*_u8(a,uint32(az+aA&255)))
if bx==0{g=ac
goto a
}
if ab==0{g=b
goto a
}
aB=1
ad=ac+aB
aC=int32(*_i8(a,uint32(ad)))
if 0<=aC{ab=ab-aB
ac=ad
aA=aC
goto S
}
ah=ad
goto R
G:i=b
j=b
goto g
l:bA=int32(*_i8(a,uint32(e)+260))
if bA==G{goto T
}
aM=H
U:i=H
j=aM
goto g
H:i=b
j=b
goto g
I:i=b
j=b
goto g
J:i=b
j=b
goto g
T:aM=b
goto U
e:g=s
goto a
V:s=w-1
goto e
L:w=u+1
aQ=I
W:bC=int32(*_u8(a,uint32(aN+aQ&255)))
if bC!=0{goto V
}
if i!=w{goto X
}
g=j
goto a
N:g=v-1
goto a
Y:l=al
d=aR-1
goto p
X:al=int32(*_i8(a,uint32(w)))
aR=w+1
if al<0{goto Y
}
w=aR
aQ=al
goto W
c:bR=int32(*_i8(a,uint32(e)+260))
if bR==G{C=am
goto m
}
s=d
goto e
O:bD=int32(*_u8(a,uint32(am)))
x=bD^128
if uint32(l)<=4294967279{goto Z
}
if 63<uint32(x){goto c
}
bJ=int32(*_u8(a,uint32(d)+2))
a1=bJ^128
if 63<uint32(a1){goto c
}
bK=int32(*_u8(a,uint32(d)+3))
a2=(bK^ -128)&255
if 63<uint32(a2){goto c
}
a3=aS<<18+x<<12
if uint32(a3-62980096)<=1048575{goto aa
}
bO=int32(*_u8(a,uint32(e)+260))
a8=bO
ab:if base.I32_extend8_s(a8)!=G{s=d
goto e
}
C=d+4
goto m
Z:if 63<uint32(x){goto c
}
bE=int32(*_u8(a,uint32(d)+2))
aT=bE^128
if 63<uint32(aT){goto c
}
bF= *_i32(a,uint32(e+520+x<<2))
an=l&15
aU=int32(uint32(bF)>>(uint(an)%32))&65537
if uint32(aU)<=1{goto ac
}
y=x<<6|an<<12|aT
ao= *_i32(a,uint32(e)+848)
aV=2
aW=e+776+an<<(uint(aV)%32)
q= *_i32(a,uint32(aW))
bG= *_i32(a,uint32(ao+q<<(uint(aV)%32)))
if y<bG{goto ad
}
n= *_i32(a,uint32(aW)+4)
if n<=q{z=n
goto h
}
bH= *_i32(a,uint32(ao+n<<2-4))
if bH<=y{z=n
goto h
}
aX=(n+q)>>1
if aX==q{z=n
goto h
}
aY=n
aZ=q
J=aX
ae:ap= *_i32(a,uint32(ao+J<<2))
bI=base.B2i32(y<ap)
if y<ap{goto af
}
K=J
ag:if y<ap{goto ah
}
L=aY
ai:a0=(K+L)>>1
if K!=a0{aY=L
aZ=K
J=a0
goto ae
}
z=L
h:if(base.B2i32(l3!=0)^z)&1!=0{s=d
goto e
}
aj:C=d+3
goto m
ac:if aU==G{goto aj
}
s=d
goto e
ad:z=q
goto h
af:K=aZ
goto ag
ah:L=J
goto ai
aa:o= *_i32(a,uint32(e)+844)
A=a3-62914560|(a1<<6|a2)
aq= *_i32(a,uint32(e)+848)
r= *_i32(a,uint32(e)+840)
bL= *_i32(a,uint32(aq+r<<2))
if A<bL{goto ak
}
if o<=r{B=o
goto i
}
bM= *_i32(a,uint32(aq+o<<2-4))
if bM<=A{B=o
goto i
}
a4=(o+r)>>1
if a4==r{B=o
goto i
}
a5=o
a6=r
N=a4
al:ar= *_i32(a,uint32(aq+N<<2))
bN=base.B2i32(A<ar)
if A<ar{goto am
}
O=N
an:if A<ar{goto ao
}
P=a5
ap:a7=(O+P)>>1
if O!=a7{a5=P
a6=O
N=a7
goto al
}
B=P
i:a8=B&1
goto ab
ak:B=r
goto i
am:O=a6
goto an
ao:P=N
goto ap
t:bS=Fn35497(m,bb,l1,k,l3)
a=m.M
bT=m.ExcPending
if bT==0{p=bS
goto d
}
f:return 0
w:ca=Fn35497(m,Q,l1,k,l3)
a=m.M
cb=m.ExcPending
if cb!=0{goto f
}
cc=Fn35494(m,Q)
a=m.M
cd=m.ExcPending
if cd!=0{goto f
}
p=ca
goto d
u:bc=38
goto v
k:f=k
c=65533
goto b
y:if uint32(t)<=4294967279{goto aq
}
if 4294967284<uint32(t){goto ar
}
bf=int32(*_u8(a,uint32(l1+h)))
b0=int32(*_i8(a,uint32(int32(uint32(bf)>>4))+uint32(_consts[339])))
bg=R-240
if int32(uint32(b0)>>(uint(bg)%32))&1==0{goto as
}
S=D+2
if S==k{goto k
}
b1=int32(*_u8(a,uint32(l1+S)))
bh=b1^ -128
if 63<uint32(bh&255){goto at
}
bi=bh
bj=S
bk=bf&63|bg<<6
au:bl=bj+1
if bl==k{goto k
}
T=bl
bm=bi&255|bk<<6
goto A
aq:bd=R&15
bZ=int32(*_u8(a,uint32(bd)+uint32(_consts[340])))
be=int32(*_u8(a,uint32(l1+h)))
if int32(uint32(bZ)>>(uint(int32(uint32(be)>>5))%32))&1!=0{bi=be&63
bj=h
bk=bd
goto au
}
f=h
c=65533
goto b
ar:f=h
c=65533
goto b
as:f=h
c=65533
goto b
at:f=S
c=65533
goto b
z:f=h
c=65533
goto b
B:f=T
c=65533
goto b
av:if 1114111<c{ay=0
goto o
}
av= *_i32(a,uint32(U)+8)
b7= *_i32(a,uint32(av))
if c<b7{F=0
goto j
}
aw= *_i32(a,uint32(U)+16)
E=aw-1
if aw<2{F=E
goto j
}
b8= *_i32(a,uint32(av+aw<<2-8))
if b8<=c{F=E
goto j
}
bq=int32(uint32(E)>>1)
if bq==0{F=E
goto j
}
V=bq
br=E
bs=0
aw:ax= *_i32(a,uint32(av+V<<2))
b9=base.B2i32(c<ax)
if c<ax{goto ax
}
W=V
ay:if c<ax{goto az
}
X=br
aA:bt=int32(uint32(W+X)>>1)
if W!=bt{V=bt
br=X
bs=W
goto aw
}
F=X
j:ay=F&1
goto o
C:U=l0
aB:at= *_i32(a,uint32(U)+48)
if at==0{goto av
}
bp= *_i32(a,uint32(at)+28)
if bp==0{U=at+4
goto aB
}
au=bp
goto D
ax:W=bs
goto ay
az:X=V
goto aA
}
func Fn35458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ar,bf,bg,bh,o,e,bi,p,as,at,D,u,au,E,av,v int32
var bj,aw,Z,ax,w,bk,ay,aa,ab,az,x,aA,q,y,F,G int32
var c,aB,aC,aD,bl,aE,H,h,aF,bm,bn,aG,aH,bo,aI,ac int32
var b,bp,aJ,aK,ad,aL,aM,r,bq,i,br,aN,aO,aP,I,ae int32
var bs,J,K,aQ,z,af,s,bt,j,bu,aR,aS,aT,L,ag,bv int32
var N,O,aU,A,bw,aV,aW,f,aX,P,aY,bx,by,ah,bz,aZ int32
var Q,bA,bB,bC,bD,ai,a0,k,t,R,S,d,a1,a2,a3,bE int32
var a4,T,l,a5,bF,bG,a6,a7,bH,a8,aj,U,g,a9,V,ak int32
var ba,al,bI,bJ,bK,bL,am,bM,an,B,bN,bb,W,bc,bd,ao int32
var bO,X,Y,be,C,ap,aq,bP,bQ,bR,bS,n int32
_,_,_,_,_=bs,bv,bC,bO,bR
ar=0
bf=m.G0
bg=m.G4
if bf-bg<65536{goto r
}
bh=m.G0
o=bh-336
m.G0=o
if 0<l2{goto s
}
if 0<=l2{n=ar
goto d
}
aX=Fn37997(m,l1)
a=m.M
if aX==0{n=ar
goto d
}
P=aX
t:aY= *_i32(a,uint32(l0)+48)
if aY!=0{goto u
}
ah= *_i32(a,uint32(l0)+44)
if ah==0{goto l
}
bz= *_i32(a,uint32(ah)+4)
if bz==0{goto l
}
if l3!=0{goto v
}
aZ=21
w:Q=Fn35493(m,o+12,l0,ah,aZ)
a=m.M
bA=m.ExcPending
if bA!=0{goto e
}
bB= *_i32(a,uint32(Q)+184)
if bB!=0{goto x
}
bC=Fn35494(m,Q)
a=m.M
bD=m.ExcPending
if bD!=0{goto e
}
l:ai=P
y:a0=ai-1
*_i32(a,uint32(o)+332)=a0
k=int32(*_u8(a,uint32(l1+a0)))
if base.I32_extend8_s(k)<0{goto z
}
g=k
A:a9= *_i32(a,uint32(l0)+24)
if a9==0{goto B
}
al=a9
C:bI= *_i32(a,uint32(al))
bJ= *_i32(a,uint32(bI)+8)
bK=m.T0[bJ].(func(*base.Module,int32,int32)int32)(m,al,g)
a=m.M
bL=m.ExcPending
if bL!=0{goto e
}
ap=bK
m:if ap!=base.B2i32(l3!=0){n=ai
goto d
}
aq= *_i32(a,uint32(o)+332)
if 0<aq{ai=aq
goto y
}
n=aq
d:m.G0=o+336
return n
r:base.Wasm_trap_unreachable()
for{}
s:e= *_i32(a,uint32(l0)+24)
if e==0{P=l2
goto t
}
bi=m.G0
p=bi-16
m.G0=p
as=l1-2
at=e+4
D=base.B2i32(l3!=0)
u=l2
D:au=u-1
*_i32(a,uint32(p)+12)=au
E=int32(*_i8(a,uint32(au+l1)))
if E<0{goto E
}
if l3!=0{goto F
}
ax=E
w=u
G:bk=int32(*_u8(a,uint32(at+ax&255)))
if bk!=0{goto H
}
if w!=1{goto I
}
f=0
c:m.G0=p+16
n=f
goto d
n:q=p+12
y=aA&255
if y&192!=128{goto a
}
F= *_i32(a,uint32(q))
if F<=0{goto a
}
G=F-1
c=int32(*_u8(a,uint32(l1+G)))
if uint32((c+62)&255)<=50{goto J
}
if G<=0{goto a
}
if-65<base.I32_extend8_s(c){goto a
}
aE=y&63
H=F-2
h=int32(*_u8(a,uint32(l1+H)))
if uint32((h+32)&255)<=20{goto K
}
if H<=0{goto a
}
if-65<base.I32_extend8_s(h){goto a
}
aG=F-3
aH=int32(*_u8(a,uint32(l1+aG)))
if 4<uint32((aH+16)&255){goto a
}
bo=int32(*_u8(a,uint32(int32(uint32(h)>>4))+uint32(_consts[341])))
aI=aH&7
if int32(uint32(bo)>>(uint(aI)%32))&1==0{goto a
}
*_i32(a,uint32(q))=aG
ac=h<<12&258048|aI<<18|(c<<6&4032|aE)
o:b=ac
i:if 2048<=b{goto L
}
bw= *_i32(a,uint32(e+264+b&63<<2))
if(D^int32(uint32(bw)>>(uint(b>>6)%32)))&1!=0{f=x
goto c
}
j:aV=0
aW= *_i32(a,uint32(p)+12)
if aV<aW{u=aW
goto D
}
f=aV
goto c
E:x=u
aA=E
goto n
p: *_i32(a,uint32(p)+12)=ab-1
x=ab
aA=az
goto n
F:av=E
v=u
M:bj=int32(*_u8(a,uint32(at+av&255)))
if bj==0{goto N
}
if v==1{goto O
}
aw=v-1
Z=int32(*_i8(a,uint32(v+as)))
if 0<=Z{av=Z
v=aw
goto M
}
ab=aw
az=Z
goto p
N:f=v
goto c
O:f=0
goto c
H:f=w
goto c
I:ay=w-1
aa=int32(*_i8(a,uint32(w+as)))
if aa<0{ab=ay
az=aa
goto p
}
ax=aa
w=ay
goto G
P:ac=65533
goto o
a:goto P
J:if uint32(c)<=223{goto Q
}
if uint32(c)<=239{goto R
}
aC=c&7
aD=int32(uint32(y)>>4)&11+26275337
S:bl=int32(*_u8(a,uint32(aD)))
if int32(uint32(bl)>>(uint(aC)%32))&1==0{goto a
}
*_i32(a,uint32(q))=G
b=65533
goto i
Q: *_i32(a,uint32(q))=G
b=y&63|c<<6-12288
goto i
R:aB=5
aC=int32(uint32(y)>>(uint(aB)%32))&aB
aD=c&15+9432376
goto S
K:if uint32(h)<=239{goto T
}
bn=int32(*_u8(a,uint32(int32(uint32(c)>>4))+uint32(_consts[341])))
if int32(uint32(bn)>>(uint(h&7)%32))&1==0{goto a
}
*_i32(a,uint32(q))=H
b=65533
goto i
T:aF=h&15
bm=int32(*_u8(a,uint32(aF)+uint32(_consts[340])))
if int32(uint32(bm)>>(uint(int32(uint32(c)>>5))%32))&1==0{goto a
}
*_i32(a,uint32(q))=H
ac=c<<6&4032|aF<<12|aE
goto o
L:if uint32(b)<=65535{goto U
}
af= *_i32(a,uint32(e)+848)
s= *_i32(a,uint32(e)+840)
bt= *_i32(a,uint32(af+s<<2))
if b<bt{goto V
}
j= *_i32(a,uint32(e)+844)
if j<=s{A=j
goto f
}
bu= *_i32(a,uint32(af+j<<2-4))
if bu<=b{A=j
goto f
}
aR=(s+j)>>1
if aR==s{A=j
goto f
}
aS=s
aT=j
L=aR
W:ag= *_i32(a,uint32(af+L<<2))
bv=base.B2i32(b<ag)
if b<ag{goto X
}
N=L
Y:if b<ag{goto Z
}
O=aT
aa:aU=(N+O)>>1
if N!=aU{aS=N
aT=O
L=aU
goto W
}
A=O
f:if(A^D)&1==0{goto j
}
f=x
goto c
U:bp= *_i32(a,uint32(e+520+int32(uint32(b)>>4)&252))
aJ=int32(uint32(b)>>12)
aK=int32(uint32(bp)>>(uint(aJ)%32))&65537
if uint32(aK)<=1{goto ab
}
ad= *_i32(a,uint32(e)+848)
aL=2
aM=e+776+aJ<<(uint(aL)%32)
r= *_i32(a,uint32(aM))
bq= *_i32(a,uint32(ad+r<<(uint(aL)%32)))
if b<bq{goto ac
}
i= *_i32(a,uint32(aM)+4)
if i<=r{z=i
goto g
}
br= *_i32(a,uint32(ad+i<<2-4))
if br<=b{z=i
goto g
}
aN=(r+i)>>1
if aN==r{z=i
goto g
}
aO=r
aP=i
I=aN
ad:ae= *_i32(a,uint32(ad+I<<2))
bs=base.B2i32(b<ae)
if b<ae{goto ae
}
J=I
af:if b<ae{goto ag
}
K=aP
ah:aQ=(J+K)>>1
if J!=aQ{aO=J
aP=K
I=aQ
goto ad
}
z=K
g:if(z^D)&1==0{goto j
}
f=x
goto c
ab:if aK==D{goto j
}
f=x
goto c
ac:z=r
goto g
ae:J=aO
goto af
ag:K=I
goto ah
V:A=s
goto f
X:N=aS
goto Y
Z:O=L
goto aa
u:bx=Fn35499(m,aY,l1,P,l3)
a=m.M
by=m.ExcPending
if by==0{n=bx
goto d
}
e:return 0
x:bP=Fn35499(m,Q,l1,P,l3)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto e
}
bR=Fn35494(m,Q)
a=m.M
bS=m.ExcPending
if bS!=0{goto e
}
n=bP
goto d
v:aZ=22
goto w
z:t=o+332
if k&192!=128{goto b
}
R= *_i32(a,uint32(t))
if R<=0{goto b
}
S=R-1
d=int32(*_u8(a,uint32(l1+S)))
if uint32((d+62)&255)<=50{goto ai
}
if S<=0{goto b
}
if-65<base.I32_extend8_s(d){goto b
}
a4=k&63
T=R-2
l=int32(*_u8(a,uint32(l1+T)))
if uint32((l+32)&255)<=20{goto aj
}
if T<=0{goto b
}
if-65<base.I32_extend8_s(l){goto b
}
a6=R-3
a7=int32(*_u8(a,uint32(l1+a6)))
if 4<uint32((a7+16)&255){goto b
}
bH=int32(*_u8(a,uint32(int32(uint32(l)>>4))+uint32(_consts[341])))
a8=a7&7
if int32(uint32(bH)>>(uint(a8)%32))&1==0{goto b
}
*_i32(a,uint32(t))=a6
aj=l<<12&258048|a8<<18|(d<<6&4032|a4)
q:U=aj
k:g=U
goto A
ak:aj=65533
goto q
b:goto ak
ai:if uint32(d)<=223{goto al
}
if uint32(d)<=239{goto am
}
a2=d&7
a3=int32(uint32(k)>>4)&11+26275337
an:bE=int32(*_u8(a,uint32(a3)))
if int32(uint32(bE)>>(uint(a2)%32))&1==0{goto b
}
*_i32(a,uint32(t))=S
U=65533
goto k
al: *_i32(a,uint32(t))=S
U=k&63|d<<6-12288
goto k
am:a1=5
a2=int32(uint32(k)>>(uint(a1)%32))&a1
a3=d&15+9432376
goto an
aj:if uint32(l)<=239{goto ao
}
bG=int32(*_u8(a,uint32(int32(uint32(d)>>4))+uint32(_consts[341])))
if int32(uint32(bG)>>(uint(l&7)%32))&1==0{goto b
}
*_i32(a,uint32(t))=T
U=65533
goto k
ao:a5=l&15
bF=int32(*_u8(a,uint32(a5)+uint32(_consts[340])))
if int32(uint32(bF)>>(uint(int32(uint32(d)>>5))%32))&1==0{goto b
}
*_i32(a,uint32(t))=T
aj=d<<6&4032|a5<<12|a4
goto q
ap:if 1114111<g{ap=0
goto m
}
am= *_i32(a,uint32(V)+8)
bM= *_i32(a,uint32(am))
if g<bM{C=0
goto h
}
an= *_i32(a,uint32(V)+16)
B=an-1
if an<2{C=B
goto h
}
bN= *_i32(a,uint32(am+an<<2-8))
if bN<=g{C=B
goto h
}
bb=int32(uint32(B)>>1)
if bb==0{C=B
goto h
}
W=bb
bc=0
bd=B
aq:ao= *_i32(a,uint32(am+W<<2))
bO=base.B2i32(g<ao)
if g<ao{goto ar
}
X=W
as:if g<ao{goto at
}
Y=bd
au:be=int32(uint32(X+Y)>>1)
if X!=be{W=be
bc=X
bd=Y
goto aq
}
C=Y
h:ap=C&1
goto m
B:V=l0
av:ak= *_i32(a,uint32(V)+48)
if ak==0{goto ap
}
ba= *_i32(a,uint32(ak)+28)
if ba==0{V=ak+4
goto av
}
al=ba
goto C
ar:X=bc
goto as
at:Y=W
goto au
}
func Fn35493(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ad,a3,b,d,a4,a5,ae,a6,e,af,ag,q,I,ah,J,a7 int32
var a8,a9,n,ai,K,ba,z,bb,i,aj,bc,bd,be,r,A,ak int32
var al,am,B,bf,bg,o,an,bh,bi,bj,ao,bk,L,bl,N,C int32
var ap,O,bm,bn,aq,D,ar,as,at,au,av,s,t,E,F,P int32
var Q,R,aw,S,c,g,u,ax,T,bo,bp,bq,p,ay,U,br int32
var h,bs,f,V,bt,bu,az,aA,bv,bw,aB,aC,aD,bx,aE,aF int32
var by,bz,aG,W,bA,bB,aH,bC,j,aI,aJ,aK,bD,aL,bE,bF int32
var aM,aN,aO,aP,aQ,aR,k,v,aS,w,X,aT,bG,bH,Y,bI int32
var aU,bJ,bK,aV,aW,x,aX,y,Z,aY,bL,bM,aa,bN,aZ,bO int32
var bP,bQ,bR,a0,bS,bT,a1,bU,ab,bV,G,bW,H,bX,bY,bZ int32
var l,a2,b0,b1,b2,b3 int32
var ac int64
_,_,_,_=bi,bJ,bO,b2
ad=0
a3=m.G0
b=a3-16
m.G0=b
d=Fn35403(m,l0+4,ad,1114111)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ac=0
*_i64(a,uint32(l0)+164)=ac
*_i32(a,uint32(l0)+160)=l2
*_i32(a,uint32(l0)+156)=0
*_i64(a,uint32(l0)+172)=ac
*_i64(a,uint32(l0)+180)=ac
*_u8(a,uint32(l0)+188)=uint8(base.B2i32(l3==63))
Fn35443(m,d,l1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
ae=l3&1
if ae!=0{goto s
}
t:a6= *_i32(a,uint32(l0)+160)
e= *_i32(a,uint32(a6)+4)
if 0<e{goto u
}
v: *_i64(a,uint32(l0)+180)=0
d:m.G0=b+16
return l0
a:return 0
s: *_i32(a,uint32(l0)+156)=d
goto t
w:bh=int32(*_u8(a,uint32(l0)+188))
if bh==0{goto h
}
bi=Fn35455(m,d)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
ao=int32(*_u8(a,uint32(l0)+188))
if ao==0{goto h
}
bk= *_i32(a,uint32(l0)+176)
N=ao
C=bk+e<<3
i:if C<=128{goto x
}
O=Fn34278(m,C)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(af))=O
if O==0{goto y
}
bn=int32(*_u8(a,uint32(l0)+188))
aq=bn
D=O
z:if aq&255!=0{goto A
}
if l3&4!=0{goto B
}
s=D
C: *_i32(a,uint32(l0)+168)=s
t=s
E=s
F=s
D:P=l3&16
Q=l3&32
R=l3&2
aw=l3&4
S=0
c=S
g=S
u=S
E:ax= *_i32(a,uint32(l0)+160)
T=0
if c<T{p=T
goto j
}
bo= *_i32(a,uint32(ax)+4)
if bo<=c{p=T
goto j
}
bp= *_i32(a,uint32(ax)+12)
bq= *_i32(a,uint32(bp+c<<2))
p=bq
j:ay=int32(*_u16(a,uint32(p)+4))
U=base.I32_extend16_s(ay)
if ay&17!=0{h=0
goto k
}
if U&2!=0{h=p+6
goto k
}
br= *_i32(a,uint32(p)+16)
h=br
k:bs= *_i32(a,uint32(p)+8)
if U<0{goto F
}
f=U>>5
G:V=Fn35427(m,d,h,f,1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if f<=V{goto l
}
if f<=0{goto l
}
if l3&8==0{goto m
}
if R!=0{goto H
}
aD=0
*_u8(a,uint32(c+E))=uint8(aD)
bx= *_i32(a,uint32(l0)+168)
aE=aD
aF=bx
I: *_u8(a,uint32(aF+c))=uint8(aE)
m:if aw==0{k=g
goto n
}
by= *_i32(a,uint32(l0)+172)
bz= *_i32(a,uint32(l0)+176)
aG=0
*_i32(a,uint32(b)+12)=aG
*_i32(a,uint32(b)+8)=aG
W=by+g
Fn35786(m,W,bz-g,b+8,h,f,-1,b+12)
a=m.M
bA= *_i32(a,uint32(l0)+164)
bB= *_i32(a,uint32(b)+8)
aH=0
bC= *_i32(a,uint32(b)+12)
if bC<=aH{goto J
}
j=aH
K: *_i32(a,uint32(bA+u))=j
aI=j+g
if j==0{goto L
}
if R!=0{goto M
}
aO=0
*_u8(a,uint32(c+t))=uint8(aO)
aP=aO
N:aQ=aP
aR=F
O: *_u8(a,uint32(aR+c))=uint8(aQ)
k=aI
n:if ae==0{l=k
goto b
}
if Q==0{goto e
}
v=int32(*_u16(a,uint32(h)))
if f==1{w=v
goto f
}
if v&64512!=55296{w=v
goto f
}
aS=int32(*_u16(a,uint32(h)+2))
if aS&64512!=56320{w=v
goto f
}
w=v<<10+aS-56613888
f:X= *_i32(a,uint32(l0)+156)
if X!=d{goto P
}
aT=0
Q:if aT==0{goto R
}
aU=X
S:bJ=Fn35407(m,aU,w)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
e:if P==0{l=k
goto b
}
aV=h+f<<1
aW=2
x=int32(*_u16(a,uint32(aV-aW)))
if uint32(f)<uint32(aW){y=x
goto g
}
if x&64512!=56320{y=x
goto g
}
aX=int32(*_u16(a,uint32(aV-4)))
if aX&64512!=55296{y=x
goto g
}
y=x+aX<<10-56613888
g:Z= *_i32(a,uint32(l0)+156)
if Z!=d{goto T
}
aY=0
U:if aY==0{goto V
}
aZ=Z
W:bO=Fn35407(m,aZ,y)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
l=k
b:a2=c+1
if e!=a2{c=a2
g=l
u=u+4
goto E
}
b0=int32(*_u8(a,uint32(l0)+188))
if b0==0{goto d
}
b1= *_i32(a,uint32(l0)+156)
b2=Fn35455(m,b1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto d
u:af=l0+164
ag=0
q=ag
I=ad
X:ah= *_i32(a,uint32(l0)+160)
J=0
if q<J{n=J
goto o
}
a7= *_i32(a,uint32(ah)+4)
if a7<=q{n=J
goto o
}
a8= *_i32(a,uint32(ah)+12)
a9= *_i32(a,uint32(a8+q<<2))
n=a9
o:ai=int32(*_u16(a,uint32(n)+4))
K=base.I32_extend16_s(ai)
if ai&17!=0{z=0
goto p
}
if K&2!=0{z=n+6
goto p
}
ba= *_i32(a,uint32(n)+16)
z=ba
p:bb= *_i32(a,uint32(n)+8)
if K<0{goto Y
}
i=K>>5
Z:if i==0{o=I
goto c
}
aj=Fn35427(m,d,z,i,1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=base.B2i32(i<=aj)
if l3&8==0{goto q
}
be= *_i32(a,uint32(l0)+180)
if i<=be{goto q
}
*_i32(a,uint32(l0)+180)=i
q:if i<=aj{goto aa
}
r=1
ab:if l3&4==0{o=r
goto c
}
if bd&base.B2i32(l3&2==ag)!=0{o=r
goto c
}
A=0
*_i32(a,uint32(b)+12)=A
*_i32(a,uint32(b)+8)=A
Fn35786(m,A,A,b+8,z,i,-1,b+12)
a=m.M
ak= *_i32(a,uint32(b)+8)
al= *_i32(a,uint32(b)+12)
if al==15{goto ac
}
am=0
ad:if al<=0{goto ae
}
B=am
af:bf= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l0)+176)=B+bf
bg= *_i32(a,uint32(l0)+184)
if B<=bg{o=r
goto c
}
*_i32(a,uint32(l0)+184)=B
o=r
c:an=q+1
if e!=an{q=an
I=o
goto X
}
if o&255!=0{goto w
}
goto v
Y:i=bb
goto Z
aa:r=I
goto ab
ac:am=ak
goto ad
ae:B=ak
goto af
y: *_i64(a,uint32(l0)+180)=0
goto d
h:L=0
if l3&4==L{N=L
C=e
goto i
}
bl= *_i32(a,uint32(l0)+176)
N=L
C=bl+e*5
goto i
x:ap=l0+192
*_i32(a,uint32(l0)+164)=ap
aq=N
D=ap
goto z
A:ar=D+e<<2
*_i32(a,uint32(l0)+168)=ar
as=ar+e
at=as+e
au=at+e
*_i32(a,uint32(l0)+172)=au+e
t=au
E=as
F=at
goto D
B:av=D+e<<2
*_i32(a,uint32(l0)+172)=av+e
s=av
goto C
l:if aw==0{G=g
goto r
}
if R!=0{goto ag
}
bV= *_i32(a,uint32(af))
*_i32(a,uint32(bV+u))=0
G=g
r:bW=int32(*_u8(a,uint32(l0)+188))
if bW!=0{goto ah
}
bY= *_i32(a,uint32(l0)+168)
bZ=255
*_u8(a,uint32(bY+c))=uint8(bZ)
l=G
goto b
F:f=bs
goto G
H:if Q!=0{goto ai
}
aj:if P==0{goto m
}
bv=Fn35456(m,d,h,f,1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
aB=f-bv
if 254<=aB{goto ak
}
aC=aB
al:aE=aC
aF=E
goto I
ai:bu= *_i32(a,uint32(l0)+168)
az=254
if az<=V{goto am
}
aA=V
an: *_u8(a,uint32(bu+c))=uint8(aA)
goto aj
am:aA=az
goto an
ak:aC=254
goto al
J:j=bB
goto K
L:aJ=255
*_u8(a,uint32(c+t))=uint8(aJ)
aP=aJ
goto N
M:if Q!=0{goto ao
}
ap:if P==0{k=aI
goto n
}
bE=Fn35458(m,d,W,j,1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aM=j-bE
if 254<=aM{goto aq
}
aN=aM
ar:aQ=aN
aR=t
goto O
ao:aK=Fn35457(m,d,W,j,1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if 254<=aK{goto as
}
aL=aK
at: *_u8(a,uint32(c+F))=uint8(aL)
goto ap
as:aL=254
goto at
aq:aN=254
goto ar
P:aT=X
goto Q
R:bG=Fn35425(m,d,w)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto e
}
Y=Fn35419(m,d)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if Y==0{goto e
}
*_i32(a,uint32(l0)+156)=Y
aU=Y
goto S
T:aY=Z
goto U
V:bL=Fn35425(m,d,y)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=0{l=k
goto b
}
aa=Fn35419(m,d)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if aa==0{l=k
goto b
}
*_i32(a,uint32(l0)+156)=aa
aZ=aa
goto W
ag:bQ= *_i32(a,uint32(l0)+172)
bR= *_i32(a,uint32(l0)+176)
a0=0
*_i32(a,uint32(b)+12)=a0
*_i32(a,uint32(b)+8)=a0
Fn35786(m,bQ+g,bR-g,b+8,h,f,-1,b+12)
a=m.M
bS= *_i32(a,uint32(l0)+164)
bT= *_i32(a,uint32(b)+8)
a1=0
bU= *_i32(a,uint32(b)+12)
if bU<=a1{goto au
}
ab=a1
av: *_i32(a,uint32(bS+u))=ab
G=ab+g
goto r
au:ab=bT
goto av
ah:H=255
*_u8(a,uint32(c+t))=uint8(H)
*_u8(a,uint32(c+F))=uint8(H)
*_u8(a,uint32(c+E))=uint8(H)
bX= *_i32(a,uint32(l0)+168)
*_u8(a,uint32(bX+c))=uint8(H)
l=G
goto b
}
func Fn35495(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aJ,bL,d,aK,bM,aL,J,Z,bN,aa,bO,f,o,ab,ac,aM int32
var bP,bQ,bR,bS,ad,p,bT,bU,aN,ae,bV,bW,bX,q,aO,af int32
var bY,ag,bZ,A,ah,ai,aP,b0,b1,aQ,aR,aS,b2,b3,aT,b4 int32
var b5,aU,aV,r,aW,K,b6,aj,L,aX,ak,b7,b8,b9,N,al int32
var ca,cb,O,am,B,b,c,e,i,cc,P,an,cd,aY,s,ce int32
var ao,aZ,ap,cf,cg,ch,t,a0,aq,ci,C,cj,g,Q,ck,cl int32
var a1,D,ar,a2,cm,E,R,u,cn,a3,a4,a5,a6,co,as,S int32
var at,au,a7,cp,cq,a8,a9,ba,cr,cs,bb,ct,cu,bc,cv,cw int32
var F,bd,be,av,j,h,v,cx,bf,bg,aw,cy,cz,cA,w,bh int32
var ax,cB,ay,cC,k,az,T,bi,G,x,cD,aA,U,aB,aC,bj int32
var cE,cF,bk,bl,bm,cG,cH,bn,cI,cJ,bo,l,n,bp,V,bq int32
var br,bs,bt,bu,aD,y,cK,bv,bw,bx,by,aE,bz,cL,cM,cN int32
var cO,H,cP,bA,bB,bC,bD,cQ,bE,cR,cS,cT,aF,bF,bG,aG int32
var I,bH,cU,bI,cV,cW,cX,aH,bJ,W,cY,cZ,c0,aI,z,bK int32
var c1,X,Y int32
aJ=0
bL=m.G0
d=bL-32
m.G0=d
if l3==aJ{goto E
}
aW=l0+4
K=Fn35427(m,aW,l1,l2,1)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if l2==K{X=l2
Y=d
goto e
}
*_i32(a,uint32(d)+12)=0
*_i64(a,uint32(d)+4)=0
aj=d+16
*_i32(a,uint32(d))=aj
if l3!=1{goto q
}
L= *_i32(a,uint32(l0)+180)
if L<=16{goto F
}
ak=Fn34278(m,L)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if ak==0{goto G
}
*_i32(a,uint32(d)+4)=L
*_i32(a,uint32(d))=ak
N=L
al=ak
r:if N==0{goto q
}
base.MemoryFill(m,al,int32(0),N)
q:ca= *_i32(a,uint32(l0)+160)
cb= *_i32(a,uint32(ca)+4)
O=l0
am=l1
B=l2
b=d
c=l2-K
e=K
i=K
cc=aj
P=cb
an=aW
cd=base.B2i32(l3==1)
h:if cd==0{goto H
}
if P<=0{goto s
}
s=0
I:ce= *_i32(a,uint32(O)+168)
ao=int32(*_u8(a,uint32(ce+s)))
if ao==255{goto i
}
aZ= *_i32(a,uint32(O)+160)
ap=0
if s<ap{t=ap
goto t
}
cf= *_i32(a,uint32(aZ)+4)
if cf<=s{t=ap
goto t
}
cg= *_i32(a,uint32(aZ)+12)
ch= *_i32(a,uint32(cg+s<<2))
t=ch
t:a0=int32(*_u16(a,uint32(t)+4))
aq=base.I32_extend16_s(a0)
if a0&17!=0{C=0
goto u
}
if aq&2!=0{C=t+6
goto u
}
ci= *_i32(a,uint32(t)+16)
C=ci
u:cj= *_i32(a,uint32(t)+8)
if aq<0{goto J
}
g=aq>>5
K:if ao!=254{D=ao
goto j
}
Q=g-1
if g<2{D=Q
goto j
}
ck=int32(*_u16(a,uint32(C+Q<<1)))
if ck&-1024!=56320{D=Q
goto j
}
cl=int32(*_u16(a,uint32(C+g<<1-4)))
if cl&64512==55296{goto L
}
a1=Q
M:D=a1
j:if D<i{goto N
}
ar=i
O:a2=g-ar
if c<a2{goto i
}
cm= *_i32(a,uint32(b))
E=a2
R=ar
u=cm
P:cn= *_i32(a,uint32(b)+12)
a3=cn+E
a4= *_i32(a,uint32(b)+4)
if a4<=a3{goto Q
}
a5=0
R:a6=u+(a3-a5)
co=int32(*_u8(a,uint32(a6)))
if co!=0{F=u
goto f
}
as=e-R
S=am+as<<1
at=S
au=C
a7=g+1
S:cp=int32(*_u16(a,uint32(at)))
cq=int32(*_u16(a,uint32(au)))
if cp!=cq{F=u
goto f
}
a8=2
a9=1
ba=a7-a9
if a9<ba{at=at+a8
au=au+a8
a7=ba
goto S
}
if as<=0{goto v
}
cr=int32(*_u16(a,uint32(S-2)))
if cr&64512!=55296{goto v
}
cs=int32(*_u16(a,uint32(S)))
if cs&64512==56320{F=u
goto f
}
v:if B-as<=g{goto w
}
bb=S+g<<1
ct=int32(*_u16(a,uint32(bb-2)))
if ct&64512!=55296{goto w
}
cu=int32(*_u16(a,uint32(bb)))
if cu&64512==56320{F=u
goto f
}
w:if E==c{z=B
goto b
}
bc=1
*_u8(a,uint32(a6))=uint8(bc)
cv= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cv+bc
cw= *_i32(a,uint32(b))
F=cw
f:if R==0{goto i
}
bd=1
if E!=c{E=E+bd
R=R-bd
u=F
goto P
}
i:be=s+1
if be!=P{s=be
goto I
}
s:bt= *_i32(a,uint32(b)+8)
if e!=0{goto T
}
bu=1
U:if bu!=0{goto V
}
aD=am+e<<1
if bt!=0{goto W
}
y=Fn35427(m,an,aD,c,1)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if y!=0{goto X
}
bv=0
Y:if bv==0{goto Z
}
bw=y
bx=c-y
by=y
aa:c=bx
e=bw+e
i=by
goto h
e:m.G0=Y+32
return X
E:aK=l0+4
bM= *_i32(a,uint32(l0)+160)
aL= *_i32(a,uint32(bM)+4)
J=l2
Z=aJ
ab:bN= *_i32(a,uint32(l0)+156)
aa=Fn35427(m,bN,l1+Z<<1,J,0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if aa!=J{goto ac
}
ad:r=l2
c:X=r
Y=d
goto e
a:return 0
ac:f=Z+aa
o=l1+f<<1
ab=int32(*_u16(a,uint32(o)))
ac=J-aa
if ac<2{goto k
}
if ab&64512!=55296{goto k
}
aM=int32(*_u16(a,uint32(o)+2))
if aM&64512!=56320{goto k
}
bP=Fn35425(m,aK,ab<<10+aM-56613888)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP!=0{r=f
goto c
}
ad= -2
ae:if 0<aL{goto af
}
ag:aV=ac+ad
if aV!=0{J=aV
Z=f-ad
goto ab
}
goto ad
k:bR=Fn35425(m,aK,ab)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR!=0{r=f
goto c
}
ad= -1
goto ae
af:p=0
ah:bT= *_i32(a,uint32(l0)+168)
bU=int32(*_u8(a,uint32(bT+p)))
if bU==255{goto g
}
aN= *_i32(a,uint32(l0)+160)
ae=0
if p<ae{q=ae
goto x
}
bV= *_i32(a,uint32(aN)+4)
if bV<=p{q=ae
goto x
}
bW= *_i32(a,uint32(aN)+12)
bX= *_i32(a,uint32(bW+p<<2))
q=bX
x:aO=int32(*_u16(a,uint32(q)+4))
af=base.I32_extend16_s(aO)
if aO&17!=0{ag=0
goto y
}
if af&2!=0{ag=q+6
goto y
}
bY= *_i32(a,uint32(q)+16)
ag=bY
y:bZ= *_i32(a,uint32(q)+8)
if af<0{goto ai
}
A=af>>5
aj:if ac<A{goto g
}
ah=ag
ai=o
aP=A+1
ak:b0=int32(*_u16(a,uint32(ai)))
b1=int32(*_u16(a,uint32(ah)))
if b0!=b1{goto g
}
aQ=2
aR=1
aS=aP-aR
if aR<aS{ah=ah+aQ
ai=ai+aQ
aP=aS
goto ak
}
if f<=0{goto z
}
b2=int32(*_u16(a,uint32(o-2)))
if b2&64512!=55296{goto z
}
b3=int32(*_u16(a,uint32(o)))
if b3&64512==56320{goto g
}
z:if l2-f<=A{r=f
goto c
}
aT=o+A<<1
b4=int32(*_u16(a,uint32(aT-2)))
if b4&64512!=55296{r=f
goto c
}
b5=int32(*_u16(a,uint32(aT)))
if b5&64512!=56320{r=f
goto c
}
g:aU=p+1
if aU!=aL{p=aU
goto ah
}
goto ag
ai:A=bZ
goto aj
F:aX=16
*_i32(a,uint32(d)+4)=aX
N=aX
al=aj
goto r
G:b8= *_i32(a,uint32(d))
b9= *_i32(a,uint32(d)+4)
N=b9
al=b8
goto r
al:bK= *_i32(a,uint32(b))
if bK==cc{X=z
Y=b
goto e
}
Fn34280(m,bK)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
X=z
Y=b
goto e
b:goto al
l:aF= *_i32(a,uint32(b))
bF= *_i32(a,uint32(b)+12)
bG=bF+1
aG= *_i32(a,uint32(b)+4)
if aG<=bG{goto m
}
I=bG
am:bH=I+aF
cU=int32(*_u8(a,uint32(bH)))
if cU==0{goto an
}
cV=0
*_u8(a,uint32(bH))=uint8(cV)
cW= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=I
cX= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cX-1
aI=I-cW
ao:c=c-aI
e=aI+e
i=0
goto h
W:aE=int32(*_u16(a,uint32(aD)))
if c<2{goto n
}
if aE&64512!=55296{goto n
}
bz=int32(*_u16(a,uint32(aD)+2))
if bz&64512!=56320{goto n
}
cL=Fn35425(m,an,aE<<10+bz-56613888)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL==0{goto l
}
H=2
ap:if c==H{z=B
goto b
}
cP= *_i32(a,uint32(b)+12)
bA=cP+H
bB= *_i32(a,uint32(b)+4)
if bB<=bA{goto aq
}
bC=0
ar:bD=bA-bC
cQ= *_i32(a,uint32(b))
bE=bD+cQ
cR=int32(*_u8(a,uint32(bE)))
if cR!=0{goto as
}
at: *_i32(a,uint32(b)+12)=bD
c=c-H
e=H+e
i=0
goto h
A:if bq|V==0{goto s
}
br=0
bs=c-V
if bs==br{z=B
goto b
}
bw=V
bx=bs
by=br
goto aa
au:av=0
j=av
h=av
v=av
av:cx= *_i32(a,uint32(O)+168)
bf=int32(*_u8(a,uint32(cx+v)))
bg= *_i32(a,uint32(O)+160)
aw=0
if v<aw{w=aw
goto B
}
cy= *_i32(a,uint32(bg)+4)
if cy<=v{w=aw
goto B
}
cz= *_i32(a,uint32(bg)+12)
cA= *_i32(a,uint32(cz+v<<2))
w=cA
B:bh=int32(*_u16(a,uint32(w)+4))
ax=base.I32_extend16_s(bh)
if bh&17!=0{ay=0
goto C
}
if ax&2!=0{ay=w+6
goto C
}
cB= *_i32(a,uint32(w)+16)
ay=cB
C:cC= *_i32(a,uint32(w)+8)
if ax<0{goto aw
}
k=ax>>5
ax:if k==0{l=j
n=h
goto d
}
if 253<uint32(bf){goto ay
}
az=bf
az:if az<i{goto aA
}
T=i
aB:bi=k-T
if c<bi{l=j
n=h
goto d
}
if T<h{l=j
n=h
goto d
}
G=bi
x=T
aC:cD=base.B2i32(h<x)
if base.B2i32(cD==0)&base.B2i32(G<=j)!=0{goto o
}
aA=e-x
U=am+aA<<1
aB=U
aC=ay
bj=k+1
aD:cE=int32(*_u16(a,uint32(aB)))
cF=int32(*_u16(a,uint32(aC)))
if cE!=cF{goto o
}
bk=2
bl=1
bm=bj-bl
if bl<bm{aB=aB+bk
aC=aC+bk
bj=bm
goto aD
}
if aA<=0{goto D
}
cG=int32(*_u16(a,uint32(U-2)))
if cG&64512!=55296{goto D
}
cH=int32(*_u16(a,uint32(U)))
if cH&64512==56320{goto o
}
D:if B-aA<=k{goto p
}
bn=U+k<<1
cI=int32(*_u16(a,uint32(bn-2)))
if cI&64512!=55296{goto p
}
cJ=int32(*_u16(a,uint32(bn)))
if cJ&64512!=56320{goto p
}
o:if c<=G{l=j
n=h
goto d
}
bo=1
if h<x{G=G+bo
x=x-bo
goto aC
}
l=j
n=h
d:bp=v+1
if bp!=P{j=l
h=n
v=bp
goto av
}
V=l
bq=base.B2i32(n!=0)
goto A
H:if 0<P{goto au
}
aY=0
V=aY
bq=aY
goto A
J:g=cj
goto K
L:a1=g-2
goto M
N:ar=D
goto O
Q:a5=a4
goto R
aw:k=cC
goto ax
ay:az=k
goto az
aA:T=az
goto aB
aE:l=G
n=x
goto d
p:goto aE
T:bu=i
goto U
V:if bt!=0{goto l
}
z=e
goto b
X:bv=base.B2i32(y!=c)
goto Y
Z:z=y+e
goto b
n:cN=Fn35425(m,an,aE)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==0{goto l
}
H=1
goto ap
aq:bC=bB
goto ar
as:cS=0
*_u8(a,uint32(bE))=uint8(cS)
cT= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cT-1
goto at
m:aH= -1
aF:bJ=1
W=aH+bJ
cY=int32(*_u8(a,uint32(aH+aF+bJ)))
if cY==0{aH=W
goto aF
}
cZ=0
*_u8(a,uint32(W+aF))=uint8(cZ)
*_i32(a,uint32(b)+12)=W
c0= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=c0-1
aI=aG-bF+W
goto ao
an:bI=I+1
if bI<aG{I=bI
goto am
}
goto m
goto m
}
func Fn35496(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bI,b,aC,bJ,aD,aE,bK,d,bL,P,aF,aG,Q,aH,bM,bN int32
var bO,bP,aI,n,bQ,bR,aJ,R,bS,bT,bU,o,aK,S,bV,T int32
var bW,w,aL,U,V,W,X,aM,bX,bY,aN,aO,aP,bZ,b0,b1 int32
var b2,aQ,aR,p,E,Y,b3,Z,F,aS,aa,b4,b5,b6,G,ab int32
var b7,b8,x,b9,aT,aU,c,e,aV,q,ac,aW,ad,ca,cb,cc int32
var r,aX,ae,cd,y,ce,g,aY,cf,cg,aZ,af,ag,ah,a0,ch int32
var s,ai,h,ci,a1,a2,a3,a4,cj,aj,H,ak,al,a5,ck,cl int32
var a6,a7,a8,cm,cn,a9,co,cp,ba,cq,cr,z,bb,bc,am,i int32
var f,t,bd,be,an,cs,ct,cu,u,bf,ao,cv,ap,cw,j,aq int32
var I,bg,v,A,cx,ar,J,as,at,bh,cy,cz,bi,bj,bk,cA int32
var cB,bl,cC,cD,bm,k,l,bn,au,bo,bp,bq,br,bs,B,cE int32
var bt,bu,bv,av,bw,cF,cG,cH,cI,K,cJ,bx,by,bz,bA,cK int32
var bB,cL,cM,cN,aw,bC,bD,ax,C,bE,cO,bF,cP,cQ,cR,ay int32
var bG,L,cS,cT,cU,bH,D,cV,az,aA,aB,cW,N,O int32
bI=m.G0
b=bI-32
m.G0=b
if l3==0{goto F
}
E=l0+4
Y=Fn35456(m,E,l1,l2,1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if Y==0{goto G
}
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=0
Z=b+16
*_i32(a,uint32(b))=Z
if l3!=1{goto p
}
F= *_i32(a,uint32(l0)+180)
if F<=16{goto H
}
aa=Fn34278(m,F)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if aa==0{goto I
}
*_i32(a,uint32(b)+4)=F
*_i32(a,uint32(b))=aa
G=F
ab=aa
q:if G==0{goto p
}
base.MemoryFill(m,ab,int32(0),G)
p:b7= *_i32(a,uint32(l0)+168)
b8= *_i32(a,uint32(l0)+160)
x= *_i32(a,uint32(b8)+4)
b9=int32(*_u8(a,uint32(l0)+188))
if b9!=0{goto J
}
aT=0
K:aU=b7+aT
c=Y
e=l2-Y
e:if base.B2i32(l3==1)==0{goto L
}
if x<=0{goto r
}
q=0
M:ac=int32(*_u8(a,uint32(q+aU)))
if ac==255{goto i
}
aW= *_i32(a,uint32(l0)+160)
ad=0
if q<ad{r=ad
goto s
}
ca= *_i32(a,uint32(aW)+4)
if ca<=q{r=ad
goto s
}
cb= *_i32(a,uint32(aW)+12)
cc= *_i32(a,uint32(cb+q<<2))
r=cc
s:aX=int32(*_u16(a,uint32(r)+4))
ae=base.I32_extend16_s(aX)
if aX&17!=0{y=0
goto t
}
if ae&2!=0{y=r+6
goto t
}
cd= *_i32(a,uint32(r)+16)
y=cd
t:ce= *_i32(a,uint32(r)+8)
if ae<0{goto N
}
g=ae>>5
O:if ac==254{goto P
}
ag=ac
Q:if ag<e{goto R
}
ah=e
S:a0=g-ah
if c<a0{goto i
}
ch= *_i32(a,uint32(b))
s=a0
ai=ah
h=ch
T:ci= *_i32(a,uint32(b)+12)
a1=ci+s
a2= *_i32(a,uint32(b)+4)
if a2<=a1{goto U
}
a3=0
V:a4=h+(a1-a3)
cj=int32(*_u8(a,uint32(a4)))
if cj!=0{z=h
goto f
}
aj=c-s
H=l1+aj<<1
ak=H
al=y
a5=g+1
W:ck=int32(*_u16(a,uint32(ak)))
cl=int32(*_u16(a,uint32(al)))
if ck!=cl{z=h
goto f
}
a6=2
a7=1
a8=a5-a7
if a7<a8{ak=ak+a6
al=al+a6
a5=a8
goto W
}
if aj<=0{goto u
}
cm=int32(*_u16(a,uint32(H-2)))
if cm&64512!=55296{goto u
}
cn=int32(*_u16(a,uint32(H)))
if cn&64512==56320{z=h
goto f
}
u:if l2-aj<=g{goto v
}
a9=H+g<<1
co=int32(*_u16(a,uint32(a9-2)))
if co&64512!=55296{goto v
}
cp=int32(*_u16(a,uint32(a9)))
if cp&64512==56320{z=h
goto f
}
v:if c==s{goto X
}
ba=1
*_u8(a,uint32(a4))=uint8(ba)
cq= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cq+ba
cr= *_i32(a,uint32(b))
z=cr
f:if ai==0{goto i
}
bb=1
if c!=s{s=s+bb
ai=ai-bb
h=z
goto T
}
i:bc=q+1
if bc!=x{q=bc
goto M
}
r:br= *_i32(a,uint32(b)+8)
bs=0
if base.B2i32(e==bs)&base.B2i32(l2!=c)==bs{goto Y
}
if br==0{goto Z
}
bu=l1+c<<1
bv=2
av=int32(*_u16(a,uint32(bu-bv)))
if c<bv{goto j
}
if av&64512!=56320{goto j
}
bw=int32(*_u16(a,uint32(bu-4)))
if bw&64512!=55296{goto j
}
cF=Fn35425(m,E,av+bw<<10-56613888)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF==0{goto k
}
K=2
aa:if c==K{goto ab
}
cJ= *_i32(a,uint32(b)+12)
bx=cJ+K
by= *_i32(a,uint32(b)+4)
if by<=bx{goto ac
}
bz=0
ad:bA=bx-bz
cK= *_i32(a,uint32(b))
bB=bA+cK
cL=int32(*_u8(a,uint32(bB)))
if cL!=0{goto ae
}
af: *_i32(a,uint32(b)+12)=bA
c=c-K
e=0
goto e
g:m.G0=O+32
return N
F:aC=l0+4
bJ= *_i32(a,uint32(l0)+160)
aD= *_i32(a,uint32(bJ)+4)
aE=l2
ag:bK= *_i32(a,uint32(l0)+156)
d=Fn35456(m,bK,l1,aE,0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if d!=0{goto ah
}
ai:p=0
b:N=p
O=b
goto g
a:return 0
ah:P=l1+d<<1
aF=2
aG=P-aF
Q=int32(*_u16(a,uint32(aG)))
if d<aF{goto l
}
if Q&64512!=56320{goto l
}
aH=int32(*_u16(a,uint32(P-4)))
if aH&64512!=55296{goto l
}
bM=Fn35425(m,aC,Q+aH<<10-56613888)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM!=0{p=d
goto b
}
aI= -2
aj:if 0<aD{goto ak
}
al:aR=d+aI
if aR!=0{aE=aR
goto ag
}
goto ai
l:bO=Fn35425(m,aC,Q)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{p=d
goto b
}
aI= -1
goto aj
ak:n=0
am:bQ= *_i32(a,uint32(l0)+168)
bR=int32(*_u8(a,uint32(bQ+n)))
if bR==255{goto h
}
aJ= *_i32(a,uint32(l0)+160)
R=0
if n<R{o=R
goto w
}
bS= *_i32(a,uint32(aJ)+4)
if bS<=n{o=R
goto w
}
bT= *_i32(a,uint32(aJ)+12)
bU= *_i32(a,uint32(bT+n<<2))
o=bU
w:aK=int32(*_u16(a,uint32(o)+4))
S=base.I32_extend16_s(aK)
if aK&17!=0{T=0
goto x
}
if S&2!=0{T=o+6
goto x
}
bV= *_i32(a,uint32(o)+16)
T=bV
x:bW= *_i32(a,uint32(o)+8)
if S<0{goto an
}
w=S>>5
ao:if d<w{goto h
}
aL=1
U=d-w
V=l1+U<<(uint(aL)%32)
W=T
X=V
aM=w+aL
ap:bX=int32(*_u16(a,uint32(X)))
bY=int32(*_u16(a,uint32(W)))
if bX!=bY{goto h
}
aN=2
aO=1
aP=aM-aO
if aO<aP{W=W+aN
X=X+aN
aM=aP
goto ap
}
if U<=0{goto y
}
bZ=int32(*_u16(a,uint32(V-2)))
if bZ&64512!=55296{goto y
}
b0=int32(*_u16(a,uint32(V)))
if b0&64512==56320{goto h
}
y:if l2-U<=w{p=d
goto b
}
b1=int32(*_u16(a,uint32(aG)))
if b1&64512!=55296{p=d
goto b
}
b2=int32(*_u16(a,uint32(P)))
if b2&64512!=56320{p=d
goto b
}
h:aQ=n+1
if aQ!=aD{n=aQ
goto am
}
goto al
an:w=bW
goto ao
G:N=0
O=b
goto g
H:aS=16
*_i32(a,uint32(b)+4)=aS
G=aS
ab=Z
goto q
I:b5= *_i32(a,uint32(b))
b6= *_i32(a,uint32(b)+4)
G=b6
ab=b5
goto q
J:aT=x
goto K
z:if aB==Z{N=az
O=aA
goto g
}
Fn34280(m,aB)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
N=az
O=aA
goto g
aq:cV= *_i32(a,uint32(b))
az=D
aA=b
aB=cV
goto z
c:goto aq
A:if bo|au==0{goto r
}
bp=0
bq=c-au
if bq!=0{c=bq
e=bp
goto e
}
D=bp
goto c
ar:am=0
i=am
f=am
t=am
as:bd=int32(*_u8(a,uint32(t+aU)))
be= *_i32(a,uint32(l0)+160)
an=0
if t<an{u=an
goto B
}
cs= *_i32(a,uint32(be)+4)
if cs<=t{u=an
goto B
}
ct= *_i32(a,uint32(be)+12)
cu= *_i32(a,uint32(ct+t<<2))
u=cu
B:bf=int32(*_u16(a,uint32(u)+4))
ao=base.I32_extend16_s(bf)
if bf&17!=0{ap=0
goto C
}
if ao&2!=0{ap=u+6
goto C
}
cv= *_i32(a,uint32(u)+16)
ap=cv
C:cw= *_i32(a,uint32(u)+8)
if ao<0{goto at
}
j=ao>>5
au:if j==0{k=i
l=f
goto d
}
if 253<uint32(bd){goto av
}
aq=bd
aw:if aq<e{goto ax
}
I=e
ay:bg=j-I
if c<bg{k=i
l=f
goto d
}
if I<f{k=i
l=f
goto d
}
v=bg
A=I
az:cx=base.B2i32(f<A)
if base.B2i32(cx==0)&base.B2i32(v<=i)!=0{goto m
}
ar=c-v
J=l1+ar<<1
as=J
at=ap
bh=j+1
aA:cy=int32(*_u16(a,uint32(as)))
cz=int32(*_u16(a,uint32(at)))
if cy!=cz{goto m
}
bi=2
bj=1
bk=bh-bj
if bj<bk{as=as+bi
at=at+bi
bh=bk
goto aA
}
if ar<=0{goto D
}
cA=int32(*_u16(a,uint32(J-2)))
if cA&64512!=55296{goto D
}
cB=int32(*_u16(a,uint32(J)))
if cB&64512==56320{goto m
}
D:if l2-ar<=j{goto n
}
bl=J+j<<1
cC=int32(*_u16(a,uint32(bl-2)))
if cC&64512!=55296{goto n
}
cD=int32(*_u16(a,uint32(bl)))
if cD&64512!=56320{goto n
}
m:if c<=v{k=i
l=f
goto d
}
bm=1
if f<A{v=v+bm
A=A-bm
goto az
}
k=i
l=f
d:bn=t+1
if bn!=x{i=k
f=l
t=bn
goto as
}
au=k
bo=base.B2i32(l!=0)
goto A
L:if 0<x{goto ar
}
aV=0
au=aV
bo=aV
goto A
N:g=ce
goto O
P:aY= -1
if g==1{af=aY
goto E
}
cf=int32(*_u16(a,uint32(y)))
if cf&-1024!=55296{af=aY
goto E
}
cg=int32(*_u16(a,uint32(y)+2))
if cg&64512==56320{goto aB
}
aZ= -1
aC:af=aZ
E:ag=af+g
goto Q
aB:aZ= -2
goto aC
R:ah=ag
goto S
U:a3=a2
goto V
X:az=0
aA=b
aB=h
goto z
at:j=cw
goto au
av:aq=j
goto aw
ax:I=aq
goto ay
aD:k=v
l=A
goto d
n:goto aD
k:aw= *_i32(a,uint32(b))
bC= *_i32(a,uint32(b)+12)
bD=bC+1
ax= *_i32(a,uint32(b)+4)
if ax<=bD{goto o
}
C=bD
aE:bE=C+aw
cO=int32(*_u8(a,uint32(bE)))
if cO==0{goto aF
}
cP=0
*_u8(a,uint32(bE))=uint8(cP)
cQ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=C
cR= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cR-1
bH=C-cQ
aG:c=c-bH
e=0
goto e
Y:if br!=0{goto k
}
D=c
goto c
Z:B=Fn35456(m,E,l1,c,1)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if B==0{D=B
goto c
}
bt=c-B
if bt!=0{c=B
e=bt
goto e
}
D=B
goto c
j:cH=Fn35425(m,E,av)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH==0{goto k
}
K=1
goto aa
ab:D=0
goto c
ac:bz=by
goto ad
ae:cM=0
*_u8(a,uint32(bB))=uint8(cM)
cN= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cN-1
goto af
o:ay= -1
aH:bG=1
L=ay+bG
cS=int32(*_u8(a,uint32(ay+aw+bG)))
if cS==0{ay=L
goto aH
}
cT=0
*_u8(a,uint32(aw+L))=uint8(cT)
*_i32(a,uint32(b)+12)=L
cU= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cU-1
bH=ax-bC+L
goto aG
aF:bF=C+1
if bF<ax{C=bF
goto aE
}
goto o
goto o
}
func Fn35497(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aI,bP,e,bQ,bR,ag,bS,aJ,J,ah,bT,ai,bU,K,aK,aj int32
var ak,bV,bW,bX,al,L,N,bY,am,an,aL,bZ,b0,O,aM,aN int32
var aO,ao,aP,P,b1,ap,Q,aQ,aq,b2,b3,b4,R,ar,b5,b6 int32
var aR,b7,aS,s,j,t,S,b,f,n,d,k,o,x,y,aT int32
var h,T,b8,z,as,c,b9,at,U,l,aU,aV,ca,au,u,aW int32
var aX,cb,aY,aZ,cc,V,g,W,av,a0,A,B,cd,ce,cf,a1 int32
var a2,a3,a4,cg,aw,ax,a5,ch,ci,X,a6,a7,cj,a8,a9,ba int32
var ck,ay,Y,p,i,Z,C,bb,az,aa,bc,q,D,cl,aA,aB int32
var bd,cm,cn,ab,be,bf,E,F,bg,aC,aD,bh,bi,ac,bj,bk int32
var bl,bm,bn,bo,v,co,bp,G,cp,cq,bq,br,bs,bt,cr,bu int32
var cs,ct,cu,aE,bv,bw,aF,H,bx,cv,by,cw,cx,cy,aG,bz int32
var ad,cz,cA,cB,aH,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK int32
var bL,bM,bN,w,r,I,bO,cC,ae,af int32
aI=0
bP=m.G0
e=bP-32
m.G0=e
if l3==aI{goto u
}
aP=l0+4
P=Fn35457(m,aP,l1,l2,1)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
if l2==P{ae=l2
af=e
goto d
}
*_i32(a,uint32(e)+12)=0
*_i64(a,uint32(e)+4)=0
ap=e+16
*_i32(a,uint32(e))=ap
if l3!=1{goto l
}
Q= *_i32(a,uint32(l0)+184)
if Q<=16{goto v
}
aq=Fn34278(m,Q)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
if aq==0{goto w
}
*_i32(a,uint32(e)+4)=Q
*_i32(a,uint32(e))=aq
R=Q
ar=aq
m:if R==0{goto l
}
base.MemoryFill(m,ar,int32(0),R)
l:b5= *_i32(a,uint32(l0)+168)
b6= *_i32(a,uint32(l0)+160)
aR= *_i32(a,uint32(b6)+4)
b7=int32(*_u8(a,uint32(l0)+188))
if b7!=0{goto x
}
aS=0
y:s=l0
j=l1
t=l2
S=l3
b=e
f=P
n=P
d=l2-P
k=ap
o=aR
x=aP
y=b5+aS
n:aT= *_i32(a,uint32(s)+172)
if S!=1{goto z
}
if o<=0{goto o
}
h=aT
T=0
A:b8= *_i32(a,uint32(s)+164)
z= *_i32(a,uint32(b8+T<<2))
if z!=0{goto B
}
a9=h
C:ba=T+1
if ba!=o{h=a9
T=ba
goto A
}
o:bm= *_i32(a,uint32(b)+8)
if f!=0{goto D
}
bn=1
E:if bn!=0{goto F
}
bo=j+f
if bm==0{goto G
}
G=Fn35498(m,x,bo,d)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
if G<=0{goto p
}
if d==G{w=t
r=b
I=k
goto c
}
cq= *_i32(a,uint32(b)+12)
bq=cq+G
br= *_i32(a,uint32(b)+4)
if br<=bq{goto H
}
bs=0
I:bt=bq-bs
cr= *_i32(a,uint32(b))
bu=bt+cr
cs=int32(*_u8(a,uint32(bu)))
if cs!=0{goto J
}
K: *_i32(a,uint32(b)+12)=bt
bA=G
bB=d-G
L:bC=s
bD=j
bE=t
bF=S
bG=b
bH=0
bI=bB
bJ=bA
bK=k
bL=o
bM=x
bN=y
M:s=bC
j=bD
t=bE
S=bF
b=bG
f=f+bJ
n=bH
d=bI
k=bK
o=bL
x=bM
y=bN
goto n
d:m.G0=af+32
return ae
u:bQ= *_i32(a,uint32(l0)+168)
bR= *_i32(a,uint32(l0)+160)
ag= *_i32(a,uint32(bR)+4)
bS=int32(*_u8(a,uint32(l0)+188))
if bS!=0{goto N
}
aJ=0
O:J=l2
ah=aI
P:bT= *_i32(a,uint32(l0)+156)
ai=Fn35457(m,bT,l1+ah,J,0)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
if ai!=J{goto Q
}
R:ao=l2
q:ae=ao
af=e
goto d
N:aJ=ag<<1
goto O
b:return 0
Q:K=ah+ai
aK=l1+K
aj=J-ai
ak=Fn35498(m,l0+4,aK,aj)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
if 0<ak{goto S
}
if 0<ag{goto T
}
U:aO=aj+ak
if aO!=0{J=aO
ah=K-ak
goto P
}
goto R
S:ao=K
goto q
T:bW= *_i32(a,uint32(l0)+164)
bX= *_i32(a,uint32(l0)+172)
al=bX
L=0
V:N= *_i32(a,uint32(bW+L<<2))
if N==0{goto e
}
if aj<N{goto e
}
bY=int32(*_u8(a,uint32(L+(bQ+aJ))))
if bY==255{goto e
}
am=aK
an=al
aL=N+1
W:bZ=int32(*_u8(a,uint32(am)))
b0=int32(*_u8(a,uint32(an)))
if bZ!=b0{goto e
}
O=1
aM=aL-O
if O<aM{am=am+O
an=an+O
aL=aM
goto W
}
ao=K
goto q
e:aN=L+1
if aN!=ag{al=al+N
L=aN
goto V
}
goto U
v:aQ=16
*_i32(a,uint32(e)+4)=aQ
R=aQ
ar=ap
goto m
w:b3= *_i32(a,uint32(e))
b4= *_i32(a,uint32(e)+4)
R=b4
ar=b3
goto m
x:aS=aR<<1
goto y
X:bO= *_i32(a,uint32(r))
if bO==I{ae=w
af=r
goto d
}
Fn34280(m,bO)
a=m.M
cC=m.ExcPending
if cC!=0{goto b
}
ae=w
af=r
goto d
c:goto X
r:if bi!=0{goto Y
}
bj=1
Z:if bj==0{goto o
}
bk=0
bl=d-ac
if bl==bk{w=t
r=b
I=k
goto c
}
bC=s
bD=j
bE=t
bF=S
bG=b
bH=bk
bI=bl
bJ=ac
bK=k
bL=o
bM=x
bN=y
goto M
aa:ck= *_i32(a,uint32(s)+164)
ay=0
Y=aT
p=ay
i=ay
Z=ay
ab:C= *_i32(a,uint32(ck+Z<<2))
if C!=0{goto ac
}
bg=Y
aC=p
aD=i
ad:bh=Z+1
if bh!=o{Y=bg
p=aC
i=aD
Z=bh
goto ab
}
bi=base.B2i32(aD==0)
ac=aC
goto r
z:if 0<o{goto aa
}
bi=1
ac=0
goto r
B:as=int32(*_u8(a,uint32(T+y)))
if as==255{goto h
}
if as!=254{W=as
goto s
}
c=z-1
b9=int32(*_i8(a,uint32(h+c)))
if-65<b9{W=c
goto s
}
if c<=0{g=c
goto a
}
at=int32(*_i8(a,uint32(h+c)))
if-65<at{g=c
goto a
}
U=c-1
l=int32(*_u8(a,uint32(h+U)))
if uint32((l+62)&255)<=50{goto ae
}
if U<=0{g=c
goto a
}
if-65<base.I32_extend8_s(l){g=c
goto a
}
au=c-2
u=int32(*_u8(a,uint32(h+au)))
if uint32((u+32)&255)<=20{goto af
}
if au<=0{g=c
goto a
}
if-65<base.I32_extend8_s(u){g=c
goto a
}
aW=c-3
aX=int32(*_u8(a,uint32(h+aW)))
if 4<uint32((aX+16)&255){g=c
goto a
}
cb=int32(*_u8(a,uint32(int32(uint32(u)>>4))+uint32(_consts[341])))
if int32(uint32(cb)>>(uint(aX&7)%32))&1!=0{V=aW
goto f
}
g=c
a:W=g
s:if W<n{goto ag
}
av=n
ah:a0=z-av
if d<a0{goto h
}
A=av
B=a0
ai:cd=int32(*_i8(a,uint32(j+(f-A))))
if cd< -64{goto i
}
ce= *_i32(a,uint32(b))
cf= *_i32(a,uint32(b)+12)
a1=cf+B
a2= *_i32(a,uint32(b)+4)
if a2<=a1{goto aj
}
a3=0
ak:a4=ce+(a1-a3)
cg=int32(*_u8(a,uint32(a4)))
if cg!=0{goto i
}
aw=j+f-A
ax=h
a5=z+1
al:ch=int32(*_u8(a,uint32(aw)))
ci=int32(*_u8(a,uint32(ax)))
if ch!=ci{goto i
}
X=1
a6=a5-X
if X<a6{aw=aw+X
ax=ax+X
a5=a6
goto al
}
if B==d{w=t
r=b
I=k
goto c
}
a7=1
*_u8(a,uint32(a4))=uint8(a7)
cj= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cj+a7
i:if A==0{goto h
}
a8=1
if B!=d{A=A-a8
B=B+a8
goto ai
}
h:a9=h+z
goto C
f:g=V
goto a
ae:if uint32(l)<224{V=U
goto f
}
if uint32(l)<=239{goto am
}
aU=int32(uint32(at&240)>>4)+26275337
aV=l&7
an:ca=int32(*_u8(a,uint32(aU)))
if int32(uint32(ca)>>(uint(aV)%32))&1!=0{V=U
goto f
}
g=c
goto a
am:aU=l&15+9432376
aV=int32(uint32(at&224)>>5)
goto an
t:cc=int32(*_u8(a,uint32(aY)))
if int32(uint32(cc)>>(uint(aZ)%32))&1==0{g=c
goto a
}
V=au
goto f
ao:aY=int32(uint32(l)>>4)+26275337
aZ=u&7
goto t
af:if 239<uint32(u){goto ao
}
aY=u&15+9432376
aZ=int32(uint32(l)>>5)
goto t
ag:av=W
goto ah
aj:a3=a2
goto ak
ac:bb=int32(*_u8(a,uint32(Z+y)))
if 253<uint32(bb){goto ap
}
az=bb
aq:if az<n{goto ar
}
aa=n
as:bc=C-aa
if d<bc{E=p
F=i
goto g
}
if aa<i{E=p
F=i
goto g
}
q=aa
D=bc
at:cl=int32(*_i8(a,uint32(j+(f-q))))
if cl< -64{goto j
}
if base.B2i32(q<=i)&base.B2i32(D<=p)!=0{goto j
}
aA=j+f-q
aB=Y
bd=C+1
au:cm=int32(*_u8(a,uint32(aA)))
cn=int32(*_u8(a,uint32(aB)))
if cm!=cn{goto j
}
ab=1
be=bd-ab
if ab<be{aA=aA+ab
aB=aB+ab
bd=be
goto au
}
E=D
F=q
g:bg=Y+C
aC=E
aD=F
goto ad
ap:az=C
goto aq
ar:aa=az
goto as
av:E=p
F=i
goto g
j:if d<=D{E=p
F=i
goto g
}
bf=1
if i<q{q=q-bf
D=D+bf
goto at
}
goto av
Y:bj=ac
goto Z
p:aE= *_i32(a,uint32(b))
bv= *_i32(a,uint32(b)+12)
bw=bv+1
aF= *_i32(a,uint32(b)+4)
if aF<=bw{goto k
}
H=bw
aw:bx=H+aE
cv=int32(*_u8(a,uint32(bx)))
if cv==0{goto ax
}
cw=0
*_u8(a,uint32(bx))=uint8(cw)
cx= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=H
cy= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cy-1
aH=H-cx
ay:bA=aH
bB=d-aH
goto L
D:bn=n
goto E
F:if bm!=0{goto p
}
w=f
r=b
I=k
goto c
G:v=Fn35457(m,x,bo,d,1)
a=m.M
co=m.ExcPending
if co!=0{goto b
}
if v!=0{goto az
}
bp=0
aA:if bp==0{goto aB
}
f=v+f
n=v
d=d-v
goto n
az:bp=base.B2i32(v!=d)
goto aA
aB:w=v+f
r=b
I=k
goto c
H:bs=br
goto I
J:ct=0
*_u8(a,uint32(bu))=uint8(ct)
cu= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cu-1
goto K
k:aG= -1
aC:bz=1
ad=aG+bz
cz=int32(*_u8(a,uint32(aG+aE+bz)))
if cz==0{aG=ad
goto aC
}
cA=0
*_u8(a,uint32(ad+aE))=uint8(cA)
*_i32(a,uint32(b)+12)=ad
cB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=cB-1
aH=aF-bv+ad
goto ay
ax:by=H+1
if by<aF{H=by
goto aw
}
goto k
goto k
}
func Fn35499(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ca,d,ak,cb,z,aS,cc,cd,al,ce,aT,aU,cf,h,cg,aV int32
var aW,t,ch,ci,u,L,N,e,aX,aY,aZ,cj,a0,O,o,a1 int32
var ck,cl,a2,a3,cm,a4,am,P,cn,a5,co,cp,an,a6,cq,cr int32
var ao,Q,A,cs,ap,aq,a7,ct,cu,R,a8,a9,ba,B,bb,ar int32
var cv,as,S,bc,at,cw,cx,cy,T,au,cz,cA,bd,cB,be,av int32
var i,cC,b,c,j,bf,cD,v,U,aw,bg,k,V,cE,l,ax int32
var W,C,bh,bi,cF,cG,bj,bk,cH,bl,cI,cJ,bm,f,ay,az int32
var bn,p,aA,cK,bo,cL,bp,bq,br,bs,cM,aB,aC,bt,cN,cO int32
var X,bu,bv,cP,bw,bx,by,cQ,aD,Y,n,q,Z,D,bz,aE int32
var aa,bA,r,E,cR,aF,aG,bB,cS,cT,ab,bC,bD,F,G,bE int32
var aH,aI,bF,bG,aJ,bH,bI,bJ,bK,bL,H,cU,bM,bN,bO,w int32
var cV,cW,x,ac,ad,g,bP,bQ,bR,cX,bS,ae,s,bT,cY,cZ int32
var bU,bV,c0,bW,aK,af,c1,bX,c2,c3,aL,ag,c4,bY,bZ,b0 int32
var b1,c5,b2,c6,c7,c8,aM,b3,b4,aN,I,b5,c9,b6,da,db int32
var dc,aO,b7,ah,dd,de,df,b8,J,y,K,dg,aP,aQ,aR,b9 int32
var dh,ai,aj int32
ca=m.G0
d=ca-48
m.G0=d
if l3==0{goto z
}
bb=l0+4
ar=Fn35458(m,bb,l1,l2,1)
a=m.M
cv=m.ExcPending
if cv!=0{goto d
}
if ar==0{goto A
}
*_i32(a,uint32(d)+24)=0
*_i64(a,uint32(d)+16)=0
as=d+28
*_i32(a,uint32(d)+12)=as
if l3!=1{goto r
}
S= *_i32(a,uint32(l0)+184)
if S<=16{goto B
}
at=Fn34278(m,S)
a=m.M
cw=m.ExcPending
if cw!=0{goto d
}
if at==0{goto C
}
*_i32(a,uint32(d)+16)=S
*_i32(a,uint32(d)+12)=at
T=S
au=at
s:if T==0{goto r
}
base.MemoryFill(m,au,int32(0),T)
r:cz= *_i32(a,uint32(l0)+168)
cA= *_i32(a,uint32(l0)+160)
bd= *_i32(a,uint32(cA)+4)
cB=int32(*_u8(a,uint32(l0)+188))
if cB!=0{goto D
}
be=0
E:av=l0
i=l1
cC=l2
b=d
c=ar
j=l2-ar
bf=cz+be
cD=base.B2i32(l3==1)
v=as
U=bd
aw=bb
f:bg= *_i32(a,uint32(av)+172)
if cD==0{goto F
}
if U<=0{goto t
}
k=bg
V=0
G:cE= *_i32(a,uint32(av)+164)
l= *_i32(a,uint32(cE+V<<2))
if l!=0{goto H
}
bx=k
I:by=V+1
if by!=U{k=bx
V=by
goto G
}
t:bK= *_i32(a,uint32(b)+20)
bL=0
if base.B2i32(j==bL)&base.B2i32(cC!=c)==bL{goto J
}
if bK==0{goto K
}
bN=c-1
bO=int32(*_i8(a,uint32(i+bN)))
w=bO&255
if 0<=bO{goto L
}
*_i32(a,uint32(b)+44)=bN
x=b+44
if w&192!=128{goto a
}
ac= *_i32(a,uint32(x))
if ac<=0{goto a
}
ad=ac-1
g=int32(*_u8(a,uint32(i+ad)))
if uint32((g+62)&255)<=50{goto M
}
if ad<=0{goto a
}
if-65<base.I32_extend8_s(g){goto a
}
bS=w&63
ae=ac-2
s=int32(*_u8(a,uint32(i+ae)))
if uint32((s+32)&255)<=20{goto N
}
if ae<=0{goto a
}
if-65<base.I32_extend8_s(s){goto a
}
bU=ac-3
bV=int32(*_u8(a,uint32(i+bU)))
if 4<uint32((bV+16)&255){goto a
}
c0=int32(*_u8(a,uint32(int32(uint32(s)>>4))+uint32(_consts[341])))
bW=bV&7
if int32(uint32(c0)>>(uint(bW)%32))&1==0{goto a
}
*_i32(a,uint32(x))=bU
aK=s<<12&258048|bW<<18|(g<<6&4032|bS)
u:af=aK
k:c1= *_i32(a,uint32(b)+44)
bX=c-c1
c2=Fn35425(m,aw,af)
a=m.M
c3=m.ExcPending
if c3!=0{goto d
}
if c2!=0{goto O
}
aL=0-bX
P:if aL<=0{goto l
}
ag=aL
Q:if ag==c{goto R
}
c4= *_i32(a,uint32(b)+24)
bY=c4+ag
bZ= *_i32(a,uint32(b)+16)
if bZ<=bY{goto S
}
b0=0
T:b1=bY-b0
c5= *_i32(a,uint32(b)+12)
b2=b1+c5
c6=int32(*_u8(a,uint32(b2)))
if c6!=0{goto U
}
V: *_i32(a,uint32(b)+24)=b1
c=c-ag
j=0
goto f
g:m.G0=aj+48
return ai
z:ak=0
cb=m.G0
z=cb-16
m.G0=z
aS=l0+4
cc= *_i32(a,uint32(l0)+168)
cd= *_i32(a,uint32(l0)+160)
al= *_i32(a,uint32(cd)+4)
ce=int32(*_u8(a,uint32(l0)+188))
if ce!=0{goto W
}
aT=ak
X:aU=l2
Y:cf= *_i32(a,uint32(l0)+156)
h=Fn35458(m,cf,l1,aU,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto d
}
if h==0{B=ak
goto h
}
aV=h-1
aW=int32(*_i8(a,uint32(l1+aV)))
t=aW&255
if 0<=aW{goto Z
}
*_i32(a,uint32(z)+12)=aV
u=z+12
if t&192!=128{goto b
}
L= *_i32(a,uint32(u))
if L<=0{goto b
}
N=L-1
e=int32(*_u8(a,uint32(l1+N)))
if uint32((e+62)&255)<=50{goto aa
}
if N<=0{goto b
}
if-65<base.I32_extend8_s(e){goto b
}
a0=t&63
O=L-2
o=int32(*_u8(a,uint32(l1+O)))
if uint32((o+32)&255)<=20{goto ab
}
if O<=0{goto b
}
if-65<base.I32_extend8_s(o){goto b
}
a2=L-3
a3=int32(*_u8(a,uint32(l1+a2)))
if 4<uint32((a3+16)&255){goto b
}
cm=int32(*_u8(a,uint32(int32(uint32(o)>>4))+uint32(_consts[341])))
a4=a3&7
if int32(uint32(cm)>>(uint(a4)%32))&1==0{goto b
}
*_i32(a,uint32(u))=a2
am=o<<12&258048|a4<<18|(e<<6&4032|a0)
v:P=am
m:cn= *_i32(a,uint32(z)+12)
a5=h-cn
co=Fn35425(m,aS,P)
a=m.M
cp=m.ExcPending
if cp!=0{goto d
}
if co!=0{goto ac
}
an=0-a5
ad:if an<=0{a6=an
goto w
}
B=h
h:m.G0=z+16
ai=B
aj=d
goto g
W:aT=al*3
goto X
d:return 0
w:if base.B2i32(al<=0)==0{goto ae
}
af:ba=h+a6
if ba!=0{aU=ba
goto Y
}
B=ak
goto h
Z:ch=Fn35425(m,aS,t)
a=m.M
ci=m.ExcPending
if ci!=0{goto d
}
if ch==0{a6= -1
goto w
}
B=h
goto h
ag:am=65533
goto v
b:goto ag
aa:if uint32(e)<=223{goto ah
}
if uint32(e)<=239{goto ai
}
aY=e&7
aZ=int32(uint32(t)>>4)&11+26275337
aj:cj=int32(*_u8(a,uint32(aZ)))
if int32(uint32(cj)>>(uint(aY)%32))&1==0{goto b
}
*_i32(a,uint32(u))=N
P=65533
goto m
ah: *_i32(a,uint32(u))=N
P=t&63|e<<6-12288
goto m
ai:aX=5
aY=int32(uint32(t)>>(uint(aX)%32))&aX
aZ=e&15+9432376
goto aj
ab:if uint32(o)<=239{goto ak
}
cl=int32(*_u8(a,uint32(int32(uint32(e)>>4))+uint32(_consts[341])))
if int32(uint32(cl)>>(uint(o&7)%32))&1==0{goto b
}
*_i32(a,uint32(u))=O
P=65533
goto m
ak:a1=o&15
ck=int32(*_u8(a,uint32(a1)+uint32(_consts[340])))
if int32(uint32(ck)>>(uint(int32(uint32(e)>>5))%32))&1==0{goto b
}
*_i32(a,uint32(u))=O
am=e<<6&4032|a1<<12|a0
goto v
ac:an=a5
goto ad
ae:cq= *_i32(a,uint32(l0)+164)
cr= *_i32(a,uint32(l0)+172)
ao=cr
Q=0
al:A= *_i32(a,uint32(cq+Q<<2))
if A==0{goto i
}
if h<A{goto i
}
cs=int32(*_u8(a,uint32(Q+(cc+aT))))
if cs==255{goto i
}
ap=h+l1-A
aq=ao
a7=A+1
am:ct=int32(*_u8(a,uint32(ap)))
cu=int32(*_u8(a,uint32(aq)))
if ct!=cu{goto i
}
R=1
a8=a7-R
if R<a8{ap=ap+R
aq=aq+R
a7=a8
goto am
}
B=h
goto h
i:a9=Q+1
if a9!=al{ao=ao+A
Q=a9
goto al
}
goto af
A:ai=0
aj=d
goto g
B:bc=16
*_i32(a,uint32(d)+16)=bc
T=bc
au=as
goto s
C:cx= *_i32(a,uint32(d)+12)
cy= *_i32(a,uint32(d)+16)
T=cy
au=cx
goto s
D:be=bd*3
goto E
x:if aR==b9{ai=aP
aj=aQ
goto g
}
Fn34280(m,aR)
a=m.M
dh=m.ExcPending
if dh!=0{goto d
}
ai=aP
aj=aQ
goto g
an:dg= *_i32(a,uint32(y)+12)
aP=J
aQ=y
aR=dg
b9=K
goto x
e:goto an
y:if bG!=0{goto ao
}
bH=1
ap:if bH==0{goto t
}
bI=0
bJ=c-aJ
if bJ!=0{c=bJ
j=bI
goto f
}
J=bI
y=b
K=v
goto e
aq:cQ= *_i32(a,uint32(av)+164)
aD=0
Y=bg
n=aD
q=aD
Z=aD
ar:D= *_i32(a,uint32(cQ+Z<<2))
if D!=0{goto as
}
bE=Y
aH=n
aI=q
at:bF=Z+1
if bF!=U{Y=bE
n=aH
q=aI
Z=bF
goto ar
}
bG=base.B2i32(aH==0)
aJ=aI
goto y
F:if 0<U{goto aq
}
bG=1
aJ=0
goto y
H:ax=int32(*_u8(a,uint32(V+bf)))
if ax==255{goto n
}
if ax==254{goto au
}
ay=ax
av:if ay<j{goto aw
}
az=j
ax:bn=l-az
if c<bn{goto n
}
p=bn
aA=az
ay:cK=int32(*_i8(a,uint32(i+(c-p))))
if cK< -64{goto o
}
bo= *_i32(a,uint32(b)+12)
cL= *_i32(a,uint32(b)+24)
bp=cL+p
bq= *_i32(a,uint32(b)+16)
if bq<=bp{goto az
}
br=0
aA:bs=bo+(bp-br)
cM=int32(*_u8(a,uint32(bs)))
if cM!=0{goto o
}
aB=i+c-p
aC=k
bt=l+1
aB:cN=int32(*_u8(a,uint32(aB)))
cO=int32(*_u8(a,uint32(aC)))
if cN!=cO{goto o
}
X=1
bu=bt-X
if X<bu{aB=aB+X
aC=aC+X
bt=bu
goto aB
}
if c==p{goto aC
}
bv=1
*_u8(a,uint32(bs))=uint8(bv)
cP= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=cP+bv
o:if aA==0{goto n
}
bw=1
if c!=p{p=p+bw
aA=aA-bw
goto ay
}
n:bx=k+l
goto I
au:W= -1
if l==1{f=W
goto c
}
C=int32(*_u8(a,uint32(k)))
if uint32((C+11)&255)<205{f=W
goto c
}
bh=int32(*_u8(a,uint32(k)+1))
bi=base.I32_extend8_s(bh)
if C&240==224{goto aD
}
if uint32(C)<=223{goto aE
}
cH=int32(*_u8(a,uint32(int32(uint32(bh)>>4))+uint32(_consts[342])))
if int32(uint32(cH)>>(uint(C&7)%32))&1==0{f=W
goto c
}
bl= -2
if l==2{f=bl
goto c
}
cI=int32(*_i8(a,uint32(k)+2))
if-65<cI{f=bl
goto c
}
if l==3{goto aF
}
cJ=int32(*_i8(a,uint32(k)+3))
if cJ< -64{goto aG
}
bm= -3
aH:f=bm
c:ay=f+l
goto av
aD:cF=int32(*_u8(a,uint32(C&15)+uint32(_consts[340])))
if int32(uint32(cF)>>(uint(int32(uint32(bi&224)>>5))%32))&1==0{f=W
goto c
}
if l==2{goto aI
}
cG=int32(*_i8(a,uint32(k)+2))
if cG< -64{goto aJ
}
bj= -2
aK:f=bj
goto c
aI:f= -2
goto c
aJ:bj= -3
goto aK
aE:if bi< -64{goto aL
}
bk= -1
aM:f=bk
goto c
aL:bk= -2
goto aM
aF:f= -3
goto c
aG:bm= -4
goto aH
aw:az=ay
goto ax
az:br=bq
goto aA
aC:aP=0
aQ=b
aR=bo
b9=v
goto x
as:bz=int32(*_u8(a,uint32(Z+bf)))
if 253<uint32(bz){goto aN
}
aE=bz
aO:if aE<j{goto aP
}
aa=j
aQ:bA=D-aa
if c<bA{F=n
G=q
goto j
}
if aa<n{F=n
G=q
goto j
}
r=bA
E=aa
aR:cR=int32(*_i8(a,uint32(i+(c-r))))
if cR< -64{goto p
}
if base.B2i32(r<=q)&base.B2i32(E<=n)!=0{goto p
}
aF=i+c-r
aG=Y
bB=D+1
aS:cS=int32(*_u8(a,uint32(aF)))
cT=int32(*_u8(a,uint32(aG)))
if cS!=cT{goto p
}
ab=1
bC=bB-ab
if ab<bC{aF=aF+ab
aG=aG+ab
bB=bC
goto aS
}
F=E
G=r
j:bE=Y+D
aH=F
aI=G
goto at
aN:aE=D
goto aO
aP:aa=aE
goto aQ
aT:F=n
G=q
goto j
p:if c<=r{F=n
G=q
goto j
}
bD=1
if n<E{r=r+bD
E=E-bD
goto aR
}
goto aT
ao:bH=aJ
goto ap
l:aM= *_i32(a,uint32(b)+12)
b3= *_i32(a,uint32(b)+24)
b4=b3+1
aN= *_i32(a,uint32(b)+16)
if aN<=b4{goto q
}
I=b4
aU:b5=I+aM
c9=int32(*_u8(a,uint32(b5)))
if c9==0{goto aV
}
da=0
*_u8(a,uint32(b5))=uint8(da)
db= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=I
dc= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=dc-1
b8=I-db
aW:c=c-b8
j=0
goto f
J:if bK!=0{goto l
}
J=c
y=b
K=v
goto e
K:H=Fn35458(m,aw,i,c,1)
a=m.M
cU=m.ExcPending
if cU!=0{goto d
}
if H==0{J=H
y=b
K=v
goto e
}
bM=c-H
if bM!=0{c=H
j=bM
goto f
}
J=H
y=b
K=v
goto e
L:cV=Fn35425(m,aw,w)
a=m.M
cW=m.ExcPending
if cW!=0{goto d
}
if cV!=0{ag=1
goto Q
}
goto l
aX:aK=65533
goto u
a:goto aX
M:if uint32(g)<=223{goto aY
}
if uint32(g)<=239{goto aZ
}
bQ=g&7
bR=int32(uint32(w)>>4)&11+26275337
a0:cX=int32(*_u8(a,uint32(bR)))
if int32(uint32(cX)>>(uint(bQ)%32))&1==0{goto a
}
*_i32(a,uint32(x))=ad
af=65533
goto k
aY: *_i32(a,uint32(x))=ad
af=w&63|g<<6-12288
goto k
aZ:bP=5
bQ=int32(uint32(w)>>(uint(bP)%32))&bP
bR=g&15+9432376
goto a0
N:if uint32(s)<=239{goto a1
}
cZ=int32(*_u8(a,uint32(int32(uint32(g)>>4))+uint32(_consts[341])))
if int32(uint32(cZ)>>(uint(s&7)%32))&1==0{goto a
}
*_i32(a,uint32(x))=ae
af=65533
goto k
a1:bT=s&15
cY=int32(*_u8(a,uint32(bT)+uint32(_consts[340])))
if int32(uint32(cY)>>(uint(int32(uint32(g)>>5))%32))&1==0{goto a
}
*_i32(a,uint32(x))=ae
aK=g<<6&4032|bT<<12|bS
goto u
O:aL=bX
goto P
R:J=0
y=b
K=v
goto e
S:b0=bZ
goto T
U:c7=0
*_u8(a,uint32(b2))=uint8(c7)
c8= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=c8-1
goto V
q:aO= -1
a2:b7=1
ah=aO+b7
dd=int32(*_u8(a,uint32(aO+aM+b7)))
if dd==0{aO=ah
goto a2
}
de=0
*_u8(a,uint32(aM+ah))=uint8(de)
*_i32(a,uint32(b)+24)=ah
df= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=df-1
b8=aN-b3+ah
goto aW
aV:b6=I+1
if b6<aN{I=b6
goto aU
}
goto q
goto q
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
