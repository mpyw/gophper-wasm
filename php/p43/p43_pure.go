//go:build !arm64 && !amd64

package p43
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p42"
"unsafe"
)
func Fn5832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var I,gr,b,gs,gt,gu,gv,cK,A,gw,gx,bS,gy,d,gz,aE int32
var gA,bT,gB,gC,gD,a0,gE,a1,gF,gG,gH,gI,cL,gJ,gK,gL int32
var gM,gN,gO,gP,bU,T,gQ,gR,gS,gT,gU,gV,gW,h,a2,gX int32
var gY,gZ,g0,g1,cM,cN,cO,g2,g3,cP,g4,C,aF,a3,cQ,cR int32
var cS,cT,cU,cV,aG,g5,ao,cW,cX,a4,a5,g6,cY,g7,g8,U int32
var a6,a7,cZ,aH,g9,ha,hb,hc,hd,ap,he,aq,c0,c1,a8,bV int32
var hf,hg,hh,hi,hj,aI,hk,hl,hm,c2,c3,hn,ho,hp,hq,hr int32
var hs,ht,hu,hv,V,hw,hx,hy,hz,hA,hB,hC,i,a9,hD,hE int32
var hF,al,hG,hH,hI,hJ,hK,hL,hM,hN,c4,c5,hO,hP,u,hQ int32
var c6,ba,bW,hR,c7,bX,c8,bb,bc,c9,hS,hT,da,bY,db,bZ int32
var b0,b1,hU,hV,hW,hX,hY,hZ,j,bd,h0,h1,h2,h3,h4,h5 int32
var h6,h7,h8,h9,ia,ib,ic,id,ie,ig,k,be,ih,ii,ij,f int32
var b2,ik,dc,il,im,in,b3,dd,io,aJ,ar,de,df,ip,dg,iq int32
var ir,is,it,iu,dh,di,iv,iw,ix,bf,dj,iy,dk,iz,dl,J int32
var iA,n,iB,iC,dm,am,iD,iE,dn,iF,iG,do,iH,iI,iJ,iK int32
var iL,dp,iM,iN,iO,iP,iQ,b4,iR,iS,iT,y,iU,iV,iW,iX int32
var iY,iZ,i0,bg,i1,dq,i2,i3,dr,i4,i5,ds,i6,i7,i8,i9 int32
var ja,jb,dt,jc,jd,je,jf,du,jg,dv,jh,ji,jj,jk,jl,N int32
var jm,jn,jo,dw,jp,jq,jr,js,jt,ju,dx,jv,dy,jw,bh,jx int32
var dz,jy,jz,jA,jB,jC,dA,jD,dB,jE,jF,jG,jH,jI,jJ,jK int32
var jL,jM,jN,jO,jP,jQ,jR,dC,jS,jT,jU,jV,jW,jX,jY,dD int32
var dE,jZ,j0,j1,j2,j3,j4,j5,j6,j7,j8,j9,ka,dF,kb,kc int32
var kd,dG,ke,kf,kg,dH,kh,ki,kj,dI,dJ,kk,kl,km,kn,ko int32
var kp,kq,kr,ks,kt,ku,kv,kw,kx,ky,kz,kA,b5,kB,kC,kD int32
var kE,kF,kG,kH,kI,dK,kJ,kK,kL,kM,kN,kO,kP,B,kQ,c int32
var dL,kR,aK,kS,kT,kU,dM,b6,kV,kW,kX,kY,bi,kZ,k0,k1 int32
var k2,dN,k3,k4,k5,k6,k7,k8,k9,la,W,lb,lc,ld,le,lf int32
var lg,lh,b7,li,lj,lk,ll,aL,bj,dO,dP,dQ,dR,dS,dT,aM int32
var lm,as,dU,dV,bk,bl,ln,dW,lo,lp,X,bm,bn,dX,aN,lq int32
var lr,ls,lt,lu,at,lv,au,dY,dZ,bo,b8,lw,lx,ly,lz,lA int32
var aO,lB,lC,lD,d0,d1,lE,lF,lG,lH,lI,lJ,lK,lL,lM,Y int32
var lN,lO,lP,lQ,lR,lS,lT,b9,lU,lV,av,lW,lX,lY,lZ,l4 int32
var l5,l6,l7,d2,d3,l8,l9,d4,x,ma,d5,bp,ca,mb,d6,cb int32
var d7,bq,br,d8,mc,md,d9,cc,ea,cd,ce,cf,me,mf,mg,mh int32
var mi,mj,cg,mk,ml,mm,mn,mo,mp,mq,mr,ms,mt,mu,mv,mw int32
var mx,my,ch,mz,mA,ci,mB,eb,mC,mD,mE,cj,ec,mF,E,K int32
var v,mG,mH,mI,ed,mJ,mK,mL,bs,mM,mN,ee,ck,ef,mO,mP int32
var mQ,eg,mR,mS,G,mT,eh,mU,cl,mV,mW,mX,mY,mZ,m0,o int32
var bt,m1,m2,ei,m3,m4,m5,m6,m7,m8,m9,na,nb,nc,ej,nd int32
var ne,nf,ng,nh,ni,nj,nk,nl,nm,nn,no,np,nq,z,nr,ns int32
var nt,nu,nv,nw,bu,nx,ny,nz,nA,nB,ek,nC,nD,nE,nF,nG int32
var el,nH,nI,nJ,nK,em,nL,nM,nN,nO,nP,nQ,O,nR,nS,nT int32
var en,nU,nV,nW,nX,eo,nY,nZ,n0,n1,n2,n3,ep,n4,n5,n6 int32
var n7,n8,n9,eq,oa,ob,oc,er,od,oe,of,og,oh,es,oi,oj int32
var ok,ol,et,bv,om,on,oo,op,eu,oq,or,os,ot,ou,bw,ov int32
var ow,ox,ev,ew,oy,oz,oA,oB,oC,oD,oE,oF,ex,oG,oH,oI int32
var oJ,oK,oL,oM,oN,oO,ey,oP,cm,oQ,oR,oS,oT,oU,oV,oW int32
var oX,oY,oZ,o0,o1,ez,o2,o3,o4,o5,o6,o7,l,o8,cn,o9 int32
var pa,pb,co,eA,pc,p,s,e,pd,pe,pf,pg,ph,aP,bx,eB int32
var eC,eD,eE,eF,eG,aQ,pi,aw,eH,eI,by,bz,pj,eJ,pk,pl int32
var Z,bA,bB,eK,aR,pm,pn,po,pp,pq,ax,pr,ay,eL,eM,bC int32
var cp,ps,pt,pu,pv,pw,px,py,pz,pA,eN,eO,pB,pC,pD,pE int32
var pF,pG,pH,pI,pJ,pK,pL,eP,pM,eQ,eR,az,pN,eS,eT,pO int32
var pP,eU,pQ,pR,pS,pT,aS,pU,pV,pW,pX,pY,eV,pZ,p0,p1 int32
var p2,eW,p3,p4,p5,cq,bD,p6,p7,eX,p8,eY,p9,qa,qb,qc int32
var qd,qe,qf,eZ,e0,qg,e1,bE,L,bF,bG,e2,aA,aB,aa,bH int32
var qh,w,e3,qi,qj,qk,ql,qm,ab,ac,e4,qn,qo,qp,cr,qq int32
var qr,qs,qt,qu,qv,qw,qx,e5,cs,qy,e6,e7,e8,qz,e9,fa int32
var ct,aT,aU,cu,aV,cv,qA,qB,qC,fb,qD,qE,qF,g,cw,qG int32
var qH,qI,qJ,qK,qL,qM,qN,qO,fc,qP,qQ,qR,qS,qT,qU,qV int32
var qW,qX,qY,qZ,fd,fe,ff,fg,an,q0,q1,q2,q3,q4,q5,q6 int32
var q7,fh,fi,q8,q9,cx,ra,rb,rc,rd,re,rf,bI,rg,rh,fj int32
var ri,rj,rk,fk,rl,rm,rn,ro,rp,rq,rr,fl,fm,rs,rt,ru int32
var rv,rw,rx,ry,rz,rA,rB,rC,rD,fn,rE,rF,ad,ae,af,ag int32
var ah,ai,aj,fo,fp,fq,q,fr,fs,ft,fu,fv,fw,bJ,rG,fx int32
var cy,fy,rH,fz,cz,fA,fB,rI,rJ,rK,rL,fC,rM,rN,rO,rP int32
var rQ,rR,rS,rT,rU,fD,rV,fE,rW,rX,bK,cA,rY,rZ,aW,r0 int32
var r1,fF,r2,r3,r4,r5,r6,r7,r8,r9,fG,aX,sa,sb,fH,sc int32
var fI,sd,bL,fJ,se,F,fK,sf,sg,sh,si,fL,fM,sj,sk,sl int32
var sm,sn,so,sp,sq,sr,ss,fN,fO,st,fP,su,sv,sw,sx,sy int32
var sz,aY,sA,sB,sC,sD,sE,bM,sF,sG,sH,sI,sJ,fQ,sK,sL int32
var sM,sN,sO,sP,sQ,sR,fR,sS,sT,fS,fT,sU,sV,sW,sX,sY int32
var sZ,s0,s1,fU,s2,bN,fV,s3,r,s4,cB,s5,s6,fW,s7,fX int32
var s8,s9,ta,tb,tc,td,te,tf,fY,tg,th,ti,tj,tk,tl,tm int32
var tn,fZ,to,tp,f0,f1,tq,tr,ts,tt,tu,tv,tw,tx,f2,ty int32
var tz,tA,tB,tC,tD,tE,cC,tF,tG,tH,tI,f3,f4,tJ,tK,tL int32
var tM,f5,tN,ak,tO,tP,tQ,tR,tS,tT,tU,tV,tW,tX,tY,tZ int32
var t0,t1,t2,t3,t4,t5,t6,f6,t7,t8,t9,ua,ub,uc,f7,ud int32
var ue,f8,uf,ug,uh,ui,uj,uk,ul,um,un,uo,f9,bO,up,uq int32
var ur,us,ga,ut,uu,uv,uw,ux,bP,uy,uz,uA,uB,uC,uD,uE int32
var uF,uG,uH,uI,uJ,uK,uL,uM,uN,uO,uP,cD,uQ,uR,uS,uT int32
var uU,uV,uW,uX,uY,uZ,u0,u1,u2,u3,u4,u5,u6,bQ,gb,u7 int32
var u8,u9,va,vb,cE,vc,vd,ve,vf,gc,vg,vh,H,vi,vj,gd int32
var aZ,ge,gf,gg,vk,cF,vl,gh,aC,vm,cG,vn,vo,cH,vp,gi int32
var t int32
var gj,vq,vr,vs,vt,P,vu,vv,Q,vw,vx,gk,vy,vz,cI,vA int64
var R,S,gl,vB,vC,vD,vE,vF,vG,gm,vH,vI,vJ,vK,vL,vM int64
var vN,vO,gn,vP,vQ,cJ,vR,vS,vT,D,vU,vV,vW,vX,vY,vZ int64
var v0,gp,v1,v2,v3,aD,v4,gq,bR,v5 int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=gu,gA,gC,gL,gO,gY,g0,hg,hs,hu,hE,hL,hO,h2,h6,h8
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ii,il,is,iF,iH,iK,iM,iP,iS,iX,i6,ji,jk,jp,jr,jz
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=jE,jM,jP,jX,j3,j9,kc,kf,kl,kp,ks,kw,kz,kB,kE,kH
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=kJ,kL,kO,kS,kW,k6,k8,li,lk,lx,lJ,lL,lU,l5,l8,ml
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=mp,mr,mz,mC,mJ,mR,m5,m9,nb,nf,nh,nl,nn,nt,nN,nP
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=nU,n0,n2,n5,n8,ob,oe,oi,oo,oy,oA,oD,oH,oJ,oN,oU
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=oW,o0,o2,o4,o6,o9,pg,ps,pu,px,pF,pH,pK,pQ,pU,pW
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=pZ,p1,p6,qi,qJ,qL,qP,qS,q1,q3,q8,re,rg,rs,ru,rx
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=rB,rO,rQ,rT,r3,r5,r8,so,sq,sv,sx,sA,sM,sO,sS,sW
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=sY,s5,ta,tc,tg,ti,tk,to,ts,tu,ty,tH,tJ,tL,tQ,tU
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=tW,tZ,t3,t9,ub,ud,uf,uh,ul,ur,uC,uH,uJ,uN,uU,uW
_,_,_,_,_,_,_,_,_=u0,u2,u4,va,vc,vg,vi,vy,vP
I=0
gr=m.G0
b=gr-480
m.G0=b
*_i64(a,uint32(b)+392)=0
gs=int32(*_u8(a,uint32(l0)+269))
if gs&1!=0{goto ay
}
cK=0
*_i32(a,uint32(l3))=cK
A= -1
if l1==cK{goto az
}
aA:Fn13316(m,l0+96)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
bS=int32(*_u16(a,uint32(l0)+268))
if bS&32!=0{goto aB
}
if bS&64!=0{goto aC
}
o8=int32(*(*uint8)(unsafe.Add(a,_consts[0])))
if o8!=0{t=A
goto c
}
if bS&8!=0{goto D
}
cn= *_i32(a,uint32(l0)+220)
if cn==0{goto D
}
o9=Fn11225(m,cn,0,0)
a=m.M
pa=m.ExcPending
if pa!=0{goto a
}
p=cn
s=I
aD:e=Fn11160(m,0)
a=m.M
pd=m.ExcPending
if pd!=0{goto a
}
if e==0{goto aE
}
if l1!=0{goto aF
}
eP= *_i32(a,uint32(l0)+32)
if eP==0{goto E
}
if p==0{goto E
}
pM=int32(*_u8(a,uint32(l0)+268))
if pM&8==0{goto aG
}
E: *_i32(a,uint32(b+336))=23307088
*_i32(a,uint32(b+332))=23305120
eQ=6661
*_i32(a,uint32(b+328))=eQ
*_i32(a,uint32(b+324))=23305104
eR=8693427
*_i32(a,uint32(b+320))=eR
*_i32(a,uint32(b)+316)=23304352
*_i32(a,uint32(b)+312)=23302368
*_i32(a,uint32(b)+308)=eR
*_i32(a,uint32(b)+304)=23302352
az=Fn13852(m,eQ,8605485,b+304)
a=m.M
pN=m.ExcPending
if pN!=0{goto a
}
eS= *_i32(a,uint32(az)+16)
*_i32(a,uint32(l0)+32)=eS
eT=Fn11217(m,e,az+20,eS)
a=m.M
pO=m.ExcPending
if pO!=0{goto a
}
*_i32(a,uint32(b)+416)=eT
pP= *_i32(a,uint32(l0)+32)
if eT!=pP{aS=az
goto F
}
eU= *_i32(a,uint32(az)+4)
if eU&64!=0{goto m
}
if eU&128==0{goto aH
}
Fn38023(m,az)
a=m.M
m:vW= *_i64(a,uint32(e)+120)
Fn13318(m,l0+40,4415)
a=m.M
p5=m.ExcPending
if p5!=0{goto a
}
*_i32(a,uint32(b)+392)=0
cq= *_i32(a,uint32(l0)+256)
if cq!=0{goto aI
}
qa=int32(*_u8(a,uint32(l0)+248))
if qa==0{goto G
}
qb=Fn9457(m)
a=m.M
qc=m.ExcPending
if qc!=0{goto a
}
*_i32(a,uint32(b)+404)=qb
Fn9452(m,b+392,l0+240,b+404)
a=m.M
qd=m.ExcPending
if qd!=0{goto a
}
qe= *_i32(a,uint32(b)+404)
Fn9459(m,qe)
a=m.M
qf=m.ExcPending
if qf!=0{goto a
}
G:eZ= *_i32(a,uint32(l0)+60)
if eZ==0{goto aJ
}
qg= *_i32(a,uint32(l0)+56)
e1=1
bE=qg
L=I
bF=I
bG=I
e2=eZ<<5
aA=e1
aB=e1
aa=I
bH=I
aK:qh=int32(*_u8(a,uint32(bE+8)))
if qh==0{ad=L
ae=bF
af=bG
ag=aA
ah=aB
ai=aa
aj=bH
goto g
}
w= *_i32(a,uint32(bE))
e3= *_i32(a,uint32(w)+84)
if e3!=0{goto aL
}
aM:qk=int32(*_u8(a,uint32(w)+122))
if qk&20!=0{ad=L
ae=bF
af=bG
ag=aA
ah=aB
ai=aa
aj=bH
goto g
}
ql= *_i32(a,uint32(w)+92)
if ql==0{ab=aA
ac=aB
goto q
}
qm= *_i32(a,uint32(w)+88)
switch qm{case 0:goto aN
case 1:goto aO
default:ab=aA
ac=aB
}
q:e4= *_i32(a,uint32(w)+48)
qn= *_i32(a,uint32(e4)+16)
Fn5902(m,l0,e4+20,qn)
a=m.M
qo=m.ExcPending
if qo!=0{goto a
}
qp=int32(*_u8(a,uint32(w)+122))
cr= *_i32(a,uint32(w)+40)
qq=int32(*_u8(a,uint32(w)+32))
if qq!=0{goto aP
}
cs=cr
aQ:qy= *_i32(a,uint32(w)+48)
e6= *_i32(a,uint32(qy)+16)
if cs!=0{e7=cs
e8=e6
goto H
}
e9=e6
fa=0
aR:ct=1
aT=bH+ct
aU=bG|int32(uint32(qp&8)>>3)
cu=int32(*_u16(a,uint32(w)+122))
aV=bF+e9+fa+int32(uint32(cu)>>3)&ct+28
cv=0
if base.B2i32(cu&8==cv)&(base.B2i32(p==cv)|int32(uint32(cu&2)>>(uint(ct)%32)))==cv{goto aS
}
qB=Fn5886(m,w,0)
a=m.M
qC=m.ExcPending
if qC!=0{goto a
}
if qB!=0{g=w
goto I
}
fb=Fn5904(m,l0,w,l3)
a=m.M
qD=m.ExcPending
if qD!=0{goto a
}
if fb!=0{g=fb
goto I
}
qE= *_i32(a,uint32(l3))
Fn11415(m,qE)
a=m.M
qF=m.ExcPending
if qF!=0{goto a
}
*_i32(a,uint32(l3))=0
ad=L
ae=aV
af=aU
ag=ab
ah=ac
ai=aa
aj=aT
g:fo=32
fp=e2-fo
if fp!=0{bE=bE+fo
L=ad
bF=ae
bG=af
e2=fp
aA=ag
aB=ah
aa=ai
bH=aj
goto aK
}
if af&1!=0{goto aT
}
fq=0
aU:q=ad
fr=ae+18
fs=ag
ft=ah
fu=fq
fv=aj
fw=ai|65536
aV:bJ= *_i32(a,uint32(l0)+16)
rG=int32(*_u16(a,uint32(l0)+268))
if rG&1!=0{goto aW
}
cy=bJ
aX:fy= *_i32(a,uint32(b)+392)
if fy!=0{goto aY
}
fz=0
aZ:cz=fz+(cy+fr)
*_i32(a,uint32(b)+448)=cz
switch cz&255-10{case 0,3:goto a0
default:fB=0
}
a1: *_i32(a,uint32(b)+462)=cy
*_i32(a,uint32(b)+458)=fw
*_u8(a,uint32(b)+457)=uint8(fu)
rI=17
*_u8(a,uint32(b)+456)=uint8(rI)
*_i32(a,uint32(b)+452)=fv
rJ=Fn11217(m,e,b+448,18)
a=m.M
rK=m.ExcPending
if rK!=0{goto a
}
if rJ==18{goto a2
}
a3:if s!=0{goto a4
}
a5:rQ=Fn11207(m,e,3)
a=m.M
rR=m.ExcPending
if rR!=0{goto a
}
*_i32(a,uint32(l0)+16)=bJ
rS= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+192)=rS+20
rT=Fn13850(m,l3,0,9586752,b+192)
a=m.M
rU=m.ExcPending
if rU!=0{goto a
}
if q!=0{H=q
goto e
}
f:gd= *_i32(a,uint32(l0)+60)
if gd==0{t=A
goto c
}
aZ= *_i32(a,uint32(l0)+56)
ge=gd<<5
gf=32
gg=ge-gf
if gg&gf==0{goto a6
}
gh=aZ
a7:if gg==0{t=A
goto c
}
aC=gh
a8:vm=int32(*_u8(a,uint32(aC+8)))
if vm==0{goto J
}
cG= *_i32(a,uint32(aC))
vn= *_i32(a,uint32(cG)+84)
if vn==0{goto J
}
*_i64(a,uint32(cG)+72)=0
*_i32(a,uint32(cG)+84)=0
J:vo=int32(*_u8(a,uint32(aC+40)))
if vo==0{goto K
}
cH= *_i32(a,uint32(aC+32))
vp= *_i32(a,uint32(cH)+84)
if vp==0{goto K
}
*_i64(a,uint32(cH)+72)=0
*_i32(a,uint32(cH)+84)=0
K:gi=aC- -64
if gi!=ge+aZ{aC=gi
goto a8
}
t=A
c:m.G0=b+480
return t
e:vi=Fn11207(m,H,3)
a=m.M
vj=m.ExcPending
if vj!=0{goto a
}
goto f
r:vc=Fn11207(m,e,3)
a=m.M
vd=m.ExcPending
if vd!=0{goto a
}
ve= *_i32(a,uint32(g)+48)
vf= *_i32(a,uint32(l0))
gc=20
*_i32(a,uint32(b)+244)=vf+gc
*_i32(a,uint32(b)+240)=ve+gc
vg=Fn13850(m,l3,0,cE,b+240)
a=m.M
vh=m.ExcPending
if vh!=0{goto a
}
H=bI
goto e
n:t= -1
goto c
ay:gt= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+352)=gt+20
gu=Fn13850(m,l3,0,9589848,b+352)
a=m.M
gv=m.ExcPending
if gv==0{goto n
}
a:return 0
az:gw= *_i32(a,uint32(l0)+64)
if gw==0{t=A
goto c
}
goto aA
aB:gy=m.G0
d=gy-256
m.G0=d
gz=m.G0
aE=gz-16
m.G0=aE
*_i64(a,uint32(aE)+8)=0
gj=1000000000
gA=Fn37745(m,0,gj,aE+8)
a=m.M
vq= *_i64(a,uint32(aE)+8)
vr=base.I64_div_u_s(vq,gj)
m.G0=aE+16
bT=int32(*_u16(a,uint32(l0)+268))
if bT&256!=0{goto a9
}
if bT&128!=0{goto ba
}
a0=base.I32_wrap_i64(vr)
if bT&1!=0{goto L
}
gE= *_i32(a,uint32(l0)+16)
if gE==0{goto L
}
a1=Fn11160(m,0)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
if a1==0{goto bb
}
gI= *_i32(a,uint32(l0)+12)
cL= *_i32(a,uint32(l0)+16)
gJ=Fn11217(m,a1,gI,cL)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
if gJ!=cL{goto bc
}
bU= *_i32(a,uint32(l0)+16)
T=Fn11438(m)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
*_i32(a,uint32(T)+16)=15
*_i64(a,uint32(T)+8)=0
*_i64(a,uint32(T))=94489280513
gR=0
*_u8(a,uint32(T)+35)=uint8(gR)
vs= *(*int64)(unsafe.Add(a,_consts[1]))
*_i64(a,uint32(T)+20)=vs
vt= *(*int64)(unsafe.Add(a,_consts[2]))
*_i64(a,uint32(T)+27)=vt
gS=int32(*_u8(a,uint32(l0)+44))
if gS&128!=0{goto bd
}
gV=Fn11445(m)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
h=gV
be:P=0
*_i64(a,uint32(h)+20)=P
*_i64(a,uint32(h)+12)=1881195675648
*_i32(a,uint32(h)+8)=bU
*_i32(a,uint32(h)+4)=a0
*_i32(a,uint32(h))=bU
*_i64(a,uint32(h)+28)=P
*_i64(a,uint32(h)+36)=P
a2=0
*_i32(a,uint32(h)+44)=a2
*_i64(a,uint32(h)+52)=P
*_i32(a,uint32(h)+48)=T
*_i64(a,uint32(h)+60)=P
*_i64(a,uint32(h)+68)=P
*_i32(a,uint32(h)+76)=a2
*_i64(a,uint32(h)+84)=8589934592
*_i32(a,uint32(h)+80)=a1
*_i64(a,uint32(h)+92)=P
*_i32(a,uint32(h)+100)=a2
*_i64(a,uint32(h)+108)=P
*_i32(a,uint32(h)+104)=l0
*_i64(a,uint32(h)+114)=P
*_i32(a,uint32(h)+124)=a2
gX=130
*_u16(a,uint32(h)+122)=uint16(gX)
*_i32(a,uint32(d)+240)=13
*_i32(a,uint32(d)+232)=h
gY=Fn13286(m,l0+40,T,d+232)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
cM=bU
bf:cN= *_i32(a,uint32(l0)+16)
if cN!=0{goto bg
}
C=l0
bh:if l1==0{goto M
}
if l2!=0{goto M
}
aF=l1+20
a3= *_i32(a,uint32(l1)+16)
cQ=18
if uint32(a3)<uint32(cQ){goto h
}
cR=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
cS=int32(*_u8(a,uint32(cR)+uint32(_consts[4])))
cT=base.I32_extend8_s(cS)
cU=int32(*_u8(a,uint32(cR)+uint32(_consts[5])))
cV=base.I32_extend8_s(cU)
aG=Fn37982(m,aF,cV,a3)
a=m.M
if cU!=cS{goto bi
}
ao=0
bj:if uint32(aG)<uint32(ao){goto bk
}
cW=ao
bl:if aG!=0{goto bm
}
cX=ao
bn:if ao!=0{goto bo
}
a4=aG
bp:if a4==0{goto h
}
a5=aF+a3-cQ
if uint32(a5)<uint32(a4){goto h
}
g6=23309601
cY=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
g7=int32(*_u8(a,uint32(cY)+uint32(_consts[5])))
g8=int32(*_u8(a,uint32(cY)+uint32(_consts[4])))
U=a4
a6=ao
a7=aG
bq:cZ=int32(*_u8(a,uint32(U+17)))
if base.B2i32(cZ!=g7)&base.B2i32(cZ!=g8)!=0{goto N
}
aH=1
br:g9=int32(*_u8(a,uint32(aH)+uint32(_consts[3])))
ha=int32(*_u8(a,uint32(g9)+uint32(_consts[5])))
hb=int32(*_u8(a,uint32(aH+U)))
hc=int32(*_u8(a,uint32(hb)+uint32(_consts[5])))
if ha!=hc{goto N
}
if uint32(aH+23309585)<uint32(g6){aH=aH+1
goto br
}
bV=U
bs:if bV==0{goto bt
}
hi=int32(*(*uint16)(unsafe.Add(a,_consts[7])))
*_u16(a,uint32(d)+228)=uint16(hi)
hj= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(d)+224)=hj
aI=Fn11160(m,0)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
if aI==0{goto bu
}
c2=bV-aF
c3=c2+18
hn=Fn11217(m,aI,aF,c3)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
if hn==c3{goto bv
}
bw:hr= *_i32(a,uint32(C))
*_i32(a,uint32(d)+160)=hr+20
hs=Fn13850(m,l3,0,9587657,d+160)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
hu=Fn11207(m,aI,3)
a=m.M
hv=m.ExcPending
if hv!=0{goto a
}
bx:B= -1
d:m.G0=d+256
t=B
goto c
a9:gB= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+192)=gB+20
gC=Fn13850(m,l3,0,9589848,d+192)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
B= -1
goto d
i:b2= *_i32(a,uint32(f)+220)
if b2==0{goto O
}
ik=int32(*_u8(a,uint32(f)+268))
if ik&8!=0{goto O
}
dc=0
il=Fn11225(m,b2,0,dc)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
aJ=dc
ar=b2
by:de=0
*_i32(a,uint32(d)+220)=de
*_i32(a,uint32(d)+208)=ar
*_i32(a,uint32(d)+212)=d+220
df=Fn11160(m,de)
a=m.M
ip=m.ExcPending
if ip!=0{goto a
}
*_i32(a,uint32(d)+200)=df
if df==0{goto P
}
dg=Fn11160(m,0)
a=m.M
iq=m.ExcPending
if iq!=0{goto a
}
*_i32(a,uint32(d)+204)=dg
if dg==0{goto bz
}
iu=257
*_u16(a,uint32(d)+216)=uint16(iu)
gl=0
*_i64(a,uint32(d)+236)=gl
*_i64(a,uint32(d)+244)=gl
dh=0
*_u16(a,uint32(d)+252)=uint16(dh)
*_i32(a,uint32(d)+232)=101010256
di= *_i32(a,uint32(f)+228)
iv=int32(*_u8(a,uint32(f)+268))
if iv&128==dh{goto bA
}
if di==0{goto bB
}
Q:iw= *_i32(a,uint32(f)+64)
bf=iw+1
bC: *_u8(a,uint32(d)+240)=uint8(bf)
*_u8(a,uint32(d)+242)=uint8(bf)
dj=int32(uint32(bf)>>8)
*_u8(a,uint32(d)+243)=uint8(dj)
*_u8(a,uint32(d)+241)=uint8(dj)
Fn13319(m,f+40,4446,d+200)
a=m.M
iy=m.ExcPending
if iy!=0{goto a
}
dk=f+240
Fn5834(m,dk)
a=m.M
iz=m.ExcPending
if iz!=0{goto a
}
dl= *_i32(a,uint32(d)+220)
if dl==0{goto bD
}
dz=dl
bE:jy= *_i32(a,uint32(f))
*_i32(a,uint32(d)+20)=dz
*_i32(a,uint32(d)+16)=jy+20
jz=Fn13850(m,l3,4096,8630183,d+16)
a=m.M
jA=m.ExcPending
if jA!=0{goto a
}
jB= *_i32(a,uint32(d)+220)
Fn11415(m,jB)
a=m.M
jC=m.ExcPending
if jC!=0{goto a
}
bF:kD= *_i32(a,uint32(d)+204)
kE=Fn11207(m,kD,3)
a=m.M
kF=m.ExcPending
if kF!=0{goto a
}
s:kG= *_i32(a,uint32(d)+200)
kH=Fn11207(m,kG,3)
a=m.M
kI=m.ExcPending
if kI!=0{goto a
}
dK= -1
if aJ==0{B=dK
goto d
}
kJ=Fn11207(m,ar,3)
a=m.M
kK=m.ExcPending
if kK!=0{goto a
}
B=dK
goto d
ba:f=l0
goto i
L:g0=Fn13311(m,l0+40,8447866,15)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
cM=I
goto bf
bb:gG=Fn11471(m,8944369)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
*_i32(a,uint32(l3))=gG
B= -1
goto d
bc:gL=Fn11207(m,a1,3)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
gN= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+176)=gN+20
gO=Fn13850(m,l3,0,9588296,d+176)
a=m.M
gP=m.ExcPending
if gP!=0{goto a
}
B= -1
goto d
bd:gT=Fn11413(m,128)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
h=gT
goto be
M:al=Fn11160(m,0)
a=m.M
hG=m.ExcPending
if hG!=0{goto a
}
if al==0{goto bG
}
hJ=Fn11217(m,al,23309520,60)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
if hJ!=60{goto bH
}
u=Fn11438(m)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
*_i32(a,uint32(u)+16)=14
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
c6=0
*_u8(a,uint32(u)+34)=uint8(c6)
vw= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(u)+20)=vw
vx= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(u)+26)=vx
ba=C+40
if l2==c6{goto bI
}
ib=int32(*_u8(a,uint32(C)+44))
if ib&128!=0{goto bJ
}
ie=Fn11445(m)
a=m.M
ig=m.ExcPending
if ig!=0{goto a
}
k=ie
bK:S=0
*_i64(a,uint32(k)+20)=S
*_i32(a,uint32(k)+16)=438
*_i64(a,uint32(k)+8)=60
*_i32(a,uint32(k)+4)=a0
*_i32(a,uint32(k))=60
*_i64(a,uint32(k)+28)=S
*_i64(a,uint32(k)+36)=S
be=0
*_i32(a,uint32(k)+44)=be
*_i64(a,uint32(k)+52)=S
*_i32(a,uint32(k)+48)=u
*_i64(a,uint32(k)+60)=S
*_i64(a,uint32(k)+68)=S
*_i32(a,uint32(k)+76)=be
*_i64(a,uint32(k)+84)=8589934592
*_i32(a,uint32(k)+80)=al
*_i64(a,uint32(k)+92)=S
*_i32(a,uint32(k)+100)=be
*_i64(a,uint32(k)+108)=S
*_i32(a,uint32(k)+104)=l0
*_i64(a,uint32(k)+114)=S
*_i32(a,uint32(k)+124)=be
ih=130
*_u16(a,uint32(k)+122)=uint16(ih)
*_i32(a,uint32(d)+240)=13
*_i32(a,uint32(d)+232)=k
ii=Fn13286(m,ba,u,d+232)
a=m.M
ij=m.ExcPending
if ij!=0{goto a
}
f=C
goto i
bL:V=Fn11438(m)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
*_i32(a,uint32(V)+16)=14
*_i64(a,uint32(V)+8)=0
*_i64(a,uint32(V))=94489280513
hx=0
*_u8(a,uint32(V)+34)=uint8(hx)
vu= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(V)+26)=vu
vv= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(V)+20)=vv
hy=int32(*_u8(a,uint32(C)+44))
if hy&128!=0{goto bM
}
hB=Fn11445(m)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
i=hB
bN:Q=0
*_i64(a,uint32(i)+20)=Q
*_i64(a,uint32(i)+12)=1881195675648
*_i32(a,uint32(i)+8)=cM
*_i32(a,uint32(i)+4)=a0
*_i32(a,uint32(i))=c2+23
*_i64(a,uint32(i)+28)=Q
*_i64(a,uint32(i)+36)=Q
a9=0
*_i32(a,uint32(i)+44)=a9
*_i64(a,uint32(i)+52)=Q
*_i32(a,uint32(i)+48)=V
*_i64(a,uint32(i)+60)=Q
*_i64(a,uint32(i)+68)=Q
*_i32(a,uint32(i)+76)=a9
*_i64(a,uint32(i)+84)=8589934592
*_i32(a,uint32(i)+80)=aI
*_i64(a,uint32(i)+92)=Q
*_i32(a,uint32(i)+100)=a9
*_i64(a,uint32(i)+108)=Q
*_i32(a,uint32(i)+104)=l0
*_i64(a,uint32(i)+114)=Q
*_i32(a,uint32(i)+124)=a9
hD=130
*_u16(a,uint32(i)+122)=uint16(hD)
*_i32(a,uint32(d)+240)=13
*_i32(a,uint32(d)+232)=i
hE=Fn13286(m,C+40,V,d+232)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
f=C
goto i
bg:cO= *_i32(a,uint32(l0))
g2= *_i32(a,uint32(cO)+16)
g3= *_i32(a,uint32(l0)+12)
cP=Fn5892(m,cO+20,g2,g3,cN,l3)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
if cP==0{goto bx
}
C=cP
goto bh
bO:bV=0
goto bs
h:goto bO
bi:g5=Fn37982(m,aF,cT,a3)
a=m.M
ao=g5
goto bj
bk:cW=aG
goto bl
bm:cX=cW
goto bn
bo:a4=cX
goto bp
N:if U==a7{goto bP
}
ap=a7
bQ:if U==a6{goto bR
}
aq=a6
bS:if uint32(ap)<uint32(aq){goto bT
}
c0=aq
bU:if ap!=0{goto bV
}
c1=aq
bW:if aq!=0{goto bX
}
a8=ap
bY:if a8==0{goto h
}
if uint32(a8)<=uint32(a5){U=a8
a6=aq
a7=ap
goto bq
}
goto h
bP:hd=Fn37982(m,a7+1,cV,a5-U)
a=m.M
ap=hd
goto bQ
bR:he=Fn37982(m,a6+1,cT,a5-U)
a=m.M
aq=he
goto bS
bT:c0=ap
goto bU
bV:c1=c0
goto bW
bX:a8=c1
goto bY
bt:hf= *_i32(a,uint32(C))
*_i32(a,uint32(d)+144)=hf+20
hg=Fn13850(m,l3,0,9587718,d+144)
a=m.M
hh=m.ExcPending
if hh!=0{goto a
}
B= -1
goto d
bu:hl=Fn11471(m,8944369)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
*_i32(a,uint32(l3))=hl
B= -1
goto d
bv:hp=Fn11217(m,aI,d+224,5)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
if hp==5{goto bL
}
goto bw
bM:hz=Fn11413(m,128)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
i=hz
goto bN
bG:hH=Fn11471(m,8944369)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
*_i32(a,uint32(l3))=hH
B= -1
goto d
bH:hL=Fn11207(m,al,3)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
hN= *_i32(a,uint32(C))
if l1!=0{goto bZ
}
c4=9603930
b0: *_i32(a,uint32(d)+132)=c4
if l1!=0{goto b1
}
c5=8895367
b2: *_i32(a,uint32(d)+128)=c5
*_i32(a,uint32(d)+136)=hN+20
hO=Fn13850(m,l3,0,9063933,d+128)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
B= -1
goto d
bZ:c4=9718121
goto b0
b1:c5=8889665
goto b2
bI:gk= *_i64(a,uint32(u)+8)
if gk==0{goto b3
}
cI=gk
b4:bW= *_i32(a,uint32(ba)+16)
hR= *_i32(a,uint32(ba)+12)
c7= *_i32(a,uint32(bW+(hR|base.I32_wrap_i64(cI))<<2))
if c7== -1{goto b5
}
bX=c7+bW
c8= *_i32(a,uint32(bX)+24)
if c8==u{bZ=bX
goto R
}
bb=bX
bc=c8
b6:vA= *_i64(a,uint32(bb)+16)
if vA!=cI{goto t
}
if bc==0{goto t
}
c9= *_i32(a,uint32(bc)+16)
hS= *_i32(a,uint32(u)+16)
if c9!=hS{goto t
}
hT=Fn37983(m,bc+20,u+20,c9)
a=m.M
if hT==0{bZ=bb
goto R
}
t:da= *_i32(a,uint32(bb)+12)
if da== -1{goto b7
}
bY=da+bW
db= *_i32(a,uint32(bY)+24)
if db!=u{bb=bY
bc=db
goto b6
}
bZ=bY
R:b0=bZ
S:if b0==0{goto b8
}
h8=Fn11207(m,al,3)
a=m.M
h9=m.ExcPending
if h9!=0{goto a
}
Fn11415(m,u)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
f=C
goto i
b3:vy=Fn13772(m,u)
a=m.M
vz= *_i64(a,uint32(u)+8)
cI=vz
goto b4
b5:b0=0
goto S
b7:b0=0
goto S
b8: *_i32(a,uint32(d)+240)=13
*_i32(a,uint32(d)+232)=0
b1=Fn13284(m,ba,u,d+232)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
if b1!=0{goto b9
}
ca:h2=Fn11207(m,al,3)
a=m.M
h3=m.ExcPending
if h3!=0{goto a
}
Fn11415(m,u)
a=m.M
h4=m.ExcPending
if h4!=0{goto a
}
h5= *_i32(a,uint32(C))
*_i32(a,uint32(d)+112)=h5+20
h6=Fn13850(m,l3,0,9588737,d+112)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
B= -1
goto d
b9:hV=int32(*_u8(a,uint32(C)+44))
if hV&128!=0{goto cb
}
hY=Fn11445(m)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
j=hY
cc: *_i32(a,uint32(b1))=j
R=0
*_i64(a,uint32(j)+20)=R
*_i32(a,uint32(j)+16)=438
*_i64(a,uint32(j)+8)=60
*_i32(a,uint32(j)+4)=a0
*_i32(a,uint32(j))=60
*_i64(a,uint32(j)+28)=R
*_i64(a,uint32(j)+36)=R
bd=0
*_i32(a,uint32(j)+44)=bd
*_i64(a,uint32(j)+52)=R
*_i32(a,uint32(j)+48)=u
*_i64(a,uint32(j)+60)=R
*_i64(a,uint32(j)+68)=R
*_i32(a,uint32(j)+76)=bd
*_i64(a,uint32(j)+92)=R
*_i64(a,uint32(j)+84)=8589934592
*_i32(a,uint32(j)+80)=al
*_i32(a,uint32(j)+100)=bd
*_i32(a,uint32(j)+104)=l0
*_i64(a,uint32(j)+114)=R
*_i64(a,uint32(j)+108)=R
*_i32(a,uint32(j)+124)=bd
h0=130
*_u16(a,uint32(j)+122)=uint16(h0)
h1= *_i32(a,uint32(b1))
if h1!=0{f=C
goto i
}
goto ca
cb:hW=Fn11413(m,128)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
j=hW
goto cc
bJ:ic=Fn11413(m,128)
a=m.M
id=m.ExcPending
if id!=0{goto a
}
k=ic
goto bK
O:in= *_i32(a,uint32(f))
b3=0
dd=Fn11241(m,in+20,9137603,b3,b3,b3)
a=m.M
io=m.ExcPending
if io!=0{goto a
}
aJ=base.B2i32(dd!=0)
ar=dd
goto by
P:if aJ!=0{goto cd
}
ce:kN= *_i32(a,uint32(f))
*_i32(a,uint32(d))=kN+20
kO=Fn13850(m,l3,4096,8944245,d)
a=m.M
kP=m.ExcPending
if kP!=0{goto a
}
B= -1
goto d
bz:ir= *_i32(a,uint32(d)+200)
is=Fn11207(m,ir,3)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
goto P
bB:ix= *_i32(a,uint32(f)+64)
bf=ix
goto bC
bA:if di!=0{goto Q
}
*_i32(a,uint32(f)+228)=3
goto Q
cf:dA= *_i32(a,uint32(d)+204)
vF= *_i64(a,uint32(dA)+120)
jD= *_i32(a,uint32(d)+200)
vG= *_i64(a,uint32(jD)+120)
*_u32(a,uint32(d)+248)=uint32(vG)
dB=base.I32_wrap_i64(vF)
*_i32(a,uint32(d)+244)=dB
jE=Fn11225(m,dA,0,0)
a=m.M
jF=m.ExcPending
if jF!=0{goto a
}
jG= *_i32(a,uint32(d)+204)
jH= *_i32(a,uint32(d)+200)
jI=Fn11230(m,jG,jH,-1,d+224)
a=m.M
jJ=m.ExcPending
if jJ!=0{goto a
}
if jI==0{goto cg
}
ch:jL= *_i32(a,uint32(f))
*_i32(a,uint32(d)+96)=jL+20
jM=Fn13850(m,l3,4096,8400392,d+96)
a=m.M
jN=m.ExcPending
if jN!=0{goto a
}
goto bF
bD:J=d+200
iA=m.G0
n=iA-160
m.G0=n
iB=int32(*_u8(a,uint32(f)+268))
if iB&128!=0{goto ci
}
cj:dm=0
base.MemoryFill(m,n+24,dm,int32(128))
am=Fn11160(m,dm)
a=m.M
iD=m.ExcPending
if iD!=0{goto a
}
if am==0{goto ck
}
do= *_i32(a,uint32(J))
vB= *_i64(a,uint32(do)+120)
iH=Fn11225(m,do,0,0)
a=m.M
iI=m.ExcPending
if iI!=0{goto a
}
iJ= *_i32(a,uint32(J))
iK=Fn11230(m,iJ,am,base.I32_wrap_i64(vB),0)
a=m.M
iL=m.ExcPending
if iL!=0{goto a
}
dp= *_i32(a,uint32(J)+4)
vC= *_i64(a,uint32(dp)+120)
iM=Fn11225(m,dp,0,0)
a=m.M
iN=m.ExcPending
if iN!=0{goto a
}
iO= *_i32(a,uint32(J)+4)
iP=Fn11230(m,iO,am,base.I32_wrap_i64(vC),0)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto a
}
b4= *_i32(a,uint32(f)+256)
if b4!=0{goto cl
}
cm: *_i32(a,uint32(n)+20)=0
y=Fn5908(m,f,am,n+20)
a=m.M
iU=m.ExcPending
if iU!=0{goto a
}
if y==0{goto cn
}
bg=Fn11160(m,0)
a=m.M
i1=m.ExcPending
if i1!=0{goto a
}
dq=2
*_u16(a,uint32(n)+146)=uint16(dq)
*_i32(a,uint32(n)+112)=dq
*_i32(a,uint32(n)+104)=bg
if bg==0{goto co
}
i8= *_i32(a,uint32(f)+228)
*_i32(a,uint32(n)+152)=i8
i9= *_i32(a,uint32(y)+16)
*_i32(a,uint32(n)+156)=i9
ja=Fn11217(m,bg,n+152,8)
a=m.M
jb=m.ExcPending
if jb!=0{goto a
}
if ja==8{goto cp
}
cq:je=int32(*_u8(a,uint32(y)+4))
if je&64!=0{goto T
}
jf= *_i32(a,uint32(y))
du=jf-1
*_i32(a,uint32(y))=du
if du!=0{goto T
}
Fn11415(m,y)
a=m.M
jg=m.ExcPending
if jg!=0{goto a
}
T:dv= *_i32(a,uint32(J)+12)
if dv==0{goto u
}
jh= *_i32(a,uint32(f))
*_i32(a,uint32(n)+16)=jh+20
ji=Fn13850(m,dv,0,8614075,n+16)
a=m.M
jj=m.ExcPending
if jj!=0{goto a
}
u:jk=Fn11207(m,am,3)
a=m.M
jl=m.ExcPending
if jl!=0{goto a
}
bh= -1
v:m.G0=n+160
if bh!= -1{goto cf
}
jx= *_i32(a,uint32(d)+220)
dz=jx
goto bE
w:bh=0
goto v
ci:iC= *_i32(a,uint32(f)+228)
if iC==0{goto w
}
goto cj
ck:iE= *_i32(a,uint32(J)+12)
dn=0
iF=Fn13850(m,iE,dn,8946536,dn)
a=m.M
iG=m.ExcPending
if iG!=0{goto a
}
bh= -1
goto v
cl:iR= *_i32(a,uint32(b4)+16)
iS=Fn11217(m,am,b4+20,iR)
a=m.M
iT=m.ExcPending
if iT!=0{goto a
}
goto cm
cr:N=n-48
m.G0=N
*_i32(a,uint32(N)+16)=19
jm=0
*_u8(a,uint32(N)+39)=uint8(jm)
vD= *(*int64)(unsafe.Add(a,_consts[11]))
*_i64(a,uint32(N)+20)=vD
vE= *(*int64)(unsafe.Add(a,_consts[12]))
*_i64(a,uint32(N)+28)=vE
jn= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(N)+35)=jn
*_i64(a,uint32(N)+8)=0
*_i64(a,uint32(N))=94489280513
*_i32(a,uint32(n)+72)=N
*_i32(a,uint32(n)+128)=f
jo= *_i32(a,uint32(y)+16)
dw=jo+8
*_i32(a,uint32(n)+32)=dw
*_i32(a,uint32(n)+24)=dw
jp=Fn5910(m,n+24,J)
a=m.M
jq=m.ExcPending
if jq!=0{goto a
}
jr=Fn11207(m,am,3)
a=m.M
js=m.ExcPending
if js!=0{goto a
}
jt=int32(*_u8(a,uint32(y)+4))
if jt&64!=0{goto U
}
ju= *_i32(a,uint32(y))
dx=ju-1
*_i32(a,uint32(y))=dx
if dx!=0{goto U
}
Fn11415(m,y)
a=m.M
jv=m.ExcPending
if jv!=0{goto a
}
U:dy= *_i32(a,uint32(J)+12)
if dy==0{goto w
}
jw= *_i32(a,uint32(dy))
if jw==0{goto w
}
bh= -1
goto v
cn:iV= *_i32(a,uint32(J)+12)
iW= *_i32(a,uint32(n)+20)
*_i32(a,uint32(n))=iW
iX=Fn13850(m,iV,0,8624223,n)
a=m.M
iY=m.ExcPending
if iY!=0{goto a
}
iZ= *_i32(a,uint32(n)+20)
Fn11415(m,iZ)
a=m.M
i0=m.ExcPending
if i0!=0{goto a
}
goto u
co:i2=int32(*_u8(a,uint32(y)+4))
if i2&64!=0{goto V
}
i3= *_i32(a,uint32(y))
dr=i3-1
*_i32(a,uint32(y))=dr
if dr!=0{goto V
}
Fn11415(m,y)
a=m.M
i4=m.ExcPending
if i4!=0{goto a
}
V:i5= *_i32(a,uint32(J)+12)
ds=0
i6=Fn13850(m,i5,ds,8909328,ds)
a=m.M
i7=m.ExcPending
if i7!=0{goto a
}
goto u
cp:dt= *_i32(a,uint32(y)+16)
jc=Fn11217(m,bg,y+20,dt)
a=m.M
jd=m.ExcPending
if jd!=0{goto a
}
if jc==dt{goto cr
}
goto cq
cs:jO= *_i32(a,uint32(d)+204)
jP=Fn11207(m,jO,3)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto a
}
Fn5834(m,dk)
a=m.M
jR=m.ExcPending
if jR!=0{goto a
}
dC= *_i32(a,uint32(f)+256)
if dC!=0{goto ct
}
j5= *_i32(a,uint32(d)+200)
j6=Fn11217(m,j5,d+232,22)
a=m.M
j7=m.ExcPending
if j7!=0{goto a
}
if j6==22{goto W
}
j8= *_i32(a,uint32(f))
*_i32(a,uint32(d)+48)=j8+20
j9=Fn13850(m,l3,4096,8400320,d+48)
a=m.M
ka=m.ExcPending
if ka!=0{goto a
}
goto s
cg:jK= *_i32(a,uint32(d)+224)
if jK==dB{goto cs
}
goto ch
W:dF= *_i32(a,uint32(f)+220)
if dF==0{goto X
}
kb=int32(*_u8(a,uint32(d)+216))
if kb&1==0{goto X
}
kc=Fn11207(m,dF,3)
a=m.M
kd=m.ExcPending
if kd!=0{goto a
}
X:dG= *_i32(a,uint32(f)+224)
if dG!=0{goto cu
}
cv:dH=int32(*_u16(a,uint32(f)+268))
kh=dH&65527
*_u16(a,uint32(f)+268)=uint16(kh)
if dH&16!=0{goto cw
}
kj= *_i32(a,uint32(f))
dI=0
dJ=Fn11241(m,kj+20,9140521,26,dI,dI)
a=m.M
kk=m.ExcPending
if kk!=0{goto a
}
*_i32(a,uint32(f)+220)=dJ
if dJ==0{goto cx
}
kr= *_i32(a,uint32(d)+200)
ks=Fn11225(m,kr,0,0)
a=m.M
kt=m.ExcPending
if kt!=0{goto a
}
ku= *_i32(a,uint32(d)+200)
kv= *_i32(a,uint32(f)+220)
kw=Fn11230(m,ku,kv,-1,0)
a=m.M
kx=m.ExcPending
if kx!=0{goto a
}
ky= *_i32(a,uint32(d)+200)
kz=Fn11207(m,ky,3)
a=m.M
kA=m.ExcPending
if kA!=0{goto a
}
cy:b5=0
if aJ==b5{B=b5
goto d
}
kB=Fn11207(m,ar,3)
a=m.M
kC=m.ExcPending
if kC!=0{goto a
}
B=b5
goto d
ct:jS= *_i32(a,uint32(dC)+16)
*_u16(a,uint32(d)+252)=uint16(jS)
jT= *_i32(a,uint32(d)+200)
jU=Fn11217(m,jT,d+232,22)
a=m.M
jV=m.ExcPending
if jV!=0{goto a
}
if jU!=22{goto cz
}
dD= *_i32(a,uint32(f)+256)
dE= *_i32(a,uint32(dD)+16)
jZ= *_i32(a,uint32(d)+200)
j0=Fn11217(m,jZ,dD+20,dE)
a=m.M
j1=m.ExcPending
if j1!=0{goto a
}
if j0==dE{goto W
}
j2= *_i32(a,uint32(f))
*_i32(a,uint32(d)+64)=j2+20
j3=Fn13850(m,l3,4096,8489352,d- -64)
a=m.M
j4=m.ExcPending
if j4!=0{goto a
}
goto s
cz:jW= *_i32(a,uint32(f))
*_i32(a,uint32(d)+80)=jW+20
jX=Fn13850(m,l3,4096,8400320,d+80)
a=m.M
jY=m.ExcPending
if jY!=0{goto a
}
goto s
cu:ke=int32(*_u8(a,uint32(d)+217))
if ke==1{goto cA
}
cB: *_i32(a,uint32(f)+224)=0
goto cv
cA:kf=Fn11207(m,dG,3)
a=m.M
kg=m.ExcPending
if kg!=0{goto a
}
goto cB
cw:ki= *_i32(a,uint32(d)+200)
*_i32(a,uint32(f)+220)=ki
goto cy
cx:if aJ!=0{goto cC
}
cD:kn= *_i32(a,uint32(d)+200)
*_i32(a,uint32(f)+220)=kn
ko= *_i32(a,uint32(f))
*_i32(a,uint32(d)+32)=ko+20
kp=Fn13850(m,l3,4096,8843879,d+32)
a=m.M
kq=m.ExcPending
if kq!=0{goto a
}
B= -1
goto d
cC:kl=Fn11207(m,ar,3)
a=m.M
km=m.ExcPending
if km!=0{goto a
}
goto cD
cd:kL=Fn11207(m,ar,3)
a=m.M
kM=m.ExcPending
if kM!=0{goto a
}
goto ce
aC:kQ=m.G0
c=kQ-336
m.G0=c
dL=0
base.MemoryFill(m,c+192,dL,int32(128))
*_i32(a,uint32(c)+208)=438
kR=m.G0
aK=kR-16
m.G0=aK
*_i64(a,uint32(aK)+8)=0
gm=1000000000
kS=Fn37745(m,dL,gm,aK+8)
a=m.M
vH= *_i64(a,uint32(aK)+8)
vI=base.I64_div_u_s(vH,gm)
m.G0=aK+16
kT=67
*_u16(a,uint32(c)+314)=uint16(kT)
*_u32(a,uint32(c)+196)=uint32(vI)
kU=48
*_u8(a,uint32(c)+304)=uint8(kU)
*_i32(a,uint32(c)+296)=l0
*_i32(a,uint32(c)+280)=2
dM=0
*_i32(a,uint32(c)+272)=dM
*_i32(a,uint32(c)+240)=dM
b6=int32(*_u16(a,uint32(l0)+268))
if b6&256!=0{goto cE
}
if b6&128!=0{goto j
}
if b6&1!=0{goto Y
}
kY= *_i32(a,uint32(l0)+16)
if kY==0{goto Y
}
bi=Fn11160(m,0)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto a
}
*_i32(a,uint32(c)+272)=bi
if bi==0{goto cF
}
k2= *_i32(a,uint32(l0)+12)
dN= *_i32(a,uint32(l0)+16)
k3=Fn11217(m,bi,k2,dN)
a=m.M
k4=m.ExcPending
if k4!=0{goto a
}
if k3!=dN{goto cG
}
la= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+192)=la
W=Fn11438(m)
a=m.M
lb=m.ExcPending
if lb!=0{goto a
}
*_i32(a,uint32(W)+16)=15
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
lc=0
*_u8(a,uint32(W)+35)=uint8(lc)
vJ= *(*int64)(unsafe.Add(a,_consts[1]))
*_i64(a,uint32(W)+20)=vJ
vK= *(*int64)(unsafe.Add(a,_consts[2]))
*_i64(a,uint32(W)+27)=vK
*_i32(a,uint32(c)+240)=W
ld=int32(*_u8(a,uint32(l0)+44))
if ld&128!=0{goto cH
}
lg=Fn11445(m)
a=m.M
lh=m.ExcPending
if lh!=0{goto a
}
b7=lg
cI:base.MemoryCopy(m,b7,c+192,int32(128))
*_i32(a,uint32(c)+328)=13
*_i32(a,uint32(c)+320)=b7
li=Fn13286(m,l0+40,W,c+320)
a=m.M
lj=m.ExcPending
if lj!=0{goto a
}
cJ:if l1==0{goto Z
}
if l2!=0{goto Z
}
aL=l1+20
bj= *_i32(a,uint32(l1)+16)
dO=18
if uint32(bj)<uint32(dO){goto k
}
dP=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
dQ=int32(*_u8(a,uint32(dP)+uint32(_consts[4])))
dR=base.I32_extend8_s(dQ)
dS=int32(*_u8(a,uint32(dP)+uint32(_consts[5])))
dT=base.I32_extend8_s(dS)
aM=Fn37982(m,aL,dT,bj)
a=m.M
if dS!=dQ{goto cK
}
as=0
cL:if uint32(aM)<uint32(as){goto cM
}
dU=as
cN:if aM!=0{goto cO
}
dV=as
cP:if as!=0{goto cQ
}
bk=aM
cR:if bk==0{goto k
}
bl=aL+bj-dO
if uint32(bl)<uint32(bk){goto k
}
ln=23309473
dW=int32(*(*uint8)(unsafe.Add(a,_consts[15])))
lo=int32(*_u8(a,uint32(dW)+uint32(_consts[5])))
lp=int32(*_u8(a,uint32(dW)+uint32(_consts[4])))
X=bk
bm=as
bn=aM
cS:dX=int32(*_u8(a,uint32(X+17)))
if base.B2i32(dX!=lo)&base.B2i32(dX!=lp)!=0{goto aa
}
aN=1
cT:lq=int32(*_u8(a,uint32(aN)+uint32(_consts[14])))
lr=int32(*_u8(a,uint32(lq)+uint32(_consts[5])))
ls=int32(*_u8(a,uint32(aN+X)))
lt=int32(*_u8(a,uint32(ls)+uint32(_consts[5])))
if lr!=lt{goto aa
}
if uint32(aN+23309457)<uint32(ln){aN=aN+1
goto cT
}
b8=X
cU:if b8==0{goto cV
}
lz=int32(*(*uint16)(unsafe.Add(a,_consts[7])))
*_u16(a,uint32(c)+180)=uint16(lz)
lA= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(c)+176)=lA
aO=Fn11160(m,0)
a=m.M
lB=m.ExcPending
if lB!=0{goto a
}
*_i32(a,uint32(c)+272)=aO
if aO==0{goto cW
}
d0=b8-aL
*_i32(a,uint32(c)+192)=d0+23
d1=d0+18
lE=Fn11217(m,aO,aL,d1)
a=m.M
lF=m.ExcPending
if lF!=0{goto a
}
if lE==d1{goto cX
}
cY:lI= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+128)=lI+20
lJ=Fn13850(m,l3,0,9587299,c+128)
a=m.M
lK=m.ExcPending
if lK!=0{goto a
}
lL=Fn11207(m,aO,3)
a=m.M
lM=m.ExcPending
if lM!=0{goto a
}
ab:l= -1
b:m.G0=c+336
t=l
goto c
cE:kV= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+160)=kV+20
kW=Fn13850(m,l3,0,9587597,c+160)
a=m.M
kX=m.ExcPending
if kX!=0{goto a
}
l= -1
goto b
j:ci= *_i32(a,uint32(l0)+220)
if ci==0{goto ac
}
mB=int32(*_u8(a,uint32(l0)+268))
if mB&8!=0{goto ac
}
eb=0
mC=Fn11225(m,ci,0,eb)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
E=eb
K=ci
cZ:v=Fn11160(m,0)
a=m.M
mG=m.ExcPending
if mG!=0{goto a
}
if v==0{goto c0
}
*_i32(a,uint32(c)+188)=l3
*_i32(a,uint32(c)+180)=v
*_i32(a,uint32(c)+176)=K
mL=257
*_u16(a,uint32(c)+184)=uint16(mL)
bs=l0+240
mM=int32(*_u8(a,uint32(bs)+8))
if mM!=0{goto c1
}
mN= *_i32(a,uint32(bs)+16)
ee=base.B2i32(mN!=0)
c2:if ee==0{goto x
}
ck=l0+40
ef=Fn13251(m,ck,8748727,19)
a=m.M
if ef!=0{goto c3
}
G=Fn11438(m)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
*_i32(a,uint32(G)+16)=19
*_i64(a,uint32(G)+8)=0
*_i64(a,uint32(G))=94489280513
eh=0
*_u8(a,uint32(G)+39)=uint8(eh)
vS= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(G)+20)=vS
vT= *(*int64)(unsafe.Add(a,_consts[17]))
*_i64(a,uint32(G)+28)=vT
mU= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(G)+35)=mU
*_i32(a,uint32(c)+328)=13
*_i32(a,uint32(c)+320)=eh
cl=Fn13284(m,ck,G,c+320)
a=m.M
mV=m.ExcPending
if mV!=0{goto a
}
if cl!=0{goto c4
}
c5:Fn11415(m,G)
a=m.M
m3=m.ExcPending
if m3!=0{goto a
}
m4= *_i32(a,uint32(l0))
*_i32(a,uint32(c))=m4+20
m5=Fn13850(m,l3,0,9591220,c)
a=m.M
m6=m.ExcPending
if m6!=0{goto a
}
if E==0{goto ab
}
c6:nb=Fn11207(m,K,3)
a=m.M
nc=m.ExcPending
if nc!=0{goto a
}
l= -1
goto b
Y:lk=Fn13311(m,l0+40,8447866,15)
a=m.M
ll=m.ExcPending
if ll!=0{goto a
}
goto cJ
cF:k0=Fn11471(m,8944369)
a=m.M
k1=m.ExcPending
if k1!=0{goto a
}
*_i32(a,uint32(l3))=k0
l= -1
goto b
cG:k5= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+144)=k5+20
k6=Fn13850(m,l3,0,9587397,c+144)
a=m.M
k7=m.ExcPending
if k7!=0{goto a
}
k8=Fn11207(m,bi,3)
a=m.M
k9=m.ExcPending
if k9!=0{goto a
}
l= -1
goto b
cH:le=Fn11413(m,128)
a=m.M
lf=m.ExcPending
if lf!=0{goto a
}
b7=le
goto cI
Z:av=Fn11160(m,0)
a=m.M
lW=m.ExcPending
if lW!=0{goto a
}
*_i32(a,uint32(c)+272)=av
if av==0{goto c7
}
lZ=Fn11217(m,av,23309392,60)
a=m.M
l4=m.ExcPending
if l4!=0{goto a
}
if lZ!=60{goto c8
}
d4=60
*_i32(a,uint32(c)+192)=d4
*_i32(a,uint32(c)+200)=d4
x=Fn11438(m)
a=m.M
ma=m.ExcPending
if ma!=0{goto a
}
*_i32(a,uint32(x)+16)=14
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=94489280513
d5=0
*_u8(a,uint32(x)+34)=uint8(d5)
vN= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(x)+20)=vN
vO= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(x)+26)=vO
*_i32(a,uint32(c)+240)=x
bp=l0+40
if l2==d5{goto c9
}
mu=int32(*_u8(a,uint32(l0)+44))
if mu&128!=0{goto da
}
mx=Fn11445(m)
a=m.M
my=m.ExcPending
if my!=0{goto a
}
ch=mx
db:base.MemoryCopy(m,ch,c+192,int32(128))
*_i32(a,uint32(c)+328)=13
*_i32(a,uint32(c)+320)=ch
mz=Fn13286(m,bp,x,c+320)
a=m.M
mA=m.ExcPending
if mA!=0{goto a
}
goto j
dc:b8=0
goto cU
k:goto dc
cK:lm=Fn37982(m,aL,dR,bj)
a=m.M
as=lm
goto cL
cM:dU=aM
goto cN
cO:dV=dU
goto cP
cQ:bk=dV
goto cR
aa:if X==bn{goto dd
}
at=bn
de:if X==bm{goto df
}
au=bm
dg:if uint32(at)<uint32(au){goto dh
}
dY=au
di:if at!=0{goto dj
}
dZ=au
dk:if au!=0{goto dl
}
bo=at
dm:if bo==0{goto k
}
if uint32(bo)<=uint32(bl){X=bo
bm=au
bn=at
goto cS
}
goto k
dd:lu=Fn37982(m,bn+1,dT,bl-X)
a=m.M
at=lu
goto de
df:lv=Fn37982(m,bm+1,dR,bl-X)
a=m.M
au=lv
goto dg
dh:dY=at
goto di
dj:dZ=dY
goto dk
dl:bo=dZ
goto dm
cV:lw= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+112)=lw+20
lx=Fn13850(m,l3,0,9587360,c+112)
a=m.M
ly=m.ExcPending
if ly!=0{goto a
}
l= -1
goto b
cW:lC=Fn11471(m,8944369)
a=m.M
lD=m.ExcPending
if lD!=0{goto a
}
*_i32(a,uint32(l3))=lC
l= -1
goto b
dn:Y=Fn11438(m)
a=m.M
lN=m.ExcPending
if lN!=0{goto a
}
*_i32(a,uint32(Y)+16)=14
*_i64(a,uint32(Y)+8)=0
*_i64(a,uint32(Y))=94489280513
lO=0
*_u8(a,uint32(Y)+34)=uint8(lO)
vL= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(Y)+20)=vL
vM= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(Y)+26)=vM
*_i32(a,uint32(c)+240)=Y
lP=int32(*_u8(a,uint32(l0)+44))
if lP&128!=0{goto do
}
lS=Fn11445(m)
a=m.M
lT=m.ExcPending
if lT!=0{goto a
}
b9=lS
dp:base.MemoryCopy(m,b9,c+192,int32(128))
*_i32(a,uint32(c)+328)=13
*_i32(a,uint32(c)+320)=b9
lU=Fn13286(m,l0+40,Y,c+320)
a=m.M
lV=m.ExcPending
if lV!=0{goto a
}
goto j
cX:lG=Fn11217(m,aO,c+176,5)
a=m.M
lH=m.ExcPending
if lH!=0{goto a
}
if lG==5{goto dn
}
goto cY
do:lQ=Fn11413(m,128)
a=m.M
lR=m.ExcPending
if lR!=0{goto a
}
b9=lQ
goto dp
c7:lX=Fn11471(m,8944369)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
*_i32(a,uint32(l3))=lX
l= -1
goto b
c8:l5=Fn11207(m,av,3)
a=m.M
l6=m.ExcPending
if l6!=0{goto a
}
l7= *_i32(a,uint32(l0))
if l1!=0{goto dq
}
d2=9603930
dr: *_i32(a,uint32(c)+100)=d2
if l1!=0{goto ds
}
d3=8895367
dt: *_i32(a,uint32(c)+96)=d3
*_i32(a,uint32(c)+104)=l7+20
l8=Fn13850(m,l3,0,9063883,c+96)
a=m.M
l9=m.ExcPending
if l9!=0{goto a
}
l= -1
goto b
dq:d2=9718121
goto dr
ds:d3=8889665
goto dt
c9:gn= *_i64(a,uint32(x)+8)
if gn==0{goto du
}
cJ=gn
dv:ca= *_i32(a,uint32(bp)+16)
mb= *_i32(a,uint32(bp)+12)
d6= *_i32(a,uint32(ca+(mb|base.I32_wrap_i64(cJ))<<2))
if d6== -1{goto dw
}
cb=d6+ca
d7= *_i32(a,uint32(cb)+24)
if d7==x{cd=cb
goto ad
}
bq=cb
br=d7
dx:vR= *_i64(a,uint32(bq)+16)
if vR!=cJ{goto y
}
if br==0{goto y
}
d8= *_i32(a,uint32(br)+16)
mc= *_i32(a,uint32(x)+16)
if d8!=mc{goto y
}
md=Fn37983(m,br+20,x+20,d8)
a=m.M
if md==0{cd=bq
goto ad
}
y:d9= *_i32(a,uint32(bq)+12)
if d9== -1{goto dy
}
cc=d9+ca
ea= *_i32(a,uint32(cc)+24)
if ea!=x{bq=cc
br=ea
goto dx
}
cd=cc
ad:ce=cd
ae:if ce==0{goto dz
}
mr=Fn11207(m,av,3)
a=m.M
ms=m.ExcPending
if ms!=0{goto a
}
Fn11415(m,x)
a=m.M
mt=m.ExcPending
if mt!=0{goto a
}
goto j
du:vP=Fn13772(m,x)
a=m.M
vQ= *_i64(a,uint32(x)+8)
cJ=vQ
goto dv
dw:ce=0
goto ae
dy:ce=0
goto ae
dz: *_i32(a,uint32(c)+328)=13
*_i32(a,uint32(c)+320)=0
cf=Fn13284(m,bp,x,c+320)
a=m.M
me=m.ExcPending
if me!=0{goto a
}
if cf!=0{goto dA
}
dB:ml=Fn11207(m,av,3)
a=m.M
mm=m.ExcPending
if mm!=0{goto a
}
Fn11415(m,x)
a=m.M
mn=m.ExcPending
if mn!=0{goto a
}
mo= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+80)=mo+20
mp=Fn13850(m,l3,0,9587440,c+80)
a=m.M
mq=m.ExcPending
if mq!=0{goto a
}
l= -1
goto b
dA:mf=int32(*_u8(a,uint32(l0)+44))
if mf&128!=0{goto dC
}
mi=Fn11445(m)
a=m.M
mj=m.ExcPending
if mj!=0{goto a
}
cg=mi
dD: *_i32(a,uint32(cf))=cg
base.MemoryCopy(m,cg,c+192,int32(128))
mk= *_i32(a,uint32(cf))
if mk!=0{goto j
}
goto dB
dC:mg=Fn11413(m,128)
a=m.M
mh=m.ExcPending
if mh!=0{goto a
}
cg=mg
goto dD
da:mv=Fn11413(m,128)
a=m.M
mw=m.ExcPending
if mw!=0{goto a
}
ch=mv
goto db
ac:mE= *_i32(a,uint32(l0))
cj=0
ec=Fn11241(m,mE+20,9137603,cj,cj,cj)
a=m.M
mF=m.ExcPending
if mF!=0{goto a
}
E=base.B2i32(ec!=0)
K=ec
goto cZ
c0:mH=Fn11471(m,8944468)
a=m.M
mI=m.ExcPending
if mI!=0{goto a
}
*_i32(a,uint32(l3))=mH
ed= -1
if E==0{l=ed
goto b
}
mJ=Fn11207(m,K,3)
a=m.M
mK=m.ExcPending
if mK!=0{goto a
}
l=ed
goto b
x:ej=l0+40
Fn13319(m,ej,4442,c+176)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
ne= *_i32(a,uint32(l3))
if ne!=0{goto dE
}
Fn13319(m,ej,4443,c+176)
a=m.M
nj=m.ExcPending
if nj!=0{goto a
}
nk= *_i32(a,uint32(l3))
if nk!=0{goto dF
}
np=int32(*_u8(a,uint32(l0)+268))
if np&128!=0{goto dG
}
dH: *_i32(a,uint32(c)+320)=0
z=Fn5908(m,l0,v,c+320)
a=m.M
nr=m.ExcPending
if nr!=0{goto a
}
if z==0{goto dI
}
bu=Fn11160(m,0)
a=m.M
nx=m.ExcPending
if nx!=0{goto a
}
*_i32(a,uint32(c)+272)=bu
if bu==0{goto dJ
}
nD= *_i32(a,uint32(l0)+228)
*_i32(a,uint32(c)+168)=nD
nE= *_i32(a,uint32(z)+16)
*_i32(a,uint32(c)+172)=nE
nF=Fn11217(m,bu,c+168,8)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
if nF==8{goto dK
}
dL:nJ=int32(*_u8(a,uint32(z)+4))
if nJ&64!=0{goto af
}
nK= *_i32(a,uint32(z))
em=nK-1
*_i32(a,uint32(z))=em
if em!=0{goto af
}
Fn11415(m,z)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
af:nM= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+64)=nM+20
nN=Fn13850(m,l3,0,8614016,c- -64)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
if E==0{goto z
}
ag:nP=Fn11207(m,K,3)
a=m.M
nQ=m.ExcPending
if nQ!=0{goto a
}
z:o6=Fn11207(m,v,3)
a=m.M
o7=m.ExcPending
if o7!=0{goto a
}
l= -1
goto b
c1:ee=1
goto c2
c3:mO= *_i32(a,uint32(ef))
mP=Fn5880(m,bs,mO,l3)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
if mP==0{goto x
}
eg= -1
if E==0{l=eg
goto b
}
mR=Fn11207(m,K,3)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
l=eg
goto b
dM:m7=Fn5880(m,bs,ei,l3)
a=m.M
m8=m.ExcPending
if m8!=0{goto a
}
if m7==0{goto x
}
m9=Fn13309(m,ck,G)
a=m.M
na=m.ExcPending
if na!=0{goto a
}
if E==0{goto ab
}
goto c6
c4:mW=int32(*_u8(a,uint32(l0)+44))
if mW&128!=0{goto dN
}
mZ=Fn11445(m)
a=m.M
m0=m.ExcPending
if m0!=0{goto a
}
o=mZ
dO: *_i32(a,uint32(cl))=o
D=0
*_i64(a,uint32(o)+40)=D
*_i64(a,uint32(o)+32)=D
*_i64(a,uint32(o)+24)=D
*_i64(a,uint32(o)+16)=D
*_i64(a,uint32(o)+8)=D
*_i64(a,uint32(o))=D
*_i64(a,uint32(o)+52)=D
*_i32(a,uint32(o)+48)=G
*_i64(a,uint32(o)+60)=D
*_i64(a,uint32(o)+68)=D
*_i64(a,uint32(o)+76)=D
*_i64(a,uint32(o)+84)=D
*_i64(a,uint32(o)+92)=D
bt=0
*_i32(a,uint32(o)+100)=bt
*_i64(a,uint32(o)+113)=D
m1=48
*_u8(a,uint32(o)+112)=uint8(m1)
*_i32(a,uint32(o)+108)=bt
*_i32(a,uint32(o)+104)=l0
*_u8(a,uint32(o)+121)=uint8(bt)
*_i32(a,uint32(o)+124)=bt
m2=64
*_u16(a,uint32(o)+122)=uint16(m2)
ei= *_i32(a,uint32(cl))
if ei!=0{goto dM
}
goto c5
dN:mX=Fn11413(m,128)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
o=mX
goto dO
dE:if E!=0{goto dP
}
dQ:nh=Fn11207(m,v,3)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
l= -1
goto b
dP:nf=Fn11207(m,K,3)
a=m.M
ng=m.ExcPending
if ng!=0{goto a
}
goto dQ
dF:if E!=0{goto dR
}
dS:nn=Fn11207(m,v,3)
a=m.M
no=m.ExcPending
if no!=0{goto a
}
l= -1
goto b
dR:nl=Fn11207(m,K,3)
a=m.M
nm=m.ExcPending
if nm!=0{goto a
}
goto dS
ah:ep=Fn11470(m,1024,1)
a=m.M
n4=m.ExcPending
if n4!=0{goto a
}
n5=Fn11217(m,v,ep,1024)
a=m.M
n6=m.ExcPending
if n6!=0{goto a
}
Fn11415(m,ep)
a=m.M
n7=m.ExcPending
if n7!=0{goto a
}
if E!=0{goto dT
}
dU:eq= *_i32(a,uint32(l0)+220)
if eq==0{goto ai
}
oa=int32(*_u8(a,uint32(c)+184))
if oa&1==0{goto ai
}
ob=Fn11207(m,eq,3)
a=m.M
oc=m.ExcPending
if oc!=0{goto a
}
ai:er= *_i32(a,uint32(l0)+224)
if er!=0{goto dV
}
dW:og=int32(*_u16(a,uint32(l0)+268))
oh=og&65527
*_u16(a,uint32(l0)+268)=uint16(oh)
es=0
oi=Fn11225(m,v,0,es)
a=m.M
oj=m.ExcPending
if oj!=0{goto a
}
ok=int32(*_u8(a,uint32(l0)+268))
if ok&16!=0{goto dX
}
ol= *_i32(a,uint32(l0))
et=0
bv=Fn11241(m,ol+20,9140521,26,et,et)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
*_i32(a,uint32(l0)+220)=bv
if bv==0{goto dY
}
eu= *_i32(a,uint32(l0)+208)
if eu&1048576!=0{goto dZ
}
if eu&2097152!=0{goto d0
}
ez=0
o2=Fn11230(m,v,bv,-1,ez)
a=m.M
o3=m.ExcPending
if o3!=0{goto a
}
o4=Fn11207(m,v,3)
a=m.M
o5=m.ExcPending
if o5!=0{goto a
}
l=ez
goto b
dG:nq= *_i32(a,uint32(l0)+228)
if nq==0{goto ah
}
goto dH
d1:O=c-48
m.G0=O
*_i32(a,uint32(O)+16)=19
nR=0
*_u8(a,uint32(O)+39)=uint8(nR)
vU= *(*int64)(unsafe.Add(a,_consts[11]))
*_i64(a,uint32(O)+20)=vU
vV= *(*int64)(unsafe.Add(a,_consts[12]))
*_i64(a,uint32(O)+28)=vV
nS= *(*int32)(unsafe.Add(a,_consts[13]))
*_i32(a,uint32(O)+35)=nS
*_i64(a,uint32(O)+8)=0
*_i64(a,uint32(O))=94489280513
*_i32(a,uint32(c)+240)=O
nT= *_i32(a,uint32(z)+16)
en=nT+8
*_i32(a,uint32(c)+200)=en
*_i32(a,uint32(c)+192)=en
nU=Fn5883(m,c+192,c+176)
a=m.M
nV=m.ExcPending
if nV!=0{goto a
}
nW=int32(*_u8(a,uint32(z)+4))
if nW&64!=0{goto aj
}
nX= *_i32(a,uint32(z))
eo=nX-1
*_i32(a,uint32(z))=eo
if eo!=0{goto aj
}
Fn11415(m,z)
a=m.M
nY=m.ExcPending
if nY!=0{goto a
}
aj:nZ= *_i32(a,uint32(l3))
if nZ==0{goto ah
}
if E!=0{goto d2
}
d3:n2=Fn11207(m,v,3)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
l= -1
goto b
dI:ns= *_i32(a,uint32(c)+320)
*_i32(a,uint32(c)+16)=ns
nt=Fn13850(m,l3,0,8624163,c+16)
a=m.M
nu=m.ExcPending
if nu!=0{goto a
}
nv= *_i32(a,uint32(c)+320)
Fn11415(m,nv)
a=m.M
nw=m.ExcPending
if nw!=0{goto a
}
if E==0{goto z
}
goto ag
dJ:ny=Fn11471(m,8944369)
a=m.M
nz=m.ExcPending
if nz!=0{goto a
}
*_i32(a,uint32(l3))=ny
nA=int32(*_u8(a,uint32(z)+4))
if nA&64!=0{goto ak
}
nB= *_i32(a,uint32(z))
ek=nB-1
*_i32(a,uint32(z))=ek
if ek!=0{goto ak
}
Fn11415(m,z)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
ak:if E!=0{goto ag
}
goto z
dK:el= *_i32(a,uint32(z)+16)
nH=Fn11217(m,bu,z+20,el)
a=m.M
nI=m.ExcPending
if nI!=0{goto a
}
if nH==el{goto d1
}
goto dL
d2:n0=Fn11207(m,K,3)
a=m.M
n1=m.ExcPending
if n1!=0{goto a
}
goto d3
dT:n8=Fn11207(m,K,3)
a=m.M
n9=m.ExcPending
if n9!=0{goto a
}
goto dU
dV:od=int32(*_u8(a,uint32(c)+185))
if od==1{goto d4
}
d5: *_i32(a,uint32(l0)+224)=0
goto dW
d4:oe=Fn11207(m,er,3)
a=m.M
of=m.ExcPending
if of!=0{goto a
}
goto d5
dX: *_i32(a,uint32(l0)+220)=v
l=es
goto b
dY: *_i32(a,uint32(l0)+220)=v
on= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+32)=on+20
oo=Fn13850(m,l3,0,8843879,c+32)
a=m.M
op=m.ExcPending
if op!=0{goto a
}
l= -1
goto b
dZ:oq=Fn13254(m)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
*_i32(a,uint32(c)+328)=775
*_i32(a,uint32(c)+320)=oq
Fn11550(m,c+320,8435963,6,31)
a=m.M
os=m.ExcPending
if os!=0{goto a
}
ot= *_i32(a,uint32(l0)+220)
ou=int32(*_u16(a,uint32(ot)+80))
bw=Fn11126(m,8894536,c+320,ou&1)
a=m.M
ov=m.ExcPending
if ov!=0{goto a
}
ow= *_i32(a,uint32(c)+320)
Fn13315(m,ow)
a=m.M
ox=m.ExcPending
if ox!=0{goto a
}
ev= *_i32(a,uint32(l0)+220)
if bw==0{goto d6
}
Fn11132(m,ev+32,bw)
a=m.M
oF=m.ExcPending
if oF!=0{goto a
}
ex=0
oG= *_i32(a,uint32(l0)+220)
oH=Fn11230(m,v,oG,-1,ex)
a=m.M
oI=m.ExcPending
if oI!=0{goto a
}
oJ=Fn11133(m,bw)
a=m.M
oK=m.ExcPending
if oK!=0{goto a
}
Fn11134(m,bw)
a=m.M
oL=m.ExcPending
if oL!=0{goto a
}
oM= *_i32(a,uint32(l0)+220)
oN=Fn11207(m,oM,3)
a=m.M
oO=m.ExcPending
if oO!=0{goto a
}
*_i32(a,uint32(l0)+220)=v
l=ex
goto b
d6:ew= -1
oy=Fn11230(m,v,ev,ew,0)
a=m.M
oz=m.ExcPending
if oz!=0{goto a
}
oA=Fn11207(m,v,3)
a=m.M
oB=m.ExcPending
if oB!=0{goto a
}
oC= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+48)=oC+20
oD=Fn13850(m,l3,4096,9138470,c+48)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
l=ew
goto b
d0:ey=0
oP=int32(*_u16(a,uint32(bv)+80))
cm=Fn11126(m,8544340,ey,oP&1)
a=m.M
oQ=m.ExcPending
if oQ!=0{goto a
}
oR= *_i32(a,uint32(l0)+220)
Fn11132(m,oR+32,cm)
a=m.M
oS=m.ExcPending
if oS!=0{goto a
}
oT= *_i32(a,uint32(l0)+220)
oU=Fn11230(m,v,oT,-1,0)
a=m.M
oV=m.ExcPending
if oV!=0{goto a
}
oW=Fn11133(m,cm)
a=m.M
oX=m.ExcPending
if oX!=0{goto a
}
Fn11134(m,cm)
a=m.M
oY=m.ExcPending
if oY!=0{goto a
}
oZ= *_i32(a,uint32(l0)+220)
o0=Fn11207(m,oZ,3)
a=m.M
o1=m.ExcPending
if o1!=0{goto a
}
*_i32(a,uint32(l0)+220)=v
l=ey
goto b
D:pb= *_i32(a,uint32(l0))
co=0
eA=Fn11241(m,pb+20,9137603,co,co,co)
a=m.M
pc=m.ExcPending
if pc!=0{goto a
}
p=eA
s=base.B2i32(eA!=0)
goto aD
aE:pe=Fn11471(m,8944468)
a=m.M
pf=m.ExcPending
if pf!=0{goto a
}
*_i32(a,uint32(l3))=pe
if s==0{t=A
goto c
}
pg=Fn11207(m,p,3)
a=m.M
ph=m.ExcPending
if ph!=0{goto a
}
t=A
goto c
d7: *_i32(a,uint32(l0)+32)=eN+23
goto m
aF:aP=l1+20
bx= *_i32(a,uint32(l1)+16)
eB=18
if uint32(bx)<uint32(eB){goto l
}
eC=int32(*(*uint8)(unsafe.Add(a,_consts[19])))
eD=int32(*_u8(a,uint32(eC)+uint32(_consts[4])))
eE=base.I32_extend8_s(eD)
eF=int32(*_u8(a,uint32(eC)+uint32(_consts[5])))
eG=base.I32_extend8_s(eF)
aQ=Fn37982(m,aP,eG,bx)
a=m.M
if eF!=eD{goto d8
}
aw=0
d9:if uint32(aQ)<uint32(aw){goto ea
}
eH=aw
eb:if aQ!=0{goto ec
}
eI=aw
ed:if aw!=0{goto ee
}
by=aQ
ef:if by==0{goto l
}
bz=aP+bx-eB
if uint32(bz)<uint32(by){goto l
}
pj=23302337
eJ=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
pk=int32(*_u8(a,uint32(eJ)+uint32(_consts[5])))
pl=int32(*_u8(a,uint32(eJ)+uint32(_consts[4])))
Z=by
bA=aw
bB=aQ
eg:eK=int32(*_u8(a,uint32(Z+17)))
if base.B2i32(eK!=pk)&base.B2i32(eK!=pl)!=0{goto al
}
aR=1
eh:pm=int32(*_u8(a,uint32(aR)+uint32(_consts[19])))
pn=int32(*_u8(a,uint32(pm)+uint32(_consts[5])))
po=int32(*_u8(a,uint32(aR+Z)))
pp=int32(*_u8(a,uint32(po)+uint32(_consts[5])))
if pn!=pp{goto al
}
if uint32(aR+23302321)<uint32(pj){aR=aR+1
goto eh
}
cp=Z
ei:if cp==0{goto ej
}
pz=int32(*(*uint16)(unsafe.Add(a,_consts[7])))
*_u16(a,uint32(b)+420)=uint16(pz)
pA= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(b)+416)=pA
eN=cp-aP
eO=eN+18
pB=Fn11217(m,e,aP,eO)
a=m.M
pC=m.ExcPending
if pC!=0{goto a
}
if pB==eO{goto ek
}
el:if s!=0{goto em
}
en:pH=Fn11207(m,e,3)
a=m.M
pI=m.ExcPending
if pI!=0{goto a
}
pJ= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+256)=pJ+20
pK=Fn13850(m,l3,0,9586244,b+256)
a=m.M
pL=m.ExcPending
if pL!=0{goto a
}
t=A
goto c
eo:cp=0
goto ei
l:goto eo
d8:pi=Fn37982(m,aP,eE,bx)
a=m.M
aw=pi
goto d9
ea:eH=aQ
goto eb
ec:eI=eH
goto ed
ee:by=eI
goto ef
al:if Z==bB{goto ep
}
ax=bB
eq:if Z==bA{goto er
}
ay=bA
es:if uint32(ax)<uint32(ay){goto et
}
eL=ay
eu:if ax!=0{goto ev
}
eM=ay
ew:if ay!=0{goto ex
}
bC=ax
ey:if bC==0{goto l
}
if uint32(bC)<=uint32(bz){Z=bC
bA=ay
bB=ax
goto eg
}
goto l
ep:pq=Fn37982(m,bB+1,eG,bz-Z)
a=m.M
ax=pq
goto eq
er:pr=Fn37982(m,bA+1,eE,bz-Z)
a=m.M
ay=pr
goto es
et:eL=ax
goto eu
ev:eM=eL
goto ew
ex:bC=eM
goto ey
ej:if s!=0{goto ez
}
eA:pu=Fn11207(m,e,3)
a=m.M
pv=m.ExcPending
if pv!=0{goto a
}
pw= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=pw+20
px=Fn13850(m,l3,0,9527562,b)
a=m.M
py=m.ExcPending
if py!=0{goto a
}
t=A
goto c
ez:ps=Fn11207(m,p,3)
a=m.M
pt=m.ExcPending
if pt!=0{goto a
}
goto eA
ek:pD=Fn11217(m,e,b+416,5)
a=m.M
pE=m.ExcPending
if pE!=0{goto a
}
if pD==5{goto d7
}
goto el
em:pF=Fn11207(m,p,3)
a=m.M
pG=m.ExcPending
if pG!=0{goto a
}
goto en
eB:Fn11415(m,aS)
a=m.M
p4=m.ExcPending
if p4!=0{goto a
}
t=A
goto c
aH:Fn11415(m,az)
a=m.M
p3=m.ExcPending
if p3!=0{goto a
}
goto m
F:if s!=0{goto eC
}
eD:pW=Fn11207(m,e,3)
a=m.M
pX=m.ExcPending
if pX!=0{goto a
}
pY= *_i32(a,uint32(l0))
eV=pY+20
if aS==0{goto eE
}
*_i32(a,uint32(b)+288)=eV
p1=Fn13850(m,l3,0,9586295,b+288)
a=m.M
p2=m.ExcPending
if p2!=0{goto a
}
eW= *_i32(a,uint32(aS)+4)
if eW&64!=0{t=A
goto c
}
if eW&128==0{goto eB
}
Fn38023(m,aS)
a=m.M
t=A
goto c
aG:pQ=Fn11230(m,p,e,eP,b+416)
a=m.M
pR=m.ExcPending
if pR!=0{goto a
}
pS= *_i32(a,uint32(l0)+32)
pT= *_i32(a,uint32(b)+416)
if pS==pT{goto m
}
aS=0
goto F
eC:pU=Fn11207(m,p,3)
a=m.M
pV=m.ExcPending
if pV!=0{goto a
}
goto eD
eE: *_i32(a,uint32(b)+272)=eV
pZ=Fn13850(m,l3,0,9586091,b+272)
a=m.M
p0=m.ExcPending
if p0!=0{goto a
}
t=A
goto c
aI:bD= *_i32(a,uint32(cq)+16)
p6=Fn13743(m,b+392,bD,0)
a=m.M
p7=m.ExcPending
if p7!=0{goto a
}
if bD!=0{goto eF
}
eG:p9= *_i32(a,uint32(b)+392)
*_i32(a,uint32(p9)+16)=bD
goto G
eF:eX= *_i32(a,uint32(b)+392)
p8= *_i32(a,uint32(eX)+16)
eY=20
base.MemoryCopy(m,eX+p8+eY,cq+eY,bD)
goto eG
aJ:e0=1
q=I
fr=18
fs=e0
ft=e0
fu=I
fv=I
fw=65536
goto aV
aL:qi=Fn11207(m,e3,3)
a=m.M
qj=m.ExcPending
if qj!=0{goto a
}
*_i32(a,uint32(w)+84)=0
goto aM
aO:ab=0
ac=aB
goto q
aN:ab=aA
ac=0
goto q
H:qz= *_i32(a,uint32(e7)+16)
e9=e8
fa=qz
goto aR
aP:if cr!=0{goto eH
}
*_i64(a,uint32(b)+416)=0
qt=Fn9457(m)
a=m.M
qu=m.ExcPending
if qu!=0{goto a
}
*_i32(a,uint32(b)+404)=qt
Fn9452(m,b+416,w+24,b+404)
a=m.M
qv=m.ExcPending
if qv!=0{goto a
}
qw= *_i32(a,uint32(b)+404)
Fn9459(m,qw)
a=m.M
qx=m.ExcPending
if qx!=0{goto a
}
e5= *_i32(a,uint32(b)+416)
*_i32(a,uint32(w)+40)=e5
cs=e5
goto aQ
eH:qr= *_i32(a,uint32(w)+48)
qs= *_i32(a,uint32(qr)+16)
e7=cr
e8=qs
goto H
aS:qA= *_i32(a,uint32(w)+88)
if qA!=1{ad=L
ae=aV
af=aU
ag=ab
ah=ac
ai=aa
aj=aT
goto g
}
*_i32(a,uint32(w)+88)=0
ad=L
ae=aV
af=aU
ag=ab
ah=ac
ai=aa
aj=aT
goto g
I:cw=Fn5886(m,g,0)
a=m.M
qG=m.ExcPending
if qG!=0{goto a
}
qH=Fn5888(m,g,0,1)
a=m.M
qI=m.ExcPending
if qI!=0{goto a
}
if qH== -1{goto eI
}
*_i32(a,uint32(b)+408)= -1
qR= *_i32(a,uint32(g))
qS=Fn8764(m,b+408,cw,qR)
a=m.M
qT=m.ExcPending
if qT!=0{goto a
}
qU= *_i32(a,uint32(b)+408)
*_i32(a,uint32(g)+12)=qU^ -1
qV=int32(*_u16(a,uint32(g)+122))
qW=qV|1
*_u16(a,uint32(g)+122)=uint16(qW)
qX=int32(*_u8(a,uint32(g)+17))
if qX&240==0{goto eJ
}
qZ=int32(*_u16(a,uint32(g)+16))
fd=qZ&61440
if fd==8192{goto eK
}
fe=0
eL:if fd==4096{goto eM
}
ff=fe
eN:fg=0
an=Fn11126(m,ff,fg,fg)
a=m.M
q0=m.ExcPending
if q0!=0{goto a
}
if an==0{goto eO
}
if L!=0{goto eP
}
cx=Fn11160(m,0)
a=m.M
ra=m.ExcPending
if ra!=0{goto a
}
*_i32(a,uint32(g)+84)=cx
if cx!=0{bI=cx
goto am
}
Fn11129(m,an)
a=m.M
rb=m.ExcPending
if rb!=0{goto a
}
rc=Fn11471(m,8944468)
a=m.M
rd=m.ExcPending
if rd!=0{goto a
}
*_i32(a,uint32(l3))=rc
if s!=0{goto eQ
}
eR:H=e
goto e
eI:if s!=0{goto eS
}
eT:qL=Fn11207(m,e,3)
a=m.M
qM=m.ExcPending
if qM!=0{goto a
}
qN= *_i32(a,uint32(g)+48)
qO= *_i32(a,uint32(l0))
fc=20
*_i32(a,uint32(b)+212)=qO+fc
*_i32(a,uint32(b)+208)=qN+fc
qP=Fn13850(m,l3,0,9586388,b+208)
a=m.M
qQ=m.ExcPending
if qQ!=0{goto a
}
goto n
eS:qJ=Fn11207(m,p,3)
a=m.M
qK=m.ExcPending
if qK!=0{goto a
}
goto eT
eJ:qY= *_i32(a,uint32(g))
*_i32(a,uint32(g)+8)=qY
ad=L
ae=aV
af=aU
ag=ab
ah=ac
ai=aa
aj=aT
goto g
eK:fe=8544340
goto eL
eM:ff=8894536
goto eN
eO:if s!=0{goto eU
}
eV:q3=Fn11207(m,e,3)
a=m.M
q4=m.ExcPending
if q4!=0{goto a
}
q5= *_i32(a,uint32(g)+16)
q6= *_i32(a,uint32(g)+48)
q7= *_i32(a,uint32(l0))
fh=20
*_i32(a,uint32(b)+232)=q7+fh
*_i32(a,uint32(b)+228)=q6+fh
if q5&4096!=0{goto eW
}
fi=9403878
eX: *_i32(a,uint32(b)+224)=fi
q8=Fn13850(m,l3,0,9586140,b+224)
a=m.M
q9=m.ExcPending
if q9!=0{goto a
}
goto n
eU:q1=Fn11207(m,p,3)
a=m.M
q2=m.ExcPending
if q2!=0{goto a
}
goto eV
eW:fi=8692068
goto eX
am:vX= *_i64(a,uint32(bI)+120)
*_i64(a,uint32(g)+72)=vX
rg=Fn11223(m,cw)
a=m.M
rh=m.ExcPending
if rh!=0{goto a
}
fj=0
ri=Fn5888(m,g,fj,fj)
a=m.M
rj=m.ExcPending
if rj!=0{goto a
}
if ri== -1{goto eY
}
rl= *_i32(a,uint32(g)+84)
Fn11132(m,rl+32,an)
a=m.M
rm=m.ExcPending
if rm!=0{goto a
}
rn= *_i32(a,uint32(g)+84)
ro= *_i32(a,uint32(g))
rp=Fn11230(m,cw,rn,ro,0)
a=m.M
rq=m.ExcPending
if rq!=0{goto a
}
if rp==0{goto eZ
}
Fn11134(m,an)
a=m.M
rr=m.ExcPending
if rr!=0{goto a
}
fl=9586454
if s==0{cE=fl
goto r
}
fm=fl
e0:rs=Fn11207(m,p,3)
a=m.M
rt=m.ExcPending
if rt!=0{goto a
}
cE=fm
goto r
eP: *_i32(a,uint32(g)+84)=L
bI=L
goto am
eQ:re=Fn11207(m,p,3)
a=m.M
rf=m.ExcPending
if rf!=0{goto a
}
goto eR
eZ:ru=Fn11133(m,an)
a=m.M
rv=m.ExcPending
if rv!=0{goto a
}
rw= *_i32(a,uint32(g)+84)
rx=Fn11223(m,rw)
a=m.M
ry=m.ExcPending
if ry!=0{goto a
}
Fn11134(m,an)
a=m.M
rz=m.ExcPending
if rz!=0{goto a
}
rA= *_i32(a,uint32(g)+84)
rB=Fn11225(m,rA,0,2)
a=m.M
rC=m.ExcPending
if rC!=0{goto a
}
rD= *_i32(a,uint32(g)+84)
vY= *_i64(a,uint32(rD)+120)
fn= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+20)=fn
vZ= *_i64(a,uint32(g)+72)
v0=vY-vZ
*_u32(a,uint32(g)+8)=uint32(v0)
rE=int32(*_u16(a,uint32(g)+122))
rF=rE|2
*_u16(a,uint32(g)+122)=uint16(rF)
ad=bI
ae=aV
af=aU
ag=ab
ah=ac
ai=fn&61440|aa
aj=aT
goto g
eY:Fn11129(m,an)
a=m.M
rk=m.ExcPending
if rk!=0{goto a
}
fk=9586388
if s!=0{fm=fk
goto e0
}
cE=fk
goto r
aT:fq=16
goto aU
aW:fx=0
*_i32(a,uint32(l0)+16)=fx
cy=fx
goto aX
aY:rH= *_i32(a,uint32(fy)+16)
fz=rH
goto aZ
a0:fA=1
*_i32(a,uint32(b)+448)=cz+fA
fB=fA
goto a1
e1: *_i32(a,uint32(l0)+16)=bJ
fD= *_i32(a,uint32(b)+392)
if fD!=0{goto e2
}
fE=0
e3: *_i32(a,uint32(b)+448)=fE
rW=Fn11217(m,e,b+448,4)
a=m.M
rX=m.ExcPending
if rX!=0{goto a
}
if rW==4{goto e4
}
e5:aW= *_i32(a,uint32(b)+392)
if aW!=0{goto e6
}
e7: *_i32(a,uint32(b)+396)=0
if s!=0{goto e8
}
e9:r5=Fn11207(m,e,3)
a=m.M
r6=m.ExcPending
if r6!=0{goto a
}
*_i32(a,uint32(l0)+16)=bJ
r7= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+176)=r7+20
r8=Fn13850(m,l3,0,9586801,b+176)
a=m.M
r9=m.ExcPending
if r9!=0{goto a
}
if q!=0{H=q
goto e
}
goto f
a2:rL= *_i32(a,uint32(l0)+12)
fC= *_i32(a,uint32(l0)+16)
rM=Fn11217(m,e,rL,fC)
a=m.M
rN=m.ExcPending
if rN!=0{goto a
}
if rM==fC{goto e1
}
goto a3
a4:rO=Fn11207(m,p,3)
a=m.M
rP=m.ExcPending
if rP!=0{goto a
}
goto a5
e2:rV= *_i32(a,uint32(fD)+16)
fE=rV
goto e3
A: *_i32(a,uint32(b)+396)=0
fI= *_i32(a,uint32(l0)+60)
if fI!=0{goto fa
}
fb:if fB==0{goto an
}
sU=Fn11217(m,e,b+448,1)
a=m.M
sV=m.ExcPending
if sV!=0{goto a
}
if sU==1{goto an
}
if s!=0{goto fc
}
fd:sY=Fn11207(m,e,3)
a=m.M
sZ=m.ExcPending
if sZ!=0{goto a
}
s0=Fn11471(m,8886111)
a=m.M
s1=m.ExcPending
if s1!=0{goto a
}
*_i32(a,uint32(l3))=s0
if q!=0{H=q
goto e
}
goto f
ao:sa=int32(*_u8(a,uint32(aX)+4))
if sa&64!=0{goto ap
}
sb= *_i32(a,uint32(aX))
fH=sb-1
*_i32(a,uint32(aX))=fH
if fH!=0{goto ap
}
Fn11415(m,aX)
a=m.M
sc=m.ExcPending
if sc!=0{goto a
}
ap: *_i32(a,uint32(b)+392)=0
goto A
fe:fG= *_i32(a,uint32(b)+392)
if fG==0{goto A
}
aX=fG
goto ao
e4:bK= *_i32(a,uint32(b)+392)
if bK==0{goto A
}
cA= *_i32(a,uint32(bK)+16)
if cA==0{aX=bK
goto ao
}
rY=Fn11217(m,e,bK+20,cA)
a=m.M
rZ=m.ExcPending
if rZ!=0{goto a
}
if rY==cA{goto fe
}
goto e5
e6:r0=int32(*_u8(a,uint32(aW)+4))
if r0&64!=0{goto aq
}
r1= *_i32(a,uint32(aW))
fF=r1-1
*_i32(a,uint32(aW))=fF
if fF!=0{goto aq
}
Fn11415(m,aW)
a=m.M
r2=m.ExcPending
if r2!=0{goto a
}
aq: *_i32(a,uint32(b)+392)=0
goto e7
e8:r3=Fn11207(m,p,3)
a=m.M
r4=m.ExcPending
if r4!=0{goto a
}
goto e9
fa:sd= *_i32(a,uint32(l0)+56)
bL=sd
fJ=fI<<5
ff:se=int32(*_u8(a,uint32(bL+8)))
if se==0{goto o
}
F= *_i32(a,uint32(bL))
fK=int32(*_u16(a,uint32(F)+122))
if fK&20!=0{goto o
}
sf= *_i32(a,uint32(F)+48)
sg= *_i32(a,uint32(sf)+16)
*_i32(a,uint32(b)+416)=sg+int32(uint32(fK)>>3)&1
sh=Fn11217(m,e,b+416,4)
a=m.M
si=m.ExcPending
if si!=0{goto a
}
if sh!=4{goto ar
}
fL= *_i32(a,uint32(F)+48)
fM= *_i32(a,uint32(fL)+16)
sj=Fn11217(m,e,fL+20,fM)
a=m.M
sk=m.ExcPending
if sk!=0{goto a
}
if sj!=fM{goto ar
}
sl=int32(*_u8(a,uint32(F)+122))
if sl&8==0{goto as
}
sm=Fn11217(m,e,9440401,1)
a=m.M
sn=m.ExcPending
if sn!=0{goto a
}
if sm==1{goto as
}
ar:if s!=0{goto fg
}
fh:sq=Fn11207(m,e,3)
a=m.M
sr=m.ExcPending
if sr!=0{goto a
}
ss= *_i32(a,uint32(l0))
fN=20
fO=ss+fN
st= *_i32(a,uint32(F)+48)
fP=st+fN
su=int32(*_u8(a,uint32(F)+122))
if su&8!=0{goto fi
}
*_i32(a,uint32(b)+148)=fO
*_i32(a,uint32(b)+144)=fP
sx=Fn13850(m,l3,0,9586685,b+144)
a=m.M
sy=m.ExcPending
if sy!=0{goto a
}
if q!=0{H=q
goto e
}
goto f
o:fS=32
fT=fJ-fS
if fT!=0{bL=bL+fS
fJ=fT
goto ff
}
goto fb
as:sz=m.G0
aY=sz-16
m.G0=aY
*_i64(a,uint32(aY)+8)=0
gp=1000000000
sA=Fn37745(m,0,gp,aY+8)
a=m.M
v1= *_i64(a,uint32(aY)+8)
v2=base.I64_div_u_s(v1,gp)
m.G0=aY+16
sB= *_i32(a,uint32(F))
*_u32(a,uint32(b)+420)=uint32(v2)
*_i32(a,uint32(b)+416)=sB
sC= *_i32(a,uint32(F)+8)
sD= *_i32(a,uint32(F)+12)
sE= *_i32(a,uint32(F)+16)
*_i32(a,uint32(b)+432)=sE
*_i32(a,uint32(b)+428)=sD
*_i32(a,uint32(b)+424)=sC
bM= *_i32(a,uint32(F)+40)
if bM==0{goto fj
}
sH= *_i32(a,uint32(bM)+16)
*_i32(a,uint32(b)+436)=sH
sI=Fn11217(m,e,b+416,24)
a=m.M
sJ=m.ExcPending
if sJ!=0{goto a
}
if sI!=24{goto at
}
fQ= *_i32(a,uint32(bM)+16)
sK=Fn11217(m,e,bM+20,fQ)
a=m.M
sL=m.ExcPending
if sL!=0{goto a
}
if sK==fQ{goto o
}
at:if s!=0{goto fk
}
fl:sO=Fn11207(m,e,3)
a=m.M
sP=m.ExcPending
if sP!=0{goto a
}
sQ= *_i32(a,uint32(F)+48)
sR= *_i32(a,uint32(l0))
fR=20
*_i32(a,uint32(b)+132)=sR+fR
*_i32(a,uint32(b)+128)=sQ+fR
sS=Fn13850(m,l3,0,9586608,b+128)
a=m.M
sT=m.ExcPending
if sT!=0{goto a
}
if q!=0{H=q
goto e
}
goto f
fg:so=Fn11207(m,p,3)
a=m.M
sp=m.ExcPending
if sp!=0{goto a
}
goto fh
fi: *_i32(a,uint32(b)+164)=fO
*_i32(a,uint32(b)+160)=fP
sv=Fn13850(m,l3,0,9586536,b+160)
a=m.M
sw=m.ExcPending
if sw!=0{goto a
}
if q!=0{H=q
goto e
}
goto f
fj: *_i32(a,uint32(b)+436)=0
sF=Fn11217(m,e,b+416,24)
a=m.M
sG=m.ExcPending
if sG!=0{goto a
}
if sF!=24{goto at
}
goto o
fk:sM=Fn11207(m,p,3)
a=m.M
sN=m.ExcPending
if sN!=0{goto a
}
goto fl
an:v3= *_i64(a,uint32(e)+120)
fU= *_i32(a,uint32(l0)+60)
if fU!=0{goto fm
}
fn:if q!=0{goto fo
}
fp:tL=Fn11225(m,e,0,0)
a=m.M
tM=m.ExcPending
if tM!=0{goto a
}
f5= *_i32(a,uint32(l0)+236)
if f5!=0{goto fq
}
fr: *_i32(a,uint32(b)+388)=0
ak=Fn5908(m,l0,e,b+388)
a=m.M
tO=m.ExcPending
if tO!=0{goto a
}
if ak==0{goto fs
}
tY= *_i32(a,uint32(ak)+16)
tZ=Fn11217(m,e,ak+20,tY)
a=m.M
t0=m.ExcPending
if t0!=0{goto a
}
t1= *_i32(a,uint32(l0)+228)
if uint32(t1-16)<=2{goto ft
}
fu:t5=int32(*_u8(a,uint32(ak)+4))
if t5&64!=0{goto au
}
t6= *_i32(a,uint32(ak))
f6=t6-1
*_i32(a,uint32(ak))=f6
if f6!=0{goto au
}
Fn11415(m,ak)
a=m.M
t7=m.ExcPending
if t7!=0{goto a
}
au:t8= *_i32(a,uint32(l0)+228)
*_i32(a,uint32(b)+368)=t8
t9=Fn11217(m,e,b+368,4)
a=m.M
ua=m.ExcPending
if ua!=0{goto a
}
ub=Fn11217(m,e,9325772,4)
a=m.M
uc=m.ExcPending
if uc!=0{goto a
}
f7= *_i32(a,uint32(l0)+220)
if ft&base.B2i32(f7!=0)!=0{goto fv
}
fw:f8= *_i32(a,uint32(l0)+224)
if f8!=0{goto fx
}
fy:if s!=0{goto fz
}
fA: *_i32(a,uint32(l0)+32)=base.I32_wrap_i64(vW)
uj=int32(*_u16(a,uint32(l0)+268))
uk=uj&65527
*_u16(a,uint32(l0)+268)=uint16(uk)
ul=Fn11225(m,e,0,0)
a=m.M
um=m.ExcPending
if um!=0{goto a
}
un=int32(*_u8(a,uint32(l0)+268))
if un&16!=0{goto fB
}
uo= *_i32(a,uint32(l0))
f9=0
bO=Fn11241(m,uo+20,9140521,26,f9,f9)
a=m.M
up=m.ExcPending
if up!=0{goto a
}
*_i32(a,uint32(l0)+220)=bO
if bO==0{goto fC
}
ga= *_i32(a,uint32(l0)+208)
if ga&1048576!=0{goto fD
}
if ga&2097152!=0{goto fE
}
u2=Fn11230(m,e,bO,-1,0)
a=m.M
u3=m.ExcPending
if u3!=0{goto a
}
u4=Fn11207(m,e,3)
a=m.M
u5=m.ExcPending
if u5!=0{goto a
}
u6= *_i32(a,uint32(l0)+220)
bQ=u6
B:gb=0
v5=int64(*_u32(a,uint32(l0)+32))
u7=Fn11225(m,bQ,v5,gb)
a=m.M
u8=m.ExcPending
if u8!=0{goto a
}
if u7!= -1{t=gb
goto c
}
u9= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+48)=u9+20
va=Fn13850(m,l3,0,9586334,b+48)
a=m.M
vb=m.ExcPending
if vb!=0{goto a
}
goto n
fc:sW=Fn11207(m,p,3)
a=m.M
sX=m.ExcPending
if sX!=0{goto a
}
goto fd
fm:s2= *_i32(a,uint32(l0)+56)
bN=s2
fV=fU<<5
aD=v3
fF:s3=int32(*_u8(a,uint32(bN+8)))
if s3==0{bR=aD
goto p
}
r= *_i32(a,uint32(bN))
s4=int32(*_u8(a,uint32(r)+122))
if s4&28!=0{bR=aD
goto p
}
cB= *_i32(a,uint32(r)+84)
if cB!=0{goto fG
}
fW=Fn5886(m,r,0)
a=m.M
s7=m.ExcPending
if s7!=0{goto a
}
fX=0
s8=Fn5888(m,r,fX,fX)
a=m.M
s9=m.ExcPending
if s9!=0{goto a
}
if s8== -1{goto fH
}
if fW!=0{f0=fW
goto av
}
if s!=0{goto fI
}
fJ:tk=Fn11207(m,e,3)
a=m.M
tl=m.ExcPending
if tl!=0{goto a
}
tm= *_i32(a,uint32(r)+48)
tn= *_i32(a,uint32(l0))
fZ=20
*_i32(a,uint32(b)+100)=tn+fZ
*_i32(a,uint32(b)+96)=tm+fZ
to=Fn13850(m,l3,0,9586388,b+96)
a=m.M
tp=m.ExcPending
if tp!=0{goto a
}
if q!=0{H=q
goto e
}
goto f
p:f3=32
f4=fV-f3
if f4!=0{bN=bN+f3
fV=f4
aD=bR
goto fF
}
goto fn
av: *_i64(a,uint32(r)+64)=aD
*_i64(a,uint32(r)+56)=aD
f1= *_i32(a,uint32(r)+8)
tq=Fn11230(m,f0,e,f1,b+412)
a=m.M
tr=m.ExcPending
if tr!=0{goto a
}
if tq== -1{goto fK
}
tA=int32(*_u16(a,uint32(r)+122))
tB=tA&65533
*_u16(a,uint32(r)+122)=uint16(tB)
tC= *_i32(a,uint32(r)+84)
if tC!=0{goto fL
}
fM:gq=base.I64_extend_i32_u(f1)+aD
tD= *_i32(a,uint32(r)+88)
switch tD-1{case 0:goto aw
case 1:goto fN
default:bR=gq
goto p
}
fG:v4= *_i64(a,uint32(r)+72)
s5=Fn11225(m,cB,v4,0)
a=m.M
s6=m.ExcPending
if s6!=0{goto a
}
f0=cB
goto av
fH:if s!=0{goto fO
}
fP:tc=Fn11207(m,e,3)
a=m.M
td=m.ExcPending
if td!=0{goto a
}
te= *_i32(a,uint32(r)+48)
tf= *_i32(a,uint32(l0))
fY=20
*_i32(a,uint32(b)+84)=tf+fY
*_i32(a,uint32(b)+80)=te+fY
tg=Fn13850(m,l3,0,9586388,b+80)
a=m.M
th=m.ExcPending
if th!=0{goto a
}
if q!=0{H=q
goto e
}
goto f
fO:ta=Fn11207(m,p,3)
a=m.M
tb=m.ExcPending
if tb!=0{goto a
}
goto fP
fI:ti=Fn11207(m,p,3)
a=m.M
tj=m.ExcPending
if tj!=0{goto a
}
goto fJ
fK:if s!=0{goto fQ
}
fR:tu=Fn11207(m,e,3)
a=m.M
tv=m.ExcPending
if tv!=0{goto a
}
tw= *_i32(a,uint32(r)+48)
tx= *_i32(a,uint32(l0))
f2=20
*_i32(a,uint32(b)+116)=tx+f2
*_i32(a,uint32(b)+112)=tw+f2
ty=Fn13850(m,l3,0,9586189,b+112)
a=m.M
tz=m.ExcPending
if tz!=0{goto a
}
if q!=0{H=q
goto e
}
goto f
fQ:ts=Fn11207(m,p,3)
a=m.M
tt=m.ExcPending
if tt!=0{goto a
}
goto fR
fL: *_i64(a,uint32(r)+72)=0
*_i32(a,uint32(r)+84)=0
goto fM
aw: *_i32(a,uint32(r)+88)=0
bR=gq
goto p
fN:tE= *_i32(a,uint32(r)+92)
if tE!=0{goto C
}
cC= *_i32(a,uint32(r)+80)
tF= *_i32(a,uint32(l0)+220)
if cC==tF{goto C
}
tG= *_i32(a,uint32(l0)+224)
if cC==tG{goto C
}
tH=Fn11207(m,cC,3)
a=m.M
tI=m.ExcPending
if tI!=0{goto a
}
C: *_i32(a,uint32(r)+80)=0
goto aw
fo:tJ=Fn11207(m,q,3)
a=m.M
tK=m.ExcPending
if tK!=0{goto a
}
goto fp
fq:Fn11415(m,f5)
a=m.M
tN=m.ExcPending
if tN!=0{goto a
}
*_i32(a,uint32(l0)+236)=0
goto fr
fs:tP= *_i32(a,uint32(b)+388)
*_i32(a,uint32(b)+16)=tP
tQ=Fn13850(m,l3,0,8626913,b+16)
a=m.M
tR=m.ExcPending
if tR!=0{goto a
}
tS= *_i32(a,uint32(b)+388)
Fn11415(m,tS)
a=m.M
tT=m.ExcPending
if tT!=0{goto a
}
if s!=0{goto fS
}
fT:tW=Fn11207(m,e,3)
a=m.M
tX=m.ExcPending
if tX!=0{goto a
}
t=A
goto c
fS:tU=Fn11207(m,p,3)
a=m.M
tV=m.ExcPending
if tV!=0{goto a
}
goto fT
ft:t2= *_i32(a,uint32(ak)+16)
*_i32(a,uint32(b)+368)=t2
t3=Fn11217(m,e,b+368,4)
a=m.M
t4=m.ExcPending
if t4!=0{goto a
}
goto fu
fv:ud=Fn11207(m,f7,3)
a=m.M
ue=m.ExcPending
if ue!=0{goto a
}
goto fw
fx:if fs!=0{goto fU
}
fV: *_i32(a,uint32(l0)+224)=0
goto fy
fU:uf=Fn11207(m,f8,3)
a=m.M
ug=m.ExcPending
if ug!=0{goto a
}
goto fV
fz:uh=Fn11207(m,p,3)
a=m.M
ui=m.ExcPending
if ui!=0{goto a
}
goto fA
fB: *_i32(a,uint32(l0)+220)=e
bQ=e
goto B
fC: *_i32(a,uint32(l0)+220)=e
uq= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=uq+20
ur=Fn13850(m,l3,4096,8843879,b+32)
a=m.M
us=m.ExcPending
if us!=0{goto a
}
t=A
goto c
fD:ut=Fn13254(m)
a=m.M
uu=m.ExcPending
if uu!=0{goto a
}
*_i32(a,uint32(b)+376)=775
*_i32(a,uint32(b)+368)=ut
Fn11550(m,b+368,8435963,6,31)
a=m.M
uv=m.ExcPending
if uv!=0{goto a
}
uw= *_i32(a,uint32(l0)+220)
ux=int32(*_u16(a,uint32(uw)+80))
bP=Fn11126(m,8894536,b+368,ux&1)
a=m.M
uy=m.ExcPending
if uy!=0{goto a
}
uz= *_i32(a,uint32(b)+368)
Fn13315(m,uz)
a=m.M
uA=m.ExcPending
if uA!=0{goto a
}
if bP==0{goto fW
}
uE= *_i32(a,uint32(l0)+220)
Fn11132(m,uE+32,bP)
a=m.M
uF=m.ExcPending
if uF!=0{goto a
}
uG= *_i32(a,uint32(l0)+220)
uH=Fn11230(m,e,uG,-1,0)
a=m.M
uI=m.ExcPending
if uI!=0{goto a
}
uJ=Fn11133(m,bP)
a=m.M
uK=m.ExcPending
if uK!=0{goto a
}
Fn11134(m,bP)
a=m.M
uL=m.ExcPending
if uL!=0{goto a
}
uM= *_i32(a,uint32(l0)+220)
uN=Fn11207(m,uM,3)
a=m.M
uO=m.ExcPending
if uO!=0{goto a
}
*_i32(a,uint32(l0)+220)=e
bQ=e
goto B
fW:uB= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+64)=uB+20
uC=Fn13850(m,l3,4096,9138470,b- -64)
a=m.M
uD=m.ExcPending
if uD!=0{goto a
}
t=A
goto c
fE:uP=int32(*_u16(a,uint32(bO)+80))
cD=Fn11126(m,8544340,0,uP&1)
a=m.M
uQ=m.ExcPending
if uQ!=0{goto a
}
uR= *_i32(a,uint32(l0)+220)
Fn11132(m,uR+32,cD)
a=m.M
uS=m.ExcPending
if uS!=0{goto a
}
uT= *_i32(a,uint32(l0)+220)
uU=Fn11230(m,e,uT,-1,0)
a=m.M
uV=m.ExcPending
if uV!=0{goto a
}
uW=Fn11133(m,cD)
a=m.M
uX=m.ExcPending
if uX!=0{goto a
}
Fn11134(m,cD)
a=m.M
uY=m.ExcPending
if uY!=0{goto a
}
uZ= *_i32(a,uint32(l0)+220)
u0=Fn11207(m,uZ,3)
a=m.M
u1=m.ExcPending
if u1!=0{goto a
}
*_i32(a,uint32(l0)+220)=e
bQ=e
goto B
a6:vk=int32(*_u8(a,uint32(aZ)+8))
if vk==0{goto ax
}
cF= *_i32(a,uint32(aZ))
vl= *_i32(a,uint32(cF)+84)
if vl==0{goto ax
}
*_i64(a,uint32(cF)+72)=0
*_i32(a,uint32(cF)+84)=0
ax:gh=aZ+32
goto a7
}
func Fn8588(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,oc,b,dg,gg,od,gh,dh,oe,of,aj,og,di,oh,gi,oi int32
var oj,dj,ok,ol,gj,gk,om,bE,bF,bG,bH,on,g,oo,bn,op int32
var oq,or,os,ot,ou,ov,ow,bI,gl,ox,gm,gn,bJ,gp,gq,oy int32
var gr,oz,gs,gt,gu,oA,oB,oC,aQ,oD,oE,oF,gv,oG,gw,oH int32
var c,oI,p,oJ,gx,gy,Z,oK,R,dk,oL,gz,dl,gA,bK,bL int32
var gB,oM,oN,gC,dm,gD,dn,aY,oO,gE,oP,bM,aC,gF,oQ,do int32
var gG,gH,bN,gI,gJ,oR,gK,oS,gL,gM,gN,oT,oU,oV,oW,dp int32
var oX,dq,dr,ds,gO,gP,gQ,dt,gR,du,oY,gS,oZ,bo,o0,o1 int32
var o2,o3,gT,gU,o4,o5,gV,gW,v,o6,D,aR,gX,o7,dv,gY int32
var gZ,bO,g0,g1,o8,g2,o9,g3,g4,g5,pa,pb,dw,pc,dx,dy int32
var dz,g6,g7,g8,dA,g9,dB,dC,pd,ha,dD,hb,bP,bQ,hc,pe int32
var pf,hd,dE,he,dF,aZ,pg,ph,a0,pi,pj,pk,pl,hf,pm,pn int32
var a1,po,pp,hg,pq,pr,ps,pt,pu,hh,pv,bp,pw,px,py,pz int32
var hi,hj,pA,pB,hk,hl,s,pC,aD,dG,pD,hm,dH,hn,bR,bS int32
var ho,pE,pF,hp,dI,hq,dJ,bq,pG,dK,pH,pI,hr,pJ,pK,a2 int32
var pL,pM,hs,pN,pO,x,pP,bT,ht,pQ,hu,hv,bU,hw,hx,pR int32
var hy,pS,hz,hA,hB,pT,pU,hC,pV,br,pW,pX,dL,pY,hD,dM int32
var hE,bV,bW,hF,pZ,p0,hG,dN,hH,dO,a3,p1,p2,bX,p3,p4 int32
var p5,p6,p7,p8,hI,p9,hJ,qa,hK,hL,h,qb,B,qc,dP,qd int32
var hM,dQ,hN,bY,bZ,hO,qe,qf,hP,dR,hQ,dS,bs,qg,dT,qh int32
var qi,hR,qj,qk,a4,ql,qm,hS,aS,hT,qn,hU,hV,hW,b0,hX int32
var hY,qo,hZ,qp,h0,h1,h2,qq,qr,dU,qs,dV,dW,dX,h3,h4 int32
var h5,dY,h6,dZ,qt,h7,qu,bt,qv,qw,qx,qy,qz,qA,y,qB int32
var b1,h8,qC,h9,ia,b2,ib,ic,qD,id,qE,ie,ig,ih,qF,qG int32
var ii,qH,bu,qI,qJ,d0,qK,ij,d1,ik,b3,b4,il,qL,qM,im int32
var d2,in,d3,a5,qN,qO,b5,qP,qQ,qR,qS,qT,qU,io,qV,ip int32
var qW,i,qX,iq,qY,qZ,ir,is,aT,q0,S,d4,q1,it,d5,iu int32
var b6,b7,iv,q2,q3,iw,d6,ix,d7,a6,iy,iz,iA,b8,iB,aE int32
var iC,q4,d8,iD,iE,b9,iF,iG,q5,iH,q6,iI,iJ,iK,q7,q8 int32
var q9,ra,d9,rb,ea,eb,ec,iL,iM,iN,ed,iO,ee,iP,rc,rd int32
var re,a7,rf,iQ,rg,rh,iR,ef,ri,ca,rj,rk,rl,rm,iS,rn int32
var iT,iU,aa,ro,T,aU,iV,rp,iW,iX,iY,cb,iZ,i0,rq,i1 int32
var rr,i2,i3,i4,rs,rt,eg,ru,eh,ei,ej,i5,i6,i7,ek,i8 int32
var el,em,rv,i9,en,ja,cc,cd,jb,rw,rx,jc,eo,jd,ep,bv int32
var ry,eq,rz,je,jf,jg,rA,er,jh,rB,ce,rC,rD,rE,cf,rF int32
var ji,rG,rH,rI,jj,jk,jl,rJ,jm,jn,ap,cg,rK,rL,E,jo int32
var jp,rM,aF,jq,rN,jr,js,jt,ch,ju,jv,rO,jw,rP,jx,jy int32
var jz,rQ,rR,es,rS,et,eu,ev,jA,jB,jC,ew,jD,ex,rT,ab int32
var rU,ci,jE,rV,jF,jG,cj,jH,jI,rW,jJ,rX,jK,jL,jM,rY int32
var rZ,r0,jN,r1,r2,a8,r3,r4,r5,ac,r6,r7,r8,jO,r9,ck int32
var jP,sa,jQ,jR,cl,jS,jT,sb,jU,sc,jV,jW,jX,sd,se,sf int32
var jY,j,sg,sh,aq,ey,si,jZ,ez,j0,cm,cn,j1,sj,sk,j2 int32
var eA,j3,eB,a9,sl,sm,co,sn,j4,so,sp,eC,sq,cp,sr,ss int32
var st,j5,su,sv,sw,sx,sy,sz,sA,j6,sB,sC,sD,j7,eD,sE int32
var j8,j9,ka,sF,kb,kc,ar,cq,sG,sH,bw,kd,ke,sI,kf,sJ int32
var sK,sL,ba,sM,sN,sO,eE,sP,sQ,sR,kg,sS,k,cr,kh,sT int32
var ki,kj,cs,kk,kl,sU,km,sV,kn,ko,kp,sW,sX,sY,as,eF int32
var sZ,kq,eG,kr,ct,cu,ks,s0,s1,kt,eH,ku,eI,bb,s2,s3 int32
var cv,s4,kv,s5,s6,eJ,s7,cw,s8,s9,ta,kw,tb,tc,td,te int32
var tf,tg,th,kx,ti,tj,tk,ky,tl,kz,tm,kA,kB,F,tn,C int32
var to,eK,tp,kC,eL,kD,cx,cy,kE,tq,tr,kF,eM,kG,eN,bx int32
var ts,eO,tt,kH,kI,kJ,tu,eP,kK,tv,cz,tw,aV,kL,tx,kM int32
var kN,kO,cA,kP,kQ,ty,kR,tz,kS,kT,kU,tA,tB,eQ,tC,eR int32
var eS,eT,kV,kW,kX,eU,kY,eV,tD,tE,cB,tF,kZ,tG,tH,tI int32
var tJ,tK,q,tL,cC,k0,tM,k1,k2,cD,k3,k4,tN,k5,tO,k6 int32
var k7,k8,tP,tQ,tR,at,eW,tS,k9,eX,la,cE,cF,lb,tT,tU int32
var lc,eY,ld,eZ,bc,tV,tW,cG,tX,le,tY,tZ,e0,t0,cH,t1 int32
var t2,t3,lf,t4,t5,t6,t7,t8,t9,ua,lg,ub,uc,ud,lh,ue int32
var li,uf,lj,lk,ad,ug,aG,e1,uh,ll,e2,lm,cI,cJ,ln,ui int32
var uj,lo,e3,lp,e4,by,uk,e5,ul,lq,lr,ls,um,e6,lt,un int32
var cK,uo,up,uq,r,ur,cL,lu,us,lv,lw,cM,lx,ly,ut,lz int32
var uu,lA,lB,lC,uv,uw,ux,au,e7,uy,lD,e8,lE,cN,cO,lF int32
var uz,uA,lG,e9,lH,fa,bd,uB,uC,cP,uD,lI,uE,uF,fb,uG int32
var cQ,uH,uI,uJ,lJ,uK,uL,uM,uN,uO,uP,uQ,lK,uR,uS,uT int32
var lL,uU,lM,uV,lN,lO,ak,uW,G,aW,lP,uX,fc,lQ,lR,cR int32
var lS,lT,uY,lU,uZ,lV,lW,lX,u0,u1,fd,u2,fe,ff,fg,lY int32
var lZ,l2,fh,l3,fi,l4,u3,fj,u4,l5,fk,l6,cS,cT,l7,u5 int32
var u6,l8,fl,l9,fm,be,u7,u8,cU,u9,va,vb,vc,vd,bf,ve int32
var ma,vf,vg,fn,vh,cV,vi,vj,vk,vl,cW,vm,mb,vn,vo,vp int32
var vq,vr,mc,e,d,vs,vt,md,me,w,vu,U,aX,mf,vv,mg int32
var mh,mi,cX,mj,mk,vw,ml,vx,mm,mn,mo,vy,vz,fo,vA,fp int32
var fq,fr,mp,mq,mr,fs,ms,ft,fu,vB,mt,fv,mu,cY,cZ,mv int32
var vC,vD,mw,fw,mx,fx,bz,vE,fy,vF,vG,my,vH,vI,bg,vJ int32
var vK,mz,vL,mA,vM,bA,vN,vO,vP,vQ,mB,mC,mD,vR,mE,mF int32
var H,c0,vS,vT,I,mG,mH,vU,aH,mI,vV,mJ,mK,mL,c1,mM int32
var mN,vW,mO,vX,mP,mQ,mR,vY,vZ,fz,v0,fA,fB,fC,mS,mT int32
var mU,fD,mV,fE,v1,ae,v2,c2,mW,v3,mX,mY,c3,mZ,m0,v4 int32
var m1,v5,m2,m3,m4,v6,v7,v8,m5,v9,wa,bh,wb,wc,wd,af int32
var we,wf,wg,m6,wh,c4,m7,wi,m8,m9,c5,na,nb,wj,nc,wk int32
var nd,ne,nf,wl,wm,wn,ng,t,wo,nh,wp,bB,wq,wr,fF,ws int32
var ni,fG,nj,c6,c7,nk,wt,wu,nl,fH,nm,fI,bi,wv,ww,c8 int32
var wx,wy,wz,wA,wB,wC,nn,fJ,wD,no,np,nq,wE,nr,ns,J int32
var c9,wF,wG,bC,nt,nu,wH,nv,wI,wJ,wK,bj,wL,wM,wN,fK int32
var wO,wP,wQ,nw,wR,u,da,nx,wS,ny,nz,db,nA,nB,wT,nC int32
var wU,nD,nE,nF,wV,wW,nG,wX,bD,wY,wZ,fL,w0,nH,fM,nI int32
var dc,dd,nJ,w1,w2,nK,fN,nL,fO,bk,w3,w4,de,w5,w6,w7 int32
var w8,w9,xa,nM,xb,nN,l,n,av int32
var xc,fP,df,nO,fQ,V,nP,xd,xe,W,fR,al,nQ,xf,xg,xh int64
var am,fS,ag,nR,xi,xj,xk,nS,xl,xm,fT,xn,aI,aJ,fU,z int64
var nT,xo,xp,xq,xr,nU,xs,xt,fV,xu,aK,K,nV,fW,X,nW int64
var xv,xw,Y,fX,L,nX,xx,xy,N,aw,xz,nY,nZ,xA,xB,fY int64
var xC,xD,fZ,f0,f1,ax,ay,xE,n0,n1,xF,xG,f2,xH,xI,f3 int64
var aL,bl,f4,A,n2,xJ,xK,n3,xL,xM,f5,xN,xO,f6,aM,O int64
var f7,ah,n4,xP,xQ,n5,xR,xS,f8,xT,xU,f9,aN,aO,ga,an int64
var n6,xV,xW,ao,f,gb,P,n7,xX,xY,xZ,Q,az,x0,n8,x1 int64
var n9,x2,x3,gc,x4,gd,ge,aA,aB,x5,oa,x6,ob,x7,x8,gf int64
var x9,aP,bm,o int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=oo,py,p5,qx,qR,rH,sv,tc,tH,t5,uL,vo,vP,wz,w7,xl
_,_,_,_,_,_,_=xs,xA,xF,xL,xR,x2,x7
ai=0
oc=m.G0
b=oc-32
m.G0=b
*_i64(a,uint32(b)+8)=0
dg= *_i32(a,uint32(l0)+28)
if uint32(dg-4)<=4294967292{goto bF
}
gh=l0+48
dh=9
oe=int32(*_u8(a,uint32(l0)+56))
if oe==10{goto bG
}
aj=gh
bH:og=int32(*_u8(a,uint32(aj)+8))
if og!=7{goto bI
}
if dg==1{g=ai
goto A
}
di=l0- -64
oh=int32(*_u8(a,uint32(l0)+72))
if oh==4{goto bJ
}
gi=2
oi=Fn11526(m,di,b+8,gi)
a=m.M
oj=m.ExcPending
if oj!=0{goto a
}
if oi!=0{goto aj
}
bE=di
bF=gi
bG=dh
bH=0
L:Fn11503(m,bG,bF,0,bH,bE)
a=m.M
on=m.ExcPending
if on!=0{goto a
}
av=b
k:m.G0=av+32
return
A:fP= *_i64(a,uint32(b)+8)
oo=base.B2i32(fP&256==0)
if fP&256==0{goto M
}
bn= *_i32(a,uint32(aj))
op= *_i32(a,uint32(bn))
if uint32(op)<2{goto M
}
oq=Fn13279(m,bn)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
*_i32(a,uint32(aj)+8)=775
*_i32(a,uint32(aj))=oq
os=int32(*_u8(a,uint32(bn)+4))
if os&64!=0{goto M
}
ot= *_i32(a,uint32(bn))
*_i32(a,uint32(bn))=ot-1
M:df=int64(*_u8(a,uint32(b)+8))
*_i64(a,uint32(b)+8)=df
if 7<=uint64(df){goto bK
}
if uint64(df)<=6{goto bL
}
bM:ov= *_i32(a,uint32(l0)+28)
if 2<uint32(ov){goto ak
}
Fn11511(m,3,8918752,0)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
av=b
goto k
bF:gg=1
Fn11502(m,gg,3)
a=m.M
od=m.ExcPending
if od==0{bE=ai
bF=ai
bG=gg
bH=0
goto L
}
a:return
bG:of= *_i32(a,uint32(gh))
aj=of+8
goto bH
bI:bE=aj
bF=1
bG=dh
bH=6
goto L
aj:if dg!=3{g=ai
goto A
}
dj=l0+80
ok=int32(*_u8(a,uint32(l0)+88))
if ok==6{goto bN
}
gj=3
gk=Fn11520(m,dj,gj)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
if gk!=0{g=gk
goto A
}
bE=dj
bF=gj
bG=dh
bH=4
goto L
bJ:xc= *_i64(a,uint32(di))
*_i64(a,uint32(b)+8)=xc
goto aj
bN:ol= *_i32(a,uint32(dj))
g=ol
goto A
bK:Fn11511(m,2,8918793,0)
a=m.M
ou=m.ExcPending
if ou!=0{goto a
}
av=b
goto k
ak:if g==0{goto B
}
bI= *_i32(a,uint32(g)+16)
if bI==0{goto B
}
gl=int32(*_u8(a,uint32(g)+20))
ox= *_i32(a,uint32(int32(uint32(gl)>>3)&28)+uint32(_consts[21]))
if int32(uint32(ox)>>(uint(gl)%32))&1==0{goto C
}
if bI==1{goto B
}
if bI!=2{goto bO
}
gt=1
bP:gu=int32(*_u8(a,uint32(gt+(g+20))))
oA= *_i32(a,uint32(int32(uint32(gu)>>3)&28)+uint32(_consts[22]))
if int32(uint32(oA)>>(uint(gu)%32))&1==0{goto C
}
B:oB= *(*int32)(unsafe.Add(a,_consts[23]))
oC=int32(*_u8(a,uint32(oB)+27))
if oC&2!=0{goto bQ
}
c=Fn12041(m)
a=m.M
oI=m.ExcPending
if oI!=0{goto a
}
if fP&256==0{goto bR
}
p= *_i32(a,uint32(aj))
nO= *_i64(a,uint32(b)+8)
if 6<uint64(nO){goto al
}
switch base.I32_wrap_i64(nO)-1{case 0:goto al
case 1:goto bS
case 2:goto bT
case 3:goto bU
case 4:goto bV
case 5:goto bW
default:}
fR=0
o5=int32(*_u8(a,uint32(p)+8))
if o5&4!=0{l=l1
o=fR
n=b
goto c
}
gV= *_i32(a,uint32(p)+20)
if gV==0{l=l1
o=fR
n=b
goto c
}
gW= *_i32(a,uint32(p)+16)
al=fR
v=gW
bX:o6=int32(*_u8(a,uint32(v)+8))
if o6==0{am=al
goto l
}
D= *_i32(a,uint32(v)+24)
if D==0{am=al
goto l
}
aR= *_i32(a,uint32(D)+16)
if aR==0{am=al
goto l
}
gX=int32(*_u8(a,uint32(D)+20))
o7= *_i32(a,uint32(int32(uint32(gX)>>3)&28)+uint32(_consts[21]))
if int32(uint32(o7)>>(uint(gX)%32))&1==0{am=al
goto l
}
dv=D+20
if aR==1{goto am
}
if aR!=2{goto bY
}
g4=1
bZ:g5=int32(*_u8(a,uint32(g4+dv)))
pa= *_i32(a,uint32(int32(uint32(g5)>>3)&28)+uint32(_consts[22]))
if int32(uint32(pa)>>(uint(g5)%32))&1==0{am=al
goto l
}
am:pb= *(*int32)(unsafe.Add(a,_consts[24]))
dw= *_i32(a,uint32(pb)+88)
if D==dw{goto an
}
pc= *_i32(a,uint32(dw)+16)
if pc==aR{goto b0
}
b1:dC= *_i32(a,uint32(c)+16)
pd= *_i32(a,uint32(c)+12)
nQ= *_i64(a,uint32(D)+8)
ha= *_i32(a,uint32(dC+(pd|base.I32_wrap_i64(nQ))<<2))
if ha== -1{goto b2
}
dD=ha+dC
hb= *_i32(a,uint32(dD)+24)
if hb==D{dF=dD
goto ao
}
bP=dD
bQ=hb
b3:xf= *_i64(a,uint32(bP)+16)
if xf!=nQ{goto N
}
if bQ==0{goto N
}
hc= *_i32(a,uint32(bQ)+16)
pe= *_i32(a,uint32(D)+16)
if hc!=pe{goto N
}
pf=Fn37983(m,bQ+20,D+20,hc)
a=m.M
if pf==0{dF=bP
goto ao
}
N:hd= *_i32(a,uint32(bP)+12)
if hd== -1{goto b4
}
dE=hd+dC
he= *_i32(a,uint32(dE)+24)
if he!=D{bP=dE
bQ=he
goto b3
}
dF=dE
ao:aZ=dF
ap:if aZ!=0{goto b5
}
pu=int32(*_u8(a,uint32(v)+8))
if pu==10{goto b6
}
bp=Fn11437(m)
a=m.M
pw=m.ExcPending
if pw!=0{goto a
}
*_i64(a,uint32(bp))=111669149698
xh= *_i64(a,uint32(v))
px= *_i32(a,uint32(v)+8)
*_i32(a,uint32(bp)+24)=0
*_i32(a,uint32(bp)+16)=px
*_i64(a,uint32(bp)+8)=xh
*_i32(a,uint32(v)+8)=778
*_i32(a,uint32(v))=bp
b7:py=Fn13285(m,c,D,v)
a=m.M
pz=m.ExcPending
if pz!=0{goto a
}
b8:am=al+1
l:hi=v+32
if hi!=gW+gV<<5{al=am
v=hi
goto bX
}
l=l1
o=am
n=b
c: *_i32(a,uint32(l)+8)=4
*_i64(a,uint32(l))=o
av=n
goto k
bL:if int64(1)<<(uint(df)%64)&67!=0{goto ak
}
goto bM
bT:np= *_i32(a,uint32(p)+20)
if np==0{goto b9
}
nq=g+20
wE= *_i32(a,uint32(p)+16)
nr=ai
aB=0
ns=np
J=wE
c9=ai
ca:wF=int32(*_u8(a,uint32(p)+8))
if wF&4!=0{goto cb
}
wG= *_i32(a,uint32(J)+24)
x5= *_i64(a,uint32(J)+16)
bC=wG
oa=x5
nt=c9
nu=J+32
cc:wH=int32(*_u8(a,uint32(J)+8))
if wH==0{bm=aB
goto D
}
if bC!=0{goto cd
}
bj=Fn13647(m,oa)
a=m.M
wL=m.ExcPending
if wL!=0{goto a
}
wM= *_i32(a,uint32(g)+16)
wN= *_i32(a,uint32(bj)+16)
fK=Fn13786(m,nq,wM,9155648,1,bj+20,wN)
a=m.M
wO=m.ExcPending
if wO!=0{goto a
}
wP=int32(*_u8(a,uint32(bj)+4))
if wP&64!=0{u=fK
goto O
}
wQ= *_i32(a,uint32(bj))
nw=wQ-1
*_i32(a,uint32(bj))=nw
if nw!=0{u=fK
goto O
}
Fn11415(m,bj)
a=m.M
wR=m.ExcPending
if wR!=0{goto a
}
u=fK
O:da= *_i32(a,uint32(u)+16)
if da==0{aP=aB
goto u
}
nx=int32(*_u8(a,uint32(u)+20))
wS= *_i32(a,uint32(int32(uint32(nx)>>3)&28)+uint32(_consts[21]))
if int32(uint32(wS)>>(uint(nx)%32))&1==0{aP=aB
goto u
}
if da==1{goto aq
}
if da!=2{goto ce
}
nE=1
cf:nF=int32(*_u8(a,uint32(nE+(u+20))))
wV= *_i32(a,uint32(int32(uint32(nF)>>3)&28)+uint32(_consts[22]))
if int32(uint32(wV)>>(uint(nF)%32))&1==0{aP=aB
goto u
}
aq:wW=int32(*_u8(a,uint32(J)+8))
if wW==10{goto cg
}
bD=Fn11437(m)
a=m.M
wY=m.ExcPending
if wY!=0{goto a
}
*_i64(a,uint32(bD))=111669149698
x6= *_i64(a,uint32(J))
wZ= *_i32(a,uint32(J)+8)
*_i32(a,uint32(bD)+24)=0
*_i32(a,uint32(bD)+16)=wZ
*_i64(a,uint32(bD)+8)=x6
*_i32(a,uint32(J)+8)=778
*_i32(a,uint32(J))=bD
ch:ob= *_i64(a,uint32(u)+8)
if ob==0{goto ci
}
gf=ob
cj:fL= *_i32(a,uint32(c)+16)
w0= *_i32(a,uint32(c)+12)
nH= *_i32(a,uint32(fL+(w0|base.I32_wrap_i64(gf))<<2))
if nH== -1{goto ck
}
fM=nH+fL
nI= *_i32(a,uint32(fM)+24)
if nI==u{fO=fM
goto ar
}
dc=fM
dd=nI
cl:x9= *_i64(a,uint32(dc)+16)
if x9!=gf{goto P
}
if dd==0{goto P
}
nJ= *_i32(a,uint32(dd)+16)
w1= *_i32(a,uint32(u)+16)
if nJ!=w1{goto P
}
w2=Fn37983(m,dd+20,u+20,nJ)
a=m.M
if w2==0{fO=dc
goto ar
}
P:nK= *_i32(a,uint32(dc)+12)
if nK== -1{goto cm
}
fN=nK+fL
nL= *_i32(a,uint32(fN)+24)
if nL!=u{dc=fN
dd=nL
goto cl
}
fO=fN
ar:bk=fO
as:if bk!=0{goto cn
}
w7=Fn13285(m,c,u,J)
a=m.M
w8=m.ExcPending
if w8!=0{goto a
}
co:aP=aB+1
u:w9=int32(*_u8(a,uint32(u)+4))
if w9&64!=0{bm=aP
goto D
}
xa= *_i32(a,uint32(u))
nM=xa-1
*_i32(a,uint32(u))=nM
if nM!=0{bm=aP
goto D
}
Fn11415(m,u)
a=m.M
xb=m.ExcPending
if xb!=0{goto a
}
bm=aP
D:nN=ns-1
if nN!=0{nr=bC
aB=bm
ns=nN
J=nu
c9=nt
goto ca
}
l=l1
o=bm
n=b
goto c
bU:mC= *_i32(a,uint32(p)+20)
if mC==0{goto cp
}
mD=g+20
vR= *_i32(a,uint32(p)+16)
mE=0
az=0
mF=mC
H=vR
c0=ai
cq:vS=int32(*_u8(a,uint32(p)+8))
if vS&4!=0{goto cr
}
vT= *_i32(a,uint32(H)+24)
x0= *_i64(a,uint32(H)+16)
I=vT
n8=x0
mG=c0
mH=H+32
cs:vU=int32(*_u8(a,uint32(H)+8))
if vU==0{aA=az
goto o
}
if I!=0{goto ct
}
bh=Fn13647(m,n8)
a=m.M
wb=m.ExcPending
if wb!=0{goto a
}
wc= *_i32(a,uint32(g)+16)
wd= *_i32(a,uint32(bh)+16)
af=Fn13786(m,mD,wc,9155648,1,bh+20,wd)
a=m.M
we=m.ExcPending
if we!=0{goto a
}
wf=int32(*_u8(a,uint32(bh)+4))
if wf&64!=0{goto at
}
wg= *_i32(a,uint32(bh))
m6=wg-1
*_i32(a,uint32(bh))=m6
if m6!=0{goto at
}
Fn11415(m,bh)
a=m.M
wh=m.ExcPending
if wh!=0{goto a
}
at:c4= *_i32(a,uint32(af)+16)
if c4==0{goto E
}
m7=int32(*_u8(a,uint32(af)+20))
wi= *_i32(a,uint32(int32(uint32(m7)>>3)&28)+uint32(_consts[21]))
if int32(uint32(wi)>>(uint(m7)%32))&1==0{goto E
}
if c4==1{t=af
goto m
}
if c4!=2{goto cu
}
ne=1
cv:nf=int32(*_u8(a,uint32(ne+(af+20))))
wl= *_i32(a,uint32(int32(uint32(nf)>>3)&28)+uint32(_consts[22]))
if int32(uint32(wl)>>(uint(nf)%32))&1!=0{t=af
goto m
}
E:wm=int32(*_u8(a,uint32(af)+4))
if wm&64!=0{aA=az
goto o
}
wn= *_i32(a,uint32(af))
ng=wn-1
*_i32(a,uint32(af))=ng
if ng==0{fJ=af
ge=az
goto Q
}
aA=az
o:no=mF-1
if no!=0{mE=I
az=aA
mF=no
H=mH
c0=mG
goto cq
}
l=l1
o=aA
n=b
goto c
al:gb=0
vt=int32(*_u8(a,uint32(p)+8))
if vt&4!=0{l=l1
o=gb
n=b
goto c
}
md= *_i32(a,uint32(p)+20)
if md==0{l=l1
o=gb
n=b
goto c
}
me= *_i32(a,uint32(p)+16)
w=me
P=gb
cw:vu=int32(*_u8(a,uint32(w)+8))
if vu==0{Q=P
goto d
}
U= *_i32(a,uint32(w)+24)
if U==0{Q=P
goto d
}
aX= *_i32(a,uint32(U)+16)
if aX==0{Q=P
goto d
}
mf=int32(*_u8(a,uint32(U)+20))
vv= *_i32(a,uint32(int32(uint32(mf)>>3)&28)+uint32(_consts[21]))
if int32(uint32(vv)>>(uint(mf)%32))&1==0{Q=P
goto d
}
mg=U+20
if aX==1{goto au
}
if aX!=2{goto cx
}
mn=1
cy:mo=int32(*_u8(a,uint32(mn+mg)))
vy= *_i32(a,uint32(int32(uint32(mo)>>3)&28)+uint32(_consts[22]))
if int32(uint32(vy)>>(uint(mo)%32))&1==0{Q=P
goto d
}
au:vz= *(*int32)(unsafe.Add(a,_consts[24]))
fo= *_i32(a,uint32(vz)+88)
if U==fo{Q=P
goto d
}
vA= *_i32(a,uint32(fo)+16)
if vA==aX{goto cz
}
cA:fu= *_i32(a,uint32(c)+16)
vB= *_i32(a,uint32(c)+12)
n7= *_i64(a,uint32(U)+8)
mt= *_i32(a,uint32(fu+(vB|base.I32_wrap_i64(n7))<<2))
if mt== -1{goto cB
}
fv=mt+fu
mu= *_i32(a,uint32(fv)+24)
if mu==U{fx=fv
goto av
}
cY=fv
cZ=mu
cC:xX= *_i64(a,uint32(cY)+16)
if xX!=n7{goto R
}
if cZ==0{goto R
}
mv= *_i32(a,uint32(cZ)+16)
vC= *_i32(a,uint32(U)+16)
if mv!=vC{goto R
}
vD=Fn37983(m,cZ+20,U+20,mv)
a=m.M
if vD==0{fx=cY
goto av
}
R:mw= *_i32(a,uint32(cY)+12)
if mw== -1{goto cD
}
fw=mw+fu
mx= *_i32(a,uint32(fw)+24)
if mx!=U{cY=fw
cZ=mx
goto cC
}
fx=fw
av:bz=fx
aw:if bz!=0{goto cE
}
vL=int32(*_u8(a,uint32(w)+8))
if vL==10{goto cF
}
bA=Fn11437(m)
a=m.M
vN=m.ExcPending
if vN!=0{goto a
}
*_i64(a,uint32(bA))=111669149698
xZ= *_i64(a,uint32(w))
vO= *_i32(a,uint32(w)+8)
*_i32(a,uint32(bA)+24)=0
*_i32(a,uint32(bA)+16)=vO
*_i64(a,uint32(bA)+8)=xZ
*_i32(a,uint32(w)+8)=778
*_i32(a,uint32(w))=bA
cG:vP=Fn13285(m,c,U,w)
a=m.M
vQ=m.ExcPending
if vQ!=0{goto a
}
cH:Q=P+1
d:mB=w+32
if mB!=me+md<<5{w=mB
P=Q
goto cw
}
l=l1
o=Q
n=b
goto c
bR:i= *_i32(a,uint32(aj))
qX= *_i32(a,uint32(aj)+4)
iq= *_i32(a,uint32(aj)+8)
*_i32(a,uint32(b)+24)=iq
*_i32(a,uint32(b)+20)=qX
*_i32(a,uint32(b)+16)=i
if iq&65280!=0{goto cI
}
cJ:nV= *_i64(a,uint32(b)+8)
if 6<uint64(nV){goto ax
}
switch base.I32_wrap_i64(nV)-1{case 0:goto ax
case 1:goto cK
case 2:goto cL
case 3:goto cM
case 4:goto cN
case 5:goto cO
default:}
ga=0
uV=int32(*_u8(a,uint32(i)+8))
if uV&4!=0{e=l1
f=ga
d=b
goto b
}
lN= *_i32(a,uint32(i)+20)
if lN==0{e=l1
f=ga
d=b
goto b
}
lO= *_i32(a,uint32(i)+16)
an=ga
ak=lO
cP:uW=int32(*_u8(a,uint32(ak)+8))
if uW==0{ao=an
goto j
}
G= *_i32(a,uint32(ak)+24)
if G==0{ao=an
goto j
}
aW= *_i32(a,uint32(G)+16)
if aW==0{ao=an
goto j
}
lP=int32(*_u8(a,uint32(G)+20))
uX= *_i32(a,uint32(int32(uint32(lP)>>3)&28)+uint32(_consts[21]))
if int32(uint32(uX)>>(uint(lP)%32))&1==0{ao=an
goto j
}
fc=G+20
if aW==1{goto ay
}
if aW!=2{goto cQ
}
lW=1
cR:lX=int32(*_u8(a,uint32(lW+fc)))
u0= *_i32(a,uint32(int32(uint32(lX)>>3)&28)+uint32(_consts[22]))
if int32(uint32(u0)>>(uint(lX)%32))&1==0{ao=an
goto j
}
ay:u1= *(*int32)(unsafe.Add(a,_consts[24]))
fd= *_i32(a,uint32(u1)+88)
if fd!=G{goto cS
}
cT:l4=0
Fn13876(m,l4,8574013,l4)
a=m.M
u3=m.ExcPending
if u3!=0{goto a
}
e=l1
f= -1
d=b
b:Fn13803(m,d+16)
a=m.M
vs=m.ExcPending
if vs!=0{goto a
}
l=e
o=f
n=d
goto c
C:Fn11511(m,3,8665455,0)
a=m.M
qW=m.ExcPending
if qW!=0{goto a
}
av=b
goto k
bO:gm=1
gn=bI-gm
bJ=0
cU:gp=bJ+g
gq=int32(*_u8(a,uint32(gp+21)))
oy= *_i32(a,uint32(int32(uint32(gq)>>3)&28)+uint32(_consts[22]))
if int32(uint32(oy)>>(uint(gq)%32))&1==0{goto C
}
gr=int32(*_u8(a,uint32(gp+22)))
oz= *_i32(a,uint32(int32(uint32(gr)>>3)&28)+uint32(_consts[22]))
if int32(uint32(oz)>>(uint(gr)%32))&1==0{goto C
}
gs=bJ+2
if gn&-2!=gs{bJ=gs
goto cU
}
if gn&gm==0{goto B
}
gt=bJ+3
goto bP
bQ:aQ=Fn12010(m)
a=m.M
oD=m.ExcPending
if oD!=0{goto a
}
oE= *_i32(a,uint32(aQ)+16)
*_i32(a,uint32(b)+4)=aQ+20
*_i32(a,uint32(b))=oE
Fn13876(m,0,8409371,b)
a=m.M
oF=m.ExcPending
if oF!=0{goto a
}
gv= *_i32(a,uint32(aQ)+4)
if gv&64!=0{av=b
goto k
}
oG= *_i32(a,uint32(aQ))
gw=oG-1
*_i32(a,uint32(aQ))=gw
if gw!=0{av=b
goto k
}
if gv&128!=0{goto cV
}
Fn11415(m,aQ)
a=m.M
oH=m.ExcPending
if oH!=0{goto a
}
av=b
goto k
cV:Fn38023(m,aQ)
a=m.M
av=b
goto k
bS:fU=0
qa=int32(*_u8(a,uint32(p)+8))
if qa&4!=0{l=l1
o=fU
n=b
goto c
}
hK= *_i32(a,uint32(p)+20)
if hK==0{l=l1
o=fU
n=b
goto c
}
hL= *_i32(a,uint32(p)+16)
h=hL
z=fU
cW:qb=int32(*_u8(a,uint32(h)+8))
if qb==0{K=z
goto e
}
B= *_i32(a,uint32(h)+24)
if B==0{K=z
goto e
}
qc= *_i32(a,uint32(B)+16)
if qc==0{K=z
goto e
}
dP= *_i32(a,uint32(c)+16)
qd= *_i32(a,uint32(c)+12)
nT= *_i64(a,uint32(B)+8)
hM= *_i32(a,uint32(dP+(qd|base.I32_wrap_i64(nT))<<2))
if hM== -1{goto cX
}
dQ=hM+dP
hN= *_i32(a,uint32(dQ)+24)
if hN==B{dS=dQ
goto az
}
bY=dQ
bZ=hN
cY:xo= *_i64(a,uint32(bY)+16)
if xo!=nT{goto S
}
if bZ==0{goto S
}
hO= *_i32(a,uint32(bZ)+16)
qe= *_i32(a,uint32(B)+16)
if hO!=qe{goto S
}
qf=Fn37983(m,bZ+20,B+20,hO)
a=m.M
if qf==0{dS=bY
goto az
}
S:hP= *_i32(a,uint32(bY)+12)
if hP== -1{goto cZ
}
dR=hP+dP
hQ= *_i32(a,uint32(dR)+24)
if hQ!=B{bY=dR
bZ=hQ
goto cY
}
dS=dR
az:bs=dS
aA:if bs!=0{goto c0
}
aS= *_i32(a,uint32(B)+16)
if aS==0{K=z
goto e
}
hT=int32(*_u8(a,uint32(B)+20))
qn= *_i32(a,uint32(int32(uint32(hT)>>3)&28)+uint32(_consts[21]))
if int32(uint32(qn)>>(uint(hT)%32))&1==0{K=z
goto e
}
hU=B+20
if aS==1{goto aB
}
if aS!=2{goto c1
}
h1=1
c2:h2=int32(*_u8(a,uint32(h1+hU)))
qq= *_i32(a,uint32(int32(uint32(h2)>>3)&28)+uint32(_consts[22]))
if int32(uint32(qq)>>(uint(h2)%32))&1==0{K=z
goto e
}
aB:qr= *(*int32)(unsafe.Add(a,_consts[24]))
dU= *_i32(a,uint32(qr)+88)
if B==dU{goto F
}
qs= *_i32(a,uint32(dU)+16)
if qs==aS{goto c3
}
c4:qt=int32(*_u8(a,uint32(h)+8))
if qt==10{goto c5
}
bt=Fn11437(m)
a=m.M
qv=m.ExcPending
if qv!=0{goto a
}
*_i64(a,uint32(bt))=111669149698
xq= *_i64(a,uint32(h))
qw= *_i32(a,uint32(h)+8)
*_i32(a,uint32(bt)+24)=0
*_i32(a,uint32(bt)+16)=qw
*_i64(a,uint32(bt)+8)=xq
*_i32(a,uint32(h)+8)=778
*_i32(a,uint32(h))=bt
c6:qx=Fn13285(m,c,B,h)
a=m.M
qy=m.ExcPending
if qy!=0{goto a
}
c7:K=z+1
e:ip=h+32
if ip!=hL+hK<<5{h=ip
z=K
goto cW
}
l=l1
o=K
n=b
goto c
bV:fS=0
pB=int32(*_u8(a,uint32(p)+8))
if pB&4!=0{l=l1
o=fS
n=b
goto c
}
hk= *_i32(a,uint32(p)+20)
if hk==0{l=l1
o=fS
n=b
goto c
}
hl= *_i32(a,uint32(p)+16)
s=hl
ag=fS
c8:pC=int32(*_u8(a,uint32(s)+8))
if pC==0{aJ=ag
goto q
}
aD= *_i32(a,uint32(s)+24)
if aD==0{aJ=ag
goto q
}
dG= *_i32(a,uint32(c)+16)
pD= *_i32(a,uint32(c)+12)
nR= *_i64(a,uint32(aD)+8)
hm= *_i32(a,uint32(dG+(pD|base.I32_wrap_i64(nR))<<2))
if hm== -1{goto c9
}
dH=hm+dG
hn= *_i32(a,uint32(dH)+24)
if hn==aD{dJ=dH
goto aC
}
bR=dH
bS=hn
da:xi= *_i64(a,uint32(bR)+16)
if xi!=nR{goto T
}
if bS==0{goto T
}
ho= *_i32(a,uint32(bS)+16)
pE= *_i32(a,uint32(aD)+16)
if ho!=pE{goto T
}
pF=Fn37983(m,bS+20,aD+20,ho)
a=m.M
if pF==0{dJ=bR
goto aC
}
T:hp= *_i32(a,uint32(bR)+12)
if hp== -1{goto db
}
dI=hp+dG
hq= *_i32(a,uint32(dI)+24)
if hq!=aD{bR=dI
bS=hq
goto da
}
dJ=dI
aC:bq=dJ
aD:if bq==0{aJ=ag
goto q
}
pG=int32(*_u8(a,uint32(bq)+8))
if pG!=12{goto aE
}
dK= *_i32(a,uint32(bq))
pH=int32(*_u8(a,uint32(dK)+8))
if pH!=0{goto aE
}
pI=int32(*_u8(a,uint32(s)+8))
if pI==10{goto dc
}
a2=Fn11437(m)
a=m.M
pL=m.ExcPending
if pL!=0{goto a
}
*_i64(a,uint32(a2))=111669149698
xj= *_i64(a,uint32(s))
pM= *_i32(a,uint32(s)+8)
*_i32(a,uint32(a2)+24)=0
*_i32(a,uint32(a2)+16)=pM
*_i64(a,uint32(a2)+8)=xj
*_i32(a,uint32(s)+8)=778
*_i32(a,uint32(s))=a2
hs=a2
dd: *_i32(a,uint32(dK)+8)=778
*_i32(a,uint32(dK))=hs
aJ=ag+1
q:hJ=s+32
if hJ!=hl+hk<<5{s=hJ
ag=aJ
goto c8
}
l=l1
o=aJ
n=b
goto c
bW:fQ=0
oJ=int32(*_u8(a,uint32(p)+8))
if oJ&4!=0{l=l1
o=fQ
n=b
goto c
}
gx= *_i32(a,uint32(p)+20)
if gx==0{l=l1
o=fQ
n=b
goto c
}
gy= *_i32(a,uint32(p)+16)
Z=gy
V=fQ
de:oK=int32(*_u8(a,uint32(Z)+8))
if oK==0{W=V
goto i
}
R= *_i32(a,uint32(Z)+24)
if R==0{W=V
goto i
}
dk= *_i32(a,uint32(c)+16)
oL= *_i32(a,uint32(c)+12)
nP= *_i64(a,uint32(R)+8)
gz= *_i32(a,uint32(dk+(oL|base.I32_wrap_i64(nP))<<2))
if gz== -1{goto df
}
dl=gz+dk
gA= *_i32(a,uint32(dl)+24)
if gA==R{dn=dl
goto aF
}
bK=dl
bL=gA
dg:xd= *_i64(a,uint32(bK)+16)
if xd!=nP{goto U
}
if bL==0{goto U
}
gB= *_i32(a,uint32(bL)+16)
oM= *_i32(a,uint32(R)+16)
if gB!=oM{goto U
}
oN=Fn37983(m,bL+20,R+20,gB)
a=m.M
if oN==0{dn=bK
goto aF
}
U:gC= *_i32(a,uint32(bK)+12)
if gC== -1{goto dh
}
dm=gC+dk
gD= *_i32(a,uint32(dm)+24)
if gD!=R{bK=dm
bL=gD
goto dg
}
dn=dm
aF:aY=dn
aG:if aY==0{W=V
goto i
}
oO=int32(*_u8(a,uint32(aY)+8))
if oO==12{goto di
}
bM=aY
dj:aC= *_i32(a,uint32(R)+16)
if aC==0{W=V
goto i
}
gF=int32(*_u8(a,uint32(R)+20))
oQ= *_i32(a,uint32(int32(uint32(gF)>>3)&28)+uint32(_consts[21]))
if int32(uint32(oQ)>>(uint(gF)%32))&1==0{W=V
goto i
}
do=R+20
if aC==1{goto aH
}
if aC!=2{goto dk
}
gM=1
dl:gN=int32(*_u8(a,uint32(gM+do)))
oT= *_i32(a,uint32(int32(uint32(gN)>>3)&28)+uint32(_consts[22]))
if int32(uint32(oT)>>(uint(gN)%32))&1==0{W=V
goto i
}
dm:if aC!=7{goto aH
}
oU= *_i32(a,uint32(do))
oV= *_i32(a,uint32(R+23))
if oU^1112493127|(oV^1397506370)==0{W=V
goto i
}
aH:oW= *(*int32)(unsafe.Add(a,_consts[24]))
dp= *_i32(a,uint32(oW)+88)
if R==dp{goto aI
}
oX= *_i32(a,uint32(dp)+16)
if oX==aC{goto dn
}
do:oY=int32(*_u8(a,uint32(Z)+8))
if oY==10{goto dp
}
bo=Fn11437(m)
a=m.M
o0=m.ExcPending
if o0!=0{goto a
}
*_i64(a,uint32(bo))=111669149698
xe= *_i64(a,uint32(Z))
o1= *_i32(a,uint32(Z)+8)
*_i32(a,uint32(bo)+24)=0
*_i32(a,uint32(bo)+16)=o1
*_i64(a,uint32(bo)+8)=xe
*_i32(a,uint32(Z)+8)=778
*_i32(a,uint32(Z))=bo
dq:Fn13803(m,bM)
a=m.M
o2=m.ExcPending
if o2!=0{goto a
}
o3= *_i32(a,uint32(Z))
*_i32(a,uint32(bM)+8)=778
*_i32(a,uint32(bM))=o3
W=V+1
i:gT=Z+32
if gT!=gy+gx<<5{Z=gT
V=W
goto de
}
l=l1
o=W
n=b
goto c
dr:gU=0
Fn13876(m,gU,8574013,gU)
a=m.M
o4=m.ExcPending
if o4!=0{goto a
}
l=l1
o= -1
n=b
goto c
aI:goto dr
df:aY=0
goto aG
dh:aY=0
goto aG
di:gE= *_i32(a,uint32(aY))
oP=int32(*_u8(a,uint32(gE)+8))
if oP==0{W=V
goto i
}
bM=gE
goto dj
dk:gG=1
gH=aC-gG
bN=0
ds:gI=bN+R
gJ=int32(*_u8(a,uint32(gI+21)))
oR= *_i32(a,uint32(int32(uint32(gJ)>>3)&28)+uint32(_consts[22]))
if int32(uint32(oR)>>(uint(gJ)%32))&1==0{W=V
goto i
}
gK=int32(*_u8(a,uint32(gI+22)))
oS= *_i32(a,uint32(int32(uint32(gK)>>3)&28)+uint32(_consts[22]))
if int32(uint32(oS)>>(uint(gK)%32))&1==0{W=V
goto i
}
gL=bN+2
if gH&-2!=gL{bN=gL
goto ds
}
if gH&gG==0{goto dm
}
gM=bN+3
goto dl
dn:dq=0
if aC==dq{du=dq
goto aJ
}
dr=do
ds=dp+20
gO=aC
dt:gP=int32(*_u8(a,uint32(dr)))
gQ=int32(*_u8(a,uint32(ds)))
if gP==gQ{goto du
}
du=gP-gQ
aJ:if du==0{goto aI
}
goto do
du:dt=1
gR=gO-dt
if gR!=0{dr=dr+dt
ds=ds+dt
gO=gR
goto dt
}
du=dq
goto aJ
dp:gS= *_i32(a,uint32(Z))
oZ= *_i32(a,uint32(gS))
*_i32(a,uint32(gS))=oZ+1
goto dq
dv:hj=0
Fn13876(m,hj,8574013,hj)
a=m.M
pA=m.ExcPending
if pA!=0{goto a
}
l=l1
o= -1
n=b
goto c
an:goto dv
bY:gY=1
gZ=aR-gY
bO=0
dw:g0=bO+D
g1=int32(*_u8(a,uint32(g0+21)))
o8= *_i32(a,uint32(int32(uint32(g1)>>3)&28)+uint32(_consts[22]))
if int32(uint32(o8)>>(uint(g1)%32))&1==0{am=al
goto l
}
g2=int32(*_u8(a,uint32(g0+22)))
o9= *_i32(a,uint32(int32(uint32(g2)>>3)&28)+uint32(_consts[22]))
if int32(uint32(o9)>>(uint(g2)%32))&1==0{am=al
goto l
}
g3=bO+2
if gZ&-2!=g3{bO=g3
goto dw
}
if gZ&gY==0{goto am
}
g4=bO+3
goto bZ
b0:dx=0
if aR==dx{dB=dx
goto aK
}
dy=dv
dz=dw+20
g6=aR
dx:g7=int32(*_u8(a,uint32(dy)))
g8=int32(*_u8(a,uint32(dz)))
if g7==g8{goto dy
}
dB=g7-g8
aK:if dB==0{goto an
}
goto b1
dy:dA=1
g9=g6-dA
if g9!=0{dy=dy+dA
dz=dz+dA
g6=g9
goto dx
}
dB=dx
goto aK
b2:aZ=0
goto ap
b4:aZ=0
goto ap
b5:pg=int32(*_u8(a,uint32(aZ)+8))
if pg==12{goto dz
}
a0=aZ
dA:pi= *_i32(a,uint32(D)+16)
if pi==7{goto dB
}
dC:pl=int32(*_u8(a,uint32(v)+8))
if pl==10{goto dD
}
a1=Fn11437(m)
a=m.M
po=m.ExcPending
if po!=0{goto a
}
*_i64(a,uint32(a1))=111669149698
xg= *_i64(a,uint32(v))
pp= *_i32(a,uint32(v)+8)
*_i32(a,uint32(a1)+24)=0
*_i32(a,uint32(a1)+16)=pp
*_i64(a,uint32(a1)+8)=xg
*_i32(a,uint32(v)+8)=778
*_i32(a,uint32(v))=a1
hg=a1
dE:pq= *_i32(a,uint32(a0))
pr= *_i32(a,uint32(a0)+4)
ps= *_i32(a,uint32(a0)+8)
*_i32(a,uint32(b)+24)=ps
*_i32(a,uint32(a0)+8)=778
*_i32(a,uint32(b)+20)=pr
*_i32(a,uint32(b)+16)=pq
*_i32(a,uint32(a0))=hg
Fn13803(m,b+16)
a=m.M
pt=m.ExcPending
if pt!=0{goto a
}
goto b8
dz:ph= *_i32(a,uint32(aZ))
a0=ph
goto dA
dB:pj= *_i32(a,uint32(dv))
pk= *_i32(a,uint32(D+23))
if pj^1112493127|(pk^1397506370)==0{am=al
goto l
}
goto dC
dD:hf= *_i32(a,uint32(v))
pm= *_i32(a,uint32(hf))
*_i32(a,uint32(hf))=pm+1
pn= *_i32(a,uint32(v))
hg=pn
goto dE
b6:hh= *_i32(a,uint32(v))
pv= *_i32(a,uint32(hh))
*_i32(a,uint32(hh))=pv+1
goto b7
c9:bq=0
goto aD
db:bq=0
goto aD
aE:pN= *_i32(a,uint32(g)+16)
pO= *_i32(a,uint32(aD)+16)
x=Fn13786(m,g+20,pN,9155648,1,aD+20,pO)
a=m.M
pP=m.ExcPending
if pP!=0{goto a
}
bT= *_i32(a,uint32(x)+16)
if bT==0{aI=ag
goto v
}
ht=int32(*_u8(a,uint32(x)+20))
pQ= *_i32(a,uint32(int32(uint32(ht)>>3)&28)+uint32(_consts[21]))
if int32(uint32(pQ)>>(uint(ht)%32))&1==0{aI=ag
goto v
}
if bT==1{goto aL
}
if bT!=2{goto dF
}
hA=1
dG:hB=int32(*_u8(a,uint32(hA+(x+20))))
pT= *_i32(a,uint32(int32(uint32(hB)>>3)&28)+uint32(_consts[22]))
if int32(uint32(pT)>>(uint(hB)%32))&1==0{aI=ag
goto v
}
aL:pU=int32(*_u8(a,uint32(s)+8))
if pU==10{goto dH
}
br=Fn11437(m)
a=m.M
pW=m.ExcPending
if pW!=0{goto a
}
*_i64(a,uint32(br))=111669149698
xk= *_i64(a,uint32(s))
pX= *_i32(a,uint32(s)+8)
*_i32(a,uint32(br)+24)=0
*_i32(a,uint32(br)+16)=pX
*_i64(a,uint32(br)+8)=xk
*_i32(a,uint32(s)+8)=778
*_i32(a,uint32(s))=br
dI:nS= *_i64(a,uint32(x)+8)
if nS==0{goto dJ
}
fT=nS
dK:dL= *_i32(a,uint32(c)+16)
pY= *_i32(a,uint32(c)+12)
hD= *_i32(a,uint32(dL+(pY|base.I32_wrap_i64(fT))<<2))
if hD== -1{goto dL
}
dM=hD+dL
hE= *_i32(a,uint32(dM)+24)
if hE==x{dO=dM
goto aM
}
bV=dM
bW=hE
dM:xn= *_i64(a,uint32(bV)+16)
if xn!=fT{goto V
}
if bW==0{goto V
}
hF= *_i32(a,uint32(bW)+16)
pZ= *_i32(a,uint32(x)+16)
if hF!=pZ{goto V
}
p0=Fn37983(m,bW+20,x+20,hF)
a=m.M
if p0==0{dO=bV
goto aM
}
V:hG= *_i32(a,uint32(bV)+12)
if hG== -1{goto dN
}
dN=hG+dL
hH= *_i32(a,uint32(dN)+24)
if hH!=x{bV=dN
bW=hH
goto dM
}
dO=dN
aM:a3=dO
aN:if a3!=0{goto dO
}
p5=Fn13285(m,c,x,s)
a=m.M
p6=m.ExcPending
if p6!=0{goto a
}
dP:aI=ag+1
v:p7=int32(*_u8(a,uint32(x)+4))
if p7&64!=0{aJ=aI
goto q
}
p8= *_i32(a,uint32(x))
hI=p8-1
*_i32(a,uint32(x))=hI
if hI!=0{aJ=aI
goto q
}
Fn11415(m,x)
a=m.M
p9=m.ExcPending
if p9!=0{goto a
}
aJ=aI
goto q
dc:hr= *_i32(a,uint32(s))
pJ= *_i32(a,uint32(hr))
*_i32(a,uint32(hr))=pJ+1
pK= *_i32(a,uint32(s))
hs=pK
goto dd
dF:hu=1
hv=bT-hu
bU=0
dQ:hw=bU+x
hx=int32(*_u8(a,uint32(hw+21)))
pR= *_i32(a,uint32(int32(uint32(hx)>>3)&28)+uint32(_consts[22]))
if int32(uint32(pR)>>(uint(hx)%32))&1==0{aI=ag
goto v
}
hy=int32(*_u8(a,uint32(hw+22)))
pS= *_i32(a,uint32(int32(uint32(hy)>>3)&28)+uint32(_consts[22]))
if int32(uint32(pS)>>(uint(hy)%32))&1==0{aI=ag
goto v
}
hz=bU+2
if hv&-2!=hz{bU=hz
goto dQ
}
if hv&hu==0{goto aL
}
hA=bU+3
goto dG
dH:hC= *_i32(a,uint32(s))
pV= *_i32(a,uint32(hC))
*_i32(a,uint32(hC))=pV+1
goto dI
dJ:xl=Fn13772(m,x)
a=m.M
xm= *_i64(a,uint32(x)+8)
fT=xm
goto dK
dL:a3=0
goto aN
dN:a3=0
goto aN
dO:p1=int32(*_u8(a,uint32(a3)+8))
if p1==12{goto dR
}
bX=a3
dS:Fn13803(m,bX)
a=m.M
p3=m.ExcPending
if p3!=0{goto a
}
p4= *_i32(a,uint32(s))
*_i32(a,uint32(bX)+8)=778
*_i32(a,uint32(bX))=p4
goto dP
dR:p2= *_i32(a,uint32(a3))
bX=p2
goto dS
F:qz= *_i32(a,uint32(g)+16)
qA= *_i32(a,uint32(B)+16)
y=Fn13786(m,g+20,qz,9155648,1,B+20,qA)
a=m.M
qB=m.ExcPending
if qB!=0{goto a
}
b1= *_i32(a,uint32(y)+16)
if b1==0{aK=z
goto w
}
h8=int32(*_u8(a,uint32(y)+20))
qC= *_i32(a,uint32(int32(uint32(h8)>>3)&28)+uint32(_consts[21]))
if int32(uint32(qC)>>(uint(h8)%32))&1==0{aK=z
goto w
}
if b1==1{goto aO
}
if b1!=2{goto dT
}
ig=1
dU:ih=int32(*_u8(a,uint32(ig+(y+20))))
qF= *_i32(a,uint32(int32(uint32(ih)>>3)&28)+uint32(_consts[22]))
if int32(uint32(qF)>>(uint(ih)%32))&1==0{aK=z
goto w
}
aO:qG=int32(*_u8(a,uint32(h)+8))
if qG==10{goto dV
}
bu=Fn11437(m)
a=m.M
qI=m.ExcPending
if qI!=0{goto a
}
*_i64(a,uint32(bu))=111669149698
xr= *_i64(a,uint32(h))
qJ= *_i32(a,uint32(h)+8)
*_i32(a,uint32(bu)+24)=0
*_i32(a,uint32(bu)+16)=qJ
*_i64(a,uint32(bu)+8)=xr
*_i32(a,uint32(h)+8)=778
*_i32(a,uint32(h))=bu
dW:nU= *_i64(a,uint32(y)+8)
if nU==0{goto dX
}
fV=nU
dY:d0= *_i32(a,uint32(c)+16)
qK= *_i32(a,uint32(c)+12)
ij= *_i32(a,uint32(d0+(qK|base.I32_wrap_i64(fV))<<2))
if ij== -1{goto dZ
}
d1=ij+d0
ik= *_i32(a,uint32(d1)+24)
if ik==y{d3=d1
goto aP
}
b3=d1
b4=ik
d0:xu= *_i64(a,uint32(b3)+16)
if xu!=fV{goto W
}
if b4==0{goto W
}
il= *_i32(a,uint32(b4)+16)
qL= *_i32(a,uint32(y)+16)
if il!=qL{goto W
}
qM=Fn37983(m,b4+20,y+20,il)
a=m.M
if qM==0{d3=b3
goto aP
}
W:im= *_i32(a,uint32(b3)+12)
if im== -1{goto d1
}
d2=im+d0
in= *_i32(a,uint32(d2)+24)
if in!=y{b3=d2
b4=in
goto d0
}
d3=d2
aP:a5=d3
aQ:if a5!=0{goto d2
}
qR=Fn13285(m,c,y,h)
a=m.M
qS=m.ExcPending
if qS!=0{goto a
}
d3:aK=z+1
w:qT=int32(*_u8(a,uint32(y)+4))
if qT&64!=0{K=aK
goto e
}
qU= *_i32(a,uint32(y))
io=qU-1
*_i32(a,uint32(y))=io
if io!=0{K=aK
goto e
}
Fn11415(m,y)
a=m.M
qV=m.ExcPending
if qV!=0{goto a
}
K=aK
goto e
cX:bs=0
goto aA
cZ:bs=0
goto aA
c0:qg=int32(*_u8(a,uint32(bs)+8))
if qg!=12{goto F
}
dT= *_i32(a,uint32(bs))
qh=int32(*_u8(a,uint32(dT)+8))
if qh!=0{goto F
}
qi=int32(*_u8(a,uint32(h)+8))
if qi==10{goto d4
}
a4=Fn11437(m)
a=m.M
ql=m.ExcPending
if ql!=0{goto a
}
*_i64(a,uint32(a4))=111669149698
xp= *_i64(a,uint32(h))
qm= *_i32(a,uint32(h)+8)
*_i32(a,uint32(a4)+24)=0
*_i32(a,uint32(a4)+16)=qm
*_i64(a,uint32(a4)+8)=xp
*_i32(a,uint32(h)+8)=778
*_i32(a,uint32(h))=a4
hS=a4
d5: *_i32(a,uint32(dT)+8)=778
*_i32(a,uint32(dT))=hS
goto c7
d4:hR= *_i32(a,uint32(h))
qj= *_i32(a,uint32(hR))
*_i32(a,uint32(hR))=qj+1
qk= *_i32(a,uint32(h))
hS=qk
goto d5
c1:hV=1
hW=aS-hV
b0=0
d6:hX=B+b0
hY=int32(*_u8(a,uint32(hX+21)))
qo= *_i32(a,uint32(int32(uint32(hY)>>3)&28)+uint32(_consts[22]))
if int32(uint32(qo)>>(uint(hY)%32))&1==0{K=z
goto e
}
hZ=int32(*_u8(a,uint32(hX+22)))
qp= *_i32(a,uint32(int32(uint32(hZ)>>3)&28)+uint32(_consts[22]))
if int32(uint32(qp)>>(uint(hZ)%32))&1==0{K=z
goto e
}
h0=b0+2
if hW&-2!=h0{b0=h0
goto d6
}
if hW&hV==0{goto aB
}
h1=b0+3
goto c2
c3:dV=0
if aS==dV{dZ=dV
goto aR
}
dW=hU
dX=dU+20
h3=aS
d7:h4=int32(*_u8(a,uint32(dW)))
h5=int32(*_u8(a,uint32(dX)))
if h4==h5{goto d8
}
dZ=h4-h5
aR:if dZ==0{goto F
}
goto c4
d8:dY=1
h6=h3-dY
if h6!=0{dW=dW+dY
dX=dX+dY
h3=h6
goto d7
}
dZ=dV
goto aR
c5:h7= *_i32(a,uint32(h))
qu= *_i32(a,uint32(h7))
*_i32(a,uint32(h7))=qu+1
goto c6
dT:h9=1
ia=b1-h9
b2=0
d9:ib=b2+y
ic=int32(*_u8(a,uint32(ib+21)))
qD= *_i32(a,uint32(int32(uint32(ic)>>3)&28)+uint32(_consts[22]))
if int32(uint32(qD)>>(uint(ic)%32))&1==0{aK=z
goto w
}
id=int32(*_u8(a,uint32(ib+22)))
qE= *_i32(a,uint32(int32(uint32(id)>>3)&28)+uint32(_consts[22]))
if int32(uint32(qE)>>(uint(id)%32))&1==0{aK=z
goto w
}
ie=b2+2
if ia&-2!=ie{b2=ie
goto d9
}
if ia&h9==0{goto aO
}
ig=b2+3
goto dU
dV:ii= *_i32(a,uint32(h))
qH= *_i32(a,uint32(ii))
*_i32(a,uint32(ii))=qH+1
goto dW
dX:xs=Fn13772(m,y)
a=m.M
xt= *_i64(a,uint32(y)+8)
fV=xt
goto dY
dZ:a5=0
goto aQ
d1:a5=0
goto aQ
d2:qN=int32(*_u8(a,uint32(a5)+8))
if qN==12{goto ea
}
b5=a5
eb:Fn13803(m,b5)
a=m.M
qP=m.ExcPending
if qP!=0{goto a
}
qQ= *_i32(a,uint32(h))
*_i32(a,uint32(b5)+8)=778
*_i32(a,uint32(b5))=qQ
goto d3
ea:qO= *_i32(a,uint32(a5))
b5=qO
goto eb
cI:qY= *_i32(a,uint32(i))
*_i32(a,uint32(i))=qY+1
goto cJ
cN:f7=0
uf=int32(*_u8(a,uint32(i)+8))
if uf&4!=0{e=l1
f=f7
d=b
goto b
}
lj= *_i32(a,uint32(i)+20)
if lj==0{e=l1
f=f7
d=b
goto b
}
lk= *_i32(a,uint32(i)+16)
ad=lk
ah=f7
ec:ug=int32(*_u8(a,uint32(ad)+8))
if ug==0{aO=ah
goto r
}
aG= *_i32(a,uint32(ad)+24)
if aG==0{aO=ah
goto r
}
e1= *_i32(a,uint32(c)+16)
uh= *_i32(a,uint32(c)+12)
n4= *_i64(a,uint32(aG)+8)
ll= *_i32(a,uint32(e1+(uh|base.I32_wrap_i64(n4))<<2))
if ll== -1{goto ed
}
e2=ll+e1
lm= *_i32(a,uint32(e2)+24)
if lm==aG{e4=e2
goto aS
}
cI=e2
cJ=lm
ee:xP= *_i64(a,uint32(cI)+16)
if xP!=n4{goto X
}
if cJ==0{goto X
}
ln= *_i32(a,uint32(cJ)+16)
ui= *_i32(a,uint32(aG)+16)
if ln!=ui{goto X
}
uj=Fn37983(m,cJ+20,aG+20,ln)
a=m.M
if uj==0{e4=cI
goto aS
}
X:lo= *_i32(a,uint32(cI)+12)
if lo== -1{goto ef
}
e3=lo+e1
lp= *_i32(a,uint32(e3)+24)
if lp!=aG{cI=e3
cJ=lp
goto ee
}
e4=e3
aS:by=e4
aT:if by==0{aO=ah
goto r
}
uk=int32(*_u8(a,uint32(by)+8))
if uk!=12{goto aU
}
e5= *_i32(a,uint32(by))
ul=int32(*_u8(a,uint32(e5)+8))
if ul!=0{goto aU
}
lq= *_i32(a,uint32(ad)+8)
if lq&65280==0{cK=ad
goto aV
}
if lq&255==10{goto eg
}
e6=ad
eh:lt= *_i32(a,uint32(e6))
un= *_i32(a,uint32(lt))
*_i32(a,uint32(lt))=un+1
cK=e6
aV:xQ= *_i64(a,uint32(cK))
uo= *_i32(a,uint32(cK)+8)
*_i32(a,uint32(e5)+8)=uo
*_i64(a,uint32(e5))=xQ
aO=ah+1
r:lM=ad+32
if lM!=lk+lj<<5{ad=lM
ah=aO
goto ec
}
e=l1
f=aO
d=b
goto b
cK:f4=0
tm=int32(*_u8(a,uint32(i)+8))
if tm&4!=0{e=l1
f=f4
d=b
goto b
}
kA= *_i32(a,uint32(i)+20)
if kA==0{e=l1
f=f4
d=b
goto b
}
kB= *_i32(a,uint32(i)+16)
F=kB
A=f4
ei:tn=int32(*_u8(a,uint32(F)+8))
if tn==0{O=A
goto f
}
C= *_i32(a,uint32(F)+24)
if C==0{O=A
goto f
}
to= *_i32(a,uint32(C)+16)
if to==0{O=A
goto f
}
eK= *_i32(a,uint32(c)+16)
tp= *_i32(a,uint32(c)+12)
n2= *_i64(a,uint32(C)+8)
kC= *_i32(a,uint32(eK+(tp|base.I32_wrap_i64(n2))<<2))
if kC== -1{goto ej
}
eL=kC+eK
kD= *_i32(a,uint32(eL)+24)
if kD==C{eN=eL
goto aW
}
cx=eL
cy=kD
ek:xJ= *_i64(a,uint32(cx)+16)
if xJ!=n2{goto Y
}
if cy==0{goto Y
}
kE= *_i32(a,uint32(cy)+16)
tq= *_i32(a,uint32(C)+16)
if kE!=tq{goto Y
}
tr=Fn37983(m,cy+20,C+20,kE)
a=m.M
if tr==0{eN=cx
goto aW
}
Y:kF= *_i32(a,uint32(cx)+12)
if kF== -1{goto el
}
eM=kF+eK
kG= *_i32(a,uint32(eM)+24)
if kG!=C{cx=eM
cy=kG
goto ek
}
eN=eM
aW:bx=eN
aX:if bx!=0{goto em
}
aV= *_i32(a,uint32(C)+16)
if aV==0{O=A
goto f
}
kL=int32(*_u8(a,uint32(C)+20))
tx= *_i32(a,uint32(int32(uint32(kL)>>3)&28)+uint32(_consts[21]))
if int32(uint32(tx)>>(uint(kL)%32))&1==0{O=A
goto f
}
kM=C+20
if aV==1{goto aY
}
if aV!=2{goto en
}
kT=1
eo:kU=int32(*_u8(a,uint32(kT+kM)))
tA= *_i32(a,uint32(int32(uint32(kU)>>3)&28)+uint32(_consts[22]))
if int32(uint32(tA)>>(uint(kU)%32))&1==0{O=A
goto f
}
aY:tB= *(*int32)(unsafe.Add(a,_consts[24]))
eQ= *_i32(a,uint32(tB)+88)
if C==eQ{goto G
}
tC= *_i32(a,uint32(eQ)+16)
if tC==aV{goto ep
}
eq:tD=int32(*_u8(a,uint32(F)+8))
if tD==10{goto er
}
cB=F
es:tF=int32(*_u8(a,uint32(cB)+9))
if tF!=0{goto et
}
eu:tH=Fn13285(m,c,C,cB)
a=m.M
tI=m.ExcPending
if tI!=0{goto a
}
ev:O=A+1
f:li=F+32
if li!=kB+kA<<5{F=li
A=O
goto ei
}
e=l1
f=O
d=b
goto b
cL:j9= *_i32(a,uint32(i)+20)
if j9==0{goto ew
}
ka=g+20
sF= *_i32(a,uint32(i)+16)
ay=0
kb=ai
kc=j9
ar=sF
cq=ai
ex:sG=int32(*_u8(a,uint32(i)+8))
if sG&4!=0{goto ey
}
sH= *_i32(a,uint32(ar)+24)
xE= *_i64(a,uint32(ar)+16)
bw=sH
n0=xE
kd=cq
ke=ar+32
ez:sI=int32(*_u8(a,uint32(ar)+8))
if sI==0{bl=ay
goto H
}
if bw!=0{goto eA
}
ba=Fn13647(m,n0)
a=m.M
sM=m.ExcPending
if sM!=0{goto a
}
sN= *_i32(a,uint32(g)+16)
sO= *_i32(a,uint32(ba)+16)
eE=Fn13786(m,ka,sN,9155648,1,ba+20,sO)
a=m.M
sP=m.ExcPending
if sP!=0{goto a
}
sQ=int32(*_u8(a,uint32(ba)+4))
if sQ&64!=0{k=eE
goto Z
}
sR= *_i32(a,uint32(ba))
kg=sR-1
*_i32(a,uint32(ba))=kg
if kg!=0{k=eE
goto Z
}
Fn11415(m,ba)
a=m.M
sS=m.ExcPending
if sS!=0{goto a
}
k=eE
Z:cr= *_i32(a,uint32(k)+16)
if cr==0{aL=ay
goto x
}
kh=int32(*_u8(a,uint32(k)+20))
sT= *_i32(a,uint32(int32(uint32(kh)>>3)&28)+uint32(_consts[21]))
if int32(uint32(sT)>>(uint(kh)%32))&1==0{aL=ay
goto x
}
if cr==1{goto aZ
}
if cr!=2{goto eB
}
ko=1
eC:kp=int32(*_u8(a,uint32(ko+(k+20))))
sW= *_i32(a,uint32(int32(uint32(kp)>>3)&28)+uint32(_consts[22]))
if int32(uint32(sW)>>(uint(kp)%32))&1==0{aL=ay
goto x
}
aZ:sX=int32(*_u8(a,uint32(ar)+8))
if sX==10{goto eD
}
as=ar
eE:n1= *_i64(a,uint32(k)+8)
if n1==0{goto eF
}
f2=n1
eG:eF= *_i32(a,uint32(c)+16)
sZ= *_i32(a,uint32(c)+12)
kq= *_i32(a,uint32(eF+(sZ|base.I32_wrap_i64(f2))<<2))
if kq== -1{goto eH
}
eG=kq+eF
kr= *_i32(a,uint32(eG)+24)
if kr==k{eI=eG
goto a0
}
ct=eG
cu=kr
eI:xH= *_i64(a,uint32(ct)+16)
if xH!=f2{goto aa
}
if cu==0{goto aa
}
ks= *_i32(a,uint32(cu)+16)
s0= *_i32(a,uint32(k)+16)
if ks!=s0{goto aa
}
s1=Fn37983(m,cu+20,k+20,ks)
a=m.M
if s1==0{eI=ct
goto a0
}
aa:kt= *_i32(a,uint32(ct)+12)
if kt== -1{goto eJ
}
eH=kt+eF
ku= *_i32(a,uint32(eH)+24)
if ku!=k{ct=eH
cu=ku
goto eI
}
eI=eH
a0:bb=eI
a1:if bb!=0{goto eK
}
ta=int32(*_u8(a,uint32(as)+9))
if ta!=0{goto eL
}
eM:tc=Fn13285(m,c,k,as)
a=m.M
td=m.ExcPending
if td!=0{goto a
}
eN:aL=ay+1
x:tj=int32(*_u8(a,uint32(k)+4))
if tj&64!=0{bl=aL
goto H
}
tk= *_i32(a,uint32(k))
ky=tk-1
*_i32(a,uint32(k))=ky
if ky!=0{bl=aL
goto H
}
Fn11415(m,k)
a=m.M
tl=m.ExcPending
if tl!=0{goto a
}
bl=aL
H:kz=kc-1
if kz!=0{ay=bl
kb=bw
kc=kz
ar=ke
cq=kd
goto ex
}
e=l1
f=bl
d=b
goto b
cM:jk= *_i32(a,uint32(i)+20)
if jk==0{goto eO
}
jl=g+20
rJ= *_i32(a,uint32(i)+16)
jm=0
aw=0
jn=jk
ap=rJ
cg=ai
eP:rK=int32(*_u8(a,uint32(i)+8))
if rK&4!=0{goto eQ
}
rL= *_i32(a,uint32(ap)+24)
xz= *_i64(a,uint32(ap)+16)
E=rL
nY=xz
jo=cg
jp=ap+32
eR:rM=int32(*_u8(a,uint32(ap)+8))
if rM==0{ax=aw
goto p
}
if E!=0{goto eS
}
a8=Fn13647(m,nY)
a=m.M
r3=m.ExcPending
if r3!=0{goto a
}
r4= *_i32(a,uint32(g)+16)
r5= *_i32(a,uint32(a8)+16)
ac=Fn13786(m,jl,r4,9155648,1,a8+20,r5)
a=m.M
r6=m.ExcPending
if r6!=0{goto a
}
r7=int32(*_u8(a,uint32(a8)+4))
if r7&64!=0{goto a2
}
r8= *_i32(a,uint32(a8))
jO=r8-1
*_i32(a,uint32(a8))=jO
if jO!=0{goto a2
}
Fn11415(m,a8)
a=m.M
r9=m.ExcPending
if r9!=0{goto a
}
a2:ck= *_i32(a,uint32(ac)+16)
if ck==0{goto I
}
jP=int32(*_u8(a,uint32(ac)+20))
sa= *_i32(a,uint32(int32(uint32(jP)>>3)&28)+uint32(_consts[21]))
if int32(uint32(sa)>>(uint(jP)%32))&1==0{goto I
}
if ck==1{j=ac
goto n
}
if ck!=2{goto eT
}
jW=1
eU:jX=int32(*_u8(a,uint32(jW+(ac+20))))
sd= *_i32(a,uint32(int32(uint32(jX)>>3)&28)+uint32(_consts[22]))
if int32(uint32(sd)>>(uint(jX)%32))&1!=0{j=ac
goto n
}
I:se=int32(*_u8(a,uint32(ac)+4))
if se&64!=0{ax=aw
goto p
}
sf= *_i32(a,uint32(ac))
jY=sf-1
*_i32(a,uint32(ac))=jY
if jY==0{eD=ac
f1=aw
goto ab
}
ax=aw
p:j8=jn-1
if j8!=0{jm=E
aw=ax
jn=j8
ap=jp
cg=jo
goto eP
}
e=l1
f=ax
d=b
goto b
ax:fX=0
rn=int32(*_u8(a,uint32(i)+8))
if rn&4!=0{e=l1
f=fX
d=b
goto b
}
iT= *_i32(a,uint32(i)+20)
if iT==0{e=l1
f=fX
d=b
goto b
}
iU= *_i32(a,uint32(i)+16)
aa=iU
L=fX
eV:ro=int32(*_u8(a,uint32(aa)+8))
if ro==0{N=L
goto g
}
T= *_i32(a,uint32(aa)+24)
if T==0{N=L
goto g
}
aU= *_i32(a,uint32(T)+16)
if aU==0{N=L
goto g
}
iV=int32(*_u8(a,uint32(T)+20))
rp= *_i32(a,uint32(int32(uint32(iV)>>3)&28)+uint32(_consts[21]))
if int32(uint32(rp)>>(uint(iV)%32))&1==0{N=L
goto g
}
iW=T+20
if aU==1{goto a3
}
if aU!=2{goto eW
}
i3=1
eX:i4=int32(*_u8(a,uint32(i3+iW)))
rs= *_i32(a,uint32(int32(uint32(i4)>>3)&28)+uint32(_consts[22]))
if int32(uint32(rs)>>(uint(i4)%32))&1==0{N=L
goto g
}
a3:rt= *(*int32)(unsafe.Add(a,_consts[24]))
eg= *_i32(a,uint32(rt)+88)
if T==eg{N=L
goto g
}
ru= *_i32(a,uint32(eg)+16)
if ru==aU{goto eY
}
eZ:em= *_i32(a,uint32(c)+16)
rv= *_i32(a,uint32(c)+12)
nX= *_i64(a,uint32(T)+8)
i9= *_i32(a,uint32(em+(rv|base.I32_wrap_i64(nX))<<2))
if i9== -1{goto e0
}
en=i9+em
ja= *_i32(a,uint32(en)+24)
if ja==T{ep=en
goto a4
}
cc=en
cd=ja
e1:xx= *_i64(a,uint32(cc)+16)
if xx!=nX{goto ac
}
if cd==0{goto ac
}
jb= *_i32(a,uint32(cd)+16)
rw= *_i32(a,uint32(T)+16)
if jb!=rw{goto ac
}
rx=Fn37983(m,cd+20,T+20,jb)
a=m.M
if rx==0{ep=cc
goto a4
}
ac:jc= *_i32(a,uint32(cc)+12)
if jc== -1{goto e2
}
eo=jc+em
jd= *_i32(a,uint32(eo)+24)
if jd!=T{cc=eo
cd=jd
goto e1
}
ep=eo
a4:bv=ep
a5:if bv!=0{goto e3
}
rD=int32(*_u8(a,uint32(aa)+8))
if rD==10{goto e4
}
cf=aa
e5:rF=int32(*_u8(a,uint32(cf)+9))
if rF!=0{goto e6
}
e7:rH=Fn13285(m,c,T,cf)
a=m.M
rI=m.ExcPending
if rI!=0{goto a
}
e8:N=L+1
g:jj=aa+32
if jj!=iU+iT<<5{aa=jj
L=N
goto eV
}
e=l1
f=N
d=b
goto b
cO:fW=0
qZ=int32(*_u8(a,uint32(i)+8))
if qZ&4!=0{e=l1
f=fW
d=b
goto b
}
ir= *_i32(a,uint32(i)+20)
if ir==0{e=l1
f=fW
d=b
goto b
}
is= *_i32(a,uint32(i)+16)
X=fW
aT=is
e9:q0=int32(*_u8(a,uint32(aT)+8))
if q0==0{Y=X
goto h
}
S= *_i32(a,uint32(aT)+24)
if S==0{Y=X
goto h
}
d4= *_i32(a,uint32(c)+16)
q1= *_i32(a,uint32(c)+12)
nW= *_i64(a,uint32(S)+8)
it= *_i32(a,uint32(d4+(q1|base.I32_wrap_i64(nW))<<2))
if it== -1{goto fa
}
d5=it+d4
iu= *_i32(a,uint32(d5)+24)
if iu==S{d7=d5
goto a6
}
b6=d5
b7=iu
fb:xv= *_i64(a,uint32(b6)+16)
if xv!=nW{goto ad
}
if b7==0{goto ad
}
iv= *_i32(a,uint32(b7)+16)
q2= *_i32(a,uint32(S)+16)
if iv!=q2{goto ad
}
q3=Fn37983(m,b7+20,S+20,iv)
a=m.M
if q3==0{d7=b6
goto a6
}
ad:iw= *_i32(a,uint32(b6)+12)
if iw== -1{goto fc
}
d6=iw+d4
ix= *_i32(a,uint32(d6)+24)
if ix!=S{b6=d6
b7=ix
goto fb
}
d7=d6
a6:a6=d7
a7:if a6==0{Y=X
goto h
}
iy=int32(*_u8(a,uint32(a6)+8))
if iy==12{goto fd
}
b8=a6
iB=iy
fe:aE= *_i32(a,uint32(S)+16)
if aE==0{Y=X
goto h
}
iC=int32(*_u8(a,uint32(S)+20))
q4= *_i32(a,uint32(int32(uint32(iC)>>3)&28)+uint32(_consts[21]))
if int32(uint32(q4)>>(uint(iC)%32))&1==0{Y=X
goto h
}
d8=S+20
if aE==1{goto a8
}
if aE!=2{goto ff
}
iJ=1
fg:iK=int32(*_u8(a,uint32(iJ+d8)))
q7= *_i32(a,uint32(int32(uint32(iK)>>3)&28)+uint32(_consts[22]))
if int32(uint32(q7)>>(uint(iK)%32))&1==0{Y=X
goto h
}
fh:if aE!=7{goto a8
}
q8= *_i32(a,uint32(d8))
q9= *_i32(a,uint32(S+23))
if q8^1112493127|(q9^1397506370)==0{Y=X
goto h
}
a8:ra= *(*int32)(unsafe.Add(a,_consts[24]))
d9= *_i32(a,uint32(ra)+88)
if d9!=S{goto fi
}
fj:iP=0
Fn13876(m,iP,8574013,iP)
a=m.M
rc=m.ExcPending
if rc!=0{goto a
}
e=l1
f= -1
d=b
goto b
fk:e=l1
f= -1
d=b
goto b
h:iS=aT+32
if iS!=is+ir<<5{X=Y
aT=iS
goto e9
}
e=l1
f=Y
d=b
goto b
fa:a6=0
goto a7
fc:a6=0
goto a7
fd:iz= *_i32(a,uint32(a6))
iA=int32(*_u8(a,uint32(iz)+8))
if iA==0{Y=X
goto h
}
b8=iz
iB=iA
goto fe
ff:iD=1
iE=aE-iD
b9=0
fl:iF=b9+S
iG=int32(*_u8(a,uint32(iF+21)))
q5= *_i32(a,uint32(int32(uint32(iG)>>3)&28)+uint32(_consts[22]))
if int32(uint32(q5)>>(uint(iG)%32))&1==0{Y=X
goto h
}
iH=int32(*_u8(a,uint32(iF+22)))
q6= *_i32(a,uint32(int32(uint32(iH)>>3)&28)+uint32(_consts[22]))
if int32(uint32(q6)>>(uint(iH)%32))&1==0{Y=X
goto h
}
iI=b9+2
if iE&-2!=iI{b9=iI
goto fl
}
if iE&iD==0{goto fh
}
iJ=b9+3
goto fg
a9:rd=int32(*_u8(a,uint32(aT)+8))
if rd==10{goto fm
}
a7=aT
fn:rf=int32(*_u8(a,uint32(a7)+9))
if rf!=0{goto fo
}
iR=iB
fp:if iR&255==10{goto fq
}
ca=b8
fr:Fn13804(m,ca)
a=m.M
rj=m.ExcPending
if rj!=0{goto a
}
xw= *_i64(a,uint32(a7))
rk= *_i32(a,uint32(a7)+8)
*_i32(a,uint32(ca)+8)=rk
*_i64(a,uint32(ca))=xw
fs:rm= *(*int32)(unsafe.Add(a,_consts[25]))
if rm!=0{goto fk
}
Y=X+1
goto h
fi:rb= *_i32(a,uint32(d9)+16)
if aE!=rb{goto a9
}
ea=0
if aE==ea{ee=ea
goto ba
}
eb=d8
ec=d9+20
iL=aE
ft:iM=int32(*_u8(a,uint32(eb)))
iN=int32(*_u8(a,uint32(ec)))
if iM==iN{goto fu
}
ee=iM-iN
ba:if ee!=0{goto a9
}
goto fj
fu:ed=1
iO=iL-ed
if iO!=0{eb=eb+ed
ec=ec+ed
iL=iO
goto ft
}
ee=ea
goto ba
fm:re= *_i32(a,uint32(aT))
a7=re+8
goto fn
fv:Fn11623(m,ef,a7)
a=m.M
rl=m.ExcPending
if rl!=0{goto a
}
goto fs
fo:iQ= *_i32(a,uint32(a7))
rg= *_i32(a,uint32(iQ))
*_i32(a,uint32(iQ))=rg+1
rh=int32(*_u8(a,uint32(b8)+8))
iR=rh
goto fp
fq:ef= *_i32(a,uint32(b8))
ri= *_i32(a,uint32(ef)+24)
if ri!=0{goto fv
}
ca=ef+8
goto fr
eW:iX=1
iY=aU-iX
cb=0
fw:iZ=cb+T
i0=int32(*_u8(a,uint32(iZ+21)))
rq= *_i32(a,uint32(int32(uint32(i0)>>3)&28)+uint32(_consts[22]))
if int32(uint32(rq)>>(uint(i0)%32))&1==0{N=L
goto g
}
i1=int32(*_u8(a,uint32(iZ+22)))
rr= *_i32(a,uint32(int32(uint32(i1)>>3)&28)+uint32(_consts[22]))
if int32(uint32(rr)>>(uint(i1)%32))&1==0{N=L
goto g
}
i2=cb+2
if iY&-2!=i2{cb=i2
goto fw
}
if iY&iX==0{goto a3
}
i3=cb+3
goto eX
eY:eh=0
if aU==eh{el=eh
goto bb
}
ei=iW
ej=eg+20
i5=aU
fx:i6=int32(*_u8(a,uint32(ei)))
i7=int32(*_u8(a,uint32(ej)))
if i6==i7{goto fy
}
el=i6-i7
bb:if el==0{N=L
goto g
}
goto eZ
fy:ek=1
i8=i5-ek
if i8!=0{ei=ei+ek
ej=ej+ek
i5=i8
goto fx
}
el=eh
goto bb
e0:bv=0
goto a5
e2:bv=0
goto a5
e3:ry=int32(*_u8(a,uint32(bv)+8))
if ry!=12{N=L
goto g
}
eq= *_i32(a,uint32(bv))
rz=int32(*_u8(a,uint32(eq)+8))
if rz!=0{N=L
goto g
}
je= *_i32(a,uint32(aa)+8)
if je&65280==0{ce=aa
goto bc
}
if je&255==10{goto fz
}
er=aa
fA:jh= *_i32(a,uint32(er))
rB= *_i32(a,uint32(jh))
*_i32(a,uint32(jh))=rB+1
ce=er
bc:xy= *_i64(a,uint32(ce))
rC= *_i32(a,uint32(ce)+8)
*_i32(a,uint32(eq)+8)=rC
*_i64(a,uint32(eq))=xy
goto e8
fz:jf= *_i32(a,uint32(aa))
jg=jf+8
rA=int32(*_u8(a,uint32(jf)+17))
if rA==0{ce=jg
goto bc
}
er=jg
goto fA
e4:rE= *_i32(a,uint32(aa))
cf=rE+8
goto e5
e6:ji= *_i32(a,uint32(cf))
rG= *_i32(a,uint32(ji))
*_i32(a,uint32(ji))=rG+1
goto e7
eO:e=l1
f=0
d=b
goto b
eQ:E=jm
nY=base.I64_extend_i32_u(cg)
jo=cg+1
jp=ap+16
goto eR
ab:Fn11415(m,eD)
a=m.M
sE=m.ExcPending
if sE!=0{goto a
}
ax=f1
goto p
n:sg=int32(*_u8(a,uint32(ap)+8))
if sg==10{goto fB
}
aq=ap
fC:nZ= *_i64(a,uint32(j)+8)
if nZ==0{goto fD
}
fY=nZ
fE:ey= *_i32(a,uint32(c)+16)
si= *_i32(a,uint32(c)+12)
jZ= *_i32(a,uint32(ey+(si|base.I32_wrap_i64(fY))<<2))
if jZ== -1{goto fF
}
ez=jZ+ey
j0= *_i32(a,uint32(ez)+24)
if j0==j{eB=ez
goto bd
}
cm=ez
cn=j0
fG:xC= *_i64(a,uint32(cm)+16)
if xC!=fY{goto ae
}
if cn==0{goto ae
}
j1= *_i32(a,uint32(cn)+16)
sj= *_i32(a,uint32(j)+16)
if j1!=sj{goto ae
}
sk=Fn37983(m,cn+20,j+20,j1)
a=m.M
if sk==0{eB=cm
goto bd
}
ae:j2= *_i32(a,uint32(cm)+12)
if j2== -1{goto fH
}
eA=j2+ey
j3= *_i32(a,uint32(eA)+24)
if j3!=j{cm=eA
cn=j3
goto fG
}
eB=eA
bd:a9=eB
be:if a9!=0{goto fI
}
st=int32(*_u8(a,uint32(aq)+9))
if st!=0{goto fJ
}
fK:sv=Fn13285(m,c,j,aq)
a=m.M
sw=m.ExcPending
if sw!=0{goto a
}
fL:f0=aw+1
sC=int32(*_u8(a,uint32(j)+4))
if sC&64!=0{ax=f0
goto p
}
sD= *_i32(a,uint32(j))
j7=sD-1
*_i32(a,uint32(j))=j7
if j7!=0{ax=f0
goto p
}
eD=j
f1=f0
goto ab
eS:aF= *_i32(a,uint32(E)+16)
if aF==0{goto s
}
jq=int32(*_u8(a,uint32(E)+20))
rN= *_i32(a,uint32(int32(uint32(jq)>>3)&28)+uint32(_consts[21]))
if int32(uint32(rN)>>(uint(jq)%32))&1==0{goto s
}
jr=E+20
if aF==1{goto bf
}
if aF!=2{goto fM
}
jy=1
fN:jz=int32(*_u8(a,uint32(jy+jr)))
rQ= *_i32(a,uint32(int32(uint32(jz)>>3)&28)+uint32(_consts[22]))
if int32(uint32(rQ)>>(uint(jz)%32))&1==0{goto s
}
bf:rR= *(*int32)(unsafe.Add(a,_consts[24]))
es= *_i32(a,uint32(rR)+88)
if E==es{goto s
}
rS= *_i32(a,uint32(es)+16)
if aF!=rS{goto bg
}
et=0
if aF==et{ex=et
goto bh
}
eu=jr
ev=es+20
jA=aF
fO:jB=int32(*_u8(a,uint32(eu)))
jC=int32(*_u8(a,uint32(ev)))
if jB==jC{goto fP
}
ex=jB-jC
bh:if ex!=0{goto bg
}
s:rT= *_i32(a,uint32(g)+16)
ab=Fn13786(m,jl,rT,9155648,1,E+20,aF)
a=m.M
rU=m.ExcPending
if rU!=0{goto a
}
ci= *_i32(a,uint32(ab)+16)
if ci==0{goto J
}
jE=int32(*_u8(a,uint32(ab)+20))
rV= *_i32(a,uint32(int32(uint32(jE)>>3)&28)+uint32(_consts[21]))
if int32(uint32(rV)>>(uint(jE)%32))&1==0{goto J
}
if ci==1{j=ab
goto n
}
if ci!=2{goto fQ
}
jL=1
fR:jM=int32(*_u8(a,uint32(jL+(ab+20))))
rY= *_i32(a,uint32(int32(uint32(jM)>>3)&28)+uint32(_consts[22]))
if int32(uint32(rY)>>(uint(jM)%32))&1!=0{j=ab
goto n
}
J:rZ=int32(*_u8(a,uint32(ab)+4))
if rZ&64!=0{ax=aw
goto p
}
r0= *_i32(a,uint32(ab))
jN=r0-1
*_i32(a,uint32(ab))=jN
if jN==0{eD=ab
f1=aw
goto ab
}
ax=aw
goto p
bg:r1=int32(*_u8(a,uint32(E)+4))
if r1&64!=0{j=E
goto n
}
r2= *_i32(a,uint32(E))
*_i32(a,uint32(E))=r2+1
j=E
goto n
fM:js=1
jt=aF-js
ch=0
fS:ju=ch+E
jv=int32(*_u8(a,uint32(ju+21)))
rO= *_i32(a,uint32(int32(uint32(jv)>>3)&28)+uint32(_consts[22]))
if int32(uint32(rO)>>(uint(jv)%32))&1==0{goto s
}
jw=int32(*_u8(a,uint32(ju+22)))
rP= *_i32(a,uint32(int32(uint32(jw)>>3)&28)+uint32(_consts[22]))
if int32(uint32(rP)>>(uint(jw)%32))&1==0{goto s
}
jx=ch+2
if jt&-2!=jx{ch=jx
goto fS
}
if jt&js==0{goto bf
}
jy=ch+3
goto fN
fP:ew=1
jD=jA-ew
if jD!=0{eu=eu+ew
ev=ev+ew
jA=jD
goto fO
}
ex=et
goto bh
fQ:jF=1
jG=ci-jF
cj=0
fT:jH=ab+cj
jI=int32(*_u8(a,uint32(jH+21)))
rW= *_i32(a,uint32(int32(uint32(jI)>>3)&28)+uint32(_consts[22]))
if int32(uint32(rW)>>(uint(jI)%32))&1==0{goto J
}
jJ=int32(*_u8(a,uint32(jH+22)))
rX= *_i32(a,uint32(int32(uint32(jJ)>>3)&28)+uint32(_consts[22]))
if int32(uint32(rX)>>(uint(jJ)%32))&1==0{goto J
}
jK=cj+2
if jG&-2!=jK{cj=jK
goto fT
}
if jG&jF==0{j=ab
goto n
}
jL=cj+3
goto fR
eT:jQ=1
jR=ck-jQ
cl=0
fU:jS=ac+cl
jT=int32(*_u8(a,uint32(jS+21)))
sb= *_i32(a,uint32(int32(uint32(jT)>>3)&28)+uint32(_consts[22]))
if int32(uint32(sb)>>(uint(jT)%32))&1==0{goto I
}
jU=int32(*_u8(a,uint32(jS+22)))
sc= *_i32(a,uint32(int32(uint32(jU)>>3)&28)+uint32(_consts[22]))
if int32(uint32(sc)>>(uint(jU)%32))&1==0{goto I
}
jV=cl+2
if jR&-2!=jV{cl=jV
goto fU
}
if jR&jQ==0{j=ac
goto n
}
jW=cl+3
goto eU
fB:sh= *_i32(a,uint32(ap))
aq=sh+8
goto fC
bi:sy= *(*int32)(unsafe.Add(a,_consts[25]))
if sy==0{goto fL
}
fZ= -1
sz=int32(*_u8(a,uint32(j)+4))
if sz&64!=0{e=l1
f=fZ
d=b
goto b
}
sA= *_i32(a,uint32(j))
j6=sA-1
*_i32(a,uint32(j))=j6
if j6!=0{e=l1
f=fZ
d=b
goto b
}
Fn11415(m,j)
a=m.M
sB=m.ExcPending
if sB!=0{goto a
}
e=l1
f=fZ
d=b
goto b
fV:Fn11623(m,eC,aq)
a=m.M
sx=m.ExcPending
if sx!=0{goto a
}
goto bi
fD:xA=Fn13772(m,j)
a=m.M
xB= *_i64(a,uint32(j)+8)
fY=xB
goto fE
fF:a9=0
goto be
fH:a9=0
goto be
fI:sl=int32(*_u8(a,uint32(a9)+8))
if sl==12{goto fW
}
co=a9
fX:sn=int32(*_u8(a,uint32(aq)+9))
if sn!=0{goto fY
}
fZ:sp=int32(*_u8(a,uint32(co)+8))
if sp==10{goto f0
}
cp=co
f1:Fn13804(m,cp)
a=m.M
sr=m.ExcPending
if sr!=0{goto a
}
xD= *_i64(a,uint32(aq))
ss= *_i32(a,uint32(aq)+8)
*_i32(a,uint32(cp)+8)=ss
*_i64(a,uint32(cp))=xD
goto bi
fW:sm= *_i32(a,uint32(a9))
co=sm
goto fX
fY:j4= *_i32(a,uint32(aq))
so= *_i32(a,uint32(j4))
*_i32(a,uint32(j4))=so+1
goto fZ
f0:eC= *_i32(a,uint32(co))
sq= *_i32(a,uint32(eC)+24)
if sq!=0{goto fV
}
cp=eC+8
goto f1
fJ:j5= *_i32(a,uint32(aq))
su= *_i32(a,uint32(j5))
*_i32(a,uint32(j5))=su+1
goto fK
ew:e=l1
f=0
d=b
goto b
ey:bw=kb
n0=base.I64_extend_i32_u(cq)
kd=cq+1
ke=ar+16
goto ez
eA:kf= *_i32(a,uint32(bw)+16)
if kf==0{bl=ay
goto H
}
sJ= *_i32(a,uint32(g)+16)
sK=Fn13786(m,ka,sJ,9155648,1,bw+20,kf)
a=m.M
sL=m.ExcPending
if sL!=0{goto a
}
k=sK
goto Z
eB:ki=1
kj=cr-ki
cs=0
f2:kk=cs+k
kl=int32(*_u8(a,uint32(kk+21)))
sU= *_i32(a,uint32(int32(uint32(kl)>>3)&28)+uint32(_consts[22]))
if int32(uint32(sU)>>(uint(kl)%32))&1==0{aL=ay
goto x
}
km=int32(*_u8(a,uint32(kk+22)))
sV= *_i32(a,uint32(int32(uint32(km)>>3)&28)+uint32(_consts[22]))
if int32(uint32(sV)>>(uint(km)%32))&1==0{aL=ay
goto x
}
kn=cs+2
if kj&-2!=kn{cs=kn
goto f2
}
if kj&ki==0{goto aZ
}
ko=cs+3
goto eC
eD:sY= *_i32(a,uint32(ar))
as=sY+8
goto eE
bj:tf= *(*int32)(unsafe.Add(a,_consts[25]))
if tf==0{goto eN
}
f3= -1
tg=int32(*_u8(a,uint32(k)+4))
if tg&64!=0{e=l1
f=f3
d=b
goto b
}
th= *_i32(a,uint32(k))
kx=th-1
*_i32(a,uint32(k))=kx
if kx!=0{e=l1
f=f3
d=b
goto b
}
Fn11415(m,k)
a=m.M
ti=m.ExcPending
if ti!=0{goto a
}
e=l1
f=f3
d=b
goto b
f3:Fn11623(m,eJ,as)
a=m.M
te=m.ExcPending
if te!=0{goto a
}
goto bj
eF:xF=Fn13772(m,k)
a=m.M
xG= *_i64(a,uint32(k)+8)
f2=xG
goto eG
eH:bb=0
goto a1
eJ:bb=0
goto a1
eK:s2=int32(*_u8(a,uint32(bb)+8))
if s2==12{goto f4
}
cv=bb
f5:s4=int32(*_u8(a,uint32(as)+9))
if s4!=0{goto f6
}
f7:s6=int32(*_u8(a,uint32(cv)+8))
if s6==10{goto f8
}
cw=cv
f9:Fn13804(m,cw)
a=m.M
s8=m.ExcPending
if s8!=0{goto a
}
xI= *_i64(a,uint32(as))
s9= *_i32(a,uint32(as)+8)
*_i32(a,uint32(cw)+8)=s9
*_i64(a,uint32(cw))=xI
goto bj
f4:s3= *_i32(a,uint32(bb))
cv=s3
goto f5
f6:kv= *_i32(a,uint32(as))
s5= *_i32(a,uint32(kv))
*_i32(a,uint32(kv))=s5+1
goto f7
f8:eJ= *_i32(a,uint32(cv))
s7= *_i32(a,uint32(eJ)+24)
if s7!=0{goto f3
}
cw=eJ+8
goto f9
eL:kw= *_i32(a,uint32(as))
tb= *_i32(a,uint32(kw))
*_i32(a,uint32(kw))=tb+1
goto eM
G:tJ= *_i32(a,uint32(g)+16)
tK= *_i32(a,uint32(C)+16)
q=Fn13786(m,g+20,tJ,9155648,1,C+20,tK)
a=m.M
tL=m.ExcPending
if tL!=0{goto a
}
cC= *_i32(a,uint32(q)+16)
if cC==0{aM=A
goto y
}
k0=int32(*_u8(a,uint32(q)+20))
tM= *_i32(a,uint32(int32(uint32(k0)>>3)&28)+uint32(_consts[21]))
if int32(uint32(tM)>>(uint(k0)%32))&1==0{aM=A
goto y
}
if cC==1{goto bk
}
if cC!=2{goto ga
}
k7=1
gb:k8=int32(*_u8(a,uint32(k7+(q+20))))
tP= *_i32(a,uint32(int32(uint32(k8)>>3)&28)+uint32(_consts[22]))
if int32(uint32(tP)>>(uint(k8)%32))&1==0{aM=A
goto y
}
bk:tQ=int32(*_u8(a,uint32(F)+8))
if tQ==10{goto gc
}
at=F
gd:n3= *_i64(a,uint32(q)+8)
if n3==0{goto ge
}
f5=n3
gf:eW= *_i32(a,uint32(c)+16)
tS= *_i32(a,uint32(c)+12)
k9= *_i32(a,uint32(eW+(tS|base.I32_wrap_i64(f5))<<2))
if k9== -1{goto gg
}
eX=k9+eW
la= *_i32(a,uint32(eX)+24)
if la==q{eZ=eX
goto bl
}
cE=eX
cF=la
gh:xN= *_i64(a,uint32(cE)+16)
if xN!=f5{goto af
}
if cF==0{goto af
}
lb= *_i32(a,uint32(cF)+16)
tT= *_i32(a,uint32(q)+16)
if lb!=tT{goto af
}
tU=Fn37983(m,cF+20,q+20,lb)
a=m.M
if tU==0{eZ=cE
goto bl
}
af:lc= *_i32(a,uint32(cE)+12)
if lc== -1{goto gi
}
eY=lc+eW
ld= *_i32(a,uint32(eY)+24)
if ld!=q{cE=eY
cF=ld
goto gh
}
eZ=eY
bl:bc=eZ
bm:if bc!=0{goto gj
}
t3=int32(*_u8(a,uint32(at)+9))
if t3!=0{goto gk
}
gl:t5=Fn13285(m,c,q,at)
a=m.M
t6=m.ExcPending
if t6!=0{goto a
}
gm:aM=A+1
y:uc=int32(*_u8(a,uint32(q)+4))
if uc&64!=0{O=aM
goto f
}
ud= *_i32(a,uint32(q))
lh=ud-1
*_i32(a,uint32(q))=lh
if lh!=0{O=aM
goto f
}
Fn11415(m,q)
a=m.M
ue=m.ExcPending
if ue!=0{goto a
}
O=aM
goto f
ej:bx=0
goto aX
el:bx=0
goto aX
em:ts=int32(*_u8(a,uint32(bx)+8))
if ts!=12{goto G
}
eO= *_i32(a,uint32(bx))
tt=int32(*_u8(a,uint32(eO)+8))
if tt!=0{goto G
}
kH= *_i32(a,uint32(F)+8)
if kH&65280==0{cz=F
goto bn
}
if kH&255==10{goto gn
}
eP=F
gp:kK= *_i32(a,uint32(eP))
tv= *_i32(a,uint32(kK))
*_i32(a,uint32(kK))=tv+1
cz=eP
bn:xK= *_i64(a,uint32(cz))
tw= *_i32(a,uint32(cz)+8)
*_i32(a,uint32(eO)+8)=tw
*_i64(a,uint32(eO))=xK
goto ev
gn:kI= *_i32(a,uint32(F))
kJ=kI+8
tu=int32(*_u8(a,uint32(kI)+17))
if tu==0{cz=kJ
goto bn
}
eP=kJ
goto gp
en:kN=1
kO=aV-kN
cA=0
gq:kP=C+cA
kQ=int32(*_u8(a,uint32(kP+21)))
ty= *_i32(a,uint32(int32(uint32(kQ)>>3)&28)+uint32(_consts[22]))
if int32(uint32(ty)>>(uint(kQ)%32))&1==0{O=A
goto f
}
kR=int32(*_u8(a,uint32(kP+22)))
tz= *_i32(a,uint32(int32(uint32(kR)>>3)&28)+uint32(_consts[22]))
if int32(uint32(tz)>>(uint(kR)%32))&1==0{O=A
goto f
}
kS=cA+2
if kO&-2!=kS{cA=kS
goto gq
}
if kO&kN==0{goto aY
}
kT=cA+3
goto eo
ep:eR=0
if aV==eR{eV=eR
goto bo
}
eS=kM
eT=eQ+20
kV=aV
gr:kW=int32(*_u8(a,uint32(eS)))
kX=int32(*_u8(a,uint32(eT)))
if kW==kX{goto gs
}
eV=kW-kX
bo:if eV==0{goto G
}
goto eq
gs:eU=1
kY=kV-eU
if kY!=0{eS=eS+eU
eT=eT+eU
kV=kY
goto gr
}
eV=eR
goto bo
er:tE= *_i32(a,uint32(F))
cB=tE+8
goto es
et:kZ= *_i32(a,uint32(cB))
tG= *_i32(a,uint32(kZ))
*_i32(a,uint32(kZ))=tG+1
goto eu
ga:k1=1
k2=cC-k1
cD=0
gt:k3=cD+q
k4=int32(*_u8(a,uint32(k3+21)))
tN= *_i32(a,uint32(int32(uint32(k4)>>3)&28)+uint32(_consts[22]))
if int32(uint32(tN)>>(uint(k4)%32))&1==0{aM=A
goto y
}
k5=int32(*_u8(a,uint32(k3+22)))
tO= *_i32(a,uint32(int32(uint32(k5)>>3)&28)+uint32(_consts[22]))
if int32(uint32(tO)>>(uint(k5)%32))&1==0{aM=A
goto y
}
k6=cD+2
if k2&-2!=k6{cD=k6
goto gt
}
if k2&k1==0{goto bk
}
k7=cD+3
goto gb
gc:tR= *_i32(a,uint32(F))
at=tR+8
goto gd
bp:t8= *(*int32)(unsafe.Add(a,_consts[25]))
if t8==0{goto gm
}
f6= -1
t9=int32(*_u8(a,uint32(q)+4))
if t9&64!=0{e=l1
f=f6
d=b
goto b
}
ua= *_i32(a,uint32(q))
lg=ua-1
*_i32(a,uint32(q))=lg
if lg!=0{e=l1
f=f6
d=b
goto b
}
Fn11415(m,q)
a=m.M
ub=m.ExcPending
if ub!=0{goto a
}
e=l1
f=f6
d=b
goto b
gu:Fn11623(m,e0,at)
a=m.M
t7=m.ExcPending
if t7!=0{goto a
}
goto bp
ge:xL=Fn13772(m,q)
a=m.M
xM= *_i64(a,uint32(q)+8)
f5=xM
goto gf
gg:bc=0
goto bm
gi:bc=0
goto bm
gj:tV=int32(*_u8(a,uint32(bc)+8))
if tV==12{goto gv
}
cG=bc
gw:tX=int32(*_u8(a,uint32(at)+9))
if tX!=0{goto gx
}
gy:tZ=int32(*_u8(a,uint32(cG)+8))
if tZ==10{goto gz
}
cH=cG
gA:Fn13804(m,cH)
a=m.M
t1=m.ExcPending
if t1!=0{goto a
}
xO= *_i64(a,uint32(at))
t2= *_i32(a,uint32(at)+8)
*_i32(a,uint32(cH)+8)=t2
*_i64(a,uint32(cH))=xO
goto bp
gv:tW= *_i32(a,uint32(bc))
cG=tW
goto gw
gx:le= *_i32(a,uint32(at))
tY= *_i32(a,uint32(le))
*_i32(a,uint32(le))=tY+1
goto gy
gz:e0= *_i32(a,uint32(cG))
t0= *_i32(a,uint32(e0)+24)
if t0!=0{goto gu
}
cH=e0+8
goto gA
gk:lf= *_i32(a,uint32(at))
t4= *_i32(a,uint32(lf))
*_i32(a,uint32(lf))=t4+1
goto gl
ed:by=0
goto aT
ef:by=0
goto aT
aU:up= *_i32(a,uint32(g)+16)
uq= *_i32(a,uint32(aG)+16)
r=Fn13786(m,g+20,up,9155648,1,aG+20,uq)
a=m.M
ur=m.ExcPending
if ur!=0{goto a
}
cL= *_i32(a,uint32(r)+16)
if cL==0{aN=ah
goto z
}
lu=int32(*_u8(a,uint32(r)+20))
us= *_i32(a,uint32(int32(uint32(lu)>>3)&28)+uint32(_consts[21]))
if int32(uint32(us)>>(uint(lu)%32))&1==0{aN=ah
goto z
}
if cL==1{goto bq
}
if cL!=2{goto gB
}
lB=1
gC:lC=int32(*_u8(a,uint32(lB+(r+20))))
uv= *_i32(a,uint32(int32(uint32(lC)>>3)&28)+uint32(_consts[22]))
if int32(uint32(uv)>>(uint(lC)%32))&1==0{aN=ah
goto z
}
bq:uw=int32(*_u8(a,uint32(ad)+8))
if uw==10{goto gD
}
au=ad
gE:n5= *_i64(a,uint32(r)+8)
if n5==0{goto gF
}
f8=n5
gG:e7= *_i32(a,uint32(c)+16)
uy= *_i32(a,uint32(c)+12)
lD= *_i32(a,uint32(e7+(uy|base.I32_wrap_i64(f8))<<2))
if lD== -1{goto gH
}
e8=lD+e7
lE= *_i32(a,uint32(e8)+24)
if lE==r{fa=e8
goto br
}
cN=e8
cO=lE
gI:xT= *_i64(a,uint32(cN)+16)
if xT!=f8{goto ag
}
if cO==0{goto ag
}
lF= *_i32(a,uint32(cO)+16)
uz= *_i32(a,uint32(r)+16)
if lF!=uz{goto ag
}
uA=Fn37983(m,cO+20,r+20,lF)
a=m.M
if uA==0{fa=cN
goto br
}
ag:lG= *_i32(a,uint32(cN)+12)
if lG== -1{goto gJ
}
e9=lG+e7
lH= *_i32(a,uint32(e9)+24)
if lH!=r{cN=e9
cO=lH
goto gI
}
fa=e9
br:bd=fa
bs:if bd!=0{goto gK
}
uJ=int32(*_u8(a,uint32(au)+9))
if uJ!=0{goto gL
}
gM:uL=Fn13285(m,c,r,au)
a=m.M
uM=m.ExcPending
if uM!=0{goto a
}
gN:aN=ah+1
z:uS=int32(*_u8(a,uint32(r)+4))
if uS&64!=0{aO=aN
goto r
}
uT= *_i32(a,uint32(r))
lL=uT-1
*_i32(a,uint32(r))=lL
if lL!=0{aO=aN
goto r
}
Fn11415(m,r)
a=m.M
uU=m.ExcPending
if uU!=0{goto a
}
aO=aN
goto r
eg:lr= *_i32(a,uint32(ad))
ls=lr+8
um=int32(*_u8(a,uint32(lr)+17))
if um==0{cK=ls
goto aV
}
e6=ls
goto eh
gB:lv=1
lw=cL-lv
cM=0
gO:lx=cM+r
ly=int32(*_u8(a,uint32(lx+21)))
ut= *_i32(a,uint32(int32(uint32(ly)>>3)&28)+uint32(_consts[22]))
if int32(uint32(ut)>>(uint(ly)%32))&1==0{aN=ah
goto z
}
lz=int32(*_u8(a,uint32(lx+22)))
uu= *_i32(a,uint32(int32(uint32(lz)>>3)&28)+uint32(_consts[22]))
if int32(uint32(uu)>>(uint(lz)%32))&1==0{aN=ah
goto z
}
lA=cM+2
if lw&-2!=lA{cM=lA
goto gO
}
if lw&lv==0{goto bq
}
lB=cM+3
goto gC
gD:ux= *_i32(a,uint32(ad))
au=ux+8
goto gE
bt:uO= *(*int32)(unsafe.Add(a,_consts[25]))
if uO==0{goto gN
}
f9= -1
uP=int32(*_u8(a,uint32(r)+4))
if uP&64!=0{e=l1
f=f9
d=b
goto b
}
uQ= *_i32(a,uint32(r))
lK=uQ-1
*_i32(a,uint32(r))=lK
if lK!=0{e=l1
f=f9
d=b
goto b
}
Fn11415(m,r)
a=m.M
uR=m.ExcPending
if uR!=0{goto a
}
e=l1
f=f9
d=b
goto b
gP:Fn11623(m,fb,au)
a=m.M
uN=m.ExcPending
if uN!=0{goto a
}
goto bt
gF:xR=Fn13772(m,r)
a=m.M
xS= *_i64(a,uint32(r)+8)
f8=xS
goto gG
gH:bd=0
goto bs
gJ:bd=0
goto bs
gK:uB=int32(*_u8(a,uint32(bd)+8))
if uB==12{goto gQ
}
cP=bd
gR:uD=int32(*_u8(a,uint32(au)+9))
if uD!=0{goto gS
}
gT:uF=int32(*_u8(a,uint32(cP)+8))
if uF==10{goto gU
}
cQ=cP
gV:Fn13804(m,cQ)
a=m.M
uH=m.ExcPending
if uH!=0{goto a
}
xU= *_i64(a,uint32(au))
uI= *_i32(a,uint32(au)+8)
*_i32(a,uint32(cQ)+8)=uI
*_i64(a,uint32(cQ))=xU
goto bt
gQ:uC= *_i32(a,uint32(bd))
cP=uC
goto gR
gS:lI= *_i32(a,uint32(au))
uE= *_i32(a,uint32(lI))
*_i32(a,uint32(lI))=uE+1
goto gT
gU:fb= *_i32(a,uint32(cP))
uG= *_i32(a,uint32(fb)+24)
if uG!=0{goto gP
}
cQ=fb+8
goto gV
gL:lJ= *_i32(a,uint32(au))
uK= *_i32(a,uint32(lJ))
*_i32(a,uint32(lJ))=uK+1
goto gM
gW:e=l1
f=ao
d=b
goto b
j:mc=ak+32
if mc!=lO+lN<<5{an=ao
ak=mc
goto cP
}
goto gW
cQ:lQ=1
lR=aW-lQ
cR=0
gX:lS=cR+G
lT=int32(*_u8(a,uint32(lS+21)))
uY= *_i32(a,uint32(int32(uint32(lT)>>3)&28)+uint32(_consts[22]))
if int32(uint32(uY)>>(uint(lT)%32))&1==0{ao=an
goto j
}
lU=int32(*_u8(a,uint32(lS+22)))
uZ= *_i32(a,uint32(int32(uint32(lU)>>3)&28)+uint32(_consts[22]))
if int32(uint32(uZ)>>(uint(lU)%32))&1==0{ao=an
goto j
}
lV=cR+2
if lR&-2!=lV{cR=lV
goto gX
}
if lR&lQ==0{goto ay
}
lW=cR+3
goto cR
bu:fj= *_i32(a,uint32(c)+16)
u4= *_i32(a,uint32(c)+12)
n6= *_i64(a,uint32(G)+8)
l5= *_i32(a,uint32(fj+(u4|base.I32_wrap_i64(n6))<<2))
if l5== -1{goto gY
}
fk=l5+fj
l6= *_i32(a,uint32(fk)+24)
if l6==G{fm=fk
goto bv
}
cS=fk
cT=l6
gZ:xV= *_i64(a,uint32(cS)+16)
if xV!=n6{goto ah
}
if cT==0{goto ah
}
l7= *_i32(a,uint32(cT)+16)
u5= *_i32(a,uint32(G)+16)
if l7!=u5{goto ah
}
u6=Fn37983(m,cT+20,G+20,l7)
a=m.M
if u6==0{fm=cS
goto bv
}
ah:l8= *_i32(a,uint32(cS)+12)
if l8== -1{goto g0
}
fl=l8+fj
l9= *_i32(a,uint32(fl)+24)
if l9!=G{cS=fl
cT=l9
goto gZ
}
fm=fl
bv:be=fm
bw:if be!=0{goto g1
}
vk=int32(*_u8(a,uint32(ak)+8))
if vk==10{goto g2
}
cW=ak
g3:vm=int32(*_u8(a,uint32(cW)+9))
if vm!=0{goto g4
}
g5:vo=Fn13285(m,c,G,cW)
a=m.M
vp=m.ExcPending
if vp!=0{goto a
}
g6:ao=an+1
goto j
cS:u2= *_i32(a,uint32(fd)+16)
if aW!=u2{goto bu
}
fe=0
if aW==fe{fi=fe
goto bx
}
ff=fc
fg=fd+20
lY=aW
g7:lZ=int32(*_u8(a,uint32(ff)))
l2=int32(*_u8(a,uint32(fg)))
if lZ==l2{goto g8
}
fi=lZ-l2
bx:if fi!=0{goto bu
}
goto cT
g8:fh=1
l3=lY-fh
if l3!=0{ff=ff+fh
fg=fg+fh
lY=l3
goto g7
}
fi=fe
goto bx
by:vr= *(*int32)(unsafe.Add(a,_consts[25]))
if vr==0{goto g6
}
e=l1
f= -1
d=b
goto b
g9:Fn11623(m,fn,bf)
a=m.M
vq=m.ExcPending
if vq!=0{goto a
}
goto by
gY:be=0
goto bw
g0:be=0
goto bw
g1:u7=int32(*_u8(a,uint32(be)+8))
if u7==12{goto ha
}
cU=be
hb:u9= *_i32(a,uint32(G)+16)
if u9==7{goto hc
}
hd:vc=int32(*_u8(a,uint32(ak)+8))
if vc==10{goto he
}
bf=ak
hf:ve=int32(*_u8(a,uint32(bf)+9))
if ve!=0{goto hg
}
hh:vg=int32(*_u8(a,uint32(cU)+8))
if vg==10{goto hi
}
cV=cU
hj:Fn13804(m,cV)
a=m.M
vi=m.ExcPending
if vi!=0{goto a
}
xW= *_i64(a,uint32(bf))
vj= *_i32(a,uint32(bf)+8)
*_i32(a,uint32(cV)+8)=vj
*_i64(a,uint32(cV))=xW
goto by
ha:u8= *_i32(a,uint32(be))
cU=u8
goto hb
hc:va= *_i32(a,uint32(fc))
vb= *_i32(a,uint32(G+23))
if va^1112493127|(vb^1397506370)==0{ao=an
goto j
}
goto hd
he:vd= *_i32(a,uint32(ak))
bf=vd+8
goto hf
hg:ma= *_i32(a,uint32(bf))
vf= *_i32(a,uint32(ma))
*_i32(a,uint32(ma))=vf+1
goto hh
hi:fn= *_i32(a,uint32(cU))
vh= *_i32(a,uint32(fn)+24)
if vh!=0{goto g9
}
cV=fn+8
goto hj
g2:vl= *_i32(a,uint32(ak))
cW=vl+8
goto g3
g4:mb= *_i32(a,uint32(cW))
vn= *_i32(a,uint32(mb))
*_i32(a,uint32(mb))=vn+1
goto g5
cx:mh=1
mi=aX-mh
cX=0
hk:mj=cX+U
mk=int32(*_u8(a,uint32(mj+21)))
vw= *_i32(a,uint32(int32(uint32(mk)>>3)&28)+uint32(_consts[22]))
if int32(uint32(vw)>>(uint(mk)%32))&1==0{Q=P
goto d
}
ml=int32(*_u8(a,uint32(mj+22)))
vx= *_i32(a,uint32(int32(uint32(ml)>>3)&28)+uint32(_consts[22]))
if int32(uint32(vx)>>(uint(ml)%32))&1==0{Q=P
goto d
}
mm=cX+2
if mi&-2!=mm{cX=mm
goto hk
}
if mi&mh==0{goto au
}
mn=cX+3
goto cy
cz:fp=0
if aX==fp{ft=fp
goto bz
}
fq=mg
fr=fo+20
mp=aX
hl:mq=int32(*_u8(a,uint32(fq)))
mr=int32(*_u8(a,uint32(fr)))
if mq==mr{goto hm
}
ft=mq-mr
bz:if ft==0{Q=P
goto d
}
goto cA
hm:fs=1
ms=mp-fs
if ms!=0{fq=fq+fs
fr=fr+fs
mp=ms
goto hl
}
ft=fp
goto bz
cB:bz=0
goto aw
cD:bz=0
goto aw
cE:vE=int32(*_u8(a,uint32(bz)+8))
if vE!=12{Q=P
goto d
}
fy= *_i32(a,uint32(bz))
vF=int32(*_u8(a,uint32(fy)+8))
if vF!=0{Q=P
goto d
}
vG=int32(*_u8(a,uint32(w)+8))
if vG==10{goto hn
}
bg=Fn11437(m)
a=m.M
vJ=m.ExcPending
if vJ!=0{goto a
}
*_i64(a,uint32(bg))=111669149698
xY= *_i64(a,uint32(w))
vK= *_i32(a,uint32(w)+8)
*_i32(a,uint32(bg)+24)=0
*_i32(a,uint32(bg)+16)=vK
*_i64(a,uint32(bg)+8)=xY
*_i32(a,uint32(w)+8)=778
*_i32(a,uint32(w))=bg
mz=bg
ho: *_i32(a,uint32(fy)+8)=778
*_i32(a,uint32(fy))=mz
goto cH
hn:my= *_i32(a,uint32(w))
vH= *_i32(a,uint32(my))
*_i32(a,uint32(my))=vH+1
vI= *_i32(a,uint32(w))
mz=vI
goto ho
cF:mA= *_i32(a,uint32(w))
vM= *_i32(a,uint32(mA))
*_i32(a,uint32(mA))=vM+1
goto cG
cp:l=l1
o=0
n=b
goto c
cr:I=mE
n8=base.I64_extend_i32_u(c0)
mG=c0+1
mH=H+16
goto cs
Q:Fn11415(m,fJ)
a=m.M
wD=m.ExcPending
if wD!=0{goto a
}
aA=ge
goto o
m:wo=int32(*_u8(a,uint32(H)+8))
if wo==10{goto hp
}
bB=Fn11437(m)
a=m.M
wq=m.ExcPending
if wq!=0{goto a
}
*_i64(a,uint32(bB))=111669149698
x1= *_i64(a,uint32(H))
wr= *_i32(a,uint32(H)+8)
*_i32(a,uint32(bB)+24)=0
*_i32(a,uint32(bB)+16)=wr
*_i64(a,uint32(bB)+8)=x1
*_i32(a,uint32(H)+8)=778
*_i32(a,uint32(H))=bB
hq:n9= *_i64(a,uint32(t)+8)
if n9==0{goto hr
}
gc=n9
hs:fF= *_i32(a,uint32(c)+16)
ws= *_i32(a,uint32(c)+12)
ni= *_i32(a,uint32(fF+(ws|base.I32_wrap_i64(gc))<<2))
if ni== -1{goto ht
}
fG=ni+fF
nj= *_i32(a,uint32(fG)+24)
if nj==t{fI=fG
goto bA
}
c6=fG
c7=nj
hu:x4= *_i64(a,uint32(c6)+16)
if x4!=gc{goto ai
}
if c7==0{goto ai
}
nk= *_i32(a,uint32(c7)+16)
wt= *_i32(a,uint32(t)+16)
if nk!=wt{goto ai
}
wu=Fn37983(m,c7+20,t+20,nk)
a=m.M
if wu==0{fI=c6
goto bA
}
ai:nl= *_i32(a,uint32(c6)+12)
if nl== -1{goto hv
}
fH=nl+fF
nm= *_i32(a,uint32(fH)+24)
if nm!=t{c6=fH
c7=nm
goto hu
}
fI=fH
bA:bi=fI
bB:if bi!=0{goto hw
}
wz=Fn13285(m,c,t,H)
a=m.M
wA=m.ExcPending
if wA!=0{goto a
}
hx:gd=az+1
wB=int32(*_u8(a,uint32(t)+4))
if wB&64!=0{aA=gd
goto o
}
wC= *_i32(a,uint32(t))
nn=wC-1
*_i32(a,uint32(t))=nn
if nn!=0{aA=gd
goto o
}
fJ=t
ge=gd
goto Q
ct:aH= *_i32(a,uint32(I)+16)
if aH==0{goto t
}
mI=int32(*_u8(a,uint32(I)+20))
vV= *_i32(a,uint32(int32(uint32(mI)>>3)&28)+uint32(_consts[21]))
if int32(uint32(vV)>>(uint(mI)%32))&1==0{goto t
}
mJ=I+20
if aH==1{goto bC
}
if aH!=2{goto hy
}
mQ=1
hz:mR=int32(*_u8(a,uint32(mQ+mJ)))
vY= *_i32(a,uint32(int32(uint32(mR)>>3)&28)+uint32(_consts[22]))
if int32(uint32(vY)>>(uint(mR)%32))&1==0{goto t
}
bC:vZ= *(*int32)(unsafe.Add(a,_consts[24]))
fz= *_i32(a,uint32(vZ)+88)
if I==fz{goto t
}
v0= *_i32(a,uint32(fz)+16)
if aH!=v0{goto bD
}
fA=0
if aH==fA{fE=fA
goto bE
}
fB=mJ
fC=fz+20
mS=aH
hA:mT=int32(*_u8(a,uint32(fB)))
mU=int32(*_u8(a,uint32(fC)))
if mT==mU{goto hB
}
fE=mT-mU
bE:if fE!=0{goto bD
}
t:v1= *_i32(a,uint32(g)+16)
ae=Fn13786(m,mD,v1,9155648,1,I+20,aH)
a=m.M
v2=m.ExcPending
if v2!=0{goto a
}
c2= *_i32(a,uint32(ae)+16)
if c2==0{goto K
}
mW=int32(*_u8(a,uint32(ae)+20))
v3= *_i32(a,uint32(int32(uint32(mW)>>3)&28)+uint32(_consts[21]))
if int32(uint32(v3)>>(uint(mW)%32))&1==0{goto K
}
if c2==1{t=ae
goto m
}
if c2!=2{goto hC
}
m3=1
hD:m4=int32(*_u8(a,uint32(m3+(ae+20))))
v6= *_i32(a,uint32(int32(uint32(m4)>>3)&28)+uint32(_consts[22]))
if int32(uint32(v6)>>(uint(m4)%32))&1!=0{t=ae
goto m
}
K:v7=int32(*_u8(a,uint32(ae)+4))
if v7&64!=0{aA=az
goto o
}
v8= *_i32(a,uint32(ae))
m5=v8-1
*_i32(a,uint32(ae))=m5
if m5==0{fJ=ae
ge=az
goto Q
}
aA=az
goto o
bD:v9=int32(*_u8(a,uint32(I)+4))
if v9&64!=0{t=I
goto m
}
wa= *_i32(a,uint32(I))
*_i32(a,uint32(I))=wa+1
t=I
goto m
hy:mK=1
mL=aH-mK
c1=0
hE:mM=c1+I
mN=int32(*_u8(a,uint32(mM+21)))
vW= *_i32(a,uint32(int32(uint32(mN)>>3)&28)+uint32(_consts[22]))
if int32(uint32(vW)>>(uint(mN)%32))&1==0{goto t
}
mO=int32(*_u8(a,uint32(mM+22)))
vX= *_i32(a,uint32(int32(uint32(mO)>>3)&28)+uint32(_consts[22]))
if int32(uint32(vX)>>(uint(mO)%32))&1==0{goto t
}
mP=c1+2
if mL&-2!=mP{c1=mP
goto hE
}
if mL&mK==0{goto bC
}
mQ=c1+3
goto hz
hB:fD=1
mV=mS-fD
if mV!=0{fB=fB+fD
fC=fC+fD
mS=mV
goto hA
}
fE=fA
goto bE
hC:mX=1
mY=c2-mX
c3=0
hF:mZ=ae+c3
m0=int32(*_u8(a,uint32(mZ+21)))
v4= *_i32(a,uint32(int32(uint32(m0)>>3)&28)+uint32(_consts[22]))
if int32(uint32(v4)>>(uint(m0)%32))&1==0{goto K
}
m1=int32(*_u8(a,uint32(mZ+22)))
v5= *_i32(a,uint32(int32(uint32(m1)>>3)&28)+uint32(_consts[22]))
if int32(uint32(v5)>>(uint(m1)%32))&1==0{goto K
}
m2=c3+2
if mY&-2!=m2{c3=m2
goto hF
}
if mY&mX==0{t=ae
goto m
}
m3=c3+3
goto hD
cu:m8=1
m9=c4-m8
c5=0
hG:na=af+c5
nb=int32(*_u8(a,uint32(na+21)))
wj= *_i32(a,uint32(int32(uint32(nb)>>3)&28)+uint32(_consts[22]))
if int32(uint32(wj)>>(uint(nb)%32))&1==0{goto E
}
nc=int32(*_u8(a,uint32(na+22)))
wk= *_i32(a,uint32(int32(uint32(nc)>>3)&28)+uint32(_consts[22]))
if int32(uint32(wk)>>(uint(nc)%32))&1==0{goto E
}
nd=c5+2
if m9&-2!=nd{c5=nd
goto hG
}
if m9&m8==0{t=af
goto m
}
ne=c5+3
goto cv
hp:nh= *_i32(a,uint32(H))
wp= *_i32(a,uint32(nh))
*_i32(a,uint32(nh))=wp+1
goto hq
hr:x2=Fn13772(m,t)
a=m.M
x3= *_i64(a,uint32(t)+8)
gc=x3
goto hs
ht:bi=0
goto bB
hv:bi=0
goto bB
hw:wv=int32(*_u8(a,uint32(bi)+8))
if wv==12{goto hH
}
c8=bi
hI:Fn13803(m,c8)
a=m.M
wx=m.ExcPending
if wx!=0{goto a
}
wy= *_i32(a,uint32(H))
*_i32(a,uint32(c8)+8)=778
*_i32(a,uint32(c8))=wy
goto hx
hH:ww= *_i32(a,uint32(bi))
c8=ww
goto hI
b9:l=l1
o=0
n=b
goto c
cb:bC=nr
oa=base.I64_extend_i32_u(c9)
nt=c9+1
nu=J+16
goto cc
cd:nv= *_i32(a,uint32(bC)+16)
if nv==0{bm=aB
goto D
}
wI= *_i32(a,uint32(g)+16)
wJ=Fn13786(m,nq,wI,9155648,1,bC+20,nv)
a=m.M
wK=m.ExcPending
if wK!=0{goto a
}
u=wJ
goto O
ce:ny=1
nz=da-ny
db=0
hJ:nA=db+u
nB=int32(*_u8(a,uint32(nA+21)))
wT= *_i32(a,uint32(int32(uint32(nB)>>3)&28)+uint32(_consts[22]))
if int32(uint32(wT)>>(uint(nB)%32))&1==0{aP=aB
goto u
}
nC=int32(*_u8(a,uint32(nA+22)))
wU= *_i32(a,uint32(int32(uint32(nC)>>3)&28)+uint32(_consts[22]))
if int32(uint32(wU)>>(uint(nC)%32))&1==0{aP=aB
goto u
}
nD=db+2
if nz&-2!=nD{db=nD
goto hJ
}
if nz&ny==0{goto aq
}
nE=db+3
goto cf
cg:nG= *_i32(a,uint32(J))
wX= *_i32(a,uint32(nG))
*_i32(a,uint32(nG))=wX+1
goto ch
ci:x7=Fn13772(m,u)
a=m.M
x8= *_i64(a,uint32(u)+8)
gf=x8
goto cj
ck:bk=0
goto as
cm:bk=0
goto as
cn:w3=int32(*_u8(a,uint32(bk)+8))
if w3==12{goto hK
}
de=bk
hL:Fn13803(m,de)
a=m.M
w5=m.ExcPending
if w5!=0{goto a
}
w6= *_i32(a,uint32(J))
*_i32(a,uint32(de)+8)=778
*_i32(a,uint32(de))=w6
goto co
hK:w4= *_i32(a,uint32(bk))
de=w4
goto hL
}
func Fn8966(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var h,sO,sP,sQ,b,d0,sR,iI,ak,sS,sT,iJ,sU,d1,sV,sW int32
var a1,sX,bY,d2,d3,d4,iK,iL,sY,sZ,s0,iM,s1,d5,iN,iO int32
var iP,iQ,s2,d6,iR,s3,s4,c,s5,d7,iS,iT,iU,d8,d9,iV int32
var s6,iW,s7,iX,ea,iY,eb,iZ,s8,i0,i1,i2,i3,ec,ed,i4 int32
var s9,i5,ta,i6,ee,i7,ef,tb,i8,i9,tc,td,ja,te,tf,tg int32
var bZ,th,al,ti,tj,tk,tl,jb,tm,tn,to,jc,tp,jd,tq,tr int32
var eg,je,jf,ts,tt,jg,tu,tv,tw,eh,tx,ty,a2,jh,tz,ji int32
var jj,ei,ej,jk,tA,jl,tB,jm,ek,jn,el,jo,b0,H,tC,jp int32
var jq,tD,tE,jr,tF,tG,tH,b1,tI,W,tJ,tK,em,tL,js,jt int32
var tM,ju,jv,tN,v,a3,a4,jw,jx,tO,jy,jz,jA,tP,jB,tQ int32
var tR,jC,tS,jD,tT,en,eo,ep,eq,I,er,es,et,tU,jE,jF int32
var tV,tW,jG,tX,tY,tZ,a5,jH,jI,jJ,jK,jL,t0,t1,t2,jM int32
var t3,jN,t4,J,b2,jO,f,am,t5,jP,z,t6,t7,t8,jQ,t9 int32
var b3,ua,ub,jR,uc,jS,ud,jT,ue,uf,ug,jU,jV,jW,uh,ui int32
var jX,uj,uk,ul,jY,b4,um,un,jZ,j0,uo,j1,up,uq,eu,ev int32
var j2,ew,ur,ex,us,ut,j3,uu,j4,j5,b5,j6,j7,ey,b6,uv int32
var uw,ux,j8,uy,j9,ka,kb,kc,b7,uz,uA,uB,uC,kd,uD,ez int32
var ke,kf,eA,uE,kg,kh,b8,ki,a6,uF,uG,uH,kj,uI,kk,kl int32
var km,eB,uJ,uK,uL,kn,uM,ko,eC,kp,uN,kq,kr,uO,uP,ks int32
var uQ,uR,uS,a7,uT,eD,kt,uU,uV,ku,b9,uW,uX,uY,uZ,kv int32
var kw,u0,u1,u2,eE,kx,eF,u3,eG,u4,u5,ky,u6,kz,kA,eH int32
var u7,kB,u8,u9,kC,va,kD,vb,kE,vc,eI,vd,ve,vf,kF,a8 int32
var K,vg,vh,kG,vi,vj,vk,kH,kI,vl,kJ,vm,vn,vo,vp,kK int32
var vq,vr,vs,kL,vt,e,kM,vu,kN,vv,vw,A,kO,vx,vy,a9 int32
var vz,kP,kQ,vA,vB,kR,vC,vD,vE,ba,vF,vG,B,kS,kT,vH int32
var vI,kU,vJ,vK,vL,ca,vM,bb,an,vN,vO,vP,eJ,kV,eK,vQ int32
var eL,vR,vS,kW,vT,eM,kX,kY,kZ,k0,cb,vU,vV,vW,vX,k1 int32
var vY,X,eN,k2,eO,vZ,eP,v0,v1,k3,v2,k4,k5,k6,eQ,Y int32
var cc,eR,cd,v3,v4,v5,k7,v6,k8,k9,eS,ce,cf,v7,v8,v9 int32
var la,wa,lb,lc,ld,cg,wb,wc,wd,we,le,wf,ch,eT,wg,ao int32
var wh,wi,wj,wk,lf,wl,lg,lh,eU,ci,wm,wn,wo,li,wp,lj int32
var lk,ll,cj,lm,ln,lo,lp,wq,wr,lq,ws,wt,wu,bc,bd,lr int32
var eV,wv,eW,ww,wx,ls,wy,lt,lu,lv,lw,wz,wA,wB,wC,wD int32
var wE,eX,lx,eY,wF,eZ,wG,wH,ly,wI,lz,lA,lB,wJ,wK,e0 int32
var lC,e1,wL,e2,wM,wN,lD,wO,e3,lE,lF,e4,lG,wP,lH,lI int32
var wQ,wR,lJ,wS,wT,wU,be,e5,wV,e6,lK,wW,wX,ck,lL,bf int32
var wY,lM,cl,lN,e7,wZ,e8,w0,w1,lO,w2,cm,lP,lQ,lR,lS int32
var e9,w3,w4,w5,lT,w6,lU,lV,w7,lW,bg,lX,fa,w8,lY,cn int32
var w9,bh,xa,xb,lZ,xc,l8,xd,xe,xf,i,l9,ma,fb,L,xg int32
var xh,ap,bi,xi,mb,xj,mc,xk,aq,bj,xl,md,xm,co,q,d int32
var cp,xn,xo,me,xp,xq,t,mf,cq,mg,cr,xr,xs,cs,mh,ct int32
var fc,mi,cu,mj,cv,xt,xu,cw,mk,cx,ml,fd,mm,cy,mn,cz int32
var xv,xw,cA,mo,cB,mp,fe,mq,cC,mr,cD,xx,xy,cE,ms,cF int32
var mt,ff,mu,cG,mv,cH,xz,xA,cI,mw,cJ,mx,fg,my,cK,mz int32
var cL,xB,xC,cM,mA,cN,mB,fh,mC,cO,mD,cP,xD,xE,cQ,mE int32
var cR,mF,N,O,xF,fi,fj,mG,C,cS,fk,fl,fm,fn,mH,mI int32
var mJ,xG,fo,fp,xH,fq,xI,xJ,mK,mL,xK,u,w,D,xL,xM int32
var mM,xN,mN,Z,aa,xO,mO,cT,mP,fr,bk,ab,fs,ft,xP,fu int32
var xQ,fv,xR,mQ,mR,xS,cU,fw,mS,mT,fx,xT,bl,mU,fy,mV int32
var fz,xU,fA,xV,xW,mW,xX,fB,mX,mY,mZ,m0,bm,xY,xZ,x0 int32
var x1,m1,x2,m2,fC,cV,m3,fD,bn,ac,fE,fF,x3,fG,x4,fH int32
var x5,m4,m5,x6,cW,fI,m6,m7,fJ,x7,bo,m8,fK,m9,fL,x8 int32
var fM,x9,ya,na,yb,fN,nb,nc,nd,ne,nf,ng,yc,x,P,yd int32
var ye,yf,bp,yg,yh,ar,yi,nh,ni,nj,nk,yj,yk,fO,cX,yl int32
var bq,ym,fP,nl,fQ,nm,fR,yn,yo,nn,yp,yq,cY,no,cZ,np int32
var fS,fT,br,yr,ys,nq,yt,nr,ns,nt,nu,fU,yu,yv,yw,nv int32
var yx,nw,nx,yy,yz,yA,bs,yB,yC,ny,yD,r,E,yE,fV,nz int32
var fW,yF,fX,yG,yH,nA,yI,nB,nC,nD,nE,yJ,yK,yL,yM,yN int32
var fY,nF,fZ,yO,f0,yP,yQ,nG,yR,nH,nI,nJ,yS,yT,f1,nK int32
var f2,yU,f3,yV,yW,nL,yX,nM,c0,nN,nO,yY,yZ,nP,nQ,f4 int32
var Q,y0,y1,y2,nR,y3,nS,nT,nU,as,c1,y4,y5,y6,y7,nV int32
var y8,f5,nW,f6,nX,y9,nY,nZ,c2,n0,c3,za,zb,zc,n1,zd int32
var n2,n3,n4,at,bt,f7,ze,zf,zg,n5,zh,n6,n7,zi,zj,f8 int32
var n8,f9,zk,ga,zl,zm,n9,zn,gb,oa,ob,gc,zo,oc,od,zp int32
var zq,oe,zr,zs,zt,c4,zu,of,gd,zv,ge,og,gf,zw,gg,zx int32
var zy,oh,zz,gh,oi,oj,ok,zA,zB,gi,ol,gj,zC,gk,zD,zE int32
var om,zF,on,oo,op,zG,zH,oq,gl,or,os,zI,zJ,ot,zK,zL int32
var zM,bu,zN,zO,zP,gm,ou,gn,zQ,gp,zR,zS,ov,zT,ow,ox int32
var bv,oy,oz,zU,gq,oA,zV,oB,oC,c5,oD,bw,zW,zX,zY,oE int32
var zZ,oF,oG,oH,c6,z0,z1,z2,oI,z3,oJ,oK,z4,oL,z5,gr int32
var gs,z6,c7,gt,oM,gu,gv,z7,gw,oN,oO,z8,z9,oP,Aa,c8 int32
var gx,oQ,oR,oS,oT,gy,Ab,Ac,Ad,oU,Ae,oV,oW,Af,Ag,Ah int32
var gz,oX,oY,oZ,Ai,Aj,o0,Ak,Al,Am,au,An,Ao,Ap,o1,c9 int32
var o2,gA,Aq,gB,Ar,As,o3,At,o4,o5,bx,o6,o7,Au,gC,o8 int32
var Av,o9,pa,da,pb,by,Aw,Ax,Ay,pc,Az,pd,pe,pf,gD,AA int32
var AB,AC,pg,AD,ph,pi,AE,pj,bz,pk,gE,AF,gF,AG,AH,pl int32
var AI,pm,pn,gG,ad,AJ,po,AK,AL,db,pp,gH,AM,gI,AN,AO int32
var pq,AP,pr,dc,ps,AQ,pt,pu,gJ,dd,AR,AS,AT,pv,AU,pw int32
var px,py,gK,pz,gL,AV,gM,AW,AX,pA,AY,pB,pC,pD,AZ,de int32
var pE,A0,A1,A2,A3,A4,R,A5,A6,A7,A8,gN,A9,df,bA,gO int32
var pF,pG,pH,Ba,pI,pJ,pK,pL,pM,gP,pN,pO,pP,pQ,Bb,pR int32
var gQ,pS,bB,pT,pU,Bc,Bd,pV,Be,Bf,Bg,gR,Bh,Bi,gS,gT int32
var Bj,Bk,Bl,Bm,pW,pX,pY,gU,av,gV,aw,gW,Bn,Bo,gX,pZ int32
var p0,p1,dg,dh,Bp,Bq,Br,Bs,Bt,Bu,gY,di,bC,gZ,p2,p3 int32
var p4,Bv,p5,p6,p7,p8,p9,g0,qa,qb,qc,qd,Bw,qe,g1,qf int32
var ax,qg,dj,Bx,g2,qh,By,Bz,qi,BA,BB,qj,BC,g3,bD,g4 int32
var dk,qk,BD,g5,BE,ql,g6,BF,BG,BH,BI,S,bE,BJ,qm,g7 int32
var BK,BL,BM,BN,BO,g8,BP,qn,k,BQ,g9,BR,BS,BT,qo,BU int32
var BV,BW,BX,BY,qp,qq,qr,qs,qt,bF,qu,dl,ha,qv,BZ,hb int32
var qw,qx,qy,qz,dm,qA,hc,bG,B0,dn,hd,qB,he,B1,hf,B2 int32
var B3,qC,B4,qD,qE,qF,B5,B6,B7,y,B8,qG,B9,Ca,Cb,Cc int32
var Cd,qH,qI,Ce,do,Cf,Cg,Ch,qJ,Ci,o,qK,qL,qM,hg,ay int32
var hh,az,hi,Cj,Ck,hj,qN,qO,qP,dp,dq,Cl,Cm,Cn,qQ,qR int32
var hk,aA,hl,aB,hm,Co,Cp,hn,qS,qT,qU,dr,ds,Cq,Cr,Cs int32
var qV,qW,ho,aC,hp,aD,hq,Ct,Cu,hr,qX,qY,qZ,dt,du,Cv int32
var Cw,Cx,q0,q1,hs,aE,ht,aF,hu,Cy,Cz,hv,q2,q3,q4,dv int32
var dw,CA,CB,CC,CD,ae,dx,CE,q5,CF,CG,CH,q6,CI,aG,CJ int32
var CK,CL,hw,q7,bH,CM,CN,CO,CP,CQ,CR,CS,CT,CU,CV,CW int32
var q8,CX,CY,CZ,q9,C0,C1,ra,C2,C3,C4,C5,rb,C6,C7,C8 int32
var C9,Da,hx,T,Db,p,Dc,Dd,De,hy,hz,af,Df,rc,rd,re int32
var hA,hB,rf,Dg,rg,Dh,rh,hC,ri,hD,hE,hF,ag,Di,rj,rk int32
var rl,hG,hH,rm,Dj,rn,Dk,ro,hI,rp,hJ,F,Dl,dy,rq,rr int32
var hK,aH,hL,aI,hM,Dm,Dn,hN,rs,rt,ru,dz,dA,Do,Dp,Dq int32
var rv,rw,hO,aJ,hP,aK,hQ,Dr,Ds,hR,rx,ry,rz,dB,dC,Dt int32
var Du,Dv,hS,dD,rA,hT,bI,ah,hU,hV,Dw,hW,Dx,hX,Dy,rB int32
var rC,Dz,dE,hY,rD,rE,hZ,DA,h0,rF,rG,h1,rH,rI,DB,DC int32
var h2,dF,rJ,h3,bJ,ai,h4,h5,DD,h6,DE,h7,DF,rK,rL,DG int32
var dG,h8,rM,rN,h9,DH,ia,rO,rP,ib,rQ,rR,DI,DJ,ic,dH int32
var rS,id,bK,aj,ie,ig,DK,ih,DL,ii,DM,rT,rU,DN,dI,ij int32
var rV,rW,ik,DO,il,rX,rY,im,rZ,r0,DP,DQ,DR,in,r1,DS int32
var DT,bL,bM,DU,DV,io,DW,DX,r2,DY,aL,aM,aN,aO,aP,aQ int32
var aR,aS,aT,aU,aV,aW,r3,r4,r5,dJ,s,ip,aX,iq,bN,j int32
var g,ir,is,dK,it,bO,DZ,D0,r6,D1,bP,D2,D3,r7,D4,D5 int32
var r8,D6,D7,iu,D8,r9,D9,bQ,bR,sa,Ea,Eb,Ec,Ed,Ee,bS int32
var iv,sb,iw,sc,dL,sd,ix,se,dM,sf,sg,iy,sh,dN,si,U int32
var G,V,bT,Ef,dO,dP,iz,iA,sj,iB,sk,sl,iC,bU,bV,bW int32
var aY,aZ,a0,dQ,dR,sm,sn,iD,so,sp,sq,dS,dT,Eg,Eh,sr int32
var Ei,bX,Ej,Ek,ss,iE,El,Em,iF,st,En,l,n int32
var su,Eo,Ep,Eq,Er,sv,sw,Es,dU,sx,sy,Et,sz,Eu,Ev,sA int64
var Ew,Ex,Ey,Ez,dV,EA,dW,sB,sC,EB,EC,ED,EE,EF,EG,dX int64
var sD,sE,EH,EI,EJ,dY,sF,sG,EK,EL,EM,EN,EO,EP,iG,iH int64
var sH,sI,sJ,sK,sL,sM int64
var EQ,ER,dZ,ES,ET,sN float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=t7,us,uw,uA,uG,uK,u1,u4,ve,vr,vR,vV,v0,v4,v8,wc
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=wi,wn,ww,wG,wM,w0,w4,xV,xZ,x9,yn,yr,yv,yG,yP,yV
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=y1,y5,zb,zf,zl,zx,zD,zR,zX,z1,z8,Ac,Ar,Ax,AB,AG
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=AN,AS,AW,A0,BL,BX,B2,B9,Cg,CO,CQ,CS,CX,C0,C6,DW
_,_=Ec,Eh
h=0
sO=m.G0
sP=m.G4
if sO-sP<65536{goto bx
}
sQ=m.G0
b=sQ-1504
m.G0=b
su=0
*_i64(a,uint32(b)+1480)=su
d0=0
*_i32(a,uint32(b)+1324)=d0
*_u8(a,uint32(b)+1328)=uint8(d0)
*_i64(a,uint32(b)+1296)=su
if l5<=d0{goto by
}
iI=8688729
ak=0
if l4==ak{a1=ak
goto h
}
sS= *_i32(a,uint32(l4)+8)
sT=Fn37997(m,iI)
a=m.M
iJ=Fn13251(m,sS,iI,sT)
a=m.M
if iJ==0{a1=ak
goto h
}
sU= *_i32(a,uint32(iJ))
d1=Fn13251(m,sU,8547686,16)
a=m.M
if d1==0{a1=ak
goto h
}
sV=int32(*_u8(a,uint32(d1)+8))
switch sV-1{case 0:a1=ak
goto h
default:bY=ak
case 5:goto bz
}
bA:if bY==0{goto bB
}
s4=Fn37997(m,l1)
a=m.M
c=Fn9588(m,bY,l1,s4)
a=m.M
s5=m.ExcPending
if s5!=0{goto a
}
if c==0{l=b
n=h
goto b
}
d7= *_i32(a,uint32(c))
iS= *_i32(a,uint32(d7)+16)
if iS==4{goto bC
}
i0=d7
i1=iS
bD:if i1==5{goto bE
}
bF:if l4==0{goto I
}
tb= *_i32(a,uint32(l0))
i8= *_i32(a,uint32(tb)+20)
i9=8392374
tc= *_i32(a,uint32(l4)+8)
td=Fn37997(m,i8)
a=m.M
ja=Fn13251(m,tc,i8,td)
a=m.M
if ja==0{goto bG
}
te= *_i32(a,uint32(ja))
tf=Fn37997(m,i9)
a=m.M
tg=Fn13251(m,te,i9,tf)
a=m.M
bZ=tg
bH:if bZ==0{goto I
}
th=int32(*_u8(a,uint32(bZ)+8))
if th!=6{goto I
}
al= *_i32(a,uint32(bZ))
ti= *_i32(a,uint32(al)+16)
if ti!=0{goto bI
}
I:Fn9589(m,c)
a=m.M
tj=m.ExcPending
if tj!=0{goto a
}
tk=Fn11241(m,l1,l2,8,0,l4)
a=m.M
tl=m.ExcPending
if tl!=0{goto a
}
l=b
n=tk
b:m.G0=l+1504
return n
bx:base.Wasm_trap_unreachable()
for{}
by:Fn11194(m,l0,l4,l3,65,8843602,0)
a=m.M
sR=m.ExcPending
if sR==0{l=b
n=h
goto b
}
a:return 0
h:sX=Fn9587(m,a1)
a=m.M
bY=sX
goto bA
bz:sW= *_i32(a,uint32(d1))
a1=sW
goto h
bB:d2=0
d3= *(*int32)(unsafe.Add(a,_consts[23]))
if d3==d2{d6=d2
goto ah
}
d4= *_i32(a,uint32(d3)+12)
iK=int32(*_u8(a,uint32(d4)))
if iK==1{iQ=d4
goto ai
}
iL= *_i32(a,uint32(d3))
sY=int32(*_u8(a,uint32(iL)+24))
if sY&252==204{goto bJ
}
d5=d4
iN=iK
bK:switch iN-1{case 0:iQ=d5
goto ai
case 1:goto bL
default:d6=d2
}
ah:iR=d6
bM: *_i32(a,uint32(b))=iR
Fn13880(m,8714730,b)
a=m.M
s3=m.ExcPending
if s3!=0{goto a
}
l=b
n=h
goto b
ai:s2= *_i32(a,uint32(iQ)+8)
d6=s2+20
goto ah
bL:iO= *_i32(a,uint32(d5)+8)
if iO!=0{goto bN
}
iP=8749315
bO:iR=iP
goto bM
bJ:sZ= *(*int32)(unsafe.Add(a,_consts[26]))
s0= *_i32(a,uint32(iL)+16)
iM= *_i32(a,uint32(sZ+s0<<2))
s1=int32(*_u8(a,uint32(iM)))
d5=iM
iN=s1
goto bK
bN:iP=iO+20
goto bO
m:jU=0
if b2&base.B2i32(z!=jU)&am==jU{goto bP
}
*_i64(a,uint32(b)+1456)=0
if f!=0{goto bQ
}
bR:b4= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+1488)=b4
um=int32(*_u8(a,uint32(b4)+4))
if um&64!=0{goto bS
}
un= *_i32(a,uint32(b4))
*_i32(a,uint32(b4))=un+1
jZ=262
bT: *_i32(a,uint32(b)+1496)=jZ
j0= *_i32(a,uint32(z)+116)
if j0!=0{goto bU
}
j1=0
bV:Fn11245(m,j1,8785150,8935680,b+1488)
a=m.M
up=m.ExcPending
if up!=0{goto a
}
Fn13803(m,b+1488)
a=m.M
uq=m.ExcPending
if uq!=0{goto a
}
eu=1
bW:ev= *_i32(a,uint32(b)+1456)
if ev==0{goto bX
}
j2= *_i32(a,uint32(ev)+16)
ew=j2+8
ur= *_i32(a,uint32(b)+1460)
if uint32(ew)<uint32(ur){j4=ev
j5=j2
b5=ew
goto bY
}
ex=ew
bZ:us=Fn13743(m,b+1456,ex,0)
a=m.M
ut=m.ExcPending
if ut!=0{goto a
}
j3= *_i32(a,uint32(b)+1456)
uu= *_i32(a,uint32(j3)+16)
j4=j3
j5=uu
b5=ex
bY: *_i64(a,uint32(j4+j5)+20)=2329560872202948419
j6= *_i32(a,uint32(b)+1456)
*_i32(a,uint32(j6)+16)=b5
j7= *_i32(a,uint32(c)+12)
ey= *_i32(a,uint32(j7)+16)
b6=ey+b5
uv= *_i32(a,uint32(b)+1460)
if uint32(uv)<=uint32(b6){goto b0
}
j9=b5
ka=j6
b1:if ey!=0{goto b2
}
b3:kc= *_i32(a,uint32(b)+1456)
*_i32(a,uint32(kc)+16)=b6
b7=b6+1
uz= *_i32(a,uint32(b)+1460)
if uint32(uz)<=uint32(b7){goto b4
}
kd=kc
b5:uD=58
*_u8(a,uint32(kd+b7+19))=uint8(uD)
ez= *_i32(a,uint32(b)+1456)
*_i32(a,uint32(ez)+16)=b7
Es= *_i64(a,uint32(c)+16)
ke=0
*_u8(a,uint32(b)+303)=uint8(ke)
kf=ke
eA=b+272
dU=Es
b6:sx=10
sy=base.I64_div_u_s(dU,sx)
uE=base.I32_wrap_i64(dU-sy*sx)|48
*_u8(a,uint32(eA+30))=uint8(uE)
kg=1
kh=eA-kg
b8=kf+kg
if 9<uint64(dU){kf=b8
eA=kh
dU=sy
goto b6
}
ki= *_i32(a,uint32(ez)+16)
a6=ki+b8
uF= *_i32(a,uint32(b)+1460)
if uint32(uF)<=uint32(a6){goto b7
}
kk=ez
kl=ki
b8:if b8!=0{goto b9
}
ca:km= *_i32(a,uint32(b)+1456)
*_i32(a,uint32(km)+16)=a6
eB=a6+11
uJ= *_i32(a,uint32(b)+1460)
if uint32(uJ)<=uint32(eB){goto cb
}
ko=a6
eC=km
cc: *_i32(a,uint32(eC)+16)=eB
kp=ko+eC
uN= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(kp)+27)=uN
Et= *(*int64)(unsafe.Add(a,_consts[28]))
*_i64(a,uint32(kp)+20)=Et
if f==0{goto e
}
kq=8688729
kr=8678763
uO= *_i32(a,uint32(l4)+8)
uP=Fn37997(m,kq)
a=m.M
ks=Fn13251(m,uO,kq,uP)
a=m.M
if ks==0{goto cd
}
uQ= *_i32(a,uint32(ks))
uR=Fn37997(m,kr)
a=m.M
uS=Fn13251(m,uQ,kr,uR)
a=m.M
a7=uS
ce:if a7==0{goto e
}
uT=int32(*_u8(a,uint32(a7)+8))
switch uT-6{case 0:goto cf
case 1:goto cg
default:}
e:eE= *_i32(a,uint32(b)+1456)
if eE==0{goto ch
}
kx= *_i32(a,uint32(eE)+16)
eF=kx+2
u3= *_i32(a,uint32(b)+1460)
if uint32(eF)<uint32(u3){kz=eE
kA=kx
eH=eF
goto ci
}
eG=eF
cj:u4=Fn13743(m,b+1456,eG,0)
a=m.M
u5=m.ExcPending
if u5!=0{goto a
}
ky= *_i32(a,uint32(b)+1456)
u6= *_i32(a,uint32(ky)+16)
kz=ky
kA=u6
eH=eG
ci:u7=2573
*_u16(a,uint32(kz+kA)+20)=uint16(u7)
kB= *_i32(a,uint32(b)+1456)
*_i32(a,uint32(kB)+16)=eH
u8=Fn11217(m,z,kB+20,eH)
a=m.M
u9=m.ExcPending
if u9!=0{goto a
}
kC= *_i32(a,uint32(b)+1456)
va= *_i32(a,uint32(kC)+16)
if u8==va{goto ck
}
if eu!=0{goto cl
}
cm:eI=0
Fn11194(m,l0,l4,l3,60,8392196,eI)
a=m.M
vd=m.ExcPending
if vd!=0{goto a
}
ve=Fn11207(m,z,3)
a=m.M
vf=m.ExcPending
if vf!=0{goto a
}
kF= *_i32(a,uint32(b)+1456)
if kF==0{e=eI
goto J
}
a8=kF
K=eI
cn:vg=int32(*_u8(a,uint32(a8)+4))
if vg&64!=0{goto aj
}
vh= *_i32(a,uint32(a8))
kG=vh-1
*_i32(a,uint32(a8))=kG
if kG!=0{goto aj
}
Fn11415(m,a8)
a=m.M
vi=m.ExcPending
if vi!=0{goto a
}
aj: *_i64(a,uint32(b)+1456)=0
if K==0{goto co
}
ak:vj=Fn11221(m,K,b+272,1023,0)
a=m.M
vk=m.ExcPending
if vk!=0{goto a
}
if vj!=0{goto cp
}
cq:kI= *_i32(a,uint32(K)+116)
if kI!=0{goto cr
}
kJ=0
cs:vm=Fn11254(m,K,57,0)
a=m.M
vn=m.ExcPending
if vn!=0{goto a
}
if vm<0{goto al
}
vo=Fn11255(m,K,1)
a=m.M
vp=m.ExcPending
if vp!=0{goto a
}
if vo<0{goto al
}
kL=K
ct:if eu!=0{goto cu
}
cv:e=kL
J:sz=0
*_i64(a,uint32(b)+1464)=sz
kM=0
*_i32(a,uint32(b)+1472)=kM
*_i64(a,uint32(b)+1456)=sz
vu=1
*_u8(a,uint32(b)+1465)=uint8(vu)
if e==kM{goto cw
}
if l3&32!=0{goto cx
}
A=h
cy:kO= *_i32(a,uint32(e)+100)
*_i32(a,uint32(e)+100)=kO& -13
Fn11242(m,e,l4)
a=m.M
vx=m.ExcPending
if vx!=0{goto a
}
if f==0{X=l5
goto g
}
vy= *_i32(a,uint32(l4))
if vy!=0{goto cz
}
cA:if l6&1==0{B=l5
goto am
}
kP=8688729
kQ=8542519
vA= *_i32(a,uint32(l4)+8)
vB=Fn37997(m,kP)
a=m.M
kR=Fn13251(m,vA,kP,vB)
a=m.M
if kR==0{goto cB
}
vC= *_i32(a,uint32(kR))
vD=Fn37997(m,kQ)
a=m.M
vE=Fn13251(m,vC,kQ,vD)
a=m.M
ba=vE
cC:if ba==0{B=l5
goto am
}
vF=int32(*_u8(a,uint32(ba)+8))
if vF==4{goto cD
}
Ev=Fn13641(m,ba,0)
a=m.M
vG=m.ExcPending
if vG!=0{goto a
}
sA=Ev
cE:B=base.I32_wrap_i64(sA)
am:kS=8688729
kT=9001613
vH= *_i32(a,uint32(l4)+8)
vI=Fn37997(m,kS)
a=m.M
kU=Fn13251(m,vH,kS,vI)
a=m.M
if kU==0{goto cF
}
vJ= *_i32(a,uint32(kU))
vK=Fn37997(m,kT)
a=m.M
vL=Fn13251(m,vJ,kT,vK)
a=m.M
ca=vL
cG:if ca==0{X=B
goto g
}
vM=int32(*_u8(a,uint32(ca)+8))
if vM!=6{X=B
goto g
}
bb= *_i32(a,uint32(ca))
an= *_i32(a,uint32(bb)+16)
if an==0{X=B
goto g
}
if l6&6!=2{goto K
}
switch an-3{case 0:goto cH
case 1:goto cI
default:X=B
}
g:eN= *_i32(a,uint32(b)+1296)
if eN==0{goto cJ
}
k2= *_i32(a,uint32(eN)+16)
eO=k2+4
vZ= *_i32(a,uint32(b)+1300)
if uint32(eO)<uint32(vZ){k4=eO
k5=eN
k6=k2
goto cK
}
eP=eO
cL:v0=Fn13743(m,b+1296,eP,0)
a=m.M
v1=m.ExcPending
if v1!=0{goto a
}
k3= *_i32(a,uint32(b)+1296)
v2= *_i32(a,uint32(k3)+16)
k4=eP
k5=k3
k6=v2
cK: *_i32(a,uint32(k5+k6)+20)=542393671
eQ=X
Y=k4
cM:cc= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(cc)+16)=Y
if jO!=0{goto cN
}
eS= *_i32(a,uint32(c)+24)
if eS==0{goto an
}
ce= *_i32(a,uint32(eS)+16)
if ce==0{goto an
}
cf=Y+ce
v7= *_i32(a,uint32(b)+1300)
if uint32(v7)<=uint32(cf){goto cO
}
lb=Y
lc=cc
cP:if ce==0{ch=cf
goto ao
}
ld=20
base.MemoryCopy(m,lb+lc+ld,eS+ld,ce)
ch=cf
ao:eT= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(eT)+16)=ch
wg= *_i32(a,uint32(c)+28)
if wg==0{ln=eT
goto cQ
}
ao=ch+1
wh= *_i32(a,uint32(b)+1300)
if uint32(wh)<=uint32(ao){goto cR
}
lf=eT
cS:wl=63
*_u8(a,uint32(lf+ao+19))=uint8(wl)
lg= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(lg)+16)=ao
lh= *_i32(a,uint32(c)+28)
eU= *_i32(a,uint32(lh)+16)
ci=eU+ao
wm= *_i32(a,uint32(b)+1300)
if uint32(wm)<=uint32(ci){goto cT
}
lj=ao
lk=lg
cU:if eU==0{cj=ci
goto L
}
ll=20
base.MemoryCopy(m,lj+lk+ll,lh+ll,eU)
cj=ci
L:lm= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(lm)+16)=cj
ln=lm
cQ:if f==0{e0=ln
goto ap
}
lo=8688729
lp=8740599
wq= *_i32(a,uint32(l4)+8)
wr=Fn37997(m,lo)
a=m.M
lq=Fn13251(m,wq,lo,wr)
a=m.M
if lq==0{goto cV
}
ws= *_i32(a,uint32(lq))
wt=Fn37997(m,lp)
a=m.M
wu=Fn13251(m,ws,lp,wt)
a=m.M
bc=wu
cW:bd= *_i32(a,uint32(b)+1296)
if bc!=0{goto cX
}
if bd!=0{e0=bd
goto ap
}
e2=11
cY:wM=Fn13743(m,b+1296,e2,0)
a=m.M
wN=m.ExcPending
if wN!=0{goto a
}
lD= *_i32(a,uint32(b)+1296)
wO= *_i32(a,uint32(lD)+16)
e3=lD
lE=e2
lF=wO
cZ: *_i32(a,uint32(e3)+16)=lE
e4=0
lG=e3+lF
wP= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(lG)+27)=wP
Ew= *(*int64)(unsafe.Add(a,_consts[30]))
*_i64(a,uint32(lG)+20)=Ew
if f==e4{Z=e4
aa=e4
goto M
}
c0:lH=8688729
lI=8678763
wQ= *_i32(a,uint32(l4)+8)
wR=Fn37997(m,lH)
a=m.M
lJ=Fn13251(m,wQ,lH,wR)
a=m.M
if lJ==0{goto c1
}
wS= *_i32(a,uint32(lJ))
wT=Fn37997(m,lI)
a=m.M
wU=Fn13251(m,wS,lI,wT)
a=m.M
be=wU
c2:if be==0{goto N
}
e5=0
wV=int32(*_u8(a,uint32(be)+8))
switch wV-6{case 0:goto c3
case 1:goto c4
default:Z=e5
aa=e5
}
M:xO= *_i32(a,uint32(c)+4)
if xO==0{r=Z
E=aa
goto n
}
*_i64(a,uint32(b)+272)=0
mO= *_i32(a,uint32(c)+4)
cT=mO+20
mP= *_i32(a,uint32(mO)+16)
if mP!=0{goto c5
}
fx=cT
c6:xT=0
*_u8(a,uint32(fx))=uint8(xT)
bl=fx-cT
mU= *_i32(a,uint32(c)+4)
*_i32(a,uint32(mU)+16)=bl
fy= *_i32(a,uint32(b)+272)
if fy!=0{goto c7
}
fA=bl
c8:xV=Fn13743(m,b+272,fA,0)
a=m.M
xW=m.ExcPending
if xW!=0{goto a
}
mW= *_i32(a,uint32(b)+272)
xX= *_i32(a,uint32(mW)+16)
fB=fA
mX=mW
mY=xX
c9:if bl!=0{goto da
}
db:m0= *_i32(a,uint32(b)+272)
*_i32(a,uint32(m0)+16)=fB
bm=fB+1
xY= *_i32(a,uint32(b)+276)
if uint32(xY)<=uint32(bm){goto dc
}
m1=m0
dd:x2=58
*_u8(a,uint32(bm+m1+19))=uint8(x2)
m2= *_i32(a,uint32(b)+272)
*_i32(a,uint32(m2)+16)=bm
fC= *_i32(a,uint32(c)+8)
if fC!=0{goto de
}
nf=bm
ng=m2
df:yc=0
*_u8(a,uint32(nf+ng)+20)=uint8(yc)
x= *_i32(a,uint32(b)+272)
P= *_i32(a,uint32(x)+16)
yd= *_i32(a,uint32(b)+276)
if uint32(yd)<=uint32(P){goto dg
}
ye=int32(*_u8(a,uint32(x)+4))
if ye&64!=0{goto aq
}
yf= *_i32(a,uint32(x))
if yf!=1{goto aq
}
bp=Fn11467(m,x,1,P,24)
a=m.M
yg=m.ExcPending
if yg!=0{goto a
}
*_i64(a,uint32(bp)+8)=0
*_i32(a,uint32(bp)+16)=P
yh= *_i32(a,uint32(bp)+4)
*_i32(a,uint32(bp)+4)=yh& -513
fO=bp
ar: *_i32(a,uint32(b)+276)=P
cX=fO
dh: *_i32(a,uint32(b)+272)=0
yl= *_i32(a,uint32(cX)+16)
bq=Fn8685(m,cX+20,yl)
a=m.M
ym=m.ExcPending
if ym!=0{goto a
}
fP= *_i32(a,uint32(b)+1296)
if fP==0{goto di
}
nl= *_i32(a,uint32(fP)+16)
fQ=nl+21
nm= *_i32(a,uint32(b)+1300)
if uint32(fQ)<uint32(nm){cY=fP
no=nl
cZ=fQ
np=nm
goto dj
}
fR=fQ
dk:yn=Fn13743(m,b+1296,fR,0)
a=m.M
yo=m.ExcPending
if yo!=0{goto a
}
nn= *_i32(a,uint32(b)+1296)
yp= *_i32(a,uint32(nn)+16)
yq= *_i32(a,uint32(b)+1300)
cY=nn
no=yp
cZ=fR
np=yq
dj: *_i32(a,uint32(cY)+16)=cZ
fS=cY+no
Ex= *(*int64)(unsafe.Add(a,_consts[31]))
*_i64(a,uint32(fS)+33)=Ex
Ey= *(*int64)(unsafe.Add(a,_consts[32]))
*_i64(a,uint32(fS)+28)=Ey
Ez= *(*int64)(unsafe.Add(a,_consts[33]))
*_i64(a,uint32(fS)+20)=Ez
fT= *_i32(a,uint32(bq)+16)
br=fT+cZ
if uint32(np)<=uint32(br){goto dl
}
nr=cY
ns=cZ
dm:if fT!=0{goto dn
}
do:nu= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(nu)+16)=br
fU=br+2
yu= *_i32(a,uint32(b)+1300)
if uint32(yu)<=uint32(fU){goto dp
}
nw=nu
nx=br
dq:yy=2573
*_u16(a,uint32(nw+nx)+20)=uint16(yy)
yz= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(yz)+16)=fU
if f==0{goto as
}
yA= *_i32(a,uint32(l4))
if yA==0{goto as
}
bs=0
Fn11210(m,l4,3,bs,bs,bs,bs,bs)
a=m.M
yB=m.ExcPending
if yB!=0{goto a
}
as:Fn11415(m,cX)
a=m.M
yC=m.ExcPending
if yC!=0{goto a
}
ny= *_i32(a,uint32(bq)+4)
if ny&64!=0{r=Z
E=aa
goto n
}
if ny&128!=0{goto dr
}
Fn11415(m,bq)
a=m.M
yD=m.ExcPending
if yD!=0{goto a
}
r=Z
E=aa
n:if r&8!=0{goto at
}
yE= *(*int32)(unsafe.Add(a,_consts[34]))
if yE==0{goto at
}
fV= *_i32(a,uint32(b)+1296)
if fV==0{goto ds
}
nz= *_i32(a,uint32(fV)+16)
fW=nz+6
yF= *_i32(a,uint32(b)+1300)
if uint32(fW)<uint32(yF){nB=fV
nC=fW
nD=nz
goto dt
}
fX=fW
du:yG=Fn13743(m,b+1296,fX,0)
a=m.M
yH=m.ExcPending
if yH!=0{goto a
}
nA= *_i32(a,uint32(b)+1296)
yI= *_i32(a,uint32(nA)+16)
nB=nA
nC=fX
nD=yI
dt:nE=nB+nD
yJ=int32(*(*uint16)(unsafe.Add(a,_consts[35])))
*_u16(a,uint32(nE)+24)=uint16(yJ)
yK= *(*int32)(unsafe.Add(a,_consts[36]))
*_i32(a,uint32(nE)+20)=yK
yL= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(yL)+16)=nC
yM= *(*int32)(unsafe.Add(a,_consts[34]))
Fn8970(m,b+1296,yM,8773494)
a=m.M
yN=m.ExcPending
if yN!=0{goto a
}
fY= *_i32(a,uint32(b)+1296)
if fY==0{goto dv
}
nF= *_i32(a,uint32(fY)+16)
fZ=nF+2
yO= *_i32(a,uint32(b)+1300)
if uint32(fZ)<uint32(yO){nH=fY
nI=fZ
nJ=nF
goto dw
}
f0=fZ
dx:yP=Fn13743(m,b+1296,f0,0)
a=m.M
yQ=m.ExcPending
if yQ!=0{goto a
}
nG= *_i32(a,uint32(b)+1296)
yR= *_i32(a,uint32(nG)+16)
nH=nG
nI=f0
nJ=yR
dw:yS=2573
*_u16(a,uint32(nH+nJ)+20)=uint16(yS)
yT= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(yT)+16)=nI
at:if r&2==0{goto dy
}
dz:if r&64==0{goto dA
}
dB:if f==0{goto au
}
oc=8688729
od=8493856
zp= *_i32(a,uint32(l4)+8)
zq=Fn37997(m,oc)
a=m.M
oe=Fn13251(m,zp,oc,zq)
a=m.M
if oe==0{goto dC
}
zr= *_i32(a,uint32(oe))
zs=Fn37997(m,od)
a=m.M
zt=Fn13251(m,zr,od,zs)
a=m.M
c4=zt
dD:if c4==0{goto au
}
zu=int32(*_u8(a,uint32(c4)+8))
if zu==6{of=c4
goto dE
}
au:of=28009936
dE:if r&1!=0{goto O
}
gd= *_i32(a,uint32(of))
if gd==0{goto O
}
zv= *_i32(a,uint32(gd)+16)
if zv==0{goto O
}
ge= *_i32(a,uint32(b)+1296)
if ge==0{goto dF
}
og= *_i32(a,uint32(ge)+16)
gf=og+12
zw= *_i32(a,uint32(b)+1300)
if uint32(gf)<uint32(zw){gh=ge
oi=gf
oj=og
goto dG
}
gg=gf
dH:zx=Fn13743(m,b+1296,gg,0)
a=m.M
zy=m.ExcPending
if zy!=0{goto a
}
oh= *_i32(a,uint32(b)+1296)
zz= *_i32(a,uint32(oh)+16)
gh=oh
oi=gg
oj=zz
dG: *_i32(a,uint32(gh)+16)=oi
ok=gh+oj
zA= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(ok)+28)=zA
ED= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(ok)+20)=ED
Fn8970(m,b+1296,gd,8494042)
a=m.M
zB=m.ExcPending
if zB!=0{goto a
}
gi= *_i32(a,uint32(b)+1296)
if gi==0{goto dI
}
ol= *_i32(a,uint32(gi)+16)
gj=ol+2
zC= *_i32(a,uint32(b)+1300)
if uint32(gj)<uint32(zC){on=gi
oo=gj
op=ol
goto dJ
}
gk=gj
dK:zD=Fn13743(m,b+1296,gk,0)
a=m.M
zE=m.ExcPending
if zE!=0{goto a
}
om= *_i32(a,uint32(b)+1296)
zF= *_i32(a,uint32(om)+16)
on=om
oo=gk
op=zF
dJ:zG=2573
*_u16(a,uint32(on+op)+20)=uint16(zG)
zH= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(zH)+16)=oo
O:oq=l6&5
if E!=0{goto dL
}
gz=r
dM:oX=0
if base.B2i32(oq==oX)|base.B2i32(f==oX)!=0{goto o
}
oY=8688729
oZ=8483064
Ai= *_i32(a,uint32(l4)+8)
Aj=Fn37997(m,oY)
a=m.M
o0=Fn13251(m,Ai,oY,Aj)
a=m.M
if o0==0{goto dN
}
Ak= *_i32(a,uint32(o0))
Al=Fn37997(m,oZ)
a=m.M
Am=Fn13251(m,Ak,oZ,Al)
a=m.M
au=Am
dO:if au==0{goto o
}
An=int32(*_u8(a,uint32(au)+8))
if An!=6{goto o
}
Ao= *_i32(a,uint32(au))
Ap= *_i32(a,uint32(Ao)+16)
if Ap==0{goto o
}
o1=16
c9= *_i32(a,uint32(b)+1296)
if gz&o1==0{goto dP
}
bz=c9
dQ:if gz&32==0{goto dR
}
db=bz
dS:if db==0{goto dT
}
pp= *_i32(a,uint32(db)+16)
gH=pp+2
AM= *_i32(a,uint32(b)+1300)
if uint32(gH)<uint32(AM){pr=pp
dc=gH
ps=db
goto dU
}
gI=gH
dV:AN=Fn13743(m,b+1296,gI,0)
a=m.M
AO=m.ExcPending
if AO!=0{goto a
}
pq= *_i32(a,uint32(b)+1296)
AP= *_i32(a,uint32(pq)+16)
pr=AP
dc=gI
ps=pq
dU:AQ=2573
*_u16(a,uint32(pr+ps)+20)=uint16(AQ)
pt= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(pt)+16)=dc
pu= *_i32(a,uint32(au))
gJ= *_i32(a,uint32(pu)+16)
dd=gJ+dc
AR= *_i32(a,uint32(b)+1300)
if uint32(AR)<=uint32(dd){goto dW
}
pw=dc
px=pt
dX:if gJ==0{de=dd
goto av
}
py=20
base.MemoryCopy(m,pw+px+py,pu+py,gJ)
de=dd
av:pE= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(pE)+16)=de
A0=Fn11217(m,e,pE+20,de)
a=m.M
A1=m.ExcPending
if A1!=0{goto a
}
A2=int32(*_u8(a,uint32(l7)+8))
if A2==0{goto dY
}
dZ:R=kO&12
A5=Fn11213(m,e)
a=m.M
A6=m.ExcPending
if A6!=0{goto a
}
if A5!=0{goto aw
}
A7=Fn11221(m,e,b+1328,127,b+268)
a=m.M
A8=m.ExcPending
if A8!=0{goto a
}
if A7==0{goto aw
}
gN=0
A9= *_i32(a,uint32(b)+268)
if 10<=uint32(A9){goto d0
}
bB=gN
d1:if f==0{gS=gN
goto ax
}
pT=8688729
pU=8550634
Bc= *_i32(a,uint32(l4)+8)
Bd=Fn37997(m,pT)
a=m.M
pV=Fn13251(m,Bc,pT,Bd)
a=m.M
if pV==0{goto d2
}
Be= *_i32(a,uint32(pV))
Bf=Fn37997(m,pU)
a=m.M
Bg=Fn13251(m,Be,pU,Bf)
a=m.M
gR=Bg
d3:if gR==0{gS=gN
goto ax
}
Bh=Fn13668(m,gR)
a=m.M
Bi=m.ExcPending
if Bi!=0{goto a
}
gS=Bh
ax:gT=int32(uint32(l3&512)>>9)|gS
if bB==101{ax=bB
goto ay
}
if 99<uint32(bB-100){ax=bB
goto ay
}
Bj=Fn11213(m,e)
a=m.M
Bk=m.ExcPending
if Bk!=0{goto a
}
if Bj!=0{goto az
}
d4:Bl=Fn11221(m,e,b+1328,127,b+268)
a=m.M
Bm=m.ExcPending
if Bm!=0{goto a
}
if Bl==0{goto az
}
pW= *_i32(a,uint32(b)+268)
if 6<=uint32(pW){goto d5
}
d6:Bs=Fn11213(m,e)
a=m.M
Bt=m.ExcPending
if Bt!=0{goto a
}
if Bs==0{goto d4
}
az:Bu= *_i32(a,uint32(b)+268)
gY=Bu
d7:if uint32(gY)<10{g2=0
qh=gY
goto d8
}
di=b+1328|9
aA:bC=di+1
gZ=int32(*_i8(a,uint32(di)))
p2=gZ&255
if p2==32{di=bC
goto aA
}
if 4294967290<uint32(gZ-14){di=bC
goto aA
}
p3=1
switch p2-43{case 0:p4=p3
goto aB
default:case 2:goto d9
}
p5=bC-1
p6=gZ
p7=p3
ea:p8=0
p9=p6-48
if uint32(p9)<=9{goto eb
}
g1=p8
ec:if p7!=0{goto ed
}
qf=g1
ee:ax=qf
ay:qg=200
if uint32(ax-qg)<uint32(qg){goto ef
}
dj=403
if ax==dj{goto eg
}
Bx= *_i32(a,uint32(b)+268)
g2=ax
qh=Bx
d8:if qh==0{goto eh
}
ei:if f==0{goto aC
}
Bz= *_i32(a,uint32(l4))
if Bz==0{goto aC
}
qi=0
Fn11210(m,l4,9,2,b+1328,g2,qi,qi)
a=m.M
BA=m.ExcPending
if BA!=0{goto a
}
aC:g3=g2
aD:bD=g3
g4=gT
aE:dk= *_i32(a,uint32(b)+268)
if dk==0{goto aF
}
qk=b+1328+dk
BD=int32(*_u8(a,uint32(qk-1)))
if BD!=10{goto aF
}
g5=dk-1
*_i32(a,uint32(b)+268)=g5
if g5==0{goto ej
}
BE=int32(*_u8(a,uint32(qk-2)))
if BE!=13{S=g5
goto P
}
ql=dk-2
*_i32(a,uint32(b)+268)=ql
S=ql
P:bE=Fn11462(m,(S+28)&-8)
a=m.M
BJ=m.ExcPending
if BJ!=0{goto a
}
*_i32(a,uint32(bE)+16)=S
*_i64(a,uint32(bE)+8)=0
*_i64(a,uint32(bE))=94489280513
qm=bE+20
if S!=0{goto ek
}
el:g7=0
*_u8(a,uint32(S+qm))=uint8(g7)
*_i32(a,uint32(b)+280)=262
*_i32(a,uint32(b)+272)=bE
BK= *_i32(a,uint32(l7))
BL=Fn13301(m,BK,b+272)
a=m.M
BM=m.ExcPending
if BM!=0{goto a
}
BN=Fn11213(m,e)
a=m.M
BO=m.ExcPending
if BO!=0{goto a
}
if BN!=0{y=g7
goto i
}
g8=g7
em:if g8!=0{goto en
}
eo:qn=0
k=Fn11221(m,e,qn,qn,b+272)
a=m.M
BQ=m.ExcPending
if BQ!=0{goto a
}
if k==0{y=k
goto i
}
g9=int32(*_u8(a,uint32(k)))
switch g9-10{case 0:goto aG
default:case 3:goto ep
}
BT= *_i32(a,uint32(b)+1480)
if BT==0{goto eq
}
qo=0
er:BU=Fn8971(m,l0,e,l4,l3,b+1480,k,b+272,bD,l7,b+1456)
a=m.M
BV=m.ExcPending
if BV!=0{goto a
}
if BU!=0{goto aH
}
BW=int32(*_u8(a,uint32(b)+1464))
if BW&1==0{goto es
}
BX=Fn11207(m,e,3)
a=m.M
BY=m.ExcPending
if BY!=0{goto a
}
q9=k
et:aL=q9
aM=l2
aN=l3
aO=l4
aP=l6
aQ=l7
aR=b
aS=0
aT=R
aU=c
aV=f
aW=A
j:dJ=aL
s=aM
ip=aN
aX=aO
iq=aP
bN=aQ
j=aR
g=aS
ir=aT
is=aU
dK=aV
it=aW
aI:bO= *_i32(a,uint32(j)+1296)
if bO!=0{goto eu
}
ev: *_i32(a,uint32(j)+1300)=0
bP= *_i32(a,uint32(j)+1480)
if bP!=0{goto ew
}
ex: *_i32(a,uint32(j)+1484)=0
if dJ!=0{goto ey
}
ez:r8= *_i32(a,uint32(j)+1468)
if r8!=0{goto eA
}
eB:Fn9589(m,is)
a=m.M
D7=m.ExcPending
if D7!=0{goto a
}
if g!=0{goto eC
}
iF=0
st= *_i32(a,uint32(j)+1456)
if st==iF{l=j
n=iF
goto b
}
Fn11129(m,st)
a=m.M
En=m.ExcPending
if En!=0{goto a
}
l=j
n=iF
goto b
eD:Fn11415(m,J)
a=m.M
ug=m.ExcPending
if ug!=0{goto a
}
goto m
Q:Fn9589(m,c)
a=m.M
uf=m.ExcPending
if uf!=0{goto a
}
l=b
n=h
goto b
eE:Fn11415(m,I)
a=m.M
ue=m.ExcPending
if ue!=0{goto a
}
goto Q
aJ: *_i64(a,uint32(b)+1312)=sw
t5= *_i32(a,uint32(J)+16)
jP=0
z=Fn11253(m,J+20,t5,l3,2,jP,b+1304,l4,b+1324,jP)
a=m.M
t6=m.ExcPending
if t6!=0{goto a
}
if z!=0{goto eF
}
eG:jQ= *_i32(a,uint32(b)+1324)
if jQ!=0{goto eH
}
eI:jS= *_i32(a,uint32(J)+4)
if jS&64!=0{goto m
}
ud= *_i32(a,uint32(J))
jT=ud-1
*_i32(a,uint32(J))=jT
if jT!=0{goto m
}
if jS&128==0{goto eD
}
Fn38023(m,J)
a=m.M
goto m
eJ:t0=int32(*_u8(a,uint32(a5)+8))
if t0==5{goto eK
}
ER=Fn13654(m,a5)
a=m.M
t1=m.ExcPending
if t1!=0{goto a
}
dZ=ER
eL:if base.F64_gt(dZ,float64(1.844674407370955e+13))!=0{goto eM
}
sv=base.I64_trunc_sat_f64_s(dZ)
*_i64(a,uint32(b)+1304)=sv
J=I
b2=er
jO=es
f=1
am=et
sw=base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(dZ,base.F64_convert_i64_s(sv)),float64(1e+06))))
goto aJ
aK:Er= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(b)+1304)=Er
J=jH
b2=jI
jO=jJ
f=jL
am=jK
sw=0
goto aJ
aL:tU= *_i32(a,uint32(l0))
jE= *_i32(a,uint32(tU)+20)
jF=8453565
tV= *_i32(a,uint32(l4)+8)
tW=Fn37997(m,jE)
a=m.M
jG=Fn13251(m,tV,jE,tW)
a=m.M
if jG==0{goto eN
}
tX= *_i32(a,uint32(jG))
tY=Fn37997(m,jF)
a=m.M
tZ=Fn13251(m,tX,jF,tY)
a=m.M
a5=tZ
eO:if a5!=0{goto eJ
}
jH=I
jI=er
jJ=es
jK=et
jL=1
goto aK
aM:if l4!=0{I=en
er=eo
es=ep
et=eq
goto aL
}
jH=en
jI=eo
jJ=ep
jK=eq
jL=0
goto aK
k:jw=10
jx=Fn37989(m,l1,jw)
a=m.M
tO=int32(*_u8(a,uint32(jx)))
if tO==jw{goto eP
}
jy=0
eQ:if jy!=0{goto aN
}
jz=13
jA=Fn37989(m,l1,jz)
a=m.M
tP=int32(*_u8(a,uint32(jA)))
if tP==jz{goto eR
}
jB=0
eS:if jB!=0{goto aN
}
en=v
eo=a3
ep=1
eq=a4
goto aM
aO:to=Fn37992(m,l2,9510912)
a=m.M
jc=to+l2
tp=int32(*_u8(a,uint32(jc)))
if tp!=0{goto eT
}
jd=0
eU:if jd!=0{goto eV
}
eg=0
if l4==eg{a2=eg
goto aP
}
je=8688729
jf=8814336
ts= *_i32(a,uint32(l4)+8)
tt=Fn37997(m,je)
a=m.M
jg=Fn13251(m,ts,je,tt)
a=m.M
if jg==0{goto eW
}
tu= *_i32(a,uint32(jg))
tv=Fn37997(m,jf)
a=m.M
tw=Fn13251(m,tu,jf,tv)
a=m.M
eh=tw
eX:if eh==0{a2=eg
goto aP
}
tx=Fn13668(m,eh)
a=m.M
ty=m.ExcPending
if ty!=0{goto a
}
a2=tx
aP:jh= *_i32(a,uint32(c))
tz= *_i32(a,uint32(jh)+16)
if tz!=5{b0=h
goto R
}
ji=jh+20
jj=8559508
if ji==jj{goto eY
}
ei=ji
ej=jj
jk=5
eZ:tA=int32(*_u8(a,uint32(ei)))
jl=int32(*_u8(a,uint32(tA)+uint32(_consts[5])))
tB=int32(*_u8(a,uint32(ej)))
jm=int32(*_u8(a,uint32(tB)+uint32(_consts[5])))
if jl==jm{goto e0
}
el=jl-jm
aQ:if el!=0{b0=h
goto R
}
jo=1
Eo= *_i64(a,uint32(c)+16)
if Eo!=0{b0=jo
goto R
}
*_i64(a,uint32(c)+16)=443
H=jo
aR:if l4==0{goto p
}
tC= *_i32(a,uint32(l0))
jp= *_i32(a,uint32(tC)+20)
jq=8392374
tD= *_i32(a,uint32(l4)+8)
tE=Fn37997(m,jp)
a=m.M
jr=Fn13251(m,tD,jp,tE)
a=m.M
if jr==0{goto e1
}
tF= *_i32(a,uint32(jr))
tG=Fn37997(m,jq)
a=m.M
tH=Fn13251(m,tF,jq,tG)
a=m.M
b1=tH
e2:if b1==0{goto p
}
tI=int32(*_u8(a,uint32(b1)+8))
if tI!=6{goto p
}
W= *_i32(a,uint32(b1))
tJ= *_i32(a,uint32(W)+16)
if tJ==0{goto p
}
tK=int32(*_u8(a,uint32(W)+4))
if tK&64==0{goto e3
}
js=1
if a2!=0{v=W
a3=js
a4=H
goto k
}
jt=js
e4:I=W
er=jt
es=h
et=H
goto aL
bC:iT=d7+20
iU=8688729
if iT==iU{goto e5
}
d8=iT
d9=iU
iV=4
e6:s6=int32(*_u8(a,uint32(d8)))
iW=int32(*_u8(a,uint32(s6)+uint32(_consts[5])))
s7=int32(*_u8(a,uint32(d9)))
iX=int32(*_u8(a,uint32(s7)+uint32(_consts[5])))
if iW==iX{goto e7
}
eb=iW-iX
aS:if eb==0{goto aO
}
iZ= *_i32(a,uint32(c))
s8= *_i32(a,uint32(iZ)+16)
i0=iZ
i1=s8
goto bD
e5:eb=0
goto aS
e8:eb=0
goto aS
e7:ea=1
iY=iV-ea
if iY!=0{d8=d8+ea
d9=d9+ea
iV=iY
goto e6
}
goto e8
bE:i2=i0+20
i3=8559508
if i2==i3{goto e9
}
ec=i2
ed=i3
i4=5
fa:s9=int32(*_u8(a,uint32(ec)))
i5=int32(*_u8(a,uint32(s9)+uint32(_consts[5])))
ta=int32(*_u8(a,uint32(ed)))
i6=int32(*_u8(a,uint32(ta)+uint32(_consts[5])))
if i5==i6{goto fb
}
ef=i5-i6
aT:if ef==0{goto aO
}
goto bF
e9:ef=0
goto aT
fc:ef=0
goto aT
fb:ee=1
i7=i4-ee
if i7!=0{ec=ec+ee
ed=ed+ee
i4=i7
goto fa
}
goto fc
bI:jb=1
tm=int32(*_u8(a,uint32(al)+4))
if tm&64!=0{v=al
a3=jb
a4=h
goto k
}
tn= *_i32(a,uint32(al))
*_i32(a,uint32(al))=tn+1
v=al
a3=jb
a4=h
goto k
bG:bZ=0
goto bH
eT:jd=jc
goto eU
eV:Fn11194(m,l0,l4,l3,36,8563209,0)
a=m.M
tq=m.ExcPending
if tq!=0{goto a
}
Fn9589(m,c)
a=m.M
tr=m.ExcPending
if tr!=0{goto a
}
l=b
n=h
goto b
eW:eh=0
goto eX
R:Ep= *_i64(a,uint32(c)+16)
if Ep!=0{H=b0
goto aR
}
*_i64(a,uint32(c)+16)=80
H=b0
goto aR
eY:el=0
goto aQ
fd:el=0
goto aQ
e0:ek=1
jn=jk-ek
if jn!=0{ei=ei+ek
ej=ej+ek
jk=jn
goto eZ
}
goto fd
p:tM= *_i32(a,uint32(c)+12)
Eq= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+248)=Eq
*_i32(a,uint32(b)+244)=tM
if H!=0{goto fe
}
ju=8694144
ff: *_i32(a,uint32(b)+240)=ju
jv=Fn13852(m,0,9010841,b+240)
a=m.M
tN=m.ExcPending
if tN!=0{goto a
}
if a2==0{en=jv
eo=h
ep=h
eq=H
goto aM
}
v=jv
a3=h
a4=H
goto k
e1:b1=0
goto e2
e3:em=1
tL= *_i32(a,uint32(W))
*_i32(a,uint32(W))=tL+em
if a2!=0{v=W
a3=em
a4=H
goto k
}
jt=em
goto e4
fe:ju=8785150
goto ff
aN:Fn11194(m,l0,l4,l3,61,8554224,0)
a=m.M
tQ=m.ExcPending
if tQ!=0{goto a
}
Fn9589(m,c)
a=m.M
tR=m.ExcPending
if tR!=0{goto a
}
jC= *_i32(a,uint32(v)+4)
if jC&64!=0{l=b
n=h
goto b
}
tS= *_i32(a,uint32(v))
jD=tS-1
*_i32(a,uint32(v))=jD
if jD!=0{l=b
n=h
goto b
}
if jC&128!=0{goto fg
}
Fn11415(m,v)
a=m.M
tT=m.ExcPending
if tT!=0{goto a
}
l=b
n=h
goto b
eP:jy=jx
goto eQ
eR:jB=jA
goto eS
fg:Fn38023(m,v)
a=m.M
l=b
n=h
goto b
eN:a5=0
goto eO
eK:EQ= *_f64(a,uint32(a5))
dZ=EQ
goto eL
eM: *_i64(a,uint32(b)+224)=18446744073709
Fn11194(m,l0,l4,l3,64,8442145,b+224)
a=m.M
t2=m.ExcPending
if t2!=0{goto a
}
jM= *_i32(a,uint32(I)+4)
if jM&64!=0{goto Q
}
t3= *_i32(a,uint32(I))
jN=t3-1
*_i32(a,uint32(I))=jN
if jN!=0{goto Q
}
if jM&128==0{goto eE
}
Fn38023(m,I)
a=m.M
Fn9589(m,c)
a=m.M
t4=m.ExcPending
if t4!=0{goto a
}
l=b
n=h
goto b
eF:t7=Fn11214(m,z,4,0,b+1304)
a=m.M
t8=m.ExcPending
if t8!=0{goto a
}
goto eG
eH: *_i32(a,uint32(b)+208)=jQ+20
Fn11194(m,l0,l4,l3,60,8635152,b+208)
a=m.M
t9=m.ExcPending
if t9!=0{goto a
}
b3= *_i32(a,uint32(b)+1324)
ua=int32(*_u8(a,uint32(b3)+4))
if ua&64!=0{goto aU
}
ub= *_i32(a,uint32(b3))
jR=ub-1
*_i32(a,uint32(b3))=jR
if jR!=0{goto aU
}
Fn11415(m,b3)
a=m.M
uc=m.ExcPending
if uc!=0{goto a
}
aU: *_i32(a,uint32(b)+1324)=0
goto eI
bP:e=z
goto J
bQ:jV=8785150
jW=8935680
uh= *_i32(a,uint32(l4)+8)
ui=Fn37997(m,jV)
a=m.M
jX=Fn13251(m,uh,jV,ui)
a=m.M
if jX==0{goto fh
}
uj= *_i32(a,uint32(jX))
uk=Fn37997(m,jW)
a=m.M
ul=Fn13251(m,uj,jW,uk)
a=m.M
jY=ul
fi:if jY!=0{eu=h
goto bW
}
goto bR
fh:jY=0
goto fi
bS:jZ=6
goto bT
bU:uo= *_i32(a,uint32(j0)+20)
j1=uo
goto bV
bX:ex=8
goto bZ
b0:uw=Fn13743(m,b+1456,b6,0)
a=m.M
ux=m.ExcPending
if ux!=0{goto a
}
j8= *_i32(a,uint32(b)+1456)
uy= *_i32(a,uint32(j8)+16)
j9=uy
ka=j8
goto b1
b2:kb=20
base.MemoryCopy(m,j9+ka+kb,j7+kb,ey)
goto b3
b4:uA=Fn13743(m,b+1456,b7,0)
a=m.M
uB=m.ExcPending
if uB!=0{goto a
}
uC= *_i32(a,uint32(b)+1456)
kd=uC
goto b5
b7:uG=Fn13743(m,b+1456,a6,0)
a=m.M
uH=m.ExcPending
if uH!=0{goto a
}
kj= *_i32(a,uint32(b)+1456)
uI= *_i32(a,uint32(kj)+16)
kk=kj
kl=uI
goto b8
b9:base.MemoryCopy(m,kk+kl+20,kh+31,b8)
goto ca
cb:uK=Fn13743(m,b+1456,eB,0)
a=m.M
uL=m.ExcPending
if uL!=0{goto a
}
kn= *_i32(a,uint32(b)+1456)
uM= *_i32(a,uint32(kn)+16)
ko=uM
eC=kn
goto cc
cd:a7=0
goto ce
cf:kw= *_i32(a,uint32(a7))
u0= *_i32(a,uint32(kw)+16)
if u0==0{goto e
}
u1=Fn8967(m,kw+20,b+1456)
a=m.M
u2=m.ExcPending
if u2!=0{goto a
}
goto e
cg:eD= *_i32(a,uint32(a7))
kt= *_i32(a,uint32(eD)+20)
if kt==0{goto e
}
uU= *_i32(a,uint32(eD)+8)
uV= *_i32(a,uint32(eD)+16)
ku=kt
b9=uV
fj:uW=int32(*_u8(a,uint32(b9+8)))
if uW==6{goto fk
}
fl:kv=ku-1
if kv!=0{ku=kv
b9=32-uU<<2&16+b9
goto fj
}
goto e
fk:uX= *_i32(a,uint32(b9))
uY=Fn8967(m,uX+20,b+1456)
a=m.M
uZ=m.ExcPending
if uZ!=0{goto a
}
if uY==0{goto e
}
goto fl
ch:eG=2
goto cj
ck:a8=kC
K=z
goto cn
cl:kD= *_i32(a,uint32(z)+116)
if kD!=0{goto fm
}
kE=0
fn:Fn11246(m,kE)
a=m.M
vc=m.ExcPending
if vc!=0{goto a
}
goto cm
fm:vb= *_i32(a,uint32(kD)+20)
kE=vb
goto fn
co:e=0
goto J
cp:kH=int32(*_u8(a,uint32(b)+272))
if 13<uint32(kH){goto ak
}
if int32(1)<<(uint(kH)%32)&9217==0{goto ak
}
goto cq
cr:vl= *_i32(a,uint32(kI)+20)
kJ=vl
goto cs
al:kK=0
Fn11194(m,l0,l4,l3,56,8392196,kK)
a=m.M
vq=m.ExcPending
if vq!=0{goto a
}
vr=Fn11207(m,K,3)
a=m.M
vs=m.ExcPending
if vs!=0{goto a
}
kL=kK
goto ct
cu:Fn11246(m,kJ)
a=m.M
vt=m.ExcPending
if vt!=0{goto a
}
goto cv
aV:dJ=r3
s=l2
ip=l3
aX=l4
iq=l6
bN=l7
j=b
g=0
ir=r4
is=c
dK=f
it=r5
goto aI
cw:kN=0
r3=kN
r4=kN
r5=h
goto aV
cx:vv=Fn11214(m,e,5,1,0)
a=m.M
vw=m.ExcPending
if vw!=0{goto a
}
A=vv
goto cy
cz:a9=0
Fn11210(m,l4,2,a9,a9,a9,a9,a9)
a=m.M
vz=m.ExcPending
if vz!=0{goto a
}
goto cA
cB:ba=0
goto cC
cD:Eu= *_i64(a,uint32(ba))
sA=Eu
goto cE
cF:ca=0
goto cG
K:eJ= *_i32(a,uint32(b)+1296)
if eJ!=0{goto fo
}
eL=an
fp:vR=Fn13743(m,b+1296,eL,0)
a=m.M
vS=m.ExcPending
if vS!=0{goto a
}
kW= *_i32(a,uint32(b)+1296)
vT= *_i32(a,uint32(kW)+16)
eM=eL
kX=kW
kY=vT
fq:if an!=0{goto fr
}
fs:k0= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(k0)+16)=eM
cb=eM+1
vU= *_i32(a,uint32(b)+1300)
if uint32(vU)<=uint32(cb){goto ft
}
k1=k0
fu:vY=32
*_u8(a,uint32(cb+k1+19))=uint8(vY)
eQ=B
Y=cb
goto cM
cI:vP= *_i32(a,uint32(bb)+20)
if vP!=1145128264{X=B
goto g
}
goto K
cH:vN=int32(*_u16(a,uint32(bb)+20))
vO=int32(*_u8(a,uint32(bb+22)))
if vN^17735|(vO^84)==0{goto K
}
X=B
goto g
fo:kV= *_i32(a,uint32(eJ)+16)
eK=kV+an
vQ= *_i32(a,uint32(b)+1300)
if uint32(eK)<uint32(vQ){eM=eK
kX=eJ
kY=kV
goto fq
}
eL=eK
goto fp
fr:kZ=20
base.MemoryCopy(m,kX+kY+kZ,bb+kZ,an)
goto fs
ft:vV=Fn13743(m,b+1296,cb,0)
a=m.M
vW=m.ExcPending
if vW!=0{goto a
}
vX= *_i32(a,uint32(b)+1296)
k1=vX
goto fu
cJ:eP=4
goto cL
cN:eR=Fn37997(m,l1)
a=m.M
cd=Y+eR
v3= *_i32(a,uint32(b)+1300)
if uint32(v3)<=uint32(cd){goto fv
}
k8=Y
k9=cc
fw:if eR==0{cj=cd
goto L
}
base.MemoryCopy(m,k8+k9+20,l1,eR)
cj=cd
goto L
fv:v4=Fn13743(m,b+1296,cd,0)
a=m.M
v5=m.ExcPending
if v5!=0{goto a
}
k7= *_i32(a,uint32(b)+1296)
v6= *_i32(a,uint32(k7)+16)
k8=v6
k9=k7
goto fw
an:cg=Y+1
wb= *_i32(a,uint32(b)+1300)
if uint32(wb)<=uint32(cg){goto fx
}
le=cc
fy:wf=47
*_u8(a,uint32(le+cg+19))=uint8(wf)
ch=cg
goto ao
cO:v8=Fn13743(m,b+1296,cf,0)
a=m.M
v9=m.ExcPending
if v9!=0{goto a
}
la= *_i32(a,uint32(b)+1296)
wa= *_i32(a,uint32(la)+16)
lb=wa
lc=la
goto cP
fx:wc=Fn13743(m,b+1296,cg,0)
a=m.M
wd=m.ExcPending
if wd!=0{goto a
}
we= *_i32(a,uint32(b)+1296)
le=we
goto fy
cR:wi=Fn13743(m,b+1296,ao,0)
a=m.M
wj=m.ExcPending
if wj!=0{goto a
}
wk= *_i32(a,uint32(b)+1296)
lf=wk
goto cS
cT:wn=Fn13743(m,b+1296,ci,0)
a=m.M
wo=m.ExcPending
if wo!=0{goto a
}
li= *_i32(a,uint32(b)+1296)
wp= *_i32(a,uint32(li)+16)
lj=wp
lk=li
goto cU
ap:lC= *_i32(a,uint32(e0)+16)
e1=lC+11
wL= *_i32(a,uint32(b)+1300)
if uint32(e1)<uint32(wL){e3=e0
lE=e1
lF=lC
goto cZ
}
e2=e1
goto cY
cV:bc=0
goto cW
cX:if bd==0{goto fz
}
lr= *_i32(a,uint32(bd)+16)
eV=lr+6
wv= *_i32(a,uint32(b)+1300)
if uint32(eV)<uint32(wv){lt=bd
lu=eV
lv=lr
goto fA
}
eW=eV
fB:ww=Fn13743(m,b+1296,eW,0)
a=m.M
wx=m.ExcPending
if wx!=0{goto a
}
ls= *_i32(a,uint32(b)+1296)
wy= *_i32(a,uint32(ls)+16)
lt=ls
lu=eW
lv=wy
fA:lw=lt+lv
wz=int32(*(*uint16)(unsafe.Add(a,_consts[40])))
*_u16(a,uint32(lw)+24)=uint16(wz)
wA= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(lw)+20)=wA
wB= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(wB)+16)=lu
wC=int32(*_u8(a,uint32(bc)+8))
if wC==5{goto fC
}
ET=Fn13654(m,bc)
a=m.M
wD=m.ExcPending
if wD!=0{goto a
}
sN=ET
fD: *_f64(a,uint32(b)+192)=sN
Fn13747(m,b+1296,9286848,b+192)
a=m.M
wE=m.ExcPending
if wE!=0{goto a
}
eX= *_i32(a,uint32(b)+1296)
if eX==0{goto fE
}
lx= *_i32(a,uint32(eX)+16)
eY=lx+2
wF= *_i32(a,uint32(b)+1300)
if uint32(eY)<uint32(wF){lz=eX
lA=eY
lB=lx
goto fF
}
eZ=eY
fG:wG=Fn13743(m,b+1296,eZ,0)
a=m.M
wH=m.ExcPending
if wH!=0{goto a
}
ly= *_i32(a,uint32(b)+1296)
wI= *_i32(a,uint32(ly)+16)
lz=ly
lA=eZ
lB=wI
fF:wJ=2573
*_u16(a,uint32(lz+lB)+20)=uint16(wJ)
wK= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(wK)+16)=lA
goto c0
fz:eW=6
goto fB
fC:ES= *_f64(a,uint32(bc))
sN=ES
goto fD
fE:eZ=2
goto fG
N:mN=0
Z=mN
aa=mN
goto M
c1:be=0
goto c2
c:if i==0{goto N
}
l9= *_i32(a,uint32(i)+16)
if l9==0{goto fH
}
fb=i+20
L=Fn11472(m,fb,l9)
a=m.M
xg=m.ExcPending
if xg!=0{goto a
}
xh=int32(*_u8(a,uint32(i)+4))
if xh&64!=0{goto fI
}
mc= *_i32(a,uint32(i))
if uint32(mc)<=1{goto fJ
}
*_i32(a,uint32(i))=mc-1
aq= *_i32(a,uint32(i)+16)
bj=Fn11462(m,(aq+28)&-8)
a=m.M
xl=m.ExcPending
if xl!=0{goto a
}
*_i32(a,uint32(bj)+16)=aq
*_i64(a,uint32(bj)+8)=0
*_i64(a,uint32(bj))=94489280513
md=bj+20
if aq!=0{goto fK
}
fL:xm=0
*_u8(a,uint32(aq+md))=uint8(xm)
co=aq
q=bj
aW:d=q+20
if co!=0{goto fM
}
fN:if l6&5==0{goto fO
}
fP:if uint32(l6)<8{goto aX
}
Fn8968(m,L,d,8725754)
a=m.M
Fn8968(m,L,d,8957663)
a=m.M
if b2!=0{goto aX
}
Fn8968(m,L,d,8725728)
a=m.M
aX:xp=int32(*_u8(a,uint32(L)))
if xp==0{goto fQ
}
t=L
fR:mf=9360861
cq=Fn38006(m,d,mf)
a=m.M
mg=base.B2i32(cq!=0)
if d==cq{ct=mg
goto q
}
if cq==0{ct=mg
goto q
}
cr=cq
fS:xr=int32(*_u8(a,uint32(cr-1)))
if xr!=10{goto aY
}
xs=int32(*_u8(a,uint32(cr-2)))
if xs!=13{goto aY
}
fc=1
fT:mi=9360609
cu=Fn38006(m,d,mi)
a=m.M
mj=base.B2i32(cu!=0)
if d==cu{cx=mj
goto r
}
if cu==0{cx=mj
goto r
}
cv=cu
fU:xt=int32(*_u8(a,uint32(cv-1)))
if xt!=10{goto aZ
}
xu=int32(*_u8(a,uint32(cv-2)))
if xu!=13{goto aZ
}
ml=1
fV:if ml!=0{goto fW
}
fd=fc
fX:mm=9361390
cy=Fn38006(m,d,mm)
a=m.M
mn=base.B2i32(cy!=0)
if d==cy{cB=mn
goto s
}
if cy==0{cB=mn
goto s
}
cz=cy
fY:xv=int32(*_u8(a,uint32(cz-1)))
if xv!=10{goto a0
}
xw=int32(*_u8(a,uint32(cz-2)))
if xw!=13{goto a0
}
mp=1
fZ:if mp!=0{goto f0
}
fe=fd
f1:mq=9361335
cC=Fn38006(m,d,mq)
a=m.M
mr=base.B2i32(cC!=0)
if d==cC{cF=mr
goto t
}
if cC==0{cF=mr
goto t
}
cD=cC
f2:xx=int32(*_u8(a,uint32(cD-1)))
if xx!=10{goto a1
}
xy=int32(*_u8(a,uint32(cD-2)))
if xy!=13{goto a1
}
mt=1
f3:if mt!=0{goto f4
}
ff=fe
f5:mu=9361526
cG=Fn38006(m,d,mu)
a=m.M
mv=base.B2i32(cG!=0)
if d==cG{cJ=mv
goto u
}
if cG==0{cJ=mv
goto u
}
cH=cG
f6:xz=int32(*_u8(a,uint32(cH-1)))
if xz!=10{goto a2
}
xA=int32(*_u8(a,uint32(cH-2)))
if xA!=13{goto a2
}
mx=1
f7:if mx!=0{goto f8
}
fg=ff
f9:my=9361734
cK=Fn38006(m,d,my)
a=m.M
mz=base.B2i32(cK!=0)
if d==cK{cN=mz
goto v
}
if cK==0{cN=mz
goto v
}
cL=cK
ga:xB=int32(*_u8(a,uint32(cL-1)))
if xB!=10{goto a3
}
xC=int32(*_u8(a,uint32(cL-2)))
if xC!=13{goto a3
}
mB=1
gb:if mB!=0{goto gc
}
fh=fg
gd:mC=9361299
cO=Fn38006(m,d,mC)
a=m.M
mD=base.B2i32(cO!=0)
if d==cO{cR=mD
goto w
}
if cO==0{cR=mD
goto w
}
cP=cO
ge:xD=int32(*_u8(a,uint32(cP-1)))
if xD!=10{goto a4
}
xE=int32(*_u8(a,uint32(cP-2)))
if xE!=13{goto a4
}
mF=1
gf:if mF!=0{goto gg
}
N=fh
gh:if b2&am==0{u=q
w=N
D=t
goto f
}
O=Fn38006(m,d,9361329)
a=m.M
if O==0{u=q
w=N
D=t
goto f
}
if O!=d{goto gi
}
gj:if uint32(O)<=uint32(d){C=O
goto a5
}
fi=O
gk:fj=fi-1
mG=int32(*_u8(a,uint32(fj)))
if base.B2i32(mG!=32)&base.B2i32(mG!=9)!=0{C=fi
goto a5
}
if uint32(d)<uint32(fj){fi=fj
goto gk
}
C=q+20
a5:cS=O+20
fk=t+(O-q)
gl:fl=int32(*_u8(a,uint32(cS)))
if 13<uint32(fl){goto a6
}
if int32(1)<<(uint(fl)%32)&9217==0{goto a6
}
fm=cS
fn=fk
mH=fl
gm:switch mH&255{case 0:goto gn
default:case 10,13:goto gp
}
xJ=Fn37997(m,fm)
a=m.M
mK=xJ+1
if mK==0{u=q
w=N
D=t
goto f
}
base.MemoryCopy(m,t+(C-d),fn,mK)
u=q
w=N
D=t
f:xL=int32(*_u8(a,uint32(u)+4))
if xL&64!=0{goto a7
}
xM= *_i32(a,uint32(u))
mM=xM-1
*_i32(a,uint32(u))=mM
if mM!=0{goto a7
}
Fn11415(m,u)
a=m.M
xN=m.ExcPending
if xN!=0{goto a
}
a7:if w&4!=0{r=w
E=D
goto n
}
Z=w
aa=D
goto M
c3:l8= *_i32(a,uint32(be))
xd= *_i32(a,uint32(l8)+16)
if xd==0{goto N
}
xe=Fn9250(m,l8,3)
a=m.M
xf=m.ExcPending
if xf!=0{goto a
}
i=xe
goto c
c4: *_i64(a,uint32(b)+272)=0
e6= *_i32(a,uint32(be))
lK= *_i32(a,uint32(e6)+20)
if lK==0{goto gq
}
wW= *_i32(a,uint32(e6)+8)
wX= *_i32(a,uint32(e6)+16)
ck=wX
lL=lK
bf=e5
gr:wY=int32(*_u8(a,uint32(ck+8)))
if wY==6{goto gs
}
bg=bf
gt:lX=lL-1
if lX!=0{ck=ck+(32-wW<<2&16)
lL=lX
bf=bg
goto gr
}
if bg==0{goto gu
}
fa=0
w8= *_i32(a,uint32(bg)+16)
*_u8(a,uint32(bg+w8)+20)=uint8(fa)
lY= *_i32(a,uint32(b)+272)
if lY==fa{i=fa
goto c
}
cn=Fn9250(m,lY,3)
a=m.M
w9=m.ExcPending
if w9!=0{goto a
}
bh= *_i32(a,uint32(b)+272)
if bh==0{i=cn
goto c
}
xa=int32(*_u8(a,uint32(bh)+4))
if xa&64!=0{i=cn
goto c
}
xb= *_i32(a,uint32(bh))
lZ=xb-1
*_i32(a,uint32(bh))=lZ
if lZ!=0{i=cn
goto c
}
Fn11415(m,bh)
a=m.M
xc=m.ExcPending
if xc!=0{goto a
}
i=cn
goto c
gq:i=0
goto c
gs:lM= *_i32(a,uint32(ck))
cl= *_i32(a,uint32(lM)+16)
if bf!=0{goto gv
}
e8=cl
gw:w0=Fn13743(m,b+272,e8,0)
a=m.M
w1=m.ExcPending
if w1!=0{goto a
}
lO= *_i32(a,uint32(b)+272)
w2= *_i32(a,uint32(lO)+16)
cm=e8
lP=lO
lQ=w2
gx:if cl!=0{goto gy
}
gz:lS= *_i32(a,uint32(b)+272)
*_i32(a,uint32(lS)+16)=cm
e9=cm+2
w3= *_i32(a,uint32(b)+276)
if uint32(w3)<=uint32(e9){goto gA
}
lU=lS
lV=cm
gB:w7=2573
*_u16(a,uint32(lV+lU)+20)=uint16(w7)
lW= *_i32(a,uint32(b)+272)
*_i32(a,uint32(lW)+16)=e9
bg=lW
goto gt
gv:lN= *_i32(a,uint32(bf)+16)
e7=lN+cl
wZ= *_i32(a,uint32(b)+276)
if uint32(e7)<uint32(wZ){cm=e7
lP=bf
lQ=lN
goto gx
}
e8=e7
goto gw
gy:lR=20
base.MemoryCopy(m,lP+lQ+lR,lM+lR,cl)
goto gz
gA:w4=Fn13743(m,b+272,e9,0)
a=m.M
w5=m.ExcPending
if w5!=0{goto a
}
lT= *_i32(a,uint32(b)+272)
w6= *_i32(a,uint32(lT)+16)
lU=lT
lV=w6
goto gB
gu:i=0
goto c
fH:ma=0
u=i
w=ma
D=ma
goto f
fI:ap= *_i32(a,uint32(i)+16)
bi=Fn11462(m,(ap+28)&-8)
a=m.M
xi=m.ExcPending
if xi!=0{goto a
}
*_i32(a,uint32(bi)+16)=ap
*_i64(a,uint32(bi)+8)=0
*_i64(a,uint32(bi))=94489280513
mb=bi+20
if ap!=0{goto gC
}
gD:xj=0
*_u8(a,uint32(ap+mb))=uint8(xj)
co=ap
q=bi
goto aW
gC:base.MemoryCopy(m,mb,fb,ap)
goto gD
fJ:xk= *_i32(a,uint32(i)+16)
co=xk
q=i
goto aW
fK:base.MemoryCopy(m,md,fb,aq)
goto fL
fM:cp=d
gE:xn=int32(*_u8(a,uint32(cp)))
xo=int32(*_u8(a,uint32(xn)+uint32(_consts[5])))
*_u8(a,uint32(cp))=uint8(xo)
me=cp+1
if uint32(me)<uint32(d+co){cp=me
goto gE
}
goto fN
fO:Fn8968(m,L,d,8824027)
a=m.M
Fn8968(m,L,d,8916628)
a=m.M
goto fP
fQ:Fn11415(m,L)
a=m.M
xq=m.ExcPending
if xq!=0{goto a
}
t=0
goto fR
q:fc=ct
goto fT
gF:ct=mh
goto q
aY:cs=Fn38006(m,cr+1,mf)
a=m.M
mh=base.B2i32(cs!=0)
if d==cs{ct=mh
goto q
}
if cs!=0{cr=cs
goto fS
}
goto gF
r:ml=cx
goto fV
gG:cx=mk
goto r
aZ:cw=Fn38006(m,cv+1,mi)
a=m.M
mk=base.B2i32(cw!=0)
if d==cw{cx=mk
goto r
}
if cw!=0{cv=cw
goto fU
}
goto gG
fW:fd=fc|2
goto fX
s:mp=cB
goto fZ
gH:cB=mo
goto s
a0:cA=Fn38006(m,cz+1,mm)
a=m.M
mo=base.B2i32(cA!=0)
if d==cA{cB=mo
goto s
}
if cA!=0{cz=cA
goto fY
}
goto gH
f0:fe=fd|8
goto f1
t:mt=cF
goto f3
gI:cF=ms
goto t
a1:cE=Fn38006(m,cD+1,mq)
a=m.M
ms=base.B2i32(cE!=0)
if d==cE{cF=ms
goto t
}
if cE!=0{cD=cE
goto f2
}
goto gI
f4:ff=fe|4
goto f5
u:mx=cJ
goto f7
gJ:cJ=mw
goto u
a2:cI=Fn38006(m,cH+1,mu)
a=m.M
mw=base.B2i32(cI!=0)
if d==cI{cJ=mw
goto u
}
if cI!=0{cH=cI
goto f6
}
goto gJ
f8:fg=ff|16
goto f9
v:mB=cN
goto gb
gK:cN=mA
goto v
a3:cM=Fn38006(m,cL+1,my)
a=m.M
mA=base.B2i32(cM!=0)
if d==cM{cN=mA
goto v
}
if cM!=0{cL=cM
goto ga
}
goto gK
gc:fh=fg|32
goto gd
w:mF=cR
goto gf
gL:cR=mE
goto w
a4:cQ=Fn38006(m,cP+1,mC)
a=m.M
mE=base.B2i32(cQ!=0)
if d==cQ{cR=mE
goto w
}
if cQ!=0{cP=cQ
goto ge
}
goto gL
gg:N=fh|64
goto gh
gi:xF=int32(*_u8(a,uint32(O-1)))
if xF!=10{u=q
w=N
D=t
goto f
}
goto gj
gM:Fn11415(m,t)
a=m.M
xK=m.ExcPending
if xK!=0{goto a
}
u=q
w=N
D=0
goto f
a6:mL=1
cS=cS+mL
fk=fk+mL
goto gl
gn:if C==d{goto gM
}
if uint32(C)<=uint32(d){fq=C
goto a8
}
fo=C
gN:fp=fo-1
xH=int32(*_u8(a,uint32(fp)))
switch xH-10{case 0,3:goto gO
default:fq=fo
}
a8:xI=0
*_u8(a,uint32(t+(fq-d)))=uint8(xI)
u=q
w=N
D=t
goto f
gp:mI=1
mJ=fm+mI
xG=int32(*_u8(a,uint32(mJ)))
fm=mJ
fn=fn+mI
mH=xG
goto gm
gP:fq=q-C+C+20
goto a8
gO:if uint32(d)<uint32(fp){fo=fp
goto gN
}
goto gP
c5:fr=mP
bk=cT
ab=cT
gQ:fs=fr-1
ft=int32(*_u8(a,uint32(ab)))
if ft==43{goto gR
}
if uint32(fs)<2{goto x
}
if ft!=37{goto x
}
fu=int32(*_u8(a,uint32(ab)+1))
xQ=Fn37837(m,fu)
a=m.M
if xQ==0{goto x
}
fv=int32(*_u8(a,uint32(ab)+2))
xR=Fn37837(m,fv)
a=m.M
if xR==0{goto x
}
mQ=6
mR=9
xS=int32(uint32(fv)>>(uint(mQ)%32))*mR+(fv&15|(int32(uint32(fu)>>(uint(mQ)%32))*mR+fu)<<4)
*_u8(a,uint32(bk))=uint8(xS)
cU=fr-3
fw=ab+2
a9:mS=1
mT=bk+mS
if cU!=0{fr=cU
bk=mT
ab=fw+mS
goto gQ
}
fx=mT
goto c6
gR:xP=32
*_u8(a,uint32(bk))=uint8(xP)
cU=fs
fw=ab
goto a9
x: *_u8(a,uint32(bk))=uint8(ft)
cU=fs
fw=ab
goto a9
c7:mV= *_i32(a,uint32(fy)+16)
fz=mV+bl
xU= *_i32(a,uint32(b)+276)
if uint32(fz)<uint32(xU){fB=fz
mX=fy
mY=mV
goto c9
}
fA=fz
goto c8
da:mZ=20
base.MemoryCopy(m,mX+mY+mZ,mU+mZ,bl)
goto db
dc:xZ=Fn13743(m,b+272,bm,0)
a=m.M
x0=m.ExcPending
if x0!=0{goto a
}
x1= *_i32(a,uint32(b)+272)
m1=x1
goto dd
de:cV=fC+20
m3= *_i32(a,uint32(fC)+16)
if m3!=0{goto gS
}
fJ=cV
gT:x7=0
*_u8(a,uint32(fJ))=uint8(x7)
bo=fJ-cV
m8= *_i32(a,uint32(c)+8)
*_i32(a,uint32(m8)+16)=bo
fK= *_i32(a,uint32(b)+272)
if fK!=0{goto gU
}
fM=bo
gV:x9=Fn13743(m,b+272,fM,0)
a=m.M
ya=m.ExcPending
if ya!=0{goto a
}
na= *_i32(a,uint32(b)+272)
yb= *_i32(a,uint32(na)+16)
fN=fM
nb=na
nc=yb
gW:if bo!=0{goto gX
}
gY:ne= *_i32(a,uint32(b)+272)
*_i32(a,uint32(ne)+16)=fN
nf=fN
ng=ne
goto df
gS:fD=m3
bn=cV
ac=cV
gZ:fE=fD-1
fF=int32(*_u8(a,uint32(ac)))
if fF==43{goto g0
}
if uint32(fE)<2{goto y
}
if fF!=37{goto y
}
fG=int32(*_u8(a,uint32(ac)+1))
x4=Fn37837(m,fG)
a=m.M
if x4==0{goto y
}
fH=int32(*_u8(a,uint32(ac)+2))
x5=Fn37837(m,fH)
a=m.M
if x5==0{goto y
}
m4=6
m5=9
x6=int32(uint32(fH)>>(uint(m4)%32))*m5+(fH&15|(int32(uint32(fG)>>(uint(m4)%32))*m5+fG)<<4)
*_u8(a,uint32(bn))=uint8(x6)
cW=fD-3
fI=ac+2
ba:m6=1
m7=bn+m6
if cW!=0{fD=cW
bn=m7
ac=fI+m6
goto gZ
}
fJ=m7
goto gT
g0:x3=32
*_u8(a,uint32(bn))=uint8(x3)
cW=fE
fI=ac
goto ba
y: *_u8(a,uint32(bn))=uint8(fF)
cW=fE
fI=ac
goto ba
gU:m9= *_i32(a,uint32(fK)+16)
fL=m9+bo
x8= *_i32(a,uint32(b)+276)
if uint32(fL)<uint32(x8){fN=fL
nb=fK
nc=m9
goto gW
}
fM=fL
goto gV
gX:nd=20
base.MemoryCopy(m,nb+nc+nd,m8+nd,bo)
goto gY
dg:cX=x
goto dh
aq:ar=Fn11462(m,(P+28)&-8)
a=m.M
yi=m.ExcPending
if yi!=0{goto a
}
*_i32(a,uint32(ar)+16)=P
*_i64(a,uint32(ar))=94489280513
*_i64(a,uint32(ar)+8)=0
nh= *_i32(a,uint32(x)+16)
if uint32(P)<uint32(nh){goto g1
}
ni=nh
g2:nj=ni+1
if nj!=0{goto g3
}
g4:yj=int32(*_u8(a,uint32(x)+4))
if yj&64!=0{fO=ar
goto ar
}
yk= *_i32(a,uint32(x))
*_i32(a,uint32(x))=yk-1
fO=ar
goto ar
g1:ni=P
goto g2
g3:nk=20
base.MemoryCopy(m,ar+nk,x+nk,nj)
goto g4
di:fR=21
goto dk
dl:yr=Fn13743(m,b+1296,br,0)
a=m.M
ys=m.ExcPending
if ys!=0{goto a
}
nq= *_i32(a,uint32(b)+1296)
yt= *_i32(a,uint32(nq)+16)
nr=nq
ns=yt
goto dm
dn:nt=20
base.MemoryCopy(m,nr+ns+nt,bq+nt,fT)
goto do
dp:yv=Fn13743(m,b+1296,fU,0)
a=m.M
yw=m.ExcPending
if yw!=0{goto a
}
nv= *_i32(a,uint32(b)+1296)
yx= *_i32(a,uint32(nv)+16)
nw=nv
nx=yx
goto dq
dr:Fn38023(m,bq)
a=m.M
r=Z
E=aa
goto n
ds:fX=6
goto du
dv:f0=2
goto dx
dy:f1= *_i32(a,uint32(b)+1296)
if f1==0{goto g5
}
nK= *_i32(a,uint32(f1)+16)
f2=nK+6
yU= *_i32(a,uint32(b)+1300)
if uint32(f2)<uint32(yU){nM=f1
c0=f2
nN=nK
goto g6
}
f3=f2
g7:yV=Fn13743(m,b+1296,f3,0)
a=m.M
yW=m.ExcPending
if yW!=0{goto a
}
nL= *_i32(a,uint32(b)+1296)
yX= *_i32(a,uint32(nL)+16)
nM=nL
c0=f3
nN=yX
g6:nO=nM+nN
yY=int32(*(*uint16)(unsafe.Add(a,_consts[42])))
*_u16(a,uint32(nO)+24)=uint16(yY)
yZ= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(nO)+20)=yZ
nP= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(nP)+16)=c0
nQ= *_i32(a,uint32(c)+12)
f4= *_i32(a,uint32(nQ)+16)
Q=f4+c0
y0= *_i32(a,uint32(b)+1300)
if uint32(y0)<=uint32(Q){goto g8
}
nS=c0
nT=nP
g9:if f4!=0{goto ha
}
hb:as= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(as)+16)=Q
dV= *_i64(a,uint32(c)+16)
if am!=0{goto hc
}
if dV==0{at=Q
bt=as
goto z
}
if dV==80{at=Q
bt=as
goto z
}
hd:c1=Q+1
y4= *_i32(a,uint32(b)+1300)
if uint32(y4)<=uint32(c1){goto he
}
nV=as
hf:y8=58
*_u8(a,uint32(c1+nV+19))=uint8(y8)
f5= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(f5)+16)=c1
EA= *_i64(a,uint32(c)+16)
nW=0
*_u8(a,uint32(b)+303)=uint8(nW)
f6=b+272
nX=nW
dW=EA
hg:sB=10
sC=base.I64_div_u_s(dW,sB)
y9=base.I32_wrap_i64(dW-sC*sB)|48
*_u8(a,uint32(f6+30))=uint8(y9)
nY=1
nZ=f6-nY
c2=nX+nY
if 9<uint64(dW){f6=nZ
nX=c2
dW=sC
goto hg
}
n0= *_i32(a,uint32(f5)+16)
c3=n0+c2
za= *_i32(a,uint32(b)+1300)
if uint32(za)<=uint32(c3){goto hh
}
n2=n0
n3=f5
hi:if c2!=0{goto hj
}
hk:n4= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(n4)+16)=c3
at=c3
bt=n4
z:f7=at+2
ze= *_i32(a,uint32(b)+1300)
if uint32(ze)<=uint32(f7){goto hl
}
n6=bt
n7=at
hm:zi=2573
*_u16(a,uint32(n7+n6)+20)=uint16(zi)
zj= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(zj)+16)=f7
goto dz
g5:f3=6
goto g7
g8:y1=Fn13743(m,b+1296,Q,0)
a=m.M
y2=m.ExcPending
if y2!=0{goto a
}
nR= *_i32(a,uint32(b)+1296)
y3= *_i32(a,uint32(nR)+16)
nS=y3
nT=nR
goto g9
ha:nU=20
base.MemoryCopy(m,nS+nT+nU,nQ+nU,f4)
goto hb
hc:if dV==0{at=Q
bt=as
goto z
}
if dV!=443{goto hd
}
at=Q
bt=as
goto z
he:y5=Fn13743(m,b+1296,c1,0)
a=m.M
y6=m.ExcPending
if y6!=0{goto a
}
y7= *_i32(a,uint32(b)+1296)
nV=y7
goto hf
hh:zb=Fn13743(m,b+1296,c3,0)
a=m.M
zc=m.ExcPending
if zc!=0{goto a
}
n1= *_i32(a,uint32(b)+1296)
zd= *_i32(a,uint32(n1)+16)
n2=zd
n3=n1
goto hi
hj:base.MemoryCopy(m,n2+n3+20,nZ+31,c2)
goto hk
hl:zf=Fn13743(m,b+1296,f7,0)
a=m.M
zg=m.ExcPending
if zg!=0{goto a
}
n5= *_i32(a,uint32(b)+1296)
zh= *_i32(a,uint32(n5)+16)
n6=n5
n7=zh
goto hm
dA:f8= *_i32(a,uint32(b)+1296)
if f8==0{goto hn
}
n8= *_i32(a,uint32(f8)+16)
f9=n8+19
zk= *_i32(a,uint32(b)+1300)
if uint32(f9)<uint32(zk){gb=f8
oa=f9
ob=n8
goto ho
}
ga=f9
hp:zl=Fn13743(m,b+1296,ga,0)
a=m.M
zm=m.ExcPending
if zm!=0{goto a
}
n9= *_i32(a,uint32(b)+1296)
zn= *_i32(a,uint32(n9)+16)
gb=n9
oa=ga
ob=zn
ho: *_i32(a,uint32(gb)+16)=oa
gc=gb+ob
zo= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(gc)+35)=zo
EB= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(gc)+28)=EB
EC= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(gc)+20)=EC
goto dB
hn:ga=19
goto hp
dC:c4=0
goto dD
dF:gg=12
goto dH
dI:gk=2
goto dK
dL:gl=0
if f&(base.B2i32(r&16==gl)&base.B2i32(oq!=gl))==gl{goto A
}
or=8688729
os=8483064
zI= *_i32(a,uint32(l4)+8)
zJ=Fn37997(m,or)
a=m.M
ot=Fn13251(m,zI,or,zJ)
a=m.M
if ot==0{goto hq
}
zK= *_i32(a,uint32(ot))
zL=Fn37997(m,os)
a=m.M
zM=Fn13251(m,zK,os,zL)
a=m.M
bu=zM
hr:if bu==0{goto A
}
zN=int32(*_u8(a,uint32(bu)+8))
if zN!=6{goto A
}
zO= *_i32(a,uint32(bu))
zP= *_i32(a,uint32(zO)+16)
if zP==0{goto A
}
gm= *_i32(a,uint32(b)+1296)
if gm==0{goto hs
}
ou= *_i32(a,uint32(gm)+16)
gn=ou+16
zQ= *_i32(a,uint32(b)+1300)
if uint32(gn)<uint32(zQ){ow=gn
ox=ou
bv=gm
goto ht
}
gp=gn
hu:zR=Fn13743(m,b+1296,gp,0)
a=m.M
zS=m.ExcPending
if zS!=0{goto a
}
ov= *_i32(a,uint32(b)+1296)
zT= *_i32(a,uint32(ov)+16)
ow=gp
ox=zT
bv=ov
ht: *_i32(a,uint32(bv)+16)=ow
oy=0
oz=ox+bv
EE= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(oz)+28)=EE
EF= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(oz)+20)=EF
zU= *_i32(a,uint32(bu))
EG=int64(*_u32(a,uint32(zU)+16))
*_u8(a,uint32(b)+303)=uint8(oy)
gq=b+272
oA=oy
dX=EG
hv:sD=10
sE=base.I64_div_u_s(dX,sD)
zV=base.I32_wrap_i64(dX-sE*sD)|48
*_u8(a,uint32(gq+30))=uint8(zV)
oB=1
oC=gq-oB
c5=oA+oB
if 9<uint64(dX){gq=oC
oA=c5
dX=sE
goto hv
}
oD= *_i32(a,uint32(bv)+16)
bw=oD+c5
zW= *_i32(a,uint32(b)+1300)
if uint32(zW)<=uint32(bw){goto hw
}
oF=bv
oG=oD
hx:if c5!=0{goto hy
}
hz:oH= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(oH)+16)=bw
c6=bw+2
z0= *_i32(a,uint32(b)+1300)
if uint32(z0)<=uint32(c6){goto hA
}
oJ=oH
oK=bw
hB:z4=2573
*_u16(a,uint32(oJ+oK)+20)=uint16(z4)
oL= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(oL)+16)=c6
z5=Fn37997(m,E)
a=m.M
c7=z5
gt=c6
oM=oL
gu=r|16
hC:gv=c7+gt
z7= *_i32(a,uint32(b)+1300)
if uint32(gv)<uint32(z7){c8=gv
gx=c7
oQ=gt
oR=oM
oS=gu
goto hD
}
gw=gv
oN=c7
oO=gu
hE:z8=Fn13743(m,b+1296,gw,0)
a=m.M
z9=m.ExcPending
if z9!=0{goto a
}
oP= *_i32(a,uint32(b)+1296)
Aa= *_i32(a,uint32(oP)+16)
c8=gw
gx=oN
oQ=Aa
oR=oP
oS=oO
hD:if gx!=0{goto hF
}
hG:oT= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(oT)+16)=c8
gy=c8+2
Ab= *_i32(a,uint32(b)+1300)
if uint32(Ab)<=uint32(gy){goto hH
}
oV=oT
oW=c8
hI:Af=2573
*_u16(a,uint32(oW+oV)+20)=uint16(Af)
Ag= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(Ag)+16)=gy
Fn11415(m,E)
a=m.M
Ah=m.ExcPending
if Ah!=0{goto a
}
gz=oS
goto dM
A:gr=Fn37997(m,E)
a=m.M
gs= *_i32(a,uint32(b)+1296)
if gs==0{goto hJ
}
z6= *_i32(a,uint32(gs)+16)
c7=gr
gt=z6
oM=gs
gu=r
goto hC
hq:bu=0
goto hr
hs:gp=16
goto hu
hw:zX=Fn13743(m,b+1296,bw,0)
a=m.M
zY=m.ExcPending
if zY!=0{goto a
}
oE= *_i32(a,uint32(b)+1296)
zZ= *_i32(a,uint32(oE)+16)
oF=oE
oG=zZ
goto hx
hy:base.MemoryCopy(m,oF+oG+20,oC+31,c5)
goto hz
hA:z1=Fn13743(m,b+1296,c6,0)
a=m.M
z2=m.ExcPending
if z2!=0{goto a
}
oI= *_i32(a,uint32(b)+1296)
z3= *_i32(a,uint32(oI)+16)
oJ=oI
oK=z3
goto hB
hJ:gw=gr
oN=gr
oO=r
goto hE
hF:base.MemoryCopy(m,oQ+oR+20,E,gx)
goto hG
hH:Ac=Fn13743(m,b+1296,gy,0)
a=m.M
Ad=m.ExcPending
if Ad!=0{goto a
}
oU= *_i32(a,uint32(b)+1296)
Ae= *_i32(a,uint32(oU)+16)
oV=oU
oW=Ae
goto hI
o:gK= *_i32(a,uint32(b)+1296)
if gK==0{goto hK
}
pz= *_i32(a,uint32(gK)+16)
gL=pz+2
AV= *_i32(a,uint32(b)+1300)
if uint32(gL)<uint32(AV){pB=gL
pC=gK
pD=pz
goto hL
}
gM=gL
hM:AW=Fn13743(m,b+1296,gM,0)
a=m.M
AX=m.ExcPending
if AX!=0{goto a
}
pA= *_i32(a,uint32(b)+1296)
AY= *_i32(a,uint32(pA)+16)
pB=gM
pC=pA
pD=AY
hL:AZ=2573
*_u16(a,uint32(pC+pD)+20)=uint16(AZ)
de=pB
goto av
dN:au=0
goto dO
dP:if c9!=0{goto hN
}
gB=o1
hO:Ar=Fn13743(m,b+1296,gB,0)
a=m.M
As=m.ExcPending
if As!=0{goto a
}
o3= *_i32(a,uint32(b)+1296)
At= *_i32(a,uint32(o3)+16)
o4=gB
o5=At
bx=o3
hP: *_i32(a,uint32(bx)+16)=o4
o6=0
o7=o5+bx
EH= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(o7)+28)=EH
EI= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(o7)+20)=EI
Au= *_i32(a,uint32(au))
EJ=int64(*_u32(a,uint32(Au)+16))
*_u8(a,uint32(b)+303)=uint8(o6)
gC=b+272
o8=o6
dY=EJ
hQ:sF=10
sG=base.I64_div_u_s(dY,sF)
Av=base.I32_wrap_i64(dY-sG*sF)|48
*_u8(a,uint32(gC+30))=uint8(Av)
o9=1
pa=gC-o9
da=o8+o9
if 9<uint64(dY){gC=pa
o8=da
dY=sG
goto hQ
}
pb= *_i32(a,uint32(bx)+16)
by=pb+da
Aw= *_i32(a,uint32(b)+1300)
if uint32(Aw)<=uint32(by){goto hR
}
pd=pb
pe=bx
hS:if da!=0{goto hT
}
hU:pf= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(pf)+16)=by
gD=by+2
AA= *_i32(a,uint32(b)+1300)
if uint32(AA)<=uint32(gD){goto hV
}
ph=pf
pi=by
hW:AE=2573
*_u16(a,uint32(ph+pi)+20)=uint16(AE)
pj= *_i32(a,uint32(b)+1296)
*_i32(a,uint32(pj)+16)=gD
bz=pj
goto dQ
hN:o2= *_i32(a,uint32(c9)+16)
gA=o2+16
Aq= *_i32(a,uint32(b)+1300)
if uint32(gA)<uint32(Aq){o4=gA
o5=o2
bx=c9
goto hP
}
gB=gA
goto hO
hR:Ax=Fn13743(m,b+1296,by,0)
a=m.M
Ay=m.ExcPending
if Ay!=0{goto a
}
pc= *_i32(a,uint32(b)+1296)
Az= *_i32(a,uint32(pc)+16)
pd=Az
pe=pc
goto hS
hT:base.MemoryCopy(m,pd+pe+20,pa+31,da)
goto hU
hV:AB=Fn13743(m,b+1296,gD,0)
a=m.M
AC=m.ExcPending
if AC!=0{goto a
}
pg= *_i32(a,uint32(b)+1296)
AD= *_i32(a,uint32(pg)+16)
ph=pg
pi=AD
goto hW
dR:if bz==0{goto hX
}
pk= *_i32(a,uint32(bz)+16)
gE=pk+49
AF= *_i32(a,uint32(b)+1300)
if uint32(gE)<uint32(AF){pm=gE
pn=pk
gG=bz
goto hY
}
gF=gE
hZ:AG=Fn13743(m,b+1296,gF,0)
a=m.M
AH=m.ExcPending
if AH!=0{goto a
}
pl= *_i32(a,uint32(b)+1296)
AI= *_i32(a,uint32(pl)+16)
pm=gF
pn=AI
gG=pl
hY: *_i32(a,uint32(gG)+16)=pm
ad=pn+gG
AJ=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
*_u8(a,uint32(ad)+68)=uint8(AJ)
EK= *(*int64)(unsafe.Add(a,_consts[50]))
*_i64(a,uint32(ad)+60)=EK
EL= *(*int64)(unsafe.Add(a,_consts[51]))
*_i64(a,uint32(ad)+52)=EL
EM= *(*int64)(unsafe.Add(a,_consts[52]))
*_i64(a,uint32(ad)+44)=EM
EN= *(*int64)(unsafe.Add(a,_consts[53]))
*_i64(a,uint32(ad)+36)=EN
EO= *(*int64)(unsafe.Add(a,_consts[54]))
*_i64(a,uint32(ad)+28)=EO
EP= *(*int64)(unsafe.Add(a,_consts[55]))
*_i64(a,uint32(ad)+20)=EP
po=0
Fn11192(m,l0,l4,l3,8,po,63,9072907,po)
a=m.M
AK=m.ExcPending
if AK!=0{goto a
}
AL= *_i32(a,uint32(b)+1296)
db=AL
goto dS
hX:gF=49
goto hZ
dT:gI=2
goto dV
dW:AS=Fn13743(m,b+1296,dd,0)
a=m.M
AT=m.ExcPending
if AT!=0{goto a
}
pv= *_i32(a,uint32(b)+1296)
AU= *_i32(a,uint32(pv)+16)
pw=AU
px=pv
goto dX
hK:gM=2
goto hM
dY:A3=Fn13254(m)
a=m.M
A4=m.ExcPending
if A4!=0{goto a
}
*_i32(a,uint32(l7)+8)=775
*_i32(a,uint32(l7))=A3
goto dZ
S:DW=Fn11207(m,e,3)
a=m.M
DX=m.ExcPending
if DX!=0{goto a
}
r2=0
Fn11194(m,l0,l4,l3,62,io,r2)
a=m.M
DY=m.ExcPending
if DY!=0{goto a
}
aL=k
aM=l2
aN=l3
aO=l4
aP=l6
aQ=l7
aR=b
aS=r2
aT=R
aU=c
aV=f
aW=A
goto j
bb:T=0
Db=Fn37997(m,hx)
a=m.M
p=Fn9588(m,bY,hx,Db)
a=m.M
Dc=m.ExcPending
if Dc!=0{goto a
}
if p==0{goto h0
}
hy= *_i32(a,uint32(c))
if hy==0{F=T
goto d
}
hz= *_i32(a,uint32(p))
if hz==0{F=T
goto d
}
af= *_i32(a,uint32(hz)+16)
Df= *_i32(a,uint32(hy)+16)
if af!=Df{F=T
goto d
}
rc=20
rd=hy+rc
re=hz+rc
if rd==re{goto h1
}
if af==0{goto bc
}
hA=rd
hB=re
rf=af
h2:Dg=int32(*_u8(a,uint32(hA)))
rg=int32(*_u8(a,uint32(Dg)+uint32(_consts[5])))
Dh=int32(*_u8(a,uint32(hB)))
rh=int32(*_u8(a,uint32(Dh)+uint32(_consts[5])))
if rg==rh{goto h3
}
hD=rg-rh
bd:if hD!=0{F=T
goto d
}
hE= *_i32(a,uint32(c)+12)
if hE==0{F=T
goto d
}
hF= *_i32(a,uint32(p)+12)
if hF==0{F=T
goto d
}
ag= *_i32(a,uint32(hF)+16)
Di= *_i32(a,uint32(hE)+16)
if ag!=Di{F=T
goto d
}
rj=20
rk=hE+rj
rl=hF+rj
if rk==rl{goto h4
}
if ag==0{goto be
}
hG=rk
hH=rl
rm=ag
h5:Dj=int32(*_u8(a,uint32(hG)))
rn=int32(*_u8(a,uint32(Dj)+uint32(_consts[5])))
Dk=int32(*_u8(a,uint32(hH)))
ro=int32(*_u8(a,uint32(Dk)+uint32(_consts[5])))
if rn==ro{goto h6
}
hJ=rn-ro
bf:if hJ!=0{F=T
goto d
}
if am!=0{goto h7
}
iH=80
h8:sH= *_i64(a,uint32(c)+16)
if sH==0{goto h9
}
sI=sH
ia:sJ= *_i64(a,uint32(p)+16)
if sJ==0{goto ib
}
sK=sJ
ic:F=base.B2i32(sI==sK)
d:Fn9589(m,c)
a=m.M
Dl=m.ExcPending
if Dl!=0{goto a
}
dy= *_i32(a,uint32(b)+272)
rq=9439210
rr=int32(*_u8(a,uint32(dy)))
if rr!=0{goto id
}
ru=rq
ie:dz=ru
dA=0
T:Do=Fn37838(m,dA)
a=m.M
Dp=int32(*_u8(a,uint32(dz)))
Dq=Fn37838(m,Dp)
a=m.M
if Do-Dq==0{goto ig
}
ih:hS= *_i32(a,uint32(p)+4)
if hS==0{goto U
}
dD=hS+20
rA= *_i32(a,uint32(hS)+16)
if rA!=0{goto ii
}
hZ=dD
ij:DA=0
*_u8(a,uint32(hZ))=uint8(DA)
h0=hZ-dD
rF= *_i32(a,uint32(p)+4)
*_i32(a,uint32(rF)+16)=h0
if h0==0{goto U
}
rG=rF+20
h1=rG
ik:rH=int32(*_u8(a,uint32(h1)))
if base.B2i32(rH==127)|base.B2i32(uint32(rH)<32)==0{goto il
}
DB= *_i32(a,uint32(b)+272)
*_i32(a,uint32(b)+80)=DB
Fn11194(m,l0,l4,l3,61,8634816,b+80)
a=m.M
DC=m.ExcPending
if DC!=0{goto a
}
bL=p
bM=0
B:DU= *_i32(a,uint32(b)+272)
Fn11415(m,DU)
a=m.M
DV=m.ExcPending
if DV!=0{goto a
}
dJ=y
s=l2
ip=l3
aX=l4
iq=l6
bN=l7
j=b
g=bM
ir=R
is=bL
dK=f
it=A
goto aI
bg:C8= *_i32(a,uint32(b)+268)
Fn11415(m,C8)
a=m.M
C9=m.ExcPending
if C9!=0{goto a
}
Da= *_i32(a,uint32(b)+272)
hx=Da
goto bb
bh:C3= *_i32(a,uint32(c)+12)
C4= *_i32(a,uint32(c))
C5= *_i32(a,uint32(b)+268)
*_i32(a,uint32(b)+104)=C5
rb=20
*_i32(a,uint32(b)+96)=C4+rb
*_i32(a,uint32(b)+100)=C3+rb
C6=Fn13850(m,b+272,0,8606247,b+96)
a=m.M
C7=m.ExcPending
if C7!=0{goto a
}
goto bg
aw:C0=Fn11207(m,e,3)
a=m.M
C1=m.ExcPending
if C1!=0{goto a
}
ra=0
Fn11194(m,l0,l4,l3,60,9602683,ra)
a=m.M
C2=m.ExcPending
if C2!=0{goto a
}
r3=ra
r4=R
r5=A
goto aV
d0:df=b+1328|9
bi:bA=df+1
gO=int32(*_i8(a,uint32(df)))
pF=gO&255
if pF==32{df=bA
goto bi
}
if 4294967290<uint32(gO-14){df=bA
goto bi
}
pG=1
switch pF-43{case 0:pH=pG
goto bj
default:case 2:goto im
}
pI=bA-1
pJ=gO
pK=pG
in:pL=0
pM=pJ-48
if uint32(pM)<=9{goto io
}
gQ=pL
ip:if pK!=0{goto iq
}
pS=gQ
ir:bB=pS
goto d1
bj:Ba=int32(*_i8(a,uint32(bA)))
pI=bA
pJ=Ba
pK=pH
goto in
im:pH=0
goto bj
io:gP=pI+1
pN=pM
pO=pL
is:pP=10
pQ=pO*pP-pN
Bb=int32(*_i8(a,uint32(gP)))
pR=Bb-48
if uint32(pR)<uint32(pP){gP=gP+1
pN=pR
pO=pQ
goto is
}
gQ=pQ
goto ip
iq:pS=0-gQ
goto ir
d2:gR=0
goto d3
eg:if f==0{g3=dj
goto aD
}
BB= *_i32(a,uint32(l4))
if BB==0{bD=dj
g4=gT
goto aE
}
qj=0
Fn11210(m,l4,10,2,b+1328,403,qj,qj)
a=m.M
BC=m.ExcPending
if BC!=0{goto a
}
g3=dj
goto aD
d5:pX=9424200
pY=int32(*_u8(a,uint32(b+1328)))
if pY!=0{goto it
}
p1=pX
iu:dg=p1
dh=0
V:Bp=Fn37838(m,dh)
a=m.M
Bq=int32(*_u8(a,uint32(dg)))
Br=Fn37838(m,Bq)
a=m.M
if Bp-Br==0{gY=pW
goto d7
}
goto d6
it:gU=b+1329
av=pX
gV=5
aw=pY
iv:gW=int32(*_u8(a,uint32(av)))
if gW==0{dg=av
dh=aw
goto V
}
if gV==0{dg=av
dh=aw
goto V
}
if aw!=gW{goto iw
}
ix:gX=1
pZ=av+gX
p0=int32(*_u8(a,uint32(gU)))
if p0!=0{gU=gU+gX
av=pZ
gV=gV-gX
aw=p0
goto iv
}
p1=pZ
goto iu
iw:Bn=Fn37838(m,aw)
a=m.M
Bo=Fn37838(m,gW)
a=m.M
if Bn!=Bo{dg=av
dh=aw
goto V
}
goto ix
aB:Bv=int32(*_i8(a,uint32(bC)))
p5=bC
p6=Bv
p7=p4
goto ea
d9:p4=0
goto aB
eb:g0=p5+1
qa=p9
qb=p8
iy:qc=10
qd=qb*qc-qa
Bw=int32(*_i8(a,uint32(g0)))
qe=Bw-48
if uint32(qe)<uint32(qc){g0=g0+1
qa=qe
qb=qd
goto iy
}
g1=qd
goto ec
ed:qf=0-g1
goto ee
ef:bD=ax
g4=1
goto aE
eh:By=0
*_u8(a,uint32(b)+1328)=uint8(By)
goto ei
aF:g6=0
BF=Fn11221(m,e,g6,g6,g6)
a=m.M
BG=m.ExcPending
if BG!=0{goto a
}
Fn11415(m,BF)
a=m.M
BH=m.ExcPending
if BH!=0{goto a
}
BI= *_i32(a,uint32(b)+268)
S=BI
goto P
ej:S=0
goto P
ek:base.MemoryCopy(m,qm,b+1328,S)
goto el
i:B8= *_i32(a,uint32(b)+1480)
if B8!=0{goto iz
}
iA:if g4&1!=0{goto iB
}
Cd=int32(*_u8(a,uint32(b)+1465))
if Cd!=1{aL=y
aM=l2
aN=l3
aO=l4
aP=l6
aQ=l7
aR=b
aS=e
aT=R
aU=c
aV=f
aW=A
goto j
}
iC:if gT&base.B2i32(eQ<2)!=0{aL=y
aM=l2
aN=l3
aO=l4
aP=l6
aQ=l7
aR=b
aS=e
aT=R
aU=c
aV=f
aW=A
goto j
}
qH=0
qI= *_i32(a,uint32(b)+1468)
if base.B2i32(f==qH)|base.B2i32(qI==qH)!=0{goto bk
}
Ce= *_i32(a,uint32(l4))
if Ce==0{goto bk
}
do=0
Fn11210(m,l4,6,do,qI,do,do,do)
a=m.M
Cf=m.ExcPending
if Cf!=0{goto a
}
bk:Cg=Fn11207(m,e,3)
a=m.M
Ch=m.ExcPending
if Ch!=0{goto a
}
qJ= *_i32(a,uint32(b)+1456)
if qJ!=0{goto iD
}
iE:o= *_i32(a,uint32(b)+1468)
if o!=0{goto iF
}
*_i32(a,uint32(b)+16)=b+1328
Fn11194(m,l0,l4,l3,60,8634792,b+16)
a=m.M
CZ=m.ExcPending
if CZ!=0{goto a
}
q9=y
goto et
iG:y=k
goto i
en:Fn11415(m,g8)
a=m.M
BP=m.ExcPending
if BP!=0{goto a
}
goto eo
aH:B6=Fn11213(m,e)
a=m.M
B7=m.ExcPending
if B7!=0{goto a
}
if B6==0{g8=k
goto em
}
goto iG
bl:dn= *_i32(a,uint32(b)+272)
hd= *_i32(a,uint32(b)+1480)
if hd!=0{goto iH
}
hf=dn
iI:B2=Fn13743(m,b+1480,hf,0)
a=m.M
B3=m.ExcPending
if B3!=0{goto a
}
qC= *_i32(a,uint32(b)+1480)
B4= *_i32(a,uint32(qC)+16)
qD=hf
qE=qC
qF=B4
iJ:if dn!=0{goto iK
}
iL:B5= *_i32(a,uint32(b)+1480)
*_i32(a,uint32(B5)+16)=qD
goto aH
es:if qo!=0{y=k
goto i
}
goto bl
eq:qp=9603096
if g9==9{io=qp
goto S
}
if g9==32{io=qp
goto S
}
qq=b+272
qr= *_i32(a,uint32(qq))
qs=k+qr
qt=qs-1
if 0<qr{goto iM
}
ha=qt
qv=qs
iN:BZ=int32(*_u8(a,uint32(ha)))
hb=ha
qw=BZ
qx=qv
iO:qy=qw&255
if base.B2i32(qy!=32)&base.B2i32(qy!=9)!=0{bG=qx
goto W
}
qz=hb-1
if uint32(qz)<uint32(k){bG=hb
goto W
}
dm=qz
iP:qA=int32(*_u8(a,uint32(dm)))
if base.B2i32(qA!=32)&base.B2i32(qA!=9)!=0{goto iQ
}
hc=dm-1
if uint32(k)<=uint32(hc){dm=hc
goto iP
}
bG=hc+1
W:B0=0
*_u8(a,uint32(bG))=uint8(B0)
*_i32(a,uint32(qq))=bG-k
goto bl
aG:BS= *_i32(a,uint32(b)+1480)
if BS==0{y=k
goto i
}
qo=1
goto er
ep:BR=int32(*_u8(a,uint32(k)+1))
if BR==10{goto aG
}
io=9603156
goto S
iR:hb=bF
qw=qu
qx=bF+1
goto iO
iM:bF=qt
iS:qu=int32(*_u8(a,uint32(bF)))
switch qu-10{case 0,3:goto iT
default:goto iR
}
iU:ha=dl
qv=dl+1
goto iN
iT:dl=bF-1
if uint32(k)<=uint32(dl){bF=dl
goto iS
}
goto iU
iQ:bG=dm+1
goto W
iH:qB= *_i32(a,uint32(hd)+16)
he=qB+dn
B1= *_i32(a,uint32(b)+1484)
if uint32(he)<uint32(B1){qD=he
qE=hd
qF=qB
goto iJ
}
hf=he
goto iI
iK:base.MemoryCopy(m,qE+qF+20,k,dn)
goto iL
iz:qG=0
B9=Fn8971(m,l0,e,l4,l3,b+1480,qG,qG,bD,l7,b+1456)
a=m.M
Ca=m.ExcPending
if Ca!=0{goto a
}
goto iA
iB:Cb= *_i32(a,uint32(b)+1468)
if Cb==0{aL=y
aM=l2
aN=l3
aO=l4
aP=l6
aQ=l7
aR=b
aS=e
aT=R
aU=c
aV=f
aW=A
goto j
}
Cc=int32(*_u8(a,uint32(b)+1465))
if Cc&1!=0{goto iC
}
aL=y
aM=l2
aN=l3
aO=l4
aP=l6
aQ=l7
aR=b
aS=e
aT=R
aU=c
aV=f
aW=A
goto j
iD:Fn11129(m,qJ)
a=m.M
Ci=m.ExcPending
if Ci!=0{goto a
}
*_i32(a,uint32(b)+1456)=0
goto iE
iF: *_i32(a,uint32(b)+272)=0
qK= *_i32(a,uint32(b)+1472)
if 8<=uint32(qK){goto iV
}
iW: *_i32(a,uint32(b)+268)=0
CD=int32(*_u8(a,uint32(o)))
if CD!=47{goto iX
}
*_i32(a,uint32(b)+1468)=0
*_i32(a,uint32(b)+268)=o
X:iG= *_i64(a,uint32(c)+16)
if am!=0{goto iY
}
if iG==80{goto bh
}
iZ:CU= *_i32(a,uint32(c)+12)
CV= *_i32(a,uint32(c))
CW= *_i32(a,uint32(b)+268)
*_i32(a,uint32(b+128))=CW
*_i64(a,uint32(b)+120)=iG
q8=20
*_i32(a,uint32(b)+112)=CV+q8
*_i32(a,uint32(b)+116)=CU+q8
CX=Fn13850(m,b+272,0,8606922,b+112)
a=m.M
CY=m.ExcPending
if CY!=0{goto a
}
goto bg
C: *_i32(a,uint32(b)+1468)=0
*_i32(a,uint32(b)+272)=o
hx=o
goto bb
iV:qL=9439210
qM=int32(*_u8(a,uint32(o)))
if qM!=0{goto i0
}
qP=qL
i1:dp=qP
dq=0
Y:Cl=Fn37838(m,dq)
a=m.M
Cm=int32(*_u8(a,uint32(dp)))
Cn=Fn37838(m,Cm)
a=m.M
if Cl-Cn==0{goto C
}
qQ=9439059
qR=int32(*_u8(a,uint32(o)))
if qR!=0{goto i2
}
qU=qQ
i3:dr=qU
ds=0
Z:Cq=Fn37838(m,ds)
a=m.M
Cr=int32(*_u8(a,uint32(dr)))
Cs=Fn37838(m,Cr)
a=m.M
if Cq-Cs==0{goto C
}
qV=9439218
qW=int32(*_u8(a,uint32(o)))
if qW!=0{goto i4
}
qZ=qV
i5:dt=qZ
du=0
aa:Cv=Fn37838(m,du)
a=m.M
Cw=int32(*_u8(a,uint32(dt)))
Cx=Fn37838(m,Cw)
a=m.M
if Cv-Cx==0{goto C
}
q0=9439068
q1=int32(*_u8(a,uint32(o)))
if q1!=0{goto i6
}
q4=q0
i7:dv=q4
dw=0
ab:CA=Fn37838(m,dw)
a=m.M
CB=int32(*_u8(a,uint32(dv)))
CC=Fn37838(m,CB)
a=m.M
if CA-CC==0{goto C
}
goto iW
i0:hg=o+1
ay=qL
hh=6
az=qM
i8:hi=int32(*_u8(a,uint32(ay)))
if hi==0{dp=ay
dq=az
goto Y
}
if hh==0{dp=ay
dq=az
goto Y
}
if az!=hi{goto i9
}
ja:hj=1
qN=ay+hj
qO=int32(*_u8(a,uint32(hg)))
if qO!=0{hg=hg+hj
ay=qN
hh=hh-hj
az=qO
goto i8
}
qP=qN
goto i1
i9:Cj=Fn37838(m,az)
a=m.M
Ck=Fn37838(m,hi)
a=m.M
if Cj!=Ck{dp=ay
dq=az
goto Y
}
goto ja
i2:hk=o+1
aA=qQ
hl=7
aB=qR
jb:hm=int32(*_u8(a,uint32(aA)))
if hm==0{dr=aA
ds=aB
goto Z
}
if hl==0{dr=aA
ds=aB
goto Z
}
if aB!=hm{goto jc
}
jd:hn=1
qS=aA+hn
qT=int32(*_u8(a,uint32(hk)))
if qT!=0{hk=hk+hn
aA=qS
hl=hl-hn
aB=qT
goto jb
}
qU=qS
goto i3
jc:Co=Fn37838(m,aB)
a=m.M
Cp=Fn37838(m,hm)
a=m.M
if Co!=Cp{dr=aA
ds=aB
goto Z
}
goto jd
i4:ho=o+1
aC=qV
hp=5
aD=qW
je:hq=int32(*_u8(a,uint32(aC)))
if hq==0{dt=aC
du=aD
goto aa
}
if hp==0{dt=aC
du=aD
goto aa
}
if aD!=hq{goto jf
}
jg:hr=1
qX=aC+hr
qY=int32(*_u8(a,uint32(ho)))
if qY!=0{ho=ho+hr
aC=qX
hp=hp-hr
aD=qY
goto je
}
qZ=qX
goto i5
jf:Ct=Fn37838(m,aD)
a=m.M
Cu=Fn37838(m,hq)
a=m.M
if Ct!=Cu{dt=aC
du=aD
goto aa
}
goto jg
i6:hs=o+1
aE=q0
ht=6
aF=q1
jh:hu=int32(*_u8(a,uint32(aE)))
if hu==0{dv=aE
dw=aF
goto ab
}
if ht==0{dv=aE
dw=aF
goto ab
}
if aF!=hu{goto ji
}
jj:hv=1
q2=aE+hv
q3=int32(*_u8(a,uint32(hs)))
if q3!=0{hs=hs+hv
aE=q2
ht=ht-hv
aF=q3
goto jh
}
q4=q2
goto i7
ji:Cy=Fn37838(m,aF)
a=m.M
Cz=Fn37838(m,hu)
a=m.M
if Cy!=Cz{dv=aE
dw=aF
goto ab
}
goto jj
iX:if uint32(qK)<2{goto bm
}
ae= *_i32(a,uint32(c)+24)
if ae==0{goto bm
}
dx=ae+20
CE=Fn37997(m,dx)
a=m.M
q5=Fn37984(m,dx,47,CE+1)
a=m.M
if q5!=0{hw=q5
goto bn
}
CF= *_i32(a,uint32(ae)+16)
if CF==0{goto jk
}
CL=47
*_u8(a,uint32(dx))=uint8(CL)
hw=dx
bn:q7=0
*_u8(a,uint32(hw)+1)=uint8(q7)
bH= *_i32(a,uint32(c)+24)
if bH==q7{goto ac
}
CM=int32(*_u8(a,uint32(bH)+20))
if CM!=47{goto ac
}
CN=int32(*_u8(a,uint32(bH)+21))
if CN!=0{goto ac
}
*_i32(a,uint32(b)+180)=o
*_i32(a,uint32(b)+176)=bH+20
CO=Fn13850(m,b+268,0,8606821,b+176)
a=m.M
CP=m.ExcPending
if CP!=0{goto a
}
goto X
bm: *_i32(a,uint32(b)+144)=o
CS=Fn13850(m,b+268,0,8609774,b+144)
a=m.M
CT=m.ExcPending
if CT!=0{goto a
}
goto X
jk:CG=int32(*_u8(a,uint32(ae)+4))
if CG&64!=0{goto bo
}
CH= *_i32(a,uint32(ae))
q6=CH-1
*_i32(a,uint32(ae))=q6
if q6!=0{goto bo
}
Fn11415(m,ae)
a=m.M
CI=m.ExcPending
if CI!=0{goto a
}
bo:aG=Fn11436(m)
a=m.M
CJ=m.ExcPending
if CJ!=0{goto a
}
CK=47
*_u16(a,uint32(aG)+20)=uint16(CK)
*_i64(a,uint32(aG))=94489280513
*_i32(a,uint32(aG)+16)=1
*_i64(a,uint32(aG)+8)=0
*_i32(a,uint32(c)+24)=aG
hw=aG+20
goto bn
ac: *_i32(a,uint32(b)+164)=o
*_i32(a,uint32(b)+160)=bH+20
CQ=Fn13850(m,b+268,0,8609615,b+160)
a=m.M
CR=m.ExcPending
if CR!=0{goto a
}
goto X
iY:if iG!=443{goto iZ
}
goto bh
h0:Dd= *_i32(a,uint32(b)+272)
*_i32(a,uint32(b)+32)=Dd
Fn11194(m,l0,l4,l3,61,8634816,b+32)
a=m.M
De=m.ExcPending
if De!=0{goto a
}
bL=c
bM=0
goto B
h1:hD=0
goto bd
bc:hD=base.B2i32(uint32(af)<uint32(af))-base.B2i32(uint32(af)<uint32(af))
goto bd
h3:hC=1
ri=rf-hC
if ri!=0{hA=hA+hC
hB=hB+hC
rf=ri
goto h2
}
goto bc
h4:hJ=0
goto bf
be:hJ=base.B2i32(uint32(ag)<uint32(ag))-base.B2i32(uint32(ag)<uint32(ag))
goto bf
h6:hI=1
rp=rm-hI
if rp!=0{hG=hG+hI
hH=hH+hI
rm=rp
goto h5
}
goto be
h7:iH=443
goto h8
h9:sI=iH
goto ia
ib:sK=iH
goto ic
D:DR= *_i32(a,uint32(b)+272)
if F!=0{goto jl
}
in=10
jm:if uint32(bD-307)<2{goto jn
}
r1=in
jo:DS=Fn8966(m,l0,DR,l2,l3,l4,eQ-1,r1,l7)
a=m.M
DT=m.ExcPending
if DT!=0{goto a
}
bL=p
bM=DS
goto B
id:hK=dy+1
aH=rq
hL=6
aI=rr
jp:hM=int32(*_u8(a,uint32(aH)))
if hM==0{dz=aH
dA=aI
goto T
}
if hL==0{dz=aH
dA=aI
goto T
}
if aI!=hM{goto jq
}
jr:hN=1
rs=aH+hN
rt=int32(*_u8(a,uint32(hK)))
if rt!=0{hK=hK+hN
aH=rs
hL=hL-hN
aI=rt
goto jp
}
ru=rs
goto ie
jq:Dm=Fn37838(m,aI)
a=m.M
Dn=Fn37838(m,hM)
a=m.M
if Dm!=Dn{dz=aH
dA=aI
goto T
}
goto jr
ig:rv=9439059
rw=int32(*_u8(a,uint32(dy)))
if rw!=0{goto js
}
rz=rv
jt:dB=rz
dC=0
ad:Dt=Fn37838(m,dC)
a=m.M
Du=int32(*_u8(a,uint32(dB)))
Dv=Fn37838(m,Du)
a=m.M
if Dt-Dv==0{goto D
}
goto ih
js:hO=dy+1
aJ=rv
hP=7
aK=rw
ju:hQ=int32(*_u8(a,uint32(aJ)))
if hQ==0{dB=aJ
dC=aK
goto ad
}
if hP==0{dB=aJ
dC=aK
goto ad
}
if aK!=hQ{goto jv
}
jw:hR=1
rx=aJ+hR
ry=int32(*_u8(a,uint32(hO)))
if ry!=0{hO=hO+hR
aJ=rx
hP=hP-hR
aK=ry
goto ju
}
rz=rx
goto jt
jv:Dr=Fn37838(m,aK)
a=m.M
Ds=Fn37838(m,hQ)
a=m.M
if Dr!=Ds{dB=aJ
dC=aK
goto ad
}
goto jw
U:h2= *_i32(a,uint32(p)+8)
if h2==0{goto ae
}
dF=h2+20
rJ= *_i32(a,uint32(h2)+16)
if rJ!=0{goto jx
}
h9=dF
jy:DH=0
*_u8(a,uint32(h9))=uint8(DH)
ia=h9-dF
rO= *_i32(a,uint32(p)+8)
*_i32(a,uint32(rO)+16)=ia
if ia==0{goto ae
}
rP=rO+20
ib=rP
jz:rQ=int32(*_u8(a,uint32(ib)))
if base.B2i32(rQ==127)|base.B2i32(uint32(rQ)<32)==0{goto jA
}
DI= *_i32(a,uint32(b)+272)
*_i32(a,uint32(b)+64)=DI
Fn11194(m,l0,l4,l3,61,8634816,b- -64)
a=m.M
DJ=m.ExcPending
if DJ!=0{goto a
}
bL=p
bM=0
goto B
ii:hT=rA
bI=dD
ah=dD
jB:hU=hT-1
hV=int32(*_u8(a,uint32(ah)))
if hV==43{goto jC
}
if uint32(hU)<2{goto E
}
if hV!=37{goto E
}
hW=int32(*_u8(a,uint32(ah)+1))
Dx=Fn37837(m,hW)
a=m.M
if Dx==0{goto E
}
hX=int32(*_u8(a,uint32(ah)+2))
Dy=Fn37837(m,hX)
a=m.M
if Dy==0{goto E
}
rB=6
rC=9
Dz=int32(uint32(hX)>>(uint(rB)%32))*rC+(hX&15|(int32(uint32(hW)>>(uint(rB)%32))*rC+hW)<<4)
*_u8(a,uint32(bI))=uint8(Dz)
dE=hT-3
hY=ah+2
bp:rD=1
rE=bI+rD
if dE!=0{hT=dE
bI=rE
ah=hY+rD
goto jB
}
hZ=rE
goto ij
jC:Dw=32
*_u8(a,uint32(bI))=uint8(Dw)
dE=hU
hY=ah
goto bp
E: *_u8(a,uint32(bI))=uint8(hV)
dE=hU
hY=ah
goto bp
il:rI=h1+1
if uint32(rI)<uint32(rG+h0){h1=rI
goto ik
}
goto U
ae:ic= *_i32(a,uint32(p)+24)
if ic==0{goto D
}
dH=ic+20
rS= *_i32(a,uint32(ic)+16)
if rS!=0{goto jD
}
ik=dH
jE:DO=0
*_u8(a,uint32(ik))=uint8(DO)
il=ik-dH
rX= *_i32(a,uint32(p)+24)
*_i32(a,uint32(rX)+16)=il
if il==0{goto D
}
rY=rX+20
im=rY
jF:rZ=int32(*_u8(a,uint32(im)))
if base.B2i32(rZ==127)|base.B2i32(uint32(rZ)<32)==0{goto jG
}
DP= *_i32(a,uint32(b)+272)
*_i32(a,uint32(b)+48)=DP
Fn11194(m,l0,l4,l3,61,8634816,b+48)
a=m.M
DQ=m.ExcPending
if DQ!=0{goto a
}
bL=p
bM=0
goto B
jx:h3=rJ
bJ=dF
ai=dF
jH:h4=h3-1
h5=int32(*_u8(a,uint32(ai)))
if h5==43{goto jI
}
if uint32(h4)<2{goto F
}
if h5!=37{goto F
}
h6=int32(*_u8(a,uint32(ai)+1))
DE=Fn37837(m,h6)
a=m.M
if DE==0{goto F
}
h7=int32(*_u8(a,uint32(ai)+2))
DF=Fn37837(m,h7)
a=m.M
if DF==0{goto F
}
rK=6
rL=9
DG=int32(uint32(h7)>>(uint(rK)%32))*rL+(h7&15|(int32(uint32(h6)>>(uint(rK)%32))*rL+h6)<<4)
*_u8(a,uint32(bJ))=uint8(DG)
dG=h3-3
h8=ai+2
bq:rM=1
rN=bJ+rM
if dG!=0{h3=dG
bJ=rN
ai=h8+rM
goto jH
}
h9=rN
goto jy
jI:DD=32
*_u8(a,uint32(bJ))=uint8(DD)
dG=h4
h8=ai
goto bq
F: *_u8(a,uint32(bJ))=uint8(h5)
dG=h4
h8=ai
goto bq
jA:rR=ib+1
if uint32(rR)<uint32(rP+ia){ib=rR
goto jz
}
goto ae
jD:id=rS
bK=dH
aj=dH
jJ:ie=id-1
ig=int32(*_u8(a,uint32(aj)))
if ig==43{goto jK
}
if uint32(ie)<2{goto G
}
if ig!=37{goto G
}
ih=int32(*_u8(a,uint32(aj)+1))
DL=Fn37837(m,ih)
a=m.M
if DL==0{goto G
}
ii=int32(*_u8(a,uint32(aj)+2))
DM=Fn37837(m,ii)
a=m.M
if DM==0{goto G
}
rT=6
rU=9
DN=int32(uint32(ii)>>(uint(rT)%32))*rU+(ii&15|(int32(uint32(ih)>>(uint(rT)%32))*rU+ih)<<4)
*_u8(a,uint32(bK))=uint8(DN)
dI=id-3
ij=aj+2
br:rV=1
rW=bK+rV
if dI!=0{id=dI
bK=rW
aj=ij+rV
goto jJ
}
ik=rW
goto jE
jK:DK=32
*_u8(a,uint32(bK))=uint8(DK)
dI=ie
ij=aj
goto br
G: *_u8(a,uint32(bK))=uint8(ig)
dI=ie
ij=aj
goto br
jG:r0=im+1
if uint32(r0)<uint32(rY+il){im=r0
goto jF
}
goto D
jl:in=l6&8|2
goto jm
jn:r1=in|4
goto jo
eu:DZ=int32(*_u8(a,uint32(bO)+4))
if DZ&64!=0{goto bs
}
D0= *_i32(a,uint32(bO))
r6=D0-1
*_i32(a,uint32(bO))=r6
if r6!=0{goto bs
}
Fn11415(m,bO)
a=m.M
D1=m.ExcPending
if D1!=0{goto a
}
bs: *_i32(a,uint32(j)+1296)=0
goto ev
ew:D2=int32(*_u8(a,uint32(bP)+4))
if D2&64!=0{goto bt
}
D3= *_i32(a,uint32(bP))
r7=D3-1
*_i32(a,uint32(bP))=r7
if r7!=0{goto bt
}
Fn11415(m,bP)
a=m.M
D4=m.ExcPending
if D4!=0{goto a
}
bt: *_i32(a,uint32(j)+1480)=0
goto ex
ey:Fn11415(m,dJ)
a=m.M
D5=m.ExcPending
if D5!=0{goto a
}
goto ez
eA:Fn11415(m,r8)
a=m.M
D6=m.ExcPending
if D6!=0{goto a
}
goto eB
eC:if iq&1==0{goto bu
}
iu= *_i32(a,uint32(bN))
D8= *_i32(a,uint32(bN)+4)
r9= *_i32(a,uint32(bN)+8)
*_i32(a,uint32(g)+72)=r9
*_i32(a,uint32(g)+68)=D8
*_i32(a,uint32(g)+64)=iu
if r9&65280==0{goto bu
}
D9= *_i32(a,uint32(iu))
*_i32(a,uint32(iu))=D9+1
bu:if dK==0{goto bv
}
bQ= *_i32(a,uint32(aX))
if bQ==0{goto bv
}
bR=0
*_i32(a,uint32(bQ)+16)=bR
sa= *_i32(a,uint32(j)+1460)
*_i32(a,uint32(bQ)+20)=sa
Ea= *_i32(a,uint32(bQ)+12)
*_i32(a,uint32(bQ)+12)=Ea|1
Fn11210(m,aX,7,bR,bR,bR,bR,sa)
a=m.M
Eb=m.ExcPending
if Eb!=0{goto a
}
bv:if ip&32!=0{goto jL
}
jM: *_i64(a,uint32(g)+120)=0
Ee= *_i32(a,uint32(g)+100)
*_i32(a,uint32(g)+100)=Ee|ir
bS=g+82
iv=15
if(bS^s)&3!=0{goto jN
}
if s&3==0{goto jO
}
sb=int32(*_u8(a,uint32(s)))
*_u8(a,uint32(bS))=uint8(sb)
if sb==0{goto jP
}
iw=g+83
sc=14
dL=s+1
if dL&3==0{U=iw
G=dL
V=sc
bT=1
goto H
}
sd=int32(*_u8(a,uint32(dL)))
*_u8(a,uint32(iw))=uint8(sd)
if sd==0{aY=iw
aZ=dL
a0=sc
goto l
}
ix=g+84
se=13
dM=s+2
if dM&3==0{U=ix
G=dM
V=se
bT=1
goto H
}
sf=int32(*_u8(a,uint32(dM)))
*_u8(a,uint32(ix))=uint8(sf)
if sf==0{aY=ix
aZ=dM
a0=se
goto l
}
sg=3
iy=g+85
sh=12
dN=s+sg
if dN&sg==0{U=iy
G=dN
V=sh
bT=1
goto H
}
si=int32(*_u8(a,uint32(dN)))
*_u8(a,uint32(iy))=uint8(si)
if si==0{aY=iy
aZ=dN
a0=sh
goto l
}
U=g+86
G=s+4
V=11
bT=1
H:if bT==0{dS=U
dT=G
goto af
}
Ef=int32(*_u8(a,uint32(G)))
if Ef==0{bU=U
bV=G
bW=V
goto ag
}
if uint32(V)<4{bU=U
bV=G
bW=V
goto ag
}
dO=U
dP=G
iz=V
jQ:iA= *_i32(a,uint32(dP))
sj= -2139062144
if(16843008-iA|iA)&sj!=sj{aY=dO
aZ=dP
a0=iz
goto l
}
*_i32(a,uint32(dO))=iA
iB=4
sk=dO+iB
sl=dP+iB
iC=iz-iB
if 3<uint32(iC){dO=sk
dP=sl
iz=iC
goto jQ
}
bU=sk
bV=sl
bW=iC
ag:if bW==0{dS=bU
dT=bV
goto af
}
aY=bU
aZ=bV
a0=bW
l:dQ=aY
dR=aZ
sm=a0
jR:sn=int32(*_u8(a,uint32(dR)))
*_u8(a,uint32(dQ))=uint8(sn)
if sn==0{dS=dQ
dT=dR
goto af
}
iD=1
so=dQ+iD
sp=dR+iD
sq=sm-iD
if sq!=0{dQ=so
dR=sp
sm=sq
goto jR
}
dS=so
dT=sp
af:Eg=0
*_u8(a,uint32(dS))=uint8(Eg)
Eh=Fn37997(m,dT)
a=m.M
sr= *_i32(a,uint32(j)+1456)
if sr!=0{goto jS
}
bw:sL= *_i64(a,uint32(g)+144)
sM= *_i64(a,uint32(g)+136)
if base.B2i32(dK==0)|base.B2i32(sL<=sM)!=0{l=j
n=g
goto b
}
bX= *_i32(a,uint32(aX))
if bX==0{l=j
n=g
goto b
}
Ej=int32(*_u8(a,uint32(bX)+12))
if Ej&1==0{l=j
n=g
goto b
}
Ek= *_i32(a,uint32(bX)+16)
ss=Ek+base.I32_wrap_i64(sL-sM)
*_i32(a,uint32(bX)+16)=ss
iE=0
El= *_i32(a,uint32(bX)+20)
Fn11210(m,aX,7,iE,iE,iE,ss,El)
a=m.M
Em=m.ExcPending
if Em!=0{goto a
}
l=j
n=g
goto b
jL:Ec=Fn11214(m,g,5,it,0)
a=m.M
Ed=m.ExcPending
if Ed!=0{goto a
}
goto jM
jN:bU=bS
bV=s
bW=iv
goto ag
jO:U=bS
G=s
V=iv
bT=1
goto H
jP:aY=bS
aZ=s
a0=iv
goto l
jS:Fn11132(m,g+8,sr)
a=m.M
Ei=m.ExcPending
if Ei!=0{goto a
}
goto bw
goto bw
}
func Fn11312(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var iw,b,ix,iy,iz,iA,cD,iB,c,iC,iD,iE,iF,cE,iG,d int32
var cF,iH,iI,ac,bo,cG,cH,iJ,iK,iL,iM,iN,iO,cI,iP,cJ int32
var iQ,cK,iR,cL,iS,iT,iU,iV,iW,cM,iX,p,iY,iZ,i0,i1 int32
var l,bp,cN,i2,cO,i3,cP,i4,cQ,i5,i6,i7,i8,cR,i9,ja int32
var cS,jb,cT,jc,jd,cU,je,jf,bq,ad,cV,cW,jg,jh,ji,jj int32
var cX,jk,jl,jm,br,jn,bs,jo,jp,bt,cY,jq,cZ,jr,js,jt int32
var ju,c0,jv,c1,jw,c2,jx,c3,jy,jz,c4,jA,c5,jB,jC,O int32
var c6,jD,jE,jF,jG,jH,jI,c7,jJ,P,jK,jL,c8,jM,c9,jN int32
var da,db,jO,bu,dc,jP,dd,de,jQ,df,jR,dg,jS,jT,jU,dh int32
var jV,jW,di,jX,dj,jY,jZ,dk,j0,j1,dl,dm,j2,j3,j4,dn int32
var j5,j6,j7,j8,bv,j9,do,ka,kb,kc,ae,kd,dp,ke,kf,dq int32
var kg,kh,dr,ki,ds,kj,kk,dt,kl,km,bw,kn,du,ko,dv,kp int32
var dw,dx,af,kq,kr,ks,kt,ku,kv,dy,kw,dz,kx,dA,ky,g int32
var kz,dB,dC,kA,kB,dD,kC,kD,dE,kE,kF,kG,kH,dF,kI,kJ int32
var dG,kK,dH,kL,kM,kN,kO,dI,kP,kQ,kR,kS,kT,kU,dJ,dK int32
var kV,kW,kX,ag,kY,kZ,k0,dL,k1,dM,k2,k3,k4,k5,k6,k7 int32
var k8,dN,k9,dO,la,lb,lc,ld,dP,le,dQ,lf,dR,lg,lh,dS int32
var li,dT,lj,lk,dU,ll,lm,ah,ln,Q,lo,lp,lq,lr,ls,bx int32
var dV,lt,q,dW,dX,lu,lv,ai,dY,lw,dZ,lx,ly,lz,lA,aj int32
var lB,d0,lC,d1,by,ak,lD,lE,lF,d2,lG,d3,lH,lI,bz,lJ int32
var lK,lL,lM,lN,d4,lO,lP,d5,lQ,d6,lR,lS,lT,d7,lU,d8 int32
var lV,d9,lW,ea,lX,al,am,eb,lY,ec,bA,ed,f,e,z,lZ int32
var an,ee,l3,ef,l4,eg,l5,j,eh,ei,l6,l7,ej,l8,l9,ek int32
var ma,el,mb,mc,em,md,me,mf,mg,mh,mi,mj,mk,en,ml,eo int32
var mm,mn,ep,mo,eq,mp,mq,er,mr,ms,mt,mu,mv,mw,mx,ao int32
var my,mz,mA,es,mB,mC,mD,mE,mF,et,mG,eu,mH,mI,ev,mJ int32
var ew,mK,mL,mM,ex,mN,ey,mO,mP,mQ,ez,mR,mS,mT,eA,mU int32
var eB,mV,mW,eC,mX,eD,mY,mZ,m0,m1,m2,m3,bB,m4,eE,m5 int32
var m6,m7,eF,m8,eG,m9,na,eH,nb,eI,nc,nd,ne,eJ,nf,eK int32
var ng,nh,ni,eL,nj,eM,nk,nl,nm,eN,nn,eO,no,np,nq,eP int32
var nr,ns,nt,nu,nv,nw,nx,ny,nz,ap,nA,eQ,bC,nB,aq,ar int32
var nC,nD,eR,R,bD,nE,nF,nG,nH,nI,A,nJ,bE,nK,eS,bF int32
var nL,B,eT,nM,nN,nO,nP,nQ,eU,nR,eV,nS,nT,eW,nU,eX int32
var nV,nW,nX,eY,nY,eZ,nZ,n0,n1,e0,n2,n3,n4,e1,n5,e2 int32
var n6,n7,e3,n8,e4,n9,oa,ob,oc,od,oe,of,e5,og,e6,oh int32
var oi,e7,oj,e8,ok,ol,om,e9,on,fa,oo,op,oq,fb,or,fc int32
var os,ot,ou,fd,ov,fe,ow,ox,ff,oy,fg,oz,fh,oA,fi,oB int32
var oC,oD,fj,bG,oE,as,at,oF,oG,fk,S,bH,oH,oI,oJ,oK int32
var oL,C,oM,bI,oN,fl,bJ,oO,D,oP,oQ,oR,oS,oT,oU,oV int32
var oW,fm,oX,fn,oY,oZ,bK,o0,fo,o1,o2,fp,o3,fq,o4,o5 int32
var fr,o6,o7,fs,o8,ft,o9,pa,pb,bL,pc,fu,pd,fv,pe,fw int32
var pf,pg,ph,pi,au,pj,fx,pk,pl,fy,pm,fz,pn,po,pp,fA int32
var pq,pr,fB,ps,pt,fC,pu,pv,av,pw,px,fD,py,fE,pz,pA int32
var pB,pC,fF,pD,pE,pF,aw,pG,pH,fG,pI,fH,pJ,pK,pL,pM int32
var fI,pN,pO,pP,pQ,ax,pR,pS,fJ,pT,fK,pU,pV,pW,pX,pY int32
var pZ,ay,p0,p1,fL,p2,fM,p3,p4,p5,p6,fN,p7,p8,fO,az int32
var p9,qa,fP,qb,fQ,qc,qd,qe,fR,qf,qg,fS,qh,fT,qi,fU int32
var qj,fV,qk,ql,fW,qm,fX,qn,qo,fY,qp,qq,qr,qs,qt,T int32
var qu,h,bM,r,bN,qv,fZ,bO,f0,aA,aB,f1,qw,qx,f2,bP int32
var f3,bQ,bR,f4,f5,qy,qz,f6,qA,f7,qB,f8,f9,aC,qC,ga int32
var bS,bT,gb,s,bU,qD,gc,bV,gd,aD,aE,ge,qE,qF,gf,bW int32
var gg,bX,bY,gh,qG,aF,gi,qH,gj,qI,gk,qJ,qK,gl,gm,U int32
var gn,aG,qL,qM,gp,qN,gq,qO,qP,qQ,qR,qS,qT,aH,E,gr int32
var gs,qU,aI,gt,qV,qW,qX,qY,qZ,q0,q1,q2,q3,gu,V,bZ int32
var q4,q5,q6,q7,q8,F,b0,b1,q9,ra,gv,t,aJ,rb,rc,gw int32
var rd,gx,re,rf,rg,rh,ri,rj,rk,aK,rl,rm,gy,rn,gz,ro int32
var rp,rq,rr,rs,G,gA,rt,aL,u,gB,ru,aM,gC,rv,rw,rx int32
var ry,rz,rA,rB,rC,rD,gD,W,b2,rE,rF,rG,rH,rI,H,b3 int32
var k,rJ,rK,rL,gE,gF,rM,rN,rO,rP,gG,n,aN,rQ,rR,gH int32
var rS,gI,rT,rU,rV,rW,rX,b4,rY,aO,aP,rZ,r0,gJ,X,b5 int32
var r1,r2,r3,r4,r5,I,r6,b6,r7,gK,b7,r8,J,gL,r9,sa int32
var gM,sb,gN,sc,sd,gO,se,sf,sg,gP,sh,aQ,si,Y,sj,v int32
var i,b8,aR,sk,b9,ca,Z,gQ,cb,gR,gS,gT,cc,sl,gU,gV int32
var gW,sm,K,gX,sn,so,gY,sp,gZ,sq,g0,g1,aS,sr,g2,cd int32
var ce,cf,ss,g3,cg,g4,aT,aU,g5,st,su,g6,ch,g7,ci,cj int32
var L,aV,g8,sv,sw,sx,sy,g9,aW,N,ha,sz,sA,hb,sB,hc int32
var sC,sD,hd,sE,he,sF,sG,hf,sH,hg,sI,sJ,sK,sL,hh,hi int32
var sM,sN,sO,sP,hj,aa,ck,aX,sQ,sR,hk,sS,hl,sT,sU,sV int32
var aY,sW,hm,hn,ho,hp,sX,sY,hq,sZ,hr,s0,s1,s2,hs,s3 int32
var s4,ht,s5,s6,s7,aZ,s8,s9,hu,ta,hv,tb,tc,td,hw,hx int32
var te,tf,hy,tg,th,hz,ti,hA,tj,tk,hB,tl,hC,hD,hE,tm int32
var cl,a0,tn,a1,a2,hF,o,ab,to,tp,tq,tr,ts,a3,a4,hG int32
var tt,tu,tv,tw,tx,hH,a5,ty,cm,a6,tz,hI,tA,tB,tC,tD int32
var tE,cn,tF,tG,tH,tI,tJ,tK,hJ,tL,hK,hL,hM,a7,tM,tN int32
var tO,tP,tQ,tR,tS,hN,hO,hP,co,tT,tU,tV,tW,tX,tY,tZ int32
var hQ,hR,hS,cp,hT,hU,t0,hV,t1,t2,t3,a8,t4,t5,hW,t6 int32
var hX,t7,t8,t9,hY,ua,hZ,ub,h0,uc,ud,ue,uf,ug,a9,h1 int32
var uh,ui,uj,uk,h2,ul,ba,um,bb,h3,un,uo,up,uq,h4,ur int32
var bc,us,h5,h6,w,cq,ut,h7,cr,h8,bd,be,h9,uu,uv,ia int32
var cs,ib,ct,bf,ic,uw,ux,uy,cu,bg,uz,uA,id,uB,ie,uC int32
var uD,uE,uF,ig,uG,uH,bh,uI,uJ,uK,ih,uL,ii,uM,uN,uO int32
var uP,ij,ik,uQ,uR,uS,bi,uT,uU,uV,il,uW,im,uX,uY int32
var uZ,u0,u1,u2,u3,in,u4,u5,cv,u6,bj,u7,u8,io,u9,va int64
var cw,vb,vc,vd,bk,ve,vf,vg,bl,vh,vi,ip,cx,iq,cy,bm int64
var bn,vj,vk,ir,vl,vm,cz,vn,is,vo,vp,cA,vq int64
var x,vr,cB,y,vs,cC,it,iu,iv float64
_,_,_,_,_,_,_=mE,nP,oV,u4,u9,vl,vo
iw=m.G0
b=iw-48
m.G0=b
ix=int32(*_u8(a,uint32(l1)+25))
if ix==1{goto a4
}
cD= *_i32(a,uint32(l2))
if cD== -1{c=0
goto S
}
iB= *_i32(a,uint32(l0)+56)
c=iB+cD<<4
S:iC=int32(*_u8(a,uint32(l1)+26))
if iC==1{goto a5
}
cE= *_i32(a,uint32(l2)+4)
if cE== -1{d=0
goto T
}
iG= *_i32(a,uint32(l0)+56)
d=iG+cE<<4
T:cF=int32(*_u8(a,uint32(l1)+24))
switch cF-22{case 0:goto a6
case 1:goto a7
case 2:goto a8
case 3,4,5,6,7,8,9,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,44,45,47,48,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94:al=l1
am=l2
goto E
case 10,11:goto a9
case 43,95:goto ba
case 46:goto bb
case 49:g=0
goto U
case 50:goto bc
default:}
if cF!=147{al=l1
am=l2
goto E
}
iH= *_i32(a,uint32(l0)+56)
iI= *_i32(a,uint32(l2)+8)
ac=iH+iI<<4
bo=int32(*_u8(a,uint32(ac)+8))
if bo!=254{goto bd
}
be:cH= *_i32(a,uint32(l2)+20)
if cH<0{goto a
}
Fn11315(m,l0,l0,cH,l0+80)
a=m.M
iJ=m.ExcPending
if iJ!=0{goto b
}
a:m.G0=b+48
return
a4:iy= *_i32(a,uint32(l0))
iz= *_i32(a,uint32(iy)+124)
iA= *_i32(a,uint32(l1)+4)
c=iz+iA<<4
goto S
a5:iD= *_i32(a,uint32(l0))
iE= *_i32(a,uint32(iD)+124)
iF= *_i32(a,uint32(l1)+8)
d=iE+iF<<4
goto T
V: *_i32(a,uint32(b)+32)=ij
if d==0{goto bf
}
uR=Fn11318(m,b+32,d)
a=m.M
uS=m.ExcPending
if uS!=0{goto b
}
bi= *_i32(a,uint32(l2)+12)
if uR==0{goto bg
}
if bi<0{goto g
}
Fn11315(m,l0,l0,bi,l0+80)
a=m.M
uU=m.ExcPending
if uU!=0{goto b
}
g:uV=int32(*_u8(a,uint32(b)+41))
if uV==0{goto a
}
il= *_i32(a,uint32(b)+32)
uW= *_i32(a,uint32(il))
im=uW-1
*_i32(a,uint32(il))=im
if im!=0{goto a
}
uX= *_i32(a,uint32(b)+32)
Fn13802(m,uX)
a=m.M
uY=m.ExcPending
if uY!=0{goto b
}
goto a
W: *_i32(a,uint32(b)+40)=509
uO=Fn13254(m)
a=m.M
uP=m.ExcPending
if uP!=0{goto b
}
ij=uO
goto V
X: *_i32(a,uint32(b)+32)=ig
uG=Fn11322(m,b+32,d)
a=m.M
uH=m.ExcPending
if uH!=0{goto b
}
bh= *_i32(a,uint32(l2)+12)
if uG==0{goto bh
}
if bh<0{goto F
}
Fn11315(m,l0,l0,bh,l0+80)
a=m.M
uJ=m.ExcPending
if uJ!=0{goto b
}
F:uK=int32(*_u8(a,uint32(b)+41))
if uK==0{goto a
}
ih= *_i32(a,uint32(b)+32)
uL= *_i32(a,uint32(ih))
ii=uL-1
*_i32(a,uint32(ih))=ii
if ii!=0{goto a
}
uM= *_i32(a,uint32(b)+32)
Fn13802(m,uM)
a=m.M
uN=m.ExcPending
if uN!=0{goto b
}
goto a
h:Fn11315(m,l0,l0,a1,l0+80)
a=m.M
uF=m.ExcPending
if uF!=0{goto b
}
goto a
i:if hF!=255{goto a
}
h5= -1
h6= *(*int32)(unsafe.Add(a,_consts[56]))
w= *_i32(a,uint32(a3+ts<<4))
is= *_i64(a,uint32(w)+8)
if is==0{goto bi
}
cA=is
bj:cq= *_i32(a,uint32(h6)+16)
ut= *_i32(a,uint32(h6)+12)
h7= *_i32(a,uint32(cq+(ut|base.I32_wrap_i64(cA))<<2))
if h7== -1{goto bk
}
cr=h7+cq
h8= *_i32(a,uint32(cr)+24)
if h8==w{ct=cr
goto Y
}
bd=cr
be=h8
bl:vq= *_i64(a,uint32(bd)+16)
if vq!=cA{goto G
}
if be==0{goto G
}
h9= *_i32(a,uint32(be)+16)
uu= *_i32(a,uint32(w)+16)
if h9!=uu{goto G
}
uv=Fn37983(m,be+20,w+20,h9)
a=m.M
if uv==0{ct=bd
goto Y
}
G:ia= *_i32(a,uint32(bd)+12)
if ia== -1{goto bm
}
cs=ia+cq
ib= *_i32(a,uint32(cs)+24)
if ib!=w{bd=cs
be=ib
goto bl
}
ct=cs
Y:bf=ct
Z:if bf==0{cu=h5
goto aa
}
ic= *_i32(a,uint32(bf))
uw=int32(*_u8(a,uint32(ic)))
if uw!=1{cu=h5
goto aa
}
ux=Fn11325(m,cl,b+32,ic,ab,b+16)
a=m.M
uy=m.ExcPending
if uy!=0{goto b
}
cu=ux
aa:bg= *_i32(a,uint32(e)+20)
if cu==0{goto bn
}
if bg<0{goto a
}
Fn11315(m,l0,l0,bg,l0+80)
a=m.M
uE=m.ExcPending
if uE!=0{goto b
}
goto a
H:if ab==1{goto i
}
a9= *_i32(a,uint32(o)+40)
h1=int32(*_u8(a,uint32(a9)+24))
if base.B2i32(h1!=117)&base.B2i32(h1!=65)!=0{goto h
}
uh=int32(*_u8(a,uint32(a9)+25))
if uh!=1{goto bo
}
ul= *_i32(a,uint32(a9)+4)
ba=a3+ul<<4
bp: *_i32(a,uint32(b)+20)=ba
if ba==0{goto ab
}
um=int32(*_u8(a,uint32(ba)+8))
switch um-253{case 0,1:goto h
case 2:goto a
default:}
ab:if ab==2{goto i
}
bb= *_i32(a,uint32(o)+44)
h3=int32(*_u8(a,uint32(bb)+24))
if base.B2i32(h3!=117)&base.B2i32(h3!=65)!=0{goto h
}
un=int32(*_u8(a,uint32(bb)+25))
if un!=1{goto bq
}
ur= *_i32(a,uint32(bb)+4)
bc=a3+ur<<4
br: *_i32(a,uint32(b)+24)=bc
if bc==0{goto i
}
us=int32(*_u8(a,uint32(bc)+8))
switch us-253{case 0,1:goto h
case 2:goto a
default:goto i
}
bs: *_i32(a,uint32(b)+40)=508
uf=Fn13254(m)
a=m.M
ug=m.ExcPending
if ug!=0{goto b
}
ig=uf
goto X
bt:if 0<=ad{goto W
}
goto a
ac:j=int32(*_u8(a,uint32(f)+24))
switch j-1{case 0,1,2,3,4,5,6,7,8,9,10,11,14,15,16,17,18,19,20,47,52,195:goto bu
case 12,13:goto bv
default:case 25,26,27,28:goto bw
case 30,151,166,168:goto bx
case 33,34:goto by
case 35,36:goto bz
case 45,46,51:goto bA
case 50:goto bB
case 53:goto bC
case 54,55:goto bD
case 80,89,97:goto bE
case 81,90:goto bF
case 108:goto bG
case 114:goto bH
case 120:goto bI
case 122:goto bJ
case 128:goto bK
case 131,132,133,134:goto bL
case 137:goto bM
case 147:goto bN
case 153:goto bO
case 165:goto bP
case 188:goto bQ
case 189:goto bR
case 193:goto bS
case 197:goto bT
case 203,204,205,206:goto bU
}
hY= *_i32(a,uint32(e)+20)
if 0<=hY{goto bV
}
bW:hZ= *_i32(a,uint32(e)+12)
if 0<=hZ{goto bX
}
bY:h0= *_i32(a,uint32(e)+16)
if h0<0{goto a
}
Fn11315(m,l0,l0,h0,l0+80)
a=m.M
uc=m.ExcPending
if uc!=0{goto b
}
goto a
ad:ee= *_i32(a,uint32(an)+20)
if 0<=ee{goto bZ
}
b0:ef= *_i32(a,uint32(an)+12)
if 0<=ef{goto b1
}
b2:eg= *_i32(a,uint32(an)+16)
if eg<0{goto a
}
Fn11315(m,l0,l0,eg,l0+80)
a=m.M
l5=m.ExcPending
if l5!=0{goto b
}
goto a
ae:if d==0{goto ac
}
lZ=int32(*_u8(a,uint32(d)+8))
if lZ!=254{goto ac
}
an=e
goto ad
af:if ed&255==254{an=bA
goto ad
}
f=ec
e=bA
z=1
goto ae
E:eb=0
if c==eb{f=al
e=am
z=eb
goto ae
}
lY=int32(*_u8(a,uint32(c)+8))
ec=al
bA=am
ed=lY
goto af
a9:d7= *_i32(a,uint32(l2)+20)
if 0<=d7{goto b3
}
b4:d8= *_i32(a,uint32(l2)+12)
if 0<=d8{goto b5
}
b6:d9= *_i32(a,uint32(l2)+16)
if 0<=d9{goto b7
}
b8:ea= *_i32(a,uint32(l2)+48)
if 0<=ea{goto b9
}
ca:al=l1+28
am=l2+36
goto E
bb:bz= *_i32(a,uint32(l2)+20)
if bz<0{goto a
}
lJ= *_i32(a,uint32(l0)+4)
lK= *_i32(a,uint32(lJ)+40)
lL=int32(*_u8(a,uint32(lK+bz<<5)+28))
if lL&48==16{goto cb
}
Fn11315(m,l0,l0,bz,l0+80)
a=m.M
lT=m.ExcPending
if lT!=0{goto b
}
goto a
cc:if bo==255{goto a
}
if cG==255{goto a
}
if bo==1{goto cd
}
uZ= *_i64(a,uint32(ac))
lm= *_i32(a,uint32(ac)+8)
*_i32(a,uint32(b)+40)=lm
*_i64(a,uint32(b)+32)=uZ
*_i32(a,uint32(ac)+8)=1
ah=b+32
ln=int32(*_u8(a,uint32(c)+8))
if ln!=7{by= -1
goto ag
}
Q= *_i32(a,uint32(ah))
lo= *_i32(a,uint32(Q))
if uint32(lo)<2{goto ah
}
lp=Fn13279(m,Q)
a=m.M
lq=m.ExcPending
if lq!=0{goto b
}
*_i32(a,uint32(ah)+8)=775
*_i32(a,uint32(ah))=lp
lr=int32(*_u8(a,uint32(Q)+4))
if lr&64!=0{goto ah
}
ls= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=ls-1
ah:bx= *_i32(a,uint32(c))
dV= *_i32(a,uint32(bx)+20)
if dV!=0{goto ce
}
cf:by=0
ag:ak= *_i32(a,uint32(l2)+20)
if by==0{goto cg
}
if ak<0{goto I
}
Fn11315(m,l0,l0,ak,l0+80)
a=m.M
lE=m.ExcPending
if lE!=0{goto b
}
I:lF=int32(*_u8(a,uint32(b)+41))
if lF==0{goto a
}
d2= *_i32(a,uint32(b)+32)
lG= *_i32(a,uint32(d2))
d3=lG-1
*_i32(a,uint32(d2))=d3
if d3!=0{goto a
}
lH= *_i32(a,uint32(b)+32)
Fn13802(m,lH)
a=m.M
lI=m.ExcPending
if lI!=0{goto b
}
goto a
U:if c!=0{goto ch
}
ci:if d==0{goto ai
}
dB=int32(*_u8(a,uint32(d)+8))
if dB==255{goto a
}
if dB!=1{goto ai
}
dC= *_i32(a,uint32(l2)+20)
if dC<0{goto a
}
Fn11315(m,l0,l0,dC,l0+80)
a=m.M
kA=m.ExcPending
if kA!=0{goto b
}
goto a
bc:ku= *_i32(a,uint32(l0)+56)
kv= *_i32(a,uint32(l2)+8)
dy=ku+kv<<4
kw=int32(*_u8(a,uint32(dy)+8))
switch kw-254{case 0:goto cj
case 1:goto a
default:g=dy
goto U
}
ba:du= *_i32(a,uint32(l0)+52)
if du==0{goto a
}
ko= *_i32(a,uint32(l0))
dv= *_i32(a,uint32(ko)+68)
kp=base.I32_div_s(l1-dv,int32(7))
dw=int32(*_u8(a,uint32(c)+8))
if dw==255{goto a
}
dx= *_i32(a,uint32(kp+du))
if dx==0{goto a
}
af= *_i32(a,uint32(dx)+8)
if af==0{goto a
}
kq=int32(*_u8(a,uint32(af)+24))
if kq!=129{goto a
}
kr= *_i32(a,uint32(l0)+4)
ks= *_i32(a,uint32(kr)+36)
kt=base.I32_div_s(af-dv,int32(28))
ec=af
bA=ks+kt*36
ed=dw
goto af
a8:O= *_i32(a,uint32(l2)+12)
if O<0{goto aj
}
c6= *_i32(a,uint32(l0)+4)
jD= *_i32(a,uint32(c6)+40)
jE=int32(*_u8(a,uint32(jD+O<<5)+28))
if jE&48!=16{goto aj
}
jF=int32(*_u8(a,uint32(l1)+53))
if jF==1{goto ck
}
c7= *_i32(a,uint32(l2)+36)
if c7== -1{P=0
goto ak
}
jJ= *_i32(a,uint32(l0)+56)
P=jJ+c7<<4
ak:jK= *_i32(a,uint32(c6)+44)
jL= *_i32(a,uint32(l2))
c8= *_i32(a,uint32(jK+jL*40)+32)
if c8!=0{goto cl
}
cm:c9= *_i32(a,uint32(l2)+20)
if 0<=c9{goto cn
}
db=O
co:Fn11315(m,l0,l0,db,l0+80)
a=m.M
jO=m.ExcPending
if jO!=0{goto b
}
goto a
a7:iT=int32(*_u8(a,uint32(l1)+53))
if iT==1{goto cp
}
cM= *_i32(a,uint32(l2)+36)
if cM== -1{p=0
goto al
}
iX= *_i32(a,uint32(l0)+56)
p=iX+cM<<4
al:iY= *_i32(a,uint32(l0)+4)
iZ= *_i32(a,uint32(iY)+44)
i0= *_i32(a,uint32(l2))
i1=int32(*_u16(a,uint32(iZ+i0*40)))
if i1&1022!=0{goto cq
}
l=28089048
cr:bp=int32(*_u8(a,uint32(l)+8))
switch bp-254{case 0:goto cs
case 1:goto a
default:}
cP=int32(*_u8(a,uint32(p)+8))
if cP==255{goto a
}
if d==0{goto ct
}
i4=int32(*_u8(a,uint32(d)+8))
switch i4-254{case 0:goto cu
case 1:goto a
default:}
ct:if cP==254{goto cv
}
cX=253
if bp==cX{goto cw
}
br= *_i32(a,uint32(l))
jn= *_i32(a,uint32(l)+4)
bs= *_i32(a,uint32(l)+8)
*_i32(a,uint32(b)+40)=bs
*_i32(a,uint32(b)+36)=jn
*_i32(a,uint32(b)+32)=br
if bs&65280==0{bt=bs
goto am
}
jo= *_i32(a,uint32(br))
*_i32(a,uint32(br))=jo+1
jp=int32(*_u8(a,uint32(b)+40))
bt=jp
am:if d!=0{goto an
}
if bt&255!=253{goto an
}
cY= *_i32(a,uint32(l2)+20)
if 0<=cY{goto cx
}
cy:cZ= *_i32(a,uint32(l2)+12)
if cZ<0{goto m
}
Fn11315(m,l0,l0,cZ,b+32)
a=m.M
jr=m.ExcPending
if jr!=0{goto b
}
m:jz=int32(*_u8(a,uint32(b)+41))
if jz==0{goto a
}
c4= *_i32(a,uint32(b)+32)
jA= *_i32(a,uint32(c4))
c5=jA-1
*_i32(a,uint32(c4))=c5
if c5!=0{goto a
}
jB= *_i32(a,uint32(b)+32)
Fn13802(m,jB)
a=m.M
jC=m.ExcPending
if jC!=0{goto b
}
goto a
a6:iK=int32(*_u8(a,uint32(c)+8))
if iK!=254{goto ao
}
iL= *_i32(a,uint32(l0)+4)
iM= *_i32(a,uint32(iL)+44)
iN= *_i32(a,uint32(l2))
iO=int32(*_u8(a,uint32(iM+iN*40)+1))
if iO&4==0{goto ao
}
cI= *_i32(a,uint32(l2)+12)
if 0<=cI{goto cz
}
cA:cJ= *_i32(a,uint32(l2)+20)
if cJ<0{goto a
}
Fn11315(m,l0,l0,cJ,l0+80)
a=m.M
iQ=m.ExcPending
if iQ!=0{goto b
}
goto a
bd:cG=int32(*_u8(a,uint32(c)+8))
if cG!=254{goto cc
}
goto be
b:return
ao:cK= *_i32(a,uint32(l2)+12)
if 0<=cK{goto cB
}
cC:cL= *_i32(a,uint32(l2)+20)
if cL<0{goto a
}
Fn11315(m,l0,l0,cL,d)
a=m.M
iS=m.ExcPending
if iS!=0{goto b
}
goto a
cz:Fn11315(m,l0,l0,cI,l0+80)
a=m.M
iP=m.ExcPending
if iP!=0{goto b
}
goto cA
cB:Fn11315(m,l0,l0,cK,d)
a=m.M
iR=m.ExcPending
if iR!=0{goto b
}
goto cC
cp:iU= *_i32(a,uint32(l0))
iV= *_i32(a,uint32(iU)+124)
iW= *_i32(a,uint32(l1)+32)
p=iV+iW<<4
goto al
cs:cN= *_i32(a,uint32(l2)+20)
if 0<=cN{goto cD
}
cE:cO= *_i32(a,uint32(l2)+12)
if cO<0{goto a
}
Fn11315(m,l0,l0,cO,l0+80)
a=m.M
i3=m.ExcPending
if i3!=0{goto b
}
goto a
cq:l=c
goto cr
cD:Fn11315(m,l0,l0,cN,l0+80)
a=m.M
i2=m.ExcPending
if i2!=0{goto b
}
goto cE
cu:cQ= *_i32(a,uint32(l2)+20)
if 0<=cQ{goto cF
}
cG:i6= *_i32(a,uint32(l2)+12)
if i6<0{goto a
}
*_i32(a,uint32(b)+40)=509
i7=Fn13254(m)
a=m.M
i8=m.ExcPending
if i8!=0{goto b
}
*_i32(a,uint32(b)+32)=i7
cR= *_i32(a,uint32(l2)+12)
if 0<=cR{goto cH
}
cI:cS= *_i32(a,uint32(b)+32)
jb= *_i32(a,uint32(cS))
cT=jb-1
*_i32(a,uint32(cS))=cT
if cT!=0{goto a
}
jc= *_i32(a,uint32(b)+32)
Fn13802(m,jc)
a=m.M
jd=m.ExcPending
if jd!=0{goto b
}
goto a
cF:Fn11315(m,l0,l0,cQ,l0+80)
a=m.M
i5=m.ExcPending
if i5!=0{goto b
}
goto cG
cH:Fn11315(m,l0,l0,cR,b+32)
a=m.M
i9=m.ExcPending
if i9!=0{goto b
}
ja=int32(*_u8(a,uint32(b)+41))
if ja==0{goto a
}
goto cI
cv:cU= *_i32(a,uint32(l2)+20)
if 0<=cU{goto cJ
}
bq=bp
cK:ad= *_i32(a,uint32(l2)+12)
cV=bq&255
switch cV-1{case 0:goto bt
case 1,6:goto cL
case 2,3,4,5:goto ap
default:}
if cV!=253{goto ap
}
cL:if ad<0{goto a
}
cW=1
if uint32((bq-cW)&255)<=uint32(cW){goto W
}
*_i32(a,uint32(b)+40)=509
jg= *_i32(a,uint32(l))
jh=Fn13279(m,jg)
a=m.M
ji=m.ExcPending
if ji!=0{goto b
}
ij=jh
goto V
cJ:Fn11315(m,l0,l0,cU,l0+80)
a=m.M
je=m.ExcPending
if je!=0{goto b
}
jf=int32(*_u8(a,uint32(l)+8))
bq=jf
goto cK
ap:if ad<0{goto a
}
Fn11315(m,l0,l0,ad,l0+80)
a=m.M
jj=m.ExcPending
if jj!=0{goto b
}
goto a
cw: *_i32(a,uint32(b)+40)=509
jk= *_i32(a,uint32(l))
jl=Fn13279(m,jk)
a=m.M
jm=m.ExcPending
if jm!=0{goto b
}
*_i32(a,uint32(b)+32)=jl
bt=cX
goto am
an:js=Fn11316(m,b+32,p,d)
a=m.M
jt=m.ExcPending
if jt!=0{goto b
}
if js==0{goto cM
}
c2= *_i32(a,uint32(l2)+20)
if 0<=c2{goto cN
}
cO:c3= *_i32(a,uint32(l2)+12)
if c3<0{goto m
}
Fn11315(m,l0,l0,c3,l0+80)
a=m.M
jy=m.ExcPending
if jy!=0{goto b
}
goto m
cx:Fn11315(m,l0,l0,cY,p)
a=m.M
jq=m.ExcPending
if jq!=0{goto b
}
goto cy
cM:ju=int32(*_u8(a,uint32(p)+8))
if ju&254==252{goto cP
}
cQ:c0= *_i32(a,uint32(l2)+20)
if 0<=c0{goto cR
}
cS:c1= *_i32(a,uint32(l2)+12)
if c1<0{goto m
}
Fn11315(m,l0,l0,c1,b+32)
a=m.M
jw=m.ExcPending
if jw!=0{goto b
}
goto m
cP: *_i32(a,uint32(b)+40)=509
goto cQ
cR:Fn11315(m,l0,l0,c0,p)
a=m.M
jv=m.ExcPending
if jv!=0{goto b
}
goto cS
cN:Fn11315(m,l0,l0,c2,l0+80)
a=m.M
jx=m.ExcPending
if jx!=0{goto b
}
goto cO
aj:dt= *_i32(a,uint32(l2)+20)
if 0<=dt{goto cT
}
bw=O
cU:if bw<0{goto a
}
Fn11315(m,l0,l0,bw,l0+80)
a=m.M
kn=m.ExcPending
if kn!=0{goto b
}
goto a
ck:jG= *_i32(a,uint32(l0))
jH= *_i32(a,uint32(jG)+124)
jI= *_i32(a,uint32(l1)+32)
P=jH+jI<<4
goto ak
cV:bu=int32(*_u8(a,uint32(c)+8))
switch bu-254{case 0:goto cW
case 1:goto a
default:}
df=int32(*_u8(a,uint32(P)+8))
if df==255{goto a
}
jR=int32(*_u8(a,uint32(d)+8))
switch jR-254{case 0:goto cX
case 1:goto a
default:}
if df==254{goto cY
}
if bu==252{goto cZ
}
bv= *_i32(a,uint32(c))
j9= *_i32(a,uint32(c)+4)
do= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+40)=do
*_i32(a,uint32(b)+36)=j9
*_i32(a,uint32(b)+32)=bv
if do&65280==0{goto aq
}
ka= *_i32(a,uint32(bv))
*_i32(a,uint32(bv))=ka+1
aq:kb=Fn11317(m,b+32,P,d)
a=m.M
kc=m.ExcPending
if kc!=0{goto b
}
ae= *_i32(a,uint32(l2)+20)
if kb==0{goto c0
}
if 0<=ae{goto c1
}
c2:dq= *_i32(a,uint32(l2)+12)
if dq<0{goto J
}
Fn11315(m,l0,l0,dq,l0+80)
a=m.M
kg=m.ExcPending
if kg!=0{goto b
}
J:kh=int32(*_u8(a,uint32(b)+41))
if kh==0{goto a
}
dr= *_i32(a,uint32(b)+32)
ki= *_i32(a,uint32(dr))
ds=ki-1
*_i32(a,uint32(dr))=ds
if ds!=0{goto a
}
kj= *_i32(a,uint32(b)+32)
Fn13802(m,kj)
a=m.M
kk=m.ExcPending
if kk!=0{goto b
}
goto a
cl:jM= *_i32(a,uint32(c8)+16)
if jM&33024==32768{goto cV
}
goto cm
cn:Fn11315(m,l0,l0,c9,l0+80)
a=m.M
jN=m.ExcPending
if jN!=0{goto b
}
da= *_i32(a,uint32(l2)+12)
if da<0{goto a
}
db=da
goto co
cW:dc= *_i32(a,uint32(l2)+20)
if 0<=dc{goto c3
}
de=O
c4:Fn11315(m,l0,l0,de,l0+80)
a=m.M
jQ=m.ExcPending
if jQ!=0{goto b
}
goto a
c3:Fn11315(m,l0,l0,dc,l0+80)
a=m.M
jP=m.ExcPending
if jP!=0{goto b
}
dd= *_i32(a,uint32(l2)+12)
if dd<0{goto a
}
de=dd
goto c4
cX:dg= *_i32(a,uint32(l2)+20)
if 0<=dg{goto c5
}
c6: *_i32(a,uint32(b)+40)=508
jT=Fn13254(m)
a=m.M
jU=m.ExcPending
if jU!=0{goto b
}
*_i32(a,uint32(b)+32)=jT
dh= *_i32(a,uint32(l2)+12)
if 0<=dh{goto c7
}
c8:di= *_i32(a,uint32(b)+32)
jX= *_i32(a,uint32(di))
dj=jX-1
*_i32(a,uint32(di))=dj
if dj!=0{goto a
}
jY= *_i32(a,uint32(b)+32)
Fn13802(m,jY)
a=m.M
jZ=m.ExcPending
if jZ!=0{goto b
}
goto a
c5:Fn11315(m,l0,l0,dg,l0+80)
a=m.M
jS=m.ExcPending
if jS!=0{goto b
}
goto c6
c7:Fn11315(m,l0,l0,dh,b+32)
a=m.M
jV=m.ExcPending
if jV!=0{goto b
}
jW=int32(*_u8(a,uint32(b)+41))
if jW==0{goto a
}
goto c8
cY:dk= *_i32(a,uint32(l2)+20)
if 0<=dk{goto c9
}
dl=bu
da:dm=dl&255
if uint32(dm-1)<2{goto bs
}
if dm==252{goto db
}
dn= *_i32(a,uint32(l2)+12)
if dn<0{goto a
}
Fn11315(m,l0,l0,dn,l0+80)
a=m.M
j5=m.ExcPending
if j5!=0{goto b
}
goto a
c9:Fn11315(m,l0,l0,dk,l0+80)
a=m.M
j0=m.ExcPending
if j0!=0{goto b
}
j1=int32(*_u8(a,uint32(c)+8))
dl=j1
goto da
db: *_i32(a,uint32(b)+40)=508
j2= *_i32(a,uint32(c))
j3=Fn13279(m,j2)
a=m.M
j4=m.ExcPending
if j4!=0{goto b
}
ig=j3
goto X
cZ: *_i32(a,uint32(b)+40)=508
j6= *_i32(a,uint32(c))
j7=Fn13279(m,j6)
a=m.M
j8=m.ExcPending
if j8!=0{goto b
}
*_i32(a,uint32(b)+32)=j7
goto aq
c0:if 0<=ae{goto dc
}
dd:dp= *_i32(a,uint32(l2)+12)
if dp<0{goto J
}
Fn11315(m,l0,l0,dp,b+32)
a=m.M
ke=m.ExcPending
if ke!=0{goto b
}
goto J
dc:Fn11315(m,l0,l0,ae,P)
a=m.M
kd=m.ExcPending
if kd!=0{goto b
}
goto dd
c1:Fn11315(m,l0,l0,ae,l0+80)
a=m.M
kf=m.ExcPending
if kf!=0{goto b
}
goto c2
cT:Fn11315(m,l0,l0,dt,l0+80)
a=m.M
kl=m.ExcPending
if kl!=0{goto b
}
km= *_i32(a,uint32(l2)+12)
bw=km
goto cU
cj:dz= *_i32(a,uint32(l2)+20)
if 0<=dz{goto de
}
df:dA= *_i32(a,uint32(l2)+12)
if dA<0{goto a
}
Fn11315(m,l0,l0,dA,l0+80)
a=m.M
ky=m.ExcPending
if ky!=0{goto b
}
goto a
de:Fn11315(m,l0,l0,dz,l0+80)
a=m.M
kx=m.ExcPending
if kx!=0{goto b
}
goto df
ch:kz=int32(*_u8(a,uint32(c)+8))
if kz==255{goto a
}
goto ci
ai:if g==0{goto ar
}
kB=int32(*_u8(a,uint32(g)+8))
if kB!=1{goto ar
}
dD= *_i32(a,uint32(l2)+20)
if dD<0{goto a
}
Fn11315(m,l0,l0,dD,l0+80)
a=m.M
kC=m.ExcPending
if kC!=0{goto b
}
goto a
ar:if d==0{goto as
}
kD=int32(*_u8(a,uint32(d)+8))
if kD!=254{goto as
}
dE= *_i32(a,uint32(l2)+12)
if 0<=dE{goto dg
}
dh:kF= *_i32(a,uint32(l2)+20)
if kF<0{goto a
}
*_i32(a,uint32(b)+40)=509
kG=Fn13254(m)
a=m.M
kH=m.ExcPending
if kH!=0{goto b
}
*_i32(a,uint32(b)+32)=kG
dF= *_i32(a,uint32(l2)+20)
if 0<=dF{goto di
}
dj:dG= *_i32(a,uint32(b)+32)
kK= *_i32(a,uint32(dG))
dH=kK-1
*_i32(a,uint32(dG))=dH
if dH!=0{goto a
}
kL= *_i32(a,uint32(b)+32)
Fn13802(m,kL)
a=m.M
kM=m.ExcPending
if kM!=0{goto b
}
goto a
as:if c!=0{goto dk
}
dl:kO=int32(*_u8(a,uint32(l1)+16))
if kO&1==0{goto dm
}
dn:dI= *_i32(a,uint32(l2)+12)
if 0<=dI{goto do
}
dp:kQ= *_i32(a,uint32(l2)+20)
if kQ<0{goto a
}
if g==0{goto dq
}
kT= *_i32(a,uint32(g))
kU= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+40)=509
*_i32(a,uint32(g)+8)=1
*_i32(a,uint32(b)+36)=kU
dJ=kT
dr: *_i32(a,uint32(b)+32)=dJ
if d==0{goto ds
}
kW=Fn11318(m,b+32,d)
a=m.M
kX=m.ExcPending
if kX!=0{goto b
}
ag= *_i32(a,uint32(l2)+20)
if kW==0{goto dt
}
if ag<0{goto n
}
Fn11315(m,l0,l0,ag,l0+80)
a=m.M
kZ=m.ExcPending
if kZ!=0{goto b
}
n:k0=int32(*_u8(a,uint32(b)+41))
if k0==0{goto a
}
dL= *_i32(a,uint32(b)+32)
k1= *_i32(a,uint32(dL))
dM=k1-1
*_i32(a,uint32(dL))=dM
if dM!=0{goto a
}
k2= *_i32(a,uint32(b)+32)
Fn13802(m,k2)
a=m.M
k3=m.ExcPending
if k3!=0{goto b
}
goto a
dg:Fn11315(m,l0,l0,dE,l0+80)
a=m.M
kE=m.ExcPending
if kE!=0{goto b
}
goto dh
di:Fn11315(m,l0,l0,dF,b+32)
a=m.M
kI=m.ExcPending
if kI!=0{goto b
}
kJ=int32(*_u8(a,uint32(b)+41))
if kJ==0{goto a
}
goto dj
dm:if g!=0{goto du
}
k7=Fn13254(m)
a=m.M
k8=m.ExcPending
if k8!=0{goto b
}
*_i32(a,uint32(b)+40)=775
dN=k7
dv: *_i32(a,uint32(b)+32)=dN
if c!=0{goto dw
}
dR= *_i32(a,uint32(l2)+20)
if dR<0{goto d
}
Fn11315(m,l0,l0,dR,b+32)
a=m.M
lg=m.ExcPending
if lg!=0{goto b
}
d:lh=int32(*_u8(a,uint32(b)+41))
if lh==0{goto a
}
dS= *_i32(a,uint32(b)+32)
li= *_i32(a,uint32(dS))
dT=li-1
*_i32(a,uint32(dS))=dT
if dT!=0{goto a
}
lj= *_i32(a,uint32(b)+32)
Fn13802(m,lj)
a=m.M
lk=m.ExcPending
if lk!=0{goto b
}
goto a
dk:kN=int32(*_u8(a,uint32(c)+8))
if kN==254{goto dn
}
goto dl
do:Fn11315(m,l0,l0,dI,l0+80)
a=m.M
kP=m.ExcPending
if kP!=0{goto b
}
goto dp
dq: *_i32(a,uint32(b)+40)=509
kR=Fn13254(m)
a=m.M
kS=m.ExcPending
if kS!=0{goto b
}
dJ=kR
goto dr
ds:dK= *_i32(a,uint32(l2)+20)
if dK<0{goto n
}
Fn11315(m,l0,l0,dK,b+32)
a=m.M
kV=m.ExcPending
if kV!=0{goto b
}
goto n
dt:if ag<0{goto n
}
Fn11315(m,l0,l0,ag,b+32)
a=m.M
kY=m.ExcPending
if kY!=0{goto b
}
goto n
du:k4= *_i32(a,uint32(g))
k5= *_i32(a,uint32(g)+4)
k6= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+40)=k6
*_i32(a,uint32(g)+8)=1
*_i32(a,uint32(b)+36)=k5
dN=k4
goto dv
dw:if d!=0{goto at
}
k9=int32(*_u8(a,uint32(b)+40))
if k9!=253{goto at
}
dO= *_i32(a,uint32(l2)+20)
if dO<0{goto d
}
Fn11315(m,l0,l0,dO,b+32)
a=m.M
la=m.ExcPending
if la!=0{goto b
}
goto d
at:lb=Fn11319(m,b+32,c,d)
a=m.M
lc=m.ExcPending
if lc!=0{goto b
}
if lb==0{goto dx
}
dQ= *_i32(a,uint32(l2)+20)
if dQ<0{goto d
}
Fn11315(m,l0,l0,dQ,l0+80)
a=m.M
lf=m.ExcPending
if lf!=0{goto b
}
goto d
dx:ld=int32(*_u8(a,uint32(c)+8))
if ld&254==252{goto dy
}
dz:dP= *_i32(a,uint32(l2)+20)
if dP<0{goto d
}
Fn11315(m,l0,l0,dP,b+32)
a=m.M
le=m.ExcPending
if le!=0{goto b
}
goto d
dy: *_i32(a,uint32(b)+40)=509
goto dz
cd:dU= *_i32(a,uint32(l2)+20)
if dU<0{goto a
}
Fn11315(m,l0,l0,dU,l0+80)
a=m.M
ll=m.ExcPending
if ll!=0{goto b
}
goto a
ce:lt= *_i32(a,uint32(bx)+16)
q=lt
dW=0
dX=dV
dA:lu=int32(*_u8(a,uint32(bx)+8))
if lu&4!=0{goto dB
}
lv= *_i32(a,uint32(q)+24)
ai=lv
dY=q+32
dC:lw=int32(*_u8(a,uint32(q)+8))
if lw==0{goto au
}
dZ= *_i32(a,uint32(ah))
if ai!=0{goto dD
}
lz=Fn13301(m,dZ,q)
a=m.M
lA=m.ExcPending
if lA!=0{goto b
}
aj=lz
dE:if aj==0{by= -1
goto ag
}
lB=int32(*_u8(a,uint32(aj)+9))
if lB==0{goto au
}
d0= *_i32(a,uint32(aj))
lC= *_i32(a,uint32(d0))
*_i32(a,uint32(d0))=lC+1
au:d1=dX-1
if d1!=0{q=dY
dW=ai
dX=d1
goto dA
}
goto cf
dB:ai=dW
dY=q+16
goto dC
dD:lx=Fn13286(m,dZ,ai,q)
a=m.M
ly=m.ExcPending
if ly!=0{goto b
}
aj=lx
goto dE
cg:if ak<0{goto I
}
Fn11315(m,l0,l0,ak,b+32)
a=m.M
lD=m.ExcPending
if lD!=0{goto b
}
goto I
cb: *_i32(a,uint32(b)+40)=508
lM=Fn13254(m)
a=m.M
lN=m.ExcPending
if lN!=0{goto b
}
*_i32(a,uint32(b)+32)=lM
d4= *_i32(a,uint32(l2)+20)
if 0<=d4{goto dF
}
dG:d5= *_i32(a,uint32(b)+32)
lQ= *_i32(a,uint32(d5))
d6=lQ-1
*_i32(a,uint32(d5))=d6
if d6!=0{goto a
}
lR= *_i32(a,uint32(b)+32)
Fn13802(m,lR)
a=m.M
lS=m.ExcPending
if lS!=0{goto b
}
goto a
dF:Fn11315(m,l0,l0,d4,b+32)
a=m.M
lO=m.ExcPending
if lO!=0{goto b
}
lP=int32(*_u8(a,uint32(b)+41))
if lP==0{goto a
}
goto dG
b3:Fn11315(m,l0,l0,d7,l0+80)
a=m.M
lU=m.ExcPending
if lU!=0{goto b
}
goto b4
b5:Fn11315(m,l0,l0,d8,l0+80)
a=m.M
lV=m.ExcPending
if lV!=0{goto b
}
goto b6
b7:Fn11315(m,l0,l0,d9,l0+80)
a=m.M
lW=m.ExcPending
if lW!=0{goto b
}
goto b8
b9:Fn11315(m,l0,l0,ea,l0+80)
a=m.M
lX=m.ExcPending
if lX!=0{goto b
}
goto ca
bZ:Fn11315(m,l0,l0,ee,l0+80)
a=m.M
l3=m.ExcPending
if l3!=0{goto b
}
goto b0
b1:Fn11315(m,l0,l0,ef,l0+80)
a=m.M
l4=m.ExcPending
if l4!=0{goto b
}
goto b2
av:Fn11315(m,l0,l0,cm,l0+80)
a=m.M
ue=m.ExcPending
if ue!=0{goto b
}
goto a
v:Fn11315(m,l0,l0,a1,l0+80)
a=m.M
ud=m.ExcPending
if ud!=0{goto b
}
goto a
bU:cm= *_i32(a,uint32(e)+20)
if cm<0{goto a
}
a6= *_i32(a,uint32(l0)+56)
tz=int32(*_u8(a,uint32(a6+cm<<4)+8))
if tz==254{goto a
}
*_i64(a,uint32(b)+16)=0
hI=j-204
tA= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+24)=0
tB= *(*int32)(unsafe.Add(a,_consts[26]))
tC= *_i32(a,uint32(tB+tA<<2))
switch j-205{case 0:goto dH
case 1:goto dI
case 2:goto dJ
default:}
dK:t1= *_i32(a,uint32(l0))
t2=Fn11325(m,t1,b+32,tC,hI,b+16)
a=m.M
t3=m.ExcPending
if t3!=0{goto b
}
a8= *_i32(a,uint32(e)+20)
if t2==0{goto dL
}
if a8<0{goto a
}
Fn11315(m,l0,l0,a8,l0+80)
a=m.M
t9=m.ExcPending
if t9!=0{goto b
}
goto a
bK:hC=0
*_i32(a,uint32(b)+24)=hC
*_i64(a,uint32(b)+16)=0
hD= *_i32(a,uint32(l0)+52)
if hD==hC{goto dM
}
cl= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(cl)+68)
tn=base.I32_div_s(f-a0,int32(7))
a1= *_i32(a,uint32(e)+20)
if a1<0{goto a
}
a2= *_i32(a,uint32(l0)+56)
hF=int32(*_u8(a,uint32(a2+a1<<4)+8))
if hF==254{goto a
}
o= *_i32(a,uint32(hD+tn))
ab= *_i32(a,uint32(o)+32)
if 3<uint32(ab){goto v
}
to=int32(*_u8(a,uint32(o)+25))
if to!=0{goto v
}
tp=int32(*_u8(a,uint32(o)+27))
if tp!=0{goto v
}
tq=int32(*_u8(a,uint32(o)+26))
if tq!=0{goto v
}
tr= *_i32(a,uint32(o)+4)
ts= *_i32(a,uint32(tr)+8)
a3= *_i32(a,uint32(cl)+124)
if ab==0{goto i
}
a4= *_i32(a,uint32(o)+36)
hG=int32(*_u8(a,uint32(a4)+24))
if base.B2i32(hG!=65)&base.B2i32(hG!=117)!=0{goto h
}
tt=int32(*_u8(a,uint32(a4)+25))
if tt==1{goto dN
}
tv= *_i32(a,uint32(l0)+4)
tw= *_i32(a,uint32(tv)+36)
tx=base.I32_div_s(a4-a0,int32(28))
hH= *_i32(a,uint32(tw+tx*36))
if hH== -1{goto dO
}
a5=a2+hH<<4
dP: *_i32(a,uint32(b)+16)=a5
if a5==0{goto H
}
ty=int32(*_u8(a,uint32(a5)+8))
switch ty-253{case 0,1:goto h
case 2:goto a
default:goto H
}
bD:hw=int32(*_u8(a,uint32(c)+8))
if hw==255{goto a
}
hx=int32(*_u8(a,uint32(d)+8))
if hx==255{goto a
}
if hw==253{goto K
}
if hx==253{goto K
}
te=Fn11372(m,b+32,8,c,d)
a=m.M
tf=m.ExcPending
if tf!=0{goto b
}
if te!=0{goto K
}
hy= *_i32(a,uint32(e)+20)
if 0<=hy{goto dQ
}
dR:th=int32(*_u8(a,uint32(b)+41))
if th==0{goto a
}
hz= *_i32(a,uint32(b)+32)
ti= *_i32(a,uint32(hz))
hA=ti-1
*_i32(a,uint32(hz))=hA
if hA!=0{goto a
}
tj= *_i32(a,uint32(b)+32)
Fn13802(m,tj)
a=m.M
tk=m.ExcPending
if tk!=0{goto b
}
goto a
bC:s4=int32(*_u8(a,uint32(d)+8))
switch s4-253{case 0:goto dS
default:case 2:goto a
}
s6=Fn11374(m,b+32,6,d)
a=m.M
s7=m.ExcPending
if s7!=0{goto b
}
aZ= *_i32(a,uint32(e)+20)
if s6==0{goto dT
}
if aZ<0{goto a
}
Fn11315(m,l0,l0,aZ,l0+80)
a=m.M
td=m.ExcPending
if td!=0{goto b
}
goto a
bM:s2=int32(*_u8(a,uint32(c)+8))
if s2==255{goto a
}
*_i32(a,uint32(b)+40)=2
hs= *_i32(a,uint32(e)+20)
if hs<0{goto a
}
Fn11315(m,l0,l0,hs,b+32)
a=m.M
s3=m.ExcPending
if s3!=0{goto b
}
goto a
bJ:aY=int32(*_u8(a,uint32(c)+8))
if aY==255{goto a
}
sW= *_i32(a,uint32(f)+16)
if aY==252{goto dU
}
hm=aY
dV:if aY==253{goto dW
}
hn=hm
dX:if int32(uint32(sW)>>(uint(hn)%32))&1!=0{goto dY
}
ho=2
dZ: *_i32(a,uint32(b)+40)=ho
hp= *_i32(a,uint32(e)+20)
if hp<0{goto a
}
Fn11315(m,l0,l0,hp,b+32)
a=m.M
sX=m.ExcPending
if sX!=0{goto b
}
sY=int32(*_u8(a,uint32(b)+41))
if sY==0{goto a
}
hq= *_i32(a,uint32(b)+32)
sZ= *_i32(a,uint32(hq))
hr=sZ-1
*_i32(a,uint32(hq))=hr
if hr!=0{goto a
}
s0= *_i32(a,uint32(b)+32)
Fn13802(m,s0)
a=m.M
s1=m.ExcPending
if s1!=0{goto b
}
goto a
bO:sJ=int32(*_u8(a,uint32(c)+8))
if sJ==255{goto a
}
sK= *_i32(a,uint32(f)+16)
if sK&1==0{goto d0
}
if c==0{aa=3
goto o
}
hi=int32(*_u8(a,uint32(c)+8))
if hi!=5{goto d1
}
iv= *_f64(a,uint32(c))
if base.F64_eq(iv,iv)!=0{goto aw
}
ck= -1
ax:aX= *_i32(a,uint32(e)+20)
if ck==0{goto d2
}
if aX<0{goto a
}
Fn11315(m,l0,l0,aX,l0+80)
a=m.M
sV=m.ExcPending
if sV!=0{goto b
}
goto a
bG:hg= *_i32(a,uint32(e)+20)
if hg<0{goto a
}
Fn11315(m,l0,l0,hg,d)
a=m.M
sI=m.ExcPending
if sI!=0{goto b
}
goto a
bT:sG= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+40)=sG&3+1
hf= *_i32(a,uint32(e)+20)
if hf<0{goto a
}
Fn11315(m,l0,l0,hf,b+32)
a=m.M
sH=m.ExcPending
if sH!=0{goto b
}
goto a
bx:he= *_i32(a,uint32(e)+20)
if he<0{goto a
}
Fn11315(m,l0,l0,he,c)
a=m.M
sF=m.ExcPending
if sF!=0{goto b
}
goto a
bN:if z==0{goto ay
}
sf=int32(*_u8(a,uint32(c)+8))
if sf==255{goto a
}
sg=int32(*_u8(a,uint32(d)+8))
if sg==255{goto a
}
gP= *_i32(a,uint32(f)+16)
sh=m.G0
aQ=sh-16
m.G0=aQ
si=int32(*_u8(a,uint32(c)+8))
if si==252{goto d3
}
aW=gP&1|2
L: *_i32(a,uint32(b+32)+8)=aW
N=0
p:m.G0=aQ+16
if N!=0{goto ay
}
ha= *_i32(a,uint32(e)+20)
if 0<=ha{goto d4
}
d5:sA=int32(*_u8(a,uint32(b)+41))
if sA==0{goto a
}
hb= *_i32(a,uint32(b)+32)
sB= *_i32(a,uint32(hb))
hc=sB-1
*_i32(a,uint32(hb))=hc
if hc!=0{goto a
}
sC= *_i32(a,uint32(b)+32)
Fn13802(m,sC)
a=m.M
sD=m.ExcPending
if sD!=0{goto b
}
goto a
bF:if z==0{goto az
}
rW=int32(*_u8(a,uint32(c)+8))
if rW==255{goto a
}
rX=int32(*_u8(a,uint32(d)+8))
if rX==255{goto a
}
b4=b+32
rY=m.G0
aO=rY-16
m.G0=aO
aP= -1
rZ=int32(*_u8(a,uint32(c)+8))
if rZ!=252{J=aP
goto q
}
r0=int32(*_u8(a,uint32(d)+8))
if r0!=6{J=aP
goto q
}
gJ= *_i32(a,uint32(c))
X= *_i32(a,uint32(d))
b5=int32(*_i8(a,uint32(X)+20))
if 57<b5{goto w
}
r1= *_i32(a,uint32(X)+16)
if b5<=47{goto d6
}
d7:r3=Fn13343(m,X+20,r1,aO+8)
a=m.M
if r3==0{goto w
}
vi= *_i64(a,uint32(aO)+8)
r4=Fn13327(m,gJ,vi)
a=m.M
I=r4
d8:if I==0{J=aP
goto q
}
r6=int32(*_u8(a,uint32(I)+8))
if r6==254{J=aP
goto q
}
b6= *_i32(a,uint32(I))
r7= *_i32(a,uint32(I)+4)
gK= *_i32(a,uint32(I)+8)
*_i32(a,uint32(b4)+8)=gK
*_i32(a,uint32(b4)+4)=r7
*_i32(a,uint32(b4))=b6
b7=0
if gK&65280==b7{J=b7
goto q
}
r8= *_i32(a,uint32(b6))
*_i32(a,uint32(b6))=r8+1
J=b7
q:m.G0=aO+16
if J!=0{goto az
}
gL= *_i32(a,uint32(e)+20)
if 0<=gL{goto d9
}
ea:sa=int32(*_u8(a,uint32(b)+41))
if sa==0{goto a
}
gM= *_i32(a,uint32(b)+32)
sb= *_i32(a,uint32(gM))
gN=sb-1
*_i32(a,uint32(gM))=gN
if gN!=0{goto a
}
sc= *_i32(a,uint32(b)+32)
Fn13802(m,sc)
a=m.M
sd=m.ExcPending
if sd!=0{goto b
}
goto a
bH:rr=int32(*_u8(a,uint32(c)+8))
if rr==255{goto a
}
rs=int32(*_u8(a,uint32(d)+8))
if rs==255{goto a
}
G=b+32
gA= *_i32(a,uint32(f)+16)
rt=m.G0
aL=rt-16
m.G0=aL
u= -1
gB=int32(*_u8(a,uint32(c)+8))
switch gB-6{case 0:n=u
goto e
case 1:goto aA
default:}
switch gB-252{case 0:n=u
goto e
case 1:goto aA
default:}
*_i32(a,uint32(G)+8)=gA&1|2
r:n=0
e:m.G0=aL+16
aN= *_i32(a,uint32(e)+20)
if n==0{goto eb
}
if aN<0{goto a
}
Fn11315(m,l0,l0,aN,l0+80)
a=m.M
rV=m.ExcPending
if rV!=0{goto b
}
goto a
bE:rh=int32(*_u8(a,uint32(c)+8))
if rh==255{goto a
}
ri=int32(*_u8(a,uint32(d)+8))
if ri==255{goto a
}
rj=Fn11320(m,b+32,c,d,base.B2i32(j!=98))
a=m.M
rk=m.ExcPending
if rk!=0{goto b
}
aK= *_i32(a,uint32(e)+20)
if rj==0{goto ec
}
if aK<0{goto a
}
Fn11315(m,l0,l0,aK,l0+80)
a=m.M
rq=m.ExcPending
if rq!=0{goto b
}
goto a
bS:qR=int32(*_u8(a,uint32(c)+8))
if qR==255{goto a
}
qS=int32(*_u8(a,uint32(d)+8))
if qS==255{goto a
}
qT=m.G0
aH=qT-16
m.G0=aH
E= -1
gr=int32(*_u8(a,uint32(d)+8))
if base.B2i32(gr!=253)&base.B2i32(gr!=7)!=0{t=E
goto j
}
gs=int32(*_u8(a,uint32(c)+8))
if 6<uint32(gs){t=E
goto j
}
if int32(1)<<(uint(gs)%32)&82==0{t=E
goto j
}
qU=m.G0
aI=qU-16
m.G0=aI
gt= -1
qV=int32(*_u8(a,uint32(c)+8))
switch qV-2{case 0:goto ed
case 1:goto ee
case 2:goto ef
case 3:goto eg
case 4:goto eh
default:b0=gt
}
aB:m.G0=aI+16
if b0== -1{t=E
goto j
}
b1= *_i32(a,uint32(aH)+12)
q9=int32(*_u8(a,uint32(d)+8))
if q9==253{goto ei
}
ej:if b1!=0{goto ek
}
gv=2
el: *_i32(a,uint32(b+32)+8)=gv
t=0
j:m.G0=aH+16
aJ= *_i32(a,uint32(e)+20)
if t==0{goto em
}
if aJ<0{goto a
}
Fn11315(m,l0,l0,aJ,l0+80)
a=m.M
rg=m.ExcPending
if rg!=0{goto b
}
goto a
bQ:qq=int32(*_u8(a,uint32(c)+8))
if qq==255{goto a
}
qr=int32(*_u8(a,uint32(d)+8))
if qr==255{goto a
}
qs= *_i32(a,uint32(f)+16)
qt=m.G0
T=qt-16
m.G0=T
qu=int32(*_u8(a,uint32(d)+8))
if qu==7{goto en
}
gn= -1
eo:m.G0=T+16
aG= *_i32(a,uint32(e)+20)
if gn==0{goto ep
}
if aG<0{goto a
}
Fn11315(m,l0,l0,aG,l0+80)
a=m.M
qQ=m.ExcPending
if qQ!=0{goto b
}
goto a
bR:fU=int32(*_u8(a,uint32(c)+8))
if fU==255{goto a
}
if fU==7{goto eq
}
fY= *_i32(a,uint32(e)+20)
if fY<0{goto a
}
Fn11315(m,l0,l0,fY,l0+80)
a=m.M
qp=m.ExcPending
if qp!=0{goto b
}
goto a
bP:fR=int32(*_u8(a,uint32(c)+8))
if fR==255{goto a
}
if fR!=7{goto aC
}
qf= *_i32(a,uint32(c))
qg= *_i32(a,uint32(qf)+24)
if qg!=0{goto aC
}
*_i32(a,uint32(b)+40)=1
fS= *_i32(a,uint32(e)+20)
if fS<0{goto a
}
Fn11315(m,l0,l0,fS,b+32)
a=m.M
qh=m.ExcPending
if qh!=0{goto b
}
goto a
bI:p6=int32(*_u8(a,uint32(c)+8))
if p6==255{goto a
}
fN=b+32
p7=int32(*_u8(a,uint32(c)+8))
if p7==6{goto er
}
fO= -1
es:az= *_i32(a,uint32(e)+20)
if fO==0{goto et
}
if az<0{goto a
}
Fn11315(m,l0,l0,az,l0+80)
a=m.M
qe=m.ExcPending
if qe!=0{goto b
}
goto a
bA:pX=int32(*_u8(a,uint32(c)+8))
if pX==255{goto a
}
pY=Fn11324(m,b+32,c)
a=m.M
pZ=m.ExcPending
if pZ!=0{goto b
}
ay= *_i32(a,uint32(e)+20)
if pY==0{goto eu
}
if ay<0{goto a
}
Fn11315(m,l0,l0,ay,l0+80)
a=m.M
p5=m.ExcPending
if p5!=0{goto b
}
goto a
bB:pM=int32(*_u8(a,uint32(c)+8))
switch pM-253{case 0:goto ev
default:case 2:goto a
}
pO= *_i32(a,uint32(f)+16)
pP=Fn11374(m,b+32,pO,c)
a=m.M
pQ=m.ExcPending
if pQ!=0{goto b
}
ax= *_i32(a,uint32(e)+20)
if pP==0{goto ew
}
if ax<0{goto a
}
Fn11315(m,l0,l0,ax,l0+80)
a=m.M
pW=m.ExcPending
if pW!=0{goto b
}
goto a
bv:pC=int32(*_u8(a,uint32(c)+8))
switch pC-253{case 0:goto ex
default:case 2:goto a
}
pE=Fn11373(m,b+32,j,c)
a=m.M
pF=m.ExcPending
if pF!=0{goto b
}
aw= *_i32(a,uint32(e)+20)
if pE==0{goto ey
}
if aw<0{goto a
}
Fn11315(m,l0,l0,aw,l0+80)
a=m.M
pL=m.ExcPending
if pL!=0{goto b
}
goto a
bz:pr=int32(*_u8(a,uint32(c)+8))
if pr==255{goto a
}
fB= *_i32(a,uint32(e)+20)
if 0<=fB{goto ez
}
fC=j
eA:pu=Fn11323(m,b+32,fC&255,c)
a=m.M
pv=m.ExcPending
if pv!=0{goto b
}
av= *_i32(a,uint32(e)+12)
if pu==0{goto eB
}
if av<0{goto a
}
Fn11315(m,l0,l0,av,l0+80)
a=m.M
pB=m.ExcPending
if pB!=0{goto b
}
goto a
by:pg=int32(*_u8(a,uint32(c)+8))
if pg==255{goto a
}
ph=Fn11323(m,b+32,j,c)
a=m.M
pi=m.ExcPending
if pi!=0{goto b
}
au= *_i32(a,uint32(e)+12)
if ph==0{goto eC
}
if 0<=au{goto eD
}
eE:fA= *_i32(a,uint32(e)+20)
if fA<0{goto a
}
Fn11315(m,l0,l0,fA,l0+80)
a=m.M
pq=m.ExcPending
if pq!=0{goto b
}
goto a
bL:if z==0{goto f
}
fh=int32(*_u8(a,uint32(c)+8))
if fh==255{goto a
}
oA=int32(*_u8(a,uint32(d)+8))
if oA==255{goto a
}
if fh!=252{goto f
}
fi= *_i32(a,uint32(e)+12)
if fi<0{goto f
}
oB= *_i32(a,uint32(l0)+4)
oC= *_i32(a,uint32(oB)+40)
oD=int32(*_u8(a,uint32(oC+fi<<5)+28))
if oD&48!=16{goto f
}
fj=16
bG=b+fj
oE=m.G0
as=oE-fj
m.G0=as
at= -1
oF=int32(*_u8(a,uint32(c)+8))
if oF!=252{D=at
goto s
}
oG=int32(*_u8(a,uint32(d)+8))
if oG!=6{D=at
goto s
}
fk= *_i32(a,uint32(c))
S= *_i32(a,uint32(d))
bH=int32(*_i8(a,uint32(S)+20))
if 57<bH{goto x
}
oH= *_i32(a,uint32(S)+16)
if bH<=47{goto eF
}
eG:oJ=Fn13343(m,S+20,oH,as+8)
a=m.M
if oJ==0{goto x
}
u1= *_i64(a,uint32(as)+8)
oK=Fn13327(m,fk,u1)
a=m.M
C=oK
eH:if C==0{D=at
goto s
}
oM=int32(*_u8(a,uint32(C)+8))
if oM==254{D=at
goto s
}
bI= *_i32(a,uint32(C))
oN= *_i32(a,uint32(C)+4)
fl= *_i32(a,uint32(C)+8)
*_i32(a,uint32(bG)+8)=fl
*_i32(a,uint32(bG)+4)=oN
*_i32(a,uint32(bG))=bI
bJ=0
if fl&65280==bJ{D=bJ
goto s
}
oO= *_i32(a,uint32(bI))
*_i32(a,uint32(bI))=oO+1
D=bJ
s:m.G0=as+16
if D!=0{goto f
}
oP=int32(*_u8(a,uint32(f)+24))
oQ=Fn11323(m,b,oP,b+16)
a=m.M
oR=m.ExcPending
if oR!=0{goto b
}
if oQ==0{goto eI
}
pb=int32(*_u8(a,uint32(b)+25))
if pb==0{goto f
}
bL= *_i32(a,uint32(b)+16)
pc= *_i32(a,uint32(bL))
fu=pc-1
*_i32(a,uint32(bL))=fu
if fu!=0{goto f
}
Fn13802(m,bL)
a=m.M
pd=m.ExcPending
if pd!=0{goto b
}
f:fv= *_i32(a,uint32(e)+12)
if 0<=fv{goto eJ
}
eK:fw= *_i32(a,uint32(e)+20)
if fw<0{goto a
}
Fn11315(m,l0,l0,fw,l0+80)
a=m.M
pf=m.ExcPending
if pf!=0{goto b
}
goto a
bw:if z!=0{goto eL
}
eM:if d!=0{goto eN
}
eO:switch j-26{case 0:goto eP
case 1:goto eQ
default:}
if z^1|base.B2i32(j!=28)!=0{goto c
}
nq=int32(*_u8(a,uint32(c)+8))
if nq!=252{goto c
}
eP= *_i32(a,uint32(e)+12)
if eP<0{goto c
}
nr= *_i32(a,uint32(l0)+4)
ns= *_i32(a,uint32(nr)+40)
nt=int32(*_u8(a,uint32(ns+eP<<5)+28))
if nt&48!=16{goto c
}
nu=int32(*_u8(a,uint32(f)+53))
if nu==1{goto eR
}
ny= *_i32(a,uint32(l0)+56)
nz= *_i32(a,uint32(e)+36)
ap=ny+nz<<4
eS:nA=int32(*_u8(a,uint32(ap)+8))
if nA==255{goto a
}
eQ=16
bC=b+eQ
nB=m.G0
aq=nB-eQ
m.G0=aq
ar= -1
nC=int32(*_u8(a,uint32(c)+8))
if nC!=252{B=ar
goto t
}
nD=int32(*_u8(a,uint32(d)+8))
if nD!=6{B=ar
goto t
}
eR= *_i32(a,uint32(c))
R= *_i32(a,uint32(d))
bD=int32(*_i8(a,uint32(R)+20))
if 57<bD{goto y
}
nE= *_i32(a,uint32(R)+16)
if bD<=47{goto eT
}
eU:nG=Fn13343(m,R+20,nE,aq+8)
a=m.M
if nG==0{goto y
}
u0= *_i64(a,uint32(aq)+8)
nH=Fn13327(m,eR,u0)
a=m.M
A=nH
eV:if A==0{B=ar
goto t
}
nJ=int32(*_u8(a,uint32(A)+8))
if nJ==254{B=ar
goto t
}
bE= *_i32(a,uint32(A))
nK= *_i32(a,uint32(A)+4)
eS= *_i32(a,uint32(A)+8)
*_i32(a,uint32(bC)+8)=eS
*_i32(a,uint32(bC)+4)=nK
*_i32(a,uint32(bC))=bE
bF=0
if eS&65280==bF{B=bF
goto t
}
nL= *_i32(a,uint32(bE))
*_i32(a,uint32(bE))=nL+1
B=bF
t:m.G0=aq+16
if B!=0{goto c
}
eT=int32(*_u8(a,uint32(ap)+8))
if eT==254{goto eW
}
if eT==253{goto aD
}
n1=int32(*_u8(a,uint32(b)+24))
if n1==253{goto aD
}
e0=b+16
n2=int32(*_u8(a,uint32(f)+16))
n3=Fn11372(m,e0,n2,e0,ap)
a=m.M
n4=m.ExcPending
if n4!=0{goto b
}
if n3!= -1{goto eX
}
aD:e1= *_i32(a,uint32(e)+20)
if 0<=e1{goto eY
}
eZ:e2= *_i32(a,uint32(e)+12)
if 0<=e2{goto e0
}
e1:n7=int32(*_u8(a,uint32(b)+25))
if n7==0{goto a
}
e3= *_i32(a,uint32(b)+16)
n8= *_i32(a,uint32(e3))
e4=n8-1
*_i32(a,uint32(e3))=e4
if e4!=0{goto a
}
n9= *_i32(a,uint32(b)+16)
Fn13802(m,n9)
a=m.M
oa=m.ExcPending
if oa!=0{goto b
}
goto a
bu:eh=int32(*_u8(a,uint32(c)+8))
if eh==255{goto a
}
ei=int32(*_u8(a,uint32(d)+8))
if ei==255{goto a
}
if eh==253{goto M
}
if ei==253{goto M
}
l6=Fn11372(m,b+32,j,c,d)
a=m.M
l7=m.ExcPending
if l7!=0{goto b
}
if l6!=0{goto M
}
ej= *_i32(a,uint32(e)+20)
if 0<=ej{goto e2
}
e3:l9=int32(*_u8(a,uint32(b)+41))
if l9==0{goto a
}
ek= *_i32(a,uint32(b)+32)
ma= *_i32(a,uint32(ek))
el=ma-1
*_i32(a,uint32(ek))=el
if el!=0{goto a
}
mb= *_i32(a,uint32(b)+32)
Fn13802(m,mb)
a=m.M
mc=m.ExcPending
if mc!=0{goto b
}
goto a
M:em= *_i32(a,uint32(e)+20)
if em<0{goto a
}
Fn11315(m,l0,l0,em,l0+80)
a=m.M
md=m.ExcPending
if md!=0{goto b
}
goto a
e2:Fn11315(m,l0,l0,ej,b+32)
a=m.M
l8=m.ExcPending
if l8!=0{goto b
}
goto e3
eL:me=int32(*_u8(a,uint32(c)+8))
if me==255{goto a
}
goto eM
eN:mf=int32(*_u8(a,uint32(d)+8))
if mf==255{goto a
}
goto eO
c:ff= *_i32(a,uint32(e)+20)
if 0<=ff{goto e4
}
e5:fg= *_i32(a,uint32(e)+12)
if fg<0{goto a
}
Fn11315(m,l0,l0,fg,l0+80)
a=m.M
oz=m.ExcPending
if oz!=0{goto b
}
goto a
eQ:er=int32(*_u8(a,uint32(c)+8))
if base.B2i32(er!=253)&base.B2i32(er!=7)!=0{goto c
}
if d==0{goto c
}
mr= *_i32(a,uint32(e)+12)
if mr<0{goto c
}
ms=int32(*_u8(a,uint32(f)+53))
if ms==1{goto e6
}
mw= *_i32(a,uint32(l0)+56)
mx= *_i32(a,uint32(e)+36)
ao=mw+mx<<4
e7:my=int32(*_u8(a,uint32(ao)+8))
if my==255{goto a
}
mz=Fn11320(m,b+16,c,d,0)
a=m.M
mA=m.ExcPending
if mA!=0{goto b
}
if mz!=0{goto c
}
es=int32(*_u8(a,uint32(ao)+8))
if es==254{goto e8
}
if es==253{goto aE
}
mQ=int32(*_u8(a,uint32(b)+24))
if mQ==253{goto aE
}
ez=b+16
mR=int32(*_u8(a,uint32(f)+16))
mS=Fn11372(m,ez,mR,ez,ao)
a=m.M
mT=m.ExcPending
if mT!=0{goto b
}
if mS!= -1{goto e9
}
aE:eA= *_i32(a,uint32(e)+20)
if 0<=eA{goto fa
}
fb:eB= *_i32(a,uint32(e)+12)
if 0<=eB{goto fc
}
fd:mW=int32(*_u8(a,uint32(b)+25))
if mW==0{goto a
}
eC= *_i32(a,uint32(b)+16)
mX= *_i32(a,uint32(eC))
eD=mX-1
*_i32(a,uint32(eC))=eD
if eD!=0{goto a
}
mY= *_i32(a,uint32(b)+16)
Fn13802(m,mY)
a=m.M
mZ=m.ExcPending
if mZ!=0{goto b
}
goto a
eP:mg=int32(*_u8(a,uint32(c)+8))
if mg==253{goto c
}
mh=int32(*_u8(a,uint32(d)+8))
if mh==253{goto c
}
mi= *_i32(a,uint32(f)+16)
mj=Fn11372(m,b+32,mi&255,c,d)
a=m.M
mk=m.ExcPending
if mk!=0{goto b
}
if mj!=0{goto c
}
en= *_i32(a,uint32(e)+12)
if 0<=en{goto fe
}
ff:eo= *_i32(a,uint32(e)+20)
if 0<=eo{goto fg
}
fh:mn=int32(*_u8(a,uint32(b)+41))
if mn==0{goto a
}
ep= *_i32(a,uint32(b)+32)
mo= *_i32(a,uint32(ep))
eq=mo-1
*_i32(a,uint32(ep))=eq
if eq!=0{goto a
}
mp= *_i32(a,uint32(b)+32)
Fn13802(m,mp)
a=m.M
mq=m.ExcPending
if mq!=0{goto b
}
goto a
fe:Fn11315(m,l0,l0,en,b+32)
a=m.M
ml=m.ExcPending
if ml!=0{goto b
}
goto ff
fg:Fn11315(m,l0,l0,eo,b+32)
a=m.M
mm=m.ExcPending
if mm!=0{goto b
}
goto fh
e6:mt= *_i32(a,uint32(l0))
mu= *_i32(a,uint32(mt)+124)
mv= *_i32(a,uint32(f)+32)
ao=mu+mv<<4
goto e7
e8: *_i32(a,uint32(b)+40)=509
mB= *_i32(a,uint32(c))
mC=Fn13279(m,mB)
a=m.M
mD=m.ExcPending
if mD!=0{goto b
}
*_i32(a,uint32(b)+32)=mC
mE=Fn11318(m,b+32,d)
a=m.M
mF=m.ExcPending
if mF!=0{goto b
}
et= *_i32(a,uint32(e)+20)
if 0<=et{goto fi
}
fj:eu= *_i32(a,uint32(e)+12)
if 0<=eu{goto fk
}
fl:mI=int32(*_u8(a,uint32(b)+25))
if mI==0{goto aF
}
ev= *_i32(a,uint32(b)+16)
mJ= *_i32(a,uint32(ev))
ew=mJ-1
*_i32(a,uint32(ev))=ew
if ew!=0{goto aF
}
mK= *_i32(a,uint32(b)+16)
Fn13802(m,mK)
a=m.M
mL=m.ExcPending
if mL!=0{goto b
}
aF:mM=int32(*_u8(a,uint32(b)+41))
if mM==0{goto a
}
ex= *_i32(a,uint32(b)+32)
mN= *_i32(a,uint32(ex))
ey=mN-1
*_i32(a,uint32(ex))=ey
if ey!=0{goto a
}
mO= *_i32(a,uint32(b)+32)
Fn13802(m,mO)
a=m.M
mP=m.ExcPending
if mP!=0{goto b
}
goto a
fi:Fn11315(m,l0,l0,et,l0+80)
a=m.M
mG=m.ExcPending
if mG!=0{goto b
}
goto fj
fk:Fn11315(m,l0,l0,eu,b+32)
a=m.M
mH=m.ExcPending
if mH!=0{goto b
}
goto fl
e9:m0=int32(*_u8(a,uint32(c)+8))
if m0==253{goto fm
}
bB= *_i32(a,uint32(c))
m4= *_i32(a,uint32(c)+4)
eE= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+40)=eE
*_i32(a,uint32(b)+36)=m4
*_i32(a,uint32(b)+32)=bB
if eE&65280==0{goto aG
}
m5= *_i32(a,uint32(bB))
*_i32(a,uint32(bB))=m5+1
aG:m6=Fn11316(m,b+32,b+16,d)
a=m.M
m7=m.ExcPending
if m7!=0{goto b
}
if m6==0{goto fn
}
ni=int32(*_u8(a,uint32(b)+25))
if ni==0{goto aH
}
eL= *_i32(a,uint32(b)+16)
nj= *_i32(a,uint32(eL))
eM=nj-1
*_i32(a,uint32(eL))=eM
if eM!=0{goto aH
}
nk= *_i32(a,uint32(b)+16)
Fn13802(m,nk)
a=m.M
nl=m.ExcPending
if nl!=0{goto b
}
aH:nm=int32(*_u8(a,uint32(b)+41))
if nm==0{goto c
}
eN= *_i32(a,uint32(b)+32)
nn= *_i32(a,uint32(eN))
eO=nn-1
*_i32(a,uint32(eN))=eO
if eO!=0{goto c
}
no= *_i32(a,uint32(b)+32)
Fn13802(m,no)
a=m.M
np=m.ExcPending
if np!=0{goto b
}
goto c
fa:Fn11315(m,l0,l0,eA,l0+80)
a=m.M
mU=m.ExcPending
if mU!=0{goto b
}
goto fb
fc:Fn11315(m,l0,l0,eB,l0+80)
a=m.M
mV=m.ExcPending
if mV!=0{goto b
}
goto fd
fm: *_i32(a,uint32(b)+40)=509
m1= *_i32(a,uint32(c))
m2=Fn13279(m,m1)
a=m.M
m3=m.ExcPending
if m3!=0{goto b
}
*_i32(a,uint32(b)+32)=m2
goto aG
fn:eF= *_i32(a,uint32(e)+20)
if 0<=eF{goto fo
}
fp:eG= *_i32(a,uint32(e)+12)
if 0<=eG{goto fq
}
fr:na=int32(*_u8(a,uint32(b)+25))
if na==0{goto aI
}
eH= *_i32(a,uint32(b)+16)
nb= *_i32(a,uint32(eH))
eI=nb-1
*_i32(a,uint32(eH))=eI
if eI!=0{goto aI
}
nc= *_i32(a,uint32(b)+16)
Fn13802(m,nc)
a=m.M
nd=m.ExcPending
if nd!=0{goto b
}
aI:ne=int32(*_u8(a,uint32(b)+41))
if ne==0{goto a
}
eJ= *_i32(a,uint32(b)+32)
nf= *_i32(a,uint32(eJ))
eK=nf-1
*_i32(a,uint32(eJ))=eK
if eK!=0{goto a
}
ng= *_i32(a,uint32(b)+32)
Fn13802(m,ng)
a=m.M
nh=m.ExcPending
if nh!=0{goto b
}
goto a
fo:Fn11315(m,l0,l0,eF,b+16)
a=m.M
m8=m.ExcPending
if m8!=0{goto b
}
goto fp
fq:Fn11315(m,l0,l0,eG,b+32)
a=m.M
m9=m.ExcPending
if m9!=0{goto b
}
goto fr
eR:nv= *_i32(a,uint32(l0))
nw= *_i32(a,uint32(nv)+124)
nx= *_i32(a,uint32(f)+32)
ap=nw+nx<<4
goto eS
y:nI=Fn13325(m,eR,R)
a=m.M
A=nI
goto eV
eT:if bD!=45{goto y
}
nF=int32(*_u8(a,uint32(R)+21))
if uint32((nF-58)&255)<246{goto y
}
goto eU
eW: *_i32(a,uint32(b)+40)=508
nM= *_i32(a,uint32(c))
nN=Fn13279(m,nM)
a=m.M
nO=m.ExcPending
if nO!=0{goto b
}
*_i32(a,uint32(b)+32)=nN
nP=Fn11322(m,b+32,d)
a=m.M
nQ=m.ExcPending
if nQ!=0{goto b
}
eU= *_i32(a,uint32(e)+20)
if 0<=eU{goto fs
}
ft:eV= *_i32(a,uint32(e)+12)
if 0<=eV{goto fu
}
fv:nT=int32(*_u8(a,uint32(b)+25))
if nT==0{goto aJ
}
eW= *_i32(a,uint32(b)+16)
nU= *_i32(a,uint32(eW))
eX=nU-1
*_i32(a,uint32(eW))=eX
if eX!=0{goto aJ
}
nV= *_i32(a,uint32(b)+16)
Fn13802(m,nV)
a=m.M
nW=m.ExcPending
if nW!=0{goto b
}
aJ:nX=int32(*_u8(a,uint32(b)+41))
if nX==0{goto a
}
eY= *_i32(a,uint32(b)+32)
nY= *_i32(a,uint32(eY))
eZ=nY-1
*_i32(a,uint32(eY))=eZ
if eZ!=0{goto a
}
nZ= *_i32(a,uint32(b)+32)
Fn13802(m,nZ)
a=m.M
n0=m.ExcPending
if n0!=0{goto b
}
goto a
fs:Fn11315(m,l0,l0,eU,l0+80)
a=m.M
nR=m.ExcPending
if nR!=0{goto b
}
goto ft
fu:Fn11315(m,l0,l0,eV,b+32)
a=m.M
nS=m.ExcPending
if nS!=0{goto b
}
goto fv
eX: *_i32(a,uint32(b)+40)=508
ob= *_i32(a,uint32(c))
oc=Fn13279(m,ob)
a=m.M
od=m.ExcPending
if od!=0{goto b
}
*_i32(a,uint32(b)+32)=oc
oe=Fn11317(m,b+32,b+16,d)
a=m.M
of=m.ExcPending
if of!=0{goto b
}
if oe==0{goto fw
}
oq=int32(*_u8(a,uint32(b)+25))
if oq==0{goto aK
}
fb= *_i32(a,uint32(b)+16)
or= *_i32(a,uint32(fb))
fc=or-1
*_i32(a,uint32(fb))=fc
if fc!=0{goto aK
}
os= *_i32(a,uint32(b)+16)
Fn13802(m,os)
a=m.M
ot=m.ExcPending
if ot!=0{goto b
}
aK:ou=int32(*_u8(a,uint32(b)+41))
if ou==0{goto c
}
fd= *_i32(a,uint32(b)+32)
ov= *_i32(a,uint32(fd))
fe=ov-1
*_i32(a,uint32(fd))=fe
if fe!=0{goto c
}
ow= *_i32(a,uint32(b)+32)
Fn13802(m,ow)
a=m.M
ox=m.ExcPending
if ox!=0{goto b
}
goto c
eY:Fn11315(m,l0,l0,e1,l0+80)
a=m.M
n5=m.ExcPending
if n5!=0{goto b
}
goto eZ
e0:Fn11315(m,l0,l0,e2,l0+80)
a=m.M
n6=m.ExcPending
if n6!=0{goto b
}
goto e1
fw:e5= *_i32(a,uint32(e)+20)
if 0<=e5{goto fx
}
fy:e6= *_i32(a,uint32(e)+12)
if 0<=e6{goto fz
}
fA:oi=int32(*_u8(a,uint32(b)+25))
if oi==0{goto aL
}
e7= *_i32(a,uint32(b)+16)
oj= *_i32(a,uint32(e7))
e8=oj-1
*_i32(a,uint32(e7))=e8
if e8!=0{goto aL
}
ok= *_i32(a,uint32(b)+16)
Fn13802(m,ok)
a=m.M
ol=m.ExcPending
if ol!=0{goto b
}
aL:om=int32(*_u8(a,uint32(b)+41))
if om==0{goto a
}
e9= *_i32(a,uint32(b)+32)
on= *_i32(a,uint32(e9))
fa=on-1
*_i32(a,uint32(e9))=fa
if fa!=0{goto a
}
oo= *_i32(a,uint32(b)+32)
Fn13802(m,oo)
a=m.M
op=m.ExcPending
if op!=0{goto b
}
goto a
fx:Fn11315(m,l0,l0,e5,b+16)
a=m.M
og=m.ExcPending
if og!=0{goto b
}
goto fy
fz:Fn11315(m,l0,l0,e6,b+32)
a=m.M
oh=m.ExcPending
if oh!=0{goto b
}
goto fA
e4:Fn11315(m,l0,l0,ff,l0+80)
a=m.M
oy=m.ExcPending
if oy!=0{goto b
}
goto e5
x:oL=Fn13325(m,fk,S)
a=m.M
C=oL
goto eH
eF:if bH!=45{goto x
}
oI=int32(*_u8(a,uint32(S)+21))
if uint32((oI-58)&255)<246{goto x
}
goto eG
eI: *_i32(a,uint32(b)+40)=508
oS= *_i32(a,uint32(c))
oT=Fn13279(m,oS)
a=m.M
oU=m.ExcPending
if oU!=0{goto b
}
*_i32(a,uint32(b)+32)=oT
oV=Fn11317(m,b+32,b,d)
a=m.M
oW=m.ExcPending
if oW!=0{goto b
}
fm= *_i32(a,uint32(e)+20)
if 0<=fm{goto fB
}
fC:oZ=int32(*_u8(a,uint32(b)+25))
if oZ==0{goto aM
}
bK= *_i32(a,uint32(b)+16)
o0= *_i32(a,uint32(bK))
fo=o0-1
*_i32(a,uint32(bK))=fo
if fo!=0{goto aM
}
Fn13802(m,bK)
a=m.M
o1=m.ExcPending
if o1!=0{goto b
}
aM:o2=int32(*_u8(a,uint32(b)+9))
if o2==0{goto aN
}
fp= *_i32(a,uint32(b))
o3= *_i32(a,uint32(fp))
fq=o3-1
*_i32(a,uint32(fp))=fq
if fq!=0{goto aN
}
o4= *_i32(a,uint32(b))
Fn13802(m,o4)
a=m.M
o5=m.ExcPending
if o5!=0{goto b
}
aN:fr= *_i32(a,uint32(e)+12)
if 0<=fr{goto fD
}
fE:o7=int32(*_u8(a,uint32(b)+41))
if o7==0{goto a
}
fs= *_i32(a,uint32(b)+32)
o8= *_i32(a,uint32(fs))
ft=o8-1
*_i32(a,uint32(fs))=ft
if ft!=0{goto a
}
o9= *_i32(a,uint32(b)+32)
Fn13802(m,o9)
a=m.M
pa=m.ExcPending
if pa!=0{goto b
}
goto a
fB:oX=int32(*_u8(a,uint32(f)+24))
if oX&254==132{goto fF
}
fn=b+16
fG:Fn11315(m,l0,l0,fm,fn)
a=m.M
oY=m.ExcPending
if oY!=0{goto b
}
goto fC
fF:fn=b
goto fG
fD:Fn11315(m,l0,l0,fr,b+32)
a=m.M
o6=m.ExcPending
if o6!=0{goto b
}
goto fE
eJ:Fn11315(m,l0,l0,fv,l0+80)
a=m.M
pe=m.ExcPending
if pe!=0{goto b
}
goto eK
eC:if 0<=au{goto fH
}
fI:fx= *_i32(a,uint32(e)+20)
if 0<=fx{goto fJ
}
fK:pl=int32(*_u8(a,uint32(b)+41))
if pl==0{goto a
}
fy= *_i32(a,uint32(b)+32)
pm= *_i32(a,uint32(fy))
fz=pm-1
*_i32(a,uint32(fy))=fz
if fz!=0{goto a
}
pn= *_i32(a,uint32(b)+32)
Fn13802(m,pn)
a=m.M
po=m.ExcPending
if po!=0{goto b
}
goto a
fH:Fn11315(m,l0,l0,au,b+32)
a=m.M
pj=m.ExcPending
if pj!=0{goto b
}
goto fI
fJ:Fn11315(m,l0,l0,fx,b+32)
a=m.M
pk=m.ExcPending
if pk!=0{goto b
}
goto fK
eD:Fn11315(m,l0,l0,au,l0+80)
a=m.M
pp=m.ExcPending
if pp!=0{goto b
}
goto eE
ez:Fn11315(m,l0,l0,fB,c)
a=m.M
ps=m.ExcPending
if ps!=0{goto b
}
pt=int32(*_u8(a,uint32(f)+24))
fC=pt
goto eA
eB:if 0<=av{goto fL
}
fM:px=int32(*_u8(a,uint32(b)+41))
if px==0{goto a
}
fD= *_i32(a,uint32(b)+32)
py= *_i32(a,uint32(fD))
fE=py-1
*_i32(a,uint32(fD))=fE
if fE!=0{goto a
}
pz= *_i32(a,uint32(b)+32)
Fn13802(m,pz)
a=m.M
pA=m.ExcPending
if pA!=0{goto b
}
goto a
fL:Fn11315(m,l0,l0,av,b+32)
a=m.M
pw=m.ExcPending
if pw!=0{goto b
}
goto fM
ex:fF= *_i32(a,uint32(e)+20)
if fF<0{goto a
}
Fn11315(m,l0,l0,fF,l0+80)
a=m.M
pD=m.ExcPending
if pD!=0{goto b
}
goto a
ey:if 0<=aw{goto fN
}
fO:pH=int32(*_u8(a,uint32(b)+41))
if pH==0{goto a
}
fG= *_i32(a,uint32(b)+32)
pI= *_i32(a,uint32(fG))
fH=pI-1
*_i32(a,uint32(fG))=fH
if fH!=0{goto a
}
pJ= *_i32(a,uint32(b)+32)
Fn13802(m,pJ)
a=m.M
pK=m.ExcPending
if pK!=0{goto b
}
goto a
fN:Fn11315(m,l0,l0,aw,b+32)
a=m.M
pG=m.ExcPending
if pG!=0{goto b
}
goto fO
ev:fI= *_i32(a,uint32(e)+20)
if fI<0{goto a
}
Fn11315(m,l0,l0,fI,l0+80)
a=m.M
pN=m.ExcPending
if pN!=0{goto b
}
goto a
ew:if 0<=ax{goto fP
}
fQ:pS=int32(*_u8(a,uint32(b)+41))
if pS==0{goto a
}
fJ= *_i32(a,uint32(b)+32)
pT= *_i32(a,uint32(fJ))
fK=pT-1
*_i32(a,uint32(fJ))=fK
if fK!=0{goto a
}
pU= *_i32(a,uint32(b)+32)
Fn13802(m,pU)
a=m.M
pV=m.ExcPending
if pV!=0{goto b
}
goto a
fP:Fn11315(m,l0,l0,ax,b+32)
a=m.M
pR=m.ExcPending
if pR!=0{goto b
}
goto fQ
eu:if 0<=ay{goto fR
}
fS:p1=int32(*_u8(a,uint32(b)+41))
if p1==0{goto a
}
fL= *_i32(a,uint32(b)+32)
p2= *_i32(a,uint32(fL))
fM=p2-1
*_i32(a,uint32(fL))=fM
if fM!=0{goto a
}
p3= *_i32(a,uint32(b)+32)
Fn13802(m,p3)
a=m.M
p4=m.ExcPending
if p4!=0{goto b
}
goto a
fR:Fn11315(m,l0,l0,ay,b+32)
a=m.M
p0=m.ExcPending
if p0!=0{goto b
}
goto fS
er:p8= *_i32(a,uint32(c))
u2=int64(*_u32(a,uint32(p8)+16))
*_i32(a,uint32(fN)+8)=4
*_i64(a,uint32(fN))=u2
fO=0
goto es
et:if 0<=az{goto fT
}
fU:qa=int32(*_u8(a,uint32(b)+41))
if qa==0{goto a
}
fP= *_i32(a,uint32(b)+32)
qb= *_i32(a,uint32(fP))
fQ=qb-1
*_i32(a,uint32(fP))=fQ
if fQ!=0{goto a
}
qc= *_i32(a,uint32(b)+32)
Fn13802(m,qc)
a=m.M
qd=m.ExcPending
if qd!=0{goto b
}
goto a
fT:Fn11315(m,l0,l0,az,b+32)
a=m.M
p9=m.ExcPending
if p9!=0{goto b
}
goto fU
aC:fT= *_i32(a,uint32(e)+20)
if fT<0{goto a
}
Fn11315(m,l0,l0,fT,l0+80)
a=m.M
qi=m.ExcPending
if qi!=0{goto b
}
goto a
eq:qj= *_i32(a,uint32(c))
*_i32(a,uint32(b)+40)=4
u3=int64(*_u32(a,uint32(qj)+24))
*_i64(a,uint32(b)+32)=u3
fV= *_i32(a,uint32(e)+20)
if fV<0{goto a
}
Fn11315(m,l0,l0,fV,b+32)
a=m.M
qk=m.ExcPending
if qk!=0{goto b
}
ql=int32(*_u8(a,uint32(b)+41))
if ql==0{goto a
}
fW= *_i32(a,uint32(b)+32)
qm= *_i32(a,uint32(fW))
fX=qm-1
*_i32(a,uint32(fW))=fX
if fX!=0{goto a
}
qn= *_i32(a,uint32(b)+32)
Fn13802(m,qn)
a=m.M
qo=m.ExcPending
if qo!=0{goto b
}
goto a
en:h= *_i32(a,uint32(d))
bM=int32(*_u8(a,uint32(c)+8))
if bM==6{goto fV
}
if qs!=0{goto fW
}
gb=2
if uint32(bM)<=uint32(gb){goto fX
}
gh= *_i32(a,uint32(h)+20)
if gh==0{goto aO
}
qG= *_i32(a,uint32(h)+16)
aF=qG+24
gi=gh<<5
fY:qH=int32(*_u8(a,uint32(aF-16)))
if qH!=0{goto fZ
}
f0:gl=32
gm=gi-gl
if gm!=0{aF=aF+gl
gi=gm
goto fY
}
aO:U=2
z: *_i32(a,uint32(b+32)+8)=U
gn=0
goto eo
A:U=3
goto z
fV:r= *_i32(a,uint32(c))
in= *_i64(a,uint32(r)+8)
if in==0{goto f1
}
cv=in
f2:bN= *_i32(a,uint32(h)+16)
qv= *_i32(a,uint32(h)+12)
fZ= *_i32(a,uint32(bN+(qv|base.I32_wrap_i64(cv))<<2))
if fZ== -1{goto f3
}
bO=fZ+bN
f0= *_i32(a,uint32(bO)+24)
if f0==r{bQ=bO
goto aP
}
aA=bO
aB=f0
f4:u6= *_i64(a,uint32(aA)+16)
if u6!=cv{goto N
}
if aB==0{goto N
}
f1= *_i32(a,uint32(aB)+16)
qw= *_i32(a,uint32(r)+16)
if f1!=qw{goto N
}
qx=Fn37983(m,aB+20,r+20,f1)
a=m.M
if qx==0{bQ=aA
goto aP
}
N:f2= *_i32(a,uint32(aA)+12)
if f2== -1{goto f5
}
bP=f2+bN
f3= *_i32(a,uint32(bP)+24)
if f3!=r{aA=bP
aB=f3
goto f4
}
bQ=bP
aP:bR=bQ
aQ:if bR!=0{goto A
}
goto aO
f1:u4=Fn13772(m,r)
a=m.M
u5= *_i64(a,uint32(r)+8)
cv=u5
goto f2
f3:bR=0
goto aQ
f5:bR=0
goto aQ
fW:f4=2
if bM!=4{U=f4
goto z
}
bj= *_i64(a,uint32(c))
f5=0
qy=int32(*_u8(a,uint32(h)+8))
if qy&4!=0{goto f6
}
f7= *_i32(a,uint32(h)+16)
qB= *_i32(a,uint32(h)+12)
f8= *_i32(a,uint32(f7+(qB|base.I32_wrap_i64(bj))<<2))
if f8== -1{bS=f5
goto O
}
f9=f8
f7:aC=f9+f7
u8= *_i64(a,uint32(aC)+16)
if u8!=bj{goto aR
}
qC= *_i32(a,uint32(aC)+24)
if qC!=0{goto aR
}
bT=aC
aS:if bT==0{U=f4
goto z
}
goto A
O:bT=bS
goto aS
f6:u7=int64(*_u32(a,uint32(h)+20))
if uint64(bj)<uint64(u7){goto f8
}
f9:bT=0
goto aS
f8:qz= *_i32(a,uint32(h)+16)
f6=qz+base.I32_wrap_i64(bj)<<4
qA=int32(*_u8(a,uint32(f6)+8))
if qA!=0{bS=f6
goto O
}
goto f9
ga:bS=f5
goto O
aR:ga= *_i32(a,uint32(aC)+12)
if ga!= -1{f9=ga
goto f7
}
goto ga
fX:s= *(*int32)(unsafe.Add(a,_consts[57]))
io= *_i64(a,uint32(s)+8)
if io==0{goto gb
}
cw=io
gc:bU= *_i32(a,uint32(h)+16)
qD= *_i32(a,uint32(h)+12)
gc= *_i32(a,uint32(bU+(qD|base.I32_wrap_i64(cw))<<2))
if gc== -1{goto gd
}
bV=gc+bU
gd= *_i32(a,uint32(bV)+24)
if gd==s{bX=bV
goto aT
}
aD=bV
aE=gd
ge:vb= *_i64(a,uint32(aD)+16)
if vb!=cw{goto P
}
if aE==0{goto P
}
ge= *_i32(a,uint32(aE)+16)
qE= *_i32(a,uint32(s)+16)
if ge!=qE{goto P
}
qF=Fn37983(m,aE+20,s+20,ge)
a=m.M
if qF==0{bX=aD
goto aT
}
P:gf= *_i32(a,uint32(aD)+12)
if gf== -1{goto gf
}
bW=gf+bU
gg= *_i32(a,uint32(bW)+24)
if gg!=s{aD=bW
aE=gg
goto ge
}
bX=bW
aT:bY=bX
aU:if bY!=0{goto A
}
U=gb
goto z
gb:u9=Fn13772(m,s)
a=m.M
va= *_i64(a,uint32(s)+8)
cw=va
goto gc
gd:bY=0
goto aU
gf:bY=0
goto aU
fZ:gj= *_i32(a,uint32(aF))
*_i32(a,uint32(T))=gj
qI= *_i32(a,uint32(gj)+4)
if qI&64!=0{goto gg
}
gk=262
gh: *_i32(a,uint32(T)+8)=gk
qJ=Fn13685(m,c,T)
a=m.M
qK=m.ExcPending
if qK!=0{goto b
}
if qJ==0{goto A
}
goto f0
gg:gk=6
goto gh
ep:if 0<=aG{goto gi
}
gj:qM=int32(*_u8(a,uint32(b)+41))
if qM==0{goto a
}
gp= *_i32(a,uint32(b)+32)
qN= *_i32(a,uint32(gp))
gq=qN-1
*_i32(a,uint32(gp))=gq
if gq!=0{goto a
}
qO= *_i32(a,uint32(b)+32)
Fn13802(m,qO)
a=m.M
qP=m.ExcPending
if qP!=0{goto b
}
goto a
gi:Fn11315(m,l0,l0,aG,b+32)
a=m.M
qL=m.ExcPending
if qL!=0{goto b
}
goto gj
k: *_i32(a,uint32(aH+12))=F
b0=0
goto aB
eh:gu= *_i32(a,uint32(d))
V= *_i32(a,uint32(c))
bZ=int32(*_i8(a,uint32(V)+20))
if 57<bZ{goto B
}
q4= *_i32(a,uint32(V)+16)
if bZ<=47{goto gk
}
gl:q6=Fn13343(m,V+20,q4,aI+8)
a=m.M
if q6==0{goto B
}
ve= *_i64(a,uint32(aI)+8)
q7=Fn13327(m,gu,ve)
a=m.M
F=q7
goto k
eg:x= *_f64(a,uint32(c))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(x)<<1){goto gm
}
if base.F64_lt(x,float64(-9.223372036854776e+18))|base.F64_ge(x,float64(9.223372036854776e+18))!=0{goto gn
}
cB=x
bk=base.I64_trunc_sat_f64_s(x)
aV:if base.F64_ne(cB,base.F64_convert_i64_s(bk))!=0{b0=gt
goto aB
}
q2= *_i32(a,uint32(d))
q3=Fn13327(m,q2,bk)
a=m.M
F=q3
goto k
ef:q0= *_i32(a,uint32(d))
vc= *_i64(a,uint32(c))
q1=Fn13327(m,q0,vc)
a=m.M
F=q1
goto k
ee:qY= *_i32(a,uint32(d))
qZ=Fn13327(m,qY,1)
a=m.M
F=qZ
goto k
ed:qW= *_i32(a,uint32(d))
qX=Fn13327(m,qW,0)
a=m.M
F=qX
goto k
gm:cB=x
bk=0
goto aV
gn:vd=Fn13721(m,x)
a=m.M
vr= *_f64(a,uint32(c))
cB=vr
bk=vd
goto aV
B:q8=Fn13325(m,gu,V)
a=m.M
F=q8
goto k
gk:if bZ!=45{goto B
}
q5=int32(*_u8(a,uint32(V)+21))
if uint32((q5-58)&255)<246{goto B
}
goto gl
ei:if b1==0{t=E
goto j
}
ra=int32(*_u8(a,uint32(b1)+8))
if ra==254{t=E
goto j
}
goto ej
ek:gv=3
goto el
em:if 0<=aJ{goto gp
}
gq:rc=int32(*_u8(a,uint32(b)+41))
if rc==0{goto a
}
gw= *_i32(a,uint32(b)+32)
rd= *_i32(a,uint32(gw))
gx=rd-1
*_i32(a,uint32(gw))=gx
if gx!=0{goto a
}
re= *_i32(a,uint32(b)+32)
Fn13802(m,re)
a=m.M
rf=m.ExcPending
if rf!=0{goto b
}
goto a
gp:Fn11315(m,l0,l0,aJ,b+32)
a=m.M
rb=m.ExcPending
if rb!=0{goto b
}
goto gq
ec:if 0<=aK{goto gr
}
gs:rm=int32(*_u8(a,uint32(b)+41))
if rm==0{goto a
}
gy= *_i32(a,uint32(b)+32)
rn= *_i32(a,uint32(gy))
gz=rn-1
*_i32(a,uint32(gy))=gz
if gz!=0{goto a
}
ro= *_i32(a,uint32(b)+32)
Fn13802(m,ro)
a=m.M
rp=m.ExcPending
if rp!=0{goto b
}
goto a
gr:Fn11315(m,l0,l0,aK,b+32)
a=m.M
rl=m.ExcPending
if rl!=0{goto b
}
goto gs
aA:ru=m.G0
aM=ru-16
m.G0=aM
gC= -1
rv=int32(*_u8(a,uint32(d)+8))
switch rv-2{case 0:goto gt
case 1:goto gu
case 2:goto gv
case 3:goto gw
case 4:goto gx
default:b3=gC
}
aW:m.G0=aM+16
if b3== -1{n=u
goto e
}
k= *_i32(a,uint32(aL)+12)
rJ=int32(*_u8(a,uint32(c)+8))
if rJ==253{goto gy
}
gz:if gA&1==0{goto gA
}
if k==0{goto gB
}
gF=int32(*_u8(a,uint32(k)+8))
if gF!=5{goto gC
}
it= *_f64(a,uint32(k))
if base.F64_ne(it,it)!=0{n=u
goto e
}
gD:rO=Fn13668(m,k)
a=m.M
rP=m.ExcPending
if rP!=0{goto b
}
if rO!=0{goto gE
}
gG=3
gF: *_i32(a,uint32(G)+8)=gG
goto r
l: *_i32(a,uint32(aL+12))=H
b3=0
goto aW
gx:gD= *_i32(a,uint32(c))
W= *_i32(a,uint32(d))
b2=int32(*_i8(a,uint32(W)+20))
if 57<b2{goto C
}
rE= *_i32(a,uint32(W)+16)
if b2<=47{goto gG
}
gH:rG=Fn13343(m,W+20,rE,aM+8)
a=m.M
if rG==0{goto C
}
vh= *_i64(a,uint32(aM)+8)
rH=Fn13327(m,gD,vh)
a=m.M
H=rH
goto l
gw:y= *_f64(a,uint32(d))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(y)<<1){goto gI
}
if base.F64_lt(y,float64(-9.223372036854776e+18))|base.F64_ge(y,float64(9.223372036854776e+18))!=0{goto gJ
}
cC=y
bl=base.I64_trunc_sat_f64_s(y)
aX:if base.F64_ne(cC,base.F64_convert_i64_s(bl))!=0{b3=gC
goto aW
}
rC= *_i32(a,uint32(c))
rD=Fn13327(m,rC,bl)
a=m.M
H=rD
goto l
gv:rA= *_i32(a,uint32(c))
vf= *_i64(a,uint32(d))
rB=Fn13327(m,rA,vf)
a=m.M
H=rB
goto l
gu:ry= *_i32(a,uint32(c))
rz=Fn13327(m,ry,1)
a=m.M
H=rz
goto l
gt:rw= *_i32(a,uint32(c))
rx=Fn13327(m,rw,0)
a=m.M
H=rx
goto l
gI:cC=y
bl=0
goto aX
gJ:vg=Fn13721(m,y)
a=m.M
vs= *_f64(a,uint32(d))
cC=vs
bl=vg
goto aX
C:rI=Fn13325(m,gD,W)
a=m.M
H=rI
goto l
gG:if b2!=45{goto C
}
rF=int32(*_u8(a,uint32(W)+21))
if uint32((rF-58)&255)<246{goto C
}
goto gH
gy:if k==0{n=u
goto e
}
rK=int32(*_u8(a,uint32(k)+8))
if rK==254{n=u
goto e
}
goto gz
gA:if k==0{goto gK
}
rL=int32(*_u8(a,uint32(k)+8))
if rL==1{goto gL
}
gE=3
gM: *_i32(a,uint32(G)+8)=gE
goto r
gK: *_i32(a,uint32(G)+8)=2
goto r
gL:gE=2
goto gM
gB: *_i32(a,uint32(G)+8)=3
goto r
gC:if gF!=253{goto gD
}
rM= *_i32(a,uint32(k))
rN= *_i32(a,uint32(rM)+24)
if rN==0{n=u
goto e
}
*_i32(a,uint32(G)+8)=2
goto r
gE:gG=2
goto gF
eb:if 0<=aN{goto gN
}
gO:rR=int32(*_u8(a,uint32(b)+41))
if rR==0{goto a
}
gH= *_i32(a,uint32(b)+32)
rS= *_i32(a,uint32(gH))
gI=rS-1
*_i32(a,uint32(gH))=gI
if gI!=0{goto a
}
rT= *_i32(a,uint32(b)+32)
Fn13802(m,rT)
a=m.M
rU=m.ExcPending
if rU!=0{goto b
}
goto a
gN:Fn11315(m,l0,l0,aN,b+32)
a=m.M
rQ=m.ExcPending
if rQ!=0{goto b
}
goto gO
az:gO= *_i32(a,uint32(e)+20)
if gO<0{goto a
}
Fn11315(m,l0,l0,gO,l0+80)
a=m.M
se=m.ExcPending
if se!=0{goto b
}
goto a
w:r5=Fn13325(m,gJ,X)
a=m.M
I=r5
goto d8
d6:if b5!=45{goto w
}
r2=int32(*_u8(a,uint32(X)+21))
if uint32((r2-58)&255)<246{goto w
}
goto d7
d9:Fn11315(m,l0,l0,gL,b+32)
a=m.M
r9=m.ExcPending
if r9!=0{goto b
}
goto ea
ay:hd= *_i32(a,uint32(e)+20)
if hd<0{goto a
}
Fn11315(m,l0,l0,hd,l0+80)
a=m.M
sE=m.ExcPending
if sE!=0{goto b
}
goto a
d3:Y= -1
sj=int32(*_u8(a,uint32(d)+8))
if sj!=6{N=Y
goto p
}
v= *_i32(a,uint32(c))
i= *_i32(a,uint32(d))
b8=int32(*_i8(a,uint32(i)+20))
if 57<b8{goto D
}
aR= *_i32(a,uint32(i)+16)
if b8<=47{goto gP
}
gQ:b9=i+20
ca=aQ+8
Z=0
gQ=int32(*_u8(a,uint32(b9)))
cb=base.B2i32(gQ==45)
gR=b9+cb
ip=int64(*_i8(a,uint32(gR)))
if base.B2i32(1<uint32(aR))&base.B2i32(ip==48)!=0{K=Z
goto u
}
if 19<aR-cb{K=Z
goto u
}
cx=ip-48
*_i64(a,uint32(ca))=cx
if gQ==45{goto gR
}
gS=1
gS:if aR!=gS{goto gT
}
bm=cx
gU:sm=int32(*_u8(a,uint32(b9)))
if sm==45{goto gV
}
if bm<0{K=Z
goto u
}
gW:K=1
u:if K==0{goto D
}
bn= *_i64(a,uint32(aQ)+8)
gX=0
sn=int32(*_u8(a,uint32(v)+8))
if sn&4!=0{goto gX
}
gZ= *_i32(a,uint32(v)+16)
sq= *_i32(a,uint32(v)+12)
g0= *_i32(a,uint32(gZ+(sq|base.I32_wrap_i64(bn))<<2))
if g0== -1{cd=gX
goto Q
}
g1=g0
gY:aS=g1+gZ
vk= *_i64(a,uint32(aS)+16)
if vk!=bn{goto aY
}
sr= *_i32(a,uint32(aS)+24)
if sr!=0{goto aY
}
ce=aS
aZ:L=ce
gZ:if L==0{N=Y
goto p
}
aV=int32(*_u8(a,uint32(L)+8))
if aV==254{N=Y
goto p
}
if aV==1{goto g0
}
g8=3
g1:if gP&1==0{aW=g8
goto L
}
if aV!=5{goto g2
}
iu= *_f64(a,uint32(L))
if base.F64_ne(iu,iu)!=0{N=Y
goto p
}
g3:sx=Fn13668(m,L)
a=m.M
sy=m.ExcPending
if sy!=0{goto b
}
if sx!=0{goto g4
}
g9=3
g5:aW=g9
goto L
D:ir= *_i64(a,uint32(i)+8)
if ir==0{goto g6
}
cz=ir
g7:cf= *_i32(a,uint32(v)+16)
ss= *_i32(a,uint32(v)+12)
g3= *_i32(a,uint32(cf+(ss|base.I32_wrap_i64(cz))<<2))
if g3== -1{goto g8
}
cg=g3+cf
g4= *_i32(a,uint32(cg)+24)
if g4==i{ci=cg
goto a0
}
aT=cg
aU=g4
g9:vn= *_i64(a,uint32(aT)+16)
if vn!=cz{goto R
}
if aU==0{goto R
}
g5= *_i32(a,uint32(aU)+16)
st= *_i32(a,uint32(i)+16)
if g5!=st{goto R
}
su=Fn37983(m,aU+20,i+20,g5)
a=m.M
if su==0{ci=aT
goto a0
}
R:g6= *_i32(a,uint32(aT)+12)
if g6== -1{goto ha
}
ch=g6+cf
g7= *_i32(a,uint32(ch)+24)
if g7!=i{aT=ch
aU=g7
goto g9
}
ci=ch
a0:cj=ci
a1:L=cj
goto gZ
gP:if b8!=45{goto D
}
sk=int32(*_u8(a,uint32(i)+21))
if uint32((sk-58)&255)<246{goto D
}
goto gQ
gR:gS=2
goto gS
gT:gT=cb^ -1+aR
iq=cx
cc=gR+1
hb:sl=int32(*_u8(a,uint32(cc)))
gU=sl-48
if 9<uint32(gU&255){K=Z
goto u
}
cy=iq*10+base.I64_extend_i32_u(gU)&255
*_i64(a,uint32(ca))=cy
gV=1
gW=gT-gV
if gW!=0{gT=gW
iq=cy
cc=cc+gV
goto hb
}
bm=cy
goto gU
gV:if bm-1<0{K=Z
goto u
}
*_i64(a,uint32(ca))=0-bm
goto gW
Q:ce=cd
goto aZ
gX:vj=int64(*_u32(a,uint32(v)+20))
if uint64(bn)<uint64(vj){goto hc
}
hd:ce=0
goto aZ
hc:so= *_i32(a,uint32(v)+16)
gY=so+base.I32_wrap_i64(bn)<<4
sp=int32(*_u8(a,uint32(gY)+8))
if sp!=0{cd=gY
goto Q
}
goto hd
he:cd=gX
goto Q
aY:g2= *_i32(a,uint32(aS)+12)
if g2!= -1{g1=g2
goto gY
}
goto he
g6:vl=Fn13772(m,i)
a=m.M
vm= *_i64(a,uint32(i)+8)
cz=vm
goto g7
g8:cj=0
goto a1
ha:cj=0
goto a1
g0:g8=2
goto g1
g2:if aV!=253{goto g3
}
sv= *_i32(a,uint32(L))
sw= *_i32(a,uint32(sv)+24)
if sw!=0{aW=2
goto L
}
N=Y
goto p
g4:g9=2
goto g5
d4:Fn11315(m,l0,l0,ha,b+32)
a=m.M
sz=m.ExcPending
if sz!=0{goto b
}
goto d5
o: *_i32(a,uint32(b+32)+8)=aa
ck=0
goto ax
d0:if c==0{aa=2
goto o
}
sL=int32(*_u8(a,uint32(c)+8))
if sL==1{goto hf
}
hh=3
hg:aa=hh
goto o
hf:hh=2
goto hg
aw:sO=Fn13668(m,c)
a=m.M
sP=m.ExcPending
if sP!=0{goto b
}
if sO!=0{goto hh
}
hj=3
hi:aa=hj
goto o
d1:if hi!=253{goto aw
}
sM= *_i32(a,uint32(c))
sN= *_i32(a,uint32(sM)+24)
if sN!=0{aa=2
goto o
}
ck= -1
goto ax
hh:hj=2
goto hi
d2:if 0<=aX{goto hj
}
hk:sR=int32(*_u8(a,uint32(b)+41))
if sR==0{goto a
}
hk= *_i32(a,uint32(b)+32)
sS= *_i32(a,uint32(hk))
hl=sS-1
*_i32(a,uint32(hk))=hl
if hl!=0{goto a
}
sT= *_i32(a,uint32(b)+32)
Fn13802(m,sT)
a=m.M
sU=m.ExcPending
if sU!=0{goto b
}
goto a
hj:Fn11315(m,l0,l0,aX,b+32)
a=m.M
sQ=m.ExcPending
if sQ!=0{goto b
}
goto hk
dU:hm=8
goto dV
dW:hn=7
goto dX
dY:ho=3
goto dZ
dS:ht= *_i32(a,uint32(e)+20)
if ht<0{goto a
}
Fn11315(m,l0,l0,ht,l0+80)
a=m.M
s5=m.ExcPending
if s5!=0{goto b
}
goto a
dT:if 0<=aZ{goto hl
}
hm:s9=int32(*_u8(a,uint32(b)+41))
if s9==0{goto a
}
hu= *_i32(a,uint32(b)+32)
ta= *_i32(a,uint32(hu))
hv=ta-1
*_i32(a,uint32(hu))=hv
if hv!=0{goto a
}
tb= *_i32(a,uint32(b)+32)
Fn13802(m,tb)
a=m.M
tc=m.ExcPending
if tc!=0{goto b
}
goto a
hl:Fn11315(m,l0,l0,aZ,b+32)
a=m.M
s8=m.ExcPending
if s8!=0{goto b
}
goto hm
K:hB= *_i32(a,uint32(e)+20)
if hB<0{goto a
}
Fn11315(m,l0,l0,hB,l0+80)
a=m.M
tl=m.ExcPending
if tl!=0{goto b
}
goto a
dQ:Fn11315(m,l0,l0,hy,b+32)
a=m.M
tg=m.ExcPending
if tg!=0{goto b
}
goto dR
dM:hE= *_i32(a,uint32(e)+20)
if hE<0{goto a
}
Fn11315(m,l0,l0,hE,l0+80)
a=m.M
tm=m.ExcPending
if tm!=0{goto b
}
goto a
dN:tu= *_i32(a,uint32(a4)+4)
a5=a3+tu<<4
goto dP
dO: *_i32(a,uint32(b)+16)=0
goto H
a2:tT=int32(*_u8(a,uint32(f)+25))
if tT==1{goto hn
}
tW= *_i32(a,uint32(l0)+4)
tX= *_i32(a,uint32(tW)+36)
tY= *_i32(a,uint32(co)+68)
tZ=base.I32_div_s(f-tY,int32(28))
hQ= *_i32(a,uint32(tX+tZ*36))
if hQ!= -1{goto ho
}
hR=0
hp:hS=hR
hq: *_i32(a,uint32(b)+16)=hS
cp=b+16
hT=hI
hr:hU= *_i32(a,uint32(cp))
if hU==0{goto av
}
t0=int32(*_u8(a,uint32(hU)+8))
switch t0-253{case 0,1:goto av
case 2:goto a
default:}
hV=hT-1
if hV!=0{cp=cp+4
hT=hV
goto hr
}
goto dK
a3:tM=int32(*_u8(a,uint32(f)+26))
if tM==1{goto hs
}
tP= *_i32(a,uint32(l0)+4)
tQ= *_i32(a,uint32(tP)+36)
tR= *_i32(a,uint32(a7)+68)
tS=base.I32_div_s(f-tR,int32(28))
hN= *_i32(a,uint32(tQ+tS*36)+4)
if hN!= -1{goto ht
}
hO=0
hu:hP=hO
hv: *_i32(a,uint32(b)+20)=hP
co=a7
goto a2
dJ:cn= *_i32(a,uint32(l0))
tF=int32(*_u8(a,uint32(f)+53))
if tF==1{goto hw
}
tI= *_i32(a,uint32(l0)+4)
tJ= *_i32(a,uint32(tI)+36)
tK= *_i32(a,uint32(cn)+68)
hJ=28
tL=base.I32_div_s(f-tK+hJ,hJ)
hK= *_i32(a,uint32(tJ+tL*36))
if hK!= -1{goto hx
}
hL=0
hy:hM=hL
hz: *_i32(a,uint32(b)+24)=hM
a7=cn
goto a3
dI:tE= *_i32(a,uint32(l0))
a7=tE
goto a3
dH:tD= *_i32(a,uint32(l0))
co=tD
goto a2
hw:tG= *_i32(a,uint32(cn)+124)
tH= *_i32(a,uint32(f)+32)
hM=tG+tH<<4
goto hz
hx:hL=a6+hK<<4
goto hy
hs:tN= *_i32(a,uint32(a7)+124)
tO= *_i32(a,uint32(f)+8)
hP=tN+tO<<4
goto hv
ht:hO=a6+hN<<4
goto hu
hn:tU= *_i32(a,uint32(co)+124)
tV= *_i32(a,uint32(f)+4)
hS=tU+tV<<4
goto hq
ho:hR=a6+hQ<<4
goto hp
dL:if 0<=a8{goto hA
}
hB:t5=int32(*_u8(a,uint32(b)+41))
if t5==0{goto a
}
hW= *_i32(a,uint32(b)+32)
t6= *_i32(a,uint32(hW))
hX=t6-1
*_i32(a,uint32(hW))=hX
if hX!=0{goto a
}
t7= *_i32(a,uint32(b)+32)
Fn13802(m,t7)
a=m.M
t8=m.ExcPending
if t8!=0{goto b
}
goto a
hA:Fn11315(m,l0,l0,a8,b+32)
a=m.M
t4=m.ExcPending
if t4!=0{goto b
}
goto hB
bV:Fn11315(m,l0,l0,hY,l0+80)
a=m.M
ua=m.ExcPending
if ua!=0{goto b
}
goto bW
bX:Fn11315(m,l0,l0,hZ,l0+80)
a=m.M
ub=m.ExcPending
if ub!=0{goto b
}
goto bY
hC: *_i32(a,uint32(b)+20)=0
goto ab
bo:ui= *_i32(a,uint32(l0)+4)
uj= *_i32(a,uint32(ui)+36)
uk=base.I32_div_s(a9-a0,int32(28))
h2= *_i32(a,uint32(uj+uk*36))
if h2== -1{goto hC
}
ba=a2+h2<<4
goto bp
hD: *_i32(a,uint32(b)+24)=0
goto i
bq:uo= *_i32(a,uint32(l0)+4)
up= *_i32(a,uint32(uo)+36)
uq=base.I32_div_s(bb-a0,int32(28))
h4= *_i32(a,uint32(up+uq*36))
if h4== -1{goto hD
}
bc=a2+h4<<4
goto br
bi:vo=Fn13772(m,w)
a=m.M
vp= *_i64(a,uint32(w)+8)
cA=vp
goto bj
bk:bf=0
goto Z
bm:bf=0
goto Z
bn:if 0<=bg{goto hE
}
hF:uA=int32(*_u8(a,uint32(b)+41))
if uA==0{goto a
}
id= *_i32(a,uint32(b)+32)
uB= *_i32(a,uint32(id))
ie=uB-1
*_i32(a,uint32(id))=ie
if ie!=0{goto a
}
uC= *_i32(a,uint32(b)+32)
Fn13802(m,uC)
a=m.M
uD=m.ExcPending
if uD!=0{goto b
}
goto a
hE:Fn11315(m,l0,l0,bg,b+32)
a=m.M
uz=m.ExcPending
if uz!=0{goto b
}
goto hF
bh:if bh<0{goto F
}
Fn11315(m,l0,l0,bh,b+32)
a=m.M
uI=m.ExcPending
if uI!=0{goto b
}
goto F
bf:ik= *_i32(a,uint32(l2)+12)
if ik<0{goto g
}
Fn11315(m,l0,l0,ik,b+32)
a=m.M
uQ=m.ExcPending
if uQ!=0{goto b
}
goto g
bg:if bi<0{goto g
}
Fn11315(m,l0,l0,bi,b+32)
a=m.M
uT=m.ExcPending
if uT!=0{goto b
}
goto g
goto g
}
func Fn15008(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var sD,OF,bM,ch,OG,OH,bk,OI,kd,sE,sF,OJ,sG,sH,OK,OL int32
var sI,sJ,e,aP,k,aQ,F,o,d,q,b,aR,c,r,g,s int32
var f,t,j,ai,l,P,i,aj,n,ak,a4,aS,h,aT,E,aU int32
var al,aV,O,aW,z,aX,am,aY,p,aZ,a5,a0,aH,a1,a6,a2 int32
var OM,ON,OO,OP,ke,sK,sL,sM,OQ,kf,sN,sO,sP,OR,kg,kh int32
var sQ,sR,sS,OS,ki,kj,kk,sT,sU,sV,OT,kl,sW,OU,fu,dq int32
var bN,dr,OV,OW,km,OX,OY,sX,OZ,O0,sY,sZ,s0,s1,O1,O2 int32
var O3,s2,kn,ko,s3,s4,O4,s5,s6,kp,s7,O5,hf,fv,bO,fw int32
var O6,O7,s8,O8,s9,O9,Pa,kq,ta,Pb,Pc,tb,Pd,Pe,tc,td int32
var ci,bP,kr,eg,te,tf,tg,Pf,ks,th,ti,tj,tk,Pg,kt,tl int32
var tm,tn,to,Ph,ku,tp,tq,Pi,fx,eh,fy,tr,Pj,Pk,Pl,fz int32
var ts,Pm,Pn,tt,Po,Pp,tu,Pq,Pr,tv,Ps,Pt,tw,tx,fA,ei int32
var kv,hg,ty,tz,tA,Pu,kw,tB,tC,Pv,hh,fB,hi,kx,Pw,Px int32
var Py,ky,tD,Pz,PA,tE,PB,PC,tF,hj,tG,kz,kA,kB,fC,ej int32
var hk,tH,tI,tJ,PD,kC,tK,tL,PE,kD,kE,fD,kF,tM,tN,PF int32
var PG,kG,tO,PH,PI,tP,PJ,PK,tQ,tR,tS,tT,tU,PL,kH,tV int32
var tW,tX,tY,PM,kI,tZ,t0,PN,fE,ds,fF,t1,t2,t3,kJ,kK int32
var kL,kM,PO,t4,kN,kO,kP,kQ,cO,ek,fG,fH,PP,t5,PQ,kR int32
var fI,kS,kT,kU,t6,kV,t7,PR,kW,el,kX,t8,t9,ua,PS,kY int32
var kZ,ub,uc,ud,PT,k0,k1,ue,uf,ug,PU,k2,uh,PV,dt,du int32
var dv,fJ,ui,PW,hl,uj,uk,ul,um,hm,fK,hn,em,k3,k4,cj int32
var PX,PY,un,uo,PZ,k5,ho,en,hp,up,uq,ur,us,ut,uu,uv int32
var P0,uw,k6,ux,k7,uy,uz,uA,uB,k8,uC,k9,eo,fL,hq,hr int32
var uD,P1,la,lb,lc,uE,uF,ld,P2,P3,uG,uH,uI,P4,uJ,uK int32
var hs,le,uL,uM,uN,P5,lf,lg,uO,uP,uQ,P6,lh,li,uR,uS int32
var uT,P7,lj,uU,P8,fM,ck,ep,eq,an,P9,Qa,lk,aI,ll,Qb int32
var cl,ht,Qc,Qd,lm,uV,uW,uX,Qe,ln,Qf,lo,uY,uZ,Qg,Qh int32
var lp,u0,u1,u2,Qi,Qj,u3,dw,er,es,lq,u4,u5,dx,u6,u7 int32
var u8,u9,va,Qk,hu,fN,bc,Ql,fO,Qm,fP,Qn,fQ,fR,Qo,vb int32
var Qp,hv,Qq,Qr,Qs,Qt,vc,Qu,hw,Qv,Qw,Qx,Qy,vd,Qz,hx int32
var QA,QB,QC,QD,ve,QE,hy,QF,QG,QH,QI,vf,vg,vh,dy,vi int32
var vj,vk,vl,vm,QJ,QK,QL,QM,QN,vn,ao,ap,aq,QO,vo,QP int32
var vp,QQ,vq,QR,vr,QS,vs,QT,vt,QU,vu,QV,vv,QW,vw,QX int32
var vx,QY,vy,QZ,vz,Q0,vA,Q1,vB,Q2,vC,Q3,vD,Q4,vE,Q5 int32
var vF,Q6,vG,Q7,lr,hz,ls,bQ,vH,lt,Q8,cP,cm,Q9,bR,vI int32
var Ra,Rb,vJ,Rc,Rd,vK,Re,Rf,vL,Rg,Rh,vM,Ri,Rj,vN,Rk int32
var Rl,vO,vP,Rm,Rn,vQ,vR,lu,cQ,cR,hA,Ro,Rp,lv,Rq,vS int32
var Rr,lw,Rs,Rt,lx,Ru,Rv,ly,Rw,Rx,lz,Ry,Rz,lA,RA,RB int32
var cS,vT,et,eu,RC,lB,lC,vU,vV,vW,lD,vX,vY,vZ,v0,v1 int32
var lE,a7,RD,v2,RE,v3,RF,v4,RG,v5,RH,v6,RI,v7,RJ,v8 int32
var RK,v9,RL,wa,RM,wb,RN,wc,RO,wd,RP,we,RQ,wf,RR,wg int32
var RS,lF,wh,wi,wj,hB,hC,wk,lG,ev,wl,wm,wn,wo,aJ,wp int32
var wq,wr,RT,ws,RU,wt,RV,wu,RW,wv,RX,ww,RY,wx,RZ,wy int32
var R0,wz,R1,wA,R2,wB,R3,wC,R4,wD,R5,wE,R6,wF,R7,wG int32
var wH,R8,hD,lH,wI,wJ,hE,lI,fS,lJ,lK,wK,wL,wM,lL,wN int32
var wO,wP,lM,wQ,wR,R9,lN,wS,wT,wU,wV,lO,lP,wW,ew,wX int32
var wY,Sa,wZ,Sb,w0,Sc,w1,Sd,lQ,w2,w3,w4,fT,lR,w5,Se int32
var w6,w7,lS,w8,w9,xa,lT,xb,xc,Sf,lU,xd,xe,xf,xg,lV int32
var lW,xh,ex,xi,xj,Sg,xk,Sh,xl,Si,xm,Sj,lX,xn,xo,xp int32
var lY,lZ,xq,Sk,Sl,xr,xs,xt,l2,l3,xu,l4,l5,Sm,xv,Sn int32
var xw,So,xx,xy,xz,xA,xB,xC,xD,xE,dz,l6,l7,l8,l9,xF int32
var xG,ma,xH,Sp,xI,Sq,mb,mc,ey,xJ,Sr,hF,hG,Ss,xK,St int32
var Su,xL,md,ez,u,eA,xM,hH,Sv,cT,xN,Sw,Sx,Sy,xO,Sz int32
var SA,xP,SB,xQ,SC,SD,SE,xR,SF,SG,me,mf,xS,SH,mg,xT int32
var SI,SJ,xU,xV,xW,bl,SK,SL,SM,SN,SO,SP,SQ,SR,SS,ST int32
var SU,SV,SW,SX,mh,mi,xX,xY,xZ,mj,aK,bm,mk,ml,mm,SY int32
var x0,hI,x1,fU,mn,x2,cn,x3,a8,hJ,x4,x5,x6,x7,x8,x9 int32
var ya,yb,yc,yd,ye,yf,yg,yh,yi,yj,yk,yl,ym,yn,yo,yp int32
var yq,yr,ys,yt,yu,yv,yw,yx,yy,yz,yA,yB,yC,yD,yE,yF int32
var yG,yH,yI,SZ,hK,hL,yJ,mo,yK,yL,S0,yM,hM,yN,yO,S1 int32
var S2,hN,yP,mp,yQ,yR,S3,bE,eB,hO,hP,hQ,hR,yS,yT,S4 int32
var mq,yU,yV,yW,fV,yX,hS,mr,yY,ms,fW,dA,hT,yZ,hU,y0 int32
var S5,S6,mt,mu,mv,mw,mx,fX,y1,y2,y3,eC,my,y4,S7,y5 int32
var dB,hV,y6,S8,S9,co,mz,fY,y7,y8,mA,y9,mB,Ta,za,zb int32
var zc,mC,zd,mD,ze,mE,zf,mF,mG,zg,Tb,mH,Tc,Td,Te,zh int32
var af,Tf,zi,mI,mJ,mK,mL,mM,eD,cp,Tg,mN,zj,Th,zk,mO int32
var fZ,hW,f0,eE,cq,zl,zm,hX,hY,zn,mP,zo,Ti,hZ,zp,zq int32
var mQ,zr,cU,cV,cW,bL,bF,zs,mR,zt,zu,zv,h0,mS,mT,h1 int32
var zw,zx,Tj,zy,zz,mU,mV,zA,mW,zB,zC,mX,Tk,zD,zE,Tl int32
var zF,h2,mY,mZ,h3,zG,zH,Tm,zI,zJ,m0,zK,zL,zM,zN,m1 int32
var zO,zP,h4,m2,m3,h5,zQ,zR,Tn,zS,zT,m4,zU,zV,zW,zX int32
var zY,zZ,z0,z1,z2,z3,z4,m5,m6,m7,m8,eF,eG,m9,na,z5 int32
var z6,z7,h6,eH,z8,z9,Aa,Ab,Ac,nb,nc,nd,ne,nf,ng,eI int32
var eJ,eK,eL,To,Tp,Ad,eM,v,Ae,eN,Af,h7,Tq,cX,Ag,Tr int32
var Ts,Tt,Ah,Tu,Tv,Ai,Tw,Aj,Tx,Ty,Tz,Ak,TA,TB,nh,Al int32
var ni,Am,TC,nj,An,TD,TE,Ao,Ap,Aq,TF,bn,bo,TG,TH,TI int32
var TJ,TK,TL,TM,TN,TO,TP,TQ,TR,TS,TT,nk,nl,Ar,As,At int32
var nm,bd,aL,bp,nn,no,np,TU,Au,h8,Av,f1,nq,Aw,cr,Ax int32
var a9,h9,Ay,Az,AA,AB,AC,AD,AE,AF,AG,AH,AI,AJ,AK,AL int32
var AM,AN,AO,AP,AQ,AR,AS,AT,AU,AV,AW,AX,AY,AZ,ia,A0 int32
var A1,A2,A3,A4,A5,A6,A7,A8,A9,Ba,Bb,TV,ib,ic,Bc,nr int32
var Bd,Be,TW,Bf,id,Bg,Bh,TX,TY,ns,nt,Bi,nu,Bj,Bk,TZ int32
var bG,eO,ie,ig,ih,ii,Bl,Bm,T0,nv,Bn,Bo,Bp,f2,Bq,ij int32
var nw,Br,nx,f3,dC,ik,Bs,il,Bt,T1,T2,ny,nz,nA,nB,nC int32
var f4,Bu,Bv,Bw,eP,nD,Bx,T3,By,dD,im,Bz,T4,T5,cs,nE int32
var f5,BA,BB,nF,BC,nG,T6,BD,BE,BF,nH,BG,nI,BH,nJ,BI int32
var nK,nL,BJ,T7,nM,T8,T9,Ua,BK,ag,Ub,Uc,Ud,f6,cY,BL int32
var eQ,w,BM,eR,BN,in,Ue,cZ,BO,Uf,Ug,Uh,BP,Ui,Uj,BQ int32
var Uk,BR,Ul,Um,Un,BS,Uo,Up,nN,BT,nO,BU,Uq,nP,BV,Ur int32
var Us,BW,BX,BY,Ut,bq,br,Uu,Uv,Uw,Ux,Uy,Uz,UA,UB,UC int32
var UD,UE,UF,UG,UH,nQ,nR,BZ,B0,B1,nS,be,aM,bs,nT,nU int32
var nV,UI,B2,io,B3,f7,nW,B4,ct,B5,ba,ip,B6,B7,B8,B9 int32
var Ca,Cb,Cc,Cd,Ce,Cf,Cg,Ch,Ci,Cj,Ck,Cl,Cm,Cn,Co,Cp int32
var Cq,Cr,Cs,Ct,Cu,Cv,Cw,Cx,iq,Cy,Cz,CA,CB,CC,CD,CE int32
var CF,CG,CH,CI,CJ,UJ,ir,is,CK,nX,CL,CM,UK,CN,it,CO int32
var CP,UL,UM,nY,nZ,CQ,n0,CR,CS,UN,bH,eS,iu,iv,iw,ix int32
var CT,CU,UO,n1,CV,CW,CX,f8,CY,iy,n2,CZ,n3,f9,dE,iz int32
var C0,iA,C1,UP,UQ,n4,n5,n6,n7,n8,ga,C2,C3,C4,eT,n9 int32
var C5,UR,C6,dF,iB,C7,US,UT,cu,oa,gb,C8,C9,ob,Da,oc int32
var UU,Db,Dc,Dd,od,De,oe,Df,of,Dg,og,oh,Dh,UV,oi,UW int32
var UX,UY,Di,ah,UZ,Dj,Dk,Dl,Dm,Dn,Q,cv,eU,R,gc,eV int32
var c0,c1,cw,cx,bt,dG,cy,dH,dI,dJ,dK,dL,cz,dM,dN,dO int32
var iC,gd,Do,bu,bz,c2,oj,iD,Dp,Dq,iE,Dr,Ds,U0,Dt,iF int32
var U1,U2,Du,Dv,Dw,U3,U4,U5,ae,ge,eW,ok,U6,U7,c3,Dx int32
var ol,Dy,Dz,gf,bS,cA,om,U8,iG,DA,gg,U9,DB,on,DC,DD int32
var bI,gh,eX,oo,Va,Vb,op,dP,DE,iH,DF,DG,DH,oq,DI,or int32
var os,iI,Vc,DJ,DK,iJ,DL,DM,DN,ot,Vd,DO,DP,DQ,DR,DS int32
var DT,eY,ou,dQ,gi,Ve,DU,ov,Vf,ow,iK,cB,DV,dR,dS,dT int32
var gj,DW,bA,Vg,ox,oy,oz,oA,DX,DY,DZ,D0,D1,D2,oB,oC int32
var D3,Vh,oD,oE,D4,D5,D6,oF,D7,D8,bT,bU,Vi,D9,Vj,Ea int32
var Vk,Eb,Vl,Ec,Vm,Ed,Vn,Ee,Vo,Ef,Vp,oG,Eg,Eh,Ei,iL int32
var Ej,oH,oI,Ek,Vq,oJ,oK,El,Em,En,oL,Eo,Ep,bV,bW,Vr int32
var Eq,Vs,Er,Vt,Es,Vu,Et,Vv,Eu,Vw,Ev,Vx,Ew,Vy,oM,Ex int32
var Ey,iM,oN,Ez,oO,oP,Vz,oQ,EA,EB,EC,oR,ED,EE,EF,bX int32
var bY,VA,EG,VB,EH,VC,EI,VD,EJ,VE,EK,VF,EL,VG,EM,VH int32
var oS,EN,EO,oT,EP,EQ,oU,oV,ER,VI,oW,oX,ES,ET,EU,oY int32
var EV,EW,bZ,b0,VJ,EX,VK,EY,VL,EZ,VM,E0,VN,E1,VO,E2 int32
var VP,E3,VQ,oZ,E4,E5,gk,c4,c5,b1,o0,E6,VR,o1,E7,gl int32
var gm,VS,o2,VT,E8,VU,E9,Fa,Fb,Fc,o3,o4,o5,bv,bw,Fd int32
var VV,Fe,VW,o6,VX,Ff,VY,Fg,VZ,Fh,V0,Fi,V1,Fj,V2,Fk int32
var V3,Fl,V4,Fm,V5,Fn,V6,o7,Fo,Fp,o8,dU,iN,iO,V7,Fq int32
var iP,Fr,o9,pa,V8,Fs,V9,pb,Wa,Ft,gn,Fu,gp,Fv,Wb,Fw int32
var Wc,Wd,b2,cC,cD,b3,iQ,pc,iR,pd,Fx,Fy,Fz,FA,FB,FC int32
var FD,FE,FF,We,Wf,pe,FG,Wg,FH,FI,FJ,iS,iT,FK,pf,FL int32
var Wh,iU,FM,FN,pg,FO,gq,eZ,dV,b4,ph,e0,FP,pi,FQ,FR int32
var FS,FT,FU,FV,iV,iW,FW,pj,FX,Wi,iX,FY,FZ,pk,F0,F1 int32
var F2,F3,F4,pl,F5,Wj,Wk,F6,F7,gr,F8,gs,F9,iY,Ga,iZ int32
var i0,i1,Gb,Gc,Wl,Gd,pm,pn,e1,b5,gt,gu,dW,c6,po,pp int32
var pq,pr,Ge,ps,Gf,Gg,Gh,Gi,Gj,pt,Gk,Gl,Gm,Wm,i2,i3 int32
var Gn,pu,Wn,pv,Go,pw,Gp,Gq,Gr,px,Gs,Wo,Wp,Gt,Gu,Gv int32
var Gw,Gx,Gy,Gz,e2,gv,gw,bf,i4,gx,e3,gy,gz,gA,gB,py int32
var gC,pz,pA,pB,pC,pD,gD,pE,pF,pG,pH,GA,Wq,GB,GC,GD int32
var i5,i6,GE,pI,GF,Wr,i7,GG,GH,pJ,GI,gE,e4,dX,b6,pK int32
var e5,GJ,pL,Ws,GK,GL,GM,GN,GO,GP,i8,i9,pM,GQ,GR,Wt int32
var ja,GS,GT,pN,GU,GV,GW,GX,GY,pO,GZ,Wu,Wv,Ww,pP,G1 int32
var pQ,G2,pR,jb,G3,G4,G5,G6,Wx,G7,pS,pT,e6,c7,gF,gG int32
var dY,c8,pU,pV,pW,pX,G8,pY,G9,Ha,Hb,Hc,Hd,pZ,He,Hf int32
var Hg,jc,jd,Hh,p0,Wy,p1,Hi,p2,Hj,Hk,Hl,p3,Hm,Wz,WA int32
var Hn,Ho,Hp,Hq,Hr,e7,gH,gI,aE,gJ,gK,gL,e8,gM,dZ,e9 int32
var je,gN,jf,jg,jh,ji,jj,gO,jk,jl,jm,Hs,Ht,Hu,Hv,Hw int32
var Hx,Hy,Hz,HA,HB,HC,HD,p4,HE,gP,WB,WC,WD,p5,WE,WF int32
var HF,WG,p6,HG,p7,HH,HI,p8,HJ,p9,d0,HK,qa,HL,qb,WH int32
var qc,HM,HN,HO,HP,HQ,qd,b7,HR,b8,WI,HS,WJ,HT,WK,HU int32
var WL,HV,WM,HW,WN,HX,WO,HY,WP,qe,HZ,H0,qf,H1,WQ,H2 int32
var qg,qh,qi,jn,qj,qk,ql,qm,qn,qo,qp,qq,qr,qs,qt,qu int32
var qv,qw,qx,qy,qz,qA,WR,H3,H4,H5,H6,H7,H8,H9,WS,qB int32
var qC,qD,Ia,Ib,Ic,Id,Ie,If,Ig,Ih,Ii,qE,a3,qF,fa,jo int32
var jp,bx,jq,Ij,qG,WT,jr,qH,WU,js,WV,WW,cE,jt,WX,WY int32
var qI,Ik,Il,Im,WZ,qJ,W0,qK,In,Io,W1,W2,qL,Ip,Iq,Ir int32
var W3,W4,Is,d1,fb,fc,qM,It,Iu,d2,Iv,Iw,Ix,Iy,Iz,W5 int32
var ju,gQ,bg,W6,gR,W7,gS,W8,gT,gU,W9,IA,Xa,jv,Xb,Xc int32
var Xd,Xe,IB,Xf,jw,Xg,Xh,Xi,Xj,IC,Xk,jx,Xl,Xm,Xn,Xo int32
var ID,Xp,jy,Xq,Xr,Xs,Xt,IE,IF,IG,d3,IH,II,IJ,IK,IL int32
var Xu,Xv,Xw,Xx,Xy,IM,ar,as,at,Xz,IN,XA,IO,XB,IP,XC int32
var IQ,XD,IR,XE,IS,XF,IT,XG,IU,XH,IV,XI,IW,XJ,IX,XK int32
var IY,XL,IZ,XM,I0,XN,I1,XO,I2,XP,I3,XQ,I4,XR,I5,XS int32
var qN,jz,qO,b9,I6,qP,XT,c9,cF,XU,ca,I7,XV,XW,I8,XX int32
var XY,I9,XZ,X0,Ja,X1,X2,Jb,X3,X4,Jc,X5,X6,Jd,Je,X7 int32
var X8,Jf,Jg,qQ,da,db,jA,X9,Ya,qR,Yb,Jh,Yc,qS,Yd,Ye int32
var qT,Yf,Yg,qU,Yh,Yi,qV,Yj,Yk,qW,Yl,Ym,dc,Ji,Yn,Jj int32
var Jk,qX,qY,Jl,Jm,jB,aF,jC,d4,Yo,qZ,q0,q1,Jn,q2,Yp int32
var bB,Jo,Yq,Yr,Ys,cG,jD,Yt,Yu,q3,Jp,Jq,Jr,Yv,q4,Yw int32
var q5,Js,Jt,Yx,Yy,q6,Ju,Jv,Jw,Yz,YA,Jx,d5,fd,fe,q7 int32
var Jy,Jz,d6,JA,JB,JC,JD,JE,YB,jE,gV,bh,YC,gW,YD,gX int32
var YE,gY,gZ,YF,JF,YG,jF,YH,YI,YJ,YK,JG,YL,jG,YM,YN int32
var YO,YP,JH,YQ,jH,YR,YS,YT,YU,JI,YV,jI,YW,YX,YY,YZ int32
var JJ,JK,JL,d7,JM,JN,JO,JP,JQ,Y0,Y1,Y2,Y3,Y4,JR,au int32
var av,aw,Y5,JS,Y6,JT,Y7,JU,Y8,JV,Y9,JW,Za,JX,Zb,JY int32
var Zc,JZ,Zd,J0,Ze,J1,Zf,J2,Zg,J3,Zh,J4,Zi,J5,Zj,J6 int32
var Zk,J7,Zl,J8,Zm,J9,Zn,Ka,Zo,q8,jJ,q9,cb,Kb,ra,Zp int32
var dd,cH,Zq,cc,Kc,Zr,Zs,Kd,Zt,Zu,Ke,Zv,Zw,Kf,Zx,Zy int32
var Kg,Zz,ZA,Kh,ZB,ZC,Ki,Kj,ZD,ZE,Kk,Kl,rb,de,df,jK int32
var ZF,ZG,rc,ZH,Km,ZI,rd,ZJ,ZK,re,ZL,ZM,rf,ZN,ZO,rg int32
var ZP,ZQ,rh,ZR,ZS,dg,Kn,Ko,ri,rj,jL,aG,jM,d8,ZT,rk int32
var rl,rm,Kp,rn,ZU,bC,Kq,ZV,ZW,ZX,cI,jN,ZY,ZZ,ro,Kr int32
var Ks,Kt,Z0,rp,Z1,rq,Ku,Kv,Z2,Z3,rr,Kw,Kx,Ky,Z4,Z5 int32
var Kz,d9,ff,fg,rs,KA,KB,ea,KC,KD,KE,KF,KG,Z6,jO,g0 int32
var bi,Z7,g1,Z8,g2,Z9,g3,g4,aaa,KH,aab,jP,aac,aad,aae,aaf int32
var KI,aag,jQ,aah,aai,aaj,aak,KJ,aal,jR,aam,aan,aao,aap,KK,aaq int32
var jS,aar,aas,aat,aau,KL,KM,KN,eb,KO,KP,KQ,KR,KS,aav,aaw int32
var aax,aay,aaz,KT,ax,ay,az,aaA,KU,aaB,KV,aaC,KW,aaD,KX,aaE int32
var KY,aaF,KZ,aaG,K0,aaH,K1,aaI,K2,aaJ,K3,aaK,K4,aaL,K5,aaM int32
var K6,aaN,K7,aaO,K8,aaP,K9,aaQ,La,aaR,Lb,aaS,Lc,aaT,rt,jT int32
var ru,cd,Ld,rv,aaU,dh,cJ,aaV,ce,Le,aaW,aaX,Lf,aaY,aaZ,Lg int32
var aa0,aa1,Lh,aa2,aa3,Li,aa4,aa5,Lj,aa6,aa7,Lk,Ll,aa8,aa9,Lm int32
var Ln,rw,di,dj,jU,aba,abb,rx,abc,Lo,abd,ry,abe,abf,rz,abg int32
var abh,rA,abi,abj,rB,abk,abl,rC,abm,abn,dk,Lp,Lq,rD,rE,cK int32
var dl,g5,fh,Lr,rF,Ls,Lt,Lu,abo,rG,Lv,abp,jV,rH,jW,jX int32
var abq,abr,abs,Lw,Lx,Ly,Lz,LA,rI,LB,LC,LD,rJ,by,bD,fi int32
var cL,ec,abt,rK,LE,LF,LG,abu,rL,rM,LH,LI,LJ,abv,rN,rO int32
var LK,LL,LM,abw,rP,LN,abx,fj,g6,fk,fl,aby,abz,LO,rQ,rR int32
var rS,rT,LP,LQ,LR,LS,LT,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,x,G,C,K,y,L,N,D,H,A,B,I,J int32
var abA,LU,abB,abC,abD,abE,g7,fm,abF,aA,abG,abH,abI,abJ,aN,rU int32
var abK,cM,jY,abL,abM,rV,LV,LW,LX,abN,rW,abO,rX,LY,LZ,abP int32
var abQ,rY,L0,L2,L3,abR,abS,L4,ed,fn,fo,rZ,L5,L6,ee,L7 int32
var L8,Ma,Mb,Mc,abT,jZ,g8,bj,abU,g9,abV,ha,abW,hb,hc,abX int32
var Md,abY,j0,abZ,ab0,ab1,ab2,Me,ab3,j1,ab4,ab5,ab6,ab7,Mf,ab8 int32
var j2,ab9,aca,acb,acc,Mg,acd,j3,ace,acf,acg,ach,Mh,Mi,Mj,ef int32
var Mk,Ml,Mm,Mn,Mo,aci,acj,ack,acl,acm,Mp,aB,aC,aD,acn,Mq int32
var aco,Mr,acp,Ms,acq,Mt,acr,Mu,acs,Mv,act,Mw,acu,Mx,acv,My int32
var acw,Mz,acx,MA,acy,MB,acz,MC,acA,MD,acB,ME,acC,MF,acD,MG int32
var acE,MH,acF,MI,acG,r0,j4,r1,cf,MJ,r2,acH,dm,cN,acI,cg int32
var MK,acJ,acK,ML,acL,acM,MM,acN,acO,MN,acP,acQ,MO,acR,acS,MP int32
var acT,acU,MQ,MR,acV,acW,MS,MT,r3,dn,do,j5,acX,acY,r4,acZ int32
var MU,ac0,r5,ac1,ac2,r6,ac3,ac4,r7,ac5,ac6,r8,ac7,ac8,r9,ac9 int32
var ada,dp,MV,fp,fq,adb,sa,sb,MW,MX,MY,sc,MZ,M0,M1,M2 int32
var M3,sd,bb,adc,M4,add,M5,ade,M6,adf,M7,adg,M8,adh,M9,adi int32
var Na,adj,Nb,adk,Nc,adl,Nd,adm,Ne,adn,Nf,ado,Ng,adp,Nh,adq int32
var Ni,adr,se,Nj,Nk,Nl,j6,j7,Nm,sf,fr,Nn,No,Np,Nq,aO int32
var Nr,Ns,Nt,ads,Nu,adt,Nv,adu,Nw,adv,Nx,adw,Ny,adx,Nz,ady int32
var NA,adz,NB,adA,NC,adB,ND,adC,NE,adD,NF,adE,NG,adF,NH,adG int32
var NI,NJ,adH,j8,sg,NK,NL,j9,sh,hd,si,sj,NM,NN,NO,sk int32
var NP,NQ,NR,sl,NS,NT,adI,sm,NU,NV,NW,NX,sn,so,NY,fs int32
var NZ,N0,adJ,N1,adK,N2,adL,N3,adM,sp,N4,N5,N6,he,sq,N7 int32
var adN,N8,N9,sr,Oa,Ob,Oc,ss,Od,Oe,adO,st,Of,Og,Oh,Oi int32
var su,sv,Oj,ft,Ok,Ol,adP,Om,adQ,On,adR,Oo,adS,sw,Op,Oq int32
var Or,sx,sy,Os,adT,adU,Ot,Ou,Ov,sz,sA,adV,adW,Ow,sB,Ox int32
var Oy,Oz,OA,sC,OB,OC,OD,OE,bJ,bK int32
var ka,kb,kc int64
sD=0
OF=m.G0
bM=OF-16
m.G0=bM
ch= -2
if l0==sD{bJ=ch
bK=bM
goto j
}
OG= *_i32(a,uint32(l0)+32)
if OG==0{bJ=ch
bK=bM
goto j
}
OH= *_i32(a,uint32(l0)+36)
if OH==0{bJ=ch
bK=bM
goto j
}
bk= *_i32(a,uint32(l0)+28)
if bk==0{bJ=ch
bK=bM
goto j
}
OI= *_i32(a,uint32(bk))
if OI!=l0{bJ=ch
bK=bM
goto j
}
kd= *_i32(a,uint32(bk)+4)
if 31<uint32(kd-16180){bJ=ch
bK=bM
goto j
}
sE= *_i32(a,uint32(l0)+12)
if sE==0{bJ=ch
bK=bM
goto j
}
sF= *_i32(a,uint32(l0))
if sF==0{goto bA
}
bB:if kd==16191{goto bC
}
sH=kd
bD:OK= *_i32(a,uint32(bk)+64)
OL= *_i32(a,uint32(bk)+60)
sI= *_i32(a,uint32(l0)+4)
sJ= *_i32(a,uint32(l0)+16)
aP=l0
aQ=l1
o=sH
q=OK
aR=bk
r=sF
s=OL
t=sI
ai=sE
P=sD
aj=sJ
ak=sJ
aS=ch
aT=bM
aU=bk+116
aV=bk+1332
aW=bk+756
aX=bk+112
aY=bk+88
aZ=sI
a0=l1-5
a1=bk+92
a2=bk+114
e=aP
k=aQ
F=o
d=q
b=aR
c=r
g=s
f=t
j=ai
l=P
i=aj
n=ak
a4=aS
h=aT
E=aU
al=aV
O=aW
z=aX
am=aY
p=aZ
a5=a0
aH=a1
a6=a2
a:switch F-16180{case 0:goto bE
case 1:goto bF
case 2:goto bG
case 3:goto bH
case 4:goto bI
case 5:qE=d
a3=c
qF=g
fa=f
goto U
case 6:jB=d
aF=c
jC=g
d4=f
goto V
case 7:jL=d
aG=c
jM=g
d8=f
goto W
case 8:cK=d
dl=c
g5=g
fh=f
goto X
case 9:goto bJ
case 10:kJ=d
kK=c
kL=g
kM=f
goto Y
case 11:kN=d
kO=c
kP=g
kQ=f
goto Z
case 12:cO=d
ek=c
fG=g
fH=f
goto aa
case 13:goto bK
case 14:uj=d
uk=c
ul=g
um=f
goto ab
case 15:hm=d
fK=c
hn=g
em=f
goto ac
case 16:goto bL
case 17:goto bM
case 18:goto bN
case 19:Dj=d
Dk=c
Dl=g
Dm=f
Dn=l
goto ad
case 20:Q=e
cv=k
eU=d
R=b
gc=c
eV=g
c0=f
c1=j
cw=l
cx=i
bt=n
dG=a4
cy=h
dH=E
dI=al
dJ=O
dK=z
dL=am
cz=p
dM=a5
dN=aH
dO=a6
goto ae
case 21:goto bO
case 22:e2=e
gv=k
gw=d
bf=b
i4=c
gx=g
e3=f
gy=j
gz=l
gA=i
gB=n
py=a4
gC=h
pz=E
pA=al
pB=O
pC=z
pD=am
gD=p
pE=a5
pF=aH
pG=a6
goto af
case 23:goto bP
case 24:e7=e
gH=k
gI=d
aE=b
gJ=c
gK=g
gL=f
e8=j
gM=l
dZ=i
e9=n
je=a4
gN=h
jf=E
jg=al
jh=O
ji=z
jj=am
gO=p
jk=a5
jl=aH
jm=a6
goto ag
case 25:goto bQ
case 26:goto bR
case 27:goto bS
case 28:LP=d
LQ=c
LR=g
LS=f
LT=n
goto ah
case 29:x=e
G=k
C= -3
K=d
y=b
L=c
N=g
D=f
H=j
A=i
B=n
I=h
J=p
goto b
case 30:OE=h
goto ai
default:bJ=a4
bK=h
}
j:m.G0=bK+16
return bJ
bA:OJ= *_i32(a,uint32(l0)+4)
if OJ!=0{bJ=ch
bK=bM
goto j
}
goto bB
bC:sG=16192
*_i32(a,uint32(bk)+4)=sG
sH=sG
goto bD
ai:bJ= -4
bK=OE
goto j
b: *_i32(a,uint32(x)+16)=A
*_i32(a,uint32(x)+12)=H
*_i32(a,uint32(x)+4)=D
*_i32(a,uint32(x))=L
*_i32(a,uint32(y)+64)=K
*_i32(a,uint32(y)+60)=N
abA= *_i32(a,uint32(y)+44)
if abA!=0{goto aj
}
if A==B{g7=D
fm=A
goto B
}
LU= *_i32(a,uint32(y)+4)
if 16208<uint32(LU){g7=D
fm=A
goto B
}
if G!=4{goto aj
}
if 16205<uint32(LU){g7=D
fm=A
goto B
}
aj:abB=Fn15009(m,x,H,B-A)
a=m.M
abC=m.ExcPending
if abC!=0{goto bT
}
if abB!=0{goto bU
}
abD= *_i32(a,uint32(x)+16)
abE= *_i32(a,uint32(x)+4)
g7=abE
fm=abD
B:abF= *_i32(a,uint32(x)+8)
*_i32(a,uint32(x)+8)=abF+(J-g7)
aA=B-fm
abG= *_i32(a,uint32(x)+20)
*_i32(a,uint32(x)+20)=aA+abG
abH= *_i32(a,uint32(y)+32)
*_i32(a,uint32(y)+32)=abH+aA
abI=int32(*_u8(a,uint32(y)+12))
if abI&4==0{goto ak
}
if fm==B{goto ak
}
abJ= *_i32(a,uint32(x)+12)
aN=abJ-aA
rU= *_i32(a,uint32(y)+28)
abK= *_i32(a,uint32(y)+20)
if abK!=0{goto bV
}
fp=rU&65535
fq=int32(uint32(rU)>>16)
if aA==1{goto bW
}
if aN!=0{goto bX
}
Ov=1
bY:sz=Ov
al:sA=sz
bZ: *_i32(a,uint32(x)+48)=sA
*_i32(a,uint32(y)+28)=sA
ak:adV= *_i32(a,uint32(y)+64)
adW= *_i32(a,uint32(y)+8)
if adW!=0{goto b0
}
Ow=0
b1:sB= *_i32(a,uint32(y)+4)
if sB==16191{goto b2
}
Ox=0
b3:Oy=256
if sB==16194{goto b4
}
Oz=0
b5:if sB==16199{goto b6
}
OA=Oz
b7: *_i32(a,uint32(x)+44)=adV+Ow+Ox+OA
if C!=0{goto b8
}
sC= -5
b9:if fm==B{goto ca
}
OB=C
cb:if g7==J{goto cc
}
OC=C
cd:if G==4{goto ce
}
OD=OC
cf:bJ=OD
bK=I
goto j
c:x=S
G=T
C=Z
K=U
y=V
L=W
N=X
D=0
H=Y
A=aa
B=ab
I=ac
J=ad
goto b
ah:x=e
G=k
C=1
K=LP
y=b
L=LQ
N=LR
D=LS
H=j
A=i
B=LT
I=h
J=p
goto b
C: *_i32(a,uint32(b)+4)=16208
LP=rQ
LQ=rR
LR=rS
LS=rT
LT=ec
goto ah
cg:LO=0
rQ=LO
rR=fj
rS=LO
rT=fl
goto C
am:if rJ==0{rQ=by
rR=bD
rS=fi
rT=cL
goto C
}
abt= *_i32(a,uint32(b)+20)
if abt==0{rQ=by
rR=bD
rS=fi
rT=cL
goto C
}
if 31<uint32(by){goto ch
}
if cL==0{S=e
T=k
U=by
V=b
W=bD
X=fi
Y=j
Z=l
aa=i
ab=ec
ac=h
ad=p
goto c
}
rK=by+8
LE=1
LF=bD+LE
LG=cL-LE
abu=int32(*_u8(a,uint32(bD)))
rL=int32(int64(abu<<(uint(by)%32))+int64(fi))
if 23<uint32(by){goto ci
}
if LG==0{goto cj
}
rM=by+16
LH=2
LI=bD+LH
LJ=cL-LH
abv=int32(*_u8(a,uint32(bD)+1))
rN=int32(int64(abv<<(uint(rK)%32))+int64(rL))
if 15<uint32(by){goto ck
}
if LJ==0{goto cl
}
rO=by+24
LK=3
LL=bD+LK
LM=cL-LK
abw=int32(*_u8(a,uint32(bD)+2))
rP=int32(int64(abw<<(uint(rM)%32))+int64(rN))
if 7<uint32(by){goto cm
}
if LM==0{goto cn
}
LN=4
abx=int32(*_u8(a,uint32(bD)+3))
fj=bD+LN
g6=by|32
fk=int32(int64(abx<<(uint(rO)%32))+int64(rP))
fl=cL-LN
t:if rJ&4==0{goto an
}
aby= *_i32(a,uint32(b)+32)
if fk==aby{goto an
}
*_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8810622
abz= *_i32(a,uint32(b)+4)
o=abz
q=g6
r=fj
s=fk
t=fl
ak=ec
F=o
d=q
c=r
g=s
f=t
n=ak
goto a
X:Lr= *_i32(a,uint32(b)+20)
if Lr&512!=0{goto co
}
Lx=cK
Ly=dl
Lz=g5
LA=fh
cp:rI= *_i32(a,uint32(b)+36)
if rI!=0{goto cq
}
cr:LC=0
*_i32(a,uint32(e)+48)=LC
*_i32(a,uint32(b)+28)=LC
LD=16191
*_i32(a,uint32(b)+4)=LD
o=LD
q=Lx
r=Ly
s=Lz
t=LA
F=o
d=q
c=r
g=s
f=t
goto a
W:ZT=int32(*_u8(a,uint32(b)+21))
if ZT&16!=0{goto cs
}
Lq= *_i32(a,uint32(b)+36)
if Lq==0{rD=aG
rE=d8
goto ao
}
*_i32(a,uint32(Lq)+36)=0
rD=aG
rE=d8
ao: *_i32(a,uint32(b)+4)=16188
cK=jL
dl=rD
g5=jM
fh=rE
goto X
V:Yo=int32(*_u8(a,uint32(b)+21))
if Yo&8!=0{goto ct
}
Ko= *_i32(a,uint32(b)+36)
if Ko==0{ri=aF
rj=d4
goto ap
}
*_i32(a,uint32(Ko)+28)=0
ri=aF
rj=d4
ap: *_i32(a,uint32(b)+4)=16187
*_i32(a,uint32(b)+68)=0
jL=jB
aG=ri
jM=jC
d8=rj
goto W
U:jo= *_i32(a,uint32(b)+20)
if jo&1024==0{Jl=a3
Jm=fa
goto aq
}
jp= *_i32(a,uint32(b)+68)
if uint32(jp)<uint32(fa){goto cu
}
bx=fa
cv:if bx!=0{goto cw
}
Jk=jp
qX=a3
qY=fa
cx:if Jk==0{Jl=qX
Jm=qY
goto aq
}
x=e
G=k
C=l
K=qE
y=b
L=qX
N=qF
D=qY
H=j
A=i
B=n
I=h
J=p
goto b
ar: *_i32(a,uint32(b)+4)=16185
qE=If
a3=Ig
qF=Ih
fa=Ii
goto U
as:Ie= *_i32(a,uint32(b)+36)
if Ie!=0{goto cy
}
cz:If=Ia
Ig=Ib
Ih=Ic
Ii=Id
goto ar
D:x=e
G=k
C=eD
K=qD
y=b
L=qB
N=qC
D=0
H=j
A=i
B=n
I=h
J=p
goto b
cA: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8526952
WS= *_i32(a,uint32(b)+4)
o=WS
q=m5
r=m6
s=m7
t=m8
P=eD
F=o
d=q
c=r
g=s
f=t
l=P
goto a
at:S=Q
T=cv
U=eU+c0<<3
V=R
W=gc+c0
X=H9
Y=c1
Z=cw
aa=cx
ab=bt
ac=cy
ad=cz
goto c
au:S=Q
T=cv
U=e0+dV<<3
V=R
W=gq+dV
X=H8
Y=c1
Z=cw
aa=cx
ab=bt
ac=cy
ad=cz
goto c
av:S=pm
T=pn
U=e1+dW<<3
V=b5
W=gt+dW
X=H7
Y=po
Z=pp
aa=pq
ab=pr
ac=ps
ad=pt
goto c
aw:S=e2
T=gv
U=gw+e3<<3
V=bf
W=i4+e3
X=H6
Y=gy
Z=gz
aa=gA
ab=gB
ac=gC
ad=gD
goto c
ax:S=e2
T=gv
U=e5+dX<<3
V=bf
W=gE+dX
X=H5
Y=gy
Z=gz
aa=gA
ab=gB
ac=gC
ad=gD
goto c
ay:S=pS
T=pT
U=e6+dY<<3
V=c7
W=gF+dY
X=H4
Y=pU
Z=pV
aa=pW
ab=pX
ac=pY
ad=pZ
goto c
az:S=e
T=k
U=fZ+eE<<3
V=b
W=hW+eE
X=H3
Y=j
Z=eD
aa=i
ab=n
ac=h
ad=p
goto c
E:WR= *_i32(a,uint32(jn)+4)
aP=qg
aQ=qh
o=WR
q=qi
aR=jn
r=qj
s=qk
t=ql
ai=qm
P=qn
aj=qo
ak=qp
aS=qq
aT=qr
aU=qs
aV=qt
aW=qu
aX=qv
aY=qw
aZ=qx
a0=qy
a1=qz
a2=qA
e=aP
k=aQ
F=o
d=q
b=aR
c=r
g=s
f=t
j=ai
l=P
i=aj
n=ak
a4=aS
h=aT
E=aU
al=aV
O=aW
z=aX
am=aY
p=aZ
a5=a0
aH=a1
a6=a2
goto a
cB:p4= *_i32(a,uint32(aE)+72)
HE=e9-dZ
if uint32(HE)<uint32(p4){goto cC
}
HI= *_i32(a,uint32(aE)+68)
p8=e8-p4
HJ=HI
p9=HI
cD:if uint32(p9)<uint32(dZ){goto cE
}
d0=dZ
cF: *_i32(a,uint32(aE)+68)=HJ-d0
HK=d0&7
if HK==0{goto cG
}
qa=p8
HL=HK
qb=e8
cH:WH=int32(*_u8(a,uint32(qa)))
*_u8(a,uint32(qb))=uint8(WH)
qc=1
HM=qb+qc
HN=qa+qc
HO=HL-qc
if HO!=0{qa=HN
HL=HO
qb=HM
goto cH
}
HP=HN
HQ=d0& -8
qd=HM
cI:if 7<=uint32(d0-1){goto cJ
}
qf=qd
cK:H1=dZ-d0
WQ= *_i32(a,uint32(aE)+68)
if WQ!=0{qg=e7
qh=gH
qi=gI
jn=aE
qj=gJ
qk=gK
ql=gL
qm=qf
qn=gM
qo=H1
qp=e9
qq=je
qr=gN
qs=jf
qt=jg
qu=jh
qv=ji
qw=jj
qx=gO
qy=jk
qz=jl
qA=jm
goto E
}
H2=16200
*_i32(a,uint32(aE)+4)=H2
aP=e7
aQ=gH
o=H2
q=gI
aR=aE
r=gJ
s=gK
t=gL
ai=qf
P=gM
aj=H1
ak=e9
aS=je
aT=gN
aU=jf
aV=jg
aW=jh
aX=ji
aY=jj
aZ=gO
a0=jk
a1=jl
a2=jm
e=aP
k=aQ
F=o
d=q
b=aR
c=r
g=s
f=t
j=ai
l=P
i=aj
n=ak
a4=aS
h=aT
E=aU
al=aV
O=aW
z=aX
am=aY
p=aZ
a5=a0
aH=a1
a6=a2
goto a
aA:x=Hs
G=Ht
C=HA
K=Hu
y=Hv
L=Hw
N=Hx
D=Hy
H=Hz
A=0
B=HB
I=HC
J=HD
goto b
ag:if dZ!=0{goto cB
}
Hs=e7
Ht=gH
Hu=gI
Hv=aE
Hw=gJ
Hx=gK
Hy=gL
Hz=e8
HA=gM
HB=e9
HC=gN
HD=gO
goto aA
aB:if c8!=0{goto cL
}
Ho=e6
Hp=gF
Hq=gG
Hr=dY
cM: *_i32(a,uint32(c7)+4)=16204
e7=pS
gH=pT
gI=Ho
aE=c7
gJ=Hp
gK=Hq
gL=Hr
e8=pU
gM=pV
dZ=pW
e9=pX
je=G8
gN=pY
jf=G9
jg=Ha
jh=Hb
ji=Hc
jj=Hd
gO=pZ
jk=He
jl=Hf
jm=Hg
goto ag
af:pH= *_i32(a,uint32(bf)+84)
GA= -1
Wq= *_i32(a,uint32(bf)+92)
GB=int32(int64(GA<<(uint(Wq)%32))^int64(GA))
GC=pH+gx&GB<<2
GD=int32(*_u8(a,uint32(GC)+1))
if uint32(GD)<=uint32(gw){goto cN
}
if e3==0{H6=gx
goto aw
}
i5=gw
i6=i4
GE=gx
pI=1-e3
cO:GF=i5+8
Wr=int32(*_u8(a,uint32(i6)))
i7=int32(int64(Wr<<(uint(i5)%32))+int64(GE))
GG=pH+i7&GB<<2
GH=int32(*_u8(a,uint32(GG)+1))
if uint32(GF)<uint32(GH){goto cP
}
gE=i6+1
e4=i7
dX=0-pI
b6=GH
pK=GG
e5=GF
cQ:GJ=int32(*_u16(a,uint32(pK)+2))
pL=int32(*_u8(a,uint32(pK)))
if 16<=uint32(pL){goto cR
}
GK=2
GL=pH+GJ<<(uint(GK)%32)
GM= -1
GN=int32(int64(GM<<(uint(pL+b6)%32))^int64(GM))
GO=GL+int32(uint32(e4&GN)>>(uint(b6)%32))<<(uint(GK)%32)
GP=int32(*_u8(a,uint32(GO)+1))
if uint32(b6+GP)<=uint32(e5){goto cS
}
if dX==0{H5=e4
goto ax
}
i8=e5
i9=gE
pM=1-dX
GQ=e4
cT:GR=i8+8
Wt=int32(*_u8(a,uint32(i9)))
ja=int32(int64(Wt<<(uint(i8)%32))+int64(GQ))
GS=GL+int32(uint32(ja&GN)>>(uint(b6)%32))<<2
GT=int32(*_u8(a,uint32(GS)+1))
if uint32(GR)<uint32(b6+GT){goto cU
}
GV=i9+1
GW=ja
GX=0-pM
GY=GT
pO=GS
GZ=GR
cV:Wu=int32(*_u8(a,uint32(pO)))
Wv=int32(*_u16(a,uint32(pO)+2))
Ww= *_i32(a,uint32(bf)+uint32(_consts[58]))
pP=Wu
G1=Wv
pQ=GV
G2=int32(uint32(GW)>>(uint(b6)%32))
pR=GX
jb=GY
G3=GZ-b6
G4=Ww+b6
cW: *_i32(a,uint32(bf)+uint32(_consts[58]))=G4+jb
G5=G3-jb
G6=int32(uint32(G2)>>(uint(jb)%32))
if pP&64!=0{goto cX
}
*_i32(a,uint32(bf)+4)=16203
G7=pP&15
*_i32(a,uint32(bf)+76)=G7
*_i32(a,uint32(bf)+72)=G1&65535
pS=e2
pT=gv
e6=G5
c7=bf
gF=pQ
gG=G6
dY=pR
c8=G7
pU=gy
pV=gz
pW=gA
pX=gB
G8=py
pY=gC
G9=pz
Ha=pA
Hb=pB
Hc=pC
Hd=pD
pZ=gD
He=pE
Hf=pF
Hg=pG
goto aB
aC:if c6==0{goto cY
}
if uint32(e1)<uint32(c6){goto cZ
}
Gq=e1
Gr=gt
px=gu
Gs=dW
c0:Wo= *_i32(a,uint32(b5)+uint32(_consts[58]))
*_i32(a,uint32(b5)+uint32(_consts[58]))=Wo+c6
Wp= *_i32(a,uint32(b5)+68)
Gt= -1
Gu=Wp+px&int32(int64(Gt<<(uint(c6)%32))^int64(Gt))
*_i32(a,uint32(b5)+68)=Gu
Gv=Gu
Gw=Gq-c6
Gx=Gr
Gy=int32(uint32(px)>>(uint(c6)%32))
Gz=Gs
c1: *_i32(a,uint32(b5)+4)=16202
*_i32(a,uint32(b5)+uint32(_consts[59]))=Gv
e2=pm
gv=pn
gw=Gw
bf=b5
i4=Gx
gx=Gy
e3=Gz
gy=po
gz=pp
gA=pq
gB=pr
py=Ge
gC=ps
pz=Gf
pA=Gg
pB=Gh
pC=Gi
pD=Gj
gD=pt
pE=Gk
pF=Gl
pG=Gm
goto af
ae:if uint32(c0)<6{goto aD
}
if uint32(cx)<258{goto aD
}
*_i32(a,uint32(Q)+16)=cx
*_i32(a,uint32(Q)+12)=c1
*_i32(a,uint32(Q)+4)=c0
*_i32(a,uint32(Q))=gc
*_i32(a,uint32(R)+64)=eU
*_i32(a,uint32(R)+60)=eV
iC= *_i32(a,uint32(Q)+16)
gd= *_i32(a,uint32(Q)+12)
Do=bt-iC-gd
bu= *_i32(a,uint32(Q)+28)
bz= *_i32(a,uint32(bu)+52)
c2= *_i32(a,uint32(bu)+56)
oj= *_i32(a,uint32(bu)+44)
iD=c2+oj
Dp=c2+bz
Dq=bz&7
iE=gd+iC
Dr=iE-257
Ds= *_i32(a,uint32(Q))
U0= *_i32(a,uint32(Q)+4)
Dt=Ds+U0-5
iF= -1
U1= *_i32(a,uint32(bu)+92)
U2= *_i32(a,uint32(bu)+88)
Du=bz+bt
Dv= *_i32(a,uint32(bu)+84)
Dw= *_i32(a,uint32(bu)+80)
U3= *_i32(a,uint32(bu)+64)
U4= *_i32(a,uint32(bu)+60)
U5= *_i32(a,uint32(bu)+48)
ae=gd
ge=Ds
eW=U3
ok=U4
c2:if uint32(eW)<=14{goto c3
}
c3=ge
Dx=eW
ol=ok
c4:Dy=Dw+ol&int32(int64(iF<<(uint(U2)%32))^int64(iF))<<2
Dz=int32(*_u8(a,uint32(Dy)+1))
gf=Dy
bS=Dx-Dz
cA=int32(uint32(ol)>>(uint(Dz)%32))
c5:om=int32(*_u8(a,uint32(gf)))
if om==0{goto c6
}
iG=om&255
if om&16!=0{goto c7
}
if iG&64==0{goto c8
}
if iG&32!=0{DX=c3
DY=bS
DZ=cA
D0=16191
goto c9
}
ox=c3
oy=bS
oz=cA
oA=8984576
aE: *_i32(a,uint32(Q)+24)=oA
DX=ox
DY=oy
DZ=oz
D0=16209
c9: *_i32(a,uint32(bu)+4)=D0
iQ=ae
pc=DX
iR=DY
pd=DZ
aF: *_i32(a,uint32(Q)+12)=iQ
Fx=iR&7
*_i32(a,uint32(bu)+64)=Fx
Fy=pc-int32(uint32(iR)>>3)
*_i32(a,uint32(Q))=Fy
*_i32(a,uint32(Q)+16)=Dr-iQ+257
*_i32(a,uint32(Q)+4)=Dt-Fy+5
Fz= -1
*_i32(a,uint32(bu)+60)=pd&int32(int64(Fz<<(uint(Fx)%32))^int64(Fz))
FA= *_i32(a,uint32(R)+64)
FB= *_i32(a,uint32(R)+60)
FC= *_i32(a,uint32(Q)+4)
FD= *_i32(a,uint32(Q))
FE= *_i32(a,uint32(Q)+16)
FF= *_i32(a,uint32(Q)+12)
We= *_i32(a,uint32(R)+4)
if We!=16191{qg=Q
qh=cv
qi=FA
jn=R
qj=FD
qk=FB
ql=FC
qm=FF
qn=cw
qo=FE
qp=bt
qq=dG
qr=cy
qs=dH
qt=dI
qu=dJ
qv=dK
qw=dL
qx=cz
qy=dM
qz=dN
qA=dO
goto E
}
*_i32(a,uint32(R)+uint32(_consts[58]))= -1
Wf= *_i32(a,uint32(R)+4)
aP=Q
aQ=cv
o=Wf
q=FA
aR=R
r=FD
s=FB
t=FC
ai=FF
P=cw
aj=FE
ak=bt
aS=dG
aT=cy
aU=dH
aV=dI
aW=dJ
aX=dK
aY=dL
aZ=cz
a0=dM
a1=dN
a2=dO
e=aP
k=aQ
F=o
d=q
b=aR
c=r
g=s
f=t
j=ai
l=P
i=aj
n=ak
a4=aS
h=aT
E=aU
al=aV
O=aW
z=aX
am=aY
p=aZ
a5=a0
aH=a1
a6=a2
goto a
ad: *_i32(a,uint32(b)+4)=16200
Q=e
cv=k
eU=Dj
R=b
gc=Dk
eV=Dl
c0=Dm
c1=j
cw=Dn
cx=i
bt=n
dG=a4
cy=h
dH=E
dI=al
dJ=O
dK=z
dL=am
cz=p
dM=a5
dN=aH
dO=a6
goto ae
aG:cp= *_i32(a,uint32(b)+100)
Tg= *_i32(a,uint32(b)+104)
mN=cp+Tg
if uint32(mM)<uint32(mN){goto da
}
eI=mI
eJ=mJ
eK=mK
eL=mL
db:To=int32(*_u16(a,uint32(b)+628))
if To==0{goto dc
}
*_i32(a,uint32(b)+88)=9
*_i32(a,uint32(b)+80)=al
*_i32(a,uint32(b)+112)=al
Ad=0
eM=m.G0
v=eM+ -64
kb=0
*_i64(a,uint32(v)+32)=kb
*_i64(a,uint32(v)+40)=kb
*_i64(a,uint32(v)+48)=kb
*_i64(a,uint32(v)+56)=kb
if cp!=0{goto dd
}
TF= *_i32(a,uint32(am))
bn=TF
de:bo=0
TG=int32(*_u16(a,uint32(v)+60))
if TG!=0{goto df
}
TH=int32(*_u16(a,uint32(v)+58))
if TH!=0{goto dg
}
TI=int32(*_u16(a,uint32(v)+56))
if TI!=0{goto dh
}
TJ=int32(*_u16(a,uint32(v)+54))
if TJ!=0{goto di
}
TK=int32(*_u16(a,uint32(v)+52))
if TK!=0{goto dj
}
TL=int32(*_u16(a,uint32(v)+50))
if TL!=0{goto dk
}
TM=int32(*_u16(a,uint32(v)+48))
if TM!=0{goto dl
}
TN=int32(*_u16(a,uint32(v)+46))
if TN!=0{goto dm
}
TO=int32(*_u16(a,uint32(v)+44))
if TO!=0{goto dn
}
TP=int32(*_u16(a,uint32(v)+42))
if TP!=0{goto do
}
TQ=int32(*_u16(a,uint32(v)+40))
if TQ!=0{goto dp
}
TR=int32(*_u16(a,uint32(v)+38))
if TR!=0{goto dq
}
TS=int32(*_u16(a,uint32(v)+36))
if TS!=0{goto dr
}
TT=int32(*_u16(a,uint32(v)+34))
if TT!=0{goto ds
}
nl= *_i32(a,uint32(z))
Ar=4
*_i32(a,uint32(z))=nl+Ar
As=320
*_u16(a,uint32(nl))=uint16(As)
At=0
*_u16(a,uint32(nl)+2)=uint16(At)
nm= *_i32(a,uint32(z))
*_i32(a,uint32(z))=nm+Ar
*_u16(a,uint32(nm)+2)=uint16(At)
*_u16(a,uint32(nm))=uint16(As)
BK=1
dt: *_i32(a,uint32(am))=BK
ag=0
e:if ag!=0{goto du
}
*_i32(a,uint32(b)+92)=6
Uc= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+84)=Uc
Ud= *_i32(a,uint32(b)+100)
f6=E+Ud<<1
cY= *_i32(a,uint32(b)+104)
BL=0
eQ=m.G0
w=eQ+ -64
kc=0
*_i64(a,uint32(w)+32)=kc
*_i64(a,uint32(w)+40)=kc
*_i64(a,uint32(w)+48)=kc
*_i64(a,uint32(w)+56)=kc
if cY!=0{goto dv
}
Ut= *_i32(a,uint32(aH))
bq=Ut
dw:br=0
Uu=int32(*_u16(a,uint32(w)+60))
if Uu!=0{goto dx
}
Uv=int32(*_u16(a,uint32(w)+58))
if Uv!=0{goto dy
}
Uw=int32(*_u16(a,uint32(w)+56))
if Uw!=0{goto dz
}
Ux=int32(*_u16(a,uint32(w)+54))
if Ux!=0{goto dA
}
Uy=int32(*_u16(a,uint32(w)+52))
if Uy!=0{goto dB
}
Uz=int32(*_u16(a,uint32(w)+50))
if Uz!=0{goto dC
}
UA=int32(*_u16(a,uint32(w)+48))
if UA!=0{goto dD
}
UB=int32(*_u16(a,uint32(w)+46))
if UB!=0{goto dE
}
UC=int32(*_u16(a,uint32(w)+44))
if UC!=0{goto dF
}
UD=int32(*_u16(a,uint32(w)+42))
if UD!=0{goto dG
}
UE=int32(*_u16(a,uint32(w)+40))
if UE!=0{goto dH
}
UF=int32(*_u16(a,uint32(w)+38))
if UF!=0{goto dI
}
UG=int32(*_u16(a,uint32(w)+36))
if UG!=0{goto dJ
}
UH=int32(*_u16(a,uint32(w)+34))
if UH!=0{goto dK
}
nR= *_i32(a,uint32(z))
BZ=4
*_i32(a,uint32(z))=nR+BZ
B0=320
*_u16(a,uint32(nR))=uint16(B0)
B1=0
*_u16(a,uint32(nR)+2)=uint16(B1)
nS= *_i32(a,uint32(z))
*_i32(a,uint32(z))=nS+BZ
*_u16(a,uint32(nS)+2)=uint16(B1)
*_u16(a,uint32(nS))=uint16(B0)
Di=1
dL: *_i32(a,uint32(aH))=Di
ah=0
f:if ah!=0{goto dM
}
*_i32(a,uint32(b)+4)=16199
if k!=6{Dj=eI
Dk=eJ
Dl=eK
Dm=eL
Dn=0
goto ad
}
x=e
G=k
C=0
K=eI
y=b
L=eJ
N=eK
D=eL
H=j
A=i
B=n
I=h
J=p
goto b
aH:if uint32(dz)<=18{goto dN
}
dO: *_i32(a,uint32(b)+84)=al
*_i32(a,uint32(b)+112)=al
*_i32(a,uint32(b)+88)=7
*_i32(a,uint32(b)+80)=al
md=0
ez=m.G0
u=ez+ -64
ka=0
*_i64(a,uint32(u)+32)=ka
*_i64(a,uint32(u)+40)=ka
*_i64(a,uint32(u)+48)=ka
*_i64(a,uint32(u)+56)=ka
eA=E
xM=md
dP:hH=ez+ -32
Sv=int32(*_u16(a,uint32(eA)))
cT=1
xN=hH+Sv<<(uint(cT)%32)
Sw=int32(*_u16(a,uint32(xN)))
Sx=Sw+cT
*_u16(a,uint32(xN))=uint16(Sx)
Sy=int32(*_u16(a,uint32(eA+2)))
xO=hH+Sy<<(uint(cT)%32)
Sz=int32(*_u16(a,uint32(xO)))
SA=Sz+cT
*_u16(a,uint32(xO))=uint16(SA)
xP=4
SB=int32(*_u16(a,uint32(eA+xP)))
xQ=hH+SB<<(uint(cT)%32)
SC=int32(*_u16(a,uint32(xQ)))
SD=SC+cT
*_u16(a,uint32(xQ))=uint16(SD)
SE=int32(*_u16(a,uint32(eA+6)))
xR=hH+SE<<(uint(cT)%32)
SF=int32(*_u16(a,uint32(xR)))
SG=SF+cT
*_u16(a,uint32(xR))=uint16(SG)
me=xM+xP
if 16!=me{eA=eA+8
xM=me
goto dP
}
mf=E+me<<1
xS=3
dQ:SH=int32(*_u16(a,uint32(mf)))
mg=1
xT=ez+ -32+SH<<(uint(mg)%32)
SI=int32(*_u16(a,uint32(xT)))
SJ=SI+mg
*_u16(a,uint32(xT))=uint16(SJ)
xU=xS-mg
if xU!=0{mf=mf+2
xS=xU
goto dQ
}
xV= *_i32(a,uint32(am))
xW=int32(*_u16(a,uint32(u)+62))
if xW==0{goto dR
}
aK=15
bm=xW
i:if uint32(xV)<uint32(aK){goto dS
}
mk=aK
dT:ml=ez+ -32|2
mm=1
dU:SY=int32(*_u16(a,uint32(ml)))
if SY!=0{hI=mm
goto dV
}
x0=mm+1
if aK!=x0{ml=ml+2
mm=x0
goto dU
}
hI=aK
dV:if uint32(hI)<uint32(mk){goto dW
}
x1=hI
dX:fU=aK
mn=bm
x2=hI
cn=x1
x3=1
dY:a8= -1
hJ=int32(*_u16(a,uint32(u)+34))
if 2<uint32(hJ){af=a8
goto d
}
x4=int32(*_u16(a,uint32(u)+36))
x5=(4-hJ<<1)&65534-x4
if x5<0{af=a8
goto d
}
x6=int32(*_u16(a,uint32(u)+38))
x7=x5<<1-x6
if x7<0{af=a8
goto d
}
x8=int32(*_u16(a,uint32(u)+40))
x9=x7<<1-x8
if x9<0{af=a8
goto d
}
ya=int32(*_u16(a,uint32(u)+42))
yb=x9<<1-ya
if yb<0{af=a8
goto d
}
yc=int32(*_u16(a,uint32(u)+44))
yd=yb<<1-yc
if yd<0{af=a8
goto d
}
ye=int32(*_u16(a,uint32(u)+46))
yf=yd<<1-ye
if yf<0{af=a8
goto d
}
yg=int32(*_u16(a,uint32(u)+48))
yh=yf<<1-yg
if yh<0{af=a8
goto d
}
yi=int32(*_u16(a,uint32(u)+50))
yj=yh<<1-yi
if yj<0{af=a8
goto d
}
yk=int32(*_u16(a,uint32(u)+52))
yl=yj<<1-yk
if yl<0{af=a8
goto d
}
ym=int32(*_u16(a,uint32(u)+54))
yn=yl<<1-ym
if yn<0{af=a8
goto d
}
yo=int32(*_u16(a,uint32(u)+56))
yp=yn<<1-yo
if yp<0{af=a8
goto d
}
yq=int32(*_u16(a,uint32(u)+58))
yr=yp<<1-yq
if yr<0{af=a8
goto d
}
ys=int32(*_u16(a,uint32(u)+60))
yt=yr<<1-ys
if yt<0{af=a8
goto d
}
yu=yt<<1
if uint32(yu)<uint32(mn){af=a8
goto d
}
if 1|x3!=0{goto dZ
}
yv=0
d0:if yv!=0{af=a8
goto d
}
yw=0
*_u16(a,uint32(u)+2)=uint16(yw)
*_u16(a,uint32(u)+4)=uint16(hJ)
yx=hJ+x4
*_u16(a,uint32(u)+6)=uint16(yx)
yy=yx+x6
*_u16(a,uint32(u)+8)=uint16(yy)
yz=yy+x8
*_u16(a,uint32(u)+10)=uint16(yz)
yA=yz+ya
*_u16(a,uint32(u)+12)=uint16(yA)
yB=yA+yc
*_u16(a,uint32(u)+14)=uint16(yB)
yC=yB+ye
*_u16(a,uint32(u)+16)=uint16(yC)
yD=yC+yg
*_u16(a,uint32(u)+18)=uint16(yD)
yE=yD+yi
*_u16(a,uint32(u)+20)=uint16(yE)
yF=yE+yk
*_u16(a,uint32(u)+22)=uint16(yF)
yG=yF+ym
*_u16(a,uint32(u)+24)=uint16(yG)
yH=yG+yo
*_u16(a,uint32(u)+26)=uint16(yH)
yI=yH+yq
*_u16(a,uint32(u)+28)=uint16(yI)
SZ=yI+ys
*_u16(a,uint32(u)+30)=uint16(SZ)
hK=E
hL=yw
d1:yJ=int32(*_u16(a,uint32(hK)))
if yJ!=0{goto d2
}
d3:yM=int32(*_u16(a,uint32(hK+2)))
if yM!=0{goto d4
}
d5:hN=hL+2
if 18!=hN{hK=hK+4
hL=hN
goto d1
}
yP=int32(*_u16(a,uint32(E+hN<<1)))
if yP==0{goto d6
}
mp=1
yQ=u+yP<<(uint(mp)%32)
yR=int32(*_u16(a,uint32(yQ)))
S3=yR+mp
*_u16(a,uint32(yQ))=uint16(S3)
*_u16(a,uint32(O+yR<<(uint(mp)%32)))=uint16(hN)
d6:bE=0
switch md{case 0:goto d7
case 1:goto d8
case 2:goto d9
default:eB=bE
hO=bE
hP=bE
hQ=bE
hR=bE
}
F:yS=1
yT=yS<<(uint(cn)%32)
S4= *_i32(a,uint32(z))
mq=0
yU=mq
yV=x2
yW=cn
fV=mq
yX=mq
hS=S4
mr=yT
yY= -1
ea:ms=int32(1)<<(uint(yW)%32)
fW=yU
dA=yV
hT=yX
aI:yZ=1
hU=int32(*_u16(a,uint32(O+hT<<(uint(yZ)%32))))
if uint32(hU+yZ)<uint32(eB){mt=hU
mu=0
goto aJ
}
if uint32(hU)<uint32(eB){goto eb
}
y0=(hU-eB)<<1
S5=int32(*_u16(a,uint32(hO+y0)))
S6=int32(*_u8(a,uint32(y0+hP)))
mt=S5
mu=S6
aJ:mv=2
mw=dA-fV
mx=int32(-1)<<(uint(mw)%32)
fX=hS+(int32(uint32(fW)>>(uint(fV)%32))<<(uint(mv)%32)+int32(int64(ms)+int64(mx))<<(uint(mv)%32))
y1=ms
ec: *_u8(a,uint32(fX))=uint8(mu)
*_u16(a,uint32(fX+2))=uint16(mt)
*_u8(a,uint32(fX+1))=uint8(mw)
y2=int32(int64(mx)+int64(y1))
if y2!=0{fX=fX+mx<<(uint(mv)%32)
y1=y2
goto ec
}
y3=1
eC=y3<<(uint(dA-y3)%32)
ed:if eC&fW!=0{eC=int32(uint32(eC)>>1)
goto ed
}
my=1
y4=ez+ -32+dA<<(uint(my)%32)
S7=int32(*_u16(a,uint32(y4)))
y5=S7-my
*_u16(a,uint32(y4))=uint16(y5)
if eC!=0{goto ee
}
dB=0
ef:hV=hT+1
if y5&65535==0{goto eg
}
co=dA
eh:if uint32(co)<=uint32(cn){fW=dB
dA=co
hT=hV
goto aI
}
mz=dB&(yT-yS)
if mz==yY{fW=dB
dA=co
hT=hV
goto aI
}
if fV!=0{goto ei
}
fY=cn
ej:y7=co-fY
y8=int32(1)<<(uint(y7)%32)
if uint32(co)<uint32(fU){goto ek
}
zd=y8
mD=y7
el:ze=1
mE=zd+mr
if hQ&base.B2i32(852<uint32(mE))!=0{af=ze
goto d
}
if hR&base.B2i32(592<uint32(mE))!=0{af=ze
goto d
}
zf= *_i32(a,uint32(z))
mF=2
mG=zf+mz<<(uint(mF)%32)
*_u8(a,uint32(mG)+1)=uint8(cn)
*_u8(a,uint32(mG))=uint8(mD)
zg=hS+ms<<(uint(mF)%32)
Tb=int32(uint32(zg-zf)>>(uint(mF)%32))
*_u16(a,uint32(mG)+2)=uint16(Tb)
yU=dB
yV=co
yW=mD
fV=fY
yX=hV
hS=zg
mr=mE
yY=mz
goto ea
aK: *_i32(a,uint32(b)+4)=16207
rJ=xz
by=xA
bD=xB
fi=xC
cL=xD
ec=xE
goto am
aL:xy=0
xz=l4
xA=xy
xB=eq
xC=xy
xD=ep
xE=i
goto aK
em:xx=16206
*_i32(a,uint32(b)+4)=xx
o=xx
q=cO& -8
r=ek
s=int32(uint32(fG)>>(uint(cO&7)%32))
t=fH
F=o
d=q
c=r
g=s
f=t
goto a
en: *_i32(a,uint32(b)+4)=16192
qg=e
qh=k
qi=d
jn=b
qj=c
qk=g
ql=f
qm=j
qn=l
qo=i
qp=n
qq=a4
qr=h
qs=E
qt=al
qu=O
qv=z
qw=am
qx=p
qy=a5
qz=aH
qA=a6
goto E
bR:hs= *_i32(a,uint32(b)+12)
if hs==0{goto eo
}
if 31<uint32(d){goto ep
}
if f==0{S=e
T=k
U=d
V=b
W=c
X=g
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
le=d+8
uL=1
uM=c+uL
uN=f-uL
P5=int32(*_u8(a,uint32(c)))
lf=int32(int64(P5<<(uint(d)%32))+int64(g))
if 23<uint32(d){goto eq
}
if uN==0{goto er
}
lg=d+16
uO=2
uP=c+uO
uQ=f-uO
P6=int32(*_u8(a,uint32(c)+1))
lh=int32(int64(P6<<(uint(le)%32))+int64(lf))
if 15<uint32(d){goto es
}
if uQ==0{goto et
}
li=d+24
uR=3
uS=c+uR
uT=f-uR
P7=int32(*_u8(a,uint32(c)+2))
lj=int32(int64(P7<<(uint(lg)%32))+int64(lh))
if 7<uint32(d){goto eu
}
if uT==0{goto ev
}
uU=4
P8=int32(*_u8(a,uint32(c)+3))
fM=d|32
ck=int32(int64(P8<<(uint(li)%32))+int64(lj))
ep=f-uU
eq=c+uU
u:an=n-i
P9= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=an+P9
Qa= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=Qa+an
lk=hs&4
if lk==0{l4=hs
l5=lk
goto aM
}
if i==n{l4=hs
l5=lk
goto aM
}
aI=j-an
ll= *_i32(a,uint32(b)+28)
Qb= *_i32(a,uint32(b)+20)
if Qb!=0{goto ew
}
et=ll&65535
eu=int32(uint32(ll)>>16)
if an==1{goto ex
}
if aI!=0{goto ey
}
xt=1
ez:l2=xt
aN:l3=l2
eA: *_i32(a,uint32(e)+48)=l3
*_i32(a,uint32(b)+28)=l3
xu= *_i32(a,uint32(b)+12)
l4=xu
l5=xu&4
aM:if l5==0{goto aL
}
Sm= *_i32(a,uint32(b)+28)
xv=8
Sn= *_i32(a,uint32(b)+20)
if Sn!=0{goto eB
}
xw=int32(uint32((ck^base.I32_rotr(ck,int32(16)))&-16711936)>>(uint(xv)%32))^base.I32_rotr(ck,xv)
eC:if Sm==xw{goto aL
}
*_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8810645
So= *_i32(a,uint32(b)+4)
o=So
q=fM
r=eq
s=ck
t=ep
ak=i
F=o
d=q
c=r
g=s
f=t
n=ak
goto a
bQ:if i==0{Hs=e
Ht=k
Hu=d
Hv=b
Hw=c
Hx=g
Hy=f
Hz=j
HA=l
HB=n
HC=h
HD=p
goto aA
}
P4= *_i32(a,uint32(b)+68)
*_u8(a,uint32(j))=uint8(P4)
uJ=16200
*_i32(a,uint32(b)+4)=uJ
uK=1
o=uJ
ai=j+uK
aj=i-uK
F=o
j=ai
i=aj
goto a
aO:uC=k7
k9=k7<<1+24045136
eo=uy
fL=uz
hq=uA
hr=uB
eD:if 2<uint32(eo){goto eE
}
if hr==0{S=e
T=k
U=eo
V=b
W=fL
X=hq
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
uD=1
P1=int32(*_u8(a,uint32(fL)))
la=fL+uD
lb=int32(int64(P1<<(uint(eo)%32))+int64(hq))
lc=hr-uD
uE=eo|8
eF:uF=1
ld=uC+uF
*_i32(a,uint32(b)+108)=ld
P2=int32(*_u16(a,uint32(k9)))
P3=lb&7
*_u16(a,uint32(E+P2<<(uint(uF)%32)))=uint16(P3)
uG=3
uH=uE-uG
uI=int32(uint32(lb)>>(uint(uG)%32))
if ld!=k8{uC=ld
k9=k9+2
eo=uH
fL=la
hq=uI
hr=lc
goto eD
}
dz=k8
l6=uH
l7=la
l8=uI
l9=lc
goto aH
bM:k6= *_i32(a,uint32(b)+108)
ux= *_i32(a,uint32(b)+96)
if uint32(ux)<=uint32(k6){dz=k6
l6=d
l7=c
l8=g
l9=f
goto aH
}
k7=k6
uy=d
uz=c
uA=g
uB=f
k8=ux
goto aO
G:up=31
uq=en&up
*_i32(a,uint32(b)+100)=uq+257
ur=int32(uint32(en)>>5)&up
*_i32(a,uint32(b)+104)=ur+1
us=int32(uint32(en)>>10)&15+4
*_i32(a,uint32(b)+96)=us
ut=14
uu=k5-ut
uv=int32(uint32(en)>>(uint(ut)%32))
if base.B2i32(uint32(ur)<30)&base.B2i32(uint32(uq)<=29)==0{goto eG
}
*_i32(a,uint32(b)+4)=16197
uw=0
*_i32(a,uint32(b)+108)=uw
k7=uw
uy=uu
uz=ho
uA=uv
uB=hp
k8=us
goto aO
eH:if sM==0{goto eI
}
uo=2
PZ=int32(*_u8(a,uint32(c)+1))
k5=d|16
ho=c+uo
en=int32(int64(PZ<<(uint(ke)%32))+int64(kf))
hp=f-uo
goto G
ac:k3= *_i32(a,uint32(b)+68)
if k3!=0{goto eJ
}
un=16191
*_i32(a,uint32(b)+4)=un
o=un
q=hm
r=fK
s=hn
t=em
F=o
d=q
c=r
g=s
f=t
goto a
ab: *_i32(a,uint32(b)+4)=16195
hm=uj
fK=uk
hn=ul
em=um
goto ac
bK:kW=int32(uint32(g)>>(uint(d&7)%32))
el=d& -8
if 31<uint32(d){dt=c
du=kW
dv=f
fJ=el
goto v
}
if f==0{goto eK
}
kX=el+8
t8=1
t9=c+t8
ua=f-t8
PS=int32(*_u8(a,uint32(c)))
kY=int32(int64(PS<<(uint(el)%32))+int64(kW))
if 23<uint32(d){goto eL
}
if ua==0{goto eM
}
kZ=el+16
ub=2
uc=c+ub
ud=f-ub
PT=int32(*_u8(a,uint32(c)+1))
k0=int32(int64(PT<<(uint(kX)%32))+int64(kY))
if 15<uint32(d){goto eN
}
if ud==0{goto eO
}
k1=el+24
ue=3
uf=c+ue
ug=f-ue
PU=int32(*_u8(a,uint32(c)+2))
k2=int32(int64(PU<<(uint(kZ)%32))+int64(k0))
if 7<uint32(d){goto eP
}
if ug==0{goto eQ
}
uh=4
PV=int32(*_u8(a,uint32(c)+3))
dt=c+uh
du=int32(int64(PV<<(uint(k1)%32))+int64(k2))
dv=f-uh
fJ=32
v:ui=du&65535
if ui!=int32(uint32(du^-1)>>16){goto eR
}
*_i32(a,uint32(b)+4)=16194
*_i32(a,uint32(b)+68)=ui
hl=0
if k!=6{uj=hl
uk=dt
ul=hl
um=dv
goto ab
}
x=e
G=k
C=l
K=hl
y=b
L=dt
N=hl
D=dv
H=j
A=i
B=n
I=h
J=p
goto b
aa:PP= *_i32(a,uint32(b)+8)
if PP!=0{goto em
}
if 2<uint32(cO){goto eS
}
if fH==0{S=e
T=k
U=cO
V=b
W=ek
X=fG
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
t5=1
PQ=int32(*_u8(a,uint32(ek)))
kR=ek+t5
fI=int32(int64(PQ<<(uint(cO)%32))+int64(fG))
kS=fH-t5
kT=cO|8
eT:kU=1
*_i32(a,uint32(b)+8)=fI&kU
switch int32(uint32(fI)>>(uint(kU)%32))&3-kU{case 0:goto eU
case 1:goto eV
case 2:goto eW
default:kV=16193
}
aP: *_i32(a,uint32(b)+4)=kV
eX:t7=3
PR= *_i32(a,uint32(b)+4)
o=PR
q=kT-t7
r=kR
s=int32(uint32(fI)>>(uint(t7)%32))
t=kS
F=o
d=q
c=r
g=s
f=t
goto a
Z:if 2<=uint32(a5){cO=kN
ek=kO
fG=kP
fH=kQ
goto aa
}
x=e
G=k
C=l
K=kN
y=b
L=kO
N=kP
D=kQ
H=j
A=i
B=n
I=h
J=p
goto b
Y:PO= *_i32(a,uint32(b)+16)
if PO==0{goto eY
}
t4=1
*_i32(a,uint32(e)+48)=t4
*_i32(a,uint32(b)+28)=t4
*_i32(a,uint32(b)+4)=16191
kN=kJ
kO=kK
kP=kL
kQ=kM
goto Z
q: *_i32(a,uint32(b)+4)=16190
t1=8
t2=int32(uint32((ds^base.I32_rotr(ds,int32(16)))&-16711936)>>(uint(t1)%32))^base.I32_rotr(ds,t1)
*_i32(a,uint32(e)+48)=t2
*_i32(a,uint32(b)+28)=t2
t3=0
kJ=t3
kK=fE
kL=t3
kM=fF
goto Y
eZ:tR=d+8
if sP==0{goto e0
}
tS=2
tT=c+tS
tU=f-tS
PL=int32(*_u8(a,uint32(c)+1))
kH=int32(int64(PL<<(uint(tR)%32))+int64(kg))
if 15<uint32(d){goto e1
}
tV=d+16
if tU==0{goto e2
}
tW=3
tX=c+tW
tY=f-tW
PM=int32(*_u8(a,uint32(c)+2))
kI=int32(int64(PM<<(uint(tV)%32))+int64(kH))
if 7<uint32(d){goto e3
}
tZ=d+24
if tY==0{goto e4
}
t0=4
PN=int32(*_u8(a,uint32(c)+3))
fE=c+t0
ds=int32(int64(PN<<(uint(tZ)%32))+int64(kI))
fF=f-t0
goto q
H: *_i32(a,uint32(b)+68)=fD
tM= *_i32(a,uint32(b)+36)
if tM!=0{goto e5
}
e6:tN=0
if kD&512==tN{goto aQ
}
PF=int32(*_u8(a,uint32(b)+12))
if PF&4==0{goto aQ
}
*_u16(a,uint32(h)+12)=uint16(fD)
PG= *_i32(a,uint32(b)+28)
kG=h+12
if kG==0{goto e7
}
tO=PG^ -1
PH=int32(*_u8(a,uint32(kG)))
PI= *_i32(a,uint32((PH^tO)&255<<2)+uint32(_consts[60]))
tP=PI^int32(uint32(tO)>>8)
PJ=int32(*_u8(a,uint32(kG)+1))
PK= *_i32(a,uint32((PJ^tP)&255<<2)+uint32(_consts[60]))
tQ=PK^int32(uint32(tP)>>8)^ -1
e8: *_i32(a,uint32(b)+28)=tQ
aQ:If=tN
Ig=kE
Ih=0
Ii=kF
goto ar
aR:if hk==0{goto e9
}
tH=1
tI=ej+tH
tJ=hk-tH
PD=int32(*_u8(a,uint32(ej)))
kC=int32(int64(PD<<(uint(fC)%32))+int64(kA))
if 7<uint32(fC){goto fa
}
tK=fC+8
if tJ==0{goto fb
}
tL=2
PE=int32(*_u8(a,uint32(ej)+1))
kD=kB
kE=ej+tL
fD=int32(int64(PE<<(uint(tK)%32))+int64(kC))
kF=hk-tL
goto H
bI:kz= *_i32(a,uint32(b)+20)
if kz&1024==0{goto fc
}
if 15<uint32(d){kD=kz
kE=c
fD=g
kF=f
goto H
}
kA=g
kB=kz
fC=d
ej=c
hk=f
goto aR
I:kx= *_i32(a,uint32(b)+36)
if kx!=0{goto fd
}
fe:Pw=int32(*_u8(a,uint32(b)+21))
if Pw&2==0{goto aS
}
Px=int32(*_u8(a,uint32(b)+12))
if Px&4==0{goto aS
}
*_u16(a,uint32(h)+12)=uint16(fB)
Py= *_i32(a,uint32(b)+28)
ky=h+12
if ky==0{goto ff
}
tD=Py^ -1
Pz=int32(*_u8(a,uint32(ky)))
PA= *_i32(a,uint32((Pz^tD)&255<<2)+uint32(_consts[60]))
tE=PA^int32(uint32(tD)>>8)
PB=int32(*_u8(a,uint32(ky)+1))
PC= *_i32(a,uint32((PB^tE)&255<<2)+uint32(_consts[60]))
tF=PC^int32(uint32(tE)>>8)^ -1
fg: *_i32(a,uint32(b)+28)=tF
aS: *_i32(a,uint32(b)+4)=16184
hj=0
tG= *_i32(a,uint32(b)+20)
if tG&1024!=0{kA=hj
kB=tG
fC=hj
ej=hh
hk=hi
goto aR
}
Ia=hj
Ib=hh
Ic=hj
Id=hi
goto as
aT:if hg==0{S=e
T=k
U=fA
V=b
W=ei
X=kv
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
ty=1
tz=ei+ty
tA=hg-ty
Pu=int32(*_u8(a,uint32(ei)))
kw=int32(int64(Pu<<(uint(fA)%32))+int64(kv))
if 7<uint32(fA){goto fh
}
tB=fA+8
if tA==0{goto fi
}
tC=2
Pv=int32(*_u8(a,uint32(ei)+1))
hh=ei+tC
fB=int32(int64(Pv<<(uint(tB)%32))+int64(kw))
hi=hg-tC
goto I
bH:if 15<uint32(d){hh=c
fB=g
hi=f
goto I
}
fA=d
ei=c
kv=g
hg=f
goto aT
r:tr= *_i32(a,uint32(b)+36)
if tr!=0{goto fj
}
fk:Pj=int32(*_u8(a,uint32(b)+21))
if Pj&2==0{goto aU
}
Pk=int32(*_u8(a,uint32(b)+12))
if Pk&4==0{goto aU
}
*_i32(a,uint32(h)+12)=eh
Pl= *_i32(a,uint32(b)+28)
fz=h+12
if fz==0{goto fl
}
ts=Pl^ -1
Pm=int32(*_u8(a,uint32(fz)))
Pn= *_i32(a,uint32((Pm^ts)&255<<2)+uint32(_consts[60]))
tt=Pn^int32(uint32(ts)>>8)
Po=int32(*_u8(a,uint32(fz)+1))
Pp= *_i32(a,uint32((Po^tt)&255<<2)+uint32(_consts[60]))
tu=Pp^int32(uint32(tt)>>8)
Pq=int32(*_u8(a,uint32(fz)+2))
Pr= *_i32(a,uint32((Pq^tu)&255<<2)+uint32(_consts[60]))
tv=Pr^int32(uint32(tu)>>8)
Ps=int32(*_u8(a,uint32(fz)+3))
Pt= *_i32(a,uint32((Ps^tv)&255<<2)+uint32(_consts[60]))
tw=Pt^int32(uint32(tv)>>8)^ -1
fm: *_i32(a,uint32(b)+28)=tw
aU: *_i32(a,uint32(b)+4)=16183
tx=0
fA=tx
ei=fx
kv=tx
hg=fy
goto aT
aV:if eg==0{S=e
T=k
U=ci
V=b
W=bP
X=kr
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
te=1
tf=bP+te
tg=eg-te
Pf=int32(*_u8(a,uint32(bP)))
ks=int32(int64(Pf<<(uint(ci)%32))+int64(kr))
if 23<uint32(ci){goto fn
}
th=ci+8
if tg==0{goto fo
}
ti=2
tj=bP+ti
tk=eg-ti
Pg=int32(*_u8(a,uint32(bP)+1))
kt=int32(int64(Pg<<(uint(th)%32))+int64(ks))
if 15<uint32(ci){goto fp
}
tl=ci+16
if tk==0{goto fq
}
tm=3
tn=bP+tm
to=eg-tm
Ph=int32(*_u8(a,uint32(bP)+2))
ku=int32(int64(Ph<<(uint(tl)%32))+int64(kt))
if 7<uint32(ci){goto fr
}
tp=ci+24
if to==0{goto fs
}
tq=4
Pi=int32(*_u8(a,uint32(bP)+3))
fx=bP+tq
eh=int32(int64(Pi<<(uint(tp)%32))+int64(ku))
fy=eg-tq
goto r
bG:if 31<uint32(d){fx=c
eh=g
fy=f
goto r
}
ci=d
bP=c
kr=g
eg=f
goto aV
J: *_i32(a,uint32(b)+20)=bO
if bO&255!=8{goto ft
}
if bO&57344!=0{goto fu
}
s8= *_i32(a,uint32(b)+36)
if s8!=0{goto fv
}
fw:if bO&512==0{goto aW
}
O8=int32(*_u8(a,uint32(b)+12))
if O8&4==0{goto aW
}
s9=8
*_u8(a,uint32(h)+12)=uint8(s9)
O9=int32(uint32(bO)>>(uint(s9)%32))
*_u8(a,uint32(h)+13)=uint8(O9)
Pa= *_i32(a,uint32(b)+28)
kq=h+12
if kq==0{goto fx
}
ta=Pa^ -1
Pb=int32(*_u8(a,uint32(kq)))
Pc= *_i32(a,uint32((Pb^ta)&255<<2)+uint32(_consts[60]))
tb=Pc^int32(uint32(ta)>>8)
Pd=int32(*_u8(a,uint32(kq)+1))
Pe= *_i32(a,uint32((Pd^tb)&255<<2)+uint32(_consts[60]))
tc=Pe^int32(uint32(tb)>>8)^ -1
fy: *_i32(a,uint32(b)+28)=tc
aW: *_i32(a,uint32(b)+4)=16182
td=0
ci=td
bP=fv
kr=td
eg=fw
goto aV
fz:if sS==0{goto fA
}
s7=2
O5=int32(*_u8(a,uint32(c)+1))
hf=d|16
fv=c+s7
bO=int32(int64(O5<<(uint(kh)%32))+int64(ki))
fw=f-s7
goto J
bE:kj= *_i32(a,uint32(b)+12)
if kj==0{goto en
}
if 16<=uint32(d){fu=d
dq=c
bN=g
dr=f
goto aX
}
if f==0{S=e
T=k
U=d
V=b
W=c
X=g
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
kk=d+8
sT=1
sU=c+sT
sV=f-sT
OT=int32(*_u8(a,uint32(c)))
kl=int32(int64(OT<<(uint(d)%32))+int64(g))
if 7<uint32(d){goto fB
}
if sV==0{goto fC
}
sW=2
OU=int32(*_u8(a,uint32(c)+1))
fu=d|16
dq=c+sW
bN=int32(int64(OU<<(uint(kk)%32))+int64(kl))
dr=f-sW
aX:if kj&2==0{goto aY
}
if bN!=35615{goto aY
}
OV= *_i32(a,uint32(b)+40)
if OV==0{goto fD
}
fE: *_i32(a,uint32(b)+28)=0
OW=35615
*_u16(a,uint32(h)+12)=uint16(OW)
km=h+12
if km==0{goto fF
}
OX=int32(*_u8(a,uint32(km)))
OY= *_i32(a,uint32((OX^-1)&255<<2)+uint32(_consts[60]))
sX=OY^16777215
OZ=int32(*_u8(a,uint32(km)+1))
O0= *_i32(a,uint32((OZ^sX)&255<<2)+uint32(_consts[60]))
sY=O0^int32(uint32(sX)>>8)^ -1
fG:sZ=16181
*_i32(a,uint32(b)+4)=sZ
*_i32(a,uint32(b)+28)=sY
o=sZ
q=0
r=dq
s=0
t=dr
F=o
d=q
c=r
g=s
f=t
goto a
bF:if 16<=uint32(d){hf=d
fv=c
bO=g
fw=f
goto J
}
if f==0{S=e
T=k
U=d
V=b
W=c
X=g
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
kh=d+8
sQ=1
sR=c+sQ
sS=f-sQ
OS=int32(*_u8(a,uint32(c)))
ki=int32(int64(OS<<(uint(d)%32))+int64(g))
if uint32(d)<=7{goto fz
}
hf=kh
fv=sR
bO=ki
fw=sS
goto J
bJ:if 32<=uint32(d){fE=c
ds=g
fF=f
goto q
}
if f==0{S=e
T=k
U=d
V=b
W=c
X=g
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
sN=1
sO=c+sN
sP=f-sN
OR=int32(*_u8(a,uint32(c)))
kg=int32(int64(OR<<(uint(d)%32))+int64(g))
if uint32(d)<=23{goto eZ
}
fE=sO
ds=kg
fF=sP
goto q
bL:if 14<=uint32(d){k5=d
ho=c
en=g
hp=f
goto G
}
if f==0{S=e
T=k
U=d
V=b
W=c
X=g
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
ke=d+8
sK=1
sL=c+sK
sM=f-sK
OQ=int32(*_u8(a,uint32(c)))
kf=int32(int64(OQ<<(uint(d)%32))+int64(g))
if uint32(d)<=5{goto eH
}
k5=ke
ho=sL
en=kf
hp=sM
goto G
bS:OP= *_i32(a,uint32(b)+12)
rJ=OP
by=d
bD=c
fi=g
cL=f
ec=n
goto am
bN:OO= *_i32(a,uint32(b)+108)
mI=d
mJ=c
mK=g
mL=f
mM=OO
eD=l
goto aG
bO:ON= *_i32(a,uint32(b)+76)
pm=e
pn=k
e1=d
b5=b
gt=c
gu=g
dW=f
c6=ON
po=j
pp=l
pq=i
pr=n
Ge=a4
ps=h
Gf=E
Gg=al
Gh=O
Gi=z
Gj=am
pt=p
Gk=a5
Gl=aH
Gm=a6
goto aC
bP:OM= *_i32(a,uint32(b)+76)
pS=e
pT=k
e6=d
c7=b
gF=c
gG=g
dY=f
c8=OM
pU=j
pV=l
pW=i
pX=n
G8=a4
pY=h
G9=E
Ha=al
Hb=O
Hc=z
Hd=am
pZ=p
He=a5
Hf=aH
Hg=a6
goto aB
fB:fu=kk
dq=sU
bN=kl
dr=sV
goto aX
fC:x=e
G=k
C=l
K=kk
y=b
L=sU
N=kl
D=0
H=j
A=i
B=n
I=h
J=p
goto b
aY:s0= *_i32(a,uint32(b)+36)
if s0!=0{goto fH
}
fI:if kj&1!=0{goto fJ
}
fK: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8810599
O2= *_i32(a,uint32(b)+4)
o=O2
q=fu
r=dq
s=bN
t=dr
F=o
d=q
c=r
g=s
f=t
goto a
fD: *_i32(a,uint32(b)+40)=15
goto fE
fF:sY=0
goto fG
fH: *_i32(a,uint32(s0)+48)= -1
goto fI
fL:if bN&15!=8{goto fM
}
s2=int32(uint32(bN)>>4)
kn=s2&15
ko=kn+8
s3= *_i32(a,uint32(b)+40)
if s3!=0{goto fN
}
*_i32(a,uint32(b)+40)=ko
s4=ko
fO:if base.B2i32(uint32(kn)<=7)&base.B2i32(uint32(ko)<=uint32(s4))==0{goto fP
}
s5=0
*_i32(a,uint32(b)+20)=s5
*_i32(a,uint32(b)+24)=int32(256)<<(uint(kn)%32)
s6=1
*_i32(a,uint32(e)+48)=s6
*_i32(a,uint32(b)+28)=s6
if bN&8192!=0{goto fQ
}
kp=16191
fR: *_i32(a,uint32(b)+4)=kp
o=kp
q=s5
r=dq
s=0
t=dr
F=o
d=q
c=r
g=s
f=t
goto a
fJ:s1=8
O1=base.I32_rem_u_s(bN<<(uint(s1)%32)&65280+int32(uint32(bN)>>(uint(s1)%32)),int32(31))
if O1==0{goto fL
}
goto fK
fM: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=9001168
O3= *_i32(a,uint32(b)+4)
o=O3
q=fu
r=dq
s=bN
t=dr
F=o
d=q
c=r
g=s
f=t
goto a
fN:s4=s3
goto fO
fP: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8870953
O4= *_i32(a,uint32(b)+4)
o=O4
q=fu-4
r=dq
s=s2
t=dr
F=o
d=q
c=r
g=s
f=t
goto a
fQ:kp=16189
goto fR
fA:x=e
G=k
C=l
K=kh
y=b
L=sR
N=ki
D=0
H=j
A=i
B=n
I=h
J=p
goto b
ft: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=9001168
O6= *_i32(a,uint32(b)+4)
o=O6
q=hf
r=fv
s=bO
t=fw
F=o
d=q
c=r
g=s
f=t
goto a
fu: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8509818
O7= *_i32(a,uint32(b)+4)
o=O7
q=hf
r=fv
s=bO
t=fw
F=o
d=q
c=r
g=s
f=t
goto a
fv: *_i32(a,uint32(s8))=int32(uint32(bO)>>8)&1
goto fw
fx:tc=0
goto fy
fn:fx=tf
eh=ks
fy=tg
goto r
fo:x=e
G=k
C=l
K=th
y=b
L=tf
N=ks
D=0
H=j
A=i
B=n
I=h
J=p
goto b
fp:fx=tj
eh=kt
fy=tk
goto r
fq:x=e
G=k
C=l
K=tl
y=b
L=tj
N=kt
D=0
H=j
A=i
B=n
I=h
J=p
goto b
fr:fx=tn
eh=ku
fy=to
goto r
fs:S=e
T=k
U=tp
V=b
W=tn
X=ku
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
fj: *_i32(a,uint32(tr)+4)=eh
goto fk
fl:tw=0
goto fm
fh:hh=tz
fB=kw
hi=tA
goto I
fi:S=e
T=k
U=tB
V=b
W=tz
X=kw
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
fd: *_i32(a,uint32(kx)+12)=int32(uint32(fB)>>8)
*_i32(a,uint32(kx)+8)=fB&255
goto fe
ff:tF=0
goto fg
fc:Ia=d
Ib=c
Ic=g
Id=f
goto as
e9:x=e
G=k
C=l
K=fC
y=b
L=ej
N=kA
D=0
H=j
A=i
B=n
I=h
J=p
goto b
fa:kD=kB
kE=tI
fD=kC
kF=tJ
goto H
fb:S=e
T=k
U=tK
V=b
W=tI
X=kC
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
e5: *_i32(a,uint32(tM)+20)=fD
goto e6
e7:tQ=0
goto e8
e0:x=e
G=k
C=l
K=tR
y=b
L=sO
N=kg
D=0
H=j
A=i
B=n
I=h
J=p
goto b
e1:fE=tT
ds=kH
fF=tU
goto q
e2:x=e
G=k
C=l
K=tV
y=b
L=tT
N=kH
D=0
H=j
A=i
B=n
I=h
J=p
goto b
e3:fE=tX
ds=kI
fF=tY
goto q
e4:S=e
T=k
U=tZ
V=b
W=tX
X=kI
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
eY: *_i32(a,uint32(e)+16)=i
*_i32(a,uint32(e)+12)=j
*_i32(a,uint32(e)+4)=kM
*_i32(a,uint32(e))=kK
*_i32(a,uint32(b)+64)=kJ
*_i32(a,uint32(b)+60)=kL
bJ=2
bK=h
goto j
eS:kR=ek
fI=fG
kS=fH
kT=cO
goto eT
eW: *_i32(a,uint32(e)+24)=8920050
kV=16209
goto aP
eV:kV=16196
goto aP
eU: *_i64(a,uint32(b)+88)=21474836489
*_i32(a,uint32(b)+80)=24045440
*_i32(a,uint32(b)+84)=24047488
*_i32(a,uint32(b)+4)=16199
if k!=6{goto eX
}
t6=3
x=e
G=k
C=l
K=kT-t6
y=b
L=kR
N=int32(uint32(fI)>>(uint(t6)%32))
D=kS
H=j
A=i
B=n
I=h
J=p
goto b
eK:x=e
G=k
C=l
K=el
y=b
L=c
N=kW
D=0
H=j
A=i
B=n
I=h
J=p
goto b
eL:dt=t9
du=kY
dv=ua
fJ=kX
goto v
eM:x=e
G=k
C=l
K=kX
y=b
L=t9
N=kY
D=0
H=j
A=i
B=n
I=h
J=p
goto b
eN:dt=uc
du=k0
dv=ud
fJ=kZ
goto v
eO:x=e
G=k
C=l
K=kZ
y=b
L=uc
N=k0
D=0
H=j
A=i
B=n
I=h
J=p
goto b
eP:dt=uf
du=k2
dv=ug
fJ=k1
goto v
eQ:x=e
G=k
C=l
K=k1
y=b
L=uf
N=k2
D=0
H=j
A=i
B=n
I=h
J=p
goto b
eR: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8574684
PW= *_i32(a,uint32(b)+4)
o=PW
q=fJ
r=dt
s=du
t=dv
F=o
d=q
c=r
g=s
f=t
goto a
eJ:if uint32(k3)<uint32(em){goto fS
}
k4=em
fT:if uint32(k4)<uint32(i){goto fU
}
cj=i
fV:if cj==0{goto fW
}
if cj!=0{goto fX
}
fY:PX= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+68)=PX-cj
PY= *_i32(a,uint32(b)+4)
o=PY
q=hm
r=cj+fK
s=hn
t=em-cj
ai=cj+j
aj=i-cj
F=o
d=q
c=r
g=s
f=t
j=ai
i=aj
goto a
fS:k4=k3
goto fT
fU:cj=k4
goto fV
fW:x=e
G=k
C=l
K=hm
y=b
L=fK
N=hn
D=em
H=j
A=i
B=n
I=h
J=p
goto b
fX:base.MemoryCopy(m,j,fK,cj)
goto fY
eI:x=e
G=k
C=l
K=ke
y=b
L=sL
N=kf
D=0
H=j
A=i
B=n
I=h
J=p
goto b
eG: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8570842
P0= *_i32(a,uint32(b)+4)
o=P0
q=uu
r=ho
s=uv
t=hp
F=o
d=q
c=r
g=s
f=t
goto a
eE:la=fL
lb=hq
lc=hr
uE=eo
goto eF
eo:xz=0
xA=d
xB=c
xC=g
xD=f
xE=n
goto aK
ep:fM=d
ck=g
ep=f
eq=c
goto u
eq:fM=le
ck=lf
ep=uN
eq=uM
goto u
er:x=e
G=k
C=l
K=le
y=b
L=uM
N=lf
D=0
H=j
A=i
B=n
I=h
J=p
goto b
es:fM=lg
ck=lh
ep=uQ
eq=uP
goto u
et:x=e
G=k
C=l
K=lg
y=b
L=uP
N=lh
D=0
H=j
A=i
B=n
I=h
J=p
goto b
eu:fM=li
ck=lj
ep=uT
eq=uS
goto u
ev:x=e
G=k
C=l
K=li
y=b
L=uS
N=lj
D=0
H=j
A=i
B=n
I=h
J=p
goto b
ew:cl=0
if aI==cl{goto fZ
}
ht=ll^ -1
if 23<=uint32(an){goto f0
}
lr=aI
hz=an
ls=ht
f1:if 8<=uint32(hz){goto f2
}
cQ=lr
cR=hz
hA=ls
f3:if cR==0{cS=hA
goto k
}
Ro=int32(*_u8(a,uint32(cQ)))
Rp= *_i32(a,uint32((Ro^hA)&255<<2)+uint32(_consts[60]))
lv=Rp^int32(uint32(hA)>>8)
if cR==1{cS=lv
goto k
}
Rq=int32(*_u8(a,uint32(cQ)+1))
vS=2
Rr= *_i32(a,uint32((Rq^lv)&255<<(uint(vS)%32))+uint32(_consts[60]))
lw=Rr^int32(uint32(lv)>>8)
if cR==vS{cS=lw
goto k
}
Rs=int32(*_u8(a,uint32(cQ)+2))
Rt= *_i32(a,uint32((Rs^lw)&255<<2)+uint32(_consts[60]))
lx=Rt^int32(uint32(lw)>>8)
if cR==3{cS=lx
goto k
}
Ru=int32(*_u8(a,uint32(cQ)+3))
Rv= *_i32(a,uint32((Ru^lx)&255<<2)+uint32(_consts[60]))
ly=Rv^int32(uint32(lx)>>8)
if cR==4{cS=ly
goto k
}
Rw=int32(*_u8(a,uint32(cQ)+4))
Rx= *_i32(a,uint32((Rw^ly)&255<<2)+uint32(_consts[60]))
lz=Rx^int32(uint32(ly)>>8)
if cR==5{cS=lz
goto k
}
Ry=int32(*_u8(a,uint32(cQ)+5))
Rz= *_i32(a,uint32((Ry^lz)&255<<2)+uint32(_consts[60]))
lA=Rz^int32(uint32(lz)>>8)
if cR==6{cS=lA
goto k
}
RA=int32(*_u8(a,uint32(cQ)+6))
RB= *_i32(a,uint32((RA^lA)&255<<2)+uint32(_consts[60]))
cS=RB^int32(uint32(lA)>>8)
k:vT=cS^ -1
f4:l3=vT
goto eA
fZ:vT=0
goto f4
f0:if aI&3==0{dw=aI
er=an
es=ht
goto w
}
Qc=int32(*_u8(a,uint32(aI)))
Qd= *_i32(a,uint32((Qc^ht)&255<<2)+uint32(_consts[60]))
lm=Qd^int32(uint32(ht)>>8)
uV=1
uW=aI+uV
uX=an-uV
if uX==0{goto aZ
}
if uW&3==0{goto aZ
}
Qe=int32(*_u8(a,uint32(aI)+1))
ln=2
Qf= *_i32(a,uint32((Qe^lm)&255<<(uint(ln)%32))+uint32(_consts[60]))
lo=Qf^int32(uint32(lm)>>8)
uY=aI+ln
uZ=an-ln
if uZ==0{goto a0
}
if uY&3==0{goto a0
}
Qg=int32(*_u8(a,uint32(aI)+2))
Qh= *_i32(a,uint32((Qg^lo)&255<<2)+uint32(_consts[60]))
lp=Qh^int32(uint32(lo)>>8)
u0=3
u1=aI+u0
u2=an-u0
if u2==0{goto a1
}
if u1&3==0{goto a1
}
Qi=int32(*_u8(a,uint32(aI)+3))
Qj= *_i32(a,uint32((Qi^lp)&255<<2)+uint32(_consts[60]))
u3=4
dw=aI+u3
er=an-u3
es=Qj^int32(uint32(lp)>>8)
w:lq=base.I32_div_u_s(er,int32(20))
u4=lq-1
if u4==0{goto f5
}
u5=es
dx=dw
u6=cl
u7=cl
u8=cl
u9=cl
va=u4
f6:Qk= *_i32(a,uint32(dx))
hu=Qk^u5
fN=22
bc=1020
Ql= *_i32(a,uint32(int32(uint32(hu)>>(uint(fN)%32))&bc)+uint32(_consts[61]))
fO=14
Qm= *_i32(a,uint32(int32(uint32(hu)>>(uint(fO)%32))&bc)+uint32(_consts[62]))
fP=6
Qn= *_i32(a,uint32(int32(uint32(hu)>>(uint(fP)%32))&bc)+uint32(_consts[63]))
fQ=255
fR=2
Qo= *_i32(a,uint32(hu&fQ<<(uint(fR)%32))+uint32(_consts[64]))
vb=Ql^(Qm^(Qn^Qo))
Qp= *_i32(a,uint32(dx+16))
hv=Qp^u9
Qq= *_i32(a,uint32(int32(uint32(hv)>>(uint(fN)%32))&bc)+uint32(_consts[61]))
Qr= *_i32(a,uint32(int32(uint32(hv)>>(uint(fO)%32))&bc)+uint32(_consts[62]))
Qs= *_i32(a,uint32(int32(uint32(hv)>>(uint(fP)%32))&bc)+uint32(_consts[63]))
Qt= *_i32(a,uint32(hv&fQ<<(uint(fR)%32))+uint32(_consts[64]))
vc=Qq^(Qr^(Qs^Qt))
Qu= *_i32(a,uint32(dx+12))
hw=Qu^u8
Qv= *_i32(a,uint32(int32(uint32(hw)>>(uint(fN)%32))&bc)+uint32(_consts[61]))
Qw= *_i32(a,uint32(int32(uint32(hw)>>(uint(fO)%32))&bc)+uint32(_consts[62]))
Qx= *_i32(a,uint32(int32(uint32(hw)>>(uint(fP)%32))&bc)+uint32(_consts[63]))
Qy= *_i32(a,uint32(hw&fQ<<(uint(fR)%32))+uint32(_consts[64]))
vd=Qv^(Qw^(Qx^Qy))
Qz= *_i32(a,uint32(dx+8))
hx=Qz^u6
QA= *_i32(a,uint32(int32(uint32(hx)>>(uint(fN)%32))&bc)+uint32(_consts[61]))
QB= *_i32(a,uint32(int32(uint32(hx)>>(uint(fO)%32))&bc)+uint32(_consts[62]))
QC= *_i32(a,uint32(int32(uint32(hx)>>(uint(fP)%32))&bc)+uint32(_consts[63]))
QD= *_i32(a,uint32(hx&fQ<<(uint(fR)%32))+uint32(_consts[64]))
ve=QA^(QB^(QC^QD))
QE= *_i32(a,uint32(dx+4))
hy=QE^u7
QF= *_i32(a,uint32(int32(uint32(hy)>>(uint(fN)%32))&bc)+uint32(_consts[61]))
QG= *_i32(a,uint32(int32(uint32(hy)>>(uint(fO)%32))&bc)+uint32(_consts[62]))
QH= *_i32(a,uint32(int32(uint32(hy)>>(uint(fP)%32))&bc)+uint32(_consts[63]))
QI= *_i32(a,uint32(hy&fQ<<(uint(fR)%32))+uint32(_consts[64]))
vf=QF^(QG^(QH^QI))
vg=va-1
if vg!=0{u5=vb
dx=dx+20
u6=ve
u7=vf
u8=vd
u9=vc
va=vg
goto f6
}
vh=20
dy=dw+lq*vh-vh
vi=vb
vj=ve
vk=vf
vl=vd
vm=vc
f7:QJ= *_i32(a,uint32(dy)+16)
QK= *_i32(a,uint32(dy)+12)
QL= *_i32(a,uint32(dy)+8)
QM= *_i32(a,uint32(dy)+4)
QN= *_i32(a,uint32(dy))
vn=QN^vi
ao=8
ap=255
aq=2
QO= *_i32(a,uint32(vn&ap<<(uint(aq)%32))+uint32(_consts[60]))
vo=int32(uint32(vn)>>(uint(ao)%32))^QO
QP= *_i32(a,uint32(vo&ap<<(uint(aq)%32))+uint32(_consts[60]))
vp=int32(uint32(vo)>>(uint(ao)%32))^QP
QQ= *_i32(a,uint32(vp&ap<<(uint(aq)%32))+uint32(_consts[60]))
vq=int32(uint32(vp)>>(uint(ao)%32))^QQ
QR= *_i32(a,uint32(vq&ap<<(uint(aq)%32))+uint32(_consts[60]))
vr=QM^(QR^vk)^int32(uint32(vq)>>(uint(ao)%32))
QS= *_i32(a,uint32(vr&ap<<(uint(aq)%32))+uint32(_consts[60]))
vs=int32(uint32(vr)>>(uint(ao)%32))^QS
QT= *_i32(a,uint32(vs&ap<<(uint(aq)%32))+uint32(_consts[60]))
vt=int32(uint32(vs)>>(uint(ao)%32))^QT
QU= *_i32(a,uint32(vt&ap<<(uint(aq)%32))+uint32(_consts[60]))
vu=int32(uint32(vt)>>(uint(ao)%32))^QU
QV= *_i32(a,uint32(vu&ap<<(uint(aq)%32))+uint32(_consts[60]))
vv=QL^(QV^vj)^int32(uint32(vu)>>(uint(ao)%32))
QW= *_i32(a,uint32(vv&ap<<(uint(aq)%32))+uint32(_consts[60]))
vw=int32(uint32(vv)>>(uint(ao)%32))^QW
QX= *_i32(a,uint32(vw&ap<<(uint(aq)%32))+uint32(_consts[60]))
vx=int32(uint32(vw)>>(uint(ao)%32))^QX
QY= *_i32(a,uint32(vx&ap<<(uint(aq)%32))+uint32(_consts[60]))
vy=int32(uint32(vx)>>(uint(ao)%32))^QY
QZ= *_i32(a,uint32(vy&ap<<(uint(aq)%32))+uint32(_consts[60]))
vz=QK^(QZ^vl)^int32(uint32(vy)>>(uint(ao)%32))
Q0= *_i32(a,uint32(vz&ap<<(uint(aq)%32))+uint32(_consts[60]))
vA=int32(uint32(vz)>>(uint(ao)%32))^Q0
Q1= *_i32(a,uint32(vA&ap<<(uint(aq)%32))+uint32(_consts[60]))
vB=int32(uint32(vA)>>(uint(ao)%32))^Q1
Q2= *_i32(a,uint32(vB&ap<<(uint(aq)%32))+uint32(_consts[60]))
vC=int32(uint32(vB)>>(uint(ao)%32))^Q2
Q3= *_i32(a,uint32(vC&ap<<(uint(aq)%32))+uint32(_consts[60]))
vD=QJ^(Q3^vm)^int32(uint32(vC)>>(uint(ao)%32))
Q4= *_i32(a,uint32(vD&ap<<(uint(aq)%32))+uint32(_consts[60]))
vE=int32(uint32(vD)>>(uint(ao)%32))^Q4
Q5= *_i32(a,uint32(vE&ap<<(uint(aq)%32))+uint32(_consts[60]))
vF=int32(uint32(vE)>>(uint(ao)%32))^Q5
Q6= *_i32(a,uint32(vF&ap<<(uint(aq)%32))+uint32(_consts[60]))
vG=int32(uint32(vF)>>(uint(ao)%32))^Q6
Q7= *_i32(a,uint32(vG&ap<<(uint(aq)%32))+uint32(_consts[60]))
lr=dy+20
hz=er+lq*-20
ls=int32(uint32(vG)>>(uint(ao)%32))^Q7
goto f1
aZ:dw=uW
er=uX
es=lm
goto w
a0:dw=uY
er=uZ
es=lo
goto w
a1:dw=u1
er=u2
es=lp
goto w
f5:dy=dw
vi=es
vj=cl
vk=cl
vl=cl
vm=cl
goto f7
f2:bQ=lr
vH=hz
lt=ls
f8:Q8=int32(*_u8(a,uint32(bQ)))
cP=255
cm=2
Q9= *_i32(a,uint32((Q8^lt)&cP<<(uint(cm)%32))+uint32(_consts[60]))
bR=8
vI=Q9^int32(uint32(lt)>>(uint(bR)%32))
Ra=int32(*_u8(a,uint32(bQ+1)))
Rb= *_i32(a,uint32((Ra^vI)&cP<<(uint(cm)%32))+uint32(_consts[60]))
vJ=int32(uint32(vI)>>(uint(bR)%32))^Rb
Rc=int32(*_u8(a,uint32(bQ+cm)))
Rd= *_i32(a,uint32((Rc^vJ)&cP<<(uint(cm)%32))+uint32(_consts[60]))
vK=int32(uint32(vJ)>>(uint(bR)%32))^Rd
Re=int32(*_u8(a,uint32(bQ+3)))
Rf= *_i32(a,uint32((Re^vK)&cP<<(uint(cm)%32))+uint32(_consts[60]))
vL=int32(uint32(vK)>>(uint(bR)%32))^Rf
Rg=int32(*_u8(a,uint32(bQ+4)))
Rh= *_i32(a,uint32((Rg^vL)&cP<<(uint(cm)%32))+uint32(_consts[60]))
vM=int32(uint32(vL)>>(uint(bR)%32))^Rh
Ri=int32(*_u8(a,uint32(bQ+5)))
Rj= *_i32(a,uint32((Ri^vM)&cP<<(uint(cm)%32))+uint32(_consts[60]))
vN=int32(uint32(vM)>>(uint(bR)%32))^Rj
Rk=int32(*_u8(a,uint32(bQ+6)))
Rl= *_i32(a,uint32((Rk^vN)&cP<<(uint(cm)%32))+uint32(_consts[60]))
vO=int32(uint32(vN)>>(uint(bR)%32))^Rl
vP=7
Rm=int32(*_u8(a,uint32(bQ+vP)))
Rn= *_i32(a,uint32((Rm^vO)&cP<<(uint(cm)%32))+uint32(_consts[60]))
vQ=int32(uint32(vO)>>(uint(bR)%32))^Rn
vR=bQ+bR
lu=vH-bR
if uint32(vP)<uint32(lu){bQ=vR
vH=lu
lt=vQ
goto f8
}
cQ=vR
cR=lu
hA=vQ
goto f3
ex:RC=int32(*_u8(a,uint32(aI)))
lB=et+RC
if 65520<uint32(lB){goto f9
}
lC=lB
ga:vU=lC+eu
vV=vU<<16
if 65520<uint32(vU){goto gb
}
vW=vV
gc:l2=vW|lC
goto aN
f9:lC=lB-65521
goto ga
gb:vW=vV+983040
goto gc
ey:if 16<=uint32(an){goto gd
}
if an==0{fT=et
lR=eu
goto a2
}
wL=an&3
if wL==0{goto ge
}
wM=an
lL=aI
wN=et
wO=eu
wP=wL
gf:lM=1
wQ=lL+lM
wR=wM-lM
R9=int32(*_u8(a,uint32(lL)))
lN=wN+R9
wS=lN+wO
wT=wP-lM
if wT!=0{wM=wR
lL=wQ
wN=lN
wO=wS
wP=wT
goto gf
}
wU=wR
wV=wQ
lO=lN
lP=wS
gg:if uint32(an)<4{fT=lO
lR=lP
goto a2
}
wW=wU
ew=wV
wX=lO
wY=lP
gh:Sa=int32(*_u8(a,uint32(ew)))
wZ=wX+Sa
Sb=int32(*_u8(a,uint32(ew+1)))
w0=wZ+Sb
Sc=int32(*_u8(a,uint32(ew+2)))
w1=w0+Sc
Sd=int32(*_u8(a,uint32(ew+3)))
lQ=w1+Sd
w2=lQ+(w1+(w0+(wY+wZ)))
w3=4
w4=wW-w3
if w4!=0{wW=w4
ew=ew+w3
wX=lQ
wY=w2
goto gh
}
fT=lQ
lR=w2
a2:w5=65521
Se=base.I32_rem_u_s(lR,w5)
if 65520<uint32(fT){goto gi
}
w6=fT
gj:l2=Se<<16|w6
goto aN
a3:xt=xs<<16|xr
goto ez
K:xq=65521
Sk=base.I32_rem_u_s(lZ,xq)
Sl=base.I32_rem_u_s(lY,xq)
xr=Sl
xs=Sk
goto a3
a4:if uint32(fS)<4{lY=lV
lZ=lW
goto K
}
xh=xf
ex=xg
xi=lV
xj=lW
gk:Sg=int32(*_u8(a,uint32(ex)))
xk=xi+Sg
Sh=int32(*_u8(a,uint32(ex+1)))
xl=xk+Sh
Si=int32(*_u8(a,uint32(ex+2)))
xm=xl+Si
Sj=int32(*_u8(a,uint32(ex+3)))
lX=xm+Sj
xn=lX+(xm+(xl+(xj+xk)))
xo=4
xp=xh-xo
if xp!=0{xh=xp
ex=ex+xo
xi=lX
xj=xn
goto gk
}
lY=lX
lZ=xn
goto K
gl:w7=fS
lS=lI
w8=lJ
w9=lK
xa=wK
gm:lT=1
xb=lS+lT
xc=w7-lT
Sf=int32(*_u8(a,uint32(lS)))
lU=w8+Sf
xd=lU+w9
xe=xa-lT
if xe!=0{w7=xc
lS=xb
w8=lU
w9=xd
xa=xe
goto gm
}
xf=xc
xg=xb
lV=lU
lW=xd
goto a4
gd:if 5552<=uint32(an){goto gn
}
wl=aI
wm=an
wn=et
wo=eu
gp:aJ=wl
wp=wm
wq=wn
wr=wo
gq:RT=int32(*_u8(a,uint32(aJ)))
ws=wq+RT
RU=int32(*_u8(a,uint32(aJ+1)))
wt=ws+RU
RV=int32(*_u8(a,uint32(aJ+2)))
wu=wt+RV
RW=int32(*_u8(a,uint32(aJ+3)))
wv=wu+RW
RX=int32(*_u8(a,uint32(aJ+4)))
ww=wv+RX
RY=int32(*_u8(a,uint32(aJ+5)))
wx=ww+RY
RZ=int32(*_u8(a,uint32(aJ+6)))
wy=wx+RZ
R0=int32(*_u8(a,uint32(aJ+7)))
wz=wy+R0
R1=int32(*_u8(a,uint32(aJ+8)))
wA=wz+R1
R2=int32(*_u8(a,uint32(aJ+9)))
wB=wA+R2
R3=int32(*_u8(a,uint32(aJ+10)))
wC=wB+R3
R4=int32(*_u8(a,uint32(aJ+11)))
wD=wC+R4
R5=int32(*_u8(a,uint32(aJ+12)))
wE=wD+R5
R6=int32(*_u8(a,uint32(aJ+13)))
wF=wE+R6
R7=int32(*_u8(a,uint32(aJ+14)))
wG=wF+R7
wH=15
R8=int32(*_u8(a,uint32(aJ+wH)))
hD=wG+R8
lH=ws+wr+wt+wu+wv+ww+wx+wy+wz+wA+wB+wC+wD+wE+wF+wG+hD
wI=16
wJ=aJ+wI
hE=wp-wI
if uint32(wH)<uint32(hE){aJ=wJ
wp=hE
wq=hD
wr=lH
goto gq
}
if hE==0{lY=hD
lZ=lH
goto K
}
lI=wJ
fS=hE
lJ=hD
lK=lH
gr:wK=fS&3
if wK!=0{goto gl
}
xf=fS
xg=lI
lV=lJ
lW=lK
goto a4
gn:lD=aI
vX=an
vY=et
vZ=eu
gs:v0=vY
v1=vZ
lE=0
gt:a7=lD+lE
RD=int32(*_u8(a,uint32(a7)))
v2=v0+RD
RE=int32(*_u8(a,uint32(a7+1)))
v3=v2+RE
RF=int32(*_u8(a,uint32(a7+2)))
v4=v3+RF
RG=int32(*_u8(a,uint32(a7+3)))
v5=v4+RG
RH=int32(*_u8(a,uint32(a7+4)))
v6=v5+RH
RI=int32(*_u8(a,uint32(a7+5)))
v7=v6+RI
RJ=int32(*_u8(a,uint32(a7+6)))
v8=v7+RJ
RK=int32(*_u8(a,uint32(a7+7)))
v9=v8+RK
RL=int32(*_u8(a,uint32(a7+8)))
wa=v9+RL
RM=int32(*_u8(a,uint32(a7+9)))
wb=wa+RM
RN=int32(*_u8(a,uint32(a7+10)))
wc=wb+RN
RO=int32(*_u8(a,uint32(a7+11)))
wd=wc+RO
RP=int32(*_u8(a,uint32(a7+12)))
we=wd+RP
RQ=int32(*_u8(a,uint32(a7+13)))
wf=we+RQ
RR=int32(*_u8(a,uint32(a7+14)))
wg=wf+RR
RS=int32(*_u8(a,uint32(a7+15)))
lF=wg+RS
wh=v2+v1+v3+v4+v5+v6+v7+v8+v9+wa+wb+wc+wd+we+wf+wg+lF
wi=lE+16
if wi!=5552{v0=lF
v1=wh
lE=wi
goto gt
}
wj=65521
hB=base.I32_rem_u_s(wh,wj)
hC=base.I32_rem_u_s(lF,wj)
wk=5552
lG=lD+wk
ev=vX-wk
if 5551<uint32(ev){lD=lG
vX=ev
vY=hC
vZ=hB
goto gs
}
if ev==0{xr=hC
xs=hB
goto a3
}
if uint32(ev)<16{lI=lG
fS=ev
lJ=hC
lK=hB
goto gr
}
wl=lG
wm=ev
wn=hC
wo=hB
goto gp
ge:wU=an
wV=aI
lO=et
lP=eu
goto gg
gi:w6=fT-w5
goto gj
eB:xw=ck
goto eC
dN:xF=3
xG=dz&xF
if xG!=xF{goto gu
}
mc=dz
gv:if uint32(dz)<=15{goto gw
}
gx: *_i32(a,uint32(b)+108)=19
goto dO
gu:ma=dz<<1+24045136
xH=0
gy:Sp=int32(*_u16(a,uint32(ma)))
xI=1
Sq=0
*_u16(a,uint32(E+Sp<<(uint(xI)%32)))=uint16(Sq)
mb=xH+xI
if xG^mb!=3{ma=ma+2
xH=mb
goto gy
}
mc=dz+mb
goto gv
gw:ey=mc<<1+24045136
xJ=mc-19
gz:Sr=int32(*_u16(a,uint32(ey)))
hF=1
hG=0
*_u16(a,uint32(E+Sr<<(uint(hF)%32)))=uint16(hG)
Ss=int32(*_u16(a,uint32(ey+2)))
*_u16(a,uint32(E+Ss<<(uint(hF)%32)))=uint16(hG)
xK=4
St=int32(*_u16(a,uint32(ey+xK)))
*_u16(a,uint32(E+St<<(uint(hF)%32)))=uint16(hG)
Su=int32(*_u16(a,uint32(ey+6)))
*_u16(a,uint32(E+Su<<(uint(hF)%32)))=uint16(hG)
xL=xJ+xK
if xL!=0{ey=ey+8
xJ=xL
goto gz
}
goto gx
gA:if af!=0{goto gB
}
*_i32(a,uint32(b)+4)=16198
zi=0
*_i32(a,uint32(b)+108)=zi
mI=l6
mJ=l7
mK=l8
mL=l9
mM=md
eD=zi
goto aG
d:goto gA
a5: *_i32(a,uint32(am))=zh
af=0
goto d
dR:bl=0
SK=int32(*_u16(a,uint32(u)+60))
if SK!=0{goto gC
}
SL=int32(*_u16(a,uint32(u)+58))
if SL!=0{goto gD
}
SM=int32(*_u16(a,uint32(u)+56))
if SM!=0{goto gE
}
SN=int32(*_u16(a,uint32(u)+54))
if SN!=0{goto gF
}
SO=int32(*_u16(a,uint32(u)+52))
if SO!=0{goto gG
}
SP=int32(*_u16(a,uint32(u)+50))
if SP!=0{goto gH
}
SQ=int32(*_u16(a,uint32(u)+48))
if SQ!=0{goto gI
}
SR=int32(*_u16(a,uint32(u)+46))
if SR!=0{goto gJ
}
SS=int32(*_u16(a,uint32(u)+44))
if SS!=0{goto gK
}
ST=int32(*_u16(a,uint32(u)+42))
if ST!=0{goto gL
}
SU=int32(*_u16(a,uint32(u)+40))
if SU!=0{goto gM
}
SV=int32(*_u16(a,uint32(u)+38))
if SV!=0{goto gN
}
SW=int32(*_u16(a,uint32(u)+36))
if SW!=0{goto gO
}
SX=int32(*_u16(a,uint32(u)+34))
if SX!=0{goto gP
}
mi= *_i32(a,uint32(z))
xX=4
*_i32(a,uint32(z))=mi+xX
xY=320
*_u16(a,uint32(mi))=uint16(xY)
xZ=0
*_u16(a,uint32(mi)+2)=uint16(xZ)
mj= *_i32(a,uint32(z))
*_i32(a,uint32(z))=mj+xX
*_u16(a,uint32(mj)+2)=uint16(xZ)
*_u16(a,uint32(mj))=uint16(xY)
zh=1
goto a5
gC:aK=14
bm=bl
goto i
gD:aK=13
bm=bl
goto i
gE:aK=12
bm=bl
goto i
gF:aK=11
bm=bl
goto i
gG:aK=10
bm=bl
goto i
gH:aK=9
bm=bl
goto i
gI:aK=8
bm=bl
goto i
gJ:aK=7
bm=bl
goto i
gK:aK=6
bm=bl
goto i
gL:aK=5
bm=bl
goto i
gM:aK=4
bm=bl
goto i
gN:aK=3
bm=bl
goto i
gO:aK=2
bm=bl
goto i
gP:mh=1
fU=mh
mn=bl
x2=mh
cn=mh
x3=0
goto dY
dS:mk=xV
goto dT
dW:x1=mk
goto dX
dZ:yv=base.B2i32(yu!=mn)
goto d0
d2:mo=1
yK=u+yJ<<(uint(mo)%32)
yL=int32(*_u16(a,uint32(yK)))
S0=yL+mo
*_u16(a,uint32(yK))=uint16(S0)
*_u16(a,uint32(O+yL<<(uint(mo)%32)))=uint16(hL)
goto d3
d4:hM=1
yN=u+yM<<(uint(hM)%32)
yO=int32(*_u16(a,uint32(yN)))
S1=yO+hM
*_u16(a,uint32(yN))=uint16(S1)
S2=hL+hM
*_u16(a,uint32(O+yO<<(uint(hM)%32)))=uint16(S2)
goto d5
d9:if 9<uint32(cn){af=1
goto d
}
eB=bE
hO=24045312
hP=24045376
hQ=bE
hR=1
goto F
d8:if 9<uint32(cn){af=1
goto d
}
eB=257
hO=24045184
hP=24045248
hQ=1
hR=bE
goto F
d7:eB=20
hO=bE
hP=bE
hQ=bE
hR=bE
goto F
gQ:if dB!=0{goto gR
}
gS:Te= *_i32(a,uint32(z))
*_i32(a,uint32(z))=Te+mr<<2
zh=cn
goto a5
eb:mt=0
mu=96
goto aJ
ee:dB=(eC-my)&fW+eC
goto ef
eg:if fU==dA{goto gQ
}
y6=1
S8=int32(*_u16(a,uint32(O+hV<<(uint(y6)%32))))
S9=int32(*_u16(a,uint32(E+S8<<(uint(y6)%32))))
co=S9
goto eh
ei:fY=fV
goto ej
ek:mA=co
y9=y8
mB=ez+ -32+co<<1
gT:Ta=int32(*_u16(a,uint32(mB)))
za=y9-Ta
if 0<za{goto gU
}
mC=mA-fY
gV:zd=int32(1)<<(uint(mC)%32)
mD=mC
goto el
gU:zb=1
zc=mA+zb
if uint32(zc)<uint32(fU){mA=zc
y9=za<<(uint(zb)%32)
mB=mB+2
goto gT
}
mC=fU-fY
goto gV
gR:mH=hS+dB<<2
Tc=0
*_u16(a,uint32(mH)+2)=uint16(Tc)
*_u8(a,uint32(mH)+1)=uint8(mw)
Td=64
*_u8(a,uint32(mH))=uint8(Td)
goto gS
gB: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8509793
Tf= *_i32(a,uint32(b)+4)
o=Tf
q=l6
r=l7
s=l8
t=l9
P=af
F=o
d=q
c=r
g=s
f=t
l=P
goto a
da:zj= -1
Th= *_i32(a,uint32(b)+88)
zk=int32(int64(zj<<(uint(Th)%32))^int64(zj))
mO= *_i32(a,uint32(b)+80)
fZ=mI
hW=mJ
f0=mK
eE=mL
cq=mM
gW:zl=f0&zk
zm=int32(*_u8(a,uint32(mO+zl<<2)+1))
if uint32(zm)<=uint32(fZ){goto gX
}
if eE==0{H3=f0
goto az
}
hX=fZ
hY=hW
zn=f0
mP=1-eE
gY:zo=hX+8
Ti=int32(*_u8(a,uint32(hY)))
hZ=int32(int64(Ti<<(uint(hX)%32))+int64(zn))
zp=hZ&zk
zq=int32(*_u8(a,uint32(mO+zp<<2)+1))
if uint32(zo)<uint32(zq){goto gZ
}
cU=hY+1
cV=hZ
cW=0-mP
bL=zo
bF=zq
zs=zp
g0:mR=int32(*_u16(a,uint32(mO+zs<<2)+2))
if uint32(mR)<=15{goto g1
}
switch mR-16{case 0:goto g2
case 1:goto g3
default:}
zP=bF+7
if uint32(bL)<uint32(zP){goto g4
}
zU=cU
zV=cV
zW=cW
zX=bL
g5:zY=7
zZ=int32(uint32(zV)>>(uint(bF)%32))
z0=zX-bF-zY
z1=zU
z2=int32(uint32(zZ)>>(uint(zY)%32))
z3=zW
z4=zZ&127+11
g6:m5=z0
m6=z1
m7=z2
m8=z3
eF=z4
eG=0
g7:if uint32(mN)<uint32(cq+eF){goto cA
}
m9=eF&3
if m9==0{goto g8
}
na=E+cq<<1
z5=m9
g9: *_u16(a,uint32(na))=uint16(eG)
z6=z5-1
if z6!=0{na=na+2
z5=z6
goto g9
}
z7=eF&252
h6=m9+cq
ha:if 4<=uint32(eF){goto hb
}
nb=h6
hc: *_i32(a,uint32(b)+108)=nb
nc=m5
nd=m6
ne=m7
nf=m8
ng=nb
hd:if uint32(ng)<uint32(mN){fZ=nc
hW=nd
f0=ne
eE=nf
cq=ng
goto gW
}
eI=nc
eJ=nd
eK=ne
eL=nf
goto db
gX:cU=hW
cV=f0
cW=eE
bL=fZ
bF=zm
zs=zl
goto g0
gZ:mQ=1
zr=mP+mQ
if zr!=mQ{hX=hX+8
hY=hY+mQ
zn=hZ
mP=zr
goto gY
}
H3=hZ
goto az
g1:zt=1
zu=cq+zt
*_i32(a,uint32(b)+108)=zu
*_u16(a,uint32(E+cq<<(uint(zt)%32)))=uint16(mR)
nc=bL-bF
nd=cU
ne=int32(uint32(cV)>>(uint(bF)%32))
nf=cW
ng=zu
goto hd
g3:zF=bF+3
if uint32(bL)<uint32(zF){goto he
}
zK=cU
zL=cV
zM=cW
zN=bL
hf:m1=3
zO=int32(uint32(zL)>>(uint(bF)%32))
z0=zN-bF-m1
z1=zK
z2=int32(uint32(zO)>>(uint(m1)%32))
z3=zM
z4=zO&7+m1
goto g6
g2:zv=bF+2
if uint32(bL)<uint32(zv){goto hg
}
mV=cU
zA=cV
mW=cW
zB=bL
hh:zC=zB-bF
mX=int32(uint32(zA)>>(uint(bF)%32))
if cq==0{goto hi
}
zD=2
zE=3
Tl=int32(*_u16(a,uint32(a6+cq<<1)))
m5=zC-zD
m6=mV
m7=int32(uint32(mX)>>(uint(zD)%32))
m8=mW
eF=mX&zE+zE
eG=Tl
goto g7
hg:h0=cU
mS=cV
mT=cW
h1=bL
hj:if mT==0{qB=h0
qC=mS
qD=h1
goto D
}
zw=1
zx=mT-zw
Tj=int32(*_u8(a,uint32(h0)))
zy=int32(int64(Tj<<(uint(h1)%32))+int64(mS))
zz=h0+zw
mU=h1+8
if uint32(mU)<uint32(zv){h0=zz
mS=zy
mT=zx
h1=mU
goto hj
}
mV=zz
zA=zy
mW=zx
zB=mU
goto hh
hi: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8526952
Tk= *_i32(a,uint32(b)+4)
o=Tk
q=zC
r=mV
s=mX
t=mW
P=eD
F=o
d=q
c=r
g=s
f=t
l=P
goto a
he:h2=cU
mY=cV
mZ=cW
h3=bL
hk:if mZ==0{qB=h2
qC=mY
qD=h3
goto D
}
zG=1
zH=mZ-zG
Tm=int32(*_u8(a,uint32(h2)))
zI=int32(int64(Tm<<(uint(h3)%32))+int64(mY))
zJ=h2+zG
m0=h3+8
if uint32(m0)<uint32(zF){h2=zJ
mY=zI
mZ=zH
h3=m0
goto hk
}
zK=zJ
zL=zI
zM=zH
zN=m0
goto hf
g4:h4=cU
m2=cV
m3=cW
h5=bL
hl:if m3==0{qB=h4
qC=m2
qD=h5
goto D
}
zQ=1
zR=m3-zQ
Tn=int32(*_u8(a,uint32(h4)))
zS=int32(int64(Tn<<(uint(h5)%32))+int64(m2))
zT=h4+zQ
m4=h5+8
if uint32(m4)<uint32(zP){h4=zT
m2=zS
m3=zR
h5=m4
goto hl
}
zU=zT
zV=zS
zW=zR
zX=m4
goto g5
g8:z7=eF
h6=cq
goto ha
hb:eH=b+h6<<1
z8=z7
z9=h6
hm: *_u16(a,uint32(eH+122))=uint16(eG)
*_u16(a,uint32(eH+120))=uint16(eG)
*_u16(a,uint32(eH+118))=uint16(eG)
*_u16(a,uint32(eH+116))=uint16(eG)
Aa=4
Ab=z9+Aa
Ac=z8-Aa
if Ac!=0{eH=eH+8
z8=Ac
z9=Ab
goto hm
}
nb=Ab
goto hc
dc: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8809471
Tp= *_i32(a,uint32(b)+4)
o=Tp
q=eI
r=eJ
s=eK
t=eL
P=eD
F=o
d=q
c=r
g=s
f=t
l=P
goto a
a6:a9= -1
h9=int32(*_u16(a,uint32(v)+34))
if 2<uint32(h9){ag=a9
goto e
}
Ay=int32(*_u16(a,uint32(v)+36))
Az=(4-h9<<1)&65534-Ay
if Az<0{ag=a9
goto e
}
AA=int32(*_u16(a,uint32(v)+38))
AB=Az<<1-AA
if AB<0{ag=a9
goto e
}
AC=int32(*_u16(a,uint32(v)+40))
AD=AB<<1-AC
if AD<0{ag=a9
goto e
}
AE=int32(*_u16(a,uint32(v)+42))
AF=AD<<1-AE
if AF<0{ag=a9
goto e
}
AG=int32(*_u16(a,uint32(v)+44))
AH=AF<<1-AG
if AH<0{ag=a9
goto e
}
AI=int32(*_u16(a,uint32(v)+46))
AJ=AH<<1-AI
if AJ<0{ag=a9
goto e
}
AK=int32(*_u16(a,uint32(v)+48))
AL=AJ<<1-AK
if AL<0{ag=a9
goto e
}
AM=int32(*_u16(a,uint32(v)+50))
AN=AL<<1-AM
if AN<0{ag=a9
goto e
}
AO=int32(*_u16(a,uint32(v)+52))
AP=AN<<1-AO
if AP<0{ag=a9
goto e
}
AQ=int32(*_u16(a,uint32(v)+54))
AR=AP<<1-AQ
if AR<0{ag=a9
goto e
}
AS=int32(*_u16(a,uint32(v)+56))
AT=AR<<1-AS
if AT<0{ag=a9
goto e
}
AU=int32(*_u16(a,uint32(v)+58))
AV=AT<<1-AU
if AV<0{ag=a9
goto e
}
AW=int32(*_u16(a,uint32(v)+60))
AX=AV<<1-AW
if AX<0{ag=a9
goto e
}
AY=AX<<1
if uint32(AY)<uint32(nq){ag=a9
goto e
}
if 0|Ax!=0{goto hn
}
AZ=0
ho:if AZ!=0{ag=a9
goto e
}
ia=0
*_u16(a,uint32(v)+2)=uint16(ia)
*_u16(a,uint32(v)+4)=uint16(h9)
A0=h9+Ay
*_u16(a,uint32(v)+6)=uint16(A0)
A1=A0+AA
*_u16(a,uint32(v)+8)=uint16(A1)
A2=A1+AC
*_u16(a,uint32(v)+10)=uint16(A2)
A3=A2+AE
*_u16(a,uint32(v)+12)=uint16(A3)
A4=A3+AG
*_u16(a,uint32(v)+14)=uint16(A4)
A5=A4+AI
*_u16(a,uint32(v)+16)=uint16(A5)
A6=A5+AK
*_u16(a,uint32(v)+18)=uint16(A6)
A7=A6+AM
*_u16(a,uint32(v)+20)=uint16(A7)
A8=A7+AO
*_u16(a,uint32(v)+22)=uint16(A8)
A9=A8+AQ
*_u16(a,uint32(v)+24)=uint16(A9)
Ba=A9+AS
*_u16(a,uint32(v)+26)=uint16(Ba)
Bb=Ba+AU
*_u16(a,uint32(v)+28)=uint16(Bb)
TV=Bb+AW
*_u16(a,uint32(v)+30)=uint16(TV)
if cp==ia{goto L
}
if cp!=1{goto hp
}
nt=ia
hq:Bi=int32(*_u16(a,uint32(E+nt<<1)))
if Bi==0{goto L
}
nu=1
Bj=v+Bi<<(uint(nu)%32)
Bk=int32(*_u16(a,uint32(Bj)))
TZ=Bk+nu
*_u16(a,uint32(Bj))=uint16(TZ)
*_u16(a,uint32(O+Bk<<(uint(nu)%32)))=uint16(nt)
L:bG=0
switch int32(1){case 0:goto hr
case 1:goto hs
case 2:goto ht
default:eO=bG
ie=bG
ig=bG
ih=bG
ii=bG
}
M:Bl=1
Bm=Bl<<(uint(cr)%32)
T0= *_i32(a,uint32(z))
nv=0
Bn=nv
Bo=Aw
Bp=cr
f2=nv
Bq=nv
ij=T0
nw=Bm
Br= -1
hu:nx=int32(1)<<(uint(Bp)%32)
f3=Bn
dC=Bo
ik=Bq
a7:Bs=1
il=int32(*_u16(a,uint32(O+ik<<(uint(Bs)%32))))
if uint32(il+Bs)<uint32(eO){ny=il
nz=0
goto a8
}
if uint32(il)<uint32(eO){goto hv
}
Bt=(il-eO)<<1
T1=int32(*_u16(a,uint32(ie+Bt)))
T2=int32(*_u8(a,uint32(Bt+ig)))
ny=T1
nz=T2
a8:nA=2
nB=dC-f2
nC=int32(-1)<<(uint(nB)%32)
f4=ij+(int32(uint32(f3)>>(uint(f2)%32))<<(uint(nA)%32)+int32(int64(nx)+int64(nC))<<(uint(nA)%32))
Bu=nx
hw: *_u8(a,uint32(f4))=uint8(nz)
*_u16(a,uint32(f4+2))=uint16(ny)
*_u8(a,uint32(f4+1))=uint8(nB)
Bv=int32(int64(nC)+int64(Bu))
if Bv!=0{f4=f4+nC<<(uint(nA)%32)
Bu=Bv
goto hw
}
Bw=1
eP=Bw<<(uint(dC-Bw)%32)
hx:if eP&f3!=0{eP=int32(uint32(eP)>>1)
goto hx
}
nD=1
Bx=eM+ -32+dC<<(uint(nD)%32)
T3=int32(*_u16(a,uint32(Bx)))
By=T3-nD
*_u16(a,uint32(Bx))=uint16(By)
if eP!=0{goto hy
}
dD=0
hz:im=ik+1
if By&65535==0{goto hA
}
cs=dC
hB:if uint32(cs)<=uint32(cr){f3=dD
dC=cs
ik=im
goto a7
}
nE=dD&(Bm-Bl)
if nE==Br{f3=dD
dC=cs
ik=im
goto a7
}
if f2!=0{goto hC
}
f5=cr
hD:BA=cs-f5
BB=int32(1)<<(uint(BA)%32)
if uint32(cs)<uint32(f1){goto hE
}
BG=BB
nI=BA
hF:BH=1
nJ=BG+nw
if ih&base.B2i32(852<uint32(nJ))!=0{ag=BH
goto e
}
if ii&base.B2i32(592<uint32(nJ))!=0{ag=BH
goto e
}
BI= *_i32(a,uint32(z))
nK=2
nL=BI+nE<<(uint(nK)%32)
*_u8(a,uint32(nL)+1)=uint8(cr)
*_u8(a,uint32(nL))=uint8(nI)
BJ=ij+nx<<(uint(nK)%32)
T7=int32(uint32(BJ-BI)>>(uint(nK)%32))
*_u16(a,uint32(nL)+2)=uint16(T7)
Bn=dD
Bo=cs
Bp=nI
f2=f5
Bq=im
ij=BJ
nw=nJ
Br=nE
goto hu
g:if uint32(bd)<uint32(aL){goto hG
}
nn=aL
hH:no=eM+ -32|2
np=1
hI:TU=int32(*_u16(a,uint32(no)))
if TU!=0{h8=np
goto hJ
}
Au=np+1
if aL!=Au{no=no+2
np=Au
goto hI
}
h8=aL
hJ:if uint32(h8)<uint32(nn){goto hK
}
Av=h8
hL:f1=aL
nq=bp
Aw=h8
cr=Av
Ax=1
goto a6
dd:Ae=cp&3
if 4<=uint32(cp){goto hM
}
Al=Ad
hN:ni=E+Al<<1
Am=Ae
hO:TC=int32(*_u16(a,uint32(ni)))
nj=1
An=eM+ -32+TC<<(uint(nj)%32)
TD=int32(*_u16(a,uint32(An)))
TE=TD+nj
*_u16(a,uint32(An))=uint16(TE)
Ao=Am-nj
if Ao!=0{ni=ni+2
Am=Ao
goto hO
}
hP:Ap= *_i32(a,uint32(am))
Aq=int32(*_u16(a,uint32(v)+62))
if Aq==0{bn=Ap
goto de
}
bd=Ap
aL=15
bp=Aq
goto g
hM:eN=E
Af=Ad
hQ:h7=eM+ -32
Tq=int32(*_u16(a,uint32(eN)))
cX=1
Ag=h7+Tq<<(uint(cX)%32)
Tr=int32(*_u16(a,uint32(Ag)))
Ts=Tr+cX
*_u16(a,uint32(Ag))=uint16(Ts)
Tt=int32(*_u16(a,uint32(eN+2)))
Ah=h7+Tt<<(uint(cX)%32)
Tu=int32(*_u16(a,uint32(Ah)))
Tv=Tu+cX
*_u16(a,uint32(Ah))=uint16(Tv)
Ai=4
Tw=int32(*_u16(a,uint32(eN+Ai)))
Aj=h7+Tw<<(uint(cX)%32)
Tx=int32(*_u16(a,uint32(Aj)))
Ty=Tx+cX
*_u16(a,uint32(Aj))=uint16(Ty)
Tz=int32(*_u16(a,uint32(eN+6)))
Ak=h7+Tz<<(uint(cX)%32)
TA=int32(*_u16(a,uint32(Ak)))
TB=TA+cX
*_u16(a,uint32(Ak))=uint16(TB)
nh=Af+Ai
if cp&-4!=nh{eN=eN+8
Af=nh
goto hQ
}
if Ae==0{goto hP
}
Al=nh
goto hN
df:bd=bn
aL=14
bp=bo
goto g
dg:bd=bn
aL=13
bp=bo
goto g
dh:bd=bn
aL=12
bp=bo
goto g
di:bd=bn
aL=11
bp=bo
goto g
dj:bd=bn
aL=10
bp=bo
goto g
dk:bd=bn
aL=9
bp=bo
goto g
dl:bd=bn
aL=8
bp=bo
goto g
dm:bd=bn
aL=7
bp=bo
goto g
dn:bd=bn
aL=6
bp=bo
goto g
do:bd=bn
aL=5
bp=bo
goto g
dp:bd=bn
aL=4
bp=bo
goto g
dq:bd=bn
aL=3
bp=bo
goto g
dr:bd=bn
aL=2
bp=bo
goto g
ds:nk=1
f1=nk
nq=bo
Aw=nk
cr=nk
Ax=0
goto a6
hG:nn=bd
goto hH
hK:Av=nn
goto hL
hn:AZ=base.B2i32(AY!=nq)
goto ho
hp:ib=E
ic=ia
hR:Bc=int32(*_u16(a,uint32(ib)))
if Bc!=0{goto hS
}
hT:Bf=int32(*_u16(a,uint32(ib+2)))
if Bf!=0{goto hU
}
hV:ns=ic+2
if cp&-2!=ns{ib=ib+4
ic=ns
goto hR
}
if cp&1==0{goto L
}
nt=ns
goto hq
hS:nr=1
Bd=v+Bc<<(uint(nr)%32)
Be=int32(*_u16(a,uint32(Bd)))
TW=Be+nr
*_u16(a,uint32(Bd))=uint16(TW)
*_u16(a,uint32(O+Be<<(uint(nr)%32)))=uint16(ic)
goto hT
hU:id=1
Bg=v+Bf<<(uint(id)%32)
Bh=int32(*_u16(a,uint32(Bg)))
TX=Bh+id
*_u16(a,uint32(Bg))=uint16(TX)
TY=ic+id
*_u16(a,uint32(O+Bh<<(uint(id)%32)))=uint16(TY)
goto hV
ht:if 9<uint32(cr){ag=1
goto e
}
eO=bG
ie=24045312
ig=24045376
ih=bG
ii=1
goto M
hs:if 9<uint32(cr){ag=1
goto e
}
eO=257
ie=24045184
ig=24045248
ih=1
ii=bG
goto M
hr:eO=20
ie=bG
ig=bG
ih=bG
ii=bG
goto M
hW:if dD!=0{goto hX
}
hY:Ua= *_i32(a,uint32(z))
*_i32(a,uint32(z))=Ua+nw<<2
BK=cr
goto dt
hv:ny=0
nz=96
goto a8
hy:dD=(eP-nD)&f3+eP
goto hz
hA:if f1==dC{goto hW
}
Bz=1
T4=int32(*_u16(a,uint32(O+im<<(uint(Bz)%32))))
T5=int32(*_u16(a,uint32(E+T4<<(uint(Bz)%32))))
cs=T5
goto hB
hC:f5=f2
goto hD
hE:nF=cs
BC=BB
nG=eM+ -32+cs<<1
hZ:T6=int32(*_u16(a,uint32(nG)))
BD=BC-T6
if 0<BD{goto h0
}
nH=nF-f5
h1:BG=int32(1)<<(uint(nH)%32)
nI=nH
goto hF
h0:BE=1
BF=nF+BE
if uint32(BF)<uint32(f1){nF=BF
BC=BD<<(uint(BE)%32)
nG=nG+2
goto hZ
}
nH=f1-f5
goto h1
hX:nM=ij+dD<<2
T8=0
*_u16(a,uint32(nM)+2)=uint16(T8)
*_u8(a,uint32(nM)+1)=uint8(nB)
T9=64
*_u8(a,uint32(nM))=uint8(T9)
goto hY
du: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8509765
Ub= *_i32(a,uint32(b)+4)
o=Ub
q=eI
r=eJ
s=eK
t=eL
P=ag
F=o
d=q
c=r
g=s
f=t
l=P
goto a
a9:ba= -1
ip=int32(*_u16(a,uint32(w)+34))
if 2<uint32(ip){ah=ba
goto f
}
B6=int32(*_u16(a,uint32(w)+36))
B7=(4-ip<<1)&65534-B6
if B7<0{ah=ba
goto f
}
B8=int32(*_u16(a,uint32(w)+38))
B9=B7<<1-B8
if B9<0{ah=ba
goto f
}
Ca=int32(*_u16(a,uint32(w)+40))
Cb=B9<<1-Ca
if Cb<0{ah=ba
goto f
}
Cc=int32(*_u16(a,uint32(w)+42))
Cd=Cb<<1-Cc
if Cd<0{ah=ba
goto f
}
Ce=int32(*_u16(a,uint32(w)+44))
Cf=Cd<<1-Ce
if Cf<0{ah=ba
goto f
}
Cg=int32(*_u16(a,uint32(w)+46))
Ch=Cf<<1-Cg
if Ch<0{ah=ba
goto f
}
Ci=int32(*_u16(a,uint32(w)+48))
Cj=Ch<<1-Ci
if Cj<0{ah=ba
goto f
}
Ck=int32(*_u16(a,uint32(w)+50))
Cl=Cj<<1-Ck
if Cl<0{ah=ba
goto f
}
Cm=int32(*_u16(a,uint32(w)+52))
Cn=Cl<<1-Cm
if Cn<0{ah=ba
goto f
}
Co=int32(*_u16(a,uint32(w)+54))
Cp=Cn<<1-Co
if Cp<0{ah=ba
goto f
}
Cq=int32(*_u16(a,uint32(w)+56))
Cr=Cp<<1-Cq
if Cr<0{ah=ba
goto f
}
Cs=int32(*_u16(a,uint32(w)+58))
Ct=Cr<<1-Cs
if Ct<0{ah=ba
goto f
}
Cu=int32(*_u16(a,uint32(w)+60))
Cv=Ct<<1-Cu
if Cv<0{ah=ba
goto f
}
Cw=Cv<<1
if uint32(Cw)<uint32(nW){ah=ba
goto f
}
if 0|B5!=0{goto h2
}
Cx=0
h3:if Cx!=0{ah=ba
goto f
}
iq=0
*_u16(a,uint32(w)+2)=uint16(iq)
*_u16(a,uint32(w)+4)=uint16(ip)
Cy=ip+B6
*_u16(a,uint32(w)+6)=uint16(Cy)
Cz=Cy+B8
*_u16(a,uint32(w)+8)=uint16(Cz)
CA=Cz+Ca
*_u16(a,uint32(w)+10)=uint16(CA)
CB=CA+Cc
*_u16(a,uint32(w)+12)=uint16(CB)
CC=CB+Ce
*_u16(a,uint32(w)+14)=uint16(CC)
CD=CC+Cg
*_u16(a,uint32(w)+16)=uint16(CD)
CE=CD+Ci
*_u16(a,uint32(w)+18)=uint16(CE)
CF=CE+Ck
*_u16(a,uint32(w)+20)=uint16(CF)
CG=CF+Cm
*_u16(a,uint32(w)+22)=uint16(CG)
CH=CG+Co
*_u16(a,uint32(w)+24)=uint16(CH)
CI=CH+Cq
*_u16(a,uint32(w)+26)=uint16(CI)
CJ=CI+Cs
*_u16(a,uint32(w)+28)=uint16(CJ)
UJ=CJ+Cu
*_u16(a,uint32(w)+30)=uint16(UJ)
if cY==iq{goto N
}
if cY!=1{goto h4
}
nZ=iq
h5:CQ=int32(*_u16(a,uint32(f6+nZ<<1)))
if CQ==0{goto N
}
n0=1
CR=w+CQ<<(uint(n0)%32)
CS=int32(*_u16(a,uint32(CR)))
UN=CS+n0
*_u16(a,uint32(CR))=uint16(UN)
*_u16(a,uint32(O+CS<<(uint(n0)%32)))=uint16(nZ)
N:bH=0
switch int32(2){case 0:goto h6
case 1:goto h7
case 2:goto h8
default:eS=bH
iu=bH
iv=bH
iw=bH
ix=bH
}
O:CT=1
CU=CT<<(uint(ct)%32)
UO= *_i32(a,uint32(z))
n1=0
CV=n1
CW=B4
CX=ct
f8=n1
CY=n1
iy=UO
n2=CU
CZ= -1
h9:n3=int32(1)<<(uint(CX)%32)
f9=CV
dE=CW
iz=CY
ba:C0=1
iA=int32(*_u16(a,uint32(O+iz<<(uint(C0)%32))))
if uint32(iA+C0)<uint32(eS){n4=iA
n5=0
goto bb
}
if uint32(iA)<uint32(eS){goto ia
}
C1=(iA-eS)<<1
UP=int32(*_u16(a,uint32(iu+C1)))
UQ=int32(*_u8(a,uint32(C1+iv)))
n4=UP
n5=UQ
bb:n6=2
n7=dE-f8
n8=int32(-1)<<(uint(n7)%32)
ga=iy+(int32(uint32(f9)>>(uint(f8)%32))<<(uint(n6)%32)+int32(int64(n3)+int64(n8))<<(uint(n6)%32))
C2=n3
ib: *_u8(a,uint32(ga))=uint8(n5)
*_u16(a,uint32(ga+2))=uint16(n4)
*_u8(a,uint32(ga+1))=uint8(n7)
C3=int32(int64(n8)+int64(C2))
if C3!=0{ga=ga+n8<<(uint(n6)%32)
C2=C3
goto ib
}
C4=1
eT=C4<<(uint(dE-C4)%32)
ic:if eT&f9!=0{eT=int32(uint32(eT)>>1)
goto ic
}
n9=1
C5=eQ+ -32+dE<<(uint(n9)%32)
UR=int32(*_u16(a,uint32(C5)))
C6=UR-n9
*_u16(a,uint32(C5))=uint16(C6)
if eT!=0{goto id
}
dF=0
ie:iB=iz+1
if C6&65535==0{goto ig
}
cu=dE
ih:if uint32(cu)<=uint32(ct){f9=dF
dE=cu
iz=iB
goto ba
}
oa=dF&(CU-CT)
if oa==CZ{f9=dF
dE=cu
iz=iB
goto ba
}
if f8!=0{goto ii
}
gb=ct
ij:C8=cu-gb
C9=int32(1)<<(uint(C8)%32)
if uint32(cu)<uint32(f7){goto ik
}
De=C9
oe=C8
il:Df=1
of=De+n2
if iw&base.B2i32(852<uint32(of))!=0{ah=Df
goto f
}
if ix&base.B2i32(592<uint32(of))!=0{ah=Df
goto f
}
Dg= *_i32(a,uint32(z))
og=2
oh=Dg+oa<<(uint(og)%32)
*_u8(a,uint32(oh)+1)=uint8(ct)
*_u8(a,uint32(oh))=uint8(oe)
Dh=iy+n3<<(uint(og)%32)
UV=int32(uint32(Dh-Dg)>>(uint(og)%32))
*_u16(a,uint32(oh)+2)=uint16(UV)
CV=dF
CW=cu
CX=oe
f8=gb
CY=iB
iy=Dh
n2=of
CZ=oa
goto h9
h:if uint32(be)<uint32(aM){goto im
}
nT=aM
in:nU=eQ+ -32|2
nV=1
io:UI=int32(*_u16(a,uint32(nU)))
if UI!=0{io=nV
goto ip
}
B2=nV+1
if aM!=B2{nU=nU+2
nV=B2
goto io
}
io=aM
ip:if uint32(io)<uint32(nT){goto iq
}
B3=io
ir:f7=aM
nW=bs
B4=io
ct=B3
B5=1
goto a9
dv:BM=cY&3
if 4<=uint32(cY){goto is
}
BT=BL
it:nO=f6+BT<<1
BU=BM
iu:Uq=int32(*_u16(a,uint32(nO)))
nP=1
BV=eQ+ -32+Uq<<(uint(nP)%32)
Ur=int32(*_u16(a,uint32(BV)))
Us=Ur+nP
*_u16(a,uint32(BV))=uint16(Us)
BW=BU-nP
if BW!=0{nO=nO+2
BU=BW
goto iu
}
iv:BX= *_i32(a,uint32(aH))
BY=int32(*_u16(a,uint32(w)+62))
if BY==0{bq=BX
goto dw
}
be=BX
aM=15
bs=BY
goto h
is:eR=f6
BN=BL
iw:in=eQ+ -32
Ue=int32(*_u16(a,uint32(eR)))
cZ=1
BO=in+Ue<<(uint(cZ)%32)
Uf=int32(*_u16(a,uint32(BO)))
Ug=Uf+cZ
*_u16(a,uint32(BO))=uint16(Ug)
Uh=int32(*_u16(a,uint32(eR+2)))
BP=in+Uh<<(uint(cZ)%32)
Ui=int32(*_u16(a,uint32(BP)))
Uj=Ui+cZ
*_u16(a,uint32(BP))=uint16(Uj)
BQ=4
Uk=int32(*_u16(a,uint32(eR+BQ)))
BR=in+Uk<<(uint(cZ)%32)
Ul=int32(*_u16(a,uint32(BR)))
Um=Ul+cZ
*_u16(a,uint32(BR))=uint16(Um)
Un=int32(*_u16(a,uint32(eR+6)))
BS=in+Un<<(uint(cZ)%32)
Uo=int32(*_u16(a,uint32(BS)))
Up=Uo+cZ
*_u16(a,uint32(BS))=uint16(Up)
nN=BN+BQ
if cY&-4!=nN{eR=eR+8
BN=nN
goto iw
}
if BM==0{goto iv
}
BT=nN
goto it
dx:be=bq
aM=14
bs=br
goto h
dy:be=bq
aM=13
bs=br
goto h
dz:be=bq
aM=12
bs=br
goto h
dA:be=bq
aM=11
bs=br
goto h
dB:be=bq
aM=10
bs=br
goto h
dC:be=bq
aM=9
bs=br
goto h
dD:be=bq
aM=8
bs=br
goto h
dE:be=bq
aM=7
bs=br
goto h
dF:be=bq
aM=6
bs=br
goto h
dG:be=bq
aM=5
bs=br
goto h
dH:be=bq
aM=4
bs=br
goto h
dI:be=bq
aM=3
bs=br
goto h
dJ:be=bq
aM=2
bs=br
goto h
dK:nQ=1
f7=nQ
nW=br
B4=nQ
ct=nQ
B5=0
goto a9
im:nT=be
goto in
iq:B3=nT
goto ir
h2:Cx=base.B2i32(Cw!=nW)
goto h3
h4:ir=f6
is=iq
ix:CK=int32(*_u16(a,uint32(ir)))
if CK!=0{goto iy
}
iz:CN=int32(*_u16(a,uint32(ir+2)))
if CN!=0{goto iA
}
iB:nY=is+2
if cY&-2!=nY{ir=ir+4
is=nY
goto ix
}
if cY&1==0{goto N
}
nZ=nY
goto h5
iy:nX=1
CL=w+CK<<(uint(nX)%32)
CM=int32(*_u16(a,uint32(CL)))
UK=CM+nX
*_u16(a,uint32(CL))=uint16(UK)
*_u16(a,uint32(O+CM<<(uint(nX)%32)))=uint16(is)
goto iz
iA:it=1
CO=w+CN<<(uint(it)%32)
CP=int32(*_u16(a,uint32(CO)))
UL=CP+it
*_u16(a,uint32(CO))=uint16(UL)
UM=is+it
*_u16(a,uint32(O+CP<<(uint(it)%32)))=uint16(UM)
goto iB
h8:if 9<uint32(ct){ah=1
goto f
}
eS=bH
iu=24045312
iv=24045376
iw=bH
ix=1
goto O
h7:if 9<uint32(ct){ah=1
goto f
}
eS=257
iu=24045184
iv=24045248
iw=1
ix=bH
goto O
h6:eS=20
iu=bH
iv=bH
iw=bH
ix=bH
goto O
iC:if dF!=0{goto iD
}
iE:UY= *_i32(a,uint32(z))
*_i32(a,uint32(z))=UY+n2<<2
Di=ct
goto dL
ia:n4=0
n5=96
goto bb
id:dF=(eT-n9)&f9+eT
goto ie
ig:if f7==dE{goto iC
}
C7=1
US=int32(*_u16(a,uint32(O+iB<<(uint(C7)%32))))
UT=int32(*_u16(a,uint32(f6+US<<(uint(C7)%32))))
cu=UT
goto ih
ii:gb=f8
goto ij
ik:ob=cu
Da=C9
oc=eQ+ -32+cu<<1
iF:UU=int32(*_u16(a,uint32(oc)))
Db=Da-UU
if 0<Db{goto iG
}
od=ob-gb
iH:De=int32(1)<<(uint(od)%32)
oe=od
goto il
iG:Dc=1
Dd=ob+Dc
if uint32(Dd)<uint32(f7){ob=Dd
Da=Db<<(uint(Dc)%32)
oc=oc+2
goto iF
}
od=f7-gb
goto iH
iD:oi=iy+dF<<2
UW=0
*_u16(a,uint32(oi)+2)=uint16(UW)
*_u8(a,uint32(oi)+1)=uint8(n7)
UX=64
*_u8(a,uint32(oi))=uint8(UX)
goto iE
dM: *_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8509843
UZ= *_i32(a,uint32(b)+4)
o=UZ
q=eI
r=eJ
s=eK
t=eL
P=ah
F=o
d=q
c=r
g=s
f=t
l=P
goto a
aD: *_i32(a,uint32(R)+uint32(_consts[58]))=0
pe= *_i32(a,uint32(R)+80)
FG= -1
Wg= *_i32(a,uint32(R)+88)
FH=int32(int64(FG<<(uint(Wg)%32))^int64(FG))
FI=pe+eV&FH<<2
FJ=int32(*_u8(a,uint32(FI)+1))
if uint32(FJ)<=uint32(eU){goto iI
}
if c0==0{H9=eV
goto at
}
iS=eU
iT=gc
FK=eV
pf=1-c0
iJ:FL=iS+8
Wh=int32(*_u8(a,uint32(iT)))
iU=int32(int64(Wh<<(uint(iS)%32))+int64(FK))
FM=pe+iU&FH<<2
FN=int32(*_u8(a,uint32(FM)+1))
if uint32(FL)<uint32(FN){goto iK
}
gq=iT+1
eZ=iU
dV=0-pf
b4=FN
ph=FM
e0=FL
iL:FP=int32(*_u16(a,uint32(ph)+2))
pi=int32(*_u8(a,uint32(ph)))
if 14<uint32((pi-1)&255){goto iM
}
FQ=2
FR=pe+FP<<(uint(FQ)%32)
FS= -1
FT=int32(int64(FS<<(uint(b4+pi)%32))^int64(FS))
FU=FR+int32(uint32(eZ&FT)>>(uint(b4)%32))<<(uint(FQ)%32)
FV=int32(*_u8(a,uint32(FU)+1))
if uint32(b4+FV)<=uint32(e0){goto iN
}
if dV==0{H8=eZ
goto au
}
iV=e0
iW=gq
FW=eZ
pj=1-dV
iO:FX=iV+8
Wi=int32(*_u8(a,uint32(iW)))
iX=int32(int64(Wi<<(uint(iV)%32))+int64(FW))
FY=FR+int32(uint32(iX&FT)>>(uint(b4)%32))<<2
FZ=int32(*_u8(a,uint32(FY)+1))
if uint32(FX)<uint32(b4+FZ){goto iP
}
F1=iW+1
F2=iX
F3=0-pj
F4=FZ
pl=FY
F5=FX
iQ:Wj=int32(*_u8(a,uint32(pl)))
Wk=int32(*_u16(a,uint32(pl)+2))
F6=Wk
F7=b4
gr=F1
F8=int32(uint32(F2)>>(uint(b4)%32))
gs=F3
F9=Wj
iY=F4
Ga=F5-b4
iR: *_i32(a,uint32(R)+68)=F6&65535
*_i32(a,uint32(R)+uint32(_consts[58]))=F7+iY
iZ=Ga-iY
i0=int32(uint32(F8)>>(uint(iY)%32))
i1=F9&255
if i1==0{goto iS
}
if i1&32!=0{goto iT
}
if i1&64!=0{goto iU
}
*_i32(a,uint32(R)+4)=16201
Gd=i1&15
*_i32(a,uint32(R)+76)=Gd
pm=Q
pn=cv
e1=iZ
b5=R
gt=gr
gu=i0
dW=gs
c6=Gd
po=c1
pp=cw
pq=cx
pr=bt
Ge=dG
ps=cy
Gf=dH
Gg=dI
Gh=dJ
Gi=dK
Gj=dL
pt=cz
Gk=dM
Gl=dN
Gm=dO
goto aC
c3:U6=int32(*_u8(a,uint32(ge)))
U7=int32(*_u8(a,uint32(ge)+1))
c3=ge+2
Dx=eW|16
ol=int32(int64(int32(int64(U6<<(uint(eW)%32))+int64(ok)))+int64(U7<<(uint(eW+8)%32)))
goto c4
l:if uint32(Dt)<=uint32(b2){iQ=b3
pc=b2
iR=cC
pd=cD
goto aF
}
if uint32(b3)<uint32(Dr){ae=b3
ge=b2
eW=cC
ok=cD
goto c2
}
iQ=b3
pc=b2
iR=cC
pd=cD
goto aF
iV:Wd=int32(*_u8(a,uint32(iN)+1))
*_u8(a,uint32(dU)+1)=uint8(Wd)
b2=cB
cC=dS
cD=dT
b3=dU+2
goto l
iW:Fq=ae-gj
iP=0
Fr=bI
iX:o9=iP+ae
pa=iP+Fq
V8=int32(*_u8(a,uint32(pa)))
*_u8(a,uint32(o9))=uint8(V8)
Fs=1
V9=int32(*_u8(a,uint32(pa+Fs)))
*_u8(a,uint32(o9+Fs))=uint8(V9)
pb=2
Wa=int32(*_u8(a,uint32(pa+pb)))
*_u8(a,uint32(o9+pb))=uint8(Wa)
Ft=3
gn=iP+Ft
Fu=Fr-Ft
if uint32(pb)<uint32(Fu){iP=gn
Fr=Fu
goto iX
}
gp=gn+ae
if gn==bI{b2=cB
cC=dS
cD=dT
b3=gp
goto l
}
Fv=gn+Fq
Wb=int32(*_u8(a,uint32(Fv)))
*_u8(a,uint32(gp))=uint8(Wb)
if gn!=bI-2{b2=cB
cC=dS
cD=dT
b3=gp+1
goto l
}
Fw=1
Wc=int32(*_u8(a,uint32(Fv+Fw)))
*_u8(a,uint32(gp+Fw))=uint8(Wc)
b2=cB
cC=dS
cD=dT
b3=gp+2
goto l
bc:if bz==0{goto iY
}
if uint32(bz)<uint32(bA){goto iZ
}
EP=c2+(bz-bA)
if uint32(bI)<=uint32(bA){goto i0
}
EQ=bA&7
if EQ!=0{goto i1
}
EU=bA
oY=ae
EV=EP
i2:if 4294967288<uint32(bt-(dR+iE+dQ)+ae){gk=oY
goto P
}
EW=EU
bZ=oY
b0=EV
i3:VJ=int32(*_u8(a,uint32(b0)))
*_u8(a,uint32(bZ))=uint8(VJ)
EX=1
VK=int32(*_u8(a,uint32(b0+EX)))
*_u8(a,uint32(bZ+EX))=uint8(VK)
EY=2
VL=int32(*_u8(a,uint32(b0+EY)))
*_u8(a,uint32(bZ+EY))=uint8(VL)
EZ=3
VM=int32(*_u8(a,uint32(b0+EZ)))
*_u8(a,uint32(bZ+EZ))=uint8(VM)
E0=4
VN=int32(*_u8(a,uint32(b0+E0)))
*_u8(a,uint32(bZ+E0))=uint8(VN)
E1=5
VO=int32(*_u8(a,uint32(b0+E1)))
*_u8(a,uint32(bZ+E1))=uint8(VO)
E2=6
VP=int32(*_u8(a,uint32(b0+E2)))
*_u8(a,uint32(bZ+E2))=uint8(VP)
E3=7
VQ=int32(*_u8(a,uint32(b0+E3)))
*_u8(a,uint32(bZ+E3))=uint8(VQ)
oZ=8
E4=bZ+oZ
E5=EW-oZ
if E5!=0{EW=E5
bZ=E4
b0=b0+oZ
goto i3
}
gk=E4
P:c4=gk
c5=gk-gj
b1=bI-bA
s:if uint32(b1)<3{dU=c4
iN=c5
iO=b1
goto bd
}
o0=3
E6=b1-o0
VR=base.I32_div_u_s(E6,o0)
o1=(VR+1)&o0
if o1!=0{goto i4
}
o3=c4
o4=c5
o5=b1
i5:if uint32(E6)<9{dU=o3
iN=o4
iO=o5
goto bd
}
bv=o3
bw=o4
Fd=o5
i6:VV=int32(*_u8(a,uint32(bw)))
*_u8(a,uint32(bv))=uint8(VV)
Fe=1
VW=int32(*_u8(a,uint32(bw+Fe)))
*_u8(a,uint32(bv+Fe))=uint8(VW)
o6=2
VX=int32(*_u8(a,uint32(bw+o6)))
*_u8(a,uint32(bv+o6))=uint8(VX)
Ff=3
VY=int32(*_u8(a,uint32(bw+Ff)))
*_u8(a,uint32(bv+Ff))=uint8(VY)
Fg=4
VZ=int32(*_u8(a,uint32(bw+Fg)))
*_u8(a,uint32(bv+Fg))=uint8(VZ)
Fh=5
V0=int32(*_u8(a,uint32(bw+Fh)))
*_u8(a,uint32(bv+Fh))=uint8(V0)
Fi=6
V1=int32(*_u8(a,uint32(bw+Fi)))
*_u8(a,uint32(bv+Fi))=uint8(V1)
Fj=7
V2=int32(*_u8(a,uint32(bw+Fj)))
*_u8(a,uint32(bv+Fj))=uint8(V2)
Fk=8
V3=int32(*_u8(a,uint32(bw+Fk)))
*_u8(a,uint32(bv+Fk))=uint8(V3)
Fl=9
V4=int32(*_u8(a,uint32(bw+Fl)))
*_u8(a,uint32(bv+Fl))=uint8(V4)
Fm=10
V5=int32(*_u8(a,uint32(bw+Fm)))
*_u8(a,uint32(bv+Fm))=uint8(V5)
Fn=11
V6=int32(*_u8(a,uint32(bw+Fn)))
*_u8(a,uint32(bv+Fn))=uint8(V6)
o7=12
Fo=bv+o7
Fp=bw+o7
o8=Fd-o7
if uint32(o6)<uint32(o8){bv=Fo
bw=Fp
Fd=o8
goto i6
}
dU=Fo
iN=Fp
iO=o8
bd:if iO==0{b2=cB
cC=dS
cD=dT
b3=dU
goto l
}
V7=int32(*_u8(a,uint32(iN)))
*_u8(a,uint32(dU))=uint8(V7)
if iO==2{goto iV
}
b2=cB
cC=dS
cD=dT
b3=dU+1
goto l
be:dQ=int32(*_u16(a,uint32(DS)+2))
gi=DT&15
if uint32(gi)<=uint32(eY){goto i7
}
Ve=int32(*_u8(a,uint32(dP)))
DU=int32(int64(Ve<<(uint(eY)%32))+int64(ou))
ov=eY+8
if uint32(gi)<=uint32(ov){ow=ov
iK=DU
cB=dP+1
goto bf
}
Vf=int32(*_u8(a,uint32(dP)+1))
ow=eY+16
iK=int32(int64(Vf<<(uint(ov)%32))+int64(DU))
cB=dP+2
bf:DV= -1
dR=iK&int32(int64(DV<<(uint(gi)%32))^int64(DV))
dS=ow-gi
dT=int32(uint32(iK)>>(uint(gi)%32))
gj=dQ+dR
DW=ae-(gd+(iC-bt))
if uint32(gj)<=uint32(DW){goto iW
}
bA=gj-DW
if uint32(bA)<=uint32(U5){goto bc
}
Vg= *_i32(a,uint32(bu)+uint32(_consts[65]))
if Vg==0{goto bc
}
ox=cB
oy=dS
oz=dT
oA=8812818
goto aE
c6:U8=int32(*_u8(a,uint32(gf)+2))
*_u8(a,uint32(ae))=uint8(U8)
b2=c3
cC=bS
cD=cA
b3=ae+1
goto l
c7:DA=int32(*_u16(a,uint32(gf)+2))
gg=iG&15
if gg==0{goto i8
}
if uint32(gg)<=uint32(bS){goto i9
}
U9=int32(*_u8(a,uint32(c3)))
DB=c3+1
on=int32(int64(U9<<(uint(bS)%32))+int64(cA))
DC=bS+8
ja:DD= -1
bI=on&int32(int64(DD<<(uint(gg)%32))^int64(DD))+DA
gh=DB
eX=DC-gg
oo=int32(uint32(on)>>(uint(gg)%32))
jb:if uint32(eX)<=14{goto jc
}
op=oo
dP=gh
DE=eX
jd:iH=Dv+op&int32(int64(iF<<(uint(U1)%32))^int64(iF))<<2
DF=int32(*_u8(a,uint32(iH)+1))
DG=DE-DF
DH=int32(uint32(op)>>(uint(DF)%32))
oq=int32(*_u8(a,uint32(iH)))
if oq&16!=0{DS=iH
DT=oq
eY=DG
ou=DH
goto be
}
DI=iH
or=oq
os=DG
iI=DH
je:if or&64==0{goto jf
}
ox=dP
oy=os
oz=iI
oA=8984700
goto aE
i8:bI=DA
gh=c3
eX=bS
oo=cA
goto jb
i9:DB=c3
on=cA
DC=bS
goto ja
jc:Va=int32(*_u8(a,uint32(gh)))
Vb=int32(*_u8(a,uint32(gh)+1))
op=int32(int64(int32(int64(Va<<(uint(eX)%32))+int64(oo)))+int64(Vb<<(uint(eX+8)%32)))
dP=gh+2
DE=eX|16
goto jd
jf:Vc=int32(*_u16(a,uint32(DI)+2))
DJ=2
DK= -1
iJ=Dv+Vc<<(uint(DJ)%32)+iI&int32(int64(DK<<(uint(or)%32))^int64(DK))<<(uint(DJ)%32)
DL=int32(*_u8(a,uint32(iJ)+1))
DM=os-DL
DN=int32(uint32(iI)>>(uint(DL)%32))
ot=int32(*_u8(a,uint32(iJ)))
if ot&16==0{DI=iJ
or=ot
os=DM
iI=DN
goto je
}
DS=iJ
DT=ot
eY=DM
ou=DN
goto be
c8:Vd=int32(*_u16(a,uint32(gf)+2))
DO=2
DP= -1
DQ=Dw+Vd<<(uint(DO)%32)+cA&int32(int64(DP<<(uint(iG)%32))^int64(DP))<<(uint(DO)%32)
DR=int32(*_u8(a,uint32(DQ)+1))
gf=DQ
bS=bS-DR
cA=int32(uint32(cA)>>(uint(DR)%32))
goto c5
i7:ow=eY
iK=ou
cB=dP
goto bf
iY:D1=c2+(oj-bA)
if uint32(bI)<=uint32(bA){goto jg
}
D2=bA&7
if D2!=0{goto jh
}
D6=bA
oF=ae
D7=D1
ji:if 4294967288<uint32(bt-(dR+iE+dQ)+ae){gk=oF
goto P
}
D8=D6
bT=oF
bU=D7
jj:Vi=int32(*_u8(a,uint32(bU)))
*_u8(a,uint32(bT))=uint8(Vi)
D9=1
Vj=int32(*_u8(a,uint32(bU+D9)))
*_u8(a,uint32(bT+D9))=uint8(Vj)
Ea=2
Vk=int32(*_u8(a,uint32(bU+Ea)))
*_u8(a,uint32(bT+Ea))=uint8(Vk)
Eb=3
Vl=int32(*_u8(a,uint32(bU+Eb)))
*_u8(a,uint32(bT+Eb))=uint8(Vl)
Ec=4
Vm=int32(*_u8(a,uint32(bU+Ec)))
*_u8(a,uint32(bT+Ec))=uint8(Vm)
Ed=5
Vn=int32(*_u8(a,uint32(bU+Ed)))
*_u8(a,uint32(bT+Ed))=uint8(Vn)
Ee=6
Vo=int32(*_u8(a,uint32(bU+Ee)))
*_u8(a,uint32(bT+Ee))=uint8(Vo)
Ef=7
Vp=int32(*_u8(a,uint32(bU+Ef)))
*_u8(a,uint32(bT+Ef))=uint8(Vp)
oG=8
Eg=bT+oG
Eh=D8-oG
if Eh!=0{D8=Eh
bT=Eg
bU=bU+oG
goto jj
}
gk=Eg
goto P
jg:c4=ae
c5=D1
b1=bI
goto s
jh:oB=ae+Do-dR-dQ
oC=ae
D3=D2
jk:Vh=int32(*_u8(a,uint32(oB+iD)))
*_u8(a,uint32(oC))=uint8(Vh)
oD=1
oE=oB+oD
D4=oC+oD
D5=D3-oD
if D5!=0{oB=oE
oC=D4
D3=D5
goto jk
}
D6=0-oE
oF=D4
D7=oE+iD
goto ji
iZ:Ei=c2+(bz+oj-bA)
iL=bA-bz
if uint32(bI)<=uint32(iL){goto jl
}
Ej=iL&7
if Ej!=0{goto jm
}
En=iL
oL=ae
Eo=Ei
jn:if uint32(Du-(dR+iE+dQ)+ae)<=4294967288{goto jo
}
iM=oL
jp:oN=bI-iL
if uint32(oN)<=uint32(bz){goto jq
}
if Dq==0{goto jr
}
Ez=Dq
oO=iM
oP=c2
js:Vz=int32(*_u8(a,uint32(oP)))
*_u8(a,uint32(oO))=uint8(Vz)
oQ=1
EA=oO+oQ
EB=oP+oQ
EC=Ez-oQ
if EC!=0{Ez=EC
oO=EA
oP=EB
goto js
}
oR=EA
ED=EB
EE=bz& -8
jt:if 8<=uint32(bz){goto ju
}
oT=oR
jv:c4=oT
c5=oT-gj
b1=oN-bz
goto s
jl:c4=ae
c5=Ei
b1=bI
goto s
jm:oH=ae+(Du-iC-gd)-dR-dQ
oI=ae
Ek=Ej
jw:Vq=int32(*_u8(a,uint32(oH+iD)))
*_u8(a,uint32(oI))=uint8(Vq)
oJ=1
oK=oH+oJ
El=oI+oJ
Em=Ek-oJ
if Em!=0{oH=oK
oI=El
Ek=Em
goto jw
}
En=0-oK
oL=El
Eo=oK+iD
goto jn
jo:Ep=En
bV=oL
bW=Eo
jx:Vr=int32(*_u8(a,uint32(bW)))
*_u8(a,uint32(bV))=uint8(Vr)
Eq=1
Vs=int32(*_u8(a,uint32(bW+Eq)))
*_u8(a,uint32(bV+Eq))=uint8(Vs)
Er=2
Vt=int32(*_u8(a,uint32(bW+Er)))
*_u8(a,uint32(bV+Er))=uint8(Vt)
Es=3
Vu=int32(*_u8(a,uint32(bW+Es)))
*_u8(a,uint32(bV+Es))=uint8(Vu)
Et=4
Vv=int32(*_u8(a,uint32(bW+Et)))
*_u8(a,uint32(bV+Et))=uint8(Vv)
Eu=5
Vw=int32(*_u8(a,uint32(bW+Eu)))
*_u8(a,uint32(bV+Eu))=uint8(Vw)
Ev=6
Vx=int32(*_u8(a,uint32(bW+Ev)))
*_u8(a,uint32(bV+Ev))=uint8(Vx)
Ew=7
Vy=int32(*_u8(a,uint32(bW+Ew)))
*_u8(a,uint32(bV+Ew))=uint8(Vy)
oM=8
Ex=bV+oM
Ey=Ep-oM
if Ey!=0{Ep=Ey
bV=Ex
bW=bW+oM
goto jx
}
iM=Ex
goto jp
jq:c4=iM
c5=c2
b1=oN
goto s
jr:oR=iM
ED=c2
EE=bz
goto jt
ju:EF=EE
bX=oR
bY=ED
jy:VA=int32(*_u8(a,uint32(bY)))
*_u8(a,uint32(bX))=uint8(VA)
EG=1
VB=int32(*_u8(a,uint32(bY+EG)))
*_u8(a,uint32(bX+EG))=uint8(VB)
EH=2
VC=int32(*_u8(a,uint32(bY+EH)))
*_u8(a,uint32(bX+EH))=uint8(VC)
EI=3
VD=int32(*_u8(a,uint32(bY+EI)))
*_u8(a,uint32(bX+EI))=uint8(VD)
EJ=4
VE=int32(*_u8(a,uint32(bY+EJ)))
*_u8(a,uint32(bX+EJ))=uint8(VE)
EK=5
VF=int32(*_u8(a,uint32(bY+EK)))
*_u8(a,uint32(bX+EK))=uint8(VF)
EL=6
VG=int32(*_u8(a,uint32(bY+EL)))
*_u8(a,uint32(bX+EL))=uint8(VG)
EM=7
VH=int32(*_u8(a,uint32(bY+EM)))
*_u8(a,uint32(bX+EM))=uint8(VH)
oS=8
EN=bX+oS
EO=EF-oS
if EO!=0{EF=EO
bX=EN
bY=bY+oS
goto jy
}
oT=EN
goto jv
i0:c4=ae
c5=EP
b1=bI
goto s
i1:oU=ae+Do-dR-dQ
oV=ae
ER=EQ
jz:VI=int32(*_u8(a,uint32(oU+Dp)))
*_u8(a,uint32(oV))=uint8(VI)
oW=1
oX=oU+oW
ES=oV+oW
ET=ER-oW
if ET!=0{oU=oX
oV=ES
ER=ET
goto jz
}
EU=0-oX
oY=ES
EV=oX+Dp
goto i2
i4:E7=o1
gl=c4
gm=c5
jA:VS=int32(*_u8(a,uint32(gm)))
*_u8(a,uint32(gl))=uint8(VS)
o2=1
VT=int32(*_u8(a,uint32(gm+o2)))
*_u8(a,uint32(gl+o2))=uint8(VT)
E8=2
VU=int32(*_u8(a,uint32(gm+E8)))
*_u8(a,uint32(gl+E8))=uint8(VU)
E9=3
Fa=gl+E9
Fb=gm+E9
Fc=E7-o2
if Fc!=0{E7=Fc
gl=Fa
gm=Fb
goto jA
}
o3=Fa
o4=Fb
o5=b1-o1*3
goto i5
iI:gq=gc
eZ=eV
dV=c0
b4=FJ
ph=FI
e0=eU
goto iL
iK:pg=1
FO=pf+pg
if FO!=pg{iS=iS+8
iT=iT+pg
FK=iU
pf=FO
goto iJ
}
H9=iU
goto at
iM:F6=FP
F7=0
gr=gq
F8=eZ
gs=dV
F9=pi
iY=b4
Ga=e0
goto iR
iN:F1=gq
F2=eZ
F3=dV
F4=FV
pl=FU
F5=e0
goto iQ
iP:pk=1
F0=pj+pk
if F0!=pk{iV=iV+8
iW=iW+pk
FW=iX
pj=F0
goto iO
}
H8=iX
goto au
iS:Gb=16205
*_i32(a,uint32(R)+4)=Gb
aP=Q
aQ=cv
o=Gb
q=iZ
aR=R
r=gr
s=i0
t=gs
ai=c1
P=cw
aj=cx
ak=bt
aS=dG
aT=cy
aU=dH
aV=dI
aW=dJ
aX=dK
aY=dL
aZ=cz
a0=dM
a1=dN
a2=dO
e=aP
k=aQ
F=o
d=q
b=aR
c=r
g=s
f=t
j=ai
l=P
i=aj
n=ak
a4=aS
h=aT
E=aU
al=aV
O=aW
z=aX
am=aY
p=aZ
a5=a0
aH=a1
a6=a2
goto a
iT:Gc=16191
*_i32(a,uint32(R)+4)=Gc
*_i32(a,uint32(R)+uint32(_consts[58]))= -1
aP=Q
aQ=cv
o=Gc
q=iZ
aR=R
r=gr
s=i0
t=gs
ai=c1
P=cw
aj=cx
ak=bt
aS=dG
aT=cy
aU=dH
aV=dI
aW=dJ
aX=dK
aY=dL
aZ=cz
a0=dM
a1=dN
a2=dO
e=aP
k=aQ
F=o
d=q
b=aR
c=r
g=s
f=t
j=ai
l=P
i=aj
n=ak
a4=aS
h=aT
E=aU
al=aV
O=aW
z=aX
am=aY
p=aZ
a5=a0
aH=a1
a6=a2
goto a
iU: *_i32(a,uint32(R)+4)=16209
*_i32(a,uint32(Q)+24)=8984576
Wl= *_i32(a,uint32(R)+4)
aP=Q
aQ=cv
o=Wl
q=iZ
aR=R
r=gr
s=i0
t=gs
ai=c1
P=cw
aj=cx
ak=bt
aS=dG
aT=cy
aU=dH
aV=dI
aW=dJ
aX=dK
aY=dL
aZ=cz
a0=dM
a1=dN
a2=dO
e=aP
k=aQ
F=o
d=q
b=aR
c=r
g=s
f=t
j=ai
l=P
i=aj
n=ak
a4=aS
h=aT
E=aU
al=aV
O=aW
z=aX
am=aY
p=aZ
a5=a0
aH=a1
a6=a2
goto a
cY:Wm= *_i32(a,uint32(b5)+68)
Gv=Wm
Gw=e1
Gx=gt
Gy=gu
Gz=dW
goto c1
cZ:if dW==0{H7=gu
goto av
}
i2=e1
i3=gt
Gn=gu
pu=1-dW
jB:Wn=int32(*_u8(a,uint32(i3)))
pv=int32(int64(Wn<<(uint(i2)%32))+int64(Gn))
Go=i2+8
if uint32(c6)<=uint32(Go){goto jC
}
pw=1
Gp=pu+pw
if Gp!=pw{i2=Go
i3=i3+pw
Gn=pv
pu=Gp
goto jB
}
H7=pv
goto av
jC:Gq=i2+8
Gr=i3+1
px=pv
Gs=0-pu
goto c0
cN:gE=i4
e4=gx
dX=e3
b6=GD
pK=GC
e5=gw
goto cQ
cP:pJ=1
GI=pI+pJ
if GI!=pJ{i5=i5+8
i6=i6+pJ
GE=i7
pI=GI
goto cO
}
H6=i7
goto aw
cR:Ws= *_i32(a,uint32(bf)+uint32(_consts[58]))
pP=pL
G1=GJ
pQ=gE
G2=e4
pR=dX
jb=b6
G3=e5
G4=Ws
goto cW
cS:GV=gE
GW=e4
GX=dX
GY=GP
pO=GO
GZ=e5
goto cV
cU:pN=1
GU=pM+pN
if GU!=pN{i8=i8+8
i9=i9+pN
pM=GU
GQ=ja
goto cT
}
H5=ja
goto ax
cX: *_i32(a,uint32(bf)+4)=16209
*_i32(a,uint32(e2)+24)=8984700
Wx= *_i32(a,uint32(bf)+4)
aP=e2
aQ=gv
o=Wx
q=G5
aR=bf
r=pQ
s=G6
t=pR
ai=gy
P=gz
aj=gA
ak=gB
aS=py
aT=gC
aU=pz
aV=pA
aW=pB
aX=pC
aY=pD
aZ=gD
a0=pE
a1=pF
a2=pG
e=aP
k=aQ
F=o
d=q
b=aR
c=r
g=s
f=t
j=ai
l=P
i=aj
n=ak
a4=aS
h=aT
E=aU
al=aV
O=aW
z=aX
am=aY
p=aZ
a5=a0
aH=a1
a6=a2
goto a
cL:if uint32(e6)<uint32(c8){goto jD
}
Hk=e6
Hl=gF
p3=gG
Hm=dY
jE:Wz= *_i32(a,uint32(c7)+uint32(_consts[58]))
*_i32(a,uint32(c7)+uint32(_consts[58]))=Wz+c8
WA= *_i32(a,uint32(c7)+72)
Hn= -1
*_i32(a,uint32(c7)+72)=WA+p3&int32(int64(Hn<<(uint(c8)%32))^int64(Hn))
Ho=Hk-c8
Hp=Hl
Hq=int32(uint32(p3)>>(uint(c8)%32))
Hr=Hm
goto cM
jD:if dY==0{H4=gG
goto ay
}
jc=e6
jd=gF
Hh=gG
p0=1-dY
jF:Wy=int32(*_u8(a,uint32(jd)))
p1=int32(int64(Wy<<(uint(jc)%32))+int64(Hh))
Hi=jc+8
if uint32(c8)<=uint32(Hi){goto jG
}
p2=1
Hj=p0+p2
if Hj!=p2{jc=Hi
jd=jd+p2
Hh=p1
p0=Hj
goto jF
}
H4=p1
goto ay
jG:Hk=jc+8
Hl=jd+1
p3=p1
Hm=0-p0
goto jE
cC:gP=p4-HE
WB= *_i32(a,uint32(aE)+48)
if uint32(gP)<=uint32(WB){goto jH
}
WC= *_i32(a,uint32(aE)+uint32(_consts[65]))
if WC!=0{*_i32(a,uint32(aE)+4)=16209
*_i32(a,uint32(e7)+24)=8812818
WD= *_i32(a,uint32(aE)+4)
aP=e7
aQ=gH
o=WD
q=gI
aR=aE
r=gJ
s=gK
t=gL
ai=e8
P=gM
aj=dZ
ak=e9
aS=je
aT=gN
aU=jf
aV=jg
aW=jh
aX=ji
aY=jj
aZ=gO
a0=jk
a1=jl
a2=jm
e=aP
k=aQ
F=o
d=q
b=aR
c=r
g=s
f=t
j=ai
l=P
i=aj
n=ak
a4=aS
h=aT
E=aU
al=aV
O=aW
z=aX
am=aY
p=aZ
a5=a0
aH=a1
a6=a2
goto a
}
jH:p5= *_i32(a,uint32(aE)+52)
if uint32(p5)<uint32(gP){goto jI
}
WG= *_i32(a,uint32(aE)+56)
p6=gP
HG=WG+(p5-gP)
jJ:p7= *_i32(a,uint32(aE)+68)
if uint32(p6)<uint32(p7){goto jK
}
HH=p7
jL:p8=HG
HJ=p7
p9=HH
goto cD
jI:WE= *_i32(a,uint32(aE)+56)
WF= *_i32(a,uint32(aE)+44)
HF=gP-p5
p6=HF
HG=WE+(WF-HF)
goto jJ
jK:HH=p6
goto jL
cE:d0=p9
goto cF
cG:HP=p8
HQ=d0
qd=e8
goto cI
cJ:b7=HP
HR=HQ
b8=qd
jM:WI=int32(*_u8(a,uint32(b7)))
*_u8(a,uint32(b8))=uint8(WI)
HS=1
WJ=int32(*_u8(a,uint32(b7+HS)))
*_u8(a,uint32(b8+HS))=uint8(WJ)
HT=2
WK=int32(*_u8(a,uint32(b7+HT)))
*_u8(a,uint32(b8+HT))=uint8(WK)
HU=3
WL=int32(*_u8(a,uint32(b7+HU)))
*_u8(a,uint32(b8+HU))=uint8(WL)
HV=4
WM=int32(*_u8(a,uint32(b7+HV)))
*_u8(a,uint32(b8+HV))=uint8(WM)
HW=5
WN=int32(*_u8(a,uint32(b7+HW)))
*_u8(a,uint32(b8+HW))=uint8(WN)
HX=6
WO=int32(*_u8(a,uint32(b7+HX)))
*_u8(a,uint32(b8+HX))=uint8(WO)
HY=7
WP=int32(*_u8(a,uint32(b7+HY)))
*_u8(a,uint32(b8+HY))=uint8(WP)
qe=8
HZ=b8+qe
H0=HR-qe
if H0!=0{b7=b7+qe
HR=H0
b8=HZ
goto jM
}
qf=HZ
goto cK
cy: *_i32(a,uint32(Ie)+16)=0
goto cz
aq: *_i32(a,uint32(b)+4)=16186
*_i32(a,uint32(b)+68)=0
jB=qE
aF=Jl
jC=qF
d4=Jm
goto V
cu:bx=jp
goto cv
cw:jq= *_i32(a,uint32(b)+36)
if jq==0{js=jo
goto Q
}
Ij= *_i32(a,uint32(jq)+16)
if Ij==0{js=jo
goto Q
}
qG= *_i32(a,uint32(jq)+24)
WT= *_i32(a,uint32(jq)+20)
jr=WT-jp
if uint32(qG)<=uint32(jr){js=jo
goto Q
}
if uint32(qG)<uint32(jr+bx){goto jN
}
qH=bx
jO:if qH!=0{goto jP
}
jQ:WU= *_i32(a,uint32(b)+20)
js=WU
Q:if js&512==0{goto bg
}
WV=int32(*_u8(a,uint32(b)+12))
if WV&4==0{goto bg
}
WW= *_i32(a,uint32(b)+28)
cE=0
if a3==cE{goto jR
}
jt=WW^ -1
if 23<=uint32(bx){goto jS
}
qN=a3
jz=bx
qO=jt
jT:if 8<=uint32(jz){goto jU
}
da=qN
db=jz
jA=qO
jV:if db==0{dc=jA
goto m
}
X9=int32(*_u8(a,uint32(da)))
Ya= *_i32(a,uint32((X9^jA)&255<<2)+uint32(_consts[60]))
qR=Ya^int32(uint32(jA)>>8)
if db==1{dc=qR
goto m
}
Yb=int32(*_u8(a,uint32(da)+1))
Jh=2
Yc= *_i32(a,uint32((Yb^qR)&255<<(uint(Jh)%32))+uint32(_consts[60]))
qS=Yc^int32(uint32(qR)>>8)
if db==Jh{dc=qS
goto m
}
Yd=int32(*_u8(a,uint32(da)+2))
Ye= *_i32(a,uint32((Yd^qS)&255<<2)+uint32(_consts[60]))
qT=Ye^int32(uint32(qS)>>8)
if db==3{dc=qT
goto m
}
Yf=int32(*_u8(a,uint32(da)+3))
Yg= *_i32(a,uint32((Yf^qT)&255<<2)+uint32(_consts[60]))
qU=Yg^int32(uint32(qT)>>8)
if db==4{dc=qU
goto m
}
Yh=int32(*_u8(a,uint32(da)+4))
Yi= *_i32(a,uint32((Yh^qU)&255<<2)+uint32(_consts[60]))
qV=Yi^int32(uint32(qU)>>8)
if db==5{dc=qV
goto m
}
Yj=int32(*_u8(a,uint32(da)+5))
Yk= *_i32(a,uint32((Yj^qV)&255<<2)+uint32(_consts[60]))
qW=Yk^int32(uint32(qV)>>8)
if db==6{dc=qW
goto m
}
Yl=int32(*_u8(a,uint32(da)+6))
Ym= *_i32(a,uint32((Yl^qW)&255<<2)+uint32(_consts[60]))
dc=Ym^int32(uint32(qW)>>8)
m:Ji=dc^ -1
jW: *_i32(a,uint32(b)+28)=Ji
bg:Yn= *_i32(a,uint32(b)+68)
Jj=Yn-bx
*_i32(a,uint32(b)+68)=Jj
Jk=Jj
qX=bx+a3
qY=fa-bx
goto cx
jN:qH=qG-jr
goto jO
jP:base.MemoryCopy(m,jr+Ij,a3,qH)
goto jQ
jR:Ji=0
goto jW
jS:if a3&3==0{d1=a3
fb=bx
fc=jt
goto x
}
WX=int32(*_u8(a,uint32(a3)))
WY= *_i32(a,uint32((WX^jt)&255<<2)+uint32(_consts[60]))
qI=WY^int32(uint32(jt)>>8)
Ik=1
Il=a3+Ik
Im=bx-Ik
if Im==0{goto bh
}
if Il&3==0{goto bh
}
WZ=int32(*_u8(a,uint32(a3)+1))
qJ=2
W0= *_i32(a,uint32((WZ^qI)&255<<(uint(qJ)%32))+uint32(_consts[60]))
qK=W0^int32(uint32(qI)>>8)
In=a3+qJ
Io=bx-qJ
if Io==0{goto bi
}
if In&3==0{goto bi
}
W1=int32(*_u8(a,uint32(a3)+2))
W2= *_i32(a,uint32((W1^qK)&255<<2)+uint32(_consts[60]))
qL=W2^int32(uint32(qK)>>8)
Ip=3
Iq=a3+Ip
Ir=bx-Ip
if Ir==0{goto bj
}
if Iq&3==0{goto bj
}
W3=int32(*_u8(a,uint32(a3)+3))
W4= *_i32(a,uint32((W3^qL)&255<<2)+uint32(_consts[60]))
Is=4
d1=a3+Is
fb=bx-Is
fc=W4^int32(uint32(qL)>>8)
x:qM=base.I32_div_u_s(fb,int32(20))
It=qM-1
if It==0{goto jX
}
Iu=fc
d2=d1
Iv=cE
Iw=cE
Ix=cE
Iy=cE
Iz=It
jY:W5= *_i32(a,uint32(d2))
ju=W5^Iu
gQ=22
bg=1020
W6= *_i32(a,uint32(int32(uint32(ju)>>(uint(gQ)%32))&bg)+uint32(_consts[61]))
gR=14
W7= *_i32(a,uint32(int32(uint32(ju)>>(uint(gR)%32))&bg)+uint32(_consts[62]))
gS=6
W8= *_i32(a,uint32(int32(uint32(ju)>>(uint(gS)%32))&bg)+uint32(_consts[63]))
gT=255
gU=2
W9= *_i32(a,uint32(ju&gT<<(uint(gU)%32))+uint32(_consts[64]))
IA=W6^(W7^(W8^W9))
Xa= *_i32(a,uint32(d2+16))
jv=Xa^Iy
Xb= *_i32(a,uint32(int32(uint32(jv)>>(uint(gQ)%32))&bg)+uint32(_consts[61]))
Xc= *_i32(a,uint32(int32(uint32(jv)>>(uint(gR)%32))&bg)+uint32(_consts[62]))
Xd= *_i32(a,uint32(int32(uint32(jv)>>(uint(gS)%32))&bg)+uint32(_consts[63]))
Xe= *_i32(a,uint32(jv&gT<<(uint(gU)%32))+uint32(_consts[64]))
IB=Xb^(Xc^(Xd^Xe))
Xf= *_i32(a,uint32(d2+12))
jw=Xf^Ix
Xg= *_i32(a,uint32(int32(uint32(jw)>>(uint(gQ)%32))&bg)+uint32(_consts[61]))
Xh= *_i32(a,uint32(int32(uint32(jw)>>(uint(gR)%32))&bg)+uint32(_consts[62]))
Xi= *_i32(a,uint32(int32(uint32(jw)>>(uint(gS)%32))&bg)+uint32(_consts[63]))
Xj= *_i32(a,uint32(jw&gT<<(uint(gU)%32))+uint32(_consts[64]))
IC=Xg^(Xh^(Xi^Xj))
Xk= *_i32(a,uint32(d2+8))
jx=Xk^Iv
Xl= *_i32(a,uint32(int32(uint32(jx)>>(uint(gQ)%32))&bg)+uint32(_consts[61]))
Xm= *_i32(a,uint32(int32(uint32(jx)>>(uint(gR)%32))&bg)+uint32(_consts[62]))
Xn= *_i32(a,uint32(int32(uint32(jx)>>(uint(gS)%32))&bg)+uint32(_consts[63]))
Xo= *_i32(a,uint32(jx&gT<<(uint(gU)%32))+uint32(_consts[64]))
ID=Xl^(Xm^(Xn^Xo))
Xp= *_i32(a,uint32(d2+4))
jy=Xp^Iw
Xq= *_i32(a,uint32(int32(uint32(jy)>>(uint(gQ)%32))&bg)+uint32(_consts[61]))
Xr= *_i32(a,uint32(int32(uint32(jy)>>(uint(gR)%32))&bg)+uint32(_consts[62]))
Xs= *_i32(a,uint32(int32(uint32(jy)>>(uint(gS)%32))&bg)+uint32(_consts[63]))
Xt= *_i32(a,uint32(jy&gT<<(uint(gU)%32))+uint32(_consts[64]))
IE=Xq^(Xr^(Xs^Xt))
IF=Iz-1
if IF!=0{Iu=IA
d2=d2+20
Iv=ID
Iw=IE
Ix=IC
Iy=IB
Iz=IF
goto jY
}
IG=20
d3=d1+qM*IG-IG
IH=IA
II=ID
IJ=IE
IK=IC
IL=IB
jZ:Xu= *_i32(a,uint32(d3)+16)
Xv= *_i32(a,uint32(d3)+12)
Xw= *_i32(a,uint32(d3)+8)
Xx= *_i32(a,uint32(d3)+4)
Xy= *_i32(a,uint32(d3))
IM=Xy^IH
ar=8
as=255
at=2
Xz= *_i32(a,uint32(IM&as<<(uint(at)%32))+uint32(_consts[60]))
IN=int32(uint32(IM)>>(uint(ar)%32))^Xz
XA= *_i32(a,uint32(IN&as<<(uint(at)%32))+uint32(_consts[60]))
IO=int32(uint32(IN)>>(uint(ar)%32))^XA
XB= *_i32(a,uint32(IO&as<<(uint(at)%32))+uint32(_consts[60]))
IP=int32(uint32(IO)>>(uint(ar)%32))^XB
XC= *_i32(a,uint32(IP&as<<(uint(at)%32))+uint32(_consts[60]))
IQ=Xx^(XC^IJ)^int32(uint32(IP)>>(uint(ar)%32))
XD= *_i32(a,uint32(IQ&as<<(uint(at)%32))+uint32(_consts[60]))
IR=int32(uint32(IQ)>>(uint(ar)%32))^XD
XE= *_i32(a,uint32(IR&as<<(uint(at)%32))+uint32(_consts[60]))
IS=int32(uint32(IR)>>(uint(ar)%32))^XE
XF= *_i32(a,uint32(IS&as<<(uint(at)%32))+uint32(_consts[60]))
IT=int32(uint32(IS)>>(uint(ar)%32))^XF
XG= *_i32(a,uint32(IT&as<<(uint(at)%32))+uint32(_consts[60]))
IU=Xw^(XG^II)^int32(uint32(IT)>>(uint(ar)%32))
XH= *_i32(a,uint32(IU&as<<(uint(at)%32))+uint32(_consts[60]))
IV=int32(uint32(IU)>>(uint(ar)%32))^XH
XI= *_i32(a,uint32(IV&as<<(uint(at)%32))+uint32(_consts[60]))
IW=int32(uint32(IV)>>(uint(ar)%32))^XI
XJ= *_i32(a,uint32(IW&as<<(uint(at)%32))+uint32(_consts[60]))
IX=int32(uint32(IW)>>(uint(ar)%32))^XJ
XK= *_i32(a,uint32(IX&as<<(uint(at)%32))+uint32(_consts[60]))
IY=Xv^(XK^IK)^int32(uint32(IX)>>(uint(ar)%32))
XL= *_i32(a,uint32(IY&as<<(uint(at)%32))+uint32(_consts[60]))
IZ=int32(uint32(IY)>>(uint(ar)%32))^XL
XM= *_i32(a,uint32(IZ&as<<(uint(at)%32))+uint32(_consts[60]))
I0=int32(uint32(IZ)>>(uint(ar)%32))^XM
XN= *_i32(a,uint32(I0&as<<(uint(at)%32))+uint32(_consts[60]))
I1=int32(uint32(I0)>>(uint(ar)%32))^XN
XO= *_i32(a,uint32(I1&as<<(uint(at)%32))+uint32(_consts[60]))
I2=Xu^(XO^IL)^int32(uint32(I1)>>(uint(ar)%32))
XP= *_i32(a,uint32(I2&as<<(uint(at)%32))+uint32(_consts[60]))
I3=int32(uint32(I2)>>(uint(ar)%32))^XP
XQ= *_i32(a,uint32(I3&as<<(uint(at)%32))+uint32(_consts[60]))
I4=int32(uint32(I3)>>(uint(ar)%32))^XQ
XR= *_i32(a,uint32(I4&as<<(uint(at)%32))+uint32(_consts[60]))
I5=int32(uint32(I4)>>(uint(ar)%32))^XR
XS= *_i32(a,uint32(I5&as<<(uint(at)%32))+uint32(_consts[60]))
qN=d3+20
jz=fb+qM*-20
qO=int32(uint32(I5)>>(uint(ar)%32))^XS
goto jT
bh:d1=Il
fb=Im
fc=qI
goto x
bi:d1=In
fb=Io
fc=qK
goto x
bj:d1=Iq
fb=Ir
fc=qL
goto x
jX:d3=d1
IH=fc
II=cE
IJ=cE
IK=cE
IL=cE
goto jZ
jU:b9=qN
I6=jz
qP=qO
j0:XT=int32(*_u8(a,uint32(b9)))
c9=255
cF=2
XU= *_i32(a,uint32((XT^qP)&c9<<(uint(cF)%32))+uint32(_consts[60]))
ca=8
I7=XU^int32(uint32(qP)>>(uint(ca)%32))
XV=int32(*_u8(a,uint32(b9+1)))
XW= *_i32(a,uint32((XV^I7)&c9<<(uint(cF)%32))+uint32(_consts[60]))
I8=int32(uint32(I7)>>(uint(ca)%32))^XW
XX=int32(*_u8(a,uint32(b9+cF)))
XY= *_i32(a,uint32((XX^I8)&c9<<(uint(cF)%32))+uint32(_consts[60]))
I9=int32(uint32(I8)>>(uint(ca)%32))^XY
XZ=int32(*_u8(a,uint32(b9+3)))
X0= *_i32(a,uint32((XZ^I9)&c9<<(uint(cF)%32))+uint32(_consts[60]))
Ja=int32(uint32(I9)>>(uint(ca)%32))^X0
X1=int32(*_u8(a,uint32(b9+4)))
X2= *_i32(a,uint32((X1^Ja)&c9<<(uint(cF)%32))+uint32(_consts[60]))
Jb=int32(uint32(Ja)>>(uint(ca)%32))^X2
X3=int32(*_u8(a,uint32(b9+5)))
X4= *_i32(a,uint32((X3^Jb)&c9<<(uint(cF)%32))+uint32(_consts[60]))
Jc=int32(uint32(Jb)>>(uint(ca)%32))^X4
X5=int32(*_u8(a,uint32(b9+6)))
X6= *_i32(a,uint32((X5^Jc)&c9<<(uint(cF)%32))+uint32(_consts[60]))
Jd=int32(uint32(Jc)>>(uint(ca)%32))^X6
Je=7
X7=int32(*_u8(a,uint32(b9+Je)))
X8= *_i32(a,uint32((X7^Jd)&c9<<(uint(cF)%32))+uint32(_consts[60]))
Jf=int32(uint32(Jd)>>(uint(ca)%32))^X8
Jg=b9+ca
qQ=I6-ca
if uint32(Je)<uint32(qQ){b9=Jg
I6=qQ
qP=Jf
goto j0
}
da=Jg
db=qQ
jA=Jf
goto jV
ct:if d4==0{S=e
T=k
U=jB
V=b
W=aF
X=jC
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
qZ=0
j1:q0=int32(*_u8(a,uint32(qZ+aF)))
q1= *_i32(a,uint32(b)+36)
if q1==0{goto R
}
Jn= *_i32(a,uint32(q1)+28)
if Jn==0{goto R
}
q2= *_i32(a,uint32(b)+68)
Yp= *_i32(a,uint32(q1)+32)
if uint32(Yp)<=uint32(q2){goto R
}
*_i32(a,uint32(b)+68)=q2+1
*_u8(a,uint32(Jn+q2))=uint8(q0)
R:bB=qZ+1
if uint32(bB)<uint32(d4){goto j2
}
Jo=0
j3:if Jo!=0{qZ=bB
goto j1
}
Yq=int32(*_u8(a,uint32(b)+21))
if Yq&2==0{goto bk
}
Yr=int32(*_u8(a,uint32(b)+12))
if Yr&4==0{goto bk
}
Ys= *_i32(a,uint32(b)+28)
cG=0
if aF==cG{goto j4
}
jD=Ys^ -1
if 23<=uint32(bB){goto j5
}
q8=aF
jJ=bB
q9=jD
j6:if 8<=uint32(jJ){goto j7
}
de=q8
df=jJ
jK=q9
j8:if df==0{dg=jK
goto n
}
ZF=int32(*_u8(a,uint32(de)))
ZG= *_i32(a,uint32((ZF^jK)&255<<2)+uint32(_consts[60]))
rc=ZG^int32(uint32(jK)>>8)
if df==1{dg=rc
goto n
}
ZH=int32(*_u8(a,uint32(de)+1))
Km=2
ZI= *_i32(a,uint32((ZH^rc)&255<<(uint(Km)%32))+uint32(_consts[60]))
rd=ZI^int32(uint32(rc)>>8)
if df==Km{dg=rd
goto n
}
ZJ=int32(*_u8(a,uint32(de)+2))
ZK= *_i32(a,uint32((ZJ^rd)&255<<2)+uint32(_consts[60]))
re=ZK^int32(uint32(rd)>>8)
if df==3{dg=re
goto n
}
ZL=int32(*_u8(a,uint32(de)+3))
ZM= *_i32(a,uint32((ZL^re)&255<<2)+uint32(_consts[60]))
rf=ZM^int32(uint32(re)>>8)
if df==4{dg=rf
goto n
}
ZN=int32(*_u8(a,uint32(de)+4))
ZO= *_i32(a,uint32((ZN^rf)&255<<2)+uint32(_consts[60]))
rg=ZO^int32(uint32(rf)>>8)
if df==5{dg=rg
goto n
}
ZP=int32(*_u8(a,uint32(de)+5))
ZQ= *_i32(a,uint32((ZP^rg)&255<<2)+uint32(_consts[60]))
rh=ZQ^int32(uint32(rg)>>8)
if df==6{dg=rh
goto n
}
ZR=int32(*_u8(a,uint32(de)+6))
ZS= *_i32(a,uint32((ZR^rh)&255<<2)+uint32(_consts[60]))
dg=ZS^int32(uint32(rh)>>8)
n:Kn=dg^ -1
j9: *_i32(a,uint32(b)+28)=Kn
bk:if q0&255==0{goto ka
}
x=e
G=k
C=l
K=jB
y=b
L=bB+aF
N=jC
D=d4-bB
H=j
A=i
B=n
I=h
J=p
goto b
j2:Jo=q0&255
goto j3
j4:Kn=0
goto j9
j5:if aF&3==0{d5=aF
fd=bB
fe=jD
goto y
}
Yt=int32(*_u8(a,uint32(aF)))
Yu= *_i32(a,uint32((Yt^jD)&255<<2)+uint32(_consts[60]))
q3=Yu^int32(uint32(jD)>>8)
Jp=1
Jq=aF+Jp
Jr=bB-Jp
if Jr==0{goto bl
}
if Jq&3==0{goto bl
}
Yv=int32(*_u8(a,uint32(aF)+1))
q4=2
Yw= *_i32(a,uint32((Yv^q3)&255<<(uint(q4)%32))+uint32(_consts[60]))
q5=Yw^int32(uint32(q3)>>8)
Js=aF+q4
Jt=bB-q4
if Jt==0{goto bm
}
if Js&3==0{goto bm
}
Yx=int32(*_u8(a,uint32(aF)+2))
Yy= *_i32(a,uint32((Yx^q5)&255<<2)+uint32(_consts[60]))
q6=Yy^int32(uint32(q5)>>8)
Ju=3
Jv=aF+Ju
Jw=bB-Ju
if Jw==0{goto bn
}
if Jv&3==0{goto bn
}
Yz=int32(*_u8(a,uint32(aF)+3))
YA= *_i32(a,uint32((Yz^q6)&255<<2)+uint32(_consts[60]))
Jx=4
d5=aF+Jx
fd=bB-Jx
fe=YA^int32(uint32(q6)>>8)
y:q7=base.I32_div_u_s(fd,int32(20))
Jy=q7-1
if Jy==0{goto kb
}
Jz=fe
d6=d5
JA=cG
JB=cG
JC=cG
JD=cG
JE=Jy
kc:YB= *_i32(a,uint32(d6))
jE=YB^Jz
gV=22
bh=1020
YC= *_i32(a,uint32(int32(uint32(jE)>>(uint(gV)%32))&bh)+uint32(_consts[61]))
gW=14
YD= *_i32(a,uint32(int32(uint32(jE)>>(uint(gW)%32))&bh)+uint32(_consts[62]))
gX=6
YE= *_i32(a,uint32(int32(uint32(jE)>>(uint(gX)%32))&bh)+uint32(_consts[63]))
gY=255
gZ=2
YF= *_i32(a,uint32(jE&gY<<(uint(gZ)%32))+uint32(_consts[64]))
JF=YC^(YD^(YE^YF))
YG= *_i32(a,uint32(d6+16))
jF=YG^JD
YH= *_i32(a,uint32(int32(uint32(jF)>>(uint(gV)%32))&bh)+uint32(_consts[61]))
YI= *_i32(a,uint32(int32(uint32(jF)>>(uint(gW)%32))&bh)+uint32(_consts[62]))
YJ= *_i32(a,uint32(int32(uint32(jF)>>(uint(gX)%32))&bh)+uint32(_consts[63]))
YK= *_i32(a,uint32(jF&gY<<(uint(gZ)%32))+uint32(_consts[64]))
JG=YH^(YI^(YJ^YK))
YL= *_i32(a,uint32(d6+12))
jG=YL^JC
YM= *_i32(a,uint32(int32(uint32(jG)>>(uint(gV)%32))&bh)+uint32(_consts[61]))
YN= *_i32(a,uint32(int32(uint32(jG)>>(uint(gW)%32))&bh)+uint32(_consts[62]))
YO= *_i32(a,uint32(int32(uint32(jG)>>(uint(gX)%32))&bh)+uint32(_consts[63]))
YP= *_i32(a,uint32(jG&gY<<(uint(gZ)%32))+uint32(_consts[64]))
JH=YM^(YN^(YO^YP))
YQ= *_i32(a,uint32(d6+8))
jH=YQ^JA
YR= *_i32(a,uint32(int32(uint32(jH)>>(uint(gV)%32))&bh)+uint32(_consts[61]))
YS= *_i32(a,uint32(int32(uint32(jH)>>(uint(gW)%32))&bh)+uint32(_consts[62]))
YT= *_i32(a,uint32(int32(uint32(jH)>>(uint(gX)%32))&bh)+uint32(_consts[63]))
YU= *_i32(a,uint32(jH&gY<<(uint(gZ)%32))+uint32(_consts[64]))
JI=YR^(YS^(YT^YU))
YV= *_i32(a,uint32(d6+4))
jI=YV^JB
YW= *_i32(a,uint32(int32(uint32(jI)>>(uint(gV)%32))&bh)+uint32(_consts[61]))
YX= *_i32(a,uint32(int32(uint32(jI)>>(uint(gW)%32))&bh)+uint32(_consts[62]))
YY= *_i32(a,uint32(int32(uint32(jI)>>(uint(gX)%32))&bh)+uint32(_consts[63]))
YZ= *_i32(a,uint32(jI&gY<<(uint(gZ)%32))+uint32(_consts[64]))
JJ=YW^(YX^(YY^YZ))
JK=JE-1
if JK!=0{Jz=JF
d6=d6+20
JA=JI
JB=JJ
JC=JH
JD=JG
JE=JK
goto kc
}
JL=20
d7=d5+q7*JL-JL
JM=JF
JN=JI
JO=JJ
JP=JH
JQ=JG
kd:Y0= *_i32(a,uint32(d7)+16)
Y1= *_i32(a,uint32(d7)+12)
Y2= *_i32(a,uint32(d7)+8)
Y3= *_i32(a,uint32(d7)+4)
Y4= *_i32(a,uint32(d7))
JR=Y4^JM
au=8
av=255
aw=2
Y5= *_i32(a,uint32(JR&av<<(uint(aw)%32))+uint32(_consts[60]))
JS=int32(uint32(JR)>>(uint(au)%32))^Y5
Y6= *_i32(a,uint32(JS&av<<(uint(aw)%32))+uint32(_consts[60]))
JT=int32(uint32(JS)>>(uint(au)%32))^Y6
Y7= *_i32(a,uint32(JT&av<<(uint(aw)%32))+uint32(_consts[60]))
JU=int32(uint32(JT)>>(uint(au)%32))^Y7
Y8= *_i32(a,uint32(JU&av<<(uint(aw)%32))+uint32(_consts[60]))
JV=Y3^(Y8^JO)^int32(uint32(JU)>>(uint(au)%32))
Y9= *_i32(a,uint32(JV&av<<(uint(aw)%32))+uint32(_consts[60]))
JW=int32(uint32(JV)>>(uint(au)%32))^Y9
Za= *_i32(a,uint32(JW&av<<(uint(aw)%32))+uint32(_consts[60]))
JX=int32(uint32(JW)>>(uint(au)%32))^Za
Zb= *_i32(a,uint32(JX&av<<(uint(aw)%32))+uint32(_consts[60]))
JY=int32(uint32(JX)>>(uint(au)%32))^Zb
Zc= *_i32(a,uint32(JY&av<<(uint(aw)%32))+uint32(_consts[60]))
JZ=Y2^(Zc^JN)^int32(uint32(JY)>>(uint(au)%32))
Zd= *_i32(a,uint32(JZ&av<<(uint(aw)%32))+uint32(_consts[60]))
J0=int32(uint32(JZ)>>(uint(au)%32))^Zd
Ze= *_i32(a,uint32(J0&av<<(uint(aw)%32))+uint32(_consts[60]))
J1=int32(uint32(J0)>>(uint(au)%32))^Ze
Zf= *_i32(a,uint32(J1&av<<(uint(aw)%32))+uint32(_consts[60]))
J2=int32(uint32(J1)>>(uint(au)%32))^Zf
Zg= *_i32(a,uint32(J2&av<<(uint(aw)%32))+uint32(_consts[60]))
J3=Y1^(Zg^JP)^int32(uint32(J2)>>(uint(au)%32))
Zh= *_i32(a,uint32(J3&av<<(uint(aw)%32))+uint32(_consts[60]))
J4=int32(uint32(J3)>>(uint(au)%32))^Zh
Zi= *_i32(a,uint32(J4&av<<(uint(aw)%32))+uint32(_consts[60]))
J5=int32(uint32(J4)>>(uint(au)%32))^Zi
Zj= *_i32(a,uint32(J5&av<<(uint(aw)%32))+uint32(_consts[60]))
J6=int32(uint32(J5)>>(uint(au)%32))^Zj
Zk= *_i32(a,uint32(J6&av<<(uint(aw)%32))+uint32(_consts[60]))
J7=Y0^(Zk^JQ)^int32(uint32(J6)>>(uint(au)%32))
Zl= *_i32(a,uint32(J7&av<<(uint(aw)%32))+uint32(_consts[60]))
J8=int32(uint32(J7)>>(uint(au)%32))^Zl
Zm= *_i32(a,uint32(J8&av<<(uint(aw)%32))+uint32(_consts[60]))
J9=int32(uint32(J8)>>(uint(au)%32))^Zm
Zn= *_i32(a,uint32(J9&av<<(uint(aw)%32))+uint32(_consts[60]))
Ka=int32(uint32(J9)>>(uint(au)%32))^Zn
Zo= *_i32(a,uint32(Ka&av<<(uint(aw)%32))+uint32(_consts[60]))
q8=d7+20
jJ=fd+q7*-20
q9=int32(uint32(Ka)>>(uint(au)%32))^Zo
goto j6
bl:d5=Jq
fd=Jr
fe=q3
goto y
bm:d5=Js
fd=Jt
fe=q5
goto y
bn:d5=Jv
fd=Jw
fe=q6
goto y
kb:d7=d5
JM=fe
JN=cG
JO=cG
JP=cG
JQ=cG
goto kd
j7:cb=q8
Kb=jJ
ra=q9
ke:Zp=int32(*_u8(a,uint32(cb)))
dd=255
cH=2
Zq= *_i32(a,uint32((Zp^ra)&dd<<(uint(cH)%32))+uint32(_consts[60]))
cc=8
Kc=Zq^int32(uint32(ra)>>(uint(cc)%32))
Zr=int32(*_u8(a,uint32(cb+1)))
Zs= *_i32(a,uint32((Zr^Kc)&dd<<(uint(cH)%32))+uint32(_consts[60]))
Kd=int32(uint32(Kc)>>(uint(cc)%32))^Zs
Zt=int32(*_u8(a,uint32(cb+cH)))
Zu= *_i32(a,uint32((Zt^Kd)&dd<<(uint(cH)%32))+uint32(_consts[60]))
Ke=int32(uint32(Kd)>>(uint(cc)%32))^Zu
Zv=int32(*_u8(a,uint32(cb+3)))
Zw= *_i32(a,uint32((Zv^Ke)&dd<<(uint(cH)%32))+uint32(_consts[60]))
Kf=int32(uint32(Ke)>>(uint(cc)%32))^Zw
Zx=int32(*_u8(a,uint32(cb+4)))
Zy= *_i32(a,uint32((Zx^Kf)&dd<<(uint(cH)%32))+uint32(_consts[60]))
Kg=int32(uint32(Kf)>>(uint(cc)%32))^Zy
Zz=int32(*_u8(a,uint32(cb+5)))
ZA= *_i32(a,uint32((Zz^Kg)&dd<<(uint(cH)%32))+uint32(_consts[60]))
Kh=int32(uint32(Kg)>>(uint(cc)%32))^ZA
ZB=int32(*_u8(a,uint32(cb+6)))
ZC= *_i32(a,uint32((ZB^Kh)&dd<<(uint(cH)%32))+uint32(_consts[60]))
Ki=int32(uint32(Kh)>>(uint(cc)%32))^ZC
Kj=7
ZD=int32(*_u8(a,uint32(cb+Kj)))
ZE= *_i32(a,uint32((ZD^Ki)&dd<<(uint(cH)%32))+uint32(_consts[60]))
Kk=int32(uint32(Ki)>>(uint(cc)%32))^ZE
Kl=cb+cc
rb=Kb-cc
if uint32(Kj)<uint32(rb){cb=Kl
Kb=rb
ra=Kk
goto ke
}
de=Kl
df=rb
jK=Kk
goto j8
ka:ri=bB+aF
rj=d4-bB
goto ap
cs:if d8==0{S=e
T=k
U=jL
V=b
W=aG
X=jM
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
rk=0
kf:rl=int32(*_u8(a,uint32(rk+aG)))
rm= *_i32(a,uint32(b)+36)
if rm==0{goto S
}
Kp= *_i32(a,uint32(rm)+36)
if Kp==0{goto S
}
rn= *_i32(a,uint32(b)+68)
ZU= *_i32(a,uint32(rm)+40)
if uint32(ZU)<=uint32(rn){goto S
}
*_i32(a,uint32(b)+68)=rn+1
*_u8(a,uint32(Kp+rn))=uint8(rl)
S:bC=rk+1
if uint32(bC)<uint32(d8){goto kg
}
Kq=0
kh:if Kq!=0{rk=bC
goto kf
}
ZV=int32(*_u8(a,uint32(b)+21))
if ZV&2==0{goto bo
}
ZW=int32(*_u8(a,uint32(b)+12))
if ZW&4==0{goto bo
}
ZX= *_i32(a,uint32(b)+28)
cI=0
if aG==cI{goto ki
}
jN=ZX^ -1
if 23<=uint32(bC){goto kj
}
rt=aG
jT=bC
ru=jN
kk:if 8<=uint32(jT){goto kl
}
di=rt
dj=jT
jU=ru
km:if dj==0{dk=jU
goto o
}
aba=int32(*_u8(a,uint32(di)))
abb= *_i32(a,uint32((aba^jU)&255<<2)+uint32(_consts[60]))
rx=abb^int32(uint32(jU)>>8)
if dj==1{dk=rx
goto o
}
abc=int32(*_u8(a,uint32(di)+1))
Lo=2
abd= *_i32(a,uint32((abc^rx)&255<<(uint(Lo)%32))+uint32(_consts[60]))
ry=abd^int32(uint32(rx)>>8)
if dj==Lo{dk=ry
goto o
}
abe=int32(*_u8(a,uint32(di)+2))
abf= *_i32(a,uint32((abe^ry)&255<<2)+uint32(_consts[60]))
rz=abf^int32(uint32(ry)>>8)
if dj==3{dk=rz
goto o
}
abg=int32(*_u8(a,uint32(di)+3))
abh= *_i32(a,uint32((abg^rz)&255<<2)+uint32(_consts[60]))
rA=abh^int32(uint32(rz)>>8)
if dj==4{dk=rA
goto o
}
abi=int32(*_u8(a,uint32(di)+4))
abj= *_i32(a,uint32((abi^rA)&255<<2)+uint32(_consts[60]))
rB=abj^int32(uint32(rA)>>8)
if dj==5{dk=rB
goto o
}
abk=int32(*_u8(a,uint32(di)+5))
abl= *_i32(a,uint32((abk^rB)&255<<2)+uint32(_consts[60]))
rC=abl^int32(uint32(rB)>>8)
if dj==6{dk=rC
goto o
}
abm=int32(*_u8(a,uint32(di)+6))
abn= *_i32(a,uint32((abm^rC)&255<<2)+uint32(_consts[60]))
dk=abn^int32(uint32(rC)>>8)
o:Lp=dk^ -1
kn: *_i32(a,uint32(b)+28)=Lp
bo:if rl&255==0{goto ko
}
x=e
G=k
C=l
K=jL
y=b
L=bC+aG
N=jM
D=d8-bC
H=j
A=i
B=n
I=h
J=p
goto b
kg:Kq=rl&255
goto kh
ki:Lp=0
goto kn
kj:if aG&3==0{d9=aG
ff=bC
fg=jN
goto z
}
ZY=int32(*_u8(a,uint32(aG)))
ZZ= *_i32(a,uint32((ZY^jN)&255<<2)+uint32(_consts[60]))
ro=ZZ^int32(uint32(jN)>>8)
Kr=1
Ks=aG+Kr
Kt=bC-Kr
if Kt==0{goto bp
}
if Ks&3==0{goto bp
}
Z0=int32(*_u8(a,uint32(aG)+1))
rp=2
Z1= *_i32(a,uint32((Z0^ro)&255<<(uint(rp)%32))+uint32(_consts[60]))
rq=Z1^int32(uint32(ro)>>8)
Ku=aG+rp
Kv=bC-rp
if Kv==0{goto bq
}
if Ku&3==0{goto bq
}
Z2=int32(*_u8(a,uint32(aG)+2))
Z3= *_i32(a,uint32((Z2^rq)&255<<2)+uint32(_consts[60]))
rr=Z3^int32(uint32(rq)>>8)
Kw=3
Kx=aG+Kw
Ky=bC-Kw
if Ky==0{goto br
}
if Kx&3==0{goto br
}
Z4=int32(*_u8(a,uint32(aG)+3))
Z5= *_i32(a,uint32((Z4^rr)&255<<2)+uint32(_consts[60]))
Kz=4
d9=aG+Kz
ff=bC-Kz
fg=Z5^int32(uint32(rr)>>8)
z:rs=base.I32_div_u_s(ff,int32(20))
KA=rs-1
if KA==0{goto kp
}
KB=fg
ea=d9
KC=cI
KD=cI
KE=cI
KF=cI
KG=KA
kq:Z6= *_i32(a,uint32(ea))
jO=Z6^KB
g0=22
bi=1020
Z7= *_i32(a,uint32(int32(uint32(jO)>>(uint(g0)%32))&bi)+uint32(_consts[61]))
g1=14
Z8= *_i32(a,uint32(int32(uint32(jO)>>(uint(g1)%32))&bi)+uint32(_consts[62]))
g2=6
Z9= *_i32(a,uint32(int32(uint32(jO)>>(uint(g2)%32))&bi)+uint32(_consts[63]))
g3=255
g4=2
aaa= *_i32(a,uint32(jO&g3<<(uint(g4)%32))+uint32(_consts[64]))
KH=Z7^(Z8^(Z9^aaa))
aab= *_i32(a,uint32(ea+16))
jP=aab^KF
aac= *_i32(a,uint32(int32(uint32(jP)>>(uint(g0)%32))&bi)+uint32(_consts[61]))
aad= *_i32(a,uint32(int32(uint32(jP)>>(uint(g1)%32))&bi)+uint32(_consts[62]))
aae= *_i32(a,uint32(int32(uint32(jP)>>(uint(g2)%32))&bi)+uint32(_consts[63]))
aaf= *_i32(a,uint32(jP&g3<<(uint(g4)%32))+uint32(_consts[64]))
KI=aac^(aad^(aae^aaf))
aag= *_i32(a,uint32(ea+12))
jQ=aag^KE
aah= *_i32(a,uint32(int32(uint32(jQ)>>(uint(g0)%32))&bi)+uint32(_consts[61]))
aai= *_i32(a,uint32(int32(uint32(jQ)>>(uint(g1)%32))&bi)+uint32(_consts[62]))
aaj= *_i32(a,uint32(int32(uint32(jQ)>>(uint(g2)%32))&bi)+uint32(_consts[63]))
aak= *_i32(a,uint32(jQ&g3<<(uint(g4)%32))+uint32(_consts[64]))
KJ=aah^(aai^(aaj^aak))
aal= *_i32(a,uint32(ea+8))
jR=aal^KC
aam= *_i32(a,uint32(int32(uint32(jR)>>(uint(g0)%32))&bi)+uint32(_consts[61]))
aan= *_i32(a,uint32(int32(uint32(jR)>>(uint(g1)%32))&bi)+uint32(_consts[62]))
aao= *_i32(a,uint32(int32(uint32(jR)>>(uint(g2)%32))&bi)+uint32(_consts[63]))
aap= *_i32(a,uint32(jR&g3<<(uint(g4)%32))+uint32(_consts[64]))
KK=aam^(aan^(aao^aap))
aaq= *_i32(a,uint32(ea+4))
jS=aaq^KD
aar= *_i32(a,uint32(int32(uint32(jS)>>(uint(g0)%32))&bi)+uint32(_consts[61]))
aas= *_i32(a,uint32(int32(uint32(jS)>>(uint(g1)%32))&bi)+uint32(_consts[62]))
aat= *_i32(a,uint32(int32(uint32(jS)>>(uint(g2)%32))&bi)+uint32(_consts[63]))
aau= *_i32(a,uint32(jS&g3<<(uint(g4)%32))+uint32(_consts[64]))
KL=aar^(aas^(aat^aau))
KM=KG-1
if KM!=0{KB=KH
ea=ea+20
KC=KK
KD=KL
KE=KJ
KF=KI
KG=KM
goto kq
}
KN=20
eb=d9+rs*KN-KN
KO=KH
KP=KK
KQ=KL
KR=KJ
KS=KI
kr:aav= *_i32(a,uint32(eb)+16)
aaw= *_i32(a,uint32(eb)+12)
aax= *_i32(a,uint32(eb)+8)
aay= *_i32(a,uint32(eb)+4)
aaz= *_i32(a,uint32(eb))
KT=aaz^KO
ax=8
ay=255
az=2
aaA= *_i32(a,uint32(KT&ay<<(uint(az)%32))+uint32(_consts[60]))
KU=int32(uint32(KT)>>(uint(ax)%32))^aaA
aaB= *_i32(a,uint32(KU&ay<<(uint(az)%32))+uint32(_consts[60]))
KV=int32(uint32(KU)>>(uint(ax)%32))^aaB
aaC= *_i32(a,uint32(KV&ay<<(uint(az)%32))+uint32(_consts[60]))
KW=int32(uint32(KV)>>(uint(ax)%32))^aaC
aaD= *_i32(a,uint32(KW&ay<<(uint(az)%32))+uint32(_consts[60]))
KX=aay^(aaD^KQ)^int32(uint32(KW)>>(uint(ax)%32))
aaE= *_i32(a,uint32(KX&ay<<(uint(az)%32))+uint32(_consts[60]))
KY=int32(uint32(KX)>>(uint(ax)%32))^aaE
aaF= *_i32(a,uint32(KY&ay<<(uint(az)%32))+uint32(_consts[60]))
KZ=int32(uint32(KY)>>(uint(ax)%32))^aaF
aaG= *_i32(a,uint32(KZ&ay<<(uint(az)%32))+uint32(_consts[60]))
K0=int32(uint32(KZ)>>(uint(ax)%32))^aaG
aaH= *_i32(a,uint32(K0&ay<<(uint(az)%32))+uint32(_consts[60]))
K1=aax^(aaH^KP)^int32(uint32(K0)>>(uint(ax)%32))
aaI= *_i32(a,uint32(K1&ay<<(uint(az)%32))+uint32(_consts[60]))
K2=int32(uint32(K1)>>(uint(ax)%32))^aaI
aaJ= *_i32(a,uint32(K2&ay<<(uint(az)%32))+uint32(_consts[60]))
K3=int32(uint32(K2)>>(uint(ax)%32))^aaJ
aaK= *_i32(a,uint32(K3&ay<<(uint(az)%32))+uint32(_consts[60]))
K4=int32(uint32(K3)>>(uint(ax)%32))^aaK
aaL= *_i32(a,uint32(K4&ay<<(uint(az)%32))+uint32(_consts[60]))
K5=aaw^(aaL^KR)^int32(uint32(K4)>>(uint(ax)%32))
aaM= *_i32(a,uint32(K5&ay<<(uint(az)%32))+uint32(_consts[60]))
K6=int32(uint32(K5)>>(uint(ax)%32))^aaM
aaN= *_i32(a,uint32(K6&ay<<(uint(az)%32))+uint32(_consts[60]))
K7=int32(uint32(K6)>>(uint(ax)%32))^aaN
aaO= *_i32(a,uint32(K7&ay<<(uint(az)%32))+uint32(_consts[60]))
K8=int32(uint32(K7)>>(uint(ax)%32))^aaO
aaP= *_i32(a,uint32(K8&ay<<(uint(az)%32))+uint32(_consts[60]))
K9=aav^(aaP^KS)^int32(uint32(K8)>>(uint(ax)%32))
aaQ= *_i32(a,uint32(K9&ay<<(uint(az)%32))+uint32(_consts[60]))
La=int32(uint32(K9)>>(uint(ax)%32))^aaQ
aaR= *_i32(a,uint32(La&ay<<(uint(az)%32))+uint32(_consts[60]))
Lb=int32(uint32(La)>>(uint(ax)%32))^aaR
aaS= *_i32(a,uint32(Lb&ay<<(uint(az)%32))+uint32(_consts[60]))
Lc=int32(uint32(Lb)>>(uint(ax)%32))^aaS
aaT= *_i32(a,uint32(Lc&ay<<(uint(az)%32))+uint32(_consts[60]))
rt=eb+20
jT=ff+rs*-20
ru=int32(uint32(Lc)>>(uint(ax)%32))^aaT
goto kk
bp:d9=Ks
ff=Kt
fg=ro
goto z
bq:d9=Ku
ff=Kv
fg=rq
goto z
br:d9=Kx
ff=Ky
fg=rr
goto z
kp:eb=d9
KO=fg
KP=cI
KQ=cI
KR=cI
KS=cI
goto kr
kl:cd=rt
Ld=jT
rv=ru
ks:aaU=int32(*_u8(a,uint32(cd)))
dh=255
cJ=2
aaV= *_i32(a,uint32((aaU^rv)&dh<<(uint(cJ)%32))+uint32(_consts[60]))
ce=8
Le=aaV^int32(uint32(rv)>>(uint(ce)%32))
aaW=int32(*_u8(a,uint32(cd+1)))
aaX= *_i32(a,uint32((aaW^Le)&dh<<(uint(cJ)%32))+uint32(_consts[60]))
Lf=int32(uint32(Le)>>(uint(ce)%32))^aaX
aaY=int32(*_u8(a,uint32(cd+cJ)))
aaZ= *_i32(a,uint32((aaY^Lf)&dh<<(uint(cJ)%32))+uint32(_consts[60]))
Lg=int32(uint32(Lf)>>(uint(ce)%32))^aaZ
aa0=int32(*_u8(a,uint32(cd+3)))
aa1= *_i32(a,uint32((aa0^Lg)&dh<<(uint(cJ)%32))+uint32(_consts[60]))
Lh=int32(uint32(Lg)>>(uint(ce)%32))^aa1
aa2=int32(*_u8(a,uint32(cd+4)))
aa3= *_i32(a,uint32((aa2^Lh)&dh<<(uint(cJ)%32))+uint32(_consts[60]))
Li=int32(uint32(Lh)>>(uint(ce)%32))^aa3
aa4=int32(*_u8(a,uint32(cd+5)))
aa5= *_i32(a,uint32((aa4^Li)&dh<<(uint(cJ)%32))+uint32(_consts[60]))
Lj=int32(uint32(Li)>>(uint(ce)%32))^aa5
aa6=int32(*_u8(a,uint32(cd+6)))
aa7= *_i32(a,uint32((aa6^Lj)&dh<<(uint(cJ)%32))+uint32(_consts[60]))
Lk=int32(uint32(Lj)>>(uint(ce)%32))^aa7
Ll=7
aa8=int32(*_u8(a,uint32(cd+Ll)))
aa9= *_i32(a,uint32((aa8^Lk)&dh<<(uint(cJ)%32))+uint32(_consts[60]))
Lm=int32(uint32(Lk)>>(uint(ce)%32))^aa9
Ln=cd+ce
rw=Ld-ce
if uint32(Ll)<uint32(rw){cd=Ln
Ld=rw
rv=Lm
goto ks
}
di=Ln
dj=rw
jU=Lm
goto km
ko:rD=bC+aG
rE=d8-bC
goto ao
co:if 15<uint32(cK){goto kt
}
if fh==0{S=e
T=k
U=cK
V=b
W=dl
X=g5
Y=j
Z=l
aa=i
ab=n
ac=h
ad=p
goto c
}
rF=cK+8
Ls=1
Lt=dl+Ls
Lu=fh-Ls
abo=int32(*_u8(a,uint32(dl)))
rG=int32(int64(abo<<(uint(cK)%32))+int64(g5))
if 7<uint32(cK){goto ku
}
if Lu==0{goto kv
}
Lv=2
abp=int32(*_u8(a,uint32(dl)+1))
jV=dl+Lv
rH=cK|16
jW=int32(int64(abp<<(uint(rF)%32))+int64(rG))
jX=fh-Lv
bs:abq=int32(*_u8(a,uint32(b)+12))
if abq&4==0{goto bt
}
abr=int32(*_u16(a,uint32(b)+28))
if jW==abr{goto bt
}
*_i32(a,uint32(b)+4)=16209
*_i32(a,uint32(e)+24)=8832686
abs= *_i32(a,uint32(b)+4)
o=abs
q=rH
r=jV
s=jW
t=jX
F=o
d=q
c=r
g=s
f=t
goto a
kt:jV=dl
rH=cK
jW=g5
jX=fh
goto bs
ku:jV=Lt
rH=rF
jW=rG
jX=Lu
goto bs
kv:x=e
G=k
C=l
K=rF
y=b
L=Lt
N=rG
D=0
H=j
A=i
B=n
I=h
J=p
goto b
bt:Lw=0
Lx=Lw
Ly=jV
Lz=Lw
LA=jX
goto cp
cq:LB=1
*_i32(a,uint32(rI)+48)=LB
*_i32(a,uint32(rI)+44)=int32(uint32(Lr)>>9)&LB
goto cr
ch:fj=bD
g6=by
fk=fi
fl=cL
goto t
ci:fj=LF
g6=rK
fk=rL
fl=LG
goto t
cj:x=e
G=k
C=l
K=rK
y=b
L=LF
N=rL
D=0
H=j
A=i
B=ec
I=h
J=p
goto b
ck:fj=LI
g6=rM
fk=rN
fl=LJ
goto t
cl:x=e
G=k
C=l
K=rM
y=b
L=LI
N=rN
D=0
H=j
A=i
B=ec
I=h
J=p
goto b
cm:fj=LL
g6=rO
fk=rP
fl=LM
goto t
cn:x=e
G=k
C=l
K=rO
y=b
L=LL
N=rP
D=0
H=j
A=i
B=ec
I=h
J=p
goto b
an:goto cg
bU: *_i32(a,uint32(y)+4)=16210
OE=I
goto ai
bT:return 0
bV:cM=0
if aN==cM{goto kw
}
jY=rU^ -1
if 23<=uint32(aA){goto kx
}
r0=aN
j4=aA
r1=jY
ky:if 8<=uint32(j4){goto kz
}
dn=r0
do=j4
j5=r1
kA:if do==0{dp=j5
goto p
}
acX=int32(*_u8(a,uint32(dn)))
acY= *_i32(a,uint32((acX^j5)&255<<2)+uint32(_consts[60]))
r4=acY^int32(uint32(j5)>>8)
if do==1{dp=r4
goto p
}
acZ=int32(*_u8(a,uint32(dn)+1))
MU=2
ac0= *_i32(a,uint32((acZ^r4)&255<<(uint(MU)%32))+uint32(_consts[60]))
r5=ac0^int32(uint32(r4)>>8)
if do==MU{dp=r5
goto p
}
ac1=int32(*_u8(a,uint32(dn)+2))
ac2= *_i32(a,uint32((ac1^r5)&255<<2)+uint32(_consts[60]))
r6=ac2^int32(uint32(r5)>>8)
if do==3{dp=r6
goto p
}
ac3=int32(*_u8(a,uint32(dn)+3))
ac4= *_i32(a,uint32((ac3^r6)&255<<2)+uint32(_consts[60]))
r7=ac4^int32(uint32(r6)>>8)
if do==4{dp=r7
goto p
}
ac5=int32(*_u8(a,uint32(dn)+4))
ac6= *_i32(a,uint32((ac5^r7)&255<<2)+uint32(_consts[60]))
r8=ac6^int32(uint32(r7)>>8)
if do==5{dp=r8
goto p
}
ac7=int32(*_u8(a,uint32(dn)+5))
ac8= *_i32(a,uint32((ac7^r8)&255<<2)+uint32(_consts[60]))
r9=ac8^int32(uint32(r8)>>8)
if do==6{dp=r9
goto p
}
ac9=int32(*_u8(a,uint32(dn)+6))
ada= *_i32(a,uint32((ac9^r9)&255<<2)+uint32(_consts[60]))
dp=ada^int32(uint32(r9)>>8)
p:MV=dp^ -1
kB:sA=MV
goto bZ
kw:MV=0
goto kB
kx:if aN&3==0{ed=aN
fn=aA
fo=jY
goto A
}
abL=int32(*_u8(a,uint32(aN)))
abM= *_i32(a,uint32((abL^jY)&255<<2)+uint32(_consts[60]))
rV=abM^int32(uint32(jY)>>8)
LV=1
LW=aN+LV
LX=aA-LV
if LX==0{goto bu
}
if LW&3==0{goto bu
}
abN=int32(*_u8(a,uint32(aN)+1))
rW=2
abO= *_i32(a,uint32((abN^rV)&255<<(uint(rW)%32))+uint32(_consts[60]))
rX=abO^int32(uint32(rV)>>8)
LY=aN+rW
LZ=aA-rW
if LZ==0{goto bv
}
if LY&3==0{goto bv
}
abP=int32(*_u8(a,uint32(aN)+2))
abQ= *_i32(a,uint32((abP^rX)&255<<2)+uint32(_consts[60]))
rY=abQ^int32(uint32(rX)>>8)
L0=3
L2=aN+L0
L3=aA-L0
if L3==0{goto bw
}
if L2&3==0{goto bw
}
abR=int32(*_u8(a,uint32(aN)+3))
abS= *_i32(a,uint32((abR^rY)&255<<2)+uint32(_consts[60]))
L4=4
ed=aN+L4
fn=aA-L4
fo=abS^int32(uint32(rY)>>8)
A:rZ=base.I32_div_u_s(fn,int32(20))
L5=rZ-1
if L5==0{goto kC
}
L6=fo
ee=ed
L7=cM
L8=cM
Ma=cM
Mb=cM
Mc=L5
kD:abT= *_i32(a,uint32(ee))
jZ=abT^L6
g8=22
bj=1020
abU= *_i32(a,uint32(int32(uint32(jZ)>>(uint(g8)%32))&bj)+uint32(_consts[61]))
g9=14
abV= *_i32(a,uint32(int32(uint32(jZ)>>(uint(g9)%32))&bj)+uint32(_consts[62]))
ha=6
abW= *_i32(a,uint32(int32(uint32(jZ)>>(uint(ha)%32))&bj)+uint32(_consts[63]))
hb=255
hc=2
abX= *_i32(a,uint32(jZ&hb<<(uint(hc)%32))+uint32(_consts[64]))
Md=abU^(abV^(abW^abX))
abY= *_i32(a,uint32(ee+16))
j0=abY^Mb
abZ= *_i32(a,uint32(int32(uint32(j0)>>(uint(g8)%32))&bj)+uint32(_consts[61]))
ab0= *_i32(a,uint32(int32(uint32(j0)>>(uint(g9)%32))&bj)+uint32(_consts[62]))
ab1= *_i32(a,uint32(int32(uint32(j0)>>(uint(ha)%32))&bj)+uint32(_consts[63]))
ab2= *_i32(a,uint32(j0&hb<<(uint(hc)%32))+uint32(_consts[64]))
Me=abZ^(ab0^(ab1^ab2))
ab3= *_i32(a,uint32(ee+12))
j1=ab3^Ma
ab4= *_i32(a,uint32(int32(uint32(j1)>>(uint(g8)%32))&bj)+uint32(_consts[61]))
ab5= *_i32(a,uint32(int32(uint32(j1)>>(uint(g9)%32))&bj)+uint32(_consts[62]))
ab6= *_i32(a,uint32(int32(uint32(j1)>>(uint(ha)%32))&bj)+uint32(_consts[63]))
ab7= *_i32(a,uint32(j1&hb<<(uint(hc)%32))+uint32(_consts[64]))
Mf=ab4^(ab5^(ab6^ab7))
ab8= *_i32(a,uint32(ee+8))
j2=ab8^L7
ab9= *_i32(a,uint32(int32(uint32(j2)>>(uint(g8)%32))&bj)+uint32(_consts[61]))
aca= *_i32(a,uint32(int32(uint32(j2)>>(uint(g9)%32))&bj)+uint32(_consts[62]))
acb= *_i32(a,uint32(int32(uint32(j2)>>(uint(ha)%32))&bj)+uint32(_consts[63]))
acc= *_i32(a,uint32(j2&hb<<(uint(hc)%32))+uint32(_consts[64]))
Mg=ab9^(aca^(acb^acc))
acd= *_i32(a,uint32(ee+4))
j3=acd^L8
ace= *_i32(a,uint32(int32(uint32(j3)>>(uint(g8)%32))&bj)+uint32(_consts[61]))
acf= *_i32(a,uint32(int32(uint32(j3)>>(uint(g9)%32))&bj)+uint32(_consts[62]))
acg= *_i32(a,uint32(int32(uint32(j3)>>(uint(ha)%32))&bj)+uint32(_consts[63]))
ach= *_i32(a,uint32(j3&hb<<(uint(hc)%32))+uint32(_consts[64]))
Mh=ace^(acf^(acg^ach))
Mi=Mc-1
if Mi!=0{L6=Md
ee=ee+20
L7=Mg
L8=Mh
Ma=Mf
Mb=Me
Mc=Mi
goto kD
}
Mj=20
ef=ed+rZ*Mj-Mj
Mk=Md
Ml=Mg
Mm=Mh
Mn=Mf
Mo=Me
kE:aci= *_i32(a,uint32(ef)+16)
acj= *_i32(a,uint32(ef)+12)
ack= *_i32(a,uint32(ef)+8)
acl= *_i32(a,uint32(ef)+4)
acm= *_i32(a,uint32(ef))
Mp=acm^Mk
aB=8
aC=255
aD=2
acn= *_i32(a,uint32(Mp&aC<<(uint(aD)%32))+uint32(_consts[60]))
Mq=int32(uint32(Mp)>>(uint(aB)%32))^acn
aco= *_i32(a,uint32(Mq&aC<<(uint(aD)%32))+uint32(_consts[60]))
Mr=int32(uint32(Mq)>>(uint(aB)%32))^aco
acp= *_i32(a,uint32(Mr&aC<<(uint(aD)%32))+uint32(_consts[60]))
Ms=int32(uint32(Mr)>>(uint(aB)%32))^acp
acq= *_i32(a,uint32(Ms&aC<<(uint(aD)%32))+uint32(_consts[60]))
Mt=acl^(acq^Mm)^int32(uint32(Ms)>>(uint(aB)%32))
acr= *_i32(a,uint32(Mt&aC<<(uint(aD)%32))+uint32(_consts[60]))
Mu=int32(uint32(Mt)>>(uint(aB)%32))^acr
acs= *_i32(a,uint32(Mu&aC<<(uint(aD)%32))+uint32(_consts[60]))
Mv=int32(uint32(Mu)>>(uint(aB)%32))^acs
act= *_i32(a,uint32(Mv&aC<<(uint(aD)%32))+uint32(_consts[60]))
Mw=int32(uint32(Mv)>>(uint(aB)%32))^act
acu= *_i32(a,uint32(Mw&aC<<(uint(aD)%32))+uint32(_consts[60]))
Mx=ack^(acu^Ml)^int32(uint32(Mw)>>(uint(aB)%32))
acv= *_i32(a,uint32(Mx&aC<<(uint(aD)%32))+uint32(_consts[60]))
My=int32(uint32(Mx)>>(uint(aB)%32))^acv
acw= *_i32(a,uint32(My&aC<<(uint(aD)%32))+uint32(_consts[60]))
Mz=int32(uint32(My)>>(uint(aB)%32))^acw
acx= *_i32(a,uint32(Mz&aC<<(uint(aD)%32))+uint32(_consts[60]))
MA=int32(uint32(Mz)>>(uint(aB)%32))^acx
acy= *_i32(a,uint32(MA&aC<<(uint(aD)%32))+uint32(_consts[60]))
MB=acj^(acy^Mn)^int32(uint32(MA)>>(uint(aB)%32))
acz= *_i32(a,uint32(MB&aC<<(uint(aD)%32))+uint32(_consts[60]))
MC=int32(uint32(MB)>>(uint(aB)%32))^acz
acA= *_i32(a,uint32(MC&aC<<(uint(aD)%32))+uint32(_consts[60]))
MD=int32(uint32(MC)>>(uint(aB)%32))^acA
acB= *_i32(a,uint32(MD&aC<<(uint(aD)%32))+uint32(_consts[60]))
ME=int32(uint32(MD)>>(uint(aB)%32))^acB
acC= *_i32(a,uint32(ME&aC<<(uint(aD)%32))+uint32(_consts[60]))
MF=aci^(acC^Mo)^int32(uint32(ME)>>(uint(aB)%32))
acD= *_i32(a,uint32(MF&aC<<(uint(aD)%32))+uint32(_consts[60]))
MG=int32(uint32(MF)>>(uint(aB)%32))^acD
acE= *_i32(a,uint32(MG&aC<<(uint(aD)%32))+uint32(_consts[60]))
MH=int32(uint32(MG)>>(uint(aB)%32))^acE
acF= *_i32(a,uint32(MH&aC<<(uint(aD)%32))+uint32(_consts[60]))
MI=int32(uint32(MH)>>(uint(aB)%32))^acF
acG= *_i32(a,uint32(MI&aC<<(uint(aD)%32))+uint32(_consts[60]))
r0=ef+20
j4=fn+rZ*-20
r1=int32(uint32(MI)>>(uint(aB)%32))^acG
goto ky
bu:ed=LW
fn=LX
fo=rV
goto A
bv:ed=LY
fn=LZ
fo=rX
goto A
bw:ed=L2
fn=L3
fo=rY
goto A
kC:ef=ed
Mk=fo
Ml=cM
Mm=cM
Mn=cM
Mo=cM
goto kE
kz:cf=r0
MJ=j4
r2=r1
kF:acH=int32(*_u8(a,uint32(cf)))
dm=255
cN=2
acI= *_i32(a,uint32((acH^r2)&dm<<(uint(cN)%32))+uint32(_consts[60]))
cg=8
MK=acI^int32(uint32(r2)>>(uint(cg)%32))
acJ=int32(*_u8(a,uint32(cf+1)))
acK= *_i32(a,uint32((acJ^MK)&dm<<(uint(cN)%32))+uint32(_consts[60]))
ML=int32(uint32(MK)>>(uint(cg)%32))^acK
acL=int32(*_u8(a,uint32(cf+cN)))
acM= *_i32(a,uint32((acL^ML)&dm<<(uint(cN)%32))+uint32(_consts[60]))
MM=int32(uint32(ML)>>(uint(cg)%32))^acM
acN=int32(*_u8(a,uint32(cf+3)))
acO= *_i32(a,uint32((acN^MM)&dm<<(uint(cN)%32))+uint32(_consts[60]))
MN=int32(uint32(MM)>>(uint(cg)%32))^acO
acP=int32(*_u8(a,uint32(cf+4)))
acQ= *_i32(a,uint32((acP^MN)&dm<<(uint(cN)%32))+uint32(_consts[60]))
MO=int32(uint32(MN)>>(uint(cg)%32))^acQ
acR=int32(*_u8(a,uint32(cf+5)))
acS= *_i32(a,uint32((acR^MO)&dm<<(uint(cN)%32))+uint32(_consts[60]))
MP=int32(uint32(MO)>>(uint(cg)%32))^acS
acT=int32(*_u8(a,uint32(cf+6)))
acU= *_i32(a,uint32((acT^MP)&dm<<(uint(cN)%32))+uint32(_consts[60]))
MQ=int32(uint32(MP)>>(uint(cg)%32))^acU
MR=7
acV=int32(*_u8(a,uint32(cf+MR)))
acW= *_i32(a,uint32((acV^MQ)&dm<<(uint(cN)%32))+uint32(_consts[60]))
MS=int32(uint32(MQ)>>(uint(cg)%32))^acW
MT=cf+cg
r3=MJ-cg
if uint32(MR)<uint32(r3){cf=MT
MJ=r3
r2=MS
goto kF
}
dn=MT
do=r3
j5=MS
goto kA
bW:adb=int32(*_u8(a,uint32(aN)))
sa=fp+adb
if 65520<uint32(sa){goto kG
}
sb=sa
kH:MW=sb+fq
MX=MW<<16
if 65520<uint32(MW){goto kI
}
MY=MX
kJ:sz=MY|sb
goto al
kG:sb=sa-65521
goto kH
kI:MY=MX+983040
goto kJ
bX:if 16<=uint32(aA){goto kK
}
if aA==0{he=fp
sq=fq
goto bx
}
NN=aA&3
if NN==0{goto kL
}
NO=aA
sk=aN
NP=fp
NQ=fq
NR=NN
kM:sl=1
NS=sk+sl
NT=NO-sl
adI=int32(*_u8(a,uint32(sk)))
sm=NP+adI
NU=sm+NQ
NV=NR-sl
if NV!=0{NO=NT
sk=NS
NP=sm
NQ=NU
NR=NV
goto kM
}
NW=NT
NX=NS
sn=sm
so=NU
kN:if uint32(aA)<4{he=sn
sq=so
goto bx
}
NY=NW
fs=NX
NZ=sn
N0=so
kO:adJ=int32(*_u8(a,uint32(fs)))
N1=NZ+adJ
adK=int32(*_u8(a,uint32(fs+1)))
N2=N1+adK
adL=int32(*_u8(a,uint32(fs+2)))
N3=N2+adL
adM=int32(*_u8(a,uint32(fs+3)))
sp=N3+adM
N4=sp+(N3+(N2+(N0+N1)))
N5=4
N6=NY-N5
if N6!=0{NY=N6
fs=fs+N5
NZ=sp
N0=N4
goto kO
}
he=sp
sq=N4
bx:N7=65521
adN=base.I32_rem_u_s(sq,N7)
if 65520<uint32(he){goto kP
}
N8=he
kQ:sz=adN<<16|N8
goto al
by:Ov=Ou<<16|Ot
goto bY
T:Os=65521
adT=base.I32_rem_u_s(sy,Os)
adU=base.I32_rem_u_s(sx,Os)
Ot=adU
Ou=adT
goto by
bz:if uint32(hd)<4{sx=su
sy=sv
goto T
}
Oj=Oh
ft=Oi
Ok=su
Ol=sv
kR:adP=int32(*_u8(a,uint32(ft)))
Om=Ok+adP
adQ=int32(*_u8(a,uint32(ft+1)))
On=Om+adQ
adR=int32(*_u8(a,uint32(ft+2)))
Oo=On+adR
adS=int32(*_u8(a,uint32(ft+3)))
sw=Oo+adS
Op=sw+(Oo+(On+(Ol+Om)))
Oq=4
Or=Oj-Oq
if Or!=0{Oj=Or
ft=ft+Oq
Ok=sw
Ol=Op
goto kR
}
sx=sw
sy=Op
goto T
kS:N9=hd
sr=sh
Oa=si
Ob=sj
Oc=NM
kT:ss=1
Od=sr+ss
Oe=N9-ss
adO=int32(*_u8(a,uint32(sr)))
st=Oa+adO
Of=st+Ob
Og=Oc-ss
if Og!=0{N9=Oe
sr=Od
Oa=st
Ob=Of
Oc=Og
goto kT
}
Oh=Oe
Oi=Od
su=st
sv=Of
goto bz
kK:if 5552<=uint32(aA){goto kU
}
Nn=aN
No=aA
Np=fp
Nq=fq
kV:aO=Nn
Nr=No
Ns=Np
Nt=Nq
kW:ads=int32(*_u8(a,uint32(aO)))
Nu=Ns+ads
adt=int32(*_u8(a,uint32(aO+1)))
Nv=Nu+adt
adu=int32(*_u8(a,uint32(aO+2)))
Nw=Nv+adu
adv=int32(*_u8(a,uint32(aO+3)))
Nx=Nw+adv
adw=int32(*_u8(a,uint32(aO+4)))
Ny=Nx+adw
adx=int32(*_u8(a,uint32(aO+5)))
Nz=Ny+adx
ady=int32(*_u8(a,uint32(aO+6)))
NA=Nz+ady
adz=int32(*_u8(a,uint32(aO+7)))
NB=NA+adz
adA=int32(*_u8(a,uint32(aO+8)))
NC=NB+adA
adB=int32(*_u8(a,uint32(aO+9)))
ND=NC+adB
adC=int32(*_u8(a,uint32(aO+10)))
NE=ND+adC
adD=int32(*_u8(a,uint32(aO+11)))
NF=NE+adD
adE=int32(*_u8(a,uint32(aO+12)))
NG=NF+adE
adF=int32(*_u8(a,uint32(aO+13)))
NH=NG+adF
adG=int32(*_u8(a,uint32(aO+14)))
NI=NH+adG
NJ=15
adH=int32(*_u8(a,uint32(aO+NJ)))
j8=NI+adH
sg=Nu+Nt+Nv+Nw+Nx+Ny+Nz+NA+NB+NC+ND+NE+NF+NG+NH+NI+j8
NK=16
NL=aO+NK
j9=Nr-NK
if uint32(NJ)<uint32(j9){aO=NL
Nr=j9
Ns=j8
Nt=sg
goto kW
}
if j9==0{sx=j8
sy=sg
goto T
}
sh=NL
hd=j9
si=j8
sj=sg
kX:NM=hd&3
if NM!=0{goto kS
}
Oh=hd
Oi=sh
su=si
sv=sj
goto bz
kU:sc=aN
MZ=aA
M0=fp
M1=fq
kY:M2=M0
M3=M1
sd=0
kZ:bb=sc+sd
adc=int32(*_u8(a,uint32(bb)))
M4=M2+adc
add=int32(*_u8(a,uint32(bb+1)))
M5=M4+add
ade=int32(*_u8(a,uint32(bb+2)))
M6=M5+ade
adf=int32(*_u8(a,uint32(bb+3)))
M7=M6+adf
adg=int32(*_u8(a,uint32(bb+4)))
M8=M7+adg
adh=int32(*_u8(a,uint32(bb+5)))
M9=M8+adh
adi=int32(*_u8(a,uint32(bb+6)))
Na=M9+adi
adj=int32(*_u8(a,uint32(bb+7)))
Nb=Na+adj
adk=int32(*_u8(a,uint32(bb+8)))
Nc=Nb+adk
adl=int32(*_u8(a,uint32(bb+9)))
Nd=Nc+adl
adm=int32(*_u8(a,uint32(bb+10)))
Ne=Nd+adm
adn=int32(*_u8(a,uint32(bb+11)))
Nf=Ne+adn
ado=int32(*_u8(a,uint32(bb+12)))
Ng=Nf+ado
adp=int32(*_u8(a,uint32(bb+13)))
Nh=Ng+adp
adq=int32(*_u8(a,uint32(bb+14)))
Ni=Nh+adq
adr=int32(*_u8(a,uint32(bb+15)))
se=Ni+adr
Nj=M4+M3+M5+M6+M7+M8+M9+Na+Nb+Nc+Nd+Ne+Nf+Ng+Nh+Ni+se
Nk=sd+16
if Nk!=5552{M2=se
M3=Nj
sd=Nk
goto kZ
}
Nl=65521
j6=base.I32_rem_u_s(Nj,Nl)
j7=base.I32_rem_u_s(se,Nl)
Nm=5552
sf=sc+Nm
fr=MZ-Nm
if 5551<uint32(fr){sc=sf
MZ=fr
M0=j7
M1=j6
goto kY
}
if fr==0{Ot=j7
Ou=j6
goto by
}
if uint32(fr)<16{sh=sf
hd=fr
si=j7
sj=j6
goto kX
}
Nn=sf
No=fr
Np=j7
Nq=j6
goto kV
kL:NW=aA
NX=aN
sn=fp
so=fq
goto kN
kP:N8=he-N7
goto kQ
b0:Ow=64
goto b1
b2:Ox=128
goto b3
b4:Oz=Oy
goto b5
b6:OA=Oy
goto b7
b8:sC=C
goto b9
ca:OB=sC
goto cb
cc:OC=OB
goto cd
ce:OD=sC
goto cf
}
func Fn18985(m*base.Module,l0 int32){var a int32
Fn17928(m)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn36063(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ay,cO,cP,d,b,cQ,az,cR,cS,cT,aA,p,J,n,aB,aC int32
var cU,cV,cW,aD,aE,f,K,cX,L,q,N,cY,cZ,aF,c0,c1 int32
var O,c2,aG,c3,c4,c5,r,c6,aH,aI,aJ,aK,c7,s,h,P int32
var c8,c9,aL,aM,aN,aO,aP,Q,R,S,aQ,aR,aS,aT,T,aU int32
var aV,da,aW,aX,aY,t,u,U,aZ,db,o,a0,dc,V,a1,W int32
var dd,de,a2,i,a3,a4,df,dg,X,dh,a5,di,dj,a6,a7,a8 int32
var a9,dk,v,j,Y,dl,dm,ba,bb,bc,bd,be,Z,aa,ab,bf int32
var bg,bh,bi,ac,bj,bk,dn,bl,bm,bn,w,bo,do,dp,dq,dr int32
var bp,x,bq,ds,dt,du,y,dv,dw,br,dx,k,dy,dz,dA,bs int32
var dB,dC,dD,dE,dF,bt,dG,ad,dH,dI,bu,dJ,bv,bw,g,bx int32
var dK,by,bz,ae,dL,dM,bA,dN,z,dO,af,dP,dQ,bB,bC,dR int32
var bD,A,dS,e,dT,bE,dU,bF,bG,ag,dV,dW,bH,dX,B,dY int32
var ah,dZ,d0,bI,bJ,d1,d2,d3,d4,d5,d6,bK,C,bL,bM,bN int32
var bO,d7,bP,l,ai,d8,d9,bQ,ea,eb,bR,ec,bS,ed,bT,ee int32
var aj,ef,ak,eg,eh,bU,ei,ej,ek,bV,el,em,en,eo,ep,bW int32
var eq,er,es,et,eu,bX,ev,ew,bY,ex,ey,ez,al,eA,eB,bZ int32
var b0,b1,b2,eC,D,eD,eE,eF,eG,eH,eI,eJ,eK,eL,b3,am int32
var eM,an,eN,eO,b4,c,ao,b5,b6,ap,eP,b7,b8,eQ,eR,eS int32
var eT,b9,eU,ca,cb,cc,cd,ce,eV,eW,eX,cf,cg,ch,eY,eZ int32
var ci,cj,e0,e1,e2,ck,cl,e3,e4,e5,cm,e6,e7,cn,co,e8 int32
var e9,fa,cp,cq,fb,cr,cs,fc,fd,fe,ct,aq,cu,E,ar,cv int32
var cw,as,ff,at,cx,fg,fh,cy,cz,cA,cB,fi,fj,cC,F,cD int32
var G,cE,au,av,fk,cF,cG,aw,ax,cH,cI,fl,cJ,cK,cL,cM int32
var fm,fn,fo,fp,H,fq,fr,fs,ft,fu,cN,I,fv,fw,fx int32
var fy,fz,fA,fB,fC,fD,fE,fF int64
_=ft
ay=0
cO=m.G0
cP=m.G4
if cO-cP<65536{goto r
}
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b)+60)=l2
if l0!=0{goto s
}
Fn37790(m,9260470,9132116,748,8865343)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:base.Wasm_trap_unreachable()
for{}
s:if l1!=0{goto t
}
Fn37790(m,9260377,9132116,749,8865343)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
t:cQ=int32(*_u16(a,uint32(l0)))
if cQ==2{goto u
}
Fn37790(m,9560245,9132116,750,8865343)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:az= *_i32(a,uint32(l0)+4)
if az&17!=0{goto v
}
w:aA=int32(*_u8(a,uint32(l1)))
if aA==0{I=ay
goto f
}
p=ay
J=aA
n=l1
x:switch J&255-33{case 0:goto y
default:case 32:goto z
case 33:goto A
case 44:goto B
case 46:goto C
case 51:goto D
case 53:goto E
case 54:goto F
case 58,90:goto G
case 60,92:c=p
goto b
case 64:goto H
case 65:goto I
case 68,72:goto J
case 75:goto K
case 76:goto L
case 77:goto M
case 78:goto N
case 82:goto O
case 83:goto P
case 85:goto Q
case 87:goto R
}
b2= *_i32(a,uint32(l0)+4)
if b2==0{goto d
}
*_i32(a,uint32(b))=base.I32_extend8_s(J)
Fn36079(m,-1,b2,9773585,b)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
d: *_i32(a,uint32(b)+60)=l2
b3=n+1
if uint32(l1)<uint32(b3){b6=b3
goto j
}
S:I= -1
f:m.G0=b- -64
return I
v: *_i32(a,uint32(b)+16)=l1
Fn36079(m,1,az,9792298,d+-48)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS= *_i32(a,uint32(l0)+4)
Fn36082(m,cS,l0,1)
a=m.M
cT=m.ExcPending
if cT==0{goto w
}
a:return 0
j:ap=l1
T:eP=int32(*_u8(a,uint32(ap)))
switch eP-33{case 0:goto U
default:case 32,64:goto V
case 33:goto W
case 44:goto X
case 46:goto Y
case 51,83:goto Z
case 53:goto aa
case 54:goto ab
case 58,60,77,87,90,92:goto c
case 65,68,72:goto ac
case 75:goto ad
case 76:goto ae
case 78:goto af
case 82:goto ag
case 85:goto ah
}
Fn37790(m,9436744,9132116,1026,8865343)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ai:if c!= -1{I=c
goto f
}
*_i32(a,uint32(b)+60)=l2
if uint32(ao)<=uint32(l1){I= -1
goto f
}
b6=ao
goto j
b:ao=n+1
b5=int32(*_u8(a,uint32(n)+1))
if b5!=0{goto aj
}
ak:goto ai
k:if b0==118{c=p
goto b
}
am=Fn36056(m,l0,d+-32)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
if am== -1{c=am
goto b
}
an= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+24)=an
eN= *_i32(a,uint32(l0)+28)
if uint32(an)<uint32(eN){goto al
}
b4= -1
am: *_i32(a,uint32(l0)+8)=b4
c=am
goto b
an: *_i32(a,uint32(g)+4)=0
goto d
ao:Fn37790(m,9260645,9132116,309,8481539)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ap:Fn37790(m,9260645,9132116,309,8481539)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aq:Fn37790(m,9260748,9132116,600,8793248)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ar:Fn37790(m,9260748,9132116,586,9153705)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:D= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=D+4
eD= *_i32(a,uint32(D))
*_i32(a,uint32(b)+60)=D+8
eE= *_i32(a,uint32(D)+4)
eF= *_i32(a,uint32(eD))
eG=m.T0[eF].(func(*base.Module,int32,int32,int32)int32)(m,l0,eE,0)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
c=eG
goto b
G:b0=int32(*_u8(a,uint32(n)+1))
b1=b0-77
if 10<uint32(b1){goto k
}
if int32(1)<<(uint(b1)%32)&1537==0{goto k
}
c=p
goto b
R:bY=Fn36056(m,l0,d+-12)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if bY== -1{goto d
}
ey= *_i32(a,uint32(b)+56)
ez= *_i32(a,uint32(b)+52)
al=ey+ez
*_i32(a,uint32(l0)+24)=al
eA= *_i32(a,uint32(l0)+28)
if uint32(al)<uint32(eA){goto as
}
bZ= -1
at: *_i32(a,uint32(l0)+8)=bZ
c=bY
goto b
F:es= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(b)+48)=es
fE= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(b)+40)=fE
fF= *(*int64)(unsafe.Add(a,_consts[68]))
*_i64(a,uint32(b)+32)=fF
et=Fn36064(m,l0,d+-32)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
bX= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=bX+4
ev= *_i32(a,uint32(bX))
ew= *_i32(a,uint32(b)+48)
*_i32(a,uint32(ev))=ew
c=et
goto b
E:en= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(b)+48)=en
fC= *(*int64)(unsafe.Add(a,_consts[70]))
*_i64(a,uint32(b)+40)=fC
fD= *(*int64)(unsafe.Add(a,_consts[71]))
*_i64(a,uint32(b)+32)=fD
eo=Fn36064(m,l0,d+-32)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
bW= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=bW+4
eq= *_i32(a,uint32(bW))
er= *_i32(a,uint32(b)+48)
*_i32(a,uint32(eq))=er
c=eo
goto b
Q:ei= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(b)+48)=ei
fA= *(*int64)(unsafe.Add(a,_consts[73]))
*_i64(a,uint32(b)+40)=fA
fB= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(b)+32)=fB
ej=Fn36064(m,l0,d+-32)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
bV= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=bV+4
el= *_i32(a,uint32(bV))
em= *_i32(a,uint32(b)+48)
*_i32(a,uint32(el))=em
c=ej
goto b
D:bT= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=bT+4
ee= *_i32(a,uint32(bT))
aj=Fn36056(m,l0,d+-32)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if aj!= -1{goto au
}
av: *_i32(a,uint32(ee))=aj
c=aj
goto b
P:bR= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=bR+4
ec= *_i32(a,uint32(bR))
bS=Fn36056(m,l0,d+-32)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
*_i32(a,uint32(ec))=bS
c=bS
goto b
O:C= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=C+4
bL= *_i32(a,uint32(C))
*_i32(a,uint32(b)+60)=C+8
bM= *_i32(a,uint32(C)+4)
bN= -1
bO=Fn36056(m,l0,d+-32)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if bO== -1{c=bN
goto b
}
bP= *_i32(a,uint32(b)+36)
l= *_i32(a,uint32(b)+32)
ai=bP+l
*_i32(a,uint32(l0)+24)=ai
d8= *_i32(a,uint32(l0)+28)
if uint32(ai)<uint32(d8){goto aw
}
bQ= -1
ax: *_i32(a,uint32(l0)+8)=bQ
ea= *_i32(a,uint32(bM))
if uint32(ea)<=uint32(l){c=bN
goto b
}
if l!=0{goto ay
}
az:eb=0
*_u8(a,uint32(l+bL))=uint8(eb)
*_i32(a,uint32(bM))=l
c=bO
goto b
C:bD= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=bD+4
A= *_i32(a,uint32(bD))
if l0!=0{goto aA
}
Fn37790(m,9260470,9132116,613,8804395)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
N:bw= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=bw+4
g= *_i32(a,uint32(bw))
bx=Fn36056(m,l0,g)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if bx== -1{goto an
}
by= *_i32(a,uint32(g)+4)
bz= *_i32(a,uint32(g))
ae=by+bz
*_i32(a,uint32(l0)+24)=ae
dL= *_i32(a,uint32(l0)+28)
if uint32(ae)<uint32(dL){goto aB
}
bA= -1
aC: *_i32(a,uint32(l0)+8)=bA
dN= *_i32(a,uint32(l0)+40)
z=Fn36085(m,bz+1,dN)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
*_i32(a,uint32(g)+4)=z
if z==0{goto d
}
af= *_i32(a,uint32(g))
if af!=0{goto aD
}
bB=z
bC=0
aE:dR=0
*_u8(a,uint32(bB+bC))=uint8(dR)
c=bx
goto b
M:bt=Fn36056(m,l0,d+-32)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if bt!= -1{goto aF
}
aG:dJ= *_i32(a,uint32(b)+32)
if dJ!=0{goto aH
}
bv=bt
aI:c=bv
goto b
B:k= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=k+4
fy= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(b)+40)=fy
dy= *_i32(a,uint32(k))
*_i32(a,uint32(b)+60)=k+8
dz= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(b)+48)=dz
fz= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(b)+32)=fz
dA= *_i32(a,uint32(k)+8)
*_i32(a,uint32(b)+44)=dA
bs= *_i32(a,uint32(k)+4)
dB= *_i32(a,uint32(bs))
*_i32(a,uint32(b)+60)=k+12
*_i32(a,uint32(b)+40)=dB
dC=Fn36064(m,l0,d+-32)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *_i32(a,uint32(b)+48)
*_i32(a,uint32(dy))=dE
dF= *_i32(a,uint32(b)+40)
*_i32(a,uint32(bs))=dF
c=dC
goto b
L:bp= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=bp+4
x= *_i32(a,uint32(bp))
bq=Fn36056(m,l0,x)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if bq!= -1{goto aJ
}
*_i32(a,uint32(x)+4)=0
goto d
K:bo= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=bo+4
do= *_i32(a,uint32(bo))
dp=Fn36056(m,l0,d+-32)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(b)+32)
*_i32(a,uint32(do))=dr
c=dp
goto b
J:a6= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=a6+4
a7= *_i32(a,uint32(a6))
a8= -1
a9=Fn36056(m,l0,d+-32)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if a9== -1{c=a8
goto b
}
v= *_i32(a,uint32(b)+36)
j= *_i32(a,uint32(b)+32)
Y=v+j
*_i32(a,uint32(l0)+24)=Y
dl= *_i32(a,uint32(l0)+28)
if uint32(Y)<uint32(dl){goto aK
}
ba= -1
aL: *_i32(a,uint32(l0)+8)=ba
if 4<uint32(j){c=a8
goto b
}
if a7==0{goto ao
}
if j==0{goto aM
}
bb=int32(*_i8(a,uint32(v)))
if j==1{w=bb
goto g
}
bc=j-1
bd=3
be=bc&bd
if uint32(bd)<=uint32(j-2){goto aN
}
bh=bb
bi=1
aO:ac=bi+v
bj=bh
bk=be
aP:dn=int32(*_u8(a,uint32(ac)))
bl=dn|bj<<8
bm=1
bn=bk-bm
if bn!=0{ac=ac+bm
bj=bl
bk=bn
goto aP
}
w=bl
g: *_i32(a,uint32(a7))=w
c=a9
goto b
A:u= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=u+4
U= *_i32(a,uint32(u))
*_i32(a,uint32(b)+60)=u+8
aZ= *_i32(a,uint32(u)+4)
db=m.G0
o=db-16
m.G0=o
if U!=0{goto aQ
}
Fn37790(m,9260748,9132116,640,9153686)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
I:aH= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=aH+4
aI= *_i32(a,uint32(aH))
aJ= -1
aK=Fn36056(m,l0,d+-32)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
if aK== -1{c=aJ
goto b
}
s= *_i32(a,uint32(b)+36)
h= *_i32(a,uint32(b)+32)
P=s+h
*_i32(a,uint32(l0)+24)=P
c8= *_i32(a,uint32(l0)+28)
if uint32(P)<uint32(c8){goto aR
}
aL= -1
aS: *_i32(a,uint32(l0)+8)=aL
if 4<uint32(h){c=aJ
goto b
}
if aI==0{goto ap
}
if h==0{goto aT
}
aM=int32(*_i8(a,uint32(s)))
if h==1{t=aM
goto h
}
aN=h-1
aO=3
aP=aN&aO
if uint32(aO)<=uint32(h-2){goto aU
}
aS=aM
aT=1
aV:T=aT+s
aU=aS
aV=aP
aW:da=int32(*_u8(a,uint32(T)))
aW=da|aU<<8
aX=1
aY=aV-aX
if aY!=0{T=T+aX
aU=aW
aV=aY
goto aW
}
t=aW
h: *_i32(a,uint32(aI))=t
c=aK
goto b
z:aD= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=aD+4
aE= *_i32(a,uint32(aD))
if aE==0{goto aq
}
f=d+ -32
K=Fn36056(m,l0,f)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
if K!= -1{goto aX
}
aY: *_i32(a,uint32(f)+4)=0
r=K
i:c6= *_i32(a,uint32(b)+36)
*_i32(a,uint32(aE))=c6
c=r
goto b
H:aB= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=aB+4
aC= *_i32(a,uint32(aB))
if aC==0{goto ar
}
cU=Fn36060(m,l0,d+-32,5)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW= *_i32(a,uint32(b)+36)
*_i32(a,uint32(aC))=cW
c=cU
goto b
aZ:c0=Fn37982(m,L,0,q-1)
a=m.M
if c0!=0{goto a0
}
c1= *_i32(a,uint32(l0)+40)
O=Fn36085(m,q+1,c1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(f)+4)=O
if O==0{r= -1
goto i
}
aG= *_i32(a,uint32(f))
if aG!=0{goto a1
}
a2:c3= *_i32(a,uint32(f))
c4= *_i32(a,uint32(f)+4)
c5=0
*_u8(a,uint32(c3+c4))=uint8(c5)
r=K
goto i
aX:L= *_i32(a,uint32(f)+4)
q= *_i32(a,uint32(f))
N=L+q
*_i32(a,uint32(l0)+24)=N
cY= *_i32(a,uint32(l0)+28)
if uint32(N)<uint32(cY){goto a3
}
aF= -1
a4: *_i32(a,uint32(l0)+8)=aF
if q!=0{goto aZ
}
goto aY
a3:cZ=int32(*_u8(a,uint32(N)))
aF=cZ
goto a4
a0: *_i32(a,uint32(f)+4)=0
r= -1
goto i
a1:base.MemoryCopy(m,O,L,aG)
goto a2
aR:c9=int32(*_u8(a,uint32(P)))
aL=c9
goto aS
aT:t=0
goto h
aU:Q=0
a5:R=Q+4
if aN&-4!=R{Q=R
goto a5
}
S= *_i32(a,uint32(R+s-3))
aQ=8
aR=int32(uint32((S^base.I32_rotr(S,int32(16)))&-16711936)>>(uint(aQ)%32))^base.I32_rotr(S,aQ)
if aP==0{t=aR
goto h
}
aS=aR
aT=Q+5
goto aV
a6:c=a5
goto b
a7:Fn37790(m,9260620,9132116,641,9153686)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aQ:if aZ==0{goto a7
}
a0=Fn36056(m,l0,o+8)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if a0== -1{goto e
}
V= *_i32(a,uint32(o)+12)
a1= *_i32(a,uint32(o)+8)
W=V+a1
*_i32(a,uint32(l0)+24)=W
dd= *_i32(a,uint32(l0)+28)
if uint32(W)<uint32(dd){goto a8
}
a2= -1
a9: *_i32(a,uint32(l0)+8)=a2
i=a1-1
if 536870911<uint32(i){goto e
}
a3=int32(*_u8(a,uint32(V)))
if 7<uint32(a3){goto e
}
a4=V+1
df=Fn37982(m,a4,0,i)
a=m.M
if df!=0{goto e
}
dg= *_i32(a,uint32(l0)+40)
X=Fn36085(m,i,dg)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
*_i32(a,uint32(U))=X
if X==0{goto l
}
if i!=0{goto ba
}
bb: *_i32(a,uint32(aZ))=i<<3-a3
a5=a0
bc:m.G0=o+16
goto a6
l:a5= -1
goto bc
e: *_i32(a,uint32(U))=0
goto l
a8:de=int32(*_u8(a,uint32(W)))
a2=de
goto a9
ba:base.MemoryCopy(m,X,a4,i)
goto bb
aK:dm=int32(*_u8(a,uint32(Y)))
ba=dm
goto aL
aM:w=0
goto g
aN:Z=0
bd:aa=Z+4
if bc&-4!=aa{Z=aa
goto bd
}
ab= *_i32(a,uint32(aa+v-3))
bf=8
bg=int32(uint32((ab^base.I32_rotr(ab,int32(16)))&-16711936)>>(uint(bf)%32))^base.I32_rotr(ab,bf)
if be==0{w=bg
goto g
}
bh=bg
bi=Z+5
goto aO
aJ:dt= *_i32(a,uint32(x)+4)
du= *_i32(a,uint32(x))
y=dt+du
*_i32(a,uint32(l0)+24)=y
dv= *_i32(a,uint32(l0)+28)
if uint32(y)<uint32(dv){goto be
}
br= -1
bf: *_i32(a,uint32(l0)+8)=br
dx=0
*_u8(a,uint32(y))=uint8(dx)
c=bq
goto b
be:dw=int32(*_u8(a,uint32(y)))
br=dw
goto bf
aF:ad= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+24)=ad
dH= *_i32(a,uint32(l0)+28)
if uint32(ad)<uint32(dH){goto bg
}
bu= -1
bh: *_i32(a,uint32(l0)+8)=bu
goto aG
bg:dI=int32(*_u8(a,uint32(ad)))
bu=dI
goto bh
aH:bv= -1
goto aI
aB:dM=int32(*_u8(a,uint32(ae)))
bA=dM
goto aC
aD:if af!=0{goto bi
}
bj:dP= *_i32(a,uint32(g)+4)
dQ= *_i32(a,uint32(g))
bB=dP
bC=dQ
goto aE
bi:base.MemoryCopy(m,z,by,af)
goto bj
m:c=bK
goto b
bk:Fn37790(m,9260270,9132116,614,8804395)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aA:if A==0{goto bk
}
dS= *_i32(a,uint32(l0)+40)
e=Fn36085(m,8,dS)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
*_i32(a,uint32(A))=e
if e!=0{goto bl
}
bm:bK= -1
goto m
bl:bE=Fn36056(m,l0,e)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if bE!= -1{goto bn
}
*_i32(a,uint32(e)+4)=0
bo:d2= *_i32(a,uint32(A))
d3= *_i32(a,uint32(l0)+40)
Fn36083(m,d2,d3)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
*_i32(a,uint32(A))=0
goto bm
bn:bF= *_i32(a,uint32(e)+4)
bG= *_i32(a,uint32(e))
ag=bF+bG
*_i32(a,uint32(l0)+24)=ag
dV= *_i32(a,uint32(l0)+28)
if uint32(ag)<uint32(dV){goto bp
}
bH= -1
bq: *_i32(a,uint32(l0)+8)=bH
dX= *_i32(a,uint32(l0)+40)
B=Fn36085(m,bG+1,dX)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
*_i32(a,uint32(e)+4)=B
if B==0{goto bo
}
ah= *_i32(a,uint32(e))
if ah!=0{goto br
}
bI=B
bJ=0
bs:d1=0
*_u8(a,uint32(bJ+bI))=uint8(d1)
bK=bE
goto m
bp:dW=int32(*_u8(a,uint32(ag)))
bH=dW
goto bq
br:if ah!=0{goto bt
}
bu:dZ= *_i32(a,uint32(e)+4)
d0= *_i32(a,uint32(e))
bI=dZ
bJ=d0
goto bs
bt:base.MemoryCopy(m,B,bF,ah)
goto bu
aw:d9=int32(*_u8(a,uint32(ai)))
bQ=d9
goto ax
ay:base.MemoryCopy(m,bL,bP,l)
goto az
au:ak= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l0)+24)=ak
eg= *_i32(a,uint32(l0)+28)
if uint32(ak)<uint32(eg){goto bv
}
bU= -1
bw: *_i32(a,uint32(l0)+8)=bU
goto av
bv:eh=int32(*_u8(a,uint32(ak)))
bU=eh
goto bw
as:eB=int32(*_u8(a,uint32(al)))
bZ=eB
goto at
al:eO=int32(*_u8(a,uint32(an)))
b4=eO
goto am
aj:if c!= -1{p=c
J=b5
n=ao
goto x
}
goto ak
c:cN=ap+1
if cN!=b6{ap=cN
goto T
}
goto S
U:H= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=H+4
fq= *_i32(a,uint32(H))
*_i32(a,uint32(b)+60)=H+8
fr= *_i32(a,uint32(H)+4)
fs= *_i32(a,uint32(fq))
ft=m.T0[fs].(func(*base.Module,int32,int32,int32)int32)(m,l0,fr,1)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
goto c
ab:cC= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=cC+4
F= *_i32(a,uint32(l0)+40)
cD= *_i32(a,uint32(cC))
G= *_i32(a,uint32(cD))
if G!=0{goto bx
}
n: *_i32(a,uint32(cD))=0
goto c
aa:ct= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=ct+4
aq= *_i32(a,uint32(l0)+40)
cu= *_i32(a,uint32(ct))
E= *_i32(a,uint32(cu))
if E!=0{goto by
}
o: *_i32(a,uint32(cu))=0
goto c
ah:cr= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=cr+4
cs= *_i32(a,uint32(cr))
fc= *_i32(a,uint32(cs))
fd= *_i32(a,uint32(l0)+40)
Fn36084(m,fc,fd)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
*_i32(a,uint32(cs))=0
goto c
W:cn= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=cn+4
co= *_i32(a,uint32(cn))
e8= *_i32(a,uint32(co))
e9= *_i32(a,uint32(l0)+40)
Fn36083(m,e8,e9)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
cp=0
*_i32(a,uint32(co))=cp
cq= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=cq+4
fb= *_i32(a,uint32(cq))
*_i32(a,uint32(fb))=cp
goto c
Z:e7= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=e7+4
goto c
ag:cm= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=cm+8
e6= *_i32(a,uint32(cm)+4)
*_i32(a,uint32(e6))=0
goto c
Y:ck= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=ck+4
cl= *_i32(a,uint32(ck))
e3= *_i32(a,uint32(cl))
e4= *_i32(a,uint32(l0)+40)
Fn36090(m,e3,e4)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
*_i32(a,uint32(cl))=0
goto c
af:ci= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=ci+4
cj= *_i32(a,uint32(ci))
e0= *_i32(a,uint32(cj)+4)
e1= *_i32(a,uint32(l0)+40)
Fn36083(m,e0,e1)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
*_i64(a,uint32(cj))=0
goto c
X:cd= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=cd+4
ce= *_i32(a,uint32(cd))
eV= *_i32(a,uint32(ce))
eW= *_i32(a,uint32(l0)+40)
Fn36083(m,eV,eW)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
cf=0
*_i32(a,uint32(ce))=cf
cg= *_i32(a,uint32(b)+60)
ch=4
*_i32(a,uint32(b)+60)=cg+ch
eY= *_i32(a,uint32(cg))
*_i32(a,uint32(eY))=cf
eZ= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=eZ+ch
goto c
ae:ca= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=ca+4
cb= *_i32(a,uint32(ca))
cc=0
*_i32(a,uint32(cb)+4)=cc
*_i32(a,uint32(cb))=cc
goto c
ad:b9= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=b9+4
eU= *_i32(a,uint32(b9))
*_i32(a,uint32(eU))=0
goto c
ac:eT= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=eT+4
goto c
V:b7= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+60)=b7+4
b8= *_i32(a,uint32(b7))
eQ= *_i32(a,uint32(b8))
eR= *_i32(a,uint32(l0)+40)
Fn36083(m,eQ,eR)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
*_i32(a,uint32(b8))=0
goto c
bz:Fn37790(m,9436563,9118406,157,8431971)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
by:ar=E-8
cv=0
bA:cw=ar+4
as=cv+1
ff= *_i32(a,uint32(ar+8))
if ff!=0{ar=cw
cv=as
goto bA
}
if as!=1{goto bB
}
bC:if aq!=0{goto bD
}
bE:Fn38023(m,E)
a=m.M
goto o
bB:at=cw
cx=as
bF:fg= *_i32(a,uint32(at))
Fn36090(m,fg,aq)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
cy=1
cz=cx-cy
if cy<cz{at=at-4
cx=cz
goto bF
}
goto bC
bG:cB= *_i32(a,uint32(cA)+12)
if cB==0{goto bz
}
m.T0[cB].(func(*base.Module,int32,int32))(m,E,aq)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
goto o
bD:cA= *(*int32)(unsafe.Add(a,_consts[78]))
if cA!=0{goto bG
}
goto bE
bH:Fn37790(m,9436563,9118406,157,8431971)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bI:Fn37790(m,9436563,9118406,157,8431971)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bx:cE=0
au=G+4
bJ:av=cE+1
fk= *_i32(a,uint32(au))
cF=au+8
if fk!=0{cE=av
au=cF
goto bJ
}
if av!=1{goto bK
}
bL:if F!=0{goto bM
}
p:Fn38023(m,G)
a=m.M
goto n
bK:cG=av
aw=cF-16
bN:ax= *_i32(a,uint32(aw))
if ax==0{goto q
}
if F!=0{goto bO
}
bP:Fn38023(m,ax)
a=m.M
q:cJ=1
cK=cG-cJ
if cJ<cK{cG=cK
aw=aw-8
goto bN
}
goto bL
bQ:cI= *_i32(a,uint32(cH)+12)
if cI==0{goto bI
}
m.T0[cI].(func(*base.Module,int32,int32))(m,ax,F)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
goto q
bO:cH= *(*int32)(unsafe.Add(a,_consts[78]))
if cH!=0{goto bQ
}
goto bP
bR:cM= *_i32(a,uint32(cL)+12)
if cM==0{goto bH
}
m.T0[cM].(func(*base.Module,int32,int32))(m,G,F)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
goto n
bM:cL= *(*int32)(unsafe.Add(a,_consts[78]))
if cL!=0{goto bR
}
goto p
goto p
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
