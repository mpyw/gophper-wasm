//go:build !arm64 && !amd64

package p35
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p34"
"unsafe"
)
func Fn5991(m*base.Module,l0 int32)int64{a:=m.M
var b6,b,B,b7,ag,b8,o,b9,ca,d,ah,C,aL,ai,aM,cb int32
var D,p,aN,E,aO,aP,aQ,aj,aR,cc,e,ak,F,aS,al,aT int32
var cd,G,q,aU,H,aV,aW,aX,am,aY,ce,f,an,I,aZ,ao int32
var a0,cf,J,r,a1,K,a2,a3,a4,ap,a5,g,aq,L,a6,ar int32
var a7,cg,N,s,a8,O,a9,ba,bb,as,bc,c,at,P,bd,au int32
var be,ch,Q,t,bf,R,bg,bh,bi,av,bj,aw,ci,u,cj,ck int32
var h,ax,S,bk,ay,bl,cl,T,v,bm,U,bn,bo,bp,az,bq int32
var br,cm,i,n,aA,bs,bt,cn,V,w,bu,W,bv,bw,bx,aB int32
var by,co,cp,j,X,bz,aC,bA,cq,Y,x,bB,Z,bC,bD,bE int32
var aD,bF,aE,cr,y,cs,ct,k,aF,aa,bG,aG,bH,cu,ab,z int32
var bI,ac,bJ,bK,bL,aH,bM,cv,l,aI,ad,bN,aJ,bO,cw,ae int32
var A,bP,af,bQ,bR,bS,aK,bT,bU,bV,bW int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,cx int64
_,_,_=b9,cj,cs
b6=m.G0
b=b6-192
m.G0=b
*_i32(a,uint32(b)+188)=l0
B=b+96
*_i32(a,uint32(B)+24)=0
*_i64(a,uint32(B)+16)=3285377520
*_i64(a,uint32(B)+8)=1167088121787636990
*_i64(a,uint32(B))= -1167088121787636991
b7=int32(*_u8(a,uint32(l0)))
ag=b+80
b8=m.G0
o=b8-16
m.G0=o
if ag!=0{goto a
}
b:m.G0=o+16
d=b+96
ah=b+80
C=16
aL=0
ai= *_i32(a,uint32(d)+20)
aM=ai+128
*_i32(a,uint32(d)+20)=aM
cb= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=cb+base.B2i32(uint32(aM)<uint32(ai))+aL
D=int32(uint32(ai)>>3)&63
p=64-D
if uint32(p)<=uint32(C){goto c
}
aQ=D
aj=aL
d:aR=C-aj
if aR!=0{goto e
}
f:if b7==0{goto g
}
l=b+96
aI=l0+1
ad=20
bN=0
aJ= *_i32(a,uint32(l)+20)
bO=aJ+160
*_i32(a,uint32(l)+20)=bO
cw= *_i32(a,uint32(l)+24)
*_i32(a,uint32(l)+24)=cw+base.B2i32(uint32(bO)<uint32(aJ))+bN
ae=int32(uint32(aJ)>>3)&63
A=64-ae
if uint32(A)<=uint32(ad){goto h
}
bS=ae
aK=bN
i:bT=ad-aK
if bT!=0{goto j
}
k:bU=l0
l:bV=1
Fn9192(m,bU+bV,b+96)
a=m.M
bW= *_i32(a,uint32(b)+188)
*_u8(a,uint32(bW))=uint8(bV)
cx= *_i64(a,uint32(bW)+1)
m.G0=b+192
return cx
a: *_i64(a,uint32(o)+8)=0
b9=Fn37745(m,0,1000,o+8)
a=m.M
bX= *_i64(a,uint32(o)+8)
bY=1000000000
bZ=base.I64_div_u_s(bX,bY)
*_i64(a,uint32(ag))=bZ
ca=base.I32_div_u_s(base.I32_wrap_i64(bX-bZ*bY),int32(1000))
*_i64(a,uint32(ag)+8)=base.I64_extend_i32_u(ca)
goto b
c:aN=b+124
if p!=0{goto m
}
n:Fn9191(m,d,aN)
a=m.M
if uint32(D^127)<uint32(C){goto o
}
aP=p
p:aQ=0
aj=aP
goto d
m:base.MemoryCopy(m,aN+D,ah,p)
goto n
o:E=p
q:Fn9191(m,d,ah+E)
a=m.M
aO=E- -64
if uint32(E+127)<uint32(C){E=aO
goto q
}
aP=aO
goto p
e:base.MemoryCopy(m,d+aQ+28,ah+aj,aR)
goto f
g:cc=Fn14000(m)
a=m.M
*_i32(a,uint32(b)+72)=cc
e=b+96
ak=b+72
F=4
aS=0
al= *_i32(a,uint32(e)+20)
aT=al+32
*_i32(a,uint32(e)+20)=aT
cd= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=cd+base.B2i32(uint32(aT)<uint32(al))+aS
G=int32(uint32(al)>>3)&63
q=64-G
if uint32(q)<=uint32(F){goto r
}
aX=G
am=aS
s:aY=F-am
if aY!=0{goto t
}
u:ce=Fn14001(m)
a=m.M
*_i32(a,uint32(b)+72)=ce
f=b+96
an=b+72
I=4
aZ=0
ao= *_i32(a,uint32(f)+20)
a0=ao+32
*_i32(a,uint32(f)+20)=a0
cf= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=cf+base.B2i32(uint32(a0)<uint32(ao))+aZ
J=int32(uint32(ao)>>3)&63
r=64-J
if uint32(r)<=uint32(I){goto v
}
a4=J
ap=aZ
w:a5=I-ap
if a5!=0{goto x
}
y: *_i32(a,uint32(b)+76)=b+188
g=b+96
aq=b+76
L=4
a6=0
ar= *_i32(a,uint32(g)+20)
a7=ar+32
*_i32(a,uint32(g)+20)=a7
cg= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+24)=cg+base.B2i32(uint32(a7)<uint32(ar))+a6
N=int32(uint32(ar)>>3)&63
s=64-N
if uint32(s)<=uint32(L){goto z
}
bb=N
as=a6
A:bc=L-as
if bc!=0{goto B
}
C:c=b+96
*_i32(a,uint32(b)+76)=c
at=b+76
P=4
bd=0
au= *_i32(a,uint32(c)+20)
be=au+32
*_i32(a,uint32(c)+20)=be
ch= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=ch+base.B2i32(uint32(be)<uint32(au))+bd
Q=int32(uint32(au)>>3)&63
t=64-Q
if uint32(t)<=uint32(P){goto D
}
bi=Q
av=bd
E:bj=P-av
if bj!=0{goto F
}
G:aw=b+80
ci=m.G0
u=ci-16
m.G0=u
if aw!=0{goto H
}
I:m.G0=u+16
h=b+96
ax=b+80
S=16
bk=0
ay= *_i32(a,uint32(h)+20)
bl=ay+128
*_i32(a,uint32(h)+20)=bl
cl= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=cl+base.B2i32(uint32(bl)<uint32(ay))+bk
T=int32(uint32(ay)>>3)&63
v=64-T
if uint32(v)<=uint32(S){goto J
}
bp=T
az=bk
K:bq=S-az
if bq!=0{goto L
}
M:br=0
base.MemoryFill(m,b,br,int32(65))
cm=Fn14095(m,b,64)
a=m.M
if cm==br{goto N
}
O:co=Fn5951(m,b,16,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto P
}
if co==0{goto Q
}
R:aE=b+80
cr=m.G0
y=cr-16
m.G0=y
if aE!=0{goto S
}
T:m.G0=y+16
k=b+96
aF=b+80
aa=16
bG=0
aG= *_i32(a,uint32(k)+20)
bH=aG+128
*_i32(a,uint32(k)+20)=bH
cu= *_i32(a,uint32(k)+24)
*_i32(a,uint32(k)+24)=cu+base.B2i32(uint32(bH)<uint32(aG))+bG
ab=int32(uint32(aG)>>3)&63
z=64-ab
if uint32(z)<=uint32(aa){goto U
}
bL=ab
aH=bG
V:bM=aa-aH
if bM!=0{goto W
}
X:cv= *_i32(a,uint32(b)+188)
bU=cv
goto l
r:aU=b+124
if q!=0{goto Y
}
Z:Fn9191(m,e,aU)
a=m.M
if uint32(G^127)<uint32(F){goto aa
}
aW=q
ab:aX=0
am=aW
goto s
Y:base.MemoryCopy(m,aU+G,ak,q)
goto Z
aa:H=q
ac:Fn9191(m,e,ak+H)
a=m.M
aV=H- -64
if uint32(H+127)<uint32(F){H=aV
goto ac
}
aW=aV
goto ab
t:base.MemoryCopy(m,e+aX+28,ak+am,aY)
goto u
v:a1=b+124
if r!=0{goto ad
}
ae:Fn9191(m,f,a1)
a=m.M
if uint32(J^127)<uint32(I){goto af
}
a3=r
ag:a4=0
ap=a3
goto w
ad:base.MemoryCopy(m,a1+J,an,r)
goto ae
af:K=r
ah:Fn9191(m,f,an+K)
a=m.M
a2=K- -64
if uint32(K+127)<uint32(I){K=a2
goto ah
}
a3=a2
goto ag
x:base.MemoryCopy(m,f+a4+28,an+ap,a5)
goto y
z:a8=b+124
if s!=0{goto ai
}
aj:Fn9191(m,g,a8)
a=m.M
if uint32(N^127)<uint32(L){goto ak
}
ba=s
al:bb=0
as=ba
goto A
ai:base.MemoryCopy(m,a8+N,aq,s)
goto aj
ak:O=s
am:Fn9191(m,g,aq+O)
a=m.M
a9=O- -64
if uint32(O+127)<uint32(L){O=a9
goto am
}
ba=a9
goto al
B:base.MemoryCopy(m,g+bb+28,aq+as,bc)
goto C
D:bf=b+124
if t!=0{goto an
}
ao:Fn9191(m,c,bf)
a=m.M
if uint32(Q^127)<uint32(P){goto ap
}
bh=t
aq:bi=0
av=bh
goto E
an:base.MemoryCopy(m,bf+Q,at,t)
goto ao
ap:R=t
ar:Fn9191(m,c,at+R)
a=m.M
bg=R- -64
if uint32(R+127)<uint32(P){R=bg
goto ar
}
bh=bg
goto aq
F:base.MemoryCopy(m,c+bi+28,at+av,bj)
goto G
H: *_i64(a,uint32(u)+8)=0
cj=Fn37745(m,0,1000,u+8)
a=m.M
b0= *_i64(a,uint32(u)+8)
b1=1000000000
b2=base.I64_div_u_s(b0,b1)
*_i64(a,uint32(aw))=b2
ck=base.I32_div_u_s(base.I32_wrap_i64(b0-b2*b1),int32(1000))
*_i64(a,uint32(aw)+8)=base.I64_extend_i32_u(ck)
goto I
J:bm=b+124
if v!=0{goto as
}
at:Fn9191(m,h,bm)
a=m.M
if uint32(T^127)<uint32(S){goto au
}
bo=v
av:bp=0
az=bo
goto K
as:base.MemoryCopy(m,bm+T,ax,v)
goto at
au:U=v
aw:Fn9191(m,h,ax+U)
a=m.M
bn=U- -64
if uint32(U+127)<uint32(S){U=bn
goto aw
}
bo=bn
goto av
L:base.MemoryCopy(m,h+bp+28,ax+az,bq)
goto M
N:i=b+96
n=Fn37997(m,b)
a=m.M
aA= *_i32(a,uint32(i)+20)
bs=3
bt=aA+n<<(uint(bs)%32)
*_i32(a,uint32(i)+20)=bt
cn= *_i32(a,uint32(i)+24)
*_i32(a,uint32(i)+24)=cn+base.B2i32(uint32(bt)<uint32(aA))+int32(uint32(n)>>29)
V=int32(uint32(aA)>>(uint(bs)%32))&63
w=64-V
if uint32(w)<=uint32(n){goto ax
}
bx=V
aB=0
ay:by=n-aB
if by!=0{goto az
}
aA:goto O
ax:bu=b+124
if w!=0{goto aB
}
aC:Fn9191(m,i,bu)
a=m.M
if uint32(V^127)<uint32(n){goto aD
}
bw=w
aE:bx=0
aB=bw
goto ay
aB:base.MemoryCopy(m,bu+V,b,w)
goto aC
aD:W=w
aF:Fn9191(m,i,b+W)
a=m.M
bv=W- -64
if uint32(W+127)<uint32(n){W=bv
goto aF
}
bw=bv
goto aE
az:base.MemoryCopy(m,i+bx+28,b+aB,by)
goto aA
P:return 0
Q:j=b+96
X=16
bz=0
aC= *_i32(a,uint32(j)+20)
bA=aC+128
*_i32(a,uint32(j)+20)=bA
cq= *_i32(a,uint32(j)+24)
*_i32(a,uint32(j)+24)=cq+base.B2i32(uint32(bA)<uint32(aC))+bz
Y=int32(uint32(aC)>>3)&63
x=64-Y
if uint32(x)<=uint32(X){goto aG
}
bE=Y
aD=bz
aH:bF=X-aD
if bF!=0{goto aI
}
aJ:goto R
aG:bB=b+124
if x!=0{goto aK
}
aL:Fn9191(m,j,bB)
a=m.M
if uint32(Y^127)<uint32(X){goto aM
}
bD=x
aN:bE=0
aD=bD
goto aH
aK:base.MemoryCopy(m,bB+Y,b,x)
goto aL
aM:Z=x
aO:Fn9191(m,j,b+Z)
a=m.M
bC=Z- -64
if uint32(Z+127)<uint32(X){Z=bC
goto aO
}
bD=bC
goto aN
aI:base.MemoryCopy(m,j+bE+28,b+aD,bF)
goto aJ
S: *_i64(a,uint32(y)+8)=0
cs=Fn37745(m,0,1000,y+8)
a=m.M
b3= *_i64(a,uint32(y)+8)
b4=1000000000
b5=base.I64_div_u_s(b3,b4)
*_i64(a,uint32(aE))=b5
ct=base.I32_div_u_s(base.I32_wrap_i64(b3-b5*b4),int32(1000))
*_i64(a,uint32(aE)+8)=base.I64_extend_i32_u(ct)
goto T
U:bI=b+124
if z!=0{goto aP
}
aQ:Fn9191(m,k,bI)
a=m.M
if uint32(ab^127)<uint32(aa){goto aR
}
bK=z
aS:bL=0
aH=bK
goto V
aP:base.MemoryCopy(m,bI+ab,aF,z)
goto aQ
aR:ac=z
aT:Fn9191(m,k,aF+ac)
a=m.M
bJ=ac- -64
if uint32(ac+127)<uint32(aa){ac=bJ
goto aT
}
bK=bJ
goto aS
W:base.MemoryCopy(m,k+bL+28,aF+aH,bM)
goto X
h:bP=b+124
if A!=0{goto aU
}
aV:Fn9191(m,l,bP)
a=m.M
if uint32(ae^127)<uint32(ad){goto aW
}
bR=A
aX:bS=0
aK=bR
goto i
aU:base.MemoryCopy(m,bP+ae,aI,A)
goto aV
aW:af=A
aY:Fn9191(m,l,aI+af)
a=m.M
bQ=af- -64
if uint32(af+127)<uint32(ad){af=bQ
goto aY
}
bR=bQ
goto aX
j:base.MemoryCopy(m,l+bS+28,aI+aK,bT)
goto k
}
func Fn11891(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,mE,mF,mG,d,ax,fq,mH,mI,mJ,cs,mK,fr,mL,mM,mN int32
var mO,fs,mP,mQ,mR,ft,mS,mT,mU,C,mV,ct,mW,mX,mY,ay int32
var cu,cv,mZ,m0,fu,m1,fv,o,m2,m3,m4,fw,fx,fy,m5,cw int32
var m6,m7,m8,m9,na,fz,nb,fA,fB,fC,fD,nc,nd,ne,D,cx int32
var nf,fE,cy,fF,by,bz,fG,ng,nh,fH,cz,fI,cA,bA,fJ,az int32
var ni,nj,nk,nl,aA,fK,fL,nm,N,fM,fN,fO,cB,cC,fP,nn int32
var fQ,no,fR,cD,fS,cE,fT,fU,W,np,fV,nq,cF,nr,O,X int32
var ns,nt,P,fW,fX,Y,nu,nv,fY,fZ,cG,cH,f0,cI,f1,f2 int32
var cJ,nw,k,nx,ny,nz,nA,nB,l,bB,Q,F,nC,nD,f3,nE int32
var cK,nF,nG,cL,nH,nI,nJ,nK,nL,nM,nN,nO,nP,nQ,nR,nS int32
var nT,nU,nV,nW,nX,nY,nZ,n0,n1,bC,n2,n3,f4,n4,f5,n5 int32
var n6,n7,n8,n9,oa,cM,ob,f6,oc,f7,od,oe,of,og,oh,oi int32
var oj,ok,ol,bD,om,on,f8,oo,f9,op,oq,or,os,e,ot,y int32
var ga,ou,gb,ov,ow,ox,oy,oz,oA,oB,oC,cN,cO,oD,oE,oF int32
var oG,oH,oI,oJ,oK,oL,oM,oN,oO,gc,gd,oP,oQ,oR,oS,ge int32
var gf,oT,oU,gg,oV,oW,oX,oY,oZ,o0,o1,o2,gh,o3,gi,o4 int32
var gj,aB,o5,o6,o7,o8,r,o9,gk,pa,gl,pb,pc,pd,pe,pf int32
var pg,ph,pi,pj,gm,gn,cP,cQ,pk,pl,pm,pn,po,pp,pq,pr int32
var gp,ps,pt,pu,pv,z,pw,aC,px,gq,py,pz,pA,cR,gr,pB int32
var pC,pD,gs,gt,pE,pF,pG,pH,pI,pJ,pK,pL,n,pM,pN,gu int32
var pO,pP,bE,pQ,pR,cS,pS,pT,aD,pU,pV,pW,bF,pX,pY,pZ int32
var p0,gv,p1,p2,p3,p4,p5,p6,j,p7,bG,p8,gw,p9,qa,qb int32
var gx,qc,qd,qe,gy,qf,qg,qh,qi,qj,gz,qk,ql,qm,qn,qo int32
var qp,gA,qq,qr,gB,qs,qt,qu,qv,qw,qx,qy,gC,bH,qz,qA int32
var qB,gD,gE,gF,qC,qD,qE,qF,qG,gG,cT,qH,gH,aE,aF,cU int32
var gI,gJ,gK,cV,qI,gL,qJ,qK,qL,qM,gM,gN,qN,qO,bI,qP int32
var qQ,qR,cW,cX,gO,qS,gP,qT,gQ,qU,qV,Z,aa,qW,qX,qY int32
var qZ,q0,bJ,q1,gR,gS,q2,gT,gU,q3,cY,bK,q4,gV,gW,q5 int32
var gX,gY,q6,q7,q8,cZ,q9,ra,rb,rc,gZ,rd,re,rf,rg,ab int32
var ac,rh,ri,rj,rk,rl,g0,rm,g1,rn,g2,g3,g4,ro,g5,rp int32
var g6,rq,rr,c0,rs,rt,ru,rv,g7,rw,rx,ry,rz,R,rA,rB int32
var g8,rC,rD,rE,rF,rG,rH,rI,rJ,rK,rL,rM,i,g9,aG,aH int32
var rN,rO,rP,rQ,ha,rR,rS,hb,rT,hc,rU,rV,rW,rX,rY,rZ int32
var r0,r1,r2,r3,hd,c1,r4,he,aI,aJ,c2,hf,hg,hh,c3,r5 int32
var hi,r6,r7,r8,hj,hk,r9,sa,bL,sb,sc,sd,c4,c5,hl,se int32
var hm,sf,hn,sg,sh,si,sj,sk,ho,c6,sl,sm,c7,hp,sn,so int32
var sp,hq,hr,hs,c8,sq,ht,sr,ss,st,su,sv,sw,sx,sy,aK int32
var bM,c9,sz,sA,hu,sB,hv,hw,aL,hx,sC,hy,sD,hz,sE,hA int32
var sF,sG,sH,sI,sJ,hB,da,sK,hC,aM,aN,db,hD,hE,hF,dc int32
var sL,hG,sM,sN,sO,sP,hH,hI,sQ,sR,bN,sS,sT,sU,dd,de int32
var hJ,sV,hK,sW,hL,sX,sY,A,sZ,hM,s0,hN,s1,s2,s3,s4 int32
var s5,s6,s7,s8,s9,ta,tb,hO,df,tc,hP,aO,aP,dg,hQ,hR int32
var hS,dh,td,hT,te,tf,tg,th,hU,hV,ti,tj,bO,tk,tl,tm int32
var di,dj,hW,tn,to,tp,b,dk,tq,tr,x,ts,tt,dl,tu,tv int32
var dm,tw,dn,do,tx,hX,dp,dq,dr,hY,hZ,h0,ds,h1,dt,h2 int32
var ty,h3,tz,tA,tB,tC,tD,tE,tF,du,tG,tH,tI,tJ,tK,tL int32
var tM,tN,tO,tP,tQ,tR,tS,h4,tT,tU,ad,tV,h5,tW,dv,tX int32
var tY,dw,tZ,t0,t1,t2,t3,h6,t4,h7,t5,t6,h8,t7,h9,t8 int32
var t9,ia,ib,ic,ua,ub,id,dx,uc,ie,aQ,aR,dy,ig,ih,ii int32
var dz,ud,ij,ue,uf,ug,uh,ui,ik,il,uj,uk,bP,ul,um,un int32
var dA,dB,dC,im,uo,up,bQ,in,uq,ur,us,io,aS,bR,dD,ut int32
var uu,ip,uv,iq,ir,aT,is,uw,it,ux,iu,uy,iv,uz,dE,iw int32
var uA,uB,bS,ix,uC,iy,uD,iz,uE,uF,iA,dF,iB,uG,iC,uH int32
var iD,uI,uJ,uK,uL,uM,uN,ae,uO,uP,uQ,iE,uR,uS,iF,uT int32
var uU,iG,uV,u,dG,S,uW,uX,uY,uZ,u0,u1,u2,dH,iH,bT int32
var iI,iJ,iK,iL,u3,u4,u5,u6,iM,u7,u8,u9,va,vb,iN,vc int32
var vd,ve,dI,vf,vg,vh,vi,af,iO,vj,vk,vl,vm,vn,vo,vp int32
var vq,vr,vs,vt,vu,v,vv,vw,vx,iP,vy,vz,vA,vB,vC,vD int32
var aU,vE,iQ,vF,vG,vH,vI,iR,iS,vJ,vK,vL,ag,iT,vM,aV int32
var dJ,dK,vN,vO,iU,vP,iV,bU,vQ,vR,vS,vT,vU,vV,vW,vX int32
var vY,aW,dL,dM,vZ,v0,iW,v1,iX,bV,v2,v3,v4,w,s,dN int32
var iY,dO,v5,v6,v7,v8,v9,wa,wb,aX,wc,wd,dP,we,wf,wg int32
var wh,iZ,i0,wi,dQ,wj,wk,dR,wl,wm,wn,dS,wo,wp,wq,wr int32
var ws,wt,wu,wv,ww,wx,wy,wz,wA,wB,wC,i1,wD,wE,wF,dT int32
var wG,dU,dV,wH,i2,dW,dX,dY,i3,i4,i5,dZ,i6,d0,i7,wI int32
var wJ,i8,wK,wL,wM,wN,wO,i9,wP,wQ,wR,wS,wT,wU,wV,ja int32
var wW,wX,jb,jc,wY,wZ,G,jd,w0,w1,w2,w3,w4,ah,bW,aY int32
var d1,d2,w5,w6,je,w7,jf,ai,jg,d3,w8,w9,xa,jh,xb,xc int32
var xd,xe,xf,xg,ji,xh,xi,xj,xk,T,xl,xm,U,xn,xo,xp int32
var xq,xr,xs,xt,jj,xu,xv,xw,xx,xy,xz,xA,xB,f,aZ,xC int32
var xD,xE,bX,a0,aj,a1,xF,ak,xG,xH,xI,xJ,xK,a2,bY,d4 int32
var xL,xM,jk,xN,jl,al,jm,jn,xO,xP,xQ,d5,jo,d6,xR,jp int32
var a3,a4,d7,jq,jr,js,d8,xS,jt,xT,xU,xV,bZ,xW,xX,xY int32
var xZ,x0,x1,b0,d9,b1,x2,ea,eb,a5,ju,ec,jv,jw,jx,ed int32
var x3,jy,jz,jA,x4,am,x5,E,jB,x6,x7,x8,jC,x9,ya,yb int32
var yc,yd,jD,ye,yf,yg,jE,yh,yi,a6,yj,jF,a7,a8,ee,jG int32
var jH,jI,ef,yk,jJ,yl,ym,yn,yo,yp,jK,jL,yq,yr,b2,ys int32
var yt,yu,eg,eh,b3,a9,yv,jM,yw,yx,jN,jO,yy,yz,b4,yA int32
var yB,yC,ei,ej,an,ao,jP,yD,yE,yF,jQ,yG,yH,b5,yI,yJ int32
var yK,yL,yM,yN,B,ba,yO,yP,yQ,yR,bb,ek,el,yS,yT,jR int32
var yU,jS,H,jT,jU,yV,yW,yX,ap,jV,jW,jX,em,jY,yY,yZ int32
var y0,bc,en,jZ,y1,j0,y2,y3,y4,b6,j1,j2,y5,j3,y6,j4 int32
var b7,y7,y8,y9,za,zb,zc,zd,ze,eo,j5,j6,zf,j7,j8,zg int32
var zh,zi,j9,t,zj,ka,zk,h,kb,b8,kc,aq,I,ar,ep,eq int32
var kd,b9,er,es,ke,zl,zm,zn,zo,zp,zq,zr,zs,kf,zt,zu int32
var zv,zw,zx,zy,kg,bd,ca,et,zz,zA,kh,zB,ki,be,zC,kj int32
var kk,zD,zE,kl,km,zF,zG,zH,zI,eu,cb,zJ,zK,as,J,bf int32
var bg,kn,zL,ko,zM,zN,zO,zP,zQ,kp,kq,zR,zS,zT,zU,zV int32
var zW,cc,g,zX,zY,K,kr,zZ,z0,z1,z2,z3,ks,kt,z4,z5 int32
var z6,z7,ku,z8,z9,kv,kw,Aa,Ab,Ac,kx,Ad,Ae,Af,ky,kz int32
var kA,Ag,Ah,kB,kC,kD,ev,Ai,Aj,kE,bh,kF,kG,Ak,V,Al int32
var kH,Am,kI,An,Ao,Ap,Aq,Ar,bi,ew,ex,As,At,kJ,Au,kK int32
var L,kL,kM,kN,Av,Aw,Ax,Ay,Az,AA,at,AB,AC,kO,AD,AE int32
var kP,AF,AG,kQ,AH,AI,c,AJ,p,AK,kR,AL,AM,kS,kT,AN int32
var bj,kU,cd,ey,kV,AO,kW,AP,ez,AQ,kX,AR,ce,eA,eB,kY int32
var AS,kZ,AT,bk,eC,eD,AU,cf,AV,k0,cg,AW,k1,AX,AY,k2 int32
var AZ,A0,bl,k3,k4,A1,eE,k5,k6,eF,eG,k7,k8,k9,la,lb int32
var A2,A3,eH,lc,bm,A4,ld,A5,ch,eI,A6,le,A7,A8,A9,lf int32
var Ba,lg,Bb,Bc,lh,eJ,Bd,eK,Be,li,lj,Bf,Bg,lk,ll,lm int32
var eL,Bh,ln,eM,ci,eN,Bi,cj,Bj,eO,eP,Bk,Bl,lo,Bm,Bn int32
var Bo,lp,bn,Bp,eQ,bo,bp,eR,lq,lr,ls,eS,Bq,lt,Br,lu int32
var Bs,lv,lw,Bt,Bu,ck,Bv,Bw,Bx,cl,eT,lx,eU,By,Bz,BA int32
var ly,BB,lz,BC,eV,BD,eW,lA,BE,BF,lB,lC,lD,eX,BG,lE int32
var BH,BI,lF,lG,lH,BJ,BK,cm,eY,lI,bq,br,eZ,BL,BM,lJ int32
var BN,lK,lL,bs,BO,lM,BP,lN,BQ,lO,BR,lP,BS,lQ,BT,e0 int32
var e1,e2,e3,e4,e5,lR,e6,BU,BV,BW,BX,BY,lS,BZ,lT,B0 int32
var e7,e8,bt,au,e9,av,fa,B1,lU,lV,aw,fb,lW,lX,lY,lZ int32
var cn,B2,fc,fd,l2,fe,l3,B3,B4,l4,B5,l5,B6,B7,l6,B8 int32
var B9,Ca,Cb,Cc,Cd,l7,ff,Ce,l8,Cf,l9,Cg,ma,Ch,mb,Ci int32
var Cj,co,Ck,Cl,Cm,Cn,Co,Cp,mc,fg,Cq,md,bu,bv,fh,me int32
var mf,mg,fi,Cr,mh,Cs,Ct,Cu,mi,mj,Cv,Cw,cp,Cx,Cy,Cz int32
var fj,fk,bw,cq,fl,CA,CB,mk,CC,ml,bx,CD,mm,mn,mo,mp int32
var CE,mq,fm,mr,CF,CG,ms,CH,mt,CI,mu,CJ,mv,mw,CK,CL int32
var CM,mx,CN,my,CO,CP,CQ,CR,CS,CT,CU int32
var mz,CV,CW,fn,CX,mA,mB,CY,CZ,C0,C1,C2,C3,C4,C5,C6 int64
var C7,C8,C9,Da,Db,Dc,mC,fo,mD,fp,cr,Dd,De,Df,Dg,Dh int64
var Di,Dj,Dk,Dl,Dm,Dn,Do int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=mP,nb,ny,nL,nR,nW,n8,od,og,oG,o5,pl,pn,ps,pE,pJ
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=pY,p2,qt,qZ,rd,rk,rw,rF,rY,sx,s1,s6,tC,tG,tQ,t2
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=t5,t8,ua,uE,u7,vf,vq,wB,wU,xb,xh,x9,zc,zw,zG,z0
_,_,_,_,_,_=Ah,Ay,B9,Cc,Co,CV
q=0
mE=m.G0
mF=m.G4
if mE-mF<65536{goto bg
}
mG=m.G0
m.G0=mG-32
d=m.G0
ax=int32(*_u16(a,uint32(l1)))
if ax&65534==64{goto bh
}
fq=4
bi:mH= *_i32(a,uint32(l1+fq))
*(*int32)(unsafe.Add(a,_consts[0]))=mH
mI= *(*int32)(unsafe.Add(a,_consts[1]))
if mI!=0{goto bj
}
if ax<=511{goto bk
}
switch ax-512{case 0,1,2,3,4,38:goto z
case 5:goto bl
case 6:goto bm
case 7:goto bn
case 8:goto bo
case 9:goto bp
case 10,11:goto bq
case 12,13:goto br
case 14,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,36,37:goto Y
case 15:goto bs
case 16:goto bt
case 17:goto bu
case 18:goto bv
case 19:goto bw
case 35:goto bx
default:}
if ax-771!=0{goto z
}
rM=m.G0
i=rM-80
m.G0=i
g9= *_i32(a,uint32(l1)+16)
aG= *_i32(a,uint32(l1)+12)
aH= *_i32(a,uint32(l1)+8)
rN=int32(*_u16(a,uint32(aH)))
if rN!=771{goto Z
}
rO=int32(*_u16(a,uint32(aH)+2))
if rO==1{goto Z
}
rP= *_i32(a,uint32(aH)+12)
if rP!=0{goto by
}
if aG==0{goto A
}
ha=9155202
bz:Fn13870(m,64,ha,0)
a=m.M
rR=m.ExcPending
if rR!=0{goto a
}
bA:sh= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(i)<=uint32(sh){goto g
}
si= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,i+56,aH)
a=m.M
sj=m.ExcPending
if sj!=0{goto a
}
Fn11892(m,si,i+56,aH)
a=m.M
sk=m.ExcPending
if sk!=0{goto a
}
ho= *(*int32)(unsafe.Add(a,_consts[4]))
c6= *_i32(a,uint32(ho)+64)
sl=int32(*_u8(a,uint32(i)+56))
if sl!=2{goto h
}
if c6==0{goto h
}
sm= *_i32(a,uint32(ho)+68)
c7=sm+c6*28
hp=c7-1
sn=int32(*_u8(a,uint32(hp)))
if sn!=2{goto h
}
so= *_i32(a,uint32(c7-16))
sp= *_i32(a,uint32(i)+64)
if so!=sp{goto h
}
hq=1
hr=int32(*_u8(a,uint32(c7-28)+24))
switch hr-16{case 0,1,2,3,4,5,32,98,99,106,107,122,132,138:c8=hq
goto aa
case 6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,100,101,102,103,104,105,108,109,110,111,112,113,114,115,116,117,118,119,120,121,123,124,125,126,127,128,129,130,131,133,134,135,136,137:goto ab
default:}
hs=hr-180
if 16<uint32(hs){goto ab
}
if int32(1)<<(uint(hs)%32)&82433!=0{c8=hq
goto aa
}
ab:c8=0
aa:if c8==0{goto h
}
sq=18
*_u8(a,uint32(hp))=uint8(sq)
h:ht=0
sr=Fn11847(m,ht,43,i+56,ht)
a=m.M
ss=m.ExcPending
if ss!=0{goto a
}
*_i32(a,uint32(sr)+8)=0
st= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(i)<=uint32(st){goto g
}
su= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,i+32,aG)
a=m.M
sv=m.ExcPending
if sv!=0{goto a
}
Fn11892(m,su,i+32,aG)
a=m.M
sw=m.ExcPending
if sw!=0{goto a
}
sx=Fn11887(m,l0,31,i+32,0)
a=m.M
sy=m.ExcPending
if sy!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[4]))
bM= *_i32(a,uint32(aK)+64)
*_i32(a,uint32(aK)+64)=bM+1
c9= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(bM)<uint32(c9){goto bB
}
*(*int32)(unsafe.Add(a,_consts[5]))=c9<<2
sA= *_i32(a,uint32(aK)+68)
hu=Fn11463(m,sA,c9*112)
a=m.M
sB=m.ExcPending
if sB!=0{goto a
}
*_i32(a,uint32(aK)+68)=hu
hv=hu
bC:hw=28
aL=hv+bM*hw
hx=42
*_i32(a,uint32(aL)+24)=hx
*_i64(a,uint32(aL)+4)= -1
*_i64(a,uint32(aL)+12)=4294967295
sC= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(aL)+4)=0
*_i32(a,uint32(aL)+20)=sC
hy= *(*int32)(unsafe.Add(a,_consts[4]))
sD= *_i32(a,uint32(hy)+68)
hz=sD+c6*hw
sE=int32(*_u8(a,uint32(hz)+24))
if sE==hx{goto bD
}
hA=8
bE:sF= *_i32(a,uint32(hy)+64)
*_i32(a,uint32(hz+hA))=sF
sG= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(i)<=uint32(sG){goto g
}
sH= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,i+8,g9)
a=m.M
sI=m.ExcPending
if sI!=0{goto a
}
Fn11892(m,sH,i+8,g9)
a=m.M
sJ=m.ExcPending
if sJ!=0{goto a
}
hB=0
da=Fn11887(m,hB,31,i+8,hB)
a=m.M
sK=m.ExcPending
if sK!=0{goto a
}
hC=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(da)+27)=uint8(hC)
if hC==1{goto bF
}
sN= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(da)+12)=sN
bG:hJ= *(*int32)(unsafe.Add(a,_consts[4]))
sV= *_i32(a,uint32(hJ)+68)
hK=sV+bM*28
sW=int32(*_u8(a,uint32(hK)+24))
if sW==42{goto bH
}
hL=8
bI:sX= *_i32(a,uint32(hJ)+64)
*_i32(a,uint32(hK+hL))=sX
bJ:m.G0=i+80
m.G0=d
b:CU=m.G0
m.G0=CU+32
return
bg:base.Wasm_trap_unreachable()
for{}
bh:fq=20
goto bi
bj:Fn11915(m,l0,l1,0)
a=m.M
mJ=m.ExcPending
if mJ==0{m.G0=d
goto b
}
a:return
bK:Fn11863(m)
a=m.M
CT=m.ExcPending
if CT!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bL:Dm= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+16)=Dm
Dn= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+8)=Dn
Do= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0))=Do
m.G0=d
goto b
Y:base.Wasm_trap_unreachable()
for{}
bx:AI=m.G0
c=AI-80
m.G0=c
AJ= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(c)<=uint32(AJ){goto B
}
p= *_i32(a,uint32(l1)+12)
AK= *(*int32)(unsafe.Add(a,_consts[3]))
kR= *_i32(a,uint32(l1)+8)
Fn11891(m,c+56,kR)
a=m.M
AL=m.ExcPending
if AL!=0{goto a
}
Fn11892(m,AK,c+56,kR)
a=m.M
AM=m.ExcPending
if AM!=0{goto a
}
kS= *(*int32)(unsafe.Add(a,_consts[4]))
kT= *_i32(a,uint32(kS)+44)
*_i32(a,uint32(kS)+44)=kT+1
AN=2
*_u8(a,uint32(c)+32)=uint8(AN)
*_i32(a,uint32(c)+40)=kT
bj= *_i32(a,uint32(p)+8)
if bj==0{ll=q
lm=q
goto ac
}
kU=p+12
if bj!=1{goto bM
}
eB=q
kY=q
bN:AS= *_i32(a,uint32(kU+kY<<2))
kZ= *_i32(a,uint32(AS)+8)
if kZ==0{bk=eB
goto ad
}
AT= *_i32(a,uint32(kZ)+8)
bk=AT+eB
ad:eC=bj
eD=0
bO:AU= *_i32(a,uint32(kU+eD<<2))
cf= *_i32(a,uint32(AU)+8)
if cf==0{bl=eC
goto C
}
AV= *_i32(a,uint32(cf)+8)
if AV==0{bl=eC
goto C
}
k0=0
cg=cf+12
bP:Fn11853(m,cg)
a=m.M
AW=m.ExcPending
if AW!=0{goto a
}
k1= *_i32(a,uint32(cg))
AX=int32(*_u16(a,uint32(k1)))
if AX!=64{goto bQ
}
AY=int32(*_u8(a,uint32(k1)+16))
switch AY-4{case 0,2:goto bR
default:}
bQ:A1= *_i32(a,uint32(p)+8)
eE=A1
k5=0
bS:if eE==0{eH=q
goto ae
}
k6=eE
eF=p+12
eG=q
bT:k7= *_i32(a,uint32(eF))
k8= *_i32(a,uint32(k7)+8)
k9=0
if base.B2i32(k8==k9)&(eG&1)==k9{goto bU
}
A2= *_i32(a,uint32(k7)+4)
*(*int32)(unsafe.Add(a,_consts[0]))=A2
Fn13872(m,64,8773112,0)
a=m.M
A3=m.ExcPending
if A3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bV:AA=m.G0
at=AA-32
m.G0=at
AB= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(AB)<uint32(at){goto bW
}
Fn11863(m)
a=m.M
AH=m.ExcPending
if AH!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bX:Ay=Fn11864(m,l0,l1,1,0,-1)
a=m.M
Az=m.ExcPending
if Az!=0{goto a
}
m.G0=d
goto b
bY:Ap=Fn11856(m,l0+8,l1)
a=m.M
Aq=m.ExcPending
if Aq!=0{goto a
}
if Ap!=0{goto bZ
}
bi= *(*int32)(unsafe.Add(a,_consts[4]))
ew= *_i32(a,uint32(bi)+64)
*_i32(a,uint32(bi)+64)=ew+1
ex= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(ew)<uint32(ex){goto b0
}
*(*int32)(unsafe.Add(a,_consts[5]))=ex<<2
At= *_i32(a,uint32(bi)+68)
kJ=Fn11463(m,At,ex*112)
a=m.M
Au=m.ExcPending
if Au!=0{goto a
}
*_i32(a,uint32(bi)+68)=kJ
kK=kJ
b1:L=kK+ew*28
*_i32(a,uint32(L)+4)= -1
*_i32(a,uint32(L)+24)=33554589
*_i64(a,uint32(L)+8)= -1
kL= *(*int32)(unsafe.Add(a,_consts[4]))
kM= *_i32(a,uint32(kL)+44)
kN=1
*_i32(a,uint32(kL)+44)=kM+kN
Av= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(L)+12)=kM
Aw=2
*_u8(a,uint32(l0))=uint8(Aw)
*_i32(a,uint32(L)+16)=0
*_i32(a,uint32(L)+20)=Av
Ax= *_i32(a,uint32(L)+12)
*_i32(a,uint32(l0)+8)=Ax
*_i32(a,uint32(L)+4)=kN
b2:m.G0=d
goto b
b3:ka=0
zk=m.G0
h=zk-48
m.G0=h
*_u8(a,uint32(h))=uint8(ka)
kb=h+8
b8=h+32
kc= -1
aq=kc
I=ka
ar=kc
ep=q
eq=l1+12
kd=q
b4:b9= *_i32(a,uint32(eq))
er=int32(*_u16(a,uint32(b9)+2))
if er&3==0{goto o
}
es=int32(*_u16(a,uint32(b9)))
if base.B2i32(es!=512)&base.B2i32(es!=256)!=0{goto o
}
if er&1!=0{goto b5
}
if er&2==0{goto o
}
if es!=256{goto o
}
ke=9077892
b6:Fn13870(m,8192,ke,0)
a=m.M
zl=m.ExcPending
if zl!=0{goto a
}
o:zm= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(h)<=uint32(zm){goto b7
}
zn= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,h+24,b9)
a=m.M
zo=m.ExcPending
if zo!=0{goto a
}
Fn11892(m,zn,h+24,b9)
a=m.M
zp=m.ExcPending
if zp!=0{goto a
}
zq=int32(*_u8(a,uint32(h)+24))
if zq==1{goto b8
}
kj=int32(*_u8(a,uint32(h)))
if I==0{goto b9
}
if kj&255!=1{eu=ar
cb=I
goto af
}
zE= *(*int32)(unsafe.Add(a,_consts[4]))
kl=ar
km=zE
ca:zF= *_i32(a,uint32(km)+68)
zG=Fn11930(m,zF+aq*28,l0,I,h)
a=m.M
zH=m.ExcPending
if zH!=0{goto a
}
zI=0
*_u8(a,uint32(h))=uint8(zI)
eu=kl
cb=I+1
af:zJ=Fn11927(m,l0,cb,h+24)
a=m.M
zK=m.ExcPending
if zK!=0{goto a
}
as=aq
J=cb+1
bf=eu
bg=zJ
D:kn=kd+1
zL= *_i32(a,uint32(l1)+8)
if uint32(kn)<uint32(zL){aq=as
I=J
ar=bf
ep=bg
eq=eq+4
kd=kn
goto b4
}
if J==0{goto cb
}
zS=int32(*_u8(a,uint32(h)))
if zS!=1{goto cc
}
zT= *(*int32)(unsafe.Add(a,_consts[4]))
zU= *_i32(a,uint32(zT)+68)
zV=Fn11930(m,zU+as*28,l0,J,h)
a=m.M
zW=m.ExcPending
if zW!=0{goto a
}
cc=J+1
g=zV
cd:zX= *(*int32)(unsafe.Add(a,_consts[4]))
zY= *_i32(a,uint32(zX)+68)
K=zY+bf*28
switch cc-1{case 0:goto ce
case 1:goto cf
default:}
*_i32(a,uint32(K)+16)=cc
Ah=28088596
kB= *(*int32)(unsafe.Add(a,_consts[4]))
kC= *_i32(a,uint32(kB)+44)
kD=1
*_i32(a,uint32(kB)+44)=kC+kD
*_i32(a,uint32(g)+12)=kC
ev=2
*_u8(a,uint32(l0))=uint8(ev)
*_u8(a,uint32(g)+27)=uint8(ev)
Ai=56
*_u8(a,uint32(g)+24)=uint8(Ai)
Aj= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l0)+8)=Aj
kE= *(*int32)(unsafe.Add(a,_consts[4]))
bh= *_i32(a,uint32(kE)+44)
*_i32(a,uint32(kE)+44)=bh+kD
*_i32(a,uint32(g)+4)=bh
kF=cc<<(uint(ev)%32)+12
if 32<=uint32(kF){goto cg
}
ch:if K!=g{goto ci
}
i:m.G0=h+48
m.G0=d
goto b
cj:yN=m.G0
B=yN-32
m.G0=B
ba= *_i32(a,uint32(l1)+8)
yO=Fn11861(m,l0+8,ba)
a=m.M
yP=m.ExcPending
if yP!=0{goto a
}
if yO!=0{goto ck
}
yR=int32(*_u16(a,uint32(ba)))
if yR==64{goto cl
}
y7= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(B)<=uint32(y7){goto cm
}
y8= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,B+8,ba)
a=m.M
y9=m.ExcPending
if y9!=0{goto a
}
Fn11892(m,y8,B+8,ba)
a=m.M
za=m.ExcPending
if za!=0{goto a
}
zb=int32(*_u8(a,uint32(B)+8))
if zb==1{goto cn
}
zc=Fn11887(m,l0,157,B+8,0)
a=m.M
zd=m.ExcPending
if zd!=0{goto a
}
ag:m.G0=B+32
m.G0=d
goto b
bl:Fn11913(m,l0,l1,0)
a=m.M
yM=m.ExcPending
if yM!=0{goto a
}
m.G0=d
goto b
co:b5= *_i32(a,uint32(l1)+8)
yI=int32(*_u8(a,uint32(b5)+4))
if yI&64==0{goto cp
}
cq:yK=int32(*_u16(a,uint32(l1)+2))
Fn11914(m,l0,b5,int32(uint32(yK&2048)>>11),0)
a=m.M
yL=m.ExcPending
if yL!=0{goto a
}
m.G0=d
goto b
cr:Fn11912(m,l0,l1,0)
a=m.M
yH=m.ExcPending
if yH!=0{goto a
}
m.G0=d
goto b
cs:xB=m.G0
f=xB-48
m.G0=f
aZ=l0+8
xC=Fn11855(m,aZ,l1)
a=m.M
xD=m.ExcPending
if xD!=0{goto a
}
if xC!=0{goto ct
}
bX= -1
a0=q
aj=1
cu:a1= *_i32(a,uint32(l1+12+a0<<2))
if a1==0{goto cv
}
cw:ak= *_i32(a,uint32(a1)+8)
xG=int32(*_u16(a,uint32(a1)))
if xG==258{goto cx
}
xV=int32(*_u16(a,uint32(a1)+2))
bZ= *_i32(a,uint32(a1)+12)
if bZ==0{goto cy
}
xW= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(f)<=uint32(xW){goto p
}
xX= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,f,bZ)
a=m.M
xY=m.ExcPending
if xY!=0{goto a
}
Fn11892(m,xX,f,bZ)
a=m.M
xZ=m.ExcPending
if xZ!=0{goto a
}
x0=int32(*_u8(a,uint32(f)))
if x0!=1{E=f
goto e
}
x1=int32(*_u8(a,uint32(f)+16))
if x1!=6{E=f
goto e
}
b0= *_i32(a,uint32(f)+8)
d9=int32(*_i8(a,uint32(b0)+20))
if 57<d9{E=f
goto e
}
b1= *_i32(a,uint32(b0)+16)
if d9<=47{goto cz
}
cA:ea=b0+20
eb=f+24
a5=0
ju=int32(*_u8(a,uint32(ea)))
ec=base.B2i32(ju==45)
jv=ea+ec
mC=int64(*_i8(a,uint32(jv)))
if base.B2i32(1<uint32(b1))&base.B2i32(mC==48)!=0{am=a5
goto j
}
if 19<b1-ec{am=a5
goto j
}
fo=mC-48
*_i64(a,uint32(eb))=fo
if ju==45{goto cB
}
jw=1
cC:if b1!=jw{goto cD
}
cr=fo
cE:x4=int32(*_u8(a,uint32(ea)))
if x4==45{goto cF
}
if cr<0{am=a5
goto j
}
cG:am=1
j:if am==0{E=f
goto e
}
Fn13803(m,f+8)
a=m.M
x5=m.ExcPending
if x5!=0{goto a
}
*_i32(a,uint32(f)+16)=4
Dd= *_i64(a,uint32(f)+24)
*_i64(a,uint32(f)+8)=Dd
E=f
e:jB=xV&65535
if jB!=0{goto cH
}
yb= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(f)<=uint32(yb){goto p
}
yc= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,f+24,ak)
a=m.M
yd=m.ExcPending
if yd!=0{goto a
}
jD=yc
cI:Fn11892(m,jD,f+24,ak)
a=m.M
ye=m.ExcPending
if ye!=0{goto a
}
if a0==0{goto cJ
}
a6=Fn11847(m,0,72,f+24,E)
a=m.M
yj=m.ExcPending
if yj!=0{goto a
}
jF=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(a6)+27)=uint8(jF)
if jF==1{goto cK
}
ym= *_i32(a,uint32(aZ))
*_i32(a,uint32(a6)+12)=ym
b3=a6
a9=bX
ah:yv= *_i32(a,uint32(b3)+16)
jM=0
*_i32(a,uint32(b3)+16)=yv|base.B2i32(jB!=jM)
if bZ==jM{an=a9
ao=aj
goto q
}
yw=int32(*_u8(a,uint32(f)))
if yw!=1{an=a9
ao=aj
goto q
}
yx=int32(*_u8(a,uint32(f)+16))
an=a9
ao=base.B2i32(yx!=6)&aj
q:jP=a0+1
yD= *_i32(a,uint32(l1)+8)
if uint32(jP)<uint32(yD){bX=an
a0=jP
aj=ao
goto cu
}
if ao!=0{goto ai
}
yE= *(*int32)(unsafe.Add(a,_consts[4]))
yF= *_i32(a,uint32(yE)+68)
jQ=yF+an*28
yG= *_i32(a,uint32(jQ)+16)
*_i32(a,uint32(jQ)+16)=yG|2
ai:m.G0=f+48
m.G0=d
goto b
cL:xk=m.G0
T=xk-16
m.G0=T
xl= *_i32(a,uint32(l1)+8)
Fn13870(m,8192,9089282,0)
a=m.M
xm=m.ExcPending
if xm!=0{goto a
}
U=Fn11437(m)
a=m.M
xn=m.ExcPending
if xn!=0{goto a
}
*_i32(a,uint32(U)+16)=10
*_i64(a,uint32(U)+8)=0
*_i64(a,uint32(U))=94489280513
xo=0
*_u8(a,uint32(U)+30)=uint8(xo)
Dc= *(*int64)(unsafe.Add(a,_consts[6]))
*_i64(a,uint32(U)+20)=Dc
xp=int32(*(*uint16)(unsafe.Add(a,_consts[7])))
*_u16(a,uint32(U)+28)=uint16(xp)
*_i32(a,uint32(T)+8)=262
*_i32(a,uint32(T))=U
xq=Fn11648(m,T)
a=m.M
xr=m.ExcPending
if xr!=0{goto a
}
xs=Fn11661(m,128,xl)
a=m.M
xt=m.ExcPending
if xt!=0{goto a
}
jj=Fn11653(m,516,xq,xs)
a=m.M
xu=m.ExcPending
if xu!=0{goto a
}
xv= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(T)<=uint32(xv){goto cM
}
xx= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,l0,jj)
a=m.M
xy=m.ExcPending
if xy!=0{goto a
}
Fn11892(m,xx,l0,jj)
a=m.M
xz=m.ExcPending
if xz!=0{goto a
}
Fn13803(m,T)
a=m.M
xA=m.ExcPending
if xA!=0{goto a
}
m.G0=T+16
m.G0=d
goto b
cN:w4=m.G0
ah=w4-32
m.G0=ah
bW= *_i32(a,uint32(l1)+8)
aY= *(*int32)(unsafe.Add(a,_consts[4]))
d1= *_i32(a,uint32(aY)+64)
*_i32(a,uint32(aY)+64)=d1+1
d2= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(d1)<uint32(d2){goto cO
}
*(*int32)(unsafe.Add(a,_consts[5]))=d2<<2
w6= *_i32(a,uint32(aY)+68)
je=Fn11463(m,w6,d2*112)
a=m.M
w7=m.ExcPending
if w7!=0{goto a
}
*_i32(a,uint32(aY)+68)=je
jf=je
cP:ai=jf+d1*28
*_i32(a,uint32(ai)+4)= -1
*_i32(a,uint32(ai)+24)=33554489
*_i64(a,uint32(ai)+8)= -1
jg= *(*int32)(unsafe.Add(a,_consts[4]))
d3= *_i32(a,uint32(jg)+44)
*_i32(a,uint32(jg)+44)=d3+1
w8= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(ai)+12)=d3
*_i32(a,uint32(ai)+16)=0
*_i32(a,uint32(ai)+20)=w8
w9=2
*_u8(a,uint32(ah)+8)=uint8(w9)
*_i32(a,uint32(ah)+16)=d3
xa=int32(*_u16(a,uint32(bW)))
if xa==256{goto cQ
}
xd= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(ah)<=uint32(xd){goto cR
}
xe= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,l0,bW)
a=m.M
xf=m.ExcPending
if xf!=0{goto a
}
Fn11892(m,xe,l0,bW)
a=m.M
xg=m.ExcPending
if xg!=0{goto a
}
cS:ji=0
xh=Fn11847(m,ji,58,ah+8,ji)
a=m.M
xi=m.ExcPending
if xi!=0{goto a
}
m.G0=ah+32
m.G0=d
goto b
cT:v4=m.G0
w=v4-32
m.G0=w
s= *_i32(a,uint32(l1)+8)
dN=int32(*_u16(a,uint32(s)))
switch dN-512{case 0:goto cU
case 1,2,3:goto cV
default:}
iY=int32(*_u16(a,uint32(l1)))
if dN!=256{goto cW
}
aX= *_i32(a,uint32(s)+8)
wc=int32(*_u16(a,uint32(aX)))
if wc!=64{goto r
}
wd=int32(*_u8(a,uint32(aX)+16))
if wd!=6{goto E
}
dP= *_i32(a,uint32(aX)+8)
we= *_i32(a,uint32(dP)+16)
if we!=7{goto E
}
wf= *_i32(a,uint32(dP)+20)
wg= *_i32(a,uint32(dP+23))
if wf^1112493127|(wg^1397506370)!=0{goto E
}
wh=1
*_u8(a,uint32(l0))=uint8(wh)
if iY&65535==264{goto cX
}
iZ=2
cY: *_i32(a,uint32(l0)+16)=iZ
s:m.G0=w+32
m.G0=d
goto b
cZ:vL=m.G0
ag=vL-32
m.G0=ag
iT= *_i32(a,uint32(l1)+8)
vM=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if vM&2!=0{goto c0
}
c1:vR= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(vR)<uint32(ag){goto c2
}
Fn11863(m)
a=m.M
v3=m.ExcPending
if v3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bt:vu=m.G0
v=vu-48
m.G0=v
vv= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(vv)<uint32(v){goto c3
}
Fn11863(m)
a=m.M
vK=m.ExcPending
if vK!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c4:vi=m.G0
af=vi-32
m.G0=af
iO= *_i32(a,uint32(l1)+8)
Fn11885(m)
a=m.M
vj=m.ExcPending
if vj!=0{goto a
}
vk= *(*int32)(unsafe.Add(a,_consts[4]))
vl=int32(*_u8(a,uint32(vk)+5))
if vl&16==0{goto c5
}
Fn13872(m,64,8642511,0)
a=m.M
vs=m.ExcPending
if vs!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bu:uV=m.G0
u=uV-48
m.G0=u
dG= *_i32(a,uint32(l1)+12)
S= *_i32(a,uint32(l1)+8)
uW= *(*int32)(unsafe.Add(a,_consts[4]))
uX= *_i32(a,uint32(uW)+4)
Fn11885(m)
a=m.M
uY=m.ExcPending
if uY!=0{goto a
}
if dG!=0{goto c6
}
dH=0
c7:if S!=0{goto c8
}
vf=Fn11887(m,l0,160,0,dH)
a=m.M
vg=m.ExcPending
if vg!=0{goto a
}
F:m.G0=u+48
m.G0=d
goto b
c9:uN=m.G0
ae=uN-32
m.G0=ae
uO= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(ae)<=uint32(uO){goto da
}
uQ= *(*int32)(unsafe.Add(a,_consts[3]))
iE= *_i32(a,uint32(l1)+8)
Fn11891(m,ae+8,iE)
a=m.M
uR=m.ExcPending
if uR!=0{goto a
}
Fn11892(m,uQ,ae+8,iE)
a=m.M
uS=m.ExcPending
if uS!=0{goto a
}
iF=0
uT=Fn11847(m,iF,136,ae+8,iF)
a=m.M
uU=m.ExcPending
if uU!=0{goto a
}
iG=1
*_i32(a,uint32(uT)+16)=iG
*_u8(a,uint32(l0))=uint8(iG)
*_i32(a,uint32(l0)+16)=4
*_i64(a,uint32(l0)+8)=1
m.G0=ae+32
m.G0=d
goto b
bw:tp=m.G0
b=tp-96
m.G0=b
dk= *_i32(a,uint32(l1)+12)
tq= *(*int32)(unsafe.Add(a,_consts[9]))
tr= *(*int32)(unsafe.Add(a,_consts[1]))
x= *_i32(a,uint32(l1)+8)
Fn11894(m,x)
a=m.M
ts=m.ExcPending
if ts!=0{goto a
}
tt=int32(*_u16(a,uint32(x)))
if tt!=256{goto t
}
dl= *_i32(a,uint32(x)+8)
tu=int32(*_u16(a,uint32(dl)))
if tu!=64{goto t
}
tv=int32(*_u8(a,uint32(dl)+16))
if tv!=6{goto t
}
dm= *_i32(a,uint32(dl)+8)
tw= *(*int32)(unsafe.Add(a,_consts[10]))
dn= *_i32(a,uint32(tw)+88)
if dm==dn{goto aj
}
do= *_i32(a,uint32(dm)+16)
tx= *_i32(a,uint32(dn)+16)
if do!=tx{goto t
}
hX=20
dp=0
if do==dp{dt=dp
goto ak
}
dq=dm+hX
dr=dn+hX
hY=do
db:hZ=int32(*_u8(a,uint32(dq)))
h0=int32(*_u8(a,uint32(dr)))
if hZ==h0{goto dc
}
dt=hZ-h0
ak:if dt==0{goto aj
}
t:h2=Fn11440(m)
a=m.M
ty=m.ExcPending
if ty!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[9]))=h2
h3=0
Fn13253(m,h2,h3,8760,h3)
a=m.M
tz=m.ExcPending
if tz!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=1
tA= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(b)<=uint32(tA){goto G
}
tB= *(*int32)(unsafe.Add(a,_consts[3]))
tC=Fn11900(m,b+72,x,3,0)
a=m.M
tD=m.ExcPending
if tD!=0{goto a
}
Fn11892(m,tB,b+72,x)
a=m.M
tE=m.ExcPending
if tE!=0{goto a
}
tF= *(*int32)(unsafe.Add(a,_consts[4]))
du= *_i32(a,uint32(tF)+64)
tG=Fn11887(m,l0,169,b+72,0)
a=m.M
tH=m.ExcPending
if tH!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=0
tI=int32(*_u16(a,uint32(x)))
if tI==512{goto dd
}
tK= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(b)<=uint32(tK){goto G
}
tL= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,b+24,dk)
a=m.M
tM=m.ExcPending
if tM!=0{goto a
}
Fn11892(m,tL,b+24,dk)
a=m.M
tN=m.ExcPending
if tN!=0{goto a
}
de: *(*int32)(unsafe.Add(a,_consts[1]))=2
tO= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(b)<=uint32(tO){goto G
}
tP= *(*int32)(unsafe.Add(a,_consts[3]))
tQ=Fn11900(m,b+48,x,1,0)
a=m.M
tR=m.ExcPending
if tR!=0{goto a
}
Fn11892(m,tP,b+48,x)
a=m.M
tS=m.ExcPending
if tS!=0{goto a
}
h4= *(*int32)(unsafe.Add(a,_consts[4]))
tT= *_i32(a,uint32(h4)+68)
tU= *_i32(a,uint32(h4)+64)
ad=tT+tU*28
tV=int32(*_u16(a,uint32(x)))
switch tV-512{case 0:goto df
case 1,2:goto dg
case 3:goto dh
default:}
di:t2=Fn11887(m,b,22,b+48,b+24)
a=m.M
t3=m.ExcPending
if t3!=0{goto a
}
H:id=0
dx=Fn11887(m,id,31,b,id)
a=m.M
uc=m.ExcPending
if uc!=0{goto a
}
ie=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(dx)+27)=uint8(ie)
if ie==1{goto dj
}
uf= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(dx)+12)=uf
dk:dC= *(*int32)(unsafe.Add(a,_consts[9]))
im= *_i32(a,uint32(dC)+20)
if im==0{dF=du
goto al
}
uo= *_i32(a,uint32(dC)+8)
up= *_i32(a,uint32(dC)+16)
bQ=up
in=im
dl:uq=int32(*_u8(a,uint32(bQ+8)))
if uq==0{goto dm
}
ur= *_i32(a,uint32(bQ))
us=int32(*_u8(a,uint32(ur)))
switch us-2{case 0,2:goto dn
default:}
dm:io=in-1
if io!=0{bQ=bQ+(32-uo<<2&16)
in=io
goto dl
}
dF=du
al:iB= *(*int32)(unsafe.Add(a,_consts[4]))
uG= *_i32(a,uint32(iB)+68)
iC=uG+dF*28
uH=int32(*_u8(a,uint32(iC)+24))
if uH==42{goto do
}
iD=8
dp:uI= *_i32(a,uint32(iB)+64)
*_i32(a,uint32(iC+iD))=uI
uJ= *(*int32)(unsafe.Add(a,_consts[9]))
Fn13313(m,uJ)
a=m.M
uK=m.ExcPending
if uK!=0{goto a
}
uL= *(*int32)(unsafe.Add(a,_consts[9]))
Fn11459(m,uL)
a=m.M
uM=m.ExcPending
if uM!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=tr
*(*int32)(unsafe.Add(a,_consts[9]))=tq
m.G0=b+96
m.G0=d
goto b
bv:sY=m.G0
A=sY-48
m.G0=A
sZ= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(A)<=uint32(sZ){goto am
}
hM= *_i32(a,uint32(l1)+12)
s0= *(*int32)(unsafe.Add(a,_consts[3]))
hN= *_i32(a,uint32(l1)+8)
s1=Fn11900(m,A+24,hN,3,0)
a=m.M
s2=m.ExcPending
if s2!=0{goto a
}
Fn11892(m,s0,A+24,hN)
a=m.M
s3=m.ExcPending
if s3!=0{goto a
}
s4= *(*int32)(unsafe.Add(a,_consts[4]))
s5= *_i32(a,uint32(s4)+64)
s6=Fn11887(m,l0,169,A+24,0)
a=m.M
s7=m.ExcPending
if s7!=0{goto a
}
s8= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(A)<=uint32(s8){goto am
}
s9= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,A,hM)
a=m.M
ta=m.ExcPending
if ta!=0{goto a
}
Fn11892(m,s9,A,hM)
a=m.M
tb=m.ExcPending
if tb!=0{goto a
}
hO=0
df=Fn11887(m,hO,31,A,hO)
a=m.M
tc=m.ExcPending
if tc!=0{goto a
}
hP=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(df)+27)=uint8(hP)
if hP==1{goto dq
}
tf= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(df)+12)=tf
dr:hW= *(*int32)(unsafe.Add(a,_consts[4]))
tn= *_i32(a,uint32(hW)+68)
to= *_i32(a,uint32(hW)+64)
*_i32(a,uint32(tn+s5*28)+8)=to
m.G0=A+48
m.G0=d
goto b
ds:rz=m.G0
R=rz-32
m.G0=R
rA= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(rA)<uint32(R){goto dt
}
Fn11863(m)
a=m.M
rL=m.ExcPending
if rL!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
du:rg=m.G0
ab=rg-32
m.G0=ab
ac= *_i32(a,uint32(l1)+8)
Fn11894(m,ac)
a=m.M
rh=m.ExcPending
if rh!=0{goto a
}
ri=int32(*_u16(a,uint32(ac)))
switch ri-513{case 0,1:goto dv
case 2:goto dw
default:}
rq= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(ab)<=uint32(rq){goto dx
}
rr= *(*int32)(unsafe.Add(a,_consts[3]))
c0=Fn11900(m,ab+8,ac,2,0)
a=m.M
rs=m.ExcPending
if rs!=0{goto a
}
Fn11892(m,rr,ab+8,ac)
a=m.M
rt=m.ExcPending
if rt!=0{goto a
}
if c0==0{goto an
}
ru=int32(*_u8(a,uint32(c0)+24))
if ru!=87{goto an
}
*_i32(a,uint32(c0)+16)=4
an:rv=int32(*_u16(a,uint32(l1)))
if rv==270{goto dy
}
g7=35
dz:rw=Fn11887(m,l0,g7,ab+8,0)
a=m.M
rx=m.ExcPending
if rx!=0{goto a
}
ao:m.G0=ab+32
m.G0=d
goto b
dA:qV=m.G0
Z=qV-32
m.G0=Z
aa= *_i32(a,uint32(l1)+8)
Fn11894(m,aa)
a=m.M
qW=m.ExcPending
if qW!=0{goto a
}
qX=int32(*_u16(a,uint32(aa)))
switch qX-513{case 0,1:goto dB
case 2:goto dC
default:}
q7= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(Z)<=uint32(q7){goto dD
}
q8= *(*int32)(unsafe.Add(a,_consts[3]))
cZ=Fn11900(m,Z+8,aa,2,0)
a=m.M
q9=m.ExcPending
if q9!=0{goto a
}
Fn11892(m,q8,Z+8,aa)
a=m.M
ra=m.ExcPending
if ra!=0{goto a
}
if cZ==0{goto ap
}
rb=int32(*_u8(a,uint32(cZ)+24))
if rb!=87{goto ap
}
*_i32(a,uint32(cZ)+16)=4
ap:rc=int32(*_u16(a,uint32(l1)))
if rc==272{goto dE
}
gZ=37
dF:rd=Fn11887(m,l0,gZ,Z+8,0)
a=m.M
re=m.ExcPending
if re!=0{goto a
}
aq:m.G0=Z+32
m.G0=d
goto b
br:p6=m.G0
j=p6-48
m.G0=j
p7= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(j)<=uint32(p7){goto I
}
bG= *_i32(a,uint32(l1)+12)
p8= *(*int32)(unsafe.Add(a,_consts[3]))
gw= *_i32(a,uint32(l1)+8)
Fn11891(m,j+24,gw)
a=m.M
p9=m.ExcPending
if p9!=0{goto a
}
Fn11892(m,p8,j+24,gw)
a=m.M
qa=m.ExcPending
if qa!=0{goto a
}
qb=int32(*_u8(a,uint32(j)+24))
if qb==1{goto dG
}
qw= *(*int32)(unsafe.Add(a,_consts[4]))
qx= *_i32(a,uint32(qw)+64)
qy=int32(*_u16(a,uint32(l1)))
if qy==524{goto dH
}
gC=47
dI:bH=Fn11847(m,0,gC,j+24,0)
a=m.M
qz=m.ExcPending
if qz!=0{goto a
}
qA=int32(*_u8(a,uint32(j)+24))
if qA==2{goto dJ
}
gD= *(*int32)(unsafe.Add(a,_consts[4]))
gE= *_i32(a,uint32(gD)+44)
*_i32(a,uint32(gD)+44)=gE+1
*_i32(a,uint32(bH)+12)=gE
dK:gF=2
*_u8(a,uint32(l0))=uint8(gF)
*_u8(a,uint32(bH)+27)=uint8(gF)
qC= *_i32(a,uint32(bH)+12)
*_i32(a,uint32(l0)+8)=qC
qD= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(j)<=uint32(qD){goto I
}
qE= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,j,bG)
a=m.M
qF=m.ExcPending
if qF!=0{goto a
}
Fn11892(m,qE,j,bG)
a=m.M
qG=m.ExcPending
if qG!=0{goto a
}
gG=0
cT=Fn11847(m,gG,52,j,gG)
a=m.M
qH=m.ExcPending
if qH!=0{goto a
}
gH=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(cT)+27)=uint8(gH)
if gH==1{goto dL
}
qK= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(cT)+12)=qK
dM:gO= *(*int32)(unsafe.Add(a,_consts[4]))
qS= *_i32(a,uint32(gO)+68)
gP=qS+qx*28
qT=int32(*_u8(a,uint32(gP)+24))
if qT==42{goto dN
}
gQ=8
dO:qU= *_i32(a,uint32(gO)+64)
*_i32(a,uint32(gP+gQ))=qU
dP:m.G0=j+48
m.G0=d
goto b
dQ:pL=m.G0
n=pL-48
m.G0=n
pM= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(pM)<uint32(n){goto dR
}
Fn11863(m)
a=m.M
p0=m.ExcPending
if p0!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
dS:pv=m.G0
z=pv-32
m.G0=z
pw= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(pw)<uint32(z){goto dT
}
Fn11863(m)
a=m.M
pI=m.ExcPending
if pI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
bq:o8=m.G0
r=o8-48
m.G0=r
o9= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(r)<=uint32(o9){goto ar
}
gk= *_i32(a,uint32(l1)+12)
pa= *(*int32)(unsafe.Add(a,_consts[3]))
gl= *_i32(a,uint32(l1)+8)
Fn11891(m,r+24,gl)
a=m.M
pb=m.ExcPending
if pb!=0{goto a
}
Fn11892(m,pa,r+24,gl)
a=m.M
pc=m.ExcPending
if pc!=0{goto a
}
pd= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(r)<=uint32(pd){goto ar
}
pe= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,r,gk)
a=m.M
pf=m.ExcPending
if pf!=0{goto a
}
Fn11892(m,pe,r,gk)
a=m.M
pg=m.ExcPending
if pg!=0{goto a
}
ph=int32(*_u8(a,uint32(r)+24))
if ph!=1{goto as
}
pi=int32(*_u8(a,uint32(r)))
if pi!=1{goto as
}
pj=1
*_u8(a,uint32(l0))=uint8(pj)
gm=8
gn=l0+gm
cP=r+gm
cQ=r+32
pk=int32(*_u16(a,uint32(l1)))
if pk==522{goto dU
}
pn=Fn13698(m,gn,cP,cQ)
a=m.M
po=m.ExcPending
if po!=0{goto a
}
dV:Fn13803(m,cQ)
a=m.M
pp=m.ExcPending
if pp!=0{goto a
}
Fn13803(m,cP)
a=m.M
pq=m.ExcPending
if pq!=0{goto a
}
dW:m.G0=r+48
m.G0=d
goto b
bp:os=m.G0
e=os-48
m.G0=e
ot= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(e)<=uint32(ot){goto at
}
y=int32(*_u16(a,uint32(l1)+2))
ga= *_i32(a,uint32(l1)+12)
ou= *(*int32)(unsafe.Add(a,_consts[3]))
gb= *_i32(a,uint32(l1)+8)
Fn11891(m,e+24,gb)
a=m.M
ov=m.ExcPending
if ov!=0{goto a
}
Fn11892(m,ou,e+24,gb)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
ox= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(e)<=uint32(ox){goto at
}
oy= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,e,ga)
a=m.M
oz=m.ExcPending
if oz!=0{goto a
}
Fn11892(m,oy,e,ga)
a=m.M
oA=m.ExcPending
if oA!=0{goto a
}
oB=int32(*_u8(a,uint32(e)+24))
if oB!=1{goto J
}
oC=int32(*_u8(a,uint32(e)))
if oC!=1{goto J
}
cN=e+32
cO=e+8
oD=Fn11851(m,y,cN,cO)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
if oD!=0{goto J
}
oF= *_i32(a,uint32(y<<2)+uint32(_consts[11]))
oG=m.T0[oF].(func(*base.Module,int32,int32,int32)int32)(m,l0+8,cN,cO)
a=m.M
oH=m.ExcPending
if oH!=0{goto a
}
oI=1
*_u8(a,uint32(l0))=uint8(oI)
Fn13803(m,cN)
a=m.M
oJ=m.ExcPending
if oJ!=0{goto a
}
Fn13803(m,cO)
a=m.M
oK=m.ExcPending
if oK!=0{goto a
}
K:m.G0=e+48
m.G0=d
goto b
bo:nB=m.G0
l=nB-48
m.G0=l
bB=int32(*_u16(a,uint32(l1)+2))
Q= *_i32(a,uint32(l1)+12)
F= *_i32(a,uint32(l1)+8)
Fn11894(m,F)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
nD=int32(*_u16(a,uint32(F)))
switch nD-512{case 0:goto dX
case 1,2:goto dY
case 3:goto dZ
default:}
d0:nK= *(*int32)(unsafe.Add(a,_consts[12]))
nL=Fn11906(m,l+24,F,2,0)
a=m.M
nM=m.ExcPending
if nM!=0{goto a
}
nN= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(l)<=uint32(nN){goto L
}
nO= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,l,Q)
a=m.M
nP=m.ExcPending
if nP!=0{goto a
}
Fn11892(m,nO,l,Q)
a=m.M
nQ=m.ExcPending
if nQ!=0{goto a
}
nR=Fn11897(m,nK)
a=m.M
nS=m.ExcPending
if nS!=0{goto a
}
nT=Fn11887(m,l0,26,l+24,l)
a=m.M
nU=m.ExcPending
if nU!=0{goto a
}
*_i32(a,uint32(nT)+16)=bB
M:m.G0=l+48
m.G0=d
goto b
bs:mU=m.G0
C=mU-48
m.G0=C
mV= *_i32(a,uint32(l1)+12)
ct= *_i32(a,uint32(l1)+8)
mW=int32(*_u16(a,uint32(ct)))
if mW==71{goto d1
}
Fn11909(m,C+24,ct,512)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
d2:ay= *(*int32)(unsafe.Add(a,_consts[4]))
cu= *_i32(a,uint32(ay)+64)
*_i32(a,uint32(ay)+64)=cu+1
cv= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(cu)<uint32(cv){goto d3
}
*(*int32)(unsafe.Add(a,_consts[5]))=cv<<2
m0= *_i32(a,uint32(ay)+68)
fu=Fn11463(m,m0,cv*112)
a=m.M
m1=m.ExcPending
if m1!=0{goto a
}
*_i32(a,uint32(ay)+68)=fu
fv=fu
d4:o=fv+cu*28
*_i64(a,uint32(o)+4)= -1
*_i64(a,uint32(o)+12)=4294967295
m2=0
*_u16(a,uint32(o)+26)=uint16(m2)
m3=68
*_u8(a,uint32(o)+24)=uint8(m3)
m4= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(o)+20)=m4
if l0!=0{goto d5
}
d6:cw=int32(*_u8(a,uint32(C)+24))
if cw!=1{goto d7
}
m7=1
*_u8(a,uint32(o)+25)=uint8(m7)
m8= *_i32(a,uint32(C)+32)
m9=Fn11904(m,m8)
a=m.M
na=m.ExcPending
if na!=0{goto a
}
*_i32(a,uint32(o)+4)=m9
fz=int32(*_u8(a,uint32(o)+25))
if fz!=1{fU=fz
goto au
}
nb=28088596
fA= *(*int32)(unsafe.Add(a,_consts[4]))
fB= *_i32(a,uint32(fA)+56)
fC=4
*_i32(a,uint32(fA)+56)=fB+fC
*_i32(a,uint32(o)+8)=fB
fD= *(*int32)(unsafe.Add(a,_consts[13]))
nc= *(*int32)(unsafe.Add(a,_consts[4]))
nd= *_i32(a,uint32(nc)+124)
ne= *_i32(a,uint32(o)+4)
D= *_i32(a,uint32(nd+ne<<(uint(fC)%32))+16)
mz= *_i64(a,uint32(D)+8)
if mz==0{goto d8
}
fn=mz
d9:cx= *_i32(a,uint32(fD)+16)
nf= *_i32(a,uint32(fD)+12)
fE= *_i32(a,uint32(cx+(nf|base.I32_wrap_i64(fn))<<2))
if fE== -1{goto ea
}
cy=fE+cx
fF= *_i32(a,uint32(cy)+24)
if fF==D{cA=cy
goto av
}
by=cy
bz=fF
eb:CX= *_i64(a,uint32(by)+16)
if CX!=fn{goto N
}
if bz==0{goto N
}
fG= *_i32(a,uint32(bz)+16)
ng= *_i32(a,uint32(D)+16)
if fG!=ng{goto N
}
nh=Fn37983(m,bz+20,D+20,fG)
a=m.M
if nh==0{cA=by
goto av
}
N:fH= *_i32(a,uint32(by)+12)
if fH== -1{goto ec
}
cz=fH+cx
fI= *_i32(a,uint32(cz)+24)
if fI!=D{by=cz
bz=fI
goto eb
}
cA=cz
av:bA=cA
aw:if bA!=0{goto ed
}
aA=0
fK= *(*int32)(unsafe.Add(a,_consts[14]))
if fK==aA{k=aA
goto c
}
fL= *_i32(a,uint32(fK)+4)
nm= *_i32(a,uint32(fL)+16)
N= *_i32(a,uint32(D)+16)
if nm!=N{k=aA
goto c
}
fM=20
fN=fL+fM
fO=D+fM
if fN==fO{goto ee
}
if N==0{goto ax
}
cB=fN
cC=fO
fP=N
ef:nn=int32(*_u8(a,uint32(cB)))
fQ=int32(*_u8(a,uint32(nn)+uint32(_consts[15])))
no=int32(*_u8(a,uint32(cC)))
fR=int32(*_u8(a,uint32(no)+uint32(_consts[15])))
if fQ==fR{goto eg
}
cE=fQ-fR
ay:if cE!=0{k=aA
goto c
}
fT= *(*int32)(unsafe.Add(a,_consts[14]))
if fT==0{k=aA
goto c
}
O=fT
u:X=0
ns= *_i32(a,uint32(O)+280)
nt= *_i32(a,uint32(ns)+64)
if nt!=8622{k=X
goto c
}
P= *_i32(a,uint32(O)+228)
if P==0{k=X
goto c
}
fW= *_i32(a,uint32(P)+4)
if fW&1!=0{goto eh
}
fX= *_i32(a,uint32(P)+12)
Y= *(*int32)(unsafe.Add(a,_consts[14]))
if fX==Y{goto ei
}
if fW&4!=0{k=X
goto c
}
nu=int32(*_u8(a,uint32(fX)+16))
if nu&8==0{k=X
goto c
}
if Y!=0{goto ej
}
ek:fY= *_i32(a,uint32(P)+16)
if fY!=0{goto el
}
fZ=P
em:cG= *_i32(a,uint32(fZ)+12)
if cG!=0{goto en
}
eo:if Y==0{goto ep
}
cI=Y
eq:f1=base.B2i32(cG==cI)
if f1==0{goto er
}
es:cJ=f1
az:if cJ==0{k=X
goto c
}
nw= *_i32(a,uint32(O)+228)
k=nw
c:nx= *_i32(a,uint32(l1)+4)
ny=Fn11918(m,C,mV,k,nx,0)
a=m.M
nz=m.ExcPending
if nz!=0{goto a
}
Fn11878(m,C)
a=m.M
nA=m.ExcPending
if nA!=0{goto a
}
m.G0=C+48
m.G0=d
goto b
bn:Fn11879(m,l0,l1,0)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
m.G0=d
goto b
bm:ft=0
Fn11877(m,l0,l1,ft,ft)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
m.G0=d
goto b
z:mN= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(d)<=uint32(mN){goto bK
}
mO= *(*int32)(unsafe.Add(a,_consts[3]))
fs=0
mP=Fn11900(m,l0,l1,fs,fs)
a=m.M
mQ=m.ExcPending
if mQ!=0{goto a
}
Fn11892(m,mO,l0,l1)
a=m.M
mR=m.ExcPending
if mR!=0{goto a
}
m.G0=d
goto b
et:cs= *_i32(a,uint32(l1)+8)
mK= *_i32(a,uint32(l1)+12)
fr= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=fr
*_i32(a,uint32(l0)+12)=mK
*_i32(a,uint32(l0)+8)=cs
if fr&65280!=0{goto eu
}
ev:mM=1
*_u8(a,uint32(l0))=uint8(mM)
m.G0=d
goto b
bk:switch ax+ -64{case 0:goto et
case 1:goto co
case 2,4,6,7,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,194,198,212,213,214,215,216,217,218:goto Y
case 3:goto bL
case 5,8:goto bX
case 65:goto cs
case 66:goto b3
case 192:goto z
case 193:goto cr
case 195,196:goto dQ
case 197:goto ds
case 199,200:goto cT
case 201:goto cN
case 202:goto cL
case 203:goto c9
case 204:goto cZ
case 205:goto dS
case 206,207:goto du
case 208,209:goto dA
case 210:goto c4
case 211:goto cj
case 219:goto bV
default:goto bY
}
eu:mL= *_i32(a,uint32(cs))
*_i32(a,uint32(cs))=mL+1
goto ev
d1:Fn11868(m,C+24,ct,0)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
goto d2
d3:mZ= *_i32(a,uint32(ay)+68)
fv=mZ
goto d4
d5:fw= *(*int32)(unsafe.Add(a,_consts[4]))
fx= *_i32(a,uint32(fw)+44)
*_i32(a,uint32(fw)+44)=fx+1
*_i32(a,uint32(o)+12)=fx
fy=2
*_u8(a,uint32(l0))=uint8(fy)
*_u8(a,uint32(o)+27)=uint8(fy)
m5= *_i32(a,uint32(o)+12)
*_i32(a,uint32(l0)+8)=m5
goto d6
au:W=0
if fU!=0{k=W
goto c
}
np= *_i32(a,uint32(o)+4)
if np&15!=1{k=W
goto c
}
fV= *(*int32)(unsafe.Add(a,_consts[4]))
if fV==0{k=W
goto c
}
nq=int32(*_u8(a,uint32(fV)+6))
if nq&64!=0{k=W
goto c
}
cF= *(*int32)(unsafe.Add(a,_consts[14]))
if cF==0{k=W
goto c
}
nr= *_i32(a,uint32(cF)+16)
if nr&2!=0{k=W
goto c
}
O=cF
goto u
d7: *_u8(a,uint32(o)+25)=uint8(cw)
m6= *_i32(a,uint32(C)+32)
*_i32(a,uint32(o)+4)=m6
fU=cw
goto au
d8:CV=Fn13772(m,D)
a=m.M
CW= *_i64(a,uint32(D)+8)
fn=CW
goto d9
ea:bA=0
goto aw
ec:bA=0
goto aw
ed:fJ= *(*int32)(unsafe.Add(a,_consts[8]))
az= *_i32(a,uint32(bA))
ni=int32(*_u8(a,uint32(az)))
if ni==1{goto ew
}
if fJ&8192==0{O=az
goto u
}
nj= *_i32(a,uint32(az)+360)
nk= *(*int32)(unsafe.Add(a,_consts[4]))
nl= *_i32(a,uint32(nk)+104)
if nj==nl{O=az
goto u
}
k=0
goto c
ew:if fJ&16==0{O=az
goto u
}
k=0
goto c
ee:cE=0
goto ay
ax:cE=base.B2i32(uint32(N)<uint32(N))-base.B2i32(uint32(N)<uint32(N))
goto ay
eg:cD=1
fS=fP-cD
if fS!=0{cB=cB+cD
cC=cC+cD
fP=fS
goto ef
}
goto ax
eh:k=P
goto c
ei:k=P
goto c
ej:nv=int32(*_u8(a,uint32(Y)+16))
if nv&8==0{k=X
goto c
}
goto ek
el:fZ=fY
goto em
en:cH=cG
ex:if Y==cH{goto ey
}
f0= *_i32(a,uint32(cH)+8)
if f0!=0{cH=f0
goto ex
}
goto eo
ey:cJ=1
goto az
ep:cJ=0
goto az
er:f2= *_i32(a,uint32(cI)+8)
if f2!=0{cI=f2
goto eq
}
goto es
L:Fn11863(m)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
dY:of= *(*int32)(unsafe.Add(a,_consts[12]))
og=Fn11898(m,l0,F,2)
a=m.M
oh=m.ExcPending
if oh!=0{goto a
}
oi= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(l)<=uint32(oi){goto L
}
oj= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,l,Q)
a=m.M
ok=m.ExcPending
if ok!=0{goto a
}
Fn11892(m,oj,l,Q)
a=m.M
ol=m.ExcPending
if ol!=0{goto a
}
bD=Fn11897(m,of)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
on=28
*_u8(a,uint32(bD)+24)=uint8(on)
f8=2
*_u8(a,uint32(bD)+27)=uint8(f8)
*_u8(a,uint32(l0))=uint8(f8)
oo= *_i32(a,uint32(bD)+16)
*_i32(a,uint32(bD)+16)=bB
f9=0
op=Fn11847(m,f9,137,l,f9)
a=m.M
oq=m.ExcPending
if oq!=0{goto a
}
*_i32(a,uint32(op)+16)=oo
goto M
k:n7= *(*int32)(unsafe.Add(a,_consts[12]))
n8=Fn11896(m,l0,F,2,0)
a=m.M
n9=m.ExcPending
if n9!=0{goto a
}
Fn11907(m,l,Q,F)
a=m.M
oa=m.ExcPending
if oa!=0{goto a
}
cM=Fn11897(m,n7)
a=m.M
ob=m.ExcPending
if ob!=0{goto a
}
f6=2
*_u8(a,uint32(cM)+27)=uint8(f6)
*_i32(a,uint32(cM)+16)=bB
oc=27
*_u8(a,uint32(cM)+24)=uint8(oc)
*_u8(a,uint32(l0))=uint8(f6)
f7=0
od=Fn11847(m,f7,137,l,f7)
a=m.M
oe=m.ExcPending
if oe!=0{goto a
}
goto M
dZ:nV= *(*int32)(unsafe.Add(a,_consts[12]))
nW=Fn11906(m,l0,F,2,0)
a=m.M
nX=m.ExcPending
if nX!=0{goto a
}
nY= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(l)<=uint32(nY){goto L
}
nZ= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,l,Q)
a=m.M
n0=m.ExcPending
if n0!=0{goto a
}
Fn11892(m,nZ,l,Q)
a=m.M
n1=m.ExcPending
if n1!=0{goto a
}
bC=Fn11897(m,nV)
a=m.M
n2=m.ExcPending
if n2!=0{goto a
}
n3=29
*_u8(a,uint32(bC)+24)=uint8(n3)
f4=2
*_u8(a,uint32(bC)+27)=uint8(f4)
*_u8(a,uint32(l0))=uint8(f4)
n4= *_i32(a,uint32(bC)+16)
*_i32(a,uint32(bC)+16)=bB
f5=0
n5=Fn11847(m,f5,137,l,f5)
a=m.M
n6=m.ExcPending
if n6!=0{goto a
}
*_i32(a,uint32(n5)+16)=n4
goto M
dX:f3= *_i32(a,uint32(F)+8)
nE=int32(*_u16(a,uint32(f3)))
if nE!=256{goto k
}
cK= *_i32(a,uint32(f3)+8)
nF=int32(*_u16(a,uint32(cK)))
if nF!=64{goto k
}
nG=int32(*_u8(a,uint32(cK)+16))
if nG!=6{goto k
}
cL= *_i32(a,uint32(cK)+8)
nH= *_i32(a,uint32(cL)+16)
if nH!=7{goto k
}
nI= *_i32(a,uint32(cL)+20)
nJ= *_i32(a,uint32(cL+23))
if nI^1112493127|(nJ^1397506370)!=0{goto k
}
goto d0
at:Fn11863(m)
a=m.M
o7=m.ExcPending
if o7!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
J:if y&65534==16{goto ez
}
if y!=8{aB=y
goto v
}
oT=int32(*_u8(a,uint32(e)+24))
if oT!=1{goto O
}
oU=int32(*_u8(a,uint32(e)+40))
switch oU-6{case 0:goto O
case 1:goto eA
default:}
Fn13646(m,e+32)
a=m.M
oX=m.ExcPending
if oX!=0{goto a
}
O:oY=int32(*_u8(a,uint32(e)))
if oY!=1{goto P
}
oZ=int32(*_u8(a,uint32(e)+16))
switch oZ-6{case 0:goto P
case 1:goto eB
default:}
Fn13646(m,e+8)
a=m.M
o2=m.ExcPending
if o2!=0{goto a
}
P:gh=8
o3=int32(*_u8(a,uint32(e)))
if o3==1{goto eC
}
gi=gh
eD:o4=int32(*_u8(a,uint32(e)+24))
if o4!=1{goto eE
}
gj=gi
eF:aB=gj
v:o5=Fn11887(m,l0,aB&255,e+24,e)
a=m.M
o6=m.ExcPending
if o6!=0{goto a
}
goto K
ez:oL=int32(*_u8(a,uint32(e)+24))
if oL==1{goto eG
}
oP=int32(*_u8(a,uint32(e)))
if oP!=1{aB=y
goto v
}
oQ=int32(*_u8(a,uint32(e)+16))
if uint32((oQ-4)&255)<253{aB=y
goto v
}
oR=Fn11887(m,l0,123,e+24,0)
a=m.M
oS=m.ExcPending
if oS!=0{goto a
}
ge=int32(*_u8(a,uint32(e)+16))
if y==16{goto eH
}
gf=int32(int64(int32(-1)<<(uint(ge)%32))+int64(int32(1022)))
eI: *_i32(a,uint32(oR)+16)=gf
goto K
eG:oM=int32(*_u8(a,uint32(e)+40))
if uint32((oM-4)&255)<253{aB=y
goto v
}
oN=Fn11887(m,l0,123,e,0)
a=m.M
oO=m.ExcPending
if oO!=0{goto a
}
gc=int32(*_u8(a,uint32(e)+40))
if y==16{goto eJ
}
gd=int32(int64(int32(-1)<<(uint(gc)%32))+int64(int32(1022)))
eK: *_i32(a,uint32(oN)+16)=gd
goto K
eJ:gd=int32(1)<<(uint(gc)%32)
goto eK
eH:gf=int32(1)<<(uint(ge)%32)
goto eI
eA:gg=e+24
oV=Fn11887(m,gg,51,gg,0)
a=m.M
oW=m.ExcPending
if oW!=0{goto a
}
*_i32(a,uint32(oV)+16)=6
goto O
eB:o0=Fn11887(m,e,51,e,0)
a=m.M
o1=m.ExcPending
if o1!=0{goto a
}
*_i32(a,uint32(o0)+16)=6
goto P
eC:gi=53
goto eD
eE:gj=gh
goto eF
ar:Fn11863(m)
a=m.M
pu=m.ExcPending
if pu!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
as:pr=int32(*_u16(a,uint32(l1)))
if pr==522{goto eL
}
gp=21
eM:ps=Fn11887(m,l0,gp,r,r+24)
a=m.M
pt=m.ExcPending
if pt!=0{goto a
}
goto dW
dU:pl=Fn13697(m,gn,cP,cQ)
a=m.M
pm=m.ExcPending
if pm!=0{goto a
}
goto dV
eL:gp=20
goto eM
aA:m.G0=z+32
m.G0=d
goto b
w:pJ=Fn11887(m,l0,aC&255,z+8,0)
a=m.M
pK=m.ExcPending
if pK!=0{goto a
}
goto aA
dT:aC=int32(*_u16(a,uint32(l1)+2))
px= *(*int32)(unsafe.Add(a,_consts[3]))
gq= *_i32(a,uint32(l1)+8)
Fn11891(m,z+8,gq)
a=m.M
py=m.ExcPending
if py!=0{goto a
}
Fn11892(m,px,z+8,gq)
a=m.M
pz=m.ExcPending
if pz!=0{goto a
}
pA=int32(*_u8(a,uint32(z)+8))
if pA!=1{goto w
}
cR=z+16
switch aC-13{case 0:goto eN
case 1:goto eO
default:}
if aC!=52{goto Q
}
eO:pD=int32(*_u8(a,uint32(z)+24))
if pD==5{goto w
}
Q:if aC==14{goto eP
}
gs=0
eQ:if aC==13{goto eR
}
gt=gs
eS:pE=m.T0[gt].(func(*base.Module,int32,int32)int32)(m,l0+8,cR)
a=m.M
pF=m.ExcPending
if pF!=0{goto a
}
pG=1
*_u8(a,uint32(l0))=uint8(pG)
Fn13803(m,cR)
a=m.M
pH=m.ExcPending
if pH!=0{goto a
}
goto aA
eN:gr=int32(*_u8(a,uint32(z)+24))
if gr==6{goto Q
}
if uint32(gr)<4{goto w
}
pB=Fn11850(m,cR)
a=m.M
pC=m.ExcPending
if pC!=0{goto a
}
if pB!=0{goto Q
}
goto w
eP:gs=9919
goto eQ
eR:gt=9918
goto eS
aB:m.G0=n+48
m.G0=d
goto b
aC:gv=n+32
p1= *(*int32)(unsafe.Add(a,_consts[16]))
p2=m.T0[p1].(func(*base.Module,int32,int32,int32)int32)(m,l0+8,gv,n)
a=m.M
p3=m.ExcPending
if p3!=0{goto a
}
p4=1
*_u8(a,uint32(l0))=uint8(p4)
Fn13803(m,gv)
a=m.M
p5=m.ExcPending
if p5!=0{goto a
}
goto aB
dR:pN= *(*int32)(unsafe.Add(a,_consts[3]))
gu= *_i32(a,uint32(l1)+8)
Fn11891(m,n+24,gu)
a=m.M
pO=m.ExcPending
if pO!=0{goto a
}
Fn11892(m,pN,n+24,gu)
a=m.M
pP=m.ExcPending
if pP!=0{goto a
}
bE=int32(*_u16(a,uint32(l1)))
pQ=int32(*_u8(a,uint32(n)+24))
if pQ!=1{bF=bE
goto R
}
*_i32(a,uint32(n)+8)=4
if bE&65535==259{goto eT
}
mA= -1
eU: *_i64(a,uint32(n))=mA
pR=int32(*_u8(a,uint32(n)+40))
switch pR-6{case 0:goto eV
case 1:bF=bE
default:goto aC
}
R: *_i32(a,uint32(n)+16)=4
pX=1
*_u8(a,uint32(n))=uint8(pX)
if bF&65535==259{goto eW
}
mB= -1
eX: *_i64(a,uint32(n)+8)=mB
pY=Fn11887(m,l0,3,n+24,n)
a=m.M
pZ=m.ExcPending
if pZ!=0{goto a
}
goto aB
eT:mA=1
goto eU
eV:cS= *_i32(a,uint32(n)+32)
pS=int32(*_i8(a,uint32(cS)+20))
if 57<pS{bF=bE
goto R
}
pT= *_i32(a,uint32(cS)+16)
aD=0
pU=Fn13637(m,cS+20,pT,aD,aD,aD,aD,aD)
a=m.M
pV=m.ExcPending
if pV!=0{goto a
}
if pU!=0{goto aC
}
pW=int32(*_u16(a,uint32(l1)))
bF=pW
goto R
eW:mB=1
goto eX
aD:gN= *_i32(a,uint32(l0)+8)
qN=int32(*_u8(a,uint32(l0)+16))
if qN!=6{cW=gN
goto aE
}
qO= *(*int32)(unsafe.Add(a,_consts[17]))
bI=m.T0[qO].(func(*base.Module,int32)int32)(m,gN)
a=m.M
qP=m.ExcPending
if qP!=0{goto a
}
*_i32(a,uint32(l0)+8)=bI
qQ=int32(*_u8(a,uint32(bI)+4))
if qQ&64==0{cW=bI
goto aE
}
qR=0
*_u8(a,uint32(l0)+17)=uint8(qR)
cW=bI
aE:CY= *_i64(a,uint32(l0)+12)
cX=gM+aF<<4
*_i32(a,uint32(cX)+12)=0
*_i64(a,uint32(cX)+4)=CY
*_i32(a,uint32(cX))=cW
*_i32(a,uint32(cT)+12)=aF
goto dM
eY:qM= *_i32(a,uint32(aE)+124)
gM=qM
goto aD
I:Fn11863(m)
a=m.M
qL=m.ExcPending
if qL!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
dG:gx=int32(*_u16(a,uint32(l1)))
if gx==524{goto eZ
}
gy=gx
e0:if gy&65535!=525{goto aF
}
qf=Fn13668(m,j+32)
a=m.M
qg=m.ExcPending
if qg!=0{goto a
}
if qf==0{goto aF
}
e1:qh=1
*_u8(a,uint32(l0))=uint8(qh)
qi=Fn13668(m,j+32)
a=m.M
qj=m.ExcPending
if qj!=0{goto a
}
if qi!=0{goto e2
}
gz=2
e3: *_i32(a,uint32(l0)+16)=gz
aG:Fn13803(m,j+32)
a=m.M
qv=m.ExcPending
if qv!=0{goto a
}
goto dP
aF:qk= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(j)<=uint32(qk){goto I
}
ql= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,j,bG)
a=m.M
qm=m.ExcPending
if qm!=0{goto a
}
Fn11892(m,ql,j,bG)
a=m.M
qn=m.ExcPending
if qn!=0{goto a
}
qo=int32(*_u8(a,uint32(j)))
if qo==1{goto e4
}
qt=Fn11887(m,l0,52,j,0)
a=m.M
qu=m.ExcPending
if qu!=0{goto a
}
goto aG
eZ:qc=Fn13668(m,j+32)
a=m.M
qd=m.ExcPending
if qd!=0{goto a
}
if qc==0{goto e1
}
qe=int32(*_u16(a,uint32(l1)))
gy=qe
goto e0
e2:gz=3
goto e3
e4:qp=1
*_u8(a,uint32(l0))=uint8(qp)
gA=j+8
qq=Fn13668(m,gA)
a=m.M
qr=m.ExcPending
if qr!=0{goto a
}
if qq!=0{goto e5
}
gB=2
e6: *_i32(a,uint32(l0)+16)=gB
Fn13803(m,gA)
a=m.M
qs=m.ExcPending
if qs!=0{goto a
}
goto aG
e5:gB=3
goto e6
dH:gC=46
goto dI
dJ:qB= *_i32(a,uint32(j)+32)
*_i32(a,uint32(bH)+12)=qB
goto dK
dL:aE= *(*int32)(unsafe.Add(a,_consts[4]))
aF= *_i32(a,uint32(aE)+116)
*_i32(a,uint32(aE)+116)=aF+1
cU= *(*int32)(unsafe.Add(a,_consts[18]))
if uint32(aF)<uint32(cU){goto eY
}
gI=cU
gJ=cU<<4
e7:gK=gJ+256
cV=gI+16
if uint32(cV)<=uint32(aF){gI=cV
gJ=gK
goto e7
}
*(*int32)(unsafe.Add(a,_consts[18]))=cV
qI= *_i32(a,uint32(aE)+124)
gL=Fn11463(m,qI,gK)
a=m.M
qJ=m.ExcPending
if qJ!=0{goto a
}
*_i32(a,uint32(aE)+124)=gL
gM=gL
goto aD
dN:gQ=4
goto dO
dD:Fn11863(m)
a=m.M
rf=m.ExcPending
if rf!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
dC:cY=0
bK=Fn11899(m,cY,aa,2,cY,cY)
a=m.M
q4=m.ExcPending
if q4!=0{goto a
}
gV= *(*int32)(unsafe.Add(a,_consts[4]))
gW= *_i32(a,uint32(gV)+44)
*_i32(a,uint32(gV)+44)=gW+1
q5=int32(*_u16(a,uint32(l1)))
*_i32(a,uint32(bK)+12)=gW
gX=2
*_u8(a,uint32(l0))=uint8(gX)
*_u8(a,uint32(bK)+27)=uint8(gX)
if q5==272{goto e8
}
gY=41
e9: *_u8(a,uint32(bK)+24)=uint8(gY)
q6= *_i32(a,uint32(bK)+12)
*_i32(a,uint32(l0)+8)=q6
goto aq
dB:qY= *(*int32)(unsafe.Add(a,_consts[12]))
qZ=Fn11898(m,0,aa,2)
a=m.M
q0=m.ExcPending
if q0!=0{goto a
}
bJ=Fn11897(m,qY)
a=m.M
q1=m.ExcPending
if q1!=0{goto a
}
gR= *(*int32)(unsafe.Add(a,_consts[4]))
gS= *_i32(a,uint32(gR)+44)
*_i32(a,uint32(gR)+44)=gS+1
q2=int32(*_u16(a,uint32(l1)))
*_i32(a,uint32(bJ)+12)=gS
gT=2
*_u8(a,uint32(l0))=uint8(gT)
*_u8(a,uint32(bJ)+27)=uint8(gT)
if q2==272{goto fa
}
gU= -121
fb: *_u8(a,uint32(bJ)+24)=uint8(gU)
q3= *_i32(a,uint32(bJ)+12)
*_i32(a,uint32(l0)+8)=q3
goto aq
fa:gU= -122
goto fb
e8:gY=40
goto e9
dE:gZ=36
goto dF
dx:Fn11863(m)
a=m.M
ry=m.ExcPending
if ry!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
dw:g3=0
g4=Fn11899(m,l0,ac,2,g3,g3)
a=m.M
ro=m.ExcPending
if ro!=0{goto a
}
g5=2
*_u8(a,uint32(g4)+27)=uint8(g5)
*_u8(a,uint32(l0))=uint8(g5)
rp=int32(*_u16(a,uint32(l1)))
if rp==270{goto fc
}
g6=39
fd: *_u8(a,uint32(g4)+24)=uint8(g6)
goto ao
dv:rj= *(*int32)(unsafe.Add(a,_consts[12]))
rk=Fn11898(m,l0,ac,2)
a=m.M
rl=m.ExcPending
if rl!=0{goto a
}
g0=Fn11897(m,rj)
a=m.M
rm=m.ExcPending
if rm!=0{goto a
}
g1=2
*_u8(a,uint32(g0)+27)=uint8(g1)
*_u8(a,uint32(l0))=uint8(g1)
rn=int32(*_u16(a,uint32(l1)))
if rn==270{goto fe
}
g2= -123
ff: *_u8(a,uint32(g0)+24)=uint8(g2)
goto ao
fe:g2= -124
goto ff
fc:g6=38
goto fd
dy:g7=34
goto dz
fg:m.G0=d
goto b
dt:rB= *(*int32)(unsafe.Add(a,_consts[3]))
g8= *_i32(a,uint32(l1)+8)
Fn11891(m,R+8,g8)
a=m.M
rC=m.ExcPending
if rC!=0{goto a
}
Fn11892(m,rB,R+8,g8)
a=m.M
rD=m.ExcPending
if rD!=0{goto a
}
rE=int32(*_u16(a,uint32(l1)+2))
switch rE-1{case 0:goto fh
default:case 17:goto fi
}
rI=Fn11887(m,l0,51,R+8,0)
a=m.M
rJ=m.ExcPending
if rJ!=0{goto a
}
rK=int32(*_u16(a,uint32(l1)+2))
*_i32(a,uint32(rI)+16)=rK
aH:m.G0=R+32
goto fg
fh:Fn13870(m,64,9032701,0)
a=m.M
rH=m.ExcPending
if rH!=0{goto a
}
goto aH
fi:rF=Fn11887(m,l0,52,R+8,0)
a=m.M
rG=m.ExcPending
if rG!=0{goto a
}
goto aH
aI:hI= *_i32(a,uint32(l0)+8)
sQ=int32(*_u8(a,uint32(l0)+16))
if sQ!=6{dd=hI
goto aJ
}
sR= *(*int32)(unsafe.Add(a,_consts[17]))
bN=m.T0[sR].(func(*base.Module,int32)int32)(m,hI)
a=m.M
sS=m.ExcPending
if sS!=0{goto a
}
*_i32(a,uint32(l0)+8)=bN
sT=int32(*_u8(a,uint32(bN)+4))
if sT&64==0{dd=bN
goto aJ
}
sU=0
*_u8(a,uint32(l0)+17)=uint8(sU)
dd=bN
aJ:C0= *_i64(a,uint32(l0)+12)
de=hH+aN<<4
*_i32(a,uint32(de)+12)=0
*_i64(a,uint32(de)+4)=C0
*_i32(a,uint32(de))=dd
*_i32(a,uint32(da)+12)=aN
goto bG
fj:sP= *_i32(a,uint32(aM)+124)
hH=sP
goto aI
g:Fn11863(m)
a=m.M
sO=m.ExcPending
if sO!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A:rS= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(i)<=uint32(rS){goto g
}
hb= *_i32(a,uint32(l1)+16)
rT= *(*int32)(unsafe.Add(a,_consts[3]))
hc= *_i32(a,uint32(l1)+8)
Fn11891(m,i+56,hc)
a=m.M
rU=m.ExcPending
if rU!=0{goto a
}
Fn11892(m,rT,i+56,hc)
a=m.M
rV=m.ExcPending
if rV!=0{goto a
}
rW= *(*int32)(unsafe.Add(a,_consts[4]))
rX= *_i32(a,uint32(rW)+64)
rY=Fn11887(m,l0,152,i+56,0)
a=m.M
rZ=m.ExcPending
if rZ!=0{goto a
}
r0= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(i)<=uint32(r0){goto g
}
r1= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,i+32,hb)
a=m.M
r2=m.ExcPending
if r2!=0{goto a
}
Fn11892(m,r1,i+32,hb)
a=m.M
r3=m.ExcPending
if r3!=0{goto a
}
hd=0
c1=Fn11887(m,hd,31,i+32,hd)
a=m.M
r4=m.ExcPending
if r4!=0{goto a
}
he=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(c1)+27)=uint8(he)
if he==1{goto fk
}
r7= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c1)+12)=r7
fl:hl= *(*int32)(unsafe.Add(a,_consts[4]))
se= *_i32(a,uint32(hl)+68)
hm=se+rX*28
sf=int32(*_u8(a,uint32(hm)+24))
if sf==42{goto fm
}
hn=8
fn:sg= *_i32(a,uint32(hl)+64)
*_i32(a,uint32(hm+hn))=sg
goto bJ
Z:if aG!=0{goto bA
}
goto A
by:if aG!=0{ha=9154987
goto bz
}
Fn13870(m,64,9155099,0)
a=m.M
rQ=m.ExcPending
if rQ!=0{goto a
}
goto A
aK:hk= *_i32(a,uint32(l0)+8)
r9=int32(*_u8(a,uint32(l0)+16))
if r9!=6{c4=hk
goto aL
}
sa= *(*int32)(unsafe.Add(a,_consts[17]))
bL=m.T0[sa].(func(*base.Module,int32)int32)(m,hk)
a=m.M
sb=m.ExcPending
if sb!=0{goto a
}
*_i32(a,uint32(l0)+8)=bL
sc=int32(*_u8(a,uint32(bL)+4))
if sc&64==0{c4=bL
goto aL
}
sd=0
*_u8(a,uint32(l0)+17)=uint8(sd)
c4=bL
aL:CZ= *_i64(a,uint32(l0)+12)
c5=hj+aJ<<4
*_i32(a,uint32(c5)+12)=0
*_i64(a,uint32(c5)+4)=CZ
*_i32(a,uint32(c5))=c4
*_i32(a,uint32(c1)+12)=aJ
goto fl
fo:r8= *_i32(a,uint32(aI)+124)
hj=r8
goto aK
fk:aI= *(*int32)(unsafe.Add(a,_consts[4]))
aJ= *_i32(a,uint32(aI)+116)
*_i32(a,uint32(aI)+116)=aJ+1
c2= *(*int32)(unsafe.Add(a,_consts[18]))
if uint32(aJ)<uint32(c2){goto fo
}
hf=c2
hg=c2<<4
fp:hh=hg+256
c3=hf+16
if uint32(c3)<=uint32(aJ){hf=c3
hg=hh
goto fp
}
*(*int32)(unsafe.Add(a,_consts[18]))=c3
r5= *_i32(a,uint32(aI)+124)
hi=Fn11463(m,r5,hh)
a=m.M
r6=m.ExcPending
if r6!=0{goto a
}
*_i32(a,uint32(aI)+124)=hi
hj=hi
goto aK
fm:hn=4
goto fn
bB:sz= *_i32(a,uint32(aK)+68)
hv=sz
goto bC
bD:hA=4
goto bE
bF:aM= *(*int32)(unsafe.Add(a,_consts[4]))
aN= *_i32(a,uint32(aM)+116)
*_i32(a,uint32(aM)+116)=aN+1
db= *(*int32)(unsafe.Add(a,_consts[18]))
if uint32(aN)<uint32(db){goto fj
}
hD=db
hE=db<<4
fq:hF=hE+256
dc=hD+16
if uint32(dc)<=uint32(aN){hD=dc
hE=hF
goto fq
}
*(*int32)(unsafe.Add(a,_consts[18]))=dc
sL= *_i32(a,uint32(aM)+124)
hG=Fn11463(m,sL,hF)
a=m.M
sM=m.ExcPending
if sM!=0{goto a
}
*_i32(a,uint32(aM)+124)=hG
hH=hG
goto aI
bH:hL=4
goto bI
aM:hV= *_i32(a,uint32(l0)+8)
ti=int32(*_u8(a,uint32(l0)+16))
if ti!=6{di=hV
goto aN
}
tj= *(*int32)(unsafe.Add(a,_consts[17]))
bO=m.T0[tj].(func(*base.Module,int32)int32)(m,hV)
a=m.M
tk=m.ExcPending
if tk!=0{goto a
}
*_i32(a,uint32(l0)+8)=bO
tl=int32(*_u8(a,uint32(bO)+4))
if tl&64==0{di=bO
goto aN
}
tm=0
*_u8(a,uint32(l0)+17)=uint8(tm)
di=bO
aN:C1= *_i64(a,uint32(l0)+12)
dj=hU+aP<<4
*_i32(a,uint32(dj)+12)=0
*_i64(a,uint32(dj)+4)=C1
*_i32(a,uint32(dj))=di
*_i32(a,uint32(df)+12)=aP
goto dr
fr:th= *_i32(a,uint32(aO)+124)
hU=th
goto aM
am:Fn11863(m)
a=m.M
tg=m.ExcPending
if tg!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
dq:aO= *(*int32)(unsafe.Add(a,_consts[4]))
aP= *_i32(a,uint32(aO)+116)
*_i32(a,uint32(aO)+116)=aP+1
dg= *(*int32)(unsafe.Add(a,_consts[18]))
if uint32(aP)<uint32(dg){goto fr
}
hQ=dg
hR=dg<<4
fs:hS=hR+256
dh=hQ+16
if uint32(dh)<=uint32(aP){hQ=dh
hR=hS
goto fs
}
*(*int32)(unsafe.Add(a,_consts[18]))=dh
td= *_i32(a,uint32(aO)+124)
hT=Fn11463(m,td,hS)
a=m.M
te=m.ExcPending
if te!=0{goto a
}
*_i32(a,uint32(aO)+124)=hT
hU=hT
goto aM
aO:il= *_i32(a,uint32(l0)+8)
uj=int32(*_u8(a,uint32(l0)+16))
if uj!=6{dA=il
goto aP
}
uk= *(*int32)(unsafe.Add(a,_consts[17]))
bP=m.T0[uk].(func(*base.Module,int32)int32)(m,il)
a=m.M
ul=m.ExcPending
if ul!=0{goto a
}
*_i32(a,uint32(l0)+8)=bP
um=int32(*_u8(a,uint32(bP)+4))
if um&64==0{dA=bP
goto aP
}
un=0
*_u8(a,uint32(l0)+17)=uint8(un)
dA=bP
aP:Db= *_i64(a,uint32(l0)+12)
dB=ik+aR<<4
*_i32(a,uint32(dB)+12)=0
*_i64(a,uint32(dB)+4)=Db
*_i32(a,uint32(dB))=dA
*_i32(a,uint32(dx)+12)=aR
goto dk
ft:ui= *_i32(a,uint32(aQ)+124)
ik=ui
goto aO
G:Fn11863(m)
a=m.M
uh=m.ExcPending
if uh!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aj:Fn13872(m,64,8574013,0)
a=m.M
ug=m.ExcPending
if ug!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
dc:ds=1
h1=hY-ds
if h1!=0{dq=dq+ds
dr=dr+ds
hY=h1
goto db
}
dt=dp
goto ak
dd:Fn11907(m,b+24,dk,x)
a=m.M
tJ=m.ExcPending
if tJ!=0{goto a
}
goto de
dg:ia=2
*_u8(a,uint32(ad-1))=uint8(ia)
ib=24
*_u8(a,uint32(ad-4))=uint8(ib)
*_u8(a,uint32(b)+48)=uint8(ia)
ic=0
ua=Fn11847(m,ic,137,b+ib,ic)
a=m.M
ub=m.ExcPending
if ub!=0{goto a
}
C8= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+16)=C8
C9= *_i64(a,uint32(b)+56)
*_i64(a,uint32(b)+8)=C9
Da= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b))=Da
goto H
l:h8=2
*_u8(a,uint32(ad-1))=uint8(h8)
t7=23
*_u8(a,uint32(ad-4))=uint8(t7)
*_u8(a,uint32(b)+48)=uint8(h8)
h9=0
t8=Fn11847(m,h9,137,b+24,h9)
a=m.M
t9=m.ExcPending
if t9!=0{goto a
}
C5= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+16)=C5
C6= *_i64(a,uint32(b)+56)
*_i64(a,uint32(b)+8)=C6
C7= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b))=C7
goto H
dh:h6=2
*_u8(a,uint32(ad-1))=uint8(h6)
t4=25
*_u8(a,uint32(ad-4))=uint8(t4)
*_u8(a,uint32(b)+48)=uint8(h6)
h7=0
t5=Fn11847(m,h7,137,b+24,h7)
a=m.M
t6=m.ExcPending
if t6!=0{goto a
}
C2= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+16)=C2
C3= *_i64(a,uint32(b)+56)
*_i64(a,uint32(b)+8)=C3
C4= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b))=C4
goto H
df:h5= *_i32(a,uint32(x)+8)
tW=int32(*_u16(a,uint32(h5)))
if tW!=256{goto l
}
dv= *_i32(a,uint32(h5)+8)
tX=int32(*_u16(a,uint32(dv)))
if tX!=64{goto l
}
tY=int32(*_u8(a,uint32(dv)+16))
if tY!=6{goto l
}
dw= *_i32(a,uint32(dv)+8)
tZ= *_i32(a,uint32(dw)+16)
if tZ!=7{goto l
}
t0= *_i32(a,uint32(dw)+20)
t1= *_i32(a,uint32(dw+23))
if t0^1112493127|(t1^1397506370)!=0{goto l
}
goto di
dj:aQ= *(*int32)(unsafe.Add(a,_consts[4]))
aR= *_i32(a,uint32(aQ)+116)
*_i32(a,uint32(aQ)+116)=aR+1
dy= *(*int32)(unsafe.Add(a,_consts[18]))
if uint32(aR)<uint32(dy){goto ft
}
ig=dy
ih=dy<<4
fu:ii=ih+256
dz=ig+16
if uint32(dz)<=uint32(aR){ig=dz
ih=ii
goto fu
}
*(*int32)(unsafe.Add(a,_consts[18]))=dz
ud= *_i32(a,uint32(aQ)+124)
ij=Fn11463(m,ud,ii)
a=m.M
ue=m.ExcPending
if ue!=0{goto a
}
*_i32(a,uint32(aQ)+124)=ij
ik=ij
goto aO
dn:aS= *(*int32)(unsafe.Add(a,_consts[4]))
bR= *_i32(a,uint32(aS)+64)
*_i32(a,uint32(aS)+64)=bR+1
dD= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(bR)<uint32(dD){goto fv
}
*(*int32)(unsafe.Add(a,_consts[5]))=dD<<2
uu= *_i32(a,uint32(aS)+68)
ip=Fn11463(m,uu,dD*112)
a=m.M
uv=m.ExcPending
if uv!=0{goto a
}
*_i32(a,uint32(aS)+68)=ip
iq=ip
fw:ir=28
aT=iq+bR*ir
is=42
*_i32(a,uint32(aT)+24)=is
*_i64(a,uint32(aT)+4)= -1
*_i64(a,uint32(aT)+12)=4294967295
uw= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(aT)+4)=0
*_i32(a,uint32(aT)+20)=uw
it= *(*int32)(unsafe.Add(a,_consts[4]))
ux= *_i32(a,uint32(it)+68)
iu=ux+du*ir
uy=int32(*_u8(a,uint32(iu)+24))
if uy==is{goto fx
}
iv=8
fy:uz= *_i32(a,uint32(it)+64)
*_i32(a,uint32(iu+iv))=uz
dE= *(*int32)(unsafe.Add(a,_consts[9]))
iw= *_i32(a,uint32(dE)+20)
if iw!=0{goto fz
}
fA:dF=bR
goto al
fv:ut= *_i32(a,uint32(aS)+68)
iq=ut
goto fw
fx:iv=4
goto fy
fz:uA= *_i32(a,uint32(dE)+8)
uB= *_i32(a,uint32(dE)+16)
bS=uB
ix=iw
fB:uC=int32(*_u8(a,uint32(bS+8)))
if uC==0{goto aQ
}
iy= *_i32(a,uint32(bS))
uD=int32(*_u8(a,uint32(iy)))
switch uD-2{case 0,2:goto fC
default:}
aQ:iA=ix-1
if iA!=0{bS=32-uA<<2&16+bS
ix=iA
goto fB
}
goto fA
fC:iz=0
uE=Fn11847(m,iz,70,iy,iz)
a=m.M
uF=m.ExcPending
if uF!=0{goto a
}
goto aQ
do:iD=4
goto dp
da:Fn11863(m)
a=m.M
uP=m.ExcPending
if uP!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
S:Fn11863(m)
a=m.M
vh=m.ExcPending
if vh!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c6:uZ= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(u)<=uint32(uZ){goto S
}
u0= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,u,dG)
a=m.M
u1=m.ExcPending
if u1!=0{goto a
}
Fn11892(m,u0,u,dG)
a=m.M
u2=m.ExcPending
if u2!=0{goto a
}
dH=u
goto c7
c8:iH=uX&4096
if iH==0{goto T
}
bT=int32(*_u16(a,uint32(S)))
switch bT-512{case 0,1,2,3,4,38:goto aR
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto T
default:}
if uint32(bT-768)<3{goto aR
}
if bT!=256{goto T
}
aR:iI=S
iJ=bT
fD:iK=iJ&65535
switch iK-512{case 0,1,3:goto aS
case 2:goto aT
default:}
switch iK-768{case 0,2:goto aS
case 1:goto aT
default:}
u5= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(u)<=uint32(u5){goto S
}
u6= *(*int32)(unsafe.Add(a,_consts[3]))
iM=1
u7=Fn11900(m,u+24,S,iM,iM)
a=m.M
u8=m.ExcPending
if u8!=0{goto a
}
iN=u6
fE:Fn11892(m,iN,u+24,S)
a=m.M
vc=m.ExcPending
if vc!=0{goto a
}
vd=Fn11887(m,l0,160,u+24,dH)
a=m.M
ve=m.ExcPending
if ve!=0{goto a
}
if iH==0{goto F
}
dI=int32(*_u16(a,uint32(S)))
if uint32(dI-768)<3{goto aU
}
if dI==550{goto aU
}
if dI!=516{goto F
}
aU: *_i32(a,uint32(vd)+16)=1
goto F
T:u9= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(u)<=uint32(u9){goto S
}
va= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,u+24,S)
a=m.M
vb=m.ExcPending
if vb!=0{goto a
}
iN=va
goto fE
fF:Fn13872(m,64,8749734,0)
a=m.M
u4=m.ExcPending
if u4!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aT:goto fF
aS:iL= *_i32(a,uint32(iI)+8)
u3=int32(*_u16(a,uint32(iL)))
iI=iL
iJ=u3
goto fD
fG:m.G0=d
goto b
fH:Fn11863(m)
a=m.M
vt=m.ExcPending
if vt!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c5:vm= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(af)<=uint32(vm){goto fH
}
vn= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,af+8,iO)
a=m.M
vo=m.ExcPending
if vo!=0{goto a
}
Fn11892(m,vn,af+8,iO)
a=m.M
vp=m.ExcPending
if vp!=0{goto a
}
vq=Fn11887(m,l0,166,af+8,0)
a=m.M
vr=m.ExcPending
if vr!=0{goto a
}
m.G0=af+32
goto fG
fI:m.G0=d
goto b
c3:vw= *_i32(a,uint32(l1)+12)
vx= *(*int32)(unsafe.Add(a,_consts[3]))
iP= *_i32(a,uint32(l1)+8)
Fn11891(m,v+24,iP)
a=m.M
vy=m.ExcPending
if vy!=0{goto a
}
Fn11892(m,vx,v+24,iP)
a=m.M
vz=m.ExcPending
if vz!=0{goto a
}
vA=int32(*_u8(a,uint32(v)+24))
if vA==1{goto fJ
}
Fn11909(m,v,vw,896)
a=m.M
vD=m.ExcPending
if vD!=0{goto a
}
aU=Fn11887(m,l0,138,v+24,0)
a=m.M
vE=m.ExcPending
if vE!=0{goto a
}
iQ=int32(*_u8(a,uint32(v)))
if iQ==1{goto fK
}
*_u8(a,uint32(aU)+26)=uint8(iQ)
vJ= *_i32(a,uint32(v)+8)
*_i32(a,uint32(aU)+8)=vJ
aV:m.G0=v+48
goto fI
fJ:Fn11878(m,v+24)
a=m.M
vB=m.ExcPending
if vB!=0{goto a
}
*_i32(a,uint32(l0)+16)=2
vC=1
*_u8(a,uint32(l0))=uint8(vC)
goto aV
fK:vF=1
*_u8(a,uint32(aU)+26)=uint8(vF)
vG= *_i32(a,uint32(v)+8)
vH=Fn11904(m,vG)
a=m.M
vI=m.ExcPending
if vI!=0{goto a
}
*_i32(a,uint32(aU)+8)=vH
iR= *(*int32)(unsafe.Add(a,_consts[4]))
iS= *_i32(a,uint32(iR)+56)
*_i32(a,uint32(aU)+16)=iS
*_i32(a,uint32(iR)+56)=iS+4
goto aV
c0:aV= *(*int32)(unsafe.Add(a,_consts[4]))
dJ= *_i32(a,uint32(aV)+64)
*_i32(a,uint32(aV)+64)=dJ+1
dK= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(dJ)<uint32(dK){goto fL
}
*(*int32)(unsafe.Add(a,_consts[5]))=dK<<2
vO= *_i32(a,uint32(aV)+68)
iU=Fn11463(m,vO,dK*112)
a=m.M
vP=m.ExcPending
if vP!=0{goto a
}
*_i32(a,uint32(aV)+68)=iU
iV=iU
fM:bU=iV+dJ*28
*_i32(a,uint32(bU)+24)=102
*_i64(a,uint32(bU)+4)= -1
*_i64(a,uint32(bU)+12)=4294967295
vQ= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(bU)+20)=vQ
goto c1
fL:vN= *_i32(a,uint32(aV)+68)
iV=vN
goto fM
fN:m.G0=d
goto b
c2:vS= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,ag+8,iT)
a=m.M
vT=m.ExcPending
if vT!=0{goto a
}
Fn11892(m,vS,ag+8,iT)
a=m.M
vU=m.ExcPending
if vU!=0{goto a
}
vV=Fn11887(m,l0,73,ag+8,0)
a=m.M
vW=m.ExcPending
if vW!=0{goto a
}
vX=int32(*_u16(a,uint32(l1)+2))
*_i32(a,uint32(vV)+16)=vX
vY=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
if vY&2!=0{goto fO
}
fP:m.G0=ag+32
goto fN
fO:aW= *(*int32)(unsafe.Add(a,_consts[4]))
dL= *_i32(a,uint32(aW)+64)
*_i32(a,uint32(aW)+64)=dL+1
dM= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(dL)<uint32(dM){goto fQ
}
*(*int32)(unsafe.Add(a,_consts[5]))=dM<<2
v0= *_i32(a,uint32(aW)+68)
iW=Fn11463(m,v0,dM*112)
a=m.M
v1=m.ExcPending
if v1!=0{goto a
}
*_i32(a,uint32(aW)+68)=iW
iX=iW
fR:bV=iX+dL*28
*_i32(a,uint32(bV)+24)=103
*_i64(a,uint32(bV)+4)= -1
*_i64(a,uint32(bV)+12)=4294967295
v2= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(bV)+20)=v2
goto fP
fQ:vZ= *_i32(a,uint32(aW)+68)
iX=vZ
goto fR
fS:Fn13872(m,64,8859304,0)
a=m.M
w3=m.ExcPending
if w3!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
aW:Fn11863(m)
a=m.M
w2=m.ExcPending
if w2!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:jd=2
*_u8(a,uint32(l0))=uint8(jd)
*_u8(a,uint32(G)+27)=uint8(jd)
w0=int32(*_u16(a,uint32(l1)))
if w0==264{goto s
}
w1= *_i32(a,uint32(G)+16)
*_i32(a,uint32(G)+16)=w1|1
goto s
cV:wR=int32(*_u16(a,uint32(s)+2))
wS=wR|32768
*_u16(a,uint32(s)+2)=uint16(wS)
if dN!=515{goto fT
}
jb=0
jc=Fn11899(m,l0,s,3,jb,jb)
a=m.M
wY=m.ExcPending
if wY!=0{goto a
}
wZ=180
*_u8(a,uint32(jc)+24)=uint8(wZ)
G=jc
goto f
r:wL=Fn11893(m,w+8,s,3)
a=m.M
wM=m.ExcPending
if wM!=0{goto a
}
if wL==0{goto fU
}
i9=Fn11895(m,l0,s,3,0)
a=m.M
wP=m.ExcPending
if wP!=0{goto a
}
wQ=114
*_u8(a,uint32(i9)+24)=uint8(wQ)
G=i9
goto f
E:wF=int32(*_u8(a,uint32(aX)+16))
if wF!=6{goto r
}
dT= *_i32(a,uint32(aX)+8)
wG= *(*int32)(unsafe.Add(a,_consts[10]))
dU= *_i32(a,uint32(wG)+88)
if dT!=dU{goto fV
}
fW:i7=0
wI=Fn11847(m,l0,186,i7,i7)
a=m.M
wJ=m.ExcPending
if wJ!=0{goto a
}
i8= *(*int32)(unsafe.Add(a,_consts[4]))
wK= *_i32(a,uint32(i8)+4)
*_i32(a,uint32(i8)+4)=wK|131072
G=wI
goto f
cU:i0= *_i32(a,uint32(s)+8)
wi=int32(*_u16(a,uint32(i0)))
if wi!=256{goto m
}
dQ= *_i32(a,uint32(i0)+8)
wj=int32(*_u16(a,uint32(dQ)))
if wj!=64{goto m
}
wk=int32(*_u8(a,uint32(dQ)+16))
if wk!=6{goto m
}
dR= *_i32(a,uint32(dQ)+8)
wl= *_i32(a,uint32(dR)+16)
if wl!=7{goto m
}
wm= *_i32(a,uint32(dR)+20)
wn= *_i32(a,uint32(dR+23))
if wm^1112493127|(wn^1397506370)!=0{goto m
}
dS= *_i32(a,uint32(s)+12)
if dS==0{goto fS
}
wo= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(w)<=uint32(wo){goto aW
}
wp= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,w+8,dS)
a=m.M
wq=m.ExcPending
if wq!=0{goto a
}
Fn11892(m,wp,w+8,dS)
a=m.M
wr=m.ExcPending
if wr!=0{goto a
}
ws=int32(*_u8(a,uint32(w)+8))
if ws!=1{goto aX
}
wt=int32(*_u8(a,uint32(w)+24))
if wt==6{goto aX
}
Fn13646(m,w+16)
a=m.M
wu=m.ExcPending
if wu!=0{goto a
}
aX:wv=Fn11887(m,l0,114,w+8,0)
a=m.M
ww=m.ExcPending
if ww!=0{goto a
}
wx=int32(*_u16(a,uint32(l1)))
*_i32(a,uint32(wv)+16)=base.B2i32(wx==263)|2
goto s
cW:if iY&65535==263{goto fX
}
Fn13872(m,64,9533941,0)
a=m.M
wb=m.ExcPending
if wb!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
fX:dO=Fn11652(m,269,s)
a=m.M
v5=m.ExcPending
if v5!=0{goto a
}
v6=14
*_u16(a,uint32(dO)+2)=uint16(v6)
v7= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(w)<=uint32(v7){goto aW
}
v8= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,l0,dO)
a=m.M
v9=m.ExcPending
if v9!=0{goto a
}
Fn11892(m,v8,l0,dO)
a=m.M
wa=m.ExcPending
if wa!=0{goto a
}
goto s
cX:iZ=3
goto cY
m:wy=int32(*_u16(a,uint32(s)+2))
wz=wy|32768
*_u16(a,uint32(s)+2)=uint16(wz)
wA= *(*int32)(unsafe.Add(a,_consts[12]))
wB=Fn11896(m,l0,s,3,0)
a=m.M
wC=m.ExcPending
if wC!=0{goto a
}
i1=Fn11897(m,wA)
a=m.M
wD=m.ExcPending
if wD!=0{goto a
}
wE=115
*_u8(a,uint32(i1)+24)=uint8(wE)
G=i1
goto f
fV:dV= *_i32(a,uint32(dT)+16)
wH= *_i32(a,uint32(dU)+16)
if dV!=wH{goto r
}
i2=20
dW=0
if dV==dW{d0=dW
goto aY
}
dX=dT+i2
dY=dU+i2
i3=dV
fY:i4=int32(*_u8(a,uint32(dX)))
i5=int32(*_u8(a,uint32(dY)))
if i4==i5{goto fZ
}
d0=i4-i5
aY:if d0!=0{goto r
}
goto fW
fZ:dZ=1
i6=i3-dZ
if i6!=0{dX=dX+dZ
dY=dY+dZ
i3=i6
goto fY
}
d0=dW
goto aY
fU:wN=Fn11847(m,l0,154,w+8,0)
a=m.M
wO=m.ExcPending
if wO!=0{goto a
}
G=wN
goto f
fT:wT= *(*int32)(unsafe.Add(a,_consts[12]))
wU=Fn11898(m,l0,s,3)
a=m.M
wV=m.ExcPending
if wV!=0{goto a
}
ja=Fn11897(m,wT)
a=m.M
wW=m.ExcPending
if wW!=0{goto a
}
wX=148
*_u8(a,uint32(ja)+24)=uint8(wX)
G=ja
goto f
cO:w5= *_i32(a,uint32(aY)+68)
jf=w5
goto cP
cR:Fn11863(m)
a=m.M
xj=m.ExcPending
if xj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
cQ:jh=0
xb=Fn11895(m,l0,bW,jh,jh)
a=m.M
xc=m.ExcPending
if xc!=0{goto a
}
goto cS
cM:Fn11863(m)
a=m.M
xw=m.ExcPending
if xw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ct:xE=1
*_u8(a,uint32(l0))=uint8(xE)
goto ai
cv:Fn13870(m,64,8528979,0)
a=m.M
xF=m.ExcPending
if xF!=0{goto a
}
goto cw
aZ:jO= *_i32(a,uint32(l0)+8)
yy=int32(*_u8(a,uint32(l0)+16))
if yy!=6{ei=jO
goto a0
}
yz= *(*int32)(unsafe.Add(a,_consts[17]))
b4=m.T0[yz].(func(*base.Module,int32)int32)(m,jO)
a=m.M
yA=m.ExcPending
if yA!=0{goto a
}
*_i32(a,uint32(aZ))=b4
yB=int32(*_u8(a,uint32(b4)+4))
if yB&64==0{ei=b4
goto a0
}
yC=0
*_u8(a,uint32(l0)+17)=uint8(yC)
ei=b4
a0:Df= *_i64(a,uint32(l0)+12)
ej=jN+a4<<4
*_i32(a,uint32(ej)+12)=0
*_i64(a,uint32(ej)+4)=Df
*_i32(a,uint32(ej))=ei
*_i32(a,uint32(d6)+12)=a4
an=d5
ao=aj
goto q
a1:jL= *_i32(a,uint32(l0)+8)
yq=int32(*_u8(a,uint32(l0)+16))
if yq!=6{eg=jL
goto a2
}
yr= *(*int32)(unsafe.Add(a,_consts[17]))
b2=m.T0[yr].(func(*base.Module,int32)int32)(m,jL)
a=m.M
ys=m.ExcPending
if ys!=0{goto a
}
*_i32(a,uint32(aZ))=b2
yt=int32(*_u8(a,uint32(b2)+4))
if yt&64==0{eg=b2
goto a2
}
yu=0
*_u8(a,uint32(l0)+17)=uint8(yu)
eg=b2
a2:De= *_i64(a,uint32(l0)+12)
eh=jK+a8<<4
*_i32(a,uint32(eh)+12)=0
*_i64(a,uint32(eh)+4)=De
*_i32(a,uint32(eh))=eg
*_i32(a,uint32(a6)+12)=a8
b3=a6
a9=bX
goto ah
f0:yp= *_i32(a,uint32(a7)+124)
jK=yp
goto a1
f1:yo= *_i32(a,uint32(a3)+124)
jN=yo
goto aZ
p:Fn11863(m)
a=m.M
yn=m.ExcPending
if yn!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
cx:xH= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(f)<=uint32(xH){goto p
}
xI= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,f+24,ak)
a=m.M
xJ=m.ExcPending
if xJ!=0{goto a
}
Fn11892(m,xI,f+24,ak)
a=m.M
xK=m.ExcPending
if xK!=0{goto a
}
if a0==0{goto f2
}
d5=bX
f3:jo=0
d6=Fn11847(m,jo,147,f+24,jo)
a=m.M
xR=m.ExcPending
if xR!=0{goto a
}
jp=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(d6)+27)=uint8(jp)
if jp==1{goto f4
}
xU= *_i32(a,uint32(aZ))
*_i32(a,uint32(d6)+12)=xU
an=d5
ao=aj
goto q
f2:a2= *(*int32)(unsafe.Add(a,_consts[4]))
bY= *_i32(a,uint32(a2)+64)
*_i32(a,uint32(a2)+64)=bY+1
d4= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(bY)<uint32(d4){goto f5
}
*(*int32)(unsafe.Add(a,_consts[5]))=d4<<2
xM= *_i32(a,uint32(a2)+68)
jk=Fn11463(m,xM,d4*112)
a=m.M
xN=m.ExcPending
if xN!=0{goto a
}
*_i32(a,uint32(a2)+68)=jk
jl=jk
f6:al=jl+bY*28
*_i32(a,uint32(al)+24)=33554503
*_i64(a,uint32(al)+4)= -1
*_i64(a,uint32(al)+12)=4294967295
jm= *(*int32)(unsafe.Add(a,_consts[4]))
jn= *_i32(a,uint32(jm)+44)
*_i32(a,uint32(jm)+44)=jn+1
xO= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(al)+12)=jn
xP=2
*_u8(a,uint32(l0))=uint8(xP)
*_i32(a,uint32(al)+20)=xO
xQ= *_i32(a,uint32(al)+12)
*_i32(a,uint32(l0)+8)=xQ
d5=bY
goto f3
f5:xL= *_i32(a,uint32(a2)+68)
jl=xL
goto f6
f4:a3= *(*int32)(unsafe.Add(a,_consts[4]))
a4= *_i32(a,uint32(a3)+116)
*_i32(a,uint32(a3)+116)=a4+1
d7= *(*int32)(unsafe.Add(a,_consts[18]))
if uint32(a4)<uint32(d7){goto f1
}
jq=d7
jr=d7<<4
f7:js=jr+256
d8=jq+16
if uint32(d8)<=uint32(a4){jq=d8
jr=js
goto f7
}
*(*int32)(unsafe.Add(a,_consts[18]))=d8
xS= *_i32(a,uint32(a3)+124)
jt=Fn11463(m,xS,js)
a=m.M
xT=m.ExcPending
if xT!=0{goto a
}
*_i32(a,uint32(a3)+124)=jt
jN=jt
goto aZ
cy:E=0
goto e
cz:if d9!=45{E=f
goto e
}
x2=int32(*_u8(a,uint32(b0)+21))
if uint32((x2-58)&255)<246{E=f
goto e
}
goto cA
cB:jw=2
goto cC
cD:jx=ec^ -1+b1
mD=fo
ed=jv+1
f8:x3=int32(*_u8(a,uint32(ed)))
jy=x3-48
if 9<uint32(jy&255){am=a5
goto j
}
fp=mD*10+base.I64_extend_i32_u(jy)&255
*_i64(a,uint32(eb))=fp
jz=1
jA=jx-jz
if jA!=0{jx=jA
mD=fp
ed=ed+jz
goto f8
}
cr=fp
goto cE
cF:if cr-1<0{am=a5
goto j
}
*_i64(a,uint32(eb))=0-cr
goto cG
cH:Fn11894(m,ak)
a=m.M
x6=m.ExcPending
if x6!=0{goto a
}
x7= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(f)<=uint32(x7){goto p
}
x8= *(*int32)(unsafe.Add(a,_consts[3]))
jC=1
x9=Fn11900(m,f+24,ak,jC,jC)
a=m.M
ya=m.ExcPending
if ya!=0{goto a
}
jD=x8
goto cI
cJ:yf= *(*int32)(unsafe.Add(a,_consts[4]))
yg= *_i32(a,uint32(yf)+64)
jE=Fn11887(m,l0,71,f+24,E)
a=m.M
yh=m.ExcPending
if yh!=0{goto a
}
yi= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(jE)+16)=yi<<2
b3=jE
a9=yg
goto ah
cK:a7= *(*int32)(unsafe.Add(a,_consts[4]))
a8= *_i32(a,uint32(a7)+116)
*_i32(a,uint32(a7)+116)=a8+1
ee= *(*int32)(unsafe.Add(a,_consts[18]))
if uint32(a8)<uint32(ee){goto f0
}
jG=ee
jH=ee<<4
f9:jI=jH+256
ef=jG+16
if uint32(ef)<=uint32(a8){jG=ef
jH=jI
goto f9
}
*(*int32)(unsafe.Add(a,_consts[18]))=ef
yk= *_i32(a,uint32(a7)+124)
jJ=Fn11463(m,yk,jI)
a=m.M
yl=m.ExcPending
if yl!=0{goto a
}
*_i32(a,uint32(a7)+124)=jJ
jK=jJ
goto a1
cp:yJ= *_i32(a,uint32(b5))
*_i32(a,uint32(b5))=yJ+1
goto cq
cn:eo=B+16
j5=int32(*_u8(a,uint32(eo)+8))
if j5==10{goto ga
}
j7=eo
j8=j5
gb:switch j8&255-2{case 0:goto gc
case 1:goto gd
case 2:goto ge
case 3:goto gf
case 4:goto gg
case 5:goto gh
case 6:goto gi
case 7:goto gj
case 8,9,13,15:goto gk
case 10:goto gl
case 11:goto gm
case 12:goto gn
case 14:goto gp
case 16:goto gq
case 17:goto gr
default:j9=8793884
}
gs:t=j9
d: *_i32(a,uint32(B))=t
Fn13872(m,64,8615657,B)
a=m.M
zj=m.ExcPending
if zj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
cm:Fn11863(m)
a=m.M
ze=m.ExcPending
if ze!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ck:yQ=1
*_u8(a,uint32(l0))=uint8(yQ)
goto ag
cl:bb= *(*int32)(unsafe.Add(a,_consts[4]))
ek= *_i32(a,uint32(bb)+64)
*_i32(a,uint32(bb)+64)=ek+1
el= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(ek)<uint32(el){goto gt
}
*(*int32)(unsafe.Add(a,_consts[5]))=el<<2
yT= *_i32(a,uint32(bb)+68)
jR=Fn11463(m,yT,el*112)
a=m.M
yU=m.ExcPending
if yU!=0{goto a
}
*_i32(a,uint32(bb)+68)=jR
jS=jR
gu:H=jS+ek*28
*_i32(a,uint32(H)+4)= -1
*_i32(a,uint32(H)+24)=33554589
*_i64(a,uint32(H)+8)= -1
jT= *(*int32)(unsafe.Add(a,_consts[4]))
jU= *_i32(a,uint32(jT)+44)
*_i32(a,uint32(jT)+44)=jU+1
yV= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(H)+12)=jU
yW=2
*_u8(a,uint32(l0))=uint8(yW)
*_i32(a,uint32(H)+16)=0
*_i32(a,uint32(H)+20)=yV
yX= *_i32(a,uint32(H)+12)
*_i32(a,uint32(l0)+8)=yX
ap= *_i32(a,uint32(ba)+8)
jV= *_i32(a,uint32(ap)+16)
jW= *(*int32)(unsafe.Add(a,_consts[10]))
jX= *_i32(a,uint32(jW)+260)
em= *_i32(a,uint32(jX)+16)
if jV==em{goto gv
}
bc=jV
en=jW
gw:jZ= *_i32(a,uint32(en)+264)
y1= *_i32(a,uint32(jZ)+16)
if y1==bc{goto gx
}
b6=bc
j1=en
gy:j2= *_i32(a,uint32(j1)+84)
y5= *_i32(a,uint32(j2)+16)
if y5!=b6{goto gz
}
j3=20
y6=Fn13678(m,ap+j3,b6,j2+j3,b6)
a=m.M
if y6!=0{goto gA
}
j4=3
gB:b7=j4
U: *_i32(a,uint32(H)+4)=b7
goto ag
gt:yS= *_i32(a,uint32(bb)+68)
jS=yS
goto gu
gv:jY=20
yY=Fn13678(m,ap+jY,em,jX+jY,em)
a=m.M
if yY!=0{yZ= *(*int32)(unsafe.Add(a,_consts[10]))
y0= *_i32(a,uint32(ap)+16)
bc=y0
en=yZ
goto gw
}
b7=1
goto U
gx:j0=20
y2=Fn13678(m,ap+j0,bc,jZ+j0,bc)
a=m.M
if y2!=0{y3= *(*int32)(unsafe.Add(a,_consts[10]))
y4= *_i32(a,uint32(ap)+16)
b6=y4
j1=y3
goto gy
}
b7=2
goto U
gz:b7=0
goto U
gA:j4=0
goto gB
gq:j9=8787396
goto gs
gd:t=8879606
goto d
gc:t=8905609
goto d
gk:base.Wasm_trap_unreachable()
for{}
gr:t=8524527
goto d
gp:t=9023364
goto d
gn:t=9017202
goto d
gh:t=8423666
goto d
gm:t=8952703
goto d
gl:t=8952984
goto d
gj:t=8987399
goto d
gg:t=8850815
goto d
gf:t=8524692
goto d
ge:t=8482294
goto d
gi:zg= *_i32(a,uint32(j7))
zh= *_i32(a,uint32(zg)+16)
zi= *_i32(a,uint32(zh)+4)
t=zi+20
goto d
ga:j6= *_i32(a,uint32(eo))
zf=int32(*_u8(a,uint32(j6)+16))
j7=j6+8
j8=zf
goto gb
b7:Fn11863(m)
a=m.M
Ao=m.ExcPending
if Ao!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b5:ke=9077975
goto b6
b8:zr=int32(*_u8(a,uint32(h)+40))
if zr!=6{goto gC
}
gD:kf= *_i32(a,uint32(h)+32)
zt= *_i32(a,uint32(kf)+16)
if zt==0{goto gE
}
zv=int32(*_u8(a,uint32(h)))
if zv==1{goto gF
}
kg=1
*_u8(a,uint32(h))=uint8(kg)
bd= *(*int32)(unsafe.Add(a,_consts[4]))
ca= *_i32(a,uint32(bd)+64)
*_i32(a,uint32(bd)+64)=ca+kg
Dg= *_i64(a,uint32(h)+36)
*_i64(a,uint32(h)+12)=Dg
*_i32(a,uint32(h)+8)=kf
et= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(ca)<uint32(et){goto gG
}
*(*int32)(unsafe.Add(a,_consts[5]))=et<<2
zA= *_i32(a,uint32(bd)+68)
kh=Fn11463(m,zA,et*112)
a=m.M
zB=m.ExcPending
if zB!=0{goto a
}
*_i32(a,uint32(bd)+68)=kh
ki=kh
gH:be=ki+ca*28
*_i32(a,uint32(be)+24)=0
*_i64(a,uint32(be)+4)= -1
*_i64(a,uint32(be)+12)=4294967295
zC= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(be)+20)=zC
as=ca
J=I
bf=ar
bg=be
goto D
gC:Fn13646(m,b8)
a=m.M
zs=m.ExcPending
if zs!=0{goto a
}
goto gD
gE:Fn13803(m,b8)
a=m.M
zu=m.ExcPending
if zu!=0{goto a
}
as=aq
J=I
bf=ar
bg=ep
goto D
gF:zw=Fn13677(m,kb,kb,b8)
a=m.M
zx=m.ExcPending
if zx!=0{goto a
}
Fn13803(m,b8)
a=m.M
zy=m.ExcPending
if zy!=0{goto a
}
as=aq
J=I
bf=ar
bg=ep
goto D
gG:zz= *_i32(a,uint32(bd)+68)
ki=zz
goto gH
b9:kk= *(*int32)(unsafe.Add(a,_consts[4]))
if kj&255!=1{zD= *_i32(a,uint32(kk)+64)
eu=zD
cb=0
goto af
}
kl=aq
km=kk
goto ca
cb:ko=1
*_u8(a,uint32(l0))=uint8(ko)
zM=int32(*_u8(a,uint32(h)))
if zM==ko{goto gI
}
zQ= *(*int32)(unsafe.Add(a,_consts[19]))
kp=zQ
kq=6
gJ: *_i32(a,uint32(l0)+16)=kq
*_i32(a,uint32(l0)+8)=kp
zR= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(zR)+64)=as-1
goto i
gI:zN= *_i32(a,uint32(h)+12)
*_i32(a,uint32(l0)+12)=zN
zO= *_i32(a,uint32(h)+8)
zP= *_i32(a,uint32(h)+16)
kp=zO
kq=zP
goto gJ
cc:cc=J
g=bg
goto cd
cf:kx=0
*_i32(a,uint32(g)+16)=kx
Ad=53
*_u8(a,uint32(g)+24)=uint8(Ad)
Ae=int32(*_u8(a,uint32(K)+26))
*_u8(a,uint32(g)+25)=uint8(Ae)
Af= *_i32(a,uint32(K)+8)
*_i32(a,uint32(g)+4)=Af
ky= *(*int32)(unsafe.Add(a,_consts[4]))
kz= *_i32(a,uint32(ky)+44)
*_i32(a,uint32(ky)+44)=kz+1
*_i32(a,uint32(g)+12)=kz
kA=2
*_u8(a,uint32(l0))=uint8(kA)
*_u8(a,uint32(g)+27)=uint8(kA)
Ag= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l0)+8)=Ag
*_i32(a,uint32(K)+4)= -1
*_i32(a,uint32(K)+24)=kx
*_i64(a,uint32(K)+8)= -1
goto i
ce:kr=int32(*_u8(a,uint32(g)+26))
if kr!=1{z8=512
*_u16(a,uint32(g)+26)=uint16(z8)
z9= *_i32(a,uint32(g)+8)
*_i32(a,uint32(g)+8)= -1
*_i32(a,uint32(g)+4)=z9
kv= *(*int32)(unsafe.Add(a,_consts[4]))
kw= *_i32(a,uint32(kv)+44)
*_i32(a,uint32(kv)+44)=kw+1
*_i32(a,uint32(g)+12)=kw
Aa=2
*_u8(a,uint32(l0))=uint8(Aa)
*_u8(a,uint32(g)+25)=uint8(kr)
*_i32(a,uint32(g)+16)=6
Ab=51
*_u8(a,uint32(g)+24)=uint8(Ab)
Ac= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l0)+8)=Ac
goto i
}
zZ=1
*_u8(a,uint32(l0))=uint8(zZ)
z0=28088596
z1= *(*int32)(unsafe.Add(a,_consts[4]))
z2= *_i32(a,uint32(z1)+124)
z3= *_i32(a,uint32(g)+8)
ks=4
kt=z2+z3<<(uint(ks)%32)
Dh= *_i64(a,uint32(kt))
z4= *_i32(a,uint32(kt)+8)
*_i32(a,uint32(l0)+16)=z4
*_i64(a,uint32(l0)+8)=Dh
z5= *(*int32)(unsafe.Add(a,_consts[4]))
z6= *_i32(a,uint32(z5)+124)
z7= *_i32(a,uint32(g)+8)
ku=0
*_i32(a,uint32(z6+z7<<(uint(ks)%32))+8)=ku
*_i32(a,uint32(g)+4)= -1
*_i32(a,uint32(g)+24)=ku
*_i64(a,uint32(g)+8)= -1
goto i
cg:kG= *(*int32)(unsafe.Add(a,_consts[4]))
Ak= *_i32(a,uint32(kG)+44)
*_i32(a,uint32(kG)+44)=Ak+int32(uint32(kF)>>4)-1
goto ch
ci:V=g-24
gK:Al=int32(*_u8(a,uint32(V+20)))
switch Al-54{case 0:goto gL
case 1:goto gM
default:}
x:if V-4!=K{V=V-28
goto gK
}
goto i
gL:kI=V+8
An= *_i32(a,uint32(kI))
if An!= -1{goto x
}
*_i32(a,uint32(kI))=bh
goto x
gM:kH=V+8
Am= *_i32(a,uint32(kH))
if Am!= -1{goto x
}
*_i32(a,uint32(V))=bh
*_i32(a,uint32(kH))=bh
goto x
bZ:Ar=1
*_u8(a,uint32(l0))=uint8(Ar)
goto b2
b0:As= *_i32(a,uint32(bi)+68)
kK=As
goto b1
gN:m.G0=d
goto b
bW:AC= *(*int32)(unsafe.Add(a,_consts[3]))
kO= *_i32(a,uint32(l1)+8)
Fn11891(m,at+8,kO)
a=m.M
AD=m.ExcPending
if AD!=0{goto a
}
Fn11892(m,AC,at+8,kO)
a=m.M
AE=m.ExcPending
if AE!=0{goto a
}
kP=0
AF=Fn11847(m,kP,108,at+8,kP)
a=m.M
AG=m.ExcPending
if AG!=0{goto a
}
if l0!=0{goto gO
}
gP:m.G0=at+32
goto gN
gO:kQ=1
*_i32(a,uint32(AF)+16)=kQ
*_u8(a,uint32(l0))=uint8(kQ)
*_i32(a,uint32(l0)+16)=3
goto gP
gQ:m.G0=e9
goto b
B:Fn11863(m)
a=m.M
CS=m.ExcPending
if CS!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
V:B1= *_i32(a,uint32(p)+8)
if B1!=0{goto gR
}
gS:mp=1
*_i32(a,uint32(l0)+16)=mp
*_u8(a,uint32(l0))=uint8(mp)
CE= *_i32(a,uint32(p)+8)
if CE==0{goto gT
}
gU:mq=0
fm=bt
gV:mr= *(*int32)(unsafe.Add(a,_consts[4]))
CF= *_i32(a,uint32(mr)+68)
CG= *_i32(a,uint32(fm))
ms=CF+CG*28
CH=int32(*_u8(a,uint32(ms)+24))
if CH==42{goto gW
}
mt=8
gX:CI= *_i32(a,uint32(mr)+64)
*_i32(a,uint32(ms+mt))=CI
mu=mq+1
CJ= *_i32(a,uint32(p)+8)
if uint32(mu)<uint32(CJ){mq=mu
fm=fm+4
goto gV
}
gT:mv=int32(*_u8(a,uint32(c)+56))
if mv&6!=0{goto gY
}
if mv!=1{goto y
}
CM=int32(*_u8(a,uint32(c)+73))
if CM==0{goto y
}
mx= *_i32(a,uint32(c)+64)
CN= *_i32(a,uint32(mx))
my=CN-1
*_i32(a,uint32(mx))=my
if my!=0{goto y
}
CO= *_i32(a,uint32(c)+64)
Fn13802(m,CO)
a=m.M
CP=m.ExcPending
if CP!=0{goto a
}
y:if av!=0{goto gZ
}
a3:Fn11415(m,bt)
a=m.M
CR=m.ExcPending
if CR!=0{goto a
}
m.G0=c+80
goto gQ
W:lR=0
e6=Fn11847(m,lR,197,c+56,lR)
a=m.M
BU=m.ExcPending
if BU!=0{goto a
}
BV=int32(*_u8(a,uint32(e6)+25))
if BV!=1{goto a4
}
BW= *(*int32)(unsafe.Add(a,_consts[4]))
BX= *_i32(a,uint32(BW)+124)
BY= *_i32(a,uint32(e6)+4)
lS=BX+BY<<4
BZ=int32(*_u8(a,uint32(lS)+9))
if BZ==0{goto a4
}
lT= *_i32(a,uint32(lS))
B0= *_i32(a,uint32(lT))
*_i32(a,uint32(lT))=B0+1
a4: *_i32(a,uint32(e6)+16)=1
e7=e0
e8=e1
bt=e2
au=e3
e9=d
av=e4
fa=e5
goto V
ac:eL=Fn11465(m,4,ll,0)
a=m.M
Bh=m.ExcPending
if Bh!=0{goto a
}
ln= *_i32(a,uint32(p)+8)
if ln!=0{goto g0
}
g1:bq= *(*int32)(unsafe.Add(a,_consts[4]))
br= *_i32(a,uint32(bq)+64)
*_i32(a,uint32(bq)+64)=br+1
eZ= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(br)<uint32(eZ){goto g2
}
*(*int32)(unsafe.Add(a,_consts[5]))=eZ<<2
BM= *_i32(a,uint32(bq)+68)
lJ=Fn11463(m,BM,eZ*112)
a=m.M
BN=m.ExcPending
if BN!=0{goto a
}
*_i32(a,uint32(bq)+68)=lJ
lK=lJ
g3:lL=br*28
bs=lK+lL
*_i32(a,uint32(bs)+24)=42
*_i64(a,uint32(bs)+4)= -1
*_i64(a,uint32(bs)+12)=4294967295
BO= *(*int32)(unsafe.Add(a,_consts[0]))
lM=0
*_i32(a,uint32(bs)+4)=lM
*_i32(a,uint32(bs)+20)=BO
BP= *_i32(a,uint32(p)+8)
lN=Fn11465(m,4,BP,lM)
a=m.M
BQ=m.ExcPending
if BQ!=0{goto a
}
if lm&1!=0{goto g4
}
lO= *(*int32)(unsafe.Add(a,_consts[4]))
BR= *_i32(a,uint32(lO)+68)
lP=BR+lL
BS=int32(*_u8(a,uint32(lP)+24))
if BS==42{goto g5
}
lQ=8
g6:BT= *_i32(a,uint32(lO)+64)
*_i32(a,uint32(lP+lQ))=BT
e0=br
e1= -1
e2=lN
e3=0
e4=eL
e5=q
goto W
bM:cd=p+16
ey=q
kV=q
g7:AO= *_i32(a,uint32(cd-4))
kW= *_i32(a,uint32(AO)+8)
if kW!=0{goto g8
}
ez=ey
g9:AQ= *_i32(a,uint32(cd))
kX= *_i32(a,uint32(AQ)+8)
if kX!=0{goto ha
}
ce=ez
hb:eA=kV+2
if bj&-2!=eA{cd=cd+8
ey=ce
kV=eA
goto g7
}
if bj&1==0{bk=ce
goto ad
}
eB=ce
kY=eA
goto bN
g8:AP= *_i32(a,uint32(kW)+8)
ez=AP+ey
goto g9
ha:AR= *_i32(a,uint32(kX)+8)
ce=AR+ez
goto hb
C:k3=1
k4=eD+k3
if uint32(k4)<uint32(bl){eC=bl
eD=k4
goto bO
}
eE=bl
k5=k3
goto bS
hc:A0= *_i32(a,uint32(p)+8)
bl=A0
goto C
bR:k2=k0+1
AZ= *_i32(a,uint32(cf)+8)
if uint32(k2)<uint32(AZ){k0=k2
cg=cg+4
goto bP
}
goto hc
ae:if k5&base.B2i32(1<uint32(bk))==0{ll=bk
lm=eH
goto ac
}
lc=0
bm=Fn11440(m)
a=m.M
A4=m.ExcPending
if A4!=0{goto a
}
ld=0
Fn13253(m,bm,bk,ld,ld)
a=m.M
A5=m.ExcPending
if A5!=0{goto a
}
*_i32(a,uint32(c)+24)=775
*_i32(a,uint32(c)+16)=bm
ch=1
*_u8(a,uint32(c)+8)=uint8(ch)
eI=Fn11847(m,0,195,c+56,c+8)
a=m.M
A6=m.ExcPending
if A6!=0{goto a
}
le= *(*int32)(unsafe.Add(a,_consts[4]))
A7=int32(*_u8(a,uint32(eI)+25))
if A7!=1{goto a5
}
A8= *_i32(a,uint32(le)+124)
A9= *_i32(a,uint32(eI)+4)
lf=A8+A9<<4
Ba=int32(*_u8(a,uint32(lf)+9))
if Ba==0{goto a5
}
lg= *_i32(a,uint32(lf))
Bb= *_i32(a,uint32(lg))
*_i32(a,uint32(lg))=Bb+1
a5:Bc= *_i32(a,uint32(le)+68)
lh=eI-Bc
eJ=base.I32_div_s(lh,int32(28))
Bd= *_i32(a,uint32(p)+8)
eK=Fn11465(m,4,Bd,0)
a=m.M
Be=m.ExcPending
if Be!=0{goto a
}
if eH&1!=0{goto hd
}
if bm==0{goto he
}
lj= *(*int32)(unsafe.Add(a,_consts[4]))
Bf= *_i32(a,uint32(lj)+68)
Bg= *_i32(a,uint32(lj)+64)
*_i32(a,uint32(Bf+lh)+16)=Bg
lk=0
e0=lk
e1=eJ
e2=eK
e3=bm
e4=lk
e5=ch
goto W
bU:la=base.B2i32(k8==0)|eG
lb=k6-1
if lb!=0{k6=lb
eF=eF+4
eG=la
goto bT
}
eH=la
goto ae
hd:e7=lc
e8=eJ
bt=eK
au=bm
e9=d
av=0
fa=ch
goto V
he:li=0
e0=lc
e1=eJ
e2=eK
e3=li
e4=li
e5=ch
goto W
g0:eM=ln
ci=0
eN=q
hf:Bi= *_i32(a,uint32(p+12+eN<<2))
cj= *_i32(a,uint32(Bi)+8)
if cj==0{cm=eM
eY=ci
goto a6
}
Bj= *_i32(a,uint32(cj)+8)
if Bj==0{cm=eM
eY=ci
goto a6
}
eO=0
eP=ci
hg:Bk= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(c)<=uint32(Bk){goto B
}
Bl= *(*int32)(unsafe.Add(a,_consts[3]))
lo= *_i32(a,uint32(cj+12+eO<<2))
Fn11891(m,c+8,lo)
a=m.M
Bm=m.ExcPending
if Bm!=0{goto a
}
Fn11892(m,Bl,c+8,lo)
a=m.M
Bn=m.ExcPending
if Bn!=0{goto a
}
Bo=int32(*_u8(a,uint32(c)+56))
if Bo&6!=0{goto hh
}
lp=16
hi:bn=Fn11847(m,0,lp,c+56,c+8)
a=m.M
Bp=m.ExcPending
if Bp!=0{goto a
}
eQ=int32(*_u8(a,uint32(c)+32))
*_u8(a,uint32(bn)+27)=uint8(eQ)
if eQ==1{goto hj
}
lu= *_i32(a,uint32(c)+40)
*_i32(a,uint32(bn)+12)=lu
lx=lu
hk:eU= *(*int32)(unsafe.Add(a,_consts[4]))
By=int32(*_u8(a,uint32(bn)+25))
if By!=1{goto a7
}
Bz= *_i32(a,uint32(eU)+124)
BA= *_i32(a,uint32(bn)+4)
ly=Bz+BA<<4
BB=int32(*_u8(a,uint32(ly)+9))
if BB==0{goto a7
}
lz= *_i32(a,uint32(ly))
BC= *_i32(a,uint32(lz))
*_i32(a,uint32(lz))=BC+1
a7:eV= *_i32(a,uint32(eU)+64)
if eQ!=2{goto n
}
if eV==0{goto n
}
BD= *_i32(a,uint32(eU)+68)
eW=BD+eV*28
lA=eW-1
BE=int32(*_u8(a,uint32(lA)))
if BE!=2{goto n
}
BF= *_i32(a,uint32(eW-16))
if BF!=lx{goto n
}
lB=1
lC=int32(*_u8(a,uint32(eW-28)+24))
switch lC-16{case 0,1,2,3,4,5,32,98,99,106,107,122,132,138:eX=lB
goto a8
case 6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,100,101,102,103,104,105,108,109,110,111,112,113,114,115,116,117,118,119,120,121,123,124,125,126,127,128,129,130,131,133,134,135,136,137:goto a9
default:}
lD=lC-180
if 16<uint32(lD){goto a9
}
if int32(1)<<(uint(lD)%32)&82433!=0{eX=lB
goto a8
}
a9:eX=0
a8:if eX==0{goto n
}
BG=34
*_u8(a,uint32(lA))=uint8(BG)
n:lE=0
BH=Fn11847(m,lE,44,c+32,lE)
a=m.M
BI=m.ExcPending
if BI!=0{goto a
}
*_i32(a,uint32(BH)+8)=0
*_i32(a,uint32(eL+eP<<2))=eV
lF=1
lG=eP+lF
lH=eO+lF
BJ= *_i32(a,uint32(cj)+8)
if uint32(lH)<uint32(BJ){eO=lH
eP=lG
goto hg
}
BK= *_i32(a,uint32(p)+8)
cm=BK
eY=lG
a6:lI=eN+1
if uint32(lI)<uint32(cm){eM=cm
ci=eY
eN=lI
goto hf
}
goto g1
hh:lp=196
goto hi
ba:lw= *_i32(a,uint32(c)+40)
Bt=int32(*_u8(a,uint32(c)+48))
if Bt!=6{cl=lw
goto bb
}
Bu= *(*int32)(unsafe.Add(a,_consts[17]))
ck=m.T0[Bu].(func(*base.Module,int32)int32)(m,lw)
a=m.M
Bv=m.ExcPending
if Bv!=0{goto a
}
*_i32(a,uint32(c)+40)=ck
Bw=int32(*_u8(a,uint32(ck)+4))
if Bw&64==0{cl=ck
goto bb
}
Bx=0
*_u8(a,uint32(c)+49)=uint8(Bx)
cl=ck
bb:eT=lv+bp<<4
*_i32(a,uint32(eT)+12)=0
Di= *_i64(a,uint32(c)+44)
*_i64(a,uint32(eT)+4)=Di
*_i32(a,uint32(eT))=cl
*_i32(a,uint32(bn)+12)=bp
lx=cl
goto hk
hl:Bs= *_i32(a,uint32(bo)+124)
lv=Bs
goto ba
hj:bo= *(*int32)(unsafe.Add(a,_consts[4]))
bp= *_i32(a,uint32(bo)+116)
*_i32(a,uint32(bo)+116)=bp+1
eR= *(*int32)(unsafe.Add(a,_consts[18]))
if uint32(bp)<uint32(eR){goto hl
}
lq=eR<<4
lr=eR
hm:ls=lq+256
eS=lr+16
if uint32(eS)<=uint32(bp){lq=ls
lr=eS
goto hm
}
*(*int32)(unsafe.Add(a,_consts[18]))=eS
Bq= *_i32(a,uint32(bo)+124)
lt=Fn11463(m,Bq,ls)
a=m.M
Br=m.ExcPending
if Br!=0{goto a
}
*_i32(a,uint32(bo)+124)=lt
lv=lt
goto ba
g2:BL= *_i32(a,uint32(bq)+68)
lK=BL
goto g3
g4:e7=br
e8= -1
bt=lN
au=0
e9=d
av=eL
fa=q
goto V
g5:lQ=4
goto g6
gR:lU=28
lV=0
aw=lV
fb=lV
lW=1
hn:lX=fb<<2
lY= *_i32(a,uint32(p+12+lX))
lZ= *_i32(a,uint32(lY)+12)
cn= *_i32(a,uint32(lY)+8)
if cn!=0{goto ho
}
if fa==0{goto hp
}
hq:if au==0{co=aw
goto X
}
mb= *(*int32)(unsafe.Add(a,_consts[4]))
Ci= *_i32(a,uint32(mb)+68)
Cj= *_i32(a,uint32(mb)+64)
*_i32(a,uint32(Ci+e8*lU)+16)=Cj
co=aw
X:Ck= *(*int32)(unsafe.Add(a,_consts[2]))
if uint32(c)<=uint32(Ck){goto B
}
Cl= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11891(m,c+8,lZ)
a=m.M
Cm=m.ExcPending
if Cm!=0{goto a
}
Fn11892(m,Cl,c+8,lZ)
a=m.M
Cn=m.ExcPending
if Cn!=0{goto a
}
if lW!=0{goto hr
}
mc=0
fg=Fn11847(m,mc,31,c+8,mc)
a=m.M
Cq=m.ExcPending
if Cq!=0{goto a
}
md=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(fg)+27)=uint8(md)
if md==1{goto hs
}
Ct= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(fg)+12)=Ct
bc:bw= *(*int32)(unsafe.Add(a,_consts[4]))
cq= *_i32(a,uint32(bw)+64)
*_i32(a,uint32(bw)+64)=cq+1
fl= *(*int32)(unsafe.Add(a,_consts[5]))
if uint32(cq)<uint32(fl){goto ht
}
*(*int32)(unsafe.Add(a,_consts[5]))=fl<<2
CB= *_i32(a,uint32(bw)+68)
mk=Fn11463(m,CB,fl*112)
a=m.M
CC=m.ExcPending
if CC!=0{goto a
}
*_i32(a,uint32(bw)+68)=mk
ml=mk
hu:bx=ml+cq*28
*_i32(a,uint32(bx)+24)=42
*_i64(a,uint32(bx)+4)= -1
*_i64(a,uint32(bx)+12)=4294967295
CD= *(*int32)(unsafe.Add(a,_consts[0]))
mm=0
*_i32(a,uint32(bx)+4)=mm
*_i32(a,uint32(bx)+20)=CD
*_i32(a,uint32(bt+lX))=cq
mn=fb+1
mo= *_i32(a,uint32(p)+8)
if uint32(mn)<uint32(mo){aw=co
fb=mn
lW=mm
goto hn
}
if mo!=0{goto gU
}
goto gS
ho:B2= *_i32(a,uint32(cn)+8)
if B2==0{co=aw
goto X
}
fc=av+aw<<2
fd=cn+12
l2=0
hv:fe= *_i32(a,uint32(fd))
if av!=0{goto hw
}
hx:if au==0{goto bd
}
B7= *(*int32)(unsafe.Add(a,_consts[4]))
Dj=int64(*_u32(a,uint32(B7)+64))
*_i64(a,uint32(c)+8)=Dj
l6=4
*_i32(a,uint32(c)+16)=l6
B8=int32(*_u8(a,uint32(fe)+16))
if B8==l6{goto hy
}
Cb= *_i32(a,uint32(fe)+8)
Cc=Fn13284(m,au,Cb,c+8)
a=m.M
Cd=m.ExcPending
if Cd!=0{goto a
}
bd:l7=4
ff=l2+1
Ce= *_i32(a,uint32(cn)+8)
if uint32(ff)<uint32(Ce){fc=fc+l7
fd=fd+l7
l2=ff
goto hv
}
co=ff+aw
goto X
hw:l3= *(*int32)(unsafe.Add(a,_consts[4]))
B3= *_i32(a,uint32(l3)+68)
B4= *_i32(a,uint32(fc))
l4=B3+B4*28
B5=int32(*_u8(a,uint32(l4)+24))
if B5==42{goto hz
}
l5=8
hA:B6= *_i32(a,uint32(l3)+64)
*_i32(a,uint32(l4+l5))=B6
goto hx
hz:l5=4
goto hA
hy:Dk= *_i64(a,uint32(fe)+8)
B9=Fn13297(m,au,Dk,c+8)
a=m.M
Ca=m.ExcPending
if Ca!=0{goto a
}
goto bd
hp:l8= *(*int32)(unsafe.Add(a,_consts[4]))
Cf= *_i32(a,uint32(l8)+68)
l9=Cf+e7*lU
Cg=int32(*_u8(a,uint32(l9)+24))
if Cg==42{goto hB
}
ma=8
hC:Ch= *_i32(a,uint32(l8)+64)
*_i32(a,uint32(l9+ma))=Ch
goto hq
hB:ma=4
goto hC
hr:Co=Fn11887(m,l0,31,c+8,0)
a=m.M
Cp=m.ExcPending
if Cp!=0{goto a
}
goto bc
be:mj= *_i32(a,uint32(l0)+8)
Cv=int32(*_u8(a,uint32(l0)+16))
if Cv!=6{fj=mj
goto bf
}
Cw= *(*int32)(unsafe.Add(a,_consts[17]))
cp=m.T0[Cw].(func(*base.Module,int32)int32)(m,mj)
a=m.M
Cx=m.ExcPending
if Cx!=0{goto a
}
*_i32(a,uint32(l0)+8)=cp
Cy=int32(*_u8(a,uint32(cp)+4))
if Cy&64==0{fj=cp
goto bf
}
Cz=0
*_u8(a,uint32(l0)+17)=uint8(Cz)
fj=cp
bf:Dl= *_i64(a,uint32(l0)+12)
fk=mi+bv<<4
*_i32(a,uint32(fk)+12)=0
*_i64(a,uint32(fk)+4)=Dl
*_i32(a,uint32(fk))=fj
*_i32(a,uint32(fg)+12)=bv
goto bc
hD:Cu= *_i32(a,uint32(bu)+124)
mi=Cu
goto be
hs:bu= *(*int32)(unsafe.Add(a,_consts[4]))
bv= *_i32(a,uint32(bu)+116)
*_i32(a,uint32(bu)+116)=bv+1
fh= *(*int32)(unsafe.Add(a,_consts[18]))
if uint32(bv)<uint32(fh){goto hD
}
me=fh<<4
mf=fh
hE:mg=me+256
fi=mf+16
if uint32(fi)<=uint32(bv){me=mg
mf=fi
goto hE
}
*(*int32)(unsafe.Add(a,_consts[18]))=fi
Cr= *_i32(a,uint32(bu)+124)
mh=Fn11463(m,Cr,mg)
a=m.M
Cs=m.ExcPending
if Cs!=0{goto a
}
*_i32(a,uint32(bu)+124)=mh
mi=mh
goto be
ht:CA= *_i32(a,uint32(bw)+68)
ml=CA
goto hu
gW:mt=4
goto gX
gY:mw=0
CK=Fn11847(m,mw,70,c+56,mw)
a=m.M
CL=m.ExcPending
if CL!=0{goto a
}
*_i32(a,uint32(CK)+16)=2
goto y
gZ:Fn11415(m,av)
a=m.M
CQ=m.ExcPending
if CQ!=0{goto a
}
goto a3
goto a3
}
func Fn14844(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var J,kB,pl,Hq,pm,pn,Hr,a3,e6,hP,a4,K,bN,e7,hQ,I int32
var hR,e8,e9,hS,hT,aD,aE,hU,hV,hW,hX,R,S,hY,hZ,Hs int32
var po,pp,pq,pr,ps,kC,pt,j,Ht,f,h0,b,Hu,o,aa,a5 int32
var L,h1,w,h2,bO,aF,ay,fa,h3,h4,h5,kD,kE,kF,pu,pv int32
var Hv,pw,Hw,px,py,pz,fb,pA,pB,kG,pC,pD,pE,pF,pG,pH int32
var bP,kH,bQ,Hx,h6,Hy,Hz,aG,fc,kI,pI,h7,pJ,pK,pL,bR int32
var pM,pN,pO,pP,pQ,fd,bS,HA,HB,pR,kJ,bT,HC,HD,pS,a6 int32
var h8,pT,pU,pV,pW,pX,bU,pY,pZ,p0,p1,p2,fe,bV,HE,HF int32
var p3,kK,bW,HG,HH,p4,kL,kM,ff,a7,a8,h9,fg,bX,p5,p6 int32
var p7,p8,p9,qa,bY,fh,qb,qc,qd,qe,kN,fi,qf,qg,kO,kP int32
var qh,HI,kQ,qi,qj,qk,ql,qm,ab,ac,HJ,qn,HK,qo,HL,qp int32
var HM,qq,HN,qr,HO,qs,HP,qt,qu,HQ,qv,HR,kR,HS,kS,qw int32
var qx,ia,qy,qz,fj,qA,qB,qC,qD,qE,fk,bZ,HT,HU,qF,b0 int32
var kT,HV,HW,qG,ib,kU,qH,aH,fl,qI,ic,qJ,qK,qL,b1,qM int32
var qN,qO,qP,qQ,fm,b2,HX,HY,qR,kV,b3,HZ,H0,qS,a9,id int32
var qT,qU,qV,qW,qX,b4,qY,qZ,q0,q1,q2,fn,b5,H1,H2,q3 int32
var kW,b6,H3,H4,q4,kX,q5,q6,kY,fo,kZ,ie,H5,H6,q7,q8 int32
var q9,ra,H7,H8,k0,rb,H9,Ia,k1,ad,rc,fp,rd,re,b7,k2 int32
var rf,ig,rg,rh,fq,ri,rj,rk,rl,rm,fr,b8,Ib,Ic,rn,b9 int32
var k3,Id,Ie,ro,ih,k4,aI,fs,rp,ii,rq,rr,rs,ca,rt,ru int32
var rv,rw,rx,ft,cb,If,Ig,ry,k5,cc,Ih,Ii,rz,ba,ij,rA int32
var rB,rC,rD,rE,cd,rF,rG,rH,rI,rJ,fu,ce,Ij,Ik,rK,k6 int32
var cf,Il,Im,rL,k7,rM,rN,k8,ik,k9,fv,In,Io,rO,rP,rQ int32
var rR,bb,W,rS,il,rT,rU,rV,cg,rW,rX,rY,rZ,r0,fw,ch int32
var Ip,Iq,r1,la,ci,Ir,Is,r2,bc,im,r3,r4,r5,r6,r7,cj int32
var r8,r9,sa,sb,sc,fx,ck,It,Iu,sd,lb,cl,Iv,Iw,se,lc int32
var sf,ld,in,sg,fy,le,io,Ix,Iy,sh,si,sj,sk,sl,sm,cm int32
var sn,so,sp,sq,sr,fz,cn,Iz,IA,ss,lf,co,IB,IC,st,ID int32
var IE,lg,ip,lh,su,fA,li,iq,IF,IG,sv,sw,sx,lj,ir,lk int32
var is,ll,fB,IH,II,sy,sz,sA,lm,it,ln,fC,lo,iu,IJ,IK int32
var sB,sC,sD,x,s,y,bd,be,iv,fD,cp,sE,sF,sG,sH,sI int32
var sJ,cq,fE,sK,sL,sM,sN,lp,cr,sO,lq,lr,sP,IL,ls,sQ int32
var sR,sS,sT,sU,ae,af,IM,sV,IN,sW,IO,sX,IP,sY,IQ,sZ int32
var IR,s0,IS,s1,IT,s2,s3,IU,lt,IV,IW,IX,cs,lu,ct,s4 int32
var s5,lv,s6,lw,s7,s8,s9,ta,IY,lx,iw,ly,ix,lz,iy,tb int32
var cu,cv,lA,tc,td,IZ,te,tf,I0,tg,lB,Q,lC,fF,lD,iz int32
var lE,lF,fG,I1,th,lG,I2,I3,ti,aJ,fH,lH,tj,iA,tk,tl int32
var tm,cw,tn,to,tp,tq,tr,fI,cx,I4,I5,ts,lI,cy,I6,I7 int32
var tt,bf,iB,tu,tv,tw,tx,ty,cz,tz,tA,tB,tC,tD,fJ,cA int32
var I8,I9,tE,lJ,cB,Ja,Jb,tF,lK,lL,tG,Jc,cC,tH,Jd,tI int32
var Je,Jf,tJ,tK,iC,fK,fL,fM,fN,tL,tM,tN,tO,tP,lM,tQ int32
var tR,k,Jg,g,iD,c,p,ag,bg,cD,N,az,z,iE,aK,Jh int32
var fO,iF,iG,iH,lN,lO,lP,tS,tT,tU,tV,Ji,tW,tX,fP,tY int32
var lQ,tZ,t0,t1,t2,t3,t4,cE,lR,cF,Jj,iI,Jk,Jl,aL,fQ int32
var lS,t5,iJ,t6,t7,t8,cG,t9,ua,ub,uc,ud,fR,cH,Jm,Jn int32
var ue,lT,cI,Jo,Jp,uf,bh,iK,ug,uh,ui,uj,uk,cJ,ul,um int32
var un,uo,up,fS,cK,Jq,Jr,uq,lU,cL,Js,Jt,ur,lV,lW,fT int32
var bi,bj,iL,fU,cM,us,ut,uu,uv,uw,ux,cN,fV,uy,uz,uA int32
var uB,lX,fW,uC,uD,lY,lZ,uE,Ju,l5,uF,uG,uH,uI,uJ,ah int32
var ai,Jv,uK,Jw,uL,Jx,uM,Jy,uN,Jz,uO,JA,uP,JB,uQ,uR int32
var JC,uS,JD,l6,JE,l7,uT,uU,iM,uV,uW,fX,uX,uY,uZ,u0 int32
var u1,fY,cO,JF,JG,u2,cP,l8,JH,JI,u3,iN,l9,u4,aM,fZ int32
var u5,iO,u6,u7,u8,cQ,u9,va,vb,vc,vd,f0,cR,JJ,JK,ve int32
var ma,cS,JL,JM,vf,bk,iP,vg,vh,vi,vj,vk,cT,vl,vm,vn int32
var vo,vp,f1,cU,JN,JO,vq,mb,cV,JP,JQ,vr,mc,vs,vt,md int32
var f2,me,iQ,JR,JS,vu,vv,vw,vx,JT,JU,mf,vy,JV,JW,aj int32
var mg,vz,f3,vA,vB,cW,mh,vC,iR,vD,vE,f4,vF,vG,vH,vI int32
var vJ,f5,cX,JX,JY,vK,cY,mi,JZ,J0,vL,iS,mj,aN,f6,vM int32
var iT,vN,vO,vP,cZ,vQ,vR,vS,vT,vU,f7,c0,J1,J2,vV,mk int32
var c1,J3,J4,vW,bl,iU,vX,vY,vZ,v0,v1,c2,v2,v3,v4,v5 int32
var v6,f8,c3,J5,J6,v7,ml,c4,J7,J8,v8,mm,v9,wa,mn,iV int32
var mo,f9,J9,Ka,wb,wc,wd,we,bm,X,wf,iW,wg,wh,wi,c5 int32
var wj,wk,wl,wm,wn,ga,c6,Kb,Kc,wo,mp,c7,Kd,Ke,wp,bn int32
var iX,wq,wr,ws,wt,wu,c8,wv,ww,wx,wy,wz,gb,c9,Kf,Kg int32
var wA,mq,da,Kh,Ki,wB,mr,wC,ms,iY,wD,gc,mt,iZ,Kj,Kk int32
var wE,wF,wG,wH,wI,wJ,db,wK,wL,wM,wN,wO,gd,dc,Kl,Km int32
var wP,mu,dd,Kn,Ko,wQ,Kp,Kq,mv,i0,mw,wR,ge,mx,i1,Kr int32
var Ks,wS,wT,wU,my,i2,mz,i3,mA,gf,Kt,Ku,wV,wW,wX,mB int32
var i4,mC,gg,mD,i5,Kv,Kw,wY,wZ,w0,A,t,B,bo,bp,i6 int32
var gh,de,w1,w2,w3,w4,w5,w6,df,gi,w7,w8,w9,xa,mE,dg int32
var xb,mF,mG,xc,Kx,mH,xd,xe,xf,xg,xh,ak,al,Ky,xi,Kz int32
var xj,KA,xk,KB,xl,KC,xm,KD,xn,KE,xo,KF,xp,xq,KG,mI int32
var KH,KI,KJ,dh,mJ,di,xr,xs,mK,xt,mL,xu,xv,xw,xx,KK int32
var mM,i7,mN,i8,mO,i9,xy,dj,dk,mP,xz,xA,xB,mQ,T,mR int32
var gj,mS,ja,mT,mU,gk,KL,xC,mV,KM,KN,xD,aO,gl,mW,xE int32
var jb,xF,xG,xH,dl,xI,xJ,xK,xL,xM,gm,dm,KO,KP,xN,mX int32
var dn,KQ,KR,xO,bq,jc,xP,xQ,xR,xS,xT,do,xU,xV,xW,xX int32
var xY,gn,dp,KS,KT,xZ,mY,dq,KU,KV,x0,mZ,m0,x1,KW,dr int32
var x2,KX,x3,KY,x4,x5,jd,gp,gq,gr,gs,x6,x7,x8,x9,ya int32
var m1,yb,yc,l,KZ,h,je,d,q,am,br,ds,O,aA,C,jf int32
var aP,K0,gt,jg,jh,ji,m2,m3,m4,yd,ye,yf,yg,K1,yh,yi int32
var gu,yj,m5,yk,yl,ym,yn,yo,yp,dt,m6,du,K2,jj,K3,K4 int32
var aQ,gv,m7,yq,jk,yr,ys,yt,dv,yu,yv,yw,yx,yy,gw,dw int32
var K5,K6,yz,m8,dx,K7,K8,yA,bs,jl,yB,yC,yD,yE,yF,dy int32
var yG,yH,yI,yJ,yK,gx,dz,K9,La,yL,m9,dA,Lb,Lc,yM,na int32
var nb,gy,bt,bu,jm,gz,dB,yN,yO,yP,yQ,yR,yS,dC,gA,yT int32
var yU,yV,yW,nc,gB,yX,yY,nd,ne,yZ,Ld,nf,y0,y1,y2,y3 int32
var y4,an,ao,Le,y5,Lf,y6,Lg,y7,Lh,y8,Li,y9,Lj,za,Lk int32
var zb,zc,Ll,zd,Lm,ng,Ln,nh,ze,zf,jn,zg,zh,gC,zi,zj int32
var zk,zl,zm,gD,dD,Lo,Lp,zn,dE,ni,Lq,Lr,zo,jo,nj,zp int32
var aR,gE,zq,jp,zr,zs,zt,dF,zu,zv,zw,zx,zy,gF,dG,Ls int32
var Lt,zz,nk,dH,Lu,Lv,zA,bv,jq,zB,zC,zD,zE,zF,dI,zG int32
var zH,zI,zJ,zK,gG,dJ,Lw,Lx,zL,nl,dK,Ly,Lz,zM,nm,zN int32
var zO,nn,gH,no,jr,LA,LB,zP,zQ,zR,zS,LC,LD,np,zT,LE int32
var LF,ap,nq,zU,gI,zV,zW,dL,nr,zX,js,zY,zZ,gJ,z0,z1 int32
var z2,z3,z4,gK,dM,LG,LH,z5,dN,ns,LI,LJ,z6,jt,nt,aS int32
var gL,z7,ju,z8,z9,Aa,dO,Ab,Ac,Ad,Ae,Af,gM,dP,LK,LL int32
var Ag,nu,dQ,LM,LN,Ah,bw,jv,Ai,Aj,Ak,Al,Am,dR,An,Ao int32
var Ap,Aq,Ar,gN,dS,LO,LP,As,nv,dT,LQ,LR,At,nw,Au,Av int32
var nx,jw,ny,gO,LS,LT,Aw,Ax,Ay,Az,bx,Y,AA,jx,AB,AC int32
var AD,dU,AE,AF,AG,AH,AI,gP,dV,LU,LV,AJ,nz,dW,LW,LX int32
var AK,by,jy,AL,AM,AN,AO,AP,dX,AQ,AR,AS,AT,AU,gQ,dY int32
var LY,LZ,AV,nA,dZ,L0,L2,AW,nB,AX,nC,jz,AY,gR,nD,jA int32
var L5,Ma,AZ,A0,A1,A2,A3,A4,d0,A5,A6,A7,A8,A9,gS,d1 int32
var Mb,Mc,Ba,nE,d2,Md,Me,Bb,Mf,Mg,nF,jB,nG,Bc,gT,nH int32
var jC,Mh,Mi,Bd,Be,Bf,nI,jD,nJ,jE,nK,gU,Mj,Mk,Bg,Bh int32
var Bi,nL,jF,nM,gV,nN,jG,Ml,Mm,Bj,Bk,Bl,D,u,E,bz int32
var bA,jH,gW,d3,Bm,Bn,Bo,Bp,Bq,Br,d4,gX,Bs,Bt,Bu,Bv int32
var nO,d5,Bw,nP,nQ,Bx,Mn,nR,By,Bz,BA,BB,BC,aq,ar,Mo int32
var BD,Mp,BE,Mq,BF,Mr,BG,Ms,BH,Mt,BI,Mu,BJ,Mv,BK,BL int32
var Mw,nS,Mx,My,Mz,d6,nT,d7,BM,BN,nU,BO,nV,BP,BQ,BR int32
var BS,MA,nW,jI,nX,jJ,nY,jK,BT,d8,d9,nZ,BU,BV,BW,n0 int32
var U,n1,gY,n2,jL,n3,n4,gZ,MB,BX,n5,MC,MD,BY,aT,g0 int32
var n6,BZ,jM,B0,B1,B2,ea,B3,B4,B5,B6,B7,g1,eb,ME,MF int32
var B8,n7,ec,MG,MH,B9,bB,jN,Ca,Cb,Cc,Cd,Ce,ed,Cf,Cg int32
var Ch,Ci,Cj,g2,ee,MI,MJ,Ck,n8,ef,MK,ML,Cl,n9,oa,Cm int32
var MM,eg,Cn,MN,Co,MO,Cp,Cq,jO,g3,g4,g5,g6,Cr,Cs,Ct int32
var Cu,Cv,ob,Cw,Cx,n,MP,i,jP,e,r,as,bC,eh,P,aB int32
var F,jQ,aU,MQ,g7,jR,jS,jT,oc,od,oe,Cy,Cz,CA,CB,MR int32
var CC,CD,g8,CE,of,CF,CG,CH,CI,CJ,CK,ei,og,ej,MS,jU int32
var MT,MU,aV,g9,oh,CL,jV,CM,CN,CO,ek,CP,CQ,CR,CS,CT int32
var ha,el,MV,MW,CU,oi,em,MX,MY,CV,bD,jW,CW,CX,CY,CZ int32
var C0,en,C1,C2,C3,C4,C5,hb,eo,MZ,M0,C6,oj,ep,M1,M2 int32
var C7,ok,ol,hc,bE,bF,jX,hd,eq,C8,C9,Da,Db,Dc,Dd,er int32
var he,De,Df,Dg,Dh,om,hf,Di,Dj,on,oo,Dk,M3,op,Dl,Dm int32
var Dn,Do,Dp,at,au,M4,Dq,M5,Dr,M6,Ds,M7,Dt,M8,Du,M9 int32
var Dv,Na,Dw,Dx,Nb,Dy,Nc,oq,Nd,or,Dz,DA,jY,DB,DC,hg int32
var DD,DE,DF,DG,DH,hh,es,Ne,Nf,DI,et,os,Ng,Nh,DJ,jZ int32
var ot,DK,aW,hi,DL,j0,DM,DN,DO,eu,DP,DQ,DR,DS,DT,hj int32
var ev,Ni,Nj,DU,ou,ew,Nk,Nl,DV,bG,j1,DW,DX,DY,DZ,D0 int32
var ex,D1,D2,D3,D4,D5,hk,ey,Nm,Nn,D6,ov,ez,No,Np,D7 int32
var ow,D8,D9,ox,hl,oy,j2,Nq,Nr,Ea,Eb,Ec,Ed,Ns,Nt,oz int32
var Ee,Nu,Nv,av,oA,Ef,hm,Eg,Eh,eA,oB,Ei,j3,Ej,Ek,hn int32
var El,Em,En,Eo,Ep,ho,eB,Nw,Nx,Eq,eC,oC,Ny,Nz,Er,j4 int32
var oD,aX,hp,Es,j5,Et,Eu,Ev,eD,Ew,Ex,Ey,Ez,EA,hq,eE int32
var NA,NB,EB,oE,eF,NC,ND,EC,bH,j6,ED,EE,EF,EG,EH,eG int32
var EI,EJ,EK,EL,EM,hr,eH,NE,NF,EN,oF,eI,NG,NH,EO,oG int32
var EP,EQ,oH,j7,oI,hs,NI,NJ,ER,ES,ET,EU,bI,Z,EV,j8 int32
var EW,EX,EY,eJ,EZ,E0,E1,E2,E3,ht,eK,NK,NL,E4,oJ,eL int32
var NM,NN,E5,bJ,j9,E6,E7,E8,E9,Fa,eM,Fb,Fc,Fd,Fe,Ff int32
var hu,eN,NO,NP,Fg,oK,eO,NQ,NR,Fh,oL,Fi,oM,ka,Fj,hv int32
var oN,kb,NS,NT,Fk,Fl,Fm,Fn,Fo,Fp,eP,Fq,Fr,Fs,Ft,Fu int32
var hw,eQ,NU,NV,Fv,oO,eR,NW,NX,Fw,NY,NZ,oP,kc,oQ,Fx int32
var hx,oR,kd,N0,N1,Fy,Fz,FA,oS,ke,oT,kf,oU,hy,N2,N3 int32
var FB,FC,FD,oV,kg,oW,hz,oX,kh,N4,N5,FE,FF,FG,G,v int32
var H,bK,bL,ki,hA,eS,FH,FI,FJ,FK,FL,FM,eT,hB,FN,FO int32
var FP,FQ,oY,eU,FR,oZ,o0,FS,N6,o1,FT,FU,FV,FW,FX,aw int32
var ax,N7,FY,N8,FZ,N9,F0,Oa,F1,Ob,F2,Oc,F3,Od,F4,Oe int32
var F5,F6,Of,o2,Og,Oh,Oi,eV,o3,eW,F7,F8,o4,F9,o5,Ga int32
var Gb,Gc,Gd,Oj,o6,kj,o7,kk,o8,kl,Ge,eX,eY,o9,Gf,Gg int32
var Gh,pa,V,pb,hC,pc,km,pd,pe,hD,Ok,Gi,pf,Ol,Om,Gj int32
var aY,hE,pg,Gk,kn,Gl,Gm,Gn,eZ,Go,Gp,Gq,Gr,Gs,hF,e0 int32
var On,Oo,Gt,ph,e1,Op,Oq,Gu,bM,ko,Gv,Gw,Gx,Gy,Gz,e2 int32
var GA,GB,GC,GD,GE,hG,e3,Or,Os,GF,pi,e4,Ot,Ou,GG,pj int32
var pk,GH,Ov,e5,GI,Ow,GJ,Ox,GK,GL,kp,hH,hI,hJ,hK,aC int32
var aZ,a0,a1,a2,GM,GN,GO,GP,GQ,GR,GS,GT,GU,GV,GW,GX int32
var hL,GY,kq,GZ,Oy,Oz,OA,OB,OC,OD,OE,OF,OG,OH,OI,OJ int64
var OK,OL,OM,ON,kr,G0,OO,OP,OQ,OR,OS,OT,OU,OV,OW,OX int64
var OY,OZ,O0,O1,O2,O3,O4,G1,O5,O6,O7,O8,hM,ks,G2,O9 int64
var kt,G3,G4,Pa,Pb,Pc,Pd,Pe,Pf,Pg,Ph,Pi,Pj,Pk,Pl,Pm int64
var Pn,Po,Pp,ku,G5,Pq,Pr,Ps,Pt,Pu,Pv,Pw,Px,Py,Pz,PA int64
var PB,PC,PD,PE,PF,G6,G7,PG,G8,PH,PI,PJ,G9,hN,kv,Ha int64
var PK,kw,Hb,Hc,PL,PM,PN,PO,PP,PQ,PR,PS,PT,PU,PV,PW int64
var PX,PY,PZ,P0,kx,Hd,P1,P2,P3,P4,P5,P6,P7,P8,P9,Qa int64
var Qb,Qc,Qd,Qe,Qf,Qg,He,Hf,Qh,Hg,Qi,Qj,Qk,Hh,hO,ky int64
var Hi,Ql,kz,Hj,Hk,Qm,Qn,Qo,Qp,Qq,Qr,Qs,Qt,Qu,Qv,Qw int64
var Qx,Qy,Qz,QA,QB,kA,Hl,QC,QD,QE,QF,QG,QH,QI,QJ,QK int64
var QL,QM,QN,QO,QP,QQ,QR,Hm,Hn,QS,Ho,QT,QU,QV,Hp int64
_,_,_,_,_,_,_,_=Hx,I1,Jj,KL,K2,MB,MS,Ok
J= *_i32(a,uint32(l0)+4)
kB= *_i32(a,uint32(l0)+12)
pl=l3-J+l4
Hq= *_i32(a,uint32(l0)+184)
pm=int32(1)<<(uint(Hq)%32)
if uint32(pm)<uint32(pl-kB){goto cD
}
pn=kB
cE:Hr= *_i32(a,uint32(l0)+24)
if Hr!=0{goto cF
}
a3=pn
cG:e6=J+a3
hP=l3-e6
a4= *_i32(a,uint32(l0)+180)
K= *_i32(a,uint32(a4)+4)
bN= *_i32(a,uint32(a4))
e7=K-bN+a3
hQ=0-e7
I=l3+l4
hR=I-8
e8= *_i32(a,uint32(a4)+12)
e9=K+e8
hS=e9-bN
hT= *_i32(a,uint32(l0)+216)
aD= *_i32(a,uint32(l2)+4)
aE= *_i32(a,uint32(l2))
hU= *_i32(a,uint32(l0)+188)
hV= *_i32(a,uint32(l0)+100)
hW= *_i32(a,uint32(l0)+192)
hX= *_i32(a,uint32(l0)+92)
R= *_i32(a,uint32(a4)+188)
S= *_i32(a,uint32(a4)+192)
hY= *_i32(a,uint32(a4)+100)
hZ= *_i32(a,uint32(a4)+92)
Hs= *_i32(a,uint32(l0)+200)
switch Hs-5{case 0:goto cH
case 1:goto cI
case 2:goto cJ
default:}
if hT==0{goto ar
}
if uint32(S)<=29{goto cK
}
cL:if 29<uint32(R){goto ar
}
pq=0
cM:pr=pq- -64
if uint32(pr)<uint32(int32(4)<<(uint(R)%32)){pq=pr
goto cM
}
ar:ps=base.B2i32(hP==hS)
if l4-8<=ps{aC=l2
aZ=l3
a0=aD
a1=I
a2=aE
goto e
}
kC=1
pt=32
j=l1
Ht=l2
f=l3
h0=aD
b=ps+l3
hL=base.I64_extend_i32_u(64-hW)
Hu=hQ+K
o=I
aa=J
a5=aE
L=a3
h1=pt-hU
w=e6
h2=K
bO=I-3
aF=bN
ay=I-pt
fa=hX
GY=base.I64_extend_i32_u(56-S)
h3=e7
h4=e9
h5=hV
kD=hR
kE=e8
kF=I-kC
pu=J-kC
pv=J+12
Hv=24-R
pw=hZ
Hw=hY
px=K-kC
cN:kq= *_i64(a,uint32(b))
GZ=kq* -3523014627327384477
py=2
pz=fa+base.I32_wrap_i64(int64(uint64(GZ)>>(uint(hL)%64)))<<(uint(py)%32)
fb= *_i32(a,uint32(pz))
pA=base.I32_wrap_i64(kq)* -1640531535
pB=h5+int32(uint32(pA)>>(uint(h1)%32))<<(uint(py)%32)
kG= *_i32(a,uint32(pB))
pC=base.I32_wrap_i64(int64(uint64(GZ)>>(uint(GY)%64)))
pD=6
pE=67108860
pF= *_i32(a,uint32(pw+int32(uint32(pC)>>(uint(pD)%32))&pE))
pG=int32(uint32(pA)>>(uint(Hv)%32))
pH= *_i32(a,uint32(Hw+int32(uint32(pG)>>(uint(pD)%32))&pE))
bP=b-aa
*_i32(a,uint32(pB))=bP
*_i32(a,uint32(pz))=bP
kH=bP+1
bQ=kH-a5
if 4294967292<uint32(bQ-L){goto as
}
Hx=base.B2i32(uint32(bQ)<uint32(L))
if uint32(bQ)<uint32(L){goto cO
}
h6=bQ+aa
cP:Hy= *_i32(a,uint32(h6))
Hz= *_i32(a,uint32(b)+1)
if Hy!=Hz{goto as
}
aG=b+5
fc=h6+4
if uint32(bQ)<uint32(L){goto cQ
}
kI=o
cR:pI=aG+(kI-fc)
if uint32(pI)<uint32(o){goto cS
}
h7=o
cT:pJ=h7-3
if uint32(aG)<uint32(pJ){goto cU
}
fd=fc
bS=aG
cV:if uint32(h7-1)<=uint32(bS){kJ=fd
bT=bS
goto at
}
HA=int32(*_u16(a,uint32(fd)))
HB=int32(*_u16(a,uint32(bS)))
if HA!=HB{kJ=fd
bT=bS
goto at
}
pR=2
kJ=fd+pR
bT=bS+pR
at:if uint32(bT)<uint32(h7){goto cW
}
pS=bT
cX:a6=pS-aG
au:if kI==a6+fc{goto cY
}
kM=a6
cZ:ff=b+1
a7=ff-f
a8= *_i32(a,uint32(j)+12)
if uint32(ff)<=uint32(ay){goto c0
}
if uint32(f)<=uint32(ay){goto c1
}
kN=a8
fi=f
c2:if uint32(ff)<=uint32(fi){goto j
}
qf=b-fi
qg=(qf+1)&7
if qg!=0{goto c3
}
ql=kN
qm=fi
c4:if uint32(qf)<7{goto j
}
ab=ql
ac=qm
c5:HJ=int32(*_u8(a,uint32(ac)))
*_u8(a,uint32(ab))=uint8(HJ)
qn=1
HK=int32(*_u8(a,uint32(ac+qn)))
*_u8(a,uint32(ab+qn))=uint8(HK)
qo=2
HL=int32(*_u8(a,uint32(ac+qo)))
*_u8(a,uint32(ab+qo))=uint8(HL)
qp=3
HM=int32(*_u8(a,uint32(ac+qp)))
*_u8(a,uint32(ab+qp))=uint8(HM)
qq=4
HN=int32(*_u8(a,uint32(ac+qq)))
*_u8(a,uint32(ab+qq))=uint8(HN)
qr=5
HO=int32(*_u8(a,uint32(ac+qr)))
*_u8(a,uint32(ab+qr))=uint8(HO)
qs=6
HP=int32(*_u8(a,uint32(ac+qs)))
*_u8(a,uint32(ab+qs))=uint8(HP)
qt=7
qu=ac+qt
HQ=int32(*_u8(a,uint32(qu)))
*_u8(a,uint32(ab+qt))=uint8(HQ)
qv=8
if qu!=b{ab=ab+qv
ac=ac+qv
goto c5
}
j:HR= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=HR+a7
kR= *_i32(a,uint32(j)+4)
if uint32(a7)<65536{ct=kR
goto av
}
*_i32(a,uint32(j)+36)=1
HS= *_i32(a,uint32(j))
*_i32(a,uint32(j)+40)=(kR-HS)>>3
ct=kR
av:s4=kM+4
s5=1
*_i32(a,uint32(ct))=s5
*_u16(a,uint32(ct)+4)=uint16(a7)
lv=kM+s5
if uint32(lv)<=65535{lx=lv
iw=ct
ly=s4
ix=h0
lz=ff
iy=a5
goto aw
}
s6=lv
lw=ct
s7=s4
s8=h0
s9=ff
ta=a5
c6: *_i32(a,uint32(j)+36)=2
IY= *_i32(a,uint32(j))
*_i32(a,uint32(j)+40)=(lw-IY)>>3
lx=s6
iw=lw
ly=s7
ix=s8
lz=s9
iy=ta
aw: *_u16(a,uint32(iw)+6)=uint16(lx)
tb=iw+8
*_i32(a,uint32(j)+4)=tb
cu=ly+lz
if uint32(kD)<uint32(cu){goto c7
}
cv=2
lA=bP+cv
tc=aa+lA
O4= *_i64(a,uint32(tc))
G1= -3523014627327384477
*_i32(a,uint32(fa+base.I32_wrap_i64(int64(uint64(O4*G1)>>(uint(hL)%64)))<<(uint(cv)%32)))=lA
td=cu-cv
O5= *_i64(a,uint32(td))
*_i32(a,uint32(fa+base.I32_wrap_i64(int64(uint64(O5*G1)>>(uint(hL)%64)))<<(uint(cv)%32)))=td-aa
IZ= *_i32(a,uint32(tc))
te= -1640531535
*_i32(a,uint32(h5+int32(uint32(IZ*te)>>(uint(h1)%32))<<(uint(cv)%32)))=lA
tf=cu-1
I0= *_i32(a,uint32(tf))
*_i32(a,uint32(h5+int32(uint32(I0*te)>>(uint(h1)%32))<<(uint(cv)%32)))=tf-aa
lB=tb
lC=cu
lD=ix
lE=iy
tg=lB
Q=lC
fF=lD
iz=lE
c8:lF=Q-aa
fG=lF-fF
if 4294967292<uint32(fG-L){goto ax
}
I1=base.B2i32(uint32(fG)<uint32(L))
if uint32(fG)<uint32(L){goto c9
}
th=aa
da:lG=th+fG
I2= *_i32(a,uint32(lG))
I3= *_i32(a,uint32(Q))
if I2!=I3{goto ax
}
ti=4
aJ=Q+ti
fH=lG+ti
if uint32(fG)<uint32(L){goto db
}
lH=o
dc:tj=aJ+(lH-fH)
if uint32(tj)<uint32(o){goto dd
}
iA=o
de:tk=iA-3
if uint32(aJ)<uint32(tk){goto df
}
fI=fH
cx=aJ
dg:if uint32(iA-1)<=uint32(cx){lI=fI
cy=cx
goto ay
}
I4=int32(*_u16(a,uint32(fI)))
I5=int32(*_u16(a,uint32(cx)))
if I4!=I5{lI=fI
cy=cx
goto ay
}
ts=2
lI=fI+ts
cy=cx+ts
ay:if uint32(cy)<uint32(iA){goto dh
}
tt=cy
di:bf=tt-aJ
az:if lH==bf+fH{goto dj
}
lL=bf
dk:if uint32(Q)<=uint32(ay){goto dl
}
cC=tg
dm:tH=1
*_i32(a,uint32(cC))=tH
Jd=0
*_u16(a,uint32(cC)+4)=uint16(Jd)
tI=lL+tH
if 65536<=uint32(tI){goto dn
}
do:Jf= *_i32(a,uint32(Q))
tJ=2
*_i32(a,uint32(h5+int32(uint32(Jf*-1640531535)>>(uint(h1)%32))<<(uint(tJ)%32)))=lF
*_u16(a,uint32(cC)+6)=uint16(tI)
tK=cC+8
*_i32(a,uint32(j)+4)=tK
O8= *_i64(a,uint32(Q))
*_i32(a,uint32(fa+base.I32_wrap_i64(int64(uint64(O8*-3523014627327384477)>>(uint(hL)%64)))<<(uint(tJ)%32)))=lF
iC=Q+lL+4
if uint32(iC)<=uint32(kD){lB=tK
lC=iC
lD=iz
lE=fF
tg=lB
Q=lC
fF=lD
iz=lE
goto c8
}
fK=iC
fL=iz
fM=iC
fN=fF
k:if uint32(fM)<uint32(kD){f=fK
h0=fL
b=fM
a5=fN
goto cN
}
aC=Ht
aZ=fK
a0=fL
a1=o
a2=fN
e: *_i32(a,uint32(aC)+4)=a0
*_i32(a,uint32(aC))=a2
return a1-aZ
cD:pn=pl-pm
goto cE
cF:a3=kB
goto cG
cH:if hT==0{goto aA
}
if uint32(S)<=29{goto dp
}
dq:if 29<uint32(R){goto aA
}
Ct=0
dr:Cu=Ct- -64
if uint32(Cu)<uint32(int32(4)<<(uint(R)%32)){Ct=Cu
goto dr
}
aA:Cv=base.B2i32(hP==hS)
if l4-8<=Cv{aC=l2
aZ=l3
a0=aD
a1=I
a2=aE
goto e
}
ob=1
Cw=56
Cx=64
n=l1
MP=l2
i=l3
jP=aD
e=Cv+l3
r=I
hO=base.I64_extend_i32_u(Cx-hW)
as=J
bC=aE
eh=I-3
P=a3
aB=I-32
F=e6
jQ=K
aU=bN
MQ=hQ+K
g7=hX
ky=base.I64_extend_i32_u(Cx-hU)
jR=e7
jS=e9
jT=hV
oc=I-ob
od=hR
oe=e8
Cy=J-ob
Cz=J+12
CA=K-ob
CB=hZ
Hi=base.I64_extend_i32_u(Cw-S)
Ql=base.I64_extend_i32_u(Cw-R)
MR=hY
ds:kz= *_i64(a,uint32(e))
Hj=kz* -3523014627327384477
CC=2
CD=g7+base.I32_wrap_i64(int64(uint64(Hj)>>(uint(hO)%64)))<<(uint(CC)%32)
g8= *_i32(a,uint32(CD))
Hk=kz* -3523014627271114752
CE=jT+base.I32_wrap_i64(int64(uint64(Hk)>>(uint(ky)%64)))<<(uint(CC)%32)
of= *_i32(a,uint32(CE))
CF=base.I32_wrap_i64(int64(uint64(Hj)>>(uint(Hi)%64)))
CG=6
CH=67108860
CI= *_i32(a,uint32(CB+int32(uint32(CF)>>(uint(CG)%32))&CH))
CJ=base.I32_wrap_i64(int64(uint64(Hk)>>(uint(Ql)%64)))
CK= *_i32(a,uint32(MR+int32(uint32(CJ)>>(uint(CG)%32))&CH))
ei=e-as
*_i32(a,uint32(CE))=ei
*_i32(a,uint32(CD))=ei
og=ei+1
ej=og-bC
if 4294967292<uint32(ej-P){goto aB
}
MS=base.B2i32(uint32(ej)<uint32(P))
if uint32(ej)<uint32(P){goto dt
}
jU=ej+as
du:MT= *_i32(a,uint32(jU))
MU= *_i32(a,uint32(e)+1)
if MT!=MU{goto aB
}
aV=e+5
g9=jU+4
if uint32(ej)<uint32(P){goto dv
}
oh=r
dw:CL=aV+(oh-g9)
if uint32(CL)<uint32(r){goto dx
}
jV=r
dy:CM=jV-3
if uint32(aV)<uint32(CM){goto dz
}
ha=g9
el=aV
dA:if uint32(jV-1)<=uint32(el){oi=ha
em=el
goto aC
}
MV=int32(*_u16(a,uint32(ha)))
MW=int32(*_u16(a,uint32(el)))
if MV!=MW{oi=ha
em=el
goto aC
}
CU=2
oi=ha+CU
em=el+CU
aC:if uint32(em)<uint32(jV){goto dB
}
CV=em
dC:bD=CV-aV
aD:if oh==bD+g9{goto dD
}
ol=bD
dE:hc=e+1
bE=hc-i
bF= *_i32(a,uint32(n)+12)
if uint32(hc)<=uint32(aB){goto dF
}
if uint32(i)<=uint32(aB){goto dG
}
om=bF
hf=i
dH:if uint32(hc)<=uint32(hf){goto l
}
Di=e-hf
Dj=(Di+1)&7
if Dj!=0{goto dI
}
Do=om
Dp=hf
dJ:if uint32(Di)<7{goto l
}
at=Do
au=Dp
dK:M4=int32(*_u8(a,uint32(au)))
*_u8(a,uint32(at))=uint8(M4)
Dq=1
M5=int32(*_u8(a,uint32(au+Dq)))
*_u8(a,uint32(at+Dq))=uint8(M5)
Dr=2
M6=int32(*_u8(a,uint32(au+Dr)))
*_u8(a,uint32(at+Dr))=uint8(M6)
Ds=3
M7=int32(*_u8(a,uint32(au+Ds)))
*_u8(a,uint32(at+Ds))=uint8(M7)
Dt=4
M8=int32(*_u8(a,uint32(au+Dt)))
*_u8(a,uint32(at+Dt))=uint8(M8)
Du=5
M9=int32(*_u8(a,uint32(au+Du)))
*_u8(a,uint32(at+Du))=uint8(M9)
Dv=6
Na=int32(*_u8(a,uint32(au+Dv)))
*_u8(a,uint32(at+Dv))=uint8(Na)
Dw=7
Dx=au+Dw
Nb=int32(*_u8(a,uint32(Dx)))
*_u8(a,uint32(at+Dw))=uint8(Nb)
Dy=8
if Dx!=e{at=at+Dy
au=au+Dy
goto dK
}
l:Nc= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+12)=Nc+bE
oq= *_i32(a,uint32(n)+4)
if uint32(bE)<65536{eW=oq
goto aE
}
*_i32(a,uint32(n)+36)=1
Nd= *_i32(a,uint32(n))
*_i32(a,uint32(n)+40)=(oq-Nd)>>3
eW=oq
aE:F7=ol+4
F8=1
*_i32(a,uint32(eW))=F8
*_u16(a,uint32(eW)+4)=uint16(bE)
o4=ol+F8
if uint32(o4)<=65535{o6=o4
kj=eW
o7=F7
kk=jP
o8=hc
kl=bC
goto aF
}
F9=o4
o5=eW
Ga=F7
Gb=jP
Gc=hc
Gd=bC
dL: *_i32(a,uint32(n)+36)=2
Oj= *_i32(a,uint32(n))
*_i32(a,uint32(n)+40)=(o5-Oj)>>3
o6=F9
kj=o5
o7=Ga
kk=Gb
o8=Gc
kl=Gd
aF: *_u16(a,uint32(kj)+6)=uint16(o6)
Ge=kj+8
*_i32(a,uint32(n)+4)=Ge
eX=o7+o8
if uint32(od)<uint32(eX){goto dM
}
eY=2
o9=ei+eY
Hm= *_i64(a,uint32(as+o9))
Hn= -3523014627327384477
*_i32(a,uint32(g7+base.I32_wrap_i64(int64(uint64(Hm*Hn)>>(uint(hO)%64)))<<(uint(eY)%32)))=o9
Gf=eX-eY
QS= *_i64(a,uint32(Gf))
*_i32(a,uint32(g7+base.I32_wrap_i64(int64(uint64(QS*Hn)>>(uint(hO)%64)))<<(uint(eY)%32)))=Gf-as
Ho= -3523014627271114752
*_i32(a,uint32(jT+base.I32_wrap_i64(int64(uint64(Hm*Ho)>>(uint(ky)%64)))<<(uint(eY)%32)))=o9
Gg=eX-1
QT= *_i64(a,uint32(Gg))
*_i32(a,uint32(jT+base.I32_wrap_i64(int64(uint64(QT*Ho)>>(uint(ky)%64)))<<(uint(eY)%32)))=Gg-as
pa=Ge
pb=eX
pc=kk
pd=kl
Gh=pa
V=pb
hC=pc
km=pd
dN:pe=V-as
hD=pe-hC
if 4294967292<uint32(hD-P){goto aG
}
Ok=base.B2i32(uint32(hD)<uint32(P))
if uint32(hD)<uint32(P){goto dO
}
Gi=as
dP:pf=Gi+hD
Ol= *_i32(a,uint32(pf))
Om= *_i32(a,uint32(V))
if Ol!=Om{goto aG
}
Gj=4
aY=V+Gj
hE=pf+Gj
if uint32(hD)<uint32(P){goto dQ
}
pg=r
dR:Gk=aY+(pg-hE)
if uint32(Gk)<uint32(r){goto dS
}
kn=r
dT:Gl=kn-3
if uint32(aY)<uint32(Gl){goto dU
}
hF=hE
e0=aY
dV:if uint32(kn-1)<=uint32(e0){ph=hF
e1=e0
goto aH
}
On=int32(*_u16(a,uint32(hF)))
Oo=int32(*_u16(a,uint32(e0)))
if On!=Oo{ph=hF
e1=e0
goto aH
}
Gt=2
ph=hF+Gt
e1=e0+Gt
aH:if uint32(e1)<uint32(kn){goto dW
}
Gu=e1
dX:bM=Gu-aY
aI:if pg==bM+hE{goto dY
}
pk=bM
dZ:if uint32(V)<=uint32(aB){goto d0
}
e5=Gh
d1:GI=1
*_i32(a,uint32(e5))=GI
Ow=0
*_u16(a,uint32(e5)+4)=uint16(Ow)
GJ=pk+GI
if 65536<=uint32(GJ){goto d2
}
d3:Hp= *_i64(a,uint32(V))
GK=2
*_i32(a,uint32(jT+base.I32_wrap_i64(int64(uint64(Hp*-3523014627271114752)>>(uint(ky)%64)))<<(uint(GK)%32)))=pe
*_u16(a,uint32(e5)+6)=uint16(GJ)
GL=e5+8
*_i32(a,uint32(n)+4)=GL
*_i32(a,uint32(g7+base.I32_wrap_i64(int64(uint64(Hp*-3523014627327384477)>>(uint(hO)%64)))<<(uint(GK)%32)))=pe
kp=V+pk+4
if uint32(kp)<=uint32(od){pa=GL
pb=kp
pc=km
pd=hC
Gh=pa
V=pb
hC=pc
km=pd
goto dN
}
hH=kp
hI=km
hJ=kp
hK=hC
m:if uint32(hJ)<uint32(od){i=hH
jP=hI
e=hJ
bC=hK
goto ds
}
aC=MP
aZ=hH
a0=hI
a1=r
a2=hK
goto e
cI:if hT==0{goto aJ
}
if uint32(S)<=29{goto d4
}
d5:if 29<uint32(R){goto aJ
}
x8=0
d6:x9=x8- -64
if uint32(x9)<uint32(int32(4)<<(uint(R)%32)){x8=x9
goto d6
}
aJ:ya=base.B2i32(hP==hS)
if l4-8<=ya{aC=l2
aZ=l3
a0=aD
a1=I
a2=aE
goto e
}
m1=1
yb=56
yc=64
l=l1
KZ=l2
h=l3
je=aD
d=ya+l3
q=I
hN=base.I64_extend_i32_u(yc-hW)
am=J
br=aE
ds=I-3
O=a3
aA=I-32
C=e6
jf=K
aP=bN
K0=hQ+K
gt=hX
kv=base.I64_extend_i32_u(yc-hU)
jg=e7
jh=e9
ji=hV
m2=I-m1
m3=hR
m4=e8
yd=J-m1
ye=J+12
yf=K-m1
yg=hZ
Ha=base.I64_extend_i32_u(yb-S)
PK=base.I64_extend_i32_u(yb-R)
K1=hY
d7:kw= *_i64(a,uint32(d))
Hb=kw* -3523014627327384477
yh=2
yi=gt+base.I32_wrap_i64(int64(uint64(Hb)>>(uint(hN)%64)))<<(uint(yh)%32)
gu= *_i32(a,uint32(yi))
Hc=kw* -3523014627193847808
yj=ji+base.I32_wrap_i64(int64(uint64(Hc)>>(uint(kv)%64)))<<(uint(yh)%32)
m5= *_i32(a,uint32(yj))
yk=base.I32_wrap_i64(int64(uint64(Hb)>>(uint(Ha)%64)))
yl=6
ym=67108860
yn= *_i32(a,uint32(yg+int32(uint32(yk)>>(uint(yl)%32))&ym))
yo=base.I32_wrap_i64(int64(uint64(Hc)>>(uint(PK)%64)))
yp= *_i32(a,uint32(K1+int32(uint32(yo)>>(uint(yl)%32))&ym))
dt=d-am
*_i32(a,uint32(yj))=dt
*_i32(a,uint32(yi))=dt
m6=dt+1
du=m6-br
if 4294967292<uint32(du-O){goto aK
}
K2=base.B2i32(uint32(du)<uint32(O))
if uint32(du)<uint32(O){goto d8
}
jj=du+am
d9:K3= *_i32(a,uint32(jj))
K4= *_i32(a,uint32(d)+1)
if K3!=K4{goto aK
}
aQ=d+5
gv=jj+4
if uint32(du)<uint32(O){goto ea
}
m7=q
eb:yq=aQ+(m7-gv)
if uint32(yq)<uint32(q){goto ec
}
jk=q
ed:yr=jk-3
if uint32(aQ)<uint32(yr){goto ee
}
gw=gv
dw=aQ
ef:if uint32(jk-1)<=uint32(dw){m8=gw
dx=dw
goto aL
}
K5=int32(*_u16(a,uint32(gw)))
K6=int32(*_u16(a,uint32(dw)))
if K5!=K6{m8=gw
dx=dw
goto aL
}
yz=2
m8=gw+yz
dx=dw+yz
aL:if uint32(dx)<uint32(jk){goto eg
}
yA=dx
eh:bs=yA-aQ
aM:if m7==bs+gv{goto ei
}
nb=bs
ej:gy=d+1
bt=gy-h
bu= *_i32(a,uint32(l)+12)
if uint32(gy)<=uint32(aA){goto ek
}
if uint32(h)<=uint32(aA){goto el
}
nc=bu
gB=h
em:if uint32(gy)<=uint32(gB){goto n
}
yX=d-gB
yY=(yX+1)&7
if yY!=0{goto en
}
y3=nc
y4=gB
eo:if uint32(yX)<7{goto n
}
an=y3
ao=y4
ep:Le=int32(*_u8(a,uint32(ao)))
*_u8(a,uint32(an))=uint8(Le)
y5=1
Lf=int32(*_u8(a,uint32(ao+y5)))
*_u8(a,uint32(an+y5))=uint8(Lf)
y6=2
Lg=int32(*_u8(a,uint32(ao+y6)))
*_u8(a,uint32(an+y6))=uint8(Lg)
y7=3
Lh=int32(*_u8(a,uint32(ao+y7)))
*_u8(a,uint32(an+y7))=uint8(Lh)
y8=4
Li=int32(*_u8(a,uint32(ao+y8)))
*_u8(a,uint32(an+y8))=uint8(Li)
y9=5
Lj=int32(*_u8(a,uint32(ao+y9)))
*_u8(a,uint32(an+y9))=uint8(Lj)
za=6
Lk=int32(*_u8(a,uint32(ao+za)))
*_u8(a,uint32(an+za))=uint8(Lk)
zb=7
zc=ao+zb
Ll=int32(*_u8(a,uint32(zc)))
*_u8(a,uint32(an+zb))=uint8(Ll)
zd=8
if zc!=d{an=an+zd
ao=ao+zd
goto ep
}
n:Lm= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l)+12)=Lm+bt
ng= *_i32(a,uint32(l)+4)
if uint32(bt)<65536{d7=ng
goto aN
}
*_i32(a,uint32(l)+36)=1
Ln= *_i32(a,uint32(l))
*_i32(a,uint32(l)+40)=(ng-Ln)>>3
d7=ng
aN:BM=nb+4
BN=1
*_i32(a,uint32(d7))=BN
*_u16(a,uint32(d7)+4)=uint16(bt)
nU=nb+BN
if uint32(nU)<=65535{nW=nU
jI=d7
nX=BM
jJ=je
nY=gy
jK=br
goto aO
}
BO=nU
nV=d7
BP=BM
BQ=je
BR=gy
BS=br
eq: *_i32(a,uint32(l)+36)=2
MA= *_i32(a,uint32(l))
*_i32(a,uint32(l)+40)=(nV-MA)>>3
nW=BO
jI=nV
nX=BP
jJ=BQ
nY=BR
jK=BS
aO: *_u16(a,uint32(jI)+6)=uint16(nW)
BT=jI+8
*_i32(a,uint32(l)+4)=BT
d8=nX+nY
if uint32(m3)<uint32(d8){goto er
}
d9=2
nZ=dt+d9
He= *_i64(a,uint32(am+nZ))
Hf= -3523014627327384477
*_i32(a,uint32(gt+base.I32_wrap_i64(int64(uint64(He*Hf)>>(uint(hN)%64)))<<(uint(d9)%32)))=nZ
BU=d8-d9
Qh= *_i64(a,uint32(BU))
*_i32(a,uint32(gt+base.I32_wrap_i64(int64(uint64(Qh*Hf)>>(uint(hN)%64)))<<(uint(d9)%32)))=BU-am
Hg= -3523014627193847808
*_i32(a,uint32(ji+base.I32_wrap_i64(int64(uint64(He*Hg)>>(uint(kv)%64)))<<(uint(d9)%32)))=nZ
BV=d8-1
Qi= *_i64(a,uint32(BV))
*_i32(a,uint32(ji+base.I32_wrap_i64(int64(uint64(Qi*Hg)>>(uint(kv)%64)))<<(uint(d9)%32)))=BV-am
n0=BT
n1=d8
n2=jJ
n3=jK
BW=n0
U=n1
gY=n2
jL=n3
es:n4=U-am
gZ=n4-gY
if 4294967292<uint32(gZ-O){goto aP
}
MB=base.B2i32(uint32(gZ)<uint32(O))
if uint32(gZ)<uint32(O){goto et
}
BX=am
eu:n5=BX+gZ
MC= *_i32(a,uint32(n5))
MD= *_i32(a,uint32(U))
if MC!=MD{goto aP
}
BY=4
aT=U+BY
g0=n5+BY
if uint32(gZ)<uint32(O){goto ev
}
n6=q
ew:BZ=aT+(n6-g0)
if uint32(BZ)<uint32(q){goto ex
}
jM=q
ey:B0=jM-3
if uint32(aT)<uint32(B0){goto ez
}
g1=g0
eb=aT
eA:if uint32(jM-1)<=uint32(eb){n7=g1
ec=eb
goto aQ
}
ME=int32(*_u16(a,uint32(g1)))
MF=int32(*_u16(a,uint32(eb)))
if ME!=MF{n7=g1
ec=eb
goto aQ
}
B8=2
n7=g1+B8
ec=eb+B8
aQ:if uint32(ec)<uint32(jM){goto eB
}
B9=ec
eC:bB=B9-aT
aR:if n6==bB+g0{goto eD
}
oa=bB
eE:if uint32(U)<=uint32(aA){goto eF
}
eg=BW
eG:Cn=1
*_i32(a,uint32(eg))=Cn
MN=0
*_u16(a,uint32(eg)+4)=uint16(MN)
Co=oa+Cn
if 65536<=uint32(Co){goto eH
}
eI:Hh= *_i64(a,uint32(U))
Cp=2
*_i32(a,uint32(ji+base.I32_wrap_i64(int64(uint64(Hh*-3523014627193847808)>>(uint(kv)%64)))<<(uint(Cp)%32)))=n4
*_u16(a,uint32(eg)+6)=uint16(Co)
Cq=eg+8
*_i32(a,uint32(l)+4)=Cq
*_i32(a,uint32(gt+base.I32_wrap_i64(int64(uint64(Hh*-3523014627327384477)>>(uint(hN)%64)))<<(uint(Cp)%32)))=n4
jO=U+oa+4
if uint32(jO)<=uint32(m3){n0=Cq
n1=jO
n2=jL
n3=gY
BW=n0
U=n1
gY=n2
jL=n3
goto es
}
g3=jO
g4=jL
g5=jO
g6=gY
o:if uint32(g5)<uint32(m3){h=g3
je=g4
d=g5
br=g6
goto d7
}
aC=KZ
aZ=g3
a0=g4
a1=q
a2=g6
goto e
cJ:if hT==0{goto aS
}
if uint32(S)<=29{goto eJ
}
eK:if 29<uint32(R){goto aS
}
tN=0
eL:tO=tN- -64
if uint32(tO)<uint32(int32(4)<<(uint(R)%32)){tN=tO
goto eL
}
aS:tP=base.B2i32(hP==hS)
if l4-8<=tP{aC=l2
aZ=l3
a0=aD
a1=I
a2=aE
goto e
}
lM=1
tQ=56
tR=64
k=l1
Jg=l2
g=l3
iD=aD
c=tP+l3
p=I
hM=base.I64_extend_i32_u(tR-hW)
ag=J
bg=aE
cD=I-3
N=a3
az=I-32
z=e6
iE=K
aK=bN
Jh=hQ+K
fO=hX
ks=base.I64_extend_i32_u(tR-hU)
iF=e7
iG=e9
iH=hV
lN=I-lM
lO=hR
lP=e8
tS=J-lM
tT=J+12
tU=K-lM
tV=hZ
G2=base.I64_extend_i32_u(tQ-S)
O9=base.I64_extend_i32_u(tQ-R)
Ji=hY
eM:kt= *_i64(a,uint32(c))
G3=kt* -3523014627327384477
tW=2
tX=fO+base.I32_wrap_i64(int64(uint64(G3)>>(uint(hM)%64)))<<(uint(tW)%32)
fP= *_i32(a,uint32(tX))
G4=kt* -3523014627193167104
tY=iH+base.I32_wrap_i64(int64(uint64(G4)>>(uint(ks)%64)))<<(uint(tW)%32)
lQ= *_i32(a,uint32(tY))
tZ=base.I32_wrap_i64(int64(uint64(G3)>>(uint(G2)%64)))
t0=6
t1=67108860
t2= *_i32(a,uint32(tV+int32(uint32(tZ)>>(uint(t0)%32))&t1))
t3=base.I32_wrap_i64(int64(uint64(G4)>>(uint(O9)%64)))
t4= *_i32(a,uint32(Ji+int32(uint32(t3)>>(uint(t0)%32))&t1))
cE=c-ag
*_i32(a,uint32(tY))=cE
*_i32(a,uint32(tX))=cE
lR=cE+1
cF=lR-bg
if 4294967292<uint32(cF-N){goto aT
}
Jj=base.B2i32(uint32(cF)<uint32(N))
if uint32(cF)<uint32(N){goto eN
}
iI=cF+ag
eO:Jk= *_i32(a,uint32(iI))
Jl= *_i32(a,uint32(c)+1)
if Jk!=Jl{goto aT
}
aL=c+5
fQ=iI+4
if uint32(cF)<uint32(N){goto eP
}
lS=p
eQ:t5=aL+(lS-fQ)
if uint32(t5)<uint32(p){goto eR
}
iJ=p
eS:t6=iJ-3
if uint32(aL)<uint32(t6){goto eT
}
fR=fQ
cH=aL
eU:if uint32(iJ-1)<=uint32(cH){lT=fR
cI=cH
goto aU
}
Jm=int32(*_u16(a,uint32(fR)))
Jn=int32(*_u16(a,uint32(cH)))
if Jm!=Jn{lT=fR
cI=cH
goto aU
}
ue=2
lT=fR+ue
cI=cH+ue
aU:if uint32(cI)<uint32(iJ){goto eV
}
uf=cI
eW:bh=uf-aL
aV:if lS==bh+fQ{goto eX
}
lW=bh
eY:fT=c+1
bi=fT-g
bj= *_i32(a,uint32(k)+12)
if uint32(fT)<=uint32(az){goto eZ
}
if uint32(g)<=uint32(az){goto e0
}
lX=bj
fW=g
e1:if uint32(fT)<=uint32(fW){goto p
}
uC=c-fW
uD=(uC+1)&7
if uD!=0{goto e2
}
uI=lX
uJ=fW
e3:if uint32(uC)<7{goto p
}
ah=uI
ai=uJ
e4:Jv=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(ah))=uint8(Jv)
uK=1
Jw=int32(*_u8(a,uint32(ai+uK)))
*_u8(a,uint32(ah+uK))=uint8(Jw)
uL=2
Jx=int32(*_u8(a,uint32(ai+uL)))
*_u8(a,uint32(ah+uL))=uint8(Jx)
uM=3
Jy=int32(*_u8(a,uint32(ai+uM)))
*_u8(a,uint32(ah+uM))=uint8(Jy)
uN=4
Jz=int32(*_u8(a,uint32(ai+uN)))
*_u8(a,uint32(ah+uN))=uint8(Jz)
uO=5
JA=int32(*_u8(a,uint32(ai+uO)))
*_u8(a,uint32(ah+uO))=uint8(JA)
uP=6
JB=int32(*_u8(a,uint32(ai+uP)))
*_u8(a,uint32(ah+uP))=uint8(JB)
uQ=7
uR=ai+uQ
JC=int32(*_u8(a,uint32(uR)))
*_u8(a,uint32(ah+uQ))=uint8(JC)
uS=8
if uR!=c{ah=ah+uS
ai=ai+uS
goto e4
}
p:JD= *_i32(a,uint32(k)+12)
*_i32(a,uint32(k)+12)=JD+bi
l6= *_i32(a,uint32(k)+4)
if uint32(bi)<65536{di=l6
goto aW
}
*_i32(a,uint32(k)+36)=1
JE= *_i32(a,uint32(k))
*_i32(a,uint32(k)+40)=(l6-JE)>>3
di=l6
aW:xr=lW+4
xs=1
*_i32(a,uint32(di))=xs
*_u16(a,uint32(di)+4)=uint16(bi)
mK=lW+xs
if uint32(mK)<=65535{mM=mK
i7=di
mN=xr
i8=iD
mO=fT
i9=bg
goto aX
}
xt=mK
mL=di
xu=xr
xv=iD
xw=fT
xx=bg
e5: *_i32(a,uint32(k)+36)=2
KK= *_i32(a,uint32(k))
*_i32(a,uint32(k)+40)=(mL-KK)>>3
mM=xt
i7=mL
mN=xu
i8=xv
mO=xw
i9=xx
aX: *_u16(a,uint32(i7)+6)=uint16(mM)
xy=i7+8
*_i32(a,uint32(k)+4)=xy
dj=mN+mO
if uint32(lO)<uint32(dj){goto e6
}
dk=2
mP=cE+dk
G6= *_i64(a,uint32(ag+mP))
G7= -3523014627327384477
*_i32(a,uint32(fO+base.I32_wrap_i64(int64(uint64(G6*G7)>>(uint(hM)%64)))<<(uint(dk)%32)))=mP
xz=dj-dk
PG= *_i64(a,uint32(xz))
*_i32(a,uint32(fO+base.I32_wrap_i64(int64(uint64(PG*G7)>>(uint(hM)%64)))<<(uint(dk)%32)))=xz-ag
G8= -3523014627193167104
*_i32(a,uint32(iH+base.I32_wrap_i64(int64(uint64(G6*G8)>>(uint(ks)%64)))<<(uint(dk)%32)))=mP
xA=dj-1
PH= *_i64(a,uint32(xA))
*_i32(a,uint32(iH+base.I32_wrap_i64(int64(uint64(PH*G8)>>(uint(ks)%64)))<<(uint(dk)%32)))=xA-ag
mQ=xy
mR=dj
mS=i8
mT=i9
xB=mQ
T=mR
gj=mS
ja=mT
e7:mU=T-ag
gk=mU-gj
if 4294967292<uint32(gk-N){goto aY
}
KL=base.B2i32(uint32(gk)<uint32(N))
if uint32(gk)<uint32(N){goto e8
}
xC=ag
e9:mV=xC+gk
KM= *_i32(a,uint32(mV))
KN= *_i32(a,uint32(T))
if KM!=KN{goto aY
}
xD=4
aO=T+xD
gl=mV+xD
if uint32(gk)<uint32(N){goto fa
}
mW=p
fb:xE=aO+(mW-gl)
if uint32(xE)<uint32(p){goto fc
}
jb=p
fd:xF=jb-3
if uint32(aO)<uint32(xF){goto fe
}
gm=gl
dm=aO
ff:if uint32(jb-1)<=uint32(dm){mX=gm
dn=dm
goto aZ
}
KO=int32(*_u16(a,uint32(gm)))
KP=int32(*_u16(a,uint32(dm)))
if KO!=KP{mX=gm
dn=dm
goto aZ
}
xN=2
mX=gm+xN
dn=dm+xN
aZ:if uint32(dn)<uint32(jb){goto fg
}
xO=dn
fh:bq=xO-aO
a0:if mW==bq+gl{goto fi
}
m0=bq
fj:if uint32(T)<=uint32(az){goto fk
}
dr=xB
fl:x2=1
*_i32(a,uint32(dr))=x2
KX=0
*_u16(a,uint32(dr)+4)=uint16(KX)
x3=m0+x2
if 65536<=uint32(x3){goto fm
}
fn:G9= *_i64(a,uint32(T))
x4=2
*_i32(a,uint32(iH+base.I32_wrap_i64(int64(uint64(G9*-3523014627193167104)>>(uint(ks)%64)))<<(uint(x4)%32)))=mU
*_u16(a,uint32(dr)+6)=uint16(x3)
x5=dr+8
*_i32(a,uint32(k)+4)=x5
*_i32(a,uint32(fO+base.I32_wrap_i64(int64(uint64(G9*-3523014627327384477)>>(uint(hM)%64)))<<(uint(x4)%32)))=mU
jd=T+m0+4
if uint32(jd)<=uint32(lO){mQ=x5
mR=jd
mS=ja
mT=gj
xB=mQ
T=mR
gj=mS
ja=mT
goto e7
}
gp=jd
gq=ja
gr=jd
gs=gj
q:if uint32(gr)<uint32(lO){g=gp
iD=gq
c=gr
bg=gs
goto eM
}
aC=Jg
aZ=gp
a0=gq
a1=p
a2=gs
goto e
cK:po=0
fo:pp=po- -64
if uint32(pp)<uint32(int32(4)<<(uint(S)%32)){po=pp
goto fo
}
goto cL
a:bd=s-f
be= *_i32(a,uint32(j)+12)
if uint32(s)<=uint32(ay){goto fp
}
if uint32(f)<=uint32(ay){goto fq
}
lp=be
cr=f
fr:if uint32(s)<=uint32(cr){goto r
}
sO=(s-cr)&7
if sO==0{goto fs
}
lq=lp
lr=cr
sP=sO
ft:IL=int32(*_u8(a,uint32(lr)))
*_u8(a,uint32(lq))=uint8(IL)
ls=1
sQ=lq+ls
sR=lr+ls
sS=sP-ls
if sS!=0{lq=sQ
lr=sR
sP=sS
goto ft
}
sT=sQ
sU=sR
fu:if 4294967288<uint32(cr-s){goto r
}
ae=sT
af=sU
fv:IM=int32(*_u8(a,uint32(af)))
*_u8(a,uint32(ae))=uint8(IM)
sV=1
IN=int32(*_u8(a,uint32(af+sV)))
*_u8(a,uint32(ae+sV))=uint8(IN)
sW=2
IO=int32(*_u8(a,uint32(af+sW)))
*_u8(a,uint32(ae+sW))=uint8(IO)
sX=3
IP=int32(*_u8(a,uint32(af+sX)))
*_u8(a,uint32(ae+sX))=uint8(IP)
sY=4
IQ=int32(*_u8(a,uint32(af+sY)))
*_u8(a,uint32(ae+sY))=uint8(IQ)
sZ=5
IR=int32(*_u8(a,uint32(af+sZ)))
*_u8(a,uint32(ae+sZ))=uint8(IR)
s0=6
IS=int32(*_u8(a,uint32(af+s0)))
*_u8(a,uint32(ae+s0))=uint8(IS)
s1=7
IT=int32(*_u8(a,uint32(af+s1)))
*_u8(a,uint32(ae+s1))=uint8(IT)
s2=8
s3=af+s2
if s3!=s{ae=ae+s2
af=s3
goto fv
}
r:IU= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=IU+bd
lt= *_i32(a,uint32(j)+4)
if uint32(bd)<65536{cs=lt
goto a1
}
*_i32(a,uint32(j)+36)=1
IV= *_i32(a,uint32(j))
*_i32(a,uint32(j)+40)=(lt-IV)>>3
cs=lt
a1: *_i32(a,uint32(cs))=y+3
*_u16(a,uint32(cs)+4)=uint16(bd)
lu=x-3
if uint32(lu)<65536{lx=lu
iw=cs
ly=x
ix=a5
lz=s
iy=y
goto aw
}
s6=lu
lw=cs
s7=x
s8=a5
s9=s
ta=y
goto c6
s:it=b-kS
ln=lm+8
if uint32(b)<=uint32(f){goto fw
}
if uint32(fb)<=uint32(L){goto fx
}
fC=b-1
lo=ln
iu=fb+pu
fy:IJ=int32(*_u8(a,uint32(fC)))
IK=int32(*_u8(a,uint32(iu)))
if IJ!=IK{goto fz
}
sB=1
sC=fC-sB
sD=lo+sB
if uint32(f)<uint32(fC){goto fA
}
fB:x=sD
s=sC+1
y=it
goto a
f:fK=f
fL=h0
fM=b+(b-f)>>8+1
fN=a5
goto k
t:ir=b7-k2
lk=lj+8
if uint32(b7)<=uint32(f){x=lk
s=b7
y=ir
goto a
}
if uint32(fp)<=uint32(L){x=lk
s=b7
y=ir
goto a
}
is=fp+pu
ll=lk
fB=b
fC:IH=int32(*_u8(a,uint32(fB)))
II=int32(*_u8(a,uint32(is)))
if IH!=II{goto fD
}
sy=1
sz=fB-sy
sA=ll+sy
if uint32(f)<uint32(fB){goto fE
}
fF:x=sA
s=sz+1
y=ir
goto a
u:ip=b-ad
lh=lg+4
if uint32(b)<=uint32(f){goto fG
}
if uint32(ad)<=uint32(w){goto fH
}
su=1
fA=b-su
li=lh
iq=ad-su
fI:IF=int32(*_u8(a,uint32(fA)))
IG=int32(*_u8(a,uint32(iq)))
if IF!=IG{goto fJ
}
sv=1
sw=fA-sv
sx=li+sv
if uint32(f)<uint32(fA){goto fK
}
fL:x=sx
s=sw+1
y=ip
goto a
fM:lg=int32(uint32(base.I32_ctz(sk^sl))>>3)
goto u
fN:lj=int32(uint32(base.I32_ctz(rg^rh))>>3)
goto t
fO:lm=int32(uint32(base.I32_ctz(qy^qz))>>3)
goto s
a2:ID= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=ID+a7
IE= *_i32(a,uint32(j)+4)
ct=IE
goto av
as:if uint32(fb)<uint32(L){goto a3
}
kS=fb+aa
OM= *_i64(a,uint32(kS))
if OM!=kq{goto a3
}
qw=8
qx=kS+qw
ia=b+qw
if uint32(bO)<=uint32(ia){goto fP
}
qy= *_i32(a,uint32(qx))
qz= *_i32(a,uint32(ia))
if qy!=qz{goto fO
}
fj=0
fQ:qA=fj+(fb+pv)
qB=fj+(b+12)
if uint32(bO)<=uint32(qB){goto fR
}
qC=fj+4
qD= *_i32(a,uint32(qA))
qE= *_i32(a,uint32(qB))
if qD==qE{fj=qC
goto fQ
}
lm=int32(uint32(base.I32_ctz(qE^qD))>>3)+qC
goto s
cO:h6=h2+(bQ-h3)
goto cP
cQ:kI=aF
goto cR
fS:a6=int32(uint32(base.I32_ctz(pK^pL))>>3)
goto au
cS:h7=pI
goto cT
cU:pK= *_i32(a,uint32(fc))
pL= *_i32(a,uint32(aG))
if pK!=pL{goto fS
}
bR=0
fT:pM=bR+(b+9)
if uint32(pJ)<=uint32(pM){goto fU
}
pN=bR+4
pO= *_i32(a,uint32(bR+(h6+8)))
pP= *_i32(a,uint32(pM))
if pO==pP{bR=pN
goto fT
}
a6=int32(uint32(base.I32_ctz(pP^pO))>>3)+pN
goto au
fU:pQ=4
fd=fc+bR+pQ
bS=aG+bR+pQ
goto cV
cW:HC=int32(*_u8(a,uint32(kJ)))
HD=int32(*_u8(a,uint32(bT)))
pS=bT+base.B2i32(HC==HD)
goto cX
cY:h8=aG+a6
pT=o-3
if uint32(pT)<=uint32(h8){goto fV
}
pU= *_i32(a,uint32(w))
pV= *_i32(a,uint32(h8))
if pU!=pV{goto fW
}
pW=4
pX=aG+a6
bU=0
fX:pY=pX+pW+bU
if uint32(pT)<=uint32(pY){goto fY
}
pZ=bU+4
p0= *_i32(a,uint32(bU+(w+pW)))
p1= *_i32(a,uint32(pY))
if p0==p1{bU=pZ
goto fX
}
kL=int32(uint32(base.I32_ctz(p0^p1))>>3)+pZ
a4:kM=kL+a6
goto cZ
fW:kL=int32(uint32(base.I32_ctz(pU^pV))>>3)
goto a4
v:if uint32(bW)<uint32(o){goto fZ
}
p4=bW
f0:kL=p4-h8
goto a4
a5:if uint32(o-1)<=uint32(bV){kK=fe
bW=bV
goto v
}
HE=int32(*_u16(a,uint32(fe)))
HF=int32(*_u16(a,uint32(bV)))
if HE!=HF{kK=fe
bW=bV
goto v
}
p3=2
kK=fe+p3
bW=bV+p3
goto v
fV:fe=w
bV=h8
goto a5
fY:p2=4
fe=w+bU+p2
bV=pX+bU+p2
goto a5
fZ:HG=int32(*_u8(a,uint32(kK)))
HH=int32(*_u8(a,uint32(bW)))
p4=bW+base.B2i32(HG==HH)
goto f0
c0:Oy= *_i64(a,uint32(f))
Oz= *_i64(a,uint32(f)+8)
*_i64(a,uint32(a8)+8)=Oz
*_i64(a,uint32(a8))=Oy
if uint32(a7)<17{goto a2
}
OA= *_i64(a,uint32(f)+16)
h9= *_i32(a,uint32(j)+12)
OB= *_i64(a,uint32(f)+24)
*_i64(a,uint32(h9)+24)=OB
*_i64(a,uint32(h9)+16)=OA
if uint32(a7)<33{goto a2
}
fg=f+48
bX=h9+32
f1:p5=16
p6=fg-p5
OC= *_i64(a,uint32(p6))
OD= *_i64(a,uint32(p6)+8)
*_i64(a,uint32(bX)+8)=OD
*_i64(a,uint32(bX))=OC
OE= *_i64(a,uint32(fg))
OF= *_i64(a,uint32(fg)+8)
*_i64(a,uint32(bX+24))=OF
*_i64(a,uint32(bX+p5))=OE
p7=32
p8=bX+p7
if uint32(p8)<uint32(h9+a7){fg=fg+p7
bX=p8
goto f1
}
goto j
c1:OG= *_i64(a,uint32(f))
OH= *_i64(a,uint32(f)+8)
*_i64(a,uint32(a8)+8)=OH
*_i64(a,uint32(a8))=OG
p9=ay-f
qa=a8+p9
if 17<=uint32(p9){goto f2
}
f3:kN=qa
fi=ay
goto c2
f2:bY=a8+16
fh=f+32
f4:qb=16
qc=fh-qb
OI= *_i64(a,uint32(qc))
OJ= *_i64(a,uint32(qc)+8)
*_i64(a,uint32(bY)+8)=OJ
*_i64(a,uint32(bY))=OI
OK= *_i64(a,uint32(fh))
OL= *_i64(a,uint32(fh)+8)
*_i64(a,uint32(bY+24))=OL
*_i64(a,uint32(bY+qb))=OK
qd=32
qe=bY+qd
if uint32(qe)<uint32(qa){bY=qe
fh=fh+qd
goto f4
}
goto f3
c3:kO=kN
kP=fi
qh=qg
f5:HI=int32(*_u8(a,uint32(kP)))
*_u8(a,uint32(kO))=uint8(HI)
kQ=1
qi=kO+kQ
qj=kP+kQ
qk=qh-kQ
if qk!=0{kO=qi
kP=qj
qh=qk
goto f5
}
ql=qi
qm=qj
goto c4
a3:if(pF^pC)&255!=0{goto w
}
ib=int32(uint32(pF)>>8)
if uint32(ib)<=uint32(kE){goto w
}
kU=ib+h2
ON= *_i64(a,uint32(kU))
if ON!=kq{goto w
}
qH=8
aH=b+qH
fl=kU+qH
qI=aH+(aF-fl)
if uint32(qI)<uint32(o){goto f6
}
ic=o
f7:qJ=ic-3
if uint32(aH)<uint32(qJ){goto f8
}
fm=fl
b2=aH
f9:if uint32(ic-1)<=uint32(b2){kV=fm
b3=b2
goto a6
}
HX=int32(*_u16(a,uint32(fm)))
HY=int32(*_u16(a,uint32(b2)))
if HX!=HY{kV=fm
b3=b2
goto a6
}
qR=2
kV=fm+qR
b3=b2+qR
a6:if uint32(b3)<uint32(ic){goto ga
}
qS=b3
gb:a9=qS-aH
a7:if aF==a9+fl{goto gc
}
q5=a9
gd:q6=q5+8
kY=bP-(ib+h3)
if uint32(b)<=uint32(f){goto ge
}
fo=b-1
kZ=q6
ie=ib+px
gf:H5=int32(*_u8(a,uint32(fo)))
H6=int32(*_u8(a,uint32(ie)))
if H5!=H6{goto gg
}
q7=1
q8=fo-q7
q9=kZ+q7
if uint32(f)<uint32(fo){goto gh
}
gi:x=q9
s=q8+1
y=kY
goto a
x:if uint32(b0)<uint32(o){goto gj
}
qG=b0
gk:lm=qG-ia
goto s
a8:if uint32(kF)<=uint32(bZ){b0=bZ
kT=fk
goto x
}
HT=int32(*_u16(a,uint32(fk)))
HU=int32(*_u16(a,uint32(bZ)))
if HT!=HU{b0=bZ
kT=fk
goto x
}
qF=2
b0=bZ+qF
kT=fk+qF
goto x
fP:fk=qx
bZ=ia
goto a8
fR:fk=qA
bZ=fj+b+12
goto a8
gj:HV=int32(*_u8(a,uint32(kT)))
HW=int32(*_u8(a,uint32(b0)))
qG=b0+base.B2i32(HV==HW)
goto gk
gl:x=le
s=fy+1
y=in
goto a
gm:x=k9
s=fv+1
y=k8
goto a
gg:x=kZ
s=fo+1
y=kY
goto a
w:if uint32(L)<uint32(kG){goto gn
}
if(pH^pG)&255!=0{goto f
}
k0=int32(uint32(pH)>>8)
if uint32(k0)<=uint32(kE){goto f
}
rb=k0+h2
H9= *_i32(a,uint32(rb))
Ia= *_i32(a,uint32(b))
if H9!=Ia{goto f
}
k1=k0+h3
ad=rb
gp:kr= *_i64(a,uint32(b)+1)
G0=kr* -3523014627327384477
rc=fa+base.I32_wrap_i64(int64(uint64(G0)>>(uint(hL)%64)))<<2
fp= *_i32(a,uint32(rc))
rd=base.I32_wrap_i64(int64(uint64(G0)>>(uint(GY)%64)))
re= *_i32(a,uint32(pw+int32(uint32(rd)>>6)&67108860))
*_i32(a,uint32(rc))=kH
b7=b+1
if uint32(fp)<uint32(L){goto a9
}
k2=fp+aa
OO= *_i64(a,uint32(k2))
if OO!=kr{goto a9
}
rf=k2+8
ig=b+9
if uint32(bO)<=uint32(ig){goto gq
}
rg= *_i32(a,uint32(rf))
rh= *_i32(a,uint32(ig))
if rg!=rh{goto fN
}
fq=0
gr:ri=fq+(fp+pv)
rj=fq+(b+13)
if uint32(bO)<=uint32(rj){goto gs
}
rk=fq+4
rl= *_i32(a,uint32(ri))
rm= *_i32(a,uint32(rj))
if rl==rm{fq=rk
goto gr
}
lj=int32(uint32(base.I32_ctz(rl^rm))>>3)+rk
goto t
gt:a9=int32(uint32(base.I32_ctz(qK^qL))>>3)
goto a7
f6:ic=qI
goto f7
f8:qK= *_i32(a,uint32(fl))
qL= *_i32(a,uint32(aH))
if qK!=qL{goto gt
}
GM=12
b1=0
gu:qM=b1+(b+GM)
if uint32(qJ)<=uint32(qM){goto gv
}
qN=b1+4
qO= *_i32(a,uint32(b1+(kU+GM)))
qP= *_i32(a,uint32(qM))
if qO==qP{b1=qN
goto gu
}
a9=int32(uint32(base.I32_ctz(qP^qO))>>3)+qN
goto a7
gv:qQ=4
fm=fl+b1+qQ
b2=aH+b1+qQ
goto f9
ga:HZ=int32(*_u8(a,uint32(kV)))
H0=int32(*_u8(a,uint32(b3)))
qS=b3+base.B2i32(HZ==H0)
goto gb
gc:id=aH+a9
qT=o-3
if uint32(qT)<=uint32(id){goto gw
}
qU= *_i32(a,uint32(w))
qV= *_i32(a,uint32(id))
if qU!=qV{goto gx
}
qW=4
qX=aH+a9
b4=0
gy:qY=qX+qW+b4
if uint32(qT)<=uint32(qY){goto gz
}
qZ=b4+4
q0= *_i32(a,uint32(b4+(w+qW)))
q1= *_i32(a,uint32(qY))
if q0==q1{b4=qZ
goto gy
}
kX=int32(uint32(base.I32_ctz(q0^q1))>>3)+qZ
ba:q5=kX+a9
goto gd
gx:kX=int32(uint32(base.I32_ctz(qU^qV))>>3)
goto ba
y:if uint32(b6)<uint32(o){goto gA
}
q4=b6
gB:kX=q4-id
goto ba
bb:if uint32(o-1)<=uint32(b5){kW=fn
b6=b5
goto y
}
H1=int32(*_u16(a,uint32(fn)))
H2=int32(*_u16(a,uint32(b5)))
if H1!=H2{kW=fn
b6=b5
goto y
}
q3=2
kW=fn+q3
b6=b5+q3
goto y
gw:fn=w
b5=id
goto bb
gz:q2=4
fn=w+b4+q2
b5=qX+b4+q2
goto bb
gA:H3=int32(*_u8(a,uint32(kW)))
H4=int32(*_u8(a,uint32(b6)))
q4=b6+base.B2i32(H3==H4)
goto gB
ge:x=q6
s=b
y=kY
goto a
gh:if uint32(h4)<uint32(ie){fo=q8
kZ=q9
ie=ie-1
goto gf
}
goto gi
gn:ra=kG+aa
H7= *_i32(a,uint32(ra))
H8= *_i32(a,uint32(b))
if H7==H8{k1=kG
ad=ra
goto gp
}
goto f
a9:if(re^rd)&255!=0{goto z
}
ih=int32(uint32(re)>>8)
if uint32(ih)<=uint32(kE){goto z
}
k4=ih+h2
OP= *_i64(a,uint32(k4))
if OP!=kr{goto z
}
aI=b+9
fs=k4+8
rp=aI+(aF-fs)
if uint32(rp)<uint32(o){goto gC
}
ii=o
gD:rq=ii-3
if uint32(aI)<uint32(rq){goto gE
}
ft=fs
cb=aI
gF:if uint32(ii-1)<=uint32(cb){k5=ft
cc=cb
goto bc
}
If=int32(*_u16(a,uint32(ft)))
Ig=int32(*_u16(a,uint32(cb)))
if If!=Ig{k5=ft
cc=cb
goto bc
}
ry=2
k5=ft+ry
cc=cb+ry
bc:if uint32(cc)<uint32(ii){goto gG
}
rz=cc
gH:ba=rz-aI
bd:if aF==ba+fs{goto gI
}
rM=ba
gJ:rN=rM+8
k8=kH-(ih+h3)
if uint32(b7)<=uint32(f){x=rN
s=b7
y=k8
goto a
}
ik=ih+px
k9=rN
fv=b
gK:In=int32(*_u8(a,uint32(fv)))
Io=int32(*_u8(a,uint32(ik)))
if In!=Io{goto gm
}
rO=1
rP=fv-rO
rQ=k9+rO
if uint32(f)<uint32(fv){goto gL
}
gM:x=rQ
s=rP+1
y=k8
goto a
A:if uint32(b9)<uint32(o){goto gN
}
ro=b9
gO:lj=ro-ig
goto t
be:if uint32(kF)<=uint32(b8){b9=b8
k3=fr
goto A
}
Ib=int32(*_u16(a,uint32(fr)))
Ic=int32(*_u16(a,uint32(b8)))
if Ib!=Ic{b9=b8
k3=fr
goto A
}
rn=2
b9=b8+rn
k3=fr+rn
goto A
gq:fr=rf
b8=ig
goto be
gs:fr=ri
b8=fq+b+13
goto be
gN:Id=int32(*_u8(a,uint32(k3)))
Ie=int32(*_u8(a,uint32(b9)))
ro=b9+base.B2i32(Id==Ie)
goto gO
z:rR=4
bb=ad+rR
W=b+rR
if uint32(k1)<uint32(L){goto gP
}
if uint32(bO)<=uint32(W){goto gQ
}
sk= *_i32(a,uint32(bb))
sl=base.I32_wrap_i64(int64(uint64(kr)>>24))
if sk!=sl{goto fM
}
sm=8
cm=0
gR:sn=cm+(b+sm)
if uint32(bO)<=uint32(sn){goto gS
}
so=cm+4
sp= *_i32(a,uint32(cm+(ad+sm)))
sq= *_i32(a,uint32(sn))
if sp==sq{cm=so
goto gR
}
lg=int32(uint32(base.I32_ctz(sp^sq))>>3)+so
goto u
gT:ba=int32(uint32(base.I32_ctz(rr^rs))>>3)
goto bd
gC:ii=rp
goto gD
gE:rr= *_i32(a,uint32(fs))
rs= *_i32(a,uint32(aI))
if rr!=rs{goto gT
}
ca=0
gU:rt=ca+(b+13)
if uint32(rq)<=uint32(rt){goto gV
}
ru=ca+4
rv= *_i32(a,uint32(ca+(k4+12)))
rw= *_i32(a,uint32(rt))
if rv==rw{ca=ru
goto gU
}
ba=int32(uint32(base.I32_ctz(rw^rv))>>3)+ru
goto bd
gV:rx=4
ft=fs+ca+rx
cb=aI+ca+rx
goto gF
gG:Ih=int32(*_u8(a,uint32(k5)))
Ii=int32(*_u8(a,uint32(cc)))
rz=cc+base.B2i32(Ih==Ii)
goto gH
gI:ij=aI+ba
rA=o-3
if uint32(rA)<=uint32(ij){goto gW
}
rB= *_i32(a,uint32(w))
rC= *_i32(a,uint32(ij))
if rB!=rC{goto gX
}
rD=4
rE=aI+ba
cd=0
gY:rF=rE+rD+cd
if uint32(rA)<=uint32(rF){goto gZ
}
rG=cd+4
rH= *_i32(a,uint32(cd+(w+rD)))
rI= *_i32(a,uint32(rF))
if rH==rI{cd=rG
goto gY
}
k7=int32(uint32(base.I32_ctz(rH^rI))>>3)+rG
bf:rM=k7+ba
goto gJ
gX:k7=int32(uint32(base.I32_ctz(rB^rC))>>3)
goto bf
B:if uint32(cf)<uint32(o){goto g0
}
rL=cf
g1:k7=rL-ij
goto bf
bg:if uint32(o-1)<=uint32(ce){k6=fu
cf=ce
goto B
}
Ij=int32(*_u16(a,uint32(fu)))
Ik=int32(*_u16(a,uint32(ce)))
if Ij!=Ik{k6=fu
cf=ce
goto B
}
rK=2
k6=fu+rK
cf=ce+rK
goto B
gW:fu=w
ce=ij
goto bg
gZ:rJ=4
fu=w+cd+rJ
ce=rE+cd+rJ
goto bg
g0:Il=int32(*_u8(a,uint32(k6)))
Im=int32(*_u8(a,uint32(cf)))
rL=cf+base.B2i32(Il==Im)
goto g1
gL:if uint32(h4)<uint32(ik){ik=ik-1
k9=rQ
fv=rP
goto gK
}
goto gM
gP:rS=W+(aF-bb)
if uint32(rS)<uint32(o){goto g2
}
il=o
g3:rT=il-3
if uint32(W)<uint32(rT){goto g4
}
fw=bb
ch=W
g5:if uint32(il-1)<=uint32(ch){la=fw
ci=ch
goto bh
}
Ip=int32(*_u16(a,uint32(fw)))
Iq=int32(*_u16(a,uint32(ch)))
if Ip!=Iq{la=fw
ci=ch
goto bh
}
r1=2
la=fw+r1
ci=ch+r1
bh:if uint32(ci)<uint32(il){goto g6
}
r2=ci
g7:bc=r2-W
bi:if aF==bc+bb{goto g8
}
sf=bc
g9:ld=sf+4
in=bP-k1
if uint32(b)<=uint32(f){goto ha
}
if uint32(ad)<=uint32(h4){goto hb
}
sg=1
fy=b-sg
le=ld
io=ad-sg
hc:Ix=int32(*_u8(a,uint32(fy)))
Iy=int32(*_u8(a,uint32(io)))
if Ix!=Iy{goto gl
}
sh=1
si=fy-sh
sj=le+sh
if uint32(f)<uint32(fy){goto hd
}
he:x=sj
s=si+1
y=in
goto a
hf:bc=int32(uint32(base.I32_ctz(rU^rV))>>3)
goto bi
g2:il=rS
goto g3
g4:rU= *_i32(a,uint32(bb))
rV= *_i32(a,uint32(W))
if rU!=rV{goto hf
}
GN=8
cg=0
hg:rW=cg+(b+GN)
if uint32(rT)<=uint32(rW){goto hh
}
rX=cg+4
rY= *_i32(a,uint32(cg+(ad+GN)))
rZ= *_i32(a,uint32(rW))
if rY==rZ{cg=rX
goto hg
}
bc=int32(uint32(base.I32_ctz(rZ^rY))>>3)+rX
goto bi
hh:r0=4
fw=bb+cg+r0
ch=W+cg+r0
goto g5
g6:Ir=int32(*_u8(a,uint32(la)))
Is=int32(*_u8(a,uint32(ci)))
r2=ci+base.B2i32(Ir==Is)
goto g7
g8:im=W+bc
r3=o-3
if uint32(r3)<=uint32(im){goto hi
}
r4= *_i32(a,uint32(w))
r5= *_i32(a,uint32(im))
if r4!=r5{goto hj
}
r6=4
r7=W+bc
cj=0
hk:r8=r7+r6+cj
if uint32(r3)<=uint32(r8){goto hl
}
r9=cj+4
sa= *_i32(a,uint32(cj+(w+r6)))
sb= *_i32(a,uint32(r8))
if sa==sb{cj=r9
goto hk
}
lc=int32(uint32(base.I32_ctz(sa^sb))>>3)+r9
bj:sf=lc+bc
goto g9
hj:lc=int32(uint32(base.I32_ctz(r4^r5))>>3)
goto bj
C:if uint32(cl)<uint32(o){goto hm
}
se=cl
hn:lc=se-im
goto bj
bk:if uint32(o-1)<=uint32(ck){lb=fx
cl=ck
goto C
}
It=int32(*_u16(a,uint32(fx)))
Iu=int32(*_u16(a,uint32(ck)))
if It!=Iu{lb=fx
cl=ck
goto C
}
sd=2
lb=fx+sd
cl=ck+sd
goto C
hi:fx=w
ck=im
goto bk
hl:sc=4
fx=w+cj+sc
ck=r7+cj+sc
goto bk
hm:Iv=int32(*_u8(a,uint32(lb)))
Iw=int32(*_u8(a,uint32(cl)))
se=cl+base.B2i32(Iv==Iw)
goto hn
ha:x=ld
s=b
y=in
goto a
hb:x=ld
s=b
y=in
goto a
hd:if uint32(h4)<uint32(io){fy=si
le=sj
io=io-1
goto hc
}
goto he
bl:if uint32(kF)<=uint32(cn){lf=fz
co=cn
goto bm
}
Iz=int32(*_u16(a,uint32(fz)))
IA=int32(*_u16(a,uint32(cn)))
if Iz!=IA{lf=fz
co=cn
goto bm
}
ss=2
lf=fz+ss
co=cn+ss
bm:if uint32(co)<uint32(o){goto ho
}
st=co
hp:lg=st-W
goto u
gQ:fz=bb
cn=W
goto bl
gS:sr=8
fz=cm+ad+sr
cn=cm+b+sr
goto bl
ho:IB=int32(*_u8(a,uint32(lf)))
IC=int32(*_u8(a,uint32(co)))
st=co+base.B2i32(IB==IC)
goto hp
fG:x=lh
s=b
y=ip
goto a
fH:x=lh
s=b
y=ip
goto a
fJ:x=li
s=fA+1
y=ip
goto a
fK:if uint32(w)<uint32(iq){fA=sw
li=sx
iq=iq-1
goto fI
}
goto fL
fD:x=ll
s=fB+1
y=ir
goto a
fE:if uint32(w)<uint32(is){is=is-1
ll=sA
fB=sz
goto fC
}
goto fF
fw:x=ln
s=b
y=it
goto a
fx:x=ln
s=b
y=it
goto a
fz:x=lo
s=fC+1
y=it
goto a
fA:if uint32(w)<uint32(iu){fC=sC
lo=sD
iu=iu-1
goto fy
}
goto fB
bn:IW= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=IW+bd
IX= *_i32(a,uint32(j)+4)
cs=IX
goto a1
fp:OQ= *_i64(a,uint32(f))
OR= *_i64(a,uint32(f)+8)
*_i64(a,uint32(be)+8)=OR
*_i64(a,uint32(be))=OQ
if uint32(bd)<17{goto bn
}
OS= *_i64(a,uint32(f)+16)
iv= *_i32(a,uint32(j)+12)
OT= *_i64(a,uint32(f)+24)
*_i64(a,uint32(iv)+24)=OT
*_i64(a,uint32(iv)+16)=OS
if uint32(bd)<33{goto bn
}
fD=f+48
cp=iv+32
hq:sE=16
sF=fD-sE
OU= *_i64(a,uint32(sF))
OV= *_i64(a,uint32(sF)+8)
*_i64(a,uint32(cp)+8)=OV
*_i64(a,uint32(cp))=OU
OW= *_i64(a,uint32(fD))
OX= *_i64(a,uint32(fD)+8)
*_i64(a,uint32(cp+24))=OX
*_i64(a,uint32(cp+sE))=OW
sG=32
sH=cp+sG
if uint32(sH)<uint32(iv+bd){fD=fD+sG
cp=sH
goto hq
}
goto r
fq:OY= *_i64(a,uint32(f))
OZ= *_i64(a,uint32(f)+8)
*_i64(a,uint32(be)+8)=OZ
*_i64(a,uint32(be))=OY
sI=ay-f
sJ=be+sI
if 17<=uint32(sI){goto hr
}
hs:lp=sJ
cr=ay
goto fr
hr:cq=be+16
fE=f+32
ht:sK=16
sL=fE-sK
O0= *_i64(a,uint32(sL))
O1= *_i64(a,uint32(sL)+8)
*_i64(a,uint32(cq)+8)=O1
*_i64(a,uint32(cq))=O0
O2= *_i64(a,uint32(fE))
O3= *_i64(a,uint32(fE)+8)
*_i64(a,uint32(cq+24))=O3
*_i64(a,uint32(cq+sK))=O2
sM=32
sN=cq+sM
if uint32(sN)<uint32(sJ){cq=sN
fE=fE+sM
goto ht
}
goto hs
fs:sT=lp
sU=cr
goto fu
c7:fK=cu
fL=ix
fM=cu
fN=iy
goto k
hu:fK=Q
fL=fF
fM=Q
fN=iz
goto k
ax:goto hu
c9:th=Hu
goto da
db:lH=aF
goto dc
hv:bf=int32(uint32(base.I32_ctz(tl^tm))>>3)
goto az
dd:iA=tj
goto de
df:tl= *_i32(a,uint32(fH))
tm= *_i32(a,uint32(aJ))
if tl!=tm{goto hv
}
GO=8
cw=0
hw:tn=cw+(Q+GO)
if uint32(tk)<=uint32(tn){goto hx
}
to=cw+4
tp= *_i32(a,uint32(cw+(lG+GO)))
tq= *_i32(a,uint32(tn))
if tp==tq{cw=to
goto hw
}
bf=int32(uint32(base.I32_ctz(tq^tp))>>3)+to
goto az
hx:tr=4
fI=fH+cw+tr
cx=aJ+cw+tr
goto dg
dh:I6=int32(*_u8(a,uint32(lI)))
I7=int32(*_u8(a,uint32(cy)))
tt=cy+base.B2i32(I6==I7)
goto di
dj:iB=aJ+bf
tu=o-3
if uint32(tu)<=uint32(iB){goto hy
}
tv= *_i32(a,uint32(w))
tw= *_i32(a,uint32(iB))
if tv!=tw{goto hz
}
tx=4
ty=aJ+bf
cz=0
hA:tz=ty+tx+cz
if uint32(tu)<=uint32(tz){goto hB
}
tA=cz+4
tB= *_i32(a,uint32(cz+(w+tx)))
tC= *_i32(a,uint32(tz))
if tB==tC{cz=tA
goto hA
}
lK=int32(uint32(base.I32_ctz(tB^tC))>>3)+tA
bo:lL=lK+bf
goto dk
hz:lK=int32(uint32(base.I32_ctz(tv^tw))>>3)
goto bo
D:if uint32(cB)<uint32(o){goto hC
}
tF=cB
hD:lK=tF-iB
goto bo
bp:if uint32(o-1)<=uint32(cA){lJ=fJ
cB=cA
goto D
}
I8=int32(*_u16(a,uint32(fJ)))
I9=int32(*_u16(a,uint32(cA)))
if I8!=I9{lJ=fJ
cB=cA
goto D
}
tE=2
lJ=fJ+tE
cB=cA+tE
goto D
hy:fJ=w
cA=iB
goto bp
hB:tD=4
fJ=w+cz+tD
cA=ty+cz+tD
goto bp
hC:Ja=int32(*_u8(a,uint32(lJ)))
Jb=int32(*_u8(a,uint32(cB)))
tF=cB+base.B2i32(Ja==Jb)
goto hD
dl:O6= *_i64(a,uint32(Q))
tG= *_i32(a,uint32(j)+12)
O7= *_i64(a,uint32(Q)+8)
*_i64(a,uint32(tG)+8)=O7
*_i64(a,uint32(tG))=O6
Jc= *_i32(a,uint32(j)+4)
cC=Jc
goto dm
dn: *_i32(a,uint32(j)+36)=2
Je= *_i32(a,uint32(j))
*_i32(a,uint32(j)+40)=(cC-Je)>>3
goto do
eJ:tL=0
hE:tM=tL- -64
if uint32(tM)<uint32(int32(4)<<(uint(S)%32)){tL=tM
goto hE
}
goto eK
b:bo=t-g
bp= *_i32(a,uint32(k)+12)
if uint32(t)<=uint32(az){goto hF
}
if uint32(g)<=uint32(az){goto hG
}
mE=bp
dg=g
hH:if uint32(t)<=uint32(dg){goto E
}
xb=(t-dg)&7
if xb==0{goto hI
}
mF=mE
mG=dg
xc=xb
hJ:Kx=int32(*_u8(a,uint32(mG)))
*_u8(a,uint32(mF))=uint8(Kx)
mH=1
xd=mF+mH
xe=mG+mH
xf=xc-mH
if xf!=0{mF=xd
mG=xe
xc=xf
goto hJ
}
xg=xd
xh=xe
hK:if 4294967288<uint32(dg-t){goto E
}
ak=xg
al=xh
hL:Ky=int32(*_u8(a,uint32(al)))
*_u8(a,uint32(ak))=uint8(Ky)
xi=1
Kz=int32(*_u8(a,uint32(al+xi)))
*_u8(a,uint32(ak+xi))=uint8(Kz)
xj=2
KA=int32(*_u8(a,uint32(al+xj)))
*_u8(a,uint32(ak+xj))=uint8(KA)
xk=3
KB=int32(*_u8(a,uint32(al+xk)))
*_u8(a,uint32(ak+xk))=uint8(KB)
xl=4
KC=int32(*_u8(a,uint32(al+xl)))
*_u8(a,uint32(ak+xl))=uint8(KC)
xm=5
KD=int32(*_u8(a,uint32(al+xm)))
*_u8(a,uint32(ak+xm))=uint8(KD)
xn=6
KE=int32(*_u8(a,uint32(al+xn)))
*_u8(a,uint32(ak+xn))=uint8(KE)
xo=7
KF=int32(*_u8(a,uint32(al+xo)))
*_u8(a,uint32(ak+xo))=uint8(KF)
xp=8
xq=al+xp
if xq!=t{ak=ak+xp
al=xq
goto hL
}
E:KG= *_i32(a,uint32(k)+12)
*_i32(a,uint32(k)+12)=KG+bo
mI= *_i32(a,uint32(k)+4)
if uint32(bo)<65536{dh=mI
goto bq
}
*_i32(a,uint32(k)+36)=1
KH= *_i32(a,uint32(k))
*_i32(a,uint32(k)+40)=(mI-KH)>>3
dh=mI
bq: *_i32(a,uint32(dh))=B+3
*_u16(a,uint32(dh)+4)=uint16(bo)
mJ=A-3
if uint32(mJ)<65536{mM=mJ
i7=dh
mN=A
i8=bg
mO=t
i9=B
goto aX
}
xt=mJ
mL=dh
xu=A
xv=bg
xw=t
xx=B
goto e5
F:i4=c-l7
mC=mB+8
if uint32(c)<=uint32(g){goto hM
}
if uint32(fP)<=uint32(N){goto hN
}
gg=c-1
mD=mC
i5=fP+tS
hO:Kv=int32(*_u8(a,uint32(gg)))
Kw=int32(*_u8(a,uint32(i5)))
if Kv!=Kw{goto hP
}
wY=1
wZ=gg-wY
w0=mD+wY
if uint32(g)<uint32(gg){goto hQ
}
hR:A=w0
t=wZ+1
B=i4
goto b
g:gp=g
gq=iD
gr=c+(c-g)>>8+1
gs=bg
goto q
G:i2=cW-mh
mz=my+8
if uint32(cW)<=uint32(g){A=mz
t=cW
B=i2
goto b
}
if uint32(f3)<=uint32(N){A=mz
t=cW
B=i2
goto b
}
i3=f3+tS
mA=mz
gf=c
hS:Kt=int32(*_u8(a,uint32(gf)))
Ku=int32(*_u8(a,uint32(i3)))
if Kt!=Ku{goto hT
}
wV=1
wW=gf-wV
wX=mA+wV
if uint32(g)<uint32(gf){goto hU
}
hV:A=wX
t=wW+1
B=i2
goto b
H:i0=c-aj
mw=mv+4
if uint32(c)<=uint32(g){goto hW
}
if uint32(aj)<=uint32(z){goto hX
}
wR=1
ge=c-wR
mx=mw
i1=aj-wR
hY:Kr=int32(*_u8(a,uint32(ge)))
Ks=int32(*_u8(a,uint32(i1)))
if Kr!=Ks{goto hZ
}
wS=1
wT=ge-wS
wU=mx+wS
if uint32(g)<uint32(ge){goto h0
}
h1:A=wU
t=wT+1
B=i0
goto b
h2:mv=int32(uint32(base.I32_ctz(wH^wI))>>3)
goto H
h3:my=int32(uint32(base.I32_ctz(vD^vE))>>3)
goto G
h4:mB=int32(uint32(base.I32_ctz(uV^uW))>>3)
goto F
br:Kp= *_i32(a,uint32(k)+12)
*_i32(a,uint32(k)+12)=Kp+bi
Kq= *_i32(a,uint32(k)+4)
di=Kq
goto aW
aT:if uint32(fP)<uint32(N){goto bs
}
l7=fP+ag
Po= *_i64(a,uint32(l7))
if Po!=kt{goto bs
}
uT=8
uU=l7+uT
iM=c+uT
if uint32(cD)<=uint32(iM){goto h5
}
uV= *_i32(a,uint32(uU))
uW= *_i32(a,uint32(iM))
if uV!=uW{goto h4
}
fX=0
h6:uX=fX+(fP+tT)
uY=fX+(c+12)
if uint32(cD)<=uint32(uY){goto h7
}
uZ=fX+4
u0= *_i32(a,uint32(uX))
u1= *_i32(a,uint32(uY))
if u0==u1{fX=uZ
goto h6
}
mB=int32(uint32(base.I32_ctz(u1^u0))>>3)+uZ
goto F
eN:iI=iE+(cF-iF)
goto eO
eP:lS=aK
goto eQ
h8:bh=int32(uint32(base.I32_ctz(t7^t8))>>3)
goto aV
eR:iJ=t5
goto eS
eT:t7= *_i32(a,uint32(fQ))
t8= *_i32(a,uint32(aL))
if t7!=t8{goto h8
}
cG=0
h9:t9=cG+(c+9)
if uint32(t6)<=uint32(t9){goto ia
}
ua=cG+4
ub= *_i32(a,uint32(cG+(iI+8)))
uc= *_i32(a,uint32(t9))
if ub==uc{cG=ua
goto h9
}
bh=int32(uint32(base.I32_ctz(uc^ub))>>3)+ua
goto aV
ia:ud=4
fR=fQ+cG+ud
cH=aL+cG+ud
goto eU
eV:Jo=int32(*_u8(a,uint32(lT)))
Jp=int32(*_u8(a,uint32(cI)))
uf=cI+base.B2i32(Jo==Jp)
goto eW
eX:iK=aL+bh
ug=p-3
if uint32(ug)<=uint32(iK){goto ib
}
uh= *_i32(a,uint32(z))
ui= *_i32(a,uint32(iK))
if uh!=ui{goto ic
}
uj=4
uk=aL+bh
cJ=0
id:ul=uk+uj+cJ
if uint32(ug)<=uint32(ul){goto ie
}
um=cJ+4
un= *_i32(a,uint32(cJ+(z+uj)))
uo= *_i32(a,uint32(ul))
if un==uo{cJ=um
goto id
}
lV=int32(uint32(base.I32_ctz(un^uo))>>3)+um
bt:lW=lV+bh
goto eY
ic:lV=int32(uint32(base.I32_ctz(uh^ui))>>3)
goto bt
I:if uint32(cL)<uint32(p){goto ig
}
ur=cL
ih:lV=ur-iK
goto bt
bu:if uint32(p-1)<=uint32(cK){lU=fS
cL=cK
goto I
}
Jq=int32(*_u16(a,uint32(fS)))
Jr=int32(*_u16(a,uint32(cK)))
if Jq!=Jr{lU=fS
cL=cK
goto I
}
uq=2
lU=fS+uq
cL=cK+uq
goto I
ib:fS=z
cK=iK
goto bu
ie:up=4
fS=z+cJ+up
cK=uk+cJ+up
goto bu
ig:Js=int32(*_u8(a,uint32(lU)))
Jt=int32(*_u8(a,uint32(cL)))
ur=cL+base.B2i32(Js==Jt)
goto ih
eZ:Pa= *_i64(a,uint32(g))
Pb= *_i64(a,uint32(g)+8)
*_i64(a,uint32(bj)+8)=Pb
*_i64(a,uint32(bj))=Pa
if uint32(bi)<17{goto br
}
Pc= *_i64(a,uint32(g)+16)
iL= *_i32(a,uint32(k)+12)
Pd= *_i64(a,uint32(g)+24)
*_i64(a,uint32(iL)+24)=Pd
*_i64(a,uint32(iL)+16)=Pc
if uint32(bi)<33{goto br
}
fU=g+48
cM=iL+32
ii:us=16
ut=fU-us
Pe= *_i64(a,uint32(ut))
Pf= *_i64(a,uint32(ut)+8)
*_i64(a,uint32(cM)+8)=Pf
*_i64(a,uint32(cM))=Pe
Pg= *_i64(a,uint32(fU))
Ph= *_i64(a,uint32(fU)+8)
*_i64(a,uint32(cM+24))=Ph
*_i64(a,uint32(cM+us))=Pg
uu=32
uv=cM+uu
if uint32(uv)<uint32(iL+bi){fU=fU+uu
cM=uv
goto ii
}
goto p
e0:Pi= *_i64(a,uint32(g))
Pj= *_i64(a,uint32(g)+8)
*_i64(a,uint32(bj)+8)=Pj
*_i64(a,uint32(bj))=Pi
uw=az-g
ux=bj+uw
if 17<=uint32(uw){goto ij
}
ik:lX=ux
fW=az
goto e1
ij:cN=bj+16
fV=g+32
il:uy=16
uz=fV-uy
Pk= *_i64(a,uint32(uz))
Pl= *_i64(a,uint32(uz)+8)
*_i64(a,uint32(cN)+8)=Pl
*_i64(a,uint32(cN))=Pk
Pm= *_i64(a,uint32(fV))
Pn= *_i64(a,uint32(fV)+8)
*_i64(a,uint32(cN+24))=Pn
*_i64(a,uint32(cN+uy))=Pm
uA=32
uB=cN+uA
if uint32(uB)<uint32(ux){cN=uB
fV=fV+uA
goto il
}
goto ik
e2:lY=lX
lZ=fW
uE=uD
im:Ju=int32(*_u8(a,uint32(lZ)))
*_u8(a,uint32(lY))=uint8(Ju)
l5=1
uF=lY+l5
uG=lZ+l5
uH=uE-l5
if uH!=0{lY=uF
lZ=uG
uE=uH
goto im
}
uI=uF
uJ=uG
goto e3
bs:if(t2^tZ)&255!=0{goto J
}
iN=int32(uint32(t2)>>8)
if uint32(iN)<=uint32(lP){goto J
}
l9=iN+iE
Pp= *_i64(a,uint32(l9))
if Pp!=kt{goto J
}
u4=8
aM=c+u4
fZ=l9+u4
u5=aM+(aK-fZ)
if uint32(u5)<uint32(p){goto in
}
iO=p
io:u6=iO-3
if uint32(aM)<uint32(u6){goto ip
}
f0=fZ
cR=aM
iq:if uint32(iO-1)<=uint32(cR){ma=f0
cS=cR
goto bv
}
JJ=int32(*_u16(a,uint32(f0)))
JK=int32(*_u16(a,uint32(cR)))
if JJ!=JK{ma=f0
cS=cR
goto bv
}
ve=2
ma=f0+ve
cS=cR+ve
bv:if uint32(cS)<uint32(iO){goto ir
}
vf=cS
is:bk=vf-aM
bw:if aK==bk+fZ{goto it
}
vs=bk
iu:vt=vs+8
md=cE-(iN+iF)
if uint32(c)<=uint32(g){goto iv
}
f2=c-1
me=vt
iQ=iN+tU
iw:JR=int32(*_u8(a,uint32(f2)))
JS=int32(*_u8(a,uint32(iQ)))
if JR!=JS{goto ix
}
vu=1
vv=f2-vu
vw=me+vu
if uint32(g)<uint32(f2){goto iy
}
iz:A=vw
t=vv+1
B=md
goto b
K:if uint32(cP)<uint32(p){goto iA
}
u3=cP
iB:mB=u3-iM
goto F
bx:if uint32(lN)<=uint32(cO){cP=cO
l8=fY
goto K
}
JF=int32(*_u16(a,uint32(fY)))
JG=int32(*_u16(a,uint32(cO)))
if JF!=JG{cP=cO
l8=fY
goto K
}
u2=2
cP=cO+u2
l8=fY+u2
goto K
h5:fY=uU
cO=iM
goto bx
h7:fY=uX
cO=fX+c+12
goto bx
iA:JH=int32(*_u8(a,uint32(l8)))
JI=int32(*_u8(a,uint32(cP)))
u3=cP+base.B2i32(JH==JI)
goto iB
iC:A=mt
t=gc+1
B=iY
goto b
iD:A=mo
t=f9+1
B=mn
goto b
ix:A=me
t=f2+1
B=md
goto b
J:if uint32(N)<uint32(lQ){goto iE
}
if(t4^t3)&255!=0{goto g
}
mf=int32(uint32(t4)>>8)
if uint32(mf)<=uint32(lP){goto g
}
vy=mf+iE
JV= *_i32(a,uint32(vy))
JW= *_i32(a,uint32(c))
if JV!=JW{goto g
}
aj=vy
mg=mf+iF
iF:ku= *_i64(a,uint32(c)+1)
G5=ku* -3523014627327384477
vz=fO+base.I32_wrap_i64(int64(uint64(G5)>>(uint(hM)%64)))<<2
f3= *_i32(a,uint32(vz))
vA=base.I32_wrap_i64(int64(uint64(G5)>>(uint(G2)%64)))
vB= *_i32(a,uint32(tV+int32(uint32(vA)>>6)&67108860))
*_i32(a,uint32(vz))=lR
cW=c+1
if uint32(f3)<uint32(N){goto by
}
mh=f3+ag
Pq= *_i64(a,uint32(mh))
if Pq!=ku{goto by
}
vC=mh+8
iR=c+9
if uint32(cD)<=uint32(iR){goto iG
}
vD= *_i32(a,uint32(vC))
vE= *_i32(a,uint32(iR))
if vD!=vE{goto h3
}
f4=0
iH:vF=f4+(f3+tT)
vG=f4+(c+13)
if uint32(cD)<=uint32(vG){goto iI
}
vH=f4+4
vI= *_i32(a,uint32(vF))
vJ= *_i32(a,uint32(vG))
if vI==vJ{f4=vH
goto iH
}
my=int32(uint32(base.I32_ctz(vI^vJ))>>3)+vH
goto G
iJ:bk=int32(uint32(base.I32_ctz(u7^u8))>>3)
goto bw
in:iO=u5
goto io
ip:u7= *_i32(a,uint32(fZ))
u8= *_i32(a,uint32(aM))
if u7!=u8{goto iJ
}
GP=12
cQ=0
iK:u9=cQ+(c+GP)
if uint32(u6)<=uint32(u9){goto iL
}
va=cQ+4
vb= *_i32(a,uint32(cQ+(l9+GP)))
vc= *_i32(a,uint32(u9))
if vb==vc{cQ=va
goto iK
}
bk=int32(uint32(base.I32_ctz(vc^vb))>>3)+va
goto bw
iL:vd=4
f0=fZ+cQ+vd
cR=aM+cQ+vd
goto iq
ir:JL=int32(*_u8(a,uint32(ma)))
JM=int32(*_u8(a,uint32(cS)))
vf=cS+base.B2i32(JL==JM)
goto is
it:iP=aM+bk
vg=p-3
if uint32(vg)<=uint32(iP){goto iM
}
vh= *_i32(a,uint32(z))
vi= *_i32(a,uint32(iP))
if vh!=vi{goto iN
}
vj=4
vk=aM+bk
cT=0
iO:vl=vk+vj+cT
if uint32(vg)<=uint32(vl){goto iP
}
vm=cT+4
vn= *_i32(a,uint32(cT+(z+vj)))
vo= *_i32(a,uint32(vl))
if vn==vo{cT=vm
goto iO
}
mc=int32(uint32(base.I32_ctz(vn^vo))>>3)+vm
bz:vs=mc+bk
goto iu
iN:mc=int32(uint32(base.I32_ctz(vh^vi))>>3)
goto bz
L:if uint32(cV)<uint32(p){goto iQ
}
vr=cV
iR:mc=vr-iP
goto bz
bA:if uint32(p-1)<=uint32(cU){mb=f1
cV=cU
goto L
}
JN=int32(*_u16(a,uint32(f1)))
JO=int32(*_u16(a,uint32(cU)))
if JN!=JO{mb=f1
cV=cU
goto L
}
vq=2
mb=f1+vq
cV=cU+vq
goto L
iM:f1=z
cU=iP
goto bA
iP:vp=4
f1=z+cT+vp
cU=vk+cT+vp
goto bA
iQ:JP=int32(*_u8(a,uint32(mb)))
JQ=int32(*_u8(a,uint32(cV)))
vr=cV+base.B2i32(JP==JQ)
goto iR
iv:A=vt
t=c
B=md
goto b
iy:if uint32(iG)<uint32(iQ){f2=vv
me=vw
iQ=iQ-1
goto iw
}
goto iz
iE:vx=lQ+ag
JT= *_i32(a,uint32(vx))
JU= *_i32(a,uint32(c))
if JT==JU{aj=vx
mg=lQ
goto iF
}
goto g
by:if(vB^vA)&255!=0{goto M
}
iS=int32(uint32(vB)>>8)
if uint32(iS)<=uint32(lP){goto M
}
mj=iS+iE
Pr= *_i64(a,uint32(mj))
if Pr!=ku{goto M
}
aN=c+9
f6=mj+8
vM=aN+(aK-f6)
if uint32(vM)<uint32(p){goto iS
}
iT=p
iT:vN=iT-3
if uint32(aN)<uint32(vN){goto iU
}
f7=f6
c0=aN
iV:if uint32(iT-1)<=uint32(c0){mk=f7
c1=c0
goto bB
}
J1=int32(*_u16(a,uint32(f7)))
J2=int32(*_u16(a,uint32(c0)))
if J1!=J2{mk=f7
c1=c0
goto bB
}
vV=2
mk=f7+vV
c1=c0+vV
bB:if uint32(c1)<uint32(iT){goto iW
}
vW=c1
iX:bl=vW-aN
bC:if aK==bl+f6{goto iY
}
v9=bl
iZ:wa=v9+8
mn=lR-(iS+iF)
if uint32(cW)<=uint32(g){A=wa
t=cW
B=mn
goto b
}
iV=iS+tU
mo=wa
f9=c
i0:J9=int32(*_u8(a,uint32(f9)))
Ka=int32(*_u8(a,uint32(iV)))
if J9!=Ka{goto iD
}
wb=1
wc=f9-wb
wd=mo+wb
if uint32(g)<uint32(f9){goto i1
}
i2:A=wd
t=wc+1
B=mn
goto b
N:if uint32(cY)<uint32(p){goto i3
}
vL=cY
i4:my=vL-iR
goto G
bD:if uint32(lN)<=uint32(cX){cY=cX
mi=f5
goto N
}
JX=int32(*_u16(a,uint32(f5)))
JY=int32(*_u16(a,uint32(cX)))
if JX!=JY{cY=cX
mi=f5
goto N
}
vK=2
cY=cX+vK
mi=f5+vK
goto N
iG:f5=vC
cX=iR
goto bD
iI:f5=vF
cX=f4+c+13
goto bD
i3:JZ=int32(*_u8(a,uint32(mi)))
J0=int32(*_u8(a,uint32(cY)))
vL=cY+base.B2i32(JZ==J0)
goto i4
M:we=4
bm=aj+we
X=c+we
if uint32(mg)<uint32(N){goto i5
}
if uint32(cD)<=uint32(X){goto i6
}
wH= *_i32(a,uint32(bm))
wI=base.I32_wrap_i64(int64(uint64(ku)>>24))
if wH!=wI{goto h2
}
wJ=8
db=0
i7:wK=db+(c+wJ)
if uint32(cD)<=uint32(wK){goto i8
}
wL=db+4
wM= *_i32(a,uint32(db+(aj+wJ)))
wN= *_i32(a,uint32(wK))
if wM==wN{db=wL
goto i7
}
mv=int32(uint32(base.I32_ctz(wM^wN))>>3)+wL
goto H
i9:bl=int32(uint32(base.I32_ctz(vO^vP))>>3)
goto bC
iS:iT=vM
goto iT
iU:vO= *_i32(a,uint32(f6))
vP= *_i32(a,uint32(aN))
if vO!=vP{goto i9
}
cZ=0
ja:vQ=cZ+(c+13)
if uint32(vN)<=uint32(vQ){goto jb
}
vR=cZ+4
vS= *_i32(a,uint32(cZ+(mj+12)))
vT= *_i32(a,uint32(vQ))
if vS==vT{cZ=vR
goto ja
}
bl=int32(uint32(base.I32_ctz(vT^vS))>>3)+vR
goto bC
jb:vU=4
f7=f6+cZ+vU
c0=aN+cZ+vU
goto iV
iW:J3=int32(*_u8(a,uint32(mk)))
J4=int32(*_u8(a,uint32(c1)))
vW=c1+base.B2i32(J3==J4)
goto iX
iY:iU=aN+bl
vX=p-3
if uint32(vX)<=uint32(iU){goto jc
}
vY= *_i32(a,uint32(z))
vZ= *_i32(a,uint32(iU))
if vY!=vZ{goto jd
}
v0=4
v1=aN+bl
c2=0
je:v2=v1+v0+c2
if uint32(vX)<=uint32(v2){goto jf
}
v3=c2+4
v4= *_i32(a,uint32(c2+(z+v0)))
v5= *_i32(a,uint32(v2))
if v4==v5{c2=v3
goto je
}
mm=int32(uint32(base.I32_ctz(v4^v5))>>3)+v3
bE:v9=mm+bl
goto iZ
jd:mm=int32(uint32(base.I32_ctz(vY^vZ))>>3)
goto bE
O:if uint32(c4)<uint32(p){goto jg
}
v8=c4
jh:mm=v8-iU
goto bE
bF:if uint32(p-1)<=uint32(c3){ml=f8
c4=c3
goto O
}
J5=int32(*_u16(a,uint32(f8)))
J6=int32(*_u16(a,uint32(c3)))
if J5!=J6{ml=f8
c4=c3
goto O
}
v7=2
ml=f8+v7
c4=c3+v7
goto O
jc:f8=z
c3=iU
goto bF
jf:v6=4
f8=z+c2+v6
c3=v1+c2+v6
goto bF
jg:J7=int32(*_u8(a,uint32(ml)))
J8=int32(*_u8(a,uint32(c4)))
v8=c4+base.B2i32(J7==J8)
goto jh
i1:if uint32(iG)<uint32(iV){iV=iV-1
mo=wd
f9=wc
goto i0
}
goto i2
i5:wf=X+(aK-bm)
if uint32(wf)<uint32(p){goto ji
}
iW=p
jj:wg=iW-3
if uint32(X)<uint32(wg){goto jk
}
ga=bm
c6=X
jl:if uint32(iW-1)<=uint32(c6){mp=ga
c7=c6
goto bG
}
Kb=int32(*_u16(a,uint32(ga)))
Kc=int32(*_u16(a,uint32(c6)))
if Kb!=Kc{mp=ga
c7=c6
goto bG
}
wo=2
mp=ga+wo
c7=c6+wo
bG:if uint32(c7)<uint32(iW){goto jm
}
wp=c7
jn:bn=wp-X
bH:if aK==bn+bm{goto jo
}
wC=bn
jp:ms=wC+4
iY=cE-mg
if uint32(c)<=uint32(g){goto jq
}
if uint32(aj)<=uint32(iG){goto jr
}
wD=1
gc=c-wD
mt=ms
iZ=aj-wD
js:Kj=int32(*_u8(a,uint32(gc)))
Kk=int32(*_u8(a,uint32(iZ)))
if Kj!=Kk{goto iC
}
wE=1
wF=gc-wE
wG=mt+wE
if uint32(g)<uint32(gc){goto jt
}
ju:A=wG
t=wF+1
B=iY
goto b
jv:bn=int32(uint32(base.I32_ctz(wh^wi))>>3)
goto bH
ji:iW=wf
goto jj
jk:wh= *_i32(a,uint32(bm))
wi= *_i32(a,uint32(X))
if wh!=wi{goto jv
}
GQ=8
c5=0
jw:wj=c5+(c+GQ)
if uint32(wg)<=uint32(wj){goto jx
}
wk=c5+4
wl= *_i32(a,uint32(c5+(aj+GQ)))
wm= *_i32(a,uint32(wj))
if wl==wm{c5=wk
goto jw
}
bn=int32(uint32(base.I32_ctz(wm^wl))>>3)+wk
goto bH
jx:wn=4
ga=bm+c5+wn
c6=X+c5+wn
goto jl
jm:Kd=int32(*_u8(a,uint32(mp)))
Ke=int32(*_u8(a,uint32(c7)))
wp=c7+base.B2i32(Kd==Ke)
goto jn
jo:iX=X+bn
wq=p-3
if uint32(wq)<=uint32(iX){goto jy
}
wr= *_i32(a,uint32(z))
ws= *_i32(a,uint32(iX))
if wr!=ws{goto jz
}
wt=4
wu=X+bn
c8=0
jA:wv=wu+wt+c8
if uint32(wq)<=uint32(wv){goto jB
}
ww=c8+4
wx= *_i32(a,uint32(c8+(z+wt)))
wy= *_i32(a,uint32(wv))
if wx==wy{c8=ww
goto jA
}
mr=int32(uint32(base.I32_ctz(wx^wy))>>3)+ww
bI:wC=mr+bn
goto jp
jz:mr=int32(uint32(base.I32_ctz(wr^ws))>>3)
goto bI
P:if uint32(da)<uint32(p){goto jC
}
wB=da
jD:mr=wB-iX
goto bI
bJ:if uint32(p-1)<=uint32(c9){mq=gb
da=c9
goto P
}
Kf=int32(*_u16(a,uint32(gb)))
Kg=int32(*_u16(a,uint32(c9)))
if Kf!=Kg{mq=gb
da=c9
goto P
}
wA=2
mq=gb+wA
da=c9+wA
goto P
jy:gb=z
c9=iX
goto bJ
jB:wz=4
gb=z+c8+wz
c9=wu+c8+wz
goto bJ
jC:Kh=int32(*_u8(a,uint32(mq)))
Ki=int32(*_u8(a,uint32(da)))
wB=da+base.B2i32(Kh==Ki)
goto jD
jq:A=ms
t=c
B=iY
goto b
jr:A=ms
t=c
B=iY
goto b
jt:if uint32(iG)<uint32(iZ){gc=wF
mt=wG
iZ=iZ-1
goto js
}
goto ju
bK:if uint32(lN)<=uint32(dc){mu=gd
dd=dc
goto bL
}
Kl=int32(*_u16(a,uint32(gd)))
Km=int32(*_u16(a,uint32(dc)))
if Kl!=Km{mu=gd
dd=dc
goto bL
}
wP=2
mu=gd+wP
dd=dc+wP
bL:if uint32(dd)<uint32(p){goto jE
}
wQ=dd
jF:mv=wQ-X
goto H
i6:gd=bm
dc=X
goto bK
i8:wO=8
gd=db+aj+wO
dc=db+c+wO
goto bK
jE:Kn=int32(*_u8(a,uint32(mu)))
Ko=int32(*_u8(a,uint32(dd)))
wQ=dd+base.B2i32(Kn==Ko)
goto jF
hW:A=mw
t=c
B=i0
goto b
hX:A=mw
t=c
B=i0
goto b
hZ:A=mx
t=ge+1
B=i0
goto b
h0:if uint32(z)<uint32(i1){ge=wT
mx=wU
i1=i1-1
goto hY
}
goto h1
hT:A=mA
t=gf+1
B=i2
goto b
hU:if uint32(z)<uint32(i3){i3=i3-1
mA=wX
gf=wW
goto hS
}
goto hV
hM:A=mC
t=c
B=i4
goto b
hN:A=mC
t=c
B=i4
goto b
hP:A=mD
t=gg+1
B=i4
goto b
hQ:if uint32(z)<uint32(i5){gg=wZ
mD=w0
i5=i5-1
goto hO
}
goto hR
bM:KI= *_i32(a,uint32(k)+12)
*_i32(a,uint32(k)+12)=KI+bo
KJ= *_i32(a,uint32(k)+4)
dh=KJ
goto bq
hF:Ps= *_i64(a,uint32(g))
Pt= *_i64(a,uint32(g)+8)
*_i64(a,uint32(bp)+8)=Pt
*_i64(a,uint32(bp))=Ps
if uint32(bo)<17{goto bM
}
Pu= *_i64(a,uint32(g)+16)
i6= *_i32(a,uint32(k)+12)
Pv= *_i64(a,uint32(g)+24)
*_i64(a,uint32(i6)+24)=Pv
*_i64(a,uint32(i6)+16)=Pu
if uint32(bo)<33{goto bM
}
gh=g+48
de=i6+32
jG:w1=16
w2=gh-w1
Pw= *_i64(a,uint32(w2))
Px= *_i64(a,uint32(w2)+8)
*_i64(a,uint32(de)+8)=Px
*_i64(a,uint32(de))=Pw
Py= *_i64(a,uint32(gh))
Pz= *_i64(a,uint32(gh)+8)
*_i64(a,uint32(de+24))=Pz
*_i64(a,uint32(de+w1))=Py
w3=32
w4=de+w3
if uint32(w4)<uint32(i6+bo){gh=gh+w3
de=w4
goto jG
}
goto E
hG:PA= *_i64(a,uint32(g))
PB= *_i64(a,uint32(g)+8)
*_i64(a,uint32(bp)+8)=PB
*_i64(a,uint32(bp))=PA
w5=az-g
w6=bp+w5
if 17<=uint32(w5){goto jH
}
jI:mE=w6
dg=az
goto hH
jH:df=bp+16
gi=g+32
jJ:w7=16
w8=gi-w7
PC= *_i64(a,uint32(w8))
PD= *_i64(a,uint32(w8)+8)
*_i64(a,uint32(df)+8)=PD
*_i64(a,uint32(df))=PC
PE= *_i64(a,uint32(gi))
PF= *_i64(a,uint32(gi)+8)
*_i64(a,uint32(df+24))=PF
*_i64(a,uint32(df+w7))=PE
w9=32
xa=df+w9
if uint32(xa)<uint32(w6){df=xa
gi=gi+w9
goto jJ
}
goto jI
hI:xg=mE
xh=dg
goto hK
e6:gp=dj
gq=i8
gr=dj
gs=i9
goto q
jK:gp=T
gq=gj
gr=T
gs=ja
goto q
aY:goto jK
e8:xC=Jh
goto e9
fa:mW=aK
goto fb
jL:bq=int32(uint32(base.I32_ctz(xG^xH))>>3)
goto a0
fc:jb=xE
goto fd
fe:xG= *_i32(a,uint32(gl))
xH= *_i32(a,uint32(aO))
if xG!=xH{goto jL
}
GR=8
dl=0
jM:xI=dl+(T+GR)
if uint32(xF)<=uint32(xI){goto jN
}
xJ=dl+4
xK= *_i32(a,uint32(dl+(mV+GR)))
xL= *_i32(a,uint32(xI))
if xK==xL{dl=xJ
goto jM
}
bq=int32(uint32(base.I32_ctz(xL^xK))>>3)+xJ
goto a0
jN:xM=4
gm=gl+dl+xM
dm=aO+dl+xM
goto ff
fg:KQ=int32(*_u8(a,uint32(mX)))
KR=int32(*_u8(a,uint32(dn)))
xO=dn+base.B2i32(KQ==KR)
goto fh
fi:jc=aO+bq
xP=p-3
if uint32(xP)<=uint32(jc){goto jO
}
xQ= *_i32(a,uint32(z))
xR= *_i32(a,uint32(jc))
if xQ!=xR{goto jP
}
xS=4
xT=aO+bq
do=0
jQ:xU=xT+xS+do
if uint32(xP)<=uint32(xU){goto jR
}
xV=do+4
xW= *_i32(a,uint32(do+(z+xS)))
xX= *_i32(a,uint32(xU))
if xW==xX{do=xV
goto jQ
}
mZ=int32(uint32(base.I32_ctz(xW^xX))>>3)+xV
bN:m0=mZ+bq
goto fj
jP:mZ=int32(uint32(base.I32_ctz(xQ^xR))>>3)
goto bN
Q:if uint32(dq)<uint32(p){goto jS
}
x0=dq
jT:mZ=x0-jc
goto bN
bO:if uint32(p-1)<=uint32(dp){mY=gn
dq=dp
goto Q
}
KS=int32(*_u16(a,uint32(gn)))
KT=int32(*_u16(a,uint32(dp)))
if KS!=KT{mY=gn
dq=dp
goto Q
}
xZ=2
mY=gn+xZ
dq=dp+xZ
goto Q
jO:gn=z
dp=jc
goto bO
jR:xY=4
gn=z+do+xY
dp=xT+do+xY
goto bO
jS:KU=int32(*_u8(a,uint32(mY)))
KV=int32(*_u8(a,uint32(dq)))
x0=dq+base.B2i32(KU==KV)
goto jT
fk:PI= *_i64(a,uint32(T))
x1= *_i32(a,uint32(k)+12)
PJ= *_i64(a,uint32(T)+8)
*_i64(a,uint32(x1)+8)=PJ
*_i64(a,uint32(x1))=PI
KW= *_i32(a,uint32(k)+4)
dr=KW
goto fl
fm: *_i32(a,uint32(k)+36)=2
KY= *_i32(a,uint32(k))
*_i32(a,uint32(k)+40)=(dr-KY)>>3
goto fn
d4:x6=0
jU:x7=x6- -64
if uint32(x7)<uint32(int32(4)<<(uint(S)%32)){x6=x7
goto jU
}
goto d5
c:bz=u-h
bA= *_i32(a,uint32(l)+12)
if uint32(u)<=uint32(aA){goto jV
}
if uint32(h)<=uint32(aA){goto jW
}
nO=bA
d5=h
jX:if uint32(u)<=uint32(d5){goto R
}
Bw=(u-d5)&7
if Bw==0{goto jY
}
nP=nO
nQ=d5
Bx=Bw
jZ:Mn=int32(*_u8(a,uint32(nQ)))
*_u8(a,uint32(nP))=uint8(Mn)
nR=1
By=nP+nR
Bz=nQ+nR
BA=Bx-nR
if BA!=0{nP=By
nQ=Bz
Bx=BA
goto jZ
}
BB=By
BC=Bz
j0:if 4294967288<uint32(d5-u){goto R
}
aq=BB
ar=BC
j1:Mo=int32(*_u8(a,uint32(ar)))
*_u8(a,uint32(aq))=uint8(Mo)
BD=1
Mp=int32(*_u8(a,uint32(ar+BD)))
*_u8(a,uint32(aq+BD))=uint8(Mp)
BE=2
Mq=int32(*_u8(a,uint32(ar+BE)))
*_u8(a,uint32(aq+BE))=uint8(Mq)
BF=3
Mr=int32(*_u8(a,uint32(ar+BF)))
*_u8(a,uint32(aq+BF))=uint8(Mr)
BG=4
Ms=int32(*_u8(a,uint32(ar+BG)))
*_u8(a,uint32(aq+BG))=uint8(Ms)
BH=5
Mt=int32(*_u8(a,uint32(ar+BH)))
*_u8(a,uint32(aq+BH))=uint8(Mt)
BI=6
Mu=int32(*_u8(a,uint32(ar+BI)))
*_u8(a,uint32(aq+BI))=uint8(Mu)
BJ=7
Mv=int32(*_u8(a,uint32(ar+BJ)))
*_u8(a,uint32(aq+BJ))=uint8(Mv)
BK=8
BL=ar+BK
if BL!=u{aq=aq+BK
ar=BL
goto j1
}
R:Mw= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l)+12)=Mw+bz
nS= *_i32(a,uint32(l)+4)
if uint32(bz)<65536{d6=nS
goto bP
}
*_i32(a,uint32(l)+36)=1
Mx= *_i32(a,uint32(l))
*_i32(a,uint32(l)+40)=(nS-Mx)>>3
d6=nS
bP: *_i32(a,uint32(d6))=E+3
*_u16(a,uint32(d6)+4)=uint16(bz)
nT=D-3
if uint32(nT)<65536{nW=nT
jI=d6
nX=D
jJ=br
nY=u
jK=E
goto aO
}
BO=nT
nV=d6
BP=D
BQ=br
BR=u
BS=E
goto eq
S:jF=d-nh
nM=nL+8
if uint32(d)<=uint32(h){goto j2
}
if uint32(gu)<=uint32(O){goto j3
}
gV=d-1
nN=nM
jG=gu+yd
j4:Ml=int32(*_u8(a,uint32(gV)))
Mm=int32(*_u8(a,uint32(jG)))
if Ml!=Mm{goto j5
}
Bj=1
Bk=gV-Bj
Bl=nN+Bj
if uint32(h)<uint32(gV){goto j6
}
j7:D=Bl
u=Bk+1
E=jF
goto c
h:g3=h
g4=je
g5=d+(d-h)>>8+1
g6=br
goto o
T:jD=dL-nr
nJ=nI+8
if uint32(dL)<=uint32(h){D=nJ
u=dL
E=jD
goto c
}
if uint32(gI)<=uint32(O){D=nJ
u=dL
E=jD
goto c
}
jE=gI+yd
nK=nJ
gU=d
j8:Mj=int32(*_u8(a,uint32(gU)))
Mk=int32(*_u8(a,uint32(jE)))
if Mj!=Mk{goto j9
}
Bg=1
Bh=gU-Bg
Bi=nK+Bg
if uint32(h)<uint32(gU){goto ka
}
kb:D=Bi
u=Bh+1
E=jD
goto c
U:jB=d-ap
nG=nF+4
if uint32(d)<=uint32(h){goto kc
}
if uint32(ap)<=uint32(C){goto kd
}
Bc=1
gT=d-Bc
nH=nG
jC=ap-Bc
ke:Mh=int32(*_u8(a,uint32(gT)))
Mi=int32(*_u8(a,uint32(jC)))
if Mh!=Mi{goto kf
}
Bd=1
Be=gT-Bd
Bf=nH+Bd
if uint32(h)<uint32(gT){goto kg
}
kh:D=Bf
u=Be+1
E=jB
goto c
ki:nF=int32(uint32(base.I32_ctz(A2^A3))>>3)
goto U
kj:nI=int32(uint32(base.I32_ctz(zY^zZ))>>3)
goto T
kk:nL=int32(uint32(base.I32_ctz(zg^zh))>>3)
goto S
bQ:Mf= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l)+12)=Mf+bt
Mg= *_i32(a,uint32(l)+4)
d7=Mg
goto aN
aK:if uint32(gu)<uint32(O){goto bR
}
nh=gu+am
PZ= *_i64(a,uint32(nh))
if PZ!=kw{goto bR
}
ze=8
zf=nh+ze
jn=d+ze
if uint32(ds)<=uint32(jn){goto kl
}
zg= *_i32(a,uint32(zf))
zh= *_i32(a,uint32(jn))
if zg!=zh{goto kk
}
gC=0
km:zi=gC+(gu+ye)
zj=gC+(d+12)
if uint32(ds)<=uint32(zj){goto kn
}
zk=gC+4
zl= *_i32(a,uint32(zi))
zm= *_i32(a,uint32(zj))
if zl==zm{gC=zk
goto km
}
nL=int32(uint32(base.I32_ctz(zm^zl))>>3)+zk
goto S
d8:jj=jf+(du-jg)
goto d9
ea:m7=aP
goto eb
ko:bs=int32(uint32(base.I32_ctz(ys^yt))>>3)
goto aM
ec:jk=yq
goto ed
ee:ys= *_i32(a,uint32(gv))
yt= *_i32(a,uint32(aQ))
if ys!=yt{goto ko
}
dv=0
kp:yu=dv+(d+9)
if uint32(yr)<=uint32(yu){goto kq
}
yv=dv+4
yw= *_i32(a,uint32(dv+(jj+8)))
yx= *_i32(a,uint32(yu))
if yw==yx{dv=yv
goto kp
}
bs=int32(uint32(base.I32_ctz(yx^yw))>>3)+yv
goto aM
kq:yy=4
gw=gv+dv+yy
dw=aQ+dv+yy
goto ef
eg:K7=int32(*_u8(a,uint32(m8)))
K8=int32(*_u8(a,uint32(dx)))
yA=dx+base.B2i32(K7==K8)
goto eh
ei:jl=aQ+bs
yB=q-3
if uint32(yB)<=uint32(jl){goto kr
}
yC= *_i32(a,uint32(C))
yD= *_i32(a,uint32(jl))
if yC!=yD{goto ks
}
yE=4
yF=aQ+bs
dy=0
kt:yG=yF+yE+dy
if uint32(yB)<=uint32(yG){goto ku
}
yH=dy+4
yI= *_i32(a,uint32(dy+(C+yE)))
yJ= *_i32(a,uint32(yG))
if yI==yJ{dy=yH
goto kt
}
na=int32(uint32(base.I32_ctz(yI^yJ))>>3)+yH
bS:nb=na+bs
goto ej
ks:na=int32(uint32(base.I32_ctz(yC^yD))>>3)
goto bS
V:if uint32(dA)<uint32(q){goto kv
}
yM=dA
kw:na=yM-jl
goto bS
bT:if uint32(q-1)<=uint32(dz){m9=gx
dA=dz
goto V
}
K9=int32(*_u16(a,uint32(gx)))
La=int32(*_u16(a,uint32(dz)))
if K9!=La{m9=gx
dA=dz
goto V
}
yL=2
m9=gx+yL
dA=dz+yL
goto V
kr:gx=C
dz=jl
goto bT
ku:yK=4
gx=C+dy+yK
dz=yF+dy+yK
goto bT
kv:Lb=int32(*_u8(a,uint32(m9)))
Lc=int32(*_u8(a,uint32(dA)))
yM=dA+base.B2i32(Lb==Lc)
goto kw
ek:PL= *_i64(a,uint32(h))
PM= *_i64(a,uint32(h)+8)
*_i64(a,uint32(bu)+8)=PM
*_i64(a,uint32(bu))=PL
if uint32(bt)<17{goto bQ
}
PN= *_i64(a,uint32(h)+16)
jm= *_i32(a,uint32(l)+12)
PO= *_i64(a,uint32(h)+24)
*_i64(a,uint32(jm)+24)=PO
*_i64(a,uint32(jm)+16)=PN
if uint32(bt)<33{goto bQ
}
gz=h+48
dB=jm+32
kx:yN=16
yO=gz-yN
PP= *_i64(a,uint32(yO))
PQ= *_i64(a,uint32(yO)+8)
*_i64(a,uint32(dB)+8)=PQ
*_i64(a,uint32(dB))=PP
PR= *_i64(a,uint32(gz))
PS= *_i64(a,uint32(gz)+8)
*_i64(a,uint32(dB+24))=PS
*_i64(a,uint32(dB+yN))=PR
yP=32
yQ=dB+yP
if uint32(yQ)<uint32(jm+bt){gz=gz+yP
dB=yQ
goto kx
}
goto n
el:PT= *_i64(a,uint32(h))
PU= *_i64(a,uint32(h)+8)
*_i64(a,uint32(bu)+8)=PU
*_i64(a,uint32(bu))=PT
yR=aA-h
yS=bu+yR
if 17<=uint32(yR){goto ky
}
kz:nc=yS
gB=aA
goto em
ky:dC=bu+16
gA=h+32
kA:yT=16
yU=gA-yT
PV= *_i64(a,uint32(yU))
PW= *_i64(a,uint32(yU)+8)
*_i64(a,uint32(dC)+8)=PW
*_i64(a,uint32(dC))=PV
PX= *_i64(a,uint32(gA))
PY= *_i64(a,uint32(gA)+8)
*_i64(a,uint32(dC+24))=PY
*_i64(a,uint32(dC+yT))=PX
yV=32
yW=dC+yV
if uint32(yW)<uint32(yS){dC=yW
gA=gA+yV
goto kA
}
goto kz
en:nd=nc
ne=gB
yZ=yY
kB:Ld=int32(*_u8(a,uint32(ne)))
*_u8(a,uint32(nd))=uint8(Ld)
nf=1
y0=nd+nf
y1=ne+nf
y2=yZ-nf
if y2!=0{nd=y0
ne=y1
yZ=y2
goto kB
}
y3=y0
y4=y1
goto eo
bR:if(yn^yk)&255!=0{goto W
}
jo=int32(uint32(yn)>>8)
if uint32(jo)<=uint32(m4){goto W
}
nj=jo+jf
P0= *_i64(a,uint32(nj))
if P0!=kw{goto W
}
zp=8
aR=d+zp
gE=nj+zp
zq=aR+(aP-gE)
if uint32(zq)<uint32(q){goto kC
}
jp=q
kD:zr=jp-3
if uint32(aR)<uint32(zr){goto kE
}
gF=gE
dG=aR
kF:if uint32(jp-1)<=uint32(dG){nk=gF
dH=dG
goto bU
}
Ls=int32(*_u16(a,uint32(gF)))
Lt=int32(*_u16(a,uint32(dG)))
if Ls!=Lt{nk=gF
dH=dG
goto bU
}
zz=2
nk=gF+zz
dH=dG+zz
bU:if uint32(dH)<uint32(jp){goto kG
}
zA=dH
kH:bv=zA-aR
bV:if aP==bv+gE{goto kI
}
zN=bv
kJ:zO=zN+8
nn=dt-(jo+jg)
if uint32(d)<=uint32(h){goto kK
}
gH=d-1
no=zO
jr=jo+yf
kL:LA=int32(*_u8(a,uint32(gH)))
LB=int32(*_u8(a,uint32(jr)))
if LA!=LB{goto kM
}
zP=1
zQ=gH-zP
zR=no+zP
if uint32(h)<uint32(gH){goto kN
}
kO:D=zR
u=zQ+1
E=nn
goto c
X:if uint32(dE)<uint32(q){goto kP
}
zo=dE
kQ:nL=zo-jn
goto S
bW:if uint32(m2)<=uint32(dD){dE=dD
ni=gD
goto X
}
Lo=int32(*_u16(a,uint32(gD)))
Lp=int32(*_u16(a,uint32(dD)))
if Lo!=Lp{dE=dD
ni=gD
goto X
}
zn=2
dE=dD+zn
ni=gD+zn
goto X
kl:gD=zf
dD=jn
goto bW
kn:gD=zi
dD=gC+d+12
goto bW
kP:Lq=int32(*_u8(a,uint32(ni)))
Lr=int32(*_u8(a,uint32(dE)))
zo=dE+base.B2i32(Lq==Lr)
goto kQ
kR:D=nD
u=gR+1
E=jz
goto c
kS:D=ny
u=gO+1
E=nx
goto c
kM:D=no
u=gH+1
E=nn
goto c
W:if uint32(O)<uint32(m5){goto kT
}
if(yp^yo)&255!=0{goto h
}
np=int32(uint32(yp)>>8)
if uint32(np)<=uint32(m4){goto h
}
zT=np+jf
LE= *_i32(a,uint32(zT))
LF= *_i32(a,uint32(d))
if LE!=LF{goto h
}
ap=zT
nq=np+jg
kU:kx= *_i64(a,uint32(d)+1)
Hd=kx* -3523014627327384477
zU=gt+base.I32_wrap_i64(int64(uint64(Hd)>>(uint(hN)%64)))<<2
gI= *_i32(a,uint32(zU))
zV=base.I32_wrap_i64(int64(uint64(Hd)>>(uint(Ha)%64)))
zW= *_i32(a,uint32(yg+int32(uint32(zV)>>6)&67108860))
*_i32(a,uint32(zU))=m6
dL=d+1
if uint32(gI)<uint32(O){goto bX
}
nr=gI+am
P1= *_i64(a,uint32(nr))
if P1!=kx{goto bX
}
zX=nr+8
js=d+9
if uint32(ds)<=uint32(js){goto kV
}
zY= *_i32(a,uint32(zX))
zZ= *_i32(a,uint32(js))
if zY!=zZ{goto kj
}
gJ=0
kW:z0=gJ+(gI+ye)
z1=gJ+(d+13)
if uint32(ds)<=uint32(z1){goto kX
}
z2=gJ+4
z3= *_i32(a,uint32(z0))
z4= *_i32(a,uint32(z1))
if z3==z4{gJ=z2
goto kW
}
nI=int32(uint32(base.I32_ctz(z3^z4))>>3)+z2
goto T
kY:bv=int32(uint32(base.I32_ctz(zs^zt))>>3)
goto bV
kC:jp=zq
goto kD
kE:zs= *_i32(a,uint32(gE))
zt= *_i32(a,uint32(aR))
if zs!=zt{goto kY
}
GS=12
dF=0
kZ:zu=dF+(d+GS)
if uint32(zr)<=uint32(zu){goto k0
}
zv=dF+4
zw= *_i32(a,uint32(dF+(nj+GS)))
zx= *_i32(a,uint32(zu))
if zw==zx{dF=zv
goto kZ
}
bv=int32(uint32(base.I32_ctz(zx^zw))>>3)+zv
goto bV
k0:zy=4
gF=gE+dF+zy
dG=aR+dF+zy
goto kF
kG:Lu=int32(*_u8(a,uint32(nk)))
Lv=int32(*_u8(a,uint32(dH)))
zA=dH+base.B2i32(Lu==Lv)
goto kH
kI:jq=aR+bv
zB=q-3
if uint32(zB)<=uint32(jq){goto k1
}
zC= *_i32(a,uint32(C))
zD= *_i32(a,uint32(jq))
if zC!=zD{goto k2
}
zE=4
zF=aR+bv
dI=0
k3:zG=zF+zE+dI
if uint32(zB)<=uint32(zG){goto k4
}
zH=dI+4
zI= *_i32(a,uint32(dI+(C+zE)))
zJ= *_i32(a,uint32(zG))
if zI==zJ{dI=zH
goto k3
}
nm=int32(uint32(base.I32_ctz(zI^zJ))>>3)+zH
bY:zN=nm+bv
goto kJ
k2:nm=int32(uint32(base.I32_ctz(zC^zD))>>3)
goto bY
Y:if uint32(dK)<uint32(q){goto k5
}
zM=dK
k6:nm=zM-jq
goto bY
bZ:if uint32(q-1)<=uint32(dJ){nl=gG
dK=dJ
goto Y
}
Lw=int32(*_u16(a,uint32(gG)))
Lx=int32(*_u16(a,uint32(dJ)))
if Lw!=Lx{nl=gG
dK=dJ
goto Y
}
zL=2
nl=gG+zL
dK=dJ+zL
goto Y
k1:gG=C
dJ=jq
goto bZ
k4:zK=4
gG=C+dI+zK
dJ=zF+dI+zK
goto bZ
k5:Ly=int32(*_u8(a,uint32(nl)))
Lz=int32(*_u8(a,uint32(dK)))
zM=dK+base.B2i32(Ly==Lz)
goto k6
kK:D=zO
u=d
E=nn
goto c
kN:if uint32(jh)<uint32(jr){gH=zQ
no=zR
jr=jr-1
goto kL
}
goto kO
kT:zS=m5+am
LC= *_i32(a,uint32(zS))
LD= *_i32(a,uint32(d))
if LC==LD{ap=zS
nq=m5
goto kU
}
goto h
bX:if(zW^zV)&255!=0{goto Z
}
jt=int32(uint32(zW)>>8)
if uint32(jt)<=uint32(m4){goto Z
}
nt=jt+jf
P2= *_i64(a,uint32(nt))
if P2!=kx{goto Z
}
aS=d+9
gL=nt+8
z7=aS+(aP-gL)
if uint32(z7)<uint32(q){goto k7
}
ju=q
k8:z8=ju-3
if uint32(aS)<uint32(z8){goto k9
}
gM=gL
dP=aS
la:if uint32(ju-1)<=uint32(dP){nu=gM
dQ=dP
goto b0
}
LK=int32(*_u16(a,uint32(gM)))
LL=int32(*_u16(a,uint32(dP)))
if LK!=LL{nu=gM
dQ=dP
goto b0
}
Ag=2
nu=gM+Ag
dQ=dP+Ag
b0:if uint32(dQ)<uint32(ju){goto lb
}
Ah=dQ
lc:bw=Ah-aS
b1:if aP==bw+gL{goto ld
}
Au=bw
le:Av=Au+8
nx=m6-(jt+jg)
if uint32(dL)<=uint32(h){D=Av
u=dL
E=nx
goto c
}
jw=jt+yf
ny=Av
gO=d
lf:LS=int32(*_u8(a,uint32(gO)))
LT=int32(*_u8(a,uint32(jw)))
if LS!=LT{goto kS
}
Aw=1
Ax=gO-Aw
Ay=ny+Aw
if uint32(h)<uint32(gO){goto lg
}
lh:D=Ay
u=Ax+1
E=nx
goto c
aa:if uint32(dN)<uint32(q){goto li
}
z6=dN
lj:nI=z6-js
goto T
b2:if uint32(m2)<=uint32(dM){dN=dM
ns=gK
goto aa
}
LG=int32(*_u16(a,uint32(gK)))
LH=int32(*_u16(a,uint32(dM)))
if LG!=LH{dN=dM
ns=gK
goto aa
}
z5=2
dN=dM+z5
ns=gK+z5
goto aa
kV:gK=zX
dM=js
goto b2
kX:gK=z0
dM=gJ+d+13
goto b2
li:LI=int32(*_u8(a,uint32(ns)))
LJ=int32(*_u8(a,uint32(dN)))
z6=dN+base.B2i32(LI==LJ)
goto lj
Z:Az=4
bx=ap+Az
Y=d+Az
if uint32(nq)<uint32(O){goto lk
}
if uint32(ds)<=uint32(Y){goto ll
}
A2= *_i32(a,uint32(bx))
A3=base.I32_wrap_i64(int64(uint64(kx)>>24))
if A2!=A3{goto ki
}
A4=8
d0=0
lm:A5=d0+(d+A4)
if uint32(ds)<=uint32(A5){goto ln
}
A6=d0+4
A7= *_i32(a,uint32(d0+(ap+A4)))
A8= *_i32(a,uint32(A5))
if A7==A8{d0=A6
goto lm
}
nF=int32(uint32(base.I32_ctz(A7^A8))>>3)+A6
goto U
lo:bw=int32(uint32(base.I32_ctz(z9^Aa))>>3)
goto b1
k7:ju=z7
goto k8
k9:z9= *_i32(a,uint32(gL))
Aa= *_i32(a,uint32(aS))
if z9!=Aa{goto lo
}
dO=0
lp:Ab=dO+(d+13)
if uint32(z8)<=uint32(Ab){goto lq
}
Ac=dO+4
Ad= *_i32(a,uint32(dO+(nt+12)))
Ae= *_i32(a,uint32(Ab))
if Ad==Ae{dO=Ac
goto lp
}
bw=int32(uint32(base.I32_ctz(Ae^Ad))>>3)+Ac
goto b1
lq:Af=4
gM=gL+dO+Af
dP=aS+dO+Af
goto la
lb:LM=int32(*_u8(a,uint32(nu)))
LN=int32(*_u8(a,uint32(dQ)))
Ah=dQ+base.B2i32(LM==LN)
goto lc
ld:jv=aS+bw
Ai=q-3
if uint32(Ai)<=uint32(jv){goto lr
}
Aj= *_i32(a,uint32(C))
Ak= *_i32(a,uint32(jv))
if Aj!=Ak{goto ls
}
Al=4
Am=aS+bw
dR=0
lt:An=Am+Al+dR
if uint32(Ai)<=uint32(An){goto lu
}
Ao=dR+4
Ap= *_i32(a,uint32(dR+(C+Al)))
Aq= *_i32(a,uint32(An))
if Ap==Aq{dR=Ao
goto lt
}
nw=int32(uint32(base.I32_ctz(Ap^Aq))>>3)+Ao
b3:Au=nw+bw
goto le
ls:nw=int32(uint32(base.I32_ctz(Aj^Ak))>>3)
goto b3
ab:if uint32(dT)<uint32(q){goto lv
}
At=dT
lw:nw=At-jv
goto b3
b4:if uint32(q-1)<=uint32(dS){nv=gN
dT=dS
goto ab
}
LO=int32(*_u16(a,uint32(gN)))
LP=int32(*_u16(a,uint32(dS)))
if LO!=LP{nv=gN
dT=dS
goto ab
}
As=2
nv=gN+As
dT=dS+As
goto ab
lr:gN=C
dS=jv
goto b4
lu:Ar=4
gN=C+dR+Ar
dS=Am+dR+Ar
goto b4
lv:LQ=int32(*_u8(a,uint32(nv)))
LR=int32(*_u8(a,uint32(dT)))
At=dT+base.B2i32(LQ==LR)
goto lw
lg:if uint32(jh)<uint32(jw){jw=jw-1
ny=Ay
gO=Ax
goto lf
}
goto lh
lk:AA=Y+(aP-bx)
if uint32(AA)<uint32(q){goto lx
}
jx=q
ly:AB=jx-3
if uint32(Y)<uint32(AB){goto lz
}
gP=bx
dV=Y
lA:if uint32(jx-1)<=uint32(dV){nz=gP
dW=dV
goto b5
}
LU=int32(*_u16(a,uint32(gP)))
LV=int32(*_u16(a,uint32(dV)))
if LU!=LV{nz=gP
dW=dV
goto b5
}
AJ=2
nz=gP+AJ
dW=dV+AJ
b5:if uint32(dW)<uint32(jx){goto lB
}
AK=dW
lC:by=AK-Y
b6:if aP==by+bx{goto lD
}
AX=by
lE:nC=AX+4
jz=dt-nq
if uint32(d)<=uint32(h){goto lF
}
if uint32(ap)<=uint32(jh){goto lG
}
AY=1
gR=d-AY
nD=nC
jA=ap-AY
lH:L5=int32(*_u8(a,uint32(gR)))
Ma=int32(*_u8(a,uint32(jA)))
if L5!=Ma{goto kR
}
AZ=1
A0=gR-AZ
A1=nD+AZ
if uint32(h)<uint32(gR){goto lI
}
lJ:D=A1
u=A0+1
E=jz
goto c
lK:by=int32(uint32(base.I32_ctz(AC^AD))>>3)
goto b6
lx:jx=AA
goto ly
lz:AC= *_i32(a,uint32(bx))
AD= *_i32(a,uint32(Y))
if AC!=AD{goto lK
}
GT=8
dU=0
lL:AE=dU+(d+GT)
if uint32(AB)<=uint32(AE){goto lM
}
AF=dU+4
AG= *_i32(a,uint32(dU+(ap+GT)))
AH= *_i32(a,uint32(AE))
if AG==AH{dU=AF
goto lL
}
by=int32(uint32(base.I32_ctz(AH^AG))>>3)+AF
goto b6
lM:AI=4
gP=bx+dU+AI
dV=Y+dU+AI
goto lA
lB:LW=int32(*_u8(a,uint32(nz)))
LX=int32(*_u8(a,uint32(dW)))
AK=dW+base.B2i32(LW==LX)
goto lC
lD:jy=Y+by
AL=q-3
if uint32(AL)<=uint32(jy){goto lN
}
AM= *_i32(a,uint32(C))
AN= *_i32(a,uint32(jy))
if AM!=AN{goto lO
}
AO=4
AP=Y+by
dX=0
lP:AQ=AP+AO+dX
if uint32(AL)<=uint32(AQ){goto lQ
}
AR=dX+4
AS= *_i32(a,uint32(dX+(C+AO)))
AT= *_i32(a,uint32(AQ))
if AS==AT{dX=AR
goto lP
}
nB=int32(uint32(base.I32_ctz(AS^AT))>>3)+AR
b7:AX=nB+by
goto lE
lO:nB=int32(uint32(base.I32_ctz(AM^AN))>>3)
goto b7
ac:if uint32(dZ)<uint32(q){goto lR
}
AW=dZ
lS:nB=AW-jy
goto b7
b8:if uint32(q-1)<=uint32(dY){nA=gQ
dZ=dY
goto ac
}
LY=int32(*_u16(a,uint32(gQ)))
LZ=int32(*_u16(a,uint32(dY)))
if LY!=LZ{nA=gQ
dZ=dY
goto ac
}
AV=2
nA=gQ+AV
dZ=dY+AV
goto ac
lN:gQ=C
dY=jy
goto b8
lQ:AU=4
gQ=C+dX+AU
dY=AP+dX+AU
goto b8
lR:L0=int32(*_u8(a,uint32(nA)))
L2=int32(*_u8(a,uint32(dZ)))
AW=dZ+base.B2i32(L0==L2)
goto lS
lF:D=nC
u=d
E=jz
goto c
lG:D=nC
u=d
E=jz
goto c
lI:if uint32(jh)<uint32(jA){gR=A0
nD=A1
jA=jA-1
goto lH
}
goto lJ
b9:if uint32(m2)<=uint32(d1){nE=gS
d2=d1
goto ca
}
Mb=int32(*_u16(a,uint32(gS)))
Mc=int32(*_u16(a,uint32(d1)))
if Mb!=Mc{nE=gS
d2=d1
goto ca
}
Ba=2
nE=gS+Ba
d2=d1+Ba
ca:if uint32(d2)<uint32(q){goto lT
}
Bb=d2
lU:nF=Bb-Y
goto U
ll:gS=bx
d1=Y
goto b9
ln:A9=8
gS=d0+ap+A9
d1=d0+d+A9
goto b9
lT:Md=int32(*_u8(a,uint32(nE)))
Me=int32(*_u8(a,uint32(d2)))
Bb=d2+base.B2i32(Md==Me)
goto lU
kc:D=nG
u=d
E=jB
goto c
kd:D=nG
u=d
E=jB
goto c
kf:D=nH
u=gT+1
E=jB
goto c
kg:if uint32(C)<uint32(jC){gT=Be
nH=Bf
jC=jC-1
goto ke
}
goto kh
j9:D=nK
u=gU+1
E=jD
goto c
ka:if uint32(C)<uint32(jE){jE=jE-1
nK=Bi
gU=Bh
goto j8
}
goto kb
j2:D=nM
u=d
E=jF
goto c
j3:D=nM
u=d
E=jF
goto c
j5:D=nN
u=gV+1
E=jF
goto c
j6:if uint32(C)<uint32(jG){gV=Bk
nN=Bl
jG=jG-1
goto j4
}
goto j7
cb:My= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l)+12)=My+bz
Mz= *_i32(a,uint32(l)+4)
d6=Mz
goto bP
jV:P3= *_i64(a,uint32(h))
P4= *_i64(a,uint32(h)+8)
*_i64(a,uint32(bA)+8)=P4
*_i64(a,uint32(bA))=P3
if uint32(bz)<17{goto cb
}
P5= *_i64(a,uint32(h)+16)
jH= *_i32(a,uint32(l)+12)
P6= *_i64(a,uint32(h)+24)
*_i64(a,uint32(jH)+24)=P6
*_i64(a,uint32(jH)+16)=P5
if uint32(bz)<33{goto cb
}
gW=h+48
d3=jH+32
lV:Bm=16
Bn=gW-Bm
P7= *_i64(a,uint32(Bn))
P8= *_i64(a,uint32(Bn)+8)
*_i64(a,uint32(d3)+8)=P8
*_i64(a,uint32(d3))=P7
P9= *_i64(a,uint32(gW))
Qa= *_i64(a,uint32(gW)+8)
*_i64(a,uint32(d3+24))=Qa
*_i64(a,uint32(d3+Bm))=P9
Bo=32
Bp=d3+Bo
if uint32(Bp)<uint32(jH+bz){gW=gW+Bo
d3=Bp
goto lV
}
goto R
jW:Qb= *_i64(a,uint32(h))
Qc= *_i64(a,uint32(h)+8)
*_i64(a,uint32(bA)+8)=Qc
*_i64(a,uint32(bA))=Qb
Bq=aA-h
Br=bA+Bq
if 17<=uint32(Bq){goto lW
}
lX:nO=Br
d5=aA
goto jX
lW:d4=bA+16
gX=h+32
lY:Bs=16
Bt=gX-Bs
Qd= *_i64(a,uint32(Bt))
Qe= *_i64(a,uint32(Bt)+8)
*_i64(a,uint32(d4)+8)=Qe
*_i64(a,uint32(d4))=Qd
Qf= *_i64(a,uint32(gX))
Qg= *_i64(a,uint32(gX)+8)
*_i64(a,uint32(d4+24))=Qg
*_i64(a,uint32(d4+Bs))=Qf
Bu=32
Bv=d4+Bu
if uint32(Bv)<uint32(Br){d4=Bv
gX=gX+Bu
goto lY
}
goto lX
jY:BB=nO
BC=d5
goto j0
er:g3=d8
g4=jJ
g5=d8
g6=jK
goto o
lZ:g3=U
g4=gY
g5=U
g6=jL
goto o
aP:goto lZ
et:BX=K0
goto eu
ev:n6=aP
goto ew
l0:bB=int32(uint32(base.I32_ctz(B1^B2))>>3)
goto aR
ex:jM=BZ
goto ey
ez:B1= *_i32(a,uint32(g0))
B2= *_i32(a,uint32(aT))
if B1!=B2{goto l0
}
GU=8
ea=0
l1:B3=ea+(U+GU)
if uint32(B0)<=uint32(B3){goto l2
}
B4=ea+4
B5= *_i32(a,uint32(ea+(n5+GU)))
B6= *_i32(a,uint32(B3))
if B5==B6{ea=B4
goto l1
}
bB=int32(uint32(base.I32_ctz(B6^B5))>>3)+B4
goto aR
l2:B7=4
g1=g0+ea+B7
eb=aT+ea+B7
goto eA
eB:MG=int32(*_u8(a,uint32(n7)))
MH=int32(*_u8(a,uint32(ec)))
B9=ec+base.B2i32(MG==MH)
goto eC
eD:jN=aT+bB
Ca=q-3
if uint32(Ca)<=uint32(jN){goto l3
}
Cb= *_i32(a,uint32(C))
Cc= *_i32(a,uint32(jN))
if Cb!=Cc{goto l4
}
Cd=4
Ce=aT+bB
ed=0
l5:Cf=Ce+Cd+ed
if uint32(Ca)<=uint32(Cf){goto l6
}
Cg=ed+4
Ch= *_i32(a,uint32(ed+(C+Cd)))
Ci= *_i32(a,uint32(Cf))
if Ch==Ci{ed=Cg
goto l5
}
n9=int32(uint32(base.I32_ctz(Ch^Ci))>>3)+Cg
cc:oa=n9+bB
goto eE
l4:n9=int32(uint32(base.I32_ctz(Cb^Cc))>>3)
goto cc
ad:if uint32(ef)<uint32(q){goto l7
}
Cl=ef
l8:n9=Cl-jN
goto cc
cd:if uint32(q-1)<=uint32(ee){n8=g2
ef=ee
goto ad
}
MI=int32(*_u16(a,uint32(g2)))
MJ=int32(*_u16(a,uint32(ee)))
if MI!=MJ{n8=g2
ef=ee
goto ad
}
Ck=2
n8=g2+Ck
ef=ee+Ck
goto ad
l3:g2=C
ee=jN
goto cd
l6:Cj=4
g2=C+ed+Cj
ee=Ce+ed+Cj
goto cd
l7:MK=int32(*_u8(a,uint32(n8)))
ML=int32(*_u8(a,uint32(ef)))
Cl=ef+base.B2i32(MK==ML)
goto l8
eF:Qj= *_i64(a,uint32(U))
Cm= *_i32(a,uint32(l)+12)
Qk= *_i64(a,uint32(U)+8)
*_i64(a,uint32(Cm)+8)=Qk
*_i64(a,uint32(Cm))=Qj
MM= *_i32(a,uint32(l)+4)
eg=MM
goto eG
eH: *_i32(a,uint32(l)+36)=2
MO= *_i32(a,uint32(l))
*_i32(a,uint32(l)+40)=(eg-MO)>>3
goto eI
dp:Cr=0
l9:Cs=Cr- -64
if uint32(Cs)<uint32(int32(4)<<(uint(S)%32)){Cr=Cs
goto l9
}
goto dq
d:bK=v-i
bL= *_i32(a,uint32(n)+12)
if uint32(v)<=uint32(aB){goto ma
}
if uint32(i)<=uint32(aB){goto mb
}
oY=bL
eU=i
mc:if uint32(v)<=uint32(eU){goto ae
}
FR=(v-eU)&7
if FR==0{goto md
}
oZ=oY
o0=eU
FS=FR
me:N6=int32(*_u8(a,uint32(o0)))
*_u8(a,uint32(oZ))=uint8(N6)
o1=1
FT=oZ+o1
FU=o0+o1
FV=FS-o1
if FV!=0{oZ=FT
o0=FU
FS=FV
goto me
}
FW=FT
FX=FU
mf:if 4294967288<uint32(eU-v){goto ae
}
aw=FW
ax=FX
mg:N7=int32(*_u8(a,uint32(ax)))
*_u8(a,uint32(aw))=uint8(N7)
FY=1
N8=int32(*_u8(a,uint32(ax+FY)))
*_u8(a,uint32(aw+FY))=uint8(N8)
FZ=2
N9=int32(*_u8(a,uint32(ax+FZ)))
*_u8(a,uint32(aw+FZ))=uint8(N9)
F0=3
Oa=int32(*_u8(a,uint32(ax+F0)))
*_u8(a,uint32(aw+F0))=uint8(Oa)
F1=4
Ob=int32(*_u8(a,uint32(ax+F1)))
*_u8(a,uint32(aw+F1))=uint8(Ob)
F2=5
Oc=int32(*_u8(a,uint32(ax+F2)))
*_u8(a,uint32(aw+F2))=uint8(Oc)
F3=6
Od=int32(*_u8(a,uint32(ax+F3)))
*_u8(a,uint32(aw+F3))=uint8(Od)
F4=7
Oe=int32(*_u8(a,uint32(ax+F4)))
*_u8(a,uint32(aw+F4))=uint8(Oe)
F5=8
F6=ax+F5
if F6!=v{aw=aw+F5
ax=F6
goto mg
}
ae:Of= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+12)=Of+bK
o2= *_i32(a,uint32(n)+4)
if uint32(bK)<65536{eV=o2
goto ce
}
*_i32(a,uint32(n)+36)=1
Og= *_i32(a,uint32(n))
*_i32(a,uint32(n)+40)=(o2-Og)>>3
eV=o2
ce: *_i32(a,uint32(eV))=H+3
*_u16(a,uint32(eV)+4)=uint16(bK)
o3=G-3
if uint32(o3)<65536{o6=o3
kj=eV
o7=G
kk=bC
o8=v
kl=H
goto aF
}
F9=o3
o5=eV
Ga=G
Gb=bC
Gc=v
Gd=H
goto dL
af:kg=e-or
oW=oV+8
if uint32(e)<=uint32(i){goto mh
}
if uint32(g8)<=uint32(P){goto mi
}
hz=e-1
oX=oW
kh=g8+Cy
mj:N4=int32(*_u8(a,uint32(hz)))
N5=int32(*_u8(a,uint32(kh)))
if N4!=N5{goto mk
}
FE=1
FF=hz-FE
FG=oX+FE
if uint32(i)<uint32(hz){goto ml
}
mm:G=FG
v=FF+1
H=kg
goto d
i:hH=i
hI=jP
hJ=e+(e-i)>>8+1
hK=bC
goto m
ag:ke=eA-oB
oT=oS+8
if uint32(eA)<=uint32(i){G=oT
v=eA
H=ke
goto d
}
if uint32(hm)<=uint32(P){G=oT
v=eA
H=ke
goto d
}
kf=hm+Cy
oU=oT
hy=e
mn:N2=int32(*_u8(a,uint32(hy)))
N3=int32(*_u8(a,uint32(kf)))
if N2!=N3{goto mo
}
FB=1
FC=hy-FB
FD=oU+FB
if uint32(i)<uint32(hy){goto mp
}
mq:G=FD
v=FC+1
H=ke
goto d
ah:kc=e-av
oQ=oP+4
if uint32(e)<=uint32(i){goto mr
}
if uint32(av)<=uint32(F){goto ms
}
Fx=1
hx=e-Fx
oR=oQ
kd=av-Fx
mt:N0=int32(*_u8(a,uint32(hx)))
N1=int32(*_u8(a,uint32(kd)))
if N0!=N1{goto mu
}
Fy=1
Fz=hx-Fy
FA=oR+Fy
if uint32(i)<uint32(hx){goto mv
}
mw:G=FA
v=Fz+1
H=kc
goto d
mx:oP=int32(uint32(base.I32_ctz(Fn^Fo))>>3)
goto ah
my:oS=int32(uint32(base.I32_ctz(Ej^Ek))>>3)
goto ag
mz:oV=int32(uint32(base.I32_ctz(DB^DC))>>3)
goto af
cf:NY= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+12)=NY+bE
NZ= *_i32(a,uint32(n)+4)
eW=NZ
goto aE
aB:if uint32(g8)<uint32(P){goto cg
}
or=g8+as
QA= *_i64(a,uint32(or))
if QA!=kz{goto cg
}
Dz=8
DA=or+Dz
jY=e+Dz
if uint32(eh)<=uint32(jY){goto mA
}
DB= *_i32(a,uint32(DA))
DC= *_i32(a,uint32(jY))
if DB!=DC{goto mz
}
hg=0
mB:DD=hg+(g8+Cz)
DE=hg+(e+12)
if uint32(eh)<=uint32(DE){goto mC
}
DF=hg+4
DG= *_i32(a,uint32(DD))
DH= *_i32(a,uint32(DE))
if DG==DH{hg=DF
goto mB
}
oV=int32(uint32(base.I32_ctz(DH^DG))>>3)+DF
goto af
dt:jU=jQ+(ej-jR)
goto du
dv:oh=aU
goto dw
mD:bD=int32(uint32(base.I32_ctz(CN^CO))>>3)
goto aD
dx:jV=CL
goto dy
dz:CN= *_i32(a,uint32(g9))
CO= *_i32(a,uint32(aV))
if CN!=CO{goto mD
}
ek=0
mE:CP=ek+(e+9)
if uint32(CM)<=uint32(CP){goto mF
}
CQ=ek+4
CR= *_i32(a,uint32(ek+(jU+8)))
CS= *_i32(a,uint32(CP))
if CR==CS{ek=CQ
goto mE
}
bD=int32(uint32(base.I32_ctz(CS^CR))>>3)+CQ
goto aD
mF:CT=4
ha=g9+ek+CT
el=aV+ek+CT
goto dA
dB:MX=int32(*_u8(a,uint32(oi)))
MY=int32(*_u8(a,uint32(em)))
CV=em+base.B2i32(MX==MY)
goto dC
dD:jW=aV+bD
CW=r-3
if uint32(CW)<=uint32(jW){goto mG
}
CX= *_i32(a,uint32(F))
CY= *_i32(a,uint32(jW))
if CX!=CY{goto mH
}
CZ=4
C0=aV+bD
en=0
mI:C1=C0+CZ+en
if uint32(CW)<=uint32(C1){goto mJ
}
C2=en+4
C3= *_i32(a,uint32(en+(F+CZ)))
C4= *_i32(a,uint32(C1))
if C3==C4{en=C2
goto mI
}
ok=int32(uint32(base.I32_ctz(C3^C4))>>3)+C2
ch:ol=ok+bD
goto dE
mH:ok=int32(uint32(base.I32_ctz(CX^CY))>>3)
goto ch
ai:if uint32(ep)<uint32(r){goto mK
}
C7=ep
mL:ok=C7-jW
goto ch
ci:if uint32(r-1)<=uint32(eo){oj=hb
ep=eo
goto ai
}
MZ=int32(*_u16(a,uint32(hb)))
M0=int32(*_u16(a,uint32(eo)))
if MZ!=M0{oj=hb
ep=eo
goto ai
}
C6=2
oj=hb+C6
ep=eo+C6
goto ai
mG:hb=F
eo=jW
goto ci
mJ:C5=4
hb=F+en+C5
eo=C0+en+C5
goto ci
mK:M1=int32(*_u8(a,uint32(oj)))
M2=int32(*_u8(a,uint32(ep)))
C7=ep+base.B2i32(M1==M2)
goto mL
dF:Qm= *_i64(a,uint32(i))
Qn= *_i64(a,uint32(i)+8)
*_i64(a,uint32(bF)+8)=Qn
*_i64(a,uint32(bF))=Qm
if uint32(bE)<17{goto cf
}
Qo= *_i64(a,uint32(i)+16)
jX= *_i32(a,uint32(n)+12)
Qp= *_i64(a,uint32(i)+24)
*_i64(a,uint32(jX)+24)=Qp
*_i64(a,uint32(jX)+16)=Qo
if uint32(bE)<33{goto cf
}
hd=i+48
eq=jX+32
mM:C8=16
C9=hd-C8
Qq= *_i64(a,uint32(C9))
Qr= *_i64(a,uint32(C9)+8)
*_i64(a,uint32(eq)+8)=Qr
*_i64(a,uint32(eq))=Qq
Qs= *_i64(a,uint32(hd))
Qt= *_i64(a,uint32(hd)+8)
*_i64(a,uint32(eq+24))=Qt
*_i64(a,uint32(eq+C8))=Qs
Da=32
Db=eq+Da
if uint32(Db)<uint32(jX+bE){hd=hd+Da
eq=Db
goto mM
}
goto l
dG:Qu= *_i64(a,uint32(i))
Qv= *_i64(a,uint32(i)+8)
*_i64(a,uint32(bF)+8)=Qv
*_i64(a,uint32(bF))=Qu
Dc=aB-i
Dd=bF+Dc
if 17<=uint32(Dc){goto mN
}
mO:om=Dd
hf=aB
goto dH
mN:er=bF+16
he=i+32
mP:De=16
Df=he-De
Qw= *_i64(a,uint32(Df))
Qx= *_i64(a,uint32(Df)+8)
*_i64(a,uint32(er)+8)=Qx
*_i64(a,uint32(er))=Qw
Qy= *_i64(a,uint32(he))
Qz= *_i64(a,uint32(he)+8)
*_i64(a,uint32(er+24))=Qz
*_i64(a,uint32(er+De))=Qy
Dg=32
Dh=er+Dg
if uint32(Dh)<uint32(Dd){er=Dh
he=he+Dg
goto mP
}
goto mO
dI:on=om
oo=hf
Dk=Dj
mQ:M3=int32(*_u8(a,uint32(oo)))
*_u8(a,uint32(on))=uint8(M3)
op=1
Dl=on+op
Dm=oo+op
Dn=Dk-op
if Dn!=0{on=Dl
oo=Dm
Dk=Dn
goto mQ
}
Do=Dl
Dp=Dm
goto dJ
cg:if(CI^CF)&255!=0{goto aj
}
jZ=int32(uint32(CI)>>8)
if uint32(jZ)<=uint32(oe){goto aj
}
ot=jZ+jQ
QB= *_i64(a,uint32(ot))
if QB!=kz{goto aj
}
DK=8
aW=e+DK
hi=ot+DK
DL=aW+(aU-hi)
if uint32(DL)<uint32(r){goto mR
}
j0=r
mS:DM=j0-3
if uint32(aW)<uint32(DM){goto mT
}
hj=hi
ev=aW
mU:if uint32(j0-1)<=uint32(ev){ou=hj
ew=ev
goto cj
}
Ni=int32(*_u16(a,uint32(hj)))
Nj=int32(*_u16(a,uint32(ev)))
if Ni!=Nj{ou=hj
ew=ev
goto cj
}
DU=2
ou=hj+DU
ew=ev+DU
cj:if uint32(ew)<uint32(j0){goto mV
}
DV=ew
mW:bG=DV-aW
ck:if aU==bG+hi{goto mX
}
D8=bG
mY:D9=D8+8
ox=ei-(jZ+jR)
if uint32(e)<=uint32(i){goto mZ
}
hl=e-1
oy=D9
j2=jZ+CA
m0:Nq=int32(*_u8(a,uint32(hl)))
Nr=int32(*_u8(a,uint32(j2)))
if Nq!=Nr{goto m1
}
Ea=1
Eb=hl-Ea
Ec=oy+Ea
if uint32(i)<uint32(hl){goto m2
}
m3:G=Ec
v=Eb+1
H=ox
goto d
ak:if uint32(et)<uint32(r){goto m4
}
DJ=et
m5:oV=DJ-jY
goto af
cl:if uint32(oc)<=uint32(es){et=es
os=hh
goto ak
}
Ne=int32(*_u16(a,uint32(hh)))
Nf=int32(*_u16(a,uint32(es)))
if Ne!=Nf{et=es
os=hh
goto ak
}
DI=2
et=es+DI
os=hh+DI
goto ak
mA:hh=DA
es=jY
goto cl
mC:hh=DD
es=hg+e+12
goto cl
m4:Ng=int32(*_u8(a,uint32(os)))
Nh=int32(*_u8(a,uint32(et)))
DJ=et+base.B2i32(Ng==Nh)
goto m5
m6:G=oN
v=hv+1
H=ka
goto d
m7:G=oI
v=hs+1
H=oH
goto d
m1:G=oy
v=hl+1
H=ox
goto d
aj:if uint32(P)<uint32(of){goto m8
}
if(CK^CJ)&255!=0{goto i
}
oz=int32(uint32(CK)>>8)
if uint32(oz)<=uint32(oe){goto i
}
Ee=oz+jQ
Nu= *_i32(a,uint32(Ee))
Nv= *_i32(a,uint32(e))
if Nu!=Nv{goto i
}
av=Ee
oA=oz+jR
m9:kA= *_i64(a,uint32(e)+1)
Hl=kA* -3523014627327384477
Ef=g7+base.I32_wrap_i64(int64(uint64(Hl)>>(uint(hO)%64)))<<2
hm= *_i32(a,uint32(Ef))
Eg=base.I32_wrap_i64(int64(uint64(Hl)>>(uint(Hi)%64)))
Eh= *_i32(a,uint32(CB+int32(uint32(Eg)>>6)&67108860))
*_i32(a,uint32(Ef))=og
eA=e+1
if uint32(hm)<uint32(P){goto cm
}
oB=hm+as
QC= *_i64(a,uint32(oB))
if QC!=kA{goto cm
}
Ei=oB+8
j3=e+9
if uint32(eh)<=uint32(j3){goto na
}
Ej= *_i32(a,uint32(Ei))
Ek= *_i32(a,uint32(j3))
if Ej!=Ek{goto my
}
hn=0
nb:El=hn+(hm+Cz)
Em=hn+(e+13)
if uint32(eh)<=uint32(Em){goto nc
}
En=hn+4
Eo= *_i32(a,uint32(El))
Ep= *_i32(a,uint32(Em))
if Eo==Ep{hn=En
goto nb
}
oS=int32(uint32(base.I32_ctz(Eo^Ep))>>3)+En
goto ag
nd:bG=int32(uint32(base.I32_ctz(DN^DO))>>3)
goto ck
mR:j0=DL
goto mS
mT:DN= *_i32(a,uint32(hi))
DO= *_i32(a,uint32(aW))
if DN!=DO{goto nd
}
GV=12
eu=0
ne:DP=eu+(e+GV)
if uint32(DM)<=uint32(DP){goto nf
}
DQ=eu+4
DR= *_i32(a,uint32(eu+(ot+GV)))
DS= *_i32(a,uint32(DP))
if DR==DS{eu=DQ
goto ne
}
bG=int32(uint32(base.I32_ctz(DS^DR))>>3)+DQ
goto ck
nf:DT=4
hj=hi+eu+DT
ev=aW+eu+DT
goto mU
mV:Nk=int32(*_u8(a,uint32(ou)))
Nl=int32(*_u8(a,uint32(ew)))
DV=ew+base.B2i32(Nk==Nl)
goto mW
mX:j1=aW+bG
DW=r-3
if uint32(DW)<=uint32(j1){goto ng
}
DX= *_i32(a,uint32(F))
DY= *_i32(a,uint32(j1))
if DX!=DY{goto nh
}
DZ=4
D0=aW+bG
ex=0
ni:D1=D0+DZ+ex
if uint32(DW)<=uint32(D1){goto nj
}
D2=ex+4
D3= *_i32(a,uint32(ex+(F+DZ)))
D4= *_i32(a,uint32(D1))
if D3==D4{ex=D2
goto ni
}
ow=int32(uint32(base.I32_ctz(D3^D4))>>3)+D2
cn:D8=ow+bG
goto mY
nh:ow=int32(uint32(base.I32_ctz(DX^DY))>>3)
goto cn
al:if uint32(ez)<uint32(r){goto nk
}
D7=ez
nl:ow=D7-j1
goto cn
co:if uint32(r-1)<=uint32(ey){ov=hk
ez=ey
goto al
}
Nm=int32(*_u16(a,uint32(hk)))
Nn=int32(*_u16(a,uint32(ey)))
if Nm!=Nn{ov=hk
ez=ey
goto al
}
D6=2
ov=hk+D6
ez=ey+D6
goto al
ng:hk=F
ey=j1
goto co
nj:D5=4
hk=F+ex+D5
ey=D0+ex+D5
goto co
nk:No=int32(*_u8(a,uint32(ov)))
Np=int32(*_u8(a,uint32(ez)))
D7=ez+base.B2i32(No==Np)
goto nl
mZ:G=D9
v=e
H=ox
goto d
m2:if uint32(jS)<uint32(j2){hl=Eb
oy=Ec
j2=j2-1
goto m0
}
goto m3
m8:Ed=of+as
Ns= *_i32(a,uint32(Ed))
Nt= *_i32(a,uint32(e))
if Ns==Nt{av=Ed
oA=of
goto m9
}
goto i
cm:if(Eh^Eg)&255!=0{goto am
}
j4=int32(uint32(Eh)>>8)
if uint32(j4)<=uint32(oe){goto am
}
oD=j4+jQ
QD= *_i64(a,uint32(oD))
if QD!=kA{goto am
}
aX=e+9
hp=oD+8
Es=aX+(aU-hp)
if uint32(Es)<uint32(r){goto nm
}
j5=r
nn:Et=j5-3
if uint32(aX)<uint32(Et){goto no
}
hq=hp
eE=aX
np:if uint32(j5-1)<=uint32(eE){oE=hq
eF=eE
goto cp
}
NA=int32(*_u16(a,uint32(hq)))
NB=int32(*_u16(a,uint32(eE)))
if NA!=NB{oE=hq
eF=eE
goto cp
}
EB=2
oE=hq+EB
eF=eE+EB
cp:if uint32(eF)<uint32(j5){goto nq
}
EC=eF
nr:bH=EC-aX
cq:if aU==bH+hp{goto ns
}
EP=bH
nt:EQ=EP+8
oH=og-(j4+jR)
if uint32(eA)<=uint32(i){G=EQ
v=eA
H=oH
goto d
}
j7=j4+CA
oI=EQ
hs=e
nu:NI=int32(*_u8(a,uint32(hs)))
NJ=int32(*_u8(a,uint32(j7)))
if NI!=NJ{goto m7
}
ER=1
ES=hs-ER
ET=oI+ER
if uint32(i)<uint32(hs){goto nv
}
nw:G=ET
v=ES+1
H=oH
goto d
an:if uint32(eC)<uint32(r){goto nx
}
Er=eC
ny:oS=Er-j3
goto ag
cr:if uint32(oc)<=uint32(eB){eC=eB
oC=ho
goto an
}
Nw=int32(*_u16(a,uint32(ho)))
Nx=int32(*_u16(a,uint32(eB)))
if Nw!=Nx{eC=eB
oC=ho
goto an
}
Eq=2
eC=eB+Eq
oC=ho+Eq
goto an
na:ho=Ei
eB=j3
goto cr
nc:ho=El
eB=hn+e+13
goto cr
nx:Ny=int32(*_u8(a,uint32(oC)))
Nz=int32(*_u8(a,uint32(eC)))
Er=eC+base.B2i32(Ny==Nz)
goto ny
am:EU=4
bI=av+EU
Z=e+EU
if uint32(oA)<uint32(P){goto nz
}
if uint32(eh)<=uint32(Z){goto nA
}
Fn= *_i32(a,uint32(bI))
Fo=base.I32_wrap_i64(int64(uint64(kA)>>24))
if Fn!=Fo{goto mx
}
Fp=8
eP=0
nB:Fq=eP+(e+Fp)
if uint32(eh)<=uint32(Fq){goto nC
}
Fr=eP+4
Fs= *_i32(a,uint32(eP+(av+Fp)))
Ft= *_i32(a,uint32(Fq))
if Fs==Ft{eP=Fr
goto nB
}
oP=int32(uint32(base.I32_ctz(Fs^Ft))>>3)+Fr
goto ah
nD:bH=int32(uint32(base.I32_ctz(Eu^Ev))>>3)
goto cq
nm:j5=Es
goto nn
no:Eu= *_i32(a,uint32(hp))
Ev= *_i32(a,uint32(aX))
if Eu!=Ev{goto nD
}
eD=0
nE:Ew=eD+(e+13)
if uint32(Et)<=uint32(Ew){goto nF
}
Ex=eD+4
Ey= *_i32(a,uint32(eD+(oD+12)))
Ez= *_i32(a,uint32(Ew))
if Ey==Ez{eD=Ex
goto nE
}
bH=int32(uint32(base.I32_ctz(Ez^Ey))>>3)+Ex
goto cq
nF:EA=4
hq=hp+eD+EA
eE=aX+eD+EA
goto np
nq:NC=int32(*_u8(a,uint32(oE)))
ND=int32(*_u8(a,uint32(eF)))
EC=eF+base.B2i32(NC==ND)
goto nr
ns:j6=aX+bH
ED=r-3
if uint32(ED)<=uint32(j6){goto nG
}
EE= *_i32(a,uint32(F))
EF= *_i32(a,uint32(j6))
if EE!=EF{goto nH
}
EG=4
EH=aX+bH
eG=0
nI:EI=EH+EG+eG
if uint32(ED)<=uint32(EI){goto nJ
}
EJ=eG+4
EK= *_i32(a,uint32(eG+(F+EG)))
EL= *_i32(a,uint32(EI))
if EK==EL{eG=EJ
goto nI
}
oG=int32(uint32(base.I32_ctz(EK^EL))>>3)+EJ
cs:EP=oG+bH
goto nt
nH:oG=int32(uint32(base.I32_ctz(EE^EF))>>3)
goto cs
ao:if uint32(eI)<uint32(r){goto nK
}
EO=eI
nL:oG=EO-j6
goto cs
ct:if uint32(r-1)<=uint32(eH){oF=hr
eI=eH
goto ao
}
NE=int32(*_u16(a,uint32(hr)))
NF=int32(*_u16(a,uint32(eH)))
if NE!=NF{oF=hr
eI=eH
goto ao
}
EN=2
oF=hr+EN
eI=eH+EN
goto ao
nG:hr=F
eH=j6
goto ct
nJ:EM=4
hr=F+eG+EM
eH=EH+eG+EM
goto ct
nK:NG=int32(*_u8(a,uint32(oF)))
NH=int32(*_u8(a,uint32(eI)))
EO=eI+base.B2i32(NG==NH)
goto nL
nv:if uint32(jS)<uint32(j7){j7=j7-1
oI=ET
hs=ES
goto nu
}
goto nw
nz:EV=Z+(aU-bI)
if uint32(EV)<uint32(r){goto nM
}
j8=r
nN:EW=j8-3
if uint32(Z)<uint32(EW){goto nO
}
ht=bI
eK=Z
nP:if uint32(j8-1)<=uint32(eK){oJ=ht
eL=eK
goto cu
}
NK=int32(*_u16(a,uint32(ht)))
NL=int32(*_u16(a,uint32(eK)))
if NK!=NL{oJ=ht
eL=eK
goto cu
}
E4=2
oJ=ht+E4
eL=eK+E4
cu:if uint32(eL)<uint32(j8){goto nQ
}
E5=eL
nR:bJ=E5-Z
cv:if aU==bJ+bI{goto nS
}
Fi=bJ
nT:oM=Fi+4
ka=ei-oA
if uint32(e)<=uint32(i){goto nU
}
if uint32(av)<=uint32(jS){goto nV
}
Fj=1
hv=e-Fj
oN=oM
kb=av-Fj
nW:NS=int32(*_u8(a,uint32(hv)))
NT=int32(*_u8(a,uint32(kb)))
if NS!=NT{goto m6
}
Fk=1
Fl=hv-Fk
Fm=oN+Fk
if uint32(i)<uint32(hv){goto nX
}
nY:G=Fm
v=Fl+1
H=ka
goto d
nZ:bJ=int32(uint32(base.I32_ctz(EX^EY))>>3)
goto cv
nM:j8=EV
goto nN
nO:EX= *_i32(a,uint32(bI))
EY= *_i32(a,uint32(Z))
if EX!=EY{goto nZ
}
GW=8
eJ=0
n0:EZ=eJ+(e+GW)
if uint32(EW)<=uint32(EZ){goto n1
}
E0=eJ+4
E1= *_i32(a,uint32(eJ+(av+GW)))
E2= *_i32(a,uint32(EZ))
if E1==E2{eJ=E0
goto n0
}
bJ=int32(uint32(base.I32_ctz(E2^E1))>>3)+E0
goto cv
n1:E3=4
ht=bI+eJ+E3
eK=Z+eJ+E3
goto nP
nQ:NM=int32(*_u8(a,uint32(oJ)))
NN=int32(*_u8(a,uint32(eL)))
E5=eL+base.B2i32(NM==NN)
goto nR
nS:j9=Z+bJ
E6=r-3
if uint32(E6)<=uint32(j9){goto n2
}
E7= *_i32(a,uint32(F))
E8= *_i32(a,uint32(j9))
if E7!=E8{goto n3
}
E9=4
Fa=Z+bJ
eM=0
n4:Fb=Fa+E9+eM
if uint32(E6)<=uint32(Fb){goto n5
}
Fc=eM+4
Fd= *_i32(a,uint32(eM+(F+E9)))
Fe= *_i32(a,uint32(Fb))
if Fd==Fe{eM=Fc
goto n4
}
oL=int32(uint32(base.I32_ctz(Fd^Fe))>>3)+Fc
cw:Fi=oL+bJ
goto nT
n3:oL=int32(uint32(base.I32_ctz(E7^E8))>>3)
goto cw
ap:if uint32(eO)<uint32(r){goto n6
}
Fh=eO
n7:oL=Fh-j9
goto cw
cx:if uint32(r-1)<=uint32(eN){oK=hu
eO=eN
goto ap
}
NO=int32(*_u16(a,uint32(hu)))
NP=int32(*_u16(a,uint32(eN)))
if NO!=NP{oK=hu
eO=eN
goto ap
}
Fg=2
oK=hu+Fg
eO=eN+Fg
goto ap
n2:hu=F
eN=j9
goto cx
n5:Ff=4
hu=F+eM+Ff
eN=Fa+eM+Ff
goto cx
n6:NQ=int32(*_u8(a,uint32(oK)))
NR=int32(*_u8(a,uint32(eO)))
Fh=eO+base.B2i32(NQ==NR)
goto n7
nU:G=oM
v=e
H=ka
goto d
nV:G=oM
v=e
H=ka
goto d
nX:if uint32(jS)<uint32(kb){hv=Fl
oN=Fm
kb=kb-1
goto nW
}
goto nY
cy:if uint32(oc)<=uint32(eQ){oO=hw
eR=eQ
goto cz
}
NU=int32(*_u16(a,uint32(hw)))
NV=int32(*_u16(a,uint32(eQ)))
if NU!=NV{oO=hw
eR=eQ
goto cz
}
Fv=2
oO=hw+Fv
eR=eQ+Fv
cz:if uint32(eR)<uint32(r){goto n8
}
Fw=eR
n9:oP=Fw-Z
goto ah
nA:hw=bI
eQ=Z
goto cy
nC:Fu=8
hw=eP+av+Fu
eQ=eP+e+Fu
goto cy
n8:NW=int32(*_u8(a,uint32(oO)))
NX=int32(*_u8(a,uint32(eR)))
Fw=eR+base.B2i32(NW==NX)
goto n9
mr:G=oQ
v=e
H=kc
goto d
ms:G=oQ
v=e
H=kc
goto d
mu:G=oR
v=hx+1
H=kc
goto d
mv:if uint32(F)<uint32(kd){hx=Fz
oR=FA
kd=kd-1
goto mt
}
goto mw
mo:G=oU
v=hy+1
H=ke
goto d
mp:if uint32(F)<uint32(kf){kf=kf-1
oU=FD
hy=FC
goto mn
}
goto mq
mh:G=oW
v=e
H=kg
goto d
mi:G=oW
v=e
H=kg
goto d
mk:G=oX
v=hz+1
H=kg
goto d
ml:if uint32(F)<uint32(kh){hz=FF
oX=FG
kh=kh-1
goto mj
}
goto mm
cA:Oh= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+12)=Oh+bK
Oi= *_i32(a,uint32(n)+4)
eV=Oi
goto ce
ma:QE= *_i64(a,uint32(i))
QF= *_i64(a,uint32(i)+8)
*_i64(a,uint32(bL)+8)=QF
*_i64(a,uint32(bL))=QE
if uint32(bK)<17{goto cA
}
QG= *_i64(a,uint32(i)+16)
ki= *_i32(a,uint32(n)+12)
QH= *_i64(a,uint32(i)+24)
*_i64(a,uint32(ki)+24)=QH
*_i64(a,uint32(ki)+16)=QG
if uint32(bK)<33{goto cA
}
hA=i+48
eS=ki+32
oa:FH=16
FI=hA-FH
QI= *_i64(a,uint32(FI))
QJ= *_i64(a,uint32(FI)+8)
*_i64(a,uint32(eS)+8)=QJ
*_i64(a,uint32(eS))=QI
QK= *_i64(a,uint32(hA))
QL= *_i64(a,uint32(hA)+8)
*_i64(a,uint32(eS+24))=QL
*_i64(a,uint32(eS+FH))=QK
FJ=32
FK=eS+FJ
if uint32(FK)<uint32(ki+bK){hA=hA+FJ
eS=FK
goto oa
}
goto ae
mb:QM= *_i64(a,uint32(i))
QN= *_i64(a,uint32(i)+8)
*_i64(a,uint32(bL)+8)=QN
*_i64(a,uint32(bL))=QM
FL=aB-i
FM=bL+FL
if 17<=uint32(FL){goto ob
}
oc:oY=FM
eU=aB
goto mc
ob:eT=bL+16
hB=i+32
od:FN=16
FO=hB-FN
QO= *_i64(a,uint32(FO))
QP= *_i64(a,uint32(FO)+8)
*_i64(a,uint32(eT)+8)=QP
*_i64(a,uint32(eT))=QO
QQ= *_i64(a,uint32(hB))
QR= *_i64(a,uint32(hB)+8)
*_i64(a,uint32(eT+24))=QR
*_i64(a,uint32(eT+FN))=QQ
FP=32
FQ=eT+FP
if uint32(FQ)<uint32(FM){eT=FQ
hB=hB+FP
goto od
}
goto oc
md:FW=oY
FX=eU
goto mf
dM:hH=eX
hI=kk
hJ=eX
hK=kl
goto m
oe:hH=V
hI=hC
hJ=V
hK=km
goto m
aG:goto oe
dO:Gi=MQ
goto dP
dQ:pg=aU
goto dR
of:bM=int32(uint32(base.I32_ctz(Gm^Gn))>>3)
goto aI
dS:kn=Gk
goto dT
dU:Gm= *_i32(a,uint32(hE))
Gn= *_i32(a,uint32(aY))
if Gm!=Gn{goto of
}
GX=8
eZ=0
og:Go=eZ+(V+GX)
if uint32(Gl)<=uint32(Go){goto oh
}
Gp=eZ+4
Gq= *_i32(a,uint32(eZ+(pf+GX)))
Gr= *_i32(a,uint32(Go))
if Gq==Gr{eZ=Gp
goto og
}
bM=int32(uint32(base.I32_ctz(Gr^Gq))>>3)+Gp
goto aI
oh:Gs=4
hF=hE+eZ+Gs
e0=aY+eZ+Gs
goto dV
dW:Op=int32(*_u8(a,uint32(ph)))
Oq=int32(*_u8(a,uint32(e1)))
Gu=e1+base.B2i32(Op==Oq)
goto dX
dY:ko=aY+bM
Gv=r-3
if uint32(Gv)<=uint32(ko){goto oi
}
Gw= *_i32(a,uint32(F))
Gx= *_i32(a,uint32(ko))
if Gw!=Gx{goto oj
}
Gy=4
Gz=aY+bM
e2=0
ok:GA=Gz+Gy+e2
if uint32(Gv)<=uint32(GA){goto ol
}
GB=e2+4
GC= *_i32(a,uint32(e2+(F+Gy)))
GD= *_i32(a,uint32(GA))
if GC==GD{e2=GB
goto ok
}
pj=int32(uint32(base.I32_ctz(GC^GD))>>3)+GB
cB:pk=pj+bM
goto dZ
oj:pj=int32(uint32(base.I32_ctz(Gw^Gx))>>3)
goto cB
aq:if uint32(e4)<uint32(r){goto om
}
GG=e4
on:pj=GG-ko
goto cB
cC:if uint32(r-1)<=uint32(e3){pi=hG
e4=e3
goto aq
}
Or=int32(*_u16(a,uint32(hG)))
Os=int32(*_u16(a,uint32(e3)))
if Or!=Os{pi=hG
e4=e3
goto aq
}
GF=2
pi=hG+GF
e4=e3+GF
goto aq
oi:hG=F
e3=ko
goto cC
ol:GE=4
hG=F+e2+GE
e3=Gz+e2+GE
goto cC
om:Ot=int32(*_u8(a,uint32(pi)))
Ou=int32(*_u8(a,uint32(e4)))
GG=e4+base.B2i32(Ot==Ou)
goto on
d0:QU= *_i64(a,uint32(V))
GH= *_i32(a,uint32(n)+12)
QV= *_i64(a,uint32(V)+8)
*_i64(a,uint32(GH)+8)=QV
*_i64(a,uint32(GH))=QU
Ov= *_i32(a,uint32(n)+4)
e5=Ov
goto d1
d2: *_i32(a,uint32(n)+36)=2
Ox= *_i32(a,uint32(n))
*_i32(a,uint32(n)+40)=(e5-Ox)>>3
goto d3
}
func Fn33453(m*base.Module,l0 int32,l1 int32){a:=m.M
var lT,lU,lV,lW,lX,lY,lZ,l2,eG,l3,eH,l4,eI,a7,eJ,bG int32
var eK,eL,d4,l5,ch,eM,ci,eN,l6,eO,eP,eQ,b,N,O,eR int32
var cj,eS,l7,l8,l9,eT,eU,a8,eV,bH,eW,eX,d5,ma,ck,eY int32
var cl,eZ,mb,e0,e1,e2,c,P,Q,e3,cm,e4,mc,md,me,e5 int32
var e6,a9,e7,bI,e8,e9,d6,mf,cn,fa,co,fb,mg,fc,fd,fe int32
var d,R,S,ff,cp,fg,mh,mi,mj,fh,fi,ba,fj,bJ,fk,fl int32
var d7,mk,cq,fm,cr,fn,ml,fo,fp,fq,e,T,U,fr,cs,fs int32
var mm,mn,mo,ft,fu,bb,fv,bK,fw,fx,d8,mp,ct,fy,cu,fz int32
var mq,fA,fB,fC,f,V,W,fD,cv,fE,mr,ms,mt,fF,fG,bc int32
var fH,bL,fI,fJ,d9,mu,cw,fK,cx,fL,mv,fM,fN,fO,g,X int32
var Y,fP,cy,fQ,mw,mx,my,fR,fS,bd,fT,bM,fU,fV,ea,mz int32
var cz,fW,cA,fX,mA,fY,fZ,f0,h,Z,aa,f1,cB,f2,mB,mC int32
var mD,f3,f4,be,f5,bN,f6,f7,eb,mE,cC,f8,cD,f9,mF,ga int32
var gb,gc,i,ab,ac,gd,cE,ge,mG,mH,mI,gf,gg,bf,gh,bO int32
var gi,gj,ec,mJ,cF,gk,cG,gl,mK,gm,gn,gp,j,ad,ae,gq int32
var cH,gr,mL,mM,mN,gs,gt,bg,gu,bP,gv,gw,ed,mO,cI,gx int32
var cJ,gy,mP,gz,gA,gB,k,af,ag,gC,cK,gD,mQ,mR,mS,gE int32
var gF,bh,gG,bQ,gH,gI,ee,mT,cL,gJ,cM,gK,mU,gL,gM,gN int32
var l,ah,ai,gO,cN,gP,mV,mW,mX,gQ,gR,bi,gS,bR,gT,gU int32
var ef,mY,cO,gV,cP,gW,mZ,gX,gY,gZ,n,aj,ak,g0,cQ,g1 int32
var m0,m1,m2,g2,g3,bj,g4,bS,g5,g6,eg,m3,cR,g7,cS,g8 int32
var m4,g9,ha,hb,o,al,am,hc,cT,hd,m5,m6,m7,he,hf,bk int32
var hg,bT,hh,hi,eh,m8,cU,hj,cV,hk,m9,hl,hm,hn,p,an int32
var ao,ho,cW,hp,na,nb,nc,hq,hr,bl,hs,bU,ht,hu,ei,nd int32
var cX,hv,cY,hw,ne,hx,hy,hz,q,ap,aq,hA,cZ,hB,nf,ng int32
var nh,hC,hD,bm,hE,bV,hF,hG,ej,ni,c0,hH,c1,hI,nj,hJ int32
var hK,hL,r,ar,as,hM,c2,hN,nk,nl,nm,hO,hP,bn,hQ,bW int32
var hR,hS,ek,nn,c3,hT,c4,hU,no,hV,hW,hX,s,at,au,hY int32
var c5,hZ,np,nq,nr,h0,h1,bo,h2,bX,h3,h4,el,ns,c6,h5 int32
var c7,h6,nt,h7,h8,h9,t,av,aw,ia,c8,ib,nu,nv,nw,ic int32
var id,bp,ie,bY,ig,ih,em,nx,c9,ii,da,ij,ny,ik,il,im int32
var u,ax,ay,in,db,io,nz,nA,nB,ip,iq,bq,ir,bZ,is,it int32
var en,nC,dc,iu,dd,iv,nD,iw,ix,iy,v,az,aA,iz,de,iA int32
var nE,nF,nG,iB,iC,nH,nI,iD,br,iE,b0,iF,iG,eo,nJ,df int32
var iH,dg,iI,nK,iJ,iK,iL,w,aB,aC,iM,dh,iN,nL,nM,nN int32
var iO,iP,bs,iQ,b1,iR,iS,ep,nO,di,iT,dj,iU,nP,iV,iW int32
var iX,x,aD,aE,iY,dk,iZ,nQ,nR,nS,i0,i1,bt,i2,b2,i3 int32
var i4,eq,nT,dl,i5,dm,i6,nU,i7,i8,i9,y,aF,aG,ja,dn int32
var jb,nV,nW,nX,jc,jd,bu,je,b3,jf,jg,er,nY,do,jh,dp int32
var ji,nZ,jj,jk,jl,z,aH,aI,jm,dq,jn,n0,n1,n2,jo,jp int32
var bv,jq,b4,jr,js,es,n3,dr,jt,ds,ju,n4,jv,jw,jx,A int32
var aJ,aK,jy,dt,jz,n5,n6,n7,jA,jB,bw,jC,b5,jD,jE,et int32
var n8,du,jF,dv,jG,n9,jH,jI,jJ,B,aL,aM,jK,dw,jL,oa int32
var ob,oc,jM,jN,bx,jO,b6,jP,jQ,eu,od,dx,jR,dy,jS,oe int32
var jT,jU,jV,C,aN,aO,jW,dz,jX,of,og,oh,jY,jZ,by,j0 int32
var b7,j1,j2,ev,oi,dA,j3,dB,j4,oj,j5,j6,j7,D,aP,aQ int32
var j8,dC,j9,ok,ol,om,ka,kb,bz,kc,b8,kd,ke,ew,on,dD int32
var kf,dE,kg,oo,kh,ki,kj,E,aR,aS,kk,dF,kl,op,oq,or int32
var km,kn,bA,ko,b9,kp,kq,ex,os,dG,kr,dH,ks,ot,kt,ku int32
var kv,F,aT,aU,kw,dI,kx,ou,ov,ow,ky,kz,bB,kA,ca,kB int32
var kC,ey,ox,dJ,kD,dK,kE,oy,kF,kG,kH,G,aV,aW,kI,dL int32
var kJ,oz,oA,oB,kK,kL,bC,kM,cb,kN,kO,ez,oC,dM,kP,dN int32
var kQ,oD,kR,kS,kT,H,aX,aY,kU,dO,kV,oE,oF,oG,kW,kX int32
var bD,kY,cc,kZ,k0,eA,oH,dP,k1,dQ,k2,oI,k3,k4,k5,I int32
var aZ,a0,k6,dR,k7,oJ,oK,oL,k8,k9,bE,la,cd,lb,lc,eB int32
var oM,dS,ld,dT,le,oN,lf,lg,lh,J,a1,a2,li,dU,lj,oO int32
var oP,oQ,lk,ll,bF,lm,ce,ln,lo,eC,oR,dV,lp,dW,lq,oS int32
var lr,ls,lt,K,a3,a4,lu,dX,lv,oT,oU,oV,lw,lx,oW,ly int32
var oX,oY,oZ,dY,cf,lz,cg,lA,lB,eD,o0,dZ,lC,d0,lD,o1 int32
var lE,lF,lG,L,a5,a6,lH,eE,o2,lI,lJ,d1,lK,o3,o4,o5 int32
var o6,o7,lL,lM,lN,lO,o8,o9,d2,pa,d3,lP,lQ,eF,pb,pc int32
var pd,pe,pf,lR,pg,lS,ph,pi,pj int32
var pk,pl,pm,pn int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=lU,lX,lZ,l8,md,mi,mn,ms,mx,mC,mH,mM,mR,mW,m1,m6
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=nb,ng,nl,nq,nv,nA,nF,nH,nM,nR,nW,n1,n6,ob,og,ol
_,_,_,_,_,_,_,_,_=oq,ov,oA,oF,oK,oP,oU,o6,ph
lT=2
*_u16(a,uint32(l0)+168)=uint16(lT)
*_i32(a,uint32(l0)+164)=26254004
*_i32(a,uint32(l0))=25882132
lU=Fn34399(m,l0+316)
a=m.M
lV=m.ExcPending
if lV!=0{goto a
}
lW=2
*_u16(a,uint32(l0)+356)=uint16(lW)
*_i32(a,uint32(l0)+352)=26254004
lX=Fn34399(m,l0+492)
a=m.M
lY=m.ExcPending
if lY!=0{goto a
}
lZ=Fn34399(m,l0+528)
a=m.M
l2=m.ExcPending
if l2!=0{goto a
}
eG=492
Fn34404(m,l0+eG,l1+eG)
a=m.M
l3=m.ExcPending
if l3!=0{goto a
}
eH=528
Fn34404(m,l0+eH,l1+eH)
a=m.M
l4=m.ExcPending
if l4!=0{goto a
}
eI= *_i32(a,uint32(l1)+4)
if eI==0{goto as
}
a7= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=a7
eJ=1
if uint32(a7)<=uint32(eJ){goto at
}
bG=a7
au:eK=bG<<6
if 67108863<uint32(a7){goto av
}
eL=eK|4
aw:d4=Fn34278(m,eL)
a=m.M
l5=m.ExcPending
if l5!=0{goto a
}
if d4==0{goto f
}
*_i32(a,uint32(d4))=bG
ch=d4+4
eM=bG&7
if eM!=0{goto ax
}
eQ=ch
ay:if 7<=uint32((bG-1)&67108863){goto az
}
aA: *_i32(a,uint32(l0)+4)=ch
if a7<=0{goto g
}
cj=0
eS=a7
aB:l7= *_i32(a,uint32(l0)+4)
l8=Fn35528(m,l7+cj,cj+eI)
a=m.M
l9=m.ExcPending
if l9!=0{goto a
}
eT=eS-1
if eT!=0{cj=cj- -64
eS=eT
goto aB
}
g:eU= *_i32(a,uint32(l1)+12)
if eU==0{goto aC
}
a8= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=a8
eV=1
if uint32(a8)<=uint32(eV){goto aD
}
bH=a8
aE:eW=bH<<6
if 67108863<uint32(a8){goto aF
}
eX=eW|4
aG:d5=Fn34278(m,eX)
a=m.M
ma=m.ExcPending
if ma!=0{goto a
}
if d5==0{goto h
}
*_i32(a,uint32(d5))=bH
ck=d5+4
eY=bH&7
if eY!=0{goto aH
}
e2=ck
aI:if 7<=uint32((bH-1)&67108863){goto aJ
}
aK: *_i32(a,uint32(l0)+12)=ck
if a8<=0{goto i
}
cm=0
e4=a8
aL:mc= *_i32(a,uint32(l0)+12)
md=Fn35528(m,mc+cm,cm+eU)
a=m.M
me=m.ExcPending
if me!=0{goto a
}
e5=e4-1
if e5!=0{cm=cm- -64
e4=e5
goto aL
}
i:e6= *_i32(a,uint32(l1)+20)
if e6==0{goto aM
}
a9= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+24)=a9
e7=1
if uint32(a9)<=uint32(e7){goto aN
}
bI=a9
aO:e8=bI<<6
if 67108863<uint32(a9){goto aP
}
e9=e8|4
aQ:d6=Fn34278(m,e9)
a=m.M
mf=m.ExcPending
if mf!=0{goto a
}
if d6==0{goto j
}
*_i32(a,uint32(d6))=bI
cn=d6+4
fa=bI&7
if fa!=0{goto aR
}
fe=cn
aS:if 7<=uint32((bI-1)&67108863){goto aT
}
aU: *_i32(a,uint32(l0)+20)=cn
if a9<=0{goto k
}
cp=0
fg=a9
aV:mh= *_i32(a,uint32(l0)+20)
mi=Fn35528(m,mh+cp,cp+e6)
a=m.M
mj=m.ExcPending
if mj!=0{goto a
}
fh=fg-1
if fh!=0{cp=cp- -64
fg=fh
goto aV
}
k:fi= *_i32(a,uint32(l1)+28)
if fi==0{goto aW
}
ba= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+32)=ba
fj=1
if uint32(ba)<=uint32(fj){goto aX
}
bJ=ba
aY:fk=bJ<<6
if 67108863<uint32(ba){goto aZ
}
fl=fk|4
a0:d7=Fn34278(m,fl)
a=m.M
mk=m.ExcPending
if mk!=0{goto a
}
if d7==0{goto l
}
*_i32(a,uint32(d7))=bJ
cq=d7+4
fm=bJ&7
if fm!=0{goto a1
}
fq=cq
a2:if 7<=uint32((bJ-1)&67108863){goto a3
}
a4: *_i32(a,uint32(l0)+28)=cq
if ba<=0{goto m
}
cs=0
fs=ba
a5:mm= *_i32(a,uint32(l0)+28)
mn=Fn35528(m,mm+cs,cs+fi)
a=m.M
mo=m.ExcPending
if mo!=0{goto a
}
ft=fs-1
if ft!=0{cs=cs- -64
fs=ft
goto a5
}
m:fu= *_i32(a,uint32(l1)+36)
if fu==0{goto a6
}
bb= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0)+40)=bb
fv=1
if uint32(bb)<=uint32(fv){goto a7
}
bK=bb
a8:fw=bK<<6
if 67108863<uint32(bb){goto a9
}
fx=fw|4
ba:d8=Fn34278(m,fx)
a=m.M
mp=m.ExcPending
if mp!=0{goto a
}
if d8==0{goto n
}
*_i32(a,uint32(d8))=bK
ct=d8+4
fy=bK&7
if fy!=0{goto bb
}
fC=ct
bc:if 7<=uint32((bK-1)&67108863){goto bd
}
be: *_i32(a,uint32(l0)+36)=ct
if bb<=0{goto o
}
cv=0
fE=bb
bf:mr= *_i32(a,uint32(l0)+36)
ms=Fn35528(m,mr+cv,cv+fu)
a=m.M
mt=m.ExcPending
if mt!=0{goto a
}
fF=fE-1
if fF!=0{cv=cv- -64
fE=fF
goto bf
}
o:fG= *_i32(a,uint32(l1)+44)
if fG==0{goto bg
}
bc= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+48)=bc
fH=1
if uint32(bc)<=uint32(fH){goto bh
}
bL=bc
bi:fI=bL<<6
if 67108863<uint32(bc){goto bj
}
fJ=fI|4
bk:d9=Fn34278(m,fJ)
a=m.M
mu=m.ExcPending
if mu!=0{goto a
}
if d9==0{goto p
}
*_i32(a,uint32(d9))=bL
cw=d9+4
fK=bL&7
if fK!=0{goto bl
}
fO=cw
bm:if 7<=uint32((bL-1)&67108863){goto bn
}
bo: *_i32(a,uint32(l0)+44)=cw
if bc<=0{goto q
}
cy=0
fQ=bc
bp:mw= *_i32(a,uint32(l0)+44)
mx=Fn35528(m,mw+cy,cy+fG)
a=m.M
my=m.ExcPending
if my!=0{goto a
}
fR=fQ-1
if fR!=0{cy=cy- -64
fQ=fR
goto bp
}
q:fS= *_i32(a,uint32(l1)+52)
if fS==0{goto bq
}
bd= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l0)+56)=bd
fT=1
if uint32(bd)<=uint32(fT){goto br
}
bM=bd
bs:fU=bM<<6
if 67108863<uint32(bd){goto bt
}
fV=fU|4
bu:ea=Fn34278(m,fV)
a=m.M
mz=m.ExcPending
if mz!=0{goto a
}
if ea==0{goto r
}
*_i32(a,uint32(ea))=bM
cz=ea+4
fW=bM&7
if fW!=0{goto bv
}
f0=cz
bw:if 7<=uint32((bM-1)&67108863){goto bx
}
by: *_i32(a,uint32(l0)+52)=cz
if bd<=0{goto s
}
cB=0
f2=bd
bz:mB= *_i32(a,uint32(l0)+52)
mC=Fn35528(m,mB+cB,cB+fS)
a=m.M
mD=m.ExcPending
if mD!=0{goto a
}
f3=f2-1
if f3!=0{cB=cB- -64
f2=f3
goto bz
}
s:f4= *_i32(a,uint32(l1)+60)
if f4==0{goto bA
}
be= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+64)=be
f5=1
if uint32(be)<=uint32(f5){goto bB
}
bN=be
bC:f6=bN<<6
if 67108863<uint32(be){goto bD
}
f7=f6|4
bE:eb=Fn34278(m,f7)
a=m.M
mE=m.ExcPending
if mE!=0{goto a
}
if eb==0{goto t
}
*_i32(a,uint32(eb))=bN
cC=eb+4
f8=bN&7
if f8!=0{goto bF
}
gc=cC
bG:if 7<=uint32((bN-1)&67108863){goto bH
}
bI: *_i32(a,uint32(l0)+60)=cC
if be<=0{goto u
}
cE=0
ge=be
bJ:mG= *_i32(a,uint32(l0)+60)
mH=Fn35528(m,mG+cE,cE+f4)
a=m.M
mI=m.ExcPending
if mI!=0{goto a
}
gf=ge-1
if gf!=0{cE=cE- -64
ge=gf
goto bJ
}
u:gg= *_i32(a,uint32(l1)+68)
if gg==0{goto bK
}
bf= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l0)+72)=bf
gh=1
if uint32(bf)<=uint32(gh){goto bL
}
bO=bf
bM:gi=bO<<6
if 67108863<uint32(bf){goto bN
}
gj=gi|4
bO:ec=Fn34278(m,gj)
a=m.M
mJ=m.ExcPending
if mJ!=0{goto a
}
if ec==0{goto v
}
*_i32(a,uint32(ec))=bO
cF=ec+4
gk=bO&7
if gk!=0{goto bP
}
gp=cF
bQ:if 7<=uint32((bO-1)&67108863){goto bR
}
bS: *_i32(a,uint32(l0)+68)=cF
if bf<=0{goto w
}
cH=0
gr=bf
bT:mL= *_i32(a,uint32(l0)+68)
mM=Fn35528(m,mL+cH,cH+gg)
a=m.M
mN=m.ExcPending
if mN!=0{goto a
}
gs=gr-1
if gs!=0{cH=cH- -64
gr=gs
goto bT
}
w:gt= *_i32(a,uint32(l1)+76)
if gt==0{goto bU
}
bg= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l0)+80)=bg
gu=1
if uint32(bg)<=uint32(gu){goto bV
}
bP=bg
bW:gv=bP<<6
if 67108863<uint32(bg){goto bX
}
gw=gv|4
bY:ed=Fn34278(m,gw)
a=m.M
mO=m.ExcPending
if mO!=0{goto a
}
if ed==0{goto x
}
*_i32(a,uint32(ed))=bP
cI=ed+4
gx=bP&7
if gx!=0{goto bZ
}
gB=cI
b0:if 7<=uint32((bP-1)&67108863){goto b1
}
b2: *_i32(a,uint32(l0)+76)=cI
if bg<=0{goto y
}
cK=0
gD=bg
b3:mQ= *_i32(a,uint32(l0)+76)
mR=Fn35528(m,mQ+cK,cK+gt)
a=m.M
mS=m.ExcPending
if mS!=0{goto a
}
gE=gD-1
if gE!=0{cK=cK- -64
gD=gE
goto b3
}
y:gF= *_i32(a,uint32(l1)+84)
if gF==0{goto b4
}
bh= *_i32(a,uint32(l1)+88)
*_i32(a,uint32(l0)+88)=bh
gG=1
if uint32(bh)<=uint32(gG){goto b5
}
bQ=bh
b6:gH=bQ<<6
if 67108863<uint32(bh){goto b7
}
gI=gH|4
b8:ee=Fn34278(m,gI)
a=m.M
mT=m.ExcPending
if mT!=0{goto a
}
if ee==0{goto z
}
*_i32(a,uint32(ee))=bQ
cL=ee+4
gJ=bQ&7
if gJ!=0{goto b9
}
gN=cL
ca:if 7<=uint32((bQ-1)&67108863){goto cb
}
cc: *_i32(a,uint32(l0)+84)=cL
if bh<=0{goto A
}
cN=0
gP=bh
cd:mV= *_i32(a,uint32(l0)+84)
mW=Fn35528(m,mV+cN,cN+gF)
a=m.M
mX=m.ExcPending
if mX!=0{goto a
}
gQ=gP-1
if gQ!=0{cN=cN- -64
gP=gQ
goto cd
}
A:gR= *_i32(a,uint32(l1)+92)
if gR==0{goto ce
}
bi= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(l0)+96)=bi
gS=1
if uint32(bi)<=uint32(gS){goto cf
}
bR=bi
cg:gT=bR<<6
if 67108863<uint32(bi){goto ch
}
gU=gT|4
ci:ef=Fn34278(m,gU)
a=m.M
mY=m.ExcPending
if mY!=0{goto a
}
if ef==0{goto B
}
*_i32(a,uint32(ef))=bR
cO=ef+4
gV=bR&7
if gV!=0{goto cj
}
gZ=cO
ck:if 7<=uint32((bR-1)&67108863){goto cl
}
cm: *_i32(a,uint32(l0)+92)=cO
if bi<=0{goto C
}
cQ=0
g1=bi
cn:m0= *_i32(a,uint32(l0)+92)
m1=Fn35528(m,m0+cQ,cQ+gR)
a=m.M
m2=m.ExcPending
if m2!=0{goto a
}
g2=g1-1
if g2!=0{cQ=cQ- -64
g1=g2
goto cn
}
C:g3= *_i32(a,uint32(l1)+100)
if g3==0{goto co
}
bj= *_i32(a,uint32(l1)+104)
*_i32(a,uint32(l0)+104)=bj
g4=1
if uint32(bj)<=uint32(g4){goto cp
}
bS=bj
cq:g5=bS<<6
if 67108863<uint32(bj){goto cr
}
g6=g5|4
cs:eg=Fn34278(m,g6)
a=m.M
m3=m.ExcPending
if m3!=0{goto a
}
if eg==0{goto D
}
*_i32(a,uint32(eg))=bS
cR=eg+4
g7=bS&7
if g7!=0{goto ct
}
hb=cR
cu:if 7<=uint32((bS-1)&67108863){goto cv
}
cw: *_i32(a,uint32(l0)+100)=cR
if bj<=0{goto E
}
cT=0
hd=bj
cx:m5= *_i32(a,uint32(l0)+100)
m6=Fn35528(m,m5+cT,cT+g3)
a=m.M
m7=m.ExcPending
if m7!=0{goto a
}
he=hd-1
if he!=0{cT=cT- -64
hd=he
goto cx
}
E:hf= *_i32(a,uint32(l1)+108)
if hf==0{goto cy
}
bk= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(l0)+112)=bk
hg=1
if uint32(bk)<=uint32(hg){goto cz
}
bT=bk
cA:hh=bT<<6
if 67108863<uint32(bk){goto cB
}
hi=hh|4
cC:eh=Fn34278(m,hi)
a=m.M
m8=m.ExcPending
if m8!=0{goto a
}
if eh==0{goto F
}
*_i32(a,uint32(eh))=bT
cU=eh+4
hj=bT&7
if hj!=0{goto cD
}
hn=cU
cE:if 7<=uint32((bT-1)&67108863){goto cF
}
cG: *_i32(a,uint32(l0)+108)=cU
if bk<=0{goto G
}
cW=0
hp=bk
cH:na= *_i32(a,uint32(l0)+108)
nb=Fn35528(m,na+cW,cW+hf)
a=m.M
nc=m.ExcPending
if nc!=0{goto a
}
hq=hp-1
if hq!=0{cW=cW- -64
hp=hq
goto cH
}
G:hr= *_i32(a,uint32(l1)+116)
if hr==0{goto cI
}
bl= *_i32(a,uint32(l1)+120)
*_i32(a,uint32(l0)+120)=bl
hs=1
if uint32(bl)<=uint32(hs){goto cJ
}
bU=bl
cK:ht=bU<<6
if 67108863<uint32(bl){goto cL
}
hu=ht|4
cM:ei=Fn34278(m,hu)
a=m.M
nd=m.ExcPending
if nd!=0{goto a
}
if ei==0{goto H
}
*_i32(a,uint32(ei))=bU
cX=ei+4
hv=bU&7
if hv!=0{goto cN
}
hz=cX
cO:if 7<=uint32((bU-1)&67108863){goto cP
}
cQ: *_i32(a,uint32(l0)+116)=cX
if bl<=0{goto I
}
cZ=0
hB=bl
cR:nf= *_i32(a,uint32(l0)+116)
ng=Fn35528(m,nf+cZ,cZ+hr)
a=m.M
nh=m.ExcPending
if nh!=0{goto a
}
hC=hB-1
if hC!=0{cZ=cZ- -64
hB=hC
goto cR
}
I:hD= *_i32(a,uint32(l1)+124)
if hD==0{goto cS
}
bm= *_i32(a,uint32(l1)+128)
*_i32(a,uint32(l0)+128)=bm
hE=1
if uint32(bm)<=uint32(hE){goto cT
}
bV=bm
cU:hF=bV<<6
if 67108863<uint32(bm){goto cV
}
hG=hF|4
cW:ej=Fn34278(m,hG)
a=m.M
ni=m.ExcPending
if ni!=0{goto a
}
if ej==0{goto J
}
*_i32(a,uint32(ej))=bV
c0=ej+4
hH=bV&7
if hH!=0{goto cX
}
hL=c0
cY:if 7<=uint32((bV-1)&67108863){goto cZ
}
c0: *_i32(a,uint32(l0)+124)=c0
if bm<=0{goto K
}
c2=0
hN=bm
c1:nk= *_i32(a,uint32(l0)+124)
nl=Fn35528(m,nk+c2,c2+hD)
a=m.M
nm=m.ExcPending
if nm!=0{goto a
}
hO=hN-1
if hO!=0{c2=c2- -64
hN=hO
goto c1
}
K:hP= *_i32(a,uint32(l1)+132)
if hP==0{goto c2
}
bn= *_i32(a,uint32(l1)+136)
*_i32(a,uint32(l0)+136)=bn
hQ=1
if uint32(bn)<=uint32(hQ){goto c3
}
bW=bn
c4:hR=bW<<6
if 67108863<uint32(bn){goto c5
}
hS=hR|4
c6:ek=Fn34278(m,hS)
a=m.M
nn=m.ExcPending
if nn!=0{goto a
}
if ek==0{goto L
}
*_i32(a,uint32(ek))=bW
c3=ek+4
hT=bW&7
if hT!=0{goto c7
}
hX=c3
c8:if 7<=uint32((bW-1)&67108863){goto c9
}
da: *_i32(a,uint32(l0)+132)=c3
if bn<=0{goto M
}
c5=0
hZ=bn
db:np= *_i32(a,uint32(l0)+132)
nq=Fn35528(m,np+c5,c5+hP)
a=m.M
nr=m.ExcPending
if nr!=0{goto a
}
h0=hZ-1
if h0!=0{c5=c5- -64
hZ=h0
goto db
}
M:h1= *_i32(a,uint32(l1)+140)
if h1==0{goto dc
}
bo= *_i32(a,uint32(l1)+144)
*_i32(a,uint32(l0)+144)=bo
h2=1
if uint32(bo)<=uint32(h2){goto dd
}
bX=bo
de:h3=bX<<6
if 67108863<uint32(bo){goto df
}
h4=h3|4
dg:el=Fn34278(m,h4)
a=m.M
ns=m.ExcPending
if ns!=0{goto a
}
if el==0{goto N
}
*_i32(a,uint32(el))=bX
c6=el+4
h5=bX&7
if h5!=0{goto dh
}
h9=c6
di:if 7<=uint32((bX-1)&67108863){goto dj
}
dk: *_i32(a,uint32(l0)+140)=c6
if bo<=0{goto O
}
c8=0
ib=bo
dl:nu= *_i32(a,uint32(l0)+140)
nv=Fn35528(m,nu+c8,c8+h1)
a=m.M
nw=m.ExcPending
if nw!=0{goto a
}
ic=ib-1
if ic!=0{c8=c8- -64
ib=ic
goto dl
}
O:id= *_i32(a,uint32(l1)+148)
if id==0{goto dm
}
bp= *_i32(a,uint32(l1)+152)
*_i32(a,uint32(l0)+152)=bp
ie=1
if uint32(bp)<=uint32(ie){goto dn
}
bY=bp
do:ig=bY<<6
if 67108863<uint32(bp){goto dp
}
ih=ig|4
dq:em=Fn34278(m,ih)
a=m.M
nx=m.ExcPending
if nx!=0{goto a
}
if em==0{goto P
}
*_i32(a,uint32(em))=bY
c9=em+4
ii=bY&7
if ii!=0{goto dr
}
im=c9
ds:if 7<=uint32((bY-1)&67108863){goto dt
}
du: *_i32(a,uint32(l0)+148)=c9
if bp<=0{goto Q
}
db=0
io=bp
dv:nz= *_i32(a,uint32(l0)+148)
nA=Fn35528(m,nz+db,db+id)
a=m.M
nB=m.ExcPending
if nB!=0{goto a
}
ip=io-1
if ip!=0{db=db- -64
io=ip
goto dv
}
Q:iq= *_i32(a,uint32(l1)+156)
if iq==0{goto dw
}
bq= *_i32(a,uint32(l1)+160)
*_i32(a,uint32(l0)+160)=bq
ir=1
if uint32(bq)<=uint32(ir){goto dx
}
bZ=bq
dy:is=bZ<<6
if 67108863<uint32(bq){goto dz
}
it=is|4
dA:en=Fn34278(m,it)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
if en==0{goto R
}
*_i32(a,uint32(en))=bZ
dc=en+4
iu=bZ&7
if iu!=0{goto dB
}
iy=dc
dC:if 7<=uint32((bZ-1)&67108863){goto dD
}
dE: *_i32(a,uint32(l0)+156)=dc
if bq<=0{goto S
}
de=0
iA=bq
dF:nE= *_i32(a,uint32(l0)+156)
nF=Fn35528(m,nE+de,de+iq)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
iB=iA-1
if iB!=0{de=de- -64
iA=iB
goto dF
}
S:iC=164
nH=Fn35528(m,l0+iC,l1+iC)
a=m.M
nI=m.ExcPending
if nI!=0{goto a
}
iD= *_i32(a,uint32(l1)+228)
if iD==0{goto dG
}
br= *_i32(a,uint32(l1)+232)
*_i32(a,uint32(l0)+232)=br
iE=1
if uint32(br)<=uint32(iE){goto dH
}
b0=br
dI:iF=b0<<6
if 67108863<uint32(br){goto dJ
}
iG=iF|4
dK:eo=Fn34278(m,iG)
a=m.M
nJ=m.ExcPending
if nJ!=0{goto a
}
if eo==0{goto T
}
*_i32(a,uint32(eo))=b0
df=eo+4
iH=b0&7
if iH!=0{goto dL
}
iL=df
dM:if 7<=uint32((b0-1)&67108863){goto dN
}
dO: *_i32(a,uint32(l0)+228)=df
if br<=0{goto U
}
dh=0
iN=br
dP:nL= *_i32(a,uint32(l0)+228)
nM=Fn35528(m,nL+dh,dh+iD)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
iO=iN-1
if iO!=0{dh=dh- -64
iN=iO
goto dP
}
U:iP= *_i32(a,uint32(l1)+236)
if iP==0{goto dQ
}
bs= *_i32(a,uint32(l1)+240)
*_i32(a,uint32(l0)+240)=bs
iQ=1
if uint32(bs)<=uint32(iQ){goto dR
}
b1=bs
dS:iR=b1<<6
if 67108863<uint32(bs){goto dT
}
iS=iR|4
dU:ep=Fn34278(m,iS)
a=m.M
nO=m.ExcPending
if nO!=0{goto a
}
if ep==0{goto V
}
*_i32(a,uint32(ep))=b1
di=ep+4
iT=b1&7
if iT!=0{goto dV
}
iX=di
dW:if 7<=uint32((b1-1)&67108863){goto dX
}
dY: *_i32(a,uint32(l0)+236)=di
if bs<=0{goto W
}
dk=0
iZ=bs
dZ:nQ= *_i32(a,uint32(l0)+236)
nR=Fn35528(m,nQ+dk,dk+iP)
a=m.M
nS=m.ExcPending
if nS!=0{goto a
}
i0=iZ-1
if i0!=0{dk=dk- -64
iZ=i0
goto dZ
}
W:i1= *_i32(a,uint32(l1)+244)
if i1==0{goto d0
}
bt= *_i32(a,uint32(l1)+248)
*_i32(a,uint32(l0)+248)=bt
i2=1
if uint32(bt)<=uint32(i2){goto d1
}
b2=bt
d2:i3=b2<<6
if 67108863<uint32(bt){goto d3
}
i4=i3|4
d4:eq=Fn34278(m,i4)
a=m.M
nT=m.ExcPending
if nT!=0{goto a
}
if eq==0{goto X
}
*_i32(a,uint32(eq))=b2
dl=eq+4
i5=b2&7
if i5!=0{goto d5
}
i9=dl
d6:if 7<=uint32((b2-1)&67108863){goto d7
}
d8: *_i32(a,uint32(l0)+244)=dl
if bt<=0{goto Y
}
dn=0
jb=bt
d9:nV= *_i32(a,uint32(l0)+244)
nW=Fn35528(m,nV+dn,dn+i1)
a=m.M
nX=m.ExcPending
if nX!=0{goto a
}
jc=jb-1
if jc!=0{dn=dn- -64
jb=jc
goto d9
}
Y:jd= *_i32(a,uint32(l1)+252)
if jd==0{goto ea
}
bu= *_i32(a,uint32(l1)+256)
*_i32(a,uint32(l0)+256)=bu
je=1
if uint32(bu)<=uint32(je){goto eb
}
b3=bu
ec:jf=b3<<6
if 67108863<uint32(bu){goto ed
}
jg=jf|4
ee:er=Fn34278(m,jg)
a=m.M
nY=m.ExcPending
if nY!=0{goto a
}
if er==0{goto Z
}
*_i32(a,uint32(er))=b3
do=er+4
jh=b3&7
if jh!=0{goto ef
}
jl=do
eg:if 7<=uint32((b3-1)&67108863){goto eh
}
ei: *_i32(a,uint32(l0)+252)=do
if bu<=0{goto aa
}
dq=0
jn=bu
ej:n0= *_i32(a,uint32(l0)+252)
n1=Fn35528(m,n0+dq,dq+jd)
a=m.M
n2=m.ExcPending
if n2!=0{goto a
}
jo=jn-1
if jo!=0{dq=dq- -64
jn=jo
goto ej
}
aa:jp= *_i32(a,uint32(l1)+260)
if jp==0{goto ek
}
bv= *_i32(a,uint32(l1)+264)
*_i32(a,uint32(l0)+264)=bv
jq=1
if uint32(bv)<=uint32(jq){goto el
}
b4=bv
em:jr=b4<<6
if 67108863<uint32(bv){goto en
}
js=jr|4
eo:es=Fn34278(m,js)
a=m.M
n3=m.ExcPending
if n3!=0{goto a
}
if es==0{goto ab
}
*_i32(a,uint32(es))=b4
dr=es+4
jt=b4&7
if jt!=0{goto ep
}
jx=dr
eq:if 7<=uint32((b4-1)&67108863){goto er
}
es: *_i32(a,uint32(l0)+260)=dr
if bv<=0{goto ac
}
dt=0
jz=bv
et:n5= *_i32(a,uint32(l0)+260)
n6=Fn35528(m,n5+dt,dt+jp)
a=m.M
n7=m.ExcPending
if n7!=0{goto a
}
jA=jz-1
if jA!=0{dt=dt- -64
jz=jA
goto et
}
ac:jB= *_i32(a,uint32(l1)+268)
if jB==0{goto eu
}
bw= *_i32(a,uint32(l1)+272)
*_i32(a,uint32(l0)+272)=bw
jC=1
if uint32(bw)<=uint32(jC){goto ev
}
b5=bw
ew:jD=b5<<6
if 67108863<uint32(bw){goto ex
}
jE=jD|4
ey:et=Fn34278(m,jE)
a=m.M
n8=m.ExcPending
if n8!=0{goto a
}
if et==0{goto ad
}
*_i32(a,uint32(et))=b5
du=et+4
jF=b5&7
if jF!=0{goto ez
}
jJ=du
eA:if 7<=uint32((b5-1)&67108863){goto eB
}
eC: *_i32(a,uint32(l0)+268)=du
if bw<=0{goto ae
}
dw=0
jL=bw
eD:oa= *_i32(a,uint32(l0)+268)
ob=Fn35528(m,oa+dw,dw+jB)
a=m.M
oc=m.ExcPending
if oc!=0{goto a
}
jM=jL-1
if jM!=0{dw=dw- -64
jL=jM
goto eD
}
ae:jN= *_i32(a,uint32(l1)+452)
if jN==0{goto eE
}
bx= *_i32(a,uint32(l1)+456)
*_i32(a,uint32(l0)+456)=bx
jO=1
if uint32(bx)<=uint32(jO){goto eF
}
b6=bx
eG:jP=b6<<6
if 67108863<uint32(bx){goto eH
}
jQ=jP|4
eI:eu=Fn34278(m,jQ)
a=m.M
od=m.ExcPending
if od!=0{goto a
}
if eu==0{goto af
}
*_i32(a,uint32(eu))=b6
dx=eu+4
jR=b6&7
if jR!=0{goto eJ
}
jV=dx
eK:if 7<=uint32((b6-1)&67108863){goto eL
}
eM: *_i32(a,uint32(l0)+452)=dx
if bx<=0{goto ag
}
dz=0
jX=bx
eN:of= *_i32(a,uint32(l0)+452)
og=Fn35528(m,of+dz,dz+jN)
a=m.M
oh=m.ExcPending
if oh!=0{goto a
}
jY=jX-1
if jY!=0{dz=dz- -64
jX=jY
goto eN
}
ag:jZ= *_i32(a,uint32(l1)+460)
if jZ==0{goto eO
}
by= *_i32(a,uint32(l1)+464)
*_i32(a,uint32(l0)+464)=by
j0=1
if uint32(by)<=uint32(j0){goto eP
}
b7=by
eQ:j1=b7<<6
if 67108863<uint32(by){goto eR
}
j2=j1|4
eS:ev=Fn34278(m,j2)
a=m.M
oi=m.ExcPending
if oi!=0{goto a
}
if ev==0{goto ah
}
*_i32(a,uint32(ev))=b7
dA=ev+4
j3=b7&7
if j3!=0{goto eT
}
j7=dA
eU:if 7<=uint32((b7-1)&67108863){goto eV
}
eW: *_i32(a,uint32(l0)+460)=dA
if by<=0{goto ai
}
dC=0
j9=by
eX:ok= *_i32(a,uint32(l0)+460)
ol=Fn35528(m,ok+dC,dC+jZ)
a=m.M
om=m.ExcPending
if om!=0{goto a
}
ka=j9-1
if ka!=0{dC=dC- -64
j9=ka
goto eX
}
ai:kb= *_i32(a,uint32(l1)+444)
if kb==0{goto eY
}
bz= *_i32(a,uint32(l1)+448)
*_i32(a,uint32(l0)+448)=bz
kc=1
if uint32(bz)<=uint32(kc){goto eZ
}
b8=bz
e0:kd=b8<<6
if 67108863<uint32(bz){goto e1
}
ke=kd|4
e2:ew=Fn34278(m,ke)
a=m.M
on=m.ExcPending
if on!=0{goto a
}
if ew==0{goto aj
}
*_i32(a,uint32(ew))=b8
dD=ew+4
kf=b8&7
if kf!=0{goto e3
}
kj=dD
e4:if 7<=uint32((b8-1)&67108863){goto e5
}
e6: *_i32(a,uint32(l0)+444)=dD
if bz<=0{goto ak
}
dF=0
kl=bz
e7:op= *_i32(a,uint32(l0)+444)
oq=Fn35528(m,op+dF,dF+kb)
a=m.M
or=m.ExcPending
if or!=0{goto a
}
km=kl-1
if km!=0{dF=dF- -64
kl=km
goto e7
}
ak:kn= *_i32(a,uint32(l1)+476)
if kn==0{goto e8
}
bA= *_i32(a,uint32(l1)+480)
*_i32(a,uint32(l0)+480)=bA
ko=1
if uint32(bA)<=uint32(ko){goto e9
}
b9=bA
fa:kp=b9<<6
if 67108863<uint32(bA){goto fb
}
kq=kp|4
fc:ex=Fn34278(m,kq)
a=m.M
os=m.ExcPending
if os!=0{goto a
}
if ex==0{goto al
}
*_i32(a,uint32(ex))=b9
dG=ex+4
kr=b9&7
if kr!=0{goto fd
}
kv=dG
fe:if 7<=uint32((b9-1)&67108863){goto ff
}
fg: *_i32(a,uint32(l0)+476)=dG
if bA<=0{goto am
}
dI=0
kx=bA
fh:ou= *_i32(a,uint32(l0)+476)
ov=Fn35528(m,ou+dI,dI+kn)
a=m.M
ow=m.ExcPending
if ow!=0{goto a
}
ky=kx-1
if ky!=0{dI=dI- -64
kx=ky
goto fh
}
am:kz= *_i32(a,uint32(l1)+484)
if kz==0{goto fi
}
bB= *_i32(a,uint32(l1)+488)
*_i32(a,uint32(l0)+488)=bB
kA=1
if uint32(bB)<=uint32(kA){goto fj
}
ca=bB
fk:kB=ca<<6
if 67108863<uint32(bB){goto fl
}
kC=kB|4
fm:ey=Fn34278(m,kC)
a=m.M
ox=m.ExcPending
if ox!=0{goto a
}
if ey==0{goto an
}
*_i32(a,uint32(ey))=ca
dJ=ey+4
kD=ca&7
if kD!=0{goto fn
}
kH=dJ
fo:if 7<=uint32((ca-1)&67108863){goto fp
}
fq: *_i32(a,uint32(l0)+484)=dJ
if bB<=0{goto ao
}
dL=0
kJ=bB
fr:oz= *_i32(a,uint32(l0)+484)
oA=Fn35528(m,oz+dL,dL+kz)
a=m.M
oB=m.ExcPending
if oB!=0{goto a
}
kK=kJ-1
if kK!=0{dL=dL- -64
kJ=kK
goto fr
}
ao:kL= *_i32(a,uint32(l1)+468)
if kL==0{goto fs
}
bC= *_i32(a,uint32(l1)+472)
*_i32(a,uint32(l0)+472)=bC
kM=1
if uint32(bC)<=uint32(kM){goto ft
}
cb=bC
fu:kN=cb<<6
if 67108863<uint32(bC){goto fv
}
kO=kN|4
fw:ez=Fn34278(m,kO)
a=m.M
oC=m.ExcPending
if oC!=0{goto a
}
if ez==0{goto ap
}
*_i32(a,uint32(ez))=cb
dM=ez+4
kP=cb&7
if kP!=0{goto fx
}
kT=dM
fy:if 7<=uint32((cb-1)&67108863){goto fz
}
fA: *_i32(a,uint32(l0)+468)=dM
if bC<=0{goto aq
}
dO=0
kV=bC
fB:oE= *_i32(a,uint32(l0)+468)
oF=Fn35528(m,oE+dO,dO+kL)
a=m.M
oG=m.ExcPending
if oG!=0{goto a
}
kW=kV-1
if kW!=0{dO=dO- -64
kV=kW
goto fB
}
aq:kX= *_i32(a,uint32(l1)+276)
if kX!=0{goto fC
}
*_i64(a,uint32(l0)+276)=0
b:k9= *_i32(a,uint32(l1)+284)
if k9!=0{goto fD
}
*_i64(a,uint32(l0)+284)=0
c:ll= *_i32(a,uint32(l1)+292)
if ll!=0{goto fE
}
*_i64(a,uint32(l0)+292)=0
d:lx= *_i32(a,uint32(l1)+300)
if lx!=0{goto fF
}
*_i32(a,uint32(l0)+300)=0
*_i64(a,uint32(l0)+308)=0
fG:lR=316
Fn34404(m,l0+lR,l1+lR)
a=m.M
pg=m.ExcPending
if pg!=0{goto a
}
*_i32(a,uint32(l0)+304)=0
lS=352
ph=Fn35528(m,l0+lS,l1+lS)
a=m.M
pi=m.ExcPending
if pi==0{pj= *_i32(a,uint32(l1)+440)
*_i32(a,uint32(l0)+440)=pj
pl= *_i64(a,uint32(l1)+432)
*_i64(a,uint32(l0)+432)=pl
pm= *_i64(a,uint32(l1)+424)
*_i64(a,uint32(l0)+424)=pm
pn= *_i64(a,uint32(l1)+416)
*_i64(a,uint32(l0)+416)=pn
return
}
a:return
f: *_i32(a,uint32(l0)+4)=0
goto g
as: *_i32(a,uint32(l0)+8)=0
goto f
at:bG=eJ
goto au
av:eL= -1
goto aw
ax:ci=ch
eN=eM
fH:l6=2
*_u16(a,uint32(ci+4))=uint16(l6)
*_i32(a,uint32(ci))=26254004
eO=ci- -64
eP=eN-1
if eP!=0{ci=eO
eN=eP
goto fH
}
eQ=eO
goto ay
az:b=eQ
fI:N=2
*_u16(a,uint32(b+452))=uint16(N)
O=26254004
*_i32(a,uint32(b+448))=O
*_u16(a,uint32(b+388))=uint16(N)
*_i32(a,uint32(b+384))=O
*_u16(a,uint32(b+324))=uint16(N)
*_i32(a,uint32(b+320))=O
*_u16(a,uint32(b+260))=uint16(N)
*_i32(a,uint32(b+256))=O
*_u16(a,uint32(b+196))=uint16(N)
*_i32(a,uint32(b+192))=O
*_u16(a,uint32(b+132))=uint16(N)
*_i32(a,uint32(b+128))=O
*_u16(a,uint32(b+68))=uint16(N)
*_i32(a,uint32(b- -64))=O
*_u16(a,uint32(b+4))=uint16(N)
*_i32(a,uint32(b))=O
eR=b+512
if eR!=ch+eK{b=eR
goto fI
}
goto aA
h: *_i32(a,uint32(l0)+12)=0
goto i
aC: *_i32(a,uint32(l0)+16)=0
goto h
aD:bH=eV
goto aE
aF:eX= -1
goto aG
aH:cl=ck
eZ=eY
fJ:mb=2
*_u16(a,uint32(cl+4))=uint16(mb)
*_i32(a,uint32(cl))=26254004
e0=cl- -64
e1=eZ-1
if e1!=0{cl=e0
eZ=e1
goto fJ
}
e2=e0
goto aI
aJ:c=e2
fK:P=2
*_u16(a,uint32(c+452))=uint16(P)
Q=26254004
*_i32(a,uint32(c+448))=Q
*_u16(a,uint32(c+388))=uint16(P)
*_i32(a,uint32(c+384))=Q
*_u16(a,uint32(c+324))=uint16(P)
*_i32(a,uint32(c+320))=Q
*_u16(a,uint32(c+260))=uint16(P)
*_i32(a,uint32(c+256))=Q
*_u16(a,uint32(c+196))=uint16(P)
*_i32(a,uint32(c+192))=Q
*_u16(a,uint32(c+132))=uint16(P)
*_i32(a,uint32(c+128))=Q
*_u16(a,uint32(c+68))=uint16(P)
*_i32(a,uint32(c- -64))=Q
*_u16(a,uint32(c+4))=uint16(P)
*_i32(a,uint32(c))=Q
e3=c+512
if e3!=ck+eW{c=e3
goto fK
}
goto aK
j: *_i32(a,uint32(l0)+20)=0
goto k
aM: *_i32(a,uint32(l0)+24)=0
goto j
aN:bI=e7
goto aO
aP:e9= -1
goto aQ
aR:co=cn
fb=fa
fL:mg=2
*_u16(a,uint32(co+4))=uint16(mg)
*_i32(a,uint32(co))=26254004
fc=co- -64
fd=fb-1
if fd!=0{co=fc
fb=fd
goto fL
}
fe=fc
goto aS
aT:d=fe
fM:R=2
*_u16(a,uint32(d+452))=uint16(R)
S=26254004
*_i32(a,uint32(d+448))=S
*_u16(a,uint32(d+388))=uint16(R)
*_i32(a,uint32(d+384))=S
*_u16(a,uint32(d+324))=uint16(R)
*_i32(a,uint32(d+320))=S
*_u16(a,uint32(d+260))=uint16(R)
*_i32(a,uint32(d+256))=S
*_u16(a,uint32(d+196))=uint16(R)
*_i32(a,uint32(d+192))=S
*_u16(a,uint32(d+132))=uint16(R)
*_i32(a,uint32(d+128))=S
*_u16(a,uint32(d+68))=uint16(R)
*_i32(a,uint32(d- -64))=S
*_u16(a,uint32(d+4))=uint16(R)
*_i32(a,uint32(d))=S
ff=d+512
if ff!=cn+e8{d=ff
goto fM
}
goto aU
l: *_i32(a,uint32(l0)+28)=0
goto m
aW: *_i32(a,uint32(l0)+32)=0
goto l
aX:bJ=fj
goto aY
aZ:fl= -1
goto a0
a1:cr=cq
fn=fm
fN:ml=2
*_u16(a,uint32(cr+4))=uint16(ml)
*_i32(a,uint32(cr))=26254004
fo=cr- -64
fp=fn-1
if fp!=0{cr=fo
fn=fp
goto fN
}
fq=fo
goto a2
a3:e=fq
fO:T=2
*_u16(a,uint32(e+452))=uint16(T)
U=26254004
*_i32(a,uint32(e+448))=U
*_u16(a,uint32(e+388))=uint16(T)
*_i32(a,uint32(e+384))=U
*_u16(a,uint32(e+324))=uint16(T)
*_i32(a,uint32(e+320))=U
*_u16(a,uint32(e+260))=uint16(T)
*_i32(a,uint32(e+256))=U
*_u16(a,uint32(e+196))=uint16(T)
*_i32(a,uint32(e+192))=U
*_u16(a,uint32(e+132))=uint16(T)
*_i32(a,uint32(e+128))=U
*_u16(a,uint32(e+68))=uint16(T)
*_i32(a,uint32(e- -64))=U
*_u16(a,uint32(e+4))=uint16(T)
*_i32(a,uint32(e))=U
fr=e+512
if fr!=cq+fk{e=fr
goto fO
}
goto a4
n: *_i32(a,uint32(l0)+36)=0
goto o
a6: *_i32(a,uint32(l0)+40)=0
goto n
a7:bK=fv
goto a8
a9:fx= -1
goto ba
bb:cu=ct
fz=fy
fP:mq=2
*_u16(a,uint32(cu+4))=uint16(mq)
*_i32(a,uint32(cu))=26254004
fA=cu- -64
fB=fz-1
if fB!=0{cu=fA
fz=fB
goto fP
}
fC=fA
goto bc
bd:f=fC
fQ:V=2
*_u16(a,uint32(f+452))=uint16(V)
W=26254004
*_i32(a,uint32(f+448))=W
*_u16(a,uint32(f+388))=uint16(V)
*_i32(a,uint32(f+384))=W
*_u16(a,uint32(f+324))=uint16(V)
*_i32(a,uint32(f+320))=W
*_u16(a,uint32(f+260))=uint16(V)
*_i32(a,uint32(f+256))=W
*_u16(a,uint32(f+196))=uint16(V)
*_i32(a,uint32(f+192))=W
*_u16(a,uint32(f+132))=uint16(V)
*_i32(a,uint32(f+128))=W
*_u16(a,uint32(f+68))=uint16(V)
*_i32(a,uint32(f- -64))=W
*_u16(a,uint32(f+4))=uint16(V)
*_i32(a,uint32(f))=W
fD=f+512
if fD!=ct+fw{f=fD
goto fQ
}
goto be
p: *_i32(a,uint32(l0)+44)=0
goto q
bg: *_i32(a,uint32(l0)+48)=0
goto p
bh:bL=fH
goto bi
bj:fJ= -1
goto bk
bl:cx=cw
fL=fK
fR:mv=2
*_u16(a,uint32(cx+4))=uint16(mv)
*_i32(a,uint32(cx))=26254004
fM=cx- -64
fN=fL-1
if fN!=0{cx=fM
fL=fN
goto fR
}
fO=fM
goto bm
bn:g=fO
fS:X=2
*_u16(a,uint32(g+452))=uint16(X)
Y=26254004
*_i32(a,uint32(g+448))=Y
*_u16(a,uint32(g+388))=uint16(X)
*_i32(a,uint32(g+384))=Y
*_u16(a,uint32(g+324))=uint16(X)
*_i32(a,uint32(g+320))=Y
*_u16(a,uint32(g+260))=uint16(X)
*_i32(a,uint32(g+256))=Y
*_u16(a,uint32(g+196))=uint16(X)
*_i32(a,uint32(g+192))=Y
*_u16(a,uint32(g+132))=uint16(X)
*_i32(a,uint32(g+128))=Y
*_u16(a,uint32(g+68))=uint16(X)
*_i32(a,uint32(g- -64))=Y
*_u16(a,uint32(g+4))=uint16(X)
*_i32(a,uint32(g))=Y
fP=g+512
if fP!=cw+fI{g=fP
goto fS
}
goto bo
r: *_i32(a,uint32(l0)+52)=0
goto s
bq: *_i32(a,uint32(l0)+56)=0
goto r
br:bM=fT
goto bs
bt:fV= -1
goto bu
bv:cA=cz
fX=fW
fT:mA=2
*_u16(a,uint32(cA+4))=uint16(mA)
*_i32(a,uint32(cA))=26254004
fY=cA- -64
fZ=fX-1
if fZ!=0{cA=fY
fX=fZ
goto fT
}
f0=fY
goto bw
bx:h=f0
fU:Z=2
*_u16(a,uint32(h+452))=uint16(Z)
aa=26254004
*_i32(a,uint32(h+448))=aa
*_u16(a,uint32(h+388))=uint16(Z)
*_i32(a,uint32(h+384))=aa
*_u16(a,uint32(h+324))=uint16(Z)
*_i32(a,uint32(h+320))=aa
*_u16(a,uint32(h+260))=uint16(Z)
*_i32(a,uint32(h+256))=aa
*_u16(a,uint32(h+196))=uint16(Z)
*_i32(a,uint32(h+192))=aa
*_u16(a,uint32(h+132))=uint16(Z)
*_i32(a,uint32(h+128))=aa
*_u16(a,uint32(h+68))=uint16(Z)
*_i32(a,uint32(h- -64))=aa
*_u16(a,uint32(h+4))=uint16(Z)
*_i32(a,uint32(h))=aa
f1=h+512
if f1!=cz+fU{h=f1
goto fU
}
goto by
t: *_i32(a,uint32(l0)+60)=0
goto u
bA: *_i32(a,uint32(l0)+64)=0
goto t
bB:bN=f5
goto bC
bD:f7= -1
goto bE
bF:cD=cC
f9=f8
fV:mF=2
*_u16(a,uint32(cD+4))=uint16(mF)
*_i32(a,uint32(cD))=26254004
ga=cD- -64
gb=f9-1
if gb!=0{cD=ga
f9=gb
goto fV
}
gc=ga
goto bG
bH:i=gc
fW:ab=2
*_u16(a,uint32(i+452))=uint16(ab)
ac=26254004
*_i32(a,uint32(i+448))=ac
*_u16(a,uint32(i+388))=uint16(ab)
*_i32(a,uint32(i+384))=ac
*_u16(a,uint32(i+324))=uint16(ab)
*_i32(a,uint32(i+320))=ac
*_u16(a,uint32(i+260))=uint16(ab)
*_i32(a,uint32(i+256))=ac
*_u16(a,uint32(i+196))=uint16(ab)
*_i32(a,uint32(i+192))=ac
*_u16(a,uint32(i+132))=uint16(ab)
*_i32(a,uint32(i+128))=ac
*_u16(a,uint32(i+68))=uint16(ab)
*_i32(a,uint32(i- -64))=ac
*_u16(a,uint32(i+4))=uint16(ab)
*_i32(a,uint32(i))=ac
gd=i+512
if gd!=cC+f6{i=gd
goto fW
}
goto bI
v: *_i32(a,uint32(l0)+68)=0
goto w
bK: *_i32(a,uint32(l0)+72)=0
goto v
bL:bO=gh
goto bM
bN:gj= -1
goto bO
bP:cG=cF
gl=gk
fX:mK=2
*_u16(a,uint32(cG+4))=uint16(mK)
*_i32(a,uint32(cG))=26254004
gm=cG- -64
gn=gl-1
if gn!=0{cG=gm
gl=gn
goto fX
}
gp=gm
goto bQ
bR:j=gp
fY:ad=2
*_u16(a,uint32(j+452))=uint16(ad)
ae=26254004
*_i32(a,uint32(j+448))=ae
*_u16(a,uint32(j+388))=uint16(ad)
*_i32(a,uint32(j+384))=ae
*_u16(a,uint32(j+324))=uint16(ad)
*_i32(a,uint32(j+320))=ae
*_u16(a,uint32(j+260))=uint16(ad)
*_i32(a,uint32(j+256))=ae
*_u16(a,uint32(j+196))=uint16(ad)
*_i32(a,uint32(j+192))=ae
*_u16(a,uint32(j+132))=uint16(ad)
*_i32(a,uint32(j+128))=ae
*_u16(a,uint32(j+68))=uint16(ad)
*_i32(a,uint32(j- -64))=ae
*_u16(a,uint32(j+4))=uint16(ad)
*_i32(a,uint32(j))=ae
gq=j+512
if gq!=cF+gi{j=gq
goto fY
}
goto bS
x: *_i32(a,uint32(l0)+76)=0
goto y
bU: *_i32(a,uint32(l0)+80)=0
goto x
bV:bP=gu
goto bW
bX:gw= -1
goto bY
bZ:cJ=cI
gy=gx
fZ:mP=2
*_u16(a,uint32(cJ+4))=uint16(mP)
*_i32(a,uint32(cJ))=26254004
gz=cJ- -64
gA=gy-1
if gA!=0{cJ=gz
gy=gA
goto fZ
}
gB=gz
goto b0
b1:k=gB
f0:af=2
*_u16(a,uint32(k+452))=uint16(af)
ag=26254004
*_i32(a,uint32(k+448))=ag
*_u16(a,uint32(k+388))=uint16(af)
*_i32(a,uint32(k+384))=ag
*_u16(a,uint32(k+324))=uint16(af)
*_i32(a,uint32(k+320))=ag
*_u16(a,uint32(k+260))=uint16(af)
*_i32(a,uint32(k+256))=ag
*_u16(a,uint32(k+196))=uint16(af)
*_i32(a,uint32(k+192))=ag
*_u16(a,uint32(k+132))=uint16(af)
*_i32(a,uint32(k+128))=ag
*_u16(a,uint32(k+68))=uint16(af)
*_i32(a,uint32(k- -64))=ag
*_u16(a,uint32(k+4))=uint16(af)
*_i32(a,uint32(k))=ag
gC=k+512
if gC!=cI+gv{k=gC
goto f0
}
goto b2
z: *_i32(a,uint32(l0)+84)=0
goto A
b4: *_i32(a,uint32(l0)+88)=0
goto z
b5:bQ=gG
goto b6
b7:gI= -1
goto b8
b9:cM=cL
gK=gJ
f1:mU=2
*_u16(a,uint32(cM+4))=uint16(mU)
*_i32(a,uint32(cM))=26254004
gL=cM- -64
gM=gK-1
if gM!=0{cM=gL
gK=gM
goto f1
}
gN=gL
goto ca
cb:l=gN
f2:ah=2
*_u16(a,uint32(l+452))=uint16(ah)
ai=26254004
*_i32(a,uint32(l+448))=ai
*_u16(a,uint32(l+388))=uint16(ah)
*_i32(a,uint32(l+384))=ai
*_u16(a,uint32(l+324))=uint16(ah)
*_i32(a,uint32(l+320))=ai
*_u16(a,uint32(l+260))=uint16(ah)
*_i32(a,uint32(l+256))=ai
*_u16(a,uint32(l+196))=uint16(ah)
*_i32(a,uint32(l+192))=ai
*_u16(a,uint32(l+132))=uint16(ah)
*_i32(a,uint32(l+128))=ai
*_u16(a,uint32(l+68))=uint16(ah)
*_i32(a,uint32(l- -64))=ai
*_u16(a,uint32(l+4))=uint16(ah)
*_i32(a,uint32(l))=ai
gO=l+512
if gO!=cL+gH{l=gO
goto f2
}
goto cc
B: *_i32(a,uint32(l0)+92)=0
goto C
ce: *_i32(a,uint32(l0)+96)=0
goto B
cf:bR=gS
goto cg
ch:gU= -1
goto ci
cj:cP=cO
gW=gV
f3:mZ=2
*_u16(a,uint32(cP+4))=uint16(mZ)
*_i32(a,uint32(cP))=26254004
gX=cP- -64
gY=gW-1
if gY!=0{cP=gX
gW=gY
goto f3
}
gZ=gX
goto ck
cl:n=gZ
f4:aj=2
*_u16(a,uint32(n+452))=uint16(aj)
ak=26254004
*_i32(a,uint32(n+448))=ak
*_u16(a,uint32(n+388))=uint16(aj)
*_i32(a,uint32(n+384))=ak
*_u16(a,uint32(n+324))=uint16(aj)
*_i32(a,uint32(n+320))=ak
*_u16(a,uint32(n+260))=uint16(aj)
*_i32(a,uint32(n+256))=ak
*_u16(a,uint32(n+196))=uint16(aj)
*_i32(a,uint32(n+192))=ak
*_u16(a,uint32(n+132))=uint16(aj)
*_i32(a,uint32(n+128))=ak
*_u16(a,uint32(n+68))=uint16(aj)
*_i32(a,uint32(n- -64))=ak
*_u16(a,uint32(n+4))=uint16(aj)
*_i32(a,uint32(n))=ak
g0=n+512
if g0!=cO+gT{n=g0
goto f4
}
goto cm
D: *_i32(a,uint32(l0)+100)=0
goto E
co: *_i32(a,uint32(l0)+104)=0
goto D
cp:bS=g4
goto cq
cr:g6= -1
goto cs
ct:cS=cR
g8=g7
f5:m4=2
*_u16(a,uint32(cS+4))=uint16(m4)
*_i32(a,uint32(cS))=26254004
g9=cS- -64
ha=g8-1
if ha!=0{cS=g9
g8=ha
goto f5
}
hb=g9
goto cu
cv:o=hb
f6:al=2
*_u16(a,uint32(o+452))=uint16(al)
am=26254004
*_i32(a,uint32(o+448))=am
*_u16(a,uint32(o+388))=uint16(al)
*_i32(a,uint32(o+384))=am
*_u16(a,uint32(o+324))=uint16(al)
*_i32(a,uint32(o+320))=am
*_u16(a,uint32(o+260))=uint16(al)
*_i32(a,uint32(o+256))=am
*_u16(a,uint32(o+196))=uint16(al)
*_i32(a,uint32(o+192))=am
*_u16(a,uint32(o+132))=uint16(al)
*_i32(a,uint32(o+128))=am
*_u16(a,uint32(o+68))=uint16(al)
*_i32(a,uint32(o- -64))=am
*_u16(a,uint32(o+4))=uint16(al)
*_i32(a,uint32(o))=am
hc=o+512
if hc!=cR+g5{o=hc
goto f6
}
goto cw
F: *_i32(a,uint32(l0)+108)=0
goto G
cy: *_i32(a,uint32(l0)+112)=0
goto F
cz:bT=hg
goto cA
cB:hi= -1
goto cC
cD:cV=cU
hk=hj
f7:m9=2
*_u16(a,uint32(cV+4))=uint16(m9)
*_i32(a,uint32(cV))=26254004
hl=cV- -64
hm=hk-1
if hm!=0{cV=hl
hk=hm
goto f7
}
hn=hl
goto cE
cF:p=hn
f8:an=2
*_u16(a,uint32(p+452))=uint16(an)
ao=26254004
*_i32(a,uint32(p+448))=ao
*_u16(a,uint32(p+388))=uint16(an)
*_i32(a,uint32(p+384))=ao
*_u16(a,uint32(p+324))=uint16(an)
*_i32(a,uint32(p+320))=ao
*_u16(a,uint32(p+260))=uint16(an)
*_i32(a,uint32(p+256))=ao
*_u16(a,uint32(p+196))=uint16(an)
*_i32(a,uint32(p+192))=ao
*_u16(a,uint32(p+132))=uint16(an)
*_i32(a,uint32(p+128))=ao
*_u16(a,uint32(p+68))=uint16(an)
*_i32(a,uint32(p- -64))=ao
*_u16(a,uint32(p+4))=uint16(an)
*_i32(a,uint32(p))=ao
ho=p+512
if ho!=cU+hh{p=ho
goto f8
}
goto cG
H: *_i32(a,uint32(l0)+116)=0
goto I
cI: *_i32(a,uint32(l0)+120)=0
goto H
cJ:bU=hs
goto cK
cL:hu= -1
goto cM
cN:cY=cX
hw=hv
f9:ne=2
*_u16(a,uint32(cY+4))=uint16(ne)
*_i32(a,uint32(cY))=26254004
hx=cY- -64
hy=hw-1
if hy!=0{cY=hx
hw=hy
goto f9
}
hz=hx
goto cO
cP:q=hz
ga:ap=2
*_u16(a,uint32(q+452))=uint16(ap)
aq=26254004
*_i32(a,uint32(q+448))=aq
*_u16(a,uint32(q+388))=uint16(ap)
*_i32(a,uint32(q+384))=aq
*_u16(a,uint32(q+324))=uint16(ap)
*_i32(a,uint32(q+320))=aq
*_u16(a,uint32(q+260))=uint16(ap)
*_i32(a,uint32(q+256))=aq
*_u16(a,uint32(q+196))=uint16(ap)
*_i32(a,uint32(q+192))=aq
*_u16(a,uint32(q+132))=uint16(ap)
*_i32(a,uint32(q+128))=aq
*_u16(a,uint32(q+68))=uint16(ap)
*_i32(a,uint32(q- -64))=aq
*_u16(a,uint32(q+4))=uint16(ap)
*_i32(a,uint32(q))=aq
hA=q+512
if hA!=cX+ht{q=hA
goto ga
}
goto cQ
J: *_i32(a,uint32(l0)+124)=0
goto K
cS: *_i32(a,uint32(l0)+128)=0
goto J
cT:bV=hE
goto cU
cV:hG= -1
goto cW
cX:c1=c0
hI=hH
gb:nj=2
*_u16(a,uint32(c1+4))=uint16(nj)
*_i32(a,uint32(c1))=26254004
hJ=c1- -64
hK=hI-1
if hK!=0{c1=hJ
hI=hK
goto gb
}
hL=hJ
goto cY
cZ:r=hL
gc:ar=2
*_u16(a,uint32(r+452))=uint16(ar)
as=26254004
*_i32(a,uint32(r+448))=as
*_u16(a,uint32(r+388))=uint16(ar)
*_i32(a,uint32(r+384))=as
*_u16(a,uint32(r+324))=uint16(ar)
*_i32(a,uint32(r+320))=as
*_u16(a,uint32(r+260))=uint16(ar)
*_i32(a,uint32(r+256))=as
*_u16(a,uint32(r+196))=uint16(ar)
*_i32(a,uint32(r+192))=as
*_u16(a,uint32(r+132))=uint16(ar)
*_i32(a,uint32(r+128))=as
*_u16(a,uint32(r+68))=uint16(ar)
*_i32(a,uint32(r- -64))=as
*_u16(a,uint32(r+4))=uint16(ar)
*_i32(a,uint32(r))=as
hM=r+512
if hM!=c0+hF{r=hM
goto gc
}
goto c0
L: *_i32(a,uint32(l0)+132)=0
goto M
c2: *_i32(a,uint32(l0)+136)=0
goto L
c3:bW=hQ
goto c4
c5:hS= -1
goto c6
c7:c4=c3
hU=hT
gd:no=2
*_u16(a,uint32(c4+4))=uint16(no)
*_i32(a,uint32(c4))=26254004
hV=c4- -64
hW=hU-1
if hW!=0{c4=hV
hU=hW
goto gd
}
hX=hV
goto c8
c9:s=hX
ge:at=2
*_u16(a,uint32(s+452))=uint16(at)
au=26254004
*_i32(a,uint32(s+448))=au
*_u16(a,uint32(s+388))=uint16(at)
*_i32(a,uint32(s+384))=au
*_u16(a,uint32(s+324))=uint16(at)
*_i32(a,uint32(s+320))=au
*_u16(a,uint32(s+260))=uint16(at)
*_i32(a,uint32(s+256))=au
*_u16(a,uint32(s+196))=uint16(at)
*_i32(a,uint32(s+192))=au
*_u16(a,uint32(s+132))=uint16(at)
*_i32(a,uint32(s+128))=au
*_u16(a,uint32(s+68))=uint16(at)
*_i32(a,uint32(s- -64))=au
*_u16(a,uint32(s+4))=uint16(at)
*_i32(a,uint32(s))=au
hY=s+512
if hY!=c3+hR{s=hY
goto ge
}
goto da
N: *_i32(a,uint32(l0)+140)=0
goto O
dc: *_i32(a,uint32(l0)+144)=0
goto N
dd:bX=h2
goto de
df:h4= -1
goto dg
dh:c7=c6
h6=h5
gf:nt=2
*_u16(a,uint32(c7+4))=uint16(nt)
*_i32(a,uint32(c7))=26254004
h7=c7- -64
h8=h6-1
if h8!=0{c7=h7
h6=h8
goto gf
}
h9=h7
goto di
dj:t=h9
gg:av=2
*_u16(a,uint32(t+452))=uint16(av)
aw=26254004
*_i32(a,uint32(t+448))=aw
*_u16(a,uint32(t+388))=uint16(av)
*_i32(a,uint32(t+384))=aw
*_u16(a,uint32(t+324))=uint16(av)
*_i32(a,uint32(t+320))=aw
*_u16(a,uint32(t+260))=uint16(av)
*_i32(a,uint32(t+256))=aw
*_u16(a,uint32(t+196))=uint16(av)
*_i32(a,uint32(t+192))=aw
*_u16(a,uint32(t+132))=uint16(av)
*_i32(a,uint32(t+128))=aw
*_u16(a,uint32(t+68))=uint16(av)
*_i32(a,uint32(t- -64))=aw
*_u16(a,uint32(t+4))=uint16(av)
*_i32(a,uint32(t))=aw
ia=t+512
if ia!=c6+h3{t=ia
goto gg
}
goto dk
P: *_i32(a,uint32(l0)+148)=0
goto Q
dm: *_i32(a,uint32(l0)+152)=0
goto P
dn:bY=ie
goto do
dp:ih= -1
goto dq
dr:da=c9
ij=ii
gh:ny=2
*_u16(a,uint32(da+4))=uint16(ny)
*_i32(a,uint32(da))=26254004
ik=da- -64
il=ij-1
if il!=0{da=ik
ij=il
goto gh
}
im=ik
goto ds
dt:u=im
gi:ax=2
*_u16(a,uint32(u+452))=uint16(ax)
ay=26254004
*_i32(a,uint32(u+448))=ay
*_u16(a,uint32(u+388))=uint16(ax)
*_i32(a,uint32(u+384))=ay
*_u16(a,uint32(u+324))=uint16(ax)
*_i32(a,uint32(u+320))=ay
*_u16(a,uint32(u+260))=uint16(ax)
*_i32(a,uint32(u+256))=ay
*_u16(a,uint32(u+196))=uint16(ax)
*_i32(a,uint32(u+192))=ay
*_u16(a,uint32(u+132))=uint16(ax)
*_i32(a,uint32(u+128))=ay
*_u16(a,uint32(u+68))=uint16(ax)
*_i32(a,uint32(u- -64))=ay
*_u16(a,uint32(u+4))=uint16(ax)
*_i32(a,uint32(u))=ay
in=u+512
if in!=c9+ig{u=in
goto gi
}
goto du
R: *_i32(a,uint32(l0)+156)=0
goto S
dw: *_i32(a,uint32(l0)+160)=0
goto R
dx:bZ=ir
goto dy
dz:it= -1
goto dA
dB:dd=dc
iv=iu
gj:nD=2
*_u16(a,uint32(dd+4))=uint16(nD)
*_i32(a,uint32(dd))=26254004
iw=dd- -64
ix=iv-1
if ix!=0{dd=iw
iv=ix
goto gj
}
iy=iw
goto dC
dD:v=iy
gk:az=2
*_u16(a,uint32(v+452))=uint16(az)
aA=26254004
*_i32(a,uint32(v+448))=aA
*_u16(a,uint32(v+388))=uint16(az)
*_i32(a,uint32(v+384))=aA
*_u16(a,uint32(v+324))=uint16(az)
*_i32(a,uint32(v+320))=aA
*_u16(a,uint32(v+260))=uint16(az)
*_i32(a,uint32(v+256))=aA
*_u16(a,uint32(v+196))=uint16(az)
*_i32(a,uint32(v+192))=aA
*_u16(a,uint32(v+132))=uint16(az)
*_i32(a,uint32(v+128))=aA
*_u16(a,uint32(v+68))=uint16(az)
*_i32(a,uint32(v- -64))=aA
*_u16(a,uint32(v+4))=uint16(az)
*_i32(a,uint32(v))=aA
iz=v+512
if iz!=dc+is{v=iz
goto gk
}
goto dE
T: *_i32(a,uint32(l0)+228)=0
goto U
dG: *_i32(a,uint32(l0)+232)=0
goto T
dH:b0=iE
goto dI
dJ:iG= -1
goto dK
dL:dg=df
iI=iH
gl:nK=2
*_u16(a,uint32(dg+4))=uint16(nK)
*_i32(a,uint32(dg))=26254004
iJ=dg- -64
iK=iI-1
if iK!=0{dg=iJ
iI=iK
goto gl
}
iL=iJ
goto dM
dN:w=iL
gm:aB=2
*_u16(a,uint32(w+452))=uint16(aB)
aC=26254004
*_i32(a,uint32(w+448))=aC
*_u16(a,uint32(w+388))=uint16(aB)
*_i32(a,uint32(w+384))=aC
*_u16(a,uint32(w+324))=uint16(aB)
*_i32(a,uint32(w+320))=aC
*_u16(a,uint32(w+260))=uint16(aB)
*_i32(a,uint32(w+256))=aC
*_u16(a,uint32(w+196))=uint16(aB)
*_i32(a,uint32(w+192))=aC
*_u16(a,uint32(w+132))=uint16(aB)
*_i32(a,uint32(w+128))=aC
*_u16(a,uint32(w+68))=uint16(aB)
*_i32(a,uint32(w- -64))=aC
*_u16(a,uint32(w+4))=uint16(aB)
*_i32(a,uint32(w))=aC
iM=w+512
if iM!=df+iF{w=iM
goto gm
}
goto dO
V: *_i32(a,uint32(l0)+236)=0
goto W
dQ: *_i32(a,uint32(l0)+240)=0
goto V
dR:b1=iQ
goto dS
dT:iS= -1
goto dU
dV:dj=di
iU=iT
gn:nP=2
*_u16(a,uint32(dj+4))=uint16(nP)
*_i32(a,uint32(dj))=26254004
iV=dj- -64
iW=iU-1
if iW!=0{dj=iV
iU=iW
goto gn
}
iX=iV
goto dW
dX:x=iX
gp:aD=2
*_u16(a,uint32(x+452))=uint16(aD)
aE=26254004
*_i32(a,uint32(x+448))=aE
*_u16(a,uint32(x+388))=uint16(aD)
*_i32(a,uint32(x+384))=aE
*_u16(a,uint32(x+324))=uint16(aD)
*_i32(a,uint32(x+320))=aE
*_u16(a,uint32(x+260))=uint16(aD)
*_i32(a,uint32(x+256))=aE
*_u16(a,uint32(x+196))=uint16(aD)
*_i32(a,uint32(x+192))=aE
*_u16(a,uint32(x+132))=uint16(aD)
*_i32(a,uint32(x+128))=aE
*_u16(a,uint32(x+68))=uint16(aD)
*_i32(a,uint32(x- -64))=aE
*_u16(a,uint32(x+4))=uint16(aD)
*_i32(a,uint32(x))=aE
iY=x+512
if iY!=di+iR{x=iY
goto gp
}
goto dY
X: *_i32(a,uint32(l0)+244)=0
goto Y
d0: *_i32(a,uint32(l0)+248)=0
goto X
d1:b2=i2
goto d2
d3:i4= -1
goto d4
d5:dm=dl
i6=i5
gq:nU=2
*_u16(a,uint32(dm+4))=uint16(nU)
*_i32(a,uint32(dm))=26254004
i7=dm- -64
i8=i6-1
if i8!=0{dm=i7
i6=i8
goto gq
}
i9=i7
goto d6
d7:y=i9
gr:aF=2
*_u16(a,uint32(y+452))=uint16(aF)
aG=26254004
*_i32(a,uint32(y+448))=aG
*_u16(a,uint32(y+388))=uint16(aF)
*_i32(a,uint32(y+384))=aG
*_u16(a,uint32(y+324))=uint16(aF)
*_i32(a,uint32(y+320))=aG
*_u16(a,uint32(y+260))=uint16(aF)
*_i32(a,uint32(y+256))=aG
*_u16(a,uint32(y+196))=uint16(aF)
*_i32(a,uint32(y+192))=aG
*_u16(a,uint32(y+132))=uint16(aF)
*_i32(a,uint32(y+128))=aG
*_u16(a,uint32(y+68))=uint16(aF)
*_i32(a,uint32(y- -64))=aG
*_u16(a,uint32(y+4))=uint16(aF)
*_i32(a,uint32(y))=aG
ja=y+512
if ja!=dl+i3{y=ja
goto gr
}
goto d8
Z: *_i32(a,uint32(l0)+252)=0
goto aa
ea: *_i32(a,uint32(l0)+256)=0
goto Z
eb:b3=je
goto ec
ed:jg= -1
goto ee
ef:dp=do
ji=jh
gs:nZ=2
*_u16(a,uint32(dp+4))=uint16(nZ)
*_i32(a,uint32(dp))=26254004
jj=dp- -64
jk=ji-1
if jk!=0{dp=jj
ji=jk
goto gs
}
jl=jj
goto eg
eh:z=jl
gt:aH=2
*_u16(a,uint32(z+452))=uint16(aH)
aI=26254004
*_i32(a,uint32(z+448))=aI
*_u16(a,uint32(z+388))=uint16(aH)
*_i32(a,uint32(z+384))=aI
*_u16(a,uint32(z+324))=uint16(aH)
*_i32(a,uint32(z+320))=aI
*_u16(a,uint32(z+260))=uint16(aH)
*_i32(a,uint32(z+256))=aI
*_u16(a,uint32(z+196))=uint16(aH)
*_i32(a,uint32(z+192))=aI
*_u16(a,uint32(z+132))=uint16(aH)
*_i32(a,uint32(z+128))=aI
*_u16(a,uint32(z+68))=uint16(aH)
*_i32(a,uint32(z- -64))=aI
*_u16(a,uint32(z+4))=uint16(aH)
*_i32(a,uint32(z))=aI
jm=z+512
if jm!=do+jf{z=jm
goto gt
}
goto ei
ab: *_i32(a,uint32(l0)+260)=0
goto ac
ek: *_i32(a,uint32(l0)+264)=0
goto ab
el:b4=jq
goto em
en:js= -1
goto eo
ep:ds=dr
ju=jt
gu:n4=2
*_u16(a,uint32(ds+4))=uint16(n4)
*_i32(a,uint32(ds))=26254004
jv=ds- -64
jw=ju-1
if jw!=0{ds=jv
ju=jw
goto gu
}
jx=jv
goto eq
er:A=jx
gv:aJ=2
*_u16(a,uint32(A+452))=uint16(aJ)
aK=26254004
*_i32(a,uint32(A+448))=aK
*_u16(a,uint32(A+388))=uint16(aJ)
*_i32(a,uint32(A+384))=aK
*_u16(a,uint32(A+324))=uint16(aJ)
*_i32(a,uint32(A+320))=aK
*_u16(a,uint32(A+260))=uint16(aJ)
*_i32(a,uint32(A+256))=aK
*_u16(a,uint32(A+196))=uint16(aJ)
*_i32(a,uint32(A+192))=aK
*_u16(a,uint32(A+132))=uint16(aJ)
*_i32(a,uint32(A+128))=aK
*_u16(a,uint32(A+68))=uint16(aJ)
*_i32(a,uint32(A- -64))=aK
*_u16(a,uint32(A+4))=uint16(aJ)
*_i32(a,uint32(A))=aK
jy=A+512
if jy!=dr+jr{A=jy
goto gv
}
goto es
ad: *_i32(a,uint32(l0)+268)=0
goto ae
eu: *_i32(a,uint32(l0)+272)=0
goto ad
ev:b5=jC
goto ew
ex:jE= -1
goto ey
ez:dv=du
jG=jF
gw:n9=2
*_u16(a,uint32(dv+4))=uint16(n9)
*_i32(a,uint32(dv))=26254004
jH=dv- -64
jI=jG-1
if jI!=0{dv=jH
jG=jI
goto gw
}
jJ=jH
goto eA
eB:B=jJ
gx:aL=2
*_u16(a,uint32(B+452))=uint16(aL)
aM=26254004
*_i32(a,uint32(B+448))=aM
*_u16(a,uint32(B+388))=uint16(aL)
*_i32(a,uint32(B+384))=aM
*_u16(a,uint32(B+324))=uint16(aL)
*_i32(a,uint32(B+320))=aM
*_u16(a,uint32(B+260))=uint16(aL)
*_i32(a,uint32(B+256))=aM
*_u16(a,uint32(B+196))=uint16(aL)
*_i32(a,uint32(B+192))=aM
*_u16(a,uint32(B+132))=uint16(aL)
*_i32(a,uint32(B+128))=aM
*_u16(a,uint32(B+68))=uint16(aL)
*_i32(a,uint32(B- -64))=aM
*_u16(a,uint32(B+4))=uint16(aL)
*_i32(a,uint32(B))=aM
jK=B+512
if jK!=du+jD{B=jK
goto gx
}
goto eC
af: *_i32(a,uint32(l0)+452)=0
goto ag
eE: *_i32(a,uint32(l0)+456)=0
goto af
eF:b6=jO
goto eG
eH:jQ= -1
goto eI
eJ:dy=dx
jS=jR
gy:oe=2
*_u16(a,uint32(dy+4))=uint16(oe)
*_i32(a,uint32(dy))=26254004
jT=dy- -64
jU=jS-1
if jU!=0{dy=jT
jS=jU
goto gy
}
jV=jT
goto eK
eL:C=jV
gz:aN=2
*_u16(a,uint32(C+452))=uint16(aN)
aO=26254004
*_i32(a,uint32(C+448))=aO
*_u16(a,uint32(C+388))=uint16(aN)
*_i32(a,uint32(C+384))=aO
*_u16(a,uint32(C+324))=uint16(aN)
*_i32(a,uint32(C+320))=aO
*_u16(a,uint32(C+260))=uint16(aN)
*_i32(a,uint32(C+256))=aO
*_u16(a,uint32(C+196))=uint16(aN)
*_i32(a,uint32(C+192))=aO
*_u16(a,uint32(C+132))=uint16(aN)
*_i32(a,uint32(C+128))=aO
*_u16(a,uint32(C+68))=uint16(aN)
*_i32(a,uint32(C- -64))=aO
*_u16(a,uint32(C+4))=uint16(aN)
*_i32(a,uint32(C))=aO
jW=C+512
if jW!=dx+jP{C=jW
goto gz
}
goto eM
ah: *_i32(a,uint32(l0)+460)=0
goto ai
eO: *_i32(a,uint32(l0)+464)=0
goto ah
eP:b7=j0
goto eQ
eR:j2= -1
goto eS
eT:dB=dA
j4=j3
gA:oj=2
*_u16(a,uint32(dB+4))=uint16(oj)
*_i32(a,uint32(dB))=26254004
j5=dB- -64
j6=j4-1
if j6!=0{dB=j5
j4=j6
goto gA
}
j7=j5
goto eU
eV:D=j7
gB:aP=2
*_u16(a,uint32(D+452))=uint16(aP)
aQ=26254004
*_i32(a,uint32(D+448))=aQ
*_u16(a,uint32(D+388))=uint16(aP)
*_i32(a,uint32(D+384))=aQ
*_u16(a,uint32(D+324))=uint16(aP)
*_i32(a,uint32(D+320))=aQ
*_u16(a,uint32(D+260))=uint16(aP)
*_i32(a,uint32(D+256))=aQ
*_u16(a,uint32(D+196))=uint16(aP)
*_i32(a,uint32(D+192))=aQ
*_u16(a,uint32(D+132))=uint16(aP)
*_i32(a,uint32(D+128))=aQ
*_u16(a,uint32(D+68))=uint16(aP)
*_i32(a,uint32(D- -64))=aQ
*_u16(a,uint32(D+4))=uint16(aP)
*_i32(a,uint32(D))=aQ
j8=D+512
if j8!=dA+j1{D=j8
goto gB
}
goto eW
aj: *_i32(a,uint32(l0)+444)=0
goto ak
eY: *_i32(a,uint32(l0)+448)=0
goto aj
eZ:b8=kc
goto e0
e1:ke= -1
goto e2
e3:dE=dD
kg=kf
gC:oo=2
*_u16(a,uint32(dE+4))=uint16(oo)
*_i32(a,uint32(dE))=26254004
kh=dE- -64
ki=kg-1
if ki!=0{dE=kh
kg=ki
goto gC
}
kj=kh
goto e4
e5:E=kj
gD:aR=2
*_u16(a,uint32(E+452))=uint16(aR)
aS=26254004
*_i32(a,uint32(E+448))=aS
*_u16(a,uint32(E+388))=uint16(aR)
*_i32(a,uint32(E+384))=aS
*_u16(a,uint32(E+324))=uint16(aR)
*_i32(a,uint32(E+320))=aS
*_u16(a,uint32(E+260))=uint16(aR)
*_i32(a,uint32(E+256))=aS
*_u16(a,uint32(E+196))=uint16(aR)
*_i32(a,uint32(E+192))=aS
*_u16(a,uint32(E+132))=uint16(aR)
*_i32(a,uint32(E+128))=aS
*_u16(a,uint32(E+68))=uint16(aR)
*_i32(a,uint32(E- -64))=aS
*_u16(a,uint32(E+4))=uint16(aR)
*_i32(a,uint32(E))=aS
kk=E+512
if kk!=dD+kd{E=kk
goto gD
}
goto e6
al: *_i32(a,uint32(l0)+476)=0
goto am
e8: *_i32(a,uint32(l0)+480)=0
goto al
e9:b9=ko
goto fa
fb:kq= -1
goto fc
fd:dH=dG
ks=kr
gE:ot=2
*_u16(a,uint32(dH+4))=uint16(ot)
*_i32(a,uint32(dH))=26254004
kt=dH- -64
ku=ks-1
if ku!=0{dH=kt
ks=ku
goto gE
}
kv=kt
goto fe
ff:F=kv
gF:aT=2
*_u16(a,uint32(F+452))=uint16(aT)
aU=26254004
*_i32(a,uint32(F+448))=aU
*_u16(a,uint32(F+388))=uint16(aT)
*_i32(a,uint32(F+384))=aU
*_u16(a,uint32(F+324))=uint16(aT)
*_i32(a,uint32(F+320))=aU
*_u16(a,uint32(F+260))=uint16(aT)
*_i32(a,uint32(F+256))=aU
*_u16(a,uint32(F+196))=uint16(aT)
*_i32(a,uint32(F+192))=aU
*_u16(a,uint32(F+132))=uint16(aT)
*_i32(a,uint32(F+128))=aU
*_u16(a,uint32(F+68))=uint16(aT)
*_i32(a,uint32(F- -64))=aU
*_u16(a,uint32(F+4))=uint16(aT)
*_i32(a,uint32(F))=aU
kw=F+512
if kw!=dG+kp{F=kw
goto gF
}
goto fg
an: *_i32(a,uint32(l0)+484)=0
goto ao
fi: *_i32(a,uint32(l0)+488)=0
goto an
fj:ca=kA
goto fk
fl:kC= -1
goto fm
fn:dK=dJ
kE=kD
gG:oy=2
*_u16(a,uint32(dK+4))=uint16(oy)
*_i32(a,uint32(dK))=26254004
kF=dK- -64
kG=kE-1
if kG!=0{dK=kF
kE=kG
goto gG
}
kH=kF
goto fo
fp:G=kH
gH:aV=2
*_u16(a,uint32(G+452))=uint16(aV)
aW=26254004
*_i32(a,uint32(G+448))=aW
*_u16(a,uint32(G+388))=uint16(aV)
*_i32(a,uint32(G+384))=aW
*_u16(a,uint32(G+324))=uint16(aV)
*_i32(a,uint32(G+320))=aW
*_u16(a,uint32(G+260))=uint16(aV)
*_i32(a,uint32(G+256))=aW
*_u16(a,uint32(G+196))=uint16(aV)
*_i32(a,uint32(G+192))=aW
*_u16(a,uint32(G+132))=uint16(aV)
*_i32(a,uint32(G+128))=aW
*_u16(a,uint32(G+68))=uint16(aV)
*_i32(a,uint32(G- -64))=aW
*_u16(a,uint32(G+4))=uint16(aV)
*_i32(a,uint32(G))=aW
kI=G+512
if kI!=dJ+kB{G=kI
goto gH
}
goto fq
ap: *_i32(a,uint32(l0)+468)=0
goto aq
fs: *_i32(a,uint32(l0)+472)=0
goto ap
ft:cb=kM
goto fu
fv:kO= -1
goto fw
fx:dN=dM
kQ=kP
gI:oD=2
*_u16(a,uint32(dN+4))=uint16(oD)
*_i32(a,uint32(dN))=26254004
kR=dN- -64
kS=kQ-1
if kS!=0{dN=kR
kQ=kS
goto gI
}
kT=kR
goto fy
fz:H=kT
gJ:aX=2
*_u16(a,uint32(H+452))=uint16(aX)
aY=26254004
*_i32(a,uint32(H+448))=aY
*_u16(a,uint32(H+388))=uint16(aX)
*_i32(a,uint32(H+384))=aY
*_u16(a,uint32(H+324))=uint16(aX)
*_i32(a,uint32(H+320))=aY
*_u16(a,uint32(H+260))=uint16(aX)
*_i32(a,uint32(H+256))=aY
*_u16(a,uint32(H+196))=uint16(aX)
*_i32(a,uint32(H+192))=aY
*_u16(a,uint32(H+132))=uint16(aX)
*_i32(a,uint32(H+128))=aY
*_u16(a,uint32(H+68))=uint16(aX)
*_i32(a,uint32(H- -64))=aY
*_u16(a,uint32(H+4))=uint16(aX)
*_i32(a,uint32(H))=aY
kU=H+512
if kU!=dM+kN{H=kU
goto gJ
}
goto fA
fC:bD= *_i32(a,uint32(l1)+280)
*_i32(a,uint32(l0)+280)=bD
kY=1
if uint32(bD)<=uint32(kY){goto gK
}
cc=bD
gL:kZ=cc<<6
if 67108863<uint32(bD){goto gM
}
k0=kZ|4
gN:eA=Fn34278(m,k0)
a=m.M
oH=m.ExcPending
if oH!=0{goto a
}
if eA!=0{goto gO
}
*_i32(a,uint32(l0)+276)=0
goto b
gK:cc=kY
goto gL
gM:k0= -1
goto gN
gO: *_i32(a,uint32(eA))=cc
dP=eA+4
k1=cc&7
if k1!=0{goto gP
}
k5=dP
gQ:if 7<=uint32((cc-1)&67108863){goto gR
}
gS: *_i32(a,uint32(l0)+276)=dP
if bD<=0{goto b
}
dR=0
k7=bD
gT:oJ= *_i32(a,uint32(l0)+276)
oK=Fn35528(m,oJ+dR,dR+kX)
a=m.M
oL=m.ExcPending
if oL!=0{goto a
}
k8=k7-1
if k8!=0{dR=dR- -64
k7=k8
goto gT
}
goto b
gP:dQ=dP
k2=k1
gU:oI=2
*_u16(a,uint32(dQ+4))=uint16(oI)
*_i32(a,uint32(dQ))=26254004
k3=dQ- -64
k4=k2-1
if k4!=0{dQ=k3
k2=k4
goto gU
}
k5=k3
goto gQ
gR:I=k5
gV:aZ=2
*_u16(a,uint32(I+452))=uint16(aZ)
a0=26254004
*_i32(a,uint32(I+448))=a0
*_u16(a,uint32(I+388))=uint16(aZ)
*_i32(a,uint32(I+384))=a0
*_u16(a,uint32(I+324))=uint16(aZ)
*_i32(a,uint32(I+320))=a0
*_u16(a,uint32(I+260))=uint16(aZ)
*_i32(a,uint32(I+256))=a0
*_u16(a,uint32(I+196))=uint16(aZ)
*_i32(a,uint32(I+192))=a0
*_u16(a,uint32(I+132))=uint16(aZ)
*_i32(a,uint32(I+128))=a0
*_u16(a,uint32(I+68))=uint16(aZ)
*_i32(a,uint32(I- -64))=a0
*_u16(a,uint32(I+4))=uint16(aZ)
*_i32(a,uint32(I))=a0
k6=I+512
if k6!=dP+kZ{I=k6
goto gV
}
goto gS
fD:bE= *_i32(a,uint32(l1)+288)
*_i32(a,uint32(l0)+288)=bE
la=1
if uint32(bE)<=uint32(la){goto gW
}
cd=bE
gX:lb=cd<<6
if 67108863<uint32(bE){goto gY
}
lc=lb|4
gZ:eB=Fn34278(m,lc)
a=m.M
oM=m.ExcPending
if oM!=0{goto a
}
if eB!=0{goto g0
}
*_i32(a,uint32(l0)+284)=0
goto c
gW:cd=la
goto gX
gY:lc= -1
goto gZ
g0: *_i32(a,uint32(eB))=cd
dS=eB+4
ld=cd&7
if ld!=0{goto g1
}
lh=dS
g2:if 7<=uint32((cd-1)&67108863){goto g3
}
g4: *_i32(a,uint32(l0)+284)=dS
if bE<=0{goto c
}
dU=0
lj=bE
g5:oO= *_i32(a,uint32(l0)+284)
oP=Fn35528(m,oO+dU,dU+k9)
a=m.M
oQ=m.ExcPending
if oQ!=0{goto a
}
lk=lj-1
if lk!=0{dU=dU- -64
lj=lk
goto g5
}
goto c
g1:dT=dS
le=ld
g6:oN=2
*_u16(a,uint32(dT+4))=uint16(oN)
*_i32(a,uint32(dT))=26254004
lf=dT- -64
lg=le-1
if lg!=0{dT=lf
le=lg
goto g6
}
lh=lf
goto g2
g3:J=lh
g7:a1=2
*_u16(a,uint32(J+452))=uint16(a1)
a2=26254004
*_i32(a,uint32(J+448))=a2
*_u16(a,uint32(J+388))=uint16(a1)
*_i32(a,uint32(J+384))=a2
*_u16(a,uint32(J+324))=uint16(a1)
*_i32(a,uint32(J+320))=a2
*_u16(a,uint32(J+260))=uint16(a1)
*_i32(a,uint32(J+256))=a2
*_u16(a,uint32(J+196))=uint16(a1)
*_i32(a,uint32(J+192))=a2
*_u16(a,uint32(J+132))=uint16(a1)
*_i32(a,uint32(J+128))=a2
*_u16(a,uint32(J+68))=uint16(a1)
*_i32(a,uint32(J- -64))=a2
*_u16(a,uint32(J+4))=uint16(a1)
*_i32(a,uint32(J))=a2
li=J+512
if li!=dS+lb{J=li
goto g7
}
goto g4
fE:bF= *_i32(a,uint32(l1)+296)
*_i32(a,uint32(l0)+296)=bF
lm=1
if uint32(bF)<=uint32(lm){goto g8
}
ce=bF
g9:ln=ce<<6
if 67108863<uint32(bF){goto ha
}
lo=ln|4
hb:eC=Fn34278(m,lo)
a=m.M
oR=m.ExcPending
if oR!=0{goto a
}
if eC!=0{goto hc
}
*_i32(a,uint32(l0)+292)=0
goto d
g8:ce=lm
goto g9
ha:lo= -1
goto hb
hc: *_i32(a,uint32(eC))=ce
dV=eC+4
lp=ce&7
if lp!=0{goto hd
}
lt=dV
he:if 7<=uint32((ce-1)&67108863){goto hf
}
hg: *_i32(a,uint32(l0)+292)=dV
if bF<=0{goto d
}
dX=0
lv=bF
hh:oT= *_i32(a,uint32(l0)+292)
oU=Fn35528(m,oT+dX,dX+ll)
a=m.M
oV=m.ExcPending
if oV!=0{goto a
}
lw=lv-1
if lw!=0{dX=dX- -64
lv=lw
goto hh
}
goto d
hd:dW=dV
lq=lp
hi:oS=2
*_u16(a,uint32(dW+4))=uint16(oS)
*_i32(a,uint32(dW))=26254004
lr=dW- -64
ls=lq-1
if ls!=0{dW=lr
lq=ls
goto hi
}
lt=lr
goto he
hf:K=lt
hj:a3=2
*_u16(a,uint32(K+452))=uint16(a3)
a4=26254004
*_i32(a,uint32(K+448))=a4
*_u16(a,uint32(K+388))=uint16(a3)
*_i32(a,uint32(K+384))=a4
*_u16(a,uint32(K+324))=uint16(a3)
*_i32(a,uint32(K+320))=a4
*_u16(a,uint32(K+260))=uint16(a3)
*_i32(a,uint32(K+256))=a4
*_u16(a,uint32(K+196))=uint16(a3)
*_i32(a,uint32(K+192))=a4
*_u16(a,uint32(K+132))=uint16(a3)
*_i32(a,uint32(K+128))=a4
*_u16(a,uint32(K+68))=uint16(a3)
*_i32(a,uint32(K- -64))=a4
*_u16(a,uint32(K+4))=uint16(a3)
*_i32(a,uint32(K))=a4
lu=K+512
if lu!=dV+ln{K=lu
goto hj
}
goto hg
fF:pk= *_i64(a,uint32(l1)+308)
*_i64(a,uint32(l0)+308)=pk
oW= *_i32(a,uint32(l0)+308)
ly=Fn34278(m,oW<<2)
a=m.M
oX=m.ExcPending
if oX!=0{goto a
}
*_i32(a,uint32(l0)+300)=ly
if ly==0{goto e
}
oY= *_i32(a,uint32(l0)+308)
if oY<=0{goto e
}
oZ= *_i32(a,uint32(l0)+312)
dY=oZ
cf=0
hk:lz=1
if uint32(dY)<=uint32(lz){goto hl
}
cg=dY
hm:lA=cg<<6
if 67108863<uint32(dY){goto hn
}
lB=lA|4
ho:eD=Fn34278(m,lB)
a=m.M
o0=m.ExcPending
if o0!=0{goto a
}
if eD!=0{goto hp
}
o9= *_i32(a,uint32(l0)+300)
*_i32(a,uint32(o9+cf<<2))=0
d2=cf
hq:pa= *_i32(a,uint32(l0)+300)
d3= *_i32(a,uint32(pa+d2<<2))
if d3!=0{goto hr
}
hs:if 0<d2{d2=d2-1
goto hq
}
pe= *_i32(a,uint32(l0)+300)
Fn34280(m,pe)
a=m.M
pf=m.ExcPending
if pf!=0{goto a
}
*_i32(a,uint32(l0)+300)=0
e:goto fG
hl:cg=lz
goto hm
hn:lB= -1
goto ho
hp: *_i32(a,uint32(eD))=cg
dZ=eD+4
lC=cg&7
if lC!=0{goto ht
}
lG=dZ
hu:if 7<=uint32((cg-1)&67108863){goto hv
}
hw:eE=cf<<2
o2= *_i32(a,uint32(l0)+300)
*_i32(a,uint32(eE+o2))=dZ
lI= *_i32(a,uint32(l0)+312)
if 0<lI{goto hx
}
lN=lI
hy:lO=cf+1
o8= *_i32(a,uint32(l0)+308)
if lO<o8{dY=lN
cf=lO
goto hk
}
goto e
ht:d0=dZ
lD=lC
hz:o1=2
*_u16(a,uint32(d0+4))=uint16(o1)
*_i32(a,uint32(d0))=26254004
lE=d0- -64
lF=lD-1
if lF!=0{d0=lE
lD=lF
goto hz
}
lG=lE
goto hu
hv:L=lG
hA:a5=2
*_u16(a,uint32(L+452))=uint16(a5)
a6=26254004
*_i32(a,uint32(L+448))=a6
*_u16(a,uint32(L+388))=uint16(a5)
*_i32(a,uint32(L+384))=a6
*_u16(a,uint32(L+324))=uint16(a5)
*_i32(a,uint32(L+320))=a6
*_u16(a,uint32(L+260))=uint16(a5)
*_i32(a,uint32(L+256))=a6
*_u16(a,uint32(L+196))=uint16(a5)
*_i32(a,uint32(L+192))=a6
*_u16(a,uint32(L+132))=uint16(a5)
*_i32(a,uint32(L+128))=a6
*_u16(a,uint32(L+68))=uint16(a5)
*_i32(a,uint32(L- -64))=a6
*_u16(a,uint32(L+4))=uint16(a5)
*_i32(a,uint32(L))=a6
lH=L+512
if lH!=dZ+lA{L=lH
goto hA
}
goto hw
hx:lJ=0
d1=lJ
lK=lJ
hB:o3= *_i32(a,uint32(l0)+300)
o4= *_i32(a,uint32(o3+eE))
o5= *_i32(a,uint32(lx+eE))
o6=Fn35528(m,o4+d1,o5+d1)
a=m.M
o7=m.ExcPending
if o7!=0{goto a
}
lL=lK+1
lM= *_i32(a,uint32(l0)+312)
if lL<lM{d1=d1- -64
lK=lL
goto hB
}
lN=lM
goto hy
hr:lP=d3-4
lQ= *_i32(a,uint32(lP))
if lQ!=0{goto hC
}
ar:Fn33742(m,lP)
a=m.M
pd=m.ExcPending
if pd!=0{goto a
}
goto hs
hC:eF=d3+lQ<<6+ -64
hD:pb=Fn35521(m,eF)
a=m.M
pc=m.ExcPending
if pc!=0{goto a
}
if pb!=d3{eF=eF+ -64
goto hD
}
goto ar
goto ar
}
func Fn36922(m*base.Module,l0 int32){c:=m.M
var xw,lr,d,ls,lt,lu,lv,lw,lx,ly,lz,lA,lB,lC,lD,lE int32
var lF,lG,lH,lI,lJ,lK,lL,lM,lN,lO,lP,lQ int32
var lR,lS,lT,lU,lV,lW,b,lX,lY,lZ,l1,l2,l3,C,l4,e int64
var bJ,l5,l6,l7,l8,l9,ma,mb,mc,md,me,mf,D,bK,a,mg int64
var mh,mi,mj,mk,ml,E,f,bL,mm,F,g,bM,h,bN,bO,mn int64
var G,i,bP,j,bQ,k,bR,mo,l,bS,n,bT,o,bU,mp,p int64
var bV,q,bW,r,bX,mq,mr,s,bY,t,bZ,ms,u,b0,v,b1 int64
var mt,w,b2,x,b3,mu,y,b4,z,b5,mv,A,b6,B,b7,mw int64
var mx,H,my,b8,mz,mA,mB,mC,mD,mE,mF,mG,mH,mI,mJ,I int64
var b9,mK,mL,mM,mN,mO,mP,J,ca,mQ,cb,K,cc,L,cd,mR int64
var ce,cf,cg,mS,ch,ci,cj,mT,ck,cl,cm,mU,mV,cn,co,mW int64
var cp,cq,mX,cr,cs,mY,ct,cu,mZ,cv,cw,m0,m1,N,m2,cx int64
var m3,m4,m5,m6,m7,m8,O,m9,cy,na,nb,nc,nd,ne,nf,ng int64
var nh,ni,nj,P,cz,nk,cA,Q,cB,R,cC,nl,cD,cE,cF,nm int64
var cG,cH,cI,nn,cJ,cK,cL,no,np,cM,cN,nq,cO,cP,nr,cQ int64
var cR,ns,cS,cT,nt,cU,cV,nu,nv,S,nw,cW,nx,ny,nz,nA int64
var nB,nC,nD,nE,nF,nG,nH,T,cX,nI,nJ,nK,nL,nM,nN,U int64
var cY,nO,cZ,V,c0,W,c1,nP,c2,c3,c4,nQ,c5,c6,c7,nR int64
var c8,c9,da,nS,nT,db,dc,nU,dd,de,nV,df,dg,nW,dh,di int64
var nX,dj,dk,nY,nZ,X,n0,dl,n1,n2,n3,n4,n5,n6,n7,n8 int64
var n9,oa,ob,Y,dm,oc,od,oe,of,og,oh,Z,dn,oi,aa,do int64
var dp,ab,dq,oj,dr,ds,dt,ok,du,dv,dw,ol,dx,dy,dz,om int64
var on,dA,dB,oo,dC,dD,op,dE,dF,oq,dG,dH,or,dI,dJ,os int64
var ot,ac,ou,dK,ov,ow,ox,oy,oz,oA,oB,oC,oD,oE,oF,ad int64
var dL,oG,oH,oI,oJ,oK,oL,ae,dM,oM,dN,af,dO,ag,dP,oN int64
var dQ,dR,dS,oO,dT,dU,dV,oP,dW,dX,dY,oQ,oR,dZ,d0,oS int64
var d1,d2,oT,d3,d4,oU,d5,d6,oV,d7,d8,oW,oX,ah,oY,oZ int64
var d9,o0,o1,o2,o3,o4,o5,ai,o6,ea,o7,o8,o9,pa,pb,pc int64
var pd,pe,pf,pg,aj,eb,ph,pi,ec,ak,ed,al,ee,pj,ef,eg int64
var eh,pk,ei,ej,ek,pl,el,em,en,pm,pn,eo,ep,po,eq,er int64
var pp,es,et,pq,eu,ev,pr,ew,ex,ps,pt,am,pu,ey,pv,pw int64
var px,py,pz,pA,pB,pC,pD,pE,pF,an,ez,pG,pH,pI,pJ,pK int64
var pL,ao,eA,pM,eB,ap,eC,aq,eD,pN,eE,eF,eG,pO,eH,eI int64
var eJ,pP,eK,eL,eM,pQ,pR,eN,eO,pS,eP,eQ,pT,eR,eS,pU int64
var eT,eU,pV,eV,eW,pW,pX,ar,pY,eX,pZ,p0,p1,p2,p3,p4 int64
var p5,p6,p7,p8,p9,as,eY,qa,qb,qc,qd,qe,qf,at,eZ,qg int64
var au,e0,e1,av,e2,qh,e3,e4,e5,qi,e6,e7,e8,qj,e9,fa int64
var fb,qk,ql,fc,fd,qm,fe,ff,qn,fg,fh,qo,fi,fj,qp,fk int64
var fl,qq,qr,aw,qs,fm,qt,qu,qv,qw,qx,qy,qz,qA,qB,qC int64
var qD,ax,fn,qE,qF,qG,qH,qI,qJ,ay,fo,qK,fp,az,fq,aA int64
var fr,qL,fs,ft,fu,qM,fv,fw,fx,qN,fy,fz,fA,qO,qP,fB int64
var fC,qQ,fD,fE,qR,fF,fG,qS,fH,fI,qT,fJ,fK,qU,qV,aB int64
var qW,fL,qX,qY,qZ,q0,q1,q2,aC,q3,fM,q4,q5,q6,q7,q8 int64
var q9,ra,rb,rc,rd,aD,fN,re,fO,aE,fP,aF,fQ,rf,fR,fS int64
var fT,rg,fU,fV,fW,rh,fX,fY,fZ,ri,rj,f0,f1,rk,f2,f3 int64
var rl,f4,f5,rm,f6,f7,rn,f8,f9,ro,rp,aG,rq,ga,rr,rs int64
var rt,ru,rv,rw,rx,ry,rz,rA,rB,aH,gb,rC,rD,rE,rF,rG int64
var rH,aI,gc,rI,gd,aJ,ge,aK,gf,rJ,gg,gh,gi,rK,gj,gk int64
var gl,rL,gm,gn,gp,rM,rN,gq,gr,rO,gs,gt,rP,gu,gv,rQ int64
var gw,gx,rR,gy,gz,rS,rT,aL,rU,gA,rV,rW,rX,rY,rZ,r0 int64
var r1,r2,r3,r4,r5,aM,gB,r6,r7,r8,r9,sa,sb,aN,gC,sc int64
var aO,gD,gE,aP,gF,sd,gG,gH,gI,se,gJ,gK,gL,sf,gM,gN int64
var gO,sg,sh,gP,gQ,si,gR,gS,sj,gT,gU,sk,gV,gW,sl,gX int64
var gY,sm,sn,aQ,so,gZ,sp,sq,sr,ss,st,su,sv,sw,sx,sy int64
var sz,aR,g0,sA,sB,sC,sD,sE,sF,aS,g1,sG,g2,aT,g3,aU int64
var g4,sH,g5,g6,g7,sI,g8,g9,ha,sJ,hb,hc,hd,sK,sL,he int64
var hf,sM,hg,hh,sN,hi,hj,sO,hk,hl,sP,hm,hn,sQ,sR,aV int64
var sS,ho,sT,sU,sV,sW,sX,sY,aW,sZ,hp,s0,s1,s2,s3,s4 int64
var s5,s6,s7,s8,s9,aX,hq,ta,hr,aY,hs,aZ,ht,tb,hu,hv int64
var hw,tc,hx,hy,hz,td,hA,hB,hC,te,tf,hD,hE,tg,hF,hG int64
var th,hH,hI,ti,hJ,hK,tj,hL,hM,tk,tl,a0,tm,hN,tn,to int64
var tp,tq,tr,ts,tt,tu,tv,tw,tx,a1,hO,ty,tz,tA,tB,tC int64
var tD,a2,hP,tE,hQ,a3,hR,a4,hS,tF,hT,hU,hV,tG,hW,hX int64
var hY,tH,hZ,h0,h1,tI,tJ,h2,h3,tK,h4,h5,tL,h6,h7,tM int64
var h8,h9,tN,ia,ib,tO,tP,a5,tQ,ic,tR,tS,tT,tU,tV,tW int64
var tX,tY,tZ,t0,t1,a6,id,t2,t3,t4,t5,t6,t7,a7,ie,t8 int64
var a8,ig,ih,a9,ii,t9,ij,ik,il,ua,im,in,io,ub,ip,iq int64
var ir,uc,ud,is,it,ue,iu,iv,uf,iw,ix,ug,iy,iz,uh,iA int64
var iB,ui,uj,ba,uk,iC,ul,um,un,uo,up,uq,ur,us,ut,uu int64
var uv,bb,iD,uw,ux,uy,uz,uA,uB,bc,iE,uC,iF,bd,iG,be int64
var iH,uD,iI,iJ,iK,uE,iL,iM,iN,uF,iO,iP,iQ,uG,uH,iR int64
var iS,uI,iT,iU,uJ,iV,iW,uK,iX,iY,uL,iZ,i0,uM,uN,bf int64
var uO,i1,uP,uQ,uR,uS,uT,uU,bg,uV,i2,uW,uX,uY,uZ,u0 int64
var u1,u2,u3,u4,u5,bh,i3,u6,i4,bi,i5,bj,i6,u7,i7,i8 int64
var i9,u8,ja,jb,jc,u9,jd,je,jf,va,vb,jg,jh,vc,ji,jj int64
var vd,jk,jl,ve,jm,jn,vf,jo,jp,vg,vh,bk,vi,jq,vj,vk int64
var vl,vm,vn,vo,vp,vq,vr,vs,vt,bl,jr,vu,vv,vw,vx,vy int64
var vz,bm,js,vA,jt,bn,ju,bo,jv,vB,jw,jx,jy,vC,jz,jA int64
var jB,vD,jC,jD,jE,vE,vF,jF,jG,vG,jH,jI,vH,jJ,jK,vI int64
var jL,jM,vJ,jN,jO,vK,vL,bp,vM,jP,vN,vO,vP,vQ,vR,vS int64
var vT,vU,vV,vW,vX,bq,jQ,vY,vZ,v0,v1,v2,v3,br,jR,v4 int64
var bs,jS,jT,bt,jU,v5,jV,jW,jX,v6,jY,jZ,j0,v7,j1,j2 int64
var j3,v8,v9,j4,j5,wa,j6,j7,wb,j8,j9,wc,ka,kb,wd,kc int64
var kd,we,wf,bu,wg,ke,wh,wi,wj,wk,wl,wm,wn,wo,wp,wq int64
var wr,bv,kf,ws,wt,wu,wv,ww,wx,bw,kg,wy,kh,bx,ki,by int64
var kj,wz,kk,kl,km,wA,kn,ko,kp,wB,kq,kr,ks,wC,wD,kt int64
var ku,wE,kv,kw,wF,kx,ky,wG,kz,kA,wH,kB,kC,wI,wJ,bz int64
var wK,kD,wL,wM,wN,wO,wP,wQ,wR,wS,wT,wU,wV,bA,kE,wW int64
var wX,wY,wZ,w0,w1,bB,kF,w2,bC,kG,kH,bD,kI,w3,kJ,kK int64
var kL,w4,kM,kN,kO,w5,kP,kQ,kR,w6,w7,kS,kT,w8,kU,kV int64
var w9,kW,kX,xa,kY,kZ,xb,k0,k1,xc,xd,bE,xe,k2,xf,xg int64
var xh,xi,xj,xk,xl,xm,xn,xo,xp,bF,k3,xq,xr,xs,xt,xu int64
var xv,bG,k4,bH,k5,bI,k6,k7,k8,k9,la,lb,lc,ld,le,lf int64
var lg,lh,li,lj,lk,ll,lm,ln,lo,lp,lq int64
xw=m.G0
lr=208
d=xw-lr
m.G0=d
ls=200
base.MemoryCopy(m,d,l0,ls)
lt=d+184
lR= *(*int64)(unsafe.Add(c,uint32(lt)))
lu=d+144
lS= *(*int64)(unsafe.Add(c,uint32(lu)))
lv=d+104
lT= *(*int64)(unsafe.Add(c,uint32(lv)))
lw=d- -64
lU= *(*int64)(unsafe.Add(c,uint32(lw)))
lx=d+24
lV= *(*int64)(unsafe.Add(c,uint32(lx)))
lW=lR^(lS^(lT^(lU^lV)))
b=1
ly=d+168
lX= *(*int64)(unsafe.Add(c,uint32(ly)))
lz=d+128
lY= *(*int64)(unsafe.Add(c,uint32(lz)))
lA=d+88
lZ= *(*int64)(unsafe.Add(c,uint32(lA)))
lB=d+48
l1= *(*int64)(unsafe.Add(c,uint32(lB)))
lC=d+8
l2= *(*int64)(unsafe.Add(c,uint32(lC)))
l3=lX^(lY^(lZ^(l1^l2)))
C=base.I64_rotl(lW,b)^l3
lD=d+56
l4= *(*int64)(unsafe.Add(c,uint32(lD)))
e=6
bJ=base.I64_rotl(C^l4,e)
lE=d+160
l5= *(*int64)(unsafe.Add(c,uint32(lE)))
lF=d+120
l6= *(*int64)(unsafe.Add(c,uint32(lF)))
lG=d+80
l7= *(*int64)(unsafe.Add(c,uint32(lG)))
lH=d+40
l8= *(*int64)(unsafe.Add(c,uint32(lH)))
l9= *(*int64)(unsafe.Add(c,uint32(d)))
ma=l5^(l6^(l7^(l8^l9)))
lI=d+176
mb= *(*int64)(unsafe.Add(c,uint32(lI)))
lJ=d+136
mc= *(*int64)(unsafe.Add(c,uint32(lJ)))
lK=d+96
md= *(*int64)(unsafe.Add(c,uint32(lK)))
lL=d+16
me= *(*int64)(unsafe.Add(c,uint32(lL)))
mf=mb^(mc^(md^(l4^me)))
D=ma^base.I64_rotl(mf,b)
bK=base.I64_rotl(D^l2,b)
a= -1
lM=d+192
mg= *(*int64)(unsafe.Add(c,uint32(lM)))
lN=d+152
mh= *(*int64)(unsafe.Add(c,uint32(lN)))
lO=d+112
mi= *(*int64)(unsafe.Add(c,uint32(lO)))
lP=d+72
mj= *(*int64)(unsafe.Add(c,uint32(lP)))
lQ=d+32
mk= *(*int64)(unsafe.Add(c,uint32(lQ)))
ml=mg^(mh^(mi^(mj^mk)))
E=ml^base.I64_rotl(l3,b)
f=18
bL=base.I64_rotl(E^l5,f)
mm=bJ&(bK^a)^bL
F=lW^base.I64_rotl(ma,b)
g=14
bM=base.I64_rotl(F^mg,g)
h=44
bN=base.I64_rotl(l1^D,h)
bO=E^l9
mn=bM^bN&(bO^a)
G=base.I64_rotl(ml,b)^mf
i=56
bP=base.I64_rotl(G^lR,i)
j=36
bQ=base.I64_rotl(E^l8,j)
k=27
bR=base.I64_rotl(F^mk,k)
mo=bP^bQ&(bR^a)
l=61
bS=base.I64_rotl(C^mb,l)
n=20
bT=base.I64_rotl(F^mj,n)
o=28
bU=base.I64_rotl(G^lV,o)
mp=bS^bT&(bU^a)
p=2
bV=base.I64_rotl(D^lX,p)
q=55
bW=base.I64_rotl(G^lU,q)
r=62
bX=base.I64_rotl(C^me,r)
mq=bV^bW&(bX^a)
mr=mm^mn^mo^mp^mq
s=25
bY=base.I64_rotl(G^lT,s)
t=8
bZ=base.I64_rotl(F^mh,t)
ms=bY^bL&(bZ^a)
u=3
b0=base.I64_rotl(E^l7,u)
v=45
b1=base.I64_rotl(D^lY,v)
mt=b0^bS&(b1^a)
w=39
b2=base.I64_rotl(F^mi,w)
x=41
b3=base.I64_rotl(E^l6,x)
mu=b2^bV&(b3^a)
y=21
b4=base.I64_rotl(G^lS,y)
z=43
b5=base.I64_rotl(C^md,z)
mv=bM&(b4^a)^b5
A=10
b6=base.I64_rotl(D^lZ,A)
B=15
b7=base.I64_rotl(C^mc,B)
mw=b6^bP&(b7^a)
mx=ms^mt^mu^mv^mw
H=base.I64_rotl(mr,b)^mx
my=bR&(bP^a)^b7
b8=base.I64_rotl(H^my,y)
mz=bX&(bV^a)^b3
mA=bK&(bL^a)^bZ
mB=b4^bO&(bM^a)
mC=bU&(bS^a)^b1
mD=mz^(mA^mB)^mC^my
mE=bZ&(bY^a)^bJ
mF=bW^b3&(b2^a)
mG=b7&(b6^a)^bQ
mH=b1&(b0^a)^bT
mI=b4&(b5^a)^bN
mJ=mE^(mF^(mG^mH)^mI)
I=base.I64_rotl(mD,b)^mJ
b9=base.I64_rotl(I^ms,z)
mK=b2&(bW^a)^bX
mL=b6&(bQ^a)^bR
mM=bO^b5&(bN^a)^b
mN=bU^b0&(bT^a)
mO=bY&(bJ^a)^bK
mP=mK^(mL^(mM^mN)^mO)
J=mP^base.I64_rotl(mx,b)
ca=base.I64_rotl(J^mH,h)
mQ=b8&(b9^a)^ca
cb=base.I64_rotl(J^mG,v)
K=base.I64_rotl(mJ,b)^mr
cc=base.I64_rotl(K^mO,u)
L=mD^base.I64_rotl(mP,b)
cd=base.I64_rotl(L^mp,n)
mR=cb&(cc^a)^cd
ce=base.I64_rotl(I^mt,e)
cf=base.I64_rotl(L^mo,t)
cg=base.I64_rotl(H^mA,s)
mS=ce^cf&(cg^a)
ch=base.I64_rotl(K^mN,j)
ci=base.I64_rotl(I^mw,B)
cj=base.I64_rotl(J^mE,A)
mT=ch^ci&(cj^a)
ck=base.I64_rotl(H^mC,q)
cl=base.I64_rotl(K^mL,x)
cm=base.I64_rotl(L^mm,w)
mU=ck^cl&(cm^a)
mV=mQ^mR^mS^mT^mU
cn=base.I64_rotl(L^mq,g)
co=K^mM
mW=cn^ca&(co^a)
cp=base.I64_rotl(I^mu,l)
cq=base.I64_rotl(H^mB,o)
mX=cp^cd&(cq^a)
cr=base.I64_rotl(K^mK,f)
cs=base.I64_rotl(J^mI,b)
mY=cr^ce&(cs^a)
ct=base.I64_rotl(H^mz,i)
cu=base.I64_rotl(L^mn,k)
mZ=ct^ch&(cu^a)
cv=base.I64_rotl(J^mF,p)
cw=base.I64_rotl(I^mv,r)
m0=cv^ck&(cw^a)
m1=mW^mX^mY^mZ^m0
N=base.I64_rotl(mV,b)^m1
m2=co^b9&(ca^a)^32898
cx=N^m2
m3=cw&(cv^a)^cl
m4=cu&(ct^a)^ci
m5=cs&(cr^a)^cf
m6=cq&(cp^a)^cb
m7=b8^co&(cn^a)
m8=m3^(m4^(m5^(m6^m7)))
O=base.I64_rotl(m8,b)^mV
m9=cr&(cf^a)^cg
cy=base.I64_rotl(O^m9,z)
na=cv&(cl^a)^cm
nb=ct&(ci^a)^cj
nc=cn&(b8^a)^b9
nd=cp&(cb^a)^cc
ne=na^(nb^(nc^nd^m9))
nf=cg&(ce^a)^cs
ng=cc&(cd^a)^cq
nh=cj&(ch^a)^cu
ni=cm&(ck^a)^cw
nj=nf^(m2^ng)^nh^ni
P=base.I64_rotl(ne,b)^nj
cz=base.I64_rotl(P^mR,h)
nk=cx^cy&(cz^a)^ -9223372036854742902
cA=base.I64_rotl(nf^N,u)
Q=base.I64_rotl(nj,b)^m8
cB=base.I64_rotl(Q^mX,n)
R=base.I64_rotl(m1,b)^ne
cC=base.I64_rotl(R^m7,o)
nl=cA&(cB^a)^cC
cD=base.I64_rotl(P^mQ,b)
cE=base.I64_rotl(R^m5,s)
cF=base.I64_rotl(O^nd,e)
nm=cD^cE&(cF^a)
cG=base.I64_rotl(Q^mW,k)
cH=base.I64_rotl(P^mS,A)
cI=base.I64_rotl(N^ng,j)
nn=cG^cH&(cI^a)
cJ=base.I64_rotl(O^nc,r)
cK=base.I64_rotl(Q^mY,w)
cL=base.I64_rotl(R^m6,q)
no=cJ^cK&(cL^a)
np=nk^nl^nm^nn^no
cM=base.I64_rotl(R^m4,y)
cN=base.I64_rotl(Q^m0,g)
nq=cM^cx&(cN^a)
cO=base.I64_rotl(P^mT,v)
cP=base.I64_rotl(O^na,l)
nr=cO^cC&(cP^a)
cQ=base.I64_rotl(Q^mZ,t)
cR=base.I64_rotl(N^ni,f)
ns=cQ^cD&(cR^a)
cS=base.I64_rotl(O^nb,B)
cT=base.I64_rotl(R^m3,i)
nt=cS^cG&(cT^a)
cU=base.I64_rotl(P^mU,p)
cV=base.I64_rotl(N^nh,x)
nu=cJ&(cU^a)^cV
nv=nq^nr^ns^nt^nu
S=base.I64_rotl(np,b)^nv
nw=cL&(cJ^a)^cU
cW=base.I64_rotl(S^nw,g)
nx=cF&(cD^a)^cR
ny=cz&(cx^a)^cN
nz=cB&(cC^a)^cP
nA=cI&(cG^a)^cT
nB=nx^(ny^nz)^nA^nw
nC=cR&(cQ^a)^cE
nD=cN&(cM^a)^cy
nE=cP&(cO^a)^cA
nF=cT&(cS^a)^cH
nG=cU&(cV^a)^cK
nH=nC^(nD^nE)^nF^nG
T=base.I64_rotl(nB,b)^nH
cX=base.I64_rotl(T^nt,y)
nI=cV&(cK^a)^cL
nJ=cM&(cy^a)^cz
nK=cO&(cA^a)^cB
nL=cQ&(cE^a)^cF
nM=cS&(cH^a)^cI
nN=nI^(nJ^nK^nL^nM)
U=nN^base.I64_rotl(nv,b)
cY=base.I64_rotl(U^nC,z)
nO=cW&(cX^a)^cY
cZ=base.I64_rotl(nG^U,l)
V=base.I64_rotl(nH,b)^np
c0=base.I64_rotl(V^nM,v)
W=base.I64_rotl(nN,b)^nB
c1=base.I64_rotl(W^nm,u)
nP=cZ&(c0^a)^c1
c2=base.I64_rotl(T^ns,s)
c3=base.I64_rotl(W^no,f)
c4=base.I64_rotl(S^nA,t)
nQ=c2^c3&(c4^a)
c5=base.I64_rotl(V^nL,A)
c6=base.I64_rotl(T^nu,i)
c7=base.I64_rotl(U^nF,B)
nR=c5^c6&(c7^a)
c8=base.I64_rotl(S^nx,w)
c9=base.I64_rotl(V^nI,p)
da=base.I64_rotl(W^nn,x)
nS=c8^c9&(da^a)
nT=nO^nP^nQ^nR^nS
db=W^nk
dc=base.I64_rotl(V^nK,h)
nU=db^cY&(dc^a)^ -9223372034707259392
dd=base.I64_rotl(T^nq,o)
de=base.I64_rotl(S^nz,n)
nV=dd^c1&(de^a)
df=base.I64_rotl(V^nJ,b)
dg=base.I64_rotl(U^nE,e)
nW=df^c2&(dg^a)
dh=base.I64_rotl(S^ny,k)
di=base.I64_rotl(W^nl,j)
nX=dh^c5&(di^a)
dj=base.I64_rotl(U^nD,r)
dk=base.I64_rotl(T^nr,q)
nY=dj^c8&(dk^a)
nZ=nU^nV^nW^nX^nY
X=base.I64_rotl(nT,b)^nZ
n0=c0&(c1^a)^de
dl=base.I64_rotl(X^n0,h)
n1=da&(c8^a)^dk
n2=c7&(c5^a)^di
n3=cX&(cY^a)^dc
n4=c4&(c2^a)^dg
n5=n1^(n2^(n3^n0^n4))
n6=dg&(df^a)^c3
n7=dc&(db^a)^cW
n8=de&(dd^a)^cZ
n9=di&(dh^a)^c6
oa=dk&(dj^a)^c9
ob=n6^(n7^n8)^n9^oa
Y=base.I64_rotl(n5,b)^ob
dm=Y^nU
oc=dj&(c9^a)^da
od=dh&(c6^a)^c7
oe=df&(c3^a)^c4
of=db&(cW^a)^cX
og=dd&(cZ^a)^c0
oh=oc^(od^(oe^(of^og)))
Z=oh^base.I64_rotl(nZ,b)
dn=base.I64_rotl(Z^oa,g)
oi=dl&(dm^a)^dn
aa=base.I64_rotl(oh,b)^n5
do=base.I64_rotl(aa^nS,l)
dp=base.I64_rotl(Z^n8,n)
ab=base.I64_rotl(ob,b)^nT
dq=base.I64_rotl(ab^of,o)
oj=do^dp&(dq^a)
dr=base.I64_rotl(Y^nY,f)
ds=base.I64_rotl(aa^nP,e)
dt=base.I64_rotl(X^n3,b)
ok=dr^ds&(dt^a)
du=base.I64_rotl(ab^oc,i)
dv=base.I64_rotl(Y^nV,j)
dw=base.I64_rotl(Z^n7,k)
ol=du^dv&(dw^a)
dx=base.I64_rotl(X^n1,p)
dy=base.I64_rotl(ab^og,q)
dz=base.I64_rotl(aa^nO,r)
om=dx^dy&(dz^a)
on=oi^oj^ok^ol^om
dA=base.I64_rotl(aa^nQ,z)
dB=base.I64_rotl(ab^od,y)
oo=dA^dn&(dB^a)
dC=base.I64_rotl(Y^nW,u)
dD=base.I64_rotl(X^n2,v)
op=dC^do&(dD^a)
dE=base.I64_rotl(ab^oe,s)
dF=base.I64_rotl(Z^n9,t)
oq=dE^dr&(dF^a)
dG=base.I64_rotl(X^n4,A)
dH=base.I64_rotl(aa^nR,B)
or=dG^du&(dH^a)
dI=base.I64_rotl(Z^n6,w)
dJ=base.I64_rotl(Y^nX,x)
os=dI^dx&(dJ^a)
ot=oo^op^oq^or^os
ac=base.I64_rotl(on,b)^ot
ou=dw&(du^a)^dH
dK=base.I64_rotl(ac^ou,y)
ov=dt&(dr^a)^dF
ow=dm&(dn^a)^dB
ox=dq&(do^a)^dD
oy=dz&(dx^a)^dJ
oz=ov^(ow^ox)^ou^oy
oA=dJ&(dI^a)^dy
oB=dH&(dG^a)^dv
oC=dB&(dA^a)^dl
oD=dD&(dC^a)^dp
oE=dF&(dE^a)^ds
oF=oA^(oB^(oC^oD^oE))
ad=base.I64_rotl(oz,b)^oF
dL=base.I64_rotl(ad^oq,z)
oG=dG&(dv^a)^dw
oH=dm^dA&(dl^a)^32907
oI=dC&(dp^a)^dq
oJ=dE&(ds^a)^dt
oK=dI&(dy^a)^dz
oL=oG^(oH^oI^oJ)^oK
ae=oL^base.I64_rotl(ot,b)
dM=base.I64_rotl(ae^oD,h)
oM=dK&(dL^a)^dM
dN=base.I64_rotl(oB^ae,v)
af=base.I64_rotl(oF,b)^on
dO=base.I64_rotl(af^oJ,u)
ag=base.I64_rotl(oL,b)^oz
dP=base.I64_rotl(ag^oj,n)
oN=dN&(dO^a)^dP
dQ=base.I64_rotl(ad^op,e)
dR=base.I64_rotl(ag^ol,t)
dS=base.I64_rotl(ac^ov,s)
oO=dQ^dR&(dS^a)
dT=base.I64_rotl(af^oI,j)
dU=base.I64_rotl(ad^or,B)
dV=base.I64_rotl(ae^oE,A)
oP=dT^dU&(dV^a)
dW=base.I64_rotl(ac^ox,q)
dX=base.I64_rotl(af^oG,x)
dY=base.I64_rotl(ag^ok,w)
oQ=dW^dX&(dY^a)
oR=oM^oN^oO^oP^oQ
dZ=af^oH
d0=base.I64_rotl(ag^om,g)
oS=dM&(dZ^a)^d0
d1=base.I64_rotl(ad^os,l)
d2=base.I64_rotl(ac^ow,o)
oT=d1^dP&(d2^a)
d3=base.I64_rotl(af^oK,f)
d4=base.I64_rotl(ae^oC,b)
oU=d3^dQ&(d4^a)
d5=base.I64_rotl(ac^oy,i)
d6=base.I64_rotl(ag^oi,k)
oV=d5^dT&(d6^a)
d7=base.I64_rotl(ae^oA,p)
d8=base.I64_rotl(ad^oo,r)
oW=d7^dW&(d8^a)
oX=oS^oT^oU^oV^oW
ah=base.I64_rotl(oR,b)^oX
oY=2147483649
oZ=dZ^dL&(dM^a)^oY
d9=ah^oZ
o0=d8&(d7^a)^dX
o1=d6&(d5^a)^dU
o2=d4&(d3^a)^dR
o3=dZ&(d0^a)^dK
o4=d2&(d1^a)^dN
o5=o0^(o1^(o2^(o3^o4)))
ai=base.I64_rotl(o5,b)^oR
o6=d3&(dR^a)^dS
ea=base.I64_rotl(ai^o6,z)
o7=d5&(dU^a)^dV
o8=d0&(dK^a)^dL
o9=d1&(dN^a)^dO
pa=d7&(dX^a)^dY
pb=o7^(o8^o9^o6)^pa
pc=dV&(dT^a)^d6
pd=dS&(dQ^a)^d4
pe=dO&(dP^a)^d2
pf=dY&(dW^a)^d8
pg=pc^(pd^(oZ^pe))^pf
aj=base.I64_rotl(pb,b)^pg
eb=base.I64_rotl(aj^oN,h)
ph= -9223372034707259263
pi=d9^ea&(eb^a)^ph
ec=base.I64_rotl(pd^ah,u)
ak=base.I64_rotl(pg,b)^o5
ed=base.I64_rotl(ak^oT,n)
al=base.I64_rotl(oX,b)^pb
ee=base.I64_rotl(al^o3,o)
pj=ec&(ed^a)^ee
ef=base.I64_rotl(aj^oM,b)
eg=base.I64_rotl(al^o2,s)
eh=base.I64_rotl(ai^o9,e)
pk=ef^eg&(eh^a)
ei=base.I64_rotl(ak^oS,k)
ej=base.I64_rotl(aj^oO,A)
ek=base.I64_rotl(ah^pe,j)
pl=ei^ej&(ek^a)
el=base.I64_rotl(ai^o8,r)
em=base.I64_rotl(ak^oU,w)
en=base.I64_rotl(al^o4,q)
pm=el^em&(en^a)
pn=pi^pj^pk^pl^pm
eo=base.I64_rotl(al^o1,y)
ep=base.I64_rotl(ak^oW,g)
po=eo^d9&(ep^a)
eq=base.I64_rotl(ai^pa,l)
er=base.I64_rotl(aj^oP,v)
pp=ee&(eq^a)^er
es=base.I64_rotl(ak^oV,t)
et=base.I64_rotl(ah^pf,f)
pq=es^ef&(et^a)
eu=base.I64_rotl(ai^o7,B)
ev=base.I64_rotl(al^o0,i)
pr=eu^ei&(ev^a)
ew=base.I64_rotl(aj^oQ,p)
ex=base.I64_rotl(ah^pc,x)
ps=el&(ew^a)^ex
pt=po^pp^pq^pr^ps
am=base.I64_rotl(pn,b)^pt
pu=en&(el^a)^ew
ey=base.I64_rotl(am^pu,g)
pv=eh&(ef^a)^et
pw=eb&(d9^a)^ep
px=ed&(ee^a)^eq
py=ek&(ei^a)^ev
pz=pv^(pw^px)^py^pu
pA=et&(es^a)^eg
pB=ep&(eo^a)^ea
pC=eq&(er^a)^ec
pD=ev&(eu^a)^ej
pE=ew&(ex^a)^em
pF=pA^(pB^pC)^pD^pE
an=base.I64_rotl(pz,b)^pF
ez=base.I64_rotl(an^pr,y)
pG=ex&(em^a)^en
pH=eo&(ea^a)^eb
pI=er&(ec^a)^ed
pJ=es&(eg^a)^eh
pK=eu&(ej^a)^ek
pL=pG^(pH^pI^pJ^pK)
ao=base.I64_rotl(pt,b)^pL
eA=base.I64_rotl(ao^pA,z)
pM=ey&(ez^a)^eA
eB=base.I64_rotl(pE^ao,l)
ap=base.I64_rotl(pF,b)^pn
eC=base.I64_rotl(ap^pK,v)
aq=base.I64_rotl(pL,b)^pz
eD=base.I64_rotl(aq^pk,u)
pN=eB&(eC^a)^eD
eE=base.I64_rotl(an^pq,s)
eF=base.I64_rotl(aq^pm,f)
eG=base.I64_rotl(am^py,t)
pO=eE^eF&(eG^a)
eH=base.I64_rotl(ap^pJ,A)
eI=base.I64_rotl(an^ps,i)
eJ=base.I64_rotl(ao^pD,B)
pP=eH^eI&(eJ^a)
eK=base.I64_rotl(am^pv,w)
eL=base.I64_rotl(ap^pG,p)
eM=base.I64_rotl(aq^pl,x)
pQ=eK^eL&(eM^a)
pR=pM^pN^pO^pP^pQ
eN=aq^pi
eO=base.I64_rotl(ap^pI,h)
pS=eN^eA&(eO^a)^ -9223372036854743031
eP=base.I64_rotl(an^po,o)
eQ=base.I64_rotl(am^px,n)
pT=eP^eD&(eQ^a)
eR=base.I64_rotl(ap^pH,b)
eS=base.I64_rotl(ao^pC,e)
pU=eR^eE&(eS^a)
eT=base.I64_rotl(am^pw,k)
eU=base.I64_rotl(aq^pj,j)
pV=eT^eH&(eU^a)
eV=base.I64_rotl(ao^pB,r)
eW=base.I64_rotl(an^pp,q)
pW=eV^eK&(eW^a)
pX=pS^pT^pU^pV^pW
ar=base.I64_rotl(pR,b)^pX
pY=eC&(eD^a)^eQ
eX=base.I64_rotl(ar^pY,h)
pZ=eM&(eK^a)^eW
p0=eJ&(eH^a)^eU
p1=ez&(eA^a)^eO
p2=eG&(eE^a)^eS
p3=pZ^(p0^(p1^pY^p2))
p4=eS&(eR^a)^eF
p5=eO&(eN^a)^ey
p6=eQ&(eP^a)^eB
p7=eU&(eT^a)^eI
p8=eW&(eV^a)^eL
p9=p4^(p5^p6)^p7^p8
as=base.I64_rotl(p3,b)^p9
eY=as^pS
qa=eV&(eL^a)^eM
qb=eT&(eI^a)^eJ
qc=eR&(eF^a)^eG
qd=eN&(ey^a)^ez
qe=eP&(eB^a)^eC
qf=qa^(qb^(qc^(qd^qe)))
at=qf^base.I64_rotl(pX,b)
eZ=base.I64_rotl(at^p8,g)
qg=eX&(eY^a)^eZ
au=base.I64_rotl(qf,b)^p3
e0=base.I64_rotl(au^pQ,l)
e1=base.I64_rotl(at^p6,n)
av=base.I64_rotl(p9,b)^pR
e2=base.I64_rotl(av^qd,o)
qh=e0^e1&(e2^a)
e3=base.I64_rotl(as^pW,f)
e4=base.I64_rotl(au^pN,e)
e5=base.I64_rotl(ar^p1,b)
qi=e3^e4&(e5^a)
e6=base.I64_rotl(av^qa,i)
e7=base.I64_rotl(as^pT,j)
e8=base.I64_rotl(at^p5,k)
qj=e6^e7&(e8^a)
e9=base.I64_rotl(ar^pZ,p)
fa=base.I64_rotl(av^qe,q)
fb=base.I64_rotl(au^pM,r)
qk=e9^fa&(fb^a)
ql=qg^qh^qi^qj^qk
fc=base.I64_rotl(au^pO,z)
fd=base.I64_rotl(av^qb,y)
qm=fc^eZ&(fd^a)
fe=base.I64_rotl(as^pU,u)
ff=base.I64_rotl(ar^p0,v)
qn=fe^e0&(ff^a)
fg=base.I64_rotl(av^qc,s)
fh=base.I64_rotl(at^p7,t)
qo=fg^e3&(fh^a)
fi=base.I64_rotl(ar^p2,A)
fj=base.I64_rotl(au^pP,B)
qp=fi^e6&(fj^a)
fk=base.I64_rotl(at^p4,w)
fl=base.I64_rotl(as^pV,x)
qq=fk^e9&(fl^a)
qr=qm^qn^qo^qp^qq
aw=base.I64_rotl(ql,b)^qr
qs=e8&(e6^a)^fj
fm=base.I64_rotl(aw^qs,y)
qt=e5&(e3^a)^fh
qu=eY&(eZ^a)^fd
qv=e2&(e0^a)^ff
qw=fb&(e9^a)^fl
qx=qt^(qu^qv)^qs^qw
qy=fl&(fk^a)^fa
qz=fj&(fi^a)^e7
qA=fd&(fc^a)^eX
qB=ff&(fe^a)^e1
qC=fh&(fg^a)^e4
qD=qy^(qz^(qA^qB^qC))
ax=base.I64_rotl(qx,b)^qD
fn=base.I64_rotl(ax^qo,z)
qE=fi&(e7^a)^e8
qF=eY^fc&(eX^a)^138
qG=fe&(e1^a)^e2
qH=fg&(e4^a)^e5
qI=fk&(fa^a)^fb
qJ=qE^(qF^qG^qH)^qI
ay=qJ^base.I64_rotl(qr,b)
fo=base.I64_rotl(ay^qB,h)
qK=fm&(fn^a)^fo
fp=base.I64_rotl(qz^ay,v)
az=base.I64_rotl(qD,b)^ql
fq=base.I64_rotl(az^qH,u)
aA=base.I64_rotl(qJ,b)^qx
fr=base.I64_rotl(aA^qh,n)
qL=fp&(fq^a)^fr
fs=base.I64_rotl(ax^qn,e)
ft=base.I64_rotl(aA^qj,t)
fu=base.I64_rotl(aw^qt,s)
qM=fs^ft&(fu^a)
fv=base.I64_rotl(az^qG,j)
fw=base.I64_rotl(ax^qp,B)
fx=base.I64_rotl(ay^qC,A)
qN=fv^fw&(fx^a)
fy=base.I64_rotl(aw^qv,q)
fz=base.I64_rotl(az^qE,x)
fA=base.I64_rotl(aA^qi,w)
qO=fy^fz&(fA^a)
qP=qK^qL^qM^qN^qO
fB=az^qF
fC=base.I64_rotl(aA^qk,g)
qQ=fo&(fB^a)^fC
fD=base.I64_rotl(ax^qq,l)
fE=base.I64_rotl(aw^qu,o)
qR=fD^fr&(fE^a)
fF=base.I64_rotl(az^qI,f)
fG=base.I64_rotl(ay^qA,b)
qS=fF^fs&(fG^a)
fH=base.I64_rotl(aw^qw,i)
fI=base.I64_rotl(aA^qg,k)
qT=fH^fv&(fI^a)
fJ=base.I64_rotl(ay^qy,p)
fK=base.I64_rotl(ax^qm,r)
qU=fJ^fy&(fK^a)
qV=qQ^qR^qS^qT^qU
aB=base.I64_rotl(qP,b)^qV
qW=fB^fn&(fo^a)^136
fL=aB^qW
qX=fK&(fJ^a)^fz
qY=fI&(fH^a)^fw
qZ=fG&(fF^a)^ft
q0=fB&(fC^a)^fm
q1=fE&(fD^a)^fp
q2=qX^(qY^(qZ^(q0^q1)))
aC=base.I64_rotl(q2,b)^qP
q3=fF&(ft^a)^fu
fM=base.I64_rotl(aC^q3,z)
q4=fH&(fw^a)^fx
q5=fC&(fm^a)^fn
q6=fD&(fp^a)^fq
q7=fJ&(fz^a)^fA
q8=q4^(q5^q6^q3)^q7
q9=fx&(fv^a)^fI
ra=fu&(fs^a)^fG
rb=fq&(fr^a)^fE
rc=fA&(fy^a)^fK
rd=q9^(ra^(qW^rb))^rc
aD=base.I64_rotl(q8,b)^rd
fN=base.I64_rotl(aD^qL,h)
re=fL^fM&(fN^a)^2147516425
fO=base.I64_rotl(ra^aB,u)
aE=base.I64_rotl(rd,b)^q2
fP=base.I64_rotl(aE^qR,n)
aF=base.I64_rotl(qV,b)^q8
fQ=base.I64_rotl(aF^q0,o)
rf=fO&(fP^a)^fQ
fR=base.I64_rotl(aD^qK,b)
fS=base.I64_rotl(aF^qZ,s)
fT=base.I64_rotl(aC^q6,e)
rg=fR^fS&(fT^a)
fU=base.I64_rotl(aE^qQ,k)
fV=base.I64_rotl(aD^qM,A)
fW=base.I64_rotl(aB^rb,j)
rh=fU^fV&(fW^a)
fX=base.I64_rotl(aC^q5,r)
fY=base.I64_rotl(aE^qS,w)
fZ=base.I64_rotl(aF^q1,q)
ri=fX^fY&(fZ^a)
rj=re^rf^rg^rh^ri
f0=base.I64_rotl(aF^qY,y)
f1=base.I64_rotl(aE^qU,g)
rk=f0^fL&(f1^a)
f2=base.I64_rotl(aC^q7,l)
f3=base.I64_rotl(aD^qN,v)
rl=fQ&(f2^a)^f3
f4=base.I64_rotl(aE^qT,t)
f5=base.I64_rotl(aB^rc,f)
rm=f4^fR&(f5^a)
f6=base.I64_rotl(aC^q4,B)
f7=base.I64_rotl(aF^qX,i)
rn=f6^fU&(f7^a)
f8=base.I64_rotl(aD^qO,p)
f9=base.I64_rotl(aB^q9,x)
ro=fX&(f8^a)^f9
rp=rk^rl^rm^rn^ro
aG=base.I64_rotl(rj,b)^rp
rq=fZ&(fX^a)^f8
ga=base.I64_rotl(aG^rq,g)
rr=fT&(fR^a)^f5
rs=fN&(fL^a)^f1
rt=fP&(fQ^a)^f2
ru=fW&(fU^a)^f7
rv=rr^(rs^rt)^ru^rq
rw=f5&(f4^a)^fS
rx=f1&(f0^a)^fM
ry=f2&(f3^a)^fO
rz=f7&(f6^a)^fV
rA=f8&(f9^a)^fY
rB=rw^(rx^ry)^rz^rA
aH=base.I64_rotl(rv,b)^rB
gb=base.I64_rotl(aH^rn,y)
rC=f9&(fY^a)^fZ
rD=f0&(fM^a)^fN
rE=f3&(fO^a)^fP
rF=f4&(fS^a)^fT
rG=f6&(fV^a)^fW
rH=rC^(rD^rE^rF^rG)
aI=base.I64_rotl(rp,b)^rH
gc=base.I64_rotl(aI^rw,z)
rI=ga&(gb^a)^gc
gd=base.I64_rotl(rA^aI,l)
aJ=base.I64_rotl(rB,b)^rj
ge=base.I64_rotl(aJ^rG,v)
aK=base.I64_rotl(rH,b)^rv
gf=base.I64_rotl(aK^rg,u)
rJ=gd&(ge^a)^gf
gg=base.I64_rotl(aH^rm,s)
gh=base.I64_rotl(aK^ri,f)
gi=base.I64_rotl(aG^ru,t)
rK=gg^gh&(gi^a)
gj=base.I64_rotl(aJ^rF,A)
gk=base.I64_rotl(aH^ro,i)
gl=base.I64_rotl(aI^rz,B)
rL=gj^gk&(gl^a)
gm=base.I64_rotl(aG^rr,w)
gn=base.I64_rotl(aJ^rC,p)
gp=base.I64_rotl(aK^rh,x)
rM=gm^gn&(gp^a)
rN=rI^rJ^rK^rL^rM
gq=aK^re
gr=base.I64_rotl(aJ^rE,h)
rO=gq^gc&(gr^a)^2147483658
gs=base.I64_rotl(aH^rk,o)
gt=base.I64_rotl(aG^rt,n)
rP=gs^gf&(gt^a)
gu=base.I64_rotl(aJ^rD,b)
gv=base.I64_rotl(aI^ry,e)
rQ=gu^gg&(gv^a)
gw=base.I64_rotl(aG^rs,k)
gx=base.I64_rotl(aK^rf,j)
rR=gw^gj&(gx^a)
gy=base.I64_rotl(aI^rx,r)
gz=base.I64_rotl(aH^rl,q)
rS=gy^gm&(gz^a)
rT=rO^rP^rQ^rR^rS
aL=base.I64_rotl(rN,b)^rT
rU=ge&(gf^a)^gt
gA=base.I64_rotl(aL^rU,h)
rV=gp&(gm^a)^gz
rW=gl&(gj^a)^gx
rX=gb&(gc^a)^gr
rY=gi&(gg^a)^gv
rZ=rV^(rW^(rX^rU^rY))
r0=gv&(gu^a)^gh
r1=gr&(gq^a)^ga
r2=gt&(gs^a)^gd
r3=gx&(gw^a)^gk
r4=gz&(gy^a)^gn
r5=r0^(r1^r2)^r3^r4
aM=base.I64_rotl(rZ,b)^r5
gB=aM^rO
r6=gy&(gn^a)^gp
r7=gw&(gk^a)^gl
r8=gu&(gh^a)^gi
r9=gq&(ga^a)^gb
sa=gs&(gd^a)^ge
sb=r6^(r7^(r8^(r9^sa)))
aN=sb^base.I64_rotl(rT,b)
gC=base.I64_rotl(aN^r4,g)
sc=gA&(gB^a)^gC
aO=base.I64_rotl(sb,b)^rZ
gD=base.I64_rotl(aO^rM,l)
gE=base.I64_rotl(aN^r2,n)
aP=base.I64_rotl(r5,b)^rN
gF=base.I64_rotl(aP^r9,o)
sd=gD^gE&(gF^a)
gG=base.I64_rotl(aM^rS,f)
gH=base.I64_rotl(aO^rJ,e)
gI=base.I64_rotl(aL^rX,b)
se=gG^gH&(gI^a)
gJ=base.I64_rotl(aP^r6,i)
gK=base.I64_rotl(aM^rP,j)
gL=base.I64_rotl(aN^r1,k)
sf=gJ^gK&(gL^a)
gM=base.I64_rotl(aL^rV,p)
gN=base.I64_rotl(aP^sa,q)
gO=base.I64_rotl(aO^rI,r)
sg=gM^gN&(gO^a)
sh=sc^sd^se^sf^sg
gP=base.I64_rotl(aO^rK,z)
gQ=base.I64_rotl(aP^r7,y)
si=gP^gC&(gQ^a)
gR=base.I64_rotl(aM^rQ,u)
gS=base.I64_rotl(aL^rW,v)
sj=gR^gD&(gS^a)
gT=base.I64_rotl(aP^r8,s)
gU=base.I64_rotl(aN^r3,t)
sk=gT^gG&(gU^a)
gV=base.I64_rotl(aL^rY,A)
gW=base.I64_rotl(aO^rL,B)
sl=gV^gJ&(gW^a)
gX=base.I64_rotl(aN^r0,w)
gY=base.I64_rotl(aM^rR,x)
sm=gX^gM&(gY^a)
sn=si^sj^sk^sl^sm
aQ=base.I64_rotl(sh,b)^sn
so=gL&(gJ^a)^gW
gZ=base.I64_rotl(aQ^so,y)
sp=gI&(gG^a)^gU
sq=gB&(gC^a)^gQ
sr=gF&(gD^a)^gS
ss=gO&(gM^a)^gY
st=sp^(sq^sr)^so^ss
su=gY&(gX^a)^gN
sv=gW&(gV^a)^gK
sw=gQ&(gP^a)^gA
sx=gS&(gR^a)^gE
sy=gU&(gT^a)^gH
sz=su^(sv^(sw^sx^sy))
aR=base.I64_rotl(st,b)^sz
g0=base.I64_rotl(aR^sk,z)
sA=gV&(gK^a)^gL
sB=gB^gP&(gA^a)^2147516555
sC=gR&(gE^a)^gF
sD=gT&(gH^a)^gI
sE=gX&(gN^a)^gO
sF=sA^(sB^sC^sD)^sE
aS=sF^base.I64_rotl(sn,b)
g1=base.I64_rotl(aS^sx,h)
sG=gZ&(g0^a)^g1
g2=base.I64_rotl(sv^aS,v)
aT=base.I64_rotl(sz,b)^sh
g3=base.I64_rotl(aT^sD,u)
aU=base.I64_rotl(sF,b)^st
g4=base.I64_rotl(aU^sd,n)
sH=g2&(g3^a)^g4
g5=base.I64_rotl(aR^sj,e)
g6=base.I64_rotl(aU^sf,t)
g7=base.I64_rotl(aQ^sp,s)
sI=g5^g6&(g7^a)
g8=base.I64_rotl(aT^sC,j)
g9=base.I64_rotl(aR^sl,B)
ha=base.I64_rotl(aS^sy,A)
sJ=g8^g9&(ha^a)
hb=base.I64_rotl(aQ^sr,q)
hc=base.I64_rotl(aT^sA,x)
hd=base.I64_rotl(aU^se,w)
sK=hb^hc&(hd^a)
sL=sG^sH^sI^sJ^sK
he=aT^sB
hf=base.I64_rotl(aU^sg,g)
sM=g1&(he^a)^hf
hg=base.I64_rotl(aR^sm,l)
hh=base.I64_rotl(aQ^sq,o)
sN=hg^g4&(hh^a)
hi=base.I64_rotl(aT^sE,f)
hj=base.I64_rotl(aS^sw,b)
sO=hi^g5&(hj^a)
hk=base.I64_rotl(aQ^ss,i)
hl=base.I64_rotl(aU^sc,k)
sP=hk^g8&(hl^a)
hm=base.I64_rotl(aS^su,p)
hn=base.I64_rotl(aR^si,r)
sQ=hm^hb&(hn^a)
sR=sM^sN^sO^sP^sQ
aV=base.I64_rotl(sL,b)^sR
sS=he^g0&(g1^a)^ -9223372036854775669
ho=aV^sS
sT=hn&(hm^a)^hc
sU=hl&(hk^a)^g9
sV=hj&(hi^a)^g6
sW=he&(hf^a)^gZ
sX=hh&(hg^a)^g2
sY=sT^(sU^(sV^(sW^sX)))
aW=base.I64_rotl(sY,b)^sL
sZ=hi&(g6^a)^g7
hp=base.I64_rotl(aW^sZ,z)
s0=hk&(g9^a)^ha
s1=hf&(gZ^a)^g0
s2=hg&(g2^a)^g3
s3=hm&(hc^a)^hd
s4=s0^(s1^s2^sZ)^s3
s5=ha&(g8^a)^hl
s6=g7&(g5^a)^hj
s7=g3&(g4^a)^hh
s8=hd&(hb^a)^hn
s9=s5^(s6^(sS^s7))^s8
aX=base.I64_rotl(s4,b)^s9
hq=base.I64_rotl(aX^sH,h)
ta=ho^hp&(hq^a)^ -9223372036854742903
hr=base.I64_rotl(s6^aV,u)
aY=base.I64_rotl(s9,b)^sY
hs=base.I64_rotl(aY^sN,n)
aZ=base.I64_rotl(sR,b)^s4
ht=base.I64_rotl(aZ^sW,o)
tb=hr&(hs^a)^ht
hu=base.I64_rotl(aX^sG,b)
hv=base.I64_rotl(aZ^sV,s)
hw=base.I64_rotl(aW^s2,e)
tc=hu^hv&(hw^a)
hx=base.I64_rotl(aY^sM,k)
hy=base.I64_rotl(aX^sI,A)
hz=base.I64_rotl(aV^s7,j)
td=hx^hy&(hz^a)
hA=base.I64_rotl(aW^s1,r)
hB=base.I64_rotl(aY^sO,w)
hC=base.I64_rotl(aZ^sX,q)
te=hA^hB&(hC^a)
tf=ta^tb^tc^td^te
hD=base.I64_rotl(aZ^sU,y)
hE=base.I64_rotl(aY^sQ,g)
tg=hD^ho&(hE^a)
hF=base.I64_rotl(aW^s3,l)
hG=base.I64_rotl(aX^sJ,v)
th=ht&(hF^a)^hG
hH=base.I64_rotl(aY^sP,t)
hI=base.I64_rotl(aV^s8,f)
ti=hH^hu&(hI^a)
hJ=base.I64_rotl(aW^s0,B)
hK=base.I64_rotl(aZ^sT,i)
tj=hJ^hx&(hK^a)
hL=base.I64_rotl(aX^sK,p)
hM=base.I64_rotl(aV^s5,x)
tk=hA&(hL^a)^hM
tl=tg^th^ti^tj^tk
a0=base.I64_rotl(tf,b)^tl
tm=hC&(hA^a)^hL
hN=base.I64_rotl(a0^tm,g)
tn=hw&(hu^a)^hI
to=hq&(ho^a)^hE
tp=hs&(ht^a)^hF
tq=hz&(hx^a)^hK
tr=tn^(to^tp)^tq^tm
ts=hI&(hH^a)^hv
tt=hE&(hD^a)^hp
tu=hF&(hG^a)^hr
tv=hK&(hJ^a)^hy
tw=hL&(hM^a)^hB
tx=ts^(tt^tu)^tv^tw
a1=base.I64_rotl(tr,b)^tx
hO=base.I64_rotl(a1^tj,y)
ty=hM&(hB^a)^hC
tz=hD&(hp^a)^hq
tA=hG&(hr^a)^hs
tB=hH&(hv^a)^hw
tC=hJ&(hy^a)^hz
tD=ty^(tz^tA^tB^tC)
a2=base.I64_rotl(tl,b)^tD
hP=base.I64_rotl(a2^ts,z)
tE=hN&(hO^a)^hP
hQ=base.I64_rotl(tw^a2,l)
a3=base.I64_rotl(tx,b)^tf
hR=base.I64_rotl(a3^tC,v)
a4=base.I64_rotl(tD,b)^tr
hS=base.I64_rotl(a4^tc,u)
tF=hQ&(hR^a)^hS
hT=base.I64_rotl(a1^ti,s)
hU=base.I64_rotl(a4^te,f)
hV=base.I64_rotl(a0^tq,t)
tG=hT^hU&(hV^a)
hW=base.I64_rotl(a3^tB,A)
hX=base.I64_rotl(a1^tk,i)
hY=base.I64_rotl(a2^tv,B)
tH=hW^hX&(hY^a)
hZ=base.I64_rotl(a0^tn,w)
h0=base.I64_rotl(a3^ty,p)
h1=base.I64_rotl(a4^td,x)
tI=hZ^h0&(h1^a)
tJ=tE^tF^tG^tH^tI
h2=a4^ta
h3=base.I64_rotl(a3^tA,h)
tK=h2^hP&(h3^a)^ -9223372036854743037
h4=base.I64_rotl(a1^tg,o)
h5=base.I64_rotl(a0^tp,n)
tL=h4^hS&(h5^a)
h6=base.I64_rotl(a3^tz,b)
h7=base.I64_rotl(a2^tu,e)
tM=h6^hT&(h7^a)
h8=base.I64_rotl(a0^to,k)
h9=base.I64_rotl(a4^tb,j)
tN=h8^hW&(h9^a)
ia=base.I64_rotl(a2^tt,r)
ib=base.I64_rotl(a1^th,q)
tO=ia^hZ&(ib^a)
tP=tK^tL^tM^tN^tO
a5=base.I64_rotl(tJ,b)^tP
tQ=hR&(hS^a)^h5
ic=base.I64_rotl(a5^tQ,h)
tR=h1&(hZ^a)^ib
tS=hY&(hW^a)^h9
tT=hO&(hP^a)^h3
tU=hV&(hT^a)^h7
tV=tR^(tS^(tT^tQ^tU))
tW=h7&(h6^a)^hU
tX=h3&(h2^a)^hN
tY=h5&(h4^a)^hQ
tZ=h9&(h8^a)^hX
t0=ib&(ia^a)^h0
t1=tW^(tX^tY)^tZ^t0
a6=base.I64_rotl(tV,b)^t1
id=a6^tK
t2=ia&(h0^a)^h1
t3=h8&(hX^a)^hY
t4=h6&(hU^a)^hV
t5=h2&(hN^a)^hO
t6=h4&(hQ^a)^hR
t7=t2^(t3^(t4^(t5^t6)))
a7=t7^base.I64_rotl(tP,b)
ie=base.I64_rotl(a7^t0,g)
t8=ic&(id^a)^ie
a8=base.I64_rotl(t7,b)^tV
ig=base.I64_rotl(a8^tI,l)
ih=base.I64_rotl(a7^tY,n)
a9=base.I64_rotl(t1,b)^tJ
ii=base.I64_rotl(a9^t5,o)
t9=ig^ih&(ii^a)
ij=base.I64_rotl(a6^tO,f)
ik=base.I64_rotl(a8^tF,e)
il=base.I64_rotl(a5^tT,b)
ua=ij^ik&(il^a)
im=base.I64_rotl(a9^t2,i)
in=base.I64_rotl(a6^tL,j)
io=base.I64_rotl(a7^tX,k)
ub=im^in&(io^a)
ip=base.I64_rotl(a5^tR,p)
iq=base.I64_rotl(a9^t6,q)
ir=base.I64_rotl(a8^tE,r)
uc=ip^iq&(ir^a)
ud=t8^t9^ua^ub^uc
is=base.I64_rotl(a8^tG,z)
it=base.I64_rotl(a9^t3,y)
ue=is^ie&(it^a)
iu=base.I64_rotl(a6^tM,u)
iv=base.I64_rotl(a5^tS,v)
uf=iu^ig&(iv^a)
iw=base.I64_rotl(a9^t4,s)
ix=base.I64_rotl(a7^tZ,t)
ug=iw^ij&(ix^a)
iy=base.I64_rotl(a5^tU,A)
iz=base.I64_rotl(a8^tH,B)
uh=iy^im&(iz^a)
iA=base.I64_rotl(a7^tW,w)
iB=base.I64_rotl(a6^tN,x)
ui=iA^ip&(iB^a)
uj=ue^uf^ug^uh^ui
ba=base.I64_rotl(ud,b)^uj
uk=io&(im^a)^iz
iC=base.I64_rotl(ba^uk,y)
ul=il&(ij^a)^ix
um=id&(ie^a)^it
un=ii&(ig^a)^iv
uo=ir&(ip^a)^iB
up=ul^(um^un)^uk^uo
uq=iB&(iA^a)^iq
ur=iz&(iy^a)^in
us=it&(is^a)^ic
ut=iv&(iu^a)^ih
uu=ix&(iw^a)^ik
uv=uq^(ur^(us^ut^uu))
bb=base.I64_rotl(up,b)^uv
iD=base.I64_rotl(bb^ug,z)
uw=iy&(in^a)^io
ux=id^is&(ic^a)^ -9223372036854743038
uy=iu&(ih^a)^ii
uz=iw&(ik^a)^il
uA=iA&(iq^a)^ir
uB=uw^(ux^uy^uz)^uA
bc=uB^base.I64_rotl(uj,b)
iE=base.I64_rotl(bc^ut,h)
uC=iC&(iD^a)^iE
iF=base.I64_rotl(ur^bc,v)
bd=base.I64_rotl(uv,b)^ud
iG=base.I64_rotl(bd^uz,u)
be=base.I64_rotl(uB,b)^up
iH=base.I64_rotl(be^t9,n)
uD=iF&(iG^a)^iH
iI=base.I64_rotl(bb^uf,e)
iJ=base.I64_rotl(be^ub,t)
iK=base.I64_rotl(ba^ul,s)
uE=iI^iJ&(iK^a)
iL=base.I64_rotl(bd^uy,j)
iM=base.I64_rotl(bb^uh,B)
iN=base.I64_rotl(bc^uu,A)
uF=iL^iM&(iN^a)
iO=base.I64_rotl(ba^un,q)
iP=base.I64_rotl(bd^uw,x)
iQ=base.I64_rotl(be^ua,w)
uG=iO^iP&(iQ^a)
uH=uC^uD^uE^uF^uG
iR=bd^ux
iS=base.I64_rotl(be^uc,g)
uI=iE&(iR^a)^iS
iT=base.I64_rotl(bb^ui,l)
iU=base.I64_rotl(ba^um,o)
uJ=iT^iH&(iU^a)
iV=base.I64_rotl(bd^uA,f)
iW=base.I64_rotl(bc^us,b)
uK=iV^iI&(iW^a)
iX=base.I64_rotl(ba^uo,i)
iY=base.I64_rotl(be^t8,k)
uL=iX^iL&(iY^a)
iZ=base.I64_rotl(bc^uq,p)
i0=base.I64_rotl(bb^ue,r)
uM=iZ^iO&(i0^a)
uN=uI^uJ^uK^uL^uM
bf=base.I64_rotl(uH,b)^uN
uO=iR^iD&(iE^a)^ -9223372036854775680
i1=bf^uO
uP=i0&(iZ^a)^iP
uQ=iY&(iX^a)^iM
uR=iW&(iV^a)^iJ
uS=iR&(iS^a)^iC
uT=iU&(iT^a)^iF
uU=uP^(uQ^(uR^(uS^uT)))
bg=base.I64_rotl(uU,b)^uH
uV=iV&(iJ^a)^iK
i2=base.I64_rotl(bg^uV,z)
uW=iX&(iM^a)^iN
uX=iS&(iC^a)^iD
uY=iT&(iF^a)^iG
uZ=iZ&(iP^a)^iQ
u0=uW^(uX^uY^uV)^uZ
u1=iN&(iL^a)^iY
u2=iK&(iI^a)^iW
u3=iG&(iH^a)^iU
u4=iQ&(iO^a)^i0
u5=u1^(u2^(uO^u3))^u4
bh=base.I64_rotl(u0,b)^u5
i3=base.I64_rotl(bh^uD,h)
u6=i1^i2&(i3^a)^32778
i4=base.I64_rotl(u2^bf,u)
bi=base.I64_rotl(u5,b)^uU
i5=base.I64_rotl(bi^uJ,n)
bj=base.I64_rotl(uN,b)^u0
i6=base.I64_rotl(bj^uS,o)
u7=i4&(i5^a)^i6
i7=base.I64_rotl(bh^uC,b)
i8=base.I64_rotl(bj^uR,s)
i9=base.I64_rotl(bg^uY,e)
u8=i7^i8&(i9^a)
ja=base.I64_rotl(bi^uI,k)
jb=base.I64_rotl(bh^uE,A)
jc=base.I64_rotl(bf^u3,j)
u9=ja^jb&(jc^a)
jd=base.I64_rotl(bg^uX,r)
je=base.I64_rotl(bi^uK,w)
jf=base.I64_rotl(bj^uT,q)
va=jd^je&(jf^a)
vb=u6^u7^u8^u9^va
jg=base.I64_rotl(bj^uQ,y)
jh=base.I64_rotl(bi^uM,g)
vc=jg^i1&(jh^a)
ji=base.I64_rotl(bg^uZ,l)
jj=base.I64_rotl(bh^uF,v)
vd=i6&(ji^a)^jj
jk=base.I64_rotl(bi^uL,t)
jl=base.I64_rotl(bf^u4,f)
ve=jk^i7&(jl^a)
jm=base.I64_rotl(bg^uW,B)
jn=base.I64_rotl(bj^uP,i)
vf=jm^ja&(jn^a)
jo=base.I64_rotl(bh^uG,p)
jp=base.I64_rotl(bf^u1,x)
vg=jd&(jo^a)^jp
vh=vc^vd^ve^vf^vg
bk=base.I64_rotl(vb,b)^vh
vi=jf&(jd^a)^jo
jq=base.I64_rotl(bk^vi,g)
vj=i9&(i7^a)^jl
vk=i3&(i1^a)^jh
vl=i5&(i6^a)^ji
vm=jc&(ja^a)^jn
vn=vj^(vk^vl)^vm^vi
vo=jl&(jk^a)^i8
vp=jh&(jg^a)^i2
vq=ji&(jj^a)^i4
vr=jn&(jm^a)^jb
vs=jo&(jp^a)^je
vt=vo^(vp^vq)^vr^vs
bl=base.I64_rotl(vn,b)^vt
jr=base.I64_rotl(bl^vf,y)
vu=jp&(je^a)^jf
vv=jg&(i2^a)^i3
vw=jj&(i4^a)^i5
vx=jk&(i8^a)^i9
vy=jm&(jb^a)^jc
vz=vu^(vv^vw^vx^vy)
bm=base.I64_rotl(vh,b)^vz
js=base.I64_rotl(bm^vo,z)
vA=jq&(jr^a)^js
jt=base.I64_rotl(vs^bm,l)
bn=base.I64_rotl(vt,b)^vb
ju=base.I64_rotl(bn^vy,v)
bo=base.I64_rotl(vz,b)^vn
jv=base.I64_rotl(bo^u8,u)
vB=jt&(ju^a)^jv
jw=base.I64_rotl(bl^ve,s)
jx=base.I64_rotl(bo^va,f)
jy=base.I64_rotl(bk^vm,t)
vC=jw^jx&(jy^a)
jz=base.I64_rotl(bn^vx,A)
jA=base.I64_rotl(bl^vg,i)
jB=base.I64_rotl(bm^vr,B)
vD=jz^jA&(jB^a)
jC=base.I64_rotl(bk^vj,w)
jD=base.I64_rotl(bn^vu,p)
jE=base.I64_rotl(bo^u9,x)
vE=jC^jD&(jE^a)
vF=vA^vB^vC^vD^vE
jF=bo^u6
jG=base.I64_rotl(bn^vw,h)
vG=jF^js&(jG^a)^ -9223372034707292150
jH=base.I64_rotl(bl^vc,o)
jI=base.I64_rotl(bk^vl,n)
vH=jH^jv&(jI^a)
jJ=base.I64_rotl(bn^vv,b)
jK=base.I64_rotl(bm^vq,e)
vI=jJ^jw&(jK^a)
jL=base.I64_rotl(bk^vk,k)
jM=base.I64_rotl(bo^u7,j)
vJ=jL^jz&(jM^a)
jN=base.I64_rotl(bm^vp,r)
jO=base.I64_rotl(bl^vd,q)
vK=jN^jC&(jO^a)
vL=vG^vH^vI^vJ^vK
bp=base.I64_rotl(vF,b)^vL
vM=ju&(jv^a)^jI
jP=base.I64_rotl(bp^vM,h)
vN=jE&(jC^a)^jO
vO=jB&(jz^a)^jM
vP=jr&(js^a)^jG
vQ=jy&(jw^a)^jK
vR=vN^(vO^(vP^vM^vQ))
vS=jK&(jJ^a)^jx
vT=jG&(jF^a)^jq
vU=jI&(jH^a)^jt
vV=jM&(jL^a)^jA
vW=jO&(jN^a)^jD
vX=vS^(vT^vU)^vV^vW
bq=base.I64_rotl(vR,b)^vX
jQ=bq^vG
vY=jN&(jD^a)^jE
vZ=jL&(jA^a)^jB
v0=jJ&(jx^a)^jy
v1=jF&(jq^a)^jr
v2=jH&(jt^a)^ju
v3=vY^(vZ^(v0^(v1^v2)))
br=v3^base.I64_rotl(vL,b)
jR=base.I64_rotl(br^vW,g)
v4=jP&(jQ^a)^jR
bs=base.I64_rotl(v3,b)^vR
jS=base.I64_rotl(bs^vE,l)
jT=base.I64_rotl(br^vU,n)
bt=base.I64_rotl(vX,b)^vF
jU=base.I64_rotl(bt^v1,o)
v5=jS^jT&(jU^a)
jV=base.I64_rotl(bq^vK,f)
jW=base.I64_rotl(bs^vB,e)
jX=base.I64_rotl(bp^vP,b)
v6=jV^jW&(jX^a)
jY=base.I64_rotl(bt^vY,i)
jZ=base.I64_rotl(bq^vH,j)
j0=base.I64_rotl(br^vT,k)
v7=jY^jZ&(j0^a)
j1=base.I64_rotl(bp^vN,p)
j2=base.I64_rotl(bt^v2,q)
j3=base.I64_rotl(bs^vA,r)
v8=j1^j2&(j3^a)
v9=v4^v5^v6^v7^v8
j4=base.I64_rotl(bs^vC,z)
j5=base.I64_rotl(bt^vZ,y)
wa=j4^jR&(j5^a)
j6=base.I64_rotl(bq^vI,u)
j7=base.I64_rotl(bp^vO,v)
wb=j6^jS&(j7^a)
j8=base.I64_rotl(bt^v0,s)
j9=base.I64_rotl(br^vV,t)
wc=j8^jV&(j9^a)
ka=base.I64_rotl(bp^vQ,A)
kb=base.I64_rotl(bs^vD,B)
wd=ka^jY&(kb^a)
kc=base.I64_rotl(br^vS,w)
kd=base.I64_rotl(bq^vJ,x)
we=kc^j1&(kd^a)
wf=wa^wb^wc^wd^we
bu=base.I64_rotl(v9,b)^wf
wg=j0&(jY^a)^kb
ke=base.I64_rotl(bu^wg,y)
wh=jX&(jV^a)^j9
wi=jQ&(jR^a)^j5
wj=jU&(jS^a)^j7
wk=j3&(j1^a)^kd
wl=wh^(wi^wj)^wg^wk
wm=kd&(kc^a)^j2
wn=kb&(ka^a)^jZ
wo=j5&(j4^a)^jP
wp=j7&(j6^a)^jT
wq=j9&(j8^a)^jW
wr=wm^(wn^(wo^wp^wq))
bv=base.I64_rotl(wl,b)^wr
kf=base.I64_rotl(bv^wc,z)
ws=ka&(jZ^a)^j0
wt=jQ^j4&(jP^a)^ph
wu=j6&(jT^a)^jU
wv=j8&(jW^a)^jX
ww=kc&(j2^a)^j3
wx=ws^(wt^wu^wv)^ww
bw=wx^base.I64_rotl(wf,b)
kg=base.I64_rotl(bw^wp,h)
wy=ke&(kf^a)^kg
kh=base.I64_rotl(wn^bw,v)
bx=base.I64_rotl(wr,b)^v9
ki=base.I64_rotl(bx^wv,u)
by=base.I64_rotl(wx,b)^wl
kj=base.I64_rotl(by^v5,n)
wz=kh&(ki^a)^kj
kk=base.I64_rotl(bv^wb,e)
kl=base.I64_rotl(by^v7,t)
km=base.I64_rotl(bu^wh,s)
wA=kk^kl&(km^a)
kn=base.I64_rotl(bx^wu,j)
ko=base.I64_rotl(bv^wd,B)
kp=base.I64_rotl(bw^wq,A)
wB=kn^ko&(kp^a)
kq=base.I64_rotl(bu^wj,q)
kr=base.I64_rotl(bx^ws,x)
ks=base.I64_rotl(by^v6,w)
wC=kq^kr&(ks^a)
wD=wy^wz^wA^wB^wC
kt=bx^wt
ku=base.I64_rotl(by^v8,g)
wE=kg&(kt^a)^ku
kv=base.I64_rotl(bv^we,l)
kw=base.I64_rotl(bu^wi,o)
wF=kv^kj&(kw^a)
kx=base.I64_rotl(bx^ww,f)
ky=base.I64_rotl(bw^wo,b)
wG=kx^kk&(ky^a)
kz=base.I64_rotl(bu^wk,i)
kA=base.I64_rotl(by^v4,k)
wH=kz^kn&(kA^a)
kB=base.I64_rotl(bw^wm,p)
kC=base.I64_rotl(bv^wa,r)
wI=kB^kq&(kC^a)
wJ=wE^wF^wG^wH^wI
bz=base.I64_rotl(wD,b)^wJ
wK=kt^kf&(kg^a)^ -9223372036854742912
kD=bz^wK
wL=kp&(kn^a)^kA
wM=ki&(kj^a)^kw
wN=km&(kk^a)^ky
wO=ks&(kq^a)^kC
wP=wL^(wK^wM^wN)^wO
wQ=kA&(kz^a)^ko
wR=ky&(kx^a)^kl
wS=kt&(ku^a)^ke
wT=kw&(kv^a)^kh
wU=kC&(kB^a)^kr
wV=wQ^(wR^(wS^wT))^wU
bA=base.I64_rotl(wP,b)^wV
kE=base.I64_rotl(bA^wI,g)
wW=ku&(ke^a)^kf
wX=kv&(kh^a)^ki
wY=kx&(kl^a)^km
wZ=kz&(ko^a)^kp
w0=kB&(kr^a)^ks
w1=wW^wX^wY^wZ^w0
bB=w1^base.I64_rotl(wJ,b)
kF=base.I64_rotl(bB^wQ,y)
w2=kD&(kE^a)^kF
bC=base.I64_rotl(w1,b)^wP
kG=base.I64_rotl(bC^wB,v)
kH=base.I64_rotl(bB^wS,o)
bD=base.I64_rotl(wV,b)^wD
kI=base.I64_rotl(bD^w0,l)
w3=kG^kH&(kI^a)
kJ=base.I64_rotl(bA^wH,t)
kK=base.I64_rotl(bC^wy,b)
kL=base.I64_rotl(bz^wO,f)
w4=kJ^kK&(kL^a)
kM=base.I64_rotl(bD^wZ,B)
kN=base.I64_rotl(bA^wE,k)
kO=base.I64_rotl(bB^wU,i)
w5=kM^kN&(kO^a)
kP=base.I64_rotl(bz^wL,x)
kQ=base.I64_rotl(bD^wW,r)
kR=base.I64_rotl(bC^wC,p)
w6=kP^kQ&(kR^a)
w7=w2^w3^w4^w5^w6
kS=base.I64_rotl(bC^wz,h)
kT=base.I64_rotl(bD^wY,z)
w8=kS^kF&(kT^a)
kU=base.I64_rotl(bA^wF,n)
kV=base.I64_rotl(bz^wN,u)
w9=kU^kG&(kV^a)
kW=base.I64_rotl(bD^wX,e)
kX=base.I64_rotl(bB^wR,s)
xa=kW^kJ&(kX^a)
kY=base.I64_rotl(bz^wM,j)
kZ=base.I64_rotl(bC^wA,A)
xb=kY^kM&(kZ^a)
k0=base.I64_rotl(bB^wT,q)
k1=base.I64_rotl(bA^wG,w)
xc=k0^kP&(k1^a)
xd=w8^w9^xa^xb^xc
bE=base.I64_rotl(w7,b)^xd
xe=kE&(kF^a)^kT
k2=base.I64_rotl(bE^xe,r)
xf=kR&(kP^a)^k1
xg=kI&(kG^a)^kV
xh=kL&(kJ^a)^kX
xi=kO&(kM^a)^kZ
xj=xf^(xe^xg^xh^xi)
xk=kZ&(kY^a)^kN
xl=kX&(kW^a)^kK
xm=kD^kT&(kS^a)^oY
xn=kV&(kU^a)^kH
xo=k1&(k0^a)^kQ
xp=xk^(xl^(xm^xn))^xo
bF=base.I64_rotl(xj,b)^xp
k3=base.I64_rotl(bF^xc,p)
xq=kS&(kD^a)^kE
xr=kU&(kH^a)^kI
xs=kW&(kK^a)^kL
xt=kY&(kN^a)^kO
xu=k0&(kQ^a)^kR
xv=xq^xr^xs^xt^xu
bG=xv^base.I64_rotl(xd,b)
k4=base.I64_rotl(bG^xk,x)
*(*int64)(unsafe.Add(c,uint32(lt)))=k2&(k3^a)^k4
bH=base.I64_rotl(xp,b)^w7
k5=base.I64_rotl(bH^xs,w)
bI=base.I64_rotl(xv,b)^xj
k6=base.I64_rotl(bI^w3,q)
*(*int64)(unsafe.Add(c,uint32(lE)))=k5&(k6^a)^k2
k7=base.I64_rotl(bE^xi,B)
k8=base.I64_rotl(bH^xq,k)
k9=base.I64_rotl(bI^w6,i)
*(*int64)(unsafe.Add(c,uint32(lu)))=k7^k8&(k9^a)
la=base.I64_rotl(bG^xn,j)
lb=base.I64_rotl(bF^xa,A)
*(*int64)(unsafe.Add(c,uint32(lz)))=la^k7&(lb^a)
lc=base.I64_rotl(bG^xo,f)
ld=base.I64_rotl(bE^xg,e)
le=base.I64_rotl(bF^w8,b)
*(*int64)(unsafe.Add(c,uint32(lO)))=lc^ld&(le^a)
lf=base.I64_rotl(bH^xt,t)
lg=base.I64_rotl(bI^w4,s)
*(*int64)(unsafe.Add(c,uint32(lA)))=lf&(lg^a)^ld
lh=base.I64_rotl(bE^xf,l)
li=base.I64_rotl(bH^xr,n)
lj=base.I64_rotl(bI^w2,o)
*(*int64)(unsafe.Add(c,uint32(lP)))=lh^li&(lj^a)
lk=base.I64_rotl(bG^xl,u)
ll=base.I64_rotl(bF^xb,v)
*(*int64)(unsafe.Add(c,uint32(lD)))=lk^lh&(ll^a)
lm=base.I64_rotl(bH^xu,g)
ln=base.I64_rotl(bF^w9,h)
lo=bG^xm
*(*int64)(unsafe.Add(c,uint32(lQ)))=lm^ln&(lo^a)
lp=base.I64_rotl(bE^xh,z)
lq=base.I64_rotl(bI^w5,y)
*(*int64)(unsafe.Add(c,uint32(lL)))=lp^lm&(lq^a)
*(*int64)(unsafe.Add(c,uint32(lM)))=k6&(k2^a)^k3
*(*int64)(unsafe.Add(c,uint32(lI)))=k3&(k4^a)^k5
*(*int64)(unsafe.Add(c,uint32(ly)))=k4&(k5^a)^k6
*(*int64)(unsafe.Add(c,uint32(lN)))=la&(k8^a)^k9
*(*int64)(unsafe.Add(c,uint32(lJ)))=k9&(k7^a)^lb
*(*int64)(unsafe.Add(c,uint32(lF)))=lb&(la^a)^k8
*(*int64)(unsafe.Add(c,uint32(lv)))=le&(lc^a)^lf
*(*int64)(unsafe.Add(c,uint32(lK)))=lc&(lf^a)^lg
*(*int64)(unsafe.Add(c,uint32(lG)))=lg&(ld^a)^le
*(*int64)(unsafe.Add(c,uint32(lw)))=lj&(lh^a)^ll
*(*int64)(unsafe.Add(c,uint32(lB)))=ll&(lk^a)^li
*(*int64)(unsafe.Add(c,uint32(lH)))=lk&(li^a)^lj
*(*int64)(unsafe.Add(c,uint32(lx)))=lo&(lm^a)^lq
*(*int64)(unsafe.Add(c,uint32(lC)))=lq&(lp^a)^ln
*(*int64)(unsafe.Add(c,uint32(d)))=lo^lp&(ln^a)^ -9223372034707259384
base.MemoryCopy(m,l0,d,ls)
m.G0=d+lr
return
}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
