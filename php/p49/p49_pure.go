//go:build !arm64 && !amd64

package p49
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p48"
"unsafe"
)
func Fn587(m*base.Module){return
}
func Fn2693(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,ub,uc,aY,ud,ue,uf,dc,ug,uh,fJ,ui,kL,uj,uk,fK int32
var kM,ul,kN,um,un,kO,uo,kP,fL,fM,up,fN,kQ,fO,fP,uq int32
var ur,bW,ap,kR,kS,fQ,us,P,ut,uu,uv,uw,ux,uy,uz,uA int32
var uB,uC,uD,aq,uE,kT,uF,fR,fS,kU,fT,uG,uH,aZ,fU,kV int32
var ar,uI,uJ,kW,uK,uL,kX,uM,uN,kY,uO,uP,kZ,k0,k1,k2 int32
var k3,uQ,k4,k5,fV,k6,b,uR,uS,uT,uU,ad,k7,dd,fW,k8 int32
var uV,fX,fY,fZ,f0,k9,de,df,la,lb,lc,uW,dg,a0,dh,f1 int32
var di,ld,le,lf,lg,uX,dj,uY,f2,uZ,u0,u1,lh,f3,li,lj int32
var lk,a1,as,bX,ll,dk,u2,dl,dm,u3,dn,u4,do,u5,dp,bY int32
var u6,bZ,a2,dq,lm,ln,u7,u8,u9,va,f4,lo,lp,lq,dr,lr int32
var ls,lt,lu,lv,lw,lx,ly,lz,lA,f5,f6,lB,vb,a3,lC,lD int32
var lE,vc,lF,vd,at,lG,ds,ve,lH,vf,lI,vg,lJ,vh,lK,dt int32
var lL,lM,lN,du,lO,f7,f8,dv,b0,f9,b1,au,av,lP,dw,vi int32
var lQ,vj,lR,vk,lS,vl,b2,lT,aw,lU,dx,vm,lV,vn,lW,vo int32
var lX,vp,b3,lY,lZ,ga,vq,l4,gb,l5,gc,vr,vs,vt,a4,vu int32
var b4,a5,a6,b5,gd,dy,l6,ge,vv,l7,vw,l8,l9,ma,vx,b6 int32
var dz,dA,vy,a7,gf,aD,mb,mc,vz,md,me,mf,mg,vA,mh,mi int32
var mj,mk,ml,vB,mm,mn,mo,mp,mq,vC,mr,ms,mt,X,Y,mu int32
var vD,vE,mv,vF,vG,vH,vI,vJ,vK,mw,gg,b7,mx,dB,vL,vM int32
var vN,vO,my,gh,v,ae,a8,gi,gj,gk,Z,dC,dD,b8,gl,mz int32
var mA,gm,mB,dE,vP,gn,gp,gq,gr,gs,b9,a9,ba,mC,dF,dG int32
var dH,dI,vQ,ca,vR,cb,vS,cc,vT,gt,mD,mE,mF,gu,mG,ax int32
var dJ,aa,vU,vV,vW,vX,vY,vZ,v0,v1,v2,mH,mI,mJ,dK,mK int32
var gv,mL,mM,af,mN,mO,mP,cd,gw,mQ,bb,mR,mS,mT,gx,gy int32
var gz,mU,bc,mV,v3,v4,bd,v5,v6,dL,mW,ce,dM,v7,mX,v8 int32
var v9,wa,mY,mZ,wb,m0,dN,dO,wc,wd,dP,cf,gA,dQ,m1,m2 int32
var m3,gB,cg,m4,m5,gC,ag,ch,ci,gD,cj,ck,we,gE,m6,wf int32
var m7,m8,m9,na,gF,wg,nb,nc,dR,wh,nd,ne,gG,wi,ab,aE int32
var be,cl,wj,gH,nf,wk,ng,nh,ni,nj,gI,wl,nk,nl,dS,wm int32
var nm,nn,gJ,wn,cm,aF,bf,no,np,nq,nr,ns,wo,gK,nt,nu int32
var wp,wq,r,bg,dT,cn,gL,nv,nw,wr,ws,wt,nx,ny,wu,nz int32
var dU,gM,nA,nB,gN,gO,nC,wv,ww,wx,wy,wz,wA,dV,nD,wB int32
var gP,nE,nF,nG,wC,nH,gQ,nI,wD,wE,wF,nJ,wG,wH,wI,nK int32
var wJ,nL,dW,nM,nN,wK,wL,wM,wN,nO,wO,nP,wP,wQ,dX,co int32
var nQ,cp,wR,nR,wS,nS,wT,wU,nT,wV,nU,wW,B,cq,aG,nV int32
var w,wX,gR,c,wY,gS,nW,wZ,nX,w0,w1,s,w2,dY,dZ,d0 int32
var gT,nY,nZ,n0,n1,gU,gV,d1,d2,n2,gW,n3,w3,gX,gY,w4 int32
var d,w5,i,w6,w7,w8,w9,xa,xb,xc,xd,xe,xf,xg,xh,xi int32
var xj,xk,xl,xm,xn,xo,xp,xq,xr,xs,xt,xu,xv,xw,xx,xy int32
var xz,xA,n4,n5,xB,n6,gZ,xC,g0,n7,d3,n8,xD,n9,oa,g1 int32
var ob,oc,od,oe,xE,xF,q,xG,L,C,ah,aH,aI,cr,g2,bh int32
var xH,d4,g3,of,xI,og,G,bi,xJ,d5,g4,oh,xK,oi,Q,bj int32
var d6,xL,g5,oj,xM,ok,R,bk,d7,xN,g6,ol,xO,om,ay,bl int32
var d8,xP,g7,on,xQ,oo,ai,bm,d9,xR,g8,op,xS,oq,ea,or int32
var os,ot,ou,ov,ow,ox,oy,g9,eb,xT,ec,ed,oz,ha,oA,oB int32
var oC,oD,oE,oF,xU,oG,oH,oI,oJ,hb,bn,oK,oL,xV,ee,xW int32
var oM,xX,xY,oN,oO,ef,hc,oP,oQ,aj,eg,hd,oR,eh,oS,ac int32
var oT,cs,ei,ej,ek,el,xZ,ct,x0,cu,x1,cv,x2,he,oU,oV int32
var oW,em,oX,oY,oZ,o0,o1,o2,en,o3,cw,eo,x3,o4,hf,o5 int32
var o6,o7,az,hg,ep,o8,hh,x4,o9,pa,hi,eq,pb,hj,x5,pc int32
var pd,er,hk,pe,pf,es,hl,pg,x6,x7,ph,p,t,hm,hn,ho int32
var hp,hq,hr,hs,ht,pi,pj,pk,pl,pm,N,D,ak,aJ,aK,cx int32
var hu,bo,x8,et,hv,pn,x9,po,H,bp,ya,eu,hw,pp,yb,pq int32
var S,bq,ev,yc,hx,pr,yd,ps,T,br,ew,ye,hy,pt,yf,pu int32
var aA,bs,ex,yg,hz,pv,yh,pw,al,bt,ey,yi,hA,px,yj,py int32
var ez,pz,pA,pB,pC,pD,pE,pF,pG,hB,eA,yk,eB,eC,pH,hC int32
var pI,pJ,pK,pL,pM,pN,yl,pO,pP,pQ,pR,hD,bu,pS,pT,ym int32
var eD,yn,pU,yo,yp,pV,pW,eE,hE,pX,O,E,am,aL,aM,cy int32
var hF,bv,yq,eF,hG,pY,yr,pZ,I,bw,ys,eG,hH,p0,yt,p1 int32
var U,bx,eH,yu,hI,p2,yv,p3,V,by,eI,yw,hJ,p4,yx,p5 int32
var aB,bz,eJ,yy,hK,p6,yz,p7,an,bA,eK,yA,hL,p8,yB,p9 int32
var eL,qa,qb,qc,qd,qe,qf,qg,qh,hM,eM,yC,eN,eO,qi,hN int32
var qj,qk,ql,qm,qn,qo,yD,qp,qq,qr,qs,hO,bB,qt,qu,yE int32
var eP,yF,qv,yG,yH,qw,qx,eQ,hP,qy,hQ,qz,cz,qA,qB,hR int32
var hS,yI,bC,bD,qC,qD,qE,aN,hT,eR,qF,eS,hU,hV,hW,cA int32
var hX,yJ,hY,cB,cC,cD,cE,cF,qG,hZ,h0,cG,qH,qI,qJ,qK int32
var h1,qL,h2,h3,h4,h5,h6,eT,eU,h7,h8,h9,qM,cH,ia,ib int32
var ic,id,cI,ie,ig,ih,ii,qN,eV,eW,eX,eY,aO,ij,ik,il int32
var qO,im,yK,yL,yM,qP,in,qQ,qR,qS,qT,qU,eZ,yN,yO,yP int32
var yQ,x,e0,u,F,j,yR,k,l,yS,yT,yU,yV,yW,yX,yY int32
var yZ,y0,y1,y2,y3,y4,y5,y6,y7,y8,y9,za,zb,zc,zd,ze int32
var zf,zg,zh,zi,zj,zk,zl,zm,zn,qV,qW,io,zo,e1,qX,qY int32
var ip,qZ,zp,q0,zq,q1,zr,zs,zt,q2,q3,iq,ir,is,it,ao int32
var iu,iv,iw,ix,iy,aP,iz,iA,iB,iC,e2,q4,iD,e3,q5,zu int32
var q6,e4,zv,zw,q7,q8,iE,iF,iG,iH,zx,q9,zy,ra,zz,rb int32
var rc,iI,iJ,rd,e5,re,rf,zA,zB,rg,rh,iK,iL,iM,ri,rj int32
var iN,zC,J,rk,rl,iO,rm,bE,rn,ro,bF,rp,bG,zD,cJ,rq int32
var cK,iP,cL,cM,cN,iQ,iR,rr,bH,rs,rt,ru,cO,iS,rv,bI int32
var rw,rx,ry,cP,iT,rz,bJ,rA,rB,rC,iU,iV,rD,rE,cQ,rF int32
var rG,e6,e7,e8,e9,zE,fa,zF,rH,zG,fb,iW,iX,fc,zH,cR int32
var iY,fd,rI,iZ,y,i0,zI,i1,i2,fe,ff,fg,zJ,rJ,i3,rK int32
var rL,rM,rN,rO,rP,aQ,i4,cS,i5,i6,i7,i8,i9,fh,zK,ja int32
var rQ,zL,jb,rR,zM,rS,rT,zN,rU,jc,rV,rW,aR,jd,cT,je int32
var jf,jg,jh,ji,fi,zO,jj,rX,zP,jk,rY,zQ,rZ,r0,zR,r1 int32
var jl,r2,r3,aS,jm,bK,jn,cU,jo,jp,jq,zS,jr,r4,zT,js int32
var r5,zU,r6,r7,zV,r8,r9,sa,aT,jt,bL,ju,cV,jv,jw,jx int32
var zW,jy,sb,zX,jz,sc,zY,sd,se,zZ,sf,sg,e,jA,z0,n int32
var z1,g,z2,z3,z4,z5,z6,z7,z8,sh,z9,Aa,Ab,Ac,Ad,Ae int32
var Af,Ag,Ah,Ai,Aj,Ak,Al,Am,An,Ao,Ap,Aq,Ar,As,At,Au int32
var Av,Aw,si,Ax,Ay,Az,AA,AB,AC,AD,AE,AF,AG,AH,AI,AJ int32
var AK,AL,AM,AN,AO,AP,AQ,AR,AS,AT,AU,AV,AW,AX,AY,AZ int32
var A0,A1,A2,sj,A3,sk,sl,jB,A4,fj,jC,A5,A6,fk,A7,A8 int32
var fl,A9,jD,jE,sm,sn,jF,jG,so,jH,sp,sq,sr,jI,ss,st int32
var su,sv,fm,sw,sx,sy,sz,sA,Ba,jJ,sB,Bb,Bc,Bd,Be,sC int32
var jK,jL,fn,sD,Bf,sE,jM,Bg,fo,jN,sF,sG,jO,Bh,K,sH int32
var sI,jP,sJ,bM,sK,sL,bN,sM,bO,Bi,cW,sN,cX,jQ,cY,cZ int32
var c0,jR,jS,sO,bP,sP,sQ,sR,c1,jT,sS,bQ,sT,sU,sV,c2 int32
var jU,sW,bR,sX,sY,sZ,jV,jW,s0,s1,c3,s2,s3,fp,fq,fr int32
var fs,Bj,ft,Bk,s4,Bl,fu,jX,jY,fv,Bm,c4,jZ,fw,s5,j0 int32
var z,j1,Bn,j2,j3,fx,fy,fz,Bo,s6,j4,s7,s8,s9,ta,tb int32
var tc,aU,j5,c5,j6,j7,j8,j9,ka,fA,Bp,kb,td,Bq,kc,te int32
var Br,tf,tg,Bs,th,kd,ti,tj,aV,ke,c6,kf,kg,kh,ki,kj int32
var fB,Bt,kk,tk,Bu,kl,tl,Bv,tm,tn,Bw,to,km,tp,tq,aW int32
var kn,bS,ko,c7,kp,kq,kr,Bx,ks,tr,By,kt,ts,Bz,tt,tu int32
var BA,tv,tw,tx,aX,ku,bT,kv,c8,kw,kx,ky,BB,kz,ty,BC int32
var kA,tz,BD,tA,tB,BE,tC,tD,f,kB,BF,o,BG,h,BH,BI int32
var BJ,BK,BL,BM,BN,tE,BO,BP,BQ,BR,BS,BT,BU,BV,BW,BX int32
var BY,BZ,B0,B1,B2,B3,B4,B5,B6,B7,B8,B9,Ca,Cb,tF,Cc int32
var Cd,Ce,Cf,Cg,Ch,Ci,Cj,Ck,Cl,Cm,Cn,Co,Cp,Cq,Cr,Cs int32
var Ct,Cu,Cv,Cw,Cx,Cy,Cz,CA,CB,CC,CD,CE,CF,CG,CH,tG int32
var CI,tH,tI,kC,tJ,tK,tL,tM,fC,CJ,kD,tN,CK,CL,CM,tO int32
var CN,CO,CP,c9,bU,W,aC,CQ,tP,tQ,tR,kE,tS,tT,CR,tU int32
var CS,CT,kF,tV,CU,tW,CV,CW,fD,fE,da,kG,CX,fF,bV,kH int32
var CY,tX,CZ,tY,tZ,C0,kI,db,t0,C1,t1,C2,C3,t2 int32
var t3,kJ,kK,t4,t5,t6,t7,t8 float64
var fG,t9,ua,fH,fI int64
_,_,_,_,_,_,_,_,_,_,_,_=vP,vQ,vR,vS,vT,xZ,x0,x1,x2,x3,x4,x5
A=0
if l3!=0{goto V
}
ue= *_i32(a,uint32(l0)+uint32(_consts[0]))
if ue!=0{goto W
}
return 1
o:return t2
f:t0= *_i32(a,uint32(db)+4)
if t0!=0{goto X
}
Y:t1= *_i32(a,uint32(db)+16)
if t1!=0{goto Z
}
p:Fn11415(m,db)
a=m.M
C3=m.ExcPending
if C3!=0{goto a
}
t2=kI
goto o
g:kH=0
aa:CY= *_i32(a,uint32(bV))
tX= *_i32(a,uint32(CY+kH))
if tX!=0{goto ab
}
ac:tY=kH+4
if tY!=128{kH=tY
goto aa
}
tZ= *_i32(a,uint32(bV))
if tZ==0{kI=fF
db=bV
goto f
}
Fn11415(m,tZ)
a=m.M
C0=m.ExcPending
if C0!=0{goto a
}
kI=fF
db=bV
goto f
q:if da==0{goto ad
}
kG=0
CX= *_i32(a,uint32(da))
if CX==kG{kI=kG
db=da
goto f
}
fF=kG
bV=da
goto g
d: *_i32(a,uint32(fD))=0
da=fE
goto q
b:CQ= *_i32(a,uint32(c9)+uint32(_consts[0]))
if CQ==0{da=aC
goto q
}
if bU==0{goto ae
}
Fn2713(m,W)
a=m.M
CW=m.ExcPending
if CW!=0{goto a
}
fD=bU
fE=aC
goto d
r:w=Fn11475(m,20,1)
a=m.M
wX=m.ExcPending
if wX!=0{goto a
}
if w==0{goto af
}
gR=0
*_i32(a,uint32(w)+12)=gR
*_i32(a,uint32(w)+4)=gR
c=Fn11474(m,128)
a=m.M
wY=m.ExcPending
if wY!=0{goto a
}
*_i32(a,uint32(w))=c
gS=gR
ag:nW=Fn11474(m,4096)
a=m.M
wZ=m.ExcPending
if wZ!=0{goto a
}
*_i32(a,uint32(gS+c))=nW
if nW==0{c9=l0
bU=l3
W=B
aC=w
goto b
}
nX=gS+4
if nX!=128{gS=nX
goto ag
}
w0=Fn11474(m,6)
a=m.M
w1=m.ExcPending
if w1!=0{goto a
}
s=Fn11474(m,2044)
a=m.M
w2=m.ExcPending
if w2!=0{goto a
}
*_i32(a,uint32(w)+16)=s
if s!=0{goto ah
}
ai:w3= *_i32(a,uint32(B)+4)
gX=w3*6+12
gY=Fn2757(m,w0,gX)
a=m.M
w4=m.ExcPending
if w4!=0{goto a
}
*_i32(a,uint32(w)+4)=gY
if gY==0{c9=l0
bU=l3
W=B
aC=w
goto b
}
if gX!=0{goto aj
}
ak:d=0
*_i32(a,uint32(w)+8)=d
w5= *_i32(a,uint32(c))
i=4096
base.MemoryFill(m,w5,d,i)
w6= *_i32(a,uint32(c)+4)
base.MemoryFill(m,w6,d,i)
w7= *_i32(a,uint32(c)+8)
base.MemoryFill(m,w7,d,i)
w8= *_i32(a,uint32(c)+12)
base.MemoryFill(m,w8,d,i)
w9= *_i32(a,uint32(c)+16)
base.MemoryFill(m,w9,d,i)
xa= *_i32(a,uint32(c)+20)
base.MemoryFill(m,xa,d,i)
xb= *_i32(a,uint32(c)+24)
base.MemoryFill(m,xb,d,i)
xc= *_i32(a,uint32(c)+28)
base.MemoryFill(m,xc,d,i)
xd= *_i32(a,uint32(c)+32)
base.MemoryFill(m,xd,d,i)
xe= *_i32(a,uint32(c)+36)
base.MemoryFill(m,xe,d,i)
xf= *_i32(a,uint32(c)+40)
base.MemoryFill(m,xf,d,i)
xg= *_i32(a,uint32(c)+44)
base.MemoryFill(m,xg,d,i)
xh= *_i32(a,uint32(c)+48)
base.MemoryFill(m,xh,d,i)
xi= *_i32(a,uint32(c)+52)
base.MemoryFill(m,xi,d,i)
xj= *_i32(a,uint32(c)+56)
base.MemoryFill(m,xj,d,i)
xk= *_i32(a,uint32(c)+60)
base.MemoryFill(m,xk,d,i)
xl= *_i32(a,uint32(c)+64)
base.MemoryFill(m,xl,d,i)
xm= *_i32(a,uint32(c)+68)
base.MemoryFill(m,xm,d,i)
xn= *_i32(a,uint32(c)+72)
base.MemoryFill(m,xn,d,i)
xo= *_i32(a,uint32(c)+76)
base.MemoryFill(m,xo,d,i)
xp= *_i32(a,uint32(c)+80)
base.MemoryFill(m,xp,d,i)
xq= *_i32(a,uint32(c)+84)
base.MemoryFill(m,xq,d,i)
xr= *_i32(a,uint32(c)+88)
base.MemoryFill(m,xr,d,i)
xs= *_i32(a,uint32(c)+92)
base.MemoryFill(m,xs,d,i)
xt= *_i32(a,uint32(c)+96)
base.MemoryFill(m,xt,d,i)
xu= *_i32(a,uint32(c)+100)
base.MemoryFill(m,xu,d,i)
xv= *_i32(a,uint32(c)+104)
base.MemoryFill(m,xv,d,i)
xw= *_i32(a,uint32(c)+108)
base.MemoryFill(m,xw,d,i)
xx= *_i32(a,uint32(c)+112)
base.MemoryFill(m,xx,d,i)
xy= *_i32(a,uint32(c)+116)
base.MemoryFill(m,xy,d,i)
xz= *_i32(a,uint32(c)+120)
base.MemoryFill(m,xz,d,i)
xA= *_i32(a,uint32(c)+124)
base.MemoryFill(m,xA,d,i)
n4= *_i32(a,uint32(l0)+8)
if n4<=d{goto s
}
n5= *_i32(a,uint32(l0)+4)
if n5<=0{goto s
}
xB= *_i32(a,uint32(l0)+uint32(_consts[1]))
n6= *_i32(a,uint32(cq))
gZ=0
al:xC= *_i32(a,uint32(xB+gZ<<2))
g0=xC
n7=n5+1
am:d3= *_i32(a,uint32(g0))
n8=0
if base.B2i32(d3==n6)&base.B2i32(n8<=n6)==n8{goto an
}
ao:oc=1
od=n7-oc
if oc<od{g0=g0+4
n7=od
goto am
}
oe=gZ+1
if oe!=n4{gZ=oe
goto al
}
s:xE=Fn2686(m,aG,32)
a=m.M
xF=m.ExcPending
if xF!=0{goto a
}
if xE!=0{x=l0
e0=l3
u=B
F=w
goto t
}
q=Fn11474(m,aG<<5)
a=m.M
xG=m.ExcPending
if xG!=0{goto a
}
if q==0{x=l0
e0=l3
u=B
F=w
goto t
}
ua=133143986176
*_i64(a,uint32(q)+16)=ua
*_i64(a,uint32(q)+8)=270582939648
*_i64(a,uint32(q))=ua
L= *_i32(a,uint32(q)+20)
C= *_i32(a,uint32(q)+16)
ah= *_i32(a,uint32(q)+12)
aH= *_i32(a,uint32(q)+8)
aI= *_i32(a,uint32(w))
cr= *_i32(a,uint32(q)+4)
g2= *_i32(a,uint32(q))
if g2<cr{goto ap
}
aq:G=g2
ar:if G<cr{goto as
}
at:Q=cr
au:if aH<ah{goto av
}
aw:R=aH
ax:if R<ah{goto ay
}
az:ay=ah
aA:if C<L{goto aB
}
aC:ai=C
aD:if ai<L{goto aE
}
aF:ea=L
aG:or=(ay-R)*12
os=(Q-G)<<4
ot=ea-ai
ou=ot<<3
*_i32(a,uint32(q)+24)=or*or+os*os+ou*ou
ov=0
if G<=Q{goto aH
}
oP=ov
aI: *_i32(a,uint32(q)+28)=oP
oQ=1
if aG<2{cz=oQ
goto u
}
aj=oQ
eg=0
hd=1
aJ:if aj<<1<=aG{goto aK
}
eh=0
if 3<=uint32(eg){goto aL
}
oZ=q
o0=eh
o1=eh
aM:o2=hd&3
en=oZ
o3=o0
cw=o1
aN:eo= *_i32(a,uint32(en+24))
x3=base.B2i32(cw<eo)
if cw<eo{goto aO
}
o4=cw
aP:if cw<eo{goto aQ
}
hf=o3
aR:o5=o2-1
if o5!=0{o2=o5
en=en+32
o3=hf
cw=o4
goto aN
}
p=hf
e:if p==0{cz=aj
goto u
}
t=q+aj<<5
hm= *_i32(a,uint32(p)+4)
*_i32(a,uint32(t)+4)=hm
hn= *_i32(a,uint32(p)+12)
*_i32(a,uint32(t)+12)=hn
ho= *_i32(a,uint32(p)+20)
*_i32(a,uint32(t)+20)=ho
hp= *_i32(a,uint32(p))
*_i32(a,uint32(t))=hp
hq= *_i32(a,uint32(p)+8)
*_i32(a,uint32(t)+8)=hq
hr= *_i32(a,uint32(p)+16)
*_i32(a,uint32(t)+16)=hr
hs=(hm-hp)<<4
ht=(hn-hq)*12
if ht<hs{goto aS
}
pi=ht
aT:if pi<(ho-hr)<<3{goto aU
}
pj=base.B2i32(hs<=ht)
aV:switch pj-1{case 0:goto aW
case 1:goto aX
default:}
pk=base.I32_div_s(hm+hp,int32(2))
*_i32(a,uint32(p)+4)=pk
*_i32(a,uint32(t))=pk+1
v:N= *_i32(a,uint32(p)+20)
D= *_i32(a,uint32(p)+16)
ak= *_i32(a,uint32(p)+12)
aJ= *_i32(a,uint32(p)+8)
aK= *_i32(a,uint32(w))
cx= *_i32(a,uint32(p)+4)
hu= *_i32(a,uint32(p))
if hu<cx{goto aY
}
aZ:H=hu
a0:if H<cx{goto a1
}
a2:S=cx
a3:if aJ<ak{goto a4
}
a5:T=aJ
a6:if T<ak{goto a7
}
a8:aA=ak
a9:if D<N{goto ba
}
bb:al=D
bc:if al<N{goto bd
}
be:ez=N
bf:pz=(aA-T)*12
pA=(S-H)<<4
pB=ez-al
pC=pB<<3
*_i32(a,uint32(p)+24)=pz*pz+pA*pA+pC*pC
pD=0
if H<=S{goto bg
}
pX=pD
bh: *_i32(a,uint32(p)+28)=pX
O= *_i32(a,uint32(t)+20)
E= *_i32(a,uint32(t)+16)
am= *_i32(a,uint32(t)+12)
aL= *_i32(a,uint32(t)+8)
aM= *_i32(a,uint32(w))
cy= *_i32(a,uint32(t)+4)
hF= *_i32(a,uint32(t))
if hF<cy{goto bi
}
bj:I=hF
bk:if I<cy{goto bl
}
bm:U=cy
bn:if aL<am{goto bo
}
bp:V=aL
bq:if V<am{goto br
}
bs:aB=am
bt:if E<O{goto bu
}
bv:an=E
bw:if an<O{goto bx
}
by:eL=O
bz:qa=(aB-V)*12
qb=(U-I)<<4
qc=eL-an
qd=qc<<3
*_i32(a,uint32(t)+24)=qa*qa+qb*qb+qd*qd
qe=0
if I<=U{goto bA
}
qy=qe
bB: *_i32(a,uint32(t)+28)=qy
hQ=1
qz=aj+hQ
if qz!=aG{aj=qz
eg=eg+hQ
hd=hd+hQ
goto aJ
}
cz=aG
u:qA=B+3088
qB=B+2064
hR=B+1040
hS=B+16
yI= *_i32(a,uint32(w))
bC=A
bC:bD=q+bC<<5
qC= *_i32(a,uint32(bD))
qD= *_i32(a,uint32(bD)+4)
if qD<qC{goto w
}
qE= *_i32(a,uint32(bD)+8)
aN= *_i32(a,uint32(bD)+16)
hT=1
eR= *_i32(a,uint32(bD)+20)
qF= *_i32(a,uint32(bD)+12)
eS=0
hU=eS
hV=eS
hW=eS
cA=qC
hX=eS
bD:if qE<=qF{goto bE
}
aO=hU
ij=hV
ik=hW
il=hX
bF:if cA!=qD{hU=aO
hV=ij
hW=ik
cA=cA+1
hX=il
goto bD
}
if aO==0{goto w
}
qO=bC<<2
im=aO>>1
yK=base.I32_div_s(ik+im,aO)
*_i32(a,uint32(hR+qO))=yK
yL=base.I32_div_s(im+il,aO)
*_i32(a,uint32(qO+hS))=yL
yM=base.I32_div_s(im+ij,aO)
qQ=yM
bG:qR=bC<<2
*_i32(a,uint32(qA+qR))=0
*_i32(a,uint32(qR+qB))=qQ
qS=bC+1
if qS!=cz{bC=qS
goto bC
}
*_i32(a,uint32(B)+12)=cz
qT= *_i32(a,uint32(cq))
if 0<=qT{goto bH
}
bI:Fn11415(m,q)
a=m.M
yQ=m.ExcPending
if yQ!=0{goto a
}
x=l0
e0=l3
u=B
F=w
t:j= *_i32(a,uint32(F))
yR= *_i32(a,uint32(j))
k=0
l=4096
base.MemoryFill(m,yR,k,l)
yS= *_i32(a,uint32(j)+4)
base.MemoryFill(m,yS,k,l)
yT= *_i32(a,uint32(j)+8)
base.MemoryFill(m,yT,k,l)
yU= *_i32(a,uint32(j)+12)
base.MemoryFill(m,yU,k,l)
yV= *_i32(a,uint32(j)+16)
base.MemoryFill(m,yV,k,l)
yW= *_i32(a,uint32(j)+20)
base.MemoryFill(m,yW,k,l)
yX= *_i32(a,uint32(j)+24)
base.MemoryFill(m,yX,k,l)
yY= *_i32(a,uint32(j)+28)
base.MemoryFill(m,yY,k,l)
yZ= *_i32(a,uint32(j)+32)
base.MemoryFill(m,yZ,k,l)
y0= *_i32(a,uint32(j)+36)
base.MemoryFill(m,y0,k,l)
y1= *_i32(a,uint32(j)+40)
base.MemoryFill(m,y1,k,l)
y2= *_i32(a,uint32(j)+44)
base.MemoryFill(m,y2,k,l)
y3= *_i32(a,uint32(j)+48)
base.MemoryFill(m,y3,k,l)
y4= *_i32(a,uint32(j)+52)
base.MemoryFill(m,y4,k,l)
y5= *_i32(a,uint32(j)+56)
base.MemoryFill(m,y5,k,l)
y6= *_i32(a,uint32(j)+60)
base.MemoryFill(m,y6,k,l)
y7= *_i32(a,uint32(j)+64)
base.MemoryFill(m,y7,k,l)
y8= *_i32(a,uint32(j)+68)
base.MemoryFill(m,y8,k,l)
y9= *_i32(a,uint32(j)+72)
base.MemoryFill(m,y9,k,l)
za= *_i32(a,uint32(j)+76)
base.MemoryFill(m,za,k,l)
zb= *_i32(a,uint32(j)+80)
base.MemoryFill(m,zb,k,l)
zc= *_i32(a,uint32(j)+84)
base.MemoryFill(m,zc,k,l)
zd= *_i32(a,uint32(j)+88)
base.MemoryFill(m,zd,k,l)
ze= *_i32(a,uint32(j)+92)
base.MemoryFill(m,ze,k,l)
zf= *_i32(a,uint32(j)+96)
base.MemoryFill(m,zf,k,l)
zg= *_i32(a,uint32(j)+100)
base.MemoryFill(m,zg,k,l)
zh= *_i32(a,uint32(j)+104)
base.MemoryFill(m,zh,k,l)
zi= *_i32(a,uint32(j)+108)
base.MemoryFill(m,zi,k,l)
zj= *_i32(a,uint32(j)+112)
base.MemoryFill(m,zj,k,l)
zk= *_i32(a,uint32(j)+116)
base.MemoryFill(m,zk,k,l)
zl= *_i32(a,uint32(j)+120)
base.MemoryFill(m,zl,k,l)
zm= *_i32(a,uint32(j)+124)
base.MemoryFill(m,zm,k,l)
if l1!=0{goto bJ
}
sy=0
sz= *_i32(a,uint32(x)+8)
if sz<=sy{goto h
}
sA= *_i32(a,uint32(x)+4)
if sA<=0{goto h
}
Ba= *_i32(a,uint32(F))
jJ=sy
bK:sB=jJ<<2
Bb= *_i32(a,uint32(u))
Bc= *_i32(a,uint32(sB+Bb))
Bd= *_i32(a,uint32(x)+uint32(_consts[1]))
Be= *_i32(a,uint32(Bd+sB))
sC=sA+1
jK=Bc
jL=Be
bL:fn= *_i32(a,uint32(jL))
sD= *_i32(a,uint32(x)+uint32(_consts[2]))
if sD<0{goto x
}
if fn!=sD{goto x
}
Bf= *_i32(a,uint32(u)+12)
tI=Bf
bM: *_u8(a,uint32(jK))=uint8(tI)
kC=1
tJ=sC-kC
if kC<tJ{sC=tJ
jK=jK+kC
jL=jL+4
goto bL
}
tK=jJ+1
if tK!=sz{jJ=tK
goto bK
}
h:if nV!=0{goto bN
}
bO:tM=1
if e0!=0{fF=tM
bV=F
goto g
}
fC=0
*_i32(a,uint32(x)+uint32(_consts[0]))=fC
CJ= *_i32(a,uint32(x)+8)
if fC<CJ{goto bP
}
bQ:CO= *_i32(a,uint32(x)+uint32(_consts[1]))
Fn11415(m,CO)
a=m.M
CP=m.ExcPending
if CP!=0{goto a
}
*_i32(a,uint32(x)+uint32(_consts[1]))=0
fF=tM
bV=F
goto g
i:if l3!=0{goto bR
}
nG=0
*_i32(a,uint32(l0)+uint32(_consts[0]))=nG
wC= *_i32(a,uint32(l0)+8)
if nG<wC{goto bS
}
bT:wH= *_i32(a,uint32(l0)+uint32(_consts[1]))
Fn11415(m,wH)
a=m.M
wI=m.ExcPending
if wI!=0{goto a
}
nK=0
*_i32(a,uint32(l0)+uint32(_consts[1]))=nK
wJ= *_i32(a,uint32(r)+8)
if nK<wJ{goto bU
}
bV:nP=0
*_i32(a,uint32(l0)+uint32(_consts[0]))=nP
wP= *_i32(a,uint32(r)+12)
*_i32(a,uint32(l0)+12)=wP
wQ= *_i32(a,uint32(r)+uint32(_consts[2]))
*_i32(a,uint32(l0)+uint32(_consts[2]))=wQ
dX=nP
bW:co=l0+dX
nQ=16
cp=dX+r
wR= *_i32(a,uint32(cp+nQ))
*_i32(a,uint32(co+nQ))=wR
nR=1040
wS= *_i32(a,uint32(cp+nR))
*_i32(a,uint32(co+nR))=wS
nS=2064
wT= *_i32(a,uint32(cp+nS))
*_i32(a,uint32(co+nS))=wT
wU= *_i32(a,uint32(cp)+uint32(_consts[3]))
*_i32(a,uint32(co)+uint32(_consts[3]))=wU
nT=3088
wV= *_i32(a,uint32(cp+nT))
*_i32(a,uint32(co+nT))=wV
nU=dX+4
if nU!=1024{dX=nU
goto bW
}
Fn2713(m,r)
a=m.M
wW=m.ExcPending
if wW!=0{goto a
}
return 1
y:ny= *_i32(a,uint32(l0)+8)
if ny<=0{goto i
}
wu= *_i32(a,uint32(l0)+4)
nz=ny
dU=wu
gM=A
bX:if 0<dU{goto bY
}
gP=nz
nE=dU
bZ:nF=gM+1
if nF<gP{nz=gP
dU=nE
gM=nF
goto bX
}
goto i
b0:wt= *_i32(a,uint32(l0)+uint32(_consts[0]))
if wt==0{t2=A
goto o
}
fD=l0
fE=A
goto d
z:kS= *_i32(a,uint32(l0)+uint32(_consts[4]))
if kS!=0{goto b1
}
fQ=2
b2:us=m.G0
P=us-1072
m.G0=P
base.MemoryFill(m,P+48,int32(0),int32(1024))
if uint32(ap-257)<=4294967039{goto b3
}
uu= *_i32(a,uint32(l0)+4)
uv= *_i32(a,uint32(l0)+8)
uw=Fn2686(m,uu,uv)
a=m.M
ux=m.ExcPending
if ux!=0{goto a
}
if uw!=0{r=A
goto c
}
uy= *_i32(a,uint32(l0)+8)
uz= *_i32(a,uint32(l0)+4)
uA=Fn2686(m,uy*uz,4)
a=m.M
uB=m.ExcPending
if uB!=0{goto a
}
if uA!=0{r=A
goto c
}
uC= *_i32(a,uint32(l0)+4)
uD= *_i32(a,uint32(l0)+8)
aq=Fn11474(m,uC*uD<<2)
a=m.M
uE=m.ExcPending
if uE!=0{goto a
}
if aq==0{r=A
goto c
}
kT= *_i32(a,uint32(l0)+8)
if 0<kT{goto b4
}
b5:b=Fn11474(m,8340)
a=m.M
uR=m.ExcPending
if uR!=0{goto a
}
if b==0{goto b6
}
uT= *_i32(a,uint32(l0)+4)
uU= *_i32(a,uint32(l0)+8)
ad=b+1040
k7=0
base.MemoryFill(m,ad,k7,int32(5120))
*_i32(a,uint32(b)+12)=ap
if fQ<=k7{goto b7
}
dd=fQ
b8: *_i32(a,uint32(b)+8)=dd
*_i32(a,uint32(b)+uint32(_consts[5]))=aq
fW=uU*uT<<2
*_i32(a,uint32(b)+4)=fW
k8=b+7184
uV=base.I32_div_u_s(int32(65536),ap)
fX=0
fY=fX
fZ=fX
f0=fX
k9=ap
b9:de=fZ+b
df=base.I32_div_u_s(fY,ap)
*_i32(a,uint32(de+1048))=df
*_i32(a,uint32(de+1052))=df
*_i32(a,uint32(de+1044))=df
*_i32(a,uint32(de+1040))=df
la=f0+b
*_i32(a,uint32(la)+uint32(_consts[6]))=0
*_i32(a,uint32(la)+uint32(_consts[7]))=uV
lb=k9-1
if lb!=0{fY=fY+4096
fZ=fZ+20
f0=f0+4
k9=lb
goto b9
}
lc=3
uW=base.I32_div_s(dd-1,lc)
*_i32(a,uint32(b))=uW+30
dg=785664
a0=lc
dh=512
f1=0
ca:di=f1+b
ld=261120
*_i32(a,uint32(di)+uint32(_consts[8]))=dg*a0&ld
le=262144
*_i32(a,uint32(di)+uint32(_consts[9]))=le-dh*(a0-1)
*_i32(a,uint32(di)+uint32(_consts[10]))=(dg-523776)*(a0-2)&ld
*_i32(a,uint32(di)+uint32(_consts[11]))=le-(dh-512)*(a0-3)
lf=a0+4
if lf!=35{dg=dg+1047552
a0=lf
dh=dh+1024
f1=f1+16
goto ca
}
lg=32
*_i32(a,uint32(P)+32)=lg
Fn2709(m,5,9769679,P+lg)
a=m.M
uX=m.ExcPending
if uX!=0{goto a
}
dj=base.I32_div_s(fW,dd<<2)
uY=base.I32_div_s(dj,int32(100))
f2= *_i32(a,uint32(b)+4)
uZ=base.I32_rem_s(f2,int32(499))
if uZ!=0{f3=1996
goto A
}
u0=base.I32_rem_s(f2,int32(491))
if u0!=0{f3=1964
goto A
}
u1=base.I32_rem_s(f2,int32(487))
if u1!=0{goto cb
}
lh=2012
cc:f3=lh
A:if dj<=0{goto cd
}
if uint32(dj+99)<199{goto ce
}
li=uY
cf:lj=aq+fW
lk=b+8212
a1=aq
as=1024
bX=32
ll=A
dk=2048
cg:u2=int32(*_u8(a,uint32(a1)+1))
dl=4
dm=u2<<(uint(dl)%32)
u3=int32(*_u8(a,uint32(a1)+3))
dn=u3<<(uint(dl)%32)
u4=int32(*_u8(a,uint32(a1)+2))
do=u4<<(uint(dl)%32)
u5=int32(*_u8(a,uint32(a1)))
dp=u5<<(uint(dl)%32)
bY=0
u6= *_i32(a,uint32(b)+12)
if bY<u6{goto ch
}
a3=bY
lC=bY
ci:lD=lC<<2
lE=k8+lD
vc= *_i32(a,uint32(lE))
*_i32(a,uint32(lE))=vc- -64
lF=lD+(b+6160)
vd= *_i32(a,uint32(lF))
*_i32(a,uint32(lF))=vd-65536
at=ad+a3*20
lG= *_i32(a,uint32(at))
ds= -1024
ve=base.I32_div_s((lG-dp)*as,ds)
*_i32(a,uint32(at))=ve+lG
lH= *_i32(a,uint32(at)+4)
vf=base.I32_div_s((lH-do)*as,ds)
*_i32(a,uint32(at)+4)=vf+lH
lI= *_i32(a,uint32(at)+8)
vg=base.I32_div_s((lI-dn)*as,ds)
*_i32(a,uint32(at)+8)=vg+lI
lJ= *_i32(a,uint32(at)+12)
vh=base.I32_div_s((lJ-dm)*as,ds)
*_i32(a,uint32(at)+12)=vh+lJ
if bX==0{goto B
}
lK=a3-bX
dt=lK|lK>>31
lL=a3+1
lM=a3+bX
lN= *_i32(a,uint32(b)+12)
if lM<lN{goto cj
}
du=lN
ck:lO=base.B2i32(lL<du)
f7=a3-1
if base.B2i32(lO==0)&base.B2i32(f7<=dt)!=0{goto B
}
f8=lO
dv=lk
b0=f7
f9=base.B2i32(dt<f7)
b1=lL
C:au= *_i32(a,uint32(dv))
if f8&1!=0{goto cl
}
b2=b1
cm:lT=dv+4
if f9&1!=0{goto cn
}
b3=b0
co:lY=base.B2i32(dt<b3)
lZ=base.B2i32(b2<du)
if b2<du{f8=lZ
dv=lT
b0=b3
f9=lY
b1=b2
goto C
}
if dt<b3{f8=lZ
dv=lT
b0=b3
f9=lY
b1=b2
goto C
}
B:ga=a1+f3
if uint32(lj)<=uint32(ga){goto cp
}
l5=ga
cq:gc=ll+1
vr=base.I32_rem_u_s(gc,li)
if vr!=0{b6=as
dz=bX
dA=dk
goto j
}
vs= *_i32(a,uint32(b))
vt=base.I32_div_s(as,vs)
a4=as-vt
vu=base.I32_div_s(dk,int32(-30))
b4=vu+dk
a5=b4>>6
if a5<2{goto cr
}
a6=a5*a5
b5=0
gd= -1024
dy=lk
l6=a6<<8
cs:ge=8
vv=base.I32_div_s((a6-b5*b5)<<(uint(ge)%32),a6)
*_i32(a,uint32(dy-4))=vv*a4
l7=b5+1
vw=base.I32_div_s((a6-l7*l7)<<(uint(ge)%32),a6)
*_i32(a,uint32(dy))=vw*a4
l8=gd+l6
l9=dy+ge
ma=b5+2
if a5&2147483646!=ma{b5=ma
gd=gd-2048
dy=l9
l6=l8
goto cs
}
if b4&64==0{b6=a4
dz=a5
dA=b4
goto j
}
vx=base.I32_div_s(l8,a6)
*_i32(a,uint32(l9-4))=vx*a4
b6=a4
dz=a5
dA=b4
j:if gc!=dj{a1=l5
as=b6
bX=dz
ll=gc
dk=dA
goto cg
}
t8=base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(b6),float32(0.0009765625)))
ct: *_f64(a,uint32(P)+16)=t8
Fn2709(m,5,9833286,P+16)
a=m.M
vy=m.ExcPending
if vy!=0{goto a
}
a7= *_i32(a,uint32(b)+12)
if 0<a7{goto cu
}
*_i32(a,uint32(b)+16)=127
bb=0
cv:mR=7
mS=bb&mR
if mS!=mR{goto cw
}
gz=bb
cx:if uint32(bb-248)<7{goto D
}
mU=gz-255
bc=b+gz<<2
cy:fG=1095216660735
*_i64(a,uint32(bc+44))=fG
*_i64(a,uint32(bc+36))=fG
*_i64(a,uint32(bc+28))=fG
*_i64(a,uint32(bc+20))=fG
mV=mU+8
if mV!=0{mU=mV
bc=bc+32
goto cy
}
D:v3= *_i32(a,uint32(l0)+4)
v4= *_i32(a,uint32(l0)+8)
bd=Fn2711(m,v3,v4)
a=m.M
v5=m.ExcPending
if v5!=0{goto a
}
if bd==0{goto E
}
v6= *_i32(a,uint32(bd)+12)
dL=0
mW=ap
cz:ce=dL+bd
dM=P+48+dL
v7=int32(*_u8(a,uint32(dM)))
*_i32(a,uint32(ce+16))=v7
*_i32(a,uint32(ce+3088))=0
mX=1
v8=int32(*_u8(a,uint32(dM+mX)))
*_i32(a,uint32(ce+1040))=v8
v9=int32(*_u8(a,uint32(dM+2)))
*_i32(a,uint32(ce+2064))=v9
wa=int32(*_u8(a,uint32(dM+3)))
*_i32(a,uint32(ce)+uint32(_consts[3]))=wa
mY=mW-mX
if mY!=0{dL=dL+4
mW=mY
goto cz
}
*_i32(a,uint32(bd)+12)=v6+ap
mZ= *_i32(a,uint32(l0)+8)
if mZ<=0{goto E
}
wb= *_i32(a,uint32(l0)+4)
m0=mZ
dN=wb
dO=0
cA:if 0<dN{goto cB
}
gK=m0
nt=dN
cC:nu=dO+1
if nu<gK{m0=gK
dN=nt
dO=nu
goto cA
}
E:Fn11415(m,aq)
a=m.M
wp=m.ExcPending
if wp!=0{goto a
}
Fn11415(m,b)
a=m.M
wq=m.ExcPending
if wq!=0{goto a
}
r=bd
c:m.G0=P+1072
if r==0{goto cD
}
if kR==0{goto i
}
bg= *_i32(a,uint32(r)+12)
dT= *_i32(a,uint32(r)+uint32(_consts[2]))
if dT<0{goto F
}
if bg<=dT{goto F
}
*_i32(a,uint32(r+dT<<2)+uint32(_consts[3]))=127
nx=dT
goto y
cE:fN= *_i32(a,uint32(l0)+uint32(_consts[2]))
kQ=base.B2i32(0<=fN)
if 0<=fN{goto cF
}
fO=256
cG:if l2<fO{goto cH
}
fP=fO
cI:uq= *_i32(a,uint32(l0)+uint32(_consts[12]))
if uq!=2{goto cJ
}
Fn2713(m,aY)
a=m.M
ur=m.ExcPending
if ur!=0{goto a
}
bW=fN
ap=fP
kR=kQ
goto z
W:fJ= *_i32(a,uint32(l0)+uint32(_consts[2]))
ui= *_i32(a,uint32(l0)+8)
kL=Fn11475(m,4,ui)
a=m.M
uj=m.ExcPending
if uj!=0{goto a
}
*_i32(a,uint32(l0))=kL
if kL==0{goto b0
}
uk= *_i32(a,uint32(l0)+8)
if uk<=0{goto cK
}
fK=A
kM=A
cL:ul= *_i32(a,uint32(l0)+4)
kN=Fn11475(m,1,ul)
a=m.M
um=m.ExcPending
if um!=0{goto a
}
un= *_i32(a,uint32(l0))
*_i32(a,uint32(un+fK))=kN
if kN==0{goto cM
}
kO=kM+1
uo= *_i32(a,uint32(l0)+8)
if kO<uo{fK=fK+4
kM=kO
goto cL
}
cK:kP=base.B2i32(0<=fJ)
if 0<=fJ{goto cN
}
fL=256
cO:if l2<fL{goto cP
}
fM=fL
cQ:up= *_i32(a,uint32(l0)+uint32(_consts[12]))
if up==2{bW=fJ
ap=fM
kR=kP
goto z
}
B=l0
cq=l0+4112
aG=fM
nV=kP
goto r
cR:uf= *_i32(a,uint32(l0)+uint32(_consts[0]))
if uf!=0{goto cE
}
dc=0
ug= *_i32(a,uint32(l0)+4)
uh= *_i32(a,uint32(l0)+8)
Fn2740(m,aY,l0,dc,dc,dc,dc,ug,uh)
a=m.M
*_i32(a,uint32(l3))=aY
return 1
V:ub= *_i32(a,uint32(l0)+4)
uc= *_i32(a,uint32(l0)+8)
aY=Fn2711(m,ub,uc)
a=m.M
ud=m.ExcPending
if ud!=0{goto a
}
*_i32(a,uint32(l3))=aY
if aY!=0{goto cR
}
return 0
a:return 0
cM:c9=l0
bU=l3
W=l0
aC=A
goto b
cN:fL=255
goto cO
cP:fM=l2
goto cQ
cF:fO=255
goto cG
cH:fP=l2
goto cI
cJ:B=aY
cq=l0+4112
aG=fP
nV=kQ
goto r
b1:fQ=kS
goto b2
b3: *_i32(a,uint32(P))=256
Fn2708(m,9772058,P)
a=m.M
ut=m.ExcPending
if ut!=0{goto a
}
r=A
goto c
b4:uF= *_i32(a,uint32(l0)+4)
fR=uF
fS=aq
kU=kT
fT=A
cS:if 0<fR{goto cT
}
k4=fR
k5=fS
fV=kU
cU:k6=fT+1
if k6<fV{fR=k4
fS=k5
kU=fV
fT=k6
goto cS
}
goto b5
cT:uG= *_i32(a,uint32(l0)+uint32(_consts[1]))
uH= *_i32(a,uint32(uG+fT<<2))
aZ=fS
fU=uH
kV=0
cV:ar= *_i32(a,uint32(fU))
uI= *_i32(a,uint32(l0)+uint32(_consts[0]))
if uI!=0{goto cW
}
uJ= *_i32(a,uint32(l0+6200+ar<<2))
kW=uJ
cX: *_u8(a,uint32(aZ))=uint8(kW)
uK= *_i32(a,uint32(l0)+uint32(_consts[0]))
if uK!=0{goto cY
}
uL= *_i32(a,uint32(l0+16+ar<<2))
kX=uL
cZ: *_u8(a,uint32(aZ+1))=uint8(kX)
uM= *_i32(a,uint32(l0)+uint32(_consts[0]))
if uM!=0{goto c0
}
uN= *_i32(a,uint32(l0+2064+ar<<2))
kY=uN
c1: *_u8(a,uint32(aZ+2))=uint8(kY)
uO= *_i32(a,uint32(l0)+uint32(_consts[0]))
if uO!=0{goto c2
}
uP= *_i32(a,uint32(l0+1040+ar<<2))
kZ=uP
c3: *_u8(a,uint32(aZ+3))=uint8(kZ)
k0=4
k1=aZ+k0
k2=kV+1
k3= *_i32(a,uint32(l0)+4)
if k2<k3{aZ=k1
fU=fU+k0
kV=k2
goto cV
}
uQ= *_i32(a,uint32(l0)+8)
k4=k3
k5=k1
fV=uQ
goto cU
cW:kW=int32(uint32(ar)>>24)&127
goto cX
cY:kX=int32(uint32(ar)>>16)
goto cZ
c0:kY=ar
goto c1
c2:kZ=int32(uint32(ar)>>8)
goto c3
b6:Fn11415(m,aq)
a=m.M
uS=m.ExcPending
if uS!=0{goto a
}
r=A
goto c
b7:dd=3
goto b8
cb:lh=1948
goto cc
cd:t8=float64(1)
goto ct
ce:li=1
goto cf
ch:t3=float64(2.147483647e+09)
bZ=k8
a2=b+1052
dq=0
lm=bY
ln=bY
kJ=t3
kK=t3
c4:u7= *_i32(a,uint32(a2-4))
u8= *_i32(a,uint32(a2-8))
u9= *_i32(a,uint32(a2-12))
va= *_i32(a,uint32(a2))
f4= *_i32(a,uint32(bZ))
*_i32(a,uint32(bZ))=f4-f4>>10
lo=bZ-1024
lp= *_i32(a,uint32(lo))
*_i32(a,uint32(lo))=f4&-1024+lp
lq=u8-do
dr=31
lr=lq>>(uint(dr)%32)
ls=u9-dp
lt=ls>>(uint(dr)%32)
lu=u7-dn
lv=lu>>(uint(dr)%32)
lw=va-dm
lx=lw>>(uint(dr)%32)
ly=lq^lr-lr+(ls^lt-lt)+(lu^lv-lv)+(lw^lx-lx)
t4=base.F64_convert_i32_u(ly)
lz=base.F64_gt(kK,t4)
if lz!=0{goto c5
}
t5=kK
c6:t6=base.F64_convert_i32_s(ly-lp>>12)
lA=base.F64_gt(kJ,t6)
if lA!=0{goto c7
}
t7=kJ
c8:if lz!=0{goto c9
}
f5=ln
da:if lA!=0{goto db
}
f6=lm
dc:lB=dq+1
vb= *_i32(a,uint32(b)+12)
if lB<vb{bZ=bZ+4
a2=a2+20
dq=lB
lm=f6
ln=f5
kJ=t7
kK=t5
goto c4
}
a3=f6
lC=f5
goto ci
c5:t5=t4
goto c6
c7:t7=t6
goto c8
c9:f5=dq
goto da
db:f6=dq
goto dc
cj:du=lM
goto ck
cl:av=ad+b1*20
lP= *_i32(a,uint32(av))
dw= -262144
vi=base.I32_div_s((lP-dp)*au,dw)
*_i32(a,uint32(av))=vi+lP
lQ= *_i32(a,uint32(av)+4)
vj=base.I32_div_s((lQ-do)*au,dw)
*_i32(a,uint32(av)+4)=vj+lQ
lR= *_i32(a,uint32(av)+8)
vk=base.I32_div_s((lR-dn)*au,dw)
*_i32(a,uint32(av)+8)=vk+lR
lS= *_i32(a,uint32(av)+12)
vl=base.I32_div_s((lS-dm)*au,dw)
*_i32(a,uint32(av)+12)=vl+lS
b2=b1+1
goto cm
cn:aw=ad+b0*20
lU= *_i32(a,uint32(aw))
dx= -262144
vm=base.I32_div_s((lU-dp)*au,dx)
*_i32(a,uint32(aw))=vm+lU
lV= *_i32(a,uint32(aw)+4)
vn=base.I32_div_s((lV-do)*au,dx)
*_i32(a,uint32(aw)+4)=vn+lV
lW= *_i32(a,uint32(aw)+8)
vo=base.I32_div_s((lW-dn)*au,dx)
*_i32(a,uint32(aw)+8)=vo+lW
lX= *_i32(a,uint32(aw)+12)
vp=base.I32_div_s((lX-dm)*au,dx)
*_i32(a,uint32(aw)+12)=vp+lX
b3=b0-1
goto co
cp:vq= *_i32(a,uint32(b)+4)
l4=ga
dd:gb=0-vq+l4
if uint32(lj)<=uint32(gb){l4=gb
goto dd
}
l5=gb
goto cq
cr:b6=a4
dz=0
dA=b4
goto j
cu:gf=0
aD=b+1056
de: *_i32(a,uint32(aD))=gf
mb=aD-16
mc=255
vz= *_i32(a,uint32(mb))
md=(vz+8)>>4
if mc<=md{goto df
}
me=md
dg: *_i32(a,uint32(mb))=me
mf=aD-12
mg=255
vA= *_i32(a,uint32(mf))
mh=(vA+8)>>4
if mg<=mh{goto dh
}
mi=mh
di: *_i32(a,uint32(mf))=mi
mj=8
mk=aD-mj
ml=255
vB= *_i32(a,uint32(mk))
mm=(vB+mj)>>4
if ml<=mm{goto dj
}
mn=mm
dk: *_i32(a,uint32(mk))=mn
mo=4
mp=aD-mo
mq=255
vC= *_i32(a,uint32(mp))
mr=(vC+8)>>(uint(mo)%32)
if mq<=mr{goto dl
}
ms=mr
dm: *_i32(a,uint32(mp))=ms
mt=gf+1
if a7!=mt{gf=mt
aD=aD+20
goto de
}
if a7==1{goto dn
}
X=b
Y=P+48
mu=0
do:vD= *_i32(a,uint32(X+1052))
*_u8(a,uint32(Y))=uint8(vD)
vE= *_i32(a,uint32(X+1048))
*_u8(a,uint32(Y+1))=uint8(vE)
mv=2
vF= *_i32(a,uint32(X+1044))
*_u8(a,uint32(Y+mv))=uint8(vF)
vG= *_i32(a,uint32(X+1040))
*_u8(a,uint32(Y+3))=uint8(vG)
vH= *_i32(a,uint32(X+1072))
*_u8(a,uint32(Y+4))=uint8(vH)
vI= *_i32(a,uint32(X+1068))
*_u8(a,uint32(Y+5))=uint8(vI)
vJ= *_i32(a,uint32(X+1064))
*_u8(a,uint32(Y+6))=uint8(vJ)
vK= *_i32(a,uint32(X+1060))
*_u8(a,uint32(Y+7))=uint8(vK)
mw=Y+8
gg=mu+mv
if a7&2147483646!=gg{X=X+40
Y=mw
mu=gg
goto do
}
if a7&1==0{goto dp
}
b7=mw
mx=gg
dq:dB=ad+mx*20
vL= *_i32(a,uint32(dB)+12)
*_u8(a,uint32(b7))=uint8(vL)
vM= *_i32(a,uint32(dB)+8)
*_u8(a,uint32(b7)+1)=uint8(vM)
vN= *_i32(a,uint32(dB)+4)
*_u8(a,uint32(b7)+2)=uint8(vN)
vO= *_i32(a,uint32(dB))
*_u8(a,uint32(b7)+3)=uint8(vO)
dp:my=b+16
gh=0
v=gh
ae=gh
a8=a7
gi=gh
gj=b+1068
gk=3
dr:Z=ad+v*20
dC= *_i32(a,uint32(Z)+8)
dD=v+1
if a8<=dD{ax=dC
dJ=v
goto G
}
if(a8+(v^-1))&3!=0{goto ds
}
gq=dC
gr=dD
gs=v
dt:if uint32(a8-v-2)<3{ax=gq
dJ=gs
goto G
}
b9=gq
a9=b+1108+gr*20
ba=gr
mC=gs
du:dF= *_i32(a,uint32(a9))
dG= *_i32(a,uint32(a9-20))
dH= *_i32(a,uint32(a9-40))
dI= *_i32(a,uint32(a9-60))
vQ=base.B2i32(dI<b9)
if dI<b9{goto dv
}
ca=b9
dw:vR=base.B2i32(dH<ca)
if dH<ca{goto dx
}
cb=ca
dy:vS=base.B2i32(dG<cb)
if dG<cb{goto dz
}
cc=cb
dA:vT=base.B2i32(dF<cc)
if dF<cc{goto dB
}
gt=cc
dC:if dI<b9{goto dD
}
mD=mC
dE:if dH<ca{goto dF
}
mE=mD
dG:if dG<cb{goto dH
}
mF=mE
dI:if dF<cc{goto dJ
}
gu=mF
dK:mG=ba+4
if mG!=a8{b9=gt
a9=a9+80
ba=mG
mC=gu
goto du
}
ax=gt
dJ=gu
G:if v!=dJ{goto dL
}
dM:if ax!=ae{goto dN
}
cd=ae
gw=gi
dO:mQ= *_i32(a,uint32(b)+12)
if dD<mQ{v=dD
ae=cd
a8=mQ
gi=gw
gj=gj+20
gk=gk+3
goto dr
}
*_i32(a,uint32(my+cd<<2))=int32(uint32(gw+255)>>1)
if 254<cd{goto D
}
bb=cd
goto cv
df:me=mc
goto dg
dh:mi=mg
goto di
dj:mn=ml
goto dk
dl:ms=mq
goto dm
dn:b7=P+48
mx=0
goto dq
ds:b8=dC
gl=gj
mz=0
mA=v
dP:gm=mz+1
mB=gm+v
dE= *_i32(a,uint32(gl))
vP=base.B2i32(dE<b8)
if dE<b8{goto dQ
}
gn=mA
dR:if dE<b8{goto dS
}
gp=b8
dT:if gm!=(a8+gk)&3{b8=gp
gl=gl+20
mz=gm
mA=gn
goto dP
}
gq=gp
gr=mB+1
gs=gn
goto dt
dQ:gn=mB
goto dR
dS:gp=dE
goto dT
dv:ca=dI
goto dw
dx:cb=dH
goto dy
dz:cc=dG
goto dA
dB:gt=dF
goto dC
dD:mD=ba
goto dE
dF:mE=ba+1
goto dG
dH:mF=ba+2
goto dI
dJ:gu=ba+3
goto dK
dL:aa=ad+dJ*20
vU= *_i32(a,uint32(aa))
vV= *_i32(a,uint32(Z))
*_i32(a,uint32(aa))=vV
vW= *_i32(a,uint32(aa)+4)
vX= *_i32(a,uint32(Z)+4)
*_i32(a,uint32(aa)+4)=vX
vY= *_i32(a,uint32(aa)+8)
*_i32(a,uint32(aa)+8)=dC
vZ= *_i32(a,uint32(aa)+12)
v0= *_i32(a,uint32(Z)+12)
*_i32(a,uint32(aa)+12)=v0
*_i32(a,uint32(Z))=vU
*_i32(a,uint32(Z)+4)=vW
*_i32(a,uint32(Z)+8)=vY
*_i32(a,uint32(Z)+12)=vZ
v1= *_i32(a,uint32(aa)+16)
v2= *_i32(a,uint32(Z)+16)
*_i32(a,uint32(aa)+16)=v2
*_i32(a,uint32(Z)+16)=v1
goto dM
dN:mH=ae<<2
mI=1
*_i32(a,uint32(my+mH))=int32(uint32(v+gi)>>(uint(mI)%32))
mJ=ae+mI
if ax<=mJ{goto H
}
dK=(ax+(ae^ -1))&7
if dK!=0{goto dU
}
mM=mJ
dV:if uint32(ax-ae-2)<7{goto H
}
af=b+(ae+dK)<<2
mN=mM
dW: *_i32(a,uint32(af+48))=v
*_i32(a,uint32(af+44))=v
*_i32(a,uint32(af+40))=v
*_i32(a,uint32(af+36))=v
mO=af+32
*_i32(a,uint32(mO))=v
*_i32(a,uint32(af+28))=v
*_i32(a,uint32(af+24))=v
*_i32(a,uint32(af+20))=v
mP=mN+8
if ax!=mP{af=mO
mN=mP
goto dW
}
H:cd=ax
gw=v
goto dO
dU:mK=dK
gv=mH+(b+20)
dX: *_i32(a,uint32(gv))=v
mL=mK-1
if mL!=0{mK=mL
gv=gv+4
goto dX
}
mM=ae+dK+1
goto dV
cw:mT=0
gx=bb<<2+b+20
dY: *_i32(a,uint32(gx))=255
gy=mT+1
if mS^gy!=7{mT=gy
gx=gx+4
goto dY
}
gz=gy+bb
goto cx
cB:wc= *_i32(a,uint32(bd))
wd= *_i32(a,uint32(wc+dO<<2))
dP=0
dZ:cf= *_i32(a,uint32(b)+12)
gA=2
dQ=aq+(dP+dN*dO)<<(uint(gA)%32)
m1=int32(*_u8(a,uint32(dQ)))
m2=int32(*_u8(a,uint32(dQ+1)))
m3=int32(*_u8(a,uint32(dQ+gA)))
gB=int32(*_u8(a,uint32(dQ+3)))
cg= *_i32(a,uint32(b+16+gB<<(uint(gA)%32)))
m4=0
m5=base.B2i32(m4<cg)
if m5==m4{goto d0
}
d1:gC=base.B2i32(cg<cf)
ag=1000
ch=cg
ci=cg-1
gD=m5
cj=0
I:if gC&1==0{goto d2
}
ck=ad+ch*20
we= *_i32(a,uint32(ck)+8)
gE=we-gB
if ag<=gE{goto d3
}
m6=ch+1
wf= *_i32(a,uint32(ck)+4)
m7=wf-m3
m8=31
m9=m7>>(uint(m8)%32)
na=gE>>(uint(m8)%32)
gF=m7^m9-m9+(gE^na-na)
if gF<ag{goto d4
}
dR=gF
d5:if dR<ag{goto d6
}
gG=dR
d7:if ag<=gG{goto d8
}
wi= *_i32(a,uint32(ck)+16)
ab=gG
aE=m6
be=wi
k:if gD&1==0{goto d9
}
cl=ad+ci*20
wj= *_i32(a,uint32(cl)+8)
gH=gB-wj
if ab<=gH{goto ea
}
nf=ci-1
wk= *_i32(a,uint32(cl)+4)
ng=wk-m3
nh=31
ni=ng>>(uint(nh)%32)
nj=gH>>(uint(nh)%32)
gI=ng^ni-ni+(gH^nj-nj)
if gI<ab{goto eb
}
dS=gI
ec:if dS<ab{goto ed
}
gJ=dS
ee:if ab<=gJ{goto ef
}
wn= *_i32(a,uint32(cl)+16)
cm=gJ
aF=nf
bf=wn
l:no=base.B2i32(0<=aF)
np=base.B2i32(aE<cf)
if aE<cf{gC=np
ag=cm
ch=aE
ci=aF
gD=no
cj=bf
goto I
}
if 0<=aF{gC=np
ag=cm
ch=aE
ci=aF
gD=no
cj=bf
goto I
}
nq=bf
eg: *_u8(a,uint32(dP+wd))=uint8(nq)
nr=dP+1
ns= *_i32(a,uint32(l0)+4)
if nr<ns{dP=nr
goto dZ
}
wo= *_i32(a,uint32(l0)+8)
gK=wo
nt=ns
goto cC
d0:if cf<=cg{nq=0
goto eg
}
goto d1
d2:ab=ag
aE=ch
be=cj
goto k
d3:ab=ag
aE=cf
be=cj
goto k
d4:wg= *_i32(a,uint32(ck)+12)
nb=wg-m2
nc=nb>>31
dR=nb^nc-nc+gF
goto d5
d6:wh= *_i32(a,uint32(ck))
nd=wh-m1
ne=nd>>31
gG=nd^ne-ne+dR
goto d7
d8:ab=ag
aE=m6
be=cj
goto k
d9:cm=ab
aF=ci
bf=be
goto l
ea:cm=ab
aF= -1
bf=be
goto l
eb:wl= *_i32(a,uint32(cl)+12)
nk=wl-m2
nl=nk>>31
dS=nk^nl-nl+gI
goto ec
ed:wm= *_i32(a,uint32(cl))
nm=wm-m1
nn=nm>>31
gJ=nm^nn-nn+dS
goto ee
ef:cm=ab
aF=nf
bf=be
goto l
cD:return 0
F:if bg<=255{goto eh
}
ei:Fn2713(m,r)
a=m.M
ws=m.ExcPending
if ws!=0{goto a
}
return 0
eh:cn=r+bg<<2
gL=255
*_i32(a,uint32(cn+1040))=int32(uint32(bW)>>8)&gL
nv=16
*_i32(a,uint32(cn+nv))=int32(uint32(bW)>>(uint(nv)%32))&gL
*_i32(a,uint32(cn+2064))=bW&gL
*_i32(a,uint32(cn)+uint32(_consts[3]))=127
nw=0
*_i32(a,uint32(cn+3088))=nw
*_i32(a,uint32(r)+uint32(_consts[2]))=bg
wr= *_i32(a,uint32(r)+12)
*_i32(a,uint32(r)+12)=wr+1
if nw<=bg{nx=bg
goto y
}
goto ei
bY:nA=0
nB=gM<<2
gN=nA
gO=nA
nC=dU
ej:wv= *_i32(a,uint32(l0)+uint32(_consts[1]))
ww= *_i32(a,uint32(wv+nB))
wx= *_i32(a,uint32(ww+gN))
if bW==wx{goto ek
}
dV=nC
el:nD=gO+1
if nD<dV{gN=gN+4
gO=nD
nC=dV
goto ej
}
wB= *_i32(a,uint32(l0)+8)
gP=wB
nE=dV
goto bZ
ek:wy= *_i32(a,uint32(r))
wz= *_i32(a,uint32(wy+nB))
*_u8(a,uint32(wz+gO))=uint8(nx)
wA= *_i32(a,uint32(l0)+4)
dV=wA
goto el
bR: *_i32(a,uint32(l3))=r
return 1
bS:nH=0
gQ=nH
nI=nH
em:wD= *_i32(a,uint32(l0)+uint32(_consts[1]))
wE= *_i32(a,uint32(wD+gQ))
Fn11415(m,wE)
a=m.M
wF=m.ExcPending
if wF!=0{goto a
}
nJ=nI+1
wG= *_i32(a,uint32(l0)+8)
if nJ<wG{gQ=gQ+4
nI=nJ
goto em
}
goto bT
bU:nL=0
dW=nL
nM=nL
en:nN= *_i32(a,uint32(r)+4)
if nN!=0{goto eo
}
ep:nO=nM+1
wO= *_i32(a,uint32(r)+8)
if nO<wO{dW=dW+4
nM=nO
goto en
}
goto bV
eo:wK= *_i32(a,uint32(l0))
wL= *_i32(a,uint32(wK+dW))
wM= *_i32(a,uint32(r))
wN= *_i32(a,uint32(wM+dW))
base.MemoryCopy(m,wL,wN,nN)
goto ep
af:c9=l0
bU=l3
W=B
aC=0
goto b
ah: *_i64(a,uint32(s)+1020)=4294967296
*_i64(a,uint32(s)+1028)=12884901890
*_i64(a,uint32(s)+1012)= -2
*_i64(a,uint32(s)+1036)=21474836484
*_i64(a,uint32(s)+1004)= -8589934596
*_i64(a,uint32(s)+1044)=30064771078
*_i64(a,uint32(s)+996)= -17179869190
*_i64(a,uint32(s)+1052)=38654705672
*_i64(a,uint32(s)+988)= -25769803784
*_i64(a,uint32(s)+1060)=47244640266
*_i64(a,uint32(s)+980)= -34359738378
*_i64(a,uint32(s)+1068)=55834574860
*_i64(a,uint32(s)+972)= -42949672972
*_i64(a,uint32(s)+1076)=64424509454
*_i64(a,uint32(s)+964)= -51539607566
*_i32(a,uint32(s)+960)= -15
*_i32(a,uint32(w)+12)=s+1020
dY=s+952
dZ=16
d0= -16
gT=A
eq:nY=s+gT
*_i32(a,uint32(nY+1084))=dZ
*_i32(a,uint32(dY+4))=d0
*_i32(a,uint32(nY+1088))=dZ
*_i32(a,uint32(dY))=d0
nZ=8
n0=1
n1=gT+nZ
if n1!=128{dY=dY-nZ
dZ=dZ+n0
d0=d0-n0
gT=n1
goto eq
}
gU=0
gV=832
er:d1=s+gV
d2= -32
*_i32(a,uint32(d1-8))=d2
n2=s+gU
t9=137438953504
*_i64(a,uint32(n2+1212))=t9
*_i64(a,uint32(n2+1220))=t9
*_i32(a,uint32(d1-4))=d2
gW=16
*_i32(a,uint32(d1-gW))=d2
*_i32(a,uint32(d1-12))=d2
n3=gV-gW
if n3!=0{gU=gU+gW
gV=n3
goto er
}
goto ai
aj:base.MemoryFill(m,gY,int32(0),gX)
goto ak
an:xD= *_i32(a,uint32(c+int32(uint32(d3)>>17)&124))
n9=xD+int32(uint32(d3)>>4)&4032+int32(uint32(d3)>>2)&62
oa=int32(*_u16(a,uint32(n9)))
g1=oa+1
if g1!=g1&65535{goto es
}
ob=g1
et: *_u16(a,uint32(n9))=uint16(ob)
goto ao
es:ob=oa
goto et
ap:bh=g2
eu:if aH<=ah{goto ev
}
ew:if bh!=cr{bh=bh+1
goto eu
}
goto aq
ev:xH= *_i32(a,uint32(aI+bh<<2))
d4=aH
ex:if C<=L{goto ey
}
ez:if d4!=ah{d4=d4+1
goto ex
}
goto ew
ey:g3=xH+C<<1+d4<<6
of=L-C+1
eA:xI=int32(*_u16(a,uint32(g3)))
if xI!=0{goto eB
}
og=of-1
if og!=0{g3=g3+2
of=og
goto eA
}
goto ez
eB: *_i32(a,uint32(q))=bh
G=bh
goto ar
as:bi=cr
eC:if aH<=ah{goto eD
}
eE:if G<bi{bi=bi-1
goto eC
}
goto at
eD:xJ= *_i32(a,uint32(aI+bi<<2))
d5=aH
eF:if C<=L{goto eG
}
eH:if d5!=ah{d5=d5+1
goto eF
}
goto eE
eG:g4=xJ+C<<1+d5<<6
oh=L-C+1
eI:xK=int32(*_u16(a,uint32(g4)))
if xK!=0{goto eJ
}
oi=oh-1
if oi!=0{g4=g4+2
oh=oi
goto eI
}
goto eH
eJ: *_i32(a,uint32(q)+4)=bi
Q=bi
goto au
av:bj=aH
eK:if G<=Q{goto eL
}
eM:if ah!=bj{bj=bj+1
goto eK
}
goto aw
eL:d6=G
eN:if C<=L{goto eO
}
eP:if d6!=Q{d6=d6+1
goto eN
}
goto eM
eO:xL= *_i32(a,uint32(aI+d6<<2))
g5=xL+bj<<6+C<<1
oj=L-C+1
eQ:xM=int32(*_u16(a,uint32(g5)))
if xM!=0{goto eR
}
ok=oj-1
if ok!=0{g5=g5+2
oj=ok
goto eQ
}
goto eP
eR: *_i32(a,uint32(q)+8)=bj
R=bj
goto ax
ay:bk=ah
eS:if G<=Q{goto eT
}
eU:if R<bk{bk=bk-1
goto eS
}
goto az
eT:d7=G
eV:if C<=L{goto eW
}
eX:if d7!=Q{d7=d7+1
goto eV
}
goto eU
eW:xN= *_i32(a,uint32(aI+d7<<2))
g6=xN+bk<<6+C<<1
ol=L-C+1
eY:xO=int32(*_u16(a,uint32(g6)))
if xO!=0{goto eZ
}
om=ol-1
if om!=0{g6=g6+2
ol=om
goto eY
}
goto eX
eZ: *_i32(a,uint32(q)+12)=bk
ay=bk
goto aA
aB:bl=C
e0:if G<=Q{goto e1
}
e2:if bl!=L{bl=bl+1
goto e0
}
goto aC
e1:d8=G
e3:if R<=ay{goto e4
}
e5:if d8!=Q{d8=d8+1
goto e3
}
goto e2
e4:xP= *_i32(a,uint32(aI+d8<<2))
g7=xP+R<<6+bl<<1
on=ay-R+1
e6:xQ=int32(*_u16(a,uint32(g7)))
if xQ!=0{goto e7
}
oo=on-1
if oo!=0{g7=g7- -64
on=oo
goto e6
}
goto e5
e7: *_i32(a,uint32(q)+16)=bl
ai=bl
goto aD
aE:bm=L
e8:if G<=Q{goto e9
}
fa:if ai<bm{bm=bm-1
goto e8
}
goto aF
e9:d9=G
fb:if R<=ay{goto fc
}
fd:if d9!=Q{d9=d9+1
goto fb
}
goto fa
fc:xR= *_i32(a,uint32(aI+d9<<2))
g8=xR+R<<6+bm<<1
op=ay-R+1
fe:xS=int32(*_u16(a,uint32(g8)))
if xS!=0{goto ff
}
oq=op-1
if oq!=0{g8=g8- -64
op=oq
goto fe
}
goto fd
ff: *_i32(a,uint32(q)+20)=bm
ea=bm
goto aG
aH:ow=ea+1
ox=3
oy=(ow-ai)&ox
g9=ov
eb=G
fg:if R<=ay{goto fh
}
hc=g9
fi:if eb!=Q{g9=hc
eb=eb+1
goto fg
}
oP=hc
goto aI
fh:xT= *_i32(a,uint32(aI+eb<<2))
ec=R
ed=g9
fj:if ea<ai{ef=ed
goto J
}
oz=xT+ai<<1+ec<<6
if oy==0{goto fk
}
ha=oz
oA=ai
oB=ed
oC=oy
fl:oD=ha+2
oE=1
oF=oA+oE
xU=int32(*_u16(a,uint32(ha)))
oG=oB+base.B2i32(xU!=0)
oH=oC-oE
if oH!=0{ha=oD
oA=oF
oB=oG
oC=oH
goto fl
}
oI=oD
oJ=oF
hb=oG
fm:if uint32(ot)<uint32(ox){ef=hb
goto J
}
bn=oI
oK=ow-oJ
oL=hb
fn:xV=int32(*_u16(a,uint32(bn)))
ee=0
xW=int32(*_u16(a,uint32(bn+2)))
oM=4
xX=int32(*_u16(a,uint32(bn+oM)))
xY=int32(*_u16(a,uint32(bn+6)))
oN=oL+base.B2i32(xV!=ee)+base.B2i32(xW!=ee)+base.B2i32(xX!=ee)+base.B2i32(xY!=ee)
oO=oK-oM
if oO!=0{bn=bn+8
oK=oO
oL=oN
goto fn
}
ef=oN
J:if ay!=ec{ec=ec+1
ed=ef
goto fj
}
hc=ef
goto fi
fk:oI=oz
oJ=ai
hb=ed
goto fm
K:x6= *_i32(a,uint32(es)+28)
if x6<=pg{p=hl
goto e
}
x7= *_i32(a,uint32(es)+24)
if 0<x7{goto fo
}
ph=hl
fp:p=ph
goto e
fq:o6=0
o7=aj& -2
az=q
hg=o6
ep=o6
fr:o8= *_i32(a,uint32(az+28))
if ep<o8{goto fs
}
hi=hg
eq=ep
ft:pb= *_i32(a,uint32(az+60))
if eq<pb{goto fu
}
er=hi
hk=eq
fv:pe=az- -64
pf=o7-2
if pf!=0{o7=pf
az=pe
hg=er
ep=hk
goto fr
}
if aj&1==0{p=er
goto e
}
es=pe
hl=er
pg=hk
goto K
aK:if eg!=0{goto fq
}
oR=0
es=q
hl=oR
pg=oR
goto K
aL:oS=aj& -4
ac=q
oT=eh
cs=eh
fw:ei= *_i32(a,uint32(ac+120))
ej= *_i32(a,uint32(ac+88))
ek= *_i32(a,uint32(ac+56))
el= *_i32(a,uint32(ac+24))
xZ=base.B2i32(cs<el)
if cs<el{goto fx
}
ct=cs
fy:x0=base.B2i32(ct<ek)
if ct<ek{goto fz
}
cu=ct
fA:x1=base.B2i32(cu<ej)
if cu<ej{goto fB
}
cv=cu
fC:x2=base.B2i32(cv<ei)
if cv<ei{goto fD
}
he=cv
fE:if cs<el{goto fF
}
oU=oT
fG:if ct<ek{goto fH
}
oV=oU
fI:if cu<ej{goto fJ
}
oW=oV
fK:if cv<ei{goto fL
}
em=oW
fM:oX=ac+128
oY=oS-4
if oY!=0{oS=oY
ac=oX
oT=em
cs=he
goto fw
}
if aj&3==0{p=em
goto e
}
oZ=oX
o0=em
o1=he
goto aM
fx:ct=el
goto fy
fz:cu=ek
goto fA
fB:cv=ej
goto fC
fD:he=ei
goto fE
fF:oU=ac
goto fG
fH:oV=ac+32
goto fI
fJ:oW=ac- -64
goto fK
fL:em=ac+96
goto fM
aO:o4=eo
goto aP
aQ:hf=en
goto aR
fs:hh= *_i32(a,uint32(az+24))
x4=base.B2i32(0<hh)
if 0<hh{goto fN
}
o9=hg
fO:if 0<hh{goto fP
}
pa=ep
fQ:hi=o9
eq=pa
goto ft
fN:o9=az
goto fO
fP:pa=o8
goto fQ
fu:hj= *_i32(a,uint32(az+56))
x5=base.B2i32(0<hj)
if 0<hj{goto fR
}
pc=hi
fS:if 0<hj{goto fT
}
pd=eq
fU:er=pc
hk=pd
goto fv
fR:pc=az+32
goto fS
fT:pd=pb
goto fU
fo:ph=es
goto fp
aX:pm=base.I32_div_s(hr+ho,int32(2))
*_i32(a,uint32(p)+20)=pm
*_i32(a,uint32(t)+16)=pm+1
goto v
aW:pl=base.I32_div_s(hq+hn,int32(2))
*_i32(a,uint32(p)+12)=pl
*_i32(a,uint32(t)+8)=pl+1
goto v
aS:pi=hs
goto aT
aU:pj=2
goto aV
aY:bo=hu
fV:if aJ<=ak{goto fW
}
fX:if bo!=cx{bo=bo+1
goto fV
}
goto aZ
fW:x8= *_i32(a,uint32(aK+bo<<2))
et=aJ
fY:if D<=N{goto fZ
}
f0:if et!=ak{et=et+1
goto fY
}
goto fX
fZ:hv=x8+D<<1+et<<6
pn=N-D+1
f1:x9=int32(*_u16(a,uint32(hv)))
if x9!=0{goto f2
}
po=pn-1
if po!=0{hv=hv+2
pn=po
goto f1
}
goto f0
f2: *_i32(a,uint32(p))=bo
H=bo
goto a0
a1:bp=cx
f3:if aJ<=ak{goto f4
}
f5:if H<bp{bp=bp-1
goto f3
}
goto a2
f4:ya= *_i32(a,uint32(aK+bp<<2))
eu=aJ
f6:if D<=N{goto f7
}
f8:if eu!=ak{eu=eu+1
goto f6
}
goto f5
f7:hw=ya+D<<1+eu<<6
pp=N-D+1
f9:yb=int32(*_u16(a,uint32(hw)))
if yb!=0{goto ga
}
pq=pp-1
if pq!=0{hw=hw+2
pp=pq
goto f9
}
goto f8
ga: *_i32(a,uint32(p)+4)=bp
S=bp
goto a3
a4:bq=aJ
gb:if H<=S{goto gc
}
gd:if ak!=bq{bq=bq+1
goto gb
}
goto a5
gc:ev=H
ge:if D<=N{goto gf
}
gg:if ev!=S{ev=ev+1
goto ge
}
goto gd
gf:yc= *_i32(a,uint32(aK+ev<<2))
hx=yc+bq<<6+D<<1
pr=N-D+1
gh:yd=int32(*_u16(a,uint32(hx)))
if yd!=0{goto gi
}
ps=pr-1
if ps!=0{hx=hx+2
pr=ps
goto gh
}
goto gg
gi: *_i32(a,uint32(p)+8)=bq
T=bq
goto a6
a7:br=ak
gj:if H<=S{goto gk
}
gl:if T<br{br=br-1
goto gj
}
goto a8
gk:ew=H
gm:if D<=N{goto gn
}
gp:if ew!=S{ew=ew+1
goto gm
}
goto gl
gn:ye= *_i32(a,uint32(aK+ew<<2))
hy=ye+br<<6+D<<1
pt=N-D+1
gq:yf=int32(*_u16(a,uint32(hy)))
if yf!=0{goto gr
}
pu=pt-1
if pu!=0{hy=hy+2
pt=pu
goto gq
}
goto gp
gr: *_i32(a,uint32(p)+12)=br
aA=br
goto a9
ba:bs=D
gs:if H<=S{goto gt
}
gu:if bs!=N{bs=bs+1
goto gs
}
goto bb
gt:ex=H
gv:if T<=aA{goto gw
}
gx:if ex!=S{ex=ex+1
goto gv
}
goto gu
gw:yg= *_i32(a,uint32(aK+ex<<2))
hz=yg+T<<6+bs<<1
pv=aA-T+1
gy:yh=int32(*_u16(a,uint32(hz)))
if yh!=0{goto gz
}
pw=pv-1
if pw!=0{hz=hz- -64
pv=pw
goto gy
}
goto gx
gz: *_i32(a,uint32(p)+16)=bs
al=bs
goto bc
bd:bt=N
gA:if H<=S{goto gB
}
gC:if al<bt{bt=bt-1
goto gA
}
goto be
gB:ey=H
gD:if T<=aA{goto gE
}
gF:if ey!=S{ey=ey+1
goto gD
}
goto gC
gE:yi= *_i32(a,uint32(aK+ey<<2))
hA=yi+T<<6+bt<<1
px=aA-T+1
gG:yj=int32(*_u16(a,uint32(hA)))
if yj!=0{goto gH
}
py=px-1
if py!=0{hA=hA- -64
px=py
goto gG
}
goto gF
gH: *_i32(a,uint32(p)+20)=bt
ez=bt
goto bf
bg:pE=ez+1
pF=3
pG=(pE-al)&pF
hB=pD
eA=H
gI:if T<=aA{goto gJ
}
hE=hB
gK:if eA!=S{hB=hE
eA=eA+1
goto gI
}
pX=hE
goto bh
gJ:yk= *_i32(a,uint32(aK+eA<<2))
eB=T
eC=hB
gL:if ez<al{eE=eC
goto L
}
pH=yk+al<<1+eB<<6
if pG==0{goto gM
}
hC=pH
pI=al
pJ=eC
pK=pG
gN:pL=hC+2
pM=1
pN=pI+pM
yl=int32(*_u16(a,uint32(hC)))
pO=pJ+base.B2i32(yl!=0)
pP=pK-pM
if pP!=0{hC=pL
pI=pN
pJ=pO
pK=pP
goto gN
}
pQ=pL
pR=pN
hD=pO
gO:if uint32(pB)<uint32(pF){eE=hD
goto L
}
bu=pQ
pS=pE-pR
pT=hD
gP:ym=int32(*_u16(a,uint32(bu)))
eD=0
yn=int32(*_u16(a,uint32(bu+2)))
pU=4
yo=int32(*_u16(a,uint32(bu+pU)))
yp=int32(*_u16(a,uint32(bu+6)))
pV=pT+base.B2i32(ym!=eD)+base.B2i32(yn!=eD)+base.B2i32(yo!=eD)+base.B2i32(yp!=eD)
pW=pS-pU
if pW!=0{bu=bu+8
pS=pW
pT=pV
goto gP
}
eE=pV
L:if aA!=eB{eB=eB+1
eC=eE
goto gL
}
hE=eE
goto gK
gM:pQ=pH
pR=al
hD=eC
goto gO
bi:bv=hF
gQ:if aL<=am{goto gR
}
gS:if bv!=cy{bv=bv+1
goto gQ
}
goto bj
gR:yq= *_i32(a,uint32(aM+bv<<2))
eF=aL
gT:if E<=O{goto gU
}
gV:if eF!=am{eF=eF+1
goto gT
}
goto gS
gU:hG=yq+E<<1+eF<<6
pY=O-E+1
gW:yr=int32(*_u16(a,uint32(hG)))
if yr!=0{goto gX
}
pZ=pY-1
if pZ!=0{hG=hG+2
pY=pZ
goto gW
}
goto gV
gX: *_i32(a,uint32(t))=bv
I=bv
goto bk
bl:bw=cy
gY:if aL<=am{goto gZ
}
g0:if I<bw{bw=bw-1
goto gY
}
goto bm
gZ:ys= *_i32(a,uint32(aM+bw<<2))
eG=aL
g1:if E<=O{goto g2
}
g3:if eG!=am{eG=eG+1
goto g1
}
goto g0
g2:hH=ys+E<<1+eG<<6
p0=O-E+1
g4:yt=int32(*_u16(a,uint32(hH)))
if yt!=0{goto g5
}
p1=p0-1
if p1!=0{hH=hH+2
p0=p1
goto g4
}
goto g3
g5: *_i32(a,uint32(t)+4)=bw
U=bw
goto bn
bo:bx=aL
g6:if I<=U{goto g7
}
g8:if am!=bx{bx=bx+1
goto g6
}
goto bp
g7:eH=I
g9:if E<=O{goto ha
}
hb:if eH!=U{eH=eH+1
goto g9
}
goto g8
ha:yu= *_i32(a,uint32(aM+eH<<2))
hI=yu+bx<<6+E<<1
p2=O-E+1
hc:yv=int32(*_u16(a,uint32(hI)))
if yv!=0{goto hd
}
p3=p2-1
if p3!=0{hI=hI+2
p2=p3
goto hc
}
goto hb
hd: *_i32(a,uint32(t)+8)=bx
V=bx
goto bq
br:by=am
he:if I<=U{goto hf
}
hg:if V<by{by=by-1
goto he
}
goto bs
hf:eI=I
hh:if E<=O{goto hi
}
hj:if eI!=U{eI=eI+1
goto hh
}
goto hg
hi:yw= *_i32(a,uint32(aM+eI<<2))
hJ=yw+by<<6+E<<1
p4=O-E+1
hk:yx=int32(*_u16(a,uint32(hJ)))
if yx!=0{goto hl
}
p5=p4-1
if p5!=0{hJ=hJ+2
p4=p5
goto hk
}
goto hj
hl: *_i32(a,uint32(t)+12)=by
aB=by
goto bt
bu:bz=E
hm:if I<=U{goto hn
}
ho:if bz!=O{bz=bz+1
goto hm
}
goto bv
hn:eJ=I
hp:if V<=aB{goto hq
}
hr:if eJ!=U{eJ=eJ+1
goto hp
}
goto ho
hq:yy= *_i32(a,uint32(aM+eJ<<2))
hK=yy+V<<6+bz<<1
p6=aB-V+1
hs:yz=int32(*_u16(a,uint32(hK)))
if yz!=0{goto ht
}
p7=p6-1
if p7!=0{hK=hK- -64
p6=p7
goto hs
}
goto hr
ht: *_i32(a,uint32(t)+16)=bz
an=bz
goto bw
bx:bA=O
hu:if I<=U{goto hv
}
hw:if an<bA{bA=bA-1
goto hu
}
goto by
hv:eK=I
hx:if V<=aB{goto hy
}
hz:if eK!=U{eK=eK+1
goto hx
}
goto hw
hy:yA= *_i32(a,uint32(aM+eK<<2))
hL=yA+V<<6+bA<<1
p8=aB-V+1
hA:yB=int32(*_u16(a,uint32(hL)))
if yB!=0{goto hB
}
p9=p8-1
if p9!=0{hL=hL- -64
p8=p9
goto hA
}
goto hz
hB: *_i32(a,uint32(t)+20)=bA
eL=bA
goto bz
bA:qf=eL+1
qg=3
qh=(qf-an)&qg
hM=qe
eM=I
hC:if V<=aB{goto hD
}
hP=hM
hE:if eM!=U{hM=hP
eM=eM+1
goto hC
}
qy=hP
goto bB
hD:yC= *_i32(a,uint32(aM+eM<<2))
eN=V
eO=hM
hF:if eL<an{eQ=eO
goto M
}
qi=yC+an<<1+eN<<6
if qh==0{goto hG
}
hN=qi
qj=an
qk=eO
ql=qh
hH:qm=hN+2
qn=1
qo=qj+qn
yD=int32(*_u16(a,uint32(hN)))
qp=qk+base.B2i32(yD!=0)
qq=ql-qn
if qq!=0{hN=qm
qj=qo
qk=qp
ql=qq
goto hH
}
qr=qm
qs=qo
hO=qp
hI:if uint32(qc)<uint32(qg){eQ=hO
goto M
}
bB=qr
qt=qf-qs
qu=hO
hJ:yE=int32(*_u16(a,uint32(bB)))
eP=0
yF=int32(*_u16(a,uint32(bB+2)))
qv=4
yG=int32(*_u16(a,uint32(bB+qv)))
yH=int32(*_u16(a,uint32(bB+6)))
qw=qu+base.B2i32(yE!=eP)+base.B2i32(yF!=eP)+base.B2i32(yG!=eP)+base.B2i32(yH!=eP)
qx=qt-qv
if qx!=0{bB=bB+8
qt=qx
qu=qw
goto hJ
}
eQ=qw
M:if aB!=eN{eN=eN+1
eO=eQ
goto hF
}
hP=eQ
goto hE
hG:qr=qi
qs=an
hO=eO
goto hI
w:qP=bC<<2
in=255
*_i32(a,uint32(hR+qP))=in
*_i32(a,uint32(qP+hS))=in
qQ=in
goto bG
bE:yJ= *_i32(a,uint32(yI+cA<<2))
hY=cA<<3|4
cB=hU
cC=qE
cD=hV
cE=hW
cF=hX
hK:if eR<aN{eV=cB
eW=cD
eX=cE
eY=cF
goto N
}
qG=2
hZ=cC<<(uint(qG)%32)|qG
h0=yJ+aN<<1+cC<<6
if(aN+eR)&hT!=0{goto hL
}
cG=int32(*_u16(a,uint32(h0)))
if cG!=0{goto hM
}
qH=cB
qI=cD
qJ=cE
qK=cF
hN:h1=qH
qL=h0+2
h2=qI
h3=qJ
h4=qK
h5=aN+hT
hO:if aN==eR{eV=h1
eW=h2
eX=h3
eY=h4
goto N
}
h6=h1
eT=qL
eU=h5<<3+12
h7=h2
h8=h3
h9=h4
qM=eR+hT-h5
hP:cH=int32(*_u16(a,uint32(eT)))
if cH!=0{goto hQ
}
ia=h6
ib=h7
ic=h8
id=h9
hR:cI=int32(*_u16(a,uint32(eT+2)))
if cI!=0{goto hS
}
ie=ia
ig=ib
ih=ic
ii=id
hT:qN=qM-2
if qN!=0{h6=ie
eT=eT+4
eU=eU+16
h7=ig
h8=ih
h9=ii
qM=qN
goto hP
}
eV=ie
eW=ig
eX=ih
eY=ii
N:if cC!=qF{cB=eV
cC=cC+1
cD=eW
cE=eX
cF=eY
goto hK
}
aO=eV
ij=eW
ik=eX
il=eY
goto bF
hL:h1=cB
qL=h0
h2=cD
h3=cE
h4=cF
h5=aN
goto hO
hM:qH=cB+cG
qI=cG*(aN<<3|4)+cD
qJ=cG*hZ+cE
qK=cG*hY+cF
goto hN
hQ:ia=h6+cH
ib=(eU-8)*cH+h7
ic=cH*hZ+h8
id=cH*hY+h9
goto hR
hS:ie=ia+cI
ig=cI*eU+ib
ih=cI*hZ+ic
ii=cI*hY+id
goto hT
bH:qU=2
eZ=cz<<(uint(qU)%32)
*_i32(a,uint32(hS+eZ))=int32(uint32(qT)>>16)&255
yN=int32(*_u8(a,uint32(cq)+1))
*_i32(a,uint32(eZ+hR))=yN
yO=int32(*_u8(a,uint32(cq)))
*_i32(a,uint32(eZ+B)+uint32(_consts[3]))=127
*_i32(a,uint32(eZ+qB))=yO
yP= *_i32(a,uint32(B)+12)
*_i32(a,uint32(qA+yP<<(uint(qU)%32)))=0
goto bI
bJ:zn= *_i32(a,uint32(F)+12)
if zn==0{c9=x
bU=e0
W=u
aC=F
goto b
}
qV=0
qW= *_i32(a,uint32(x)+8)
if qV<qW{goto hU
}
hV:goto h
hU:io= *_i32(a,uint32(F)+12)
zo= *_i32(a,uint32(F))
e1= *_i32(a,uint32(x)+4)
qX=1
qY=e1-qX
ip=qV
hW:qZ=ip<<2
zp= *_i32(a,uint32(u))
q0= *_i32(a,uint32(qZ+zp))
zq= *_i32(a,uint32(x)+uint32(_consts[1]))
q1= *_i32(a,uint32(zq+qZ))
zr= *_i32(a,uint32(F)+8)
if zr!=0{goto hX
}
zt= *_i32(a,uint32(F)+4)
q2=q0
q3=q1
iq=3
ir=1
is=zt
hY:if e1<=0{goto hZ
}
ao=0
iu=ao
iv=ao
iw=ao
ix=ao
iy=ao
aP=is
iz=ao
iA=ao
iB=ao
iC=ao
e2=q2
q4=e1+qX
iD=q3
h0:e3= *_i32(a,uint32(iD))
q5= *_i32(a,uint32(x)+uint32(_consts[2]))
if q5<0{goto O
}
if e3!=q5{goto O
}
zu= *_i32(a,uint32(u)+12)
*_u8(a,uint32(e2))=uint8(zu)
*_i64(a,uint32(aP))=0
sm=iu
sn=iv
jF=iw
jG=ix
so=iy
jH=iz
sp=iA
sq=iB
sr=iC
jI=aP+iq<<1
h1:ss=1
st=q4-ss
if ss<st{iu=sm
iv=sn
iw=jF
ix=jG
iy=so
aP=jI
iz=jH
iA=sp
iB=sq
iC=sr
e2=e2+ir
q4=st
iD=iD+ir<<2
goto h0
}
su=jF
sv=jG
fm=jI
sw=jH
h2: *_u16(a,uint32(fm)+4)=uint16(sw)
*_u16(a,uint32(fm)+2)=uint16(sv)
*_u16(a,uint32(fm))=uint16(su)
sx=ip+1
if sx!=qW{ip=sx
goto hW
}
goto hV
hX:zs= *_i32(a,uint32(F)+4)
q2=q0+qY
q3=q1+qY*12
iq= -3
ir= -1
is=zs+e1*6+6
goto hY
hZ:it=0
su=it
sv=it
fm=is
sw=it
goto h2
O:q6=255
e4=aP+iq<<1
zv=int32(*_i16(a,uint32(e4)))
zw= *_i32(a,uint32(io+(iy+zv+8)>>4<<2))
q7=zw+int32(uint32(e3)>>16)&q6
q8=0
if q8<q7{goto h3
}
iE=q8
h4:if 255<=iE{goto h5
}
iF=iE
h6:iG=int32(uint32(iF)>>3)
iH=2
zx= *_i32(a,uint32(zo+iG<<(uint(iH)%32)))
q9=255
zy=int32(*_i16(a,uint32(e4+iH)))
ra=8
zz= *_i32(a,uint32(io+(iB+zy+ra)>>4<<(uint(iH)%32)))
rb=zz+int32(uint32(e3)>>(uint(ra)%32))&q9
rc=0
if rc<rb{goto h7
}
iI=rc
h8:if 255<=iI{goto h9
}
iJ=iI
ia:rd=2
e5=int32(uint32(iJ)>>(uint(rd)%32))
re=255
rf=4
zA=int32(*_i16(a,uint32(e4+rf)))
zB= *_i32(a,uint32(io+(iC+zA+8)>>(uint(rf)%32)<<(uint(rd)%32)))
rg=zB+e3&re
rh=0
if rh<rg{goto ib
}
iK=rh
ic:if 255<=iK{goto id
}
iL=iK
ie:iM=int32(uint32(iL)>>3)
ri=zx+e5<<6+iM<<1
rj=int32(*_u16(a,uint32(ri)))
if rj!=0{goto ig
}
iN=0
zC=m.G0
J=zC-1408
m.G0=J
rk=3
rl=iM<<(uint(rk)%32)
iO= -32
rm=4
bE=rl&iO|rm
rn=2
ro=e5<<(uint(rn)%32)
bF=ro&iO|rn
rp=iG<<(uint(rk)%32)
bG=rp&iO|rm
zD= *_i32(a,uint32(F))
cJ= *_i32(a,uint32(u)+12)
if cJ<=iN{cR=iN
goto m
}
rq=28
cK=rl|rq
iP=1
cL=ro|30
cM=rp|rq
cN=u+2064
iQ=2147483647
iR=J+384
rr=cJ
ih:bH= *_i32(a,uint32(cN-2048))
if bH<bG{goto ii
}
if cM<bH{goto ij
}
if(bG+cM)>>(uint(iP)%32)<bH{goto ik
}
ru=cM
il:cO=0
iS=ru
P:rv=(bH-iS)<<1
bI= *_i32(a,uint32(cN-1024))
if bI<bF{goto im
}
if cL<bI{goto in
}
if(bF+cL)>>(uint(iP)%32)<bI{goto io
}
ry=cL
ip:cP=cO
iT=ry
Q:rz=(bI-iT)*3
bJ= *_i32(a,uint32(cN))
if bJ<bE{goto iq
}
if cK<bJ{goto ir
}
if(bE+cK)>>(uint(iP)%32)<bJ{goto is
}
rC=cK
it:iU=cP
iV=rC
R: *_i32(a,uint32(iR))=iU
rD=bJ-iV
rE=rz*rz+rv*rv+rD*rD
if rE<iQ{goto iu
}
cQ=iQ
iv:rF=4
rG=rr-1
if rG!=0{cN=cN+rF
iQ=cQ
iR=iR+rF
rr=rG
goto ih
}
e6=0
if cJ!=1{goto iw
}
iX=e6
fc=e6
ix:zH= *_i32(a,uint32(J+384+iX<<2))
if cQ<zH{cR=fc
goto m
}
*_u8(a,uint32(J+128+fc))=uint8(iX)
cR=fc+1
m:iY=iN
iy:fd=J+384+iY
fH=9223372034707292159
*_i64(a,uint32(fd))=fH
*_i64(a,uint32(fd+24))=fH
*_i64(a,uint32(fd+16))=fH
*_i64(a,uint32(fd+8))=fH
rI=iY+32
if rI!=512{iY=rI
goto iy
}
if 0<cR{goto iz
}
iA:e=J
jA=0
iB:z0= *_i32(a,uint32(jA+(zD+iG&1073741820<<2)))
n=z0+e5&-8<<6+iM&-4<<1
z1=int32(*_u8(a,uint32(e)))
g=1
z2=z1+g
*_u16(a,uint32(n))=uint16(z2)
z3=int32(*_u8(a,uint32(e+g)))
z4=z3+g
*_u16(a,uint32(n)+2)=uint16(z4)
z5=int32(*_u8(a,uint32(e+2)))
z6=z5+g
*_u16(a,uint32(n)+4)=uint16(z6)
z7=int32(*_u8(a,uint32(e+3)))
z8=z7+g
*_u16(a,uint32(n)+6)=uint16(z8)
sh=4
z9=int32(*_u8(a,uint32(e+sh)))
Aa=z9+g
*_u16(a,uint32(n- -64))=uint16(Aa)
Ab=int32(*_u8(a,uint32(e+5)))
Ac=Ab+g
*_u16(a,uint32(n+66))=uint16(Ac)
Ad=int32(*_u8(a,uint32(e+6)))
Ae=Ad+g
*_u16(a,uint32(n+68))=uint16(Ae)
Af=int32(*_u8(a,uint32(e+7)))
Ag=Af+g
*_u16(a,uint32(n+70))=uint16(Ag)
Ah=int32(*_u8(a,uint32(e+8)))
Ai=Ah+g
*_u16(a,uint32(n+128))=uint16(Ai)
Aj=int32(*_u8(a,uint32(e+9)))
Ak=Aj+g
*_u16(a,uint32(n+130))=uint16(Ak)
Al=int32(*_u8(a,uint32(e+10)))
Am=Al+g
*_u16(a,uint32(n+132))=uint16(Am)
An=int32(*_u8(a,uint32(e+11)))
Ao=An+g
*_u16(a,uint32(n+134))=uint16(Ao)
Ap=int32(*_u8(a,uint32(e+12)))
Aq=Ap+g
*_u16(a,uint32(n+192))=uint16(Aq)
Ar=int32(*_u8(a,uint32(e+13)))
As=Ar+g
*_u16(a,uint32(n+194))=uint16(As)
At=int32(*_u8(a,uint32(e+14)))
Au=At+g
*_u16(a,uint32(n+196))=uint16(Au)
Av=int32(*_u8(a,uint32(e+15)))
Aw=Av+g
*_u16(a,uint32(n+198))=uint16(Aw)
si=16
Ax=int32(*_u8(a,uint32(e+si)))
Ay=Ax+g
*_u16(a,uint32(n+256))=uint16(Ay)
Az=int32(*_u8(a,uint32(e+17)))
AA=Az+g
*_u16(a,uint32(n+258))=uint16(AA)
AB=int32(*_u8(a,uint32(e+18)))
AC=AB+g
*_u16(a,uint32(n+260))=uint16(AC)
AD=int32(*_u8(a,uint32(e+19)))
AE=AD+g
*_u16(a,uint32(n+262))=uint16(AE)
AF=int32(*_u8(a,uint32(e+20)))
AG=AF+g
*_u16(a,uint32(n+320))=uint16(AG)
AH=int32(*_u8(a,uint32(e+21)))
AI=AH+g
*_u16(a,uint32(n+322))=uint16(AI)
AJ=int32(*_u8(a,uint32(e+22)))
AK=AJ+g
*_u16(a,uint32(n+324))=uint16(AK)
AL=int32(*_u8(a,uint32(e+23)))
AM=AL+g
*_u16(a,uint32(n+326))=uint16(AM)
AN=int32(*_u8(a,uint32(e+24)))
AO=AN+g
*_u16(a,uint32(n+384))=uint16(AO)
AP=int32(*_u8(a,uint32(e+25)))
AQ=AP+g
*_u16(a,uint32(n+386))=uint16(AQ)
AR=int32(*_u8(a,uint32(e+26)))
AS=AR+g
*_u16(a,uint32(n+388))=uint16(AS)
AT=int32(*_u8(a,uint32(e+27)))
AU=AT+g
*_u16(a,uint32(n+390))=uint16(AU)
AV=int32(*_u8(a,uint32(e+28)))
AW=AV+g
*_u16(a,uint32(n+448))=uint16(AW)
AX=int32(*_u8(a,uint32(e+29)))
AY=AX+g
*_u16(a,uint32(n+450))=uint16(AY)
AZ=int32(*_u8(a,uint32(e+30)))
A0=AZ+g
*_u16(a,uint32(n+452))=uint16(A0)
A1=int32(*_u8(a,uint32(e+31)))
A2=A1+g
*_u16(a,uint32(n+454))=uint16(A2)
sj=jA+sh
if sj!=si{e=e+32
jA=sj
goto iB
}
m.G0=J+1408
A3=int32(*_u16(a,uint32(ri)))
sk=A3
iC:sl=sk&65535-1
*_u8(a,uint32(e2))=uint8(sl)
jB=sl<<2
A4= *_i32(a,uint32(u+2064+jB))
fj=iL-A4
jC=3
A5=fj*jC+iz
*_u16(a,uint32(aP)+4)=uint16(A5)
A6= *_i32(a,uint32(jB+(u+1040)))
fk=iJ-A6
A7=fk*jC+ix
*_u16(a,uint32(aP)+2)=uint16(A7)
A8= *_i32(a,uint32(jB+(u+16)))
fl=iF-A8
A9=fl*jC+iw
*_u16(a,uint32(aP))=uint16(A9)
jD=7
jE=5
sm=fk
sn=fj
jF=fl*jE+iA
jG=fk*jE+iu
so=fl*jD
jH=fj*jE+iv
sp=fl
sq=fk*jD
sr=fj*jD
jI=e4
goto h1
h3:iE=q7
goto h4
h5:iF=q6
goto h6
h7:iI=rb
goto h8
h9:iJ=q9
goto ia
ib:iK=rg
goto ic
id:iL=re
goto ie
ig:sk=rj
goto iC
ii:rs=(bH-bG)<<1
cO=rs*rs
iS=cM
goto P
ij:rt=(bH-cM)<<1
cO=rt*rt
iS=bG
goto P
ik:ru=bG
goto il
im:rw=(bI-bF)*3
cP=rw*rw+cO
iT=cL
goto Q
in:rx=(bI-cL)*3
cP=rx*rx+cO
iT=bF
goto Q
io:ry=bF
goto ip
iq:rA=bJ-bE
iU=rA*rA+cP
iV=cK
goto R
ir:rB=bJ-cK
iU=rB*rB+cP
iV=bE
goto R
is:rC=bE
goto it
iu:cQ=rE
goto iv
iw:e7=J+384
e8=e6
e9=e6
iD:zE= *_i32(a,uint32(e7))
if zE<=cQ{goto iE
}
fa=e9
iF:zF= *_i32(a,uint32(e7+4))
if zF<=cQ{goto iG
}
fb=fa
iH:iW=e8+2
if cJ&2147483646!=iW{e7=e7+8
e8=iW
e9=fb
goto iD
}
if cJ&1==0{cR=fb
goto m
}
iX=iW
fc=fb
goto ix
iE: *_u8(a,uint32(J+128+e9))=uint8(e8)
fa=e9+1
goto iF
iG:rH=1
zG=e8+rH
*_u8(a,uint32(J+128+fa))=uint8(zG)
fb=fa+rH
goto iH
iz:iZ=0
iI:y=int32(*_u8(a,uint32(J+128+iZ)))
i0=y<<2
zI= *_i32(a,uint32(u+2064+i0))
i1=bE-zI
i2=i1<<4
fe=i2+320
ff=i2+192
fg=i2- -64
zJ= *_i32(a,uint32(i0+(u+16)))
rJ=bG-zJ
i3=rJ<<6
rK= *_i32(a,uint32(i0+(u+1040)))
rL=bF-rK
rM=rL*72+144
rN=rL*3
rO=rJ<<1
rP=rN*rN+rO*rO+i1*i1
i4=J+384
i5=rP
i7=rM
i9=0
aQ=i4
cS=i5
i6=i7
i8=i9
iJ:fh=i8+J
zK= *_i32(a,uint32(aQ))
if cS<zK{goto iK
}
iL:ja=cS+fg
rQ=aQ+4
zL= *_i32(a,uint32(rQ))
if ja<zL{goto iM
}
iN:jb=ja+ff
rR=aQ+8
zM= *_i32(a,uint32(rR))
if jb<zM{goto iO
}
iP:rS=fe+jb
rT=aQ+12
zN= *_i32(a,uint32(rT))
if rS<zN{goto iQ
}
iR:rU=aQ+16
jc=i8+4
if jc!=32{i4=rU
i5=cS+i6
i7=i6+288
i9=jc
aQ=i4
cS=i5
i6=i7
i8=i9
goto iJ
}
rV=jc+J
rW=i3+256+rP
jd=rU
je=rW
jg=0
ji=rM
aR=jd
cT=je
jf=jg
jh=ji
iS:fi=jf+rV
zO= *_i32(a,uint32(aR))
if cT<zO{goto iT
}
iU:jj=cT+fg
rX=aR+4
zP= *_i32(a,uint32(rX))
if jj<zP{goto iV
}
iW:jk=jj+ff
rY=aR+8
zQ= *_i32(a,uint32(rY))
if jk<zQ{goto iX
}
iY:rZ=fe+jk
r0=aR+12
zR= *_i32(a,uint32(r0))
if rZ<zR{goto iZ
}
i0:r1=aR+16
jl=jf+4
if jl!=32{jd=r1
je=cT+jh
jg=jl
ji=jh+288
aR=jd
cT=je
jf=jg
jh=ji
goto iS
}
r2=int32(uint32(e5)>>3)*2304-rK*72
r3=rW+i3+768
jm=r1
jn=jl+rV
jo=r3
jq=288
aS=jm
bK=jn
cU=jo
jp=jq
i1:zS= *_i32(a,uint32(aS))
if cU<zS{goto i2
}
i3:jr=cU+fg
r4=aS+4
zT= *_i32(a,uint32(r4))
if jr<zT{goto i4
}
i5:js=jr+ff
r5=aS+8
zU= *_i32(a,uint32(r5))
if js<zU{goto i6
}
i7:r6=js+fe
r7=aS+12
zV= *_i32(a,uint32(r7))
if r6<zV{goto i8
}
i9:r8=bK+4
r9=aS+16
sa=jp+288
if sa!=2592{jm=r9
jn=r8
jo=cU+(r2+jp)
jq=sa
aS=jm
bK=jn
cU=jo
jp=jq
goto i1
}
jt=r9
ju=r8
jv=r3+i3+1280
jx=288
aT=jt
bL=ju
cV=jv
jw=jx
ja:zW= *_i32(a,uint32(aT))
if cV<zW{goto jb
}
jc:jy=cV+fg
sb=aT+4
zX= *_i32(a,uint32(sb))
if jy<zX{goto jd
}
je:jz=jy+ff
sc=aT+8
zY= *_i32(a,uint32(sc))
if jz<zY{goto jf
}
jg:sd=jz+fe
se=aT+12
zZ= *_i32(a,uint32(se))
if sd<zZ{goto jh
}
ji:sf=jw+288
if sf!=2592{jt=aT+16
ju=bL+4
jv=cV+(r2+jw)
jx=sf
aT=jt
bL=ju
cV=jv
jw=jx
goto ja
}
sg=iZ+1
if sg!=cR{iZ=sg
goto iI
}
goto iA
iK: *_u8(a,uint32(fh))=uint8(y)
*_i32(a,uint32(aQ))=cS
goto iL
iM: *_i32(a,uint32(rQ))=ja
*_u8(a,uint32(fh+1))=uint8(y)
goto iN
iO: *_i32(a,uint32(rR))=jb
*_u8(a,uint32(fh+2))=uint8(y)
goto iP
iQ: *_i32(a,uint32(rT))=rS
*_u8(a,uint32(fh+3))=uint8(y)
goto iR
iT: *_u8(a,uint32(fi))=uint8(y)
*_i32(a,uint32(aR))=cT
goto iU
iV: *_i32(a,uint32(rX))=jj
*_u8(a,uint32(fi+1))=uint8(y)
goto iW
iX: *_i32(a,uint32(rY))=jk
*_u8(a,uint32(fi+2))=uint8(y)
goto iY
iZ: *_i32(a,uint32(r0))=rZ
*_u8(a,uint32(fi+3))=uint8(y)
goto i0
i2: *_u8(a,uint32(bK))=uint8(y)
*_i32(a,uint32(aS))=cU
goto i3
i4: *_u8(a,uint32(bK+1))=uint8(y)
*_i32(a,uint32(r4))=jr
goto i5
i6: *_u8(a,uint32(bK+2))=uint8(y)
*_i32(a,uint32(r5))=js
goto i7
i8: *_u8(a,uint32(bK+3))=uint8(y)
*_i32(a,uint32(r7))=r6
goto i9
jb: *_u8(a,uint32(bL))=uint8(y)
*_i32(a,uint32(aT))=cV
goto jc
jd: *_u8(a,uint32(bL+1))=uint8(y)
*_i32(a,uint32(sb))=jy
goto je
jf: *_u8(a,uint32(bL+2))=uint8(y)
*_i32(a,uint32(sc))=jz
goto jg
jh: *_u8(a,uint32(bL+3))=uint8(y)
*_i32(a,uint32(se))=sd
goto ji
x:sE=31
jM=int32(uint32(fn)>>19)&sE
Bg= *_i32(a,uint32(Ba+jM<<2))
fo=int32(uint32(fn)>>10)&63
jN=int32(uint32(fn)>>3)&sE
sF=Bg+fo<<6+jN<<1
sG=int32(*_u16(a,uint32(sF)))
if sG!=0{goto jj
}
jO=0
Bh=m.G0
K=Bh-1408
m.G0=K
sH=3
sI=jN<<(uint(sH)%32)
jP= -32
sJ=4
bM=sI&jP|sJ
sK=2
sL=fo<<(uint(sK)%32)
bN=sL&jP|sK
sM=jM<<(uint(sH)%32)
bO=sM&jP|sJ
Bi= *_i32(a,uint32(F))
cW= *_i32(a,uint32(u)+12)
if cW<=jO{c4=jO
goto n
}
sN=28
cX=sI|sN
jQ=1
cY=sL|30
cZ=sM|sN
c0=u+2064
jR=2147483647
jS=K+384
sO=cW
jk:bP= *_i32(a,uint32(c0-2048))
if bP<bO{goto jl
}
if cZ<bP{goto jm
}
if(bO+cZ)>>(uint(jQ)%32)<bP{goto jn
}
sR=cZ
jo:c1=0
jT=sR
S:sS=(bP-jT)<<1
bQ= *_i32(a,uint32(c0-1024))
if bQ<bN{goto jp
}
if cY<bQ{goto jq
}
if(bN+cY)>>(uint(jQ)%32)<bQ{goto jr
}
sV=cY
js:c2=c1
jU=sV
T:sW=(bQ-jU)*3
bR= *_i32(a,uint32(c0))
if bR<bM{goto jt
}
if cX<bR{goto ju
}
if(bM+cX)>>(uint(jQ)%32)<bR{goto jv
}
sZ=cX
jw:jV=c2
jW=sZ
U: *_i32(a,uint32(jS))=jV
s0=bR-jW
s1=sW*sW+sS*sS+s0*s0
if s1<jR{goto jx
}
c3=jR
jy:s2=4
s3=sO-1
if s3!=0{c0=c0+s2
jR=c3
jS=jS+s2
sO=s3
goto jk
}
fp=0
if cW!=1{goto jz
}
jY=fp
fv=fp
jA:Bm= *_i32(a,uint32(K+384+jY<<2))
if c3<Bm{c4=fv
goto n
}
*_u8(a,uint32(K+128+fv))=uint8(jY)
c4=fv+1
n:jZ=jO
jB:fw=K+384+jZ
fI=9223372034707292159
*_i64(a,uint32(fw))=fI
*_i64(a,uint32(fw+24))=fI
*_i64(a,uint32(fw+16))=fI
*_i64(a,uint32(fw+8))=fI
s5=jZ+32
if s5!=512{jZ=s5
goto jB
}
if 0<c4{goto jC
}
jD:f=K
kB=0
jE:BF= *_i32(a,uint32(kB+(Bi+jM&1073741820<<2)))
o=BF+fo&-8<<6+jN&-4<<1
BG=int32(*_u8(a,uint32(f)))
h=1
BH=BG+h
*_u16(a,uint32(o))=uint16(BH)
BI=int32(*_u8(a,uint32(f+h)))
BJ=BI+h
*_u16(a,uint32(o)+2)=uint16(BJ)
BK=int32(*_u8(a,uint32(f+2)))
BL=BK+h
*_u16(a,uint32(o)+4)=uint16(BL)
BM=int32(*_u8(a,uint32(f+3)))
BN=BM+h
*_u16(a,uint32(o)+6)=uint16(BN)
tE=4
BO=int32(*_u8(a,uint32(f+tE)))
BP=BO+h
*_u16(a,uint32(o- -64))=uint16(BP)
BQ=int32(*_u8(a,uint32(f+5)))
BR=BQ+h
*_u16(a,uint32(o+66))=uint16(BR)
BS=int32(*_u8(a,uint32(f+6)))
BT=BS+h
*_u16(a,uint32(o+68))=uint16(BT)
BU=int32(*_u8(a,uint32(f+7)))
BV=BU+h
*_u16(a,uint32(o+70))=uint16(BV)
BW=int32(*_u8(a,uint32(f+8)))
BX=BW+h
*_u16(a,uint32(o+128))=uint16(BX)
BY=int32(*_u8(a,uint32(f+9)))
BZ=BY+h
*_u16(a,uint32(o+130))=uint16(BZ)
B0=int32(*_u8(a,uint32(f+10)))
B1=B0+h
*_u16(a,uint32(o+132))=uint16(B1)
B2=int32(*_u8(a,uint32(f+11)))
B3=B2+h
*_u16(a,uint32(o+134))=uint16(B3)
B4=int32(*_u8(a,uint32(f+12)))
B5=B4+h
*_u16(a,uint32(o+192))=uint16(B5)
B6=int32(*_u8(a,uint32(f+13)))
B7=B6+h
*_u16(a,uint32(o+194))=uint16(B7)
B8=int32(*_u8(a,uint32(f+14)))
B9=B8+h
*_u16(a,uint32(o+196))=uint16(B9)
Ca=int32(*_u8(a,uint32(f+15)))
Cb=Ca+h
*_u16(a,uint32(o+198))=uint16(Cb)
tF=16
Cc=int32(*_u8(a,uint32(f+tF)))
Cd=Cc+h
*_u16(a,uint32(o+256))=uint16(Cd)
Ce=int32(*_u8(a,uint32(f+17)))
Cf=Ce+h
*_u16(a,uint32(o+258))=uint16(Cf)
Cg=int32(*_u8(a,uint32(f+18)))
Ch=Cg+h
*_u16(a,uint32(o+260))=uint16(Ch)
Ci=int32(*_u8(a,uint32(f+19)))
Cj=Ci+h
*_u16(a,uint32(o+262))=uint16(Cj)
Ck=int32(*_u8(a,uint32(f+20)))
Cl=Ck+h
*_u16(a,uint32(o+320))=uint16(Cl)
Cm=int32(*_u8(a,uint32(f+21)))
Cn=Cm+h
*_u16(a,uint32(o+322))=uint16(Cn)
Co=int32(*_u8(a,uint32(f+22)))
Cp=Co+h
*_u16(a,uint32(o+324))=uint16(Cp)
Cq=int32(*_u8(a,uint32(f+23)))
Cr=Cq+h
*_u16(a,uint32(o+326))=uint16(Cr)
Cs=int32(*_u8(a,uint32(f+24)))
Ct=Cs+h
*_u16(a,uint32(o+384))=uint16(Ct)
Cu=int32(*_u8(a,uint32(f+25)))
Cv=Cu+h
*_u16(a,uint32(o+386))=uint16(Cv)
Cw=int32(*_u8(a,uint32(f+26)))
Cx=Cw+h
*_u16(a,uint32(o+388))=uint16(Cx)
Cy=int32(*_u8(a,uint32(f+27)))
Cz=Cy+h
*_u16(a,uint32(o+390))=uint16(Cz)
CA=int32(*_u8(a,uint32(f+28)))
CB=CA+h
*_u16(a,uint32(o+448))=uint16(CB)
CC=int32(*_u8(a,uint32(f+29)))
CD=CC+h
*_u16(a,uint32(o+450))=uint16(CD)
CE=int32(*_u8(a,uint32(f+30)))
CF=CE+h
*_u16(a,uint32(o+452))=uint16(CF)
CG=int32(*_u8(a,uint32(f+31)))
CH=CG+h
*_u16(a,uint32(o+454))=uint16(CH)
tG=kB+tE
if tG!=tF{f=f+32
kB=tG
goto jE
}
m.G0=K+1408
CI=int32(*_u8(a,uint32(sF)))
tH=CI
jF:tI=tH-1
goto bM
jj:tH=sG
goto jF
jl:sP=(bP-bO)<<1
c1=sP*sP
jT=cZ
goto S
jm:sQ=(bP-cZ)<<1
c1=sQ*sQ
jT=bO
goto S
jn:sR=bO
goto jo
jp:sT=(bQ-bN)*3
c2=sT*sT+c1
jU=cY
goto T
jq:sU=(bQ-cY)*3
c2=sU*sU+c1
jU=bN
goto T
jr:sV=bN
goto js
jt:sX=bR-bM
jV=sX*sX+c2
jW=cX
goto U
ju:sY=bR-cX
jV=sY*sY+c2
jW=bM
goto U
jv:sZ=bM
goto jw
jx:c3=s1
goto jy
jz:fq=K+384
fr=fp
fs=fp
jG:Bj= *_i32(a,uint32(fq))
if Bj<=c3{goto jH
}
ft=fs
jI:Bk= *_i32(a,uint32(fq+4))
if Bk<=c3{goto jJ
}
fu=ft
jK:jX=fr+2
if cW&2147483646!=jX{fq=fq+8
fr=jX
fs=fu
goto jG
}
if cW&1==0{c4=fu
goto n
}
jY=jX
fv=fu
goto jA
jH: *_u8(a,uint32(K+128+fs))=uint8(fr)
ft=fs+1
goto jI
jJ:s4=1
Bl=fr+s4
*_u8(a,uint32(K+128+ft))=uint8(Bl)
fu=ft+s4
goto jK
jC:j0=0
jL:z=int32(*_u8(a,uint32(K+128+j0)))
j1=z<<2
Bn= *_i32(a,uint32(u+2064+j1))
j2=bM-Bn
j3=j2<<4
fx=j3+320
fy=j3+192
fz=j3- -64
Bo= *_i32(a,uint32(j1+(u+16)))
s6=bO-Bo
j4=s6<<6
s7= *_i32(a,uint32(j1+(u+1040)))
s8=bN-s7
s9=s8*72+144
ta=s8*3
tb=s6<<1
tc=ta*ta+tb*tb+j2*j2
j5=K+384
j6=tc
j8=s9
ka=0
aU=j5
c5=j6
j7=j8
j9=ka
jM:fA=j9+K
Bp= *_i32(a,uint32(aU))
if c5<Bp{goto jN
}
jO:kb=c5+fz
td=aU+4
Bq= *_i32(a,uint32(td))
if kb<Bq{goto jP
}
jQ:kc=kb+fy
te=aU+8
Br= *_i32(a,uint32(te))
if kc<Br{goto jR
}
jS:tf=fx+kc
tg=aU+12
Bs= *_i32(a,uint32(tg))
if tf<Bs{goto jT
}
jU:th=aU+16
kd=j9+4
if kd!=32{j5=th
j6=c5+j7
j8=j7+288
ka=kd
aU=j5
c5=j6
j7=j8
j9=ka
goto jM
}
ti=kd+K
tj=j4+256+tc
ke=th
kf=tj
kh=0
kj=s9
aV=ke
c6=kf
kg=kh
ki=kj
jV:fB=kg+ti
Bt= *_i32(a,uint32(aV))
if c6<Bt{goto jW
}
jX:kk=c6+fz
tk=aV+4
Bu= *_i32(a,uint32(tk))
if kk<Bu{goto jY
}
jZ:kl=kk+fy
tl=aV+8
Bv= *_i32(a,uint32(tl))
if kl<Bv{goto j0
}
j1:tm=fx+kl
tn=aV+12
Bw= *_i32(a,uint32(tn))
if tm<Bw{goto j2
}
j3:to=aV+16
km=kg+4
if km!=32{ke=to
kf=c6+ki
kh=km
kj=ki+288
aV=ke
c6=kf
kg=kh
ki=kj
goto jV
}
tp=int32(uint32(fo)>>3)*2304-s7*72
tq=tj+j4+768
kn=to
ko=km+ti
kp=tq
kr=288
aW=kn
bS=ko
c7=kp
kq=kr
j4:Bx= *_i32(a,uint32(aW))
if c7<Bx{goto j5
}
j6:ks=c7+fz
tr=aW+4
By= *_i32(a,uint32(tr))
if ks<By{goto j7
}
j8:kt=ks+fy
ts=aW+8
Bz= *_i32(a,uint32(ts))
if kt<Bz{goto j9
}
ka:tt=kt+fx
tu=aW+12
BA= *_i32(a,uint32(tu))
if tt<BA{goto kb
}
kc:tv=bS+4
tw=aW+16
tx=kq+288
if tx!=2592{kn=tw
ko=tv
kp=c7+(tp+kq)
kr=tx
aW=kn
bS=ko
c7=kp
kq=kr
goto j4
}
ku=tw
kv=tv
kw=tq+j4+1280
ky=288
aX=ku
bT=kv
c8=kw
kx=ky
kd:BB= *_i32(a,uint32(aX))
if c8<BB{goto ke
}
kf:kz=c8+fz
ty=aX+4
BC= *_i32(a,uint32(ty))
if kz<BC{goto kg
}
kh:kA=kz+fy
tz=aX+8
BD= *_i32(a,uint32(tz))
if kA<BD{goto ki
}
kj:tA=kA+fx
tB=aX+12
BE= *_i32(a,uint32(tB))
if tA<BE{goto kk
}
kl:tC=kx+288
if tC!=2592{ku=aX+16
kv=bT+4
kw=c8+(tp+kx)
ky=tC
aX=ku
bT=kv
c8=kw
kx=ky
goto kd
}
tD=j0+1
if tD!=c4{j0=tD
goto jL
}
goto jD
jN: *_u8(a,uint32(fA))=uint8(z)
*_i32(a,uint32(aU))=c5
goto jO
jP: *_i32(a,uint32(td))=kb
*_u8(a,uint32(fA+1))=uint8(z)
goto jQ
jR: *_i32(a,uint32(te))=kc
*_u8(a,uint32(fA+2))=uint8(z)
goto jS
jT: *_i32(a,uint32(tg))=tf
*_u8(a,uint32(fA+3))=uint8(z)
goto jU
jW: *_u8(a,uint32(fB))=uint8(z)
*_i32(a,uint32(aV))=c6
goto jX
jY: *_i32(a,uint32(tk))=kk
*_u8(a,uint32(fB+1))=uint8(z)
goto jZ
j0: *_i32(a,uint32(tl))=kl
*_u8(a,uint32(fB+2))=uint8(z)
goto j1
j2: *_i32(a,uint32(tn))=tm
*_u8(a,uint32(fB+3))=uint8(z)
goto j3
j5: *_u8(a,uint32(bS))=uint8(z)
*_i32(a,uint32(aW))=c7
goto j6
j7: *_u8(a,uint32(bS+1))=uint8(z)
*_i32(a,uint32(tr))=ks
goto j8
j9: *_u8(a,uint32(bS+2))=uint8(z)
*_i32(a,uint32(ts))=kt
goto ka
kb: *_u8(a,uint32(bS+3))=uint8(z)
*_i32(a,uint32(tu))=tt
goto kc
ke: *_u8(a,uint32(bT))=uint8(z)
*_i32(a,uint32(aX))=c8
goto kf
kg: *_u8(a,uint32(bT+1))=uint8(z)
*_i32(a,uint32(ty))=kz
goto kh
ki: *_u8(a,uint32(bT+2))=uint8(z)
*_i32(a,uint32(tz))=kA
goto kj
kk: *_u8(a,uint32(bT+3))=uint8(z)
*_i32(a,uint32(tB))=tA
goto kl
bN:tL= *_i32(a,uint32(u)+12)
*_i32(a,uint32(u)+uint32(_consts[2]))=tL
*_i32(a,uint32(u)+12)=tL+1
goto bO
bP:kD=fC
tN=fC
km:CK= *_i32(a,uint32(x)+uint32(_consts[1]))
CL= *_i32(a,uint32(CK+kD))
Fn11415(m,CL)
a=m.M
CM=m.ExcPending
if CM!=0{goto a
}
tO=tN+1
CN= *_i32(a,uint32(x)+8)
if tO<CN{kD=kD+4
tN=tO
goto km
}
goto bQ
ae:tP= *_i32(a,uint32(W))
if tP==0{fD=W
fE=aC
goto d
}
tQ= *_i32(a,uint32(W)+8)
if 0<tQ{goto kn
}
tW=tP
ko:Fn11415(m,tW)
a=m.M
CV=m.ExcPending
if CV!=0{goto a
}
fD=W
fE=aC
goto d
kn:tR=0
kE=tR
tS=tR
tT=tQ
kp:CR= *_i32(a,uint32(W))
tU= *_i32(a,uint32(CR+kE))
if tU!=0{goto kq
}
kF=tT
kr:tV=tS+1
if tV<kF{kE=kE+4
tS=tV
tT=kF
goto kp
}
CU= *_i32(a,uint32(W))
tW=CU
goto ko
kq:Fn11415(m,tU)
a=m.M
CS=m.ExcPending
if CS!=0{goto a
}
CT= *_i32(a,uint32(W)+8)
kF=CT
goto kr
ad:return 0
ab:Fn11415(m,tX)
a=m.M
CZ=m.ExcPending
if CZ!=0{goto a
}
goto ac
X:Fn11415(m,t0)
a=m.M
C1=m.ExcPending
if C1!=0{goto a
}
goto Y
Z:Fn11415(m,t1)
a=m.M
C2=m.ExcPending
if C2!=0{goto a
}
goto p
goto p
}
func Fn2750(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 float64,l5 float64,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var l,kC,aY,kD,aZ,dd,kE,kF,a0,de,kG,fZ,kH,a1,f0,kI int32
var x,kJ,f1,y,kK,ap,kL,df,f2,dg,h,kM,kN,kO,kP,kQ int32
var kR,kS,kT,kU,kV,kW,kX,kY,kZ,k0,k1,k2,k3,k4,k5,dh int32
var k6,t,bG,bH,f3,di,k7,dj,f4,dk,dl,k8,f5,k9,f6,a2 int32
var dm,D,dn,do,E,f7,bI,a3,dp,dq,dr,f8,la,f9,ga,gb int32
var a4,N,lb,lc,a5,O,bJ,ds,bK,gc,dt,gd,du,ge,dv,gf int32
var dw,gg,gh,gi,gj,a6,ae,a7,ld,le,P,a8,bL,dx,bM,gk int32
var dy,gl,dz,gm,dA,gn,dB,gp,gq,gr,gs,a9,aq,ba,lf,gt int32
var gu,gv,dC,gw,gx,bN,lg,lh,li,lj,dD,bb,gy,lk,gz,gA int32
var ll,gB,lm,ln,lo,lp,dE,gC,dF,lq,lr,gD,b,ls,gE,bO int32
var lt,lu,lv,lw,d,Q,gF,gG,bP,lx,ly,dG,dH,lz,dI,lA int32
var bQ,bR,lB,lC,lD,lE,bc,aE,bd,gH,gI,gJ,F,G,gK,bS int32
var bT,gL,bU,gM,bV,gN,bW,gO,dJ,bX,bY,bZ,b0,b1,gP,gQ int32
var gR,gS,gT,lF,lG,dK,lH,lI,gU,lJ,lK,lL,dL,dM,lM,gV int32
var gW,lN,lO,lP,lQ,dN,dO,lR,lS,lT,gX,lU,af,gY,dP,n int32
var b2,gZ,g0,lV,lW,z,g1,b3,g2,g3,R,lX,b4,dQ,g4,b5 int32
var lY,g5,g6,lZ,g7,g8,ma,mb,mc,md,me,mf,g9,mg,be,mh int32
var mi,u,mj,mk,dR,ha,b6,dS,S,H,I,bf,T,ag,b7,hb int32
var hc,b8,b9,dT,hd,ar,dU,he,bg,as,hf,bh,ml,hg,hh,dV int32
var dW,dX,hi,hj,hk,hl,hm,hn,A,o,B,j,ca,dY,cb,cc int32
var cd,ho,dZ,mm,d0,hp,d1,d2,mn,hq,mo,hr,bi,d3,ce,cf int32
var hs,d4,mp,d5,ht,d6,d7,mq,hu,mr,hv,bj,d8,cg,ch,hw int32
var d9,ms,ea,hx,eb,ec,mt,hy,mu,hz,bk,ed,bl,hA,mv,mw int32
var mx,hB,i,hC,my,mz,mA,mB,mC,mD,mE,mF,mG,mH,ci,ee int32
var hD,hE,hF,ef,hG,hH,hI,eg,hJ,hK,hL,hM,eh,hN,ah,ai int32
var at,bm,mI,ei,cj,ck,ej,hO,ek,hP,hQ,el,cl,cm,em,hR int32
var hS,hT,en,cn,eo,hU,ep,hV,hW,eq,aj,au,mJ,er,hX,aF int32
var es,aG,hY,hZ,aH,h0,mK,h1,bn,h2,av,co,et,eu,h3,cp int32
var h4,h5,mL,aI,bo,aJ,ev,h6,mM,h7,mN,h8,mO,cq,bp,h9 int32
var mP,mQ,ia,mR,mS,mT,cr,ew,ib,ic,id,ex,ie,ig,ih,ey int32
var ii,ij,ik,il,ez,im,ak,al,aw,bq,mU,eA,cs,ct,eB,in int32
var eC,io,ip,eD,cu,cv,eE,iq,ir,is,eF,cw,eG,it,eH,iu int32
var iv,eI,am,ax,mV,mW,mX,mY,mZ,m0,br,p,m1,U,m2,iw int32
var eJ,eK,m3,ix,c,ay,eL,iy,iz,cx,eM,eN,iA,bs,eO,iB int32
var bt,eP,iC,iD,bu,eQ,iE,bv,eR,iF,eS,iG,iH,iI,iJ,iK int32
var iL,eT,iM,iN,eU,iO,iP,eV,iQ,iR,eW,iS,k,v,w,m4 int32
var iT,iU,V,W,eX,eY,eZ,e0,e1,e2,e3,m5,iV,e4,iW,iX int32
var iY,iZ,i0,m6,i1,i2,i3,e5,cy,i4,X,Y,m7,i5,m8,m9 int32
var e6,bw,an,i6,i7,na,i8,i9,f,g,nb,ja,aK,az,jb,e7 int32
var jc,e8,e9,nc,ao,nd,fa,fb,cz,fc,fd,ne,bx,nf,ng,jd int32
var Z,nh,ni,je,nj,nk,cA,by,bz,cB,nl,jf,jg,jh,cC,nm int32
var ji,jj,jk,jl,jm,nn,no,np,aL,jn,jo,nq,jp,nr,ns,nt int32
var jq,jr,js,nu,bA,jt,cD,aA,aM,aN,aa,J,aO,aP,aQ,aR int32
var fe,ff,nv,ju,aS,nw,nx,jv,ny,jw,fg,nz,jx,jy,fh,nA int32
var fi,cE,fj,nB,nC,cF,cG,nD,nE,jz,fk,nF,fl,nG,cH,nH int32
var fm,jA,jB,jC,jD,fn,fo,fp,fq,nI,fr,fs,nJ,nK,nL,ft int32
var nM,cI,bB,cJ,jE,fu,jF,nN,jG,fv,ab,nO,nP,C,nQ,nR int32
var nS,jH,jI,jJ,nT,nU,nV,nW,fw,nX,nY,jK,nZ,n0,jL,n1 int32
var n2,e,bC,fx,aB,bD,aT,n3,jM,n4,n5,q,n6,jN,n7,jO int32
var n8,n9,oa,ob,fy,oc,od,oe,of,og,oh,oi,jP,oj,ok,ac int32
var jQ,ol,om,on,oo,op,ad,cK,fz,cL,fA,cM,cN,oq,or,os int32
var ot,jR,cO,ou,fB,fC,cP,fD,ov,ow,aU,fE,ox,oy,jS,cQ int32
var oz,oA,cR,jT,oB,oC,oD,oE,jU,jV,oF,aC,aV,jW,bE,jX int32
var fF,cS,cT,fG,aW,cU,fH,fI,oG,oH,fJ,oI,oJ,fK,jY,cV int32
var jZ,j0,cW,cX,fL,oK,oL,fM,j1,j2,aD,oM,j3,oN,fN,j4 int32
var j5,oO,oP,oQ,oR,fO,oS,j6,oT,oU,j7,j8,oV,oW,cY,cZ int32
var fP,c0,fQ,c1,c2,c3,c4,oX,j9,ka,aX,kb,kc,oY,oZ,kd int32
var o0,o1,o2,o3,o4,o5,o6,o7,o8,o9,pa,pb,pc,pd,pe,pf int32
var pg,ph,pi,pj,K,L int32
var fR,pk,c5,c6,pl,pm,pn,po,r,pp,c7,c8,pq,pr,ps,pt float64
var s,ke,pu,fS,kf,kg,kh,ki,kj,fT,fU,fV,fW,c9,kk,da float64
var kl,km,db,kn,ko,dc,kp,kq,kr,ks float64
var pv,pw,px,py,kt,ku,kv,kw,fX,pz,pA,kx,fY,ky,kz,pB int64
var kA,kB,pC,bF,pD,pE,pF,pG,pH int64
_,_,_,_,_,_,_,_,_,_,_=ln,lK,lP,mQ,mW,mZ,m0,m4,nl,nm,o0
l=0
fR=float64(0)
kC=m.G0
aY=kC-96
m.G0=aY
kD=m.G0
aZ=kD-16
m.G0=aZ
dd=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l5))>>32))&2147483647
if uint32(dd)<=1072243195{goto a5
}
if 2146435072<=uint32(dd){r=base.F64_sub(l5,l5)
goto l
}
kE=Fn37864(m,l5,aZ)
a=m.M
c5= *_f64(a,uint32(aZ)+8)
c6= *_f64(a,uint32(aZ))
switch kE&3-1{case 0:goto a6
case 1:goto a7
case 2:goto a8
default:}
pl=Fn37863(m,c6,c5)
a=m.M
r=pl
l:m.G0=aZ+16
kF=m.G0
a0=kF-16
m.G0=a0
de=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l5))>>32))&2147483647
if uint32(de)<=1072243195{goto a9
}
if 2146435072<=uint32(de){goto ba
}
kG=Fn37864(m,l5,a0)
a=m.M
c7= *_f64(a,uint32(a0)+8)
c8= *_f64(a,uint32(a0))
switch kG&3-1{case 0:goto bb
case 1:goto bc
case 2:goto bd
default:}
pq=Fn37865(m,c8,c7,1)
a=m.M
s=pq
m:m.G0=a0+16
fZ=0
if l0==fZ{a1=fZ
goto ah
}
kH= *_i32(a,uint32(l0)+uint32(_consts[0]))
if kH!=0{a1=1
goto ah
}
a1=base.B2i32(uint32(l2+255)<511)
ah:f0=0
*_i32(a,uint32(aY)+40)=f0
ke=float64(1.05)
if l9==f0{fS=ke
goto ai
}
kI=int32(*_u8(a,uint32(l9)))
if kI&1==0{fS=ke
goto ai
}
pu= *_f64(a,uint32(l9)+8)
fS=pu
ai:x=Fn2747(m,32,1810,1811,1812)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
f1= *(*int32)(unsafe.Add(a,_consts[13]))
if f1!=0{gD=f1
b=aY
goto aj
}
y=Fn38022(m,16)
a=m.M
if y!=0{goto be
}
bf:if y!=0{goto bg
}
gC=7
bh:if gC==0{goto bi
}
bj:Fn2748(m,x)
a=m.M
lr=m.ExcPending
if lr!=0{goto a
}
K=aY
L=8404953
g:m.G0=K+96
return L
a5:if uint32(dd)<1044816030{r=float64(1)
goto l
}
pk=Fn37863(m,l5,float64(0))
a=m.M
r=pk
goto l
a8:po=Fn37865(m,c6,c5,1)
a=m.M
r=po
goto l
a7:pn=Fn37863(m,c6,c5)
a=m.M
r=base.F64_neg(pn)
goto l
a6:pm=Fn37865(m,c6,c5,1)
a=m.M
r=base.F64_neg(pm)
goto l
a9:if uint32(de)<1045430272{s=l5
goto m
}
pp=Fn37865(m,l5,float64(0),0)
a=m.M
s=pp
goto m
ba:s=base.F64_sub(l5,l5)
goto m
bd:pt=Fn37863(m,c8,c7)
a=m.M
s=base.F64_neg(pt)
goto m
bc:ps=Fn37865(m,c8,c7,1)
a=m.M
s=base.F64_neg(ps)
goto m
bb:pr=Fn37863(m,c8,c7)
a=m.M
s=pr
goto m
a:return 0
aj: *_i32(a,uint32(b)+44)=l3
if l9!=0{goto bk
}
gE=l
bl: *_i32(a,uint32(b)+52)=27976336
*_i32(a,uint32(b)+48)=gE
bO=Fn2749(m,gD,b+44)
a=m.M
lt=m.ExcPending
if lt!=0{goto a
}
if bO==0{goto bm
}
d= *_i32(a,uint32(bO)+16)
Q= *_i32(a,uint32(d)+84)
if l9==0{goto bn
}
gG=96
bP= *_i32(a,uint32(l9))
if bP&4!=0{goto bo
}
dG=gG
dH=gG
bp:if bP&16!=0{goto bq
}
br:if bP&2!=0{goto bs
}
dI=l
bt:if bP&128==0{bc=dI
aE=dG
bd=dH
goto ak
}
lA= *_i32(a,uint32(bO)+8)
bQ=Fn37997(m,lA)
a=m.M
bR=Fn11474(m,bQ+1)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
*_i32(a,uint32(l9)+32)=bR
if bR==0{goto bu
}
if bQ!=0{goto bv
}
bw:lE=0
*_u8(a,uint32(bQ+bR))=uint8(lE)
bc=dI
aE=dG
bd=dH
ak:kf=float64(65536)
gH=base.I32_trunc_sat_f64_s(base.F64_mul(r,kf))
*_i32(a,uint32(b)+56)=gH
*_i32(a,uint32(b)+68)=gH
gI=base.I32_trunc_sat_f64_s(base.F64_mul(s,kf))
*_i32(a,uint32(b)+64)=gI
gJ=0
*_i32(a,uint32(b)+60)=gJ-gI
F=b+56
if d==gJ{goto al
}
G= *_i32(a,uint32(d)+128)
gK=0
*_i32(a,uint32(G)+24)=gK
if F==gK{goto am
}
bS= *_i32(a,uint32(F)+4)
bT=31
gL=bS>>(uint(bT)%32)
bU= *_i32(a,uint32(F))
gM=bU>>(uint(bT)%32)
bV= *_i32(a,uint32(F)+8)
gN=bV>>(uint(bT)%32)
bW= *_i32(a,uint32(F)+12)
gO=bW>>(uint(bT)%32)
dJ=bS^gL-gL|(bU^gM-gM)|(bV^gN-gN)|(bW^gO-gO)
if dJ<=0{goto am
}
if 32768<=uint32(dJ){goto bx
}
bY=bS
bZ=bU
b0=bV
b1=bW
by:gP=0
gQ=bY*b0
gR=bZ*b1
gS=gR-gQ
if gS<gP{goto bz
}
gT=gS
bA:if uint32(int32(uint32(b0*b0+b1*b1+bY*bY+bZ*bZ)>>5))<uint32(gT){goto bB
}
am: *_i64(a,uint32(G)+8)=281474976710656
*_i64(a,uint32(G))=65536
dK=G
bC:lH= *_i32(a,uint32(dK))
if lH!=65536{goto an
}
lI= *_i32(a,uint32(dK)+12)
if lI==65536{gU=2
goto bD
}
an: *_i32(a,uint32(G)+24)=1
gU=3
bD: *_i64(a,uint32(G)+16)=0
lJ= *_i32(a,uint32(G+16)+4)
if lJ==0{goto al
}
*_i32(a,uint32(G)+24)=gU
al:lK=Fn30771(m,d,b+36)
a=m.M
lL=m.ExcPending
if lL!=0{goto a
}
dL= *_i32(a,uint32(b)+36)
if dL==0{goto L
}
dM= *_i32(a,uint32(dL))
if dM==0{goto L
}
lM= *_i32(a,uint32(dM)+96)
if lM==0{goto L
}
*_i32(a,uint32(dM)+88)=dL
L:gV=base.I32_trunc_sat_f64_s(base.F64_mul(l4,float64(64)))
gW=300
lN=Fn30784(m,d,gV,gW,gW)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
if lN!=0{goto ao
}
if a1!=0{goto bE
}
bF:gX= *_i32(a,uint32(d)+36)
if gX<=0{goto bG
}
lU= *_i32(a,uint32(d)+40)
af=0
gY=gX
dP=lU
bH:n= *_i32(a,uint32(dP))
switch bc{case 0:goto bI
case 1:goto bJ
case 2:goto bK
case 3:goto bL
default:z=af
}
h:g1=gY-1
if g1!=0{af=z
gY=g1
dP=dP+4
goto bH
}
b3=z
g2=n
bM:if b3==0{goto bN
}
if b3!=0{goto bO
}
g3=g2
bP:R=g3
x:lX=m.G0
b4=lX-16
m.G0=b4
if d==0{goto r
}
if R==0{goto r
}
dQ= *_i32(a,uint32(d)+40)
if dQ==0{goto r
}
g4= *_i32(a,uint32(d)+36)
if g4<=0{goto r
}
b5=dQ
bQ:lY= *_i32(a,uint32(b5))
if lY!=R{goto ap
}
g5= *_i32(a,uint32(R))
if g5==0{goto y
}
g6= *_i32(a,uint32(g5)+96)
lZ= *_i32(a,uint32(g6))
g7= *_i32(a,uint32(lZ)+32)
if g7==0{goto y
}
g8=m.T0[g7].(func(*base.Module,int32,int32)int32)(m,g6,8559672)
a=m.M
ma=m.ExcPending
if ma!=0{goto a
}
if g8==0{goto y
}
mb= *_i32(a,uint32(g8))
mc=m.T0[mb].(func(*base.Module,int32,int32)int32)(m,R,b4+8)
a=m.M
md=m.ExcPending
if md!=0{goto a
}
if mc!=0{goto y
}
me= *_i32(a,uint32(b4)+12)
if me&-2==14{goto ap
}
y:mf= *_i32(a,uint32(b5))
*_i32(a,uint32(d)+92)=mf
r:m.G0=b4+16
if bc==1{goto bR
}
br=l8
p=l
aq:m1=Fn37997(m,br)
a=m.M
U=Fn11475(m,4,m1)
a=m.M
m2=m.ExcPending
if m2!=0{goto a
}
iw=int32(*_u8(a,uint32(br)))
if iw==0{goto bS
}
c=br
ay=iw
eL=U
iy=l
iz=0
bT:switch bc{case 0:goto bU
case 1:goto bV
case 2:goto bW
default:}
aK=ay&255
az=c+1
s: *_i32(a,uint32(eL))=aK
jb=iy+24
e7=iz+1
jc=int32(*_u8(a,uint32(az)))
if jc!=0{c=az
ay=jc
eL=eL+4
iy=jb
iz=e7
goto bT
}
e8= *_i32(a,uint32(b)+36)
if e8==0{goto M
}
e9= *_i32(a,uint32(e8))
if e9==0{goto M
}
nc= *_i32(a,uint32(e9)+96)
if nc==0{goto M
}
*_i32(a,uint32(e9)+88)=e8
M:ao=Fn11474(m,jb)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
if ao==0{goto ar
}
fa=0
fb=fa
cz=U
fc=fa
fd=fa
bX:ne= *_i32(a,uint32(cz))
bx=Fn30765(m,d,ne)
a=m.M
nf=m.ExcPending
if nf!=0{goto a
}
if l9!=0{goto bY
}
bZ:jd= *_i32(a,uint32(d)+8)
if jd&4!=0{goto t
}
if jd&64==0{goto t
}
if fc==0{goto t
}
if bx==0{goto t
}
Z=b+80
if d==0{goto z
}
if Z==0{goto z
}
*_i64(a,uint32(Z))=0
nh= *_i32(a,uint32(d)+96)
ni= *_i32(a,uint32(nh)+12)
je= *_i32(a,uint32(ni)+76)
if je!=0{goto b0
}
z:nn=Fn30727(m,d,bx,0)
a=m.M
no=m.ExcPending
if no!=0{goto a
}
if nn!=0{goto b1
}
aL=fb+ao
*_i32(a,uint32(aL))=bx
*_i64(a,uint32(aL+12))=0
jn= *_i32(a,uint32(b)+80)
if jn!=0{goto b2
}
b3: *_i32(a,uint32(aL+20))=fd
jp=0
*_i32(a,uint32(aL+8))=jp
nr= *_i32(a,uint32(d)+84)
ns= *_i32(a,uint32(nr)+40)
*_i32(a,uint32(aL+4))=ns
nt= *_i32(a,uint32(cz))
switch nt-10{case 0,3:jq=jp
goto b4
default:}
jq=bx
b4:jr=fd+1
if e7!=jr{fb=fb+24
cz=cz+4
fc=jq
fd=jr
goto bX
}
js=l2>>31
nu=l2^js-js
bA=0
jt=l2&16777215
kg=base.F64_convert_i32_s(aE)
cD=bA
aA=bA
aM=bA
aN=bA
aa=l
J=l
aO=l
aP=l
aQ=l
aR=l
b5:fe= *_i32(a,uint32(b)+36)
if fe==0{goto N
}
ff= *_i32(a,uint32(fe))
if ff==0{goto N
}
nv= *_i32(a,uint32(ff)+96)
if nv==0{goto N
}
*_i32(a,uint32(ff)+88)=fe
N:ju=0
aS=ao+aM*24
nw= *_i32(a,uint32(aS)+20)
nx= *_i32(a,uint32(U+nw<<2))
switch nx-10{case 0:goto b6
default:case 3:cY=ju
cZ=cD
fP=aN
c0=aa
fQ=J
c1=aO
c2=aP
c3=aQ
c4=aR
goto O
}
jv= *_i32(a,uint32(aS))
if l9==0{cF=aa
cG=J
goto A
}
if aM==0{cF=aa
cG=J
goto A
}
ny=int32(*_u8(a,uint32(l9)))
if ny&16==0{cF=aa
cG=J
goto A
}
if J==0{goto b7
}
jx= *_i32(a,uint32(l9)+28)
if aa+20<=J{fi=jx
cE=aa
fj=J
goto P
}
jy=J+100
fh=Fn2757(m,jx,jy)
a=m.M
nA=m.ExcPending
if nA!=0{goto a
}
*_i32(a,uint32(l9)+28)=fh
if fh!=0{fi=fh
cE=aa
fj=jy
goto P
}
if p!=0{goto as
}
at:Fn11415(m,U)
a=m.M
pd=m.ExcPending
if pd!=0{goto a
}
Fn2748(m,x)
a=m.M
pe=m.ExcPending
if pe!=0{goto a
}
Fn11415(m,ao)
a=m.M
pf=m.ExcPending
if pf!=0{goto a
}
K=b
L=8402158
goto g
be: *_i32(a,uint32(y)+12)=19626
*_i32(a,uint32(y)+4)=19627
*_i32(a,uint32(y))=0
*_i32(a,uint32(y)+8)=19628
goto bf
bg:if y!=0{goto b8
}
dg=6
b9:if dg!=0{goto ca
}
h= *(*int32)(unsafe.Add(a,_consts[14]))
Fn30790(m,h,25723864)
a=m.M
kM=m.ExcPending
if kM!=0{goto a
}
Fn30790(m,h,25726056)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
Fn30790(m,h,25728320)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
Fn30790(m,h,25733008)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
Fn30790(m,h,25735320)
a=m.M
kQ=m.ExcPending
if kQ!=0{goto a
}
Fn30790(m,h,25735456)
a=m.M
kR=m.ExcPending
if kR!=0{goto a
}
Fn30790(m,h,25735768)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
Fn30790(m,h,25736752)
a=m.M
kT=m.ExcPending
if kT!=0{goto a
}
Fn30790(m,h,25737320)
a=m.M
kU=m.ExcPending
if kU!=0{goto a
}
Fn30790(m,h,25737916)
a=m.M
kV=m.ExcPending
if kV!=0{goto a
}
Fn30790(m,h,25739832)
a=m.M
kW=m.ExcPending
if kW!=0{goto a
}
Fn30790(m,h,25753456)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
Fn30790(m,h,25765300)
a=m.M
kY=m.ExcPending
if kY!=0{goto a
}
Fn30790(m,h,25765360)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto a
}
Fn30790(m,h,25765468)
a=m.M
k0=m.ExcPending
if k0!=0{goto a
}
Fn30790(m,h,25765532)
a=m.M
k1=m.ExcPending
if k1!=0{goto a
}
Fn30790(m,h,25765648)
a=m.M
k2=m.ExcPending
if k2!=0{goto a
}
Fn30790(m,h,25765732)
a=m.M
k3=m.ExcPending
if k3!=0{goto a
}
Fn30790(m,h,25766252)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
Fn30790(m,h,25828832)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
cb:dh= *(*int32)(unsafe.Add(a,_consts[14]))
k6=m.G0
t=k6-432
m.G0=t
bG=9220681
bH=0
Fn37763(m)
a=m.M
f3=Fn37989(m,bG,61)
a=m.M
if bG==f3{goto cc
}
di=f3-bG
k7=int32(*_u8(a,uint32(di)+uint32(_consts[15])))
if k7!=0{a2=bH
goto B
}
dj= *(*int32)(unsafe.Add(a,_consts[16]))
if dj==0{a2=bH
goto B
}
f4= *_i32(a,uint32(dj))
if f4==0{a2=bH
goto B
}
dk=f4
dl=dj+4
cd:k8=Fn38000(m,bG,dk,di)
a=m.M
if k8==0{goto ce
}
cf:f6= *_i32(a,uint32(dl))
if f6!=0{dk=f6
dl=dl+4
goto cd
}
a2=bH
B:dm=a2
cg:if dm==0{goto f
}
D=dm
ch:dn=int32(*_u8(a,uint32(D)))
switch dn{case 0:goto f
case 1,2,3,4,5,6,7,8:goto ci
case 9:dE=D
goto Q
default:}
if dn==32{dE=D
goto Q
}
ci:do=dn
E=0
cj:f7=do&255
if f7==0{goto au
}
if f7==58{goto au
}
bI=t+288+E
*_u8(a,uint32(bI))=uint8(do)
a3=E+D
dp=int32(*_u8(a,uint32(a3+1)))
if dp==0{goto av
}
if dp==58{goto av
}
*_u8(a,uint32(bI+1))=uint8(dp)
dq=int32(*_u8(a,uint32(a3+2)))
if dq==0{goto aw
}
if dq==58{goto aw
}
*_u8(a,uint32(bI+2))=uint8(dq)
dr=int32(*_u8(a,uint32(a3+3)))
if dr==0{goto ax
}
if dr==58{goto ax
}
*_u8(a,uint32(bI+3))=uint8(dr)
if E==124{goto ck
}
f8=4
la=int32(*_u8(a,uint32(a3+f8)))
do=la
E=E+f8
goto cj
b8:kK= *_i32(a,uint32(y)+4)
ap=m.T0[kK].(func(*base.Module,int32,int32)int32)(m,y,208)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
if ap!=0{goto cl
}
f2=64
cm:dg=f2
goto b9
cl:df=0
base.MemoryFill(m,ap+16,df,int32(188))
*_i32(a,uint32(ap)+204)=1
*_i32(a,uint32(ap)+12)=df
*_i64(a,uint32(ap)+4)=64424509442
*_i32(a,uint32(ap))=y
*(*int32)(unsafe.Add(a,_consts[14]))=ap
f2=df
goto cm
ca:Fn38023(m,y)
a=m.M
goto cb
f:m.G0=t+432
gC=dg
goto bh
cc:dm=0
goto cg
cn:a2=f5+1
goto B
ce:f5=dk+di
k9=int32(*_u8(a,uint32(f5)))
if k9==61{goto cn
}
goto cf
Q:D=dE+1
goto ch
u:lb=0
*_u8(a,uint32(t+288+a4))=uint8(lb)
lc=int32(*_u8(a,uint32(N)))
if lc!=58{goto f
}
if N==D{goto f
}
a5=1
O=0
co:bJ=N+O
ds=int32(*_u8(a,uint32(bJ+1)))
if ds==0{goto ay
}
if ds==61{goto ay
}
bK=t+144+O
*_u8(a,uint32(bK))=uint8(ds)
gc=bJ+2
dt=int32(*_u8(a,uint32(gc)))
if dt==0{goto az
}
if dt==61{goto az
}
*_u8(a,uint32(bK+1))=uint8(dt)
gd=bJ+3
du=int32(*_u8(a,uint32(gd)))
if du==0{goto aA
}
if du==61{goto aA
}
*_u8(a,uint32(bK+2))=uint8(du)
ge=bJ+4
dv=int32(*_u8(a,uint32(ge)))
if dv==0{goto aB
}
if dv==61{goto aB
}
*_u8(a,uint32(bK+3))=uint8(dv)
gf=4
dw=O+gf
if dw!=128{a5=a5+gf
O=dw
goto co
}
a6=129
ae=N+dw+1
a7=128
C:ld=0
*_u8(a,uint32(t+144+a7))=uint8(ld)
le=int32(*_u8(a,uint32(ae)))
if le!=61{goto f
}
if a6==1{goto f
}
P=0
a8=1
cp:bL=P+ae
dx=int32(*_u8(a,uint32(bL+1)))
switch dx{case 0,9:goto aC
case 1,2,3,4,5,6,7,8:goto cq
default:}
if dx==32{goto aC
}
cq:bM=P+t
*_u8(a,uint32(bM))=uint8(dx)
gk=bL+2
dy=int32(*_u8(a,uint32(gk)))
switch dy{case 0,9:goto aD
case 1,2,3,4,5,6,7,8:goto cr
default:}
if dy==32{goto aD
}
cr: *_u8(a,uint32(bM+1))=uint8(dy)
gl=bL+3
dz=int32(*_u8(a,uint32(gl)))
switch dz{case 0,9:goto aE
case 1,2,3,4,5,6,7,8:goto cs
default:}
if dz==32{goto aE
}
cs: *_u8(a,uint32(bM+2))=uint8(dz)
gm=bL+4
dA=int32(*_u8(a,uint32(gm)))
switch dA{case 0,9:goto aF
case 1,2,3,4,5,6,7,8:goto ct
default:}
if dA==32{goto aF
}
ct: *_u8(a,uint32(bM+3))=uint8(dA)
gn=4
dB=P+gn
if dB!=128{P=dB
a8=a8+gn
goto cp
}
a9=128
aq=dB+ae+1
ba=129
D:lf=0
*_u8(a,uint32(a9+t))=uint8(lf)
gt=int32(*_u8(a,uint32(aq)))
switch gt{case 0,9:goto cu
case 1,2,3,4,5,6,7,8:goto f
default:}
if gt!=32{goto f
}
cu:if ba==1{goto f
}
gu=t+288
gv=t+144
if dh==0{goto j
}
if gu==0{goto j
}
if gv==0{goto j
}
if t==0{goto j
}
dC=dh+20
gw= *_i32(a,uint32(dh)+16)
gx=dC+gw<<2
if gw==0{bb=dC
goto aG
}
bN=dC
cv:lg= *_i32(a,uint32(bN))
lh= *_i32(a,uint32(lg))
li= *_i32(a,uint32(lh)+8)
lj=Fn37990(m,li,gu)
a=m.M
if lj==0{bb=bN
goto aG
}
dD=bN+4
if uint32(dD)<uint32(gx){bN=dD
goto cv
}
bb=dD
aG:if gx==bb{goto j
}
gy= *_i32(a,uint32(bb))
lk= *_i32(a,uint32(gy))
gz= *_i32(a,uint32(lk)+32)
if gz==0{goto j
}
gA=m.T0[gz].(func(*base.Module,int32,int32)int32)(m,gy,8594220)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
if gA==0{goto j
}
gB= *_i32(a,uint32(gA))
if gB==0{goto j
}
lm= *_i32(a,uint32(bb))
ln=m.T0[gB].(func(*base.Module,int32,int32,int32,int32)int32)(m,lm,gv,t,1)
a=m.M
lo=m.ExcPending
if lo!=0{goto a
}
j:lp=int32(*_u8(a,uint32(aq)))
if lp==0{goto f
}
dE=aq
goto Q
au:a4=E
N=E+D
goto u
ck:a4=128
N=a3+4
goto u
aw:gb=E+2
a4=gb
N=gb+D
goto u
ax:ga=E+3
a4=ga
N=ga+D
goto u
cw:f9=E+1
a4=f9
N=f9+D
goto u
av:goto cw
ay:gj=O+1
a6=gj
ae=gj+N
a7=O
goto C
aB:gi=3
a6=a5+gi
ae=ge
a7=O|gi
goto C
aA:gh=2
a6=a5+gh
ae=gd
a7=O|gh
goto C
az:gg=1
a6=a5+gg
ae=gc
a7=O|gg
goto C
aC:gs=P+1
a9=P
aq=gs+ae
ba=gs
goto D
aF:gr=3
a9=P|gr
aq=gm
ba=a8+gr
goto D
aE:gq=2
a9=P|gq
aq=gl
ba=a8+gq
goto D
aD:gp=1
a9=P|gp
aq=gk
ba=a8+gp
goto D
bi:dF=Fn2747(m,6,1813,1814,1815)
a=m.M
lq=m.ExcPending
if lq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[13]))=dF
if dF!=0{gD=dF
b=aY
goto aj
}
goto bj
bk:ls= *_i32(a,uint32(l9))
gE=ls&96
goto bl
bm:Fn2748(m,x)
a=m.M
lu=m.ExcPending
if lu!=0{goto a
}
lv= *(*int32)(unsafe.Add(a,_consts[13]))
lw= *_i32(a,uint32(lv)+8)
K=b
L=lw
goto g
bn:gF=96
bc=l
aE=gF
bd=gF
goto ak
bo:lx= *_i32(a,uint32(l9)+24)
ly= *_i32(a,uint32(l9)+20)
dG=ly
dH=lx
goto bp
bq: *_i32(a,uint32(l9)+28)=0
goto br
bs:lz= *_i32(a,uint32(l9)+16)
dI=lz
goto bt
bu:Fn2748(m,x)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
K=b
L=8534773
goto g
bv:lD= *_i32(a,uint32(bO)+8)
base.MemoryCopy(m,bR,lD,bQ)
goto bw
bB:pv= *_i64(a,uint32(F)+8)
*_i64(a,uint32(G)+8)=pv
pw= *_i64(a,uint32(F))
*_i64(a,uint32(G))=pw
lF= *_i32(a,uint32(F)+8)
lG= *_i32(a,uint32(F)+4)
if lF|lG!=0{goto an
}
dK=F
goto bC
bx:bX=17-base.I32_clz(dJ)
bY=bS>>(uint(bX)%32)
bZ=bU>>(uint(bX)%32)
b0=bV>>(uint(bX)%32)
b1=bW>>(uint(bX)%32)
goto by
bz:gT=gP-(gQ+gR)
goto bA
ao:Fn2748(m,x)
a=m.M
pj=m.ExcPending
if pj!=0{goto a
}
K=b
L=8871431
goto g
bE:lP=Fn30771(m,d,b+40)
a=m.M
lQ=m.ExcPending
if lQ!=0{goto a
}
dN= *_i32(a,uint32(b)+40)
if dN==0{goto R
}
dO= *_i32(a,uint32(dN))
if dO==0{goto R
}
lR= *_i32(a,uint32(dO)+96)
if lR==0{goto R
}
*_i32(a,uint32(dO)+88)=dN
R:lS=Fn30784(m,d,gV,aE,bd)
a=m.M
lT=m.ExcPending
if lT!=0{goto a
}
if lS!=0{goto ao
}
goto bF
bR:be=Fn11474(m,1024)
a=m.M
mh=m.ExcPending
if mh!=0{goto a
}
if be==0{goto cx
}
mi=m.G0
u=mi-16
m.G0=u
mj=Fn37997(m,l8)
a=m.M
if 1024<=uint32(mj){goto cy
}
*_i32(a,uint32(u)+12)=l8
*_i32(a,uint32(u)+8)=27977376
dR= *(*int32)(unsafe.Add(a,_consts[17]))
if 4294967293<uint32(dR-9){goto cz
}
ha=8
*(*int32)(unsafe.Add(a,_consts[17]))=ha
b6=dR
dS=ha
cA:S=0
H=dS
I=dS
cB:bf=S+1
T=int32(*_u8(a,uint32(S+l8)))
if T!=27{goto cC
}
b8=S+2
b9=int32(*_u8(a,uint32(bf+l8)))
switch b9-36{case 0:goto cD
case 1,2,3:A=b8
o=H
B=b9
j=I
goto d
case 4:goto cE
default:}
if b9!=75{A=b8
o=H
B=b9
j=I
goto d
}
i=4
c: *(*int32)(unsafe.Add(a,_consts[17]))=i
hC=i
cF:switch hC-2{case 0:goto cG
case 1:goto cH
case 2:goto cI
case 3:goto cJ
case 4:goto cK
case 5:goto cL
case 6:goto cM
default:}
Fn2709(m,7,9480467,0)
a=m.M
my=m.ExcPending
if my!=0{goto a
}
Fn2758(m,u+8,u+12,9371539)
a=m.M
mz=m.ExcPending
if mz!=0{goto a
}
E:er=0
hX=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
if hX==er{ia=er
goto aH
}
aF=0
es=hX
aG=er
hY=27977376
cN:if es&255==142{goto cO
}
*_u8(a,uint32(aG)+uint32(_consts[19]))=uint8(es)
cq=aF
bp=aG+1
cP:h9=int32(*_u8(a,uint32(cq)+uint32(_consts[20])))
if h9!=0{goto cQ
}
cR:if bp<1024{ia=bp
goto aH
}
Fn2708(m,8442679,0)
a=m.M
mP=m.ExcPending
if mP!=0{goto a
}
mQ=Fn37985(m,27976352,27977376)
a=m.M
aI:mX=Fn37997(m,27976352)
a=m.M
if 1024<=uint32(mX){goto cS
}
m0=Fn37985(m,be,27976352)
a=m.M
aJ:m.G0=u+16
br=be
p=be
goto aq
bN:Fn2748(m,x)
a=m.M
mg=m.ExcPending
if mg!=0{goto a
}
K=b
L=9003166
goto g
bG:b3=0
g2=l
goto bM
bJ:lW= *_i32(a,uint32(n)+4)
if lW==1936353651{R=n
goto x
}
z=af
goto h
bK:lV= *_i32(a,uint32(n)+4)
if lV!=1651074869{z=af
goto h
}
R=n
goto x
bL:gZ= *_i32(a,uint32(n)+4)
if gZ==1094992451{R=n
goto x
}
if af!=0{z=af
goto h
}
if gZ==1634889070{goto cT
}
g0=0
cU:z=g0
goto h
bI:b2= *_i32(a,uint32(n)+4)
if b2==1970170211{R=n
goto x
}
if af!=0{z=af
goto h
}
if b2==1094992451{z=n
goto h
}
if b2==1937337698{z=n
goto h
}
if b2!=1094995778{z=0
goto h
}
z=n
goto h
cT:g0=n
goto cU
bO:g3=b3
goto bP
ap:g9=b5+4
if uint32(g9)<uint32(dQ+g4<<2){b5=g9
goto bQ
}
goto r
cx:br=l8
p=0
goto aq
cy:Fn2708(m,8959752,0)
a=m.M
mk=m.ExcPending
if mk!=0{goto a
}
goto aJ
cz:b6=8
dS=dR
goto cA
cV:if b6==8{cb=ca
goto aK
}
if dY!=7{cb=ca
goto aK
}
*(*int32)(unsafe.Add(a,_consts[17]))=b6
cb=b6
aK:if cb!=7{hC=cb
goto cF
}
cc=9262194
cd=0
Fn37763(m)
a=m.M
ho=Fn37989(m,cc,61)
a=m.M
if cc==ho{goto cW
}
dZ=ho-cc
mm=int32(*_u8(a,uint32(dZ)+uint32(_consts[21])))
if mm!=0{bi=cd
goto F
}
d0= *(*int32)(unsafe.Add(a,_consts[16]))
if d0==0{bi=cd
goto F
}
hp= *_i32(a,uint32(d0))
if hp==0{bi=cd
goto F
}
d1=hp
d2=d0+4
cX:mn=Fn38000(m,cc,d1,dZ)
a=m.M
if mn==0{goto cY
}
cZ:hr= *_i32(a,uint32(d2))
if hr!=0{d1=hr
d2=d2+4
goto cX
}
bi=cd
F:d3=bi
c0:if d3!=0{bl=d3
goto S
}
ce=9296952
cf=0
Fn37763(m)
a=m.M
hs=Fn37989(m,ce,61)
a=m.M
if ce==hs{goto c1
}
d4=hs-ce
mp=int32(*_u8(a,uint32(d4)+uint32(_consts[22])))
if mp!=0{bj=cf
goto G
}
d5= *(*int32)(unsafe.Add(a,_consts[16]))
if d5==0{bj=cf
goto G
}
ht= *_i32(a,uint32(d5))
if ht==0{bj=cf
goto G
}
d6=ht
d7=d5+4
c2:mq=Fn38000(m,ce,d6,d4)
a=m.M
if mq==0{goto c3
}
c4:hv= *_i32(a,uint32(d7))
if hv!=0{d6=hv
d7=d7+4
goto c2
}
bj=cf
G:d8=bj
c5:if d8!=0{bl=d8
goto S
}
cg=9283010
ch=0
Fn37763(m)
a=m.M
hw=Fn37989(m,cg,61)
a=m.M
if cg==hw{goto c6
}
d9=hw-cg
ms=int32(*_u8(a,uint32(d9)+uint32(_consts[23])))
if ms!=0{bk=ch
goto H
}
ea= *(*int32)(unsafe.Add(a,_consts[16]))
if ea==0{bk=ch
goto H
}
hx= *_i32(a,uint32(ea))
if hx==0{bk=ch
goto H
}
eb=hx
ec=ea+4
c7:mt=Fn38000(m,cg,eb,d9)
a=m.M
if mt==0{goto c8
}
c9:hz= *_i32(a,uint32(ec))
if hz!=0{eb=hz
ec=ec+4
goto c7
}
bk=ch
H:ed=bk
da:if ed!=0{bl=ed
goto S
}
i=5
goto c
T:goto cV
d:if B==0{ca=o
dY=j
goto T
}
if uint32(j-7)<2{S=A
H=o
I=j
goto cB
}
ca=o
dY=j
goto T
aL:A=hl
o=hn
B=hm
j=7
goto d
aM:hk=7
*(*int32)(unsafe.Add(a,_consts[17]))=hk
hl=hj
hm=66
hn=hk
goto aL
db:if uint32((T+95)&255)<=62{goto dc
}
if uint32((T+16)&255)<15{goto dd
}
if T&240!=224{goto de
}
dW=int32(*_u8(a,uint32(bf+l8)))
dX=base.I32_extend8_s(dW)
if dX< -95{i=ag
goto c
}
if uint32((dW+-64)&255)<63{i=ag
goto c
}
if uint32((dX+3)&255)<2{i=5
goto c
}
hi=S+2
if-4<dX{A=hi
o=H
B=dW
j=I
goto d
}
hj=hi
goto aM
cC:if T==0{ca=H
dY=I
goto T
}
ag=6
if uint32((T+127)&255)<13{i=ag
goto c
}
if uint32((T+113)&255)<17{i=ag
goto c
}
if T!=142{goto db
}
b7=int32(*_u8(a,uint32(bf+l8)))
if uint32((b7+32)&255)<29{i=ag
goto c
}
hb=base.I32_extend8_s(b7)
if hb< -95{i=ag
goto c
}
if uint32((b7+-64)&255)<63{i=ag
goto c
}
hc=S+2
if hb<= -33{hj=hc
goto aM
}
A=hc
o=H
B=b7
j=I
goto d
cE:hd=int32(*_u8(a,uint32(b8+l8)))
if hd==73{i=3
goto c
}
A=S+3
o=H
B=hd
j=I
goto d
cD:dT=int32(*_u8(a,uint32(b8+l8)))
if dT==66{goto df
}
if dT!=64{goto dg
}
i=2
goto c
df:i=1
goto c
dg:A=S+3
o=H
B=dT
j=I
goto d
dc:ar=int32(*_u8(a,uint32(bf+l8)))
if uint32((ar+16)&255)<15{goto dh
}
dU=S+2
if uint32((ar+95)&255)<=62{goto di
}
if ar&240==224{goto dj
}
if 160<=uint32(ar){A=dU
o=H
B=ar
j=I
goto d
}
i=ag
goto c
dh:i=5
goto c
di:he=7
*(*int32)(unsafe.Add(a,_consts[17]))=he
hl=dU
hm=ar
hn=he
goto aL
dj: *(*int32)(unsafe.Add(a,_consts[17]))=7
bg=dU
as=ar
dk:if uint32(as)<129{goto U
}
hf=6
if uint32(as)<142{bh=hf
goto aN
}
if base.B2i32(as!=142)&base.B2i32(uint32(as)<160)!=0{bh=hf
goto aN
}
if uint32(as)<253{goto U
}
if as==255{goto U
}
bh=5
aN: *(*int32)(unsafe.Add(a,_consts[17]))=bh
ml=int32(*_u8(a,uint32(bg+l8)))
A=bg+1
o=bh
B=ml
j=bh
goto d
dl:A=hg
o=hh
B=dV
j=hh
goto d
U:hg=bg+1
hh=7
dV=int32(*_u8(a,uint32(bg+l8)))
if 63<uint32(dV){bg=hg
as=dV
goto dk
}
goto dl
dd:i=5
goto c
de:A=bf
o=H
B=T
j=I
goto d
S:hA=6
mv=Fn37990(m,bl,9214878)
a=m.M
if mv==0{i=hA
goto c
}
mw=Fn37990(m,bl,8972937)
a=m.M
if mw==0{i=hA
goto c
}
mx=Fn37990(m,bl,9268223)
a=m.M
if mx!=0{goto dm
}
hB=6
dn:i=hB
goto c
cW:d3=0
goto c0
do:bi=hq+1
goto F
cY:hq=d1+dZ
mo=int32(*_u8(a,uint32(hq)))
if mo==61{goto do
}
goto cZ
c1:d8=0
goto c5
dp:bj=hu+1
goto G
c3:hu=d6+d4
mr=int32(*_u8(a,uint32(hu)))
if mr==61{goto dp
}
goto c4
c6:ed=0
goto da
dq:bk=hy+1
goto H
c8:hy=eb+d9
mu=int32(*_u8(a,uint32(hy)))
if mu==61{goto dq
}
goto c9
dm:hB=5
goto dn
aO:cr=27977376
ew=1024
if(cr^l8)&3!=0{goto dr
}
if l8&3==0{goto ds
}
ib=int32(*_u8(a,uint32(l8)))
*(*uint8)(unsafe.Add(a,_consts[18]))=uint8(ib)
if ib==0{goto dt
}
ic=27977377
id=1023
ex=l8+1
if ex&3==0{goto du
}
ie=int32(*_u8(a,uint32(ex)))
*(*uint8)(unsafe.Add(a,_consts[20]))=uint8(ie)
if ie==0{am=id
ax=ic
goto n
}
ig=27977378
ih=1022
ey=l8+2
if ey&3==0{goto dv
}
ii=int32(*_u8(a,uint32(ey)))
*(*uint8)(unsafe.Add(a,_consts[24]))=uint8(ii)
if ii==0{am=ih
ax=ig
goto n
}
ij=3
ik=27977379
il=1021
ez=l8+ij
if ez&ij==0{goto dw
}
im=int32(*_u8(a,uint32(ez)))
*(*uint8)(unsafe.Add(a,_consts[25]))=uint8(im)
if im==0{am=il
ax=ik
goto n
}
ak=1020
al=27977380
aw=l8+4
bq=1
I:if bq==0{eI=al
goto aP
}
mU=int32(*_u8(a,uint32(aw)))
if mU==0{goto dx
}
if uint32(ak)<4{cu=ak
cv=al
eE=aw
goto aQ
}
eA=ak
cs=al
ct=aw
dy:eB= *_i32(a,uint32(ct))
in= -2139062144
if(16843008-eB|eB)&in!=in{iq=eA
ir=cs
is=ct
goto dz
}
*_i32(a,uint32(cs))=eB
eC=4
io=cs+eC
ip=ct+eC
eD=eA-eC
if 3<uint32(eD){eA=eD
cs=io
ct=ip
goto dy
}
cu=eD
cv=io
eE=ip
aQ:if cu==0{eI=cv
goto aP
}
iq=cu
ir=cv
is=eE
dz:eF=iq
cw=ir
eG=is
dA:it=int32(*_u8(a,uint32(eG)))
*_u8(a,uint32(cw))=uint8(it)
if it==0{goto dB
}
eH=1
iu=cw+eH
iv=eF-eH
if iv!=0{eF=iv
cw=iu
eG=eG+eH
goto dA
}
eI=iu
aP:am=0
ax=eI
n:if am!=0{goto dC
}
dD:mV=0
*(*uint8)(unsafe.Add(a,_consts[26]))=uint8(mV)
mW=Fn37985(m,27976352,27977376)
a=m.M
goto aI
cI:Fn2709(m,7,9466113,0)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
Fn2708(m,9466087,0)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
goto aO
cJ:Fn2709(m,7,9484080,0)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
ci=27977376
ee=1024
if(ci^l8)&3!=0{goto dE
}
if l8&3==0{goto dF
}
hD=int32(*_u8(a,uint32(l8)))
*(*uint8)(unsafe.Add(a,_consts[18]))=uint8(hD)
if hD==0{goto dG
}
hE=27977377
hF=1023
ef=l8+1
if ef&3==0{goto dH
}
hG=int32(*_u8(a,uint32(ef)))
*(*uint8)(unsafe.Add(a,_consts[20]))=uint8(hG)
if hG==0{aj=hF
au=hE
goto o
}
hH=27977378
hI=1022
eg=l8+2
if eg&3==0{goto dI
}
hJ=int32(*_u8(a,uint32(eg)))
*(*uint8)(unsafe.Add(a,_consts[24]))=uint8(hJ)
if hJ==0{aj=hI
au=hH
goto o
}
hK=3
hL=27977379
hM=1021
eh=l8+hK
if eh&hK==0{goto dJ
}
hN=int32(*_u8(a,uint32(eh)))
*(*uint8)(unsafe.Add(a,_consts[25]))=uint8(hN)
if hN==0{aj=hM
au=hL
goto o
}
ah=1020
ai=27977380
at=l8+4
bm=1
J:if bm==0{eq=ai
goto aR
}
mI=int32(*_u8(a,uint32(at)))
if mI==0{goto dK
}
if uint32(ah)<4{cl=ah
cm=ai
em=at
goto aS
}
ei=ah
cj=ai
ck=at
dL:ej= *_i32(a,uint32(ck))
hO= -2139062144
if(16843008-ej|ej)&hO!=hO{hR=ei
hS=cj
hT=ck
goto dM
}
*_i32(a,uint32(cj))=ej
ek=4
hP=cj+ek
hQ=ck+ek
el=ei-ek
if 3<uint32(el){ei=el
cj=hP
ck=hQ
goto dL
}
cl=el
cm=hP
em=hQ
aS:if cl==0{eq=cm
goto aR
}
hR=cl
hS=cm
hT=em
dM:en=hR
cn=hS
eo=hT
dN:hU=int32(*_u8(a,uint32(eo)))
*_u8(a,uint32(cn))=uint8(hU)
if hU==0{goto dO
}
ep=1
hV=cn+ep
hW=en-ep
if hW!=0{en=hW
cn=hV
eo=eo+ep
goto dN
}
eq=hV
aR:aj=0
au=eq
o:if aj!=0{goto dP
}
dQ:mJ=0
*(*uint8)(unsafe.Add(a,_consts[26]))=uint8(mJ)
goto E
cL:base.Wasm_trap_unreachable()
for{}
cM:Fn2709(m,7,9467450,0)
a=m.M
mG=m.ExcPending
if mG!=0{goto a
}
goto aO
cK:Fn2709(m,7,9480447,0)
a=m.M
mE=m.ExcPending
if mE!=0{goto a
}
Fn2758(m,u+8,u+12,9214884)
a=m.M
mF=m.ExcPending
if mF!=0{goto a
}
goto E
cH:Fn2709(m,7,9482822,0)
a=m.M
mC=m.ExcPending
if mC!=0{goto a
}
Fn2758(m,u+8,u+12,9371539)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
goto E
cG:Fn2709(m,7,9480490,0)
a=m.M
mA=m.ExcPending
if mA!=0{goto a
}
Fn2758(m,u+8,u+12,8573990)
a=m.M
mB=m.ExcPending
if mB!=0{goto a
}
goto E
dE:cl=ee
cm=ci
em=l8
goto aS
dF:ah=ee
ai=ci
at=l8
bm=1
goto J
dG:aj=ee
au=ci
goto o
dH:ah=hF
ai=hE
at=ef
bm=1
goto J
dI:ah=hI
ai=hH
at=eg
bm=1
goto J
dJ:ah=hM
ai=hL
at=eh
bm=1
goto J
dK:aj=ah
au=ai
goto o
dO:aj=en
au=cn
goto o
dP:base.MemoryFill(m,au,int32(0),aj)
goto dQ
aH:mR=0
*_u8(a,uint32(ia)+uint32(_consts[19]))=uint8(mR)
goto aI
cO:hZ=aF+1
aH=int32(*_u8(a,uint32(aF)+uint32(_consts[20])))
h0=0
mK=int32(*_u8(a,uint32(hY+2)))
if mK!=142{et=hZ
eu=h0
goto aT
}
h1=int32(*_u8(a,uint32(aF)+uint32(_consts[25])))
if h1&254!=222{et=hZ
eu=h0
goto aT
}
bn=aF+3
if h1==222{goto dR
}
et=bn
eu=base.B2i32(uint32((aH+54)&255)<5)
aT:h3=aH<<3
cp= *_i32(a,uint32(h3)+uint32(_consts[27]))
if uint32(cp-110)<13{goto dS
}
h4=cp
dT:if eu!=0{goto dU
}
h5=cp
dV:mL=int32(*_u8(a,uint32(h3)+uint32(_consts[28])))
aI=h5
bo=et
aJ=mL
K:ev=aI&255
if 127<uint32(ev){goto dW
}
h6=225
dX:mM=base.B2i32(uint32(ev)<159)
if uint32(ev)<159{goto dY
}
h7=130
dZ:mN=h7+aI^128
*_u8(a,uint32(aG)+uint32(_consts[29]))=uint8(mN)
if uint32(aJ)<160{goto d0
}
h8= -176
d1:mO=(h8+aJ)<<1-mM^128
*_u8(a,uint32(aG)+uint32(_consts[19]))=uint8(mO)
cq=bo
bp=aG+2
goto cP
dR:h2=aH<<3
av= *_i32(a,uint32(h2)+uint32(_consts[27]))
co=int32(*_u8(a,uint32(h2)+uint32(_consts[28])))
if uint32((aH+74)&255)<15{goto aU
}
if uint32(aH-202)<5{goto aU
}
if aH!=179{aI=av
bo=bn
aJ=co
goto K
}
aU:if base.B2i32(12<uint32(av-110))&base.B2i32(30<=uint32(av-74))==0{goto d2
}
if base.B2i32(av!=69)&base.B2i32(av!=131)!=0{aI=av
bo=bn
aJ=co
goto K
}
aI=148
bo=bn
aJ=co
goto K
d2:aI=av+1
bo=bn
aJ=co
goto K
dS:h4=cp+2
goto dT
dU:h5=h4
goto dV
dW:h6=224
goto dX
dY:h7=h6
goto dZ
d0:h8= -112
goto d1
cQ:if bp<1024{aF=cq+1
es=h9
aG=bp
hY=cq+27977377
goto cN
}
goto cR
dr:cu=ew
cv=cr
eE=l8
goto aQ
ds:ak=ew
al=cr
aw=l8
bq=1
goto I
dt:am=ew
ax=cr
goto n
du:ak=id
al=ic
aw=ex
bq=1
goto I
dv:ak=ih
al=ig
aw=ey
bq=1
goto I
dw:ak=il
al=ik
aw=ez
bq=1
goto I
dx:am=ak
ax=al
goto n
dB:am=eF
ax=cw
goto n
dC:base.MemoryFill(m,ax,int32(0),am)
goto dD
cS:Fn2708(m,8435049,0)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
mZ=Fn37985(m,be,l8)
a=m.M
goto aJ
ar:Fn11415(m,U)
a=m.M
pg=m.ExcPending
if pg!=0{goto a
}
Fn11415(m,p)
a=m.M
ph=m.ExcPending
if ph!=0{goto a
}
Fn2748(m,x)
a=m.M
pi=m.ExcPending
if pi!=0{goto a
}
K=b
L=8452732
goto g
as:Fn11415(m,p)
a=m.M
pc=m.ExcPending
if pc!=0{goto a
}
goto at
V:Fn11415(m,U)
a=m.M
o9=m.ExcPending
if o9!=0{goto a
}
Fn2748(m,x)
a=m.M
pa=m.ExcPending
if pa!=0{goto a
}
Fn11415(m,ao)
a=m.M
pb=m.ExcPending
if pb!=0{goto a
}
K=b
L=8830485
goto g
aV:Fn11415(m,p)
a=m.M
o8=m.ExcPending
if o8!=0{goto a
}
goto V
aW:Fn11415(m,kb)
a=m.M
oY=m.ExcPending
if oY!=0{goto a
}
if l9==0{goto W
}
oZ=int32(*_u8(a,uint32(l9)))
if oZ&16==0{goto W
}
kd= *_i32(a,uint32(l9)+28)
if kd==0{goto W
}
*_f64(a,uint32(aX))=base.F64_div(base.F64_mul(base.F64_convert_i32_s(aE),base.F64_convert_i32_s(j9-ka)),float64(19200))
o0=Fn37959(m,kd+kc,8863102,aX)
a=m.M
o1=m.ExcPending
if o1!=0{goto a
}
W:if l1!=0{goto d3
}
d4:o2= *_i32(a,uint32(aX)+36)
Fn30776(m,o2)
a=m.M
o3=m.ExcPending
if o3!=0{goto a
}
if a1!=0{goto d5
}
d6:if p!=0{goto d7
}
aX:Fn2748(m,x)
a=m.M
o7=m.ExcPending
if o7!=0{goto a
}
K=aX
L=0
goto g
bS:eJ= *_i32(a,uint32(b)+36)
if eJ==0{goto X
}
eK= *_i32(a,uint32(eJ))
if eK==0{goto X
}
m3= *_i32(a,uint32(eK)+96)
if m3==0{goto X
}
*_i32(a,uint32(eK)+88)=eJ
X:ix=0
j9=ix
ka=ix
aX=b
kb=U
fT=fR
fU=fR
fV=fR
kc=l
fW=float64(0)
goto aW
b:nb= *_i32(a,uint32(R)+4)
if nb==1937337698{goto d8
}
ja=f
d9:aK=ja
az=c+g
goto s
ea:if 239<uint32(i6){f=an
g=bw
goto b
}
i8=int32(*_i8(a,uint32(c)+1))
if i8&192!=128{f=an
g=bw
goto b
}
i9=int32(*_u8(a,uint32(c)+2))
if i9&192!=128{f=an
g=bw
goto b
}
f=i9&63|(i8<<6&4032|an<<12&61440)
g=3
goto b
eb:na= *_i32(a,uint32(i5)+4)
f=na
g=Y
goto b
aY:bw=1
an=e6&255
if uint32(an)<192{f=an
g=bw
goto b
}
i6=e6&255
if 223<uint32(i6){goto ea
}
i7=int32(*_u8(a,uint32(c)+1))
if i7&192!=128{f=an
g=bw
goto b
}
f=i7&63|an<<6&1984
g=2
goto b
i:m7=0
*_u8(a,uint32(X))=uint8(m7)
i5=Fn37970(m,b+72,27082832,252,8,1816)
a=m.M
m8=m.ExcPending
if m8!=0{goto a
}
if i5!=0{goto eb
}
m9=int32(*_u8(a,uint32(c)))
e6=m9
goto aY
ec:f=38
g=1
goto b
bW:e5=c+1
cy=ay&255
if uint32(cy)<161{aK=cy
az=e5
goto s
}
i4=int32(*_u8(a,uint32(e5)))
if i4==0{aK=cy
az=e5
goto s
}
aK=cy<<8|i4
az=c+2
goto s
bV:iV=255
e4=ay&iV
if uint32((ay+95)&iV)<=93{goto ed
}
i1=e4
i2=1
i3=c
ee:aK=i1
az=i3+i2
goto s
bU:if ay&255!=38{e6=ay
goto aY
}
cx=int32(*_u8(a,uint32(c)+1))
if cx==35{goto ef
}
*_i32(a,uint32(b)+72)=b+80
V=1
W=38
if cx==0{f=W
g=V
goto b
}
if cx==59{goto eg
}
*_u8(a,uint32(b)+80)=uint8(cx)
eX=int32(*_u8(a,uint32(c)+2))
if eX==0{f=W
g=V
goto b
}
if eX==59{goto eh
}
*_u8(a,uint32(b)+81)=uint8(eX)
eY=int32(*_u8(a,uint32(c)+3))
if eY==0{f=W
g=V
goto b
}
if eY==59{goto ei
}
*_u8(a,uint32(b)+82)=uint8(eY)
eZ=int32(*_u8(a,uint32(c)+4))
if eZ==0{f=W
g=V
goto b
}
if eZ==59{goto ej
}
*_u8(a,uint32(b)+83)=uint8(eZ)
e0=int32(*_u8(a,uint32(c)+5))
if e0==0{f=W
g=V
goto b
}
if e0==59{goto ek
}
*_u8(a,uint32(b)+84)=uint8(e0)
e1=int32(*_u8(a,uint32(c)+6))
if e1==0{f=W
g=V
goto b
}
if e1==59{goto el
}
*_u8(a,uint32(b)+85)=uint8(e1)
e2=int32(*_u8(a,uint32(c)+7))
if e2==0{f=W
g=V
goto b
}
if e2==59{goto em
}
*_u8(a,uint32(b)+86)=uint8(e2)
e3=int32(*_u8(a,uint32(c)+8))
if e3==0{f=W
g=V
goto b
}
if e3==59{goto en
}
*_u8(a,uint32(b)+87)=uint8(e3)
m5=int32(*_u8(a,uint32(c)+9))
if m5!=59{f=W
g=V
goto b
}
X=b+88
Y=10
goto i
ef:eM=int32(*_u8(a,uint32(c)+2))
if eM&223!=88{goto eo
}
iA= -55
bs=int32(*_u8(a,uint32(c)+3))
if uint32((bs-65)&255)<6{eO=iA
goto Y
}
if uint32((bs-97)&255)<6{eO= -87
goto Y
}
if uint32((bs-48)&255)<=9{eO= -48
goto Y
}
k=bs
v=0
w=4
e:m4=base.B2i32(k==59)
if k==59{goto ep
}
iT=1
eq:if k==59{goto er
}
iU=38
es:f=iU
g=iT
goto b
et:eT=int32(*_u8(a,uint32(c)+3))
if 9<uint32((eT-48)&255){goto eu
}
iM=48
iN=eN*10+eT-iM
eU=int32(*_u8(a,uint32(c)+4))
if 9<uint32((eU-iM)&255){goto ev
}
iO=48
iP=iN*10+eU-iO
eV=int32(*_u8(a,uint32(c)+5))
if 9<uint32((eV-iO)&255){goto ew
}
iQ=48
iR=iP*10+eV-iQ
eW=int32(*_u8(a,uint32(c)+6))
if 9<uint32((eW-iQ)&255){goto ex
}
iS=int32(*_u8(a,uint32(c)+7))
if uint32((iS-48)&255)<10{goto ec
}
k=iS
v=iR*10+eW-48
w=8
goto e
eo:eN=eM-48
if uint32(eN&255)<10{goto et
}
k=eM
v=0
w=3
goto e
Y:iB=bs+eO
bt=int32(*_u8(a,uint32(c)+4))
if uint32((bt-65)&255)<6{eP=iA
goto Z
}
if uint32((bt-97)&255)<6{eP= -87
goto Z
}
if uint32((bt-48)&255)<=9{eP= -48
goto Z
}
k=bt
v=iB
w=5
goto e
Z:iC=iB<<4+bt+eP
iD= -55
bu=int32(*_u8(a,uint32(c)+5))
if uint32((bu-65)&255)<6{eQ=iD
goto aa
}
if uint32((bu-97)&255)<6{eQ= -87
goto aa
}
if uint32((bu-48)&255)<=9{eQ= -48
goto aa
}
k=bu
v=iC
w=6
goto e
aa:iE=iC<<4+bu+eQ
bv=int32(*_u8(a,uint32(c)+6))
if uint32((bv-65)&255)<6{eR=iD
goto ab
}
if uint32((bv-97)&255)<6{eR= -87
goto ab
}
if uint32((bv-48)&255)<=9{eR= -48
goto ab
}
k=bv
v=iE
w=7
goto e
ab:iF=38
eS=int32(*_u8(a,uint32(c)+7))
if uint32((eS-48)&255)<10{goto ey
}
iG=255
iH=eS&iG
iI=iE<<4+bv+eR
iJ=8
iK=eS-65
if 38<=uint32(iK&iG){k=iH
v=iI
w=iJ
goto e
}
iL=1
if base.I32_wrap_i64(int64(base.Ui64(int64(270582939711))>>(uint(base.I64_extend_i32_u(iK))%64)))&iL==0{k=iH
v=iI
w=iJ
goto e
}
f=iF
g=iL
goto b
ey:f=iF
g=1
goto b
eu:k=eT
v=eN
w=4
goto e
ev:k=eU
v=iN
w=5
goto e
ew:k=eV
v=iP
w=6
goto e
ex:k=eW
v=iR
w=7
goto e
ep:iT=w
goto eq
er:iU=v
goto es
eg:X=b+80
Y=2
goto i
eh:X=b+81
Y=3
goto i
ei:X=b+82
Y=4
goto i
ej:X=b+83
Y=5
goto i
ek:X=b+84
Y=6
goto i
el:X=b+85
Y=7
goto i
em:X=b+86
Y=8
goto i
en:X=b+87
Y=9
goto i
ed:iW=int32(*_u8(a,uint32(c)+1))
if e4&1!=0{goto ez
}
iX=125
eA:iY=iW&127+iX
iZ=e4&127
if 94<uint32(iZ){goto eB
}
i0=129
eC:m6=base.I32_div_s(base.I32_extend8_s(iZ-33),int32(2))
i1=iY|(i0+base.I32_extend8_s(m6))<<8+base.B2i32(126<uint32(iY))
i2=base.B2i32(iW!=0)
i3=c+1
goto ee
ez:iX=31
goto eA
eB:i0=193
goto eC
d8:ja=f|61440
goto d9
t: *_i64(a,uint32(b)+80)=0
goto z
bY:ng=int32(*_u8(a,uint32(l9)))
if ng&8!=0{goto t
}
goto bZ
b0:nj=m.T0[je].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,fc,bx,Z)
a=m.M
nk=m.ExcPending
if nk!=0{goto a
}
if nj==0{goto eD
}
eE:goto z
eD:cA= *_i32(a,uint32(d)+88)
px=int64(*_i32(a,uint32(cA)+16))
py=int64(*_i32(a,uint32(Z)))
kt=px*py
ku=63
kv=32768
kw=16
fX=int64(uint64(kt+kt>>(uint(ku)%64)+kv)>>(uint(kw)%64))
by=base.I32_wrap_i64(fX)
*_i32(a,uint32(Z))=by
pz=int64(*_i32(a,uint32(cA)+20))
pA=int64(*_i32(a,uint32(Z)+4))
kx=pz*pA
fY=int64(uint64(kx+kx>>(uint(ku)%64)+kv)>>(uint(kw)%64))
bz=base.I32_wrap_i64(fY)
*_i32(a,uint32(Z)+4)=bz
ky=int64(*_u16(a,uint32(cA)+12))
if uint64(ky)<=24{goto eF
}
jh=by
eG:kA=int64(*_u16(a,uint32(cA)+14))
if uint64(kA)<=24{goto eH
}
jk=bz
eI:jl=32
jm= -64
*_i32(a,uint32(Z)+4)=(jk+jl)&jm
*_i32(a,uint32(Z))=(jh+jl)&jm
goto eE
eF:cB=0
nl=base.B2i32(by<cB)
if by<cB{goto eJ
}
kz=fX&4294967295
eK:pB=base.I64_div_u_s(kz*ky+12,int64(25))
jf=base.I32_wrap_i64(pB)
if by<cB{goto eL
}
jg=jf
eM:jh=jg
goto eG
eJ:kz=0-base.I64_extend32_s(fX)
goto eK
eL:jg=cB-jf
goto eM
eH:cC=0
nm=base.B2i32(bz<cC)
if bz<cC{goto eN
}
kB=fY&4294967295
eO:pC=base.I64_div_u_s(kB*kA+12,int64(25))
ji=base.I32_wrap_i64(pC)
if bz<cC{goto eP
}
jj=ji
eQ:jk=jj
goto eI
eN:kB=0-base.I64_extend32_s(fY)
goto eO
eP:jj=cC-ji
goto eQ
b1:Fn11415(m,ao)
a=m.M
np=m.ExcPending
if np!=0{goto a
}
goto ar
b2:jo=aL-20
nq= *_i32(a,uint32(jo))
*_i32(a,uint32(jo))=nq+jn
goto b3
eR:Fn11415(m,U)
a=m.M
oX=m.ExcPending
if oX!=0{goto a
}
j9=cY
ka=cZ
aX=b
kb=ao
fT=base.F64_convert_i32_s(c4)
fU=base.F64_convert_i32_s(c3)
fV=base.F64_convert_i32_s(c2)
kc=c0
fW=base.F64_convert_i32_s(c1)
goto aW
O:if aM!=e7-1{cD=cZ
aA=cY
aM=aM+1
aN=fP
aa=c0
J=fQ
aO=c1
aP=c2
aQ=c3
aR=c4
goto b5
}
goto eR
b6:cY=ju
cZ=cD
fP=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_div(base.F64_mul(base.F64_mul(base.F64_mul(l4,fS),float64(64)),float64(300)),float64(72)),base.F64_convert_i32_s(aN)))& -64
c0=aa
fQ=J
c1=aO
c2=aP
c3=aQ
c4=aR
goto O
A:nD=Fn30727(m,d,jv,0)
a=m.M
nE=m.ExcPending
if nE!=0{goto a
}
if nD!=0{goto eS
}
jz= *_i32(a,uint32(aS)+4)
if l1==0{fn=aO
fo=aP
fp=aQ
fq=aR
goto aZ
}
fk=aA+jz
nF= *_i32(a,uint32(Q)+32)
fl=nF+aA
nG= *_i32(a,uint32(Q)+36)
cH=aN-nG
nH= *_i32(a,uint32(Q)+28)
fm=cH+nH
if aM==0{goto eT
}
if aO<fm{goto eU
}
jA=aO
eV:if aP<fk{goto eW
}
jB=aP
eX:if cH<aQ{goto eY
}
jC=aQ
eZ:if fl<aR{goto e0
}
jD=aR
e1:fn=jA
fo=jB
fp=jC
fq=jD
aZ:nI= *_i32(a,uint32(aS)+8)
if a1!=0{goto e2
}
e3:cY=aA+jz
cZ=aA
fP=aN+nI
c0=cF
fQ=cG
c1=fn
c2=fo
c3=fp
c4=fq
goto O
P: *_f64(a,uint32(b)+16)=base.F64_div(base.F64_mul(kg,base.F64_convert_i32_s(aA-cD)),float64(19200))
nB=Fn37959(m,fi+cE,9606148,b+16)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
cF=nB+cE
cG=fj
goto A
b7:jw=100
fg=Fn11474(m,jw)
a=m.M
nz=m.ExcPending
if nz!=0{goto a
}
*_i32(a,uint32(l9)+28)=fg
if fg!=0{fi=fg
cE=0
fj=jw
goto P
}
if p==0{goto at
}
goto as
eS:if p==0{goto V
}
goto aV
eT:fn=fm
fo=fk
fp=cH
fq=fl
goto aZ
eU:jA=fm
goto eV
eW:jB=fk
goto eX
eY:jC=cH
goto eZ
e0:jD=fl
goto e1
e2:fr= *_i32(a,uint32(b)+40)
if fr==0{goto ac
}
fs= *_i32(a,uint32(fr))
if fs==0{goto ac
}
nJ= *_i32(a,uint32(fs)+96)
if nJ==0{goto ac
}
*_i32(a,uint32(fs)+88)=fr
ac:nK=Fn30727(m,d,jv,int32(uint32(l2)>>19)&4096)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
if nK!=0{goto e4
}
ft=b+72
nM=m.G0
cI=nM-16
m.G0=cI
if Q==0{goto p
}
if ft==0{goto p
}
bB= *_i32(a,uint32(Q))
if bB==0{goto p
}
cJ= *_i32(a,uint32(Q)+72)
if cJ!=1398163232{goto e5
}
ab=25723832
ad:nO= *_i32(a,uint32(bB))
nP= *_i32(a,uint32(ab))
C=Fn30728(m,nO,nP,cI+12)
a=m.M
nQ=m.ExcPending
if nQ!=0{goto a
}
nR= *_i32(a,uint32(cI)+12)
if nR!=0{goto p
}
*_i32(a,uint32(C)+4)=ab
*_i32(a,uint32(C))=bB
nS= *_i32(a,uint32(ab)+4)
*_i32(a,uint32(C)+8)=nS
jH= *_i32(a,uint32(Q)+64)
if uint32(jH-2097152)<4290772993{fw=ab
goto a0
}
jI= *_i32(a,uint32(Q)+68)
if uint32(jI-2097152)<4290772993{fw=ab
goto a0
}
jJ=10
*_i32(a,uint32(C)+16)=jI<<(uint(jJ)%32)
*_i32(a,uint32(C)+12)=jH<<(uint(jJ)%32)
nT= *_i32(a,uint32(ab)+8)
nU=m.T0[nT].(func(*base.Module,int32,int32)int32)(m,C,Q)
a=m.M
nV=m.ExcPending
if nV!=0{goto a
}
if nU==0{goto e6
}
nW= *_i32(a,uint32(C)+4)
fw=nW
a0:nX= *_i32(a,uint32(C))
nY= *_i32(a,uint32(nX))
jK= *_i32(a,uint32(fw)+12)
if jK!=0{goto e7
}
e8:Fn30730(m,nY,C)
a=m.M
n0=m.ExcPending
if n0!=0{goto a
}
*_i32(a,uint32(ft))=0
p:m.G0=cI+16
jL= *_i32(a,uint32(b)+72)
n1= *_i32(a,uint32(jL)+8)
if n1==1651078259{ad=jL
goto a1
}
n2=m.G0
e=n2-224
m.G0=e
bC=6
fx=b+72
if fx==0{ac=bC
goto k
}
aB= *_i32(a,uint32(fx))
if aB==0{ac=bC
goto k
}
bD= *_i32(a,uint32(aB))
if bD==0{ac=bC
goto k
}
aT= *_i32(a,uint32(aB)+4)
if aT==0{ac=bC
goto k
}
if aT==25723768{goto e9
}
n3= *_i32(a,uint32(aT)+28)
if n3==0{ac=bC
goto k
}
jM=0
base.MemoryFill(m,e+68,jM,int32(152))
*_i32(a,uint32(e)+56)=jM
bF=0
*_i64(a,uint32(e)+48)=bF
*_i64(a,uint32(e)+40)=bF
*_i64(a,uint32(e)+32)=bF
*_i64(a,uint32(e)+24)=bF
*_i64(a,uint32(e)+16)=bF
n4= *_i32(a,uint32(aT)+4)
*_i32(a,uint32(e)+136)=n4
*_i32(a,uint32(e)+220)=e+16
*_i32(a,uint32(e)+64)=bD
n5= *_i32(a,uint32(bD))
q=Fn30728(m,n5,52,e+8)
a=m.M
n6=m.ExcPending
if n6!=0{goto a
}
jN= *_i32(a,uint32(e)+8)
if jN!=0{ac=jN
goto k
}
*_i32(a,uint32(q)+8)=1651078259
*_i32(a,uint32(q)+4)=25723768
*_i32(a,uint32(q))=bD
n7= *_i32(a,uint32(aT)+28)
jO=m.T0[n7].(func(*base.Module,int32,int32)int32)(m,aB,e- -64)
a=m.M
n8=m.ExcPending
if n8!=0{goto a
}
if jO==0{goto fa
}
fy=jO
fb:if aT==25723832{goto fc
}
fd:if fy==0{goto fe
}
og= *_i32(a,uint32(q))
oh= *_i32(a,uint32(og))
oi= *_i32(a,uint32(q)+4)
jP= *_i32(a,uint32(oi)+12)
if jP!=0{goto ff
}
fg:Fn30730(m,oh,q)
a=m.M
ok=m.ExcPending
if ok!=0{goto a
}
ac=fy
k:m.G0=e+224
jQ= *_i32(a,uint32(b)+72)
if ac==0{ad=jQ
goto a1
}
Fn30866(m,jQ)
a=m.M
ol=m.ExcPending
if ol!=0{goto a
}
if p!=0{goto fh
}
fi:Fn11415(m,U)
a=m.M
on=m.ExcPending
if on!=0{goto a
}
Fn2748(m,x)
a=m.M
oo=m.ExcPending
if oo!=0{goto a
}
Fn11415(m,ao)
a=m.M
op=m.ExcPending
if op!=0{goto a
}
K=b
L=8830461
goto g
e4:if p!=0{goto aV
}
goto V
e5:if cJ==1651078259{ab=25723768
goto ad
}
if cJ==1869968492{ab=25723800
goto ad
}
if bB==0{goto a2
}
jE= *_i32(a,uint32(bB)+148)
if jE==0{goto a2
}
fu=jE
fj:jF= *_i32(a,uint32(fu)+8)
nN= *_i32(a,uint32(jF)+16)
if cJ==nN{fv=jF
goto fk
}
jG= *_i32(a,uint32(fu)+4)
if jG!=0{fu=jG
goto fj
}
a2:fv=0
fk:if fv==0{goto p
}
ab=fv+20
goto ad
e6: *_i32(a,uint32(ft))=C
goto p
e7:m.T0[jK].(func(*base.Module,int32))(m,C)
a=m.M
nZ=m.ExcPending
if nZ!=0{goto a
}
goto e8
a1:cK=int32(*_u8(a,uint32(ad)+46))
fz=int32(*_u16(a,uint32(ad)+44))
cL= *_i32(a,uint32(ad)+40)
fA= *_i32(a,uint32(ad)+36)
cM= *_i32(a,uint32(ad)+32)
cN= *_i32(a,uint32(ad)+28)
oq= *_i32(a,uint32(ad)+20)
or= *_i32(a,uint32(ad)+24)
os= *_i32(a,uint32(aS)+12)
ot= *_i32(a,uint32(aS)+16)
*_i32(a,uint32(b)+88)=l2
kh=base.F64_convert_i32_s(aA+os)
ki=base.F64_convert_i32_s(aN-ot)
kj=float64(19200)
jR=base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(l7),base.F64_div(base.F64_mul(base.F64_sub(base.F64_mul(s,kh),base.F64_mul(r,ki)),base.F64_convert_i32_s(bd)),kj)),base.F64_convert_i32_s(or)))
cO=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(r,kh),base.F64_mul(s,ki)),kg),kj),base.F64_convert_i32_s(l6)),base.F64_convert_i32_s(oq)))
*_i32(a,uint32(b)+92)=l0
ou= *_i32(a,uint32(l0)+uint32(_consts[0]))
if ou!=0{goto fl
}
if cN==0{goto q
}
cW=1
cX=0
fm:fL=jR+cX
oK= *_i32(a,uint32(l0)+uint32(_consts[30]))
if oK<fL{goto ae
}
oL= *_i32(a,uint32(l0)+uint32(_consts[31]))
if fL<oL{goto ae
}
if cM==0{goto ae
}
if uint32(cW)<uint32((cK-cW)&255){goto q
}
fM=fA*cX
j1=cK&255
if j1==1{goto fn
}
j2=fM
fo:aD=0
fp:if j1!=2{goto fq
}
oN=int32(*_u8(a,uint32(aD+(cL+j2))))
fN=base.I32_div_s(oN<<3+int32(uint32(fz)>>(uint(cW)%32)),fz-cW)
*_i32(a,uint32(b)+80)=fN
if fN==0{goto v
}
j4=fN
fr:j5=aD+cO
oO= *_i32(a,uint32(l0)+uint32(_consts[32]))
if oO<j5{goto v
}
oP= *_i32(a,uint32(l0)+uint32(_consts[33]))
if j5<oP{goto v
}
oQ= *_i32(a,uint32(l0))
oR= *_i32(a,uint32(oQ+fL<<2))
fO=oR+cO+aD
if j4==8{goto fs
}
oS=int32(*_u8(a,uint32(fO)))
*_i32(a,uint32(b)+84)=oS
j6=Fn2749(m,x,b+80)
a=m.M
oT=m.ExcPending
if oT!=0{goto a
}
if j6==0{goto q
}
oU= *_i32(a,uint32(j6)+16)
*_u8(a,uint32(fO))=uint8(oU)
v:j7=aD+1
if cM!=j7{aD=j7
goto fp
}
ae:j8=cX+1
if j8!=cN{cX=j8
goto fm
}
q:oV= *_i32(a,uint32(b)+72)
Fn30866(m,oV)
a=m.M
oW=m.ExcPending
if oW!=0{goto a
}
goto e3
e9:ac=0
goto k
fa:n9= *_i32(a,uint32(aB))
oa=Fn30761(m,n9,e- -64,0)
a=m.M
ob=m.ExcPending
if ob!=0{goto a
}
fy=oa
goto fb
fc:oc= *_i32(a,uint32(bD))
od= *_i32(a,uint32(e)+216)
Fn30730(m,oc,od)
a=m.M
oe=m.ExcPending
if oe!=0{goto a
}
*_i32(a,uint32(e)+216)=0
goto fd
fe:pD= *_i64(a,uint32(e)+164)
*_i64(a,uint32(q)+20)=pD
pE= *_i64(a,uint32(e)+156)
*_i64(a,uint32(q)+44)=pE
pF= *_i64(a,uint32(e)+148)
*_i64(a,uint32(q)+36)=pF
pG= *_i64(a,uint32(e)+140)
*_i64(a,uint32(q)+28)=pG
pH= *_i64(a,uint32(aB)+12)
*_i64(a,uint32(q)+12)=pH
Fn30866(m,aB)
a=m.M
of=m.ExcPending
if of!=0{goto a
}
*_i32(a,uint32(fx))=q
ac=0
goto k
ff:m.T0[jP].(func(*base.Module,int32))(m,q)
a=m.M
oj=m.ExcPending
if oj!=0{goto a
}
goto fg
fh:Fn11415(m,p)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
goto fi
fl:if cN==0{goto q
}
fB=1
fC=cL
cP=0
ft:fD=jR+cP
ov= *_i32(a,uint32(l0)+uint32(_consts[30]))
if ov<fD{goto af
}
ow= *_i32(a,uint32(l0)+uint32(_consts[31]))
if fD<ow{goto af
}
if cM==0{goto af
}
if uint32(fB)<uint32((cK-fB)&255){goto q
}
aU=0
fE=cO<<2
fu:if cK&255!=2{goto fv
}
oy=int32(*_u8(a,uint32(aU+fC)))
jS=base.I32_div_s(oy*127,fz-fB)
if jS==0{goto w
}
cQ=jS
fw:if l2<0{cR=cQ
goto a3
}
oz= *_i32(a,uint32(l0)+uint32(_consts[0]))
if oz==0{cR=cQ
goto a3
}
oA=base.I32_div_s(cQ*(int32(uint32(l2)>>24)^127),int32(127))
cR=oA
a3:jT=aU+cO
oB= *_i32(a,uint32(l0)+uint32(_consts[32]))
if oB<jT{goto w
}
oC= *_i32(a,uint32(l0)+uint32(_consts[33]))
if jT<oC{goto w
}
oD= *_i32(a,uint32(l0)+uint32(_consts[1]))
oE= *_i32(a,uint32(oD+fD<<2))
jU=oE+fE
if l2<0{goto fx
}
jV=127-cR
oF= *_i32(a,uint32(l0)+uint32(_consts[34]))
if oF!=0{goto fy
}
cV=jV<<24|jt
ag: *_i32(a,uint32(jU))=cV
w:jZ=aU+1
if cM!=jZ{aU=jZ
fE=fE+4
goto fu
}
af:j0=cP+1
if j0!=cN{fC=fA+fC
cP=j0
goto ft
}
goto q
fv:ox=int32(*_u8(a,uint32(cL+fA*cP+int32(uint32(aU)>>3))))
if ox<<(uint(aU&7)%32)&128!=0{cQ=127
goto fw
}
goto w
fx:if 64<cR{cV=bA-l2
goto ag
}
goto w
fy:aC=jV<<24|jt
aV= *_i32(a,uint32(jU))
jW=2130706432
if aV&jW==jW{cV=aC
goto ag
}
bE=int32(uint32(aC)>>24)&127
if bE==0{fK=aC
goto a4
}
if bE==127{goto fz
}
jX=127
fF=int32(uint32(aV)>>24)&jX
if fF==jX{fK=aC
goto a4
}
cS=127
cT=base.I32_div_u_s((fF^cS)*bE,cS)
fG=16
aW=255
cU=bE^cS
fH=65535
fI=cT+cU
oG=base.I32_div_u_s((cT*(int32(uint32(aV)>>(uint(fG)%32))&aW)+cU*(int32(uint32(aC)>>(uint(fG)%32))&aW))&fH,fI)
oH=base.I32_div_u_s(bE*fF,cS)
fJ=8
oI=base.I32_div_u_s((int32(uint32(aV)>>(uint(fJ)%32))&aW*cT+cU*(int32(uint32(aC)>>(uint(fJ)%32))&aW))&fH,fI)
oJ=base.I32_div_u_s((aV&aW*cT+cU*(aC&aW))&fH,fI)
fK=oG<<(uint(fG)%32)+oH<<24+oI<<(uint(fJ)%32)+oJ
a4:jY=fK
fA:cV=jY
goto ag
fz:jY=aV
goto fA
fn:j2=fM<<3
goto fo
fq:oM=int32(*_u8(a,uint32(cL+fM+int32(uint32(aD)>>3))))
if oM<<(uint(aD&7)%32)&128==0{*_i32(a,uint32(b)+80)=0
goto v
}
j3=8
*_i32(a,uint32(b)+80)=j3
j4=j3
goto fr
fs: *_u8(a,uint32(fO))=uint8(nu)
goto v
d3:c9=base.F64_convert_i32_s(l7)
kk=float64(19200)
da=base.F64_div(base.F64_convert_i32_s(bd),kk)
kl=base.F64_mul(s,fT)
km=base.F64_mul(r,fU)
*_i32(a,uint32(l1)+28)=base.I32_trunc_sat_f64_s(base.F64_sub(c9,base.F64_mul(da,base.F64_sub(kl,km))))
db=base.F64_div(base.F64_convert_i32_s(aE),kk)
kn=base.F64_mul(s,fU)
ko=base.F64_mul(r,fT)
dc=base.F64_convert_i32_s(l6)
*_i32(a,uint32(l1)+24)=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(db,base.F64_add(kn,ko)),dc))
kp=base.F64_mul(s,fV)
*_i32(a,uint32(l1)+20)=base.I32_trunc_sat_f64_s(base.F64_sub(c9,base.F64_mul(da,base.F64_sub(kp,km))))
kq=base.F64_mul(r,fV)
*_i32(a,uint32(l1)+16)=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(db,base.F64_add(kq,kn)),dc))
kr=base.F64_mul(r,fW)
*_i32(a,uint32(l1)+12)=base.I32_trunc_sat_f64_s(base.F64_sub(c9,base.F64_mul(da,base.F64_sub(kp,kr))))
ks=base.F64_mul(s,fW)
*_i32(a,uint32(l1)+8)=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(db,base.F64_add(ks,kq)),dc))
*_i32(a,uint32(l1)+4)=base.I32_trunc_sat_f64_s(base.F64_sub(c9,base.F64_mul(da,base.F64_sub(kl,kr))))
*_i32(a,uint32(l1))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(db,base.F64_add(ks,ko)),dc))
goto d4
d5:o4= *_i32(a,uint32(aX)+40)
Fn30776(m,o4)
a=m.M
o5=m.ExcPending
if o5!=0{goto a
}
goto d6
d7:Fn11415(m,p)
a=m.M
o6=m.ExcPending
if o6!=0{goto a
}
goto aX
goto aX
}
func Fn19901(m*base.Module,l0 int32)int32{a:=m.M
var l,nh,ni,nj,gW,nk,nl,gX,nm,nn,no,np,gY,nq,bl,nr int32
var ns,nt,gZ,nu,nv,em,g0,g1,nw,nx,ny,en,g2,eo,cq,nz int32
var nA,nB,ep,g3,nC,nD,nE,g4,g5,nF,g6,ac,bm,nG,nH,nI int32
var eq,nJ,nK,nL,nM,nN,nO,g7,nP,nQ,g8,nR,g9,er,cr,nS int32
var nT,nU,es,ha,hb,nV,nW,nX,nY,nZ,n0,n1,n2,n3,hc,n4 int32
var n5,hd,n6,he,et,cs,n7,n8,n9,eu,hf,hg,oa,ob,oc,hh int32
var ev,ct,od,oe,of,ew,hi,og,oh,oi,D,oj,hj,E,U,ok int32
var n,p,hk,ol,hl,om,hm,hn,ho,hp,on,hq,ex,cu,ey,o int32
var oo,op,oq,hr,or,hs,os,ht,hu,ot,ou,ov,ow,hv,ox,oy int32
var oz,oA,oB,oC,hw,oD,hx,hy,hz,hA,bI,oE,aV,F,u,hB int32
var hC,oF,aW,cv,ez,hD,hE,eA,cw,oG,oH,oI,ar,oJ,oK,hF int32
var oL,oM,oN,oO,oP,hG,oQ,oR,oS,oT,hH,oU,oV,cx,hI,bn int32
var eB,eC,hJ,oW,oX,oY,eD,oZ,hK,hL,o0,hM,o1,o2,o3,o4 int32
var hN,o5,hO,o6,o7,bJ,bK,o8,o9,pa,pb,cy,pc,pd,pe,hP int32
var pf,pg,ph,pi,pj,hQ,pk,pl,pm,pn,po,pp,pq,pr,ps,pt int32
var pu,pv,pw,px,eE,hR,hS,py,hT,pz,hU,hV,ad,as,hW,cz int32
var G,ae,hX,pA,bL,pB,eF,eG,cA,pC,pD,pE,aX,pF,pG,pH int32
var pI,hY,pJ,pK,pL,pM,eH,pN,hZ,h0,h1,bM,pO,bN,cB,cC int32
var pP,h2,h3,h4,pQ,h5,h6,pR,pS,pT,pU,aY,bO,h7,pV,eI int32
var cD,pW,pX,pY,bP,h8,pZ,h9,ia,at,au,aI,V,p0,bQ,ib int32
var p1,W,p2,bR,bo,eJ,p3,cE,p4,p5,p6,cF,ic,id,p7,eK int32
var bS,eL,cG,p8,p9,qa,aJ,qb,qc,qd,qe,qf,qg,qh,qi,eM int32
var ie,ig,qj,eN,qk,ih,bp,eO,eP,ii,ql,qm,qn,eQ,qo,ij int32
var qp,ik,cH,cI,qq,qr,qs,cJ,cK,eR,qt,qu,qv,qw,il,qx int32
var im,qy,qz,qA,qB,eS,bT,cL,qC,qD,qE,cM,qF,qG,in,qH int32
var qI,qJ,io,qK,qL,qM,qN,av,qO,qP,ip,qQ,iq,ir,is,it int32
var iu,iv,iw,ix,qR,b,X,af,ag,ah,ai,aj,e,iy,qS,bq int32
var qT,iz,qU,qV,cN,cO,ak,eT,cP,qW,qX,qY,al,qZ,q0,q1 int32
var iA,q2,q3,q4,q5,iB,q6,q7,q8,q9,ra,rb,rc,eU,eV,cQ int32
var rd,re,rf,eW,iC,rg,rh,ri,iD,iE,d,i,eX,cR,bU,eY int32
var rj,rk,rl,rm,eZ,cS,rn,ro,rp,cT,iF,iG,rq,rr,rs,rt int32
var e0,cU,ru,rv,rw,cV,iH,iI,rx,ry,rz,rA,rB,rC,rD,iJ int32
var rE,rF,rG,rH,iK,rI,rJ,rK,iL,iM,rL,rM,rN,rO,iN,rP int32
var rQ,rR,iO,rS,iP,iQ,iR,iS,iT,rT,rU,rV,rW,rX,rY,iU int32
var rZ,iV,iW,iX,iY,iZ,r0,r1,r2,e1,r3,i0,i1,r4,r5,r6 int32
var i2,i3,r7,r8,i4,i5,i6,i7,r9,e2,i8,sa,sb,sc,sd,se int32
var sf,i9,ja,sg,sh,si,jb,cW,sj,sk,sl,jc,sm,sn,so,e3 int32
var sp,jd,sq,je,sr,ss,st,su,sv,jf,sw,sx,sy,jg,sz,jh int32
var ji,sA,sB,sC,sD,jj,sE,sF,sG,sH,sI,sJ,sK,sL,e4,cX int32
var sM,sN,sO,cY,jk,jl,sP,sQ,sR,jm,jn,sS,sT,sU,sV,jo int32
var jp,e5,e6,jq,sW,sX,sY,sZ,e7,e8,am,cZ,s0,s1,s2,Y int32
var s3,s4,s5,jr,s6,s7,s8,s9,js,ta,tb,tc,td,te,e9,c0 int32
var tf,tg,th,c1,jt,ju,ti,tj,tk,fa,aw,c2,tl,tm,tn,Z int32
var to,tp,tq,jv,tr,ts,tt,tu,jw,tv,tw,tx,fb,ty,tz,tA int32
var fc,c3,tB,tC,tD,c4,jx,jy,tE,tF,tG,jz,jA,tH,c5,tI int32
var tJ,w,fd,c6,tK,tL,tM,ax,jB,tN,tO,fe,jC,jD,tP,tQ int32
var tR,ff,c7,tS,tT,tU,c8,jE,jF,tV,tW,tX,tY,fg,fh,tZ int32
var t0,t1,jG,jH,t2,fi,c9,t3,t4,t5,da,jI,jJ,t6,t7,t8 int32
var jK,t9,ua,ub,uc,ud,ue,jL,uf,jM,ug,uh,ui,jN,uj,fj int32
var fk,db,uk,ul,um,dc,un,uo,up,jO,uq,ur,us,ut,fl,jP int32
var uu,fm,x,br,bs,fn,aK,dd,uv,uw,ux,aL,jQ,jR,fo,de int32
var aa,uy,jS,jT,jU,df,uz,jV,jW,jX,jY,uA,jZ,j0,j1,j2 int32
var q,fp,uB,uC,uD,uE,fq,j3,uF,fr,fs,uG,uH,uI,uJ,ft int32
var j4,uK,aZ,uL,uM,uN,j5,uO,dg,j6,uP,j7,t,dh,di,uQ int32
var fu,uR,j8,j9,ka,kb,uS,aM,uT,dj,fv,dk,uU,uV,uW,dl int32
var uX,uY,kc,dm,uZ,u0,u1,dn,u2,bV,do,u3,u4,u5,bW,u6 int32
var kd,ke,bt,dp,u7,kf,u8,u9,va,vb,kg,kh,vc,vd,dq,ki int32
var ve,vf,vg,kj,vh,fw,an,kk,fx,kl,aN,fy,fz,bX,dr,vi int32
var vj,vk,ds,a0,vl,aO,ay,vm,km,kn,ko,fA,fB,kp,vn,fC int32
var kq,fD,fE,fF,fG,kr,vo,fH,ks,vp,fI,kt,fJ,fK,fL,ku int32
var vq,vr,kv,kw,kx,ky,kz,vs,kA,bY,vt,fM,vu,vv,vw,vx int32
var fN,fO,vy,fP,vz,kB,vA,kC,vB,kD,bZ,fQ,dt,vC,vD,vE int32
var du,kE,vF,kF,kG,kH,vG,kI,ao,vH,kJ,ap,vI,vJ,kK,b0 int32
var dv,vK,vL,vM,dw,vN,kL,vO,kM,vP,vQ,vR,H,b1,kN,kO int32
var vS,b2,fR,vT,vU,vV,vW,fS,fT,vX,kP,fU,vY,fV,az,dx int32
var vZ,kQ,aq,kR,v0,fW,fX,kS,kT,bu,kU,b3,kV,kW,v1,kX int32
var kY,v2,v3,kZ,v4,v5,k0,v6,b4,fY,k1,v7,v8,v9,dy,fZ int32
var f0,dz,c,I,z,f1,wa,k2,wb,k3,A,wc,k4,k5,wd,dA int32
var we,wf,wg,bv,b5,wh,wi,wj,wk,wl,wm,k6,k7,wn,k8,wo int32
var f2,f3,wp,wq,dB,dC,f4,wr,ws,dD,dE,f5,wt,k9,a1,a2 int32
var aA,ab,dF,aB,dG,wu,wv,ww,r,la,f6,lb,lc,ld,wx,le int32
var wy,wz,wA,wB,wC,wD,wE,f7,f8,lf,wF,f9,wG,ga,gb,lg int32
var wH,lh,wI,li,wJ,lj,a3,a4,aP,y,bw,wK,b6,gc,gd,wL int32
var ge,gf,dH,wM,lk,ll,wN,wO,lm,ln,wP,dI,dJ,wQ,lo,lp int32
var wR,wS,lq,lr,wT,ls,wU,lt,lu,wV,lv,wW,aQ,lw,wX,lx int32
var ly,wY,gg,b7,b8,gh,lz,lA,wZ,gi,w0,gj,w1,gk,lB,lC int32
var lD,w2,lE,w3,w4,w5,lF,a5,aR,aS,aT,a6,J,w6,b9,gl int32
var gm,w7,gn,gp,dK,w8,lG,lH,w9,xa,lI,lJ,xb,dL,dM,xc int32
var lK,lL,xd,xe,lM,lN,xf,lO,xg,lP,lQ,xh,lR,xi,aU,xj int32
var xk,lS,xl,lT,gq,xm,lU,xn,bx,by,bz,a7,bA,gr,xo,lV int32
var lW,gs,dN,ca,dO,lX,xp,lY,lZ,xq,l1,xr,xs,gt,dP,l2 int32
var l3,gu,xt,xu,xv,B,v,gv,gw,xw,l4,xx,aC,xy,l5,l6 int32
var xz,dQ,xA,xB,xC,cb,a8,xD,l7,xE,xF,xG,xH,l8,xI,xJ int32
var dR,xK,xL,xM,l9,xN,xO,xP,gx,xQ,ma,j,k,cc,aD,K int32
var dS,xR,xS,xT,C,xU,xV,xW,mb,xX,xY,xZ,cd,x0,mc,dT int32
var ce,dU,x1,x2,x3,cf,x4,x5,x6,x7,md,x8,me,x9,ya,yb int32
var mf,yc,yd,ye,yf,yg,mg,bB,dV,yh,yi,yj,a9,yk,gy,yl int32
var gz,dW,ym,yn,yo,ba,yp,yq,yr,mh,ys,yt,yu,mi,mj,yv int32
var yw,yx,mk,yy,ml,yz,aE,aF,gA,yA,yB,mm,mn,mo,s,gB int32
var bb,bc,gC,yC,mp,gD,cg,dX,yD,yE,yF,aG,bC,bd,yG,ch int32
var dY,mq,yH,mr,yI,ms,mt,yJ,yK,yL,dZ,mu,d0,d1,mv,yM int32
var yN,yO,ci,d2,mw,yP,mx,yQ,my,mz,yR,yS,yT,d3,mA,yU int32
var d4,d5,mB,yV,yW,gE,gF,mC,mD,yX,yY,yZ,cj,mE,be,y0 int32
var mF,bD,d6,y1,y2,y3,aH,bE,d7,bf,y4,ck,d8,mG,y5,mH int32
var y6,mI,mJ,y7,y8,y9,d9,mK,ea,eb,mL,za,zb,zc,cl,ec int32
var mM,zd,mN,ze,mO,mP,zf,zg,zh,ed,mQ,zi,ee,ef,mR,zj int32
var zk,gG,gH,mS,mT,zl,zm,zn,cm,mU,bg,gI,gJ,gK,mV,mW int32
var mX,gL,mY,gM,eg,gN,gO,mZ,m0,m1,gP,m2,gQ,m3,m4,zo int32
var m5,m6,zp,m7,bF,zq,zr,zs,m8,zt,zu,zv,m9,zw,na,gR int32
var zx,nb,L,bh,cn,nc,bG,gS,zy,nd,gT,co,gU,eh,zz,zA int32
var zB,bH,zC,zD,zE,zF,zG,zH,zI,zJ,zK,zL,ne,nf,zM,ng int32
var N,O,P,Q,zN,zO,R,S,T,bi,ei,ej,zP,zQ,zR,zS int32
var zT,f,g,h,gV,cp,bj,bk,zU,ek,el,zV int32
_,_=pw,zq
l=0
nh=m.G0
ni=m.G4
if nh-ni<65536{goto b7
}
nj=m.G0
m.G0=nj-32
gW= *_i32(a,uint32(l0)+4)
if gW==0{goto b8
}
nn= *_i32(a,uint32(l0)+84)
if nn!=0{goto b9
}
bl=l0+84
nr=Fn19823(m,bl,gW,1)
a=m.M
ns=m.ExcPending
if ns!=0{goto a
}
if nr==0{goto ca
}
*_i32(a,uint32(l0)+80)=1
nt= *_i32(a,uint32(l0)+4)
gZ=Fn19828(m,nt)
a=m.M
nu=m.ExcPending
if nu!=0{goto a
}
nv= *_i32(a,uint32(l0)+20)
em= *_i32(a,uint32(nv)+36)
if em<=0{goto aQ
}
if gZ!=0{goto cb
}
cc:en=0
*_i32(a,uint32(l0)+96)=en
g2= *_i32(a,uint32(l0)+4)
if g2==en{goto cd
}
g3=g2
ce: *_i32(a,uint32(l0)+100)=66
*_i32(a,uint32(l0)+104)=g3
nC= *_i32(a,uint32(l0)+32)
nD=m.T0[nC].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
nE=m.ExcPending
if nE!=0{goto a
}
if nD==0{ek=en
goto O
}
aQ:g4= *_i32(a,uint32(l0)+136)
if g4==0{goto B
}
g5= *_i32(a,uint32(g4)+4)
if g5==0{goto cf
}
nF= *_i32(a,uint32(g5))
g6=nF
cg:if g6<=0{goto B
}
ac= *_i32(a,uint32(l0)+4)
bm= *_i32(a,uint32(l0)+136)
nG= *_i32(a,uint32(bm)+16)
Fn20024(m,nG)
a=m.M
nH=m.ExcPending
if nH!=0{goto a
}
*_i64(a,uint32(bm)+24)= -1
*_i64(a,uint32(bm)+12)=0
nI= *_i32(a,uint32(l0)+4)
eq=Fn19902(m,l0,nI,0)
a=m.M
nJ=m.ExcPending
if nJ!=0{goto a
}
if eq==0{goto ch
}
ci:nM= *_i32(a,uint32(bl))
nN=Fn19903(m,nM)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
if nN==0{goto cj
}
if 0<eq{goto ck
}
if eq<0{goto cl
}
hc=0
n4= *_i32(a,uint32(l0)+20)
n5= *_i32(a,uint32(n4)+20)
hd=Fn19831(m,hc,ac,hc,n5)
a=m.M
n6=m.ExcPending
if n6!=0{goto a
}
if hd!=0{goto cm
}
cn:hh=0
*_i32(a,uint32(l0)+96)=hh
if ac==hh{goto co
}
hi=ac
cp: *_i32(a,uint32(l0)+100)=65
*_i32(a,uint32(l0)+104)=hi
og= *_i32(a,uint32(l0)+32)
oh=m.T0[og].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
oi=m.ExcPending
if oi!=0{goto a
}
gV=l0
cp=oh
aR:if 0<cp{ek=cp
goto O
}
bj=gV
bk=cp
t:zU= *_i32(a,uint32(bj)+100)
if zU!=0{ek=bk
goto O
}
*_i32(a,uint32(bj)+100)=1
ek=bk
O:el=ek
P:zV=m.G0
m.G0=zV+32
return el
b7:base.Wasm_trap_unreachable()
for{}
b8:Fn17928(m)
a=m.M
nk=m.ExcPending
if nk!=0{goto a
}
Fn17929(m,9118514,353,9364467)
a=m.M
nl=m.ExcPending
if nl!=0{goto a
}
gX=0
Fn17930(m,11,105,gX,gX)
a=m.M
nm=m.ExcPending
if nm==0{*_i32(a,uint32(l0)+100)=69
el= -1
goto P
}
a:return 0
b9:Fn17928(m)
a=m.M
no=m.ExcPending
if no!=0{goto a
}
Fn17929(m,9118514,363,9364467)
a=m.M
np=m.ExcPending
if np!=0{goto a
}
gY=0
Fn17930(m,11,786689,gY,gY)
a=m.M
nq=m.ExcPending
if nq!=0{goto a
}
*_i32(a,uint32(l0)+100)=69
el= -1
goto P
ca: *_i32(a,uint32(l0)+100)=17
el= -1
goto P
cb:g0=5
if uint32(g0)<=uint32(em){goto cq
}
g1=em
cr:nw= *_i32(a,uint32(g1<<2)+uint32(_consts[35]))
nx=Fn18558(m,gZ)
a=m.M
ny=m.ExcPending
if ny!=0{goto a
}
if nw<=nx{goto aQ
}
goto cc
cq:g1=g0
goto cr
cd:eo= *_i32(a,uint32(bl))
cq=0
if eo==cq{ep=cq
goto aS
}
nz= *_i32(a,uint32(eo))
if nz<=cq{ep=cq
goto aS
}
nA= *_i32(a,uint32(eo)+4)
nB= *_i32(a,uint32(nA+0))
ep=nB
aS:g3=ep
goto ce
B:D=0
oj=m.G0
hj=16
E=oj-hj
m.G0=E
U=1
ok=m.G0
n=ok-hj
m.G0=n
p= *_i32(a,uint32(l0)+136)
hk= *_i32(a,uint32(l0)+84)
if hk==D{goto cs
}
ol= *_i32(a,uint32(hk))
hl=ol
ct:if hl!=1{av=l
goto h
}
om= *_i32(a,uint32(l0)+80)
if om!=1{av=l
goto h
}
hm= *_i32(a,uint32(l0)+8)
hn=0
ho=base.B2i32(hm!=hn)
if p==hn{goto Q
}
hp= *_i32(a,uint32(p)+20)
if hp&3!=0{goto Q
}
if hp&12==0{goto Q
}
ex=1
cu=ho
ey=1
aT:o=Fn19435(m)
a=m.M
oo=m.ExcPending
if oo!=0{goto a
}
if o!=0{goto cu
}
cv:if o==0{goto cw
}
if p==0{goto C
}
hs= *_i32(a,uint32(p)+4)
if hs==0{goto cx
}
os= *_i32(a,uint32(hs))
ht=os
cy:if ht<=0{goto C
}
hu= *_i32(a,uint32(p)+8)
if hu==0{goto C
}
ot=Fn19825(m,o,hu)
a=m.M
ou=m.ExcPending
if ou!=0{goto a
}
if ot!=0{goto C
}
Fn17928(m)
a=m.M
ov=m.ExcPending
if ov!=0{goto a
}
Fn17929(m,9118514,3781,8749490)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
hv=0
Fn17930(m,11,524299,hv,hv)
a=m.M
ox=m.ExcPending
if ox!=0{goto a
}
R: *_i32(a,uint32(l0)+100)=17
iq=l0
ir=D
is=U
it=l
iu=l
iv=n
iw=o
ix=E
cz:Fn19439(m,iw)
a=m.M
qR=m.ExcPending
if qR!=0{goto a
}
b=iq
X= -1
af=ir
ag=is
ah=it
ai=iu
aj=iv
e=ix
i:m.G0=aj+16
if X<=0{f=b
g=X
h=e
goto b
}
iy= *_i32(a,uint32(b)+84)
if iy==0{goto cA
}
qS= *_i32(a,uint32(iy))
bq=qS
cB:qT= *_i32(a,uint32(b)+124)
if qT==0{goto cC
}
cN=6
cO=ag
cD:ak=b+96
if bq<=0{goto S
}
eT= *_i32(a,uint32(b)+84)
cP=0
if eT==cP{al=cP
goto aU
}
qW= *_i32(a,uint32(eT))
if qW<=cP{al=cP
goto aU
}
qX= *_i32(a,uint32(eT)+4)
qY= *_i32(a,uint32(qX+0))
al=qY
aU:qZ= *_i32(a,uint32(b)+20)
q0=int32(*_u8(a,uint32(qZ)+20))
if q0&16!=0{goto aV
}
q1=int32(*_u8(a,uint32(al)+133))
if q1&2==0{goto aV
}
*_i32(a,uint32(b)+104)=al
*_i64(a,uint32(b)+96)=146028888064
iA=0
q2= *_i32(a,uint32(b)+32)
q3=m.T0[q2].(func(*base.Module,int32,int32)int32)(m,iA,b)
a=m.M
q4=m.ExcPending
if q4!=0{goto a
}
if q3==0{f=b
g=iA
h=e
goto b
}
aV:if cO==0{goto aW
}
q5=int32(*_u8(a,uint32(al)+133))
if q5&4==0{goto aW
}
*_i32(a,uint32(b)+104)=al
*_i64(a,uint32(b)+96)=171798691840
iB=0
q6= *_i32(a,uint32(b)+32)
q7=m.T0[q6].(func(*base.Module,int32,int32)int32)(m,iB,b)
a=m.M
q8=m.ExcPending
if q8!=0{goto a
}
if q7==0{f=b
g=iB
h=e
goto b
}
aW:q9=Fn19721(m,al)
a=m.M
ra=m.ExcPending
if ra!=0{goto a
}
rb= *_i32(a,uint32(b)+20)
rc=int32(*_u8(a,uint32(rb)+20))
if rc&32==0{goto aX
}
if uint32(q9)<2{goto aX
}
eU=0
*_i32(a,uint32(ak))=eU
if al==eU{goto cE
}
iC=al
cF: *_i32(a,uint32(b)+100)=79
*_i32(a,uint32(b)+104)=iC
rg= *_i32(a,uint32(b)+32)
rh=m.T0[rg].(func(*base.Module,int32,int32)int32)(m,0,b)
a=m.M
ri=m.ExcPending
if ri!=0{goto a
}
if rh==0{f=b
g=eU
h=e
goto b
}
aX:iD=1
iE=bq-iD
d=al
i=0
eX=af
cR=ah
bU=ai
aY:if bq==iD{goto l
}
eY=Fn19828(m,d)
a=m.M
rj=m.ExcPending
if rj!=0{goto a
}
if eY!=0{goto cG
}
cH: *_i32(a,uint32(ak))=i
if d==0{goto cI
}
iF=d
cJ: *_i32(a,uint32(b)+100)=1
*_i32(a,uint32(b)+104)=iF
iG=0
rq= *_i32(a,uint32(b)+32)
rr=m.T0[rq].(func(*base.Module,int32,int32)int32)(m,iG,b)
a=m.M
rs=m.ExcPending
if rs!=0{goto a
}
if rr!=0{goto D
}
f=b
g=iG
h=e
b:m.G0=h+16
gV=f
cp=g
goto aR
cf:g6= -1
goto cg
ch:nK=int32(*_u8(a,uint32(bm)+20))
if nK&5!=0{goto B
}
nL= *_i32(a,uint32(bm)+24)
if 0<=nL{goto B
}
goto ci
cj:bj=l0
bk= -1
goto t
ck:g7=0
nP= *_i32(a,uint32(l0)+20)
nQ= *_i32(a,uint32(nP)+20)
g8=Fn19831(m,g7,ac,g7,nQ)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
if g8!=0{goto cK
}
cL:nY=int32(*_u8(a,uint32(bm)+32))
if nY&1!=0{goto aZ
}
nZ=Fn19904(m,l0)
a=m.M
n0=m.ExcPending
if n0!=0{goto a
}
if nZ!=0{goto aZ
}
bj=l0
bk=0
goto t
cK:g9=0
*_i32(a,uint32(l0)+96)=g9
if ac==g9{goto cM
}
ha=ac
cN: *_i32(a,uint32(l0)+100)=g8
*_i32(a,uint32(l0)+104)=ha
hb=0
nV= *_i32(a,uint32(l0)+32)
nW=m.T0[nV].(func(*base.Module,int32,int32)int32)(m,hb,l0)
a=m.M
nX=m.ExcPending
if nX!=0{goto a
}
if nW==0{bj=l0
bk=hb
goto t
}
goto cL
cM:er= *_i32(a,uint32(bl))
cr=0
if er==cr{es=cr
goto a0
}
nS= *_i32(a,uint32(er))
if nS<=cr{es=cr
goto a0
}
nT= *_i32(a,uint32(er)+4)
nU= *_i32(a,uint32(nT+0))
es=nU
a0:ha=es
goto cN
aZ: *_i32(a,uint32(l0)+104)=ac
*_i32(a,uint32(l0)+96)=0
n1= *_i32(a,uint32(l0)+32)
n2=m.T0[n1].(func(*base.Module,int32,int32)int32)(m,1,l0)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
gV=l0
cp=n2
goto aR
cl: *_i32(a,uint32(l0)+104)=ac
*_i64(a,uint32(l0)+96)=73014444032
bj=l0
bk= -1
goto t
cm:he=0
*_i32(a,uint32(l0)+96)=he
if ac==he{goto cO
}
hf=ac
cP: *_i32(a,uint32(l0)+100)=hd
*_i32(a,uint32(l0)+104)=hf
hg=0
oa= *_i32(a,uint32(l0)+32)
ob=m.T0[oa].(func(*base.Module,int32,int32)int32)(m,hg,l0)
a=m.M
oc=m.ExcPending
if oc!=0{goto a
}
if ob==0{bj=l0
bk=hg
goto t
}
goto cn
cO:et= *_i32(a,uint32(bl))
cs=0
if et==cs{eu=cs
goto a1
}
n7= *_i32(a,uint32(et))
if n7<=cs{eu=cs
goto a1
}
n8= *_i32(a,uint32(et)+4)
n9= *_i32(a,uint32(n8+0))
eu=n9
a1:hf=eu
goto cP
co:ev= *_i32(a,uint32(bl))
ct=0
if ev==ct{ew=ct
goto a2
}
od= *_i32(a,uint32(ev))
if od<=ct{ew=ct
goto a2
}
oe= *_i32(a,uint32(ev)+4)
of= *_i32(a,uint32(oe+0))
ew=of
a2:hi=ew
goto cp
h:Fn17928(m)
a=m.M
qO=m.ExcPending
if qO!=0{goto a
}
Fn17929(m,9118514,4063,8749490)
a=m.M
qP=m.ExcPending
if qP!=0{goto a
}
ip=0
Fn17930(m,11,786691,ip,ip)
a=m.M
qQ=m.ExcPending
if qQ!=0{goto a
}
*_i32(a,uint32(l0)+100)=1
iq=l0
ir=D
is=U
it=l
iu=l
iv=n
iw=av
ix=E
goto cz
cs:hl= -1
goto ct
Q:if hm!=0{goto cQ
}
cR:ex=0
cu=ho|2
ey=1
goto aT
cS:ex=0
cu=1
ey=int32(uint32(hq&1048576)>>20)
goto aT
cQ:on= *_i32(a,uint32(l0)+20)
hq= *_i32(a,uint32(on)+20)
if hq&32768==0{goto cS
}
goto cR
cu: *_i32(a,uint32(o)+24)=12254
goto cv
cw:Fn17928(m)
a=m.M
op=m.ExcPending
if op!=0{goto a
}
Fn17929(m,9118514,3771,8749490)
a=m.M
oq=m.ExcPending
if oq!=0{goto a
}
hr=0
Fn17930(m,11,524303,hr,hr)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
goto R
C:oy= *_i32(a,uint32(l0)+8)
oz=Fn19825(m,o,oy)
a=m.M
oA=m.ExcPending
if oA!=0{goto a
}
if oz==0{goto cT
}
hx= *_i32(a,uint32(l0)+20)
hy= *_i32(a,uint32(hx)+32)
if 1073741824<=hy{goto cU
}
hA=hy
cV:bI=hA+1
if cu==0{goto cW
}
aV=3
F=cu
u=0
T:hB=0
*_i32(a,uint32(n)+12)=hB
hC= *_i32(a,uint32(l0)+84)
if hC==hB{goto cX
}
oF= *_i32(a,uint32(hC))
aW=oF
cY:cv=aW-1
*_i32(a,uint32(l0)+96)=cv
if F&2==0{cz=aV
G=F
ae=u
goto a3
}
ez= *_i32(a,uint32(l0)+84)
hD=F&4
if hD!=0{goto cZ
}
hE=aW
c0:eA=hE-1
cw=0
if ez==cw{ar=cw
goto U
}
if eA<0{ar=cw
goto U
}
oG= *_i32(a,uint32(ez))
if oG<=eA{ar=cw
goto U
}
oH= *_i32(a,uint32(ez)+4)
oI= *_i32(a,uint32(oH+eA<<2))
ar=oI
U:if bI<aW{ad=aV
as=F
goto V
}
oJ= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=0
oK= *_i32(a,uint32(l0)+36)
hF=m.T0[oK].(func(*base.Module,int32,int32,int32)int32)(m,n+12,l0,ar)
a=m.M
oL=m.ExcPending
if oL!=0{goto a
}
*_i32(a,uint32(l0)+84)=oJ
if hF<0{goto c1
}
if hF==0{ad=aV
as=F
goto V
}
oM=Fn19828(m,ar)
a=m.M
oN=m.ExcPending
if oN!=0{goto a
}
if oM==0{goto c2
}
oR=Fn19715(m,ar)
a=m.M
oS=m.ExcPending
if oS!=0{goto a
}
if oR==0{goto a4
}
oT= *_i32(a,uint32(ar)+132)
hH=int32(uint32(oT)>>13)&1
if hD!=0{goto c3
}
if hH!=0{goto c4
}
bJ=F
bK=aW
E:o8= *_i32(a,uint32(l0)+84)
o9= *_i32(a,uint32(n)+12)
pa=Fn19448(m,o8,o9)
a=m.M
pb=m.ExcPending
if pb!=0{goto a
}
cy= *_i32(a,uint32(n)+12)
if pa==0{goto c5
}
pg=Fn19828(m,cy)
a=m.M
ph=m.ExcPending
if ph!=0{goto a
}
if pg==0{goto c6
}
pl=Fn19715(m,cy)
a=m.M
pm=m.ExcPending
if pm!=0{goto a
}
if pl==0{av=o
goto h
}
pn=int32(*_u8(a,uint32(cy)+133))
eE=bK
hR=bJ
hS=int32(uint32(pn&32)>>5)
c7:py= *_i32(a,uint32(l0)+80)
if eE<py{av=o
goto h
}
hT=Fn19932(m,l0,eE)
a=m.M
pz=m.ExcPending
if pz!=0{goto a
}
if hT!=3{V=hT
goto j
}
hU=hR& -2
hV=3
if hS==0{at=hV
au=hU
aI=u
goto m
}
ad=hV
as=hU
V:if as&1!=0{cz=ad
G=as
ae=u
goto a3
}
if as&4!=0{goto c8
}
if ey!=0{V=ad
goto j
}
hW= *_i32(a,uint32(l0)+80)
if hW<2{V=ad
goto j
}
cz=ad
G=as|4
ae=hW-1
a3:if G&1==0{at=cz
au=G
aI=ae
goto m
}
hX= *_i32(a,uint32(l0)+84)
if hX==0{goto c9
}
pA= *_i32(a,uint32(hX))
bL=pA
da:pB= *_i32(a,uint32(l0)+80)
if bL!=pB{av=o
goto h
}
eF= *_i32(a,uint32(l0)+84)
eG=bL-1
cA=0
if eF==cA{aX=cA
goto W
}
if eG<0{aX=cA
goto W
}
pC= *_i32(a,uint32(eF))
if pC<=eG{aX=cA
goto W
}
pD= *_i32(a,uint32(eF)+4)
pE= *_i32(a,uint32(pD+eG<<2))
aX=pE
W:pF=Fn19828(m,aX)
a=m.M
pG=m.ExcPending
if pG!=0{goto a
}
if pF==0{goto db
}
pK=Fn19715(m,aX)
a=m.M
pL=m.ExcPending
if pL!=0{goto a
}
if pK==0{goto a5
}
pM=int32(*_u8(a,uint32(aX)+133))
if pM&32!=0{goto X
}
if bI<bL{goto X
}
dc:eH=Fn19908(m,l0,1,o,aX)
a=m.M
pN=m.ExcPending
if pN!=0{goto a
}
*_i32(a,uint32(n)+12)=eH
if eH!=0{goto dd
}
X:hZ=G& -2
if ex!=0{goto de
}
h0=hZ|2
df:at=cz
au=h0
aI=ae
m:if au!=0{aV=at
F=au
u=aI
goto T
}
V=at
j:Fn19439(m,o)
a=m.M
p0=m.ExcPending
if p0!=0{goto a
}
if V<0{b=l0
X=V
af=D
ag=U
ah=l
ai=l
aj=n
e=E
goto i
}
bQ=V
dg:ib= *_i32(a,uint32(l0)+84)
if ib==0{goto dh
}
p1= *_i32(a,uint32(ib))
W=p1
di:if bI<W{cJ=bQ
goto a6
}
if p==0{cI=bQ
goto a7
}
if bQ!=3{cI=bQ
goto a7
}
p2=int32(*_u8(a,uint32(p)+20))
if p2&4==0{goto dj
}
bR=0
bo= *_i32(a,uint32(l0)+136)
eJ= *_i32(a,uint32(l0)+84)
p3= *_i32(a,uint32(l0)+80)
cE=p3-1
if eJ==bR{cF=bR
goto Y
}
if cE<0{cF=bR
goto Y
}
p4= *_i32(a,uint32(eJ))
if p4<=cE{cF=bR
goto Y
}
p5= *_i32(a,uint32(eJ)+4)
p6= *_i32(a,uint32(p5+cE<<2))
cF=p6
Y:ic=3
id= *_i32(a,uint32(bo)+4)
if id==0{goto dk
}
p7= *_i32(a,uint32(id))
eK=p7
dl:if eK<=0{cH=ic
goto Z
}
bS=bR
dm:eL= *_i32(a,uint32(bo)+4)
cG=0
if eL==cG{aJ=cG
goto aa
}
if bS<0{aJ=cG
goto aa
}
p8= *_i32(a,uint32(eL))
if p8<=bS{aJ=cG
goto aa
}
p9= *_i32(a,uint32(eL)+4)
qa= *_i32(a,uint32(p9+bS<<2))
aJ=qa
aa:qb=int32(*_u8(a,uint32(aJ)))
if qb!=2{goto F
}
qc=int32(*_u8(a,uint32(aJ)+1))
if qc!=1{goto F
}
qd=int32(*_u8(a,uint32(aJ)+2))
if qd!=0{goto F
}
qe= *_i32(a,uint32(aJ)+12)
qf=Fn19953(m,cF,qe)
a=m.M
qg=m.ExcPending
if qg!=0{goto a
}
if qf<=0{goto F
}
qh= *_i32(a,uint32(bo)+16)
Fn20024(m,qh)
a=m.M
qi=m.ExcPending
if qi!=0{goto a
}
eM=1
*_i32(a,uint32(l0)+140)=eM
ie=0
*_i32(a,uint32(bo)+16)=ie
*_i32(a,uint32(bo)+24)=cE
*_i32(a,uint32(bo)+12)=aJ
ig= *_i32(a,uint32(l0)+84)
if ig==ie{goto dn
}
qj= *_i32(a,uint32(ig))
eN=qj
do:qk= *_i32(a,uint32(l0)+80)
if eN<=qk{cH=eM
goto Z
}
ih=eN
dp:bp= *_i32(a,uint32(l0)+84)
eO=0
if bp==eO{eQ=eO
goto a8
}
eP= *_i32(a,uint32(bp))
if eP==0{eQ=eO
goto a8
}
ii=eP-1
*_i32(a,uint32(bp))=ii
ql= *_i32(a,uint32(bp)+8)
*_i32(a,uint32(bp)+8)=base.B2i32(ql!=0)|base.B2i32(eP<3)
qm= *_i32(a,uint32(bp)+4)
qn= *_i32(a,uint32(qm+ii<<2))
eQ=qn
a8:Fn20024(m,eQ)
a=m.M
qo=m.ExcPending
if qo!=0{goto a
}
ij=ih-1
qp= *_i32(a,uint32(l0)+80)
if qp<ij{ih=ij
goto dp
}
cH=eM
Z:cI=cH
a7:if cI!=3{cJ=cI
goto a6
}
dj:qq= *_i32(a,uint32(l0)+80)
if W!=qq{goto dq
}
qr=Fn19932(m,l0,W)
a=m.M
qs=m.ExcPending
if qs!=0{goto a
}
cJ=qr
a6:switch cJ-1{case 0:b=l0
X=cJ
af=D
ag=U
ah=l
ai=l
aj=n
e=E
goto i
case 1:goto dr
default:}
dq:cK= *_i32(a,uint32(l0)+100)
if uint32(cK)<=14{goto ds
}
dt:qt=Fn19911(m,l0,W-1,cK)
a=m.M
qu=m.ExcPending
if qu!=0{goto a
}
b=l0
X=qt
af=D
ag=U
ah=l
ai=l
aj=n
e=E
goto i
cx:ht= -1
goto cy
cT:Fn17928(m)
a=m.M
oB=m.ExcPending
if oB!=0{goto a
}
Fn17929(m,9118514,3791,8749490)
a=m.M
oC=m.ExcPending
if oC!=0{goto a
}
hw=0
Fn17930(m,11,524299,hw,hw)
a=m.M
oD=m.ExcPending
if oD!=0{goto a
}
goto R
cU:hz=1073741823
*_i32(a,uint32(hx)+32)=hz
hA=hz
goto cV
a4:qM= *_i32(a,uint32(n)+12)
Fn20024(m,qM)
a=m.M
qN=m.ExcPending
if qN!=0{goto a
}
av=o
goto h
cW:Fn19439(m,o)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
bQ=3
goto dg
cX:aW= -1
goto cY
cZ:hE=u
goto c0
c1: *_i32(a,uint32(l0)+100)=70
V= -1
goto j
c2:Fn17928(m)
a=m.M
oO=m.ExcPending
if oO!=0{goto a
}
Fn17929(m,9118514,107,9056806)
a=m.M
oP=m.ExcPending
if oP!=0{goto a
}
hG=0
Fn17930(m,11,108,hG,hG)
a=m.M
oQ=m.ExcPending
if oQ!=0{goto a
}
goto a4
c4:po= *_i32(a,uint32(n)+12)
pp=Fn19822(m,ar,po)
a=m.M
pq=m.ExcPending
if pq!=0{goto a
}
if pp!=0{goto du
}
Fn20024(m,ar)
a=m.M
pt=m.ExcPending
if pt!=0{goto a
}
*_i32(a,uint32(l0)+80)=cv
pu= *_i32(a,uint32(l0)+84)
pv= *_i32(a,uint32(n)+12)
pw=Fn19454(m,pu,cv,pv)
a=m.M
px=m.ExcPending
if px!=0{goto a
}
eE=cv
hR=F
hS=1
goto c7
c3:if u<=0{goto a9
}
if aW<=u{goto a9
}
if hH==0{goto dv
}
a9:oU= *_i32(a,uint32(n)+12)
Fn20024(m,oU)
a=m.M
oV=m.ExcPending
if oV!=0{goto a
}
av=o
goto h
dv:cx=F& -5
hI=aW
dw:bn= *_i32(a,uint32(l0)+84)
eB=0
if bn==eB{eD=eB
goto ba
}
eC= *_i32(a,uint32(bn))
if eC==0{eD=eB
goto ba
}
hJ=eC-1
*_i32(a,uint32(bn))=hJ
oW= *_i32(a,uint32(bn)+8)
*_i32(a,uint32(bn)+8)=base.B2i32(oW!=0)|base.B2i32(eC<3)
oX= *_i32(a,uint32(bn)+4)
oY= *_i32(a,uint32(oX+hJ<<2))
eD=oY
ba:Fn20024(m,eD)
a=m.M
oZ=m.ExcPending
if oZ!=0{goto a
}
hK=hI-1
if uint32(u)<uint32(hK){hI=hK
goto dw
}
*_i32(a,uint32(l0)+80)=u
if p==0{bJ=cx
bK=u
goto E
}
hL= *_i32(a,uint32(p)+4)
if hL==0{goto dx
}
o0= *_i32(a,uint32(hL))
hM=o0
dy:if hM<=0{goto bb
}
o1= *_i32(a,uint32(p)+24)
o2= *_i32(a,uint32(l0)+80)
if o1<o2{goto bb
}
*_i32(a,uint32(p)+24)= -1
o3= *_i32(a,uint32(p)+16)
Fn20024(m,o3)
a=m.M
o4=m.ExcPending
if o4!=0{goto a
}
*_i32(a,uint32(p)+16)=0
bb:hN= *_i32(a,uint32(p)+4)
if hN==0{goto dz
}
o5= *_i32(a,uint32(hN))
hO=o5
dA:if hO<=0{bJ=cx
bK=u
goto E
}
o6= *_i32(a,uint32(p)+28)
o7= *_i32(a,uint32(l0)+80)
if o6<o7{bJ=cx
bK=u
goto E
}
*_i32(a,uint32(p)+28)= -1
bJ=cx
bK=u
goto E
dx:hM= -1
goto dy
dz:hO= -1
goto dA
c5:Fn20024(m,cy)
a=m.M
pc=m.ExcPending
if pc!=0{goto a
}
Fn17928(m)
a=m.M
pd=m.ExcPending
if pd!=0{goto a
}
Fn17929(m,9118514,3903,8749490)
a=m.M
pe=m.ExcPending
if pe!=0{goto a
}
hP=0
Fn17930(m,11,524303,hP,hP)
a=m.M
pf=m.ExcPending
if pf!=0{goto a
}
goto R
c6:Fn17928(m)
a=m.M
pi=m.ExcPending
if pi!=0{goto a
}
Fn17929(m,9118514,107,9056806)
a=m.M
pj=m.ExcPending
if pj!=0{goto a
}
hQ=0
Fn17930(m,11,108,hQ,hQ)
a=m.M
pk=m.ExcPending
if pk!=0{goto a
}
av=o
goto h
du:pr= *_i32(a,uint32(n)+12)
Fn20024(m,pr)
a=m.M
ps=m.ExcPending
if ps!=0{goto a
}
ad=aV
as=F
goto V
c8:if u<=1{V=ad
goto j
}
if as!=0{aV=ad
F=as
u=u-1
goto T
}
V=ad
goto j
c9:bL= -1
goto da
dd:h1=0
if o==h1{goto ab
}
bM= *_i32(a,uint32(o))
if bM<=0{goto ab
}
pO= *_i32(a,uint32(o)+4)
bN=pO
cB=bM<<2-4
cC=h1
dB:pP= *_i32(a,uint32(bN))
if eH==pP{goto dC
}
h5=4
h6=cC+1
if bM!=h6{bN=bN+h5
cB=cB-h5
cC=h6
goto dB
}
ab:pR= *_i32(a,uint32(l0)+84)
pS= *_i32(a,uint32(n)+12)
pT=Fn19824(m,pR,pS,1)
a=m.M
pU=m.ExcPending
if pU!=0{goto a
}
if pT==0{av=o
goto h
}
aY= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+80)=aY+1
bO=3
h7= *_i32(a,uint32(l0)+136)
if h7==0{at=bO
au=G
aI=ae
goto m
}
if aY==0{at=bO
au=G
aI=ae
goto m
}
pV= *_i32(a,uint32(h7)+20)
if pV&5==0{at=bO
au=G
aI=ae
goto m
}
eI= *_i32(a,uint32(l0)+84)
cD=0
if eI==cD{bP=cD
goto ac
}
if aY<0{bP=cD
goto ac
}
pW= *_i32(a,uint32(eI))
if pW<=aY{bP=cD
goto ac
}
pX= *_i32(a,uint32(eI)+4)
pY= *_i32(a,uint32(pX+aY<<2))
bP=pY
ac:if bP==0{at=bO
au=G
aI=ae
goto m
}
h8=Fn19902(m,l0,bP,aY)
a=m.M
pZ=m.ExcPending
if pZ!=0{goto a
}
if h8<0{goto dD
}
if h8==0{at=bO
au=G
aI=ae
goto m
}
ia=1
*_i32(a,uint32(l0)+80)=aY-ia
V=ia
goto j
a5:if bI<bL{goto X
}
goto dc
db:Fn17928(m)
a=m.M
pH=m.ExcPending
if pH!=0{goto a
}
Fn17929(m,9118514,107,9056806)
a=m.M
pI=m.ExcPending
if pI!=0{goto a
}
hY=0
Fn17930(m,11,108,hY,hY)
a=m.M
pJ=m.ExcPending
if pJ!=0{goto a
}
goto a5
de:h0=hZ
goto df
dC:if cC!=bM-1{goto dE
}
h3=bM
h4=cC
dF: *_i32(a,uint32(o))=h4
pQ= *_i32(a,uint32(o)+8)
*_i32(a,uint32(o)+8)=base.B2i32(pQ!=0)|base.B2i32(h3<3)
goto ab
dE:if cB!=0{goto dG
}
dH:h2= *_i32(a,uint32(o))
h3=h2
h4=h2-1
goto dF
dG:base.MemoryCopy(m,bN,bN+4,cB)
goto dH
dD:h9= -1
if G!=0{aV=h9
F=G
u=ae
goto T
}
V=h9
goto j
dh:W= -1
goto di
dk:eK= -1
goto dl
dI:cH=ic
goto Z
F:ik=bS+1
if eK!=ik{bS=ik
goto dm
}
goto dI
dn:eN= -1
goto do
dr:b=l0
X=0
af=D
ag=U
ah=l
ai=l
aj=n
e=E
goto i
dJ:if bI<W{goto dK
}
dL:if p==0{goto ad
}
il= *_i32(a,uint32(p)+4)
if il==0{goto dM
}
qx= *_i32(a,uint32(il))
im=qx
dN:if im<=0{goto ad
}
qy=int32(*_u8(a,uint32(p)+20))
if qy&3!=0{goto dO
}
dP:qA=Fn19911(m,l0,W-1,65)
a=m.M
qB=m.ExcPending
if qB!=0{goto a
}
if qA==0{b=l0
X=eR
af=D
ag=U
ah=l
ai=l
aj=n
e=E
goto i
}
ad:eS= *_i32(a,uint32(l0)+84)
bT=W-1
cL=0
if eS==cL{cM=cL
goto ae
}
if bT<0{cM=cL
goto ae
}
qC= *_i32(a,uint32(eS))
if qC<=bT{cM=cL
goto ae
}
qD= *_i32(a,uint32(eS)+4)
qE= *_i32(a,uint32(qD+bT<<2))
cM=qE
ae:qF=Fn19899(m,cM)
a=m.M
qG=m.ExcPending
if qG!=0{goto a
}
if 0<qF{goto dQ
}
qJ= *_i32(a,uint32(l0)+80)
if qJ<W{goto dR
}
io=20
dS:qK=Fn19911(m,l0,bT,io)
a=m.M
qL=m.ExcPending
if qL!=0{goto a
}
b=l0
X=qK
af=D
ag=U
ah=l
ai=l
aj=n
e=E
goto i
ds:eR=0
if int32(1)<<(uint(cK)%32)&26112!=0{b=l0
X=eR
af=D
ag=U
ah=l
ai=l
aj=n
e=E
goto i
}
if cK==0{goto dJ
}
goto dt
dK:qv=Fn19911(m,l0,W-1,22)
a=m.M
qw=m.ExcPending
if qw!=0{goto a
}
if qv==0{b=l0
X=eR
af=D
ag=U
ah=l
ai=l
aj=n
e=E
goto i
}
goto dL
dM:im= -1
goto dN
dO:qz= *_i32(a,uint32(p)+28)
if qz<0{goto ad
}
goto dP
dQ:if W==1{goto dT
}
in=19
dU:qH=Fn19911(m,l0,bT,in)
a=m.M
qI=m.ExcPending
if qI!=0{goto a
}
b=l0
X=qH
af=D
ag=U
ah=l
ai=l
aj=n
e=E
goto i
dT:in=18
goto dU
dR:io=2
goto dS
cA:bq= -1
goto cB
cC:iz= *_i32(a,uint32(b)+20)
qU=int32(*_u8(a,uint32(iz)+20))
qV= *_i32(a,uint32(iz)+24)
cN=qV
cO=base.B2i32(qU&64==0)
goto cD
S:jA= *_i32(a,uint32(b)+84)
if jA==0{goto dV
}
tH= *_i32(a,uint32(jA))
c5=tH
dW:tI= *_i32(a,uint32(b)+20)
tJ= *_i32(a,uint32(tI)+36)
if tJ<=0{goto bc
}
if c5<=0{goto bc
}
w=0
dX:fd= *_i32(a,uint32(b)+84)
c6=0
if fd==c6{ax=c6
goto af
}
if w<0{ax=c6
goto af
}
tK= *_i32(a,uint32(fd))
if tK<=w{ax=c6
goto af
}
tL= *_i32(a,uint32(fd)+4)
tM= *_i32(a,uint32(tL+w<<2))
ax=tM
af:if w==0{goto ag
}
jB=Fn19828(m,ax)
a=m.M
tN=m.ExcPending
if tN!=0{goto a
}
tO= *_i32(a,uint32(b)+20)
fe= *_i32(a,uint32(tO)+36)
if fe<=0{goto ag
}
if jB!=0{goto dY
}
dZ: *_i32(a,uint32(ak))=w
if ax==0{goto d0
}
jE=ax
d1: *_i32(a,uint32(b)+100)=67
*_i32(a,uint32(b)+104)=jE
jF=0
tV= *_i32(a,uint32(b)+32)
tW=m.T0[tV].(func(*base.Module,int32,int32)int32)(m,jF,b)
a=m.M
tX=m.ExcPending
if tX!=0{goto a
}
if tW==0{f=b
g=jF
h=e
goto b
}
ag:if c5-1<=w{goto ah
}
*_i32(a,uint32(e)+12)= -1
tY= *_i32(a,uint32(b)+20)
fg= *_i32(a,uint32(tY)+36)
if fg<=0{goto ah
}
fh=0
tZ=Fn19873(m,ax,fh,fh,e+12,fh)
a=m.M
t0=m.ExcPending
if t0!=0{goto a
}
if tZ!=0{goto d2
}
d3: *_i32(a,uint32(ak))=w
if ax==0{goto d4
}
jI=ax
d5: *_i32(a,uint32(b)+100)=68
*_i32(a,uint32(b)+104)=jI
jJ=0
t6= *_i32(a,uint32(b)+32)
t7=m.T0[t6].(func(*base.Module,int32,int32)int32)(m,jJ,b)
a=m.M
t8=m.ExcPending
if t8!=0{goto a
}
if t7==0{f=b
g=jJ
h=e
goto b
}
ah:jK=w+1
if c5!=jK{w=jK
goto dX
}
bc:t9=Fn19904(m,b)
a=m.M
ua=m.ExcPending
if ua!=0{goto a
}
if t9==0{goto d6
}
ub= *_i32(a,uint32(b)+84)
uc=Fn19903(m,ub)
a=m.M
ud=m.ExcPending
if ud!=0{goto a
}
if uc==0{goto d7
}
ue= *_i32(a,uint32(b)+44)
jL=m.T0[ue].(func(*base.Module,int32)int32)(m,b)
a=m.M
uf=m.ExcPending
if uf!=0{goto a
}
if jL<=0{f=b
g=jL
h=e
goto b
}
jM=0
ug= *_i32(a,uint32(b)+84)
uh= *_i32(a,uint32(b)+20)
ui= *_i32(a,uint32(uh)+20)
jN=Fn19831(m,ak,jM,ug,ui)
a=m.M
uj=m.ExcPending
if uj!=0{goto a
}
if jN!=0{goto d8
}
d9:jO= *_i32(a,uint32(b)+28)
if jO!=0{goto ea
}
us=Fn19928(m,b)
a=m.M
ut=m.ExcPending
if ut!=0{goto a
}
fl=us
eb:if fl<=0{f=b
g=fl
h=e
goto b
}
jP= *_i32(a,uint32(b)+84)
if jP==0{goto ec
}
uu= *_i32(a,uint32(jP))
fm=uu
ed:if 0<fm{goto ee
}
c=b
I=e
ef:z=0
f1= *_i32(a,uint32(c)+84)
if f1==z{goto bd
}
if f1==0{goto eg
}
wa= *_i32(a,uint32(f1))
k2=wa
eh:if k2==0{goto bd
}
wb= *_i32(a,uint32(c)+32)
if wb!=0{goto ei
}
bd: *_i32(a,uint32(c)+100)=1
gv=0
ej:if gv<=0{f=c
g=gv
h=I
goto b
}
gw= *_i32(a,uint32(c)+84)
if gw==0{goto be
}
if gw==0{goto ek
}
xw= *_i32(a,uint32(gw))
l4=xw
el:if l4==0{goto be
}
xx= *_i32(a,uint32(c)+32)
if xx!=0{goto em
}
be: *_i32(a,uint32(c)+100)=1
bi=c
ei=I
ej=0
en:if ej<=0{f=bi
g=ej
h=ei
goto b
}
zP= *_i32(a,uint32(bi)+20)
zQ=int32(*_u8(a,uint32(zP)+20))
if zQ&128==0{f=bi
g=ej
h=ei
goto b
}
zR= *_i32(a,uint32(bi)+60)
zS=m.T0[zR].(func(*base.Module,int32)int32)(m,bi)
a=m.M
zT=m.ExcPending
if zT!=0{goto a
}
f=bi
g=zS
h=ei
goto b
cE:eV= *_i32(a,uint32(b)+84)
cQ=0
if eV==cQ{eW=cQ
goto bf
}
rd= *_i32(a,uint32(eV))
if rd<=cQ{eW=cQ
goto bf
}
re= *_i32(a,uint32(eV)+4)
rf= *_i32(a,uint32(re+0))
eW=rf
bf:iC=eW
goto cF
l:if cN<=0{goto G
}
sD= *_i32(a,uint32(b)+80)
if i<sD{goto bg
}
jj= *_i32(a,uint32(b)+20)
sE= *_i32(a,uint32(jj)+24)
if cN!=sE{goto bg
}
sF= *_i32(a,uint32(jj)+28)
sG=Fn19880(m,d,sF,4)
a=m.M
sH=m.ExcPending
if sH!=0{goto a
}
switch sG-1{case 0:goto G
case 1:goto bh
default:}
bg:sI=Fn19714(m,d,cN,eX)
a=m.M
sJ=m.ExcPending
if sJ!=0{goto a
}
switch sI{case 0:goto bh
case 1:goto G
default:}
sK= *_i32(a,uint32(b)+20)
sL=int32(*_u8(a,uint32(sK)+20))
if sL&32==0{goto G
}
bh: *_i32(a,uint32(ak))=i
if d==0{goto eo
}
jk=d
ep: *_i32(a,uint32(b)+100)=26
*_i32(a,uint32(b)+104)=jk
jl=0
sP= *_i32(a,uint32(b)+32)
sQ=m.T0[sP].(func(*base.Module,int32,int32)int32)(m,jl,b)
a=m.M
sR=m.ExcPending
if sR!=0{goto a
}
if sQ==0{f=b
g=jl
h=e
goto b
}
G:if 2<=uint32(i){goto eq
}
if i!=0{goto H
}
sV= *_i32(a,uint32(d)+132)
jp=sV
e5=bU
er:if jp&1024!=0{goto es
}
if i==iE{goto S
}
fa= *_i32(a,uint32(b)+84)
aw=i+1
c2=0
if fa==c2{Z=c2
goto ai
}
if aw<0{Z=c2
goto ai
}
tl= *_i32(a,uint32(fa))
if tl<=aw{Z=c2
goto ai
}
tm= *_i32(a,uint32(fa)+4)
tn= *_i32(a,uint32(tm+aw<<2))
Z=tn
ai:to= *_i32(a,uint32(b)+20)
tp=int32(*_u8(a,uint32(to)+20))
if tp&16!=0{goto bi
}
tq=int32(*_u8(a,uint32(Z)+133))
if tq&2==0{goto bi
}
*_i32(a,uint32(b)+104)=Z
*_i32(a,uint32(b)+96)=aw
*_i32(a,uint32(b)+100)=34
jv=0
tr= *_i32(a,uint32(b)+32)
ts=m.T0[tr].(func(*base.Module,int32,int32)int32)(m,jv,b)
a=m.M
tt=m.ExcPending
if tt!=0{goto a
}
if ts==0{f=b
g=jv
h=e
goto b
}
bi:if cO==0{goto bj
}
tu=int32(*_u8(a,uint32(Z)+133))
if tu&4==0{goto bj
}
*_i32(a,uint32(b)+104)=Z
*_i32(a,uint32(b)+96)=aw
*_i32(a,uint32(b)+100)=40
jw=0
tv= *_i32(a,uint32(b)+32)
tw=m.T0[tv].(func(*base.Module,int32,int32)int32)(m,jw,b)
a=m.M
tx=m.ExcPending
if tx!=0{goto a
}
if tw==0{f=b
g=jw
h=e
goto b
}
bj:fb=Fn19721(m,Z)
a=m.M
ty=m.ExcPending
if ty!=0{goto a
}
if fb==0{goto bk
}
if bq<=i+2{goto et
}
if fb==1{goto aj
}
bk: *_i32(a,uint32(ak))=aw
if Z==0{goto eu
}
jx=Z
ev: *_i32(a,uint32(b)+100)=79
*_i32(a,uint32(b)+104)=jx
jy=0
tE= *_i32(a,uint32(b)+32)
tF=m.T0[tE].(func(*base.Module,int32,int32)int32)(m,jy,b)
a=m.M
tG=m.ExcPending
if tG!=0{goto a
}
if tF==0{f=b
g=jy
h=e
goto b
}
aj:jz=1
d=Z
i=i+jz
eX=jz
bU=e5
goto aY
D:rA= *_i32(a,uint32(b)+20)
rB=int32(*_u8(a,uint32(rA)+20))
if rB&32==0{goto l
}
rC= *_i32(a,uint32(d)+124)
if rC== -1{goto bl
}
rD=int32(*_u8(a,uint32(d)+132))
if rD&16==0{goto ew
}
ex:rH=int32(*_u8(a,uint32(d)+136))
if rH&4!=0{goto bl
}
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=81
iK=0
rI= *_i32(a,uint32(b)+32)
rJ=m.T0[rI].(func(*base.Module,int32,int32)int32)(m,iK,b)
a=m.M
rK=m.ExcPending
if rK!=0{goto a
}
if rJ==0{f=b
g=iK
h=e
goto b
}
bl:iL= *_i32(a,uint32(d)+132)
if iL&16!=0{goto ey
}
rO=int32(*_u8(a,uint32(d)+136))
if rO&4==0{goto ak
}
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=82
iN=0
rP= *_i32(a,uint32(b)+32)
rQ=m.T0[rP].(func(*base.Module,int32,int32)int32)(m,iN,b)
a=m.M
rR=m.ExcPending
if rR!=0{goto a
}
if rQ==0{f=b
g=iN
h=e
goto b
}
ak:iO= *_i32(a,uint32(d)+28)
if iO==0{goto ez
}
rS= *_i32(a,uint32(iO))
iP=Fn19452(m,rS)
a=m.M
iQ=0
if iQ<iP{goto eA
}
iR=iQ
eB:iS=iR
eC:if iS==0{goto eD
}
eE:rW=int32(*_u8(a,uint32(d)+132))
if rW&16!=0{goto bm
}
rX=int32(*_u8(a,uint32(d)+136))
if rX&2!=0{goto bm
}
rY= *_i32(a,uint32(d)+164)
if rY!=0{goto bn
}
bm:iU= *_i32(a,uint32(d)+40)
if iU==0{goto eF
}
rZ= *_i32(a,uint32(iU))
iV=Fn19452(m,rZ)
a=m.M
iW=0
if iW<iV{goto eG
}
iX=iW
eH:iY=iX
eI:if iY!=0{goto bn
}
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=84
iZ=0
r0= *_i32(a,uint32(b)+32)
r1=m.T0[r0].(func(*base.Module,int32,int32)int32)(m,iZ,b)
a=m.M
r2=m.ExcPending
if r2!=0{goto a
}
if r1==0{f=b
g=iZ
h=e
goto b
}
bn:e1= *_i32(a,uint32(d)+164)
if e1==0{goto bo
}
if e1==0{goto eJ
}
r3= *_i32(a,uint32(e1))
i0=r3
eK:if 0<i0{goto bo
}
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=87
i1=0
r4= *_i32(a,uint32(b)+32)
r5=m.T0[r4].(func(*base.Module,int32,int32)int32)(m,i1,b)
a=m.M
r6=m.ExcPending
if r6!=0{goto a
}
if r5==0{f=b
g=i1
h=e
goto b
}
bo:i2=d+72
i3=d+20
r7= *_i32(a,uint32(i2))
r8= *_i32(a,uint32(i3))
i4=Fn19073(m,r7,r8)
a=m.M
if i4!=0{e2=i4
goto bp
}
i5=0
i6= *_i32(a,uint32(i2)+4)
i7= *_i32(a,uint32(i3)+4)
if i6|i7==i5{e2=i5
goto bp
}
r9=Fn17038(m,i6,i7)
a=m.M
e2=r9
bp:if e2!=0{goto eL
}
eM:sd=Fn19871(m,d)
a=m.M
se=m.ExcPending
if se!=0{goto a
}
if 2<=sd{goto eN
}
jg= *_i32(a,uint32(d)+56)
if jg==0{goto eO
}
sz= *_i32(a,uint32(jg))
jh=sz
eP:if jh<=0{goto l
}
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=93
ji=0
sA= *_i32(a,uint32(b)+32)
sB=m.T0[sA].(func(*base.Module,int32,int32)int32)(m,ji,b)
a=m.M
sC=m.ExcPending
if sC!=0{goto a
}
if sB==0{f=b
g=ji
h=e
goto b
}
goto l
eQ:rt= *_i32(a,uint32(e)+8)
if rt==0{goto D
}
*_i32(a,uint32(ak))=i
if d==0{goto eR
}
iH=d
eS: *_i32(a,uint32(b)+100)=94
*_i32(a,uint32(b)+104)=iH
iI=0
rx= *_i32(a,uint32(b)+32)
ry=m.T0[rx].(func(*base.Module,int32,int32)int32)(m,iI,b)
a=m.M
rz=m.ExcPending
if rz!=0{goto a
}
if ry==0{f=b
g=iI
h=e
goto b
}
goto D
cG:rk= *_i32(a,uint32(eY))
if rk!=408{goto D
}
rl=Fn18602(m,eY,8501587,e+8)
a=m.M
rm=m.ExcPending
if rm!=0{goto a
}
if rl==1{goto eQ
}
goto cH
cI:eZ= *_i32(a,uint32(b)+84)
cS=0
if eZ==cS{cT=cS
goto al
}
if i<0{cT=cS
goto al
}
rn= *_i32(a,uint32(eZ))
if rn<=i{cT=cS
goto al
}
ro= *_i32(a,uint32(eZ)+4)
rp= *_i32(a,uint32(ro+i<<2))
cT=rp
al:iF=cT
goto cJ
eR:e0= *_i32(a,uint32(b)+84)
cU=0
if e0==cU{cV=cU
goto am
}
if i<0{cV=cU
goto am
}
ru= *_i32(a,uint32(e0))
if ru<=i{cV=cU
goto am
}
rv= *_i32(a,uint32(e0)+4)
rw= *_i32(a,uint32(rv+i<<2))
cV=rw
am:iH=cV
goto eS
ew: *_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=80
iJ=0
rE= *_i32(a,uint32(b)+32)
rF=m.T0[rE].(func(*base.Module,int32,int32)int32)(m,iJ,b)
a=m.M
rG=m.ExcPending
if rG!=0{goto a
}
if rF==0{f=b
g=iJ
h=e
goto b
}
goto ex
ey:if iL&2!=0{goto ak
}
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=92
iM=0
rL= *_i32(a,uint32(b)+32)
rM=m.T0[rL].(func(*base.Module,int32,int32)int32)(m,iM,b)
a=m.M
rN=m.ExcPending
if rN!=0{goto a
}
if rM!=0{goto ak
}
f=b
g=iM
h=e
goto b
ez:iS=0
goto eC
eA:iR=iP
goto eB
eD: *_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=83
iT=0
rT= *_i32(a,uint32(b)+32)
rU=m.T0[rT].(func(*base.Module,int32,int32)int32)(m,iT,b)
a=m.M
rV=m.ExcPending
if rV!=0{goto a
}
if rU==0{f=b
g=iT
h=e
goto b
}
goto eE
eF:iY=0
goto eI
eG:iX=iV
goto eH
eJ:i0= -1
goto eK
eL: *_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=78
i8=0
sa= *_i32(a,uint32(b)+32)
sb=m.T0[sa].(func(*base.Module,int32,int32)int32)(m,i8,b)
a=m.M
sc=m.ExcPending
if sc!=0{goto a
}
if sb==0{f=b
g=i8
h=e
goto b
}
goto eM
eN:if bq<=i+1{goto p
}
sf=int32(*_u8(a,uint32(d)+133))
if sf&32!=0{goto p
}
i9= *_i32(a,uint32(d)+152)
if i9==0{goto eT
}
cW=i9
eU:sj= *_i32(a,uint32(cW))
if sj!=0{goto p
}
sk= *_i32(a,uint32(cW)+4)
if sk!=0{goto p
}
sl= *_i32(a,uint32(cW)+8)
if sl!=0{goto p
}
if 0<=i{goto eV
}
eW: *_i32(a,uint32(b)+100)=102
*_i32(a,uint32(b)+104)=d
jc=0
sm= *_i32(a,uint32(b)+32)
sn=m.T0[sm].(func(*base.Module,int32,int32)int32)(m,jc,b)
a=m.M
so=m.ExcPending
if so!=0{goto a
}
if sn==0{f=b
g=jc
h=e
goto b
}
p:e3= *_i32(a,uint32(d)+152)
if e3==0{goto bq
}
sp= *_i32(a,uint32(e3)+4)
jd=0
sq= *_i32(a,uint32(e3)+8)
if base.B2i32(sp==jd)^base.B2i32(sq!=jd)!=0{goto bq
}
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=103
je=0
sr= *_i32(a,uint32(b)+32)
ss=m.T0[sr].(func(*base.Module,int32,int32)int32)(m,je,b)
a=m.M
st=m.ExcPending
if st!=0{goto a
}
if ss==0{f=b
g=je
h=e
goto b
}
bq:su=int32(*_u8(a,uint32(d)+132))
if su&16==0{goto l
}
sv= *_i32(a,uint32(d)+148)
if sv!=0{goto l
}
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=86
jf=0
sw= *_i32(a,uint32(b)+32)
sx=m.T0[sw].(func(*base.Module,int32,int32)int32)(m,jf,b)
a=m.M
sy=m.ExcPending
if sy!=0{goto a
}
if sx!=0{goto l
}
f=b
g=jf
h=e
goto b
eT: *_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=85
ja=0
sg= *_i32(a,uint32(b)+32)
sh=m.T0[sg].(func(*base.Module,int32,int32)int32)(m,ja,b)
a=m.M
si=m.ExcPending
if si!=0{goto a
}
if sh==0{f=b
g=ja
h=e
goto b
}
jb= *_i32(a,uint32(d)+152)
if jb==0{goto p
}
cW=jb
goto eU
eV: *_i32(a,uint32(ak))=i
goto eW
eO:jh= -1
goto eP
eo:e4= *_i32(a,uint32(b)+84)
cX=0
if e4==cX{cY=cX
goto an
}
if i<0{cY=cX
goto an
}
sM= *_i32(a,uint32(e4))
if sM<=i{cY=cX
goto an
}
sN= *_i32(a,uint32(e4)+4)
sO= *_i32(a,uint32(sN+i<<2))
cY=sO
an:jk=cY
goto ep
H:jo= *_i32(a,uint32(d)+132)
jp=jo
e5=int32(uint32(jo^-1)>>5)&1+bU
goto er
eq:jm= *_i32(a,uint32(d)+124)
if jm== -1{goto H
}
if bU<=jm+cR{goto H
}
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=25
jn=0
sS= *_i32(a,uint32(b)+32)
sT=m.T0[sS].(func(*base.Module,int32,int32)int32)(m,jn,b)
a=m.M
sU=m.ExcPending
if sU!=0{goto a
}
if sT==0{f=b
g=jn
h=e
goto b
}
goto H
es:e6= *_i32(a,uint32(d)+128)
if e6== -1{goto eX
}
if cR<=e6{e7=e6
goto br
}
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+100)=38
jq=0
sW= *_i32(a,uint32(b)+32)
sX=m.T0[sW].(func(*base.Module,int32,int32)int32)(m,jq,b)
a=m.M
sY=m.ExcPending
if sY!=0{goto a
}
if sX==0{f=b
g=jq
h=e
goto b
}
sZ= *_i32(a,uint32(d)+128)
e7=sZ
br:if i==iE{goto S
}
e8= *_i32(a,uint32(b)+84)
am=i+1
cZ=0
if e8==cZ{Y=cZ
goto ao
}
if am<0{Y=cZ
goto ao
}
s0= *_i32(a,uint32(e8))
if s0<=am{Y=cZ
goto ao
}
s1= *_i32(a,uint32(e8)+4)
s2= *_i32(a,uint32(s1+am<<2))
Y=s2
ao:s3= *_i32(a,uint32(b)+20)
s4=int32(*_u8(a,uint32(s3)+20))
if s4&16!=0{goto bs
}
s5=int32(*_u8(a,uint32(Y)+133))
if s5&2==0{goto bs
}
*_i32(a,uint32(b)+104)=Y
*_i32(a,uint32(b)+96)=am
*_i32(a,uint32(b)+100)=34
jr=0
s6= *_i32(a,uint32(b)+32)
s7=m.T0[s6].(func(*base.Module,int32,int32)int32)(m,jr,b)
a=m.M
s8=m.ExcPending
if s8!=0{goto a
}
if s7==0{f=b
g=jr
h=e
goto b
}
bs:if cO==0{goto bt
}
s9=int32(*_u8(a,uint32(Y)+133))
if s9&4==0{goto bt
}
*_i32(a,uint32(b)+104)=Y
*_i32(a,uint32(b)+96)=am
*_i32(a,uint32(b)+100)=40
js=0
ta= *_i32(a,uint32(b)+32)
tb=m.T0[ta].(func(*base.Module,int32,int32)int32)(m,js,b)
a=m.M
tc=m.ExcPending
if tc!=0{goto a
}
if tb==0{f=b
g=js
h=e
goto b
}
bt:td=Fn19721(m,Y)
a=m.M
te=m.ExcPending
if te!=0{goto a
}
if td!=0{goto eY
}
eZ:d=Y
i=am
eX=0
cR=e7+1
bU=e5
goto aY
eX:e7=cR
goto br
eY: *_i32(a,uint32(ak))=am
if Y==0{goto e0
}
jt=Y
e1: *_i32(a,uint32(b)+100)=37
*_i32(a,uint32(b)+104)=jt
ju=0
ti= *_i32(a,uint32(b)+32)
tj=m.T0[ti].(func(*base.Module,int32,int32)int32)(m,ju,b)
a=m.M
tk=m.ExcPending
if tk!=0{goto a
}
if tj==0{f=b
g=ju
h=e
goto b
}
goto eZ
e0:e9= *_i32(a,uint32(b)+84)
c0=0
if e9==c0{c1=c0
goto ap
}
if am<0{c1=c0
goto ap
}
tf= *_i32(a,uint32(e9))
if tf<=am{c1=c0
goto ap
}
tg= *_i32(a,uint32(e9)+4)
th= *_i32(a,uint32(tg+am<<2))
c1=th
ap:jt=c1
goto e1
et:if fb==1{goto aj
}
tz= *_i32(a,uint32(b)+20)
tA= *_i32(a,uint32(tz)+20)
if tA&32!=0{goto bk
}
goto aj
eu:fc= *_i32(a,uint32(b)+84)
c3=0
if fc==c3{c4=c3
goto aq
}
if aw<0{c4=c3
goto aq
}
tB= *_i32(a,uint32(fc))
if tB<=aw{c4=c3
goto aq
}
tC= *_i32(a,uint32(fc)+4)
tD= *_i32(a,uint32(tC+aw<<2))
c4=tD
aq:jx=c4
goto ev
dV:c5= -1
goto dW
dY:jC=5
if uint32(jC)<=uint32(fe){goto e2
}
jD=fe
e3:tP= *_i32(a,uint32(jD<<2)+uint32(_consts[35]))
tQ=Fn18558(m,jB)
a=m.M
tR=m.ExcPending
if tR!=0{goto a
}
if tP<=tQ{goto ag
}
goto dZ
e2:jD=jC
goto e3
d0:ff= *_i32(a,uint32(b)+84)
c7=0
if ff==c7{c8=c7
goto ar
}
if w<0{c8=c7
goto ar
}
tS= *_i32(a,uint32(ff))
if tS<=w{c8=c7
goto ar
}
tT= *_i32(a,uint32(ff)+4)
tU= *_i32(a,uint32(tT+w<<2))
c8=tU
ar:jE=c8
goto d1
d2:t1= *_i32(a,uint32(e)+12)
jG=5
if uint32(jG)<=uint32(fg){goto e4
}
jH=fg
e5:t2= *_i32(a,uint32(jH<<2)+uint32(_consts[35]))
if t2<=t1{goto ah
}
goto d3
e4:jH=jG
goto e5
d4:fi= *_i32(a,uint32(b)+84)
c9=0
if fi==c9{da=c9
goto as
}
if w<0{da=c9
goto as
}
t3= *_i32(a,uint32(fi))
if t3<=w{da=c9
goto as
}
t4= *_i32(a,uint32(fi)+4)
t5= *_i32(a,uint32(t4+w<<2))
da=t5
as:jI=da
goto d5
d6:f=b
g=0
h=e
goto b
d7:f=b
g= -1
h=e
goto b
d8:fj= *_i32(a,uint32(b)+84)
fk= *_i32(a,uint32(b)+96)
db=0
if fj==db{dc=db
goto at
}
if fk<0{dc=db
goto at
}
uk= *_i32(a,uint32(fj))
if uk<=fk{dc=db
goto at
}
ul= *_i32(a,uint32(fj)+4)
um= *_i32(a,uint32(ul+fk<<2))
dc=um
at: *_i32(a,uint32(b)+100)=jN
*_i32(a,uint32(b)+104)=dc
un= *_i32(a,uint32(b)+32)
uo=m.T0[un].(func(*base.Module,int32,int32)int32)(m,0,b)
a=m.M
up=m.ExcPending
if up!=0{goto a
}
if uo==0{f=b
g=jM
h=e
goto b
}
goto d9
ea:uq=m.T0[jO].(func(*base.Module,int32)int32)(m,b)
a=m.M
ur=m.ExcPending
if ur!=0{goto a
}
fl=uq
goto eb
ec:fm= -1
goto ed
ee:x=b
br=fm
bs=e
e6:fn= *_i32(a,uint32(x)+84)
aK=br-1
dd=0
if fn==dd{aL=dd
goto au
}
if aK<0{aL=dd
goto au
}
uv= *_i32(a,uint32(fn))
if uv<=aK{aL=dd
goto au
}
uw= *_i32(a,uint32(fn)+4)
ux= *_i32(a,uint32(uw+aK<<2))
aL=ux
au:jQ= *_i32(a,uint32(aL)+132)
if jQ&32!=0{goto e7
}
jR=0
e8:if jR!=0{dy=x
fZ=aK
f0=br
dz=bs
goto bu
}
if jQ&1024==0{goto bv
}
fo= *_i32(a,uint32(aL)+28)
de=72
aa= *_i32(a,uint32(aL)+40)
if aa==0{goto e9
}
uy= *_i32(a,uint32(aa))
jS=Fn19452(m,uy)
a=m.M
jT=0
if jT<jS{goto fa
}
jU=jT
fb:df=jU
fc:if df<2{dq=de
goto av
}
if aa==0{goto fd
}
uz= *_i32(a,uint32(aa))
jV=Fn19452(m,uz)
a=m.M
jW=0
if jW<jV{goto fe
}
jX=jW
ff:jY=jX
fg:if fo==0{goto fh
}
uA= *_i32(a,uint32(fo))
jZ=Fn19452(m,uA)
a=m.M
j0=0
if j0<jZ{goto fi
}
j1=j0
fj:j2=j1
fk:if jY!=j2+1{dq=de
goto av
}
q=df-1
fp=0
if aa==fp{goto fl
}
uB= *_i32(a,uint32(aa))
uC=Fn19452(m,uB)
a=m.M
if q<0{fq=fp
goto bw
}
if uC<=q{fq=fp
goto bw
}
uD= *_i32(a,uint32(aa))
uE=Fn19453(m,uD,q)
a=m.M
fq=uE
bw:j3=fq
fm:uF= *_i32(a,uint32(j3)+8)
fr=df-2
fs=0
if aa==fs{goto fn
}
uG= *_i32(a,uint32(aa))
uH=Fn19452(m,uG)
a=m.M
if fr<0{ft=fs
goto bx
}
if uH<=fr{ft=fs
goto bx
}
uI= *_i32(a,uint32(aa))
uJ=Fn19453(m,uI,fr)
a=m.M
ft=uJ
bx:j4=ft
fo:uK= *_i32(a,uint32(j4)+8)
if uF==uK{dq=de
goto av
}
aZ=Fn19983(m,aa)
a=m.M
uL=m.ExcPending
if uL!=0{goto a
}
if aZ==0{goto fp
}
dg=0
if aZ==dg{dp=dg
goto fq
}
j6= *_i32(a,uint32(aZ))
if j6==0{goto fr
}
uP= *_i32(a,uint32(j6))
j7=uP
fs:if q<0{bt=dg
goto u
}
if j7<=q{bt=dg
goto u
}
t= *_i32(a,uint32(aZ))
dh=0
if t==dh{aM=dh
goto aw
}
if q<0{aM=dh
goto aw
}
di= *_i32(a,uint32(t))
if di<=q{aM=dh
goto aw
}
uQ= *_i32(a,uint32(t)+4)
fu=uQ+q<<2
uR= *_i32(a,uint32(fu))
if di-1!=q{goto ft
}
ka=di
kb=q
fu: *_i32(a,uint32(t))=kb
uS= *_i32(a,uint32(t)+8)
*_i32(a,uint32(t)+8)=base.B2i32(uS!=0)|base.B2i32(ka<3)
aM=uR
aw:if t==0{goto fv
}
uT= *_i32(a,uint32(t))
dj=uT
fw: *_i32(a,uint32(aZ)+4)=1
if dj==q{bt=aM
goto u
}
if q!=0{goto fx
}
uY= *_i32(a,uint32(aM)+8)
kc=uY
fy:dm=0
if t==dm{dn=dm
goto ax
}
if q<0{dn=dm
goto ax
}
uZ= *_i32(a,uint32(t))
if uZ<=q{dn=dm
goto ax
}
u0= *_i32(a,uint32(t)+4)
u1= *_i32(a,uint32(u0+q<<2))
dn=u1
ax:u2= *_i32(a,uint32(dn)+8)
if u2<=kc{bt=aM
goto u
}
if dj<=q{bt=aM
goto u
}
bV=q
fz:do=0
if t==do{bW=do
goto ay
}
if bV<0{bW=do
goto ay
}
u3= *_i32(a,uint32(t))
if u3<=bV{bW=do
goto ay
}
u4= *_i32(a,uint32(t)+4)
u5= *_i32(a,uint32(u4+bV<<2))
bW=u5
ay:u6= *_i32(a,uint32(bW)+8)
kd=1
*_i32(a,uint32(bW)+8)=u6-kd
ke=bV+kd
if dj!=ke{bV=ke
goto fz
}
bt=aM
u:dp=bt
fq:if dp==0{goto fA
}
u7= *_i32(a,uint32(dp))
kf=u7
fB:u8=Fn19065(m,kf)
a=m.M
u9=m.ExcPending
if u9!=0{goto a
}
if u8!=13{goto by
}
va=Fn19817(m,aZ,fo)
a=m.M
vb=m.ExcPending
if vb!=0{goto a
}
if va!=0{goto by
}
kg=0
kh=1
fC:Fn19978(m,dp)
a=m.M
vc=m.ExcPending
if vc!=0{goto a
}
Fn19982(m,aZ)
a=m.M
vd=m.ExcPending
if vd!=0{goto a
}
if kh!=0{goto bv
}
dq=kg
av: *_i32(a,uint32(x)+104)=aL
*_i32(a,uint32(x)+96)=aK
*_i32(a,uint32(x)+100)=dq
ki=0
ve= *_i32(a,uint32(x)+32)
vf=m.T0[ve].(func(*base.Module,int32,int32)int32)(m,ki,x)
a=m.M
vg=m.ExcPending
if vg!=0{goto a
}
if vf==0{f=x
g=ki
h=bs
goto b
}
bv:kj= *_i32(a,uint32(x)+84)
if kj==0{goto fD
}
vh= *_i32(a,uint32(kj))
fw=vh
fE:if fw<=br{dy=x
fZ=aK
f0=br
dz=bs
goto bu
}
an=x
kk=fw
fx=aK
kl=br
aN=aL
fy=bs
fF:fz= *_i32(a,uint32(an)+84)
bX=kk-1
dr=0
if fz==dr{ds=dr
goto az
}
if bX<0{ds=dr
goto az
}
vi= *_i32(a,uint32(fz))
if vi<=bX{ds=dr
goto az
}
vj= *_i32(a,uint32(fz)+4)
vk= *_i32(a,uint32(vj+bX<<2))
ds=vk
az:a0= *_i32(a,uint32(ds)+168)
if a0==0{goto I
}
vl=m.G0
aO=vl-16
m.G0=aO
ay= *_i32(a,uint32(aN)+40)
if ay==0{goto fG
}
vm= *_i32(a,uint32(ay))
km=Fn19452(m,vm)
a=m.M
kn=0
if kn<km{goto fH
}
ko=kn
fI:fA=ko
fJ:fB=1
kp= *_i32(a,uint32(aN)+164)
if kp==0{goto fK
}
vn= *_i32(a,uint32(kp))
fC=vn
fL:kq=0
if kq<fC{goto fM
}
fD=kq
fN:fE=0
if fE<fA{goto fO
}
fF=fE
fP:fG=fF+fD
if base.B2i32(fD<fE)^base.B2i32(fG<fF)!=0{ao=fB
goto k
}
kr= *_i32(a,uint32(a0))
if kr==0{goto fQ
}
vo= *_i32(a,uint32(kr))
fH=vo
fR:ks= *_i32(a,uint32(a0)+4)
if ks==0{goto fS
}
vp= *_i32(a,uint32(ks))
fI=vp
fT:kt=0
if kt<fI{goto fU
}
fJ=kt
fV:fK=0
if fK<fH{goto fW
}
fL=fK
fX:ku=fL+fJ
if base.B2i32(fJ<fK)^base.B2i32(ku<fL)!=0{ao=fB
goto k
}
if 0<fG{goto fY
}
fZ:if ay==0{goto f0
}
vr= *_i32(a,uint32(ay))
kv=Fn19452(m,vr)
a=m.M
kw=0
if kw<kv{goto f1
}
kx=kw
f2:ky=kx
f3:if ky<=0{goto bz
}
*_i32(a,uint32(aO)+12)=ay
*_i32(a,uint32(aO)+8)=4
kz=Fn19691(m,aO+8,a0)
a=m.M
vs=m.ExcPending
if vs!=0{goto a
}
if kz!=0{ao=kz
goto k
}
*_i32(a,uint32(aO)+8)=1
kA= -1
f4:bY=Fn19948(m,ay,48,kA)
a=m.M
vt=m.ExcPending
if vt!=0{goto a
}
if bY== -1{goto bz
}
fM=0
if ay==fM{goto f5
}
vu= *_i32(a,uint32(ay))
vv=Fn19452(m,vu)
a=m.M
if bY<0{fN=fM
goto bA
}
if vv<=bY{fN=fM
goto bA
}
vw= *_i32(a,uint32(ay))
vx=Fn19453(m,vw,bY)
a=m.M
fN=vx
bA:fO=fN
f6:if fO==0{goto f7
}
vy= *_i32(a,uint32(fO)+4)
fP=vy
f8: *_i32(a,uint32(aO)+12)=fP
vz= *_i32(a,uint32(fP)+4)
if vz!=22{goto f9
}
kB=Fn19691(m,aO+8,a0)
a=m.M
vA=m.ExcPending
if vA!=0{goto a
}
if kB==0{kA=bY
goto f4
}
ao=kB
k:m.G0=aO+16
if ao|fx==0{goto ga
}
fY=ao
gb:switch fY{case 0:goto I
default:case 17:f=an
g= -1
h=fy
goto b
}
*_i32(a,uint32(an)+104)=aN
*_i32(a,uint32(an)+96)=fx
*_i32(a,uint32(an)+100)=fY
k1=0
v7= *_i32(a,uint32(an)+32)
v8=m.T0[v7].(func(*base.Module,int32,int32)int32)(m,k1,an)
a=m.M
v9=m.ExcPending
if v9!=0{goto a
}
if v8==0{f=an
g=k1
h=fy
goto b
}
I:if kl<bX{kk=bX
goto fF
}
dy=an
fZ=fx
f0=kl
dz=fy
bu:if 1<f0{x=dy
br=fZ
bs=dz
goto e6
}
c=dy
I=dz
goto ef
e7:jR=aK
goto e8
e9:df=0
goto fc
fa:jU=jS
goto fb
fd:jY=0
goto fg
fe:jX=jV
goto ff
fh:j2=0
goto fk
fi:j1=jZ
goto fj
fl:j3=0
goto fm
fn:j4=0
goto fo
fp:Fn17928(m)
a=m.M
uM=m.ExcPending
if uM!=0{goto a
}
Fn17929(m,9118514,861,8535246)
a=m.M
uN=m.ExcPending
if uN!=0{goto a
}
j5=0
Fn17930(m,11,524301,j5,j5)
a=m.M
uO=m.ExcPending
if uO!=0{goto a
}
*_i32(a,uint32(x)+100)=17
f=x
g= -1
h=bs
goto b
by:kg=de
kh=0
goto fC
fr:j7= -1
goto fs
ft:j8=(di+(q^ -1))<<2
if j8!=0{goto gc
}
gd:j9= *_i32(a,uint32(t))
ka=j9
kb=j9-1
goto fu
gc:base.MemoryCopy(m,fu,fu+4,j8)
goto gd
fv:dj= -1
goto fw
fx:fv=q-1
dk=0
if t==dk{dl=dk
goto aA
}
if fv<0{dl=dk
goto aA
}
uU= *_i32(a,uint32(t))
if uU<=fv{dl=dk
goto aA
}
uV= *_i32(a,uint32(t)+4)
uW= *_i32(a,uint32(uV+fv<<2))
dl=uW
aA:uX= *_i32(a,uint32(dl)+8)
kc=uX+1
goto fy
fA:kf=0
goto fB
fD:fw= -1
goto fE
fG:fA=0
goto fJ
fH:ko=km
goto fI
fK:fC= -1
goto fL
fM:fD=fC
goto fN
fO:fF=fA
goto fP
fQ:fH= -1
goto fR
fS:fI= -1
goto fT
fU:fJ=fI
goto fV
fW:fL=fH
goto fX
fY:vq=base.I32_div_u_s(int32(1048576),fG)
if vq<ku{ao=fB
goto k
}
goto fZ
bz:kC= *_i32(a,uint32(aN)+164)
if kC==0{goto ge
}
vB= *_i32(a,uint32(kC))
kD=vB
gf:if kD<=0{goto gg
}
bZ=0
gh:fQ= *_i32(a,uint32(aN)+164)
dt=0
if fQ==dt{du=dt
goto aB
}
if bZ<0{du=dt
goto aB
}
vC= *_i32(a,uint32(fQ))
if vC<=bZ{du=dt
goto aB
}
vD= *_i32(a,uint32(fQ)+4)
vE= *_i32(a,uint32(vD+bZ<<2))
du=vE
aB:kE=Fn19691(m,du,a0)
a=m.M
vF=m.ExcPending
if vF!=0{goto a
}
if kE!=0{ao=kE
goto k
}
kF=0
kG=bZ+1
kH= *_i32(a,uint32(aN)+164)
if kH==kF{goto gi
}
vG= *_i32(a,uint32(kH))
kI=vG
gj:if kG<kI{bZ=kG
goto gh
}
ao=kF
goto k
f0:ky=0
goto f3
f1:kx=kv
goto f2
f5:fO=0
goto f6
f7:fP=0
goto f8
f9:ao=53
goto k
ge:kD= -1
goto gf
gg:ao=0
goto k
gi:kI= -1
goto gj
ga:vH= *_i32(a,uint32(an)+20)
kJ= *_i32(a,uint32(vH)+76)
if kJ&32!=0{goto I
}
if kJ&1!=0{goto aC
}
ap=Fn19842(m,aN,85,0)
a=m.M
vI=m.ExcPending
if vI!=0{goto a
}
if ap==0{goto aC
}
if ap==0{goto gk
}
vJ= *_i32(a,uint32(ap))
kK=vJ
gl:if kK<=0{goto bB
}
b0=0
gm:dv=0
if ap==dv{dw=dv
goto aD
}
if b0<0{dw=dv
goto aD
}
vK= *_i32(a,uint32(ap))
if vK<=b0{dw=dv
goto aD
}
vL= *_i32(a,uint32(ap)+4)
vM= *_i32(a,uint32(vL+b0<<2))
dw=vM
aD:vN= *_i32(a,uint32(dw))
if vN!=2{goto gn
}
Fn19551(m,ap)
a=m.M
vP=m.ExcPending
if vP!=0{goto a
}
goto I
aC:vR=m.G0
H=vR-32
m.G0=H
b1= *_i32(a,uint32(aN)+40)
kN=0
*_i32(a,uint32(H)+24)=kN
*_i32(a,uint32(H)+16)=22
*_i32(a,uint32(H)+4)=2
*_i32(a,uint32(H)+8)=H+12
kO=Fn19948(m,b1,13,-1)
a=m.M
vS=m.ExcPending
if vS!=0{goto a
}
if kO== -1{b4=kN
goto J
}
b2=kO
gp:fR=0
if b1==fR{goto gq
}
vT= *_i32(a,uint32(b1))
vU=Fn19452(m,vT)
a=m.M
if b2<0{fS=fR
goto bC
}
if vU<=b2{fS=fR
goto bC
}
vV= *_i32(a,uint32(b1))
vW=Fn19453(m,vV,b2)
a=m.M
fS=vW
bC:fT=fS
gr:if fT==0{goto gs
}
vX= *_i32(a,uint32(fT)+4)
kP=vX
gt:fU=Fn17029(m,H+28,kP)
a=m.M
vY=m.ExcPending
if vY!=0{goto a
}
if fU<0{goto gu
}
fV=0
az= *_i32(a,uint32(H)+28)
if fU==fV{aq=fV
goto bD
}
dx=fU
gv:vZ=int32(*_u8(a,uint32(dx+(az-1))))
if vZ!=0{goto gw
}
kQ=dx-1
if kQ!=0{dx=kQ
goto gv
}
aq=fV
bD:kR=0
v0=Fn37982(m,az,kR,aq)
a=m.M
if v0==kR{goto gx
}
Fn18829(m,az,9123103,384)
a=m.M
v3=m.ExcPending
if v3!=0{goto a
}
b4=53
J:m.G0=H+32
fY=b4
goto gb
bB:Fn19551(m,ap)
a=m.M
vQ=m.ExcPending
if vQ!=0{goto a
}
goto aC
gk:kK= -1
goto gl
gn:kL=b0+1
if ap==0{goto gy
}
vO= *_i32(a,uint32(ap))
kM=vO
gz:if kL<kM{b0=kL
goto gm
}
goto bB
gy:kM= -1
goto gz
gA:b4=0
goto J
gq:fT=0
goto gr
gs:kP=0
goto gt
gu:b4=17
goto J
gw:aq=dx
goto bD
bE:k0=Fn19948(m,b1,13,b2)
a=m.M
v6=m.ExcPending
if v6!=0{goto a
}
if k0!= -1{b2=k0
goto gp
}
goto gA
bF: *_i32(a,uint32(H)+20)=az
*_i32(a,uint32(H)+12)=aq
kZ=Fn19691(m,H+4,a0)
a=m.M
v4=m.ExcPending
if v4!=0{goto a
}
Fn18829(m,az,9123103,474)
a=m.M
v5=m.ExcPending
if v5!=0{goto a
}
if kZ!=0{b4=kZ
goto J
}
goto bE
gx:if aq<=0{goto g
}
fW=int32(*_u8(a,uint32(az)))
if 26<=uint32((fW&223-65)&255){goto gB
}
if aq==1{goto g
}
gC:fX=1
kS=fX
kT=fX
gD:bu=kS+1
gE:kU=bu-1
b3=int32(*_u8(a,uint32(kU+az)))
if uint32((b3&223-65)&255)<26{goto K
}
if b3==95{goto K
}
if uint32((b3-48)&255)<10{goto K
}
if aq-fX<=kU{goto g
}
if b3==45{goto K
}
if b3!=46{goto g
}
kV=bu+az
kW=int32(*_u8(a,uint32(kV)))
if kW==46{goto g
}
if kW==45{goto g
}
v1=int32(*_u8(a,uint32(kV-2)))
if v1==45{goto g
}
if bu!=aq{kS=bu
kT=0
goto gD
}
goto bF
g:Fn18829(m,az,9123103,432)
a=m.M
v2=m.ExcPending
if v2!=0{goto a
}
goto bE
gB:if aq==1{goto g
}
if base.B2i32(fW!=95)&base.B2i32(uint32((fW-58)&255)<246)==0{goto gC
}
goto g
gF:if kT==0{goto bF
}
goto g
K:kX=1
kY=bu+kX
if 0-aq+kY!=kX{bu=kY
goto gE
}
goto gF
ei:k3=0
A= *_i32(a,uint32(c)+84)
if A==k3{goto bG
}
if A==0{goto gG
}
wc= *_i32(a,uint32(A))
k4=wc
gH:if k4<=0{goto bG
}
k5=0
if c==k5{v=k5
goto c
}
if c==0{goto bH
}
wd= *_i32(a,uint32(c)+32)
if wd!=0{goto bH
}
gI: *_i32(a,uint32(c)+100)=1
v=0
c:gv=v
goto ej
eg:k2= -1
goto eh
bH:dA=0
if A==dA{bv=dA
goto bI
}
we= *_i32(a,uint32(A))
if we<=dA{bv=dA
goto bI
}
wf= *_i32(a,uint32(A)+4)
wg= *_i32(a,uint32(wf+0))
bv=wg
bI:b5= *_i32(a,uint32(bv)+176)
if b5==0{v=1
goto c
}
wh= *_i32(a,uint32(b5))
wi=Fn19622(m,wh)
a=m.M
wj=m.ExcPending
if wj!=0{goto a
}
if wi!=0{goto gJ
}
gK:k6=0
if c==k6{v=k6
goto c
}
*_i32(a,uint32(c)+104)=bv
k7=0
*_i32(a,uint32(c)+96)=k7
*_i32(a,uint32(c)+100)=41
wn= *_i32(a,uint32(c)+32)
k8=m.T0[wn].(func(*base.Module,int32,int32)int32)(m,k7,c)
a=m.M
wo=m.ExcPending
if wo!=0{goto a
}
if k8==0{B=k3
goto d
}
f2=k8
gL:f3= *_i32(a,uint32(b5))
if f3==0{dB=z
dC=z
goto aE
}
wp= *_i32(a,uint32(f3))
switch wp{case 0:goto gM
case 1:goto gN
default:dB=z
dC=z
}
aE:f4= *_i32(a,uint32(b5)+4)
if f4==0{dD=z
dE=z
goto aF
}
wr= *_i32(a,uint32(f4))
switch wr{case 0:goto gO
case 1:goto gP
default:dD=z
dE=z
}
aF:f5=1
if A==0{goto gQ
}
wt= *_i32(a,uint32(A))
k9=wt
gR:if f5<k9{goto gS
}
if bv!=0{gs=f5
dN=f2
ca=bv
goto bJ
}
lW=0
if c==lW{B=lW
goto d
}
*_i32(a,uint32(c)+100)=1
v=0
goto c
bG:if c!=0{goto gI
}
v=0
goto c
gG:k4= -1
goto gH
d:v=B
goto c
gJ:wk= *_i32(a,uint32(b5)+4)
wl=Fn19622(m,wk)
a=m.M
wm=m.ExcPending
if wm!=0{goto a
}
if wl!=0{f2=1
goto gL
}
goto gK
gN:wq= *_i32(a,uint32(f3)+4)
dB=z
dC=wq
goto aE
gM:dB=1
dC=z
goto aE
gP:ws= *_i32(a,uint32(f4)+4)
dD=z
dE=ws
goto aF
gO:dD=1
dE=z
goto aF
bJ:dO= *_i32(a,uint32(ca)+176)
if dO==0{v=dN
goto c
}
lX= *_i32(a,uint32(dO))
if lX==0{gt=dO
dP=dN
goto bK
}
xp= *_i32(a,uint32(lX))
if xp!=0{gt=dO
dP=dN
goto bK
}
lY=0
if c==lY{v=lY
goto c
}
*_i32(a,uint32(c)+104)=ca
*_i32(a,uint32(c)+96)=gs
*_i32(a,uint32(c)+100)=46
lZ=0
xq= *_i32(a,uint32(c)+32)
l1=m.T0[xq].(func(*base.Module,int32,int32)int32)(m,lZ,c)
a=m.M
xr=m.ExcPending
if xr!=0{goto a
}
if l1==0{B=lZ
goto d
}
xs= *_i32(a,uint32(ca)+176)
gt=xs
dP=l1
bK:l2= *_i32(a,uint32(gt)+4)
if l2==0{v=dP
goto c
}
l3= *_i32(a,uint32(l2))
if l3!=0{goto gT
}
gu=0
gU:if c==0{B=gu
goto d
}
if l3!=0{B=gu
goto d
}
*_i32(a,uint32(c)+104)=ca
*_i32(a,uint32(c)+96)=gs
*_i32(a,uint32(c)+100)=46
xt= *_i32(a,uint32(c)+32)
xu=m.T0[xt].(func(*base.Module,int32,int32)int32)(m,0,c)
a=m.M
xv=m.ExcPending
if xv!=0{goto a
}
B=xu
goto d
gQ:k9= -1
goto gR
gS:a1=dD
a2=dB
aA=dC
ab=f5
dF=f2
aB=dE
gV:dG=0
if A==dG{r=dG
goto aG
}
if ab<0{r=dG
goto aG
}
wu= *_i32(a,uint32(A))
if wu<=ab{r=dG
goto aG
}
wv= *_i32(a,uint32(A)+4)
ww= *_i32(a,uint32(wv+ab<<2))
r=ww
aG:if r==0{goto gW
}
f6= *_i32(a,uint32(r)+176)
if f6==0{goto gX
}
wz= *_i32(a,uint32(f6))
wA=Fn19622(m,wz)
a=m.M
wB=m.ExcPending
if wB!=0{goto a
}
if wA!=0{goto gY
}
gZ:if c!=0{goto g0
}
v=0
goto c
gW:la=0
if c==la{B=la
goto d
}
*_i32(a,uint32(c)+100)=1
v=0
goto c
q:gr=ab+1
if A==0{goto g1
}
xo= *_i32(a,uint32(A))
lV=xo
g2:if gr<lV{a1=bx
a2=by
aA=bz
ab=gr
dF=a7
aB=bA
goto gV
}
gs=gr
dN=a7
ca=r
goto bJ
gX:if aA|aB==0{goto g3
}
lc=0
if c==lc{v=lc
goto c
}
*_i32(a,uint32(c)+104)=r
*_i32(a,uint32(c)+96)=ab
*_i32(a,uint32(c)+100)=46
ld=0
wx= *_i32(a,uint32(c)+32)
le=m.T0[wx].(func(*base.Module,int32,int32)int32)(m,ld,c)
a=m.M
wy=m.ExcPending
if wy!=0{goto a
}
if le!=0{bx=a1
by=a2
bz=aA
a7=le
bA=aB
goto q
}
B=ld
goto d
g3:lb=0
bx=a1
by=a2
bz=lb
a7=dF
bA=lb
goto q
v:if aP==0{gg=a3
b7=a4
b8=y
goto bL
}
wK= *_i32(a,uint32(aP))
if wK!=1{gg=a3
b7=a4
b8=y
goto bL
}
if a4!=0{goto g4
}
b6= *_i32(a,uint32(aP)+4)
gc=0
gd=1
if y==gc{aQ=gd
goto n
}
if b6==y{aQ=gd
goto n
}
if b6==0{goto w
}
wL=Fn19452(m,y)
a=m.M
if wL<=0{aQ=gd
goto n
}
ge=gc
gf=gc
g5:dH=Fn19453(m,y,gf)
a=m.M
if dH==0{goto w
}
wM= *_i32(a,uint32(dH))
switch wM{case 0:goto g6
case 1:goto g7
default:aQ=0
}
n:if aQ==0{goto g8
}
lw= *_i32(a,uint32(r)+176)
wX= *_i32(a,uint32(lw))
lx=lw
ly=wX
g9:wY= *_i32(a,uint32(ly)+4)
gg=lx
b7=0
b8=wY
bL:gh= *_i32(a,uint32(gg)+4)
if gh!=0{a5=a1
aR=b7
aS=gh
aT=b8
a6=bw
J=aB
goto x
}
if aB==0{a5=a1
aR=b7
aS=gh
aT=b8
a6=bw
J=aB
goto x
}
if c!=0{lB=b7
lC=b8
goto bM
}
v=0
goto c
bN: *_i32(a,uint32(c)+104)=r
*_i32(a,uint32(c)+96)=ab
*_i32(a,uint32(c)+100)=46
lg=0
wH= *_i32(a,uint32(c)+32)
lh=m.T0[wH].(func(*base.Module,int32,int32)int32)(m,lg,c)
a=m.M
wI=m.ExcPending
if wI!=0{goto a
}
if lh==0{B=lg
goto d
}
li= *_i32(a,uint32(r)+176)
wJ= *_i32(a,uint32(li))
lj=0
a3=li
a4=lj
aP=wJ
y=lj
bw=lh
goto v
g0: *_i32(a,uint32(c)+104)=r
*_i32(a,uint32(c)+96)=ab
*_i32(a,uint32(c)+100)=41
lf=0
wF= *_i32(a,uint32(c)+32)
f9=m.T0[wF].(func(*base.Module,int32,int32)int32)(m,lf,c)
a=m.M
wG=m.ExcPending
if wG!=0{goto a
}
if f9==0{B=lf
goto d
}
ga= *_i32(a,uint32(r)+176)
gb= *_i32(a,uint32(ga))
if gb!=0{a3=ga
a4=a2
aP=gb
y=aA
bw=f9
goto v
}
if aA==0{a3=ga
a4=a2
aP=gb
y=aA
bw=f9
goto v
}
goto bN
ha:f7= *_i32(a,uint32(r)+176)
f8= *_i32(a,uint32(f7))
if f8!=0{a3=f7
a4=a2
aP=f8
y=aA
bw=dF
goto v
}
if aA==0{a3=f7
a4=a2
aP=f8
y=aA
bw=dF
goto v
}
if c!=0{goto bN
}
v=0
goto c
gY:wC= *_i32(a,uint32(f6)+4)
wD=Fn19622(m,wC)
a=m.M
wE=m.ExcPending
if wE!=0{goto a
}
if wD!=0{goto ha
}
goto gZ
x:if aS==0{bx=a5
by=aR
bz=aT
a7=a6
bA=J
goto q
}
w6= *_i32(a,uint32(aS))
if w6!=1{bx=a5
by=aR
bz=aT
a7=a6
bA=J
goto q
}
if a5!=0{goto hb
}
b9= *_i32(a,uint32(aS)+4)
gl=0
gm=1
if J==gl{aU=gm
goto o
}
if b9==J{aU=gm
goto o
}
if b9==0{goto y
}
w7=Fn19452(m,J)
a=m.M
if w7<=0{aU=gm
goto o
}
gn=gl
gp=gl
hc:dK=Fn19453(m,J,gp)
a=m.M
if dK==0{goto y
}
w8= *_i32(a,uint32(dK))
switch w8{case 0:goto hd
case 1:goto he
default:aU=0
}
o:if aU==0{goto hf
}
xj= *_i32(a,uint32(r)+176)
xk= *_i32(a,uint32(xj)+4)
lS=xk
hg:xl= *_i32(a,uint32(lS)+4)
bx=0
by=aR
bz=aT
a7=a6
bA=xl
goto q
bM: *_i32(a,uint32(c)+104)=r
*_i32(a,uint32(c)+96)=ab
*_i32(a,uint32(c)+100)=46
lD=0
w2= *_i32(a,uint32(c)+32)
lE=m.T0[w2].(func(*base.Module,int32,int32)int32)(m,lD,c)
a=m.M
w3=m.ExcPending
if w3!=0{goto a
}
if lE==0{B=lD
goto d
}
w4= *_i32(a,uint32(r)+176)
w5= *_i32(a,uint32(w4)+4)
lF=0
a5=lF
aR=lB
aS=w5
aT=lC
a6=lE
J=lF
goto x
g8:lz=0
if c==lz{v=lz
goto c
}
*_i32(a,uint32(c)+104)=r
*_i32(a,uint32(c)+96)=ab
*_i32(a,uint32(c)+100)=46
lA=0
wZ= *_i32(a,uint32(c)+32)
gi=m.T0[wZ].(func(*base.Module,int32,int32)int32)(m,lA,c)
a=m.M
w0=m.ExcPending
if w0!=0{goto a
}
if gi==0{B=lA
goto d
}
gj=0
w1= *_i32(a,uint32(r)+176)
gk= *_i32(a,uint32(w1)+4)
if gk!=0{a5=a1
aR=gj
aS=gk
aT=y
a6=gi
J=aB
goto x
}
if aB==0{a5=a1
aR=gj
aS=gk
aT=y
a6=gi
J=aB
goto x
}
lB=gj
lC=y
goto bM
g4:lx=a3
ly=aP
goto g9
w:aQ=0
goto n
bO:wP=Fn19452(m,b6)
a=m.M
if wP<=ge{goto w
}
dI=ge
hh:dJ=Fn19453(m,b6,dI)
a=m.M
if dJ==0{goto w
}
wQ= *_i32(a,uint32(dJ))
switch wQ{case 0:goto hi
case 1:goto hj
default:aQ=0
goto n
}
g7:ll= *_i32(a,uint32(dH)+4)
wN= *_i32(a,uint32(ll)+4)
wO= *_i32(a,uint32(ll))
lm=wO
ln=wN
goto bO
g6:lk= *_i32(a,uint32(dH)+4)
lm=lk
ln=lk
goto bO
bP:wT=Fn16995(m,lq,ln)
a=m.M
if 0<=wT{goto hk
}
lv=dI+1
wW=Fn19452(m,b6)
a=m.M
if lv<wW{dI=lv
goto hh
}
goto w
hj:lp= *_i32(a,uint32(dJ)+4)
wR= *_i32(a,uint32(lp)+4)
wS= *_i32(a,uint32(lp))
lq=wR
lr=wS
goto bP
hi:lo= *_i32(a,uint32(dJ)+4)
lq=lo
lr=lo
goto bP
hk:ls=0
wU=Fn16995(m,lr,lm)
a=m.M
if ls<wU{aQ=ls
goto n
}
lt=1
lu=gf+lt
wV=Fn19452(m,y)
a=m.M
if wV<=lu{aQ=lt
goto n
}
ge=dI
gf=lu
goto g5
hf:lT=0
if c==lT{v=lT
goto c
}
*_i32(a,uint32(c)+104)=r
*_i32(a,uint32(c)+96)=ab
*_i32(a,uint32(c)+100)=46
gq=0
xm= *_i32(a,uint32(c)+32)
lU=m.T0[xm].(func(*base.Module,int32,int32)int32)(m,gq,c)
a=m.M
xn=m.ExcPending
if xn!=0{goto a
}
if lU==0{B=gq
goto d
}
bx=gq
by=aR
bz=aT
a7=lU
bA=J
goto q
hb:lS=aS
goto hg
y:aU=0
goto o
bQ:xb=Fn19452(m,b9)
a=m.M
if xb<=gn{goto y
}
dL=gn
hl:dM=Fn19453(m,b9,dL)
a=m.M
if dM==0{goto y
}
xc= *_i32(a,uint32(dM))
switch xc{case 0:goto hm
case 1:goto hn
default:aU=0
goto o
}
he:lH= *_i32(a,uint32(dK)+4)
w9= *_i32(a,uint32(lH)+4)
xa= *_i32(a,uint32(lH))
lI=xa
lJ=w9
goto bQ
hd:lG= *_i32(a,uint32(dK)+4)
lI=lG
lJ=lG
goto bQ
bR:xf=Fn16995(m,lM,lJ)
a=m.M
if 0<=xf{goto ho
}
lR=dL+1
xi=Fn19452(m,b9)
a=m.M
if lR<xi{dL=lR
goto hl
}
goto y
hn:lL= *_i32(a,uint32(dM)+4)
xd= *_i32(a,uint32(lL)+4)
xe= *_i32(a,uint32(lL))
lM=xd
lN=xe
goto bR
hm:lK= *_i32(a,uint32(dM)+4)
lM=lK
lN=lK
goto bR
ho:lO=0
xg=Fn16995(m,lN,lI)
a=m.M
if lO<xg{aU=lO
goto o
}
lP=1
lQ=gp+lP
xh=Fn19452(m,J)
a=m.M
if xh<=lQ{aU=lP
goto o
}
gn=dL
gp=lQ
goto hc
g1:lV= -1
goto g2
gT:gu=dP
goto gU
em:aC= *_i32(a,uint32(c)+84)
if aC==0{goto bS
}
if aC==0{goto hp
}
xy= *_i32(a,uint32(aC))
l5=xy
hq:if l5<=0{goto bS
}
l6=0
if c==l6{R=c
S=I
T=l6
goto e
}
if c==0{goto bT
}
xz= *_i32(a,uint32(c)+32)
if xz!=0{goto bT
}
hr: *_i32(a,uint32(c)+100)=1
R=c
S=I
T=0
e:bi=R
ei=S
ej=T
goto en
ek:l4= -1
goto el
bT:dQ=0
if aC==dQ{cb=dQ
goto bU
}
xA= *_i32(a,uint32(aC))
if xA<=dQ{cb=dQ
goto bU
}
xB= *_i32(a,uint32(aC)+4)
xC= *_i32(a,uint32(xB+0))
cb=xC
bU:a8= *_i32(a,uint32(cb)+172)
if a8==0{R=c
S=I
T=1
goto e
}
xD=Fn19609(m,a8)
a=m.M
if xD!=0{goto bV
}
if c==0{goto bW
}
*_i32(a,uint32(c)+104)=cb
l7=0
*_i32(a,uint32(c)+96)=l7
*_i32(a,uint32(c)+100)=41
xE= *_i32(a,uint32(c)+32)
xF=m.T0[xE].(func(*base.Module,int32,int32)int32)(m,l7,c)
a=m.M
xG=m.ExcPending
if xG!=0{goto a
}
if xF!=0{goto bV
}
Fn19439(m,0)
a=m.M
xH=m.ExcPending
if xH!=0{goto a
}
R=c
S=I
T=0
goto e
bS:if c!=0{goto hr
}
R=c
S=I
T=0
goto e
hp:l5= -1
goto hq
bW:Fn19439(m,0)
a=m.M
zO=m.ExcPending
if zO!=0{goto a
}
R=c
S=I
T=0
goto e
bV:l8=12038
xI= *_i32(a,uint32(a8)+16)
if xI==l8{goto bX
}
xJ= *_i32(a,uint32(a8))
if xJ<2{goto bX
}
*_i32(a,uint32(a8)+8)=0
bX: *_i32(a,uint32(a8)+16)=l8
dR=Fn19434(m,a8)
a=m.M
xK=m.ExcPending
if xK!=0{goto a
}
if dR==0{goto hs
}
Fn19455(m,dR)
a=m.M
xP=m.ExcPending
if xP!=0{goto a
}
gx=1
if aC==0{goto ht
}
xQ= *_i32(a,uint32(aC))
ma=xQ
hu:if gx<ma{goto hv
}
L=c
bh=dR
cn=cb
nc=gx
bG=I
hw:gS= *_i32(a,uint32(cn)+172)
if gS!=0{goto hx
}
hy:N=L
O=bh
P=1
Q=bG
f:Fn19439(m,O)
a=m.M
zN=m.ExcPending
if zN!=0{goto a
}
R=N
S=Q
T=P
goto e
hs:Fn17928(m)
a=m.M
xL=m.ExcPending
if xL!=0{goto a
}
Fn17929(m,9124453,1246,8802260)
a=m.M
xM=m.ExcPending
if xM!=0{goto a
}
l9=0
Fn17930(m,34,524303,l9,l9)
a=m.M
xN=m.ExcPending
if xN!=0{goto a
}
if c!=0{*_i32(a,uint32(c)+100)=17
goto bW
}
Fn19439(m,0)
a=m.M
xO=m.ExcPending
if xO!=0{goto a
}
R=c
S=I
T=0
goto e
ht:ma= -1
goto hu
hv:j=c
k=dR
cc=aC
aD=gx
K=I
hz:dS=0
if cc==dS{C=dS
goto aH
}
if aD<0{C=dS
goto aH
}
xR= *_i32(a,uint32(cc))
if xR<=aD{C=dS
goto aH
}
xS= *_i32(a,uint32(cc)+4)
xT= *_i32(a,uint32(xS+aD<<2))
C=xT
aH:xU= *_i32(a,uint32(C)+172)
xV=Fn19609(m,xU)
a=m.M
if xV==0{goto hA
}
hB:cd= *_i32(a,uint32(C)+172)
if cd==0{goto hC
}
mf=12038
yc= *_i32(a,uint32(cd)+16)
if yc==mf{goto bY
}
yd= *_i32(a,uint32(cd))
if yd<2{goto bY
}
*_i32(a,uint32(cd)+8)=0
bY: *_i32(a,uint32(cd)+16)=mf
ye= *_i32(a,uint32(C)+172)
Fn19455(m,ye)
a=m.M
yf=m.ExcPending
if yf!=0{goto a
}
if k==0{goto hD
}
yg= *_i32(a,uint32(k))
mg=yg
hE:if mg<=0{goto z
}
bB=0
hF:dV=0
if k==dV{a9=dV
goto aI
}
if bB<0{a9=dV
goto aI
}
yh= *_i32(a,uint32(k))
if yh<=bB{a9=dV
goto aI
}
yi= *_i32(a,uint32(k)+4)
yj= *_i32(a,uint32(yi+bB<<2))
a9=yj
aI:yk= *_i32(a,uint32(C)+172)
gy=Fn19446(m,yk,a9)
a=m.M
yl=m.ExcPending
if yl!=0{goto a
}
gz= *_i32(a,uint32(C)+172)
dW=0
if gz==dW{ba=dW
goto aJ
}
if gy<0{ba=dW
goto aJ
}
ym= *_i32(a,uint32(gz))
if ym<=gy{ba=dW
goto aJ
}
yn= *_i32(a,uint32(gz)+4)
yo= *_i32(a,uint32(yn+gy<<2))
ba=yo
aJ:if ba==0{goto hG
}
mi=0
mj= *_i32(a,uint32(a9))
yv= *_i32(a,uint32(mj))
if yv&-2!=2{N=j
O=k
P=mi
Q=K
goto f
}
yw= *_i32(a,uint32(ba))
yx= *_i32(a,uint32(yw))
if yx&-2!=2{N=j
O=k
P=mi
Q=K
goto f
}
mk= *_i32(a,uint32(ba)+4)
yy= *_i32(a,uint32(mk))
if yy!=1{goto aK
}
ml= *_i32(a,uint32(a9)+4)
yz= *_i32(a,uint32(ml))
if yz!=0{goto hH
}
hI:zq=Fn19454(m,k,bB,ba)
a=m.M
zr=m.ExcPending
if zr!=0{goto a
}
aK:m9=bB+1
if k==0{goto hJ
}
zw= *_i32(a,uint32(k))
na=zw
hK:if m9<na{bB=m9
goto hF
}
z:gR=aD+1
if cc==0{goto hL
}
zx= *_i32(a,uint32(cc))
nb=zx
hM:if gR<nb{aD=gR
goto hz
}
L=j
bh=k
cn=C
nc=gR
bG=K
goto hw
hA:if j==0{goto hN
}
*_i32(a,uint32(j)+104)=C
*_i32(a,uint32(j)+96)=aD
*_i32(a,uint32(j)+100)=41
mb=0
xX= *_i32(a,uint32(j)+32)
xY=m.T0[xX].(func(*base.Module,int32,int32)int32)(m,mb,j)
a=m.M
xZ=m.ExcPending
if xZ!=0{goto a
}
if xY==0{N=j
O=k
P=mb
Q=K
goto f
}
goto hB
hN:Fn19439(m,k)
a=m.M
xW=m.ExcPending
if xW!=0{goto a
}
R=j
S=K
T=0
goto e
hC:if k==0{goto hO
}
x0= *_i32(a,uint32(k))
mc=x0
hP:if mc<=0{goto z
}
dT=0
ce=dT
hQ:dU=0
if k==dU{cf=dU
goto aL
}
if ce<0{cf=dU
goto aL
}
x1= *_i32(a,uint32(k))
if x1<=ce{cf=dU
goto aL
}
x2= *_i32(a,uint32(k)+4)
x3= *_i32(a,uint32(x2+ce<<2))
cf=x3
aL:x4= *_i32(a,uint32(cf))
x5= *_i32(a,uint32(x4))
if x5&-2!=2{N=j
O=k
P=dT
Q=K
goto f
}
x6= *_i32(a,uint32(cf)+4)
x7= *_i32(a,uint32(x6))
if x7==0{goto hR
}
if j==0{N=j
O=k
P=dT
Q=K
goto f
}
*_i32(a,uint32(j)+104)=C
*_i32(a,uint32(j)+96)=aD
*_i32(a,uint32(j)+100)=46
x9= *_i32(a,uint32(j)+32)
ya=m.T0[x9].(func(*base.Module,int32,int32)int32)(m,0,j)
a=m.M
yb=m.ExcPending
if yb!=0{goto a
}
if ya!=0{goto z
}
N=j
O=k
P=dT
Q=K
goto f
hO:mc= -1
goto hP
hR:md=ce+1
if k==0{goto hS
}
x8= *_i32(a,uint32(k))
me=x8
hT:if me<=md{goto z
}
ce=md
goto hQ
hS:me= -1
goto hT
hD:mg= -1
goto hE
hG:yp= *_i32(a,uint32(a9)+4)
yq= *_i32(a,uint32(yp))
if yq!=1{goto aK
}
if j==0{goto hU
}
*_i32(a,uint32(j)+104)=C
*_i32(a,uint32(j)+96)=aD
*_i32(a,uint32(j)+100)=46
mh=0
ys= *_i32(a,uint32(j)+32)
yt=m.T0[ys].(func(*base.Module,int32,int32)int32)(m,mh,j)
a=m.M
yu=m.ExcPending
if yu!=0{goto a
}
if yt!=0{goto z
}
N=j
O=k
P=mh
Q=K
goto f
hU:Fn19439(m,k)
a=m.M
yr=m.ExcPending
if yr!=0{goto a
}
R=j
S=K
T=0
goto e
hV:if j==0{goto hW
}
*_i32(a,uint32(j)+104)=C
*_i32(a,uint32(j)+96)=aD
*_i32(a,uint32(j)+100)=46
m8=0
zt= *_i32(a,uint32(j)+32)
zu=m.T0[zt].(func(*base.Module,int32,int32)int32)(m,m8,j)
a=m.M
zv=m.ExcPending
if zv!=0{goto a
}
if zu==0{N=j
O=k
P=m8
Q=K
goto f
}
goto aK
hH:aE= *_i32(a,uint32(mk)+4)
aF= *_i32(a,uint32(ml)+4)
gA= *_i32(a,uint32(mj)+8)
if gA!=0{goto hX
}
s=0
hY:gB=0
bb=m.G0
bc=bb+ -64
m.G0=bc
gC=1
if aF==gB{bF=gC
goto A
}
if aE==aF{bF=gC
goto A
}
if aE==0{goto L
}
if aF==0{goto hZ
}
yC= *_i32(a,uint32(aF))
mp=yC
h0:if mp<=0{bF=gC
goto A
}
gD=gB
cg=gB
h1:dX=0
if aF==dX{aG=dX
goto aM
}
if cg<0{aG=dX
goto aM
}
yD= *_i32(a,uint32(aF))
if yD<=cg{aG=dX
goto aM
}
yE= *_i32(a,uint32(aF)+4)
yF= *_i32(a,uint32(yE+cg<<2))
aG=yF
aM:bC=bb+ -48
bd=0
if aG==bd{be=bd
goto r
}
yG= *_i32(a,uint32(aG))
switch yG{case 0:goto h2
case 1:goto h3
default:be=bd
}
r:if be==0{goto L
}
if aE==0{goto h4
}
y0= *_i32(a,uint32(aE))
mF=y0
h5:if mF<=gD{goto L
}
bD=gD
h6:d6=0
if aE==d6{aH=d6
goto aN
}
if bD<0{aH=d6
goto aN
}
y1= *_i32(a,uint32(aE))
if y1<=bD{aH=d6
goto aN
}
y2= *_i32(a,uint32(aE)+4)
y3= *_i32(a,uint32(y2+bD<<2))
aH=y3
aN:bE=bb+ -16
d7=bb+ -32
bf=0
if aH==bf{bg=bf
goto s
}
y4= *_i32(a,uint32(aH))
switch y4{case 0:goto h7
case 1:goto h8
default:bg=bf
}
s:if bg==0{goto L
}
gI=0
if s==gI{gM=gI
goto bZ
}
gJ=bb+ -32
gK=bc
mV=s
h9:mW=int32(*_u8(a,uint32(gJ)))
mX=int32(*_u8(a,uint32(gK)))
if mW==mX{goto ia
}
gM=mW-mX
bZ:if 0<=gM{goto ib
}
m6=bD+1
if aE==0{goto ic
}
zp= *_i32(a,uint32(aE))
m7=zp
id:if m6<m7{bD=m6
goto h6
}
L:bF=0
A:m.G0=bc- -64
if bF==0{goto hV
}
goto hI
hX:yA=int32(*_u8(a,uint32(gA)+1))
yB=int32(*_u8(a,uint32(gA)))
mm=yA|yB<<8
if mm==2{goto ie
}
mn=0
ig:if mm==1{goto ih
}
mo=mn
ii:s=mo
goto hY
ie:mn=16
goto ig
ih:mo=4
goto ii
hZ:mp= -1
goto h0
M:mE=s-cj
if mE!=0{goto ij
}
ik:be=1
goto r
b0:mC= *_i32(a,uint32(gE))
if gF==0{cj=mC
goto M
}
mD=bc+mC-1
yX=int32(*_u8(a,uint32(mD)))
yY=yX|int32(base.Ui32(int32(255))>>(uint(8-gF)%32))
*_u8(a,uint32(mD))=uint8(yY)
yZ= *_i32(a,uint32(gE))
cj=yZ
goto M
h3:yO= *_i32(a,uint32(aG)+4)
ci= *_i32(a,uint32(yO))
d2= *_i32(a,uint32(ci))
if uint32(s)<uint32(d2){be=bd
goto r
}
mw=0
if d2==mw{d3=mw
goto b1
}
if d2!=0{goto il
}
im:mx= *_i32(a,uint32(ci))
yQ= *_i32(a,uint32(ci)+12)
my=yQ&7
if my==0{d3=mx
goto b1
}
mz=bC+mx-1
yR=int32(*_u8(a,uint32(mz)))
yS=yR&(int32(-1)<<(uint(my)%32))
*_u8(a,uint32(mz))=uint8(yS)
yT= *_i32(a,uint32(ci))
d3=yT
b1:mA=s-d3
if mA!=0{goto in
}
io:yU= *_i32(a,uint32(aG)+4)
d4= *_i32(a,uint32(yU)+4)
d5= *_i32(a,uint32(d4))
if uint32(s)<uint32(d5){be=bd
goto r
}
mB=0
if d5==mB{cj=mB
goto M
}
if d5!=0{goto ip
}
iq:yW= *_i32(a,uint32(d4)+12)
gE=d4
gF=yW&7
goto b0
h2:ch= *_i32(a,uint32(aG)+4)
dY= *_i32(a,uint32(ch))
if uint32(s)<uint32(dY){be=bd
goto r
}
mq=0
if dY==mq{dZ=mq
goto b2
}
if dY!=0{goto ir
}
is:mr= *_i32(a,uint32(ch))
yI= *_i32(a,uint32(ch)+12)
ms=yI&7
if ms==0{dZ=mr
goto b2
}
mt=bC+mr-1
yJ=int32(*_u8(a,uint32(mt)))
yK=yJ&(int32(-1)<<(uint(ms)%32))
*_u8(a,uint32(mt))=uint8(yK)
yL= *_i32(a,uint32(ch))
dZ=yL
b2:mu=s-dZ
if mu!=0{goto it
}
iu:d0= *_i32(a,uint32(aG)+4)
d1= *_i32(a,uint32(d0))
if uint32(s)<uint32(d1){be=bd
goto r
}
mv=0
if d1==mv{cj=mv
goto M
}
if d1!=0{goto iv
}
iw:yN= *_i32(a,uint32(d0)+12)
gE=d0
gF=yN&7
goto b0
ir:yH= *_i32(a,uint32(ch)+8)
base.MemoryCopy(m,bC,yH,dY)
goto is
it:base.MemoryFill(m,bC+dZ,int32(0),mu)
goto iu
iv:yM= *_i32(a,uint32(d0)+8)
base.MemoryCopy(m,bc,yM,d1)
goto iw
il:yP= *_i32(a,uint32(ci)+8)
base.MemoryCopy(m,bC,yP,d2)
goto im
in:base.MemoryFill(m,bC+d3,int32(0),mA)
goto io
ip:yV= *_i32(a,uint32(d4)+8)
base.MemoryCopy(m,bc,yV,d5)
goto iq
ij:base.MemoryFill(m,bc+cj,int32(255),mE)
goto ik
h4:mF= -1
goto h5
N:mU=s-cm
if mU!=0{goto ix
}
iy:bg=1
goto s
b3:mS= *_i32(a,uint32(gG))
if gH==0{cm=mS
goto N
}
mT=d7+mS-1
zl=int32(*_u8(a,uint32(mT)))
zm=zl|int32(base.Ui32(int32(255))>>(uint(8-gH)%32))
*_u8(a,uint32(mT))=uint8(zm)
zn= *_i32(a,uint32(gG))
cm=zn
goto N
h8:zc= *_i32(a,uint32(aH)+4)
cl= *_i32(a,uint32(zc))
ec= *_i32(a,uint32(cl))
if uint32(s)<uint32(ec){bg=bf
goto s
}
mM=0
if ec==mM{ed=mM
goto b4
}
if ec!=0{goto iz
}
iA:mN= *_i32(a,uint32(cl))
ze= *_i32(a,uint32(cl)+12)
mO=ze&7
if mO==0{ed=mN
goto b4
}
mP=bE+mN-1
zf=int32(*_u8(a,uint32(mP)))
zg=zf&(int32(-1)<<(uint(mO)%32))
*_u8(a,uint32(mP))=uint8(zg)
zh= *_i32(a,uint32(cl))
ed=zh
b4:mQ=s-ed
if mQ!=0{goto iB
}
iC:zi= *_i32(a,uint32(aH)+4)
ee= *_i32(a,uint32(zi)+4)
ef= *_i32(a,uint32(ee))
if uint32(s)<uint32(ef){bg=bf
goto s
}
mR=0
if ef==mR{cm=mR
goto N
}
if ef!=0{goto iD
}
iE:zk= *_i32(a,uint32(ee)+12)
gG=ee
gH=zk&7
goto b3
h7:ck= *_i32(a,uint32(aH)+4)
d8= *_i32(a,uint32(ck))
if uint32(s)<uint32(d8){bg=bf
goto s
}
mG=0
if d8==mG{d9=mG
goto b5
}
if d8!=0{goto iF
}
iG:mH= *_i32(a,uint32(ck))
y6= *_i32(a,uint32(ck)+12)
mI=y6&7
if mI==0{d9=mH
goto b5
}
mJ=bE+mH-1
y7=int32(*_u8(a,uint32(mJ)))
y8=y7&(int32(-1)<<(uint(mI)%32))
*_u8(a,uint32(mJ))=uint8(y8)
y9= *_i32(a,uint32(ck))
d9=y9
b5:mK=s-d9
if mK!=0{goto iH
}
iI:ea= *_i32(a,uint32(aH)+4)
eb= *_i32(a,uint32(ea))
if uint32(s)<uint32(eb){bg=bf
goto s
}
mL=0
if eb==mL{cm=mL
goto N
}
if eb!=0{goto iJ
}
iK:zb= *_i32(a,uint32(ea)+12)
gG=ea
gH=zb&7
goto b3
iF:y5= *_i32(a,uint32(ck)+8)
base.MemoryCopy(m,bE,y5,d8)
goto iG
iH:base.MemoryFill(m,bE+d9,int32(0),mK)
goto iI
iJ:za= *_i32(a,uint32(ea)+8)
base.MemoryCopy(m,d7,za,eb)
goto iK
iz:zd= *_i32(a,uint32(cl)+8)
base.MemoryCopy(m,bE,zd,ec)
goto iA
iB:base.MemoryFill(m,bE+ed,int32(0),mQ)
goto iC
iD:zj= *_i32(a,uint32(ee)+8)
base.MemoryCopy(m,d7,zj,ef)
goto iE
ix:base.MemoryFill(m,d7+cm,int32(255),mU)
goto iy
ia:gL=1
mY=mV-gL
if mY!=0{gJ=gJ+gL
gK=gK+gL
mV=mY
goto h9
}
gM=gI
goto bZ
ib:eg=0
if s==eg{gQ=eg
goto b6
}
gN=bb+ -16
gO=bb+ -48
mZ=s
iL:m0=int32(*_u8(a,uint32(gN)))
m1=int32(*_u8(a,uint32(gO)))
if m0==m1{goto iM
}
gQ=m0-m1
b6:if 0<gQ{bF=eg
goto A
}
m3=1
m4=cg+m3
if aF==0{goto iN
}
zo= *_i32(a,uint32(aF))
m5=zo
iO:if m5<=m4{bF=m3
goto A
}
gD=bD
cg=m4
goto h1
iM:gP=1
m2=mZ-gP
if m2!=0{gN=gN+gP
gO=gO+gP
mZ=m2
goto iL
}
gQ=eg
goto b6
iN:m5= -1
goto iO
ic:m7= -1
goto id
hW:Fn19439(m,k)
a=m.M
zs=m.ExcPending
if zs!=0{goto a
}
R=j
S=K
T=0
goto e
hJ:na= -1
goto hK
hL:nb= -1
goto hM
hx:if gS==0{goto iP
}
zy= *_i32(a,uint32(gS))
nd=zy
iQ:if nd<=0{N=L
O=bh
P=1
Q=bG
goto f
}
gT=0
co=gT
iR:gU= *_i32(a,uint32(cn)+172)
eh=0
if gU==eh{bH=eh
goto aO
}
if co<0{bH=eh
goto aO
}
zz= *_i32(a,uint32(gU))
if zz<=co{bH=eh
goto aO
}
zA= *_i32(a,uint32(gU)+4)
zB= *_i32(a,uint32(zA+co<<2))
bH=zB
aO:zC= *_i32(a,uint32(bH))
zD= *_i32(a,uint32(zC))
if zD&-2!=2{N=L
O=bh
P=gT
Q=bG
goto f
}
zE= *_i32(a,uint32(bH)+4)
zF= *_i32(a,uint32(zE))
if zF!=0{goto aP
}
zG=Fn19446(m,bh,bH)
a=m.M
zH=m.ExcPending
if zH!=0{goto a
}
if zG<0{goto aP
}
if L==0{N=L
O=bh
P=gT
Q=bG
goto f
}
*_i32(a,uint32(L)+104)=cn
*_i32(a,uint32(L)+96)=nc
*_i32(a,uint32(L)+100)=46
zI= *_i32(a,uint32(L)+32)
zJ=m.T0[zI].(func(*base.Module,int32,int32)int32)(m,0,L)
a=m.M
zK=m.ExcPending
if zK!=0{goto a
}
if zJ!=0{goto aP
}
Fn19439(m,bh)
a=m.M
zL=m.ExcPending
if zL!=0{goto a
}
R=L
S=bG
T=0
goto e
iP:nd= -1
goto iQ
aP:ne=co+1
nf= *_i32(a,uint32(cn)+172)
if nf==0{goto iS
}
zM= *_i32(a,uint32(nf))
ng=zM
iT:if ne<ng{co=ne
goto iR
}
goto hy
iS:ng= -1
goto iT
}
func Fn25908(m*base.Module,l0 int32,l1 int32){a:=m.M
var g1,g2,qO,qP,bH,qQ,dj,bI,g3,dk,dl,b,qR,dm,g4,qS int32
var qT,qU,qV,i,qW,qX,qY,g5,qZ,q0,bJ,g6,q1,bK,g7,q2 int32
var q3,g8,q4,dn,q5,do,R,q6,q7,q8,dp,q9,ra,rb,rc,rd int32
var g9,re,ha,hb,rf,rg,rh,ri,rj,rk,rl,rm,rn,ro,rp,rq int32
var rr,rs,rt,ru,rv,rw,rx,ry,rz,rA,rB,rC,dq,hc,hd,he int32
var dr,bL,rD,rE,p,rF,rG,g,at,h,hf,q,l,F,G,rH int32
var hg,hh,bM,rI,hi,hj,hk,rJ,hl,hm,hn,rK,ho,hp,hq,hr int32
var rL,hs,ht,hu,rM,hv,hw,hx,rN,hy,hz,hA,rO,hB,rP,hC int32
var S,hD,L,hE,hF,au,aY,av,rQ,hG,hH,ds,rR,hI,hJ,hK int32
var rS,hL,hM,rT,rU,hN,aw,hO,bN,bO,dt,bP,rV,hP,hQ,du int32
var hR,rW,rX,hS,aZ,a0,hT,bQ,bR,hU,hV,r,s,t,N,hW int32
var rY,dv,dw,hX,rZ,r0,r1,c,a1,r2,j,dx,hY,r3,r4,r5 int32
var bS,a2,hZ,T,r6,U,dy,ax,r7,h0,h1,dz,dA,dB,dC,r8 int32
var h2,h3,h4,dD,dE,bT,bU,r9,h5,sa,h6,h7,a3,sb,sc,sd int32
var se,h8,h9,ia,dF,a4,a5,sf,ib,sg,ic,sh,id,ie,ig,ih int32
var ii,dG,V,W,si,ij,sj,ik,sk,il,sl,im,sm,in,sn,io int32
var ip,a6,bV,so,sp,sq,bW,sr,dH,ss,iq,ir,is,dI,bX,st int32
var su,it,sv,a7,sw,sx,sy,iu,ay,dJ,O,H,dK,X,sz,dL int32
var Y,sA,iv,iw,sB,ix,iy,sC,iz,iA,sD,iB,iC,sE,iD,iE int32
var sF,iF,iG,sG,sH,iH,a8,az,dM,bY,bZ,sI,iI,sJ,iJ,iK int32
var sK,iL,iM,sL,sM,iN,iO,b0,b1,dN,sN,iP,iQ,sO,sP,iR int32
var iS,u,v,sQ,iT,iU,dO,iV,sR,a9,sS,iW,sT,sU,sV,b2 int32
var iX,w,iY,iZ,sW,sX,i0,sY,i1,sZ,i2,i3,s0,i4,s1,i5 int32
var s2,i6,s3,i7,i8,i9,ja,ba,jb,jc,s4,s5,jd,s6,b3,dP int32
var x,je,jf,jg,s7,jh,s8,ji,dQ,jj,jk,s9,aA,jl,b4,dR int32
var jm,jn,jo,jp,dS,jq,jr,js,b5,jt,ju,jv,dT,dU,jw,jx int32
var jy,jz,jA,jB,jC,jD,ta,b6,jE,jF,b7,dV,dW,jG,dX,dY int32
var jH,aB,dZ,jI,tb,jJ,jK,jL,jM,jN,jO,jP,jQ,jR,bb,d0 int32
var d1,jS,d2,d3,tc,td,jT,aC,d4,jU,te,jV,jW,d5,jX,tf int32
var jY,jZ,j0,tg,d6,th,ai,ti,aD,tj,y,j1,tk,j2,tl,j3 int32
var tm,j4,tn,j5,to,tp,j6,j7,aj,tq,tr,ts,I,j8,tt,tu int32
var j9,tv,tw,ka,kb,tx,kc,Z,ty,kd,z,ke,kf,tz,tA,kg int32
var tB,kh,tC,ki,kj,tD,kk,tE,kl,tF,km,tG,kn,ko,kp,bc int32
var kq,kr,ks,tH,tI,kt,bd,ku,tJ,kv,kw,tK,kx,ky,d7,tL int32
var tM,be,b8,tN,aa,tO,kz,ak,kA,tP,b9,tQ,d8,kB,tR,tS int32
var kC,tT,tU,kD,tV,tW,kE,kF,kG,ca,kH,tX,tY,kI,kJ,A int32
var kK,tZ,ab,t0,kL,t1,t2,kM,t3,t4,kN,t5,t6,kO,t7,t8 int32
var kP,t9,ua,kQ,ub,uc,kR,ud,ue,kS,kT,kU,bf,kV,uf,kW int32
var ug,kX,kY,uh,ui,kZ,ac,uj,k0,al,k1,uk,cb,ul,k2,k3 int32
var um,un,k4,uo,up,k5,k6,uq,ur,k7,k8,k9,cc,la,us,ut int32
var lb,lc,B,ld,uu,ad,uv,le,uw,ux,lf,uy,uz,lg,uA,uB int32
var lh,uC,uD,li,uE,uF,lj,lk,uG,uH,ll,uI,uJ,lm,ln,lo int32
var bg,lp,uK,lq,uL,lr,ls,uM,uN,lt,lu,uO,ae,d9,k,uP int32
var lv,C,lw,lx,uQ,uR,ly,lz,uS,lA,uT,lB,uU,lC,uV,lD int32
var uW,lE,uX,lF,lG,lH,lI,bh,lJ,uY,uZ,lK,lL,D,lM,lN int32
var u0,u1,lO,u2,lP,u3,lQ,u4,lR,u5,lS,u6,lT,u7,lU,lV int32
var lW,lX,bi,lY,u8,u9,lZ,l2,am,va,l3,vb,l4,vc,l5,vd int32
var l6,l7,bj,ve,vf,l8,an,vg,l9,vh,ma,vi,mb,vj,mc,md int32
var bk,vk,vl,vm,me,vn,aE,vo,cd,mf,ao,mg,vp,ce,vq,mh int32
var vr,vs,mi,vt,vu,mj,vv,vw,mk,ml,mm,mn,mo,cf,vx,vy int32
var mp,mq,vz,ea,eb,mr,ms,ap,mt,vA,cg,vB,mu,vC,vD,mv int32
var mw,vE,vF,mx,vG,vH,my,mz,mA,mB,ch,vI,vJ,mC,ec,mD int32
var mE,mF,E,mG,vK,af,vL,mH,vM,vN,mI,mJ,vO,vP,mK,vQ int32
var vR,mL,vS,vT,mM,vU,vV,mN,vW,vX,mO,vY,vZ,mP,mQ,mR int32
var mS,bl,v0,mT,v1,mU,mV,v2,v3,mW,mX,v4,v5,v6,v7,ci int32
var mY,aF,v8,ed,mZ,m0,m1,aG,ee,m2,v9,m3,m4,wa,wb,wc int32
var bm,wd,m5,we,m6,wf,wg,m7,m8,aH,wh,m9,wi,wj,wk,na int32
var nb,ag,nc,wl,nd,ne,wm,bn,ef,wn,wo,nf,ng,nh,wp,ni int32
var wq,nj,wr,ws,nk,wt,nl,wu,cj,nm,eg,bo,ah,aq,wv,ww int32
var eh,wx,ei,ej,ek,nn,no,wy,np,el,em,en,wz,ck,eo,nq int32
var cl,ep,nr,eq,er,wA,cm,es,ns,nt,wB,cn,et,eu,co,cp int32
var cq,cr,wC,bp,wD,bq,wE,cs,ev,br,ew,ct,ex,ey,cu,cv int32
var cw,wF,bs,wG,bt,wH,cx,ez,nu,wI,eA,wJ,nv,eB,wK,eC int32
var f,P,e,nw,nx,ny,nz,bu,nA,eD,nB,nC,nD,nE,nF,nG int32
var nH,nI,nJ,nK,nL,nM,eE,nN,nO,nP,eF,nQ,nR,nS,nT,nU int32
var nV,nW,nX,Q,o,d,bv,eG,eH,eI,nY,nZ,n0,J,K,wL int32
var n1,wM,n2,wN,n3,wO,n4,wP,n5,wQ,n6,wR,n7,wS,eJ,eK int32
var eL,n8,n9,oa,eM,eN,ob,wT,eO,oc,od,oe,cy,cz,eP,eQ int32
var eR,of,og,wU,cA,eS,wV,wW,oh,oi,oj,ok,ol,om,on,oo int32
var aI,aJ,aK,wX,eT,wY,wZ,eU,w0,eV,w1,w2,w3,w4,w5,w6 int32
var w7,w8,cB,op,cC,eW,eX,eY,oq,or,os,aL,aM,ot,eZ,ou int32
var e0,ov,e1,ow,e2,ox,oy,oz,oA,oB,oC,oD,oE,e3,e4,e5 int32
var e6,oF,oG,oH,oI,oJ,e7,e8,oK,e9,oL,oM,oN,fa,oO,oP int32
var oQ,cD,fb,fc,oR,oS,fd,fe,ff,fg,w9,xa,fh,oT,oU,cE int32
var cF,cG,oV,aN,cH,ar,xb,oW,oX,fi,bw,cI,fj,cJ,xc,cK int32
var xd,xe,fk,xf,xg,xh,fl,xi,xj,xk,cL,xl,xm,xn,bx,oY int32
var oZ,o0,fm,fn,fo,fp,o1,xo,xp,xq,cM,o2,cN,xr,cO,xs int32
var o3,fq,fr,fs,ft,xt,xu,fu,o4,o5,cP,cQ,cR,o6,cS,aO int32
var by,xv,fv,fw,fx,xw,fy,o7,o8,aP,aQ,aR,o9,xx,xy,as int32
var xz,xA,xB,xC,fz,xD,xE,xF,fA,xG,xH,xI,cT,fB,fC,fD int32
var pa,pb,pc,pd,pe,fE,fF,fG,xJ,xK,bz,xL,pf,pg,ph,pi int32
var bA,bB,bC,pj,pk,xM,xN,xO,bD,xP,pl,pm,pn,po,pp,cU int32
var cV,cW,cX,pq,xQ,aS,xR,xS,xT,xU,xV,xW,xX,bE,pr,cY int32
var xY,fH,fI,fJ,xZ,fK,ps,pt,cZ,pu,c0,c1,x0,x1,bF,fL int32
var x2,x3,fM,pv,pw,px,py,fN,c2,fO,fP,fQ,pz,pA,fR,fS int32
var fT,x4,x5,fU,pB,pC,fV,fW,c3,fX,fY,pD,fZ,f0,pE,f1 int32
var f2,f3,x6,x7,x8,f4,pF,pG,c4,bG,c5,pH,c6,c7,c8,x9 int32
var f5,c9,pI,f6,f7,pJ,pK,aT,aU,aV,pL,ya,yb,yc,f8,yd int32
var ye,yf,f9,yg,yh,yi,ga,yj,yk,yl,da,gb,gc,gd,pM,db int32
var ym,ge,gf,pN,gg,gh,pO,pP,dc,pQ,dd,de,yn,yo,gi,gj int32
var yp,yq,gk,pR,pS,pT,pU,gl,df,gm,gn,gp,pV,pW,gq,gr int32
var gs,yr,ys,gt,pX,pY,gu,gv,gw,gx,dg,gy,gz,gA,gB,gC int32
var gD,gE,pZ,yt,gF,p0,p1,gG,p2,p3,p4,gH,p5,p6,p7,gI int32
var p8,p9,qa,qb,gJ,qc,qd,dh,aW,gK,qe,qf,qg,qh,gL,gM int32
var gN,qi,yu,yv,yw,di,qj,qk,ql,qm,gO,gP,gQ,gR,gS,gT int32
var gU,gV,qn,yx,gW,qo,qp,gX,qq,qr,qs,gY,qt,qu,qv,gZ int32
var qw,qx,qy,qz,yy,aX,qA,n,yz,yA,qB,yB,yC,yD,qC,qD int32
var yE,yF,yG,qE,yH,qF,yI,qG,yJ,yK,yL,yM,yN,qH,qI,qJ int32
var qK,qL,g0,qM,qN int32
_,_,_,_,_,_,_,_=tb,te,wC,wD,wE,wF,wG,wH
g1=0
if l0==g1{goto E
}
g2=1
if l0==0{bH=g2
goto F
}
qO=int32(*_u8(a,uint32(l0)+436))
if qO==0{bH=g2
goto F
}
qP= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=qP|2
bH=7
F:if bH<=0{goto E
}
qQ= *_i32(a,uint32(l0)+364)
dj=l0
bI=l1
g3=qQ
dk=bH
dl=g1
aa:if g3!=0{goto ab
}
qJ=dj
qK=bI
qL=0
g0=dk
qM=dl
ac:qN=qM+1
if qN!=g0{dj=qJ
bI=qK
g3=qL
dk=g0
dl=qN
goto aa
}
E:return
ab:b=dj
qR=bI
dm=bI
g4=0
qS=dk
qT=dl
ad:qU= *_i32(a,uint32(dm))
qV=m.G0
i=qV-16
m.G0=i
if b==0{goto j
}
qW= *_i32(a,uint32(b)+384)
if qW!=0{goto v
}
qX=int32(*_u8(a,uint32(b)+437))
if qX!=0{goto v
}
qY=int32(*_u8(a,uint32(b)+217))
if qY&4==0{goto ae
}
g5= *_i32(a,uint32(b)+360)
qZ=int32(*_u8(a,uint32(b)+441))
q0=int32(*_u8(a,uint32(b)+444))
bJ=qZ*q0
if 8<=uint32(bJ){goto af
}
g6=int32(uint32(bJ*g5+7)>>3)
ag: *_u8(a,uint32(b)+446)=uint8(bJ)
q1=int32(*_u8(a,uint32(b)+442))
*_u8(a,uint32(b)+447)=uint8(q1)
bK=g6+1
g7=Fn25826(m,b,bK)
a=m.M
q2=m.ExcPending
if q2!=0{goto a
}
q3=0
*_u8(a,uint32(g7))=uint8(q3)
*_i32(a,uint32(b)+396)=g7
g8=int32(*_u8(a,uint32(b)+438))
q4= *_i32(a,uint32(b)+364)
if q4==1{goto ah
}
dn=g8
ai:q5= *_i32(a,uint32(b)+360)
if q5==1{goto aj
}
do=dn
ak:if do!=0{goto al
}
R=8
am: *_u8(a,uint32(b)+438)=uint8(R)
if uint32(R)<16{goto G
}
q6= *_i32(a,uint32(b)+400)
if q6!=0{goto H
}
q7=Fn25826(m,b,bK)
a=m.M
q8=m.ExcPending
if q8!=0{goto a
}
*_i32(a,uint32(b)+400)=q7
dp=1
if uint32(int32(uint32(R)>>5)&dp+int32(uint32(R)>>7)+int32(uint32(R)>>4)&dp+int32(uint32(R)>>6)&dp)<2{goto H
}
q9=Fn25826(m,b,bK)
a=m.M
ra=m.ExcPending
if ra!=0{goto a
}
*_i32(a,uint32(b)+404)=q9
H:if uint32(R)<32{goto G
}
rb=Fn25825(m,b,bK)
a=m.M
rc=m.ExcPending
if rc!=0{goto a
}
*_i32(a,uint32(b)+392)=rb
G:rd=int32(*_u8(a,uint32(b)+436))
if rd!=0{goto an
}
rg= *_i32(a,uint32(b)+364)
*_i32(a,uint32(b)+368)=rg
ao:rh= *_i32(a,uint32(b)+360)
*_i32(a,uint32(b)+372)=rh
v:ri=int32(*_u8(a,uint32(b)+436))
if ri==0{goto k
}
rj=int32(*_u8(a,uint32(b)+224))
if rj&2==0{goto k
}
rk=int32(*_u8(a,uint32(b)+437))
switch rk{case 0:goto ap
case 1:goto aq
case 2:goto ar
case 3:goto as
case 4:goto at
case 5:goto au
case 6:goto av
default:}
k:rC=int32(*_u8(a,uint32(b)+439))
*_u8(a,uint32(i)+12)=uint8(rC)
dq= *_i32(a,uint32(b)+372)
*_i32(a,uint32(i)+4)=dq
hc=int32(*_u8(a,uint32(b)+444))
*_u8(a,uint32(i)+14)=uint8(hc)
hd=int32(*_u8(a,uint32(b)+441))
*_u8(a,uint32(i)+13)=uint8(hd)
he=hd*hc
*_u8(a,uint32(i)+15)=uint8(he)
dr=he&255
if 8<=uint32(dr){goto aw
}
bL=int32(uint32(dq*dr+7)>>3)
ax: *_i32(a,uint32(i)+8)=bL
if bL!=0{goto ay
}
az:rE=int32(*_u8(a,uint32(b)+436))
if rE==0{goto q
}
p=int32(*_u8(a,uint32(b)+437))
if 5<uint32(p){goto q
}
rF=int32(*_u8(a,uint32(b)+224))
if rF&2==0{goto q
}
rG= *_i32(a,uint32(b)+396)
g=rG+1
if p<=5{goto aA
}
aB:rZ= *_i32(a,uint32(i)+4)
if rZ!=0{goto q
}
Fn25920(m,b)
a=m.M
r0=m.ExcPending
if r0!=0{goto a
}
j:m.G0=i+16
qH=g4+1
qI= *_i32(a,uint32(b)+364)
if uint32(qH)<uint32(qI){dm=dm+4
g4=qH
goto ad
}
qJ=b
qK=qR
qL=qI
g0=qS
qM=qT
goto ac
I:Fn25806(m,b,8649124)
a=m.M
yN=m.ExcPending
if yN!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ae:Fn25806(m,b,8434460)
a=m.M
yM=m.ExcPending
if yM!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
af:g6=g5*int32(uint32(bJ)>>3)
goto ag
a:return
ah:dn=g8&31
goto ai
aj:do=dn&47
goto ak
al:R=do
goto am
an:g9= *_i32(a,uint32(b)+364)
re=int32(*_u8(a,uint32(b)+224))
if re&2!=0{*_i32(a,uint32(b)+368)=g9
goto ao
}
ha=7
hb=3
*_i32(a,uint32(b)+368)=int32(uint32(g9+ha)>>(uint(hb)%32))
rf= *_i32(a,uint32(b)+360)
*_i32(a,uint32(b)+372)=int32(uint32(rf+ha)>>(uint(hb)%32))
goto v
av:rA=int32(*_u8(a,uint32(b)+384))
if rA&1!=0{goto k
}
Fn25920(m,b)
a=m.M
rB=m.ExcPending
if rB!=0{goto a
}
goto j
au:rx=int32(*_u8(a,uint32(b)+384))
if rx&1==0{goto aC
}
aD:Fn25920(m,b)
a=m.M
rz=m.ExcPending
if rz!=0{goto a
}
goto j
at:rv= *_i32(a,uint32(b)+384)
if rv&3==2{goto k
}
Fn25920(m,b)
a=m.M
rw=m.ExcPending
if rw!=0{goto a
}
goto j
as:rs=int32(*_u8(a,uint32(b)+384))
if rs&3==0{goto aE
}
aF:Fn25920(m,b)
a=m.M
ru=m.ExcPending
if ru!=0{goto a
}
goto j
ar:rq= *_i32(a,uint32(b)+384)
if rq&7==4{goto k
}
Fn25920(m,b)
a=m.M
rr=m.ExcPending
if rr!=0{goto a
}
goto j
aq:rn=int32(*_u8(a,uint32(b)+384))
if rn&7==0{goto aG
}
aH:Fn25920(m,b)
a=m.M
rp=m.ExcPending
if rp!=0{goto a
}
goto j
ap:rl=int32(*_u8(a,uint32(b)+384))
if rl&7==0{goto k
}
Fn25920(m,b)
a=m.M
rm=m.ExcPending
if rm!=0{goto a
}
goto j
aG:ro= *_i32(a,uint32(b)+360)
if 4<uint32(ro){goto k
}
goto aH
aE:rt= *_i32(a,uint32(b)+360)
if 2<uint32(rt){goto k
}
goto aF
aC:ry= *_i32(a,uint32(b)+360)
if 1<uint32(ry){goto k
}
goto aD
aw:bL=int32(uint32(dr)>>3)*dq
goto ax
ay:rD= *_i32(a,uint32(b)+396)
base.MemoryCopy(m,rD+1,qU,bL)
goto az
q:r1= *_i32(a,uint32(b)+224)
if r1!=0{goto aI
}
aJ:mX=int32(*_u8(a,uint32(i)+15))
v4=int32(*_u8(a,uint32(b)+442))
if mX!=v4{goto I
}
v5=int32(*_u8(a,uint32(b)+447))
if mX!=v5{goto I
}
v6=int32(*_u8(a,uint32(b)+744))
if v6&4==0{goto l
}
v7=int32(*_u8(a,uint32(b)+748))
if v7!=64{goto l
}
ci=int32(*_u8(a,uint32(i)+12))
if ci&2==0{nl=ci
goto aK
}
mY= *_i32(a,uint32(b)+396)
aF= *_i32(a,uint32(i)+4)
v8=int32(*_u8(a,uint32(i)+13))
switch v8-8{case 0:goto aL
default:case 8:goto aM
}
l:wt=int32(*_u8(a,uint32(i)+12))
nl=wt
aK:if nl&255!=3{goto b
}
wu= *_i32(a,uint32(b)+428)
if wu<0{goto b
}
cj=i+4
nm=int32(*_u16(a,uint32(b)+424))
if nm==0{goto b
}
eg=int32(*_u8(a,uint32(cj)+9))
if int32(1)<<(uint(eg)%32)<=nm{goto b
}
if base.I32_popcnt(eg)!=1{goto b
}
bo= *_i32(a,uint32(b)+396)
ah= *_i32(a,uint32(cj)+4)
aq=bo+ah
wv= *_i32(a,uint32(cj))
ww=int32(*_u8(a,uint32(cj)+11))
eh=(0-wv*ww)&7
switch base.I32_ctz(eg){case 0:goto aN
case 1:goto aO
case 2:goto aP
case 3:goto aQ
default:}
b:eB=i+4
wK=int32(*_u8(a,uint32(eB)+11))
eC=wK+7
f= *_i32(a,uint32(b)+396)
P=int32(*_u8(a,uint32(b)+438))
e= *_i32(a,uint32(eB)+4)
if 33554431<=uint32(e){goto aR
}
nw= -257
if P&8==0{Q=nw
o=P
goto o
}
if P==8{Q=nw
o=P
goto o
}
if e==0{goto aS
}
nx=e&3
ny=0
if 4<=uint32(e){goto aT
}
nO=f
nP=ny
aU:eF=nO+1
nQ=nx
nR=nP
aV:nS=int32(*_i8(a,uint32(eF)))
nT=nS&255
if nS<0{goto aW
}
nU=nT
aX:nV=nU+nR
nW=1
nX=nQ-nW
if nX!=0{eF=eF+nW
nQ=nX
nR=nV
goto aV
}
Q=nV
o=P
o:d=int32(uint32(eC)>>3)
if o==16{goto aY
}
if o&16==0{aN=Q
cH=f
goto J
}
cC= *_i32(a,uint32(b)+400)
eW=1
*_u8(a,uint32(cC))=uint8(eW)
eX=f+eW
eY=cC+eW
if d==0{goto aZ
}
oq=3
or=d&oq
if uint32(d-1)<uint32(oq){goto a0
}
os=0
aL=eX
aM=eY
ot=d&60
a1:eZ=int32(*_i8(a,uint32(aL)))
*_u8(a,uint32(aM))=uint8(eZ)
ou=1
e0=int32(*_i8(a,uint32(aL+ou)))
*_u8(a,uint32(aM+ou))=uint8(e0)
ov=2
e1=int32(*_i8(a,uint32(aL+ov)))
*_u8(a,uint32(aM+ov))=uint8(e1)
ow=3
e2=int32(*_i8(a,uint32(aL+ow)))
*_u8(a,uint32(aM+ow))=uint8(e2)
ox=e2&255
if e2<0{goto a2
}
oy=ox
a3:oz=e1&255
if e1<0{goto a4
}
oA=oz
a5:oB=e0&255
if e0<0{goto a6
}
oC=oB
a7:oD=eZ&255
if eZ<0{goto a8
}
oE=oD
a9:e3=oy+(oA+(oC+(oE+os)))
e4=4
e5=aL+e4
e6=aM+e4
oF=ot-e4
if oF!=0{os=e3
aL=e5
aM=e6
ot=oF
goto a1
}
if or==0{cD=e3
fb=e5
fc=e6
goto K
}
oG=e3
oH=e5
oI=e6
ba:oJ=oG
e7=oH
e8=oI
oK=or
bb:e9=int32(*_i8(a,uint32(e7)))
*_u8(a,uint32(e8))=uint8(e9)
oL=e9&255
if e9<0{goto bc
}
oM=oL
bd:oN=oM+oJ
fa=1
oO=e7+fa
oP=e8+fa
oQ=oK-fa
if oQ!=0{oJ=oN
e7=oO
e8=oP
oK=oQ
goto bb
}
cD=oN
fb=oO
fc=oP
K:if uint32(e)<=uint32(d){cG=cD
goto L
}
oR=1
oS=cD
fd=fb
fe=fc
ff=d+oR
fg=f+oR
be:w9=int32(*_u8(a,uint32(fd)))
xa=int32(*_u8(a,uint32(fg)))
fh=w9-xa
*_u8(a,uint32(fe))=uint8(fh)
oT=fh&255
if base.I32_extend8_s(fh)<0{goto bf
}
oU=oT
bg:cE=oU+oS
if uint32(Q)<uint32(cE){cG=cE
goto L
}
cF=1
if uint32(ff)<uint32(e){oS=cE
fd=fd+cF
fe=fe+cF
ff=ff+cF
fg=fg+cF
goto be
}
cG=cE
L:if uint32(Q)<=uint32(cG){aN=Q
cH=f
goto J
}
oV= *_i32(a,uint32(b)+404)
if oV!=0{goto bh
}
bi:aN=cG
cH=cC
J:if o==32{goto bj
}
if o&32==0{cS=cH
aO=aN
goto M
}
cN= *_i32(a,uint32(b)+400)
xr=2
*_u8(a,uint32(cN))=uint8(xr)
if e==0{goto bk
}
cO=1
xs= *_i32(a,uint32(b)+392)
o3=0
fq=xs+cO
fr=f+cO
fs=cN+cO
ft=e-cO
bl:xt=int32(*_u8(a,uint32(fr)))
xu=int32(*_u8(a,uint32(fq)))
fu=xt-xu
*_u8(a,uint32(fs))=uint8(fu)
o4=fu&255
if base.I32_extend8_s(fu)<0{goto bm
}
o5=o4
bn:cP=o5+o3
if uint32(aN)<uint32(cP){cR=cP
goto N
}
cQ=1
if ft!=0{o3=cP
fq=fq+cQ
fr=fr+cQ
fs=fs+cQ
ft=ft-cQ
goto bl
}
cR=cP
N:if uint32(aN)<=uint32(cR){cS=cH
aO=aN
goto M
}
o6= *_i32(a,uint32(b)+404)
if o6!=0{goto bo
}
bp:cS=cN
aO=cR
M:if o==64{goto bq
}
if o&64==0{c6=cS
c7=aO
goto O
}
cY= *_i32(a,uint32(b)+400)
xY=3
*_u8(a,uint32(cY))=uint8(xY)
fH=1
fI=f+fH
fJ=cY+fH
xZ= *_i32(a,uint32(b)+392)
fK=xZ+fH
ps=0
switch d{case 0:fW=fK
c3=d
fX=fI
fY=fJ
goto P
case 1:pA=ps
fR=fK
fS=fI
fT=fJ
goto br
default:}
pt=ps
cZ=fK
pu=d&62
c0=fI
c1=fJ
bs:x0=int32(*_u8(a,uint32(c0)))
x1=int32(*_u8(a,uint32(cZ)))
bF=1
fL=x0-int32(uint32(x1)>>(uint(bF)%32))
*_u8(a,uint32(c1))=uint8(fL)
x2=int32(*_u8(a,uint32(c0+bF)))
x3=int32(*_u8(a,uint32(cZ+bF)))
fM=x2-int32(uint32(x3)>>(uint(bF)%32))
*_u8(a,uint32(c1+bF))=uint8(fM)
pv=fM&255
if base.I32_extend8_s(fM)<0{goto bt
}
pw=pv
bu:px=fL&255
if base.I32_extend8_s(fL)<0{goto bv
}
py=px
bw:fN=pw+(py+pt)
c2=2
fO=c0+c2
fP=c1+c2
fQ=cZ+c2
pz=pu-c2
if pz!=0{pt=fN
cZ=fQ
pu=pz
c0=fO
c1=fP
goto bs
}
if eC&8==0{fW=fQ
c3=fN
fX=fO
fY=fP
goto P
}
pA=fN
fR=fQ
fS=fO
fT=fP
br:x4=int32(*_u8(a,uint32(fS)))
x5=int32(*_u8(a,uint32(fR)))
fU=x4-int32(uint32(x5)>>1)
*_u8(a,uint32(fT))=uint8(fU)
pB=fU&255
if base.I32_extend8_s(fU)<0{goto bx
}
pC=pB
by:fV=1
fW=fR+fV
c3=pC+pA
fX=fS+fV
fY=fT+fV
P:if uint32(e)<=uint32(d){c5=c3
goto Q
}
pD=1
fZ=d+pD
f0=fW
pE=c3
f1=fX
f2=fY
f3=f+pD
bz:x6=int32(*_u8(a,uint32(f1)))
x7=int32(*_u8(a,uint32(f3)))
x8=int32(*_u8(a,uint32(f0)))
f4=x6-int32(uint32(x7+x8)>>1)
*_u8(a,uint32(f2))=uint8(f4)
pF=f4&255
if base.I32_extend8_s(f4)<0{goto bA
}
pG=pF
bB:c4=pG+pE
if uint32(aO)<uint32(c4){c5=c4
goto Q
}
bG=1
if uint32(fZ)<uint32(e){fZ=fZ+bG
f0=f0+bG
pE=c4
f1=f1+bG
f2=f2+bG
f3=f3+bG
goto bz
}
c5=c4
Q:if uint32(aO)<=uint32(c5){c6=cS
c7=aO
goto O
}
pH= *_i32(a,uint32(b)+404)
if pH!=0{goto bC
}
bD:c6=cY
c7=c5
O:if o==128{goto bE
}
if o&128==0{n=c6
goto d
}
db= *_i32(a,uint32(b)+400)
ym=4
*_u8(a,uint32(db))=uint8(ym)
ge=1
gf=f+ge
pN= *_i32(a,uint32(b)+392)
gg=pN+ge
gh=db+ge
pO=0
switch d{case 0:gv=gh
gw=gf
gx=gg
dg=d
goto R
case 1:pW=pO
gq=gh
gr=gf
gs=gg
goto bF
default:}
pP=pO
dc=gh
pQ=d&62
dd=gf
de=gg
bG:yn=int32(*_u8(a,uint32(dd)))
yo=int32(*_u8(a,uint32(de)))
gi=yn-yo
*_u8(a,uint32(dc))=uint8(gi)
gj=1
yp=int32(*_u8(a,uint32(dd+gj)))
yq=int32(*_u8(a,uint32(de+gj)))
gk=yp-yq
*_u8(a,uint32(dc+gj))=uint8(gk)
pR=gk&255
if base.I32_extend8_s(gk)<0{goto bH
}
pS=pR
bI:pT=gi&255
if base.I32_extend8_s(gi)<0{goto bJ
}
pU=pT
bK:gl=pS+(pU+pP)
df=2
gm=de+df
gn=dc+df
gp=dd+df
pV=pQ-df
if pV!=0{pP=gl
dc=gn
pQ=pV
dd=gp
de=gm
goto bG
}
if eC&8==0{gv=gn
gw=gp
gx=gm
dg=gl
goto R
}
pW=gl
gq=gn
gr=gp
gs=gm
bF:yr=int32(*_u8(a,uint32(gr)))
ys=int32(*_u8(a,uint32(gs)))
gt=yr-ys
*_u8(a,uint32(gq))=uint8(gt)
pX=gt&255
if base.I32_extend8_s(gt)<0{goto bL
}
pY=pX
bM:gu=1
gv=gq+gu
gw=gr+gu
gx=gs+gu
dg=pY+pW
R:if uint32(e)<=uint32(d){gK=dg
goto S
}
gy=1
gz=gv
gA=d+gy
gB=gw
gC=gx
gD=pN+gy
gE=f+gy
pZ=dg
bN:yt=int32(*_u8(a,uint32(gB)))
gF=int32(*_u8(a,uint32(gD)))
p0=int32(*_u8(a,uint32(gC)))
p1=int32(*_u8(a,uint32(gE)))
gG=p1-gF
p2=31
p3=gG>>(uint(p2)%32)
p4=gG^p3-p3
gH=p0-gF
p5=gG+gH
p6=p5>>(uint(p2)%32)
p7=p5^p6-p6
if uint32(p7)<uint32(p4){goto bO
}
gI=p0
bP:p8=gH>>31
p9=gH^p8-p8
if uint32(p7)<uint32(p9){goto bQ
}
qa=p1
bR:if uint32(p4)<uint32(p9){goto bS
}
qb=qa
bT:gJ=yt-qb
*_u8(a,uint32(gz))=uint8(gJ)
qc=gJ&255
if base.I32_extend8_s(gJ)<0{goto bU
}
qd=qc
bV:dh=qd+pZ
if uint32(c7)<uint32(dh){gK=dh
goto S
}
aW=1
if uint32(gA)<uint32(e){gz=gz+aW
gA=gA+aW
gB=gB+aW
gC=gC+aW
gD=gD+aW
gE=gE+aW
pZ=dh
goto bN
}
gK=dh
S:if uint32(c7)<=uint32(gK){n=c6
goto d
}
qe= *_i32(a,uint32(b)+404)
if qe!=0{goto bW
}
bX:n=db
d:yz= *_i32(a,uint32(eB)+4)
Fn25911(m,b,n,yz+1,0)
a=m.M
yA=m.ExcPending
if yA!=0{goto a
}
qB= *_i32(a,uint32(b)+392)
if qB!=0{goto bY
}
bZ:Fn25920(m,b)
a=m.M
yC=m.ExcPending
if yC!=0{goto a
}
yD= *_i32(a,uint32(b)+488)
qC=1
qD=yD+qC
*_i32(a,uint32(b)+488)=qD
yE= *_i32(a,uint32(b)+484)
if uint32(yE-qC)<uint32(qD){goto b0
}
b1:qG= *_i32(a,uint32(b)+600)
if qG==0{goto j
}
yJ= *_i32(a,uint32(b)+384)
yK=int32(*_u8(a,uint32(b)+437))
m.T0[qG].(func(*base.Module,int32,int32,int32))(m,b,yJ,yK)
a=m.M
yL=m.ExcPending
if yL!=0{goto a
}
goto j
aA:at=i+4
h= *_i32(a,uint32(at))
hf=int32(*_u8(a,uint32(at)+11))
switch hf-1{case 0:goto b2
case 1:goto b3
default:case 3:goto b4
}
aZ=int32(*_u8(a,uint32(p)+uint32(_consts[36])))
if uint32(h)<=uint32(aZ){N=aZ
goto m
}
a0=int32(uint32(hf)>>3)
hT=int32(*_u8(a,uint32(p)+uint32(_consts[37])))
bQ=g+a0*aZ
bR=g
hU=aZ
b5:if bQ==bR{goto T
}
if a0==0{goto T
}
base.MemoryCopy(m,bR,bQ,a0)
T:hV=hT+hU
if uint32(hV)<uint32(h){bQ=bQ+a0*hT
bR=a0+bR
hU=hV
goto b5
}
N=aZ
m:hW=int32(*_u8(a,uint32(p)+uint32(_consts[37])))
rY= *_i32(a,uint32(at))
dv=base.I32_div_u_s(hW+rY+(N^-1),hW)
*_i32(a,uint32(at))=dv
dw=int32(*_u8(a,uint32(at)+11))
if 8<=uint32(dw){goto b6
}
hX=int32(uint32(dw*dv+7)>>3)
b7: *_i32(a,uint32(at)+4)=hX
goto aB
h: *_u8(a,uint32(t))=uint8(s)
N=r
goto m
b4:aw=int32(*_u8(a,uint32(p)+uint32(_consts[36])))
if uint32(h)<=uint32(aw){N=aw
goto m
}
hO=2
bN=int32(*_u8(a,uint32(p)+uint32(_consts[37])))
bO=aw<<(uint(hO)%32)
dt=aw
bP=g
b8:rV=int32(*_u8(a,uint32(g+int32(uint32(dt)>>1))))
hP=4
hQ=int32(uint32(rV)>>(uint((bO^-1)&hP)%32))<<(uint(hP)%32)
du=dt+bN
if uint32(h)<=uint32(du){r=aw
s=hQ
t=bP
goto h
}
hR=1
rW=int32(*_u8(a,uint32(g+int32(uint32(du)>>(uint(hR)%32)))))
rX=int32(uint32(rW)>>(uint((bO+bN<<(uint(hO)%32)^-1)&4)%32))&15|hQ
*_u8(a,uint32(bP))=uint8(rX)
hS=du+bN
if uint32(hS)<uint32(h){bO=bO+bN<<3
dt=hS
bP=bP+hR
goto b8
}
N=aw
goto m
b3:S=int32(*_u8(a,uint32(p)+uint32(_consts[36])))
if uint32(h)<=uint32(S){N=S
goto m
}
hD=1
L=int32(*_u8(a,uint32(p)+uint32(_consts[37])))
hE=L<<(uint(hD)%32)
hF=3
au=S<<(uint(hD)%32)
aY=S
av=g
b9:rQ=int32(*_u8(a,uint32(g+int32(uint32(aY)>>2))))
hG=6
hH=int32(uint32(rQ)>>(uint((au^-1)&hG)%32))<<(uint(hG)%32)&192
ds=aY+L
if uint32(h)<=uint32(ds){r=S
s=hH
t=av
goto h
}
rR=int32(*_u8(a,uint32(g+int32(uint32(ds)>>2))))
hI=int32(uint32(rR)>>(uint((au+hE^-1)&6)%32))<<4&48|hH
hJ=aY+hE
if uint32(h)<=uint32(hJ){r=S
s=hI
t=av
goto h
}
hK=2
rS=int32(*_u8(a,uint32(g+int32(uint32(hJ)>>(uint(hK)%32)))))
hL=int32(uint32(rS)>>(uint((au+L<<2^-1)&6)%32))<<(uint(hK)%32)&12|hI
hM=aY+L*hF
if uint32(h)<=uint32(hM){r=S
s=hL
t=av
goto h
}
rT=int32(*_u8(a,uint32(g+int32(uint32(hM)>>2))))
rU=int32(uint32(rT)>>(uint((au+L*6^-1)&6)%32))&3|hL
*_u8(a,uint32(av))=uint8(rU)
hN=ds+L+L+L
if uint32(hN)<uint32(h){au=au+L<<(uint(hF)%32)
aY=hN
av=av+1
goto b9
}
N=S
goto m
b2:q=int32(*_u8(a,uint32(p)+uint32(_consts[36])))
if uint32(h)<=uint32(q){N=q
goto m
}
l=int32(*_u8(a,uint32(p)+uint32(_consts[37])))
F=q
G=g
ca:rH=int32(*_u8(a,uint32(g+int32(uint32(F)>>3))))
hg=7
hh=int32(uint32(rH)>>(uint((F^-1)&hg)%32))<<(uint(hg)%32)&128
bM=F+l
if uint32(h)<=uint32(bM){r=q
s=hh
t=G
goto h
}
rI=int32(*_u8(a,uint32(g+int32(uint32(bM)>>3))))
hi=int32(uint32(rI)>>(uint((bM^-1)&7)%32))<<6&64|hh
hj=l+bM
if uint32(h)<=uint32(hj){r=q
s=hi
t=G
goto h
}
hk=F+l<<1
rJ=int32(*_u8(a,uint32(g+int32(uint32(hk)>>3))))
hl=int32(uint32(rJ)>>(uint((hk^-1)&7)%32))<<5&32|hi
hm=l+hj
if uint32(h)<=uint32(hm){r=q
s=hl
t=G
goto h
}
hn=F+l*3
rK=int32(*_u8(a,uint32(g+int32(uint32(hn)>>3))))
ho=int32(uint32(rK)>>(uint((hn^-1)&7)%32))<<4&16|hl
hp=l+hm
if uint32(h)<=uint32(hp){r=q
s=ho
t=G
goto h
}
hq=F+l<<2
hr=3
rL=int32(*_u8(a,uint32(g+int32(uint32(hq)>>(uint(hr)%32)))))
hs=int32(uint32(rL)>>(uint((hq^-1)&7)%32))<<(uint(hr)%32)&8|ho
ht=l+hp
if uint32(h)<=uint32(ht){r=q
s=hs
t=G
goto h
}
hu=F+l*5
rM=int32(*_u8(a,uint32(g+int32(uint32(hu)>>3))))
hv=int32(uint32(rM)>>(uint((hu^-1)&7)%32))<<2&4|hs
hw=l+ht
if uint32(h)<=uint32(hw){r=q
s=hv
t=G
goto h
}
hx=F+l*6
rN=int32(*_u8(a,uint32(g+int32(uint32(hx)>>3))))
hy=int32(uint32(rN)>>(uint((hx^-1)&7)%32))<<1&2|hv
hz=l+hw
if uint32(h)<=uint32(hz){r=q
s=hy
t=G
goto h
}
hA=F+l*7
rO=int32(*_u8(a,uint32(g+int32(uint32(hA)>>3))))
hB=1
rP=int32(uint32(rO)>>(uint((hA^-1)&7)%32))&hB|hy
*_u8(a,uint32(G))=uint8(rP)
hC=l+hz
if uint32(hC)<uint32(h){F=hC
G=G+hB
goto ca
}
N=q
goto m
b6:hX=int32(uint32(dw)>>3)*dv
goto b7
aI:c=i+4
a1=0
r2=m.G0
j=r2-32
m.G0=j
if b==a1{goto f
}
dx= *_i32(a,uint32(b)+224)
if dx&1048576==0{bS=dx
goto U
}
hY= *_i32(a,uint32(b)+204)
if hY==0{bS=dx
goto U
}
r3= *_i32(a,uint32(b)+396)
m.T0[hY].(func(*base.Module,int32,int32,int32))(m,b,c,r3+1)
a=m.M
r4=m.ExcPending
if r4!=0{goto a
}
r5= *_i32(a,uint32(b)+224)
bS=r5
U:if bS&32768!=0{goto cb
}
dH=bS
cc:if dH&65536!=0{goto cd
}
a7=dH
ce:if a7&4==0{a9=a7
goto w
}
sw=int32(*_u8(a,uint32(c)+9))
if sw!=8{a9=a7
goto w
}
sx=int32(*_u8(a,uint32(c)+10))
if sx!=1{a9=a7
goto w
}
sy= *_i32(a,uint32(b)+396)
iu=1
ay=sy+iu
dJ=int32(*_u8(a,uint32(b)+440))
switch dJ-iu{case 0:goto cf
case 1:goto cg
default:case 3:goto ch
}
n: *_u8(a,uint32(c)+9)=uint8(dJ)
sQ=int32(*_u8(a,uint32(c)+10))
iT=sQ*dJ
*_u8(a,uint32(c)+11)=uint8(iT)
iU= *_i32(a,uint32(c))
dO=iT&255
if 8<=uint32(dO){goto ci
}
iV=int32(uint32(dO*iU+7)>>3)
cj: *_i32(a,uint32(c)+4)=iV
sR= *_i32(a,uint32(b)+224)
a9=sR
w:if a9&16!=0{goto ck
}
b3=a9
cl:if b3&8==0{d6=b3
goto V
}
dP=int32(*_u8(a,uint32(c)+8))
if dP==3{d6=b3
goto V
}
x=int32(*_u8(a,uint32(c)+9))
if dP&2!=0{goto cm
}
jh=4
s8=int32(*_u8(a,uint32(b)+576))
ji=j|jh
dQ=1
jj=j+16|jh
jk=s8
cn:s9= *_i32(a,uint32(b)+396)
aA=jk&255
*_i32(a,uint32(j))=aA
*_i32(a,uint32(j)+16)=x-aA
if dP&4!=0{goto co
}
b4=dQ
cp:dR=s9+1
if uint32(x)<=7{goto cq
}
ta= *_i32(a,uint32(c))
b6=ta*b4
if x==8{goto cr
}
if b6==0{goto p
}
jQ=0
jR=jQ
bb=dR
d0=jQ
cs:d1=0
jS=d0<<2
d2= *_i32(a,uint32(jS+(j+16)))
d3= *_i32(a,uint32(jS+j))
if d1-d3<d2{goto ct
}
d5=d1
cu:jX=8
tf=d5<<(uint(jX)%32)|int32(uint32(d5&65280)>>(uint(jX)%32))
*_u16(a,uint32(bb))=uint16(tf)
jY=d0+1
if jY!=b4{goto cv
}
jZ=0
cw:j0=jR+1
if j0!=b6{jR=j0
bb=bb+2
d0=jZ
goto cs
}
p:tg= *_i32(a,uint32(b)+224)
d6=tg
V:if d6&131072==0{goto g
}
th= *_i32(a,uint32(b)+396)
ai=th+1
ti=int32(*_u8(a,uint32(c)+8))
switch ti-4{case 0:goto cx
default:case 2:goto cy
}
g:tM=int32(*_u8(a,uint32(b)+226))
if tM&8==0{goto e
}
be= *_i32(a,uint32(b)+396)
b8=be+1
tN=int32(*_u8(a,uint32(c)+8))
switch tN-4{case 0:goto cz
default:case 2:goto cA
}
e:lu= *_i32(a,uint32(b)+224)
if lu&1!=0{goto cB
}
me=lu
cC:if me&32==0{goto f
}
vn= *_i32(a,uint32(b)+396)
aE=vn+1
vo=int32(*_u8(a,uint32(c)+8))
switch vo{case 0:goto cD
default:case 4:goto cE
}
f:m.G0=j+32
goto aJ
cb:a2= *_i32(a,uint32(b)+396)
hZ=1
T=a2+hZ
r6= *_i32(a,uint32(b)+220)
U=int32(uint32(r6^-1)>>7)&hZ
dy= *_i32(a,uint32(c)+4)
ax=T+dy
r7=int32(*_u8(a,uint32(c)+10))
switch r7-2{case 0:goto cF
default:case 2:goto cG
}
x:sr= *_i32(a,uint32(b)+224)
dH=sr
goto cc
r: *_i32(a,uint32(c)+4)=bW-T
goto x
cG:se=int32(*_u8(a,uint32(c)+9))
switch se-8{case 0:goto cH
default:goto x
case 8:goto cI
}
cF:h0=int32(*_u8(a,uint32(c)+9))
switch h0-8{case 0:goto cJ
default:goto x
case 8:goto cK
}
s:sb=1
*_u8(a,uint32(c)+10)=uint8(sb)
*_u8(a,uint32(c)+11)=uint8(h0)
sc=int32(*_u8(a,uint32(c)+8))
if sc!=4{bW=a3
goto r
}
sd=0
*_u8(a,uint32(c)+8)=uint8(sd)
bW=a3
goto r
cK:h4=a2+3
if U!=0{goto cL
}
dD=h4
cM:if U!=0{goto cN
}
dE=a2+5
cO:if uint32(ax)<=uint32(dE){a3=dD
goto s
}
bT=dE
bU=dD
cP:r9=int32(*_u8(a,uint32(bT)))
*_u8(a,uint32(bU))=uint8(r9)
h5=1
sa=int32(*_u8(a,uint32(bT+h5)))
*_u8(a,uint32(bU+h5))=uint8(sa)
h6=bU+2
h7=bT+4
if uint32(h7)<uint32(ax){bT=h7
bU=h6
goto cP
}
a3=h6
goto s
cJ:h1=a2+2
if U!=0{goto cQ
}
dz=h1
cR:if U!=0{goto cS
}
dA=a2+3
cT:if uint32(ax)<=uint32(dA){a3=dz
goto s
}
dB=dA
dC=dz
cU:r8=int32(*_u8(a,uint32(dB)))
*_u8(a,uint32(dC))=uint8(r8)
h2=dC+1
h3=dB+2
if uint32(h3)<uint32(ax){dB=h3
dC=h2
goto cU
}
a3=h2
goto s
cQ:dz=T
goto cR
cS:dA=h1
goto cT
cL:dD=T
goto cM
cN:dE=h4
goto cO
t:so=3
*_u8(a,uint32(c)+10)=uint8(so)
*_u8(a,uint32(c)+11)=uint8(bV)
sp=int32(*_u8(a,uint32(c)+8))
if sp!=6{bW=a6
goto r
}
sq=2
*_u8(a,uint32(c)+8)=uint8(sq)
bW=a6
goto r
cI:if U!=0{goto cV
}
ig=6
cW:ih=T+ig
ii=48
if U!=0{goto cX
}
dG=8
cY:if uint32(dy)<=uint32(dG){a6=ih
bV=ii
goto t
}
V=T+dG
W=ih
cZ:si=int32(*_u8(a,uint32(V)))
*_u8(a,uint32(W))=uint8(si)
ij=1
sj=int32(*_u8(a,uint32(V+ij)))
*_u8(a,uint32(W+ij))=uint8(sj)
ik=2
sk=int32(*_u8(a,uint32(V+ik)))
*_u8(a,uint32(W+ik))=uint8(sk)
il=3
sl=int32(*_u8(a,uint32(V+il)))
*_u8(a,uint32(W+il))=uint8(sl)
im=4
sm=int32(*_u8(a,uint32(V+im)))
*_u8(a,uint32(W+im))=uint8(sm)
in=5
sn=int32(*_u8(a,uint32(V+in)))
*_u8(a,uint32(W+in))=uint8(sn)
io=W+6
ip=V+8
if uint32(ip)<uint32(ax){V=ip
W=io
goto cZ
}
a6=io
bV=ii
goto t
cH:if U!=0{goto c0
}
h8=3
c1:h9=T+h8
ia=24
if U!=0{goto c2
}
dF=4
c3:if uint32(dy)<=uint32(dF){a6=h9
bV=ia
goto t
}
a4=T+dF
a5=h9
c4:sf=int32(*_u8(a,uint32(a4)))
*_u8(a,uint32(a5))=uint8(sf)
ib=1
sg=int32(*_u8(a,uint32(a4+ib)))
*_u8(a,uint32(a5+ib))=uint8(sg)
ic=2
sh=int32(*_u8(a,uint32(a4+ic)))
*_u8(a,uint32(a5+ic))=uint8(sh)
id=a5+3
ie=a4+4
if uint32(ie)<uint32(ax){a4=ie
a5=id
goto c4
}
a6=id
bV=ia
goto t
c0:h8=0
goto c1
c2:dF=1
goto c3
cV:ig=0
goto cW
cX:dG=2
goto cY
cd:ss= *_i32(a,uint32(b)+396)
iq=ss+1
ir=int32(*_u8(a,uint32(c)+9))
if 7<uint32(ir){goto y
}
is= *_i32(a,uint32(c)+4)
switch ir-1{case 0:dI=24778896
goto z
case 1:goto c5
default:case 3:goto c6
}
y:sv= *_i32(a,uint32(b)+224)
a7=sv
goto ce
z:if is==0{goto y
}
bX=iq
c7:st=int32(*_u8(a,uint32(bX)))
su=int32(*_u8(a,uint32(dI+st)))
*_u8(a,uint32(bX))=uint8(su)
it=bX+1
if uint32(it)<uint32(iq+is){bX=it
goto c7
}
goto y
c6:dI=24779408
goto z
c5:dI=24779152
goto z
i: *_u8(a,uint32(v))=uint8(u)
goto n
ch:iO= *_i32(a,uint32(c))
if iO==0{goto n
}
b0=ay
b1=ay
dN=iO
c8:sN=int32(*_u8(a,uint32(b1)))
iP=sN<<4
if dN==1{goto c9
}
iQ=1
sO=int32(*_u8(a,uint32(b1+iQ)))
sP=sO&15|iP
*_u8(a,uint32(b0))=uint8(sP)
iR=2
iS=dN-iR
if iS!=0{b0=b0+iQ
b1=b1+iR
dN=iS
goto c8
}
goto n
cg:a8= *_i32(a,uint32(c))
if a8==0{goto n
}
az=a1
dM=a1
da:bY=ay+dM
bZ=ay+az
sI=int32(*_u8(a,uint32(bZ)))
iI=sI<<6
if az==a8-1{u=iI
v=bY
goto i
}
sJ=int32(*_u8(a,uint32(bZ+1)))
iJ=iI|sJ<<4&48
if az==a8-2{u=iJ
v=bY
goto i
}
iK=2
sK=int32(*_u8(a,uint32(bZ+iK)))
iL=iJ|sK<<(uint(iK)%32)&12
if az==a8-3{u=iL
v=bY
goto i
}
iM=3
sL=int32(*_u8(a,uint32(bZ+iM)))
sM=sL&iM|iL
*_u8(a,uint32(bY))=uint8(sM)
iN=az+4
if a8!=iN{az=iN
dM=dM+1
goto da
}
goto n
cf:O= *_i32(a,uint32(c))
if O==0{goto n
}
H=a1
dK=a1
db:X=ay+H
sz=int32(*_u8(a,uint32(X)))
if sz!=0{goto dc
}
dL=0
dd:Y=ay+dK
if H==O-1{u=dL
v=Y
goto i
}
sA=int32(*_u8(a,uint32(X+1)))
if sA!=0{goto de
}
iv=0
df:iw=iv|dL
if H==O-2{u=iw
v=Y
goto i
}
sB=int32(*_u8(a,uint32(X+2)))
if sB!=0{goto dg
}
ix=0
dh:iy=ix|iw
if H==O-3{u=iy
v=Y
goto i
}
sC=int32(*_u8(a,uint32(X+3)))
if sC!=0{goto di
}
iz=0
dj:iA=iz|iy
if H==O-4{u=iA
v=Y
goto i
}
sD=int32(*_u8(a,uint32(X+4)))
if sD!=0{goto dk
}
iB=0
dl:iC=iB|iA
if H==O-5{u=iC
v=Y
goto i
}
sE=int32(*_u8(a,uint32(X+5)))
if sE!=0{goto dm
}
iD=0
dn:iE=iD|iC
if H==O-6{u=iE
v=Y
goto i
}
sF=int32(*_u8(a,uint32(X+6)))
if sF!=0{goto do
}
iF=0
dp:iG=iF|iE
if H==O-7{u=iG
v=Y
goto i
}
sG=int32(*_u8(a,uint32(X+7)))
sH=iG|base.B2i32(sG!=0)
*_u8(a,uint32(Y))=uint8(sH)
iH=H+8
if O!=iH{H=iH
dK=dK+1
goto db
}
goto n
dc:dL=128
goto dd
de:iv=64
goto df
dg:ix=32
goto dh
di:iz=16
goto dj
dk:iB=8
goto dl
dm:iD=4
goto dn
do:iF=2
goto dp
c9:u=iP
v=b0
goto i
ci:iV=int32(uint32(dO)>>3)*iU
goto cj
ck:sS= *_i32(a,uint32(b)+396)
iW=sS+1
sT=int32(*_u8(a,uint32(c)+9))
if sT!=16{goto A
}
sU= *_i32(a,uint32(c))
sV=int32(*_u8(a,uint32(c)+10))
b2=sU*sV
if b2==0{goto A
}
iX=b2&3
if 4<=uint32(b2){goto dq
}
i9=iW
dr:ja=iX
ba=i9
ds:jb=1
jc=ba+jb
s4=int32(*_u8(a,uint32(jc)))
s5=int32(*_u8(a,uint32(ba)))
*_u8(a,uint32(jc))=uint8(s5)
*_u8(a,uint32(ba))=uint8(s4)
jd=ja-jb
if jd!=0{ja=jd
ba=ba+2
goto ds
}
A:s6= *_i32(a,uint32(b)+224)
b3=s6
goto cl
dq:w=iW
iY=b2& -4
dt:iZ=w+1
sW=int32(*_u8(a,uint32(iZ)))
sX=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(iZ))=uint8(sX)
*_u8(a,uint32(w))=uint8(sW)
i0=w+2
sY=int32(*_u8(a,uint32(i0)))
i1=w+3
sZ=int32(*_u8(a,uint32(i1)))
*_u8(a,uint32(i0))=uint8(sZ)
*_u8(a,uint32(i1))=uint8(sY)
i2=4
i3=w+i2
s0=int32(*_u8(a,uint32(i3)))
i4=w+5
s1=int32(*_u8(a,uint32(i4)))
*_u8(a,uint32(i3))=uint8(s1)
*_u8(a,uint32(i4))=uint8(s0)
i5=w+6
s2=int32(*_u8(a,uint32(i5)))
i6=w+7
s3=int32(*_u8(a,uint32(i6)))
*_u8(a,uint32(i5))=uint8(s3)
*_u8(a,uint32(i6))=uint8(s2)
i7=w+8
i8=iY-i2
if i8!=0{w=i7
iY=i8
goto dt
}
if iX==0{goto A
}
i9=i7
goto dr
cm:je=12
jf=int32(*_u8(a,uint32(b)+574))
*_i32(a,uint32(j)+4)=jf
jg=int32(*_u8(a,uint32(b)+575))
*_i32(a,uint32(j)+8)=jg
*_i32(a,uint32(j)+20)=x-jf
*_i32(a,uint32(j)+24)=x-jg
s7=int32(*_u8(a,uint32(b)+573))
ji=j|je
dQ=3
jj=j+16|je
jk=s7
goto cn
co:jl=int32(*_u8(a,uint32(b)+577))
*_i32(a,uint32(ji))=jl
*_i32(a,uint32(jj))=x-jl
b4=dQ+1
goto cp
cq:jm= *_i32(a,uint32(c)+4)
if jm==0{goto p
}
jn=255
jo=int32(*_u8(a,uint32(b)+576))
if jo==3{goto du
}
jp=jn
dv:if x!=4{goto dw
}
dS=jp
dx:if jo==1{goto dy
}
jq=dS
dz:if x==2{goto dA
}
jr=dS
dB:js=0
b5=dR
jt=js
dC:ju=0
if x!=0{goto dD
}
jB=ju
dE: *_u8(a,uint32(b5))=uint8(jB)
jC=1
jD=jt+jC
if jD!=jm{b5=b5+jC
jt=jD
goto dC
}
goto p
du:jp=17
goto dv
dw:dS=jn
goto dx
dy:jq=85
goto dz
dA:jr=jq
goto dB
dD:jv=int32(*_u8(a,uint32(b5)))
dT=x
dU=aA-x
jw=ju
dF:jx=dT+(js-aA)
if 0<jx{goto dG
}
jy=int32(uint32(jv)>>(uint(dU)%32))&jr
dH:jz=jy|jw
jA=dT-aA
if 0<jA{dT=jA
dU=dU+aA
jw=jz
goto dF
}
jB=jz
goto dE
dG:jy=jv<<(uint(jx)%32)
goto dH
cr:if b6==0{goto p
}
jE=0
jF=jE
b7=dR
dV=jE
dI:dW=0
jG=dV<<2
dX= *_i32(a,uint32(jG+(j+16)))
dY= *_i32(a,uint32(jG+j))
if dW-dY<dX{goto dJ
}
jL=dW
dK: *_u8(a,uint32(b7))=uint8(jL)
jM=dV+1
if jM!=b4{goto dL
}
jN=0
dM:jO=1
jP=jF+jO
if jP!=b6{jF=jP
b7=b7+jO
dV=jN
goto dI
}
goto p
dJ:jH=int32(*_u8(a,uint32(b7)))
aB=dX
dZ=0-dX
jI=dW
dN:tb=base.B2i32(0<aB)
if 0<aB{goto dO
}
jJ=int32(uint32(jH)>>(uint(dZ)%32))
dP:jK=jJ|jI
if 0<aB{aB=aB-dY
dZ=dZ+dY
jI=jK
goto dN
}
jL=jK
goto dK
dO:jJ=jH<<(uint(aB)%32)
goto dP
dL:jN=jM
goto dM
ct:tc=int32(*_u8(a,uint32(bb)+1))
td=int32(*_u8(a,uint32(bb)))
jT=tc|td<<8
aC=d2
d4=0-d2
jU=d1
dQ:te=base.B2i32(0<aC)
if 0<aC{goto dR
}
jV=int32(uint32(jT)>>(uint(d4)%32))
dS:jW=jV|jU
if 0<aC{aC=aC-d3
d4=d4+d3
jU=jW
goto dQ
}
d5=jW
goto cu
dR:jV=jT<<(uint(aC)%32)
goto dS
cv:jZ=jY
goto cw
cx:Z= *_i32(a,uint32(c))
ty=int32(*_u8(a,uint32(c)+9))
if ty==8{goto dT
}
if Z==0{goto g
}
if Z!=1{goto dU
}
d7=ai
dV:tL= *_i32(a,uint32(d7))
*_i32(a,uint32(d7))=base.I32_rotl(tL,int32(16))
goto g
cy:aD= *_i32(a,uint32(c))
tj=int32(*_u8(a,uint32(c)+9))
if tj==8{goto dW
}
if aD==0{goto g
}
I=ai
j8=aD
dX:tt=int32(*_u16(a,uint32(I)))
tu=int32(*_u8(a,uint32(I+2)))
*_u8(a,uint32(I))=uint8(tu)
j9=I+3
tv=int32(*_u16(a,uint32(j9)))
tw=int32(*_u8(a,uint32(I+5)))
*_u8(a,uint32(j9))=uint8(tw)
ka=1
*_u16(a,uint32(I+ka))=uint16(tv)
kb=I+6
tx=int32(*_u16(a,uint32(kb)))
*_u16(a,uint32(I+4))=uint16(tx)
*_u16(a,uint32(kb))=uint16(tt)
kc=j8-ka
if kc!=0{I=I+8
j8=kc
goto dX
}
goto g
dW:if aD==0{goto g
}
if aD!=1{goto dY
}
aj=ai
dZ:tq=int32(*_u8(a,uint32(aj)))
tr=int32(*_u8(a,uint32(aj)+1))
*_u8(a,uint32(aj))=uint8(tr)
ts=int32(*_u16(a,uint32(aj)+2))
*_u16(a,uint32(aj)+1)=uint16(ts)
*_u8(a,uint32(aj)+3)=uint8(tq)
goto g
dY:y=ai
j1=aD& -2
d0:tk=int32(*_u8(a,uint32(y)))
j2=y+1
tl=int32(*_u8(a,uint32(j2)))
*_u8(a,uint32(y))=uint8(tl)
j3=2
tm=int32(*_u16(a,uint32(y+j3)))
*_u16(a,uint32(j2))=uint16(tm)
*_u8(a,uint32(y+3))=uint8(tk)
j4=y+4
tn=int32(*_u8(a,uint32(j4)))
j5=y+5
to=int32(*_u8(a,uint32(j5)))
*_u8(a,uint32(j4))=uint8(to)
tp=int32(*_u16(a,uint32(y+6)))
*_u16(a,uint32(j5))=uint16(tp)
*_u8(a,uint32(y+7))=uint8(tn)
j6=y+8
j7=j1-j3
if j7!=0{y=j6
j1=j7
goto d0
}
if aD&1==0{goto g
}
aj=j6
goto dZ
dT:if Z==0{goto g
}
kd=Z&3
if 4<=uint32(Z){goto d1
}
kp=ai
d2:bc=kp
kq=kd
d3:kr=1
ks=bc+kr
tH=int32(*_u8(a,uint32(ks)))
tI=int32(*_u8(a,uint32(bc)))
*_u8(a,uint32(ks))=uint8(tI)
*_u8(a,uint32(bc))=uint8(tH)
kt=kq-kr
if kt!=0{bc=bc+2
kq=kt
goto d3
}
goto g
d1:z=ai
ke=Z& -4
d4:kf=z+1
tz=int32(*_u8(a,uint32(kf)))
tA=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(kf))=uint8(tA)
*_u8(a,uint32(z))=uint8(tz)
kg=z+2
tB=int32(*_u8(a,uint32(kg)))
kh=z+3
tC=int32(*_u8(a,uint32(kh)))
*_u8(a,uint32(kg))=uint8(tC)
*_u8(a,uint32(kh))=uint8(tB)
ki=4
kj=z+ki
tD=int32(*_u8(a,uint32(kj)))
kk=z+5
tE=int32(*_u8(a,uint32(kk)))
*_u8(a,uint32(kj))=uint8(tE)
*_u8(a,uint32(kk))=uint8(tD)
kl=z+6
tF=int32(*_u8(a,uint32(kl)))
km=z+7
tG=int32(*_u8(a,uint32(km)))
*_u8(a,uint32(kl))=uint8(tG)
*_u8(a,uint32(km))=uint8(tF)
kn=z+8
ko=ke-ki
if ko!=0{z=kn
ke=ko
goto d4
}
if kd==0{goto g
}
kp=kn
goto d2
dU:bd=ai
ku=Z& -2
d5:tJ= *_i32(a,uint32(bd))
kv=16
*_i32(a,uint32(bd))=base.I32_rotl(tJ,kv)
kw=bd+4
tK= *_i32(a,uint32(kw))
*_i32(a,uint32(kw))=base.I32_rotl(tK,kv)
kx=bd+8
ky=ku-2
if ky!=0{bd=kx
ku=ky
goto d5
}
if Z&1==0{goto g
}
d7=kx
goto dV
cz:ac= *_i32(a,uint32(c))
uj=int32(*_u8(a,uint32(c)+9))
if uj==8{goto d6
}
if ac==0{goto e
}
lc=ac&3
if 4<=uint32(ac){goto d7
}
lo=b8
d8:bg=lo+3
lp=lc
d9:uK=int32(*_u8(a,uint32(bg)))
lq= -1
uL=uK^lq
*_u8(a,uint32(bg))=uint8(uL)
lr=1
ls=bg-lr
uM=int32(*_u8(a,uint32(ls)))
uN=uM^lq
*_u8(a,uint32(ls))=uint8(uN)
lt=lp-lr
if lt!=0{bg=bg+4
lp=lt
goto d9
}
goto e
cA:aa= *_i32(a,uint32(c))
tO=int32(*_u8(a,uint32(c)+9))
if tO==8{goto ea
}
if aa==0{goto e
}
kJ=aa&3
if 4<=uint32(aa){goto eb
}
kU=b8
ec:bf=kU+7
kV=kJ
ed:uf=int32(*_u8(a,uint32(bf)))
kW= -1
ug=uf^kW
*_u8(a,uint32(bf))=uint8(ug)
kX=1
kY=bf-kX
uh=int32(*_u8(a,uint32(kY)))
ui=uh^kW
*_u8(a,uint32(kY))=uint8(ui)
kZ=kV-kX
if kZ!=0{bf=bf+8
kV=kZ
goto ed
}
goto e
ea:if aa==0{goto e
}
kz=aa&3
if 4<=uint32(aa){goto ee
}
kG=b8
ef:ca=kG+3
kH=kz
eg:tX=int32(*_u8(a,uint32(ca)))
tY=tX^ -1
*_u8(a,uint32(ca))=uint8(tY)
kI=kH-1
if kI!=0{ca=ca+4
kH=kI
goto eg
}
goto e
ee:ak=be+8
kA=aa& -4
eh:tP=int32(*_u8(a,uint32(ak)))
b9= -1
tQ=tP^b9
*_u8(a,uint32(ak))=uint8(tQ)
d8=4
kB=ak-d8
tR=int32(*_u8(a,uint32(kB)))
tS=tR^b9
*_u8(a,uint32(kB))=uint8(tS)
kC=ak+d8
tT=int32(*_u8(a,uint32(kC)))
tU=tT^b9
*_u8(a,uint32(kC))=uint8(tU)
kD=ak+8
tV=int32(*_u8(a,uint32(kD)))
tW=tV^b9
*_u8(a,uint32(kD))=uint8(tW)
kE=ak+16
kF=kA-d8
if kF!=0{ak=kE
kA=kF
goto eh
}
if kz==0{goto e
}
kG=kE-7
goto ef
eb:A=be+32
kK=aa& -4
ei:tZ=int32(*_u8(a,uint32(A)))
ab= -1
t0=tZ^ab
*_u8(a,uint32(A))=uint8(t0)
kL=A-25
t1=int32(*_u8(a,uint32(kL)))
t2=t1^ab
*_u8(a,uint32(kL))=uint8(t2)
kM=A-24
t3=int32(*_u8(a,uint32(kM)))
t4=t3^ab
*_u8(a,uint32(kM))=uint8(t4)
kN=A-17
t5=int32(*_u8(a,uint32(kN)))
t6=t5^ab
*_u8(a,uint32(kN))=uint8(t6)
kO=A-16
t7=int32(*_u8(a,uint32(kO)))
t8=t7^ab
*_u8(a,uint32(kO))=uint8(t8)
kP=A-9
t9=int32(*_u8(a,uint32(kP)))
ua=t9^ab
*_u8(a,uint32(kP))=uint8(ua)
kQ=A-8
ub=int32(*_u8(a,uint32(kQ)))
uc=ub^ab
*_u8(a,uint32(kQ))=uint8(uc)
kR=A-1
ud=int32(*_u8(a,uint32(kR)))
ue=ud^ab
*_u8(a,uint32(kR))=uint8(ue)
kS=A+32
kT=kK-4
if kT!=0{A=kS
kK=kT
goto ei
}
if kJ==0{goto e
}
kU=kS-31
goto ec
d6:if ac==0{goto e
}
k0=ac&3
if 4<=uint32(ac){goto ej
}
k9=b8
ek:cc=k9+1
la=k0
el:us=int32(*_u8(a,uint32(cc)))
ut=us^ -1
*_u8(a,uint32(cc))=uint8(ut)
lb=la-1
if lb!=0{cc=cc+2
la=lb
goto el
}
goto e
ej:al=be+4
k1=ac& -4
em:uk=int32(*_u8(a,uint32(al)))
cb= -1
ul=uk^cb
*_u8(a,uint32(al))=uint8(ul)
k2=2
k3=al-k2
um=int32(*_u8(a,uint32(k3)))
un=um^cb
*_u8(a,uint32(k3))=uint8(un)
k4=al+k2
uo=int32(*_u8(a,uint32(k4)))
up=uo^cb
*_u8(a,uint32(k4))=uint8(up)
k5=4
k6=al+k5
uq=int32(*_u8(a,uint32(k6)))
ur=uq^cb
*_u8(a,uint32(k6))=uint8(ur)
k7=al+8
k8=k1-k5
if k8!=0{al=k7
k1=k8
goto em
}
if k0==0{goto e
}
k9=k7-3
goto ek
d7:B=be+16
ld=ac& -4
en:uu=int32(*_u8(a,uint32(B)))
ad= -1
uv=uu^ad
*_u8(a,uint32(B))=uint8(uv)
le=B-13
uw=int32(*_u8(a,uint32(le)))
ux=uw^ad
*_u8(a,uint32(le))=uint8(ux)
lf=B-12
uy=int32(*_u8(a,uint32(lf)))
uz=uy^ad
*_u8(a,uint32(lf))=uint8(uz)
lg=B-9
uA=int32(*_u8(a,uint32(lg)))
uB=uA^ad
*_u8(a,uint32(lg))=uint8(uB)
lh=B-8
uC=int32(*_u8(a,uint32(lh)))
uD=uC^ad
*_u8(a,uint32(lh))=uint8(uD)
li=B-5
uE=int32(*_u8(a,uint32(li)))
uF=uE^ad
*_u8(a,uint32(li))=uint8(uF)
lj=4
lk=B-lj
uG=int32(*_u8(a,uint32(lk)))
uH=uG^ad
*_u8(a,uint32(lk))=uint8(uH)
ll=B-1
uI=int32(*_u8(a,uint32(ll)))
uJ=uI^ad
*_u8(a,uint32(ll))=uint8(uJ)
lm=B+16
ln=ld-lj
if ln!=0{B=lm
ld=ln
goto en
}
if lc==0{goto e
}
lo=lm-15
goto d8
cB:uO= *_i32(a,uint32(b)+396)
ae=uO+1
d9=int32(*_u8(a,uint32(c)+8))
if d9&2==0{goto c
}
k= *_i32(a,uint32(c))
uP=int32(*_u8(a,uint32(c)+9))
switch uP-8{case 0:goto eo
default:case 8:goto ep
}
c:vm= *_i32(a,uint32(b)+224)
me=vm
goto cC
ep:switch d9-2{case 0:goto eq
default:goto c
case 4:goto er
}
eo:switch d9-2{case 0:default:goto c
case 4:goto es
}
if k==0{goto c
}
lL=k&3
if 4<=uint32(k){goto et
}
lW=ae
eu:lX=lL
bi=lW
ev:lY=bi+2
u8=int32(*_u8(a,uint32(lY)))
u9=int32(*_u8(a,uint32(bi)))
*_u8(a,uint32(lY))=uint8(u9)
*_u8(a,uint32(bi))=uint8(u8)
lZ=lX-1
if lZ!=0{lX=lZ
bi=bi+3
goto ev
}
goto c
es:if k==0{goto c
}
lv=k&3
if 4<=uint32(k){goto ew
}
lH=ae
ex:lI=lv
bh=lH
ey:lJ=bh+2
uY=int32(*_u8(a,uint32(lJ)))
uZ=int32(*_u8(a,uint32(bh)))
*_u8(a,uint32(lJ))=uint8(uZ)
*_u8(a,uint32(bh))=uint8(uY)
lK=lI-1
if lK!=0{lI=lK
bh=bh+4
goto ey
}
goto c
ew:C=ae
lw=k& -4
ez:lx=C+2
uQ=int32(*_u8(a,uint32(lx)))
uR=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(lx))=uint8(uR)
*_u8(a,uint32(C))=uint8(uQ)
ly=4
lz=C+ly
uS=int32(*_u8(a,uint32(lz)))
lA=C+6
uT=int32(*_u8(a,uint32(lA)))
*_u8(a,uint32(lz))=uint8(uT)
*_u8(a,uint32(lA))=uint8(uS)
lB=C+8
uU=int32(*_u8(a,uint32(lB)))
lC=C+10
uV=int32(*_u8(a,uint32(lC)))
*_u8(a,uint32(lB))=uint8(uV)
*_u8(a,uint32(lC))=uint8(uU)
lD=C+12
uW=int32(*_u8(a,uint32(lD)))
lE=C+14
uX=int32(*_u8(a,uint32(lE)))
*_u8(a,uint32(lD))=uint8(uX)
*_u8(a,uint32(lE))=uint8(uW)
lF=C+16
lG=lw-ly
if lG!=0{C=lF
lw=lG
goto ez
}
if lv==0{goto c
}
lH=lF
goto ex
et:D=ae
lM=k& -4
eA:lN=D+2
u0=int32(*_u8(a,uint32(lN)))
u1=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(lN))=uint8(u1)
*_u8(a,uint32(D))=uint8(u0)
lO=D+3
u2=int32(*_u8(a,uint32(lO)))
lP=D+5
u3=int32(*_u8(a,uint32(lP)))
*_u8(a,uint32(lO))=uint8(u3)
*_u8(a,uint32(lP))=uint8(u2)
lQ=D+6
u4=int32(*_u8(a,uint32(lQ)))
lR=D+8
u5=int32(*_u8(a,uint32(lR)))
*_u8(a,uint32(lQ))=uint8(u5)
*_u8(a,uint32(lR))=uint8(u4)
lS=D+9
u6=int32(*_u8(a,uint32(lS)))
lT=D+11
u7=int32(*_u8(a,uint32(lT)))
*_u8(a,uint32(lS))=uint8(u7)
*_u8(a,uint32(lT))=uint8(u6)
lU=D+12
lV=lM-4
if lV!=0{D=lU
lM=lV
goto eA
}
if lL==0{goto c
}
lW=lU
goto eu
eq:if k==0{goto c
}
if k!=1{goto eB
}
bk=ae
eC:vk=int32(*_u16(a,uint32(bk)))
vl=int32(*_u16(a,uint32(bk)+4))
*_u16(a,uint32(bk))=uint16(vl)
*_u16(a,uint32(bk)+4)=uint16(vk)
goto c
er:if k==0{goto c
}
if k!=1{goto eD
}
bj=ae
eE:ve=int32(*_u16(a,uint32(bj)))
vf=int32(*_u16(a,uint32(bj)+4))
*_u16(a,uint32(bj))=uint16(vf)
*_u16(a,uint32(bj)+4)=uint16(ve)
goto c
eD:l2=k& -2
am=ae
eF:va=int32(*_u16(a,uint32(am)))
l3=am+4
vb=int32(*_u16(a,uint32(l3)))
*_u16(a,uint32(am))=uint16(vb)
*_u16(a,uint32(l3))=uint16(va)
l4=am+8
vc=int32(*_u16(a,uint32(l4)))
l5=am+12
vd=int32(*_u16(a,uint32(l5)))
*_u16(a,uint32(l4))=uint16(vd)
*_u16(a,uint32(l5))=uint16(vc)
l6=am+16
l7=l2-2
if l7!=0{l2=l7
am=l6
goto eF
}
if k&1==0{goto c
}
bj=l6
goto eE
eB:l8=k& -2
an=ae
eG:vg=int32(*_u16(a,uint32(an)))
l9=an+4
vh=int32(*_u16(a,uint32(l9)))
*_u16(a,uint32(an))=uint16(vh)
*_u16(a,uint32(l9))=uint16(vg)
ma=an+6
vi=int32(*_u16(a,uint32(ma)))
mb=an+10
vj=int32(*_u16(a,uint32(mb)))
*_u16(a,uint32(ma))=uint16(vj)
*_u16(a,uint32(mb))=uint16(vi)
mc=an+12
md=l8-2
if md!=0{l8=md
an=mc
goto eG
}
if k&1==0{goto c
}
bk=mc
goto eC
cE:vz=int32(*_u8(a,uint32(c)+9))
switch vz-8{case 0:goto eH
default:goto f
case 8:goto eI
}
cD:cd= *_i32(a,uint32(c)+4)
if cd==0{goto f
}
mf=cd&3
if 4<=uint32(cd){goto eJ
}
mn=aE
eK:mo=mf
cf=mn
eL:vx=int32(*_u8(a,uint32(cf)))
vy=vx^ -1
*_u8(a,uint32(cf))=uint8(vy)
mp=1
mq=mo-mp
if mq!=0{mo=mq
cf=cf+mp
goto eL
}
goto f
eJ:ao=aE
mg=cd& -4
eM:vp=int32(*_u8(a,uint32(ao)))
ce= -1
vq=vp^ce
*_u8(a,uint32(ao))=uint8(vq)
mh=ao+1
vr=int32(*_u8(a,uint32(mh)))
vs=vr^ce
*_u8(a,uint32(mh))=uint8(vs)
mi=ao+2
vt=int32(*_u8(a,uint32(mi)))
vu=vt^ce
*_u8(a,uint32(mi))=uint8(vu)
mj=ao+3
vv=int32(*_u8(a,uint32(mj)))
vw=vv^ce
*_u8(a,uint32(mj))=uint8(vw)
mk=4
ml=ao+mk
mm=mg-mk
if mm!=0{ao=ml
mg=mm
goto eM
}
if mf==0{goto f
}
mn=ml
goto eK
eI:ec= *_i32(a,uint32(c)+4)
if ec==0{goto f
}
mD=1
mE=int32(uint32(ec-mD)>>2)+mD
mF=mE&3
if 13<=uint32(ec){goto eN
}
mR=aE
eO:mS=mF
bl=mR
eP:v0=int32(*_u8(a,uint32(bl)))
mT= -1
v1=v0^mT
*_u8(a,uint32(bl))=uint8(v1)
mU=1
mV=bl+mU
v2=int32(*_u8(a,uint32(mV)))
v3=v2^mT
*_u8(a,uint32(mV))=uint8(v3)
mW=mS-mU
if mW!=0{mS=mW
bl=bl+4
goto eP
}
goto f
eH:ea= *_i32(a,uint32(c)+4)
if ea==0{goto f
}
eb=1
mr=int32(uint32(ea-eb)>>(uint(eb)%32))+eb
ms=mr&3
if 7<=uint32(ea){goto eQ
}
mA=aE
eR:mB=ms
ch=mA
eS:vI=int32(*_u8(a,uint32(ch)))
vJ=vI^ -1
*_u8(a,uint32(ch))=uint8(vJ)
mC=mB-1
if mC!=0{mB=mC
ch=ch+2
goto eS
}
goto f
eQ:ap=aE
mt=mr& -4
eT:vA=int32(*_u8(a,uint32(ap)))
cg= -1
vB=vA^cg
*_u8(a,uint32(ap))=uint8(vB)
mu=ap+2
vC=int32(*_u8(a,uint32(mu)))
vD=vC^cg
*_u8(a,uint32(mu))=uint8(vD)
mv=4
mw=ap+mv
vE=int32(*_u8(a,uint32(mw)))
vF=vE^cg
*_u8(a,uint32(mw))=uint8(vF)
mx=ap+6
vG=int32(*_u8(a,uint32(mx)))
vH=vG^cg
*_u8(a,uint32(mx))=uint8(vH)
my=ap+8
mz=mt-mv
if mz!=0{ap=my
mt=mz
goto eT
}
if ms==0{goto f
}
mA=my
goto eR
eN:E=aE
mG=mE&2147483644
eU:vK=int32(*_u8(a,uint32(E)))
af= -1
vL=vK^af
*_u8(a,uint32(E))=uint8(vL)
mH=E+1
vM=int32(*_u8(a,uint32(mH)))
vN=vM^af
*_u8(a,uint32(mH))=uint8(vN)
mI=4
mJ=E+mI
vO=int32(*_u8(a,uint32(mJ)))
vP=vO^af
*_u8(a,uint32(mJ))=uint8(vP)
mK=E+5
vQ=int32(*_u8(a,uint32(mK)))
vR=vQ^af
*_u8(a,uint32(mK))=uint8(vR)
mL=E+8
vS=int32(*_u8(a,uint32(mL)))
vT=vS^af
*_u8(a,uint32(mL))=uint8(vT)
mM=E+9
vU=int32(*_u8(a,uint32(mM)))
vV=vU^af
*_u8(a,uint32(mM))=uint8(vV)
mN=E+12
vW=int32(*_u8(a,uint32(mN)))
vX=vW^af
*_u8(a,uint32(mN))=uint8(vX)
mO=E+13
vY=int32(*_u8(a,uint32(mO)))
vZ=vY^af
*_u8(a,uint32(mO))=uint8(vZ)
mP=E+16
mQ=mG-mI
if mQ!=0{E=mP
mG=mQ
goto eU
}
if mF==0{goto f
}
mR=mP
goto eO
aM:switch ci-2{case 0:na=6
goto W
default:goto l
case 4:goto eV
}
aL:switch ci-2{case 0:ed=3
default:goto l
case 4:goto eW
}
eX:if aF==0{goto l
}
mZ=1
m0=mY+mZ
if aF!=mZ{goto eY
}
aH=m0
eZ:wh=int32(*_u8(a,uint32(aH)))
m9=int32(*_u8(a,uint32(aH)+1))
wi=wh-m9
*_u8(a,uint32(aH))=uint8(wi)
wj=int32(*_u8(a,uint32(aH)+2))
wk=wj-m9
*_u8(a,uint32(aH)+2)=uint8(wk)
goto l
eW:ed=4
goto eX
eY:m1=aF& -2
aG=m0
e0:ee=2
m2=aG+ee
v9=int32(*_u8(a,uint32(m2)))
m3=1
m4=int32(*_u8(a,uint32(aG+m3)))
wa=v9-m4
*_u8(a,uint32(m2))=uint8(wa)
wb=int32(*_u8(a,uint32(aG)))
wc=wb-m4
*_u8(a,uint32(aG))=uint8(wc)
bm=aG+ed
wd=int32(*_u8(a,uint32(bm)))
m5=int32(*_u8(a,uint32(bm+m3)))
we=wd-m5
*_u8(a,uint32(bm))=uint8(we)
m6=bm+ee
wf=int32(*_u8(a,uint32(m6)))
wg=wf-m5
*_u8(a,uint32(m6))=uint8(wg)
m7=bm+ed
m8=m1-ee
if m8!=0{m1=m8
aG=m7
goto e0
}
if aF&1==0{goto l
}
aH=m7
goto eZ
W:if aF==0{goto l
}
nb=aF
ag=mY+3
e1:nc=ag+3
wl=int32(*_u8(a,uint32(nc)))
nd=2
ne=ag+nd
wm=int32(*_u8(a,uint32(ne)))
bn=8
ef=1
wn=int32(*_u8(a,uint32(ag+ef)))
wo=int32(*_u8(a,uint32(ag)))
nf=wn|wo<<(uint(bn)%32)
ng=wl|wm<<(uint(bn)%32)-nf
*_u8(a,uint32(nc))=uint8(ng)
nh=ag-ef
wp=int32(*_u8(a,uint32(nh)))
ni=ag-nd
wq=int32(*_u8(a,uint32(ni)))
nj=wp|wq<<(uint(bn)%32)-nf
*_u8(a,uint32(nh))=uint8(nj)
wr=int32(uint32(ng)>>(uint(bn)%32))
*_u8(a,uint32(ne))=uint8(wr)
ws=int32(uint32(nj)>>(uint(bn)%32))
*_u8(a,uint32(ni))=uint8(ws)
nk=nb-ef
if nk!=0{nb=nk
ag=ag+na
goto e1
}
goto l
eV:na=8
goto W
aN:if ah==0{goto b
}
wI=int32(*_u8(a,uint32(aq)))
if int32(uint32(wI)>>(uint(eh)%32))!=0{goto e2
}
e3:if ah<2{goto b
}
eA=aq-1
e4:wJ=int32(*_u8(a,uint32(eA)))
if wJ!=0{goto e5
}
e6:nv=eA-1
if uint32(bo)<uint32(nv){eA=nv
goto e4
}
goto b
aO:if ah==0{goto b
}
wB=int32(*_u8(a,uint32(aq)))
cn=int32(uint32(wB)>>(uint(eh)%32))
et=int32(uint32(cn)>>6)
eu=3
co=int32(uint32(cn)>>4)&eu
cp=int32(uint32(cn)>>2)&eu
cq=cn&eu
cr= *_i32(a,uint32(b)+428)
wC=base.B2i32(cr<cq)
if cr<cq{goto e7
}
bp=cr
e8:wD=base.B2i32(uint32(bp)<uint32(cp))
if uint32(bp)<uint32(cp){goto e9
}
bq=bp
fa:wE=base.B2i32(uint32(bq)<uint32(co))
if uint32(bq)<uint32(co){goto fb
}
cs=bq
fc:if uint32(cs)<uint32(et){goto fd
}
ev=cs
fe:if cr<cq{goto B
}
if uint32(bp)<uint32(cp){goto B
}
if uint32(bq)<uint32(co){goto B
}
if uint32(et)<=uint32(cs){goto ff
}
B: *_i32(a,uint32(b)+428)=ev
ff:if ah<2{goto b
}
br=ev
ew=aq-1
fg:ct=int32(*_u8(a,uint32(ew)))
ex=int32(uint32(ct)>>6)
ey=3
cu=int32(uint32(ct)>>4)&ey
cv=int32(uint32(ct)>>2)&ey
cw=ct&ey
wF=base.B2i32(br<cw)
if br<cw{goto fh
}
bs=br
fi:wG=base.B2i32(uint32(bs)<uint32(cv))
if uint32(bs)<uint32(cv){goto fj
}
bt=bs
fk:wH=base.B2i32(uint32(bt)<uint32(cu))
if uint32(bt)<uint32(cu){goto fl
}
cx=bt
fm:if uint32(cx)<uint32(ex){goto fn
}
ez=cx
fo:if br<cw{goto C
}
if uint32(bs)<uint32(cv){goto C
}
if uint32(bt)<uint32(cu){goto C
}
if uint32(ex)<=uint32(cx){goto fp
}
C: *_i32(a,uint32(b)+428)=ez
fp:nu=ew-1
if uint32(bo)<uint32(nu){br=ez
ew=nu
goto fg
}
goto b
aP:if ah==0{goto b
}
wy=int32(*_u8(a,uint32(aq)))
np=int32(uint32(wy)>>(uint(eh)%32))
el=int32(uint32(np)>>4)
em=np&15
en= *_i32(a,uint32(b)+428)
wz=base.B2i32(en<em)
if en<em{goto fq
}
ck=en
fr:if uint32(ck)<uint32(el){goto fs
}
eo=ck
ft:nq=0
if base.B2i32(wz==nq)&base.B2i32(uint32(el)<=uint32(ck))==nq{goto fu
}
fv:if ah<2{goto b
}
cl=eo
ep=aq-1
fw:nr=int32(*_u8(a,uint32(ep)))
eq=int32(uint32(nr)>>4)
er=nr&15
wA=base.B2i32(cl<er)
if cl<er{goto fx
}
cm=cl
fy:if uint32(cm)<uint32(eq){goto fz
}
es=cm
fA:ns=0
if base.B2i32(wA==ns)&base.B2i32(uint32(eq)<=uint32(cm))==ns{goto fB
}
fC:nt=ep-1
if uint32(bo)<uint32(nt){cl=es
ep=nt
goto fw
}
goto b
aQ:if ah==0{goto b
}
wx= *_i32(a,uint32(b)+428)
ei=aq
ej=wx
fD:ek=int32(*_u8(a,uint32(ei)))
if ej<ek{goto fE
}
nn=ej
fF:no=ei-1
if uint32(bo)<uint32(no){ei=no
ej=nn
goto fD
}
goto b
fE: *_i32(a,uint32(b)+428)=ek
nn=ek
goto fF
fq:ck=em
goto fr
fs:eo=el
goto ft
fu: *_i32(a,uint32(b)+428)=eo
goto fv
fx:cm=er
goto fy
fz:es=eq
goto fA
fB: *_i32(a,uint32(b)+428)=es
goto fC
e7:bp=cq
goto e8
e9:bq=cp
goto fa
fb:cs=co
goto fc
fd:ev=et
goto fe
fh:bs=cw
goto fi
fj:bt=cv
goto fk
fl:cx=cu
goto fm
fn:ez=ex
goto fo
e2: *_i32(a,uint32(b)+428)=1
goto e3
e5: *_i32(a,uint32(b)+428)=1
goto e6
aR:Q= -257
o=P&(0-P)
goto o
aS:Q=0
o=P
goto o
aT:nz=e&33554428
bu=f
nA=ny
fG:eD=bu+4
nB=int32(*_i8(a,uint32(eD)))
nC=nB&255
if nB<0{goto fH
}
nD=nC
fI:nE=int32(*_i8(a,uint32(bu+3)))
nF=nE&255
if nE<0{goto fJ
}
nG=nF
fK:nH=int32(*_i8(a,uint32(bu+2)))
nI=nH&255
if nH<0{goto fL
}
nJ=nI
fM:nK=int32(*_i8(a,uint32(bu+1)))
nL=nK&255
if nK<0{goto fN
}
nM=nL
fO:eE=nD+(nG+(nJ+(nM+nA)))
nN=nz-4
if nN!=0{nz=nN
bu=eD
nA=eE
goto fG
}
if nx==0{Q=eE
o=P
goto o
}
nO=eD
nP=eE
goto aU
fH:nD=256-nC
goto fI
fJ:nG=256-nF
goto fK
fL:nJ=256-nI
goto fM
fN:nM=256-nL
goto fO
aW:nU=256-nT
goto aX
aY:bv= *_i32(a,uint32(b)+400)
eG=1
*_u8(a,uint32(bv))=uint8(eG)
eH=f+eG
eI=bv+eG
if d==0{cy=eH
cz=eI
goto X
}
nY=7
nZ=d&nY
if uint32(nY)<=uint32(d-1){goto fP
}
n9=eH
oa=eI
fQ:eM=n9
eN=oa
ob=nZ
fR:wT=int32(*_u8(a,uint32(eM)))
*_u8(a,uint32(eN))=uint8(wT)
eO=1
oc=eM+eO
od=eN+eO
oe=ob-eO
if oe!=0{eM=oc
eN=od
ob=oe
goto fR
}
cy=oc
cz=od
X:if uint32(e)<=uint32(d){n=bv
goto d
}
eP=(e-d)&3
if eP==0{goto fS
}
eQ=cy
eR=cz
of=eP
og=f
fT:wU=int32(*_u8(a,uint32(eQ)))
cA=1
eS=og+cA
wV=int32(*_u8(a,uint32(eS)))
wW=wU-wV
*_u8(a,uint32(eR))=uint8(wW)
oh=eR+cA
oi=eQ+cA
oj=of-cA
if oj!=0{eQ=oi
eR=oh
of=oj
og=eS
goto fT
}
ok=d+eP
ol=oi
om=oh
on=eS
fU:if 4294967292<uint32(d-e){n=bv
goto d
}
oo=e-ok
aI=ol
aJ=om
aK=on+4
fV:wX=int32(*_u8(a,uint32(aI)))
eT=3
wY=int32(*_u8(a,uint32(aK-eT)))
wZ=wX-wY
*_u8(a,uint32(aJ))=uint8(wZ)
eU=1
w0=int32(*_u8(a,uint32(aI+eU)))
eV=2
w1=int32(*_u8(a,uint32(aK-eV)))
w2=w0-w1
*_u8(a,uint32(aJ+eU))=uint8(w2)
w3=int32(*_u8(a,uint32(aI+eV)))
w4=int32(*_u8(a,uint32(aK-eU)))
w5=w3-w4
*_u8(a,uint32(aJ+eV))=uint8(w5)
w6=int32(*_u8(a,uint32(aI+eT)))
w7=int32(*_u8(a,uint32(aK)))
w8=w6-w7
*_u8(a,uint32(aJ+eT))=uint8(w8)
cB=4
op=oo-cB
if op!=0{oo=op
aI=aI+cB
aJ=aJ+cB
aK=aK+cB
goto fV
}
n=bv
goto d
fP:n0=d&56
J=eH
K=eI
fW:wL=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(K))=uint8(wL)
n1=1
wM=int32(*_u8(a,uint32(J+n1)))
*_u8(a,uint32(K+n1))=uint8(wM)
n2=2
wN=int32(*_u8(a,uint32(J+n2)))
*_u8(a,uint32(K+n2))=uint8(wN)
n3=3
wO=int32(*_u8(a,uint32(J+n3)))
*_u8(a,uint32(K+n3))=uint8(wO)
n4=4
wP=int32(*_u8(a,uint32(J+n4)))
*_u8(a,uint32(K+n4))=uint8(wP)
n5=5
wQ=int32(*_u8(a,uint32(J+n5)))
*_u8(a,uint32(K+n5))=uint8(wQ)
n6=6
wR=int32(*_u8(a,uint32(J+n6)))
*_u8(a,uint32(K+n6))=uint8(wR)
n7=7
wS=int32(*_u8(a,uint32(J+n7)))
*_u8(a,uint32(K+n7))=uint8(wS)
eJ=8
eK=J+eJ
eL=K+eJ
n8=n0-eJ
if n8!=0{n0=n8
J=eK
K=eL
goto fW
}
if nZ==0{cy=eK
cz=eL
goto X
}
n9=eK
oa=eL
goto fQ
fS:ok=d
ol=cy
om=cz
on=f
goto fU
aZ:cD=0
fb=eX
fc=eY
goto K
a0:oG=0
oH=eX
oI=eY
goto ba
a2:oy=256-ox
goto a3
a4:oA=256-oz
goto a5
a6:oC=256-oB
goto a7
a8:oE=256-oD
goto a9
bc:oM=256-oL
goto bd
bf:oU=256-oT
goto bg
bh: *_i32(a,uint32(b)+404)=cC
*_i32(a,uint32(b)+400)=oV
goto bi
bj:ar= *_i32(a,uint32(b)+400)
xb=2
*_u8(a,uint32(ar))=uint8(xb)
if e==0{n=ar
goto d
}
oW=3
oX=e&oW
fi= *_i32(a,uint32(b)+392)
if uint32(e-1)<uint32(oW){goto fX
}
bw=0
fY:cI=bw+ar
fj=1
cJ=bw+f
xc=int32(*_u8(a,uint32(cJ+fj)))
cK=bw+fi
xd=int32(*_u8(a,uint32(cK+fj)))
xe=xc-xd
*_u8(a,uint32(cI+fj))=uint8(xe)
fk=2
xf=int32(*_u8(a,uint32(cJ+fk)))
xg=int32(*_u8(a,uint32(cK+fk)))
xh=xf-xg
*_u8(a,uint32(cI+fk))=uint8(xh)
fl=3
xi=int32(*_u8(a,uint32(cJ+fl)))
xj=int32(*_u8(a,uint32(cK+fl)))
xk=xi-xj
*_u8(a,uint32(cI+fl))=uint8(xk)
cL=4
xl=int32(*_u8(a,uint32(cJ+cL)))
xm=int32(*_u8(a,uint32(cK+cL)))
xn=xl-xm
*_u8(a,uint32(cI+cL))=uint8(xn)
bx=bw+cL
if e&-4!=bx{bw=bx
goto fY
}
if oX==0{n=ar
goto d
}
oY=bx+fi
oZ=bx+f
o0=bx+ar
fZ:fm=1
fn=oZ+fm
fo=o0+fm
fp=oY+fm
o1=oX
f0:xo=int32(*_u8(a,uint32(fn)))
xp=int32(*_u8(a,uint32(fp)))
xq=xo-xp
*_u8(a,uint32(fo))=uint8(xq)
cM=1
o2=o1-cM
if o2!=0{fn=fn+cM
fo=fo+cM
fp=fp+cM
o1=o2
goto f0
}
n=ar
goto d
fX:oY=fi
oZ=f
o0=ar
goto fZ
bk:cR=0
goto N
bm:o5=256-o4
goto bn
bo: *_i32(a,uint32(b)+404)=cN
*_i32(a,uint32(b)+400)=o6
goto bp
bq:by= *_i32(a,uint32(b)+400)
xv=3
*_u8(a,uint32(by))=uint8(xv)
fv=1
fw=f+fv
fx=by+fv
xw= *_i32(a,uint32(b)+392)
fy=xw+fv
if d==0{bA=fw
bB=fx
bC=fy
goto Y
}
o7=3
o8=d&o7
if uint32(o7)<=uint32(d-1){goto f1
}
pb=fw
pc=fx
pd=fy
f2:pe=o8
fE=pb
fF=pc
fG=pd
f3:xJ=int32(*_u8(a,uint32(fE)))
xK=int32(*_u8(a,uint32(fG)))
bz=1
xL=xJ-int32(uint32(xK)>>(uint(bz)%32))
*_u8(a,uint32(fF))=uint8(xL)
pf=fE+bz
pg=fF+bz
ph=fG+bz
pi=pe-bz
if pi!=0{pe=pi
fE=pf
fF=pg
fG=ph
goto f3
}
bA=pf
bB=pg
bC=ph
Y:if uint32(e)<=uint32(d){n=by
goto d
}
pj=1
pk=d+pj
if(e-d)&pj!=0{goto f4
}
pl=bA
pm=bB
pn=d
po=bC
pp=f
f5:if pk==e{n=by
goto d
}
cU=pp+2
cV=pl
cW=pm
cX=po
pq=e-pn
f6:xQ=int32(*_u8(a,uint32(cV)))
aS=1
xR=int32(*_u8(a,uint32(cU-aS)))
xS=int32(*_u8(a,uint32(cX)))
xT=xQ-int32(uint32(xR+xS)>>(uint(aS)%32))
*_u8(a,uint32(cW))=uint8(xT)
xU=int32(*_u8(a,uint32(cV+aS)))
xV=int32(*_u8(a,uint32(cU)))
xW=int32(*_u8(a,uint32(cX+aS)))
xX=xU-int32(uint32(xV+xW)>>(uint(aS)%32))
*_u8(a,uint32(cW+aS))=uint8(xX)
bE=2
pr=pq-bE
if pr!=0{cU=cU+bE
cV=cV+bE
cW=cW+bE
cX=cX+bE
pq=pr
goto f6
}
n=by
goto d
f1:aP=fw
aQ=fx
aR=fy
o9=d&60
f7:xx=int32(*_u8(a,uint32(aP)))
xy=int32(*_u8(a,uint32(aR)))
as=1
xz=xx-int32(uint32(xy)>>(uint(as)%32))
*_u8(a,uint32(aQ))=uint8(xz)
xA=int32(*_u8(a,uint32(aP+as)))
xB=int32(*_u8(a,uint32(aR+as)))
xC=xA-int32(uint32(xB)>>(uint(as)%32))
*_u8(a,uint32(aQ+as))=uint8(xC)
fz=2
xD=int32(*_u8(a,uint32(aP+fz)))
xE=int32(*_u8(a,uint32(aR+fz)))
xF=xD-int32(uint32(xE)>>(uint(as)%32))
*_u8(a,uint32(aQ+fz))=uint8(xF)
fA=3
xG=int32(*_u8(a,uint32(aP+fA)))
xH=int32(*_u8(a,uint32(aR+fA)))
xI=xG-int32(uint32(xH)>>(uint(as)%32))
*_u8(a,uint32(aQ+fA))=uint8(xI)
cT=4
fB=aP+cT
fC=aQ+cT
fD=aR+cT
pa=o9-cT
if pa!=0{aP=fB
aQ=fC
aR=fD
o9=pa
goto f7
}
if o8==0{bA=fB
bB=fC
bC=fD
goto Y
}
pb=fB
pc=fC
pd=fD
goto f2
f4:xM=int32(*_u8(a,uint32(bA)))
xN=int32(*_u8(a,uint32(f)+1))
xO=int32(*_u8(a,uint32(bC)))
bD=1
xP=xM-int32(uint32(xN+xO)>>(uint(bD)%32))
*_u8(a,uint32(bB))=uint8(xP)
pl=bA+bD
pm=bB+bD
pn=pk
po=bC+bD
pp=f+bD
goto f5
bt:pw=256-pv
goto bu
bv:py=256-px
goto bw
bx:pC=256-pB
goto by
bA:pG=256-pF
goto bB
bC: *_i32(a,uint32(b)+404)=cY
*_i32(a,uint32(b)+400)=pH
goto bD
D:if uint32(e)<=uint32(d){n=c8
goto d
}
gR=c9
gS=gO
gT=gP
gU=gQ
gV=pI+1
qn=e-d
f8:yx=int32(*_u8(a,uint32(gU)))
gW=int32(*_u8(a,uint32(gV)))
qo=int32(*_u8(a,uint32(gS)))
qp=int32(*_u8(a,uint32(gR)))
gX=qp-gW
qq=31
qr=gX>>(uint(qq)%32)
qs=gX^qr-qr
gY=qo-gW
qt=gX+gY
qu=qt>>(uint(qq)%32)
qv=qt^qu-qu
if uint32(qv)<uint32(qs){goto f9
}
gZ=qo
ga:qw=gY>>31
qx=gY^qw-qw
if uint32(qv)<uint32(qx){goto gb
}
qy=qp
gc:if uint32(qs)<uint32(qx){goto gd
}
qz=qy
ge:yy=yx-qz
*_u8(a,uint32(gT))=uint8(yy)
aX=1
qA=qn-aX
if qA!=0{gR=gR+aX
gS=gS+aX
gT=gT+aX
gU=gU+aX
gV=gV+aX
qn=qA
goto f8
}
n=c8
goto d
Z:gL=qf
gM=qg
gN=qh
qi=pK
gf:yu=int32(*_u8(a,uint32(gN)))
yv=int32(*_u8(a,uint32(gL)))
yw=yu-yv
*_u8(a,uint32(gM))=uint8(yw)
di=1
qj=gL+di
qk=gM+di
ql=gN+di
qm=qi-di
if qm!=0{gL=qj
gM=qk
gN=ql
qi=qm
goto gf
}
gO=qj
gP=qk
gQ=ql
goto D
gg:if pK==0{gO=gb
gP=gc
gQ=gd
goto D
}
qf=gb
qg=gc
qh=gd
goto Z
bE:c8= *_i32(a,uint32(b)+400)
x9=4
*_u8(a,uint32(c8))=uint8(x9)
f5=1
c9=f+f5
pI= *_i32(a,uint32(b)+392)
f6=pI+f5
f7=c8+f5
if d==0{goto gh
}
pJ=3
pK=d&pJ
if uint32(d-1)<uint32(pJ){goto gi
}
aT=f6
aU=f7
aV=c9
pL=d&60
gj:ya=int32(*_u8(a,uint32(aV)))
yb=int32(*_u8(a,uint32(aT)))
yc=ya-yb
*_u8(a,uint32(aU))=uint8(yc)
f8=1
yd=int32(*_u8(a,uint32(aV+f8)))
ye=int32(*_u8(a,uint32(aT+f8)))
yf=yd-ye
*_u8(a,uint32(aU+f8))=uint8(yf)
f9=2
yg=int32(*_u8(a,uint32(aV+f9)))
yh=int32(*_u8(a,uint32(aT+f9)))
yi=yg-yh
*_u8(a,uint32(aU+f9))=uint8(yi)
ga=3
yj=int32(*_u8(a,uint32(aV+ga)))
yk=int32(*_u8(a,uint32(aT+ga)))
yl=yj-yk
*_u8(a,uint32(aU+ga))=uint8(yl)
da=4
gb=aT+da
gc=aU+da
gd=aV+da
pM=pL-da
if pM!=0{aT=gb
aU=gc
aV=gd
pL=pM
goto gj
}
goto gg
gh:gO=f6
gP=f7
gQ=c9
goto D
gi:qf=f6
qg=f7
qh=c9
goto Z
bH:pS=256-pR
goto bI
bJ:pU=256-pT
goto bK
bL:pY=256-pX
goto bM
bO:gI=gF
goto bP
bQ:qa=gI
goto bR
bS:qb=gI
goto bT
bU:qd=256-qc
goto bV
bW: *_i32(a,uint32(b)+404)=db
*_i32(a,uint32(b)+400)=qe
goto bX
f9:gZ=gW
goto ga
gb:qy=gZ
goto gc
gd:qz=gZ
goto ge
bY:yB= *_i32(a,uint32(b)+396)
*_i32(a,uint32(b)+396)=qB
*_i32(a,uint32(b)+392)=yB
goto bZ
b0:if b==0{goto u
}
yF= *_i32(a,uint32(b)+384)
yG= *_i32(a,uint32(b)+368)
if uint32(yG)<=uint32(yF){goto u
}
qE=0
Fn25911(m,b,qE,qE,2)
a=m.M
yH=m.ExcPending
if yH!=0{goto a
}
*_i32(a,uint32(b)+488)=0
qF= *_i32(a,uint32(b)+480)
if qF!=0{goto gk
}
u:goto b1
gk:m.T0[qF].(func(*base.Module,int32))(m,b)
a=m.M
yI=m.ExcPending
if yI!=0{goto a
}
goto u
goto u
}
func Fn32707(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var kC,Y,kD,kE,kF,kG,kH,kI,kJ,fF,kK,t,kL,B,aC,kM int32
var fG,kN,kO,br,kP,fH,bs,kQ,fI,aD,kR,kS,kT,kU,ao,cY int32
var kV,fJ,fK,cZ,kW,kX,ap,d,aE,c,aq,E,aF,b,ar,as int32
var kY,kZ,C,c0,k0,c1,a2,fL,fM,fN,k1,fO,k2,k3,c2,fP int32
var f,a3,k4,l,k5,fQ,bt,k6,c3,fR,k7,fS,k8,fT,k9,la int32
var lb,fU,lc,r,ld,le,bu,lf,fV,bv,lg,c4,fW,lh,fX,li int32
var fY,c5,lj,lk,D,ll,lm,ln,fZ,bw,lo,c6,f0,lp,f1,lq int32
var f2,lr,ls,bx,lt,f3,by,lu,c7,f4,lv,f5,lw,f6,c8,lx int32
var ly,at,lz,lA,f7,f8,lB,lC,lD,f9,ga,lE,gb,lF,T,lG int32
var lH,lI,gc,bz,lJ,c9,gd,lK,ge,lL,da,lM,lN,a4,lO,gf int32
var bA,lP,db,gg,lQ,gh,lR,gi,lS,lT,dc,lU,gj,bB,lV,dd int32
var gk,lW,gl,lX,gm,gn,lY,gp,bC,lZ,de,gq,l3,gr,l4,gs int32
var gt,l5,l6,gu,bD,gv,l7,l8,df,l9,gw,bE,ma,dg,gx,mb int32
var gy,mc,gz,dh,md,me,di,gA,gB,gC,bF,gD,mf,gE,mg,mh int32
var mi,mj,a5,gF,mk,gG,bG,ml,dj,gH,mm,gI,mn,gJ,mo,mp int32
var a6,mq,mr,dk,ms,mt,mu,gK,gL,mv,gM,dl,gN,au,bH,dm int32
var bI,mw,mx,my,mz,mA,mB,v,mC,mD,U,mE,mF,mG,Z,mH int32
var mI,mJ,gO,gP,mK,mL,mM,mN,gQ,mO,mP,mQ,mR,mS,gR,mT int32
var mU,mV,mW,mX,w,mY,gS,mZ,m0,gT,m1,m2,m3,gU,m4,a7 int32
var bJ,gV,m5,m6,gW,m7,m8,m9,na,nb,bK,dn,gX,nc,gY,nd int32
var ne,nf,ng,nh,ni,nj,nk,nl,nm,nn,gZ,g0,g1,no,np,nq int32
var nr,ns,nt,nu,g2,nv,nw,nx,ny,nz,g3,nA,nB,nC,nD,nE int32
var nF,nG,nH,g4,g5,nI,n,nJ,nK,aG,do,nL,g6,bL,nM,dp int32
var g7,nN,g8,nO,g9,nP,nQ,Q,aa,nR,nS,nT,ha,bM,nU,dq int32
var hb,nV,hc,nW,hd,nX,nY,dr,bN,nZ,he,bO,n0,ds,hf,n1 int32
var hg,n2,hh,hi,hj,dt,n3,n4,aH,bP,n5,n6,hk,hl,n7,n8 int32
var ah,n9,oa,hm,hn,g,ob,V,oc,u,od,x,oe,of,ho,og int32
var aI,du,hp,oh,dv,hq,oi,oj,ok,hr,ol,dw,om,on,hs,oo int32
var op,oq,or,os,ot,ou,ov,dx,ht,ow,ox,hu,oy,oz,oA,oB int32
var oC,oD,oE,oF,i,bQ,oG,aJ,dy,hv,oH,dz,hw,oI,oJ,oK int32
var hx,oL,dA,J,oM,oN,bR,oO,dB,oP,oQ,oR,oS,a8,dC,hy int32
var oT,oU,oV,oW,oX,oY,oZ,dD,o0,o1,o2,o3,o4,o5,o6,hz int32
var o7,o8,o9,pa,o,bS,pb,aK,dE,hA,pc,dF,hB,pd,pe,pf int32
var hC,pg,dG,K,ph,pi,bT,pj,dH,pk,pl,pm,pn,a9,dI,hD int32
var po,pp,pq,pr,ps,pt,pu,dJ,pv,pw,hE,av,hF,px,hG,F int32
var py,pz,L,W,hH,hI,hJ,dK,dL,bU,hK,dM,hL,dN,dO,bV int32
var hM,dP,hN,bW,dQ,bX,hO,dR,hP,dS,hQ,ab,ac,ai,aL,pA int32
var dT,bY,bZ,dU,hR,dV,hS,hT,dW,b0,b1,dX,hU,hV,hW,dY int32
var b2,dZ,hX,d0,hY,hZ,d1,aj,aw,pB,h0,pC,pD,pE,pF,pG int32
var X,d2,pH,h1,b3,pI,d3,h2,pJ,h3,pK,h4,ba,bb,b4,d4 int32
var pL,pM,pN,h5,b5,pO,d5,h6,pP,h7,pQ,h8,d6,bc,pR,pS int32
var b6,h9,pT,ia,b7,pU,d7,ib,pV,ic,pW,id,ie,d8,ig,pX int32
var pY,d9,ea,ad,b8,b9,pZ,p0,p1,p2,ca,ih,p3,ii,cb,p4 int32
var eb,ij,p5,ik,p6,il,ec,im,p7,p8,cc,ak,p9,qa,aM,ed int32
var qb,qc,qd,ee,qe,qf,aN,cd,qg,qh,ef,qi,qj,qk,ql,qm int32
var p,ce,in,qn,aO,eg,io,qo,eh,ip,qp,qq,qr,iq,qs,ei int32
var N,qt,qu,cf,qv,ej,qw,qx,qy,qz,bd,ek,ir,qA,qB,qC int32
var qD,qE,qF,qG,el,qH,is,qI,qJ,qK,it,qL,qM,qN,qO,k int32
var cg,qP,aP,em,iu,qQ,en,iv,qR,qS,qT,iw,qU,eo,O,qV int32
var qW,ch,qX,ep,qY,qZ,q0,q1,be,eq,ix,q2,q3,q4,q5,q6 int32
var q7,q8,er,G,q9,ra,es,bf,rb,rc,rd,re,rf,rg,rh,ri int32
var rj,rk,rl,iy,iz,rm,rn,ro,rp,rq,rr,iA,rs,bg,iB,rt int32
var iC,ci,ru,et,iD,rv,iE,rw,iF,rx,ry,aQ,eu,rz,iG,cj int32
var rA,ev,iH,rB,iI,rC,iJ,rD,rE,ck,ew,rF,rG,iK,cl,iL int32
var rH,ex,rI,cm,rJ,s,ey,rK,aR,ez,iM,rL,eA,iN,rM,rN int32
var rO,iO,rP,eB,y,rQ,rR,eC,iP,rS,iQ,iR,iS,rT,iT,iU int32
var iV,rU,ax,R,cn,al,iW,iX,co,eD,cp,eE,iY,rV,iZ,eF int32
var i0,eG,eH,i1,i2,eI,i3,eJ,i4,eK,cq,eL,i5,rW,eM,i6 int32
var i7,i8,i9,eN,eO,eP,eQ,eR,eS,bh,aS,bi,ja,eT,S,ae int32
var rX,eU,eV,jb,eW,H,jc,rY,cr,rZ,r0,r1,eX,eY,eZ,jd int32
var aT,bj,je,jf,jg,I,r2,jh,cs,ji,r3,r4,r5,e0,e1,jj int32
var jk,jl,jm,r6,jn,aU,jo,r7,jp,jq,jr,ay,js,r8,jt,ju int32
var r9,sa,jv,jw,e2,e3,jx,jy,af,az,sb,sc,sd,aA,ct,e4 int32
var cu,se,sf,sg,sh,si,sj,aV,jz,jA,sk,e5,sl,sm,jB,sn int32
var so,e,jC,sp,jD,cv,sq,e6,jE,sr,jF,ss,jG,st,su,cw int32
var sv,jH,cx,sw,e7,jI,sx,jJ,sy,jK,e8,sz,sA,z,sB,sC int32
var sD,jL,cy,sE,e9,jM,sF,jN,sG,jO,sH,sI,cz,sJ,jP,cA int32
var sK,fa,jQ,sL,jR,sM,jS,fb,sN,sO,P,q,sP,sQ,sR,sS int32
var sT,sU,sV,sW,sX,sY,jT,sZ,s0,s1,jU,s2,s3,s4,s5,am int32
var s6,jV,jW,s7,s8,s9,ta,jX,tb,fc,tc,td,te,tf,bk,jY int32
var tg,th,ti,cB,tj,an,fd,jZ,tk,fe,j0,A,tl,cC,tm,ff int32
var tn,to,tp,tq,bl,fg,j1,tr,j2,ts,j3,j4,tt,j5,fh,tu int32
var fi,j6,tv,j7,tw,tx,j8,ty,cD,tz,tA,tB,tC,bm,cE,tD int32
var j9,tE,ag,fj,ka,cF,kb,fk,fl,aB,kc,fm,kd,fn,ke,tF int32
var kf,kg,tG,tH,cG,aW,cH,kh,cI,cJ,aX,fo,cK,ki,cL,fp int32
var kj,tI,cM,cN,fq,fr,cO,cP,cQ,bn,cR,fs,tJ,tK,ft,cS int32
var fu,fv,fw,fx,fy,kk,kl,km,kn,ko,kp,kq,tL,h,fz,j int32
var cT,fA,tM,tN,tO,tP,tQ,tR,aY,kr,aZ,tS,ks,fB,kt,ku int32
var tT,tU,tV,tW,tX,tY,tZ,t0,t1,t2,t3,t4,t5,t6,t7,t8 int32
var t9,ua,ub,uc,ud,ue,uf,fC,cU,ug,cV,uh,kv,a0,ui,uj int32
var uk,ul,fD,cW,um,cX,un,kw,a1,uo,up,uq,ur,us,ut,uu int32
var uv,uw,ux,uy,uz,uA,uB,kx int32
var fE,bo,uC,uD,uE,uF,uG,uH,uI,uJ,uK,uL,uM,uN,ky,kz int64
var kA,uO,uP,uQ,uR,uS,uT,uU,uV,uW,kB,uX,uY,uZ,u0,u1 int64
var u2,u3,u4,u5,u6,u7,u8,u9,va,vb,vc,vd,ve,vf,vg,vh int64
var vi,vj,vk,vl,vm,vn,vo,vp,vq,vr,vs,vt,vu,vv,vw,vx int64
var vy,vz,vA,vB,vC,vD,vE,vF,vG,vH,vI,vJ,vK,vL,vM,vN int64
var vO,bp,bq int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=kN,kT,k2,ms,mL,mU,m4,m7,oj,om,or,ot,oz,oB,oD,oJ
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=oT,oV,oY,o4,pe,po,pq,pt,qb,qe,qi,qj,qq,qA,qC,qF
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=qS,q2,q4,q7,rN,sc,sl,tz,tB,tM,tO,tW,tY,t6,uc,ue
_,_,_,_,_=uk,uq,us,uy,uA
kC=m.G0
Y=kC-480
m.G0=Y
kD= *_i32(a,uint32(l2))
if 0<kD{goto r
}
kE= *(*int32)(unsafe.Add(a,_consts[38]))
if kE==2{goto I
}
kF=Fn35370(m,28248072)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
if kF==0{goto I
}
Fn32708(m,l2)
a=m.M
kH=m.ExcPending
if kH!=0{goto a
}
kI= *_i32(a,uint32(l2))
*(*int32)(unsafe.Add(a,_consts[39]))=kI
Fn35371(m,28248072)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
aY:kK= *_i32(a,uint32(l2))
if 0<kK{goto r
}
t=Y+248
kL=m.G0
B=kL-128
m.G0=B
aC=Fn35514(m,B- -64,l1)
a=m.M
kM=m.ExcPending
if kM!=0{goto a
}
fG=32
*_u16(a,uint32(B)+32)=uint16(fG)
kN=Fn35502(m,aC,B+fG,0,1)
a=m.M
kO=m.ExcPending
if kO!=0{goto a
}
fE=0
*_i64(a,uint32(t)+8)=fE
*_i32(a,uint32(t)+4)=2
*_i64(a,uint32(B)+54)=fE
*_i64(a,uint32(B)+48)=fE
br=Y+264
kP=17
*_u8(a,uint32(br)+10)=uint8(kP)
fH=0
*_u16(a,uint32(br)+8)=uint16(fH)
*_i32(a,uint32(br)+4)=fH
*_i32(a,uint32(br))=25849780
bs=Y+276
kQ=17
*_u8(a,uint32(bs)+10)=uint8(kQ)
fI=0
*_u16(a,uint32(bs)+8)=uint16(fI)
*_i32(a,uint32(bs)+4)=fI
*_i32(a,uint32(bs))=25849780
aD=0
*_u8(a,uint32(t)+108)=uint8(aD)
*_i32(a,uint32(t)+88)= -2
kR=65533
*_u16(a,uint32(t)+76)=uint16(kR)
*_i32(a,uint32(t)+72)=4
*_i32(a,uint32(t)+64)=aD
*_i32(a,uint32(t)+40)=aD
bo=0
*_i64(a,uint32(t)+168)=bo
*_u16(a,uint32(t)+164)=uint16(aD)
*_i64(a,uint32(t)+156)=bo
*_i32(a,uint32(t)+132)=2
*_u8(a,uint32(t)+128)=uint8(aD)
*_i64(a,uint32(t)+120)=38654705671
*_i64(a,uint32(t)+112)=bo
kS=65535
*_u16(a,uint32(t)+100)=uint16(kS)
*_i64(a,uint32(t)+136)=bo
*_i64(a,uint32(t)+144)=bo
*_u16(a,uint32(t)+152)=uint16(aD)
*_i64(a,uint32(t)+176)=12884901888
kT=Fn34399(m,Y+432)
a=m.M
kU=m.ExcPending
if kU!=0{goto a
}
ao=B+32
cY=0
*_i32(a,uint32(ao)+4)=cY
*_i32(a,uint32(ao))=aC
kV= *_i32(a,uint32(aC)+8)
fJ=int32(*_i16(a,uint32(aC)+4))
*_u8(a,uint32(ao)+12)=uint8(cY)
if fJ<cY{goto aZ
}
fK=fJ>>5
a0: *_i32(a,uint32(ao)+8)=fK
*_i32(a,uint32(B)+28)= -1
cZ= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(B)+24)=cZ
*_i32(a,uint32(B)+20)=cZ
*_i32(a,uint32(B)+16)=0
*_i32(a,uint32(B)+12)=cZ
kW= *_i32(a,uint32(ao)+8)
kX= *_i32(a,uint32(ao)+4)
if kW-kX<=0{h=l0
fz=l2
j=Y
cT=B
fA=aC
goto J
}
ap=l0
d=l2
aE=0
c=t
aq=Y
E=B
aF=0
b=ao
ar=aC
as=Y+476
a1:kY= *_i32(a,uint32(b))
kZ= *_i32(a,uint32(b)+4)
C=Fn35538(m,kY,kZ+aF)
a=m.M
c0=0
if C<c0{c1=c0
goto K
}
if uint32(C)<=255{goto a2
}
if 27<uint32(C-8206){c1=c0
goto K
}
c1=base.B2i32(uint32(C-8232)<4294967272)
K:a2=c1
a3:if C==47{goto L
}
if a2!=0{goto L
}
if uint32(C)<65536{goto a4
}
fL=2
a5:fM=fL+aF
if aE!=0{cM=ap
cN=d
fq=aE
fr=c
cO=aq
cP=E
cQ=fM
bn=b
cR=ar
fs=as
goto M
}
fN=E+16
if 65536<=C{goto a6
}
fO=C
a7:k2=Fn34939(m,fN,fO)
a=m.M
a8:cM=ap
cN=d
fq=0
fr=c
cO=aq
cP=E
cQ=fM
bn=b
cR=ar
fs=as
M:tJ= *_i32(a,uint32(bn)+8)
tK= *_i32(a,uint32(bn)+4)
if cQ<tJ-tK{ap=cM
d=cN
aE=fq
c=fr
aq=cO
E=cP
aF=cQ
b=bn
ar=cR
as=fs
goto a1
}
h=cM
fz=cN
j=cO
cT=cP
fA=cR
J:tM=Fn32234(m,cT+16)
a=m.M
tN=m.ExcPending
if tN!=0{goto a
}
tO=Fn35521(m,fA)
a=m.M
tP=m.ExcPending
if tP!=0{goto a
}
m.G0=cT+128
tQ= *_i32(a,uint32(fz))
if 0<tQ{goto a9
}
Fn32442(m,j+16)
a=m.M
tR=m.ExcPending
if tR!=0{goto a
}
aY=j+248
kr=16
aZ=j+kr
tS= *_i32(a,uint32(aZ)+12)
*_i32(a,uint32(h)+12)=tS
vH= *_i64(a,uint32(aZ)+4)
*_i64(a,uint32(h)+4)=vH
Fn32293(m,h+kr,j+32)
a=m.M
Fn32293(m,h+28,j+44)
a=m.M
base.MemoryCopy(m,h+40,j+56,int32(69))
ks=h+112
fB=j+128
kt= *_i32(a,uint32(fB))
*_i32(a,uint32(ks))=kt
ku=1
if uint32(kt-ku)<=uint32(ku){goto ba
}
bb:vI= *_i64(a,uint32(aZ)+128)
*_i64(a,uint32(h)+128)=vI
vJ= *_i64(a,uint32(aZ)+120)
*_i64(a,uint32(h)+120)=vJ
Fn32605(m,h+136,j+152)
a=m.M
Fn32722(m,h+148,j+164)
a=m.M
Fn32722(m,h+160,j+176)
a=m.M
tU= *_i32(a,uint32(aZ)+180)
*_i32(a,uint32(h)+180)=tU
vK= *_i64(a,uint32(aZ)+172)
*_i64(a,uint32(h)+172)=vK
Fn34403(m,h+184,j+200)
a=m.M
tV= *_i32(a,uint32(aY)+12)
*_i32(a,uint32(h)+12)=tV
vL= *_i64(a,uint32(aY)+4)
*_i64(a,uint32(h)+4)=vL
tW=Fn32290(m,h+16,j+264)
a=m.M
tX=m.ExcPending
if tX!=0{goto a
}
tY=Fn32290(m,h+28,j+276)
a=m.M
tZ=m.ExcPending
if tZ!=0{goto a
}
base.MemoryCopy(m,h+40,j+288,int32(69))
Fn32715(m,h+112,j+360)
a=m.M
t0=m.ExcPending
if t0!=0{goto a
}
vM= *_i64(a,uint32(aY)+128)
*_i64(a,uint32(h)+128)=vM
vN= *_i64(a,uint32(aY)+120)
*_i64(a,uint32(h)+120)=vN
Fn32604(m,h+136,j+384)
a=m.M
t1=m.ExcPending
if t1!=0{goto a
}
Fn32721(m,h+148,j+396)
a=m.M
t2=m.ExcPending
if t2!=0{goto a
}
Fn32721(m,h+160,j+408)
a=m.M
t3=m.ExcPending
if t3!=0{goto a
}
t4= *_i32(a,uint32(aY)+180)
*_i32(a,uint32(h)+180)=t4
vO= *_i64(a,uint32(aY)+172)
*_i64(a,uint32(h)+172)=vO
Fn34404(m,h+184,j+432)
a=m.M
t5=m.ExcPending
if t5!=0{goto a
}
t6=Fn34397(m,j+200)
a=m.M
t7=m.ExcPending
if t7!=0{goto a
}
Fn32724(m,j+176)
a=m.M
t8=m.ExcPending
if t8!=0{goto a
}
Fn32724(m,j+164)
a=m.M
t9=m.ExcPending
if t9!=0{goto a
}
Fn32607(m,j+152)
a=m.M
ua=m.ExcPending
if ua!=0{goto a
}
Fn32717(m,j+128)
a=m.M
ub=m.ExcPending
if ub!=0{goto a
}
uc=Fn32298(m,j+44)
a=m.M
ud=m.ExcPending
if ud!=0{goto a
}
ue=Fn32298(m,j+32)
a=m.M
uf=m.ExcPending
if uf!=0{goto a
}
bc:us=Fn34397(m,j+432)
a=m.M
ut=m.ExcPending
if ut!=0{goto a
}
Fn32724(m,j+408)
a=m.M
uu=m.ExcPending
if uu!=0{goto a
}
Fn32724(m,j+396)
a=m.M
uv=m.ExcPending
if uv!=0{goto a
}
Fn32607(m,j+384)
a=m.M
uw=m.ExcPending
if uw!=0{goto a
}
Fn32717(m,j+360)
a=m.M
ux=m.ExcPending
if ux!=0{goto a
}
uy=Fn32298(m,j+276)
a=m.M
uz=m.ExcPending
if uz!=0{goto a
}
uA=Fn32298(m,j+264)
a=m.M
uB=m.ExcPending
if uB!=0{goto a
}
kx=j
bd:m.G0=kx+480
return
a9:fD=0
base.MemoryFill(m,h,fD,int32(232))
*_i32(a,uint32(h)+4)=2
cW=h+16
um=17
*_u8(a,uint32(cW)+10)=uint8(um)
*_u16(a,uint32(cW)+8)=uint16(fD)
*_i32(a,uint32(cW)+4)=fD
*_i32(a,uint32(cW))=25849780
cX=h+28
un=17
*_u8(a,uint32(cX)+10)=uint8(un)
kw=0
*_u16(a,uint32(cX)+8)=uint16(kw)
*_i32(a,uint32(cX)+4)=kw
*_i32(a,uint32(cX))=25849780
a1=0
*_u8(a,uint32(h)+108)=uint8(a1)
*_i32(a,uint32(h)+88)= -2
uo=65533
*_u16(a,uint32(h)+76)=uint16(uo)
*_i32(a,uint32(h)+72)=4
*_i32(a,uint32(h)+64)=a1
*_i32(a,uint32(h)+40)=a1
bq=0
*_i64(a,uint32(h)+168)=bq
*_u16(a,uint32(h)+164)=uint16(a1)
*_i64(a,uint32(h)+156)=bq
*_i32(a,uint32(h)+132)=2
*_u8(a,uint32(h)+128)=uint8(a1)
*_i64(a,uint32(h)+120)=38654705671
*_i64(a,uint32(h)+112)=bq
up=65535
*_u16(a,uint32(h)+100)=uint16(up)
*_i64(a,uint32(h)+136)=bq
*_i64(a,uint32(h)+144)=bq
*_u16(a,uint32(h)+152)=uint16(a1)
*_i64(a,uint32(h)+176)=12884901888
uq=Fn34399(m,h+184)
a=m.M
ur=m.ExcPending
if ur!=0{goto a
}
goto bc
r:fC=0
base.MemoryFill(m,l0,fC,int32(232))
*_i32(a,uint32(l0)+4)=2
cU=l0+16
ug=17
*_u8(a,uint32(cU)+10)=uint8(ug)
*_u16(a,uint32(cU)+8)=uint16(fC)
*_i32(a,uint32(cU)+4)=fC
*_i32(a,uint32(cU))=25849780
cV=l0+28
uh=17
*_u8(a,uint32(cV)+10)=uint8(uh)
kv=0
*_u16(a,uint32(cV)+8)=uint16(kv)
*_i32(a,uint32(cV)+4)=kv
*_i32(a,uint32(cV))=25849780
a0=0
*_u8(a,uint32(l0)+108)=uint8(a0)
*_i32(a,uint32(l0)+88)= -2
ui=65533
*_u16(a,uint32(l0)+76)=uint16(ui)
*_i32(a,uint32(l0)+72)=4
*_i32(a,uint32(l0)+64)=a0
*_i32(a,uint32(l0)+40)=a0
bp=0
*_i64(a,uint32(l0)+168)=bp
*_u16(a,uint32(l0)+164)=uint16(a0)
*_i64(a,uint32(l0)+156)=bp
*_i32(a,uint32(l0)+132)=2
*_u8(a,uint32(l0)+128)=uint8(a0)
*_i64(a,uint32(l0)+120)=38654705671
*_i64(a,uint32(l0)+112)=bp
uj=65535
*_u16(a,uint32(l0)+100)=uint16(uj)
*_i64(a,uint32(l0)+136)=bp
*_i64(a,uint32(l0)+144)=bp
*_u16(a,uint32(l0)+152)=uint16(a0)
*_i64(a,uint32(l0)+176)=12884901888
uk=Fn34399(m,l0+184)
a=m.M
ul=m.ExcPending
if ul!=0{goto a
}
kx=Y
goto bd
I:fF= *(*int32)(unsafe.Add(a,_consts[39]))
if fF<=0{goto aY
}
*_i32(a,uint32(l2))=fF
goto r
a:return
aZ:fK=kV
goto a0
N:tL= *_i32(a,uint32(ko)+4)
*_i32(a,uint32(kq))=tL
h=kk
fz=kl
j=km
cT=kn
fA=kp
goto J
be: *_i32(a,uint32(cS))=65811
kk=ft
kl=cS
km=fu
kn=fv
ko=fw
kp=fx
kq=fy
goto N
s:goto be
a2:k0=int32(*_u8(a,uint32(C)+uint32(_consts[41])))
a2=int32(uint32(k0)>>2)&1
goto a3
L:if aF!=0{goto bf
}
if aE!=0{ft=ap
cS=d
fu=aq
fv=E
fw=b
fx=ar
fy=as
goto s
}
cG=ap
aW=0
cH=d
kh=c
cI=aq
cJ=E
aX=b
fo=C
cK=ar
ki=a2
cL=as
bg:if base.B2i32(aW==0)&base.B2i32(fo==47)!=0{ft=cG
cS=cH
fu=cI
fv=cJ
fw=aX
fx=cK
fy=cL
goto s
}
if ki==0{goto bh
}
if aW==0{goto bi
}
if uint32(aW-4)<9{ft=cG
cS=cH
fu=cI
fv=cJ
fw=aX
fx=cK
fy=cL
goto s
}
fp=0
O:if uint32(fo)<65536{goto bj
}
kj=2
bk:tI= *_i32(a,uint32(aX)+4)
*_i32(a,uint32(aX)+4)=tI+kj
cM=cG
cN=cH
fq=fp
fr=kh
cO=cI
cP=cJ
cQ=0
bn=aX
cR=cK
fs=cL
goto M
a4:fL=1
goto a5
a6:k1=Fn34939(m,fN,(int32(uint32(C)>>10)+55232)&65535)
a=m.M
if k1&1==0{goto a8
}
fO=C&1023|56320
goto a7
bf:k3= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+8)=k3+aF
if aE==0{goto bl
}
V=0
oc=m.G0
u=oc-80
m.G0=u
switch aE-1{case 0:goto bm
case 1:goto bn
case 2:goto P
case 3:goto bo
case 4:goto bp
case 5:goto bq
case 6:goto br
case 7:goto bs
case 8:goto bt
case 9:goto bu
case 10:goto bv
case 11:goto bw
default:}
Q: *_i32(a,uint32(d))=65811
c:ag=0
e:m.G0=u+80
fj=ap
ka=ag
cF=d
kb=c
fk=aq
fl=E
aB=b
kc=C
fm=ar
kd=a2
fn=as
bx:ke= *_i32(a,uint32(aB))
tF= *_i32(a,uint32(ke)+8)
kf=int32(*_i16(a,uint32(ke)+4))
if kf<0{goto by
}
kg=kf>>5
bz: *_i32(a,uint32(aB)+8)=kg
tG= *_i32(a,uint32(cF))
if 0<tG{kk=fj
kl=cF
km=fk
kn=fl
ko=aB
kp=fm
kq=fn
goto N
}
tH= *_i32(a,uint32(aB)+4)
*_i32(a,uint32(aB)+4)=tH+aF
cG=fj
aW=ka
cH=cF
kh=kb
cI=fk
cJ=fl
aX=aB
fo=kc
cK=fm
ki=kd
cL=fn
goto bg
bl:c2=E+16
fP=48
f=E+fP
a3=0
k4=m.G0
l=k4-fP
m.G0=l
k5= *_i32(a,uint32(b)+4)
fQ=k5+a3
bt= *_i32(a,uint32(b))
k6= *_i32(a,uint32(bt)+8)
c3=int32(*_i16(a,uint32(bt)+4))
if c3<a3{goto bA
}
fR=c3>>5
bB:if uint32(fQ)<uint32(fR){goto bC
}
fT=65535
bD:switch fT-46{case 0:goto bE
default:case 2:goto bF
case 18:goto bG
case 23:goto bH
}
gK= *_i32(a,uint32(c2)+8)
if gK!=0{goto bI
}
gN=0
bJ:if uint32(gN-4)<=4294967293{goto bK
}
au= *_i32(a,uint32(c2)+8)
bH=int32(*_i16(a,uint32(au)))
dm=bH&65535
if bH<0{goto bL
}
if uint32(bH)<=16447{goto bM
}
if uint32(bH)<=32703{goto bN
}
mA=int32(*_u16(a,uint32(au)+4))
mB=int32(*_u16(a,uint32(au)+2))
v=mA|mB<<16
i:switch v{case 0,1,2,3,4:goto bO
case 5,6,7:goto bP
case 8:goto bQ
case 9,10,11,12:goto bR
case 13,14,15,16,17,18,19,20,21,22,23:goto bS
case 24:goto bT
case 25,26,27,28,29:goto bU
case 30:goto bV
case 31,32,33,34,35,36,37:goto bW
case 38,39,40,41,42,43,44,45,46:goto bX
case 47,48:goto bY
case 49:goto bZ
case 50:goto b0
case 51:goto b1
case 52:goto b2
case 53:goto b3
case 54:goto b4
case 55:goto b5
case 56:goto b6
case 57:goto b7
default:}
base.Wasm_trap_unreachable()
for{}
b:m.G0=l+48
*_i32(a,uint32(E)+28)= -1
ob= *_i32(a,uint32(E)+20)
*_i32(a,uint32(E)+24)=ob
fj=ap
ka=g
cF=d
kb=c
fk=aq
fl=E
aB=b
kc=C
fm=ar
kd=a2
fn=as
goto bx
b8:g4=1
*_u8(a,uint32(f)+4)=uint8(g4)
g5=0
nI=m.G0
n=nI-32
m.G0=n
nJ= *_i32(a,uint32(b)+8)
nK= *_i32(a,uint32(b)+4)
if nJ-nK<2{Q=g5
aa=g4
goto R
}
aG=g5
b9:do=aG+1
nL= *_i32(a,uint32(b)+4)
g6=nL+do
bL= *_i32(a,uint32(b))
nM= *_i32(a,uint32(bL)+8)
dp=int32(*_i16(a,uint32(bL)+4))
if dp<0{goto ca
}
g7=dp>>5
cb:if uint32(g6)<uint32(g7){goto cc
}
g9=65535
cd:if g9!=48{goto ce
}
nP= *_i32(a,uint32(b)+8)
nQ= *_i32(a,uint32(b)+4)
if aG+2<nP-nQ{aG=do
goto b9
}
Q=do
aa=aG+2
R:nR= *_i32(a,uint32(b)+8)
nS= *_i32(a,uint32(b)+4)
if nR-nS<=aa{goto cf
}
nT= *_i32(a,uint32(b)+4)
ha=nT+aa
bM= *_i32(a,uint32(b))
nU= *_i32(a,uint32(bM)+8)
dq=int32(*_i16(a,uint32(bM)+4))
if dq<0{goto cg
}
hb=dq>>5
ch:if uint32(ha)<uint32(hb){goto ci
}
hd=65535
cj:if hd&65534==42{goto ck
}
nX= *_i32(a,uint32(b)+8)
nY= *_i32(a,uint32(b)+4)
if nX-nY<=aa{goto cl
}
dr=Q
bN=aa
cm:nZ= *_i32(a,uint32(b)+4)
he=nZ+bN
bO= *_i32(a,uint32(b))
n0= *_i32(a,uint32(bO)+8)
ds=int32(*_i16(a,uint32(bO)+4))
if ds<0{goto cn
}
hf=ds>>5
co:if uint32(he)<uint32(hf){goto cp
}
hh=65535
cq:if hh!=35{aH=dr
bP=bN
goto t
}
hi=1
hj=dr+hi
dt=bN+hi
n3= *_i32(a,uint32(b)+8)
n4= *_i32(a,uint32(b)+4)
if dt<n3-n4{dr=hj
bN=dt
goto cm
}
aH=hj
bP=dt
t:n5= *_i32(a,uint32(b)+8)
n6= *_i32(a,uint32(b)+4)
if bP<n5-n6{goto S
}
if aH<Q{goto u
}
if Q<0{goto u
}
if 999<aH{goto u
}
*_i64(a,uint32(n)+16)=0
*_i32(a,uint32(n)+12)= -1
*_u16(a,uint32(n)+10)=uint16(aH)
*_u16(a,uint32(n)+8)=uint16(Q)
hk=2
cr:hl=0
*_i32(a,uint32(n)+24)=hl
*_i32(a,uint32(n))=hk
*_i32(a,uint32(c)+64)=hl
uU= *_i64(a,uint32(n)+16)
*_i64(a,uint32(c)+56)=uU
uV= *_i64(a,uint32(n)+8)
*_i64(a,uint32(c)+48)=uV
uW= *_i64(a,uint32(n))
*_i64(a,uint32(c)+40)=uW
v:m.G0=n+32
g=2
goto b
bF:gE=1
mg=int32(*_u8(a,uint32(f)+8))
if mg==gE{goto cs
}
mh=1
*_u8(a,uint32(f)+8)=uint8(mh)
mi= *_i32(a,uint32(b)+8)
mj= *_i32(a,uint32(b)+4)
if mi-mj<2{a6=gE
goto T
}
a5=0
ct:gF=a5+1
mk= *_i32(a,uint32(b)+4)
gG=mk+gF
bG= *_i32(a,uint32(b))
ml= *_i32(a,uint32(bG)+8)
dj=int32(*_i16(a,uint32(bG)+4))
if dj<0{goto cu
}
gH=dj>>5
cv:if uint32(gG)<uint32(gH){goto cw
}
gJ=65535
cx:if gJ!=48{a6=a5
goto T
}
mo= *_i32(a,uint32(b)+8)
mp= *_i32(a,uint32(b)+4)
if a5+2<mo-mp{a5=gF
goto ct
}
a6=a5+2
T:mq= *_i32(a,uint32(b)+8)
mr= *_i32(a,uint32(b)+4)
if a6<mq-mr{goto cy
}
dk=l+16
if uint32(a6)<=999{goto cz
}
mt=1
*_u8(a,uint32(dk)+8)=uint8(mt)
*_i32(a,uint32(dk))=65810
cA:mu=int32(*_u8(a,uint32(l)+24))
*_u8(a,uint32(c)+108)=uint8(mu)
uM= *_i64(a,uint32(l)+16)
*_i64(a,uint32(c)+100)=uM
g=0
goto b
bH:lE=int32(*_u8(a,uint32(f)))
if lE==1{goto cB
}
gb=1
*_u8(a,uint32(f))=uint8(gb)
lF=m.G0
T=lF-48
m.G0=T
lG= *_i32(a,uint32(b)+8)
lH= *_i32(a,uint32(b)+4)
if lG-lH==1{goto f
}
lI= *_i32(a,uint32(b)+4)
gc=lI+1
bz= *_i32(a,uint32(b))
lJ= *_i32(a,uint32(bz)+8)
c9=int32(*_i16(a,uint32(bz)+4))
if c9<0{goto cC
}
gd=c9>>5
cD:if uint32(gc)<uint32(gd){goto cE
}
da=65535
cF:if da==69{goto cG
}
a4=gb
cH:lO= *_i32(a,uint32(b)+4)
gf=lO+a4
bA= *_i32(a,uint32(b))
lP= *_i32(a,uint32(bA)+8)
db=int32(*_i16(a,uint32(bA)+4))
if db<0{goto cI
}
gg=db>>5
cJ:if uint32(gf)<uint32(gg){goto cK
}
gi=65535
cL:if gi==43{goto cM
}
bD=a4
gv=a3
cN:l7= *_i32(a,uint32(b)+8)
l8= *_i32(a,uint32(b)+4)
if bD<l7-l8{goto cO
}
di=a3
cP:if da==69{goto cQ
}
gB=T+12
*_i64(a,uint32(gB)+4)=65537
*_i32(a,uint32(gB))=0
cR:gC=T+24
*_i32(a,uint32(gC))=0
uI=int64(*_u32(a,uint32(T+12)+4))
*_i64(a,uint32(gC)+4)=uI|base.I64_extend_i32_u(gv)<<32
bF=T+36
gD=T+24
if uint32(di-1)<=998{goto cS
}
*_i32(a,uint32(bF)+4)=65810
*_i32(a,uint32(bF))=3
cT:mf= *_i32(a,uint32(T)+44)
*_i32(a,uint32(c)+12)=mf
uL= *_i64(a,uint32(T)+36)
*_i64(a,uint32(c)+4)=uL
cU:m.G0=T+48
g=0
goto b
bG:la=int32(*_u8(a,uint32(f)+4))
if la==1{goto cV
}
lb=1
*_u8(a,uint32(f)+4)=uint8(lb)
fU=0
lc=m.G0
r=lc-32
m.G0=r
ld= *_i32(a,uint32(b)+8)
le= *_i32(a,uint32(b)+4)
if ld-le<=0{D=fU
goto U
}
bu=fU
cW:lf= *_i32(a,uint32(b)+4)
fV=lf+bu
bv= *_i32(a,uint32(b))
lg= *_i32(a,uint32(bv)+8)
c4=int32(*_i16(a,uint32(bv)+4))
if c4<0{goto cX
}
fW=c4>>5
cY:if uint32(fV)<uint32(fW){goto cZ
}
fY=65535
c0:if fY!=64{D=bu
goto U
}
c5=bu+1
lj= *_i32(a,uint32(b)+8)
lk= *_i32(a,uint32(b)+4)
if c5<lj-lk{bu=c5
goto cW
}
D=c5
U:ll= *_i32(a,uint32(b)+8)
lm= *_i32(a,uint32(b)+4)
if ll-lm<=D{at=D
goto w
}
ln= *_i32(a,uint32(b)+4)
fZ=ln+D
bw= *_i32(a,uint32(b))
lo= *_i32(a,uint32(bw)+8)
c6=int32(*_i16(a,uint32(bw)+4))
if c6<0{goto c1
}
f0=c6>>5
c2:if uint32(fZ)<uint32(f0){goto c3
}
f2=65535
c4:if f2&65534==42{goto c5
}
lr= *_i32(a,uint32(b)+8)
ls= *_i32(a,uint32(b)+4)
if lr-ls<=D{at=D
goto w
}
bx=D
c6:lt= *_i32(a,uint32(b)+4)
f3=lt+bx
by= *_i32(a,uint32(b))
lu= *_i32(a,uint32(by)+8)
c7=int32(*_i16(a,uint32(by)+4))
if c7<0{goto c7
}
f4=c7>>5
c8:if uint32(f3)<uint32(f4){goto c9
}
f6=65535
da:if f6!=35{at=bx
goto w
}
c8=bx+1
lx= *_i32(a,uint32(b)+8)
ly= *_i32(a,uint32(b)+4)
if c8<lx-ly{bx=c8
goto c6
}
at=c8
w:lz= *_i32(a,uint32(b)+8)
lA= *_i32(a,uint32(b)+4)
if at<lz-lA{goto V
}
if at<D{goto x
}
if D<=0{goto x
}
if 999<at{goto x
}
*_i64(a,uint32(r)+16)=0
*_u16(a,uint32(r)+14)=uint16(at)
*_u16(a,uint32(r)+12)=uint16(D)
*_i32(a,uint32(r)+8)= -1
f7=3
db:f8=0
*_i32(a,uint32(r)+24)=f8
*_i32(a,uint32(r))=f7
*_i32(a,uint32(c)+64)=f8
uC= *_i64(a,uint32(r)+16)
*_i64(a,uint32(c)+56)=uC
uD= *_i64(a,uint32(r)+8)
*_i64(a,uint32(c)+48)=uD
uE= *_i64(a,uint32(r))
*_i64(a,uint32(c)+40)=uE
W:m.G0=r+32
g=3
goto b
bE:k9=int32(*_u8(a,uint32(f)+4))
if k9!=1{goto b8
}
*_i32(a,uint32(d))=65811
g=0
goto b
bA:fR=k6
goto bB
bC:k7= *_i32(a,uint32(bt)+16)
if c3&2!=0{goto dc
}
fS=k7
dd:k8=int32(*_u16(a,uint32(fQ<<1+fS)))
fT=k8
goto bD
dc:fS=bt+6
goto dd
cV: *_i32(a,uint32(d))=65811
g=0
goto b
cX:fW=lg
goto cY
cZ:lh= *_i32(a,uint32(bv)+16)
if c4&2!=0{goto de
}
fX=lh
df:li=int32(*_u16(a,uint32(fV<<1+fX)))
fY=li
goto c0
de:fX=bv+6
goto df
dg:if uint32(D-1)<=998{goto dh
}
*_i32(a,uint32(r)+8)=65810
f9=9
di:ga=0
*_i32(a,uint32(r)+24)=ga
*_i32(a,uint32(r))=f9
*_i32(a,uint32(c)+64)=ga
uF= *_i64(a,uint32(r)+16)
*_i64(a,uint32(c)+56)=uF
uG= *_i64(a,uint32(r)+8)
*_i64(a,uint32(c)+48)=uG
uH= *_i64(a,uint32(r))
*_i64(a,uint32(c)+40)=uH
goto W
V: *_i32(a,uint32(d))=65811
goto W
c5:lB= *_i32(a,uint32(b)+8)
lC= *_i32(a,uint32(b)+4)
if lB-lC<=D+1{goto dg
}
goto V
c1:f0=lo
goto c2
c3:lp= *_i32(a,uint32(bw)+16)
if c6&2!=0{goto dj
}
f1=lp
dk:lq=int32(*_u16(a,uint32(fZ<<1+f1)))
f2=lq
goto c4
dj:f1=bw+6
goto dk
c7:f4=lu
goto c8
c9:lv= *_i32(a,uint32(by)+16)
if c7&2!=0{goto dl
}
f5=lv
dm:lw=int32(*_u16(a,uint32(f3<<1+f5)))
f6=lw
goto da
dl:f5=by+6
goto dm
x: *_i32(a,uint32(r)+8)=65810
f7=9
goto db
dh: *_i64(a,uint32(r)+16)=0
lD=65535
*_u16(a,uint32(r)+14)=uint16(lD)
*_u16(a,uint32(r)+12)=uint16(D)
*_i32(a,uint32(r)+8)= -1
f9=3
goto di
cB: *_i32(a,uint32(d))=65811
g=0
goto b
f: *_i32(a,uint32(d))=65811
goto cU
cC:gd=lJ
goto cD
cE:lK= *_i32(a,uint32(bz)+16)
if c9&2!=0{goto dn
}
ge=lK
do:lL=int32(*_u16(a,uint32(gc<<1+ge)))
da=lL
goto cF
dn:ge=bz+6
goto do
cG:lM= *_i32(a,uint32(b)+8)
lN= *_i32(a,uint32(b)+4)
if lM-lN==2{goto f
}
a4=2
goto cH
cI:gg=lP
goto cJ
cK:lQ= *_i32(a,uint32(bA)+16)
if db&2!=0{goto dp
}
gh=lQ
dq:lR=int32(*_u16(a,uint32(gf<<1+gh)))
gi=lR
goto cL
dp:gh=bA+6
goto dq
cM:lS= *_i32(a,uint32(b)+8)
lT= *_i32(a,uint32(b)+4)
dc=a4+1
if lS-lT==dc{goto f
}
lU= *_i32(a,uint32(b)+4)
gj=lU+dc
bB= *_i32(a,uint32(b))
lV= *_i32(a,uint32(bB)+8)
dd=int32(*_i16(a,uint32(bB)+4))
if dd<0{goto dr
}
gk=dd>>5
ds:if uint32(gj)<uint32(gk){goto dt
}
gm=65535
du:if gm!=33{goto dv
}
gt=1
dw:l5= *_i32(a,uint32(b)+8)
l6= *_i32(a,uint32(b)+4)
gu=a4+2
if l5-l6==gu{goto f
}
bD=gu
gv=gt
goto cN
dr:gk=lV
goto ds
dt:lW= *_i32(a,uint32(bB)+16)
if dd&2!=0{goto dx
}
gl=lW
dy:lX=int32(*_u16(a,uint32(gj<<1+gl)))
gm=lX
goto du
dx:gl=bB+6
goto dy
dv:gn=5
lY= *_i32(a,uint32(b)+4)
gp=lY+dc
bC= *_i32(a,uint32(b))
lZ= *_i32(a,uint32(bC)+8)
de=int32(*_i16(a,uint32(bC)+4))
if de<0{goto dz
}
gq=de>>(uint(gn)%32)
dA:if uint32(gp)<uint32(gq){goto dB
}
gs=65535
dC:if gs!=63{goto f
}
gt=gn
goto dw
dz:gq=lZ
goto dA
dB:l3= *_i32(a,uint32(bC)+16)
if de&2!=0{goto dD
}
gr=l3
dE:l4=int32(*_u16(a,uint32(gp<<1+gr)))
gs=l4
goto dC
dD:gr=bC+6
goto dE
cO:df=a3
dF:l9= *_i32(a,uint32(b)+4)
gw=l9+(bD+df)
bE= *_i32(a,uint32(b))
ma= *_i32(a,uint32(bE)+8)
dg=int32(*_i16(a,uint32(bE)+4))
if dg<0{goto dG
}
gx=dg>>5
dH:if uint32(gw)<uint32(gx){goto dI
}
gz=65535
dJ:if gz!=48{goto f
}
dh=df+1
md= *_i32(a,uint32(b)+8)
me= *_i32(a,uint32(b)+4)
if bD+dh<md-me{df=dh
goto dF
}
di=dh
goto cP
dG:gx=ma
goto dH
dI:mb= *_i32(a,uint32(bE)+16)
if dg&2!=0{goto dK
}
gy=mb
dL:mc=int32(*_u16(a,uint32(gw<<1+gy)))
gz=mc
goto dJ
dK:gy=bE+6
goto dL
cQ:gA=T+12
*_i64(a,uint32(gA)+4)=65539
*_i32(a,uint32(gA))=0
goto cR
cS:uJ=int64(*_u16(a,uint32(gD)+4))
uK=int64(*_u32(a,uint32(gD)+8))
*_i64(a,uint32(bF)+4)=uJ|(base.I64_extend_i32_u(di<<16)|uK<<32)
*_i32(a,uint32(bF))=0
goto cT
cs: *_i32(a,uint32(d))=65811
g=0
goto b
cu:gH=ml
goto cv
cw:mm= *_i32(a,uint32(bG)+16)
if dj&2!=0{goto dM
}
gI=mm
dN:mn=int32(*_u16(a,uint32(gG<<1+gI)))
gJ=mn
goto cx
dM:gI=bG+6
goto dN
cy: *_i32(a,uint32(d))=65811
g=0
goto b
cz:ms=Fn32502(m,dk,a6,-1,0)
a=m.M
goto cA
bI:gL=1
mv= *_i32(a,uint32(c2)+12)
if 0<=mv{dl=gL
goto X
}
gM=int32(*_u16(a,uint32(gK)))
if uint32(gM)<64{dl=gL
goto X
}
dl=int32(uint32(gM)>>15)^3
X:gN=dl
goto bJ
bK: *_i32(a,uint32(d))=65811
g=0
goto b
bL:bI=dm&32767
if uint32(bI)<16384{v=bI
goto i
}
if bI==32767{mx=int32(*_u16(a,uint32(au)+4))
my=int32(*_u16(a,uint32(au)+2))
v=mx|my<<16
goto i
}
mw=int32(*_u16(a,uint32(au)+2))
v=mw|bI<<16-1073741824
goto i
bM:v=int32(uint32(dm)>>6)-1
goto i
bN:mz=int32(*_u16(a,uint32(au)+2))
v=mz|dm<<10&33488896-16842752
goto i
b7:nG=int32(*_u8(a,uint32(f)+13))
if nG==1{goto dO
}
nH=1
*_u8(a,uint32(f)+13)=uint8(nH)
g=12
goto b
b6:nE=int32(*_u8(a,uint32(f)+9))
if nE==1{goto dP
}
nF=1
*_u8(a,uint32(f)+9)=uint8(nF)
g=11
goto b
b5:nC=int32(*_u8(a,uint32(f)+8))
if nC==1{goto dQ
}
nD=1
*_u8(a,uint32(f)+8)=uint8(nD)
g=10
goto b
b4:nz=int32(*_u8(a,uint32(f)+1))
if nz==1{goto dR
}
g3=1
*_u8(a,uint32(f)+1)=uint8(g3)
nA=int32(*_u8(a,uint32(f)+2))
if nA==g3{goto dS
}
nB=1
*_u8(a,uint32(f)+2)=uint8(nB)
g=9
goto b
b3:nx=int32(*_u8(a,uint32(f)+3))
if nx==1{goto dT
}
ny=1
*_u8(a,uint32(f)+3)=uint8(ny)
g=8
goto b
b2:nu=int32(*_u8(a,uint32(f)+1))
if nu==1{goto dU
}
g2=1
*_u8(a,uint32(f)+1)=uint8(g2)
nv=int32(*_u8(a,uint32(f)+2))
if nv==g2{goto dV
}
nw=1
*_u8(a,uint32(f)+2)=uint8(nw)
g=7
goto b
b1:ns=int32(*_u8(a,uint32(f)+2))
if ns==1{goto dW
}
nt=1
*_u8(a,uint32(f)+2)=uint8(nt)
g=6
goto b
b0:nq=int32(*_u8(a,uint32(f)+1))
if nq==1{goto dX
}
nr=1
*_u8(a,uint32(f)+1)=uint8(nr)
g=5
goto b
bZ:no=int32(*_u8(a,uint32(f)+4))
if no==1{goto dY
}
np=1
*_u8(a,uint32(f)+4)=uint8(np)
g=4
goto b
bY:nn=int32(*_u8(a,uint32(f)+12))
if nn==1{goto dZ
}
gZ=1
*_u8(a,uint32(f)+12)=uint8(gZ)
if v==48{goto d0
}
g0=2
d1:if v!=47{goto d2
}
g1=0
d3: *_i32(a,uint32(c)+132)=g1
g=0
goto b
bX:nl=int32(*_u8(a,uint32(f)+11))
if nl==1{goto d4
}
nm=1
*_u8(a,uint32(f)+11)=uint8(nm)
*_i32(a,uint32(c)+124)=v-38
g=0
goto b
bW:nj=int32(*_u8(a,uint32(f)+10))
if nj==1{goto d5
}
nk=1
*_u8(a,uint32(f)+10)=uint8(nk)
*_i32(a,uint32(c)+120)=v-31
g=0
goto b
bV:ne=int32(*_u8(a,uint32(f)+9))
if ne==1{goto d6
}
nf=1
*_u8(a,uint32(f)+9)=uint8(nf)
ng=Fn32907(m,8708750,d)
a=m.M
nh=m.ExcPending
if nh!=0{goto a
}
Fn32718(m,c+112,ng)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
g=0
goto b
bU:na=int32(*_u8(a,uint32(f)+6))
if na==1{goto d7
}
nb=1
*_u8(a,uint32(f)+6)=uint8(nb)
bK=l+16
dn=v-25
if 5<=uint32(dn){goto d8
}
*_i32(a,uint32(bK)+8)=dn
gX=dn<<1
nc=int32(*_u16(a,uint32(gX)+uint32(_consts[42])))
*_u16(a,uint32(bK)+4)=uint16(nc)
gY=int32(*_u16(a,uint32(gX)+uint32(_consts[43])))
*_u16(a,uint32(bK)+2)=uint16(gY)
*_u16(a,uint32(bK))=uint16(gY)
nd= *_i32(a,uint32(l)+24)
*_i32(a,uint32(c)+84)=nd
uT= *_i64(a,uint32(l)+16)
*_i64(a,uint32(c)+76)=uT
g=0
goto b
bT:m2=int32(*_u8(a,uint32(f)+8))
if m2==1{goto d9
}
m3=1
*_u8(a,uint32(f)+8)=uint8(m3)
gU=0
m4=Fn32502(m,l+4,gU,-1,0)
a=m.M
a7=l+16
bJ=l+4
gV=0
m5=int32(*_u8(a,uint32(bJ)+8))
if m5==1{goto ea
}
gW=int32(*_i16(a,uint32(bJ)))
if gV<gW{goto eb
}
m7=Fn32502(m,a7,gW,gV,0)
a=m.M
Y:m9=int32(*_u8(a,uint32(l)+24))
*_u8(a,uint32(c)+108)=uint8(m9)
uS= *_i64(a,uint32(l)+16)
*_i64(a,uint32(c)+100)=uS
g=gU
goto b
bS:mZ=int32(*_u8(a,uint32(f)+5))
if mZ==1{goto ec
}
m0=1
*_u8(a,uint32(f)+5)=uint8(m0)
gT=v-13
if 11<=uint32(gT){goto ed
}
m1=int32(*_u8(a,uint32(gT)+uint32(_consts[44])))
*_i32(a,uint32(c)+72)=m1
g=0
goto b
bR:mW=int32(*_u8(a,uint32(f)+4))
if mW==1{goto ee
}
mX=1
*_u8(a,uint32(f)+4)=uint8(mX)
w=l+16
switch v-9{case 0:goto ef
case 1:goto eg
case 2:goto eh
case 3:goto ei
default:}
base.Wasm_trap_unreachable()
for{}
bQ:mN=int32(*_u8(a,uint32(f)+13))
if mN==1{goto ej
}
gQ=1
*_u8(a,uint32(f)+13)=uint8(gQ)
mO=int32(*_u8(a,uint32(f)+1))
if mO==gQ{goto ek
}
mP=1
*_u8(a,uint32(f)+1)=uint8(mP)
Fn32609(m,l+16,2)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
Fn32606(m,c+136,l+16)
a=m.M
mR=m.ExcPending
if mR!=0{goto a
}
Fn32607(m,l+16)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
Fn32288(m,l+16,3,10)
a=m.M
gR=16
Fn32292(m,c+gR,l+gR)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
mU=Fn32298(m,l+16)
a=m.M
mV=m.ExcPending
if mV!=0{goto a
}
g=0
goto b
bP:mF=int32(*_u8(a,uint32(f)+1))
if mF==1{goto el
}
mG=1
*_u8(a,uint32(f)+1)=uint8(mG)
Z=l+16
switch v-5{case 0:goto em
case 1:goto en
case 2:goto eo
default:}
base.Wasm_trap_unreachable()
for{}
bO:mC=int32(*_u8(a,uint32(f)))
if mC==1{goto ep
}
mD=1
*_u8(a,uint32(f))=uint8(mD)
U=l+16
switch v{case 0:goto eq
case 1:goto er
case 2:goto es
case 3:goto et
case 4:goto eu
default:}
base.Wasm_trap_unreachable()
for{}
ep: *_i32(a,uint32(d))=65811
g=0
goto b
j:mE= *_i32(a,uint32(l)+24)
*_i32(a,uint32(c)+12)=mE
uN= *_i64(a,uint32(l)+16)
*_i64(a,uint32(c)+4)=uN
g=base.B2i32(v&-2==2)
goto b
eq: *_i64(a,uint32(U)+4)=0
*_i32(a,uint32(U))=1
goto j
eu: *_i64(a,uint32(U)+4)=0
*_i32(a,uint32(U))=2
goto j
et: *_i64(a,uint32(U)+4)=65539
*_i32(a,uint32(U))=0
goto j
es: *_i64(a,uint32(U)+4)=65537
*_i32(a,uint32(U))=0
goto j
er: *_i64(a,uint32(U)+4)=1
*_i32(a,uint32(U))=1
goto j
el: *_i32(a,uint32(d))=65811
g=0
goto b
y:gP=16
Fn32292(m,c+gP,l+gP)
a=m.M
mK=m.ExcPending
if mK!=0{goto a
}
mL=Fn32298(m,l+16)
a=m.M
mM=m.ExcPending
if mM!=0{goto a
}
g=0
goto b
em:mJ=17
*_u8(a,uint32(Z)+10)=uint8(mJ)
gO=0
*_u16(a,uint32(Z)+8)=uint16(gO)
*_i32(a,uint32(Z)+4)=gO
*_i32(a,uint32(Z))=25849780
goto y
eo:mH=3
mI=11
*_u8(a,uint32(Z)+10)=uint8(mH)
*_u16(a,uint32(Z)+8)=uint16(mI)
*_i32(a,uint32(Z)+4)=0
*_i32(a,uint32(Z))=25849780
goto y
en:Fn32288(m,Z,3,10)
a=m.M
goto y
ej: *_i32(a,uint32(d))=65811
g=0
goto b
ek: *_i32(a,uint32(d))=65811
g=0
goto b
ee: *_i32(a,uint32(d))=65811
g=0
goto b
n:mY= *_i32(a,uint32(l)+40)
*_i32(a,uint32(c)+64)=mY
uO= *_i64(a,uint32(l)+32)
*_i64(a,uint32(c)+56)=uO
uP= *_i64(a,uint32(l)+24)
*_i64(a,uint32(c)+48)=uP
uQ= *_i64(a,uint32(l)+16)
*_i64(a,uint32(c)+40)=uQ
if v==9{goto ev
}
gS=3
ew:g=gS
goto b
ef: *_i32(a,uint32(w)+24)=0
*_i64(a,uint32(w)+16)=0
*_i64(a,uint32(w)+8)= -4294967296
*_i32(a,uint32(w))=2
goto n
ei:kA=0
*_i64(a,uint32(w)+12)=kA
*_i64(a,uint32(w)+20)=kA
*_i32(a,uint32(w)+8)=1
*_i32(a,uint32(w))=8
goto n
eh:kz=0
*_i64(a,uint32(w)+12)=kz
*_i64(a,uint32(w)+20)=kz
*_i32(a,uint32(w)+8)=0
*_i32(a,uint32(w))=8
goto n
eg: *_i32(a,uint32(w)+24)=0
*_i32(a,uint32(w))=1
ky=0
*_i64(a,uint32(w)+8)=ky
*_i64(a,uint32(w)+13)=ky
goto n
ev:gS=2
goto ew
ec: *_i32(a,uint32(d))=65811
g=0
goto b
ed:base.Wasm_trap_unreachable()
for{}
d9: *_i32(a,uint32(d))=65811
g=0
goto b
ea:m6= *_i32(a,uint32(bJ)+8)
*_i32(a,uint32(a7)+8)=m6
uR= *_i64(a,uint32(bJ))
*_i64(a,uint32(a7))=uR
goto Y
eb:m8=1
*_u8(a,uint32(a7)+8)=uint8(m8)
*_i32(a,uint32(a7))=65810
goto Y
d7: *_i32(a,uint32(d))=65811
g=0
goto b
d8:base.Wasm_trap_unreachable()
for{}
d6: *_i32(a,uint32(d))=65811
g=0
goto b
d5: *_i32(a,uint32(d))=65811
g=0
goto b
d4: *_i32(a,uint32(d))=65811
g=0
goto b
dZ: *_i32(a,uint32(d))=65811
g=0
goto b
d0:g0=gZ
goto d1
d2:g1=g0
goto d3
dY: *_i32(a,uint32(d))=65811
g=0
goto b
dX: *_i32(a,uint32(d))=65811
g=0
goto b
dW: *_i32(a,uint32(d))=65811
g=0
goto b
dU: *_i32(a,uint32(d))=65811
g=0
goto b
dV: *_i32(a,uint32(d))=65811
g=0
goto b
dT: *_i32(a,uint32(d))=65811
g=0
goto b
dR: *_i32(a,uint32(d))=65811
g=0
goto b
dS: *_i32(a,uint32(d))=65811
g=0
goto b
dQ: *_i32(a,uint32(d))=65811
g=0
goto b
dP: *_i32(a,uint32(d))=65811
g=0
goto b
dO: *_i32(a,uint32(d))=65811
g=0
goto b
ce:Q=aG
aa=aG+1
goto R
ca:g7=nM
goto cb
cc:nN= *_i32(a,uint32(bL)+16)
if dp&2!=0{goto ex
}
g8=nN
ey:nO=int32(*_u16(a,uint32(g6<<1+g8)))
g9=nO
goto cd
ex:g8=bL+6
goto ey
ez:ah=c+40
if Q==0{goto eA
}
if uint32(Q)<=999{goto eB
}
*_i32(a,uint32(n)+8)=65810
hm=9
eC:hn=0
*_i32(a,uint32(n)+24)=hn
*_i32(a,uint32(n))=hm
*_i32(a,uint32(ah)+24)=hn
u0= *_i64(a,uint32(n)+16)
*_i64(a,uint32(ah)+16)=u0
u1= *_i64(a,uint32(n)+8)
*_i64(a,uint32(ah)+8)=u1
u2= *_i64(a,uint32(n))
*_i64(a,uint32(ah))=u2
goto v
S: *_i32(a,uint32(d))=65811
goto v
ck:n7= *_i32(a,uint32(b)+8)
n8= *_i32(a,uint32(b)+4)
if n7-n8<=aa+1{goto ez
}
goto S
cf:aH=Q
bP=aa
goto t
cg:hb=nU
goto ch
ci:nV= *_i32(a,uint32(bM)+16)
if dq&2!=0{goto eD
}
hc=nV
eE:nW=int32(*_u16(a,uint32(ha<<1+hc)))
hd=nW
goto cj
eD:hc=bM+6
goto eE
cl:aH=Q
bP=aa
goto t
cn:hf=n0
goto co
cp:n1= *_i32(a,uint32(bO)+16)
if ds&2!=0{goto eF
}
hg=n1
eG:n2=int32(*_u16(a,uint32(he<<1+hg)))
hh=n2
goto cq
eF:hg=bO+6
goto eG
u: *_i32(a,uint32(n)+8)=65810
hk=9
goto cr
eA: *_i32(a,uint32(n)+24)=0
*_i32(a,uint32(n))=1
kB=0
*_i64(a,uint32(n)+8)=kB
*_i64(a,uint32(n)+13)=kB
n9= *_i32(a,uint32(n)+24)
*_i32(a,uint32(ah)+24)=n9
uX= *_i64(a,uint32(n)+16)
*_i64(a,uint32(ah)+16)=uX
uY= *_i64(a,uint32(n)+8)
*_i64(a,uint32(ah)+8)=uY
uZ= *_i64(a,uint32(n))
*_i64(a,uint32(ah))=uZ
goto v
eB: *_i64(a,uint32(n)+16)=0
oa=65535
*_u16(a,uint32(n)+14)=uint16(oa)
*_i32(a,uint32(n)+10)= -1
*_u16(a,uint32(n)+8)=uint16(Q)
hm=2
goto eC
P: *_i32(a,uint32(u)+76)=1
*_i32(a,uint32(u)+72)=25860684
th=2
*_u16(a,uint32(u)+12)=uint16(th)
*_i32(a,uint32(u)+8)=26254004
vz= *_i64(a,uint32(u)+72)
*_i64(a,uint32(u))=vz
Fn35561(m,u+8,u)
a=m.M
ti=m.ExcPending
if ti!=0{goto a
}
cB=u+8
tj=m.G0
an=tj-80
m.G0=an
fd= *_i32(a,uint32(b))
jZ=int32(*_u16(a,uint32(fd)+4))
if jZ&17!=0{fe=0
goto Z
}
if jZ&2!=0{fe=fd+6
goto Z
}
tk= *_i32(a,uint32(fd)+16)
fe=tk
Z:j0= *_i32(a,uint32(b)+4)
*_i32(a,uint32(an)+76)=fe+j0<<1
A=an+12
tl= *_i32(a,uint32(b)+8)
cC=tl-j0
tm=8
*_u16(a,uint32(A)+4)=uint16(tm)
*_i32(a,uint32(A))=26254004
ff= *_i32(a,uint32(an+76))
if ff==0{goto eH
}
if cC< -1{goto aa
}
if 1&base.B2i32(cC== -1)!=0{goto aa
}
if cC!= -1{bl=cC
fg=8
goto eI
}
tp=Fn35766(m,ff)
a=m.M
tq=int32(*_u16(a,uint32(A)+4))
bl=tp
fg=tq
eI:if bl<=1023{goto eJ
}
*_i32(a,uint32(A)+8)=bl
j1=fg| -32
eK: *_i32(a,uint32(A)+16)=ff
*_u16(a,uint32(A)+4)=uint16(j1)
*_i32(a,uint32(A)+12)=bl+0
ab:tr= *_i32(a,uint32(an)+76)
*_i32(a,uint32(an)+8)=tr
j2=int32(*_u16(a,uint32(A)+4))
if j2&1!=0{goto eL
}
j3=0
j4=int32(*_u16(a,uint32(cB)+4))
if j4&1!=0{cD=j3
goto z
}
tt= *_i32(a,uint32(A)+8)
j5=base.I32_extend16_s(j2)
if j5<0{goto eM
}
fh=j5>>5
eN:tu= *_i32(a,uint32(cB)+8)
fi=base.I32_extend16_s(j4)
if fi<0{goto eO
}
j6=fi>>5
eP:if fh!=j6{cD=j3
goto z
}
tv= *_i32(a,uint32(cB)+16)
if fi&2!=0{goto eQ
}
j7=tv
eR:tw= *_i32(a,uint32(A)+16)
tx=int32(*_u16(a,uint32(A)+4))
if tx&2!=0{goto eS
}
j8=tw
eT:ty=Fn37983(m,j8,j7,fh<<1)
a=m.M
cD=base.B2i32(base.B2i32(ty==0)!=0)
z:tz=Fn35521(m,A)
a=m.M
tA=m.ExcPending
if tA!=0{goto a
}
m.G0=an+80
tB=Fn35521(m,u+8)
a=m.M
tC=m.ExcPending
if tC!=0{goto a
}
if cD&1!=0{goto eU
}
j9=0
tE= *_i32(a,uint32(d))
if j9<tE{ag=j9
goto e
}
goto Q
bn:so=m.G0
e=so-32
m.G0=e
jC=0
sp= *_i32(a,uint32(b)+4)
jD=sp+jC
cv= *_i32(a,uint32(b))
sq= *_i32(a,uint32(cv)+8)
e6=int32(*_i16(a,uint32(cv)+4))
if e6<jC{goto eV
}
jE=e6>>5
eW:if uint32(jD)<uint32(jE){goto eX
}
jG=65535
eY:if jG!=64{bk=V
goto o
}
st= *_i32(a,uint32(b)+8)
su= *_i32(a,uint32(b)+4)
if st-su<=0{z=V
goto ac
}
cw=V
eZ:sv= *_i32(a,uint32(b)+4)
jH=sv+cw
cx= *_i32(a,uint32(b))
sw= *_i32(a,uint32(cx)+8)
e7=int32(*_i16(a,uint32(cx)+4))
if e7<0{goto e0
}
jI=e7>>5
e1:if uint32(jH)<uint32(jI){goto e2
}
jK=65535
e3:if jK!=64{z=cw
goto ac
}
e8=cw+1
sz= *_i32(a,uint32(b)+8)
sA= *_i32(a,uint32(b)+4)
if e8<sz-sA{cw=e8
goto eZ
}
z=e8
ac:sB= *_i32(a,uint32(b)+8)
sC= *_i32(a,uint32(b)+4)
if sB-sC<=z{P=z
goto A
}
sD= *_i32(a,uint32(b)+4)
jL=sD+z
cy= *_i32(a,uint32(b))
sE= *_i32(a,uint32(cy)+8)
e9=int32(*_i16(a,uint32(cy)+4))
if e9<0{goto e4
}
jM=e9>>5
e5:if uint32(jL)<uint32(jM){goto e6
}
jO=65535
e7:if jO&65534==42{goto e8
}
sH= *_i32(a,uint32(b)+8)
sI= *_i32(a,uint32(b)+4)
if sH-sI<=z{P=z
goto A
}
cz=z
e9:sJ= *_i32(a,uint32(b)+4)
jP=sJ+cz
cA= *_i32(a,uint32(b))
sK= *_i32(a,uint32(cA)+8)
fa=int32(*_i16(a,uint32(cA)+4))
if fa<0{goto fa
}
jQ=fa>>5
fb:if uint32(jP)<uint32(jQ){goto fc
}
jS=65535
fd:if jS!=35{P=cz
goto A
}
fb=cz+1
sN= *_i32(a,uint32(b)+8)
sO= *_i32(a,uint32(b)+4)
if fb<sN-sO{cz=fb
goto e9
}
P=fb
A:q=c+40
sP= *_i32(a,uint32(b)+8)
sQ= *_i32(a,uint32(b)+4)
if sP-sQ<=P{goto fe
}
sR= *_i32(a,uint32(b))
sS= *_i32(a,uint32(b)+4)
sT=Fn35538(m,sR,sS+P)
a=m.M
if sT!=114{goto ff
}
jT=0
fg:sZ= *_i32(a,uint32(b)+8)
s0= *_i32(a,uint32(b)+4)
if P+1<sZ-s0{goto fh
}
s1= *_i32(a,uint32(q))
if s1==9{goto fi
}
if z<=0{goto B
}
if P<z{goto B
}
if 999<P{goto B
}
jU=0
*_i32(a,uint32(e)+24)=jU
*_u8(a,uint32(e)+20)=uint8(jU)
*_i32(a,uint32(e)+16)=jT
*_u16(a,uint32(e)+14)=uint16(P)
*_u16(a,uint32(e)+12)=uint16(z)
*_i32(a,uint32(e))=4
s2=int32(*_u16(a,uint32(q)+21))
*_u16(a,uint32(e)+21)=uint16(s2)
s3=int32(*_u8(a,uint32(q)+23))
*_u8(a,uint32(e)+23)=uint8(s3)
s4= *_i32(a,uint32(q)+8)
*_i32(a,uint32(e)+8)=s4
ad:s5= *_i32(a,uint32(e)+24)
*_i32(a,uint32(q)+24)=s5
vi= *_i64(a,uint32(e)+16)
*_i64(a,uint32(q)+16)=vi
vj= *_i64(a,uint32(e)+8)
*_i64(a,uint32(q)+8)=vj
vk= *_i64(a,uint32(e))
*_i64(a,uint32(q))=vk
bk=1
o:m.G0=e+32
if bk!=0{ag=3
goto e
}
jY=0
tg= *_i32(a,uint32(d))
if jY<tg{ag=jY
goto e
}
goto P
bm:iA=1
rs=m.G0
bg=rs-16
m.G0=bg
iB=0
rt= *_i32(a,uint32(b)+4)
iC=rt+iB
ci= *_i32(a,uint32(b))
ru= *_i32(a,uint32(ci)+8)
et=int32(*_i16(a,uint32(ci)+4))
if et<iB{goto fj
}
iD=et>>5
fk:if uint32(iC)<uint32(iD){goto fl
}
iF=65535
fm:if iF&65534!=42{ex=V
goto ae
}
rx= *_i32(a,uint32(b)+8)
ry= *_i32(a,uint32(b)+4)
if rx-ry<2{ck=V
ew=1
goto af
}
aQ=V
fn:eu=aQ+1
rz= *_i32(a,uint32(b)+4)
iG=rz+eu
cj= *_i32(a,uint32(b))
rA= *_i32(a,uint32(cj)+8)
ev=int32(*_i16(a,uint32(cj)+4))
if ev<0{goto fo
}
iH=ev>>5
fp:if uint32(iG)<uint32(iH){goto fq
}
iJ=65535
fr:if iJ!=101{goto fs
}
rD= *_i32(a,uint32(b)+8)
rE= *_i32(a,uint32(b)+4)
if aQ+2<rD-rE{aQ=eu
goto fn
}
ck=eu
ew=aQ+2
af:rF= *_i32(a,uint32(b)+8)
rG= *_i32(a,uint32(b)+4)
if ew<rF-rG{ex=V
goto ae
}
iK=4
cl=bg+iK
iL=c+iK
if uint32(ck-1)<=998{goto ft
}
*_i32(a,uint32(cl)+4)=65810
*_i32(a,uint32(cl))=3
fu:rH= *_i32(a,uint32(bg)+12)
*_i32(a,uint32(c)+12)=rH
vb= *_i64(a,uint32(bg)+4)
*_i64(a,uint32(c)+4)=vb
ex=1
ae:m.G0=bg+16
if ex!=0{ag=iA
goto e
}
rI= *_i32(a,uint32(d))
if 0<rI{goto c
}
cm=0
rJ=m.G0
s=rJ-96
m.G0=s
*_i32(a,uint32(s)+92)= -1
*_i32(a,uint32(s)+80)=cm
ey= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(s)+88)=ey
*_i32(a,uint32(s)+84)=ey
*_i32(a,uint32(s)+8)=ey
rK=m.G0
aR=rK-16
m.G0=aR
ez= *_i32(a,uint32(b))
iM=int32(*_u16(a,uint32(ez)+4))
if iM&17!=0{eA=cm
goto ag
}
if iM&2!=0{eA=ez+6
goto ag
}
rL= *_i32(a,uint32(ez)+16)
eA=rL
ag:iN= *_i32(a,uint32(b)+4)
*_i32(a,uint32(aR)+12)=eA+iN<<1
rM= *_i32(a,uint32(b)+8)
rN=Fn35510(m,s+12,0,aR+12,rM-iN)
a=m.M
rO= *_i32(a,uint32(aR)+12)
*_i32(a,uint32(aR)+8)=rO
m.G0=aR+16
iO=int32(*_u16(a,uint32(s)+16))
if iO&17!=0{eB=0
goto ah
}
if iO&2!=0{eB=s+18
goto ah
}
rP= *_i32(a,uint32(s)+28)
eB=rP
ah: *_i32(a,uint32(s)+76)=eB
y=s+80
rQ= *_i32(a,uint32(b)+8)
rR= *_i32(a,uint32(b)+4)
eC=rQ-rR
iP= *_i32(a,uint32(s+76))
if eC<0{goto fv
}
if eC!=0{goto ai
}
fw:iQ=0
iR= *_i32(a,uint32(y)+8)
if iR==iQ{az=iQ
goto g
}
iS=1
rT= *_i32(a,uint32(y)+12)
if 0<=rT{af=iS
goto d
}
iT=int32(*_u16(a,uint32(iR)))
if uint32(iT)<64{af=iS
goto d
}
az=int32(uint32(iT)>>15)^3
g:sb= *_i32(a,uint32(s)+76)
*_i32(a,uint32(s)+4)=sb
sc=Fn35521(m,s+12)
a=m.M
sd=m.ExcPending
if sd!=0{goto a
}
if uint32(az-4)<4294967294{e5=cm
goto aj
}
aA= *_i32(a,uint32(s)+88)
ct=int32(*_i16(a,uint32(aA)))
e4=ct&65535
if ct<0{goto fx
}
if uint32(ct)<=16447{goto fy
}
if uint32(ct)<=32703{goto fz
}
si=int32(*_u16(a,uint32(aA)+4))
sj=int32(*_u16(a,uint32(aA)+2))
aV=si|sj<<16
k:jz=aV-38
if 8<uint32(jz){e5=cm
goto aj
}
jA=s+12
*_i32(a,uint32(jA))=0
vc=int64(*_u32(a,uint32(c+4)+4))
*_i64(a,uint32(jA)+4)=vc|base.I64_extend_i32_u(jz)<<32
sk= *_i32(a,uint32(s)+20)
*_i32(a,uint32(c)+12)=sk
vd= *_i64(a,uint32(s)+12)
*_i64(a,uint32(c)+4)=vd
e5=1
aj:sl=Fn32234(m,s+80)
a=m.M
sm=m.ExcPending
if sm!=0{goto a
}
m.G0=s+96
if e5!=0{ag=iA
goto e
}
jB=0
sn= *_i32(a,uint32(d))
if sn<=jB{goto Q
}
ag=jB
goto e
bw:qO=m.G0
k=qO-224
m.G0=k
cg=0
*_i32(a,uint32(k)+220)=cg
*_i32(a,uint32(k)+172)=40
*_u16(a,uint32(k)+176)=uint16(cg)
*_i32(a,uint32(k)+168)=k+177
*_i32(a,uint32(k)+164)=cg
qP=m.G0
aP=qP-16
m.G0=aP
em= *_i32(a,uint32(b))
iu=int32(*_u16(a,uint32(em)+4))
if iu&17!=0{en=cg
goto ak
}
if iu&2!=0{en=em+6
goto ak
}
qQ= *_i32(a,uint32(em)+16)
en=qQ
ak:iv= *_i32(a,uint32(b)+4)
*_i32(a,uint32(aP)+12)=en+iv<<1
qR= *_i32(a,uint32(b)+8)
qS=Fn35510(m,k+32,0,aP+12,qR-iv)
a=m.M
qT= *_i32(a,uint32(aP)+12)
*_i32(a,uint32(aP)+8)=qT
m.G0=aP+16
iw=int32(*_u16(a,uint32(k)+36))
if iw&17!=0{eo=0
goto al
}
if iw&2!=0{eo=k+38
goto al
}
qU= *_i32(a,uint32(k)+48)
eo=qU
al: *_i32(a,uint32(k)+96)=eo
O=k+100
qV= *_i32(a,uint32(b)+8)
qW= *_i32(a,uint32(b)+4)
ch=qV-qW
qX=8
*_u16(a,uint32(O)+4)=uint16(qX)
*_i32(a,uint32(O))=26254004
ep= *_i32(a,uint32(k+96))
if ep==0{goto fA
}
if ch< -1{goto am
}
if 1&base.B2i32(ch== -1)!=0{goto am
}
if ch!= -1{be=ch
eq=8
goto fB
}
q0=Fn35766(m,ep)
a=m.M
q1=int32(*_u16(a,uint32(O)+4))
be=q0
eq=q1
fB:if be<=1023{goto fC
}
*_i32(a,uint32(O)+8)=be
ix=eq| -32
fD: *_i32(a,uint32(O)+16)=ep
*_u16(a,uint32(O)+4)=uint16(ix)
*_i32(a,uint32(O)+12)=be+0
an:q2=Fn34276(m,k+168,O,k+164)
a=m.M
q3=m.ExcPending
if q3!=0{goto a
}
q4=Fn35521(m,O)
a=m.M
q5=m.ExcPending
if q5!=0{goto a
}
q6= *_i32(a,uint32(k)+96)
*_i32(a,uint32(k)+20)=q6
q7=Fn35521(m,k+32)
a=m.M
q8=m.ExcPending
if q8!=0{goto a
}
er= *_i32(a,uint32(k)+164)
if er==26{iy=65811
goto ao
}
if 0<er{iy=er
goto ao
}
G=Fn34278(m,88)
a=m.M
q9=m.ExcPending
if q9!=0{goto a
}
if G==0{goto fE
}
es=0
*_u8(a,uint32(G)+8)=uint8(es)
*_i32(a,uint32(G)+4)=34
*_i32(a,uint32(G))=G+12
bf=G+60
*_u8(a,uint32(bf)+24)=uint8(es)
*_i64(a,uint32(bf)+16)=8927
*_i64(a,uint32(bf)+8)=11884901889
*_i64(a,uint32(bf))=4294967291705032713
*_i32(a,uint32(bf)+12)=3
*_i32(a,uint32(G)+76)=es
rb= *_i32(a,uint32(d))
if rb<=0{goto fF
}
fG:ri=int32(*_u8(a,uint32(G)+8))
if ri!=0{goto fH
}
fI:Fn33742(m,G)
a=m.M
rl=m.ExcPending
if rl!=0{goto a
}
p:rp=int32(*_u8(a,uint32(k)+176))
if rp!=0{goto fJ
}
fK:m.G0=k+224
goto c
bv:qm=m.G0
p=qm-208
m.G0=p
ce=0
*_i32(a,uint32(p)+204)=ce
*_i32(a,uint32(p)+156)=40
*_u16(a,uint32(p)+160)=uint16(ce)
*_i32(a,uint32(p)+152)=p+161
*_i32(a,uint32(p)+148)=ce
in=16
qn=m.G0
aO=qn-in
m.G0=aO
eg= *_i32(a,uint32(b))
io=int32(*_u16(a,uint32(eg)+4))
if io&17!=0{eh=ce
goto ap
}
if io&2!=0{eh=eg+6
goto ap
}
qo= *_i32(a,uint32(eg)+16)
eh=qo
ap:ip= *_i32(a,uint32(b)+4)
*_i32(a,uint32(aO)+12)=eh+ip<<1
qp= *_i32(a,uint32(b)+8)
qq=Fn35510(m,p+in,0,aO+12,qp-ip)
a=m.M
qr= *_i32(a,uint32(aO)+12)
*_i32(a,uint32(aO)+8)=qr
m.G0=aO+16
iq=int32(*_u16(a,uint32(p)+20))
if iq&17!=0{ei=0
goto aq
}
if iq&2!=0{ei=p+22
goto aq
}
qs= *_i32(a,uint32(p)+32)
ei=qs
aq: *_i32(a,uint32(p)+80)=ei
N=p+84
qt= *_i32(a,uint32(b)+8)
qu= *_i32(a,uint32(b)+4)
cf=qt-qu
qv=8
*_u16(a,uint32(N)+4)=uint16(qv)
*_i32(a,uint32(N))=26254004
ej= *_i32(a,uint32(p+80))
if ej==0{goto fL
}
if cf< -1{goto ar
}
if 1&base.B2i32(cf== -1)!=0{goto ar
}
if cf!= -1{bd=cf
ek=8
goto fM
}
qy=Fn35766(m,ej)
a=m.M
qz=int32(*_u16(a,uint32(N)+4))
bd=qy
ek=qz
fM:if bd<=1023{goto fN
}
*_i32(a,uint32(N)+8)=bd
ir=ek| -32
fO: *_i32(a,uint32(N)+16)=ej
*_u16(a,uint32(N)+4)=uint16(ir)
*_i32(a,uint32(N)+12)=bd+0
as:qA=Fn34276(m,p+152,N,p+148)
a=m.M
qB=m.ExcPending
if qB!=0{goto a
}
qC=Fn35521(m,N)
a=m.M
qD=m.ExcPending
if qD!=0{goto a
}
qE= *_i32(a,uint32(p)+80)
*_i32(a,uint32(p)+12)=qE
qF=Fn35521(m,p+16)
a=m.M
qG=m.ExcPending
if qG!=0{goto a
}
el= *_i32(a,uint32(p)+148)
if el==26{it=65811
goto at
}
if 0<el{it=el
goto at
}
qH= *_i32(a,uint32(p)+152)
is=Fn32907(m,qH,d)
a=m.M
qI=m.ExcPending
if qI!=0{goto a
}
if is!=0{goto fP
}
fQ: *_i32(a,uint32(d))=65811
au:qL=int32(*_u8(a,uint32(p)+160))
if qL!=0{goto fR
}
fS:m.G0=p+208
goto c
bu:pG=m.G0
X=pG-32
m.G0=X
d2=0
pH= *_i32(a,uint32(b)+4)
h1=pH+d2
b3= *_i32(a,uint32(b))
pI= *_i32(a,uint32(b3)+8)
d3=int32(*_i16(a,uint32(b3)+4))
if d3<d2{goto fT
}
h2=d3>>5
fU:if uint32(h1)<uint32(h2){goto fV
}
h4=65535
fW:ba=h4&65534
bb=base.B2i32(ba==42)
if ba==42{goto fX
}
b4=d2
fY:d4=base.B2i32(ba!=42)
pL= *_i32(a,uint32(b)+8)
pM= *_i32(a,uint32(b)+4)
if pL-pM<=bb{ad=bb
b8=b4
b9=d4
goto C
}
if ba==42{ad=bb
b8=b4
b9=d4
goto C
}
pN= *_i32(a,uint32(b)+4)
h5=pN+bb
b5= *_i32(a,uint32(b))
pO= *_i32(a,uint32(b5)+8)
d5=int32(*_i16(a,uint32(b5)+4))
if d5<0{goto fZ
}
h6=d5>>5
f0:if uint32(h5)<uint32(h6){goto f1
}
h8=65535
f2:if h8!=35{ad=bb
b8=b4
b9=d4
goto C
}
d6=1
if ba==42{goto f3
}
bc=d6
f4:pR= *_i32(a,uint32(b)+8)
pS= *_i32(a,uint32(b)+4)
if pR-pS<=bc{d9=bc
ea=d6
goto av
}
b6=d6
f5:h9=bc+b6
pT= *_i32(a,uint32(b)+4)
ia=pT+(h9-1)
b7= *_i32(a,uint32(b))
pU= *_i32(a,uint32(b7)+8)
d7=int32(*_i16(a,uint32(b7)+4))
if d7<0{goto f6
}
ib=d7>>5
f7:if uint32(ia)<uint32(ib){goto f8
}
id=65535
f9:if id!=35{goto ga
}
ie=1
d8=b6+ie
ig=bc+d8
pX= *_i32(a,uint32(b)+8)
pY= *_i32(a,uint32(b)+4)
if ig-ie<pX-pY{b6=d8
goto f5
}
d9=ig-1
ea=d8
av:ad=d9
b8=ea
b9=1
C:pZ= *_i32(a,uint32(b)+8)
p0= *_i32(a,uint32(b)+4)
if pZ-p0<=ad{goto gb
}
p1= *_i32(a,uint32(b)+8)
p2= *_i32(a,uint32(b)+4)
if p1-p2<=ad{goto gc
}
ca=V
gd:ih=ad+ca
p3= *_i32(a,uint32(b)+4)
ii=p3+ih
cb= *_i32(a,uint32(b))
p4= *_i32(a,uint32(cb)+8)
eb=int32(*_i16(a,uint32(cb)+4))
if eb<0{goto ge
}
ij=eb>>5
gf:if uint32(ii)<uint32(ij){goto gg
}
il=65535
gh:if il!=48{cc=ih
ak=ca
goto D
}
ec=ca+1
im=ad+ec
p7= *_i32(a,uint32(b)+8)
p8= *_i32(a,uint32(b)+4)
if im<p7-p8{ca=ec
goto gd
}
cc=im
ak=ec
D:p9= *_i32(a,uint32(b)+8)
qa= *_i32(a,uint32(b)+4)
if cc<p9-qa{goto gi
}
if b9!=0{goto gj
}
aM= -1
gk:if aM== -1{goto gl
}
ee=X+8
if uint32(ak)<=999{goto gm
}
qf=1
*_u8(a,uint32(ee)+8)=uint8(qf)
*_i32(a,uint32(ee))=65810
gn:aN=X+20
cd=X+8
qg=int32(*_u8(a,uint32(cd)+8))
if qg==1{goto gp
}
ef=int32(*_i16(a,uint32(cd)))
if 999<uint32(aM){goto aw
}
if aM<ef{goto aw
}
qi=Fn32502(m,aN,ef,aM,0)
a=m.M
E:ql=int32(*_u8(a,uint32(X)+28))
*_u8(a,uint32(c)+108)=uint8(ql)
u7= *_i64(a,uint32(X)+20)
*_i64(a,uint32(c)+100)=u7
ax:m.G0=X+32
goto c
bo:Fn32686(m,b,c+40,d)
a=m.M
pF=m.ExcPending
if pF!=0{goto a
}
ag=3
goto e
bs:pa=m.G0
o=pa-224
m.G0=o
bS=0
*_i32(a,uint32(o)+220)=bS
*_i32(a,uint32(o)+172)=40
*_u16(a,uint32(o)+176)=uint16(bS)
*_i32(a,uint32(o)+168)=o+177
*_i32(a,uint32(o)+164)=bS
pb=m.G0
aK=pb-16
m.G0=aK
dE= *_i32(a,uint32(b))
hA=int32(*_u16(a,uint32(dE)+4))
if hA&17!=0{dF=bS
goto ay
}
if hA&2!=0{dF=dE+6
goto ay
}
pc= *_i32(a,uint32(dE)+16)
dF=pc
ay:hB= *_i32(a,uint32(b)+4)
*_i32(a,uint32(aK)+12)=dF+hB<<1
pd= *_i32(a,uint32(b)+8)
pe=Fn35510(m,o+32,0,aK+12,pd-hB)
a=m.M
pf= *_i32(a,uint32(aK)+12)
*_i32(a,uint32(aK)+8)=pf
m.G0=aK+16
hC=int32(*_u16(a,uint32(o)+36))
if hC&17!=0{dG=0
goto az
}
if hC&2!=0{dG=o+38
goto az
}
pg= *_i32(a,uint32(o)+48)
dG=pg
az: *_i32(a,uint32(o)+96)=dG
K=o+100
ph= *_i32(a,uint32(b)+8)
pi= *_i32(a,uint32(b)+4)
bT=ph-pi
pj=8
*_u16(a,uint32(K)+4)=uint16(pj)
*_i32(a,uint32(K))=26254004
dH= *_i32(a,uint32(o+96))
if dH==0{goto gq
}
if bT< -1{goto aA
}
if 1&base.B2i32(bT== -1)!=0{goto aA
}
if bT!= -1{a9=bT
dI=8
goto gr
}
pm=Fn35766(m,dH)
a=m.M
pn=int32(*_u16(a,uint32(K)+4))
a9=pm
dI=pn
gr:if a9<=1023{goto gs
}
*_i32(a,uint32(K)+8)=a9
hD=dI| -32
gt: *_i32(a,uint32(K)+16)=dH
*_u16(a,uint32(K)+4)=uint16(hD)
*_i32(a,uint32(K)+12)=a9+0
aB:po=Fn34276(m,o+168,K,o+164)
a=m.M
pp=m.ExcPending
if pp!=0{goto a
}
pq=Fn35521(m,K)
a=m.M
pr=m.ExcPending
if pr!=0{goto a
}
ps= *_i32(a,uint32(o)+96)
*_i32(a,uint32(o)+20)=ps
pt=Fn35521(m,o+32)
a=m.M
pu=m.ExcPending
if pu!=0{goto a
}
dJ= *_i32(a,uint32(o)+164)
if dJ==26{h0=65811
goto aC
}
if 0<dJ{h0=dJ
goto aC
}
pv= *_i32(a,uint32(o)+220)
*_i32(a,uint32(o)+28)=pv
pw= *_i32(a,uint32(o)+168)
*_i32(a,uint32(o)+24)=pw
u4= *_i64(a,uint32(o)+24)
*_i64(a,uint32(o)+8)=u4
hE=o+8
av=c+148
hF= *_i32(a,uint32(av))
if hF!=0{goto gu
}
gv:hG= *_i32(a,uint32(hE)+4)
*_u16(a,uint32(av)+4)=uint16(hG)
F=Fn34278(m,base.I32_extend16_s(hG)+1)
a=m.M
py=m.ExcPending
if py!=0{goto a
}
*_i32(a,uint32(av))=F
if F==0{goto gw
}
L=int32(*_i16(a,uint32(av)+4))
if 0<L{goto gx
}
gy:pB=0
*_u8(a,uint32(L+F))=uint8(pB)
aD:pC=int32(*_u8(a,uint32(o)+176))
if pC!=0{goto gz
}
gA:m.G0=o+224
goto c
br:oF=m.G0
i=oF-224
m.G0=i
bQ=0
*_i32(a,uint32(i)+220)=bQ
*_i32(a,uint32(i)+172)=40
*_u16(a,uint32(i)+176)=uint16(bQ)
*_i32(a,uint32(i)+168)=i+177
*_i32(a,uint32(i)+164)=bQ
oG=m.G0
aJ=oG-16
m.G0=aJ
dy= *_i32(a,uint32(b))
hv=int32(*_u16(a,uint32(dy)+4))
if hv&17!=0{dz=bQ
goto aE
}
if hv&2!=0{dz=dy+6
goto aE
}
oH= *_i32(a,uint32(dy)+16)
dz=oH
aE:hw= *_i32(a,uint32(b)+4)
*_i32(a,uint32(aJ)+12)=dz+hw<<1
oI= *_i32(a,uint32(b)+8)
oJ=Fn35510(m,i+32,0,aJ+12,oI-hw)
a=m.M
oK= *_i32(a,uint32(aJ)+12)
*_i32(a,uint32(aJ)+8)=oK
m.G0=aJ+16
hx=int32(*_u16(a,uint32(i)+36))
if hx&17!=0{dA=0
goto aF
}
if hx&2!=0{dA=i+38
goto aF
}
oL= *_i32(a,uint32(i)+48)
dA=oL
aF: *_i32(a,uint32(i)+96)=dA
J=i+100
oM= *_i32(a,uint32(b)+8)
oN= *_i32(a,uint32(b)+4)
bR=oM-oN
oO=8
*_u16(a,uint32(J)+4)=uint16(oO)
*_i32(a,uint32(J))=26254004
dB= *_i32(a,uint32(i+96))
if dB==0{goto gB
}
if bR< -1{goto aG
}
if 1&base.B2i32(bR== -1)!=0{goto aG
}
if bR!= -1{a8=bR
dC=8
goto gC
}
oR=Fn35766(m,dB)
a=m.M
oS=int32(*_u16(a,uint32(J)+4))
a8=oR
dC=oS
gC:if a8<=1023{goto gD
}
*_i32(a,uint32(J)+8)=a8
hy=dC| -32
gE: *_i32(a,uint32(J)+16)=dB
*_u16(a,uint32(J)+4)=uint16(hy)
*_i32(a,uint32(J)+12)=a8+0
aH:oT=Fn34276(m,i+168,J,i+164)
a=m.M
oU=m.ExcPending
if oU!=0{goto a
}
oV=Fn35521(m,J)
a=m.M
oW=m.ExcPending
if oW!=0{goto a
}
oX= *_i32(a,uint32(i)+96)
*_i32(a,uint32(i)+20)=oX
oY=Fn35521(m,i+32)
a=m.M
oZ=m.ExcPending
if oZ!=0{goto a
}
dD= *_i32(a,uint32(i)+164)
if dD==26{hz=65811
goto aI
}
if 0<dD{hz=dD
goto aI
}
o0= *_i32(a,uint32(i)+220)
*_i32(a,uint32(i)+28)=o0
o1= *_i32(a,uint32(i)+168)
*_i32(a,uint32(i)+24)=o1
*_i32(a,uint32(i)+36)=0
*_i32(a,uint32(i)+32)=25895776
u3= *_i64(a,uint32(i)+24)
*_i64(a,uint32(i)+8)=u3
Fn32477(m,i+100,i+8,i+36)
a=m.M
o2=m.ExcPending
if o2!=0{goto a
}
Fn32292(m,c+16,i+100)
a=m.M
o3=m.ExcPending
if o3!=0{goto a
}
o4=Fn32298(m,i+100)
a=m.M
o5=m.ExcPending
if o5!=0{goto a
}
o6= *_i32(a,uint32(i)+36)
if 0<o6{goto gF
}
aJ:o7=int32(*_u8(a,uint32(i)+176))
if o7!=0{goto gG
}
gH:m.G0=i+224
goto c
bq:dx=c+16
ht=Fn32289(m,u+8,dx)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
Fn32711(m,b,c,d)
a=m.M
ox=m.ExcPending
if ox!=0{goto a
}
hu=0
oy= *_i32(a,uint32(d))
if oy<=hu{goto gI
}
gJ:oD=Fn32298(m,ht)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
ag=hu
goto e
bp:Fn32711(m,b,c,d)
a=m.M
ov=m.ExcPending
if ov!=0{goto a
}
goto c
bt:od=m.G0
x=od-80
m.G0=x
oe= *_i32(a,uint32(b)+8)
of= *_i32(a,uint32(b)+4)
if oe-of!=3{goto gK
}
ho=16
og=m.G0
aI=og-ho
m.G0=aI
du= *_i32(a,uint32(b))
hp=int32(*_u16(a,uint32(du)+4))
if hp&17!=0{dv=0
goto aK
}
if hp&2!=0{dv=du+6
goto aK
}
oh= *_i32(a,uint32(du)+16)
dv=oh
aK:hq= *_i32(a,uint32(b)+4)
*_i32(a,uint32(aI)+12)=dv+hq<<1
oi= *_i32(a,uint32(b)+8)
oj=Fn35510(m,x+ho,0,aI+12,oi-hq)
a=m.M
ok= *_i32(a,uint32(aI)+12)
*_i32(a,uint32(aI)+8)=ok
m.G0=aI+16
hr=int32(*_u16(a,uint32(x)+20))
if hr&17!=0{dw=0
goto aL
}
if hr&2!=0{dw=x+22
goto aL
}
ol= *_i32(a,uint32(x)+32)
dw=ol
aL:om=Fn35521(m,x+16)
a=m.M
on=m.ExcPending
if on!=0{goto a
}
*_i32(a,uint32(x)+12)=0
*_i32(a,uint32(x)+8)=dw
hs=Fn31827(m,x+16,x+8,x+12)
a=m.M
oo=m.ExcPending
if oo!=0{goto a
}
op= *_i32(a,uint32(x)+8)
*_i32(a,uint32(x)+4)=op
oq= *_i32(a,uint32(x)+12)
if 0<oq{goto gL
}
or=Fn32290(m,c+16,hs)
a=m.M
os=m.ExcPending
if os!=0{goto a
}
gM:ot=Fn32298(m,hs)
a=m.M
ou=m.ExcPending
if ou!=0{goto a
}
gN:m.G0=x+80
goto c
gK: *_i32(a,uint32(d))=65811
goto gN
gL: *_i32(a,uint32(d))=65811
goto gM
gI:oz=Fn32290(m,c+28,dx)
a=m.M
oA=m.ExcPending
if oA!=0{goto a
}
oB=Fn32290(m,dx,ht)
a=m.M
oC=m.ExcPending
if oC!=0{goto a
}
goto gJ
gB:oP=2
*_u16(a,uint32(J)+4)=uint16(oP)
goto aH
aG:oQ=1
*_u16(a,uint32(J)+4)=uint16(oQ)
*_i64(a,uint32(J)+12)=0
goto aH
gD:hy=dC&31|a8<<5
goto gE
aI: *_i32(a,uint32(d))=hz
goto aJ
gF: *_i32(a,uint32(d))=65811
goto aJ
gG:o8= *_i32(a,uint32(i)+168)
Fn34280(m,o8)
a=m.M
o9=m.ExcPending
if o9!=0{goto a
}
goto gH
gq:pk=2
*_u16(a,uint32(K)+4)=uint16(pk)
goto aB
aA:pl=1
*_u16(a,uint32(K)+4)=uint16(pl)
*_i64(a,uint32(K)+12)=0
goto aB
gs:hD=dI&31|a9<<5
goto gt
aC: *_i32(a,uint32(d))=h0
goto aD
gu:Fn34280(m,hF)
a=m.M
px=m.ExcPending
if px!=0{goto a
}
*_i32(a,uint32(av))=0
goto gv
gw: *_i32(a,uint32(av)+8)=7
pz=0
*_u16(a,uint32(av)+4)=uint16(pz)
goto aD
gx:W= *_i32(a,uint32(hE))
if(F^W)&3!=0{goto gO
}
hH=0
hI=base.B2i32(L!=hH)
if W&3==hH{goto gP
}
if L==0{goto gQ
}
hJ=int32(*_u8(a,uint32(W)))
*_u8(a,uint32(F))=uint8(hJ)
if hJ==0{goto gR
}
dK=1
dL=F+dK
bU=L-dK
hK=0
dM=W+dK
if dM&3==hK{goto aM
}
if bU==0{goto aM
}
hL=int32(*_u8(a,uint32(dM)))
*_u8(a,uint32(dL))=uint8(hL)
if hL==0{aj=bU
aw=dL
goto h
}
dN=2
dO=F+dN
bV=L-dN
hM=0
dP=W+dN
if dP&3==hM{goto aN
}
if bV==0{goto aN
}
hN=int32(*_u8(a,uint32(dP)))
*_u8(a,uint32(dO))=uint8(hN)
if hN==0{aj=bV
aw=dO
goto h
}
bW=3
dQ=F+bW
bX=L-bW
hO=0
dR=W+bW
if dR&bW==hO{goto aO
}
if bX==0{goto aO
}
hP=int32(*_u8(a,uint32(dR)))
*_u8(a,uint32(dQ))=uint8(hP)
if hP==0{aj=bX
aw=dQ
goto h
}
dS=4
hQ=L-dS
ab=hQ
ac=F+dS
ai=W+dS
aL=base.B2i32(hQ!=0)
l:if aL==0{d1=ac
goto aP
}
pA=int32(*_u8(a,uint32(ai)))
if pA==0{goto gS
}
if uint32(ab)<4{b0=ab
b1=ac
dX=ai
goto aQ
}
dT=ab
bY=ac
bZ=ai
gT:dU= *_i32(a,uint32(bZ))
hR= -2139062144
if(16843008-dU|dU)&hR!=hR{hU=dT
hV=bY
hW=bZ
goto gU
}
*_i32(a,uint32(bY))=dU
dV=4
hS=bY+dV
hT=bZ+dV
dW=dT-dV
if 3<uint32(dW){dT=dW
bY=hS
bZ=hT
goto gT
}
b0=dW
b1=hS
dX=hT
aQ:if b0==0{d1=b1
goto aP
}
hU=b0
hV=b1
hW=dX
gU:dY=hU
b2=hV
dZ=hW
gV:hX=int32(*_u8(a,uint32(dZ)))
*_u8(a,uint32(b2))=uint8(hX)
if hX==0{goto gW
}
d0=1
hY=b2+d0
hZ=dY-d0
if hZ!=0{dY=hZ
b2=hY
dZ=dZ+d0
goto gV
}
d1=hY
aP:aj=0
aw=d1
h:if aj!=0{goto gX
}
gY:goto gy
gO:b0=L
b1=F
dX=W
goto aQ
gP:ab=L
ac=F
ai=W
aL=hI
goto l
gQ:ab=L
ac=F
ai=W
aL=hI
goto l
gR:aj=L
aw=F
goto h
aM:ab=bU
ac=dL
ai=dM
aL=base.B2i32(bU!=hK)
goto l
aN:ab=bV
ac=dO
ai=dP
aL=base.B2i32(bV!=hM)
goto l
aO:ab=bX
ac=dQ
ai=dR
aL=base.B2i32(bX!=hO)
goto l
gS:aj=ab
aw=ac
goto h
gW:aj=dY
aw=b2
goto h
gX:base.MemoryFill(m,aw,int32(0),aj)
goto gY
gz:pD= *_i32(a,uint32(o)+168)
Fn34280(m,pD)
a=m.M
pE=m.ExcPending
if pE!=0{goto a
}
goto gA
fT:h2=pI
goto fU
fV:pJ= *_i32(a,uint32(b3)+16)
if d3&2!=0{goto gZ
}
h3=pJ
g0:pK=int32(*_u16(a,uint32(h1<<1+h3)))
h4=pK
goto fW
gZ:h3=b3+6
goto g0
fX:b4= -1
goto fY
fZ:h6=pO
goto f0
f1:pP= *_i32(a,uint32(b5)+16)
if d5&2!=0{goto g1
}
h7=pP
g2:pQ=int32(*_u16(a,uint32(h5<<1+h7)))
h8=pQ
goto f2
g1:h7=b5+6
goto g2
f3:bc=2
goto f4
ga:d9=h9-1
ea=b6
goto av
f6:ib=pU
goto f7
f8:pV= *_i32(a,uint32(b7)+16)
if d7&2!=0{goto g3
}
ic=pV
g4:pW=int32(*_u16(a,uint32(ia<<1+ic)))
id=pW
goto f9
g3:ic=b7+6
goto g4
gb:cc=ad
ak=V
goto D
gc:cc=ad
ak=V
goto D
ge:ij=p4
goto gf
gg:p5= *_i32(a,uint32(cb)+16)
if eb&2!=0{goto g5
}
ik=p5
g6:p6=int32(*_u16(a,uint32(ii<<1+ik)))
il=p6
goto gh
g5:ik=cb+6
goto g6
gi: *_i32(a,uint32(d))=65811
goto ax
gj:aM=b8+ak
goto gk
gl:ed=X+20
if uint32(ak)<=999{goto g7
}
qc=1
*_u8(a,uint32(ed)+8)=uint8(qc)
*_i32(a,uint32(ed))=65810
g8:qd=int32(*_u8(a,uint32(X)+28))
*_u8(a,uint32(c)+108)=uint8(qd)
u5= *_i64(a,uint32(X)+20)
*_i64(a,uint32(c)+100)=u5
goto ax
g7:qb=Fn32502(m,ed,ak,-1,0)
a=m.M
goto g8
gm:qe=Fn32502(m,ee,ak,-1,0)
a=m.M
goto gn
gp:qh= *_i32(a,uint32(cd)+8)
*_i32(a,uint32(aN)+8)=qh
u6= *_i64(a,uint32(cd))
*_i64(a,uint32(aN))=u6
goto E
aw:if aM!= -1{qk=1
*_u8(a,uint32(aN)+8)=uint8(qk)
*_i32(a,uint32(aN))=65810
goto E
}
qj=Fn32502(m,aN,ef,-1,0)
a=m.M
goto E
fL:qw=2
*_u16(a,uint32(N)+4)=uint16(qw)
goto as
ar:qx=1
*_u16(a,uint32(N)+4)=uint16(qx)
*_i64(a,uint32(N)+12)=0
goto as
fN:ir=ek&31|bd<<5
goto fO
at: *_i32(a,uint32(d))=it
goto au
g9:Fn32718(m,c+112,is)
a=m.M
qK=m.ExcPending
if qK!=0{goto a
}
goto au
fP:qJ= *_i32(a,uint32(d))
if qJ<=0{goto g9
}
goto fQ
fR:qM= *_i32(a,uint32(p)+152)
Fn34280(m,qM)
a=m.M
qN=m.ExcPending
if qN!=0{goto a
}
goto fS
fA:qY=2
*_u16(a,uint32(O)+4)=uint16(qY)
goto an
am:qZ=1
*_u16(a,uint32(O)+4)=uint16(qZ)
*_i64(a,uint32(O)+12)=0
goto an
fC:ix=eq&31|be<<5
goto fD
ha:iz=Fn32602(m,k+100,0,G)
a=m.M
rm=m.ExcPending
if rm!=0{goto a
}
Fn32606(m,c+136,iz)
a=m.M
rn=m.ExcPending
if rn!=0{goto a
}
Fn32607(m,iz)
a=m.M
ro=m.ExcPending
if ro!=0{goto a
}
goto p
ao: *_i32(a,uint32(d))=iy
goto p
fE:ra= *_i32(a,uint32(d))
if 0<ra{goto p
}
*_i32(a,uint32(d))=7
goto p
fF:rc= *_i32(a,uint32(k)+220)
*_i32(a,uint32(k)+28)=rc
rd= *_i32(a,uint32(k)+168)
*_i32(a,uint32(k)+24)=rd
u8= *_i64(a,uint32(k)+24)
*_i64(a,uint32(k)+8)=u8
Fn32751(m,G,k+8,d)
a=m.M
re=m.ExcPending
if re!=0{goto a
}
rf= *_i32(a,uint32(d))
if rf<=0{goto hb
}
hc: *_i32(a,uint32(d))=65811
goto fG
hb:rg= *_i32(a,uint32(G))
rh=int32(*_u8(a,uint32(rg)+8))
if rh&112==0{goto ha
}
goto hc
fH:rj= *_i32(a,uint32(G))
Fn34280(m,rj)
a=m.M
rk=m.ExcPending
if rk!=0{goto a
}
goto fI
fJ:rq= *_i32(a,uint32(k)+168)
Fn34280(m,rq)
a=m.M
rr=m.ExcPending
if rr!=0{goto a
}
goto fK
fj:iD=ru
goto fk
fl:rv= *_i32(a,uint32(ci)+16)
if et&2!=0{goto hd
}
iE=rv
he:rw=int32(*_u16(a,uint32(iC<<1+iE)))
iF=rw
goto fm
hd:iE=ci+6
goto he
fs:ck=aQ
ew=aQ+1
goto af
fo:iH=rA
goto fp
fq:rB= *_i32(a,uint32(cj)+16)
if ev&2!=0{goto hf
}
iI=rB
hg:rC=int32(*_u16(a,uint32(iG<<1+iI)))
iJ=rC
goto fr
hf:iI=cj+6
goto hg
ft:u9=int64(*_u16(a,uint32(iL)+4))
va=int64(*_u32(a,uint32(iL)+8))
*_i64(a,uint32(cl)+4)=u9|(base.I64_extend_i32_u(ck<<16)|va<<32)
*_i32(a,uint32(cl))=0
goto fu
d:az=af
goto g
ai:iU=0
iV= *_i32(a,uint32(y)+8)
if iV==iU{az=iU
goto g
}
rU= *_i32(a,uint32(y)+12)
ax=iV
R=rU
cn=iP
al=eC
hh:if 0<=al{goto hi
}
eI=int32(*_u16(a,uint32(cn)))
if eI==0{e2=ax
e3=R
goto aR
}
i3= -1
if i3<=R{goto hj
}
eJ=R
hk:i4=cn+2
if R<0{goto hl
}
eK=R+1
cq=ax
eL=i4
i5=eI
hm:rW=int32(*_u16(a,uint32(cq)))
if i5!=rW{goto m
}
eM=int32(*_u16(a,uint32(eL)))
if eM==0{goto hn
}
i6=2
i7=cq+i6
i8=eL+i6
i9=eK-1
if 0<i9{eK=i9
cq=i7
eL=i8
i5=eM
goto hm
}
eN=i7
eO=i8
eP=al
eQ=eM
eR=eJ
aS: *_i32(a,uint32(y)+12)=eR
eS=eN
bh=eO
aS=eP
bi=eQ
ho:ja=int32(*_u16(a,uint32(eS)))
eT=ja&63
S=ja
ae=eS+2
F:if uint32(S)<=47{goto hp
}
if uint32(S)<=63{goto hq
}
if 32768<=uint32(S){goto m
}
if uint32(S)<16448{S=eT
goto F
}
if uint32(S)<=32703{goto hr
}
S=eT
ae=ae+4
goto F
fv:rS=int32(*_u16(a,uint32(iP)))
if rS==0{goto fw
}
goto ai
aR: *_i32(a,uint32(y)+8)=e2
*_i32(a,uint32(y)+12)=e3
jx=1
if 0<=e3{af=jx
goto d
}
jy=int32(*_u16(a,uint32(e2)))
if uint32(jy)<64{af=jx
goto d
}
az=int32(uint32(jy)>>15)^3
goto g
hn:jw=2
e2=cq+jw
e3=eK-jw
goto aR
hs:jv=0
*_i32(a,uint32(y)+8)=jv
af=jv
goto d
m:goto hs
ht:eN=co
eO=cp+2
eP=0-eE
eQ=iY
eR=iX
goto aS
hi:if al!=0{goto hu
}
eG=ax
eH=R
hv: *_i32(a,uint32(y)+8)=eG
*_i32(a,uint32(y)+12)=eH
i1=1
if 0<=eH{af=i1
goto d
}
i2=int32(*_u16(a,uint32(eG)))
if uint32(i2)<64{af=i1
goto d
}
az=int32(uint32(i2)>>15)^3
goto g
hu:iW= -1
if iW<=R{goto hw
}
iX=R
hx:co=ax
eD=R
cp=cn
eE=1-al
hy:iY=int32(*_u16(a,uint32(cp)))
if eD<0{goto ht
}
rV=int32(*_u16(a,uint32(co)))
if iY!=rV{goto m
}
iZ=2
eF=1
i0=eE+eF
if i0!=eF{co=co+iZ
eD=eD-eF
cp=cp+iZ
eE=i0
goto hy
}
eG=ax+al<<1
eH=R-al
goto hv
hw:iX=iW
goto hx
hj:eJ=i3
goto hk
hl:eN=ax
eO=i4
eP=al
eQ=eI
eR=eJ
goto aS
hp:if S!=0{goto hz
}
rX=int32(*_u16(a,uint32(ae)))
eU=rX
eV=ae+2
hA:jb=eU+1
if 5<=eU{goto hB
}
je=jb
jf=eV
hC:jg=je+1
I=jf
hD:r2=int32(*_u16(a,uint32(I)))
if r2==bi{goto hE
}
r6=int32(*_u16(a,uint32(I)+2))
jn=r6&32767
if uint32(jn)<16384{aU=I+4
goto aT
}
if jn!=32767{aU=I+6
goto aT
}
aU=I+8
aT:jo=jg-1
if 2<jo{jg=jo
I=aU
goto hD
}
r7=int32(*_u16(a,uint32(aU)))
if r7==bi{goto hF
}
jq=0
*_i32(a,uint32(y)+8)=jq
jr=jq
hG:ay=jr
G:if ay==0{az=0
goto g
}
if aS<0{goto hH
}
if aS==0{af=ay
goto d
}
r8=int32(*_u16(a,uint32(bh)))
jt=aS-1
ju=r8
hI:if ay==2{goto m
}
r9= *_i32(a,uint32(y)+8)
eS=r9
bh=bh+2
aS=jt
bi=ju
goto ho
hz:eU=S
eV=ae
goto hA
hB:eW=jb
H=eV
hJ:jc=int32(uint32(eW)>>1)
rY=int32(*_u16(a,uint32(H)))
if bi<rY{goto hK
}
eZ=eW-jc
jd=int32(*_u16(a,uint32(H)+2))
if uint32(jd)<64512{goto hL
}
if jd==65535{goto hM
}
aT=eZ
bj=H+6
H:if 5<aT{eW=aT
H=bj
goto hJ
}
je=aT
jf=bj
goto hC
hK:cr=int32(*_u16(a,uint32(H)+2))
if uint32(cr)<64512{eX=cr
eY=H+4
goto aU
}
if cr==65535{goto hN
}
r1=int32(*_u16(a,uint32(H)+4))
eX=r1|cr<<16+67108864
eY=H+6
aU:aT=jc
bj=eY+eX<<1
goto H
hN:rZ=int32(*_u16(a,uint32(H)+6))
r0=int32(*_u16(a,uint32(H)+4))
eX=rZ|r0<<16
eY=H+8
goto aU
hL:aT=eZ
bj=H+4
goto H
hM:aT=eZ
bj=H+8
goto H
hE:jh=I+2
cs=int32(*_i16(a,uint32(jh)))
if cs<0{goto hO
}
ji=cs&65535
if uint32(cs)<16384{e0=ji
e1=I+4
goto aV
}
if cs!=32767{goto hP
}
r4=int32(*_u16(a,uint32(I)+6))
r5=int32(*_u16(a,uint32(I)+4))
e0=r4|r5<<16
e1=I+8
aV:jj=1
jk=e1+e0<<(uint(jj)%32)
jl=int32(*_u16(a,uint32(jk)))
if 64<=uint32(jl){goto hQ
}
jm=jj
hR: *_i32(a,uint32(y)+8)=jk
ay=jm
goto G
hO: *_i32(a,uint32(y)+8)=jh
ay=2
goto G
hP:r3=int32(*_u16(a,uint32(I)+4))
e0=r3|ji<<16-1073741824
e1=I+6
goto aV
hQ:jm=int32(uint32(jl)>>15)^3
goto hR
hF: *_i32(a,uint32(y)+8)=aU+2
jp=int32(*_u16(a,uint32(aU)+2))
if uint32(jp)<64{jr=1
goto hG
}
ay=int32(uint32(jp)>>15)^3
goto G
hH:js=int32(*_u16(a,uint32(bh)))
if js==0{af=ay
goto d
}
jt=aS
ju=js
goto hI
hq:sa=int32(*_u16(a,uint32(ae)))
if bi!=sa{goto m
}
ax=ae+2
R=S-49
cn=bh
al=aS
goto hh
hr:S=eT
ae=ae+2
goto F
fx:cu=e4&32767
if uint32(cu)<16384{aV=cu
goto k
}
if cu==32767{sf=int32(*_u16(a,uint32(aA)+4))
sg=int32(*_u16(a,uint32(aA)+2))
aV=sf|sg<<16
goto k
}
se=int32(*_u16(a,uint32(aA)+2))
aV=se|cu<<16-1073741824
goto k
fy:aV=int32(uint32(e4)>>6)-1
goto k
fz:sh=int32(*_u16(a,uint32(aA)+2))
aV=sh|e4<<10&33488896-16842752
goto k
eV:jE=sq
goto eW
eX:sr= *_i32(a,uint32(cv)+16)
if e6&2!=0{goto hS
}
jF=sr
hT:ss=int32(*_u16(a,uint32(jD<<1+jF)))
jG=ss
goto eY
hS:jF=cv+6
goto hT
e0:jI=sw
goto e1
e2:sx= *_i32(a,uint32(cx)+16)
if e7&2!=0{goto hU
}
jJ=sx
hV:sy=int32(*_u16(a,uint32(jH<<1+jJ)))
jK=sy
goto e3
hU:jJ=cx+6
goto hV
q:bk=0
goto o
hW: *_i32(a,uint32(d))=65811
goto q
fe:jX=1
if z==jX{goto hX
}
*_i32(a,uint32(d))=65811
goto q
hY:am=c+40
s6= *_i32(a,uint32(am))
if s6==9{goto hZ
}
if uint32(z-1)<=998{goto h0
}
*_i32(a,uint32(e)+24)=0
*_i32(a,uint32(e))=9
*_i32(a,uint32(e)+8)=65810
aW:ta= *_i32(a,uint32(e)+24)
*_i32(a,uint32(c)+64)=ta
vp= *_i64(a,uint32(e)+16)
*_i64(a,uint32(c)+56)=vp
vq= *_i64(a,uint32(e)+8)
*_i64(a,uint32(c)+48)=vq
vr= *_i64(a,uint32(e))
*_i64(a,uint32(c)+40)=vr
bk=1
goto o
ff:sW= *_i32(a,uint32(b))
sX= *_i32(a,uint32(b)+4)
sY=Fn35538(m,sW,sX+P)
a=m.M
if sY!=115{goto hW
}
jT=1
goto fg
e8:sU= *_i32(a,uint32(b)+8)
sV= *_i32(a,uint32(b)+4)
if sU-sV<=z+1{goto hY
}
*_i32(a,uint32(d))=65811
goto q
e4:jM=sE
goto e5
e6:sF= *_i32(a,uint32(cy)+16)
if e9&2!=0{goto h1
}
jN=sF
h2:sG=int32(*_u16(a,uint32(jL<<1+jN)))
jO=sG
goto e7
h1:jN=cy+6
goto h2
fa:jQ=sK
goto fb
fc:sL= *_i32(a,uint32(cA)+16)
if fa&2!=0{goto h3
}
jR=sL
h4:sM=int32(*_u16(a,uint32(jP<<1+jR)))
jS=sM
goto fd
h3:jR=cA+6
goto h4
fh: *_i32(a,uint32(d))=65811
goto q
fi:ve= *_i64(a,uint32(q)+24)
*_i64(a,uint32(e)+24)=ve
vf= *_i64(a,uint32(q)+16)
*_i64(a,uint32(e)+16)=vf
vg= *_i64(a,uint32(q)+8)
*_i64(a,uint32(e)+8)=vg
vh= *_i64(a,uint32(q))
*_i64(a,uint32(e))=vh
goto ad
B: *_i32(a,uint32(e)+24)=0
*_i32(a,uint32(e))=9
*_i32(a,uint32(e)+8)=65810
goto ad
hZ:vl= *_i64(a,uint32(am)+24)
*_i64(a,uint32(e)+24)=vl
vm= *_i64(a,uint32(am)+16)
*_i64(a,uint32(e)+16)=vm
vn= *_i64(a,uint32(am)+8)
*_i64(a,uint32(e)+8)=vn
vo= *_i64(a,uint32(am))
*_i64(a,uint32(e))=vo
goto aW
h0:jV=0
*_i32(a,uint32(e)+24)=jV
jW=1
*_u8(a,uint32(e)+20)=uint8(jW)
*_i32(a,uint32(e)+16)=jV
*_u16(a,uint32(e)+14)=uint16(z)
*_u16(a,uint32(e)+12)=uint16(jW)
*_i32(a,uint32(e))=4
s7=int32(*_u16(a,uint32(am)+21))
*_u16(a,uint32(e)+21)=uint16(s7)
s8=int32(*_u8(a,uint32(am)+23))
*_u8(a,uint32(e)+23)=uint8(s8)
s9= *_i32(a,uint32(am)+8)
*_i32(a,uint32(e)+8)=s9
goto aW
hX:tb= *_i32(a,uint32(q))
if tb==9{goto h5
}
if uint32(P-1)<=998{goto h6
}
*_i32(a,uint32(e)+24)=0
*_i32(a,uint32(e))=9
*_i32(a,uint32(e)+8)=65810
aX:tf= *_i32(a,uint32(e)+24)
*_i32(a,uint32(q)+24)=tf
vw= *_i64(a,uint32(e)+16)
*_i64(a,uint32(q)+16)=vw
vx= *_i64(a,uint32(e)+8)
*_i64(a,uint32(q)+8)=vx
vy= *_i64(a,uint32(e))
*_i64(a,uint32(q))=vy
bk=jX
goto o
h5:vs= *_i64(a,uint32(q)+24)
*_i64(a,uint32(e)+24)=vs
vt= *_i64(a,uint32(q)+16)
*_i64(a,uint32(e)+16)=vt
vu= *_i64(a,uint32(q)+8)
*_i64(a,uint32(e)+8)=vu
vv= *_i64(a,uint32(q))
*_i64(a,uint32(e))=vv
goto aX
h6: *_i32(a,uint32(e)+24)=0
fc=1
*_u8(a,uint32(e)+20)=uint8(fc)
*_i32(a,uint32(e)+16)=fc
*_u16(a,uint32(e)+14)=uint16(P)
*_u16(a,uint32(e)+12)=uint16(fc)
*_i32(a,uint32(e))=4
tc=int32(*_u16(a,uint32(q)+21))
*_u16(a,uint32(e)+21)=uint16(tc)
td=int32(*_u8(a,uint32(q)+23))
*_u8(a,uint32(e)+23)=uint8(td)
te= *_i32(a,uint32(q)+8)
*_i32(a,uint32(e)+8)=te
goto aX
eH:tn=2
*_u16(a,uint32(A)+4)=uint16(tn)
goto ab
aa:to=1
*_u16(a,uint32(A)+4)=uint16(to)
*_i64(a,uint32(A)+12)=0
goto ab
eJ:j1=fg&31|bl<<5
goto eK
eL:ts=int32(*_u16(a,uint32(cB)+4))
cD=ts
goto z
eM:fh=tt
goto eN
eO:j6=tu
goto eP
eQ:j7=u+14
goto eR
eS:j8=an+18
goto eT
eU:bm=u+8
cE=c+40
vA= *_i64(a,uint32(cE)+24)
*_i64(a,uint32(bm)+24)=vA
vB= *_i64(a,uint32(cE)+16)
*_i64(a,uint32(bm)+16)=vB
vC= *_i64(a,uint32(cE)+8)
*_i64(a,uint32(bm)+8)=vC
vD= *_i64(a,uint32(cE))
*_i64(a,uint32(bm))=vD
*_i32(a,uint32(bm)+24)=1
tD= *_i32(a,uint32(u)+32)
*_i32(a,uint32(c)+64)=tD
vE= *_i64(a,uint32(u)+24)
*_i64(a,uint32(c)+56)=vE
vF= *_i64(a,uint32(u)+16)
*_i64(a,uint32(c)+48)=vF
vG= *_i64(a,uint32(u)+8)
*_i64(a,uint32(c)+40)=vG
goto c
by:kg=tF
goto bz
bh:fp=aW
goto O
bi:fp=aW
goto O
bj:kj=1
goto bk
ba:tT= *_i32(a,uint32(fB)+4)
*_i32(a,uint32(ks)+4)=tT
*_i32(a,uint32(fB)+4)=0
goto bb
}
func Fn34473(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var gM,cQ,oP,oQ,oR,gN,C,D,oS,cR,oT,gO,gP,cS,cT,gQ int32
var gR,oU,oV,oW,oX,oY,oZ,gS,gT,cU,bA,o0,aV,b,i,E int32
var aW,c,e,gU,bB,gV,gW,o1,cV,ad,x,o2,cW,aF,ae,F int32
var o3,cX,o4,gX,gY,cY,cZ,gZ,g0,o5,o6,o7,o8,o9,c0,g1 int32
var pa,c1,g2,af,G,pb,c2,pc,g3,g4,c3,c4,g5,g6,pd,pe int32
var pf,pg,ph,c5,g7,g8,pi,c6,bC,pj,ag,H,pk,c7,pl,g9 int32
var ha,c8,c9,hb,hc,pm,pn,po,pp,pq,da,hd,pr,db,he,ah int32
var I,ps,dc,pt,hf,hg,dd,de,hh,hi,pu,pv,pw,px,py,df int32
var hj,pz,hk,dg,dh,pA,aG,pB,n,J,pC,di,pD,hl,hm,dj int32
var dk,hn,ho,pE,pF,pG,pH,pI,pJ,hp,hq,dl,hr,bD,pK,aX int32
var hs,dm,pL,bE,ht,hu,dn,pM,hv,do,hw,aH,hx,bF,pN,hy int32
var hz,aY,p,pO,bG,dp,dq,d,aZ,dr,pP,hA,hB,pQ,hC,bH int32
var ds,hD,hE,dt,hF,hG,pR,du,dv,hH,pS,hI,pT,hJ,a0,hK int32
var bI,pU,hL,hM,pV,hN,bJ,dw,hO,hP,hQ,hR,dx,hS,pW,pX int32
var bK,dy,dz,hT,bL,hU,K,pY,pZ,p0,dA,hV,hW,dB,hX,ai int32
var p1,dC,dD,dE,p2,hY,hZ,dF,h0,dG,dH,aI,dI,dJ,h1,h2 int32
var p3,dK,dL,h3,bM,h4,dM,h5,p4,p5,aj,L,p6,dN,p7,h6 int32
var h7,dO,dP,h8,h9,p8,p9,qa,qb,qc,dQ,ia,qd,a1,qe,bN int32
var ib,ic,qf,dR,id,ie,qg,ig,qh,ih,a2,ii,ij,dS,ik,qi int32
var dT,dU,il,im,in,qj,io,qk,ip,bO,dV,ql,iq,qm,qn,qo int32
var bP,ir,is,qp,dW,it,iu,qq,iv,qr,iw,a3,ix,iy,dX,iz int32
var qs,dY,dZ,iA,iB,iC,qt,iD,qu,iE,bQ,d0,qv,qw,bR,iF int32
var iG,qx,d1,iH,iI,qy,iJ,qz,iK,a4,iL,iM,d2,iN,qA,d3 int32
var d4,iO,iP,iQ,qB,iR,qC,iS,bS,d5,qD,iT,d6,qE,bT,d7 int32
var qF,iU,d8,iV,aJ,iW,bU,qG,iX,iY,a5,iZ,bV,qH,d9,ea int32
var a6,eb,qI,i0,i1,qJ,i2,bW,ec,i3,i4,ed,i5,i6,qK,ee int32
var ef,i7,qL,i8,qM,i9,a7,ja,bX,qN,jb,jc,qO,jd,bY,eg int32
var je,jf,jg,jh,eh,ji,qP,ei,qQ,jj,jk,qR,bZ,jl,jm,qS int32
var ej,jn,jo,qT,jp,qU,jq,a8,jr,js,ek,jt,qV,el,em,ju int32
var jv,jw,qW,jx,qX,jy,b0,en,qY,jz,jA,eo,qZ,b1,q0,jB int32
var q1,f,q2,ep,aK,q3,jC,eq,er,q4,es,aL,jD,et,q5,b2 int32
var q6,jE,q7,y,q8,eu,ev,a9,q9,b3,jF,jG,ew,ex,ra,ey int32
var ez,jH,jI,rb,jJ,rc,jK,b4,eA,rd,re,jL,aM,rf,b5,jM int32
var jN,rg,eB,jO,jP,rh,jQ,ri,jR,ba,jS,jT,eC,jU,rj,eD int32
var eE,jV,jW,jX,rk,jY,rl,jZ,b6,eF,rm,eG,rn,b7,j0,j1 int32
var ro,eH,j2,j3,rp,j4,rq,j5,bb,j6,j7,eI,j8,rr,eJ,eK int32
var j9,ka,kb,rs,kc,rt,kd,b8,eL,ru,q,rv,eM,ak,rw,al int32
var rx,ke,ry,kf,rz,kg,rA,kh,rB,ki,rC,r,s,rD,eN,am int32
var rE,an,rF,kj,rG,kk,rH,kl,rI,km,rJ,kn,rK,t,eO,rL int32
var rM,u,rN,eP,ao,rO,ap,rP,ko,rQ,kp,rR,kq,rS,kr,rT int32
var ks,rU,o,kt,v,rV,eQ,aq,rW,ar,rX,ku,rY,kv,rZ,kw int32
var r0,kx,r1,ky,r2,w,r3,r4,r5,kz,j,r6,eR,N,kA,r7 int32
var O,r8,kB,r9,kC,sa,kD,sb,kE,sc,kF,sd,kG,se,h,sf int32
var sg,kH,kI,kJ,sh,si,kK,sj,sk,z,kL,sl,b9,sm,kM,eS int32
var sn,ca,eT,so,kN,eU,kO,aN,kP,cb,sp,kQ,kR,bc,kS,cc int32
var sq,cd,bd,sr,kT,ss,ce,kU,k,cf,st,kV,be,eV,aO,kW int32
var eW,P,su,cg,kX,kY,sv,eX,kZ,k0,sw,k1,sx,k2,bf,k3 int32
var k4,eY,k5,sy,eZ,e0,k6,k7,k8,sz,k9,sA,la,ch,e1,sB int32
var sC,lb,sD,lc,e2,sE,ci,e3,sF,ld,e4,le,aP,lf,cj,sG int32
var lg,lh,bg,li,ck,sH,e5,e6,sI,lj,e7,sJ,as,Q,sK,e8 int32
var sL,lk,ll,e9,fa,lm,ln,sM,sN,sO,sP,sQ,fb,lo,sR,fc int32
var lp,at,sS,sT,sU,fd,fe,sV,lq,sW,sX,sY,sZ,lr,ls,ff int32
var s0,cl,s1,lt,s2,fg,s3,fh,cm,s4,cn,lu,lv,s5,fi,lw int32
var lx,s6,ly,s7,lz,bh,lA,lB,fj,lC,s8,fk,fl,lD,lE,lF int32
var lG,s9,lH,ta,lI,co,fm,tb,lJ,bi,lK,aQ,fn,tc,lL,lM int32
var td,lN,cp,fo,lO,lP,fp,lQ,lR,te,fq,fr,lS,tf,lT,tg int32
var lU,bj,lV,cq,th,lW,lX,ti,lY,cr,fs,lZ,l7,l8,l9,ft int32
var ma,tj,cs,au,tk,ct,mb,mc,tl,fu,md,me,tm,mf,tn,mg int32
var bk,mh,mi,fv,mj,to,fw,fx,mk,ml,mm,tp,mn,tq,mo,cu int32
var fy,tr,fz,ts,tt,tu,mp,g,fA,tv,cv,tw,A,mq,cw,mr int32
var tx,fB,B,av,ms,R,mt,mu,aw,aR,ty,mv,mw,mx,bl,my int32
var fC,tz,mz,fD,tA,mA,cx,mB,mC,fE,mD,tB,fF,mE,mF,mG int32
var fG,mH,cy,tC,mI,mJ,cz,fH,tD,cA,mK,mL,tE,fI,mM,mN int32
var tF,mO,tG,mP,bm,mQ,mR,fJ,mS,tH,fK,fL,mT,mU,mV,mW int32
var tI,mX,tJ,mY,cB,fM,tK,mZ,tL,cC,m0,m1,tM,fN,m2,m3 int32
var tN,m4,tO,m5,bn,m6,m7,fO,m8,tP,fP,fQ,m9,na,nb,nc int32
var tQ,nd,tR,ne,cD,fR,tS,tT,ax,S,tU,fS,tV,nf,ng,fT int32
var fU,nh,ni,tW,tX,tY,tZ,t0,fV,nj,t1,bo,nk,t2,t3,ay int32
var az,aS,aA,fW,nl,t4,fX,bp,fY,t5,nm,nn,t6,no,cE,fZ int32
var np,nq,f0,nr,ns,t7,f1,f2,nt,t8,nu,t9,nv,bq,nw,cF int32
var ua,nx,ny,ub,nz,cG,f3,nA,nB,nC,nD,f4,nE,uc,br,aT int32
var bs,T,nF,U,ud,ue,f5,uf,nG,nH,f6,f7,nI,nJ,ug,uh int32
var ui,uj,uk,ul,nK,f8,nL,bt,l,nM,V,nN,W,um,f9,un int32
var nO,nP,ga,gb,nQ,nR,uo,up,uq,ur,us,ut,gc,nS,nT,bu int32
var uu,uv,uw,nU,ux,nV,nW,uy,cH,uz,cI,nX,nY,gd,ge,uA int32
var gf,gg,nZ,n0,uB,n1,uC,n2,cJ,gh,uD,n3,bv,gi,cK,n4 int32
var uE,n5,n6,n7,gj,n8,n9,oa,bw,ob,gk,uF,oc,gl,uG,od int32
var cL,oe,of,gm,og,uH,gn,oh,oi,oj,gp,ok,cM,uI,ol,om int32
var cN,cO,aB,uJ,gq,on,uK,oo,uL,uM,aC,X,uN,gr,uO,op int32
var oq,gs,gt,or,os,uP,uQ,uR,uS,uT,gu,ot,uU,gv,ou,uV int32
var aD,Y,uW,gw,uX,ov,ow,gx,gy,ox,oy,uY,uZ,u0,u1,u2 int32
var gz,oz,u3,gA,u4,oA,cP,u5,aE,Z,u6,gB,u7,oB,oC,gC int32
var gD,oD,oE,u8,u9,va,vb,vc,gE,oF,vd,gF,ve,vf,gG,aa int32
var gH,ab,vg,gI,vh,oG,oH,gJ,gK,oI,oJ,vi,vj,vk,vl,vm int32
var vn,gL,oK,oL,bx,oM,by,oN,vo,aU,oO,vp,bz,ac,vq int32
_=p3
gM=l2
cQ=l3
oP=m.G0
oQ=m.G4
if oP-oQ<65536{goto a7
}
oR=m.G0
m.G0=oR-32
gN= *_i32(a,uint32(l6))
if 0<gN{bz=0
goto m
}
if 1024<=cQ{goto a8
}
C= *_i32(a,uint32(l0)+80)
D= *_i32(a,uint32(l0)+72)
oS= *_i32(a,uint32(D)+4)
if C<oS{goto a9
}
if C<=0{goto L
}
cR=Fn34278(m,C<<5)
a=m.M
oT=m.ExcPending
if oT!=0{goto a
}
if cR==0{goto L
}
gO= *_i32(a,uint32(D))
gP= *_i32(a,uint32(D)+4)
if C<gP{goto ba
}
cS=gP
bb:cT=C<<1
if cS<cT{goto bc
}
gQ=cT
bd:gR=gQ<<4
if gR!=0{goto be
}
bf:oU=int32(*_u8(a,uint32(D)+8))
if oU!=0{goto bg
}
bh:oW=1
*_u8(a,uint32(D)+8)=uint8(oW)
*_i32(a,uint32(D)+4)=cT
*_i32(a,uint32(D))=cR
oX= *_i32(a,uint32(l6))
oY= *_i32(a,uint32(l0)+72)
oZ= *_i32(a,uint32(l0)+80)
gS=oX
gT=oY
cU=oZ
bi: *_i32(a,uint32(l0)+80)=cU+1
bA=0
o0= *_i32(a,uint32(gT))
aV=o0+cU<<4
*_i32(a,uint32(aV)+12)=bA
*_u16(a,uint32(aV)+10)=uint16(cQ)
*_u16(a,uint32(aV)+8)=uint16(gM)
*_i32(a,uint32(aV)+4)=l1
*_i32(a,uint32(aV))=bA
if bA<gS{bz=bA
goto m
}
b=l0
i=l1+gM
E=cQ
aW=l4
c=l5
e=l6
gU=l0+14
bB=l0+8
gV=C
gW=base.B2i32(l4==3)|base.B2i32(l4==5)
bj:o1= *_i32(a,uint32(b)+16)
cV=int32(*_i16(a,uint32(b)+12))
if cV<0{goto bk
}
ad=cV>>5
bl:if i<ad{goto bm
}
if E<=0{goto bn
}
if E!=1{goto M
}
if aW!=2{goto M
}
nV= *_i32(a,uint32(b)+72)
nW= *_i32(a,uint32(nV))
uy= *_i32(a,uint32(nW))
if uy!=0{aa=nV
gH=nW
goto N
}
M:cH=0
uz=m.G0
cI=uz-16
m.G0=cI
if c!=0{goto bo
}
bp:m.G0=cI+16
*_i32(a,uint32(e))=65801
ac=0
i:vq=m.G0
m.G0=vq+32
return ac
a7:base.Wasm_trap_unreachable()
for{}
L: *_i32(a,uint32(l6))=7
ac=0
goto i
m:ac=bz
goto i
a8: *_i32(a,uint32(l6))=8
ac=0
goto i
a9:gS=gN
gT=D
cU=C
goto bi
a:return 0
ba:cS=C
goto bb
bc:gQ=cS
goto bd
be:base.MemoryCopy(m,cR,gO,gR)
goto bf
bg:Fn34280(m,gO)
a=m.M
oV=m.ExcPending
if oV!=0{goto a
}
goto bh
bq:bz=oO
goto m
j:oO=0
vp= *_i32(a,uint32(e))
if vp<=oO{i=aU
goto bj
}
goto bq
O:vo=1
*_u8(a,uint32(b)+98)=uint8(vo)
aU=ad
goto j
P:if aW==2{goto br
}
oN=x
bs:ac=oN
goto i
n:aU=by
goto j
N:ab= *_i32(a,uint32(b)+80)
*_i32(a,uint32(gH+gV<<4)+12)=ab
vg= *_i32(a,uint32(aa)+4)
if vg<=ab{goto bt
}
gL=ab
oK=gH
bu:oL=1
*_i32(a,uint32(b)+80)=gL+oL
bx=oK+gL<<4
oM=0
*_i32(a,uint32(bx)+12)=oM
*_u16(a,uint32(bx)+10)=uint16(E)
*_u16(a,uint32(bx)+8)=uint16(oM)
*_i32(a,uint32(bx)+4)=i
*_i32(a,uint32(bx))=oL
bv:bz=i
goto m
Q:bv=x
gi=n3
R:if gi==0{goto bw
}
*_i32(a,uint32(e))=7
gG=bv
S:bv=gG
gi=0
goto R
T:n3=1
goto Q
U: *_i32(a,uint32(e))=7
goto P
V: *_i32(a,uint32(e))=7
ac=0
goto i
W: *_i32(a,uint32(e))=7
ac=0
goto i
X: *_i32(a,uint32(e))=7
goto O
bk:ad=o1
goto bl
bm:x=i+1
if uint32(ad)<=uint32(i){by=x
goto n
}
o2= *_i32(a,uint32(b)+24)
if cV&2!=0{goto bx
}
cW=o2
by:aF=int32(*_u16(a,uint32(cW+i<<1)))
if aF==39{goto bz
}
he=0
if base.B2i32(gW==he)|base.B2i32(aF!=35)==he{goto bA
}
if aF==123{goto bB
}
nM=0
if base.B2i32(aF==125)&base.B2i32(nM<E)==nM{goto bC
}
bD:V= *_i32(a,uint32(b)+72)
nN= *_i32(a,uint32(V))
W= *_i32(a,uint32(b)+80)
*_i32(a,uint32(nN+gV<<4)+12)=W
um= *_i32(a,uint32(V)+4)
if um<=W{goto bE
}
gc=W
nS=nN
bF:nT=1
*_i32(a,uint32(b)+80)=gc+nT
bu=nS+gc<<4
*_i32(a,uint32(bu)+12)=0
*_u16(a,uint32(bu)+10)=uint16(E)
uu=base.B2i32(aW!=2)|base.B2i32(aF!=125)
*_u16(a,uint32(bu)+8)=uint16(uu)
*_i32(a,uint32(bu)+4)=i
*_i32(a,uint32(bu))=nT
goto P
bG:Fn34478(m,b,3,x,0,39,e)
a=m.M
uv=m.ExcPending
if uv!=0{goto a
}
uw=1
*_u8(a,uint32(b)+98)=uint8(uw)
by=x
goto n
bx:cW=gU
goto by
bz:if x==ad{goto bH
}
if uint32(ad)<=uint32(x){bC=65535
goto Y
}
g2=int32(*_u16(a,uint32(cW+x<<1)))
if g2!=39{bC=g2
goto Y
}
af= *_i32(a,uint32(b)+80)
G= *_i32(a,uint32(b)+72)
pb= *_i32(a,uint32(G)+4)
if pb<=af{goto bI
}
c5=af
g7=G
bJ:g8=2
*_i32(a,uint32(b)+80)=c5+1
pi= *_i32(a,uint32(g7))
c6=pi+c5<<4
*_i64(a,uint32(c6)+8)=1
*_i32(a,uint32(c6)+4)=x
*_i32(a,uint32(c6))=g8
aU=i+g8
goto j
bH:ae= *_i32(a,uint32(b)+80)
F= *_i32(a,uint32(b)+72)
o3= *_i32(a,uint32(F)+4)
if o3<=ae{goto bK
}
c0=ae
g1=F
bL: *_i32(a,uint32(b)+80)=c0+1
pa= *_i32(a,uint32(g1))
c1=pa+c0<<4
*_i64(a,uint32(c1)+8)=2555904
*_i32(a,uint32(c1)+4)=ad
*_i32(a,uint32(c1))=3
goto O
bK:if ae<=0{goto X
}
cX=Fn34278(m,ae<<5)
a=m.M
o4=m.ExcPending
if o4!=0{goto a
}
if cX==0{goto X
}
gX= *_i32(a,uint32(F))
gY= *_i32(a,uint32(F)+4)
if ae<gY{goto bM
}
cY=gY
bN:cZ=ae<<1
if cY<cZ{goto bO
}
gZ=cZ
bP:g0=gZ<<4
if g0!=0{goto bQ
}
bR:o5=int32(*_u8(a,uint32(F)+8))
if o5!=0{goto bS
}
bT:o7=1
*_u8(a,uint32(F)+8)=uint8(o7)
*_i32(a,uint32(F)+4)=cZ
*_i32(a,uint32(F))=cX
o8= *_i32(a,uint32(b)+72)
o9= *_i32(a,uint32(b)+80)
c0=o9
g1=o8
goto bL
bM:cY=ae
goto bN
bO:gZ=cY
goto bP
bQ:base.MemoryCopy(m,cX,gX,g0)
goto bR
bS:Fn34280(m,gX)
a=m.M
o6=m.ExcPending
if o6!=0{goto a
}
goto bT
Y:pj= *_i32(a,uint32(b)+4)
if pj==1{goto x
}
switch bC-123{case 0,2:goto x
default:}
if base.B2i32(aW==2)&base.B2i32(bC==124)!=0{goto x
}
if gW&base.B2i32(bC==35)==0{goto bG
}
x:ag= *_i32(a,uint32(b)+80)
H= *_i32(a,uint32(b)+72)
pk= *_i32(a,uint32(H)+4)
if pk<=ag{goto bU
}
da=ag
hd=H
bV: *_i32(a,uint32(b)+80)=da+1
pr= *_i32(a,uint32(hd))
db=pr+da<<4
*_i64(a,uint32(db)+8)=1
*_i32(a,uint32(db)+4)=i
*_i32(a,uint32(db))=2
n3=0
goto Q
bI:if af<=0{goto W
}
c2=Fn34278(m,af<<5)
a=m.M
pc=m.ExcPending
if pc!=0{goto a
}
if c2==0{goto W
}
g3= *_i32(a,uint32(G))
g4= *_i32(a,uint32(G)+4)
if af<g4{goto bW
}
c3=g4
bX:c4=af<<1
if c3<c4{goto bY
}
g5=c4
bZ:g6=g5<<4
if g6!=0{goto b0
}
b1:pd=int32(*_u8(a,uint32(G)+8))
if pd!=0{goto b2
}
b3:pf=1
*_u8(a,uint32(G)+8)=uint8(pf)
*_i32(a,uint32(G)+4)=c4
*_i32(a,uint32(G))=c2
pg= *_i32(a,uint32(b)+72)
ph= *_i32(a,uint32(b)+80)
c5=ph
g7=pg
goto bJ
bW:c3=af
goto bX
bY:g5=c3
goto bZ
b0:base.MemoryCopy(m,c2,g3,g6)
goto b1
b2:Fn34280(m,g3)
a=m.M
pe=m.ExcPending
if pe!=0{goto a
}
goto b3
bU:if ag<=0{goto T
}
c7=Fn34278(m,ag<<5)
a=m.M
pl=m.ExcPending
if pl!=0{goto a
}
if c7==0{goto T
}
g9= *_i32(a,uint32(H))
ha= *_i32(a,uint32(H)+4)
if ag<ha{goto b4
}
c8=ha
b5:c9=ag<<1
if c8<c9{goto b6
}
hb=c9
b7:hc=hb<<4
if hc!=0{goto b8
}
b9:pm=int32(*_u8(a,uint32(H)+8))
if pm!=0{goto ca
}
cb:po=1
*_u8(a,uint32(H)+8)=uint8(po)
*_i32(a,uint32(H)+4)=c9
*_i32(a,uint32(H))=c7
pp= *_i32(a,uint32(b)+72)
pq= *_i32(a,uint32(b)+80)
da=pq
hd=pp
goto bV
b4:c8=ag
goto b5
b6:hb=c8
goto b7
b8:base.MemoryCopy(m,c7,g9,hc)
goto b9
ca:Fn34280(m,g9)
a=m.M
pn=m.ExcPending
if pn!=0{goto a
}
goto cb
bA:ah= *_i32(a,uint32(b)+80)
I= *_i32(a,uint32(b)+72)
ps= *_i32(a,uint32(I)+4)
if ps<=ah{goto cc
}
df=ah
hj=I
cd: *_i32(a,uint32(b)+80)=df+1
pz= *_i32(a,uint32(hj))
hk=4
dg=pz+df<<(uint(hk)%32)
*_i64(a,uint32(dg)+8)=1
*_i32(a,uint32(dg)+4)=i
*_i32(a,uint32(dg))=hk
by=x
goto n
cc:if ah<=0{goto V
}
dc=Fn34278(m,ah<<5)
a=m.M
pt=m.ExcPending
if pt!=0{goto a
}
if dc==0{goto V
}
hf= *_i32(a,uint32(I))
hg= *_i32(a,uint32(I)+4)
if ah<hg{goto ce
}
dd=hg
cf:de=ah<<1
if dd<de{goto cg
}
hh=de
ch:hi=hh<<4
if hi!=0{goto ci
}
cj:pu=int32(*_u8(a,uint32(I)+8))
if pu!=0{goto ck
}
cl:pw=1
*_u8(a,uint32(I)+8)=uint8(pw)
*_i32(a,uint32(I)+4)=de
*_i32(a,uint32(I))=dc
px= *_i32(a,uint32(b)+72)
py= *_i32(a,uint32(b)+80)
df=py
hj=px
goto cd
ce:dd=ah
goto cf
cg:hh=dd
goto ch
ci:base.MemoryCopy(m,dc,hf,hi)
goto cj
ck:Fn34280(m,hf)
a=m.M
pv=m.ExcPending
if pv!=0{goto a
}
goto cl
bB:dh=0
pA=m.G0
aG=pA-16
m.G0=aG
pB= *_i32(a,uint32(e))
if dh<pB{l=dh
goto b
}
n= *_i32(a,uint32(b)+80)
J= *_i32(a,uint32(b)+72)
pC= *_i32(a,uint32(J)+4)
if n<pC{goto cm
}
if n<=0{goto Z
}
di=Fn34278(m,n<<5)
a=m.M
pD=m.ExcPending
if pD!=0{goto a
}
if di==0{goto Z
}
hl= *_i32(a,uint32(J))
hm= *_i32(a,uint32(J)+4)
if n<hm{goto cn
}
dj=hm
co:dk=n<<1
if dj<dk{goto cp
}
hn=dk
cq:ho=hn<<4
if ho!=0{goto cr
}
cs:pE=int32(*_u8(a,uint32(J)+8))
if pE!=0{goto ct
}
cu:pG=1
*_u8(a,uint32(J)+8)=uint8(pG)
*_i32(a,uint32(J)+4)=dk
*_i32(a,uint32(J))=di
pH= *_i32(a,uint32(e))
pI= *_i32(a,uint32(b)+72)
pJ= *_i32(a,uint32(b)+80)
hp=pI
hq=base.B2i32(pH<=0)
dl=pJ
cv:hr=1
*_i32(a,uint32(b)+80)=dl+hr
bD=0
pK= *_i32(a,uint32(hp))
aX=pK+dl<<4
*_i32(a,uint32(aX)+12)=bD
*_u16(a,uint32(aX)+10)=uint16(bD)
*_u16(a,uint32(aX)+8)=uint16(hr)
*_i32(a,uint32(aX)+4)=i
*_i32(a,uint32(aX))=5
if hq==bD{l=bD
goto b
}
hs=int32(*_u16(a,uint32(b)+12))
dm=base.I32_extend16_s(hs)
if hs&17!=0{bE=0
goto aa
}
if dm&2!=0{bE=b+14
goto aa
}
pL= *_i32(a,uint32(b)+24)
bE=pL
aa:ht=1
hu=i+ht
dn=bE+hu<<(uint(ht)%32)
pM= *_i32(a,uint32(b)+16)
if dm<0{goto cw
}
hv=dm>>5
cx:do=hv-hu
if do<=0{aY=dn
goto p
}
hw=1
aH=dn
hx=do+hw
cy:bF=int32(*_u16(a,uint32(aH)))
if 256<=uint32(bF){goto cz
}
pN=int32(*_u8(a,uint32(bF)+uint32(_consts[41])))
if pN&4==0{aY=aH
goto p
}
cA:hy=1
hz=hx-hy
if hy<hz{aH=aH+2
hx=hz
goto cy
}
aY=dn+do<<(uint(hw)%32)
p:p=b+8
pO= *_i32(a,uint32(b)+16)
bG=int32(*_i16(a,uint32(b)+12))
if bG<0{goto cB
}
dp=bG>>5
cC:dq=aY-bE
d=dq>>1
if dp==d{goto cD
}
if bG&17!=0{bK=0
goto ab
}
if bG&2!=0{bK=b+14
goto ab
}
pX= *_i32(a,uint32(b)+24)
bK=pX
ab:dy=dq+bK
dz=dp-d
if dz<=0{dB=dy
goto ac
}
hT=1
bL=dy
hU=dz+hT
cE:K=int32(*_u16(a,uint32(bL)))
if uint32(K)<=255{goto cF
}
if uint32(K)<8206{goto ad
}
if uint32(K)<=12336{goto cG
}
if 264<uint32((K+706)&65535){goto ad
}
dA=base.B2i32(uint32((K+443)&65535)<65275)
ae:if dA!=0{dB=bL
goto ac
}
ad:hV=1
hW=hU-hV
if hV<hW{bL=bL+2
hU=hW
goto cE
}
dB=dy+dz<<(uint(hT)%32)
ac:hX=dB-bK
ai=hX>>1
if ai<=d{goto y
}
p1= *_i32(a,uint32(b)+16)
dC=int32(*_i16(a,uint32(b)+12))
if dC<0{goto cH
}
dD=dC>>5
cI:if uint32(dD)<=uint32(d){goto o
}
dE=d+1
p2= *_i32(a,uint32(b)+24)
if dC&2!=0{goto cJ
}
hY=p2
cK:hZ=hY+dq
dF=int32(*_u16(a,uint32(hZ)))
if dF==48{goto cL
}
if 8<uint32((dF-49)&65535){goto o
}
dG=0
dH=dF-48
cM:if dE<ai{goto cN
}
bM=dH
h4=dG
cO:if h4&255!=0{goto y
}
if bM<0{goto cP
}
dM=bM
cQ:h5=ai-d
if 65535<h5{goto af
}
if 32767<uint32(dM){goto af
}
p4=1
*_u8(a,uint32(b)+97)=uint8(p4)
p5= *_i32(a,uint32(e))
if 0<p5{goto z
}
aj= *_i32(a,uint32(b)+80)
L= *_i32(a,uint32(b)+72)
p6= *_i32(a,uint32(L)+4)
if p6<=aj{goto cR
}
dQ=aj
ia=L
cS: *_i32(a,uint32(b)+80)=dQ+1
qd= *_i32(a,uint32(ia))
a1=qd+dQ<<4
*_i32(a,uint32(a1)+12)=0
*_u16(a,uint32(a1)+10)=uint16(dM)
*_u16(a,uint32(a1)+8)=uint16(h5)
*_i32(a,uint32(a1)+4)=d
*_i32(a,uint32(a1))=7
z:iT=int32(*_u16(a,uint32(b)+12))
d6=base.I32_extend16_s(iT)
if iT&17!=0{bT=0
goto ag
}
if d6&2!=0{bT=b+14
goto ag
}
qE= *_i32(a,uint32(b)+24)
bT=qE
ag:d7=hX+bT
qF= *_i32(a,uint32(b)+16)
if d6<0{goto cT
}
iU=d6>>5
cU:d8=iU-ai
if d8<=0{a5=d7
goto q
}
iV=1
aJ=d7
iW=d8+iV
cV:bU=int32(*_u16(a,uint32(aJ)))
if 256<=uint32(bU){goto cW
}
qG=int32(*_u8(a,uint32(bU)+uint32(_consts[41])))
if qG&4==0{a5=aJ
goto q
}
cX:iX=1
iY=iW-iX
if iX<iY{aJ=aJ+2
iW=iY
goto cV
}
a5=d7+d8<<(uint(iV)%32)
q:iZ=a5-bT
bV=iZ>>1
qH= *_i32(a,uint32(b)+16)
d9=int32(*_i16(a,uint32(b)+12))
if d9<0{goto cY
}
ea=d9>>5
cZ:if bV==ea{goto c0
}
if uint32(ea)<=uint32(bV){goto ah
}
ei=b+14
qQ= *_i32(a,uint32(b)+24)
if d9&2!=0{goto c1
}
jj=qQ
c2:jk=int32(*_u16(a,uint32(jj+iZ)))
if jk==44{goto c3
}
if jk!=125{goto ah
}
aT=bV
bs=0
r:T= *_i32(a,uint32(b)+72)
nF= *_i32(a,uint32(T))
U= *_i32(a,uint32(b)+80)
*_i32(a,uint32(nF+n<<4)+12)=U
ud= *_i32(a,uint32(e))
if ud<=0{goto c4
}
ai:l=aT+1
b:m.G0=aG+16
aU=l
goto j
A:Fn34478(m,b,9,f,eG,0,e)
a=m.M
tu=m.ExcPending
if tu!=0{goto a
}
if aM==125{goto c5
}
mp=1
g=y+mp
fA=0
tv=m.G0
cv=tv-16
m.G0=cv
tw= *_i32(a,uint32(e))
if fA<tw{br=fA
goto s
}
A=b+8
mq= *_i32(a,uint32(b)+16)
cw=int32(*_i16(a,uint32(b)+12))
mr=cw>>5
tx=base.B2i32(cw<0)
if cw<0{goto c6
}
fB=mr
c7:if g<fB{goto c8
}
c9:if c!=0{goto da
}
db: *_i32(a,uint32(e))=65801
aj:br=0
s:m.G0=cv+16
aT=br
bs=mp
goto r
ak:ts=Fn34482(m,b,fz,y+1,E,c,e)
a=m.M
tt=m.ExcPending
if tt!=0{goto a
}
aT=ts
bs=fz
goto r
B:tk=m.G0
ct=tk-16
m.G0=ct
if c!=0{goto dc
}
dd:m.G0=ct+16
*_i32(a,uint32(e))=65799
l=0
goto b
Z: *_i32(a,uint32(e))=7
l=dh
goto b
cm:hp=J
hq=1
dl=n
goto cv
cn:dj=n
goto co
cp:hn=dj
goto cq
cr:base.MemoryCopy(m,di,hl,ho)
goto cs
ct:Fn34280(m,hl)
a=m.M
pF=m.ExcPending
if pF!=0{goto a
}
goto cu
cw:hv=pM
goto cx
cz:if uint32((bF-8234)&65535)<65508{aY=aH
goto p
}
if 24<=uint32((bF-8208)&65535){goto cA
}
aY=aH
goto p
cB:dp=pO
goto cC
cD:if c!=0{goto de
}
df: *_i32(a,uint32(e))=65801
l=0
goto b
de:aZ=0
*_i32(a,uint32(c)+4)=aZ
dr=c+8
pP= *_i32(a,uint32(p)+16)
hA=int32(*_u16(a,uint32(p)+4))
if hA&2!=0{goto dg
}
hB=pP
dh:pQ= *_i32(a,uint32(p)+8)
hC=base.I32_extend16_s(hA)
if hC<0{goto di
}
bH=hC>>5
dj:if aZ<bH{goto dk
}
ds=bH
dl:hD=hB+ds<<1
if dr==hD{goto C
}
hE=bH-ds
if aZ<hE{goto dm
}
dt=hE
dn:if dt<=0{goto C
}
hF=dt<<1
if hF==0{goto C
}
base.MemoryCopy(m,dr,hD,hF)
C: *_i32(a,uint32(aG)+4)=dr
hG=0
*_u16(a,uint32(c)+8)=uint16(hG)
pR= *_i32(a,uint32(b)+16)
du=int32(*_i16(a,uint32(b)+12))
if du<hG{goto do
}
dv=du>>5
dp:if 16<=dv{goto dq
}
a0=dv
dr:hK=0
bI=c+40
pU= *_i32(a,uint32(p)+16)
hL=int32(*_u16(a,uint32(p)+4))
if hL&2!=0{goto ds
}
hM=pU
dt:pV= *_i32(a,uint32(p)+8)
hN=base.I32_extend16_s(hL)
if hN<0{goto du
}
bJ=hN>>5
dv:if hK<bJ{goto dw
}
dw=bJ
dx:hO=hM+dw<<1
if bI==hO{goto D
}
hP=bJ-dw
if a0<hP{goto dy
}
hQ=hP
dz:hR=0
if hR<=a0{goto dA
}
dx=hR
dB:if dx<=0{goto D
}
hS=dx<<1
if hS==0{goto D
}
base.MemoryCopy(m,bI,hO,hS)
D: *_i32(a,uint32(aG))=bI
pW=0
*_u16(a,uint32(bI+a0<<1))=uint16(pW)
goto df
dg:hB=b+14
goto dh
di:bH=pQ
goto dj
dk:ds=aZ
goto dl
dm:dt=aZ
goto dn
do:dv=pR
goto dp
dq:hH=14
pS= *_i32(a,uint32(b)+24)
if du&2!=0{goto dC
}
hI=pS
dD:pT=int32(*_u16(a,uint32(hI)+28))
if pT&64512==55296{goto dE
}
hJ=15
dF:a0=hJ
goto dr
dC:hI=b+hH
goto dD
dE:hJ=hH
goto dF
ds:hM=b+14
goto dt
du:bJ=pV
goto dv
dw:dw=hK
goto dx
dy:hQ=a0
goto dz
dA:dx=hQ
goto dB
al: *_i32(a,uint32(e))=7
goto z
y:qw=m.G0
bR=qw-16
m.G0=bR
if c!=0{goto dG
}
dH:m.G0=bR+16
*_i32(a,uint32(e))=65799
l=0
goto b
cF:pY=int32(*_u8(a,uint32(K)+uint32(_consts[41])))
dA=pY&1
goto ae
cG:pZ=int32(*_u8(a,uint32(int32(uint32(K+-8192)>>5))+uint32(_consts[45])))
p0= *_i32(a,uint32(pZ<<2)+uint32(_consts[46]))
dA=int32(uint32(p0)>>(uint(K)%32))&1
goto ae
o:iq=ai-d
if iq<=65535{goto dI
}
qo=m.G0
bP=qo-16
m.G0=bP
if c!=0{goto dJ
}
dK:m.G0=bP+16
*_i32(a,uint32(e))=8
l=0
goto b
cH:dD=p1
goto cI
cP:if bM!= -1{goto y
}
goto o
cJ:hY=b+14
goto cK
cL:h0=0
if ai!=dE{dG=1
dH=h0
goto cM
}
dM=h0
goto cQ
cN:aI=dH
dI=dE
dJ=hZ+2
h1=dG
dL:if uint32(dD)<=uint32(dI){goto o
}
h2=int32(*_u16(a,uint32(dJ)))
if 9<uint32((h2-48)&65535){goto o
}
p3=base.B2i32(214748363<aI)
if 214748363<aI{goto dM
}
dK=aI*10+h2-48
dN:if 214748363<aI{goto dO
}
dL=h1
dP:h3=dI+1
if ai!=h3{aI=dK
dI=h3
dJ=dJ+2
h1=dL
goto dL
}
bM=dK
h4=dL
goto cO
dM:dK=aI
goto dN
dO:dL=1
goto dP
af:qe=m.G0
bN=qe-16
m.G0=bN
if c!=0{goto dQ
}
dR:m.G0=bN+16
*_i32(a,uint32(e))=8
l=0
goto b
cR:if aj<=0{goto al
}
dN=Fn34278(m,aj<<5)
a=m.M
p7=m.ExcPending
if p7!=0{goto a
}
if dN==0{goto al
}
h6= *_i32(a,uint32(L))
h7= *_i32(a,uint32(L)+4)
if aj<h7{goto dS
}
dO=h7
dT:dP=aj<<1
if dO<dP{goto dU
}
h8=dP
dV:h9=h8<<4
if h9!=0{goto dW
}
dX:p8=int32(*_u8(a,uint32(L)+8))
if p8!=0{goto dY
}
dZ:qa=1
*_u8(a,uint32(L)+8)=uint8(qa)
*_i32(a,uint32(L)+4)=dP
*_i32(a,uint32(L))=dN
qb= *_i32(a,uint32(b)+80)
qc= *_i32(a,uint32(b)+72)
dQ=qb
ia=qc
goto cS
dS:dO=aj
goto dT
dU:h8=dO
goto dV
dW:base.MemoryCopy(m,dN,h6,h9)
goto dX
dY:Fn34280(m,h6)
a=m.M
p9=m.ExcPending
if p9!=0{goto a
}
goto dZ
dQ: *_i32(a,uint32(c)+4)=d
if d<16{a2=d
goto am
}
ib=15
ic=d-ib
qf= *_i32(a,uint32(b)+16)
dR=int32(*_i16(a,uint32(b)+12))
if dR<0{goto d0
}
id=dR>>5
d1:if uint32(id)<=uint32(ic){a2=ib
goto am
}
ie=14
qg= *_i32(a,uint32(b)+24)
if dR&2!=0{goto d2
}
ig=qg
d3:qh=int32(*_u16(a,uint32(ic<<1+ig)))
if qh&64512==56320{goto d4
}
ih=15
d5:a2=ih
am:ii=8
ij=b+ii
dS=c+ii
Fn35542(m,ij,d-a2,a2,dS)
a=m.M
*_i32(a,uint32(bN)+12)=dS
ik=0
*_u16(a,uint32(dS+a2<<1))=uint16(ik)
qi= *_i32(a,uint32(b)+16)
dT=int32(*_i16(a,uint32(b)+12))
if dT<ik{goto d6
}
dU=dT>>5
d7:il=dU-d
if il<16{bO=il
goto an
}
im=d+14
if uint32(dU)<=uint32(im){bO=15
goto an
}
in=14
qj= *_i32(a,uint32(b)+24)
if dT&2!=0{goto d8
}
io=qj
d9:qk=int32(*_u16(a,uint32(im<<1+io)))
if qk&64512==55296{goto ea
}
ip=15
eb:bO=ip
an:dV=c+40
Fn35542(m,ij,d,bO,dV)
a=m.M
*_i32(a,uint32(bN)+8)=dV
ql=0
*_u16(a,uint32(dV+bO<<1))=uint16(ql)
goto dR
d0:id=qf
goto d1
d2:ig=b+ie
goto d3
d4:ih=ie
goto d5
d6:dU=qi
goto d7
d8:io=b+in
goto d9
ea:ip=in
goto eb
dI:qm=1
*_u8(a,uint32(b)+96)=uint8(qm)
Fn34478(m,b,8,d,iq,0,e)
a=m.M
qn=m.ExcPending
if qn!=0{goto a
}
goto z
dJ: *_i32(a,uint32(c)+4)=d
if d<16{a3=d
goto ao
}
ir=15
is=d-ir
qp= *_i32(a,uint32(b)+16)
dW=int32(*_i16(a,uint32(b)+12))
if dW<0{goto ec
}
it=dW>>5
ed:if uint32(it)<=uint32(is){a3=ir
goto ao
}
iu=14
qq= *_i32(a,uint32(b)+24)
if dW&2!=0{goto ee
}
iv=qq
ef:qr=int32(*_u16(a,uint32(is<<1+iv)))
if qr&64512==56320{goto eg
}
iw=15
eh:a3=iw
ao:ix=8
iy=b+ix
dX=c+ix
Fn35542(m,iy,d-a3,a3,dX)
a=m.M
*_i32(a,uint32(bP)+12)=dX
iz=0
*_u16(a,uint32(dX+a3<<1))=uint16(iz)
qs= *_i32(a,uint32(b)+16)
dY=int32(*_i16(a,uint32(b)+12))
if dY<iz{goto ei
}
dZ=dY>>5
ej:iA=dZ-d
if iA<16{bQ=iA
goto ap
}
iB=d+14
if uint32(dZ)<=uint32(iB){bQ=15
goto ap
}
iC=14
qt= *_i32(a,uint32(b)+24)
if dY&2!=0{goto ek
}
iD=qt
el:qu=int32(*_u16(a,uint32(iB<<1+iD)))
if qu&64512==55296{goto em
}
iE=15
en:bQ=iE
ap:d0=c+40
Fn35542(m,iy,d,bQ,d0)
a=m.M
*_i32(a,uint32(bP)+8)=d0
qv=0
*_u16(a,uint32(d0+bQ<<1))=uint16(qv)
goto dK
ec:it=qp
goto ed
ee:iv=b+iu
goto ef
eg:iw=iu
goto eh
ei:dZ=qs
goto ej
ek:iD=b+iC
goto el
em:iE=iC
goto en
dG: *_i32(a,uint32(c)+4)=d
if d<16{a4=d
goto aq
}
iF=15
iG=d-iF
qx= *_i32(a,uint32(b)+16)
d1=int32(*_i16(a,uint32(b)+12))
if d1<0{goto eo
}
iH=d1>>5
ep:if uint32(iH)<=uint32(iG){a4=iF
goto aq
}
iI=14
qy= *_i32(a,uint32(b)+24)
if d1&2!=0{goto eq
}
iJ=qy
er:qz=int32(*_u16(a,uint32(iG<<1+iJ)))
if qz&64512==56320{goto es
}
iK=15
et:a4=iK
aq:iL=8
iM=b+iL
d2=c+iL
Fn35542(m,iM,d-a4,a4,d2)
a=m.M
*_i32(a,uint32(bR)+12)=d2
iN=0
*_u16(a,uint32(d2+a4<<1))=uint16(iN)
qA= *_i32(a,uint32(b)+16)
d3=int32(*_i16(a,uint32(b)+12))
if d3<iN{goto eu
}
d4=d3>>5
ev:iO=d4-d
if iO<16{bS=iO
goto ar
}
iP=d+14
if uint32(d4)<=uint32(iP){bS=15
goto ar
}
iQ=14
qB= *_i32(a,uint32(b)+24)
if d3&2!=0{goto ew
}
iR=qB
ex:qC=int32(*_u16(a,uint32(iP<<1+iR)))
if qC&64512==55296{goto ey
}
iS=15
ez:bS=iS
ar:d5=c+40
Fn35542(m,iM,d,bS,d5)
a=m.M
*_i32(a,uint32(bR)+8)=d5
qD=0
*_u16(a,uint32(d5+bS<<1))=uint16(qD)
goto dH
eo:iH=qx
goto ep
eq:iJ=b+iI
goto er
es:iK=iI
goto et
eu:d4=qA
goto ev
ew:iR=b+iQ
goto ex
ey:iS=iQ
goto ez
cT:iU=qF
goto cU
cW:if uint32((bU-8234)&65535)<65508{a5=aJ
goto q
}
if 24<=uint32((bU-8208)&65535){goto cX
}
a5=aJ
goto q
cY:ea=qH
goto cZ
c0:if c!=0{goto eA
}
eB: *_i32(a,uint32(e))=65801
l=0
goto b
eA:a6=0
*_i32(a,uint32(c)+4)=a6
eb=c+8
qI= *_i32(a,uint32(p)+16)
i0=int32(*_u16(a,uint32(p)+4))
if i0&2!=0{goto eC
}
i1=qI
eD:qJ= *_i32(a,uint32(p)+8)
i2=base.I32_extend16_s(i0)
if i2<0{goto eE
}
bW=i2>>5
eF:if a6<bW{goto eG
}
ec=bW
eH:i3=i1+ec<<1
if eb==i3{goto E
}
i4=bW-ec
if a6<i4{goto eI
}
ed=i4
eJ:if ed<=0{goto E
}
i5=ed<<1
if i5==0{goto E
}
base.MemoryCopy(m,eb,i3,i5)
E: *_i32(a,uint32(aG)+12)=eb
i6=0
*_u16(a,uint32(c)+8)=uint16(i6)
qK= *_i32(a,uint32(b)+16)
ee=int32(*_i16(a,uint32(b)+12))
if ee<i6{goto eK
}
ef=ee>>5
eL:if 16<=ef{goto eM
}
a7=ef
eN:ja=0
bX=c+40
qN= *_i32(a,uint32(p)+16)
jb=int32(*_u16(a,uint32(p)+4))
if jb&2!=0{goto eO
}
jc=qN
eP:qO= *_i32(a,uint32(p)+8)
jd=base.I32_extend16_s(jb)
if jd<0{goto eQ
}
bY=jd>>5
eR:if ja<bY{goto eS
}
eg=bY
eT:je=jc+eg<<1
if bX==je{goto F
}
jf=bY-eg
if a7<jf{goto eU
}
jg=jf
eV:jh=0
if jh<=a7{goto eW
}
eh=jh
eX:if eh<=0{goto F
}
ji=eh<<1
if ji==0{goto F
}
base.MemoryCopy(m,bX,je,ji)
F: *_i32(a,uint32(aG)+8)=bX
qP=0
*_u16(a,uint32(bX+a7<<1))=uint16(qP)
goto eB
eC:i1=b+14
goto eD
eE:bW=qJ
goto eF
eG:ec=a6
goto eH
eI:ed=a6
goto eJ
eK:ef=qK
goto eL
eM:i7=14
qL= *_i32(a,uint32(b)+24)
if ee&2!=0{goto eY
}
i8=qL
eZ:qM=int32(*_u16(a,uint32(i8)+28))
if qM&64512==55296{goto e0
}
i9=15
e1:a7=i9
goto eN
eY:i8=b+i7
goto eZ
e0:i9=i7
goto e1
eO:jc=b+14
goto eP
eQ:bY=qO
goto eR
eS:eg=ja
goto eT
eU:jg=a7
goto eV
eW:eh=jg
goto eX
c3:jz=bV+1
jA=int32(*_u16(a,uint32(b)+12))
eo=base.I32_extend16_s(jA)
if jA&17!=0{b1=0
goto as
}
if eo&2!=0{b1=b+14
goto as
}
qZ= *_i32(a,uint32(b)+24)
b1=qZ
as:q0= *_i32(a,uint32(b)+16)
if eo<0{goto e2
}
jB=eo>>5
e3:q1=Fn34581(m,b1+jz<<1,jB-jz)
a=m.M
f=(q1-b1)>>1
q2= *_i32(a,uint32(b)+16)
ep=int32(*_i16(a,uint32(b)+12))
if ep<0{goto e4
}
aK=ep>>5
e5:if base.B2i32(aK<=f)|base.B2i32(uint32(aK)<=uint32(f))!=0{aL=f
goto at
}
q3= *_i32(a,uint32(b)+24)
if ep&2!=0{goto e6
}
jC=q3
e7:eq=f<<1+jC
er=f
e8:q4=int32(*_u16(a,uint32(eq)))
if uint32((q4&65503-91)&65535)<65510{aL=er
goto at
}
es=er+1
if base.B2i32(es<aK)&base.B2i32(uint32(es)<uint32(aK))!=0{eq=eq+2
er=es
goto e8
}
aL=aK
at:jD=int32(*_u16(a,uint32(b)+12))
et=base.I32_extend16_s(jD)
if jD&17!=0{b2=0
goto au
}
if et&2!=0{b2=b+14
goto au
}
q5= *_i32(a,uint32(b)+24)
b2=q5
au:q6= *_i32(a,uint32(b)+16)
if et<0{goto e9
}
jE=et>>5
fa:q7=Fn34581(m,b2+aL<<1,jE-aL)
a=m.M
y=(q7-b2)>>1
q8= *_i32(a,uint32(b)+16)
eu=int32(*_i16(a,uint32(b)+12))
if eu<0{goto fb
}
ev=eu>>5
fc:if y==ev{goto fd
}
if aL==f{goto av
}
if uint32(ev)<=uint32(y){goto av
}
re= *_i32(a,uint32(b)+24)
if eu&2!=0{goto fe
}
jL=re
ff:aM=int32(*_u16(a,uint32(y<<1+jL)))
if aM==44{goto aw
}
if aM==125{goto aw
}
av:rf=m.G0
b5=rf-16
m.G0=b5
if c!=0{goto fg
}
fh:m.G0=b5+16
*_i32(a,uint32(e))=65799
l=0
goto b
ah:qR=m.G0
bZ=qR-16
m.G0=bZ
if c!=0{goto fi
}
fj:m.G0=bZ+16
*_i32(a,uint32(e))=65799
l=0
goto b
c1:jj=ei
goto c2
fi: *_i32(a,uint32(c)+4)=d
if d<16{a8=d
goto ax
}
jl=15
jm=d-jl
qS= *_i32(a,uint32(b)+16)
ej=int32(*_i16(a,uint32(b)+12))
if ej<0{goto fk
}
jn=ej>>5
fl:if uint32(jn)<=uint32(jm){a8=jl
goto ax
}
jo=14
qT= *_i32(a,uint32(b)+24)
if ej&2!=0{goto fm
}
jp=qT
fn:qU=int32(*_u16(a,uint32(jm<<1+jp)))
if qU&64512==56320{goto fo
}
jq=15
fp:a8=jq
ax:jr=8
js=b+jr
ek=c+jr
Fn35542(m,js,d-a8,a8,ek)
a=m.M
*_i32(a,uint32(bZ)+12)=ek
jt=0
*_u16(a,uint32(ek+a8<<1))=uint16(jt)
qV= *_i32(a,uint32(b)+16)
el=int32(*_i16(a,uint32(b)+12))
if el<jt{goto fq
}
em=el>>5
fr:ju=em-d
if ju<16{b0=ju
goto ay
}
jv=d+14
if uint32(em)<=uint32(jv){b0=15
goto ay
}
jw=14
qW= *_i32(a,uint32(b)+24)
if el&2!=0{goto fs
}
jx=qW
ft:qX=int32(*_u16(a,uint32(jv<<1+jx)))
if qX&64512==55296{goto fu
}
jy=15
fv:b0=jy
ay:en=c+40
Fn35542(m,js,d,b0,en)
a=m.M
*_i32(a,uint32(bZ)+8)=en
qY=0
*_u16(a,uint32(en+b0<<1))=uint16(qY)
goto fj
fk:jn=qS
goto fl
fm:jp=b+jo
goto fn
fo:jq=jo
goto fp
fq:em=qV
goto fr
fs:jx=b+jw
goto ft
fu:jy=jw
goto fv
e2:jB=q0
goto e3
e4:aK=q2
goto e5
e6:jC=ei
goto e7
e9:jE=q6
goto fa
fb:ev=q8
goto fc
fd:a9=0
q9=m.G0
b3=q9-16
m.G0=b3
if c!=0{goto fw
}
fx:m.G0=b3+16
*_i32(a,uint32(e))=65801
l=a9
goto b
fw: *_i32(a,uint32(c)+4)=a9
jF=8
jG=b+jF
ew=0
ex=c+jF
Fn35542(m,jG,ew,a9,ex)
a=m.M
*_i32(a,uint32(b3)+12)=ex
*_u16(a,uint32(ex))=uint16(ew)
ra= *_i32(a,uint32(b)+16)
ey=int32(*_i16(a,uint32(b)+12))
if ey<ew{goto fy
}
ez=ey>>5
fz:jH=ez-a9
if jH<16{b4=jH
goto az
}
if uint32(ez)<=14{b4=15
goto az
}
jI=14
rb= *_i32(a,uint32(b)+24)
if ey&2!=0{goto fA
}
jJ=rb
fB:rc=int32(*_u16(a,uint32(28+jJ)))
if rc&64512==55296{goto fC
}
jK=15
fD:b4=jK
az:eA=c+40
Fn35542(m,jG,a9,b4,eA)
a=m.M
*_i32(a,uint32(b3)+8)=eA
rd=0
*_u16(a,uint32(eA+b4<<1))=uint16(rd)
goto fx
fy:ez=ra
goto fz
fA:jJ=b+jI
goto fB
fC:jK=jI
goto fD
aw:eG=aL-f
if 65536<=eG{goto fE
}
switch eG-6{case 0:goto fF
default:case 7:goto fG
}
fH:r3= *_i32(a,uint32(b)+72)
r4= *_i32(a,uint32(r3))
r5=1
*_u16(a,uint32(r4+n<<4)+10)=uint16(r5)
goto A
fe:jL=ei
goto ff
fg: *_i32(a,uint32(c)+4)=d
if d<16{ba=d
goto aA
}
jM=15
jN=d-jM
rg= *_i32(a,uint32(b)+16)
eB=int32(*_i16(a,uint32(b)+12))
if eB<0{goto fI
}
jO=eB>>5
fJ:if uint32(jO)<=uint32(jN){ba=jM
goto aA
}
jP=14
rh= *_i32(a,uint32(b)+24)
if eB&2!=0{goto fK
}
jQ=rh
fL:ri=int32(*_u16(a,uint32(jN<<1+jQ)))
if ri&64512==56320{goto fM
}
jR=15
fN:ba=jR
aA:jS=8
jT=b+jS
eC=c+jS
Fn35542(m,jT,d-ba,ba,eC)
a=m.M
*_i32(a,uint32(b5)+12)=eC
jU=0
*_u16(a,uint32(eC+ba<<1))=uint16(jU)
rj= *_i32(a,uint32(b)+16)
eD=int32(*_i16(a,uint32(b)+12))
if eD<jU{goto fO
}
eE=eD>>5
fP:jV=eE-d
if jV<16{b6=jV
goto aB
}
jW=d+14
if uint32(eE)<=uint32(jW){b6=15
goto aB
}
jX=14
rk= *_i32(a,uint32(b)+24)
if eD&2!=0{goto fQ
}
jY=rk
fR:rl=int32(*_u16(a,uint32(jW<<1+jY)))
if rl&64512==55296{goto fS
}
jZ=15
fT:b6=jZ
aB:eF=c+40
Fn35542(m,jT,d,b6,eF)
a=m.M
*_i32(a,uint32(b5)+8)=eF
rm=0
*_u16(a,uint32(eF+b6<<1))=uint16(rm)
goto fh
fI:jO=rg
goto fJ
fK:jQ=b+jP
goto fL
fM:jR=jP
goto fN
fO:eE=rj
goto fP
fQ:jY=b+jX
goto fR
fS:jZ=jX
goto fT
fE:rn=m.G0
b7=rn-16
m.G0=b7
if c!=0{goto fU
}
fV:m.G0=b7+16
*_i32(a,uint32(e))=8
l=0
goto b
fU: *_i32(a,uint32(c)+4)=d
if d<16{bb=d
goto aC
}
j0=15
j1=d-j0
ro= *_i32(a,uint32(b)+16)
eH=int32(*_i16(a,uint32(b)+12))
if eH<0{goto fW
}
j2=eH>>5
fX:if uint32(j2)<=uint32(j1){bb=j0
goto aC
}
j3=14
rp= *_i32(a,uint32(b)+24)
if eH&2!=0{goto fY
}
j4=rp
fZ:rq=int32(*_u16(a,uint32(j1<<1+j4)))
if rq&64512==56320{goto f0
}
j5=15
f1:bb=j5
aC:j6=8
j7=b+j6
eI=c+j6
Fn35542(m,j7,d-bb,bb,eI)
a=m.M
*_i32(a,uint32(b7)+12)=eI
j8=0
*_u16(a,uint32(eI+bb<<1))=uint16(j8)
rr= *_i32(a,uint32(b)+16)
eJ=int32(*_i16(a,uint32(b)+12))
if eJ<j8{goto f2
}
eK=eJ>>5
f3:j9=eK-d
if j9<16{b8=j9
goto aD
}
ka=d+14
if uint32(eK)<=uint32(ka){b8=15
goto aD
}
kb=14
rs= *_i32(a,uint32(b)+24)
if eJ&2!=0{goto f4
}
kc=rs
f5:rt=int32(*_u16(a,uint32(ka<<1+kc)))
if rt&64512==55296{goto f6
}
kd=15
f7:b8=kd
aD:eL=c+40
Fn35542(m,j7,d,b8,eL)
a=m.M
*_i32(a,uint32(b7)+8)=eL
ru=0
*_u16(a,uint32(eL+b8<<1))=uint16(ru)
goto fV
fW:j2=ro
goto fX
fY:j4=b+j3
goto fZ
f0:j5=j3
goto f1
f2:eK=rr
goto f3
f4:kc=b+kb
goto f5
f6:kd=kb
goto f7
f8:kK=2
sj= *_i32(a,uint32(b)+72)
sk= *_i32(a,uint32(sj))
*_u16(a,uint32(sk+n<<4)+10)=uint16(kK)
if aM==125{goto B
}
z=y+1
kL=0
sl=m.G0
b9=sl-16
m.G0=b9
sm= *_i32(a,uint32(e))
if kL<sm{au=kL
goto k
}
kM=int32(*_u16(a,uint32(b)+12))
eS=base.I32_extend16_s(kM)
if kM&17!=0{ca=0
goto aE
}
if eS&2!=0{ca=b+14
goto aE
}
sn= *_i32(a,uint32(b)+24)
ca=sn
aE:eT=ca+z<<1
so= *_i32(a,uint32(b)+16)
if eS<0{goto f9
}
kN=eS>>5
ga:eU=kN-z
if eU<=0{bc=eT
goto t
}
kO=1
aN=eT
kP=eU+kO
gb:cb=int32(*_u16(a,uint32(aN)))
if 256<=uint32(cb){goto gc
}
sp=int32(*_u8(a,uint32(cb)+uint32(_consts[41])))
if sp&4==0{bc=aN
goto t
}
gd:kQ=1
kR=kP-kQ
if kQ<kR{aN=aN+2
kP=kR
goto gb
}
bc=eT+eU<<(uint(kO)%32)
t:kS=bc-ca
cc=kS>>1
sq= *_i32(a,uint32(b)+16)
cd=int32(*_i16(a,uint32(b)+12))
if cd<0{goto ge
}
bd=cd>>5
gf:if cc==bd{goto aF
}
if uint32(bd)<=uint32(cc){goto h
}
sr= *_i32(a,uint32(b)+24)
if cd&2!=0{goto gg
}
kT=sr
gh:ss=int32(*_u16(a,uint32(kT+kS)))
if ss==125{goto aF
}
if bd<=cc{goto h
}
ce=b+14
kU=cd
k=cc
cf=bd
gi:st= *_i32(a,uint32(b)+24)
if kU&2!=0{goto gj
}
kV=st
gk:be=k
eV=k<<1+kV
gl:aO=int32(*_u16(a,uint32(eV)))
if uint32(aO)<=47{goto gm
}
if uint32(aO)<58{goto u
}
if aO==69{goto u
}
if aO==8734{goto u
}
if aO!=101{P=be
goto G
}
u:eW=be+1
if base.B2i32(eW<cf)&base.B2i32(uint32(eW)<uint32(cf))!=0{be=eW
eV=eV+2
goto gl
}
P=cf
G:if P==k{goto h
}
if 65536<=P-k{goto gn
}
Fn34480(m,b,k,P,1,c,e)
a=m.M
sC=m.ExcPending
if sC!=0{goto a
}
lb=0
sD= *_i32(a,uint32(e))
if lb<sD{au=lb
goto k
}
lc=int32(*_u16(a,uint32(b)+12))
e2=base.I32_extend16_s(lc)
if lc&17!=0{ci=0
goto aG
}
if e2&2!=0{ci=ce
goto aG
}
sE= *_i32(a,uint32(b)+24)
ci=sE
aG:e3=ci+P<<1
sF= *_i32(a,uint32(b)+16)
if e2<0{goto gp
}
ld=e2>>5
gq:e4=ld-P
if e4<=0{bg=e3
goto v
}
le=1
aP=e3
lf=e4+le
gr:cj=int32(*_u16(a,uint32(aP)))
if 256<=uint32(cj){goto gs
}
sG=int32(*_u8(a,uint32(cj)+uint32(_consts[41])))
if sG&4==0{bg=aP
goto v
}
gt:lg=1
lh=lf-lg
if lg<lh{aP=aP+2
lf=lh
goto gr
}
bg=e3+e4<<(uint(le)%32)
v:li=bg-ci
ck=li>>1
sH= *_i32(a,uint32(b)+16)
e5=int32(*_i16(a,uint32(b)+12))
if e5<0{goto gu
}
e6=e5>>5
gv:if ck==e6{goto h
}
if uint32(e6)<=uint32(ck){goto h
}
sI= *_i32(a,uint32(b)+24)
if e5&2!=0{goto gw
}
lj=sI
gx:e7=int32(*_u16(a,uint32(lj+li)))
if e7==35{goto aH
}
if e7==60{goto aH
}
if e7!=8804{goto h
}
aH:sJ= *_i32(a,uint32(e))
if 0<sJ{goto aI
}
as= *_i32(a,uint32(b)+80)
Q= *_i32(a,uint32(b)+72)
sK= *_i32(a,uint32(Q)+4)
if sK<=as{goto gy
}
fb=as
lo=Q
gz: *_i32(a,uint32(b)+80)=fb+1
sR= *_i32(a,uint32(lo))
fc=sR+fb<<4
*_i64(a,uint32(fc)+8)=1
*_i32(a,uint32(fc)+4)=ck
*_i32(a,uint32(fc))=11
aI:lp=0
at=Fn34473(m,b,ck+1,lp,E+1,2,c,e)
a=m.M
sS=m.ExcPending
if sS!=0{goto a
}
sT= *_i32(a,uint32(e))
if 0<sT{au=lp
goto k
}
sU= *_i32(a,uint32(b)+16)
fd=int32(*_i16(a,uint32(b)+12))
if fd<0{goto gA
}
fe=fd>>5
gB:if fe==at{goto gC
}
if uint32(fe)<=uint32(at){goto aJ
}
sV= *_i32(a,uint32(b)+24)
if fd&2!=0{goto gD
}
lq=sV
gE:sW=int32(*_u16(a,uint32(at<<1+lq)))
if sW!=125{goto aJ
}
if 0<E{goto gF
}
sX= *_i32(a,uint32(b)+72)
sY= *_i32(a,uint32(sX))
sZ= *_i32(a,uint32(sY))
if sZ!=0{goto h
}
au=at
k:m.G0=b9+16
aT=au
bs=kK
goto r
gG:kJ=3
sh= *_i32(a,uint32(b)+72)
si= *_i32(a,uint32(sh))
*_u16(a,uint32(si+n<<4)+10)=uint16(kJ)
if aM!=125{fz=kJ
goto ak
}
goto B
aK:if aM==125{goto B
}
fz=kI
goto ak
gH:kz=5
j=0
r6= *_i32(a,uint32(b)+16)
eR=int32(*_i16(a,uint32(b)+12))
if eR<j{goto gI
}
N=eR>>(uint(kz)%32)
gJ:kA=f+6
if uint32(N)<=uint32(kA){h=j
goto c
}
r7= *_i32(a,uint32(b)+24)
if eR&2!=0{goto gK
}
O=r7
gL:r8=int32(*_u16(a,uint32(O+kA<<1)))
if r8&65503!=79{h=j
goto c
}
kB=f+7
if uint32(N)<=uint32(kB){h=j
goto c
}
r9=int32(*_u16(a,uint32(O+kB<<1)))
if r9&65503!=82{h=j
goto c
}
kC=f+8
if uint32(N)<=uint32(kC){h=j
goto c
}
sa=int32(*_u16(a,uint32(O+kC<<1)))
if sa&65503!=68{h=j
goto c
}
kD=f+9
if uint32(N)<=uint32(kD){h=j
goto c
}
sb=int32(*_u16(a,uint32(O+kD<<1)))
if sb&65503!=73{h=j
goto c
}
kE=f+10
if uint32(N)<=uint32(kE){h=j
goto c
}
sc=int32(*_u16(a,uint32(O+kE<<1)))
if sc&65503!=78{h=j
goto c
}
kF=f+11
if uint32(N)<=uint32(kF){h=j
goto c
}
sd=int32(*_u16(a,uint32(O+kF<<1)))
if sd&65503!=65{h=j
goto c
}
kG=f+12
if uint32(N)<=uint32(kG){h=j
goto c
}
se=int32(*_u16(a,uint32(O+kG<<1)))
h=base.B2i32(se&65503==76)
c:sf= *_i32(a,uint32(b)+72)
sg= *_i32(a,uint32(sf))
if h!=0{goto gM
}
kH=1
gN: *_u16(a,uint32(sg+n<<4)+10)=uint16(kH)
if h==0{goto A
}
kI=kz
goto aK
fG:v=0
rV= *_i32(a,uint32(b)+16)
eQ=int32(*_i16(a,uint32(b)+12))
if eQ<v{goto gO
}
aq=eQ>>5
gP:if uint32(aq)<=uint32(f){w=v
goto d
}
rW= *_i32(a,uint32(b)+24)
if eQ&2!=0{goto gQ
}
ar=rW
gR:rX=int32(*_u16(a,uint32(ar+f<<1)))
if rX&65503!=83{w=v
goto d
}
ku=f+1
if uint32(aq)<=uint32(ku){w=v
goto d
}
rY=int32(*_u16(a,uint32(ar+ku<<1)))
if rY&65503!=69{w=v
goto d
}
kv=f+2
if uint32(aq)<=uint32(kv){w=v
goto d
}
rZ=int32(*_u16(a,uint32(ar+kv<<1)))
if rZ&65503!=76{w=v
goto d
}
kw=f+3
if uint32(aq)<=uint32(kw){w=v
goto d
}
r0=int32(*_u16(a,uint32(ar+kw<<1)))
if r0&65503!=69{w=v
goto d
}
kx=f+4
if uint32(aq)<=uint32(kx){w=v
goto d
}
r1=int32(*_u16(a,uint32(ar+kx<<1)))
if r1&65503!=67{w=v
goto d
}
ky=f+5
if uint32(aq)<=uint32(ky){w=v
goto d
}
r2=int32(*_u16(a,uint32(ar+ky<<1)))
w=base.B2i32(r2&65503==84)
d:if w!=0{goto gH
}
goto fH
fF:q=0
rv= *_i32(a,uint32(b)+16)
eM=int32(*_i16(a,uint32(b)+12))
if eM<q{goto gS
}
ak=eM>>5
gT:if uint32(ak)<=uint32(f){r=q
goto e
}
rw= *_i32(a,uint32(b)+24)
if eM&2!=0{goto gU
}
al=rw
gV:rx=int32(*_u16(a,uint32(al+f<<1)))
if rx&65503!=67{r=q
goto e
}
ke=f+1
if uint32(ak)<=uint32(ke){r=q
goto e
}
ry=int32(*_u16(a,uint32(al+ke<<1)))
if ry&65503!=72{r=q
goto e
}
kf=f+2
if uint32(ak)<=uint32(kf){r=q
goto e
}
rz=int32(*_u16(a,uint32(al+kf<<1)))
if rz&65503!=79{r=q
goto e
}
kg=f+3
if uint32(ak)<=uint32(kg){r=q
goto e
}
rA=int32(*_u16(a,uint32(al+kg<<1)))
if rA&65503!=73{r=q
goto e
}
kh=f+4
if uint32(ak)<=uint32(kh){r=q
goto e
}
rB=int32(*_u16(a,uint32(al+kh<<1)))
if rB&65503!=67{r=q
goto e
}
ki=f+5
if uint32(ak)<=uint32(ki){r=q
goto e
}
rC=int32(*_u16(a,uint32(al+ki<<1)))
r=base.B2i32(rC&65503==69)
e:if r!=0{goto f8
}
s=0
rD= *_i32(a,uint32(b)+16)
eN=int32(*_i16(a,uint32(b)+12))
if eN<s{goto gW
}
am=eN>>5
gX:if uint32(am)<=uint32(f){t=s
goto f
}
rE= *_i32(a,uint32(b)+24)
if eN&2!=0{goto gY
}
an=rE
gZ:rF=int32(*_u16(a,uint32(an+f<<1)))
if rF&65503!=80{t=s
goto f
}
kj=f+1
if uint32(am)<=uint32(kj){t=s
goto f
}
rG=int32(*_u16(a,uint32(an+kj<<1)))
if rG&65503!=76{t=s
goto f
}
kk=f+2
if uint32(am)<=uint32(kk){t=s
goto f
}
rH=int32(*_u16(a,uint32(an+kk<<1)))
if rH&65503!=85{t=s
goto f
}
kl=f+3
if uint32(am)<=uint32(kl){t=s
goto f
}
rI=int32(*_u16(a,uint32(an+kl<<1)))
if rI&65503!=82{t=s
goto f
}
km=f+4
if uint32(am)<=uint32(km){t=s
goto f
}
rJ=int32(*_u16(a,uint32(an+km<<1)))
if rJ&65503!=65{t=s
goto f
}
kn=f+5
if uint32(am)<=uint32(kn){t=s
goto f
}
rK=int32(*_u16(a,uint32(an+kn<<1)))
t=base.B2i32(rK&65503==76)
f:if t!=0{goto gG
}
eO=4
rL= *_i32(a,uint32(b)+72)
rM= *_i32(a,uint32(rL))
u=0
rN= *_i32(a,uint32(b)+16)
eP=int32(*_i16(a,uint32(b)+12))
if eP<u{goto g0
}
ao=eP>>5
g1:if uint32(ao)<=uint32(f){o=u
goto g
}
rO= *_i32(a,uint32(b)+24)
if eP&2!=0{goto g2
}
ap=rO
g3:rP=int32(*_u16(a,uint32(ap+f<<1)))
if rP&65503!=83{o=u
goto g
}
ko=f+1
if uint32(ao)<=uint32(ko){o=u
goto g
}
rQ=int32(*_u16(a,uint32(ap+ko<<1)))
if rQ&65503!=69{o=u
goto g
}
kp=f+2
if uint32(ao)<=uint32(kp){o=u
goto g
}
rR=int32(*_u16(a,uint32(ap+kp<<1)))
if rR&65503!=76{o=u
goto g
}
kq=f+3
if uint32(ao)<=uint32(kq){o=u
goto g
}
rS=int32(*_u16(a,uint32(ap+kq<<1)))
if rS&65503!=69{o=u
goto g
}
kr=f+4
if uint32(ao)<=uint32(kr){o=u
goto g
}
rT=int32(*_u16(a,uint32(ap+kr<<1)))
if rT&65503!=67{o=u
goto g
}
ks=f+5
if uint32(ao)<=uint32(ks){o=u
goto g
}
rU=int32(*_u16(a,uint32(ap+ks<<1)))
o=base.B2i32(rU&65503==84)
g:if o!=0{goto g4
}
kt=1
g5: *_u16(a,uint32(rM+n<<(uint(eO)%32))+10)=uint16(kt)
if o!=0{kI=eO
goto aK
}
goto A
gS:ak=rv
goto gT
gU:al=b+14
goto gV
gW:am=rD
goto gX
gY:an=b+14
goto gZ
g0:ao=rN
goto g1
g2:ap=b+14
goto g3
g4:kt=eO
goto g5
gO:aq=rV
goto gP
gQ:ar=b+14
goto gR
gI:N=r6
goto gJ
gK:O=b+14
goto gL
gM:kH=5
goto gN
w: *_i32(a,uint32(e))=cs
au=0
goto k
aF:lJ=65799
if c==0{cs=lJ
goto w
}
bi=0
*_i32(a,uint32(c)+4)=bi
lK=8
aQ=b+lK
fn=c+lK
tc= *_i32(a,uint32(aQ)+16)
lL=int32(*_u16(a,uint32(aQ)+4))
if lL&2!=0{goto g6
}
lM=tc
g7:td= *_i32(a,uint32(aQ)+8)
lN=base.I32_extend16_s(lL)
if lN<0{goto g8
}
cp=lN>>5
g9:if bi<cp{goto ha
}
fo=cp
hb:lO=lM+fo<<1
if fn==lO{goto H
}
lP=cp-fo
if bi<lP{goto hc
}
fp=lP
hd:if fp<=0{goto H
}
lQ=fp<<1
if lQ==0{goto H
}
base.MemoryCopy(m,fn,lO,lQ)
H: *_i32(a,uint32(b9)+12)=fn
lR=0
*_u16(a,uint32(c)+8)=uint16(lR)
te= *_i32(a,uint32(b)+16)
fq=int32(*_i16(a,uint32(b)+12))
if fq<lR{goto he
}
fr=fq>>5
hf:if 16<=fr{goto hg
}
bj=fr
hh:lV=0
cq=c+40
th= *_i32(a,uint32(aQ)+16)
lW=int32(*_u16(a,uint32(aQ)+4))
if lW&2!=0{goto hi
}
lX=th
hj:ti= *_i32(a,uint32(aQ)+8)
lY=base.I32_extend16_s(lW)
if lY<0{goto hk
}
cr=lY>>5
hl:if lV<cr{goto hm
}
fs=cr
hn:lZ=lX+fs<<1
if cq==lZ{goto I
}
l7=cr-fs
if bj<l7{goto ho
}
l8=l7
hp:l9=0
if l9<=bj{goto hq
}
ft=l9
hr:if ft<=0{goto I
}
ma=ft<<1
if ma==0{goto I
}
base.MemoryCopy(m,cq,lZ,ma)
I: *_i32(a,uint32(b9)+8)=cq
tj=0
*_u16(a,uint32(cq+bj<<1))=uint16(tj)
cs=lJ
goto w
f9:kN=so
goto ga
gc:if uint32((cb-8234)&65535)<65508{bc=aN
goto t
}
if 24<=uint32((cb-8208)&65535){goto gd
}
bc=aN
goto t
ge:bd=sq
goto gf
h:s4=m.G0
cn=s4-16
m.G0=cn
if c!=0{goto hs
}
ht:m.G0=cn+16
cs=65799
goto w
gg:kT=b+14
goto gh
gj:kV=ce
goto gk
gm:kW=aO-43
if 3<uint32(kW){P=be
goto G
}
if kW!=1{goto u
}
P=be
goto G
gn:su=m.G0
cg=su-16
m.G0=cg
if c!=0{goto hu
}
hv:m.G0=cg+16
cs=8
goto w
hu: *_i32(a,uint32(c)+4)=k
if k<16{bf=k
goto aL
}
kX=15
kY=k-kX
sv= *_i32(a,uint32(b)+16)
eX=int32(*_i16(a,uint32(b)+12))
if eX<0{goto hw
}
kZ=eX>>5
hx:if uint32(kZ)<=uint32(kY){bf=kX
goto aL
}
k0=14
sw= *_i32(a,uint32(b)+24)
if eX&2!=0{goto hy
}
k1=sw
hz:sx=int32(*_u16(a,uint32(kY<<1+k1)))
if sx&64512==56320{goto hA
}
k2=15
hB:bf=k2
aL:k3=8
k4=b+k3
eY=c+k3
Fn35542(m,k4,k-bf,bf,eY)
a=m.M
*_i32(a,uint32(cg)+12)=eY
k5=0
*_u16(a,uint32(eY+bf<<1))=uint16(k5)
sy= *_i32(a,uint32(b)+16)
eZ=int32(*_i16(a,uint32(b)+12))
if eZ<k5{goto hC
}
e0=eZ>>5
hD:k6=e0-k
if k6<16{ch=k6
goto aM
}
k7=k+14
if uint32(e0)<=uint32(k7){ch=15
goto aM
}
k8=14
sz= *_i32(a,uint32(b)+24)
if eZ&2!=0{goto hE
}
k9=sz
hF:sA=int32(*_u16(a,uint32(k7<<1+k9)))
if sA&64512==55296{goto hG
}
la=15
hH:ch=la
aM:e1=c+40
Fn35542(m,k4,k,ch,e1)
a=m.M
*_i32(a,uint32(cg)+8)=e1
sB=0
*_u16(a,uint32(e1+ch<<1))=uint16(sB)
goto hv
hw:kZ=sv
goto hx
hy:k1=b+k0
goto hz
hA:k2=k0
goto hB
hC:e0=sy
goto hD
hE:k9=b+k8
goto hF
hG:la=k8
goto hH
gp:ld=sF
goto gq
gs:if uint32((cj-8234)&65535)<65508{bg=aP
goto v
}
if 24<=uint32((cj-8208)&65535){goto gt
}
bg=aP
goto v
gu:e6=sH
goto gv
gw:lj=ce
goto gx
aN: *_i32(a,uint32(e))=7
goto aI
gy:if as<=0{goto aN
}
e8=Fn34278(m,as<<5)
a=m.M
sL=m.ExcPending
if sL!=0{goto a
}
if e8==0{goto aN
}
lk= *_i32(a,uint32(Q))
ll= *_i32(a,uint32(Q)+4)
if as<ll{goto hI
}
e9=ll
hJ:fa=as<<1
if e9<fa{goto hK
}
lm=fa
hL:ln=lm<<4
if ln!=0{goto hM
}
hN:sM=int32(*_u8(a,uint32(Q)+8))
if sM!=0{goto hO
}
hP:sO=1
*_u8(a,uint32(Q)+8)=uint8(sO)
*_i32(a,uint32(Q)+4)=fa
*_i32(a,uint32(Q))=e8
sP= *_i32(a,uint32(b)+72)
sQ= *_i32(a,uint32(b)+80)
fb=sQ
lo=sP
goto gz
hI:e9=as
goto hJ
hK:lm=e9
goto hL
hM:base.MemoryCopy(m,e8,lk,ln)
goto hN
hO:Fn34280(m,lk)
a=m.M
sN=m.ExcPending
if sN!=0{goto a
}
goto hP
gA:fe=sU
goto gB
gC:au=at
goto k
aJ:lr=at+1
ls=int32(*_u16(a,uint32(b)+12))
ff=base.I32_extend16_s(ls)
if ls&17!=0{cl=0
goto aO
}
if ff&2!=0{cl=b+14
goto aO
}
s0= *_i32(a,uint32(b)+24)
cl=s0
aO:s1= *_i32(a,uint32(b)+16)
if ff<0{goto hQ
}
lt=ff>>5
hR:s2=Fn34581(m,cl+lr<<1,lt-lr)
a=m.M
fg=(s2-cl)>>1
s3= *_i32(a,uint32(b)+16)
fh=int32(*_i16(a,uint32(b)+12))
if fh<0{goto hS
}
cm=fh>>5
hT:if base.B2i32(fg<cm)&base.B2i32(uint32(fg)<uint32(cm))!=0{kU=fh
k=fg
cf=cm
goto gi
}
goto h
gD:lq=ce
goto gE
gF:au=at
goto k
hQ:lt=s1
goto hR
hS:cm=s3
goto hT
hs: *_i32(a,uint32(c)+4)=z
if z<16{bh=z
goto aP
}
lu=15
lv=z-lu
s5= *_i32(a,uint32(b)+16)
fi=int32(*_i16(a,uint32(b)+12))
if fi<0{goto hU
}
lw=fi>>5
hV:if uint32(lw)<=uint32(lv){bh=lu
goto aP
}
lx=14
s6= *_i32(a,uint32(b)+24)
if fi&2!=0{goto hW
}
ly=s6
hX:s7=int32(*_u16(a,uint32(lv<<1+ly)))
if s7&64512==56320{goto hY
}
lz=15
hZ:bh=lz
aP:lA=8
lB=b+lA
fj=c+lA
Fn35542(m,lB,z-bh,bh,fj)
a=m.M
*_i32(a,uint32(cn)+12)=fj
lC=0
*_u16(a,uint32(fj+bh<<1))=uint16(lC)
s8= *_i32(a,uint32(b)+16)
fk=int32(*_i16(a,uint32(b)+12))
if fk<lC{goto h0
}
fl=fk>>5
h1:lD=fl-z
if lD<16{co=lD
goto aQ
}
lE=15
lF=y+lE
if uint32(fl)<=uint32(lF){co=lE
goto aQ
}
lG=14
s9= *_i32(a,uint32(b)+24)
if fk&2!=0{goto h2
}
lH=s9
h3:ta=int32(*_u16(a,uint32(lF<<1+lH)))
if ta&64512==55296{goto h4
}
lI=15
h5:co=lI
aQ:fm=c+40
Fn35542(m,lB,z,co,fm)
a=m.M
*_i32(a,uint32(cn)+8)=fm
tb=0
*_u16(a,uint32(fm+co<<1))=uint16(tb)
goto ht
hU:lw=s5
goto hV
hW:ly=b+lx
goto hX
hY:lz=lx
goto hZ
h0:fl=s8
goto h1
h2:lH=b+lG
goto h3
h4:lI=lG
goto h5
g6:lM=b+14
goto g7
g8:cp=td
goto g9
ha:fo=bi
goto hb
hc:fp=bi
goto hd
he:fr=te
goto hf
hg:lS=14
tf= *_i32(a,uint32(b)+24)
if fq&2!=0{goto h6
}
lT=tf
h7:tg=int32(*_u16(a,uint32(lT)+28))
if tg&64512==55296{goto h8
}
lU=15
h9:bj=lU
goto hh
h6:lT=b+lS
goto h7
h8:lU=lS
goto h9
hi:lX=b+14
goto hj
hk:cr=ti
goto hl
hm:fs=lV
goto hn
ho:l8=bj
goto hp
hq:ft=l8
goto hr
dc: *_i32(a,uint32(c)+4)=d
if d<16{bk=d
goto aR
}
mb=15
mc=d-mb
tl= *_i32(a,uint32(b)+16)
fu=int32(*_i16(a,uint32(b)+12))
if fu<0{goto ia
}
md=fu>>5
ib:if uint32(md)<=uint32(mc){bk=mb
goto aR
}
me=14
tm= *_i32(a,uint32(b)+24)
if fu&2!=0{goto ic
}
mf=tm
id:tn=int32(*_u16(a,uint32(mc<<1+mf)))
if tn&64512==56320{goto ie
}
mg=15
ig:bk=mg
aR:mh=8
mi=b+mh
fv=c+mh
Fn35542(m,mi,d-bk,bk,fv)
a=m.M
*_i32(a,uint32(ct)+12)=fv
mj=0
*_u16(a,uint32(fv+bk<<1))=uint16(mj)
to= *_i32(a,uint32(b)+16)
fw=int32(*_i16(a,uint32(b)+12))
if fw<mj{goto ih
}
fx=fw>>5
ii:mk=fx-d
if mk<16{cu=mk
goto aS
}
ml=d+14
if uint32(fx)<=uint32(ml){cu=15
goto aS
}
mm=14
tp= *_i32(a,uint32(b)+24)
if fw&2!=0{goto ij
}
mn=tp
ik:tq=int32(*_u16(a,uint32(ml<<1+mn)))
if tq&64512==55296{goto il
}
mo=15
im:cu=mo
aS:fy=c+40
Fn35542(m,mi,d,cu,fy)
a=m.M
*_i32(a,uint32(ct)+8)=fy
tr=0
*_u16(a,uint32(fy+cu<<1))=uint16(tr)
goto dd
ia:md=tl
goto ib
ic:mf=b+me
goto id
ie:mg=me
goto ig
ih:fx=to
goto ii
ij:mn=b+mm
goto ik
il:mo=mm
goto im
c5:aT=y
bs=1
goto r
aT: *_i32(a,uint32(e))=7
br=B
goto s
c6:fB=mq
goto c7
c8:B=g
av=mq
ms=tx
R=fA
mt=mr
mu=fB
aw=cw
in:aR=B+1
if uint32(mu)<=uint32(B){ay=aR
az=av
aS=R
aA=aw
goto l
}
ty= *_i32(a,uint32(b)+24)
if aw&2!=0{goto io
}
mv=ty
ip:mw=int32(*_u16(a,uint32(B<<1+mv)))
switch mw-123{case 0:goto iq
case 1:ay=aR
az=av
aS=R
aA=aw
goto l
case 2:goto ir
default:}
if mw!=39{ay=aR
az=av
aS=R
aA=aw
goto l
}
mx=39
if-1<=B{goto is
}
bl=0
it:if ms&1!=0{goto iu
}
my=mt
iv:fC=my-bl
tz= *_i32(a,uint32(A)+16)
mz=int32(*_u16(a,uint32(A)+4))
if mz&2!=0{goto iw
}
fD=tz
ix:tA= *_i32(a,uint32(A)+8)
mA=base.I32_extend16_s(mz)
if mA<0{goto iy
}
cx=mA>>5
iz:if bl<cx{goto iA
}
mB=cx
iB:mC=0
if mC<=bl{goto iC
}
fE=mC
iD:mD=0
tB=m.G0
fF=tB-16
m.G0=fF
*_u16(a,uint32(fF)+14)=uint16(mx)
mE=cx-fE
if fC<mE{goto iE
}
mF=mE
iF:mG=0
if mG<=fC{goto iG
}
fG=mG
iH:if fG<=0{cz=mD
goto aU
}
mH=fG<<1
cy=fD+fE<<1
iI:tC=int32(*_u16(a,uint32(cy)))
if mx==tC{goto iJ
}
mI=2
mJ=mH-mI
if mJ!=0{mH=mJ
cy=cy+mI
goto iI
}
cz=mD
aU:m.G0=fF+16
if cz!=0{goto iK
}
fH= -1
iL:if 0<=fH{goto iM
}
tD=m.G0
cA=tD-16
m.G0=cA
if c!=0{goto iN
}
iO:m.G0=cA+16
*_i32(a,uint32(e))=65799
goto aj
l:fW=base.I32_extend16_s(aA)
nl=fW>>5
t4=base.B2i32(fW<0)
if fW<0{goto iP
}
fX=nl
iQ:if ay<fX{B=ay
av=az
ms=t4
R=aS
mt=nl
mu=fX
aw=aA
goto in
}
goto c9
iM:t2= *_i32(a,uint32(b)+16)
t3=int32(*_u16(a,uint32(b)+12))
ay=fH+1
az=t2
aS=R
aA=t3
goto l
ir:if 0<R{goto iR
}
mZ=B-g
if 65536<=mZ{goto iS
}
tT= *_i32(a,uint32(e))
if 0<tT{br=B
goto s
}
ax= *_i32(a,uint32(b)+80)
S= *_i32(a,uint32(b)+72)
tU= *_i32(a,uint32(S)+4)
if tU<=ax{goto iT
}
fV=ax
nj=S
iU: *_i32(a,uint32(b)+80)=fV+1
t1= *_i32(a,uint32(nj))
bo=t1+fV<<4
nk=0
*_i32(a,uint32(bo)+12)=nk
*_u16(a,uint32(bo)+10)=uint16(nk)
*_u16(a,uint32(bo)+8)=uint16(mZ)
*_i32(a,uint32(bo)+4)=g
*_i32(a,uint32(bo))=10
br=B
goto s
iq:ay=aR
az=av
aS=R+1
aA=aw
goto l
io:mv=b+14
goto ip
is:bl=aR
goto it
iu:my=av
goto iv
iw:fD=b+14
goto ix
iy:cx=tA
goto iz
iA:mB=bl
goto iB
iC:fE=mB
goto iD
iE:mF=fC
goto iF
iG:fG=mF
goto iH
iJ:cz=cy
goto aU
iK:fH=(cz-fD)>>1
goto iL
iN: *_i32(a,uint32(c)+4)=g
if g<16{bm=g
goto aV
}
mK=15
mL=g-mK
tE= *_i32(a,uint32(b)+16)
fI=int32(*_i16(a,uint32(b)+12))
if fI<0{goto iV
}
mM=fI>>5
iW:if uint32(mM)<=uint32(mL){bm=mK
goto aV
}
mN=14
tF= *_i32(a,uint32(b)+24)
if fI&2!=0{goto iX
}
mO=tF
iY:tG=int32(*_u16(a,uint32(mL<<1+mO)))
if tG&64512==56320{goto iZ
}
mP=15
i0:bm=mP
aV:mQ=8
mR=b+mQ
fJ=c+mQ
Fn35542(m,mR,g-bm,bm,fJ)
a=m.M
*_i32(a,uint32(cA)+12)=fJ
mS=0
*_u16(a,uint32(fJ+bm<<1))=uint16(mS)
tH= *_i32(a,uint32(b)+16)
fK=int32(*_i16(a,uint32(b)+12))
if fK<mS{goto i1
}
fL=fK>>5
i2:mT=fL-g
if mT<16{cB=mT
goto aW
}
mU=15
mV=y+mU
if uint32(fL)<=uint32(mV){cB=mU
goto aW
}
mW=14
tI= *_i32(a,uint32(b)+24)
if fK&2!=0{goto i3
}
mX=tI
i4:tJ=int32(*_u16(a,uint32(mV<<1+mX)))
if tJ&64512==55296{goto i5
}
mY=15
i6:cB=mY
aW:fM=c+40
Fn35542(m,mR,g,cB,fM)
a=m.M
*_i32(a,uint32(cA)+8)=fM
tK=0
*_u16(a,uint32(fM+cB<<1))=uint16(tK)
goto iO
iV:mM=tE
goto iW
iX:mO=b+mN
goto iY
iZ:mP=mN
goto i0
i1:fL=tH
goto i2
i3:mX=b+mW
goto i4
i5:mY=mW
goto i6
iR:ay=aR
az=av
aS=R-1
aA=aw
goto l
iS:tL=m.G0
cC=tL-16
m.G0=cC
if c!=0{goto i7
}
i8:m.G0=cC+16
*_i32(a,uint32(e))=8
goto aj
i7: *_i32(a,uint32(c)+4)=g
if g<16{bn=g
goto aX
}
m0=15
m1=g-m0
tM= *_i32(a,uint32(b)+16)
fN=int32(*_i16(a,uint32(b)+12))
if fN<0{goto i9
}
m2=fN>>5
ja:if uint32(m2)<=uint32(m1){bn=m0
goto aX
}
m3=14
tN= *_i32(a,uint32(b)+24)
if fN&2!=0{goto jb
}
m4=tN
jc:tO=int32(*_u16(a,uint32(m1<<1+m4)))
if tO&64512==56320{goto jd
}
m5=15
je:bn=m5
aX:m6=8
m7=b+m6
fO=c+m6
Fn35542(m,m7,g-bn,bn,fO)
a=m.M
*_i32(a,uint32(cC)+12)=fO
m8=0
*_u16(a,uint32(fO+bn<<1))=uint16(m8)
tP= *_i32(a,uint32(b)+16)
fP=int32(*_i16(a,uint32(b)+12))
if fP<m8{goto jf
}
fQ=fP>>5
jg:m9=fQ-g
if m9<16{cD=m9
goto aY
}
na=15
nb=y+na
if uint32(fQ)<=uint32(nb){cD=na
goto aY
}
nc=14
tQ= *_i32(a,uint32(b)+24)
if fP&2!=0{goto jh
}
nd=tQ
ji:tR=int32(*_u16(a,uint32(nb<<1+nd)))
if tR&64512==55296{goto jj
}
ne=15
jk:cD=ne
aY:fR=c+40
Fn35542(m,m7,g,cD,fR)
a=m.M
*_i32(a,uint32(cC)+8)=fR
tS=0
*_u16(a,uint32(fR+cD<<1))=uint16(tS)
goto i8
i9:m2=tM
goto ja
jb:m4=b+m3
goto jc
jd:m5=m3
goto je
jf:fQ=tP
goto jg
jh:nd=b+nc
goto ji
jj:ne=nc
goto jk
iT:if ax<=0{goto aT
}
fS=Fn34278(m,ax<<5)
a=m.M
tV=m.ExcPending
if tV!=0{goto a
}
if fS==0{goto aT
}
nf= *_i32(a,uint32(S))
ng= *_i32(a,uint32(S)+4)
if ax<ng{goto jl
}
fT=ng
jm:fU=ax<<1
if fT<fU{goto jn
}
nh=fU
jo:ni=nh<<4
if ni!=0{goto jp
}
jq:tW=int32(*_u8(a,uint32(S)+8))
if tW!=0{goto jr
}
js:tY=1
*_u8(a,uint32(S)+8)=uint8(tY)
*_i32(a,uint32(S)+4)=fU
*_i32(a,uint32(S))=fS
tZ= *_i32(a,uint32(b)+80)
t0= *_i32(a,uint32(b)+72)
fV=tZ
nj=t0
goto iU
jl:fT=ax
goto jm
jn:nh=fT
goto jo
jp:base.MemoryCopy(m,fS,nf,ni)
goto jq
jr:Fn34280(m,nf)
a=m.M
tX=m.ExcPending
if tX!=0{goto a
}
goto js
iP:fX=az
goto iQ
da:bp=0
*_i32(a,uint32(c)+4)=bp
fY=c+8
t5= *_i32(a,uint32(A)+16)
nm=int32(*_u16(a,uint32(A)+4))
if nm&2!=0{goto jt
}
nn=t5
ju:t6= *_i32(a,uint32(A)+8)
no=base.I32_extend16_s(nm)
if no<0{goto jv
}
cE=no>>5
jw:if bp<cE{goto jx
}
fZ=cE
jy:np=nn+fZ<<1
if fY==np{goto J
}
nq=cE-fZ
if bp<nq{goto jz
}
f0=nq
jA:if f0<=0{goto J
}
nr=f0<<1
if nr==0{goto J
}
base.MemoryCopy(m,fY,np,nr)
J: *_i32(a,uint32(cv)+12)=fY
ns=0
*_u16(a,uint32(c)+8)=uint16(ns)
t7= *_i32(a,uint32(b)+16)
f1=int32(*_i16(a,uint32(b)+12))
if f1<ns{goto jB
}
f2=f1>>5
jC:if 16<=f2{goto jD
}
bq=f2
jE:nw=0
cF=c+40
ua= *_i32(a,uint32(A)+16)
nx=int32(*_u16(a,uint32(A)+4))
if nx&2!=0{goto jF
}
ny=ua
jG:ub= *_i32(a,uint32(A)+8)
nz=base.I32_extend16_s(nx)
if nz<0{goto jH
}
cG=nz>>5
jI:if nw<cG{goto jJ
}
f3=cG
jK:nA=ny+f3<<1
if cF==nA{goto K
}
nB=cG-f3
if bq<nB{goto jL
}
nC=nB
jM:nD=0
if nD<=bq{goto jN
}
f4=nD
jO:if f4<=0{goto K
}
nE=f4<<1
if nE==0{goto K
}
base.MemoryCopy(m,cF,nA,nE)
K: *_i32(a,uint32(cv)+8)=cF
uc=0
*_u16(a,uint32(cF+bq<<1))=uint16(uc)
goto db
jt:nn=b+14
goto ju
jv:cE=t6
goto jw
jx:fZ=bp
goto jy
jz:f0=bp
goto jA
jB:f2=t7
goto jC
jD:nt=14
t8= *_i32(a,uint32(b)+24)
if f1&2!=0{goto jP
}
nu=t8
jQ:t9=int32(*_u16(a,uint32(nu)+28))
if t9&64512==55296{goto jR
}
nv=15
jS:bq=nv
goto jE
jP:nu=b+nt
goto jQ
jR:nv=nt
goto jS
jF:ny=b+14
goto jG
jH:cG=ub
goto jI
jJ:f3=nw
goto jK
jL:nC=bq
goto jM
jN:f4=nC
goto jO
aZ: *_i32(a,uint32(e))=7
goto ai
c4:ue= *_i32(a,uint32(T)+4)
if ue<=U{goto jT
}
nK=nF
f8=U
jU:nL=1
*_i32(a,uint32(b)+80)=f8+nL
bt=nK+f8<<4
*_i32(a,uint32(bt)+12)=0
*_u16(a,uint32(bt)+10)=uint16(bs)
*_u16(a,uint32(bt)+8)=uint16(nL)
*_i32(a,uint32(bt)+4)=aT
*_i32(a,uint32(bt))=6
goto ai
jT:if U<=0{goto aZ
}
f5=Fn34278(m,U<<5)
a=m.M
uf=m.ExcPending
if uf!=0{goto a
}
if f5==0{goto aZ
}
nG= *_i32(a,uint32(T))
nH= *_i32(a,uint32(T)+4)
if U<nH{goto jV
}
f6=nH
jW:f7=U<<1
if f6<f7{goto jX
}
nI=f7
jY:nJ=nI<<4
if nJ!=0{goto jZ
}
j0:ug=int32(*_u8(a,uint32(T)+8))
if ug!=0{goto j1
}
j2: *_i32(a,uint32(T))=f5
ui=1
*_u8(a,uint32(T)+8)=uint8(ui)
*_i32(a,uint32(T)+4)=f7
uj= *_i32(a,uint32(b)+80)
uk= *_i32(a,uint32(b)+72)
ul= *_i32(a,uint32(uk))
nK=ul
f8=uj
goto jU
jV:f6=U
goto jW
jX:nI=f6
goto jY
jZ:base.MemoryCopy(m,f5,nG,nJ)
goto j0
j1:Fn34280(m,nG)
a=m.M
uh=m.ExcPending
if uh!=0{goto a
}
goto j2
bC:if base.B2i32(aW==2)&base.B2i32(aF==124)==0{by=x
goto n
}
goto bD
bE:if W<=0{goto U
}
f9=Fn34278(m,W<<5)
a=m.M
un=m.ExcPending
if un!=0{goto a
}
if f9==0{goto U
}
nO= *_i32(a,uint32(V))
nP= *_i32(a,uint32(V)+4)
if W<nP{goto j3
}
ga=nP
j4:gb=W<<1
if ga<gb{goto j5
}
nQ=gb
j6:nR=nQ<<4
if nR!=0{goto j7
}
j8:uo=int32(*_u8(a,uint32(V)+8))
if uo!=0{goto j9
}
ka: *_i32(a,uint32(V))=f9
uq=1
*_u8(a,uint32(V)+8)=uint8(uq)
*_i32(a,uint32(V)+4)=gb
ur= *_i32(a,uint32(b)+72)
us= *_i32(a,uint32(ur))
ut= *_i32(a,uint32(b)+80)
gc=ut
nS=us
goto bF
j3:ga=W
goto j4
j5:nQ=ga
goto j6
j7:base.MemoryCopy(m,f9,nO,nR)
goto j8
j9:Fn34280(m,nO)
a=m.M
up=m.ExcPending
if up!=0{goto a
}
goto ka
bn:nU= *_i32(a,uint32(b)+72)
ux= *_i32(a,uint32(nU))
aa=nU
gH=ux
goto N
bo: *_i32(a,uint32(c)+4)=cH
nX=8
nY=b+nX
gd=0
ge=c+nX
Fn35542(m,nY,gd,cH,ge)
a=m.M
*_i32(a,uint32(cI)+12)=ge
*_u16(a,uint32(ge))=uint16(gd)
uA= *_i32(a,uint32(b)+16)
gf=int32(*_i16(a,uint32(b)+12))
if gf<gd{goto kb
}
gg=gf>>5
kc:nZ=gg-cH
if nZ<16{cJ=nZ
goto a0
}
if uint32(gg)<=14{cJ=15
goto a0
}
n0=14
uB= *_i32(a,uint32(b)+24)
if gf&2!=0{goto kd
}
n1=uB
ke:uC=int32(*_u16(a,uint32(28+n1)))
if uC&64512==55296{goto kf
}
n2=15
kg:cJ=n2
a0:gh=c+40
Fn35542(m,nY,cH,cJ,gh)
a=m.M
*_i32(a,uint32(cI)+8)=gh
uD=0
*_u16(a,uint32(gh+cJ<<1))=uint16(uD)
goto bp
kb:gg=uA
goto kc
kd:n1=b+n0
goto ke
kf:n2=n0
goto kg
a1:bv=aB
gi=1
goto R
a2: *_i32(a,uint32(e))=7
vf=1
*_u8(a,uint32(b)+98)=uint8(vf)
aU=cP
goto j
a3: *_i32(a,uint32(e))=7
ac=0
goto i
bw:cK=int32(*_i16(a,uint32(b)+12))
n4=39
if bv<= -2{goto kh
}
n5=bv+1
n6= *_i32(a,uint32(b)+16)
n7=cK>>5
if cK<0{goto ki
}
gj=n7
kj:if n5<gj{goto kk
}
n8=gj
kl:n9=n7
oa=n6
bw=n8
km:if cK<0{goto kn
}
ob=n9
ko:gk=ob-bw
uF= *_i32(a,uint32(bB)+16)
oc=int32(*_u16(a,uint32(bB)+4))
if oc&2!=0{goto kp
}
gl=uF
kq:uG= *_i32(a,uint32(bB)+8)
od=base.I32_extend16_s(oc)
if od<0{goto kr
}
cL=od>>5
ks:if bw<cL{goto kt
}
oe=cL
ku:of=0
if of<=bw{goto kv
}
gm=of
kw:og=0
uH=m.G0
gn=uH-16
m.G0=gn
*_u16(a,uint32(gn)+14)=uint16(n4)
oh=cL-gm
if gk<oh{goto kx
}
oi=oh
ky:oj=0
if oj<=gk{goto kz
}
gp=oj
kA:if gp<=0{cN=og
goto a4
}
ok=gp<<1
cM=gl+gm<<1
kB:uI=int32(*_u16(a,uint32(cM)))
if n4==uI{goto kC
}
ol=2
om=ok-ol
if om!=0{ok=om
cM=cM+ol
goto kB
}
cN=og
a4:m.G0=gn+16
if cN!=0{goto kD
}
cO= -1
kE:if 0<=cO{goto kF
}
u4= *_i32(a,uint32(b)+16)
oA=int32(*_i16(a,uint32(b)+12))
if oA<0{goto kG
}
cP=oA>>5
kH:u5= *_i32(a,uint32(e))
if u5<=0{goto kI
}
kJ:ve=1
*_u8(a,uint32(b)+98)=uint8(ve)
aU=cP
goto j
kh:uE= *_i32(a,uint32(b)+16)
n9=cK>>5
oa=uE
bw=0
goto km
ki:gj=n6
goto kj
kk:n8=n5
goto kl
kn:ob=oa
goto ko
kp:gl=bB+6
goto kq
kr:cL=uG
goto ks
kt:oe=bw
goto ku
kv:gm=oe
goto kw
kx:oi=gk
goto ky
kz:gp=oi
goto kA
kC:cN=cM
goto a4
kD:cO=(cN-gl)>>1
goto kE
kF:aB=cO+1
uJ= *_i32(a,uint32(b)+16)
gq=int32(*_i16(a,uint32(b)+12))
if gq<0{goto kK
}
on=gq>>5
kL:if uint32(on)<=uint32(aB){goto a5
}
uK= *_i32(a,uint32(b)+24)
if gq&2!=0{goto kM
}
oo=uK
kN:uL=int32(*_u16(a,uint32(aB<<1+oo)))
if uL!=39{goto a5
}
uM= *_i32(a,uint32(e))
if 0<uM{gG=aB
goto S
}
aC= *_i32(a,uint32(b)+80)
X= *_i32(a,uint32(b)+72)
uN= *_i32(a,uint32(X)+4)
if uN<=aC{goto kO
}
gu=aC
ot=X
kP: *_i32(a,uint32(b)+80)=gu+1
uU= *_i32(a,uint32(ot))
gv=uU+gu<<4
*_i64(a,uint32(gv)+8)=1
*_i32(a,uint32(gv)+4)=aB
*_i32(a,uint32(gv))=2
gG=aB
goto S
a5:ou=0
uV= *_i32(a,uint32(e))
if ou<uV{bz=ou
goto m
}
aD= *_i32(a,uint32(b)+80)
Y= *_i32(a,uint32(b)+72)
uW= *_i32(a,uint32(Y)+4)
if uW<=aD{goto kQ
}
gz=aD
oz=Y
kR: *_i32(a,uint32(b)+80)=gz+1
u3= *_i32(a,uint32(oz))
gA=u3+gz<<4
*_i64(a,uint32(gA)+8)=1
*_i32(a,uint32(gA)+4)=cO
*_i32(a,uint32(gA))=2
by=aB
goto n
kK:on=uJ
goto kL
kM:oo=gU
goto kN
kO:if aC<=0{goto a1
}
gr=Fn34278(m,aC<<5)
a=m.M
uO=m.ExcPending
if uO!=0{goto a
}
if gr==0{goto a1
}
op= *_i32(a,uint32(X))
oq= *_i32(a,uint32(X)+4)
if aC<oq{goto kS
}
gs=oq
kT:gt=aC<<1
if gs<gt{goto kU
}
or=gt
kV:os=or<<4
if os!=0{goto kW
}
kX:uP=int32(*_u8(a,uint32(X)+8))
if uP!=0{goto kY
}
kZ:uR=1
*_u8(a,uint32(X)+8)=uint8(uR)
*_i32(a,uint32(X)+4)=gt
*_i32(a,uint32(X))=gr
uS= *_i32(a,uint32(b)+72)
uT= *_i32(a,uint32(b)+80)
gu=uT
ot=uS
goto kP
kS:gs=aC
goto kT
kU:or=gs
goto kV
kW:base.MemoryCopy(m,gr,op,os)
goto kX
kY:Fn34280(m,op)
a=m.M
uQ=m.ExcPending
if uQ!=0{goto a
}
goto kZ
kQ:if aD<=0{goto a3
}
gw=Fn34278(m,aD<<5)
a=m.M
uX=m.ExcPending
if uX!=0{goto a
}
if gw==0{goto a3
}
ov= *_i32(a,uint32(Y))
ow= *_i32(a,uint32(Y)+4)
if aD<ow{goto k0
}
gx=ow
k1:gy=aD<<1
if gx<gy{goto k2
}
ox=gy
k3:oy=ox<<4
if oy!=0{goto k4
}
k5:uY=int32(*_u8(a,uint32(Y)+8))
if uY!=0{goto k6
}
k7:u0=1
*_u8(a,uint32(Y)+8)=uint8(u0)
*_i32(a,uint32(Y)+4)=gy
*_i32(a,uint32(Y))=gw
u1= *_i32(a,uint32(b)+72)
u2= *_i32(a,uint32(b)+80)
gz=u2
oz=u1
goto kR
k0:gx=aD
goto k1
k2:ox=gx
goto k3
k4:base.MemoryCopy(m,gw,ov,oy)
goto k5
k6:Fn34280(m,ov)
a=m.M
uZ=m.ExcPending
if uZ!=0{goto a
}
goto k7
kG:cP=u4
goto kH
kI:aE= *_i32(a,uint32(b)+80)
Z= *_i32(a,uint32(b)+72)
u6= *_i32(a,uint32(Z)+4)
if u6<=aE{goto k8
}
gE=aE
oF=Z
k9: *_i32(a,uint32(b)+80)=gE+1
vd= *_i32(a,uint32(oF))
gF=vd+gE<<4
*_i64(a,uint32(gF)+8)=2555904
*_i32(a,uint32(gF)+4)=cP
*_i32(a,uint32(gF))=3
goto kJ
k8:if aE<=0{goto a2
}
gB=Fn34278(m,aE<<5)
a=m.M
u7=m.ExcPending
if u7!=0{goto a
}
if gB==0{goto a2
}
oB= *_i32(a,uint32(Z))
oC= *_i32(a,uint32(Z)+4)
if aE<oC{goto la
}
gC=oC
lb:gD=aE<<1
if gC<gD{goto lc
}
oD=gD
ld:oE=oD<<4
if oE!=0{goto le
}
lf:u8=int32(*_u8(a,uint32(Z)+8))
if u8!=0{goto lg
}
lh:va=1
*_u8(a,uint32(Z)+8)=uint8(va)
*_i32(a,uint32(Z)+4)=gD
*_i32(a,uint32(Z))=gB
vb= *_i32(a,uint32(b)+72)
vc= *_i32(a,uint32(b)+80)
gE=vc
oF=vb
goto k9
la:gC=aE
goto lb
lc:oD=gC
goto ld
le:base.MemoryCopy(m,gB,oB,oE)
goto lf
lg:Fn34280(m,oB)
a=m.M
u9=m.ExcPending
if u9!=0{goto a
}
goto lh
a6: *_i32(a,uint32(e))=7
goto bv
bt:if ab<=0{goto a6
}
gI=Fn34278(m,ab<<5)
a=m.M
vh=m.ExcPending
if vh!=0{goto a
}
if gI==0{goto a6
}
oG= *_i32(a,uint32(aa))
oH= *_i32(a,uint32(aa)+4)
if ab<oH{goto li
}
gJ=oH
lj:gK=ab<<1
if gJ<gK{goto lk
}
oI=gK
ll:oJ=oI<<4
if oJ!=0{goto lm
}
ln:vi=int32(*_u8(a,uint32(aa)+8))
if vi!=0{goto lo
}
lp: *_i32(a,uint32(aa))=gI
vk=1
*_u8(a,uint32(aa)+8)=uint8(vk)
*_i32(a,uint32(aa)+4)=gK
vl= *_i32(a,uint32(b)+72)
vm= *_i32(a,uint32(vl))
vn= *_i32(a,uint32(b)+80)
gL=vn
oK=vm
goto bu
li:gJ=ab
goto lj
lk:oI=gJ
goto ll
lm:base.MemoryCopy(m,gI,oG,oJ)
goto ln
lo:Fn34280(m,oG)
a=m.M
vj=m.ExcPending
if vj!=0{goto a
}
goto lp
br:oN=i
goto bs
}
func Fn34482(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var U,eb,V,ec,bC,d,f,W,av,z,bD,aw,ed,X,ax,ee int32
var bE,ay,bF,o,bG,Y,ef,bH,bI,A,eg,p,e,Z,b,bJ int32
var eh,ei,bK,ej,ek,el,em,en,bL,bM,eo,q,az,B,r,bN int32
var aA,g,aB,ep,k,h,eq,aC,er,bO,bP,aD,aE,bQ,bR,es int32
var et,eu,ev,ew,aF,bS,ex,C,bT,ey,ez,aa,aG,aH,bU,ab int32
var bV,i,eA,eB,eC,aI,bW,bX,aJ,D,s,eD,bY,bZ,t,b0 int32
var eE,aK,ac,b1,b2,aL,b3,E,eF,b4,eG,aM,aN,b5,b6,aO int32
var b7,aP,b8,b9,ca,cb,cc,F,cd,ce,aQ,eH,ad,aR,eI,cf int32
var aS,cg,u,ch,ae,eJ,ci,cj,G,ck,c,eK,aT,v,eL,cl int32
var aU,H,w,cm,aV,l,eM,af,cn,co,eN,aW,cp,cq,eO,cr int32
var eP,cs,I,ct,cu,aX,cv,eQ,aY,aZ,cw,cx,cy,eR,cz,eS int32
var cA,ag,a0,eT,cB,eU,eV,eW,n,j,eX,a1,eY,cC,cD,a2 int32
var a3,cE,cF,eZ,e0,e1,e2,e3,a4,cG,e4,J,cH,e5,cI,ah int32
var cJ,e6,a5,ai,cK,cL,a6,cM,cN,cO,K,e7,cP,e8,a7,a8 int32
var cQ,cR,a9,cS,ba,cT,cU,cV,cW,cX,L,cY,aj,bb,cZ,e9 int32
var c0,bc,fa,ak,bd,fb,c1,be,c2,x,c3,al,fc,c4,c5,N int32
var c6,c7,fd,bf,c8,fe,c9,ff,fg,am,da,db,fh,bg,dc,dd int32
var fi,de,fj,df,O,dg,dh,bh,di,fk,bi,bj,dj,dk,dl,fl int32
var dm,fm,dn,an,bk,fn,do,fo,fp,dp,fq,fr,ao,dq,dr,fs int32
var bl,ds,dt,ft,du,fu,dv,P,dw,dx,bm,dy,fv,bn,bo,dz int32
var dA,dB,fw,dC,fx,dD,ap,bp,fy,fz,aq,dE,dF,fA,bq,dG int32
var dH,fB,dI,fC,dJ,Q,dK,dL,br,dM,fD,bs,bt,dN,dO,dP int32
var fE,dQ,fF,dR,ar,bu,fG,dS,R,bv,fH,dT,dU,fI,dV,as int32
var bw,dW,dX,bx,dY,dZ,fJ,by,bz,fK,d0,fL,d1,S,d2,at int32
var fM,d3,d4,fN,d5,au,bA,d6,d7,d8,d9,bB,ea,fO,T,y int32
_=eh
U=0
eb=m.G0
V=eb-16
m.G0=V
ec= *_i32(a,uint32(l5))
if U<ec{y=U
goto c
}
bC=3
d=l0+8
f=l0+14
W=l2
av=U
z=U
p:bD=int32(*_u16(a,uint32(l0)+12))
aw=base.I32_extend16_s(bD)
if bD&17!=0{X=0
goto q
}
if aw&2!=0{X=f
goto q
}
ed= *_i32(a,uint32(l0)+24)
X=ed
q:ax=X+W<<1
ee= *_i32(a,uint32(l0)+16)
if aw<0{goto O
}
bE=aw>>5
P:ay=bE-W
if ay<=0{A=ax
goto d
}
bF=1
o=ax
bG=ay+bF
Q:Y=int32(*_u16(a,uint32(o)))
if 256<=uint32(Y){goto R
}
ef=int32(*_u8(a,uint32(Y)+uint32(_consts[41])))
if ef&4==0{A=o
goto d
}
S:bH=1
bI=bG-bH
if bH<bI{o=o+2
bG=bI
goto Q
}
A=ax+ay<<(uint(bF)%32)
d:eg= *_i32(a,uint32(l0)+16)
p=int32(*_i16(a,uint32(l0)+12))
if p<0{goto T
}
e=p>>5
U:Z=A-X
b=Z>>1
bJ=base.B2i32(e==b)
if bJ==0{goto V
}
W:if 0<l3{goto X
}
ek= *_i32(a,uint32(l0)+72)
el= *_i32(a,uint32(ek))
em= *_i32(a,uint32(el))
if bJ^base.B2i32(em==0)!=0{goto r
}
b:fz=m.G0
aq=fz-16
m.G0=aq
if l4!=0{goto Y
}
Z:m.G0=aq+16
aa:T=65799
e: *_i32(a,uint32(l5))=T
y=0
c:m.G0=V+16
return y
r:if z&255!=0{y=b
goto c
}
dS=65807
if l4==0{T=dS
goto e
}
R=0
*_i32(a,uint32(l4)+4)=R
bv=l4+8
fH= *_i32(a,uint32(d)+16)
dT=int32(*_u16(a,uint32(d)+4))
if dT&2!=0{goto ab
}
dU=fH
ac:fI= *_i32(a,uint32(d)+8)
dV=base.I32_extend16_s(dT)
if dV<0{goto ad
}
as=dV>>5
ae:if R<as{goto af
}
bw=as
ag:dW=dU+bw<<1
if bv==dW{goto m
}
dX=as-bw
if R<dX{goto ah
}
bx=dX
ai:if bx<=0{goto m
}
dY=bx<<1
if dY==0{goto m
}
base.MemoryCopy(m,bv,dW,dY)
m: *_i32(a,uint32(V)+12)=bv
dZ=0
*_u16(a,uint32(l4)+8)=uint16(dZ)
fJ= *_i32(a,uint32(l0)+16)
by=int32(*_i16(a,uint32(l0)+12))
if by<dZ{goto aj
}
bz=by>>5
ak:if 16<=bz{goto al
}
S=bz
am:d2=0
at=l4+40
fM= *_i32(a,uint32(d)+16)
d3=int32(*_u16(a,uint32(d)+4))
if d3&2!=0{goto an
}
d4=fM
ao:fN= *_i32(a,uint32(d)+8)
d5=base.I32_extend16_s(d3)
if d5<0{goto ap
}
au=d5>>5
aq:if d2<au{goto ar
}
bA=au
as:d6=d4+bA<<1
if at==d6{goto n
}
d7=au-bA
if S<d7{goto at
}
d8=d7
au:d9=0
if d9<=S{goto av
}
bB=d9
aw:if bB<=0{goto n
}
ea=bB<<1
if ea==0{goto n
}
base.MemoryCopy(m,at,d6,ea)
n: *_i32(a,uint32(V)+8)=at
fO=0
*_u16(a,uint32(at+S<<1))=uint16(fO)
T=dS
goto e
ax:fr=m.G0
ao=fr-16
m.G0=ao
if l4!=0{goto ay
}
az:m.G0=ao+16
T=8
goto e
O:bE=ee
goto P
R:if uint32((Y-8234)&65535)<65508{A=o
goto d
}
if 24<=uint32((Y-8208)&65535){goto S
}
A=o
goto d
s:switch l1-bC{case 0,2:goto aA
default:}
t:if p&17!=0{aa=0
goto u
}
if p&2!=0{aa=f
goto u
}
ez= *_i32(a,uint32(l0)+24)
aa=ez
u:aG=Z+aa
aH=e-b
if aH<=0{aJ=aG
goto v
}
bU=1
ab=aG
bV=aH+bU
aB:i=int32(*_u16(a,uint32(ab)))
if uint32(i)<=255{goto aC
}
if uint32(i)<8206{goto w
}
if uint32(i)<=12336{goto aD
}
if 264<uint32((i+706)&65535){goto w
}
aI=base.B2i32(uint32((i+443)&65535)<65275)
x:if aI!=0{aJ=ab
goto v
}
w:bW=1
bX=bV-bW
if bW<bX{ab=ab+2
bV=bX
goto aB
}
aJ=aG+aH<<(uint(bU)%32)
v:D=(aJ-aa)>>1
if D==b{goto b
}
s=D-b
if base.B2i32(s==6)&(base.B2i32(l1==bC)|base.B2i32(l1==5))!=0{goto aE
}
if 65536<=s{goto y
}
z:eW= *_i32(a,uint32(l5))
if 0<eW{goto A
}
n= *_i32(a,uint32(l0)+80)
j= *_i32(a,uint32(l0)+72)
eX= *_i32(a,uint32(j)+4)
if eX<=n{goto aF
}
a4=n
cG=j
aG: *_i32(a,uint32(l0)+80)=a4+1
e4= *_i32(a,uint32(cG))
J=e4+a4<<4
cH=0
*_i32(a,uint32(J)+12)=cH
*_u16(a,uint32(J)+10)=uint16(cH)
*_u16(a,uint32(J)+8)=uint16(s)
*_i32(a,uint32(J)+4)=b
*_i32(a,uint32(J))=11
A:cI=1
ah=5
cJ=int32(*_u16(a,uint32(d)+4))
if cJ&cI!=0{L=255
goto f
}
e6= *_i32(a,uint32(d)+8)
a5=base.I32_extend16_s(cJ)
if a5<0{goto aH
}
ai=a5>>5
aI:if b<ai{goto aJ
}
cK=ai
aK:cL=0
if cL<=b{goto aL
}
a6=cL
aM:cM=ai-a6
if s<cM{goto aN
}
cN=cM
aO:cO=0
if cO<=s{goto aP
}
K=cO
aQ:e7= *_i32(a,uint32(d)+16)
cP=25898506
e8=base.B2i32(K<ah)
a7=base.B2i32(ah<K)-e8
if K<ah{goto aR
}
a8=ah
aS:if a8<=0{L=a7
goto f
}
if a5&2!=0{goto aT
}
cQ=e7
aU:cR=a6<<1+cQ
if cR==cP{L=a7
goto f
}
a9=cR
cS=a8+1
ba=cP
aV:cT=int32(*_u16(a,uint32(a9)))
cU=int32(*_u16(a,uint32(ba)))
if cT==cU{goto aW
}
L=int32(uint32(cT-cU)>>15)|1
f:if base.I32_extend8_s(L)!=0{goto aX
}
cY=cI
aY:aj=D
bb=cY
B:cZ=0
e9= *_i32(a,uint32(l5))
if cZ<e9{y=cZ
goto c
}
c0=int32(*_u16(a,uint32(l0)+12))
bc=base.I32_extend16_s(c0)
if c0&17!=0{ak=0
goto C
}
if bc&2!=0{ak=f
goto C
}
fa= *_i32(a,uint32(l0)+24)
ak=fa
C:bd=ak+aj<<1
fb= *_i32(a,uint32(l0)+16)
if bc<0{goto aZ
}
c1=bc>>5
a0:be=c1-aj
if be<=0{N=bd
goto g
}
c2=1
x=bd
c3=be+c2
a1:al=int32(*_u16(a,uint32(x)))
if 256<=uint32(al){goto a2
}
fc=int32(*_u8(a,uint32(al)+uint32(_consts[41])))
if fc&4==0{N=x
goto g
}
a3:c4=1
c5=c3-c4
if c4<c5{x=x+2
c3=c5
goto a1
}
N=bd+be<<(uint(c2)%32)
g:c6=N-ak
c7=c6>>1
fd= *_i32(a,uint32(l0)+16)
bf=int32(*_i16(a,uint32(l0)+12))
if bf<0{goto a4
}
c8=bf>>5
a5:if uint32(c7)<uint32(c8){goto a6
}
a7:fg=m.G0
am=fg-16
m.G0=am
if l4!=0{goto a8
}
a9:m.G0=am+16
goto aa
T:e=eg
goto U
V:eh=base.B2i32(uint32(e)<=uint32(b))
if uint32(e)<=uint32(b){goto s
}
ei= *_i32(a,uint32(l0)+24)
if p&2!=0{goto ba
}
bK=ei
bb:ej=int32(*_u16(a,uint32(bK+Z)))
if ej!=125{goto s
}
goto W
ba:bK=f
goto bb
X:if e==b{goto b
}
goto r
y:goto ax
D: *_i32(a,uint32(l5))=7
goto A
E: *_i32(a,uint32(l5))=7
Fn34480(m,l0,q,g,0,l4,l5)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
aj=g
bb=z
goto B
aA:if uint32(e)<=uint32(b){goto t
}
en= *_i32(a,uint32(l0)+24)
if p&2!=0{goto bc
}
bL=en
bd:bM=bL+Z
eo=int32(*_u16(a,uint32(bM)))
if eo!=61{goto t
}
q=b+1
if base.B2i32(e<=q)|base.B2i32(uint32(e)<=uint32(q))!=0{g=q
goto h
}
az=bM+2
B=q
be:r=int32(*_u16(a,uint32(az)))
if uint32(r)<=47{goto bf
}
if uint32(r)<58{goto i
}
if r==69{goto i
}
if r==8734{goto i
}
if r!=101{g=B
goto h
}
i:aA=B+1
if base.B2i32(aA<e)&base.B2i32(uint32(aA)<uint32(e))!=0{az=az+2
B=aA
goto be
}
g=e
h:aB=g-b
if aB==1{goto b
}
if 65536<=aB{goto y
}
ep= *_i32(a,uint32(l5))
if ep<=0{goto bg
}
bh:Fn34480(m,l0,q,g,0,l4,l5)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
aj=g
bb=z
goto B
bc:bL=f
goto bd
bf:bN=r-43
if 3<uint32(bN){g=B
goto h
}
if bN!=1{goto i
}
g=B
goto h
bg:k= *_i32(a,uint32(l0)+80)
h= *_i32(a,uint32(l0)+72)
eq= *_i32(a,uint32(h)+4)
if eq<=k{goto bi
}
aF=k
bS=h
bj: *_i32(a,uint32(l0)+80)=aF+1
ex= *_i32(a,uint32(bS))
C=ex+aF<<4
bT=0
*_i32(a,uint32(C)+12)=bT
*_u16(a,uint32(C)+10)=uint16(bT)
*_u16(a,uint32(C)+8)=uint16(aB)
*_i32(a,uint32(C)+4)=b
*_i32(a,uint32(C))=11
goto bh
bi:if k<=0{goto E
}
aC=Fn34278(m,k<<5)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if aC==0{goto E
}
bO= *_i32(a,uint32(h))
bP= *_i32(a,uint32(h)+4)
if k<bP{goto bk
}
aD=bP
bl:aE=k<<1
if aD<aE{goto bm
}
bQ=aE
bn:bR=bQ<<4
if bR!=0{goto bo
}
bp:es=int32(*_u8(a,uint32(h)+8))
if es!=0{goto bq
}
br:eu=1
*_u8(a,uint32(h)+8)=uint8(eu)
*_i32(a,uint32(h)+4)=aE
*_i32(a,uint32(h))=aC
ev= *_i32(a,uint32(l0)+72)
ew= *_i32(a,uint32(l0)+80)
aF=ew
bS=ev
goto bj
a:return 0
bk:aD=k
goto bl
bm:bQ=aD
goto bn
bo:base.MemoryCopy(m,aC,bO,bR)
goto bp
bq:Fn34280(m,bO)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto br
aC:eA=int32(*_u8(a,uint32(i)+uint32(_consts[41])))
aI=eA&1
goto x
aD:eB=int32(*_u8(a,uint32(int32(uint32(i+-8192)>>5))+uint32(_consts[45])))
eC= *_i32(a,uint32(eB<<2)+uint32(_consts[46]))
aI=int32(uint32(eC)>>(uint(i)%32))&1
goto x
aE:eD= *_i32(a,uint32(l0)+16)
bY=int32(*_i16(a,uint32(l0)+12))
if bY<0{goto bs
}
bZ=bY>>5
bt:if bZ<=D{goto z
}
t=7
b0=int32(*_u16(a,uint32(d)+4))
if b0&1!=0{F=255
goto j
}
eE= *_i32(a,uint32(d)+8)
aK=base.I32_extend16_s(b0)
if aK<0{goto bu
}
ac=aK>>5
bv:if b<ac{goto bw
}
b1=ac
bx:b2=0
if b2<=b{goto by
}
aL=b2
bz:b3=ac-aL
if t<b3{goto bA
}
E=b3
bB:eF= *_i32(a,uint32(d)+16)
b4=25898492
eG=base.B2i32(E<t)
aM=base.B2i32(t<E)-eG
if E<t{goto bC
}
aN=t
bD:if aN<=0{F=aM
goto j
}
if aK&2!=0{goto bE
}
b5=eF
bF:b6=aL<<1+b5
if b6==b4{F=aM
goto j
}
aO=b6
b7=aN+1
aP=b4
bG:b8=int32(*_u16(a,uint32(aO)))
b9=int32(*_u16(a,uint32(aP)))
if b8==b9{goto bH
}
F=int32(uint32(b8-b9)>>15)|1
j:if base.I32_extend8_s(F)!=0{goto z
}
if av&1!=0{goto b
}
cd=D+1
ce=int32(*_u16(a,uint32(l0)+12))
aQ=base.I32_extend16_s(ce)
if ce&17!=0{ad=0
goto F
}
if aQ&2!=0{ad=f
goto F
}
eH= *_i32(a,uint32(l0)+24)
ad=eH
F:aR=ad+cd<<1
eI= *_i32(a,uint32(l0)+16)
if aQ<0{goto bI
}
cf=aQ>>5
bJ:aS=cf-cd
if aS<=0{G=aR
goto k
}
cg=1
u=aR
ch=aS+cg
bK:ae=int32(*_u16(a,uint32(u)))
if 256<=uint32(ae){goto bL
}
eJ=int32(*_u8(a,uint32(ae)+uint32(_consts[41])))
if eJ&4==0{G=u
goto k
}
bM:ci=1
cj=ch-ci
if ci<cj{u=u+2
ch=cj
goto bK
}
G=aR+aS<<(uint(cg)%32)
k:ck=G-ad
c=ck>>1
eK= *_i32(a,uint32(l0)+16)
aT=int32(*_i16(a,uint32(l0)+12))
if aT<0{goto bN
}
v=aT>>5
bO:if base.B2i32(v<=c)|base.B2i32(uint32(v)<=uint32(c))!=0{goto b
}
eL= *_i32(a,uint32(l0)+24)
if aT&2!=0{goto bP
}
cl=eL
bQ:aU=cl+ck
H=c
bR:w=int32(*_u16(a,uint32(aU)))
if uint32(w)<=47{goto bS
}
if uint32(w)<58{goto l
}
if w==69{goto l
}
if w==8734{goto l
}
if w!=101{l=H
goto o
}
l:aV=H+1
if base.B2i32(aV<v)&base.B2i32(uint32(aV)<uint32(v))!=0{aU=aU+2
H=aV
goto bR
}
l=v
o:if c==l{goto b
}
if 65536<=l-c{goto bT
}
cB=0
Fn34480(m,l0,c,l,cB,l4,l5)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
eV= *_i32(a,uint32(l5))
if eV<=0{W=l
av=1
goto p
}
y=cB
goto c
bs:bZ=eD
goto bt
bu:ac=eE
goto bv
bw:b1=b
goto bx
by:aL=b1
goto bz
bA:E=t
goto bB
bC:aN=E
goto bD
bE:b5=l0+14
goto bF
bH:ca=2
cb=1
cc=b7-cb
if cb<cc{aO=aO+ca
b7=cc
aP=aP+ca
goto bG
}
F=aM
goto j
bI:cf=eI
goto bJ
bL:if uint32((ae-8234)&65535)<65508{G=u
goto k
}
if 24<=uint32((ae-8208)&65535){goto bM
}
G=u
goto k
bN:v=eK
goto bO
bP:cl=f
goto bQ
bS:cm=w-43
if 3<uint32(cm){l=H
goto o
}
if cm!=1{goto l
}
l=H
goto o
bT:eM=m.G0
af=eM-16
m.G0=af
if l4!=0{goto bU
}
bV:m.G0=af+16
T=8
goto e
bU: *_i32(a,uint32(l4)+4)=c
if c<16{I=c
goto G
}
cn=15
co=c-cn
eN= *_i32(a,uint32(l0)+16)
aW=int32(*_i16(a,uint32(l0)+12))
if aW<0{goto bW
}
cp=aW>>5
bX:if uint32(cp)<=uint32(co){I=cn
goto G
}
cq=14
eO= *_i32(a,uint32(l0)+24)
if aW&2!=0{goto bY
}
cr=eO
bZ:eP=int32(*_u16(a,uint32(co<<1+cr)))
if eP&64512==56320{goto b0
}
cs=15
b1:I=cs
G:ct=8
cu=l0+ct
aX=l4+ct
Fn35542(m,cu,c-I,I,aX)
a=m.M
*_i32(a,uint32(af)+12)=aX
cv=0
*_u16(a,uint32(aX+I<<1))=uint16(cv)
eQ= *_i32(a,uint32(l0)+16)
aY=int32(*_i16(a,uint32(l0)+12))
if aY<cv{goto b2
}
aZ=aY>>5
b3:cw=aZ-c
if cw<16{ag=cw
goto H
}
cx=c+14
if uint32(aZ)<=uint32(cx){ag=15
goto H
}
cy=14
eR= *_i32(a,uint32(l0)+24)
if aY&2!=0{goto b4
}
cz=eR
b5:eS=int32(*_u16(a,uint32(cx<<1+cz)))
if eS&64512==55296{goto b6
}
cA=15
b7:ag=cA
H:a0=l4+40
Fn35542(m,cu,c,ag,a0)
a=m.M
*_i32(a,uint32(af)+8)=a0
eT=0
*_u16(a,uint32(a0+ag<<1))=uint16(eT)
goto bV
bW:cp=eN
goto bX
bY:cr=l0+cq
goto bZ
b0:cs=cq
goto b1
b2:aZ=eQ
goto b3
b4:cz=l0+cy
goto b5
b6:cA=cy
goto b7
aF:if n<=0{goto D
}
a1=Fn34278(m,n<<5)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
if a1==0{goto D
}
cC= *_i32(a,uint32(j))
cD= *_i32(a,uint32(j)+4)
if n<cD{goto b8
}
a2=cD
b9:a3=n<<1
if a2<a3{goto ca
}
cE=a3
cb:cF=cE<<4
if cF!=0{goto cc
}
cd:eZ=int32(*_u8(a,uint32(j)+8))
if eZ!=0{goto ce
}
cf:e1=1
*_u8(a,uint32(j)+8)=uint8(e1)
*_i32(a,uint32(j)+4)=a3
*_i32(a,uint32(j))=a1
e2= *_i32(a,uint32(l0)+72)
e3= *_i32(a,uint32(l0)+80)
a4=e3
cG=e2
goto aG
b8:a2=n
goto b9
ca:cE=a2
goto cb
cc:base.MemoryCopy(m,a1,cC,cF)
goto cd
ce:Fn34280(m,cC)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
goto cf
aH:ai=e6
goto aI
aJ:cK=b
goto aK
aL:a6=cK
goto aM
aN:cN=s
goto aO
aP:K=cN
goto aQ
aR:a8=K
goto aS
aT:cQ=l0+14
goto aU
aW:cV=2
cW=1
cX=cS-cW
if cW<cX{a9=a9+cV
cS=cX
ba=ba+cV
goto aV
}
L=a7
goto f
aX:cY=z
goto aY
cg:do=1
fo=Fn34473(m,l0,c7,do,l3+1,l1,l4,l5)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
dp=0
fq= *_i32(a,uint32(l5))
if fq<=dp{W=fo
av=do
z=bb
goto p
}
y=dp
goto c
aZ:c1=fb
goto a0
a2:if uint32((al-8234)&65535)<65508{N=x
goto g
}
if 24<=uint32((al-8208)&65535){goto a3
}
N=x
goto g
a4:c8=fd
goto a5
a6:fe= *_i32(a,uint32(l0)+24)
if bf&2!=0{goto ch
}
c9=fe
ci:ff=int32(*_u16(a,uint32(c9+c6)))
if ff==123{goto cg
}
goto a7
ch:c9=f
goto ci
a8: *_i32(a,uint32(l4)+4)=b
if b<16{O=b
goto I
}
da=15
db=b-da
fh= *_i32(a,uint32(l0)+16)
bg=int32(*_i16(a,uint32(l0)+12))
if bg<0{goto cj
}
dc=bg>>5
ck:if uint32(dc)<=uint32(db){O=da
goto I
}
dd=14
fi= *_i32(a,uint32(l0)+24)
if bg&2!=0{goto cl
}
de=fi
cm:fj=int32(*_u16(a,uint32(db<<1+de)))
if fj&64512==56320{goto cn
}
df=15
co:O=df
I:dg=8
dh=l0+dg
bh=l4+dg
Fn35542(m,dh,b-O,O,bh)
a=m.M
*_i32(a,uint32(am)+12)=bh
di=0
*_u16(a,uint32(bh+O<<1))=uint16(di)
fk= *_i32(a,uint32(l0)+16)
bi=int32(*_i16(a,uint32(l0)+12))
if bi<di{goto cp
}
bj=bi>>5
cq:dj=bj-b
if dj<16{an=dj
goto J
}
dk=b+14
if uint32(bj)<=uint32(dk){an=15
goto J
}
dl=14
fl= *_i32(a,uint32(l0)+24)
if bi&2!=0{goto cr
}
dm=fl
cs:fm=int32(*_u16(a,uint32(dk<<1+dm)))
if fm&64512==55296{goto ct
}
dn=15
cu:an=dn
J:bk=l4+40
Fn35542(m,dh,b,an,bk)
a=m.M
*_i32(a,uint32(am)+8)=bk
fn=0
*_u16(a,uint32(bk+an<<1))=uint16(fn)
goto a9
cj:dc=fh
goto ck
cl:de=l0+dd
goto cm
cn:df=dd
goto co
cp:bj=fk
goto cq
cr:dm=l0+dl
goto cs
ct:dn=dl
goto cu
ay: *_i32(a,uint32(l4)+4)=b
if b<16{P=b
goto K
}
dq=15
dr=b-dq
fs= *_i32(a,uint32(l0)+16)
bl=int32(*_i16(a,uint32(l0)+12))
if bl<0{goto cv
}
ds=bl>>5
cw:if uint32(ds)<=uint32(dr){P=dq
goto K
}
dt=14
ft= *_i32(a,uint32(l0)+24)
if bl&2!=0{goto cx
}
du=ft
cy:fu=int32(*_u16(a,uint32(dr<<1+du)))
if fu&64512==56320{goto cz
}
dv=15
cA:P=dv
K:dw=8
dx=l0+dw
bm=l4+dw
Fn35542(m,dx,b-P,P,bm)
a=m.M
*_i32(a,uint32(ao)+12)=bm
dy=0
*_u16(a,uint32(bm+P<<1))=uint16(dy)
fv= *_i32(a,uint32(l0)+16)
bn=int32(*_i16(a,uint32(l0)+12))
if bn<dy{goto cB
}
bo=bn>>5
cC:dz=bo-b
if dz<16{ap=dz
goto L
}
dA=b+14
if uint32(bo)<=uint32(dA){ap=15
goto L
}
dB=14
fw= *_i32(a,uint32(l0)+24)
if bn&2!=0{goto cD
}
dC=fw
cE:fx=int32(*_u16(a,uint32(dA<<1+dC)))
if fx&64512==55296{goto cF
}
dD=15
cG:ap=dD
L:bp=l4+40
Fn35542(m,dx,b,ap,bp)
a=m.M
*_i32(a,uint32(ao)+8)=bp
fy=0
*_u16(a,uint32(bp+ap<<1))=uint16(fy)
goto az
cv:ds=fs
goto cw
cx:du=l0+dt
goto cy
cz:dv=dt
goto cA
cB:bo=fv
goto cC
cD:dC=l0+dB
goto cE
cF:dD=dB
goto cG
Y: *_i32(a,uint32(l4)+4)=l2
if l2<16{Q=l2
goto M
}
dE=15
dF=l2-dE
fA= *_i32(a,uint32(l0)+16)
bq=int32(*_i16(a,uint32(l0)+12))
if bq<0{goto cH
}
dG=bq>>5
cI:if uint32(dG)<=uint32(dF){Q=dE
goto M
}
dH=14
fB= *_i32(a,uint32(l0)+24)
if bq&2!=0{goto cJ
}
dI=fB
cK:fC=int32(*_u16(a,uint32(dF<<1+dI)))
if fC&64512==56320{goto cL
}
dJ=15
cM:Q=dJ
M:dK=8
dL=l0+dK
br=l4+dK
Fn35542(m,dL,l2-Q,Q,br)
a=m.M
*_i32(a,uint32(aq)+12)=br
dM=0
*_u16(a,uint32(br+Q<<1))=uint16(dM)
fD= *_i32(a,uint32(l0)+16)
bs=int32(*_i16(a,uint32(l0)+12))
if bs<dM{goto cN
}
bt=bs>>5
cO:dN=bt-l2
if dN<16{ar=dN
goto N
}
dO=l2+14
if uint32(bt)<=uint32(dO){ar=15
goto N
}
dP=14
fE= *_i32(a,uint32(l0)+24)
if bs&2!=0{goto cP
}
dQ=fE
cQ:fF=int32(*_u16(a,uint32(dO<<1+dQ)))
if fF&64512==55296{goto cR
}
dR=15
cS:ar=dR
N:bu=l4+40
Fn35542(m,dL,l2,ar,bu)
a=m.M
*_i32(a,uint32(aq)+8)=bu
fG=0
*_u16(a,uint32(bu+ar<<1))=uint16(fG)
goto Z
cH:dG=fA
goto cI
cJ:dI=l0+dH
goto cK
cL:dJ=dH
goto cM
cN:bt=fD
goto cO
cP:dQ=l0+dP
goto cQ
cR:dR=dP
goto cS
ab:dU=l0+14
goto ac
ad:as=fI
goto ae
af:bw=R
goto ag
ah:bx=R
goto ai
aj:bz=fJ
goto ak
al:fK= *_i32(a,uint32(l0)+24)
if by&2!=0{goto cT
}
d0=fK
cU:fL=int32(*_u16(a,uint32(d0)+28))
if fL&64512==55296{goto cV
}
d1=15
cW:S=d1
goto am
cT:d0=f
goto cU
cV:d1=14
goto cW
an:d4=l0+14
goto ao
ap:au=fN
goto aq
ar:bA=d2
goto as
at:d8=S
goto au
av:bB=d8
goto aw
}
func Fn35484(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var D,hy,hz,hA,b,hB,bK,bL,dK,dL,hC,hD,hE,hF,hG,dM int32
var hH,dN,dO,dP,n,dQ,dR,am,aU,aV,bM,aW,aX,X,E,dS int32
var O,hI,hJ,hK,bN,hL,hM,hN,hO,an,hP,hQ,hR,hS,hT,aY int32
var hU,hV,bO,hW,hX,hY,hZ,dT,ao,ap,aq,ar,h0,h1,h2,bP int32
var h3,h4,h5,h6,bQ,h7,h8,h9,ia,dU,ib,ic,bR,id,ie,ig int32
var ih,ii,ij,ik,bS,aZ,il,bT,im,in,io,ip,dV,as,at,au int32
var av,P,aw,q,k,z,v,t,Y,g,A,Z,d,F,iq,ir int32
var dW,is,it,iu,r,iv,s,iw,h,ax,ix,iy,aa,iz,iA,iB int32
var dX,bU,iC,dY,dZ,iD,a0,iE,bV,a1,iF,d0,iG,d1,d2,d3 int32
var bW,iH,d4,bX,d5,iI,d6,bY,iJ,i,iK,iL,ab,d7,d8,iM int32
var d9,ea,iN,iO,iP,eb,iQ,ec,ed,iR,iS,iT,iU,iV,f,ee int32
var iW,e,iX,iY,bZ,ac,G,b0,iZ,ay,i0,ef,b1,i1,eg,eh int32
var ei,b2,i2,a2,ej,i3,ek,i4,Q,i5,b3,ad,i6,el,i7,em int32
var az,b4,en,eo,aA,b5,a3,i8,b6,i9,a4,ep,eq,b7,er,es int32
var et,eu,ev,ew,ex,ey,ez,eA,eB,ja,b8,eC,b9,jb,a5,eD int32
var jc,eE,jd,aB,je,ca,ae,cb,jf,eF,jg,eG,eH,aC,cc,jh int32
var eI,cd,ji,eJ,a6,eK,eL,ce,eM,jj,cf,eN,eO,eP,cg,eQ int32
var a7,jk,eR,eS,a8,eT,ch,eU,eV,af,ci,eW,eX,cj,jl,eY int32
var ck,eZ,e0,aD,e1,cl,jm,e2,cm,jn,e3,a9,e4,e5,cn,e6 int32
var jo,co,e7,e8,e9,cp,fa,ba,jp,fb,fc,bb,bc,fd,fe,jq int32
var ff,fg,jr,js,jt,ju,jv,jw,jx,fh,jy,jz,jA,fi,fj,jB int32
var bd,ag,jC,c,jD,jE,jF,fk,cq,jG,cr,jH,fl,be,aE,fm int32
var jI,fn,bf,jJ,cs,fo,ct,jK,cu,jL,fp,bg,aF,fq,jM,fr int32
var bh,jN,cv,bi,fs,jO,jP,jQ,jR,jS,ft,jT,fu,fv,H,jU int32
var ah,jV,fw,jW,fx,jX,jY,jZ,j0,j1,j2,j3,j4,j5,j6,j7 int32
var j8,fy,I,fz,fA,aG,cw,fB,j9,cx,fC,fD,fE,bj,cy,ka int32
var fF,fG,fH,kb,fI,kc,fJ,kd,ke,kf,kg,kh,ki,kj,kk,fK int32
var J,fL,fM,aH,cz,fN,kl,cA,fO,fP,fQ,bk,cB,km,fR,fS int32
var fT,kn,fU,ko,fV,cC,kp,x,ai,kq,kr,cD,fW,ks,fX,kt int32
var ku,cE,fY,kv,fZ,kw,kx,cF,f0,ky,f1,kz,kA,kB,B,f2 int32
var kC,kD,kE,kF,f3,kG,f4,kH,f5,kI,f6,f7,kJ,f8,kK,f9 int32
var kL,kM,ga,kN,kO,cG,cH,cI,bl,cJ,cK,kP,aI,bm,cL,cM int32
var cN,kQ,aJ,gb,gc,gd,ge,kR,kS,kT,cO,cP,cQ,bn,cR,cS int32
var kU,aK,bo,cT,cU,cV,kV,aL,gf,gg,gh,gi,kW,kX,kY,cW int32
var cX,cY,bp,cZ,c0,kZ,aM,bq,c1,c2,c3,k0,aN,gj,gk,gl int32
var gm,k1,k2,k3,k4,k5,R,S,k6,k7,k8,k9,la,lb,lc,ld int32
var le,lf,lg,lh,li,lj,lk,ll,lm,ln,lo,br,c4,lp,gn,lq int32
var gp,gq,c5,lr,gr,gs,ls,gt,c6,lt,lu,lv,lw,lx,ly,lz int32
var lA,lB,lC,lD,K,u,y,c7,lE,lF,lG,lH,bs,bt,lI,gu int32
var lJ,lK,lL,lM,gv,lN,gw,gx,gy,gz,lO,lP,lQ,lR,lS,lT int32
var lU,lV,gA,lW,gB,gC,gD,lX,lY,lZ,gE,l8,l9,ma,mb,mc int32
var md,me,mf,gF,mg,mh,mi,mj,mk,ml,gG,mm,mn,gH,aO,bu int32
var mo,mp,mq,gI,mr,gJ,gK,gL,bv,ms,mt,c8,mu,mv,mw,mx int32
var aj,my,mz,mA,c9,mB,mC,mD,mE,mF,mG,bw,mH,mI,da,db int32
var dc,gM,o,p,dd,mJ,mK,mL,mM,mN,mO,mP,mQ,gN,mR,mS int32
var mT,mU,mV,mW,gO,mX,mY,mZ,m0,m1,de,m2,m3,m4,m5,bx int32
var by,m6,m7,gP,m8,m9,na,nb,nc,nd,ne,nf,ng,nh,gQ,ni int32
var nj,T,nk,gR,gS,ak,nl,df,dg,nm,dh,gT,C,gU,gV,gW int32
var U,di,nn,gX,gY,no,gZ,g0,np,nq,nr,g1,g2,aP,L,N int32
var aQ,V,w,ns,nt,nu,g3,nv,g4,g5,g6,W,g7,nw,nx,dj int32
var ny,nz,nA,nB,aR,nC,nD,nE,dk,nF,nG,nH,nI,g8,nJ,nK int32
var bz,nL,g9,nM,bA,bB,bC,bD,dl,dm,dn,do,dp,dq,dr,ds int32
var dt,du,dv,aS,ha,hb,bE,hc,nN,al,nO,nP,nQ,hd,dw,nR int32
var he,hf,nS,bF,nT,dx,bG,nU,hg,nV,hh,hi,hj,dy,nW,hk int32
var dz,hl,nX,hm,dA,hn,ho,nY,nZ,hp,n0,n1,n2,n3,n4,hq int32
var n5,hr,hs,n6,n7,n8,n9,oa,ob,dB,dC,dD,dE,dF,dG,bH int32
var dH,ht,oc,od,oe,hu,of,hv,hw,hx,bI,bJ,j,l,og,oh int32
var oi,oj,ok,ol,om,dI int32
var dJ,on,oo int64
var aT,op float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=hC,h1,ib,iq,it,iO,iU,jw,jO,jQ,kg,ki,kR,kW,k6,lk
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=lm,lt,lv,ly,lF,lR,lX,l8,mb,me,mg,mm,mR,mU,mX,m0
_,_,_,_,_,_,_,_,_,_=m6,na,nd,ni,nq,n0,n6,n8,oj,ol
D=0
hy=m.G0
hz=m.G4
if hy-hz<65536{goto ay
}
hA=m.G0
b=hA-176
m.G0=b
hB= *_i32(a,uint32(l7))
if 0<hB{dI=b
goto z
}
if 101<=l6{goto az
}
bK= *_i32(a,uint32(l5)+4)
bL= *_i32(a,uint32(l5))
dK=2
*_u16(a,uint32(b)+116)=uint16(dK)
dL=26254004
*_i32(a,uint32(b)+112)=dL
*_u16(a,uint32(b)+52)=uint16(dK)
*_i32(a,uint32(b)+48)=dL
hC=Fn35438(m,l0)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
hE= *_i32(a,uint32(l1)+12)
if hE!=0{goto aA
}
hF= *_i32(a,uint32(l1)+4)
hG= *_i32(a,uint32(hF)+4)
dM= *_i32(a,uint32(l1))
hH= *_i32(a,uint32(dM)+8)
dN=int32(*_i16(a,uint32(dM)+4))
if dN<0{goto aB
}
dO=dN>>5
aC:dP=base.B2i32(hG==dO)
aD:if dP!=0{bI=b
bJ=D
goto m
}
if l4&1!=0{goto aE
}
n=3
aF:dQ=1
dR=0
am=dR
aU=dR
aV=D
bM=D
aW=D
aX=D
X=D
E=D
dS=dQ
O=D
aG:hI=0
*_u8(a,uint32(b)+35)=uint8(hI)
hJ=Fn35485(m,l1,n)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
if hJ!=0{goto aH
}
bN=b+36
hL= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(bN))=hL
hM= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(bN)+8)=hM
hN= *_i32(a,uint32(l1)+4)
hO= *_i32(a,uint32(hN)+4)
*_i32(a,uint32(bN)+4)=hO
an=Fn35461(m,l1,n,b+35,l7)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
hQ= *_i32(a,uint32(l7))
if 0<hQ{j=b
l=E
goto c
}
if an==91{goto aI
}
aJ:if l2==0{dV=aW
goto A
}
hS= *_i32(a,uint32(l2))
hT= *_i32(a,uint32(hS)+12)
aY=m.T0[hT].(func(*base.Module,int32,int32)int32)(m,l2,an)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
if aY==0{dV=aY
goto A
}
hV= *_i32(a,uint32(aY))
if hV!=26253720{aS=E
goto n
}
ao=an
ap=aY
aq=X
ar=3
B:if aV!=1{goto aK
}
if am&65535==0{goto aL
}
aS=E
n: *_i32(a,uint32(l7))=65538
j=b
l=aS
c:if l!=0{goto aM
}
C:oj=Fn35521(m,j+48)
a=m.M
ok=m.ExcPending
if ok!=0{goto a
}
ol=Fn35521(m,j+112)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
dI=j
z:m.G0=dI+176
return
ay:base.Wasm_trap_unreachable()
for{}
az: *_i32(a,uint32(l7))=1
dI=b
goto z
a:return
m: *_i32(a,uint32(l7))=65538
j=bI
l=bJ
goto c
aA:dP=0
goto aD
aB:dO=hH
goto aC
aE:n=7
goto aF
aN:bI=b
bJ=bH
goto m
s:ht=0
oc= *_i32(a,uint32(l1)+12)
if oc!=0{goto aO
}
od= *_i32(a,uint32(l1)+4)
oe= *_i32(a,uint32(od)+4)
hu= *_i32(a,uint32(l1))
of= *_i32(a,uint32(hu)+8)
hv=int32(*_i16(a,uint32(hu)+4))
if hv<0{goto aP
}
hw=hv>>5
aQ:hx=base.B2i32(oe==hw)
aR:if hx==0{am=dB
aU=dC
aV=dD
bM=dE
aW=dF
aX=dG
X=1
E=bH
dS=ht
O=dH
goto aG
}
goto aN
D:if n&4==0{goto E
}
nN= *_i32(a,uint32(l1)+12)
al=nN
o:if al!=0{goto aS
}
nQ= *_i32(a,uint32(l1)+4)
hd= *_i32(a,uint32(nQ)+4)
dw= *_i32(a,uint32(l1))
nR= *_i32(a,uint32(dw)+8)
he=int32(*_i16(a,uint32(dw)+4))
if he<0{goto aT
}
hf=he>>5
aU:if hf<=hd{bF= -1
goto F
}
nS=Fn35538(m,dw,hd)
a=m.M
bF=nS
F:nT=Fn34580(m,bF)
a=m.M
if nT==0{goto E
}
if uint32(bF)<65536{goto aV
}
dx=2
aW:bG= *_i32(a,uint32(l1)+12)
if bG!=0{goto aX
}
dy= *_i32(a,uint32(l1)+4)
nW= *_i32(a,uint32(dy)+4)
hk=nW+dx
*_i32(a,uint32(dy)+4)=hk
dz=0
hl= *_i32(a,uint32(l1))
nX= *_i32(a,uint32(hl)+8)
hm=int32(*_i16(a,uint32(hl)+4))
if hm<dz{goto aY
}
dA=hm>>5
aZ:if hk<=dA{al=dz
goto o
}
*_i32(a,uint32(dy)+4)=dA
al=dz
goto o
G:bE=hb
hc=base.B2i32(ha==0)
goto D
h:q=am
k=as
z=aV
v=bM
t=at
Y=aw
g=aU
A=au
Z=av
d=E
F=dS
i:switch Y{case 0:goto a0
case 1:goto a1
case 2:goto a2
case 3:goto a3
default:}
by=1
switch z-by{case 0:goto a4
case 1:goto a5
default:dB=q
dC=k
dD=by
dE=v
dF=t
dG=A
bH=d
dH=P
goto s
}
a6:as=45
at=aW
au=aX
av=X
P=aZ
aw=4
goto h
A:as=an
at=dV
au=aX
av=X
P=O
aw=3
goto h
a7:as=ao
at=ap
au=ar
av=aq
P=O
aw=2
goto h
a8:as=ao
at=ap
au=ar
av=aq
P=O
aw=1
goto h
aL:as=ao
at=ap
au=ar
av=aq
P=O
aw=0
goto h
a9:bT=b+36
im= *_i32(a,uint32(bT))
*_i32(a,uint32(l1)+12)=im
in= *_i32(a,uint32(l1)+4)
io= *_i32(a,uint32(bT)+4)
*_i32(a,uint32(in)+4)=io
ip= *_i32(a,uint32(bT)+8)
*_i32(a,uint32(l1)+16)=ip
dB=am
dC=aU
dD=aV
dE=bM
dF=aW
dG=aX
bH=E
dH=aZ
goto s
aK:switch am&65535-38{case 0,7:goto a8
default:goto a7
}
ba:h0=91
*_u16(a,uint32(b)+24)=uint16(h0)
h1=Fn35502(m,b+112,b+24,0,1)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
bP=b+36
h3= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(bP))=h3
h4= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(bP)+8)=h4
h5= *_i32(a,uint32(l1)+4)
h6= *_i32(a,uint32(h5)+4)
*_i32(a,uint32(bP)+4)=h6
bQ=Fn35461(m,l1,n,b+35,l7)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
h8= *_i32(a,uint32(l7))
if 0<h8{j=b
l=E
goto c
}
if bQ!=94{bS=bQ
aZ=O
goto H
}
h9=int32(*_u8(a,uint32(b)+35))
if h9!=0{bS=bQ
aZ=O
goto H
}
ia=94
*_u16(a,uint32(b)+24)=uint16(ia)
dU=1
ib=Fn35502(m,b+112,b+24,0,dU)
a=m.M
ic=m.ExcPending
if ic!=0{goto a
}
bR=b+36
id= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(bR))=id
ie= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(bR)+8)=ie
ig= *_i32(a,uint32(l1)+4)
ih= *_i32(a,uint32(ig)+4)
*_i32(a,uint32(bR)+4)=ih
ii=Fn35461(m,l1,n,b+35,l7)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
ik= *_i32(a,uint32(l7))
if 0<ik{j=b
l=E
goto c
}
bS=ii
aZ=dU
H:if bS!=45{goto a9
}
il=1
*_u8(a,uint32(b)+35)=uint8(il)
goto a6
aH:ao=aU
ap=0
aq=X
ar=2
goto B
bb:if X==0{goto ba
}
bO=b+36
hW= *_i32(a,uint32(bO))
*_i32(a,uint32(l1)+12)=hW
hX= *_i32(a,uint32(l1)+4)
hY= *_i32(a,uint32(bO)+4)
*_i32(a,uint32(hX)+4)=hY
hZ= *_i32(a,uint32(bO)+8)
*_i32(a,uint32(l1)+16)=hZ
dT=1
ao=an
ap=0
aq=dT
ar=dT
goto B
aI:hR=int32(*_u8(a,uint32(b)+35))
if hR==0{goto bb
}
goto aJ
t:q=dm
k=dn
z=do
v=dp
t=dq
Y=2
g=dr
A=ds
Z=dt
d=du
F=dv
goto i
j:if aQ&1!=0{ha=N
hb=w
goto G
}
ns= *_i32(a,uint32(l1)+12)
if ns!=0{goto bc
}
nt= *_i32(a,uint32(l1)+4)
nu= *_i32(a,uint32(nt)+4)
g3= *_i32(a,uint32(l1))
nv= *_i32(a,uint32(g3)+8)
g4=int32(*_i16(a,uint32(g3)+4))
if g4<0{goto bd
}
g5=g4>>5
be:g6=base.B2i32(nu==g5)
bf:if g6!=0{bI=b
bJ=w
goto m
}
W=0
*_u8(a,uint32(b)+35)=uint8(W)
g7=2
nw=Fn35485(m,l1,n)
a=m.M
nx=m.ExcPending
if nx!=0{goto a
}
if nw!=0{bA=aP
bB=W
bC=g7
bD=F
goto I
}
dj=b+36
ny= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(dj))=ny
nz= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(dj)+8)=nz
nA= *_i32(a,uint32(l1)+4)
nB= *_i32(a,uint32(nA)+4)
*_i32(a,uint32(dj)+4)=nB
aR=Fn35461(m,l1,n,b+35,l7)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
nD= *_i32(a,uint32(l7))
if 0<nD{j=b
l=w
goto c
}
if aR!=91{goto J
}
nE=int32(*_u8(a,uint32(b)+35))
if nE!=0{goto J
}
dk=b+36
nF= *_i32(a,uint32(dk))
*_i32(a,uint32(l1)+12)=nF
nG= *_i32(a,uint32(l1)+4)
nH= *_i32(a,uint32(dk)+4)
*_i32(a,uint32(nG)+4)=nH
nI= *_i32(a,uint32(dk)+8)
*_i32(a,uint32(l1)+16)=nI
bA=aR
bB=W
bC=1
bD=F
I:dl=1
if L!=dl{dm=W
dn=bA
do=L
dp=N
dq=bB
dr=V
ds=bC
dt=dl
du=w
dv=bD
goto t
}
q=W
k=bA
z=L
v=N
t=bB
Y=0
g=V
A=bC
Z=dl
d=w
F=bD
goto i
K:aP=g1
L=0
N=v
aQ=g2
V=g
w=d
goto j
bg:Fn35440(m,l0,b+48)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
nh=123
*_u16(a,uint32(b)+24)=uint16(nh)
gQ=0
ni=Fn35502(m,b+112,b+24,gQ,1)
a=m.M
nj=m.ExcPending
if nj!=0{goto a
}
T=b+48
nk= *_i32(a,uint32(T)+8)
gR=int32(*_i16(a,uint32(T)+4))
if gR<0{goto bh
}
gS=gR>>5
bi:if 0<gS{goto bj
}
bk:np=125
*_u16(a,uint32(b)+24)=uint16(np)
nq=Fn35502(m,b+112,b+24,0,1)
a=m.M
nr=m.ExcPending
if nr!=0{goto a
}
g1=u
g2=gQ
goto K
p:q=K
k=bx
z=y
t=c7
Y=4
goto i
bl:dd=b+36
mJ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(dd))=mJ
mK= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(dd)+8)=mK
mL= *_i32(a,uint32(l1)+4)
mM= *_i32(a,uint32(mL)+4)
*_i32(a,uint32(dd)+4)=mM
mN=Fn35461(m,l1,n,b+35,l7)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
mP= *_i32(a,uint32(l7))
if 0<mP{j=b
l=d
goto c
}
mQ=int32(*_u8(a,uint32(b)+35))
gN=base.B2i32(mQ==0)&base.B2i32(mN==93)
if l2|gN!=0{goto bm
}
de=b+36
m2= *_i32(a,uint32(de))
*_i32(a,uint32(l1)+12)=m2
m3= *_i32(a,uint32(l1)+4)
m4= *_i32(a,uint32(de)+4)
*_i32(a,uint32(m3)+4)=m4
m5= *_i32(a,uint32(de)+8)
*_i32(a,uint32(l1)+16)=m5
bx=36
goto p
d: *_i32(a,uint32(l7))=o
j=b
l=p
goto c
bn:K=q
u=k
y=z
c7=t
L:lE=int32(*_u8(a,uint32(b)+35))
if lE!=0{bx=u
goto p
}
switch u-36{case 0:goto bl
case 1,3,4,5,6,7,8:bx=u
goto p
case 2:goto bo
case 9:goto bp
default:}
switch u-93{case 0:goto bq
case 1:o=s
p=d
goto d
default:}
if u!=123{bx=u
goto p
}
if K&65535!=0{o=s
p=d
goto d
}
if y==1{goto br
}
bs:bs=b+48
bt=int32(*_i16(a,uint32(bs)+4))
if bt&1==0{goto bt
}
Fn35553(m,bs)
a=m.M
bu:lK= *_i32(a,uint32(l1)+12)
if lK!=0{goto bv
}
lL= *_i32(a,uint32(l1)+4)
lM= *_i32(a,uint32(lL)+4)
gv= *_i32(a,uint32(l1))
lN= *_i32(a,uint32(gv)+8)
gw=int32(*_i16(a,uint32(gv)+4))
if gw<0{goto bw
}
gx=gw>>5
bx:gy=base.B2i32(lM==gx)
by:if gy!=0{o=s
p=d
goto d
}
bz:gz=Fn35461(m,l1,n,b+35,l7)
a=m.M
lO=m.ExcPending
if lO!=0{goto a
}
lP= *_i32(a,uint32(l7))
if 0<lP{j=b
l=d
goto c
}
if gz==125{goto bA
}
bB:lR=Fn35532(m,b+48,gz)
a=m.M
lS=m.ExcPending
if lS!=0{goto a
}
lT= *_i32(a,uint32(l1)+12)
if lT!=0{goto bC
}
lU= *_i32(a,uint32(l1)+4)
lV= *_i32(a,uint32(lU)+4)
gA= *_i32(a,uint32(l1))
lW= *_i32(a,uint32(gA)+8)
gB=int32(*_i16(a,uint32(gA)+4))
if gB<0{goto bD
}
gC=gB>>5
bE:gD=base.B2i32(lV==gC)
bF:if gD==0{goto bz
}
o=s
p=d
goto d
u:switch A-2{case 0:goto bG
case 1:goto bH
default:}
*_i32(a,uint32(b)+28)=bK
*_i32(a,uint32(b)+24)=bL
on= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=on
Fn35484(m,h,l1,l2,b+112,l4,b+8,l6+dQ,l7)
a=m.M
ix=m.ExcPending
if ix!=0{goto a
}
M:if Z==0{goto bI
}
switch q&65535-38{case 0:goto bJ
case 1,2,3,4,5,6:goto bK
case 7:goto bL
default:}
Fn35434(m,l0,h)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
N:aP=k
L=2
N=1
aQ=0
V=g
w=ax
goto j
bM:dJ=0
*_i64(a,uint32(r)+24)=dJ
iw=0
*_u8(a,uint32(r)+20)=uint8(iw)
*_i64(a,uint32(r)+12)=4294967321
*_i64(a,uint32(r)+32)=dJ
*_i64(a,uint32(r)+40)=dJ
*_i64(a,uint32(r)+48)=4785074604081152
*_i32(a,uint32(r)+8)=r+52
*_i32(a,uint32(r)+4)=26253776
*_i32(a,uint32(r))=26253720
h=r
ax=r
goto u
a3:s=65538
if F!=0{o=s
p=d
goto d
}
goto bn
a2:if t!=0{h=t
ax=d
goto u
}
if d!=0{h=d
ax=d
goto u
}
r=Fn34278(m,152)
a=m.M
iv=m.ExcPending
if iv!=0{goto a
}
if r!=0{goto bM
}
o=7
p=0
goto d
a1: *_u16(a,uint32(b)+24)=uint16(q)
it=Fn35502(m,b+112,b+24,0,1)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
dm=q
dn=k
do=z
dp=v
dq=t
dr=g
ds=A
dt=Z
du=d
dv=F
goto t
a0:iq=Fn35404(m,l0,g,g)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
dW=0
Fn35450(m,b+112,g,dW)
a=m.M
is=m.ExcPending
if is!=0{goto a
}
dm=dW
dn=k
do=z
dp=v
dq=t
dr=g
ds=A
dt=Z
du=d
dv=F
goto t
bH:ly=Fn35451(m,h,b+112,0)
a=m.M
lz=m.ExcPending
if lz!=0{goto a
}
goto M
bG:if n&4==0{goto O
}
iy= *_i32(a,uint32(l1)+12)
aa=iy
q:if aa!=0{goto bN
}
iB= *_i32(a,uint32(l1)+4)
dX= *_i32(a,uint32(iB)+4)
bU= *_i32(a,uint32(l1))
iC= *_i32(a,uint32(bU)+8)
dY=int32(*_i16(a,uint32(bU)+4))
if dY<0{goto bO
}
dZ=dY>>5
bP:if dZ<=dX{a0= -1
goto P
}
iD=Fn35538(m,bU,dX)
a=m.M
a0=iD
P:iE=Fn34580(m,a0)
a=m.M
if iE==0{goto O
}
if uint32(a0)<65536{goto bQ
}
bV=2
bR:a1= *_i32(a,uint32(l1)+12)
if a1!=0{goto bS
}
bW= *_i32(a,uint32(l1)+4)
iH= *_i32(a,uint32(bW)+4)
d4=iH+bV
*_i32(a,uint32(bW)+4)=d4
bX=0
d5= *_i32(a,uint32(l1))
iI= *_i32(a,uint32(d5)+8)
d6=int32(*_i16(a,uint32(d5)+4))
if d6<bX{goto bT
}
bY=d6>>5
bU:if d4<=bY{aa=bX
goto q
}
*_i32(a,uint32(bW)+4)=bY
aa=bX
goto q
bV:iJ=m.G0
i=iJ-80
m.G0=i
iK= *_i32(a,uint32(l7))
if iK<=0{goto bW
}
bX:m.G0=i+80
lx= *_i32(a,uint32(l7))
if lx<=0{goto M
}
j=b
l=ax
goto c
O:goto bV
bN:iz= *_i32(a,uint32(l1)+16)
iA=Fn35538(m,aa,iz)
a=m.M
a0=iA
goto P
bO:dZ=iC
goto bP
bQ:bV=1
goto bR
bS:iF= *_i32(a,uint32(l1)+16)
d0=iF+bV
*_i32(a,uint32(l1)+16)=d0
iG= *_i32(a,uint32(a1)+8)
d1=int32(*_i16(a,uint32(a1)+4))
if d1<0{goto bY
}
d2=d1>>5
bZ:if d0!=d2{aa=a1
goto q
}
d3=0
*_i32(a,uint32(l1)+12)=d3
aa=d3
goto q
bY:d2=iG
goto bZ
bT:bY=iI
goto bU
bW:iL=2
*_u16(a,uint32(i)+20)=uint16(iL)
*_i32(a,uint32(i)+16)=26254004
ab=i+16
d7= *_i32(a,uint32(l1)+12)
if d7!=0{goto b0
}
eb=0
iQ= *_i32(a,uint32(ab)+8)
ec=int32(*_i16(a,uint32(ab)+4))
if ec<eb{goto b1
}
ed=ec>>5
b2:iR= *_i32(a,uint32(l1))
iS= *_i32(a,uint32(l1)+4)
iT= *_i32(a,uint32(iS)+4)
iU=Fn35558(m,ab,eb,ed,iR,iT,2147483647)
a=m.M
iV=m.ExcPending
if iV!=0{goto a
}
b3: *_i64(a,uint32(i)+8)= -4294967296
*_i32(a,uint32(i)+4)=25935596
f=i+16
ee=i+4
iW=m.G0
e=iW-160
m.G0=e
iX= *_i32(a,uint32(l7))
if 0<iX{goto k
}
iY= *_i32(a,uint32(f)+8)
bZ=int32(*_i16(a,uint32(f)+4))
if bZ<0{goto b4
}
ac=bZ>>5
b5:G= *_i32(a,uint32(ee)+4)
if ac<G+5{goto b6
}
if uint32(ac)<=uint32(G){goto l
}
b0=i+22
iZ= *_i32(a,uint32(f)+16)
if bZ&2!=0{goto b7
}
ay=iZ
b8:i0=int32(*_u16(a,uint32(ay+G<<1)))
switch i0-91{case 0:goto b9
case 1:goto ca
default:}
l: *_i32(a,uint32(l7))=1
k:m.G0=e+160
lo= *_i32(a,uint32(l7))
if 0<lo{goto Q
}
br= *_i32(a,uint32(i)+8)
if br==0{goto cb
}
c4= *_i32(a,uint32(l1)+12)
if c4!=0{goto cc
}
c5= *_i32(a,uint32(l1)+4)
lr= *_i32(a,uint32(c5)+4)
gr=lr+br
*_i32(a,uint32(c5)+4)=gr
gs= *_i32(a,uint32(l1))
ls= *_i32(a,uint32(gs)+8)
gt=int32(*_i16(a,uint32(gs)+4))
if gt<0{goto cd
}
c6=gt>>5
ce:if gr<=c6{goto v
}
*_i32(a,uint32(c5)+4)=c6
v:lt=Fn35560(m,b+112,i+16,0,br)
a=m.M
lu=m.ExcPending
if lu!=0{goto a
}
Q:lv=Fn35521(m,i+16)
a=m.M
lw=m.ExcPending
if lw!=0{goto a
}
goto bX
b0:d8=0
iM= *_i32(a,uint32(ab)+8)
d9=int32(*_i16(a,uint32(ab)+4))
if d9<d8{goto cf
}
ea=d9>>5
cg:iN= *_i32(a,uint32(l1)+16)
iO=Fn35558(m,ab,d8,ea,d7,iN,2147483647)
a=m.M
iP=m.ExcPending
if iP!=0{goto a
}
goto b3
cf:ea=iM
goto cg
b1:ed=iQ
goto b2
b4:ac=iY
goto b5
b6: *_i32(a,uint32(l7))=1
goto k
R:if af<0{goto ch
}
ci=int32(*_i16(a,uint32(f)+4))
eW=ci>>5
eX=61
cj= *_i32(a,uint32(e)+148)
if cj<0{goto ci
}
eY= *_i32(a,uint32(f)+8)
if ci<0{goto cj
}
ck=eW
ck:if cj<ck{goto cl
}
eZ=ck
cm:e0=eY
aD=eZ
cn:if ci<0{goto co
}
e1=eW
cp:cl=e1-aD
jm= *_i32(a,uint32(f)+16)
e2=int32(*_u16(a,uint32(f)+4))
if e2&2!=0{goto cq
}
cm=jm
cr:jn= *_i32(a,uint32(f)+8)
e3=base.I32_extend16_s(e2)
if e3<0{goto cs
}
a9=e3>>5
ct:if aD<a9{goto cu
}
e4=a9
cv:e5=0
if e5<=aD{goto cw
}
cn=e5
cx:e6=0
jo=m.G0
co=jo-16
m.G0=co
*_u16(a,uint32(co)+14)=uint16(eX)
e7=a9-cn
if cl<e7{goto cy
}
e8=e7
cz:e9=0
if e9<=cl{goto cA
}
cp=e9
cB:if cp<=0{bb=e6
goto S
}
fa=cp<<1
ba=cm+cn<<1
cC:jp=int32(*_u16(a,uint32(ba)))
if eX==jp{goto cD
}
fb=2
fc=fa-fb
if fc!=0{fa=fc
ba=ba+fb
goto cC
}
bb=e6
S:m.G0=co+16
if bb!=0{goto cE
}
bc= -1
cF:fd=2
*_u16(a,uint32(e)+88)=uint16(fd)
fe=26254004
*_i32(a,uint32(e)+84)=fe
*_u16(a,uint32(e)+24)=uint16(fd)
*_i32(a,uint32(e)+20)=fe
jq= *_i32(a,uint32(f))
ff= *_i32(a,uint32(jq)+12)
fg= *_i32(a,uint32(e)+148)
if ch|base.B2i32(uint32(af)<=uint32(bc))==0{goto cG
}
m.T0[ff].(func(*base.Module,int32,int32,int32,int32))(m,f,fg,af,e+84)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
if ch==0{goto T
}
jw=Fn35527(m,e+20,e+84)
a=m.M
jx=m.ExcPending
if jx!=0{goto a
}
fh=e+84
jy=int32(*_u8(a,uint32(fh)+4))
if jy&1!=0{goto cH
}
cI: *_i32(a,uint32(e)+156)=2
*_i32(a,uint32(e)+152)=26253934
oo= *_i64(a,uint32(e)+152)
*_i64(a,uint32(e)+8)=oo
jA= *_i32(a,uint32(e)+92)
fi=int32(*_i16(a,uint32(e)+88))
if fi<0{goto cJ
}
fj=fi>>5
cK:Fn35559(m,e+84,fj,e+8)
a=m.M
jB=m.ExcPending
if jB!=0{goto a
}
T:bd=e+84
ag=e+20
jC=m.G0
c=jC-256
m.G0=c
jD= *_i32(a,uint32(l7))
if 0<jD{goto r
}
jE= *_i32(a,uint32(h)+24)
jF= *_i32(a,uint32(h)+48)
if jE|jF!=0{goto r
}
fk=int32(*_u16(a,uint32(bd)+4))
cq=base.I32_extend16_s(fk)
if fk&17!=0{cr=0
goto U
}
if cq&2!=0{cr=e+90
goto U
}
jG= *_i32(a,uint32(bd)+16)
cr=jG
U:jH= *_i32(a,uint32(bd)+8)
if cq<0{goto cL
}
fl=cq>>5
cM:be=cr
aE=fl
cN:if aE<0{goto cO
}
if aE==0{goto cP
}
jI=int32(*_u16(a,uint32(be)))
fn=aE-1
bf=jI
cQ:if uint32(bf)<=127{goto cR
}
cS:cs=0
V:if cs!=0{goto cT
}
cU: *_i32(a,uint32(l7))=1
r:m.G0=c+256
lg= *_i32(a,uint32(l7))
if lg<=0{goto cV
}
cW:lk=Fn35521(m,e+20)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
lm=Fn35521(m,e+84)
a=m.M
ln=m.ExcPending
if ln!=0{goto a
}
goto k
cX:eG=125
if cb<ae{goto cY
}
eH=ae
cZ:if-1<=aB{goto c0
}
aC=0
c1:cc=ae-aC
jh= *_i32(a,uint32(f)+16)
eI=int32(*_u16(a,uint32(f)+4))
if eI&2!=0{goto c2
}
cd=jh
c3:ji= *_i32(a,uint32(f)+8)
eJ=base.I32_extend16_s(eI)
if eJ<0{goto c4
}
a6=eJ>>5
c5:if aC<a6{goto c6
}
eK=a6
c7:eL=0
if eL<=aC{goto c8
}
ce=eL
c9:eM=0
jj=m.G0
cf=jj-16
m.G0=cf
*_u16(a,uint32(cf)+14)=uint16(eG)
eN=a6-ce
if cc<eN{goto da
}
eO=eN
db:eP=0
if eP<=cc{goto dc
}
cg=eP
dd:if cg<=0{a8=eM
goto W
}
eQ=cg<<1
a7=cd+ce<<1
de:jk=int32(*_u16(a,uint32(a7)))
if eG==jk{goto df
}
eR=2
eS=eQ-eR
if eS!=0{eQ=eS
a7=a7+eR
goto de
}
a8=eM
W:m.G0=cf+16
if a8!=0{goto dg
}
eT= -1
dh:ch=base.B2i32(b8==78)
eU=1
eV=base.B2i32(b8!=80)
af=eT
goto R
ca:ey=G+1
if uint32(ey)<uint32(ac){goto di
}
dj:eA=G+1
if uint32(ac)<=uint32(eA){goto l
}
eB=78
ja=int32(*_u16(a,uint32(ay+eA<<1)))
if ja!=eB{goto l
}
b8=eB
dk: *_i32(a,uint32(e)+148)=G+2
eC=int32(*_u16(a,uint32(f)+4))
b9=base.I32_extend16_s(eC)
if eC&17!=0{a5=0
goto X
}
if b9&2!=0{a5=i+22
goto X
}
jb= *_i32(a,uint32(f)+16)
a5=jb
X:eD= *_i32(a,uint32(e+148))
jc= *_i32(a,uint32(f)+8)
if b9<0{goto dl
}
eE=b9>>5
dm:jd=Fn34581(m,a5+eD<<1,eE-eD)
a=m.M
aB=(jd-a5)>>1
je= *_i32(a,uint32(f)+8)
ca=int32(*_i16(a,uint32(f)+4))
if ca<0{goto dn
}
ae=ca>>5
do:if aB==ae{goto Y
}
cb=aB+1
*_i32(a,uint32(e)+148)=cb
if uint32(ae)<=uint32(aB){goto Y
}
jf= *_i32(a,uint32(f)+16)
if ca&2!=0{goto dp
}
eF=jf
dq:jg=int32(*_u16(a,uint32(aB<<1+eF)))
if jg==123{goto cX
}
Y: *_i32(a,uint32(l7))=1
goto k
b9:ef=G+1
if uint32(ac)<=uint32(ef){goto l
}
b1=1
i1=int32(*_u16(a,uint32(ay+ef<<(uint(b1)%32))))
if i1!=58{goto l
}
eg=2
*_i32(a,uint32(e)+148)=G+eg
eh=0
ei=int32(*_u16(a,uint32(f)+4))
b2=base.I32_extend16_s(ei)
if ei&17!=0{a2=eh
goto Z
}
if b2&2!=0{a2=i+22
goto Z
}
i2= *_i32(a,uint32(f)+16)
a2=i2
Z:ej= *_i32(a,uint32(e+148))
i3= *_i32(a,uint32(f)+8)
if b2<0{goto dr
}
ek=b2>>5
ds:i4=Fn34581(m,a2+ej<<1,ek-ej)
a=m.M
Q=(i4-a2)>>1
*_i32(a,uint32(e)+148)=Q
i5= *_i32(a,uint32(f)+8)
b3=int32(*_i16(a,uint32(f)+4))
if b3<0{goto dt
}
ad=b3>>5
du:if base.B2i32(ad<=Q)|base.B2i32(uint32(ad)<=uint32(Q))!=0{az=Q
b4=b1
goto aa
}
i6= *_i32(a,uint32(f)+16)
if b3&2!=0{goto dv
}
el=i6
dw:i7=int32(*_u16(a,uint32(Q<<1+el)))
if i7!=94{az=Q
b4=b1
goto aa
}
em=Q+1
*_i32(a,uint32(e)+148)=em
az=em
b4=0
aa:if az<ad{goto dx
}
en=ad
dy:eo=0
if eo<=az{goto dz
}
aA=eo
dA:b5=ad-aA
a3=int32(*_i16(a,uint32(f)+4))
if a3&1!=0{ex= -1
goto dB
}
i8= *_i32(a,uint32(f)+16)
if a3&2!=0{goto dC
}
b6=i8
dD:i9= *_i32(a,uint32(f)+8)
if a3<0{goto dE
}
a4=a3>>5
dF:if aA<a4{goto dG
}
ep=a4
dH:eq=0
if eq<=aA{goto dI
}
b7=eq
dJ:er=a4-b7
if b5<er{goto dK
}
es=er
dL:et=0
if et<=b5{goto dM
}
eu=et
dN:ev=Fn35764(m,b6+b7<<1,eu,26253928,2)
a=m.M
if ev!=0{goto dO
}
ew= -1
dP:ex=ew
dB:ch=eh
eU=eg
eV=b4
af=ex
goto R
b7:ay=b0
goto b8
dr:ek=i3
goto ds
dt:ad=i5
goto du
dv:el=b0
goto dw
dx:en=az
goto dy
dz:aA=en
goto dA
dC:b6=i+22
goto dD
dE:a4=i9
goto dF
dG:ep=aA
goto dH
dI:b7=ep
goto dJ
dK:es=b5
goto dL
dM:eu=es
goto dN
dO:ew=(ev-b6)>>1
goto dP
di:ez=int32(*_u16(a,uint32(ay+ey<<1)))
if ez&65503==80{b8=ez
goto dk
}
goto dj
dl:eE=jc
goto dm
dn:ae=je
goto do
dp:eF=b0
goto dq
cY:eH=cb
goto cZ
c0:aC=eH
goto c1
c2:cd=i+22
goto c3
c4:a6=ji
goto c5
c6:eK=aC
goto c7
c8:ce=eK
goto c9
da:eO=cc
goto db
dc:cg=eO
goto dd
df:a8=a7
goto W
dg:eT=(a8-cd)>>1
goto dh
ch: *_i32(a,uint32(l7))=1
goto k
ci:jl= *_i32(a,uint32(f)+8)
e0=jl
aD=0
goto cn
cj:ck=eY
goto ck
cl:eZ=cj
goto cm
co:e1=e0
goto cp
cq:cm=i+22
goto cr
cs:a9=jn
goto ct
cu:e4=aD
goto cv
cw:cn=e4
goto cx
cy:e8=cl
goto cz
cA:cp=e8
goto cB
cD:bb=ba
goto S
cE:bc=(bb-cm)>>1
goto cF
cG:m.T0[ff].(func(*base.Module,int32,int32,int32,int32))(m,f,fg,bc,e+84)
a=m.M
jr=m.ExcPending
if jr!=0{goto a
}
js= *_i32(a,uint32(f))
jt= *_i32(a,uint32(js)+12)
m.T0[jt].(func(*base.Module,int32,int32,int32,int32))(m,f,bc+1,af,e+20)
a=m.M
ju=m.ExcPending
if ju!=0{goto a
}
goto T
cH:jz=2
*_u16(a,uint32(fh)+4)=uint16(jz)
goto cI
cJ:fj=jA
goto cK
dQ:bi=0
*_i32(a,uint32(c)+252)=bi
fs=40
*_i32(a,uint32(c)+204)=fs
*_u16(a,uint32(c)+208)=uint16(bi)
*_i32(a,uint32(c)+200)=c+209
*_i32(a,uint32(c)+196)=bi
*_i32(a,uint32(c)+148)=fs
*_i32(a,uint32(c)+144)=c+153
*_u16(a,uint32(c)+152)=uint16(bi)
jO=Fn34276(m,c+200,bd,l7)
a=m.M
jP=m.ExcPending
if jP!=0{goto a
}
jQ=Fn34276(m,c+144,ag,l7)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
jS= *_i32(a,uint32(l7))
if 0<jS{goto b
}
ft= *_i32(a,uint32(c)+200)
jT= *_i32(a,uint32(ag)+8)
fu=int32(*_i16(a,uint32(ag)+4))
if fu<0{goto dR
}
fv=fu>>5
dS:if 0<fv{goto dT
}
f6=8192
f7=Fn34588(m,f6,ft)
a=m.M
kJ=m.ExcPending
if kJ!=0{goto a
}
if f7!= -1{R=f6
S=f7
goto e
}
f8=4106
kK= *_i32(a,uint32(c)+200)
f9=Fn34588(m,f8,kK)
a=m.M
kL=m.ExcPending
if kL!=0{goto a
}
if f9!= -1{R=f8
S=f9
goto e
}
kM= *_i32(a,uint32(c)+200)
ga=Fn34587(m,kM)
a=m.M
kN=m.ExcPending
if kN!=0{goto a
}
if uint32(ga)<76{goto dU
}
kO= *_i32(a,uint32(c)+200)
cG=26253908
cH=kO
dV:cI=cG
bl=256
dW:cJ=int32(*_u8(a,uint32(cI)))
cK=base.I32_extend8_s(cJ)
switch cJ-32{case 0,13:goto ab
case 1,2,3,4,5,6,7,8,9,10,11,12:goto dX
default:}
if cJ==95{goto ab
}
dX:if 4<uint32((cK-9)&255){goto dY
}
ab:cI=cI+1
bl=bl+256
goto dW
cL:fl=jH
goto cM
cO:fm=int32(*_u16(a,uint32(be)))
if fm!=0{fn=aE
bf=fm
goto cQ
}
cs=1
goto V
cP:cs=1
goto V
cR:jJ= *_i32(a,uint32(int32(uint32(bf)>>3)&8188)+uint32(_consts[47]))
if int32(uint32(jJ)>>(uint(bf)%32))&1!=0{be=be+2
aE=fn
goto cN
}
goto cS
cT:fo=int32(*_u16(a,uint32(ag)+4))
ct=base.I32_extend16_s(fo)
if fo&17!=0{cu=0
goto ac
}
if ct&2!=0{cu=e+26
goto ac
}
jK= *_i32(a,uint32(ag)+16)
cu=jK
ac:jL= *_i32(a,uint32(ag)+8)
if ct<0{goto dZ
}
fp=ct>>5
d0:bg=cu
aF=fp
d1:if aF<0{goto d2
}
if aF==0{goto d3
}
jM=int32(*_u16(a,uint32(bg)))
fr=aF-1
bh=jM
d4:if uint32(bh)<=127{goto d5
}
d6:cv=0
ad:if cv!=0{goto dQ
}
goto cU
dZ:fp=jL
goto d0
d2:fq=int32(*_u16(a,uint32(bg)))
if fq!=0{fr=aF
bh=fq
goto d4
}
cv=1
goto ad
d3:cv=1
goto ad
d5:jN= *_i32(a,uint32(int32(uint32(bh)>>3)&8188)+uint32(_consts[47]))
if int32(uint32(jN)>>(uint(bh)%32))&1!=0{bg=bg+2
aF=fr
goto d1
}
goto d6
b:la=int32(*_u8(a,uint32(c)+152))
if la!=0{goto d7
}
d8:ld=int32(*_u8(a,uint32(c)+208))
if ld==0{goto r
}
le= *_i32(a,uint32(c)+200)
Fn34280(m,le)
a=m.M
lf=m.ExcPending
if lf!=0{goto a
}
goto r
ae:k8=int32(*_u8(a,uint32(h)+20))
if k8&1==0{goto b
}
k9= *_i32(a,uint32(l7))
if 0<k9{goto b
}
*_i32(a,uint32(l7))=7
goto b
e:k6=Fn35488(m,h,R,S,l7)
a=m.M
k7=m.ExcPending
if k7!=0{goto a
}
goto ae
d9:R=H
S=base.I32_trunc_sat_f64_s(aT)
goto e
dR:fv=jT
goto dS
dT:H=Fn34587(m,ft)
a=m.M
jU=m.ExcPending
if jU!=0{goto a
}
if H== -1{goto ea
}
if H==4101{goto eb
}
ah=H
ec:if ah==8192{goto af
}
if uint32(ah)<76{goto af
}
if 26<uint32(ah-4096){goto ed
}
af:jV= *_i32(a,uint32(c)+144)
fw=Fn34588(m,ah,jV)
a=m.M
jW=m.ExcPending
if jW!=0{goto a
}
if fw!= -1{R=ah
S=fw
goto e
}
fx=H-4098
if 15<uint32(fx){goto ag
}
if int32(1)<<(uint(fx)%32)&49153==0{goto ag
}
jX= *_i32(a,uint32(c)+144)
aT=Fn38019(m,jX,c)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
jZ= *_i32(a,uint32(c))
j0=int32(*_u8(a,uint32(jZ)))
if j0!=0{goto w
}
if base.F64_ge(aT,float64(0))==0{goto w
}
if base.F64_le(aT,float64(255))==0{goto w
}
if base.F64_eq(aT,base.F64_trunc(aT))!=0{goto d9
}
w: *_i32(a,uint32(l7))=1
goto b
ea: *_i32(a,uint32(l7))=1
goto b
ed:switch H-16384{case 0:goto ee
case 1,2,3,4,6,7,8,9,10:goto ah
case 5:goto ef
case 11:goto eg
default:}
switch H-28672{case 0:goto eh
case 1:goto ei
default:}
if H!=12288{goto ah
}
j1= *_i32(a,uint32(c)+144)
op=Fn38019(m,j1,c+140)
a=m.M
j2=m.ExcPending
if j2!=0{goto a
}
*_f64(a,uint32(c))=op
j3= *_i32(a,uint32(c)+140)
j4=int32(*_u8(a,uint32(j3)))
if j4!=0{goto ej
}
j5=Fn35468(m,12288,l7)
a=m.M
j6=m.ExcPending
if j6!=0{goto a
}
Fn35487(m,h,22911,c,j5,l7)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
goto b
eb:ah=8192
goto ec
ag: *_i32(a,uint32(l7))=1
goto b
ah: *_i32(a,uint32(l7))=1
goto b
ei:f4=28673
kH= *_i32(a,uint32(c)+144)
f5=Fn34588(m,f4,kH)
a=m.M
kI=m.ExcPending
if kI!=0{goto a
}
if f5!= -1{R=f4
S=f5
goto e
}
*_i32(a,uint32(l7))=1
goto b
eh:kF= *_i32(a,uint32(c)+144)
f3=Fn34588(m,4106,kF)
a=m.M
kG=m.ExcPending
if kG!=0{goto a
}
if f3!= -1{goto ek
}
*_i32(a,uint32(l7))=1
goto b
ee:kk= *_i32(a,uint32(c)+144)
fK=kk
J=0
el:fL=c+J
fM=fL-1
aH=fK
ai:cz=int32(*_u8(a,uint32(aH)))
if cz!=32{goto em
}
fN=aH+1
if J==0{aH=fN
goto ai
}
kl=int32(*_u8(a,uint32(fM)))
if kl==32{aH=fN
goto ai
}
en: *_u8(a,uint32(fL))=uint8(cz)
cA=1
fO=J|cA
fP=c+fO
fQ=fP-cA
bk=aH+cA
eo:cB=int32(*_u8(a,uint32(bk)))
if cB!=32{goto ep
}
km=int32(*_u8(a,uint32(fQ)))
if km==32{bk=bk+1
goto eo
}
eq:if J==126{goto er
}
*_u8(a,uint32(fP))=uint8(cB)
fK=bk+1
J=J+2
goto el
eg: *_i32(a,uint32(l7))=1
goto b
ef:j8= *_i32(a,uint32(c)+144)
fy=j8
I=0
es:fz=c+I
fA=fz-1
aG=fy
aj:cw=int32(*_u8(a,uint32(aG)))
if cw!=32{goto et
}
fB=aG+1
if I==0{aG=fB
goto aj
}
j9=int32(*_u8(a,uint32(fA)))
if j9==32{aG=fB
goto aj
}
eu: *_u8(a,uint32(fz))=uint8(cw)
cx=1
fC=I|cx
fD=c+fC
fE=fD-cx
bj=aG+cx
ev:cy=int32(*_u8(a,uint32(bj)))
if cy!=32{goto ew
}
ka=int32(*_u8(a,uint32(fE)))
if ka==32{bj=bj+1
goto ev
}
ex:if I==126{goto ey
}
*_u8(a,uint32(fD))=uint8(cy)
fy=bj+1
I=I+2
goto es
ej: *_i32(a,uint32(l7))=1
goto b
ak:if fJ==0{goto ez
}
kd=Fn35381(m,2,c,l7)
a=m.M
ke=m.ExcPending
if ke!=0{goto a
}
kf= *_i32(a,uint32(l7))
if kf<=0{goto eA
}
*_i32(a,uint32(l7))=1
goto b
eB:if fH!=0{goto eC
}
kb=int32(*_u8(a,uint32(fG)))
fI=fF-base.B2i32(kb==32)
eD:kc=0
*_u8(a,uint32(fI+c))=uint8(kc)
fJ=1
goto ak
al:goto eB
et:if cw!=0{goto eu
}
fF=I
fG=fA
fH=base.B2i32(I==0)
goto al
ew:if cy!=0{goto ex
}
fF=fC
fG=fE
fH=0
goto al
ey:fJ=0
goto ak
eC:fI=0
goto eD
ez: *_i32(a,uint32(l7))=1
goto b
eA:kg=Fn35438(m,h)
a=m.M
kh=m.ExcPending
if kh!=0{goto a
}
ki=Fn35407(m,h,kd)
a=m.M
kj=m.ExcPending
if kj!=0{goto a
}
goto b
am:if fV==0{goto eE
}
cC=0
kp=m.G0
x=kp-16
m.G0=x
ai=c+140
if ai==cC{goto x
}
if c==0{B=cC
goto f
}
kq=Fn37980(m,c,x+12,10)
a=m.M
kr=m.ExcPending
if kr!=0{goto a
}
*_u8(a,uint32(ai))=uint8(kq)
cD= *_i32(a,uint32(x)+12)
if cD==c{B=cC
goto f
}
fW=1
ks=int32(*_u8(a,uint32(cD)))
if ks!=46{B=fW
goto f
}
fX=cD+1
kt=Fn37980(m,fX,x+12,10)
a=m.M
ku=m.ExcPending
if ku!=0{goto a
}
*_u8(a,uint32(ai)+1)=uint8(kt)
cE= *_i32(a,uint32(x)+12)
if fX==cE{B=fW
goto f
}
fY=2
kv=int32(*_u8(a,uint32(cE)))
if kv!=46{B=fY
goto f
}
fZ=cE+1
kw=Fn37980(m,fZ,x+12,10)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
*_u8(a,uint32(ai)+2)=uint8(kw)
cF= *_i32(a,uint32(x)+12)
if fZ==cF{B=fY
goto f
}
f0=3
ky=int32(*_u8(a,uint32(cF)))
if ky!=46{B=f0
goto f
}
f1=cF+1
kz=Fn37980(m,f1,x+12,10)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
*_u8(a,uint32(ai)+3)=uint8(kz)
kB= *_i32(a,uint32(x)+12)
if kB!=f1{goto x
}
B=f0
f:f2=4-B
if f2==0{goto x
}
base.MemoryFill(m,B+ai,int32(0),f2)
x:m.G0=x+16
kC=Fn35468(m,16384,l7)
a=m.M
kD=m.ExcPending
if kD!=0{goto a
}
Fn35487(m,h,22912,c+140,kC,l7)
a=m.M
kE=m.ExcPending
if kE!=0{goto a
}
goto b
eF:if fT!=0{goto eG
}
kn=int32(*_u8(a,uint32(fS)))
fU=fR-base.B2i32(kn==32)
eH:ko=0
*_u8(a,uint32(fU+c))=uint8(ko)
fV=1
goto am
an:goto eF
em:if cz!=0{goto en
}
fR=J
fS=fM
fT=base.B2i32(J==0)
goto an
ep:if cB!=0{goto eq
}
fR=fO
fS=fQ
fT=0
goto an
er:fV=0
goto am
eG:fU=0
goto eH
eE: *_i32(a,uint32(l7))=1
goto b
ek:R=28672
S=f3
goto e
dU:R=ga
S=1
goto e
eI:if ge==0{goto eJ
}
kT= *_i32(a,uint32(c)+200)
cO=26253912
cP=kT
eK:cQ=cO
bn=256
eL:cR=int32(*_u8(a,uint32(cQ)))
cS=base.I32_extend8_s(cR)
switch cR-32{case 0,13:goto ao
case 1,2,3,4,5,6,7,8,9,10,11,12:goto eM
default:}
if cR==95{goto ao
}
eM:if 4<uint32((cS-9)&255){goto eN
}
ao:cQ=cQ+1
bn=bn+256
goto eL
dY:if cK!=0{goto eO
}
aI=bl
eP:bm=256
cL=cH
eQ:cM=int32(*_u8(a,uint32(cL)))
cN=base.I32_extend8_s(cM)
switch cM-32{case 0,13:goto ap
case 1,2,3,4,5,6,7,8,9,10,11,12:goto eR
default:}
if cM==95{goto ap
}
eR:if 4<uint32((cN-9)&255){goto eS
}
ap:bm=bm+256
cL=cL+1
goto eQ
eO:kP=Fn34283(m,cK)
a=m.M
aI=kP&255+bl
goto eP
eS:if cN!=0{goto eT
}
aJ=bm
eU:if(aJ|aI)&255==0{goto eV
}
if aJ!=aI{goto eW
}
eX:gd=8
cG=cG+aI>>(uint(gd)%32)
cH=cH+aJ>>(uint(gd)%32)
goto dV
eT:kQ=Fn34283(m,cN)
a=m.M
aJ=kQ&255+bm
goto eU
aq:goto eI
eV:ge=0
goto aq
eW:gb=255
gc=aI&gb-aJ&gb
if gc!=0{ge=gc
goto aq
}
goto eX
eJ:kR=Fn35437(m,h,0,1114111)
a=m.M
kS=m.ExcPending
if kS!=0{goto a
}
goto b
eY:if gi==0{goto eZ
}
kY= *_i32(a,uint32(c)+200)
cW=26253918
cX=kY
e0:cY=cW
bp=256
e1:cZ=int32(*_u8(a,uint32(cY)))
c0=base.I32_extend8_s(cZ)
switch cZ-32{case 0,13:goto ar
case 1,2,3,4,5,6,7,8,9,10,11,12:goto e2
default:}
if cZ==95{goto ar
}
e2:if 4<uint32((c0-9)&255){goto e3
}
ar:cY=cY+1
bp=bp+256
goto e1
eN:if cS!=0{goto e4
}
aK=bn
e5:bo=256
cT=cP
e6:cU=int32(*_u8(a,uint32(cT)))
cV=base.I32_extend8_s(cU)
switch cU-32{case 0,13:goto as
case 1,2,3,4,5,6,7,8,9,10,11,12:goto e7
default:}
if cU==95{goto as
}
e7:if 4<uint32((cV-9)&255){goto e8
}
as:bo=bo+256
cT=cT+1
goto e6
e4:kU=Fn34283(m,cS)
a=m.M
aK=kU&255+bn
goto e5
e8:if cV!=0{goto e9
}
aL=bo
fa:if(aL|aK)&255==0{goto fb
}
if aL!=aK{goto fc
}
fd:gh=8
cO=cO+aK>>(uint(gh)%32)
cP=cP+aL>>(uint(gh)%32)
goto eK
e9:kV=Fn34283(m,cV)
a=m.M
aL=kV&255+bo
goto fa
at:goto eY
fb:gi=0
goto at
fc:gf=255
gg=aK&gf-aL&gf
if gg!=0{gi=gg
goto at
}
goto fd
eZ:kW=Fn35437(m,h,0,127)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
goto b
fe:if gm!=0{goto ff
}
k1=Fn35488(m,h,8192,1,l7)
a=m.M
k2=m.ExcPending
if k2!=0{goto a
}
k3=Fn35448(m,k1)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
Fn35445(m,k3)
a=m.M
k5=m.ExcPending
if k5!=0{goto a
}
goto ae
e3:if c0!=0{goto fg
}
aM=bp
fh:bq=256
c1=cX
fi:c2=int32(*_u8(a,uint32(c1)))
c3=base.I32_extend8_s(c2)
switch c2-32{case 0,13:goto au
case 1,2,3,4,5,6,7,8,9,10,11,12:goto fj
default:}
if c2==95{goto au
}
fj:if 4<uint32((c3-9)&255){goto fk
}
au:bq=bq+256
c1=c1+1
goto fi
fg:kZ=Fn34283(m,c0)
a=m.M
aM=kZ&255+bp
goto fh
fk:if c3!=0{goto fl
}
aN=bq
fm:if(aN|aM)&255==0{goto fn
}
if aN!=aM{goto fo
}
fp:gl=8
cW=cW+aM>>(uint(gl)%32)
cX=cX+aN>>(uint(gl)%32)
goto e0
fl:k0=Fn34283(m,c3)
a=m.M
aN=k0&255+bq
goto fm
av:goto fe
fn:gm=0
goto av
fo:gj=255
gk=aM&gj-aN&gj
if gk!=0{gm=gk
goto av
}
goto fp
ff: *_i32(a,uint32(l7))=1
goto b
d7:lb= *_i32(a,uint32(c)+144)
Fn34280(m,lb)
a=m.M
lc=m.ExcPending
if lc!=0{goto a
}
goto d8
cV:if eV==0{goto fq
}
fr: *_i32(a,uint32(ee)+4)=af+eU
goto cW
fq:lh=Fn35448(m,h)
a=m.M
li=m.ExcPending
if li!=0{goto a
}
Fn35445(m,lh)
a=m.M
lj=m.ExcPending
if lj!=0{goto a
}
goto fr
cb: *_i32(a,uint32(l7))=65538
goto Q
cc:lp= *_i32(a,uint32(l1)+16)
gn=lp+br
*_i32(a,uint32(l1)+16)=gn
lq= *_i32(a,uint32(c4)+8)
gp=int32(*_i16(a,uint32(c4)+4))
if gp<0{goto fs
}
gq=gp>>5
ft:if gn!=gq{goto v
}
*_i32(a,uint32(l1)+12)=0
goto v
fs:gq=lq
goto ft
cd:c6=ls
goto ce
bI:Fn35410(m,l0,h)
a=m.M
lA=m.ExcPending
if lA!=0{goto a
}
bE=ax
hc=0
goto D
bK:base.Wasm_trap_unreachable()
for{}
bJ:Fn35443(m,l0,h)
a=m.M
lC=m.ExcPending
if lC!=0{goto a
}
goto N
bL:Fn35444(m,l0,h)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
goto N
y:gM=1
if aO==gM{o=s
p=d
goto d
}
q=bu
k=da
z=aO
t=db
Y=1
A=dc
Z=gM
goto i
fu:mI= *_i32(a,uint32(bw))
if mI!=26253720{o=s
p=d
goto d
}
da=aj
db=bw
dc=3
goto y
aw:mo= *_i32(a,uint32(l1)+12)
if mo!=0{goto fv
}
mp= *_i32(a,uint32(l1)+4)
mq= *_i32(a,uint32(mp)+4)
gI= *_i32(a,uint32(l1))
mr= *_i32(a,uint32(gI)+8)
gJ=int32(*_i16(a,uint32(gI)+4))
if gJ<0{goto fw
}
gK=gJ>>5
fx:gL=base.B2i32(mq==gK)
fy:if gL!=0{bI=b
bJ=d
goto m
}
bv=0
*_u8(a,uint32(b)+35)=uint8(bv)
ms=Fn35485(m,l1,n)
a=m.M
mt=m.ExcPending
if mt!=0{goto a
}
if ms!=0{goto fz
}
c8=b+36
mu= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c8))=mu
mv= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(c8)+8)=mv
mw= *_i32(a,uint32(l1)+4)
mx= *_i32(a,uint32(mw)+4)
*_i32(a,uint32(c8)+4)=mx
aj=Fn35461(m,l1,n,b+35,l7)
a=m.M
my=m.ExcPending
if my!=0{goto a
}
mz= *_i32(a,uint32(l7))
if 0<mz{j=b
l=d
goto c
}
if aj!=91{goto ax
}
mA=int32(*_u8(a,uint32(b)+35))
if mA!=0{goto ax
}
c9=b+36
mB= *_i32(a,uint32(c9))
*_i32(a,uint32(l1)+12)=mB
mC= *_i32(a,uint32(l1)+4)
mD= *_i32(a,uint32(c9)+4)
*_i32(a,uint32(mC)+4)=mD
mE= *_i32(a,uint32(c9)+8)
*_i32(a,uint32(l1)+16)=mE
da=aj
db=bv
dc=1
goto y
bo:gH=2
if y!=gH{o=s
p=d
goto d
}
if K&65535!=0{o=s
p=d
goto d
}
aO=gH
bu=38
goto aw
bp:if K&65535!=0{o=s
p=d
goto d
}
if y!=0{aO=y
bu=45
goto aw
}
gF=45
mg=Fn35404(m,l0,gF,gF)
a=m.M
mh=m.ExcPending
if mh!=0{goto a
}
mi=Fn35461(m,l1,n,b+35,l7)
a=m.M
mj=m.ExcPending
if mj!=0{goto a
}
mk= *_i32(a,uint32(l7))
if 0<mk{j=b
l=d
goto c
}
if mi!=93{o=s
p=d
goto d
}
ml=int32(*_u8(a,uint32(b)+35))
if ml!=0{o=s
p=d
goto d
}
gG=0
mm=Fn35502(m,b+112,26253902,gG,2)
a=m.M
mn=m.ExcPending
if mn!=0{goto a
}
*_i32(a,uint32(b)+20)=26253902
aP=u
L=gG
N=v
aQ=1
V=g
w=d
goto j
bq:if y==1{goto fA
}
fB:switch K&65535-38{case 0:o=s
p=d
goto d
default:case 7:goto fC
}
fD:md=93
*_u16(a,uint32(b)+24)=uint16(md)
me=Fn35502(m,b+112,b+24,0,1)
a=m.M
mf=m.ExcPending
if mf!=0{goto a
}
ha=v
hb=d
goto G
br:lF=Fn35404(m,l0,g,g)
a=m.M
lG=m.ExcPending
if lG!=0{goto a
}
Fn35450(m,b+112,g,0)
a=m.M
lH=m.ExcPending
if lH!=0{goto a
}
goto bs
bt:lI= *_i32(a,uint32(bs)+8)
if bt<0{goto fE
}
gu=bt>>5
fF:if 0<uint32(gu){goto fG
}
fH:goto bu
fE:gu=lI
goto fF
fG:lJ=bt&31|0
*_u16(a,uint32(bs)+4)=uint16(lJ)
goto fH
bv:gy=0
goto by
bw:gx=lN
goto bx
bA:lQ=int32(*_u8(a,uint32(b)+35))
if lQ==0{goto bg
}
goto bB
bC:gD=0
goto bF
bD:gC=lW
goto bE
fA:lX=Fn35404(m,l0,g,g)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
Fn35450(m,b+112,g,0)
a=m.M
lZ=m.ExcPending
if lZ!=0{goto a
}
goto fB
fC:gE=45
l8=Fn35404(m,l0,gE,gE)
a=m.M
l9=m.ExcPending
if l9!=0{goto a
}
ma=45
*_u16(a,uint32(b)+24)=uint16(ma)
mb=Fn35502(m,b+112,b+24,0,1)
a=m.M
mc=m.ExcPending
if mc!=0{goto a
}
goto fD
fv:gL=0
goto fy
fw:gK=mr
goto fx
fz:da=u
db=bv
dc=2
goto y
ax:if l2==0{K=bu
u=aj
y=aO
c7=bv
goto L
}
mF= *_i32(a,uint32(l2))
mG= *_i32(a,uint32(mF)+12)
bw=m.T0[mG].(func(*base.Module,int32,int32)int32)(m,l2,aj)
a=m.M
mH=m.ExcPending
if mH!=0{goto a
}
if bw==0{K=bu
u=aj
y=aO
c7=bw
goto L
}
goto fu
bm:if base.B2i32(K&65535==0)&gN==0{*_i32(a,uint32(l7))=65538
j=b
l=d
goto c
}
if y==1{goto fI
}
fJ:mU=Fn35407(m,l0,65535)
a=m.M
mV=m.ExcPending
if mV!=0{goto a
}
mW=36
*_u16(a,uint32(b)+24)=uint16(mW)
gO=1
mX=Fn35502(m,b+112,b+24,0,gO)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
mZ=93
*_u16(a,uint32(b)+24)=uint16(mZ)
m0=Fn35502(m,b+112,b+24,0,1)
a=m.M
m1=m.ExcPending
if m1!=0{goto a
}
aP=u
L=y
N=1
aQ=gO
V=g
w=d
goto j
fI:mR=Fn35404(m,l0,g,g)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
Fn35450(m,b+112,g,0)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
goto fJ
a5:if q&65535!=0{aS=d
goto n
}
aP=k
L=by
N=v
aQ=0
V=k
w=d
goto j
a4:if q&65535==45{goto fK
}
nd=Fn35404(m,l0,g,g)
a=m.M
ne=m.ExcPending
if ne!=0{goto a
}
Fn35450(m,b+112,g,0)
a=m.M
nf=m.ExcPending
if nf!=0{goto a
}
dB=q
dC=k
dD=by
dE=v
dF=t
dG=A
bH=d
dH=P
goto s
fK:if k<=g{aS=d
goto n
}
m6=Fn35404(m,l0,g,k)
a=m.M
m7=m.ExcPending
if m7!=0{goto a
}
gP=0
Fn35450(m,b+112,g,gP)
a=m.M
m8=m.ExcPending
if m8!=0{goto a
}
m9=45
*_u16(a,uint32(b)+24)=uint16(m9)
na=Fn35502(m,b+112,b+24,0,1)
a=m.M
nb=m.ExcPending
if nb!=0{goto a
}
Fn35450(m,b+112,k,0)
a=m.M
nc=m.ExcPending
if nc!=0{goto a
}
g1=k
g2=gP
goto K
bh:gS=nk
goto bi
bj:ak=0
fL:nl= *_i32(a,uint32(T)+8)
df=int32(*_i16(a,uint32(T)+4))
if df<0{goto fM
}
dg=df>>5
fN:if uint32(dg)<=uint32(ak){U=65535
goto g
}
nm= *_i32(a,uint32(T)+16)
if df&2!=0{goto fO
}
dh=nm
fP:gT=dh+ak<<1
C=int32(*_u16(a,uint32(gT)))
if C&63488!=55296{U=C
goto g
}
if C&1024==0{goto fQ
}
if ak<=0{U=C
goto g
}
gW=int32(*_u16(a,uint32(gT-2)))
if gW&64512!=55296{U=C
goto g
}
U=C+gW<<10-56613888
g:di=U
fR:Fn35450(m,b+112,di,0)
a=m.M
nn=m.ExcPending
if nn!=0{goto a
}
if uint32(di)<65536{goto fS
}
gX=2
fT:gY=gX+ak
no= *_i32(a,uint32(T)+8)
gZ=int32(*_i16(a,uint32(T)+4))
if gZ<0{goto fU
}
g0=gZ>>5
fV:if gY<g0{ak=gY
goto fL
}
goto bk
fM:dg=nl
goto fN
fO:dh=b+54
goto fP
fQ:gU=ak+1
if gU==dg{U=C
goto g
}
gV=int32(*_u16(a,uint32(dh+gU<<1)))
if gV&64512!=56320{U=C
goto g
}
di=C<<10+gV-56613888
goto fR
fS:gX=1
goto fT
fU:g0=no
goto fV
bc:g6=0
goto bf
bd:g5=nv
goto be
J:g8=0
if l2!=0{goto fW
}
g9=W
fX:q=W
k=aR
z=L
v=N
t=g9
Y=3
g=V
A=g7
d=w
F=g8
goto i
fY:nM= *_i32(a,uint32(bz))
if nM!=26253720{aS=w
goto n
}
bA=aR
bB=bz
bC=3
bD=g8
goto I
fW:nJ= *_i32(a,uint32(l2))
nK= *_i32(a,uint32(nJ)+12)
bz=m.T0[nK].(func(*base.Module,int32,int32)int32)(m,l2,aR)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
if bz!=0{goto fY
}
g9=bz
goto fX
fZ:if l4&6!=0{goto f0
}
f1:if P!=0{goto f2
}
f3:if hc==0{goto f4
}
n8=Fn35452(m,l0,l3,0)
a=m.M
n9=m.ExcPending
if n9!=0{goto a
}
f5:oa=int32(*_u8(a,uint32(l0)+20))
if oa&1==0{j=b
l=bE
goto c
}
ob= *_i32(a,uint32(l7))
if 0<ob{j=b
l=bE
goto c
}
*_i32(a,uint32(l7))=7
j=b
l=bE
goto c
E:goto fZ
aS:nO= *_i32(a,uint32(l1)+16)
nP=Fn35538(m,al,nO)
a=m.M
bF=nP
goto F
aT:hf=nR
goto aU
aV:dx=1
goto aW
aX:nU= *_i32(a,uint32(l1)+16)
hg=nU+dx
*_i32(a,uint32(l1)+16)=hg
nV= *_i32(a,uint32(bG)+8)
hh=int32(*_i16(a,uint32(bG)+4))
if hh<0{goto f6
}
hi=hh>>5
f7:if hg!=hi{al=bG
goto o
}
hj=0
*_i32(a,uint32(l1)+12)=hj
al=hj
goto o
f6:hi=nV
goto f7
aY:dA=nX
goto aZ
f0:hn=1
ho=l0+bK>>(uint(hn)%32)
if bK&hn!=0{goto f8
}
hp=bL
f9:n0=m.T0[hp].(func(*base.Module,int32,int32)int32)(m,ho,l4)
a=m.M
n1=m.ExcPending
if n1!=0{goto a
}
goto f1
f8:nY= *_i32(a,uint32(ho))
nZ= *_i32(a,uint32(nY+bL))
hp=nZ
goto f9
f2:n2=Fn35448(m,l0)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
Fn35445(m,n2)
a=m.M
n4=m.ExcPending
if n4!=0{goto a
}
goto f3
f4:hq=0
n5= *_i32(a,uint32(b)+120)
hr=int32(*_i16(a,uint32(b)+116))
if hr<hq{goto ga
}
hs=hr>>5
gb:n6=Fn35560(m,l3,b+112,hq,hs)
a=m.M
n7=m.ExcPending
if n7!=0{goto a
}
goto f5
ga:hs=n5
goto gb
aO:hx=ht
goto aR
aP:hw=of
goto aQ
aM:og=Fn35414(m,l)
a=m.M
oh=m.ExcPending
if oh!=0{goto a
}
Fn33742(m,og)
a=m.M
oi=m.ExcPending
if oi!=0{goto a
}
goto C
goto C
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
